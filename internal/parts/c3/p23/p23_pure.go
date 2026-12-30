//go:build !arm64 && !amd64

package p23

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p22"
	"unsafe"
)

func Fn8068(m *base.Module, l0 int32) int32 {
	a := m.M
	var xE, b, xF, il, xG, xH, xI, im, in, fA, gA, io, ip, iq, ir, is int32
	var it, gB, xJ, xK, xL, xM, gC, iu, gD, iv, xN, iw, gE, xO, ix, xP int32
	var iy, iz, iA, iB, iC, iD, iE, gF, aw, dO, iF, iG, gG, xQ, xR, cI int32
	var fB, b9, xS, xT, iH, iI, xU, iJ, iK, gH, dP, xV, xW, gI, fC, gJ int32
	var gK, fD, fE, gL, gM, fF, gN, xX, xY, iL, iM, fG, xZ, fH, iN, iO int32
	var x0, iP, iQ, gO, fI, iR, x1, iS, iT, gP, gQ, iU, iV, iW, iX, iY int32
	var gR, x2, x3, x4, iZ, i0, dQ, gS, gT, x5, x6, x7, gU, i1, i2, x8 int32
	var i3, x9, dR, dS, i4, i5, i6, i7, i8, ya, i9, yb, yc, yd, ja, dT int32
	var jb, jc, jd, je, ye, yf, gV, yg, yh, yi, jf, jg, jh, ji, jj, jk int32
	var jl, yj, yk, yl, gW, ym, jm, jn, jo, gX, jp, jq, gY, jr, js, jt int32
	var ju, yn, gZ, yo, jv, yp, yq, yr, g0, ys, yt, yu, yv, g1, yw, yx int32
	var jw, yy, yz, yA, yB, yC, yD, yE, yF, yG, yH, yI, yJ, yK, yL, yM int32
	var yN, yO, yP, yQ, yR, yS, yT, yU, yV, ag, g2, yW, yX, cJ, jx, yY int32
	var yZ, y0, jy, jz, g3, y1, y2, cK, jA, y3, y4, y5, jB, jC, g4, y6 int32
	var y7, cL, jD, y8, y9, za, jE, jF, g5, zb, zc, cM, jG, zd, ze, zf int32
	var jH, jI, g6, zg, zh, cN, jJ, zi, zj, zk, jK, jL, g7, zl, zm, cO int32
	var jM, zn, zo, zp, jN, jO, ca, zq, zr, zs, zt, zu, zv, cP, cQ, zw int32
	var zx, zy, zz, zA, g8, jP, cR, zB, zC, zD, jQ, jR, jS, jT, jU, g9 int32
	var zE, zF, zG, a8, jV, jW, fJ, jX, cS, jY, zH, zI, zJ, jZ, j0, cT int32
	var j1, zK, zL, zM, j2, j3, j4, j5, zN, j6, cb, j7, zO, j8, cU, j9 int32
	var zP, zQ, zR, ka, kb, kc, kd, ke, zS, a9, kf, kg, fK, kh, cV, ki int32
	var zT, zU, zV, kj, kk, cW, kl, zW, zX, zY, km, kn, ko, kp, kq, zZ int32
	var z0, cc, kr, z1, ks, cX, kt, z2, z3, z4, ku, kv, kw, kx, ky, z5 int32
	var z6, cd, kz, z7, kA, cY, kB, z8, z9, Aa, kC, kD, kE, kF, kG, Ab int32
	var Ac, ce, kH, Ad, kI, cZ, kJ, Ae, Af, Ag, kK, kL, kM, kN, ha, Ah int32
	var Ai, Aj, ba, kO, kP, fL, kQ, c0, kR, Ak, Al, Am, kS, kT, c1, kU int32
	var An, Ao, Ap, kV, kW, kX, kY, kZ, Aq, Ar, cf, k0, As, k1, c2, k2 int32
	var At, Au, Av, k3, k4, k5, k6, hb, Aw, Ax, c3, k7, Ay, Az, AA, k8 int32
	var k9, fM, AB, AC, c4, la, AD, AE, AF, lb, lc, ld, AG, AH, cg, le int32
	var AI, lf, c5, lg, AJ, AK, AL, lh, li, lj, lk, ll, AM, AN, ch, lm int32
	var AO, ln, c6, lo, AP, AQ, AR, lp, lq, lr, ls, lt, AS, AT, ci, lu int32
	var AU, lv, c7, lw, AV, AW, AX, lx, ly, lz, lA, fN, AY, AZ, A0, A1 int32
	var ax, hc, lB, lC, c8, lD, c9, lE, A2, A3, A4, lF, lG, da, lH, A5 int32
	var A6, A7, lI, lJ, db, lK, A8, A9, Ba, lL, lM, lN, lO, lP, Bb, Bc int32
	var cj, lQ, Bd, lR, dc, lS, Be, Bf, Bg, lT, lU, lV, lW, fO, Bh, Bi int32
	var Bj, ab, fP, lX, lY, lZ, bR, l1, dd, l2, Bk, Bl, Bm, l3, l4, de int32
	var l5, Bn, Bo, Bp, l6, l7, df, l8, Bq, Br, Bs, l9, ma, dg, mb, Bt int32
	var Bu, Bv, mc, md, me, mf, mg, hd, Bw, mh, Bx, d, bS, mi, mj, By int32
	var Bz, BA, BB, BC, BD, mk, BE, BF, ml, mm, mn, mo, BG, BH, BI, mp int32
	var BJ, BK, BL, BM, mq, mr, BN, BO, ms, mt, mu, BP, BQ, mv, he, bu int32
	var H, mw, mx, BR, BS, BT, my, mz, BU, BV, BW, mA, mB, BX, BY, BZ int32
	var mC, mD, B0, B1, B2, mE, mF, B3, B4, B5, mG, mH, B6, B7, B8, fQ int32
	var dU, B9, Ca, Cb, Cc, bb, Cd, Ce, hf, mI, dV, Cf, Cg, Ch, mJ, Ci int32
	var Cj, mK, mL, mM, mN, dW, aM, mO, mP, Ck, Cl, Cm, mQ, mR, Cn, Co int32
	var Cp, fR, dX, Cq, Cr, Cs, Ct, bv, Cu, dY, Cv, Cw, Cx, mS, Cy, Cz int32
	var mT, mU, mV, mW, dZ, aN, mX, mY, CA, CB, CC, mZ, m0, CD, CE, CF int32
	var fS, d0, CG, CH, CI, CJ, bc, CK, CL, hg, m1, d1, CM, CN, CO, m2 int32
	var CP, CQ, m3, m4, m5, m6, fT, bT, m7, m8, CR, CS, CT, fU, d2, CU int32
	var CV, CW, CX, ck, CY, d3, m9, CZ, C0, cl, na, nb, C1, C2, C3, nc int32
	var C4, C5, nd, ne, nf, ng, an, z, nh, ni, C6, C7, C8, nj, nk, C9 int32
	var Da, Db, nl, nm, Dc, Dd, De, nn, no, Df, Dg, Dh, np, nq, Di, Dj int32
	var Dk, nr, ns, Dl, Dm, Dn, nt, nu, Do, Dp, Dq, nv, nw, Dr, Ds, Dt int32
	var nx, ny, Du, Dv, Dw, nz, nA, Dx, Dy, Dz, nB, nC, DA, DB, DC, fV int32
	var d4, DD, DE, DF, DG, bd, DH, DI, hh, nD, d5, DJ, DK, DL, nE, DM int32
	var DN, nF, nG, nH, nI, hi, ah, nJ, nK, DO, DP, DQ, nL, nM, DR, DS int32
	var DT, nN, nO, DU, DV, DW, nP, nQ, DX, DY, DZ, nR, nS, D0, D1, D2 int32
	var nT, nU, D3, D4, D5, nV, nW, D6, D7, D8, nX, nY, D9, Ea, Eb, fW int32
	var d6, Ec, Ed, Ee, Ef, be, Eg, Eh, hj, nZ, d7, Ei, Ej, Ek, n0, El int32
	var Em, n1, n2, n3, n4, d8, aO, n5, n6, En, Eo, Ep, n7, n8, Eq, Er int32
	var Es, fX, d9, Et, Eu, Ev, Ew, bw, Ex, ea, Ey, Ez, EA, n9, EB, EC int32
	var oa, ob, oc, od, hk, aP, oe, of, ED, EE, EF, og, oh, EG, EH, EI int32
	var oi, oj, EJ, EK, EL, ok, ol, EM, EN, EO, hl, eb, EP, EQ, ER, ES int32
	var bx, ET, ec, EU, EV, EW, om, EX, EY, on, oo, op, oq, or, EZ, E0 int32
	var E1, cm, E2, os, ot, E3, E4, E5, ou, ov, ow, ox, E6, E7, dh, oy int32
	var oz, U, oA, oB, oC, oD, ao, hm, oE, oF, aQ, fY, oG, oH, E8, ay int32
	var ap, aq, ar, as, oI, E9, Fa, oJ, oK, Fb, Fc, oL, oM, oN, Fd, Fe int32
	var oO, hn, Ff, Fg, cn, Fh, oP, oQ, Fi, Fj, Fk, oR, oS, oT, oU, oV int32
	var oW, oX, oY, Fl, Fm, di, V, oZ, o0, o1, o2, fZ, at, o3, o4, o5 int32
	var aR, ho, o6, o7, Fn, az, o8, o9, Fo, Fp, pa, pb, Fq, Fr, pc, pd int32
	var pe, Fs, Ft, pf, hp, Fu, Fv, co, Fw, pg, ph, Fx, Fy, Fz, pi, pj int32
	var pk, pl, pm, pn, po, pp, FA, FB, dj, pq, pr, W, ps, pt, pu, pv int32
	var A, hq, pw, px, E, py, pz, FC, r, pA, FD, FE, pB, pC, pD, G int32
	var FF, FG, pE, pF, pG, FH, FI, pH, hr, by, I, pI, FJ, FK, FL, pJ int32
	var FM, FN, FO, pK, FP, FQ, FR, pL, FS, FT, FU, pM, FV, FW, FX, pN int32
	var FY, FZ, F0, ed, pO, F1, F2, F3, F4, aS, F5, F6, F7, hs, pP, ee int32
	var F8, F9, Ga, pQ, Gb, Gc, pR, pS, pT, pU, ef, aT, pV, pW, pX, Gd int32
	var Ge, Gf, pY, pZ, Gg, Gh, Gi, ht, eg, Gj, Gk, Gl, Gm, bz, Gn, eh int32
	var Go, Gp, Gq, p0, Gr, Gs, p1, p2, p3, Gt, Gu, bU, Gv, p4, p5, p6 int32
	var Gw, Gx, Gy, p7, p8, p9, qa, qb, qc, qd, qe, Gz, GA, dk, X, qf int32
	var qg, qh, Y, qi, qj, qk, dl, au, ql, qm, qn, GB, ac, hu, GC, GD int32
	var qo, qp, qq, bf, aI, qr, GE, GF, GG, qs, GH, GI, GJ, qt, GK, GL int32
	var GM, qu, GN, GO, GP, qv, GQ, GR, GS, ei, hv, GT, GU, GV, GW, aU int32
	var GX, GY, GZ, hw, qw, ej, G2, G4, G9, qx, Ha, Hb, qy, qz, qA, Hc int32
	var Hd, bV, f0, f1, f2, f3, f4, qB, He, qC, qD, qE, qF, Hf, Hg, Hh int32
	var qG, qH, qI, qJ, qK, qL, qM, qN, Hi, Hj, dm, Hk, dn, qO, qP, hx int32
	var qQ, Hl, Hm, Hn, qR, qS, Ho, Hp, cp, Hq, Hr, do, dp, qT, qU, qV int32
	var qW, qX, hy, qY, Hs, Ht, Hu, qZ, q0, Hv, Hw, cq, Hx, Hy, dq, dr int32
	var q1, q2, q3, q4, q5, hz, q6, Hz, HA, HB, q7, q8, HC, HD, cr, HE int32
	var HF, ds, dt, q9, ra, rb, rc, rd, hA, re, HG, HH, HI, rf, rg, HJ int32
	var HK, du, ad, rh, ri, rj, f5, ae, rk, rl, hB, aA, rm, rn, HL, D int32
	var ro, HM, HN, rp, rq, bA, rr, rs, rt, HO, HP, HQ, HR, HS, HT, ru int32
	var HU, HV, rv, rw, rx, ry, J, rz, cs, rA, HW, HX, HY, rB, rC, HZ int32
	var H0, H1, rD, rE, H2, H3, H4, rF, rG, H5, H6, H7, rH, rI, H8, H9 int32
	var Ia, rJ, rK, Ib, Ic, Id, ek, hC, Ie, If, Ig, Ih, bg, Ii, Ij, hD int32
	var rL, el, Ik, Il, Im, rM, In, Io, rN, rO, rP, rQ, aV, rR, hE, rS int32
	var Ip, Iq, Ir, rT, rU, Is, It, Iu, hF, em, Iv, Iw, Ix, Iy, bB, Iz int32
	var en, IA, IB, IC, rV, ID, IE, rW, rX, rY, rZ, aW, r0, hG, r1, IF int32
	var IG, IH, r2, r3, II, IJ, IK, eo, IL, r4, IM, IN, IO, bC, IP, ep int32
	var IQ, IR, IS, r5, IT, IU, r6, r7, r8, r9, ai, sa, eq, sb, IV, IW int32
	var IX, sc, sd, IY, IZ, I0, se, sf, I1, I2, I3, sg, sh, I4, I5, I6 int32
	var hH, er, I7, I8, I9, Ja, bD, Jb, es, Jc, Jd, Je, si, Jf, Jg, sj int32
	var sk, sl, sm, Jh, Ji, ct, Jj, sn, so, Jk, Jl, Jm, sp, sq, sr, ss int32
	var st, su, sv, sw, Jn, Jo, Z, sx, hI, av, hJ, sy, sz, sA, aX, sB int32
	var sC, Jp, aB, sD, Jq, Jr, sE, sF, et, aY, sG, sH, Js, Jt, Ju, sI int32
	var sJ, Jv, Jw, Jx, f6, eu, Jy, Jz, JA, JB, bh, JC, JD, hK, sK, ev int32
	var JE, JF, JG, sL, JH, JI, sM, sN, sO, sP, sQ, JJ, JK, cu, JL, sR int32
	var sS, JM, JN, JO, sT, sU, sV, sW, sX, sY, sZ, s0, JP, JQ, aa, s1 int32
	var aC, s2, s3, s4, s5, bi, s6, s7, JR, aJ, s8, s9, JS, JT, ta, tb int32
	var hL, bE, tc, td, JU, JV, JW, te, tf, JX, JY, JZ, f7, ew, J0, J1 int32
	var J2, J3, bF, J4, ex, J5, J6, J7, tg, J8, J9, th, ti, tj, tk, Ka int32
	var Kb, cv, Kc, tl, Kd, Ke, Kf, tm, tn, to, tp, tq, tr, ts, tt, bj int32
	var tu, tv, tw, Kg, Kh, Ki, tx, ty, Kj, Kk, Kl, hM, ey, Km, Kn, Ko int32
	var Kp, bW, tz, Kq, ez, hN, tA, Kr, Ks, Kt, tB, tC, Ku, Kv, dv, af int32
	var tD, tE, tF, f8, h, tG, tH, i, f9, tI, tJ, Kw, c, Kx, Ky, tK int32
	var tL, Kz, KA, tM, tN, tO, KB, KC, tP, tQ, KD, KE, tR, tS, tT, KF int32
	var KG, tU, hO, F, bk, tV, KH, KI, KJ, tW, KK, KL, KM, tX, KN, KO int32
	var KP, tY, KQ, KR, KS, tZ, KT, KU, KV, t0, KW, KX, KY, t1, KZ, K0 int32
	var K1, t2, K2, K3, K4, t3, K5, K6, K7, eA, hP, K8, K9, La, Lb, bl int32
	var Lc, Ld, hQ, t4, eB, Le, Lf, Lg, t5, Lh, Li, t6, t7, t8, t9, ua int32
	var bG, ub, uc, Lj, Lk, Ll, ud, ue, Lm, Ln, Lo, ga, eC, Lp, Lq, Lr int32
	var Ls, bH, Lt, eD, Lu, Lv, Lw, uf, Lx, Ly, ug, uh, ui, uj, aj, eE int32
	var uk, Lz, LA, LB, ul, LC, LD, LE, um, LF, LG, LH, un, LI, LJ, LK int32
	var eF, LL, uo, LM, LN, LO, bI, LP, eG, LQ, LR, LS, up, LT, LU, uq int32
	var ur, us, ut, eH, uu, LV, LW, cw, uv, uw, ux, uy, uz, uA, bX, uB int32
	var LX, LY, LZ, eI, L0, uC, L3, L5, L7, cx, Ma, eJ, cy, uD, uE, uF int32
	var uG, Mb, Mc, Md, uH, Me, Mf, uI, uJ, uK, uL, hR, aZ, uM, uN, Mg int32
	var Mh, Mi, uO, uP, Mj, Mk, Ml, uQ, uR, Mm, Mn, Mo, uS, uT, Mp, Mq int32
	var Mr, hS, eK, Ms, Mt, Mu, Mv, bJ, Mw, eL, Mx, My, Mz, uU, MA, MB int32
	var uV, uW, uX, uY, hT, aD, uZ, u0, MC, MD, ME, u1, u2, MF, MG, MH int32
	var u3, u4, MI, MJ, MK, u5, u6, ML, MM, MN, u7, u8, MO, MP, MQ, u9 int32
	var va, MR, MS, MT, hU, eM, MU, MV, MW, MX, bK, MY, eN, MZ, M0, M1 int32
	var vb, M2, M3, vc, vd, ve, vf, hV, aK, vg, vh, M4, M5, M6, vi, vj int32
	var M7, M8, M9, vk, vl, Na, Nb, Nc, vm, vn, Nd, Ne, Nf, vo, vp, Ng int32
	var Nh, Ni, hW, eO, Nj, Nk, Nl, Nm, bL, Nn, eP, No, Np, Nq, vq, Nr int32
	var Ns, vr, vs, vt, vu, hX, bM, vv, vw, Nt, Nu, Nv, vx, vy, Nw, Nx int32
	var Ny, gb, eQ, Nz, NA, NB, NC, bN, ND, eR, NE, NF, NG, vz, NH, NI int32
	var vA, vB, vC, vD, gc, bm, vE, vF, NJ, NK, NL, vG, vH, NM, NN, NO int32
	var vI, vJ, NP, NQ, NR, hY, eS, NS, NT, NU, NV, bY, NW, eT, cz, vK int32
	var vL, NX, NY, NZ, vM, N0, N1, vN, vO, vP, vQ, gd, bn, vR, vS, N2 int32
	var N3, N4, vT, vU, N5, N6, N7, vV, vW, N8, N9, Oa, hZ, eU, Ob, Oc int32
	var Od, Oe, bZ, Of, eV, cA, vX, vY, Og, Oh, Oi, vZ, Oj, Ok, v0, v1 int32
	var v2, v3, h0, aL, v4, v5, Ol, Om, On, v6, v7, Oo, Op, Oq, v8, v9 int32
	var Or, Os, Ot, wa, wb, Ou, Ov, Ow, wc, wd, Ox, Oy, Oz, ge, eW, OA int32
	var OB, OC, OD, bO, OE, eX, OF, OG, OH, we, OI, OJ, wf, wg, wh, wi int32
	var wj, OK, OL, cB, OM, wk, wl, ON, OO, OP, wm, wn, wo, wp, wq, wr int32
	var ws, wt, dw, wu, wv, OQ, OR, OS, ww, wx, wy, wz, dx, gf, wA, wB int32
	var wC, gg, h1, dy, cC, eY, h2, bo, wD, wE, h3, h4, h5, h6, wF, wG int32
	var wH, gh, gi, gj, wI, h7, h8, h9, b0, b1, b2, wJ, wK, wL, wM, wN int32
	var eZ, e0, a0, a1, a2, K, L, N, O, P, wO, ia, wP, wQ, dz, dA int32
	var dB, wR, e1, e2, e3, wS, wT, wU, wV, wW, wX, wY, bp, bq, br, bs int32
	var bt, wZ, e4, e5, e6, e7, e8, w0, w1, w2, w3, w4, w5, e9, bP, dC int32
	var dD, dE, dF, ib, w6, dG, dH, dI, w7, w8, w9, xa, xb, xc, xd, gk int32
	var gl, gm, gn, ic, aE, aF, aG, aH, id, Q, R, S, T, dJ, dK, dL int32
	var dM, dN, xe, B, C, ak, al, am, gp, gq, gr, gs, a3, a4, a5, a6 int32
	var a7, xf, j, k, l, n, o, p, q, xg, xh, ie, s, t, u, v int32
	var w, x, y, xi, xj, fa, fb, fc, fd, fe, ff, b3, b4, b5, b6, b7 int32
	var b8, xk, xl, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs int32
	var ft, xm, xn, fu, fv, fw, fx, fy, fz, gt, gu, gv, gw, gx, gy, xo int32
	var xp, cD, cE, cF, cG, cH, xq, xr, xs, xt, xu, OT, OU, OV, ig, ih int32
	var xv, xw, xx, xy, f, e, g, OW, xz, OX, OY, ii, xA, gz, OZ, xB int32
	var xC, O0, O1, O2, O3, bQ, O4, O5, xD, ij, ik int32
	var O6, O7, O8, O9 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = xN, Cd, Cu, CK, CY, DH, Eg, Ex, ET, E2, Fh, Fw, F5, F6, Gn, Gv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = GX, GY, He, Ii, Iz, IP, Jb, Jj, JC, JL, J4, Kc, Kq, Lc, Lt, LP
	_, _, _, _, _, _, _, _, _ = Ma, Mw, MY, Nn, ND, NW, Of, OE, OM
	xE = m.G0
	b = xE - 256
	m.G0 = b
	xF = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[0])))
	if il == 0 {
		goto du
	}
	if il != l0 {
		goto dv
	}
	ij = 0
	ik = b
aB:
	m.G0 = ik + 256
	return ij
du:
	im = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < im {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = im + 1
dw:
	in = m.G1
	*(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[0]))) = l0
	fA = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[1]))) = fA
	gA = 0
	if fA != 0 {
		goto dx
	}
	f = gA
	e = b
	g = 1
a:
	OW = m.G1
	xz = *(*int32)(unsafe.Add(a, uint32(OW)+uint32(_consts[0])))
	if xz == 0 {
		goto dy
	}
	OX = m.G1
	OY = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[1])))
	if f^1|base.B2i32(OY == 0) != 0 {
		gz = xz
		goto dz
	}
	ii = m.G1
	Fn8105(m, ii+19633, g, ii+1715)
	a = m.M
	xA = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[0])))
	if xA == 0 {
		bQ = e
		goto p
	}
	gz = xA
dz:
	OZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[0]))) = 0
	xB = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < xB {
		bQ = e
		goto p
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = xC
	if xC != 0 {
		bQ = e
		goto p
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
	bQ = e
p:
	O4 = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(O4)+uint32(_consts[0])))
	if O5 != 0 {
		goto dA
	}
	xD = -1
dB:
	ij = xD
	ik = bQ
	goto aB
dv:
	xG = m.G1
	xH = m.G6
	xI = *(*int32)(unsafe.Add(a, uint32(xH)))
	m.Env.PyErr_SetString(m, xI, xG+100899)
	a = m.M
	ij = -1
	ik = b
	goto aB
dx:
	io = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < io {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = io + 1
dC:
	ip = m.G1
	iq = m.Env.PyImport_AddModuleRef(m, ip+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[2]))) = iq
	if iq == 0 {
		f = gA
		e = b
		g = 1
		goto a
	}
	ir = m.G1
	is = m.Env.PyImport_AddModuleRef(m, ir+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[3]))) = is
	if is == 0 {
		f = gA
		e = b
		g = 1
		goto a
	}
	it = 0
	gB = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[0])))
	xK = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[2])))
	xL = m.Env.PyObject_SetAttrString(m, xJ, gB+84169, xK)
	a = m.M
	if !(it <= xL) {
		f = it
		e = b
		g = 1
		goto a
	}
	xM = m.G7
	gC = *(*int32)(unsafe.Add(a, uint32(xM)))
	if gC&-65536 == 51314688 {
		goto dD
	}
	iu = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(gC) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(gC)>>(uint(iu)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	gD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gD + 19638
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gD + 46433
	iv = b + 48
	xN = m.Env.PyOS_snprintf(m, iv, int32(200), gD+68343, b+iu)
	a = m.M
	iw = 1
	gE = 0
	xO = m.Env.PyErr_WarnEx(m, gE, iv, iw)
	a = m.M
	if xO < gE {
		f = gE
		e = b
		g = iw
		goto a
	}
dD:
	ix = 0
	xP = m.G1
	iy = m.Env.PyTuple_New(m, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[4]))) = iy
	if iy == 0 {
		f = ix
		e = b
		g = 1
		goto a
	}
	iz = 0
	iA = m.G1
	iB = m.Env.PyBytes_FromStringAndSize(m, iA+104833, iz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[5]))) = iB
	if iB == 0 {
		f = iz
		e = b
		g = 1
		goto a
	}
	iC = 0
	iD = m.G1
	iE = m.Env.PyUnicode_FromStringAndSize(m, iD+104833, iC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[6]))) = iE
	if iE == 0 {
		f = iC
		e = b
		g = 1
		goto a
	}
	gF = 0
	aw = m.Env.PyBytes_FromStringAndSize(m, gF, int32(7420))
	a = m.M
	if aw == gF {
		f = gF
		e = b
		g = 1
		goto a
	}
	dO = aw + 16
	iF = 0
	iG = iF
	gG = iF
dE:
	xQ = m.G1
	xR = int32(*(*uint8)(unsafe.Add(a, uint32(xQ+468160+gG))))
	cI = iG
	fB = xR | 65280
	b9 = gG + 1
dF:
	if fB&1 == 0 {
		goto dG
	}
	xS = m.G1
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(xS+468160+b9))))
	*(*uint8)(unsafe.Add(a, uint32(dO+cI))) = uint8(xT)
	iH = 1
	fD = cI + iH
	fE = b9 + iH
dH:
	if 7420 <= uint32(fD) {
		goto dI
	}
	if fB&512 == 0 {
		iG = fD
		gG = fE
		goto dE
	}
	cI = fD
	fB = int32(uint32(fB) >> 1)
	b9 = fE
	goto dF
dI:
	if fE != 4942 {
		goto dJ
	}
	gL = 0
	gM = gL
	fF = gL
	gN = gL
dK:
	xX = m.G1
	xY = int32(*(*uint8)(unsafe.Add(a, uint32(xX+466432+fF))))
	iL = xY & 127
	iM = 0
	fG = m.Env.PyUnicode_DecodeUTF8(m, dO+gM, iL, iM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fG
	if fG == iM {
		fH = fG
		goto aC
	}
	if uint32(gN) < 77 {
		fH = fG
		goto aC
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	xZ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fH = xZ
aC:
	if fH != 0 {
		goto dL
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iN {
		goto F
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iO
	if iO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
F:
	f = 0
	e = b
	g = 1
	goto a
dG:
	iI = b9 + 2
	xU = m.G1
	iJ = xU + 468160 + b9
	iK = int32(*(*int8)(unsafe.Add(a, uint32(iJ))))
	gH = iK & 255
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(iJ+1))))
	if iK <= -1 {
		goto dM
	}
	gI = iI
	fC = dP
	gJ = gH
aD:
	gK = fC + 3
	if gK == 0 {
		goto dN
	}
	base.MemoryCopy(m, dO+cI, dO+(cI-(gJ+fC))+-3, gK)
dN:
	fD = gK + cI
	fE = gI
	goto dH
dM:
	if !(base.I32_extend8_s(dP) < 0) {
		gI = iI
		fC = dP & 31
		gJ = dP<<2&384 + gH
		goto aD
	}
	xV = m.G1
	xW = int32(*(*uint8)(unsafe.Add(a, uint32(xV+468160+b9+2))))
	gI = b9 + 3
	fC = xW
	gJ = dP<<7&16256 + gH
	goto aD
aE:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	f = xx
	e = b
	g = xy
	goto a
dJ:
	OT = m.G1
	OU = m.G6
	OV = *(*int32)(unsafe.Add(a, uint32(OU)))
	m.Env.PyErr_SetString(m, OV, OT+67512)
	a = m.M
	ig = 1
	ih = 0
	xv = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < xv {
		f = ih
		e = b
		g = ig
		goto a
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = xw
	if xw != 0 {
		f = ih
		e = b
		g = ig
		goto a
	}
	xx = ih
	xy = ig
	goto aE
dO:
	gO = iP
	fI = -156
dP:
	iR = m.G1
	x1 = int32(*(*uint16)(unsafe.Add(a, uint32(iR+468000+fI+156))))
	iS = x1 & 511
	iT = m.Env.PyBytes_FromStringAndSize(m, dO+gO, iS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iR+941972+fI+2212))) = iT
	if iT != 0 {
		goto dQ
	}
	gP = 1
	gQ = 0
	iU = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iU {
		f = gQ
		e = b
		g = gP
		goto a
	}
	iV = iU + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iV
	if iV == 0 {
		xx = gQ
		xy = gP
		goto aE
	}
	f = gQ
	e = b
	g = gP
	goto a
dL:
	x0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(x0+941972+fF+488))) = fH
	iP = gM + iL
	iQ = gN + 1
	if iQ != 392 {
		gM = iP
		fF = fF + 4
		gN = iQ
		goto dK
	}
	goto dO
dR:
	iX = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < iX {
		goto aF
	}
	iY = iX + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = iY
	if iY != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aF:
	gR = 488
dS:
	x2 = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(x2+941972+gR)))
	x4 = m.Env.PyObject_Hash(m, x3)
	a = m.M
	if x4 == -1 {
		goto F
	}
	iZ = gR + 4
	if iZ != 2212 {
		gR = iZ
		goto dS
	}
	i0 = m.G1
	dQ = 0
	gS = i0 + 944184
	gT = i0 + 473094
dT:
	if 8 < uint32(dQ) {
		goto dU
	}
	x5 = m.G1
	x6 = int32(*(*int8)(unsafe.Add(a, uint32(x5+473103+dQ))))
	gU = x6
aG:
	i1 = m.Env.PyLong_FromLong(m, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gS))) = i1
	if i1 == 0 {
		goto F
	}
	i2 = dQ + 1
	if i2 != 17 {
		dQ = i2
		gS = gS + 4
		gT = gT + 2
		goto dT
	}
	x8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if x8 != 0 {
		goto c
	}
	i3 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if i3 == 0 {
		goto G
	}
	x9 = m.G1
	dR = m.Env.PyUnicode_FromStringAndSize(m, x9+94257, int32(9))
	a = m.M
	if dR == 0 {
		goto G
	}
	dS = m.Env.PyObject_GetItem(m, i3, dR)
	a = m.M
	i4 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < i4 {
		goto aH
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = i5
	if i5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aH:
	if dS == 0 {
		goto G
	}
	i6 = m.Env.PyObject_IsTrue(m, dS)
	a = m.M
	i7 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < i7 {
		goto aI
	}
	i8 = i7 + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = i8
	if i8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
aI:
	if i6 == -1 {
		goto G
	}
	ya = m.G1
	*(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[7]))) = i6
dV:
	yd = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = yd
	ja = 1
	dT = m.Env.PyTuple_Pack(m, ja, b)
	a = m.M
	if dT == 0 {
		goto dW
	}
	jb = m.G1
	jc = Fn8069(m, 0, jb+799824, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[8]))) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < jd {
		gV = jc
		goto dX
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = je
	if je != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
dY:
	ye = m.G1
	yf = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[8])))
	gV = yf
dX:
	if gV != 0 {
		jf = gV
		goto aJ
	}
dW:
	yg = m.Env.PyErr_Occurred(m)
	a = m.M
	if yg == 0 {
		goto dZ
	}
	f = ja
	e = b
	g = 1
	goto a
dQ:
	iW = fI + 4
	if iW != 0 {
		gO = gO + iS
		fI = iW
		goto dP
	}
	goto dR
dU:
	if dQ == 16 {
		gU = 65536
		goto aG
	}
	x7 = int32(*(*int16)(unsafe.Add(a, uint32(gT))))
	gU = x7
	goto aG
c:
	xu = 1
	f = xu
	e = b
	g = xu
	goto a
G:
	i9 = 1
	yb = m.G1
	*(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[7]))) = i9
	yc = m.Env.PyErr_Occurred(m)
	a = m.M
	if yc == 0 {
		goto dV
	}
	f = i9
	e = b
	g = 1
	goto a
aJ:
	jg = m.G1
	jh = 0
	ji = Fn8069(m, jf, jg+799912, jh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[9]))) = ji
	if ji == jh {
		goto d0
	}
	jj = m.G1
	jk = 0
	jl = Fn8069(m, jk, jj+799932, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[10]))) = jl
	if jl != 0 {
		goto d1
	}
d0:
	yj = m.Env.PyErr_Occurred(m)
	a = m.M
	if yj != 0 {
		goto c
	}
d1:
	yk = m.Env.PyErr_Occurred(m)
	a = m.M
	if yk != 0 {
		goto c
	}
	yl = m.Env.PyErr_Occurred(m)
	a = m.M
	if yl != 0 {
		goto c
	}
	gW = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[8])))
	jm = 0
	jn = Fn8069(m, ym, gW+800512, jm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[11]))) = jn
	if jn == jm {
		goto L
	}
	jo = m.G1
	gX = 0
	jp = Fn8069(m, gX, jo+800532, gX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[12]))) = jp
	if jp == gX {
		goto L
	}
	jq = m.G1
	gY = 0
	jr = Fn8069(m, gY, jq+800552, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[13]))) = jr
	if jr == gY {
		goto L
	}
	js = m.G1
	jt = 0
	ju = Fn8069(m, jt, js+800572, jt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[14]))) = ju
	if ju != 0 {
		goto d2
	}
L:
	yn = m.Env.PyErr_Occurred(m)
	a = m.M
	if yn != 0 {
		goto c
	}
d2:
	gZ = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[8])))
	jv = Fn8069(m, yo, gZ+801280, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[15]))) = jv
	if jv != 0 {
		goto d3
	}
	yp = m.Env.PyErr_Occurred(m)
	a = m.M
	if yp != 0 {
		goto c
	}
d3:
	yq = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[16])))
	if yr == 0 {
		goto d4
	}
	g0 = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[0])))
	yt = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[17])))
	yu = *(*int32)(unsafe.Add(a, uint32(g0)+uint32(_consts[18])))
	yv = m.Env.PyObject_SetAttr(m, ys, yt, yu)
	a = m.M
	if yv < 0 {
		goto c
	}
d4:
	g1 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if g1 == 0 {
		goto c
	}
	yw = m.G1
	yx = m.Env.PyDict_GetItemString(m, g1, yw+19638)
	a = m.M
	if yx != 0 {
		goto d5
	}
	jw = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[0])))
	yz = m.Env.PyDict_SetItemString(m, g1, jw+19638, yy)
	a = m.M
	if yz < 0 {
		goto c
	}
d5:
	yA = Fn8070(m)
	a = m.M
	if yA < 0 {
		goto c
	}
	yB = Fn8071(m)
	a = m.M
	if yB < 0 {
		goto c
	}
	yC = Fn8072(m)
	a = m.M
	if yC < 0 {
		goto c
	}
	yD = Fn8073(m)
	a = m.M
	if yD < 0 {
		goto c
	}
	yE = Fn8074(m)
	a = m.M
	if yE < 0 {
		goto c
	}
	yF = Fn8075(m)
	a = m.M
	if yF < 0 {
		goto c
	}
	yG = Fn8076(m)
	a = m.M
	if yG < 0 {
		goto c
	}
	yH = Fn8077(m)
	a = m.M
	if yH < 0 {
		goto c
	}
	yI = Fn8078(m)
	a = m.M
	if yI < 0 {
		goto c
	}
	yJ = Fn8079(m)
	a = m.M
	if yJ < 0 {
		goto c
	}
	yK = Fn8080(m)
	a = m.M
	if yK < 0 {
		goto c
	}
	yL = Fn8081(m)
	a = m.M
	if yL < 0 {
		goto c
	}
	yM = Fn8082(m)
	a = m.M
	if yM < 0 {
		goto c
	}
	yN = Fn8083(m)
	a = m.M
	if yN < 0 {
		goto c
	}
	yO = Fn8084(m)
	a = m.M
	if yO < 0 {
		goto c
	}
	yP = Fn8085(m)
	a = m.M
	if yP < 0 {
		goto c
	}
	yQ = Fn8086(m)
	a = m.M
	if yQ < 0 {
		goto c
	}
	yR = Fn8087(m)
	a = m.M
	if yR < 0 {
		goto c
	}
	yS = Fn8088(m)
	a = m.M
	if yS < 0 {
		goto c
	}
	yT = Fn8089(m)
	a = m.M
	if yT < 0 {
		goto c
	}
	yU = Fn8090(m)
	a = m.M
	if yU < 0 {
		goto c
	}
	yV = Fn8091(m)
	a = m.M
	if yV < 0 {
		goto c
	}
	ag = 1
	g2 = 0
	yW = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[19])))
	cJ = Fn8092(m, yX, g2, g2)
	a = m.M
	if cJ != 0 {
		goto d6
	}
	f = ag
	e = b
	g = 3
	goto a
dZ:
	yh = m.G1
	yi = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[8])))
	jf = yi
	goto aJ
d6:
	jx = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[1])))
	yZ = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[19])))
	y0 = m.Env.PyDict_SetItem(m, yY, yZ, cJ)
	a = m.M
	if 0 <= y0 {
		goto d7
	}
	ak = cJ
	al = 3
	am = g2
h:
	gp = ak
	gq = al
	gr = am
	gs = 0
M:
	a3 = gp
	a4 = gq
	a5 = gr
	a6 = gs
	a7 = 0
l:
	xf = 0
	j = a3
	k = a4
	l = xf
	n = xf
	o = a5
	p = a6
	q = a7
b:
	xg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < xg {
		goto aK
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = xh
	if xh != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aK:
	ie = 0
	if l == ie {
		fa = k
		fb = ie
		fc = n
		fd = o
		fe = p
		ff = q
		goto N
	}
	s = k
	t = ie
	u = l
	v = n
	w = o
	x = p
	y = q
e:
	xi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < xi {
		fa = s
		fb = t
		fc = v
		fd = w
		fe = x
		ff = y
		goto N
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = xj
	if xj != 0 {
		fa = s
		fb = t
		fc = v
		fd = w
		fe = x
		ff = y
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	fa = s
	fb = t
	fc = v
	fd = w
	fe = x
	ff = y
N:
	if fc == 0 {
		fg = ag
		fh = b
		fi = fa
		fj = fb
		fk = fd
		fl = fe
		fm = ff
		goto O
	}
	b3 = fa
	b4 = fb
	b5 = fc
	b6 = fd
	b7 = fe
	b8 = ff
z:
	xk = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < xk {
		fg = ag
		fh = b
		fi = b3
		fj = b4
		fk = b6
		fl = b7
		fm = b8
		goto O
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = xl
	if xl != 0 {
		fg = ag
		fh = b
		fi = b3
		fj = b4
		fk = b6
		fl = b7
		fm = b8
		goto O
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	fg = ag
	fh = b
	fi = b3
	fj = b4
	fk = b6
	fl = b7
	fm = b8
O:
	if fm == 0 {
		fu = fg
		fv = fh
		fw = fi
		fx = fj
		fy = fk
		fz = fl
		goto P
	}
	fn = fg
	fo = fh
	fp = fi
	fq = fj
	fr = fk
	fs = fl
	ft = fm
aL:
	xm = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < xm {
		fu = fn
		fv = fo
		fw = fp
		fx = fq
		fy = fr
		fz = fs
		goto P
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = xn
	if xn != 0 {
		fu = fn
		fv = fo
		fw = fp
		fx = fq
		fy = fr
		fz = fs
		goto P
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
	fu = fn
	fv = fo
	fw = fp
	fx = fq
	fy = fr
	fz = fs
P:
	if fz == 0 {
		cD = fu
		cE = fv
		cF = fw
		cG = fx
		cH = fy
		goto Q
	}
	gt = fu
	gu = fv
	gv = fw
	gw = fx
	gx = fy
	gy = fz
d8:
	xo = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < xo {
		cD = gt
		cE = gu
		cF = gv
		cG = gw
		cH = gx
		goto Q
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = xp
	if xp != 0 {
		cD = gt
		cE = gu
		cF = gv
		cG = gw
		cH = gx
		goto Q
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
	cD = gt
	cE = gu
	cF = gv
	cG = gw
	cH = gx
Q:
	if cH == 0 {
		goto R
	}
	xq = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < xq {
		goto R
	}
	xr = xq + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = xr
	if xr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
R:
	if cG == 0 {
		f = cD
		e = cE
		g = cF
		goto a
	}
	xs = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < xs {
		f = cD
		e = cE
		g = cF
		goto a
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = xt
	if xt != 0 {
		f = cD
		e = cE
		g = cF
		goto a
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
	f = cD
	e = cE
	g = cF
	goto a
d7:
	jy = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < jy {
		goto aM
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = jz
	if jz != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aM:
	g3 = 0
	y1 = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[20])))
	cK = Fn8092(m, y2, g3, g3)
	a = m.M
	if cK == 0 {
		f = ag
		e = b
		g = 4
		goto a
	}
	jA = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[1])))
	y4 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[21])))
	y5 = m.Env.PyDict_SetItem(m, y3, y4, cK)
	a = m.M
	if !(0 <= y5) {
		ak = cK
		al = 4
		am = g3
		goto h
	}
	jB = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jB {
		goto aN
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = jC
	if jC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aN:
	g4 = 0
	y6 = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[22])))
	cL = Fn8092(m, y7, g4, g4)
	a = m.M
	if cL == 0 {
		f = ag
		e = b
		g = 5
		goto a
	}
	jD = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[1])))
	y9 = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[22])))
	za = m.Env.PyDict_SetItem(m, y8, y9, cL)
	a = m.M
	if !(0 <= za) {
		ak = cL
		al = 5
		am = g4
		goto h
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < jE {
		goto aO
	}
	jF = jE + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = jF
	if jF != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aO:
	g5 = 0
	zb = m.G1
	zc = *(*int32)(unsafe.Add(a, uint32(zb)+uint32(_consts[23])))
	cM = Fn8092(m, zc, g5, g5)
	a = m.M
	if cM == 0 {
		f = ag
		e = b
		g = 6
		goto a
	}
	jG = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[1])))
	ze = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[23])))
	zf = m.Env.PyDict_SetItem(m, zd, ze, cM)
	a = m.M
	if !(0 <= zf) {
		ak = cM
		al = 6
		am = g5
		goto h
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < jH {
		goto aP
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = jI
	if jI != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aP:
	g6 = 0
	zg = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[24])))
	cN = Fn8092(m, zh, g6, g6)
	a = m.M
	if cN == 0 {
		f = ag
		e = b
		g = 7
		goto a
	}
	jJ = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[1])))
	zj = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[24])))
	zk = m.Env.PyDict_SetItem(m, zi, zj, cN)
	a = m.M
	if !(0 <= zk) {
		ak = cN
		al = 7
		am = g6
		goto h
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < jK {
		goto aQ
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = jL
	if jL != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aQ:
	g7 = 0
	zl = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[25])))
	cO = Fn8092(m, zm, g7, g7)
	a = m.M
	if cO == 0 {
		f = ag
		e = b
		g = 8
		goto a
	}
	jM = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[1])))
	zo = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[25])))
	zp = m.Env.PyDict_SetItem(m, zn, zo, cO)
	a = m.M
	if !(0 <= zp) {
		ak = cO
		al = 8
		am = g7
		goto h
	}
	jN = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < jN {
		goto aR
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = jO
	if jO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
aR:
	ca = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zq
	O6 = *(*int64)(unsafe.Add(a, uint32(ca)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = O6
	zr = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = zr
	zs = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zs
	zt = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zt
	zu = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = zu
	zv = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[32])))
	cP = Fn8092(m, zv, b+48, 7)
	a = m.M
	if cP == 0 {
		f = ag
		e = b
		g = 9
		goto a
	}
	cQ = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zw
	O7 = *(*int64)(unsafe.Add(a, uint32(cQ)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = O7
	zx = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = zx
	zy = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zy
	zz = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zz
	zA = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = zA
	g8 = 0
d9:
	jP = *(*int32)(unsafe.Add(a, uint32(b+48+g8)))
	cR = Fn8093(m, cP, jP)
	a = m.M
	if cR == 0 {
		goto aS
	}
	zB = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[1])))
	zD = m.Env.PyDict_SetItem(m, zC, jP, cR)
	a = m.M
	if zD < 0 {
		goto aS
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < jQ {
		goto aT
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = jR
	if jR != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
aT:
	jS = g8 + 4
	if jS != 28 {
		g8 = jS
		goto d9
	}
	jT = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < jT {
		goto aU
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = jU
	if jU != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aU:
	g9 = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zE
	zF = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zF
	zG = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[35])))
	a8 = Fn8092(m, zG, b+48, 2)
	a = m.M
	if a8 != 0 {
		goto ea
	}
	f = ag
	e = b
	g = 10
	goto a
d:
	ak = B
	al = C
	am = 0
	goto h
s:
	xe = 0
	j = dJ
	k = dK
	l = dL
	n = xe
	o = dM
	p = dN
	q = xe
	goto b
f:
	dJ = Q
	dK = R
	dL = S
	dM = 0
	dN = T
	goto s
j:
	id = 0
	j = aE
	k = aF
	l = aG
	n = id
	o = id
	p = id
	q = aH
	goto b
H:
	ic = 0
	j = gk
	k = gl
	l = gm
	n = gn
	o = ic
	p = ic
	q = ic
	goto b
aV:
	dJ = d
	dK = 30
	dL = bS
	dM = 0
	dN = xd
	goto s
aW:
	xc = 0
	j = w7
	k = w8
	l = xc
	n = w9
	o = xa
	p = xc
	q = xb
	goto b
t:
	w7 = d
	w8 = dG
	w9 = dH
	xa = 0
	xb = dI
	goto aW
aX:
	a3 = d
	a4 = fT
	a5 = 0
	a6 = w6
	a7 = bT
	goto l
u:
	ib = 0
	j = dC
	k = dD
	l = ib
	n = dE
	o = ib
	p = ib
	q = dF
	goto b
o:
	a3 = d
	a4 = hi
	a5 = 0
	a6 = ah
	a7 = bP
	goto l
A:
	a3 = d
	a4 = hk
	a5 = 0
	a6 = aP
	a7 = e9
	goto l
aY:
	w5 = 0
	b3 = w1
	b4 = w2
	b5 = w3
	b6 = w5
	b7 = w4
	b8 = w5
	goto z
B:
	w0 = 0
	j = e4
	k = e5
	l = w0
	n = e6
	o = e7
	p = e8
	q = w0
	goto b
m:
	wZ = 0
	s = bp
	t = wZ
	u = bq
	v = br
	w = wZ
	x = bs
	y = bt
	goto e
aZ:
	j = r
	k = 186
	l = E
	n = A
	o = wX
	p = wY
	q = 0
	goto b
v:
	j = Y
	k = 210
	l = bf
	n = au
	o = 0
	p = aI
	q = ac
	goto b
a0:
	wW = 0
	b3 = wS
	b4 = wT
	b5 = wU
	b6 = wV
	b7 = wW
	b8 = wW
	goto z
C:
	wS = e1
	wT = e2
	wU = e3
	wV = 0
	goto a0
w:
	wR = 0
	fn = ag
	fo = b
	fp = dz
	fq = wR
	fr = wR
	fs = dA
	ft = dB
	goto aL
a1:
	wQ = 0
	a3 = ia
	a4 = wP
	a5 = wQ
	a6 = wQ
	a7 = ia
	goto l
g:
	wO = 0
	j = K
	k = L
	l = N
	n = O
	o = wO
	p = wO
	q = P
	goto b
k:
	j = a0
	k = a1
	l = a2
	n = ae
	o = D
	p = 0
	q = aA
	goto b
D:
	b3 = eZ
	b4 = e0
	b5 = ae
	b6 = D
	b7 = 0
	b8 = aA
	goto z
a2:
	eZ = 227
	e0 = 0
	goto D
a3:
	w7 = wM
	w8 = wN
	w9 = ae
	xa = D
	xb = aA
	goto aW
a4:
	s = wJ
	t = 0
	u = wK
	v = ae
	w = D
	x = wL
	y = aA
	goto e
q:
	s = b0
	t = b1
	u = b2
	v = ae
	w = D
	x = 0
	y = aA
	goto e
S:
	j = h7
	k = h8
	l = 0
	n = ae
	o = D
	p = h9
	q = aA
	goto b
a5:
	a3 = aB
	a4 = wI
	a5 = av
	a6 = 0
	a7 = aX
	goto l
I:
	j = aB
	k = gh
	l = gi
	n = gj
	o = av
	p = 0
	q = aX
	goto b
a6:
	wH = 0
	j = aC
	k = wF
	l = aJ
	n = wH
	o = wH
	p = wG
	q = bi
	goto b
T:
	j = aC
	k = h4
	l = aJ
	n = h5
	o = h6
	p = 0
	q = bi
	goto b
U:
	h4 = hL
	h5 = h3
	h6 = bE
	goto T
a7:
	wE = 0
	a3 = bj
	a4 = tv
	a5 = wE
	a6 = wE
	a7 = wD
	goto l
n:
	bp = bo
	bq = h
	br = c
	bs = 0
	bt = i
	goto m
V:
	s = ua
	t = h2
	u = h
	v = c
	w = bG
	x = 0
	y = i
	goto e
a8:
	s = eH
	t = bX
	u = h
	v = c
	w = 0
	x = cw
	y = i
	goto e
E:
	s = hR
	t = eY
	u = h
	v = c
	w = aZ
	x = 0
	y = i
	goto e
r:
	s = hT
	t = cC
	u = h
	v = c
	w = 0
	x = aD
	y = i
	goto e
x:
	s = hV
	t = dy
	u = h
	v = c
	w = aK
	x = 0
	y = i
	goto e
W:
	s = hX
	t = h1
	u = h
	v = c
	w = 0
	x = bM
	y = i
	goto e
J:
	s = gc
	t = gg
	u = h
	v = c
	w = bm
	x = 0
	y = i
	goto e
a9:
	wC = 0
	s = wA
	t = wC
	u = h
	v = c
	w = wC
	x = wB
	y = i
	goto e
K:
	s = gd
	t = gf
	u = h
	v = c
	w = bn
	x = 0
	y = i
	goto e
y:
	s = h0
	t = dx
	u = h
	v = c
	w = aL
	x = 0
	y = i
	goto e
aS:
	wz = 0
	dJ = cP
	dK = 9
	dL = cR
	dM = wz
	dN = wz
	goto s
ea:
	jV = m.G1
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[34])))
	fJ = 10
	jX = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[33])))
	cS = Fn8093(m, a8, jX)
	a = m.M
	if cS == 0 {
		B = a8
		C = fJ
		goto d
	}
	jY = 0
	zH = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[1])))
	zJ = m.Env.PyDict_SetItem(m, zI, jX, cS)
	a = m.M
	if zJ < jY {
		Q = a8
		R = fJ
		S = cS
		T = jY
		goto f
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < jZ {
		goto ba
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = j0
	if j0 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
ba:
	cT = Fn8093(m, a8, jW)
	a = m.M
	if cT == 0 {
		B = a8
		C = fJ
		goto d
	}
	j1 = 0
	zK = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[1])))
	zM = m.Env.PyDict_SetItem(m, zL, jW, cT)
	a = m.M
	if zM < j1 {
		aE = a8
		aF = fJ
		aG = cT
		aH = j1
		goto j
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < j2 {
		goto bb
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = j3
	if j3 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bb:
	j4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < j4 {
		goto bc
	}
	j5 = j4 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = j5
	if j5 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
bc:
	zN = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j6
	cb = Fn8092(m, j6, b+48, 1)
	a = m.M
	if cb == 0 {
		f = 1
		e = b
		g = 11
		goto a
	}
	j7 = 11
	zO = m.G1
	j8 = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[36])))
	cU = Fn8093(m, cb, j8)
	a = m.M
	if cU == 0 {
		B = cb
		C = j7
		goto d
	}
	j9 = 0
	zP = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[1])))
	zR = m.Env.PyDict_SetItem(m, zQ, j8, cU)
	a = m.M
	if zR < j9 {
		aE = cb
		aF = j7
		aG = cU
		aH = j9
		goto j
	}
	ka = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < ka {
		goto bd
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = kb
	if kb != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bd:
	kc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < kc {
		goto be
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = kd
	if kd != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
be:
	ke = m.G1
	O8 = *(*int64)(unsafe.Add(a, uint32(ke)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O8
	zS = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[38])))
	a9 = Fn8092(m, zS, b+48, 2)
	a = m.M
	if a9 == 0 {
		f = 1
		e = b
		g = 12
		goto a
	}
	kf = m.G1
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[39])))
	fK = 12
	kh = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[37])))
	cV = Fn8093(m, a9, kh)
	a = m.M
	if cV == 0 {
		B = a9
		C = fK
		goto d
	}
	ki = 0
	zT = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(zT)+uint32(_consts[1])))
	zV = m.Env.PyDict_SetItem(m, zU, kh, cV)
	a = m.M
	if zV < ki {
		Q = a9
		R = fK
		S = cV
		T = ki
		goto f
	}
	kj = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kj {
		goto bf
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = kk
	if kk != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bf:
	cW = Fn8093(m, a9, kg)
	a = m.M
	if cW == 0 {
		B = a9
		C = fK
		goto d
	}
	kl = 0
	zW = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[1])))
	zY = m.Env.PyDict_SetItem(m, zX, kg, cW)
	a = m.M
	if zY < kl {
		aE = a9
		aF = fK
		aG = cW
		aH = kl
		goto j
	}
	km = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < km {
		goto bg
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = kn
	if kn != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bg:
	ko = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ko {
		goto bh
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = kp
	if kp != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bh:
	kq = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zZ
	z0 = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[41])))
	cc = Fn8092(m, z0, b+48, 1)
	a = m.M
	if cc == 0 {
		f = 1
		e = b
		g = 13
		goto a
	}
	kr = 13
	z1 = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[40])))
	cX = Fn8093(m, cc, ks)
	a = m.M
	if cX == 0 {
		B = cc
		C = kr
		goto d
	}
	kt = 0
	z2 = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[1])))
	z4 = m.Env.PyDict_SetItem(m, z3, ks, cX)
	a = m.M
	if z4 < kt {
		aE = cc
		aF = kr
		aG = cX
		aH = kt
		goto j
	}
	ku = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ku {
		goto bi
	}
	kv = ku + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = kv
	if kv != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bi:
	kw = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < kw {
		goto bj
	}
	kx = kw + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = kx
	if kx != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bj:
	ky = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z5
	z6 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[43])))
	cd = Fn8092(m, z6, b+48, 1)
	a = m.M
	if cd == 0 {
		f = 1
		e = b
		g = 14
		goto a
	}
	kz = 14
	z7 = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[42])))
	cY = Fn8093(m, cd, kA)
	a = m.M
	if cY == 0 {
		B = cd
		C = kz
		goto d
	}
	kB = 0
	z8 = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[1])))
	Aa = m.Env.PyDict_SetItem(m, z9, kA, cY)
	a = m.M
	if Aa < kB {
		aE = cd
		aF = kz
		aG = cY
		aH = kB
		goto j
	}
	kC = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < kC {
		goto bk
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = kD
	if kD != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bk:
	kE = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < kE {
		goto bl
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = kF
	if kF != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bl:
	kG = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ab
	Ac = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[45])))
	ce = Fn8092(m, Ac, b+48, 1)
	a = m.M
	if ce == 0 {
		f = 1
		e = b
		g = 15
		goto a
	}
	kH = 15
	Ad = m.G1
	kI = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[44])))
	cZ = Fn8093(m, ce, kI)
	a = m.M
	if cZ == 0 {
		B = ce
		C = kH
		goto d
	}
	kJ = 0
	Ae = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(Ae)+uint32(_consts[1])))
	Ag = m.Env.PyDict_SetItem(m, Af, kI, cZ)
	a = m.M
	if Ag < kJ {
		aE = ce
		aF = kH
		aG = cZ
		aH = kJ
		goto j
	}
	kK = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kK {
		goto bm
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kL
	if kL != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bm:
	kM = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < kM {
		goto bn
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = kN
	if kN != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
bn:
	ha = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ah
	Ai = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ai
	Aj = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[48])))
	ba = Fn8092(m, Aj, b+48, 2)
	a = m.M
	if ba == 0 {
		f = 1
		e = b
		g = 16
		goto a
	}
	kO = m.G1
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[47])))
	fL = 16
	kQ = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[46])))
	c0 = Fn8093(m, ba, kQ)
	a = m.M
	if c0 == 0 {
		B = ba
		C = fL
		goto d
	}
	kR = 0
	Ak = m.G1
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)+uint32(_consts[1])))
	Am = m.Env.PyDict_SetItem(m, Al, kQ, c0)
	a = m.M
	if Am < kR {
		Q = ba
		R = fL
		S = c0
		T = kR
		goto f
	}
	kS = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < kS {
		goto bo
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = kT
	if kT != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bo:
	c1 = Fn8093(m, ba, kP)
	a = m.M
	if c1 == 0 {
		B = ba
		C = fL
		goto d
	}
	kU = 0
	An = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[1])))
	Ap = m.Env.PyDict_SetItem(m, Ao, kP, c1)
	a = m.M
	if Ap < kU {
		aE = ba
		aF = fL
		aG = c1
		aH = kU
		goto j
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kV {
		goto bp
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = kW
	if kW != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bp:
	kX = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < kX {
		goto bq
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = kY
	if kY != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bq:
	kZ = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Aq
	Ar = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[50])))
	cf = Fn8092(m, Ar, b+48, 1)
	a = m.M
	if cf == 0 {
		f = 1
		e = b
		g = 17
		goto a
	}
	k0 = 17
	As = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[49])))
	c2 = Fn8093(m, cf, k1)
	a = m.M
	if c2 == 0 {
		B = cf
		C = k0
		goto d
	}
	k2 = 0
	At = m.G1
	Au = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[1])))
	Av = m.Env.PyDict_SetItem(m, Au, k1, c2)
	a = m.M
	if Av < k2 {
		aE = cf
		aF = k0
		aG = c2
		aH = k2
		goto j
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < k3 {
		goto br
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = k4
	if k4 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
br:
	k5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < k5 {
		goto bs
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = k6
	if k6 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
bs:
	hb = 0
	Aw = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[51])))
	c3 = Fn8092(m, Ax, hb, hb)
	a = m.M
	if c3 == 0 {
		f = 1
		e = b
		g = 19
		goto a
	}
	k7 = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[1])))
	Az = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[51])))
	AA = m.Env.PyDict_SetItem(m, Ay, Az, c3)
	a = m.M
	if !(0 <= AA) {
		ak = c3
		al = 19
		am = hb
		goto h
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < k8 {
		goto bt
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = k9
	if k9 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
bt:
	fM = 0
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[52])))
	c4 = Fn8092(m, AC, fM, fM)
	a = m.M
	if c4 == 0 {
		f = 1
		e = b
		g = 20
		goto a
	}
	la = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[1])))
	AE = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[51])))
	AF = m.Env.PyDict_SetItem(m, AD, AE, c4)
	a = m.M
	if !(0 <= AF) {
		ak = c4
		al = 20
		am = fM
		goto h
	}
	lb = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < lb {
		goto bu
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = lc
	if lc != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bu:
	ld = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AG
	AH = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[54])))
	cg = Fn8092(m, AH, b+48, 1)
	a = m.M
	if cg == 0 {
		f = 1
		e = b
		g = 22
		goto a
	}
	le = 22
	AI = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[53])))
	c5 = Fn8093(m, cg, lf)
	a = m.M
	if c5 == 0 {
		ak = cg
		al = le
		am = fM
		goto h
	}
	lg = 0
	AJ = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[1])))
	AL = m.Env.PyDict_SetItem(m, AK, lf, c5)
	a = m.M
	if AL < lg {
		aE = cg
		aF = le
		aG = c5
		aH = lg
		goto j
	}
	lh = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < lh {
		goto bv
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = li
	if li != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
bv:
	lj = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < lj {
		goto bw
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = lk
	if lk != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
bw:
	ll = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AM
	AN = *(*int32)(unsafe.Add(a, uint32(ll)+uint32(_consts[56])))
	ch = Fn8092(m, AN, b+48, 1)
	a = m.M
	if ch == 0 {
		f = 1
		e = b
		g = 23
		goto a
	}
	lm = 23
	AO = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[55])))
	c6 = Fn8093(m, ch, ln)
	a = m.M
	if c6 == 0 {
		B = ch
		C = lm
		goto d
	}
	lo = 0
	AP = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[1])))
	AR = m.Env.PyDict_SetItem(m, AQ, ln, c6)
	a = m.M
	if AR < lo {
		aE = ch
		aF = lm
		aG = c6
		aH = lo
		goto j
	}
	lp = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < lp {
		goto bx
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = lq
	if lq != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bx:
	lr = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < lr {
		goto by
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = ls
	if ls != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
by:
	lt = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AS
	AT = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[58])))
	ci = Fn8092(m, AT, b+48, 1)
	a = m.M
	if ci == 0 {
		f = 1
		e = b
		g = 24
		goto a
	}
	lu = 24
	AU = m.G1
	lv = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[57])))
	c7 = Fn8093(m, ci, lv)
	a = m.M
	if c7 == 0 {
		B = ci
		C = lu
		goto d
	}
	lw = 0
	AV = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[1])))
	AX = m.Env.PyDict_SetItem(m, AW, lv, c7)
	a = m.M
	if AX < lw {
		aE = ci
		aF = lu
		aG = c7
		aH = lw
		goto j
	}
	lx = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < lx {
		goto bz
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = ly
	if ly != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bz:
	lz = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < lz {
		goto bA
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = lA
	if lA != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bA:
	fN = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AY
	AZ = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = AZ
	A0 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A0
	A1 = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[62])))
	ax = Fn8092(m, A1, b+48, 3)
	a = m.M
	if ax == 0 {
		f = 1
		e = b
		g = 25
		goto a
	}
	hc = m.G1
	lB = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[61])))
	lC = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[60])))
	c8 = 25
	lD = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[59])))
	c9 = Fn8093(m, ax, lD)
	a = m.M
	if c9 == 0 {
		B = ax
		C = c8
		goto d
	}
	lE = 0
	A2 = m.G1
	A3 = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[1])))
	A4 = m.Env.PyDict_SetItem(m, A3, lD, c9)
	a = m.M
	if A4 < lE {
		Q = ax
		R = c8
		S = c9
		T = lE
		goto f
	}
	lF = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < lF {
		goto bB
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = lG
	if lG != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bB:
	da = Fn8093(m, ax, lC)
	a = m.M
	if da == 0 {
		B = ax
		C = c8
		goto d
	}
	lH = 0
	A5 = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[1])))
	A7 = m.Env.PyDict_SetItem(m, A6, lC, da)
	a = m.M
	if A7 < lH {
		Q = ax
		R = c8
		S = da
		T = lH
		goto f
	}
	lI = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < lI {
		goto bC
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = lJ
	if lJ != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bC:
	db = Fn8093(m, ax, lB)
	a = m.M
	if db == 0 {
		B = ax
		C = c8
		goto d
	}
	lK = 0
	A8 = m.G1
	A9 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[1])))
	Ba = m.Env.PyDict_SetItem(m, A9, lB, db)
	a = m.M
	if Ba < lK {
		aE = ax
		aF = c8
		aG = db
		aH = lK
		goto j
	}
	lL = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < lL {
		goto bD
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = lM
	if lM != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bD:
	lN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < lN {
		goto bE
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = lO
	if lO != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bE:
	lP = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bb
	Bc = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[64])))
	cj = Fn8092(m, Bc, b+48, 1)
	a = m.M
	if cj == 0 {
		f = 1
		e = b
		g = 26
		goto a
	}
	lQ = 26
	Bd = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[63])))
	dc = Fn8093(m, cj, lR)
	a = m.M
	if dc == 0 {
		B = cj
		C = lQ
		goto d
	}
	lS = 0
	Be = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[1])))
	Bg = m.Env.PyDict_SetItem(m, Bf, lR, dc)
	a = m.M
	if Bg < lS {
		gk = cj
		gl = lQ
		gm = dc
		gn = lS
		goto H
	}
	lT = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < lT {
		goto bF
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = lU
	if lU != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bF:
	lV = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < lV {
		goto bG
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = lW
	if lW != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bG:
	fO = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bh
	Bi = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Bi
	O9 = *(*int64)(unsafe.Add(a, uint32(fO)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O9
	Bj = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[68])))
	ab = Fn8092(m, Bj, b+48, 4)
	a = m.M
	if ab == 0 {
		f = 1
		e = b
		g = 27
		goto a
	}
	fP = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[69])))
	lY = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[67])))
	lZ = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[66])))
	bR = 27
	l1 = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[65])))
	dd = Fn8093(m, ab, l1)
	a = m.M
	if dd == 0 {
		B = ab
		C = bR
		goto d
	}
	l2 = 0
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[1])))
	Bm = m.Env.PyDict_SetItem(m, Bl, l1, dd)
	a = m.M
	if Bm < l2 {
		Q = ab
		R = bR
		S = dd
		T = l2
		goto f
	}
	l3 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < l3 {
		goto bH
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = l4
	if l4 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bH:
	de = Fn8093(m, ab, lZ)
	a = m.M
	if de == 0 {
		B = ab
		C = bR
		goto d
	}
	l5 = 0
	Bn = m.G1
	Bo = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[1])))
	Bp = m.Env.PyDict_SetItem(m, Bo, lZ, de)
	a = m.M
	if Bp < l5 {
		Q = ab
		R = bR
		S = de
		T = l5
		goto f
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < l6 {
		goto bI
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = l7
	if l7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bI:
	df = Fn8093(m, ab, lY)
	a = m.M
	if df == 0 {
		B = ab
		C = bR
		goto d
	}
	l8 = 0
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[1])))
	Bs = m.Env.PyDict_SetItem(m, Br, lY, df)
	a = m.M
	if Bs < l8 {
		Q = ab
		R = bR
		S = df
		T = l8
		goto f
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < l9 {
		goto bJ
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = ma
	if ma != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bJ:
	dg = Fn8093(m, ab, lX)
	a = m.M
	if dg == 0 {
		B = ab
		C = bR
		goto d
	}
	mb = 0
	Bt = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[1])))
	Bv = m.Env.PyDict_SetItem(m, Bu, lX, dg)
	a = m.M
	if Bv < mb {
		gk = ab
		gl = bR
		gm = dg
		gn = mb
		goto H
	}
	mc = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mc {
		goto bK
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = md
	if md != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bK:
	me = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < me {
		goto bL
	}
	mf = me + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mf
	if mf != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bL:
	mg = 0
	hd = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[4])))
	mh = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[70])))
	Bx = *(*int32)(unsafe.Add(a, uint32(hd)+uint32(_consts[71])))
	d = Fn8094(m, mg, Bw, mh, mh, Bx)
	a = m.M
	if d == 0 {
		f = 1
		e = b
		g = 30
		goto a
	}
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		gp = d
		gq = 30
		gr = 0
		gs = mg
		goto M
	}
	mi = 0
	mj = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[72])))
	Bz = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[73])))
	BA = m.Env.PyDict_SetItem(m, bS, By, Bz)
	a = m.M
	if BA < mi {
		xd = mi
		goto aV
	}
	BB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BC = m.G11
	BD = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[74])))
	if BB != BC {
		goto eb
	}
	BE = m.Env.PyDict_SetItem(m, d, mk, bS)
	a = m.M
	ml = BE
ec:
	mm = 0
	if ml < mm {
		xd = mm
		goto aV
	}
	mn = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < mn {
		goto bM
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = mo
	if mo != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bM:
	BG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BH = m.G11
	BI = m.G1
	mp = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[72])))
	if BG != BH {
		goto ed
	}
	BJ = m.G5
	BK = m.Env.PyDict_SetItem(m, d, mp, BJ)
	a = m.M
	mq = BK
ee:
	mr = 0
	if mr <= mq {
		goto ef
	}
	ak = d
	al = 31
	am = mr
	goto h
eb:
	BF = m.Env.PyObject_SetItem(m, d, mk, bS)
	a = m.M
	ml = BF
	goto ec
ed:
	BL = m.G5
	BM = m.Env.PyObject_SetItem(m, d, mp, BL)
	a = m.M
	mq = BM
	goto ee
ef:
	BN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	BO = m.G11
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[75])))
	mu = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[76])))
	if BN != BO {
		goto eg
	}
	BP = m.Env.PyDict_SetItem(m, d, mu, mt)
	a = m.M
	mv = BP
eh:
	he = 0
	if he <= mv {
		goto ei
	}
	ak = d
	al = 32
	am = he
	goto h
eg:
	BQ = m.Env.PyObject_SetItem(m, d, mu, mt)
	a = m.M
	mv = BQ
	goto eh
ei:
	bu = 34
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		ak = d
		al = bu
		am = he
		goto h
	}
	mw = 0
	mx = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[77])))
	BS = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[46])))
	BT = m.Env.PyDict_SetItem(m, H, BR, BS)
	a = m.M
	if BT < mw {
		Q = d
		R = bu
		S = H
		T = mw
		goto f
	}
	my = 0
	mz = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[78])))
	BV = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[79])))
	BW = m.Env.PyDict_SetItem(m, H, BU, BV)
	a = m.M
	if BW < my {
		Q = d
		R = bu
		S = H
		T = my
		goto f
	}
	mA = 0
	mB = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[80])))
	BY = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[81])))
	BZ = m.Env.PyDict_SetItem(m, H, BX, BY)
	a = m.M
	if BZ < mA {
		Q = d
		R = bu
		S = H
		T = mA
		goto f
	}
	mC = 0
	mD = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[72])))
	B1 = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[73])))
	B2 = m.Env.PyDict_SetItem(m, H, B0, B1)
	a = m.M
	if B2 < mC {
		Q = d
		R = bu
		S = H
		T = mC
		goto f
	}
	mE = 0
	mF = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[82])))
	B4 = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[83])))
	B5 = m.Env.PyDict_SetItem(m, H, B3, B4)
	a = m.M
	if B5 < mE {
		Q = d
		R = bu
		S = H
		T = mE
		goto f
	}
	mG = 0
	mH = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[84])))
	B7 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[85])))
	B8 = m.Env.PyDict_SetItem(m, H, B6, B7)
	a = m.M
	if B8 < mG {
		Q = d
		R = bu
		S = H
		T = mG
		goto f
	}
	fQ = 0
	dU = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[86])))
	Ca = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[71])))
	Cb = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[1])))
	Cc = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[87])))
	bb = Fn8095(m, dU+799360, fQ, B9, fQ, Ca, Cb, Cc)
	a = m.M
	if bb == fQ {
		Q = d
		R = bu
		S = H
		T = fQ
		goto f
	}
	Cd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bb)
	a = m.M
	Ce = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(bb)+64)) = hf
	mI = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < mI {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = mI + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(bb)+76)) = H
	dV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < dV {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dV + 1
	if dV == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = dV
	if dV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
X:
	Cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Cg = m.G11
	Ch = m.G1
	mJ = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[89])))
	if Cf != Cg {
		goto ek
	}
	Ci = m.Env.PyDict_SetItem(m, d, mJ, bb)
	a = m.M
	mK = Ci
el:
	mL = 0
	if mK < mL {
		dG = bu
		dH = bb
		dI = mL
		goto t
	}
	mM = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mM {
		goto bN
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mN
	if mN != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bN:
	dW = 49
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		B = d
		C = dW
		goto d
	}
	mO = 0
	mP = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[77])))
	Cl = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[46])))
	Cm = m.Env.PyDict_SetItem(m, aM, Ck, Cl)
	a = m.M
	if Cm < mO {
		ap = d
		aq = dW
		ar = aM
		as = mO
		goto i
	}
	mQ = 0
	mR = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[84])))
	Co = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[90])))
	Cp = m.Env.PyDict_SetItem(m, aM, Cn, Co)
	a = m.M
	if Cp < mQ {
		ap = d
		aq = dW
		ar = aM
		as = mQ
		goto i
	}
	fR = 0
	dX = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[91])))
	Cr = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[71])))
	Cs = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[1])))
	Ct = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[92])))
	bv = Fn8095(m, dX+799376, fR, Cq, fR, Cr, Cs, Ct)
	a = m.M
	if bv == fR {
		ap = d
		aq = dW
		ar = aM
		as = fR
		goto i
	}
	Cu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+76)) = aM
	dY = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dY {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dY + 1
	if dY == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dY
	if dY != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
Y:
	Cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Cw = m.G11
	Cx = m.G1
	mS = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[93])))
	if Cv != Cw {
		goto em
	}
	Cy = m.Env.PyDict_SetItem(m, d, mS, bv)
	a = m.M
	mT = Cy
en:
	mU = 0
	if mT < mU {
		gk = d
		gl = dW
		gm = bv
		gn = mU
		goto H
	}
	mV = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < mV {
		goto bO
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = mW
	if mW != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bO:
	dZ = 58
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		B = d
		C = dZ
		goto d
	}
	mX = 0
	mY = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[80])))
	CB = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[81])))
	CC = m.Env.PyDict_SetItem(m, aN, CA, CB)
	a = m.M
	if CC < mX {
		Q = d
		R = dZ
		S = aN
		T = mX
		goto f
	}
	mZ = 0
	m0 = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[84])))
	CE = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[85])))
	CF = m.Env.PyDict_SetItem(m, aN, CD, CE)
	a = m.M
	if CF < mZ {
		Q = d
		R = dZ
		S = aN
		T = mZ
		goto f
	}
	fS = 0
	d0 = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[94])))
	CH = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[71])))
	CI = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[1])))
	CJ = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[95])))
	bc = Fn8095(m, d0+799392, fS, CG, fS, CH, CI, CJ)
	a = m.M
	if bc == fS {
		Q = d
		R = dZ
		S = aN
		T = fS
		goto f
	}
	CK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	CL = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(bc)+64)) = hg
	m1 = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < m1 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(hg))) = m1 + 1
eo:
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = aN
	d1 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < d1 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d1 + 1
	if d1 == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = d1
	if d1 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
Z:
	CM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CN = m.G11
	CO = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(CO)+uint32(_consts[97])))
	if CM != CN {
		goto ep
	}
	CP = m.Env.PyDict_SetItem(m, d, m2, bc)
	a = m.M
	m3 = CP
eq:
	m4 = 0
	if m3 < m4 {
		dG = dZ
		dH = bc
		dI = m4
		goto t
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < m5 {
		goto bP
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = m6
	if m6 != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bP:
	fT = 86
	bT = m.Env.PyDict_New(m)
	a = m.M
	if bT == 0 {
		B = d
		C = fT
		goto d
	}
	m7 = 0
	m8 = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[84])))
	CS = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[61])))
	CT = m.Env.PyDict_SetItem(m, bT, CR, CS)
	a = m.M
	if CT < m7 {
		w6 = m7
		goto aX
	}
	fU = 0
	d2 = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[98])))
	CV = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[71])))
	CW = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[1])))
	CX = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[99])))
	ck = Fn8095(m, d2+799408, fU, CU, fU, CV, CW, CX)
	a = m.M
	if ck == fU {
		w6 = fU
		goto aX
	}
	CY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+76)) = bT
	d3 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < d3 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = d3 + 1
	if d3 == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = d3
	if d3 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aa:
	m9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m9
	CZ = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	cl = Fn8096(m, C0, b+52, -2147483647)
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < na {
		goto bQ
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = nb
	if nb != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bQ:
	if cl != 0 {
		goto er
	}
	gp = d
	gq = fT
	gr = 0
	gs = m9
	goto M
ek:
	Cj = m.Env.PyObject_SetItem(m, d, mJ, bb)
	a = m.M
	mK = Cj
	goto el
es:
	if ao == U {
		goto bR
	}
	oI = 0
	E9 = m.G1
	Fa = m.Env.PyDict_SetItemString(m, ay, E9+84701, U)
	a = m.M
	if oI <= Fa {
		goto bR
	}
	j = aQ
	k = fY
	l = ay
	n = U
	o = 0
	p = ao
	q = oI
	goto b
i:
	e4 = ap
	e5 = aq
	e6 = ar
	e7 = 0
	e8 = as
	goto B
em:
	Cz = m.Env.PyObject_SetItem(m, d, mS, bv)
	a = m.M
	mT = Cz
	goto en
ep:
	CQ = m.Env.PyObject_SetItem(m, d, m2, bc)
	a = m.M
	m3 = CQ
	goto eq
er:
	C1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C2 = m.G11
	C3 = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[80])))
	if C1 != C2 {
		goto et
	}
	C4 = m.Env.PyDict_SetItem(m, d, nc, cl)
	a = m.M
	nd = C4
eu:
	ne = 0
	if nd < ne {
		dG = fT
		dH = cl
		dI = ne
		goto t
	}
	nf = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nf {
		goto bS
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ng
	if ng != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bS:
	an = 92
	z = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if z == 0 {
		B = d
		C = an
		goto d
	}
	nh = 0
	ni = m.G1
	C6 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[101])))
	C7 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[102])))
	C8 = m.Env.PyDict_SetItem(m, z, C6, C7)
	a = m.M
	if C8 < nh {
		ap = d
		aq = an
		ar = z
		as = nh
		goto i
	}
	nj = 0
	nk = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[103])))
	Da = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[102])))
	Db = m.Env.PyDict_SetItem(m, z, C9, Da)
	a = m.M
	if Db < nj {
		ap = d
		aq = an
		ar = z
		as = nj
		goto i
	}
	nl = 0
	nm = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[104])))
	Dd = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[105])))
	De = m.Env.PyDict_SetItem(m, z, Dc, Dd)
	a = m.M
	if De < nl {
		ap = d
		aq = an
		ar = z
		as = nl
		goto i
	}
	nn = 0
	no = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[106])))
	Dg = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[107])))
	Dh = m.Env.PyDict_SetItem(m, z, Df, Dg)
	a = m.M
	if Dh < nn {
		ap = d
		aq = an
		ar = z
		as = nn
		goto i
	}
	np = 0
	nq = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[108])))
	Dj = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[73])))
	Dk = m.Env.PyDict_SetItem(m, z, Di, Dj)
	a = m.M
	if Dk < np {
		ap = d
		aq = an
		ar = z
		as = np
		goto i
	}
	nr = 0
	ns = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[109])))
	Dm = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[73])))
	Dn = m.Env.PyDict_SetItem(m, z, Dl, Dm)
	a = m.M
	if Dn < nr {
		ap = d
		aq = an
		ar = z
		as = nr
		goto i
	}
	nt = 0
	nu = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[110])))
	Dp = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[111])))
	Dq = m.Env.PyDict_SetItem(m, z, Do, Dp)
	a = m.M
	if Dq < nt {
		ap = d
		aq = an
		ar = z
		as = nt
		goto i
	}
	nv = 0
	nw = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[112])))
	Ds = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[111])))
	Dt = m.Env.PyDict_SetItem(m, z, Dr, Ds)
	a = m.M
	if Dt < nv {
		ap = d
		aq = an
		ar = z
		as = nv
		goto i
	}
	nx = 0
	ny = m.G1
	Du = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[113])))
	Dv = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[114])))
	Dw = m.Env.PyDict_SetItem(m, z, Du, Dv)
	a = m.M
	if Dw < nx {
		ap = d
		aq = an
		ar = z
		as = nx
		goto i
	}
	nz = 0
	nA = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[115])))
	Dy = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[111])))
	Dz = m.Env.PyDict_SetItem(m, z, Dx, Dy)
	a = m.M
	if Dz < nz {
		ap = d
		aq = an
		ar = z
		as = nz
		goto i
	}
	nB = 0
	nC = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[84])))
	DB = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[85])))
	DC = m.Env.PyDict_SetItem(m, z, DA, DB)
	a = m.M
	if DC < nB {
		dC = d
		dD = an
		dE = z
		dF = nB
		goto u
	}
	fV = 0
	d4 = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[116])))
	DE = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[71])))
	DF = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	DG = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[117])))
	bd = Fn8095(m, d4+799424, fV, DD, fV, DE, DF, DG)
	a = m.M
	if bd == fV {
		dC = d
		dD = an
		dE = z
		dF = fV
		goto u
	}
	DH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	DI = m.G1
	hh = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(bd)+64)) = hh
	nD = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < nD {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = nD + 1
ev:
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = z
	d5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < d5 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d5 + 1
	if d5 == 1073741823 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = d5
	if d5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ab:
	DJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	DK = m.G11
	DL = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[119])))
	if DJ != DK {
		goto ew
	}
	DM = m.Env.PyDict_SetItem(m, d, nE, bd)
	a = m.M
	nF = DM
ex:
	nG = 0
	if nG <= nF {
		goto ey
	}
	a3 = d
	a4 = an
	a5 = 0
	a6 = bd
	a7 = nG
	goto l
et:
	C5 = m.Env.PyObject_SetItem(m, d, nc, cl)
	a = m.M
	nd = C5
	goto eu
ew:
	DN = m.Env.PyObject_SetItem(m, d, nE, bd)
	a = m.M
	nF = DN
	goto ex
ey:
	nH = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nH {
		goto bT
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nI
	if nI != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bT:
	hi = 137
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		B = d
		C = hi
		goto d
	}
	nJ = 0
	nK = m.G1
	DO = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[101])))
	DP = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[102])))
	DQ = m.Env.PyDict_SetItem(m, ah, DO, DP)
	a = m.M
	if DQ < nJ {
		bP = nJ
		goto o
	}
	nL = 0
	nM = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[108])))
	DS = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[102])))
	DT = m.Env.PyDict_SetItem(m, ah, DR, DS)
	a = m.M
	if DT < nL {
		bP = nL
		goto o
	}
	nN = 0
	nO = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[109])))
	DV = *(*int32)(unsafe.Add(a, uint32(nO)+uint32(_consts[73])))
	DW = m.Env.PyDict_SetItem(m, ah, DU, DV)
	a = m.M
	if DW < nN {
		bP = nN
		goto o
	}
	nP = 0
	nQ = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[110])))
	DY = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[111])))
	DZ = m.Env.PyDict_SetItem(m, ah, DX, DY)
	a = m.M
	if DZ < nP {
		bP = nP
		goto o
	}
	nR = 0
	nS = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[112])))
	D1 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[111])))
	D2 = m.Env.PyDict_SetItem(m, ah, D0, D1)
	a = m.M
	if D2 < nR {
		bP = nR
		goto o
	}
	nT = 0
	nU = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[113])))
	D4 = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[114])))
	D5 = m.Env.PyDict_SetItem(m, ah, D3, D4)
	a = m.M
	if D5 < nT {
		bP = nT
		goto o
	}
	nV = 0
	nW = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[115])))
	D7 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[111])))
	D8 = m.Env.PyDict_SetItem(m, ah, D6, D7)
	a = m.M
	if D8 < nV {
		bP = nV
		goto o
	}
	nX = 0
	nY = m.G1
	D9 = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[84])))
	Ea = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[85])))
	Eb = m.Env.PyDict_SetItem(m, ah, D9, Ea)
	a = m.M
	if Eb < nX {
		bP = nX
		goto o
	}
	fW = 0
	d6 = m.G1
	Ec = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[120])))
	Ed = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[71])))
	Ee = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	Ef = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[121])))
	be = Fn8095(m, d6+799440, fW, Ec, fW, Ed, Ee, Ef)
	a = m.M
	if be == fW {
		bP = fW
		goto o
	}
	Eg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	Eh = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(be)+64)) = hj
	nZ = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < nZ {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(hj))) = nZ + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(be)+76)) = ah
	d7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < d7 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d7 + 1
	if d7 == 1073741823 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = d7
	if d7 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ac:
	Ei = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ej = m.G11
	Ek = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[123])))
	if Ei != Ej {
		goto eA
	}
	El = m.Env.PyDict_SetItem(m, d, n0, be)
	a = m.M
	n1 = El
eB:
	n2 = 0
	if n1 < n2 {
		dG = hi
		dH = be
		dI = n2
		goto t
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < n3 {
		goto bU
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = n4
	if n4 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bU:
	d8 = 159
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		B = d
		C = d8
		goto d
	}
	n5 = 0
	n6 = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[124])))
	Eo = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[69])))
	Ep = m.Env.PyDict_SetItem(m, aO, En, Eo)
	a = m.M
	if Ep < n5 {
		dC = d
		dD = d8
		dE = aO
		dF = n5
		goto u
	}
	n7 = 0
	n8 = m.G1
	Eq = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[84])))
	Er = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[69])))
	Es = m.Env.PyDict_SetItem(m, aO, Eq, Er)
	a = m.M
	if Es < n7 {
		dC = d
		dD = d8
		dE = aO
		dF = n7
		goto u
	}
	fX = 0
	d9 = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[125])))
	Eu = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[71])))
	Ev = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[1])))
	Ew = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[126])))
	bw = Fn8095(m, d9+799456, fX, Et, fX, Eu, Ev, Ew)
	a = m.M
	if bw == fX {
		dC = d
		dD = d8
		dE = aO
		dF = fX
		goto u
	}
	Ex = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+76)) = aO
	ea = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ea {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ea + 1
	if ea == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ea
	if ea != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ad:
	Ey = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ez = m.G11
	EA = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[127])))
	if Ey != Ez {
		goto eC
	}
	EB = m.Env.PyDict_SetItem(m, d, n9, bw)
	a = m.M
	oa = EB
eD:
	ob = 0
	if ob <= oa {
		goto eE
	}
	a3 = d
	a4 = d8
	a5 = 0
	a6 = bw
	a7 = ob
	goto l
eA:
	Em = m.Env.PyObject_SetItem(m, d, n0, be)
	a = m.M
	n1 = Em
	goto eB
eC:
	EC = m.Env.PyObject_SetItem(m, d, n9, bw)
	a = m.M
	oa = EC
	goto eD
eE:
	oc = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < oc {
		goto bV
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = od
	if od != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bV:
	hk = 168
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		B = d
		C = hk
		goto d
	}
	oe = 0
	of = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[128])))
	EE = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[67])))
	EF = m.Env.PyDict_SetItem(m, aP, ED, EE)
	a = m.M
	if EF < oe {
		e9 = oe
		goto A
	}
	og = 0
	oh = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[129])))
	EH = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[66])))
	EI = m.Env.PyDict_SetItem(m, aP, EG, EH)
	a = m.M
	if EI < og {
		e9 = og
		goto A
	}
	oi = 0
	oj = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[124])))
	EK = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[69])))
	EL = m.Env.PyDict_SetItem(m, aP, EJ, EK)
	a = m.M
	if EL < oi {
		e9 = oi
		goto A
	}
	ok = 0
	ol = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[84])))
	EN = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[85])))
	EO = m.Env.PyDict_SetItem(m, aP, EM, EN)
	a = m.M
	if EO < ok {
		e9 = ok
		goto A
	}
	hl = 0
	eb = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[130])))
	EQ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[71])))
	ER = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	ES = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[131])))
	bx = Fn8095(m, eb+799472, 8, EP, hl, EQ, ER, ES)
	a = m.M
	if bx == hl {
		e9 = hl
		goto A
	}
	ET = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = aP
	ec = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ec {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ec + 1
	if ec == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = ec
	if ec != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ae:
	EU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	EV = m.G11
	EW = m.G1
	om = *(*int32)(unsafe.Add(a, uint32(EW)+uint32(_consts[132])))
	if EU != EV {
		goto eF
	}
	EX = m.Env.PyDict_SetItem(m, d, om, bx)
	a = m.M
	on = EX
eG:
	oo = 0
	if on < oo {
		dG = hk
		dH = bx
		dI = oo
		goto t
	}
	op = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < op {
		goto bW
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = oq
	if oq != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bW:
	or = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[4])))
	E0 = *(*int32)(unsafe.Add(a, uint32(or)+uint32(_consts[70])))
	E1 = m.G8
	cm = Fn8097(m, E1, E0, EZ, d)
	a = m.M
	if cm != 0 {
		goto eH
	}
	ak = d
	al = 30
	am = 0
	goto h
eF:
	EY = m.Env.PyObject_SetItem(m, d, om, bx)
	a = m.M
	on = EY
	goto eG
eH:
	E2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	os = 0
	ot = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[1])))
	E4 = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[70])))
	E5 = m.Env.PyDict_SetItem(m, E3, E4, cm)
	a = m.M
	if !(os <= E5) {
		dG = 30
		dH = cm
		dI = os
		goto t
	}
	ou = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ou {
		goto bX
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = ov
	if ov != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bX:
	ow = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ow {
		goto bY
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ox
	if ox != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bY:
	E6 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[70])))
	dh = Fn8098(m, E7)
	a = m.M
	if dh == 0 {
		f = 1
		e = b
		g = 178
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dh
	oy = 0
	oz = 178
	U = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if U == 0 {
		oA = 0
		a3 = dh
		a4 = oz
		a5 = oA
		a6 = oA
		a7 = oy
		goto l
	}
	oB = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < oB {
		goto bZ
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = oC
	if oC != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bZ:
	oD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < oD {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = oD + 1
eI:
	ao = Fn8099(m, U)
	a = m.M
	if ao == 0 {
		hm = 0
		j = U
		k = oz
		l = hm
		n = U
		o = hm
		p = hm
		q = oy
		goto b
	}
	oE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < oE {
		goto b0
	}
	oF = oE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oF
	if oF != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b0:
	aQ = Fn8100(m, ao)
	a = m.M
	if aQ == 0 {
		w1 = 178
		w2 = 0
		w3 = U
		w4 = ao
		goto aY
	}
	fY = 178
	oG = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[133])))
	E8 = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[71])))
	ay = Fn8094(m, aQ, ao, oH, oH, E8)
	a = m.M
	if ay != 0 {
		goto es
	}
	ap = aQ
	aq = fY
	ar = U
	as = ao
	goto i
bR:
	oJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < oJ {
		goto b1
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oK
	if oK != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
b1:
	Fb = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	Fc = m.G11
	oL = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[134])))
	oN = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[72])))
	if Fb != Fc {
		goto eJ
	}
	Fd = m.Env.PyDict_SetItem(m, ay, oN, oM)
	a = m.M
	oO = Fd
eK:
	hn = 0
	if hn <= oO {
		goto eL
	}
	dJ = aQ
	dK = 179
	dL = ay
	dM = hn
	dN = ao
	goto s
eJ:
	Fe = m.Env.PyObject_SetItem(m, ay, oN, oM)
	a = m.M
	oO = Fe
	goto eK
eL:
	Ff = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[133])))
	cn = Fn8097(m, aQ, Fg, ao, ay)
	a = m.M
	if cn == 0 {
		dJ = aQ
		dK = fY
		dL = ay
		dM = hn
		dN = ao
		goto s
	}
	Fh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	oP = 0
	oQ = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[1])))
	Fj = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[133])))
	Fk = m.Env.PyDict_SetItem(m, Fi, Fj, cn)
	a = m.M
	if !(oP <= Fk) {
		j = aQ
		k = fY
		l = ay
		n = cn
		o = 0
		p = ao
		q = oP
		goto b
	}
	oR = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < oR {
		goto b2
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = oS
	if oS != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
b2:
	oT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < oT {
		goto b3
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = oU
	if oU != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
b3:
	oV = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < oV {
		goto b4
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = oW
	if oW != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
b4:
	oX = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < oX {
		goto b5
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = oY
	if oY != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
b5:
	Fl = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[70])))
	di = Fn8098(m, Fm)
	a = m.M
	if di == 0 {
		f = 1
		e = b
		g = 182
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = di
	V = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if V == 0 {
		oZ = 0
		gt = ag
		gu = b
		gv = 182
		gw = oZ
		gx = oZ
		gy = di
		goto d8
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < o0 {
		goto b6
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = o1
	if o1 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
b6:
	o2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < o2 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = o2 + 1
eM:
	fZ = 182
	at = Fn8099(m, V)
	a = m.M
	if at == 0 {
		gp = V
		gq = fZ
		gr = 0
		gs = V
		goto M
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < o3 {
		goto b7
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = o4
	if o4 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b7:
	o5 = 0
	aR = Fn8100(m, at)
	a = m.M
	if aR == 0 {
		ho = 0
		j = V
		k = fZ
		l = at
		n = ho
		o = ho
		p = ho
		q = o5
		goto b
	}
	o6 = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[135])))
	Fn = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[71])))
	az = Fn8094(m, aR, at, o7, o7, Fn)
	a = m.M
	if az == 0 {
		o8 = 0
		j = V
		k = fZ
		l = at
		n = o8
		o = o8
		p = aR
		q = o5
		goto b
	}
	if at == V {
		goto eN
	}
	o9 = 0
	Fo = m.G1
	Fp = m.Env.PyDict_SetItemString(m, az, Fo+84701, V)
	a = m.M
	if !(o9 <= Fp) {
		j = V
		k = fZ
		l = at
		n = az
		o = 0
		p = aR
		q = o9
		goto b
	}
eN:
	pa = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < pa {
		goto b8
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = pb
	if pb != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
b8:
	Fq = *(*int32)(unsafe.Add(a, uint32(az)+4))
	Fr = m.G11
	pc = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[136])))
	pe = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[72])))
	if Fq != Fr {
		goto eO
	}
	Fs = m.Env.PyDict_SetItem(m, az, pe, pd)
	a = m.M
	pf = Fs
eP:
	hp = 0
	if hp <= pf {
		goto eQ
	}
	bp = 183
	bq = at
	br = az
	bs = aR
	bt = hp
	goto m
eO:
	Ft = m.Env.PyObject_SetItem(m, az, pe, pd)
	a = m.M
	pf = Ft
	goto eP
eQ:
	Fu = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[135])))
	co = Fn8097(m, aR, Fv, at, az)
	a = m.M
	if co == 0 {
		bp = 182
		bq = at
		br = az
		bs = aR
		bt = hp
		goto m
	}
	Fw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	pg = 0
	ph = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[1])))
	Fy = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[135])))
	Fz = m.Env.PyDict_SetItem(m, Fx, Fy, co)
	a = m.M
	if !(pg <= Fz) {
		j = co
		k = 182
		l = at
		n = az
		o = pg
		p = aR
		q = 0
		goto b
	}
	pi = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < pi {
		goto b9
	}
	pj = pi + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = pj
	if pj != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
b9:
	pk = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < pk {
		goto ca
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = pl
	if pl != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ca:
	pm = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < pm {
		goto cb
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = pn
	if pn != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cb:
	po = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < po {
		goto cc
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = pp
	if pp != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cc:
	FA = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[70])))
	dj = Fn8098(m, FB)
	a = m.M
	if dj == 0 {
		f = 1
		e = b
		g = 186
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dj
	pq = 186
	pr = 0
	W = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if W != 0 {
		goto eR
	}
	ps = 0
	uv = pq
	uw = pr
	ux = dj
	uy = ps
	uz = ps
eS:
	uA = 0
	s = uv
	t = uw
	u = ux
	v = uy
	w = uA
	x = uA
	y = uz
	goto e
eT:
	bX = m.Env.PyDict_New(m)
	a = m.M
	if bX != 0 {
		goto eU
	}
	s = eH
	t = uu
	u = h
	v = c
	w = 0
	x = cw
	y = i
	goto e
eR:
	pt = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < pt {
		goto cd
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = pu
	if pu != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
cd:
	pv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < pv {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = pv + 1
eV:
	A = Fn8099(m, W)
	a = m.M
	if A == 0 {
		hq = 0
		s = pq
		t = pr
		u = W
		v = hq
		w = hq
		x = W
		y = hq
		goto e
	}
	pw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < pw {
		goto ce
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = px
	if px != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ce:
	E = Fn8100(m, A)
	a = m.M
	if E == 0 {
		w1 = 186
		w2 = 0
		w3 = A
		w4 = W
		goto aY
	}
	py = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[137])))
	FC = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[71])))
	r = Fn8094(m, E, A, pz, pz, FC)
	a = m.M
	if r == 0 {
		bp = 186
		bq = E
		br = A
		bs = W
		bt = 0
		goto m
	}
	if A == W {
		goto eW
	}
	pA = 0
	FD = m.G1
	FE = m.Env.PyDict_SetItemString(m, r, FD+84701, W)
	a = m.M
	if FE < pA {
		wX = pA
		wY = W
		goto aZ
	}
eW:
	pB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < pB {
		goto cf
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = pC
	if pC != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
cf:
	pD = 0
	G = m.Env.PyList_New(m, pD)
	a = m.M
	if G != 0 {
		goto eX
	}
	f0 = r
	f1 = 186
	f2 = E
	f3 = A
	f4 = pD
af:
	qB = 0
	j = f0
	k = f1
	l = f2
	n = f3
	o = qB
	p = qB
	q = f4
	goto b
eY:
	He = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	Fn8101(m, bf, bV)
	a = m.M
	qC = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < qC {
		goto cg
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = qD
	if qD != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
cg:
	qE = 0
	qF = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[1])))
	Hg = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[138])))
	Hh = m.Env.PyDict_SetItem(m, Hf, Hg, bV)
	a = m.M
	if qE <= Hh {
		goto eZ
	}
	j = Y
	k = dl
	l = qE
	n = au
	o = bV
	p = 0
	q = ac
	goto b
eX:
	FF = *(*int32)(unsafe.Add(a, uint32(r)+4))
	FG = m.G11
	pE = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[139])))
	pG = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[72])))
	if FF != FG {
		goto e0
	}
	FH = m.Env.PyDict_SetItem(m, r, pG, pF)
	a = m.M
	pH = FH
e1:
	hr = 0
	if hr <= pH {
		goto e2
	}
	j = r
	k = 187
	l = E
	n = A
	o = hr
	p = G
	q = 0
	goto b
e0:
	FI = m.Env.PyObject_SetItem(m, r, pG, pF)
	a = m.M
	pH = FI
	goto e1
e2:
	by = 189
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		j = r
		k = by
		l = E
		n = A
		o = hr
		p = G
		q = 0
		goto b
	}
	pI = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[77])))
	FK = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[46])))
	FL = m.Env.PyDict_SetItem(m, I, FJ, FK)
	a = m.M
	if !(0 <= FL) {
		j = r
		k = by
		l = E
		n = A
		o = 0
		p = G
		q = I
		goto b
	}
	pJ = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[78])))
	FN = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[79])))
	FO = m.Env.PyDict_SetItem(m, I, FM, FN)
	a = m.M
	if !(0 <= FO) {
		j = r
		k = by
		l = E
		n = A
		o = 0
		p = G
		q = I
		goto b
	}
	pK = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[80])))
	FQ = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[81])))
	FR = m.Env.PyDict_SetItem(m, I, FP, FQ)
	a = m.M
	if !(0 <= FR) {
		j = r
		k = by
		l = E
		n = A
		o = 0
		p = G
		q = I
		goto b
	}
	pL = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[72])))
	FT = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[73])))
	FU = m.Env.PyDict_SetItem(m, I, FS, FT)
	a = m.M
	if !(0 <= FU) {
		j = r
		k = by
		l = E
		n = A
		o = 0
		p = G
		q = I
		goto b
	}
	pM = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[82])))
	FW = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[83])))
	FX = m.Env.PyDict_SetItem(m, I, FV, FW)
	a = m.M
	if !(0 <= FX) {
		j = r
		k = by
		l = E
		n = A
		o = 0
		p = G
		q = I
		goto b
	}
	pN = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[84])))
	FZ = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[85])))
	F0 = m.Env.PyDict_SetItem(m, I, FY, FZ)
	a = m.M
	if !(0 <= F0) {
		j = r
		k = by
		l = E
		n = A
		o = 0
		p = G
		q = I
		goto b
	}
	ed = m.G1
	pO = 0
	F1 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[140])))
	F2 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[71])))
	F3 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[1])))
	F4 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[141])))
	aS = Fn8095(m, ed+799488, pO, F1, pO, F2, F3, F4)
	a = m.M
	if aS == 0 {
		j = r
		k = by
		l = E
		n = A
		o = 0
		p = G
		q = I
		goto b
	}
	F5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	F6 = m.Env.PyList_Append(m, G, aS)
	a = m.M
	F7 = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(aS)+64)) = hs
	pP = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < pP {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(hs))) = pP + 1
e3:
	*(*int32)(unsafe.Add(a, uint32(aS)+76)) = I
	ee = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ee {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ee + 1
	if ee == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ee
	if ee != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ag:
	F8 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	F9 = m.G11
	Ga = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[89])))
	if F8 != F9 {
		goto e4
	}
	Gb = m.Env.PyDict_SetItem(m, r, pQ, aS)
	a = m.M
	pR = Gb
e5:
	pS = 0
	if pS <= pR {
		goto e6
	}
	j = r
	k = by
	l = E
	n = A
	o = aS
	p = G
	q = pS
	goto b
e4:
	Gc = m.Env.PyObject_SetItem(m, r, pQ, aS)
	a = m.M
	pR = Gc
	goto e5
e6:
	pT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < pT {
		goto ch
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = pU
	if pU != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ch:
	ef = 199
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		pV = 0
		j = r
		k = ef
		l = E
		n = A
		o = pV
		p = G
		q = pV
		goto b
	}
	pW = 0
	pX = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[77])))
	Ge = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[46])))
	Gf = m.Env.PyDict_SetItem(m, aT, Gd, Ge)
	a = m.M
	if !(pW <= Gf) {
		j = r
		k = ef
		l = E
		n = A
		o = aT
		p = G
		q = pW
		goto b
	}
	pY = 0
	pZ = m.G1
	Gg = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[84])))
	Gh = *(*int32)(unsafe.Add(a, uint32(pZ)+uint32(_consts[143])))
	Gi = m.Env.PyDict_SetItem(m, aT, Gg, Gh)
	a = m.M
	if !(pY <= Gi) {
		j = r
		k = ef
		l = E
		n = A
		o = aT
		p = G
		q = pY
		goto b
	}
	ht = 0
	eg = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[144])))
	Gk = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[71])))
	Gl = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[1])))
	Gm = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[145])))
	bz = Fn8095(m, eg+799504, ht, Gj, ht, Gk, Gl, Gm)
	a = m.M
	if bz == 0 {
		j = r
		k = ef
		l = E
		n = A
		o = aT
		p = G
		q = ht
		goto b
	}
	Gn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = aT
	eh = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < eh {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eh + 1
	if eh == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = eh
	if eh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ah:
	Go = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Gp = m.G11
	Gq = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[93])))
	if Go != Gp {
		goto e7
	}
	Gr = m.Env.PyDict_SetItem(m, r, p0, bz)
	a = m.M
	p1 = Gr
e8:
	if 0 <= p1 {
		goto e9
	}
	j = r
	k = ef
	l = E
	n = A
	o = 0
	p = G
	q = bz
	goto b
e7:
	Gs = m.Env.PyObject_SetItem(m, r, p0, bz)
	a = m.M
	p1 = Gs
	goto e8
e9:
	p2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < p2 {
		goto ci
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = p3
	if p3 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ci:
	Gt = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[137])))
	bU = Fn8097(m, E, Gu, A, r)
	a = m.M
	if bU == 0 {
		wX = 0
		wY = G
		goto aZ
	}
	Gv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	Fn8101(m, G, bU)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < p4 {
		goto cj
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = p5
	if p5 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cj:
	p6 = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[1])))
	Gx = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[137])))
	Gy = m.Env.PyDict_SetItem(m, Gw, Gx, bU)
	a = m.M
	if !(0 <= Gy) {
		K = r
		L = 186
		N = E
		O = A
		P = bU
		goto g
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < p7 {
		goto ck
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = p8
	if p8 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ck:
	p9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < p9 {
		goto cl
	}
	qa = p9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = qa
	if qa != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
cl:
	qb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < qb {
		goto cm
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = qc
	if qc != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cm:
	qd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < qd {
		goto cn
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = qe
	if qe != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cn:
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[70])))
	dk = Fn8098(m, GA)
	a = m.M
	if dk == 0 {
		f = 1
		e = b
		g = 209
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dk
	X = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if X == 0 {
		e1 = 209
		e2 = 0
		e3 = dk
		goto C
	}
	qf = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < qf {
		goto co
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = qg
	if qg != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
co:
	qh = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qh {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = qh + 1
fa:
	Y = Fn8099(m, X)
	a = m.M
	if Y == 0 {
		qi = 0
		bp = 209
		bq = X
		br = X
		bs = qi
		bt = qi
		goto m
	}
	qj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qj {
		goto cp
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = qk
	if qk != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cp:
	dl = 209
	au = Fn8100(m, Y)
	a = m.M
	if au == 0 {
		ql = 0
		dJ = Y
		dK = dl
		dL = X
		dM = ql
		dN = ql
		goto s
	}
	qm = m.G1
	qn = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[138])))
	GB = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[71])))
	ac = Fn8094(m, au, Y, qn, qn, GB)
	a = m.M
	if ac == 0 {
		hu = 0
		j = Y
		k = dl
		l = X
		n = au
		o = hu
		p = hu
		q = hu
		goto b
	}
	if Y == X {
		goto fb
	}
	GC = m.G1
	GD = m.Env.PyDict_SetItemString(m, ac, GC+84701, X)
	a = m.M
	if GD < 0 {
		f0 = Y
		f1 = dl
		f2 = X
		f3 = au
		f4 = ac
		goto af
	}
fb:
	qo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < qo {
		goto cq
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = qp
	if qp != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
cq:
	qq = 0
	bf = m.Env.PyList_New(m, qq)
	a = m.M
	if bf == qq {
		dC = Y
		dD = dl
		dE = au
		dF = ac
		goto u
	}
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		f0 = Y
		f1 = 210
		f2 = bf
		f3 = au
		f4 = ac
		goto af
	}
	qr = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[146])))
	GF = *(*int32)(unsafe.Add(a, uint32(qr)+uint32(_consts[147])))
	GG = m.Env.PyDict_SetItem(m, aI, GE, GF)
	a = m.M
	if GG < 0 {
		goto v
	}
	qs = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[78])))
	GI = *(*int32)(unsafe.Add(a, uint32(qs)+uint32(_consts[79])))
	GJ = m.Env.PyDict_SetItem(m, aI, GH, GI)
	a = m.M
	if GJ < 0 {
		goto v
	}
	qt = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[80])))
	GL = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[81])))
	GM = m.Env.PyDict_SetItem(m, aI, GK, GL)
	a = m.M
	if GM < 0 {
		goto v
	}
	qu = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[82])))
	GO = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[83])))
	GP = m.Env.PyDict_SetItem(m, aI, GN, GO)
	a = m.M
	if GP < 0 {
		goto v
	}
	qv = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[84])))
	GR = *(*int32)(unsafe.Add(a, uint32(qv)+uint32(_consts[85])))
	GS = m.Env.PyDict_SetItem(m, aI, GQ, GR)
	a = m.M
	if GS < 0 {
		goto v
	}
	ei = m.G1
	hv = 0
	GT = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[148])))
	GU = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[71])))
	GV = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[1])))
	GW = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[149])))
	aU = Fn8095(m, ei+799520, hv, GT, hv, GU, GV, GW)
	a = m.M
	if aU == hv {
		goto v
	}
	GX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	GY = m.Env.PyList_Append(m, bf, aU)
	a = m.M
	GZ = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(aU)+64)) = hw
	qw = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < qw {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = qw + 1
fc:
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = aI
	ej = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ej {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej + 1
	if ej == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ej
	if ej != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ai:
	G2 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	G4 = m.G11
	G9 = m.G1
	qx = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[89])))
	if G2 != G4 {
		goto fd
	}
	Ha = m.Env.PyDict_SetItem(m, ac, qx, aU)
	a = m.M
	qy = Ha
fe:
	if 0 <= qy {
		goto ff
	}
	j = Y
	k = 210
	l = bf
	n = au
	o = aU
	p = 0
	q = ac
	goto b
fd:
	Hb = m.Env.PyObject_SetItem(m, ac, qx, aU)
	a = m.M
	qy = Hb
	goto fe
ff:
	qz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < qz {
		goto cr
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = qA
	if qA != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cr:
	Hc = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[138])))
	bV = Fn8097(m, au, Hd, Y, ac)
	a = m.M
	if bV != 0 {
		goto eY
	}
	f0 = Y
	f1 = dl
	f2 = bf
	f3 = au
	f4 = ac
	goto af
eZ:
	qG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < qG {
		goto cs
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = qH
	if qH != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cs:
	qI = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < qI {
		goto ct
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = qJ
	if qJ != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ct:
	qK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < qK {
		goto cu
	}
	qL = qK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = qL
	if qL != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cu:
	qM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qM {
		goto cv
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qN
	if qN != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cv:
	Hi = m.G35
	Hj = m.G27
	dm = m.Env.PyNumber_Or(m, Hj, Hi)
	a = m.M
	if dm == 0 {
		f = 1
		e = b
		g = 221
		goto a
	}
	Hk = m.G77
	dn = m.Env.PyNumber_Or(m, dm, Hk)
	a = m.M
	if dn == 0 {
		ak = dm
		al = 221
		am = 0
		goto h
	}
	qO = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < qO {
		goto cw
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = qP
	if qP != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
cw:
	hx = 0
	qQ = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[1])))
	Hm = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[151])))
	Hn = m.Env.PyDict_SetItem(m, Hl, Hm, dn)
	a = m.M
	if !(hx <= Hn) {
		e1 = 221
		e2 = hx
		e3 = dn
		goto C
	}
	qR = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < qR {
		goto cx
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = qS
	if qS != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
cx:
	Ho = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[29])))
	cp = Fn8098(m, Hp)
	a = m.M
	if cp == 0 {
		f = 1
		e = b
		g = 222
		goto a
	}
	Hq = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[151])))
	do = Fn8098(m, Hr)
	a = m.M
	if do == 0 {
		e1 = 222
		e2 = hx
		e3 = cp
		goto C
	}
	dp = Fn8102(m, cp, do)
	a = m.M
	if dp == 0 {
		qT = 0
		e4 = do
		e5 = 222
		e6 = cp
		e7 = qT
		e8 = qT
		goto B
	}
	qU = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < qU {
		goto cy
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = qV
	if qV != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
cy:
	qW = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < qW {
		goto cz
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = qX
	if qX != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
cz:
	hy = 0
	qY = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[1])))
	Ht = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[152])))
	Hu = m.Env.PyDict_SetItem(m, Hs, Ht, dp)
	a = m.M
	if !(hy <= Hu) {
		dz = 222
		dA = hy
		dB = dp
		goto w
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < qZ {
		goto cA
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = q0
	if q0 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
cA:
	Hv = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[26])))
	cq = Fn8098(m, Hw)
	a = m.M
	if cq == 0 {
		f = 1
		e = b
		g = 223
		goto a
	}
	Hx = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[151])))
	dq = Fn8098(m, Hy)
	a = m.M
	if dq == 0 {
		dz = 223
		dA = hy
		dB = cq
		goto w
	}
	dr = Fn8102(m, cq, dq)
	a = m.M
	if dr == 0 {
		q1 = 0
		a3 = dq
		a4 = 223
		a5 = q1
		a6 = q1
		a7 = cq
		goto l
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < q2 {
		goto cB
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = q3
	if q3 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cB:
	q4 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < q4 {
		goto cC
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = q5
	if q5 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
cC:
	hz = 0
	q6 = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[1])))
	HA = *(*int32)(unsafe.Add(a, uint32(q6)+uint32(_consts[153])))
	HB = m.Env.PyDict_SetItem(m, Hz, HA, dr)
	a = m.M
	if !(hz <= HB) {
		e1 = 223
		e2 = hz
		e3 = dr
		goto C
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < q7 {
		goto cD
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = q8
	if q8 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
cD:
	HC = m.G1
	HD = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[153])))
	cr = Fn8098(m, HD)
	a = m.M
	if cr == 0 {
		f = 1
		e = b
		g = 224
		goto a
	}
	HE = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[152])))
	ds = Fn8098(m, HF)
	a = m.M
	if ds == 0 {
		e1 = 224
		e2 = hz
		e3 = cr
		goto C
	}
	dt = Fn8103(m, cr, ds)
	a = m.M
	if dt == 0 {
		q9 = 0
		e4 = ds
		e5 = 224
		e6 = cr
		e7 = q9
		e8 = q9
		goto B
	}
	ra = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ra {
		goto cE
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = rb
	if rb != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cE:
	rc = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < rc {
		goto cF
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = rd
	if rd != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
cF:
	hA = 0
	re = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[1])))
	HH = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[154])))
	HI = m.Env.PyDict_SetItem(m, HG, HH, dt)
	a = m.M
	if !(hA <= HI) {
		dz = 224
		dA = hA
		dB = dt
		goto w
	}
	rf = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < rf {
		goto cG
	}
	rg = rf + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = rg
	if rg != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
cG:
	HJ = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[70])))
	du = Fn8098(m, HK)
	a = m.M
	if du == 0 {
		f = 1
		e = b
		g = 227
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = du
	ad = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ad == 0 {
		dz = 227
		dA = hA
		dB = du
		goto w
	}
	rh = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < rh {
		goto cH
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = ri
	if ri != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
cH:
	rj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < rj {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = rj + 1
fg:
	f5 = 227
	ae = Fn8099(m, ad)
	a = m.M
	if ae == 0 {
		ia = ad
		wP = f5
		goto a1
	}
	rk = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < rk {
		goto cI
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = rl
	if rl != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cI:
	hB = 0
	aA = Fn8100(m, ae)
	a = m.M
	if aA == hB {
		gk = ad
		gl = f5
		gm = hB
		gn = ae
		goto H
	}
	rm = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[155])))
	HL = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[71])))
	D = Fn8094(m, aA, ae, rn, rn, HL)
	a = m.M
	if D == 0 {
		K = ad
		L = f5
		N = hB
		O = ae
		P = aA
		goto g
	}
	if ae == ad {
		goto fh
	}
	ro = 0
	HM = m.G1
	HN = m.Env.PyDict_SetItemString(m, D, HM+84701, ad)
	a = m.M
	if HN < ro {
		a0 = ad
		a1 = f5
		a2 = ro
		goto k
	}
fh:
	rp = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < rp {
		goto cJ
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = rq
	if rq != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cJ:
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA == 0 {
		goto a2
	}
	rr = 0
	rs = 227
	rt = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[156])))
	HP = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[153])))
	HQ = m.Env.PyDict_SetItem(m, bA, HO, HP)
	a = m.M
	if HQ < rr {
		a0 = bA
		a1 = rs
		a2 = rr
		goto k
	}
	HR = *(*int32)(unsafe.Add(a, uint32(D)+4))
	HS = m.G11
	HT = m.G1
	ru = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[74])))
	if HR != HS {
		goto fi
	}
	HU = m.Env.PyDict_SetItem(m, D, ru, bA)
	a = m.M
	rv = HU
fj:
	rw = 0
	if rv < rw {
		a0 = bA
		a1 = rs
		a2 = rw
		goto k
	}
	rx = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < rx {
		goto cK
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = ry
	if ry != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cK:
	J = m.Env.PyDict_New(m)
	a = m.M
	if J != 0 {
		goto fk
	}
	eZ = 230
	e0 = 0
	goto D
fi:
	HV = m.Env.PyObject_SetItem(m, D, ru, bA)
	a = m.M
	rv = HV
	goto fj
fk:
	rz = 0
	cs = 230
	rA = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[77])))
	HX = *(*int32)(unsafe.Add(a, uint32(rA)+uint32(_consts[154])))
	HY = m.Env.PyDict_SetItem(m, J, HW, HX)
	a = m.M
	if HY < rz {
		a0 = J
		a1 = cs
		a2 = rz
		goto k
	}
	rB = 0
	rC = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[78])))
	H0 = *(*int32)(unsafe.Add(a, uint32(rC)+uint32(_consts[79])))
	H1 = m.Env.PyDict_SetItem(m, J, HZ, H0)
	a = m.M
	if H1 < rB {
		a0 = J
		a1 = cs
		a2 = rB
		goto k
	}
	rD = 0
	rE = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[80])))
	H3 = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[81])))
	H4 = m.Env.PyDict_SetItem(m, J, H2, H3)
	a = m.M
	if H4 < rD {
		a0 = J
		a1 = cs
		a2 = rD
		goto k
	}
	rF = 0
	rG = m.G1
	H5 = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[72])))
	H6 = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[73])))
	H7 = m.Env.PyDict_SetItem(m, J, H5, H6)
	a = m.M
	if H7 < rF {
		a0 = J
		a1 = cs
		a2 = rF
		goto k
	}
	rH = 0
	rI = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[82])))
	H9 = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[83])))
	Ia = m.Env.PyDict_SetItem(m, J, H8, H9)
	a = m.M
	if Ia < rH {
		a0 = J
		a1 = cs
		a2 = rH
		goto k
	}
	rJ = 0
	rK = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[84])))
	Ic = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[85])))
	Id = m.Env.PyDict_SetItem(m, J, Ib, Ic)
	a = m.M
	if Id < rJ {
		a0 = J
		a1 = cs
		a2 = rJ
		goto k
	}
	ek = m.G1
	hC = 0
	Ie = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[157])))
	If = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[71])))
	Ig = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[1])))
	Ih = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[158])))
	bg = Fn8095(m, ek+799536, hC, Ie, hC, If, Ig, Ih)
	a = m.M
	if bg == hC {
		wM = J
		wN = cs
		goto a3
	}
	Ii = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bg)
	a = m.M
	Ij = m.G1
	hD = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(bg)+64)) = hD
	rL = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < rL {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = rL + 1
fl:
	*(*int32)(unsafe.Add(a, uint32(bg)+76)) = J
	el = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < el {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = el + 1
	if el == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = el
	if el != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aj:
	Ik = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Il = m.G11
	Im = m.G1
	rM = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[89])))
	if Ik != Il {
		goto fm
	}
	In = m.Env.PyDict_SetItem(m, D, rM, bg)
	a = m.M
	rN = In
fn:
	rO = 0
	if rO <= rN {
		goto fo
	}
	wJ = 230
	wK = bg
	wL = rO
	goto a4
fm:
	Io = m.Env.PyObject_SetItem(m, D, rM, bg)
	a = m.M
	rN = Io
	goto fn
fo:
	rP = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < rP {
		goto cL
	}
	rQ = rP + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = rQ
	if rQ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
cL:
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		eZ = 247
		e0 = 0
		goto D
	}
	rR = 0
	hE = 247
	rS = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[129])))
	Iq = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[66])))
	Ir = m.Env.PyDict_SetItem(m, aV, Ip, Iq)
	a = m.M
	if Ir < rR {
		b0 = hE
		b1 = rR
		b2 = aV
		goto q
	}
	rT = 0
	rU = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[84])))
	It = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[85])))
	Iu = m.Env.PyDict_SetItem(m, aV, Is, It)
	a = m.M
	if Iu < rT {
		b0 = hE
		b1 = rT
		b2 = aV
		goto q
	}
	hF = 0
	em = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[159])))
	Iw = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[71])))
	Ix = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[1])))
	Iy = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[160])))
	bB = Fn8095(m, em+799552, 8, Iv, hF, Iw, Ix, Iy)
	a = m.M
	if bB == hF {
		b0 = hE
		b1 = hF
		b2 = aV
		goto q
	}
	Iz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = aV
	en = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < en {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = en + 1
	if en == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = en
	if en != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
ak:
	IA = *(*int32)(unsafe.Add(a, uint32(D)+4))
	IB = m.G11
	IC = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[161])))
	if IA != IB {
		goto fp
	}
	ID = m.Env.PyDict_SetItem(m, D, rV, bB)
	a = m.M
	rW = ID
fq:
	rX = 0
	if rX <= rW {
		goto fr
	}
	h7 = bB
	h8 = 247
	h9 = rX
	goto S
fp:
	IE = m.Env.PyObject_SetItem(m, D, rV, bB)
	a = m.M
	rW = IE
	goto fq
fr:
	rY = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < rY {
		goto cM
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = rZ
	if rZ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cM:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		eZ = 253
		e0 = 0
		goto D
	}
	r0 = 0
	hG = 253
	r1 = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[124])))
	IG = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[69])))
	IH = m.Env.PyDict_SetItem(m, aW, IF, IG)
	a = m.M
	if IH < r0 {
		a0 = aW
		a1 = hG
		a2 = r0
		goto k
	}
	r2 = 0
	r3 = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[84])))
	IJ = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[85])))
	IK = m.Env.PyDict_SetItem(m, aW, II, IJ)
	a = m.M
	if IK < r2 {
		a0 = aW
		a1 = hG
		a2 = r2
		goto k
	}
	eo = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[162])))
	r4 = 0
	IM = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[71])))
	IN = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[1])))
	IO = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[163])))
	bC = Fn8095(m, eo+799568, 8, IL, r4, IM, IN, IO)
	a = m.M
	if bC == r4 {
		wM = aW
		wN = hG
		goto a3
	}
	IP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = aW
	ep = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ep {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ep + 1
	if ep == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = ep
	if ep != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
al:
	IQ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	IR = m.G11
	IS = m.G1
	r5 = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[164])))
	if IQ != IR {
		goto fs
	}
	IT = m.Env.PyDict_SetItem(m, D, r5, bC)
	a = m.M
	r6 = IT
ft:
	r7 = 0
	if r7 <= r6 {
		goto fu
	}
	wJ = 253
	wK = bC
	wL = r7
	goto a4
fs:
	IU = m.Env.PyObject_SetItem(m, D, r5, bC)
	a = m.M
	r6 = IU
	goto ft
fu:
	r8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < r8 {
		goto cN
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = r9
	if r9 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cN:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		eZ = 264
		e0 = 0
		goto D
	}
	sa = 0
	eq = 264
	sb = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[128])))
	IW = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[67])))
	IX = m.Env.PyDict_SetItem(m, ai, IV, IW)
	a = m.M
	if IX < sa {
		b0 = eq
		b1 = sa
		b2 = ai
		goto q
	}
	sc = 0
	sd = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[129])))
	IZ = *(*int32)(unsafe.Add(a, uint32(sd)+uint32(_consts[66])))
	I0 = m.Env.PyDict_SetItem(m, ai, IY, IZ)
	a = m.M
	if I0 < sc {
		b0 = eq
		b1 = sc
		b2 = ai
		goto q
	}
	se = 0
	sf = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[124])))
	I2 = *(*int32)(unsafe.Add(a, uint32(sf)+uint32(_consts[69])))
	I3 = m.Env.PyDict_SetItem(m, ai, I1, I2)
	a = m.M
	if I3 < se {
		b0 = eq
		b1 = se
		b2 = ai
		goto q
	}
	sg = 0
	sh = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[84])))
	I5 = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[85])))
	I6 = m.Env.PyDict_SetItem(m, ai, I4, I5)
	a = m.M
	if I6 < sg {
		b0 = eq
		b1 = sg
		b2 = ai
		goto q
	}
	hH = 0
	er = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[165])))
	I8 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[71])))
	I9 = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[1])))
	Ja = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[166])))
	bD = Fn8095(m, er+799584, 8, I7, hH, I8, I9, Ja)
	a = m.M
	if bD == hH {
		b0 = eq
		b1 = hH
		b2 = ai
		goto q
	}
	Jb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = ai
	es = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < es {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = es + 1
	if es == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = es
	if es != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
am:
	Jc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	Jd = m.G11
	Je = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[132])))
	if Jc != Jd {
		goto fv
	}
	Jf = m.Env.PyDict_SetItem(m, D, si, bD)
	a = m.M
	sj = Jf
fw:
	sk = 0
	if sk <= sj {
		goto fx
	}
	h7 = bD
	h8 = 264
	h9 = sk
	goto S
fv:
	Jg = m.Env.PyObject_SetItem(m, D, si, bD)
	a = m.M
	sj = Jg
	goto fw
fx:
	sl = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < sl {
		goto cO
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = sm
	if sm != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cO:
	Jh = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[155])))
	ct = Fn8097(m, aA, Ji, ae, D)
	a = m.M
	if ct == 0 {
		goto a2
	}
	Jj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	sn = 0
	so = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[1])))
	Jl = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[155])))
	Jm = m.Env.PyDict_SetItem(m, Jk, Jl, ct)
	a = m.M
	if !(sn <= Jm) {
		h7 = ct
		h8 = 227
		h9 = sn
		goto S
	}
	sp = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < sp {
		goto cP
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = sq
	if sq != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cP:
	sr = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < sr {
		goto cQ
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ss
	if ss != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cQ:
	st = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < st {
		goto cR
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = su
	if su != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cR:
	sv = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < sv {
		goto cS
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = sw
	if sw != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cS:
	Jn = m.G16
	Jo = *(*int32)(unsafe.Add(a, uint32(Jn)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Jo
	Z = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if Z == 0 {
		f = 1
		e = b
		g = 293
		goto a
	}
	sx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < sx {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = sx + 1
fy:
	hI = 293
	av = Fn8099(m, Z)
	a = m.M
	if av == 0 {
		hJ = 0
		b3 = hI
		b4 = hJ
		b5 = Z
		b6 = hJ
		b7 = hJ
		b8 = Z
		goto z
	}
	sy = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < sy {
		goto cT
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = sz
	if sz != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cT:
	sA = 0
	aX = Fn8100(m, av)
	a = m.M
	if aX == 0 {
		wS = hI
		wT = sA
		wU = Z
		wV = av
		goto a0
	}
	sB = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[167])))
	Jp = *(*int32)(unsafe.Add(a, uint32(sB)+uint32(_consts[71])))
	aB = Fn8094(m, aX, av, sC, sC, Jp)
	a = m.M
	if aB == 0 {
		b3 = hI
		b4 = sA
		b5 = Z
		b6 = av
		b7 = 0
		b8 = aX
		goto z
	}
	if av == Z {
		goto fz
	}
	sD = 0
	Jq = m.G1
	Jr = m.Env.PyDict_SetItemString(m, aB, Jq+84701, Z)
	a = m.M
	if !(sD <= Jr) {
		j = aB
		k = 293
		l = 0
		n = Z
		o = av
		p = sD
		q = aX
		goto b
	}
fz:
	sE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < sE {
		goto cU
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = sF
	if sF != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cU:
	et = 294
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		wI = et
		goto a5
	}
	sG = 0
	sH = m.G1
	Js = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[77])))
	Jt = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[102])))
	Ju = m.Env.PyDict_SetItem(m, aY, Js, Jt)
	a = m.M
	if Ju < sG {
		gh = et
		gi = sG
		gj = aY
		goto I
	}
	sI = 0
	sJ = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[84])))
	Jw = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[85])))
	Jx = m.Env.PyDict_SetItem(m, aY, Jv, Jw)
	a = m.M
	if Jx < sI {
		gh = et
		gi = sI
		gj = aY
		goto I
	}
	f6 = 0
	eu = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[168])))
	Jz = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[71])))
	JA = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[1])))
	JB = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[169])))
	bh = Fn8095(m, eu+799600, f6, Jy, f6, Jz, JA, JB)
	a = m.M
	if bh == f6 {
		gh = et
		gi = f6
		gj = aY
		goto I
	}
	JC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	JD = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(bh)+64)) = hK
	sK = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < sK {
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = sK + 1
fA:
	*(*int32)(unsafe.Add(a, uint32(bh)+76)) = aY
	ev = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ev {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ev + 1
	if ev == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ev
	if ev != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
an:
	JE = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	JF = m.G11
	JG = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[89])))
	if JE != JF {
		goto fB
	}
	JH = m.Env.PyDict_SetItem(m, aB, sL, bh)
	a = m.M
	sM = JH
fC:
	sN = 0
	if sN <= sM {
		goto fD
	}
	j = aB
	k = et
	l = bh
	n = sN
	o = av
	p = 0
	q = aX
	goto b
fB:
	JI = m.Env.PyObject_SetItem(m, aB, sL, bh)
	a = m.M
	sM = JI
	goto fC
fD:
	sO = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < sO {
		goto cV
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = sP
	if sP != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cV:
	sQ = 293
	JJ = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[167])))
	cu = Fn8097(m, aX, JK, av, aB)
	a = m.M
	if cu == 0 {
		wI = sQ
		goto a5
	}
	JL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	sR = 0
	sS = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[1])))
	JN = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[167])))
	JO = m.Env.PyDict_SetItem(m, JM, JN, cu)
	a = m.M
	if JO < sR {
		gh = sQ
		gi = cu
		gj = sR
		goto I
	}
	sT = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < sT {
		goto cW
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = sU
	if sU != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
cW:
	sV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < sV {
		goto cX
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = sW
	if sW != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cX:
	sX = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < sX {
		goto cY
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = sY
	if sY != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
cY:
	sZ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < sZ {
		goto cZ
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = s0
	if s0 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cZ:
	JP = m.G16
	JQ = *(*int32)(unsafe.Add(a, uint32(JP)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JQ
	aa = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aa == 0 {
		f = 1
		e = b
		g = 298
		goto a
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < s1 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = s1 + 1
fE:
	aC = Fn8099(m, aa)
	a = m.M
	if aC == 0 {
		s2 = 0
		fn = ag
		fo = b
		fp = 298
		fq = s2
		fr = aa
		fs = s2
		ft = aa
		goto aL
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < s3 {
		goto c0
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s4
	if s4 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
c0:
	s5 = 0
	bi = Fn8100(m, aC)
	a = m.M
	if bi == 0 {
		e4 = aC
		e5 = 298
		e6 = s5
		e7 = aa
		e8 = 0
		goto B
	}
	s6 = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[171])))
	JR = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[71])))
	aJ = Fn8094(m, bi, aC, s7, s7, JR)
	a = m.M
	if aJ == 0 {
		s8 = 0
		j = aC
		k = 298
		l = s8
		n = s5
		o = aa
		p = s8
		q = bi
		goto b
	}
	if aC == aa {
		goto fF
	}
	s9 = 0
	JS = m.G1
	JT = m.Env.PyDict_SetItemString(m, aJ, JS+84701, aa)
	a = m.M
	if !(s9 <= JT) {
		h4 = 298
		h5 = s9
		h6 = aa
		goto T
	}
fF:
	ta = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ta {
		goto c1
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = tb
	if tb != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
c1:
	hL = 299
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		wF = hL
		wG = 0
		goto a6
	}
	tc = 0
	td = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[172])))
	JV = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[79])))
	JW = m.Env.PyDict_SetItem(m, bE, JU, JV)
	a = m.M
	if JW < tc {
		h3 = tc
		goto U
	}
	te = 0
	tf = m.G1
	JX = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[84])))
	JY = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[85])))
	JZ = m.Env.PyDict_SetItem(m, bE, JX, JY)
	a = m.M
	if JZ < te {
		h3 = te
		goto U
	}
	f7 = 0
	ew = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[173])))
	J1 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[71])))
	J2 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[1])))
	J3 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[174])))
	bF = Fn8095(m, ew+799616, f7, J0, f7, J1, J2, J3)
	a = m.M
	if bF == f7 {
		h3 = f7
		goto U
	}
	J4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = bE
	ex = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ex {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ex + 1
	if ex == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = ex
	if ex != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ao:
	J5 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	J6 = m.G11
	J7 = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[89])))
	if J5 != J6 {
		goto fG
	}
	J8 = m.Env.PyDict_SetItem(m, aJ, tg, bF)
	a = m.M
	th = J8
fH:
	if 0 <= th {
		goto fI
	}
	ti = 0
	j = aC
	k = hL
	l = aJ
	n = bF
	o = ti
	p = ti
	q = bi
	goto b
fG:
	J9 = m.Env.PyObject_SetItem(m, aJ, tg, bF)
	a = m.M
	th = J9
	goto fH
fI:
	tj = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < tj {
		goto c2
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = tk
	if tk != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
c2:
	Ka = m.G1
	Kb = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[171])))
	cv = Fn8097(m, bi, Kb, aC, aJ)
	a = m.M
	if cv == 0 {
		wF = 298
		wG = 0
		goto a6
	}
	Kc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	tl = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[1])))
	Ke = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[171])))
	Kf = m.Env.PyDict_SetItem(m, Kd, Ke, cv)
	a = m.M
	if !(0 <= Kf) {
		h4 = 298
		h5 = cv
		h6 = 0
		goto T
	}
	tm = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < tm {
		goto c3
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = tn
	if tn != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
c3:
	to = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < to {
		goto c4
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = tp
	if tp != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
c4:
	tq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < tq {
		goto c5
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = tr
	if tr != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
c5:
	ts = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ts {
		goto c6
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = tt
	if tt != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
c6:
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		f = 1
		e = b
		g = 303
		goto a
	}
	tu = 0
	tv = 303
	tw = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[108])))
	Kh = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[175])))
	Ki = m.Env.PyDict_SetItem(m, bj, Kg, Kh)
	a = m.M
	if Ki < tu {
		wD = tu
		goto a7
	}
	tx = 0
	ty = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[84])))
	Kk = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[176])))
	Kl = m.Env.PyDict_SetItem(m, bj, Kj, Kk)
	a = m.M
	if Kl < tx {
		wD = tx
		goto a7
	}
	hM = 0
	ey = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[177])))
	Kn = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[71])))
	Ko = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[1])))
	Kp = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[178])))
	bW = Fn8095(m, ey+799632, hM, Km, hM, Kn, Ko, Kp)
	a = m.M
	if bW == 0 {
		tz = 0
		e4 = bj
		e5 = tv
		e6 = hM
		e7 = tz
		e8 = tz
		goto B
	}
	Kq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+76)) = bj
	ez = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ez {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ez + 1
	if ez == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = ez
	if ez != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ap:
	hN = 0
	tA = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[1])))
	Ks = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[177])))
	Kt = m.Env.PyDict_SetItem(m, Kr, Ks, bW)
	a = m.M
	if !(hN <= Kt) {
		dz = 303
		dA = hN
		dB = bW
		goto w
	}
	tB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < tB {
		goto c7
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = tC
	if tC != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
c7:
	Ku = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[70])))
	dv = Fn8098(m, Kv)
	a = m.M
	if dv == 0 {
		f = 1
		e = b
		g = 323
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dv
	af = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if af == 0 {
		dz = 323
		dA = hN
		dB = dv
		goto w
	}
	tD = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < tD {
		goto c8
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = tE
	if tE != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
c8:
	tF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < tF {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = tF + 1
fJ:
	f8 = 323
	h = Fn8099(m, af)
	a = m.M
	if h == 0 {
		ia = af
		wP = f8
		goto a1
	}
	tG = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < tG {
		goto c9
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = tH
	if tH != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
c9:
	i = Fn8100(m, h)
	a = m.M
	if i == 0 {
		f9 = 0
		j = af
		k = f8
		l = h
		n = f9
		o = f9
		p = f9
		q = f9
		goto b
	}
	tI = m.G1
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[179])))
	Kw = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[71])))
	c = Fn8094(m, i, h, tJ, tJ, Kw)
	a = m.M
	if c == 0 {
		aE = af
		aF = f8
		aG = h
		aH = i
		goto j
	}
	if h == af {
		goto fK
	}
	Kx = m.G1
	Ky = m.Env.PyDict_SetItemString(m, c, Kx+84701, af)
	a = m.M
	if Ky < 0 {
		K = af
		L = f8
		N = h
		O = c
		P = i
		goto g
	}
fK:
	tK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < tK {
		goto da
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = tL
	if tL != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
da:
	Kz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	KA = m.G11
	tM = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[180])))
	tO = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[181])))
	if Kz != KA {
		goto fL
	}
	KB = m.Env.PyDict_SetItem(m, c, tO, tN)
	a = m.M
	tP = KB
fM:
	tQ = 0
	if tQ <= tP {
		goto fN
	}
	bp = 324
	bq = h
	br = c
	bs = tQ
	bt = i
	goto m
fL:
	KC = m.Env.PyObject_SetItem(m, c, tO, tN)
	a = m.M
	tP = KC
	goto fM
fN:
	KD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	KE = m.G11
	tR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[182])))
	tT = *(*int32)(unsafe.Add(a, uint32(tR)+uint32(_consts[183])))
	if KD != KE {
		goto fO
	}
	KF = m.Env.PyDict_SetItem(m, c, tT, tS)
	a = m.M
	tU = KF
fP:
	hO = 0
	if hO <= tU {
		goto fQ
	}
	bp = 325
	bq = h
	br = c
	bs = hO
	bt = i
	goto m
fO:
	KG = m.Env.PyObject_SetItem(m, c, tT, tS)
	a = m.M
	tU = KG
	goto fP
fQ:
	F = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if F == 0 {
		bp = 327
		bq = h
		br = c
		bs = hO
		bt = i
		goto m
	}
	bk = 327
	tV = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[108])))
	KI = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[175])))
	KJ = m.Env.PyDict_SetItem(m, F, KH, KI)
	a = m.M
	if KJ < 0 {
		K = F
		L = bk
		N = h
		O = c
		P = i
		goto g
	}
	tW = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[78])))
	KL = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[79])))
	KM = m.Env.PyDict_SetItem(m, F, KK, KL)
	a = m.M
	if KM < 0 {
		K = F
		L = bk
		N = h
		O = c
		P = i
		goto g
	}
	tX = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[80])))
	KO = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[81])))
	KP = m.Env.PyDict_SetItem(m, F, KN, KO)
	a = m.M
	if KP < 0 {
		K = F
		L = bk
		N = h
		O = c
		P = i
		goto g
	}
	tY = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[72])))
	KR = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[73])))
	KS = m.Env.PyDict_SetItem(m, F, KQ, KR)
	a = m.M
	if KS < 0 {
		K = F
		L = bk
		N = h
		O = c
		P = i
		goto g
	}
	tZ = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[82])))
	KU = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[83])))
	KV = m.Env.PyDict_SetItem(m, F, KT, KU)
	a = m.M
	if KV < 0 {
		K = F
		L = bk
		N = h
		O = c
		P = i
		goto g
	}
	t0 = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[184])))
	KX = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[73])))
	KY = m.Env.PyDict_SetItem(m, F, KW, KX)
	a = m.M
	if KY < 0 {
		K = F
		L = bk
		N = h
		O = c
		P = i
		goto g
	}
	t1 = m.G1
	KZ = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[185])))
	K0 = *(*int32)(unsafe.Add(a, uint32(t1)+uint32(_consts[186])))
	K1 = m.Env.PyDict_SetItem(m, F, KZ, K0)
	a = m.M
	if K1 < 0 {
		K = F
		L = bk
		N = h
		O = c
		P = i
		goto g
	}
	t2 = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[187])))
	K3 = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[102])))
	K4 = m.Env.PyDict_SetItem(m, F, K2, K3)
	a = m.M
	if K4 < 0 {
		K = F
		L = bk
		N = h
		O = c
		P = i
		goto g
	}
	t3 = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[84])))
	K6 = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[85])))
	K7 = m.Env.PyDict_SetItem(m, F, K5, K6)
	a = m.M
	if K7 < 0 {
		K = F
		L = bk
		N = h
		O = c
		P = i
		goto g
	}
	eA = m.G1
	hP = 0
	K8 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[188])))
	K9 = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[71])))
	La = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[1])))
	Lb = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[189])))
	bl = Fn8095(m, eA+799648, hP, K8, hP, K9, La, Lb)
	a = m.M
	if bl == hP {
		K = F
		L = bk
		N = h
		O = c
		P = i
		goto g
	}
	Lc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	Ld = m.G1
	hQ = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(bl)+64)) = hQ
	t4 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < t4 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = t4 + 1
fR:
	*(*int32)(unsafe.Add(a, uint32(bl)+76)) = F
	eB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eB {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eB + 1
	if eB == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = eB
	if eB != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aq:
	Le = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Lf = m.G11
	Lg = m.G1
	t5 = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[89])))
	if Le != Lf {
		goto fS
	}
	Lh = m.Env.PyDict_SetItem(m, c, t5, bl)
	a = m.M
	t6 = Lh
fT:
	t7 = 0
	if t7 <= t6 {
		goto fU
	}
	s = 327
	t = 0
	u = h
	v = c
	w = bl
	x = t7
	y = i
	goto e
fS:
	Li = m.Env.PyObject_SetItem(m, c, t5, bl)
	a = m.M
	t6 = Li
	goto fT
fU:
	t8 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < t8 {
		goto db
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = t9
	if t9 != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
db:
	ua = 358
	bG = m.Env.PyDict_New(m)
	a = m.M
	if bG == 0 {
		bo = ua
		goto n
	}
	ub = 0
	uc = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[185])))
	Lk = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[191])))
	Ll = m.Env.PyDict_SetItem(m, bG, Lj, Lk)
	a = m.M
	if Ll < ub {
		h2 = ub
		goto V
	}
	ud = 0
	ue = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[84])))
	Ln = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[85])))
	Lo = m.Env.PyDict_SetItem(m, bG, Lm, Ln)
	a = m.M
	if Lo < ud {
		h2 = ud
		goto V
	}
	ga = 0
	eC = m.G1
	Lp = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[192])))
	Lq = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[71])))
	Lr = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[1])))
	Ls = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[193])))
	bH = Fn8095(m, eC+799664, ga, Lp, ga, Lq, Lr, Ls)
	a = m.M
	if bH == ga {
		h2 = ga
		goto V
	}
	Lt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = bG
	eD = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < eD {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eD + 1
	if eD == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = eD
	if eD != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ar:
	Lu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Lv = m.G11
	Lw = m.G1
	uf = *(*int32)(unsafe.Add(a, uint32(Lw)+uint32(_consts[194])))
	if Lu != Lv {
		goto fV
	}
	Lx = m.Env.PyDict_SetItem(m, c, uf, bH)
	a = m.M
	ug = Lx
fW:
	uh = 0
	if uh <= ug {
		goto fX
	}
	j = bH
	k = 358
	l = h
	n = c
	o = 0
	p = uh
	q = i
	goto b
fV:
	Ly = m.Env.PyObject_SetItem(m, c, uf, bH)
	a = m.M
	ug = Ly
	goto fW
fX:
	ui = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ui {
		goto dc
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = uj
	if uj != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
dc:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		bp = 368
		bq = h
		br = c
		bs = 0
		bt = i
		goto m
	}
	eE = 368
	uk = m.G1
	Lz = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[128])))
	LA = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[67])))
	LB = m.Env.PyDict_SetItem(m, aj, Lz, LA)
	a = m.M
	if LB < 0 {
		K = aj
		L = eE
		N = h
		O = c
		P = i
		goto g
	}
	ul = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[129])))
	LD = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[66])))
	LE = m.Env.PyDict_SetItem(m, aj, LC, LD)
	a = m.M
	if LE < 0 {
		K = aj
		L = eE
		N = h
		O = c
		P = i
		goto g
	}
	um = m.G1
	LF = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[124])))
	LG = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[69])))
	LH = m.Env.PyDict_SetItem(m, aj, LF, LG)
	a = m.M
	if LH < 0 {
		K = aj
		L = eE
		N = h
		O = c
		P = i
		goto g
	}
	un = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[84])))
	LJ = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[85])))
	LK = m.Env.PyDict_SetItem(m, aj, LI, LJ)
	a = m.M
	if LK < 0 {
		K = aj
		L = eE
		N = h
		O = c
		P = i
		goto g
	}
	eF = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[195])))
	uo = 0
	LM = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[71])))
	LN = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[1])))
	LO = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[196])))
	bI = Fn8095(m, eF+799680, 8, LL, uo, LM, LN, LO)
	a = m.M
	if bI == uo {
		K = aj
		L = eE
		N = h
		O = c
		P = i
		goto g
	}
	LP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+76)) = aj
	eG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eG {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eG + 1
	if eG == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eG
	if eG != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
as:
	LQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	LR = m.G11
	LS = m.G1
	up = *(*int32)(unsafe.Add(a, uint32(LS)+uint32(_consts[132])))
	if LQ != LR {
		goto fY
	}
	LT = m.Env.PyDict_SetItem(m, c, up, bI)
	a = m.M
	uq = LT
fZ:
	ur = 0
	if ur <= uq {
		goto f0
	}
	s = 368
	t = 0
	u = h
	v = c
	w = bI
	x = ur
	y = i
	goto e
fY:
	LU = m.Env.PyObject_SetItem(m, c, up, bI)
	a = m.M
	uq = LU
	goto fZ
f0:
	us = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < us {
		goto dd
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ut
	if ut != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
dd:
	eH = 443
	uu = 0
	LV = m.G1
	LW = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[34])))
	cw = Fn8098(m, LW)
	a = m.M
	if cw != 0 {
		goto eT
	}
	uv = eH
	uw = uu
	ux = h
	uy = c
	uz = i
	goto eS
eU:
	uB = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[84])))
	LY = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[197])))
	LZ = m.Env.PyDict_SetItem(m, bX, LX, LY)
	a = m.M
	if LZ < 0 {
		goto a8
	}
	eI = m.G1
	L0 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[198])))
	uC = 0
	L3 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[71])))
	L5 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[1])))
	L7 = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[199])))
	cx = Fn8095(m, eI+799696, 8, L0, uC, L3, L5, L7)
	a = m.M
	if cx == uC {
		goto a8
	}
	Ma = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+76)) = bX
	eJ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < eJ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eJ + 1
	if eJ == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = eJ
	if eJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cx
	cy = Fn8096(m, cw, b+52, -2147483647)
	a = m.M
	uD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < uD {
		goto de
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = uE
	if uE != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
de:
	uF = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < uF {
		goto df
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = uG
	if uG != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
df:
	if cy == 0 {
		bo = eH
		goto n
	}
	Mb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Mc = m.G11
	Md = m.G1
	uH = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[200])))
	if Mb != Mc {
		goto f1
	}
	Me = m.Env.PyDict_SetItem(m, c, uH, cy)
	a = m.M
	uI = Me
f2:
	uJ = 0
	if uJ <= uI {
		goto f3
	}
	s = eH
	t = uJ
	u = h
	v = c
	w = cy
	x = 0
	y = i
	goto e
f1:
	Mf = m.Env.PyObject_SetItem(m, c, uH, cy)
	a = m.M
	uI = Mf
	goto f2
f3:
	uK = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < uK {
		goto dg
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = uL
	if uL != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
dg:
	hR = 458
	aZ = m.Env.PyDict_New(m)
	a = m.M
	if aZ == 0 {
		bo = hR
		goto n
	}
	uM = 0
	uN = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[124])))
	Mh = *(*int32)(unsafe.Add(a, uint32(uN)+uint32(_consts[69])))
	Mi = m.Env.PyDict_SetItem(m, aZ, Mg, Mh)
	a = m.M
	if Mi < uM {
		eY = uM
		goto E
	}
	uO = 0
	uP = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[201])))
	Mk = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[111])))
	Ml = m.Env.PyDict_SetItem(m, aZ, Mj, Mk)
	a = m.M
	if Ml < uO {
		eY = uO
		goto E
	}
	uQ = 0
	uR = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[202])))
	Mn = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[203])))
	Mo = m.Env.PyDict_SetItem(m, aZ, Mm, Mn)
	a = m.M
	if Mo < uQ {
		eY = uQ
		goto E
	}
	uS = 0
	uT = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[84])))
	Mq = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[85])))
	Mr = m.Env.PyDict_SetItem(m, aZ, Mp, Mq)
	a = m.M
	if Mr < uS {
		eY = uS
		goto E
	}
	hS = 0
	eK = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[204])))
	Mt = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[71])))
	Mu = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[1])))
	Mv = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[205])))
	bJ = Fn8095(m, eK+799712, 8, Ms, hS, Mt, Mu, Mv)
	a = m.M
	if bJ == hS {
		eY = hS
		goto E
	}
	Mw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = aZ
	eL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < eL {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eL + 1
	if eL == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = eL
	if eL != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
au:
	Mx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	My = m.G11
	Mz = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[206])))
	if Mx != My {
		goto f4
	}
	MA = m.Env.PyDict_SetItem(m, c, uU, bJ)
	a = m.M
	uV = MA
f5:
	uW = 0
	if uW <= uV {
		goto f6
	}
	s = hR
	t = uW
	u = h
	v = c
	w = 0
	x = bJ
	y = i
	goto e
f4:
	MB = m.Env.PyObject_SetItem(m, c, uU, bJ)
	a = m.M
	uV = MB
	goto f5
f6:
	uX = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < uX {
		goto dh
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = uY
	if uY != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
dh:
	hT = 476
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		bo = hT
		goto n
	}
	uZ = 0
	u0 = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[124])))
	MD = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[69])))
	ME = m.Env.PyDict_SetItem(m, aD, MC, MD)
	a = m.M
	if ME < uZ {
		cC = uZ
		goto r
	}
	u1 = 0
	u2 = m.G1
	MF = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[207])))
	MG = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[79])))
	MH = m.Env.PyDict_SetItem(m, aD, MF, MG)
	a = m.M
	if MH < u1 {
		cC = u1
		goto r
	}
	u3 = 0
	u4 = m.G1
	MI = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[208])))
	MJ = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[79])))
	MK = m.Env.PyDict_SetItem(m, aD, MI, MJ)
	a = m.M
	if MK < u3 {
		cC = u3
		goto r
	}
	u5 = 0
	u6 = m.G1
	ML = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[209])))
	MM = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[79])))
	MN = m.Env.PyDict_SetItem(m, aD, ML, MM)
	a = m.M
	if MN < u5 {
		cC = u5
		goto r
	}
	u7 = 0
	u8 = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[202])))
	MP = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[203])))
	MQ = m.Env.PyDict_SetItem(m, aD, MO, MP)
	a = m.M
	if MQ < u7 {
		cC = u7
		goto r
	}
	u9 = 0
	va = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[84])))
	MS = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[85])))
	MT = m.Env.PyDict_SetItem(m, aD, MR, MS)
	a = m.M
	if MT < u9 {
		cC = u9
		goto r
	}
	hU = 0
	eM = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[210])))
	MV = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[71])))
	MW = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[1])))
	MX = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[211])))
	bK = Fn8095(m, eM+799728, 8, MU, hU, MV, MW, MX)
	a = m.M
	if bK == hU {
		cC = hU
		goto r
	}
	MY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = aD
	eN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eN + 1
	if eN == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = eN
	if eN != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
av:
	MZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	M0 = m.G11
	M1 = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(M1)+uint32(_consts[212])))
	if MZ != M0 {
		goto f7
	}
	M2 = m.Env.PyDict_SetItem(m, c, vb, bK)
	a = m.M
	vc = M2
f8:
	vd = 0
	if vd <= vc {
		goto f9
	}
	s = hT
	t = vd
	u = h
	v = c
	w = bK
	x = 0
	y = i
	goto e
f7:
	M3 = m.Env.PyObject_SetItem(m, c, vb, bK)
	a = m.M
	vc = M3
	goto f8
f9:
	ve = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ve {
		goto di
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = vf
	if vf != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
di:
	hV = 499
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		bo = hV
		goto n
	}
	vg = 0
	vh = m.G1
	M4 = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[124])))
	M5 = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[69])))
	M6 = m.Env.PyDict_SetItem(m, aK, M4, M5)
	a = m.M
	if M6 < vg {
		dy = vg
		goto x
	}
	vi = 0
	vj = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[213])))
	M8 = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[214])))
	M9 = m.Env.PyDict_SetItem(m, aK, M7, M8)
	a = m.M
	if M9 < vi {
		dy = vi
		goto x
	}
	vk = 0
	vl = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[209])))
	Nb = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[79])))
	Nc = m.Env.PyDict_SetItem(m, aK, Na, Nb)
	a = m.M
	if Nc < vk {
		dy = vk
		goto x
	}
	vm = 0
	vn = m.G1
	Nd = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[202])))
	Ne = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[203])))
	Nf = m.Env.PyDict_SetItem(m, aK, Nd, Ne)
	a = m.M
	if Nf < vm {
		dy = vm
		goto x
	}
	vo = 0
	vp = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[84])))
	Nh = *(*int32)(unsafe.Add(a, uint32(vp)+uint32(_consts[85])))
	Ni = m.Env.PyDict_SetItem(m, aK, Ng, Nh)
	a = m.M
	if Ni < vo {
		dy = vo
		goto x
	}
	hW = 0
	eO = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[215])))
	Nk = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[71])))
	Nl = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[1])))
	Nm = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[216])))
	bL = Fn8095(m, eO+799744, 8, Nj, hW, Nk, Nl, Nm)
	a = m.M
	if bL == hW {
		dy = hW
		goto x
	}
	Nn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+76)) = aK
	eP = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eP + 1
	if eP == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eP
	if eP != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aw:
	No = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Np = m.G11
	Nq = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(Nq)+uint32(_consts[217])))
	if No != Np {
		goto ga
	}
	Nr = m.Env.PyDict_SetItem(m, c, vq, bL)
	a = m.M
	vr = Nr
gb:
	vs = 0
	if vs <= vr {
		goto gc
	}
	s = hV
	t = vs
	u = h
	v = c
	w = 0
	x = bL
	y = i
	goto e
ga:
	Ns = m.Env.PyObject_SetItem(m, c, vq, bL)
	a = m.M
	vr = Ns
	goto gb
gc:
	vt = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < vt {
		goto dj
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = vu
	if vu != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
dj:
	hX = 536
	bM = m.Env.PyDict_New(m)
	a = m.M
	if bM == 0 {
		bo = hX
		goto n
	}
	vv = 0
	vw = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[218])))
	Nu = *(*int32)(unsafe.Add(a, uint32(vw)+uint32(_consts[102])))
	Nv = m.Env.PyDict_SetItem(m, bM, Nt, Nu)
	a = m.M
	if Nv < vv {
		h1 = vv
		goto W
	}
	vx = 0
	vy = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[84])))
	Nx = *(*int32)(unsafe.Add(a, uint32(vy)+uint32(_consts[111])))
	Ny = m.Env.PyDict_SetItem(m, bM, Nw, Nx)
	a = m.M
	if Ny < vx {
		h1 = vx
		goto W
	}
	gb = 0
	eQ = m.G1
	Nz = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[219])))
	NA = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[71])))
	NB = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[1])))
	NC = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[220])))
	bN = Fn8095(m, eQ+799760, gb, Nz, gb, NA, NB, NC)
	a = m.M
	if bN == gb {
		h1 = gb
		goto W
	}
	ND = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+76)) = bM
	eR = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < eR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eR + 1
	if eR == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = eR
	if eR != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
ax:
	NE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	NF = m.G11
	NG = m.G1
	vz = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[221])))
	if NE != NF {
		goto gd
	}
	NH = m.Env.PyDict_SetItem(m, c, vz, bN)
	a = m.M
	vA = NH
ge:
	vB = 0
	if vB <= vA {
		goto gf
	}
	s = hX
	t = vB
	u = h
	v = c
	w = bN
	x = 0
	y = i
	goto e
gd:
	NI = m.Env.PyObject_SetItem(m, c, vz, bN)
	a = m.M
	vA = NI
	goto ge
gf:
	vC = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < vC {
		goto dk
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = vD
	if vD != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
dk:
	gc = 541
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		bo = gc
		goto n
	}
	vE = 0
	vF = m.G1
	NJ = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[222])))
	NK = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[102])))
	NL = m.Env.PyDict_SetItem(m, bm, NJ, NK)
	a = m.M
	if NL < vE {
		gg = vE
		goto J
	}
	vG = 0
	vH = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[209])))
	NN = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[79])))
	NO = m.Env.PyDict_SetItem(m, bm, NM, NN)
	a = m.M
	if NO < vG {
		gg = vG
		goto J
	}
	vI = 0
	vJ = m.G1
	NP = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[84])))
	NQ = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[214])))
	NR = m.Env.PyDict_SetItem(m, bm, NP, NQ)
	a = m.M
	if NR < vI {
		gg = vI
		goto J
	}
	hY = 0
	eS = m.G1
	NS = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[223])))
	NT = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[71])))
	NU = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[1])))
	NV = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[224])))
	bY = Fn8095(m, eS+799776, 2, NS, hY, NT, NU, NV)
	a = m.M
	if bY == hY {
		gg = hY
		goto J
	}
	NW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = bm
	eT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eT {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eT + 1
	if eT == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eT
	if eT != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ay:
	cz = Fn8104(m, bY)
	a = m.M
	if cz == 0 {
		wA = gc
		wB = bY
		goto a9
	}
	vK = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < vK {
		goto dl
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = vL
	if vL != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dl:
	NX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	NY = m.G11
	NZ = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[225])))
	if NX != NY {
		goto gg
	}
	N0 = m.Env.PyDict_SetItem(m, c, vM, cz)
	a = m.M
	vN = N0
gh:
	vO = 0
	if vO <= vN {
		goto gi
	}
	s = gc
	t = vO
	u = h
	v = c
	w = cz
	x = 0
	y = i
	goto e
gg:
	N1 = m.Env.PyObject_SetItem(m, c, vM, cz)
	a = m.M
	vN = N1
	goto gh
gi:
	vP = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < vP {
		goto dm
	}
	vQ = vP + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = vQ
	if vQ != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
dm:
	gd = 583
	bn = m.Env.PyDict_New(m)
	a = m.M
	if bn == 0 {
		bo = gd
		goto n
	}
	vR = 0
	vS = m.G1
	N2 = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[226])))
	N3 = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[102])))
	N4 = m.Env.PyDict_SetItem(m, bn, N2, N3)
	a = m.M
	if N4 < vR {
		gf = vR
		goto K
	}
	vT = 0
	vU = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[209])))
	N6 = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[79])))
	N7 = m.Env.PyDict_SetItem(m, bn, N5, N6)
	a = m.M
	if N7 < vT {
		gf = vT
		goto K
	}
	vV = 0
	vW = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[84])))
	N9 = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[214])))
	Oa = m.Env.PyDict_SetItem(m, bn, N8, N9)
	a = m.M
	if Oa < vV {
		gf = vV
		goto K
	}
	hZ = 0
	eU = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[227])))
	Oc = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[71])))
	Od = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[1])))
	Oe = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[228])))
	bZ = Fn8095(m, eU+799792, 2, Ob, hZ, Oc, Od, Oe)
	a = m.M
	if bZ == hZ {
		gf = hZ
		goto K
	}
	Of = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = bn
	eV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < eV {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eV + 1
	if eV == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = eV
	if eV != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
az:
	cA = Fn8104(m, bZ)
	a = m.M
	if cA == 0 {
		wA = gd
		wB = bZ
		goto a9
	}
	vX = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < vX {
		goto dn
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = vY
	if vY != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dn:
	Og = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Oh = m.G11
	Oi = m.G1
	vZ = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[229])))
	if Og != Oh {
		goto gj
	}
	Oj = m.Env.PyDict_SetItem(m, c, vZ, cA)
	a = m.M
	v0 = Oj
gk:
	v1 = 0
	if v1 <= v0 {
		goto gl
	}
	s = gd
	t = v1
	u = h
	v = c
	w = cA
	x = 0
	y = i
	goto e
gj:
	Ok = m.Env.PyObject_SetItem(m, c, vZ, cA)
	a = m.M
	v0 = Ok
	goto gk
gl:
	v2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < v2 {
		goto do
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = v3
	if v3 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
do:
	h0 = 612
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		bo = h0
		goto n
	}
	v4 = 0
	v5 = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[213])))
	Om = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[230])))
	On = m.Env.PyDict_SetItem(m, aL, Ol, Om)
	a = m.M
	if On < v4 {
		dx = v4
		goto y
	}
	v6 = 0
	v7 = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[231])))
	Op = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[102])))
	Oq = m.Env.PyDict_SetItem(m, aL, Oo, Op)
	a = m.M
	if Oq < v6 {
		dx = v6
		goto y
	}
	v8 = 0
	v9 = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[172])))
	Os = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[79])))
	Ot = m.Env.PyDict_SetItem(m, aL, Or, Os)
	a = m.M
	if Ot < v8 {
		dx = v8
		goto y
	}
	wa = 0
	wb = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[232])))
	Ov = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[102])))
	Ow = m.Env.PyDict_SetItem(m, aL, Ou, Ov)
	a = m.M
	if Ow < wa {
		dx = wa
		goto y
	}
	wc = 0
	wd = m.G1
	Ox = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[84])))
	Oy = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[233])))
	Oz = m.Env.PyDict_SetItem(m, aL, Ox, Oy)
	a = m.M
	if Oz < wc {
		dx = wc
		goto y
	}
	ge = 0
	eW = m.G1
	OA = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[234])))
	OB = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[71])))
	OC = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[1])))
	OD = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[235])))
	bO = Fn8095(m, eW+799808, ge, OA, ge, OB, OC, OD)
	a = m.M
	if bO == ge {
		dx = ge
		goto y
	}
	OE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = aL
	eX = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eX {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eX + 1
	if eX == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eX
	if eX != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aA:
	OF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	OG = m.G11
	OH = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[236])))
	if OF != OG {
		goto gm
	}
	OI = m.Env.PyDict_SetItem(m, c, we, bO)
	a = m.M
	wf = OI
gn:
	wg = 0
	if wg <= wf {
		goto gp
	}
	s = h0
	t = wg
	u = h
	v = c
	w = 0
	x = bO
	y = i
	goto e
gm:
	OJ = m.Env.PyObject_SetItem(m, c, we, bO)
	a = m.M
	wf = OJ
	goto gn
gp:
	wh = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < wh {
		goto dp
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = wi
	if wi != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
dp:
	wj = 323
	OK = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[179])))
	cB = Fn8097(m, i, OL, h, c)
	a = m.M
	if cB == 0 {
		bo = wj
		goto n
	}
	OM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	wk = 0
	wl = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[1])))
	OO = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[179])))
	OP = m.Env.PyDict_SetItem(m, ON, OO, cB)
	a = m.M
	if !(wk <= OP) {
		s = wj
		t = wk
		u = h
		v = c
		w = 0
		x = cB
		y = i
		goto e
	}
	wm = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < wm {
		goto dq
	}
	wn = wm + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = wn
	if wn != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
dq:
	wo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < wo {
		goto dr
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = wp
	if wp != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
dr:
	wq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < wq {
		goto ds
	}
	wr = wq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = wr
	if wr != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ds:
	ws = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ws {
		goto dt
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = wt
	if wt != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
dt:
	dw = m.Env.PyDict_New(m)
	a = m.M
	if dw == 0 {
		goto c
	}
	wu = 0
	wv = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[1])))
	OR = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[237])))
	OS = m.Env.PyDict_SetItem(m, OQ, OR, dw)
	a = m.M
	if !(wu <= OS) {
		ww = 0
		bp = 1
		bq = dw
		br = wu
		bs = ww
		bt = ww
		goto m
	}
	wx = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < wx {
		bQ = b
		goto p
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = wy
	if wy != 0 {
		bQ = b
		goto p
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	bQ = b
	goto p
dy:
	O0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if O0 != 0 {
		bQ = e
		goto p
	}
	O1 = m.G1
	O2 = m.G3
	O3 = *(*int32)(unsafe.Add(a, uint32(O2)))
	m.Env.PyErr_SetString(m, O3, O1+19633)
	a = m.M
	bQ = e
	goto p
dA:
	xD = 0
	goto dB
}
func Fn9612(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn9613(m)
	return a
}
func Fn10898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, fY, b, cm, bC, bD, cn, bE, co, bF, cp, bG, fZ, f0, cq, f1 int32
	var cr, f2, cs, bH, ct, f3, cu, f4, cv, bI, f5, a6, f6, f7, f8, a7 int32
	var cw, cx, a8, cy, cz, a9, cA, bJ, bK, bL, cB, f9, cC, ga, cD, bM int32
	var gb, cE, gc, cF, k, ba, n, cG, cH, cI, gd, bN, ge, Y, cJ, G int32
	var gf, cK, cL, cM, gg, gh, gi, bb, cN, cO, bc, cP, cQ, cR, cS, gj int32
	var gk, gl, cT, o, gm, gn, bO, bP, cU, cV, cW, cX, Z, cY, H, cZ int32
	var d, c0, c1, c2, c3, c4, gp, gq, c5, c6, bd, c7, gr, bQ, be, c8 int32
	var gs, bR, bf, c9, gt, bS, bg, da, gu, db, bT, dc, dd, aa, gv, gw int32
	var gx, gy, bU, de, df, dg, gz, gA, gB, bh, dh, bi, di, bj, dj, bk int32
	var dk, bV, dl, dm, dn, do, bW, dp, dq, ab, ac, ad, ae, af, dr, ds int32
	var j, dt, du, gC, gD, I, t, bl, gE, bX, u, dv, gF, y, gG, J int32
	var gH, ag, gI, gJ, dw, dx, dy, dz, dA, dB, dC, dD, c, e, g, h int32
	var i, dE, dF, dG, dH, gK, gL, gM, gN, dI, dJ, dK, dL, dM, gO, bY int32
	var dN, gP, gQ, p, dO, gR, bZ, gS, ah, dP, dQ, gT, gU, gV, dR, z int32
	var dS, dT, dU, dV, dW, dX, bm, gW, gX, dY, dZ, gY, b0, gZ, ai, d0 int32
	var d1, g0, g1, g2, d2, d3, d4, d5, q, g3, g4, b1, b2, d6, d7, d8 int32
	var d9, A, ea, eb, K, g5, g6, B, ec, f, ed, ee, ef, eg, eh, ei int32
	var ej, ek, el, em, g7, g8, en, eo, bn, ep, g9, eq, b3, er, es, aj int32
	var ha, hb, hc, hd, b4, et, eu, ev, he, hf, hg, bo, ew, b5, ex, ey int32
	var b6, ez, ak, al, eA, eB, l, eC, eD, hh, b7, v, am, eE, hi, hj int32
	var eF, eG, eH, eI, eJ, C, D, eK, eL, r, s, w, eM, eN, eO, eP int32
	var eQ, eR, eS, eT, eU, b8, eV, hk, eW, eX, hl, hm, hn, eY, eZ, e0 int32
	var b9, ca, cb, cc, cd, e1, bp, bq, br, e2, an, L, ao, N, O, e3 int32
	var e4, ho, hp, hq, hr, hs, ap, e5, e6, bs, e7, e8, e9, fa, bt, bu int32
	var bv, bw, fb, fc, fd, fe, P, ff, ce, cf, aq, ar, as, at, au, av int32
	var aw, ax, ay, az, aA, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int32
	var fr, fs, ft, aB, aC, x, aD, aE, aF, aG, aH, aI, aJ, fu, fv, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, E, fw, fx, Q, R, S, T, U, V int32
	var W, X, fy, fz, aS, F, aT, aU, aV, aW, bx, fA, fB, fC, aX, cg int32
	var ch, ci, cj, ck, cl, aY, fD, fE, fF, fG, aZ, fH, a0, a1, fI, fJ int32
	var fK, fL, fM, fN, a2, a3, by, fO, fP, fQ, fR, bz, fS, fT, bA, fU int32
	var fV, bB, fW, fX, a4 int32
	var ht, hu int64
	_, _, _, _, _, _, _, _, _ = f8, gf, gi, gy, gB, hd, hg, hn, hs
	a5 = 0
	fY = m.G0
	b = fY - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 0
	cm = m.G1
	ht = *(*int64)(unsafe.Add(a, uint32(cm)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ht
	hu = *(*int64)(unsafe.Add(a, uint32(cm)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = hu
	if l3 == a5 {
		goto G
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bC < 0 {
		goto m
	}
	if bC == 0 {
		goto G
	}
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto aC
	default:
	}
aD:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 53113
	gf = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aE
	}
	cK = G + 5130
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cK
	if l2 < 1 {
		goto aG
	}
	cL = 3
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cL
	if l2 < 1 {
		goto aI
	}
	cM = G + 21920
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cM
	gg = m.G12
	gh = *(*int32)(unsafe.Add(a, uint32(gg)))
	gi = m.Env.PyErr_Format(m, gh, G+104287, b)
	a = m.M
d:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bb == 0 {
		goto n
	}
	cN = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < cN {
		goto n
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = cO
	if cO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bc == 0 {
		goto o
	}
	cP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < cP {
		goto o
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = cQ
	if cQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
o:
	cR = m.G1
	Fn10711(m, cR+53100, 484, cR+2414)
	a = m.M
	a4 = 0
e:
	m.G0 = b + 192
	return a4
K:
	fO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < fO {
		goto L
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = fP
	if fP != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
L:
	if a2 == 0 {
		goto p
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fQ {
		goto p
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = fR
	if fR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
p:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bz == 0 {
		goto q
	}
	fS = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < fS {
		goto q
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = fT
	if fT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
q:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bA == 0 {
		goto r
	}
	fU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < fU {
		goto r
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = fV
	if fV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bB == 0 {
		a4 = a3
		goto e
	}
	fW = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < fW {
		a4 = a3
		goto e
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = fX
	if fX != 0 {
		a4 = a3
		goto e
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	a4 = a3
	goto e
M:
	if a1 == 0 {
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fI {
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = fJ
	if fJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
s:
	if a0 == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fK {
		goto t
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fL
	if fL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
t:
	if aZ == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
u:
	a2 = fF
	a3 = fG
	by = fH
	goto K
v:
	fD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fD {
		goto N
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fE
	if fE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
N:
	fF = cg
	fG = ch
	aZ = ci
	fH = cj
	a0 = ck
	a1 = cl
	goto M
f:
	if F == 0 {
		goto w
	}
	fA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < fA {
		goto w
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = fB
	if fB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
w:
	fC = m.G1
	Fn10711(m, fC+53100, bx, fC+2414)
	a = m.M
	aX = 0
	if aW == aX {
		fF = aS
		fG = aX
		aZ = aX
		fH = aT
		a0 = aU
		a1 = aV
		goto M
	}
	cg = aS
	ch = aX
	ci = aX
	cj = aT
	ck = aU
	cl = aV
	aY = aW
	goto v
g:
	fy = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fy {
		aS = Q
		F = S
		aT = T
		aU = U
		aV = V
		aW = W
		bx = X
		goto f
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fz
	if fz != 0 {
		aS = Q
		F = S
		aT = T
		aU = U
		aV = V
		aW = W
		bx = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	aS = Q
	F = S
	aT = T
	aU = U
	aV = V
	aW = W
	bx = X
	goto f
h:
	if E == 0 {
		goto x
	}
	fw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < fw {
		goto x
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = fx
	if fx != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	if aL == 0 {
		aS = aK
		F = aM
		aT = aN
		aU = aO
		aV = aP
		aW = aQ
		bx = aR
		goto f
	}
	Q = aK
	R = aL
	S = aM
	T = aN
	U = aO
	V = aP
	W = aQ
	X = aR
	goto g
a:
	if x == 0 {
		goto y
	}
	fu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < fu {
		goto y
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fv
	if fv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	aK = aB
	aL = aC
	aM = aI
	aN = aD
	aO = aE
	aP = aF
	aQ = aG
	aR = aH
	E = aJ
	goto h
O:
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
	aB = fj
	aC = fl
	x = fm
	aD = fn
	aE = fo
	aF = fp
	aG = fq
	aH = fr
	aI = fs
	aJ = ft
	goto a
z:
	fg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < fg {
		aB = ar
		aC = at
		x = au
		aD = av
		aE = aw
		aF = ax
		aG = ay
		aH = az
		aI = 0
		aJ = aA
		goto a
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = fh
	fi = 0
	if fh != 0 {
		aB = ar
		aC = at
		x = au
		aD = av
		aE = aw
		aF = ax
		aG = ay
		aH = az
		aI = fi
		aJ = aA
		goto a
	}
	fj = ar
	fk = as
	fl = at
	fm = au
	fn = av
	fo = aw
	fp = ax
	fq = ay
	fr = az
	fs = fi
	ft = aA
	goto O
A:
	aq = 0
	ar = k
	as = d
	at = aq
	au = ce
	av = n
	aw = aq
	ax = aq
	ay = aq
	az = cf
	aA = aq
	goto z
P:
	fb = 0
	if t == fb {
		goto Q
	}
	fc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < fc {
		goto Q
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = fd
	fe = 485
	P = 0
	if fd != 0 {
		aB = k
		aC = bt
		x = bu
		aD = n
		aE = P
		aF = P
		aG = P
		aH = fe
		aI = bv
		aJ = bw
		goto a
	}
	fj = k
	fk = t
	fl = bt
	fm = bu
	fn = n
	fo = P
	fp = P
	fq = P
	fr = fe
	fs = bv
	ft = bw
	goto O
R:
	e9 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < e9 {
		goto S
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = fa
	if fa != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
S:
	bt = e6
	bu = e5
	bv = e7
	bw = e8
	goto P
b:
	e3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < e3 {
		goto T
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = e4
	if e4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	ho = Fn10874(m)
	a = m.M
	if ho != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	hp = m.G1
	hq = m.G22
	hr = *(*int32)(unsafe.Add(a, uint32(hq)))
	hs = m.Env.PyErr_Format(m, hr, hp+45284, b+112)
	a = m.M
aK:
	ap = 0
	if N == ap {
		bt = ap
		bu = L
		bv = ap
		bw = O
		goto P
	}
	e5 = L
	e6 = ap
	bs = N
	e7 = ap
	e8 = O
	goto R
i:
	e2 = m.G1
	Fn10711(m, e2+53100, bp, e2+2414)
	a = m.M
	cg = c
	ch = 0
	ci = bq
	cj = br
	ck = g
	cl = h
	aY = i
	goto v
U:
	bp = 486
	bq = e1
	br = e
	goto i
V:
	if dL == 0 {
		goto aL
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dM {
		p = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dM + 1
	p = c
B:
	dO = m.G1
	gR = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[240])))
	bZ = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[242])))
	gS = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, gR, bZ, gS)
	a = m.M
	if ah == 0 {
		goto aM
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dP {
		z = ah
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = dP + 1
	z = ah
W:
	dS = 0
	dT = m.Env.PySequence_Contains(m, z, p)
	a = m.M
	if dS <= dT {
		goto aN
	}
	b9 = p
	ca = z
	cb = 486
	cc = dS
aO:
	cd = 0
	if b9 == cd {
		aK = c
		aL = ca
		aM = cd
		aN = e
		aO = g
		aP = h
		aQ = i
		aR = cb
		E = cc
		goto h
	}
	ar = c
	as = b9
	at = ca
	au = cd
	av = e
	aw = g
	ax = h
	ay = i
	az = cb
	aA = cc
	goto z
C:
	dK = m.G1
	Fn10711(m, dK+53100, 485, dK+2414)
	a = m.M
	a2 = k
	a3 = 0
	by = n
	goto K
D:
	gm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gn = m.G21
	if gm == gn {
		goto aP
	}
	Z = o
	cY = b + 176 | 4
	H = 0
	cZ = -2147483645
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = H
	d = Fn10701(m, Z, cY, cZ)
	a = m.M
	if H == 0 {
		goto E
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < c0 {
		goto E
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = c1
	if c1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	c2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < c2 {
		goto X
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = c3
	if c3 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
X:
	if d == 0 {
		goto C
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	gp = m.G31
	if c4 == gp {
		goto aR
	}
	gq = m.G32
	if c4 != gq {
		goto aS
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c5 != 5 {
		aa = c5
		goto Y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(c6)))
	c7 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < c7 {
		bQ = c6
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = c7 + 1
	gr = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = gr
aT:
	be = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	c8 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < c8 {
		bR = bQ
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = c8 + 1
	gs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bR = gs
aU:
	bf = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < c9 {
		bS = bR
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = c9 + 1
	gt = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = gt
aV:
	bg = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	da = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < da {
		db = bS
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = da + 1
	gu = *(*int32)(unsafe.Add(a, uint32(d)+12))
	db = gu
aW:
	bT = *(*int32)(unsafe.Add(a, uint32(db)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(bT)))
	if dc <= 1073741823 {
		dm = bd
		dn = dc
		do = bf
		bW = bT
		dp = bg
		dq = be
		goto Z
	}
	ab = bd
	ac = bf
	ad = bT
	ae = bg
	af = be
aa:
	dr = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dr {
		c = ab
		e = ac
		g = ad
		h = ae
		i = af
		goto j
	}
	ds = dr + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	if ds == 0 {
		dy = ab
		dz = d
		dA = ac
		dB = ad
		dC = ae
		dD = af
		goto ab
	}
	c = ab
	e = ac
	g = ad
	h = ae
	i = af
j:
	dE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < dE {
		goto ac
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = dF
	if dF != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ac:
	dG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < dG {
		goto ad
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = dH
	if dH != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ad:
	gK = m.G9
	if c == gK {
		goto ae
	}
	gL = m.G10
	if c == gL {
		goto ae
	}
	gM = m.G5
	if c != gM {
		goto aX
	}
ae:
	gN = m.G9
	dL = base.B2i32(c == gN)
	goto V
aY:
	cS = m.Env.PyErr_Occurred(m)
	a = m.M
	if cS == 0 {
		goto aZ
	}
	gj = m.G16
	gk = *(*int32)(unsafe.Add(a, uint32(gj)))
	gl = m.Env.PyErr_GivenExceptionMatches(m, cS, gk)
	a = m.M
	if gl == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	cT = Fn10718(m, bN)
	a = m.M
	if cT == 0 {
		goto C
	}
	o = cT
	goto D
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cG {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cG + 1
a0:
	cH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cH {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cH + 1
a1:
	cI = m.G1
	gd = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[240])))
	bN = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[241])))
	ge = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, gd, bN, ge)
	a = m.M
	if Y == 0 {
		goto aY
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cJ {
		o = Y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = cJ + 1
	o = Y
	goto D
G:
	switch l2 + -1 {
	case 0:
		bJ = 0
		bK = a5
		goto af
	case 1:
		cz = a5
		goto ag
	case 2:
		goto a2
	default:
		goto aD
	}
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a7 == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = cx
	if cx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	goto d
H:
	bG = 0
	fZ = m.G1
	f0 = Fn10842(m, l3, l1+l2<<2, b+176, bG, b+160, l2, bC, fZ+53113, bG)
	a = m.M
	if f0 < bG {
		goto m
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cq != 0 {
		bH = cq
		goto a3
	}
	f1 = m.G5
	cr = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < cr {
		goto a4
	}
	f2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(f2))) = cr + 1
a4:
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cs
	bH = cs
a3:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ct != 0 {
		bI = ct
		goto a5
	}
	f3 = m.G9
	cu = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < cu {
		goto a6
	}
	f4 = m.G9
	*(*int32)(unsafe.Add(a, uint32(f4))) = cu + 1
a6:
	cv = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cv
	bI = cv
a5:
	if l2 != 0 {
		k = bH
		ba = bI
		goto k
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if f5 != 0 {
		k = bH
		ba = bI
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	a6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6 + 53113
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a6 + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a6 + 104833
	f6 = m.G12
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	f8 = m.Env.PyErr_Format(m, f7, a6+104287, b+128)
	a = m.M
	goto m
I:
	bF = *(*int32)(unsafe.Add(a, uint32(l1)))
	cp = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < cp {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = cp + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bF
	goto H
J:
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	co = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < co {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = co + 1
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bE
	goto I
aC:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < cn {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = cn + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bD
	goto J
af:
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < cB {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = cB + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bL
	if bJ != 0 {
		bM = bJ
		goto bb
	}
	f9 = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < cC {
		goto bc
	}
	ga = m.G5
	*(*int32)(unsafe.Add(a, uint32(ga))) = cC + 1
bc:
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	bM = cD
bb:
	if bK != 0 {
		k = bM
		ba = bK
		goto k
	}
	gb = m.G9
	cE = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < cE {
		goto bd
	}
	gc = m.G9
	*(*int32)(unsafe.Add(a, uint32(gc))) = cE + 1
bd:
	cF = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cF
	k = bM
	ba = cF
	goto k
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < cA {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = cA + 1
be:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a9
	bJ = a9
	bK = cz
	goto af
a2:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cy = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < cy {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = cy + 1
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a8
	cz = a8
	goto ag
aE:
	cK = G + 5883
	goto aF
aG:
	cL = 1
	goto aH
aI:
	cM = G + 104833
	goto aJ
aP:
	bO = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < cU {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = cU + 1
bg:
	cV = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < cV {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = cV + 1
bh:
	cW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cW {
		goto ah
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cX
	if cX != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ah:
	Z = bO
	cY = b + 176
	H = bP
	cZ = 4
	goto aQ
ab:
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	c = dy
	e = dA
	g = dB
	h = dC
	i = dD
	goto j
bi:
	dt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < dt {
		goto ai
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = du
	if du != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ai:
	gC = m.G1
	gD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	I = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	t = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if t != 0 {
		goto bj
	}
	bl = 0
	an = gC + 21920
	L = bl
	ao = bl
	N = bl
	O = bl
	goto b
aj:
	ce = 0
	cf = 485
	goto A
aS:
	j = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if j != 0 {
		goto bi
	}
	goto aj
Z:
	*(*int32)(unsafe.Add(a, uint32(bW))) = dn + 1
	ab = dm
	ac = do
	ad = bW
	ae = dp
	af = dq
	goto aa
bk:
	bh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	dh = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < dh {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = dh + 1
bl:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	di = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < di {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = di + 1
bm:
	bj = *(*int32)(unsafe.Add(a, uint32(d)+24))
	dj = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < dj {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dj + 1
bn:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dk = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < dk {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = dk + 1
bo:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741824 <= dl {
		ab = bh
		ac = bj
		ad = bV
		ae = bk
		af = bi
		goto aa
	}
	dm = bh
	dn = dl
	do = bj
	bW = bV
	dp = bk
	dq = bi
	goto Z
Y:
	if aa < 6 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 5
	gv = m.G1
	gw = m.G22
	gx = *(*int32)(unsafe.Add(a, uint32(gw)))
	gy = m.Env.PyErr_Format(m, gx, gv+104371, b+80)
	a = m.M
	goto aj
aR:
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dd == 5 {
		goto bk
	}
	aa = dd
	goto Y
bp:
	bU = 0
	de = 485
	if aa < bU {
		ce = bU
		cf = de
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	df = m.G1
	if aa == 1 {
		goto bq
	}
	dg = 21920
br:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = df + dg
	gz = m.G22
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	gB = m.Env.PyErr_Format(m, gA, df+45284, b+96)
	a = m.M
	ce = bU
	cf = de
	goto A
bq:
	dg = 104833
	goto br
bj:
	gE = m.G1
	bX = 0
	u = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if u == 0 {
		dv = 0
		an = gE + 104833
		L = dv
		ao = 1
		N = dv
		O = bX
		goto b
	}
	gF = m.G1
	y = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if y == 0 {
		an = gF + 21920
		L = 0
		ao = 2
		N = u
		O = bX
		goto b
	}
	gG = m.G1
	J = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if J == 0 {
		an = gG + 21920
		L = y
		ao = 3
		N = u
		O = bX
		goto b
	}
	gH = m.G1
	ag = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if ag == 0 {
		an = gH + 21920
		L = y
		ao = 4
		N = u
		O = J
		goto b
	}
	gI = m.T0[I].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	gJ = Fn10872(m, gI, 5)
	a = m.M
	if !(0 <= gJ) {
		e5 = y
		e6 = ag
		bs = u
		e7 = j
		e8 = J
		goto R
	}
	dw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < dw {
		c = t
		e = y
		g = ag
		h = J
		i = u
		goto j
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dx
	if dx != 0 {
		c = t
		e = y
		g = ag
		h = J
		i = u
		goto j
	}
	dy = t
	dz = j
	dA = y
	dB = ag
	dC = J
	dD = u
	goto ab
aX:
	dI = 0
	dJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if dI <= dJ {
		dL = dJ
		goto V
	}
	e1 = dI
	goto U
aL:
	gO = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[243])))
	dN = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < dN {
		p = bY
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = dN + 1
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)+uint32(_consts[243])))
	p = gQ
	goto B
ak:
	b9 = eY
	ca = 0
	cb = eZ
	cc = e0
	goto aO
al:
	eY = p
	eZ = 486
	e0 = 0
	goto ak
aM:
	dQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if dQ == 0 {
		goto bs
	}
	gT = m.G16
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = m.Env.PyErr_GivenExceptionMatches(m, dQ, gU)
	a = m.M
	if gV == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bs:
	dR = Fn10718(m, bZ)
	a = m.M
	if dR == 0 {
		goto al
	}
	z = dR
	goto W
aN:
	dU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < dU {
		goto am
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = dV
	if dV != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
am:
	dW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dW {
		goto an
	}
	dX = dW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dX
	if dX != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
an:
	if dT != 1 {
		goto ao
	}
	bm = 0
	gW = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+uint32(_consts[244])))
	dY = m.Env.PySequence_Contains(m, e, gX)
	a = m.M
	if dY < bm {
		e1 = bm
		goto U
	}
	if dY != 1 {
		goto ao
	}
	dZ = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[240])))
	b0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[245])))
	gZ = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	ai = m.Env.X_PyDict_GetItem_KnownHash(m, gY, b0, gZ)
	a = m.M
	if ai == 0 {
		goto bt
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < d0 {
		q = ai
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = d0 + 1
	q = ai
ap:
	g3 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	g4 = m.G21
	if g3 == g4 {
		goto bu
	}
	A = 0
	ea = -2147483647
	eb = b + 180
	K = q
bv:
	g5 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = A
	g6 = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[246])))
	if B == 0 {
		ek = A
		el = K
		goto bw
	}
	ec = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ec {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ec + 1
bx:
	f = m.Env.PyObject_Vectorcall(m, K, eb, ea, B)
	a = m.M
	if A == 0 {
		goto F
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ed {
		goto F
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ee
	if ee != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	ef = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ef {
		goto aq
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = eg
	if eg != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
aq:
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto ar
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ar:
	if f != 0 {
		goto by
	}
	ej = 0
	ek = ej
	el = ej
bw:
	eY = ek
	eZ = 487
	e0 = el
	goto ak
as:
	eT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eT {
		goto at
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eU
	if eU != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
at:
	b8 = 0
	eV = 487
	hk = Fn10874(m)
	a = m.M
	if hk == b8 {
		goto bz
	}
	aK = c
	aL = 0
	aM = b8
	aN = e
	aO = g
	aP = h
	aQ = i
	aR = eV
	E = v
	goto h
c:
	w = m.Env.PyTuple_New(m, int32(6))
	a = m.M
	if w != 0 {
		goto bA
	}
	bp = 490
	bq = r
	br = s
	goto i
ao:
	d3 = m.G5
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < d4 {
		r = d3
		s = e
		goto c
	}
	d5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d5))) = d4 + 1
	r = d5
	s = e
	goto c
bt:
	d1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d1 == 0 {
		goto au
	}
	g0 = m.G16
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)))
	g2 = m.Env.PyErr_GivenExceptionMatches(m, d1, g1)
	a = m.M
	if g2 != 0 {
		goto bB
	}
	bp = 487
	bq = bm
	br = e
	goto i
au:
	d2 = Fn10718(m, b0)
	a = m.M
	if d2 != 0 {
		q = d2
		goto ap
	}
	bp = 487
	bq = bm
	br = e
	goto i
bB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto au
bu:
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	d6 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < d6 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = d6 + 1
bC:
	d7 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < d7 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = d7 + 1
bD:
	d8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < d8 {
		goto av
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = d9
	if d9 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
av:
	A = b2
	ea = 2
	eb = b + 176
	K = b1
	goto bv
by:
	em = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g7 = m.G31
	if em == g7 {
		goto bE
	}
	g8 = m.G32
	if em != g8 {
		goto bF
	}
	en = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if en != 2 {
		aj = en
		goto aw
	}
	eo = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(eo)))
	ep = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ep {
		eq = eo
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = ep + 1
	g9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	eq = g9
bG:
	b3 = *(*int32)(unsafe.Add(a, uint32(eq)+4))
	er = *(*int32)(unsafe.Add(a, uint32(b3)))
	if er <= 1073741823 {
		ey = er
		b6 = b3
		ez = bn
		goto ax
	}
	ak = b3
	al = bn
ay:
	eA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eA {
		C = ak
		D = al
		goto l
	}
	eB = eA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eB
	if eB == 0 {
		eH = f
		eI = ak
		eJ = al
		goto az
	}
	C = ak
	D = al
l:
	eK = *(*int32)(unsafe.Add(a, uint32(e)))
	if eK <= 1073741823 {
		goto bH
	}
	r = C
	s = D
	goto c
az:
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
	C = eI
	D = eJ
	goto l
bI:
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eC {
		goto aA
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eD
	if eD != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aA:
	hh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(hh)+112))
	v = m.T0[b7].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if v != 0 {
		goto bJ
	}
	eS = 0
	goto as
aB:
	Q = c
	R = f
	S = 0
	T = e
	U = g
	V = h
	W = i
	X = 487
	goto g
bF:
	l = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if l != 0 {
		goto bI
	}
	goto aB
ax:
	*(*int32)(unsafe.Add(a, uint32(b6))) = ey + 1
	ak = b6
	al = ez
	goto ay
bK:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ew = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ew {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = ew + 1
bL:
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ex = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741824 <= ex {
		ak = b5
		al = bo
		goto ay
	}
	ey = ex
	b6 = b5
	ez = bo
	goto ax
aw:
	if aj < 3 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	ha = m.G1
	hb = m.G22
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	hd = m.Env.PyErr_Format(m, hc, ha+104371, b+32)
	a = m.M
	goto aB
bE:
	es = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if es == 2 {
		goto bK
	}
	aj = es
	goto aw
bM:
	b4 = 0
	et = 487
	if aj < b4 {
		Q = c
		R = f
		S = b4
		T = e
		U = g
		V = h
		W = i
		X = et
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aj
	eu = m.G1
	if aj == 1 {
		goto bN
	}
	ev = 21920
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eu + ev
	he = m.G22
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	hg = m.Env.PyErr_Format(m, hf, eu+45284, b+48)
	a = m.M
	Q = c
	R = f
	S = b4
	T = e
	U = g
	V = h
	W = i
	X = et
	goto g
bN:
	ev = 104833
	goto bO
bJ:
	am = m.T0[b7].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if am == 0 {
		eS = 1
		goto as
	}
	eE = 0
	hi = m.T0[b7].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	hj = Fn10872(m, hi, 2)
	a = m.M
	if !(eE <= hj) {
		ar = c
		as = l
		at = eE
		au = am
		av = e
		aw = g
		ax = h
		ay = i
		az = 487
		aA = v
		goto z
	}
	eF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < eF {
		C = am
		D = v
		goto l
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eG
	if eG != 0 {
		C = am
		D = v
		goto l
	}
	eH = l
	eI = am
	eJ = v
	goto az
bH:
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = eL
	if eL != 0 {
		r = C
		s = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = C
	s = D
	goto c
bA:
	eM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eM {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eM + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = c
	eN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < eN {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = eN + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = i
	eO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < eO {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = eO + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = s
	eP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eP {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = eP + 1
bS:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = r
	eQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < eQ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = eQ + 1
bT:
	*(*int32)(unsafe.Add(a, uint32(w)+32)) = h
	eR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < eR {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = eR + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = g
	cg = c
	ch = w
	ci = r
	cj = s
	ck = g
	cl = h
	aY = i
	goto v
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eS
	eW = m.G1
	if v != 0 {
		goto bV
	}
	eX = 21920
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eW + eX
	hl = m.G22
	hm = *(*int32)(unsafe.Add(a, uint32(hl)))
	hn = m.Env.PyErr_Format(m, hm, eW+45284, b+64)
	a = m.M
	aK = c
	aL = 0
	aM = b8
	aN = e
	aO = g
	aP = h
	aQ = i
	aR = eV
	E = v
	goto h
bV:
	eX = 104833
	goto bW
Q:
	ff = 0
	aB = k
	aC = bt
	x = bu
	aD = n
	aE = ff
	aF = ff
	aG = fb
	aH = 485
	aI = bv
	aJ = bw
	goto a
}
func Fn11957(m *base.Module, l0 int32) int32 {
	a := m.M
	var hf, DU, b, DV, lN, DW, lO, DX, DY, g, f, U, eZ, DZ, hg, bM int32
	var D0, lP, hh, lQ, hi, lR, D1, cl, aH, aI, lS, lT, D2, hj, D3, de int32
	var lU, lV, D4, D5, D6, hk, aT, D7, D8, hl, cm, lW, lX, hm, hn, lY int32
	var lZ, e0, e1, e2, D9, Ea, e3, l1, l2, ho, l3, l4, l5, j, l6, l7 int32
	var l8, l9, ma, mb, mc, Eb, Ec, Ed, Ee, md, me, mf, hp, Ef, Eg, df int32
	var mg, Eh, Ei, hq, dg, mh, mi, hr, hs, ht, mj, mk, dh, e4, e5, Ej int32
	var Ek, El, Em, hu, ml, mm, hv, mn, e6, hw, mo, mp, En, mq, Eo, mr int32
	var Ep, Eq, e7, ms, mt, Er, Es, mu, hx, mv, mw, mx, hy, Et, Eu, my int32
	var e8, mz, mA, Ev, di, mB, mC, mD, mE, Ew, hz, Ex, dj, mF, mG, Ey int32
	var Ez, EA, mH, hA, e9, mI, mJ, mK, mL, EB, EC, ED, EE, fa, mM, hB int32
	var mN, mO, mP, EF, mQ, mR, EG, mS, EH, EI, mT, mU, hC, mV, mW, hD int32
	var mX, EJ, hE, EK, dk, mY, mZ, EL, EM, EN, hF, hG, m0, aU, EO, m1 int32
	var EP, m2, EQ, ER, cn, co, ES, ET, hH, cp, m3, m4, hI, hJ, m5, m6 int32
	var fb, fc, fd, EU, EV, fe, m7, m8, m9, na, hK, nb, nc, dl, aJ, nd int32
	var EW, EX, ne, nf, dm, ng, EY, nh, hL, ni, nj, dn, EZ, E0, E1, E2 int32
	var hM, nk, nl, E3, E4, E5, do, nm, hN, nn, no, hO, np, dp, dq, hP int32
	var nq, nr, hQ, ns, nt, hR, nu, E6, hS, cq, E7, dr, nv, hT, nw, nx int32
	var hU, E8, ny, nz, E9, Fa, Fb, nA, Fc, Fd, Fe, hV, nB, nC, nD, nE int32
	var nF, nG, nH, nI, nJ, ds, u, w, dt, ff, nK, Ff, nL, Fg, nM, Fh int32
	var Fi, nN, nO, hW, nP, nQ, nR, Fj, nS, Fk, nT, Fl, Fm, fg, nU, nV int32
	var Fn, Fo, nW, hX, nX, nY, fh, Fp, Fq, aK, hY, Fr, Fs, fi, hZ, nZ int32
	var n0, n1, n2, h0, du, n3, n4, Ft, Fu, Fv, n5, n6, h1, n7, fj, h2 int32
	var n8, n9, oa, ob, Fw, oc, Fx, od, Fy, Fz, cr, oe, of, FA, FB, FC int32
	var og, oh, oi, oj, fk, ok, ol, h3, FD, FE, h4, om, on, V, oo, h5 int32
	var op, oq, or, FF, os, h6, FG, FH, aV, FI, l, h7, FJ, FK, aW, ot int32
	var FL, ou, FM, ov, FN, FO, h8, ow, ox, h9, FP, FQ, ia, ib, oy, oz int32
	var ic, id, ie, oA, oB, fl, fm, FR, FS, i, FT, ig, oC, oD, oE, n int32
	var oF, oG, FU, ih, oH, FV, FW, fn, oI, oJ, q, oK, bN, oL, O, x int32
	var bO, y, aX, aY, aL, W, oM, FX, FY, ii, oN, oO, FZ, F0, F1, oP int32
	var bP, F2, ij, oQ, oR, cs, ik, oS, ct, F3, F4, il, oT, oU, oV, oW int32
	var im, oX, oY, oZ, F5, F6, dv, o0, o1, F7, F8, in, dw, o2, o3, io int32
	var ip, iq, o4, o5, dx, fo, fp, F9, Ga, Gb, Gc, ir, o6, o7, o8, o9 int32
	var cu, fq, is, pa, pb, pc, dy, fr, Gd, Ge, aZ, Gf, pd, Gg, pe, Gh int32
	var Gi, ag, pf, pg, Gj, Gk, dz, Gl, Gm, it, cv, ph, pi, iu, iv, pj int32
	var pk, fs, ft, fu, Gn, Go, Gp, pl, pm, iw, pn, po, pp, d, bQ, pq int32
	var pr, fv, Gq, Gr, ix, fw, cw, iy, ps, pt, iz, Gs, Gt, iA, iB, pu int32
	var pv, pw, iC, px, py, pz, iD, iE, Gu, Gv, a0, Gw, Gx, dA, dB, pA int32
	var pB, iF, iG, pC, pD, dC, bR, fx, fy, Gy, Gz, GA, pE, pF, pG, fz int32
	var iH, pH, pI, pJ, GB, pK, GC, pL, GD, GE, fA, pM, iI, GF, GG, pN int32
	var iJ, pO, pP, pQ, iK, GH, GI, GJ, fB, pR, pS, pT, GK, GL, cx, pU int32
	var pV, pW, pX, pY, GM, GN, GO, GP, iL, pZ, p0, p1, o, bS, fC, p2 int32
	var GQ, GR, a1, X, GS, GT, iM, dD, p3, p4, iN, iO, p5, p6, bT, fD int32
	var fE, GU, GV, GW, p7, p8, bU, Y, iP, GX, GY, iQ, p9, Z, bV, aa int32
	var iR, qa, qb, fF, iS, GZ, G2, cy, qc, qd, qe, G3, cz, G4, G6, G7 int32
	var qf, qg, G8, qh, fG, qi, qj, fH, qk, Ha, ql, Hb, Hc, fI, iT, qm int32
	var qn, Hd, qo, He, qp, Hf, Hg, s, qq, Hh, Hi, Hj, Hk, qr, qs, qt int32
	var fJ, qu, Hl, iU, qv, Hm, Hn, iV, qw, qx, Ho, qy, Hp, Hq, Hr, iW int32
	var qz, qA, iX, fK, qB, qC, qD, a2, dE, Hs, Ht, a3, Hu, Hv, iY, dF int32
	var qE, qF, iZ, i0, qG, qH, bW, fL, fM, Hw, Hx, Hy, qI, qJ, c, qK int32
	var Hz, HA, i1, i2, cA, i3, qL, qM, qN, HB, HC, HD, qO, qP, i4, i5 int32
	var HE, qQ, HF, qR, HG, HH, qS, fN, i6, qT, qU, qV, fO, HI, HJ, cB int32
	var qW, qX, qY, HK, HL, HM, qZ, HN, i7, q0, q1, i8, i9, HO, q2, HP int32
	var q3, HQ, HR, q4, q5, bX, ja, q6, q7, fP, HS, HT, jb, jc, q8, jd int32
	var q9, ra, rb, HU, rc, rd, HV, re, HW, HX, rf, dG, je, rg, rh, ri int32
	var rj, rk, rl, HY, HZ, H0, H1, H2, fQ, H3, H4, e, a4, rm, H5, H6 int32
	var rn, ro, jf, rp, H7, jg, dH, rq, H8, jh, fR, rr, H9, ji, fS, rs int32
	var Ia, jj, fT, rt, Ib, jk, fU, ru, Ic, jl, fV, rv, Id, jm, fW, rw int32
	var Ie, jn, fX, rx, If, jo, fY, ry, Ig, rz, jp, rA, rB, dI, Ih, Ii int32
	var Ij, Ik, jq, rC, rD, rE, Il, Im, In, jr, rF, dJ, rG, fZ, rH, f0 int32
	var rI, f1, rJ, f2, rK, f3, rL, f4, rM, f5, rN, f6, rO, js, rP, rQ int32
	var rR, rS, rT, rU, rV, rW, jt, rX, rY, rZ, ju, jv, jw, jx, jy, jz int32
	var jA, jB, jC, jD, jE, r0, r1, jF, k, r2, jG, r3, r4, r5, Io, Ip int32
	var P, r6, a5, Iq, jH, dK, Ir, z, Is, Q, It, ab, Iu, ah, Iv, aM int32
	var Iw, a6, Ix, bY, Iy, cC, Iz, dL, r7, IA, IB, r8, r9, dM, ai, aN int32
	var aO, aP, aj, ac, ak, al, R, IC, sa, sb, ID, sc, IE, IF, sd, se int32
	var jI, sf, sg, sh, IG, si, IH, sj, II, IJ, sk, sl, jJ, sm, sn, so int32
	var IK, sp, IL, sq, IM, IN, sr, ss, st, su, IO, sv, IP, sw, IQ, IR int32
	var sx, sy, sz, sA, IS, sB, IT, sC, IU, IV, sD, sE, sF, sG, sH, sI int32
	var IW, sJ, IX, sK, IY, IZ, sL, sM, jK, sN, sO, I0, sP, I1, sQ, I2 int32
	var I3, sR, sS, dN, sT, sU, I4, sV, I5, sW, I6, I7, sX, sY, cD, sZ int32
	var s0, I8, s1, I9, s2, Ja, Jb, s3, s4, bZ, s5, s6, Jc, s7, Jd, s8 int32
	var Je, Jf, jL, jM, jN, Jg, Jh, cE, f7, s9, Ji, ta, jO, tb, tc, td int32
	var te, tf, Jj, tg, Jk, th, Jl, Jm, b0, ti, f8, Jn, Jo, a7, f9, tj int32
	var tk, Jp, jP, Jq, tl, Jr, Js, Jt, Ju, cF, dO, tm, tn, Jv, Jw, Jx int32
	var dP, Jy, to, tp, tq, cG, tr, ts, tt, tu, tv, Jz, JA, JB, JC, JD int32
	var jQ, b1, ga, JE, JF, r, tw, JG, JH, tx, ty, gb, tz, JI, jR, jS int32
	var tA, JJ, tB, jT, tC, tD, dQ, JK, JL, JM, JN, jU, tE, tF, JO, JP int32
	var JQ, gc, tG, jV, tH, jW, tI, tJ, tK, jX, dR, dS, tL, tM, A, tN int32
	var tO, JR, JS, gd, cH, tP, JT, JU, dT, tQ, JV, JW, ge, tR, tS, tT int32
	var tU, tV, am, S, JX, tW, JY, tX, JZ, J0, tY, tZ, dU, t0, t1, J1 int32
	var t2, t3, J2, t4, J3, J4, t5, t6, jY, t7, t8, t9, J5, ua, J6, ub int32
	var J7, J8, uc, ud, ue, uf, J9, ug, Ka, uh, Kb, Kc, ui, uj, b2, jZ int32
	var Kd, Ke, cI, j0, Kf, Kg, an, uk, ul, dV, Kh, Ki, cJ, Kj, Kk, um int32
	var cK, un, uo, Kl, Km, b3, up, Kn, Ko, cL, cM, dW, Kp, Kq, cN, dX int32
	var Kr, Ks, dY, dZ, uq, ur, Kt, Ku, cO, gf, us, ut, uu, uv, uw, Kv int32
	var Kw, j1, gg, ux, uy, B, gh, Kx, uz, Ky, uA, Kz, uB, KA, KB, uC int32
	var uD, uE, uF, uG, j2, KC, KD, gi, uH, uI, KE, uJ, KF, uK, KG, KH int32
	var b4, j3, uL, j4, b5, uM, uN, KI, uO, KJ, uP, KK, KL, uQ, uR, j5 int32
	var uS, uT, KM, uU, KN, uV, KO, KP, b6, uW, d0, KQ, j6, uX, uY, KR int32
	var uZ, KS, u0, KT, KU, a8, j7, KV, u1, KW, u2, KX, KY, b7, j8, u3 int32
	var KZ, j9, u4, u5, u6, u7, d1, K0, K1, cP, ka, a9, u8, u9, va, K2 int32
	var K3, cQ, kb, cR, kc, vb, vc, vd, ba, gj, ve, vf, vg, vh, kd, vi int32
	var K4, K5, cS, gk, gl, gm, d2, cT, gn, vj, vk, vl, bb, gp, vm, vn int32
	var vo, vp, ke, vq, K6, K7, cU, kf, kg, kh, gq, cV, ki, vr, vs, vt int32
	var d3, gr, vu, vv, vw, vx, vy, vz, K8, vA, K9, vB, La, Lb, b8, vC int32
	var vD, Lc, Ld, vE, kj, vF, vG, kk, vH, Le, Lf, gs, vI, vJ, vK, vL int32
	var bc, Lg, vM, Lh, vN, Li, Lj, gt, vO, Lk, vP, Ll, vQ, Lm, Ln, bd int32
	var kl, d4, km, d5, Lo, Lp, Lq, Lr, kn, vR, ko, Ls, b9, vS, Lt, Lu int32
	var d6, vT, vU, kp, vV, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6 int32
	var d7, gu, Lv, Lw, T, v7, v8, gv, v9, Lx, Ly, wa, wb, wc, gw, kq int32
	var Lz, wd, kr, LA, gx, ks, gy, gz, we, gA, C, d8, aQ, cW, ao, LB int32
	var LC, LD, LE, kt, wf, LF, ku, wg, kv, wh, kw, wi, wj, LG, LH, LI int32
	var aR, wk, wl, wm, wn, wo, wp, gB, ad, LJ, wq, LK, wr, LL, LM, ws int32
	var wt, LN, wu, LO, wv, LP, LQ, d9, ww, wx, wy, be, wz, wA, wB, wC int32
	var wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, kx, ky, kz, kA, kB int32
	var kC, kD, wO, wP, wQ, wR, wS, wT, wU, wV, wW, wX, wY, wZ, w0, gC int32
	var w1, w2, w3, w4, w5, w6, gD, w7, w8, w9, xa, xb, xc, xd, xe, xf int32
	var xg, kE, xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt, xu int32
	var xv, xw, xx, xy, xz, xA, xB, kF, kG, kH, ea, kI, kJ, xC, xD, LR int32
	var LS, LT, LU, LV, gE, gF, eb, ca, cb, xE, kK, kL, kM, kN, xF, xG int32
	var xH, cX, xI, xJ, xK, xL, xM, xN, xO, xP, xQ, xR, xS, ec, xT, xU int32
	var xV, xW, xX, xY, xZ, x0, x1, gG, gH, gI, cc, cd, ce, cf, cg, ch int32
	var ed, ee, ef, eg, eh, ei, ej, bf, bg, bh, bi, bj, bk, bl, bm, gJ int32
	var gK, gL, gM, gN, gO, gP, gQ, gR, x2, x3, x4, x5, x6, x7, x8, cY int32
	var cZ, c0, c1, c2, c3, c4, c5, c6, c7, ek, el, em, en, eo, ep, eq int32
	var er, es, et, eu, x9, kO, ya, yb, kP, kQ, kR, kS, kT, yc, yd, ye int32
	var yf, yg, yh, yi, yj, yk, yl, ym, yn, yo, yp, yq, yr, ys, yt, yu int32
	var yv, yw, yx, yy, yz, yA, yB, yC, yD, ev, ew, ex, ey, ez, eA, eB int32
	var eC, eD, eE, yE, yF, LW, LX, LY, LZ, L0, gS, gT, yG, kU, kV, kW int32
	var kX, kY, kZ, k0, k1, k2, k3, yH, yI, c8, yJ, yK, yL, yM, yN, yO int32
	var yP, yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, y2, y3, y4 int32
	var y5, y6, y7, y8, y9, za, zb, zc, k4, k5, k6, k7, k8, k9, la, lb int32
	var lc, ld, zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn, zo, zp, zq int32
	var zr, zs, zt, zu, zv, zw, zx, zy, zz, zA, zB, zC, zD, zE, zF, zG int32
	var zH, zI, zJ, zK, zL, zM, zN, zO, ae, zP, zQ, zR, zS, zT, zU, zV int32
	var zW, zX, zY, zZ, z0, z1, z2, z3, z4, z5, z6, z7, af, le, lf, lg int32
	var z8, z9, Aa, Ab, Ac, Ad, bn, Ae, Af, Ag, Ah, Ai, Aj, Ak, Al, Am int32
	var An, Ao, Ap, Aq, Ar, As, At, Au, Av, Aw, Ax, Ay, Az, AA, AB, AC int32
	var AD, AE, AF, lh, li, lj, lk, AG, AH, c9, AI, AJ, AK, AL, AM, AN int32
	var ll, lm, gU, gV, gW, AO, AP, AQ, AR, AS, AT, ln, AU, AV, AW, AX int32
	var AY, AZ, A0, A1, A2, A3, A4, A5, A6, A7, A8, A9, Ba, gX, gY, gZ int32
	var g0, lo, lp, lq, lr, Bb, Bc, Bd, Be, Bf, Bg, ls, lt, lu, lv, lw int32
	var lx, ly, Bh, Bi, Bj, Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu int32
	var Bv, Bw, Bx, By, Bz, g1, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, bB, bC, bD, bE, bF, bG, bH, p, BA, BB, BC, BD, BE int32
	var lz, lA, lB, lC, lD, BF, BG, ci, g2, g3, eF, BH, BI, BJ, BK, BL int32
	var BM, BN, BO, BP, BQ, BR, BS, BT, BU, BV, BW, BX, v, g4, BY, BZ int32
	var B0, B1, cj, da, db, bI, bJ, bK, B2, B3, B4, B5, g5, B6, dc, B7 int32
	var B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, Cl, Cm, Cn int32
	var t, g6, Co, Cp, Cq, g7, Cr, Cs, lE, Ct, L3, g8, ck, bL, L7, Cu int32
	var Ma, Mb, Mc, Md, Me, lF, Cv, Cw, lG, Mf, Cx, lH, Cy, Mg, Mh, lI int32
	var g9, Mi, lJ, Mj, eG, Cz, CA, Mk, Ml, Mm, CB, aS, Mn, Mo, lK, lL int32
	var CC, CD, CE, CF, dd, eH, CG, CH, Mp, Mq, eI, CI, CJ, CK, CL, ha int32
	var lM, CM, CN, ap, CO, hb, CP, CQ, CR, CS, CT, CU, CV, h, aq, D int32
	var ar, as, E, F, G, H, I, J, K, L, N, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, hc, CW, CX, hd, CY, CZ, he int32
	var C0, C1, C2, C3, C4, C5, C6, C7, C8, C9, Da, Db, Dc, Dd, De, Df int32
	var Dg, Dh, Di, Dj, Dk, Dl, Dm, eJ, Dn, eK, eL, eM, eN, eO, eP, eQ int32
	var eR, eS, eT, eU, eV, eW, eX, eY, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv int32
	var Dw, Dx, Dy, Dz, DA, DB, DC, DD, DE, DF, DG, DH, DI, DJ, DK, DL int32
	var DM, DN, DO, DP, DQ, DR, DS, DT int32
	_, _, _, _, _, _, _, _, _, _, _ = E2, E5, Fb, H2, Ik, In, JD, JN, JQ, LV, L0
	hf = 0
	DU = m.G0
	b = DU - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hf
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hf
	DV = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[247])))
	DW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(DW)+72))
	if lO == hf {
		goto dV
	}
	DX = m.T0[lO].(func(*base.Module, int32, int32) int32)(m, l0, lN)
	a = m.M
	g = DX
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g
	if g != 0 {
		goto dX
	}
	f = 0
	aq = f
	D = f
	ar = f
	as = 1566
	E = f
	F = f
	G = f
	H = f
	I = f
	J = f
	K = f
	L = f
	N = f
	at = f
	au = f
	av = f
	aw = f
	ax = f
	ay = f
	az = f
	aA = f
	aB = f
	aC = f
	aD = f
	aE = f
	aF = f
	aG = f
a:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if hc == 0 {
		goto C
	}
	CW = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < CW {
		goto C
	}
	CX = CW + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = CX
	if CX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
C:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if hd == 0 {
		goto D
	}
	CY = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < CY {
		goto D
	}
	CZ = CY + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = CZ
	if CZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
D:
	he = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if he == 0 {
		goto E
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < C0 {
		goto E
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = C1
	if C1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
E:
	if E == 0 {
		goto F
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < C2 {
		goto F
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = C3
	if C3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	if G == 0 {
		goto G
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < C4 {
		goto G
	}
	C5 = C4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = C5
	if C5 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	if F == 0 {
		goto H
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < C6 {
		goto H
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = C7
	if C7 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
H:
	if H == 0 {
		goto I
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < C8 {
		goto I
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = C9
	if C9 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	if I == 0 {
		goto J
	}
	Da = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Da {
		goto J
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = Db
	if Db != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
J:
	if J == 0 {
		goto K
	}
	Dc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Dc {
		goto K
	}
	Dd = Dc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = Dd
	if Dd != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
K:
	if K == 0 {
		goto L
	}
	De = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < De {
		goto L
	}
	Df = De + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Df
	if Df != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
L:
	if D == 0 {
		goto M
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Dg {
		goto M
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = Dh
	if Dh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	if L == 0 {
		goto N
	}
	Di = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Di {
		goto N
	}
	Dj = Di + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = Dj
	if Dj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
N:
	if N == 0 {
		goto O
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Dk {
		goto O
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = Dl
	if Dl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
O:
	Dm = m.G1
	Fn11626(m, Dm+12996, as, Dm+2932)
	a = m.M
	eJ = aq
	Dn = 0
	eK = ar
	eL = at
	eM = au
	eN = av
	eO = aw
	eP = ax
	eQ = ay
	eR = az
	eS = aA
	eT = aB
	eU = aC
	eV = aD
	eW = aE
	eX = aF
	eY = aG
dY:
	if eK == 0 {
		goto P
	}
	Do = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < Do {
		goto P
	}
	Dp = Do + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = Dp
	if Dp != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
P:
	if eJ == 0 {
		goto Q
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < Dq {
		goto Q
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = Dr
	if Dr != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
Q:
	if eY == 0 {
		goto R
	}
	Ds = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < Ds {
		goto R
	}
	Dt = Ds + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = Dt
	if Dt != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
R:
	if eX == 0 {
		goto S
	}
	Du = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < Du {
		goto S
	}
	Dv = Du + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = Dv
	if Dv != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
S:
	if eW == 0 {
		goto T
	}
	Dw = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < Dw {
		goto T
	}
	Dx = Dw + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = Dx
	if Dx != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
T:
	if eV == 0 {
		goto U
	}
	Dy = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < Dy {
		goto U
	}
	Dz = Dy + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = Dz
	if Dz != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
U:
	if eU == 0 {
		goto V
	}
	DA = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < DA {
		goto V
	}
	DB = DA + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = DB
	if DB != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
V:
	if eT == 0 {
		goto W
	}
	DC = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < DC {
		goto W
	}
	DD = DC + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = DD
	if DD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
W:
	if eS == 0 {
		goto X
	}
	DE = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < DE {
		goto X
	}
	DF = DE + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = DF
	if DF != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
X:
	if eR == 0 {
		goto Y
	}
	DG = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < DG {
		goto Y
	}
	DH = DG + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = DH
	if DH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
Y:
	if eQ == 0 {
		goto Z
	}
	DI = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < DI {
		goto Z
	}
	DJ = DI + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = DJ
	if DJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
Z:
	if eP == 0 {
		goto aa
	}
	DK = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < DK {
		goto aa
	}
	DL = DK + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = DL
	if DL != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
aa:
	if eO == 0 {
		goto ab
	}
	DM = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < DM {
		goto ab
	}
	DN = DM + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = DN
	if DN != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
ab:
	if eN == 0 {
		goto ac
	}
	DO = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < DO {
		goto ac
	}
	DP = DO + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = DP
	if DP != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
ac:
	if eM == 0 {
		goto ad
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < DQ {
		goto ad
	}
	DR = DQ + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = DR
	if DR != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
ad:
	if eL == 0 {
		goto ae
	}
	DS = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < DS {
		goto ae
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = DT
	if DT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
ae:
	m.G0 = b + 192
	return Dn
dV:
	DY = m.Env.PyObject_GetAttr(m, l0, lN)
	a = m.M
	g = DY
	goto dW
dX:
	U = b + 172
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	eZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	DZ = *(*int32)(unsafe.Add(a, uint32(eZ)+92))
	hg = DZ
dZ:
	bM = *(*int32)(unsafe.Add(a, uint32(hg)))
	if bM == 0 {
		goto d0
	}
	D0 = m.G5
	if bM != D0 {
		goto d1
	}
d0:
	lP = *(*int32)(unsafe.Add(a, uint32(hg)+4))
	if lP != 0 {
		hg = lP
		goto dZ
	}
	hh = 0
	cl = hh
	aH = hh
	aI = hh
d2:
	lS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = lS
	lT = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[248])))
	hj = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[249])))
	D3 = *(*int32)(unsafe.Add(a, uint32(hj)+12))
	de = m.Env.X_PyDict_GetItem_KnownHash(m, D2, hj, D3)
	a = m.M
	if de == lS {
		goto d3
	}
	lU = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < lU {
		goto d4
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = lU + 1
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = de
	aT = de
d5:
	D7 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	D8 = m.G21
	if D7 == D8 {
		goto d6
	}
	e0 = aT
	e1 = U
	e2 = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = g
	D9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D9
	Ea = Fn11635(m, e0, e1, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Ea
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if e3 == 0 {
		goto ag
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < l1 {
		goto ag
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = l2
	if l2 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	ho = *(*int32)(unsafe.Add(a, uint32(b)+180))
	l3 = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < l3 {
		goto aR
	}
	l4 = l3 + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = l4
	if l4 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
aR:
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = l5
	j = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if j == l5 {
		goto i
	}
	l6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = l6
	if aH == l6 {
		goto ah
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < l7 {
		goto ah
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = l8
	if l8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ah:
	if cl == 0 {
		goto ai
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < l9 {
		goto ai
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ma
	if ma != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
ai:
	if aI == 0 {
		goto aj
	}
	mb = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mb {
		goto aj
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = mc
	if mc != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aj:
	Eb = m.G9
	if j == Eb {
		goto aS
	}
	Ec = m.G10
	if j == Ec {
		goto aS
	}
	Ed = m.G5
	if j != Ed {
		goto d7
	}
aS:
	Ee = m.G9
	mf = base.B2i32(j == Ee)
d8:
	if mf != 0 {
		goto d9
	}
	hp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hp
	Ef = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[250])))
	df = Fn11624(m, Eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = df
	mg = 1572
	if df == hp {
		B6 = hp
		goto aT
	}
	Eh = *(*int32)(unsafe.Add(a, uint32(df)+4))
	Ei = m.G21
	if Eh != Ei {
		dh = 0
		e4 = U
		e5 = -2147483647
		goto ak
	}
	hq = *(*int32)(unsafe.Add(a, uint32(df)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+12))
	mh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < mh {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = mh + 1
ea:
	mi = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < mi {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(hq))) = mi + 1
eb:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hq
	hs = 2
	ht = b + 168
	mj = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < mj {
		dh = dg
		e4 = ht
		e5 = hs
		goto ak
	}
	mk = mj + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = mk
	if mk != 0 {
		dh = dg
		e4 = ht
		e5 = hs
		goto ak
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
	dh = dg
	e4 = ht
	e5 = hs
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dh
	Ej = m.G1
	Ek = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Ek
	El = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Em = Fn11635(m, El, e4, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Em
	Fn11604(m, dh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	hu = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ml = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < ml {
		goto aU
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = mm
	if mm != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
aU:
	hv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hv
	mn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if mn == hv {
		B6 = hv
		goto aT
	}
	e6 = 0
	Fn11676(m, mn, e6, e6, e6)
	a = m.M
	hw = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mo = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < mo {
		goto aV
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = mp
	if mp != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	da = mg
	db = e6
j:
	bI = da
	bJ = db
	bK = 0
e:
	B2 = bI
	B3 = bJ
	B4 = bK
	B5 = 0
ec:
	g5 = 0
	B7 = B2
	B8 = B3
	B9 = B4
	Ca = B5
	Cb = g5
	Cc = g5
	Cd = g5
	Ce = g5
ed:
	Cf = 0
	Cg = B7
	Ch = B8
	Ci = B9
	Cj = Ca
	Ck = Cb
	Cl = Cc
	Cm = Cd
	Cn = Ce
ee:
	t = 0
	aq = j
	D = Cf
	ar = g
	as = Cg
	E = Ch
	F = Ci
	G = Cj
	H = Ck
	I = Cl
	J = Cm
	K = Cn
	L = t
	N = t
	at = t
	au = t
	av = t
	aw = t
	ax = t
	ay = t
	az = t
	aA = t
	aB = t
	aC = t
	aD = t
	aE = t
	aF = t
	aG = t
	goto a
d1:
	lQ = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < lQ {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = lQ + 1
ef:
	hi = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	lR = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < lR {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = lR + 1
eg:
	D1 = m.Env.PyException_GetTraceback(m, bM)
	a = m.M
	cl = bM
	aH = hi
	aI = D1
	goto d2
i:
	Cq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Cq
	g7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if g7 == Cq {
		goto al
	}
	Cr = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < Cr {
		goto al
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = Cs
	if Cs != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
al:
	lE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = lE
	Ct = *(*int32)(unsafe.Add(a, uint32(eZ)+88))
	L3 = m.G55
	g8 = 1568
	if Ct == lE {
		ap = g8
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(Ct)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(L3)))
	if ck == bL {
		goto am
	}
	L7 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	Cu = *(*int32)(unsafe.Add(a, uint32(L7)+84))
	if Cu&67108864 == 0 {
		goto eh
	}
	Ma = Fn11646(m, ck, bL)
	a = m.M
	lI = Ma
aW:
	if lI == 0 {
		ap = g8
		goto b
	}
am:
	g9 = m.G1
	Fn11626(m, g9+12996, 1568, g9+2932)
	a = m.M
	Fn11627(m, eZ, b+188, b+180, b+184)
	a = m.M
	Mi = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[248])))
	lJ = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[250])))
	Mj = *(*int32)(unsafe.Add(a, uint32(lJ)+12))
	eG = m.Env.X_PyDict_GetItem_KnownHash(m, Mi, lJ, Mj)
	a = m.M
	if eG == 0 {
		goto ei
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < Cz {
		aS = eG
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = Cz + 1
	aS = eG
aX:
	Mn = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	Mo = m.G21
	if Mn == Mo {
		goto ej
	}
	dd = 0
	eH = aS
	CG = -2147483647
	CH = U
ek:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dd
	Mp = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Mq
	eI = Fn11635(m, eH, CH, CG)
	a = m.M
	if dd == 0 {
		goto an
	}
	CI = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < CI {
		goto an
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = CJ
	if CJ != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
an:
	CK = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < CK {
		goto aY
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = CL
	if CL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
aY:
	ha = 1570
	if eI == 0 {
		ap = ha
		goto b
	}
	lM = 0
	Fn11676(m, eI, lM, lM, lM)
	a = m.M
	CM = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < CM {
		ap = ha
		goto b
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = CN
	if CN != 0 {
		ap = ha
		goto b
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
	ap = ha
b:
	CO = *(*int32)(unsafe.Add(a, uint32(eZ)+92))
	hb = *(*int32)(unsafe.Add(a, uint32(CO)))
	*(*int32)(unsafe.Add(a, uint32(CO))) = cl
	if hb == 0 {
		goto ao
	}
	CP = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < CP {
		goto ao
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = CQ
	if CQ != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
ao:
	if aH == 0 {
		goto ap
	}
	CR = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < CR {
		goto ap
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = CS
	if CS != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ap:
	CT = 0
	if aI == CT {
		goto aq
	}
	CU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < CU {
		goto aq
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = CV
	if CV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aq:
	h = 0
	aq = h
	D = h
	ar = g
	as = ap
	E = CT
	F = h
	G = h
	H = h
	I = h
	J = h
	K = h
	L = h
	N = h
	at = h
	au = h
	av = h
	aw = h
	ax = h
	ay = h
	az = h
	aA = h
	aB = h
	aC = h
	aD = h
	aE = h
	aF = h
	aG = h
	goto a
aZ:
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if g6 == 0 {
		goto i
	}
	Co = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < Co {
		goto i
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = Cp
	if Cp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
	goto i
d3:
	lV = m.Env.PyErr_Occurred(m)
	a = m.M
	if lV == 0 {
		goto a0
	}
	D4 = m.G16
	D5 = *(*int32)(unsafe.Add(a, uint32(D4)))
	D6 = m.Env.PyErr_GivenExceptionMatches(m, lV, D5)
	a = m.M
	if D6 != 0 {
		goto el
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	goto aZ
a0:
	hk = Fn11645(m, hj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hk
	if hk == 0 {
		goto aZ
	}
	aT = hk
	goto d5
el:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a0
d6:
	hl = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hl
	cm = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	lW = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < lW {
		goto em
	}
	*(*int32)(unsafe.Add(a, uint32(hl))) = lW + 1
em:
	lX = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lX {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = lX + 1
en:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cm
	hm = 2
	hn = b + 168
	lY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < lY {
		e0 = cm
		e1 = hn
		e2 = hm
		goto af
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = lZ
	if lZ != 0 {
		e0 = cm
		e1 = hn
		e2 = hm
		goto af
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
	e0 = cm
	e1 = hn
	e2 = hm
	goto af
aT:
	dc = 0
	B7 = mg
	B8 = dc
	B9 = dc
	Ca = dc
	Cb = dc
	Cc = dc
	Cd = dc
	Ce = B6
	goto ed
d7:
	md = 0
	me = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if md <= me {
		mf = me
		goto d8
	}
	da = 1571
	db = md
	goto j
d9:
	En = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[252])))
	Eo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mr = *(*int32)(unsafe.Add(a, uint32(Eo)+72))
	if mr == 0 {
		goto eo
	}
	Ep = m.T0[mr].(func(*base.Module, int32, int32) int32)(m, l0, mq)
	a = m.M
	e7 = Ep
ep:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e7
	ms = 1573
	if e7 != 0 {
		goto eq
	}
	da = ms
	db = 0
	goto j
eo:
	Eq = m.Env.PyObject_GetAttr(m, l0, mq)
	a = m.M
	e7 = Eq
	goto ep
eq:
	mt = 0
	Er = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[253])))
	mu = Fn11826(m, e7, Es)
	a = m.M
	if mu < mt {
		B0 = mt
		B1 = ms
		goto a1
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mv = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < mv {
		goto a2
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = mw
	if mw != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
a2:
	mx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mx
	if mu == mx {
		goto a3
	}
	hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hy
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hy
	Et = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[254])))
	my = Fn11635(m, Eu, b+172, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = my
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if e8 == hy {
		di = my
		goto er
	}
	mz = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < mz {
		goto a4
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = mA
	if mA != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
a4:
	Ev = *(*int32)(unsafe.Add(a, uint32(b)+184))
	di = Ev
er:
	mB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = mB
	if di != 0 {
		goto es
	}
	da = 1574
	db = mB
	goto j
a1:
	cj = 0
	Cf = B0
	Cg = B1
	Ch = cj
	Ci = cj
	Cj = cj
	Ck = cj
	Cl = cj
	Cm = cj
	Cn = cj
	goto ee
a3:
	mE = m.G1
	Ew = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[248])))
	hz = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[255])))
	Ex = *(*int32)(unsafe.Add(a, uint32(hz)+12))
	dj = m.Env.X_PyDict_GetItem_KnownHash(m, Ew, hz, Ex)
	a = m.M
	if dj == 0 {
		goto et
	}
	mF = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < mF {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = mF + 1
eu:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dj
	e9 = dj
ev:
	mI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	mJ = *(*int32)(unsafe.Add(a, uint32(mI)+52))
	mK = *(*int32)(unsafe.Add(a, uint32(mI)+56))
	if mK == 0 {
		goto a5
	}
	mL = *(*int32)(unsafe.Add(a, uint32(mK)+4))
	if mL == 0 {
		goto a5
	}
	EB = m.T0[mL].(func(*base.Module, int32, int32) int32)(m, j, e9)
	a = m.M
	fa = EB
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fa
	mM = 1575
	if fa == 0 {
		BY = mM
		goto a7
	}
	hB = *(*int32)(unsafe.Add(a, uint32(b)+184))
	mN = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < mN {
		goto a8
	}
	mO = mN + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = mO
	if mO != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
a8:
	mP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mP
	EF = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[256])))
	mR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	EG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	mS = *(*int32)(unsafe.Add(a, uint32(EG)+76))
	if mS == mP {
		goto ew
	}
	EH = m.T0[mS].(func(*base.Module, int32, int32, int32) int32)(m, l0, mQ, mR)
	a = m.M
	mT = EH
ex:
	mU = 0
	if mT < mU {
		B0 = mU
		B1 = mM
		goto a1
	}
	hC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	mV = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < mV {
		goto a9
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = mW
	if mW != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
a9:
	hD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hD
	mX = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[248])))
	hE = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[257])))
	EK = *(*int32)(unsafe.Add(a, uint32(hE)+12))
	dk = m.Env.X_PyDict_GetItem_KnownHash(m, EJ, hE, EK)
	a = m.M
	if dk == hD {
		goto ey
	}
	mY = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < mY {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = mY + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dk
	aU = dk
eA:
	EO = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(EO)+uint32(_consts[252])))
	EP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m2 = *(*int32)(unsafe.Add(a, uint32(EP)+72))
	if m2 == 0 {
		goto eB
	}
	EQ = m.T0[m2].(func(*base.Module, int32, int32) int32)(m, l0, m1)
	a = m.M
	cn = EQ
eC:
	co = 1577
	if cn == 0 {
		BY = co
		goto a7
	}
	ES = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	ET = m.G21
	if ES == ET {
		goto eD
	}
	fb = aU
	fc = -2147483646
	fd = U
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	EU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = EU
	EV = Fn11635(m, fb, fd, fc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = EV
	fe = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if fe == 0 {
		goto as
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < m7 {
		goto as
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = m8
	if m8 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
as:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < m9 {
		goto ba
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = na
	if na != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ba:
	hK = *(*int32)(unsafe.Add(a, uint32(b)+180))
	nb = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < nb {
		goto bb
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = nc
	if nc != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
bb:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dl
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aJ == dl {
		g4 = dl
		goto o
	}
	nd = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	EW = m.G31
	if nd == EW {
		goto eE
	}
	EX = m.G32
	if nd != EX {
		goto eF
	}
	ne = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if ne != 2 {
		dn = ne
		goto bc
	}
	nf = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(nf)))
	ng = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ng {
		nh = nf
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = ng + 1
	EY = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	nh = EY
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dm
	hL = *(*int32)(unsafe.Add(a, uint32(nh)+4))
	ni = *(*int32)(unsafe.Add(a, uint32(hL)))
	if ni <= 1073741823 {
		no = ni
		hO = hL
		np = dm
		goto bd
	}
	dp = hL
	dq = dm
be:
	hP = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nq = *(*int32)(unsafe.Add(a, uint32(hP)))
	if nq <= 1073741823 {
		goto eH
	}
	ds = b + 188
	u = dp
	w = dq
p:
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(ds))) = dt
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dt
	ff = Fn11827(m, w, u, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ff
	nK = 1580
	if ff == dt {
		g2 = nK
		g3 = dt
		goto q
	}
	Ff = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[258])))
	Fg = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(Fg)+76))
	if nM == 0 {
		goto eI
	}
	Fh = m.T0[nM].(func(*base.Module, int32, int32, int32) int32)(m, l0, nL, ff)
	a = m.M
	nN = Fh
eJ:
	nO = 0
	if nN < nO {
		BF = nO
		BG = nK
		goto bf
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nP = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < nP {
		goto bg
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = nQ
	if nQ != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
bg:
	nR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = nR
	Fj = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[258])))
	Fk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nT = *(*int32)(unsafe.Add(a, uint32(Fk)+72))
	if nT == nR {
		goto eK
	}
	Fl = m.T0[nT].(func(*base.Module, int32, int32) int32)(m, l0, nS)
	a = m.M
	fg = Fl
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fg
	nU = 1582
	if fg == 0 {
		BA = nU
		goto bh
	}
	nV = 0
	Fn = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(Fn)+uint32(_consts[259])))
	nW = Fn11833(m, fg, Fo)
	a = m.M
	if nW < nV {
		BF = nV
		BG = nU
		goto bf
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	nX = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < nX {
		goto bi
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = nY
	if nY != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
bi:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fh
	if nW == fh {
		goto eM
	}
	Fp = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[250])))
	aK = Fn11624(m, Fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aK
	hY = 1583
	if aK == 0 {
		g2 = hY
		g3 = fh
		goto q
	}
	Fr = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	Fs = m.G21
	if Fr == Fs {
		goto eN
	}
	h0 = 0
	du = aK
	n3 = -2147483647
	n4 = U
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h0
	Ft = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Fu
	Fv = Fn11635(m, du, n4, n3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Fv
	Fn11604(m, h0)
	a = m.M
	n5 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < n5 {
		goto bj
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = n6
	if n6 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
bj:
	h1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = h1
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if n7 == h1 {
		g2 = hY
		g3 = h1
		goto q
	}
	fj = 0
	Fn11676(m, n7, fj, fj, fj)
	a = m.M
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	n8 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < n8 {
		goto bk
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = n9
	if n9 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
bk:
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = oa
	BC = hY
	BD = fj
	BE = oa
eP:
	lz = BC
	lA = BD
	lB = BE
	lC = 0
bl:
	lD = 0
	BH = lz
	BI = lA
	BJ = lB
	BK = lC
	BL = lD
	BM = lD
	BN = lD
eQ:
	BO = 0
	BP = BO
	BQ = BH
	BR = BI
	BS = BJ
	BT = BK
	BU = BL
	BV = BM
	BW = BN
	BX = BO
eR:
	v = 0
	aq = j
	D = BP
	ar = g
	as = BQ
	E = BR
	F = BS
	G = BT
	H = BU
	I = BV
	J = BW
	K = BX
	L = v
	N = v
	at = v
	au = v
	av = v
	aw = v
	ax = v
	ay = v
	az = v
	aA = v
	aB = v
	aC = v
	aD = v
	aE = v
	aF = u
	aG = w
	goto a
es:
	mC = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < mC {
		goto bm
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = mD
	if mD != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bm:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	goto a3
et:
	mG = m.Env.PyErr_Occurred(m)
	a = m.M
	if mG == 0 {
		goto bn
	}
	Ey = m.G16
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)))
	EA = m.Env.PyErr_GivenExceptionMatches(m, mG, Ez)
	a = m.M
	if EA != 0 {
		goto eS
	}
	mH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = mH
	da = 1575
	db = mH
	goto j
bn:
	hA = Fn11645(m, hz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hA
	if hA != 0 {
		e9 = hA
		goto ev
	}
	da = 1575
	db = 0
	goto j
eS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bn
a5:
	if mJ == 0 {
		goto eT
	}
	EC = *(*int32)(unsafe.Add(a, uint32(mJ)+12))
	if EC != 0 {
		ED = Fn11798(m, j, e9)
		a = m.M
		fa = ED
		goto a6
	}
eT:
	EE = Fn11799(m, j, e9)
	a = m.M
	fa = EE
	goto a6
a7:
	BZ = 0
	bI = BY
	bJ = BZ
	bK = BZ
	goto e
ew:
	EI = m.Env.PyObject_SetAttr(m, l0, mQ, mR)
	a = m.M
	mT = EI
	goto ex
ey:
	mZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if mZ == 0 {
		goto bo
	}
	EL = m.G16
	EM = *(*int32)(unsafe.Add(a, uint32(EL)))
	EN = m.Env.PyErr_GivenExceptionMatches(m, mZ, EM)
	a = m.M
	if EN != 0 {
		goto eU
	}
	hF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hF
	bI = 1577
	bJ = hF
	bK = hF
	goto e
bo:
	hG = Fn11645(m, hE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = hG
	if hG != 0 {
		aU = hG
		goto eA
	}
	m0 = 0
	bI = 1577
	bJ = m0
	bK = m0
	goto e
eU:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bo
eB:
	ER = m.Env.PyObject_GetAttr(m, l0, m1)
	a = m.M
	cn = ER
	goto eC
eD:
	hH = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hH
	cp = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	m3 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < m3 {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(hH))) = m3 + 1
eV:
	m4 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < m4 {
		goto eW
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = m4 + 1
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cp
	hI = 3
	hJ = b + 168
	m5 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < m5 {
		fb = cp
		fc = hI
		fd = hJ
		goto ar
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = m6
	if m6 != 0 {
		fb = cp
		fc = hI
		fd = hJ
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	fb = cp
	fc = hI
	fd = hJ
	goto ar
o:
	bI = co
	bJ = 0
	bK = g4
	goto e
bp:
	m.Env.X_Py_Dealloc(m, nH)
	a = m.M
	ds = nG
	u = nI
	w = nJ
	goto p
eH:
	nE = nq + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = nE
	nF = b + 188
	if nE != 0 {
		ds = nF
		u = dp
		w = dq
		goto p
	}
	nG = nF
	nH = hP
	nI = dp
	nJ = dq
	goto bp
eF:
	nr = m.Env.PyObject_GetIter(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = nr
	if nr == 0 {
		g4 = dl
		goto o
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ns = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < ns {
		goto bq
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = nt
	if nt != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
bq:
	hR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = hR
	nu = *(*int32)(unsafe.Add(a, uint32(b)+184))
	E6 = *(*int32)(unsafe.Add(a, uint32(nu)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(E6)+112))
	cq = m.T0[hS].(func(*base.Module, int32) int32)(m, nu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cq
	if cq == hR {
		nv = hR
		goto eX
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dr = m.T0[hS].(func(*base.Module, int32) int32)(m, E7)
	a = m.M
	if dr != 0 {
		goto eY
	}
	nv = 1
eX:
	hT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	nw = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < nw {
		goto br
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = nx
	if nx != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
br:
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hU
	E8 = Fn11788(m)
	a = m.M
	if E8 != 0 {
		g4 = hU
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = nv
	ny = m.G1
	if cq != 0 {
		goto eZ
	}
	nz = 21920
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ny + nz
	E9 = m.G22
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)))
	Fb = m.Env.PyErr_Format(m, Fa, ny+45284, b+160)
	a = m.M
	bI = co
	bJ = 0
	bK = hU
	goto e
bd:
	*(*int32)(unsafe.Add(a, uint32(hO))) = no + 1
	dp = hO
	dq = np
	goto be
e1:
	do = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = do
	nm = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < nm {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = nm + 1
e2:
	hN = *(*int32)(unsafe.Add(a, uint32(aJ)+20))
	nn = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741824 <= nn {
		dp = hN
		dq = do
		goto be
	}
	no = nn
	hO = hN
	np = do
	goto bd
bc:
	if dn < 3 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	EZ = m.G1
	E0 = m.G22
	E1 = *(*int32)(unsafe.Add(a, uint32(E0)))
	E2 = m.Env.PyErr_Format(m, E1, EZ+104371, b+128)
	a = m.M
	bI = co
	bJ = 0
	bK = dl
	goto e
eE:
	nj = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if nj == 2 {
		goto e1
	}
	dn = nj
	goto bc
e3:
	hM = 0
	if dn < hM {
		g4 = hM
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dn
	nk = m.G1
	if dn == 1 {
		goto e4
	}
	nl = 21920
e5:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = nk + nl
	E3 = m.G22
	E4 = *(*int32)(unsafe.Add(a, uint32(E3)))
	E5 = m.Env.PyErr_Format(m, E4, nk+45284, b+144)
	a = m.M
	bI = co
	bJ = 0
	bK = hM
	goto e
e4:
	nl = 104833
	goto e5
eY:
	nA = 0
	Fc = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fd = m.T0[hS].(func(*base.Module, int32) int32)(m, Fc)
	a = m.M
	Fe = Fn11787(m, Fd, 2)
	a = m.M
	if nA <= Fe {
		goto e6
	}
	B2 = co
	B3 = dr
	B4 = 0
	B5 = nA
	goto ec
eZ:
	nz = 104833
	goto e0
e6:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	nB = *(*int32)(unsafe.Add(a, uint32(hV)))
	if !(nB <= 1073741823) {
		ds = b + 184
		u = dr
		w = cq
		goto p
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = nC
	nD = b + 184
	if nC == 0 {
		nG = nD
		nH = hV
		nI = dr
		nJ = cq
		goto bp
	}
	ds = nD
	u = dr
	w = cq
	goto p
q:
	eF = 0
	BH = g2
	BI = eF
	BJ = eF
	BK = eF
	BL = eF
	BM = eF
	BN = g3
	goto eQ
eI:
	Fi = m.Env.PyObject_SetAttr(m, l0, nL, ff)
	a = m.M
	nN = Fi
	goto eJ
bf:
	ci = 0
	BP = BF
	BQ = BG
	BR = ci
	BS = ci
	BT = ci
	BU = ci
	BV = ci
	BW = ci
	BX = ci
	goto eR
eK:
	Fm = m.Env.PyObject_GetAttr(m, l0, nS)
	a = m.M
	fg = Fm
	goto eL
bh:
	BB = 0
	BC = BA
	BD = BB
	BE = BB
	goto eP
eM:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	ob = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ob {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ob + 1
e7:
	Fw = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[258])))
	Fx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	od = *(*int32)(unsafe.Add(a, uint32(Fx)+72))
	if od == 0 {
		goto e8
	}
	Fy = m.T0[od].(func(*base.Module, int32, int32) int32)(m, l0, oc)
	a = m.M
	cr = Fy
e9:
	oe = 1584
	if cr == 0 {
		g2 = oe
		g3 = fh
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cr
	of = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = FA
	FB = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	FC = m.Env.PyObject_VectorcallMethod(m, FB, b+168, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = FC
	og = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < og {
		goto bs
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = oh
	if oh != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < oi {
		goto bt
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = oj
	if oj != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bt:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fk == 0 {
		BA = oe
		goto bh
	}
	ok = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < ok {
		goto bu
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = ol
	if ol != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
bu:
	h3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h3
	FD = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[262])))
	h4 = Fn11624(m, FE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h4
	om = 1585
	if h4 != 0 {
		goto fa
	}
	on = 0
	lz = om
	lA = on
	lB = on
	lC = h3
	goto bl
eN:
	fi = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	nZ = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < nZ {
		goto fb
	}
	*(*int32)(unsafe.Add(a, uint32(hZ))) = nZ + 1
fb:
	n0 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < n0 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = n0 + 1
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fi
	n1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < n1 {
		goto bv
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = n2
	if n2 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bv:
	h0 = hZ
	du = fi
	n3 = 2
	n4 = b + 168
	goto eO
e8:
	Fz = m.Env.PyObject_GetAttr(m, l0, oc)
	a = m.M
	cr = Fz
	goto e9
fa:
	V = Fn11809(m, j, h4)
	a = m.M
	if V == 0 {
		oo = 0
		lz = om
		lA = oo
		lB = oo
		lC = h3
		goto bl
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	op = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < op {
		goto bw
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = oq
	if oq != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g
	or = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < or {
		os = g
		goto fd
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = or + 1
	FF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	os = FF
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = os
	h6 = 0
	FG = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[263])))
	aV = m.Env.PyObject_VectorcallMethod(m, FH, b+168, int32(-2147483646), h6)
	a = m.M
	FI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn11604(m, FI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h6
	if aV == 0 {
		l = 0
		aq = j
		D = l
		ar = g
		as = 1586
		E = l
		F = h6
		G = l
		H = l
		I = l
		J = l
		K = l
		L = l
		N = l
		at = l
		au = l
		av = l
		aw = l
		ax = l
		ay = l
		az = l
		aA = l
		aB = l
		aC = l
		aD = l
		aE = V
		aF = u
		aG = w
		goto a
	}
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h7
	FJ = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[264])))
	aW = Fn11624(m, FK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aW
	ot = 1587
	if aW == h7 {
		goto bx
	}
	FL = m.G1
	ou = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[265])))
	FM = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ov = *(*int32)(unsafe.Add(a, uint32(FM)+72))
	if ov == 0 {
		goto fe
	}
	FN = m.T0[ov].(func(*base.Module, int32, int32) int32)(m, aW, ou)
	a = m.M
	h8 = FN
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = h8
	if h8 == 0 {
		goto bx
	}
	ow = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < ow {
		goto by
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ox
	if ox != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	FP = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	FQ = m.G21
	if FP != FQ {
		fl = -2147483647
		fm = U
		goto at
	}
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ia
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+8))
	oy = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < oy {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = oy + 1
fg:
	oz = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < oz {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(ib))) = oz + 1
fh:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ib
	id = 2
	ie = b + 168
	oA = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < oA {
		fl = id
		fm = ie
		goto at
	}
	oB = oA + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = oB
	if oB != 0 {
		fl = id
		fm = ie
		goto at
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
	fl = id
	fm = ie
at:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aV
	FR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = FR
	FS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	i = Fn11635(m, FS, fm, fl)
	a = m.M
	FT = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn11604(m, FT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	ig = *(*int32)(unsafe.Add(a, uint32(b)+184))
	oC = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < oC {
		goto bz
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = oD
	if oD != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
bz:
	oE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = oE
	if i != 0 {
		goto fi
	}
	n = 0
	aq = j
	D = oE
	ar = g
	as = ot
	E = n
	F = n
	G = n
	H = n
	I = n
	J = n
	K = n
	L = n
	N = n
	at = n
	au = n
	av = n
	aw = n
	ax = n
	ay = n
	az = n
	aA = n
	aB = n
	aC = n
	aD = aV
	aE = V
	aF = u
	aG = w
	goto a
bx:
	p = 0
	aq = j
	D = p
	ar = g
	as = ot
	E = p
	F = p
	G = h7
	H = p
	I = p
	J = p
	K = p
	L = p
	N = p
	at = p
	au = p
	av = p
	aw = p
	ax = p
	ay = p
	az = p
	aA = p
	aB = p
	aC = p
	aD = aV
	aE = V
	aF = u
	aG = w
	goto a
fe:
	FO = m.Env.PyObject_GetAttr(m, aW, ou)
	a = m.M
	h8 = FO
	goto ff
fi:
	oF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < oF {
		goto bA
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = oG
	if oG != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bA:
	FU = m.G1
	ih = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[259])))
	oH = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < oH {
		fn = ih
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(ih))) = oH + 1
	FV = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[259])))
	fn = FW
fj:
	oI = 0
	oJ = Fn11931(m, fn, V)
	a = m.M
	if oI <= oJ {
		goto fk
	}
	q = 0
	xh = q
	xi = 1589
	xj = q
	xk = q
	xl = q
	xm = q
	xn = q
	xo = q
	xp = oI
	xq = q
	xr = q
	xs = q
	xt = q
	xu = q
	xv = q
	xw = q
	xx = q
	xy = q
	xz = q
	xA = q
	xB = fn
fl:
	aq = j
	D = xh
	ar = i
	as = xi
	E = xj
	F = xk
	G = xl
	H = xm
	I = xn
	J = xo
	K = xp
	L = xq
	N = xr
	at = xs
	au = xt
	av = xu
	aw = xv
	ax = xw
	ay = xx
	az = xy
	aA = xz
	aB = xA
	aC = xB
	aD = aV
	aE = V
	aF = u
	aG = w
	goto a
c:
	aq = j
	D = bo
	ar = i
	as = bp
	E = bq
	F = br
	G = bs
	H = bt
	I = bu
	J = bv
	K = bw
	L = bx
	N = by
	at = bz
	au = bA
	av = bB
	aw = bC
	ax = bD
	ay = bE
	az = bF
	aA = bG
	aB = bH
	aC = aX
	aD = aV
	aE = V
	aF = u
	aG = w
	goto a
bB:
	g1 = 0
	bo = Bq
	bp = Br
	bq = Bs
	br = Bt
	bs = Bu
	bt = Bv
	bu = Bw
	bv = Bx
	bw = By
	bx = g1
	by = g1
	bz = g1
	bA = g1
	bB = x
	bC = y
	bD = O
	bE = W
	bF = aL
	bG = bO
	bH = Bz
	goto c
bC:
	Bq = 0
	Br = Bh
	Bs = Bi
	Bt = Bj
	Bu = Bk
	Bv = Bl
	Bw = Bm
	Bx = Bn
	By = Bo
	Bz = Bp
	goto bB
au:
	ly = 0
	Bh = ls
	Bi = lt
	Bj = lu
	Bk = lv
	Bl = lw
	Bm = ly
	Bn = ly
	Bo = ly
	Bp = lx
	goto bC
bD:
	Bg = 0
	ls = Bc
	lt = Bd
	lu = Be
	lv = Bg
	lw = Bg
	lx = Bf
	goto au
av:
	Bb = 0
	ls = lo
	lt = lp
	lu = Bb
	lv = Bb
	lw = lq
	lx = lr
	goto au
r:
	lo = gY
	lp = 0
	lq = gZ
	lr = g0
	goto av
bE:
	gX = 0
	aq = j
	D = A2
	ar = i
	as = A3
	E = A4
	F = A5
	G = A6
	H = A7
	I = A8
	J = A9
	K = Ba
	L = gX
	N = gX
	at = gX
	au = gX
	av = x
	aw = y
	ax = O
	ay = W
	az = aL
	aA = bO
	aB = bP
	aC = aX
	aD = aV
	aE = V
	aF = u
	aG = w
	goto a
bF:
	A2 = 0
	A3 = AU
	A4 = AV
	A5 = AW
	A6 = AX
	A7 = AY
	A8 = AZ
	A9 = A0
	Ba = A1
	goto bE
bG:
	ln = 0
	AU = AP
	AV = AQ
	AW = AR
	AX = AS
	AY = AT
	AZ = ln
	A0 = ln
	A1 = ln
	goto bF
s:
	AO = 0
	AP = gU
	AQ = gV
	AR = AO
	AS = AO
	AT = gW
	goto bG
aw:
	gU = ll
	gV = 0
	gW = lm
	goto s
bH:
	gU = ik
	gV = ct
	gW = AN
	goto s
bI:
	AM = 0
	AP = o0
	AQ = AK
	AR = AL
	AS = AM
	AT = AM
	goto bG
bJ:
	lo = AI
	lp = 0
	lq = AJ
	lr = d
	goto av
bK:
	c9 = 0
	Bh = AG
	Bi = c9
	Bj = c9
	Bk = c9
	Bl = c9
	Bm = c9
	Bn = c9
	Bo = AH
	Bp = d
	goto bC
ax:
	lk = 0
	ls = lh
	lt = lk
	lu = lk
	lv = li
	lw = lk
	lx = lj
	goto au
bL:
	lo = pU
	lp = i
	lq = iI
	lr = d
	goto av
bM:
	bo = As
	bp = At
	bq = Au
	br = Av
	bs = Aw
	bt = Ax
	bu = Ay
	bv = Az
	bw = AA
	bx = AB
	by = AC
	bz = AD
	bA = AE
	bB = x
	bC = y
	bD = O
	bE = AF
	bF = bU
	bG = o
	bH = d
	goto c
bN:
	bo = Ae
	bp = Af
	bq = Ag
	br = Ah
	bs = Ai
	bt = Aj
	bu = Ak
	bv = Al
	bw = Am
	bx = An
	by = Ao
	bz = Ap
	bA = Aq
	bB = x
	bC = y
	bD = O
	bE = Ar
	bF = bU
	bG = o
	bH = d
	goto c
bO:
	bn = 0
	Ae = bn
	Af = z9
	Ag = Aa
	Ah = Ab
	Ai = Ac
	Aj = Ad
	Ak = bn
	Al = bn
	Am = bn
	An = bn
	Ao = bn
	Ap = bn
	Aq = bn
	Ar = bV
	goto bN
ay:
	z8 = 0
	z9 = le
	Aa = lf
	Ab = z8
	Ac = z8
	Ad = lg
	goto bO
bP:
	af = 0
	As = z6
	At = z7
	Au = af
	Av = af
	Aw = af
	Ax = af
	Ay = af
	Az = af
	AA = af
	AB = af
	AC = af
	AD = af
	AE = af
	AF = bV
	goto bM
bQ:
	le = qq
	lf = o
	lg = z5
	goto ay
bR:
	bo = zP
	bp = zQ
	bq = zR
	br = zS
	bs = zT
	bt = zU
	bu = zV
	bv = zW
	bw = zX
	bx = zY
	by = zZ
	bz = z0
	bA = z1
	bB = z2
	bC = z3
	bD = z4
	bE = bV
	bF = bU
	bG = a2
	bH = d
	goto c
bS:
	ae = 0
	zP = ae
	zQ = 1608
	zR = ae
	zS = ae
	zT = ae
	zU = dE
	zV = ae
	zW = ae
	zX = ae
	zY = ae
	zZ = ae
	z0 = ae
	z1 = ae
	z2 = x
	z3 = y
	z4 = O
	goto bR
bT:
	zP = zA
	zQ = zB
	zR = zC
	zS = zD
	zT = zE
	zU = zF
	zV = zG
	zW = zH
	zX = zI
	zY = zJ
	zZ = zK
	z0 = zL
	z1 = zM
	z2 = zN
	z3 = zO
	z4 = c
	goto bR
bU:
	zA = zo
	zB = zp
	zC = zq
	zD = zr
	zE = zs
	zF = zt
	zG = zu
	zH = zv
	zI = zw
	zJ = zx
	zK = zy
	zL = zz
	zM = 0
	zN = x
	zO = y
	goto bT
bV:
	zo = zd
	zp = ze
	zq = zf
	zr = zg
	zs = zh
	zt = zi
	zu = zj
	zv = zk
	zw = zl
	zx = zm
	zy = zn
	zz = 0
	goto bU
az:
	zd = k4
	ze = k5
	zf = k6
	zg = k7
	zh = k8
	zi = k9
	zj = la
	zk = lb
	zl = lc
	zm = ld
	zn = 0
	goto bV
bW:
	k4 = y4
	k5 = y5
	k6 = y6
	k7 = y7
	k8 = y8
	k9 = y9
	la = za
	lb = zb
	lc = zc
	ld = 0
	goto az
bX:
	y4 = 0
	y5 = yW
	y6 = yX
	y7 = yY
	y8 = yZ
	y9 = y0
	za = y1
	zb = y2
	zc = y3
	goto bW
bY:
	yV = 0
	yW = yP
	yX = yQ
	yY = yR
	yZ = yS
	y0 = yT
	y1 = yU
	y2 = yV
	y3 = yV
	goto bX
bZ:
	yP = yK
	yQ = yL
	yR = yM
	yS = yN
	yT = yO
	yU = 0
	goto bY
b0:
	yJ = 0
	yK = i2
	yL = i
	yM = yJ
	yN = yJ
	yO = dE
	goto bZ
b1:
	c8 = 0
	yW = yH
	yX = c8
	yY = c8
	yZ = c8
	y0 = c8
	y1 = c8
	y2 = c8
	y3 = yI
	goto bX
aA:
	k3 = 0
	yP = k0
	yQ = k1
	yR = k3
	yS = k3
	yT = k3
	yU = k2
	goto bY
aB:
	k0 = kY
	k1 = 0
	k2 = kZ
	goto aA
aC:
	yK = kU
	yL = kV
	yM = kW
	yN = kX
	yO = 0
	goto bZ
t:
	yG = 0
	kU = gS
	kV = yG
	kW = yG
	kX = gT
	goto aC
k:
	yE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < yE {
		goto b2
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = yF
	if yF != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
b2:
	LW = Fn11788(m)
	a = m.M
	if LW != 0 {
		goto fm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ew
	LX = m.G1
	LY = m.G22
	LZ = *(*int32)(unsafe.Add(a, uint32(LY)))
	L0 = m.Env.PyErr_Format(m, LZ, LX+45284, b+112)
	a = m.M
fm:
	k4 = ev
	k5 = jF
	k6 = eB
	k7 = eA
	k8 = ey
	k9 = ez
	la = eE
	lb = eD
	lc = eC
	ld = 0
	goto az
b3:
	yD = 0
	ev = jH
	ew = yw
	ex = yx
	ey = yy
	ez = yz
	eA = yA
	eB = yB
	eC = yD
	eD = yD
	eE = yC
	goto k
b4:
	yw = yq
	yx = yr
	yy = ys
	yz = yt
	yA = yu
	yB = yv
	yC = 0
	goto b3
b5:
	yq = yl
	yr = ym
	ys = yn
	yt = 0
	yu = yo
	yv = yp
	goto b4
b6:
	yl = yh
	ym = yi
	yn = 0
	yo = yj
	yp = yk
	goto b5
b7:
	yh = ye
	yi = yf
	yj = 0
	yk = yg
	goto b6
b8:
	ye = yc
	yf = yd
	yg = 0
	goto b7
aD:
	zd = ak
	ze = kP
	zf = kQ
	zg = kR
	zh = kS
	zi = aN
	zj = R
	zk = al
	zl = aj
	zm = ac
	zn = kT
	goto bV
b9:
	kP = 1612
	kQ = ya
	kR = aO
	kS = ai
	kT = yb
	goto aD
aE:
	ya = aP
	yb = kO
	goto b9
l:
	x9 = 0
	zA = ek
	zB = el
	zC = em
	zD = en
	zE = eo
	zF = ep
	zG = eq
	zH = er
	zI = es
	zJ = et
	zK = eu
	zL = x9
	zM = x9
	zN = al
	zO = R
	goto bT
h:
	ek = cY
	el = cZ
	em = c0
	en = c1
	eo = c2
	ep = c3
	eq = c4
	er = c5
	es = c6
	et = c7
	eu = 0
	goto l
ca:
	cY = ak
	cZ = 1614
	c0 = x2
	c1 = x3
	c2 = x4
	c3 = x5
	c4 = x6
	c5 = x7
	c6 = x8
	c7 = ac
	goto h
u:
	cY = gJ
	cZ = gK
	c0 = gL
	c1 = gM
	c2 = gN
	c3 = gO
	c4 = gP
	c5 = gQ
	c6 = gR
	c7 = 0
	goto h
d:
	gJ = 0
	gK = bf
	gL = bg
	gM = bh
	gN = bi
	gO = bj
	gP = bk
	gQ = bl
	gR = bm
	goto u
m:
	bf = ed
	bg = ee
	bh = ef
	bi = eg
	bj = eh
	bk = ei
	bl = ej
	bm = 0
	goto d
f:
	ed = cc
	ee = cd
	ef = ce
	eg = cf
	eh = cg
	ei = ch
	ej = 0
	goto m
v:
	gI = 0
	cc = gG
	cd = gI
	ce = gI
	cf = gI
	cg = gI
	ch = gH
	goto f
cb:
	x1 = 0
	cY = x1
	cZ = xT
	c0 = xU
	c1 = xV
	c2 = xW
	c3 = xX
	c4 = xY
	c5 = xZ
	c6 = x1
	c7 = x0
	goto h
cc:
	ec = 0
	xT = xQ
	xU = ec
	xV = ec
	xW = ec
	xX = ec
	xY = ec
	xZ = xR
	x0 = xS
	goto cb
cd:
	xP = 0
	gJ = xI
	gK = xJ
	gL = xK
	gM = xL
	gN = xM
	gO = xN
	gP = xO
	gQ = xP
	gR = xP
	goto u
ce:
	cX = 0
	bf = xG
	bg = cX
	bh = cX
	bi = cX
	bj = cX
	bk = cX
	bl = cX
	bm = xH
	goto d
aF:
	xF = 0
	cc = kK
	cd = kL
	ce = kM
	cf = kN
	cg = xF
	ch = xF
	goto f
g:
	xE = 0
	kK = ca
	kL = xE
	kM = xE
	kN = cb
	goto aF
w:
	eb = 0
	xT = b1
	xU = eb
	xV = eb
	xW = gF
	xX = eb
	xY = eb
	xZ = eb
	x0 = r
	goto cb
aG:
	xC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < xC {
		goto cf
	}
	xD = xC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = xD
	if xD != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cf:
	LR = Fn11788(m)
	a = m.M
	if LR != 0 {
		goto fn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kJ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kI
	LS = m.G1
	LT = m.G22
	LU = *(*int32)(unsafe.Add(a, uint32(LT)))
	LV = m.Env.PyErr_Format(m, LU, LS+45284, b+64)
	a = m.M
fn:
	gE = 0
	xI = cH
	xJ = b1
	xK = gE
	xL = gE
	xM = 0
	xN = gE
	xO = gE
	goto cd
aH:
	ea = 0
	bf = kF
	bg = ea
	bh = ea
	bi = ea
	bj = ea
	bk = kG
	bl = ea
	bm = kH
	goto d
fk:
	oK = b + 172
	bN = 0
	oL = oJ
	O = bN
	x = bN
	bO = bN
	y = bN
	aX = fn
	aY = bN
	aL = bN
	W = bN
fo:
	if oL == 0 {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i
	oM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < oM {
		goto fq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = oM + 1
fq:
	FX = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[266])))
	ii = Fn11624(m, FY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ii
	oN = 1590
	if ii != 0 {
		goto fr
	}
	oO = 0
	Bc = oN
	Bd = oO
	Be = oO
	Bf = aY
	goto bD
cg:
	kE = 0
	xh = w7
	xi = w8
	xj = w9
	xk = xa
	xl = xb
	xm = xc
	xn = xd
	xo = xe
	xp = xf
	xq = xg
	xr = kE
	xs = kE
	xt = kE
	xu = al
	xv = R
	xw = c
	xx = bV
	xy = bU
	xz = a2
	xA = d
	xB = d3
	goto fl
ch:
	gD = 0
	w7 = gD
	w8 = w1
	w9 = w2
	xa = w3
	xb = w4
	xc = w5
	xd = w6
	xe = gD
	xf = gD
	xg = gD
	goto cg
ci:
	gC = 0
	w1 = wZ
	w2 = gC
	w3 = gC
	w4 = w0
	w5 = gC
	w6 = gC
	goto ch
fp:
	Lg = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[258])))
	Lh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vN = *(*int32)(unsafe.Add(a, uint32(Lh)+72))
	if vN == 0 {
		goto fs
	}
	Li = m.T0[vN].(func(*base.Module, int32, int32) int32)(m, l0, vM)
	a = m.M
	gt = Li
ft:
	vO = 0
	if gt != 0 {
		goto fu
	}
	lh = 1636
	li = vO
	lj = aY
	goto ax
fv:
	bc = 0
	w7 = bc
	w8 = 1589
	w9 = bc
	xa = bc
	xb = bc
	xc = bc
	xd = bc
	xe = bc
	xf = vK
	xg = bc
	goto cg
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ii
	FZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = FZ
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[263])))
	oP = 0
	bP = m.Env.PyObject_VectorcallMethod(m, F1, b+168, int32(-2147483646), oP)
	a = m.M
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn11604(m, F2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = oP
	ij = *(*int32)(unsafe.Add(a, uint32(b)+188))
	oQ = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < oQ {
		goto cj
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = oR
	if oR != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
cj:
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cs
	if bP == cs {
		gY = oN
		gZ = cs
		g0 = aY
		goto r
	}
	Fn11604(m, aY)
	a = m.M
	ik = 1591
	oS = m.Env.PyObject_Size(m, bP)
	a = m.M
	if oS == -1 {
		ll = ik
		lm = cs
		goto aw
	}
	ct = m.Env.PyLong_FromSsize_t(m, oS)
	a = m.M
	if ct == 0 {
		ll = ik
		lm = cs
		goto aw
	}
	F3 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[266])))
	il = Fn11624(m, F4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = il
	if il == 0 {
		AN = cs
		goto bH
	}
	oT = 0
	oU = Fn11838(m, ct, il)
	a = m.M
	if oU < oT {
		AN = oT
		goto bH
	}
	oV = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < oV {
		goto ck
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = oW
	if oW != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
ck:
	im = *(*int32)(unsafe.Add(a, uint32(b)+188))
	oX = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < oX {
		goto cl
	}
	oY = oX + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = oY
	if oY != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
cl:
	oZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = oZ
	if oU == oZ {
		goto fw
	}
	F5 = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[250])))
	dv = Fn11624(m, F6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dv
	o0 = 1592
	if dv != 0 {
		goto fx
	}
	o1 = 0
	AK = o1
	AL = o1
	goto bI
fw:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dy
	fr = 1593
	Gd = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(Gd)+uint32(_consts[267])))
	aZ = Fn11624(m, Ge)
	a = m.M
	if aZ == dy {
		ll = fr
		lm = dy
		goto aw
	}
	Gf = m.G1
	pd = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[268])))
	Gg = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(Gg)+72))
	if pe == 0 {
		goto fy
	}
	Gh = m.T0[pe].(func(*base.Module, int32, int32) int32)(m, aZ, pd)
	a = m.M
	ag = Gh
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ag
	if ag != 0 {
		goto fA
	}
	gU = fr
	gV = aZ
	gW = dy
	goto s
fx:
	F7 = *(*int32)(unsafe.Add(a, uint32(dv)+4))
	F8 = m.G21
	if F7 == F8 {
		goto fB
	}
	dx = 0
	fo = -2147483647
	fp = U
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dx
	F9 = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(F9)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Ga
	Gb = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Gc = Fn11635(m, Gb, fp, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Gc
	Fn11604(m, dx)
	a = m.M
	ir = *(*int32)(unsafe.Add(a, uint32(b)+184))
	o6 = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < o6 {
		goto cm
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = o7
	if o7 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
cm:
	o8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = o8
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if o9 != 0 {
		goto fC
	}
	cu = 0
	AU = o0
	AV = cu
	AW = cu
	AX = cu
	AY = cu
	AZ = cu
	A0 = cu
	A1 = o8
	goto bF
fB:
	in = *(*int32)(unsafe.Add(a, uint32(dv)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	o2 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < o2 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = o2 + 1
fD:
	o3 = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < o3 {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = o3 + 1
fE:
	io = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = in
	ip = 2
	iq = b + 168
	o4 = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < o4 {
		dx = dw
		fo = ip
		fp = iq
		goto aI
	}
	o5 = o4 + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = o5
	if o5 != 0 {
		dx = dw
		fo = ip
		fp = iq
		goto aI
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
	dx = dw
	fo = ip
	fp = iq
	goto aI
fC:
	fq = 0
	Fn11676(m, o9, fq, fq, fq)
	a = m.M
	is = *(*int32)(unsafe.Add(a, uint32(b)+188))
	pa = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < pa {
		goto cn
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = pb
	if pb != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
cn:
	pc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pc
	AK = fq
	AL = pc
	goto bI
fy:
	Gi = m.Env.PyObject_GetAttr(m, aZ, pd)
	a = m.M
	ag = Gi
	goto fz
fA:
	pf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < pf {
		goto co
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = pg
	if pg != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
co:
	Gj = m.G1
	Gk = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[270])))
	dz = Fn11624(m, Gk)
	a = m.M
	if dz == 0 {
		gU = fr
		gV = 0
		gW = dy
		goto s
	}
	Gl = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	Gm = m.G21
	if Gl == Gm {
		goto fF
	}
	fs = -2147483646
	ft = ag
	fu = U
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bP
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Gn
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dz
	Go = Fn11635(m, ft, fu, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Go
	Gp = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn11604(m, Gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	pl = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < pl {
		goto cp
	}
	pm = pl + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = pm
	if pm != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
cp:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+180))
	pn = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < pn {
		goto cq
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = po
	if po != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
cq:
	pp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = pp
	d = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if d != 0 {
		goto fG
	}
	bQ = 0
	A2 = pp
	A3 = fr
	A4 = bQ
	A5 = bQ
	A6 = bQ
	A7 = bQ
	A8 = bQ
	A9 = bQ
	Ba = bQ
	goto bE
fF:
	it = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = it
	cv = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	ph = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < ph {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = ph + 1
fH:
	pi = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < pi {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = pi + 1
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cv
	iu = 3
	iv = b + 168
	pj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < pj {
		fs = iu
		ft = cv
		fu = iv
		goto aJ
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = pk
	if pk != 0 {
		fs = iu
		ft = cv
		fu = iv
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	fs = iu
	ft = cv
	fu = iv
	goto aJ
fG:
	pq = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < pq {
		goto cr
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = pr
	if pr != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cr:
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fv
	Gq = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[271])))
	ix = Fn11624(m, Gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ix
	fw = 1594
	if ix == fv {
		gY = fw
		gZ = fv
		g0 = d
		goto r
	}
	cw = Fn11809(m, d, ix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cw
	if cw == 0 {
		AI = fw
		AJ = fv
		goto bJ
	}
	iy = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ps = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < ps {
		goto cs
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = pt
	if pt != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
cs:
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iz
	Gs = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[272])))
	iA = Fn11624(m, Gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iA
	if iA == iz {
		AG = fw
		AH = iz
		goto bK
	}
	iB = 0
	pu = Fn11835(m, cw, iA)
	a = m.M
	if pu < iB {
		gY = fw
		gZ = iB
		g0 = d
		goto r
	}
	pv = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < pv {
		goto ct
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = pw
	if pw != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	iC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	px = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < px {
		goto cu
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = py
	if py != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
cu:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pz
	if pu == pz {
		goto fJ
	}
	iD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = iD
	iE = 1595
	Gu = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[250])))
	a0 = Fn11624(m, Gv)
	a = m.M
	if a0 == iD {
		AG = iE
		AH = iD
		goto bK
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Gx = m.G21
	if Gw == Gx {
		goto fK
	}
	dC = 0
	bR = a0
	fx = -2147483647
	fy = U
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dC
	Gy = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Gz
	GA = Fn11635(m, bR, fy, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = GA
	Fn11604(m, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	pE = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < pE {
		goto cv
	}
	pF = pE + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = pF
	if pF != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cv:
	pG = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if pG != 0 {
		goto fL
	}
	lh = iE
	li = 0
	lj = d
	goto ax
fJ:
	GB = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[252])))
	GC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pL = *(*int32)(unsafe.Add(a, uint32(GC)+72))
	if pL == 0 {
		goto fM
	}
	GD = m.T0[pL].(func(*base.Module, int32, int32) int32)(m, l0, pK)
	a = m.M
	fA = GD
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fA
	pM = 1596
	if fA == 0 {
		AI = pM
		AJ = iB
		goto bJ
	}
	iI = 0
	GF = m.G1
	GG = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[274])))
	pN = Fn11826(m, fA, GG)
	a = m.M
	if pN < iI {
		gY = pM
		gZ = iI
		g0 = d
		goto r
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	pO = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < pO {
		goto cw
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = pP
	if pP != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
cw:
	pQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pQ
	if pN == pQ {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d
	iK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iK
	GH = m.G1
	GI = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[254])))
	GJ = Fn11635(m, GI, oK, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = GJ
	Fn11604(m, iK)
	a = m.M
	fB = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fB != 0 {
		goto fO
	}
	lh = 1597
	li = iK
	lj = d
	goto ax
fK:
	dA = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	pA = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < pA {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = pA + 1
fP:
	pB = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < pB {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = pB + 1
fQ:
	iF = 2
	iG = b + 168
	pC = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < pC {
		dC = dB
		bR = dA
		fx = iF
		fy = iG
		goto aK
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = pD
	if pD != 0 {
		dC = dB
		bR = dA
		fx = iF
		fy = iG
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	dC = dB
	bR = dA
	fx = iF
	fy = iG
	goto aK
fL:
	fz = 0
	Fn11676(m, pG, fz, fz, fz)
	a = m.M
	iH = *(*int32)(unsafe.Add(a, uint32(b)+188))
	pH = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < pH {
		goto cy
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = pI
	if pI != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
cy:
	pJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pJ
	Bc = iE
	Bd = fz
	Be = pJ
	Bf = d
	goto bD
fM:
	GE = m.Env.PyObject_GetAttr(m, l0, pK)
	a = m.M
	fA = GE
	goto fN
cx:
	pT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < pT {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = pT + 1
fR:
	GK = m.G1
	GL = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[275])))
	cx = Fn11624(m, GL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cx
	pU = 1598
	if cx == 0 {
		goto bL
	}
	pV = Fn11809(m, d, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = pV
	if pV == 0 {
		goto bL
	}
	pW = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < pW {
		goto cz
	}
	pX = pW + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = pX
	if pX != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
cz:
	pY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = pY
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	GM = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = GM
	GN = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[263])))
	GP = m.Env.PyObject_VectorcallMethod(m, GO, b+168, int32(-2147483646), pY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = GP
	Fn11604(m, i)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(b)+184))
	pZ = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < pZ {
		goto cA
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = p0
	if p0 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
cA:
	p1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = p1
	o = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if o != 0 {
		goto fS
	}
	bS = 0
	Bq = p1
	Br = pU
	Bs = bS
	Bt = bS
	Bu = bS
	Bv = bS
	Bw = bS
	Bx = bS
	By = bS
	Bz = d
	goto bB
fO:
	pR = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < pR {
		goto cB
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = pS
	if pS != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	goto cx
fS:
	Fn11604(m, bO)
	a = m.M
	fC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fC
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fC
	p2 = 1599
	GQ = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[276])))
	a1 = Fn11624(m, GR)
	a = m.M
	if a1 == 0 {
		X = 0
		bo = X
		bp = p2
		bq = X
		br = X
		bs = X
		bt = fC
		bu = X
		bv = X
		bw = X
		bx = X
		by = X
		bz = X
		bA = X
		bB = x
		bC = y
		bD = O
		bE = W
		bF = aL
		bG = o
		bH = d
		goto c
	}
	GS = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	GT = m.G21
	if GS == GT {
		goto fT
	}
	bT = a1
	fD = -2147483647
	fE = U
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = o
	GU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = GU
	GV = Fn11635(m, bT, fE, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = GV
	GW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn11604(m, GW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	p7 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < p7 {
		goto cC
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = p8
	if p8 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cC:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bU != 0 {
		goto fU
	}
	Y = 0
	bo = Y
	bp = p2
	bq = Y
	br = Y
	bs = Y
	bt = fC
	bu = Y
	bv = Y
	bw = Y
	bx = Y
	by = Y
	bz = Y
	bA = Y
	bB = x
	bC = y
	bD = O
	bE = W
	bF = aL
	bG = o
	bH = d
	goto c
fT:
	iM = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = iM
	dD = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	p3 = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < p3 {
		goto fV
	}
	*(*int32)(unsafe.Add(a, uint32(iM))) = p3 + 1
fV:
	p4 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < p4 {
		goto fW
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = p4 + 1
fW:
	iN = 2
	iO = b + 168
	p5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < p5 {
		bT = dD
		fD = iN
		fE = iO
		goto aL
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = p6
	if p6 != 0 {
		bT = dD
		fD = iN
		fE = iO
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	bT = dD
	fD = iN
	fE = iO
	goto aL
fU:
	Fn11604(m, aL)
	a = m.M
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iP
	GX = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[277])))
	iQ = Fn11624(m, GY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iQ
	p9 = 1600
	if iQ == 0 {
		Z = 0
		Ae = Z
		Af = p9
		Ag = Z
		Ah = Z
		Ai = Z
		Aj = iP
		Ak = Z
		Al = Z
		Am = Z
		An = Z
		Ao = Z
		Ap = Z
		Aq = Z
		Ar = W
		goto bN
	}
	bV = Fn11809(m, d, iQ)
	a = m.M
	if bV == 0 {
		aa = 0
		As = aa
		At = p9
		Au = aa
		Av = aa
		Aw = aa
		Ax = iP
		Ay = aa
		Az = aa
		AA = aa
		AB = aa
		AC = aa
		AD = aa
		AE = aa
		AF = W
		goto bM
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	qa = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < qa {
		goto cD
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = qb
	if qb != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
cD:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fF
	Fn11604(m, W)
	a = m.M
	iS = 1601
	GZ = m.G1
	G2 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[278])))
	cy = Fn11624(m, G2)
	a = m.M
	if cy == 0 {
		le = iS
		lf = 0
		lg = fF
		goto ay
	}
	qc = Fn11870(m, bV, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qc
	if qc == 0 {
		le = iS
		lf = cy
		lg = fF
		goto ay
	}
	qd = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < qd {
		goto cE
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = qe
	if qe != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cE:
	G3 = m.G9
	cz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if G3 == cz {
		goto cF
	}
	G4 = m.G10
	if cz == G4 {
		goto cF
	}
	G6 = m.G5
	if cz != G6 {
		goto fX
	}
cF:
	G7 = m.G9
	qh = base.B2i32(cz != G7)
	fG = cz
fY:
	qi = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < qi {
		goto cG
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = qj
	if qj != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	fH = *(*int32)(unsafe.Add(a, uint32(o)))
	if qh != 0 {
		goto fZ
	}
	if 1073741823 < fH {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fH + 1
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	qk = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Ha
	ql = 0
	Hb = *(*int32)(unsafe.Add(a, uint32(qk)+uint32(_consts[280])))
	Hc = m.Env.PyObject_VectorcallMethod(m, Hb, b+168, int32(-2147483646), ql)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Hc
	Fn11604(m, o)
	a = m.M
	fI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fI != 0 {
		goto f1
	}
	iT = 0
	z9 = 1603
	Aa = iT
	Ab = iT
	Ac = ql
	Ad = iT
	goto bO
fX:
	qf = 0
	qg = m.Env.PyObject_IsTrue(m, cz)
	a = m.M
	if qg < qf {
		z6 = qf
		z7 = iS
		goto bP
	}
	G8 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	qh = base.B2i32(qg == 0)
	fG = G8
	goto fY
n:
	dE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dE
	Hs = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[281])))
	a3 = Fn11624(m, Ht)
	a = m.M
	if a3 == dE {
		goto bS
	}
	Hu = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	Hv = m.G21
	if Hu == Hv {
		goto f2
	}
	bW = a3
	fL = U
	fM = -2147483647
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a2
	Hw = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Hw
	Hx = Fn11635(m, bW, fL, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Hx
	Hy = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn11604(m, Hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	qI = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < qI {
		goto cH
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = qJ
	if qJ != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cH:
	c = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if c == 0 {
		goto bS
	}
	Fn11604(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	qK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < qK {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = qK + 1
f3:
	Hz = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[282])))
	i1 = Fn11624(m, HA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i1
	i2 = 1609
	if i1 == 0 {
		goto b0
	}
	cA = Fn11809(m, d, i1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cA
	if cA == 0 {
		goto b0
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	qL = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < qL {
		goto cI
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = qM
	if qM != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
cI:
	qN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = qN
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cA
	HD = m.Env.PyObject_VectorcallMethod(m, HC, b+168, int32(-2147483646), qN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = HD
	Fn11604(m, i)
	a = m.M
	qO = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < qO {
		goto cJ
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = qP
	if qP != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cJ:
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i4
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if i5 == i4 {
		yH = i2
		yI = i4
		goto b1
	}
	HE = m.G1
	qQ = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[283])))
	HF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(HF)+76))
	if qR == 0 {
		goto f4
	}
	HG = m.T0[qR].(func(*base.Module, int32, int32, int32) int32)(m, c, qQ, i5)
	a = m.M
	qS = HG
f5:
	fN = 0
	if qS < fN {
		kY = i2
		kZ = fN
		goto aB
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	qT = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < qT {
		goto cK
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = qU
	if qU != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = i
	qV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < qV {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = qV + 1
f6:
	fO = 1610
	HI = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[284])))
	cB = Fn11624(m, HJ)
	a = m.M
	if cB == 0 {
		kY = fO
		kZ = fN
		goto aB
	}
	qW = Fn11809(m, d, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = qW
	if qW != 0 {
		goto f7
	}
	k0 = fO
	k1 = cB
	k2 = fN
	goto aA
cL:
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	a2 = qD
	goto n
fZ:
	if 1073741823 < fH {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = fH + 1
f8:
	Hd = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(Hd)+uint32(_consts[285])))
	He = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qp = *(*int32)(unsafe.Add(a, uint32(He)+72))
	if qp == 0 {
		goto f9
	}
	Hf = m.T0[qp].(func(*base.Module, int32, int32) int32)(m, l0, qo)
	a = m.M
	s = Hf
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = s
	qq = 1606
	if s == 0 {
		z5 = fF
		goto bQ
	}
	Hh = m.G9
	if s == Hh {
		goto cM
	}
	Hi = m.G10
	if s == Hi {
		goto cM
	}
	Hj = m.G5
	if s != Hj {
		goto gb
	}
cM:
	Hk = m.G9
	qt = base.B2i32(s == Hk)
gc:
	fJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if qt != 0 {
		goto gd
	}
	if 1073741823 < fJ {
		goto cN
	}
	qu = fJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = qu
	if qu != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	Hl = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[286])))
	qv = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < qv {
		iV = iU
		goto ge
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = qv + 1
	Hm = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[286])))
	iV = Hn
ge:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = iV
	qy = iV
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qy
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = o
	Hp = m.G1
	Hq = *(*int32)(unsafe.Add(a, uint32(Hp)+uint32(_consts[280])))
	Hr = m.Env.PyObject_VectorcallMethod(m, Hq, b+168, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Hr
	Fn11604(m, o)
	a = m.M
	iW = *(*int32)(unsafe.Add(a, uint32(b)+184))
	qz = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < qz {
		goto cO
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = qA
	if qA != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
cO:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = iX
	fK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fK == iX {
		z6 = iX
		z7 = qq
		goto bP
	}
	qB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < qB {
		a2 = fK
		goto n
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = qC
	if qC != 0 {
		a2 = fK
		goto n
	}
	qD = fK
	goto cL
f1:
	qm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < qm {
		a2 = fI
		goto n
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = qn
	if qn == 0 {
		qD = fI
		goto cL
	}
	a2 = fI
	goto n
f9:
	Hg = m.Env.PyObject_GetAttr(m, l0, qo)
	a = m.M
	s = Hg
	goto ga
gb:
	qr = 0
	qs = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if qs < qr {
		z5 = qr
		goto bQ
	}
	qt = qs
	goto gc
gd:
	if 1073741823 < fJ {
		goto gg
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = fJ + 1
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = s
	qw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < qw {
		goto cP
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = qx
	if qx != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	Ho = *(*int32)(unsafe.Add(a, uint32(b)+184))
	qy = Ho
	goto gf
f2:
	iY = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = iY
	dF = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	qE = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < qE {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = qE + 1
gh:
	qF = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < qF {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = qF + 1
gi:
	iZ = 2
	i0 = b + 168
	qG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < qG {
		bW = dF
		fL = i0
		fM = iZ
		goto aM
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = qH
	if qH != 0 {
		bW = dF
		fL = i0
		fM = iZ
		goto aM
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	bW = dF
	fL = i0
	fM = iZ
	goto aM
f4:
	HH = m.Env.PyObject_SetAttr(m, c, qQ, i5)
	a = m.M
	qS = HH
	goto f5
f7:
	qX = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < qX {
		goto cQ
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = qY
	if qY != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	HK = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = HK
	HL = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[263])))
	qZ = 0
	HN = m.Env.PyObject_VectorcallMethod(m, HM, b+168, int32(-2147483646), qZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = HN
	Fn11604(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = qZ
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	q0 = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < q0 {
		goto cR
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = q1
	if q1 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
cR:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if i9 == i8 {
		yH = fO
		yI = i8
		goto b1
	}
	HO = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[287])))
	HP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q3 = *(*int32)(unsafe.Add(a, uint32(HP)+76))
	if q3 == 0 {
		goto gj
	}
	HQ = m.T0[q3].(func(*base.Module, int32, int32, int32) int32)(m, c, q2, i9)
	a = m.M
	q4 = HQ
gk:
	q5 = 0
	if q5 <= q4 {
		goto gl
	}
	bX = 0
	y4 = q5
	y5 = fO
	y6 = bX
	y7 = bX
	y8 = bX
	y9 = bX
	za = bX
	zb = bX
	zc = bX
	goto bW
gj:
	HR = m.Env.PyObject_SetAttr(m, c, q2, i9)
	a = m.M
	q4 = HR
	goto gk
gl:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+188))
	q6 = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < q6 {
		goto cS
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = q7
	if q7 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
cS:
	fP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fP
	HS = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[288])))
	jb = Fn11624(m, HT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jb
	jc = 1611
	if jb == fP {
		kY = jc
		kZ = fP
		goto aB
	}
	q8 = Fn11809(m, d, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = q8
	if q8 == 0 {
		k0 = jc
		k1 = 0
		k2 = fP
		goto aA
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b)+188))
	q9 = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < q9 {
		goto cT
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = ra
	if ra != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
cT:
	rb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rb
	HU = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[289])))
	rd = *(*int32)(unsafe.Add(a, uint32(b)+184))
	HV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	re = *(*int32)(unsafe.Add(a, uint32(HV)+76))
	if re == rb {
		goto gm
	}
	HW = m.T0[re].(func(*base.Module, int32, int32, int32) int32)(m, c, rc, rd)
	a = m.M
	rf = HW
gn:
	dG = 0
	if rf < dG {
		gS = jc
		gT = dG
		goto t
	}
	je = *(*int32)(unsafe.Add(a, uint32(b)+184))
	rg = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < rg {
		goto cU
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = rh
	if rh != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
cU:
	ri = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ri
	rj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	rk = *(*int32)(unsafe.Add(a, uint32(rj)+56))
	if rk == ri {
		goto gp
	}
	rl = *(*int32)(unsafe.Add(a, uint32(rk)+4))
	if rl != 0 {
		goto gq
	}
gp:
	HY = *(*int32)(unsafe.Add(a, uint32(rj)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = HY
	HZ = m.G1
	H0 = m.G12
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)))
	H2 = m.Env.PyErr_Format(m, H1, HZ+61493, b)
	a = m.M
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fQ
	kU = 1614
	kV = fQ
	kW = fQ
	kX = fQ
	goto aC
gm:
	HX = m.Env.PyObject_SetAttr(m, c, rc, rd)
	a = m.M
	rf = HX
	goto gn
gq:
	H3 = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[290])))
	e = m.T0[rl].(func(*base.Module, int32, int32) int32)(m, d, H4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = e
	if e == 0 {
		a4 = 0
		k4 = a4
		k5 = 1614
		k6 = a4
		k7 = a4
		k8 = dG
		k9 = a4
		la = a4
		lb = a4
		lc = a4
		ld = a4
		goto az
	}
	rm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H5 = m.G31
	if rm == H5 {
		goto gr
	}
	H6 = m.G32
	if rm != H6 {
		goto gs
	}
	rn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if rn != 11 {
		dI = rn
		goto cV
	}
	ro = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(ro)))
	rp = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < rp {
		jg = ro
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(jf))) = rp + 1
	H7 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jg = H7
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jf
	dH = *(*int32)(unsafe.Add(a, uint32(jg)+4))
	rq = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < rq {
		jh = jg
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = rq + 1
	H8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jh = H8
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dH
	fR = *(*int32)(unsafe.Add(a, uint32(jh)+8))
	rr = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < rr {
		ji = jh
		goto gv
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = rr + 1
	H9 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ji = H9
gv:
	fS = *(*int32)(unsafe.Add(a, uint32(ji)+12))
	rs = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < rs {
		jj = ji
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(fS))) = rs + 1
	Ia = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jj = Ia
gw:
	fT = *(*int32)(unsafe.Add(a, uint32(jj)+16))
	rt = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < rt {
		jk = jj
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = rt + 1
	Ib = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jk = Ib
gx:
	fU = *(*int32)(unsafe.Add(a, uint32(jk)+20))
	ru = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < ru {
		jl = jk
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = ru + 1
	Ic = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jl = Ic
gy:
	fV = *(*int32)(unsafe.Add(a, uint32(jl)+24))
	rv = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < rv {
		jm = jl
		goto gz
	}
	*(*int32)(unsafe.Add(a, uint32(fV))) = rv + 1
	Id = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jm = Id
gz:
	fW = *(*int32)(unsafe.Add(a, uint32(jm)+28))
	rw = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < rw {
		jn = jm
		goto gA
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = rw + 1
	Ie = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jn = Ie
gA:
	fX = *(*int32)(unsafe.Add(a, uint32(jn)+32))
	rx = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < rx {
		jo = jn
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = rx + 1
	If = *(*int32)(unsafe.Add(a, uint32(e)+12))
	jo = If
gB:
	fY = *(*int32)(unsafe.Add(a, uint32(jo)+36))
	ry = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < ry {
		rz = jo
		goto gC
	}
	*(*int32)(unsafe.Add(a, uint32(fY))) = ry + 1
	Ig = *(*int32)(unsafe.Add(a, uint32(e)+12))
	rz = Ig
gC:
	jp = *(*int32)(unsafe.Add(a, uint32(rz)+40))
	rA = *(*int32)(unsafe.Add(a, uint32(jp)))
	if rA <= 1073741823 {
		rQ = rA
		rR = dH
		rS = fT
		rT = fU
		rU = fS
		rV = fR
		rW = fX
		jt = jp
		rX = fY
		rY = fW
		rZ = fV
		goto cW
	}
	ju = dH
	jv = fT
	jw = fU
	jx = fS
	jy = fR
	jz = fX
	jA = jp
	jB = fY
	jC = fW
	jD = fV
cX:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+184))
	r0 = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < r0 {
		goto cY
	}
	r1 = r0 + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = r1
	if r1 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	dM = ju
	ai = jv
	aN = jw
	aO = jx
	aP = jy
	aj = jz
	ac = jA
	ak = jB
	al = jC
	R = jD
aN:
	IC = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[291])))
	sb = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ID = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sc = *(*int32)(unsafe.Add(a, uint32(ID)+76))
	if sc == 0 {
		goto gD
	}
	IE = m.T0[sc].(func(*base.Module, int32, int32, int32) int32)(m, c, sa, sb)
	a = m.M
	sd = IE
gE:
	se = 0
	if sd < se {
		kO = se
		goto aE
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	sf = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < sf {
		goto cZ
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = sg
	if sg != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
cZ:
	sh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = sh
	IG = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[292])))
	IH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sj = *(*int32)(unsafe.Add(a, uint32(IH)+76))
	if sj == sh {
		goto gF
	}
	II = m.T0[sj].(func(*base.Module, int32, int32, int32) int32)(m, c, si, dM)
	a = m.M
	sk = II
gG:
	sl = 0
	if sk < sl {
		kO = sl
		goto aE
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	sm = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < sm {
		goto c0
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = sn
	if sn != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
c0:
	so = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = so
	IK = m.G1
	sp = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[293])))
	IL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sq = *(*int32)(unsafe.Add(a, uint32(IL)+76))
	if sq == so {
		goto gH
	}
	IM = m.T0[sq].(func(*base.Module, int32, int32, int32) int32)(m, c, sp, aP)
	a = m.M
	sr = IM
gI:
	ss = 0
	if sr < ss {
		kO = ss
		goto aE
	}
	st = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < st {
		goto c1
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = su
	if su != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
c1:
	IO = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[294])))
	IP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sw = *(*int32)(unsafe.Add(a, uint32(IP)+76))
	if sw == 0 {
		goto gJ
	}
	IQ = m.T0[sw].(func(*base.Module, int32, int32, int32) int32)(m, c, sv, aO)
	a = m.M
	sx = IQ
gK:
	sy = 0
	if sy <= sx {
		goto gL
	}
	ya = 0
	yb = sy
	goto b9
gs:
	jF = 1612
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto gM
	}
	r2 = 0
	kU = jF
	kV = r2
	kW = r2
	kX = dG
	goto aC
cW:
	*(*int32)(unsafe.Add(a, uint32(jt))) = rQ + 1
	ju = rR
	jv = rS
	jw = rT
	jx = rU
	jy = rV
	jz = rW
	jA = jt
	jB = rX
	jC = rY
	jD = rZ
	goto cX
gN:
	jr = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jr
	rF = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < rF {
		goto gO
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = rF + 1
gO:
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dJ
	rG = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < rG {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = rG + 1
gP:
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+24))
	rH = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < rH {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(fZ))) = rH + 1
gQ:
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	rI = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < rI {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(f0))) = rI + 1
gR:
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	rJ = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < rJ {
		goto gS
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = rJ + 1
gS:
	f2 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	rK = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < rK {
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = rK + 1
gT:
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+40))
	rL = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < rL {
		goto gU
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = rL + 1
gU:
	f4 = *(*int32)(unsafe.Add(a, uint32(e)+44))
	rM = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < rM {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = rM + 1
gV:
	f5 = *(*int32)(unsafe.Add(a, uint32(e)+48))
	rN = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < rN {
		goto gW
	}
	*(*int32)(unsafe.Add(a, uint32(f5))) = rN + 1
gW:
	f6 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	rO = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < rO {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(f6))) = rO + 1
gX:
	js = *(*int32)(unsafe.Add(a, uint32(e)+56))
	rP = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741824 <= rP {
		ju = dJ
		jv = f1
		jw = f2
		jx = f0
		jy = fZ
		jz = f5
		jA = js
		jB = f6
		jC = f4
		jD = f3
		goto cX
	}
	rQ = rP
	rR = dJ
	rS = f1
	rT = f2
	rU = f0
	rV = fZ
	rW = f5
	jt = js
	rX = f6
	rY = f4
	rZ = f3
	goto cW
cV:
	if dI < 12 {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 11
	Ih = m.G1
	Ii = m.G22
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)))
	Ik = m.Env.PyErr_Format(m, Ij, Ih+104371, b+80)
	a = m.M
	gS = 1612
	gT = dG
	goto t
gr:
	rB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if rB == 11 {
		goto gN
	}
	dI = rB
	goto cV
gY:
	jq = 0
	rC = 1612
	if dI < jq {
		gS = rC
		gT = jq
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dI
	rD = m.G1
	if dI == 1 {
		goto gZ
	}
	rE = 21920
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = rD + rE
	Il = m.G22
	Im = *(*int32)(unsafe.Add(a, uint32(Il)))
	In = m.Env.PyErr_Format(m, Im, rD+45284, b+96)
	a = m.M
	gS = rC
	gT = jq
	goto t
gZ:
	rE = 104833
	goto g0
gM:
	jG = *(*int32)(unsafe.Add(a, uint32(b)+184))
	r3 = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < r3 {
		goto c2
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = r4
	if r4 != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
c2:
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = r5
	Io = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(k)+4))
	P = *(*int32)(unsafe.Add(a, uint32(Ip)+112))
	r6 = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if r6 == 0 {
		a5 = 0
		ev = a5
		ew = Io + 21920
		ex = a5
		ey = a5
		ez = a5
		eA = a5
		eB = r5
		eC = a5
		eD = a5
		eE = a5
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = r6
	Iq = m.G1
	jH = 0
	dK = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if dK == 0 {
		yc = Iq + 104833
		yd = 1
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dK
	Ir = m.G1
	z = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if z == 0 {
		yc = Ir + 21920
		yd = 2
		goto b8
	}
	Is = m.G1
	Q = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if Q == 0 {
		ye = Is + 21920
		yf = 3
		yg = z
		goto b7
	}
	It = m.G1
	ab = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ab == 0 {
		yh = It + 21920
		yi = 4
		yj = Q
		yk = z
		goto b6
	}
	Iu = m.G1
	ah = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ah == 0 {
		yl = Iu + 21920
		ym = 5
		yn = ab
		yo = Q
		yp = z
		goto b5
	}
	Iv = m.G1
	aM = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if aM == 0 {
		yq = Iv + 21920
		yr = 6
		ys = ab
		yt = ah
		yu = Q
		yv = z
		goto b4
	}
	Iw = m.G1
	a6 = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if a6 == 0 {
		yw = Iw + 21920
		yx = 7
		yy = ab
		yz = ah
		yA = Q
		yB = z
		yC = aM
		goto b3
	}
	Ix = m.G1
	bY = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if bY == 0 {
		ev = jH
		ew = Ix + 21920
		ex = 8
		ey = ab
		ez = ah
		eA = Q
		eB = z
		eC = 0
		eD = a6
		eE = aM
		goto k
	}
	Iy = m.G1
	cC = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cC == 0 {
		ev = jH
		ew = Iy + 21920
		ex = 9
		ey = ab
		ez = ah
		eA = Q
		eB = z
		eC = bY
		eD = a6
		eE = aM
		goto k
	}
	Iz = m.G1
	dL = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if dL == 0 {
		ev = cC
		ew = Iz + 21920
		ex = 10
		ey = ab
		ez = ah
		eA = Q
		eB = z
		eC = bY
		eD = a6
		eE = aM
		goto k
	}
	r7 = 0
	IA = m.T0[P].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	IB = Fn11787(m, IA, 11)
	a = m.M
	if !(r7 <= IB) {
		zo = cC
		zp = jF
		zq = z
		zr = Q
		zs = ab
		zt = ah
		zu = aM
		zv = a6
		zw = bY
		zx = dL
		zy = k
		zz = r7
		goto bU
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r8 {
		dM = dK
		ai = ab
		aN = ah
		aO = Q
		aP = z
		aj = bY
		ac = dL
		ak = cC
		al = a6
		R = aM
		goto aN
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = r9
	if r9 != 0 {
		dM = dK
		ai = ab
		aN = ah
		aO = Q
		aP = z
		aj = bY
		ac = dL
		ak = cC
		al = a6
		R = aM
		goto aN
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	dM = dK
	ai = ab
	aN = ah
	aO = Q
	aP = z
	aj = bY
	ac = dL
	ak = cC
	al = a6
	R = aM
	goto aN
gD:
	IF = m.Env.PyObject_SetAttr(m, c, sa, sb)
	a = m.M
	sd = IF
	goto gE
gF:
	IJ = m.Env.PyObject_SetAttr(m, c, si, dM)
	a = m.M
	sk = IJ
	goto gG
gH:
	IN = m.Env.PyObject_SetAttr(m, c, sp, aP)
	a = m.M
	sr = IN
	goto gI
gJ:
	IR = m.Env.PyObject_SetAttr(m, c, sv, aO)
	a = m.M
	sx = IR
	goto gK
gL:
	sz = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sz {
		goto c3
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = sA
	if sA != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
c3:
	IS = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[295])))
	IT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sC = *(*int32)(unsafe.Add(a, uint32(IT)+76))
	if sC == 0 {
		goto g1
	}
	IU = m.T0[sC].(func(*base.Module, int32, int32, int32) int32)(m, c, sB, ai)
	a = m.M
	sD = IU
g2:
	sE = 0
	sF = 1613
	if sE <= sD {
		goto g3
	}
	sG = 0
	kP = sF
	kQ = sG
	kR = sG
	kS = ai
	kT = sE
	goto aD
g1:
	IV = m.Env.PyObject_SetAttr(m, c, sB, ai)
	a = m.M
	sD = IV
	goto g2
g3:
	sH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < sH {
		goto c4
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = sI
	if sI != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
c4:
	IW = m.G1
	sJ = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[296])))
	IX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sK = *(*int32)(unsafe.Add(a, uint32(IX)+76))
	if sK == 0 {
		goto g4
	}
	IY = m.T0[sK].(func(*base.Module, int32, int32, int32) int32)(m, c, sJ, aN)
	a = m.M
	sL = IY
g5:
	sM = 0
	if sM <= sL {
		goto g6
	}
	jK = 0
	kP = sF
	kQ = jK
	kR = jK
	kS = jK
	kT = sM
	goto aD
g4:
	IZ = m.Env.PyObject_SetAttr(m, c, sJ, aN)
	a = m.M
	sL = IZ
	goto g5
g6:
	sN = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < sN {
		goto c5
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = sO
	if sO != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
c5:
	Fn11604(m, y)
	a = m.M
	Fn11604(m, x)
	a = m.M
	I0 = m.G1
	sP = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[297])))
	I1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sQ = *(*int32)(unsafe.Add(a, uint32(I1)+76))
	if sQ == 0 {
		goto g7
	}
	I2 = m.T0[sQ].(func(*base.Module, int32, int32, int32) int32)(m, c, sP, aj)
	a = m.M
	sR = I2
g8:
	sS = 0
	if sS <= sR {
		goto g9
	}
	dN = 0
	x2 = dN
	x3 = dN
	x4 = dN
	x5 = dN
	x6 = dN
	x7 = sS
	x8 = aj
	goto ca
g7:
	I3 = m.Env.PyObject_SetAttr(m, c, sP, aj)
	a = m.M
	sR = I3
	goto g8
g9:
	sT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < sT {
		goto c6
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = sU
	if sU != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
c6:
	I4 = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[298])))
	I5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sW = *(*int32)(unsafe.Add(a, uint32(I5)+76))
	if sW == 0 {
		goto ha
	}
	I6 = m.T0[sW].(func(*base.Module, int32, int32, int32) int32)(m, c, sV, ak)
	a = m.M
	sX = I6
hb:
	sY = 0
	if sY <= sX {
		goto hc
	}
	cD = 0
	x2 = cD
	x3 = cD
	x4 = cD
	x5 = cD
	x6 = cD
	x7 = sY
	x8 = cD
	goto ca
ha:
	I7 = m.Env.PyObject_SetAttr(m, c, sV, ak)
	a = m.M
	sX = I7
	goto hb
hc:
	sZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < sZ {
		goto c7
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = s0
	if s0 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
c7:
	I8 = m.G1
	s1 = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[299])))
	I9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s2 = *(*int32)(unsafe.Add(a, uint32(I9)+76))
	if s2 == 0 {
		goto hd
	}
	Ja = m.T0[s2].(func(*base.Module, int32, int32, int32) int32)(m, c, s1, ac)
	a = m.M
	s3 = Ja
he:
	s4 = 0
	if s4 <= s3 {
		goto hf
	}
	bZ = 0
	cY = bZ
	cZ = 1614
	c0 = bZ
	c1 = bZ
	c2 = bZ
	c3 = bZ
	c4 = bZ
	c5 = s4
	c6 = bZ
	c7 = ac
	goto h
hd:
	Jb = m.Env.PyObject_SetAttr(m, c, s1, ac)
	a = m.M
	s3 = Jb
	goto he
hf:
	s5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < s5 {
		goto c8
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = s6
	if s6 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
c8:
	Jc = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[293])))
	Jd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s8 = *(*int32)(unsafe.Add(a, uint32(Jd)+72))
	if s8 == 0 {
		goto hg
	}
	Je = m.T0[s8].(func(*base.Module, int32, int32) int32)(m, c, s7)
	a = m.M
	jL = Je
hh:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jL
	jM = 1615
	jN = 0
	if jL == jN {
		gG = jM
		gH = jN
		goto v
	}
	Jg = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[300])))
	cE = Fn11624(m, Jh)
	a = m.M
	if cE != 0 {
		goto hi
	}
	f7 = 0
	cc = jM
	cd = f7
	ce = f7
	cf = f7
	cg = f7
	ch = jN
	goto f
hg:
	Jf = m.Env.PyObject_GetAttr(m, c, s7)
	a = m.M
	jL = Jf
	goto hh
hi:
	s9 = 0
	Ji = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ta = Fn11837(m, Ji, cE)
	a = m.M
	if ta < s9 {
		xQ = jM
		xR = s9
		xS = cE
		goto cc
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b)+184))
	tb = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < tb {
		goto c9
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = tc
	if tc != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	td = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < td {
		goto da
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = te
	if te != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
da:
	if ta == 0 {
		goto hj
	}
	tf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = tf
	Jj = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[293])))
	Jk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	th = *(*int32)(unsafe.Add(a, uint32(Jk)+72))
	if th == tf {
		goto hk
	}
	Jl = m.T0[th].(func(*base.Module, int32, int32) int32)(m, c, tg)
	a = m.M
	b0 = Jl
hl:
	ti = 1617
	f8 = 0
	if b0 == f8 {
		gG = ti
		gH = f8
		goto v
	}
	Jn = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[301])))
	a7 = Fn11958(m, b0, Jo)
	a = m.M
	if a7 != 0 {
		goto hm
	}
	f9 = 0
	xI = b0
	xJ = ti
	xK = f9
	xL = f9
	xM = f9
	xN = f9
	xO = f8
	goto cd
hj:
	tt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	tu = *(*int32)(unsafe.Add(a, uint32(tt)+56))
	if tu == 0 {
		goto hn
	}
	tv = *(*int32)(unsafe.Add(a, uint32(tu)+4))
	if tv != 0 {
		goto ho
	}
hn:
	Jz = *(*int32)(unsafe.Add(a, uint32(tt)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Jz
	JA = m.G1
	JB = m.G12
	JC = *(*int32)(unsafe.Add(a, uint32(JB)))
	JD = m.Env.PyErr_Format(m, JC, JA+61493, b+16)
	a = m.M
	jQ = 0
	kK = 1618
	kL = jQ
	kM = jQ
	kN = jQ
	goto aF
hk:
	Jm = m.Env.PyObject_GetAttr(m, c, tg)
	a = m.M
	b0 = Jm
	goto hl
hm:
	tj = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < tj {
		goto db
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = tk
	if tk != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
db:
	Jp = m.G1
	jP = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[302])))
	Jq = m.G5
	if jP == Jq {
		goto hp
	}
	tl = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Jr = *(*int32)(unsafe.Add(a, uint32(tl)+84))
	Js = m.G27
	if tl == Js {
		goto dc
	}
	if Jr&268435456 == 0 {
		goto dc
	}
hp:
	Jt = m.Env.PyNumber_Remainder(m, jP, a7)
	a = m.M
	cF = Jt
hq:
	dO = 1616
	if cF == 0 {
		kF = dO
		kG = f8
		kH = a7
		goto aH
	}
	tm = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < tm {
		goto dd
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = tn
	if tn != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dd:
	Jv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Jv
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	Jw = m.G60
	Jx = *(*int32)(unsafe.Add(a, uint32(Jw)))
	dP = Fn11635(m, Jx, b+172, -2147483647)
	a = m.M
	Jy = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn11604(m, Jy)
	a = m.M
	to = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = to
	tp = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < tp {
		goto de
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = tq
	if tq != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
de:
	if dP == 0 {
		xG = dO
		xH = to
		goto ce
	}
	cG = 0
	Fn11676(m, dP, cG, cG, cG)
	a = m.M
	tr = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < tr {
		ca = dO
		cb = cG
		goto g
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = ts
	if ts != 0 {
		ca = dO
		cb = cG
		goto g
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	ca = dO
	cb = cG
	goto g
dc:
	Ju = m.Env.PyUnicode_Format(m, jP, a7)
	a = m.M
	cF = Ju
	goto hq
ho:
	b1 = 1618
	ga = 0
	JE = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[303])))
	r = m.T0[tv].(func(*base.Module, int32, int32) int32)(m, d, JF)
	a = m.M
	if r == ga {
		ca = b1
		cb = ga
		goto g
	}
	tw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	JG = m.G31
	if tw == JG {
		goto hr
	}
	JH = m.G32
	if tw != JH {
		goto hs
	}
	tx = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if tx != 3 {
		dQ = tx
		goto df
	}
	ty = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(ty)))
	tz = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < tz {
		jR = ty
		goto ht
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = tz + 1
	JI = *(*int32)(unsafe.Add(a, uint32(r)+12))
	jR = JI
ht:
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	tA = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < tA {
		tB = jR
		goto hu
	}
	*(*int32)(unsafe.Add(a, uint32(jS))) = tA + 1
	JJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	tB = JJ
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jS
	jT = *(*int32)(unsafe.Add(a, uint32(tB)+8))
	tC = *(*int32)(unsafe.Add(a, uint32(jT)))
	if tC <= 1073741823 {
		tJ = gb
		tK = tC
		jX = jT
		goto dg
	}
	dR = gb
	dS = jT
dh:
	tL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < tL {
		am = dR
		S = dS
		goto x
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = tM
	if tM == 0 {
		tT = dR
		tU = dS
		tV = r
		goto di
	}
	am = dR
	S = dS
x:
	JX = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[304])))
	JY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tX = *(*int32)(unsafe.Add(a, uint32(JY)+76))
	if tX == 0 {
		goto hv
	}
	JZ = m.T0[tX].(func(*base.Module, int32, int32, int32) int32)(m, c, tW, am)
	a = m.M
	tY = JZ
hw:
	tZ = 0
	if tZ <= tY {
		goto hx
	}
	dU = 0
	gJ = am
	gK = b1
	gL = dU
	gM = dU
	gN = dU
	gO = dU
	gP = dU
	gQ = tZ
	gR = S
	goto u
di:
	m.Env.X_Py_Dealloc(m, tV)
	a = m.M
	am = tT
	S = tU
	goto x
hs:
	A = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if A == 0 {
		gF = ga
		goto w
	}
	tN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < tN {
		goto dj
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = tO
	if tO != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
dj:
	JR = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(JS)+112))
	cH = m.T0[gd].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if cH != 0 {
		goto hy
	}
	kI = JR + 21920
	kJ = 0
	goto aG
dg:
	*(*int32)(unsafe.Add(a, uint32(jX))) = tK + 1
	dR = tJ
	dS = jX
	goto dh
hz:
	gc = *(*int32)(unsafe.Add(a, uint32(r)+16))
	tG = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < tG {
		goto hA
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = tG + 1
hA:
	jV = *(*int32)(unsafe.Add(a, uint32(r)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = jV
	tH = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < tH {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(jV))) = tH + 1
hB:
	jW = *(*int32)(unsafe.Add(a, uint32(r)+24))
	tI = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741824 <= tI {
		dR = gc
		dS = jW
		goto dh
	}
	tJ = gc
	tK = tI
	jX = jW
	goto dg
df:
	if dQ < 4 {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	JK = m.G1
	JL = m.G22
	JM = *(*int32)(unsafe.Add(a, uint32(JL)))
	JN = m.Env.PyErr_Format(m, JM, JK+104371, b+32)
	a = m.M
	gF = ga
	goto w
hr:
	tD = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if tD == 3 {
		goto hz
	}
	dQ = tD
	goto df
hC:
	jU = 0
	if dQ < jU {
		gF = jU
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dQ
	tE = m.G1
	if dQ == 1 {
		goto hD
	}
	tF = 21920
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = tE + tF
	JO = m.G22
	JP = *(*int32)(unsafe.Add(a, uint32(JO)))
	JQ = m.Env.PyErr_Format(m, JP, tE+45284, b+48)
	a = m.M
	gF = jU
	goto w
hD:
	tF = 104833
	goto hE
hy:
	tP = m.T0[gd].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = tP
	JT = m.G1
	if tP == 0 {
		kI = JT + 104833
		kJ = 1
		goto aG
	}
	JU = m.G1
	dT = m.T0[gd].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if dT == 0 {
		kI = JU + 21920
		kJ = 2
		goto aG
	}
	tQ = 0
	JV = m.T0[gd].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	JW = Fn11787(m, JV, 3)
	a = m.M
	if !(tQ <= JW) {
		ge = 0
		gJ = cH
		gK = b1
		gL = ge
		gM = ge
		gN = ge
		gO = ge
		gP = tQ
		gQ = A
		gR = dT
		goto u
	}
	tR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < tR {
		am = cH
		S = dT
		goto x
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = tS
	if tS != 0 {
		am = cH
		S = dT
		goto x
	}
	tT = cH
	tU = dT
	tV = A
	goto di
hv:
	J0 = m.Env.PyObject_SetAttr(m, c, tW, am)
	a = m.M
	tY = J0
	goto hw
hx:
	t0 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < t0 {
		goto dk
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = t1
	if t1 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
dk:
	J1 = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(J1)+uint32(_consts[305])))
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	J2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t4 = *(*int32)(unsafe.Add(a, uint32(J2)+76))
	if t4 == 0 {
		goto hF
	}
	J3 = m.T0[t4].(func(*base.Module, int32, int32, int32) int32)(m, c, t2, t3)
	a = m.M
	t5 = J3
hG:
	t6 = 0
	if t5 < t6 {
		gk = b1
		gl = t6
		gm = S
		goto y
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b)+184))
	t7 = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < t7 {
		goto dl
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = t8
	if t8 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
dl:
	t9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = t9
	J5 = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[306])))
	J6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ub = *(*int32)(unsafe.Add(a, uint32(J6)+76))
	if ub == t9 {
		goto hH
	}
	J7 = m.T0[ub].(func(*base.Module, int32, int32, int32) int32)(m, c, ua, S)
	a = m.M
	uc = J7
hI:
	ud = 0
	if uc < ud {
		gk = b1
		gl = ud
		gm = S
		goto y
	}
	ue = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ue {
		goto dm
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = uf
	if uf != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
dm:
	J9 = m.G1
	ug = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[307])))
	Ka = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uh = *(*int32)(unsafe.Add(a, uint32(Ka)+76))
	if uh == 0 {
		goto hJ
	}
	Kb = m.T0[uh].(func(*base.Module, int32, int32, int32) int32)(m, c, ug, R)
	a = m.M
	ui = Kb
hK:
	uj = 0
	if uj <= ui {
		goto hL
	}
	ca = 1620
	cb = uj
	goto g
hF:
	J4 = m.Env.PyObject_SetAttr(m, c, t2, t3)
	a = m.M
	t5 = J4
	goto hG
hM:
	cV = Fn11809(m, d, cU)
	a = m.M
	if cV != 0 {
		goto hN
	}
	ki = 0
	ed = ke
	ee = ki
	ef = ki
	eg = ki
	eh = cU
	ei = bb
	ej = vq
	goto m
aO:
	gq = 0
	ed = kf
	ee = gq
	ef = gq
	eg = gq
	eh = gq
	ei = kg
	ej = kh
	goto m
hO:
	cT = Fn11809(m, d, cS)
	a = m.M
	if cT != 0 {
		goto hP
	}
	gn = 0
	bf = kd
	bg = gn
	bh = gn
	bi = gn
	bj = gn
	bk = cS
	bl = ba
	bm = vi
	goto d
y:
	d2 = 0
	bf = gk
	bg = d2
	bh = d2
	bi = d2
	bj = d2
	bk = d2
	bl = gl
	bm = gm
	goto d
hH:
	J8 = m.Env.PyObject_SetAttr(m, c, ua, S)
	a = m.M
	uc = J8
	goto hI
hJ:
	Kc = m.Env.PyObject_SetAttr(m, c, ug, R)
	a = m.M
	ui = Kc
	goto hK
hL:
	b2 = 1621
	jZ = 0
	Kd = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[308])))
	cI = Fn11864(m, al, Ke, 9, jZ)
	a = m.M
	if cI == jZ {
		xG = b2
		xH = jZ
		goto ce
	}
	j0 = 0
	Kf = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[309])))
	an = Fn11839(m, cI, Kg, 1980, j0)
	a = m.M
	if an == j0 {
		xQ = b2
		xR = j0
		xS = cI
		goto cc
	}
	uk = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < uk {
		goto dn
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = ul
	if ul != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
dn:
	dV = 0
	Kh = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[310])))
	cJ = Fn11864(m, al, Ki, 5, dV)
	a = m.M
	if cJ == dV {
		kF = b2
		kG = dV
		kH = an
		goto aH
	}
	Kj = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[311])))
	um = Fn11865(m, cJ, Kk, 15)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = um
	if um == 0 {
		cK = 0
		cY = cK
		cZ = b2
		c0 = cK
		c1 = cK
		c2 = cK
		c3 = cK
		c4 = dV
		c5 = cK
		c6 = an
		c7 = cJ
		goto h
	}
	un = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < un {
		goto do
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = uo
	if uo != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
do:
	Kl = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[312])))
	b3 = Fn11865(m, al, Km, 31)
	a = m.M
	if b3 == 0 {
		kF = b2
		kG = dV
		kH = an
		goto aH
	}
	up = 0
	Kn = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[313])))
	cL = Fn11864(m, R, Ko, 11, up)
	a = m.M
	if cL == 0 {
		cM = 0
		cY = cM
		cZ = 1622
		c0 = cM
		c1 = cM
		c2 = cM
		c3 = cM
		c4 = cM
		c5 = up
		c6 = an
		c7 = b3
		goto h
	}
	dW = 0
	Kp = m.G1
	Kq = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[310])))
	cN = Fn11864(m, R, Kq, 5, dW)
	a = m.M
	if cN != 0 {
		goto hQ
	}
	dX = 0
	us = dX
	ut = dX
	uu = dX
	uv = dX
	uw = dX
hR:
	ek = cL
	el = 1622
	em = us
	en = ut
	eo = uu
	ep = uv
	eq = uw
	er = 0
	es = an
	et = b3
	eu = dW
	goto l
hS:
	Kv = m.G1
	Kw = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[274])))
	j1 = Fn11893(m, cO, Kw, 2)
	a = m.M
	if j1 != 0 {
		goto hT
	}
	gg = 0
	ek = cL
	el = 1622
	em = gg
	en = gg
	eo = gg
	ep = gg
	eq = dY
	er = cO
	es = an
	et = b3
	eu = dW
	goto l
hQ:
	Kr = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[314])))
	dY = Fn11865(m, cN, Ks, 63)
	a = m.M
	if dY == 0 {
		dZ = 0
		ek = cL
		el = 1622
		em = dZ
		en = dZ
		eo = dZ
		ep = dZ
		eq = dZ
		er = cN
		es = an
		et = b3
		eu = dW
		goto l
	}
	uq = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < uq {
		goto dp
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ur
	if ur != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
dp:
	Kt = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[312])))
	cO = Fn11865(m, R, Ku, 31)
	a = m.M
	if cO != 0 {
		goto hS
	}
	gf = 0
	us = gf
	ut = gf
	uu = gf
	uv = gf
	uw = dY
	goto hR
hT:
	ux = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ux {
		goto dq
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = uy
	if uy != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dq:
	B = m.Env.PyTuple_New(m, int32(6))
	a = m.M
	if B == 0 {
		gh = 0
		ek = cL
		el = b2
		em = gh
		en = gh
		eo = gh
		ep = j1
		eq = dY
		er = gh
		es = an
		et = b3
		eu = dW
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(B)+36)) = j1
	*(*int32)(unsafe.Add(a, uint32(B)+32)) = dY
	*(*int32)(unsafe.Add(a, uint32(B)+28)) = cL
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = b3
	Kx = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = Kx
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = an
	uz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = uz
	Ky = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[315])))
	Kz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uB = *(*int32)(unsafe.Add(a, uint32(Kz)+76))
	if uB == uz {
		goto hU
	}
	KA = m.T0[uB].(func(*base.Module, int32, int32, int32) int32)(m, c, uA, B)
	a = m.M
	uC = KA
hV:
	uD = 0
	if uC < uD {
		kf = b2
		kg = uD
		kh = B
		goto aO
	}
	uE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < uE {
		goto dr
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = uF
	if uF != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
dr:
	uG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < uG {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = uG + 1
hW:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bU
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	j2 = 0
	KC = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[316])))
	gi = m.Env.PyObject_VectorcallMethod(m, KD, b+168, int32(-2147483646), j2)
	a = m.M
	Fn11604(m, c)
	a = m.M
	if gi != 0 {
		goto hX
	}
	ca = 1623
	cb = j2
	goto g
hU:
	KB = m.Env.PyObject_SetAttr(m, c, uA, B)
	a = m.M
	uC = KB
	goto hV
hX:
	uH = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < uH {
		goto ds
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = uI
	if uI != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
ds:
	KE = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[289])))
	KF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uK = *(*int32)(unsafe.Add(a, uint32(KF)+72))
	if uK == 0 {
		goto hY
	}
	KG = m.T0[uK].(func(*base.Module, int32, int32) int32)(m, c, uJ)
	a = m.M
	b4 = KG
hZ:
	j3 = 1624
	if b4 != 0 {
		goto h0
	}
	uL = 0
	kK = j3
	kL = uL
	kM = uL
	kN = j2
	goto aF
hY:
	KH = m.Env.PyObject_GetAttr(m, c, uJ)
	a = m.M
	b4 = KH
	goto hZ
h0:
	j4 = 0
	b5 = Fn11827(m, b4, u, j4)
	a = m.M
	if b5 == j4 {
		kf = j3
		kg = j4
		kh = b4
		goto aO
	}
	uM = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < uM {
		goto dt
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = uN
	if uN != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
dt:
	KI = m.G1
	uO = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[289])))
	KJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uP = *(*int32)(unsafe.Add(a, uint32(KJ)+76))
	if uP == 0 {
		goto h1
	}
	KK = m.T0[uP].(func(*base.Module, int32, int32, int32) int32)(m, c, uO, b5)
	a = m.M
	uQ = KK
h2:
	uR = 0
	if uR <= uQ {
		goto h3
	}
	j5 = 0
	cc = j3
	cd = j5
	ce = j5
	cf = j5
	cg = b5
	ch = uR
	goto f
h1:
	KL = m.Env.PyObject_SetAttr(m, c, uO, b5)
	a = m.M
	uQ = KL
	goto h2
h3:
	uS = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < uS {
		goto du
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = uT
	if uT != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
du:
	KM = m.G1
	uU = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[317])))
	KN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	uV = *(*int32)(unsafe.Add(a, uint32(KN)+72))
	if uV == 0 {
		goto h4
	}
	KO = m.T0[uV].(func(*base.Module, int32, int32) int32)(m, l0, uU)
	a = m.M
	b6 = KO
h5:
	uW = 1625
	d0 = 0
	if b6 == d0 {
		gG = uW
		gH = d0
		goto v
	}
	KQ = Fn11852(m, b6, c)
	a = m.M
	if KQ != -1 {
		goto h6
	}
	j6 = 0
	cc = uW
	cd = j6
	ce = j6
	cf = j6
	cg = b6
	ch = d0
	goto f
h4:
	KP = m.Env.PyObject_GetAttr(m, l0, uU)
	a = m.M
	b6 = KP
	goto h5
h6:
	uX = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < uX {
		goto dv
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = uY
	if uY != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
dv:
	KR = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[318])))
	KS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u0 = *(*int32)(unsafe.Add(a, uint32(KS)+72))
	if u0 == 0 {
		goto h7
	}
	KT = m.T0[u0].(func(*base.Module, int32, int32) int32)(m, l0, uZ)
	a = m.M
	a8 = KT
h8:
	j7 = 1626
	if a8 == 0 {
		gG = j7
		gH = d0
		goto v
	}
	KV = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[319])))
	KW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	u2 = *(*int32)(unsafe.Add(a, uint32(KW)+72))
	if u2 == 0 {
		goto h9
	}
	KX = m.T0[u2].(func(*base.Module, int32, int32) int32)(m, c, u1)
	a = m.M
	b7 = KX
ia:
	if b7 != 0 {
		goto ib
	}
	j8 = 0
	cc = j7
	cd = j8
	ce = j8
	cf = j8
	cg = a8
	ch = d0
	goto f
h7:
	KU = m.Env.PyObject_GetAttr(m, l0, uZ)
	a = m.M
	a8 = KU
	goto h8
h9:
	KY = m.Env.PyObject_GetAttr(m, c, u1)
	a = m.M
	b7 = KY
	goto ia
ib:
	u3 = 0
	KZ = m.Env.PyObject_SetItem(m, a8, b7, c)
	a = m.M
	if !(u3 <= KZ) {
		j9 = 0
		ed = j7
		ee = j9
		ef = j9
		eg = j9
		eh = a8
		ei = u3
		ej = b7
		goto m
	}
	u4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < u4 {
		goto dw
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = u5
	if u5 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
dw:
	u6 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < u6 {
		goto dx
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = u7
	if u7 != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
dx:
	d1 = 1629
	K0 = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[266])))
	cP = Fn11624(m, K1)
	a = m.M
	if cP == 0 {
		ca = d1
		cb = 0
		goto g
	}
	ka = 0
	a9 = Fn11827(m, aX, cP, ka)
	a = m.M
	if a9 == ka {
		gk = d1
		gl = cP
		gm = ka
		goto y
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < u8 {
		goto dy
	}
	u9 = u8 + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = u9
	if u9 != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
dy:
	va = 0
	K2 = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[275])))
	cQ = Fn11624(m, K3)
	a = m.M
	if cQ == 0 {
		kb = 0
		cc = d1
		cd = kb
		ce = kb
		cf = kb
		cg = a9
		ch = va
		goto f
	}
	cR = Fn11809(m, d, cQ)
	a = m.M
	if cR == 0 {
		kc = 0
		ed = d1
		ee = kc
		ef = kc
		eg = kc
		eh = a9
		ei = va
		ej = cQ
		goto m
	}
	vb = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < vb {
		goto dz
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = vc
	if vc != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dz:
	vd = 0
	ba = Fn11827(m, a9, cR, vd)
	a = m.M
	if ba == 0 {
		gj = 0
		bf = d1
		bg = gj
		bh = gj
		bi = gj
		bj = a9
		bk = cR
		bl = gj
		bm = vd
		goto d
	}
	ve = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ve {
		goto dA
	}
	vf = ve + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = vf
	if vf != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
dA:
	vg = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < vg {
		goto dB
	}
	vh = vg + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = vh
	if vh != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dB:
	kd = 1630
	vi = 0
	K4 = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(K4)+uint32(_consts[282])))
	cS = Fn11624(m, K5)
	a = m.M
	if cS != 0 {
		goto hO
	}
	gk = kd
	gl = ba
	gm = vi
	goto y
hP:
	vj = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < vj {
		goto dC
	}
	vk = vj + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = vk
	if vk != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
dC:
	vl = 0
	bb = Fn11827(m, ba, cT, vl)
	a = m.M
	if bb == 0 {
		gp = 0
		bf = kd
		bg = gp
		bh = gp
		bi = gp
		bj = cT
		bk = gp
		bl = ba
		bm = vl
		goto d
	}
	vm = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < vm {
		goto dD
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = vn
	if vn != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
dD:
	vo = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < vo {
		goto dE
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = vp
	if vp != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dE:
	ke = 1631
	vq = 0
	K6 = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[284])))
	cU = Fn11624(m, K7)
	a = m.M
	if cU != 0 {
		goto hM
	}
	kf = ke
	kg = bb
	kh = vq
	goto aO
hN:
	vr = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < vr {
		goto dF
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = vs
	if vs != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dF:
	vt = 0
	d3 = Fn11827(m, bb, cV, vt)
	a = m.M
	if d3 == 0 {
		gr = 0
		bf = ke
		bg = gr
		bh = gr
		bi = gr
		bj = gr
		bk = bb
		bl = cV
		bm = vt
		goto d
	}
	vu = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < vu {
		goto dG
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = vv
	if vv != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
dG:
	vw = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < vw {
		goto dH
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = vx
	if vx != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
dH:
	vy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < vy {
		goto dI
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = vz
	if vz != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
dI:
	K8 = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[252])))
	K9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vB = *(*int32)(unsafe.Add(a, uint32(K9)+72))
	if vB == 0 {
		goto ic
	}
	La = m.T0[vB].(func(*base.Module, int32, int32) int32)(m, l0, vA)
	a = m.M
	b8 = La
id:
	vC = 1633
	if b8 != 0 {
		goto ie
	}
	wZ = vC
	w0 = 0
	goto ci
ic:
	Lb = m.Env.PyObject_GetAttr(m, l0, vA)
	a = m.M
	b8 = Lb
	goto id
ie:
	vD = 0
	Lc = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[274])))
	vE = Fn11826(m, b8, Ld)
	a = m.M
	if !(vD <= vE) {
		kj = 0
		w1 = vC
		w2 = kj
		w3 = kj
		w4 = kj
		w5 = b8
		w6 = vD
		goto ch
	}
	vF = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < vF {
		goto dJ
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = vG
	if vG != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
dJ:
	if vE == 0 {
		goto z
	}
	kk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d3
	vH = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Le
	Lf = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[254])))
	gs = Fn11635(m, Lf, oK, -2147483646)
	a = m.M
	Fn11604(m, kk)
	a = m.M
	if gs != 0 {
		goto ig
	}
	wZ = 1634
	w0 = kk
	goto ci
z:
	vK = 0
	vL = Fn11931(m, d3, V)
	a = m.M
	if vK <= vL {
		oL = vL
		O = c
		x = al
		bO = a2
		y = R
		aX = d3
		aY = d
		aL = bU
		W = bV
		goto fo
	}
	goto fv
ig:
	vI = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < vI {
		goto z
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = vJ
	if vJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	goto z
fs:
	Lj = m.Env.PyObject_GetAttr(m, l0, vM)
	a = m.M
	gt = Lj
	goto ft
fu:
	Lk = m.G1
	vP = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[317])))
	Ll = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	vQ = *(*int32)(unsafe.Add(a, uint32(Ll)+72))
	if vQ == 0 {
		goto ih
	}
	Lm = m.T0[vQ].(func(*base.Module, int32, int32) int32)(m, l0, vP)
	a = m.M
	bd = Lm
ii:
	kl = 1637
	if bd != 0 {
		goto ij
	}
	d4 = 0
	kx = d4
	ky = d4
	kz = vO
	kA = d4
	kB = d4
	kC = d4
dK:
	kD = 0
	wO = kD
	wP = kl
	wQ = kx
	wR = ky
	wS = kz
	wT = kA
	wU = kB
	wV = kC
	wW = kD
	wX = kD
ik:
	wY = 0
	bo = wO
	bp = wP
	bq = wQ
	br = wR
	bs = wS
	bt = wT
	bu = wU
	bv = wV
	bw = wW
	bx = wX
	by = wY
	bz = wY
	bA = gt
	bB = x
	bC = y
	bD = O
	bE = W
	bF = aL
	bG = bO
	bH = aY
	goto c
ih:
	Ln = m.Env.PyObject_GetAttr(m, l0, vP)
	a = m.M
	bd = Ln
	goto ii
ij:
	km = 0
	d5 = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[321])))
	Lp = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[322])))
	Lq = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[248])))
	Lr = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[323])))
	kn = Fn11636(m, d5+861412, km, Lo, km, Lp, Lq, Lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kn
	if kn != 0 {
		goto il
	}
	vR = 0
	v2 = 1638
	v3 = vR
	v4 = vR
	v5 = km
	v6 = bd
im:
	d7 = 0
	wO = d7
	wP = v2
	wQ = v3
	wR = v4
	wS = v5
	wT = d7
	wU = d7
	wV = d7
	wW = d7
	wX = v6
	goto ik
in:
	gu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gu
	Lv = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d6
	T = Fn11635(m, Lw, b+172, -2147483647)
	a = m.M
	Fn11604(m, gu)
	a = m.M
	v7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < v7 {
		goto dL
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = v8
	if v8 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
dL:
	if T != 0 {
		goto io
	}
	gv = 0
	wK = gv
	wL = gv
	wM = gv
	wN = gv
ip:
	kx = wK
	ky = wL
	kz = wM
	kA = wN
	kB = 0
	kC = gu
	goto dK
il:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kn
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bd
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ko
	Ls = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[325])))
	if b9 == ko {
		v0 = bd
		goto iq
	}
	vS = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < vS {
		goto ir
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = vS + 1
ir:
	Lt = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[326])))
	d6 = m.Env.PyObject_Vectorcall(m, Lu, b+172, int32(-2147483647), b9)
	a = m.M
	Fn11604(m, 0)
	a = m.M
	vT = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < vT {
		goto dM
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = vU
	if vU != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
dM:
	kp = *(*int32)(unsafe.Add(a, uint32(b)+184))
	vV = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < vV {
		goto dN
	}
	vW = vV + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = vW
	if vW != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
dN:
	vX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = vX
	vY = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < vY {
		goto dO
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = vZ
	if vZ != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
dO:
	if d6 != 0 {
		goto in
	}
	v0 = vX
iq:
	v1 = 0
	v2 = kl
	v3 = ko
	v4 = v1
	v5 = v1
	v6 = v0
	goto im
io:
	v9 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	Lx = m.G32
	if v9 == Lx {
		goto is
	}
	Ly = m.G31
	if v9 != Ly {
		goto it
	}
is:
	wa = *(*int32)(unsafe.Add(a, uint32(T)))
	if wa <= 1073741823 {
		goto iu
	}
	gA = 0
	C = T
	d8 = 0
aP:
	aQ = gA
	cW = 0
	ao = gt
aQ:
	if d8 != 0 {
		goto iv
	}
	LB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	LC = m.G32
	if LB != LC {
		goto iw
	}
	LD = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if LD <= aQ {
		goto A
	}
	LE = *(*int32)(unsafe.Add(a, uint32(C)+12))
	kt = *(*int32)(unsafe.Add(a, uint32(LE+aQ<<2)))
	wf = *(*int32)(unsafe.Add(a, uint32(kt)))
	if wf < 1073741824 {
		kv = kt
		wh = wf
		goto dP
	}
	kw = kt
dQ:
	gB = aQ + 1
	ad = kw
ix:
	Fn11604(m, cW)
	a = m.M
	LJ = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[327])))
	LK = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	wr = *(*int32)(unsafe.Add(a, uint32(LK)+76))
	if wr == 0 {
		goto iy
	}
	LL = m.T0[wr].(func(*base.Module, int32, int32, int32) int32)(m, ad, wq, ao)
	a = m.M
	ws = LL
iz:
	wt = 0
	if wt <= ws {
		goto iA
	}
	wy = 1639
iB:
	be = 0
	wz = be
	wA = wy
	wB = be
	wC = be
	wD = wt
	wE = be
	wF = be
	wG = be
	wH = be
	wI = be
	wJ = ad
iC:
	bo = wz
	bp = wA
	bq = wB
	br = wC
	bs = wD
	bt = wE
	bu = C
	bv = wF
	bw = wG
	bx = wH
	by = wI
	bz = wJ
	bA = ao
	bB = x
	bC = y
	bD = O
	bE = W
	bF = aL
	bG = bO
	bH = aY
	goto c
dR:
	if 1073741823 < ks {
		gA = gx
		C = gy
		d8 = gz
		goto aP
	}
	we = ks + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = we
	if we != 0 {
		gA = gx
		C = gy
		d8 = gz
		goto aP
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	gA = gx
	C = gy
	d8 = gz
	goto aP
it:
	gw = m.Env.PyObject_GetIter(m, T)
	a = m.M
	if gw != 0 {
		goto iD
	}
	kq = 0
	wK = kq
	wL = kq
	wM = kq
	wN = T
	goto ip
iu:
	wb = wa + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = wb
	wc = 0
	gx = wc
	ks = wb
	gy = T
	gz = wc
	goto dR
iD:
	Lz = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	wd = *(*int32)(unsafe.Add(a, uint32(Lz)+112))
	if wd == 0 {
		kr = 0
		kx = kr
		ky = kr
		kz = kr
		kA = T
		kB = gw
		kC = gu
		goto dK
	}
	LA = *(*int32)(unsafe.Add(a, uint32(T)))
	gx = -1
	ks = LA
	gy = gw
	gz = wd
	goto dR
A:
	wk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < wk {
		goto dS
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = wl
	if wl != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
dS:
	wm = m.G5
	wn = *(*int32)(unsafe.Add(a, uint32(wm)))
	if 1073741823 < wn {
		wp = wm
		goto iE
	}
	wo = m.G5
	*(*int32)(unsafe.Add(a, uint32(wo))) = wn + 1
	wp = wo
iE:
	eJ = j
	Dn = wp
	eK = i
	eL = cW
	eM = ao
	eN = x
	eO = y
	eP = O
	eQ = W
	eR = aL
	eS = bO
	eT = aY
	eU = aX
	eV = aV
	eW = V
	eX = u
	eY = w
	goto dY
iv:
	wi = m.T0[d8].(func(*base.Module, int32) int32)(m, C)
	a = m.M
	if wi != 0 {
		gB = aQ
		ad = wi
		goto ix
	}
	wj = m.Env.PyErr_Occurred(m)
	a = m.M
	if wj == 0 {
		goto A
	}
	LG = m.G23
	LH = *(*int32)(unsafe.Add(a, uint32(LG)))
	LI = Fn11666(m, wj, LH)
	a = m.M
	if LI != 0 {
		goto iF
	}
	aR = 0
	wz = aR
	wA = kl
	wB = aR
	wC = aR
	wD = aR
	wE = aR
	wF = aR
	wG = aR
	wH = aR
	wI = aR
	wJ = cW
	goto iC
dP:
	*(*int32)(unsafe.Add(a, uint32(kv))) = wh + 1
	kw = kv
	goto dQ
iw:
	LF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if LF <= aQ {
		goto A
	}
	ku = *(*int32)(unsafe.Add(a, uint32(C+16+aQ<<2)))
	wg = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < wg {
		kw = ku
		goto dQ
	}
	kv = ku
	wh = wg
	goto dP
iF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
iy:
	LM = m.Env.PyObject_SetAttr(m, ad, wq, ao)
	a = m.M
	ws = LM
	goto iz
iA:
	LN = m.G1
	wu = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[289])))
	LO = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	wv = *(*int32)(unsafe.Add(a, uint32(LO)+72))
	if wv == 0 {
		goto iG
	}
	LP = m.T0[wv].(func(*base.Module, int32, int32) int32)(m, ad, wu)
	a = m.M
	d9 = LP
iH:
	if d9 != 0 {
		goto iI
	}
	wy = 1640
	goto iB
iG:
	LQ = m.Env.PyObject_GetAttr(m, ad, wu)
	a = m.M
	d9 = LQ
	goto iH
iI:
	ww = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ww {
		aQ = gB
		cW = ad
		ao = d9
		goto aQ
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = wx
	if wx != 0 {
		aQ = gB
		cW = ad
		ao = d9
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	aQ = gB
	cW = ad
	ao = d9
	goto aQ
eh:
	Mb = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	Mc = *(*int32)(unsafe.Add(a, uint32(Mb)+84))
	if -1 < Mc {
		goto B
	}
	if -1 < Cu {
		goto B
	}
	Md = *(*int32)(unsafe.Add(a, uint32(ck)+84))
	if Md&1073741824 == 0 {
		goto B
	}
	Me = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+87)))
	if Me&64 == 0 {
		goto B
	}
	lF = *(*int32)(unsafe.Add(a, uint32(ck)+172))
	if lF == 0 {
		goto iJ
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(lF)+8))
	if Cv < 1 {
		ap = g8
		goto b
	}
	Cw = Cv
	lG = lF + 16
iK:
	Mf = *(*int32)(unsafe.Add(a, uint32(lG)))
	if Mf == bL {
		goto am
	}
	Cx = Cw + -1
	if Cx == 0 {
		ap = g8
		goto b
	}
	Cw = Cx
	lG = lG + 4
	goto iK
B:
	Mh = m.Env.PyErr_GivenExceptionMatches(m, ck, bL)
	a = m.M
	lI = Mh
	goto aW
iJ:
	lH = ck
iL:
	if lH == 0 {
		goto iM
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(lH)+128))
	if Cy != bL {
		lH = Cy
		goto iL
	}
	goto am
iM:
	Mg = m.G18
	lI = base.B2i32(bL == Mg)
	goto aW
ei:
	CA = m.Env.PyErr_Occurred(m)
	a = m.M
	if CA == 0 {
		goto dT
	}
	Mk = m.G16
	Ml = *(*int32)(unsafe.Add(a, uint32(Mk)))
	Mm = m.Env.PyErr_GivenExceptionMatches(m, CA, Ml)
	a = m.M
	if Mm != 0 {
		goto iN
	}
	ap = 1570
	goto b
dT:
	CB = Fn11645(m, lJ)
	a = m.M
	if CB != 0 {
		aS = CB
		goto aX
	}
	ap = 1570
	goto b
iN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dT
ej:
	lK = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	lL = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	CC = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < CC {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(lL))) = CC + 1
iO:
	CD = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < CD {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(lK))) = CD + 1
iP:
	CE = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < CE {
		goto dU
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = CF
	if CF != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
dU:
	dd = lL
	eH = lK
	CG = 2
	CH = b + 168
	goto ek
}
