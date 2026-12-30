//go:build !arm64 && !amd64

package p7

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p6"
	"math"
	"unsafe"
)

func Fn200(m *base.Module, l0 int32) {
	c := m.M
	var f, d, a, b, g, h, e int32
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	b = m.G1
	g = m.G9
	h = *(*int32)(unsafe.Add(c, uint32(g)))
	*(*int32)(unsafe.Add(c, uint32(a)+8)) = b + 514872
	*(*int32)(unsafe.Add(c, uint32(a)+4)) = b + 68004
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = 0
	e = m.G2
	Fn230(m, l0, h, e+d, e+10, e+11, b+38264, 1, a+4, b+41988, 19, b+41631, 28, 64)
	c = m.M
	m.G0 = a + d
	return
}
func Fn621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ug, b, g9, c, uh, ui, uj, uk, ul, um, un, uo, cg, bN, be, ha int32
	var up, hb, uq, ur, us, ut, uu, uv, uw, dC, bO, bf, hc, ux, hd, uy int32
	var uz, uA, uB, uC, he, hf, uD, uE, uF, uG, uH, bP, dD, uI, bg, uJ int32
	var hg, uK, uL, uM, uN, hh, hi, dE, uO, dF, uP, uQ, aq, uR, uS, uT int32
	var hj, hk, uU, hl, uV, uW, uX, uY, uZ, u0, dG, hm, u1, dH, u2, dI int32
	var dJ, u3, u4, ar, u5, u6, u7, hn, ho, u8, hp, u9, va, vb, vc, dK int32
	var vd, dL, ve, vf, as, vg, vh, vi, hq, hr, vj, hs, vk, vl, vm, vn int32
	var dM, ht, vo, dN, vp, hu, hv, vq, vr, vs, dO, hw, vt, dP, vu, hx int32
	var dQ, dR, vv, vw, at, vx, vy, vz, hy, hz, vA, hA, vB, vC, hB, vD int32
	var vE, vF, vG, dS, hC, vH, dT, vI, hD, dU, bh, hE, vJ, vK, hF, hG int32
	var hH, dV, vL, vM, au, vN, vO, vP, hI, hJ, vQ, hK, vR, vS, hL, dW int32
	var bi, hM, vT, vU, hN, hO, hP, dX, vV, vW, av, vX, vY, vZ, hQ, hR int32
	var v0, hS, v1, v2, ch, v3, v4, v5, hT, v6, dY, v7, v8, aw, v9, wa int32
	var wb, hU, hV, wc, hW, wd, we, hX, wf, hY, wg, wh, wi, wj, wk, hZ int32
	var wl, h0, wm, bQ, wn, wo, wp, h1, wq, dZ, wr, ws, ax, wt, wu, wv int32
	var h2, h3, ww, h4, wx, wy, h5, wz, h6, wA, wB, wC, h7, wD, h8, wE int32
	var d0, wF, wG, l, wH, d1, wI, Q, h9, d2, wJ, wK, ay, wL, wM, wN int32
	var ia, ib, wO, ic, wP, id, ie, wQ, ig, ih, d3, wR, d4, wS, wT, az int32
	var wU, wV, wW, ii, ij, wX, ik, wY, wZ, w0, d5, w1, il, w2, aA, w3 int32
	var w4, w5, im, in, w6, io, w7, w8, w9, xa, d6, xb, xc, n, xd, d7 int32
	var xe, R, ip, d8, xf, xg, aB, xh, xi, xj, iq, ir, xk, is, xl, it int32
	var iu, xm, iv, iw, i, xn, xo, xp, ix, xq, d9, xr, xs, xt, aC, xu int32
	var xv, xw, iy, iz, xx, iA, xy, xz, iB, xA, iC, xB, xC, iD, xD, ci int32
	var xE, cj, iE, xF, xG, iF, xH, iG, xI, xJ, xK, xL, iH, iI, ea, xM int32
	var xN, iJ, xO, aD, xP, xQ, xR, iK, iL, xS, iM, xT, xU, xV, ck, cl int32
	var iN, aE, iO, xW, xX, xY, xZ, iP, x0, eb, x1, x2, x3, aF, x4, x5 int32
	var x6, iQ, iR, x7, iS, x8, x9, iT, ya, iU, yb, yc, iV, yd, iW, aG int32
	var ye, ec, yf, C, iX, iY, yg, yh, yi, yj, yk, yl, ym, iZ, yn, yo int32
	var ed, i0, i1, i2, i3, i4, i5, ee, i6, i7, yp, yq, i8, yr, i9, ys int32
	var bR, ja, yt, yu, yv, yw, jb, yx, ef, yy, yz, yA, aH, yB, yC, yD int32
	var jc, jd, yE, je, yF, yG, jf, yH, jg, yI, yJ, jh, yK, aI, yL, eg int32
	var yM, D, ji, jj, yN, yO, yP, yQ, yR, yS, yT, jk, yU, yV, eh, jl int32
	var jm, jn, jo, jp, jq, ei, jr, js, yW, yX, jt, yY, ju, yZ, w, y0 int32
	var ej, y1, y2, y3, y4, y5, jv, S, jw, ek, y6, jx, y7, aJ, y8, y9 int32
	var za, jy, jz, zb, jA, zc, jB, jC, jD, jE, zd, jF, ze, cm, cn, jG int32
	var zf, jH, jI, E, zg, zh, zi, jJ, zj, el, zk, zl, zm, aK, zn, zo int32
	var zp, jK, jL, zq, jM, zr, zs, jN, zt, jO, zu, zv, jP, zw, zx, jQ int32
	var em, zy, jR, co, jS, zz, en, zA, zB, I, jT, eo, jU, zC, zD, zE int32
	var zF, ep, jV, jW, zG, zH, zI, zJ, zK, jX, zL, zM, zN, zO, zP, zQ int32
	var jY, cp, eq, jZ, aL, zR, zS, zT, zU, T, zV, er, j0, zW, es, zX int32
	var zY, zZ, j1, z0, z1, z2, z3, z4, z5, j2, z6, z7, z8, z9, Aa, et int32
	var j3, j4, j5, j6, eu, j7, j8, Ab, Ac, ev, j9, ka, kb, kc, Ad, kd int32
	var Ae, ke, Af, U, Ag, Ah, Ai, kf, Aj, kg, Ak, cq, kh, Al, Am, An int32
	var Ao, bS, Ap, Aq, Ar, ew, As, At, Au, aM, Av, Aw, Ax, ki, kj, Ay int32
	var kk, Az, AA, AB, d, AC, kl, km, kn, AD, AE, ex, ko, kp, ey, kq int32
	var V, kr, ez, ks, AF, J, kt, AG, AH, AI, aN, AJ, AK, AL, AM, AN int32
	var AO, AP, AQ, AR, ku, AS, AT, AU, AV, AW, AX, kv, cr, eA, kw, aO int32
	var AY, AZ, A0, A1, W, A2, eB, kx, A3, eC, A4, A5, A6, ky, A7, A8 int32
	var A9, Ba, Bb, Bc, kz, Bd, Be, Bf, Bg, Bh, eD, kA, kB, kC, kD, Bi int32
	var Bj, eE, kE, kF, kG, kH, kI, kJ, kK, kL, kM, Bk, Bl, o, Bm, Bn int32
	var kN, kO, eF, Bo, Bp, kP, Bq, aP, Br, Bs, Bt, kQ, kR, Bu, kS, Bv int32
	var Bw, e, Bx, kT, kU, kV, kW, kX, By, Bz, eG, kY, kZ, eH, k0, X int32
	var k1, eI, k2, BA, K, k3, BB, BC, BD, aQ, BE, BF, BG, BH, BI, BJ int32
	var BK, BL, BM, k4, BN, BO, BP, BQ, BR, BS, k5, cs, eJ, k6, aR, BT int32
	var BU, BV, BW, Y, BX, eK, k7, BY, eL, BZ, B0, B1, k8, B2, B3, B4 int32
	var B5, B6, B7, k9, B8, B9, Ca, Cb, Cc, eM, la, lb, lc, ld, Cd, Ce int32
	var eN, le, lf, lg, lh, li, lj, lk, ll, lm, Cf, Cg, ct, Ch, Ci, ln int32
	var eO, Cj, Ck, lo, Cl, aS, Cm, Cn, Co, lp, lq, Cp, lr, Cq, Cr, Cs int32
	var Ct, eP, ls, Cu, bT, eQ, Cv, lt, cu, lu, Cw, eR, Cx, Cy, L, lv int32
	var eS, lw, Cz, CA, CB, CC, eT, lx, ly, CD, CE, CF, CG, CH, lz, CI int32
	var CJ, CK, CL, CM, CN, lA, cv, eU, lB, aT, CO, CP, CQ, CR, Z, CS int32
	var eV, lC, CT, eW, CU, CV, CW, lD, CX, CY, CZ, C0, C1, C2, lE, C3 int32
	var C4, C5, C6, C7, eX, lF, lG, lH, lI, eY, lJ, lK, C8, C9, eZ, lL int32
	var lM, lN, lO, Da, lP, Db, lQ, Dc, aa, Dd, De, lR, Df, e0, Dg, Dh int32
	var cw, lS, Di, Dj, Dk, Dl, Dm, Dn, lT, lU, Do, Dp, Dq, e1, Dr, Ds int32
	var Dt, cx, cy, Du, bU, Dv, lV, Dw, Dx, lW, Dy, Dz, e2, DA, DB, DC int32
	var lX, bV, DD, lY, DE, DF, lZ, DG, DH, DI, l5, bj, l6, DJ, l7, DK int32
	var l8, l9, ma, DL, DM, e3, DN, DO, DP, mb, mc, DQ, md, ab, DR, bk int32
	var me, DS, DT, DU, DV, mf, DW, bl, mg, mh, DX, mi, mj, mk, ml, bW int32
	var mm, DY, DZ, D0, cz, mn, D1, D2, D3, D4, cA, mo, mp, mq, mr, D5 int32
	var D6, bm, e4, D7, D8, D9, Ea, ms, mt, Eb, Ec, Ed, Ee, N, Ef, Eg int32
	var Eh, Ei, Ej, Ek, El, Em, mu, mv, En, Eo, Ep, mw, mx, k, Eq, Er int32
	var my, Es, Et, Eu, e5, cB, Ev, aU, e6, mz, mA, Ew, mB, mC, e7, e8 int32
	var Ex, Ey, Ez, EA, EB, e9, EC, ED, fa, EE, EF, EG, EH, EI, cC, EJ int32
	var EK, mD, EL, EM, fb, mE, ac, mF, mG, fc, O, mH, aV, g, mI, mJ int32
	var EN, EO, EP, bX, cD, mK, EQ, mL, ER, ES, mM, ET, EU, EV, EW, mN int32
	var EX, EY, mO, EZ, F, fd, fe, mP, cE, mQ, E0, r, bn, mR, mS, mT int32
	var E1, E2, E3, E4, E5, E6, E7, E8, E9, Fa, h, Fb, Fc, Fd, ff, mU int32
	var Fe, Ff, mV, Fg, mW, Fh, mX, mY, mZ, Fi, Fj, Fk, cF, m0, m1, aW int32
	var aX, m2, Fl, Fm, m3, m4, m5, Fn, m6, Fo, Fp, m7, m8, m9, na, nb int32
	var Fq, Fr, nc, nd, ne, aY, Fs, ad, Ft, fg, nf, Fu, fh, Fv, Fw, Fx int32
	var ng, Fy, Fz, FA, FB, FC, FD, nh, FE, ni, nj, FF, FG, nk, nl, fi int32
	var nm, nn, no, np, cG, cH, nq, nr, ns, nt, cI, nu, nv, FH, FI, nw int32
	var ae, FJ, FK, t, x, y, FL, FM, nx, ny, fj, nz, nA, nB, nC, nD int32
	var nE, bY, bo, nF, nG, FN, af, FO, nH, FP, ag, FQ, fk, FR, G, nI int32
	var nJ, FS, FT, FU, FV, FW, FX, FY, fl, nK, FZ, fm, F0, nL, F1, bp int32
	var F2, nM, F3, F4, fn, F5, F6, F7, ah, F8, nN, F9, Ga, fo, Gb, Gc int32
	var Gd, aZ, Ge, Gf, Gg, nO, nP, Gh, nQ, Gi, Gj, nR, nS, nT, fp, nU int32
	var nV, fq, nW, Gk, Gl, Gm, cJ, nX, nY, cK, nZ, Gn, Go, Gp, Gq, n0 int32
	var Gr, fr, Gs, Gt, a0, Gu, Gv, Gw, n1, n2, Gx, n3, Gy, Gz, n4, GA int32
	var n5, GB, fs, GC, n6, GD, GE, GF, GG, n7, GH, n8, GI, cL, GJ, GK int32
	var GL, n9, GM, ft, GN, GO, GP, a1, GQ, GR, GS, oa, ob, GT, oc, GU int32
	var GV, od, GW, oe, GX, GY, of, GZ, G3, og, G7, G8, oh, G9, oi, Ha int32
	var fu, P, Hb, bq, cM, oj, Hc, ok, ol, om, on, Hd, He, oo, op, fv int32
	var fw, Hf, fx, Hg, fy, oq, or, Hh, Hi, Hj, os, Hk, ot, Hl, Hm, Hn int32
	var Ho, Hp, cN, bZ, b0, fz, Hq, Hr, a2, Hs, Ht, Hu, ou, ov, Hv, ow int32
	var Hw, Hx, cO, Hy, br, Hz, HA, ox, HB, HC, cP, oy, oz, oA, HD, a3 int32
	var bs, oB, HE, HF, HG, HH, fA, HI, HJ, HK, HL, HM, oC, oD, HN, HO int32
	var oE, HP, HQ, HR, fB, HS, HT, HU, HV, ai, fC, oF, oG, HW, oH, oI int32
	var oJ, oK, oL, oM, HX, HY, oN, fD, oO, HZ, oP, oQ, oR, oS, H0, fE int32
	var cQ, oT, H1, H2, oU, H3, fF, oV, H4, cR, b1, H5, cS, oW, H6, cT int32
	var H7, fG, cU, H8, oX, H9, oY, oZ, fH, Ia, Ib, Ic, a4, Id, Ie, If int32
	var o0, o1, Ig, o2, Ih, Ii, Ij, b2, z, Ik, Il, Im, o3, o4, o5, fI int32
	var o6, In, o7, o8, o9, Io, b3, pa, pb, Ip, pc, pd, pe, Iq, cV, fJ int32
	var pf, pg, fK, ph, Ir, aj, fL, pi, Is, It, pj, bt, pk, Iu, pl, Iv int32
	var pm, pn, po, Iw, cW, pp, Ix, pq, Iy, cX, Iz, IA, IB, pr, fM, ps int32
	var cY, IC, pt, ID, cZ, IE, pu, IF, pv, IG, IH, fN, fO, II, IJ, pw int32
	var IK, px, IL, fP, py, IM, IN, pz, bu, pA, IO, pB, IP, pC, pD, pE int32
	var IQ, IR, pF, IS, c0, IT, pG, IU, pH, IV, pI, pJ, IW, IX, pK, ak int32
	var IY, IZ, pL, bv, pM, I0, pN, I1, pO, pP, pQ, I2, I3, I4, fQ, fR int32
	var I5, I6, fS, I7, I8, I9, Ja, Jb, Jc, Jd, Je, Jf, pR, pS, pT, Jg int32
	var u, Jh, Ji, fT, Jj, Jk, pU, c1, Jl, Jm, Jn, Jo, pV, fU, Jp, Jq int32
	var Jr, pW, bw, c2, Js, Jt, Ju, pX, pY, pZ, Jv, p0, Jw, Jx, p1, bx int32
	var c3, Jy, Jz, JA, p2, c4, b4, JB, JC, p3, p4, p5, JD, fV, JE, c5 int32
	var JF, a5, fW, p6, JG, p7, fX, JH, JI, JJ, JK, JL, b5, JM, by, bz int32
	var p8, a6, JN, fY, JO, JP, b6, JQ, fZ, p9, qa, JR, JS, f0, JT, H int32
	var qb, qc, JU, a7, JV, bA, f1, qd, JW, JX, JY, qe, qf, f2, JZ, qg int32
	var b7, qh, qi, f3, f4, f5, f6, al, f7, qj, J0, J1, J2, c6, qk, J3 int32
	var f8, J4, c7, J5, J6, ql, f9, qm, c8, J7, qn, ga, gb, J8, J9, qo int32
	var Ka, gc, qp, Kb, Kc, Kd, qq, Ke, c9, Kf, qr, Kg, qs, Kh, da, Ki int32
	var qt, Kj, qu, gd, qv, Kk, v, Kl, Km, ge, Kn, Ko, qw, qx, qy, Kp int32
	var qz, qA, Kq, bB, qB, Kr, qC, Ks, qD, qE, qF, Kt, Ku, Kv, gf, Kw int32
	var Kx, qG, b8, p, s, qH, gg, q, db, dc, dd, qI, Ky, Kz, gh, KA int32
	var KB, gi, qJ, qK, KC, de, gj, qL, KD, gk, KE, gl, KF, gm, b9, df int32
	var KG, qM, ca, KH, qN, dg, KI, j, KJ, KK, qO, qP, KL, KM, qQ, KN int32
	var gn, KO, KP, KQ, KR, qR, KS, bC, qS, KT, qT, KU, qU, qV, qW, KV int32
	var KW, KX, KY, KZ, K0, K1, gp, qX, qY, K2, a8, gq, qZ, q0, K3, q1 int32
	var q2, gr, gs, K4, K5, K6, K7, K8, gt, K9, La, Lb, Lc, Ld, Le, Lf int32
	var Lg, Lh, Li, Lj, Lk, Ll, Lm, Ln, gu, q3, q4, Lo, a9, gv, q5, q6 int32
	var Lp, q7, q8, gw, gx, Lq, Lr, Ls, Lt, Lu, gy, Lv, A, Lw, Lx, Ly int32
	var q9, Lz, LA, LB, LC, LD, ra, rb, LE, LF, LG, LH, LI, LJ, LK, LL int32
	var LM, LN, LO, rc, rd, re, LP, bD, rf, LQ, rg, LR, rh, ri, rj, rk int32
	var gz, bE, rl, LS, LT, rm, rn, ro, LU, LV, LW, rp, LX, gA, LY, LZ int32
	var ba, L0, L7, Ma, rq, rr, Mb, rs, Mc, Md, rt, dh, Me, Mf, ru, bF int32
	var di, Mg, Mh, Mi, rv, rw, rx, Mj, ry, Mk, Ml, rz, bG, dj, Mm, Mn int32
	var Mo, rA, am, rB, gB, Mp, Mq, bb, Mr, Ms, Mt, rC, rD, Mu, rE, Mv int32
	var rF, rG, Mw, rH, Mx, My, rI, rJ, Mz, MA, rK, cb, MB, MC, rL, bH int32
	var dk, MD, rM, ME, MF, rN, rO, rP, MG, rQ, MH, MI, rR, bI, dl, MJ int32
	var rS, MK, ML, rT, an, rU, gC, MM, MN, bc, MO, MP, MQ, rV, rW, MR int32
	var rX, MS, rY, rZ, MT, r0, r1, MU, MV, bJ, MW, cc, gD, gE, MX, MY int32
	var MZ, M0, r2, r3, M1, M2, cd, ce, M3, M4, M5, M6, M7, M8, M9, dm int32
	var Na, Nb, r4, r5, dn, r6, r7, gF, r8, r9, sa, sb, gG, Nc, sc, sd int32
	var Nd, Ne, Nf, Ng, Nh, Ni, Nj, do, se, sf, sg, bK, sh, Nk, si, Nl int32
	var sj, sk, sl, Nm, Nn, No, Np, sm, bL, sn, Nq, so, Nr, sp, sq, sr int32
	var Ns, Nt, ss, Nu, Nv, Nw, st, su, gH, gI, sv, Nx, sw, Ny, sx, Nz int32
	var NA, NB, NC, dp, sy, sz, dq, sA, sB, sC, sD, sE, bM, sF, ND, sG int32
	var NE, sH, sI, sJ, NF, NG, NH, NI, NJ, gJ, sK, sL, sM, sN, sO, sP int32
	var sQ, sR, gK, NK, gL, sS, sT, sU, NL, gM, sV, sW, sX, sY, sZ, s0 int32
	var gN, NM, gO, s1, NN, s2, s3, s4, ao, gP, s5, NO, NP, s6, s7, NQ int32
	var NR, NS, NT, NU, NV, NW, NX, NY, NZ, N0, s8, N1, N2, gQ, s9, ta int32
	var tb, tc, dr, ds, td, te, tf, tg, gR, th, ti, tj, tk, N3, N4, N5 int32
	var bd, ap, gS, tl, N6, N7, tm, tn, N8, N9, Oa, Ob, Oc, Od, Oe, Of int32
	var Og, Oh, Oi, to, Oj, Ok, gT, tp, tq, tr, ts, gU, tt, tu, tv, gV int32
	var tw, tx, gW, dt, ty, gX, gY, Ol, gZ, tz, Om, On, Oo, Op, Oq, Or int32
	var Os, Ot, Ou, Ov, Ow, tA, Ox, Oy, g0, tB, tC, tD, tE, g1, tF, tG int32
	var tH, tI, tJ, Oz, g2, tK, OA, OB, OC, OD, OE, g3, OF, tL, du, dv int32
	var dw, OG, tM, tN, dx, dy, dz, OH, tO int32
	var OI, OJ, OK, OL, OM, ON, OO, OP, OQ, OR, OS, OT, OU, OV, OW, OX int64
	var OY, OZ, O0, O1, O2, O3, O4, O5, O6, O7, O8, O9, Pa, Pb, Pc, Pd int64
	var Pe, Pf, Pg, Ph, Pi, Pj, Pk, Pl, Pm, Pn, Po, Pp, Pq, Pr, Ps, Pt int64
	var Pu, Pv, Pw, tP, Px, Py, Pz, PA, PB, PC, tQ, PD, tR, PE, PF, PG int64
	var PH, tS, PI, PJ, PK, tT, PL, PM, PN, PO, tU, PP, PQ, PR, tV, PS int64
	var tW, PT, PU, PV, PW, PX, PY, PZ, P0, P1, P2, P3, tX, P4, P5, P6 int64
	var P7, tY, P8, P9, Qa, Qb, Qc, Qd, Qe, Qf, Qg, Qh, Qi, Qj, Qk, Ql int64
	var Qm, tZ, Qn, Qo, Qp, Qq, Qr, Qs, Qt, Qu, Qv, Qw, Qx, Qy, Qz, t0 int64
	var QA, QB, QC, QD, QE, QF, QG, QH, QI, QJ, QK, QL, QM, QN, QO, t1 int64
	var QP, QQ, QR, QS, QT, QU, QV, t2, QW, QX, QY, QZ, Q0, Q1, Q2, Q3 int64
	var Q4, Q5, Q6, Q7, t3, Q8, Q9, Ra, Rb, Rc, Rd, Re, Rf, Rg, Rh, Ri int64
	var Rj, Rk, Rl, Rm, Rn, Ro, Rp, Rq, Rr, Rs, Rt, Ru, Rv, Rw, Rx, Ry int64
	var Rz, RA, RB, RC, RD, RE, RF, RG, RH, RI, RJ, RK, RL, RM, RN, RO int64
	var RP, RQ, RR, RS, RT, RU, RV, RW, RX, RY, RZ, R0, R1, R2, R3, t4 int64
	var t5, t6, R4, R5, R6, R7, R8, R9, Sa, Sb, Sc, Sd, Se, Sf, Sg, t7 int64
	var Sh, Si, Sj, Sk, t8, Sl, Sm, Sn, So, Sp, t9, Sq, Sr, Ss, St, Su int64
	var Sv, Sw, Sx, g4, Sy, Sz, SA, ua, SB, SC, SD, SE, SF, SG, SH, SI int64
	var g5, SJ, SK, SL, SM, SN, SO, SP, SQ, SR, SS, ST, SU, SV, SW, SX int64
	var SY, SZ, S0, S1, S2, S3, S4, S5, S6, S7, S8, g6, ub, g7, dA, uc int64
	var g8, dB, S9, Ta, Tb, Tc, Td, Te, Tf, Tg, Th, Ti, Tj, Tk, Tl, ud int64
	var Tm, Tn, To, Tp, Tq, Tr, Ts, Tt, Tu, Tv, Tw, Tx, Ty, Tz, TA, TB int64
	var TC, TD, TE, TF, TG, TH, TI, ue, TJ, TK, TL, TM, TN, TO, TP, TQ int64
	var TR, TS, TT, TU, TV, TW, TX, TY, TZ, B, f, T1, uf, T2, T3, T4 int64
	var T5, T6, T7, T8, T9, Ua, Ub, Uc, Ud, Ue, Uf, Ug, Uh, Ui, Uj, Uk int64
	var Ul, Um, Un, Uo, Up, Uq, Ur, Us, Ut, Uu, Uv, Uw, Ux, Uy, Uz, UA int64
	var UB, UC, UD, UE, UF, UG, UH, UI, UJ, UK, UL, UM, UN, UO, UP, UQ int64
	var UR, US, UT, UU, UV, UW, UX, UY, UZ, U0, U1, U2, U3, U4, U5, U6 int64
	var U7, U8, U9, Va, Vb, Vc, Vd, Ve, Vf, Vg, Vh, Vi, Vj, Vk, Vl, Vm int64
	var Vn, Vo, Vp, Vq, Vr, Vs, Vt, Vu, Vv, Vw, Vx, Vy, Vz int64
	var cf float64
	_, _, _, _, _ = IE, IT, Kf, Ki, M2
	ug = m.G0
	b = ug - 480
	m.G0 = b
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	c = l1
cH:
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch uh {
	default:
	case 1:
		goto cI
	case 2:
		goto cJ
	case 3:
		goto cK
	case 4:
		goto cL
	case 5:
		goto cM
	case 6:
		goto cN
	case 7:
		goto cO
	case 8:
		goto cP
	case 9:
		goto cQ
	case 10:
		goto cR
	case 11:
		goto cS
	case 12:
		goto cT
	case 13:
		goto cU
	case 14:
		goto cV
	case 15:
		goto cW
	case 16:
		goto cX
	case 17:
		goto cY
	case 18:
		goto cZ
	case 19:
		goto c0
	case 20:
		goto c1
	case 21:
		goto c2
	case 22:
		goto c3
	case 23:
		goto c4
	case 24:
		goto c5
	case 25:
		goto c6
	case 26:
		goto c7
	case 27:
		goto c8
	case 28:
		goto c9
	case 29:
		goto da
	case 30:
		goto db
	case 31:
		goto dc
	case 32:
		goto dd
	case 33:
		goto de
	case 34:
		goto df
	case 35:
		goto dg
	case 36:
		goto dh
	case 37:
		goto di
	case 38:
		goto dj
	case 39:
		goto dk
	case 40:
		goto dl
	case 41:
		goto dm
	case 42:
		goto dn
	case 43:
		goto do
	case 44:
		goto dp
	case 45:
		goto dq
	case 46:
		goto dr
	case 47:
		goto ds
	case 48:
		goto dt
	}
	Fn529(m, b+432, c+4, l2, l4)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if ui != 1 {
		goto du
	}
	OI = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = OI
	OJ = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = OJ
	OK = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = OK
	OL = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = OL
	uj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	uk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn530(m, b+248, b+64, uj, uk, l4)
	a = m.M
	ul = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ul == 0 {
		goto dv
	}
	OM = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = OM
	ON = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ON
	OO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = OO
	OP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = OP
	Fn623(m, b+232, b+392)
	a = m.M
	um = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = um
	OQ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = OQ
a:
	m.G0 = b + 480
	return
l:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = un
	Vz = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = dx
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = dy
	OH = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = OH + 44
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Vz
	tO = b + 392
	Fn693(m, l0, dz+8, tO, l3, l4)
	a = m.M
	Fn367(m, b+248)
	a = m.M
	Fn402(m, tO)
	a = m.M
	goto a
x:
	if bN != 0 {
		goto dw
	}
	dx = 0
	dy = be
	dz = cg
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = uv
	Vy = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = du
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = dv
	OG = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = OG + 44
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Vy
	tM = b + 392
	Fn693(m, l0, dw+8, tM, l3, l4)
	a = m.M
	Fn367(m, b+248)
	a = m.M
	Fn402(m, tM)
	a = m.M
	goto a
y:
	if bO != 0 {
		goto dx
	}
	du = 0
	dv = bf
	dw = dC
	goto m
z:
	OF = *(*int32)(unsafe.Add(a, uint32(g3)))
	c = OF + 8
	goto cH
g:
	OD = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if OD == -1 {
		goto dy
	}
	OE = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = OE
	Vx = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Vx
	goto a
n:
	OA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn621(m, b+248, OA+8, l2, l3, l4)
	a = m.M
	OB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if OB == -1 {
		goto dz
	}
	OC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = OC
	Vw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Vw
	goto g
ad:
	Fn335(m, b+248)
	a = m.M
	goto a
ae:
	Fn633(m, b+248)
	a = m.M
	goto a
af:
	Fn637(m, b+248)
	a = m.M
	goto a
A:
	if ci == 0 {
		goto ag
	}
	tv = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < tv {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = tv + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = xE
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 1
	gV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gV {
		tx = gV
		goto dA
	}
	tw = gV + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = tw
	tx = tw
dA:
	gW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if gW == 0 {
		g2 = tx
		goto ah
	}
	dt = b + 256
	ty = 0
	gX = ty
	gY = ty
dB:
	Ol = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(Ol+gX)))
	tz = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < tz {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = tz + 1
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gZ
	Fn520(m, b+248, b+392, gY)
	a = m.M
	Om = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Om == 0 {
		goto dD
	}
	Vo = *(*int64)(unsafe.Add(a, uint32(dt)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Vo
	Vp = *(*int64)(unsafe.Add(a, uint32(dt)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Vp
	Vq = *(*int64)(unsafe.Add(a, uint32(dt)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Vq
	Vr = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Vr
	Fn623(m, b+64, b+432)
	a = m.M
	Vs = *(*int64)(unsafe.Add(a, uint32(b)+64))
	On = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = On
	*(*int64)(unsafe.Add(a, uint32(l0))) = Vs
dE:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	tB = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < tB {
		goto ai
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = tC
	if tC != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
ai:
	tD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < tD {
		goto aj
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = tE
	if tE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	Fn411(m, b+392)
	a = m.M
	goto a
B:
	if ck == 0 {
		goto ak
	}
	tj = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < tj {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = tj + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iH
	tk = 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tk
	N3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn410(m, b+248, N3)
	a = m.M
	N4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if N4 != tk {
		goto dF
	}
	U2 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = U2
	U3 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = U3
	U4 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = U4
	U5 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = U5
	Fn623(m, b+392, b+432)
	a = m.M
	U6 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	N5 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N5
	*(*int64)(unsafe.Add(a, uint32(l0))) = U6
	Fn411(m, b+64)
	a = m.M
	goto a
C:
	if cm == 0 {
		goto al
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < s2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = s2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c + 8
	s3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s3
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s3
	s4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < s4 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = s4 + 1
dG:
	ao = b + 256
	gP = 0
dH:
	Fn297(m, b+248, w)
	a = m.M
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if s5 == 2 {
		goto dI
	}
	NO = *(*int32)(unsafe.Add(a, uint32(b)+252))
	UK = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = UK
	UL = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = UL
	UM = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = UM
	UN = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = UN
	if s5&1 == 0 {
		goto dJ
	}
	UO = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = UO
	UP = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = UP
	UQ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = UQ
	UR = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = UR
	Fn623(m, b+432, b+248)
	a = m.M
	US = *(*int64)(unsafe.Add(a, uint32(b)+432))
	NP = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = NP
	*(*int64)(unsafe.Add(a, uint32(l0))) = US
D:
	tb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < tb {
		goto am
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = tc
	if tc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
am:
	Fn411(m, b+64)
	a = m.M
	goto a
dK:
	UF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = UF
	UG = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = UG
	UH = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = UH
	UI = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = UI
	Fn623(m, b+392, b+432)
	a = m.M
	UJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	NN = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = NN
	*(*int64)(unsafe.Add(a, uint32(l0))) = UJ
	goto a
o:
	sY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < sY {
		goto an
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = sZ
	if sZ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
an:
	s0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= s0 {
		goto a
	}
	gN = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gN
	if gN != 0 {
		gO = gN
		goto dL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	NM = *(*int32)(unsafe.Add(a, uint32(d)))
	gO = NM
dL:
	if 1073741823 < gO {
		goto a
	}
	s1 = gO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s1
	if s1 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
ao:
	if 1073741823 < gM {
		goto ap
	}
	sV = gM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = sV
	if sV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ap:
	UE = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = UE
	Fn705(m, l0, b+248)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < sW {
		goto a
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = sX
	if sX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
dM:
	NL = *(*int32)(unsafe.Add(a, uint32(d)))
	gM = NL
	goto ao
p:
	sP = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < sP {
		goto aq
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = sQ
	if sQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	sR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= sR {
		goto E
	}
	gK = sR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = gK
	if gK != 0 {
		gL = gK
		goto dN
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	NK = *(*int32)(unsafe.Add(a, uint32(e)))
	gL = NK
dN:
	if 1073741823 < gL {
		goto E
	}
	sS = gL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = sS
	if sS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	sT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < sT {
		goto a
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = sU
	if sU != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
ar:
	if 1073741823 < gJ {
		goto as
	}
	sK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = sK
	if sK != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
as:
	UD = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = UD
	Fn705(m, l0, b+248)
	a = m.M
	sL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < sL {
		goto at
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = sM
	if sM != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
at:
	sN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < sN {
		goto a
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = sO
	if sO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
dO:
	NJ = *(*int32)(unsafe.Add(a, uint32(e)))
	gJ = NJ
	goto ar
b:
	NH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if NH == -1 {
		goto dP
	}
	NI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = NI
	UC = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = UC
	goto a
F:
	sE = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bM = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	sF = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < sF {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = sF + 1
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bM
	ND = Fn318(m, sE, l2, b+392)
	a = m.M
	sG = ND & 255
	if sG != 39 {
		sH = sG
		goto dR
	}
	NE = Fn319(m, sE, l2)
	a = m.M
	sH = NE & 255
dR:
	sI = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < sI {
		goto au
	}
	sJ = sI + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = sJ
	if sJ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
au:
	Fn698(m, b+248, sH, l2, l3, l4)
	a = m.M
	NF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if NF == -1 {
		goto dS
	}
	NG = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = NG
	UB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = UB
	goto b
G:
	gI = *(*int32)(unsafe.Add(a, uint32(cx)))
	sv = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < sv {
		sw = gI
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(gI))) = sv + 1
	Nx = *(*int32)(unsafe.Add(a, uint32(cx)))
	sw = Nx
dT:
	Ny = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = sw
	sx = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < sx {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = sx + 1
dU:
	Nz = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = cy
	NA = *(*int32)(unsafe.Add(a, uint32(gH)))
	Fn621(m, b+248, NA+8, b+232, l3, l4)
	a = m.M
	NB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if NB == -1 {
		goto dV
	}
	NC = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = NC
	UA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = UA
dW:
	dp = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = Nz
	if dp == 0 {
		goto H
	}
	sy = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < sy {
		goto H
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = sz
	if sz != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
H:
	dq = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = Ny
	if dq == 0 {
		goto I
	}
	sA = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < sA {
		goto I
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = sB
	if sB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
I:
	sC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < sC {
		goto b
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = sD
	if sD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
	goto b
av:
	gH = c + 20
	goto G
J:
	if D7 == 0 {
		goto b
	}
	if e4 == 0 {
		goto dX
	}
	ss = *(*int32)(unsafe.Add(a, uint32(bm)))
	if ss == 0 {
		goto dY
	}
	m.T0[ss].(func(*base.Module, int32))(m, e4)
	a = m.M
dY:
	Nu = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if Nu == 0 {
		goto b
	}
	m.Env.Free(m, e4)
	a = m.M
	goto b
K:
	sm = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bL = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	sn = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < sn {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = sn + 1
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bL
	Nq = Fn318(m, sm, l2, b+248)
	a = m.M
	so = Nq & 255
	if so != 39 {
		sp = so
		goto d0
	}
	Nr = Fn319(m, sm, l2)
	a = m.M
	sp = Nr & 255
d0:
	sq = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < sq {
		goto aw
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = sr
	if sr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
aw:
	Fn698(m, b+248, sp, l2, l3, l4)
	a = m.M
	Ns = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ns == -1 {
		goto d1
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Nt
	Uz = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Uz
	goto J
d:
	No = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if No == -1 {
		goto d2
	}
	Np = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Np
	Uy = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Uy
	goto a
L:
	sg = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < sh {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = sh + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bK
	Nk = Fn318(m, sg, l2, b+392)
	a = m.M
	si = Nk & 255
	if si != 39 {
		sj = si
		goto d4
	}
	Nl = Fn319(m, sg, l2)
	a = m.M
	sj = Nl & 255
d4:
	sk = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < sk {
		goto ax
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = sl
	if sl != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ax:
	Fn698(m, b+248, sj, l2, l3, l4)
	a = m.M
	Nm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Nm == -1 {
		goto d5
	}
	Nn = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nn
	Ux = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Ux
	goto d
e:
	do = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = mx
	if do == 0 {
		goto d
	}
	se = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < se {
		goto d
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = sf
	if sf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	goto d
ay:
	Nc = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Nc == 0 {
		goto az
	}
	sc = *(*int32)(unsafe.Add(a, uint32(k)+92))
	if uint32(sc) <= uint32(gG) {
		goto az
	}
	sd = b + 248
	Nd = *(*int32)(unsafe.Add(a, uint32(l2)))
	Ne = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Fn581(m, sd, sc, gG, Nd, Ne)
	a = m.M
	Fn626(m, b+48, sd)
	a = m.M
	goto e
aA:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	r8 = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < r8 {
		goto aB
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = r9
	if r9 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
aB:
	sa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < sa {
		goto e
	}
	sb = sa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = sb
	if sb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto e
q:
	Fn686(m, b+200)
	a = m.M
	goto aA
d6:
	Uq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Uq
	Ur = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Ur
	Us = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Us
	Ut = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Ut
	Fn626(m, b+48, b+392)
	a = m.M
	goto e
d7:
	M7 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	M8 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Fn580(m, b+248, M7, M8, N)
	a = m.M
	M9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if M9 != 0 {
		goto d8
	}
	dm = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm
	Fn621(m, b+248, k+8, b+64, l3, l4)
	a = m.M
	Na = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Na == -1 {
		goto d9
	}
	Nb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nb
	Ul = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Ul
ea:
	r4 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < r4 {
		goto e
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = r5
	if r5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	goto e
da:
	rK = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(l2)))
	MB = int32(*(*uint8)(unsafe.Add(a, uint32(rK)+uint32(_consts[0]))))
	if MB != 3 {
		goto eb
	}
	rN = rK + 511776
ec:
	rO = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	rP = *(*int32)(unsafe.Add(a, uint32(rN)))
	if rO == rP {
		goto aC
	}
	MG = m.Env.PyType_IsSubtype(m, rO, rP)
	a = m.M
	if MG != 0 {
		goto aC
	}
	rQ = m.G1
	MH = int32(*(*uint8)(unsafe.Add(a, uint32(rQ)+uint32(_consts[0]))))
	if MH != 3 {
		goto ed
	}
	rT = rQ + 511776
ee:
	an = *(*int32)(unsafe.Add(a, uint32(rT)))
	rU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rU {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = rU + 1
ef:
	gC = b + 248
	MM = m.G1
	MN = m.G0
	bc = MN - 16
	m.G0 = bc
	MO = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	MP = m.G15
	if cb == MP {
		goto eg
	}
	MQ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if MQ&255 != 0 {
		goto eh
	}
	if MO != 0 {
		goto ei
	}
	rV = 0
ej:
	Fn594(m, l4+144, rV, MM+42339, 3, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC))) = -1
aD:
	m.G0 = bc + 16
	MS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if MS != -1 {
		goto ek
	}
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	rY = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < rY {
		goto a
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = rZ
	if rZ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto a
db:
	rt = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(l2)))
	Me = int32(*(*uint8)(unsafe.Add(a, uint32(rt)+uint32(_consts[1]))))
	if Me != 3 {
		goto el
	}
	rv = rt + 513256
em:
	rw = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	rx = *(*int32)(unsafe.Add(a, uint32(rv)))
	if rw == rx {
		goto aE
	}
	Mj = m.Env.PyType_IsSubtype(m, rw, rx)
	a = m.M
	if Mj != 0 {
		goto aE
	}
	ry = m.G1
	Mk = int32(*(*uint8)(unsafe.Add(a, uint32(ry)+uint32(_consts[1]))))
	if Mk != 3 {
		goto en
	}
	rA = ry + 513256
eo:
	am = *(*int32)(unsafe.Add(a, uint32(rA)))
	rB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < rB {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = rB + 1
ep:
	gB = b + 248
	Mp = m.G1
	Mq = m.G0
	bb = Mq - 16
	m.G0 = bb
	Mr = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Ms = m.G15
	if dh == Ms {
		goto eq
	}
	Mt = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Mt&255 != 0 {
		goto er
	}
	if Mr != 0 {
		goto es
	}
	rC = 0
et:
	Fn594(m, l4+144, rC, Mp+43233, 14, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB))) = -1
aF:
	m.G0 = bb + 16
	Mv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Mv != -1 {
		goto eu
	}
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	rF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < rF {
		goto a
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = rG
	if rG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto a
dc:
	rk = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	gz = *(*int32)(unsafe.Add(a, uint32(l2)))
	bE = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	rl = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < rl {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = rl + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bE
	LS = Fn535(m, rk, l2, b+248, 33)
	a = m.M
	if LS&255 != 2 {
		rm = 0
		goto ew
	}
	LT = Fn319(m, rk, l2)
	a = m.M
	rm = base.B2i32(LT&255 != 33)
ew:
	rn = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < rn {
		goto aG
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ro
	if ro != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aG:
	if rm != 0 {
		goto ex
	}
	Fn392(m, b+248, l2)
	a = m.M
	LU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if LU == 0 {
		goto ey
	}
	Ud = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Ud
	Ue = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Ue
	Uf = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Uf
	Ug = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Ug
	Fn623(m, b+392, b+432)
	a = m.M
	Uh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	LV = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = LV
	*(*int64)(unsafe.Add(a, uint32(l0))) = Uh
	goto a
dd:
	re = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	LP = *(*int32)(unsafe.Add(a, uint32(l2)))
	bD = *(*int32)(unsafe.Add(a, uint32(LP)+4))
	rf = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < rf {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = rf + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bD
	LQ = Fn318(m, re, l2, b+248)
	a = m.M
	rg = LQ & 255
	if rg != 39 {
		rh = rg
		goto eA
	}
	LR = Fn319(m, re, l2)
	a = m.M
	rh = LR & 255
eA:
	ri = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ri {
		goto aH
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = rj
	if rj != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aH:
	Fn698(m, l0, rh, l2, l3, l4)
	a = m.M
	goto a
de:
	La = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	switch La {
	case 0, 2:
		goto eB
	default:
	}
	Lb = *(*int32)(unsafe.Add(a, uint32(l2)))
	Lc = m.G15
	if Lb == Lc {
		goto eC
	}
eB:
	Ld = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Le = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Lf = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn567(m, b+64, Ld, Le, Lf)
	a = m.M
	Lg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Lg == -1 {
		goto eD
	}
	Lh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = Lh
	T5 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = T5
	Li = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(Li+33)<<32 | base.I64_extend_i32_u(b+432)
	Lj = m.G1
	Fn214(m, b+248, Lj+3861, b+392)
	a = m.M
	Lk = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Lk == 0 {
		goto eE
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(b)+436))
	m.Env.Free(m, Ll)
	a = m.M
eE:
	Lm = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Lm
	T6 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T6
	goto a
df:
	KV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	switch KV {
	case 0, 2:
		goto eF
	default:
	}
	KW = *(*int32)(unsafe.Add(a, uint32(l2)))
	KX = m.G15
	if KW == KX {
		goto eG
	}
eF:
	KY = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn719(m, b+248, KY, l3)
	a = m.M
	KZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if KZ == -1 {
		goto eH
	}
	K0 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = K0
	T4 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T4
	goto a
dg:
	if g9&1 != 0 {
		goto eI
	}
	g3 = c + 12
	goto z
dh:
	Kt = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+196)))
	if Kt != 0 {
		goto eJ
	}
	Ku = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn693(m, l0, Ku+8, l2, l3, l4)
	a = m.M
	goto a
di:
	if g9&1 != 0 {
		goto eK
	}
	g3 = c + 16
	goto z
dj:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	qh = 1
	if uint32(qh) < uint32(b7) {
		goto eL
	}
	qi = qh
eM:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(qi)
	f3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = f3
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f5 = f4 << 2
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if f4 == f3 {
		goto aI
	}
	al = b + 152
	f7 = f6
	qj = f5
eN:
	J0 = *(*int32)(unsafe.Add(a, uint32(f7)))
	Fn522(m, b+144, J0+8, l2, l4)
	a = m.M
	J1 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if J1 != 0 {
		goto eO
	}
	J2 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	qw = J2
	qx = b7
eP:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(qx)
	qy = b + 248
	Fn560(m, qy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = qw
	TU = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	Kp = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Kp + 44
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = TU
	qz = b + 432
	Fn690(m, l0, qz, l3, l4)
	a = m.M
	Fn367(m, qy)
	a = m.M
	Fn402(m, qz)
	a = m.M
	goto a
dk:
	Ij = *(*int32)(unsafe.Add(a, uint32(c+16)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l2)))
	z = Fn554(m, Ij, b2)
	a = m.M
	if z == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = z
	Ik = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Il = *(*int32)(unsafe.Add(a, uint32(c+24)))
	Fn555(m, b+248, Ik, Il, b+432)
	a = m.M
	Im = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Im == 0 {
		goto eQ
	}
	Ta = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Ta
	Tb = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Tb
	Tc = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Tc
	Td = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Td
	o3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < o3 {
		goto s
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = o4
	if o4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	Tu = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Tu
	Tv = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Tv
	Tw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Tw
	Tx = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Tx
	pS = b + 432
	pT = 0
	Jg = m.G0
	u = Jg - 32
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = pT
	*(*int64)(unsafe.Add(a, uint32(u))) = 4294967296
	Jh = m.G1
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = Jh + 518148
	*(*int64)(unsafe.Add(a, uint32(u)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = u
	Ji = Fn438(m, b+248, u+12)
	a = m.M
	if Ji == pT {
		goto eR
	}
	fT = m.G1
	Fn223(m, fT+461977, 55, u+31, fT+495508, fT+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	fB = *(*int32)(unsafe.Add(a, uint32(l2)))
	HS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn553(m, b+248, c+4, fB, HS)
	a = m.M
	S3 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if S3 != 1 {
		goto eS
	}
	S4 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = S4
	S5 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = S5
	S6 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S6
	S7 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S7
	Fn623(m, b+392, b+432)
	a = m.M
	HT = *(*int32)(unsafe.Add(a, uint32(b)+392))
	S8 = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = S8
	*(*int32)(unsafe.Add(a, uint32(l0))) = HT
	goto a
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 13
	fA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fA + 55250
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = fA + 55263
	HI = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 392
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 479
	if HI != 2 {
		goto eT
	}
	HJ = m.G1
	oC = HJ + 604600
eU:
	oD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if oD == 0 {
		goto eV
	}
	HN = *(*int32)(unsafe.Add(a, uint32(l2)))
	HO = *(*int32)(unsafe.Add(a, uint32(oC)))
	if HN != HO {
		goto eW
	}
eV:
	oE = b + 248
	HP = m.G1
	Fn655(m, oE, HP+42720, 37)
	a = m.M
	Fn656(m, b+432, oE)
	a = m.M
	HQ = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = HQ
	SX = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = SX
	goto a
dn:
	a3 = m.Env.Malloc(m, int32(38))
	a = m.M
	if a3 == 0 {
		goto eX
	}
	bs = m.G1
	SR = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(a3)+30)) = SR
	SS = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(a3)+24)) = SS
	ST = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(a3)+16)) = ST
	SU = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = SU
	SV = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(a3))) = SV
	oB = 38
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = oB
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = oB
	HE = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(HE+33)<<32 | base.I64_extend_i32_u(b+248)
	Fn214(m, b+432, bs+3861, b+392)
	a = m.M
	HF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if HF == 0 {
		goto eY
	}
	HG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	m.Env.Free(m, HG)
	a = m.M
eY:
	HH = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = HH
	SW = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = SW
	goto a
do:
	Hp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0 + 1
	if b0 == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
M:
	if bZ == Hp {
		goto eZ
	}
	fz = b + 248
	Hq = m.G1
	Hr = m.G0
	a2 = Hr - 16
	m.G0 = a2
	Hs = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Ht = m.G15
	if cN == Ht {
		goto e0
	}
	Hu = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Hu&255 != 0 {
		goto e1
	}
	if Hs != 0 {
		goto e2
	}
	ou = 0
e3:
	Fn594(m, l4+144, ou, Hq+43846, 4, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fz))) = -1
aJ:
	m.G0 = a2 + 16
	Hw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Hw == -1 {
		goto e4
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Hx
	SK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = SK
	goto a
dp:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P == -1 {
		goto N
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(P)))
	bq = Hb
e5:
	if bq == 0 {
		goto N
	}
	if bq <= -1 {
		goto e6
	}
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if cM == bq {
		goto e7
	}
	oj = cM
e8:
	*(*int32)(unsafe.Add(a, uint32(P))) = oj
	if cM != bq {
		bq = cM
		goto e5
	}
	Hc = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	if Hc != 3 {
		goto N
	}
	ok = *(*int32)(unsafe.Add(a, uint32(l2)))
	ol = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ol == -1 {
		goto e9
	}
	om = 8
fa:
	on = ol + om
	Hd = Fn344(m, l4, ok, on)
	a = m.M
	if Hd == 0 {
		goto fb
	}
	He = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	oo = He + 1
	op = 255
	if uint32(oo) < uint32(op) {
		goto fc
	}
	fv = op
fd:
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(fv)
	if uint32(fv) < 50 {
		goto fe
	}
	fw = m.Env.Malloc(m, int32(8))
	a = m.M
	if fw == 0 {
		goto ff
	}
	Hf = m.G1
	*(*int32)(unsafe.Add(a, uint32(fw))) = Hf + 54767
	fy = fw
	oq = 36
fg:
	*(*int32)(unsafe.Add(a, uint32(fy)+4)) = oq
	or = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+276)) = uint8(or)
	Hh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Hh + 493680
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = or
	Fn623(m, b+432, b+248)
	a = m.M
	SJ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	Hi = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Hi
	*(*int64)(unsafe.Add(a, uint32(l0))) = SJ
fh:
	ot = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = ot + -1
	if ot != 1 {
		goto a
	}
	Fn551(m, P)
	a = m.M
	goto a
dq:
	cL = *(*int32)(unsafe.Add(a, uint32(l2)))
	GJ = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	GK = int32(*(*uint8)(unsafe.Add(a, uint32(GJ)+87)))
	if GK&4 != 0 {
		goto fi
	}
	GL = m.G16
	n9 = *(*int32)(unsafe.Add(a, uint32(GL)))
	if 1073741823 < n9 {
		goto fj
	}
	GM = m.G16
	*(*int32)(unsafe.Add(a, uint32(GM))) = n9 + 1
fj:
	ft = b + 248
	GN = *(*int32)(unsafe.Add(a, uint32(c)+28))
	GO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	GP = m.G0
	a1 = GP - 16
	m.G0 = a1
	GQ = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	GR = m.G15
	if cL == GR {
		goto fk
	}
	GS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if GS&255 != 0 {
		goto fl
	}
	if GQ != 0 {
		goto fm
	}
	oa = 0
fn:
	Fn594(m, l4+144, oa, GN, GO, cL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ft))) = -1
aK:
	m.G0 = a1 + 16
	GU = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if GU != -1 {
		goto fo
	}
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	GV = m.G16
	od = *(*int32)(unsafe.Add(a, uint32(GV)))
	if 1073741823 < od {
		goto a
	}
	GW = m.G16
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(GW))) = oe
	if oe != 0 {
		goto a
	}
	GX = m.G16
	m.Env.X_Py_Dealloc(m, GX)
	a = m.M
	goto a
dr:
	cK = *(*int32)(unsafe.Add(a, uint32(l2)))
	nZ = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	Gn = m.G24
	if nZ == Gn {
		goto aL
	}
	Go = m.G24
	Gp = m.Env.PyType_IsSubtype(m, nZ, Go)
	a = m.M
	if Gp != 0 {
		goto aL
	}
	Gq = m.G24
	n0 = *(*int32)(unsafe.Add(a, uint32(Gq)))
	if 1073741823 < n0 {
		goto fp
	}
	Gr = m.G24
	*(*int32)(unsafe.Add(a, uint32(Gr))) = n0 + 1
fp:
	fr = b + 248
	Gs = m.G1
	Gt = m.G0
	a0 = Gt - 16
	m.G0 = a0
	Gu = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Gv = m.G15
	if cK == Gv {
		goto fq
	}
	Gw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Gw&255 != 0 {
		goto fr
	}
	if Gu != 0 {
		goto fs
	}
	n1 = 0
ft:
	Fn594(m, l4+144, n1, Gs+53006, 7, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fr))) = -1
aM:
	m.G0 = a0 + 16
	Gy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Gy != -1 {
		goto fu
	}
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	Gz = m.G24
	n4 = *(*int32)(unsafe.Add(a, uint32(Gz)))
	if 1073741823 < n4 {
		goto a
	}
	GA = m.G24
	n5 = n4 + -1
	*(*int32)(unsafe.Add(a, uint32(GA))) = n5
	if n5 != 0 {
		goto a
	}
	GB = m.G24
	m.Env.X_Py_Dealloc(m, GB)
	a = m.M
	goto a
ds:
	fq = *(*int32)(unsafe.Add(a, uint32(l2)))
	nW = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < nW {
		goto fv
	}
	*(*int32)(unsafe.Add(a, uint32(fq))) = nW + 1
fv:
	Gk = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = fq
	Fn691(m, b+248, c+8, l2, l4, l3)
	a = m.M
	Gl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Gl == -1 {
		goto fw
	}
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Gm
	Sy = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Sy
fx:
	cJ = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = Gk
	if cJ == 0 {
		goto a
	}
	nX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < nX {
		goto a
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = nY
	if nY != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
	goto a
dt:
	F4 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	fn = *(*int32)(unsafe.Add(a, uint32(l2)))
	F5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn549(m, b+248, F4, fn, F5)
	a = m.M
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if F6 != 1 {
		goto fy
	}
	Sl = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Sl
	Sm = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Sm
	Sn = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Sn
	So = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = So
	Fn623(m, b+392, b+432)
	a = m.M
	Sp = *(*int64)(unsafe.Add(a, uint32(b)+392))
	F7 = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = F7
	*(*int64)(unsafe.Add(a, uint32(l0))) = Sp
	goto a
fz:
	nL = m.G1
	F1 = m.G0
	bp = F1 - 16
	m.G0 = bp
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(bp))) = nL + 51197
	F2 = m.G2
	nM = 8
	*(*int64)(unsafe.Add(a, uint32(bp)+8)) = base.I64_extend_i32_u(F2+nM)<<32 | base.I64_extend_i32_u(bp)
	F3 = m.G1
	Fn217(m, F3+3861, bp+nM, nL+495700)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fA:
	FY = *(*int32)(unsafe.Add(a, uint32(l3)))
	fl = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(FY-fl) {
		fm = fl
		goto fB
	}
	nK = 1
	Fn255(m, l3, fl, 4, nK, nK)
	a = m.M
	FZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	fm = FZ
fB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fm + 4
	F0 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(F0+fm))) = 1819047278
	goto a
fC:
	FW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	FX = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	Fn713(m, l0, FW, bQ+16, FX, l3)
	a = m.M
	goto a
fD:
	FV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Fn712(m, l0, FV, l2, l3)
	a = m.M
	goto a
fE:
	FU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Fn711(m, l0, FU, b+8|4, l3)
	a = m.M
	goto a
fF:
	FT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	Fn710(m, l0, FT, l2, l3)
	a = m.M
	goto a
fG:
	*(*int32)(unsafe.Add(a, uint32(cj))) = iE + 1
	goto A
fH:
	*(*int32)(unsafe.Add(a, uint32(cl))) = iN + 1
	goto B
fI:
	Sh = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Sh
	Si = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Si
	Sj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Sj
	Sk = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Sk
	fk = m.G1
	FR = m.G0
	G = FR - 32
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(G))) = fk + 475994
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = fk + 492800
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = b + 432
	nI = m.G2
	t8 = 32
	nJ = 8
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = base.I64_extend_i32_u(nI+28)<<(uint(t8)%64) | base.I64_extend_i32_u(G+nJ)
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = base.I64_extend_i32_u(nI+nJ)<<(uint(t8)%64) | base.I64_extend_i32_u(G)
	FS = m.G1
	Fn217(m, FS+3518, G+16, fk+494848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fJ:
	*(*int32)(unsafe.Add(a, uint32(cn))) = jG + 1
	goto C
fK:
	nH = m.G1
	FP = m.G0
	ag = FP - 32
	m.G0 = ag
	*(*int32)(unsafe.Add(a, uint32(ag)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = nH + 50868
	FQ = 1
	*(*uint16)(unsafe.Add(a, uint32(ag)+28)) = uint16(FQ)
	*(*int32)(unsafe.Add(a, uint32(ag)+24)) = nH + 495604
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = ag + 12
	Fn2772(m, ag+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	nG = m.G1
	FN = m.G0
	af = FN - 32
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = nG + 50868
	FO = 1
	*(*uint16)(unsafe.Add(a, uint32(af)+28)) = uint16(FO)
	*(*int32)(unsafe.Add(a, uint32(af)+24)) = nG + 495604
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = af + 12
	Fn2772(m, af+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	Ee = *(*int32)(unsafe.Add(a, uint32(c+28)))
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	Ef = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn571(m, b+432, Ee, N, Ef)
	a = m.M
	Eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if Eg != 1 {
		goto fM
	}
	RR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = RR
	RS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = RS
	RT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = RT
	RU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = RU
	Fn626(m, b+48, b+248)
	a = m.M
	goto d
c8:
	De = int32(*(*uint8)(unsafe.Add(a, uint32(c)+25)))
	if De != 0 {
		goto fN
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if lR == 0 {
		goto fO
	}
	Df = *(*int32)(unsafe.Add(a, uint32(c+16)))
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn583(m, b+432, Df, e0, lR)
	a = m.M
	Dg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if Dg == 0 {
		goto fP
	}
	Ra = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Ra
	Rb = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Rb
	Rc = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Rc
	Rd = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Rd
	Fn626(m, b+64, b+248)
	a = m.M
	goto b
c7:
	Fn587(m, b+248, l2)
	a = m.M
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Cf != 1 {
		goto fQ
	}
	QR = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = QR
	QS = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = QS
	QT = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = QT
	QU = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = QU
	Fn623(m, b+392, b+432)
	a = m.M
	QV = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Cg = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Cg
	*(*int64)(unsafe.Add(a, uint32(l0))) = QV
	goto a
c6:
	Fn588(m, b+248, l2)
	a = m.M
	Bk = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Bk != 1 {
		goto fR
	}
	Qp = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Qp
	Qq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Qq
	Qr = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Qr
	Qs = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Qs
	Fn623(m, b+392, b+432)
	a = m.M
	Qt = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Bl = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Bl
	*(*int64)(unsafe.Add(a, uint32(l0))) = Qt
	goto a
c5:
	cq = *(*int32)(unsafe.Add(a, uint32(l2)))
	kh = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	Al = m.G27
	if kh == Al {
		goto aN
	}
	Am = m.G27
	An = m.Env.PyType_IsSubtype(m, kh, Am)
	a = m.M
	if An != 0 {
		goto aN
	}
	Ao = m.G27
	bS = *(*int32)(unsafe.Add(a, uint32(Ao)))
	if 1073741823 < bS {
		goto O
	}
	Ap = m.G27
	*(*int32)(unsafe.Add(a, uint32(Ap))) = bS + 1
	if bS == 1073741823 {
		goto O
	}
	Aq = m.G27
	*(*int32)(unsafe.Add(a, uint32(Aq))) = bS
	if bS != 0 {
		goto O
	}
	Ar = m.G27
	m.Env.X_Py_Dealloc(m, Ar)
	a = m.M
O:
	ew = b + 248
	As = *(*int32)(unsafe.Add(a, uint32(c+8)))
	At = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Au = m.G0
	aM = Au - 16
	m.G0 = aM
	Av = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Aw = m.G15
	if cq == Aw {
		goto fS
	}
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ax&255 != 0 {
		goto fT
	}
	if Av != 0 {
		goto fU
	}
	ki = 0
fV:
	Fn594(m, l4+144, ki, As, At, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew))) = -1
aO:
	m.G0 = aM + 16
	Az = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Az == -1 {
		goto fW
	}
	AA = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = AA
	P7 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P7
	goto a
c4:
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	zg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	zh = int32(*(*uint8)(unsafe.Add(a, uint32(zg)+87)))
	if zh&32 != 0 {
		goto fX
	}
	zi = m.G14
	jJ = *(*int32)(unsafe.Add(a, uint32(zi)))
	if 1073741823 < jJ {
		goto fY
	}
	zj = m.G14
	*(*int32)(unsafe.Add(a, uint32(zj))) = jJ + 1
fY:
	el = b + 248
	zk = *(*int32)(unsafe.Add(a, uint32(c+8)))
	zl = *(*int32)(unsafe.Add(a, uint32(c+12)))
	zm = m.G0
	aK = zm - 16
	m.G0 = aK
	zn = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	zo = m.G15
	if E == zo {
		goto fZ
	}
	zp = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if zp&255 != 0 {
		goto f0
	}
	if zn != 0 {
		goto f1
	}
	jK = 0
f2:
	Fn594(m, l4+144, jK, zk, zl, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el))) = -1
aP:
	m.G0 = aK + 16
	zr = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if zr != -1 {
		goto f3
	}
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	zs = m.G14
	jN = *(*int32)(unsafe.Add(a, uint32(zs)))
	if 1073741823 < jN {
		goto a
	}
	zt = m.G14
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(zt))) = jO
	if jO != 0 {
		goto a
	}
	zu = m.G14
	m.Env.X_Py_Dealloc(m, zu)
	a = m.M
	goto a
c3:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	y0 = m.Env.PyIter_Check(m, w)
	a = m.M
	if 0 < y0 {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 15
	ej = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ej + 202508
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = ej + 43446
	y1 = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b + 392
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b + 479
	if y1 != 2 {
		goto f5
	}
	y2 = m.G1
	jv = y2 + 604884
f6:
	S = *(*int32)(unsafe.Add(a, uint32(jv)))
	jw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jw {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = jw + 1
f7:
	ek = b + 248
	y6 = m.G1
	jx = *(*int32)(unsafe.Add(a, uint32(l2)))
	y7 = m.G0
	aJ = y7 - 16
	m.G0 = aJ
	y8 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	y9 = m.G15
	if jx == y9 {
		goto f8
	}
	za = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if za&255 != 0 {
		goto f9
	}
	if y8 != 0 {
		goto ga
	}
	jy = 0
gb:
	Fn594(m, l4+144, jy, y6+52888, 9, jx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek))) = -1
aQ:
	m.G0 = aJ + 16
	zc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if zc != -1 {
		goto gc
	}
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	jB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jB {
		goto a
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jC
	if jC != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto a
c2:
	bR = *(*int32)(unsafe.Add(a, uint32(l2)))
	ja = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	yt = m.G23
	if ja == yt {
		goto aR
	}
	yu = m.G23
	yv = m.Env.PyType_IsSubtype(m, ja, yu)
	a = m.M
	if yv != 0 {
		goto aR
	}
	yw = m.G23
	jb = *(*int32)(unsafe.Add(a, uint32(yw)))
	if 1073741823 < jb {
		goto gd
	}
	yx = m.G23
	*(*int32)(unsafe.Add(a, uint32(yx))) = jb + 1
gd:
	ef = b + 248
	yy = *(*int32)(unsafe.Add(a, uint32(c+8)))
	yz = *(*int32)(unsafe.Add(a, uint32(c+12)))
	yA = m.G0
	aH = yA - 16
	m.G0 = aH
	yB = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	yC = m.G15
	if bR == yC {
		goto ge
	}
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if yD&255 != 0 {
		goto gf
	}
	if yB != 0 {
		goto gg
	}
	jc = 0
gh:
	Fn594(m, l4+144, jc, yy, yz, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ef))) = -1
aS:
	m.G0 = aH + 16
	yF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if yF != -1 {
		goto gi
	}
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	yG = m.G23
	jf = *(*int32)(unsafe.Add(a, uint32(yG)))
	if 1073741823 < jf {
		goto a
	}
	yH = m.G23
	jg = jf + -1
	*(*int32)(unsafe.Add(a, uint32(yH))) = jg
	if jg != 0 {
		goto a
	}
	yI = m.G23
	m.Env.X_Py_Dealloc(m, yI)
	a = m.M
	goto a
c1:
	aE = *(*int32)(unsafe.Add(a, uint32(l2)))
	iO = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	xW = m.G22
	if iO == xW {
		goto aT
	}
	xX = m.G22
	xY = m.Env.PyType_IsSubtype(m, iO, xX)
	a = m.M
	if xY != 0 {
		goto aT
	}
	xZ = m.G22
	iP = *(*int32)(unsafe.Add(a, uint32(xZ)))
	if 1073741823 < iP {
		goto gj
	}
	x0 = m.G22
	*(*int32)(unsafe.Add(a, uint32(x0))) = iP + 1
gj:
	eb = b + 248
	x1 = *(*int32)(unsafe.Add(a, uint32(c+8)))
	x2 = *(*int32)(unsafe.Add(a, uint32(c+12)))
	x3 = m.G0
	aF = x3 - 16
	m.G0 = aF
	x4 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	x5 = m.G15
	if aE == x5 {
		goto gk
	}
	x6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if x6&255 != 0 {
		goto gl
	}
	if x4 != 0 {
		goto gm
	}
	iQ = 0
gn:
	Fn594(m, l4+144, iQ, x1, x2, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eb))) = -1
aU:
	m.G0 = aF + 16
	x8 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if x8 != -1 {
		goto gp
	}
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	x9 = m.G22
	iT = *(*int32)(unsafe.Add(a, uint32(x9)))
	if 1073741823 < iT {
		goto a
	}
	ya = m.G22
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ya))) = iU
	if iU != 0 {
		goto a
	}
	yb = m.G22
	m.Env.X_Py_Dealloc(m, yb)
	a = m.M
	goto a
c0:
	Fn540(m, b+248, l2)
	a = m.M
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if xJ != 1 {
		goto gq
	}
	Py = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Py
	Pz = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Pz
	PA = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = PA
	PB = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = PB
	Fn623(m, b+392, b+432)
	a = m.M
	PC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	xK = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = xK
	*(*int64)(unsafe.Add(a, uint32(l0))) = PC
	goto a
cZ:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	xn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	xo = int32(*(*uint8)(unsafe.Add(a, uint32(xn)+87)))
	if xo&2 != 0 {
		goto gr
	}
	xp = m.G5
	ix = *(*int32)(unsafe.Add(a, uint32(xp)))
	if 1073741823 < ix {
		goto gs
	}
	xq = m.G5
	*(*int32)(unsafe.Add(a, uint32(xq))) = ix + 1
gs:
	d9 = b + 248
	xr = *(*int32)(unsafe.Add(a, uint32(c+8)))
	xs = *(*int32)(unsafe.Add(a, uint32(c+12)))
	xt = m.G0
	aC = xt - 16
	m.G0 = aC
	xu = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	xv = m.G15
	if i == xv {
		goto gt
	}
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if xw&255 != 0 {
		goto gu
	}
	if xu != 0 {
		goto gv
	}
	iy = 0
gw:
	Fn594(m, l4+144, iy, xr, xs, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d9))) = -1
aV:
	m.G0 = aC + 16
	xy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if xy != -1 {
		goto gx
	}
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	xz = m.G5
	iB = *(*int32)(unsafe.Add(a, uint32(xz)))
	if 1073741823 < iB {
		goto a
	}
	xA = m.G5
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(xA))) = iC
	if iC != 0 {
		goto a
	}
	xB = m.G5
	m.Env.X_Py_Dealloc(m, xB)
	a = m.M
	goto a
cY:
	d6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	xb = Fn340(m, d6)
	a = m.M
	if xb != 0 {
		goto fF
	}
	xc = m.G0
	n = xc - 80
	m.G0 = n
	Fn450(m, n+8)
	a = m.M
	xd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if xd != 1 {
		goto gy
	}
	Ps = *(*int64)(unsafe.Add(a, uint32(n)+40))
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = Ps
	Pt = *(*int64)(unsafe.Add(a, uint32(n)+32))
	*(*int64)(unsafe.Add(a, uint32(n)+64)) = Pt
	Pu = *(*int64)(unsafe.Add(a, uint32(n)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+56)) = Pu
	Pv = *(*int64)(unsafe.Add(a, uint32(n)+16))
	*(*int64)(unsafe.Add(a, uint32(n)+48)) = Pv
	d7 = m.G1
	Fn223(m, d7+206064, 33, n+48, d7+525636, d7+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	Fn539(m, b+248, l2)
	a = m.M
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if w0 != 1 {
		goto gz
	}
	d5 = b + 432
	w1 = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(l2)))
	w2 = m.G0
	aA = w2 - 16
	m.G0 = aA
	w3 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	w4 = m.G15
	if il == w4 {
		goto gA
	}
	w5 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if w5&255 != 0 {
		goto gB
	}
	if w3 != 0 {
		goto gC
	}
	im = 0
gD:
	Fn594(m, l4+144, im, w1+52871, 4, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d5))) = -1
aW:
	m.G0 = aA + 16
	w7 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if w7 == -1 {
		goto gE
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w8
	Pr = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pr
	Fn637(m, b+248)
	a = m.M
	goto a
cW:
	d3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn385(m, b+8, d3)
	a = m.M
	wR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if wR != 1 {
		goto fE
	}
	d4 = b + 248
	wS = m.G1
	wT = m.G0
	az = wT - 16
	m.G0 = az
	wU = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	wV = m.G15
	if d3 == wV {
		goto gF
	}
	wW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if wW&255 != 0 {
		goto gG
	}
	if wU != 0 {
		goto gH
	}
	ii = 0
gI:
	Fn594(m, l4+144, ii, wS+52862, 9, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4))) = -1
aX:
	m.G0 = az + 16
	wY = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if wY != -1 {
		goto gJ
	}
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	Fn538(m, b+8)
	a = m.M
	goto a
cV:
	d0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	wF = Fn338(m, d0)
	a = m.M
	if wF != 0 {
		goto fD
	}
	wG = m.G0
	l = wG - 80
	m.G0 = l
	Fn450(m, l+8)
	a = m.M
	wH = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if wH != 1 {
		goto gK
	}
	Pl = *(*int64)(unsafe.Add(a, uint32(l)+40))
	*(*int64)(unsafe.Add(a, uint32(l)+72)) = Pl
	Pm = *(*int64)(unsafe.Add(a, uint32(l)+32))
	*(*int64)(unsafe.Add(a, uint32(l)+64)) = Pm
	Pn = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l)+56)) = Pn
	Po = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+48)) = Po
	d1 = m.G1
	Fn223(m, d1+206064, 33, l+48, d1+525636, d1+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	bQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	wn = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	wo = int32(*(*uint8)(unsafe.Add(a, uint32(wn)+87)))
	if wo&8 != 0 {
		goto fC
	}
	wp = m.G25
	h1 = *(*int32)(unsafe.Add(a, uint32(wp)))
	if 1073741823 < h1 {
		goto gL
	}
	wq = m.G25
	*(*int32)(unsafe.Add(a, uint32(wq))) = h1 + 1
gL:
	dZ = b + 248
	wr = m.G1
	ws = m.G0
	ax = ws - 16
	m.G0 = ax
	wt = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	wu = m.G15
	if bQ == wu {
		goto gM
	}
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if wv&255 != 0 {
		goto gN
	}
	if wt != 0 {
		goto gO
	}
	h2 = 0
gP:
	Fn594(m, l4+144, h2, wr+461677, 5, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ))) = -1
aY:
	m.G0 = ax + 16
	wx = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if wx != -1 {
		goto gQ
	}
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	wy = m.G25
	h5 = *(*int32)(unsafe.Add(a, uint32(wy)))
	if 1073741823 < h5 {
		goto a
	}
	wz = m.G25
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(wz))) = h6
	if h6 != 0 {
		goto a
	}
	wA = m.G25
	m.Env.X_Py_Dealloc(m, wA)
	a = m.M
	goto a
cT:
	ch = *(*int32)(unsafe.Add(a, uint32(l2)))
	v3 = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(v3)+87)))
	if v4&16 != 0 {
		goto gR
	}
	v5 = m.G6
	hT = *(*int32)(unsafe.Add(a, uint32(v5)))
	if 1073741823 < hT {
		goto gS
	}
	v6 = m.G6
	*(*int32)(unsafe.Add(a, uint32(v6))) = hT + 1
gS:
	dY = b + 248
	v7 = m.G1
	v8 = m.G0
	aw = v8 - 16
	m.G0 = aw
	v9 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	wa = m.G15
	if ch == wa {
		goto gT
	}
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if wb&255 != 0 {
		goto gU
	}
	if v9 != 0 {
		goto gV
	}
	hU = 0
gW:
	Fn594(m, l4+144, hU, v7+52851, 3, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY))) = -1
aZ:
	m.G0 = aw + 16
	wd = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if wd != -1 {
		goto gX
	}
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	we = m.G6
	hX = *(*int32)(unsafe.Add(a, uint32(we)))
	if 1073741823 < hX {
		goto a
	}
	wf = m.G6
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(wf))) = hY
	if hY != 0 {
		goto a
	}
	wg = m.G6
	m.Env.X_Py_Dealloc(m, wg)
	a = m.M
	goto a
cS:
	hL = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	dW = *(*int32)(unsafe.Add(a, uint32(l2)))
	bi = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	hM = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hM {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = hM + 1
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bi
	vT = Fn535(m, hL, l2, b+248, 7)
	a = m.M
	if vT&255 != 2 {
		hN = 0
		goto gZ
	}
	vU = Fn319(m, hL, l2)
	a = m.M
	hN = base.B2i32(vU&255 != 7)
gZ:
	hO = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hO {
		goto a0
	}
	hP = hO + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hP
	if hP != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a0:
	if hN != 0 {
		goto g0
	}
	Fn698(m, l0, 7, l2, l3, l4)
	a = m.M
	goto a
cR:
	hD = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	dU = *(*int32)(unsafe.Add(a, uint32(l2)))
	bh = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hE {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = hE + 1
g1:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bh
	vJ = Fn535(m, hD, l2, b+248, 6)
	a = m.M
	if vJ&255 != 2 {
		hF = 0
		goto g2
	}
	vK = Fn319(m, hD, l2)
	a = m.M
	hF = base.B2i32(vK&255 != 6)
g2:
	hG = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hG {
		goto a1
	}
	hH = hG + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hH
	if hH != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a1:
	if hF != 0 {
		goto g3
	}
	Fn698(m, l0, 6, l2, l3, l4)
	a = m.M
	goto a
cQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn353(m, b+248, dQ)
	a = m.M
	Pe = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Pe != 1 {
		goto g4
	}
	dR = b + 432
	vv = m.G1
	vw = m.G0
	at = vw - 16
	m.G0 = at
	vx = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	vy = m.G15
	if dQ == vy {
		goto g5
	}
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if vz&255 != 0 {
		goto g6
	}
	if vx != 0 {
		goto g7
	}
	hy = 0
g8:
	Fn594(m, l4+144, hy, vv+203292, 5, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR))) = -1
a2:
	m.G0 = at + 16
	vB = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if vB == -1 {
		goto g9
	}
	vC = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vC
	Pf = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pf
	Fn633(m, b+248)
	a = m.M
	goto a
cP:
	dK = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn314(m, b+248, dK)
	a = m.M
	vd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+248)))
	if vd != 1 {
		goto ha
	}
	dL = b + 432
	ve = m.G1
	vf = m.G0
	as = vf - 16
	m.G0 = as
	vg = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	vh = m.G15
	if dK == vh {
		goto hb
	}
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if vi&255 != 0 {
		goto hc
	}
	if vg != 0 {
		goto hd
	}
	hq = 0
he:
	Fn594(m, l4+144, hq, ve+205062, 4, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL))) = -1
a3:
	m.G0 = as + 16
	vk = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if vk == -1 {
		goto hf
	}
	vl = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vl
	Pd = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pd
	Fn335(m, b+248)
	a = m.M
	goto a
cO:
	dI = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn346(m, b+248, dI)
	a = m.M
	Pb = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Pb != 1 {
		goto hg
	}
	dJ = b + 432
	u3 = m.G1
	u4 = m.G0
	ar = u4 - 16
	m.G0 = ar
	u5 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	u6 = m.G15
	if dI == u6 {
		goto hh
	}
	u7 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if u7&255 != 0 {
		goto hi
	}
	if u5 != 0 {
		goto hj
	}
	hn = 0
hk:
	Fn594(m, l4+144, hn, u3+203457, 3, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ))) = -1
a4:
	m.G0 = ar + 16
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if u9 != -1 {
		goto hl
	}
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	Fn348(m, b+248)
	a = m.M
	goto a
cN:
	uX = *(*int32)(unsafe.Add(a, uint32(l2)))
	uY = m.G15
	if uX == uY {
		goto hm
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Fn693(m, l0, uZ+8, l2, l3, l4)
	a = m.M
	goto a
cM:
	dE = *(*int32)(unsafe.Add(a, uint32(l2)))
	uO = m.G15
	if dE == uO {
		goto fA
	}
	dF = b + 248
	uP = m.G1
	uQ = m.G0
	aq = uQ - 16
	m.G0 = aq
	uR = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	uS = m.G15
	if dE == uS {
		goto hn
	}
	uT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if uT&255 != 0 {
		goto ho
	}
	if uR != 0 {
		goto hp
	}
	hj = 0
hq:
	Fn594(m, l4+144, hj, uP+203212, 4, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF))) = -1
a5:
	m.G0 = aq + 16
	uV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if uV == -1 {
		goto hr
	}
	uW = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uW
	Pa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pa
	goto a
cL:
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if uB == 1 {
		goto n
	}
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+200)))
	if he == 2 {
		goto hs
	}
	hf = he
ht:
	if hf&1 == 0 {
		goto n
	}
	uD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uE = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn533(m, b+104, uD, uE)
	a = m.M
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+104)))
	if uF != 1 {
		goto hu
	}
	O1 = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O1
	O2 = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = O2
	O3 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O3
	O4 = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O4
	Fn626(m, b+392, b+248)
	a = m.M
	goto g
cK:
	uA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g3 = uA + 64
	goto z
cJ:
	Fn691(m, b+248, c+8, l2, l4, l3)
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if uy == -1 {
		goto hv
	}
	uz = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uz
	O0 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O0
	goto a
cI:
	Fn531(m, b+432, c+4, l2, l4)
	a = m.M
	uq = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if uq != 1 {
		goto hw
	}
	OR = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = OR
	OS = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = OS
	OT = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = OT
	OU = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = OU
	ur = *(*int32)(unsafe.Add(a, uint32(c)+20))
	us = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Fn530(m, b+248, b+64, ur, us, l4)
	a = m.M
	ut = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ut == 0 {
		goto hx
	}
	OV = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = OV
	OW = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = OW
	OX = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = OX
	OY = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = OY
	Fn623(m, b+232, b+392)
	a = m.M
	uu = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = uu
	OZ = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = OZ
	goto a
dv:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
du:
	un = *(*int32)(unsafe.Add(a, uint32(b)+440))
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+436)))
	if uo != 0 {
		goto hy
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if cg == 0 {
		goto fz
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	be = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if be == 0 {
		goto x
	}
	ha = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741824 <= ha {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = ha + 1
	goto x
hy:
	up = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hb = 0
	dx = hb
	dy = hb
	dz = up
	goto l
hx:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
hw:
	uv = *(*int32)(unsafe.Add(a, uint32(b)+440))
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+436)))
	if uw != 0 {
		goto hz
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c+28)))
	bO = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	bf = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if bf == 0 {
		goto y
	}
	hc = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741824 <= hc {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = hc + 1
	goto y
hz:
	ux = *(*int32)(unsafe.Add(a, uint32(c)+36))
	hd = 0
	du = hd
	dv = hd
	dw = ux
	goto m
hv:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
hs:
	hf = uC
	goto ht
hu:
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+105)))
	if uG != 1 {
		goto n
	}
	Fn451(m, b+248, l2)
	a = m.M
	uH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if uH == 1 {
		O5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = O5
		O6 = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = O6
		O7 = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = O7
		O8 = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = O8
		Fn626(m, b+392, b+432)
		a = m.M
		goto g
	}
	bP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if bP == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bP
	dD = b + 392
	uI = m.G0
	bg = uI - 16
	m.G0 = bg
	uJ = *(*int32)(unsafe.Add(a, uint32(l4)+204))
	hg = *(*int32)(unsafe.Add(a, uint32(b+248)))
	uK = *(*int32)(unsafe.Add(a, uint32(hg)+72))
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = uK
	uL = *(*int32)(unsafe.Add(a, uint32(hg)+64))
	Fn621(m, bg+4, uL+8, l2, l3, l4)
	a = m.M
	uM = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if uM == -1 {
		goto hA
	}
	uN = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	*(*int32)(unsafe.Add(a, uint32(dD)+8)) = uN
	O9 = *(*int64)(unsafe.Add(a, uint32(bg)+4))
	*(*int64)(unsafe.Add(a, uint32(dD))) = O9
hB:
	*(*int32)(unsafe.Add(a, uint32(l4)+204)) = uJ
	m.G0 = bg + 16
	hh = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hh {
		goto g
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = hi
	if hi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto g
hA:
	*(*int32)(unsafe.Add(a, uint32(dD))) = -1
	goto hB
hn:
	*(*int32)(unsafe.Add(a, uint32(dF))) = -1
	goto a5
ho:
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = 40
	hk = m.G1
	*(*int32)(unsafe.Add(a, uint32(aq))) = hk + 54873
	uU = m.G2
	hl = 8
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = base.I64_extend_i32_u(uU+hl)<<32 | base.I64_extend_i32_u(aq)
	Fn214(m, dF, hk+3861, aq+hl)
	a = m.M
	goto a5
hp:
	hj = l4 + 212
	goto hq
hr:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
hm:
	u0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	dG = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(u0-dG) {
		dH = dG
		goto hC
	}
	hm = 1
	Fn255(m, l3, dG, 4, hm, hm)
	a = m.M
	u1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dH = u1
hC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dH + 4
	u2 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(u2+dH))) = 1819047278
	goto a
hl:
	vc = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vc
	Pc = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pc
	Fn348(m, b+248)
	a = m.M
	goto a
hg:
	va = *(*int32)(unsafe.Add(a, uint32(b)+260))
	vb = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn695(m, l0, b+256, l3)
	a = m.M
	if vb < 1 {
		goto a
	}
	m.Env.Free(m, va)
	a = m.M
	goto a
hh:
	*(*int32)(unsafe.Add(a, uint32(dJ))) = -1
	goto a4
hi:
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = 40
	ho = m.G1
	*(*int32)(unsafe.Add(a, uint32(ar))) = ho + 54873
	u8 = m.G2
	hp = 8
	*(*int64)(unsafe.Add(a, uint32(ar)+8)) = base.I64_extend_i32_u(u8+hp)<<32 | base.I64_extend_i32_u(ar)
	Fn214(m, dJ, ho+3861, ar+hp)
	a = m.M
	goto a4
hj:
	hn = l4 + 212
	goto hk
hf:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto ad
ha:
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+249)))
	if vm != 0 {
		goto hD
	}
	vn = *(*int32)(unsafe.Add(a, uint32(l3)))
	dM = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 4 < uint32(vn-dM) {
		dN = dM
		goto hE
	}
	ht = 1
	Fn255(m, l3, dM, 5, ht, ht)
	a = m.M
	vo = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dN = vo
hE:
	vp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hu = vp + dN
	hv = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(hu))) = vq
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(hv)+uint32(_consts[10]))))
	*(*uint8)(unsafe.Add(a, uint32(hu)+4)) = uint8(vr)
	hx = dN + 5
hF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = hx
	goto ad
hb:
	*(*int32)(unsafe.Add(a, uint32(dL))) = -1
	goto a3
hc:
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 40
	hr = m.G1
	*(*int32)(unsafe.Add(a, uint32(as))) = hr + 54873
	vj = m.G2
	hs = 8
	*(*int64)(unsafe.Add(a, uint32(as)+8)) = base.I64_extend_i32_u(vj+hs)<<32 | base.I64_extend_i32_u(as)
	Fn214(m, dL, hr+3861, as+hs)
	a = m.M
	goto a3
hd:
	hq = l4 + 212
	goto he
hD:
	vs = *(*int32)(unsafe.Add(a, uint32(l3)))
	dO = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(vs-dO) {
		dP = dO
		goto hG
	}
	hw = 1
	Fn255(m, l3, dO, 4, hw, hw)
	a = m.M
	vt = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dP = vt
hG:
	vu = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(vu+dP))) = 1702195828
	hx = dP + 4
	goto hF
g9:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto ae
g4:
	cf = *(*float64)(unsafe.Add(a, uint32(b)+256))
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if base.F64_ne(cf, cf) != 0 {
		goto hH
	}
	if base.F64_eq(base.F64_abs(cf), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto hI
	}
a6:
	Fn762(m, l0, l3, cf)
	a = m.M
t:
	goto ae
g5:
	*(*int32)(unsafe.Add(a, uint32(dR))) = -1
	goto a2
g6:
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 40
	hz = m.G1
	*(*int32)(unsafe.Add(a, uint32(at))) = hz + 54873
	vA = m.G2
	hA = 8
	*(*int64)(unsafe.Add(a, uint32(at)+8)) = base.I64_extend_i32_u(vA+hA)<<32 | base.I64_extend_i32_u(at)
	Fn214(m, dR, hz+3861, at+hA)
	a = m.M
	goto a2
g7:
	hy = l4 + 212
	goto g8
a7:
	vG = *(*int32)(unsafe.Add(a, uint32(l3)))
	dS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(vG-dS) {
		dT = dS
		goto hJ
	}
	hC = 1
	Fn255(m, l3, dS, 4, hC, hC)
	a = m.M
	vH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	dT = vH
hJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = dT + 4
	vI = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(vI+dT))) = 1819047278
	goto t
hK:
	if -1 < base.I64_reinterpret_f64(cf) {
		goto hL
	}
	vE = m.G1
	Fn718(m, l0, l3, vE+42092, 9)
	a = m.M
	goto t
hM:
	vD = m.G1
	Fn718(m, l0, l3, vD+75225, 3)
	a = m.M
	goto t
hI:
	switch hB & 255 {
	default:
		goto a7
	case 1:
		goto a6
	case 2:
		goto hK
	}
hH:
	switch hB & 255 {
	default:
		goto a7
	case 1:
		goto a6
	case 2:
		goto hM
	}
hL:
	vF = m.G1
	Fn718(m, l0, l3, vF+42101, 8)
	a = m.M
	goto t
g3:
	dV = b + 248
	vL = m.G1
	vM = m.G0
	au = vM - 16
	m.G0 = au
	vN = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	vO = m.G15
	if dU == vO {
		goto hN
	}
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if vP&255 != 0 {
		goto hO
	}
	if vN != 0 {
		goto hP
	}
	hI = 0
hQ:
	Fn594(m, l4+144, hI, vL+203044, 7, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV))) = -1
a8:
	m.G0 = au + 16
	vR = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if vR == -1 {
		goto hR
	}
	vS = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = vS
	Pg = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pg
	goto a
hN:
	*(*int32)(unsafe.Add(a, uint32(dV))) = -1
	goto a8
hO:
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = 40
	hJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(au))) = hJ + 54873
	vQ = m.G2
	hK = 8
	*(*int64)(unsafe.Add(a, uint32(au)+8)) = base.I64_extend_i32_u(vQ+hK)<<32 | base.I64_extend_i32_u(au)
	Fn214(m, dV, hJ+3861, au+hK)
	a = m.M
	goto a8
hP:
	hI = l4 + 212
	goto hQ
hR:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
g0:
	dX = b + 248
	vV = m.G1
	vW = m.G0
	av = vW - 16
	m.G0 = av
	vX = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	vY = m.G15
	if dW == vY {
		goto hS
	}
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if vZ&255 != 0 {
		goto hT
	}
	if vX != 0 {
		goto hU
	}
	hQ = 0
hV:
	Fn594(m, l4+144, hQ, vV+52843, 8, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX))) = -1
a9:
	m.G0 = av + 16
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if v1 == -1 {
		goto hW
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v2
	Ph = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ph
	goto a
hS:
	*(*int32)(unsafe.Add(a, uint32(dX))) = -1
	goto a9
hT:
	*(*int32)(unsafe.Add(a, uint32(av)+4)) = 40
	hR = m.G1
	*(*int32)(unsafe.Add(a, uint32(av))) = hR + 54873
	v0 = m.G2
	hS = 8
	*(*int64)(unsafe.Add(a, uint32(av)+8)) = base.I64_extend_i32_u(v0+hS)<<32 | base.I64_extend_i32_u(av)
	Fn214(m, dX, hR+3861, av+hS)
	a = m.M
	goto a9
hU:
	hQ = l4 + 212
	goto hV
hW:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
gX:
	wj = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = wj
	Pj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pj
	wk = m.G6
	hZ = *(*int32)(unsafe.Add(a, uint32(wk)))
	if 1073741823 < hZ {
		goto a
	}
	wl = m.G6
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(wl))) = h0
	if h0 != 0 {
		goto a
	}
	wm = m.G6
	m.Env.X_Py_Dealloc(m, wm)
	a = m.M
	goto a
gR:
	Fn699(m, b+248, l3, ch)
	a = m.M
	wh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if wh == -1 {
		goto hX
	}
	wi = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = wi
	Pi = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pi
	goto a
gT:
	*(*int32)(unsafe.Add(a, uint32(dY))) = -1
	goto aZ
gU:
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = 40
	hV = m.G1
	*(*int32)(unsafe.Add(a, uint32(aw))) = hV + 54873
	wc = m.G2
	hW = 8
	*(*int64)(unsafe.Add(a, uint32(aw)+8)) = base.I64_extend_i32_u(wc+hW)<<32 | base.I64_extend_i32_u(aw)
	Fn214(m, dY, hV+3861, aw+hW)
	a = m.M
	goto aZ
gV:
	hU = l4 + 212
	goto gW
hX:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
gM:
	*(*int32)(unsafe.Add(a, uint32(dZ))) = -1
	goto aY
gN:
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = 40
	h3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(ax))) = h3 + 54873
	ww = m.G2
	h4 = 8
	*(*int64)(unsafe.Add(a, uint32(ax)+8)) = base.I64_extend_i32_u(ww+h4)<<32 | base.I64_extend_i32_u(ax)
	Fn214(m, dZ, h3+3861, ax+h4)
	a = m.M
	goto aY
gO:
	h2 = l4 + 212
	goto gP
gQ:
	wB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = wB
	Pk = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pk
	wC = m.G25
	h7 = *(*int32)(unsafe.Add(a, uint32(wC)))
	if 1073741823 < h7 {
		goto a
	}
	wD = m.G25
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(wD))) = h8
	if h8 != 0 {
		goto a
	}
	wE = m.G25
	m.Env.X_Py_Dealloc(m, wE)
	a = m.M
	goto a
ba:
	d2 = b + 248
	wJ = m.G1
	wK = m.G0
	ay = wK - 16
	m.G0 = ay
	wL = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	wM = m.G15
	if d0 == wM {
		goto hY
	}
	wN = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if wN&255 != 0 {
		goto hZ
	}
	if wL != 0 {
		goto h0
	}
	ia = 0
h1:
	Fn594(m, l4+144, ia, wJ+52854, 8, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2))) = -1
bb:
	m.G0 = ay + 16
	wP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if wP != -1 {
		goto h2
	}
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < id {
		goto a
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ie
	if ie != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto a
h3:
	Q = *(*int32)(unsafe.Add(a, uint32(wI)+4))
	h9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < h9 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = h9 + 1
	goto ba
gK:
	wI = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.G0 = l + 80
	goto h3
hY:
	*(*int32)(unsafe.Add(a, uint32(d2))) = -1
	goto bb
hZ:
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = 40
	ib = m.G1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ib + 54873
	wO = m.G2
	ic = 8
	*(*int64)(unsafe.Add(a, uint32(ay)+8)) = base.I64_extend_i32_u(wO+ic)<<32 | base.I64_extend_i32_u(ay)
	Fn214(m, d2, ib+3861, ay+ic)
	a = m.M
	goto bb
h0:
	ia = l4 + 212
	goto h1
h2:
	wQ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = wQ
	Pp = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pp
	ig = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ig {
		goto a
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ih
	if ih != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto a
gF:
	*(*int32)(unsafe.Add(a, uint32(d4))) = -1
	goto aX
gG:
	*(*int32)(unsafe.Add(a, uint32(az)+4)) = 40
	ij = m.G1
	*(*int32)(unsafe.Add(a, uint32(az))) = ij + 54873
	wX = m.G2
	ik = 8
	*(*int64)(unsafe.Add(a, uint32(az)+8)) = base.I64_extend_i32_u(wX+ik)<<32 | base.I64_extend_i32_u(az)
	Fn214(m, d4, ij+3861, az+ik)
	a = m.M
	goto aX
gH:
	ii = l4 + 212
	goto gI
gJ:
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = wZ
	Pq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pq
	Fn538(m, b+8)
	a = m.M
	goto a
gE:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto af
gz:
	w9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	xa = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn700(m, l0, w9, xa, l3)
	a = m.M
	goto af
gA:
	*(*int32)(unsafe.Add(a, uint32(d5))) = -1
	goto aW
gB:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = 40
	in = m.G1
	*(*int32)(unsafe.Add(a, uint32(aA))) = in + 54873
	w6 = m.G2
	io = 8
	*(*int64)(unsafe.Add(a, uint32(aA)+8)) = base.I64_extend_i32_u(w6+io)<<32 | base.I64_extend_i32_u(aA)
	Fn214(m, d5, in+3861, aA+io)
	a = m.M
	goto aW
gC:
	im = l4 + 212
	goto gD
bc:
	d8 = b + 248
	xf = m.G1
	xg = m.G0
	aB = xg - 16
	m.G0 = aB
	xh = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	xi = m.G15
	if d6 == xi {
		goto h4
	}
	xj = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if xj&255 != 0 {
		goto h5
	}
	if xh != 0 {
		goto h6
	}
	iq = 0
h7:
	Fn594(m, l4+144, iq, xf+51170, 4, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8))) = -1
bd:
	m.G0 = aB + 16
	xl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if xl != -1 {
		goto h8
	}
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < it {
		goto a
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iu
	if iu != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
h9:
	R = *(*int32)(unsafe.Add(a, uint32(xe)+8))
	ip = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ip {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ip + 1
	goto bc
gy:
	xe = *(*int32)(unsafe.Add(a, uint32(n)+12))
	m.G0 = n + 80
	goto h9
h4:
	*(*int32)(unsafe.Add(a, uint32(d8))) = -1
	goto bd
h5:
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = 40
	ir = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB))) = ir + 54873
	xk = m.G2
	is = 8
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = base.I64_extend_i32_u(xk+is)<<32 | base.I64_extend_i32_u(aB)
	Fn214(m, d8, ir+3861, aB+is)
	a = m.M
	goto bd
h6:
	iq = l4 + 212
	goto h7
h8:
	xm = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = xm
	Pw = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Pw
	iv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iv {
		goto a
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iw
	if iw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
gx:
	xF = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = xF
	Px = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Px
	xG = m.G5
	iF = *(*int32)(unsafe.Add(a, uint32(xG)))
	if 1073741823 < iF {
		goto a
	}
	xH = m.G5
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(xH))) = iG
	if iG != 0 {
		goto a
	}
	xI = m.G5
	m.Env.X_Py_Dealloc(m, xI)
	a = m.M
	goto a
gr:
	xC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Fn701(m, b+248, l3, 1, xC)
	a = m.M
	tP = *(*int64)(unsafe.Add(a, uint32(b)+252))
	iD = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if iD == -1 {
		goto ia
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tP
	*(*int32)(unsafe.Add(a, uint32(l0))) = iD
	goto a
gt:
	*(*int32)(unsafe.Add(a, uint32(d9))) = -1
	goto aV
gu:
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = 40
	iz = m.G1
	*(*int32)(unsafe.Add(a, uint32(aC))) = iz + 54873
	xx = m.G2
	iA = 8
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = base.I64_extend_i32_u(xx+iA)<<32 | base.I64_extend_i32_u(aC)
	Fn214(m, d9, iz+3861, aC+iA)
	a = m.M
	goto aV
gv:
	iy = l4 + 212
	goto gw
ia:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tP
	xD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ci = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	xE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if cj == 0 {
		goto A
	}
	iE = *(*int32)(unsafe.Add(a, uint32(cj)))
	if iE < 1073741824 {
		goto fG
	}
	goto A
gq:
	xL = *(*int32)(unsafe.Add(a, uint32(b)+256))
	if xL == 2 {
		goto ib
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Fn701(m, b+248, l3, 1, iH)
	a = m.M
	tQ = *(*int64)(unsafe.Add(a, uint32(b)+252))
	iI = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if iI != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tQ
		*(*int32)(unsafe.Add(a, uint32(l0))) = iI
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = tQ
	xV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ck = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	cl = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if cl == 0 {
		goto B
	}
	iN = *(*int32)(unsafe.Add(a, uint32(cl)))
	if iN < 1073741824 {
		goto fH
	}
	goto B
ib:
	ea = b + 248
	xM = *(*int32)(unsafe.Add(a, uint32(c+8)))
	xN = *(*int32)(unsafe.Add(a, uint32(c+12)))
	iJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	xO = m.G0
	aD = xO - 16
	m.G0 = aD
	xP = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	xQ = m.G15
	if iJ == xQ {
		goto ic
	}
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if xR&255 != 0 {
		goto id
	}
	if xP != 0 {
		goto ie
	}
	iK = 0
ig:
	Fn594(m, l4+144, iK, xM, xN, iJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea))) = -1
be:
	m.G0 = aD + 16
	xT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if xT == -1 {
		goto ih
	}
	xU = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = xU
	PD = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = PD
	goto a
ic:
	*(*int32)(unsafe.Add(a, uint32(ea))) = -1
	goto be
id:
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = 40
	iL = m.G1
	*(*int32)(unsafe.Add(a, uint32(aD))) = iL + 54873
	xS = m.G2
	iM = 8
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = base.I64_extend_i32_u(xS+iM)<<32 | base.I64_extend_i32_u(aD)
	Fn214(m, ea, iL+3861, aD+iM)
	a = m.M
	goto be
ie:
	iK = l4 + 212
	goto ig
ih:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
gp:
	yp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yp
	PK = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = PK
	yq = m.G22
	i8 = *(*int32)(unsafe.Add(a, uint32(yq)))
	if 1073741823 < i8 {
		goto a
	}
	yr = m.G22
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(yr))) = i9
	if i9 != 0 {
		goto a
	}
	ys = m.G22
	m.Env.X_Py_Dealloc(m, ys)
	a = m.M
	goto a
aT:
	yc = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	Fn701(m, b+248, l3, 1, yc)
	a = m.M
	tR = *(*int64)(unsafe.Add(a, uint32(b)+252))
	iV = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if iV == -1 {
		goto ii
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tR
	*(*int32)(unsafe.Add(a, uint32(l0))) = iV
	goto a
gk:
	*(*int32)(unsafe.Add(a, uint32(eb))) = -1
	goto aU
gl:
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = 40
	iR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iR + 54873
	x7 = m.G2
	iS = 8
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = base.I64_extend_i32_u(x7+iS)<<32 | base.I64_extend_i32_u(aF)
	Fn214(m, eb, iR+3861, aF+iS)
	a = m.M
	goto aU
gm:
	iQ = l4 + 212
	goto gn
ii:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = tR
	yd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < iW {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = iW + 1
ij:
	aG = Fn365(m, aE)
	a = m.M
P:
	Fn297(m, b+248, aG)
	a = m.M
	ye = *(*int32)(unsafe.Add(a, uint32(b)+248))
	switch ye {
	case 0:
		goto ik
	default:
	case 2:
		goto il
	}
	PE = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = PE
	PF = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = PF
	PG = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = PG
	PH = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = PH
	ec = m.G1
	yf = m.G0
	C = yf - 32
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(C))) = ec + 206343
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = ec + 525636
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = b + 432
	iX = m.G2
	tS = 32
	iY = 8
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = base.I64_extend_i32_u(iX+28)<<(uint(tS)%64) | base.I64_extend_i32_u(C+iY)
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = base.I64_extend_i32_u(iX+iY)<<(uint(tS)%64) | base.I64_extend_i32_u(C)
	yg = m.G1
	Fn217(m, yg+3518, C+16, ec+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
im:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i6 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < i6 {
		goto P
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = i7
	if i7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
	goto P
il:
	i4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < i4 {
		goto bf
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = i5
	if i5 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bf:
	PJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = PJ
	Fn703(m, l0, b+248)
	a = m.M
	goto a
ik:
	yh = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = yh
	yi = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if yi != 1 {
		iZ = yd
		goto in
	}
	yj = m.G1
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(yj)+uint32(_consts[11]))))
	if yk == 3 {
		goto io
	}
	Fn406(m)
	a = m.M
io:
	yl = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[12])))
	iZ = ym
in:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = iZ + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 64
	Fn702(m, b+432, b+392, b+248)
	a = m.M
	yn = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if yn == -1 {
		goto im
	}
	yo = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yo
	PI = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = PI
	ed = *(*int32)(unsafe.Add(a, uint32(b)+64))
	i0 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < i0 {
		goto bg
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = i1
	if i1 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
bg:
	i2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < i2 {
		goto a
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = i3
	if i3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	goto a
gi:
	yW = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yW
	PR = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = PR
	yX = m.G23
	jt = *(*int32)(unsafe.Add(a, uint32(yX)))
	if 1073741823 < jt {
		goto a
	}
	yY = m.G23
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(yY))) = ju
	if ju != 0 {
		goto a
	}
	yZ = m.G23
	m.Env.X_Py_Dealloc(m, yZ)
	a = m.M
	goto a
aR:
	yJ = *(*int32)(unsafe.Add(a, uint32(bR)+12))
	Fn701(m, b+248, l3, 1, yJ)
	a = m.M
	tT = *(*int64)(unsafe.Add(a, uint32(b)+252))
	jh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if jh == -1 {
		goto ip
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tT
	*(*int32)(unsafe.Add(a, uint32(l0))) = jh
	goto a
ge:
	*(*int32)(unsafe.Add(a, uint32(ef))) = -1
	goto aS
gf:
	*(*int32)(unsafe.Add(a, uint32(aH)+4)) = 40
	jd = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jd + 54873
	yE = m.G2
	je = 8
	*(*int64)(unsafe.Add(a, uint32(aH)+8)) = base.I64_extend_i32_u(yE+je)<<32 | base.I64_extend_i32_u(aH)
	Fn214(m, ef, jd+3861, aH+je)
	a = m.M
	goto aS
gg:
	jc = l4 + 212
	goto gh
ip:
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = tT
	yK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aI = Fn370(m, bR)
	a = m.M
Q:
	Fn297(m, b+248, aI)
	a = m.M
	yL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	switch yL {
	case 0:
		goto iq
	default:
	case 2:
		goto ir
	}
	PL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = PL
	PM = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = PM
	PN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = PN
	PO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = PO
	eg = m.G1
	yM = m.G0
	D = yM - 32
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(D))) = eg + 206377
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = eg + 525636
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = b + 432
	ji = m.G2
	tU = 32
	jj = 8
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = base.I64_extend_i32_u(ji+28)<<(uint(tU)%64) | base.I64_extend_i32_u(D+jj)
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = base.I64_extend_i32_u(ji+jj)<<(uint(tU)%64) | base.I64_extend_i32_u(D)
	yN = m.G1
	Fn217(m, yN+3518, D+16, eg+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
is:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jr = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < jr {
		goto Q
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = js
	if js != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	goto Q
ir:
	jp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jp {
		goto bh
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jq
	if jq != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bh:
	PQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = PQ
	Fn703(m, l0, b+248)
	a = m.M
	goto a
iq:
	yO = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = yO
	yP = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if yP != 1 {
		jk = yK
		goto it
	}
	yQ = m.G1
	yR = int32(*(*uint8)(unsafe.Add(a, uint32(yQ)+uint32(_consts[11]))))
	if yR == 3 {
		goto iu
	}
	Fn406(m)
	a = m.M
iu:
	yS = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(yS)+uint32(_consts[12])))
	jk = yT
it:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = jk + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 64
	Fn702(m, b+432, b+392, b+248)
	a = m.M
	yU = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if yU == -1 {
		goto is
	}
	yV = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = yV
	PP = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = PP
	eh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jl = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < jl {
		goto bi
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = jm
	if jm != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
bi:
	jn = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < jn {
		goto a
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = jo
	if jo != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	goto a
gc:
	zf = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = zf
	PS = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = PS
	jH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jH {
		goto a
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = jI
	if jI != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto a
f4:
	Fn372(m, b+248, w)
	a = m.M
	jD = *(*int32)(unsafe.Add(a, uint32(b)+248))
	jE = 1
	zd = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if jD != jE {
		goto iv
	}
	Fn637(m, b+248)
	a = m.M
iv:
	Fn701(m, b+248, l3, jD^jE, zd)
	a = m.M
	tV = *(*int64)(unsafe.Add(a, uint32(b)+252))
	jF = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if jF == -1 {
		goto iw
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tV
	*(*int32)(unsafe.Add(a, uint32(l0))) = jF
	goto a
f5:
	y3 = m.G1
	Fn449(m, b+248, y3+604880, b+432)
	a = m.M
	y4 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if y4 != 0 {
		goto fI
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	jv = y5
	goto f6
f8:
	*(*int32)(unsafe.Add(a, uint32(ek))) = -1
	goto aQ
f9:
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = 40
	jz = m.G1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jz + 54873
	zb = m.G2
	jA = 8
	*(*int64)(unsafe.Add(a, uint32(aJ)+8)) = base.I64_extend_i32_u(zb+jA)<<32 | base.I64_extend_i32_u(aJ)
	Fn214(m, ek, jz+3861, aJ+jA)
	a = m.M
	goto aQ
ga:
	jy = l4 + 212
	goto gb
iw:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = tV
	ze = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	cn = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	if cn == 0 {
		goto C
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cn)))
	if jG < 1073741824 {
		goto fJ
	}
	goto C
f3:
	Ah = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ah
	P6 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P6
	Ai = m.G14
	kf = *(*int32)(unsafe.Add(a, uint32(Ai)))
	if 1073741823 < kf {
		goto a
	}
	Aj = m.G14
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(Aj))) = kg
	if kg != 0 {
		goto a
	}
	Ak = m.G14
	m.Env.X_Py_Dealloc(m, Ak)
	a = m.M
	goto a
fX:
	zv = *(*int32)(unsafe.Add(a, uint32(E)+8))
	Fn704(m, b+248, l3, zv)
	a = m.M
	tW = *(*int64)(unsafe.Add(a, uint32(b)+252))
	jP = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if jP == -1 {
		goto ix
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tW
	*(*int32)(unsafe.Add(a, uint32(l0))) = jP
	goto a
fZ:
	*(*int32)(unsafe.Add(a, uint32(el))) = -1
	goto aP
f0:
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = 40
	jL = m.G1
	*(*int32)(unsafe.Add(a, uint32(aK))) = jL + 54873
	zq = m.G2
	jM = 8
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = base.I64_extend_i32_u(zq+jM)<<32 | base.I64_extend_i32_u(aK)
	Fn214(m, el, jL+3861, aK+jM)
	a = m.M
	goto aP
f1:
	jK = l4 + 212
	goto f2
ix:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = tW
	zw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	zx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < jQ {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = jQ + 1
iy:
	em = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	zy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if em != zy {
		goto bj
	}
	jR = b + 248 | 4
	co = b + 256
	jS = E
iz:
	zz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if zz == -1 {
		goto fK
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = en
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = en
	zA = m.Env.PyDict_Next(m, jS, b+68, b+432, b+248)
	a = m.M
	if zA == en {
		goto iA
	}
	zB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = zB + -1
	I = *(*int32)(unsafe.Add(a, uint32(b)+432))
	jT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < jT {
		goto iB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = jT + 1
iB:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+248))
	jU = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < jU {
		goto iC
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = jU + 1
iC:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eo
	zC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	zD = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn545(m, b+248, zC, zD, b+196, l4)
	a = m.M
	zE = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if zE == 0 {
		goto iD
	}
	PT = *(*int64)(unsafe.Add(a, uint32(co)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = PT
	PU = *(*int64)(unsafe.Add(a, uint32(co)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = PU
	PV = *(*int64)(unsafe.Add(a, uint32(co)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = PV
	PW = *(*int64)(unsafe.Add(a, uint32(co)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = PW
	Fn623(m, b+392, b+432)
	a = m.M
	PX = *(*int64)(unsafe.Add(a, uint32(b)+392))
	zF = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = zF
	*(*int64)(unsafe.Add(a, uint32(l0))) = PX
iE:
	et = *(*int32)(unsafe.Add(a, uint32(b)+184))
	j3 = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < j3 {
		goto bk
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = j4
	if j4 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
bk:
	j5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < j5 {
		goto bl
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = j6
	if j6 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bl:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	j7 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < j7 {
		goto a
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = j8
	if j8 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	goto a
bj:
	ke = m.G1
	Af = m.G0
	U = Af - 32
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = ke + 50908
	Ag = 1
	*(*uint16)(unsafe.Add(a, uint32(U)+28)) = uint16(Ag)
	*(*int32)(unsafe.Add(a, uint32(U)+24)) = ke + 495620
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = U + 12
	Fn2772(m, U+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iF:
	goto bj
bm:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+184))
	j9 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < j9 {
		goto bn
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = ka
	if ka != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
bn:
	kb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kb {
		goto bo
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kc
	if kc != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bo:
	Ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	kd = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Ae = *(*int32)(unsafe.Add(a, uint32(kd)+8))
	if Ad == Ae {
		jS = kd
		goto iz
	}
	goto iF
iG:
	Ab = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if Ab < 1 {
		goto iH
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.Env.Free(m, Ac)
	a = m.M
iH:
	Fn367(m, b+392)
	a = m.M
	goto bm
iD:
	zG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if zG != 1 {
		goto bm
	}
	zH = *(*int32)(unsafe.Add(a, uint32(b)+256))
	PZ = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	zI = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = zI
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = zH
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = PZ
	zJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = zJ + 44
	Fn546(m, b+248, zw+8, b+196, l4)
	a = m.M
	zK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if zK != 1 {
		goto iI
	}
	P0 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = P0
	P1 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = P1
	P2 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = P2
	P3 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = P3
	Fn623(m, b+232, b+432)
	a = m.M
	jX = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jX
	tX = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = tX
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = jX
	*(*int64)(unsafe.Add(a, uint32(l0))) = tX
bp:
	Fn367(m, b+392)
	a = m.M
	goto iE
iA:
	ep = *(*int32)(unsafe.Add(a, uint32(b)+64))
	jV = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < jV {
		goto bq
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = jW
	if jW != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
bq:
	PY = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = PY
	Fn705(m, l0, b+248)
	a = m.M
	goto a
iI:
	P4 = *(*int64)(unsafe.Add(a, uint32(jR)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P4
	zL = *(*int32)(unsafe.Add(a, uint32(jR)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = zL
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if zM != 1 {
		jY = zx
		goto iJ
	}
	zN = m.G1
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(zN)+uint32(_consts[11]))))
	if zO == 3 {
		goto iK
	}
	Fn406(m)
	a = m.M
iK:
	zP = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[12])))
	jY = zQ
iJ:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = jY + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 184
	cp = b + 432
	eq = b + 48
	jZ = b + 200
	aL = b + 248
	zR = *(*int32)(unsafe.Add(a, uint32(jZ)+4))
	zS = *(*int32)(unsafe.Add(a, uint32(jZ)+8))
	Fn1221(m, cp, eq, zR, zS)
	a = m.M
	zT = *(*int32)(unsafe.Add(a, uint32(cp)))
	if zT != -1 {
		goto br
	}
	zU = int32(*(*uint8)(unsafe.Add(a, uint32(eq))))
	if zU == 1 {
		goto iL
	}
	T = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	zV = *(*int32)(unsafe.Add(a, uint32(T)))
	er = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if 1 < uint32(zV-er) {
		es = er
		goto iM
	}
	j0 = 1
	Fn255(m, T, er, 2, j0, j0)
	a = m.M
	zW = *(*int32)(unsafe.Add(a, uint32(T)+8))
	es = zW
iM:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = es + 2
	zX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	zY = 8250
	*(*uint16)(unsafe.Add(a, uint32(zX+es))) = uint16(zY)
	zZ = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if zZ != 0 {
		goto iN
	}
	j1 = -1
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = j1
	z0 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	z1 = *(*int32)(unsafe.Add(a, uint32(aL)))
	z2 = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Fn621(m, cp, z0, z1, T, z2)
	a = m.M
	z3 = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = z3 + 1
	z4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if z4 != j1 {
		goto br
	}
	z5 = 1
	*(*uint8)(unsafe.Add(a, uint32(T)+24)) = uint8(z5)
br:
	z7 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if z7 == -1 {
		goto iG
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = z8
	P5 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P5
	z9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if z9 < 1 {
		goto bp
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.Env.Free(m, Aa)
	a = m.M
	goto bp
iN:
	z6 = m.G1
	Fn768(m, z6+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iL:
	j2 = m.G1
	Fn296(m, j2+211340, 40, j2+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	Fn644(m, b+248, cq)
	a = m.M
	AB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if AB != 0 {
		goto dK
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+252))
	AC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Fn704(m, b+248, l3, AC)
	a = m.M
	tY = *(*int64)(unsafe.Add(a, uint32(b)+252))
	kl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if kl == -1 {
		goto iO
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = tY
	*(*int32)(unsafe.Add(a, uint32(l0))) = kl
	km = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < km {
		goto a
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = kn
	if kn != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
fS:
	*(*int32)(unsafe.Add(a, uint32(ew))) = -1
	goto aO
fT:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 40
	kj = m.G1
	*(*int32)(unsafe.Add(a, uint32(aM))) = kj + 54873
	Ay = m.G2
	kk = 8
	*(*int64)(unsafe.Add(a, uint32(aM)+8)) = base.I64_extend_i32_u(Ay+kk)<<32 | base.I64_extend_i32_u(aM)
	Fn214(m, ew, kj+3861, aM+kk)
	a = m.M
	goto aO
fU:
	ki = l4 + 212
	goto fV
fW:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
iO:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = tY
	AD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	AE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ex {
		kp = ex
		goto iP
	}
	ko = ex + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ko
	kp = ko
iP:
	ey = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ey == 0 {
		gM = kp
		goto ao
	}
	kq = b + 248 | 4
	V = b + 256
	kr = 0
	ez = kr
	ks = kr
iQ:
	AF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = *(*int32)(unsafe.Add(a, uint32(AF+ez)))
	kt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kt {
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = kt + 1
iR:
	Fn645(m, b+248, J)
	a = m.M
	AG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if AG == 1 {
		P8 = *(*int64)(unsafe.Add(a, uint32(V)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = P8
		P9 = *(*int64)(unsafe.Add(a, uint32(V)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = P9
		Qa = *(*int64)(unsafe.Add(a, uint32(V)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = Qa
		Qb = *(*int64)(unsafe.Add(a, uint32(V)))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = Qb
		Fn623(m, b+392, b+432)
		a = m.M
		Qc = *(*int64)(unsafe.Add(a, uint32(b)+392))
		AH = *(*int32)(unsafe.Add(a, uint32(b)+400))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = AH
		*(*int64)(unsafe.Add(a, uint32(l0))) = Qc
		goto o
	}
	AI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AI
	AJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	AK = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn545(m, b+248, AJ, AK, b+184, l4)
	a = m.M
	AL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if AL != 1 {
		goto iS
	}
	Qd = *(*int64)(unsafe.Add(a, uint32(V)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Qd
	Qe = *(*int64)(unsafe.Add(a, uint32(V)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Qe
	Qf = *(*int64)(unsafe.Add(a, uint32(V)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Qf
	Qg = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Qg
	Fn623(m, b+392, b+432)
	a = m.M
	Qh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	AM = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = AM
	*(*int64)(unsafe.Add(a, uint32(l0))) = Qh
iT:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kA = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < kA {
		goto bs
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = kB
	if kB != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
bs:
	kC = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kC {
		goto o
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kD
	if kD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto o
bt:
	eE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kE = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kE {
		goto bu
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = kF
	if kF != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bu:
	kG = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < kG {
		goto bv
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = kH
	if kH != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bv:
	kI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kI {
		goto bw
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kJ
	if kJ != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bw:
	kK = ks + 1
	kL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(ey) < uint32(kL) {
		goto iU
	}
	kM = kL
iV:
	if uint32(kM) <= uint32(kK) {
		goto dM
	}
	ez = ez + 4
	ks = kK
	goto iQ
iW:
	Bi = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if Bi < 1 {
		goto iX
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(b)+220))
	m.Env.Free(m, Bj)
	a = m.M
iX:
	Fn367(m, b+392)
	a = m.M
	goto bt
iS:
	AN = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if AN != 1 {
		goto bt
	}
	AO = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Qi = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	AP = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = AP
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = AO
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Qi
	AQ = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = AQ + 44
	Fn546(m, b+248, AD+8, b+184, l4)
	a = m.M
	AR = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if AR != 1 {
		goto iY
	}
	Qj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Qj
	Qk = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Qk
	Ql = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Ql
	Qm = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Qm
	Fn623(m, b+64, b+432)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ku
	tZ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = tZ
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ku
	*(*int64)(unsafe.Add(a, uint32(l0))) = tZ
bx:
	Fn367(m, b+392)
	a = m.M
	goto iT
iY:
	Qn = *(*int64)(unsafe.Add(a, uint32(kq)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Qn
	AS = *(*int32)(unsafe.Add(a, uint32(kq)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = AS
	AT = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if AT != 1 {
		kv = AE
		goto iZ
	}
	AU = m.G1
	AV = int32(*(*uint8)(unsafe.Add(a, uint32(AU)+uint32(_consts[11]))))
	if AV == 3 {
		goto i0
	}
	Fn406(m)
	a = m.M
i0:
	AW = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[12])))
	kv = AX
iZ:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = kv + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 48
	cr = b + 432
	eA = b + 200
	kw = b + 216
	aO = b + 248
	AY = *(*int32)(unsafe.Add(a, uint32(kw)+4))
	AZ = *(*int32)(unsafe.Add(a, uint32(kw)+8))
	Fn1221(m, cr, eA, AY, AZ)
	a = m.M
	A0 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if A0 != -1 {
		goto by
	}
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(eA))))
	if A1 == 1 {
		goto i1
	}
	W = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	A2 = *(*int32)(unsafe.Add(a, uint32(W)))
	eB = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if 1 < uint32(A2-eB) {
		eC = eB
		goto i2
	}
	kx = 1
	Fn255(m, W, eB, 2, kx, kx)
	a = m.M
	A3 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eC = A3
i2:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = eC + 2
	A4 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	A5 = 8250
	*(*uint16)(unsafe.Add(a, uint32(A4+eC))) = uint16(A5)
	A6 = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	if A6 != 0 {
		goto i3
	}
	ky = -1
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = ky
	A7 = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	A8 = *(*int32)(unsafe.Add(a, uint32(aO)))
	A9 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	Fn621(m, cr, A7, A8, W, A9)
	a = m.M
	Ba = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = Ba + 1
	Bb = *(*int32)(unsafe.Add(a, uint32(cr)))
	if Bb != ky {
		goto by
	}
	Bc = 1
	*(*uint8)(unsafe.Add(a, uint32(W)+24)) = uint8(Bc)
by:
	Be = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Be == -1 {
		goto iW
	}
	Bf = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Bf
	Qo = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Qo
	Bg = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if Bg < 1 {
		goto bx
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	m.Env.Free(m, Bh)
	a = m.M
	goto bx
i3:
	Bd = m.G1
	Fn768(m, Bd+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i1:
	kz = m.G1
	Fn296(m, kz+211340, 40, kz+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
iU:
	kM = ey
	goto iV
fR:
	o = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if o == 0 {
		goto i4
	}
	Fn644(m, b+248, o)
	a = m.M
	Bm = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Bm == 0 {
		goto i5
	}
	Qu = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Qu
	Qv = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Qv
	Qw = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Qw
	Qx = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Qx
	Fn623(m, b+392, b+432)
	a = m.M
	Qy = *(*int64)(unsafe.Add(a, uint32(b)+392))
	Bn = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Bn
	*(*int64)(unsafe.Add(a, uint32(l0))) = Qy
	kN = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kN {
		goto a
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kO
	if kO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
i5:
	e = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Fn704(m, b+248, l3, Bx)
	a = m.M
	t0 = *(*int64)(unsafe.Add(a, uint32(b)+252))
	kT = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if kT == -1 {
		goto i6
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = t0
	*(*int32)(unsafe.Add(a, uint32(l0))) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < kU {
		goto bz
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = kV
	if kV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bz:
	kW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < kW {
		goto a
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = kX
	if kX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
i4:
	eF = b + 248
	Bo = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Bp = *(*int32)(unsafe.Add(a, uint32(c+12)))
	kP = *(*int32)(unsafe.Add(a, uint32(l2)))
	Bq = m.G0
	aP = Bq - 16
	m.G0 = aP
	Br = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Bs = m.G15
	if kP == Bs {
		goto i7
	}
	Bt = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Bt&255 != 0 {
		goto i8
	}
	if Br != 0 {
		goto i9
	}
	kQ = 0
ja:
	Fn594(m, l4+144, kQ, Bo, Bp, kP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF))) = -1
bA:
	m.G0 = aP + 16
	Bv = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Bv == -1 {
		goto jb
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Bw
	Qz = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Qz
	goto a
i7:
	*(*int32)(unsafe.Add(a, uint32(eF))) = -1
	goto bA
i8:
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 40
	kR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aP))) = kR + 54873
	Bu = m.G2
	kS = 8
	*(*int64)(unsafe.Add(a, uint32(aP)+8)) = base.I64_extend_i32_u(Bu+kS)<<32 | base.I64_extend_i32_u(aP)
	Fn214(m, eF, kR+3861, aP+kS)
	a = m.M
	goto bA
i9:
	kQ = l4 + 212
	goto ja
jb:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
i6:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t0
	By = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Bz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < eG {
		kZ = eG
		goto jc
	}
	kY = eG + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = kY
	kZ = kY
jc:
	eH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if eH == 0 {
		gJ = kZ
		goto ar
	}
	k0 = b + 248 | 4
	X = b + 256
	k1 = 0
	eI = k1
	k2 = k1
jd:
	BA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(BA+eI)))
	k3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < k3 {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = k3 + 1
je:
	Fn645(m, b+248, K)
	a = m.M
	BB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if BB == 1 {
		QA = *(*int64)(unsafe.Add(a, uint32(X)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = QA
		QB = *(*int64)(unsafe.Add(a, uint32(X)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = QB
		QC = *(*int64)(unsafe.Add(a, uint32(X)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = QC
		QD = *(*int64)(unsafe.Add(a, uint32(X)))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = QD
		Fn623(m, b+392, b+432)
		a = m.M
		QE = *(*int64)(unsafe.Add(a, uint32(b)+392))
		BC = *(*int32)(unsafe.Add(a, uint32(b)+400))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = BC
		*(*int64)(unsafe.Add(a, uint32(l0))) = QE
		goto p
	}
	BD = *(*int32)(unsafe.Add(a, uint32(b)+256))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BD
	BE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	BF = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn545(m, b+248, BE, BF, b+184, l4)
	a = m.M
	BG = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if BG != 1 {
		goto jf
	}
	QF = *(*int64)(unsafe.Add(a, uint32(X)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = QF
	QG = *(*int64)(unsafe.Add(a, uint32(X)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = QG
	QH = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = QH
	QI = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = QI
	Fn623(m, b+392, b+432)
	a = m.M
	QJ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	BH = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = BH
	*(*int64)(unsafe.Add(a, uint32(l0))) = QJ
jg:
	eM = *(*int32)(unsafe.Add(a, uint32(b)+48))
	la = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < la {
		goto bB
	}
	lb = la + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = lb
	if lb != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bB:
	lc = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lc {
		goto p
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ld
	if ld != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto p
bC:
	eN = *(*int32)(unsafe.Add(a, uint32(b)+48))
	le = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < le {
		goto bD
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = lf
	if lf != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bD:
	lg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < lg {
		goto bE
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = lh
	if lh != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bE:
	li = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < li {
		goto bF
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = lj
	if lj != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bF:
	lk = k2 + 1
	ll = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(eH) < uint32(ll) {
		goto jh
	}
	lm = ll
ji:
	if uint32(lm) <= uint32(lk) {
		goto dO
	}
	eI = eI + 4
	k2 = lk
	goto jd
jj:
	Cd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if Cd < 1 {
		goto jk
	}
	Ce = *(*int32)(unsafe.Add(a, uint32(b)+220))
	m.Env.Free(m, Ce)
	a = m.M
jk:
	Fn367(m, b+392)
	a = m.M
	goto bC
jf:
	BI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if BI != 1 {
		goto bC
	}
	BJ = *(*int32)(unsafe.Add(a, uint32(b)+256))
	QK = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	BK = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = BK
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = BJ
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = QK
	BL = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = BL + 44
	Fn546(m, b+248, By+8, b+184, l4)
	a = m.M
	BM = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if BM != 1 {
		goto jl
	}
	QL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = QL
	QM = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = QM
	QN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = QN
	QO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = QO
	Fn623(m, b+64, b+432)
	a = m.M
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = k4
	t1 = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k4
	*(*int64)(unsafe.Add(a, uint32(l0))) = t1
bG:
	Fn367(m, b+392)
	a = m.M
	goto jg
jl:
	QP = *(*int64)(unsafe.Add(a, uint32(k0)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = QP
	BN = *(*int32)(unsafe.Add(a, uint32(k0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = BN
	BO = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if BO != 1 {
		k5 = Bz
		goto jm
	}
	BP = m.G1
	BQ = int32(*(*uint8)(unsafe.Add(a, uint32(BP)+uint32(_consts[11]))))
	if BQ == 3 {
		goto jn
	}
	Fn406(m)
	a = m.M
jn:
	BR = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[12])))
	k5 = BS
jm:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = k5 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 48
	cs = b + 432
	eJ = b + 200
	k6 = b + 216
	aR = b + 248
	BT = *(*int32)(unsafe.Add(a, uint32(k6)+4))
	BU = *(*int32)(unsafe.Add(a, uint32(k6)+8))
	Fn1221(m, cs, eJ, BT, BU)
	a = m.M
	BV = *(*int32)(unsafe.Add(a, uint32(cs)))
	if BV != -1 {
		goto bH
	}
	BW = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	if BW == 1 {
		goto jo
	}
	Y = *(*int32)(unsafe.Add(a, uint32(eJ)+4))
	BX = *(*int32)(unsafe.Add(a, uint32(Y)))
	eK = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if 1 < uint32(BX-eK) {
		eL = eK
		goto jp
	}
	k7 = 1
	Fn255(m, Y, eK, 2, k7, k7)
	a = m.M
	BY = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eL = BY
jp:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = eL + 2
	BZ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	B0 = 8250
	*(*uint16)(unsafe.Add(a, uint32(BZ+eL))) = uint16(B0)
	B1 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if B1 != 0 {
		goto jq
	}
	k8 = -1
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = k8
	B2 = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	B3 = *(*int32)(unsafe.Add(a, uint32(aR)))
	B4 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	Fn621(m, cs, B2, B3, Y, B4)
	a = m.M
	B5 = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = B5 + 1
	B6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if B6 != k8 {
		goto bH
	}
	B7 = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+24)) = uint8(B7)
bH:
	B9 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if B9 == -1 {
		goto jj
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ca
	QQ = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = QQ
	Cb = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if Cb < 1 {
		goto bG
	}
	Cc = *(*int32)(unsafe.Add(a, uint32(b)+220))
	m.Env.Free(m, Cc)
	a = m.M
	goto bG
jq:
	B8 = m.G1
	Fn768(m, B8+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jo:
	k9 = m.G1
	Fn296(m, k9+211340, 40, k9+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jh:
	lm = eH
	goto ji
fQ:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ct == 0 {
		goto jr
	}
	Ch = *(*int32)(unsafe.Add(a, uint32(ct)))
	Ci = *(*int32)(unsafe.Add(a, uint32(Ch)+8))
	Fn704(m, b+248, l3, Ci)
	a = m.M
	t2 = *(*int64)(unsafe.Add(a, uint32(b)+252))
	ln = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ln != -1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = t2
		*(*int32)(unsafe.Add(a, uint32(l0))) = ln
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t2
	Cs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Ct = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eP = *(*int32)(unsafe.Add(a, uint32(ct)))
	ls = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < ls {
		bT = eP
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = ls + 1
	Cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	bT = Cu
js:
	eQ = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	Cv = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	if eQ != Cv {
		goto bI
	}
	lt = b + 248 | 4
	cu = b + 256
	lu = bT
jt:
	Cw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Cw == -1 {
		goto fL
	}
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eR
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = eR
	Cx = m.Env.PyDict_Next(m, lu, b+68, b+432, b+248)
	a = m.M
	if Cx == eR {
		goto ju
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Cy + -1
	L = *(*int32)(unsafe.Add(a, uint32(b)+432))
	lv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lv {
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = lv + 1
jv:
	eS = *(*int32)(unsafe.Add(a, uint32(b)+248))
	lw = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < lw {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = lw + 1
jw:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eS
	Cz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	CA = *(*int32)(unsafe.Add(a, uint32(c+28)))
	Fn545(m, b+248, Cz, CA, b+196, l4)
	a = m.M
	CB = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if CB == 0 {
		goto jx
	}
	QX = *(*int64)(unsafe.Add(a, uint32(cu)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = QX
	QY = *(*int64)(unsafe.Add(a, uint32(cu)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = QY
	QZ = *(*int64)(unsafe.Add(a, uint32(cu)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = QZ
	Q0 = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Q0
	Fn623(m, b+392, b+432)
	a = m.M
	Q1 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	CC = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = CC
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q1
jy:
	eX = *(*int32)(unsafe.Add(a, uint32(b)+184))
	lF = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < lF {
		goto bJ
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = lG
	if lG != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bJ:
	lH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lH {
		goto bK
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lI
	if lI != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bK:
	eY = *(*int32)(unsafe.Add(a, uint32(b)+64))
	lJ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < lJ {
		goto a
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = lK
	if lK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
	goto a
jr:
	eO = b + 248
	Cj = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Ck = *(*int32)(unsafe.Add(a, uint32(c+12)))
	lo = *(*int32)(unsafe.Add(a, uint32(l2)))
	Cl = m.G0
	aS = Cl - 16
	m.G0 = aS
	Cm = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Cn = m.G15
	if lo == Cn {
		goto jz
	}
	Co = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Co&255 != 0 {
		goto jA
	}
	if Cm != 0 {
		goto jB
	}
	lp = 0
jC:
	Fn594(m, l4+144, lp, Cj, Ck, lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eO))) = -1
bL:
	m.G0 = aS + 16
	Cq = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Cq == -1 {
		goto jD
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Cr
	QW = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = QW
	goto a
jz:
	*(*int32)(unsafe.Add(a, uint32(eO))) = -1
	goto bL
jA:
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = 40
	lq = m.G1
	*(*int32)(unsafe.Add(a, uint32(aS))) = lq + 54873
	Cp = m.G2
	lr = 8
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = base.I64_extend_i32_u(Cp+lr)<<32 | base.I64_extend_i32_u(aS)
	Fn214(m, eO, lq+3861, aS+lr)
	a = m.M
	goto bL
jB:
	lp = l4 + 212
	goto jC
jD:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
bI:
	lQ = m.G1
	Dc = m.G0
	aa = Dc - 32
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = lQ + 50908
	Dd = 1
	*(*uint16)(unsafe.Add(a, uint32(aa)+28)) = uint16(Dd)
	*(*int32)(unsafe.Add(a, uint32(aa)+24)) = lQ + 495620
	*(*int32)(unsafe.Add(a, uint32(aa)+20)) = aa + 12
	Fn2772(m, aa+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jE:
	goto bI
bM:
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	lL = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < lL {
		goto bN
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = lM
	if lM != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
bN:
	lN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < lN {
		goto bO
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = lO
	if lO != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bO:
	Da = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Db = *(*int32)(unsafe.Add(a, uint32(lP)+8))
	if Da == Db {
		lu = lP
		goto jt
	}
	goto jE
jF:
	C8 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if C8 < 1 {
		goto jG
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.Env.Free(m, C9)
	a = m.M
jG:
	Fn367(m, b+392)
	a = m.M
	goto bM
jx:
	CD = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if CD != 1 {
		goto bM
	}
	CE = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Q3 = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	CF = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = CF
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = CE
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Q3
	CG = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = CG + 44
	Fn546(m, b+248, Cs+8, b+196, l4)
	a = m.M
	CH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if CH != 1 {
		goto jH
	}
	Q4 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Q4
	Q5 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Q5
	Q6 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Q6
	Q7 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Q7
	Fn623(m, b+232, b+432)
	a = m.M
	lz = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = lz
	t3 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = lz
	*(*int64)(unsafe.Add(a, uint32(l0))) = t3
bP:
	Fn367(m, b+392)
	a = m.M
	goto jy
ju:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+64))
	lx = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < lx {
		goto bQ
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = ly
	if ly != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
bQ:
	Q2 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q2
	Fn705(m, l0, b+248)
	a = m.M
	goto a
jH:
	Q8 = *(*int64)(unsafe.Add(a, uint32(lt)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q8
	CI = *(*int32)(unsafe.Add(a, uint32(lt)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = CI
	CJ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if CJ != 1 {
		lA = Ct
		goto jI
	}
	CK = m.G1
	CL = int32(*(*uint8)(unsafe.Add(a, uint32(CK)+uint32(_consts[11]))))
	if CL == 3 {
		goto jJ
	}
	Fn406(m)
	a = m.M
jJ:
	CM = m.G1
	CN = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[12])))
	lA = CN
jI:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = lA + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 184
	cv = b + 432
	eU = b + 48
	lB = b + 200
	aT = b + 248
	CO = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	CP = *(*int32)(unsafe.Add(a, uint32(lB)+8))
	Fn1221(m, cv, eU, CO, CP)
	a = m.M
	CQ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if CQ != -1 {
		goto bR
	}
	CR = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	if CR == 1 {
		goto jK
	}
	Z = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	CS = *(*int32)(unsafe.Add(a, uint32(Z)))
	eV = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if 1 < uint32(CS-eV) {
		eW = eV
		goto jL
	}
	lC = 1
	Fn255(m, Z, eV, 2, lC, lC)
	a = m.M
	CT = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eW = CT
jL:
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = eW + 2
	CU = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	CV = 8250
	*(*uint16)(unsafe.Add(a, uint32(CU+eW))) = uint16(CV)
	CW = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if CW != 0 {
		goto jM
	}
	lD = -1
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = lD
	CX = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	CY = *(*int32)(unsafe.Add(a, uint32(aT)))
	CZ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	Fn621(m, cv, CX, CY, Z, CZ)
	a = m.M
	C0 = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	*(*int32)(unsafe.Add(a, uint32(aT)+8)) = C0 + 1
	C1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if C1 != lD {
		goto bR
	}
	C2 = 1
	*(*uint8)(unsafe.Add(a, uint32(Z)+24)) = uint8(C2)
bR:
	C4 = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if C4 == -1 {
		goto jF
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = C5
	Q9 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q9
	C6 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if C6 < 1 {
		goto bP
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	m.Env.Free(m, C7)
	a = m.M
	goto bP
jM:
	C3 = m.G1
	Fn768(m, C3+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jK:
	lE = m.G1
	Fn296(m, lE+211340, 40, lE+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jN:
	D5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	D6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+464))
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+460))
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+456))
	D8 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	D9 = m.G15
	if bV == D9 {
		goto K
	}
	Ea = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ea != 0 {
		goto jO
	}
	if D8 != 0 {
		goto jP
	}
	ms = 0
jQ:
	Fn594(m, l4+144, ms, D6, D5, bV)
	a = m.M
	goto K
bS:
	DY = int32(*(*uint8)(unsafe.Add(a, uint32(c+24))))
	DZ = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+192)))
	Fn586(m, b+248, DY, bW, mm, DZ)
	a = m.M
	D0 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if D0 == 0 {
		goto jR
	}
	RL = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = RL
	RM = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = RM
	RN = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = RN
	RO = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = RO
	Fn626(m, b+64, b+392)
	a = m.M
	goto b
bT:
	RD = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = RD
	RE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = RE
	RF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = RF
	RG = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = RG
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 1
	ab = b + 440
	DR = m.G4
	bk = *(*int32)(unsafe.Add(a, uint32(DR)))
	me = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < me {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = me + 1
jS:
	DS = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+28)))
	if DS == 3 {
		goto jT
	}
	DT = Fn615(m, ab)
	a = m.M
	mf = DT
jU:
	DW = *(*int32)(unsafe.Add(a, uint32(mf)))
	bl = *(*int32)(unsafe.Add(a, uint32(DW)+4))
	mg = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mg {
		goto jV
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = mg + 1
jV:
	DX = m.Env.PyErr_GivenExceptionMatches(m, bl, bk)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < mi {
		goto bU
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = mj
	if mj != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bU:
	mk = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < mk {
		goto bV
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = ml
	if ml != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bV:
	if DX != 0 {
		goto jN
	}
	RH = *(*int64)(unsafe.Add(a, uint32(ab)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = RH
	RI = *(*int64)(unsafe.Add(a, uint32(ab)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = RI
	RJ = *(*int64)(unsafe.Add(a, uint32(ab)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = RJ
	RK = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = RK
	Fn626(m, b+64, b+248)
	a = m.M
	goto b
jW:
	Fn189(m, b+392)
	a = m.M
	goto bT
fP:
	DE = int32(*(*uint8)(unsafe.Add(a, uint32(b)+433)))
	if DE != 0 {
		goto jX
	}
	DF = m.G15
	if e0 == DF {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 40
	lZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lZ + 54873
	DG = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(DG+8)<<32 | base.I64_extend_i32_u(b+232)
	Fn214(m, b+248, lZ+3861, b+392)
	a = m.M
	DH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if DH == -1 {
		goto bW
	}
	DI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = DI
	Rv = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Rv
	goto b
fO:
	e2 = m.G1
	Rp = *(*int64)(unsafe.Add(a, uint32(e2)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = Rp
	DA = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 479
	if DA != 2 {
		goto jY
	}
	lX = e2 + 501596
jZ:
	bV = *(*int32)(unsafe.Add(a, uint32(l2)))
	DD = *(*int32)(unsafe.Add(a, uint32(lX)))
	lY = m.Env.PyObject_GetAttr(m, bV, DD)
	a = m.M
	if lY != 0 {
		bW = bV
		mm = lY
		goto bS
	}
	Fn286(m, b+248)
	a = m.M
	Rq = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Rq != 1 {
		goto jW
	}
	Rr = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Rr
	Rs = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Rs
	Rt = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Rt
	Ru = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Ru
	goto bT
fN:
	Dh = *(*int32)(unsafe.Add(a, uint32(c+16)))
	cw = *(*int32)(unsafe.Add(a, uint32(l2)))
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Fn584(m, b+432, Dh, cw, lS)
	a = m.M
	Di = int32(*(*uint8)(unsafe.Add(a, uint32(b)+432)))
	if Di == 1 {
		Re = *(*int64)(unsafe.Add(a, uint32(b)+464))
		*(*int64)(unsafe.Add(a, uint32(b)+272)) = Re
		Rf = *(*int64)(unsafe.Add(a, uint32(b)+456))
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = Rf
		Rg = *(*int64)(unsafe.Add(a, uint32(b)+448))
		*(*int64)(unsafe.Add(a, uint32(b)+256)) = Rg
		Rh = *(*int64)(unsafe.Add(a, uint32(b)+440))
		*(*int64)(unsafe.Add(a, uint32(b)+248)) = Rh
		Fn626(m, b+64, b+248)
		a = m.M
		goto b
	}
	Dj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+433)))
	if Dj != 0 {
		goto j0
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Dl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Dm = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Dn = m.G15
	if cw == Dn {
		goto F
	}
	if lS&255 != 0 {
		goto j1
	}
	if Dm != 0 {
		goto j2
	}
	lT = 0
j3:
	Fn594(m, l4+144, lT, Dl, Dk, cw)
	a = m.M
	goto F
j0:
	e1 = m.G1
	Rj = *(*int64)(unsafe.Add(a, uint32(e1)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = Rj
	Dr = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 479
	if Dr != 2 {
		goto j4
	}
	cx = e1 + 503260
j5:
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	Du = *(*int32)(unsafe.Add(a, uint32(cx)))
	bU = m.Env.PyObject_GetAttr(m, cy, Du)
	a = m.M
	if bU != 0 {
		goto j6
	}
	Fn286(m, b+248)
	a = m.M
	Rk = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Rk != 1 {
		goto j7
	}
	Rl = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Rl
	Rm = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Rm
	Rn = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Rn
	Ro = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Ro
j8:
	Fn626(m, b+64, b+392)
	a = m.M
	goto b
j1:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 40
	lU = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = lU + 54873
	Do = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(Do+8)<<32 | base.I64_extend_i32_u(b+232)
	Fn214(m, b+248, lU+3861, b+392)
	a = m.M
	Dp = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Dp == -1 {
		goto F
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Dq
	Ri = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Ri
	goto b
j2:
	lT = l4 + 212
	goto j3
j4:
	Ds = m.G1
	Dt = Fn272(m, Ds+503256, b+248)
	a = m.M
	cx = Dt
	goto j5
j6:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bU
	Dv = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Dv == 0 {
		goto av
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Dw = int32(*(*uint8)(unsafe.Add(a, uint32(lV)+8)))
	if 1 < uint32(Dw) {
		goto j9
	}
	Dx = int32(*(*uint8)(unsafe.Add(a, uint32(lV)+48)))
	if Dx != 0 {
		goto av
	}
j9:
	lW = m.G1
	Dy = int32(*(*uint8)(unsafe.Add(a, uint32(lW)+uint32(_consts[11]))))
	if Dy == 3 {
		gH = lW + 604704
		goto G
	}
	Dz = m.G1
	Fn406(m)
	a = m.M
	gH = Dz + 604704
	goto G
j7:
	Fn189(m, b+392)
	a = m.M
	goto j8
jY:
	DB = m.G1
	DC = Fn272(m, DB+501592, b+248)
	a = m.M
	lX = DC
	goto jZ
jX:
	e3 = m.G1
	Rx = *(*int64)(unsafe.Add(a, uint32(e3)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = Rx
	DN = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 479
	if DN != 2 {
		goto ka
	}
	mb = e3 + 501612
kb:
	mc = *(*int32)(unsafe.Add(a, uint32(l2)))
	DQ = *(*int32)(unsafe.Add(a, uint32(mb)))
	md = m.Env.PyObject_GetAttr(m, mc, DQ)
	a = m.M
	if md != 0 {
		bW = mc
		mm = md
		goto bS
	}
	Fn286(m, b+248)
	a = m.M
	Ry = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if Ry != 1 {
		goto kc
	}
	Rz = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Rz
	RA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = RA
	RB = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = RB
	RC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = RC
kd:
	Fn626(m, b+64, b+392)
	a = m.M
	goto b
bW:
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bj = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	l6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < l6 {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = l6 + 1
ke:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = bj
	DJ = Fn318(m, l5, l2, b+392)
	a = m.M
	l7 = DJ & 255
	if l7 != 39 {
		l8 = l7
		goto kf
	}
	DK = Fn319(m, l5, l2)
	a = m.M
	l8 = DK & 255
kf:
	l9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < l9 {
		goto bX
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = ma
	if ma != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
bX:
	Fn698(m, b+248, l8, l2, l3, l4)
	a = m.M
	DL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if DL != -1 {
		DM = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+72)) = DM
		Rw = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = Rw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto b
ka:
	DO = m.G1
	DP = Fn272(m, DO+501608, b+248)
	a = m.M
	mb = DP
	goto kb
kc:
	Fn189(m, b+392)
	a = m.M
	goto kd
bY:
	mh = m.G1
	Fn296(m, mh+211340, 40, mh+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
jT:
	DU = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if DU != 1 {
		goto bY
	}
	DV = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	if DV != 0 {
		goto bY
	}
	mf = b + 464
	goto jU
jR:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cz
	mn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < mn {
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = mn + 1
kg:
	D1 = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = bW
	D2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn621(m, b+248, D2+8, b+232, l3, l4)
	a = m.M
	D3 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if D3 == -1 {
		goto kh
	}
	D4 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D4
	RP = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = RP
ki:
	cA = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = D1
	if cA == 0 {
		goto R
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mo {
		goto R
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mp
	if mp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
R:
	mq = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mq {
		goto b
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mr
	if mr != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	goto b
kh:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto ki
jO:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 40
	mt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = mt + 54873
	Eb = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(Eb+8)<<32 | base.I64_extend_i32_u(b+232)
	Fn214(m, b+248, mt+3861, b+392)
	a = m.M
	Ec = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ec == -1 {
		goto K
	}
	Ed = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ed
	RQ = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = RQ
	goto J
jP:
	ms = l4 + 212
	goto jQ
fM:
	Eh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+433)))
	if Eh != 0 {
		goto kj
	}
	Ei = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Ej = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Ek = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	El = m.G15
	if N == El {
		goto L
	}
	Em = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Em != 0 {
		goto kk
	}
	if Ek != 0 {
		goto kl
	}
	mu = 0
km:
	Fn594(m, l4+144, mu, Ej, Ei, N)
	a = m.M
	goto L
kj:
	mw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < mw {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = mw + 1
kn:
	mx = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = N
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Eq = int32(*(*uint8)(unsafe.Add(a, uint32(k)+8)))
	if Eq != 2 {
		goto d7
	}
	Er = *(*int32)(unsafe.Add(a, uint32(c)+8))
	my = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Es = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(Es)
	Et = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = Et + 1
	Eu = *(*int32)(unsafe.Add(a, uint32(l3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Eu != e5 {
		e9 = e5
		goto bZ
	}
	cB = 1
	Ev = m.G0
	aU = Ev - 16
	m.G0 = aU
	e6 = cB + e5
	if uint32(cB) <= uint32(e6) {
		goto ko
	}
	mz = 0
	Fn257(m, mz, mz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kk:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 40
	mv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mv + 54873
	En = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = base.I64_extend_i32_u(En+8)<<32 | base.I64_extend_i32_u(b+64)
	Fn214(m, b+248, mv+3861, b+392)
	a = m.M
	Eo = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Eo == -1 {
		goto L
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ep
	RV = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = RV
	goto d
kl:
	mu = l4 + 212
	goto km
bZ:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = e9 + 1
	EC = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ED = 123
	*(*uint8)(unsafe.Add(a, uint32(EC+e9))) = uint8(ED)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(l3)<<32 | 256
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 7
	fa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fa + 55263
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = 13
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = fa + 55250
	EE = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = b + 232
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = b + 479
	if EE != 2 {
		goto kp
	}
	EF = m.G1
	cC = EF + 604600
kq:
	EJ = *(*int32)(unsafe.Add(a, uint32(k)+88))
	if EJ == 0 {
		goto b0
	}
	EK = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if EK&1 != 0 {
		goto b0
	}
	fb = k + 88
b1:
	mE = k + 16
	if my != 0 {
		goto kr
	}
	gG = 0
	goto ay
ks:
	EB = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e9 = EB
	goto bZ
ko:
	mA = *(*int32)(unsafe.Add(a, uint32(l3)))
	Ew = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	mB = 8
	mC = mA << 1
	if uint32(e6) < uint32(mC) {
		goto kt
	}
	e7 = e6
ku:
	if uint32(e7) < uint32(mB) {
		goto kv
	}
	e8 = e7
kw:
	Fn259(m, aU+4, mA, Ew, e8, cB, cB)
	a = m.M
	Ex = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if Ex != 1 {
		goto kx
	}
	Ey = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	Ez = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	Fn257(m, Ey, Ez)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kt:
	e7 = mC
	goto ku
kv:
	e8 = mB
	goto kw
kx:
	EA = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = e8
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = EA
	m.G0 = aU + 16
	goto ks
kp:
	EG = m.G1
	Fn453(m, b+248, EG+604596, b+392)
	a = m.M
	EH = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if EH != 0 {
		goto d6
	}
	EI = *(*int32)(unsafe.Add(a, uint32(b)+252))
	cC = EI
	goto kq
b0:
	mD = m.G1
	EL = int32(*(*uint8)(unsafe.Add(a, uint32(mD)+uint32(_consts[11]))))
	if EL == 3 {
		fb = mD + 604704
		goto b1
	}
	EM = m.G1
	Fn406(m)
	a = m.M
	fb = EM + 604704
	goto b1
kr:
	ac = b + 392 | 4
	mF = k + 76
	mG = 0
	fc = Er
	O = mG
	mH = my << 2
	aV = mG
ky:
	g = *(*int32)(unsafe.Add(a, uint32(fc)))
	mI = m.Env.PyObject_GetAttr(m, N, g)
	a = m.M
	if mI != 0 {
		goto kz
	}
	Fn286(m, b+248)
	a = m.M
	RW = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if RW != 1 {
		goto kA
	}
	RX = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = RX
	RY = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = RY
	RZ = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = RZ
	R0 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R0
kB:
	t4 = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t4
	t5 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t5
	t6 = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t6
	mM = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = mM
	ET = *(*int32)(unsafe.Add(a, uint32(b)+392))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mM
	*(*int64)(unsafe.Add(a, uint32(b)+268)) = t6
	*(*int64)(unsafe.Add(a, uint32(b)+260)) = t5
	*(*int64)(unsafe.Add(a, uint32(b)+252)) = t4
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ET
	Fn626(m, b+48, b+248)
	a = m.M
	goto e
j:
	nF = mH + -4
	if nF == 0 {
		gG = bo
		goto ay
	}
	fc = fc + 4
	O = bY
	mH = nF
	aV = bo
	goto ky
b2:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bY = nD
	bo = nE
	goto j
f:
	FL = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[19])))
	if 0 < FM {
		goto kC
	}
	Fn224(m, t)
	a = m.M
S:
	fj = *(*int32)(unsafe.Add(a, uint32(b)+196))
	nz = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < nz {
		goto b3
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = nA
	if nA != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
b3:
	nB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nB {
		bY = x
		bo = y
		goto j
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nC
	if nC != 0 {
		bY = x
		bo = y
		goto j
	}
	nD = x
	nE = y
	goto b2
kD:
	FH = m.G1
	FI = m.G0
	nw = 32
	ae = FI - nw
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = mQ
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = cE
	FJ = m.G2
	t7 = base.I64_extend_i32_u(FJ+nw) << 32
	*(*int64)(unsafe.Add(a, uint32(ae)+24)) = t7 | base.I64_extend_i32_u(ae+8)
	*(*int64)(unsafe.Add(a, uint32(ae)+16)) = t7 | base.I64_extend_i32_u(ae+12)
	FK = m.G1
	Fn217(m, FK+1375, ae+16, FH+494544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kE:
	aW = mR + 1
	aX = aV + E1
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if m2 == 0 {
		goto kF
	}
	Fl = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fm = *(*int32)(unsafe.Add(a, uint32(b)+256))
	m3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741824 <= m3 {
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = m3 + 1
kG:
	m4 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = m4
	m5 = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = m5 + 54
	Se = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Fl
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Fm
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = m5 + 44
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Se
	Fn = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+32)))
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+199)))
	Fo = *(*int32)(unsafe.Add(a, uint32(bn)))
	Fp = *(*int32)(unsafe.Add(a, uint32(m2)))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Fp + 8
	m7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = m7
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 196
	if Fo != 0 {
		goto kH
	}
	m8 = 20
kI:
	if m6 == 2 {
		goto kJ
	}
	m9 = m6
kK:
	if m9&1 != 0 {
		goto kL
	}
	na = 20
kM:
	nb = bn + na
	Fq = *(*int32)(unsafe.Add(a, uint32(nb)+4))
	Fr = *(*int32)(unsafe.Add(a, uint32(nb)+8))
	Fn708(m, b+232, b+184, Fq, Fr)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if nc != -1 {
		nj = nc
		goto kN
	}
	nd = b + 232
	ne = b + 184
	aY = b + 248
	Fs = int32(*(*uint8)(unsafe.Add(a, uint32(ne))))
	if Fs == 1 {
		goto kO
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ne)+4))
	Ft = *(*int32)(unsafe.Add(a, uint32(ad)))
	fg = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if 1 < uint32(Ft-fg) {
		fh = fg
		goto kP
	}
	nf = 1
	Fn255(m, ad, fg, 2, nf, nf)
	a = m.M
	Fu = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fh = Fu
kP:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = fh + 2
	Fv = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	Fw = 8250
	*(*uint16)(unsafe.Add(a, uint32(Fv+fh))) = uint16(Fw)
	Fx = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if Fx != 0 {
		goto kQ
	}
	ng = -1
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = ng
	Fy = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	Fz = *(*int32)(unsafe.Add(a, uint32(aY)))
	FA = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	Fn621(m, nd, Fy, Fz, ad, FA)
	a = m.M
	FB = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = FB + 1
	FC = *(*int32)(unsafe.Add(a, uint32(nd)))
	if FC != ng {
		goto kR
	}
	FD = 1
	*(*uint8)(unsafe.Add(a, uint32(ad)+24)) = uint8(FD)
kR:
	ni = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if ni == -1 {
		goto kS
	}
	nj = ni
kN:
	Sf = *(*int64)(unsafe.Add(a, uint32(b)+236))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = Sf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nj
	Fn367(m, b+392)
	a = m.M
	Fn578(m, b+216)
	a = m.M
	goto q
kT:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = fe
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = F
	E7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+108)))
	if E7 == 2 {
		goto kU
	}
	E8 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if E8 != 1 {
		t = F
		x = O
		y = aV
		goto f
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fa = m.G0
	h = Fa - 64
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b + 200
	Fb = m.G2
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = base.I64_extend_i32_u(Fb+46)<<32 | base.I64_extend_i32_u(h+12)
	Fc = m.G1
	Fn214(m, h+52, Fc+30066, h+16)
	a = m.M
	Fd = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ff = *(*int32)(unsafe.Add(a, uint32(Fd)))
	mU = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < mU {
		mV = ff
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = mU + 1
	Fe = *(*int32)(unsafe.Add(a, uint32(h)+12))
	Ff = *(*int32)(unsafe.Add(a, uint32(Fe)))
	mV = Ff
kV:
	Fg = *(*int32)(unsafe.Add(a, uint32(E9+4)))
	Fn775(m, h+32, Fg)
	a = m.M
	mW = 0
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = mW
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = mW
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = mV
	Sc = *(*int64)(unsafe.Add(a, uint32(h)+52))
	*(*int64)(unsafe.Add(a, uint32(h)+20)) = Sc
	Fh = *(*int32)(unsafe.Add(a, uint32(h)+60))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = Fh
	mX = h + 16
	Fn548(m, b+248, mX)
	a = m.M
	Fn422(m, mX)
	a = m.M
	m.G0 = h + 64
	Fn626(m, b+48, b+248)
	a = m.M
	goto q
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = mT
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mS
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = r
	E1 = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+33)))
	E2 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	E3 = *(*int32)(unsafe.Add(a, uint32(k+20)))
	E4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	E5 = *(*int32)(unsafe.Add(a, uint32(cC)))
	Fn574(m, b+248, E2, E3, b+192, E4, bn, l4, E5)
	a = m.M
	E6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if E6 == 0 {
		goto kE
	}
	R8 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	R9 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = R9
	Sa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Sa
	Sb = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Sb
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R8
	Fn626(m, b+48, b+392)
	a = m.M
	goto q
b5:
	EU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	EV = int32(*(*uint8)(unsafe.Add(a, uint32(EU)+87)))
	if EV&16 != 0 {
		goto kW
	}
	EW = m.G6
	mN = *(*int32)(unsafe.Add(a, uint32(EW)))
	if 1073741823 < mN {
		goto kX
	}
	EX = m.G6
	*(*int32)(unsafe.Add(a, uint32(EX))) = mN + 1
kX:
	EY = m.G6
	Fn274(m, b+256, g, EY)
	a = m.M
kY:
	R4 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	R5 = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = R5
	R6 = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = R6
	R7 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = R7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = R4
	Fn626(m, b+48, b+392)
	a = m.M
	goto aA
kA:
	Fn189(m, b+392)
	a = m.M
	goto kB
kz:
	mJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mJ {
		goto kZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = mJ + 1
kZ:
	EN = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = EN
	R1 = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R1
	R2 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R2
	R3 = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R3
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mI
	EO = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if uint32(EO) <= uint32(O) {
		goto b5
	}
	EP = *(*int32)(unsafe.Add(a, uint32(mF)))
	bX = EP + O*36
	cD = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	if cD != g {
		goto b5
	}
	mK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741824 <= mK {
		mL = cD
		goto k0
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = mK + 1
	EQ = *(*int32)(unsafe.Add(a, uint32(bX)+20))
	mL = EQ
k0:
	ER = *(*int32)(unsafe.Add(a, uint32(bX)+28))
	ES = *(*int32)(unsafe.Add(a, uint32(bX)+24))
	r = mL
	bn = bX
	mR = O
	mS = ES
	mT = ER
	goto b4
k1:
	F = *(*int32)(unsafe.Add(a, uint32(b)+252))
	fd = *(*int32)(unsafe.Add(a, uint32(b)+256))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+260))
	mP = Fn573(m, k+24, fd, fe)
	a = m.M
	if mP == 0 {
		goto kT
	}
	cE = *(*int32)(unsafe.Add(a, uint32(mP)))
	mQ = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if uint32(mQ) <= uint32(cE) {
		goto kD
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(mF)))
	r = F
	bn = E0 + cE*36
	mR = cE
	mS = fd
	mT = fe
	goto b4
kW:
	mO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < mO {
		goto k2
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = mO + 1
k2:
	Fn572(m, b+248, g)
	a = m.M
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if EZ == 0 {
		goto k1
	}
	goto kY
kU:
	mY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741824 <= mY {
		goto k3
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = mY + 1
k3:
	mZ = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = mZ
	Fi = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = Fi + 54
	Fn707(m, b+248, mE, b+200, b+196, l4, cC, fb, b+184)
	a = m.M
	Fj = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Fj != -1 {
		Fk = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Fk
		Sd = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = Sd
		Fn578(m, b+392)
		a = m.M
		goto q
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = mZ
	if cF == 0 {
		t = F
		x = O
		y = aV
		goto f
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < m0 {
		t = F
		x = O
		y = aV
		goto f
	}
	m1 = m0 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = m1
	if m1 != 0 {
		t = F
		x = O
		y = aV
		goto f
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
	t = F
	x = O
	y = aV
	goto f
kS:
	cG = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	cH = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	Sg = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = Sg
	if cH == 0 {
		goto T
	}
	nq = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < nq {
		goto T
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = nr
	if nr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
T:
	if cG == 0 {
		goto U
	}
	ns = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < ns {
		goto U
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = nt
	if nt != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
U:
	cI = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	*(*int32)(unsafe.Add(a, uint32(l4)+212)) = m4
	if cI == 0 {
		t = r
		x = aW
		y = aX
		goto f
	}
	nu = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < nu {
		t = r
		x = aW
		y = aX
		goto f
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = nv
	if nv != 0 {
		t = r
		x = aW
		y = aX
		goto f
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	t = r
	x = aW
	y = aX
	goto f
kF:
	FF = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[19])))
	if 0 < FG {
		goto k4
	}
	Fn224(m, r)
	a = m.M
V:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+196))
	nm = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < nm {
		goto b6
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = nn
	if nn != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
b6:
	no = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < no {
		bY = aW
		bo = aX
		goto j
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = np
	if np == 0 {
		nD = aW
		nE = aX
		goto b2
	}
	bY = aW
	bo = aX
	goto j
kH:
	m8 = m7
	goto kI
kJ:
	m9 = Fn
	goto kK
kL:
	na = m8
	goto kM
kQ:
	FE = m.G1
	Fn768(m, FE+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
kO:
	nh = m.G1
	Fn296(m, nh+211340, 40, nh+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k4:
	nk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < nk {
		goto V
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = nl
	if nl != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto V
kC:
	nx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < nx {
		goto S
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ny
	if ny != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto S
fy:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if ah == 0 {
		goto k5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ah
	F8 = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	Fn701(m, b+248, l3, 1, F8)
	a = m.M
	t9 = *(*int64)(unsafe.Add(a, uint32(b)+252))
	nN = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if nN != -1 {
		fp = nN
		g4 = t9
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t9
	Fn714(m, b+248, c+4, b+232, l4, b+64)
	a = m.M
	F9 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if F9 != 1 {
		goto k6
	}
	Sq = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Sq
	Sr = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Sr
	Ss = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Ss
	St = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = St
	Fn623(m, b+392, b+432)
	a = m.M
	Su = *(*int64)(unsafe.Add(a, uint32(b)+396))
	Ga = *(*int32)(unsafe.Add(a, uint32(b)+392))
	fp = Ga
	g4 = Su
b7:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g4
	*(*int32)(unsafe.Add(a, uint32(l0))) = fp
	nU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < nU {
		goto a
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = nV
	if nV != 0 {
		goto a
	}
k7:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto a
k6:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if nR == -1 {
		goto k8
	}
	Sw = *(*int64)(unsafe.Add(a, uint32(b)+256))
	fp = nR
	g4 = Sw
	goto b7
k5:
	fo = b + 248
	Gb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Gc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	Gd = m.G0
	aZ = Gd - 16
	m.G0 = aZ
	Ge = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Gf = m.G15
	if fn == Gf {
		goto k9
	}
	Gg = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Gg&255 != 0 {
		goto la
	}
	if Ge != 0 {
		goto lb
	}
	nO = 0
lc:
	Fn594(m, l4+144, nO, Gb, Gc, fn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo))) = -1
b8:
	m.G0 = aZ + 16
	Gi = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Gi == -1 {
		goto ld
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Gj
	Sv = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Sv
	goto a
k9:
	*(*int32)(unsafe.Add(a, uint32(fo))) = -1
	goto b8
la:
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = 40
	nP = m.G1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = nP + 54873
	Gh = m.G2
	nQ = 8
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = base.I64_extend_i32_u(Gh+nQ)<<32 | base.I64_extend_i32_u(aZ)
	Fn214(m, fo, nP+3861, aZ+nQ)
	a = m.M
	goto b8
lb:
	nO = l4 + 212
	goto lc
ld:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
k8:
	Sx = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Sx
	Fn703(m, l0, b+248)
	a = m.M
	nS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < nS {
		goto a
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = nT
	if nT != 0 {
		goto a
	}
	goto k7
fw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto fx
fu:
	GF = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = GF
	SA = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = SA
	GG = m.G24
	n7 = *(*int32)(unsafe.Add(a, uint32(GG)))
	if 1073741823 < n7 {
		goto a
	}
	GH = m.G24
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(GH))) = n8
	if n8 != 0 {
		goto a
	}
	GI = m.G24
	m.Env.X_Py_Dealloc(m, GI)
	a = m.M
	goto a
aL:
	Fn394(m, b+432, cK)
	a = m.M
	fs = *(*int32)(unsafe.Add(a, uint32(b)+436))
	GC = *(*int32)(unsafe.Add(a, uint32(b)+440))
	Fn715(m, b+248, l3, fs, GC)
	a = m.M
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if n6 == -1 {
		goto le
	}
	Sz = *(*int64)(unsafe.Add(a, uint32(b)+252))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Sz
	*(*int32)(unsafe.Add(a, uint32(l0))) = n6
	GD = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if GD == 0 {
		goto a
	}
	m.Env.Free(m, fs)
	a = m.M
	goto a
fq:
	*(*int32)(unsafe.Add(a, uint32(fr))) = -1
	goto aM
fr:
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = 40
	n2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a0))) = n2 + 54873
	Gx = m.G2
	n3 = 8
	*(*int64)(unsafe.Add(a, uint32(a0)+8)) = base.I64_extend_i32_u(Gx+n3)<<32 | base.I64_extend_i32_u(a0)
	Fn214(m, fr, n2+3861, a0+n3)
	a = m.M
	goto aM
fs:
	n1 = l4 + 212
	goto ft
le:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	GE = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if GE == 0 {
		goto a
	}
	m.Env.Free(m, fs)
	a = m.M
	goto a
W:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = g5
	*(*int32)(unsafe.Add(a, uint32(l0))) = fu
	goto a
fo:
	G7 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G7
	SI = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = SI
	G8 = m.G16
	oh = *(*int32)(unsafe.Add(a, uint32(G8)))
	if 1073741823 < oh {
		goto a
	}
	G9 = m.G16
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(G9))) = oi
	if oi != 0 {
		goto a
	}
	Ha = m.G16
	m.Env.X_Py_Dealloc(m, Ha)
	a = m.M
	goto a
fi:
	GY = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	Fn701(m, b+248, l3, 1, GY)
	a = m.M
	ua = *(*int64)(unsafe.Add(a, uint32(b)+252))
	of = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if of != -1 {
		fu = of
		g5 = ua
		goto W
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ua
	Fn716(m, b+248, c+4, l2, l4, b+64)
	a = m.M
	GZ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if GZ != 1 {
		goto lf
	}
	SB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = SB
	SC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = SC
	SD = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = SD
	SE = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = SE
	Fn623(m, b+392, b+432)
	a = m.M
	SF = *(*int64)(unsafe.Add(a, uint32(b)+396))
	G3 = *(*int32)(unsafe.Add(a, uint32(b)+392))
	fu = G3
	g5 = SF
	goto W
fk:
	*(*int32)(unsafe.Add(a, uint32(ft))) = -1
	goto aK
fl:
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = 40
	ob = m.G1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ob + 54873
	GT = m.G2
	oc = 8
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = base.I64_extend_i32_u(GT+oc)<<32 | base.I64_extend_i32_u(a1)
	Fn214(m, ft, ob+3861, a1+oc)
	a = m.M
	goto aK
fm:
	oa = l4 + 212
	goto fn
lf:
	og = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if og != -1 {
		SG = *(*int64)(unsafe.Add(a, uint32(b)+256))
		fu = og
		g5 = SG
		goto W
	}
	SH = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = SH
	Fn703(m, l0, b+248)
	a = m.M
	goto a
N:
	Hn = m.G1
	Ho = m.G1
	Fn296(m, Ho+76355, 43, Hn+494672)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lg:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ff:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	Hl = m.G1
	Hm = m.G1
	Fn217(m, Hm+69374, 41, Hl+502176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	oj = bq + 1
	goto e8
fe:
	Hj = *(*int32)(unsafe.Add(a, uint32(P)+8))
	Fn621(m, l0, Hj+8, l2, l3, l4)
	a = m.M
	os = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+136)))
	Hk = os - base.B2i32(os != 0)
	*(*uint8)(unsafe.Add(a, uint32(l4)+136)) = uint8(Hk)
	Fn417(m, l4, ok, on)
	a = m.M
	goto fh
fb:
	fx = m.Env.Malloc(m, int32(8))
	a = m.M
	if fx == 0 {
		goto lg
	}
	Hg = m.G1
	*(*int32)(unsafe.Add(a, uint32(fx))) = Hg + 43110
	fy = fx
	oq = 41
	goto fg
e9:
	om = 0
	goto fa
fc:
	fv = oo
	goto fd
eZ:
	cO = m.G1
	Hy = m.G0
	br = Hy - 16
	m.G0 = br
	SL = *(*int64)(unsafe.Add(a, uint32(cO)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(br)+4)) = SL
	Hz = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(br))) = br + 15
	if Hz != 2 {
		goto lh
	}
	ox = cO + 511180
li:
	m.G0 = br + 16
	HB = *(*int32)(unsafe.Add(a, uint32(ox)))
	Fn389(m, b+248, cN, HB)
	a = m.M
	HC = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if HC != 0 {
		goto lj
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cP
	oy = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if oy == 0 {
		goto lk
	}
	Fn693(m, l0, oy+8, b+64, l3, l4)
	a = m.M
ll:
	oz = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < oz {
		goto a
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = oA
	if oA != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	goto a
e0:
	*(*int32)(unsafe.Add(a, uint32(fz))) = -1
	goto aJ
e1:
	*(*int32)(unsafe.Add(a, uint32(a2)+4)) = 40
	ov = m.G1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ov + 54873
	Hv = m.G2
	ow = 8
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = base.I64_extend_i32_u(Hv+ow)<<32 | base.I64_extend_i32_u(a2)
	Fn214(m, fz, ov+3861, a2+ow)
	a = m.M
	goto aJ
e2:
	ou = l4 + 212
	goto e3
e4:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
lh:
	HA = Fn272(m, cO+511176, br)
	a = m.M
	ox = HA
	goto li
lj:
	SM = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = SM
	SN = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = SN
	SO = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = SO
	SP = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = SP
	Fn623(m, b+392, b+432)
	a = m.M
	SQ = *(*int64)(unsafe.Add(a, uint32(b)+392))
	HD = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = HD
	*(*int64)(unsafe.Add(a, uint32(l0))) = SQ
	goto a
lk:
	Fn690(m, l0, b+64, l3, l4)
	a = m.M
	goto ll
eX:
	Fn194(m, 1, 38)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lm:
	SY = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = SY
	SZ = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = SZ
	S0 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = S0
	S1 = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = S1
	Fn623(m, b+248, b+432)
	a = m.M
	S2 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	HR = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = HR
	*(*int64)(unsafe.Add(a, uint32(l0))) = S2
	goto a
eT:
	HK = m.G1
	Fn453(m, b+248, HK+604596, b+432)
	a = m.M
	HL = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if HL != 0 {
		goto lm
	}
	HM = *(*int32)(unsafe.Add(a, uint32(b)+252))
	oC = HM
	goto eU
eW:
	Fn693(m, l0, oD+8, l2, l3, l4)
	a = m.M
	goto a
eS:
	HU = *(*int32)(unsafe.Add(a, uint32(b)+256))
	switch HU {
	default:
	case 1:
		goto ln
	case 2:
		goto lo
	case 3:
		goto lp
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(b)+264))
	HV = m.G0
	ai = HV - 48
	m.G0 = ai
	ub = g6 >> 63
	g7 = g6 ^ ub - ub
	if uint64(g7) < 10000 {
		fD = 20
		dB = g7
		goto lq
	}
	fC = 20
	dA = g7
lr:
	oF = ai + 8 + fC
	oG = -4
	HW = m.G1
	oH = HW + 489912
	uc = 10000
	g8 = base.I64_div_u_s(dA, uc)
	oI = base.I32_wrap_i64(dA - g8*uc)
	oJ = 65535
	oK = 100
	oL = base.I32_div_u_s(oI&oJ, oK)
	oM = 1
	HX = int32(*(*uint16)(unsafe.Add(a, uint32(oH+oL<<(uint(oM)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(oF+oG))) = uint16(HX)
	HY = int32(*(*uint16)(unsafe.Add(a, uint32(oH+(oI-oL*oK)&oJ<<(uint(oM)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(oF+-2))) = uint16(HY)
	oN = fC + oG
	if 99999999 < uint64(dA) {
		fC = oN
		dA = g8
		goto lr
	}
	fD = oN
	dB = g8
lq:
	if 99 < uint64(dB) {
		goto ls
	}
	fE = fD
	cQ = base.I32_wrap_i64(dB)
lt:
	if uint32(cQ) < 10 {
		goto lu
	}
	oT = fE + -2
	H1 = m.G1
	H2 = int32(*(*uint16)(unsafe.Add(a, uint32(H1+489912+cQ<<1))))
	*(*uint16)(unsafe.Add(a, uint32(ai+8+oT))) = uint16(H2)
	fF = oT
lv:
	if -1 < g6 {
		cR = fF
		goto lw
	}
	oV = fF + -1
	H4 = 45
	*(*uint8)(unsafe.Add(a, uint32(ai+8+oV))) = uint8(H4)
	cR = oV
lw:
	b1 = 20 - cR
	H5 = *(*int32)(unsafe.Add(a, uint32(l3)))
	cS = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(b1) <= uint32(H5-cS) {
		goto lx
	}
	oW = 1
	Fn255(m, l3, cS, b1, oW, oW)
	a = m.M
	H6 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	cT = H6
ly:
	if b1 == 0 {
		fG = cT
		goto b9
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	base.MemoryCopy(m, H7+cT, ai+8+cR, b1)
	fG = cT
b9:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = fG + b1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = ai + 48
	goto a
lp:
	fH = b + 248
	Ia = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Ib = *(*int32)(unsafe.Add(a, uint32(c+12)))
	Ic = m.G0
	a4 = Ic - 16
	m.G0 = a4
	Id = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	Ie = m.G15
	if fB == Ie {
		goto lz
	}
	If = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if If&255 != 0 {
		goto lA
	}
	if Id != 0 {
		goto lB
	}
	o0 = 0
lC:
	Fn594(m, l4+144, o0, Ia, Ib, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fH))) = -1
ca:
	m.G0 = a4 + 16
	Ih = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ih == -1 {
		goto lD
	}
	Ii = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ii
	S9 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S9
	goto a
lo:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
ln:
	cU = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn426(m, b+248, cU)
	a = m.M
	H8 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	oX = *(*int32)(unsafe.Add(a, uint32(b)+252))
	H9 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn718(m, l0, l3, oX, H9)
	a = m.M
	if H8 < 1 {
		goto lE
	}
	m.Env.Free(m, oX)
	a = m.M
lE:
	oY = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < oY {
		goto a
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = oZ
	if oZ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
	goto a
ls:
	oO = fD + -2
	HZ = m.G1
	oP = base.I32_wrap_i64(dB)
	oQ = 65535
	oR = 100
	oS = base.I32_div_u_s(oP&oQ, oR)
	H0 = int32(*(*uint16)(unsafe.Add(a, uint32(HZ+489912+(oP-oS*oR)&oQ<<1))))
	*(*uint16)(unsafe.Add(a, uint32(ai+8+oO))) = uint16(H0)
	fE = oO
	cQ = oS
	goto lt
lu:
	oU = fE + -1
	H3 = cQ | 48
	*(*uint8)(unsafe.Add(a, uint32(ai+8+oU))) = uint8(H3)
	fF = oU
	goto lv
lx:
	if cR == 20 {
		fG = cS
		goto b9
	}
	cT = cS
	goto ly
lz:
	*(*int32)(unsafe.Add(a, uint32(fH))) = -1
	goto ca
lA:
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = 40
	o1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(a4))) = o1 + 54873
	Ig = m.G2
	o2 = 8
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = base.I64_extend_i32_u(Ig+o2)<<32 | base.I64_extend_i32_u(a4)
	Fn214(m, fH, o1+3861, a4+o2)
	a = m.M
	goto ca
lB:
	o0 = l4 + 212
	goto lC
lD:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
X:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = f2
	TJ = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = 0
	JZ = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = JZ + 44
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = TJ
	qg = b + 432
	Fn690(m, l0, qg, l3, l4)
	a = m.M
	Fn367(m, b+248)
	a = m.M
	Fn402(m, qg)
	a = m.M
	goto a
h:
	JV = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if JV == 0 {
		goto i
	}
	bA = *(*int32)(unsafe.Add(a, uint32(b)+456))
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if f1 == 0 {
		goto lF
	}
	qd = *(*int32)(unsafe.Add(a, uint32(bA)))
	if qd == 0 {
		goto lG
	}
	m.T0[qd].(func(*base.Module, int32))(m, f1)
	a = m.M
lG:
	JW = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if JW == 0 {
		goto i
	}
	m.Env.Free(m, f1)
	a = m.M
i:
	if a7 != 0 {
		f2 = a7
		goto X
	}
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
lH:
	pU = m.G1
	c1 = b + 432
	Jl = int32(*(*uint8)(unsafe.Add(a, uint32(c1)+28)))
	if Jl == 3 {
		goto lI
	}
	Jm = Fn615(m, c1)
	a = m.M
	fU = Jm
lJ:
	Jp = *(*int32)(unsafe.Add(a, uint32(fU)))
	Jq = int32(*(*uint8)(unsafe.Add(a, uint32(pU)+uint32(_consts[22]))))
	if Jq != 3 {
		goto lK
	}
	pX = pU + 514284
lL:
	pY = *(*int32)(unsafe.Add(a, uint32(Jp)+4))
	pZ = *(*int32)(unsafe.Add(a, uint32(pX)))
	if pY == pZ {
		goto cb
	}
	Jv = m.Env.PyType_IsSubtype(m, pY, pZ)
	a = m.M
	if Jv != 0 {
		goto cb
	}
	p0 = m.G1
	Jw = int32(*(*uint8)(unsafe.Add(a, uint32(p0)+uint32(_consts[22]))))
	if Jw != 3 {
		goto lM
	}
	p2 = p0 + 514284
lN:
	c4 = *(*int32)(unsafe.Add(a, uint32(p2)))
	b4 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < b4 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = b4 + 1
	if b4 == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = b4
	if b4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 4294967296
	JB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = JB + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = b + 216
	JC = Fn438(m, b+432, b+232)
	a = m.M
	if JC != 0 {
		goto lO
	}
	TA = *(*int64)(unsafe.Add(a, uint32(b)+220))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = TA
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = p3
	*(*int64)(unsafe.Add(a, uint32(b)+276)) = 0
	p4 = -1
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = p4
	if p3 == p4 {
		goto lP
	}
	p5 = 0
lQ:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = p5
	JD = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+156)))
	if JD != 0 {
		goto lR
	}
	Fn422(m, b+248)
	a = m.M
	a7 = 0
	goto h
cc:
	I2 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if I2 == 0 {
		goto lS
	}
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(b3)
	Tm = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Tm
	Tn = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Tn
	To = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = To
	Tp = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Tp
	if b3 != 0 {
		goto cd
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I4 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fQ = I4
	fR = I3 << 2
lT:
	if fR == 0 {
		goto lU
	}
	I5 = *(*int32)(unsafe.Add(a, uint32(fQ)))
	I6 = Fn556(m, I5+8)
	a = m.M
	if I6 == 0 {
		fQ = fQ + 4
		fR = fR + -4
		goto lT
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	I7 = *(*int32)(unsafe.Add(a, uint32(o7)))
	I8 = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(I8)
	I9 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if I9 != 0 {
		goto lV
	}
	Fn452(m, b+248, I7+8, l2, l4)
	a = m.M
lW:
	Jd = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Jd != 0 {
		goto lX
	}
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(fS)
	Je = *(*int32)(unsafe.Add(a, uint32(b)+252))
	a7 = Je
	goto h
lY:
	pL = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bv = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	pM = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pM {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = pM + 1
lZ:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bv
	I0 = Fn318(m, pL, l2, b+232)
	a = m.M
	pN = I0 & 255
	if pN != 39 {
		pO = pN
		goto l0
	}
	I1 = Fn319(m, pL, l2)
	a = m.M
	pO = I1 & 255
l0:
	pP = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pP {
		goto ce
	}
	pQ = pP + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pQ
	if pQ != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ce:
	Fn320(m, b+248, pO, l2, l4)
	a = m.M
	goto cc
l1:
	IW = m.G1
	IX = m.G0
	pK = 32
	ak = IX - pK
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = o6
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = fI
	IY = m.G2
	ud = base.I64_extend_i32_u(IY+pK) << 32
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = ud | base.I64_extend_i32_u(ak+8)
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = ud | base.I64_extend_i32_u(ak+12)
	IZ = m.G1
	Fn217(m, IZ+1375, ak+16, IW+493392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	pe = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if pe != 0 {
		cV = pe
		goto l2
	}
	Fn557(m, b2, l4)
	a = m.M
	Iq = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	cV = Iq
l2:
	fJ = cV & 255
	pf = 1
	if uint32(pf) < uint32(fJ) {
		goto l3
	}
	pg = pf
l4:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(pg)
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = fK
	ph = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ph == fK {
		goto l5
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = b + 400
	fL = Ir
	pi = ph << 2
l6:
	Is = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Is != 0 {
		goto l7
	}
	It = *(*int32)(unsafe.Add(a, uint32(fL)))
	Fn452(m, b+392, It+8, l2, l4)
	a = m.M
l8:
	Iw = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if Iw == 0 {
		goto l9
	}
	cW = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if uint32(cW) < 5 {
		goto ma
	}
	pp = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if pp != cW {
		pq = pp
		goto mb
	}
	Fn558(m, b+248)
	a = m.M
	Ix = *(*int32)(unsafe.Add(a, uint32(b)+252))
	pq = Ix
mb:
	Iy = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cX = Iy + pq<<5
	Te = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	*(*int64)(unsafe.Add(a, uint32(cX)+24)) = Te
	Tf = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(cX)+16)) = Tf
	Tg = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(cX)+8)) = Tg
	Th = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(cX))) = Th
	Iz = *(*int32)(unsafe.Add(a, uint32(b)+252))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = Iz + 1
mc:
	pt = pi + -4
	if pt != 0 {
		fL = fL + 4
		pi = pt
		goto l6
	}
l5:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(cV)
	if fJ == 0 {
		goto md
	}
	ID = *(*int32)(unsafe.Add(a, uint32(b)+256))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+384))
	IE = base.B2i32(4 < uint32(cZ))
	if 4 < uint32(cZ) {
		goto me
	}
	pu = b + 256
mf:
	IF = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 4 < uint32(cZ) {
		goto mg
	}
	pv = cZ
mh:
	Fn559(m, b+72, pu, pv)
	a = m.M
	Fn560(m, b+248)
	a = m.M
	goto s
eQ:
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if o5 == 0 {
		goto mi
	}
	fI = *(*int32)(unsafe.Add(a, uint32(o5)))
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(o6) <= uint32(fI) {
		goto l1
	}
	In = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o7 = In + fI<<2
	o8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < o8 {
		goto cf
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = o9
	if o9 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cf:
	Io = *(*int32)(unsafe.Add(a, uint32(o7)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	pa = 1
	if uint32(pa) < uint32(b3) {
		goto mj
	}
	pb = pa
mk:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(pb)
	Ip = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Ip != 0 {
		goto lY
	}
	Fn452(m, b+248, Io+8, l2, l4)
	a = m.M
	goto cc
mi:
	pc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < pc {
		goto r
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = pd
	if pd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto r
mj:
	pb = b3
	goto mk
l3:
	pg = fJ
	goto l4
cg:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(pJ)
	Fn560(m, b+248)
	a = m.M
	f2 = pI
	goto X
l9:
	IV = *(*int32)(unsafe.Add(a, uint32(b)+396))
	pI = IV
	pJ = cV
	goto cg
l7:
	pj = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bt = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	pk = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < pk {
		goto ml
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = pk + 1
ml:
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bt
	Iu = Fn318(m, pj, l2, b+432)
	a = m.M
	pl = Iu & 255
	if pl != 39 {
		pm = pl
		goto mm
	}
	Iv = Fn319(m, pj, l2)
	a = m.M
	pm = Iv & 255
mm:
	pn = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < pn {
		goto ch
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = po
	if po != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
ch:
	Fn320(m, b+392, pm, l2, l4)
	a = m.M
	goto l8
ma:
	if cW != 4 {
		pr = cW
		fM = b + 384
		ps = b + 256
		goto mn
	}
	Fn558(m, b+248)
	a = m.M
	IA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	IB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	pr = IA
	fM = b + 248 | 4
	ps = IB
mn:
	cY = ps + pr<<5
	Ti = *(*int64)(unsafe.Add(a, uint32(aj)+24))
	*(*int64)(unsafe.Add(a, uint32(cY)+24)) = Ti
	Tj = *(*int64)(unsafe.Add(a, uint32(aj)+16))
	*(*int64)(unsafe.Add(a, uint32(cY)+16)) = Tj
	Tk = *(*int64)(unsafe.Add(a, uint32(aj)+8))
	*(*int64)(unsafe.Add(a, uint32(cY)+8)) = Tk
	Tl = *(*int64)(unsafe.Add(a, uint32(aj)))
	*(*int64)(unsafe.Add(a, uint32(cY))) = Tl
	IC = *(*int32)(unsafe.Add(a, uint32(fM)))
	*(*int32)(unsafe.Add(a, uint32(fM))) = IC + 1
	goto mc
md:
	IG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	IH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fN = IG << 2
	fO = IH
mo:
	if fN == 0 {
		goto ci
	}
	II = *(*int32)(unsafe.Add(a, uint32(fO)))
	IJ = Fn556(m, II+8)
	a = m.M
	if IJ == 0 {
		fN = fN + -4
		fO = fO + 4
		goto mo
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	IK = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(IK)
	px = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if px == 0 {
		goto cj
	}
	IL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fP = IL
	py = px << 2
mp:
	IM = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if IM != 0 {
		goto mq
	}
	IN = *(*int32)(unsafe.Add(a, uint32(fP)))
	Fn452(m, b+432, IN+8, l2, l4)
	a = m.M
mr:
	IQ = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if IQ != 0 {
		goto ms
	}
	IR = *(*int32)(unsafe.Add(a, uint32(b)+436))
	pI = IR
	pJ = pw
	goto cg
me:
	pu = ID
	goto mf
mg:
	pv = IF
	goto mh
ci:
	IS = *(*int32)(unsafe.Add(a, uint32(b)+256))
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	IT = base.B2i32(4 < uint32(c0))
	if 4 < uint32(c0) {
		goto mt
	}
	pG = b + 256
mu:
	IU = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 4 < uint32(c0) {
		goto mv
	}
	pH = c0
mw:
	Fn562(m, l4, pG, pH)
	a = m.M
	Fn560(m, b+248)
	a = m.M
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
cj:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(pw)
	goto ci
mq:
	pz = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	bu = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	pA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < pA {
		goto mx
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = pA + 1
mx:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = bu
	IO = Fn318(m, pz, l2, b+232)
	a = m.M
	pB = IO & 255
	if pB != 39 {
		pC = pB
		goto my
	}
	IP = Fn319(m, pz, l2)
	a = m.M
	pC = IP & 255
my:
	pD = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < pD {
		goto ck
	}
	pE = pD + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = pE
	if pE != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ck:
	Fn320(m, b+432, pC, l2, l4)
	a = m.M
	goto mr
ms:
	Fn561(m, b+432)
	a = m.M
	pF = py + -4
	if pF != 0 {
		fP = fP + 4
		py = pF
		goto mp
	}
	goto cj
mt:
	pG = IS
	goto mu
mv:
	pH = IU
	goto mw
cd:
	Tq = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Tq
	Tr = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Tr
	Ts = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Ts
	Tt = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Tt
	goto s
cl:
	if pR&255 == 0 {
		goto lH
	}
	goto cd
lS:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(b3)
	Jf = *(*int32)(unsafe.Add(a, uint32(b)+252))
	f2 = Jf
	goto X
lV:
	Jb = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Jc = Fn334(m, Jb, l2)
	a = m.M
	Fn320(m, b+248, Jc&255, l2, l4)
	a = m.M
	goto lW
lU:
	Ja = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	pR = Ja
	goto cl
lX:
	Fn561(m, b+248)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(fS)
	pR = fS
	goto cl
mz:
	Fn656(m, b+392, b+432)
	a = m.M
	Jk = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Jk
	Tz = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Tz
	Fn659(m, b+248)
	a = m.M
	goto a
eR:
	Jj = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(pS)+8)) = Jj
	Ty = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(pS))) = Ty
	m.G0 = u + 32
	goto mz
lI:
	Jn = *(*int32)(unsafe.Add(a, uint32(c1)+16))
	if Jn != 1 {
		goto mA
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(c1)+20))
	if Jo == 0 {
		fU = b + 456
		goto lJ
	}
mA:
	pV = m.G1
	Fn296(m, pV+211340, 40, pV+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lO:
	f0 = m.G1
	JT = m.G0
	H = JT - 32
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(H))) = f0 + 461977
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = f0 + 495508
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = b + 479
	qb = m.G2
	ue = 32
	qc = 8
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = base.I64_extend_i32_u(qb+28)<<(uint(ue)%64) | base.I64_extend_i32_u(H+qc)
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = base.I64_extend_i32_u(qb+qc)<<(uint(ue)%64) | base.I64_extend_i32_u(H)
	JU = m.G1
	Fn217(m, JU+3518, H+16, f0+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mB:
	JS = m.G1
	Fn225(m, b+256, JS+41898, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
mC:
	JR = m.G1
	Fn225(m, b+256, JR+41898, 36)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
lK:
	Jr = m.G0
	pW = 16
	bw = Jr - pW
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+12)) = 0
	c2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(bw)+8)) = c2 + 514988
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = c2 + 68004
	Js = m.G2
	Fn196(m, b+248, c2+514244, Js+20, c2+41898, 36, bw+4)
	a = m.M
	m.G0 = bw + pW
	Jt = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Jt != 0 {
		goto mC
	}
	Ju = *(*int32)(unsafe.Add(a, uint32(b)+252))
	pX = Ju
	goto lL
cb:
	by = l4 + 144
	bz = *(*int32)(unsafe.Add(a, uint32(fU)))
	p8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < p8 {
		goto mD
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = p8 + 1
mD:
	a6 = b + 248
	Fn526(m, a6, bz+36)
	a = m.M
	JN = int32(*(*uint8)(unsafe.Add(a, uint32(by)+12)))
	if JN != 0 {
		goto mE
	}
	Fn422(m, a6)
	a = m.M
mF:
	fZ = 0
	p9 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < p9 {
		a7 = fZ
		goto h
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = qa
	if qa != 0 {
		a7 = fZ
		goto h
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	a7 = fZ
	goto h
lM:
	Jx = m.G0
	p1 = 16
	bx = Jx - p1
	m.G0 = bx
	*(*int32)(unsafe.Add(a, uint32(bx)+12)) = 0
	c3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(bx)+8)) = c3 + 514988
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = c3 + 68004
	Jy = m.G2
	Fn196(m, b+248, c3+514244, Jy+20, c3+41898, 36, bx+4)
	a = m.M
	m.G0 = bx + p1
	Jz = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Jz != 0 {
		goto mB
	}
	JA = *(*int32)(unsafe.Add(a, uint32(b)+252))
	p2 = JA
	goto lN
lP:
	p5 = 2
	goto lQ
lR:
	fV = *(*int32)(unsafe.Add(a, uint32(l4)+152))
	JE = *(*int32)(unsafe.Add(a, uint32(l4)+144))
	if fV != JE {
		goto cm
	}
	c5 = l4 + 144
	JF = m.G0
	a5 = JF - 16
	m.G0 = a5
	fW = 4
	p6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	JG = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	p7 = p6 << 1
	if uint32(fW) < uint32(p7) {
		goto mG
	}
	fX = fW
mH:
	Fn259(m, a5+fW, p6, JG, fX, 4, 36)
	a = m.M
	JH = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if JH != 1 {
		goto mI
	}
	JI = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	JJ = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	Fn257(m, JI, JJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	*(*int32)(unsafe.Add(a, uint32(l4)+152)) = fV + 1
	JL = *(*int32)(unsafe.Add(a, uint32(l4)+148))
	b5 = JL + fV*36
	TB = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b5))) = TB
	TC = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = TC
	TD = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b5)+16)) = TD
	TE = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b5)+24)) = TE
	JM = *(*int32)(unsafe.Add(a, uint32(b)+280))
	*(*int32)(unsafe.Add(a, uint32(b5)+32)) = JM
	a7 = 0
	goto h
mG:
	fX = p7
	goto mH
mI:
	JK = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	*(*int32)(unsafe.Add(a, uint32(c5))) = fX
	*(*int32)(unsafe.Add(a, uint32(c5)+4)) = JK
	m.G0 = a5 + 16
	goto cm
mE:
	fY = *(*int32)(unsafe.Add(a, uint32(by)+8))
	JO = *(*int32)(unsafe.Add(a, uint32(by)))
	if fY != JO {
		goto mJ
	}
	Fn550(m, by)
	a = m.M
mJ:
	*(*int32)(unsafe.Add(a, uint32(by)+8)) = fY + 1
	JP = *(*int32)(unsafe.Add(a, uint32(by)+4))
	b6 = JP + fY*36
	TF = *(*int64)(unsafe.Add(a, uint32(a6)))
	*(*int64)(unsafe.Add(a, uint32(b6))) = TF
	TG = *(*int64)(unsafe.Add(a, uint32(a6)+8))
	*(*int64)(unsafe.Add(a, uint32(b6)+8)) = TG
	TH = *(*int64)(unsafe.Add(a, uint32(a6)+16))
	*(*int64)(unsafe.Add(a, uint32(b6)+16)) = TH
	TI = *(*int64)(unsafe.Add(a, uint32(a6)+24))
	*(*int64)(unsafe.Add(a, uint32(b6)+24)) = TI
	JQ = *(*int32)(unsafe.Add(a, uint32(a6)+32))
	*(*int32)(unsafe.Add(a, uint32(b6)+32)) = JQ
	goto mF
lF:
	JX = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[19])))
	if !(0 < JY) {
		Fn224(m, bA)
		a = m.M
		goto i
	}
	qe = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qe {
		goto i
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qf
	if qf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	goto i
eL:
	qi = b7
	goto eM
aI:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(b7)
	if b7 != 0 {
		goto mK
	}
	ga = f5
	gb = f6
mL:
	if ga == 0 {
		goto cn
	}
	J8 = *(*int32)(unsafe.Add(a, uint32(gb)))
	J9 = Fn556(m, J8+8)
	a = m.M
	if J9 == 0 {
		ga = ga + -4
		gb = gb + 4
		goto mL
	}
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	Ka = 2
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(Ka)
	if f4 == 0 {
		goto co
	}
	gc = f6
	qp = f5
mM:
	Kb = *(*int32)(unsafe.Add(a, uint32(gc)))
	Fn522(m, b+432, Kb+8, l2, l4)
	a = m.M
	Kc = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if Kc != 0 {
		goto mN
	}
	Kd = *(*int32)(unsafe.Add(a, uint32(b)+436))
	qw = Kd
	qx = qo
	goto eP
eO:
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if uint32(c6) < 5 {
		goto mO
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if qk != c6 {
		f8 = qk
		goto mP
	}
	Fn558(m, b+248)
	a = m.M
	J3 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	f8 = J3
mP:
	J4 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	c7 = J4 + f8<<5
	TK = *(*int64)(unsafe.Add(a, uint32(al)+24))
	*(*int64)(unsafe.Add(a, uint32(c7)+24)) = TK
	TL = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(c7)+16)) = TL
	TM = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(c7)+8)) = TM
	TN = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(c7))) = TN
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = f8 + 1
mQ:
	qn = qj + -4
	if qn != 0 {
		f7 = f7 + 4
		qj = qn
		goto eN
	}
	goto aI
mO:
	if c6 != 4 {
		ql = c6
		f9 = b + 384
		qm = b + 256
		goto mR
	}
	Fn558(m, b+248)
	a = m.M
	J5 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	J6 = *(*int32)(unsafe.Add(a, uint32(b)+256))
	ql = J5
	f9 = b + 248 | 4
	qm = J6
mR:
	c8 = qm + ql<<5
	TO = *(*int64)(unsafe.Add(a, uint32(al)+24))
	*(*int64)(unsafe.Add(a, uint32(c8)+24)) = TO
	TP = *(*int64)(unsafe.Add(a, uint32(al)+16))
	*(*int64)(unsafe.Add(a, uint32(c8)+16)) = TP
	TQ = *(*int64)(unsafe.Add(a, uint32(al)+8))
	*(*int64)(unsafe.Add(a, uint32(c8)+8)) = TQ
	TR = *(*int64)(unsafe.Add(a, uint32(al)))
	*(*int64)(unsafe.Add(a, uint32(c8))) = TR
	J7 = *(*int32)(unsafe.Add(a, uint32(f9)))
	*(*int32)(unsafe.Add(a, uint32(f9))) = J7 + 1
	goto mQ
mK:
	Kh = *(*int32)(unsafe.Add(a, uint32(b)+256))
	da = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Ki = base.B2i32(4 < uint32(da))
	if 4 < uint32(da) {
		goto mS
	}
	qt = b + 256
mT:
	Kj = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 4 < uint32(da) {
		goto mU
	}
	qu = da
mV:
	Fn559(m, b+432, qt, qu)
	a = m.M
	gd = b + 248
	Fn560(m, gd)
	a = m.M
	qv = 0
	Kk = m.G0
	v = Kk - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = qv
	*(*int64)(unsafe.Add(a, uint32(v))) = 4294967296
	Kl = m.G1
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = Kl + 518148
	*(*int64)(unsafe.Add(a, uint32(v)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = v
	Km = Fn438(m, b+432, v+12)
	a = m.M
	if Km == qv {
		goto mW
	}
	ge = m.G1
	Fn223(m, ge+461977, 55, v+31, ge+495508, ge+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cn:
	Ke = *(*int32)(unsafe.Add(a, uint32(b)+256))
	c9 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	Kf = base.B2i32(4 < uint32(c9))
	if 4 < uint32(c9) {
		goto mX
	}
	qr = b + 256
mY:
	Kg = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if 4 < uint32(c9) {
		goto mZ
	}
	qs = c9
m0:
	Fn562(m, l4, qr, qs)
	a = m.M
	Fn560(m, b+248)
	a = m.M
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
co:
	*(*uint8)(unsafe.Add(a, uint32(l4)+216)) = uint8(qo)
	goto cn
mN:
	Fn561(m, b+432)
	a = m.M
	qq = qp + -4
	if qq != 0 {
		gc = gc + 4
		qp = qq
		goto mM
	}
	goto co
mX:
	qr = Ke
	goto mY
mZ:
	qs = Kg
	goto m0
mS:
	qt = Kh
	goto mT
mU:
	qu = Kj
	goto mV
m1:
	Fn656(m, b+392, b+248)
	a = m.M
	Ko = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ko
	TT = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = TT
	Fn659(m, b+432)
	a = m.M
	goto a
mW:
	Kn = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(gd)+8)) = Kn
	TS = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(gd))) = TS
	m.G0 = v + 32
	goto m1
eK:
	qA = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	Kq = *(*int32)(unsafe.Add(a, uint32(l2)))
	bB = *(*int32)(unsafe.Add(a, uint32(Kq)+4))
	qB = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < qB {
		goto m2
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = qB + 1
m2:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bB
	Kr = Fn318(m, qA, l2, b+248)
	a = m.M
	qC = Kr & 255
	if qC != 39 {
		qD = qC
		goto m3
	}
	Ks = Fn319(m, qA, l2)
	a = m.M
	qD = Ks & 255
m3:
	qE = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < qE {
		goto cp
	}
	qF = qE + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = qF
	if qF != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cp:
	Fn698(m, l0, qD, l2, l3, l4)
	a = m.M
	goto a
eJ:
	Kv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gf = 0
	Fn566(m, b+248, l2, Kv+8, l4, gf, b, gf, gf)
	a = m.M
	Kw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Kw == 1 {
		TV = *(*int64)(unsafe.Add(a, uint32(b)+280))
		*(*int64)(unsafe.Add(a, uint32(b)+456)) = TV
		TW = *(*int64)(unsafe.Add(a, uint32(b)+272))
		*(*int64)(unsafe.Add(a, uint32(b)+448)) = TW
		TX = *(*int64)(unsafe.Add(a, uint32(b)+264))
		*(*int64)(unsafe.Add(a, uint32(b)+440)) = TX
		TY = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b)+432)) = TY
		Fn623(m, b+392, b+432)
		a = m.M
		TZ = *(*int64)(unsafe.Add(a, uint32(b)+392))
		Kx = *(*int32)(unsafe.Add(a, uint32(b)+400))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Kx
		*(*int64)(unsafe.Add(a, uint32(l0))) = TZ
		goto a
	}
	qG = *(*int32)(unsafe.Add(a, uint32(b)+252))
	b8 = b + 392
	p = *(*int32)(unsafe.Add(a, uint32(b)+256))
	s = *(*int32)(unsafe.Add(a, uint32(b)+260))
	if s == 0 {
		goto cq
	}
	qH = s + -7
	if uint32(s) < uint32(qH) {
		goto m4
	}
	gg = qH
m5:
	q = 0
m6:
	db = int32(*(*uint8)(unsafe.Add(a, uint32(p+q))))
	dc = base.I32_extend8_s(db)
	if dc < 0 {
		goto m7
	}
	if ((p+3)&-4-p-q)&3 != 0 {
		goto m8
	}
	if uint32(gg) <= uint32(q) {
		b9 = q
		goto cr
	}
	dd = q
m9:
	qI = p + dd
	Ky = *(*int32)(unsafe.Add(a, uint32(qI+4)))
	Kz = *(*int32)(unsafe.Add(a, uint32(qI)))
	if (Ky|Kz)&-2139062144 != 0 {
		b9 = dd
		goto cr
	}
	gh = dd + 8
	if uint32(gh) < uint32(gg) {
		dd = gh
		goto m9
	}
	b9 = gh
cr:
	if uint32(s) <= uint32(b9) {
		ca = b9
		goto u
	}
	df = b9
na:
	KG = int32(*(*int8)(unsafe.Add(a, uint32(p+df))))
	if KG < 0 {
		ca = df
		goto u
	}
	qM = df + 1
	if s != qM {
		df = qM
		goto na
	}
cq:
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
nb:
	KH = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if KH != 1 {
		goto nc
	}
	T1 = *(*int64)(unsafe.Add(a, uint32(b)+396))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T1
	qN = b + 248
	dg = b + 64
	KI = m.G0
	j = KI - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4294967296
	KJ = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+4)))
	if KJ != 1 {
		goto nd
	}
	KK = int32(*(*uint8)(unsafe.Add(a, uint32(dg)+5)))
	*(*uint8)(unsafe.Add(a, uint32(j)+23)) = uint8(KK)
	qO = m.G2
	uf = 32
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = base.I64_extend_i32_u(qO+32)<<(uint(uf)%64) | base.I64_extend_i32_u(dg)
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(qO+64)<<(uint(uf)%64) | base.I64_extend_i32_u(j+23)
	qP = m.G1
	KL = Fn306(m, j+8, qP+518148, qP+594, j+24)
	a = m.M
	if KL != 0 {
		goto cs
	}
ne:
	KO = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(qN)+8)) = KO
	T2 = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(qN))) = T2
	m.G0 = j + 48
	Fn656(m, b+432, b+248)
	a = m.M
	KP = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = KP
	T3 = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T3
	if qG == 0 {
		goto a
	}
	m.Env.Free(m, p)
	a = m.M
	goto a
m4:
	gg = 0
	goto m5
u:
	if uint32(ca) < uint32(s) {
		q = ca
		goto m6
	}
	goto cq
m8:
	ca = q + 1
	goto u
m7:
	B = 1103806595072
	KA = m.G1
	KB = int32(*(*uint8)(unsafe.Add(a, uint32(KA+76402+db))))
	switch KB + -2 {
	case 0:
		goto nf
	case 1:
		goto ng
	case 2:
		goto nh
	default:
		f = B
	}
c:
	*(*int64)(unsafe.Add(a, uint32(b8)+4)) = f | base.I64_extend_i32_u(q)
	*(*int32)(unsafe.Add(a, uint32(b8))) = 1
	goto nb
Z:
	ca = gm + 1
	goto u
v:
	gl = q + 2
	if uint32(s) <= uint32(gl) {
		f = 0
		goto c
	}
	KF = int32(*(*int8)(unsafe.Add(a, uint32(p+gl))))
	if KF <= -65 {
		gm = gl
		goto Z
	}
	f = 2203318222848
	goto c
ni:
	gj = int32(*(*int8)(unsafe.Add(a, uint32(p+qK))))
	switch db + -240 {
	case 0:
		goto nj
	default:
	case 4:
		goto nk
	}
	if 2 < uint32((dc+15)&255) {
		f = B
		goto c
	}
	if gj < -64 {
		goto aa
	}
	f = B
	goto c
nl:
	de = int32(*(*int8)(unsafe.Add(a, uint32(p+qJ))))
	switch db + -224 {
	case 0:
		goto nm
	default:
	case 13:
		goto nn
	}
	if uint32((dc+31)&255) < 12 {
		goto no
	}
	if dc&-2 != -18 {
		f = B
		goto c
	}
	if de < -64 {
		goto v
	}
	f = B
	goto c
np:
	KC = int32(*(*int8)(unsafe.Add(a, uint32(p+gi))))
	if -65 < KC {
		f = B
		goto c
	}
	gm = gi
	goto Z
nh:
	qK = q + 1
	if uint32(qK) < uint32(s) {
		goto ni
	}
	f = 0
	goto c
ng:
	qJ = q + 1
	if uint32(qJ) < uint32(s) {
		goto nl
	}
	f = 0
	goto c
nf:
	gi = q + 1
	if uint32(gi) < uint32(s) {
		goto np
	}
	f = 0
	goto c
nn:
	if -97 < de {
		f = B
		goto c
	}
	goto v
nm:
	if de&-32 == -96 {
		goto v
	}
	f = B
	goto c
no:
	if de < -64 {
		goto v
	}
	f = B
	goto c
aa:
	qL = q + 2
	if uint32(qL) < uint32(s) {
		goto nq
	}
	f = 0
	goto c
nk:
	if -113 < gj {
		f = B
		goto c
	}
	goto aa
nj:
	if uint32((gj+112)&255) < 48 {
		goto aa
	}
	f = B
	goto c
nq:
	KD = int32(*(*int8)(unsafe.Add(a, uint32(p+qL))))
	if !(KD <= -65) {
		f = 2203318222848
		goto c
	}
	gk = q + 3
	if uint32(s) <= uint32(gk) {
		f = 0
		goto c
	}
	KE = int32(*(*int8)(unsafe.Add(a, uint32(p+gk))))
	if KE < -64 {
		gm = gk
		goto Z
	}
	f = 3302829850624
	goto c
nc:
	KQ = *(*int32)(unsafe.Add(a, uint32(b)+396))
	KR = *(*int32)(unsafe.Add(a, uint32(b)+400))
	Fn718(m, l0, l3, KQ, KR)
	a = m.M
	if qG == 0 {
		goto a
	}
	m.Env.Free(m, p)
	a = m.M
	goto a
cs:
	gn = m.G1
	Fn223(m, gn+461977, 55, j+47, gn+495508, gn+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nd:
	KM = m.G2
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(KM+32)<<32 | base.I64_extend_i32_u(dg)
	qQ = m.G1
	KN = Fn306(m, j+8, qQ+518148, qQ+643, j+24)
	a = m.M
	if KN == 0 {
		goto ne
	}
	goto cs
eI:
	qR = *(*int32)(unsafe.Add(a, uint32(l4)+180))
	KS = *(*int32)(unsafe.Add(a, uint32(l2)))
	bC = *(*int32)(unsafe.Add(a, uint32(KS)+4))
	qS = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qS {
		goto nr
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = qS + 1
nr:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = bC
	KT = Fn318(m, qR, l2, b+248)
	a = m.M
	qT = KT & 255
	if qT != 39 {
		qU = qT
		goto ns
	}
	KU = Fn319(m, qR, l2)
	a = m.M
	qU = KU & 255
ns:
	qV = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qV {
		goto ct
	}
	qW = qV + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = qW
	if qW != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
ct:
	Fn698(m, l0, qU, l2, l3, l4)
	a = m.M
	goto a
eH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
eG:
	K1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	gp = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(K1-gp) {
		gt = gp
		goto cu
	}
	qX = 4
	qY = 1
	K2 = m.G0
	a8 = K2 - 16
	m.G0 = a8
	gq = qX + gp
	if uint32(qX) <= uint32(gq) {
		goto nt
	}
	qZ = 0
	Fn257(m, qZ, qZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = gt + 4
	K9 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(K9+gt))) = 1819047278
	goto a
nu:
	K8 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gt = K8
	goto cu
nt:
	q0 = *(*int32)(unsafe.Add(a, uint32(l3)))
	K3 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	q1 = 8
	q2 = q0 << 1
	if uint32(gq) < uint32(q2) {
		goto nv
	}
	gr = gq
nw:
	if uint32(gr) < uint32(q1) {
		goto nx
	}
	gs = gr
ny:
	Fn259(m, a8+4, q0, K3, gs, qY, qY)
	a = m.M
	K4 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if K4 != 1 {
		goto nz
	}
	K5 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	K6 = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	Fn257(m, K5, K6)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nv:
	gr = q2
	goto nw
nx:
	gs = q1
	goto ny
nz:
	K7 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = gs
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = K7
	m.G0 = a8 + 16
	goto nu
eD:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Lw = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Lx = int32(*(*uint8)(unsafe.Add(a, uint32(Lw)+87)))
	if Lx&16 != 0 {
		goto nA
	}
	Ly = m.G6
	q9 = *(*int32)(unsafe.Add(a, uint32(Ly)))
	if 1073741823 < q9 {
		goto nB
	}
	Lz = m.G6
	*(*int32)(unsafe.Add(a, uint32(Lz))) = q9 + 1
nB:
	LA = m.G6
	Fn662(m, b+248, A, LA)
	a = m.M
	T7 = *(*int64)(unsafe.Add(a, uint32(b)+248))
	LB = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = LB
	*(*int64)(unsafe.Add(a, uint32(l0))) = T7
	LC = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[19])))
	if 0 < LD {
		goto nC
	}
	Fn224(m, A)
	a = m.M
	goto a
eC:
	Ln = *(*int32)(unsafe.Add(a, uint32(l3)))
	gu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 3 < uint32(Ln-gu) {
		gy = gu
		goto cv
	}
	q3 = 4
	q4 = 1
	Lo = m.G0
	a9 = Lo - 16
	m.G0 = a9
	gv = q3 + gu
	if uint32(q3) <= uint32(gv) {
		goto nD
	}
	q5 = 0
	Fn257(m, q5, q5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = gy + 4
	Lv = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(Lv+gy))) = 1819047278
	goto a
nE:
	Lu = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	gy = Lu
	goto cv
nD:
	q6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	Lp = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	q7 = 8
	q8 = q6 << 1
	if uint32(gv) < uint32(q8) {
		goto nF
	}
	gw = gv
nG:
	if uint32(gw) < uint32(q7) {
		goto nH
	}
	gx = gw
nI:
	Fn259(m, a9+4, q6, Lp, gx, q4, q4)
	a = m.M
	Lq = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if Lq != 1 {
		goto nJ
	}
	Lr = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	Ls = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	Fn257(m, Lr, Ls)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nF:
	gw = q8
	goto nG
nH:
	gx = q7
	goto nI
nJ:
	Lt = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	*(*int32)(unsafe.Add(a, uint32(l3))) = gx
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = Lt
	m.G0 = a9 + 16
	goto nE
nA:
	Fn356(m, b+248, A)
	a = m.M
	LE = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if LE != 1 {
		goto nK
	}
	LF = *(*int32)(unsafe.Add(a, uint32(b)+256))
	LG = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = LG
	T8 = *(*int64)(unsafe.Add(a, uint32(b)+276))
	*(*int64)(unsafe.Add(a, uint32(b)+452)) = T8
	T9 = *(*int64)(unsafe.Add(a, uint32(b)+268))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = T9
	Ua = *(*int64)(unsafe.Add(a, uint32(b)+260))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = Ua
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = LF
	Fn626(m, b+392, b+432)
	a = m.M
cw:
	LL = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if LL == -1 {
		goto nL
	}
	LM = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = LM
	Uc = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Uc
nM:
	LN = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[19])))
	if 0 < LO {
		goto nN
	}
	Fn224(m, A)
	a = m.M
	goto a
nC:
	ra = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ra {
		goto a
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = rb
	if rb != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
nK:
	LH = *(*int32)(unsafe.Add(a, uint32(b)+252))
	LI = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn718(m, b+248, l3, LH, LI)
	a = m.M
	LJ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if LJ != -1 {
		LK = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+400)) = LK
		Ub = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+392)) = Ub
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = -1
	goto cw
nL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto nM
nN:
	rc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rc {
		goto a
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = rd
	if rd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto a
ex:
	gA = b + 248
	LY = m.G1
	LZ = m.G0
	ba = LZ - 16
	m.G0 = ba
	L0 = *(*int32)(unsafe.Add(a, uint32(l4)+212))
	L7 = m.G15
	if gz == L7 {
		goto nO
	}
	Ma = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+216)))
	if Ma&255 != 0 {
		goto nP
	}
	if L0 != 0 {
		goto nQ
	}
	rq = 0
nR:
	Fn594(m, l4+144, rq, LY+43161, 4, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA))) = -1
cx:
	m.G0 = ba + 16
	Mc = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Mc == -1 {
		goto nS
	}
	Md = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Md
	Ui = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Ui
	goto a
ey:
	LW = *(*int32)(unsafe.Add(a, uint32(b)+252))
	rp = *(*int32)(unsafe.Add(a, uint32(b)+256))
	LX = *(*int32)(unsafe.Add(a, uint32(b)+260))
	Fn718(m, l0, l3, rp, LX)
	a = m.M
	if LW == 0 {
		goto a
	}
	m.Env.Free(m, rp)
	a = m.M
	goto a
nO:
	*(*int32)(unsafe.Add(a, uint32(gA))) = -1
	goto cx
nP:
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = 40
	rr = m.G1
	*(*int32)(unsafe.Add(a, uint32(ba))) = rr + 54873
	Mb = m.G2
	rs = 8
	*(*int64)(unsafe.Add(a, uint32(ba)+8)) = base.I64_extend_i32_u(Mb+rs)<<32 | base.I64_extend_i32_u(ba)
	Fn214(m, gA, rr+3861, ba+rs)
	a = m.M
	goto cx
nQ:
	rq = l4 + 212
	goto nR
nS:
	Fn690(m, l0, l2, l3, l4)
	a = m.M
	goto a
nT:
	MA = m.G1
	Fn225(m, b+256, MA+41782, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nU:
	Mz = m.G1
	Fn225(m, b+256, Mz+41782, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
el:
	Mf = m.G0
	ru = 16
	bF = Mf - ru
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = 0
	di = m.G1
	*(*int32)(unsafe.Add(a, uint32(bF)+8)) = di + 514228
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = di + 68004
	Mg = m.G2
	Fn196(m, b+248, di+513216, Mg+2, di+41782, 12, bF+4)
	a = m.M
	m.G0 = bF + ru
	Mh = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Mh != 0 {
		goto nU
	}
	Mi = *(*int32)(unsafe.Add(a, uint32(b)+252))
	rv = Mi
	goto em
eu:
	My = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = My
	Uj = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Uj
	rI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < rI {
		goto a
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = rJ
	if rJ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto a
aE:
	Fn568(m, b+248, dh+8)
	a = m.M
	Mw = *(*int32)(unsafe.Add(a, uint32(b)+248))
	rH = *(*int32)(unsafe.Add(a, uint32(b)+252))
	Mx = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Fn718(m, l0, l3, rH, Mx)
	a = m.M
	if Mw < 1 {
		goto a
	}
	m.Env.Free(m, rH)
	a = m.M
	goto a
en:
	Ml = m.G0
	rz = 16
	bG = Ml - rz
	m.G0 = bG
	*(*int32)(unsafe.Add(a, uint32(bG)+12)) = 0
	dj = m.G1
	*(*int32)(unsafe.Add(a, uint32(bG)+8)) = dj + 514228
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = dj + 68004
	Mm = m.G2
	Fn196(m, b+248, dj+513216, Mm+2, dj+41782, 12, bG+4)
	a = m.M
	m.G0 = bG + rz
	Mn = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Mn != 0 {
		goto nT
	}
	Mo = *(*int32)(unsafe.Add(a, uint32(b)+252))
	rA = Mo
	goto eo
eq:
	*(*int32)(unsafe.Add(a, uint32(gB))) = -1
	goto aF
er:
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = 40
	rD = m.G1
	*(*int32)(unsafe.Add(a, uint32(bb))) = rD + 54873
	Mu = m.G2
	rE = 8
	*(*int64)(unsafe.Add(a, uint32(bb)+8)) = base.I64_extend_i32_u(Mu+rE)<<32 | base.I64_extend_i32_u(bb)
	Fn214(m, gB, rD+3861, bb+rE)
	a = m.M
	goto aF
es:
	rC = l4 + 212
	goto et
aC:
	bJ = cb + 8
	MW = m.G0
	cc = MW - 16
	m.G0 = cc
	gD = 24
	gE = 20
	MX = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+88)))
	if MX != 1 {
		cd = gD
		ce = gE
		goto w
	}
	Fn569(m, cc+8, bJ)
	a = m.M
	MY = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	if MY != 1 {
		cd = gD
		ce = gE
		goto w
	}
	MZ = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	M0 = int32(*(*uint8)(unsafe.Add(a, uint32(MZ))))
	if M0 != 47 {
		cd = gD
		ce = gE
		goto w
	}
	r2 = 80
	r3 = 76
	M1 = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+84)))
	if M1 == 3 {
		cd = r2
		ce = r3
		goto w
	}
	M2 = Fn570(m, cb+80, bJ)
	a = m.M
	cd = r2
	ce = r3
w:
	M3 = *(*int32)(unsafe.Add(a, uint32(bJ+cd)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = M3
	M4 = *(*int32)(unsafe.Add(a, uint32(bJ+ce)))
	*(*int32)(unsafe.Add(a, uint32(b))) = M4
	m.G0 = cc + 16
	M5 = *(*int32)(unsafe.Add(a, uint32(b)))
	M6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn718(m, l0, l3, M5, M6)
	a = m.M
	goto a
nV:
	MV = m.G1
	Fn225(m, b+256, MV+41794, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
nW:
	MU = m.G1
	Fn225(m, b+256, MU+41794, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
eb:
	MC = m.G0
	rL = 16
	bH = MC - rL
	m.G0 = bH
	*(*int32)(unsafe.Add(a, uint32(bH)+12)) = 0
	dk = m.G1
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = dk + 512628
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = dk + 68004
	MD = m.G2
	rM = 4
	Fn196(m, b+248, dk+511736, MD+rM, dk+41794, 3, bH+rM)
	a = m.M
	m.G0 = bH + rL
	ME = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if ME != 0 {
		goto nW
	}
	MF = *(*int32)(unsafe.Add(a, uint32(b)+252))
	rN = MF
	goto ec
ed:
	MI = m.G0
	rR = 16
	bI = MI - rR
	m.G0 = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = 0
	dl = m.G1
	*(*int32)(unsafe.Add(a, uint32(bI)+8)) = dl + 512628
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = dl + 68004
	MJ = m.G2
	rS = 4
	Fn196(m, b+248, dl+511736, MJ+rS, dl+41794, 3, bI+rS)
	a = m.M
	m.G0 = bI + rR
	MK = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if MK != 0 {
		goto nV
	}
	ML = *(*int32)(unsafe.Add(a, uint32(b)+252))
	rT = ML
	goto ee
eg:
	*(*int32)(unsafe.Add(a, uint32(gC))) = -1
	goto aD
eh:
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = 40
	rW = m.G1
	*(*int32)(unsafe.Add(a, uint32(bc))) = rW + 54873
	MR = m.G2
	rX = 8
	*(*int64)(unsafe.Add(a, uint32(bc)+8)) = base.I64_extend_i32_u(MR+rX)<<32 | base.I64_extend_i32_u(bc)
	Fn214(m, gC, rW+3861, bc+rX)
	a = m.M
	goto aD
ei:
	rV = l4 + 212
	goto ej
ek:
	MT = *(*int32)(unsafe.Add(a, uint32(b)+256))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = MT
	Uk = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Uk
	r0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < r0 {
		goto a
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = r1
	if r1 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto a
d8:
	Um = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = Um
	Un = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = Un
	Uo = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Uo
	Up = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Up
	Fn626(m, b+48, b+392)
	a = m.M
	dn = *(*int32)(unsafe.Add(a, uint32(l4)+208))
	*(*int32)(unsafe.Add(a, uint32(l4)+208)) = mx
	if dn == 0 {
		goto d
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < r6 {
		goto d
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = r7
	if r7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
	goto d
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	goto ea
az:
	Nf = *(*int32)(unsafe.Add(a, uint32(k)+96))
	if Nf == -1 {
		goto nX
	}
	Fn720(m, b+248, k+96, l2, b+184, mE, l4, cC)
	a = m.M
	Ng = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ng != -1 {
		Nh = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nh
		Uu = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = Uu
		goto e
	}
nX:
	Uv = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Uv
	Fn705(m, b+248, b+392)
	a = m.M
	Ni = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if Ni != -1 {
		Nj = *(*int32)(unsafe.Add(a, uint32(b)+256))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nj
		Uw = *(*int64)(unsafe.Add(a, uint32(b)+248))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = Uw
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	goto e
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = -1
	goto d
d2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto J
dX:
	Nv = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(Nv)+uint32(_consts[19])))
	if !(0 < Nw) {
		Fn224(m, bm)
		a = m.M
		goto b
	}
	st = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < st {
		goto b
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = su
	if su != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	goto b
dV:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto dW
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	goto b
dP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
k:
	gR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	th = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < th {
		goto cy
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = ti
	if ti != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
cy:
	gP = gP + 1
	goto dH
nY:
	dr = *(*int32)(unsafe.Add(a, uint32(l4)+164))
	ds = *(*int32)(unsafe.Add(a, uint32(l4)+160))
	U1 = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l4)+160)) = U1
	if ds == 0 {
		goto ab
	}
	td = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < td {
		goto ab
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = te
	if te != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
ab:
	if dr == 0 {
		goto k
	}
	tf = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < tf {
		goto k
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = tg
	if tg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
	goto k
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = NO
	Fn520(m, b+248, b+64, gP)
	a = m.M
	NQ = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if NQ != 1 {
		goto nZ
	}
	UU = *(*int64)(unsafe.Add(a, uint32(ao)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = UU
	UV = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = UV
	UW = *(*int64)(unsafe.Add(a, uint32(ao)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = UW
	UX = *(*int64)(unsafe.Add(a, uint32(ao)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = UX
	Fn623(m, b+232, b+432)
	a = m.M
	UY = *(*int64)(unsafe.Add(a, uint32(b)+232))
	NR = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = NR
	*(*int64)(unsafe.Add(a, uint32(l0))) = UY
n0:
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	s9 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < s9 {
		goto D
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = ta
	if ta != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
	goto D
dI:
	s6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < s6 {
		goto cz
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = s7
	if s7 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cz:
	UT = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = UT
	Fn703(m, l0, b+248)
	a = m.M
	Fn411(m, b+64)
	a = m.M
	goto a
nZ:
	NS = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if NS != 1 {
		goto k
	}
	NT = *(*int32)(unsafe.Add(a, uint32(b)+256))
	UZ = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	NU = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = NU
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = NT
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = UZ
	NV = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = NV + 44
	NW = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if NW != 1 {
		s8 = ze
		goto n1
	}
	NX = m.G1
	NY = int32(*(*uint8)(unsafe.Add(a, uint32(NX)+uint32(_consts[11]))))
	if NY == 3 {
		goto n2
	}
	Fn406(m)
	a = m.M
n2:
	NZ = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[12])))
	s8 = N0
n1:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = s8 + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 200
	Fn702(m, b+232, b+216, b+248)
	a = m.M
	N1 = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if N1 == -1 {
		goto nY
	}
	N2 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N2
	U0 = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U0
	Fn367(m, b+432)
	a = m.M
	goto n0
dF:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+252))
	ap = b + 256
	gS = 0
n3:
	Fn297(m, b+248, bd)
	a = m.M
	tl = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if tl == 2 {
		goto n4
	}
	N6 = *(*int32)(unsafe.Add(a, uint32(b)+252))
	U7 = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = U7
	U8 = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = U8
	U9 = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = U9
	Va = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Va
	if tl&1 == 0 {
		goto n5
	}
	Vb = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Vb
	Vc = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Vc
	Vd = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Vd
	Ve = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Ve
	Fn623(m, b+432, b+248)
	a = m.M
	Vf = *(*int64)(unsafe.Add(a, uint32(b)+432))
	N7 = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N7
	*(*int64)(unsafe.Add(a, uint32(l0))) = Vf
ac:
	tr = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < tr {
		goto cA
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ts
	if ts != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cA:
	Fn411(m, b+64)
	a = m.M
	goto a
cB:
	gU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	tt = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < tt {
		goto cC
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = tu
	if tu != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
cC:
	gS = gS + 1
	goto n3
n6:
	Fn367(m, b+432)
	a = m.M
	goto cB
n5:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = N6
	Fn520(m, b+248, b+64, gS)
	a = m.M
	N8 = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if N8 != 1 {
		goto n7
	}
	Vh = *(*int64)(unsafe.Add(a, uint32(ap)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = Vh
	Vi = *(*int64)(unsafe.Add(a, uint32(ap)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = Vi
	Vj = *(*int64)(unsafe.Add(a, uint32(ap)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Vj
	Vk = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = Vk
	Fn623(m, b+232, b+432)
	a = m.M
	Vl = *(*int64)(unsafe.Add(a, uint32(b)+232))
	N9 = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N9
	*(*int64)(unsafe.Add(a, uint32(l0))) = Vl
n8:
	gT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	tp = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < tp {
		goto ac
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = tq
	if tq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	goto ac
n4:
	tm = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < tm {
		goto cD
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = tn
	if tn != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cD:
	Vg = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Vg
	Fn703(m, l0, b+248)
	a = m.M
	Fn411(m, b+64)
	a = m.M
	goto a
n7:
	Oa = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if Oa != 1 {
		goto cB
	}
	Ob = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Vm = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	Oc = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Oc
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Ob
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Vm
	Od = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = Od + 44
	Oe = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Oe != 1 {
		to = xV
		goto n9
	}
	Of = m.G1
	Og = int32(*(*uint8)(unsafe.Add(a, uint32(Of)+uint32(_consts[11]))))
	if Og == 3 {
		goto oa
	}
	Fn406(m)
	a = m.M
oa:
	Oh = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[12])))
	to = Oi
n9:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = to + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 200
	Fn702(m, b+232, b+216, b+248)
	a = m.M
	Oj = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if Oj == -1 {
		goto n6
	}
	Ok = *(*int32)(unsafe.Add(a, uint32(b)+240))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Ok
	Vn = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Vn
	Fn367(m, b+432)
	a = m.M
	goto n8
ah:
	if 1073741823 < g2 {
		goto cE
	}
	tK = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = tK
	if tK != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cE:
	Vv = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Vv
	Fn703(m, l0, b+248)
	a = m.M
	Fn411(m, b+392)
	a = m.M
	goto a
ob:
	Oz = *(*int32)(unsafe.Add(a, uint32(i)))
	g2 = Oz
	goto ah
cF:
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+216))
	tF = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < tF {
		goto cG
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = tG
	if tG != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
cG:
	tH = gY + 1
	tI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(gW) < uint32(tI) {
		goto oc
	}
	tJ = tI
od:
	if uint32(tH) < uint32(tJ) {
		gX = gX + 4
		gY = tH
		goto dB
	}
	goto ob
oe:
	Fn367(m, b+432)
	a = m.M
	goto cF
dD:
	Oo = *(*int32)(unsafe.Add(a, uint32(b)+252))
	if Oo != 1 {
		goto cF
	}
	Op = *(*int32)(unsafe.Add(a, uint32(b)+256))
	Vt = *(*int64)(unsafe.Add(a, uint32(l4)+160))
	Oq = *(*int32)(unsafe.Add(a, uint32(b)+260))
	*(*int32)(unsafe.Add(a, uint32(l4)+164)) = Oq
	*(*int32)(unsafe.Add(a, uint32(l4)+160)) = Op
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = Vt
	Or = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = Or + 44
	Os = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if Os != 1 {
		tA = xD
		goto of
	}
	Ot = m.G1
	Ou = int32(*(*uint8)(unsafe.Add(a, uint32(Ot)+uint32(_consts[11]))))
	if Ou == 3 {
		goto og
	}
	Fn406(m)
	a = m.M
og:
	Ov = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[12])))
	tA = Ow
of:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = tA + 8
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 216
	Fn702(m, b+64, b+232, b+248)
	a = m.M
	Ox = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Ox == -1 {
		goto oe
	}
	Oy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Oy
	Vu = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Vu
	Fn367(m, b+432)
	a = m.M
	goto dE
oc:
	tJ = gW
	goto od
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = -1
	goto g
dy:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
dx:
	tL = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < tL {
		du = bO
		dv = bf
		dw = dC
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = tL + 1
	du = bO
	dv = bf
	dw = dC
	goto m
dw:
	tN = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < tN {
		dx = bN
		dy = be
		dz = cg
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = tN + 1
	dx = bN
	dy = be
	dz = cg
	goto l
}
func Fn2021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aF, jt, b, bS, d5, ju, c, Z, d6, d7, jv, aG, aH, jw, bT, jx int32
	var bU, d8, jy, d, z, d9, ea, jz, aI, aJ, jA, bV, jB, bW, eb, i int32
	var ec, ed, jC, aK, aL, jD, bX, jE, ee, ef, eg, eh, bY, jF, bZ, jG int32
	var p, ei, ej, jH, jI, b0, ek, el, em, b1, aM, t, en, b2, k, aa int32
	var jJ, b3, jK, q, eo, ep, jL, jM, u, b4, eq, er, es, et, eu, ev int32
	var b5, jN, aN, jO, ew, ex, ey, b6, jP, ez, eA, eB, b7, ah, ai, jQ int32
	var aO, jR, b8, eC, eD, b9, jS, aP, jT, A, ca, eE, jU, eF, cb, eG int32
	var jV, jW, jX, jY, jZ, eH, eI, eJ, eK, eL, aj, eM, j0, eN, j1, j2 int32
	var aQ, j3, B, cc, eO, cd, eP, j4, eQ, ce, cf, j5, j6, j7, j8, j9 int32
	var ka, cg, ch, eR, eS, ci, cj, eT, eU, ck, kb, C, cl, eV, kc, eW int32
	var cm, kd, ke, kf, kg, kh, eX, aR, eY, aS, eZ, e0, e1, cn, e2, e3 int32
	var ki, D, ab, E, e4, e5, e6, e7, kj, aT, aU, e8, e9, fa, fb, fc int32
	var fd, co, fe, aV, ff, fg, cp, aW, cq, aX, cr, fh, aY, cs, v, fi int32
	var l, aZ, ct, cu, fj, fk, fl, a0, cv, fm, fn, fo, cw, fp, fq, kk int32
	var fr, fs, ft, fu, cx, kl, a1, km, fv, fw, fx, cy, kn, fy, ko, cz int32
	var g, fz, a2, cA, fA, fB, cB, ak, al, kp, a3, kq, cC, fC, fD, cD int32
	var kr, a4, ks, F, cE, fE, kt, fF, cF, fG, ku, kv, kw, kx, ky, fH int32
	var fI, fJ, fK, fL, fM, fN, am, fO, kz, fP, kA, kB, a5, a6, kC, G int32
	var cG, fQ, cH, fR, kD, fS, cI, cJ, kE, kF, kG, kH, kI, kJ, kK, cK int32
	var fT, fU, fV, cL, cM, fW, fX, cN, kL, H, cO, fY, kM, fZ, cP, kN int32
	var kO, kP, kQ, kR, f0, a7, f1, a8, f2, f3, f4, f5, f6, kS, ac, I int32
	var J, f7, f8, f9, ga, kT, gb, gc, a9, ba, cQ, cR, gd, ge, gf, cS int32
	var kU, bb, kV, gg, gh, gi, kW, an, ao, gj, gk, gl, gm, gn, gp, gq int32
	var cT, gr, kX, bc, gs, gt, cU, bd, cV, be, cW, gu, bf, cX, w, gv int32
	var n, bg, gw, ad, cY, kY, cZ, gx, gy, gz, bh, c0, gA, gB, gC, c1 int32
	var gD, gE, kZ, gF, gG, gH, gI, c2, k0, bi, k1, gJ, gK, gL, c3, k2 int32
	var gM, k3, c4, h, gN, bj, c5, gO, gP, c6, ap, aq, k4, bk, k5, c7 int32
	var gQ, gR, c8, k6, bl, k7, K, c9, gS, k8, gT, da, gU, k9, la, lb int32
	var lc, ld, gV, gW, gX, gY, gZ, g0, g1, ar, g2, le, g3, lf, lg, bm int32
	var bn, lh, L, db, g4, dc, g5, li, g6, dd, de, lj, lk, ll, lm, ln int32
	var lo, lp, df, g7, g8, g9, dg, dh, ha, hb, di, lq, N, dj, hc, lr int32
	var hd, dk, ls, lt, lu, lv, lw, he, bo, hf, bp, hg, hh, hi, hj, hk int32
	var lx, ae, O, P, hl, hm, hn, ho, ly, hp, hq, bq, br, dl, dm, hr int32
	var hs, ht, dn, lz, bs, lA, hu, hv, hw, lB, as, at, lC, lD, lE, lF int32
	var lG, lH, lI, lJ, hx, hy, hz, bt, lK, lL, lM, lN, lO, bu, hA, lP int32
	var hB, e, lQ, bv, lR, hC, hD, hE, hF, hG, lS, lT, lU, lV, lW, lX int32
	var lY, lZ, hH, hI, l4, hJ, bw, l5, l6, l7, l8, l9, bx, hK, ma, hL int32
	var f, mb, by, mc, hM, md, j, hN, hO, me, bz, bA, mf, do, mg, hP int32
	var hQ, hR, hS, dp, mh, dq, mi, r, hT, hU, mj, mk, dr, hV, hW, hX int32
	var ds, bB, x, hY, dt, o, af, ml, du, mm, s, hZ, h0, mn, mo, y int32
	var dv, h1, h2, h3, h4, h5, h6, dw, mp, bC, mq, h7, h8, h9, dx, mr int32
	var ia, ib, ic, dy, au, av, ms, bD, mt, dz, id, ie, dA, mu, bE, mv int32
	var Q, dB, ig, mw, ih, dC, ii, mx, my, mz, mA, mB, ij, ik, il, im int32
	var in, aw, io, mC, ip, mD, mE, bF, mF, R, dD, iq, dE, ir, mG, is int32
	var dF, dG, mH, mI, mJ, mK, mL, mM, dH, dI, it, iu, dJ, dK, iv, iw int32
	var dL, mN, S, dM, ix, mO, iy, dN, mP, mQ, mR, mS, mT, iz, bG, iA int32
	var bH, iB, iC, iD, dO, iE, iF, mU, T, ag, U, iG, iH, iI, iJ, mV int32
	var bI, bJ, iK, iL, iM, dP, dQ, dR, dS, iN, iO, dT, iP, mW, bK, mX int32
	var iQ, iR, iS, mY, ax, ay, dU, dV, dW, dX, iT, iU, dY, iV, mZ, bL int32
	var m0, iW, iX, iY, m1, az, aA int32
	var m2, m3, m4, m5, m6, m7, m8, m9, na, nb, iZ, nc, nd, ne, nf, i0 int64
	var i1, ng, nh, ni, bM, nj, nk, nl, i2, nm, nn, no, np, i3, nq, V int64
	var nr, i4, ns, nt, nu, nv, nw, i5, i6, i7, i8, i9, ja, nx, ny, nz int64
	var bN, nA, nB, nC, jb, jc, nD, nE, nF, nG, jd, nH, W, nI, bO, dZ int64
	var aB, nJ, nK, nL, je, nM, nN, nO, nP, nQ, jf, jg, jh, ji, jj, jk int64
	var nR, nS, nT, bP, nU, nV, nW, jl, jm, nX, nY, nZ, n0, jn, n1, X int64
	var n2, bQ, d0, aC, n3, n4, n5, n6, n7, n8, n9, oa, ob, oc, od, oe int64
	var of, og, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot, ou int64
	var ov, ow, ox, oy, oz, jo, oA, oB, oC, oD, jp, jq, oE, oF, oG, bR int64
	var oH, oI, oJ, jr, oK, oL, oM, oN, js, oO, Y, oP, d1, d2, aD, oQ int64
	var oR, oS, d3, d4, aE, oT, oU, oV int64
	aF = 0
	jt = m.G0
	b = jt - 528
	m.G0 = b
	switch l1 {
	default:
	case 1:
		goto aE
	case 2:
		goto aF
	case 3:
		goto aG
	case 4:
		goto aH
	case 5:
		goto aI
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l2)))
	d5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741824 <= d5 {
		c = bS
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = d5 + 1
	ju = *(*int32)(unsafe.Add(a, uint32(l2)))
	c = ju
aJ:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	d7 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d6
	jv = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = jv
	m2 = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = m2
	m3 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = m3
	if d6 != 0 {
		goto aK
	}
	aG = 10
aL:
	if 1073741823 < uint32(aG) {
		goto b
	}
	aH = aG << 2
	if 2147483645 <= uint32(aH) {
		goto b
	}
	jw = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	if aH != 0 {
		goto aM
	}
	gm = Z
	gn = 0
	gp = 4
aN:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = gp
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gn
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = gq
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 34359738368
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bT)+37)))
	if gm != 0 {
		goto aO
	}
	cU = 2
	bd = 0
	cV = aF
A:
	be = b + 160
	*(*uint8)(unsafe.Add(a, uint32(b)+208)) = uint8(cT)
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	gu = b + 48 | 4
	bf = b + 424
	cX = cU
	w = bd
	gv = aF
	n = cV
	bg = cW
aP:
	gw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(Z) < uint32(gw) {
		goto aQ
	}
	ad = gw
aR:
	cY = base.B2i32(uint32(ad) <= uint32(w))
	if cY == 0 {
		goto aS
	}
	gz = w
	bh = gv
	c0 = 2
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c0
	if cX == 2 {
		goto aU
	}
	if uint32(ad) <= uint32(w) {
		goto aV
	}
	gA = 0
aW:
	*(*uint8)(unsafe.Add(a, uint32(bT)+37)) = uint8(gA)
	gB = 1
	gC = bg + gB
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gC
	if cX&gB != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	Fn1891(m, b+48, jw, b+36, bT)
	a = m.M
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch c1 + 1 {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
	case 3:
		goto a0
	}
	nU = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nU
	nV = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nV
	nW = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nW
	jl = *(*int64)(unsafe.Add(a, uint32(b)+56))
	gV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gW {
		goto B
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gX
	if gX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	gY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gY {
		goto C
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gZ
	if gZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if uint32(ad) <= uint32(w) {
		bq = c1
		bQ = jl
		br = gV
		goto p
	}
	g0 = c1
	jm = jl
	g1 = gV
a1:
	Fn440(m, b+152)
	a = m.M
	bq = g0
	bQ = jm
	br = g1
p:
	Fn1268(m, b+4)
	a = m.M
	dl = bq
	d0 = bQ
	dm = br
a2:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+224))
	hs = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if hs == 0 {
		goto a3
	}
	ht = hs
	dn = hr
a4:
	lz = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dn)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[19])))
	if 0 < lA {
		goto a5
	}
	Fn224(m, bs)
	a = m.M
q:
	hw = ht + -1
	if hw != 0 {
		ht = hw
		dn = dn + 4
		goto a4
	}
a3:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if lB == 0 {
		as = dl
		aC = d0
		at = dm
		goto j
	}
	m.Env.Free(m, hr)
	a = m.M
	as = dl
	aC = d0
	at = dm
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aC
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = as
	n3 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n3
	n4 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n4
	n5 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = n5
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = b + 528
	return
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = az
	oT = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oT
	oU = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = oV
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
D:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if iU == 0 {
		goto a6
	}
	dY = iT
	iV = iU
a7:
	mZ = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dY)))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[19])))
	if 0 < m0 {
		goto a8
	}
	Fn224(m, bL)
	a = m.M
r:
	iY = iV + -1
	if iY != 0 {
		dY = dY + 4
		iV = iY
		goto a7
	}
a6:
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if m1 == 0 {
		az = dW
		aE = d4
		aA = dX
		goto g
	}
	m.Env.Free(m, iT)
	a = m.M
	az = dW
	aE = d4
	aA = dX
	goto g
s:
	Fn1268(m, b+220)
	a = m.M
	dW = dU
	d4 = d3
	dX = dV
	goto D
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aD
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ax
	oQ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = oQ
	oR = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = oR
	oS = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = oS
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
E:
	iN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if iO == 0 {
		goto a9
	}
	dT = iN
	iP = iO
ba:
	mW = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dT)))
	mX = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[19])))
	if 0 < mX {
		goto bb
	}
	Fn224(m, bK)
	a = m.M
t:
	iS = iP + -1
	if iS != 0 {
		dT = dT + 4
		iP = iS
		goto ba
	}
a9:
	mY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if mY == 0 {
		ax = dR
		aD = d2
		ay = dS
		goto h
	}
	m.Env.Free(m, iN)
	a = m.M
	ax = dR
	aD = d2
	ay = dS
	goto h
u:
	Fn1268(m, b+220)
	a = m.M
	dR = dP
	d2 = d1
	dS = dQ
	goto E
b:
	iM = m.G1
	Fn217(m, iM+202154, 35, iM+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	md = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = Fn370(m, md)
	a = m.M
	hN = *(*int32)(unsafe.Add(a, uint32(l3)))
	hO = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hO
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hN
	me = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = me
	ou = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ou
	ov = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ov
	if hN != 0 {
		goto bc
	}
	bz = 10
bd:
	if 1073741823 < uint32(bz) {
		goto b
	}
	bA = bz << 2
	if 2147483645 <= uint32(bA) {
		goto b
	}
	mf = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	do = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	if bA != 0 {
		goto be
	}
	hQ = 0
	hR = 4
bf:
	hS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hR
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = hQ
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hS
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = 34359738368
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(do)+37)))
	Fn297(m, b+368, j)
	a = m.M
	mh = *(*int32)(unsafe.Add(a, uint32(b)+368))
	switch mh {
	case 0:
		goto bg
	default:
	case 2:
		dr = 0
		goto F
	}
	ow = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = ow
	ox = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ox
	oy = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = oy
	oz = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = oz
	dq = m.G1
	mi = m.G0
	r = mi - 32
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(r))) = dq + 206377
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dq + 525636
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = b + 296
	hT = m.G2
	jo = 32
	hU = 8
	*(*int64)(unsafe.Add(a, uint32(r)+24)) = base.I64_extend_i32_u(hT+28)<<(uint(jo)%64) | base.I64_extend_i32_u(r+hU)
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = base.I64_extend_i32_u(hT+hU)<<(uint(jo)%64) | base.I64_extend_i32_u(r)
	mj = m.G1
	Fn217(m, mj+3518, r+16, dq+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	lT = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	lU = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	lV = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	lW = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	lX = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	lY = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	lZ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	hH = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hI = *(*int32)(unsafe.Add(a, uint32(l3)))
	l4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	hJ = m.Env.PyObject_GetIter(m, l4)
	a = m.M
	if hJ != 0 {
		goto bh
	}
	bw = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bw == 0 {
		goto bi
	}
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	l7 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[23])))
	if l7 == 2 {
		goto bj
	}
	Fn187(m, b+527)
	a = m.M
bj:
	l8 = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[24])))
	if l6 == l9 {
		goto bk
	}
	bx = b + 448
	hK = 0
	ma = m.G0
	hL = 48
	f = ma - hL
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = bw
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(hK)
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(hK)
	mb = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+47)) = uint8(mb)
	Fn3039(m, f+36, f+47)
	a = m.M
	oi = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(bx)+24)) = oi
	oj = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(bx)+16)) = oj
	ok = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(bx)+8)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(bx))) = ol
	m.G0 = f + hL
bl:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	by = b + 448
	om = *(*int64)(unsafe.Add(a, uint32(by)))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = on
	oo = *(*int64)(unsafe.Add(a, uint32(by)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = oo
	op = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = op
	oq = *(*int64)(unsafe.Add(a, uint32(by)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = oq
	or = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = or
	os = *(*int64)(unsafe.Add(a, uint32(by)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = os
	ot = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = ot
	mc = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = mc
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
aI:
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	lD = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	lE = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	lF = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	lG = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	lH = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	lI = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	lJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(l3)))
	hz = m.Env.PyObject_GetIter(m, l2)
	a = m.M
	if hz != 0 {
		goto bm
	}
	bt = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bt == 0 {
		goto bn
	}
	lK = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	lM = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[23])))
	if lM == 2 {
		goto bo
	}
	Fn187(m, b+527)
	a = m.M
bo:
	lN = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[24])))
	if lL == lO {
		goto bp
	}
	bu = b + 488
	hA = 0
	lP = m.G0
	hB = 48
	e = lP - hB
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bt
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(hA)
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(hA)
	lQ = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+47)) = uint8(lQ)
	Fn3039(m, e+36, e+47)
	a = m.M
	n6 = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(bu)+24)) = n6
	n7 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(bu)+16)) = n7
	n8 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(bu)+8)) = n8
	n9 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(bu))) = n9
	m.G0 = e + hB
bq:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	bv = b + 488
	oa = *(*int64)(unsafe.Add(a, uint32(bv)))
	*(*int64)(unsafe.Add(a, uint32(b)+372)) = oa
	ob = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = ob
	oc = *(*int64)(unsafe.Add(a, uint32(bv)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = oc
	od = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = od
	oe = *(*int64)(unsafe.Add(a, uint32(bv)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = oe
	of = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = of
	og = *(*int64)(unsafe.Add(a, uint32(bv)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+396)) = og
	oh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = oh
	lR = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = lR
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	hC = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hC {
		goto a
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hD
	if hD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	goto a
br:
	Fn194(m, 4, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	gj = m.Env.Malloc(m, aH)
	a = m.M
	if gj == 0 {
		goto br
	}
	gk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(Z) < uint32(gk) {
		goto bs
	}
	gl = gk
bt:
	gm = gl
	gn = aG
	gp = gj
	goto aN
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aB
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	nJ = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = nJ
	nK = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = nK
	nL = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = nL
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
G:
	gd = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ge = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if ge == 0 {
		goto bu
	}
	gf = ge
	cS = gd
bv:
	kU = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cS)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[19])))
	if 0 < kV {
		goto bw
	}
	Fn224(m, bb)
	a = m.M
v:
	gi = gf + -1
	if gi != 0 {
		gf = gi
		cS = cS + 4
		goto bv
	}
bu:
	kW = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if kW == 0 {
		an = cQ
		aB = dZ
		ao = cR
		goto i
	}
	m.Env.Free(m, gd)
	a = m.M
	an = cQ
	aB = dZ
	ao = cR
	goto i
k:
	Fn1268(m, b+4)
	a = m.M
	cQ = a9
	dZ = bO
	cR = ba
	goto G
bx:
	Fn194(m, 4, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	fd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = fb
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 34359738368
	co = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+37)))
	if z != 0 {
		goto by
	}
	cp = 2
	aW = 0
	cq = aF
I:
	aX = b + 240
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(co)
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d
	fh = b + 48 | 4
	aY = b + 424
	cs = cp
	v = aW
	fi = aF
	l = cq
	aZ = cr
bz:
	ct = base.B2i32(uint32(z) <= uint32(v))
	if ct == 0 {
		goto bA
	}
	fl = v
	a0 = fi
	cv = 2
bB:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cv
	if cs == 2 {
		goto bC
	}
	if uint32(z) <= uint32(v) {
		goto bD
	}
	fm = 0
bE:
	*(*uint8)(unsafe.Add(a, uint32(bV)+37)) = uint8(fm)
	fn = 1
	fo = aZ + fn
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fo
	if cs&fn != 0 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l
	Fn1891(m, b+48, jA, b+36, bV)
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	switch cw + 1 {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
	case 3:
		goto bI
	}
	nA = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nA
	nB = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nB
	nC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nC
	jb = *(*int64)(unsafe.Add(a, uint32(b)+56))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	fI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fI {
		goto J
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fJ
	if fJ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	fK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fK {
		goto K
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fL
	if fL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	if uint32(z) <= uint32(v) {
		a9 = cw
		bO = jb
		ba = fH
		goto k
	}
	fM = cw
	jc = jb
	fN = fH
bJ:
	Fn440(m, b+232)
	a = m.M
	a9 = fM
	bO = jc
	ba = fN
	goto k
bK:
	fa = m.Env.Malloc(m, aJ)
	a = m.M
	if fa == 0 {
		goto bx
	}
	fb = aI
	fc = fa
	goto H
aF:
	bW = *(*int32)(unsafe.Add(a, uint32(l2)))
	eb = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < eb {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = eb + 1
bL:
	i = Fn365(m, bW)
	a = m.M
	ec = *(*int32)(unsafe.Add(a, uint32(l3)))
	ed = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ed
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ec
	jC = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = jC
	m6 = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = m6
	m7 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = m7
	if ec != 0 {
		goto bM
	}
	aK = 10
bN:
	if 1073741823 < uint32(aK) {
		goto b
	}
	aL = aK << 2
	if 2147483645 <= uint32(aL) {
		goto b
	}
	jD = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bX = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	if aL != 0 {
		goto bO
	}
	ef = 0
	eg = 4
bP:
	eh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = eh
	*(*int64)(unsafe.Add(a, uint32(b)+220)) = 34359738368
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+37)))
	Fn297(m, b+368, i)
	a = m.M
	jF = *(*int32)(unsafe.Add(a, uint32(b)+368))
	switch jF {
	case 0:
		goto bQ
	default:
	case 2:
		b0 = 0
		goto L
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = m8
	m9 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = m9
	na = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = na
	nb = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nb
	bZ = m.G1
	jG = m.G0
	p = jG - 32
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(p))) = bZ + 206343
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bZ + 525636
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = b + 296
	ei = m.G2
	iZ = 32
	ej = 8
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = base.I64_extend_i32_u(ei+28)<<(uint(iZ)%64) | base.I64_extend_i32_u(p+ej)
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = base.I64_extend_i32_u(ei+ej)<<(uint(iZ)%64) | base.I64_extend_i32_u(p)
	jH = m.G1
	Fn217(m, jH+3518, p+16, bZ+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	bU = *(*int32)(unsafe.Add(a, uint32(l2)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741824 <= d8 {
		d = bU
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = d8 + 1
	jy = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = jy
bR:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(l3)))
	ea = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d9
	jz = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = jz
	m4 = *(*int64)(unsafe.Add(a, uint32(l3)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = m4
	m5 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = m5
	if d9 != 0 {
		goto bS
	}
	aI = 10
bT:
	if 1073741823 < uint32(aI) {
		goto b
	}
	aJ = aI << 2
	if 2147483645 <= uint32(aJ) {
		goto b
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	if aJ != 0 {
		goto bK
	}
	fb = 0
	fc = 4
	goto H
aK:
	aG = d7
	goto aL
bS:
	aI = ea
	goto bT
bM:
	aK = ed
	goto bN
bU:
	Fn194(m, 4, aL)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	ee = m.Env.Malloc(m, aL)
	a = m.M
	if ee == 0 {
		goto bU
	}
	ef = aK
	eg = ee
	goto bP
L:
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(bY)
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ek
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = i
	if b0 != 0 {
		goto bV
	}
	el = 2
bW:
	em = b + 112 | 4
	b1 = 0
	aM = b + 424
	t = b1
	en = el
	b2 = b1
	k = b0
	aa = 8
bX:
	Fn297(m, b+368, i)
	a = m.M
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+368))
	switch jJ {
	case 0:
		goto bY
	default:
	case 2:
		u = 0
		goto M
	}
	nc = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = nc
	nd = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nd
	ne = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ne
	nf = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nf
	b3 = m.G1
	jK = m.G0
	q = jK - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(q))) = b3 + 206343
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = b3 + 525636
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = b + 296
	eo = m.G2
	i0 = 32
	ep = 8
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = base.I64_extend_i32_u(eo+28)<<(uint(i0)%64) | base.I64_extend_i32_u(q+ep)
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = base.I64_extend_i32_u(eo+ep)<<(uint(i0)%64) | base.I64_extend_i32_u(q)
	jL = m.G1
	Fn217(m, jL+3518, q+16, b3+526580)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+372))
	b0 = jI
	goto L
bV:
	el = ek
	goto bW
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	if u != 0 {
		goto bZ
	}
	b4 = 2
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b4
	if en == 0 {
		goto b1
	}
	eq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eq {
		goto N
	}
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = er
	if er != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	if u == 0 {
		goto b2
	}
	Fn440(m, b+48)
	a = m.M
b2:
	if t == 0 {
		goto b3
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	es = *(*int32)(unsafe.Add(a, uint32(b)+220))
	et = *(*int32)(unsafe.Add(a, uint32(b)+40))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if eu == 0 {
		goto b4
	}
	ev = eu
	b5 = et
b5:
	jN = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b5)))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[19])))
	if 0 < jO {
		goto b6
	}
	Fn224(m, aN)
	a = m.M
w:
	ey = ev + -1
	if ey != 0 {
		ev = ey
		b5 = b5 + 4
		goto b5
	}
b4:
	b6 = 0
	jP = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if jP == b6 {
		az = b6
		aE = i1
		aA = es
		goto g
	}
	m.Env.Free(m, et)
	a = m.M
	az = b6
	aE = i1
	aA = es
	goto g
bY:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+372))
	u = jM
	goto M
bZ:
	b4 = 0
	goto b0
l:
	e8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e8 {
		goto O
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e9
	if e9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	t = aT
	en = b4
	b2 = eB
	k = u
	aa = aU
	goto bX
b7:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	nr = *(*int64)(unsafe.Add(a, uint32(b)+40))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn1268(m, b+220)
	a = m.M
	az = -1
	aE = nr
	aA = kj
	goto g
b1:
	if u != 0 {
		goto b8
	}
	ez = bY
b9:
	*(*uint8)(unsafe.Add(a, uint32(bX)+37)) = uint8(ez)
	eA = 1
	eB = b2 + eA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	Fn1891(m, b+112, jD, b+108, bX)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch b7 + eA {
	case 0:
		goto ca
	case 1:
		goto cb
	default:
	case 3:
		goto cc
	}
	nj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nj
	nk = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nk
	nl = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nl
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+120))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eI {
		goto P
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eJ
	if eJ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	eK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eK {
		goto Q
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = eL
	if eL != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Q:
	if u == 0 {
		dU = b7
		d3 = i2
		dV = eH
		goto s
	}
	Fn440(m, b+48)
	a = m.M
	dU = b7
	d3 = i2
	dV = eH
	goto s
b6:
	ew = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < ew {
		goto w
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = ex
	if ex != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	goto w
b8:
	ez = 0
	goto b9
cc:
	Fn1261(m, b+112)
	a = m.M
	aT = t
	aU = aa
	goto l
cd:
	Fn1268(m, em)
	a = m.M
	aT = t
	aU = aa
	goto l
c:
	e4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e4 {
		goto R
	}
	e5 = e4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = e5
	if e5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	e6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e6 {
		goto S
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = e7
	if e7 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	if u == 0 {
		goto ce
	}
	Fn440(m, b+48)
	a = m.M
ce:
	if ab != 0 {
		dU = D
		d3 = V
		dV = E
		goto s
	}
	dW = D
	d4 = V
	dX = E
	goto D
cb:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+120))
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2392(m, b+368, b+4)
	a = m.M
	eN = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if eN == -1 {
		goto cf
	}
	nm = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nm
	nn = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nn
	no = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = no
	np = *(*int64)(unsafe.Add(a, uint32(b)+376))
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	Fn1268(m, em)
	a = m.M
	D = eN
	ab = 1
	V = np
	E = j1
	goto c
ca:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2392(m, b+368, b+4)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if ai == -1 {
		goto cg
	}
	ng = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ng
	nh = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ni
	jQ = m.G1
	bM = *(*int64)(unsafe.Add(a, uint32(b)+376))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+372))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[19])))
	if 0 < jR {
		goto ch
	}
	Fn224(m, ah)
	a = m.M
	D = ai
	ab = 1
	V = bM
	E = aO
	goto c
cg:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	jS = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if b9 != jS {
		goto T
	}
	aP = b + 36
	jT = m.G0
	A = jT - 16
	m.G0 = A
	ca = 4
	eE = *(*int32)(unsafe.Add(a, uint32(aP)))
	jU = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	eF = eE << 1
	if uint32(ca) < uint32(eF) {
		goto ci
	}
	cb = ca
cj:
	eG = 4
	Fn3040(m, A+ca, eE, jU, cb, eG, eG)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if jV != 1 {
		goto ck
	}
	jW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	jX = *(*int32)(unsafe.Add(a, uint32(A)+12))
	Fn257(m, jW, jX)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	b8 = 1
	eC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eC {
		D = ai
		ab = b8
		V = bM
		E = aO
		goto c
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eD
	if eD != 0 {
		D = ai
		ab = b8
		V = bM
		E = aO
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	D = ai
	ab = b8
	V = bM
	E = aO
	goto c
T:
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(jZ+b9<<2))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b9 + 1
	aT = t
	aU = aa
	goto l
ci:
	cb = eF
	goto cj
ck:
	jY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(aP))) = cb
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = jY
	m.G0 = A + 16
	goto T
cf:
	if base.B2i32(u == 0)&base.B2i32(bY&255 != b1) != 0 {
		goto cd
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(aj) <= uint32(j2-t) {
		goto cl
	}
	aQ = b + 220
	j3 = m.G0
	B = j3 - 16
	m.G0 = B
	cc = aj + t
	if uint32(aj) <= uint32(cc) {
		goto cm
	}
	eO = 0
	Fn257(m, eO, eO)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
U:
	if j0 == 0 {
		goto cn
	}
	m.Env.Free(m, eM)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cn
	if jE&1 == 0 {
		aT = cn
		aU = e2
		goto l
	}
	e3 = 0
	nq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	ki = *(*int32)(unsafe.Add(a, uint32(b)+220))
	D = e3
	ab = e3
	V = nq
	E = ki
	goto c
V:
	eR = 72
	i3 = base.I64_extend_i32_u(b2)
	eS = cg
	ci = ch + cg*eR
	cj = eM
	eT = aj * eR
co:
	base.MemoryCopy(m, b+368, cj, int32(72))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if eU == -1 {
		goto cp
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if ck != eU {
		goto W
	}
	kb = m.G0
	C = kb - 16
	m.G0 = C
	cl = 4
	eV = *(*int32)(unsafe.Add(a, uint32(aM)))
	kc = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	eW = eV << 1
	if uint32(cl) < uint32(eW) {
		goto cq
	}
	cm = cl
cr:
	Fn259(m, C+cl, eV, kc, cm, 8, 16)
	a = m.M
	kd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if kd != 1 {
		goto cs
	}
	ke = *(*int32)(unsafe.Add(a, uint32(C)+8))
	kf = *(*int32)(unsafe.Add(a, uint32(C)+12))
	Fn257(m, ke, kf)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	if aj == 0 {
		cn = t
		e2 = aa
		goto U
	}
	cg = t
	ch = aa
	goto V
ct:
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ka = *(*int32)(unsafe.Add(a, uint32(b)+228))
	cg = ka
	ch = j9
	goto V
cm:
	cd = 4
	eP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	j4 = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	eQ = eP << 1
	if uint32(cc) < uint32(eQ) {
		goto cu
	}
	ce = cc
cv:
	if uint32(ce) < uint32(cd) {
		goto cw
	}
	cf = ce
cx:
	Fn259(m, B+cd, eP, j4, cf, 8, 72)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if j5 != 1 {
		goto cy
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	j7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	Fn257(m, j6, j7)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cu:
	ce = eQ
	goto cv
cw:
	cf = cd
	goto cx
cy:
	j8 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cf
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = j8
	m.G0 = B + 16
	goto ct
cz:
	cn = e0
	e2 = ch
	goto U
X:
	aS = 72
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eY
	eZ = b + 296
	base.MemoryCopy(m, eZ, b+368, aS)
	base.MemoryCopy(m, ci, eZ, aS)
	e0 = eS + 1
	e1 = eT + -72
	if e1 != 0 {
		eS = e0
		ci = ci + aS
		cj = cj + aS
		eT = e1
		goto co
	}
	goto cz
cp:
	aR = m.Env.Malloc(m, int32(48))
	a = m.M
	if aR == 0 {
		goto b7
	}
	*(*int64)(unsafe.Add(a, uint32(aR)+8)) = i3
	*(*int32)(unsafe.Add(a, uint32(aR))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 3
	eY = 1
	goto X
W:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+428))
	eX = kh + ck<<4
	*(*int64)(unsafe.Add(a, uint32(eX)+8)) = i3
	*(*int32)(unsafe.Add(a, uint32(eX))) = 2
	eY = ck + 1
	goto X
cq:
	cm = eW
	goto cr
cs:
	kg = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(aM))) = cm
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = kg
	m.G0 = C + 16
	goto W
by:
	fe = 0
	aV = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ff = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ff {
		cp = fe
		aW = 1
		cq = aV
		goto I
	}
	fg = 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ff + fg
	cp = fe
	aW = fg
	cq = aV
	goto I
bA:
	cu = *(*int32)(unsafe.Add(a, uint32(d+16+v<<2)))
	fj = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < fj {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = fj + 1
cA:
	fk = v + 1
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = fk
	fl = fk
	a0 = cu
	cv = 0
	goto bB
m:
	gb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gb {
		goto Y
	}
	gc = gb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = gc
	if gc != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	cs = cv
	v = fl
	fi = a0
	l = a0
	aZ = fo
	goto bz
cB:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cD:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cE:
	nI = *(*int64)(unsafe.Add(a, uint32(b)+224))
	kT = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn1268(m, b+4)
	a = m.M
	an = -1
	aB = nI
	ao = kT
	goto i
bI:
	Fn1261(m, b+48)
	a = m.M
	goto m
cF:
	Fn1268(m, fh)
	a = m.M
	goto m
d:
	f7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < f7 {
		goto Z
	}
	f8 = f7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = f8
	if f8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Z:
	f9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f9 {
		goto aa
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ga
	if ga != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aa:
	if uint32(z) <= uint32(v) {
		goto cG
	}
	Fn440(m, b+232)
	a = m.M
cG:
	if ac != 0 {
		a9 = I
		bO = W
		ba = J
		goto k
	}
	cQ = I
	dZ = W
	cR = J
	goto G
bH:
	am = *(*int32)(unsafe.Add(a, uint32(b)+60))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2392(m, b+368, b+112)
	a = m.M
	fP = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if fP == -1 {
		goto cH
	}
	nD = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nD
	nE = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nE
	nF = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nF
	nG = *(*int64)(unsafe.Add(a, uint32(b)+376))
	kA = *(*int32)(unsafe.Add(a, uint32(b)+372))
	Fn1268(m, fh)
	a = m.M
	ac = 1
	I = fP
	W = nG
	J = kA
	goto d
bG:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2392(m, b+368, b+112)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if al == -1 {
		goto cI
	}
	nx = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nx
	ny = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ny
	nz = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nz
	kp = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+372))
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[19])))
	if 0 < kq {
		goto cJ
	}
	Fn224(m, ak)
	a = m.M
	ac = 1
	I = al
	W = bN
	J = a3
	goto d
bF:
	ns = *(*int64)(unsafe.Add(a, uint32(aX)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ns
	nt = *(*int64)(unsafe.Add(a, uint32(aX)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nt
	nu = *(*int64)(unsafe.Add(a, uint32(aX)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nu
	nv = *(*int64)(unsafe.Add(a, uint32(aX)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nv
	Fn2024(m, b+296|4, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = -2147483620
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fy
	ko = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cz = *(*int32)(unsafe.Add(a, uint32(ko)))
	g = m.Env.Malloc(m, int32(72))
	a = m.M
	if g == fy {
		goto cD
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < fz {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = fz + 1
cK:
	a2 = m.Env.Malloc(m, int32(48))
	a = m.M
	if a2 == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cz
	*(*int32)(unsafe.Add(a, uint32(g))) = -1
	nw = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = nw
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = i5
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = i6
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = i7
	i8 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = i8
	i9 = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(g)+48)) = i9
	*(*int64)(unsafe.Add(a, uint32(a2)+8)) = base.I64_extend_i32_u(aZ)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i5
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i6
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i7
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i8
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i9
	cA = 1
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = cA
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = a2
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 3
	fA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fA {
		goto ab
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fB
	if fB != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	ja = base.I64_extend_i32_u(g) | 4294967296
	cB = 0
	if ct == cB {
		fM = cB
		jc = ja
		fN = cA
		goto bJ
	}
	a9 = cB
	bO = ja
	ba = cA
	goto k
bC:
	fp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fp {
		goto ac
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fq
	if fq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ac:
	if uint32(z) <= uint32(v) {
		goto cL
	}
	Fn440(m, b+232)
	a = m.M
cL:
	kk = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if kk == 0 {
		goto cE
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(b)+4))
	fs = *(*int32)(unsafe.Add(a, uint32(b)+224))
	ft = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if ft == 0 {
		goto cM
	}
	fu = ft
	cx = fs
cN:
	kl = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cx)))
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[19])))
	if 0 < km {
		goto cO
	}
	Fn224(m, a1)
	a = m.M
x:
	fx = fu + -1
	if fx != 0 {
		fu = fx
		cx = cx + 4
		goto cN
	}
cM:
	cy = 0
	kn = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if kn == cy {
		an = cy
		aB = i4
		ao = fr
		goto i
	}
	m.Env.Free(m, fs)
	a = m.M
	an = cy
	aB = i4
	ao = fr
	goto i
bD:
	fm = co
	goto bE
cO:
	fv = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fv {
		goto x
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fw
	if fw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	goto x
cI:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+228))
	kr = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if cD != kr {
		goto ad
	}
	a4 = b + 220
	ks = m.G0
	F = ks - 16
	m.G0 = F
	cE = 4
	fE = *(*int32)(unsafe.Add(a, uint32(a4)))
	kt = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	fF = fE << 1
	if uint32(cE) < uint32(fF) {
		goto cP
	}
	cF = cE
cQ:
	fG = 4
	Fn3040(m, F+cE, fE, kt, cF, fG, fG)
	a = m.M
	ku = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if ku != 1 {
		goto cR
	}
	kv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	kw = *(*int32)(unsafe.Add(a, uint32(F)+12))
	Fn257(m, kv, kw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	cC = 1
	fC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fC {
		ac = cC
		I = al
		W = bN
		J = a3
		goto d
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fD
	if fD != 0 {
		ac = cC
		I = al
		W = bN
		J = a3
		goto d
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	ac = cC
	I = al
	W = bN
	J = a3
	goto d
ad:
	ky = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(ky+cD<<2))) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = cD + 1
	goto m
cP:
	cF = fF
	goto cQ
cR:
	kx = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(a4))) = cF
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = kx
	m.G0 = F + 16
	goto ad
cH:
	if base.B2i32(co&255 != cr)&ct != 0 {
		goto cF
	}
	kB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(am) <= uint32(kB-a5) {
		goto cS
	}
	a6 = b + 4
	kC = m.G0
	G = kC - 16
	m.G0 = G
	cG = am + a5
	if uint32(am) <= uint32(cG) {
		goto cT
	}
	fQ = 0
	Fn257(m, fQ, fQ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	if kz == 0 {
		goto cU
	}
	m.Env.Free(m, fO)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f5
	if jB&1 == 0 {
		goto m
	}
	f6 = 0
	nH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	kS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ac = f6
	I = f6
	W = nH
	J = kS
	goto d
af:
	fU = 72
	jd = base.I64_extend_i32_u(aZ)
	fV = cK
	cL = fT + cK*fU
	cM = fO
	fW = am * fU
cV:
	base.MemoryCopy(m, b+368, cM, int32(72))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if fX == -1 {
		goto cW
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if cN != fX {
		goto ag
	}
	kL = m.G0
	H = kL - 16
	m.G0 = H
	cO = 4
	fY = *(*int32)(unsafe.Add(a, uint32(aY)))
	kM = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	fZ = fY << 1
	if uint32(cO) < uint32(fZ) {
		goto cX
	}
	cP = cO
cY:
	Fn259(m, H+cO, fY, kM, cP, 8, 16)
	a = m.M
	kN = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if kN != 1 {
		goto cZ
	}
	kO = *(*int32)(unsafe.Add(a, uint32(H)+8))
	kP = *(*int32)(unsafe.Add(a, uint32(H)+12))
	Fn257(m, kO, kP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	if am == 0 {
		f5 = a5
		goto ae
	}
	kK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cK = a5
	fT = kK
	goto af
c0:
	kI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cK = kJ
	fT = kI
	goto af
cT:
	cH = 4
	fR = *(*int32)(unsafe.Add(a, uint32(a6)))
	kD = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	fS = fR << 1
	if uint32(cG) < uint32(fS) {
		goto c1
	}
	cI = cG
c2:
	if uint32(cI) < uint32(cH) {
		goto c3
	}
	cJ = cI
c4:
	Fn259(m, G+cH, fR, kD, cJ, 8, 72)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if kE != 1 {
		goto c5
	}
	kF = *(*int32)(unsafe.Add(a, uint32(G)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(G)+12))
	Fn257(m, kF, kG)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	cI = fS
	goto c2
c3:
	cJ = cH
	goto c4
c5:
	kH = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(a6))) = cJ
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = kH
	m.G0 = G + 16
	goto c0
c6:
	f5 = f3
	goto ae
ah:
	a8 = 72
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = f1
	f2 = b + 296
	base.MemoryCopy(m, f2, b+368, a8)
	base.MemoryCopy(m, cL, f2, a8)
	f3 = fV + 1
	f4 = fW + -72
	if f4 != 0 {
		fV = f3
		cL = cL + a8
		cM = cM + a8
		fW = f4
		goto cV
	}
	goto c6
cW:
	a7 = m.Env.Malloc(m, int32(48))
	a = m.M
	if a7 == 0 {
		goto cB
	}
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = jd
	*(*int32)(unsafe.Add(a, uint32(a7))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 3
	f1 = 1
	goto ah
ag:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+428))
	f0 = kR + cN<<4
	*(*int64)(unsafe.Add(a, uint32(f0)+8)) = jd
	*(*int32)(unsafe.Add(a, uint32(f0))) = 2
	f1 = cN + 1
	goto ah
cX:
	cP = fZ
	goto cY
cZ:
	kQ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(aY))) = cP
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = kQ
	m.G0 = H + 16
	goto ag
bw:
	gg = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < gg {
		goto v
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = gh
	if gh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto v
bs:
	gl = Z
	goto bt
aO:
	gr = 0
	kX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(kX)))
	gs = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < gs {
		cU = gr
		bd = 1
		cV = bc
		goto A
	}
	gt = 1
	*(*int32)(unsafe.Add(a, uint32(bc))) = gs + gt
	cU = gr
	bd = gt
	cV = bc
	goto A
aS:
	kY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(kY+w<<2)))
	gx = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < gx {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = gx + 1
c7:
	gy = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gy
	gz = gy
	bh = cZ
	c0 = 0
	goto aT
aQ:
	ad = Z
	goto aR
n:
	hp = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hp {
		goto ai
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hq
	if hq != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ai:
	cX = c0
	w = gz
	gv = bh
	n = bh
	bg = gC
	goto aP
c8:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	n2 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn1268(m, b+4)
	a = m.M
	as = -1
	aC = n2
	at = ly
	goto j
a0:
	Fn1261(m, b+48)
	a = m.M
	goto n
dc:
	Fn1268(m, gu)
	a = m.M
	goto n
e:
	hl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < hl {
		goto aj
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = hm
	if hm != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aj:
	hn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hn {
		goto ak
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ho
	if ho != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ak:
	if uint32(ad) <= uint32(w) {
		goto dd
	}
	Fn440(m, b+152)
	a = m.M
dd:
	if ae != 0 {
		bq = O
		bQ = X
		br = P
		goto p
	}
	dl = O
	d0 = X
	dm = P
	goto a2
aZ:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	le = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2392(m, b+368, b+112)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if g3 == -1 {
		goto de
	}
	nX = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nX
	nY = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nY
	nZ = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nZ
	n0 = *(*int64)(unsafe.Add(a, uint32(b)+376))
	lf = *(*int32)(unsafe.Add(a, uint32(b)+372))
	Fn1268(m, gu)
	a = m.M
	ae = 1
	O = g3
	X = n0
	P = lf
	goto e
aY:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2392(m, b+368, b+112)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if aq == -1 {
		goto df
	}
	nR = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = nR
	nS = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = nS
	nT = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = nT
	k4 = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(b)+376))
	bk = *(*int32)(unsafe.Add(a, uint32(b)+372))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[19])))
	if 0 < k5 {
		goto dg
	}
	Fn224(m, ap)
	a = m.M
	ae = 1
	O = aq
	X = bP
	P = bk
	goto e
aX:
	nM = *(*int64)(unsafe.Add(a, uint32(be)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = nM
	nN = *(*int64)(unsafe.Add(a, uint32(be)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = nN
	nO = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = nO
	nP = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = nP
	Fn2024(m, b+296|4, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = -2147483620
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = gM
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	c4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == gM {
		goto da
	}
	gN = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < gN {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = gN + 1
dh:
	bj = m.Env.Malloc(m, int32(48))
	a = m.M
	if bj == 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(h))) = -1
	nQ = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = nQ
	jf = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = jf
	jg = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = jg
	jh = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = jh
	ji = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = ji
	jj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = jj
	*(*int64)(unsafe.Add(a, uint32(bj)+8)) = base.I64_extend_i32_u(bg)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jf
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jg
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = jh
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = ji
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jj
	c5 = 1
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = c5
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = bj
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 3
	gO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gO {
		goto al
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gP
	if gP != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
al:
	jk = base.I64_extend_i32_u(h) | 4294967296
	c6 = 0
	if cY == c6 {
		g0 = c6
		jm = jk
		g1 = c5
		goto a1
	}
	bq = c6
	bQ = jk
	br = c5
	goto p
aU:
	gD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gD {
		goto am
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gE
	if gE != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
am:
	if uint32(ad) <= uint32(w) {
		goto di
	}
	Fn440(m, b+152)
	a = m.M
di:
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if kZ == 0 {
		goto db
	}
	je = *(*int64)(unsafe.Add(a, uint32(b)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+224))
	gH = *(*int32)(unsafe.Add(a, uint32(b)+228))
	if gH == 0 {
		goto dj
	}
	gI = gH
	c2 = gG
dk:
	k0 = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(c2)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[19])))
	if 0 < k1 {
		goto dl
	}
	Fn224(m, bi)
	a = m.M
y:
	gL = gI + -1
	if gL != 0 {
		gI = gL
		c2 = c2 + 4
		goto dk
	}
dj:
	c3 = 0
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if k2 == c3 {
		as = c3
		aC = je
		at = gF
		goto j
	}
	m.Env.Free(m, gG)
	a = m.M
	as = c3
	aC = je
	at = gF
	goto j
aV:
	gA = cT
	goto aW
dl:
	gJ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < gJ {
		goto y
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = gK
	if gK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	goto y
df:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+228))
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if c8 != k6 {
		goto an
	}
	bl = b + 220
	k7 = m.G0
	K = k7 - 16
	m.G0 = K
	c9 = 4
	gS = *(*int32)(unsafe.Add(a, uint32(bl)))
	k8 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	gT = gS << 1
	if uint32(c9) < uint32(gT) {
		goto dm
	}
	da = c9
dn:
	gU = 4
	Fn3040(m, K+c9, gS, k8, da, gU, gU)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if k9 != 1 {
		goto do
	}
	la = *(*int32)(unsafe.Add(a, uint32(K)+8))
	lb = *(*int32)(unsafe.Add(a, uint32(K)+12))
	Fn257(m, la, lb)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dg:
	c7 = 1
	gQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gQ {
		ae = c7
		O = aq
		X = bP
		P = bk
		goto e
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gR
	if gR != 0 {
		ae = c7
		O = aq
		X = bP
		P = bk
		goto e
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ae = c7
	O = aq
	X = bP
	P = bk
	goto e
an:
	ld = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(ld+c8<<2))) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = c8 + 1
	goto n
dm:
	da = gT
	goto dn
do:
	lc = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(bl))) = da
	*(*int32)(unsafe.Add(a, uint32(bl)+4)) = lc
	m.G0 = K + 16
	goto an
de:
	if base.B2i32(cT&255 != cW)&cY != 0 {
		goto dc
	}
	lg = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ar) <= uint32(lg-bm) {
		goto dp
	}
	bn = b + 4
	lh = m.G0
	L = lh - 16
	m.G0 = L
	db = ar + bm
	if uint32(ar) <= uint32(db) {
		goto dq
	}
	g4 = 0
	Fn257(m, g4, g4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	if le == 0 {
		goto dr
	}
	m.Env.Free(m, g2)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hj
	if jx&1 == 0 {
		goto n
	}
	hk = 0
	n1 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	lx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ae = hk
	O = hk
	X = n1
	P = lx
	goto e
ap:
	g8 = 72
	jn = base.I64_extend_i32_u(bg)
	g9 = df
	dg = g7 + df*g8
	dh = g2
	ha = ar * g8
ds:
	base.MemoryCopy(m, b+368, dh, int32(72))
	hb = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if hb == -1 {
		goto dt
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if di != hb {
		goto aq
	}
	lq = m.G0
	N = lq - 16
	m.G0 = N
	dj = 4
	hc = *(*int32)(unsafe.Add(a, uint32(bf)))
	lr = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	hd = hc << 1
	if uint32(dj) < uint32(hd) {
		goto du
	}
	dk = dj
dv:
	Fn259(m, N+dj, hc, lr, dk, 8, 16)
	a = m.M
	ls = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ls != 1 {
		goto dw
	}
	lt = *(*int32)(unsafe.Add(a, uint32(N)+8))
	lu = *(*int32)(unsafe.Add(a, uint32(N)+12))
	Fn257(m, lt, lu)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dp:
	if ar == 0 {
		hj = bm
		goto ao
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	df = bm
	g7 = lp
	goto ap
dx:
	ln = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+12))
	df = lo
	g7 = ln
	goto ap
dq:
	dc = 4
	g5 = *(*int32)(unsafe.Add(a, uint32(bn)))
	li = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	g6 = g5 << 1
	if uint32(db) < uint32(g6) {
		goto dy
	}
	dd = db
dz:
	if uint32(dd) < uint32(dc) {
		goto dA
	}
	de = dd
dB:
	Fn259(m, L+dc, g5, li, de, 8, 72)
	a = m.M
	lj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if lj != 1 {
		goto dC
	}
	lk = *(*int32)(unsafe.Add(a, uint32(L)+8))
	ll = *(*int32)(unsafe.Add(a, uint32(L)+12))
	Fn257(m, lk, ll)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	dd = g6
	goto dz
dA:
	de = dc
	goto dB
dC:
	lm = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(bn))) = de
	*(*int32)(unsafe.Add(a, uint32(bn)+4)) = lm
	m.G0 = L + 16
	goto dx
dD:
	hj = hh
	goto ao
ar:
	bp = 72
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = hf
	hg = b + 296
	base.MemoryCopy(m, hg, b+368, bp)
	base.MemoryCopy(m, dg, hg, bp)
	hh = g9 + 1
	hi = ha + -72
	if hi != 0 {
		g9 = hh
		dg = dg + bp
		dh = dh + bp
		ha = hi
		goto ds
	}
	goto dD
dt:
	bo = m.Env.Malloc(m, int32(48))
	a = m.M
	if bo == 0 {
		goto c8
	}
	*(*int64)(unsafe.Add(a, uint32(bo)+8)) = jn
	*(*int32)(unsafe.Add(a, uint32(bo))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 3
	hf = 1
	goto ar
aq:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+428))
	he = lw + di<<4
	*(*int64)(unsafe.Add(a, uint32(he)+8)) = jn
	*(*int32)(unsafe.Add(a, uint32(he))) = 2
	hf = di + 1
	goto ar
du:
	dk = hd
	goto dv
dw:
	lv = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(bf))) = dk
	*(*int32)(unsafe.Add(a, uint32(bf)+4)) = lv
	m.G0 = N + 16
	goto aq
a5:
	hu = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < hu {
		goto q
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = hv
	if hv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	goto q
bp:
	Fn193(m, bt)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = lH
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = lF
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = lG
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = lI
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = lJ
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = hx
	if hy&1 != 0 {
		goto dE
	}
	hE = 10
dF:
	Fn2393(m, l0+8, hz, hE, b+368, lE, lD, lC&1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < hF {
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = hG
	if hG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	goto a
bn:
	Fn189(m, b+488)
	a = m.M
	goto bq
dE:
	hE = hx
	goto dF
bk:
	Fn193(m, bw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = lW
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = lY
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = lZ
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = hI
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = hH
	if hI&1 != 0 {
		goto dG
	}
	hM = 10
dH:
	Fn2393(m, l0+8, hJ, hM, b+368, lU, lT, lS&1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
bi:
	Fn189(m, b+448)
	a = m.M
	goto bl
dG:
	hM = hH
	goto dH
bc:
	bz = hO
	goto bd
dI:
	Fn194(m, 4, bA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
be:
	hP = m.Env.Malloc(m, bA)
	a = m.M
	if hP == 0 {
		goto dI
	}
	hQ = bz
	hR = hP
	goto bf
F:
	*(*uint8)(unsafe.Add(a, uint32(b)+96)) = uint8(dp)
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = hV
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	if dr != 0 {
		goto dJ
	}
	hW = 2
dK:
	hX = b + 112 | 4
	ds = 0
	bB = b + 424
	x = ds
	hY = hW
	dt = ds
	o = dr
	af = 8
dL:
	Fn297(m, b+368, j)
	a = m.M
	ml = *(*int32)(unsafe.Add(a, uint32(b)+368))
	switch ml {
	case 0:
		goto dM
	default:
	case 2:
		y = 0
		goto as
	}
	oA = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = oA
	oB = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = oB
	oC = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = oC
	oD = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = oD
	du = m.G1
	mm = m.G0
	s = mm - 32
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(s))) = du + 206377
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = du + 525636
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = b + 296
	hZ = m.G2
	jp = 32
	h0 = 8
	*(*int64)(unsafe.Add(a, uint32(s)+24)) = base.I64_extend_i32_u(hZ+28)<<(uint(jp)%64) | base.I64_extend_i32_u(s+h0)
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = base.I64_extend_i32_u(hZ+h0)<<(uint(jp)%64) | base.I64_extend_i32_u(s)
	mn = m.G1
	Fn217(m, mn+3518, s+16, du+526596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	mk = *(*int32)(unsafe.Add(a, uint32(b)+372))
	dr = mk
	goto F
dJ:
	hW = hV
	goto dK
as:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	if y != 0 {
		goto dN
	}
	dv = 2
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dv
	if hY == 0 {
		goto dP
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < h1 {
		goto at
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = h2
	if h2 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
at:
	if y == 0 {
		goto dQ
	}
	Fn440(m, b+48)
	a = m.M
dQ:
	if x == 0 {
		goto dR
	}
	jq = *(*int64)(unsafe.Add(a, uint32(b)+224))
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+220))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if h5 == 0 {
		goto dS
	}
	h6 = h5
	dw = h4
dT:
	mp = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dw)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[19])))
	if 0 < mq {
		goto dU
	}
	Fn224(m, bC)
	a = m.M
z:
	h9 = h6 + -1
	if h9 != 0 {
		h6 = h9
		dw = dw + 4
		goto dT
	}
dS:
	dx = 0
	mr = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if mr == dx {
		ax = dx
		aD = jq
		ay = h3
		goto h
	}
	m.Env.Free(m, h4)
	a = m.M
	ax = dx
	aD = jq
	ay = h3
	goto h
dM:
	mo = *(*int32)(unsafe.Add(a, uint32(b)+372))
	y = mo
	goto as
dN:
	dv = 0
	goto dO
o:
	iK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iK {
		goto au
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iL
	if iL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
au:
	x = bI
	hY = dv
	dt = ic
	o = y
	af = bJ
	goto dL
dV:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	oP = *(*int64)(unsafe.Add(a, uint32(b)+40))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn1268(m, b+220)
	a = m.M
	ax = -1
	aD = oP
	ay = mV
	goto h
dP:
	if y != 0 {
		goto dW
	}
	ia = dp
dX:
	*(*uint8)(unsafe.Add(a, uint32(do)+37)) = uint8(ia)
	ib = 1
	ic = dt + ib
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ic
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	Fn1891(m, b+112, mf, b+108, do)
	a = m.M
	dy = *(*int32)(unsafe.Add(a, uint32(b)+112))
	switch dy + ib {
	case 0:
		goto dY
	case 1:
		goto dZ
	default:
	case 3:
		goto d0
	}
	oH = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = oH
	oI = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = oI
	oJ = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = oJ
	jr = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ij = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ik = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ik {
		goto av
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = il
	if il != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
av:
	im = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < im {
		goto aw
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = in
	if in != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aw:
	if y == 0 {
		dP = dy
		d1 = jr
		dQ = ij
		goto u
	}
	Fn440(m, b+48)
	a = m.M
	dP = dy
	d1 = jr
	dQ = ij
	goto u
dU:
	h7 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < h7 {
		goto z
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = h8
	if h8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	goto z
dW:
	ia = 0
	goto dX
d0:
	Fn1261(m, b+112)
	a = m.M
	bI = x
	bJ = af
	goto o
d1:
	Fn1268(m, hX)
	a = m.M
	bI = x
	bJ = af
	goto o
f:
	iG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < iG {
		goto ax
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = iH
	if iH != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ax:
	iI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < iI {
		goto ay
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = iJ
	if iJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ay:
	if y == 0 {
		goto d2
	}
	Fn440(m, b+48)
	a = m.M
d2:
	if ag != 0 {
		dP = T
		d1 = Y
		dQ = U
		goto u
	}
	dR = T
	d2 = Y
	dS = U
	goto E
dZ:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	io = *(*int32)(unsafe.Add(a, uint32(b)+120))
	mC = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2392(m, b+368, b+4)
	a = m.M
	ip = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if ip == -1 {
		goto d3
	}
	oK = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = oK
	oL = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = oL
	oM = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = oM
	oN = *(*int64)(unsafe.Add(a, uint32(b)+376))
	mD = *(*int32)(unsafe.Add(a, uint32(b)+372))
	Fn1268(m, hX)
	a = m.M
	T = ip
	ag = 1
	Y = oN
	U = mD
	goto f
dY:
	au = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn2392(m, b+368, b+4)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+368))
	if av == -1 {
		goto d4
	}
	oE = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = oE
	oF = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = oF
	oG = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = oG
	ms = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(b)+376))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+372))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[19])))
	if 0 < mt {
		goto d5
	}
	Fn224(m, au)
	a = m.M
	T = av
	ag = 1
	Y = bR
	U = bD
	goto f
d4:
	dA = *(*int32)(unsafe.Add(a, uint32(b)+44))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if dA != mu {
		goto az
	}
	bE = b + 36
	mv = m.G0
	Q = mv - 16
	m.G0 = Q
	dB = 4
	ig = *(*int32)(unsafe.Add(a, uint32(bE)))
	mw = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ih = ig << 1
	if uint32(dB) < uint32(ih) {
		goto d6
	}
	dC = dB
d7:
	ii = 4
	Fn3040(m, Q+dB, ig, mw, dC, ii, ii)
	a = m.M
	mx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if mx != 1 {
		goto d8
	}
	my = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	mz = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	Fn257(m, my, mz)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	dz = 1
	id = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < id {
		T = av
		ag = dz
		Y = bR
		U = bD
		goto f
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ie
	if ie != 0 {
		T = av
		ag = dz
		Y = bR
		U = bD
		goto f
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	T = av
	ag = dz
	Y = bR
	U = bD
	goto f
az:
	mB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(mB+dA<<2))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dA + 1
	bI = x
	bJ = af
	goto o
d6:
	dC = ih
	goto d7
d8:
	mA = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	*(*int32)(unsafe.Add(a, uint32(bE))) = dC
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = mA
	m.G0 = Q + 16
	goto az
d3:
	if base.B2i32(y == 0)&base.B2i32(dp&255 != ds) != 0 {
		goto d1
	}
	mE = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if uint32(aw) <= uint32(mE-x) {
		goto d9
	}
	bF = b + 220
	mF = m.G0
	R = mF - 16
	m.G0 = R
	dD = aw + x
	if uint32(aw) <= uint32(dD) {
		goto ea
	}
	iq = 0
	Fn257(m, iq, iq)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	if mC == 0 {
		goto eb
	}
	m.Env.Free(m, io)
	a = m.M
eb:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dO
	if mg&1 == 0 {
		bI = dO
		bJ = iE
		goto o
	}
	iF = 0
	oO = *(*int64)(unsafe.Add(a, uint32(b)+224))
	mU = *(*int32)(unsafe.Add(a, uint32(b)+220))
	T = iF
	ag = iF
	Y = oO
	U = mU
	goto f
aB:
	it = 72
	js = base.I64_extend_i32_u(dt)
	iu = dH
	dJ = dI + dH*it
	dK = io
	iv = aw * it
ec:
	base.MemoryCopy(m, b+368, dK, int32(72))
	iw = *(*int32)(unsafe.Add(a, uint32(b)+424))
	if iw == -1 {
		goto ed
	}
	dL = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if dL != iw {
		goto aC
	}
	mN = m.G0
	S = mN - 16
	m.G0 = S
	dM = 4
	ix = *(*int32)(unsafe.Add(a, uint32(bB)))
	mO = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	iy = ix << 1
	if uint32(dM) < uint32(iy) {
		goto ee
	}
	dN = dM
ef:
	Fn259(m, S+dM, ix, mO, dN, 8, 16)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if mP != 1 {
		goto eg
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(S)+8))
	mR = *(*int32)(unsafe.Add(a, uint32(S)+12))
	Fn257(m, mQ, mR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	if aw == 0 {
		dO = x
		iE = af
		goto aA
	}
	dH = x
	dI = af
	goto aB
eh:
	mL = *(*int32)(unsafe.Add(a, uint32(b)+224))
	mM = *(*int32)(unsafe.Add(a, uint32(b)+228))
	dH = mM
	dI = mL
	goto aB
ea:
	dE = 4
	ir = *(*int32)(unsafe.Add(a, uint32(bF)))
	mG = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	is = ir << 1
	if uint32(dD) < uint32(is) {
		goto ei
	}
	dF = dD
ej:
	if uint32(dF) < uint32(dE) {
		goto ek
	}
	dG = dF
el:
	Fn259(m, R+dE, ir, mG, dG, 8, 72)
	a = m.M
	mH = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if mH != 1 {
		goto em
	}
	mI = *(*int32)(unsafe.Add(a, uint32(R)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(R)+12))
	Fn257(m, mI, mJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ei:
	dF = is
	goto ej
ek:
	dG = dE
	goto el
em:
	mK = *(*int32)(unsafe.Add(a, uint32(R)+8))
	*(*int32)(unsafe.Add(a, uint32(bF))) = dG
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = mK
	m.G0 = R + 16
	goto eh
en:
	dO = iC
	iE = dI
	goto aA
aD:
	bH = 72
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = iA
	iB = b + 296
	base.MemoryCopy(m, iB, b+368, bH)
	base.MemoryCopy(m, dJ, iB, bH)
	iC = iu + 1
	iD = iv + -72
	if iD != 0 {
		iu = iC
		dJ = dJ + bH
		dK = dK + bH
		iv = iD
		goto ec
	}
	goto en
ed:
	bG = m.Env.Malloc(m, int32(48))
	a = m.M
	if bG == 0 {
		goto dV
	}
	*(*int64)(unsafe.Add(a, uint32(bG)+8)) = js
	*(*int32)(unsafe.Add(a, uint32(bG))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 3
	iA = 1
	goto aD
aC:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+428))
	iz = mT + dL<<4
	*(*int64)(unsafe.Add(a, uint32(iz)+8)) = js
	*(*int32)(unsafe.Add(a, uint32(iz))) = 2
	iA = dL + 1
	goto aD
ee:
	dN = iy
	goto ef
eg:
	mS = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(bB))) = dN
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = mS
	m.G0 = S + 16
	goto aC
bb:
	iQ = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < iQ {
		goto t
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = iR
	if iR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
	goto t
a8:
	iW = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < iW {
		goto r
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = iX
	if iX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	goto r
}
func Fn2519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var bT, kH, b, kI, ge, kJ, cT, kK, gf, gg, u, gh, gi, am, gj, gk int32
	var gl, kL, R, eb, gm, ec, gn, kM, cU, gp, kN, cV, cp, gq, kO, kP int32
	var ed, kQ, gr, kR, kS, ee, gs, gt, gu, kT, gv, ef, eg, kU, gw, eh int32
	var gx, cW, gy, cq, cX, kV, gz, kW, ei, kX, kY, kZ, gA, k0, bp, k1 int32
	var k2, gB, gC, gD, gE, ej, gF, k3, gG, gH, gI, ek, cY, gJ, gK, gL int32
	var gM, J, bU, gN, gO, gP, gQ, v, el, K, t, bV, bW, bX, aO, cZ int32
	var em, gR, gS, gT, gU, k4, gV, gW, gX, en, eo, ep, eq, bq, er, es int32
	var et, bY, gY, c0, c1, k5, k6, gZ, bZ, k7, k8, k9, la, lb, g0, lc int32
	var g1, A, ld, c2, g2, g3, le, lf, eu, y, b0, b1, b2, b3, ev, lg int32
	var lh, li, cr, lj, lk, ll, lm, c3, g4, g5, ln, g6, br, c4, c5, lo int32
	var lp, lq, lr, ls, g7, lt, g8, B, lu, lv, lw, lx, g9, ly, c6, lz int32
	var cs, lA, lB, lC, lD, lE, c7, lF, ct, lG, lH, lI, L, cu, cv, cw int32
	var ha, ew, lJ, aP, N, bs, hb, hc, hd, lK, lL, lM, ex, he, hf, c8 int32
	var bt, bu, bv, bw, hg, hh, ey, ez, eA, hi, b4, c9, bx, b5, b6, lN int32
	var hj, eB, da, eC, lO, lP, eD, lQ, lR, db, hk, hl, cx, hm, eE, eF int32
	var by, bz, bA, lS, lT, D, eG, hn, eH, ho, lU, dc, lV, aQ, lW, hp int32
	var b7, E, hq, dd, lX, lY, lZ, hr, eI, de, l4, bB, eJ, hs, l5, ht int32
	var eK, l6, l7, l8, l9, ma, df, hu, b8, hv, hw, eL, mb, dg, mc, bC int32
	var eM, hx, md, hy, eN, me, mf, mg, mh, eO, mi, hz, eP, mj, mk, hA int32
	var hB, ml, mm, mn, mo, cy, mp, mq, hC, an, cz, b9, bD, bE, bF, bG int32
	var mr, ms, mt, eQ, hD, bH, mu, cA, eR, mv, mw, hE, mx, my, hF, cB int32
	var cC, eS, hG, mz, hH, hI, mA, mB, hJ, mC, mD, mE, mF, mG, hK, cD int32
	var mH, mI, hL, hM, F, hN, hO, mJ, mK, mL, eT, mM, dh, mN, bI, eU int32
	var hP, mO, hQ, eV, mP, mQ, mR, mS, eW, mT, hR, eX, aR, di, hS, hT int32
	var dj, hU, hV, O, S, P, T, U, V, mU, mV, mW, mX, mY, hW, mZ int32
	var m0, m1, m2, hX, m3, hY, m4, m5, hZ, h0, m6, m7, dk, h1, h2, h3 int32
	var G, h4, h5, m8, eY, m9, dl, na, bJ, eZ, h6, nb, h7, e0, nc, nd int32
	var ne, nf, h8, ng, aa, nh, h9, dm, ia, ib, ic, e1, id, e2, ie, ig int32
	var cE, e3, ni, dn, nj, bK, e4, ih, nk, ii, e5, nl, nm, nn, no, np int32
	var ab, nq, ij, nr, ns, nt, do, nu, ik, il, e6, e7, e8, nv, nw, im int32
	var dp, in, io, nx, e9, ip, iq, ir, is, it, ac, ny, iu, dq, c, dr int32
	var fa, aS, W, nz, nA, nB, iv, iw, ix, nC, nD, iy, nE, nF, nG, iz int32
	var nH, aT, nI, fb, nJ, nK, fc, iA, ca, iB, d, C, ds, nL, fd, fe int32
	var iC, iD, w, ao, cb, nM, cF, cG, dt, iE, ff, fg, du, fh, iF, fi int32
	var iG, iH, fj, fk, fl, fm, fn, fo, cc, cd, ce, cf, cg, nN, x, iI int32
	var nO, fp, cH, iJ, iK, iL, dv, cI, fq, nP, iM, fr, z, iN, nQ, nR int32
	var nS, nT, iO, iP, iQ, iR, iS, cJ, cK, fs, nU, dw, nV, bL, ft, iT int32
	var nW, iU, fu, nX, nY, nZ, n0, n1, X, iV, n2, n3, iW, n4, fv, n5 int32
	var n6, n7, iX, n8, bM, fw, n9, oa, ob, iY, iZ, oc, dx, i0, od, oe int32
	var fx, i1, fy, of, fz, i2, cL, aU, dy, i3, i4, og, oh, oi, dz, oj int32
	var ok, ol, om, dA, on, oo, op, oq, ch, aV, or, os, ot, aW, ou, i5 int32
	var i6, ap, i7, ov, ow, ox, i8, dB, oy, fA, dC, aX, oz, i9, dD, oA int32
	var fB, fC, fD, fE, ja, fF, fG, dE, oB, jb, jc, H, jd, je, cM, oC int32
	var fH, dF, dG, oD, bN, fI, jf, oE, jg, fJ, oF, oG, oH, oI, oJ, jh int32
	var dH, ji, fK, dI, oK, dJ, oL, bO, fL, jj, oM, jk, fM, oN, oO, oP int32
	var oQ, fN, oR, jl, fO, fP, fQ, jm, oS, oT, oU, oV, dK, dL, jn, fR int32
	var dM, oW, bP, fS, jo, oX, jp, fT, oY, oZ, o0, o1, o2, o3, o4, ci int32
	var cj, o5, fU, dN, dO, jq, ck, cl, dP, jr, js, jt, ju, fV, fW, fX int32
	var fY, fZ, o6, dQ, dR, dS, f0, dT, dU, jv, dV, dW, dX, dY, dZ, d0 int32
	var jw, jx, jy, jz, o7, jA, aq, d1, jB, jC, d2, jD, jE, f1, f2, bQ int32
	var bR, o8, jF, o9, jG, pa, aY, pb, pc, jH, pd, jI, pe, pf, pg, d3 int32
	var ph, jJ, jK, pi, jL, jM, pj, pk, pl, d4, pm, jN, jO, f3, f4, f5 int32
	var f6, f7, f8, jP, jQ, jR, f9, jS, ga, jT, jU, jV, jW, jX, jY, jZ int32
	var cN, j0, j1, j2, j3, j4, pn, cO, bS, gb, po, j5, pp, Q, Y, gc int32
	var j6, j7, pq, ad, ar, cm, cn, j8, j9, I, Z, gd, ka, kb, kc, kd int32
	var ke, kf, co int32
	var pr, ps, pt, pu, cP, cQ, e, f, g, h, i, j, k, as, aZ, at int64
	var d5, kg, au, a0, kh, av, a1, ae, aw, d6, a2, d7, ki, ax, a3, kj int64
	var ay, a4, af, a5, az, a6, aA, a7, ag, a8, aB, a9, aC, ba, ah, bb int64
	var pv, pw, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK int64
	var pL, pM, pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0 int64
	var p1, p2, p3, p4, p5, p6, p7, p8, p9, qa, kk, qb, qc, qd, qe, qf int64
	var kl, km, kn, qg, qh, qi, ko, kp, kq, qj, qk, ql, qm, qn, qo, qp int64
	var qq, qr, qs, qt, qu, qv, kr, ks, kt, qw, ku, kv, kw, kx, qx, qy int64
	var qz, qA, qB, qC, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, qN, ky int64
	var kz, kA, kB, qO, qP, qQ, qR, qS, qT, qU, qV, qW, qX, qY, qZ, q0 int64
	var q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb, rc, rd, re, rf, rg int64
	var rh, ri, rj, rk, rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw int64
	var rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM int64
	var rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2 int64
	var r3, r4, r5, r6, r7, r8, r9, sa, sb, sc, sd, se, sf, sg, sh, si int64
	var sj, sk, sl, sm, sn, kC, so, cR, cS, l, n, o, p, q, r, s int64
	var aD, bc, aE, d8, kD, aF, bd, kE, aG, be, ai, aH, d9, bf, ea, kF int64
	var aI, bg, kG, aJ, bh, aj, bi, aK, bj, aL, bk, ak, bl, aM, bm, aN int64
	var bn, al, bo, sp, sq, sr, ss, st, su, sv, sw, sx, sy, sz, sA, sB int64
	var sC, sD, sE, sF, sG, sH, sI, sJ, sK, sL, sM, sN, sO, sP, sQ, sR int64
	var sS int64
	_, _, _ = kQ, k5, oc
	bT = 0
	kH = m.G0
	b = kH - 688
	m.G0 = b
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+30)))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+12)))
	kJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	cT = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if gf == 2 {
		goto aX
	}
	gg = gf
aY:
	Fn2520(m, b+176, kJ, cT, gg&3)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+180))
	gh = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if gh == -1 {
		goto aZ
	}
	pr = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = pr
	ps = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ps
	pt = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = pt
	pu = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = pu
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = gh
	co = b
j:
	m.G0 = co + 688
	return
aX:
	gg = kK
	goto aY
aZ:
	gi = m.Env.PyDict_New(m)
	a = m.M
	if gi == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gi
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if am != 0 {
		goto a1
	}
	gl = 8
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gl
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = am
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	if kL != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
U:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+18)))
	if gv == 2 {
		goto a4
	}
	ef = gv
a5:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+37)))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+31)))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+17)))
	if gw == 2 {
		goto a6
	}
	eh = gw
a7:
	if eh&3 == 2 {
		goto V
	}
	gx = 1
	if eh&gx != 0 {
		goto V
	}
	if ef&1 != 0 {
		cq = gx
		goto W
	}
	cW = m.Env.Malloc(m, int32(8))
	a = m.M
	if cW != 0 {
		goto a8
	}
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
X:
	gt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gt {
		goto Y
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gu
	if gu != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	if ee == 2 {
		goto a9
	}
	Fn2522(m, b+24, ee, gs)
	a = m.M
	goto U
ba:
	kS = m.G1
	Fn167(m, kS+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	Fn194(m, 8, gj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	kR = m.G1
	Fn167(m, kR+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	gj = am * 72
	gk = m.Env.Malloc(m, gj)
	a = m.M
	if gk == 0 {
		goto bb
	}
	gl = gk
	goto a2
a3:
	R = m.Env.PyDict_Keys(m, u)
	a = m.M
	if R == 0 {
		goto ba
	}
	eb = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eb {
		ec = eb
		goto bc
	}
	gm = eb + 1
	*(*int32)(unsafe.Add(a, uint32(R))) = gm
	ec = gm
bc:
	gn = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if gn != 0 {
		goto bd
	}
	cV = ec
	cp = 0
Z:
	if 1073741823 < cV {
		goto aa
	}
	gq = cV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gq
	if gq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aa:
	if cp != 0 {
		goto be
	}
	ee = 2
	gs = cp
	goto X
bd:
	kM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(kM+gn<<2+-4)))
	gp = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < gp {
		cV = ec
		cp = cU
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = gp + 1
	kN = *(*int32)(unsafe.Add(a, uint32(R)))
	cV = kN
	cp = cU
	goto Z
be:
	Fn2521(m, b+176, cp)
	a = m.M
	kO = *(*int32)(unsafe.Add(a, uint32(b)+180))
	kP = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ed = *(*int32)(unsafe.Add(a, uint32(b)+176))
	kQ = base.B2i32(ed == -1)
	if ed == -1 {
		goto bf
	}
	Fn1261(m, b+176)
	a = m.M
bf:
	if ed == -1 {
		goto bg
	}
	gr = 2
bh:
	ee = gr
	gs = kP
	goto X
bg:
	gr = kO
	goto bh
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	goto U
a4:
	ef = kT
	goto a5
ab:
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
	co = ke
	goto j
b:
	Fn1268(m, I+12)
	a = m.M
	gd = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ka = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < ka {
		goto ac
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = kb
	if kb != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
ac:
	kc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < kc {
		co = I
		goto j
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = kd
	if kd != 0 {
		co = I
		goto j
	}
	ke = I
	kf = Z
	goto ab
A:
	nv = *(*int32)(unsafe.Add(a, uint32(l3)))
	if nv != 1 {
		goto bi
	}
	nw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	im = nw
bj:
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(gI)
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = im + e6
	dp = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = gH
	if dp == 0 {
		goto B
	}
	in = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < in {
		goto B
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = io
	if io != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
B:
	nx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if nx == 0 {
		goto bk
	}
	rp = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = rp
	rq = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = rq
	rr = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = rr
	rs = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = rs
	rt = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = rt
	ru = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ru
	rv = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = rv
	rw = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = rw
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ip = e9 + 8
	if e9 != 0 {
		goto bl
	}
	iq = 0
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = iq
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = b + 12
	*(*uint8)(unsafe.Add(a, uint32(b)+265)) = uint8(eg)
	*(*uint8)(unsafe.Add(a, uint32(b)+264)) = uint8(cX)
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = cY
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = am
	ir = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = b + 8
	if 1073741823 < ir {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ir + 1
bn:
	is = *(*int32)(unsafe.Add(a, uint32(u)+8))
	it = 0
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = it
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = is
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = is
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = it
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = u
	ac = l0
	ny = e9
	iu = u
	dq = l3
	c = b
	dr = u
	fa = am
	aS = b + 536
	W = b + 528
	nz = eg
	nA = cY + 64
	nB = b + 448 | 4
	iv = b + 652
	iw = e7
	ix = ip
	nC = int32(uint32(am) >> 1)
	nD = b + 372
	iy = e8
	nE = b + 192
	nF = cX & 255
bo:
	nG = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if nG != -1 {
		goto bp
	}
	iz = m.G1
	nH = m.G0
	aT = nH - 32
	m.G0 = aT
	*(*int32)(unsafe.Add(a, uint32(aT)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = iz + 50868
	nI = 1
	*(*uint16)(unsafe.Add(a, uint32(aT)+28)) = uint16(nI)
	*(*int32)(unsafe.Add(a, uint32(aT)+24)) = iz + 495604
	*(*int32)(unsafe.Add(a, uint32(aT)+20)) = aT + 12
	Fn2772(m, aT+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ij = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ij == -1 {
		I = b
		Z = u
		goto b
	}
	switch ij {
	case 0:
		goto bq
	case 1:
		goto br
	default:
		I = b
		Z = u
		goto b
	}
ad:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gF = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741824 <= gF {
		gG = ej
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = gF + 1
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gG = k3
bs:
	gH = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = gG
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+36)))
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(ek)
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if am == ek {
		e6 = ek
		e7 = bT
		e8 = bT
		goto A
	}
	gJ = cY + am*76
	gK = 1
	gL = cq & gK
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+29)))
	J = b + 408
	bU = b + 192
	gN = 4
	gO = b + 580
	gP = b + 148
	gQ = b + 392 | gN
	v = b + 184
	el = b + 456
	K = 0
	t = cY
	bV = bT
	bW = bT
	bX = bT
	aO = bT
ae:
	cZ = t + 76
	em = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if uint32(em) < 2 {
		goto bt
	}
	gR = t + 32
	gS = 0
	gT = *(*int32)(unsafe.Add(a, uint32(t)+4))
	gU = base.B2i32(gL == gS) & base.B2i32(gT != gS)
	if uint32(cq) < 2 {
		b4 = gR
		c9 = gU
		bx = bV
		b5 = bW
		b6 = bX
		goto o
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	en = gT
	eo = gR
	ep = gU
	eq = k4
bu:
	if en == 0 {
		b4 = eo
		c9 = ep
		bx = bV
		b5 = bW
		b6 = bX
		goto o
	}
	bq = eq
	er = bV
	es = bW
	et = bX
bv:
	bY = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	gY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gY {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = gY + 1
bw:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = c0
	c1 = m.Env.PyDict_GetItemRef(m, u, bY, b+520)
	a = m.M
	k5 = base.B2i32(c1 < c0)
	if c1 < c0 {
		goto bx
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+520))
	if c1 != 0 {
		goto by
	}
	gZ = 0
bz:
	c2 = gZ
af:
	g2 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < g2 {
		goto ag
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = g3
	if g3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
ag:
	if c1 < c0 {
		goto bA
	}
	if c2 == 0 {
		ey = er
		ez = es
		eA = et
		goto ah
	}
	le = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	lf = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	eu = le << 4
	y = c2
	b0 = lf
	b1 = er
	b2 = es
	b3 = et
bB:
	if eu == 0 {
		goto bC
	}
	ev = 0
	lg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(lg)+87)))
	if lh&16 != 0 {
		bt = ev
		bu = b1
		bv = b2
		bw = b3
		goto g
	}
	li = m.G6
	cr = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < cr {
		goto C
	}
	lj = m.G6
	*(*int32)(unsafe.Add(a, uint32(lj))) = cr + 1
	if cr == 1073741823 {
		goto C
	}
	lk = m.G6
	*(*int32)(unsafe.Add(a, uint32(lk))) = cr
	if cr != 0 {
		goto C
	}
	ll = m.G6
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
C:
	lm = *(*int32)(unsafe.Add(a, uint32(b0)))
	switch lm {
	default:
	case 1:
		goto bD
	case 2:
		goto bE
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b0+4)))
	g4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < g4 {
		br = c3
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = g4 + 1
	br = c3
D:
	c4 = m.Env.PyObject_GetItem(m, y, br)
	a = m.M
	if c4 != 0 {
		aP = b1
		N = b2
		bs = b3
		goto ai
	}
	c5 = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if c5 == 0 {
		goto bF
	}
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	lq = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[23])))
	if lq == 2 {
		goto bG
	}
	Fn187(m, b+687)
	a = m.M
bG:
	lr = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[24])))
	if lp != ls {
		goto bH
	}
	Fn193(m, c5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	goto ad
a8:
	*(*int32)(unsafe.Add(a, uint32(cW)+4)) = 73
	gC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(gC)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = cW
	gD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = gD
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(gC)
	*(*int32)(unsafe.Add(a, uint32(l0))) = gD
	gE = m.G1
	*(*int32)(unsafe.Add(a, uint32(cW))) = gE + 53106
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = gE + 493680
	goto k
W:
	if ge == 255 {
		goto bJ
	}
	cX = ge
bK:
	if cX&255 == 2 {
		goto bI
	}
	kV = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[25])))
	if gz != 0 {
		ei = gz
		goto bL
	}
	kW = Fn267(m)
	a = m.M
	ei = kW
bL:
	kX = m.G1
	kY = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	kZ = *(*int32)(unsafe.Add(a, uint32(ei)))
	gA = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[26])))
	if gA != 0 {
		bp = gA
		goto bM
	}
	k0 = Fn268(m)
	a = m.M
	bp = k0
bM:
	k1 = *(*int32)(unsafe.Add(a, uint32(kY)+12))
	k2 = m.T0[k1].(func(*base.Module, int32) int32)(m, kZ)
	a = m.M
	gB = 8
	cP = *(*int64)(unsafe.Add(a, uint32(bp+gB)))
	cQ = cP ^ base.I64_extend_i32_u(k2)
	e = 56
	f = 65280
	g = 40
	h = 16711680
	i = 24
	j = 4278190080
	k = 8
	as = -6364136223846793006
	aZ = (cQ<<(uint(e)%64) | cQ&f<<(uint(g)%64) | (cQ&h<<(uint(i)%64) | cQ&j<<(uint(k)%64)) | (int64(uint64(cP)>>(uint(k)%64))&j | int64(uint64(cP)>>(uint(i)%64))&h | (int64(uint64(cP)>>(uint(g)%64))&f | int64(uint64(cP)>>(uint(e)%64))))) * as
	at = 3278503208170049880
	d5 = aZ<<(uint(e)%64) | aZ&f<<(uint(g)%64) | (aZ&h<<(uint(i)%64) | aZ&j<<(uint(k)%64)) | (int64(uint64(aZ)>>(uint(k)%64))&j | int64(uint64(aZ)>>(uint(i)%64))&h | (int64(uint64(aZ)>>(uint(g)%64))&f | int64(uint64(aZ)>>(uint(e)%64)))) ^ cQ*at
	kg = *(*int64)(unsafe.Add(a, uint32(bp)+56))
	au = d5 ^ kg
	a0 = (au<<(uint(e)%64) | au&f<<(uint(g)%64) | (au&h<<(uint(i)%64) | au&j<<(uint(k)%64)) | (int64(uint64(au)>>(uint(k)%64))&j | int64(uint64(au)>>(uint(i)%64))&h | (int64(uint64(au)>>(uint(g)%64))&f | int64(uint64(au)>>(uint(e)%64))))) * as
	kh = *(*int64)(unsafe.Add(a, uint32(bp)+32))
	av = au*at ^ (a0<<(uint(e)%64) | a0&f<<(uint(g)%64) | (a0&h<<(uint(i)%64) | a0&j<<(uint(k)%64)) | (int64(uint64(a0)>>(uint(k)%64))&j | int64(uint64(a0)>>(uint(i)%64))&h | (int64(uint64(a0)>>(uint(g)%64))&f | int64(uint64(a0)>>(uint(e)%64))))) ^ kh
	a1 = (av<<(uint(e)%64) | av&f<<(uint(g)%64) | (av&h<<(uint(i)%64) | av&j<<(uint(k)%64)) | (int64(uint64(av)>>(uint(k)%64))&j | int64(uint64(av)>>(uint(i)%64))&h | (int64(uint64(av)>>(uint(g)%64))&f | int64(uint64(av)>>(uint(e)%64))))) * as
	ae = a1<<(uint(e)%64) | a1&f<<(uint(g)%64) | (a1&h<<(uint(i)%64) | a1&j<<(uint(k)%64)) | (int64(uint64(a1)>>(uint(k)%64))&j | int64(uint64(a1)>>(uint(i)%64))&h | (int64(uint64(a1)>>(uint(g)%64))&f | int64(uint64(a1)>>(uint(e)%64)))) ^ av*at
	aw = *(*int64)(unsafe.Add(a, uint32(bp)))
	d6 = aw ^ -1
	a2 = (ae<<(uint(e)%64) | ae&f<<(uint(g)%64) | (ae&h<<(uint(i)%64) | ae&j<<(uint(k)%64)) | (int64(uint64(ae)>>(uint(k)%64))&j | int64(uint64(ae)>>(uint(i)%64))&h | (int64(uint64(ae)>>(uint(g)%64))&f | int64(uint64(ae)>>(uint(e)%64))))) * d6
	d7 = aw<<(uint(e)%64) | aw&f<<(uint(g)%64) | (aw&h<<(uint(i)%64) | aw&j<<(uint(k)%64)) | (int64(uint64(aw)>>(uint(k)%64))&j | int64(uint64(aw)>>(uint(i)%64))&h | (int64(uint64(aw)>>(uint(g)%64))&f | int64(uint64(aw)>>(uint(e)%64))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_rotl(a2<<(uint(e)%64)|a2&f<<(uint(g)%64)|(a2&h<<(uint(i)%64)|a2&j<<(uint(k)%64))|(int64(uint64(a2)>>(uint(k)%64))&j|int64(uint64(a2)>>(uint(i)%64))&h|(int64(uint64(a2)>>(uint(g)%64))&f|int64(uint64(a2)>>(uint(e)%64))))^ae*d7, ae)
	ki = *(*int64)(unsafe.Add(a, uint32(bp)+48))
	ax = d5 ^ ki
	a3 = (ax<<(uint(e)%64) | ax&f<<(uint(g)%64) | (ax&h<<(uint(i)%64) | ax&j<<(uint(k)%64)) | (int64(uint64(ax)>>(uint(k)%64))&j | int64(uint64(ax)>>(uint(i)%64))&h | (int64(uint64(ax)>>(uint(g)%64))&f | int64(uint64(ax)>>(uint(e)%64))))) * as
	kj = *(*int64)(unsafe.Add(a, uint32(bp)+40))
	ay = ax*at ^ (a3<<(uint(e)%64) | a3&f<<(uint(g)%64) | (a3&h<<(uint(i)%64) | a3&j<<(uint(k)%64)) | (int64(uint64(a3)>>(uint(k)%64))&j | int64(uint64(a3)>>(uint(i)%64))&h | (int64(uint64(a3)>>(uint(g)%64))&f | int64(uint64(a3)>>(uint(e)%64))))) ^ kj
	a4 = (ay<<(uint(e)%64) | ay&f<<(uint(g)%64) | (ay&h<<(uint(i)%64) | ay&j<<(uint(k)%64)) | (int64(uint64(ay)>>(uint(k)%64))&j | int64(uint64(ay)>>(uint(i)%64))&h | (int64(uint64(ay)>>(uint(g)%64))&f | int64(uint64(ay)>>(uint(e)%64))))) * as
	af = a4<<(uint(e)%64) | a4&f<<(uint(g)%64) | (a4&h<<(uint(i)%64) | a4&j<<(uint(k)%64)) | (int64(uint64(a4)>>(uint(k)%64))&j | int64(uint64(a4)>>(uint(i)%64))&h | (int64(uint64(a4)>>(uint(g)%64))&f | int64(uint64(a4)>>(uint(e)%64)))) ^ ay*at
	a5 = (af<<(uint(e)%64) | af&f<<(uint(g)%64) | (af&h<<(uint(i)%64) | af&j<<(uint(k)%64)) | (int64(uint64(af)>>(uint(k)%64))&j | int64(uint64(af)>>(uint(i)%64))&h | (int64(uint64(af)>>(uint(g)%64))&f | int64(uint64(af)>>(uint(e)%64))))) * d6
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = base.I64_rotl(a5<<(uint(e)%64)|a5&f<<(uint(g)%64)|(a5&h<<(uint(i)%64)|a5&j<<(uint(k)%64))|(int64(uint64(a5)>>(uint(k)%64))&j|int64(uint64(a5)>>(uint(i)%64))&h|(int64(uint64(a5)>>(uint(g)%64))&f|int64(uint64(a5)>>(uint(e)%64))))^af*d7, af)
	az = d5 ^ kj
	a6 = (az<<(uint(e)%64) | az&f<<(uint(g)%64) | (az&h<<(uint(i)%64) | az&j<<(uint(k)%64)) | (int64(uint64(az)>>(uint(k)%64))&j | int64(uint64(az)>>(uint(i)%64))&h | (int64(uint64(az)>>(uint(g)%64))&f | int64(uint64(az)>>(uint(e)%64))))) * as
	aA = kg ^ (az*at ^ (a6<<(uint(e)%64) | a6&f<<(uint(g)%64) | (a6&h<<(uint(i)%64) | a6&j<<(uint(k)%64)) | (int64(uint64(a6)>>(uint(k)%64))&j | int64(uint64(a6)>>(uint(i)%64))&h | (int64(uint64(a6)>>(uint(g)%64))&f | int64(uint64(a6)>>(uint(e)%64))))))
	a7 = (aA<<(uint(e)%64) | aA&f<<(uint(g)%64) | (aA&h<<(uint(i)%64) | aA&j<<(uint(k)%64)) | (int64(uint64(aA)>>(uint(k)%64))&j | int64(uint64(aA)>>(uint(i)%64))&h | (int64(uint64(aA)>>(uint(g)%64))&f | int64(uint64(aA)>>(uint(e)%64))))) * as
	ag = a7<<(uint(e)%64) | a7&f<<(uint(g)%64) | (a7&h<<(uint(i)%64) | a7&j<<(uint(k)%64)) | (int64(uint64(a7)>>(uint(k)%64))&j | int64(uint64(a7)>>(uint(i)%64))&h | (int64(uint64(a7)>>(uint(g)%64))&f | int64(uint64(a7)>>(uint(e)%64)))) ^ aA*at
	a8 = (ag<<(uint(e)%64) | ag&f<<(uint(g)%64) | (ag&h<<(uint(i)%64) | ag&j<<(uint(k)%64)) | (int64(uint64(ag)>>(uint(k)%64))&j | int64(uint64(ag)>>(uint(i)%64))&h | (int64(uint64(ag)>>(uint(g)%64))&f | int64(uint64(ag)>>(uint(e)%64))))) * d6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_rotl(a8<<(uint(e)%64)|a8&f<<(uint(g)%64)|(a8&h<<(uint(i)%64)|a8&j<<(uint(k)%64))|(int64(uint64(a8)>>(uint(k)%64))&j|int64(uint64(a8)>>(uint(i)%64))&h|(int64(uint64(a8)>>(uint(g)%64))&f|int64(uint64(a8)>>(uint(e)%64))))^ag*d7, ag)
	aB = d5 ^ kh
	a9 = (aB<<(uint(e)%64) | aB&f<<(uint(g)%64) | (aB&h<<(uint(i)%64) | aB&j<<(uint(k)%64)) | (int64(uint64(aB)>>(uint(k)%64))&j | int64(uint64(aB)>>(uint(i)%64))&h | (int64(uint64(aB)>>(uint(g)%64))&f | int64(uint64(aB)>>(uint(e)%64))))) * as
	aC = ki ^ (aB*at ^ (a9<<(uint(e)%64) | a9&f<<(uint(g)%64) | (a9&h<<(uint(i)%64) | a9&j<<(uint(k)%64)) | (int64(uint64(a9)>>(uint(k)%64))&j | int64(uint64(a9)>>(uint(i)%64))&h | (int64(uint64(a9)>>(uint(g)%64))&f | int64(uint64(a9)>>(uint(e)%64))))))
	ba = (aC<<(uint(e)%64) | aC&f<<(uint(g)%64) | (aC&h<<(uint(i)%64) | aC&j<<(uint(k)%64)) | (int64(uint64(aC)>>(uint(k)%64))&j | int64(uint64(aC)>>(uint(i)%64))&h | (int64(uint64(aC)>>(uint(g)%64))&f | int64(uint64(aC)>>(uint(e)%64))))) * as
	ah = ba<<(uint(e)%64) | ba&f<<(uint(g)%64) | (ba&h<<(uint(i)%64) | ba&j<<(uint(k)%64)) | (int64(uint64(ba)>>(uint(k)%64))&j | int64(uint64(ba)>>(uint(i)%64))&h | (int64(uint64(ba)>>(uint(g)%64))&f | int64(uint64(ba)>>(uint(e)%64)))) ^ aC*at
	bb = (ah<<(uint(e)%64) | ah&f<<(uint(g)%64) | (ah&h<<(uint(i)%64) | ah&j<<(uint(k)%64)) | (int64(uint64(ah)>>(uint(k)%64))&j | int64(uint64(ah)>>(uint(i)%64))&h | (int64(uint64(ah)>>(uint(g)%64))&f | int64(uint64(ah)>>(uint(e)%64))))) * d6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = base.I64_rotl(bb<<(uint(e)%64)|bb&f<<(uint(g)%64)|(bb&h<<(uint(i)%64)|bb&j<<(uint(k)%64))|(int64(uint64(bb)>>(uint(k)%64))&j|int64(uint64(bb)>>(uint(i)%64))&h|(int64(uint64(bb)>>(uint(g)%64))&f|int64(uint64(bb)>>(uint(e)%64))))^ah*d7, ah)
	Fn293(m, b+176, gB, am)
	a = m.M
	pv = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = pv
	pw = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = pw
	px = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = px
	py = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = py
	pz = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = pz
	pA = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = pA
	goto ad
V:
	if ef&1 != 0 {
		goto bN
	}
	gy = 2
bO:
	cq = gy
	goto W
a6:
	eh = kU
	goto a7
bN:
	gy = 3
	goto bO
bJ:
	cX = kI
	goto bK
l:
	if cZ != gJ {
		t = cZ
		bV = bx
		bW = b5
		bX = b6
		goto ae
	}
	e6 = K
	e7 = t
	e8 = bx
	goto A
aj:
	Fn1966(m, b+160, ie)
	a = m.M
	ig = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ig {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ig + 1
bP:
	cE = m.G1
	rd = *(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = rd
	re = *(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = re
	rf = *(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = rf
	rg = *(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = rg
	rh = *(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(v))) = rh
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ni = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e3 != ni {
		goto ak
	}
	dn = b + 12
	nj = m.G0
	bK = nj - 16
	m.G0 = bK
	e4 = 4
	ih = *(*int32)(unsafe.Add(a, uint32(dn)))
	nk = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	ii = ih << 1
	if uint32(e4) < uint32(ii) {
		goto bQ
	}
	e5 = e4
bR:
	Fn259(m, bK+e4, ih, nk, e5, 8, 72)
	a = m.M
	nl = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if nl != 1 {
		goto bS
	}
	nm = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	nn = *(*int32)(unsafe.Add(a, uint32(bK)+12))
	Fn257(m, nm, nn)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
al:
	ie = b4
	goto aj
E:
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = e2
	Fn1887(m, b+448)
	a = m.M
	goto l
bT:
	e2 = G + 72
	goto E
p:
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(gI)
	dm = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	*(*int32)(unsafe.Add(a, uint32(l3)+28)) = gH
	if dm == 0 {
		goto F
	}
	ia = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ia {
		goto F
	}
	ib = ia + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = ib
	if ib != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
F:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ic == 0 {
		goto k
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if e1 == 0 {
		goto k
	}
	id = e1 << 3
	if id+e1 == -17 {
		goto k
	}
	m.Env.Free(m, ic-id+-8)
	a = m.M
	goto k
G:
	mV = *(*int32)(unsafe.Add(a, uint32(t)+68))
	mW = *(*int32)(unsafe.Add(a, uint32(t)+60))
	mX = *(*int32)(unsafe.Add(a, uint32(t)+64))
	Fn1965(m, b+520, mV+8, mW, mX, l3)
	a = m.M
	mY = *(*int32)(unsafe.Add(a, uint32(b)+520))
	switch mY + 1 {
	case 0:
		goto bU
	case 1:
		goto bV
	default:
	case 3:
		goto bW
	}
	q8 = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q8
	q9 = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q9
	ra = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ra
	rb = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = rb
	rc = *(*int64)(unsafe.Add(a, uint32(b)+520))
	*(*int64)(unsafe.Add(a, uint32(l0))) = rc
	goto p
a:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+392))
	if mU < 1 {
		goto bX
	}
	Fn1261(m, b+392)
	a = m.M
bX:
	if cZ != gJ {
		K = O
		t = cZ
		bV = P
		bW = T
		bX = U
		aO = V
		goto ae
	}
	e6 = O
	e7 = S
	e8 = P
	goto A
H:
	kr = *(*int64)(unsafe.Add(a, uint32(cz)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kr
	ks = *(*int64)(unsafe.Add(a, uint32(cz)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ks
	kt = *(*int64)(unsafe.Add(a, uint32(cz)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kt
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = kr
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = ks
	*(*int64)(unsafe.Add(a, uint32(J))) = kt
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = b9
	mr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if mr == 0 {
		goto bY
	}
	ms = *(*int32)(unsafe.Add(a, uint32(bD+16)))
	mt = *(*int32)(unsafe.Add(a, uint32(bD+20)))
	Fn1960(m, b+40, ms, mt)
	a = m.M
bY:
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eQ != -1 {
		goto bZ
	}
	hD = 0
	cB = hD
	cC = hD
q:
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(cB)
	eS = *(*int32)(unsafe.Add(a, uint32(t)+56))
	hG = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < hG {
		hH = eS
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = hG + 1
	mz = *(*int32)(unsafe.Add(a, uint32(t)+56))
	hH = mz
b0:
	hI = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = hH
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = hI
	mA = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = mA + 297
	mB = *(*int32)(unsafe.Add(a, uint32(t)+68))
	Fn1876(m, b+448, mB+8, b+368, l3)
	a = m.M
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+448))
	if hJ == -1 {
		goto b1
	}
	mC = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(mC)
	switch hJ {
	case 0:
		goto b2
	default:
	case 2:
		goto b3
	}
	qB = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qB
	qC = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qC
	qD = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qF
b4:
	Fn1964(m, b+272)
	a = m.M
	Fn2523(m, b9, an)
	a = m.M
	goto p
am:
	lS = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[19])))
	if lT <= 0 {
		goto b5
	}
	D = *(*int32)(unsafe.Add(a, uint32(t)+56))
	eG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eG {
		eH = eG
		goto b6
	}
	hn = eG + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = hn
	eH = hn
b6:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ho == -1 {
		cy = t
		goto r
	}
	if ho != 1 {
		cy = t
		goto r
	}
	lU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dc = *(*int32)(unsafe.Add(a, uint32(t)+64))
	if lU != dc {
		cy = t
		goto r
	}
	lV = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+60))
	lW = m.Env.Memcmp(m, lV, aQ, dc)
	a = m.M
	if lW != 0 {
		cy = aQ
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hm
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cx
	hp = eE * 72
	b7 = cx + hp
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = b7
	if eE == 0 {
		eP = cx
		goto I
	}
	E = cx
	hq = hp
b7:
	dd = *(*int32)(unsafe.Add(a, uint32(E+56)))
	if dd == -2 {
		goto b8
	}
	qo = *(*int64)(unsafe.Add(a, uint32(E+60)))
	*(*int64)(unsafe.Add(a, uint32(gP))) = qo
	lX = *(*int32)(unsafe.Add(a, uint32(E+68)))
	*(*int32)(unsafe.Add(a, uint32(gP)+8)) = lX
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dd
	qp = *(*int64)(unsafe.Add(a, uint32(E)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = qp
	qq = *(*int64)(unsafe.Add(a, uint32(E)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = qq
	qr = *(*int64)(unsafe.Add(a, uint32(E)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = qr
	qs = *(*int64)(unsafe.Add(a, uint32(E)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = qs
	qt = *(*int64)(unsafe.Add(a, uint32(E)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = qt
	qu = *(*int64)(unsafe.Add(a, uint32(E)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = qu
	qv = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = qv
	lY = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[19])))
	if lZ <= 0 {
		goto b9
	}
	hr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hr {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = hr + 1
ca:
	if dd == -1 {
		goto cb
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if eI != dd {
		goto an
	}
	de = b + 144
	l4 = m.G0
	bB = l4 - 16
	m.G0 = bB
	eJ = 4
	hs = *(*int32)(unsafe.Add(a, uint32(de)))
	l5 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	ht = hs << 1
	if uint32(eJ) < uint32(ht) {
		goto cc
	}
	eK = eJ
cd:
	Fn259(m, bB+eJ, hs, l5, eK, 8, 16)
	a = m.M
	l6 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if l6 != 1 {
		goto ce
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	l8 = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	Fn257(m, l7, l8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	qj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = qj
	qk = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = qk
	ql = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ql
	qm = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = qm
	qn = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0))) = qn
	goto p
ap:
	ko = *(*int64)(unsafe.Add(a, uint32(db)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ko
	kp = *(*int64)(unsafe.Add(a, uint32(db)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = kp
	kq = *(*int64)(unsafe.Add(a, uint32(db)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kq
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = ko
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = kp
	*(*int64)(unsafe.Add(a, uint32(J))) = kq
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = hl
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = hk
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = 1
	goto ao
bA:
	qg = *(*int64)(unsafe.Add(a, uint32(el)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = qg
	qh = *(*int64)(unsafe.Add(a, uint32(el)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = qh
	qi = *(*int64)(unsafe.Add(a, uint32(el)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = qi
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+452))
	lR = *(*int32)(unsafe.Add(a, uint32(b)+448))
	db = b + 320
	hk = lR
	hl = lQ
	goto ap
o:
	if c9 != 0 {
		goto G
	}
	Fn613(m, b+176, b4, u)
	a = m.M
	lN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if lN != 0 {
		goto cf
	}
	hj = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if hj == 0 {
		goto G
	}
	Fn1875(m, b+176, hj)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	da = *(*int32)(unsafe.Add(a, uint32(b)+180))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if eC != -1 {
		goto cg
	}
	if da == 2 {
		goto G
	}
	an = eB
	cz = b + 392
	b9 = da
	bD = b4
	bE = bx
	bF = b5
	bG = b6
	goto H
bt:
	gV = t + 32
	gW = 0
	gX = base.B2i32(gL == gW) & base.B2i32(em != gW)
	if uint32(cq) < 2 {
		b4 = gV
		c9 = gX
		bx = bV
		b5 = bW
		b6 = bX
		goto o
	}
	en = em
	eo = gV
	ep = gX
	eq = t + 4
	goto bu
ch:
	b4 = eo
	c9 = ep
	bx = ey
	b5 = ez
	b6 = eA
	goto o
bx:
	bZ = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if bZ == 0 {
		goto ci
	}
	k7 = m.G1
	k8 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[23])))
	if k9 == 2 {
		goto cj
	}
	Fn187(m, b+687)
	a = m.M
cj:
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[24])))
	if k8 == lb {
		goto ck
	}
	g0 = 0
	lc = m.G0
	g1 = 48
	A = lc - g1
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+32)) = bZ
	*(*int64)(unsafe.Add(a, uint32(A)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(A)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(g0)
	*(*uint8)(unsafe.Add(a, uint32(A)+36)) = uint8(g0)
	ld = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+47)) = uint8(ld)
	Fn3039(m, A+36, A+47)
	a = m.M
	pB = *(*int64)(unsafe.Add(a, uint32(A)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = pB
	pC = *(*int64)(unsafe.Add(a, uint32(A)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = pC
	pD = *(*int64)(unsafe.Add(a, uint32(A)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = pD
	pE = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = pE
	m.G0 = A + g1
	pF = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = pF
	pG = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = pG
	pH = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = pH
	pI = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = pI
	c2 = bZ
	goto af
by:
	gZ = k6
	goto bz
ck:
	Fn193(m, bZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	Fn189(m, b+448)
	a = m.M
	c2 = bZ
	goto af
ah:
	hi = bq + 24
	if hi != eq+en*24 {
		bq = hi
		er = ey
		es = ez
		et = eA
		goto bv
	}
	goto ch
cl:
	ey = bu
	ez = bv
	eA = bw
	goto ah
g:
	hg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hg {
		goto aq
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hh
	if hh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
aq:
	if bt != 0 {
		eu = eu + -16
		y = bt
		b0 = b0 + 16
		b1 = bu
		b2 = bv
		b3 = bw
		goto bB
	}
	goto cl
ai:
	hb = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hb {
		goto ar
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = hc
	if hc != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ar:
	if c4 == 0 {
		goto cm
	}
	bt = c4
	bu = aP
	bv = N
	bw = bs
	goto g
cn:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
co:
	lJ = m.G1
	Fn167(m, lJ+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	g9 = b + 320
	ly = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(ly)+84))
	if c6&268435456 == 0 {
		goto cp
	}
	an = y
	cz = g9
	b9 = 0
	bD = bq
	bE = b1
	bF = b2
	bG = b3
	goto H
bE:
	pK = int64(*(*uint32)(unsafe.Add(a, uint32(b0+4))))
	g6 = m.Env.PyLong_FromLongLong(m, 0-pK)
	a = m.M
	if g6 == 0 {
		goto co
	}
	br = g6
	goto D
bD:
	pJ = int64(*(*uint32)(unsafe.Add(a, uint32(b0+4))))
	g5 = m.Env.PyLong_FromUnsignedLongLong(m, pJ)
	a = m.M
	if g5 != 0 {
		br = g5
		goto D
	}
	ln = m.G1
	Fn167(m, ln+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+536))
	lw = *(*int32)(unsafe.Add(a, uint32(b)+540))
	lx = *(*int32)(unsafe.Add(a, uint32(b)+544))
	aP = lw
	N = lx
	bs = lv
	goto ai
bF:
	Fn189(m, b+520)
	a = m.M
	goto as
bH:
	g7 = 0
	lt = m.G0
	g8 = 48
	B = lt - g8
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = c5
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(g7)
	*(*uint8)(unsafe.Add(a, uint32(B)+36)) = uint8(g7)
	lu = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+47)) = uint8(lu)
	Fn3039(m, B+36, B+47)
	a = m.M
	pL = *(*int64)(unsafe.Add(a, uint32(B)+32))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = pL
	pM = *(*int64)(unsafe.Add(a, uint32(B)+24))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = pM
	pN = *(*int64)(unsafe.Add(a, uint32(B)+16))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = pN
	pO = *(*int64)(unsafe.Add(a, uint32(B)+8))
	*(*int64)(unsafe.Add(a, uint32(v))) = pO
	m.G0 = B + g8
	pP = *(*int64)(unsafe.Add(a, uint32(v)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = pP
	pQ = *(*int64)(unsafe.Add(a, uint32(v)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = pQ
	pR = *(*int64)(unsafe.Add(a, uint32(v)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = pR
	pS = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = pS
	goto as
cp:
	lz = m.G6
	cs = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < cs {
		c7 = c6
		goto J
	}
	lA = m.G6
	*(*int32)(unsafe.Add(a, uint32(lA))) = cs + 1
	if cs == 1073741823 {
		c7 = c6
		goto J
	}
	lB = m.G6
	*(*int32)(unsafe.Add(a, uint32(lB))) = cs
	if cs != 0 {
		c7 = c6
		goto J
	}
	lC = m.G6
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
	lD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)+84))
	c7 = lE
J:
	if c7&536870912 != 0 {
		an = y
		cz = g9
		b9 = 1
		bD = bq
		bE = b1
		bF = b2
		bG = b3
		goto H
	}
	lF = m.G14
	ct = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < ct {
		goto K
	}
	lG = m.G14
	*(*int32)(unsafe.Add(a, uint32(lG))) = ct + 1
	if ct == 1073741823 {
		goto K
	}
	lH = m.G14
	*(*int32)(unsafe.Add(a, uint32(lH))) = ct
	if ct != 0 {
		goto K
	}
	lI = m.G14
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
K:
	L = m.Env.Malloc(m, int32(72))
	a = m.M
	if L == 0 {
		goto cn
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if cu < 1073741824 {
		goto cq
	}
	cv = m.G1
	pT = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = pT
	pU = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = pU
	pV = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = pV
	pW = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = pW
	pX = *(*int64)(unsafe.Add(a, uint32(cv)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(v))) = pX
L:
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = y
	ha = -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ha
	p3 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = p3
	p4 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(L)+16)) = p4
	p5 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(L)+24)) = p5
	p6 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(L)+32)) = p6
	p7 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(L)+40)) = p7
	p8 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(L)+48)) = p8
	*(*int32)(unsafe.Add(a, uint32(L)+56)) = ha
	p9 = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = p9
	qa = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = qa
	kk = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kk
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = kk
	qb = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = qb
	qc = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(J))) = qc
	ew = 1
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = 4294967296
	cx = L
	hm = ew
	eE = ew
	eF = b1
	by = b2
	bz = b3
	bA = aO
	goto am
cq:
	*(*int32)(unsafe.Add(a, uint32(y))) = cu + 1
	cw = m.G1
	pY = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(v))) = pY
	pZ = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = pZ
	p0 = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = p0
	p1 = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = p1
	p2 = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = p2
	if cu == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = cu
	if cu != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto L
cm:
	if bs == 0 {
		bt = c4
		bu = aP
		bv = N
		bw = bs
		goto g
	}
	if aP == 0 {
		goto cr
	}
	hd = *(*int32)(unsafe.Add(a, uint32(N)))
	if hd == 0 {
		goto cs
	}
	m.T0[hd].(func(*base.Module, int32))(m, aP)
	a = m.M
cs:
	lK = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if lK == 0 {
		bt = ev
		bu = aP
		bv = N
		bw = bs
		goto g
	}
	m.Env.Free(m, aP)
	a = m.M
	bt = ev
	bu = aP
	bv = N
	bw = bs
	goto g
cr:
	lL = m.G1
	lM = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[19])))
	if 0 < lM {
		goto ct
	}
	Fn224(m, N)
	a = m.M
	c8 = 0
M:
	bt = 0
	bu = c8
	bv = N
	bw = bs
	goto g
ct:
	ex = 0
	he = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < he {
		c8 = ex
		goto M
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hf
	if hf != 0 {
		c8 = ex
		goto M
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	c8 = ex
	goto M
cg:
	kl = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = kl
	km = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = km
	kn = *(*int64)(unsafe.Add(a, uint32(bU)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = kn
	eD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = kn
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = km
	*(*int64)(unsafe.Add(a, uint32(J))) = kl
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = eD
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = eB
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = eC
	if eC == 0 {
		cx = eB
		hm = da
		eE = eD
		eF = bx
		by = b5
		bz = b6
		bA = eD
		goto am
	}
	goto ao
cf:
	qd = *(*int64)(unsafe.Add(a, uint32(bU)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = qd
	qe = *(*int64)(unsafe.Add(a, uint32(bU)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = qe
	qf = *(*int64)(unsafe.Add(a, uint32(bU)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = qf
	lO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	lP = *(*int32)(unsafe.Add(a, uint32(b)+184))
	db = b + 392
	hk = lP
	hl = lO
	goto ap
r:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[19])))
	if 0 < mq {
		goto cu
	}
	Fn224(m, D)
	a = m.M
	Fn1268(m, gQ)
	a = m.M
	O = K
	S = cy
	P = eF
	T = by
	U = bz
	V = bA
	goto a
cv:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	mn = m.G1
	mo = m.G1
	Fn217(m, mo+206209, 145, mn+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	ml = m.G1
	mm = m.G1
	Fn217(m, mm+206209, 145, ml+518612)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eP
	mj = m.G1
	Fn1887(m, b+176)
	a = m.M
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[19])))
	if 0 < mk {
		goto cw
	}
	Fn224(m, D)
	a = m.M
	O = K
	S = aQ
	P = b7
	T = by
	U = bz
	V = bA
	goto a
b8:
	eP = E + 72
	goto I
cx:
	eP = b7
	goto I
at:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = hw
	eL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mb = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eL != mb {
		goto au
	}
	dg = b + 12
	mc = m.G0
	bC = mc - 16
	m.G0 = bC
	eM = 4
	hx = *(*int32)(unsafe.Add(a, uint32(dg)))
	md = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	hy = hx << 1
	if uint32(eM) < uint32(hy) {
		goto cy
	}
	eN = eM
cz:
	Fn259(m, bC+eM, hx, md, eN, 8, 72)
	a = m.M
	me = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if me != 1 {
		goto cA
	}
	mf = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	mg = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	Fn257(m, mf, mg)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	b8 = m.Env.Malloc(m, int32(48))
	a = m.M
	if b8 == 0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b8)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(b8)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = D
	hv = 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hv
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 3
	hw = hv
	goto at
an:
	ma = *(*int32)(unsafe.Add(a, uint32(b)+148))
	df = ma + eI<<4
	*(*int32)(unsafe.Add(a, uint32(df)+12)) = dc
	*(*int32)(unsafe.Add(a, uint32(df)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(df)+4)) = D
	hu = 1
	*(*int32)(unsafe.Add(a, uint32(df))) = hu
	hw = eI + hu
	goto at
cc:
	eK = ht
	goto cd
ce:
	l9 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	*(*int32)(unsafe.Add(a, uint32(de))) = eK
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = l9
	m.G0 = bB + 16
	goto an
au:
	eO = 72
	mi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, mi+eL*eO, b+88, eO)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eL + 1
	hz = hq + -72
	if hz != 0 {
		E = E + eO
		hq = hz
		goto b7
	}
	goto cx
cy:
	eN = hy
	goto cz
cA:
	mh = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	*(*int32)(unsafe.Add(a, uint32(dg))) = eN
	*(*int32)(unsafe.Add(a, uint32(dg)+4)) = mh
	m.G0 = bC + 16
	goto au
cw:
	hA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hA {
		O = K
		S = aQ
		P = b7
		T = by
		U = bz
		V = bA
		goto a
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hB
	if hB != 0 {
		O = K
		S = aQ
		P = b7
		T = by
		U = bz
		V = bA
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	O = K
	S = aQ
	P = b7
	T = by
	U = bz
	V = bA
	goto a
cu:
	if 1073741823 < eH {
		goto av
	}
	hC = eH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hC
	if hC != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
av:
	Fn1268(m, gQ)
	a = m.M
	O = K
	S = cy
	P = eF
	T = by
	U = bz
	V = bA
	goto a
bZ:
	bH = *(*int32)(unsafe.Add(a, uint32(bD+20)))
	if bH == 0 {
		goto cB
	}
	mu = *(*int32)(unsafe.Add(a, uint32(bD+16)))
	cA = m.Env.Malloc(m, bH)
	a = m.M
	if cA != 0 {
		goto cC
	}
	Fn194(m, 1, bH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	cB = eg
	cC = 1
	goto q
cC:
	if bH == 0 {
		goto cD
	}
	base.MemoryCopy(m, cA, mu, bH)
cD:
	if eQ != 0 {
		goto cE
	}
	mw = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if bH == mw {
		goto cF
	}
cE:
	m.Env.Free(m, cA)
	a = m.M
	hE = 0
	cB = hE
	cC = hE
	goto q
cB:
	eR = 0
	mv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if eQ|mv == eR {
		goto aw
	}
	cB = eR
	cC = eR
	goto q
cF:
	mx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	my = m.Env.Memcmp(m, cA, mx, bH)
	a = m.M
	m.Env.Free(m, cA)
	a = m.M
	hF = 0
	if my != 0 {
		cB = hF
		cC = hF
		goto q
	}
	goto aw
s:
	di = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = hI
	if di == 0 {
		goto N
	}
	hS = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < hS {
		goto N
	}
	hT = hS + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = hT
	if hT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
N:
	dj = *(*int32)(unsafe.Add(a, uint32(an)))
	if b9 != 0 {
		goto cG
	}
	if 1073741823 < dj {
		O = aR
		S = t
		P = bE
		T = bF
		U = bG
		V = aO
		goto a
	}
	hU = dj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hU
	if hU == 0 {
		goto ax
	}
	O = aR
	S = t
	P = bE
	T = bF
	U = bG
	V = aO
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = mH
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = cD
	hL = hK * 72
	hM = cD + hL
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = hM
	if hK == 0 {
		eX = cD
		goto O
	}
	F = cD
	hN = hL
cH:
	hO = *(*int32)(unsafe.Add(a, uint32(F+56)))
	if hO == -2 {
		goto cI
	}
	qG = *(*int64)(unsafe.Add(a, uint32(F+60)))
	*(*int64)(unsafe.Add(a, uint32(gO))) = qG
	mJ = *(*int32)(unsafe.Add(a, uint32(F+68)))
	*(*int32)(unsafe.Add(a, uint32(gO)+8)) = mJ
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = hO
	qH = *(*int64)(unsafe.Add(a, uint32(F)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = qH
	qI = *(*int64)(unsafe.Add(a, uint32(F)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+560)) = qI
	qJ = *(*int64)(unsafe.Add(a, uint32(F)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = qJ
	qK = *(*int64)(unsafe.Add(a, uint32(F)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+544)) = qK
	qL = *(*int64)(unsafe.Add(a, uint32(F)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = qL
	qM = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = qM
	qN = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = qN
	mK = *(*int32)(unsafe.Add(a, uint32(t)+60))
	mL = *(*int32)(unsafe.Add(a, uint32(t)+64))
	Fn1963(m, b+176, bD, b+520, gM&1, mK, mL)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	mM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eT != mM {
		goto az
	}
	dh = b + 12
	mN = m.G0
	bI = mN - 16
	m.G0 = bI
	eU = 4
	hP = *(*int32)(unsafe.Add(a, uint32(dh)))
	mO = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	hQ = hP << 1
	if uint32(eU) < uint32(hQ) {
		goto cJ
	}
	eV = eU
cK:
	Fn259(m, bI+eU, hP, mO, eV, 8, 72)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if mP != 1 {
		goto cL
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	mR = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	Fn257(m, mQ, mR)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	Fn1261(m, b+448)
	a = m.M
	aR = K
	goto s
b2:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+460))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+456))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+452))
	if cC == 0 {
		goto ay
	}
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(t)+72)))
	if mI != 0 {
		goto ay
	}
	Fn1268(m, b+448|gN)
	a = m.M
	aR = K
	goto s
b1:
	mD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mE = *(*int32)(unsafe.Add(a, uint32(t)+56))
	mF = *(*int32)(unsafe.Add(a, uint32(b)+452))
	Fn579(m, b+176, mD, mE, mF)
	a = m.M
	qw = *(*int64)(unsafe.Add(a, uint32(b)+176))
	if qw == 1 {
		ku = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(b)+544)) = ku
		kv = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(b)+536)) = kv
		kw = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(b)+528)) = kw
		kx = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(b)+520)) = kx
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+180)) = kx
		qx = *(*int64)(unsafe.Add(a, uint32(b)+176))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = qx
		*(*int64)(unsafe.Add(a, uint32(b)+188)) = kw
		qy = *(*int64)(unsafe.Add(a, uint32(b)+184))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = qy
		*(*int64)(unsafe.Add(a, uint32(b)+196)) = kv
		qz = *(*int64)(unsafe.Add(a, uint32(b)+192))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = qz
		*(*int64)(unsafe.Add(a, uint32(b)+204)) = ku
		qA = *(*int64)(unsafe.Add(a, uint32(b)+200))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = qA
		mG = *(*int32)(unsafe.Add(a, uint32(b)+208))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = mG
		goto b4
	}
	aR = K + 1
	goto s
O:
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = eX
	Fn1887(m, b+320)
	a = m.M
	aR = K
	goto s
cI:
	eX = F + 72
	goto O
cM:
	eX = hM
	goto O
az:
	eW = 72
	mT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, mT+eT*eW, b+176, eW)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eT + 1
	hR = hN + -72
	if hR != 0 {
		F = F + eW
		hN = hR
		goto cH
	}
	goto cM
cJ:
	eV = hQ
	goto cK
cL:
	mS = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	*(*int32)(unsafe.Add(a, uint32(dh))) = eV
	*(*int32)(unsafe.Add(a, uint32(dh)+4)) = mS
	m.G0 = bI + 16
	goto az
ax:
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	O = aR
	S = t
	P = bE
	T = bF
	U = bG
	V = aO
	goto a
cG:
	if 1073741823 < dj {
		O = aR
		S = t
		P = bE
		T = bF
		U = bG
		V = aO
		goto a
	}
	hV = dj + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = hV
	if hV != 0 {
		O = aR
		S = t
		P = bE
		T = bF
		U = bG
		V = aO
		goto a
	}
	goto ax
bW:
	Fn1261(m, b+520)
	a = m.M
	goto l
bV:
	m6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(m6)
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+524))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+528))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+532))
	h2 = h1 * 72
	h3 = dk + h2
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = h3
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = m7
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dk
	if h1 == 0 {
		e2 = dk
		goto E
	}
	G = dk
	h4 = h2
cN:
	h5 = *(*int32)(unsafe.Add(a, uint32(G+56)))
	if h5 == -2 {
		goto bT
	}
	qS = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = qS
	qT = *(*int64)(unsafe.Add(a, uint32(G)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = qT
	qU = *(*int64)(unsafe.Add(a, uint32(G)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = qU
	qV = *(*int64)(unsafe.Add(a, uint32(G)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = qV
	qW = *(*int64)(unsafe.Add(a, uint32(G)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = qW
	qX = *(*int64)(unsafe.Add(a, uint32(G)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = qX
	qY = *(*int64)(unsafe.Add(a, uint32(G)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = qY
	qZ = *(*int64)(unsafe.Add(a, uint32(G+60)))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = qZ
	m8 = *(*int32)(unsafe.Add(a, uint32(G+68)))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = m8
	eY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if eY != m9 {
		goto aA
	}
	dl = b + 12
	na = m.G0
	bJ = na - 16
	m.G0 = bJ
	eZ = 4
	h6 = *(*int32)(unsafe.Add(a, uint32(dl)))
	nb = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	h7 = h6 << 1
	if uint32(eZ) < uint32(h7) {
		goto cO
	}
	e0 = eZ
cP:
	Fn259(m, bJ+eZ, h6, nb, e0, 8, 72)
	a = m.M
	nc = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if nc != 1 {
		goto cQ
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	ne = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	Fn257(m, nd, ne)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+524))
	if hW == 0 {
		goto cR
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	m0 = *(*int32)(unsafe.Add(a, uint32(t)+56))
	Fn579(m, b+176, mZ, m0, hW)
	a = m.M
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if m1 == 0 {
		goto l
	}
	ky = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = ky
	kz = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = kz
	kA = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = kA
	kB = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = kB
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+180)) = kB
	qO = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = qO
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = kA
	qP = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = qP
	*(*int64)(unsafe.Add(a, uint32(b)+196)) = kz
	qQ = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = qQ
	*(*int64)(unsafe.Add(a, uint32(b)+204)) = ky
	qR = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = qR
	m2 = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = m2
	goto p
cR:
	hX = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+36)) = uint8(hX)
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+72)))
	if m3 != hX {
		goto l
	}
	if base.B2i32(uint32(gK) < uint32(cq))&gM == 0 {
		goto al
	}
	hY = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if uint32(hY) < 2 {
		goto cS
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hZ = m5
	h0 = m4
cT:
	if h0 == 0 {
		goto al
	}
	ie = hZ
	goto aj
cS:
	hZ = t + 4
	h0 = hY
	goto cT
cU:
	e2 = h3
	goto E
aA:
	h8 = 72
	ng = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aa = ng + eY*h8
	q0 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = q0
	q1 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(aa)+16)) = q1
	q2 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(aa)+24)) = q2
	q3 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(aa)+32)) = q3
	q4 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(aa)+40)) = q4
	q5 = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(aa)+48)) = q5
	q6 = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(aa))) = q6
	*(*int32)(unsafe.Add(a, uint32(aa)+56)) = h5
	q7 = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(aa)+60)) = q7
	nh = *(*int32)(unsafe.Add(a, uint32(b)+400))
	*(*int32)(unsafe.Add(a, uint32(aa)+68)) = nh
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eY + 1
	h9 = h4 + -72
	if h9 != 0 {
		G = G + h8
		h4 = h9
		goto cN
	}
	goto cU
cO:
	e0 = h7
	goto cP
cQ:
	nf = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	*(*int32)(unsafe.Add(a, uint32(dl))) = e0
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = nf
	m.G0 = bJ + 16
	goto aA
ak:
	np = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = np + e3*72
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(ab))) = -1
	ri = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(ab)+8)) = ri
	rj = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(ab)+56)) = rj
	nq = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = nq
	rk = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(ab)+16)) = rk
	rl = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(ab)+24)) = rl
	rm = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(ab)+32)) = rm
	rn = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(ab)+40)) = rn
	ro = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(ab)+48)) = ro
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e3 + 1
	goto l
bQ:
	e5 = ii
	goto bR
bS:
	no = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	*(*int32)(unsafe.Add(a, uint32(dn))) = e5
	*(*int32)(unsafe.Add(a, uint32(dn)+4)) = no
	m.G0 = bK + 16
	goto ak
br:
	nt = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(b)+28))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[19])))
	if 0 < nu {
		goto cV
	}
	Fn224(m, do)
	a = m.M
	I = b
	Z = u
	goto b
bq:
	nr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if nr == 0 {
		I = b
		Z = u
		goto b
	}
	ns = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.Env.Free(m, ns)
	a = m.M
	I = b
	Z = u
	goto b
cV:
	ik = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ik {
		I = b
		Z = u
		goto b
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = il
	if il != 0 {
		I = b
		Z = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
	I = b
	Z = u
	goto b
bi:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	im = 0
	goto bj
t:
	j8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < j8 {
		co = cm
		goto j
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = j9
	if j9 != 0 {
		co = cm
		goto j
	}
	ke = cm
	kf = cn
	goto ab
c:
	Fn1268(m, ad+12)
	a = m.M
	cm = ad
	cn = ar
	goto t
cW:
	pq = *(*int32)(unsafe.Add(a, uint32(bS)+8))
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = pq
	*(*int32)(unsafe.Add(a, uint32(cO))) = -1
	ad = bS
	ar = gb
	goto c
d:
	gc = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	j6 = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < j6 {
		cm = Q
		cn = Y
		goto t
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = j7
	if j7 != 0 {
		cm = Q
		cn = Y
		goto t
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
	cm = Q
	cn = Y
	goto t
aB:
	po = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if po == 0 {
		goto cW
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = 0
	j5 = cO + 4
	sS = *(*int64)(unsafe.Add(a, uint32(bS)+12))
	*(*int64)(unsafe.Add(a, uint32(j5))) = sS
	pp = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	*(*int32)(unsafe.Add(a, uint32(j5)+8)) = pp
	Q = bS
	Y = gb
	goto d
aC:
	pn = *(*int32)(unsafe.Add(a, uint32(cN)+312))
	*(*int32)(unsafe.Add(a, uint32(ac)+36)) = pn
	sQ = *(*int64)(unsafe.Add(a, uint32(cN)+304))
	*(*int64)(unsafe.Add(a, uint32(ac)+28)) = sQ
	sR = *(*int64)(unsafe.Add(a, uint32(cN)+296))
	*(*int64)(unsafe.Add(a, uint32(ac)+20)) = sR
	*(*int32)(unsafe.Add(a, uint32(ac)+16)) = j2
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = j3
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = j0
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = j4
	*(*int32)(unsafe.Add(a, uint32(ac))) = jZ
	I = cN
	Z = j1
	goto b
aD:
	m.Env.Free(m, jT-jY+-8)
	a = m.M
	Fn1973(m, c+176)
	a = m.M
	if ga == -1 {
		cO = ac
		bS = c
		gb = dr
		goto aB
	}
	jZ = ga
	cN = c
	j0 = jU
	j1 = dr
	j2 = jV
	j3 = jW
	j4 = jX
	goto aC
aE:
	f8 = *(*int32)(unsafe.Add(a, uint32(c)+368))
	jP = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < jP {
		goto aF
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = jQ
	if jQ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
aF:
	jR = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if jR == 0 {
		goto aG
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+324))
	if f9 == 0 {
		goto aG
	}
	jS = f9 << 3
	if jS+f9 != -17 {
		ga = f3
		jT = jR
		jU = f4
		jV = f5
		jW = f6
		jX = f7
		jY = jS
		goto aD
	}
aG:
	Fn1973(m, c+176)
	a = m.M
	jZ = f3
	cN = c
	j0 = f4
	j1 = dr
	j2 = f5
	j3 = f6
	j4 = f7
	goto aC
bk:
	pc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if pc == 0 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	jH = l0 + 4
	sP = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(jH))) = sP
	pd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(jH)+8)) = pd
	jI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jI == -1 {
		Q = b
		Y = u
		goto d
	}
	switch jI {
	case 0:
		goto cY
	case 1:
		goto cZ
	default:
		Q = b
		Y = u
		goto d
	}
bl:
	iq = ip
	goto bm
c0:
	jG = m.G1
	pa = m.G0
	aY = pa - 32
	m.G0 = aY
	*(*int32)(unsafe.Add(a, uint32(aY)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = jG + 50908
	pb = 1
	*(*uint16)(unsafe.Add(a, uint32(aY)+28)) = uint16(pb)
	*(*int32)(unsafe.Add(a, uint32(aY)+24)) = jG + 495620
	*(*int32)(unsafe.Add(a, uint32(aY)+20)) = aY + 12
	Fn2772(m, aY+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = fb
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = fb
	nJ = m.Env.PyDict_Next(m, iu, nD, c+448, c+520)
	a = m.M
	if nJ == fb {
		goto c1
	}
	nK = *(*int32)(unsafe.Add(a, uint32(c)+380))
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = nK + -1
	fc = *(*int32)(unsafe.Add(a, uint32(c)+448))
	iA = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < iA {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = iA + 1
c2:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+520))
	iB = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iB {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = iB + 1
c3:
	Fn2521(m, c+520, fc)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+528))
	C = *(*int32)(unsafe.Add(a, uint32(c)+524))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if ds == -1 {
		goto c4
	}
	rx = *(*int64)(unsafe.Add(a, uint32(c)+540))
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = rx
	ry = *(*int64)(unsafe.Add(a, uint32(c)+548))
	*(*int64)(unsafe.Add(a, uint32(c)+672)) = ry
	nL = *(*int32)(unsafe.Add(a, uint32(c)+556))
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = nL
	fd = *(*int32)(unsafe.Add(a, uint32(c)+536))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+532))
	iC = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < iC {
		cc = ds
		cd = d
		ce = fd
		cf = fe
		cg = C
		goto m
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = iD
	if iD == 0 {
		fj = ds
		fk = d
		fl = fd
		fm = fe
		fn = C
		fo = ca
		goto P
	}
	cc = ds
	cd = d
	ce = fd
	cf = fe
	cg = C
m:
	nN = *(*int32)(unsafe.Add(a, uint32(c)+680))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = nN
	rB = *(*int64)(unsafe.Add(a, uint32(c)+672))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = rB
	rC = *(*int64)(unsafe.Add(a, uint32(c)+664))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = rC
	f3 = cc
	f4 = cd
	f5 = ce
	f6 = cf
	f7 = cg
	goto aE
f:
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+376))
	jF = *(*int32)(unsafe.Add(a, uint32(c)+368))
	o9 = *(*int32)(unsafe.Add(a, uint32(jF)+8))
	if o8 == o9 {
		iu = jF
		iw = bQ
		iy = bR
		goto bo
	}
	goto c0
Q:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	bQ = f1
	bR = f2
	goto f
u:
	d1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if ao != 0 {
		goto c5
	}
	if 1073741823 < d1 {
		goto v
	}
	jB = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jB
	if jB == 0 {
		goto aH
	}
v:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != 0 {
		goto c6
	}
	if 1073741823 < d2 {
		bQ = C
		bR = aq
		goto f
	}
	jD = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jD
	if jD == 0 {
		f1 = C
		f2 = aq
		goto Q
	}
	bQ = C
	bR = aq
	goto f
aI:
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jA = 72
	base.MemoryCopy(m, o7+fq*jA, c+448, jA)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fq + 1
	*(*int32)(unsafe.Add(a, uint32(c)+276)) = iK
	Fn1887(m, c+272)
	a = m.M
	aq = fp
	goto u
w:
	d0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if ao != 0 {
		goto c7
	}
	if 1073741823 < d0 {
		goto x
	}
	jw = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jw
	if jw == 0 {
		goto aJ
	}
x:
	jy = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jy {
		goto aK
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jz
	if jz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aK:
	f3 = dV
	f4 = dY
	f5 = dW
	f6 = dX
	f7 = dZ
	goto aE
aL:
	if 1073741823 < f0 {
		dV = dQ
		dW = dR
		dX = dS
		dY = dT
		dZ = dU
		goto w
	}
	jv = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jv
	if jv != 0 {
		dV = dQ
		dW = dR
		dX = dS
		dY = dT
		dZ = dU
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	dV = dQ
	dW = dR
	dX = dS
	dY = dT
	dZ = dU
	goto w
R:
	o6 = *(*int32)(unsafe.Add(a, uint32(d)))
	dQ = fV
	dR = fW
	dS = fX
	f0 = o6
	dT = fY
	dU = fZ
	goto aL
y:
	dP = *(*int32)(unsafe.Add(a, uint32(w)))
	if ao != 0 {
		goto c8
	}
	if 1073741823 < dP {
		goto z
	}
	jr = dP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jr
	if jr == 0 {
		goto aM
	}
z:
	jt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jt {
		bQ = ck
		bR = cl
		goto f
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ju
	if ju != 0 {
		bQ = ck
		bR = cl
		goto f
	}
	f1 = ck
	f2 = cl
	goto Q
aN:
	if 1073741823 < fU {
		ck = dN
		cl = dO
		goto y
	}
	jq = fU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jq
	if jq != 0 {
		ck = dN
		cl = dO
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ck = dN
	cl = dO
	goto y
h:
	o5 = *(*int32)(unsafe.Add(a, uint32(d)))
	fU = o5
	dN = ci
	dO = cj
	goto aN
aO:
	o2 = *(*int32)(unsafe.Add(a, uint32(c)+536))
	o3 = *(*int32)(unsafe.Add(a, uint32(c)+532))
	o4 = *(*int32)(unsafe.Add(a, uint32(c)+528))
	fV = 1
	fW = o2
	fX = o3
	fY = o4
	fZ = z
	goto R
c9:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
da:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
db:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
S:
	Fn1973(m, c+176)
	a = m.M
	cO = ac
	bS = c
	gb = dr
	goto aB
dd:
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = ao
	if C != 1 {
		goto de
	}
	x = m.Env.Malloc(m, int32(72))
	a = m.M
	if x == 0 {
		goto dc
	}
	iI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iI {
		fp = iy
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iI + 1
	nO = *(*int32)(unsafe.Add(a, uint32(x)+68))
	fp = nO
df:
	cH = m.G1
	rD = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(W))) = rD
	rE = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = rE
	rF = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = rF
	rG = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = rG
	rH = *(*int64)(unsafe.Add(a, uint32(cH)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(W)+32)) = rH
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	iJ = -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iJ
	rI = *(*int64)(unsafe.Add(a, uint32(c)+520))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = rI
	rJ = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = rJ
	rK = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = rK
	rL = *(*int64)(unsafe.Add(a, uint32(c)+544))
	*(*int64)(unsafe.Add(a, uint32(x)+32)) = rL
	rM = *(*int64)(unsafe.Add(a, uint32(c)+552))
	*(*int64)(unsafe.Add(a, uint32(x)+40)) = rM
	rN = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(x)+48)) = rN
	*(*int32)(unsafe.Add(a, uint32(x)+56)) = iJ
	iK = x + 72
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = iK
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = x
	rO = *(*int64)(unsafe.Add(a, uint32(x)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+440)) = rO
	rP = *(*int64)(unsafe.Add(a, uint32(x)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+432)) = rP
	rQ = *(*int64)(unsafe.Add(a, uint32(x)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = rQ
	rR = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = rR
	rS = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = rS
	rT = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+400)) = rT
	rU = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c)+392)) = rU
	iL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iL {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iL + 1
dg:
	Fn2522(m, c+448, 1, d)
	a = m.M
	dv = m.Env.Malloc(m, int32(48))
	a = m.M
	if dv == 0 {
		goto c9
	}
	rV = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(dv)+8)) = rV
	rW = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(dv))) = rW
	rX = *(*int64)(unsafe.Add(a, uint32(c)+392))
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = rX
	rY = *(*int64)(unsafe.Add(a, uint32(c)+400))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = rY
	rZ = *(*int64)(unsafe.Add(a, uint32(c)+408))
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = rZ
	r0 = *(*int64)(unsafe.Add(a, uint32(c)+416))
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = r0
	r1 = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = r1
	r2 = *(*int64)(unsafe.Add(a, uint32(c)+432))
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = r2
	r3 = *(*int64)(unsafe.Add(a, uint32(c)+440))
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = r3
	*(*int32)(unsafe.Add(a, uint32(c)+588)) = fp
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = dv
	*(*int32)(unsafe.Add(a, uint32(c)+576)) = 3
	Fn981(m, aS)
	a = m.M
	cI = m.G1
	r4 = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(aS)+32)) = r4
	r5 = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(aS)+24)) = r5
	r6 = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(aS)+16)) = r6
	r7 = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(aS)+8)) = r7
	r8 = *(*int64)(unsafe.Add(a, uint32(cI)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(aS))) = r8
	base.MemoryCopy(m, c+448, c+520, int32(72))
	fq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fq == nP {
		goto dh
	}
	goto aI
P:
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
	cc = fj
	cd = fk
	ce = fl
	cf = fm
	cg = fn
	goto m
di:
	iH = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iH
	if iH != 0 {
		cc = cb
		cd = w
		ce = cF
		cf = cG
		cg = ao
		goto m
	}
	fj = cb
	fk = w
	fl = cF
	fm = cG
	fn = ao
	fo = d
	goto P
c1:
	ff = *(*int32)(unsafe.Add(a, uint32(c)+368))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < fg {
		fh = fg
		goto aP
	}
	du = fg + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = du
	if du != 0 {
		fh = du
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
	fh = du
aP:
	iF = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if iF == 0 {
		goto S
	}
	fi = *(*int32)(unsafe.Add(a, uint32(c)+324))
	if fi == 0 {
		goto S
	}
	iG = fi << 3
	if iG+fi == -17 {
		goto S
	}
	ga = -1
	jT = iF
	jU = fh
	jV = aS
	jW = W
	jX = iw
	jY = iG
	goto aD
c4:
	Fn1875(m, c+520, ca)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)+528))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+524))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if cb == -1 {
		goto dd
	}
	rz = *(*int64)(unsafe.Add(a, uint32(c)+540))
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = rz
	rA = *(*int64)(unsafe.Add(a, uint32(c)+548))
	*(*int64)(unsafe.Add(a, uint32(c)+672)) = rA
	nM = *(*int32)(unsafe.Add(a, uint32(c)+556))
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = nM
	cF = *(*int32)(unsafe.Add(a, uint32(c)+536))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+532))
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if C != 0 {
		goto dj
	}
	if 1073741823 < dt {
		goto aQ
	}
	iE = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iE
	if iE == 0 {
		fj = cb
		fk = w
		fl = cF
		fm = cG
		fn = ao
		fo = d
		goto P
	}
	cc = cb
	cd = w
	ce = cF
	cf = cG
	cg = ao
	goto m
aQ:
	cc = cb
	cd = w
	ce = cF
	cf = cG
	cg = ao
	goto m
dj:
	if dt <= 1073741823 {
		goto di
	}
	goto aQ
dh:
	dM = c + 12
	oW = m.G0
	bP = oW - 16
	m.G0 = bP
	fS = 4
	jo = *(*int32)(unsafe.Add(a, uint32(dM)))
	oX = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	jp = jo << 1
	if uint32(fS) < uint32(jp) {
		goto dk
	}
	fT = fS
dl:
	Fn259(m, bP+fS, jo, oX, fT, 8, 72)
	a = m.M
	oY = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if oY != 1 {
		goto dm
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	o0 = *(*int32)(unsafe.Add(a, uint32(bP)+12))
	Fn257(m, oZ, o0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
de:
	iM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iM {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iM + 1
dn:
	Fn1265(m, c+520, d)
	a = m.M
	fr = *(*int32)(unsafe.Add(a, uint32(c)+528))
	z = *(*int32)(unsafe.Add(a, uint32(c)+524))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if iN != -1 {
		r9 = *(*int64)(unsafe.Add(a, uint32(c)+540))
		*(*int64)(unsafe.Add(a, uint32(c)+296)) = r9
		sa = *(*int64)(unsafe.Add(a, uint32(c)+548))
		*(*int64)(unsafe.Add(a, uint32(c)+304)) = sa
		nQ = *(*int32)(unsafe.Add(a, uint32(c)+556))
		*(*int32)(unsafe.Add(a, uint32(c)+312)) = nQ
		nR = *(*int32)(unsafe.Add(a, uint32(c)+536))
		nS = *(*int32)(unsafe.Add(a, uint32(c)+532))
		fV = iN
		fW = nR
		fX = nS
		fY = fr
		fZ = z
		goto R
	}
	nT = Fn1968(m, nE, z, fr)
	a = m.M
	if nT != 0 {
		goto do
	}
	switch nF {
	default:
	case 1:
		goto dp
	case 2:
		ci = C
		cj = z
		goto h
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if n2 != 0 {
		fy = C
		goto dq
	}
	n3 = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[25])))
	if iW != 0 {
		fv = iW
		goto dr
	}
	n4 = Fn267(m)
	a = m.M
	fv = n4
dr:
	n5 = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(fv)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(fv)))
	iX = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[26])))
	if iX != 0 {
		bM = iX
		goto ds
	}
	n8 = Fn268(m)
	a = m.M
	bM = n8
ds:
	fw = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(n6)+12))
	oa = m.T0[n9].(func(*base.Module, int32) int32)(m, n7)
	a = m.M
	kC = *(*int64)(unsafe.Add(a, uint32(fw)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = kC
	so = *(*int64)(unsafe.Add(a, uint32(fw)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = so
	cR = *(*int64)(unsafe.Add(a, uint32(bM+8)))
	cS = cR ^ base.I64_extend_i32_u(oa)
	l = 56
	n = 65280
	o = 40
	p = 16711680
	q = 24
	r = 4278190080
	s = 8
	aD = -6364136223846793006
	bc = (cS<<(uint(l)%64) | cS&n<<(uint(o)%64) | (cS&p<<(uint(q)%64) | cS&r<<(uint(s)%64)) | (int64(uint64(cR)>>(uint(s)%64))&r | int64(uint64(cR)>>(uint(q)%64))&p | (int64(uint64(cR)>>(uint(o)%64))&n | int64(uint64(cR)>>(uint(l)%64))))) * aD
	aE = 3278503208170049880
	d8 = bc<<(uint(l)%64) | bc&n<<(uint(o)%64) | (bc&p<<(uint(q)%64) | bc&r<<(uint(s)%64)) | (int64(uint64(bc)>>(uint(s)%64))&r | int64(uint64(bc)>>(uint(q)%64))&p | (int64(uint64(bc)>>(uint(o)%64))&n | int64(uint64(bc)>>(uint(l)%64)))) ^ cS*aE
	kD = *(*int64)(unsafe.Add(a, uint32(bM)+56))
	aF = d8 ^ kD
	bd = (aF<<(uint(l)%64) | aF&n<<(uint(o)%64) | (aF&p<<(uint(q)%64) | aF&r<<(uint(s)%64)) | (int64(uint64(aF)>>(uint(s)%64))&r | int64(uint64(aF)>>(uint(q)%64))&p | (int64(uint64(aF)>>(uint(o)%64))&n | int64(uint64(aF)>>(uint(l)%64))))) * aD
	kE = *(*int64)(unsafe.Add(a, uint32(bM)+32))
	aG = aF*aE ^ (bd<<(uint(l)%64) | bd&n<<(uint(o)%64) | (bd&p<<(uint(q)%64) | bd&r<<(uint(s)%64)) | (int64(uint64(bd)>>(uint(s)%64))&r | int64(uint64(bd)>>(uint(q)%64))&p | (int64(uint64(bd)>>(uint(o)%64))&n | int64(uint64(bd)>>(uint(l)%64))))) ^ kE
	be = (aG<<(uint(l)%64) | aG&n<<(uint(o)%64) | (aG&p<<(uint(q)%64) | aG&r<<(uint(s)%64)) | (int64(uint64(aG)>>(uint(s)%64))&r | int64(uint64(aG)>>(uint(q)%64))&p | (int64(uint64(aG)>>(uint(o)%64))&n | int64(uint64(aG)>>(uint(l)%64))))) * aD
	ai = be<<(uint(l)%64) | be&n<<(uint(o)%64) | (be&p<<(uint(q)%64) | be&r<<(uint(s)%64)) | (int64(uint64(be)>>(uint(s)%64))&r | int64(uint64(be)>>(uint(q)%64))&p | (int64(uint64(be)>>(uint(o)%64))&n | int64(uint64(be)>>(uint(l)%64)))) ^ aG*aE
	aH = *(*int64)(unsafe.Add(a, uint32(bM)))
	d9 = aH ^ -1
	bf = (ai<<(uint(l)%64) | ai&n<<(uint(o)%64) | (ai&p<<(uint(q)%64) | ai&r<<(uint(s)%64)) | (int64(uint64(ai)>>(uint(s)%64))&r | int64(uint64(ai)>>(uint(q)%64))&p | (int64(uint64(ai)>>(uint(o)%64))&n | int64(uint64(ai)>>(uint(l)%64))))) * d9
	ea = aH<<(uint(l)%64) | aH&n<<(uint(o)%64) | (aH&p<<(uint(q)%64) | aH&r<<(uint(s)%64)) | (int64(uint64(aH)>>(uint(s)%64))&r | int64(uint64(aH)>>(uint(q)%64))&p | (int64(uint64(aH)>>(uint(o)%64))&n | int64(uint64(aH)>>(uint(l)%64))))
	*(*int64)(unsafe.Add(a, uint32(c)+560)) = base.I64_rotl(bf<<(uint(l)%64)|bf&n<<(uint(o)%64)|(bf&p<<(uint(q)%64)|bf&r<<(uint(s)%64))|(int64(uint64(bf)>>(uint(s)%64))&r|int64(uint64(bf)>>(uint(q)%64))&p|(int64(uint64(bf)>>(uint(o)%64))&n|int64(uint64(bf)>>(uint(l)%64))))^ai*ea, ai)
	kF = *(*int64)(unsafe.Add(a, uint32(bM)+48))
	aI = d8 ^ kF
	bg = (aI<<(uint(l)%64) | aI&n<<(uint(o)%64) | (aI&p<<(uint(q)%64) | aI&r<<(uint(s)%64)) | (int64(uint64(aI)>>(uint(s)%64))&r | int64(uint64(aI)>>(uint(q)%64))&p | (int64(uint64(aI)>>(uint(o)%64))&n | int64(uint64(aI)>>(uint(l)%64))))) * aD
	kG = *(*int64)(unsafe.Add(a, uint32(bM)+40))
	aJ = aI*aE ^ (bg<<(uint(l)%64) | bg&n<<(uint(o)%64) | (bg&p<<(uint(q)%64) | bg&r<<(uint(s)%64)) | (int64(uint64(bg)>>(uint(s)%64))&r | int64(uint64(bg)>>(uint(q)%64))&p | (int64(uint64(bg)>>(uint(o)%64))&n | int64(uint64(bg)>>(uint(l)%64))))) ^ kG
	bh = (aJ<<(uint(l)%64) | aJ&n<<(uint(o)%64) | (aJ&p<<(uint(q)%64) | aJ&r<<(uint(s)%64)) | (int64(uint64(aJ)>>(uint(s)%64))&r | int64(uint64(aJ)>>(uint(q)%64))&p | (int64(uint64(aJ)>>(uint(o)%64))&n | int64(uint64(aJ)>>(uint(l)%64))))) * aD
	aj = bh<<(uint(l)%64) | bh&n<<(uint(o)%64) | (bh&p<<(uint(q)%64) | bh&r<<(uint(s)%64)) | (int64(uint64(bh)>>(uint(s)%64))&r | int64(uint64(bh)>>(uint(q)%64))&p | (int64(uint64(bh)>>(uint(o)%64))&n | int64(uint64(bh)>>(uint(l)%64)))) ^ aJ*aE
	bi = (aj<<(uint(l)%64) | aj&n<<(uint(o)%64) | (aj&p<<(uint(q)%64) | aj&r<<(uint(s)%64)) | (int64(uint64(aj)>>(uint(s)%64))&r | int64(uint64(aj)>>(uint(q)%64))&p | (int64(uint64(aj)>>(uint(o)%64))&n | int64(uint64(aj)>>(uint(l)%64))))) * d9
	*(*int64)(unsafe.Add(a, uint32(c)+552)) = base.I64_rotl(bi<<(uint(l)%64)|bi&n<<(uint(o)%64)|(bi&p<<(uint(q)%64)|bi&r<<(uint(s)%64))|(int64(uint64(bi)>>(uint(s)%64))&r|int64(uint64(bi)>>(uint(q)%64))&p|(int64(uint64(bi)>>(uint(o)%64))&n|int64(uint64(bi)>>(uint(l)%64))))^aj*ea, aj)
	aK = d8 ^ kG
	bj = (aK<<(uint(l)%64) | aK&n<<(uint(o)%64) | (aK&p<<(uint(q)%64) | aK&r<<(uint(s)%64)) | (int64(uint64(aK)>>(uint(s)%64))&r | int64(uint64(aK)>>(uint(q)%64))&p | (int64(uint64(aK)>>(uint(o)%64))&n | int64(uint64(aK)>>(uint(l)%64))))) * aD
	aL = kD ^ (aK*aE ^ (bj<<(uint(l)%64) | bj&n<<(uint(o)%64) | (bj&p<<(uint(q)%64) | bj&r<<(uint(s)%64)) | (int64(uint64(bj)>>(uint(s)%64))&r | int64(uint64(bj)>>(uint(q)%64))&p | (int64(uint64(bj)>>(uint(o)%64))&n | int64(uint64(bj)>>(uint(l)%64))))))
	bk = (aL<<(uint(l)%64) | aL&n<<(uint(o)%64) | (aL&p<<(uint(q)%64) | aL&r<<(uint(s)%64)) | (int64(uint64(aL)>>(uint(s)%64))&r | int64(uint64(aL)>>(uint(q)%64))&p | (int64(uint64(aL)>>(uint(o)%64))&n | int64(uint64(aL)>>(uint(l)%64))))) * aD
	ak = bk<<(uint(l)%64) | bk&n<<(uint(o)%64) | (bk&p<<(uint(q)%64) | bk&r<<(uint(s)%64)) | (int64(uint64(bk)>>(uint(s)%64))&r | int64(uint64(bk)>>(uint(q)%64))&p | (int64(uint64(bk)>>(uint(o)%64))&n | int64(uint64(bk)>>(uint(l)%64)))) ^ aL*aE
	bl = (ak<<(uint(l)%64) | ak&n<<(uint(o)%64) | (ak&p<<(uint(q)%64) | ak&r<<(uint(s)%64)) | (int64(uint64(ak)>>(uint(s)%64))&r | int64(uint64(ak)>>(uint(q)%64))&p | (int64(uint64(ak)>>(uint(o)%64))&n | int64(uint64(ak)>>(uint(l)%64))))) * d9
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = base.I64_rotl(bl<<(uint(l)%64)|bl&n<<(uint(o)%64)|(bl&p<<(uint(q)%64)|bl&r<<(uint(s)%64))|(int64(uint64(bl)>>(uint(s)%64))&r|int64(uint64(bl)>>(uint(q)%64))&p|(int64(uint64(bl)>>(uint(o)%64))&n|int64(uint64(bl)>>(uint(l)%64))))^ak*ea, ak)
	aM = d8 ^ kE
	bm = (aM<<(uint(l)%64) | aM&n<<(uint(o)%64) | (aM&p<<(uint(q)%64) | aM&r<<(uint(s)%64)) | (int64(uint64(aM)>>(uint(s)%64))&r | int64(uint64(aM)>>(uint(q)%64))&p | (int64(uint64(aM)>>(uint(o)%64))&n | int64(uint64(aM)>>(uint(l)%64))))) * aD
	aN = kF ^ (aM*aE ^ (bm<<(uint(l)%64) | bm&n<<(uint(o)%64) | (bm&p<<(uint(q)%64) | bm&r<<(uint(s)%64)) | (int64(uint64(bm)>>(uint(s)%64))&r | int64(uint64(bm)>>(uint(q)%64))&p | (int64(uint64(bm)>>(uint(o)%64))&n | int64(uint64(bm)>>(uint(l)%64))))))
	bn = (aN<<(uint(l)%64) | aN&n<<(uint(o)%64) | (aN&p<<(uint(q)%64) | aN&r<<(uint(s)%64)) | (int64(uint64(aN)>>(uint(s)%64))&r | int64(uint64(aN)>>(uint(q)%64))&p | (int64(uint64(aN)>>(uint(o)%64))&n | int64(uint64(aN)>>(uint(l)%64))))) * aD
	al = bn<<(uint(l)%64) | bn&n<<(uint(o)%64) | (bn&p<<(uint(q)%64) | bn&r<<(uint(s)%64)) | (int64(uint64(bn)>>(uint(s)%64))&r | int64(uint64(bn)>>(uint(q)%64))&p | (int64(uint64(bn)>>(uint(o)%64))&n | int64(uint64(bn)>>(uint(l)%64)))) ^ aN*aE
	bo = (al<<(uint(l)%64) | al&n<<(uint(o)%64) | (al&p<<(uint(q)%64) | al&r<<(uint(s)%64)) | (int64(uint64(al)>>(uint(s)%64))&r | int64(uint64(al)>>(uint(q)%64))&p | (int64(uint64(al)>>(uint(o)%64))&n | int64(uint64(al)>>(uint(l)%64))))) * d9
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = base.I64_rotl(bo<<(uint(l)%64)|bo&n<<(uint(o)%64)|(bo&p<<(uint(q)%64)|bo&r<<(uint(s)%64))|(int64(uint64(bo)>>(uint(s)%64))&r|int64(uint64(bo)>>(uint(q)%64))&p|(int64(uint64(bo)>>(uint(o)%64))&n|int64(uint64(bo)>>(uint(l)%64))))^al*ea, al)
	ob = *(*int32)(unsafe.Add(a, uint32(c)+532))
	if ob != 0 {
		goto dt
	}
	iY = 0
du:
	iZ = fa - iY
	if uint32(iZ) <= uint32(base.I32_wrap_i64(kC)) {
		goto dv
	}
	oc = Fn1969(m, c+520, iZ, aS)
	a = m.M
dv:
	if fa == 0 {
		i1 = fw + 527536
		goto dw
	}
	dx = nA
	i0 = fa
dx:
	od = *(*int32)(unsafe.Add(a, uint32(dx+-4)))
	oe = *(*int32)(unsafe.Add(a, uint32(dx)))
	Fn1960(m, c+520, od, oe)
	a = m.M
	fx = i0 + -1
	if fx != 0 {
		dx = dx + 76
		i0 = fx
		goto dx
	}
	i1 = fx
dw:
	sp = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(c)+360)) = sp
	sq = *(*int64)(unsafe.Add(a, uint32(c)+552))
	*(*int64)(unsafe.Add(a, uint32(c)+352)) = sq
	sr = *(*int64)(unsafe.Add(a, uint32(c)+544))
	*(*int64)(unsafe.Add(a, uint32(c)+344)) = sr
	ss = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(c)+336)) = ss
	st = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(c)+328)) = st
	su = *(*int64)(unsafe.Add(a, uint32(c)+520))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = su
	fy = i1
dq:
	of = Fn1968(m, c+320, z, fr)
	a = m.M
	if of != 0 {
		ci = fy
		cj = z
		goto h
	}
	fz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fz {
		cL = fz
		goto dy
	}
	i2 = fz + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = i2
	cL = i2
dy:
	if ny == 0 {
		goto dz
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if aU == -1 {
		goto dA
	}
	if 1073741823 < cL {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cL + 1
dB:
	dy = 0
	Fn2522(m, c+520, dy, d)
	a = m.M
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if aU != i3 {
		ch = dy
		aV = aU
		goto n
	}
	switch aU {
	default:
	case 1:
		goto dC
	case 2:
		goto dD
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+188))
	oj = *(*int32)(unsafe.Add(a, uint32(c)+532))
	if dz != oj {
		ch = dy
		aV = dz
		goto n
	}
	ok = *(*int32)(unsafe.Add(a, uint32(c)+184))
	ol = *(*int32)(unsafe.Add(a, uint32(c)+528))
	om = m.Env.Memcmp(m, ok, ol, dz)
	a = m.M
	ch = base.B2i32(om == 0)
	aV = dz
n:
	switch i3 {
	case 0:
		goto dE
	case 1:
		goto dF
	default:
		ap = aV
	}
i:
	if ch == 0 {
		aX = ap
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(dq)+37)) = uint8(nz)
	Fn1876(m, c+448, ix, c+384, dq)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+448))
	switch i7 + 1 {
	case 0:
		jm = ap
		goto aR
	case 1:
		goto dG
	default:
		dD = i7
	}
dH:
	sz = *(*int64)(unsafe.Add(a, uint32(c)+468))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = sz
	sA = *(*int64)(unsafe.Add(a, uint32(c)+476))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = sA
	oA = *(*int32)(unsafe.Add(a, uint32(c)+484))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = oA
	fB = *(*int32)(unsafe.Add(a, uint32(c)+464))
	fC = *(*int32)(unsafe.Add(a, uint32(c)+460))
	fD = *(*int32)(unsafe.Add(a, uint32(c)+456))
	fE = *(*int32)(unsafe.Add(a, uint32(c)+452))
	ja = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ja {
		dV = dD
		dW = fB
		dX = fC
		dY = fD
		dZ = fE
		goto w
	}
	fF = ja + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fF
	if fF != 0 {
		dQ = dD
		dR = fB
		dS = fC
		f0 = fF
		dT = fD
		dU = fE
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	fV = dD
	fW = fB
	fX = fC
	fY = fD
	fZ = fE
	goto R
dp:
	iQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iQ {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = iQ + 1
dI:
	iR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < iR {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = iR + 1
dJ:
	iS = 0
	Fn2522(m, c+448, iS, d)
	a = m.M
	cJ = m.Env.Malloc(m, int32(48))
	a = m.M
	if cJ == iS {
		goto db
	}
	sb = *(*int64)(unsafe.Add(a, uint32(c)+456))
	*(*int64)(unsafe.Add(a, uint32(cJ)+8)) = sb
	sc = *(*int64)(unsafe.Add(a, uint32(c)+448))
	*(*int64)(unsafe.Add(a, uint32(cJ))) = sc
	cK = m.G1
	sd = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(W)+32)) = sd
	se = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(W)+24)) = se
	sf = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(W)+16)) = sf
	sg = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = sg
	sh = *(*int64)(unsafe.Add(a, uint32(cK)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(W))) = sh
	fs = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if fs != nU {
		goto aS
	}
	dw = c + 12
	nV = m.G0
	bL = nV - 16
	m.G0 = bL
	ft = 4
	iT = *(*int32)(unsafe.Add(a, uint32(dw)))
	nW = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	iU = iT << 1
	if uint32(ft) < uint32(iU) {
		goto dK
	}
	fu = ft
dL:
	Fn259(m, bL+ft, iT, nW, fu, 8, 72)
	a = m.M
	nX = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if nX != 1 {
		goto dM
	}
	nY = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	nZ = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	Fn257(m, nY, nZ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
do:
	iO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < iO {
		aq = z
		goto u
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = iP
	if iP != 0 {
		aq = z
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aq = z
	goto u
aS:
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	X = n1 + fs*72
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(X))) = -1
	si = *(*int64)(unsafe.Add(a, uint32(c)+520))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = si
	iV = 1
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = iV
	*(*int32)(unsafe.Add(a, uint32(X)+60)) = cJ
	*(*int32)(unsafe.Add(a, uint32(X)+56)) = 3
	sj = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(X)+16)) = sj
	sk = *(*int64)(unsafe.Add(a, uint32(c)+536))
	*(*int64)(unsafe.Add(a, uint32(X)+24)) = sk
	sl = *(*int64)(unsafe.Add(a, uint32(c)+544))
	*(*int64)(unsafe.Add(a, uint32(X)+32)) = sl
	sm = *(*int64)(unsafe.Add(a, uint32(c)+552))
	*(*int64)(unsafe.Add(a, uint32(X)+40)) = sm
	sn = *(*int64)(unsafe.Add(a, uint32(c)+560))
	*(*int64)(unsafe.Add(a, uint32(X)+48)) = sn
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fs + iV
	ci = cJ
	cj = z
	goto h
dK:
	fu = iU
	goto dL
dM:
	n0 = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	*(*int32)(unsafe.Add(a, uint32(dw))) = fu
	*(*int32)(unsafe.Add(a, uint32(dw)+4)) = n0
	m.G0 = bL + 16
	goto aS
dt:
	iY = nC
	goto du
aT:
	jn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < jn {
		ck = dK
		cl = dL
		goto y
	}
	fR = jn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = fR
	if fR != 0 {
		fU = fR
		dN = dK
		dO = dL
		goto aN
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ci = dK
	cj = dL
	goto h
dG:
	Fn1268(m, nB)
	a = m.M
	dK = ap
	dL = z
	goto aT
aR:
	oS = *(*int32)(unsafe.Add(a, uint32(c)+8))
	oT = *(*int32)(unsafe.Add(a, uint32(c)+452))
	Fn547(m, c+520, oS, d, oT)
	a = m.M
	oU = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if oU == 0 {
		ci = jm
		cj = z
		goto h
	}
	sN = *(*int64)(unsafe.Add(a, uint32(c)+540))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = sN
	sO = *(*int64)(unsafe.Add(a, uint32(c)+548))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = sO
	oV = *(*int32)(unsafe.Add(a, uint32(c)+556))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = oV
	goto aO
dN:
	fG = *(*int32)(unsafe.Add(a, uint32(c)+460))
	dE = *(*int32)(unsafe.Add(a, uint32(c)+456))
	oB = *(*int32)(unsafe.Add(a, uint32(c)+452))
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = oB
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = dE
	jb = fG * 72
	jc = dE + jb
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = jc
	if fG == 0 {
		fO = dE
		fP = fG
		fQ = z
		goto T
	}
	H = dE
	jd = jb
	je = z
dO:
	cM = *(*int32)(unsafe.Add(a, uint32(H+56)))
	if cM == -2 {
		goto dP
	}
	sB = *(*int64)(unsafe.Add(a, uint32(H+60)))
	*(*int64)(unsafe.Add(a, uint32(iv))) = sB
	oC = *(*int32)(unsafe.Add(a, uint32(H+68)))
	*(*int32)(unsafe.Add(a, uint32(iv)+8)) = oC
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = cM
	sC = *(*int64)(unsafe.Add(a, uint32(H)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+640)) = sC
	sD = *(*int64)(unsafe.Add(a, uint32(H)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = sD
	sE = *(*int64)(unsafe.Add(a, uint32(H)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = sE
	sF = *(*int64)(unsafe.Add(a, uint32(H)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = sF
	sG = *(*int64)(unsafe.Add(a, uint32(H)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = sG
	sH = *(*int64)(unsafe.Add(a, uint32(H)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = sH
	sI = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = sI
	fH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < fH {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = fH + 1
dQ:
	Fn2522(m, c+520, 0, d)
	a = m.M
	if cM == -1 {
		goto dR
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+656))
	if dF != cM {
		goto aU
	}
	dG = c + 648
	oD = m.G0
	bN = oD - 16
	m.G0 = bN
	fI = 4
	jf = *(*int32)(unsafe.Add(a, uint32(dG)))
	oE = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	jg = jf << 1
	if uint32(fI) < uint32(jg) {
		goto dS
	}
	fJ = fI
dT:
	Fn259(m, bN+fI, jf, oE, fJ, 8, 16)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if oF != 1 {
		goto dU
	}
	oG = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	oH = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	Fn257(m, oG, oH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	oz = 0
	*(*uint8)(unsafe.Add(a, uint32(dq)+37)) = uint8(oz)
	Fn1876(m, c+448, ix, c+384, dq)
	a = m.M
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+448))
	switch i9 + 1 {
	case 0:
		jm = aX
		goto aR
	case 1:
		goto dN
	default:
		dD = i9
		goto dH
	}
dA:
	if 1073741823 < cL {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cL + 1
dV:
	Fn2522(m, c+520, 0, d)
	a = m.M
	ov = *(*int32)(unsafe.Add(a, uint32(c)+520))
	switch ov {
	case 0:
		goto dW
	case 1:
		goto dX
	default:
		aX = aU
		goto e
	}
dC:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+188))
	on = *(*int32)(unsafe.Add(a, uint32(c)+532))
	if dA != on {
		ch = dy
		aV = dA
		goto n
	}
	oo = *(*int32)(unsafe.Add(a, uint32(c)+184))
	op = *(*int32)(unsafe.Add(a, uint32(c)+528))
	oq = m.Env.Memcmp(m, oo, op, dA)
	a = m.M
	ch = base.B2i32(oq == 0)
	aV = dA
	goto n
dD:
	sx = *(*int64)(unsafe.Add(a, uint32(c)+184))
	sy = *(*int64)(unsafe.Add(a, uint32(c)+528))
	ch = base.B2i32(sx == sy)
	aV = aU
	goto n
dz:
	i4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < i4 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = i4 + 1
dY:
	og = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn547(m, c+520, og, d, w)
	a = m.M
	oh = *(*int32)(unsafe.Add(a, uint32(c)+520))
	if oh == 0 {
		ci = fy
		cj = z
		goto h
	}
	sv = *(*int64)(unsafe.Add(a, uint32(c)+540))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = sv
	sw = *(*int64)(unsafe.Add(a, uint32(c)+548))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = sw
	oi = *(*int32)(unsafe.Add(a, uint32(c)+556))
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = oi
	goto aO
dF:
	ot = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(c)+524))
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[19])))
	if 0 < ou {
		goto dZ
	}
	Fn224(m, aW)
	a = m.M
	ap = aW
	goto i
dE:
	or = *(*int32)(unsafe.Add(a, uint32(c)+524))
	if or == 0 {
		ap = aV
		goto i
	}
	os = *(*int32)(unsafe.Add(a, uint32(c)+528))
	m.Env.Free(m, os)
	a = m.M
	ap = aV
	goto i
dZ:
	i5 = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < i5 {
		ap = aW
		goto i
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = i6
	if i6 != 0 {
		ap = aW
		goto i
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ap = aW
	goto i
dX:
	i8 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(c)+524))
	oy = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[19])))
	if 0 < oy {
		goto d0
	}
	Fn224(m, dB)
	a = m.M
	aX = i8
	goto e
dW:
	ow = *(*int32)(unsafe.Add(a, uint32(c)+524))
	if ow == 0 {
		aX = aU
		goto e
	}
	ox = *(*int32)(unsafe.Add(a, uint32(c)+528))
	m.Env.Free(m, ox)
	a = m.M
	aX = aU
	goto e
d0:
	fA = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < fA {
		aX = fA
		goto e
	}
	dC = fA + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = dC
	if dC != 0 {
		aX = dC
		goto e
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
	aX = dC
	goto e
T:
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = fO
	Fn1887(m, c+392)
	a = m.M
	dK = fP
	dL = fQ
	goto aT
dP:
	fO = H + 72
	fP = cM
	fQ = je
	goto T
d1:
	fO = jc
	fP = dI
	fQ = fK
	goto T
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = ji
	dI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if dI != oK {
		goto aW
	}
	dJ = c + 12
	oL = m.G0
	bO = oL - 16
	m.G0 = bO
	fL = 4
	jj = *(*int32)(unsafe.Add(a, uint32(dJ)))
	oM = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	jk = jj << 1
	if uint32(fL) < uint32(jk) {
		goto d2
	}
	fM = fL
d3:
	Fn259(m, bO+fL, jj, oM, fM, 8, 72)
	a = m.M
	oN = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if oN != 1 {
		goto d4
	}
	oO = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	oP = *(*int32)(unsafe.Add(a, uint32(bO)+12))
	Fn257(m, oO, oP)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
dR:
	dH = m.Env.Malloc(m, int32(48))
	a = m.M
	if dH == 0 {
		goto da
	}
	sL = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(dH)+8)) = sL
	sM = *(*int64)(unsafe.Add(a, uint32(c)+520))
	*(*int64)(unsafe.Add(a, uint32(dH))) = sM
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = dH
	*(*int32)(unsafe.Add(a, uint32(c)+648)) = 3
	ji = 1
	fK = fH
	goto aV
aU:
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+652))
	jh = oJ + dF<<4
	sJ = *(*int64)(unsafe.Add(a, uint32(c)+520))
	*(*int64)(unsafe.Add(a, uint32(jh))) = sJ
	sK = *(*int64)(unsafe.Add(a, uint32(c)+528))
	*(*int64)(unsafe.Add(a, uint32(jh)+8)) = sK
	ji = dF + 1
	fK = dF
	goto aV
dS:
	fJ = jg
	goto dT
dU:
	oI = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	*(*int32)(unsafe.Add(a, uint32(dG))) = fJ
	*(*int32)(unsafe.Add(a, uint32(dG)+4)) = oI
	m.G0 = bN + 16
	goto aU
aW:
	fN = 72
	oR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	base.MemoryCopy(m, oR+dI*fN, c+592, fN)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dI + 1
	jl = jd + -72
	if jl != 0 {
		H = H + fN
		jd = jl
		je = fK
		goto dO
	}
	goto d1
d2:
	fM = jk
	goto d3
d4:
	oQ = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = fM
	*(*int32)(unsafe.Add(a, uint32(dJ)+4)) = oQ
	m.G0 = bO + 16
	goto aW
dk:
	fT = jp
	goto dl
dm:
	o1 = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	*(*int32)(unsafe.Add(a, uint32(dM))) = fT
	*(*int32)(unsafe.Add(a, uint32(dM)+4)) = o1
	m.G0 = bP + 16
	goto aI
aM:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto z
c8:
	if 1073741823 < dP {
		goto z
	}
	js = dP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = js
	if js != 0 {
		goto z
	}
	goto aM
aJ:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto x
c7:
	if 1073741823 < d0 {
		goto x
	}
	jx = d0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jx
	if jx != 0 {
		goto x
	}
	goto aJ
aH:
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto v
c5:
	if 1073741823 < d1 {
		goto v
	}
	jC = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jC
	if jC != 0 {
		goto v
	}
	goto aH
c6:
	if 1073741823 < d2 {
		bQ = C
		bR = aq
		goto f
	}
	jE = d2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = jE
	if jE != 0 {
		bQ = C
		bR = aq
		goto f
	}
	f1 = C
	f2 = aq
	goto Q
cX:
	pi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pi
	jL = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = jL
	jM = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jM == jL {
		ad = b
		ar = u
		goto c
	}
	switch jM {
	case 0:
		goto d5
	case 1:
		goto d6
	default:
		ad = b
		ar = u
		goto c
	}
cZ:
	pg = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ph = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[19])))
	if 0 < ph {
		goto d7
	}
	Fn224(m, d3)
	a = m.M
	Q = b
	Y = u
	goto d
cY:
	pe = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if pe == 0 {
		Q = b
		Y = u
		goto d
	}
	pf = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.Env.Free(m, pf)
	a = m.M
	Q = b
	Y = u
	goto d
d7:
	jJ = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < jJ {
		Q = b
		Y = u
		goto d
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = jK
	if jK != 0 {
		Q = b
		Y = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
	Q = b
	Y = u
	goto d
d6:
	pl = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	pm = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[19])))
	if 0 < pm {
		goto d8
	}
	Fn224(m, d4)
	a = m.M
	ad = b
	ar = u
	goto c
d5:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if pj == 0 {
		ad = b
		ar = u
		goto c
	}
	pk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	m.Env.Free(m, pk)
	a = m.M
	ad = b
	ar = u
	goto c
d8:
	jN = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < jN {
		ad = b
		ar = u
		goto c
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = jO
	if jO != 0 {
		ad = b
		ar = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
	ad = b
	ar = u
	goto c
}
