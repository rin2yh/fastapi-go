//go:build !arm64 && !amd64

package p22

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p21"
	"unsafe"
)

func Fn2466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var zP, c, mK, gT, mL, zQ, mM, mN, gU, zR, jV, zS, mO, mP, mQ, mR int32
	var mS, b, mT, mU, mV, mW, mX, zT, jW, zU, d6, mY, mZ, zV, zW, zX int32
	var m0, bb, zY, m1, zZ, m2, z0, z1, a3, gV, m3, m4, m5, z2, jX, z3 int32
	var d7, m6, m7, z4, z5, z6, m8, cK, z7, z8, jY, jZ, m9, na, nb, nc int32
	var nd, ne, d8, cL, nf, bU, ng, nh, ni, nj, nk, nl, z9, nm, j0, Aa int32
	var nn, Ab, Ac, no, np, nq, Ad, nr, j1, Ae, ns, Af, Ag, nt, nu, Ah int32
	var nv, j2, Ai, nw, Aj, Ak, nx, ny, nz, nA, nB, j3, Al, nC, Am, An int32
	var nD, nE, Ao, nF, j4, Ap, nG, Aq, Ar, As, At, nH, nI, Au, nJ, nK int32
	var j5, Av, nL, Aw, Ax, nM, nN, Ay, nO, nP, j6, Az, nQ, AA, AB, nR int32
	var nS, AC, nT, j7, AD, nU, AE, AF, nV, j8, AG, nW, j9, AH, nX, AI int32
	var AJ, aG, nY, nZ, ka, AK, AL, bV, n0, kb, n1, n2, n3, AM, n4, kc int32
	var AN, n5, AO, AP, n6, n7, n8, n9, AQ, oa, kd, AR, ob, AS, AT, aH int32
	var oc, od, AU, AV, ke, gW, oe, kf, of, og, oh, oi, oj, AW, ok, kg int32
	var AX, ol, AY, AZ, bc, om, A0, A1, on, A2, A3, A4, kh, oo, op, A5 int32
	var oq, ki, A6, or, A7, A8, bd, os, A9, Ba, ot, Bb, Bc, Bd, kj, ou int32
	var ov, cM, Be, kk, ow, Bf, Bg, ox, kl, oy, Bh, oz, oA, oB, d9, gX int32
	var gY, gZ, o, Bi, km, oC, Bj, Bk, oD, kn, oE, Bl, oF, p, k, ea int32
	var g0, oG, ko, bo, bp, aA, oH, oI, Bm, Bn, oJ, Bo, Bp, Bq, Br, Bs int32
	var eb, Bt, Bu, Bv, Bw, kp, oK, oL, oM, Bx, By, Bz, d, oN, e, oO int32
	var oP, oQ, oR, BA, BB, oS, BC, BD, BE, BF, aI, oT, oU, oV, oW, kq int32
	var BG, BH, BI, BJ, oX, BK, BL, oY, oZ, BM, BN, BO, aJ, o0, BP, o1 int32
	var kr, g1, BQ, BR, BS, o2, bq, BT, BU, o3, BV, BW, o4, o5, o6, o7 int32
	var o8, ec, u, o9, pa, pb, pc, ks, BX, BY, ed, pd, pe, pf, kt, pg int32
	var ph, pi, f, pj, pk, BZ, pl, B0, ku, B1, B2, pm, B3, B4, pn, B5 int32
	var po, br, pp, pq, B6, B7, B8, B9, ee, Ca, Cb, Cc, Cd, Ce, kv, aa int32
	var ef, Cf, aB, af, pr, ps, Cg, Ch, Ci, pt, Cj, pu, pv, Ck, Cl, Cm int32
	var Cn, pw, px, Co, Cp, Cq, Cr, py, pz, Cs, Ct, Cu, Cv, eg, Cw, Cx int32
	var Cy, Cz, pA, CA, aC, eh, CB, bs, aD, pB, pC, CC, CD, CE, CF, ei int32
	var CG, CH, CI, CJ, CK, kw, a4, ej, CL, CM, CN, a5, aK, CO, a6, ag int32
	var pD, CP, CQ, CR, CS, kx, pE, CT, CU, CV, CW, g2, CX, CY, CZ, C0 int32
	var C1, pF, ky, C2, pG, C3, C4, be, C5, pH, pI, C6, C7, pJ, C8, C9 int32
	var Da, bW, Db, pK, pL, Dc, Dd, kz, kA, pM, pN, pO, pP, g3, pQ, pR int32
	var cN, De, bX, pS, g4, pT, pU, pV, pW, pX, pY, pZ, p0, g5, p1, p2 int32
	var p3, p4, Df, cO, Dg, p5, aL, p6, Dh, Di, p7, Dj, p8, ah, p9, Dk int32
	var Dl, qa, Dm, ai, Dn, kB, qb, Do, kC, qc, Dp, Dq, qd, Dr, kD, qe int32
	var Ds, Dt, qf, Du, qg, Dv, qh, bt, qi, qj, Dw, Dx, Dy, Dz, ek, DA int32
	var DB, DC, DD, kE, DE, q, el, DF, aM, a7, qk, ql, DG, DH, DI, DJ int32
	var qm, qn, DK, DL, DM, DN, qo, qp, DO, DP, DQ, DR, qq, qr, DS, DT int32
	var DU, DV, em, DW, DX, DY, DZ, D0, kF, T, en, D1, aN, bf, qs, qt int32
	var D2, D3, D4, D5, qu, qv, D6, D7, D8, D9, qw, qx, Ea, Eb, Ec, Ed int32
	var qy, qz, Ee, Ef, Eg, Eh, eo, Ei, Ej, Ek, El, kG, Em, ab, ep, En int32
	var bu, bv, qA, qB, Eo, Ep, Eq, Er, eq, Es, Et, Eu, Ev, Ew, kH, aj int32
	var er, Ex, bw, bY, qC, qD, Ey, Ez, EA, EB, es, EC, ED, EE, EF, kI int32
	var EG, aO, et, EH, EI, EJ, aP, bZ, EK, ak, kJ, qE, EL, EM, EN, eu int32
	var EO, qF, EP, EQ, ER, ES, qG, ET, EU, EV, EW, qH, EX, EY, EZ, E0 int32
	var g6, E1, E2, E3, E4, E5, qI, kK, E6, qJ, E7, E8, bg, qK, E9, qL int32
	var Fa, Fb, qM, Fc, Fd, Fe, b0, Ff, a8, qN, qO, Fg, Fh, kL, kM, qP int32
	var qQ, qR, qS, qT, g7, qU, cP, Fi, b1, qV, g8, qW, qX, qY, qZ, q0 int32
	var q1, q2, q3, g9, q4, q5, q6, q7, Fj, ha, Fk, q8, b2, Fl, q9, r int32
	var hb, Fm, Fn, ra, Fo, Fp, Fq, rb, kN, Fr, rc, Fs, Ft, aQ, Fu, rd int32
	var al, re, rf, Fv, Fw, kO, hc, rg, kP, rh, ri, rj, Fx, am, rk, rl int32
	var Fy, Fz, FA, ev, bx, an, FB, FC, ew, ex, rm, rn, kQ, kR, ro, rp int32
	var hd, b3, he, ey, FD, FE, ez, rq, rr, FF, eA, rs, FG, ao, rt, FH int32
	var ap, FI, FJ, ru, rv, FK, kS, rw, FL, rx, FM, hf, FN, ry, FO, FP int32
	var FQ, kT, rz, FR, FS, rA, FT, kU, rB, FU, FV, rC, FW, by, rD, rE int32
	var FX, FY, FZ, F0, eB, F1, F2, F3, F4, F5, kV, h, eC, F6, aR, cQ int32
	var rF, rG, F7, F8, F9, Ga, rH, rI, Gb, Gc, Gd, Ge, rJ, rK, Gf, Gg int32
	var Gh, Gi, rL, rM, Gj, Gk, Gl, Gm, eD, Gn, Go, Gp, Gq, kW, Gr, i int32
	var eE, Gs, bz, eF, rN, rO, Gt, Gu, Gv, Gw, eG, Gx, Gy, Gz, GA, GB int32
	var kX, l, eH, GC, aS, hg, rP, rQ, GD, GE, GF, GG, rR, rS, GH, GI int32
	var GJ, GK, rT, rU, GL, GM, GN, GO, rV, rW, GP, GQ, GR, GS, eI, GT int32
	var GU, GV, GW, kY, GX, s, eJ, GY, aT, kZ, rX, rY, GZ, G2, G3, G4 int32
	var rZ, r0, G6, G7, G8, Ha, r1, r2, Hb, Hc, Hd, He, r3, r4, Hf, Hg int32
	var Hh, Hi, eK, Hj, Hk, Hl, Hm, Hn, k0, U, eL, Ho, bA, r5, r6, r7 int32
	var Hp, Hq, Hr, Hs, eM, Ht, Hu, Hv, Hw, k1, Hx, ac, eN, Hy, bB, r8 int32
	var r9, Hz, HA, HB, HC, eO, HD, HE, HF, HG, HH, k2, aq, eP, HI, bC int32
	var sa, sb, HJ, HK, HL, HM, k3, eQ, HN, HO, HP, HQ, sc, HR, aU, k4 int32
	var eR, HS, HT, HU, aV, hh, HV, bh, g, sd, se, HW, HX, HY, HZ, sf int32
	var H0, H1, H2, H3, sg, H4, H5, H6, H7, sh, H8, H9, Ia, Ib, si, Ic int32
	var Id, Ie, If, sj, Ig, Ih, Ii, Ij, sk, Ik, Il, Im, In, k5, Io, Ip int32
	var Iq, Ir, Is, sl, k6, It, sm, Iu, Iv, bi, Iw, sn, Ix, Iy, so, Iz int32
	var IA, IB, a9, IC, bD, sp, sq, ID, sr, k7, IE, ss, IF, IG, bj, IH int32
	var st, II, IJ, su, IK, IL, IM, bk, IN, b4, sv, sw, IO, sx, k8, IP int32
	var sy, IQ, IR, bl, IS, sz, sA, IT, IU, sB, IV, IW, IX, b5, IY, cR int32
	var sC, sD, IZ, I0, k9, la, sE, sF, sG, sH, sI, sJ, cS, hi, I1, b6 int32
	var sK, hj, sL, sM, sN, sO, sP, sQ, sR, sS, sT, sU, sV, sW, cT, sX int32
	var sY, sZ, s0, s1, s2, b7, I2, I3, s3, hk, s4, s5, s6, s7, s8, s9 int32
	var ta, tb, tc, td, te, tf, tg, th, I4, ti, ar, I5, tj, lb, I6, tk int32
	var I7, I8, aW, I9, tl, as, tm, tn, Ja, Jb, lc, hl, to, ld, tp, tq int32
	var tr, Jc, at, ts, tt, Jd, Je, Jf, bm, le, Jg, tu, Jh, Ji, Jj, Jk int32
	var Jl, Jm, Jn, Jo, Jp, Jq, Jr, hm, Js, cU, Jt, tv, j, lf, lg, lh int32
	var li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, Ju, bE, bF, bG int32
	var bH, ba, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, Jv, tw, lu, Jw int32
	var tx, Jx, Jy, ty, tz, tA, tB, Jz, JA, JB, JC, t, b8, JD, JE, JF int32
	var eS, eT, tC, tD, tE, tF, tG, tH, tI, tJ, aE, tK, tL, JG, JH, eU int32
	var eV, tM, tN, lv, lw, tO, tP, hn, b9, eW, ho, eX, tQ, tR, tS, tT int32
	var JI, hp, eY, tU, JJ, au, tV, JK, av, JL, tW, tX, tY, tZ, t0, t1 int32
	var t2, t3, t4, t5, t6, aX, aY, aZ, a0, lx, t7, t8, t9, ua, ub, uc int32
	var ud, eZ, ue, uf, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur int32
	var us, ut, uu, uv, uw, ux, uy, uz, uA, uB, uC, uD, uE, ly, uF, uG int32
	var uH, uI, uJ, cV, uK, uL, lz, lA, uM, uN, uO, lB, e0, e1, cW, uP int32
	var uQ, cX, e2, e3, cY, uR, uS, bS, hq, hr, hs, ht, hu, hv, hw, hx int32
	var hy, hz, hA, hB, hC, uT, uU, cZ, c0, c1, a1, lC, lD, lE, lF, lG int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW int32
	var lX, lY, uV, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6, u7, u8 int32
	var u9, va, vb, vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo int32
	var vp, vq, vr, vs, vt, vu, vv, vw, vx, vy, vz, vA, vB, vC, vD, vE int32
	var vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO, vP, vQ, vR, vS, lZ, vT int32
	var vU, vV, vW, vX, bn, hD, hE, vY, vZ, v0, e4, e5, a2, l8, l9, ma int32
	var mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, v1, v2 int32
	var v3, v4, v5, v6, v7, v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi int32
	var wj, wk, wl, wm, wn, wo, wp, wq, wr, hF, hG, hH, ws, wt, wu, wv int32
	var ww, wx, aw, wy, wz, wA, wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK int32
	var wL, wM, wN, wO, wP, wQ, wR, wS, wT, wU, wV, wW, ad, hI, hJ, wX int32
	var wY, wZ, w0, w1, w2, w3, w4, w5, w6, w7, w8, w9, xa, xb, xc, xd int32
	var xe, xf, xg, xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt int32
	var xu, xv, xw, xx, xy, xz, aF, xA, xB, V, xC, xD, xE, xF, xG, xH int32
	var xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, xT, xU, xV, xW, ax int32
	var ay, az, c2, ca, cb, cc, cd, ce, cf, cg, ch, ci, xX, xY, xZ, x0 int32
	var x1, x2, x3, x4, x5, x6, mp, e6, e7, e8, e9, fa, fb, fc, fd, fe int32
	var ff, fg, fh, fi, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB int32
	var mC, mD, x7, mE, mF, v, W, x8, x9, ya, yb, yc, yd, ye, yf, yg int32
	var yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, hK, hL, hM int32
	var hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, w, c3 int32
	var bT, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, dq, yu, yv, h1, h2, h3, h4, h5, h6 int32
	var h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in int32
	var io, ip, iq, ir, is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD int32
	var iE, iF, iG, iH, iI, iJ, iK, iL, iM, iN, iO, iP, yw, yx, mG, mH int32
	var x, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, dJ, dK, dL, dM, dN, dO, fj, fk, fl, fm, fn, fo, fp int32
	var fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF int32
	var fG, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ, yK, yL, yM int32
	var yN, yO, yP, yQ, yR, yS, yT, yU, yV, yW, yX, cj, ck, cl, cm, cn int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD int32
	var cE, cF, cG, cH, yY, yZ, n, fH, fI, fJ, fK, fL, fM, fN, fO, fP int32
	var fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5 int32
	var y0, y1, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj int32
	var gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, iQ, iR, iS, iT, iU, iV int32
	var iW, iX, iY, iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb int32
	var jc, jd, y2, y3, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG int32
	var gH, gI, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, je, jf, jg, jh, ji int32
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy int32
	var jz, jA, y4, y5, cI, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL int32
	var jM, jN, jO, jP, jQ, jR, jS, jT, jU, cJ, y6, y7, y8, y9, X, Y int32
	var Z, za, zb, zc, zd, ae, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, S, ze, dP, dQ, dR, mI, dS int32
	var mJ, gS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, d4, d5, zf int32
	var zg, zh, zi, zj, zk, zl, zm, zn, zo, zp, zq, zr, zs, zt, zu, zv int32
	var zw, zx, zy, zz, zA, zB, zC, zD, zE, zF, zG, zH, zI, zJ, zK, zL int32
	var zM, zN, zO int32
	_, _, _, _, _ = zR, Br, Bw, Bz, BF
	zP = m.G0
	c = zP - 96
	m.G0 = c
	mK = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[0])))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[1])))
	if mL < 1 {
		goto az
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(gT)+16))
	if zQ != 76 {
		goto az
	}
	mM = m.G1
	mN = mL + -1
	*(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[1]))) = mN
	gU = *(*int32)(unsafe.Add(a, uint32(mM+773492+mN<<2)+3460))
	base.MemoryFill(m, gU, int32(0), int32(76))
	zR = m.Env.PyObject_Init(m, gU, gT)
	a = m.M
	m.Env.PyObject_GC_Track(m, gU)
	a = m.M
	b = gU
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l0
	mT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < mT {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = mT + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	mU = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < mU {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = mU + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l3
	mV = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < mV {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = mV + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l6
	mW = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < mW {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = mW + 1
b7:
	mX = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[2])))
	jW = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[3])))
	zU = *(*int32)(unsafe.Add(a, uint32(jW)+12))
	d6 = m.Env.X_PyDict_GetItem_KnownHash(m, zT, jW, zU)
	a = m.M
	if d6 == 0 {
		goto b8
	}
	mY = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < mY {
		bb = d6
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = mY + 1
	bb = d6
aA:
	zY = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(zY)+uint32(_consts[4])))
	zZ = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(zZ)+72))
	if m2 == 0 {
		goto b9
	}
	z0 = m.T0[m2].(func(*base.Module, int32, int32) int32)(m, bb, m1)
	a = m.M
	a3 = z0
ca:
	if a3 != 0 {
		goto cb
	}
	gV = 0
	wm = gV
	wn = bb
	wo = 1860
	wp = gV
	wq = gV
	wr = gV
cc:
	wX = wm
	wY = wn
	wZ = 0
	w0 = wo
	w1 = wp
	w2 = wq
	w3 = wr
cd:
	w4 = wX
	w5 = wY
	w6 = wZ
	w7 = w0
	w8 = w1
	w9 = w2
	xa = w3
	xb = 0
ce:
	xc = 0
	xd = w4
	xe = w5
	xf = w6
	xg = w7
	xh = w8
	xi = w9
	xj = xa
	xk = xc
	xl = xb
	xm = xc
cf:
	xn = 0
	xo = xd
	xp = xe
	xq = xf
	xr = xg
	xs = xh
	xt = xi
	xu = xj
	xv = xk
	xw = xl
	xx = xm
	xy = xn
	xz = xn
cg:
	aF = 0
	fj = aF
	fk = aF
	fl = aF
	fm = xo
	fn = xp
	fo = xq
	fp = aF
	fq = xr
	fr = xs
	fs = xt
	ft = xu
	fu = xv
	fv = xw
	fw = xx
	fx = xy
	fy = xz
	fz = aF
	fA = aF
	fB = aF
	fC = aF
	fD = aF
	fE = aF
	fF = aF
	fG = aF
aB:
	yy = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < yy {
		cj = fj
		ck = fk
		cl = fl
		cm = fm
		cn = fo
		co = c
		cp = b
		cq = fp
		cr = fq
		cs = fr
		ct = fs
		cu = ft
		cv = fu
		cw = fv
		cx = fw
		cy = fx
		cz = fy
		cA = fz
		cB = fA
		cC = fB
		cD = fC
		cE = fD
		cF = fE
		cG = fF
		cH = fG
		goto i
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = yz
	if yz != 0 {
		cj = fj
		ck = fk
		cl = fl
		cm = fm
		cn = fo
		co = c
		cp = b
		cq = fp
		cr = fq
		cs = fr
		ct = fs
		cu = ft
		cv = fu
		cw = fv
		cx = fw
		cy = fx
		cz = fy
		cA = fz
		cB = fA
		cC = fB
		cD = fC
		cE = fD
		cF = fE
		cG = fF
		cH = fG
		goto i
	}
	yA = fs
	yB = fk
	yC = fn
	yD = fr
	yE = fq
	yF = ft
	yG = fo
	yH = fv
	yI = fu
	yJ = fw
	yK = fx
	yL = fm
	yM = fy
	yN = fz
	yO = fC
	yP = fD
	yQ = fE
	yR = fF
	yS = fl
	yT = fp
	yU = fj
	yV = fG
	yW = fA
	yX = fB
ch:
	m.Env.X_Py_Dealloc(m, yC)
	a = m.M
	cj = yU
	ck = yB
	cl = yS
	cm = yL
	cn = yG
	co = c
	cp = b
	cq = yT
	cr = yE
	cs = yD
	ct = yA
	cu = yF
	cv = yI
	cw = yH
	cx = yJ
	cy = yK
	cz = yM
	cA = yN
	cB = yW
	cC = yX
	cD = yO
	cE = yP
	cF = yQ
	cG = yR
	cH = yV
i:
	if ck == 0 {
		f6 = cj
		f7 = cl
		f8 = cm
		f9 = cn
		ga = co
		gb = cp
		gc = cq
		gd = cr
		ge = cs
		gf = ct
		gg = cu
		gh = cv
		gi = cw
		gj = cx
		gk = cy
		gl = cz
		gm = cA
		gn = cB
		gp = cC
		gq = cD
		gr = cE
		gs = cF
		gt = cG
		gu = cH
		goto s
	}
	fH = cj
	fI = ck
	fJ = cl
	fK = cm
	fL = cn
	fM = co
	fN = cp
	fO = cq
	fP = cr
	fQ = cs
	fR = ct
	fS = cu
	fT = cv
	fU = cw
	fV = cx
	fW = cy
	fX = cz
	fY = cA
	fZ = cB
	f0 = cC
	f1 = cD
	f2 = cE
	f3 = cF
	f4 = cG
	f5 = cH
aC:
	y0 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < y0 {
		f6 = fH
		f7 = fJ
		f8 = fK
		f9 = fL
		ga = fM
		gb = fN
		gc = fO
		gd = fP
		ge = fQ
		gf = fR
		gg = fS
		gh = fT
		gi = fU
		gj = fV
		gk = fW
		gl = fX
		gm = fY
		gn = fZ
		gp = f0
		gq = f1
		gr = f2
		gs = f3
		gt = f4
		gu = f5
		goto s
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = y1
	if y1 != 0 {
		f6 = fH
		f7 = fJ
		f8 = fK
		f9 = fL
		ga = fM
		gb = fN
		gc = fO
		gd = fP
		ge = fQ
		gf = fR
		gg = fS
		gh = fT
		gi = fU
		gj = fV
		gk = fW
		gl = fX
		gm = fY
		gn = fZ
		gp = f0
		gq = f1
		gr = f2
		gs = f3
		gt = f4
		gu = f5
		goto s
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	f6 = fH
	f7 = fJ
	f8 = fK
	f9 = fL
	ga = fM
	gb = fN
	gc = fO
	gd = fP
	ge = fQ
	gf = fR
	gg = fS
	gh = fT
	gi = fU
	gj = fV
	gk = fW
	gl = fX
	gm = fY
	gn = fZ
	gp = f0
	gq = f1
	gr = f2
	gs = f3
	gt = f4
	gu = f5
s:
	if gp == 0 {
		gv = f6
		gw = f7
		gx = f8
		gy = f9
		gz = ga
		gA = gb
		gB = gc
		gC = gd
		gD = ge
		gE = gf
		gF = gg
		gG = gh
		gH = gi
		gI = gj
		gJ = gk
		gK = gl
		gL = gm
		gM = gn
		gN = gq
		gO = gr
		gP = gs
		gQ = gt
		gR = gu
		goto t
	}
	iQ = f6
	iR = f7
	iS = f8
	iT = f9
	iU = ga
	iV = gb
	iW = gc
	iX = gd
	iY = ge
	iZ = gf
	i0 = gg
	i1 = gh
	i2 = gi
	i3 = gj
	i4 = gk
	i5 = gl
	i6 = gm
	i7 = gn
	i8 = gp
	i9 = gq
	ja = gr
	jb = gs
	jc = gt
	jd = gu
ci:
	y2 = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < y2 {
		gv = iQ
		gw = iR
		gx = iS
		gy = iT
		gz = iU
		gA = iV
		gB = iW
		gC = iX
		gD = iY
		gE = iZ
		gF = i0
		gG = i1
		gH = i2
		gI = i3
		gJ = i4
		gK = i5
		gL = i6
		gM = i7
		gN = i9
		gO = ja
		gP = jb
		gQ = jc
		gR = jd
		goto t
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = y3
	if y3 != 0 {
		gv = iQ
		gw = iR
		gx = iS
		gy = iT
		gz = iU
		gA = iV
		gB = iW
		gC = iX
		gD = iY
		gE = iZ
		gF = i0
		gG = i1
		gH = i2
		gI = i3
		gJ = i4
		gK = i5
		gL = i6
		gM = i7
		gN = i9
		gO = ja
		gP = jb
		gQ = jc
		gR = jd
		goto t
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
	gv = iQ
	gw = iR
	gx = iS
	gy = iT
	gz = iU
	gA = iV
	gB = iW
	gC = iX
	gD = iY
	gE = iZ
	gF = i0
	gG = i1
	gH = i2
	gI = i3
	gJ = i4
	gK = i5
	gL = i6
	gM = i7
	gN = i9
	gO = ja
	gP = jb
	gQ = jc
	gR = jd
t:
	if gM == 0 {
		cI = gv
		jB = gw
		jC = gx
		jD = gy
		jE = gz
		jF = gA
		jG = gB
		jH = gC
		jI = gD
		jJ = gE
		jK = gF
		jL = gG
		jM = gH
		jN = gI
		jO = gJ
		jP = gK
		jQ = gL
		jR = gN
		jS = gO
		jT = gP
		jU = gQ
		cJ = gR
		goto u
	}
	je = gv
	jf = gw
	jg = gx
	jh = gy
	ji = gz
	jj = gA
	jk = gB
	jl = gC
	jm = gD
	jn = gE
	jo = gF
	jp = gG
	jq = gH
	jr = gI
	js = gJ
	jt = gK
	ju = gL
	jv = gM
	jw = gN
	jx = gO
	jy = gP
	jz = gQ
	jA = gR
cj:
	y4 = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < y4 {
		cI = je
		jB = jf
		jC = jg
		jD = jh
		jE = ji
		jF = jj
		jG = jk
		jH = jl
		jI = jm
		jJ = jn
		jK = jo
		jL = jp
		jM = jq
		jN = jr
		jO = js
		jP = jt
		jQ = ju
		jR = jw
		jS = jx
		jT = jy
		jU = jz
		cJ = jA
		goto u
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = y5
	if y5 != 0 {
		cI = je
		jB = jf
		jC = jg
		jD = jh
		jE = ji
		jF = jj
		jG = jk
		jH = jl
		jI = jm
		jJ = jn
		jK = jo
		jL = jp
		jM = jq
		jN = jr
		jO = js
		jP = jt
		jQ = ju
		jR = jw
		jS = jx
		jT = jy
		jU = jz
		cJ = jA
		goto u
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
	cI = je
	jB = jf
	jC = jg
	jD = jh
	jE = ji
	jF = jj
	jG = jk
	jH = jl
	jI = jm
	jJ = jn
	jK = jo
	jL = jp
	jM = jq
	jN = jr
	jO = js
	jP = jt
	jQ = ju
	jR = jw
	jS = jx
	jT = jy
	jU = jz
	cJ = jA
u:
	if cJ == 0 {
		goto v
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < y6 {
		goto v
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = y7
	if y7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
v:
	if cI == 0 {
		goto w
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < y8 {
		goto w
	}
	y9 = y8 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = y9
	if y9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
w:
	y = jJ
	z = jB
	A = jC
	B = jD
	C = jE
	D = jF
	E = jI
	F = jG
	G = jH
	H = jK
	I = jL
	J = jM
	K = jN
	L = jO
	N = jP
	O = jQ
	P = jR
	Q = jS
	R = jT
	S = jU
a:
	ze = m.G1
	Fn2215(m, ze+64837, G, ze+741)
	a = m.M
	dP = y
	dQ = z
	dR = A
	mI = 0
	dS = B
	mJ = C
	gS = D
	dT = E
	dU = F
	dV = H
	dW = I
	dX = J
	dY = K
	dZ = L
	d0 = N
	d1 = O
	d2 = P
	d3 = Q
	d4 = R
	d5 = S
aD:
	if dT == 0 {
		goto x
	}
	zf = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < zf {
		goto x
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = zg
	if zg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
x:
	if dP == 0 {
		goto y
	}
	zh = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < zh {
		goto y
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = zi
	if zi != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
y:
	if dV == 0 {
		goto z
	}
	zj = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < zj {
		goto z
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = zk
	if zk != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
z:
	if dR == 0 {
		goto A
	}
	zl = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < zl {
		goto A
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = zm
	if zm != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
A:
	if dS == 0 {
		goto B
	}
	zn = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < zn {
		goto B
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = zo
	if zo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
B:
	if dX == 0 {
		goto C
	}
	zp = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < zp {
		goto C
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = zq
	if zq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
C:
	if dW == 0 {
		goto D
	}
	zr = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < zr {
		goto D
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = zs
	if zs != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
D:
	if dY == 0 {
		goto E
	}
	zt = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < zt {
		goto E
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = zu
	if zu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
E:
	if dZ == 0 {
		goto F
	}
	zv = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < zv {
		goto F
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = zw
	if zw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
F:
	if d0 == 0 {
		goto G
	}
	zx = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < zx {
		goto G
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = zy
	if zy != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
G:
	if d1 == 0 {
		goto H
	}
	zz = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < zz {
		goto H
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = zA
	if zA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
H:
	if d2 == 0 {
		goto I
	}
	zB = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < zB {
		goto I
	}
	zC = zB + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = zC
	if zC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
I:
	if d3 == 0 {
		goto J
	}
	zD = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < zD {
		goto J
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = zE
	if zE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
J:
	if d4 == 0 {
		goto K
	}
	zF = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < zF {
		goto K
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = zG
	if zG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
K:
	if d5 == 0 {
		goto L
	}
	zH = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < zH {
		goto L
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = zI
	if zI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
L:
	if dQ == 0 {
		goto M
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < zJ {
		goto M
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = zK
	if zK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
M:
	if dU == 0 {
		goto N
	}
	zL = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < zL {
		goto N
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = zM
	if zM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
N:
	zN = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < zN {
		goto aE
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = zO
	if zO != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
aE:
	m.G0 = mJ + 96
	return mI
aF:
	ae = 0
	y = ae
	z = za
	A = ae
	B = ae
	C = c
	D = zb
	E = ae
	F = zc
	G = zd
	H = ae
	I = ae
	J = ae
	K = ae
	L = ae
	N = ae
	O = ae
	P = ae
	Q = ae
	R = ae
	S = ae
	goto a
b:
	za = 0
	zb = X
	zc = Y
	zd = Z
	goto aF
az:
	jV = 0
	zS = *(*int32)(unsafe.Add(a, uint32(gT)+152))
	mO = m.T0[zS].(func(*base.Module, int32, int32) int32)(m, gT, jV)
	a = m.M
	if mO != 0 {
		b = mO
		goto b3
	}
	mP = 1850
	mQ = m.G5
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < mR {
		X = mQ
		Y = jV
		Z = mP
		goto b
	}
	mS = m.G5
	*(*int32)(unsafe.Add(a, uint32(mS))) = mR + 1
	X = mS
	Y = jV
	Z = mP
	goto b
O:
	X = b
	Y = 0
	Z = 1860
	goto b
b8:
	mZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if mZ == 0 {
		goto ck
	}
	zV = m.G15
	zW = *(*int32)(unsafe.Add(a, uint32(zV)))
	zX = m.Env.PyErr_GivenExceptionMatches(m, mZ, zW)
	a = m.M
	if zX == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ck:
	m0 = Fn2218(m, jW)
	a = m.M
	if m0 == 0 {
		goto O
	}
	bb = m0
	goto aA
b9:
	z1 = m.Env.PyObject_GetAttr(m, bb, m1)
	a = m.M
	a3 = z1
	goto ca
aG:
	n = 0
	fH = n
	fI = yY
	fJ = n
	fK = n
	fL = n
	fM = c
	fN = b
	fO = n
	fP = yZ
	fQ = n
	fR = n
	fS = n
	fT = n
	fU = n
	fV = n
	fW = n
	fX = n
	fY = n
	fZ = n
	f0 = n
	f1 = n
	f2 = n
	f3 = n
	f4 = n
	f5 = n
	goto aC
aH:
	yY = a3
	yZ = 1860
	goto aG
j:
	if dv == 0 {
		cj = dr
		ck = ds
		cl = dt
		cm = du
		cn = dw
		co = c
		cp = b
		cq = dx
		cr = dy
		cs = dz
		ct = dA
		cu = dB
		cv = dC
		cw = dD
		cx = dE
		cy = dF
		cz = dG
		cA = dH
		cB = dI
		cC = dJ
		cD = dK
		cE = dL
		cF = dM
		cG = dN
		cH = dO
		goto i
	}
	fj = dr
	fk = ds
	fl = dt
	fm = du
	fn = dv
	fo = dw
	fp = dx
	fq = dy
	fr = dz
	fs = dA
	ft = dB
	fu = dC
	fv = dD
	fw = dE
	fx = dF
	fy = dG
	fz = dH
	fA = dI
	fB = dJ
	fC = dK
	fD = dL
	fE = dM
	fF = dN
	fG = dO
	goto aB
P:
	x = 0
	dr = x
	ds = p
	dt = x
	du = x
	dv = aA
	dw = x
	dx = x
	dy = mG
	dz = bo
	dA = bp
	dB = x
	dC = x
	dD = x
	dE = x
	dF = x
	dG = x
	dH = x
	dI = x
	dJ = mH
	dK = x
	dL = x
	dM = x
	dN = x
	dO = x
	goto j
aI:
	yw = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < yw {
		dr = ir
		ds = is
		dt = it
		du = iu
		dv = iv
		dw = iw
		dx = ix
		dy = iy
		dz = iz
		dA = iA
		dB = iB
		dC = iC
		dD = iD
		dE = iE
		dF = iF
		dG = iG
		dH = iH
		dI = iI
		dJ = iK
		dK = iL
		dL = iM
		dM = iN
		dN = iO
		dO = iP
		goto j
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = yx
	if yx != 0 {
		dr = ir
		ds = is
		dt = it
		du = iu
		dv = iv
		dw = iw
		dx = ix
		dy = iy
		dz = iz
		dA = iA
		dB = iB
		dC = iC
		dD = iD
		dE = iE
		dF = iF
		dG = iG
		dH = iH
		dI = iI
		dJ = iK
		dK = iL
		dL = iM
		dM = iN
		dN = iO
		dO = iP
		goto j
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
	dr = ir
	ds = is
	dt = it
	du = iu
	dv = iv
	dw = iw
	dx = ix
	dy = iy
	dz = iz
	dA = iA
	dB = iB
	dC = iC
	dD = iD
	dE = iE
	dF = iF
	dG = iG
	dH = iH
	dI = iI
	dJ = iK
	dK = iL
	dL = iM
	dM = iN
	dN = iO
	dO = iP
	goto j
Q:
	if ik == 0 {
		dr = h1
		ds = h2
		dt = h3
		du = h4
		dv = h5
		dw = h6
		dx = h7
		dy = h8
		dz = h9
		dA = ia
		dB = ib
		dC = ic
		dD = id
		dE = ie
		dF = ig
		dG = ih
		dH = ii
		dI = ij
		dJ = il
		dK = im
		dL = in
		dM = io
		dN = ip
		dO = iq
		goto j
	}
	ir = h1
	is = h2
	it = h3
	iu = h4
	iv = h5
	iw = h6
	ix = h7
	iy = h8
	iz = h9
	iA = ia
	iB = ib
	iC = ic
	iD = id
	iE = ie
	iF = ig
	iG = ih
	iH = ii
	iI = ij
	iJ = ik
	iK = il
	iL = im
	iM = in
	iN = io
	iO = ip
	iP = iq
	goto aI
f:
	yu = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < yu {
		goto aJ
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = yv
	if yv != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aJ:
	h1 = 0
	h2 = c4
	h3 = dl
	h4 = c5
	h5 = c6
	h6 = c7
	h7 = dm
	h8 = c9
	h9 = da
	ia = db
	ib = dc
	ic = dd
	id = de
	ie = df
	ig = dg
	ih = dh
	ii = di
	ij = do
	ik = dp
	il = dq
	im = c3
	in = c8
	io = dj
	ip = dk
	iq = dn
	goto Q
R:
	w = 0
	if hK == w {
		h1 = w
		h2 = hL
		h3 = w
		h4 = hM
		h5 = hN
		h6 = hO
		h7 = w
		h8 = hP
		h9 = hQ
		ia = hR
		ib = hS
		ic = hT
		id = hU
		ie = hV
		ig = hW
		ih = hX
		ii = w
		ij = hY
		ik = hZ
		il = h0
		im = w
		in = w
		io = w
		ip = w
		iq = w
		goto Q
	}
	c3 = w
	bT = hK
	c4 = hL
	c5 = hM
	c6 = hN
	c7 = hO
	c8 = w
	c9 = hP
	da = hQ
	db = hR
	dc = hS
	dd = hT
	de = hU
	df = hV
	dg = hW
	dh = hX
	di = w
	dj = w
	dk = w
	dl = w
	dm = w
	dn = w
	do = hY
	dp = hZ
	dq = h0
	goto f
aK:
	yt = 0
	c3 = x8
	bT = x9
	c4 = ya
	c5 = yb
	c6 = yt
	c7 = yc
	c8 = yd
	c9 = ye
	da = d
	db = e
	dc = yf
	dd = yg
	de = yh
	df = yi
	dg = yj
	dh = yk
	di = yl
	dj = ym
	dk = yn
	dl = yo
	dm = yp
	dn = yq
	do = yr
	dp = ys
	dq = yt
	goto f
aL:
	W = 0
	x8 = W
	x9 = aJ
	ya = p
	yb = W
	yc = W
	yd = W
	ye = o1
	yf = kr
	yg = W
	yh = W
	yi = W
	yj = W
	yk = W
	yl = W
	ym = W
	yn = W
	yo = W
	yp = W
	yq = W
	yr = W
	ys = W
	goto aK
S:
	v = 0
	cj = v
	ck = p
	cl = v
	cm = v
	cn = v
	co = c
	cp = b
	cq = v
	cr = mE
	cs = d
	ct = e
	cu = mF
	cv = v
	cw = v
	cx = v
	cy = v
	cz = v
	cA = v
	cB = v
	cC = v
	cD = v
	cE = v
	cF = v
	cG = v
	cH = v
	goto i
T:
	x7 = 0
	y = e
	z = mq
	A = x7
	B = x7
	C = c
	D = b
	E = d
	F = mr
	G = ms
	H = mt
	I = mu
	J = mv
	K = mw
	L = mx
	N = my
	O = mz
	P = mA
	Q = mB
	R = mC
	S = mD
	goto a
k:
	mq = e6
	mr = e7
	ms = e8
	mt = e9
	mu = fa
	mv = 0
	mw = fb
	mx = fc
	my = fd
	mz = fe
	mA = ff
	mB = fg
	mC = fh
	mD = fi
	goto T
aM:
	mp = 0
	e6 = xX
	e7 = xY
	e8 = xZ
	e9 = x0
	fa = mp
	fb = mp
	fc = mp
	fd = x1
	fe = x2
	ff = x3
	fg = x4
	fh = x5
	fi = x6
	goto k
e:
	xX = ca
	xY = cb
	xZ = cc
	x0 = cd
	x1 = 0
	x2 = ce
	x3 = cf
	x4 = cg
	x5 = ch
	x6 = ci
	goto aM
c:
	c2 = 0
	ca = c2
	cb = ax
	cc = ay
	cd = az
	ce = c2
	cf = c2
	cg = c2
	ch = c2
	ci = c2
	goto e
aN:
	fH = xC
	fI = xD
	fJ = xE
	fK = xF
	fL = xG
	fM = c
	fN = b
	fO = xH
	fP = xI
	fQ = d
	fR = e
	fS = xJ
	fT = xK
	fU = xL
	fV = xM
	fW = xN
	fX = xO
	fY = xP
	fZ = xQ
	f0 = xR
	f1 = xS
	f2 = xT
	f3 = xU
	f4 = xV
	f5 = xW
	goto aC
aO:
	V = 0
	xC = V
	xD = br
	xE = V
	xF = V
	xG = V
	xH = V
	xI = 1889
	xJ = xA
	xK = V
	xL = V
	xM = V
	xN = V
	xO = V
	xP = V
	xQ = V
	xR = xB
	xS = V
	xT = V
	xU = V
	xV = V
	xW = V
	goto aN
o:
	wX = aa
	wY = aB
	wZ = hI
	w0 = pt
	w1 = d
	w2 = e
	w3 = hJ
	goto cd
aP:
	ad = 0
	xC = ad
	xD = bs
	xE = ad
	xF = aa
	xG = aC
	xH = ad
	xI = 1898
	xJ = wV
	xK = ad
	xL = ad
	xM = ad
	xN = ad
	xO = ad
	xP = ad
	xQ = ad
	xR = wW
	xS = ad
	xT = ad
	xU = ad
	xV = ad
	xW = ad
	goto aN
aQ:
	ir = wy
	is = wz
	it = wA
	iu = wB
	iv = wC
	iw = wD
	ix = wE
	iy = wF
	iz = d
	iA = e
	iB = wG
	iC = wH
	iD = wI
	iE = wJ
	iF = wK
	iG = wL
	iH = wM
	iI = wN
	iJ = wO
	iK = wP
	iL = wQ
	iM = wR
	iN = wS
	iO = wT
	iP = wU
	goto aI
aR:
	aw = 0
	wy = aw
	wz = wt
	wA = aw
	wB = aa
	wC = wu
	wD = aC
	wE = aw
	wF = wv
	wG = ww
	wH = aw
	wI = a4
	wJ = aw
	wK = aw
	wL = aw
	wM = aw
	wN = a5
	wO = a6
	wP = wx
	wQ = aw
	wR = aw
	wS = aw
	wT = aw
	wU = aw
	goto aQ
p:
	ws = 0
	wt = ws
	wu = hF
	wv = hG
	ww = hH
	wx = ws
	goto aR
cb:
	m3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < m3 {
		goto aS
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = m4
	if m4 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aS:
	m5 = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[2])))
	jX = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[5])))
	z3 = *(*int32)(unsafe.Add(a, uint32(jX)+12))
	d7 = m.Env.X_PyDict_GetItem_KnownHash(m, z2, jX, z3)
	a = m.M
	if d7 == 0 {
		goto cl
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < m6 {
		cK = d7
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = m6 + 1
	cK = d7
aT:
	z7 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	z8 = m.G28
	if z7 == z8 {
		goto cm
	}
	nd = -2147483647
	ne = c + 68
	d8 = a3
	cL = 0
cn:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cL
	nf = 0
	bU = Fn2205(m, d8, ne, nd, nf)
	a = m.M
	if cL == nf {
		goto U
	}
	ng = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ng {
		goto U
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = nh
	if nh != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
U:
	ni = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < ni {
		goto aU
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = nj
	if nj != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aU:
	nk = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < nk {
		goto aV
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = nl
	if nl != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
aV:
	if bU == 0 {
		goto O
	}
	z9 = m.G1
	nm = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[6])))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Aa = *(*int32)(unsafe.Add(a, uint32(j0)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(Aa)+76))
	if nn == 0 {
		goto co
	}
	Ab = m.T0[nn].(func(*base.Module, int32, int32, int32) int32)(m, j0, nm, bU)
	a = m.M
	no = Ab
cp:
	if 0 <= no {
		goto cq
	}
	gX = bU
	gY = 1860
	gZ = 0
V:
	o = 0
	lC = o
	lD = gX
	lE = o
	lF = o
	lG = o
	lH = gY
	lI = gZ
	lJ = o
	lK = o
	lL = o
	lM = o
	lN = o
	lO = o
	lP = o
	lQ = o
	lR = o
	lS = o
	lT = o
	lU = o
	lV = o
	lW = o
	lX = o
	lY = o
aW:
	uV = 0
	c3 = lC
	bT = lD
	c4 = uV
	c5 = lE
	c6 = uV
	c7 = lF
	c8 = lG
	c9 = lH
	da = lI
	db = lJ
	dc = lK
	dd = lL
	de = lM
	df = lN
	dg = lO
	dh = lP
	di = lQ
	dj = lR
	dk = lS
	dl = lT
	dm = lU
	dn = lV
	do = lW
	dp = lX
	dq = lY
	goto f
cl:
	m7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m7 == 0 {
		goto cr
	}
	z4 = m.G15
	z5 = *(*int32)(unsafe.Add(a, uint32(z4)))
	z6 = m.Env.PyErr_GivenExceptionMatches(m, m7, z5)
	a = m.M
	if z6 == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cr:
	m8 = Fn2218(m, jX)
	a = m.M
	if m8 == 0 {
		goto aH
	}
	cK = m8
	goto aT
cm:
	jY = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	jZ = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	m9 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < m9 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(jZ))) = m9 + 1
cs:
	na = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < na {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(jY))) = na + 1
ct:
	nb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < nb {
		goto aX
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = nc
	if nc != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aX:
	nd = 2
	ne = c + 64
	d8 = jY
	cL = jZ
	goto cn
co:
	Ac = m.Env.PyObject_SetAttr(m, j0, nm, bU)
	a = m.M
	no = Ac
	goto cp
aY:
	wm = wk
	wn = bt
	wo = 1924
	wp = d
	wq = e
	wr = wl
	goto cc
aZ:
	je = v1
	jf = v2
	jg = v3
	jh = v4
	ji = c
	jj = b
	jk = v5
	jl = v6
	jm = d
	jn = e
	jo = v7
	jp = v8
	jq = v9
	jr = wa
	js = wb
	jt = wc
	ju = wd
	jv = we
	jw = wf
	jx = wg
	jy = wh
	jz = wi
	jA = wj
	goto cj
W:
	mo = 0
	v1 = l8
	v2 = l9
	v3 = mo
	v4 = mo
	v5 = ma
	v6 = mb
	v7 = mc
	v8 = md
	v9 = mo
	wa = me
	wb = mf
	wc = mg
	wd = mh
	we = mi
	wf = mj
	wg = mk
	wh = ml
	wi = mm
	wj = mn
	goto aZ
l:
	a2 = 0
	l8 = a2
	l9 = a2
	ma = a2
	mb = 1931
	mc = e4
	md = q
	me = a2
	mf = a2
	mg = a2
	mh = a2
	mi = aM
	mj = a2
	mk = a2
	ml = a2
	mm = a2
	mn = e5
	goto W
a0:
	xd = vY
	xe = aN
	xf = vZ
	xg = 1938
	xh = d
	xi = e
	xj = v0
	xk = q
	xl = 0
	xm = T
	goto cf
q:
	vY = 0
	vZ = hD
	v0 = hE
	goto a0
a1:
	bn = 0
	l8 = bn
	l9 = bn
	ma = bn
	mb = 1948
	mc = vW
	md = q
	me = T
	mf = ab
	mg = bn
	mh = bn
	mi = bu
	mj = bn
	mk = bn
	ml = bn
	mm = bn
	mn = vX
	goto W
a2:
	vV = 0
	xo = vV
	xp = bw
	xq = vT
	xr = 1963
	xs = d
	xt = e
	xu = vU
	xv = q
	xw = vV
	xx = T
	xy = ab
	xz = aj
	goto cg
a3:
	lZ = 0
	iQ = lZ
	iR = vC
	iS = vD
	iT = vE
	iU = c
	iV = b
	iW = vF
	iX = vG
	iY = d
	iZ = e
	i0 = vH
	i1 = vI
	i2 = vJ
	i3 = vK
	i4 = vL
	i5 = vM
	i6 = vN
	i7 = lZ
	i8 = vO
	i9 = vP
	ja = vQ
	jb = vR
	jc = vS
	jd = lZ
	goto ci
a4:
	vB = 0
	vC = vB
	vD = vm
	vE = vn
	vF = vB
	vG = vo
	vH = vp
	vI = vq
	vJ = vr
	vK = vs
	vL = vt
	vM = vu
	vN = vv
	vO = vw
	vP = vx
	vQ = vy
	vR = vz
	vS = vA
	goto a3
a5:
	vl = 0
	vm = u8
	vn = u9
	vo = va
	vp = vb
	vq = vc
	vr = vd
	vs = ve
	vt = vf
	vu = vg
	vv = vh
	vw = vi
	vx = vj
	vy = vk
	vz = vl
	vA = vl
	goto a4
a6:
	u7 = 0
	u8 = uW
	u9 = uX
	va = uY
	vb = uZ
	vc = u0
	vd = u1
	ve = u2
	vf = u3
	vg = u4
	vh = u5
	vi = u6
	vj = u7
	vk = u7
	goto a5
cu:
	Bi = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[7])))
	oC = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < oC {
		oD = km
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(km))) = oC + 1
	Bj = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[7])))
	oD = Bk
cv:
	*(*int32)(unsafe.Add(a, uint32(d9)+16)) = oD
	kn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	oE = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < oE {
		oF = kn
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(kn))) = oE + 1
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	oF = Bl
cw:
	*(*int32)(unsafe.Add(a, uint32(d9)+20)) = oF
	p = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if p != 0 {
		goto cx
	}
	k = 0
	c3 = k
	bT = cM
	c4 = d9
	c5 = k
	c6 = k
	c7 = k
	c8 = k
	c9 = oA
	da = oB
	db = k
	dc = k
	dd = k
	de = k
	df = k
	dg = k
	dh = k
	di = k
	dj = k
	dk = k
	dl = k
	dm = k
	dn = k
	do = k
	dp = k
	dq = k
	goto f
cq:
	np = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < np {
		goto a7
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = nq
	if nq != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
a7:
	Ad = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[8])))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ae = *(*int32)(unsafe.Add(a, uint32(j1)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(Ae)+76))
	if ns == 0 {
		goto cy
	}
	Af = m.T0[ns].(func(*base.Module, int32, int32, int32) int32)(m, j1, nr, l1)
	a = m.M
	nt = Af
cz:
	nu = 0
	if nu <= nt {
		goto cA
	}
	X = b
	Y = nu
	Z = 1863
	goto b
cy:
	Ag = m.Env.PyObject_SetAttr(m, j1, nr, l1)
	a = m.M
	nt = Ag
	goto cz
cA:
	Ah = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(Ah)+uint32(_consts[9])))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ai = *(*int32)(unsafe.Add(a, uint32(j2)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(Ai)+76))
	if nw == 0 {
		goto cB
	}
	Aj = m.T0[nw].(func(*base.Module, int32, int32, int32) int32)(m, j2, nv, l5)
	a = m.M
	nx = Aj
cC:
	ny = 0
	if ny <= nx {
		goto cD
	}
	X = b
	Y = ny
	Z = 1864
	goto b
cB:
	Ak = m.Env.PyObject_SetAttr(m, j2, nv, l5)
	a = m.M
	nx = Ak
	goto cC
cD:
	nz = m.G1
	nA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[10])))
	nB = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[11])))
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Al = *(*int32)(unsafe.Add(a, uint32(j3)+4))
	nC = *(*int32)(unsafe.Add(a, uint32(Al)+76))
	if nC == 0 {
		goto cE
	}
	Am = m.T0[nC].(func(*base.Module, int32, int32, int32) int32)(m, j3, nB, nA)
	a = m.M
	nD = Am
cF:
	nE = 0
	if nE <= nD {
		goto cG
	}
	X = b
	Y = nE
	Z = 1865
	goto b
cE:
	An = m.Env.PyObject_SetAttr(m, j3, nB, nA)
	a = m.M
	nD = An
	goto cF
cG:
	Ao = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[12])))
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ap = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(Ap)+76))
	if nG == 0 {
		goto cH
	}
	Aq = m.G5
	Ar = m.T0[nG].(func(*base.Module, int32, int32, int32) int32)(m, j4, nF, Aq)
	a = m.M
	nH = Ar
cI:
	nI = 0
	if nI <= nH {
		goto cJ
	}
	X = b
	Y = nI
	Z = 1866
	goto b
cH:
	As = m.G5
	At = m.Env.PyObject_SetAttr(m, j4, nF, As)
	a = m.M
	nH = At
	goto cI
cJ:
	Au = m.G1
	nJ = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[13])))
	nK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Av = *(*int32)(unsafe.Add(a, uint32(j5)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(Av)+76))
	if nL == 0 {
		goto cK
	}
	Aw = m.T0[nL].(func(*base.Module, int32, int32, int32) int32)(m, j5, nJ, nK)
	a = m.M
	nM = Aw
cL:
	nN = 0
	if nN <= nM {
		goto cM
	}
	X = b
	Y = nN
	Z = 1869
	goto b
cK:
	Ax = m.Env.PyObject_SetAttr(m, j5, nJ, nK)
	a = m.M
	nM = Ax
	goto cL
cM:
	Ay = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(Ay)+uint32(_consts[14])))
	nP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Az = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(Az)+76))
	if nQ == 0 {
		goto cN
	}
	AA = m.T0[nQ].(func(*base.Module, int32, int32, int32) int32)(m, j6, nO, nP)
	a = m.M
	nR = AA
cO:
	nS = 0
	if nS <= nR {
		goto cP
	}
	X = b
	Y = nS
	Z = 1870
	goto b
cN:
	AB = m.Env.PyObject_SetAttr(m, j6, nO, nP)
	a = m.M
	nR = AB
	goto cO
cP:
	AC = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[15])))
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AD = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(AD)+76))
	if nU == 0 {
		goto cQ
	}
	AE = m.T0[nU].(func(*base.Module, int32, int32, int32) int32)(m, j7, nT, l4)
	a = m.M
	nV = AE
cR:
	j8 = 0
	if j8 <= nV {
		goto cS
	}
	X = b
	Y = j8
	Z = 1871
	goto b
cQ:
	AF = m.Env.PyObject_SetAttr(m, j7, nT, l4)
	a = m.M
	nV = AF
	goto cR
cS:
	AG = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[16])))
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AH = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	nX = *(*int32)(unsafe.Add(a, uint32(AH)+72))
	if nX == 0 {
		goto cT
	}
	AI = m.T0[nX].(func(*base.Module, int32, int32) int32)(m, j9, nW)
	a = m.M
	aG = AI
cU:
	nY = 1874
	if aG == 0 {
		X = b
		Y = j8
		Z = nY
		goto b
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < nZ {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = nZ + 1
cV:
	ka = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ka
	AK = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aG
	bV = m.Env.PyObject_VectorcallMethod(m, AL, c+64, int32(-2147483647), ka)
	a = m.M
	n0 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < n0 {
		goto X
	}
	kb = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kb
	if kb != 0 {
		n2 = kb
		goto cW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	n1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < n1 {
		goto X
	}
	n2 = n1
cW:
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = n3
	if n3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
X:
	if bV != 0 {
		goto cX
	}
	za = ka
	zb = b
	zc = 0
	zd = nY
	goto aF
cT:
	AJ = m.Env.PyObject_GetAttr(m, j9, nW)
	a = m.M
	aG = AJ
	goto cU
cX:
	AM = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[18])))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AN = *(*int32)(unsafe.Add(a, uint32(kc)+4))
	n5 = *(*int32)(unsafe.Add(a, uint32(AN)+76))
	if n5 == 0 {
		goto cY
	}
	AO = m.T0[n5].(func(*base.Module, int32, int32, int32) int32)(m, kc, n4, bV)
	a = m.M
	n6 = AO
cZ:
	n7 = 0
	if n7 <= n6 {
		goto c0
	}
	gX = bV
	gY = 1874
	gZ = n7
	goto V
cY:
	AP = m.Env.PyObject_SetAttr(m, kc, n4, bV)
	a = m.M
	n6 = AP
	goto cZ
c0:
	n8 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < n8 {
		goto a8
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = n9
	if n9 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
a8:
	AQ = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[18])))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AR = *(*int32)(unsafe.Add(a, uint32(kd)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(AR)+72))
	if ob == 0 {
		goto c1
	}
	AS = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, kd, oa)
	a = m.M
	aH = AS
c2:
	oc = 1875
	if aH != 0 {
		goto c3
	}
	X = b
	Y = 0
	Z = oc
	goto b
c1:
	AT = m.Env.PyObject_GetAttr(m, kd, oa)
	a = m.M
	aH = AT
	goto c2
c3:
	od = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < od {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = od + 1
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l7
	AU = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aH
	ke = 0
	gW = m.Env.PyObject_VectorcallMethod(m, AV, c+64, int32(-2147483646), ke)
	a = m.M
	oe = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < oe {
		goto Y
	}
	kf = oe + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kf
	if kf != 0 {
		og = kf
		goto c5
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	of = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < of {
		goto Y
	}
	og = of
c5:
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = oh
	if oh != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
Y:
	if gW == 0 {
		X = b
		Y = ke
		Z = oc
		goto b
	}
	oi = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < oi {
		goto a9
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = oj
	if oj != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
a9:
	AW = m.G1
	ok = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[18])))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AX = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	ol = *(*int32)(unsafe.Add(a, uint32(AX)+72))
	if ol == 0 {
		goto c6
	}
	AY = m.T0[ol].(func(*base.Module, int32, int32) int32)(m, kg, ok)
	a = m.M
	bc = AY
c7:
	if bc != 0 {
		goto c8
	}
	X = b
	Y = ke
	Z = 1877
	goto b
c6:
	AZ = m.Env.PyObject_GetAttr(m, kg, ok)
	a = m.M
	bc = AZ
	goto c7
c8:
	om = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	A0 = m.G9
	A1 = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[20])))
	if om == A0 {
		goto c9
	}
	A2 = m.G22
	if om != A2 {
		goto da
	}
c9:
	A3 = Fn2467(m, bc, on)
	a = m.M
	kh = A3
db:
	if kh != 0 {
		goto dc
	}
	gX = bc
	gY = 1877
	gZ = 0
	goto V
da:
	A4 = m.Env.PyObject_GetItem(m, bc, on)
	a = m.M
	kh = A4
	goto db
dc:
	oo = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < oo {
		goto ba
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = op
	if op != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kh
	A5 = m.G1
	oq = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[18])))
	ki = *(*int32)(unsafe.Add(a, uint32(b)+68))
	A6 = *(*int32)(unsafe.Add(a, uint32(ki)+4))
	or = *(*int32)(unsafe.Add(a, uint32(A6)+72))
	if or == 0 {
		goto dd
	}
	A7 = m.T0[or].(func(*base.Module, int32, int32) int32)(m, ki, oq)
	a = m.M
	bd = A7
de:
	if bd != 0 {
		goto df
	}
	X = b
	Y = 0
	Z = 1878
	goto b
dd:
	A8 = m.Env.PyObject_GetAttr(m, ki, oq)
	a = m.M
	bd = A8
	goto de
df:
	os = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	A9 = m.G9
	Ba = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[7])))
	if os == A9 {
		goto dg
	}
	Bb = m.G22
	if os != Bb {
		goto dh
	}
dg:
	Bc = Fn2467(m, bd, ot)
	a = m.M
	kj = Bc
di:
	if kj != 0 {
		goto dj
	}
	yY = bd
	yZ = 1878
	goto aG
dh:
	Bd = m.Env.PyObject_GetItem(m, bd, ot)
	a = m.M
	kj = Bd
	goto di
dj:
	ou = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ou {
		goto bb
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ov
	if ov != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kj
	cM = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if cM == 0 {
		X = b
		Y = 0
		Z = 1879
		goto b
	}
	Be = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[20])))
	ow = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < ow {
		ox = kk
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(kk))) = ow + 1
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[20])))
	ox = Bg
dk:
	*(*int32)(unsafe.Add(a, uint32(cM)+16)) = ox
	kl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oy = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < oy {
		oz = kl
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(kl))) = oy + 1
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	oz = Bh
dl:
	*(*int32)(unsafe.Add(a, uint32(cM)+20)) = oz
	oA = 1879
	oB = 0
	d9 = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d9 != 0 {
		goto cu
	}
	gX = cM
	gY = oA
	gZ = oB
	goto V
cx:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = d9
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cM
	ea = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ea {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ea + 1
	if ea == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ea
	if ea != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Z:
	g0 = c + 68
	oG = 0
	ko = 16
	bo = oG
	bp = oG
dm:
	aA = *(*int32)(unsafe.Add(a, uint32(p+ko)))
	oH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oH {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = oH + 1
dn:
	oI = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	Bm = m.G21
	if oI == Bm {
		goto do
	}
	Bn = m.G5
	if aA == Bn {
		goto bc
	}
	oJ = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(oI)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = oJ + 50567
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = Bo
	Bp = m.G13
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)))
	Br = m.Env.PyErr_Format(m, Bq, oJ+18399, c+48)
	a = m.M
dp:
	mG = 1879
	mH = 0
	goto P
g:
	a1 = 0
	lC = a1
	lD = ak
	lE = cZ
	lF = a1
	lG = a1
	lH = c0
	lI = d
	lJ = e
	lK = c1
	lL = q
	lM = aO
	lN = T
	lO = ab
	lP = aj
	lQ = a1
	lR = a1
	lS = a1
	lT = a1
	lU = a1
	lV = a1
	lW = a1
	lX = a1
	lY = aP
	goto aW
bd:
	ax = 0
	ay = uT
	az = uU
	goto c
r:
	hC = 0
	l8 = hq
	l9 = hr
	ma = hs
	mb = ht
	mc = hu
	md = hC
	me = hC
	mf = hC
	mg = hC
	mh = hv
	mi = hw
	mj = hx
	mk = hy
	ml = hz
	mm = hA
	mn = hB
	goto W
be:
	bS = 0
	hq = bS
	hr = bS
	hs = bS
	ht = 1994
	hu = uR
	hv = bS
	hw = by
	hx = bS
	hy = bS
	hz = bS
	hA = bS
	hB = uS
	goto r
m:
	cY = 0
	uW = cY
	uX = cY
	uY = 1999
	uZ = e2
	u0 = cY
	u1 = e3
	u2 = cY
	u3 = cY
	u4 = cY
	u5 = h
	u6 = aR
	goto a6
bf:
	cX = 0
	hq = cX
	hr = cX
	hs = cX
	ht = 2009
	hu = uP
	hv = h
	hw = bz
	hx = i
	hy = cX
	hz = cX
	hA = cX
	hB = uQ
	goto r
n:
	cW = 0
	u8 = cW
	u9 = cW
	va = 2022
	vb = e0
	vc = cW
	vd = e1
	ve = cW
	vf = cW
	vg = cW
	vh = h
	vi = aS
	vj = i
	vk = l
	goto a5
bg:
	lB = 0
	hq = uM
	hr = lB
	hs = lB
	ht = 2025
	hu = uN
	hv = h
	hw = aT
	hx = i
	hy = l
	hz = s
	hA = lB
	hB = uO
	goto r
aa:
	uM = 0
	uN = lz
	uO = lA
	goto bg
bh:
	uM = uK
	uN = uL
	uO = 0
	goto bg
bi:
	cV = 0
	vm = cV
	vn = cV
	vo = 2028
	vp = uI
	vq = cV
	vr = uJ
	vs = cV
	vt = cV
	vu = cV
	vv = h
	vw = bA
	vx = i
	vy = l
	vz = s
	vA = U
	goto a4
bj:
	uH = 0
	hq = uF
	hr = ac
	hs = uH
	ht = 2033
	hu = uG
	hv = h
	hw = bB
	hx = i
	hy = l
	hz = s
	hA = U
	hB = uH
	goto r
bk:
	ly = 0
	vC = ac
	vD = uA
	vE = uB
	vF = aq
	vG = 2089
	vH = uC
	vI = uD
	vJ = uE
	vK = ly
	vL = ly
	vM = ly
	vN = h
	vO = bC
	vP = i
	vQ = l
	vR = s
	vS = U
	goto a3
bl:
	uz = 0
	wy = ue
	wz = uf
	wA = ug
	wB = uz
	wC = uh
	wD = uz
	wE = ui
	wF = uj
	wG = uk
	wH = ul
	wI = um
	wJ = un
	wK = uo
	wL = up
	wM = uq
	wN = ur
	wO = us
	wP = ut
	wQ = uu
	wR = uv
	wS = uw
	wT = ux
	wU = uy
	goto aQ
bm:
	eZ = 0
	ue = eZ
	uf = t7
	ug = ac
	uh = t8
	ui = aq
	uj = t9
	uk = ua
	ul = eZ
	um = aU
	un = eZ
	uo = eZ
	up = eZ
	uq = h
	ur = ub
	us = aV
	ut = uc
	uu = i
	uv = l
	uw = s
	ux = U
	uy = ud
	goto bl
d:
	lx = 0
	t7 = aX
	t8 = aY
	t9 = aZ
	ua = a0
	ub = lx
	uc = lx
	ud = lx
	goto bm
bn:
	t6 = 0
	c3 = i
	bT = tW
	c4 = g
	c5 = tX
	c6 = a9
	c7 = tY
	c8 = l
	c9 = tZ
	da = d
	db = e
	dc = t0
	dd = t1
	de = aU
	df = t2
	dg = t3
	dh = t4
	di = h
	dj = s
	dk = U
	dl = ac
	dm = aq
	dn = t5
	do = t6
	dp = aV
	dq = t6
	goto f
dq:
	tK = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < tK {
		goto bo
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = tL
	if tL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bo:
	JG = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	JH = m.G28
	if JG == JH {
		goto dr
	}
	hn = -2147483647
	b9 = bm
	eW = 0
	ho = g0
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eW
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = eS
	eX = Fn2205(m, b9, ho, hn, 0)
	a = m.M
	Fn2183(m, eW)
	a = m.M
	tQ = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < tQ {
		goto bp
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = tR
	if tR != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
bp:
	tS = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < tS {
		goto bq
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = tT
	if tT != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bq:
	JI = m.G5
	hp = 2113
	if eX == 0 {
		uT = hp
		uU = JI
		goto bd
	}
	eY = 0
	Fn2252(m, eX, eY, eY)
	a = m.M
	tU = *(*int32)(unsafe.Add(a, uint32(eX)))
	JJ = m.G5
	if tU <= 1073741823 {
		goto ds
	}
	au = 0
	y = e
	z = au
	A = au
	B = au
	C = c
	D = b
	E = d
	F = eY
	G = hp
	H = JJ
	I = au
	J = au
	K = au
	L = au
	N = au
	O = au
	P = au
	Q = au
	R = au
	S = au
	goto a
br:
	aE = 0
	ue = tC
	uf = tD
	ug = aE
	uh = tE
	ui = aE
	uj = tF
	uk = tG
	ul = aE
	um = aE
	un = aE
	uo = aE
	up = aE
	uq = aE
	ur = tH
	us = bm
	ut = tI
	uu = aE
	uv = aE
	uw = aE
	ux = aE
	uy = tJ
	goto bl
ac:
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[21])))
	JF = m.G5
	eS = m.Env.PyUnicode_Concat(m, JE, b8)
	a = m.M
	if eS != 0 {
		goto dq
	}
	eT = 0
	tC = b8
	tD = eT
	tE = eT
	tF = 2113
	tG = JF
	tH = eT
	tI = eT
	tJ = eT
	goto br
bc:
	Jz = m.G1
	JA = m.G13
	JB = *(*int32)(unsafe.Add(a, uint32(JA)))
	m.Env.PyErr_SetString(m, JB, Jz+51979)
	a = m.M
	JC = m.G5
	t = 0
	fj = t
	fk = p
	fl = t
	fm = t
	fn = JC
	fo = t
	fp = t
	fq = 1879
	fr = bo
	fs = bp
	ft = t
	fu = t
	fv = t
	fw = t
	fx = t
	fy = t
	fz = t
	fA = t
	fB = t
	fC = t
	fD = t
	fE = t
	fF = t
	fG = t
	goto aB
dt:
	pj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < pj {
		goto bs
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = pk
	if pk != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bs:
	BZ = m.G5
	pl = *(*int32)(unsafe.Add(a, uint32(BZ)))
	if 1073741823 < pl {
		goto du
	}
	B0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(B0))) = pl + 1
du:
	ku = 0
	B1 = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[22])))
	pm = Fn2343(m, l1, B2)
	a = m.M
	B3 = m.G5
	if ku <= pm {
		goto dv
	}
	ax = ku
	ay = 1886
	az = B3
	goto c
dw:
	BM = m.G5
	if d != BM {
		aJ = d
		goto dx
	}
	BN = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[23])))
	aJ = BO
dx:
	o0 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < o0 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = o0 + 1
dy:
	BP = m.G1
	o1 = 1881
	kr = 0
	g1 = m.Env.PyObject_Repr(m, e)
	a = m.M
	if g1 == kr {
		goto aL
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[24])))
	BR = *(*int32)(unsafe.Add(a, uint32(g1)+4))
	BS = m.G10
	if BR == BS {
		bq = g1
		goto dz
	}
	o2 = Fn2362(m, g1, BQ)
	a = m.M
	if o2 == 0 {
		goto aL
	}
	bq = o2
dz:
	BT = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = BU
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aJ
	o3 = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bq
	BV = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	BW = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	o4 = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	o5 = 25
	o6 = 31
	o7 = 2
	o8 = 7
	ec = Fn2363(m, c+64, 3, BV+BW+36, o4<<(uint(o5)%32)>>(uint(o6)%32)+int32(uint32(o4)>>(uint(o7)%32))&o8|(o3<<(uint(o5)%32)>>(uint(o6)%32)+int32(uint32(o3)>>(uint(o7)%32))&o8))
	a = m.M
	if ec != 0 {
		goto dA
	}
	u = 0
	c3 = u
	bT = aJ
	c4 = p
	c5 = u
	c6 = u
	c7 = u
	c8 = u
	c9 = o1
	da = d
	db = e
	dc = kr
	dd = u
	de = u
	df = u
	dg = u
	dh = u
	di = u
	dj = u
	dk = u
	dl = u
	dm = u
	dn = u
	do = u
	dp = u
	dq = bq
	goto f
dB:
	d = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	oN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < oN {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = oN + 1
dC:
	e = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	oO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < oO {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = oO + 1
dD:
	oP = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < oP {
		goto bt
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = oQ
	if oQ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bt:
	oR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BA = m.G10
	if oR == BA {
		goto bu
	}
	BB = m.G5
	if d == BB {
		goto bu
	}
	oS = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(oR)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = oS + 18771
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = BC
	BD = m.G13
	BE = *(*int32)(unsafe.Add(a, uint32(BD)))
	BF = m.Env.PyErr_Format(m, BE, oS+18399, c)
	a = m.M
	aI = 0
	hK = d
	hL = p
	hM = aI
	hN = aI
	hO = aI
	hP = 1879
	hQ = bo
	hR = bp
	hS = aI
	hT = aI
	hU = aI
	hV = aI
	hW = aI
	hX = aI
	hY = aI
	hZ = e
	h0 = aI
	goto R
dE:
	kp = 0
	oK = 1879
	if eb < kp {
		mG = oK
		mH = kp
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eb
	oL = m.G1
	if eb == 1 {
		goto dF
	}
	oM = 18628
dG:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = oL + oM
	Bx = m.G38
	By = *(*int32)(unsafe.Add(a, uint32(Bx)))
	Bz = m.Env.PyErr_Format(m, By, oL+37992, c+32)
	a = m.M
	mG = oK
	mH = kp
	goto P
do:
	Bs = m.G5
	if aA == Bs {
		goto bc
	}
	eb = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if eb == 2 {
		goto dB
	}
	if eb < 3 {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	Bt = m.G1
	Bu = m.G38
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)))
	Bw = m.Env.PyErr_Format(m, Bv, Bt+88972, c+16)
	a = m.M
	goto dp
dF:
	oM = 89434
	goto dG
bu:
	if bo == 0 {
		goto ad
	}
	oT = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < oT {
		goto ad
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = oU
	if oU != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ad:
	if bp == 0 {
		goto ae
	}
	oV = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < oV {
		goto ae
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = oW
	if oW != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ae:
	kq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	BG = *(*int32)(unsafe.Add(a, uint32(kq)+84))
	BH = m.G27
	if kq == BH {
		goto bv
	}
	if BG&16777216 != 0 {
		goto bv
	}
	BI = m.G27
	BJ = m.Env.PyType_IsSubtype(m, kq, BI)
	a = m.M
	if BJ == 0 {
		goto bw
	}
bv:
	oX = 0
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[10])))
	oY = Fn2446(m, e, BL)
	a = m.M
	if oX <= oY {
		goto dH
	}
	mE = 1880
	mF = oX
	goto S
bw:
	goto dw
dH:
	if oY == 0 {
		goto bw
	}
	oZ = ko + 4
	if oZ == 24 {
		goto dt
	}
	ko = oZ
	bo = d
	bp = e
	goto dm
dA:
	o9 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < o9 {
		goto bx
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pa
	if pa != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bx:
	pb = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < pb {
		goto by
	}
	pc = pb + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = pc
	if pc != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
by:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ks
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ec
	BX = m.G38
	BY = *(*int32)(unsafe.Add(a, uint32(BX)))
	ed = Fn2205(m, BY, c+92, -2147483647, ks)
	a = m.M
	pd = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < pd {
		goto bz
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = pe
	if pe != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
bz:
	pf = 1881
	if ed == 0 {
		mE = pf
		mF = ks
		goto S
	}
	kt = 0
	Fn2252(m, ed, kt, kt)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < pg {
		mE = pf
		mF = kt
		goto S
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ph
	pi = 1881
	f = 0
	if ph != 0 {
		cj = f
		ck = p
		cl = f
		cm = f
		cn = f
		co = c
		cp = b
		cq = f
		cr = pi
		cs = d
		ct = e
		cu = f
		cv = f
		cw = f
		cx = f
		cy = f
		cz = f
		cA = f
		cB = f
		cC = f
		cD = f
		cE = f
		cF = f
		cG = f
		cH = f
		goto i
	}
	yA = e
	yB = p
	yC = ed
	yD = d
	yE = pi
	yF = f
	yG = f
	yH = f
	yI = f
	yJ = f
	yK = f
	yL = f
	yM = f
	yN = f
	yO = f
	yP = f
	yQ = f
	yR = f
	yS = f
	yT = f
	yU = f
	yV = f
	yW = f
	yX = f
	goto ch
dv:
	if pm == 0 {
		goto dI
	}
	B4 = m.G5
	pn = *(*int32)(unsafe.Add(a, uint32(B4)))
	if 1073741823 < pn {
		goto dJ
	}
	B5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(B5))) = pn + 1
dJ:
	po = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = po
	br = m.Env.PyDict_New(m)
	a = m.M
	if br != 0 {
		goto dK
	}
	ax = ku
	ay = 1889
	az = po
	goto c
h:
	Jv = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[12])))
	lu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Jw = *(*int32)(unsafe.Add(a, uint32(lu)+4))
	tx = *(*int32)(unsafe.Add(a, uint32(Jw)+76))
	if tx == 0 {
		goto dL
	}
	Jx = m.T0[tx].(func(*base.Module, int32, int32, int32) int32)(m, lu, tw, ba)
	a = m.M
	ty = Jx
dM:
	if 0 <= ty {
		goto dN
	}
	y = e
	z = bE
	A = bF
	B = bG
	C = c
	D = b
	E = d
	F = bH
	G = 2115
	H = ba
	I = bI
	J = bJ
	K = bK
	L = bL
	N = bM
	O = bN
	P = bO
	Q = bP
	R = bQ
	S = bR
	goto a
af:
	Ju = m.G5
	m.Env.X_Py_Dealloc(m, Ju)
	a = m.M
	bE = lf
	bF = lg
	bG = lh
	bH = li
	ba = lj
	bI = lk
	bJ = ll
	bK = lm
	bL = ln
	bM = lo
	bN = lp
	bO = lq
	bP = lr
	bQ = ls
	bR = lt
	goto h
dO:
	Jt = m.G5
	tv = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(Jt))) = tv
	j = 0
	if tv != 0 {
		bE = j
		bF = aa
		bG = aC
		bH = j
		ba = g4
		bI = j
		bJ = a4
		bK = j
		bL = j
		bM = j
		bN = j
		bO = j
		bP = j
		bQ = j
		bR = j
		goto h
	}
	lf = j
	lg = aa
	lh = aC
	li = j
	lj = g4
	lk = j
	ll = a4
	lm = j
	ln = j
	lo = j
	lp = j
	lq = j
	lr = j
	ls = j
	lt = j
	goto af
dI:
	p6 = 0
	Dh = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[26])))
	p7 = Fn2343(m, l1, Di)
	a = m.M
	Dj = m.G5
	p8 = 1918
	if p6 <= p7 {
		goto dP
	}
	ah = 0
	y = e
	z = ah
	A = ah
	B = ah
	C = c
	D = b
	E = d
	F = p6
	G = p8
	H = Dj
	I = ah
	J = ah
	K = ah
	L = ah
	N = ah
	O = ah
	P = ah
	Q = ah
	R = ah
	S = ah
	goto a
dK:
	pp = 0
	pq = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[27])))
	B7 = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[28])))
	B8 = m.Env.PyDict_SetItem(m, br, B6, B7)
	a = m.M
	B9 = m.G5
	if B8 < pp {
		xA = B9
		xB = pp
		goto aO
	}
	ee = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[29])))
	Cb = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[2])))
	Cc = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[30])))
	Cd = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[31])))
	Ce = m.G5
	kv = 0
	aa = Fn2201(m, ee+632516, kv, Cd, b, Cc, Cb, Ca)
	a = m.M
	if aa == kv {
		xA = Ce
		xB = kv
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = br
	ef = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ef {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ef + 1
	if ef == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ef
	if ef != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ag:
	Cf = m.G5
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		af = 0
		y = e
		z = af
		A = aa
		B = af
		C = c
		D = b
		E = d
		F = af
		G = 1893
		H = Cf
		I = af
		J = af
		K = af
		L = af
		N = af
		O = af
		P = af
		Q = af
		R = af
		S = af
		goto a
	}
	pr = 0
	ps = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[32])))
	Ch = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[33])))
	Ci = m.Env.PyDict_SetItem(m, aB, Cg, Ch)
	a = m.M
	pt = 1893
	Cj = m.G5
	if Ci < pr {
		hI = pr
		hJ = Cj
		goto o
	}
	pu = 0
	pv = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[34])))
	Cl = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[35])))
	Cm = m.Env.PyDict_SetItem(m, aB, Ck, Cl)
	a = m.M
	Cn = m.G5
	if Cm < pu {
		hI = pu
		hJ = Cn
		goto o
	}
	pw = 0
	px = m.G1
	Co = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[36])))
	Cp = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[35])))
	Cq = m.Env.PyDict_SetItem(m, aB, Co, Cp)
	a = m.M
	Cr = m.G5
	if Cq < pw {
		hI = pw
		hJ = Cr
		goto o
	}
	py = 0
	pz = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[27])))
	Ct = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[28])))
	Cu = m.Env.PyDict_SetItem(m, aB, Cs, Ct)
	a = m.M
	Cv = m.G5
	if Cu < py {
		hI = py
		hJ = Cv
		goto o
	}
	eg = m.G1
	Cw = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[37])))
	Cx = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[2])))
	Cy = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[30])))
	Cz = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[38])))
	pA = 0
	CA = m.G5
	aC = Fn2201(m, eg+632532, pA, Cz, b, Cy, Cx, Cw)
	a = m.M
	if aC == 0 {
		w4 = aa
		w5 = aB
		w6 = 0
		w7 = pt
		w8 = d
		w9 = e
		xa = CA
		xb = pA
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+76)) = aB
	eh = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < eh {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = eh + 1
	if eh == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = eh
	if eh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ah:
	CB = m.G5
	bs = m.Env.PyDict_New(m)
	a = m.M
	if bs == 0 {
		aD = 0
		y = e
		z = aD
		A = aa
		B = aC
		C = c
		D = b
		E = d
		F = aD
		G = 1898
		H = CB
		I = aD
		J = aD
		K = aD
		L = aD
		N = aD
		O = aD
		P = aD
		Q = aD
		R = aD
		S = aD
		goto a
	}
	pB = 0
	pC = m.G1
	CC = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[27])))
	CD = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[28])))
	CE = m.Env.PyDict_SetItem(m, bs, CC, CD)
	a = m.M
	CF = m.G5
	if CE < pB {
		wV = CF
		wW = pB
		goto aP
	}
	ei = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[39])))
	CH = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[2])))
	CI = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[30])))
	CJ = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[40])))
	CK = m.G5
	kw = 0
	a4 = Fn2201(m, ei+632548, kw, CJ, b, CI, CH, CG)
	a = m.M
	if a4 == kw {
		wV = CK
		wW = kw
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(a4)+76)) = bs
	ej = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ej {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ej + 1
	if ej == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = ej
	if ej != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ai:
	CL = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[41])))
	CN = m.G5
	a5 = Fn2197(m, CM)
	a = m.M
	if a5 == 0 {
		aK = 0
		y = e
		z = aK
		A = aa
		B = aC
		C = c
		D = b
		E = d
		F = aK
		G = 1913
		H = CN
		I = aK
		J = a4
		K = aK
		L = aK
		N = aK
		O = aK
		P = aK
		Q = aK
		R = aK
		S = aK
		goto a
	}
	CO = m.G5
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		ag = 0
		v1 = ag
		v2 = ag
		v3 = aa
		v4 = aC
		v5 = ag
		v6 = 1914
		v7 = CO
		v8 = ag
		v9 = a4
		wa = ag
		wb = ag
		wc = ag
		wd = ag
		we = a5
		wf = ag
		wg = ag
		wh = ag
		wi = ag
		wj = ag
		goto aZ
	}
	pD = 0
	CP = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[42])))
	CR = m.Env.PyDict_SetItem(m, a6, CQ, aa)
	a = m.M
	CS = m.G5
	kx = 1914
	if CR < pD {
		hF = pD
		hG = kx
		hH = CS
		goto p
	}
	pE = 0
	CT = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[43])))
	CV = m.Env.PyDict_SetItem(m, a6, CU, aC)
	a = m.M
	CW = m.G5
	if CV < pE {
		hF = pE
		hG = kx
		hH = CW
		goto p
	}
	g2 = 0
	CX = m.G1
	CY = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[15])))
	CZ = m.Env.PyDict_SetItem(m, a6, CY, a4)
	a = m.M
	C0 = m.G5
	if CZ < g2 {
		hF = g2
		hG = kx
		hH = C0
		goto p
	}
	C1 = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[18])))
	ky = *(*int32)(unsafe.Add(a, uint32(b)+68))
	C2 = *(*int32)(unsafe.Add(a, uint32(ky)+4))
	pG = *(*int32)(unsafe.Add(a, uint32(C2)+72))
	if pG == 0 {
		goto dQ
	}
	C3 = m.T0[pG].(func(*base.Module, int32, int32) int32)(m, ky, pF)
	a = m.M
	be = C3
dR:
	C5 = m.G5
	pH = 1915
	if be == 0 {
		hF = g2
		hG = pH
		hH = C5
		goto p
	}
	pI = *(*int32)(unsafe.Add(a, uint32(be)+4))
	C6 = m.G9
	C7 = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[44])))
	if pI == C6 {
		goto dS
	}
	C8 = m.G22
	if pI != C8 {
		goto dT
	}
dS:
	C9 = Fn2467(m, be, pJ)
	a = m.M
	bW = C9
dU:
	Db = m.G5
	if bW != 0 {
		goto dV
	}
	wt = 0
	wu = g2
	wv = pH
	ww = Db
	wx = be
	goto aR
dQ:
	C4 = m.Env.PyObject_GetAttr(m, ky, pF)
	a = m.M
	be = C4
	goto dR
dT:
	Da = m.Env.PyObject_GetItem(m, be, pJ)
	a = m.M
	bW = Da
	goto dU
dV:
	pK = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < pK {
		goto bA
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = pL
	if pL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bA:
	Dc = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	Dd = m.G28
	if Dc == Dd {
		goto dW
	}
	g3 = 0
	pQ = g0
	pR = -2147483648
	cN = a5
dX:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bW
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g3
	De = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[45])))
	if bX == 0 {
		p1 = bW
		p2 = g3
		p3 = cN
		p4 = a6
		goto dY
	}
	pS = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < pS {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = pS + 1
dZ:
	g4 = m.Env.PyObject_Vectorcall(m, cN, pQ, pR, bX)
	a = m.M
	Fn2183(m, g3)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < pT {
		goto bB
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = pU
	if pU != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bB:
	pV = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < pV {
		goto bC
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = pW
	if pW != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bC:
	pX = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < pX {
		goto bD
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = pY
	if pY != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bD:
	pZ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < pZ {
		goto bE
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = p0
	if p0 != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bE:
	if g4 != 0 {
		goto d0
	}
	g5 = 0
	p1 = g5
	p2 = g5
	p3 = g5
	p4 = g5
dY:
	Df = m.G5
	cO = 0
	hK = p1
	hL = p2
	hM = aa
	hN = cO
	hO = aC
	hP = 1913
	hQ = d
	hR = e
	hS = Df
	hT = cO
	hU = a4
	hV = cO
	hW = cO
	hX = cO
	hY = p3
	hZ = p4
	h0 = cO
	goto R
dW:
	kz = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	kA = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	pM = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < pM {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(kA))) = pM + 1
d1:
	pN = *(*int32)(unsafe.Add(a, uint32(kz)))
	if 1073741823 < pN {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(kz))) = pN + 1
d2:
	pO = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < pO {
		goto bF
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = pP
	if pP != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bF:
	g3 = kA
	pQ = c + 64
	pR = 1
	cN = kz
	goto dX
d0:
	Dg = m.G5
	p5 = *(*int32)(unsafe.Add(a, uint32(Dg)))
	if p5 <= 1073741823 {
		goto dO
	}
	aL = 0
	bE = aL
	bF = aa
	bG = aC
	bH = aL
	ba = g4
	bI = aL
	bJ = a4
	bK = aL
	bL = aL
	bM = aL
	bN = aL
	bO = aL
	bP = aL
	bQ = aL
	bR = aL
	goto h
dP:
	if p7 != 0 {
		goto bG
	}
	p9 = 0
	Dk = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(Dk)+uint32(_consts[46])))
	qa = Fn2343(m, l1, Dl)
	a = m.M
	Dm = m.G5
	if p9 <= qa {
		goto d3
	}
	ai = 0
	y = e
	z = ai
	A = ai
	B = ai
	C = c
	D = b
	E = d
	F = p9
	G = p8
	H = Dm
	I = ai
	J = ai
	K = ai
	L = ai
	N = ai
	O = ai
	P = ai
	Q = ai
	R = ai
	S = ai
	goto a
d4:
	I5 = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[6])))
	lb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	I6 = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(I6)+72))
	if tk == 0 {
		goto d5
	}
	I7 = m.T0[tk].(func(*base.Module, int32, int32) int32)(m, lb, tj)
	a = m.M
	aW = I7
d6:
	I9 = m.G5
	tl = 2112
	if aW != 0 {
		goto d7
	}
	as = 0
	y = e
	z = as
	A = as
	B = as
	C = c
	D = b
	E = d
	F = hb
	G = tl
	H = I9
	I = as
	J = as
	K = as
	L = as
	N = as
	O = as
	P = as
	Q = as
	R = as
	S = as
	goto a
d8:
	I4 = m.G5
	ti = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(I4))) = ti
	ar = 0
	if ti == ar {
		lf = ac
		lg = ar
		lh = ar
		li = aq
		lj = hj
		lk = ar
		ll = aU
		lm = ar
		ln = ar
		lo = ar
		lp = h
		lq = i
		lr = l
		ls = s
		lt = U
		goto af
	}
	bE = ac
	bF = ar
	bG = ar
	bH = aq
	ba = hj
	bI = ar
	bJ = aU
	bK = ar
	bL = ar
	bM = ar
	bN = h
	bO = i
	bP = l
	bQ = s
	bR = U
	goto h
bH:
	th = 0
	bE = s4
	bF = th
	bG = th
	bH = s5
	ba = s6
	bI = s7
	bJ = s8
	bK = s9
	bL = ta
	bM = tb
	bN = tc
	bO = td
	bP = te
	bQ = tf
	bR = tg
	goto h
d9:
	hb = 0
	Fm = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[47])))
	ra = Fn2343(m, l1, Fn)
	a = m.M
	Fo = m.G5
	if hb <= ra {
		goto ea
	}
	ax = hb
	ay = 1979
	az = Fo
	goto c
bG:
	Dn = m.G5
	kB = 0
	qb = m.Env.PyList_New(m, kB)
	a = m.M
	if qb != 0 {
		goto eb
	}
	ax = kB
	ay = 1919
	az = Dn
	goto c
d3:
	if qa == 0 {
		goto d9
	}
	goto bG
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qb
	Do = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[10])))
	qc = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < qc {
		qd = kC
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(kC))) = qc + 1
	Dp = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[10])))
	qd = Dq
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = qd
	Dr = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(Dr)+uint32(_consts[10])))
	qe = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < qe {
		qf = kD
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(kD))) = qe + 1
	Ds = m.G1
	Dt = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[10])))
	qf = Dt
ed:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = qf
	Du = m.G5
	qg = *(*int32)(unsafe.Add(a, uint32(Du)))
	if 1073741823 < qg {
		goto ee
	}
	Dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(Dv))) = qg + 1
ee:
	qh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = qh
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == 0 {
		ax = kB
		ay = 1924
		az = qh
		goto c
	}
	qi = 0
	qj = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[27])))
	Dx = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[28])))
	Dy = m.Env.PyDict_SetItem(m, bt, Dw, Dx)
	a = m.M
	Dz = m.G5
	if Dy < qi {
		wk = qi
		wl = Dz
		goto aY
	}
	ek = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[48])))
	DB = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[2])))
	DC = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[30])))
	DD = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[49])))
	kE = 0
	DE = m.G5
	q = Fn2201(m, ek+632564, kE, DD, b, DC, DB, DA)
	a = m.M
	if q == kE {
		wk = kE
		wl = DE
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = bt
	el = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < el {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = el + 1
	if el == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = el
	if el != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aj:
	DF = m.G5
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		a7 = 0
		e6 = a7
		e7 = a7
		e8 = 1931
		e9 = DF
		fa = q
		fb = a7
		fc = a7
		fd = a7
		fe = a7
		ff = a7
		fg = a7
		fh = a7
		fi = a7
		goto k
	}
	qk = 0
	ql = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[32])))
	DH = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[33])))
	DI = m.Env.PyDict_SetItem(m, aM, DG, DH)
	a = m.M
	DJ = m.G5
	if DI < qk {
		e4 = DJ
		e5 = qk
		goto l
	}
	qm = 0
	qn = m.G1
	DK = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[34])))
	DL = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[35])))
	DM = m.Env.PyDict_SetItem(m, aM, DK, DL)
	a = m.M
	DN = m.G5
	if DM < qm {
		e4 = DN
		e5 = qm
		goto l
	}
	qo = 0
	qp = m.G1
	DO = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[36])))
	DP = *(*int32)(unsafe.Add(a, uint32(qp)+uint32(_consts[35])))
	DQ = m.Env.PyDict_SetItem(m, aM, DO, DP)
	a = m.M
	DR = m.G5
	if DQ < qo {
		e4 = DR
		e5 = qo
		goto l
	}
	qq = 0
	qr = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[27])))
	DT = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[28])))
	DU = m.Env.PyDict_SetItem(m, aM, DS, DT)
	a = m.M
	DV = m.G5
	if DU < qq {
		e4 = DV
		e5 = qq
		goto l
	}
	em = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[50])))
	DX = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[2])))
	DY = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[30])))
	DZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[51])))
	D0 = m.G5
	kF = 0
	T = Fn2201(m, em+632580, kF, DZ, b, DY, DX, DW)
	a = m.M
	if T == kF {
		e4 = D0
		e5 = kF
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(T)+76)) = aM
	en = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < en {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = en + 1
	if en == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = en
	if en != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ak:
	D1 = m.G5
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		bf = 0
		e6 = bf
		e7 = bf
		e8 = 1938
		e9 = D1
		fa = q
		fb = T
		fc = bf
		fd = bf
		fe = bf
		ff = bf
		fg = bf
		fh = bf
		fi = bf
		goto k
	}
	qs = 0
	qt = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[32])))
	D3 = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[33])))
	D4 = m.Env.PyDict_SetItem(m, aN, D2, D3)
	a = m.M
	D5 = m.G5
	if !(qs <= D4) {
		vY = qs
		vZ = 0
		v0 = D5
		goto a0
	}
	qu = 0
	qv = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[34])))
	D7 = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[35])))
	D8 = m.Env.PyDict_SetItem(m, aN, D6, D7)
	a = m.M
	D9 = m.G5
	if D8 < qu {
		hD = qu
		hE = D9
		goto q
	}
	qw = 0
	qx = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[36])))
	Eb = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[35])))
	Ec = m.Env.PyDict_SetItem(m, aN, Ea, Eb)
	a = m.M
	Ed = m.G5
	if Ec < qw {
		hD = qw
		hE = Ed
		goto q
	}
	qy = 0
	qz = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[27])))
	Ef = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[28])))
	Eg = m.Env.PyDict_SetItem(m, aN, Ee, Ef)
	a = m.M
	Eh = m.G5
	if Eg < qy {
		hD = qy
		hE = Eh
		goto q
	}
	eo = m.G1
	Ei = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[52])))
	Ej = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[2])))
	Ek = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[30])))
	El = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[53])))
	kG = 0
	Em = m.G5
	ab = Fn2201(m, eo+632596, kG, El, b, Ek, Ej, Ei)
	a = m.M
	if ab == kG {
		hD = kG
		hE = Em
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = aN
	ep = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ep {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ep + 1
	if ep == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = ep
	if ep != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
al:
	En = m.G5
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		bv = 0
		e6 = bv
		e7 = bv
		e8 = 1948
		e9 = En
		fa = q
		fb = T
		fc = ab
		fd = bv
		fe = bv
		ff = bv
		fg = bv
		fh = bv
		fi = bv
		goto k
	}
	qA = 0
	qB = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[27])))
	Ep = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[28])))
	Eq = m.Env.PyDict_SetItem(m, bu, Eo, Ep)
	a = m.M
	Er = m.G5
	if Eq < qA {
		vW = Er
		vX = qA
		goto a1
	}
	eq = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[54])))
	Et = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[2])))
	Eu = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[30])))
	Ev = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[55])))
	Ew = m.G5
	kH = 0
	aj = Fn2201(m, eq+632612, kH, Ev, b, Eu, Et, Es)
	a = m.M
	if aj == kH {
		vW = Ew
		vX = kH
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = bu
	er = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < er {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = er + 1
	if er == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = er
	if er != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
am:
	Ex = m.G5
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		bY = 0
		e6 = bY
		e7 = bY
		e8 = 1963
		e9 = Ex
		fa = q
		fb = T
		fc = ab
		fd = aj
		fe = bY
		ff = bY
		fg = bY
		fh = bY
		fi = bY
		goto k
	}
	qC = 0
	qD = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[27])))
	Ez = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[28])))
	EA = m.Env.PyDict_SetItem(m, bw, Ey, Ez)
	a = m.M
	EB = m.G5
	if EA < qC {
		vT = qC
		vU = EB
		goto a2
	}
	es = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[56])))
	ED = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[2])))
	EE = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[30])))
	EF = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[40])))
	kI = 0
	EG = m.G5
	aO = Fn2201(m, es+632628, kI, EF, b, EE, ED, EC)
	a = m.M
	if aO == kI {
		vT = kI
		vU = EG
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = bw
	et = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < et {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = et + 1
	if et == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = et
	if et != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
an:
	EH = m.G1
	EI = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[57])))
	EJ = m.G5
	aP = Fn2197(m, EI)
	a = m.M
	if aP == 0 {
		bZ = 0
		mq = bZ
		mr = bZ
		ms = 1968
		mt = EJ
		mu = q
		mv = aO
		mw = T
		mx = ab
		my = aj
		mz = bZ
		mA = bZ
		mB = bZ
		mC = bZ
		mD = bZ
		goto T
	}
	EK = m.G5
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		kJ = 0
		uW = kJ
		uX = kJ
		uY = 1970
		uZ = EK
		u0 = q
		u1 = aO
		u2 = T
		u3 = ab
		u4 = aj
		u5 = kJ
		u6 = aP
		goto a6
	}
	qE = 0
	EL = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[58])))
	EN = m.Env.PyDict_SetItem(m, ak, EM, q)
	a = m.M
	eu = 1970
	EO = m.G5
	if EN < qE {
		cZ = qE
		c0 = eu
		c1 = EO
		goto g
	}
	qF = 0
	EP = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[59])))
	ER = m.Env.PyDict_SetItem(m, ak, EQ, T)
	a = m.M
	ES = m.G5
	if ER < qF {
		cZ = qF
		c0 = eu
		c1 = ES
		goto g
	}
	qG = 0
	ET = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(ET)+uint32(_consts[60])))
	EV = m.Env.PyDict_SetItem(m, ak, EU, ab)
	a = m.M
	EW = m.G5
	if EV < qG {
		cZ = qG
		c0 = eu
		c1 = EW
		goto g
	}
	qH = 0
	EX = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[61])))
	EZ = m.Env.PyDict_SetItem(m, ak, EY, aj)
	a = m.M
	E0 = m.G5
	if EZ < qH {
		cZ = qH
		c0 = eu
		c1 = E0
		goto g
	}
	g6 = 0
	E1 = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[15])))
	E3 = m.Env.PyDict_SetItem(m, ak, E2, aO)
	a = m.M
	E4 = m.G5
	if E3 < g6 {
		cZ = g6
		c0 = eu
		c1 = E4
		goto g
	}
	E5 = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[18])))
	kK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	E6 = *(*int32)(unsafe.Add(a, uint32(kK)+4))
	qJ = *(*int32)(unsafe.Add(a, uint32(E6)+72))
	if qJ == 0 {
		goto ef
	}
	E7 = m.T0[qJ].(func(*base.Module, int32, int32) int32)(m, kK, qI)
	a = m.M
	bg = E7
eg:
	qK = 1976
	E9 = m.G5
	if bg == 0 {
		cZ = g6
		c0 = qK
		c1 = E9
		goto g
	}
	qL = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	Fa = m.G9
	Fb = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[44])))
	if qL == Fa {
		goto eh
	}
	Fc = m.G22
	if qL != Fc {
		goto ei
	}
eh:
	Fd = Fn2467(m, bg, qM)
	a = m.M
	b0 = Fd
ej:
	Ff = m.G5
	if b0 != 0 {
		goto ek
	}
	a8 = 0
	lC = a8
	lD = ak
	lE = g6
	lF = a8
	lG = a8
	lH = qK
	lI = d
	lJ = e
	lK = Ff
	lL = q
	lM = aO
	lN = T
	lO = ab
	lP = aj
	lQ = a8
	lR = a8
	lS = a8
	lT = a8
	lU = a8
	lV = a8
	lW = a8
	lX = bg
	lY = aP
	goto aW
ef:
	E8 = m.Env.PyObject_GetAttr(m, kK, qI)
	a = m.M
	bg = E8
	goto eg
ei:
	Fe = m.Env.PyObject_GetItem(m, bg, qM)
	a = m.M
	b0 = Fe
	goto ej
ek:
	qN = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < qN {
		goto bI
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = qO
	if qO != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
bI:
	Fg = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	Fh = m.G28
	if Fg == Fh {
		goto el
	}
	qT = -2147483648
	g7 = 0
	qU = g0
	cP = aP
em:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g7
	Fi = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[45])))
	if b1 == 0 {
		q4 = ak
		q5 = b0
		q6 = g7
		q7 = cP
		goto en
	}
	qV = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < qV {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = qV + 1
eo:
	g8 = m.Env.PyObject_Vectorcall(m, cP, qU, qT, b1)
	a = m.M
	Fn2183(m, g7)
	a = m.M
	qW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < qW {
		goto bJ
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = qX
	if qX != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bJ:
	qY = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < qY {
		goto bK
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = qZ
	if qZ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bK:
	q0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < q0 {
		goto bL
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = q1
	if q1 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bL:
	q2 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < q2 {
		goto bM
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = q3
	if q3 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bM:
	if g8 != 0 {
		goto ep
	}
	g9 = 0
	q4 = g9
	q5 = g9
	q6 = g9
	q7 = g9
en:
	Fj = m.G5
	ha = 0
	hK = q4
	hL = q5
	hM = ha
	hN = q6
	hO = ha
	hP = 1968
	hQ = d
	hR = e
	hS = Fj
	hT = q
	hU = aO
	hV = T
	hW = ab
	hX = aj
	hY = ha
	hZ = ha
	h0 = q7
	goto R
el:
	kL = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	kM = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	qP = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < qP {
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(kM))) = qP + 1
eq:
	qQ = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < qQ {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(kL))) = qQ + 1
er:
	qR = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < qR {
		goto bN
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = qS
	if qS != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bN:
	qT = 1
	g7 = kM
	qU = c + 64
	cP = kL
	goto em
ep:
	Fk = m.G5
	q8 = *(*int32)(unsafe.Add(a, uint32(Fk)))
	if !(q8 <= 1073741823) {
		b2 = 0
		s4 = b2
		s5 = b2
		s6 = g8
		s7 = q
		s8 = aO
		s9 = T
		ta = ab
		tb = aj
		tc = b2
		td = b2
		te = b2
		tf = b2
		tg = b2
		goto bH
	}
	Fl = m.G5
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(Fl))) = q9
	r = 0
	if q9 == r {
		lf = r
		lg = r
		lh = r
		li = r
		lj = g8
		lk = q
		ll = aO
		lm = T
		ln = ab
		lo = aj
		lp = r
		lq = r
		lr = r
		ls = r
		lt = r
		goto af
	}
	bE = r
	bF = r
	bG = r
	bH = r
	ba = g8
	bI = q
	bJ = aO
	bK = T
	bL = ab
	bM = aj
	bN = r
	bO = r
	bP = r
	bQ = r
	bR = r
	goto h
ea:
	if ra == 0 {
		goto d4
	}
	Fp = m.G5
	if l5 != Fp {
		goto es
	}
	Fq = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[6])))
	kN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fr = *(*int32)(unsafe.Add(a, uint32(kN)+4))
	rc = *(*int32)(unsafe.Add(a, uint32(Fr)+72))
	if rc == 0 {
		goto et
	}
	Fs = m.T0[rc].(func(*base.Module, int32, int32) int32)(m, kN, rb)
	a = m.M
	aQ = Fs
eu:
	Fu = m.G5
	rd = 1981
	if aQ != 0 {
		goto ev
	}
	al = 0
	y = e
	z = al
	A = al
	B = al
	C = c
	D = b
	E = d
	F = hb
	G = rd
	H = Fu
	I = al
	J = al
	K = al
	L = al
	N = al
	O = al
	P = al
	Q = al
	R = al
	S = al
	goto a
es:
	FJ = m.G5
	ru = 0
	rv = m.Env.PyList_New(m, ru)
	a = m.M
	if rv != 0 {
		goto ew
	}
	ax = ru
	ay = 1984
	az = FJ
	goto c
et:
	Ft = m.Env.PyObject_GetAttr(m, kN, rb)
	a = m.M
	aQ = Ft
	goto eu
ev:
	re = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < re {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = re + 1
ex:
	rf = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Fv
	Fw = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aQ
	kO = 0
	hc = m.Env.PyObject_VectorcallMethod(m, Fw, c+64, int32(-2147483646), kO)
	a = m.M
	rg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < rg {
		goto ao
	}
	kP = rg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = kP
	if kP != 0 {
		ri = kP
		goto ey
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	rh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < rh {
		goto ao
	}
	ri = rh
ey:
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = rj
	if rj != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ao:
	Fx = m.G5
	if hc == 0 {
		am = 0
		y = e
		z = am
		A = am
		B = am
		C = c
		D = b
		E = d
		F = kO
		G = rd
		H = Fx
		I = am
		J = am
		K = am
		L = am
		N = am
		O = am
		P = am
		Q = am
		R = am
		S = am
		goto a
	}
	rk = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < rk {
		goto bO
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = rl
	if rl != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
bO:
	Fy = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[64])))
	FA = m.G5
	ev = 1982
	bx = Fn2197(m, Fz)
	a = m.M
	if bx == 0 {
		an = 0
		y = e
		z = an
		A = an
		B = an
		C = c
		D = b
		E = d
		F = kO
		G = ev
		H = FA
		I = an
		J = an
		K = an
		L = an
		N = an
		O = an
		P = an
		Q = an
		R = an
		S = an
		goto a
	}
	FB = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	FC = m.G28
	if FB == FC {
		goto ez
	}
	hd = -2147483647
	b3 = bx
	he = g0
	ey = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ey
	FD = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = FE
	ez = Fn2205(m, b3, he, hd, 0)
	a = m.M
	Fn2183(m, ey)
	a = m.M
	rq = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < rq {
		goto bP
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = rr
	if rr != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bP:
	FF = m.G5
	if ez == 0 {
		uT = ev
		uU = FF
		goto bd
	}
	eA = 0
	Fn2252(m, ez, eA, eA)
	a = m.M
	rs = *(*int32)(unsafe.Add(a, uint32(ez)))
	FG = m.G5
	if rs <= 1073741823 {
		goto eA
	}
	ao = 0
	y = e
	z = ao
	A = ao
	B = ao
	C = c
	D = b
	E = d
	F = eA
	G = ev
	H = FG
	I = ao
	J = ao
	K = ao
	L = ao
	N = ao
	O = ao
	P = ao
	Q = ao
	R = ao
	S = ao
	goto a
ez:
	ew = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	rm = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < rm {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = rm + 1
eB:
	rn = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < rn {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = rn + 1
eC:
	kQ = 2
	kR = c + 64
	ro = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ro {
		hd = kQ
		b3 = ew
		he = kR
		ey = ex
		goto ap
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = rp
	if rp != 0 {
		hd = kQ
		b3 = ew
		he = kR
		ey = ex
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
	hd = kQ
	b3 = ew
	he = kR
	ey = ex
	goto ap
eA:
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = rt
	FH = m.G5
	if rt != 0 {
		ap = 0
		y = e
		z = ap
		A = ap
		B = ap
		C = c
		D = b
		E = d
		F = eA
		G = ev
		H = FH
		I = ap
		J = ap
		K = ap
		L = ap
		N = ap
		O = ap
		P = ap
		Q = ap
		R = ap
		S = ap
		goto a
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
	FI = m.G5
	ax = eA
	ay = ev
	az = FI
	goto c
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = rv
	FK = m.G5
	kS = 0
	rw = m.Env.PyList_New(m, kS)
	a = m.M
	if rw == 0 {
		ax = kS
		ay = 1985
		az = FK
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = rw
	FL = m.G5
	rx = m.Env.PyDict_New(m)
	a = m.M
	if rx == 0 {
		ax = kS
		ay = 1986
		az = FL
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rx
	FM = m.G5
	hf = *(*int32)(unsafe.Add(a, uint32(FM)))
	if hf < 1073741824 {
		goto eD
	}
	FN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = FN
bQ:
	FP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = FP
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	FQ = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[10])))
	rz = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < rz {
		rA = kT
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(kT))) = rz + 1
	FR = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(FR)+uint32(_consts[10])))
	rA = FS
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rA
	FT = m.G1
	kU = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[10])))
	rB = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < rB {
		rC = kU
		goto eF
	}
	*(*int32)(unsafe.Add(a, uint32(kU))) = rB + 1
	FU = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[10])))
	rC = FV
eF:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = rC
	FW = m.G5
	by = m.Env.PyDict_New(m)
	a = m.M
	if by != 0 {
		goto eG
	}
	ax = 0
	ay = 1994
	az = FW
	goto c
eD:
	ry = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ry
	*(*int32)(unsafe.Add(a, uint32(ry))) = hf + 1
	if hf == 1073741823 {
		goto bQ
	}
	FO = m.G5
	*(*int32)(unsafe.Add(a, uint32(FO))) = hf + 2
	goto bQ
eG:
	rD = 0
	rE = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[27])))
	FY = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[28])))
	FZ = m.Env.PyDict_SetItem(m, by, FX, FY)
	a = m.M
	F0 = m.G5
	if FZ < rD {
		uR = F0
		uS = rD
		goto be
	}
	eB = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[65])))
	F2 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[2])))
	F3 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[30])))
	F4 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[66])))
	F5 = m.G5
	kV = 0
	h = Fn2201(m, eB+632644, kV, F4, b, F3, F2, F1)
	a = m.M
	if h == kV {
		uR = F5
		uS = kV
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = by
	eC = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < eC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eC + 1
	if eC == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = eC
	if eC != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aq:
	F6 = m.G5
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		cQ = 0
		ca = cQ
		cb = cQ
		cc = 1999
		cd = F6
		ce = h
		cf = cQ
		cg = cQ
		ch = cQ
		ci = cQ
		goto e
	}
	rF = 0
	rG = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[32])))
	F8 = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[33])))
	F9 = m.Env.PyDict_SetItem(m, aR, F7, F8)
	a = m.M
	Ga = m.G5
	if F9 < rF {
		e2 = Ga
		e3 = rF
		goto m
	}
	rH = 0
	rI = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[34])))
	Gc = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[35])))
	Gd = m.Env.PyDict_SetItem(m, aR, Gb, Gc)
	a = m.M
	Ge = m.G5
	if Gd < rH {
		e2 = Ge
		e3 = rH
		goto m
	}
	rJ = 0
	rK = m.G1
	Gf = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[36])))
	Gg = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[35])))
	Gh = m.Env.PyDict_SetItem(m, aR, Gf, Gg)
	a = m.M
	Gi = m.G5
	if Gh < rJ {
		e2 = Gi
		e3 = rJ
		goto m
	}
	rL = 0
	rM = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[27])))
	Gk = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[28])))
	Gl = m.Env.PyDict_SetItem(m, aR, Gj, Gk)
	a = m.M
	Gm = m.G5
	if Gl < rL {
		e2 = Gm
		e3 = rL
		goto m
	}
	eD = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[67])))
	Go = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[2])))
	Gp = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[30])))
	Gq = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[68])))
	kW = 0
	Gr = m.G5
	i = Fn2201(m, eD+632660, kW, Gq, b, Gp, Go, Gn)
	a = m.M
	if i == kW {
		e2 = Gr
		e3 = kW
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i)+76)) = aR
	eE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < eE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eE + 1
	if eE == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = eE
	if eE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ar:
	Gs = m.G5
	bz = m.Env.PyDict_New(m)
	a = m.M
	if bz == 0 {
		eF = 0
		ca = eF
		cb = eF
		cc = 2009
		cd = Gs
		ce = h
		cf = i
		cg = eF
		ch = eF
		ci = eF
		goto e
	}
	rN = 0
	rO = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[27])))
	Gu = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[28])))
	Gv = m.Env.PyDict_SetItem(m, bz, Gt, Gu)
	a = m.M
	Gw = m.G5
	if Gv < rN {
		uP = Gw
		uQ = rN
		goto bf
	}
	eG = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[69])))
	Gy = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[2])))
	Gz = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[30])))
	GA = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[70])))
	GB = m.G5
	kX = 0
	l = Fn2201(m, eG+632676, kX, GA, b, Gz, Gy, Gx)
	a = m.M
	if l == kX {
		uP = GB
		uQ = kX
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(l)+76)) = bz
	eH = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < eH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = eH + 1
	if eH == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = eH
	if eH != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
as:
	GC = m.G5
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		hg = 0
		ca = hg
		cb = hg
		cc = 2022
		cd = GC
		ce = h
		cf = i
		cg = l
		ch = hg
		ci = hg
		goto e
	}
	rP = 0
	rQ = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[32])))
	GE = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[33])))
	GF = m.Env.PyDict_SetItem(m, aS, GD, GE)
	a = m.M
	GG = m.G5
	if GF < rP {
		e0 = GG
		e1 = rP
		goto n
	}
	rR = 0
	rS = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[34])))
	GI = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[35])))
	GJ = m.Env.PyDict_SetItem(m, aS, GH, GI)
	a = m.M
	GK = m.G5
	if GJ < rR {
		e0 = GK
		e1 = rR
		goto n
	}
	rT = 0
	rU = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[36])))
	GM = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[35])))
	GN = m.Env.PyDict_SetItem(m, aS, GL, GM)
	a = m.M
	GO = m.G5
	if GN < rT {
		e0 = GO
		e1 = rT
		goto n
	}
	rV = 0
	rW = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[27])))
	GQ = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[28])))
	GR = m.Env.PyDict_SetItem(m, aS, GP, GQ)
	a = m.M
	GS = m.G5
	if GR < rV {
		e0 = GS
		e1 = rV
		goto n
	}
	eI = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[71])))
	GU = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[2])))
	GV = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[30])))
	GW = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[72])))
	kY = 0
	GX = m.G5
	s = Fn2201(m, eI+632692, kY, GW, b, GV, GU, GT)
	a = m.M
	if s == kY {
		e0 = GX
		e1 = kY
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = aS
	eJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eJ + 1
	if eJ == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eJ
	if eJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
at:
	GY = m.G5
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		kZ = 0
		ca = kZ
		cb = kZ
		cc = 2025
		cd = GY
		ce = h
		cf = i
		cg = l
		ch = s
		ci = kZ
		goto e
	}
	rX = 0
	rY = m.G1
	GZ = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[32])))
	G2 = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[33])))
	G3 = m.Env.PyDict_SetItem(m, aT, GZ, G2)
	a = m.M
	G4 = m.G5
	if G3 < rX {
		lz = G4
		lA = rX
		goto aa
	}
	rZ = 0
	r0 = m.G1
	G6 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[34])))
	G7 = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[35])))
	G8 = m.Env.PyDict_SetItem(m, aT, G6, G7)
	a = m.M
	Ha = m.G5
	if G8 < rZ {
		lz = Ha
		lA = rZ
		goto aa
	}
	r1 = 0
	r2 = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[36])))
	Hc = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[35])))
	Hd = m.Env.PyDict_SetItem(m, aT, Hb, Hc)
	a = m.M
	He = m.G5
	if Hd < r1 {
		lz = He
		lA = r1
		goto aa
	}
	r3 = 0
	r4 = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[27])))
	Hg = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[28])))
	Hh = m.Env.PyDict_SetItem(m, aT, Hf, Hg)
	a = m.M
	Hi = m.G5
	if Hh < r3 {
		uK = r3
		uL = Hi
		goto bh
	}
	eK = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[73])))
	Hk = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[2])))
	Hl = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[30])))
	Hm = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[74])))
	Hn = m.G5
	k0 = 0
	U = Fn2201(m, eK+632708, k0, Hm, b, Hl, Hk, Hj)
	a = m.M
	if U == k0 {
		uK = k0
		uL = Hn
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = aT
	eL = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eL + 1
	if eL == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eL
	if eL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
au:
	Ho = m.G5
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA == 0 {
		r5 = 0
		ca = r5
		cb = r5
		cc = 2028
		cd = Ho
		ce = h
		cf = i
		cg = l
		ch = s
		ci = U
		goto e
	}
	r6 = 0
	r7 = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[27])))
	Hq = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[28])))
	Hr = m.Env.PyDict_SetItem(m, bA, Hp, Hq)
	a = m.M
	Hs = m.G5
	if Hr < r6 {
		uI = Hs
		uJ = r6
		goto bi
	}
	eM = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[75])))
	Hu = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[2])))
	Hv = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[30])))
	Hw = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[76])))
	k1 = 0
	Hx = m.G5
	ac = Fn2201(m, eM+632724, k1, Hw, b, Hv, Hu, Ht)
	a = m.M
	if ac == k1 {
		uI = Hx
		uJ = k1
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = bA
	eN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < eN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eN + 1
	if eN == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = eN
	if eN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
av:
	Hy = m.G5
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		ca = ac
		cb = 0
		cc = 2033
		cd = Hy
		ce = h
		cf = i
		cg = l
		ch = s
		ci = U
		goto e
	}
	r8 = 0
	r9 = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[27])))
	HA = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[28])))
	HB = m.Env.PyDict_SetItem(m, bB, Hz, HA)
	a = m.M
	HC = m.G5
	if HB < r8 {
		uF = r8
		uG = HC
		goto bj
	}
	eO = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[77])))
	HE = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[2])))
	HF = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[30])))
	HG = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[78])))
	HH = m.G5
	k2 = 0
	aq = Fn2201(m, eO+632740, k2, HG, b, HF, HE, HD)
	a = m.M
	if aq == k2 {
		uF = k2
		uG = HH
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = bB
	eP = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < eP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eP + 1
	if eP == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = eP
	if eP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aw:
	HI = m.G5
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		xX = ac
		xY = aq
		xZ = 2089
		x0 = HI
		x1 = 0
		x2 = h
		x3 = i
		x4 = l
		x5 = s
		x6 = U
		goto aM
	}
	sa = 0
	sb = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[27])))
	HK = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[28])))
	HL = m.Env.PyDict_SetItem(m, bC, HJ, HK)
	a = m.M
	HM = m.G5
	if !(sa <= HL) {
		k3 = 0
		uA = k3
		uB = k3
		uC = HM
		uD = k3
		uE = sa
		goto bk
	}
	eQ = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[79])))
	HO = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[2])))
	HP = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[30])))
	HQ = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[40])))
	sc = 0
	HR = m.G5
	aU = Fn2201(m, eQ+632756, sc, HQ, b, HP, HO, HN)
	a = m.M
	if aU == 0 {
		k4 = 0
		uA = k4
		uB = k4
		uC = HR
		uD = sc
		uE = k4
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = bC
	eR = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < eR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eR + 1
	if eR == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = eR
	if eR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ax:
	HS = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[80])))
	HU = m.G5
	aV = Fn2197(m, HT)
	a = m.M
	if aV == 0 {
		hh = 0
		mq = ac
		mr = aq
		ms = 2094
		mt = HU
		mu = hh
		mv = aU
		mw = hh
		mx = hh
		my = hh
		mz = h
		mA = i
		mB = l
		mC = s
		mD = U
		goto T
	}
	HV = m.G5
	bh = 2097
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		sd = 0
		aX = sd
		aY = sd
		aZ = bh
		a0 = HV
		goto d
	}
	se = 0
	HW = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[81])))
	HY = m.Env.PyDict_SetItem(m, g, HX, h)
	a = m.M
	HZ = m.G5
	if HY < se {
		aX = g
		aY = se
		aZ = bh
		a0 = HZ
		goto d
	}
	sf = 0
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[82])))
	H2 = m.Env.PyDict_SetItem(m, g, H1, i)
	a = m.M
	H3 = m.G5
	if H2 < sf {
		aX = g
		aY = sf
		aZ = bh
		a0 = H3
		goto d
	}
	sg = 0
	H4 = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[83])))
	H6 = m.Env.PyDict_SetItem(m, g, H5, l)
	a = m.M
	H7 = m.G5
	if H6 < sg {
		aX = g
		aY = sg
		aZ = bh
		a0 = H7
		goto d
	}
	sh = 0
	H8 = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[84])))
	Ia = m.Env.PyDict_SetItem(m, g, H9, s)
	a = m.M
	Ib = m.G5
	if Ia < sh {
		aX = g
		aY = sh
		aZ = bh
		a0 = Ib
		goto d
	}
	si = 0
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[85])))
	Ie = m.Env.PyDict_SetItem(m, g, Id, U)
	a = m.M
	If = m.G5
	if Ie < si {
		aX = g
		aY = si
		aZ = bh
		a0 = If
		goto d
	}
	sj = 0
	Ig = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[86])))
	Ii = m.Env.PyDict_SetItem(m, g, Ih, ac)
	a = m.M
	Ij = m.G5
	if Ii < sj {
		aX = g
		aY = sj
		aZ = bh
		a0 = Ij
		goto d
	}
	sk = 0
	Ik = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[87])))
	Im = m.Env.PyDict_SetItem(m, g, Il, aq)
	a = m.M
	In = m.G5
	if Im < sk {
		aX = g
		aY = sk
		aZ = bh
		a0 = In
		goto d
	}
	k5 = 0
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[15])))
	Iq = m.Env.PyDict_SetItem(m, g, Ip, aU)
	a = m.M
	Ir = m.G5
	if Iq < k5 {
		aX = g
		aY = k5
		aZ = bh
		a0 = Ir
		goto d
	}
	Is = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[18])))
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	It = *(*int32)(unsafe.Add(a, uint32(k6)+4))
	sm = *(*int32)(unsafe.Add(a, uint32(It)+72))
	if sm == 0 {
		goto eH
	}
	Iu = m.T0[sm].(func(*base.Module, int32, int32) int32)(m, k6, sl)
	a = m.M
	bi = Iu
eI:
	Iw = m.G5
	if bi != 0 {
		goto eJ
	}
	aX = g
	aY = k5
	aZ = 2106
	a0 = Iw
	goto d
eH:
	Iv = m.Env.PyObject_GetAttr(m, k6, sl)
	a = m.M
	bi = Iv
	goto eI
eJ:
	sn = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	Ix = m.G9
	Iy = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[44])))
	if sn == Ix {
		goto eK
	}
	Iz = m.G22
	if sn != Iz {
		goto eL
	}
eK:
	IA = Fn2467(m, bi, so)
	a = m.M
	a9 = IA
eM:
	IC = m.G5
	if a9 != 0 {
		goto eN
	}
	bD = 0
	x8 = i
	x9 = bi
	ya = g
	yb = bD
	yc = bD
	yd = l
	ye = 2106
	yf = IC
	yg = bD
	yh = aU
	yi = bD
	yj = bD
	yk = bD
	yl = h
	ym = s
	yn = U
	yo = ac
	yp = aq
	yq = bD
	yr = bD
	ys = aV
	goto aK
eL:
	IB = m.Env.PyObject_GetItem(m, bi, so)
	a = m.M
	a9 = IB
	goto eM
eN:
	sp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < sp {
		goto bR
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = sq
	if sq != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
bR:
	ID = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[18])))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	IE = *(*int32)(unsafe.Add(a, uint32(k7)+4))
	ss = *(*int32)(unsafe.Add(a, uint32(IE)+72))
	if ss == 0 {
		goto eO
	}
	IF = m.T0[ss].(func(*base.Module, int32, int32) int32)(m, k7, sr)
	a = m.M
	bj = IF
eP:
	IH = m.G5
	if bj != 0 {
		goto eQ
	}
	aX = g
	aY = a9
	aZ = 2107
	a0 = IH
	goto d
eO:
	IG = m.Env.PyObject_GetAttr(m, k7, sr)
	a = m.M
	bj = IG
	goto eP
eQ:
	st = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	II = m.G9
	IJ = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[88])))
	if st == II {
		goto eR
	}
	IK = m.G22
	if st != IK {
		goto eS
	}
eR:
	IL = Fn2467(m, bj, su)
	a = m.M
	bk = IL
eT:
	IN = m.G5
	if bk != 0 {
		goto eU
	}
	b4 = 0
	tW = bj
	tX = b4
	tY = b4
	tZ = 2107
	t0 = IN
	t1 = b4
	t2 = b4
	t3 = b4
	t4 = b4
	t5 = b4
	goto bn
eS:
	IM = m.Env.PyObject_GetItem(m, bj, su)
	a = m.M
	bk = IM
	goto eT
eU:
	sv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < sv {
		goto bS
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = sw
	if sw != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bS:
	IO = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[18])))
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	IP = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	sy = *(*int32)(unsafe.Add(a, uint32(IP)+72))
	if sy == 0 {
		goto eV
	}
	IQ = m.T0[sy].(func(*base.Module, int32, int32) int32)(m, k8, sx)
	a = m.M
	bl = IQ
eW:
	IS = m.G5
	if bl != 0 {
		goto eX
	}
	sz = 0
	t7 = g
	t8 = a9
	t9 = 2108
	ua = IS
	ub = sz
	uc = sz
	ud = bk
	goto bm
eV:
	IR = m.Env.PyObject_GetAttr(m, k8, sx)
	a = m.M
	bl = IR
	goto eW
eX:
	sA = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	IT = m.G9
	IU = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[89])))
	if sA == IT {
		goto eY
	}
	IV = m.G22
	if sA != IV {
		goto eZ
	}
eY:
	IW = Fn2467(m, bl, sB)
	a = m.M
	b5 = IW
e0:
	IY = m.G5
	if b5 != 0 {
		goto e1
	}
	cR = 0
	tW = bl
	tX = cR
	tY = cR
	tZ = 2108
	t0 = IY
	t1 = cR
	t2 = cR
	t3 = cR
	t4 = cR
	t5 = bk
	goto bn
eZ:
	IX = m.Env.PyObject_GetItem(m, bl, sB)
	a = m.M
	b5 = IX
	goto e0
e1:
	sC = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < sC {
		goto bT
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = sD
	if sD != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bT:
	IZ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	I0 = m.G28
	if IZ == I0 {
		goto e2
	}
	sI = -2147483647
	sJ = c + 64 | 4
	cS = aV
	hi = 0
e3:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = a9
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hi
	I1 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[90])))
	if b6 == 0 {
		sX = b5
		sY = g
		sZ = a9
		s0 = cS
		s1 = hi
		s2 = bk
		goto e4
	}
	sK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < sK {
		goto e5
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = sK + 1
e5:
	hj = m.Env.PyObject_Vectorcall(m, cS, sJ, sI, b6)
	a = m.M
	Fn2183(m, hi)
	a = m.M
	sL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < sL {
		goto bU
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = sM
	if sM != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bU:
	sN = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < sN {
		goto bV
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = sO
	if sO != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bV:
	sP = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < sP {
		goto bW
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = sQ
	if sQ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bW:
	sR = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < sR {
		goto bX
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = sS
	if sS != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bX:
	sT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < sT {
		goto bY
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = sU
	if sU != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bY:
	sV = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < sV {
		goto bZ
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = sW
	if sW != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bZ:
	if hj != 0 {
		goto e6
	}
	cT = 0
	sX = cT
	sY = cT
	sZ = cT
	s0 = cT
	s1 = cT
	s2 = cT
e4:
	b7 = 0
	I2 = m.G5
	h1 = sX
	h2 = sY
	h3 = ac
	h4 = b7
	h5 = sZ
	h6 = b7
	h7 = aq
	h8 = 2094
	h9 = d
	ia = e
	ib = I2
	ic = b7
	id = aU
	ie = b7
	ig = b7
	ih = b7
	ii = h
	ij = b7
	ik = s0
	il = s1
	im = i
	in = l
	io = s
	ip = U
	iq = s2
	goto Q
e2:
	k9 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	la = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	sE = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < sE {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(la))) = sE + 1
e7:
	sF = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < sF {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(k9))) = sF + 1
e8:
	sG = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < sG {
		goto b0
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = sH
	if sH != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
b0:
	sI = 2
	sJ = c + 64
	cS = k9
	hi = la
	goto e3
e6:
	I3 = m.G5
	s3 = *(*int32)(unsafe.Add(a, uint32(I3)))
	if s3 <= 1073741823 {
		goto d8
	}
	hk = 0
	s4 = ac
	s5 = aq
	s6 = hj
	s7 = hk
	s8 = aU
	s9 = hk
	ta = hk
	tb = hk
	tc = h
	td = i
	te = l
	tf = s
	tg = U
	goto bH
d5:
	I8 = m.Env.PyObject_GetAttr(m, lb, tj)
	a = m.M
	aW = I8
	goto d6
d7:
	tm = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < tm {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = tm + 1
e9:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l1
	tn = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = Ja
	Jb = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aW
	lc = 0
	hl = m.Env.PyObject_VectorcallMethod(m, Jb, c+64, int32(-2147483645), lc)
	a = m.M
	to = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < to {
		goto ay
	}
	ld = to + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ld
	if ld != 0 {
		tq = ld
		goto fa
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	tp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < tp {
		goto ay
	}
	tq = tp
fa:
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = tr
	if tr != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
ay:
	Jc = m.G5
	if hl == 0 {
		at = 0
		y = e
		z = at
		A = at
		B = at
		C = c
		D = b
		E = d
		F = lc
		G = tl
		H = Jc
		I = at
		J = at
		K = at
		L = at
		N = at
		O = at
		P = at
		Q = at
		R = at
		S = at
		goto a
	}
	ts = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < ts {
		goto b1
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = tt
	if tt != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
b1:
	Jd = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[64])))
	Jf = m.G5
	bm = Fn2197(m, Je)
	a = m.M
	if bm == 0 {
		ax = lc
		ay = 2113
		az = Jf
		goto c
	}
	le = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Jg = m.G10
	if le != Jg {
		goto fb
	}
	tu = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < tu {
		b8 = l1
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = tu + 1
	b8 = l1
	goto ac
fb:
	Jh = m.G26
	if le != Jh {
		goto fc
	}
	Ji = m.G26
	Jj = *(*int32)(unsafe.Add(a, uint32(Ji)+44))
	Jk = m.T0[Jj].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	hm = Jk
b2:
	Js = m.G5
	if hm != 0 {
		b8 = hm
		goto ac
	}
	cU = 0
	tC = cU
	tD = cU
	tE = cU
	tF = 2113
	tG = Js
	tH = cU
	tI = cU
	tJ = cU
	goto br
fc:
	Jl = m.G27
	if le == Jl {
		Jm = m.G27
		Jn = *(*int32)(unsafe.Add(a, uint32(Jm)+44))
		Jo = m.T0[Jn].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		hm = Jo
		goto b2
	}
	Jp = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[24])))
	Jr = m.Env.PyObject_Format(m, l1, Jq)
	a = m.M
	hm = Jr
	goto b2
dL:
	Jy = m.Env.PyObject_SetAttr(m, lu, tw, ba)
	a = m.M
	ty = Jy
	goto dM
dN:
	tz = m.G5
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	if 1073741823 < tA {
		dP = e
		dQ = bE
		dR = bF
		mI = tz
		dS = bG
		mJ = c
		gS = b
		dT = d
		dU = bH
		dV = ba
		dW = bI
		dX = bJ
		dY = bK
		dZ = bL
		d0 = bM
		d1 = bN
		d2 = bO
		d3 = bP
		d4 = bQ
		d5 = bR
		goto aD
	}
	tB = m.G5
	*(*int32)(unsafe.Add(a, uint32(tB))) = tA + 1
	dP = e
	dQ = bE
	dR = bF
	mI = tB
	dS = bG
	mJ = c
	gS = b
	dT = d
	dU = bH
	dV = ba
	dW = bI
	dX = bJ
	dY = bK
	dZ = bL
	d0 = bM
	d1 = bN
	d2 = bO
	d3 = bP
	d4 = bQ
	d5 = bR
	goto aD
dr:
	eU = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	tM = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < tM {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = tM + 1
fd:
	tN = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < tN {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = tN + 1
fe:
	lv = 2
	lw = c + 64
	tO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < tO {
		hn = lv
		b9 = eU
		eW = eV
		ho = lw
		goto ab
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = tP
	if tP != 0 {
		hn = lv
		b9 = eU
		eW = eV
		ho = lw
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	hn = lv
	b9 = eU
	eW = eV
	ho = lw
	goto ab
ds:
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = tV
	JK = m.G5
	if tV != 0 {
		av = 0
		y = e
		z = av
		A = av
		B = av
		C = c
		D = b
		E = d
		F = eY
		G = hp
		H = JK
		I = av
		J = av
		K = av
		L = av
		N = av
		O = av
		P = av
		Q = av
		R = av
		S = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	JL = m.G5
	ax = eY
	ay = hp
	az = JL
	goto c
}
func Fn3678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var P, sO, b, sP, hr, hs, sQ, ew, sR, b1, ht, hu, sS, sT, sU, hv int32
	var ab, sV, hw, sW, hx, sX, sY, ex, b2, hy, hz, ey, sZ, s0, ez, b3 int32
	var hA, hB, eA, eB, hC, hD, av, cM, cN, s1, hE, s2, hF, hG, eC, hH int32
	var hI, eD, s3, aW, hJ, hK, s4, s5, hL, hM, hN, cO, cP, eE, s6, hO int32
	var eF, A, cQ, Q, aX, s7, s8, hP, s9, eG, hQ, eH, hR, hS, eI, eJ int32
	var hT, hU, ta, tb, tc, hV, hW, hX, hY, td, te, tf, bk, b4, hZ, h0 int32
	var eK, h1, h2, aw, aY, cR, cS, tg, th, h3, eL, h4, h5, eM, h6, h7 int32
	var eN, h8, h9, ia, ib, eO, bl, ic, id, ie, ti, ig, tj, ih, tk, tl int32
	var ax, b5, tm, eP, tn, eQ, ii, ij, cT, ik, to, eR, il, tp, tq, B int32
	var im, tr, eS, ts, b6, in, io, tt, tu, tv, ip, eT, iq, cU, tw, ir int32
	var tx, is, ty, tz, eU, it, eV, iu, iv, iw, eW, tA, tB, eX, b7, ix int32
	var iy, eY, eZ, iz, iA, ac, cV, cW, tC, b8, iB, tD, iC, tE, b9, iD int32
	var iE, e0, iF, iG, iH, e1, iI, iJ, iK, iL, iM, iN, iO, g, iP, iQ int32
	var tF, e2, tG, ca, iR, iS, tH, tI, tJ, e3, cb, iT, iU, e4, iV, iW int32
	var tK, e5, tL, cc, iX, iY, tM, tN, tO, e6, cd, iZ, i0, tP, tQ, cX int32
	var i1, i2, e7, C, i3, i4, tR, tS, i5, i6, e8, i7, tT, i8, e9, cY int32
	var i9, bm, fa, fb, fc, ja, jb, jc, fd, jd, aZ, h, q, s, d, i int32
	var n, e, f, ay, tU, tV, je, tW, fe, jf, ff, jg, jh, fg, cZ, fh int32
	var ji, tX, tY, tZ, jj, jk, ce, t0, fi, a0, t1, jl, fj, jm, fk, jn int32
	var t2, a1, R, ad, jo, t3, fl, t4, cf, jp, jq, t5, t6, t7, fm, c0 int32
	var t8, t9, bn, fn, jr, js, fo, fp, jt, ju, az, c1, c2, ua, jv, cg int32
	var jw, jx, fq, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, fr int32
	var c3, jK, jL, jM, c4, jN, jO, fs, jP, ub, c5, a2, aA, uc, jQ, ud int32
	var ue, uf, ug, uh, ft, jR, fu, jS, ui, jT, fv, jU, uj, uk, fw, jV int32
	var fx, jW, ul, v, um, un, uo, up, fy, uq, jX, jY, jZ, c6, ur, fz int32
	var c7, j0, us, ut, uu, j1, j2, j3, ae, j4, j5, uv, uw, j6, j7, j8 int32
	var j9, c8, ka, kb, kc, c9, kd, ke, kf, da, kg, kh, ki, db, kj, kk int32
	var kl, km, kn, ko, kp, ux, fA, uy, uz, af, fB, uA, uB, fC, bo, kq int32
	var kr, fD, ks, kt, a3, dc, dd, uC, fE, bp, uD, ku, kv, kw, de, kx int32
	var ky, kz, df, dg, dh, kA, uE, kB, kC, uF, uG, uH, uI, uJ, uK, bq int32
	var ch, ci, cj, kD, c, ag, kE, kF, kG, uL, kH, uM, kI, uN, uO, di int32
	var kJ, br, kK, fF, kL, kM, kN, uP, fG, uQ, ck, kO, kP, uR, uS, uT int32
	var kQ, ah, uU, kR, uV, kS, uW, uX, bs, fH, kT, kU, kV, uY, kW, uZ int32
	var kX, u0, u1, bt, u2, u3, u4, kY, u5, dj, kZ, k0, k1, k2, fI, k3 int32
	var k4, bu, o, k5, k6, k7, k8, u6, fJ, u7, cl, k9, la, u8, u9, va int32
	var lb, ai, vb, lc, vc, ld, vd, ve, fK, fL, le, lf, fM, lg, vf, lh int32
	var vg, li, vh, vi, bv, cm, vj, vk, lj, vl, lk, ll, lm, ln, fN, lo int32
	var lp, fO, j, lq, lr, ls, lt, lu, lv, lw, lx, ly, fP, p, lz, lA int32
	var F, vm, fQ, a4, vn, lB, fR, lC, fS, lD, vo, t, aB, w, lE, vp int32
	var lF, fT, vq, vr, lG, dk, lH, lI, vs, r, aj, lJ, lK, vt, vu, vv int32
	var lL, lM, vw, lN, lO, lP, lQ, vx, fU, vy, cn, lR, lS, vz, vA, vB int32
	var lT, fV, dl, vC, lU, vD, lV, vE, vF, fW, fX, fY, lW, lX, vG, co int32
	var vH, bw, vI, fZ, vJ, vK, vL, ak, vM, vN, vO, vP, vQ, f0, lY, lZ int32
	var l8, vR, cp, f1, l9, ma, mb, mc, vS, md, vT, vU, a5, me, vV, vW int32
	var vX, dm, mf, mg, mh, mi, a6, mj, mk, ml, vY, mm, vZ, mn, v0, v1 int32
	var f2, mo, v2, f3, v3, cq, mp, mq, v4, v5, v6, mr, al, v7, ms, v8 int32
	var mt, v9, wa, f4, mu, mv, mw, wb, wc, mx, f5, my, mz, f6, mA, mB int32
	var dn, mC, mD, mE, wd, mF, we, mG, wf, mH, wg, wh, f7, x, y, mI int32
	var mJ, mK, wi, f8, wj, cr, mL, mM, wk, wl, wm, mN, am, wn, mO, wo int32
	var mP, wp, wq, S, mQ, mR, mS, wr, ws, f9, bx, mT, mU, ga, mV, mW int32
	var a7, do, dp, wt, mX, wu, dq, mY, mZ, m0, m1, k, m2, m3, m4, m5 int32
	var m6, m7, m8, wv, gb, ww, cs, m9, na, wx, wy, wz, gc, gd, nb, wA int32
	var ge, wB, ct, nc, nd, wC, wD, wE, ne, an, wF, nf, wG, ng, wH, wI int32
	var gf, dr, nh, ni, a8, nj, wJ, wK, wL, nk, nl, gg, nm, nn, gh, a9 int32
	var wM, wN, wO, wP, no, np, wQ, ds, nq, nr, ns, nt, nu, nv, nw, nx int32
	var wR, ny, gi, wS, wT, nz, dt, nA, nB, wU, aC, gj, nC, wV, wW, wX int32
	var wY, nD, nE, wZ, du, nF, nG, nH, nI, w0, w1, aD, w2, w3, gk, by int32
	var nJ, nK, gl, nL, nM, dv, ba, dw, w4, nN, w5, w6, nO, nP, dx, nQ int32
	var nR, nS, w7, w8, bz, gm, nT, nU, gn, gp, nV, nW, dy, dz, cu, w9 int32
	var nX, xa, gq, nY, nZ, n0, dA, n1, n2, n3, xb, n4, gr, xc, xd, n5 int32
	var dB, n6, n7, xe, aE, n8, n9, xf, xg, xh, xi, oa, ob, xj, dC, oc int32
	var od, oe, of, og, xk, gs, xl, cv, oh, oi, xm, xn, xo, gt, oj, xp int32
	var xq, bA, gu, ok, ol, gv, gw, om, on, aF, dD, dE, xr, oo, xs, op int32
	var oq, gx, or, os, ot, dF, ou, ov, aG, xt, xu, gy, bB, ow, ox, gz int32
	var oy, oz, dG, dH, dI, xv, oA, xw, dJ, oB, oC, gA, oD, oE, dK, oF int32
	var oG, cw, cx, dL, xx, oH, xy, oI, xz, xA, ao, oJ, gB, oK, oL, oM int32
	var xB, xC, bC, cy, oN, oO, gC, oP, oQ, dM, bb, dN, dO, oR, xD, dP int32
	var oS, oT, oU, oV, dQ, oW, oX, oY, oZ, o0, xE, gD, xF, cz, o1, o2 int32
	var xG, xH, xI, gE, aH, o3, o4, o5, xJ, xK, dR, o6, xL, xM, dS, gF int32
	var o7, o8, o9, pa, cA, pb, bc, pc, xN, xO, bd, pd, xP, pe, pf, gG int32
	var pg, ph, pi, pj, pk, pl, pm, dT, pn, G, H, I, po, pp, cB, cC int32
	var u, pq, pr, ps, pt, pu, pv, pw, be, bf, px, gH, gI, dU, dV, dW int32
	var dX, T, U, V, W, X, Y, dY, py, pz, pA, dZ, d0, d1, d2, d3 int32
	var d4, pB, pC, Z, ap, aI, aq, ar, d5, pD, pE, pF, pG, pH, d6, pI int32
	var pJ, d7, bD, gJ, pK, cD, pL, aJ, pM, xQ, gK, xR, cE, pN, pO, xS int32
	var xT, xU, pP, l, J, xV, xW, xX, xY, pQ, xZ, pR, gL, pS, gM, gN int32
	var pT, pU, gO, pV, x0, cF, pW, gP, gQ, pX, x1, pY, gR, bE, x2, x3 int32
	var x4, d8, gS, pZ, gT, p0, x5, p1, gU, p2, x6, p3, cG, gV, x7, d9 int32
	var p4, p5, ea, eb, x8, x9, ec, p6, p7, p8, p9, qa, qb, ed, qc, gW int32
	var qd, ya, K, bF, yb, yc, yd, ye, yf, ee, qe, yg, qf, qg, yh, yi int32
	var gX, qh, qi, yj, bg, aK, yk, qj, yl, ym, yn, yo, yp, gY, qk, gZ int32
	var ql, yq, qm, g0, qn, yr, ys, g1, qo, g2, qp, yt, z, yu, yv, qq int32
	var qr, ef, D, qs, qt, qu, eg, qv, yw, yx, qw, qx, qy, cH, bG, qz int32
	var qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, eh, qM, qN, qO int32
	var ei, qP, qQ, qR, qS, ej, qT, qU, qV, bh, qW, bH, qX, qY, yy, g3 int32
	var g4, cI, bI, qZ, q0, q1, q2, q3, ek, q4, q5, q6, el, q7, q8, q9 int32
	var ra, em, rb, rc, rd, re, rf, rg, rh, ri, rj, rk, rl, rm, rn, bi int32
	var ro, rp, en, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC int32
	var rD, rE, bJ, bK, cJ, bL, bM, bN, bO, bP, yz, yA, yB, yC, yD, yE int32
	var bQ, bj, rF, eo, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR int32
	var rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, g5, g6, r2, g7, g8, g9 int32
	var ha, hb, hc, hd, he, hf, cK, cL, r3, as, r4, r5, aa, hg, hh, r6 int32
	var r7, r8, r9, sa, at, ep, eq, er, hi, hj, sb, sc, sd, se, hk, hl int32
	var hm, hn, ho, au, aL, L, E, N, aM, aN, aO, O, aP, aQ, aR, aS int32
	var aT, aU, aV, es, sf, sg, et, sh, si, sj, sk, eu, sl, sm, sn, so int32
	var sp, sq, ev, sr, ss, st, bR, hp, hq, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, su, sv, sw, sx, sy, sz, sA, sB, sC, sD, sE, sF, sG, sH int32
	var sI, sJ, sK, sL, sM, sN int32
	_ = x9
	P = 0
	sO = m.G0
	b = sO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	sP = m.G5
	if l4 == sP {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	hr = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < hr {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = hr + 1
dk:
	hs = m.G1
	sQ = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[93])))
	ew = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[94])))
	sR = *(*int32)(unsafe.Add(a, uint32(ew)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, sQ, ew, sR)
	a = m.M
	if b1 == 0 {
		goto dl
	}
	ht = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ht {
		ab = b1
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = ht + 1
	ab = b1
bg:
	sV = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[95])))
	sW = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(sW)+72))
	if hx == 0 {
		goto dm
	}
	sX = m.T0[hx].(func(*base.Module, int32, int32) int32)(m, ab, hw)
	a = m.M
	ex = sX
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ex
	b2 = 548
	if ex == 0 {
		hi = ab
		hj = b2
		goto E
	}
	hy = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < hy {
		goto bh
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = hz
	if hz != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bh:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+64))
	sZ = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	s0 = m.G28
	if sZ == s0 {
		goto do
	}
	av = 0
	cM = b + 4
	cN = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hE = 0
	s2 = Fn3502(m, s1, cM, cN, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s2
	if av == hE {
		goto G
	}
	hF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < hF {
		goto G
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = hG
	if hG != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
G:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hH = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < hH {
		goto bi
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = hI
	if hI != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bi:
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eD
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if s3 == eD {
		hi = eD
		hj = b2
		goto E
	}
	aW = 0
	hJ = m.Env.PyList_New(m, aW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hJ
	if hJ == aW {
		ep = aW
		eq = aW
		er = aW
		goto r
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s4 = m.G20
	if hK == s4 {
		goto dp
	}
	s5 = m.G21
	if hK != s5 {
		goto dq
	}
dp:
	hL = 0
	hM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < hM {
		eF = hL
		A = l0
		cQ = hL
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = hM + 1
	hN = 0
	eF = hN
	A = l0
	cQ = hN
bj:
	Q = 0
	aX = eF
dr:
	if cQ != 0 {
		goto ds
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	s8 = m.G20
	hP = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if s7 != s8 {
		goto dt
	}
	if hP <= aX {
		goto s
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(s9+aX<<2)))
	hQ = *(*int32)(unsafe.Add(a, uint32(eG)))
	if hQ < 1073741824 {
		hS = hQ
		eI = eG
		goto bk
	}
	eJ = eG
bl:
	bl = eJ
	ic = aX + 1
du:
	if Q == 0 {
		goto H
	}
	id = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < id {
		goto H
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ie
	if ie != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
H:
	ti = m.G1
	ig = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[96])))
	tj = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(tj)+72))
	if ih == 0 {
		goto dv
	}
	tk = m.T0[ih].(func(*base.Module, int32, int32) int32)(m, bl, ig)
	a = m.M
	ax = tk
dw:
	if ax != 0 {
		goto dx
	}
	ik = 0
dy:
	Fn3459(m, bl)
	a = m.M
	hk = l4
	hl = ik
	hm = b2
	hn = aW
	ho = A
bm:
	au = 0
	aL = au
	L = hk
	E = b
	N = hl
	aM = au
	aN = hm
	aO = hn
	O = ho
	aP = au
	aQ = au
	aR = au
	aS = au
	aT = au
	aU = au
	aV = au
e:
	es = *(*int32)(unsafe.Add(a, uint32(E)+76))
	if es == 0 {
		goto I
	}
	sf = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < sf {
		goto I
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = sg
	if sg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
I:
	et = *(*int32)(unsafe.Add(a, uint32(E)+72))
	if et == 0 {
		goto J
	}
	sh = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < sh {
		goto J
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = si
	if si != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
J:
	if L == 0 {
		goto K
	}
	sj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < sj {
		goto K
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = sk
	if sk != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
K:
	eu = *(*int32)(unsafe.Add(a, uint32(E)+68))
	if eu == 0 {
		goto L
	}
	sl = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < sl {
		goto L
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = sm
	if sm != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
L:
	if O == 0 {
		goto M
	}
	sn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < sn {
		goto M
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = so
	if so != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if N == 0 {
		goto N
	}
	sp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < sp {
		goto N
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = sq
	if sq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	ev = *(*int32)(unsafe.Add(a, uint32(E)+64))
	if ev == 0 {
		goto O
	}
	sr = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < sr {
		goto O
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = ss
	if ss != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
O:
	st = m.G1
	Fn3477(m, st+52670, aN, st+1979)
	a = m.M
	bR = aL
	hp = 0
	hq = E
	bS = aM
	bT = aO
	bU = aP
	bV = aQ
	bW = aR
	bX = aS
	bY = aT
	bZ = aU
	b0 = aV
bn:
	if bW == 0 {
		goto P
	}
	su = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < su {
		goto P
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = sv
	if sv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
P:
	if bX == 0 {
		goto Q
	}
	sw = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < sw {
		goto Q
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = sx
	if sx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
Q:
	if bY == 0 {
		goto R
	}
	sy = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < sy {
		goto R
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = sz
	if sz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
R:
	if bS == 0 {
		goto S
	}
	sA = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < sA {
		goto S
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = sB
	if sB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
S:
	if bV == 0 {
		goto T
	}
	sC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < sC {
		goto T
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = sD
	if sD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
T:
	if bU == 0 {
		goto U
	}
	sE = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < sE {
		goto U
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = sF
	if sF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
U:
	if bR == 0 {
		goto V
	}
	sG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < sG {
		goto V
	}
	sH = sG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = sH
	if sH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
V:
	if b0 == 0 {
		goto W
	}
	sI = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < sI {
		goto W
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = sJ
	if sJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
W:
	if bZ == 0 {
		goto X
	}
	sK = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < sK {
		goto X
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = sL
	if sL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
X:
	if bT == 0 {
		goto Y
	}
	sM = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < sM {
		goto Y
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = sN
	if sN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
Y:
	m.G0 = hq + 80
	return hp
bo:
	hk = sb
	hl = sc
	hm = sd
	hn = 0
	ho = se
	goto bm
E:
	sb = l4
	sc = hi
	sd = hj
	se = 0
	goto bo
bp:
	hi = 0
	hj = 548
	goto E
r:
	Fn3459(m, eq)
	a = m.M
	hk = l4
	hl = ep
	hm = b2
	hn = aW
	ho = er
	goto bm
Z:
	im = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[93])))
	eS = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[94])))
	ts = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, tr, eS, ts)
	a = m.M
	if b6 == 0 {
		goto dz
	}
	in = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < in {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = in + 1
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b6
	cU = b6
dB:
	tw = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[97])))
	tx = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	is = *(*int32)(unsafe.Add(a, uint32(tx)+72))
	if is == 0 {
		goto dC
	}
	ty = m.T0[is].(func(*base.Module, int32, int32) int32)(m, cU, ir)
	a = m.M
	eU = ty
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eU
	it = 552
	if eU != 0 {
		goto dE
	}
	hg = 0
	hh = it
bq:
	r6 = 0
	r7 = r6
	r8 = hg
	r9 = hh
	sa = r6
dF:
	at = 0
	aL = at
	L = r7
	E = b
	N = r8
	aM = at
	aN = r9
	aO = at
	O = sa
	aP = at
	aQ = at
	aR = B
	aS = at
	aT = at
	aU = at
	aV = at
	goto e
dj:
	to = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[98])))
	il = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < il {
		B = eR
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = il + 1
	tp = m.G1
	tq = *(*int32)(unsafe.Add(a, uint32(tp)+uint32(_consts[98])))
	B = tq
	goto Z
dl:
	hu = m.Env.PyErr_Occurred(m)
	a = m.M
	if hu == 0 {
		goto dG
	}
	sS = m.G15
	sT = *(*int32)(unsafe.Add(a, uint32(sS)))
	sU = m.Env.PyErr_GivenExceptionMatches(m, hu, sT)
	a = m.M
	if sU == 0 {
		goto bp
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	hv = Fn3501(m, ew)
	a = m.M
	if hv == 0 {
		goto bp
	}
	ab = hv
	goto bg
dm:
	sY = m.Env.PyObject_GetAttr(m, ab, hw)
	a = m.M
	ex = sY
	goto dn
do:
	ez = *(*int32)(unsafe.Add(a, uint32(ey)+8))
	b3 = *(*int32)(unsafe.Add(a, uint32(ey)+12))
	hA = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < hA {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = hA + 1
dH:
	hB = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < hB {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = hB + 1
dI:
	eA = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ez
	eB = 2
	hC = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < hC {
		av = b3
		cM = b
		cN = eB
		goto F
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = hD
	if hD != 0 {
		av = b3
		cM = b
		cN = eB
		goto F
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	av = b3
	cM = b
	cN = eB
	goto F
dq:
	cO = 0
	cP = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if cP == cO {
		ep = cO
		eq = cO
		er = cO
		goto r
	}
	eE = 0
	s6 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(s6)+112))
	if hO == eE {
		ep = eE
		eq = eE
		er = cP
		goto r
	}
	eF = -1
	A = cP
	cQ = hO
	goto bj
s:
	hV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hV {
		goto br
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hW
	if hW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
br:
	if Q == 0 {
		goto aa
	}
	hX = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hX {
		goto aa
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hY
	if hY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	td = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	te = m.G28
	if td == te {
		goto dJ
	}
	tf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aw = tf
	aY = l4
	cR = -2147483646
	cS = b + 4
ab:
	*(*int32)(unsafe.Add(a, uint32(b))) = aw
	tg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = tg
	th = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = th
	h3 = 0
	eL = Fn3502(m, aY, cS, cR, h3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eL
	if aw == h3 {
		goto ac
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < h4 {
		goto ac
	}
	h5 = h4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = h5
	if h5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	h6 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < h6 {
		goto bs
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = h7
	if h7 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h8 = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < h8 {
		goto bt
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = h9
	if h9 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ia = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ia {
		goto bu
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = ib
	if ib != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bu:
	if eL != 0 {
		goto dK
	}
	eO = 0
	sb = eO
	sc = eO
	sd = b2
	se = eO
	goto bo
ds:
	hT = m.T0[cQ].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if hT != 0 {
		bl = hT
		ic = aX
		goto du
	}
	hU = m.Env.PyErr_Occurred(m)
	a = m.M
	if hU == 0 {
		goto s
	}
	ta = m.G37
	tb = *(*int32)(unsafe.Add(a, uint32(ta)))
	tc = Fn3521(m, hU, tb)
	a = m.M
	if tc != 0 {
		goto dL
	}
	ep = 0
	eq = Q
	er = A
	goto r
bk:
	*(*int32)(unsafe.Add(a, uint32(eI))) = hS + 1
	eJ = eI
	goto bl
dt:
	if hP <= aX {
		goto s
	}
	eH = *(*int32)(unsafe.Add(a, uint32(A+16+aX<<2)))
	hR = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < hR {
		eJ = eH
		goto bl
	}
	hS = hR
	eI = eH
	goto bk
dL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
dJ:
	bk = *(*int32)(unsafe.Add(a, uint32(l4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	b4 = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < hZ {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = hZ + 1
dM:
	h0 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < h0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = h0 + 1
dN:
	eK = 3
	h1 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < h1 {
		aw = bk
		aY = b4
		cR = eK
		cS = b
		goto ab
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = h2
	if h2 != 0 {
		aw = bk
		aY = b4
		cR = eK
		cS = b
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
	aw = bk
	aY = b4
	cR = eK
	cS = b
	goto ab
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	B = eL
	goto Z
dv:
	tl = m.Env.PyObject_GetAttr(m, bl, ig)
	a = m.M
	ax = tl
	goto dw
dx:
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	tm = *(*int32)(unsafe.Add(a, uint32(b5)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if tm <= eP {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+8)) = eP + 1
	tn = *(*int32)(unsafe.Add(a, uint32(b5)+12))
	*(*int32)(unsafe.Add(a, uint32(tn+eP<<2))) = ax
	cT = 0
ad:
	if cT == 0 {
		Q = bl
		aX = ic
		goto dr
	}
	ik = ax
	goto dy
dO:
	eQ = m.Env.PyList_Append(m, b5, ax)
	a = m.M
	ii = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ii {
		cT = eQ
		goto ad
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = ij
	if ij != 0 {
		cT = eQ
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
	cT = eQ
	goto ad
dz:
	io = m.Env.PyErr_Occurred(m)
	a = m.M
	if io == 0 {
		goto bv
	}
	tt = m.G15
	tu = *(*int32)(unsafe.Add(a, uint32(tt)))
	tv = m.Env.PyErr_GivenExceptionMatches(m, io, tu)
	a = m.M
	if tv != 0 {
		goto dP
	}
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ip
	iq = ip
dQ:
	hg = iq
	hh = 552
	goto bq
bv:
	eT = Fn3501(m, eS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eT
	if eT != 0 {
		cU = eT
		goto dB
	}
	iq = 0
	goto dQ
dP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bv
dC:
	tz = m.Env.PyObject_GetAttr(m, cU, ir)
	a = m.M
	eU = tz
	goto dD
dE:
	eV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	iu = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < iu {
		goto bw
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = iv
	if iv != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
bw:
	iw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iw
	eW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	tA = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	tB = m.G28
	if tA == tB {
		goto dR
	}
	ac = iw
	cV = b + 4
	cW = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	tC = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b8
	if b8 == 0 {
		iK = ac
		goto dS
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < iB {
		iC = b8
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = iB + 1
	tD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	iC = tD
dT:
	tE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b9 = m.Env.PyObject_Vectorcall(m, tE, cV, cW, iC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b9
	if ac == 0 {
		goto af
	}
	iD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < iD {
		goto af
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = iE
	if iE != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	iF = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < iF {
		goto bx
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = iG
	if iG != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
bx:
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iH
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	iI = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < iI {
		goto by
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = iJ
	if iJ != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if b9 != 0 {
		goto dU
	}
	iK = iH
dS:
	iL = 0
	r7 = iK
	r8 = iL
	r9 = it
	sa = iL
	goto dF
dR:
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ix {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = ix + 1
dV:
	iy = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < iy {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = iy + 1
dW:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eX
	eZ = 2
	iz = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < iz {
		ac = b7
		cV = b
		cW = eZ
		goto ae
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = iA
	if iA != 0 {
		ac = b7
		cV = b
		cW = eZ
		goto ae
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
	ac = b7
	cV = b
	cW = eZ
	goto ae
dU:
	iM = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < iM {
		goto bz
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = iN
	if iN != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bz:
	iO = 0
	g = m.Env.PyList_New(m, iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	if g == 0 {
		hg = iO
		hh = 553
		goto bq
	}
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iP
	iQ = m.G1
	tF = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[93])))
	e2 = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[100])))
	tG = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, tF, e2, tG)
	a = m.M
	if ca == iP {
		goto dX
	}
	iR = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iR {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = iR + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	cb = ca
dZ:
	iT = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iT {
		goto bA
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = iU
	if iU != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if l5 != cb {
		goto d0
	}
	e4 = m.G11
	iV = *(*int32)(unsafe.Add(a, uint32(e4)))
	if iV < 1073741824 {
		i2 = iV
		e7 = e4
		goto bB
	}
	C = e4
bC:
	i3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	tR = m.G20
	if i4 == tR {
		goto d1
	}
	tS = m.G21
	if i4 != tS {
		goto d2
	}
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i5 {
		e9 = 0
		cY = i3
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i5 + 1
	i6 = 0
	e9 = i6
	cY = i6
bD:
	i9 = 4
	bm = b + i9
	fa = b | i9
	fb = m.G12
	fc = m.G11
	ja = base.B2i32(C == fc)
	jb = base.B2i32(l6 == fc)
	jc = m.G5
	fd = base.B2i32(l3 == fc)
	jd = fd | (base.B2i32(l3 == fb) | base.B2i32(l3 == jc))
	aZ = 0
	h = aZ
	q = aZ
	s = e9
	d = aZ
	i = aZ
	n = aZ
	e = aZ
	f = aZ
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cY != 0 {
		goto d3
	}
	tU = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	tV = m.G20
	je = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if tU != tV {
		goto d4
	}
	if je <= s {
		goto t
	}
	tW = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(tW+s<<2)))
	jf = *(*int32)(unsafe.Add(a, uint32(fe)))
	if jf < 1073741824 {
		jh = jf
		fg = fe
		goto bE
	}
	cZ = fe
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	c = cZ
	ag = s + 1
d5:
	if q == 0 {
		goto ag
	}
	kE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < kE {
		goto ag
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = kF
	if kF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ag:
	kG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kG
	uL = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[96])))
	uM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kI = *(*int32)(unsafe.Add(a, uint32(uM)+72))
	if kI == kG {
		goto d6
	}
	uN = m.T0[kI].(func(*base.Module, int32, int32) int32)(m, c, kH)
	a = m.M
	di = uN
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = di
	kJ = 557
	br = 0
	if di == br {
		cK = br
		cL = kJ
		goto j
	}
	kK = m.Env.PySequence_Contains(m, B, di)
	a = m.M
	if kK < 0 {
		cK = br
		cL = kJ
		goto j
	}
	fF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	kL = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < kL {
		goto bG
	}
	kM = kL + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = kM
	if kM != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if kK == 1 {
		q = c
		s = ag
		goto c
	}
	kN = m.G1
	uP = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[93])))
	fG = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[94])))
	uQ = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	ck = m.Env.X_PyDict_GetItem_KnownHash(m, uP, fG, uQ)
	a = m.M
	if ck == 0 {
		goto d8
	}
	kO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < kO {
		ah = ck
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = kO + 1
	ah = ck
bH:
	uU = m.G1
	kR = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[101])))
	uV = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	kS = *(*int32)(unsafe.Add(a, uint32(uV)+72))
	if kS == 0 {
		goto d9
	}
	uW = m.T0[kS].(func(*base.Module, int32, int32) int32)(m, ah, kR)
	a = m.M
	bs = uW
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	fH = 559
	if bs != 0 {
		goto eb
	}
	aL = h
	L = ah
	E = b
	N = br
	aM = c
	aN = fH
	aO = d
	O = 0
	aP = i
	aQ = n
	aR = B
	aS = g
	aT = C
	aU = e
	aV = f
	goto e
bI:
	aa = 0
	aL = aa
	L = aa
	E = b
	N = r5
	aM = aa
	aN = 554
	aO = aa
	O = aa
	aP = aa
	aQ = aa
	aR = B
	aS = g
	aT = aa
	aU = aa
	aV = aa
	goto e
bJ:
	r4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r4
	r5 = r4
	goto bI
bK:
	r5 = 0
	goto bI
dX:
	iS = m.Env.PyErr_Occurred(m)
	a = m.M
	if iS == 0 {
		goto ec
	}
	tH = m.G15
	tI = *(*int32)(unsafe.Add(a, uint32(tH)))
	tJ = m.Env.PyErr_GivenExceptionMatches(m, iS, tI)
	a = m.M
	if tJ == 0 {
		goto bJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	e3 = Fn3501(m, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e3
	if e3 == 0 {
		goto bK
	}
	cb = e3
	goto dZ
bB:
	*(*int32)(unsafe.Add(a, uint32(e7))) = i2 + 1
	C = e7
	goto bC
d0:
	iW = m.G1
	tK = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[93])))
	e5 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[102])))
	tL = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	cc = m.Env.X_PyDict_GetItem_KnownHash(m, tK, e5, tL)
	a = m.M
	if cc == 0 {
		goto ed
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iX {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = iX + 1
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	cd = cc
ef:
	iZ = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iZ {
		goto bL
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = i0
	if i0 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bL:
	tP = m.G12
	tQ = m.G11
	if l5 == cd {
		goto eg
	}
	cX = tP
eh:
	i1 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < i1 {
		C = cX
		goto bC
	}
	i2 = i1
	e7 = cX
	goto bB
ed:
	iY = m.Env.PyErr_Occurred(m)
	a = m.M
	if iY == 0 {
		goto ei
	}
	tM = m.G15
	tN = *(*int32)(unsafe.Add(a, uint32(tM)))
	tO = m.Env.PyErr_GivenExceptionMatches(m, iY, tN)
	a = m.M
	if tO == 0 {
		goto bJ
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ei:
	e6 = Fn3501(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e6
	if e6 == 0 {
		goto bK
	}
	cd = e6
	goto ef
eg:
	cX = tQ
	goto eh
bM:
	as = 0
	aL = as
	L = as
	E = b
	N = i7
	aM = as
	aN = 556
	aO = as
	O = as
	aP = as
	aQ = as
	aR = B
	aS = g
	aT = C
	aU = as
	aV = as
	goto e
d2:
	e8 = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e8
	i7 = 0
	if e8 == i7 {
		goto bM
	}
	tT = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(tT)+112))
	if i8 == 0 {
		goto bM
	}
	e9 = -1
	cY = i8
	goto bD
j:
	r3 = 0
	aL = h
	L = r3
	E = b
	N = cK
	aM = c
	aN = cL
	aO = d
	O = r3
	aP = i
	aQ = n
	aR = B
	aS = g
	aT = C
	aU = e
	aV = f
	goto e
bN:
	cK = br
	cL = 559
	goto j
ah:
	aL = g7
	L = g8
	E = b
	N = g9
	aM = c
	aN = ha
	aO = hb
	O = hc
	aP = hd
	aQ = o
	aR = B
	aS = g
	aT = C
	aU = he
	aV = hf
	goto e
ai:
	r2 = 0
	g7 = h
	g8 = r2
	g9 = g5
	ha = g6
	hb = d
	hc = r2
	hd = i
	he = e
	hf = f
	goto ah
bO:
	g5 = bu
	g6 = 560
	goto ai
ej:
	g7 = rU
	g8 = rV
	g9 = rW
	ha = rX
	hb = rY
	hc = rZ
	hd = j
	he = r0
	hf = r1
	goto ah
k:
	kD = 0
	aL = h
	L = kD
	E = b
	N = ci
	aM = q
	aN = cj
	aO = d
	O = kD
	aP = i
	aQ = n
	aR = B
	aS = g
	aT = C
	aU = e
	aV = f
	goto e
t:
	jj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jj {
		goto bP
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = jk
	if jk != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	ce = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	t0 = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	fi = t0
ek:
	a0 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if a0 == 0 {
		goto el
	}
	t1 = m.G5
	if a0 != t1 {
		goto em
	}
el:
	jl = *(*int32)(unsafe.Add(a, uint32(fi)+4))
	if jl != 0 {
		fi = jl
		goto ek
	}
	fj = 0
	a1 = fj
	R = fj
	ad = fj
en:
	jo = m.G1
	t3 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[93])))
	fl = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[103])))
	t4 = *(*int32)(unsafe.Add(a, uint32(fl)+12))
	cf = m.Env.X_PyDict_GetItem_KnownHash(m, t3, fl, t4)
	a = m.M
	if cf == 0 {
		goto eo
	}
	jp = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jp {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = jp + 1
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cf
	c0 = cf
eq:
	t8 = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	t9 = m.G28
	if t8 != t9 {
		az = 0
		c1 = -2147483646
		c2 = bm
		goto aj
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bn
	fn = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	jr = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jr {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = jr + 1
er:
	js = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < js {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = js + 1
es:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fn
	fp = 3
	jt = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < jt {
		az = bn
		c1 = fp
		c2 = b
		goto aj
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = ju
	if ju != 0 {
		az = bn
		c1 = fp
		c2 = b
		goto aj
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
	az = bn
	c1 = fp
	c2 = b
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = az
	ua = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jv = 0
	cg = Fn3502(m, ua, c2, c1, jv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cg
	if az == jv {
		goto ak
	}
	jw = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jw {
		goto ak
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jx
	if jx != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jy = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < jy {
		goto bQ
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = jz
	if jz != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bQ:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jA
	if cg == jA {
		goto al
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jB {
		goto bR
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jC
	if jC != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bR:
	jD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = jD
	if R == jD {
		goto am
	}
	jE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jE {
		goto am
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = jF
	if jF != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
am:
	if a1 == 0 {
		goto an
	}
	jG = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jG {
		goto an
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = jH
	if jH != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
an:
	if ad == 0 {
		goto h
	}
	jI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jI {
		goto h
	}
	jJ = jI + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jJ
	if jJ == 0 {
		goto bS
	}
h:
	ux = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ux == 0 {
		goto et
	}
	fA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fA
	uy = m.G1
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[104])))
	af = Fn3481(m, uz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	fB = 608
	if af == fA {
		ci = fA
		cj = fB
		goto k
	}
	uA = *(*int32)(unsafe.Add(a, uint32(af)+4))
	uB = m.G28
	if uA == uB {
		goto eu
	}
	a3 = af
	dc = -2147483647
	dd = bm
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	uC = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = uC
	fE = 0
	bp = Fn3502(m, a3, dd, dc, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	uD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn3459(m, uD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fE
	ku = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ku {
		goto bT
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kv
	if kv != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bT:
	kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kw
	if bp == kw {
		ci = fE
		cj = fB
		goto k
	}
	de = 0
	Fn3531(m, bp, de, de, de)
	a = m.M
	kx = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < kx {
		goto bU
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ky
	if ky != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ci = de
	cj = fB
	goto k
d3:
	fh = m.T0[cY].(func(*base.Module, int32) int32)(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fh
	if fh != 0 {
		c = fh
		ag = s
		goto d5
	}
	ji = m.Env.PyErr_Occurred(m)
	a = m.M
	if ji == 0 {
		goto t
	}
	tX = m.G37
	tY = *(*int32)(unsafe.Add(a, uint32(tX)))
	tZ = Fn3521(m, ji, tY)
	a = m.M
	if tZ != 0 {
		goto ev
	}
	ci = 0
	cj = 556
	goto k
bE:
	*(*int32)(unsafe.Add(a, uint32(fg))) = jh + 1
	cZ = fg
	goto bF
d4:
	if je <= s {
		goto t
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ay+s<<2+16)))
	jg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < jg {
		cZ = ff
		goto bF
	}
	jh = jg
	fg = ff
	goto bE
ev:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
em:
	jm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jm {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = jm + 1
ew:
	fk = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	jn = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < jn {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = jn + 1
ex:
	t2 = m.Env.PyException_GetTraceback(m, a0)
	a = m.M
	a1 = a0
	R = fk
	ad = t2
	goto en
l:
	Fn3479(m, ce, R, a1, ad)
	a = m.M
	ci = fs
	cj = ch
	goto k
u:
	dh = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	kA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kA
	uE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3459(m, uE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kA
	Fn3459(m, dg)
	a = m.M
	Fn3626(m, dh, b+48, b+44, b+40)
	a = m.M
	Fn3478(m, dh, b+60, b+56, b+52)
	a = m.M
	kB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kB {
		goto bV
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kC
	if kC != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bV:
	uF = *(*int32)(unsafe.Add(a, uint32(b)+48))
	uG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	uH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn3479(m, dh, uF, uG, uH)
	a = m.M
	uI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3522(m, dh, uI, uJ, uK)
	a = m.M
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bq
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bq
	ch = df
	goto l
bS:
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	goto h
al:
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fr
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if c3 == fr {
		goto ap
	}
	jK = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jK {
		goto ap
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = jL
	if jL != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ap:
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jM
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c4 == jM {
		goto aq
	}
	jN = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < jN {
		goto aq
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = jO
	if jO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aq:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fs
	jP = *(*int32)(unsafe.Add(a, uint32(ce)+88))
	ub = m.G54
	c5 = 602
	if jP == fs {
		ch = c5
		goto l
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ub)))
	if a2 == aA {
		goto ar
	}
	uc = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	jQ = *(*int32)(unsafe.Add(a, uint32(uc)+84))
	if jQ&67108864 == 0 {
		goto ey
	}
	ud = Fn3499(m, a2, aA)
	a = m.M
	fw = ud
bW:
	if fw == 0 {
		ch = c5
		goto l
	}
ar:
	jV = m.G1
	Fn3477(m, jV+52670, 602, jV+1979)
	a = m.M
	Fn3478(m, ce, b+76, b+64, b+72)
	a = m.M
	fx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jW = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < jW {
		v = fx
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = jW + 1
	ul = *(*int32)(unsafe.Add(a, uint32(b)+64))
	v = ul
ez:
	um = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[105])))
	uo = m.Env.PyObject_GetOptionalAttr(m, v, un, b)
	a = m.M
	if uo != 0 {
		goto eA
	}
	up = m.G5
	fy = *(*int32)(unsafe.Add(a, uint32(up)))
	if 1073741823 < fy {
		jY = fy
		goto eB
	}
	uq = m.G5
	jX = fy + 1
	*(*int32)(unsafe.Add(a, uint32(uq))) = jX
	jY = jX
eB:
	jZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jZ
	fz = jY
	c7 = jZ
eC:
	if 1073741823 < fz {
		goto bX
	}
	j0 = fz + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = j0
	if j0 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	us = m.G5
	if c7 != us {
		goto v
	}
	ut = *(*int32)(unsafe.Add(a, uint32(v)+4))
	uu = m.G10
	if ut != uu {
		goto eD
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < j1 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = j1 + 1
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
eF:
	j3 = 606
	ae = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if ae != 0 {
		goto eG
	}
	df = j3
	dg = 0
	goto u
eo:
	jq = m.Env.PyErr_Occurred(m)
	a = m.M
	if jq == 0 {
		goto bY
	}
	t5 = m.G15
	t6 = *(*int32)(unsafe.Add(a, uint32(t5)))
	t7 = m.Env.PyErr_GivenExceptionMatches(m, jq, t6)
	a = m.M
	if t7 != 0 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto al
bY:
	fm = Fn3501(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fm
	if fm == 0 {
		goto al
	}
	c0 = fm
	goto eq
eH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bY
ey:
	ue = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(ue)+84))
	if -1 < uf {
		goto w
	}
	if -1 < jQ {
		goto w
	}
	ug = *(*int32)(unsafe.Add(a, uint32(a2)+84))
	if ug&1073741824 == 0 {
		goto w
	}
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+87)))
	if uh&64 == 0 {
		goto w
	}
	ft = *(*int32)(unsafe.Add(a, uint32(a2)+172))
	if ft == 0 {
		goto eI
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	if jR < 1 {
		ch = c5
		goto l
	}
	fu = ft + 16
	jS = jR
eJ:
	ui = *(*int32)(unsafe.Add(a, uint32(fu)))
	if ui == aA {
		goto ar
	}
	jT = jS + -1
	if jT == 0 {
		ch = c5
		goto l
	}
	fu = fu + 4
	jS = jT
	goto eJ
w:
	uk = m.Env.PyErr_GivenExceptionMatches(m, a2, aA)
	a = m.M
	fw = uk
	goto bW
eI:
	fv = a2
eK:
	if fv == 0 {
		goto eL
	}
	jU = *(*int32)(unsafe.Add(a, uint32(fv)+128))
	if jU != aA {
		fv = jU
		goto eK
	}
	goto ar
eL:
	uj = m.G18
	fw = base.B2i32(aA == uj)
	goto bW
eA:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c6
	if c6 == 0 {
		df = 605
		dg = 0
		goto u
	}
	ur = *(*int32)(unsafe.Add(a, uint32(c6)))
	fz = ur
	c7 = c6
	goto eC
v:
	j8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < j8 {
		goto bZ
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = j9
	if j9 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
bZ:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if c8 == 0 {
		goto as
	}
	ka = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < ka {
		goto as
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = kb
	if kb != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
as:
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = kc
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if c9 == kc {
		goto at
	}
	kd = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < kd {
		goto at
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = ke
	if ke != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
at:
	kf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kf
	da = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if da == kf {
		goto au
	}
	kg = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < kg {
		goto au
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = kh
	if kh != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
au:
	ki = *(*int32)(unsafe.Add(a, uint32(ce)+92))
	db = *(*int32)(unsafe.Add(a, uint32(ki)))
	*(*int32)(unsafe.Add(a, uint32(ki))) = a1
	kj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kj
	if db == kj {
		goto av
	}
	kk = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < kk {
		goto av
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = kl
	if kl != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
av:
	if R == 0 {
		goto aw
	}
	km = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < km {
		goto aw
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = kn
	if kn != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aw:
	if ad == 0 {
		goto h
	}
	ko = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ko {
		goto h
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kp
	if kp != 0 {
		goto h
	}
	goto bS
eD:
	j2 = m.Env.PyObject_Str(m, v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j2
	if j2 != 0 {
		goto eF
	}
	df = 606
	dg = 0
	goto u
eG:
	j4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j4 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j4 + 1
eM:
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = l1
	j5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < j5 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = j5 + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = l2
	uv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(ae)+24)) = uv
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	uw = Fn3679(m, g, ae)
	a = m.M
	if uw == -1 {
		df = j3
		dg = ae
		goto u
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < j6 {
		goto v
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = j7
	if j7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto v
et:
	kz = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < kz {
		bR = h
		hp = l2
		hq = b
		bS = q
		bT = d
		bU = i
		bV = n
		bW = B
		bX = g
		bY = C
		bZ = e
		b0 = f
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = kz + 1
	bR = h
	hp = l2
	hq = b
	bS = q
	bT = d
	bU = i
	bV = n
	bW = B
	bX = g
	bY = C
	bZ = e
	b0 = f
	goto bn
eu:
	fC = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fC
	bo = *(*int32)(unsafe.Add(a, uint32(af)+8))
	kq = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < kq {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = kq + 1
eO:
	kr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < kr {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = kr + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	fD = 2
	ks = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ks {
		a3 = bo
		dc = fD
		dd = b
		goto ao
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = kt
	if kt != 0 {
		a3 = bo
		dc = fD
		dd = b
		goto ao
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	a3 = bo
	dc = fD
	dd = b
	goto ao
d6:
	uO = m.Env.PyObject_GetAttr(m, c, kH)
	a = m.M
	di = uO
	goto d7
d8:
	kP = m.Env.PyErr_Occurred(m)
	a = m.M
	if kP == 0 {
		goto eQ
	}
	uR = m.G15
	uS = *(*int32)(unsafe.Add(a, uint32(uR)))
	uT = m.Env.PyErr_GivenExceptionMatches(m, kP, uS)
	a = m.M
	if uT == 0 {
		goto bN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eQ:
	kQ = Fn3501(m, fG)
	a = m.M
	if kQ == 0 {
		goto bN
	}
	ah = kQ
	goto bH
d9:
	uX = m.Env.PyObject_GetAttr(m, ah, kR)
	a = m.M
	bs = uX
	goto ea
eb:
	kT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kT {
		goto b0
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kU
	if kU != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	kV = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < kV {
		goto eR
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = kV + 1
eR:
	uY = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[96])))
	uZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(uZ)+72))
	if kX == 0 {
		goto eS
	}
	u0 = m.T0[kX].(func(*base.Module, int32, int32) int32)(m, c, kW)
	a = m.M
	bt = u0
eT:
	if bt == 0 {
		cK = br
		cL = fH
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = u2
	u3 = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[106])))
	kY = 0
	u5 = m.Env.PyObject_VectorcallMethod(m, u4, b, int32(-2147483645), kY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u5
	dj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dj == kY {
		goto ax
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < kZ {
		goto ax
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = k0
	if k0 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	k1 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < k1 {
		goto b1
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = k2
	if k2 != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
b1:
	fI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k3 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < k3 {
		goto b2
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = k4
	if k4 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
b2:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bu
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o == bu {
		cK = bu
		cL = fH
		goto j
	}
	if n == 0 {
		goto ay
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < k5 {
		goto ay
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = k6
	if k6 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ay:
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k7
	k8 = m.G1
	u6 = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[93])))
	fJ = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[94])))
	u7 = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, u6, fJ, u7)
	a = m.M
	if cl == k7 {
		goto eU
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < k9 {
		ai = cl
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = k9 + 1
	ai = cl
b3:
	vb = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[101])))
	vc = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ld = *(*int32)(unsafe.Add(a, uint32(vc)+72))
	if ld == 0 {
		goto eV
	}
	vd = m.T0[ld].(func(*base.Module, int32, int32) int32)(m, ai, lc)
	a = m.M
	fK = vd
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fK
	fL = 560
	if fK != 0 {
		goto eX
	}
	g7 = h
	g8 = ai
	g9 = bu
	ha = fL
	hb = d
	hc = 0
	hd = i
	he = e
	hf = f
	goto ah
eS:
	u1 = m.Env.PyObject_GetAttr(m, c, kW)
	a = m.M
	bt = u1
	goto eT
eU:
	la = m.Env.PyErr_Occurred(m)
	a = m.M
	if la == 0 {
		goto eY
	}
	u8 = m.G15
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	va = m.Env.PyErr_GivenExceptionMatches(m, la, u9)
	a = m.M
	if va == 0 {
		goto bO
	}
	m.Env.PyErr_Clear(m)
	a = m.M
eY:
	lb = Fn3501(m, fJ)
	a = m.M
	if lb == 0 {
		goto bO
	}
	ai = lb
	goto b3
eV:
	ve = m.Env.PyObject_GetAttr(m, ai, lc)
	a = m.M
	fK = ve
	goto eW
eX:
	le = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < le {
		goto b4
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = lf
	if lf != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
b4:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fM
	lg = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < lg {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = lg + 1
eZ:
	vf = m.G1
	lh = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[96])))
	vg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	li = *(*int32)(unsafe.Add(a, uint32(vg)+72))
	if li == 0 {
		goto e0
	}
	vh = m.T0[li].(func(*base.Module, int32, int32) int32)(m, c, lh)
	a = m.M
	bv = vh
e1:
	if bv == 0 {
		g5 = bu
		g6 = fL
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	cm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	vj = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[106])))
	lj = 0
	vl = m.Env.PyObject_VectorcallMethod(m, vk, b, int32(-2147483645), lj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vl
	if cm == lj {
		goto az
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lk {
		goto az
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ll
	if ll != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	lm = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < lm {
		goto b5
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ln
	if ln != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
b5:
	fN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	lo = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < lo {
		goto b6
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = lp
	if lp != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
b6:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fO
	j = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if j == fO {
		g5 = fO
		g6 = fL
		goto ai
	}
	if i == 0 {
		goto aA
	}
	lq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < lq {
		goto aA
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = lr
	if lr != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if ja|base.B2i32(C == fb) != 0 {
		lv = ja
		goto b7
	}
	ls = 0
	lt = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if ls <= lt {
		lv = lt
		goto b7
	}
	lu = 0
	rU = h
	rV = lu
	rW = ls
	rX = 561
	rY = d
	rZ = lu
	r0 = e
	r1 = f
e2:
	goto ej
e0:
	vi = m.Env.PyObject_GetAttr(m, c, lh)
	a = m.M
	bv = vi
	goto e1
b7:
	if lv == 0 {
		goto e3
	}
	lw = *(*int32)(unsafe.Add(a, uint32(c)))
	if lw < 1073741824 {
		ly = lw
		fP = c
		goto b8
	}
	p = c
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	if h == 0 {
		goto aB
	}
	lz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < lz {
		goto aB
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = lA
	if lA != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	vm = *(*int32)(unsafe.Add(a, uint32(F)+92))
	fQ = vm
e4:
	a4 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if a4 == 0 {
		goto e5
	}
	vn = m.G5
	if a4 != vn {
		goto e6
	}
e5:
	lB = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	if lB != 0 {
		fQ = lB
		goto e4
	}
	fR = 0
	t = fR
	aB = fR
	w = fR
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	lE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < lE {
		lF = c
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = lE + 1
	vp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	lF = vp
e8:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fT
	*(*int32)(unsafe.Add(a, uint32(b))) = lF
	vq = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[107])))
	lG = m.Env.PyObject_VectorcallMethod(m, vr, b, int32(-2147483647), fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lG
	dk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dk == fT {
		r = lG
		goto e9
	}
	lH = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lH {
		goto ca
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = lI
	if lI != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
ca:
	vs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	r = vs
e9:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	if r != 0 {
		goto fa
	}
	T = 563
	U = d
	V = aj
	W = 0
	X = e
	Y = f
d:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dY == 0 {
		goto aC
	}
	py = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < py {
		goto aC
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = pz
	if pz != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
aC:
	pA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pA
	if V == pA {
		Z = T
		ap = U
		aI = W
		aq = X
		ar = Y
		goto x
	}
	dZ = T
	d0 = U
	d1 = V
	d2 = W
	d3 = X
	d4 = Y
fb:
	pB = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < pB {
		Z = dZ
		ap = d0
		aI = d2
		aq = d3
		ar = d4
		goto x
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = pC
	if pC != 0 {
		Z = dZ
		ap = d0
		aI = d2
		aq = d3
		ar = d4
		goto x
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
	Z = dZ
	ap = d0
	aI = d2
	aq = d3
	ar = d4
x:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if d5 == 0 {
		goto aD
	}
	pD = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < pD {
		goto aD
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = pE
	if pE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
aD:
	pF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pF
	if aI == pF {
		goto aE
	}
	pG = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < pG {
		goto aE
	}
	pH = pG + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = pH
	if pH != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aE:
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if d6 == 0 {
		goto aF
	}
	pI = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < pI {
		goto aF
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = pJ
	if pJ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
aF:
	d7 = *(*int32)(unsafe.Add(a, uint32(F)+88))
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d7
	if d7 == bD {
		aJ = bD
		goto cb
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gJ
	pK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < pK {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = pK + 1
fc:
	cD = *(*int32)(unsafe.Add(a, uint32(d7)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	if cD == 0 {
		aJ = bD
		goto cb
	}
	pL = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < pL {
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = pL + 1
fd:
	aJ = cD
cb:
	pM = m.G1
	xQ = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[93])))
	gK = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[104])))
	xR = *(*int32)(unsafe.Add(a, uint32(gK)+12))
	cE = m.Env.X_PyDict_GetItem_KnownHash(m, xQ, gK, xR)
	a = m.M
	if cE == 0 {
		goto fe
	}
	pN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < pN {
		l = cE
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = pN + 1
	l = cE
cc:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == l {
		d9 = 1
		goto aG
	}
	xV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+84))
	if -1 < xW {
		goto aH
	}
	xX = int32(*(*uint8)(unsafe.Add(a, uint32(J)+87)))
	if xX&64 == 0 {
		goto aH
	}
	xY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	pQ = *(*int32)(unsafe.Add(a, uint32(xY)+84))
	if -1 < pQ {
		goto cd
	}
	xZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if xZ&64 == 0 {
		goto cd
	}
	pR = 1
	if J == l {
		cF = pR
		goto m
	}
	gL = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if gL == 0 {
		goto ff
	}
	pS = *(*int32)(unsafe.Add(a, uint32(gL)+8))
	if 1 <= pS {
		goto fg
	}
	pW = 0
fh:
	d9 = pW
aG:
	p4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p4 {
		goto ce
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = p5
	if p5 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ce:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+68))
	eb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if eb == 0 {
		goto cf
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(eb)+20))
	if x8 == aJ {
		goto cf
	}
	x9 = m.Env.PyException_SetTraceback(m, eb, aJ)
	a = m.M
cf:
	ec = *(*int32)(unsafe.Add(a, uint32(F)+88))
	*(*int32)(unsafe.Add(a, uint32(F)+88)) = eb
	if ec == 0 {
		goto aI
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < p6 {
		goto aI
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = p7
	if p7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aI:
	if ea == 0 {
		goto aJ
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < p8 {
		goto aJ
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = p9
	if p9 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
aJ:
	if aJ == 0 {
		goto aK
	}
	qa = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < qa {
		goto aK
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = qb
	if qb != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
aK:
	ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ed
	if d9 == ed {
		goto fi
	}
	qc = m.G1
	Fn3477(m, qc+52670, Z, qc+1979)
	a = m.M
	Fn3478(m, F, b+72, b+64, b+68)
	a = m.M
	gW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	qd = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < qd {
		K = gW
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = qd + 1
	ya = *(*int32)(unsafe.Add(a, uint32(b)+64))
	K = ya
fj:
	bF = *(*int32)(unsafe.Add(a, uint32(K)+4))
	yb = m.G63
	if bF == yb {
		goto y
	}
	yc = m.G64
	if bF == yc {
		goto y
	}
	yd = m.G39
	if bF == yd {
		goto y
	}
	ye = m.G65
	if bF == ye {
		goto y
	}
	yf = m.G15
	if bF != yf {
		goto fk
	}
y:
	ee = *(*int32)(unsafe.Add(a, uint32(K)+12))
	qe = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < qe {
		bh = ee
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = qe + 1
	bh = ee
cg:
	qW = 0
	bH = Fn3680(m, bh, qW, qW)
	a = m.M
	if bH != 0 {
		goto fl
	}
	g3 = 0
	g4 = bh
ch:
	cI = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bI
	Fn3459(m, g3)
	a = m.M
	Fn3459(m, g4)
	a = m.M
	Fn3626(m, cI, b+48, b+44, b+40)
	a = m.M
	Fn3478(m, cI, b+60, b+56, b+52)
	a = m.M
	qZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if qZ <= 1073741823 {
		goto fm
	}
	bJ = b + 40
	bK = b + 44
	cJ = 598
	bL = cI
	bM = b + 56
	bN = b + 52
	bO = b + 60
	bP = b + 48
z:
	yz = *(*int32)(unsafe.Add(a, uint32(bP)))
	yA = *(*int32)(unsafe.Add(a, uint32(bK)))
	yB = *(*int32)(unsafe.Add(a, uint32(bJ)))
	Fn3479(m, bL, yz, yA, yB)
	a = m.M
	yC = *(*int32)(unsafe.Add(a, uint32(bO)))
	yD = *(*int32)(unsafe.Add(a, uint32(bM)))
	yE = *(*int32)(unsafe.Add(a, uint32(bN)))
	Fn3522(m, bL, yC, yD, yE)
	a = m.M
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(bM))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bO))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bN))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bP))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bK))) = bQ
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bQ
	bj = cJ
i:
	rF = *(*int32)(unsafe.Add(a, uint32(F)+92))
	eo = *(*int32)(unsafe.Add(a, uint32(rF)))
	*(*int32)(unsafe.Add(a, uint32(rF))) = aB
	if eo == 0 {
		goto aL
	}
	rG = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < rG {
		goto aL
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = rH
	if rH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
aL:
	if t == 0 {
		goto aM
	}
	rI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < rI {
		goto aM
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = rJ
	if rJ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	rK = 0
	if w == rK {
		goto aN
	}
	rL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < rL {
		goto aN
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = rM
	if rM != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aN:
	rN = 0
	rU = p
	rV = rN
	rW = rK
	rX = bj
	rY = ap
	rZ = rN
	r0 = aq
	r1 = ar
	goto e2
b8:
	*(*int32)(unsafe.Add(a, uint32(fP))) = ly + 1
	p = fP
	goto b9
e3:
	lx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < lx {
		p = o
		goto b9
	}
	ly = lx
	fP = o
	goto b8
e6:
	lC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lC {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = lC + 1
fn:
	fS = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < lD {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = lD + 1
fo:
	vo = m.Env.PyException_GetTraceback(m, a4)
	a = m.M
	t = fS
	aB = a4
	w = vo
	goto e7
ci:
	h = p
	q = c
	s = ag
	d = rR
	i = j
	n = o
	e = rS
	f = rT
	goto c
cj:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	rR = rO
	rS = rP
	rT = rQ
	goto ci
fa:
	if f == 0 {
		goto aO
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < lJ {
		goto aO
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = lK
	if lK != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	vt = m.G5
	vu = m.G12
	vv = m.G11
	lL = base.B2i32(r == vv)
	lM = lL | (base.B2i32(r == vu) | base.B2i32(r == vt))
	if lM != 1 {
		goto fp
	}
	vw = m.G11
	lP = base.B2i32(r == vw)
fq:
	if lP == 0 {
		dn = e
		goto aP
	}
	lQ = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[93])))
	fU = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[94])))
	vy = *(*int32)(unsafe.Add(a, uint32(fU)+12))
	cn = m.Env.X_PyDict_GetItem_KnownHash(m, vx, fU, vy)
	a = m.M
	if cn == 0 {
		goto fr
	}
	lR = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < lR {
		goto fs
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = lR + 1
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cn
	dl = cn
ft:
	vC = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[96])))
	vD = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	lV = *(*int32)(unsafe.Add(a, uint32(vD)+72))
	if lV == 0 {
		goto fu
	}
	vE = m.T0[lV].(func(*base.Module, int32, int32) int32)(m, dl, lU)
	a = m.M
	fW = vE
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fW
	fX = 564
	if fW == 0 {
		dX = fX
		goto aQ
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	lW = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < lW {
		goto ck
	}
	lX = lW + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = lX
	if lX != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	vG = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[108])))
	vH = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if co != vH {
		goto fw
	}
	vI = m.G5
	if bw != vI {
		goto A
	}
	cp = 1
B:
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l9 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < l9 {
		goto cl
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = ma
	if ma != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
cl:
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mb
	if cp == mb {
		dn = e
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	mc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mc {
		md = c
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = mc + 1
	vS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	md = vS
fx:
	vT = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = vT
	*(*int32)(unsafe.Add(a, uint32(b))) = md
	vU = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[109])))
	if a5 == 0 {
		goto fy
	}
	me = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < me {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = me + 1
fz:
	vV = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[110])))
	vX = m.Env.PyObject_VectorcallMethod(m, vW, b, int32(-2147483647), a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vX
	dm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dm == 0 {
		goto aR
	}
	mf = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < mf {
		goto aR
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = mg
	if mg != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	mh = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < mh {
		goto cm
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = mi
	if mi != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cm:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a6 != 0 {
		goto fA
	}
fy:
	dX = 567
aQ:
	T = dX
	U = d
	V = aj
	W = 0
	X = e
	Y = r
	goto d
C:
	T = dU
	U = d
	V = 0
	W = dV
	X = dW
	Y = r
	goto d
fp:
	lN = 0
	lO = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if lN <= lO {
		lP = lO
		goto fq
	}
	dU = 564
	dV = lN
	dW = e
	goto C
aS:
	T = 568
	U = d
	V = gH
	W = gI
	X = a6
	Y = r
	goto d
aT:
	gH = aj
	gI = 0
	goto aS
cn:
	T = 571
	U = d
	V = aj
	W = 0
	X = x
	Y = y
	goto d
f:
	px = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = px
	Z = be
	ap = bf
	aI = px
	aq = x
	ar = y
	goto x
co:
	be = 577
	bf = k
	goto f
a:
	pq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pq
	if t == pq {
		goto aU
	}
	pr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < pr {
		goto aU
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ps
	if ps != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aU:
	if aB == 0 {
		goto aV
	}
	pt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < pt {
		goto aV
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = pu
	if pu != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
aV:
	if w == 0 {
		h = p
		q = c
		s = ag
		d = u
		i = j
		n = o
		e = x
		f = y
		goto c
	}
	pv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < pv {
		h = p
		q = c
		s = ag
		d = u
		i = j
		n = o
		e = x
		f = y
		goto c
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = pw
	if pw != 0 {
		h = p
		q = c
		s = ag
		d = u
		i = j
		n = o
		e = x
		f = y
		goto c
	}
	rO = u
	rP = x
	rQ = y
	goto cj
n:
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	u = cB
	goto a
fB:
	po = *(*int32)(unsafe.Add(a, uint32(dT)))
	if po <= 1073741823 {
		goto fC
	}
	u = k
	goto a
b:
	T = G
	U = k
	V = H
	W = I
	X = x
	Y = y
	goto d
cp:
	xx = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[111])))
	xy = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(xy)+72))
	if oI == 0 {
		goto fD
	}
	xz = m.T0[oI].(func(*base.Module, int32, int32) int32)(m, dL, oH)
	a = m.M
	ao = xz
fE:
	oJ = 576
	if ao != 0 {
		goto fF
	}
	G = oJ
	H = aj
	I = 0
	goto b
cq:
	G = 580
	H = aj
	I = 0
	goto b
o:
	G = cw
	H = 0
	I = cx
	goto b
cr:
	xt = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	xu = m.G28
	if xt == xu {
		goto fG
	}
	dG = -2147483641
	dH = fa
	dI = aG
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	xv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = xv
	oA = 0
	xw = Fn3502(m, dI, dH, dG, oA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xw
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dJ == oA {
		goto aX
	}
	oB = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < oB {
		goto aX
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = oC
	if oC != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	gA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oD = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < oD {
		goto cs
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = oE
	if oE != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dK != 0 {
		goto fH
	}
	be = 590
	bf = d
	goto f
fI:
	dU = 570
	dV = mC
	dW = dn
	goto C
ct:
	if mI == 0 {
		goto fJ
	}
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mJ
	mK = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[93])))
	f8 = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[94])))
	wj = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	cr = m.Env.X_PyDict_GetItem_KnownHash(m, wi, f8, wj)
	a = m.M
	if cr == mJ {
		goto fK
	}
	mL = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mL {
		am = cr
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = mL + 1
	am = cr
cu:
	wn = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[112])))
	wo = *(*int32)(unsafe.Add(a, uint32(am)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(wo)+72))
	if mP == 0 {
		goto fL
	}
	wp = m.T0[mP].(func(*base.Module, int32, int32) int32)(m, am, mO)
	a = m.M
	S = wp
fM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	if S != 0 {
		goto fN
	}
	mQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mQ
	dZ = 571
	d0 = d
	d1 = am
	d2 = mQ
	d3 = x
	d4 = y
	goto fb
fO:
	wd = m.G12
	mF = *(*int32)(unsafe.Add(a, uint32(wd)))
	if 1073741823 < mF {
		goto fP
	}
	we = m.G12
	*(*int32)(unsafe.Add(a, uint32(we))) = mF + 1
fP:
	mG = *(*int32)(unsafe.Add(a, uint32(r)))
	wf = m.G12
	if 1073741823 < mG {
		f7 = wf
		goto cv
	}
	mH = mG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = mH
	wg = m.G12
	if mH != 0 {
		f7 = wg
		goto cv
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	wh = m.G12
	f7 = wh
cv:
	x = a6
	y = f7
	mI = 0
	goto ct
aP:
	if lM != 0 {
		mE = lL
		goto fQ
	}
	mC = 0
	mD = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if mD < mC {
		goto fI
	}
	mE = mD
fQ:
	x = dn
	y = r
	mI = mE
	goto ct
fr:
	lS = m.Env.PyErr_Occurred(m)
	a = m.M
	if lS == 0 {
		goto cw
	}
	vz = m.G15
	vA = *(*int32)(unsafe.Add(a, uint32(vz)))
	vB = m.Env.PyErr_GivenExceptionMatches(m, lS, vA)
	a = m.M
	if vB != 0 {
		goto fR
	}
	lT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lT
	dU = 564
	dV = lT
	dW = e
	goto C
cw:
	fV = Fn3501(m, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fV
	if fV != 0 {
		dl = fV
		goto ft
	}
	dX = 564
	goto aQ
fR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cw
fu:
	vF = m.Env.PyObject_GetAttr(m, dl, lU)
	a = m.M
	fW = vF
	goto fv
fS:
	vR = m.Env.PyUnicode_Equal(m, bw, co)
	a = m.M
	cp = base.B2i32(vR != 0)
	goto B
A:
	ak = m.Env.PyObject_RichCompare(m, bw, co, int32(2))
	a = m.M
	if ak == 0 {
		dX = fX
		goto aQ
	}
	vM = m.G11
	if ak == vM {
		goto cx
	}
	vN = m.G12
	if ak == vN {
		goto cx
	}
	vO = m.G5
	if ak != vO {
		goto fT
	}
cx:
	vP = m.G11
	f0 = base.B2i32(ak == vP)
fU:
	lY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lY {
		goto cy
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = lZ
	if lZ != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
cy:
	l8 = 0
	if l8 <= f0 {
		cp = f0
		goto B
	}
	dU = fX
	dV = l8
	dW = e
	goto C
fw:
	fZ = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	vJ = m.G27
	if fZ == vJ {
		goto A
	}
	vK = m.G26
	if fZ != vK {
		goto fV
	}
	if bw != co {
		goto A
	}
	cp = 1
	goto B
fV:
	vL = m.G10
	if fZ != vL {
		goto A
	}
	if bw != co {
		goto fS
	}
	cp = 1
	goto B
fT:
	vQ = m.Env.PyObject_IsTrue(m, ak)
	a = m.M
	f0 = vQ
	goto fU
fA:
	if e == 0 {
		goto aY
	}
	mj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mj {
		goto aY
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mk
	if mk != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aY:
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ml
	vY = m.G1
	mm = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[113])))
	vZ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	mn = *(*int32)(unsafe.Add(a, uint32(vZ)+72))
	if mn == ml {
		goto fW
	}
	v0 = m.T0[mn].(func(*base.Module, int32, int32) int32)(m, a6, mm)
	a = m.M
	f2 = v0
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f2
	if f2 == 0 {
		goto aT
	}
	mo = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[93])))
	f3 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[110])))
	v3 = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, v2, f3, v3)
	a = m.M
	if cq == 0 {
		goto fY
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < mp {
		al = cq
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = mp + 1
	al = cq
cz:
	v7 = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[114])))
	v8 = *(*int32)(unsafe.Add(a, uint32(al)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(v8)+72))
	if mt == 0 {
		goto fZ
	}
	v9 = m.T0[mt].(func(*base.Module, int32, int32) int32)(m, al, ms)
	a = m.M
	f4 = v9
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f4
	if f4 != 0 {
		goto f1
	}
	gH = al
	gI = 0
	goto aS
fW:
	v1 = m.Env.PyObject_GetAttr(m, a6, mm)
	a = m.M
	f2 = v1
	goto fX
fY:
	mq = m.Env.PyErr_Occurred(m)
	a = m.M
	if mq == 0 {
		goto f2
	}
	v4 = m.G15
	v5 = *(*int32)(unsafe.Add(a, uint32(v4)))
	v6 = m.Env.PyErr_GivenExceptionMatches(m, mq, v5)
	a = m.M
	if v6 == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f2:
	mr = Fn3501(m, f3)
	a = m.M
	if mr == 0 {
		goto aT
	}
	al = mr
	goto cz
fZ:
	wa = m.Env.PyObject_GetAttr(m, al, ms)
	a = m.M
	f4 = wa
	goto f0
f1:
	mu = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < mu {
		goto cA
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = mv
	if mv != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
cA:
	mw = 0
	wb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	wc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mx = Fn3621(m, wb, wc)
	a = m.M
	if !(mw <= mx) {
		gH = 0
		gI = mw
		goto aS
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	my = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < my {
		goto cB
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = mz
	if mz != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	mA = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < mA {
		goto cC
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = mB
	if mB != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if mx != 0 {
		goto fO
	}
	dn = a6
	goto aP
f3:
	Fn3479(m, F, t, aB, w)
	a = m.M
	rR = k
	rS = x
	rT = y
	goto ci
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	n3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n3 {
		n4 = c
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n3 + 1
	xb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	n4 = xb
f4:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gr
	*(*int32)(unsafe.Add(a, uint32(b))) = n4
	xc = m.G1
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[115])))
	n5 = m.Env.PyObject_VectorcallMethod(m, xd, b, int32(-2147483647), gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n5
	dB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dB == gr {
		aE = n5
		goto f5
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < n6 {
		goto cD
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = n7
	if n7 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cD:
	xe = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aE = xe
f5:
	n8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n8
	n9 = 589
	if aE != 0 {
		goto f6
	}
	T = n9
	U = d
	V = 0
	W = n8
	X = x
	Y = y
	goto d
fK:
	mM = m.Env.PyErr_Occurred(m)
	a = m.M
	if mM == 0 {
		goto f7
	}
	wk = m.G15
	wl = *(*int32)(unsafe.Add(a, uint32(wk)))
	wm = m.Env.PyErr_GivenExceptionMatches(m, mM, wl)
	a = m.M
	if wm == 0 {
		goto cn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
f7:
	mN = Fn3501(m, f8)
	a = m.M
	if mN == 0 {
		goto cn
	}
	am = mN
	goto cu
fL:
	wq = m.Env.PyObject_GetAttr(m, am, mO)
	a = m.M
	S = wq
	goto fM
fN:
	mR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < mR {
		goto cE
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = mS
	if mS != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
cE:
	wr = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ws = m.G28
	if wr == ws {
		goto f8
	}
	a7 = S
	do = -2147483647
	dp = bm
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	wt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = wt
	mX = 0
	wu = Fn3502(m, a7, dp, do, mX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wu
	dq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dq == mX {
		goto a0
	}
	mY = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < mY {
		goto a0
	}
	mZ = mY + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = mZ
	if mZ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	m0 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < m0 {
		goto cF
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = m1
	if m1 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if k != 0 {
		goto f9
	}
	be = 571
	bf = d
	goto f
f8:
	f9 = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f9
	bx = *(*int32)(unsafe.Add(a, uint32(S)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < mT {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(f9))) = mT + 1
ga:
	mU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < mU {
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = mU + 1
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	ga = 2
	mV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mV {
		a7 = bx
		do = ga
		dp = b
		goto aZ
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mW
	if mW != 0 {
		a7 = bx
		do = ga
		dp = b
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	a7 = bx
	do = ga
	dp = b
	goto aZ
f9:
	if d == 0 {
		goto a1
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < m2 {
		goto a1
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = m3
	if m3 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if jd != 0 {
		m6 = fd
		goto cG
	}
	m4 = 0
	m5 = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if m4 <= m5 {
		m6 = m5
		goto cG
	}
	G = 572
	H = 0
	I = m4
	goto b
cG:
	if m6 == 0 {
		goto gc
	}
	m7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = m7
	m8 = m.G1
	wv = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[93])))
	gb = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[94])))
	ww = *(*int32)(unsafe.Add(a, uint32(gb)+12))
	cs = m.Env.X_PyDict_GetItem_KnownHash(m, wv, gb, ww)
	a = m.M
	if cs == m7 {
		goto gd
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < m9 {
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = m9 + 1
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cs
	dL = cs
	goto cp
gc:
	nb = m.G1
	wA = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[93])))
	ge = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[94])))
	wB = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	ct = m.Env.X_PyDict_GetItem_KnownHash(m, wA, ge, wB)
	a = m.M
	if ct == 0 {
		goto gf
	}
	nc = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < nc {
		an = ct
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = nc + 1
	an = ct
cH:
	wF = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[101])))
	wG = *(*int32)(unsafe.Add(a, uint32(an)+4))
	ng = *(*int32)(unsafe.Add(a, uint32(wG)+72))
	if ng == 0 {
		goto gg
	}
	wH = m.T0[ng].(func(*base.Module, int32, int32) int32)(m, an, nf)
	a = m.M
	gf = wH
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gf
	dr = 580
	if gf == 0 {
		G = dr
		H = aj
		I = an
		goto b
	}
	nh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < nh {
		goto cI
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ni
	if ni != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
cI:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	nj = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nj {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = nj + 1
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	wL = m.Env.PyObject_VectorcallMethod(m, wK, b, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wL
	nk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < nk {
		goto cJ
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = nl
	if nl != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	nm = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < nm {
		goto cK
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = nn
	if nn != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cK:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gh
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a9 == gh {
		cw = dr
		cx = gh
		goto o
	}
	wM = m.G11
	if a9 == wM {
		goto cL
	}
	wN = m.G12
	if a9 == wN {
		goto cL
	}
	wO = m.G5
	if a9 != wO {
		goto gj
	}
cL:
	wP = m.G11
	ds = a9
	nq = base.B2i32(a9 != wP)
gk:
	nr = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < nr {
		goto cM
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = ns
	if ns != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
cM:
	nt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nt
	if nq == nt {
		goto gl
	}
	if jb|(base.B2i32(l6 == fb)|base.B2i32(l6 == jc)) != 0 {
		nw = jb
		goto gm
	}
	nu = 0
	nv = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if nv < nu {
		cw = dr
		cx = nu
		goto o
	}
	nw = nv
gm:
	if nw != 0 {
		goto f3
	}
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	nx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nx {
		ny = c
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = nx + 1
	wR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ny = wR
gn:
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(b))) = ny
	wS = m.G1
	wT = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[115])))
	nz = m.Env.PyObject_VectorcallMethod(m, wT, b, int32(-2147483647), gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nz
	dt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if dt == gi {
		aC = nz
		goto gp
	}
	nA = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < nA {
		goto cN
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = nB
	if nB != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
cN:
	wU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aC = wU
gp:
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gj
	nC = 583
	if aC == gj {
		cw = nC
		cx = gj
		goto o
	}
	wV = m.G11
	if aC == wV {
		goto cO
	}
	wW = m.G12
	if aC == wW {
		goto cO
	}
	wX = m.G5
	if aC != wX {
		goto gq
	}
cO:
	wY = m.G11
	du = aC
	nF = base.B2i32(aC != wY)
gr:
	nG = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < nG {
		goto cP
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = nH
	if nH != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if nF != 0 {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	nI = 584
	w0 = m.G1
	w1 = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[117])))
	aD = Fn3481(m, w1)
	a = m.M
	if aD != 0 {
		goto gt
	}
	be = nI
	bf = k
	goto f
gd:
	na = m.Env.PyErr_Occurred(m)
	a = m.M
	if na == 0 {
		goto cQ
	}
	wx = m.G15
	wy = *(*int32)(unsafe.Add(a, uint32(wx)))
	wz = m.Env.PyErr_GivenExceptionMatches(m, na, wy)
	a = m.M
	if wz != 0 {
		goto gu
	}
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gc
	G = 576
	H = gc
	I = gc
	goto b
cQ:
	gd = Fn3501(m, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gd
	if gd != 0 {
		dL = gd
		goto cp
	}
	G = 576
	H = aj
	I = 0
	goto b
gu:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cQ
gf:
	nd = m.Env.PyErr_Occurred(m)
	a = m.M
	if nd == 0 {
		goto gv
	}
	wC = m.G15
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	wE = m.Env.PyErr_GivenExceptionMatches(m, nd, wD)
	a = m.M
	if wE == 0 {
		goto cq
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gv:
	ne = Fn3501(m, ge)
	a = m.M
	if ne == 0 {
		goto cq
	}
	an = ne
	goto cH
gg:
	wI = m.Env.PyObject_GetAttr(m, an, nf)
	a = m.M
	gf = wI
	goto gh
gj:
	no = 0
	np = m.Env.PyObject_IsTrue(m, a9)
	a = m.M
	if np < no {
		cw = dr
		cx = no
		goto o
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ds = wQ
	nq = base.B2i32(np == 0)
	goto gk
gq:
	nD = 0
	nE = m.Env.PyObject_IsTrue(m, aC)
	a = m.M
	if nE < nD {
		cw = nC
		cx = nD
		goto o
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	du = wZ
	nF = base.B2i32(nE == 0)
	goto gr
gs:
	nS = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < nS {
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = nS + 1
gw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	w7 = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	w8 = m.G28
	if w7 == w8 {
		goto gx
	}
	dy = -2147483646
	dz = bm
	cu = 0
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = cu
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	nX = 0
	xa = Fn3502(m, w9, dz, dy, nX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xa
	Fn3459(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nX
	gq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	nY = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < nY {
		goto cR
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = nZ
	if nZ != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
cR:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n0
	dA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dA != 0 {
		goto gy
	}
	G = 588
	H = 0
	I = n0
	goto b
gt:
	w2 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	w3 = m.G28
	if w2 == w3 {
		goto gz
	}
	dv = -2147483641
	ba = aD
	dw = fa
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	w4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b))) = w4
	nN = 0
	w5 = Fn3502(m, ba, dw, dv, nN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w5
	w6 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn3459(m, w6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nN
	nO = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < nO {
		goto cS
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = nP
	if nP != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dx != 0 {
		goto gA
	}
	be = nI
	bf = k
	goto f
gz:
	gk = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gk
	by = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < nJ {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = nJ + 1
gB:
	nK = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < nK {
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = nK + 1
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	gl = 8
	nL = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < nL {
		dv = gl
		ba = by
		dw = b
		goto a3
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = nM
	if nM != 0 {
		dv = gl
		ba = by
		dw = b
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	dv = gl
	ba = by
	dw = b
	goto a3
gA:
	nQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if !(nQ <= 1073741823) {
		u = k
		goto a
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = nR
	if nR == 0 {
		cB = k
		cC = dx
		goto n
	}
	u = k
	goto a
gx:
	bz = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	gm = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	nT = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nT {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = nT + 1
gD:
	nU = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < nU {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = nU + 1
gE:
	gn = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gm
	gp = 3
	nV = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < nV {
		dy = gp
		dz = b
		cu = bz
		goto a2
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = nW
	if nW != 0 {
		dy = gp
		dz = b
		cu = bz
		goto a2
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
	dy = gp
	dz = b
	cu = bz
	goto a2
gy:
	n1 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if !(n1 <= 1073741823) {
		u = k
		goto a
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = n2
	if n2 == 0 {
		cB = k
		cC = dA
		goto n
	}
	u = k
	goto a
f6:
	xf = m.G11
	if aE == xf {
		goto cT
	}
	xg = m.G12
	if aE == xg {
		goto cT
	}
	xh = m.G5
	if aE != xh {
		goto gF
	}
cT:
	xi = m.G11
	dC = aE
	oc = base.B2i32(aE != xi)
gG:
	od = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < od {
		goto cU
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = oe
	if oe != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if oc != 0 {
		goto gH
	}
	of = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = of
	og = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[93])))
	gs = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[117])))
	xl = *(*int32)(unsafe.Add(a, uint32(gs)+12))
	cv = m.Env.X_PyDict_GetItem_KnownHash(m, xk, gs, xl)
	a = m.M
	if cv == of {
		goto gI
	}
	oh = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < oh {
		goto gJ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = oh + 1
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	aG = cv
	goto cr
gF:
	oa = 0
	ob = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	if !(oa <= ob) {
		T = n9
		U = d
		V = oa
		W = 0
		X = x
		Y = y
		goto d
	}
	xj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dC = xj
	oc = base.B2i32(ob == 0)
	goto gG
gH:
	oj = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < oj {
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = oj + 1
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l5
	xp = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	xq = m.G28
	if xp == xq {
		goto gL
	}
	aF = 0
	dD = bm
	dE = -2147483646
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	xr = *(*int32)(unsafe.Add(a, uint32(b)+64))
	oo = 0
	xs = Fn3502(m, xr, dD, dE, oo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xs
	if aF == oo {
		goto a5
	}
	op = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < op {
		goto a5
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = oq
	if oq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	gx = *(*int32)(unsafe.Add(a, uint32(b)+64))
	or = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < or {
		goto cV
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = os
	if os != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
cV:
	ot = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ot
	dF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dF != 0 {
		goto gM
	}
	T = 594
	U = d
	V = 0
	W = ot
	X = x
	Y = y
	goto d
gI:
	oi = m.Env.PyErr_Occurred(m)
	a = m.M
	if oi == 0 {
		goto cW
	}
	xm = m.G15
	xn = *(*int32)(unsafe.Add(a, uint32(xm)))
	xo = m.Env.PyErr_GivenExceptionMatches(m, oi, xn)
	a = m.M
	if xo != 0 {
		goto gN
	}
	be = 590
	bf = d
	goto f
cW:
	gt = Fn3501(m, gs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gt
	if gt != 0 {
		aG = gt
		goto cr
	}
	be = 590
	bf = d
	goto f
gN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cW
gL:
	bA = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	gu = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	ok = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ok {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = ok + 1
gO:
	ol = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < ol {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(gu))) = ol + 1
gP:
	gv = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gu
	gw = 3
	om = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < om {
		aF = bA
		dD = b
		dE = gw
		goto a4
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = on
	if on != 0 {
		aF = bA
		dD = b
		dE = gw
		goto a4
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
	aF = bA
	dD = b
	dE = gw
	goto a4
gM:
	ou = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < ou {
		u = d
		goto a
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = ov
	if ov != 0 {
		u = d
		goto a
	}
	cB = d
	cC = dF
	goto n
fG:
	gy = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gy
	bB = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	ow = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < ow {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = ow + 1
gQ:
	ox = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ox {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = ox + 1
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bB
	gz = 8
	oy = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < oy {
		dG = gz
		dH = b
		dI = bB
		goto aW
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = oz
	if oz != 0 {
		dG = gz
		dH = b
		dI = bB
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	dG = gz
	dH = b
	dI = bB
	goto aW
fH:
	oF = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < oF {
		u = d
		goto a
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = oG
	if oG == 0 {
		cB = d
		cC = dK
		goto n
	}
	u = d
	goto a
fD:
	xA = m.Env.PyObject_GetAttr(m, dL, oH)
	a = m.M
	ao = xA
	goto fE
fF:
	gB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	oK = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < oK {
		goto cX
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = oL
	if oL != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
cX:
	oM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oM
	xB = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	xC = m.G28
	if xB == xC {
		goto gS
	}
	dM = oM
	bb = ao
	dN = -2147483646
	dO = bm
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = dM
	oR = 0
	xD = Fn3502(m, bb, dO, dN, oR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xD
	dP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dP == oR {
		goto a7
	}
	oS = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < oS {
		goto a7
	}
	oT = oS + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = oT
	if oT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	oU = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < oU {
		goto cY
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = oV
	if oV != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
cY:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dQ != 0 {
		goto gT
	}
	oW = 0
	G = oJ
	H = oW
	I = oW
	goto b
gS:
	bC = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	cy = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	oN = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < oN {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = oN + 1
gU:
	oO = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < oO {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = oO + 1
gV:
	gC = 3
	oP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < oP {
		dM = bC
		bb = cy
		dN = gC
		dO = b
		goto a6
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = oQ
	if oQ != 0 {
		dM = bC
		bb = cy
		dN = gC
		dO = b
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	dM = bC
	bb = cy
	dN = gC
	dO = b
	goto a6
gT:
	oX = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < oX {
		goto cZ
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = oY
	if oY != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
cZ:
	oZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oZ
	o0 = m.G1
	xE = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[93])))
	gD = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[103])))
	xF = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	cz = m.Env.X_PyDict_GetItem_KnownHash(m, xE, gD, xF)
	a = m.M
	if cz == oZ {
		goto gW
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < o1 {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = o1 + 1
gX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cz
	aH = cz
gY:
	if jd != 0 {
		o5 = fd
		goto c0
	}
	o3 = 0
	o4 = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if o3 <= o4 {
		o5 = o4
		goto c0
	}
	G = 577
	H = 0
	I = o3
	goto b
gW:
	o2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if o2 == 0 {
		goto gZ
	}
	xG = m.G15
	xH = *(*int32)(unsafe.Add(a, uint32(xG)))
	xI = m.Env.PyErr_GivenExceptionMatches(m, o2, xH)
	a = m.M
	if xI == 0 {
		goto co
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gZ:
	gE = Fn3501(m, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gE
	if gE == 0 {
		goto co
	}
	aH = gE
	goto gY
c0:
	xJ = m.G11
	xK = m.G12
	if o5 != 0 {
		goto g0
	}
	dR = xJ
g1:
	o6 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < o6 {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = o6 + 1
g2:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dR
	xL = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	xM = m.G28
	if xL == xM {
		goto g3
	}
	cA = aH
	pb = -2147483646
	bc = 0
	pc = fa
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	xN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = xN
	xO = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(xO)+uint32(_consts[109])))
	if bd == 0 {
		pn = bc
		goto g5
	}
	pd = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < pd {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = pd + 1
g6:
	xP = m.Env.PyObject_Vectorcall(m, cA, pc, pb, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xP
	if bc == 0 {
		goto a8
	}
	pe = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < pe {
		goto a8
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = pf
	if pf != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
a8:
	gG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	pg = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < pg {
		goto c1
	}
	ph = pg + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = ph
	if ph != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	pi = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < pi {
		goto c2
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = pj
	if pj != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
c2:
	pk = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < pk {
		goto c3
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = pl
	if pl != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
c3:
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pm
	dT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if dT != 0 {
		goto fB
	}
	pn = pm
g5:
	G = 577
	H = pn
	I = 0
	goto b
g0:
	dR = xK
	goto g1
g3:
	dS = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	o7 = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < o7 {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(gF))) = o7 + 1
g7:
	o8 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < o8 {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = o8 + 1
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dS
	o9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < o9 {
		goto c4
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = pa
	if pa != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
c4:
	cA = dS
	pb = 3
	bc = gF
	pc = b
	goto g4
fC:
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = pp
	if pp != 0 {
		u = k
		goto a
	}
	cB = k
	cC = dT
	goto n
fe:
	pO = m.Env.PyErr_Occurred(m)
	a = m.M
	if pO == 0 {
		goto c5
	}
	xS = m.G15
	xT = *(*int32)(unsafe.Add(a, uint32(xS)))
	xU = m.Env.PyErr_GivenExceptionMatches(m, pO, xT)
	a = m.M
	if xU != 0 {
		goto g9
	}
	bj = 597
	goto i
c5:
	pP = Fn3501(m, gK)
	a = m.M
	if pP != 0 {
		l = pP
		goto cc
	}
	bj = 597
	goto i
g9:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c5
aH:
	x7 = m.Env.PyErr_GivenExceptionMatches(m, J, l)
	a = m.M
	d9 = x7
	goto aG
cd:
	if pQ&67108864 == 0 {
		goto aH
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if 1 <= gP {
		goto ha
	}
	gV = 0
c6:
	d9 = gV
	goto aG
m:
	pW = cF
	goto fh
ff:
	gO = J
hb:
	if gO == 0 {
		goto hc
	}
	pV = *(*int32)(unsafe.Add(a, uint32(gO)+128))
	if pV != l {
		gO = pV
		goto hb
	}
	cF = pR
	goto m
fg:
	gM = gL + 16
	gN = pS + -1
hd:
	pT = *(*int32)(unsafe.Add(a, uint32(gM)))
	pU = base.B2i32(pT == l)
	if pT == l {
		cF = pU
		goto m
	}
	if gN != 0 {
		gM = gM + 4
		gN = gN + -1
		goto hd
	}
	cF = pU
	goto m
hc:
	x0 = m.G18
	cF = base.B2i32(l == x0)
	goto m
ha:
	gQ = l + 16
	pX = gP
he:
	x1 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if J == x1 {
		goto hf
	}
	pY = pX + -1
	if pY != 0 {
		gQ = gQ + 4
		pX = pY
		goto he
	}
	gR = 0
hg:
	bE = *(*int32)(unsafe.Add(a, uint32(l+16+gR<<2)))
	x2 = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	x3 = *(*int32)(unsafe.Add(a, uint32(x2)+84))
	if -1 < x3 {
		goto p
	}
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+87)))
	if x4&64 == 0 {
		goto p
	}
	d8 = 1
	if J == bE {
		cG = d8
		goto q
	}
	gS = *(*int32)(unsafe.Add(a, uint32(J)+172))
	if gS == 0 {
		goto hh
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	if pZ < 1 {
		goto p
	}
	gT = gS + 16
	p0 = pZ
hi:
	x5 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if x5 == bE {
		cG = d8
		goto q
	}
	p1 = p0 + -1
	if p1 == 0 {
		goto p
	}
	gT = gT + 4
	p0 = p1
	goto hi
hf:
	gV = 1
	goto c6
q:
	gV = cG
	goto c6
hj:
	cG = 0
	goto q
p:
	p3 = gR + 1
	if p3 != gP {
		gR = p3
		goto hg
	}
	goto hj
hh:
	gU = J
hk:
	if gU == 0 {
		goto hl
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(gU)+128))
	if p2 != bE {
		gU = p2
		goto hk
	}
	cG = d8
	goto q
hl:
	x6 = m.G18
	if bE == x6 {
		cG = d8
		goto q
	}
	goto p
c7:
	m.Env.X_Py_Dealloc(m, ry)
	a = m.M
	bJ = rw
	bK = rx
	cJ = rz
	bL = rA
	bM = rB
	bN = rC
	bO = rD
	bP = rE
	goto z
g:
	ro = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = ro
	rp = *(*int32)(unsafe.Add(a, uint32(F)+92))
	en = *(*int32)(unsafe.Add(a, uint32(rp)))
	*(*int32)(unsafe.Add(a, uint32(rp))) = aB
	if en == ro {
		goto a9
	}
	rq = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < rq {
		goto a9
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = rr
	if rr != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
a9:
	if t == 0 {
		goto ba
	}
	rs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < rs {
		goto ba
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = rt
	if rt != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
ba:
	if w == 0 {
		h = p
		q = c
		s = ag
		d = ap
		i = j
		n = o
		e = aq
		f = ar
		goto c
	}
	ru = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ru {
		h = p
		q = c
		s = ag
		d = ap
		i = j
		n = o
		e = aq
		f = ar
		goto c
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = rv
	if rv != 0 {
		h = p
		q = c
		s = ag
		d = ap
		i = j
		n = o
		e = aq
		f = ar
		goto c
	}
	rO = ap
	rP = aq
	rQ = ar
	goto cj
fm:
	rg = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = rg
	rh = b + 52
	ri = b + 56
	rj = b + 60
	rk = b + 40
	rl = b + 44
	rm = b + 48
	rn = 598
	if rg == 0 {
		rw = rk
		rx = rl
		ry = K
		rz = rn
		rA = cI
		rB = ri
		rC = rh
		rD = rj
		rE = rm
		goto c7
	}
	bJ = rk
	bK = rl
	cJ = rn
	bL = cI
	bM = ri
	bN = rh
	bO = rj
	bP = rm
	goto z
c8:
	m.Env.X_Py_Dealloc(m, rf)
	a = m.M
	bi = re
	goto g
hm:
	q0 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < q0 {
		goto c9
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = q1
	if q1 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
c9:
	q2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < q2 {
		goto da
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = q3
	if q3 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
da:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ek == 0 {
		goto bb
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < q4 {
		goto bb
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = q5
	if q5 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bb:
	q6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q6
	el = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if el == q6 {
		goto bc
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < q7 {
		goto bc
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = q8
	if q8 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
bc:
	q9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q9
	ra = b + 68
	em = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if em == q9 {
		bi = ra
		goto g
	}
	rb = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < rb {
		bi = ra
		goto g
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = rc
	rd = b + 68
	if rc != 0 {
		bi = rd
		goto g
	}
	re = rd
	rf = em
	goto c8
fi:
	qi = *(*int32)(unsafe.Add(a, uint32(F)+88))
	yj = m.G54
	if qi == 0 {
		bj = Z
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(qi)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(yj)))
	if bg == aK {
		goto bd
	}
	yk = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	qj = *(*int32)(unsafe.Add(a, uint32(yk)+84))
	if qj&67108864 == 0 {
		goto hn
	}
	yl = Fn3499(m, bg, aK)
	a = m.M
	g1 = yl
db:
	if g1 == 0 {
		bj = Z
		goto i
	}
bd:
	qo = m.G1
	Fn3477(m, qo+52670, Z, qo+1979)
	a = m.M
	Fn3478(m, F, b+68, b+64, b+72)
	a = m.M
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	qp = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < qp {
		z = g2
		goto ho
	}
	*(*int32)(unsafe.Add(a, uint32(g2))) = qp + 1
	yt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	z = yt
ho:
	yu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	yv = m.G10
	if yu != yv {
		goto hp
	}
	qq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qq {
		ef = z
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = qq + 1
	ef = z
dc:
	D = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if D != 0 {
		goto hq
	}
	qx = ef
	qy = 0
hr:
	cH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bG
	Fn3459(m, qx)
	a = m.M
	Fn3459(m, qy)
	a = m.M
	Fn3626(m, cH, b+52, b+56, b+60)
	a = m.M
	Fn3478(m, cH, b+40, b+44, b+48)
	a = m.M
	qz = *(*int32)(unsafe.Add(a, uint32(z)))
	if qz <= 1073741823 {
		goto hs
	}
	bJ = b + 60
	bK = b + 56
	cJ = 600
	bL = cH
	bM = b + 44
	bN = b + 48
	bO = b + 40
	bP = b + 52
	goto z
fk:
	yg = m.G1
	qf = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[118])))
	qg = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if qg == 0 {
		goto ht
	}
	yh = m.T0[qg].(func(*base.Module, int32, int32) int32)(m, K, qf)
	a = m.M
	gX = yh
hu:
	if gX != 0 {
		bh = gX
		goto cg
	}
	qh = 0
	g3 = qh
	g4 = qh
	goto ch
ht:
	yi = m.Env.PyObject_GetAttr(m, K, qf)
	a = m.M
	gX = yi
	goto hu
hn:
	ym = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+84))
	if -1 < yn {
		goto D
	}
	if -1 < qj {
		goto D
	}
	yo = *(*int32)(unsafe.Add(a, uint32(bg)+84))
	if yo&1073741824 == 0 {
		goto D
	}
	yp = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+87)))
	if yp&64 == 0 {
		goto D
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bg)+172))
	if gY == 0 {
		goto hv
	}
	qk = *(*int32)(unsafe.Add(a, uint32(gY)+8))
	if qk < 1 {
		bj = Z
		goto i
	}
	gZ = gY + 16
	ql = qk
hw:
	yq = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if yq == aK {
		goto bd
	}
	qm = ql + -1
	if qm == 0 {
		bj = Z
		goto i
	}
	gZ = gZ + 4
	ql = qm
	goto hw
D:
	ys = m.Env.PyErr_GivenExceptionMatches(m, bg, aK)
	a = m.M
	g1 = ys
	goto db
hv:
	g0 = bg
hx:
	if g0 == 0 {
		goto hy
	}
	qn = *(*int32)(unsafe.Add(a, uint32(g0)+128))
	if qn != aK {
		g0 = qn
		goto hx
	}
	goto bd
hy:
	yr = m.G18
	g1 = base.B2i32(aK == yr)
	goto db
dd:
	qI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < qI {
		goto de
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = qJ
	if qJ != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
de:
	qK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < qK {
		goto df
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = qL
	if qL != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
df:
	eh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if eh == 0 {
		goto be
	}
	qM = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < qM {
		goto be
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = qN
	if qN != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
be:
	qO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qO
	ei = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ei == qO {
		goto bf
	}
	qP = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < qP {
		goto bf
	}
	qQ = qP + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = qQ
	if qQ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
bf:
	qR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qR
	qS = b + 72
	ej = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ej == qR {
		bi = qS
		goto g
	}
	qT = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < qT {
		bi = qS
		goto g
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = qU
	qV = b + 72
	if qU == 0 {
		re = qV
		rf = ej
		goto c8
	}
	bi = qV
	goto g
dg:
	qx = 0
	qy = qw
	goto hr
hp:
	qr = m.Env.PyObject_Str(m, z)
	a = m.M
	if qr != 0 {
		ef = qr
		goto dc
	}
	qw = 0
	goto dg
hq:
	qs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < qs {
		goto hz
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = qs + 1
hz:
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = o
	qt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qt {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = qt + 1
hA:
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = ef
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = j
	qu = *(*int32)(unsafe.Add(a, uint32(g)+16))
	eg = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if qu <= eg {
		goto dh
	}
	if eg <= qu>>1 {
		goto dh
	}
	qv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < qv {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = qv + 1
hB:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eg + 1
	yw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(yw+eg<<2))) = D
	goto dd
dh:
	yx = m.Env.PyList_Append(m, g, D)
	a = m.M
	if yx != -1 {
		goto dd
	}
	qw = D
	goto dg
hs:
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = qA
	qB = b + 48
	qC = b + 44
	qD = b + 40
	qE = b + 60
	qF = b + 56
	qG = b + 52
	qH = 600
	if qA != 0 {
		bJ = qE
		bK = qF
		cJ = qH
		bL = cH
		bM = qC
		bN = qB
		bO = qD
		bP = qG
		goto z
	}
	rw = qE
	rx = qF
	ry = z
	rz = qH
	rA = cH
	rB = qC
	rC = qB
	rD = qD
	rE = qG
	goto c7
fl:
	qX = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < qX {
		goto di
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = qY
	if qY != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
di:
	yy = m.Env.PyList_Extend(m, g, bH)
	a = m.M
	if yy != -1 {
		goto hm
	}
	g3 = bH
	g4 = 0
	goto ch
}
func Fn6808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var av, qK, b, c, qL, qM, c6, gi, qN, qO, qP, c7, gj, qQ, qR, gk int32
	var qS, qT, qU, y, qV, bk, qW, gl, c8, qX, qY, qZ, q0, c9, da, db int32
	var dc, gm, gn, gp, gq, V, q1, q2, q3, q4, q5, dd, gr, gs, gt, gu int32
	var aN, gv, gw, W, q6, bl, q7, gx, de, q8, q9, ra, rb, gy, X, rc int32
	var rd, re, rf, rg, df, gz, gA, gB, rh, a4, ce, gC, gD, gE, ri, rj int32
	var L, aO, dg, gF, gG, gH, rk, rl, rm, rn, ro, dh, di, gI, gJ, gK int32
	var gL, cf, a5, gM, gN, gO, rp, bm, gP, rq, gQ, rr, gR, gS, dj, gT int32
	var gU, gV, gW, gX, gY, gZ, g0, g1, dk, dl, g2, g3, g4, rs, dm, aP int32
	var rt, g5, dn, g6, do, g7, ru, aw, ax, ay, g8, rv, dp, rw, bn, g9 int32
	var ha, rx, ry, rz, hb, dq, aQ, rA, hc, rB, hd, rC, rD, z, he, hf int32
	var hg, rE, hh, dr, rF, hi, rG, rH, cg, rI, rJ, rK, rL, hj, hk, ds int32
	var hl, hm, hn, ho, hp, hq, hr, dt, hs, ht, hu, ch, hv, hw, N, A int32
	var B, C, hx, rM, rN, hy, hz, ci, hA, rO, hB, du, hC, hD, bo, rP int32
	var rQ, rR, rS, dv, hE, hF, rT, rU, rV, bp, hG, dw, hH, dx, dy, hI int32
	var hJ, D, dz, hK, hL, dA, rW, dB, a6, hM, hN, hO, hP, hQ, rX, hR int32
	var hS, rY, rZ, r0, r1, r2, hT, hU, cj, r3, dC, hV, hW, hX, hY, hZ int32
	var h0, bq, r4, r5, r6, r7, h1, h2, h3, h4, h5, r8, dD, r9, br, h6 int32
	var h7, sa, sb, sc, dE, dF, ck, sd, h8, se, h9, sf, sg, O, dG, ia int32
	var ib, ic, sh, id, dH, si, ie, sj, sk, dI, sl, sm, dJ, dK, ig, ih int32
	var ii, ij, ik, bs, il, sn, so, sp, cl, im, in, dL, io, ip, iq, ir int32
	var is, Y, sq, sr, ss, st, it, iu, iv, iw, ix, iy, a7, iz, su, sv int32
	var sw, sx, sy, iA, dM, iB, iC, sz, bt, sA, sB, sC, sD, iD, iE, iF int32
	var sE, sF, bu, sG, iG, sH, iH, sI, sJ, dN, dO, iI, iJ, iK, sK, iL int32
	var dP, sL, iM, sM, sN, dQ, dR, sO, sP, dS, bv, iN, iO, dT, dU, dV int32
	var iP, iQ, bw, cm, cn, sQ, sR, P, dW, iR, iS, dX, dY, iT, iU, iV int32
	var co, sS, sT, sU, sV, iW, iX, iY, iZ, i0, sW, i1, dZ, sX, i2, sY int32
	var sZ, F, s0, s1, s2, s3, i3, i4, i5, i6, i7, d0, s4, s5, bx, s6 int32
	var i8, s7, i9, s8, s9, Z, ja, d1, jb, jc, jd, ta, je, tb, jf, tc int32
	var td, jg, d2, te, jh, ji, d3, tf, tg, by, th, jj, ti, jk, tj, tk int32
	var d4, d5, jl, jm, bz, jn, tl, jo, d6, tm, jp, tn, to, cp, tp, tq int32
	var tr, a8, d7, jq, jr, d8, js, jt, ju, jv, jw, jx, jy, jz, p, jA int32
	var ts, tt, jB, jC, d9, jD, tu, jE, ea, jF, jG, bA, tv, tw, tx, ty int32
	var eb, jH, jI, jJ, tz, tA, tB, ec, jK, ed, jL, jM, jN, cq, E, jO int32
	var jP, ee, tC, ef, eg, jQ, jR, jS, jT, jU, tD, jV, jW, tE, tF, tG int32
	var jX, tH, tI, jY, jZ, eh, tJ, j0, j1, ei, j2, j3, j4, tK, j5, tL int32
	var j6, tM, ej, tN, bB, j7, j8, tO, tP, tQ, ek, el, cr, tR, j9, tS int32
	var ka, tT, tU, Q, em, kb, kc, kd, tV, ke, en, tW, kf, tX, tY, eo int32
	var tZ, t0, ep, eq, kg, kh, ki, kj, kk, bC, kl, t1, t2, t3, cs, km int32
	var kn, er, ko, kp, kq, kr, ks, aa, t4, t5, t6, t7, kt, ku, kv, kw int32
	var kx, ky, es, kz, t8, t9, kA, ua, ub, uc, ab, kB, kC, kD, ud, ue int32
	var R, kE, kF, et, kG, kH, kI, uf, ug, uh, ui, kJ, kK, uj, kL, eu int32
	var uk, kM, ul, um, G, kN, un, uo, up, uq, kO, kP, kQ, kR, kS, kT int32
	var kU, ur, ev, us, bD, kV, kW, ut, uu, uv, kX, ac, uw, kY, ux, kZ int32
	var uy, uz, ew, ct, k0, k1, ex, k2, uA, k3, ey, uB, k4, uC, uD, a9 int32
	var uE, k5, uF, uG, k6, ba, cu, k7, k8, k9, la, ez, lb, lc, eA, ld int32
	var le, lf, lg, lh, q, li, uH, uI, lj, lk, eB, ll, uJ, lm, eC, ln int32
	var lo, bE, uK, uL, uM, uN, eD, lp, lq, lr, uO, uP, uQ, eE, ls, eF int32
	var lt, eG, lu, bF, lv, lw, lx, ly, eH, lz, uR, eI, eJ, uS, bG, lA int32
	var eK, lB, lC, eL, lD, uT, lE, lF, uU, uV, uW, lG, uX, uY, uZ, eM int32
	var lH, lI, lJ, lK, lL, lM, lN, lO, bH, bI, eN, u0, lP, lQ, eO, lR int32
	var lS, bJ, u1, u2, u3, u4, lT, lU, lV, lW, u5, eP, u6, bK, lX, lY int32
	var u7, u8, u9, lZ, eQ, cv, va, l3, vb, l4, vc, vd, eR, eS, l5, l6 int32
	var l7, ve, l8, eT, vf, l9, vg, vh, eU, eV, vi, vj, eW, bL, ma, mb int32
	var eX, eY, eZ, mc, md, az, cw, cx, vk, vl, S, me, mf, e0, mg, mh int32
	var mi, e1, mj, mk, vm, vn, vo, vp, ml, mm, mn, mo, mp, mq, mr, ms int32
	var vq, e2, vr, bM, mt, mu, vs, vt, vu, mv, e3, mw, mx, vv, e4, vw int32
	var bN, my, mz, vx, vy, vz, mA, ad, vA, vB, e5, e6, mB, mC, mD, mE int32
	var mF, bb, mG, vC, mH, vD, bO, mI, vE, mJ, vF, cy, mK, mL, e7, mM int32
	var mN, mO, mP, bP, mQ, e8, mR, mS, mT, cz, vG, vH, e9, fa, mU, mV int32
	var fb, fc, fd, mW, mX, cA, cB, vI, vJ, vK, mY, vL, aR, mZ, vM, fe int32
	var cC, m0, m1, m2, m3, ff, m4, m5, m6, m7, m8, m9, na, cD, nb, fg int32
	var vN, vO, aA, vP, vQ, fh, fi, nc, nd, ne, nf, bc, ng, nh, vR, vS int32
	var vT, bQ, ni, vU, nj, H, vV, fj, nk, nl, nm, nn, no, vW, cE, vX int32
	var np, vY, nq, vZ, v0, cF, v1, v2, nr, fk, ns, nt, v3, v4, bR, nu int32
	var v5, nv, v6, v7, fl, fm, nw, nx, ny, fn, nz, nA, nB, fo, nC, nD int32
	var fp, v8, v9, bS, wa, wb, fq, fr, nE, nF, fs, ft, fu, nG, nH, cG int32
	var cH, wc, wd, we, aS, nI, wf, fv, wg, nJ, nK, fw, nL, nM, wh, cI int32
	var nN, wi, nO, wj, wk, wl, fx, wm, wn, fy, wo, wp, fz, nP, nQ, nR int32
	var aB, nS, r, s, t, u, cJ, nT, nU, nV, nW, nX, bT, aC, aD, cK int32
	var nY, nZ, aE, cL, n0, n1, n2, n3, wq, cM, aT, aF, wr, n4, ws, wt int32
	var wu, wv, ww, fA, n5, fB, n6, wx, n7, fC, n8, wy, wz, fD, cN, wA int32
	var fE, wB, bU, n9, oa, wC, wD, wE, ob, ae, wF, wG, fF, fG, oc, od int32
	var oe, of, aU, bd, og, oh, oi, wH, aV, oj, bV, ok, ol, om, on, oo int32
	var op, cO, oq, fH, or, os, wI, ot, aW, aG, wJ, ou, wK, wL, wM, wN int32
	var wO, fI, ov, fJ, ow, wP, ox, fK, oy, wQ, wR, fL, oz, fM, oA, wS int32
	var bW, wT, oB, wU, oC, wV, wW, g, aX, oD, wX, fN, wY, bX, oE, oF int32
	var wZ, w0, w1, oG, af, w2, oH, w3, oI, w4, w5, f, oJ, oK, bY, w6 int32
	var oL, w7, w8, fO, oM, w9, oN, ag, xa, xb, xc, xd, xe, cP, oO, oP int32
	var xf, oQ, xg, cQ, fP, oR, oS, oT, oU, oV, bZ, oW, fQ, fR, fS, xh int32
	var xi, oX, oY, xj, fT, oZ, xk, o0, ah, xl, xm, xn, xo, xp, cR, o1 int32
	var o2, xq, xr, xs, xt, xu, o3, xv, xw, xx, xy, xz, o4, xA, xB, xC int32
	var xD, ai, xE, xF, xG, xH, xI, cS, o5, o6, fU, fV, aH, o7, xJ, o8 int32
	var aI, T, xK, o9, xL, xM, xN, xO, xP, pa, fW, pb, fX, fY, pc, pd int32
	var fZ, pe, xQ, b0, pf, xR, f0, f1, be, xS, aJ, xT, xU, f2, f3, pg int32
	var ph, pi, pj, cT, bf, pk, pl, pm, xV, aY, pn, b1, po, pp, pq, pr int32
	var b2, ps, pt, pu, xW, xX, k, pv, pw, px, py, b3, xY, xZ, aK, x0 int32
	var x1, f4, f5, pz, pA, pB, pC, bg, cU, pD, pE, pF, x2, aZ, pG, b4 int32
	var pH, pI, pJ, pK, pL, pM, pN, b5, pO, pP, f6, x3, pQ, pR, b6, b7 int32
	var pS, I, aL, J, K, bh, cV, pT, pU, pV, pW, pX, pY, pZ, aj, f7 int32
	var x4, p0, p1, f8, p2, b8, p3, f9, p4, b9, ca, p5, ga, p6, p7, p8 int32
	var p9, cW, qa, qb, qc, qd, qe, qf, bi, cX, cY, x5, x6, cZ, qg, qh int32
	var qi, qj, qk, ql, c0, v, w, x, aM, a0, a1, a2, qm, c1, qn, qo int32
	var qp, qq, c2, qr, qs, ak, d, e, al, am, an, gb, gc, gd, ge, gf int32
	var gg, gh, ao, ap, aq, U, ar, as, at, au, c3, qt, qu, qv, qw, qx int32
	var qy, l, n, h, i, j, o, c4, qz, qA, c5, qB, qC, qD, qE, qF int32
	var qG, x7, qH, a3, bj, cb, x8, qI, qJ int32
	var x9, ya, cc, cd float64
	_, _, _, _, _, _, _, _, _, _ = rS, rV, r0, ty, tB, tG, uN, uQ, uW, x6
	av = 0
	qK = m.G0
	b = qK - 192
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = av
	qL = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch qL {
	case 0:
		goto cV
	case 1:
		goto cW
	case 2:
		goto cX
	case 3:
		goto cY
	default:
		qI = b
		qJ = av
	}
cZ:
	m.G0 = qI + 192
	return qJ
t:
	x8 = *(*int32)(unsafe.Add(a, uint32(cb)+188))
	qI = cb
	qJ = x8
	goto cZ
l:
	*(*int32)(unsafe.Add(a, uint32(a3)+56)) = -1
	Fn6691(m, a3)
	a = m.M
	cb = bj
	goto t
c:
	c4 = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if c4 == 0 {
		goto B
	}
	qz = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < qz {
		goto B
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = qA
	if qA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
B:
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+176))
	if c5 == 0 {
		goto C
	}
	qB = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < qB {
		goto C
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = qC
	if qC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
C:
	if h == 0 {
		goto D
	}
	qD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qD {
		goto D
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qE
	if qE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if j == 0 {
		goto E
	}
	qF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qF {
		goto E
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = qG
	if qG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	x7 = *(*int32)(unsafe.Add(a, uint32(n)+88))
	if x7 == 0 {
		a3 = l
		bj = i
		goto l
	}
	qH = m.G1
	Fn6802(m)
	a = m.M
	Fn6677(m, qH+46287, o, qH+1615)
	a = m.M
	a3 = l
	bj = i
	goto l
m:
	c3 = *(*int32)(unsafe.Add(a, uint32(U)+184))
	if c3 == 0 {
		goto F
	}
	qt = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < qt {
		goto F
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = qu
	if qu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
F:
	if ar == 0 {
		goto G
	}
	qv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < qv {
		goto G
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = qw
	if qw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
G:
	if au == 0 {
		l = ao
		n = ap
		h = aq
		i = U
		j = as
		o = at
		goto c
	}
	qx = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < qx {
		l = ao
		n = ap
		h = aq
		i = U
		j = as
		o = at
		goto c
	}
	qy = qx + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = qy
	if qy != 0 {
		l = ao
		n = ap
		h = aq
		i = U
		j = as
		o = at
		goto c
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	l = ao
	n = ap
	h = aq
	i = U
	j = as
	o = at
	goto c
H:
	ao = gb
	ap = gc
	aq = gd
	U = ge
	ar = 0
	as = gf
	at = gg
	au = gh
	goto m
g:
	gb = l0
	gc = l1
	gd = al
	ge = b
	gf = am
	gg = an
	gh = 0
	goto H
a:
	al = 0
	am = d
	an = e
	goto g
h:
	d = 0
	e = ak
	goto a
o:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cK == 0 {
		goto I
	}
	nY = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < nY {
		goto I
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = nZ
	if nZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
I:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aE
	cL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cL == aE {
		goto J
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < n0 {
		goto J
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = n1
	if n1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
J:
	n2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = n2
	n3 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	wq = m.G66
	cM = 123
	if n3 == n2 {
		v = l1
		w = aE
		x = cM
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n3)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(wq)))
	if aT == aF {
		goto K
	}
	wr = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	n4 = *(*int32)(unsafe.Add(a, uint32(wr)+84))
	if n4&67108864 == 0 {
		goto c0
	}
	ws = Fn6809(m, aT, aF)
	a = m.M
	fD = ws
aB:
	if fD == 0 {
		goto L
	}
K:
	cN = m.G1
	Fn6677(m, cN+46253, 123, cN+1615)
	a = m.M
	Fn6804(m, l1, b+184, b+176, b+180)
	a = m.M
	wA = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[119])))
	fE = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[120])))
	wB = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, wA, fE, wB)
	a = m.M
	if bU == 0 {
		goto c1
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < n9 {
		ae = bU
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = n9 + 1
	ae = bU
aC:
	wF = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	wG = m.G28
	if wF == wG {
		goto c2
	}
	aU = 0
	bd = ae
	og = b + 148
	oh = -2147483648
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aU
	oi = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wH
	aV = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[122])))
	if aV != 0 {
		goto c4
	}
	aM = l1
	a0 = bd
	a1 = aU
	a2 = 125
M:
	qm = *(*int32)(unsafe.Add(a, uint32(aM)+92))
	c1 = *(*int32)(unsafe.Add(a, uint32(qm)))
	*(*int32)(unsafe.Add(a, uint32(qm))) = bT
	if c1 == 0 {
		goto N
	}
	qn = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < qn {
		goto N
	}
	qo = qn + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qo
	if qo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
N:
	if aC == 0 {
		goto O
	}
	qp = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < qp {
		goto O
	}
	qq = qp + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = qq
	if qq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
O:
	c2 = 0
	if aD != 0 {
		goto c5
	}
	ao = l0
	ap = aM
	aq = a0
	U = b
	ar = a1
	as = c2
	at = a2
	au = 0
	goto m
f:
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cJ == 0 {
		goto P
	}
	nT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < nT {
		goto P
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = nU
	if nU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
P:
	nV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nV
	if s == nV {
		bT = r
		aC = t
		aD = u
		goto o
	}
	nW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nW {
		bT = r
		aC = t
		aD = u
		goto o
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nX
	if nX != 0 {
		bT = r
		aC = t
		aD = u
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	bT = r
	aC = t
	aD = u
	goto o
i:
	nS = 0
	l = l0
	n = l1
	h = nS
	i = b
	j = nS
	o = aB
	goto c
aD:
	aB = 140
	goto i
aE:
	al = nQ
	am = 0
	an = nR
	goto g
aF:
	d = nP
	e = 144
	goto a
aG:
	d = 0
	e = 144
	goto a
aH:
	m9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < m9 {
		goto aI
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = na
	if na != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aI:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cD
	if m8 != 0 {
		goto c6
	}
	nb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nb
	fg = 148
	vN = m.G1
	vO = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[123])))
	aA = Fn6669(m, vO)
	a = m.M
	if aA == nb {
		nQ = cD
		nR = fg
		goto aE
	}
	vP = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	vQ = m.G28
	if vP == vQ {
		goto c7
	}
	bc = aA
	ng = b + 148
	nh = -2147483648
c8:
	vR = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = vR
	vS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vS
	vT = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bQ
	if bQ != 0 {
		goto c9
	}
	al = cD
	am = bc
	an = fg
	goto g
u:
	d = 0
	e = 155
	goto a
aJ:
	d = m7
	e = 156
	goto a
aK:
	d = 0
	e = 156
	goto a
Q:
	d = 0
	e = 157
	goto a
aL:
	vG = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	vH = m.G28
	if vG == vH {
		goto da
	}
	cA = b + 144 | 4
	cB = -2147483647
R:
	vI = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = vI
	vJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vJ
	vK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = vK
	mY = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = vL
	aR = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[126])))
	if aR == 0 {
		goto Q
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < mZ {
		goto db
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = mZ + 1
db:
	vM = *(*int32)(unsafe.Add(a, uint32(b)+176))
	fe = m.Env.PyObject_Vectorcall(m, vM, cA, cB, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fe
	cC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cC == 0 {
		goto S
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < m0 {
		goto S
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = m1
	if m1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	m2 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < m2 {
		goto aM
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = m3
	if m3 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aM:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+176))
	m4 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < m4 {
		goto aN
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = m5
	if m5 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
aN:
	m6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = m6
	if fe == m6 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fe
	Fn6657(m, 0)
	a = m.M
	a3 = l0
	bj = b
	goto l
T:
	mw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mw
	mx = m.G1
	vv = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[119])))
	e4 = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[120])))
	vw = *(*int32)(unsafe.Add(a, uint32(e4)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, vv, e4, vw)
	a = m.M
	if bN == mw {
		goto dc
	}
	my = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < my {
		ad = bN
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = my + 1
	ad = bN
aO:
	vA = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	vB = m.G28
	if vA == vB {
		goto dd
	}
	mF = b + 148
	bb = ad
	mG = -2147483648
de:
	vC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = vC
	mH = m.G1
	vD = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vD
	bO = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bO
	if bO == 0 {
		mQ = bb
		goto df
	}
	mI = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < mI {
		mJ = bO
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = mI + 1
	vE = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mJ = vE
dg:
	vF = m.Env.PyObject_Vectorcall(m, bb, mF, mG, mJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = vF
	cy = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cy == 0 {
		goto U
	}
	mK = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < mK {
		goto U
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = mL
	if mL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mM = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < mM {
		goto aP
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = mN
	if mN != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	mO = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mO {
		goto aQ
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mP
	if mP != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aQ:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bP != 0 {
		goto dh
	}
	mQ = 0
df:
	al = 0
	am = mQ
	an = 158
	goto g
V:
	li = *(*int32)(unsafe.Add(a, uint32(q)+4))
	uH = m.G21
	if li == uH {
		goto di
	}
	uI = m.G20
	if li != uI {
		goto dj
	}
	lj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if lj != 2 {
		bE = lj
		goto aR
	}
	lk = *(*int32)(unsafe.Add(a, uint32(q)+12))
	eB = *(*int32)(unsafe.Add(a, uint32(lk)))
	ll = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < ll {
		lm = lk
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = ll + 1
	uJ = *(*int32)(unsafe.Add(a, uint32(q)+12))
	lm = uJ
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(lm)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(eC)))
	if ln <= 1073741823 {
		eG = eC
		lu = ln
		goto aS
	}
	bF = eC
aT:
	lv = *(*int32)(unsafe.Add(a, uint32(q)))
	if lv <= 1073741823 {
		goto dl
	}
	bH = bF
	bI = b + 180
v:
	*(*int32)(unsafe.Add(a, uint32(bI))) = 0
	eN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u0
	lP = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < lP {
		goto aU
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = lQ
	if lQ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
aU:
	eO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	lR = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < lR {
		goto aV
	}
	lS = lR + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = lS
	if lS != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
aV:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	u1 = m.G11
	if bJ == u1 {
		goto aW
	}
	u2 = m.G12
	if bJ == u2 {
		goto aW
	}
	u3 = m.G5
	if bJ != u3 {
		goto dm
	}
aW:
	u4 = m.G11
	lV = base.B2i32(bJ == u4)
dn:
	if lV == 0 {
		goto T
	}
	lW = m.G1
	u5 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[119])))
	eP = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[127])))
	u6 = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	bK = m.Env.X_PyDict_GetItem_KnownHash(m, u5, eP, u6)
	a = m.M
	if bK == 0 {
		goto do
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < lX {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = lX + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bK
	cv = bK
dq:
	va = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[128])))
	vb = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	l4 = *(*int32)(unsafe.Add(a, uint32(vb)+72))
	if l4 == 0 {
		goto dr
	}
	vc = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, cv, l3)
	a = m.M
	eR = vc
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eR
	if eR != 0 {
		goto dt
	}
	aB = 156
	goto i
p:
	uj = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[129])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	uk = *(*int32)(unsafe.Add(a, uint32(eu)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(uk)+72))
	if kM == 0 {
		goto du
	}
	ul = m.T0[kM].(func(*base.Module, int32, int32) int32)(m, eu, kL)
	a = m.M
	G = ul
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = G
	kN = 153
	if G == 0 {
		ak = kN
		goto h
	}
	un = m.G11
	if G == un {
		goto aX
	}
	uo = m.G12
	if G == uo {
		goto aX
	}
	up = m.G5
	if G != up {
		goto dw
	}
aX:
	uq = m.G11
	kQ = base.B2i32(G == uq)
dx:
	kR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < kR {
		goto aY
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = kS
	if kS != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
aY:
	kT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = kT
	if kQ == kT {
		goto T
	}
	kU = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[119])))
	ev = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[130])))
	us = *(*int32)(unsafe.Add(a, uint32(ev)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, ur, ev, us)
	a = m.M
	if bD == 0 {
		goto dy
	}
	kV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < kV {
		ac = bD
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = kV + 1
	ac = bD
aZ:
	uw = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[131])))
	ux = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(ux)+72))
	if kZ == 0 {
		goto dz
	}
	uy = m.T0[kZ].(func(*base.Module, int32, int32) int32)(m, ac, kY)
	a = m.M
	ew = uy
dA:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ew
	ct = 155
	if ew == 0 {
		d = ac
		e = ct
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < k0 {
		goto a0
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = k1
	if k1 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
a0:
	ex = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ex
	k2 = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < k2 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = k2 + 1
dB:
	uA = m.G1
	k3 = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[132])))
	ey = *(*int32)(unsafe.Add(a, uint32(c)+28))
	uB = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(uB)+72))
	if k4 == 0 {
		goto dC
	}
	uC = m.T0[k4].(func(*base.Module, int32, int32) int32)(m, ey, k3)
	a = m.M
	a9 = uC
dD:
	if a9 == 0 {
		ak = ct
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a9
	uE = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = uE
	k5 = m.G1
	uF = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = uF
	uG = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[134])))
	k6 = 0
	ba = m.Env.PyObject_VectorcallMethod(m, uG, b+144, int32(-2147483645), k6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ba
	cu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cu == k6 {
		goto W
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < k7 {
		goto W
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = k8
	if k8 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	k9 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < k9 {
		goto a1
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = la
	if la != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
a1:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+176))
	lb = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < lb {
		goto a2
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = lc
	if lc != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
a2:
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eA
	if ba == eA {
		d = eA
		e = ct
		goto a
	}
	ld = Fn6801(m, l0, ba, b+188)
	a = m.M
	le = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < le {
		goto a3
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lf
	if lf != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a3:
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lg
	if ld == 1 {
		goto dE
	}
	if ld != 0 {
		d = lg
		e = ct
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lh
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	q = lh
	goto V
X:
	jA = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ts = m.G21
	if jA == ts {
		goto dF
	}
	tt = m.G20
	if jA != tt {
		goto dG
	}
	jB = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jB != 2 {
		bA = jB
		goto a4
	}
	jC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < jD {
		jE = jC
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = jD + 1
	tu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	jE = tu
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(jE)+4))
	jF = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < jF {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = jF + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ea
a5:
	jM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jM {
		goto a6
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jN
	if jN != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
Y:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = tJ
	j0 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < j0 {
		goto a7
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = j1
	if j1 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
a7:
	ei = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j2
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	j3 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < j3 {
		j5 = j2
		goto dJ
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = j4
	if j4 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
dK:
	tK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j5 = tK
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	tL = m.G5
	if j5 == tL {
		goto p
	}
	j6 = m.G1
	tM = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[119])))
	ej = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[127])))
	tN = *(*int32)(unsafe.Add(a, uint32(ej)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, tM, ej, tN)
	a = m.M
	if bB == 0 {
		goto dL
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < j7 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = j7 + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bB
	cr = bB
dN:
	tR = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[128])))
	tS = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(tS)+72))
	if ka == 0 {
		goto dO
	}
	tT = m.T0[ka].(func(*base.Module, int32, int32) int32)(m, cr, j9)
	a = m.M
	Q = tT
dP:
	if Q != 0 {
		goto dQ
	}
	d = 0
	e = 145
	goto a
a8:
	if h3 == 0 {
		goto a9
	}
	h4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = h4
	h5 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[119])))
	dD = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[127])))
	r9 = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, r8, dD, r9)
	a = m.M
	if br == h4 {
		goto dR
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < h6 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = h6 + 1
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	ck = br
dT:
	sd = m.G1
	h8 = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[128])))
	se = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(se)+72))
	if h9 == 0 {
		goto dU
	}
	sf = m.T0[h9].(func(*base.Module, int32, int32) int32)(m, ck, h8)
	a = m.M
	O = sf
dV:
	if O != 0 {
		goto dW
	}
	d = 0
	e = 136
	goto a
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	bT = aw
	aC = ax
	aD = ay
	goto o
Z:
	hx = *(*int32)(unsafe.Add(a, uint32(N)+4))
	rM = m.G21
	if hx == rM {
		goto dX
	}
	rN = m.G20
	if hx != rN {
		goto dY
	}
	hy = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if hy != 2 {
		bo = hy
		goto bb
	}
	hz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(hz)))
	hA = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hA {
		hB = hz
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = hA + 1
	rO = *(*int32)(unsafe.Add(a, uint32(N)+12))
	hB = rO
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ci
	du = *(*int32)(unsafe.Add(a, uint32(hB)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < hC {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(du))) = hC + 1
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = du
	dx = ci
bc:
	dy = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hI = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < hI {
		goto bd
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = hJ
	if hJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	cj = dx
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cj
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = r3
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dC
	if B == dC {
		goto ab
	}
	hV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hV {
		goto ab
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hW
	if hW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	if A == 0 {
		goto ac
	}
	hX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hX {
		goto ac
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hY
	if hY != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
ac:
	if C == 0 {
		goto ad
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hZ {
		goto ad
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = h0
	if h0 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
ad:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	r4 = m.G11
	if bq == r4 {
		goto be
	}
	r5 = m.G12
	if bq == r5 {
		goto be
	}
	r6 = m.G5
	if bq != r6 {
		goto d1
	}
be:
	r7 = m.G11
	h3 = base.B2i32(bq == r7)
	goto a8
bf:
	rs = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	dm = rs
d2:
	aP = *(*int32)(unsafe.Add(a, uint32(dm)))
	if aP == 0 {
		goto d3
	}
	rt = m.G5
	if aP != rt {
		goto d4
	}
d3:
	g5 = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	if g5 != 0 {
		dm = g5
		goto d2
	}
	dn = 0
	aw = dn
	ax = dn
	ay = dn
d5:
	g8 = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[119])))
	dp = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[130])))
	rw = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	bn = m.Env.X_PyDict_GetItem_KnownHash(m, rv, dp, rw)
	a = m.M
	if bn == 0 {
		goto d6
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < g9 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = g9 + 1
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bn
	aQ = bn
d8:
	rA = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[131])))
	rB = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(rB)+72))
	if hd == 0 {
		goto d9
	}
	rC = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, aQ, hc)
	a = m.M
	z = rC
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = z
	if z != 0 {
		goto eb
	}
	r = aw
	s = 0
	t = ax
	u = ay
	goto f
bg:
	q6 = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[135])))
	q7 = m.G5
	if bl != q7 {
		goto ec
	}
	gx = m.G5
	if W != gx {
		goto w
	}
	a4 = gx
	ce = 1
ae:
	gC = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < gC {
		goto bh
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gD
	if gD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
bh:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gE
	if ce != 0 {
		goto bf
	}
	ri = m.G1
	rj = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[120])))
	L = Fn6669(m, rj)
	a = m.M
	if L == 0 {
		g4 = gE
		goto bi
	}
	aO = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	dg = 120
	if aO != 0 {
		goto ed
	}
	gF = 0
	gb = l0
	gc = l1
	gd = gF
	ge = b
	gf = gF
	gg = dg
	gh = L
	goto H
q:
	gv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gv {
		goto bj
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gw
	if gw != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	goto bf
x:
	gq = 119
	V = m.Env.PyObject_RichCompare(m, y, bk, int32(3))
	a = m.M
	if V == 0 {
		ak = gq
		goto h
	}
	q1 = m.G11
	if V == q1 {
		goto bk
	}
	q2 = m.G12
	if V == q2 {
		goto bk
	}
	q3 = m.G5
	if V != q3 {
		goto ee
	}
bk:
	q4 = m.G11
	dd = base.B2i32(V == q4)
ef:
	gr = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gr {
		goto bl
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gs
	if gs != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bl:
	gt = 0
	if dd < gt {
		d = gt
		e = gq
		goto a
	}
	gu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dd != 0 {
		W = gu
		goto bg
	}
	aN = gu
	goto q
cY:
	if l2 == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l2
	gp = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gp {
		q = l2
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gp + 1
	q = l2
	goto V
cX:
	if l2 == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l2
	gn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gn {
		p = l2
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gn + 1
	p = l2
	goto X
cW:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	da = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	db = *(*int32)(unsafe.Add(a, uint32(c)+48))
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = dc
	if l2 == dc {
		r = c9
		s = dc
		t = da
		u = db
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l2
	gm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gm {
		N = l2
		A = c9
		B = da
		C = db
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gm + 1
	N = l2
	A = c9
	B = da
	C = db
	goto Z
cV:
	qM = m.G5
	if l2 == qM {
		goto eg
	}
	c6 = 0
	gi = 115
	if l2 == c6 {
		d = c6
		e = gi
		goto a
	}
	qN = m.G1
	qO = m.G13
	qP = *(*int32)(unsafe.Add(a, uint32(qO)))
	m.Env.PyErr_SetString(m, qP, qN+48817)
	a = m.M
	d = c6
	e = gi
	goto a
eg:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	gj = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	qQ = m.G9
	qR = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[136])))
	if gj == qQ {
		goto eh
	}
	qS = m.G22
	if gj != qS {
		goto ei
	}
eh:
	qT = Fn6799(m, c7, gk)
	a = m.M
	y = qT
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = y
	if y != 0 {
		goto ek
	}
	aB = 119
	goto i
ei:
	qU = m.Env.PyObject_GetItem(m, c7, gk)
	a = m.M
	y = qU
	goto ej
ek:
	qV = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[137])))
	qW = m.G5
	if bk != qW {
		goto el
	}
	gl = m.G5
	if y == gl {
		aN = gl
		goto q
	}
	goto x
el:
	c8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	qX = m.G27
	if c8 == qX {
		goto x
	}
	qY = m.G26
	if c8 != qY {
		goto em
	}
	if y != bk {
		goto x
	}
	aN = y
	goto q
em:
	qZ = m.G10
	if c8 != qZ {
		goto x
	}
	if y == bk {
		aN = y
		goto q
	}
	q0 = m.Env.PyUnicode_Equal(m, y, bk)
	a = m.M
	if q0 != 0 {
		aN = y
		goto q
	}
	W = y
	goto bg
ee:
	q5 = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	dd = q5
	goto ef
bm:
	a4 = W
	ce = 1
	goto ae
w:
	gy = 119
	X = m.Env.PyObject_RichCompare(m, W, bl, int32(3))
	a = m.M
	if X == 0 {
		ak = gy
		goto h
	}
	rc = m.G11
	if X == rc {
		goto bn
	}
	rd = m.G12
	if X == rd {
		goto bn
	}
	re = m.G5
	if X != re {
		goto en
	}
bn:
	rf = m.G11
	df = base.B2i32(X == rf)
eo:
	gz = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gz {
		goto bo
	}
	gA = gz + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gA
	if gA != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bo:
	gB = 0
	if df < gB {
		d = gB
		e = gy
		goto a
	}
	rh = *(*int32)(unsafe.Add(a, uint32(b)+184))
	a4 = rh
	ce = base.B2i32(df == 0)
	goto ae
ec:
	de = *(*int32)(unsafe.Add(a, uint32(W)+4))
	q8 = m.G27
	if de == q8 {
		goto w
	}
	q9 = m.G26
	if de != q9 {
		goto ep
	}
	if W != bl {
		goto w
	}
	goto bm
ep:
	ra = m.G10
	if de != ra {
		goto w
	}
	if W == bl {
		goto bm
	}
	rb = m.Env.PyUnicode_Equal(m, W, bl)
	a = m.M
	a4 = W
	ce = base.B2i32(rb != 0)
	goto ae
en:
	rg = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	df = rg
	goto eo
bi:
	l = l0
	n = l1
	h = g4
	i = b
	j = 0
	o = 120
	goto c
ed:
	gG = 0
	gH = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[138])))
	rl = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[139])))
	rm = m.Env.PyDict_SetItem(m, aO, rk, rl)
	a = m.M
	if !(gG <= rm) {
		gb = l0
		gc = l1
		gd = 0
		ge = b
		gf = gG
		gg = dg
		gh = L
		goto H
	}
	rn = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ro = m.G28
	if rn == ro {
		goto eq
	}
	cf = 0
	a5 = L
	gM = b + 148
	gN = -2147483648
er:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aO
	gO = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rp
	bm = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bm
	if bm == 0 {
		gZ = cf
		g0 = a5
		goto es
	}
	gP = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < gP {
		gQ = bm
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = gP + 1
	rq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gQ = rq
et:
	rr = m.Env.PyObject_Vectorcall(m, a5, gM, gN, gQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = rr
	Fn6657(m, cf)
	a = m.M
	gR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < gR {
		goto bp
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gS
	if gS != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	dj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gT = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < gT {
		goto bq
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = gU
	if gU != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	gV = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gV {
		goto br
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gW
	if gW != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
br:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if gX != 0 {
		goto eu
	}
	gY = 0
	gZ = gY
	g0 = gY
es:
	g1 = 0
	ao = l0
	ap = l1
	aq = g1
	U = b
	ar = gZ
	as = g1
	at = dg
	au = g0
	goto m
eq:
	dh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	di = *(*int32)(unsafe.Add(a, uint32(L)+12))
	gI = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < gI {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(di))) = gI + 1
ev:
	gJ = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < gJ {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = gJ + 1
ew:
	gK = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < gK {
		goto bs
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = gL
	if gL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bs:
	cf = di
	a5 = dh
	gM = b + 144
	gN = 1
	goto er
eu:
	dk = 0
	Fn6713(m, gX, dk, dk)
	a = m.M
	dl = *(*int32)(unsafe.Add(a, uint32(b)+184))
	g2 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < g2 {
		goto bt
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = g3
	if g3 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	g4 = dk
	goto bi
d4:
	g6 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < g6 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = g6 + 1
ex:
	do = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < g7 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = g7 + 1
ey:
	ru = m.Env.PyException_GetTraceback(m, aP)
	a = m.M
	aw = aP
	ax = do
	ay = ru
	goto d5
d6:
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha == 0 {
		goto bu
	}
	rx = m.G15
	ry = *(*int32)(unsafe.Add(a, uint32(rx)))
	rz = m.Env.PyErr_GivenExceptionMatches(m, ha, ry)
	a = m.M
	if rz != 0 {
		goto ez
	}
	hb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hb
	r = aw
	s = hb
	t = ax
	u = ay
	goto f
bu:
	dq = Fn6680(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dq
	if dq != 0 {
		aQ = dq
		goto d8
	}
	r = aw
	s = 0
	t = ax
	u = ay
	goto f
ez:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bu
d9:
	rD = m.Env.PyObject_GetAttr(m, aQ, hc)
	a = m.M
	z = rD
	goto ea
eb:
	he = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < he {
		goto bv
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = hf
	if hf != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	hg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hg {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = hg + 1
eA:
	rE = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[132])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	rF = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(rF)+72))
	if hi == 0 {
		goto eB
	}
	rG = m.T0[hi].(func(*base.Module, int32, int32) int32)(m, dr, hh)
	a = m.M
	cg = rG
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cg
	if cg == 0 {
		r = aw
		s = z
		t = ax
		u = ay
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cg
	rI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = rI
	rJ = m.G1
	rK = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = z
	rL = m.Env.PyObject_VectorcallMethod(m, rK, b+144, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = rL
	hj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hj {
		goto bw
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hk
	if hk != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
bw:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+176))
	hl = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < hl {
		goto bx
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = hm
	if hm != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	hn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hn {
		goto by
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ho
	if ho != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
by:
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if hq == hp {
		goto ba
	}
	hr = Fn6801(m, l0, hq, b+188)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hs = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hs {
		goto bz
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = ht
	if ht != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if hr == 1 {
		goto eD
	}
	if hr != 0 {
		goto ba
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hu
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	N = hu
	A = aw
	B = ax
	C = ay
	goto Z
eB:
	rH = m.Env.PyObject_GetAttr(m, dr, hh)
	a = m.M
	cg = rH
	goto eC
eD:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ax
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ch == 0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	hv = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < hv {
		goto af
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = hw
	if hw != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	cb = b
	goto t
dY:
	D = m.Env.PyObject_GetIter(m, N)
	a = m.M
	if D != 0 {
		goto eE
	}
	r = A
	s = 0
	t = B
	u = C
	goto f
eF:
	bp = *(*int32)(unsafe.Add(a, uint32(N)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bp
	hG = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hG {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hG + 1
eG:
	dw = *(*int32)(unsafe.Add(a, uint32(N)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dw
	hH = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hH {
		dx = bp
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hH + 1
	dx = bp
	goto bc
bb:
	if bo < 3 {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 2
	rP = m.G1
	rQ = m.G38
	rR = *(*int32)(unsafe.Add(a, uint32(rQ)))
	rS = m.Env.PyErr_Format(m, rR, rP+88972, b+96)
	a = m.M
	r = A
	s = 0
	t = B
	u = C
	goto f
dX:
	hD = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if hD == 2 {
		goto eF
	}
	bo = hD
	goto bb
eH:
	dv = 0
	if bo < dv {
		r = A
		s = dv
		t = B
		u = C
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bo
	hE = m.G1
	if bo == 1 {
		goto eI
	}
	hF = 18628
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hE + hF
	rT = m.G38
	rU = *(*int32)(unsafe.Add(a, uint32(rT)))
	rV = m.Env.PyErr_Format(m, rU, hE+37992, b+112)
	a = m.M
	r = A
	s = dv
	t = B
	u = C
	goto f
eI:
	hF = 89434
	goto eJ
eE:
	dz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	hK = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < hK {
		goto bA
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = hL
	if hL != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
bA:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dA
	rW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(rW)+112))
	a6 = m.T0[dB].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a6
	if a6 == dA {
		hN = dA
		goto eK
	}
	hM = m.T0[dB].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = hM
	if hM != 0 {
		goto eL
	}
	hN = 1
eK:
	hO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hO {
		goto bB
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hP
	if hP != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bB:
	hQ = 0
	rX = Fn6785(m)
	a = m.M
	if rX != 0 {
		r = A
		s = hQ
		t = B
		u = C
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hN
	hR = m.G1
	if a6 != 0 {
		goto eM
	}
	hS = 18628
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = hR + hS
	rY = m.G38
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)))
	r0 = m.Env.PyErr_Format(m, rZ, hR+37992, b+128)
	a = m.M
	r = A
	s = hQ
	t = B
	u = C
	goto f
eL:
	r1 = m.T0[dB].(func(*base.Module, int32) int32)(m, D)
	a = m.M
	r2 = Fn6787(m, r1)
	a = m.M
	if r2 < 0 {
		r = A
		s = D
		t = B
		u = C
		goto f
	}
	hT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hT {
		cj = a6
		goto aa
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hU
	if hU != 0 {
		cj = a6
		goto aa
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	cj = a6
	goto aa
eM:
	hS = 89434
	goto eN
d1:
	h1 = 0
	h2 = m.Env.PyObject_IsTrue(m, bq)
	a = m.M
	if h1 <= h2 {
		h3 = h2
		goto a8
	}
	d = h1
	e = 136
	goto a
a9:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+32))
	sA = m.G11
	if bt == sA {
		goto bC
	}
	sB = m.G12
	if bt == sB {
		goto bC
	}
	sC = m.G5
	if bt != sC {
		goto eO
	}
bC:
	sD = m.G11
	iF = base.B2i32(bt == sD)
eP:
	if iF == 0 {
		goto p
	}
	sE = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(sE)+uint32(_consts[127])))
	bu = Fn6669(m, sF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bu
	if bu == 0 {
		goto aD
	}
	sG = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[142])))
	sH = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	iH = *(*int32)(unsafe.Add(a, uint32(sH)+72))
	if iH == 0 {
		goto eQ
	}
	sI = m.T0[iH].(func(*base.Module, int32, int32) int32)(m, bu, iG)
	a = m.M
	dN = sI
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dN
	if dN != 0 {
		goto eS
	}
	d = 0
	e = 140
	goto a
dR:
	h7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h7 == 0 {
		goto bD
	}
	sa = m.G15
	sb = *(*int32)(unsafe.Add(a, uint32(sa)))
	sc = m.Env.PyErr_GivenExceptionMatches(m, h7, sb)
	a = m.M
	if sc != 0 {
		goto eT
	}
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dE
	l = l0
	n = l1
	h = dE
	i = b
	j = dE
	o = 136
	goto c
bD:
	dF = Fn6680(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dF
	if dF != 0 {
		ck = dF
		goto dT
	}
	aB = 136
	goto i
eT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bD
dU:
	sg = m.Env.PyObject_GetAttr(m, ck, h8)
	a = m.M
	O = sg
	goto dV
dW:
	dG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ia = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < ia {
		goto bE
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = ib
	if ib != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bE:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ic
	sh = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[143])))
	dH = *(*int32)(unsafe.Add(a, uint32(c)+32))
	si = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	ie = *(*int32)(unsafe.Add(a, uint32(si)+72))
	if ie == ic {
		goto eU
	}
	sj = m.T0[ie].(func(*base.Module, int32, int32) int32)(m, dH, id)
	a = m.M
	dI = sj
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dI
	if dI != 0 {
		goto eW
	}
	l = l0
	n = l1
	h = 0
	i = b
	j = O
	o = 136
	goto c
eU:
	sk = m.Env.PyObject_GetAttr(m, dH, id)
	a = m.M
	dI = sk
	goto eV
eW:
	sl = *(*int32)(unsafe.Add(a, uint32(O)+4))
	sm = m.G28
	if sl == sm {
		goto eX
	}
	ik = b + 148
	bs = O
	il = -2147483647
eY:
	sn = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = sn
	so = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = so
	sp = Fn6683(m, bs, ik, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = sp
	cl = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cl == 0 {
		goto ag
	}
	im = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < im {
		goto ag
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = in
	if in != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	dL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	io = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < io {
		goto bF
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = ip
	if ip != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	iq = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < iq {
		goto bG
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = ir
	if ir != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bG:
	is = 136
	Y = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if Y == 0 {
		ak = is
		goto h
	}
	sq = m.G11
	if Y == sq {
		goto bH
	}
	sr = m.G12
	if Y == sr {
		goto bH
	}
	ss = m.G5
	if Y != ss {
		goto eZ
	}
bH:
	st = m.G11
	iv = base.B2i32(Y == st)
e0:
	iw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iw {
		goto bI
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ix
	if ix != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bI:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iy
	if iv == iy {
		goto a9
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	iz = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iz {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = iz + 1
e1:
	su = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sv
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = su
	sw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = sw
	sx = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a7
	iA = 0
	dM = m.Env.PyObject_VectorcallMethod(m, sy, b+144, int32(-2147483644), iA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dM
	iB = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < iB {
		goto bJ
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = iC
	if iC != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bJ:
	if dM != 0 {
		goto e2
	}
	d = iA
	e = 138
	goto a
eX:
	dJ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ig = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < ig {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ig + 1
e3:
	ih = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < ih {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = ih + 1
e4:
	ii = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ii {
		goto bK
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ij
	if ij != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bK:
	ik = b + 144
	bs = dK
	il = 2
	goto eY
eZ:
	it = 0
	iu = m.Env.PyObject_IsTrue(m, Y)
	a = m.M
	if iu < it {
		d = it
		e = is
		goto a
	}
	iv = iu
	goto e0
e2:
	sz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dM
	Fn6657(m, sz)
	a = m.M
	a3 = l0
	bj = b
	goto l
eO:
	iD = 0
	iE = m.Env.PyObject_IsTrue(m, bt)
	a = m.M
	if iD <= iE {
		iF = iE
		goto eP
	}
	d = iD
	e = 140
	goto a
eQ:
	sJ = m.Env.PyObject_GetAttr(m, bu, iG)
	a = m.M
	dN = sJ
	goto eR
eS:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	iI = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < iI {
		goto bL
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = iJ
	if iJ != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bL:
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = iK
	sK = m.G1
	iL = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[143])))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	sL = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(sL)+72))
	if iM == iK {
		goto e5
	}
	sM = m.T0[iM].(func(*base.Module, int32, int32) int32)(m, dP, iL)
	a = m.M
	dQ = sM
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dQ
	if dQ == 0 {
		goto aD
	}
	dR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	sO = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	sP = m.G28
	if sO == sP {
		goto e7
	}
	bw = 0
	cm = b + 148
	cn = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bw
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sQ
	sR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	P = Fn6683(m, sR, cm, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = P
	Fn6657(m, bw)
	a = m.M
	dW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	iR = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < iR {
		goto bM
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = iS
	if iS != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
bM:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(b)+176))
	iT = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < iT {
		goto bN
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = iU
	if iU != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
bN:
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = iV
	co = 140
	if P == iV {
		d = dX
		e = co
		goto a
	}
	sS = m.G11
	if P == sS {
		goto bO
	}
	sT = m.G12
	if P == sT {
		goto bO
	}
	sU = m.G5
	if P != sU {
		goto e8
	}
bO:
	sV = m.G11
	iY = base.B2i32(P == sV)
e9:
	iZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < iZ {
		goto bP
	}
	i0 = iZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = i0
	if i0 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
bP:
	if iY == 0 {
		goto p
	}
	sW = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[129])))
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	sX = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	i2 = *(*int32)(unsafe.Add(a, uint32(sX)+72))
	if i2 == 0 {
		goto fa
	}
	sY = m.T0[i2].(func(*base.Module, int32, int32) int32)(m, dZ, i1)
	a = m.M
	F = sY
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
	if F == 0 {
		d = dX
		e = co
		goto a
	}
	s0 = m.G11
	if F == s0 {
		goto bQ
	}
	s1 = m.G12
	if F == s1 {
		goto bQ
	}
	s2 = m.G5
	if F != s2 {
		goto fc
	}
bQ:
	s3 = m.G11
	i5 = base.B2i32(F == s3)
fd:
	i6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < i6 {
		goto bR
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = i7
	if i7 != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bR:
	d0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d0
	if i5 == d0 {
		goto p
	}
	s4 = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[145])))
	bx = Fn6669(m, s5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bx
	if bx != 0 {
		goto fe
	}
	l = l0
	n = l1
	h = d0
	i = b
	j = 0
	o = 143
	goto c
e5:
	sN = m.Env.PyObject_GetAttr(m, dP, iL)
	a = m.M
	dQ = sN
	goto e6
e7:
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	iN = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < iN {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = iN + 1
ff:
	iO = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < iO {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = iO + 1
fg:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dS
	dU = 2
	dV = b + 144
	iP = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < iP {
		bw = bv
		cm = dV
		cn = dU
		goto ah
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = iQ
	if iQ != 0 {
		bw = bv
		cm = dV
		cn = dU
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	bw = bv
	cm = dV
	cn = dU
	goto ah
e8:
	iW = 0
	iX = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	if iX < iW {
		nQ = iW
		nR = co
		goto aE
	}
	iY = iX
	goto e9
fa:
	sZ = m.Env.PyObject_GetAttr(m, dZ, i1)
	a = m.M
	F = sZ
	goto fb
fc:
	i3 = 0
	i4 = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if i4 < i3 {
		d = i3
		e = co
		goto a
	}
	i5 = i4
	goto fd
fe:
	s6 = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[146])))
	s7 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	i9 = *(*int32)(unsafe.Add(a, uint32(s7)+72))
	if i9 == 0 {
		goto fh
	}
	s8 = m.T0[i9].(func(*base.Module, int32, int32) int32)(m, bx, i8)
	a = m.M
	Z = s8
fi:
	ja = 143
	if Z == 0 {
		ak = ja
		goto h
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	jb = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jb {
		goto bS
	}
	jc = jb + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = jc
	if jc != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = Z
	jd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jd {
		je = Z
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = jd + 1
	ta = *(*int32)(unsafe.Add(a, uint32(b)+176))
	je = ta
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = je
	tb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tb
	jf = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = tc
	td = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[148])))
	jg = 0
	d2 = m.Env.PyObject_VectorcallMethod(m, td, b+144, int32(-2147483645), jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d2
	te = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn6657(m, te)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jh {
		goto bT
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ji
	if ji != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bT:
	if d2 == 0 {
		ak = ja
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d2
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = d3
	tf = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[130])))
	by = Fn6669(m, tg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = by
	if by == d3 {
		nP = d3
		goto aF
	}
	th = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[131])))
	ti = *(*int32)(unsafe.Add(a, uint32(by)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(ti)+72))
	if jk == 0 {
		goto fk
	}
	tj = m.T0[jk].(func(*base.Module, int32, int32) int32)(m, by, jj)
	a = m.M
	d4 = tj
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = d4
	if d4 != 0 {
		goto fm
	}
	aB = 144
	goto i
fh:
	s9 = m.Env.PyObject_GetAttr(m, bx, i8)
	a = m.M
	Z = s9
	goto fi
fk:
	tk = m.Env.PyObject_GetAttr(m, by, jj)
	a = m.M
	d4 = tk
	goto fl
fm:
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	jl = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < jl {
		goto bU
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = jm
	if jm != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	jn = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jn {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = jn + 1
fn:
	tl = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[132])))
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	tm = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	jp = *(*int32)(unsafe.Add(a, uint32(tm)+72))
	if jp == 0 {
		goto fo
	}
	tn = m.T0[jp].(func(*base.Module, int32, int32) int32)(m, d6, jo)
	a = m.M
	cp = tn
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cp
	if cp != 0 {
		goto fq
	}
	al = 0
	am = bz
	an = 144
	goto g
fo:
	to = m.Env.PyObject_GetAttr(m, d6, jo)
	a = m.M
	cp = to
	goto fp
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cp
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bz
	tp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = tp
	tq = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[134])))
	a8 = m.Env.PyObject_VectorcallMethod(m, tr, b+144, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = a8
	Fn6657(m, bz)
	a = m.M
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	jq = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < jq {
		goto bV
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = jr
	if jr != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	js = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < js {
		goto bW
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = jt
	if jt != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
bW:
	ju = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ju
	if a8 == 0 {
		l = l0
		n = l1
		h = ju
		i = b
		j = 0
		o = 144
		goto c
	}
	jv = Fn6801(m, l0, a8, b+188)
	a = m.M
	jw = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < jw {
		goto bX
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = jx
	if jx != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bX:
	jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jy
	if jv == 1 {
		goto fr
	}
	if jv != 0 {
		nP = jy
		goto aF
	}
	jz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jz
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	p = jz
	goto X
fr:
	Fn6701(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	cb = b
	goto t
dG:
	cq = 144
	E = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if E == 0 {
		ak = cq
		goto h
	}
	jO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < jO {
		goto bY
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = jP
	if jP != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bY:
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ee
	tC = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(tC)+112))
	eg = m.T0[ef].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eg
	if eg == ee {
		jR = ee
		goto fs
	}
	jQ = m.T0[ef].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jQ
	if jQ != 0 {
		goto ft
	}
	jR = 1
fs:
	jS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jS {
		goto bZ
	}
	jT = jS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jT
	if jT != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
bZ:
	jU = 0
	tD = Fn6785(m)
	a = m.M
	if tD != 0 {
		d = jU
		e = cq
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jR
	jV = m.G1
	if eg != 0 {
		goto fu
	}
	jW = 18628
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jV + jW
	tE = m.G38
	tF = *(*int32)(unsafe.Add(a, uint32(tE)))
	tG = m.Env.PyErr_Format(m, tF, jV+37992, b+80)
	a = m.M
	d = jU
	e = cq
	goto a
fw:
	ec = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ec
	jK = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < jK {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(ec))) = jK + 1
fx:
	ed = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ed
	jL = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < jL {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = jL + 1
	goto a5
a4:
	if bA < 3 {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	tv = m.G1
	tw = m.G38
	tx = *(*int32)(unsafe.Add(a, uint32(tw)))
	ty = m.Env.PyErr_Format(m, tx, tv+88972, b+48)
	a = m.M
	goto aG
dF:
	jG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jG == 2 {
		goto fw
	}
	bA = jG
	goto a4
fy:
	eb = 0
	jH = 144
	if bA < eb {
		d = eb
		e = jH
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	jI = m.G1
	if bA == 1 {
		goto fz
	}
	jJ = 18628
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jI + jJ
	tz = m.G38
	tA = *(*int32)(unsafe.Add(a, uint32(tz)))
	tB = m.Env.PyErr_Format(m, tA, jI+37992, b+64)
	a = m.M
	d = eb
	e = jH
	goto a
fz:
	jJ = 89434
	goto fA
ft:
	jX = 0
	tH = m.T0[ef].(func(*base.Module, int32) int32)(m, E)
	a = m.M
	tI = Fn6787(m, tH)
	a = m.M
	if tI < jX {
		al = jX
		am = E
		an = cq
		goto g
	}
	jY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jY {
		goto Y
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = jZ
	if jZ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto Y
fu:
	jW = 89434
	goto fv
dL:
	j8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if j8 == 0 {
		goto b0
	}
	tO = m.G15
	tP = *(*int32)(unsafe.Add(a, uint32(tO)))
	tQ = m.Env.PyErr_GivenExceptionMatches(m, j8, tP)
	a = m.M
	if tQ != 0 {
		goto fB
	}
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ek
	l = l0
	n = l1
	h = ek
	i = b
	j = ek
	o = 145
	goto c
b0:
	el = Fn6680(m, ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = el
	if el != 0 {
		cr = el
		goto dN
	}
	aB = 145
	goto i
fB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b0
dO:
	tU = m.Env.PyObject_GetAttr(m, cr, j9)
	a = m.M
	Q = tU
	goto dP
dQ:
	em = *(*int32)(unsafe.Add(a, uint32(b)+184))
	kb = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < kb {
		goto b1
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = kc
	if kc != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
b1:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kd
	tV = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[143])))
	en = *(*int32)(unsafe.Add(a, uint32(c)+32))
	tW = *(*int32)(unsafe.Add(a, uint32(en)+4))
	kf = *(*int32)(unsafe.Add(a, uint32(tW)+72))
	if kf == kd {
		goto fC
	}
	tX = m.T0[kf].(func(*base.Module, int32, int32) int32)(m, en, ke)
	a = m.M
	eo = tX
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eo
	if eo != 0 {
		goto fE
	}
	l = l0
	n = l1
	h = 0
	i = b
	j = Q
	o = 145
	goto c
fC:
	tY = m.Env.PyObject_GetAttr(m, en, ke)
	a = m.M
	eo = tY
	goto fD
fE:
	tZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t0 = m.G28
	if tZ == t0 {
		goto fF
	}
	kk = b + 148
	bC = Q
	kl = -2147483647
fG:
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = t1
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t2
	t3 = Fn6683(m, bC, kk, kl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t3
	cs = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cs == 0 {
		goto ai
	}
	km = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < km {
		goto ai
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = kn
	if kn != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	er = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ko = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ko {
		goto b2
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = kp
	if kp != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	kq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < kq {
		goto b3
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = kr
	if kr != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
b3:
	ks = 145
	aa = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aa == 0 {
		ak = ks
		goto h
	}
	t4 = m.G11
	if aa == t4 {
		goto b4
	}
	t5 = m.G12
	if aa == t5 {
		goto b4
	}
	t6 = m.G5
	if aa != t6 {
		goto fH
	}
b4:
	t7 = m.G11
	kv = base.B2i32(aa == t7)
fI:
	kw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < kw {
		goto b5
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = kx
	if kx != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
b5:
	ky = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ky
	if kv == ky {
		goto p
	}
	es = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kz = *(*int32)(unsafe.Add(a, uint32(es)+4))
	t8 = m.G9
	t9 = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[146])))
	if kz == t8 {
		goto fJ
	}
	ua = m.G22
	if kz != ua {
		goto fK
	}
fJ:
	ub = Fn6799(m, es, kA)
	a = m.M
	ab = ub
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ab
	kB = 146
	if ab == 0 {
		aB = kB
		goto i
	}
	kC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kC {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = kC + 1
fM:
	kD = m.G1
	ud = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ud
	ue = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ab
	R = m.Env.PyObject_VectorcallMethod(m, ue, b+144, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = R
	kE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < kE {
		goto b6
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = kF
	if kF != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b6:
	et = *(*int32)(unsafe.Add(a, uint32(b)+184))
	kG = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < kG {
		goto b7
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = kH
	if kH != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
b7:
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kI
	if R != 0 {
		goto fN
	}
	l = l0
	n = l1
	h = kI
	i = b
	j = 0
	o = kB
	goto c
fF:
	ep = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < kg {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = kg + 1
fO:
	kh = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < kh {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = kh + 1
fP:
	ki = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ki {
		goto b8
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = kj
	if kj != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b8:
	kk = b + 144
	bC = eq
	kl = 2
	goto fG
fH:
	kt = 0
	ku = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if ku < kt {
		d = kt
		e = ks
		goto a
	}
	kv = ku
	goto fI
fK:
	uc = m.Env.PyObject_GetItem(m, es, kA)
	a = m.M
	ab = uc
	goto fL
fN:
	uf = m.G11
	if R == uf {
		goto b9
	}
	ug = m.G12
	if R == ug {
		goto b9
	}
	uh = m.G5
	if R != uh {
		goto fQ
	}
b9:
	ui = m.G11
	m8 = base.B2i32(R == ui)
	goto aH
fQ:
	kJ = 0
	kK = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	if kJ <= kK {
		m8 = kK
		goto aH
	}
	d = kJ
	e = 146
	goto a
du:
	um = m.Env.PyObject_GetAttr(m, eu, kL)
	a = m.M
	G = um
	goto dv
dw:
	kO = 0
	kP = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	if kP < kO {
		d = kO
		e = kN
		goto a
	}
	kQ = kP
	goto dx
dy:
	kW = m.Env.PyErr_Occurred(m)
	a = m.M
	if kW == 0 {
		goto fR
	}
	ut = m.G15
	uu = *(*int32)(unsafe.Add(a, uint32(ut)))
	uv = m.Env.PyErr_GivenExceptionMatches(m, kW, uu)
	a = m.M
	if uv == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
fR:
	kX = Fn6680(m, ev)
	a = m.M
	if kX == 0 {
		goto u
	}
	ac = kX
	goto aZ
dz:
	uz = m.Env.PyObject_GetAttr(m, ac, kY)
	a = m.M
	ew = uz
	goto dA
dC:
	uD = m.Env.PyObject_GetAttr(m, ey, k3)
	a = m.M
	a9 = uD
	goto dD
dE:
	Fn6701(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	cb = b
	goto t
ca:
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
	bH = lN
	bI = lO
	goto v
dl:
	lK = lv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = lK
	lL = b + 180
	if lK != 0 {
		bH = bF
		bI = lL
		goto v
	}
	lM = q
	lN = bF
	lO = lL
	goto ca
dj:
	lw = m.Env.PyObject_GetIter(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = lw
	if lw != 0 {
		goto fS
	}
	aB = 155
	goto i
aS:
	*(*int32)(unsafe.Add(a, uint32(eG))) = lu + 1
	bF = eG
	goto aT
fT:
	eE = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eE
	ls = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < ls {
		goto fU
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = ls + 1
fU:
	eF = *(*int32)(unsafe.Add(a, uint32(q)+20))
	lt = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741824 <= lt {
		bF = eF
		goto aT
	}
	eG = eF
	lu = lt
	goto aS
aR:
	if bE < 3 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	uK = m.G1
	uL = m.G38
	uM = *(*int32)(unsafe.Add(a, uint32(uL)))
	uN = m.Env.PyErr_Format(m, uM, uK+88972, b)
	a = m.M
	goto u
di:
	lo = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if lo == 2 {
		goto fT
	}
	bE = lo
	goto aR
fV:
	eD = 0
	lp = 155
	if bE < eD {
		d = eD
		e = lp
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	lq = m.G1
	if bE == 1 {
		goto fW
	}
	lr = 18628
fX:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lq + lr
	uO = m.G38
	uP = *(*int32)(unsafe.Add(a, uint32(uO)))
	uQ = m.Env.PyErr_Format(m, uP, lq+37992, b+16)
	a = m.M
	d = eD
	e = lp
	goto a
fW:
	lr = 89434
	goto fX
fS:
	lx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < lx {
		goto cb
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ly
	if ly != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cb:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eH
	lz = *(*int32)(unsafe.Add(a, uint32(b)+184))
	uR = *(*int32)(unsafe.Add(a, uint32(lz)+4))
	eI = *(*int32)(unsafe.Add(a, uint32(uR)+112))
	eJ = m.T0[eI].(func(*base.Module, int32) int32)(m, lz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eJ
	if eJ == eH {
		lA = eH
		goto fY
	}
	uS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	bG = m.T0[eI].(func(*base.Module, int32) int32)(m, uS)
	a = m.M
	if bG != 0 {
		goto fZ
	}
	lA = 1
fY:
	eK = *(*int32)(unsafe.Add(a, uint32(b)+184))
	lB = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < lB {
		goto cc
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = lC
	if lC != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
cc:
	eL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eL
	lD = 155
	uT = Fn6785(m)
	a = m.M
	if uT != 0 {
		d = eL
		e = lD
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lA
	lE = m.G1
	if eJ != 0 {
		goto f0
	}
	lF = 18628
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = lE + lF
	uU = m.G38
	uV = *(*int32)(unsafe.Add(a, uint32(uU)))
	uW = m.Env.PyErr_Format(m, uV, lE+37992, b+32)
	a = m.M
	d = eL
	e = lD
	goto a
fZ:
	lG = 0
	uX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	uY = m.T0[eI].(func(*base.Module, int32) int32)(m, uX)
	a = m.M
	uZ = Fn6787(m, uY)
	a = m.M
	if lG <= uZ {
		goto f2
	}
	al = lG
	am = bG
	an = 155
	goto g
f0:
	lF = 89434
	goto f1
f2:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	lH = *(*int32)(unsafe.Add(a, uint32(eM)))
	if !(lH <= 1073741823) {
		bH = bG
		bI = b + 184
		goto v
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = lI
	lJ = b + 184
	if lI == 0 {
		lM = eM
		lN = bG
		lO = lJ
		goto ca
	}
	bH = bG
	bI = lJ
	goto v
dm:
	lT = 0
	lU = m.Env.PyObject_IsTrue(m, bJ)
	a = m.M
	if lU < lT {
		m7 = lT
		goto aJ
	}
	lV = lU
	goto dn
do:
	lY = m.Env.PyErr_Occurred(m)
	a = m.M
	if lY == 0 {
		goto cd
	}
	u7 = m.G15
	u8 = *(*int32)(unsafe.Add(a, uint32(u7)))
	u9 = m.Env.PyErr_GivenExceptionMatches(m, lY, u8)
	a = m.M
	if u9 != 0 {
		goto f3
	}
	lZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = lZ
	d = lZ
	e = 156
	goto a
cd:
	eQ = Fn6680(m, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eQ
	if eQ == 0 {
		goto aK
	}
	cv = eQ
	goto dq
f3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cd
dr:
	vd = m.Env.PyObject_GetAttr(m, cv, l3)
	a = m.M
	eR = vd
	goto ds
dt:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	l5 = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < l5 {
		goto ce
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = l6
	if l6 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ce:
	l7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = l7
	ve = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[143])))
	eT = *(*int32)(unsafe.Add(a, uint32(c)+32))
	vf = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(vf)+72))
	if l9 == l7 {
		goto f4
	}
	vg = m.T0[l9].(func(*base.Module, int32, int32) int32)(m, eT, l8)
	a = m.M
	eU = vg
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eU
	if eU == 0 {
		goto aK
	}
	eV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	vi = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	vj = m.G28
	if vi == vj {
		goto f6
	}
	az = 0
	cw = b + 148
	cx = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = az
	vk = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = vk
	vl = *(*int32)(unsafe.Add(a, uint32(b)+184))
	S = Fn6683(m, vl, cw, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = S
	if az == 0 {
		goto ak
	}
	me = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < me {
		goto ak
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = mf
	if mf != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ak:
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	mg = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < mg {
		goto cf
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = mh
	if mh != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
cf:
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mi
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mj = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < mj {
		goto cg
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = mk
	if mk != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if S != 0 {
		goto f7
	}
	l = l0
	n = l1
	h = mi
	i = b
	j = 0
	o = 156
	goto c
f4:
	vh = m.Env.PyObject_GetAttr(m, eT, l8)
	a = m.M
	eU = vh
	goto f5
f6:
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(eV)+12))
	ma = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < ma {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = ma + 1
f8:
	mb = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < mb {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = mb + 1
f9:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eW
	eY = 2
	eZ = b + 144
	mc = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < mc {
		az = bL
		cw = eZ
		cx = eY
		goto aj
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = md
	if md != 0 {
		az = bL
		cw = eZ
		cx = eY
		goto aj
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	az = bL
	cw = eZ
	cx = eY
	goto aj
f7:
	vm = m.G11
	if S == vm {
		goto ch
	}
	vn = m.G12
	if S == vn {
		goto ch
	}
	vo = m.G5
	if S != vo {
		goto ga
	}
ch:
	vp = m.G11
	mn = base.B2i32(S == vp)
gb:
	mo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < mo {
		goto ci
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = mp
	if mp != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
ci:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = mq
	if mn == mq {
		goto T
	}
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mr
	ms = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[119])))
	e2 = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[151])))
	vr = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	bM = m.Env.X_PyDict_GetItem_KnownHash(m, vq, e2, vr)
	a = m.M
	if bM == mr {
		goto gc
	}
	mt = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < mt {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = mt + 1
gd:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bM
	cz = bM
	goto aL
ga:
	ml = 0
	mm = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	if mm < ml {
		m7 = ml
		goto aJ
	}
	mn = mm
	goto gb
gc:
	mu = m.Env.PyErr_Occurred(m)
	a = m.M
	if mu == 0 {
		goto cj
	}
	vs = m.G15
	vt = *(*int32)(unsafe.Add(a, uint32(vs)))
	vu = m.Env.PyErr_GivenExceptionMatches(m, mu, vt)
	a = m.M
	if vu != 0 {
		goto ge
	}
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = mv
	d = mv
	e = 157
	goto a
cj:
	e3 = Fn6680(m, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e3
	if e3 != 0 {
		cz = e3
		goto aL
	}
	goto Q
ge:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cj
ck:
	d = mT
	e = 158
	goto a
cl:
	mT = 0
	goto ck
dc:
	mz = m.Env.PyErr_Occurred(m)
	a = m.M
	if mz == 0 {
		goto gf
	}
	vx = m.G15
	vy = *(*int32)(unsafe.Add(a, uint32(vx)))
	vz = m.Env.PyErr_GivenExceptionMatches(m, mz, vy)
	a = m.M
	if vz == 0 {
		goto cl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gf:
	mA = Fn6680(m, e4)
	a = m.M
	if mA == 0 {
		goto cl
	}
	ad = mA
	goto aO
dd:
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	mB = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < mB {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = mB + 1
gg:
	mC = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < mC {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = mC + 1
gh:
	mD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mD {
		goto cm
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = mE
	if mE != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cm:
	mF = b + 144
	bb = e6
	mG = 1
	goto de
dh:
	e8 = 0
	Fn6713(m, bP, e8, e8)
	a = m.M
	mR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < mR {
		goto cn
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = mS
	if mS != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	mT = e8
	goto ck
da:
	e9 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	mU = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < mU {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = mU + 1
gi:
	mV = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < mV {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = mV + 1
gj:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fa
	fc = 2
	fd = b + 144
	mW = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < mW {
		cA = fd
		cB = fc
		goto R
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = mX
	if mX != 0 {
		cA = fd
		cB = fc
		goto R
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
	cA = fd
	cB = fc
	goto R
al:
	al = 0
	am = fz
	an = 149
	goto g
c6:
	cI = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cI
	nN = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < nN {
		nO = cI
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = nN + 1
	wi = *(*int32)(unsafe.Add(a, uint32(b)+184))
	nO = wi
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = nO
	wj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	wk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = wk
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wj
	wl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = wl
	fx = 0
	wm = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(wm)+uint32(_consts[144])))
	fy = m.Env.PyObject_VectorcallMethod(m, wn, b+144, int32(-2147483644), fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fy
	wo = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn6657(m, wo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fx
	if fy != 0 {
		goto gl
	}
	l = l0
	n = l1
	h = fx
	i = b
	j = 0
	o = 151
	goto c
c7:
	fh = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	nc = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < nc {
		goto gm
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = nc + 1
gm:
	nd = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < nd {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = nd + 1
gn:
	ne = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ne {
		goto co
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = nf
	if nf != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
co:
	bc = fi
	ng = b + 144
	nh = 1
	goto c8
c9:
	ni = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ni {
		nj = bQ
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ni + 1
	vU = *(*int32)(unsafe.Add(a, uint32(b)+176))
	nj = vU
gp:
	H = m.Env.PyObject_Vectorcall(m, bc, ng, nh, nj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = H
	vV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn6657(m, vV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	nk = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < nk {
		goto cp
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = nl
	if nl != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	nm = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nm {
		goto cq
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nn
	if nn != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
cq:
	if H == 0 {
		al = cD
		am = 0
		an = fg
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	no = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < no {
		cE = H
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = no + 1
	vW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cE = vW
gq:
	vX = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[146])))
	vY = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(vY)+72))
	if nq == 0 {
		goto gr
	}
	vZ = m.T0[nq].(func(*base.Module, int32, int32) int32)(m, cE, np)
	a = m.M
	cF = vZ
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cF
	if cF == 0 {
		fz = H
		goto al
	}
	v1 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[149])))
	nr = m.Env.PyNumber_Add(m, cF, v2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nr
	if nr != 0 {
		goto gt
	}
	l = l0
	n = l1
	h = 0
	i = b
	j = H
	o = 149
	goto c
gr:
	v0 = m.Env.PyObject_GetAttr(m, cE, np)
	a = m.M
	cF = v0
	goto gs
gt:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+176))
	ns = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < ns {
		goto cr
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = nt
	if nt != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H
	v3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = v3
	v4 = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bR
	if bR == 0 {
		fz = H
		goto al
	}
	nu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nu {
		nv = bR
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = nu + 1
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	nv = v5
gu:
	v6 = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[153])))
	fl = m.Env.PyObject_VectorcallMethod(m, v7, b+144, int32(-2147483647), nv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fl
	Fn6657(m, H)
	a = m.M
	fm = *(*int32)(unsafe.Add(a, uint32(b)+184))
	nw = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < nw {
		goto cs
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = nx
	if nx != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
cs:
	ny = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ny
	fn = *(*int32)(unsafe.Add(a, uint32(b)+176))
	nz = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < nz {
		goto ct
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = nA
	if nA != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
ct:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = nB
	if fl == nB {
		fz = ny
		goto al
	}
	fo = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fl
	nC = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < nC {
		goto cu
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = nD
	if nD != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
cu:
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fp
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fp
	v8 = m.G1
	v9 = *(*int32)(unsafe.Add(a, uint32(v8)+uint32(_consts[154])))
	bS = Fn6669(m, v9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bS
	if bS == 0 {
		l = l0
		n = l1
		h = fp
		i = b
		j = 0
		o = 150
		goto c
	}
	wa = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	wb = m.G28
	if wa == wb {
		goto gv
	}
	cG = b + 148
	cH = -2147483648
am:
	wc = *(*int32)(unsafe.Add(a, uint32(b)+176))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = wc
	wd = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wd
	we = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[155])))
	if aS == 0 {
		goto gw
	}
	nI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < nI {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = nI + 1
gx:
	wf = *(*int32)(unsafe.Add(a, uint32(b)+184))
	fv = m.Env.PyObject_Vectorcall(m, wf, cG, cH, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fv
	wg = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn6657(m, wg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	nJ = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < nJ {
		goto cv
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = nK
	if nK != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
cv:
	fw = *(*int32)(unsafe.Add(a, uint32(b)+184))
	nL = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < nL {
		goto cw
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = nM
	if nM != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	if fv != 0 {
		goto gy
	}
gw:
	d = 0
	e = 150
	goto a
gv:
	fq = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	nE = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < nE {
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = nE + 1
gz:
	nF = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < nF {
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = nF + 1
gA:
	fs = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fr
	ft = 1
	fu = b + 144
	nG = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < nG {
		cG = fu
		cH = ft
		goto am
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = nH
	if nH != 0 {
		cG = fu
		cH = ft
		goto am
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
	cG = fu
	cH = ft
	goto am
gy:
	wh = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fv
	Fn6657(m, wh)
	a = m.M
	a3 = l0
	bj = b
	goto l
gl:
	wp = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fy
	Fn6657(m, wp)
	a = m.M
	a3 = l0
	bj = b
	goto l
d:
	aM = v
	a0 = w
	a1 = 0
	a2 = x
	goto M
cx:
	v = l1
	w = aE
	x = 125
	goto d
L:
	wI = m.G54
	ot = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ot == 0 {
		v = l1
		w = aE
		x = cM
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ot)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(wI)))
	if aW == aG {
		goto an
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(wJ)+84))
	if ou&67108864 == 0 {
		goto gB
	}
	wK = Fn6809(m, aW, aG)
	a = m.M
	fL = wK
cy:
	if fL == 0 {
		goto ao
	}
an:
	oz = m.G1
	Fn6677(m, oz+46253, 123, oz+1615)
	a = m.M
	Fn6804(m, l1, b+180, b+176, b+184)
	a = m.M
	fM = *(*int32)(unsafe.Add(a, uint32(b)+176))
	oA = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < oA {
		bW = fM
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(fM))) = oA + 1
	wS = *(*int32)(unsafe.Add(a, uint32(b)+176))
	bW = wS
gC:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bW
	wT = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[156])))
	wU = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(wU)+72))
	if oC == 0 {
		goto gD
	}
	wV = m.T0[oC].(func(*base.Module, int32, int32) int32)(m, bW, oB)
	a = m.M
	g = wV
gE:
	aX = 128
	if g == 0 {
		pR = aX
		goto cz
	}
	oD = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[119])))
	fN = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[156])))
	wY = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	bX = m.Env.X_PyDict_GetItem_KnownHash(m, wX, fN, wY)
	a = m.M
	if bX == 0 {
		goto gF
	}
	oE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < oE {
		af = bX
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = oE + 1
	af = bX
cA:
	w2 = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[157])))
	w3 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	oI = *(*int32)(unsafe.Add(a, uint32(w3)+72))
	if oI == 0 {
		goto gG
	}
	w4 = m.T0[oI].(func(*base.Module, int32, int32) int32)(m, af, oH)
	a = m.M
	f = w4
gH:
	if f != 0 {
		goto gI
	}
	I = af
	aL = aX
	J = g
	K = 0
j:
	bh = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cV
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cV
	if I == cV {
		goto ap
	}
	pT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < pT {
		goto ap
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = pU
	if pU != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ap:
	if K == 0 {
		goto aq
	}
	pV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < pV {
		goto aq
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = pW
	if pW != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	if J == 0 {
		goto ar
	}
	pX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < pX {
		goto ar
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = pY
	if pY != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ar:
	pZ = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(pZ)))
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(pZ))) = f7
	if aj == f7 {
		goto gJ
	}
	x4 = m.G5
	if aj != x4 {
		goto gK
	}
gJ:
	if aj == 0 {
		goto as
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < p0 {
		goto as
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = p1
	if p1 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
as:
	p4 = 0
	b9 = p4
	ca = p4
	p5 = f7
gL:
	Fn6804(m, bh, b+172, b+168, b+164)
	a = m.M
	ga = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p6 = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < p6 {
		goto cB
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = p7
	if p7 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
cB:
	p8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p8
	p9 = *(*int32)(unsafe.Add(a, uint32(bh)+92))
	cW = *(*int32)(unsafe.Add(a, uint32(p9)))
	*(*int32)(unsafe.Add(a, uint32(p9))) = p5
	if cW == p8 {
		goto at
	}
	qa = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < qa {
		goto at
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = qb
	if qb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
at:
	if ca == 0 {
		goto au
	}
	qc = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < qc {
		goto au
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = qd
	if qd != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
au:
	if b9 == 0 {
		goto av
	}
	qe = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < qe {
		goto av
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = qf
	if qf != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
av:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+164))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cY == 0 {
		goto cC
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(cY)+20))
	if x5 == bi {
		goto cC
	}
	x6 = m.Env.PyException_SetTraceback(m, cY, bi)
	a = m.M
cC:
	cZ = *(*int32)(unsafe.Add(a, uint32(bh)+88))
	*(*int32)(unsafe.Add(a, uint32(bh)+88)) = cY
	if cZ == 0 {
		goto aw
	}
	qg = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qg {
		goto aw
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qh
	if qh != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
aw:
	if cX == 0 {
		goto ax
	}
	qi = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < qi {
		goto ax
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = qj
	if qj != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ax:
	if bi == 0 {
		goto ay
	}
	qk = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < qk {
		goto ay
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = ql
	if ql != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ay:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c0
	v = bh
	w = c0
	x = aL
	goto d
c0:
	wt = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	wu = *(*int32)(unsafe.Add(a, uint32(wt)+84))
	if -1 < wu {
		goto y
	}
	if -1 < n4 {
		goto y
	}
	wv = *(*int32)(unsafe.Add(a, uint32(aT)+84))
	if wv&1073741824 == 0 {
		goto y
	}
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if ww&64 == 0 {
		goto y
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aT)+172))
	if fA == 0 {
		goto gM
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	if n5 < 1 {
		goto L
	}
	fB = fA + 16
	n6 = n5
gN:
	wx = *(*int32)(unsafe.Add(a, uint32(fB)))
	if wx == aF {
		goto K
	}
	n7 = n6 + -1
	if n7 == 0 {
		goto L
	}
	fB = fB + 4
	n6 = n7
	goto gN
y:
	wz = m.Env.PyErr_GivenExceptionMatches(m, aT, aF)
	a = m.M
	fD = wz
	goto aB
gM:
	fC = aT
gO:
	if fC == 0 {
		goto gP
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(fC)+128))
	if n8 != aF {
		fC = n8
		goto gO
	}
	goto K
gP:
	wy = m.G18
	fD = base.B2i32(aF == wy)
	goto aB
c1:
	oa = m.Env.PyErr_Occurred(m)
	a = m.M
	if oa == 0 {
		goto gQ
	}
	wC = m.G15
	wD = *(*int32)(unsafe.Add(a, uint32(wC)))
	wE = m.Env.PyErr_GivenExceptionMatches(m, oa, wD)
	a = m.M
	if wE == 0 {
		goto cx
	}
	m.Env.PyErr_Clear(m)
	a = m.M
gQ:
	ob = Fn6680(m, fE)
	a = m.M
	if ob == 0 {
		goto cx
	}
	ae = ob
	goto aC
c2:
	fF = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	oc = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < oc {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = oc + 1
gR:
	od = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < od {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = od + 1
gS:
	oe = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < oe {
		goto cD
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = of
	if of != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cD:
	aU = fG
	bd = fF
	og = b + 144
	oh = 1
	goto c3
c4:
	oj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < oj {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = oj + 1
gT:
	bV = m.Env.PyObject_Vectorcall(m, bd, og, oh, aV)
	a = m.M
	if aU == 0 {
		goto az
	}
	ok = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ok {
		goto az
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ol
	if ol != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
az:
	om = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < om {
		goto cE
	}
	on = om + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = on
	if on != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cE:
	oo = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < oo {
		goto cF
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = op
	if op != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cF:
	cO = 0
	if bV == 0 {
		aM = l1
		a0 = cO
		a1 = 0
		a2 = 125
		goto M
	}
	oq = 0
	Fn6713(m, bV, oq, oq)
	a = m.M
	fH = 125
	or = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < or {
		v = l1
		w = cO
		x = fH
		goto d
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = os
	if os != 0 {
		v = l1
		w = cO
		x = fH
		goto d
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	v = l1
	w = cO
	x = fH
	goto d
r:
	pS = 0
	I = pS
	aL = b6
	J = pS
	K = b7
	goto j
cz:
	b6 = pR
	b7 = 0
	goto r
cG:
	pQ = 0
	I = pQ
	aL = aX
	J = g
	K = pQ
	goto j
b:
	pv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < pv {
		goto cH
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = pw
	if pw != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
cH:
	px = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < px {
		goto cI
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = py
	if py != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
cI:
	if k == 0 {
		goto gU
	}
	b3 = 129
	xY = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(xY)+uint32(_consts[120])))
	aK = Fn6669(m, xZ)
	a = m.M
	if aK == 0 {
		pR = b3
		goto cz
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	x1 = m.G28
	if x0 == x1 {
		goto gV
	}
	bg = aK
	cU = 0
	pD = b + 148
	pE = -2147483648
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cU
	pF = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x2
	aZ = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[122])))
	if aZ == 0 {
		pM = bg
		pN = cU
		goto gX
	}
	pG = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pG {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pG + 1
gY:
	b4 = m.Env.PyObject_Vectorcall(m, bg, pD, pE, aZ)
	a = m.M
	Fn6657(m, cU)
	a = m.M
	pH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pH {
		goto cJ
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pI
	if pI != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
cJ:
	pJ = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < pJ {
		goto cK
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = pK
	if pK != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cK:
	if b4 != 0 {
		goto gZ
	}
	pL = 0
	pM = pL
	pN = pL
gX:
	I = pM
	aL = b3
	J = pN
	K = 0
	goto j
e:
	k = 0
	goto b
g0:
	xW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	xX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = base.B2i32(xW-xX == 0)
	goto b
ao:
	xJ = m.G38
	o8 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if o8 == 0 {
		v = l1
		w = aE
		x = cM
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(o8)+4))
	T = *(*int32)(unsafe.Add(a, uint32(xJ)))
	if aI == T {
		goto g1
	}
	xK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	o9 = *(*int32)(unsafe.Add(a, uint32(xK)+84))
	if o9&67108864 == 0 {
		goto g2
	}
	xL = Fn6809(m, aI, T)
	a = m.M
	f0 = xL
cL:
	if f0 == 0 {
		v = l1
		w = aE
		x = cM
		goto d
	}
g1:
	f1 = m.G1
	Fn6677(m, f1+46253, 123, f1+1615)
	a = m.M
	Fn6804(m, l1, b+184, b+176, b+180)
	a = m.M
	be = 134
	xS = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[120])))
	aJ = Fn6669(m, xS)
	a = m.M
	if aJ == 0 {
		v = l1
		w = aE
		x = be
		goto d
	}
	xT = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	xU = m.G28
	if xT == xU {
		goto g3
	}
	cT = 0
	bf = aJ
	pk = b + 148
	pl = -2147483648
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cT
	pm = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xV
	aY = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[122])))
	if aY == 0 {
		aM = l1
		a0 = cT
		a1 = bf
		a2 = be
		goto M
	}
	pn = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < pn {
		goto g5
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = pn + 1
g5:
	b1 = m.Env.PyObject_Vectorcall(m, bf, pk, pl, aY)
	a = m.M
	Fn6657(m, cT)
	a = m.M
	po = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < po {
		goto cM
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = pp
	if pp != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
cM:
	pq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < pq {
		goto cN
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = pr
	if pr != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cN:
	b2 = 0
	if b1 == b2 {
		v = l1
		w = b2
		x = be
		goto d
	}
	ps = 0
	Fn6713(m, b1, ps, ps)
	a = m.M
	pt = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pt {
		v = l1
		w = b2
		x = be
		goto d
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = pu
	if pu != 0 {
		v = l1
		w = b2
		x = be
		goto d
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	v = l1
	w = b2
	x = be
	goto d
gB:
	wL = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	wM = *(*int32)(unsafe.Add(a, uint32(wL)+84))
	if -1 < wM {
		goto z
	}
	if -1 < ou {
		goto z
	}
	wN = *(*int32)(unsafe.Add(a, uint32(aW)+84))
	if wN&1073741824 == 0 {
		goto z
	}
	wO = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+87)))
	if wO&64 == 0 {
		goto z
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aW)+172))
	if fI == 0 {
		goto g6
	}
	ov = *(*int32)(unsafe.Add(a, uint32(fI)+8))
	if ov < 1 {
		goto ao
	}
	fJ = fI + 16
	ow = ov
g7:
	wP = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if wP == aG {
		goto an
	}
	ox = ow + -1
	if ox == 0 {
		goto ao
	}
	fJ = fJ + 4
	ow = ox
	goto g7
z:
	wR = m.Env.PyErr_GivenExceptionMatches(m, aW, aG)
	a = m.M
	fL = wR
	goto cy
g6:
	fK = aW
g8:
	if fK == 0 {
		goto g9
	}
	oy = *(*int32)(unsafe.Add(a, uint32(fK)+128))
	if oy != aG {
		fK = oy
		goto g8
	}
	goto an
g9:
	wQ = m.G18
	fL = base.B2i32(aG == wQ)
	goto cy
gD:
	wW = m.Env.PyObject_GetAttr(m, bW, oB)
	a = m.M
	g = wW
	goto gE
gF:
	oF = m.Env.PyErr_Occurred(m)
	a = m.M
	if oF == 0 {
		goto ha
	}
	wZ = m.G15
	w0 = *(*int32)(unsafe.Add(a, uint32(wZ)))
	w1 = m.Env.PyErr_GivenExceptionMatches(m, oF, w0)
	a = m.M
	if w1 == 0 {
		goto cG
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ha:
	oG = Fn6680(m, fN)
	a = m.M
	if oG == 0 {
		goto cG
	}
	af = oG
	goto cA
gG:
	w5 = m.Env.PyObject_GetAttr(m, af, oH)
	a = m.M
	f = w5
	goto gH
gI:
	oJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < oJ {
		goto cO
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = oK
	if oK != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cO:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w6 = m.G27
	if bY != w6 {
		goto hb
	}
	oL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w7 = m.G27
	if oL != w7 {
		goto hc
	}
	x9 = *(*float64)(unsafe.Add(a, uint32(g)+8))
	ya = *(*float64)(unsafe.Add(a, uint32(f)+8))
	if base.F64_ne(x9, ya) != 0 {
		goto e
	}
	k = 1
	goto b
k:
	o7 = 0
	if aH < o7 {
		I = o7
		aL = aX
		J = g
		K = f
		goto j
	}
	k = aH
	goto b
aA:
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
	aH = fU
	goto k
n:
	ai = m.Env.PyObject_RichCompare(m, g, f, int32(2))
	a = m.M
	if ai != 0 {
		goto hd
	}
	I = 0
	aL = aX
	J = g
	K = f
	goto j
hb:
	xf = m.G26
	if bY != xf {
		goto he
	}
	if g == f {
		k = 1
		goto b
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	xg = m.G26
	if oQ != xg {
		goto hf
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cQ != fP {
		goto hg
	}
	bZ = int32(uint32(cQ) >> 3)
hh:
	if bZ == 0 {
		k = 1
		goto b
	}
	if bZ == 1 {
		goto g0
	}
	oW = bZ<<2 + 8
	fQ = g + oW
	fR = bZ
	fS = f + oW
hi:
	xh = *(*int32)(unsafe.Add(a, uint32(fQ)))
	xi = *(*int32)(unsafe.Add(a, uint32(fS)))
	oX = xh - xi
	if uint32(fR) < 2 {
		goto hj
	}
	oY = -4
	if oX == 0 {
		fQ = fQ + oY
		fR = fR + -1
		fS = fS + oY
		goto hi
	}
hj:
	k = base.B2i32(oX == 0)
	goto b
hc:
	w8 = m.G26
	if oL != w8 {
		goto n
	}
	cc = *(*float64)(unsafe.Add(a, uint32(g)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(fO) {
		goto hk
	}
	oM = 1
	w9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ne(cc, base.F64_convert_i32_s(w9*(oM-fO&3))) != 0 {
		goto e
	}
	k = oM
	goto b
hk:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(cc)<<1) {
		goto e
	}
	oN = fO & 3
	if base.F64_ge(cc, float64(0)) == 0 {
		goto hl
	}
	if 1 < uint32(oN) {
		goto e
	}
	if base.F64_lt(cc, float64(1.073741824e+09)) != 0 {
		goto e
	}
hm:
	ag = m.Env.PyObject_RichCompare(m, g, f, int32(2))
	a = m.M
	if ag != 0 {
		goto hn
	}
	I = 0
	aL = aX
	J = g
	K = f
	goto j
hl:
	if oN == 0 {
		goto e
	}
	if base.F64_gt(cc, float64(-1.073741824e+09)) != 0 {
		goto e
	}
	goto hm
hn:
	xa = m.G11
	if ag == xa {
		goto cP
	}
	xb = m.G12
	if ag == xb {
		goto cP
	}
	xc = m.G5
	if ag != xc {
		goto ho
	}
cP:
	xd = m.G11
	cP = base.B2i32(ag == xd)
hp:
	oO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < oO {
		aH = cP
		goto k
	}
	oP = oO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = oP
	if oP == 0 {
		fU = cP
		fV = ag
		goto aA
	}
	aH = cP
	goto k
ho:
	xe = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	cP = xe
	goto hp
he:
	xq = m.G10
	if bY != xq {
		goto hq
	}
	if g != f {
		goto hr
	}
	k = 1
	goto b
hf:
	xj = m.G27
	if oQ != xj {
		goto n
	}
	cd = *(*float64)(unsafe.Add(a, uint32(f)+8))
	fT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(fT) {
		goto hs
	}
	oZ = 1
	xk = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_eq(cd, base.F64_convert_i32_s(xk*(oZ-fT&3))) != 0 {
		k = oZ
		goto b
	}
	goto e
hg:
	oR = 3
	oS = cQ & oR
	if oS != fP&oR {
		k = 0
		goto b
	}
	oT = 0
	oU = 3
	oV = int32(uint32(cQ) >> (uint(oU) % 32))
	if base.B2i32(oV-int32(uint32(fP)>>(uint(oU)%32)) != oT)&base.B2i32(oS != 1) != 0 {
		k = oT
		goto b
	}
	bZ = oV
	goto hh
hs:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(cd)<<1) {
		goto e
	}
	o0 = fT & 3
	if base.F64_ge(cd, float64(0)) == 0 {
		goto ht
	}
	if 1 < uint32(o0) {
		goto e
	}
	if base.F64_lt(cd, float64(1.073741824e+09)) != 0 {
		goto e
	}
hu:
	ah = m.Env.PyObject_RichCompare(m, g, f, int32(2))
	a = m.M
	if ah != 0 {
		goto hv
	}
	I = 0
	aL = aX
	J = g
	K = f
	goto j
ht:
	if o0 == 0 {
		goto e
	}
	if base.F64_gt(cd, float64(-1.073741824e+09)) != 0 {
		goto e
	}
	goto hu
hv:
	xl = m.G11
	if ah == xl {
		goto cQ
	}
	xm = m.G12
	if ah == xm {
		goto cQ
	}
	xn = m.G5
	if ah != xn {
		goto hw
	}
cQ:
	xo = m.G11
	cR = base.B2i32(ah == xo)
hx:
	o1 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < o1 {
		aH = cR
		goto k
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = o2
	if o2 == 0 {
		fU = cR
		fV = ah
		goto aA
	}
	aH = cR
	goto k
hw:
	xp = m.Env.PyObject_IsTrue(m, ah)
	a = m.M
	cR = xp
	goto hx
hq:
	xu = m.G32
	if bY != xu {
		goto hy
	}
	if g != f {
		goto hz
	}
	k = 1
	goto b
hr:
	xr = *(*int32)(unsafe.Add(a, uint32(f)+4))
	xs = m.G10
	if xr != xs {
		goto n
	}
	xt = m.Env.PyUnicode_Equal(m, g, f)
	a = m.M
	k = base.B2i32(xt != 0)
	goto b
hy:
	xz = m.G41
	if bY != xz {
		goto n
	}
	if g != f {
		goto hA
	}
	k = 1
	goto b
hz:
	o3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	xv = m.G32
	if o3 == xv {
		xw = Fn6810(m, g, f)
		a = m.M
		k = xw
		goto b
	}
	xx = m.G41
	if o3 != xx {
		goto n
	}
	xy = Fn6811(m, g, f)
	a = m.M
	k = xy
	goto b
hA:
	o4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	xA = m.G41
	if o4 == xA {
		xB = Fn6812(m, g, f)
		a = m.M
		k = xB
		goto b
	}
	xC = m.G32
	if o4 != xC {
		goto n
	}
	xD = Fn6813(m, g, f)
	a = m.M
	k = xD
	goto b
hd:
	xE = m.G11
	if ai == xE {
		goto cR
	}
	xF = m.G12
	if ai == xF {
		goto cR
	}
	xG = m.G5
	if ai != xG {
		goto hB
	}
cR:
	xH = m.G11
	cS = base.B2i32(ai == xH)
hC:
	o5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < o5 {
		aH = cS
		goto k
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = o6
	if o6 != 0 {
		aH = cS
		goto k
	}
	fU = cS
	fV = ai
	goto aA
hB:
	xI = m.Env.PyObject_IsTrue(m, ai)
	a = m.M
	cS = xI
	goto hC
g2:
	xM = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	xN = *(*int32)(unsafe.Add(a, uint32(xM)+84))
	if -1 < xN {
		goto A
	}
	if -1 < o9 {
		goto A
	}
	xO = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if xO&1073741824 == 0 {
		goto A
	}
	xP = int32(*(*uint8)(unsafe.Add(a, uint32(T)+87)))
	if xP&64 == 0 {
		goto A
	}
	pa = 1
	if aI == T {
		b0 = pa
		goto s
	}
	fW = *(*int32)(unsafe.Add(a, uint32(aI)+172))
	if fW == 0 {
		goto hD
	}
	pb = *(*int32)(unsafe.Add(a, uint32(fW)+8))
	if 1 <= pb {
		goto hE
	}
	pf = 0
hF:
	f0 = pf
	goto cL
A:
	xR = m.Env.PyErr_GivenExceptionMatches(m, aI, T)
	a = m.M
	f0 = xR
	goto cL
s:
	pf = b0
	goto hF
hD:
	fZ = aI
hG:
	if fZ == 0 {
		goto hH
	}
	pe = *(*int32)(unsafe.Add(a, uint32(fZ)+128))
	if pe != T {
		fZ = pe
		goto hG
	}
	b0 = pa
	goto s
hE:
	fX = fW + 16
	fY = pb + -1
hI:
	pc = *(*int32)(unsafe.Add(a, uint32(fX)))
	pd = base.B2i32(pc == T)
	if pc == T {
		b0 = pd
		goto s
	}
	if fY != 0 {
		fX = fX + 4
		fY = fY + -1
		goto hI
	}
	b0 = pd
	goto s
hH:
	xQ = m.G18
	b0 = base.B2i32(T == xQ)
	goto s
g3:
	f2 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	pg = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < pg {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = pg + 1
hJ:
	ph = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < ph {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = ph + 1
hK:
	pi = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < pi {
		goto cS
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = pj
	if pj != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cS:
	cT = f3
	bf = f2
	pk = b + 144
	pl = 1
	goto g4
gU:
	f6 = 0
	x3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn6713(m, x3, f6, f6)
	a = m.M
	b6 = 131
	b7 = f6
	goto r
gV:
	f4 = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	pz = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < pz {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = pz + 1
hL:
	pA = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < pA {
		goto hM
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = pA + 1
hM:
	pB = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < pB {
		goto cT
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = pC
	if pC != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cT:
	bg = f4
	cU = f5
	pD = b + 144
	pE = 1
	goto gW
gZ:
	b5 = 0
	Fn6713(m, b4, b5, b5)
	a = m.M
	pO = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < pO {
		b6 = b3
		b7 = b5
		goto r
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = pP
	if pP != 0 {
		b6 = b3
		b7 = b5
		goto r
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	b6 = b3
	b7 = b5
	goto r
gK:
	f8 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	p2 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < p2 {
		goto hN
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = p2 + 1
hN:
	b8 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if b8 != 0 {
		goto hO
	}
	f9 = 0
cU:
	b9 = f9
	ca = f8
	p5 = aj
	goto gL
hO:
	p3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < p3 {
		f9 = b8
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = p3 + 1
	f9 = b8
	goto cU
c5:
	qr = *(*int32)(unsafe.Add(a, uint32(aD)))
	if !(qr <= 1073741823) {
		ao = l0
		ap = aM
		aq = a0
		U = b
		ar = a1
		as = c2
		at = a2
		au = 0
		goto m
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = qs
	if qs != 0 {
		ao = l0
		ap = aM
		aq = a0
		U = b
		ar = a1
		as = c2
		at = a2
		au = 0
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	ao = l0
	ap = aM
	aq = a0
	U = b
	ar = a1
	as = c2
	at = a2
	au = 0
	goto m
}
func Fn7753(m *base.Module) int32 {
	a := m.M
	var q, b, e, r, f, g, s, h, i, c, t, d, u, j, v, k int32
	var l, w, n, x, y, o, p int32
	q = m.G0
	b = q - 48
	m.G0 = b
	e = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	f = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	h = m.G5
	i = m.Env.PySlice_New(m, s, h, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161]))) = i
	if i == 0 {
		goto a
	}
	c = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	t = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	d = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	k = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[166]))) = n
	if n == 0 {
		goto a
	}
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = m.G1
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[167]))) = o
	if o != 0 {
		p = 0
		goto b
	}
a:
	p = -1
b:
	m.G0 = b + 48
	return p
}
