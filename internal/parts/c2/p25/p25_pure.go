//go:build !arm64 && !amd64

package p25

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p24"
	"unsafe"
)

func Fn3281(m *base.Module, l0 int32) int32 {
	a := m.M
	var y3, b, y4, jR, y5, y6, y7, jS, jT, gd, hU, jU, jV, jW, jX, jY int32
	var jZ, hV, y8, y9, za, zb, hW, j0, hX, j1, zc, j2, hY, zd, j3, ze int32
	var j4, j5, j6, j7, j8, j9, ka, hZ, L, d8, kb, kc, h0, zf, zg, cu int32
	var ge, bJ, zh, zi, kd, ke, zj, kf, kg, h1, d9, zk, zl, h2, gf, h3 int32
	var h4, gg, gh, h5, h6, gi, h7, zm, zn, kh, ki, gj, zo, gk, kj, kk int32
	var zp, kl, km, h8, gl, kn, zq, ko, kp, h9, ia, kq, kr, ks, kt, ku int32
	var ib, ea, zr, zs, zt, kv, cv, zu, kw, zv, kx, zw, ky, zx, kz, zy int32
	var zz, kA, eb, kB, kC, kD, kE, zA, zB, kF, zC, zD, kG, zE, ec, ed int32
	var kH, kI, kJ, kK, kL, zF, kM, zG, zH, ic, zI, kN, zJ, zK, zL, id int32
	var zM, zN, zO, zP, ie, zQ, zR, kO, zS, zT, zU, zV, zW, zX, zY, zZ int32
	var z0, z1, z2, T, z3, z4, gm, cw, kP, kQ, z5, z6, z7, kR, kS, ee int32
	var z8, z9, cx, kT, Aa, Ab, Ac, kU, kV, ef, Ad, Ae, cy, kW, Af, Ag int32
	var Ah, kX, kY, eg, Ai, Aj, cz, kZ, Ak, Al, Am, k0, k1, eh, An, Ao int32
	var cA, k2, Ap, Aq, Ar, k3, k4, k5, As, ig, At, bK, k6, Au, k7, cB int32
	var k8, Av, Aw, Ax, k9, la, lb, lc, ih, Ay, Az, ii, AA, ad, ld, le int32
	var gn, lf, cC, lg, AB, AC, AD, lh, li, cD, lj, AE, AF, AG, lk, ll int32
	var lm, ln, gp, AH, AI, AJ, ij, AK, N, ik, lo, lp, cE, lq, cF, lr int32
	var AL, AM, AN, ls, lt, cG, lu, AO, AP, AQ, lv, lw, cH, lx, AR, AS int32
	var AT, ly, lz, lA, lB, lC, AU, il, AV, bL, lD, AW, lE, cI, lF, AX int32
	var AY, AZ, lG, lH, lI, lJ, bf, A0, A1, A2, A3, A4, A5, A6, A7, lK int32
	var cJ, bM, A8, A9, Ba, Bb, Bc, Bd, Be, im, lL, cK, Bf, Bg, Bh, lM int32
	var lN, lO, lP, lQ, in, Bi, Bj, io, Bk, ae, lR, lS, gq, lT, cL, lU int32
	var Bl, Bm, Bn, lV, lW, cM, lX, Bo, Bp, Bq, lY, lZ, l1, l2, gr, Br int32
	var Bs, Bt, ip, Bu, O, iq, l3, l4, cN, l5, cO, l6, Bv, Bw, Bx, l7 int32
	var l8, cP, l9, By, Bz, BA, ma, mb, cQ, mc, BB, BC, BD, md, me, mf int32
	var mg, ir, BE, mh, BF, af, mi, mj, gs, mk, cR, ml, BG, BH, BI, mm int32
	var mn, cS, mo, BJ, BK, BL, mp, mq, mr, ms, is, BM, BN, BO, bN, mt int32
	var BP, mu, cT, mv, BQ, BR, BS, mw, mx, my, mz, gt, BT, BU, BV, mA int32
	var BW, ag, mB, mC, gu, mD, cU, mE, BX, BY, BZ, mF, mG, cV, mH, B0 int32
	var B1, B2, mI, mJ, mK, mL, it, B3, B4, mM, B5, bO, mN, B6, mO, cW int32
	var mP, B7, B8, B9, mQ, mR, mS, mT, cX, Ca, Cb, Cc, Cd, Ce, Cf, F int32
	var gv, mU, mV, mW, bg, mX, cY, mY, Cg, Ch, Ci, mZ, m0, cZ, m1, Cj int32
	var Ck, Cl, m2, m3, c0, m4, Cm, Cn, Co, m5, m6, c1, m7, Cp, Cq, Cr int32
	var m8, m9, na, nb, c2, Cs, Ct, Cu, Cv, Cw, A, ei, nc, nd, ne, nf int32
	var ah, ng, c3, nh, Cx, Cy, Cz, ni, nj, c4, nk, CA, CB, CC, nl, nm int32
	var c5, nn, CD, CE, CF, no, np, c6, nq, CG, CH, CI, nr, ns, c7, nt int32
	var CJ, CK, CL, nu, nv, nw, nx, gw, CM, CN, CO, CP, ai, ny, nz, gx int32
	var nA, c8, nB, CQ, CR, CS, nC, nD, c9, nE, CT, CU, CV, nF, nG, nH int32
	var nI, gy, CW, CX, CY, CZ, aj, nJ, nK, gz, nL, da, nM, C0, C1, C2 int32
	var nN, nO, db, nP, C3, C4, C5, nQ, nR, nS, nT, iu, C6, C7, ak, nU int32
	var nV, gA, nW, dc, nX, C8, C9, Da, nY, nZ, dd, n0, Db, Dc, Dd, n1 int32
	var n2, n3, n4, iv, De, Df, n5, Dg, bP, n6, Dh, n7, de, n8, Di, Dj int32
	var Dk, n9, oa, ob, oc, iw, Dl, Dm, od, Dn, bQ, oe, Do, of, df, og int32
	var Dp, Dq, Dr, oh, oi, oj, ok, ix, Ds, Dt, ol, Du, bR, om, Dv, on int32
	var dg, oo, Dw, Dx, Dy, op, oq, or, os, iy, Dz, DA, ot, DB, bS, ou int32
	var DC, ov, dh, ow, DD, DE, DF, ox, oy, oz, oA, gB, DG, DH, DI, DJ int32
	var al, oB, oC, gC, oD, di, oE, DK, DL, DM, oF, oG, dj, oH, DN, DO int32
	var DP, oI, oJ, oK, oL, DQ, DR, am, DS, DT, DU, DV, oM, oN, iz, oO int32
	var oP, oQ, iA, DW, DX, DY, bT, oR, DZ, D0, dk, oS, oT, D1, D2, D3 int32
	var oU, oV, oW, oX, gD, D4, D5, D6, oY, D7, an, oZ, o0, gE, o1, dl int32
	var o2, D8, D9, Ea, o3, o4, dm, o5, Eb, Ec, Ed, o6, o7, o8, o9, iB int32
	var Ee, Ef, Eg, bU, pa, Eh, Ei, dn, pb, pc, Ej, Ek, El, pd, pe, pf int32
	var pg, iC, Em, En, Eo, bV, ph, Ep, pi, do, pj, Eq, Er, Es, pk, pl int32
	var pm, pn, iD, Et, Eu, po, Ev, bW, pp, Ew, pq, dp, pr, Ex, Ey, Ez int32
	var ps, pt, pu, pv, pw, EA, EB, dq, px, EC, ED, EE, py, pz, pA, EF int32
	var EG, dr, pB, EH, EI, EJ, pC, pD, pE, pF, pG, iE, EK, pH, EL, EM int32
	var bX, ej, pI, EN, EO, EP, pJ, pK, EQ, B, pL, gF, G, iF, pM, pN int32
	var P, iG, iH, pO, ER, ES, I, pP, ET, EU, pQ, pR, pS, ao, iI, ap int32
	var pT, pU, pV, pW, EV, EW, EX, pX, EY, EZ, E0, pY, E1, E2, E3, ek int32
	var iJ, E4, E5, E6, E7, aq, E8, E9, el, Fa, Fb, Fc, pZ, Fd, Fe, p0 int32
	var p1, p2, Ff, Fg, bh, p3, Fh, p4, p5, p6, p7, Fi, Fj, Fk, p8, p9 int32
	var qa, qb, qc, qd, qe, qf, Y, qg, Fl, Fm, Fn, Fo, Z, qh, qi, qj int32
	var Fp, Fq, Fr, qk, ql, Fs, Ft, Fu, iK, em, Fv, Fw, Fx, Fy, aF, iL int32
	var Fz, qm, qn, qo, qp, qq, qr, qs, qt, FA, FB, FC, qu, qv, qw, FD int32
	var FE, en, qx, FF, FG, ds, qy, qz, iM, qA, FH, FI, FJ, qB, qC, FK int32
	var FL, dt, C, qD, qE, qF, h, aG, qG, qH, g, gG, qI, qJ, qK, FM int32
	var f, qL, qM, FN, FO, qN, qO, iN, i, qP, z, aH, qQ, FP, FQ, FR int32
	var qR, FS, FT, FU, qS, FV, FW, FX, qT, FY, FZ, F0, qU, F1, F2, F3 int32
	var qV, F4, F5, F6, qW, F7, F8, F9, qX, Ga, Gb, Gc, eo, Gd, Ge, Gf int32
	var Gg, ar, Gh, Gi, Gj, iO, qY, ep, qZ, Gk, Gl, Gm, q0, q1, q2, gH int32
	var Gn, Go, as, Gp, Gq, Gr, Gs, q3, q4, q5, q6, q7, q8, aI, q9, ra int32
	var Gt, Gu, Gv, rb, rc, Gw, Gx, Gy, gI, eq, Gz, GA, GB, GC, aJ, GD int32
	var er, GE, GF, GG, rd, GH, GI, re, rf, rg, rh, Q, gJ, ri, GJ, GK int32
	var GL, rj, GM, GN, GO, rk, GP, GQ, GR, es, GS, GT, GU, GV, bi, GW int32
	var et, bY, rl, rm, GX, GY, GZ, rn, G2, G4, ro, rp, rq, rr, aa, iP int32
	var rs, G9, Ha, Hb, rt, Hc, Hd, He, eu, ru, Hf, Hg, Hh, Hi, at, Hj int32
	var Hk, ev, Hl, Hm, Hn, rv, Ho, Hp, rw, rx, ry, rz, Hq, rA, Hr, Hs int32
	var rB, Ht, Hu, Hv, Hw, bj, rC, Hx, Hy, Hz, rD, HA, HB, rE, rF, rG int32
	var rH, HC, rI, HD, HE, rJ, HF, HG, HH, HI, bk, rK, HJ, HK, HL, rL int32
	var HM, HN, rM, rN, rO, rP, gK, aK, rQ, rR, HO, HP, HQ, rS, rT, HR int32
	var HS, HT, iQ, ew, HU, HV, HW, HX, bZ, HY, ex, iR, HZ, H0, b0, rU int32
	var rV, H1, H2, H3, rW, H4, H5, rX, rY, rZ, r0, iS, H6, H7, du, iT int32
	var H8, r1, H9, b1, r2, b2, r3, r4, r5, r6, r7, iU, bl, iV, r8, r9 int32
	var Ia, Ib, Ic, gL, ey, Id, Ie, If, Ig, b3, Ih, ez, sa, eA, sb, sc int32
	var sd, se, iW, Ii, Ij, b4, sf, sg, sh, Ik, Il, Im, si, In, Io, sj int32
	var sk, sl, sm, eB, aL, sn, so, Ip, Iq, Ir, gM, eC, Is, It, Iu, Iv int32
	var b5, Iw, eD, iX, Ix, Iy, b6, sp, sq, sr, Iz, IA, IB, ss, IC, ID int32
	var st, su, sv, sw, iY, bm, sx, sy, IE, IF, IG, gN, eE, IH, II, IJ int32
	var IK, au, IL, IM, eF, IN, IO, IP, sz, IQ, IR, sA, sB, sC, sD, dv int32
	var IS, IT, J, sE, IU, b7, IV, IW, av, IX, IY, bn, IZ, I0, b8, sF int32
	var sG, sH, sI, sJ, sK, I1, I2, dw, dx, sL, sM, sN, sO, sP, sQ, sR int32
	var I3, iZ, I4, b9, sS, eG, sT, sU, sV, sW, sX, sY, sZ, s0, s1, gO int32
	var i0, dy, s2, s3, s4, s5, s6, s7, I5, I6, I7, s8, s9, ta, tb, tc int32
	var td, te, tf, tg, th, ti, R, tj, gP, tk, I8, I9, Ja, tl, tm, Jb int32
	var Jc, Jd, tn, to, Je, Jf, Jg, gQ, eH, Jh, Ji, Jj, Jk, bo, Jl, eI int32
	var tp, tq, Jm, Jn, Jo, tr, ts, aw, tt, tu, Jp, Jq, Jr, tv, tw, Js int32
	var Jt, Ju, tx, ty, Jv, Jw, Jx, gR, eJ, Jy, Jz, JA, JB, bp, JC, eK int32
	var tz, tA, JD, JE, JF, tB, tC, D, tD, dz, tE, JG, JH, JI, tF, tG int32
	var JJ, JK, JL, tH, tI, JM, JN, JO, tJ, tK, JP, JQ, JR, tL, tM, JS int32
	var JT, JU, gS, eL, JV, JW, JX, JY, bq, JZ, eM, tN, tO, J0, J1, J2 int32
	var tP, tQ, ax, tR, tS, J3, J4, J5, tT, tU, J6, J7, J8, tV, tW, J9 int32
	var Ka, Kb, gT, eN, Kc, Kd, Ke, Kf, br, Kg, eO, tX, tY, Kh, Ki, Kj int32
	var tZ, t0, ab, t1, i1, t2, Kk, Kl, Km, t3, t4, Kn, Ko, Kp, gU, eP int32
	var Kq, Kr, Ks, Kt, bs, Ku, eQ, t5, t6, Kv, Kw, Kx, t7, t8, U, t9 int32
	var ua, Ky, Kz, KA, ub, uc, KB, KC, KD, ud, ue, KE, KF, KG, uf, ug int32
	var KH, KI, KJ, uh, ui, KK, KL, KM, gV, eR, KN, KO, KP, KQ, aM, KR int32
	var KS, i2, uj, eS, uk, ul, KT, KU, KV, um, un, E, uo, dA, KW, KX int32
	var KY, KZ, up, K0, K1, K2, K3, uq, K4, K5, K6, K7, i3, K8, K9, La int32
	var Lb, H, ur, us, Lc, Ld, Le, ut, uu, Lf, Lg, Lh, uv, uw, Li, Lj int32
	var Lk, ux, uy, Ll, Lm, Ln, uz, uA, Lo, Lp, Lq, uB, uC, Lr, Ls, Lt int32
	var uD, uE, Lu, Lv, Lw, uF, uG, Lx, Ly, Lz, gW, eT, LA, LB, LC, LD int32
	var aN, LE, uH, uI, uJ, uK, uL, uM, uN, uO, LF, LG, LH, uP, uQ, aO int32
	var uR, uS, LI, LJ, LK, uT, uU, LL, LM, LN, gX, eU, LO, LP, LQ, LR int32
	var bt, LS, eV, uV, uW, LT, LU, LV, uX, uY, uZ, gY, LW, u0, LX, LY int32
	var q, bu, u1, u2, u3, LZ, L0, L3, L5, L7, Ma, u4, Mb, Mc, u5, u6 int32
	var u7, u8, u9, ay, va, vb, Md, Me, Mf, vc, vd, Mg, Mh, Mi, ve, vf int32
	var Mj, Mk, Ml, gZ, eW, Mm, Mn, Mo, Mp, az, Mq, Mr, i4, vg, eX, Ms int32
	var Mt, Mu, vh, Mv, Mw, vi, vj, vk, vl, ac, vm, vn, vo, Mx, My, Mz int32
	var vp, vq, MA, MB, MC, vr, vs, MD, ME, MF, g0, eY, MG, MH, MI, MJ int32
	var aP, MK, eZ, ML, MM, MN, vt, MO, MP, vu, vv, vw, vx, vy, aA, vz int32
	var vA, MQ, MR, MS, vB, vC, MT, MU, MV, vD, vE, MW, MX, MY, g1, e0 int32
	var MZ, M0, M1, M2, aB, M3, M4, i5, vF, e1, M5, M6, M7, vG, M8, M9 int32
	var vH, vI, vJ, vK, S, vL, g2, vM, Na, Nb, Nc, vN, vO, Nd, Ne, Nf int32
	var vP, vQ, Ng, Nh, Ni, g3, e2, Nj, Nk, Nl, Nm, aQ, Nn, e3, No, Np int32
	var Nq, vR, Nr, Ns, vS, vT, vU, vV, vW, Nt, Nu, Nv, ca, g4, Nw, vX int32
	var vY, Nx, Ny, Nz, vZ, v0, v1, v2, v3, g5, NA, v4, NB, NC, y, v5 int32
	var bv, v6, v7, ND, NE, NF, g6, e4, NG, NH, NI, NJ, aR, NK, e5, NL int32
	var NM, NN, v8, NO, NP, v9, wa, wb, wc, aS, wd, we, wf, NQ, NR, NS int32
	var g7, e6, NT, NU, NV, NW, aT, NX, e7, NY, NZ, N0, wg, N1, N2, wh int32
	var wi, wj, wk, wl, bw, wm, wn, N3, N4, N5, g8, e8, N6, N7, N8, N9 int32
	var aU, Oa, e9, Ob, Oc, Od, wo, Oe, Of, wp, wq, wr, ws, wt, Og, Oh int32
	var Oi, cb, Oj, wu, wv, Ok, Ol, Om, ww, wx, wy, wz, aV, wA, wB, On int32
	var Oo, Op, wC, wD, Oq, Or, Os, g9, fa, Ot, Ou, Ov, Ow, bx, Ox, fb int32
	var wE, wF, Oy, Oz, OA, wG, wH, aW, wI, wJ, OB, OC, OD, wK, wL, OE int32
	var OF, OG, ha, fc, OH, OI, OJ, OK, by, OL, fd, wM, wN, OM, ON, OO int32
	var wO, wP, OP, OQ, cc, wQ, bz, wR, wS, OR, OS, OT, hb, fe, OU, OV int32
	var OW, OX, cd, OY, ff, wT, dB, wU, wV, wW, wX, wY, wZ, OZ, O0, O1 int32
	var w0, w1, dC, w2, w3, O2, O3, O4, w4, w5, w6, i6, w7, i7, w8, w9 int32
	var xa, xb, hc, xc, fg, fh, hd, he, hf, xd, ce, cf, cg, ch, xe, xf int32
	var xg, xh, xi, hg, i8, hh, xj, xk, i9, ja, jb, xl, xm, xn, xo, fi int32
	var jc, xp, xq, xr, xs, xt, xu, xv, xw, xx, xy, xz, xA, hi, aX, dD int32
	var hj, hk, hl, hm, xB, jd, je, jf, jg, jh, ji, dE, dF, dG, xC, hn int32
	var fj, fk, fl, jj, V, W, X, xD, xE, fm, fn, fo, xF, xG, xH, xI int32
	var xJ, xK, xL, xM, xN, xO, jk, xP, xQ, xR, xS, xT, xU, xV, jl, ci int32
	var jm, jn, jo, ho, hp, hq, hr, hs, xW, xX, xY, xZ, x0, x1, x2, x3 int32
	var x4, x5, x6, x7, x8, ht, aY, aZ, a0, x9, ya, yb, yc, hu, hv, hw int32
	var hx, hy, dH, dI, dJ, dK, dL, dM, fp, yd, a1, a2, a3, a4, a5, a6 int32
	var dN, dO, dP, dQ, dR, dS, a7, a8, a9, ba, bb, bc, bd, bA, bB, bC int32
	var bD, bE, bF, bG, bH, hz, hA, hB, hC, hD, hE, hF, hG, hH, ye, jp int32
	var jq, jr, js, jt, ju, jv, jw, jx, jy, jz, yf, o, p, j, k, l int32
	var n, yg, yh, yi, yj, yk, yl, ym, dT, dU, dV, yn, aC, aD, aE, yo int32
	var yp, yq, yr, ys, yt, yu, s, r, t, u, v, w, x, yv, yw, K int32
	var dW, dX, dY, bI, dZ, d0, d1, d2, d3, d4, d5, d6, d7, yx, yy, jA int32
	var jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, fq, fr, fs, ft, fu int32
	var fv, fw, fx, fy, fz, fA, fB, yz, yA, fC, fD, fE, fF, fG, fH, fI int32
	var fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY int32
	var fZ, f0, f1, yB, yC, f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, cj int32
	var gc, yD, yE, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, yF, yG int32
	var ck, cl, cm, cn, co, cp, cq, cr, cs, ct, yH, yI, yJ, yK, yL, yM int32
	var yN, yO, yP, yQ, yR, yS, yT, yU, yV, O5, O6, O7, jM, jN, yW, yX int32
	var d, c, e, O8, yY, O9, Pa, jO, yZ, hT, Pb, y0, y1, Pc, Pd, Pe int32
	var Pf, be, Pg, Ph, y2, jP, jQ int32
	var Pi, Pj, Pk int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zc, E8, E9, Fh, Fz, Gh, Gi, GD, GW, Hj, Hk, HY, Ih, Iw, IL, IM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = IU, Jl, JC, JZ, Kg, Ku, KR, LE, LS, Mq, MK, M3, Nn, Nw, NK, NX
	_, _, _, _, _ = Oa, Oj, Ox, OL, OY
	y3 = m.G0
	b = y3 - 256
	m.G0 = b
	y4 = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(y4)+uint32(_consts[0])))
	if jR == 0 {
		goto dF
	}
	if jR != l0 {
		goto dG
	}
	jP = 0
	jQ = b
aD:
	m.G0 = jQ + 256
	return jP
dF:
	jS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < jS {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = jS + 1
dH:
	jT = m.G1
	*(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[0]))) = l0
	gd = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[1]))) = gd
	hU = 0
	if gd != 0 {
		goto dI
	}
	d = hU
	c = b
	e = 1
a:
	O8 = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(O8)+uint32(_consts[0])))
	if yY == 0 {
		goto dJ
	}
	O9 = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[1])))
	if d^1|base.B2i32(Pa == 0) != 0 {
		hT = yY
		goto dK
	}
	jO = m.G1
	Fn3304(m, jO+37652, e, jO+2006)
	a = m.M
	yZ = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[0])))
	if yZ == 0 {
		be = c
		goto i
	}
	hT = yZ
dK:
	Pb = m.G1
	*(*int32)(unsafe.Add(a, uint32(Pb)+uint32(_consts[0]))) = 0
	y0 = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < y0 {
		be = c
		goto i
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = y1
	if y1 != 0 {
		be = c
		goto i
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
	be = c
i:
	Pg = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[0])))
	if Ph != 0 {
		goto dL
	}
	y2 = -1
dM:
	jP = y2
	jQ = be
	goto aD
dG:
	y5 = m.G1
	y6 = m.G6
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)))
	m.Env.PyErr_SetString(m, y7, y5+102399)
	a = m.M
	jP = -1
	jQ = b
	goto aD
dI:
	jU = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < jU {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(gd))) = jU + 1
dN:
	jV = m.G1
	jW = m.Env.PyImport_AddModuleRef(m, jV+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[2]))) = jW
	if jW == 0 {
		d = hU
		c = b
		e = 1
		goto a
	}
	jX = m.G1
	jY = m.Env.PyImport_AddModuleRef(m, jX+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[3]))) = jY
	if jY == 0 {
		d = hU
		c = b
		e = 1
		goto a
	}
	jZ = 0
	hV = m.G1
	y8 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[0])))
	y9 = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[2])))
	za = m.Env.PyObject_SetAttrString(m, y8, hV+79008, y9)
	a = m.M
	if !(jZ <= za) {
		d = jZ
		c = b
		e = 1
		goto a
	}
	zb = m.G7
	hW = *(*int32)(unsafe.Add(a, uint32(zb)))
	if hW&-65536 == 51314688 {
		goto dO
	}
	j0 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(hW) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(hW)>>(uint(j0)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	hX = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hX + 37657
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hX + 43003
	j1 = b + 48
	zc = m.Env.PyOS_snprintf(m, j1, int32(200), hX+57353, b+j0)
	a = m.M
	j2 = 1
	hY = 0
	zd = m.Env.PyErr_WarnEx(m, hY, j1, j2)
	a = m.M
	if zd < hY {
		d = hY
		c = b
		e = j2
		goto a
	}
dO:
	j3 = 0
	ze = m.G1
	j4 = m.Env.PyTuple_New(m, j3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[4]))) = j4
	if j4 == 0 {
		d = j3
		c = b
		e = 1
		goto a
	}
	j5 = 0
	j6 = m.G1
	j7 = m.Env.PyBytes_FromStringAndSize(m, j6+104795, j5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[5]))) = j7
	if j7 == 0 {
		d = j5
		c = b
		e = 1
		goto a
	}
	j8 = 0
	j9 = m.G1
	ka = m.Env.PyUnicode_FromStringAndSize(m, j9+104795, j8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[6]))) = ka
	if ka == 0 {
		d = j8
		c = b
		e = 1
		goto a
	}
	hZ = 0
	L = m.Env.PyBytes_FromStringAndSize(m, hZ, int32(11820))
	a = m.M
	if L == hZ {
		d = hZ
		c = b
		e = 1
		goto a
	}
	d8 = L + 16
	kb = 0
	kc = kb
	h0 = kb
dP:
	zf = m.G1
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(zf+280688+h0))))
	cu = kc
	ge = zg | 65280
	bJ = h0 + 1
dQ:
	if ge&1 == 0 {
		goto dR
	}
	zh = m.G1
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(zh+280688+bJ))))
	*(*uint8)(unsafe.Add(a, uint32(d8+cu))) = uint8(zi)
	kd = 1
	gg = cu + kd
	gh = bJ + kd
dS:
	if 11820 <= uint32(gg) {
		goto dT
	}
	if ge&512 == 0 {
		kc = gg
		h0 = gh
		goto dP
	}
	cu = gg
	ge = int32(uint32(ge) >> 1)
	bJ = gh
	goto dQ
dT:
	if gh != 7680 {
		goto dU
	}
	h5 = 0
	h6 = h5
	gi = h5
	h7 = h5
dV:
	zm = m.G1
	zn = int32(*(*uint16)(unsafe.Add(a, uint32(zm+278864+gi))))
	kh = zn & 1023
	ki = 0
	gj = m.Env.PyUnicode_DecodeUTF8(m, d8+h6, kh, ki)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gj
	if gj == ki {
		gk = gj
		goto aE
	}
	if uint32(h7) < 72 {
		gk = gj
		goto aE
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	zo = *(*int32)(unsafe.Add(a, uint32(b)+48))
	gk = zo
aE:
	if gk != 0 {
		goto dW
	}
	kj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kj {
		goto aF
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kk
	if kk != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aF:
	d = 0
	c = b
	e = 1
	goto a
dR:
	ke = bJ + 2
	zj = m.G1
	kf = zj + 280688 + bJ
	kg = int32(*(*int8)(unsafe.Add(a, uint32(kf))))
	h1 = kg & 255
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(kf+1))))
	if kg <= -1 {
		goto dX
	}
	h2 = ke
	gf = d9
	h3 = h1
aG:
	h4 = gf + 3
	if h4 == 0 {
		goto dY
	}
	base.MemoryCopy(m, d8+cu, d8+(cu-(h3+gf))+-3, h4)
dY:
	gg = h4 + cu
	gh = h2
	goto dS
dX:
	if !(base.I32_extend8_s(d9) < 0) {
		h2 = ke
		gf = d9 & 31
		h3 = d9<<2&384 + h1
		goto aG
	}
	zk = m.G1
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(zk+280688+bJ+2))))
	h2 = bJ + 3
	gf = zl
	h3 = d9<<7&16256 + h1
	goto aG
dU:
	O5 = m.G1
	O6 = m.G6
	O7 = *(*int32)(unsafe.Add(a, uint32(O6)))
	m.Env.PyErr_SetString(m, O7, O5+56996)
	a = m.M
	jM = 1
	jN = 0
	yW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < yW {
		d = jN
		c = b
		e = jM
		goto a
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = yX
	if yX != 0 {
		d = jN
		c = b
		e = jM
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	d = jN
	c = b
	e = jM
	goto a
dZ:
	h8 = kl
	gl = -136
d0:
	kn = m.G1
	zq = int32(*(*uint16)(unsafe.Add(a, uint32(kn+280544+gl+136))))
	ko = zq & 2047
	kp = m.Env.PyBytes_FromStringAndSize(m, d8+h8, ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kn+816980+gl+2212))) = kp
	if kp != 0 {
		goto d1
	}
	h9 = 1
	ia = 0
	kq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kq {
		d = ia
		c = b
		e = h9
		goto a
	}
	kr = kq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = kr
	if kr != 0 {
		d = ia
		c = b
		e = h9
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	d = ia
	c = b
	e = h9
	goto a
dW:
	zp = m.G1
	*(*int32)(unsafe.Add(a, uint32(zp+816980+gi+408))) = gk
	kl = h6 + kh
	km = h7 + 1
	if km != 417 {
		h6 = kl
		gi = gi + 4
		h7 = km
		goto dV
	}
	goto dZ
d2:
	kt = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kt {
		goto aH
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ku
	if ku != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aH:
	ib = 408
d3:
	ea = 1
	zr = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(zr+816980+ib)))
	zt = m.Env.PyObject_Hash(m, zs)
	a = m.M
	if zt == -1 {
		goto d4
	}
	kv = ib + 4
	if kv != 2212 {
		ib = kv
		goto d3
	}
	cv = 0
	zu = m.G1
	kw = m.Env.PyLong_FromLong(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[7]))) = kw
	if kw == cv {
		d = cv
		c = b
		e = ea
		goto a
	}
	zv = m.G1
	kx = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[8]))) = kx
	if kx == 0 {
		d = cv
		c = b
		e = ea
		goto a
	}
	zw = m.G1
	ky = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[9]))) = ky
	if ky == 0 {
		d = cv
		c = b
		e = ea
		goto a
	}
	zx = m.G1
	kz = m.Env.PyLong_FromLong(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[10]))) = kz
	if kz == 0 {
		d = cv
		c = b
		e = ea
		goto a
	}
	zy = m.Env.PyErr_Occurred(m)
	a = m.M
	if zy != 0 {
		goto e
	}
	zz = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = zz
	kA = 1
	eb = m.Env.PyTuple_Pack(m, kA, b)
	a = m.M
	if eb == 0 {
		goto d5
	}
	kB = m.G1
	kC = Fn3282(m, 0, kB+689344, eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[11]))) = kC
	kD = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < kD {
		kF = kC
		goto d6
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = kE
	if kE != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
d7:
	zA = m.G1
	zB = *(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[11])))
	kF = zB
d6:
	if kF != 0 {
		goto aI
	}
d5:
	zC = m.Env.PyErr_Occurred(m)
	a = m.M
	if zC == 0 {
		goto aI
	}
	d = kA
	c = b
	e = 1
	goto a
d1:
	ks = gl + 4
	if ks != 0 {
		h8 = h8 + ko
		gl = ks
		goto d0
	}
	goto d2
e:
	yV = 1
	d = yV
	c = b
	e = yV
	goto a
aJ:
	ic = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[11])))
	kN = Fn3282(m, zI, ic+689432, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[12]))) = kN
	if kN != 0 {
		goto d8
	}
	zJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if zJ != 0 {
		goto e
	}
d8:
	zK = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[13])))
	if zL == 0 {
		goto d9
	}
	id = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[0])))
	zN = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[14])))
	zO = *(*int32)(unsafe.Add(a, uint32(id)+uint32(_consts[15])))
	zP = m.Env.PyObject_SetAttr(m, zM, zN, zO)
	a = m.M
	if zP < 0 {
		goto e
	}
d9:
	ie = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ie == 0 {
		goto e
	}
	zQ = m.G1
	zR = m.Env.PyDict_GetItemString(m, ie, zQ+37657)
	a = m.M
	if zR != 0 {
		goto ea
	}
	kO = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[0])))
	zT = m.Env.PyDict_SetItemString(m, ie, kO+37657, zS)
	a = m.M
	if zT < 0 {
		goto e
	}
ea:
	zU = Fn3283(m)
	a = m.M
	if zU < 0 {
		goto e
	}
	zV = Fn3284(m)
	a = m.M
	if zV < 0 {
		goto e
	}
	zW = Fn3285(m)
	a = m.M
	if zW < 0 {
		goto e
	}
	zX = Fn3286(m)
	a = m.M
	if zX < 0 {
		goto e
	}
	zY = Fn3287(m)
	a = m.M
	if zY < 0 {
		goto e
	}
	zZ = Fn3288(m)
	a = m.M
	if zZ < 0 {
		goto e
	}
	z0 = Fn3289(m)
	a = m.M
	if z0 < 0 {
		goto e
	}
	z1 = Fn3290(m)
	a = m.M
	if z1 < 0 {
		goto e
	}
	z2 = Fn3291(m)
	a = m.M
	if z2 < 0 {
		goto e
	}
	T = 1
	z3 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[16])))
	gm = 0
	cw = Fn3292(m, z4, gm, gm, gm, gm)
	a = m.M
	if cw != 0 {
		goto eb
	}
	d = T
	c = b
	e = 5
	goto a
d4:
	d = 0
	c = b
	e = ea
	goto a
aI:
	zD = m.Env.PyErr_Occurred(m)
	a = m.M
	if zD != 0 {
		goto e
	}
	kG = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if kG == 0 {
		goto H
	}
	zE = m.G1
	ec = m.Env.PyUnicode_FromStringAndSize(m, zE+86943, int32(9))
	a = m.M
	if ec == 0 {
		goto H
	}
	ed = m.Env.PyObject_GetItem(m, kG, ec)
	a = m.M
	kH = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < kH {
		goto aK
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = kI
	if kI != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aK:
	if ed == 0 {
		goto H
	}
	kJ = m.Env.PyObject_IsTrue(m, ed)
	a = m.M
	kK = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < kK {
		goto aL
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = kL
	if kL != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
aL:
	if kJ != -1 {
		zF = m.G1
		*(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[17]))) = kJ
		goto aJ
	}
H:
	kM = 1
	zG = m.G1
	*(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[17]))) = kM
	zH = m.Env.PyErr_Occurred(m)
	a = m.M
	if zH == 0 {
		goto aJ
	}
	d = kM
	c = b
	e = 1
	goto a
eb:
	kP = 0
	kQ = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[1])))
	z6 = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[16])))
	z7 = m.Env.PyDict_SetItem(m, z5, z6, cw)
	a = m.M
	if kP <= z7 {
		goto ec
	}
	aC = 5
	aD = cw
	aE = kP
g:
	yo = 0
	yp = aC
	yq = aD
	yr = aE
	ys = yo
	yt = yo
ed:
	yu = 0
	s = yp
	r = yq
	t = yr
	u = ys
	v = yu
	w = yt
	x = yu
d:
	yv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < yv {
		goto aM
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = yw
	if yw != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aM:
	K = 0
	if v == K {
		jA = s
		jB = K
		jC = K
		jD = t
		jE = K
		jF = K
		jG = K
		jH = K
		jI = u
		jJ = w
		jK = x
		jL = K
		goto ee
	}
	dW = s
	dX = t
	dY = u
	bI = v
	dZ = w
	d0 = x
	d1 = K
	d2 = K
	d3 = K
	d4 = K
	d5 = K
	d6 = K
	d7 = K
s:
	yx = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < yx {
		goto aN
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = yy
	if yy != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aN:
	jA = dW
	jB = d7
	jC = d2
	jD = dX
	jE = d4
	jF = d6
	jG = d3
	jH = d5
	jI = dY
	jJ = dZ
	jK = d0
	jL = d1
ee:
	if jK == 0 {
		fC = T
		fD = b
		fE = jA
		fF = jB
		fG = jC
		fH = jD
		fI = jE
		fJ = jF
		fK = jG
		fL = jH
		fM = jI
		fN = jJ
		fO = jL
		goto I
	}
	fq = jA
	fr = jB
	fs = jC
	ft = jD
	fu = jE
	fv = jF
	fw = jG
	fx = jH
	fy = jI
	fz = jJ
	fA = jK
	fB = jL
aO:
	yz = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < yz {
		fC = T
		fD = b
		fE = fq
		fF = fr
		fG = fs
		fH = ft
		fI = fu
		fJ = fv
		fK = fw
		fL = fx
		fM = fy
		fN = fz
		fO = fB
		goto I
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = yA
	if yA != 0 {
		fC = T
		fD = b
		fE = fq
		fF = fr
		fG = fs
		fH = ft
		fI = fu
		fJ = fv
		fK = fw
		fL = fx
		fM = fy
		fN = fz
		fO = fB
		goto I
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
	fC = T
	fD = b
	fE = fq
	fF = fr
	fG = fs
	fH = ft
	fI = fu
	fJ = fv
	fK = fw
	fL = fx
	fM = fy
	fN = fz
	fO = fB
I:
	if fM == 0 {
		f2 = fC
		f3 = fD
		f4 = fE
		f5 = fF
		f6 = fG
		f7 = fH
		f8 = fI
		f9 = fJ
		ga = fK
		gb = fL
		cj = fN
		gc = fO
		goto J
	}
	fP = fC
	fQ = fD
	fR = fE
	fS = fF
	fT = fG
	fU = fH
	fV = fI
	fW = fJ
	fX = fK
	fY = fL
	fZ = fM
	f0 = fN
	f1 = fO
aP:
	yB = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < yB {
		f2 = fP
		f3 = fQ
		f4 = fR
		f5 = fS
		f6 = fT
		f7 = fU
		f8 = fV
		f9 = fW
		ga = fX
		gb = fY
		cj = f0
		gc = f1
		goto J
	}
	yC = yB + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = yC
	if yC != 0 {
		f2 = fP
		f3 = fQ
		f4 = fR
		f5 = fS
		f6 = fT
		f7 = fU
		f8 = fV
		f9 = fW
		ga = fX
		gb = fY
		cj = f0
		gc = f1
		goto J
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
	f2 = fP
	f3 = fQ
	f4 = fR
	f5 = fS
	f6 = fT
	f7 = fU
	f8 = fV
	f9 = fW
	ga = fX
	gb = fY
	cj = f0
	gc = f1
J:
	if cj == 0 {
		goto K
	}
	yD = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < yD {
		goto K
	}
	yE = yD + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = yE
	if yE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
K:
	if f7 == 0 {
		ck = f2
		cl = f3
		cm = f4
		cn = f5
		co = f6
		cp = f8
		cq = f9
		cr = ga
		cs = gb
		ct = gc
		goto L
	}
	hI = f2
	hJ = f3
	hK = f4
	hL = f5
	hM = f6
	hN = f7
	hO = f8
	hP = f9
	hQ = ga
	hR = gb
	hS = gc
ef:
	yF = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < yF {
		ck = hI
		cl = hJ
		cm = hK
		cn = hL
		co = hM
		cp = hO
		cq = hP
		cr = hQ
		cs = hR
		ct = hS
		goto L
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = yG
	if yG != 0 {
		ck = hI
		cl = hJ
		cm = hK
		cn = hL
		co = hM
		cp = hO
		cq = hP
		cr = hQ
		cs = hR
		ct = hS
		goto L
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
	ck = hI
	cl = hJ
	cm = hK
	cn = hL
	co = hM
	cp = hO
	cq = hP
	cr = hQ
	cs = hR
	ct = hS
L:
	if ct == 0 {
		goto M
	}
	yH = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < yH {
		goto M
	}
	yI = yH + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = yI
	if yI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
M:
	if co == 0 {
		goto N
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < yJ {
		goto N
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = yK
	if yK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
N:
	if cp == 0 {
		goto O
	}
	yL = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < yL {
		goto O
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = yM
	if yM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
O:
	if cs == 0 {
		goto P
	}
	yN = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < yN {
		goto P
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = yO
	if yO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
P:
	if cr == 0 {
		goto Q
	}
	yP = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < yP {
		goto Q
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = yQ
	if yQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
Q:
	if cq == 0 {
		goto R
	}
	yR = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < yR {
		goto R
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = yS
	if yS != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
R:
	if cn == 0 {
		d = ck
		c = cl
		e = cm
		goto a
	}
	yT = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < yT {
		d = ck
		c = cl
		e = cm
		goto a
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = yU
	if yU != 0 {
		d = ck
		c = cl
		e = cm
		goto a
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	d = ck
	c = cl
	e = cm
	goto a
ec:
	kR = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < kR {
		goto aQ
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = kS
	if kS != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aQ:
	ee = 0
	z8 = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[18])))
	cx = Fn3292(m, z9, ee, ee, ee, ee)
	a = m.M
	if cx == 0 {
		d = T
		c = b
		e = 6
		goto a
	}
	kT = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[1])))
	Ab = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[18])))
	Ac = m.Env.PyDict_SetItem(m, Aa, Ab, cx)
	a = m.M
	if !(0 <= Ac) {
		aC = 6
		aD = cx
		aE = ee
		goto g
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < kU {
		goto aR
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = kV
	if kV != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aR:
	ef = 0
	Ad = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[19])))
	cy = Fn3292(m, Ae, ef, ef, ef, ef)
	a = m.M
	if cy == 0 {
		d = T
		c = b
		e = 7
		goto a
	}
	kW = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[1])))
	Ag = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[19])))
	Ah = m.Env.PyDict_SetItem(m, Af, Ag, cy)
	a = m.M
	if !(0 <= Ah) {
		aC = 7
		aD = cy
		aE = ef
		goto g
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < kX {
		goto aS
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = kY
	if kY != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aS:
	eg = 0
	Ai = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[20])))
	cz = Fn3292(m, Aj, eg, eg, eg, eg)
	a = m.M
	if cz == 0 {
		d = T
		c = b
		e = 8
		goto a
	}
	kZ = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[1])))
	Al = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[20])))
	Am = m.Env.PyDict_SetItem(m, Ak, Al, cz)
	a = m.M
	if !(0 <= Am) {
		aC = 8
		aD = cz
		aE = eg
		goto g
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < k0 {
		goto aT
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = k1
	if k1 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aT:
	eh = 0
	An = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[21])))
	cA = Fn3292(m, Ao, eh, eh, eh, eh)
	a = m.M
	if cA == 0 {
		d = T
		c = b
		e = 9
		goto a
	}
	k2 = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[1])))
	Aq = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[21])))
	Ar = m.Env.PyDict_SetItem(m, Ap, Aq, cA)
	a = m.M
	if !(0 <= Ar) {
		aC = 9
		aD = cA
		aE = eh
		goto g
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < k3 {
		goto aU
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = k4
	if k4 != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aU:
	k5 = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = As
	ig = 0
	At = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[23])))
	bK = Fn3292(m, At, b+48, 1, ig, ig)
	a = m.M
	if bK == 0 {
		d = 1
		c = b
		e = 10
		goto a
	}
	k6 = 10
	Au = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[22])))
	cB = Fn3293(m, bK, k7)
	a = m.M
	if cB == 0 {
		dT = k6
		dU = bK
		dV = ig
		goto p
	}
	k8 = 0
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[1])))
	Ax = m.Env.PyDict_SetItem(m, Aw, k7, cB)
	a = m.M
	if Ax < k8 {
		j = k6
		k = bK
		l = k8
		n = cB
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < k9 {
		goto aV
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = la
	if la != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aV:
	lb = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < lb {
		goto aW
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = lc
	if lc != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
aW:
	ih = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ay
	Az = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Az
	ii = 0
	AA = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[26])))
	ad = Fn3292(m, AA, b+48, 2, ii, ii)
	a = m.M
	if ad != 0 {
		goto eg
	}
	d = 1
	c = b
	e = 11
	goto a
p:
	yn = 0
	yp = dT
	yq = dU
	yr = yn
	ys = dV
	yt = yn
	goto ed
aX:
	s = yh
	r = yi
	t = yj
	u = yk
	v = yl
	w = ym
	x = 0
	goto d
b:
	yg = 0
	yh = j
	yi = k
	yj = yg
	yk = l
	yl = n
	ym = yg
	goto aX
eg:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[25])))
	gn = 11
	lf = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[24])))
	cC = Fn3293(m, ad, lf)
	a = m.M
	if cC == 0 {
		dT = gn
		dU = ad
		dV = ii
		goto p
	}
	lg = 0
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[1])))
	AD = m.Env.PyDict_SetItem(m, AC, lf, cC)
	a = m.M
	if AD < lg {
		j = gn
		k = ad
		l = lg
		n = cC
		goto b
	}
	lh = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < lh {
		goto aY
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = li
	if li != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aY:
	cD = Fn3293(m, ad, le)
	a = m.M
	if cD == 0 {
		o = gn
		p = ad
		goto c
	}
	lj = 0
	AE = m.G1
	AF = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[1])))
	AG = m.Env.PyDict_SetItem(m, AF, le, cD)
	a = m.M
	if AG < lj {
		j = gn
		k = ad
		l = lj
		n = cD
		goto b
	}
	lk = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < lk {
		goto aZ
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = ll
	if ll != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aZ:
	lm = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < lm {
		goto a0
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ln
	if ln != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
a0:
	gp = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AH
	AI = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = AI
	AJ = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = AJ
	ij = 0
	AK = *(*int32)(unsafe.Add(a, uint32(gp)+uint32(_consts[30])))
	N = Fn3292(m, AK, b+48, 3, ij, ij)
	a = m.M
	if N != 0 {
		goto eh
	}
	d = 1
	c = b
	e = 12
	goto a
c:
	aC = o
	aD = p
	aE = 0
	goto g
eh:
	ik = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[29])))
	lp = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[28])))
	cE = 12
	lq = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[27])))
	cF = Fn3293(m, N, lq)
	a = m.M
	if cF == 0 {
		dT = cE
		dU = N
		dV = ij
		goto p
	}
	lr = 0
	AL = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(AL)+uint32(_consts[1])))
	AN = m.Env.PyDict_SetItem(m, AM, lq, cF)
	a = m.M
	if AN < lr {
		j = cE
		k = N
		l = lr
		n = cF
		goto b
	}
	ls = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < ls {
		goto a1
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = lt
	if lt != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
a1:
	cG = Fn3293(m, N, lp)
	a = m.M
	if cG == 0 {
		o = cE
		p = N
		goto c
	}
	lu = 0
	AO = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[1])))
	AQ = m.Env.PyDict_SetItem(m, AP, lp, cG)
	a = m.M
	if AQ < lu {
		j = cE
		k = N
		l = lu
		n = cG
		goto b
	}
	lv = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < lv {
		goto a2
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = lw
	if lw != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
a2:
	cH = Fn3293(m, N, lo)
	a = m.M
	if cH == 0 {
		o = cE
		p = N
		goto c
	}
	lx = 0
	AR = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[1])))
	AT = m.Env.PyDict_SetItem(m, AS, lo, cH)
	a = m.M
	if AT < lx {
		j = cE
		k = N
		l = lx
		n = cH
		goto b
	}
	ly = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ly {
		goto a3
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = lz
	if lz != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
a3:
	lA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < lA {
		goto a4
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = lB
	if lB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a4:
	lC = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AU
	il = 0
	AV = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[32])))
	bL = Fn3292(m, AV, b+48, 1, il, il)
	a = m.M
	if bL == 0 {
		d = 1
		c = b
		e = 13
		goto a
	}
	lD = 13
	AW = m.G1
	lE = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[31])))
	cI = Fn3293(m, bL, lE)
	a = m.M
	if cI == 0 {
		dT = lD
		dU = bL
		dV = il
		goto p
	}
	lF = 0
	AX = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[1])))
	AZ = m.Env.PyDict_SetItem(m, AY, lE, cI)
	a = m.M
	if AZ < lF {
		j = lD
		k = bL
		l = lF
		n = cI
		goto b
	}
	lG = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < lG {
		goto a5
	}
	lH = lG + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = lH
	if lH != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
a5:
	lI = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < lI {
		goto a6
	}
	lJ = lI + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = lJ
	if lJ != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
a6:
	bf = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A0
	A1 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A1
	A2 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A2
	A3 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A3
	A4 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A4
	A5 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A5
	A6 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A6
	A7 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[19])))
	lK = 0
	cJ = Fn3292(m, A7, b+48, 7, lK, lK)
	a = m.M
	if cJ == 0 {
		d = 1
		c = b
		e = 14
		goto a
	}
	bM = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A8
	A9 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A9
	Ba = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ba
	Bb = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Bb
	Bc = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Bc
	Bd = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Bd
	Be = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Be
	im = 0
ei:
	lL = *(*int32)(unsafe.Add(a, uint32(b+48+im)))
	cK = Fn3293(m, cJ, lL)
	a = m.M
	if cK == 0 {
		goto a7
	}
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[1])))
	Bh = m.Env.PyDict_SetItem(m, Bg, lL, cK)
	a = m.M
	if Bh < 0 {
		goto a7
	}
	lM = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < lM {
		goto a8
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = lN
	if lN != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
a8:
	lO = im + 4
	if lO != 28 {
		im = lO
		goto ei
	}
	lP = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < lP {
		goto a9
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = lQ
	if lQ != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
a9:
	in = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bi
	Bj = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Bj
	io = 0
	Bk = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[42])))
	ae = Fn3292(m, Bk, b+48, 2, io, io)
	a = m.M
	if ae != 0 {
		goto ej
	}
	d = 1
	c = b
	e = 16
	goto a
ba:
	oP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < oP {
		goto bb
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = oQ
	if oQ != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bb:
	if oO == 0 {
		goto ek
	}
	iA = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DW
	DX = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[44])))
	DY = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[45])))
	bT = Fn3292(m, DX, b+48, 1, DY, 2)
	a = m.M
	if bT != 0 {
		goto el
	}
	d = 1
	c = b
	e = 45
	goto a
a7:
	iz = 0
	yh = 14
	yi = cJ
	yj = iz
	yk = iz
	yl = cK
	ym = iz
	goto aX
ej:
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[41])))
	gq = 16
	lT = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[40])))
	cL = Fn3293(m, ae, lT)
	a = m.M
	if cL == 0 {
		dT = gq
		dU = ae
		dV = io
		goto p
	}
	lU = 0
	Bl = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[1])))
	Bn = m.Env.PyDict_SetItem(m, Bm, lT, cL)
	a = m.M
	if Bn < lU {
		j = gq
		k = ae
		l = lU
		n = cL
		goto b
	}
	lV = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < lV {
		goto bc
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = lW
	if lW != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bc:
	cM = Fn3293(m, ae, lS)
	a = m.M
	if cM == 0 {
		o = gq
		p = ae
		goto c
	}
	lX = 0
	Bo = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[1])))
	Bq = m.Env.PyDict_SetItem(m, Bp, lS, cM)
	a = m.M
	if Bq < lX {
		j = gq
		k = ae
		l = lX
		n = cM
		goto b
	}
	lY = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < lY {
		goto bd
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = lZ
	if lZ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bd:
	l1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < l1 {
		goto be
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = l2
	if l2 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
be:
	gr = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Br
	Bs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Bs
	Bt = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Bt
	ip = 0
	Bu = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[49])))
	O = Fn3292(m, Bu, b+48, 3, ip, ip)
	a = m.M
	if O == 0 {
		d = 1
		c = b
		e = 17
		goto a
	}
	iq = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[48])))
	l4 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[47])))
	cN = 17
	l5 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[46])))
	cO = Fn3293(m, O, l5)
	a = m.M
	if cO == 0 {
		dT = cN
		dU = O
		dV = ip
		goto p
	}
	l6 = 0
	Bv = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(Bv)+uint32(_consts[1])))
	Bx = m.Env.PyDict_SetItem(m, Bw, l5, cO)
	a = m.M
	if Bx < l6 {
		j = cN
		k = O
		l = l6
		n = cO
		goto b
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < l7 {
		goto bf
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = l8
	if l8 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bf:
	cP = Fn3293(m, O, l4)
	a = m.M
	if cP == 0 {
		o = cN
		p = O
		goto c
	}
	l9 = 0
	By = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[1])))
	BA = m.Env.PyDict_SetItem(m, Bz, l4, cP)
	a = m.M
	if BA < l9 {
		j = cN
		k = O
		l = l9
		n = cP
		goto b
	}
	ma = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < ma {
		goto bg
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = mb
	if mb != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bg:
	cQ = Fn3293(m, O, l3)
	a = m.M
	if cQ == 0 {
		o = cN
		p = O
		goto c
	}
	mc = 0
	BB = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(BB)+uint32(_consts[1])))
	BD = m.Env.PyDict_SetItem(m, BC, l3, cQ)
	a = m.M
	if BD < mc {
		j = cN
		k = O
		l = mc
		n = cQ
		goto b
	}
	md = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < md {
		goto bh
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = me
	if me != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bh:
	mf = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < mf {
		goto bi
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = mg
	if mg != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bi:
	ir = m.G1
	Pi = *(*int64)(unsafe.Add(a, uint32(ir)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Pi
	BE = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[51])))
	mh = 2
	BF = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[52])))
	af = Fn3292(m, BE, b+48, mh, BF, mh)
	a = m.M
	if af == 0 {
		d = 1
		c = b
		e = 23
		goto a
	}
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[53])))
	gs = 23
	mk = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[50])))
	cR = Fn3293(m, af, mk)
	a = m.M
	if cR == 0 {
		o = gs
		p = af
		goto c
	}
	ml = 0
	BG = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[1])))
	BI = m.Env.PyDict_SetItem(m, BH, mk, cR)
	a = m.M
	if BI < ml {
		j = gs
		k = af
		l = ml
		n = cR
		goto b
	}
	mm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < mm {
		goto bj
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = mn
	if mn != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bj:
	cS = Fn3293(m, af, mj)
	a = m.M
	if cS == 0 {
		o = gs
		p = af
		goto c
	}
	mo = 0
	BJ = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[1])))
	BL = m.Env.PyDict_SetItem(m, BK, mj, cS)
	a = m.M
	if BL < mo {
		j = gs
		k = af
		l = mo
		n = cS
		goto b
	}
	mp = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < mp {
		goto bk
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = mq
	if mq != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bk:
	mr = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mr {
		goto bl
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ms
	if ms != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bl:
	is = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BM
	BN = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[55])))
	BO = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[56])))
	bN = Fn3292(m, BN, b+48, 1, BO, 2)
	a = m.M
	if bN == 0 {
		d = 1
		c = b
		e = 24
		goto a
	}
	mt = 24
	BP = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[54])))
	cT = Fn3293(m, bN, mu)
	a = m.M
	if cT == 0 {
		o = mt
		p = bN
		goto c
	}
	mv = 0
	BQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[1])))
	BS = m.Env.PyDict_SetItem(m, BR, mu, cT)
	a = m.M
	if BS < mv {
		j = mt
		k = bN
		l = mv
		n = cT
		goto b
	}
	mw = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < mw {
		goto bm
	}
	mx = mw + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = mx
	if mx != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bm:
	my = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < my {
		goto bn
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = mz
	if mz != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
bn:
	gt = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BT
	BU = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = BU
	BV = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[20])))
	mA = 2
	BW = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[59])))
	ag = Fn3292(m, BV, b+48, mA, BW, mA)
	a = m.M
	if ag == 0 {
		d = 1
		c = b
		e = 25
		goto a
	}
	mB = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[58])))
	gu = 25
	mD = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[57])))
	cU = Fn3293(m, ag, mD)
	a = m.M
	if cU == 0 {
		o = gu
		p = ag
		goto c
	}
	mE = 0
	BX = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[1])))
	BZ = m.Env.PyDict_SetItem(m, BY, mD, cU)
	a = m.M
	if BZ < mE {
		j = gu
		k = ag
		l = mE
		n = cU
		goto b
	}
	mF = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < mF {
		goto bo
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = mG
	if mG != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bo:
	cV = Fn3293(m, ag, mC)
	a = m.M
	if cV == 0 {
		o = gu
		p = ag
		goto c
	}
	mH = 0
	B0 = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[1])))
	B2 = m.Env.PyDict_SetItem(m, B1, mC, cV)
	a = m.M
	if B2 < mH {
		j = gu
		k = ag
		l = mH
		n = cV
		goto b
	}
	mI = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < mI {
		goto bp
	}
	mJ = mI + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = mJ
	if mJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bp:
	mK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mK {
		goto bq
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mL
	if mL != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bq:
	it = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B3
	B4 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[61])))
	mM = 1
	B5 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[62])))
	bO = Fn3292(m, B4, b+48, mM, B5, mM)
	a = m.M
	if bO == 0 {
		d = 1
		c = b
		e = 26
		goto a
	}
	mN = 26
	B6 = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[60])))
	cW = Fn3293(m, bO, mO)
	a = m.M
	if cW == 0 {
		o = mN
		p = bO
		goto c
	}
	mP = 0
	B7 = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[1])))
	B9 = m.Env.PyDict_SetItem(m, B8, mO, cW)
	a = m.M
	if B9 < mP {
		j = mN
		k = bO
		l = mP
		n = cW
		goto b
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < mQ {
		goto br
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = mR
	if mR != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
br:
	mS = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < mS {
		goto bs
	}
	mT = mS + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = mT
	if mT != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bs:
	cX = m.G1
	Ca = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ca
	Cb = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Cb
	Cc = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cc
	Cd = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Cd
	Ce = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[67])))
	Cf = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[68])))
	F = Fn3292(m, Ce, b+48, 4, Cf, 1)
	a = m.M
	if F == 0 {
		d = 1
		c = b
		e = 27
		goto a
	}
	gv = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[66])))
	mV = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[65])))
	mW = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[64])))
	bg = 27
	mX = *(*int32)(unsafe.Add(a, uint32(gv)+uint32(_consts[63])))
	cY = Fn3293(m, F, mX)
	a = m.M
	if cY == 0 {
		o = bg
		p = F
		goto c
	}
	mY = 0
	Cg = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[1])))
	Ci = m.Env.PyDict_SetItem(m, Ch, mX, cY)
	a = m.M
	if Ci < mY {
		j = bg
		k = F
		l = mY
		n = cY
		goto b
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < mZ {
		goto bt
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = m0
	if m0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bt:
	cZ = Fn3293(m, F, mW)
	a = m.M
	if cZ == 0 {
		o = bg
		p = F
		goto c
	}
	m1 = 0
	Cj = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[1])))
	Cl = m.Env.PyDict_SetItem(m, Ck, mW, cZ)
	a = m.M
	if Cl < m1 {
		j = bg
		k = F
		l = m1
		n = cZ
		goto b
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < m2 {
		goto bu
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = m3
	if m3 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bu:
	c0 = Fn3293(m, F, mV)
	a = m.M
	if c0 == 0 {
		o = bg
		p = F
		goto c
	}
	m4 = 0
	Cm = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[1])))
	Co = m.Env.PyDict_SetItem(m, Cn, mV, c0)
	a = m.M
	if Co < m4 {
		j = bg
		k = F
		l = m4
		n = c0
		goto b
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < m5 {
		goto bv
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = m6
	if m6 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bv:
	c1 = Fn3293(m, F, mU)
	a = m.M
	if c1 == 0 {
		o = bg
		p = F
		goto c
	}
	m7 = 0
	Cp = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(Cp)+uint32(_consts[1])))
	Cr = m.Env.PyDict_SetItem(m, Cq, mU, c1)
	a = m.M
	if Cr < m7 {
		j = bg
		k = F
		l = m7
		n = c1
		goto b
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < m8 {
		goto bw
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = m9
	if m9 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bw:
	na = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < na {
		goto bx
	}
	nb = na + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = nb
	if nb != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bx:
	c2 = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Cs
	Ct = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ct
	Pj = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Pj
	Cu = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Cu
	Cv = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[73])))
	Cw = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[74])))
	A = Fn3292(m, Cv, b+48, 5, Cw, 1)
	a = m.M
	if A == 0 {
		d = 1
		c = b
		e = 28
		goto a
	}
	ei = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[72])))
	nd = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[75])))
	ne = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[71])))
	nf = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[70])))
	ah = 28
	ng = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[69])))
	c3 = Fn3293(m, A, ng)
	a = m.M
	if c3 == 0 {
		o = ah
		p = A
		goto c
	}
	nh = 0
	Cx = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[1])))
	Cz = m.Env.PyDict_SetItem(m, Cy, ng, c3)
	a = m.M
	if Cz < nh {
		j = ah
		k = A
		l = nh
		n = c3
		goto b
	}
	ni = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ni {
		goto by
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = nj
	if nj != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
by:
	c4 = Fn3293(m, A, nf)
	a = m.M
	if c4 == 0 {
		o = ah
		p = A
		goto c
	}
	nk = 0
	CA = m.G1
	CB = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[1])))
	CC = m.Env.PyDict_SetItem(m, CB, nf, c4)
	a = m.M
	if CC < nk {
		j = ah
		k = A
		l = nk
		n = c4
		goto b
	}
	nl = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < nl {
		goto bz
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = nm
	if nm != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bz:
	c5 = Fn3293(m, A, ne)
	a = m.M
	if c5 == 0 {
		o = ah
		p = A
		goto c
	}
	nn = 0
	CD = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[1])))
	CF = m.Env.PyDict_SetItem(m, CE, ne, c5)
	a = m.M
	if CF < nn {
		j = ah
		k = A
		l = nn
		n = c5
		goto b
	}
	no = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < no {
		goto bA
	}
	np = no + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = np
	if np != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
bA:
	c6 = Fn3293(m, A, nd)
	a = m.M
	if c6 == 0 {
		o = ah
		p = A
		goto c
	}
	nq = 0
	CG = m.G1
	CH = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[1])))
	CI = m.Env.PyDict_SetItem(m, CH, nd, c6)
	a = m.M
	if CI < nq {
		j = ah
		k = A
		l = nq
		n = c6
		goto b
	}
	nr = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < nr {
		goto bB
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = ns
	if ns != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bB:
	c7 = Fn3293(m, A, nc)
	a = m.M
	if c7 == 0 {
		o = ah
		p = A
		goto c
	}
	nt = 0
	CJ = m.G1
	CK = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[1])))
	CL = m.Env.PyDict_SetItem(m, CK, nc, c7)
	a = m.M
	if CL < nt {
		j = ah
		k = A
		l = nt
		n = c7
		goto b
	}
	nu = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < nu {
		goto bC
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = nv
	if nv != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bC:
	nw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < nw {
		goto bD
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = nx
	if nx != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bD:
	gw = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CM
	CN = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = CN
	CO = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[78])))
	CP = *(*int32)(unsafe.Add(a, uint32(gw)+uint32(_consts[79])))
	ai = Fn3292(m, CO, b+48, 2, CP, 1)
	a = m.M
	if ai == 0 {
		d = 1
		c = b
		e = 35
		goto a
	}
	ny = m.G1
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[77])))
	gx = 35
	nA = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[76])))
	c8 = Fn3293(m, ai, nA)
	a = m.M
	if c8 == 0 {
		o = gx
		p = ai
		goto c
	}
	nB = 0
	CQ = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(CQ)+uint32(_consts[1])))
	CS = m.Env.PyDict_SetItem(m, CR, nA, c8)
	a = m.M
	if CS < nB {
		j = gx
		k = ai
		l = nB
		n = c8
		goto b
	}
	nC = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < nC {
		goto bE
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = nD
	if nD != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bE:
	c9 = Fn3293(m, ai, nz)
	a = m.M
	if c9 == 0 {
		o = gx
		p = ai
		goto c
	}
	nE = 0
	CT = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[1])))
	CV = m.Env.PyDict_SetItem(m, CU, nz, c9)
	a = m.M
	if CV < nE {
		j = gx
		k = ai
		l = nE
		n = c9
		goto b
	}
	nF = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < nF {
		goto bF
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = nG
	if nG != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bF:
	nH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < nH {
		goto bG
	}
	nI = nH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = nI
	if nI != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bG:
	gy = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CW
	CX = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = CX
	CY = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[82])))
	CZ = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[83])))
	aj = Fn3292(m, CY, b+48, 2, CZ, 1)
	a = m.M
	if aj == 0 {
		d = 1
		c = b
		e = 36
		goto a
	}
	nJ = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[81])))
	gz = 36
	nL = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[80])))
	da = Fn3293(m, aj, nL)
	a = m.M
	if da == 0 {
		o = gz
		p = aj
		goto c
	}
	nM = 0
	C0 = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(C0)+uint32(_consts[1])))
	C2 = m.Env.PyDict_SetItem(m, C1, nL, da)
	a = m.M
	if C2 < nM {
		j = gz
		k = aj
		l = nM
		n = da
		goto b
	}
	nN = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < nN {
		goto bH
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = nO
	if nO != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bH:
	db = Fn3293(m, aj, nK)
	a = m.M
	if db == 0 {
		o = gz
		p = aj
		goto c
	}
	nP = 0
	C3 = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[1])))
	C5 = m.Env.PyDict_SetItem(m, C4, nK, db)
	a = m.M
	if C5 < nP {
		j = gz
		k = aj
		l = nP
		n = db
		goto b
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < nQ {
		goto bI
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = nR
	if nR != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bI:
	nS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < nS {
		goto bJ
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = nT
	if nT != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bJ:
	iu = m.G1
	Pk = *(*int64)(unsafe.Add(a, uint32(iu)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Pk
	C6 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[85])))
	C7 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[86])))
	ak = Fn3292(m, C6, b+48, 2, C7, 1)
	a = m.M
	if ak == 0 {
		d = 1
		c = b
		e = 37
		goto a
	}
	nU = m.G1
	nV = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[87])))
	gA = 37
	nW = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[84])))
	dc = Fn3293(m, ak, nW)
	a = m.M
	if dc == 0 {
		o = gA
		p = ak
		goto c
	}
	nX = 0
	C8 = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[1])))
	Da = m.Env.PyDict_SetItem(m, C9, nW, dc)
	a = m.M
	if Da < nX {
		j = gA
		k = ak
		l = nX
		n = dc
		goto b
	}
	nY = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < nY {
		goto bK
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = nZ
	if nZ != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bK:
	dd = Fn3293(m, ak, nV)
	a = m.M
	if dd == 0 {
		o = gA
		p = ak
		goto c
	}
	n0 = 0
	Db = m.G1
	Dc = *(*int32)(unsafe.Add(a, uint32(Db)+uint32(_consts[1])))
	Dd = m.Env.PyDict_SetItem(m, Dc, nV, dd)
	a = m.M
	if Dd < n0 {
		j = gA
		k = ak
		l = n0
		n = dd
		goto b
	}
	n1 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < n1 {
		goto bL
	}
	n2 = n1 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = n2
	if n2 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bL:
	n3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < n3 {
		goto bM
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = n4
	if n4 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bM:
	iv = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = De
	Df = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[89])))
	n5 = 1
	Dg = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[90])))
	bP = Fn3292(m, Df, b+48, n5, Dg, n5)
	a = m.M
	if bP == 0 {
		d = 1
		c = b
		e = 38
		goto a
	}
	n6 = 38
	Dh = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[88])))
	de = Fn3293(m, bP, n7)
	a = m.M
	if de == 0 {
		o = n6
		p = bP
		goto c
	}
	n8 = 0
	Di = m.G1
	Dj = *(*int32)(unsafe.Add(a, uint32(Di)+uint32(_consts[1])))
	Dk = m.Env.PyDict_SetItem(m, Dj, n7, de)
	a = m.M
	if Dk < n8 {
		j = n6
		k = bP
		l = n8
		n = de
		goto b
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < n9 {
		goto bN
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = oa
	if oa != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bN:
	ob = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ob {
		goto bO
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = oc
	if oc != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bO:
	iw = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dl
	Dm = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[92])))
	od = 1
	Dn = *(*int32)(unsafe.Add(a, uint32(iw)+uint32(_consts[93])))
	bQ = Fn3292(m, Dm, b+48, od, Dn, od)
	a = m.M
	if bQ == 0 {
		d = 1
		c = b
		e = 39
		goto a
	}
	oe = 39
	Do = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[91])))
	df = Fn3293(m, bQ, of)
	a = m.M
	if df == 0 {
		o = oe
		p = bQ
		goto c
	}
	og = 0
	Dp = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[1])))
	Dr = m.Env.PyDict_SetItem(m, Dq, of, df)
	a = m.M
	if Dr < og {
		j = oe
		k = bQ
		l = og
		n = df
		goto b
	}
	oh = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < oh {
		goto bP
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = oi
	if oi != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bP:
	oj = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < oj {
		goto bQ
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ok
	if ok != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bQ:
	ix = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ds
	Dt = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[95])))
	ol = 1
	Du = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[96])))
	bR = Fn3292(m, Dt, b+48, ol, Du, ol)
	a = m.M
	if bR == 0 {
		d = 1
		c = b
		e = 40
		goto a
	}
	om = 40
	Dv = m.G1
	on = *(*int32)(unsafe.Add(a, uint32(Dv)+uint32(_consts[94])))
	dg = Fn3293(m, bR, on)
	a = m.M
	if dg == 0 {
		o = om
		p = bR
		goto c
	}
	oo = 0
	Dw = m.G1
	Dx = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[1])))
	Dy = m.Env.PyDict_SetItem(m, Dx, on, dg)
	a = m.M
	if Dy < oo {
		j = om
		k = bR
		l = oo
		n = dg
		goto b
	}
	op = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < op {
		goto bR
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = oq
	if oq != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bR:
	or = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < or {
		goto bS
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = os
	if os != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bS:
	iy = m.G1
	Dz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dz
	DA = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[98])))
	ot = 1
	DB = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[99])))
	bS = Fn3292(m, DA, b+48, ot, DB, ot)
	a = m.M
	if bS == 0 {
		d = 1
		c = b
		e = 41
		goto a
	}
	ou = 41
	DC = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[97])))
	dh = Fn3293(m, bS, ov)
	a = m.M
	if dh == 0 {
		o = ou
		p = bS
		goto c
	}
	ow = 0
	DD = m.G1
	DE = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[1])))
	DF = m.Env.PyDict_SetItem(m, DE, ov, dh)
	a = m.M
	if DF < ow {
		j = ou
		k = bS
		l = ow
		n = dh
		goto b
	}
	ox = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < ox {
		goto bT
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = oy
	if oy != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bT:
	oz = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < oz {
		goto bU
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = oA
	if oA != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bU:
	gB = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DG
	DH = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = DH
	DI = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[102])))
	DJ = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[103])))
	al = Fn3292(m, DI, b+48, 2, DJ, 1)
	a = m.M
	if al == 0 {
		d = 1
		c = b
		e = 42
		goto a
	}
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[101])))
	gC = 42
	oD = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[100])))
	di = Fn3293(m, al, oD)
	a = m.M
	if di == 0 {
		o = gC
		p = al
		goto c
	}
	oE = 0
	DK = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[1])))
	DM = m.Env.PyDict_SetItem(m, DL, oD, di)
	a = m.M
	if DM < oE {
		j = gC
		k = al
		l = oE
		n = di
		goto b
	}
	oF = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < oF {
		goto bV
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = oG
	if oG != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bV:
	dj = Fn3293(m, al, oC)
	a = m.M
	if dj == 0 {
		o = gC
		p = al
		goto c
	}
	oH = 0
	DN = m.G1
	DO = *(*int32)(unsafe.Add(a, uint32(DN)+uint32(_consts[1])))
	DP = m.Env.PyDict_SetItem(m, DO, oC, dj)
	a = m.M
	if DP < oH {
		j = gC
		k = al
		l = oH
		n = dj
		goto b
	}
	oI = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < oI {
		goto bW
	}
	oJ = oI + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = oJ
	if oJ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bW:
	oK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < oK {
		goto bX
	}
	oL = oK + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = oL
	if oL != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bX:
	DQ = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[33])))
	am = Fn3294(m, DR)
	a = m.M
	if am == 0 {
		d = 1
		c = b
		e = 44
		goto a
	}
	DS = m.G12
	if am == DS {
		goto bY
	}
	DT = m.G11
	if am == DT {
		goto bY
	}
	DU = m.G5
	if am != DU {
		goto em
	}
bY:
	DV = m.G12
	oO = base.B2i32(am == DV)
	goto ba
em:
	oM = 0
	oN = m.Env.PyObject_IsTrue(m, am)
	a = m.M
	if oM <= oN {
		oO = oN
		goto ba
	}
	aC = 44
	aD = am
	aE = oM
	goto g
t:
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[104])))
	iE = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[105])))
	EK = *(*int32)(unsafe.Add(a, uint32(iE)+4))
	pH = *(*int32)(unsafe.Add(a, uint32(EK)+72))
	if pH == 0 {
		goto en
	}
	EL = m.T0[pH].(func(*base.Module, int32, int32) int32)(m, iE, pG)
	a = m.M
	bX = EL
eo:
	if bX != 0 {
		goto ep
	}
	d = 1
	c = b
	e = 54
	goto a
bZ:
	m.Env.X_Py_Dealloc(m, pE)
	a = m.M
	goto t
ek:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	pw = 0
	EA = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[105])))
	dq = Fn3295(m, EB, b+52, -2147483648, pw)
	a = m.M
	if dq != 0 {
		goto eq
	}
	d = 1
	c = b
	e = 51
	goto a
el:
	oR = 45
	DZ = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(DZ)+uint32(_consts[43])))
	dk = Fn3293(m, bT, D0)
	a = m.M
	if dk == 0 {
		o = oR
		p = bT
		goto c
	}
	oS = 0
	oT = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[1])))
	D2 = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[106])))
	D3 = m.Env.PyDict_SetItem(m, D1, D2, dk)
	a = m.M
	if D3 < oS {
		j = oR
		k = bT
		l = oS
		n = dk
		goto b
	}
	oU = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < oU {
		goto b0
	}
	oV = oU + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = oV
	if oV != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
b0:
	oW = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < oW {
		goto b1
	}
	oX = oW + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = oX
	if oX != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
b1:
	gD = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D4
	D5 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D5
	D6 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[44])))
	oY = 2
	D7 = *(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[45])))
	an = Fn3292(m, D6, b+48, oY, D7, oY)
	a = m.M
	if an == 0 {
		d = 1
		c = b
		e = 46
		goto a
	}
	oZ = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[108])))
	gE = 46
	o1 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[107])))
	dl = Fn3293(m, an, o1)
	a = m.M
	if dl == 0 {
		o = gE
		p = an
		goto c
	}
	o2 = 0
	D8 = m.G1
	D9 = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[1])))
	Ea = m.Env.PyDict_SetItem(m, D9, o1, dl)
	a = m.M
	if Ea < o2 {
		j = gE
		k = an
		l = o2
		n = dl
		goto b
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < o3 {
		goto b2
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = o4
	if o4 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
b2:
	dm = Fn3293(m, an, o0)
	a = m.M
	if dm == 0 {
		o = gE
		p = an
		goto c
	}
	o5 = 0
	Eb = m.G1
	Ec = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[1])))
	Ed = m.Env.PyDict_SetItem(m, Ec, o0, dm)
	a = m.M
	if Ed < o5 {
		j = gE
		k = an
		l = o5
		n = dm
		goto b
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < o6 {
		goto b3
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = o7
	if o7 != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
b3:
	o8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < o8 {
		goto b4
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = o9
	if o9 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
b4:
	iB = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ee
	Ef = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[44])))
	Eg = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[45])))
	bU = Fn3292(m, Ef, b+48, 1, Eg, 2)
	a = m.M
	if bU == 0 {
		d = 1
		c = b
		e = 47
		goto a
	}
	pa = 47
	Eh = m.G1
	Ei = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[109])))
	dn = Fn3293(m, bU, Ei)
	a = m.M
	if dn == 0 {
		o = pa
		p = bU
		goto c
	}
	pb = 0
	pc = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[1])))
	Ek = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[110])))
	El = m.Env.PyDict_SetItem(m, Ej, Ek, dn)
	a = m.M
	if El < pb {
		j = pa
		k = bU
		l = pb
		n = dn
		goto b
	}
	pd = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < pd {
		goto b5
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = pe
	if pe != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
b5:
	pf = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < pf {
		goto b6
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = pg
	if pg != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
b6:
	iC = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Em
	En = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[112])))
	Eo = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[113])))
	bV = Fn3292(m, En, b+48, 1, Eo, 2)
	a = m.M
	if bV == 0 {
		d = 1
		c = b
		e = 48
		goto a
	}
	ph = 48
	Ep = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[111])))
	do = Fn3293(m, bV, pi)
	a = m.M
	if do == 0 {
		o = ph
		p = bV
		goto c
	}
	pj = 0
	Eq = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[1])))
	Es = m.Env.PyDict_SetItem(m, Er, pi, do)
	a = m.M
	if Es < pj {
		j = ph
		k = bV
		l = pj
		n = do
		goto b
	}
	pk = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < pk {
		goto b7
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = pl
	if pl != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
b7:
	pm = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < pm {
		goto b8
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = pn
	if pn != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
b8:
	iD = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Et
	Eu = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[73])))
	po = 1
	Ev = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[74])))
	bW = Fn3292(m, Eu, b+48, po, Ev, po)
	a = m.M
	if bW == 0 {
		d = 1
		c = b
		e = 49
		goto a
	}
	pp = 49
	Ew = m.G1
	pq = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[114])))
	dp = Fn3293(m, bW, pq)
	a = m.M
	if dp == 0 {
		o = pp
		p = bW
		goto c
	}
	pr = 0
	Ex = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[1])))
	Ez = m.Env.PyDict_SetItem(m, Ey, pq, dp)
	a = m.M
	if Ez < pr {
		j = pp
		k = bW
		l = pr
		n = dp
		goto b
	}
	ps = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < ps {
		goto b9
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = pt
	if pt != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
b9:
	pu = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < pu {
		goto t
	}
	pv = pu + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = pv
	if pv == 0 {
		pE = bW
		goto bZ
	}
	goto t
eq:
	px = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[1])))
	ED = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[106])))
	EE = m.Env.PyDict_SetItem(m, EC, ED, dq)
	a = m.M
	if !(0 <= EE) {
		aC = 51
		aD = dq
		aE = pw
		goto g
	}
	py = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < py {
		goto ca
	}
	pz = py + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = pz
	if pz != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
ca:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	pA = 0
	EF = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[105])))
	dr = Fn3295(m, EG, b+52, -2147483648, pA)
	a = m.M
	if dr == 0 {
		d = 1
		c = b
		e = 52
		goto a
	}
	pB = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[1])))
	EI = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[110])))
	EJ = m.Env.PyDict_SetItem(m, EH, EI, dr)
	a = m.M
	if !(0 <= EJ) {
		aC = 52
		aD = dr
		aE = pA
		goto g
	}
	pC = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < pC {
		goto t
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = pD
	if pD != 0 {
		goto t
	}
	pE = dr
	goto bZ
en:
	EM = m.Env.PyObject_GetAttr(m, iE, pG)
	a = m.M
	bX = EM
	goto eo
ep:
	ej = 0
	pI = m.G1
	EN = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[1])))
	EO = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[115])))
	EP = m.Env.PyDict_SetItem(m, EN, EO, bX)
	a = m.M
	if !(ej <= EP) {
		aC = 54
		aD = bX
		aE = ej
		goto g
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < pJ {
		goto cb
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = pK
	if pK != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cb:
	EQ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EQ
	B = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if B == 0 {
		d = 1
		c = b
		e = 57
		goto a
	}
	pL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pL {
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = pL + 1
er:
	gF = 57
	G = Fn3296(m, B)
	a = m.M
	if G == 0 {
		iF = 0
		s = gF
		r = B
		t = ej
		u = iF
		v = B
		w = iF
		x = iF
		goto d
	}
	pM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pM {
		goto cc
	}
	pN = pM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = pN
	if pN != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cc:
	P = Fn3297(m, G)
	a = m.M
	if P == 0 {
		iG = 0
		s = gF
		r = B
		t = ej
		u = iG
		v = iG
		w = iG
		x = G
		goto d
	}
	iH = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[116])))
	ER = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[117])))
	ES = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[118])))
	I = Fn3298(m, P, G, pO, pO, ER, ES)
	a = m.M
	if I == 0 {
		pP = 0
		s = gF
		r = B
		t = ej
		u = pP
		v = P
		w = pP
		x = G
		goto d
	}
	if G == B {
		goto es
	}
	ET = m.G1
	EU = m.Env.PyDict_SetItemString(m, I, ET+79956, B)
	a = m.M
	if EU < 0 {
		pT = gF
		pU = B
		goto cd
	}
es:
	pQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < pQ {
		goto ce
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = pR
	if pR != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ce:
	pS = 0
	ao = m.Env.PyList_New(m, pS)
	a = m.M
	if ao != 0 {
		goto et
	}
	a2 = 57
	a3 = I
	a4 = P
	a5 = pS
	a6 = G
j:
	dN = a2
	dO = 0
	dP = a3
	dQ = a4
	dR = a5
	dS = a6
u:
	a7 = dN
	a8 = dO
	a9 = dP
	ba = dQ
	bb = dR
	bc = dS
	bd = 0
k:
	bA = a7
	bB = a8
	bC = a9
	bD = ba
	bE = bb
	bF = bc
	bG = bd
	bH = 0
m:
	hz = bA
	hA = bB
	hB = bC
	hC = bD
	hD = bE
	hE = bF
	hF = bG
	hG = bH
	hH = 0
S:
	ye = 0
	jp = hz
	jq = hA
	jr = hB
	js = hC
	jt = hD
	ju = hE
	jv = hF
	jw = hG
	jx = ye
	jy = hH
	jz = ye
cf:
	yf = 0
	dW = jp
	dX = jq
	dY = jr
	bI = js
	dZ = jt
	d0 = ju
	d1 = jv
	d2 = jw
	d3 = jx
	d4 = jy
	d5 = jz
	d6 = yf
	d7 = yf
	goto s
eu:
	pW = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[119])))
	EW = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[120])))
	EX = m.Env.PyDict_SetItem(m, ap, EV, EW)
	a = m.M
	if EX < 0 {
		goto z
	}
	pX = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[121])))
	EZ = *(*int32)(unsafe.Add(a, uint32(pX)+uint32(_consts[122])))
	E0 = m.Env.PyDict_SetItem(m, ap, EY, EZ)
	a = m.M
	if E0 < 0 {
		goto z
	}
	pY = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[123])))
	E2 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[124])))
	E3 = m.Env.PyDict_SetItem(m, ap, E1, E2)
	a = m.M
	if E3 < 0 {
		goto z
	}
	ek = m.G1
	iJ = 0
	E4 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[125])))
	E5 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[117])))
	E6 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[1])))
	E7 = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[126])))
	aq = Fn3299(m, ek+688896, iJ, E4, iJ, E5, E6, E7)
	a = m.M
	if aq == iJ {
		goto z
	}
	E8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	E9 = m.Env.PyList_Append(m, ao, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+76)) = ap
	el = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < el {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = el + 1
	if el == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = el
	if el != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
T:
	Fa = *(*int32)(unsafe.Add(a, uint32(I)+4))
	Fb = m.G10
	Fc = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[127])))
	if Fa != Fb {
		goto ev
	}
	Fd = m.Env.PyDict_SetItem(m, I, pZ, aq)
	a = m.M
	p0 = Fd
ew:
	if 0 <= p0 {
		goto ex
	}
	s = iI
	r = ao
	t = aq
	u = I
	v = P
	w = 0
	x = G
	goto d
cd:
	pV = 0
	s = pT
	r = pU
	t = pV
	u = I
	v = P
	w = pV
	x = G
	goto d
et:
	iI = 62
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap != 0 {
		goto eu
	}
	pT = iI
	pU = ao
	goto cd
z:
	s = iI
	r = ao
	t = 0
	u = I
	v = P
	w = ap
	x = G
	goto d
ev:
	Fe = m.Env.PyObject_SetItem(m, I, pZ, aq)
	a = m.M
	p0 = Fe
	goto ew
ex:
	p1 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < p1 {
		goto cg
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = p2
	if p2 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
cg:
	Ff = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[116])))
	bh = Fn3300(m, P, Fg, G, I)
	a = m.M
	if bh == 0 {
		p3 = 0
		s = 57
		r = ao
		t = p3
		u = I
		v = P
		w = p3
		x = G
		goto d
	}
	Fh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bh)
	a = m.M
	Fn3301(m, ao, bh)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < p4 {
		goto ch
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = p5
	if p5 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ch:
	p6 = 0
	p7 = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[1])))
	Fj = *(*int32)(unsafe.Add(a, uint32(p7)+uint32(_consts[116])))
	Fk = m.Env.PyDict_SetItem(m, Fi, Fj, bh)
	a = m.M
	if !(p6 <= Fk) {
		dN = 57
		dO = bh
		dP = I
		dQ = P
		dR = p6
		dS = G
		goto u
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < p8 {
		goto ci
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = p9
	if p9 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ci:
	qa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < qa {
		goto cj
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = qb
	if qb != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cj:
	qc = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < qc {
		goto ck
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = qd
	if qd != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ck:
	qe = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qe {
		goto cl
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qf
	if qf != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
cl:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		d = 1
		c = b
		e = 73
		goto a
	}
	qg = 0
	Fl = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[128])))
	Fn = m.G11
	Fo = m.Env.PyDict_SetItem(m, Y, Fm, Fn)
	a = m.M
	if Fo < qg {
		goto cm
	}
	Z = m.Env.PyDict_New(m)
	a = m.M
	if Z == 0 {
		goto cm
	}
	qh = 0
	qi = 73
	qj = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[128])))
	Fq = *(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[129])))
	Fr = m.Env.PyDict_SetItem(m, Z, Fp, Fq)
	a = m.M
	if Fr < qh {
		yd = qh
		goto cn
	}
	qk = 0
	ql = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[123])))
	Ft = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[34])))
	Fu = m.Env.PyDict_SetItem(m, Z, Fs, Ft)
	a = m.M
	if Fu < qk {
		yd = qk
		goto cn
	}
	iK = 0
	em = m.G1
	Fv = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[130])))
	Fw = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[117])))
	Fx = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[1])))
	Fy = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[131])))
	aF = Fn3299(m, em+688912, iK, Fv, iK, Fw, Fx, Fy)
	a = m.M
	if aF != 0 {
		goto ey
	}
	iL = 0
	a7 = qi
	a8 = iL
	a9 = iL
	ba = Z
	bb = iL
	bc = Y
	bd = iK
	goto k
cm:
	a1 = 0
	fq = 73
	fr = qg
	fs = a1
	ft = a1
	fu = a1
	fv = a1
	fw = a1
	fx = a1
	fy = a1
	fz = a1
	fA = Y
	fB = a1
	goto aO
cn:
	a2 = qi
	a3 = yd
	a4 = Z
	a5 = 0
	a6 = Y
	goto j
ey:
	Fz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+68)) = Y
	qm = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qm {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = qm + 1
ez:
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = Z
	qn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qn {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = qn + 1
eA:
	qo = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < qo {
		goto co
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = qp
	if qp != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
co:
	qq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < qq {
		goto cp
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = qr
	if qr != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cp:
	qs = 0
	qt = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[1])))
	FB = *(*int32)(unsafe.Add(a, uint32(qt)+uint32(_consts[130])))
	FC = m.Env.PyDict_SetItem(m, FA, FB, aF)
	a = m.M
	if qs <= FC {
		goto eB
	}
	aY = 73
	aZ = aF
	a0 = qs
l:
	x9 = aY
	ya = 0
	yb = aZ
	yc = a0
eC:
	hu = x9
	hv = ya
	hw = yb
	hx = yc
	hy = 0
U:
	dH = hu
	dI = 0
	dJ = hv
	dK = hw
	dL = hx
	dM = hy
v:
	fp = 0
	fP = T
	fQ = b
	fR = dH
	fS = fp
	fT = dI
	fU = dJ
	fV = fp
	fW = fp
	fX = fp
	fY = fp
	fZ = dK
	f0 = dL
	f1 = dM
	goto aP
eB:
	qu = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < qu {
		goto cq
	}
	qv = qu + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = qv
	if qv != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cq:
	qw = 84
	FD = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[38])))
	en = Fn3294(m, FE)
	a = m.M
	if en == 0 {
		d = 1
		c = b
		e = qw
		goto a
	}
	qx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qx
	FF = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = FG
	ds = Fn3295(m, en, b+52, -2147483647, qx)
	a = m.M
	qy = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < qy {
		goto cr
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = qz
	if qz != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
cr:
	if ds == 0 {
		d = 1
		c = b
		e = qw
		goto a
	}
	iM = 0
	qA = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[1])))
	FI = *(*int32)(unsafe.Add(a, uint32(qA)+uint32(_consts[132])))
	FJ = m.Env.PyDict_SetItem(m, FH, FI, ds)
	a = m.M
	if !(iM <= FJ) {
		aY = 84
		aZ = ds
		a0 = iM
		goto l
	}
	qB = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < qB {
		goto cs
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = qC
	if qC != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
cs:
	FK = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(FK)+uint32(_consts[22])))
	dt = Fn3294(m, FL)
	a = m.M
	if dt == 0 {
		d = 1
		c = b
		e = 88
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dt
	C = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if C == 0 {
		aY = 88
		aZ = dt
		a0 = iM
		goto l
	}
	qD = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < qD {
		goto ct
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = qE
	if qE != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
ct:
	qF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < qF {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = qF + 1
eD:
	h = Fn3296(m, C)
	a = m.M
	if h == 0 {
		aG = 0
		fq = 88
		fr = aG
		fs = aG
		ft = aG
		fu = aG
		fv = aG
		fw = aG
		fx = aG
		fy = C
		fz = aG
		fA = C
		fB = aG
		goto aO
	}
	qG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < qG {
		goto cu
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = qH
	if qH != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cu:
	g = Fn3297(m, h)
	a = m.M
	if g != 0 {
		goto eE
	}
	gG = 0
	ho = gG
	hp = gG
	hq = gG
	hr = C
	hs = gG
V:
	xW = ho
	xX = hp
	xY = hq
	xZ = hr
	x0 = hs
	x1 = 0
eF:
	x2 = xW
	x3 = xX
	x4 = xY
	x5 = xZ
	x6 = x0
	x7 = x1
	x8 = 0
eG:
	ht = 0
	dW = 88
	dX = x2
	dY = x3
	bI = h
	dZ = x4
	d0 = x5
	d1 = x6
	d2 = x7
	d3 = ht
	d4 = x8
	d5 = ht
	d6 = ht
	d7 = ht
	goto s
eE:
	qI = 0
	qJ = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[133])))
	FM = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[117])))
	f = Fn3298(m, g, h, qK, qK, FM, qI)
	a = m.M
	if f == 0 {
		qL = 0
		ho = qL
		hp = g
		hq = qL
		hr = C
		hs = qI
		goto V
	}
	if h == C {
		goto eH
	}
	qM = 0
	FN = m.G1
	FO = m.Env.PyDict_SetItemString(m, f, FN+79956, C)
	a = m.M
	if !(qM <= FO) {
		ho = f
		hp = g
		hq = 0
		hr = C
		hs = qM
		goto V
	}
eH:
	qN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < qN {
		goto cv
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = qO
	if qO != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
cv:
	iN = 0
	i = m.Env.PyList_New(m, iN)
	a = m.M
	if i == 0 {
		qP = 0
		ho = f
		hp = g
		hq = iN
		hr = qP
		hs = qP
		goto V
	}
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		dN = 89
		dO = f
		dP = g
		dQ = h
		dR = iN
		dS = i
		goto u
	}
	aH = 89
	qQ = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[134])))
	FQ = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[120])))
	FR = m.Env.PyDict_SetItem(m, z, FP, FQ)
	a = m.M
	if !(0 <= FR) {
		s = aH
		r = z
		t = f
		u = g
		v = h
		w = 0
		x = i
		goto d
	}
	qR = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[135])))
	FT = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[136])))
	FU = m.Env.PyDict_SetItem(m, z, FS, FT)
	a = m.M
	if !(0 <= FU) {
		s = aH
		r = z
		t = f
		u = g
		v = h
		w = 0
		x = i
		goto d
	}
	qS = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[137])))
	FW = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[138])))
	FX = m.Env.PyDict_SetItem(m, z, FV, FW)
	a = m.M
	if !(0 <= FX) {
		s = aH
		r = z
		t = f
		u = g
		v = h
		w = 0
		x = i
		goto d
	}
	qT = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[139])))
	FZ = *(*int32)(unsafe.Add(a, uint32(qT)+uint32(_consts[140])))
	F0 = m.Env.PyDict_SetItem(m, z, FY, FZ)
	a = m.M
	if !(0 <= F0) {
		s = aH
		r = z
		t = f
		u = g
		v = h
		w = 0
		x = i
		goto d
	}
	qU = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[141])))
	F2 = *(*int32)(unsafe.Add(a, uint32(qU)+uint32(_consts[142])))
	F3 = m.Env.PyDict_SetItem(m, z, F1, F2)
	a = m.M
	if !(0 <= F3) {
		s = aH
		r = z
		t = f
		u = g
		v = h
		w = 0
		x = i
		goto d
	}
	qV = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[143])))
	F5 = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[144])))
	F6 = m.Env.PyDict_SetItem(m, z, F4, F5)
	a = m.M
	if !(0 <= F6) {
		s = aH
		r = z
		t = f
		u = g
		v = h
		w = 0
		x = i
		goto d
	}
	qW = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[145])))
	F8 = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[34])))
	F9 = m.Env.PyDict_SetItem(m, z, F7, F8)
	a = m.M
	if !(0 <= F9) {
		s = aH
		r = z
		t = f
		u = g
		v = h
		w = 0
		x = i
		goto d
	}
	qX = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[123])))
	Gb = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[146])))
	Gc = m.Env.PyDict_SetItem(m, z, Ga, Gb)
	a = m.M
	if !(0 <= Gc) {
		s = aH
		r = z
		t = f
		u = g
		v = h
		w = 0
		x = i
		goto d
	}
	eo = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[147])))
	Ge = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[117])))
	Gf = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[1])))
	Gg = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[148])))
	ar = Fn3299(m, eo+688928, 1, Gd, 0, Ge, Gf, Gg)
	a = m.M
	if ar == 0 {
		s = aH
		r = z
		t = f
		u = g
		v = h
		w = 0
		x = i
		goto d
	}
	Gh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	Gi = m.Env.PyList_Append(m, i, ar)
	a = m.M
	Gj = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(ar)+64)) = iO
	qY = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < qY {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(iO))) = qY + 1
eI:
	*(*int32)(unsafe.Add(a, uint32(ar)+76)) = z
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ep {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ep + 1
	if ep == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ep
	if ep != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
W:
	qZ = 0
	Gk = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[150])))
	Gm = Fn3302(m, f, Gl, ar)
	a = m.M
	if !(qZ <= Gm) {
		a7 = 89
		a8 = f
		a9 = g
		ba = h
		bb = ar
		bc = i
		bd = qZ
		goto k
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < q0 {
		goto cw
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = q1
	if q1 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cw:
	q2 = 279
	gH = 0
	Gn = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(Gn)+uint32(_consts[33])))
	as = Fn3294(m, Go)
	a = m.M
	if as == gH {
		jn = q2
		jo = gH
		goto X
	}
	Gp = m.G12
	if as == Gp {
		goto cx
	}
	Gq = m.G11
	if as == Gq {
		goto cx
	}
	Gr = m.G5
	if as != Gr {
		goto eJ
	}
cx:
	Gs = m.G12
	q5 = base.B2i32(as == Gs)
eK:
	q6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < q6 {
		goto cy
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = q7
	if q7 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cy:
	if q5 != 0 {
		goto A
	}
	q8 = 282
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		jn = q8
		jo = gH
		goto X
	}
	q9 = 0
	ra = m.G1
	Gt = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[151])))
	Gu = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[120])))
	Gv = m.Env.PyDict_SetItem(m, aI, Gt, Gu)
	a = m.M
	if Gv < q9 {
		jm = q9
		goto Y
	}
	rb = 0
	rc = m.G1
	Gw = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[123])))
	Gx = *(*int32)(unsafe.Add(a, uint32(rc)+uint32(_consts[34])))
	Gy = m.Env.PyDict_SetItem(m, aI, Gw, Gx)
	a = m.M
	if Gy < rb {
		jm = rb
		goto Y
	}
	gI = 0
	eq = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[152])))
	GA = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[117])))
	GB = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[1])))
	GC = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[153])))
	aJ = Fn3299(m, eq+688944, gI, Gz, gI, GA, GB, GC)
	a = m.M
	if aJ == gI {
		jm = gI
		goto Y
	}
	GD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = aI
	er = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < er {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = er + 1
	if er == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Z:
	GE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	GF = m.G10
	GG = m.G1
	rd = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[154])))
	if GE != GF {
		goto eL
	}
	GH = m.Env.PyDict_SetItem(m, f, rd, aJ)
	a = m.M
	re = GH
eM:
	rf = 0
	if rf <= re {
		goto eN
	}
	s = 282
	r = aJ
	t = f
	u = g
	v = h
	w = rf
	x = i
	goto d
X:
	a7 = jn
	a8 = f
	a9 = g
	ba = h
	bb = 0
	bc = i
	bd = jo
	goto k
eJ:
	q3 = 0
	q4 = m.Env.PyObject_IsTrue(m, as)
	a = m.M
	if q3 <= q4 {
		q5 = q4
		goto eK
	}
	bA = q2
	bB = f
	bC = g
	bD = h
	bE = as
	bF = i
	bG = 0
	bH = q3
	goto m
Y:
	bA = q8
	bB = f
	bC = g
	bD = h
	bE = aI
	bF = i
	bG = 0
	bH = jm
	goto m
A:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q != 0 {
		goto eO
	}
	a7 = 289
	a8 = f
	a9 = g
	ba = h
	bb = 0
	bc = i
	bd = gH
	goto k
eL:
	GI = m.Env.PyObject_SetItem(m, f, rd, aJ)
	a = m.M
	re = GI
	goto eM
eN:
	rg = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < rg {
		goto A
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = rh
	if rh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	goto A
eO:
	gJ = 289
	ri = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[155])))
	GK = *(*int32)(unsafe.Add(a, uint32(ri)+uint32(_consts[34])))
	GL = m.Env.PyDict_SetItem(m, Q, GJ, GK)
	a = m.M
	if !(0 <= GL) {
		s = gJ
		r = Q
		t = f
		u = g
		v = h
		w = 0
		x = i
		goto d
	}
	rj = m.G1
	GM = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[145])))
	GN = *(*int32)(unsafe.Add(a, uint32(rj)+uint32(_consts[34])))
	GO = m.Env.PyDict_SetItem(m, Q, GM, GN)
	a = m.M
	if !(0 <= GO) {
		s = gJ
		r = Q
		t = f
		u = g
		v = h
		w = 0
		x = i
		goto d
	}
	rk = m.G1
	GP = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[123])))
	GQ = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[156])))
	GR = m.Env.PyDict_SetItem(m, Q, GP, GQ)
	a = m.M
	if !(0 <= GR) {
		s = gJ
		r = Q
		t = f
		u = g
		v = h
		w = 0
		x = i
		goto d
	}
	es = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[157])))
	GT = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[117])))
	GU = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[1])))
	GV = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[158])))
	bi = Fn3299(m, es+688960, 2, GS, 0, GT, GU, GV)
	a = m.M
	if bi == 0 {
		s = gJ
		r = Q
		t = f
		u = g
		v = h
		w = 0
		x = i
		goto d
	}
	GW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+76)) = Q
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < et {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = et + 1
	if et == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = et
	if et != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aa:
	bY = Fn3303(m, bi)
	a = m.M
	if bY == 0 {
		dN = 289
		dO = f
		dP = g
		dQ = h
		dR = bi
		dS = i
		goto u
	}
	rl = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < rl {
		goto cz
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = rm
	if rm != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cz:
	GX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	GY = m.G10
	GZ = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[159])))
	if GX != GY {
		goto eP
	}
	G2 = m.Env.PyDict_SetItem(m, f, rn, bY)
	a = m.M
	ro = G2
eQ:
	rp = 0
	if rp <= ro {
		goto eR
	}
	s = 289
	r = bY
	t = f
	u = g
	v = h
	w = rp
	x = i
	goto d
eP:
	G4 = m.Env.PyObject_SetItem(m, f, rn, bY)
	a = m.M
	ro = G4
	goto eQ
eR:
	rq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < rq {
		goto cA
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = rr
	if rr != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cA:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		dN = 297
		dO = f
		dP = g
		dQ = h
		dR = 0
		dS = i
		goto u
	}
	iP = 297
	rs = m.G1
	G9 = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[160])))
	Ha = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[161])))
	Hb = m.Env.PyDict_SetItem(m, aa, G9, Ha)
	a = m.M
	if !(0 <= Hb) {
		s = iP
		r = aa
		t = f
		u = g
		v = h
		w = 0
		x = i
		goto d
	}
	rt = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[123])))
	Hd = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[161])))
	He = m.Env.PyDict_SetItem(m, aa, Hc, Hd)
	a = m.M
	if !(0 <= He) {
		s = iP
		r = aa
		t = f
		u = g
		v = h
		w = 0
		x = i
		goto d
	}
	eu = m.G1
	ru = 0
	Hf = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[162])))
	Hg = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[117])))
	Hh = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[1])))
	Hi = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[163])))
	at = Fn3299(m, eu+688976, ru, Hf, ru, Hg, Hh, Hi)
	a = m.M
	if at == 0 {
		s = iP
		r = aa
		t = f
		u = g
		v = h
		w = 0
		x = i
		goto d
	}
	Hj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	Hk = m.Env.PyList_Append(m, i, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+76)) = aa
	ev = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ev {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ev + 1
	if ev == 1073741823 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ev
	if ev != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
ab:
	Hl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Hm = m.G10
	Hn = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(Hn)+uint32(_consts[164])))
	if Hl != Hm {
		goto eS
	}
	Ho = m.Env.PyDict_SetItem(m, f, rv, at)
	a = m.M
	rw = Ho
eT:
	rx = 0
	if rx <= rw {
		goto eU
	}
	a7 = 297
	a8 = f
	a9 = g
	ba = h
	bb = at
	bc = i
	bd = rx
	goto k
eS:
	Hp = m.Env.PyObject_SetItem(m, f, rv, at)
	a = m.M
	rw = Hp
	goto eT
eU:
	ry = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ry {
		goto cB
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = rz
	if rz != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cB:
	Hq = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[165])))
	Hr = m.G8
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+4))
	rB = *(*int32)(unsafe.Add(a, uint32(Hs)+72))
	if rB == 0 {
		goto eV
	}
	Ht = m.G8
	Hu = m.T0[rB].(func(*base.Module, int32, int32) int32)(m, Ht, rA)
	a = m.M
	bj = Hu
eW:
	rC = 305
	if bj == 0 {
		ci = rC
		goto n
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Hy = m.G10
	Hz = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(Hz)+uint32(_consts[165])))
	if Hx != Hy {
		goto eX
	}
	HA = m.Env.PyDict_SetItem(m, f, rD, bj)
	a = m.M
	rE = HA
eY:
	rF = 0
	if rF <= rE {
		goto eZ
	}
	a7 = rC
	a8 = f
	a9 = g
	ba = h
	bb = bj
	bc = i
	bd = rF
	goto k
eV:
	Hv = m.G8
	Hw = m.Env.PyObject_GetAttr(m, Hv, rA)
	a = m.M
	bj = Hw
	goto eW
n:
	dN = ci
	dO = f
	dP = g
	dQ = h
	dR = 0
	dS = i
	goto u
eX:
	HB = m.Env.PyObject_SetItem(m, f, rD, bj)
	a = m.M
	rE = HB
	goto eY
eZ:
	rG = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < rG {
		goto cC
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = rH
	if rH != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
cC:
	HC = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(HC)+uint32(_consts[166])))
	HD = m.G8
	HE = *(*int32)(unsafe.Add(a, uint32(HD)+4))
	rJ = *(*int32)(unsafe.Add(a, uint32(HE)+72))
	if rJ == 0 {
		goto e0
	}
	HF = m.G8
	HG = m.T0[rJ].(func(*base.Module, int32, int32) int32)(m, HF, rI)
	a = m.M
	bk = HG
e1:
	rK = 306
	if bk == 0 {
		ci = rK
		goto n
	}
	HJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	HK = m.G10
	HL = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[166])))
	if HJ != HK {
		goto e2
	}
	HM = m.Env.PyDict_SetItem(m, f, rL, bk)
	a = m.M
	rM = HM
e3:
	rN = 0
	if rN <= rM {
		goto e4
	}
	a7 = rK
	a8 = f
	a9 = g
	ba = h
	bb = bk
	bc = i
	bd = rN
	goto k
e0:
	HH = m.G8
	HI = m.Env.PyObject_GetAttr(m, HH, rI)
	a = m.M
	bk = HI
	goto e1
e2:
	HN = m.Env.PyObject_SetItem(m, f, rL, bk)
	a = m.M
	rM = HN
	goto e3
e4:
	rO = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < rO {
		goto cD
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = rP
	if rP != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cD:
	gK = 308
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		ci = gK
		goto n
	}
	rQ = 0
	rR = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[135])))
	HP = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[136])))
	HQ = m.Env.PyDict_SetItem(m, aK, HO, HP)
	a = m.M
	if HQ < rQ {
		jl = rQ
		goto ac
	}
	rS = 0
	rT = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[123])))
	HS = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[167])))
	HT = m.Env.PyDict_SetItem(m, aK, HR, HS)
	a = m.M
	if HT < rS {
		jl = rS
		goto ac
	}
	iQ = 0
	ew = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[168])))
	HV = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[117])))
	HW = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[1])))
	HX = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[169])))
	bZ = Fn3299(m, ew+688992, 1, HU, iQ, HV, HW, HX)
	a = m.M
	if bZ == iQ {
		jl = iQ
		goto ac
	}
	HY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = aK
	ex = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ex {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ex + 1
	if ex == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ex
	if ex != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ad:
	iR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iR
	HZ = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	b0 = Fn3295(m, H0, b+52, -2147483647, iR)
	a = m.M
	rU = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < rU {
		goto cE
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = rV
	if rV != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cE:
	if b0 == 0 {
		jn = gK
		jo = iR
		goto X
	}
	H1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H2 = m.G10
	H3 = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[171])))
	if H1 != H2 {
		goto e5
	}
	H4 = m.Env.PyDict_SetItem(m, f, rW, b0)
	a = m.M
	rX = H4
e6:
	rY = 0
	if rY <= rX {
		goto e7
	}
	a7 = gK
	a8 = f
	a9 = g
	ba = h
	bb = b0
	bc = i
	bd = rY
	goto k
ac:
	bA = gK
	bB = f
	bC = g
	bD = h
	bE = 0
	bF = i
	bG = aK
	bH = jl
	goto m
e5:
	H5 = m.Env.PyObject_SetItem(m, f, rW, b0)
	a = m.M
	rX = H5
	goto e6
e7:
	rZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < rZ {
		goto cF
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = r0
	if r0 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cF:
	iS = 324
	H6 = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[48])))
	du = Fn3294(m, H7)
	a = m.M
	if du == 0 {
		ci = iS
		goto n
	}
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iT
	H8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H8
	r1 = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H9
	b1 = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[173])))
	if b1 == iT {
		r7 = du
		goto e8
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < r2 {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = r2 + 1
e9:
	b2 = m.Env.PyObject_Vectorcall(m, du, b+52, int32(-2147483647), b1)
	a = m.M
	r3 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < r3 {
		goto cG
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = r4
	if r4 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cG:
	r5 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < r5 {
		goto cH
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = r6
	if r6 != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
cH:
	if b2 != 0 {
		goto fa
	}
	r7 = 0
e8:
	iU = 0
	sF = iS
	sG = iT
	sH = iU
	sI = iU
	sJ = r7
	sK = iU
fb:
	jp = sF
	jq = f
	jr = g
	js = h
	jt = sG
	ju = i
	jv = sH
	jw = sI
	jx = sJ
	jy = sK
	jz = 0
	goto cf
cI:
	xV = 0
	dW = 323
	dX = f
	dY = g
	bI = h
	dZ = xP
	d0 = i
	d1 = xQ
	d2 = xR
	d3 = xS
	d4 = xT
	d5 = xU
	d6 = xV
	d7 = xV
	goto s
cJ:
	jk = 0
	xP = jk
	xQ = xO
	xR = jk
	xS = bl
	xT = b2
	xU = jk
	goto cI
cK:
	xN = 0
	xP = xJ
	xQ = xK
	xR = xL
	xS = xN
	xT = xM
	xU = xN
	goto cI
cL:
	xJ = xG
	xK = xH
	xL = xI
	xM = 0
	goto cK
w:
	xF = 0
	hz = fm
	hA = f
	hB = g
	hC = h
	hD = xF
	hE = i
	hF = xF
	hG = fn
	hH = fo
	goto S
cM:
	bA = iY
	bB = f
	bC = g
	bD = h
	bE = bm
	bF = i
	bG = 0
	bH = xE
	goto m
fc:
	I1 = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[130])))
	dw = Fn3294(m, I2)
	a = m.M
	if dw != 0 {
		goto fd
	}
	jp = b7
	jq = f
	jr = g
	js = h
	jt = 0
	ju = i
	jv = av
	jw = dv
	jx = bn
	jy = J
	jz = b8
	goto cf
fa:
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		iV = 0
		xJ = iV
		xK = iV
		xL = iV
		xM = b2
		goto cK
	}
	r8 = 0
	r9 = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[123])))
	Ib = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[174])))
	Ic = m.Env.PyDict_SetItem(m, bl, Ia, Ib)
	a = m.M
	if Ic < r8 {
		xO = r8
		goto cJ
	}
	gL = 0
	ey = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[175])))
	Ie = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[117])))
	If = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[1])))
	Ig = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[176])))
	b3 = Fn3299(m, ey+689008, gL, Id, gL, Ie, If, Ig)
	a = m.M
	if b3 == gL {
		xO = gL
		goto cJ
	}
	Ih = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = bl
	ez = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ez {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ez + 1
	if ez == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = ez
	if ez != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
ae:
	sa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sa
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b3
	eA = Fn3295(m, b2, b+52, -2147483647, sa)
	a = m.M
	sb = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < sb {
		goto cN
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = sc
	if sc != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cN:
	sd = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < sd {
		goto cO
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = se
	if se != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cO:
	if eA == 0 {
		ci = iS
		goto n
	}
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iW
	Ii = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	b4 = Fn3295(m, Ij, b+52, -2147483647, iW)
	a = m.M
	sf = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < sf {
		goto cP
	}
	sg = sf + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = sg
	if sg != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
cP:
	if b4 == 0 {
		sh = 0
		xG = sh
		xH = iW
		xI = sh
		goto cL
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Il = m.G10
	Im = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[178])))
	if Ik != Il {
		goto fe
	}
	In = m.Env.PyDict_SetItem(m, f, si, b4)
	a = m.M
	sj = In
ff:
	sk = 0
	if sk <= sj {
		goto fg
	}
	xG = b4
	xH = 0
	xI = sk
	goto cL
fe:
	Io = m.Env.PyObject_SetItem(m, f, si, b4)
	a = m.M
	sj = Io
	goto ff
fg:
	sl = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < sl {
		goto cQ
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = sm
	if sm != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cQ:
	eB = 335
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		ci = eB
		goto n
	}
	sn = 0
	so = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[123])))
	Iq = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[142])))
	Ir = m.Env.PyDict_SetItem(m, aL, Ip, Iq)
	a = m.M
	if Ir < sn {
		fm = eB
		fn = aL
		fo = sn
		goto w
	}
	gM = 0
	eC = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[179])))
	It = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[117])))
	Iu = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[1])))
	Iv = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[180])))
	b5 = Fn3299(m, eC+689024, gM, Is, gM, It, Iu, Iv)
	a = m.M
	if b5 == gM {
		fm = eB
		fn = aL
		fo = gM
		goto w
	}
	Iw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+76)) = aL
	eD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD + 1
	if eD == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eD
	if eD != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
af:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iX
	Ix = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	b6 = Fn3295(m, Iy, b+52, -2147483647, iX)
	a = m.M
	sp = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < sp {
		goto cR
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = sq
	if sq != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cR:
	if b6 == 0 {
		sr = 0
		bA = eB
		bB = f
		bC = g
		bD = h
		bE = sr
		bF = i
		bG = sr
		bH = iX
		goto m
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	IA = m.G10
	IB = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[181])))
	if Iz != IA {
		goto fh
	}
	IC = m.Env.PyDict_SetItem(m, f, ss, b6)
	a = m.M
	st = IC
fi:
	su = 0
	if su <= st {
		goto fj
	}
	bA = eB
	bB = f
	bC = g
	bD = h
	bE = b6
	bF = i
	bG = 0
	bH = su
	goto m
fh:
	ID = m.Env.PyObject_SetItem(m, f, ss, b6)
	a = m.M
	st = ID
	goto fi
fj:
	sv = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < sv {
		goto cS
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = sw
	if sw != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
cS:
	iY = 354
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		ci = iY
		goto n
	}
	sx = 0
	sy = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[123])))
	IF = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[182])))
	IG = m.Env.PyDict_SetItem(m, bm, IE, IF)
	a = m.M
	if IG < sx {
		xE = sx
		goto cM
	}
	gN = 0
	eE = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[183])))
	II = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[117])))
	IJ = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[1])))
	IK = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[184])))
	au = Fn3299(m, eE+689040, gN, IH, gN, II, IJ, IK)
	a = m.M
	if au == gN {
		xE = gN
		goto cM
	}
	IL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	IM = m.Env.PyList_Append(m, i, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = bm
	eF = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < eF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eF + 1
	if eF == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = eF
	if eF != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ag:
	IN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	IO = m.G10
	IP = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[185])))
	if IN != IO {
		goto fk
	}
	IQ = m.Env.PyDict_SetItem(m, f, sz, au)
	a = m.M
	sA = IQ
fl:
	sB = 0
	if sA < sB {
		fm = iY
		fn = sB
		fo = au
		goto w
	}
	sC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < sC {
		goto cT
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = sD
	if sD != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cT:
	dv = 0
	IS = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[133])))
	J = Fn3300(m, g, IT, h, f)
	a = m.M
	if J != 0 {
		goto fm
	}
	sE = 0
	xW = f
	xX = g
	xY = sE
	xZ = i
	x0 = sE
	x1 = dv
	goto eF
fk:
	IR = m.Env.PyObject_SetItem(m, f, sz, au)
	a = m.M
	sA = IR
	goto fl
fm:
	IU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	b7 = 87
	IV = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[47])))
	av = Fn3294(m, IW)
	a = m.M
	if av == 0 {
		fm = b7
		fn = dv
		fo = J
		goto w
	}
	IX = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[106])))
	bn = Fn3294(m, IY)
	a = m.M
	if bn == 0 {
		hz = b7
		hA = f
		hB = g
		hC = h
		hD = 0
		hE = i
		hF = av
		hG = dv
		hH = J
		goto S
	}
	IZ = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[110])))
	b8 = Fn3294(m, I0)
	a = m.M
	if b8 != 0 {
		goto fc
	}
	sF = b7
	sG = 0
	sH = av
	sI = dv
	sJ = bn
	sK = J
	goto fb
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bn
	dx = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if dx == 0 {
		sL = 0
		dW = b7
		dX = f
		dY = g
		bI = h
		dZ = sL
		d0 = i
		d1 = av
		d2 = dv
		d3 = bn
		d4 = J
		d5 = b8
		d6 = dw
		d7 = sL
		goto s
	}
	sM = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < sM {
		goto cU
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = sN
	if sN != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cU:
	sO = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < sO {
		goto cV
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = sP
	if sP != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cV:
	sQ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < sQ {
		goto cW
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = sR
	if sR != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dx
	I3 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I3
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iZ
	I4 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[186])))
	if b9 == iZ {
		s0 = av
		s1 = dx
		goto fn
	}
	sS = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < sS {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = sS + 1
fo:
	eG = m.Env.PyObject_Vectorcall(m, av, b+52, int32(-2147483648), b9)
	a = m.M
	sT = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < sT {
		goto cX
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = sU
	if sU != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
cX:
	sV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < sV {
		goto cY
	}
	sW = sV + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = sW
	if sW != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cY:
	sX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < sX {
		goto cZ
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = sY
	if sY != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cZ:
	if eG != 0 {
		goto fp
	}
	sZ = 0
	s0 = sZ
	s1 = sZ
fn:
	gO = 0
	dW = b7
	dX = f
	dY = g
	bI = h
	dZ = iZ
	d0 = i
	d1 = s0
	d2 = gO
	d3 = gO
	d4 = J
	d5 = gO
	d6 = gO
	d7 = s1
	goto s
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i0
	dy = Fn3295(m, eG, b+52, -2147483647, i0)
	a = m.M
	s2 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < s2 {
		goto c0
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = s3
	if s3 != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
c0:
	if dy == 0 {
		fm = b7
		fn = i0
		fo = J
		goto w
	}
	Fn3301(m, i, J)
	a = m.M
	s4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s4 {
		goto c1
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = s5
	if s5 != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c1:
	s6 = 0
	s7 = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[1])))
	I6 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[133])))
	I7 = m.Env.PyDict_SetItem(m, I5, I6, dy)
	a = m.M
	if !(s6 <= I7) {
		s8 = 0
		x2 = f
		x3 = g
		x4 = dy
		x5 = s6
		x6 = s8
		x7 = s8
		x8 = J
		goto eG
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < s9 {
		goto c2
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = ta
	if ta != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
c2:
	tb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < tb {
		goto c3
	}
	tc = tb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = tc
	if tc != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
c3:
	td = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < td {
		goto c4
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = te
	if te != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c4:
	tf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < tf {
		goto c5
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = tg
	if tg != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c5:
	th = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < th {
		goto c6
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ti
	if ti != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c6:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		d = 1
		c = b
		e = 361
		goto a
	}
	tj = 0
	gP = 361
	tk = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[187])))
	I9 = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[111])))
	Ja = m.Env.PyDict_SetItem(m, R, I8, I9)
	a = m.M
	if Ja < tj {
		V = gP
		W = R
		X = tj
		goto f
	}
	tl = 0
	tm = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[188])))
	Jc = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[34])))
	Jd = m.Env.PyDict_SetItem(m, R, Jb, Jc)
	a = m.M
	if Jd < tl {
		V = gP
		W = R
		X = tl
		goto f
	}
	tn = 0
	to = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[123])))
	Jf = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[124])))
	Jg = m.Env.PyDict_SetItem(m, R, Je, Jf)
	a = m.M
	if Jg < tn {
		V = gP
		W = R
		X = tn
		goto f
	}
	gQ = 0
	eH = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[189])))
	Ji = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[117])))
	Jj = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[1])))
	Jk = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[190])))
	bo = Fn3299(m, eH+689056, gQ, Jh, gQ, Ji, Jj, Jk)
	a = m.M
	if bo == gQ {
		V = gP
		W = R
		X = gQ
		goto f
	}
	Jl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = R
	eI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eI {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eI + 1
	if eI == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eI
	if eI != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ah:
	tp = 0
	tq = m.G1
	Jm = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[1])))
	Jn = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[189])))
	Jo = m.Env.PyDict_SetItem(m, Jm, Jn, bo)
	a = m.M
	if tp <= Jo {
		goto fq
	}
	aY = 361
	aZ = bo
	a0 = tp
	goto l
f:
	xD = 0
	a2 = V
	a3 = xD
	a4 = W
	a5 = xD
	a6 = X
	goto j
fq:
	tr = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < tr {
		goto c7
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = ts
	if ts != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
c7:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		d = 1
		c = b
		e = 385
		goto a
	}
	tt = 0
	tu = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[137])))
	Jq = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[138])))
	Jr = m.Env.PyDict_SetItem(m, aw, Jp, Jq)
	a = m.M
	if Jr < tt {
		hn = tt
		goto B
	}
	tv = 0
	tw = m.G1
	Js = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[135])))
	Jt = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[136])))
	Ju = m.Env.PyDict_SetItem(m, aw, Js, Jt)
	a = m.M
	if Ju < tv {
		hn = tv
		goto B
	}
	tx = 0
	ty = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[123])))
	Jw = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[191])))
	Jx = m.Env.PyDict_SetItem(m, aw, Jv, Jw)
	a = m.M
	if Jx < tx {
		hn = tx
		goto B
	}
	gR = 0
	eJ = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[192])))
	Jz = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[117])))
	JA = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[1])))
	JB = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[193])))
	bp = Fn3299(m, eJ+689072, gR, Jy, gR, Jz, JA, JB)
	a = m.M
	if bp == gR {
		hn = gR
		goto B
	}
	JC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+76)) = aw
	eK = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < eK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eK + 1
	if eK == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = eK
	if eK != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ai:
	tz = 0
	tA = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[1])))
	JE = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[192])))
	JF = m.Env.PyDict_SetItem(m, JD, JE, bp)
	a = m.M
	if tz <= JF {
		goto fr
	}
	V = 385
	W = bp
	X = tz
	goto f
x:
	jj = 0
	dH = fj
	dI = fk
	dJ = jj
	dK = fl
	dL = jj
	dM = jj
	goto v
B:
	fj = 385
	fk = hn
	fl = aw
	goto x
fr:
	tB = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < tB {
		goto c8
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = tC
	if tC != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
c8:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		d = 1
		c = b
		e = 397
		goto a
	}
	tD = 0
	dz = 397
	tE = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[137])))
	JH = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[138])))
	JI = m.Env.PyDict_SetItem(m, D, JG, JH)
	a = m.M
	if JI < tD {
		V = dz
		W = D
		X = tD
		goto f
	}
	tF = 0
	tG = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[194])))
	JK = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[136])))
	JL = m.Env.PyDict_SetItem(m, D, JJ, JK)
	a = m.M
	if JL < tF {
		V = dz
		W = D
		X = tF
		goto f
	}
	tH = 0
	tI = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[195])))
	JN = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[196])))
	JO = m.Env.PyDict_SetItem(m, D, JM, JN)
	a = m.M
	if JO < tH {
		V = dz
		W = D
		X = tH
		goto f
	}
	tJ = 0
	tK = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[197])))
	JQ = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[196])))
	JR = m.Env.PyDict_SetItem(m, D, JP, JQ)
	a = m.M
	if JR < tJ {
		V = dz
		W = D
		X = tJ
		goto f
	}
	tL = 0
	tM = m.G1
	JS = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[123])))
	JT = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[69])))
	JU = m.Env.PyDict_SetItem(m, D, JS, JT)
	a = m.M
	if JU < tL {
		dE = dz
		dF = tL
		dG = D
		goto q
	}
	gS = 0
	eL = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[198])))
	JW = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[117])))
	JX = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[1])))
	JY = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[199])))
	bq = Fn3299(m, eL+689088, gS, JV, gS, JW, JX, JY)
	a = m.M
	if bq == gS {
		hk = dz
		hl = D
		hm = gS
		goto C
	}
	JZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = D
	eM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < eM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eM + 1
	if eM == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = eM
	if eM != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	tN = 0
	tO = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[1])))
	J1 = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[198])))
	J2 = m.Env.PyDict_SetItem(m, J0, J1, bq)
	a = m.M
	if tN <= J2 {
		goto fs
	}
	aY = 397
	aZ = bq
	a0 = tN
	goto l
q:
	xC = 0
	a2 = dE
	a3 = dF
	a4 = dG
	a5 = xC
	a6 = xC
	goto j
ak:
	ji = 0
	bA = jd
	bB = ji
	bC = je
	bD = jf
	bE = ji
	bF = jg
	bG = ji
	bH = jh
	goto m
C:
	xB = 0
	jd = hk
	je = xB
	jf = hl
	jg = xB
	jh = hm
	goto ak
fs:
	tP = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < tP {
		goto c9
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = tQ
	if tQ != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
c9:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		d = 1
		c = b
		e = 499
		goto a
	}
	tR = 0
	tS = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[200])))
	J4 = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[201])))
	J5 = m.Env.PyDict_SetItem(m, ax, J3, J4)
	a = m.M
	if J5 < tR {
		hj = tR
		goto D
	}
	tT = 0
	tU = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[135])))
	J7 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[136])))
	J8 = m.Env.PyDict_SetItem(m, ax, J6, J7)
	a = m.M
	if J8 < tT {
		hj = tT
		goto D
	}
	tV = 0
	tW = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[123])))
	Ka = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[124])))
	Kb = m.Env.PyDict_SetItem(m, ax, J9, Ka)
	a = m.M
	if Kb < tV {
		hj = tV
		goto D
	}
	gT = 0
	eN = m.G1
	Kc = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[202])))
	Kd = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[117])))
	Ke = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[1])))
	Kf = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[203])))
	br = Fn3299(m, eN+689104, gT, Kc, gT, Kd, Ke, Kf)
	a = m.M
	if br == gT {
		hj = gT
		goto D
	}
	Kg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+76)) = ax
	eO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < eO {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eO + 1
	if eO == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = eO
	if eO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
al:
	tX = 0
	tY = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[1])))
	Ki = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[202])))
	Kj = m.Env.PyDict_SetItem(m, Kh, Ki, br)
	a = m.M
	if tX <= Kj {
		goto ft
	}
	V = 499
	W = br
	X = tX
	goto f
D:
	fj = 499
	fk = hj
	fl = ax
	goto x
ft:
	tZ = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < tZ {
		goto da
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = t0
	if t0 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
da:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		d = 1
		c = b
		e = 512
		goto a
	}
	t1 = 0
	i1 = 512
	t2 = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[200])))
	Kl = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[201])))
	Km = m.Env.PyDict_SetItem(m, ab, Kk, Kl)
	a = m.M
	if Km < t1 {
		dE = i1
		dF = t1
		dG = ab
		goto q
	}
	t3 = 0
	t4 = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[123])))
	Ko = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[34])))
	Kp = m.Env.PyDict_SetItem(m, ab, Kn, Ko)
	a = m.M
	if Kp < t3 {
		dE = i1
		dF = t3
		dG = ab
		goto q
	}
	gU = 0
	eP = m.G1
	Kq = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[204])))
	Kr = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[117])))
	Ks = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	Kt = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[205])))
	bs = Fn3299(m, eP+689120, gU, Kq, gU, Kr, Ks, Kt)
	a = m.M
	if bs == gU {
		hk = i1
		hl = ab
		hm = gU
		goto C
	}
	Ku = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = ab
	eQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < eQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eQ + 1
	if eQ == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = eQ
	if eQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
am:
	t5 = 0
	t6 = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[1])))
	Kw = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[204])))
	Kx = m.Env.PyDict_SetItem(m, Kv, Kw, bs)
	a = m.M
	if !(t5 <= Kx) {
		aY = 512
		aZ = bs
		a0 = t5
		goto l
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < t7 {
		goto db
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = t8
	if t8 != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
db:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		d = 1
		c = b
		e = 528
		goto a
	}
	t9 = 0
	ua = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[200])))
	Kz = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[201])))
	KA = m.Env.PyDict_SetItem(m, U, Ky, Kz)
	a = m.M
	if KA < t9 {
		dD = t9
		goto r
	}
	ub = 0
	uc = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[206])))
	KC = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[60])))
	KD = m.Env.PyDict_SetItem(m, U, KB, KC)
	a = m.M
	if KD < ub {
		dD = ub
		goto r
	}
	ud = 0
	ue = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[207])))
	KF = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[91])))
	KG = m.Env.PyDict_SetItem(m, U, KE, KF)
	a = m.M
	if KG < ud {
		dD = ud
		goto r
	}
	uf = 0
	ug = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[208])))
	KI = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[209])))
	KJ = m.Env.PyDict_SetItem(m, U, KH, KI)
	a = m.M
	if KJ < uf {
		dD = uf
		goto r
	}
	uh = 0
	ui = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[123])))
	KL = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[124])))
	KM = m.Env.PyDict_SetItem(m, U, KK, KL)
	a = m.M
	if KM < uh {
		dD = uh
		goto r
	}
	gV = 0
	eR = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[210])))
	KO = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[117])))
	KP = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[1])))
	KQ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[211])))
	aM = Fn3299(m, eR+689136, gV, KN, gV, KO, KP, KQ)
	a = m.M
	if aM == gV {
		dD = gV
		goto r
	}
	KR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	KS = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(aM)+64)) = i2
	uj = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < uj {
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = uj + 1
fu:
	*(*int32)(unsafe.Add(a, uint32(aM)+76)) = U
	eS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < eS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eS + 1
	if eS == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = eS
	if eS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
an:
	uk = 0
	ul = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[1])))
	KU = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[210])))
	KV = m.Env.PyDict_SetItem(m, KT, KU, aM)
	a = m.M
	if uk <= KV {
		goto fv
	}
	V = 528
	W = aM
	X = uk
	goto f
r:
	fj = 528
	fk = dD
	fl = U
	goto x
fv:
	um = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < um {
		goto dc
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = un
	if un != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
dc:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		d = 1
		c = b
		e = 561
		goto a
	}
	uo = 0
	dA = 561
	KW = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[213])))
	KY = m.G12
	KZ = m.Env.PyDict_SetItem(m, E, KX, KY)
	a = m.M
	if KZ < uo {
		dE = dA
		dF = uo
		dG = E
		goto q
	}
	up = 0
	K0 = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[214])))
	K2 = m.G12
	K3 = m.Env.PyDict_SetItem(m, E, K1, K2)
	a = m.M
	if K3 < up {
		dE = dA
		dF = up
		dG = E
		goto q
	}
	uq = 0
	K4 = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(K4)+uint32(_consts[215])))
	K6 = m.G5
	K7 = m.Env.PyDict_SetItem(m, E, K5, K6)
	a = m.M
	if K7 < uq {
		dE = dA
		dF = uq
		dG = E
		goto q
	}
	i3 = 0
	K8 = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[216])))
	La = m.G11
	Lb = m.Env.PyDict_SetItem(m, E, K9, La)
	a = m.M
	if Lb < i3 {
		hk = dA
		hl = E
		hm = i3
		goto C
	}
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		hk = dA
		hl = E
		hm = i3
		goto C
	}
	ur = 0
	us = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[200])))
	Ld = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[201])))
	Le = m.Env.PyDict_SetItem(m, H, Lc, Ld)
	a = m.M
	if Le < ur {
		aX = ur
		goto h
	}
	ut = 0
	uu = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[206])))
	Lg = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[60])))
	Lh = m.Env.PyDict_SetItem(m, H, Lf, Lg)
	a = m.M
	if Lh < ut {
		aX = ut
		goto h
	}
	uv = 0
	uw = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[207])))
	Lj = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[91])))
	Lk = m.Env.PyDict_SetItem(m, H, Li, Lj)
	a = m.M
	if Lk < uv {
		aX = uv
		goto h
	}
	ux = 0
	uy = m.G1
	Ll = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[213])))
	Lm = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[142])))
	Ln = m.Env.PyDict_SetItem(m, H, Ll, Lm)
	a = m.M
	if Ln < ux {
		aX = ux
		goto h
	}
	uz = 0
	uA = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[214])))
	Lp = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[142])))
	Lq = m.Env.PyDict_SetItem(m, H, Lo, Lp)
	a = m.M
	if Lq < uz {
		aX = uz
		goto h
	}
	uB = 0
	uC = m.G1
	Lr = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[215])))
	Ls = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[144])))
	Lt = m.Env.PyDict_SetItem(m, H, Lr, Ls)
	a = m.M
	if Lt < uB {
		aX = uB
		goto h
	}
	uD = 0
	uE = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[216])))
	Lv = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[142])))
	Lw = m.Env.PyDict_SetItem(m, H, Lu, Lv)
	a = m.M
	if Lw < uD {
		aX = uD
		goto h
	}
	uF = 0
	uG = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[123])))
	Ly = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[142])))
	Lz = m.Env.PyDict_SetItem(m, H, Lx, Ly)
	a = m.M
	if Lz < uF {
		aX = uF
		goto h
	}
	gW = 0
	eT = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[217])))
	LB = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[117])))
	LC = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[1])))
	LD = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[218])))
	aN = Fn3299(m, eT+689152, gW, LA, gW, LB, LC, LD)
	a = m.M
	if aN == gW {
		aX = gW
		goto h
	}
	LE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+68)) = E
	uH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < uH {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = uH + 1
fw:
	*(*int32)(unsafe.Add(a, uint32(aN)+76)) = H
	uI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < uI {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = uI + 1
fx:
	uJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < uJ {
		goto dd
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = uK
	if uK != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
dd:
	uL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < uL {
		goto de
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = uM
	if uM != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
de:
	uN = 0
	uO = m.G1
	LF = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[1])))
	LG = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[217])))
	LH = m.Env.PyDict_SetItem(m, LF, LG, aN)
	a = m.M
	if uN <= LH {
		goto fy
	}
	xp = 561
	xq = aN
	xr = uN
fz:
	xs = xp
	xt = 0
	xu = xq
	xv = xr
fA:
	xw = xs
	xx = xt
	xy = xu
	xz = 0
	xA = xv
fB:
	hi = 0
	hI = T
	hJ = b
	hK = xw
	hL = hi
	hM = xx
	hN = xy
	hO = xz
	hP = hi
	hQ = hi
	hR = hi
	hS = xA
	goto ef
h:
	jd = dA
	je = H
	jf = E
	jg = 0
	jh = aX
	goto ak
fy:
	uP = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < uP {
		goto df
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = uQ
	if uQ != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
df:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		d = 1
		c = b
		e = 685
		goto a
	}
	uR = 0
	uS = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[200])))
	LJ = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[201])))
	LK = m.Env.PyDict_SetItem(m, aO, LI, LJ)
	a = m.M
	if LK < uR {
		jc = uR
		goto ao
	}
	uT = 0
	uU = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[123])))
	LM = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[124])))
	LN = m.Env.PyDict_SetItem(m, aO, LL, LM)
	a = m.M
	if LN < uT {
		jc = uT
		goto ao
	}
	gX = 0
	eU = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[219])))
	LP = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[117])))
	LQ = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[1])))
	LR = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[220])))
	bt = Fn3299(m, eU+689168, gX, LO, gX, LP, LQ, LR)
	a = m.M
	if bt == gX {
		jc = gX
		goto ao
	}
	LS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = aO
	eV = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eV + 1
	if eV == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eV
	if eV != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ap:
	uV = 0
	uW = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[1])))
	LU = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[219])))
	LV = m.Env.PyDict_SetItem(m, LT, LU, bt)
	a = m.M
	if uV <= LV {
		goto fC
	}
	aY = 685
	aZ = bt
	a0 = uV
	goto l
ao:
	xs = 685
	xt = jc
	xu = aO
	xv = 0
	goto fA
fC:
	uX = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < uX {
		goto dg
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = uY
	if uY != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
dg:
	uZ = 0
	gY = m.G1
	LW = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[4])))
	u0 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[221])))
	LX = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[117])))
	LY = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[222])))
	q = Fn3298(m, uZ, LW, u0, u0, LX, LY)
	a = m.M
	if q == 0 {
		d = 1
		c = b
		e = 708
		goto a
	}
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu != 0 {
		goto fD
	}
	u1 = 0
	i9 = uZ
	ja = u1
	jb = u1
dh:
	xl = i9
	xm = ja
	xn = jb
	xo = 0
fE:
	fi = 0
	fP = T
	fQ = b
	fR = 708
	fS = fi
	fT = xl
	fU = xm
	fV = fi
	fW = fi
	fX = fi
	fY = fi
	fZ = q
	f0 = xn
	f1 = xo
	goto aP
fD:
	u2 = 0
	u3 = m.G1
	LZ = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[223])))
	L0 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[120])))
	L3 = m.Env.PyDict_SetItem(m, bu, LZ, L0)
	a = m.M
	if L3 < u2 {
		xk = u2
		goto di
	}
	L5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	L7 = m.G10
	Ma = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[224])))
	if L5 != L7 {
		goto fF
	}
	Mb = m.Env.PyDict_SetItem(m, q, u4, bu)
	a = m.M
	u5 = Mb
fG:
	u6 = 0
	if u5 < u6 {
		xk = u6
		goto di
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < u7 {
		goto dj
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = u8
	if u8 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
dj:
	u9 = 719
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay != 0 {
		goto fH
	}
	aY = u9
	aZ = q
	a0 = 0
	goto l
di:
	i9 = xk
	ja = bu
	jb = 0
	goto dh
fF:
	Mc = m.Env.PyObject_SetItem(m, q, u4, bu)
	a = m.M
	u5 = Mc
	goto fG
fH:
	va = 0
	vb = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[225])))
	Me = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[120])))
	Mf = m.Env.PyDict_SetItem(m, ay, Md, Me)
	a = m.M
	if Mf < va {
		hh = va
		goto E
	}
	vc = 0
	vd = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[226])))
	Mh = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[227])))
	Mi = m.Env.PyDict_SetItem(m, ay, Mg, Mh)
	a = m.M
	if Mi < vc {
		hh = vc
		goto E
	}
	ve = 0
	vf = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[123])))
	Mk = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[124])))
	Ml = m.Env.PyDict_SetItem(m, ay, Mj, Mk)
	a = m.M
	if Ml < ve {
		hh = ve
		goto E
	}
	gZ = 0
	eW = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[228])))
	Mn = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[117])))
	Mo = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[1])))
	Mp = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[229])))
	az = Fn3299(m, eW+689184, gZ, Mm, gZ, Mn, Mo, Mp)
	a = m.M
	if az == gZ {
		hh = gZ
		goto E
	}
	Mq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	Mr = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(az)+64)) = i4
	vg = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < vg {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(i4))) = vg + 1
fI:
	*(*int32)(unsafe.Add(a, uint32(az)+76)) = ay
	eX = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < eX {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eX + 1
	if eX == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = eX
	if eX != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aq:
	Ms = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Mt = m.G10
	Mu = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[230])))
	if Ms != Mt {
		goto fJ
	}
	Mv = m.Env.PyDict_SetItem(m, q, vh, az)
	a = m.M
	vi = Mv
fK:
	vj = 0
	if vj <= vi {
		goto fL
	}
	a2 = 719
	a3 = q
	a4 = az
	a5 = 0
	a6 = vj
	goto j
E:
	xj = 0
	dH = u9
	dI = hh
	dJ = ay
	dK = q
	dL = xj
	dM = xj
	goto v
fJ:
	Mw = m.Env.PyObject_SetItem(m, q, vh, az)
	a = m.M
	vi = Mw
	goto fK
fL:
	vk = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < vk {
		goto dk
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = vl
	if vl != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
dk:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		aY = 723
		aZ = q
		a0 = 0
		goto l
	}
	vm = 0
	vn = 723
	vo = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[200])))
	My = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[201])))
	Mz = m.Env.PyDict_SetItem(m, ac, Mx, My)
	a = m.M
	if Mz < vm {
		i8 = vm
		goto ar
	}
	vp = 0
	vq = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[231])))
	MB = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[120])))
	MC = m.Env.PyDict_SetItem(m, ac, MA, MB)
	a = m.M
	if MC < vp {
		i8 = vp
		goto ar
	}
	vr = 0
	vs = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[123])))
	ME = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[124])))
	MF = m.Env.PyDict_SetItem(m, ac, MD, ME)
	a = m.M
	if MF < vr {
		i8 = vr
		goto ar
	}
	g0 = 0
	eY = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[232])))
	MH = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[117])))
	MI = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[1])))
	MJ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[233])))
	aP = Fn3299(m, eY+689200, g0, MG, g0, MH, MI, MJ)
	a = m.M
	if aP == g0 {
		ce = vn
		cf = q
		cg = ac
		ch = g0
		goto o
	}
	MK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = ac
	eZ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < eZ {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eZ + 1
	if eZ == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = eZ
	if eZ != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
as:
	ML = *(*int32)(unsafe.Add(a, uint32(q)+4))
	MM = m.G10
	MN = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[234])))
	if ML != MM {
		goto fM
	}
	MO = m.Env.PyDict_SetItem(m, q, vt, aP)
	a = m.M
	vu = MO
fN:
	vv = 0
	if vv <= vu {
		goto fO
	}
	x9 = 723
	ya = aP
	yb = q
	yc = vv
	goto eC
ar:
	jd = vn
	je = q
	jf = ac
	jg = 0
	jh = i8
	goto ak
dl:
	hg = 0
	hz = xe
	hA = hg
	hB = xf
	hC = xg
	hD = hg
	hE = xh
	hF = hg
	hG = hg
	hH = xi
	goto S
o:
	xe = ce
	xf = cf
	xg = cg
	xh = 0
	xi = ch
	goto dl
fM:
	MP = m.Env.PyObject_SetItem(m, q, vt, aP)
	a = m.M
	vu = MP
	goto fN
fO:
	vw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < vw {
		goto dm
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = vx
	if vx != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
dm:
	vy = 726
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		fg = vy
		fh = q
		goto y
	}
	vz = 0
	vA = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[235])))
	MR = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[236])))
	MS = m.Env.PyDict_SetItem(m, aA, MQ, MR)
	a = m.M
	if MS < vz {
		hc = vz
		goto F
	}
	vB = 0
	vC = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[237])))
	MU = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[238])))
	MV = m.Env.PyDict_SetItem(m, aA, MT, MU)
	a = m.M
	if MV < vB {
		hc = vB
		goto F
	}
	vD = 0
	vE = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[123])))
	MX = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[34])))
	MY = m.Env.PyDict_SetItem(m, aA, MW, MX)
	a = m.M
	if MY < vD {
		hc = vD
		goto F
	}
	g1 = 0
	e0 = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[239])))
	M0 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[117])))
	M1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[1])))
	M2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[240])))
	aB = Fn3299(m, e0+689216, g1, MZ, g1, M0, M1, M2)
	a = m.M
	if aB == g1 {
		hc = g1
		goto F
	}
	M3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	M4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(aB)+64)) = i5
	vF = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < vF {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(i5))) = vF + 1
fP:
	*(*int32)(unsafe.Add(a, uint32(aB)+76)) = aA
	e1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < e1 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = e1 + 1
	if e1 == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = e1
	if e1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
at:
	M5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	M6 = m.G10
	M7 = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(M7)+uint32(_consts[241])))
	if M5 != M6 {
		goto fQ
	}
	M8 = m.Env.PyDict_SetItem(m, q, vG, aB)
	a = m.M
	vH = M8
fR:
	vI = 0
	if vI <= vH {
		goto fS
	}
	a2 = 726
	a3 = q
	a4 = aB
	a5 = 0
	a6 = vI
	goto j
G:
	xd = 0
	hu = hd
	hv = xd
	hw = he
	hx = xd
	hy = hf
	goto U
y:
	hd = fg
	he = fh
	hf = 0
	goto G
F:
	xc = 0
	dH = vy
	dI = hc
	dJ = aA
	dK = q
	dL = xc
	dM = xc
	goto v
fQ:
	M9 = m.Env.PyObject_SetItem(m, q, vG, aB)
	a = m.M
	vH = M9
	goto fR
fS:
	vJ = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < vJ {
		goto dn
	}
	vK = vJ + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = vK
	if vK != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
dn:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		fg = 741
		fh = q
		goto y
	}
	vL = 0
	g2 = 741
	vM = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[235])))
	Nb = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[34])))
	Nc = m.Env.PyDict_SetItem(m, S, Na, Nb)
	a = m.M
	if Nc < vL {
		ce = g2
		cf = q
		cg = S
		ch = vL
		goto o
	}
	vN = 0
	vO = m.G1
	Nd = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[242])))
	Ne = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[34])))
	Nf = m.Env.PyDict_SetItem(m, S, Nd, Ne)
	a = m.M
	if Nf < vN {
		ce = g2
		cf = q
		cg = S
		ch = vN
		goto o
	}
	vP = 0
	vQ = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[123])))
	Nh = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[37])))
	Ni = m.Env.PyDict_SetItem(m, S, Ng, Nh)
	a = m.M
	if Ni < vP {
		ce = g2
		cf = q
		cg = S
		ch = vP
		goto o
	}
	g3 = 0
	e2 = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[243])))
	Nk = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[117])))
	Nl = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[1])))
	Nm = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[244])))
	aQ = Fn3299(m, e2+689232, g3, Nj, g3, Nk, Nl, Nm)
	a = m.M
	if aQ == g3 {
		ce = g2
		cf = q
		cg = S
		ch = g3
		goto o
	}
	Nn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = S
	e3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e3 + 1
	if e3 == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e3
	if e3 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	No = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Np = m.G10
	Nq = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(Nq)+uint32(_consts[245])))
	if No != Np {
		goto fT
	}
	Nr = m.Env.PyDict_SetItem(m, q, vR, aQ)
	a = m.M
	vS = Nr
fU:
	vT = 0
	if vT <= vS {
		goto fV
	}
	hu = 741
	hv = aQ
	hw = q
	hx = 0
	hy = vT
	goto U
fT:
	Ns = m.Env.PyObject_SetItem(m, q, vR, aQ)
	a = m.M
	vS = Ns
	goto fU
fV:
	vU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < vU {
		goto do
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = vV
	if vV != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
do:
	vW = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[4])))
	Nu = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[221])))
	Nv = m.G8
	ca = Fn3300(m, Nv, Nu, Nt, q)
	a = m.M
	if ca == 0 {
		g4 = 0
		xl = g4
		xm = g4
		xn = g4
		xo = g4
		goto fE
	}
	Nw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	vX = 0
	vY = m.G1
	Nx = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[1])))
	Ny = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[221])))
	Nz = m.Env.PyDict_SetItem(m, Nx, Ny, ca)
	a = m.M
	if !(vX <= Nz) {
		i9 = vX
		ja = ca
		jb = 0
		goto dh
	}
	vZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < vZ {
		goto dp
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = v0
	if v0 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
dp:
	v1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v1 {
		goto dq
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = v2
	if v2 != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
dq:
	v3 = 0
	g5 = m.G1
	NA = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[4])))
	v4 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[246])))
	NB = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[117])))
	NC = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[247])))
	y = Fn3298(m, v3, NA, v4, v4, NB, NC)
	a = m.M
	if y == 0 {
		d = 1
		c = b
		e = 745
		goto a
	}
	v5 = 762
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv == 0 {
		fj = v5
		fk = v3
		fl = y
		goto x
	}
	v6 = 0
	v7 = m.G1
	ND = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[235])))
	NE = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[34])))
	NF = m.Env.PyDict_SetItem(m, bv, ND, NE)
	a = m.M
	if NF < v6 {
		xa = v6
		goto dr
	}
	g6 = 0
	e4 = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[248])))
	NH = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[117])))
	NI = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[1])))
	NJ = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[249])))
	aR = Fn3299(m, e4+689248, g6, NG, g6, NH, NI, NJ)
	a = m.M
	if aR == g6 {
		xa = g6
		goto dr
	}
	NK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = bv
	e5 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < e5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = e5 + 1
	if e5 == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = e5
	if e5 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
av:
	NL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	NM = m.G10
	NN = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[230])))
	if NL != NM {
		goto fW
	}
	NO = m.Env.PyDict_SetItem(m, y, v8, aR)
	a = m.M
	v9 = NO
fX:
	wa = 0
	if wa <= v9 {
		goto fY
	}
	a2 = 762
	a3 = y
	a4 = aR
	a5 = 0
	a6 = wa
	goto j
dr:
	xb = 0
	dH = v5
	dI = xa
	dJ = bv
	dK = y
	dL = xb
	dM = xb
	goto v
fW:
	NP = m.Env.PyObject_SetItem(m, y, v8, aR)
	a = m.M
	v9 = NP
	goto fX
fY:
	wb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < wb {
		goto ds
	}
	wc = wb + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = wc
	if wc != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ds:
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		fg = 770
		fh = y
		goto y
	}
	wd = 0
	we = 770
	wf = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[123])))
	NR = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[34])))
	NS = m.Env.PyDict_SetItem(m, aS, NQ, NR)
	a = m.M
	if NS < wd {
		ce = we
		cf = y
		cg = aS
		ch = wd
		goto o
	}
	g7 = 0
	e6 = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[250])))
	NU = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[117])))
	NV = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[1])))
	NW = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[251])))
	aT = Fn3299(m, e6+689264, g7, NT, g7, NU, NV, NW)
	a = m.M
	if aT == g7 {
		ce = we
		cf = y
		cg = aS
		ch = g7
		goto o
	}
	NX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+76)) = aS
	e7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < e7 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = e7 + 1
	if e7 == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = e7
	if e7 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aw:
	NY = *(*int32)(unsafe.Add(a, uint32(y)+4))
	NZ = m.G10
	N0 = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[252])))
	if NY != NZ {
		goto fZ
	}
	N1 = m.Env.PyDict_SetItem(m, y, wg, aT)
	a = m.M
	wh = N1
f0:
	wi = 0
	if wi <= wh {
		goto f1
	}
	hu = 770
	hv = aT
	hw = y
	hx = 0
	hy = wi
	goto U
fZ:
	N2 = m.Env.PyObject_SetItem(m, y, wg, aT)
	a = m.M
	wh = N2
	goto f0
f1:
	wj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < wj {
		goto dt
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = wk
	if wk != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
dt:
	wl = 776
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		fg = wl
		fh = y
		goto y
	}
	wm = 0
	wn = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[123])))
	N4 = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[253])))
	N5 = m.Env.PyDict_SetItem(m, bw, N3, N4)
	a = m.M
	if N5 < wm {
		w8 = wm
		goto du
	}
	g8 = 0
	e8 = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[254])))
	N7 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[117])))
	N8 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[1])))
	N9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[255])))
	aU = Fn3299(m, e8+689280, g8, N6, g8, N7, N8, N9)
	a = m.M
	if aU == g8 {
		w8 = g8
		goto du
	}
	Oa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = bw
	e9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < e9 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = e9 + 1
	if e9 == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = e9
	if e9 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ax:
	Ob = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Oc = m.G10
	Od = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(Od)+uint32(_consts[256])))
	if Ob != Oc {
		goto f2
	}
	Oe = m.Env.PyDict_SetItem(m, y, wo, aU)
	a = m.M
	wp = Oe
f3:
	wq = 0
	if wq <= wp {
		goto f4
	}
	a2 = 776
	a3 = y
	a4 = aU
	a5 = 0
	a6 = wq
	goto j
du:
	w9 = 0
	dH = wl
	dI = w8
	dJ = bw
	dK = y
	dL = w9
	dM = w9
	goto v
f2:
	Of = m.Env.PyObject_SetItem(m, y, wo, aU)
	a = m.M
	wp = Of
	goto f3
f4:
	wr = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < wr {
		goto dv
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ws
	if ws != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
dv:
	wt = m.G1
	Og = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[4])))
	Oh = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[246])))
	Oi = m.G8
	cb = Fn3300(m, Oi, Oh, Og, y)
	a = m.M
	if cb == 0 {
		fg = 745
		fh = y
		goto y
	}
	Oj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	wu = 0
	wv = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[1])))
	Ol = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[246])))
	Om = m.Env.PyDict_SetItem(m, Ok, Ol, cb)
	a = m.M
	if !(wu <= Om) {
		a2 = 745
		a3 = y
		a4 = cb
		a5 = 0
		a6 = wu
		goto j
	}
	ww = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ww {
		goto dw
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = wx
	if wx != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
dw:
	wy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < wy {
		goto dx
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = wz
	if wz != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
dx:
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		d = 1
		c = b
		e = 780
		goto a
	}
	wA = 0
	wB = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[257])))
	Oo = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[258])))
	Op = m.Env.PyDict_SetItem(m, aV, On, Oo)
	a = m.M
	if Op < wA {
		i7 = wA
		goto ay
	}
	wC = 0
	wD = m.G1
	Oq = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[123])))
	Or = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[259])))
	Os = m.Env.PyDict_SetItem(m, aV, Oq, Or)
	a = m.M
	if Os < wC {
		i7 = wC
		goto ay
	}
	g9 = 0
	fa = m.G1
	Ot = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[260])))
	Ou = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[117])))
	Ov = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[1])))
	Ow = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[261])))
	bx = Fn3299(m, fa+689296, g9, Ot, g9, Ou, Ov, Ow)
	a = m.M
	if bx == g9 {
		i7 = g9
		goto ay
	}
	Ox = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = aV
	fb = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fb {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fb + 1
	if fb == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fb
	if fb != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
az:
	wE = 0
	wF = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[1])))
	Oz = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[260])))
	OA = m.Env.PyDict_SetItem(m, Oy, Oz, bx)
	a = m.M
	if wE <= OA {
		goto f5
	}
	V = 780
	W = bx
	X = wE
	goto f
ay:
	fj = 780
	fk = i7
	fl = aV
	goto x
f5:
	wG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < wG {
		goto dy
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = wH
	if wH != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dy:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		d = 1
		c = b
		e = 800
		goto a
	}
	wI = 0
	wJ = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[257])))
	OC = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[259])))
	OD = m.Env.PyDict_SetItem(m, aW, OB, OC)
	a = m.M
	if OD < wI {
		i6 = wI
		goto aA
	}
	wK = 0
	wL = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[123])))
	OF = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[259])))
	OG = m.Env.PyDict_SetItem(m, aW, OE, OF)
	a = m.M
	if OG < wK {
		i6 = wK
		goto aA
	}
	ha = 0
	fc = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[262])))
	OI = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[117])))
	OJ = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[1])))
	OK = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[263])))
	by = Fn3299(m, fc+689312, ha, OH, ha, OI, OJ, OK)
	a = m.M
	if by == ha {
		i6 = ha
		goto aA
	}
	OL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+76)) = aW
	fd = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fd + 1
	if fd == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fd
	if fd != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
aB:
	wM = 0
	wN = m.G1
	OM = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[1])))
	ON = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[262])))
	OO = m.Env.PyDict_SetItem(m, OM, ON, by)
	a = m.M
	if wM <= OO {
		goto f6
	}
	hd = 800
	he = by
	hf = wM
	goto G
aA:
	w7 = 0
	xe = 800
	xf = w7
	xg = aW
	xh = w7
	xi = i6
	goto dl
f6:
	wO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < wO {
		goto dz
	}
	wP = wO + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = wP
	if wP != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
dz:
	OP = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(OP)+uint32(_consts[27])))
	cc = Fn3294(m, OQ)
	a = m.M
	if cc == 0 {
		goto dA
	}
	wQ = 816
	bz = m.Env.PyDict_New(m)
	a = m.M
	if bz != 0 {
		goto f7
	}
	xp = wQ
	xq = cc
	xr = 0
	goto fz
dA:
	d = 1
	c = b
	e = 816
	goto a
f7:
	wR = 0
	wS = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[123])))
	OS = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[136])))
	OT = m.Env.PyDict_SetItem(m, bz, OR, OS)
	a = m.M
	if OT < wR {
		w6 = wR
		goto dB
	}
	hb = 0
	fe = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[264])))
	OV = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[117])))
	OW = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[1])))
	OX = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[265])))
	cd = Fn3299(m, fe+689328, hb, OU, hb, OV, OW, OX)
	a = m.M
	if cd == hb {
		w6 = hb
		goto dB
	}
	OY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+76)) = bz
	ff = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ff {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ff + 1
	if ff == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = ff
	if ff != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
aC:
	wT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wT
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd
	dB = Fn3295(m, cc, b+52, -2147483647, wT)
	a = m.M
	wU = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < wU {
		goto dC
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = wV
	if wV != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
dC:
	wW = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < wW {
		goto dD
	}
	wX = wW + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = wX
	if wX != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
dD:
	if dB == 0 {
		goto dA
	}
	wY = 0
	wZ = m.G1
	OZ = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[1])))
	O0 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[264])))
	O1 = m.Env.PyDict_SetItem(m, OZ, O0, dB)
	a = m.M
	if wY <= O1 {
		goto f8
	}
	hd = 816
	he = dB
	hf = wY
	goto G
dB:
	xw = wQ
	xx = w6
	xy = cc
	xz = bz
	xA = 0
	goto fB
f8:
	w0 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < w0 {
		goto dE
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = w1
	if w1 != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
dE:
	dC = m.Env.PyDict_New(m)
	a = m.M
	if dC == 0 {
		goto e
	}
	w2 = 0
	w3 = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[1])))
	O3 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[266])))
	O4 = m.Env.PyDict_SetItem(m, O2, O3, dC)
	a = m.M
	if !(w2 <= O4) {
		hd = 1
		he = dC
		hf = w2
		goto G
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < w4 {
		be = b
		goto i
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = w5
	if w5 != 0 {
		be = b
		goto i
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	be = b
	goto i
dJ:
	Pc = m.Env.PyErr_Occurred(m)
	a = m.M
	if Pc != 0 {
		be = c
		goto i
	}
	Pd = m.G1
	Pe = m.G3
	Pf = *(*int32)(unsafe.Add(a, uint32(Pe)))
	m.Env.PyErr_SetString(m, Pf, Pd+37652)
	a = m.M
	be = c
	goto i
dL:
	y2 = 0
	goto dM
}
func Fn4088(m *base.Module, l0 int32) int32 {
	a := m.M
	var x2, b, x3, j0, x4, x5, x6, j1, j2, hx, ij, j3, j4, j5, j6, j7 int32
	var j8, ik, x7, x8, x9, ya, il, j9, im, ka, yb, kb, in, yc, kc, yd int32
	var kd, ke, kf, kg, kh, ki, kj, io, ai, e5, kk, kl, ip, ye, yf, dd int32
	var hy, cj, yg, yh, km, kn, yi, ko, kp, iq, e6, yj, yk, ir, hz, is int32
	var it, hA, hB, iu, iv, hC, iw, yl, ym, kq, kr, hD, yn, hE, ks, kt int32
	var yo, ku, kv, ix, hF, kw, yp, kx, ky, iy, iz, kz, kA, kB, kC, kD int32
	var iA, iB, yq, yr, ys, kE, hG, yt, kF, yu, kG, yv, yw, kH, e7, kI int32
	var kJ, kK, kL, yx, yy, kM, yz, yA, yB, yC, iC, yD, yE, yF, yG, iD int32
	var yH, yI, kN, yJ, yK, yL, yM, yN, yO, yP, c, yQ, yR, hH, de, kO int32
	var kP, yS, yT, yU, kQ, kR, e8, yV, yW, df, kS, yX, yY, yZ, kT, kU int32
	var e9, y0, y1, dg, kV, y2, y3, y4, kW, kX, fa, y5, y6, dh, kY, y7 int32
	var y8, y9, kZ, k0, hI, za, zb, zc, iE, zd, aj, iF, k1, k2, di, k3 int32
	var dj, k4, ze, zf, zg, k5, k6, dk, k7, zh, zi, zj, k8, k9, dl, la int32
	var zk, zl, zm, lb, lc, ld, le, hJ, zn, zo, zp, iG, zq, ak, iH, lf int32
	var lg, dm, lh, dn, li, zr, zs, zt, lj, lk, do, ll, zu, zv, zw, lm int32
	var ln, dp, lo, zx, zy, zz, lp, lq, lr, ls, lt, zA, iI, zB, ck, lu int32
	var zC, zD, dq, lv, lw, zE, zF, zG, lx, ly, lz, lA, lB, zH, iJ, zI int32
	var cl, lC, zJ, lD, dr, lE, zK, zL, zM, lF, lG, lH, lI, lJ, zN, iK int32
	var zO, cm, lK, zP, lL, ds, lM, zQ, zR, zS, lN, lO, lP, lQ, lR, zT int32
	var iL, zU, cn, lS, zV, lT, dt, lU, zW, zX, zY, lV, lW, lX, lY, lZ int32
	var zZ, iM, z0, co, l1, z1, l2, du, l3, z2, z3, z4, l4, l5, l6, l7 int32
	var cp, z5, z6, z7, z8, z9, Aa, l8, dv, dw, Ab, Ac, Ad, Ae, Af, iN int32
	var l9, dx, Ag, Ah, Ai, ma, mb, mc, md, me, cq, Aj, Ak, Al, Am, An int32
	var Ao, mf, dy, dz, Ap, Aq, Ar, As, At, iO, mg, dA, Au, Av, Aw, mh int32
	var mi, mj, mk, ml, iP, Ax, Ay, iQ, Az, aP, mm, mn, hK, mo, dB, mp int32
	var AA, AB, AC, mq, mr, dC, ms, AD, AE, AF, mt, mu, mv, mw, mx, AG int32
	var iR, AH, cr, my, AI, mz, dD, mA, AJ, AK, AL, mB, mC, mD, mE, mF int32
	var AM, iS, AN, cs, mG, AO, mH, dE, mI, AP, AQ, AR, mJ, mK, mL, mM int32
	var iT, AS, AT, aQ, mN, mO, hL, mP, dF, mQ, AU, AV, AW, mR, mS, dG int32
	var mT, AX, AY, AZ, mU, mV, mW, mX, iU, A0, A1, mY, A2, ct, mZ, A3 int32
	var m0, dH, m1, A4, A5, A6, m2, m3, m4, m5, A7, A8, aR, A9, Ba, Bb int32
	var Bc, m6, m7, m8, m9, na, Bd, Be, bR, hM, iV, Bf, Bg, dI, Bh, dJ int32
	var nb, nc, aS, cu, nd, ne, nf, ng, nh, ni, Bi, Bj, bS, Bk, Bl, dK int32
	var Bm, dL, cv, nj, nk, dM, nl, nm, nn, no, dN, np, nq, nr, ns, iW int32
	var nt, Bn, Bo, Bp, nu, nv, Bq, Br, dO, Bs, bT, nw, nx, hN, iX, Bt int32
	var Bu, dP, Bv, dQ, fb, ny, nz, dR, nA, nB, nC, nD, iY, nE, Bw, Bx int32
	var By, nF, nG, iZ, Bz, BA, BB, cw, BC, nH, dS, nI, BD, BE, BF, nJ int32
	var nK, nL, nM, BG, BH, L, BI, BJ, N, BK, BL, O, cx, BM, BN, P int32
	var dT, nN, BO, BP, bU, fc, BQ, nO, BR, nP, BS, BT, Q, hO, nQ, nR int32
	var BU, BV, T, hP, BW, BX, U, i0, nS, nT, i1, BY, nU, BZ, B0, R int32
	var nV, nW, nX, i2, B1, nY, B2, B3, S, aC, h, B4, B5, B6, B7, B8 int32
	var B9, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, nZ, n0, n1, Cj, n2, n3 int32
	var n4, Ck, n5, n6, n7, Cl, n8, n9, oa, ob, Cm, oc, od, oe, Cn, of int32
	var og, oh, Co, oi, oj, ok, Cp, ol, om, on, Cq, oo, op, i3, oq, Cr int32
	var Cs, Ct, or, os, Cu, Cv, ad, Cw, Cx, ae, Cy, Cz, af, ot, V, bV int32
	var CA, CB, CC, CD, CE, CF, CG, CH, CI, CJ, CK, ou, ov, CL, ow, ox int32
	var CM, oy, oz, oA, oB, CN, CO, CP, oC, oD, aD, i4, oE, CQ, CR, CS int32
	var oF, CT, CU, CV, fd, oG, CW, CX, CY, CZ, bW, C0, fe, oH, oI, C1 int32
	var C2, C3, oJ, oK, bm, oL, C4, C5, C6, oM, C7, C8, C9, ff, oN, Da int32
	var Db, Dc, Dd, bX, De, fg, oO, oP, Df, Dg, Dh, oQ, oR, al, hQ, oS int32
	var Di, Dj, Dk, oT, Dl, Dm, Dn, oU, Do, Dp, Dq, fh, oV, Dr, Ds, Dt int32
	var Du, bY, Dv, fi, oW, oX, Dw, Dx, Dy, oY, oZ, aT, o0, Dz, DA, DB int32
	var o1, DC, DD, DE, o2, DF, DG, DH, fj, o3, DI, DJ, DK, DL, bZ, DM int32
	var fk, o4, o5, DN, DO, DP, o6, o7, aE, i5, o8, DQ, DR, DS, o9, DT int32
	var DU, DV, fl, pa, DW, DX, DY, DZ, b0, D0, fm, pb, pc, D1, D2, D3 int32
	var pd, pe, bn, pf, D4, D5, D6, pg, D7, D8, D9, fn, ph, Ea, Eb, Ec int32
	var Ed, b1, Ee, fo, pi, pj, Ef, Eg, Eh, pk, pl, pm, Ei, Ej, fp, Ek int32
	var El, dU, pn, po, pp, pq, Em, En, Eo, pr, ps, am, hR, pt, Ep, Eq int32
	var Er, pu, Es, Et, Eu, pv, Ev, Ew, Ex, fq, pw, Ey, Ez, EA, EB, b2 int32
	var EC, fr, px, py, ED, EE, EF, pz, pA, aU, pB, EG, EH, EI, pC, EJ int32
	var EK, EL, pD, EM, EN, EO, fs, pE, EP, EQ, ER, ES, b3, ET, ft, pF int32
	var pG, EU, EV, EW, pH, pI, pJ, EX, EY, fu, EZ, E0, dV, pK, pL, pM int32
	var pN, E1, E2, E3, pO, pP, ag, fv, pQ, E4, E5, E6, pR, E7, E8, E9 int32
	var pS, Fa, Fb, Fc, fw, pT, Fd, Fe, Ff, Fg, aF, Fh, Fi, Fj, pU, i6 int32
	var Fk, pV, Fl, Fm, Fn, fx, i7, pW, Fo, Fp, Fq, pX, pY, Fr, Fs, b4 int32
	var Ft, pZ, Fu, p0, Fv, Fw, cy, p1, p2, p3, ab, p4, p5, p6, i, i8 int32
	var p7, p8, t, i9, ja, p9, Fx, Fy, g, qa, qb, qc, qd, qe, Fz, FA int32
	var qf, qg, FB, FC, qh, qi, qj, FD, FE, qk, jb, aV, ql, FF, FG, FH int32
	var qm, FI, FJ, FK, qn, FL, FM, FN, fy, qo, FO, FP, FQ, FR, bo, FS int32
	var fz, FT, FU, FV, qp, FW, FX, qq, qr, qs, qt, aW, qu, qv, qw, FY int32
	var FZ, F0, qx, qy, F1, F2, F3, qz, fA, F4, F5, F6, F7, bp, F8, fB int32
	var F9, Ga, Gb, qA, Gc, Gd, qB, qC, qD, qE, bq, qF, qG, Ge, Gf, Gg int32
	var qH, Gh, Gi, Gj, fC, qI, Gk, Gl, Gm, Gn, br, Go, fD, Gp, Gq, Gr int32
	var qJ, Gs, Gt, qK, qL, qM, qN, aX, qO, qP, qQ, Gu, Gv, Gw, qR, qS int32
	var Gx, Gy, Gz, qT, fE, GA, GB, GC, GD, bs, GE, fF, GF, GG, GH, qU int32
	var GI, GJ, qV, qW, qX, qY, aY, qZ, q0, GK, GL, GM, q1, GN, GO, GP int32
	var q2, GQ, GR, GS, fG, q3, GT, GU, GV, GW, bt, GX, fH, GY, GZ, G4 int32
	var q4, G9, Ha, q5, q6, q7, q8, ah, q9, ra, rb, Hb, Hc, Hd, rc, rd int32
	var He, Hf, Hg, re, rf, Hh, Hi, Hj, rg, rh, Hk, Hl, Hm, fI, Hn, Ho int32
	var Hp, Hq, bu, Hr, Hs, jc, ri, fJ, cz, rj, rk, Ht, Hu, Hv, rl, Hw int32
	var Hx, rm, rn, jd, je, ro, rp, bv, rq, rr, Hy, Hz, HA, jf, rs, HB int32
	var HC, HD, fK, HE, HF, HG, HH, cA, HI, fL, rt, HJ, HK, cB, ru, rv int32
	var rw, HL, HM, HN, rx, HO, HP, ry, rz, rA, rB, bw, rC, rD, rE, HQ int32
	var HR, HS, jg, rF, HT, HU, HV, fM, HW, HX, HY, HZ, b5, H0, fN, cC int32
	var jh, rG, rH, H1, H2, H3, rI, H4, H5, rJ, rK, rL, rM, bx, rN, rO int32
	var H6, H7, H8, rP, H9, Ia, Ib, fO, Ic, Id, Ie, If, cD, Ig, fP, Ih int32
	var Ii, cE, rQ, rR, Ij, Ik, Il, rS, Im, In, rT, rU, rV, rW, b6, rX int32
	var rY, rZ, Io, Ip, Iq, ji, fQ, Ir, Is, It, Iu, by, Iv, fR, Iw, Ix int32
	var Iy, r0, Iz, IA, r1, r2, r3, r4, IB, IC, cF, ID, r5, r6, IE, IF int32
	var IG, r7, r8, r9, sa, sb, sc, sd, se, IH, II, aZ, IJ, IK, IL, IM int32
	var sf, sg, sh, si, sj, a0, sk, IN, IO, IP, sl, IQ, IR, IS, sm, IT int32
	var IU, IV, fS, sn, IW, IX, IY, IZ, b7, I0, fT, so, sp, I1, I2, I3 int32
	var sq, sr, hS, I4, ss, I5, I6, w, jj, a1, st, I7, I8, I9, su, Ja int32
	var Jb, Jc, sv, Jd, Je, Jf, fU, sw, Jg, Jh, Ji, Jj, bz, Jk, fV, Jl int32
	var Jm, Jn, sx, Jo, Jp, sy, sz, sA, Jq, Jr, cG, b8, sB, sC, Js, Jt int32
	var Ju, jk, fW, Jv, Jw, Jx, Jy, cH, Jz, fX, cI, sD, sE, sF, sG, sH int32
	var JA, JB, JC, sI, JD, JE, sJ, sK, sL, sM, a2, sN, JF, JG, JH, sO int32
	var JI, JJ, JK, sP, JL, JM, JN, fY, sQ, JO, JP, JQ, JR, bA, JS, fZ int32
	var JT, JU, JV, sR, JW, JX, sS, sT, sU, sV, sW, JY, JZ, J0, cJ, J1 int32
	var sX, sY, J2, J3, J4, sZ, s0, s1, s2, s3, s4, J5, J6, f0, J7, J8 int32
	var dW, s5, s6, s7, s8, J9, Ka, Kb, s9, ta, aG, jl, tb, Kc, Kd, Ke int32
	var tc, Kf, Kg, Kh, f1, td, Ki, Kj, Kk, Kl, b9, Km, f2, te, tf, Kn int32
	var Ko, Kp, tg, th, Kq, Kr, dX, ti, tj, Ks, Kt, Ku, tk, tl, a3, tm int32
	var Kv, Kw, Kx, tn, Ky, Kz, KA, to, KB, KC, KD, f3, tp, KE, KF, KG int32
	var KH, ca, KI, f4, tq, tr, KJ, KK, KL, ts, tt, an, hT, tu, KM, KN int32
	var KO, tv, KP, KQ, KR, tw, KS, KT, KU, f5, tx, KV, KW, KX, KY, cb int32
	var KZ, f6, ty, tz, K0, K1, K2, tA, tB, tC, hU, K3, tD, K4, K5, y int32
	var bB, tE, tF, K6, K7, K8, K9, La, Lb, tG, Lc, Ld, tH, tI, tJ, aH int32
	var jm, tK, Le, Lf, Lg, tL, Lh, Li, Lj, f7, tM, Lk, Ll, Lm, Ln, bC int32
	var Lo, f8, Lp, Lq, Lr, tN, Ls, Lt, tO, tP, tQ, tR, jn, Lu, Lv, a4 int32
	var Lw, Lx, Ly, Lz, tS, tT, tU, tV, tW, tX, a5, tY, tZ, t0, LA, LB int32
	var LC, t1, t2, LD, LE, LF, t3, f9, LG, LH, LI, LJ, bD, LK, ga, LL int32
	var LM, LN, t4, LO, LP, t5, t6, t7, t8, t9, LQ, LR, LS, aI, LT, jo int32
	var LU, LV, cc, LW, ua, LX, ub, LY, LZ, cK, uc, ud, ue, uf, ug, L0 int32
	var cL, uh, gb, ui, uj, uk, ul, um, jp, jq, jr, js, aJ, dY, un, uo int32
	var up, uq, L3, L5, L7, ur, us, ut, uu, uv, uw, Ma, Mb, dZ, jt, ju int32
	var Mc, Md, cM, ux, d0, uy, uz, uA, uB, uC, jv, uD, uE, uF, uG, uH int32
	var uI, uJ, uK, Me, Mf, Mg, uL, uM, uN, Mh, Mi, gc, Mj, Mk, d1, uO int32
	var uP, jw, uQ, Ml, Mm, Mn, uR, uS, Mo, Mp, bE, Mq, Mr, cN, Ms, Mt int32
	var d2, d3, uT, uU, uV, uW, d4, uX, uY, uZ, u0, u1, u2, ac, u3, u4 int32
	var u5, x, u6, u7, A, jx, u8, Mu, Mv, j, u9, va, Mw, Mx, vb, vc int32
	var hV, aK, vd, ve, My, Mz, MA, vf, MB, MC, MD, gd, vg, ME, MF, MG int32
	var MH, bF, MI, ge, MJ, MK, ML, vh, MM, MN, vi, vj, vk, vl, MO, MP int32
	var a6, gf, ao, vm, vn, vo, MQ, MR, MS, vp, vq, MT, MU, MV, vr, vs int32
	var MW, MX, MY, jy, gg, MZ, M0, M1, M2, cO, M3, gh, cP, vt, vu, vv int32
	var vw, M4, M5, M6, vx, M7, M8, vy, vz, vA, vB, M9, Na, a7, jz, Nb int32
	var Nc, d5, hW, Nd, vC, Ne, cQ, vD, cR, vE, vF, vG, vH, a8, gi, vI int32
	var vJ, Nf, Ng, Nh, vK, vL, Ni, Nj, Nk, vM, vN, Nl, Nm, Nn, jA, gj int32
	var No, Np, Nq, Nr, cS, Ns, gk, gl, vO, vP, vQ, vR, cT, vS, vT, vU int32
	var vV, Nt, Nu, Nv, vW, Nw, Nx, vX, vY, vZ, v0, ap, v1, hX, v2, Ny int32
	var Nz, NA, v3, v4, NB, NC, ND, v5, v6, NE, NF, NG, jB, gm, NH, NI int32
	var NJ, NK, bG, NL, gn, NM, NN, NO, v7, NP, NQ, v8, v9, wa, wb, NR int32
	var NS, cU, wc, NT, wd, we, NU, NV, NW, wf, wg, wh, wi, wj, wk, wl int32
	var wm, cd, wn, NX, NY, NZ, wo, N0, N1, N2, wp, N3, N4, N5, wq, wr int32
	var cV, cW, cX, ws, wt, wu, wv, ww, wx, wy, wz, wA, wB, hY, jC, wC int32
	var gp, gq, gr, gs, cY, cZ, c0, c1, c2, wD, wE, wF, wG, wH, wI, wJ int32
	var hZ, h0, h1, h2, wK, c3, c4, gt, gu, gv, gw, jD, u, v, wL, jE int32
	var jF, wM, jG, jH, jI, jJ, wN, wO, jK, jL, jM, jN, jO, wP, jP, jQ int32
	var jR, wQ, wR, wS, bH, bI, bJ, wT, wU, wV, wW, ce, cf, cg, wX, aq int32
	var ar, as, d6, d7, d8, d9, wY, wZ, w0, w1, jS, w2, w3, h3, h4, h5 int32
	var ea, gx, gy, gz, gA, c5, eb, ec, ed, ee, w4, a9, ba, bb, aL, aM int32
	var aN, aO, ch, ci, ef, eg, eh, ei, w5, w6, w7, w8, w9, xa, xb, xc int32
	var xd, xe, xf, gB, c6, c7, c8, xg, xh, xi, xj, jT, ej, ek, el, em int32
	var en, eo, ep, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt, xu, B, z int32
	var C, D, E, F, G, H, I, J, K, xv, xw, jU, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, xx, xy, gC, gD, gE, gF, gG, gH, gI int32
	var gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY int32
	var gZ, xz, xA, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, h6, h7 int32
	var h8, h9, ia, ib, ic, id, ie, ig, ih, xB, xC, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, xD int32
	var xE, eB, eC, eD, eE, eF, eG, eH, eI, eJ, at, au, av, aw, ax, ay int32
	var az, aA, aB, xF, xG, eK, eL, eM, eN, eO, eP, eQ, eR, k, l, n int32
	var o, p, q, r, s, xH, xI, hl, hm, hn, ho, hp, hq, hr, eS, eT int32
	var eU, eV, eW, eX, eY, xJ, xK, eZ, e0, e1, e2, e3, e4, bK, bL, bM int32
	var bN, bO, bP, xL, xM, hs, ht, hu, hv, hw, W, X, Y, Z, aa, xN int32
	var xO, c9, da, db, dc, xP, xQ, xR, N6, N7, N8, jV, jW, xS, xT, xU int32
	var xV, xW, e, d, f, N9, xX, Oa, Ob, jX, xY, ii, Oc, xZ, x0, Od int32
	var Oe, Of, Og, bQ, Oh, Oi, x1, jY, jZ int32
	var Oj, Ok, Ol, Om, On int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yb, C0, De, Dv, DM, D0, Ee, EC, ET, Fh, FS, F8, Go, GE, GX, Hr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = HI, H0, Ig, Iv, ID, I0, Jk, Jz, JS, J1, Km, KI, KZ, Lo, LK, LT
	_, _, _, _, _ = MI, M3, Ns, NL, NT
	x2 = m.G0
	b = x2 - 256
	m.G0 = b
	x3 = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[267])))
	if j0 == 0 {
		goto dX
	}
	if j0 != l0 {
		goto dY
	}
	jY = 0
	jZ = b
aR:
	m.G0 = jZ + 256
	return jY
dX:
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j1 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j1 + 1
dZ:
	j2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[267]))) = l0
	hx = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[268]))) = hx
	ij = 0
	if hx != 0 {
		goto d0
	}
	e = ij
	d = b
	f = 1
a:
	N9 = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[267])))
	if xX == 0 {
		goto d1
	}
	Oa = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[268])))
	if e^1|base.B2i32(Ob == 0) != 0 {
		ii = xX
		goto d2
	}
	jX = m.G1
	Fn4108(m, jX+15486, f, jX+1242)
	a = m.M
	xY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[267])))
	if xY == 0 {
		bQ = d
		goto l
	}
	ii = xY
d2:
	Oc = m.G1
	*(*int32)(unsafe.Add(a, uint32(Oc)+uint32(_consts[267]))) = 0
	xZ = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < xZ {
		bQ = d
		goto l
	}
	x0 = xZ + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = x0
	if x0 != 0 {
		bQ = d
		goto l
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
	bQ = d
l:
	Oh = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[267])))
	if Oi != 0 {
		goto d3
	}
	x1 = -1
d4:
	jY = x1
	jZ = bQ
	goto aR
dY:
	x4 = m.G1
	x5 = m.G6
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)))
	m.Env.PyErr_SetString(m, x6, x4+100839)
	a = m.M
	jY = -1
	jZ = b
	goto aR
d0:
	j3 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < j3 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = j3 + 1
d5:
	j4 = m.G1
	j5 = m.Env.PyImport_AddModuleRef(m, j4+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[269]))) = j5
	if j5 == 0 {
		e = ij
		d = b
		f = 1
		goto a
	}
	j6 = m.G1
	j7 = m.Env.PyImport_AddModuleRef(m, j6+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[270]))) = j7
	if j7 == 0 {
		e = ij
		d = b
		f = 1
		goto a
	}
	j8 = 0
	ik = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[267])))
	x8 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[269])))
	x9 = m.Env.PyObject_SetAttrString(m, x7, ik+79008, x8)
	a = m.M
	if !(j8 <= x9) {
		e = j8
		d = b
		f = 1
		goto a
	}
	ya = m.G7
	il = *(*int32)(unsafe.Add(a, uint32(ya)))
	if il&-65536 == 51314688 {
		goto d6
	}
	j9 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(il) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(il)>>(uint(j9)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	im = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = im + 15491
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = im + 43003
	ka = b + 48
	yb = m.Env.PyOS_snprintf(m, ka, int32(200), im+57353, b+j9)
	a = m.M
	kb = 1
	in = 0
	yc = m.Env.PyErr_WarnEx(m, in, ka, kb)
	a = m.M
	if yc < in {
		e = in
		d = b
		f = kb
		goto a
	}
d6:
	kc = 0
	yd = m.G1
	kd = m.Env.PyTuple_New(m, kc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[271]))) = kd
	if kd == 0 {
		e = kc
		d = b
		f = 1
		goto a
	}
	ke = 0
	kf = m.G1
	kg = m.Env.PyBytes_FromStringAndSize(m, kf+104795, ke)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[272]))) = kg
	if kg == 0 {
		e = ke
		d = b
		f = 1
		goto a
	}
	kh = 0
	ki = m.G1
	kj = m.Env.PyUnicode_FromStringAndSize(m, ki+104795, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[273]))) = kj
	if kj == 0 {
		e = kh
		d = b
		f = 1
		goto a
	}
	io = 0
	ai = m.Env.PyBytes_FromStringAndSize(m, io, int32(6582))
	a = m.M
	if ai == io {
		e = io
		d = b
		f = 1
		goto a
	}
	e5 = ai + 16
	kk = 0
	kl = kk
	ip = kk
d7:
	ye = m.G1
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(ye+312384+ip))))
	dd = kl
	hy = yf | 65280
	cj = ip + 1
d8:
	if hy&1 == 0 {
		goto d9
	}
	yg = m.G1
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(yg+312384+cj))))
	*(*uint8)(unsafe.Add(a, uint32(e5+dd))) = uint8(yh)
	km = 1
	hA = dd + km
	hB = cj + km
ea:
	if 6582 <= uint32(hA) {
		goto eb
	}
	if hy&512 == 0 {
		kl = hA
		ip = hB
		goto d7
	}
	dd = hA
	hy = int32(uint32(hy) >> 1)
	cj = hB
	goto d8
eb:
	if hB != 4485 {
		goto ec
	}
	iu = 0
	iv = iu
	hC = iu
	iw = iu
ed:
	yl = m.G1
	ym = int32(*(*uint16)(unsafe.Add(a, uint32(yl+311216+hC))))
	kq = ym & 511
	kr = 0
	hD = m.Env.PyUnicode_DecodeUTF8(m, e5+iv, kq, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hD
	if hD == kr {
		hE = hD
		goto aS
	}
	if uint32(iw) < 48 {
		hE = hD
		goto aS
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	yn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	hE = yn
aS:
	if hE != 0 {
		goto ee
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ks {
		goto aT
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kt
	if kt != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aT:
	xW = 1
ef:
	e = 0
	d = b
	f = xW
	goto a
d9:
	kn = cj + 2
	yi = m.G1
	ko = yi + 312384 + cj
	kp = int32(*(*int8)(unsafe.Add(a, uint32(ko))))
	iq = kp & 255
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(ko+1))))
	if kp <= -1 {
		goto eg
	}
	ir = kn
	hz = e6
	is = iq
aU:
	it = hz + 3
	if it == 0 {
		goto eh
	}
	base.MemoryCopy(m, e5+dd, e5+(dd-(is+hz))+-3, it)
eh:
	hA = it + dd
	hB = ir
	goto ea
eg:
	if !(base.I32_extend8_s(e6) < 0) {
		ir = kn
		hz = e6 & 31
		is = e6<<2&384 + iq
		goto aU
	}
	yj = m.G1
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(yj+312384+cj+2))))
	ir = cj + 3
	hz = yk
	is = e6<<7&16256 + iq
	goto aU
aV:
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	e = xU
	d = b
	f = xV
	goto a
ec:
	N6 = m.G1
	N7 = m.G6
	N8 = *(*int32)(unsafe.Add(a, uint32(N7)))
	m.Env.PyErr_SetString(m, N8, N6+56996)
	a = m.M
	jV = 1
	jW = 0
	xS = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < xS {
		e = jW
		d = b
		f = jV
		goto a
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = xT
	if xT != 0 {
		e = jW
		d = b
		f = jV
		goto a
	}
	xU = jW
	xV = jV
	goto aV
ei:
	ix = ku
	hF = -128
ej:
	kw = m.G1
	yp = int32(*(*uint16)(unsafe.Add(a, uint32(kw+312256+hF+128))))
	kx = yp & 511
	ky = m.Env.PyBytes_FromStringAndSize(m, e5+ix, kx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kw+823428+hF+1460))) = ky
	if ky != 0 {
		goto ek
	}
	iy = 1
	iz = 0
	kz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kz {
		e = iz
		d = b
		f = iy
		goto a
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kA
	if kA == 0 {
		xU = iz
		xV = iy
		goto aV
	}
	e = iz
	d = b
	f = iy
	goto a
ee:
	yo = m.G1
	*(*int32)(unsafe.Add(a, uint32(yo+823428+hC+292))) = hE
	ku = iv + kq
	kv = iw + 1
	if kv != 260 {
		iv = ku
		hC = hC + 4
		iw = kv
		goto ed
	}
	goto ei
el:
	kC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kC {
		goto aW
	}
	kD = kC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = kD
	if kD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aW:
	iA = 292
em:
	iB = 1
	yq = m.G1
	yr = *(*int32)(unsafe.Add(a, uint32(yq+823428+iA)))
	ys = m.Env.PyObject_Hash(m, yr)
	a = m.M
	if ys == -1 {
		xW = iB
		goto ef
	}
	kE = iA + 4
	if kE != 1460 {
		iA = kE
		goto em
	}
	hG = 0
	yt = m.G1
	kF = m.Env.PyLong_FromLong(m, hG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[274]))) = kF
	if kF == hG {
		e = hG
		d = b
		f = iB
		goto a
	}
	yu = m.G1
	kG = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[275]))) = kG
	if kG == 0 {
		e = hG
		d = b
		f = iB
		goto a
	}
	yv = m.Env.PyErr_Occurred(m)
	a = m.M
	if yv != 0 {
		goto g
	}
	yw = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = yw
	kH = 1
	e7 = m.Env.PyTuple_Pack(m, kH, b)
	a = m.M
	if e7 == 0 {
		goto en
	}
	kI = m.G1
	kJ = Fn4089(m, 0, kI+700608, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[276]))) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < kK {
		kM = kJ
		goto eo
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = kL
	if kL != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
ep:
	yx = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[276])))
	kM = yy
eo:
	if kM != 0 {
		goto aX
	}
en:
	yz = m.Env.PyErr_Occurred(m)
	a = m.M
	if yz == 0 {
		goto aX
	}
	e = kH
	d = b
	f = 1
	goto a
ek:
	kB = hF + 4
	if kB != 0 {
		ix = ix + kx
		hF = kB
		goto ej
	}
	goto el
g:
	xR = 1
	e = xR
	d = b
	f = xR
	goto a
aX:
	yA = m.Env.PyErr_Occurred(m)
	a = m.M
	if yA != 0 {
		goto g
	}
	yB = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[277])))
	if yC == 0 {
		goto eq
	}
	iC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[267])))
	yE = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[278])))
	yF = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[279])))
	yG = m.Env.PyObject_SetAttr(m, yD, yE, yF)
	a = m.M
	if yG < 0 {
		goto g
	}
eq:
	iD = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if iD == 0 {
		goto g
	}
	yH = m.G1
	yI = m.Env.PyDict_GetItemString(m, iD, yH+15491)
	a = m.M
	if yI != 0 {
		goto er
	}
	kN = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[267])))
	yK = m.Env.PyDict_SetItemString(m, iD, kN+15491, yJ)
	a = m.M
	if yK < 0 {
		goto g
	}
er:
	yL = Fn4090(m)
	a = m.M
	if yL < 0 {
		goto g
	}
	yM = Fn4091(m)
	a = m.M
	if yM < 0 {
		goto g
	}
	yN = Fn4092(m)
	a = m.M
	if yN < 0 {
		goto g
	}
	yO = Fn4093(m)
	a = m.M
	if yO < 0 {
		goto g
	}
	yP = Fn4094(m)
	a = m.M
	if yP < 0 {
		goto g
	}
	c = 1
	yQ = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[280])))
	hH = 0
	de = Fn4095(m, yR, hH, hH, hH, hH)
	a = m.M
	if de == 0 {
		e = c
		d = b
		f = 8
		goto a
	}
	kO = 0
	kP = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[268])))
	yT = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[280])))
	yU = m.Env.PyDict_SetItem(m, yS, yT, de)
	a = m.M
	if kO <= yU {
		goto es
	}
	c6 = 8
	c7 = de
	c8 = kO
r:
	xg = c6
	xh = c7
	xi = c8
	xj = 0
et:
	jT = 0
	ej = xg
	ek = xh
	el = jT
	em = xi
	en = jT
	eo = xj
	ep = jT
x:
	xk = 0
	xl = ej
	xm = ek
	xn = el
	xo = em
	xp = en
	xq = eo
	xr = ep
	xs = xk
	xt = xk
eu:
	xu = 0
	B = xl
	z = xm
	C = xn
	D = xo
	E = xp
	F = xu
	G = xq
	H = xr
	I = xu
	J = xs
	K = xt
d:
	xv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < xv {
		goto aY
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = xw
	if xw != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aY:
	jU = 0
	if F == jU {
		gC = c
		gD = b
		gE = B
		gF = C
		gG = D
		gH = E
		gI = G
		gJ = H
		gK = I
		gL = J
		gM = K
		gN = jU
		goto S
	}
	eq = B
	er = C
	es = D
	et = E
	eu = F
	ev = G
	ew = H
	ex = I
	ey = J
	ez = K
	eA = jU
T:
	xx = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < xx {
		gC = c
		gD = b
		gE = eq
		gF = er
		gG = es
		gH = et
		gI = ev
		gJ = ew
		gK = ex
		gL = ey
		gM = ez
		gN = eA
		goto S
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = xy
	if xy != 0 {
		gC = c
		gD = b
		gE = eq
		gF = er
		gG = es
		gH = et
		gI = ev
		gJ = ew
		gK = ex
		gL = ey
		gM = ez
		gN = eA
		goto S
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
	gC = c
	gD = b
	gE = eq
	gF = er
	gG = es
	gH = et
	gI = ev
	gJ = ew
	gK = ex
	gL = ey
	gM = ez
	gN = eA
S:
	if gK == 0 {
		g0 = gC
		g1 = gD
		g2 = gE
		g3 = gF
		g4 = gG
		g5 = gH
		g6 = gI
		g7 = gJ
		g8 = gL
		g9 = gM
		ha = gN
		goto U
	}
	gO = gC
	gP = gD
	gQ = gE
	gR = gF
	gS = gG
	gT = gH
	gU = gI
	gV = gJ
	gW = gK
	gX = gL
	gY = gM
	gZ = gN
aZ:
	xz = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < xz {
		g0 = gO
		g1 = gP
		g2 = gQ
		g3 = gR
		g4 = gS
		g5 = gT
		g6 = gU
		g7 = gV
		g8 = gX
		g9 = gY
		ha = gZ
		goto U
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = xA
	if xA != 0 {
		g0 = gO
		g1 = gP
		g2 = gQ
		g3 = gR
		g4 = gS
		g5 = gT
		g6 = gU
		g7 = gV
		g8 = gX
		g9 = gY
		ha = gZ
		goto U
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
	g0 = gO
	g1 = gP
	g2 = gQ
	g3 = gR
	g4 = gS
	g5 = gT
	g6 = gU
	g7 = gV
	g8 = gX
	g9 = gY
	ha = gZ
U:
	if g9 == 0 {
		hb = g0
		hc = g1
		hd = g2
		he = g3
		hf = g4
		hg = g5
		hh = g6
		hi = g7
		hj = g8
		hk = ha
		goto V
	}
	h6 = g0
	h7 = g1
	h8 = g2
	h9 = g3
	ia = g4
	ib = g5
	ic = g6
	id = g7
	ie = g8
	ig = g9
	ih = ha
ev:
	xB = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < xB {
		hb = h6
		hc = h7
		hd = h8
		he = h9
		hf = ia
		hg = ib
		hh = ic
		hi = id
		hj = ie
		hk = ih
		goto V
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = xC
	if xC != 0 {
		hb = h6
		hc = h7
		hd = h8
		he = h9
		hf = ia
		hg = ib
		hh = ic
		hi = id
		hj = ie
		hk = ih
		goto V
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
	hb = h6
	hc = h7
	hd = h8
	he = h9
	hf = ia
	hg = ib
	hh = ic
	hi = id
	hj = ie
	hk = ih
V:
	if hj == 0 {
		eB = hb
		eC = hc
		eD = hd
		eE = he
		eF = hf
		eG = hg
		eH = hh
		eI = hi
		eJ = hk
		goto C
	}
	bc = hb
	bd = hc
	be = hd
	bf = he
	bg = hf
	bh = hg
	bi = hh
	bj = hi
	bk = hj
	bl = hk
o:
	xD = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < xD {
		eB = bc
		eC = bd
		eD = be
		eE = bf
		eF = bg
		eG = bh
		eH = bi
		eI = bj
		eJ = bl
		goto C
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = xE
	if xE != 0 {
		eB = bc
		eC = bd
		eD = be
		eE = bf
		eF = bg
		eG = bh
		eH = bi
		eI = bj
		eJ = bl
		goto C
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	eB = bc
	eC = bd
	eD = be
	eE = bf
	eF = bg
	eG = bh
	eH = bi
	eI = bj
	eJ = bl
C:
	if eE == 0 {
		eK = eB
		eL = eC
		eM = eD
		eN = eF
		eO = eG
		eP = eH
		eQ = eI
		eR = eJ
		goto D
	}
	at = eB
	au = eC
	av = eD
	aw = eE
	ax = eF
	ay = eG
	az = eH
	aA = eI
	aB = eJ
j:
	xF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < xF {
		eK = at
		eL = au
		eM = av
		eN = ax
		eO = ay
		eP = az
		eQ = aA
		eR = aB
		goto D
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = xG
	if xG != 0 {
		eK = at
		eL = au
		eM = av
		eN = ax
		eO = ay
		eP = az
		eQ = aA
		eR = aB
		goto D
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	eK = at
	eL = au
	eM = av
	eN = ax
	eO = ay
	eP = az
	eQ = aA
	eR = aB
D:
	if eO == 0 {
		hl = eK
		hm = eL
		hn = eM
		ho = eN
		hp = eP
		hq = eQ
		hr = eR
		goto W
	}
	k = eK
	l = eL
	n = eM
	o = eN
	p = eO
	q = eP
	r = eQ
	s = eR
b:
	xH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < xH {
		hl = k
		hm = l
		hn = n
		ho = o
		hp = q
		hq = r
		hr = s
		goto W
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = xI
	if xI != 0 {
		hl = k
		hm = l
		hn = n
		ho = o
		hp = q
		hq = r
		hr = s
		goto W
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	hl = k
	hm = l
	hn = n
	ho = o
	hp = q
	hq = r
	hr = s
W:
	if hq == 0 {
		eZ = hl
		e0 = hm
		e1 = hn
		e2 = ho
		e3 = hp
		e4 = hr
		goto E
	}
	eS = hl
	eT = hm
	eU = hn
	eV = ho
	eW = hp
	eX = hq
	eY = hr
X:
	xJ = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < xJ {
		eZ = eS
		e0 = eT
		e1 = eU
		e2 = eV
		e3 = eW
		e4 = eY
		goto E
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = xK
	if xK != 0 {
		eZ = eS
		e0 = eT
		e1 = eU
		e2 = eV
		e3 = eW
		e4 = eY
		goto E
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
	eZ = eS
	e0 = eT
	e1 = eU
	e2 = eV
	e3 = eW
	e4 = eY
E:
	if e3 == 0 {
		hs = eZ
		ht = e0
		hu = e1
		hv = e2
		hw = e4
		goto Y
	}
	bK = eZ
	bL = e0
	bM = e1
	bN = e2
	bO = e3
	bP = e4
s:
	xL = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < xL {
		hs = bK
		ht = bL
		hu = bM
		hv = bN
		hw = bP
		goto Y
	}
	xM = xL + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = xM
	if xM != 0 {
		hs = bK
		ht = bL
		hu = bM
		hv = bN
		hw = bP
		goto Y
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
	hs = bK
	ht = bL
	hu = bM
	hv = bN
	hw = bP
Y:
	if hv == 0 {
		c9 = hs
		da = ht
		db = hu
		dc = hw
		goto Z
	}
	W = hs
	X = ht
	Y = hu
	Z = hv
	aa = hw
e:
	xN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < xN {
		c9 = W
		da = X
		db = Y
		dc = aa
		goto Z
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = xO
	if xO != 0 {
		c9 = W
		da = X
		db = Y
		dc = aa
		goto Z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	c9 = W
	da = X
	db = Y
	dc = aa
Z:
	if dc == 0 {
		e = c9
		d = da
		f = db
		goto a
	}
	xP = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < xP {
		e = c9
		d = da
		f = db
		goto a
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = xQ
	if xQ != 0 {
		e = c9
		d = da
		f = db
		goto a
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
	e = c9
	d = da
	f = db
	goto a
es:
	kQ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kQ {
		goto a0
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = kR
	if kR != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
a0:
	e8 = 0
	yV = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[281])))
	df = Fn4095(m, yW, e8, e8, e8, e8)
	a = m.M
	if df == 0 {
		e = c
		d = b
		f = 9
		goto a
	}
	kS = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[268])))
	yY = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[281])))
	yZ = m.Env.PyDict_SetItem(m, yX, yY, df)
	a = m.M
	if !(0 <= yZ) {
		c6 = 9
		c7 = df
		c8 = e8
		goto r
	}
	kT = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kT {
		goto a1
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = kU
	if kU != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
a1:
	e9 = 0
	y0 = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[282])))
	dg = Fn4095(m, y1, e9, e9, e9, e9)
	a = m.M
	if dg == 0 {
		e = c
		d = b
		f = 10
		goto a
	}
	kV = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[268])))
	y3 = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[282])))
	y4 = m.Env.PyDict_SetItem(m, y2, y3, dg)
	a = m.M
	if !(0 <= y4) {
		c6 = 10
		c7 = dg
		c8 = e9
		goto r
	}
	kW = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < kW {
		goto a2
	}
	kX = kW + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = kX
	if kX != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
a2:
	fa = 0
	y5 = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[283])))
	dh = Fn4095(m, y6, fa, fa, fa, fa)
	a = m.M
	if dh == 0 {
		e = c
		d = b
		f = 11
		goto a
	}
	kY = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[268])))
	y8 = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[283])))
	y9 = m.Env.PyDict_SetItem(m, y7, y8, dh)
	a = m.M
	if !(0 <= y9) {
		c6 = 11
		c7 = dh
		c8 = fa
		goto r
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < kZ {
		goto a3
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = k0
	if k0 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
a3:
	hI = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = za
	zb = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zb
	zc = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zc
	iE = 0
	zd = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[287])))
	aj = Fn4095(m, zd, b+48, 3, iE, iE)
	a = m.M
	if aj == 0 {
		e = c
		d = b
		f = 12
		goto a
	}
	iF = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[286])))
	k2 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[285])))
	di = 12
	k3 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[284])))
	dj = Fn4096(m, aj, k3)
	a = m.M
	if dj == 0 {
		c6 = di
		c7 = aj
		c8 = iE
		goto r
	}
	k4 = 0
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[268])))
	zg = m.Env.PyDict_SetItem(m, zf, k3, dj)
	a = m.M
	if zg < k4 {
		ef = di
		eg = aj
		eh = k4
		ei = dj
		goto t
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < k5 {
		goto a4
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = k6
	if k6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
a4:
	dk = Fn4096(m, aj, k2)
	a = m.M
	if dk == 0 {
		ch = di
		ci = aj
		goto m
	}
	k7 = 0
	zh = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[268])))
	zj = m.Env.PyDict_SetItem(m, zi, k2, dk)
	a = m.M
	if zj < k7 {
		ef = di
		eg = aj
		eh = k7
		ei = dk
		goto t
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < k8 {
		goto a5
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = k9
	if k9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
a5:
	dl = Fn4096(m, aj, k1)
	a = m.M
	if dl == 0 {
		ch = di
		ci = aj
		goto m
	}
	la = 0
	zk = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[268])))
	zm = m.Env.PyDict_SetItem(m, zl, k1, dl)
	a = m.M
	if zm < la {
		aL = di
		aM = aj
		aN = dl
		aO = la
		goto h
	}
	lb = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < lb {
		goto a6
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = lc
	if lc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
a6:
	ld = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ld {
		goto a7
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = le
	if le != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
a7:
	hJ = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zn
	zo = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zo
	zp = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zp
	iG = 0
	zq = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[291])))
	ak = Fn4095(m, zq, b+48, 3, iG, iG)
	a = m.M
	if ak != 0 {
		goto ew
	}
	e = c
	d = b
	f = 13
	goto a
a8:
	gB = 0
	B = xa
	z = xb
	C = gB
	D = xc
	E = gB
	F = xd
	G = xe
	H = xf
	I = gB
	J = gB
	K = gB
	goto d
a9:
	xa = w5
	xb = w6
	xc = w7
	xd = w8
	xe = w9
	xf = 0
	goto a8
t:
	w5 = ef
	w6 = eg
	w7 = eh
	w8 = ei
	w9 = 0
	goto a9
m:
	c6 = ch
	c7 = ci
	c8 = 0
	goto r
h:
	w5 = aL
	w6 = aM
	w7 = 0
	w8 = aN
	w9 = aO
	goto a9
ew:
	iH = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[290])))
	lg = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[289])))
	dm = 13
	lh = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[288])))
	dn = Fn4096(m, ak, lh)
	a = m.M
	if dn == 0 {
		c6 = dm
		c7 = ak
		c8 = iG
		goto r
	}
	li = 0
	zr = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[268])))
	zt = m.Env.PyDict_SetItem(m, zs, lh, dn)
	a = m.M
	if zt < li {
		ef = dm
		eg = ak
		eh = li
		ei = dn
		goto t
	}
	lj = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < lj {
		goto ba
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = lk
	if lk != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
ba:
	do = Fn4096(m, ak, lg)
	a = m.M
	if do == 0 {
		ch = dm
		ci = ak
		goto m
	}
	ll = 0
	zu = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[268])))
	zw = m.Env.PyDict_SetItem(m, zv, lg, do)
	a = m.M
	if zw < ll {
		aL = dm
		aM = ak
		aN = do
		aO = ll
		goto h
	}
	lm = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lm {
		goto bb
	}
	ln = lm + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = ln
	if ln != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
bb:
	dp = Fn4096(m, ak, lf)
	a = m.M
	if dp == 0 {
		ch = dm
		ci = ak
		goto m
	}
	lo = 0
	zx = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[268])))
	zz = m.Env.PyDict_SetItem(m, zy, lf, dp)
	a = m.M
	if zz < lo {
		aL = dm
		aM = ak
		aN = dp
		aO = lo
		goto h
	}
	lp = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < lp {
		goto bc
	}
	lq = lp + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = lq
	if lq != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bc:
	lr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < lr {
		goto bd
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ls
	if ls != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bd:
	lt = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zA
	iI = 0
	zB = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[291])))
	ck = Fn4095(m, zB, b+48, 1, iI, iI)
	a = m.M
	if ck == 0 {
		e = 1
		d = b
		f = 14
		goto a
	}
	lu = 14
	zC = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[292])))
	dq = Fn4096(m, ck, zD)
	a = m.M
	if dq == 0 {
		a9 = lu
		ba = ck
		bb = iI
		goto i
	}
	lv = 0
	lw = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[268])))
	zF = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[293])))
	zG = m.Env.PyDict_SetItem(m, zE, zF, dq)
	a = m.M
	if zG < lv {
		aL = lu
		aM = ck
		aN = dq
		aO = lv
		goto h
	}
	lx = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lx {
		goto be
	}
	ly = lx + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = ly
	if ly != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
be:
	lz = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < lz {
		goto bf
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = lA
	if lA != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bf:
	lB = m.G1
	zH = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zH
	iJ = 0
	zI = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[295])))
	cl = Fn4095(m, zI, b+48, 1, iJ, iJ)
	a = m.M
	if cl != 0 {
		goto ex
	}
	e = 1
	d = b
	f = 15
	goto a
i:
	xg = a9
	xh = ba
	xi = 0
	xj = bb
	goto et
ex:
	lC = 15
	zJ = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[294])))
	dr = Fn4096(m, cl, lD)
	a = m.M
	if dr == 0 {
		a9 = lC
		ba = cl
		bb = iJ
		goto i
	}
	lE = 0
	zK = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[268])))
	zM = m.Env.PyDict_SetItem(m, zL, lD, dr)
	a = m.M
	if zM < lE {
		aL = lC
		aM = cl
		aN = dr
		aO = lE
		goto h
	}
	lF = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < lF {
		goto bg
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = lG
	if lG != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
bg:
	lH = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lH {
		goto bh
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = lI
	if lI != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bh:
	lJ = m.G1
	zN = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zN
	iK = 0
	zO = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[297])))
	cm = Fn4095(m, zO, b+48, 1, iK, iK)
	a = m.M
	if cm == 0 {
		e = 1
		d = b
		f = 16
		goto a
	}
	lK = 16
	zP = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[296])))
	ds = Fn4096(m, cm, lL)
	a = m.M
	if ds == 0 {
		a9 = lK
		ba = cm
		bb = iK
		goto i
	}
	lM = 0
	zQ = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[268])))
	zS = m.Env.PyDict_SetItem(m, zR, lL, ds)
	a = m.M
	if zS < lM {
		aL = lK
		aM = cm
		aN = ds
		aO = lM
		goto h
	}
	lN = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < lN {
		goto bi
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = lO
	if lO != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bi:
	lP = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < lP {
		goto bj
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lQ
	if lQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bj:
	lR = m.G1
	zT = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zT
	iL = 0
	zU = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[299])))
	cn = Fn4095(m, zU, b+48, 1, iL, iL)
	a = m.M
	if cn == 0 {
		e = 1
		d = b
		f = 17
		goto a
	}
	lS = 17
	zV = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[298])))
	dt = Fn4096(m, cn, lT)
	a = m.M
	if dt == 0 {
		a9 = lS
		ba = cn
		bb = iL
		goto i
	}
	lU = 0
	zW = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[268])))
	zY = m.Env.PyDict_SetItem(m, zX, lT, dt)
	a = m.M
	if zY < lU {
		aL = lS
		aM = cn
		aN = dt
		aO = lU
		goto h
	}
	lV = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < lV {
		goto bk
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = lW
	if lW != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bk:
	lX = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < lX {
		goto bl
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = lY
	if lY != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bl:
	lZ = m.G1
	zZ = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zZ
	iM = 0
	z0 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[301])))
	co = Fn4095(m, z0, b+48, 1, iM, iM)
	a = m.M
	if co == 0 {
		e = 1
		d = b
		f = 18
		goto a
	}
	l1 = 18
	z1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[300])))
	du = Fn4096(m, co, l2)
	a = m.M
	if du == 0 {
		a9 = l1
		ba = co
		bb = iM
		goto i
	}
	l3 = 0
	z2 = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[268])))
	z4 = m.Env.PyDict_SetItem(m, z3, l2, du)
	a = m.M
	if z4 < l3 {
		eb = l1
		ec = co
		ed = du
		ee = l3
		goto u
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < l4 {
		goto bm
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = l5
	if l5 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
bm:
	l6 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < l6 {
		goto bn
	}
	l7 = l6 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = l7
	if l7 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bn:
	cp = m.G1
	z5 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z5
	z6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z6
	Oj = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Oj
	z7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z7
	z8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z8
	z9 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z9
	Aa = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[308])))
	l8 = 0
	dv = Fn4095(m, Aa, b+48, 7, l8, l8)
	a = m.M
	if dv != 0 {
		goto ey
	}
	e = 1
	d = b
	f = 19
	goto a
u:
	w4 = 0
	xa = eb
	xb = ec
	xc = w4
	xd = ed
	xe = w4
	xf = ee
	goto a8
ey:
	dw = m.G1
	Ab = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ab
	Ac = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ac
	Ok = *(*int64)(unsafe.Add(a, uint32(dw)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Ok
	Ad = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ad
	Ae = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ae
	Af = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Af
	iN = 0
ez:
	l9 = *(*int32)(unsafe.Add(a, uint32(b+48+iN)))
	dx = Fn4096(m, dv, l9)
	a = m.M
	if dx == 0 {
		goto bo
	}
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[268])))
	Ai = m.Env.PyDict_SetItem(m, Ah, l9, dx)
	a = m.M
	if Ai < 0 {
		goto bo
	}
	ma = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ma {
		goto bp
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = mb
	if mb != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bp:
	mc = iN + 4
	if mc != 28 {
		iN = mc
		goto ez
	}
	md = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < md {
		goto bq
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = me
	if me != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
bq:
	cq = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Aj
	Ak = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ak
	Al = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Al
	Am = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Am
	Ol = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Ol
	An = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = An
	Ao = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[315])))
	mf = 0
	dy = Fn4095(m, Ao, b+48, 7, mf, mf)
	a = m.M
	if dy != 0 {
		goto eA
	}
	e = 1
	d = b
	f = 20
	goto a
y:
	c5 = 0
	eq = gx
	er = c5
	es = c5
	et = c5
	eu = gy
	ev = c5
	ew = c5
	ex = gz
	ey = c5
	ez = gA
	eA = c5
	goto T
F:
	ea = 0
	h6 = c
	h7 = b
	h8 = h3
	h9 = ea
	ia = ea
	ib = ea
	ic = ea
	id = ea
	ie = h4
	ig = h5
	ih = ea
	goto ev
br:
	h3 = 32
	h4 = w2
	h5 = w3
	goto F
bs:
	jS = 0
	k = c
	l = b
	n = wZ
	o = jS
	p = w0
	q = jS
	r = w1
	s = jS
	goto b
v:
	wY = 0
	k = c
	l = b
	n = d6
	o = d7
	p = d8
	q = wY
	r = wY
	s = d9
	goto b
f:
	d6 = aq
	d7 = 0
	d8 = ar
	d9 = as
	goto v
n:
	wX = 0
	eS = c
	eT = b
	eU = ce
	eV = wX
	eW = cf
	eX = cg
	eY = wX
	goto X
aa:
	ce = 91
	cf = 0
	cg = bm
	goto n
G:
	ce = 102
	cf = 0
	cg = aT
	goto n
ab:
	ce = 120
	cf = 0
	cg = bn
	goto n
H:
	wW = 0
	bK = c
	bL = b
	bM = 142
	bN = wW
	bO = aU
	bP = wW
	goto s
bt:
	ce = 171
	cf = wU
	cg = wV
	goto n
I:
	k = c
	l = b
	n = 176
	o = g
	p = t
	q = i
	r = aV
	s = 0
	goto b
k:
	wT = 0
	bc = c
	bd = b
	be = bH
	bf = wT
	bg = g
	bh = t
	bi = i
	bj = wT
	bk = bI
	bl = bJ
	goto o
bu:
	bH = 184
	bI = aW
	bJ = wS
	goto k
ac:
	k = c
	l = b
	n = 191
	o = g
	p = t
	q = i
	r = bq
	s = 0
	goto b
bv:
	bH = 198
	bI = aX
	bJ = wR
	goto k
J:
	k = c
	l = b
	n = 205
	o = g
	p = t
	q = i
	r = aY
	s = 0
	goto b
ad:
	wQ = 0
	bc = c
	bd = b
	be = jP
	bf = wQ
	bg = g
	bh = t
	bi = i
	bj = jQ
	bk = jR
	bl = wQ
	goto o
ae:
	wP = 0
	bc = c
	bd = b
	be = jM
	bf = jN
	bg = g
	bh = t
	bi = i
	bj = wP
	bk = jO
	bl = wP
	goto o
bw:
	jM = 242
	jN = rg
	jO = ah
	goto ae
af:
	at = c
	au = b
	av = 280
	aw = bv
	ax = g
	ay = t
	az = i
	aA = jL
	aB = 0
	goto j
ag:
	jP = 291
	jQ = jK
	jR = bw
	goto ad
ah:
	k = c
	l = b
	n = 297
	o = g
	p = t
	q = i
	r = bx
	s = 0
	goto b
bx:
	jP = 301
	jQ = wO
	jR = b6
	goto ad
ai:
	wN = 0
	k = c
	l = b
	n = jG
	o = jH
	p = jI
	q = jJ
	r = wN
	s = wN
	goto b
K:
	wM = 0
	bK = c
	bL = b
	bM = 307
	bN = wM
	bO = a0
	bP = wM
	goto s
L:
	jF = 0
	k = c
	l = b
	n = jj
	o = jF
	p = w
	q = a1
	r = jF
	s = jF
	goto b
by:
	jE = 0
	bc = c
	bd = b
	be = 321
	bf = cG
	bg = jE
	bh = w
	bi = jE
	bj = wL
	bk = b8
	bl = jE
	goto o
c:
	aq = u
	ar = v
	as = 0
	goto f
M:
	d6 = sM
	d7 = a2
	d8 = w
	d9 = 0
	goto v
z:
	jD = 0
	at = c
	au = b
	av = gt
	aw = gu
	ax = jD
	ay = gv
	az = jD
	aA = gw
	aB = jD
	goto j
N:
	W = c
	X = b
	Y = 358
	Z = a3
	aa = 0
	goto e
p:
	d6 = c3
	d7 = y
	d8 = c4
	d9 = 0
	goto v
O:
	wK = 0
	at = c
	au = b
	av = hZ
	aw = h0
	ax = y
	ay = h1
	az = wK
	aA = h2
	aB = wK
	goto j
bz:
	hZ = tZ
	h0 = a5
	h1 = wJ
	h2 = 0
	goto O
bA:
	d6 = 404
	d7 = wH
	d8 = wI
	d9 = 0
	goto v
bB:
	at = c
	au = b
	av = 404
	aw = A
	ax = x
	ay = wE
	az = wF
	aA = wG
	aB = 0
	goto j
q:
	wD = 0
	at = c
	au = b
	av = cY
	aw = cZ
	ax = c0
	ay = c1
	az = c2
	aA = wD
	aB = wD
	goto j
bC:
	cY = 416
	cZ = A
	c0 = x
	c1 = 0
	c2 = j
	goto q
bD:
	cY = 418
	cZ = A
	c0 = x
	c1 = 0
	c2 = j
	goto q
A:
	bc = c
	bd = b
	be = gp
	bf = A
	bg = x
	bh = 0
	bi = j
	bj = gq
	bk = gr
	bl = gs
	goto o
bE:
	wC = 0
	gp = jz
	gq = wC
	gr = a7
	gs = wC
	goto A
P:
	jC = 0
	eq = 418
	er = A
	es = x
	et = jC
	eu = cR
	ev = j
	ew = jC
	ex = hY
	ey = a7
	ez = jC
	eA = a8
	goto T
bF:
	wB = 0
	gO = c
	gP = b
	gQ = wt
	gR = wu
	gS = wv
	gT = ww
	gU = wx
	gV = wy
	gW = wz
	gX = wB
	gY = wB
	gZ = wA
	goto aZ
eB:
	uJ = 0
	uK = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[268])))
	Mf = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[316])))
	Mg = m.Env.PyDict_SetItem(m, Me, Mf, d0)
	a = m.M
	if uJ <= Mg {
		goto eC
	}
	W = c
	X = b
	Y = 400
	Z = d0
	aa = uJ
	goto e
bG:
	eB = c
	eC = b
	eD = uD
	eE = uE
	eF = uF
	eG = 0
	eH = uG
	eI = uH
	eJ = uI
	goto C
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dY = Fn4101(m, gb, b+52, -2147483647)
	a = m.M
	un = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < un {
		goto bH
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = uo
	if uo != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
bH:
	if dY == 0 {
		c3 = jo
		c4 = aI
		goto p
	}
	up = 0
	uq = m.G1
	L3 = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[268])))
	L5 = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[317])))
	L7 = m.Env.PyDict_SetItem(m, L3, L5, dY)
	a = m.M
	if up <= L7 {
		goto eE
	}
	hZ = 379
	h0 = dY
	h1 = aI
	h2 = up
	goto O
bI:
	aJ = 0
	if jq == aJ {
		eK = c
		eL = b
		eM = jp
		eN = jr
		eO = js
		eP = aJ
		eQ = aJ
		eR = aJ
		goto D
	}
	B = jp
	z = jq
	C = aJ
	D = jr
	E = js
	F = aJ
	G = aJ
	H = aJ
	I = aJ
	J = aJ
	K = aJ
	goto d
bJ:
	m9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < m9 {
		goto bK
	}
	na = m9 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = na
	if na != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bK:
	if m8 == 0 {
		goto Q
	}
	Bd = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[290])))
	bR = Fn4097(m, Be)
	a = m.M
	if bR != 0 {
		goto eF
	}
	e = 1
	d = b
	f = 31
	goto a
bL:
	ef = 20
	eg = dy
	eh = 0
	ei = dA
	goto t
bo:
	ef = 19
	eg = dv
	eh = 0
	ei = dx
	goto t
eA:
	dz = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ap
	Aq = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Aq
	Ar = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ar
	As = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = As
	Om = *(*int64)(unsafe.Add(a, uint32(dz)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Om
	At = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = At
	iO = 0
eG:
	mg = *(*int32)(unsafe.Add(a, uint32(b+48+iO)))
	dA = Fn4096(m, dy, mg)
	a = m.M
	if dA == 0 {
		goto bL
	}
	Au = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[268])))
	Aw = m.Env.PyDict_SetItem(m, Av, mg, dA)
	a = m.M
	if Aw < 0 {
		goto bL
	}
	mh = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < mh {
		goto bM
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = mi
	if mi != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bM:
	mj = iO + 4
	if mj != 28 {
		iO = mj
		goto eG
	}
	mk = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < mk {
		goto bN
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = ml
	if ml != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bN:
	iP = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ax
	Ay = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ay
	iQ = 0
	Az = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[320])))
	aP = Fn4095(m, Az, b+48, 2, iQ, iQ)
	a = m.M
	if aP == 0 {
		e = 1
		d = b
		f = 22
		goto a
	}
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[319])))
	hK = 22
	mo = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[318])))
	dB = Fn4096(m, aP, mo)
	a = m.M
	if dB == 0 {
		a9 = hK
		ba = aP
		bb = iQ
		goto i
	}
	mp = 0
	AA = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[268])))
	AC = m.Env.PyDict_SetItem(m, AB, mo, dB)
	a = m.M
	if AC < mp {
		aL = hK
		aM = aP
		aN = dB
		aO = mp
		goto h
	}
	mq = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < mq {
		goto bO
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = mr
	if mr != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
bO:
	dC = Fn4096(m, aP, mn)
	a = m.M
	if dC == 0 {
		ch = hK
		ci = aP
		goto m
	}
	ms = 0
	AD = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[268])))
	AF = m.Env.PyDict_SetItem(m, AE, mn, dC)
	a = m.M
	if AF < ms {
		eb = hK
		ec = aP
		ed = dC
		ee = ms
		goto u
	}
	mt = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < mt {
		goto bP
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = mu
	if mu != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
bP:
	mv = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < mv {
		goto bQ
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = mw
	if mw != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
bQ:
	mx = m.G1
	AG = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AG
	iR = 0
	AH = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[322])))
	cr = Fn4095(m, AH, b+48, 1, iR, iR)
	a = m.M
	if cr == 0 {
		e = 1
		d = b
		f = 23
		goto a
	}
	my = 23
	AI = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[321])))
	dD = Fn4096(m, cr, mz)
	a = m.M
	if dD == 0 {
		a9 = my
		ba = cr
		bb = iR
		goto i
	}
	mA = 0
	AJ = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[268])))
	AL = m.Env.PyDict_SetItem(m, AK, mz, dD)
	a = m.M
	if AL < mA {
		eb = my
		ec = cr
		ed = dD
		ee = mA
		goto u
	}
	mB = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < mB {
		goto bR
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = mC
	if mC != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
bR:
	mD = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mD {
		goto bS
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mE
	if mE != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bS:
	mF = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AM
	iS = 0
	AN = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[324])))
	cs = Fn4095(m, AN, b+48, 1, iS, iS)
	a = m.M
	if cs == 0 {
		e = 1
		d = b
		f = 25
		goto a
	}
	mG = 25
	AO = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[323])))
	dE = Fn4096(m, cs, mH)
	a = m.M
	if dE == 0 {
		a9 = mG
		ba = cs
		bb = iS
		goto i
	}
	mI = 0
	AP = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[268])))
	AR = m.Env.PyDict_SetItem(m, AQ, mH, dE)
	a = m.M
	if AR < mI {
		eb = mG
		ec = cs
		ed = dE
		ee = mI
		goto u
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < mJ {
		goto bT
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = mK
	if mK != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
bT:
	mL = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < mL {
		goto bU
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = mM
	if mM != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bU:
	iT = m.G1
	On = *(*int64)(unsafe.Add(a, uint32(iT)+uint32(_consts[325])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = On
	AS = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[326])))
	AT = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[327])))
	aQ = Fn4095(m, AS, b+48, 2, AT, 1)
	a = m.M
	if aQ == 0 {
		e = 1
		d = b
		f = 27
		goto a
	}
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[328])))
	hL = 27
	mP = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[325])))
	dF = Fn4096(m, aQ, mP)
	a = m.M
	if dF == 0 {
		ch = hL
		ci = aQ
		goto m
	}
	mQ = 0
	AU = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[268])))
	AW = m.Env.PyDict_SetItem(m, AV, mP, dF)
	a = m.M
	if AW < mQ {
		aL = hL
		aM = aQ
		aN = dF
		aO = mQ
		goto h
	}
	mR = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < mR {
		goto bV
	}
	mS = mR + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = mS
	if mS != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bV:
	dG = Fn4096(m, aQ, mO)
	a = m.M
	if dG == 0 {
		ch = hL
		ci = aQ
		goto m
	}
	mT = 0
	AX = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[268])))
	AZ = m.Env.PyDict_SetItem(m, AY, mO, dG)
	a = m.M
	if AZ < mT {
		eb = hL
		ec = aQ
		ed = dG
		ee = mT
		goto u
	}
	mU = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < mU {
		goto bW
	}
	mV = mU + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = mV
	if mV != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bW:
	mW = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < mW {
		goto bX
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = mX
	if mX != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
bX:
	iU = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A0
	A1 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[330])))
	mY = 1
	A2 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[331])))
	ct = Fn4095(m, A1, b+48, mY, A2, mY)
	a = m.M
	if ct == 0 {
		e = 1
		d = b
		f = 28
		goto a
	}
	mZ = 28
	A3 = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[329])))
	dH = Fn4096(m, ct, m0)
	a = m.M
	if dH == 0 {
		ch = mZ
		ci = ct
		goto m
	}
	m1 = 0
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[268])))
	A6 = m.Env.PyDict_SetItem(m, A5, m0, dH)
	a = m.M
	if A6 < m1 {
		eb = mZ
		ec = ct
		ed = dH
		ee = m1
		goto u
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < m2 {
		goto bY
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = m3
	if m3 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bY:
	m4 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < m4 {
		goto bZ
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = m5
	if m5 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bZ:
	A7 = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[309])))
	aR = Fn4097(m, A8)
	a = m.M
	if aR == 0 {
		e = 1
		d = b
		f = 30
		goto a
	}
	A9 = m.G12
	if aR == A9 {
		goto b0
	}
	Ba = m.G11
	if aR == Ba {
		goto b0
	}
	Bb = m.G5
	if aR != Bb {
		goto eH
	}
b0:
	Bc = m.G12
	m8 = base.B2i32(aR == Bc)
	goto bJ
eH:
	m6 = 0
	m7 = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	if m6 <= m7 {
		m8 = m7
		goto bJ
	}
	jp = 30
	jq = aR
	jr = 0
	js = m6
	goto bI
Q:
	BG = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[307])))
	L = Fn4097(m, BH)
	a = m.M
	if L != 0 {
		goto eI
	}
	e = 1
	d = b
	f = 45
	goto a
eF:
	hM = 0
	iV = 31
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[310])))
	dI = Fn4097(m, Bg)
	a = m.M
	if dI == hM {
		a9 = iV
		ba = bR
		bb = hM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dI
	Bh = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bh
	dJ = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if dJ == 0 {
		aL = iV
		aM = bR
		aN = dI
		aO = hM
		goto h
	}
	nb = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < nb {
		goto b1
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = nc
	if nc != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
b1:
	aS = Fn4098(m, bR, dJ)
	a = m.M
	if aS == 0 {
		cu = 0
		B = iV
		z = bR
		C = cu
		D = cu
		E = cu
		F = cu
		G = hM
		H = cu
		I = dJ
		J = cu
		K = cu
		goto d
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < nd {
		goto b2
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ne
	if ne != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
b2:
	nf = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < nf {
		goto b3
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = ng
	if ng != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
b3:
	nh = 31
	ni = 0
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[290])))
	bS = Fn4097(m, Bj)
	a = m.M
	if bS == 0 {
		gx = nh
		gy = aS
		gz = 0
		gA = ni
		goto y
	}
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[310])))
	dK = Fn4097(m, Bl)
	a = m.M
	if dK == 0 {
		gx = nh
		gy = aS
		gz = bS
		gA = ni
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dK
	Bm = m.G25
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bm
	dL = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if dL == 0 {
		cv = 0
		B = 31
		z = dK
		C = cv
		D = cv
		E = cv
		F = aS
		G = cv
		H = cv
		I = bS
		J = cv
		K = cv
		goto d
	}
	nj = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < nj {
		goto b4
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = nk
	if nk != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
b4:
	dM = Fn4098(m, bS, dL)
	a = m.M
	if dM == 0 {
		gx = 31
		gy = aS
		gz = bS
		gA = dL
		goto y
	}
	nl = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < nl {
		goto b5
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = nm
	if nm != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
b5:
	nn = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < nn {
		goto b6
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = no
	if no != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
b6:
	dN = Fn4099(m, aS, dM)
	a = m.M
	if dN == 0 {
		ef = 31
		eg = dM
		eh = 0
		ei = aS
		goto t
	}
	np = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < np {
		goto b7
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = nq
	if nq != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
b7:
	nr = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < nr {
		goto b8
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = ns
	if ns != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
b8:
	iW = 0
	nt = m.G1
	Bn = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[268])))
	Bo = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[332])))
	Bp = m.Env.PyDict_SetItem(m, Bn, Bo, dN)
	a = m.M
	if !(iW <= Bp) {
		h3 = 31
		h4 = iW
		h5 = dN
		goto F
	}
	nu = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < nu {
		goto b9
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = nv
	if nv != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
b9:
	Bq = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[293])))
	dO = Fn4097(m, Br)
	a = m.M
	if dO == 0 {
		e = 1
		d = b
		f = 32
		goto a
	}
	Bs = m.G24
	bT = Fn4098(m, dO, Bs)
	a = m.M
	if bT == 0 {
		w2 = iW
		w3 = dO
		goto br
	}
	nw = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < nw {
		goto ca
	}
	nx = nw + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = nx
	if nx != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
ca:
	hN = 0
	iX = 32
	Bt = m.G1
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[293])))
	dP = Fn4097(m, Bu)
	a = m.M
	if dP == hN {
		a9 = iX
		ba = bT
		bb = hN
		goto i
	}
	Bv = m.G25
	dQ = Fn4098(m, dP, Bv)
	a = m.M
	if dQ == 0 {
		fb = 0
		xl = iX
		xm = bT
		xn = fb
		xo = fb
		xp = fb
		xq = hN
		xr = fb
		xs = fb
		xt = dP
		goto eu
	}
	ny = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < ny {
		goto cb
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = nz
	if nz != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
cb:
	dR = Fn4099(m, bT, dQ)
	a = m.M
	if dR == 0 {
		aL = iX
		aM = bT
		aN = dQ
		aO = hN
		goto h
	}
	nA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < nA {
		goto cc
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = nB
	if nB != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cc:
	nC = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < nC {
		goto cd
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = nD
	if nD != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
cd:
	iY = 0
	nE = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[268])))
	Bx = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[333])))
	By = m.Env.PyDict_SetItem(m, Bw, Bx, dR)
	a = m.M
	if By < iY {
		w2 = iY
		w3 = dR
		goto br
	}
	nF = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < nF {
		goto ce
	}
	nG = nF + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = nG
	if nG != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
ce:
	iZ = m.G1
	Bz = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bz
	BA = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[335])))
	BB = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[336])))
	cw = Fn4095(m, BA, b+48, 1, BB, 2)
	a = m.M
	if cw == 0 {
		e = 1
		d = b
		f = 33
		goto a
	}
	BC = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[334])))
	dS = Fn4096(m, cw, nH)
	a = m.M
	if dS == 0 {
		h3 = 33
		h4 = iY
		h5 = cw
		goto F
	}
	nI = 0
	BD = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[268])))
	BF = m.Env.PyDict_SetItem(m, BE, nH, dS)
	a = m.M
	if !(nI <= BF) {
		gx = 33
		gy = dS
		gz = nI
		gA = cw
		goto y
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < nJ {
		goto cf
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = nK
	if nK != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
cf:
	nL = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < nL {
		goto Q
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = nM
	if nM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	goto Q
eI:
	BI = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[304])))
	N = Fn4097(m, BJ)
	a = m.M
	if N == 0 {
		h3 = 46
		h4 = 0
		h5 = L
		goto F
	}
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[302])))
	O = Fn4097(m, BL)
	a = m.M
	if O == 0 {
		gx = 47
		gy = N
		gz = 0
		gA = L
		goto y
	}
	cx = 0
	BM = m.G1
	BN = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[305])))
	P = Fn4097(m, BN)
	a = m.M
	if P == 0 {
		dT = 0
		B = 48
		z = O
		C = dT
		D = cx
		E = dT
		F = N
		G = dT
		H = dT
		I = dT
		J = dT
		K = L
		goto d
	}
	nN = 49
	BO = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[283])))
	bU = Fn4097(m, BP)
	a = m.M
	if bU == 0 {
		fc = 0
		B = nN
		z = O
		C = fc
		D = cx
		E = fc
		F = N
		G = fc
		H = fc
		I = P
		J = fc
		K = L
		goto d
	}
	BQ = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[337])))
	BR = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	nP = *(*int32)(unsafe.Add(a, uint32(BR)+72))
	if nP == 0 {
		goto eJ
	}
	BS = m.T0[nP].(func(*base.Module, int32, int32) int32)(m, bU, nO)
	a = m.M
	Q = BS
eK:
	if Q != 0 {
		goto eL
	}
	hO = 0
	B = nN
	z = O
	C = hO
	D = cx
	E = hO
	F = N
	G = hO
	H = hO
	I = P
	J = bU
	K = L
	goto d
eJ:
	BT = m.Env.PyObject_GetAttr(m, bU, nO)
	a = m.M
	Q = BT
	goto eK
eL:
	nQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < nQ {
		goto cg
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = nR
	if nR != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cg:
	BU = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[303])))
	T = Fn4097(m, BV)
	a = m.M
	if T == 0 {
		hP = 0
		B = 50
		z = O
		C = Q
		D = cx
		E = hP
		F = N
		G = hP
		H = hP
		I = P
		J = hP
		K = L
		goto d
	}
	BW = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[306])))
	U = Fn4097(m, BX)
	a = m.M
	if U == 0 {
		i0 = 0
		B = 54
		z = O
		C = Q
		D = cx
		E = i0
		F = N
		G = i0
		H = i0
		I = P
		J = T
		K = L
		goto d
	}
	nS = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[338])))
	i1 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[339])))
	BY = *(*int32)(unsafe.Add(a, uint32(i1)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(BY)+72))
	if nU == 0 {
		goto eM
	}
	BZ = m.T0[nU].(func(*base.Module, int32, int32) int32)(m, i1, nT)
	a = m.M
	R = BZ
eN:
	if R != 0 {
		goto eO
	}
	nV = 0
	B = 55
	z = O
	C = Q
	D = cx
	E = U
	F = N
	G = nV
	H = nV
	I = P
	J = T
	K = L
	goto d
eM:
	B0 = m.Env.PyObject_GetAttr(m, i1, nT)
	a = m.M
	R = B0
	goto eN
eO:
	nW = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[338])))
	i2 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[340])))
	B1 = *(*int32)(unsafe.Add(a, uint32(i2)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(B1)+72))
	if nY == 0 {
		goto eP
	}
	B2 = m.T0[nY].(func(*base.Module, int32, int32) int32)(m, i2, nX)
	a = m.M
	S = B2
eQ:
	if S != 0 {
		goto eR
	}
	B = 56
	z = O
	C = Q
	D = cx
	E = U
	F = N
	G = 0
	H = R
	I = P
	J = T
	K = L
	goto d
eP:
	B3 = m.Env.PyObject_GetAttr(m, i2, nX)
	a = m.M
	S = B3
	goto eQ
eR:
	aC = 38
	h = m.Env.PySet_New(m, int32(0))
	a = m.M
	if h == 0 {
		B = aC
		z = O
		C = Q
		D = 0
		E = U
		F = N
		G = S
		H = R
		I = P
		J = T
		K = L
		goto d
	}
	B4 = m.G24
	B5 = m.Env.PySet_Add(m, h, B4)
	a = m.M
	if B5 < 0 {
		B = aC
		z = O
		C = Q
		D = h
		E = U
		F = N
		G = S
		H = R
		I = P
		J = T
		K = L
		goto d
	}
	B6 = m.G23
	B7 = m.Env.PySet_Add(m, h, B6)
	a = m.M
	if B7 < 0 {
		B = aC
		z = O
		C = Q
		D = h
		E = U
		F = N
		G = S
		H = R
		I = P
		J = T
		K = L
		goto d
	}
	B8 = m.G61
	B9 = m.Env.PySet_Add(m, h, B8)
	a = m.M
	if B9 < 0 {
		B = aC
		z = O
		C = Q
		D = h
		E = U
		F = N
		G = S
		H = R
		I = P
		J = T
		K = L
		goto d
	}
	Ca = m.G25
	Cb = m.Env.PySet_Add(m, h, Ca)
	a = m.M
	if Cb < 0 {
		B = aC
		z = O
		C = Q
		D = h
		E = U
		F = N
		G = S
		H = R
		I = P
		J = T
		K = L
		goto d
	}
	Cc = m.G46
	Cd = m.Env.PySet_Add(m, h, Cc)
	a = m.M
	if Cd < 0 {
		B = aC
		z = O
		C = Q
		D = h
		E = U
		F = N
		G = S
		H = R
		I = P
		J = T
		K = L
		goto d
	}
	Ce = m.G39
	Cf = m.Env.PySet_Add(m, h, Ce)
	a = m.M
	if Cf < 0 {
		B = aC
		z = O
		C = Q
		D = h
		E = U
		F = N
		G = S
		H = R
		I = P
		J = T
		K = L
		goto d
	}
	Cg = m.G8
	Ch = m.Env.PySet_Add(m, h, Cg)
	a = m.M
	if Ch < 0 {
		B = aC
		z = O
		C = Q
		D = h
		E = U
		F = N
		G = S
		H = R
		I = P
		J = T
		K = L
		goto d
	}
	Ci = m.Env.PySet_Add(m, h, L)
	a = m.M
	if Ci < 0 {
		B = aC
		z = O
		C = Q
		D = h
		E = U
		F = N
		G = S
		H = R
		I = P
		J = T
		K = L
		goto d
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < nZ {
		goto ch
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = n0
	if n0 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ch:
	n1 = 0
	Cj = m.Env.PySet_Add(m, h, N)
	a = m.M
	if Cj < n1 {
		B = aC
		z = O
		C = Q
		D = h
		E = U
		F = N
		G = S
		H = R
		I = P
		J = T
		K = n1
		goto d
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < n2 {
		goto ci
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = n3
	if n3 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ci:
	n4 = 0
	Ck = m.Env.PySet_Add(m, h, O)
	a = m.M
	if !(n4 <= Ck) {
		B = aC
		z = O
		C = Q
		D = h
		E = U
		F = 0
		G = S
		H = R
		I = P
		J = T
		K = n4
		goto d
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < n5 {
		goto cj
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = n6
	if n6 != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cj:
	n7 = 0
	Cl = m.Env.PySet_Add(m, h, P)
	a = m.M
	if !(n7 <= Cl) {
		gO = c
		gP = b
		gQ = 38
		gR = Q
		gS = h
		gT = U
		gU = S
		gV = R
		gW = P
		gX = T
		gY = 0
		gZ = n7
		goto aZ
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < n8 {
		goto ck
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = n9
	if n9 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ck:
	oa = 0
	ob = 38
	Cm = m.Env.PySet_Add(m, h, Q)
	a = m.M
	if Cm < oa {
		bc = c
		bd = b
		be = ob
		bf = Q
		bg = h
		bh = U
		bi = S
		bj = R
		bk = T
		bl = oa
		goto o
	}
	oc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < oc {
		goto cl
	}
	od = oc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = od
	if od != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
cl:
	oe = 0
	Cn = m.Env.PySet_Add(m, h, T)
	a = m.M
	if !(oe <= Cn) {
		bc = c
		bd = b
		be = ob
		bf = oe
		bg = h
		bh = U
		bi = S
		bj = R
		bk = T
		bl = 0
		goto o
	}
	of = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < of {
		goto cm
	}
	og = of + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = og
	if og != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
cm:
	oh = 0
	Co = m.Env.PySet_Add(m, h, U)
	a = m.M
	if !(oh <= Co) {
		k = c
		l = b
		n = 38
		o = h
		p = U
		q = S
		r = R
		s = oh
		goto b
	}
	oi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < oi {
		goto cn
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = oj
	if oj != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cn:
	ok = 0
	Cp = m.Env.PySet_Add(m, h, R)
	a = m.M
	if !(ok <= Cp) {
		eS = c
		eT = b
		eU = 38
		eV = h
		eW = S
		eX = R
		eY = ok
		goto X
	}
	ol = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ol {
		goto co
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = om
	if om != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
co:
	on = 0
	Cq = m.Env.PySet_Add(m, h, S)
	a = m.M
	if !(on <= Cq) {
		bK = c
		bL = b
		bM = 38
		bN = h
		bO = S
		bP = on
		goto s
	}
	oo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < oo {
		goto cp
	}
	op = oo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = op
	if op != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
cp:
	i3 = 0
	oq = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[268])))
	Cs = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[341])))
	Ct = m.Env.PyDict_SetItem(m, Cr, Cs, h)
	a = m.M
	if !(i3 <= Ct) {
		W = c
		X = b
		Y = 37
		Z = h
		aa = i3
		goto e
	}
	or = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < or {
		goto cq
	}
	os = or + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = os
	if os != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
cq:
	Cu = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[284])))
	ad = Fn4097(m, Cv)
	a = m.M
	if ad == 0 {
		e = 1
		d = b
		f = 66
		goto a
	}
	Cw = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[285])))
	ae = Fn4097(m, Cx)
	a = m.M
	if ae == 0 {
		W = c
		X = b
		Y = 67
		Z = ad
		aa = i3
		goto e
	}
	Cy = m.G1
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[286])))
	af = Fn4097(m, Cz)
	a = m.M
	if af == 0 {
		bK = c
		bL = b
		bM = 68
		bN = ad
		bO = ae
		bP = 0
		goto s
	}
	ot = 0
	V = m.Env.PySet_New(m, ot)
	a = m.M
	if V == 0 {
		eS = c
		eT = b
		eU = 61
		eV = ad
		eW = ae
		eX = af
		eY = ot
		goto X
	}
	bV = 61
	CA = m.G37
	CB = m.Env.PySet_Add(m, V, CA)
	a = m.M
	if !(0 <= CB) {
		k = c
		l = b
		n = bV
		o = ad
		p = V
		q = ae
		r = af
		s = 0
		goto b
	}
	CC = m.G47
	CD = m.Env.PySet_Add(m, V, CC)
	a = m.M
	if !(0 <= CD) {
		k = c
		l = b
		n = bV
		o = ad
		p = V
		q = ae
		r = af
		s = 0
		goto b
	}
	CE = m.G32
	CF = m.Env.PySet_Add(m, V, CE)
	a = m.M
	if !(0 <= CF) {
		k = c
		l = b
		n = bV
		o = ad
		p = V
		q = ae
		r = af
		s = 0
		goto b
	}
	CG = m.G48
	CH = m.Env.PySet_Add(m, V, CG)
	a = m.M
	if !(0 <= CH) {
		k = c
		l = b
		n = bV
		o = ad
		p = V
		q = ae
		r = af
		s = 0
		goto b
	}
	CI = m.G10
	CJ = m.Env.PySet_Add(m, V, CI)
	a = m.M
	if !(0 <= CJ) {
		k = c
		l = b
		n = bV
		o = ad
		p = V
		q = ae
		r = af
		s = 0
		goto b
	}
	CK = m.Env.PySet_Add(m, V, ad)
	a = m.M
	if !(0 <= CK) {
		k = c
		l = b
		n = bV
		o = ad
		p = V
		q = ae
		r = af
		s = 0
		goto b
	}
	ou = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ou {
		goto cr
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ov
	if ov != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
cr:
	CL = m.Env.PySet_Add(m, V, ae)
	a = m.M
	if CL < 0 {
		qa = bV
		qb = V
		qc = ae
		qd = af
		goto cs
	}
	ow = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ow {
		goto ct
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ox
	if ox != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ct:
	CM = m.Env.PySet_Add(m, V, af)
	a = m.M
	if CM < 0 {
		wZ = bV
		w0 = V
		w1 = af
		goto bs
	}
	oy = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < oy {
		goto cu
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = oz
	if oz != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
cu:
	oA = 0
	oB = m.G1
	CN = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[268])))
	CO = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[342])))
	CP = m.Env.PyDict_SetItem(m, CN, CO, V)
	a = m.M
	if oA <= CP {
		goto eS
	}
	aq = 60
	ar = V
	as = oA
	goto f
eT:
	if i == ab {
		goto cv
	}
	Fz = m.G1
	FA = m.Env.PyDict_SetItemString(m, g, Fz+79956, ab)
	a = m.M
	if 0 <= FA {
		goto cv
	}
	k = c
	l = b
	n = i9
	o = g
	p = t
	q = i
	r = ab
	s = 0
	goto b
cs:
	qe = 0
	k = c
	l = b
	n = qa
	o = qe
	p = qb
	q = qc
	r = qd
	s = qe
	goto b
eS:
	oC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < oC {
		goto cw
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = oD
	if oD != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cw:
	aD = m.Env.PyDict_New(m)
	a = m.M
	if aD == 0 {
		e = 1
		d = b
		f = 72
		goto a
	}
	i4 = 72
	oE = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[343])))
	CR = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[298])))
	CS = m.Env.PyDict_SetItem(m, aD, CQ, CR)
	a = m.M
	if CS < 0 {
		u = i4
		v = aD
		goto c
	}
	oF = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[344])))
	CU = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[345])))
	CV = m.Env.PyDict_SetItem(m, aD, CT, CU)
	a = m.M
	if CV < 0 {
		u = i4
		v = aD
		goto c
	}
	fd = m.G1
	oG = 0
	CW = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[346])))
	CX = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[347])))
	CY = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[268])))
	CZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[348])))
	bW = Fn4100(m, fd+700096, oG, CW, CX, CY, CZ)
	a = m.M
	if bW == oG {
		u = i4
		v = aD
		goto c
	}
	C0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+76)) = aD
	fe = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < fe {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fe + 1
	if fe == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = fe
	if fe != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aj:
	oH = 0
	oI = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[268])))
	C2 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[346])))
	C3 = m.Env.PyDict_SetItem(m, C1, C2, bW)
	a = m.M
	if !(oH <= C3) {
		ce = 72
		cf = oH
		cg = bW
		goto n
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < oJ {
		goto cx
	}
	oK = oJ + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = oK
	if oK != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cx:
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		e = 1
		d = b
		f = 91
		goto a
	}
	oL = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[349])))
	C5 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[310])))
	C6 = m.Env.PyDict_SetItem(m, bm, C4, C5)
	a = m.M
	if C6 < 0 {
		goto aa
	}
	oM = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[344])))
	C8 = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[345])))
	C9 = m.Env.PyDict_SetItem(m, bm, C7, C8)
	a = m.M
	if C9 < 0 {
		goto aa
	}
	ff = m.G1
	oN = 0
	Da = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[350])))
	Db = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[347])))
	Dc = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[268])))
	Dd = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[351])))
	bX = Fn4100(m, ff+700112, oN, Da, Db, Dc, Dd)
	a = m.M
	if bX == oN {
		goto aa
	}
	De = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+76)) = bm
	fg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fg {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fg + 1
	if fg == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = fg
	if fg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ak:
	oO = 0
	oP = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[268])))
	Dg = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[350])))
	Dh = m.Env.PyDict_SetItem(m, Df, Dg, bX)
	a = m.M
	if !(oO <= Dh) {
		aq = 91
		ar = bX
		as = oO
		goto f
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < oQ {
		goto cy
	}
	oR = oQ + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = oR
	if oR != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cy:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		e = 1
		d = b
		f = 95
		goto a
	}
	hQ = 95
	oS = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[352])))
	Dj = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[310])))
	Dk = m.Env.PyDict_SetItem(m, al, Di, Dj)
	a = m.M
	if Dk < 0 {
		u = hQ
		v = al
		goto c
	}
	oT = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[353])))
	Dm = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[354])))
	Dn = m.Env.PyDict_SetItem(m, al, Dl, Dm)
	a = m.M
	if Dn < 0 {
		u = hQ
		v = al
		goto c
	}
	oU = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[344])))
	Dp = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[345])))
	Dq = m.Env.PyDict_SetItem(m, al, Do, Dp)
	a = m.M
	if Dq < 0 {
		u = hQ
		v = al
		goto c
	}
	fh = m.G1
	oV = 0
	Dr = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[355])))
	Ds = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[347])))
	Dt = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[268])))
	Du = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[356])))
	bY = Fn4100(m, fh+700128, oV, Dr, Ds, Dt, Du)
	a = m.M
	if bY == oV {
		u = hQ
		v = al
		goto c
	}
	Dv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = al
	fi = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fi {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fi + 1
	if fi == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
al:
	oW = 0
	oX = m.G1
	Dw = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[268])))
	Dx = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[355])))
	Dy = m.Env.PyDict_SetItem(m, Dw, Dx, bY)
	a = m.M
	if !(oW <= Dy) {
		ce = 95
		cf = oW
		cg = bY
		goto n
	}
	oY = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < oY {
		goto cz
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = oZ
	if oZ != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cz:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		e = 1
		d = b
		f = 102
		goto a
	}
	o0 = m.G1
	Dz = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[357])))
	DA = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[310])))
	DB = m.Env.PyDict_SetItem(m, aT, Dz, DA)
	a = m.M
	if DB < 0 {
		goto G
	}
	o1 = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[353])))
	DD = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[310])))
	DE = m.Env.PyDict_SetItem(m, aT, DC, DD)
	a = m.M
	if DE < 0 {
		goto G
	}
	o2 = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[344])))
	DG = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[345])))
	DH = m.Env.PyDict_SetItem(m, aT, DF, DG)
	a = m.M
	if DH < 0 {
		goto G
	}
	fj = m.G1
	o3 = 0
	DI = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[358])))
	DJ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[347])))
	DK = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[268])))
	DL = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[359])))
	bZ = Fn4100(m, fj+700144, o3, DI, DJ, DK, DL)
	a = m.M
	if bZ == o3 {
		goto G
	}
	DM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = aT
	fk = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < fk {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fk + 1
	if fk == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = fk
	if fk != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
am:
	o4 = 0
	o5 = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[268])))
	DO = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[358])))
	DP = m.Env.PyDict_SetItem(m, DN, DO, bZ)
	a = m.M
	if !(o4 <= DP) {
		aq = 102
		ar = bZ
		as = o4
		goto f
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < o6 {
		goto cA
	}
	o7 = o6 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = o7
	if o7 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
cA:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		e = 1
		d = b
		f = 111
		goto a
	}
	i5 = 111
	o8 = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[357])))
	DR = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[310])))
	DS = m.Env.PyDict_SetItem(m, aE, DQ, DR)
	a = m.M
	if DS < 0 {
		u = i5
		v = aE
		goto c
	}
	o9 = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[344])))
	DU = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[360])))
	DV = m.Env.PyDict_SetItem(m, aE, DT, DU)
	a = m.M
	if DV < 0 {
		u = i5
		v = aE
		goto c
	}
	fl = m.G1
	pa = 0
	DW = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[361])))
	DX = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[347])))
	DY = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[268])))
	DZ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[362])))
	b0 = Fn4100(m, fl+700160, pa, DW, DX, DY, DZ)
	a = m.M
	if b0 == pa {
		u = i5
		v = aE
		goto c
	}
	D0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = aE
	fm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fm {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fm + 1
	if fm == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = fm
	if fm != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
an:
	pb = 0
	pc = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[268])))
	D2 = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[361])))
	D3 = m.Env.PyDict_SetItem(m, D1, D2, b0)
	a = m.M
	if !(pb <= D3) {
		ce = 111
		cf = pb
		cg = b0
		goto n
	}
	pd = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < pd {
		goto cB
	}
	pe = pd + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = pe
	if pe != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cB:
	bn = m.Env.PyDict_New(m)
	a = m.M
	if bn == 0 {
		e = 1
		d = b
		f = 120
		goto a
	}
	pf = m.G1
	D4 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[363])))
	D5 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[364])))
	D6 = m.Env.PyDict_SetItem(m, bn, D4, D5)
	a = m.M
	if D6 < 0 {
		goto ab
	}
	pg = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[344])))
	D8 = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[345])))
	D9 = m.Env.PyDict_SetItem(m, bn, D7, D8)
	a = m.M
	if D9 < 0 {
		goto ab
	}
	fn = m.G1
	ph = 0
	Ea = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[365])))
	Eb = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[347])))
	Ec = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[268])))
	Ed = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[366])))
	b1 = Fn4100(m, fn+700176, ph, Ea, Eb, Ec, Ed)
	a = m.M
	if b1 == ph {
		goto ab
	}
	Ee = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+76)) = bn
	fo = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < fo {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fo + 1
	if fo == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = fo
	if fo != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
ao:
	pi = 0
	pj = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[268])))
	Eg = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[365])))
	Eh = m.Env.PyDict_SetItem(m, Ef, Eg, b1)
	a = m.M
	if !(pi <= Eh) {
		aq = 120
		ar = b1
		as = pi
		goto f
	}
	pk = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < pk {
		goto cC
	}
	pl = pk + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = pl
	if pl != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cC:
	pm = 128
	Ei = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[367])))
	fp = Fn4097(m, Ej)
	a = m.M
	if fp == 0 {
		e = 1
		d = b
		f = pm
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Ek = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = El
	dU = Fn4101(m, fp, b+52, -2147483647)
	a = m.M
	pn = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < pn {
		goto cD
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = po
	if po != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
cD:
	if dU == 0 {
		e = 1
		d = b
		f = pm
		goto a
	}
	pp = 0
	pq = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[268])))
	En = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[368])))
	Eo = m.Env.PyDict_SetItem(m, Em, En, dU)
	a = m.M
	if !(pp <= Eo) {
		aq = 128
		ar = dU
		as = pp
		goto f
	}
	pr = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < pr {
		goto cE
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = ps
	if ps != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
cE:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		e = 1
		d = b
		f = 131
		goto a
	}
	hR = 131
	pt = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[369])))
	Eq = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[370])))
	Er = m.Env.PyDict_SetItem(m, am, Ep, Eq)
	a = m.M
	if Er < 0 {
		u = hR
		v = am
		goto c
	}
	pu = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[371])))
	Et = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[370])))
	Eu = m.Env.PyDict_SetItem(m, am, Es, Et)
	a = m.M
	if Eu < 0 {
		u = hR
		v = am
		goto c
	}
	pv = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[344])))
	Ew = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[370])))
	Ex = m.Env.PyDict_SetItem(m, am, Ev, Ew)
	a = m.M
	if Ex < 0 {
		u = hR
		v = am
		goto c
	}
	fq = m.G1
	pw = 0
	Ey = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[372])))
	Ez = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[347])))
	EA = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[268])))
	EB = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[373])))
	b2 = Fn4100(m, fq+700192, pw, Ey, Ez, EA, EB)
	a = m.M
	if b2 == pw {
		u = hR
		v = am
		goto c
	}
	EC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+76)) = am
	fr = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < fr {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = fr + 1
	if fr == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = fr
	if fr != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ap:
	px = 0
	py = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[268])))
	EE = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[372])))
	EF = m.Env.PyDict_SetItem(m, ED, EE, b2)
	a = m.M
	if !(px <= EF) {
		bK = c
		bL = b
		bM = 131
		bN = 0
		bO = b2
		bP = px
		goto s
	}
	pz = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < pz {
		goto cF
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = pA
	if pA != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cF:
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		e = 1
		d = b
		f = 142
		goto a
	}
	pB = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[369])))
	EH = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[374])))
	EI = m.Env.PyDict_SetItem(m, aU, EG, EH)
	a = m.M
	if EI < 0 {
		goto H
	}
	pC = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[375])))
	EK = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[310])))
	EL = m.Env.PyDict_SetItem(m, aU, EJ, EK)
	a = m.M
	if EL < 0 {
		goto H
	}
	pD = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[344])))
	EN = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[376])))
	EO = m.Env.PyDict_SetItem(m, aU, EM, EN)
	a = m.M
	if EO < 0 {
		goto H
	}
	fs = m.G1
	pE = 0
	EP = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[377])))
	EQ = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[347])))
	ER = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[268])))
	ES = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[378])))
	b3 = Fn4100(m, fs+700208, pE, EP, EQ, ER, ES)
	a = m.M
	if b3 == pE {
		goto H
	}
	ET = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = aU
	ft = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < ft {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ft + 1
	if ft == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = ft
	if ft != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aq:
	pF = 0
	pG = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[268])))
	EV = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[377])))
	EW = m.Env.PyDict_SetItem(m, EU, EV, b3)
	a = m.M
	if !(pF <= EW) {
		aq = 142
		ar = b3
		as = pF
		goto f
	}
	pH = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < pH {
		goto cG
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = pI
	if pI != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
cG:
	pJ = 146
	EX = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[367])))
	fu = Fn4097(m, EY)
	a = m.M
	if fu == 0 {
		e = 1
		d = b
		f = pJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	EZ = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E0
	dV = Fn4101(m, fu, b+52, -2147483647)
	a = m.M
	pK = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < pK {
		goto cH
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = pL
	if pL != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
cH:
	if dV == 0 {
		e = 1
		d = b
		f = pJ
		goto a
	}
	pM = 0
	pN = m.G1
	E1 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[268])))
	E2 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[379])))
	E3 = m.Env.PyDict_SetItem(m, E1, E2, dV)
	a = m.M
	if !(pM <= E3) {
		aq = 146
		ar = dV
		as = pM
		goto f
	}
	pO = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < pO {
		goto cI
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = pP
	if pP != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
cI:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		e = 1
		d = b
		f = 149
		goto a
	}
	fv = 149
	pQ = m.G1
	E4 = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[380])))
	E5 = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[381])))
	E6 = m.Env.PyDict_SetItem(m, ag, E4, E5)
	a = m.M
	if E6 < 0 {
		u = fv
		v = ag
		goto c
	}
	pR = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[382])))
	E8 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[383])))
	E9 = m.Env.PyDict_SetItem(m, ag, E7, E8)
	a = m.M
	if E9 < 0 {
		u = fv
		v = ag
		goto c
	}
	pS = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[344])))
	Fb = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[384])))
	Fc = m.Env.PyDict_SetItem(m, ag, Fa, Fb)
	a = m.M
	if Fc < 0 {
		u = fv
		v = ag
		goto c
	}
	fw = m.G1
	pT = 0
	Fd = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[385])))
	Fe = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[347])))
	Ff = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[268])))
	Fg = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[386])))
	aF = Fn4100(m, fw+700224, pT, Fd, Fe, Ff, Fg)
	a = m.M
	if aF == pT {
		u = fv
		v = ag
		goto c
	}
	Fh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	Fi = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[387])))
	pU = 0
	i6 = m.Env.PyObject_CallObject(m, Fj, pU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+56)) = i6
	if i6 == pU {
		wZ = fv
		w0 = ag
		w1 = aF
		goto bs
	}
	Fk = m.G25
	pV = *(*int32)(unsafe.Add(a, uint32(Fk)))
	if 1073741823 < pV {
		goto eU
	}
	Fl = m.G25
	*(*int32)(unsafe.Add(a, uint32(Fl))) = pV + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = ag
	Fm = m.G25
	*(*int32)(unsafe.Add(a, uint32(i6)+8)) = Fm
	Fn = m.G2
	*(*int32)(unsafe.Add(a, uint32(aF)+72)) = Fn + 2170
	fx = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fx {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fx + 1
	if fx == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fx
	if fx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ar:
	i7 = 0
	pW = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[268])))
	Fp = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[385])))
	Fq = m.Env.PyDict_SetItem(m, Fo, Fp, aF)
	a = m.M
	if !(i7 <= Fq) {
		ce = 149
		cf = i7
		cg = aF
		goto n
	}
	pX = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < pX {
		goto cJ
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = pY
	if pY != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cJ:
	Fr = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[325])))
	b4 = Fn4097(m, Fs)
	a = m.M
	if b4 == 0 {
		e = 1
		d = b
		f = 171
		goto a
	}
	Ft = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[388])))
	Fu = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	p0 = *(*int32)(unsafe.Add(a, uint32(Fu)+72))
	if p0 == 0 {
		goto eV
	}
	Fv = m.T0[p0].(func(*base.Module, int32, int32) int32)(m, b4, pZ)
	a = m.M
	cy = Fv
eW:
	if cy == 0 {
		wU = i7
		wV = b4
		goto bt
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < p1 {
		goto cK
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = p2
	if p2 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cy
	p3 = 171
	ab = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ab == 0 {
		u = p3
		v = cy
		goto c
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < p4 {
		goto cL
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = p5
	if p5 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
cL:
	p6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < p6 {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = p6 + 1
eX:
	i = Fn4103(m, ab)
	a = m.M
	if i != 0 {
		goto eY
	}
	i8 = 0
	k = c
	l = b
	n = p3
	o = i8
	p = ab
	q = i8
	r = ab
	s = i8
	goto b
eV:
	Fw = m.Env.PyObject_GetAttr(m, b4, pZ)
	a = m.M
	cy = Fw
	goto eW
eY:
	p7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < p7 {
		goto cM
	}
	p8 = p7 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = p8
	if p8 != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cM:
	t = Fn4104(m, i)
	a = m.M
	if t == 0 {
		wU = i
		wV = ab
		goto bt
	}
	i9 = 171
	ja = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[389])))
	Fx = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[347])))
	Fy = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[390])))
	g = Fn4105(m, t, i, p9, p9, Fx, Fy)
	a = m.M
	if g != 0 {
		goto eT
	}
	qa = i9
	qb = t
	qc = i
	qd = ab
	goto cs
cv:
	qf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < qf {
		goto cN
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = qg
	if qg != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
cN:
	FB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	FC = m.G10
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[391])))
	qj = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[392])))
	if FB != FC {
		goto eZ
	}
	FD = m.Env.PyDict_SetItem(m, g, qj, qi)
	a = m.M
	qk = FD
e0:
	jb = 0
	if jb <= qk {
		goto e1
	}
	k = c
	l = b
	n = 174
	o = g
	p = t
	q = i
	r = 0
	s = jb
	goto b
eZ:
	FE = m.Env.PyObject_SetItem(m, g, qj, qi)
	a = m.M
	qk = FE
	goto e0
e1:
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		k = c
		l = b
		n = 176
		o = g
		p = t
		q = i
		r = 0
		s = jb
		goto b
	}
	ql = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[393])))
	FG = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[310])))
	FH = m.Env.PyDict_SetItem(m, aV, FF, FG)
	a = m.M
	if FH < 0 {
		goto I
	}
	qm = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[394])))
	FJ = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[395])))
	FK = m.Env.PyDict_SetItem(m, aV, FI, FJ)
	a = m.M
	if FK < 0 {
		goto I
	}
	qn = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[344])))
	FM = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[376])))
	FN = m.Env.PyDict_SetItem(m, aV, FL, FM)
	a = m.M
	if FN < 0 {
		goto I
	}
	fy = m.G1
	qo = 0
	FO = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[396])))
	FP = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[347])))
	FQ = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[268])))
	FR = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[397])))
	bo = Fn4100(m, fy+700240, qo, FO, FP, FQ, FR)
	a = m.M
	if bo == qo {
		goto I
	}
	FS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = aV
	fz = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < fz {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fz + 1
	if fz == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = fz
	if fz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
as:
	FT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	FU = m.G10
	FV = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[398])))
	if FT != FU {
		goto e2
	}
	FW = m.Env.PyDict_SetItem(m, g, qp, bo)
	a = m.M
	qq = FW
e3:
	qr = 0
	if qr <= qq {
		goto e4
	}
	bH = 176
	bI = bo
	bJ = qr
	goto k
e2:
	FX = m.Env.PyObject_SetItem(m, g, qp, bo)
	a = m.M
	qq = FX
	goto e3
e4:
	qs = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < qs {
		goto cO
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = qt
	if qt != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cO:
	aW = m.Env.PyDict_New(m)
	a = m.M
	if aW == 0 {
		qu = 0
		k = c
		l = b
		n = 184
		o = g
		p = t
		q = i
		r = qu
		s = qu
		goto b
	}
	qv = 0
	qw = m.G1
	FY = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[399])))
	FZ = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[310])))
	F0 = m.Env.PyDict_SetItem(m, aW, FY, FZ)
	a = m.M
	if F0 < qv {
		wS = qv
		goto bu
	}
	qx = 0
	qy = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[344])))
	F2 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[345])))
	F3 = m.Env.PyDict_SetItem(m, aW, F1, F2)
	a = m.M
	if F3 < qx {
		wS = qx
		goto bu
	}
	qz = 0
	fA = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[400])))
	F5 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[347])))
	F6 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[268])))
	F7 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[401])))
	bp = Fn4100(m, fA+700256, qz, F4, F5, F6, F7)
	a = m.M
	if bp == 0 {
		jM = 184
		jN = qz
		jO = aW
		goto ae
	}
	F8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+76)) = aW
	fB = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < fB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fB + 1
	if fB == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = fB
	if fB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
at:
	F9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Ga = m.G10
	Gb = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[402])))
	if F9 != Ga {
		goto e5
	}
	Gc = m.Env.PyDict_SetItem(m, g, qA, bp)
	a = m.M
	qB = Gc
e6:
	qC = 0
	if qC <= qB {
		goto e7
	}
	k = c
	l = b
	n = 184
	o = g
	p = t
	q = i
	r = bp
	s = qC
	goto b
e5:
	Gd = m.Env.PyObject_SetItem(m, g, qA, bp)
	a = m.M
	qB = Gd
	goto e6
e7:
	qD = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < qD {
		goto cP
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = qE
	if qE != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
cP:
	bq = m.Env.PyDict_New(m)
	a = m.M
	if bq == 0 {
		qF = 0
		k = c
		l = b
		n = 191
		o = g
		p = t
		q = i
		r = qF
		s = qF
		goto b
	}
	qG = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[399])))
	Gf = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[310])))
	Gg = m.Env.PyDict_SetItem(m, bq, Ge, Gf)
	a = m.M
	if Gg < 0 {
		goto ac
	}
	qH = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[344])))
	Gi = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[345])))
	Gj = m.Env.PyDict_SetItem(m, bq, Gh, Gi)
	a = m.M
	if Gj < 0 {
		goto ac
	}
	fC = m.G1
	qI = 0
	Gk = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[403])))
	Gl = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[347])))
	Gm = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[268])))
	Gn = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[404])))
	br = Fn4100(m, fC+700272, qI, Gk, Gl, Gm, Gn)
	a = m.M
	if br == qI {
		goto ac
	}
	Go = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+76)) = bq
	fD = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < fD {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fD + 1
	if fD == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = fD
	if fD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
au:
	Gp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Gq = m.G10
	Gr = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[405])))
	if Gp != Gq {
		goto e8
	}
	Gs = m.Env.PyDict_SetItem(m, g, qJ, br)
	a = m.M
	qK = Gs
e9:
	qL = 0
	if qL <= qK {
		goto fa
	}
	bH = 191
	bI = br
	bJ = qL
	goto k
e8:
	Gt = m.Env.PyObject_SetItem(m, g, qJ, br)
	a = m.M
	qK = Gt
	goto e9
fa:
	qM = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < qM {
		goto cQ
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = qN
	if qN != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cQ:
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		qO = 0
		k = c
		l = b
		n = 198
		o = g
		p = t
		q = i
		r = qO
		s = qO
		goto b
	}
	qP = 0
	qQ = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[406])))
	Gv = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[407])))
	Gw = m.Env.PyDict_SetItem(m, aX, Gu, Gv)
	a = m.M
	if Gw < qP {
		wR = qP
		goto bv
	}
	qR = 0
	qS = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[344])))
	Gy = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[408])))
	Gz = m.Env.PyDict_SetItem(m, aX, Gx, Gy)
	a = m.M
	if Gz < qR {
		wR = qR
		goto bv
	}
	qT = 0
	fE = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[409])))
	GB = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[347])))
	GC = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[268])))
	GD = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[410])))
	bs = Fn4100(m, fE+700288, qT, GA, GB, GC, GD)
	a = m.M
	if bs == 0 {
		jM = 198
		jN = qT
		jO = aX
		goto ae
	}
	GE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = aX
	fF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fF {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fF + 1
	if fF == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fF
	if fF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
av:
	GF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	GG = m.G10
	GH = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[411])))
	if GF != GG {
		goto fb
	}
	GI = m.Env.PyDict_SetItem(m, g, qU, bs)
	a = m.M
	qV = GI
fc:
	qW = 0
	if qW <= qV {
		goto fd
	}
	k = c
	l = b
	n = 198
	o = g
	p = t
	q = i
	r = bs
	s = qW
	goto b
fb:
	GJ = m.Env.PyObject_SetItem(m, g, qU, bs)
	a = m.M
	qV = GJ
	goto fc
fd:
	qX = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < qX {
		goto cR
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = qY
	if qY != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cR:
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		qZ = 0
		k = c
		l = b
		n = 205
		o = g
		p = t
		q = i
		r = qZ
		s = qZ
		goto b
	}
	q0 = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[394])))
	GL = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[332])))
	GM = m.Env.PyDict_SetItem(m, aY, GK, GL)
	a = m.M
	if GM < 0 {
		goto J
	}
	q1 = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[412])))
	GO = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[413])))
	GP = m.Env.PyDict_SetItem(m, aY, GN, GO)
	a = m.M
	if GP < 0 {
		goto J
	}
	q2 = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[344])))
	GR = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[414])))
	GS = m.Env.PyDict_SetItem(m, aY, GQ, GR)
	a = m.M
	if GS < 0 {
		goto J
	}
	fG = m.G1
	q3 = 0
	GT = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[415])))
	GU = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[347])))
	GV = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[268])))
	GW = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[416])))
	bt = Fn4100(m, fG+700304, q3, GT, GU, GV, GW)
	a = m.M
	if bt == q3 {
		goto J
	}
	GX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = aY
	fH = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fH + 1
	if fH == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fH
	if fH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aw:
	GY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	GZ = m.G10
	G4 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[417])))
	if GY != GZ {
		goto fe
	}
	G9 = m.Env.PyDict_SetItem(m, g, q4, bt)
	a = m.M
	q5 = G9
ff:
	q6 = 0
	if q6 <= q5 {
		goto fg
	}
	bH = 205
	bI = bt
	bJ = q6
	goto k
fe:
	Ha = m.Env.PyObject_SetItem(m, g, q4, bt)
	a = m.M
	q5 = Ha
	goto ff
fg:
	q7 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < q7 {
		goto cS
	}
	q8 = q7 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = q8
	if q8 != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cS:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		q9 = 0
		k = c
		l = b
		n = 242
		o = g
		p = t
		q = i
		r = q9
		s = q9
		goto b
	}
	ra = 0
	rb = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[418])))
	Hc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[310])))
	Hd = m.Env.PyDict_SetItem(m, ah, Hb, Hc)
	a = m.M
	if Hd < ra {
		jd = ah
		je = ra
		goto ax
	}
	rc = 0
	rd = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[419])))
	Hf = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[310])))
	Hg = m.Env.PyDict_SetItem(m, ah, He, Hf)
	a = m.M
	if Hg < rc {
		jd = ah
		je = rc
		goto ax
	}
	re = 0
	rf = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[420])))
	Hi = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[345])))
	Hj = m.Env.PyDict_SetItem(m, ah, Hh, Hi)
	a = m.M
	if re <= Hj {
		goto fh
	}
	jP = 242
	jQ = re
	jR = ah
	goto ad
fi:
	ro = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ro {
		goto cT
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = rp
	if rp != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cT:
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv != 0 {
		goto fj
	}
	rw = 0
fk:
	k = c
	l = b
	n = 280
	o = g
	p = t
	q = i
	r = 0
	s = rw
	goto b
ax:
	bH = 242
	bI = jd
	bJ = je
	goto k
fh:
	rg = 0
	rh = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[344])))
	Hl = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[310])))
	Hm = m.Env.PyDict_SetItem(m, ah, Hk, Hl)
	a = m.M
	if Hm < rg {
		goto bw
	}
	fI = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[421])))
	Ho = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[347])))
	Hp = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[268])))
	Hq = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[422])))
	bu = Fn4100(m, fI+700320, 2, Hn, Ho, Hp, Hq)
	a = m.M
	if bu == 0 {
		goto bw
	}
	Hr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	Hs = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[423])))
	*(*int32)(unsafe.Add(a, uint32(bu)+64)) = jc
	ri = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < ri {
		goto fl
	}
	*(*int32)(unsafe.Add(a, uint32(jc))) = ri + 1
fl:
	*(*int32)(unsafe.Add(a, uint32(bu)+76)) = ah
	fJ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fJ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fJ + 1
	if fJ == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = fJ
	if fJ != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ay:
	cz = Fn4106(m, bu)
	a = m.M
	if cz == 0 {
		k = c
		l = b
		n = 242
		o = g
		p = t
		q = i
		r = bu
		s = 0
		goto b
	}
	rj = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < rj {
		goto cU
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = rk
	if rk != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cU:
	Ht = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Hu = m.G10
	Hv = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[424])))
	if Ht != Hu {
		goto fm
	}
	Hw = m.Env.PyDict_SetItem(m, g, rl, cz)
	a = m.M
	rm = Hw
fn:
	rn = 0
	if rn <= rm {
		goto fi
	}
	jd = cz
	je = rn
	goto ax
fm:
	Hx = m.Env.PyObject_SetItem(m, g, rl, cz)
	a = m.M
	rm = Hx
	goto fn
fo:
	HL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	HM = m.G10
	HN = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[425])))
	if HL != HM {
		goto fp
	}
	HO = m.Env.PyDict_SetItem(m, g, rx, cB)
	a = m.M
	ry = HO
fq:
	rz = 0
	if rz <= ry {
		goto fr
	}
	bH = 280
	bI = cB
	bJ = rz
	goto k
fj:
	rq = 0
	rr = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[394])))
	Hz = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[395])))
	HA = m.Env.PyDict_SetItem(m, bv, Hy, Hz)
	a = m.M
	if HA < rq {
		jL = rq
		goto af
	}
	jf = 0
	rs = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[344])))
	HC = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[332])))
	HD = m.Env.PyDict_SetItem(m, bv, HB, HC)
	a = m.M
	if HD < jf {
		jL = jf
		goto af
	}
	fK = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[426])))
	HF = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[347])))
	HG = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[268])))
	HH = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[427])))
	cA = Fn4100(m, fK+700336, 1, HE, HF, HG, HH)
	a = m.M
	if cA == 0 {
		jL = jf
		goto af
	}
	HI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+76)) = bv
	fL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < fL {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fL + 1
	if fL == 1073741823 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = fL
	if fL != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
az:
	rt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rt
	HJ = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA
	cB = Fn4101(m, HK, b+52, -2147483647)
	a = m.M
	ru = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ru {
		goto cV
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = rv
	if rv != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cV:
	if cB != 0 {
		goto fo
	}
	rw = rt
	goto fk
fp:
	HP = m.Env.PyObject_SetItem(m, g, rx, cB)
	a = m.M
	ry = HP
	goto fq
fr:
	rA = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < rA {
		goto cW
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = rB
	if rB != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
cW:
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		rC = 0
		k = c
		l = b
		n = 291
		o = g
		p = t
		q = i
		r = rC
		s = rC
		goto b
	}
	rD = 0
	rE = m.G1
	HQ = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[393])))
	HR = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[310])))
	HS = m.Env.PyDict_SetItem(m, bw, HQ, HR)
	a = m.M
	if HS < rD {
		jK = rD
		goto ag
	}
	jg = 0
	rF = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[344])))
	HU = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[310])))
	HV = m.Env.PyDict_SetItem(m, bw, HT, HU)
	a = m.M
	if HV < jg {
		jK = jg
		goto ag
	}
	fM = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[429])))
	HX = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[347])))
	HY = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[268])))
	HZ = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[430])))
	b5 = Fn4100(m, fM+700352, 2, HW, HX, HY, HZ)
	a = m.M
	if b5 == 0 {
		jK = jg
		goto ag
	}
	H0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b5)+76)) = bw
	fN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < fN {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fN + 1
	if fN == 1073741823 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = fN
	if fN != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aA:
	cC = Fn4106(m, b5)
	a = m.M
	if cC == 0 {
		jh = 0
		wt = 291
		wu = jh
		wv = g
		ww = t
		wx = i
		wy = jh
		wz = b5
		wA = jh
		goto bF
	}
	rG = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < rG {
		goto cX
	}
	rH = rG + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = rH
	if rH != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cX:
	H1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H2 = m.G10
	H3 = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[431])))
	if H1 != H2 {
		goto fs
	}
	H4 = m.Env.PyDict_SetItem(m, g, rI, cC)
	a = m.M
	rJ = H4
ft:
	rK = 0
	if rK <= rJ {
		goto fu
	}
	bH = 291
	bI = cC
	bJ = rK
	goto k
fs:
	H5 = m.Env.PyObject_SetItem(m, g, rI, cC)
	a = m.M
	rJ = H5
	goto ft
fu:
	rL = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < rL {
		goto cY
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = rM
	if rM != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
cY:
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		rN = 0
		k = c
		l = b
		n = 297
		o = g
		p = t
		q = i
		r = rN
		s = rN
		goto b
	}
	rO = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[349])))
	H7 = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[310])))
	H8 = m.Env.PyDict_SetItem(m, bx, H6, H7)
	a = m.M
	if H8 < 0 {
		goto ah
	}
	rP = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[344])))
	Ia = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[345])))
	Ib = m.Env.PyDict_SetItem(m, bx, H9, Ia)
	a = m.M
	if Ib < 0 {
		goto ah
	}
	fO = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[432])))
	Id = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[347])))
	Ie = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[268])))
	If = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[433])))
	cD = Fn4100(m, fO+700368, 1, Ic, Id, Ie, If)
	a = m.M
	if cD == 0 {
		goto ah
	}
	Ig = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+76)) = bx
	fP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < fP {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fP + 1
	if fP == 1073741823 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = fP
	if fP != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Ih = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[428])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	cE = Fn4101(m, Ii, b+52, -2147483647)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < rQ {
		goto cZ
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = rR
	if rR != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
cZ:
	if cE == 0 {
		jG = 297
		jH = g
		jI = t
		jJ = i
		goto ai
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Ik = m.G10
	Il = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[434])))
	if Ij != Ik {
		goto fv
	}
	Im = m.Env.PyDict_SetItem(m, g, rS, cE)
	a = m.M
	rT = Im
fw:
	rU = 0
	if rU <= rT {
		goto fx
	}
	bH = 297
	bI = cE
	bJ = rU
	goto k
fv:
	In = m.Env.PyObject_SetItem(m, g, rS, cE)
	a = m.M
	rT = In
	goto fw
fx:
	rV = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < rV {
		goto c0
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = rW
	if rW != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
c0:
	b6 = m.Env.PyDict_New(m)
	a = m.M
	if b6 == 0 {
		rX = 0
		k = c
		l = b
		n = 301
		o = g
		p = t
		q = i
		r = rX
		s = rX
		goto b
	}
	rY = 0
	rZ = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[344])))
	Ip = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[435])))
	Iq = m.Env.PyDict_SetItem(m, b6, Io, Ip)
	a = m.M
	if Iq < rY {
		wO = rY
		goto bx
	}
	ji = 0
	fQ = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[436])))
	Is = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[347])))
	It = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[268])))
	Iu = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[437])))
	by = Fn4100(m, fQ+700384, ji, Ir, Is, It, Iu)
	a = m.M
	if by == ji {
		wO = ji
		goto bx
	}
	Iv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+76)) = b6
	fR = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fR {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fR + 1
	if fR == 1073741823 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fR
	if fR != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
aC:
	Iw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Ix = m.G10
	Iy = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[438])))
	if Iw != Ix {
		goto fy
	}
	Iz = m.Env.PyDict_SetItem(m, g, r0, by)
	a = m.M
	r1 = Iz
fz:
	r2 = 0
	if r2 <= r1 {
		goto fA
	}
	at = c
	au = b
	av = 301
	aw = by
	ax = g
	ay = t
	az = i
	aA = r2
	aB = 0
	goto j
fy:
	IA = m.Env.PyObject_SetItem(m, g, r0, by)
	a = m.M
	r1 = IA
	goto fz
fA:
	r3 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < r3 {
		goto c1
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = r4
	if r4 != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
c1:
	IB = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[389])))
	cF = Fn4107(m, t, IC, i, g)
	a = m.M
	if cF == 0 {
		jG = i9
		jH = g
		jI = t
		jJ = i
		goto ai
	}
	ID = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	r5 = 0
	r6 = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[268])))
	IF = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[389])))
	IG = m.Env.PyDict_SetItem(m, IE, IF, cF)
	a = m.M
	if !(r5 <= IG) {
		at = c
		au = b
		av = 171
		aw = cF
		ax = g
		ay = t
		az = i
		aA = r5
		aB = 0
		goto j
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < r7 {
		goto c2
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = r8
	if r8 != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
c2:
	r9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r9 {
		goto c3
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = sa
	if sa != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
c3:
	sb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < sb {
		goto c4
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = sc
	if sc != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
c4:
	sd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < sd {
		goto c5
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = se
	if se != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
c5:
	IH = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[309])))
	aZ = Fn4097(m, II)
	a = m.M
	if aZ == 0 {
		e = 1
		d = b
		f = 305
		goto a
	}
	IJ = m.G12
	if aZ == IJ {
		goto c6
	}
	IK = m.G11
	if aZ == IK {
		goto c6
	}
	IL = m.G5
	if aZ != IL {
		goto fB
	}
c6:
	IM = m.G12
	sh = base.B2i32(aZ == IM)
fC:
	si = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < si {
		goto c7
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = sj
	if sj != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
c7:
	if sh == 0 {
		goto fD
	}
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 != 0 {
		goto fE
	}
	e = 1
	d = b
	f = 307
	goto a
fB:
	sf = m.Env.PyObject_IsTrue(m, aZ)
	a = m.M
	if 0 <= sf {
		sh = sf
		goto fC
	}
	sg = 0
	eZ = c
	e0 = b
	e1 = 305
	e2 = sg
	e3 = aZ
	e4 = sg
	goto E
B:
	s4 = 331
	J5 = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[367])))
	f0 = Fn4097(m, J6)
	a = m.M
	if f0 != 0 {
		goto fF
	}
	e = 1
	d = b
	f = s4
	goto a
c8:
	m.Env.X_Py_Dealloc(m, s3)
	a = m.M
	goto B
fD:
	hS = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[271])))
	ss = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[439])))
	I5 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[347])))
	I6 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[440])))
	w = Fn4105(m, 0, I4, ss, ss, I5, I6)
	a = m.M
	if w != 0 {
		goto fG
	}
	e = 1
	d = b
	f = 311
	goto a
fE:
	sk = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[441])))
	IO = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[364])))
	IP = m.Env.PyDict_SetItem(m, a0, IN, IO)
	a = m.M
	if IP < 0 {
		goto K
	}
	sl = m.G1
	IQ = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[442])))
	IR = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[443])))
	IS = m.Env.PyDict_SetItem(m, a0, IQ, IR)
	a = m.M
	if IS < 0 {
		goto K
	}
	sm = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[344])))
	IU = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[379])))
	IV = m.Env.PyDict_SetItem(m, a0, IT, IU)
	a = m.M
	if IV < 0 {
		goto K
	}
	fS = m.G1
	sn = 0
	IW = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[439])))
	IX = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[347])))
	IY = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[268])))
	IZ = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[444])))
	b7 = Fn4100(m, fS+700400, sn, IW, IX, IY, IZ)
	a = m.M
	if b7 == sn {
		goto K
	}
	I0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = a0
	fT = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fT {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fT + 1
	if fT == 1073741823 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = fT
	if fT != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aD:
	so = 0
	sp = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[268])))
	I2 = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[439])))
	I3 = m.Env.PyDict_SetItem(m, I1, I2, b7)
	a = m.M
	if !(so <= I3) {
		aq = 307
		ar = b7
		as = so
		goto f
	}
	sq = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < sq {
		goto B
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = sr
	if sr == 0 {
		s3 = b7
		goto c8
	}
	goto B
fG:
	jj = 317
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		u = jj
		v = w
		goto c
	}
	st = m.G1
	I7 = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[441])))
	I8 = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[364])))
	I9 = m.Env.PyDict_SetItem(m, a1, I7, I8)
	a = m.M
	if I9 < 0 {
		goto L
	}
	su = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[442])))
	Jb = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[445])))
	Jc = m.Env.PyDict_SetItem(m, a1, Ja, Jb)
	a = m.M
	if Jc < 0 {
		goto L
	}
	sv = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[344])))
	Je = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[376])))
	Jf = m.Env.PyDict_SetItem(m, a1, Jd, Je)
	a = m.M
	if Jf < 0 {
		goto L
	}
	fU = m.G1
	sw = 0
	Jg = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[446])))
	Jh = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[347])))
	Ji = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[268])))
	Jj = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[447])))
	bz = Fn4100(m, fU+700416, sw, Jg, Jh, Ji, Jj)
	a = m.M
	if bz == sw {
		goto L
	}
	Jk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = a1
	fV = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < fV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fV + 1
	if fV == 1073741823 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = fV
	if fV != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aE:
	Jl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Jm = m.G10
	Jn = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[398])))
	if Jl != Jm {
		goto fH
	}
	Jo = m.Env.PyDict_SetItem(m, w, sx, bz)
	a = m.M
	sy = Jo
fI:
	if 0 <= sy {
		goto fJ
	}
	d6 = jj
	d7 = bz
	d8 = w
	d9 = 0
	goto v
fH:
	Jp = m.Env.PyObject_SetItem(m, w, sx, bz)
	a = m.M
	sy = Jp
	goto fI
fJ:
	sz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < sz {
		goto c9
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = sA
	if sA != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
c9:
	Jq = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[296])))
	cG = Fn4097(m, Jr)
	a = m.M
	if cG == 0 {
		aq = 321
		ar = w
		as = 0
		goto f
	}
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 == 0 {
		gt = 321
		gu = cG
		gv = w
		gw = 0
		goto z
	}
	sB = 0
	sC = m.G1
	Js = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[344])))
	Jt = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[310])))
	Ju = m.Env.PyDict_SetItem(m, b8, Js, Jt)
	a = m.M
	if Ju < sB {
		wL = sB
		goto by
	}
	jk = 0
	fW = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[448])))
	Jw = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[347])))
	Jx = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[268])))
	Jy = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[449])))
	cH = Fn4100(m, fW+700432, jk, Jv, Jw, Jx, Jy)
	a = m.M
	if cH == jk {
		wL = jk
		goto by
	}
	Jz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+76)) = b8
	fX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < fX {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fX + 1
	if fX == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = fX
	if fX != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	cI = Fn4101(m, cG, b+52, -2147483647)
	a = m.M
	sD = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < sD {
		goto da
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = sE
	if sE != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
da:
	sF = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < sF {
		goto db
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = sG
	if sG != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
db:
	sH = 321
	if cI == 0 {
		u = sH
		v = w
		goto c
	}
	JA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	JB = m.G10
	JC = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[393])))
	if JA != JB {
		goto fK
	}
	JD = m.Env.PyDict_SetItem(m, w, sI, cI)
	a = m.M
	sJ = JD
fL:
	if 0 <= sJ {
		goto fM
	}
	d6 = sH
	d7 = cI
	d8 = w
	d9 = 0
	goto v
fK:
	JE = m.Env.PyObject_SetItem(m, w, sI, cI)
	a = m.M
	sJ = JE
	goto fL
fM:
	sK = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < sK {
		goto dc
	}
	sL = sK + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = sL
	if sL != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
dc:
	sM = 325
	a2 = m.Env.PyDict_New(m)
	a = m.M
	if a2 == 0 {
		u = sM
		v = w
		goto c
	}
	sN = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[450])))
	JG = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[310])))
	JH = m.Env.PyDict_SetItem(m, a2, JF, JG)
	a = m.M
	if JH < 0 {
		goto M
	}
	sO = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[451])))
	JJ = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[452])))
	JK = m.Env.PyDict_SetItem(m, a2, JI, JJ)
	a = m.M
	if JK < 0 {
		goto M
	}
	sP = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[344])))
	JM = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[310])))
	JN = m.Env.PyDict_SetItem(m, a2, JL, JM)
	a = m.M
	if JN < 0 {
		goto M
	}
	fY = m.G1
	sQ = 0
	JO = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[453])))
	JP = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[347])))
	JQ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[268])))
	JR = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[454])))
	bA = Fn4100(m, fY+700448, sQ, JO, JP, JQ, JR)
	a = m.M
	if bA == sQ {
		goto M
	}
	JS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+76)) = a2
	fZ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < fZ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fZ + 1
	if fZ == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = fZ
	if fZ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aG:
	JT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	JU = m.G10
	JV = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[455])))
	if JT != JU {
		goto fN
	}
	JW = m.Env.PyDict_SetItem(m, w, sR, bA)
	a = m.M
	sS = JW
fO:
	sT = 0
	if sT <= sS {
		goto fP
	}
	gt = 325
	gu = bA
	gv = w
	gw = sT
	goto z
fN:
	JX = m.Env.PyObject_SetItem(m, w, sR, bA)
	a = m.M
	sS = JX
	goto fO
fP:
	sU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < sU {
		goto dd
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = sV
	if sV != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
dd:
	sW = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[271])))
	JZ = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[439])))
	J0 = m.G8
	cJ = Fn4107(m, J0, JZ, JY, w)
	a = m.M
	if cJ == 0 {
		aq = 311
		ar = w
		as = 0
		goto f
	}
	J1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	sX = 0
	sY = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[268])))
	J3 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[439])))
	J4 = m.Env.PyDict_SetItem(m, J2, J3, cJ)
	a = m.M
	if !(sX <= J4) {
		gt = 311
		gu = cJ
		gv = w
		gw = sX
		goto z
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < sZ {
		goto de
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = s0
	if s0 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
de:
	s1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < s1 {
		goto B
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = s2
	if s2 != 0 {
		goto B
	}
	s3 = w
	goto c8
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	J7 = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J8
	dW = Fn4101(m, f0, b+52, -2147483647)
	a = m.M
	s5 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < s5 {
		goto df
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = s6
	if s6 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
df:
	if dW == 0 {
		e = 1
		d = b
		f = s4
		goto a
	}
	s7 = 0
	s8 = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[268])))
	Ka = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[456])))
	Kb = m.Env.PyDict_SetItem(m, J9, Ka, dW)
	a = m.M
	if !(s7 <= Kb) {
		aq = 331
		ar = dW
		as = s7
		goto f
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < s9 {
		goto dg
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = ta
	if ta != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
dg:
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG == 0 {
		e = 1
		d = b
		f = 334
		goto a
	}
	jl = 334
	tb = m.G1
	Kc = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[457])))
	Kd = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[456])))
	Ke = m.Env.PyDict_SetItem(m, aG, Kc, Kd)
	a = m.M
	if Ke < 0 {
		u = jl
		v = aG
		goto c
	}
	tc = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[344])))
	Kg = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[456])))
	Kh = m.Env.PyDict_SetItem(m, aG, Kf, Kg)
	a = m.M
	if Kh < 0 {
		u = jl
		v = aG
		goto c
	}
	f1 = m.G1
	td = 0
	Ki = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[458])))
	Kj = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[347])))
	Kk = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[268])))
	Kl = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[459])))
	b9 = Fn4100(m, f1+700464, td, Ki, Kj, Kk, Kl)
	a = m.M
	if b9 == td {
		u = jl
		v = aG
		goto c
	}
	Km = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+76)) = aG
	f2 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < f2 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = f2 + 1
	if f2 == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = f2
	if f2 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aH:
	te = 0
	tf = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[268])))
	Ko = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[458])))
	Kp = m.Env.PyDict_SetItem(m, Kn, Ko, b9)
	a = m.M
	if !(te <= Kp) {
		W = c
		X = b
		Y = 334
		Z = b9
		aa = te
		goto e
	}
	tg = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < tg {
		goto dh
	}
	th = tg + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = th
	if th != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
dh:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	Kq = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[460])))
	dX = Fn4101(m, Kr, b+52, -2147483648)
	a = m.M
	if dX == 0 {
		e = 1
		d = b
		f = 355
		goto a
	}
	ti = 0
	tj = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[268])))
	Kt = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[461])))
	Ku = m.Env.PyDict_SetItem(m, Ks, Kt, dX)
	a = m.M
	if !(ti <= Ku) {
		W = c
		X = b
		Y = 355
		Z = dX
		aa = ti
		goto e
	}
	tk = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < tk {
		goto di
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = tl
	if tl != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
di:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		e = 1
		d = b
		f = 358
		goto a
	}
	tm = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[462])))
	Kw = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[463])))
	Kx = m.Env.PyDict_SetItem(m, a3, Kv, Kw)
	a = m.M
	if Kx < 0 {
		goto N
	}
	tn = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[464])))
	Kz = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[463])))
	KA = m.Env.PyDict_SetItem(m, a3, Ky, Kz)
	a = m.M
	if KA < 0 {
		goto N
	}
	to = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[344])))
	KC = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[345])))
	KD = m.Env.PyDict_SetItem(m, a3, KB, KC)
	a = m.M
	if KD < 0 {
		goto N
	}
	f3 = m.G1
	tp = 0
	KE = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[465])))
	KF = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[347])))
	KG = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[268])))
	KH = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[466])))
	ca = Fn4100(m, f3+700480, tp, KE, KF, KG, KH)
	a = m.M
	if ca == tp {
		goto N
	}
	KI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ca)+76)) = a3
	f4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < f4 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = f4 + 1
	if f4 == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = f4
	if f4 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aI:
	tq = 0
	tr = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[268])))
	KK = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[465])))
	KL = m.Env.PyDict_SetItem(m, KJ, KK, ca)
	a = m.M
	if !(tq <= KL) {
		aq = 358
		ar = ca
		as = tq
		goto f
	}
	ts = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ts {
		goto dj
	}
	tt = ts + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = tt
	if tt != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
dj:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		e = 1
		d = b
		f = 373
		goto a
	}
	hT = 373
	tu = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[467])))
	KN = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[310])))
	KO = m.Env.PyDict_SetItem(m, an, KM, KN)
	a = m.M
	if KO < 0 {
		u = hT
		v = an
		goto c
	}
	tv = m.G1
	KP = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[468])))
	KQ = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[310])))
	KR = m.Env.PyDict_SetItem(m, an, KP, KQ)
	a = m.M
	if KR < 0 {
		u = hT
		v = an
		goto c
	}
	tw = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[344])))
	KT = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[310])))
	KU = m.Env.PyDict_SetItem(m, an, KS, KT)
	a = m.M
	if KU < 0 {
		u = hT
		v = an
		goto c
	}
	f5 = m.G1
	tx = 0
	KV = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[469])))
	KW = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[347])))
	KX = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[268])))
	KY = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[470])))
	cb = Fn4100(m, f5+700496, tx, KV, KW, KX, KY)
	a = m.M
	if cb == tx {
		u = hT
		v = an
		goto c
	}
	KZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = an
	f6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < f6 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = f6 + 1
	if f6 == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = f6
	if f6 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aJ:
	ty = 0
	tz = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[268])))
	K1 = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[469])))
	K2 = m.Env.PyDict_SetItem(m, K0, K1, cb)
	a = m.M
	if !(ty <= K2) {
		W = c
		X = b
		Y = 373
		Z = cb
		aa = ty
		goto e
	}
	tA = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < tA {
		goto dk
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = tB
	if tB != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
dk:
	tC = 0
	hU = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[271])))
	tD = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[317])))
	K4 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[347])))
	K5 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[471])))
	y = Fn4105(m, tC, K3, tD, tD, K4, K5)
	a = m.M
	if y == 0 {
		e = 1
		d = b
		f = 379
		goto a
	}
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		W = c
		X = b
		Y = 379
		Z = y
		aa = tC
		goto e
	}
	tE = 379
	tF = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[472])))
	K7 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[473])))
	K8 = m.Env.PyDict_SetItem(m, bB, K6, K7)
	a = m.M
	if K8 < 0 {
		c3 = tE
		c4 = bB
		goto p
	}
	K9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	La = m.G10
	Lb = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(Lb)+uint32(_consts[474])))
	if K9 != La {
		goto fQ
	}
	Lc = m.Env.PyDict_SetItem(m, y, tG, bB)
	a = m.M
	tH = Lc
fR:
	if tH < 0 {
		c3 = tE
		c4 = bB
		goto p
	}
	tI = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < tI {
		goto dl
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = tJ
	if tJ != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dl:
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH != 0 {
		goto fS
	}
	W = c
	X = b
	Y = 387
	Z = y
	aa = 0
	goto e
fQ:
	Ld = m.Env.PyObject_SetItem(m, y, tG, bB)
	a = m.M
	tH = Ld
	goto fR
fS:
	jm = 387
	tK = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[475])))
	Lf = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[364])))
	Lg = m.Env.PyDict_SetItem(m, aH, Le, Lf)
	a = m.M
	if Lg < 0 {
		c3 = jm
		c4 = aH
		goto p
	}
	tL = m.G1
	Lh = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[344])))
	Li = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[310])))
	Lj = m.Env.PyDict_SetItem(m, aH, Lh, Li)
	a = m.M
	if Lj < 0 {
		c3 = jm
		c4 = aH
		goto p
	}
	f7 = m.G1
	tM = 0
	Lk = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[476])))
	Ll = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[347])))
	Lm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[268])))
	Ln = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[477])))
	bC = Fn4100(m, f7+700512, tM, Lk, Ll, Lm, Ln)
	a = m.M
	if bC == tM {
		c3 = jm
		c4 = aH
		goto p
	}
	Lo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = aH
	f8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < f8 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = f8 + 1
	if f8 == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = f8
	if f8 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aK:
	Lp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Lq = m.G10
	Lr = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[478])))
	if Lp != Lq {
		goto fT
	}
	Ls = m.Env.PyDict_SetItem(m, y, tN, bC)
	a = m.M
	tO = Ls
fU:
	tP = 0
	if tP <= tO {
		goto fV
	}
	hZ = 387
	h0 = bC
	h1 = tP
	h2 = 0
	goto O
fT:
	Lt = m.Env.PyObject_SetItem(m, y, tN, bC)
	a = m.M
	tO = Lt
	goto fU
fV:
	tQ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < tQ {
		goto dm
	}
	tR = tQ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = tR
	if tR != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
dm:
	jn = 0
	Lu = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[309])))
	a4 = Fn4097(m, Lv)
	a = m.M
	if a4 == 0 {
		W = c
		X = b
		Y = 394
		Z = y
		aa = jn
		goto e
	}
	Lw = m.G12
	if a4 == Lw {
		goto dn
	}
	Lx = m.G11
	if a4 == Lx {
		goto dn
	}
	Ly = m.G5
	if a4 != Ly {
		goto fW
	}
dn:
	Lz = m.G12
	tV = base.B2i32(a4 == Lz)
fX:
	tW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < tW {
		goto do
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = tX
	if tX != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
do:
	if tV == 0 {
		goto R
	}
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 != 0 {
		goto fY
	}
	W = c
	X = b
	Y = 396
	Z = y
	aa = jn
	goto e
fW:
	tS = 0
	tT = m.Env.PyObject_IsTrue(m, a4)
	a = m.M
	if tS <= tT {
		tV = tT
		goto fX
	}
	tU = 0
	uD = 394
	uE = a4
	uF = y
	uG = tU
	uH = tS
	uI = tU
	goto bG
R:
	t9 = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[271])))
	LR = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[317])))
	LS = m.G8
	aI = Fn4107(m, LS, LR, LQ, y)
	a = m.M
	if aI != 0 {
		goto fZ
	}
	W = c
	X = b
	Y = 379
	Z = y
	aa = jn
	goto e
fY:
	tY = 0
	tZ = 396
	t0 = m.G1
	LA = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[475])))
	LB = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[364])))
	LC = m.Env.PyDict_SetItem(m, a5, LA, LB)
	a = m.M
	if LC < tY {
		wJ = tY
		goto bz
	}
	t1 = 0
	t2 = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[344])))
	LE = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[345])))
	LF = m.Env.PyDict_SetItem(m, a5, LD, LE)
	a = m.M
	if LF < t1 {
		wJ = t1
		goto bz
	}
	t3 = 0
	f9 = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[479])))
	LH = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[347])))
	LI = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[268])))
	LJ = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[480])))
	bD = Fn4100(m, f9+700528, t3, LG, LH, LI, LJ)
	a = m.M
	if bD == 0 {
		hZ = tZ
		h0 = a5
		h1 = 0
		h2 = t3
		goto O
	}
	LK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = a5
	ga = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ga {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ga + 1
	if ga == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ga
	if ga != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
aL:
	LL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	LM = m.G10
	LN = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[481])))
	if LL != LM {
		goto f0
	}
	LO = m.Env.PyDict_SetItem(m, y, t4, bD)
	a = m.M
	t5 = LO
f1:
	t6 = 0
	if t6 <= t5 {
		goto f2
	}
	jG = 396
	jH = y
	jI = bD
	jJ = t6
	goto ai
f0:
	LP = m.Env.PyObject_SetItem(m, y, t4, bD)
	a = m.M
	t5 = LP
	goto f1
f2:
	t7 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < t7 {
		goto R
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = t8
	if t8 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto R
fZ:
	LT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	jo = 378
	LU = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(LU)+uint32(_consts[280])))
	cc = Fn4097(m, LV)
	a = m.M
	if cc == 0 {
		c3 = jo
		c4 = aI
		goto p
	}
	LW = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[482])))
	LX = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	ub = *(*int32)(unsafe.Add(a, uint32(LX)+72))
	if ub == 0 {
		goto f3
	}
	LY = m.T0[ub].(func(*base.Module, int32, int32) int32)(m, cc, ua)
	a = m.M
	cK = LY
f4:
	if cK != 0 {
		goto f5
	}
	uc = 0
	k = c
	l = b
	n = jo
	o = y
	p = aI
	q = uc
	r = cc
	s = uc
	goto b
f3:
	LZ = m.Env.PyObject_GetAttr(m, cc, ua)
	a = m.M
	cK = LZ
	goto f4
f5:
	ud = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ud {
		goto dp
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = ue
	if ue != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
dp:
	uf = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uf
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uf
	ug = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ug
	L0 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[483])))
	if cL == ug {
		um = cK
		goto f6
	}
	uh = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < uh {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = uh + 1
f7:
	gb = m.Env.PyObject_Vectorcall(m, cK, b+52, int32(-2147483648), cL)
	a = m.M
	ui = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ui {
		goto dq
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = uj
	if uj != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
dq:
	uk = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < uk {
		goto dr
	}
	ul = uk + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = ul
	if ul != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
dr:
	if gb != 0 {
		goto eD
	}
	um = 0
f6:
	jp = 378
	jq = um
	jr = y
	js = aI
	goto bI
eE:
	ur = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < ur {
		goto ds
	}
	us = ur + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = us
	if us != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
ds:
	ut = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ut {
		goto dt
	}
	uu = ut + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = uu
	if uu != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
dt:
	uv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < uv {
		goto du
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = uw
	if uw != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
du:
	Ma = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[367])))
	dZ = Fn4097(m, Mb)
	a = m.M
	if dZ == 0 {
		e = 1
		d = b
		f = 400
		goto a
	}
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jt
	ju = m.G1
	Mc = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Mc
	Md = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Md
	cM = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[484])))
	if cM == jt {
		uC = dZ
		goto f8
	}
	ux = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < ux {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = ux + 1
f9:
	d0 = m.Env.PyObject_Vectorcall(m, dZ, b+52, int32(-2147483647), cM)
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < uy {
		goto dv
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = uz
	if uz != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
dv:
	uA = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < uA {
		goto dw
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = uB
	if uB != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
dw:
	if d0 != 0 {
		goto eB
	}
	uC = 0
f8:
	jv = 0
	uD = 400
	uE = uC
	uF = jv
	uG = jv
	uH = jv
	uI = jt
	goto bG
eC:
	uL = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < uL {
		goto dx
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = uM
	if uM != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
dx:
	uN = 401
	Mh = m.G1
	Mi = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[367])))
	gc = Fn4097(m, Mi)
	a = m.M
	if gc == 0 {
		e = 1
		d = b
		f = uN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[485])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Mk
	d1 = Fn4101(m, gc, b+52, -2147483647)
	a = m.M
	uO = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < uO {
		goto dy
	}
	uP = uO + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = uP
	if uP != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
dy:
	if d1 == 0 {
		e = 1
		d = b
		f = uN
		goto a
	}
	jw = 0
	uQ = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[268])))
	Mm = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[485])))
	Mn = m.Env.PyDict_SetItem(m, Ml, Mm, d1)
	a = m.M
	if !(jw <= Mn) {
		W = c
		X = b
		Y = 401
		Z = d1
		aa = jw
		goto e
	}
	uR = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < uR {
		goto dz
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = uS
	if uS != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
dz:
	Mo = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[311])))
	bE = Fn4097(m, Mp)
	a = m.M
	if bE == 0 {
		e = 1
		d = b
		f = 404
		goto a
	}
	Mq = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[316])))
	cN = Fn4097(m, Mr)
	a = m.M
	if cN == 0 {
		W = c
		X = b
		Y = 404
		Z = bE
		aa = jw
		goto e
	}
	Ms = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[485])))
	d2 = Fn4097(m, Mt)
	a = m.M
	if d2 == 0 {
		bK = c
		bL = b
		bM = 404
		bN = bE
		bO = cN
		bP = 0
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cN
	d3 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if d3 == 0 {
		cY = 404
		cZ = d2
		c0 = bE
		c1 = 0
		c2 = cN
		goto q
	}
	uT = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < uT {
		goto dA
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = uU
	if uU != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
dA:
	uV = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < uV {
		goto dB
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = uW
	if uW != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
dB:
	d4 = Fn4098(m, bE, d3)
	a = m.M
	if d4 == 0 {
		wH = bE
		wI = d3
		goto bA
	}
	uX = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < uX {
		goto dC
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = uY
	if uY != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
dC:
	uZ = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < uZ {
		goto dD
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = u0
	if u0 != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d4
	u1 = 404
	u2 = 0
	ac = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ac == 0 {
		gt = u1
		gu = d4
		gv = 0
		gw = u2
		goto z
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < u3 {
		goto dE
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = u4
	if u4 != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
dE:
	u5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < u5 {
		goto ga
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = u5 + 1
ga:
	x = Fn4103(m, ac)
	a = m.M
	if x == 0 {
		gt = u1
		gu = ac
		gv = ac
		gw = u2
		goto z
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < u6 {
		goto dF
	}
	u7 = u6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = u7
	if u7 != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dF:
	A = Fn4104(m, x)
	a = m.M
	if A == 0 {
		wH = x
		wI = ac
		goto bA
	}
	jx = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[486])))
	Mu = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[347])))
	Mv = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[487])))
	j = Fn4105(m, A, x, u8, u8, Mu, Mv)
	a = m.M
	if j == 0 {
		u9 = 0
		wE = ac
		wF = u9
		wG = u9
		goto bB
	}
	if x == ac {
		goto gb
	}
	va = 0
	Mw = m.G1
	Mx = m.Env.PyDict_SetItemString(m, j, Mw+79956, ac)
	a = m.M
	if !(va <= Mx) {
		at = c
		au = b
		av = 404
		aw = A
		ax = x
		ay = ac
		az = j
		aA = va
		aB = 0
		goto j
	}
gb:
	vb = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < vb {
		goto dG
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = vc
	if vc != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
dG:
	hV = 412
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		cY = hV
		cZ = A
		c0 = x
		c1 = 0
		c2 = j
		goto q
	}
	vd = 0
	ve = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[488])))
	Mz = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[489])))
	MA = m.Env.PyDict_SetItem(m, aK, My, Mz)
	a = m.M
	if !(vd <= MA) {
		at = c
		au = b
		av = hV
		aw = A
		ax = x
		ay = aK
		az = j
		aA = vd
		aB = 0
		goto j
	}
	vf = m.G1
	MB = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[344])))
	MC = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[376])))
	MD = m.Env.PyDict_SetItem(m, aK, MB, MC)
	a = m.M
	if MD < 0 {
		cY = hV
		cZ = A
		c0 = x
		c1 = aK
		c2 = j
		goto q
	}
	gd = m.G1
	vg = 0
	ME = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[490])))
	MF = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[347])))
	MG = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[268])))
	MH = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[491])))
	bF = Fn4100(m, gd+700544, vg, ME, MF, MG, MH)
	a = m.M
	if bF == vg {
		cY = hV
		cZ = A
		c0 = x
		c1 = aK
		c2 = j
		goto q
	}
	MI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = aK
	ge = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < ge {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ge + 1
	if ge == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = ge
	if ge != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aM:
	MJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	MK = m.G10
	ML = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[398])))
	if MJ != MK {
		goto gc
	}
	MM = m.Env.PyDict_SetItem(m, j, vh, bF)
	a = m.M
	vi = MM
gd:
	vj = 0
	if vj <= vi {
		goto ge
	}
	cV = 412
	cW = bF
	cX = vj
w:
	ws = 0
	wt = cV
	wu = A
	wv = x
	ww = ws
	wx = j
	wy = ws
	wz = cW
	wA = cX
	goto bF
gc:
	MN = m.Env.PyObject_SetItem(m, j, vh, bF)
	a = m.M
	vi = MN
	goto gd
ge:
	vk = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < vk {
		goto dH
	}
	vl = vk + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = vl
	if vl != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
dH:
	MO = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[314])))
	a6 = Fn4097(m, MP)
	a = m.M
	if a6 == 0 {
		goto bC
	}
	gf = 416
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		vm = 0
		ej = gf
		ek = a6
		el = A
		em = x
		en = vm
		eo = j
		ep = vm
		goto x
	}
	vn = 0
	vo = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[450])))
	MR = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[376])))
	MS = m.Env.PyDict_SetItem(m, ao, MQ, MR)
	a = m.M
	if MS < vn {
		ej = gf
		ek = a6
		el = A
		em = x
		en = vn
		eo = j
		ep = ao
		goto x
	}
	vp = 0
	vq = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[492])))
	MU = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[493])))
	MV = m.Env.PyDict_SetItem(m, ao, MT, MU)
	a = m.M
	if MV < vp {
		ej = gf
		ek = a6
		el = A
		em = x
		en = vp
		eo = j
		ep = ao
		goto x
	}
	vr = 0
	vs = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[344])))
	MX = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[485])))
	MY = m.Env.PyDict_SetItem(m, ao, MW, MX)
	a = m.M
	if MY < vr {
		ej = gf
		ek = a6
		el = A
		em = x
		en = vr
		eo = j
		ep = ao
		goto x
	}
	jy = 0
	gg = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[494])))
	M0 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[347])))
	M1 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[268])))
	M2 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[495])))
	cO = Fn4100(m, gg+700560, jy, MZ, M0, M1, M2)
	a = m.M
	if cO == jy {
		ej = gf
		ek = a6
		el = A
		em = x
		en = jy
		eo = j
		ep = ao
		goto x
	}
	M3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+76)) = ao
	gh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gh {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gh + 1
	if gh == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = gh
	if gh != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cO
	cP = Fn4101(m, a6, b+52, -2147483647)
	a = m.M
	vt = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < vt {
		goto dI
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = vu
	if vu != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
dI:
	vv = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < vv {
		goto dJ
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = vw
	if vw != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dJ:
	if cP == 0 {
		goto bC
	}
	M4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	M5 = m.G10
	M6 = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[455])))
	if M4 != M5 {
		goto gf
	}
	M7 = m.Env.PyDict_SetItem(m, j, vx, cP)
	a = m.M
	vy = M7
gg:
	vz = 0
	if vz <= vy {
		goto gh
	}
	cV = 416
	cW = cP
	cX = vz
	goto w
gf:
	M8 = m.Env.PyObject_SetItem(m, j, vx, cP)
	a = m.M
	vy = M8
	goto gg
gh:
	vA = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < vA {
		goto dK
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = vB
	if vB != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
dK:
	M9 = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(M9)+uint32(_consts[314])))
	a7 = Fn4097(m, Na)
	a = m.M
	if a7 == 0 {
		goto bD
	}
	jz = 419
	Nb = m.G1
	Nc = *(*int32)(unsafe.Add(a, uint32(Nb)+uint32(_consts[321])))
	d5 = Fn4097(m, Nc)
	a = m.M
	if d5 == 0 {
		goto bE
	}
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hW
	Nd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nd
	vC = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[496])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ne
	cQ = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[497])))
	if cQ == hW {
		gp = jz
		gq = hW
		gr = a7
		gs = d5
		goto A
	}
	vD = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < vD {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = vD + 1
gi:
	cR = m.Env.PyObject_Vectorcall(m, d5, b+52, int32(-2147483647), cQ)
	a = m.M
	vE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < vE {
		goto dL
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = vF
	if vF != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dL:
	vG = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < vG {
		goto dM
	}
	vH = vG + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = vH
	if vH != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
dM:
	if cR == 0 {
		gp = jz
		gq = hW
		gr = a7
		gs = 0
		goto A
	}
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		gi = 0
		eq = 418
		er = A
		es = x
		et = gi
		eu = cR
		ev = j
		ew = gi
		ex = gi
		ey = a7
		ez = gi
		eA = gi
		goto T
	}
	vI = 0
	vJ = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[450])))
	Ng = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[316])))
	Nh = m.Env.PyDict_SetItem(m, a8, Nf, Ng)
	a = m.M
	if Nh < vI {
		hY = vI
		goto P
	}
	vK = 0
	vL = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[492])))
	Nj = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[493])))
	Nk = m.Env.PyDict_SetItem(m, a8, Ni, Nj)
	a = m.M
	if Nk < vK {
		hY = vK
		goto P
	}
	vM = 0
	vN = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[344])))
	Nm = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[485])))
	Nn = m.Env.PyDict_SetItem(m, a8, Nl, Nm)
	a = m.M
	if Nn < vM {
		hY = vM
		goto P
	}
	jA = 0
	gj = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[494])))
	Np = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[347])))
	Nq = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[268])))
	Nr = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[498])))
	cS = Fn4100(m, gj+700576, jA, No, Np, Nq, Nr)
	a = m.M
	if cS == jA {
		hY = jA
		goto P
	}
	Ns = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+76)) = a8
	gk = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < gk {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gk + 1
	if gk == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = gk
	if gk != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cS
	gl = Fn4101(m, cR, b+52, -2147483647)
	a = m.M
	vO = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < vO {
		goto dN
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = vP
	if vP != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
dN:
	vQ = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < vQ {
		goto dO
	}
	vR = vQ + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = vR
	if vR != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dO:
	if gl == 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gl
	cT = Fn4101(m, a7, b+52, -2147483647)
	a = m.M
	vS = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < vS {
		goto dP
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = vT
	if vT != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
dP:
	vU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < vU {
		goto dQ
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = vV
	if vV != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dQ:
	if cT == 0 {
		goto bD
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Nu = m.G10
	Nv = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(Nv)+uint32(_consts[455])))
	if Nt != Nu {
		goto gj
	}
	Nw = m.Env.PyDict_SetItem(m, j, vW, cT)
	a = m.M
	vX = Nw
gk:
	vY = 0
	if vY <= vX {
		goto gl
	}
	cV = 418
	cW = cT
	cX = vY
	goto w
gj:
	Nx = m.Env.PyObject_SetItem(m, j, vW, cT)
	a = m.M
	vX = Nx
	goto gk
gl:
	vZ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < vZ {
		goto dR
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = v0
	if v0 != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dR:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		cY = 425
		cZ = A
		c0 = x
		c1 = 0
		c2 = j
		goto q
	}
	v1 = 0
	hX = 425
	v2 = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[450])))
	Nz = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[499])))
	NA = m.Env.PyDict_SetItem(m, ap, Ny, Nz)
	a = m.M
	if NA < v1 {
		cV = hX
		cW = ap
		cX = v1
		goto w
	}
	v3 = 0
	v4 = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[492])))
	NC = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[493])))
	ND = m.Env.PyDict_SetItem(m, ap, NB, NC)
	a = m.M
	if ND < v3 {
		cV = hX
		cW = ap
		cX = v3
		goto w
	}
	v5 = 0
	v6 = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[344])))
	NF = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[485])))
	NG = m.Env.PyDict_SetItem(m, ap, NE, NF)
	a = m.M
	if NG < v5 {
		cV = hX
		cW = ap
		cX = v5
		goto w
	}
	jB = 0
	gm = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[494])))
	NI = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[347])))
	NJ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[268])))
	NK = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[500])))
	bG = Fn4100(m, gm+700592, jB, NH, NI, NJ, NK)
	a = m.M
	if bG == jB {
		cV = hX
		cW = ap
		cX = jB
		goto w
	}
	NL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+76)) = ap
	gn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gn {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gn + 1
	if gn == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = gn
	if gn != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aP:
	NM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	NN = m.G10
	NO = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(NO)+uint32(_consts[455])))
	if NM != NN {
		goto gm
	}
	NP = m.Env.PyDict_SetItem(m, j, v7, bG)
	a = m.M
	v8 = NP
gn:
	v9 = 0
	if v9 <= v8 {
		goto gp
	}
	gp = 425
	gq = 0
	gr = bG
	gs = v9
	goto A
gm:
	NQ = m.Env.PyObject_SetItem(m, j, v7, bG)
	a = m.M
	v8 = NQ
	goto gn
gp:
	wa = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < wa {
		goto dS
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = wb
	if wb != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
dS:
	NR = m.G1
	NS = *(*int32)(unsafe.Add(a, uint32(NR)+uint32(_consts[486])))
	cU = Fn4107(m, A, NS, x, j)
	a = m.M
	if cU == 0 {
		wc = 0
		wE = wc
		wF = j
		wG = wc
		goto bB
	}
	NT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cU)
	a = m.M
	wd = 0
	we = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[268])))
	NV = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[486])))
	NW = m.Env.PyDict_SetItem(m, NU, NV, cU)
	a = m.M
	if !(wd <= NW) {
		gp = 404
		gq = 0
		gr = cU
		gs = wd
		goto A
	}
	wf = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < wf {
		goto dT
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = wg
	if wg != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
dT:
	wh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < wh {
		goto dU
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = wi
	if wi != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
dU:
	wj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < wj {
		goto dV
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = wk
	if wk != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
dV:
	wl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < wl {
		goto dW
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = wm
	if wm != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
dW:
	cd = m.Env.PyDict_New(m)
	a = m.M
	if cd == 0 {
		goto g
	}
	wn = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[501])))
	NY = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[502])))
	NZ = m.Env.PyDict_SetItem(m, cd, NX, NY)
	a = m.M
	if NZ < 0 {
		goto aQ
	}
	wo = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[503])))
	N1 = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[504])))
	N2 = m.Env.PyDict_SetItem(m, cd, N0, N1)
	a = m.M
	if N2 < 0 {
		goto aQ
	}
	wp = m.G1
	N3 = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[268])))
	N4 = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[505])))
	N5 = m.Env.PyDict_SetItem(m, N3, N4, cd)
	a = m.M
	if N5 < 0 {
		goto aQ
	}
	wq = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < wq {
		bQ = b
		goto l
	}
	wr = wq + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = wr
	if wr != 0 {
		bQ = b
		goto l
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	bQ = b
	goto l
aQ:
	W = c
	X = b
	Y = 1
	Z = cd
	aa = 0
	goto e
d1:
	Od = m.Env.PyErr_Occurred(m)
	a = m.M
	if Od != 0 {
		bQ = d
		goto l
	}
	Oe = m.G1
	Of = m.G3
	Og = *(*int32)(unsafe.Add(a, uint32(Of)))
	m.Env.PyErr_SetString(m, Og, Oe+15486)
	a = m.M
	bQ = d
	goto l
d3:
	x1 = 0
	goto d4
}
func Fn4399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cl, b, at, H, au, V, av, W, aw, X, ax, cm, cn, Y, ay int32
	var Z, az, aa, aA, I, co, cp, cq, cr, cs, aB, aC, ab, ac, ct, ad int32
	var ae, l, n, cu, cv, cw, cx, aD, aE, cy, c, o, cz, af, cA, u int32
	var aF, aG, cB, cC, cD, aH, g, cE, aI, cF, aJ, cG, cH, k, aK, aL int32
	var aM, J, aN, cI, aO, cJ, aP, cK, cL, p, aQ, cM, ag, cN, v, aR int32
	var aS, cO, cP, cQ, aT, h, cR, aU, cS, aV, cT, cU, d, aW, aX, aY int32
	var cV, cW, ah, ai, aZ, a0, a1, a2, w, q, a3, a4, x, a5, a6, a7 int32
	var a8, cX, cY, aj, ak, a9, ba, bb, bc, y, r, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, cZ, al, c0, z, bn, bo, c1, c2, c3, bp, bq int32
	var br, bs, bt, i, c4, bu, c5, bv, c6, c7, f, bw, bx, by, c8, c9 int32
	var am, an, bz, bA, bB, bC, A, s, bD, bE, B, bF, bG, bH, bI, da int32
	var db, ao, ap, bJ, bK, bL, bM, C, t, bN, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, bW, bX, K, aq, bY, bZ, b0, ar, D, E, b1, b2, L, N int32
	var b3, b4, b5, b6, e, b7, j, O, b8, b9, P, ca, cb, Q, cc, cd int32
	var F, R, dc, dd, de, S, ce, cf, T, cg, ch, U, ci, cj, ck, G int32
	var df, dg int64
	_, _ = cq, de
	as = 0
	cl = m.G0
	b = cl - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	at = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[506])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[507])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dg
	if l3 == as {
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto e
	}
	if H == 0 {
		goto s
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 30084
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 21106
	co = m.G13
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, I+104387, b)
	a = m.M
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if T == 0 {
		goto i
	}
	cg = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cg {
		goto i
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ch
	if ch != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto j
	}
	ci = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ci {
		goto j
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cj
	if cj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
j:
	ck = m.G1
	Fn4242(m, ck+30053, 425, ck+919)
	a = m.M
	G = 0
g:
	m.G0 = b + 96
	return G
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if S == 0 {
		goto f
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ce {
		goto f
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cf
	if cf != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 30084
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 21106
	dc = m.G13
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, R+104387, b+32)
	a = m.M
	goto e
T:
	F = n + 2
	goto c
U:
	F = n + 3
	goto c
V:
	F = l2 + ac
	goto c
h:
	aE = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(b)+88))
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cz = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[508])))
	af = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[509])))
	cA = *(*int32)(unsafe.Add(a, uint32(af)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cz, af, cA)
	a = m.M
	if u == 0 {
		goto W
	}
	aF = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aF {
		g = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aF + 1
	g = u
v:
	cE = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[510])))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if aJ == 0 {
		goto X
	}
	cG = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, g, aI)
	a = m.M
	k = cG
Y:
	if k != 0 {
		goto Z
	}
	L = g
	N = 428
aa:
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b3 {
		e = N
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b4
	if b4 != 0 {
		e = N
		goto a
	}
	b5 = L
	b6 = N
ab:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	e = b6
a:
	b7 = m.G1
	Fn4242(m, b7+30053, e, b7+919)
	a = m.M
	j = 0
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
k:
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if P == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
l:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q == 0 {
		G = j
		goto g
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		G = j
		goto g
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	if cd != 0 {
		G = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = j
	goto g
w:
	aB = 3
	aC = l2 & aB
	if aC == aB {
		ae = l2
		goto ac
	}
	ab = b + 80 + l2<<2
	ac = 0
ad:
	ct = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ct == 0 {
		goto V
	}
	ad = ac + 1
	if aC^ad != 3 {
		ab = ab + 4
		ac = ad
		goto ad
	}
	ae = l2 + ad
ac:
	if uint32(l2) < 3 {
		goto h
	}
	l = b + 80 + ae<<2
	n = ae
ae:
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if cu == 0 {
		F = n
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if cv != 0 {
		goto af
	}
	F = n + 1
	goto c
Q:
	cr = m.G1
	cs = Fn4333(m, l3, au, b+64, b+80, l2, H, cr+30084)
	a = m.M
	if cs < 0 {
		goto e
	}
	goto w
s:
	if l2 != 3 {
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto h
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	cm = m.G1
	cn = Fn4333(m, l3, au, b+64, b+80, l2, H, cm+30084)
	a = m.M
	if cn < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto w
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	goto t
R:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	goto u
af:
	cw = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if cw == 0 {
		goto T
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if cx == 0 {
		goto U
	}
	aD = n + 4
	if aD != 3 {
		l = l + 16
		n = aD
		goto ae
	}
	goto h
W:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto x
	}
	cB = m.G17
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, aG, cC)
	a = m.M
	if cD != 0 {
		goto am
	}
	e = 428
	goto a
x:
	aH = Fn4249(m, af)
	a = m.M
	if aH != 0 {
		g = aH
		goto v
	}
	e = 428
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
X:
	cH = m.Env.PyObject_GetAttr(m, g, aI)
	a = m.M
	k = cH
	goto Y
Z:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aM = m.Env.PyObject_IsInstance(m, o, k)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if aM == -1 {
		goto an
	}
	if 1073741823 < J {
		goto z
	}
	aN = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if aM == 0 {
		goto ao
	}
	cI = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[511])))
	cJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aP == 0 {
		goto ap
	}
	cK = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, o, aO)
	a = m.M
	p = cK
aq:
	if p != 0 {
		goto ar
	}
	e = 429
	goto a
m:
	b1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b1 {
		j = D
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b2
	if b2 != 0 {
		j = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	j = D
	goto d
A:
	bY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bY {
		goto B
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ
	if bZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
B:
	b0 = m.G1
	Fn4242(m, b0+30053, bX, b0+919)
	a = m.M
	ar = 0
	if aq == ar {
		j = ar
		goto d
	}
	D = ar
	E = aq
	goto m
b:
	bW = m.G1
	Fn4242(m, bW+30053, 430, bW+919)
	a = m.M
	D = 0
	E = p
	goto m
n:
	c4 = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[510])))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bv == 0 {
		goto as
	}
	c6 = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, i, bu)
	a = m.M
	f = c6
at:
	if f != 0 {
		goto au
	}
	bX = 432
	K = i
	aq = 0
	goto A
av:
	bs = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	bt = 428
	if bs != 0 {
		e = bt
		goto a
	}
	b5 = k
	b6 = bt
	goto ab
aw:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto b
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
an:
	if J <= 1073741823 {
		goto av
	}
	e = 428
	goto a
ao:
	bm = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[508])))
	al = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[509])))
	c0 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, al, c0)
	a = m.M
	if z == 0 {
		goto ax
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		i = z
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bn + 1
	i = z
	goto n
ap:
	cL = m.Env.PyObject_GetAttr(m, o, aO)
	a = m.M
	p = cL
	goto aq
ar:
	aQ = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[508])))
	ag = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[509])))
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cM, ag, cN)
	a = m.M
	if v == 0 {
		goto ay
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		h = v
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aR + 1
	h = v
C:
	cR = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[510])))
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if aV == 0 {
		goto az
	}
	cT = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, h, aU)
	a = m.M
	d = cT
aA:
	if d != 0 {
		goto aB
	}
	bX = 430
	K = h
	aq = p
	goto A
ay:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto aC
	}
	cO = m.G17
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, aS, cP)
	a = m.M
	if cQ == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	aT = Fn4249(m, ag)
	a = m.M
	if aT == 0 {
		goto b
	}
	h = aT
	goto C
az:
	cU = m.Env.PyObject_GetAttr(m, h, aU)
	a = m.M
	d = cU
	goto aA
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
aD:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = m.G22
	if cV == cW {
		goto aE
	}
	w = c
	q = 0
	a3 = b + 68
	a4 = -2147483647
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	x = Fn4239(m, w, a3, a4)
	a = m.M
	if q == 0 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if x == 0 {
		goto aw
	}
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cY = m.G22
	if cX == cY {
		goto aG
	}
	y = d
	r = 0
	bd = b + 68
	be = -2147483646
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bf = Fn4239(m, y, bd, be)
	a = m.M
	if r == 0 {
		goto p
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto p
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	bi = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
F:
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto G
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if bf != 0 {
		D = bf
		E = p
		goto m
	}
	goto b
aE:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aZ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aZ + 1
aI:
	a0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a0 + 1
aJ:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto H
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	w = ah
	q = ai
	a3 = b + 64
	a4 = 2
	goto aF
aG:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a9 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a9 + 1
aK:
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ba {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ba + 1
aL:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto I
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	y = aj
	r = ak
	bd = b + 64
	be = 3
	goto aH
ax:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto J
	}
	c1 = m.G17
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bo, c2)
	a = m.M
	if c3 != 0 {
		goto aM
	}
	e = 432
	goto a
J:
	bp = Fn4249(m, al)
	a = m.M
	if bp != 0 {
		i = bp
		goto n
	}
	e = 432
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
as:
	c7 = m.Env.PyObject_GetAttr(m, i, bu)
	a = m.M
	f = c7
	goto at
au:
	bw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bw {
		goto K
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bx
	if bx != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
aN:
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = m.G22
	if c8 == c9 {
		goto aO
	}
	A = c
	s = 0
	bD = b + 68
	bE = -2147483647
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	B = Fn4239(m, A, bD, bE)
	a = m.M
	if s == 0 {
		goto q
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bF {
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	if B != 0 {
		goto aQ
	}
	L = f
	N = 432
	goto aa
aO:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bz {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bz + 1
aR:
	bA = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bA {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bA + 1
aS:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto M
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	A = am
	s = an
	bD = b + 64
	bE = 2
	goto aP
aQ:
	da = *(*int32)(unsafe.Add(a, uint32(f)+4))
	db = m.G22
	if da == db {
		goto aT
	}
	C = f
	t = 0
	bN = b + 68
	bO = -2147483646
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	bP = Fn4239(m, C, bN, bO)
	a = m.M
	if t == 0 {
		goto r
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bQ {
		goto r
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bR
	if bR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	if bP != 0 {
		j = bP
		goto d
	}
	e = 432
	goto a
aT:
	ao = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bJ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bJ + 1
aV:
	bK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bK {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bK + 1
aW:
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bL {
		goto P
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bM
	if bM != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	C = ao
	t = ap
	bN = b + 64
	bO = 3
	goto aU
}
func Fn4408(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn4403(m, l0)
	return a
}
