//go:build !arm64 && !amd64

package p28

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p27"
	"unsafe"
)

func Fn1397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn5765(m *base.Module, l0 int32) int32 {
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
	var rs, Ha, Hb, Hc, rt, Hd, He, Hf, eu, ru, Hg, Hh, Hi, Hj, at, Hk int32
	var Hl, ev, Hm, Hn, Ho, rv, Hp, Hq, rw, rx, ry, rz, Hr, rA, Hs, Ht int32
	var rB, Hu, Hv, Hw, Hx, bj, rC, Hy, Hz, HA, rD, HB, HC, rE, rF, rG int32
	var rH, HD, rI, HE, HF, rJ, HG, HH, HI, HJ, bk, rK, HK, HL, HM, rL int32
	var HN, HO, rM, rN, rO, rP, gK, aK, rQ, rR, HP, HQ, HR, rS, rT, HS int32
	var HT, HU, iQ, ew, HV, HW, HX, HY, bZ, HZ, ex, iR, H0, H1, b0, rU int32
	var rV, H2, H3, H4, rW, H5, H6, rX, rY, rZ, r0, iS, H7, H8, du, iT int32
	var H9, r1, Ia, b1, r2, b2, r3, r4, r5, r6, r7, iU, bl, iV, r8, r9 int32
	var Ib, Ic, Id, gL, ey, Ie, If, Ig, Ih, b3, Ii, ez, sa, eA, sb, sc int32
	var sd, se, iW, Ij, Ik, b4, sf, sg, sh, Il, Im, In, si, Io, Ip, sj int32
	var sk, sl, sm, eB, aL, sn, so, Iq, Ir, Is, gM, eC, It, Iu, Iv, Iw int32
	var b5, Ix, eD, iX, Iy, Iz, b6, sp, sq, sr, IA, IB, IC, ss, ID, IE int32
	var st, su, sv, sw, iY, bm, sx, sy, IF, IG, IH, gN, eE, II, IJ, IK int32
	var IL, au, IM, IN, eF, IO, IP, IQ, sz, IR, IS, sA, sB, sC, sD, dv int32
	var IT, IU, J, sE, IV, b7, IW, IX, av, IY, IZ, bn, I0, I1, b8, sF int32
	var sG, sH, sI, sJ, sK, I2, I3, dw, dx, sL, sM, sN, sO, sP, sQ, sR int32
	var I4, iZ, I5, b9, sS, eG, sT, sU, sV, sW, sX, sY, sZ, s0, s1, gO int32
	var i0, dy, s2, s3, s4, s5, s6, s7, I6, I7, I8, s8, s9, ta, tb, tc int32
	var td, te, tf, tg, th, ti, R, tj, gP, tk, I9, Ja, Jb, tl, tm, Jc int32
	var Jd, Je, tn, to, Jf, Jg, Jh, gQ, eH, Ji, Jj, Jk, Jl, bo, Jm, eI int32
	var tp, tq, Jn, Jo, Jp, tr, ts, aw, tt, tu, Jq, Jr, Js, tv, tw, Jt int32
	var Ju, Jv, tx, ty, Jw, Jx, Jy, gR, eJ, Jz, JA, JB, JC, bp, JD, eK int32
	var tz, tA, JE, JF, JG, tB, tC, D, tD, dz, tE, JH, JI, JJ, tF, tG int32
	var JK, JL, JM, tH, tI, JN, JO, JP, tJ, tK, JQ, JR, JS, tL, tM, JT int32
	var JU, JV, gS, eL, JW, JX, JY, JZ, bq, J0, eM, tN, tO, J1, J2, J3 int32
	var tP, tQ, ax, tR, tS, J4, J5, J6, tT, tU, J7, J8, J9, tV, tW, Ka int32
	var Kb, Kc, gT, eN, Kd, Ke, Kf, Kg, br, Kh, eO, tX, tY, Ki, Kj, Kk int32
	var tZ, t0, ab, t1, i1, t2, Kl, Km, Kn, t3, t4, Ko, Kp, Kq, gU, eP int32
	var Kr, Ks, Kt, Ku, bs, Kv, eQ, t5, t6, Kw, Kx, Ky, t7, t8, U, t9 int32
	var ua, Kz, KA, KB, ub, uc, KC, KD, KE, ud, ue, KF, KG, KH, uf, ug int32
	var KI, KJ, KK, uh, ui, KL, KM, KN, gV, eR, KO, KP, KQ, KR, aM, KS int32
	var KT, i2, uj, eS, uk, ul, KU, KV, KW, um, un, E, uo, dA, KX, KY int32
	var KZ, K0, up, K1, K2, K3, K4, uq, K5, K6, K7, K8, i3, K9, La, Lb int32
	var Lc, H, ur, us, Ld, Le, Lf, ut, uu, Lg, Lh, Li, uv, uw, Lj, Lk int32
	var Ll, ux, uy, Lm, Ln, Lo, uz, uA, Lp, Lq, Lr, uB, uC, Ls, Lt, Lu int32
	var uD, uE, Lv, Lw, Lx, uF, uG, Ly, Lz, LA, gW, eT, LB, LC, LD, LE int32
	var aN, LF, uH, uI, uJ, uK, uL, uM, uN, uO, LG, LH, LI, uP, uQ, aO int32
	var uR, uS, LJ, LK, LL, uT, uU, LM, LN, LO, gX, eU, LP, LQ, LR, LS int32
	var bt, LT, eV, uV, uW, LU, LV, LW, uX, uY, uZ, gY, LX, u0, LY, LZ int32
	var q, bu, u1, u2, u3, L0, L3, L5, L7, Ma, Mb, u4, Mc, Md, u5, u6 int32
	var u7, u8, u9, ay, va, vb, Me, Mf, Mg, vc, vd, Mh, Mi, Mj, ve, vf int32
	var Mk, Ml, Mm, gZ, eW, Mn, Mo, Mp, Mq, az, Mr, Ms, i4, vg, eX, Mt int32
	var Mu, Mv, vh, Mw, Mx, vi, vj, vk, vl, ac, vm, vn, vo, My, Mz, MA int32
	var vp, vq, MB, MC, MD, vr, vs, ME, MF, MG, g0, eY, MH, MI, MJ, MK int32
	var aP, ML, eZ, MM, MN, MO, vt, MP, MQ, vu, vv, vw, vx, vy, aA, vz int32
	var vA, MR, MS, MT, vB, vC, MU, MV, MW, vD, vE, MX, MY, MZ, g1, e0 int32
	var M0, M1, M2, M3, aB, M4, M5, i5, vF, e1, M6, M7, M8, vG, M9, Na int32
	var vH, vI, vJ, vK, S, vL, g2, vM, Nb, Nc, Nd, vN, vO, Ne, Nf, Ng int32
	var vP, vQ, Nh, Ni, Nj, g3, e2, Nk, Nl, Nm, Nn, aQ, No, e3, Np, Nq int32
	var Nr, vR, Ns, Nt, vS, vT, vU, vV, vW, Nu, Nv, Nw, ca, g4, Nx, vX int32
	var vY, Ny, Nz, NA, vZ, v0, v1, v2, v3, g5, NB, v4, NC, ND, y, v5 int32
	var bv, v6, v7, NE, NF, NG, g6, e4, NH, NI, NJ, NK, aR, NL, e5, NM int32
	var NN, NO, v8, NP, NQ, v9, wa, wb, wc, aS, wd, we, wf, NR, NS, NT int32
	var g7, e6, NU, NV, NW, NX, aT, NY, e7, NZ, N0, N1, wg, N2, N3, wh int32
	var wi, wj, wk, wl, bw, wm, wn, N4, N5, N6, g8, e8, N7, N8, N9, Oa int32
	var aU, Ob, e9, Oc, Od, Oe, wo, Of, Og, wp, wq, wr, ws, wt, Oh, Oi int32
	var Oj, cb, Ok, wu, wv, Ol, Om, On, ww, wx, wy, wz, aV, wA, wB, Oo int32
	var Op, Oq, wC, wD, Or, Os, Ot, g9, fa, Ou, Ov, Ow, Ox, bx, Oy, fb int32
	var wE, wF, Oz, OA, OB, wG, wH, aW, wI, wJ, OC, OD, OE, wK, wL, OF int32
	var OG, OH, ha, fc, OI, OJ, OK, OL, by, OM, fd, wM, wN, ON, OO, OP int32
	var wO, wP, OQ, OR, cc, wQ, bz, wR, wS, OS, OT, OU, hb, fe, OV, OW int32
	var OX, OY, cd, OZ, ff, wT, dB, wU, wV, wW, wX, wY, wZ, O0, O1, O2 int32
	var w0, w1, dC, w2, w3, O3, O4, O5, w4, w5, w6, i6, w7, i7, w8, w9 int32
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
	var yN, yO, yP, yQ, yR, yS, yT, yU, yV, O6, O7, O8, jM, jN, yW, yX int32
	var d, c, e, O9, yY, Pa, Pb, jO, yZ, hT, Pc, y0, y1, Pd, Pe, Pf int32
	var Pg, be, Ph, Pi, y2, jP, jQ int32
	var Pj, Pk, Pl int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = zc, E8, E9, Fh, Fz, Gh, Gi, GD, GW, Hk, Hl, HZ, Ii, Ix, IM, IN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = IV, Jm, JD, J0, Kh, Kv, KS, LF, LT, Mr, ML, M4, No, Nx, NL, NY
	_, _, _, _, _ = Ob, Ok, Oy, OM, OZ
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
	O9 = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[0])))
	if yY == 0 {
		goto dJ
	}
	Pa = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(Pa)+uint32(_consts[1])))
	if d^1|base.B2i32(Pb == 0) != 0 {
		hT = yY
		goto dK
	}
	jO = m.G1
	Fn5788(m, jO+47420, e, jO+2753)
	a = m.M
	yZ = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[0])))
	if yZ == 0 {
		be = c
		goto i
	}
	hT = yZ
dK:
	Pc = m.G1
	*(*int32)(unsafe.Add(a, uint32(Pc)+uint32(_consts[0]))) = 0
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
	Ph = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[0])))
	if Pi != 0 {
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
	m.Env.PyErr_SetString(m, y7, y5+119767)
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
	jW = m.Env.PyImport_AddModuleRef(m, jV+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[2]))) = jW
	if jW == 0 {
		d = hU
		c = b
		e = 1
		goto a
	}
	jX = m.G1
	jY = m.Env.PyImport_AddModuleRef(m, jX+62459)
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
	za = m.Env.PyObject_SetAttrString(m, y8, hV+93996, y9)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hX + 47425
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hX + 53884
	j1 = b + 48
	zc = m.Env.PyOS_snprintf(m, j1, int32(200), hX+71310, b+j0)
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
	j7 = m.Env.PyBytes_FromStringAndSize(m, j6+122704, j5)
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
	ka = m.Env.PyUnicode_FromStringAndSize(m, j9+122704, j8)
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
	zg = int32(*(*uint8)(unsafe.Add(a, uint32(zf+398800+h0))))
	cu = kc
	ge = zg | 65280
	bJ = h0 + 1
dQ:
	if ge&1 == 0 {
		goto dR
	}
	zh = m.G1
	zi = int32(*(*uint8)(unsafe.Add(a, uint32(zh+398800+bJ))))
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
	zn = int32(*(*uint16)(unsafe.Add(a, uint32(zm+396976+gi))))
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
	kf = zj + 398800 + bJ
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
	zl = int32(*(*uint8)(unsafe.Add(a, uint32(zk+398800+bJ+2))))
	h2 = bJ + 3
	gf = zl
	h3 = d9<<7&16256 + h1
	goto aG
dU:
	O6 = m.G1
	O7 = m.G6
	O8 = *(*int32)(unsafe.Add(a, uint32(O7)))
	m.Env.PyErr_SetString(m, O8, O6+70322)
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
	zq = int32(*(*uint16)(unsafe.Add(a, uint32(kn+398656+gl+136))))
	ko = zq & 2047
	kp = m.Env.PyBytes_FromStringAndSize(m, d8+h8, ko)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kn+951364+gl+2212))) = kp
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
	*(*int32)(unsafe.Add(a, uint32(zp+951364+gi+408))) = gk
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
	zs = *(*int32)(unsafe.Add(a, uint32(zr+951364+ib)))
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
	kC = Fn5766(m, 0, kB+815328, eb)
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
	kN = Fn5766(m, zI, ic+815416, 0)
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
	zR = m.Env.PyDict_GetItemString(m, ie, zQ+47425)
	a = m.M
	if zR != 0 {
		goto ea
	}
	kO = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[0])))
	zT = m.Env.PyDict_SetItemString(m, ie, kO+47425, zS)
	a = m.M
	if zT < 0 {
		goto e
	}
ea:
	zU = Fn5767(m)
	a = m.M
	if zU < 0 {
		goto e
	}
	zV = Fn5768(m)
	a = m.M
	if zV < 0 {
		goto e
	}
	zW = Fn5769(m)
	a = m.M
	if zW < 0 {
		goto e
	}
	zX = Fn5770(m)
	a = m.M
	if zX < 0 {
		goto e
	}
	zY = Fn5771(m)
	a = m.M
	if zY < 0 {
		goto e
	}
	zZ = Fn5772(m)
	a = m.M
	if zZ < 0 {
		goto e
	}
	z0 = Fn5773(m)
	a = m.M
	if z0 < 0 {
		goto e
	}
	z1 = Fn5774(m)
	a = m.M
	if z1 < 0 {
		goto e
	}
	z2 = Fn5775(m)
	a = m.M
	if z2 < 0 {
		goto e
	}
	T = 1
	z3 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[16])))
	gm = 0
	cw = Fn5776(m, z4, gm, gm, gm, gm)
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
	ec = m.Env.PyUnicode_FromStringAndSize(m, zE+102922, int32(9))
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
	cx = Fn5776(m, z9, ee, ee, ee, ee)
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
	cy = Fn5776(m, Ae, ef, ef, ef, ef)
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
	cz = Fn5776(m, Aj, eg, eg, eg, eg)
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
	cA = Fn5776(m, Ao, eh, eh, eh, eh)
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
	bK = Fn5776(m, At, b+48, 1, ig, ig)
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
	cB = Fn5777(m, bK, k7)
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
	ad = Fn5776(m, AA, b+48, 2, ii, ii)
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
	cC = Fn5777(m, ad, lf)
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
	cD = Fn5777(m, ad, le)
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
	N = Fn5776(m, AK, b+48, 3, ij, ij)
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
	cF = Fn5777(m, N, lq)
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
	cG = Fn5777(m, N, lp)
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
	cH = Fn5777(m, N, lo)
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
	bL = Fn5776(m, AV, b+48, 1, il, il)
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
	cI = Fn5777(m, bL, lE)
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
	cJ = Fn5776(m, A7, b+48, 7, lK, lK)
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
	cK = Fn5777(m, cJ, lL)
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
	ae = Fn5776(m, Bk, b+48, 2, io, io)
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
	bT = Fn5776(m, DX, b+48, 1, DY, 2)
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
	cL = Fn5777(m, ae, lT)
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
	cM = Fn5777(m, ae, lS)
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
	O = Fn5776(m, Bu, b+48, 3, ip, ip)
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
	cO = Fn5777(m, O, l5)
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
	cP = Fn5777(m, O, l4)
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
	cQ = Fn5777(m, O, l3)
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
	Pj = *(*int64)(unsafe.Add(a, uint32(ir)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Pj
	BE = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[51])))
	mh = 2
	BF = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[52])))
	af = Fn5776(m, BE, b+48, mh, BF, mh)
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
	cR = Fn5777(m, af, mk)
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
	cS = Fn5777(m, af, mj)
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
	bN = Fn5776(m, BN, b+48, 1, BO, 2)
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
	cT = Fn5777(m, bN, mu)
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
	ag = Fn5776(m, BV, b+48, mA, BW, mA)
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
	cU = Fn5777(m, ag, mD)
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
	cV = Fn5777(m, ag, mC)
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
	bO = Fn5776(m, B4, b+48, mM, B5, mM)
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
	cW = Fn5777(m, bO, mO)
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
	F = Fn5776(m, Ce, b+48, 4, Cf, 1)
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
	cY = Fn5777(m, F, mX)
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
	cZ = Fn5777(m, F, mW)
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
	c0 = Fn5777(m, F, mV)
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
	c1 = Fn5777(m, F, mU)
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
	Pk = *(*int64)(unsafe.Add(a, uint32(c2)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Pk
	Cu = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Cu
	Cv = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[73])))
	Cw = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[74])))
	A = Fn5776(m, Cv, b+48, 5, Cw, 1)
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
	c3 = Fn5777(m, A, ng)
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
	c4 = Fn5777(m, A, nf)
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
	c5 = Fn5777(m, A, ne)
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
	c6 = Fn5777(m, A, nd)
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
	c7 = Fn5777(m, A, nc)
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
	ai = Fn5776(m, CO, b+48, 2, CP, 1)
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
	c8 = Fn5777(m, ai, nA)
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
	c9 = Fn5777(m, ai, nz)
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
	aj = Fn5776(m, CY, b+48, 2, CZ, 1)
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
	da = Fn5777(m, aj, nL)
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
	db = Fn5777(m, aj, nK)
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
	Pl = *(*int64)(unsafe.Add(a, uint32(iu)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Pl
	C6 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[85])))
	C7 = *(*int32)(unsafe.Add(a, uint32(iu)+uint32(_consts[86])))
	ak = Fn5776(m, C6, b+48, 2, C7, 1)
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
	dc = Fn5777(m, ak, nW)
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
	dd = Fn5777(m, ak, nV)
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
	bP = Fn5776(m, Df, b+48, n5, Dg, n5)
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
	de = Fn5777(m, bP, n7)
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
	bQ = Fn5776(m, Dm, b+48, od, Dn, od)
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
	df = Fn5777(m, bQ, of)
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
	bR = Fn5776(m, Dt, b+48, ol, Du, ol)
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
	dg = Fn5777(m, bR, on)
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
	bS = Fn5776(m, DA, b+48, ot, DB, ot)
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
	dh = Fn5777(m, bS, ov)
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
	al = Fn5776(m, DI, b+48, 2, DJ, 1)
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
	di = Fn5777(m, al, oD)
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
	dj = Fn5777(m, al, oC)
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
	am = Fn5778(m, DR)
	a = m.M
	if am == 0 {
		d = 1
		c = b
		e = 44
		goto a
	}
	DS = m.G22
	if am == DS {
		goto bY
	}
	DT = m.G21
	if am == DT {
		goto bY
	}
	DU = m.G5
	if am != DU {
		goto em
	}
bY:
	DV = m.G22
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
	dq = Fn5779(m, EB, b+52, -2147483648, pw)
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
	dk = Fn5777(m, bT, D0)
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
	an = Fn5776(m, D6, b+48, oY, D7, oY)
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
	dl = Fn5777(m, an, o1)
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
	dm = Fn5777(m, an, o0)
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
	bU = Fn5776(m, Ef, b+48, 1, Eg, 2)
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
	dn = Fn5777(m, bU, Ei)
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
	bV = Fn5776(m, En, b+48, 1, Eo, 2)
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
	do = Fn5777(m, bV, pi)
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
	bW = Fn5776(m, Eu, b+48, po, Ev, po)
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
	dp = Fn5777(m, bW, pq)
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
	dr = Fn5779(m, EG, b+52, -2147483648, pA)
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
	EQ = m.G9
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
	G = Fn5780(m, B)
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
	P = Fn5781(m, G)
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
	I = Fn5782(m, P, G, pO, pO, ER, ES)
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
	EU = m.Env.PyDict_SetItemString(m, I, ET+95045, B)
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
	aq = Fn5783(m, ek+814880, iJ, E4, iJ, E5, E6, E7)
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
	Fb = m.G9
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
	bh = Fn5784(m, P, Fg, G, I)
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
	Fn5785(m, ao, bh)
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
	Fn = m.G21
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
	aF = Fn5783(m, em+814896, iK, Fv, iK, Fw, Fx, Fy)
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
	en = Fn5778(m, FE)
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
	ds = Fn5779(m, en, b+52, -2147483647, qx)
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
	dt = Fn5778(m, FL)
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
	h = Fn5780(m, C)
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
	g = Fn5781(m, h)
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
	f = Fn5782(m, g, h, qK, qK, FM, qI)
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
	FO = m.Env.PyDict_SetItemString(m, f, FN+95045, C)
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
	ar = Fn5783(m, eo+814912, 1, Gd, 0, Ge, Gf, Gg)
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
	Gm = Fn5786(m, f, Gl, ar)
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
	as = Fn5778(m, Go)
	a = m.M
	if as == gH {
		jn = q2
		jo = gH
		goto X
	}
	Gp = m.G22
	if as == Gp {
		goto cx
	}
	Gq = m.G21
	if as == Gq {
		goto cx
	}
	Gr = m.G5
	if as != Gr {
		goto eJ
	}
cx:
	Gs = m.G22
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
	aJ = Fn5783(m, eq+814928, gI, Gz, gI, GA, GB, GC)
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
	GF = m.G9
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
	bi = Fn5783(m, es+814944, 2, GS, 0, GT, GU, GV)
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
	bY = Fn5787(m, bi)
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
	GY = m.G9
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
	Ha = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[160])))
	Hb = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[161])))
	Hc = m.Env.PyDict_SetItem(m, aa, Ha, Hb)
	a = m.M
	if !(0 <= Hc) {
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
	Hd = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[123])))
	He = *(*int32)(unsafe.Add(a, uint32(rt)+uint32(_consts[161])))
	Hf = m.Env.PyDict_SetItem(m, aa, Hd, He)
	a = m.M
	if !(0 <= Hf) {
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
	Hg = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[162])))
	Hh = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[117])))
	Hi = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[1])))
	Hj = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[163])))
	at = Fn5783(m, eu+814960, ru, Hg, ru, Hh, Hi, Hj)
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
	Hk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	Hl = m.Env.PyList_Append(m, i, at)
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
	Hm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Hn = m.G9
	Ho = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[164])))
	if Hm != Hn {
		goto eS
	}
	Hp = m.Env.PyDict_SetItem(m, f, rv, at)
	a = m.M
	rw = Hp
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
	Hq = m.Env.PyObject_SetItem(m, f, rv, at)
	a = m.M
	rw = Hq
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
	Hr = m.G1
	rA = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[165])))
	Hs = m.G8
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+4))
	rB = *(*int32)(unsafe.Add(a, uint32(Ht)+72))
	if rB == 0 {
		goto eV
	}
	Hu = m.G8
	Hv = m.T0[rB].(func(*base.Module, int32, int32) int32)(m, Hu, rA)
	a = m.M
	bj = Hv
eW:
	rC = 305
	if bj == 0 {
		ci = rC
		goto n
	}
	Hy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Hz = m.G9
	HA = m.G1
	rD = *(*int32)(unsafe.Add(a, uint32(HA)+uint32(_consts[165])))
	if Hy != Hz {
		goto eX
	}
	HB = m.Env.PyDict_SetItem(m, f, rD, bj)
	a = m.M
	rE = HB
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
	Hw = m.G8
	Hx = m.Env.PyObject_GetAttr(m, Hw, rA)
	a = m.M
	bj = Hx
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
	HC = m.Env.PyObject_SetItem(m, f, rD, bj)
	a = m.M
	rE = HC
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
	HD = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(HD)+uint32(_consts[166])))
	HE = m.G8
	HF = *(*int32)(unsafe.Add(a, uint32(HE)+4))
	rJ = *(*int32)(unsafe.Add(a, uint32(HF)+72))
	if rJ == 0 {
		goto e0
	}
	HG = m.G8
	HH = m.T0[rJ].(func(*base.Module, int32, int32) int32)(m, HG, rI)
	a = m.M
	bk = HH
e1:
	rK = 306
	if bk == 0 {
		ci = rK
		goto n
	}
	HK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	HL = m.G9
	HM = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[166])))
	if HK != HL {
		goto e2
	}
	HN = m.Env.PyDict_SetItem(m, f, rL, bk)
	a = m.M
	rM = HN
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
	HI = m.G8
	HJ = m.Env.PyObject_GetAttr(m, HI, rI)
	a = m.M
	bk = HJ
	goto e1
e2:
	HO = m.Env.PyObject_SetItem(m, f, rL, bk)
	a = m.M
	rM = HO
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
	HP = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[135])))
	HQ = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[136])))
	HR = m.Env.PyDict_SetItem(m, aK, HP, HQ)
	a = m.M
	if HR < rQ {
		jl = rQ
		goto ac
	}
	rS = 0
	rT = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[123])))
	HT = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[167])))
	HU = m.Env.PyDict_SetItem(m, aK, HS, HT)
	a = m.M
	if HU < rS {
		jl = rS
		goto ac
	}
	iQ = 0
	ew = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[168])))
	HW = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[117])))
	HX = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[1])))
	HY = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[169])))
	bZ = Fn5783(m, ew+814976, 1, HV, iQ, HW, HX, HY)
	a = m.M
	if bZ == iQ {
		jl = iQ
		goto ac
	}
	HZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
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
	H0 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	b0 = Fn5779(m, H1, b+52, -2147483647, iR)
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
	H2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H3 = m.G9
	H4 = m.G1
	rW = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[171])))
	if H2 != H3 {
		goto e5
	}
	H5 = m.Env.PyDict_SetItem(m, f, rW, b0)
	a = m.M
	rX = H5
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
	H6 = m.Env.PyObject_SetItem(m, f, rW, b0)
	a = m.M
	rX = H6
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
	H7 = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[48])))
	du = Fn5778(m, H8)
	a = m.M
	if du == 0 {
		ci = iS
		goto n
	}
	iT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iT
	H9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H9
	r1 = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ia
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
	I2 = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[130])))
	dw = Fn5778(m, I3)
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
	Ib = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[123])))
	Ic = *(*int32)(unsafe.Add(a, uint32(r9)+uint32(_consts[174])))
	Id = m.Env.PyDict_SetItem(m, bl, Ib, Ic)
	a = m.M
	if Id < r8 {
		xO = r8
		goto cJ
	}
	gL = 0
	ey = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[175])))
	If = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[117])))
	Ig = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[1])))
	Ih = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[176])))
	b3 = Fn5783(m, ey+814992, gL, Ie, gL, If, Ig, Ih)
	a = m.M
	if b3 == gL {
		xO = gL
		goto cJ
	}
	Ii = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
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
	eA = Fn5779(m, b2, b+52, -2147483647, sa)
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
	Ij = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eA
	b4 = Fn5779(m, Ik, b+52, -2147483647, iW)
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
	Il = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Im = m.G9
	In = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[178])))
	if Il != Im {
		goto fe
	}
	Io = m.Env.PyDict_SetItem(m, f, si, b4)
	a = m.M
	sj = Io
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
	Ip = m.Env.PyObject_SetItem(m, f, si, b4)
	a = m.M
	sj = Ip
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
	Iq = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[123])))
	Ir = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[142])))
	Is = m.Env.PyDict_SetItem(m, aL, Iq, Ir)
	a = m.M
	if Is < sn {
		fm = eB
		fn = aL
		fo = sn
		goto w
	}
	gM = 0
	eC = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[179])))
	Iu = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[117])))
	Iv = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[1])))
	Iw = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[180])))
	b5 = Fn5783(m, eC+815008, gM, It, gM, Iu, Iv, Iw)
	a = m.M
	if b5 == gM {
		fm = eB
		fn = aL
		fo = gM
		goto w
	}
	Ix = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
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
	Iy = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b5
	b6 = Fn5779(m, Iz, b+52, -2147483647, iX)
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
	IA = *(*int32)(unsafe.Add(a, uint32(f)+4))
	IB = m.G9
	IC = m.G1
	ss = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[181])))
	if IA != IB {
		goto fh
	}
	ID = m.Env.PyDict_SetItem(m, f, ss, b6)
	a = m.M
	st = ID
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
	IE = m.Env.PyObject_SetItem(m, f, ss, b6)
	a = m.M
	st = IE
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
	IF = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[123])))
	IG = *(*int32)(unsafe.Add(a, uint32(sy)+uint32(_consts[182])))
	IH = m.Env.PyDict_SetItem(m, bm, IF, IG)
	a = m.M
	if IH < sx {
		xE = sx
		goto cM
	}
	gN = 0
	eE = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[183])))
	IJ = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[117])))
	IK = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[1])))
	IL = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[184])))
	au = Fn5783(m, eE+815024, gN, II, gN, IJ, IK, IL)
	a = m.M
	if au == gN {
		xE = gN
		goto cM
	}
	IM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	IN = m.Env.PyList_Append(m, i, au)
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
	IO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	IP = m.G9
	IQ = m.G1
	sz = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[185])))
	if IO != IP {
		goto fk
	}
	IR = m.Env.PyDict_SetItem(m, f, sz, au)
	a = m.M
	sA = IR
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
	IT = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[133])))
	J = Fn5784(m, g, IU, h, f)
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
	IS = m.Env.PyObject_SetItem(m, f, sz, au)
	a = m.M
	sA = IS
	goto fl
fm:
	IV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	b7 = 87
	IW = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[47])))
	av = Fn5778(m, IX)
	a = m.M
	if av == 0 {
		fm = b7
		fn = dv
		fo = J
		goto w
	}
	IY = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[106])))
	bn = Fn5778(m, IZ)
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
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[110])))
	b8 = Fn5778(m, I1)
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
	I4 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I4
	iZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iZ
	I5 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[186])))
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
	dy = Fn5779(m, eG, b+52, -2147483647, i0)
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
	Fn5785(m, i, J)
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
	I6 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[1])))
	I7 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[133])))
	I8 = m.Env.PyDict_SetItem(m, I6, I7, dy)
	a = m.M
	if !(s6 <= I8) {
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
	I9 = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[187])))
	Ja = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[111])))
	Jb = m.Env.PyDict_SetItem(m, R, I9, Ja)
	a = m.M
	if Jb < tj {
		V = gP
		W = R
		X = tj
		goto f
	}
	tl = 0
	tm = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[188])))
	Jd = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[34])))
	Je = m.Env.PyDict_SetItem(m, R, Jc, Jd)
	a = m.M
	if Je < tl {
		V = gP
		W = R
		X = tl
		goto f
	}
	tn = 0
	to = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[123])))
	Jg = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[124])))
	Jh = m.Env.PyDict_SetItem(m, R, Jf, Jg)
	a = m.M
	if Jh < tn {
		V = gP
		W = R
		X = tn
		goto f
	}
	gQ = 0
	eH = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[189])))
	Jj = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[117])))
	Jk = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[1])))
	Jl = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[190])))
	bo = Fn5783(m, eH+815040, gQ, Ji, gQ, Jj, Jk, Jl)
	a = m.M
	if bo == gQ {
		V = gP
		W = R
		X = gQ
		goto f
	}
	Jm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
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
	Jn = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[1])))
	Jo = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[189])))
	Jp = m.Env.PyDict_SetItem(m, Jn, Jo, bo)
	a = m.M
	if tp <= Jp {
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
	Jq = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[137])))
	Jr = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[138])))
	Js = m.Env.PyDict_SetItem(m, aw, Jq, Jr)
	a = m.M
	if Js < tt {
		hn = tt
		goto B
	}
	tv = 0
	tw = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[135])))
	Ju = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[136])))
	Jv = m.Env.PyDict_SetItem(m, aw, Jt, Ju)
	a = m.M
	if Jv < tv {
		hn = tv
		goto B
	}
	tx = 0
	ty = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[123])))
	Jx = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[191])))
	Jy = m.Env.PyDict_SetItem(m, aw, Jw, Jx)
	a = m.M
	if Jy < tx {
		hn = tx
		goto B
	}
	gR = 0
	eJ = m.G1
	Jz = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[192])))
	JA = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[117])))
	JB = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[1])))
	JC = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[193])))
	bp = Fn5783(m, eJ+815056, gR, Jz, gR, JA, JB, JC)
	a = m.M
	if bp == gR {
		hn = gR
		goto B
	}
	JD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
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
	JE = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[1])))
	JF = *(*int32)(unsafe.Add(a, uint32(tA)+uint32(_consts[192])))
	JG = m.Env.PyDict_SetItem(m, JE, JF, bp)
	a = m.M
	if tz <= JG {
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
	JH = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[137])))
	JI = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[138])))
	JJ = m.Env.PyDict_SetItem(m, D, JH, JI)
	a = m.M
	if JJ < tD {
		V = dz
		W = D
		X = tD
		goto f
	}
	tF = 0
	tG = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[194])))
	JL = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[136])))
	JM = m.Env.PyDict_SetItem(m, D, JK, JL)
	a = m.M
	if JM < tF {
		V = dz
		W = D
		X = tF
		goto f
	}
	tH = 0
	tI = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[195])))
	JO = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[196])))
	JP = m.Env.PyDict_SetItem(m, D, JN, JO)
	a = m.M
	if JP < tH {
		V = dz
		W = D
		X = tH
		goto f
	}
	tJ = 0
	tK = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[197])))
	JR = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[196])))
	JS = m.Env.PyDict_SetItem(m, D, JQ, JR)
	a = m.M
	if JS < tJ {
		V = dz
		W = D
		X = tJ
		goto f
	}
	tL = 0
	tM = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[123])))
	JU = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[69])))
	JV = m.Env.PyDict_SetItem(m, D, JT, JU)
	a = m.M
	if JV < tL {
		dE = dz
		dF = tL
		dG = D
		goto q
	}
	gS = 0
	eL = m.G1
	JW = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[198])))
	JX = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[117])))
	JY = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[1])))
	JZ = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[199])))
	bq = Fn5783(m, eL+815072, gS, JW, gS, JX, JY, JZ)
	a = m.M
	if bq == gS {
		hk = dz
		hl = D
		hm = gS
		goto C
	}
	J0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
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
	J1 = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[1])))
	J2 = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[198])))
	J3 = m.Env.PyDict_SetItem(m, J1, J2, bq)
	a = m.M
	if tN <= J3 {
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
	J4 = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[200])))
	J5 = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[201])))
	J6 = m.Env.PyDict_SetItem(m, ax, J4, J5)
	a = m.M
	if J6 < tR {
		hj = tR
		goto D
	}
	tT = 0
	tU = m.G1
	J7 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[135])))
	J8 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[136])))
	J9 = m.Env.PyDict_SetItem(m, ax, J7, J8)
	a = m.M
	if J9 < tT {
		hj = tT
		goto D
	}
	tV = 0
	tW = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[123])))
	Kb = *(*int32)(unsafe.Add(a, uint32(tW)+uint32(_consts[124])))
	Kc = m.Env.PyDict_SetItem(m, ax, Ka, Kb)
	a = m.M
	if Kc < tV {
		hj = tV
		goto D
	}
	gT = 0
	eN = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[202])))
	Ke = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[117])))
	Kf = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[1])))
	Kg = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[203])))
	br = Fn5783(m, eN+815088, gT, Kd, gT, Ke, Kf, Kg)
	a = m.M
	if br == gT {
		hj = gT
		goto D
	}
	Kh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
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
	Ki = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[1])))
	Kj = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[202])))
	Kk = m.Env.PyDict_SetItem(m, Ki, Kj, br)
	a = m.M
	if tX <= Kk {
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
	Kl = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[200])))
	Km = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[201])))
	Kn = m.Env.PyDict_SetItem(m, ab, Kl, Km)
	a = m.M
	if Kn < t1 {
		dE = i1
		dF = t1
		dG = ab
		goto q
	}
	t3 = 0
	t4 = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[123])))
	Kp = *(*int32)(unsafe.Add(a, uint32(t4)+uint32(_consts[34])))
	Kq = m.Env.PyDict_SetItem(m, ab, Ko, Kp)
	a = m.M
	if Kq < t3 {
		dE = i1
		dF = t3
		dG = ab
		goto q
	}
	gU = 0
	eP = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[204])))
	Ks = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[117])))
	Kt = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	Ku = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[205])))
	bs = Fn5783(m, eP+815104, gU, Kr, gU, Ks, Kt, Ku)
	a = m.M
	if bs == gU {
		hk = i1
		hl = ab
		hm = gU
		goto C
	}
	Kv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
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
	Kw = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[1])))
	Kx = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[204])))
	Ky = m.Env.PyDict_SetItem(m, Kw, Kx, bs)
	a = m.M
	if !(t5 <= Ky) {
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
	Kz = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[200])))
	KA = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[201])))
	KB = m.Env.PyDict_SetItem(m, U, Kz, KA)
	a = m.M
	if KB < t9 {
		dD = t9
		goto r
	}
	ub = 0
	uc = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[206])))
	KD = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[60])))
	KE = m.Env.PyDict_SetItem(m, U, KC, KD)
	a = m.M
	if KE < ub {
		dD = ub
		goto r
	}
	ud = 0
	ue = m.G1
	KF = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[207])))
	KG = *(*int32)(unsafe.Add(a, uint32(ue)+uint32(_consts[91])))
	KH = m.Env.PyDict_SetItem(m, U, KF, KG)
	a = m.M
	if KH < ud {
		dD = ud
		goto r
	}
	uf = 0
	ug = m.G1
	KI = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[208])))
	KJ = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[209])))
	KK = m.Env.PyDict_SetItem(m, U, KI, KJ)
	a = m.M
	if KK < uf {
		dD = uf
		goto r
	}
	uh = 0
	ui = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[123])))
	KM = *(*int32)(unsafe.Add(a, uint32(ui)+uint32(_consts[124])))
	KN = m.Env.PyDict_SetItem(m, U, KL, KM)
	a = m.M
	if KN < uh {
		dD = uh
		goto r
	}
	gV = 0
	eR = m.G1
	KO = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[210])))
	KP = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[117])))
	KQ = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[1])))
	KR = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[211])))
	aM = Fn5783(m, eR+815120, gV, KO, gV, KP, KQ, KR)
	a = m.M
	if aM == gV {
		dD = gV
		goto r
	}
	KS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	KT = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[212])))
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
	KU = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[1])))
	KV = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[210])))
	KW = m.Env.PyDict_SetItem(m, KU, KV, aM)
	a = m.M
	if uk <= KW {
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
	KX = m.G1
	KY = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[213])))
	KZ = m.G22
	K0 = m.Env.PyDict_SetItem(m, E, KY, KZ)
	a = m.M
	if K0 < uo {
		dE = dA
		dF = uo
		dG = E
		goto q
	}
	up = 0
	K1 = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[214])))
	K3 = m.G22
	K4 = m.Env.PyDict_SetItem(m, E, K2, K3)
	a = m.M
	if K4 < up {
		dE = dA
		dF = up
		dG = E
		goto q
	}
	uq = 0
	K5 = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[215])))
	K7 = m.G5
	K8 = m.Env.PyDict_SetItem(m, E, K6, K7)
	a = m.M
	if K8 < uq {
		dE = dA
		dF = uq
		dG = E
		goto q
	}
	i3 = 0
	K9 = m.G1
	La = *(*int32)(unsafe.Add(a, uint32(K9)+uint32(_consts[216])))
	Lb = m.G21
	Lc = m.Env.PyDict_SetItem(m, E, La, Lb)
	a = m.M
	if Lc < i3 {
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
	Ld = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[200])))
	Le = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[201])))
	Lf = m.Env.PyDict_SetItem(m, H, Ld, Le)
	a = m.M
	if Lf < ur {
		aX = ur
		goto h
	}
	ut = 0
	uu = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[206])))
	Lh = *(*int32)(unsafe.Add(a, uint32(uu)+uint32(_consts[60])))
	Li = m.Env.PyDict_SetItem(m, H, Lg, Lh)
	a = m.M
	if Li < ut {
		aX = ut
		goto h
	}
	uv = 0
	uw = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[207])))
	Lk = *(*int32)(unsafe.Add(a, uint32(uw)+uint32(_consts[91])))
	Ll = m.Env.PyDict_SetItem(m, H, Lj, Lk)
	a = m.M
	if Ll < uv {
		aX = uv
		goto h
	}
	ux = 0
	uy = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[213])))
	Ln = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[142])))
	Lo = m.Env.PyDict_SetItem(m, H, Lm, Ln)
	a = m.M
	if Lo < ux {
		aX = ux
		goto h
	}
	uz = 0
	uA = m.G1
	Lp = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[214])))
	Lq = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[142])))
	Lr = m.Env.PyDict_SetItem(m, H, Lp, Lq)
	a = m.M
	if Lr < uz {
		aX = uz
		goto h
	}
	uB = 0
	uC = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[215])))
	Lt = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[144])))
	Lu = m.Env.PyDict_SetItem(m, H, Ls, Lt)
	a = m.M
	if Lu < uB {
		aX = uB
		goto h
	}
	uD = 0
	uE = m.G1
	Lv = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[216])))
	Lw = *(*int32)(unsafe.Add(a, uint32(uE)+uint32(_consts[142])))
	Lx = m.Env.PyDict_SetItem(m, H, Lv, Lw)
	a = m.M
	if Lx < uD {
		aX = uD
		goto h
	}
	uF = 0
	uG = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[123])))
	Lz = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[142])))
	LA = m.Env.PyDict_SetItem(m, H, Ly, Lz)
	a = m.M
	if LA < uF {
		aX = uF
		goto h
	}
	gW = 0
	eT = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[217])))
	LC = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[117])))
	LD = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[1])))
	LE = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[218])))
	aN = Fn5783(m, eT+815136, gW, LB, gW, LC, LD, LE)
	a = m.M
	if aN == gW {
		aX = gW
		goto h
	}
	LF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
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
	LG = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[1])))
	LH = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[217])))
	LI = m.Env.PyDict_SetItem(m, LG, LH, aN)
	a = m.M
	if uN <= LI {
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
	LJ = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[200])))
	LK = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[201])))
	LL = m.Env.PyDict_SetItem(m, aO, LJ, LK)
	a = m.M
	if LL < uR {
		jc = uR
		goto ao
	}
	uT = 0
	uU = m.G1
	LM = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[123])))
	LN = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[124])))
	LO = m.Env.PyDict_SetItem(m, aO, LM, LN)
	a = m.M
	if LO < uT {
		jc = uT
		goto ao
	}
	gX = 0
	eU = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[219])))
	LQ = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[117])))
	LR = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[1])))
	LS = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[220])))
	bt = Fn5783(m, eU+815152, gX, LP, gX, LQ, LR, LS)
	a = m.M
	if bt == gX {
		jc = gX
		goto ao
	}
	LT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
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
	LU = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[1])))
	LV = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[219])))
	LW = m.Env.PyDict_SetItem(m, LU, LV, bt)
	a = m.M
	if uV <= LW {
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
	LX = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[4])))
	u0 = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[221])))
	LY = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[117])))
	LZ = *(*int32)(unsafe.Add(a, uint32(gY)+uint32(_consts[222])))
	q = Fn5782(m, uZ, LX, u0, u0, LY, LZ)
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
	L0 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[223])))
	L3 = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[120])))
	L5 = m.Env.PyDict_SetItem(m, bu, L0, L3)
	a = m.M
	if L5 < u2 {
		xk = u2
		goto di
	}
	L7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Ma = m.G9
	Mb = m.G1
	u4 = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[224])))
	if L7 != Ma {
		goto fF
	}
	Mc = m.Env.PyDict_SetItem(m, q, u4, bu)
	a = m.M
	u5 = Mc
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
	Md = m.Env.PyObject_SetItem(m, q, u4, bu)
	a = m.M
	u5 = Md
	goto fG
fH:
	va = 0
	vb = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[225])))
	Mf = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[120])))
	Mg = m.Env.PyDict_SetItem(m, ay, Me, Mf)
	a = m.M
	if Mg < va {
		hh = va
		goto E
	}
	vc = 0
	vd = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[226])))
	Mi = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[227])))
	Mj = m.Env.PyDict_SetItem(m, ay, Mh, Mi)
	a = m.M
	if Mj < vc {
		hh = vc
		goto E
	}
	ve = 0
	vf = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[123])))
	Ml = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[124])))
	Mm = m.Env.PyDict_SetItem(m, ay, Mk, Ml)
	a = m.M
	if Mm < ve {
		hh = ve
		goto E
	}
	gZ = 0
	eW = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[228])))
	Mo = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[117])))
	Mp = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[1])))
	Mq = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[229])))
	az = Fn5783(m, eW+815168, gZ, Mn, gZ, Mo, Mp, Mq)
	a = m.M
	if az == gZ {
		hh = gZ
		goto E
	}
	Mr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	Ms = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[212])))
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
	Mt = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Mu = m.G9
	Mv = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(Mv)+uint32(_consts[230])))
	if Mt != Mu {
		goto fJ
	}
	Mw = m.Env.PyDict_SetItem(m, q, vh, az)
	a = m.M
	vi = Mw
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
	Mx = m.Env.PyObject_SetItem(m, q, vh, az)
	a = m.M
	vi = Mx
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
	My = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[200])))
	Mz = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[201])))
	MA = m.Env.PyDict_SetItem(m, ac, My, Mz)
	a = m.M
	if MA < vm {
		i8 = vm
		goto ar
	}
	vp = 0
	vq = m.G1
	MB = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[231])))
	MC = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[120])))
	MD = m.Env.PyDict_SetItem(m, ac, MB, MC)
	a = m.M
	if MD < vp {
		i8 = vp
		goto ar
	}
	vr = 0
	vs = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[123])))
	MF = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[124])))
	MG = m.Env.PyDict_SetItem(m, ac, ME, MF)
	a = m.M
	if MG < vr {
		i8 = vr
		goto ar
	}
	g0 = 0
	eY = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[232])))
	MI = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[117])))
	MJ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[1])))
	MK = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[233])))
	aP = Fn5783(m, eY+815184, g0, MH, g0, MI, MJ, MK)
	a = m.M
	if aP == g0 {
		ce = vn
		cf = q
		cg = ac
		ch = g0
		goto o
	}
	ML = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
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
	MM = *(*int32)(unsafe.Add(a, uint32(q)+4))
	MN = m.G9
	MO = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(MO)+uint32(_consts[234])))
	if MM != MN {
		goto fM
	}
	MP = m.Env.PyDict_SetItem(m, q, vt, aP)
	a = m.M
	vu = MP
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
	MQ = m.Env.PyObject_SetItem(m, q, vt, aP)
	a = m.M
	vu = MQ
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
	MR = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[235])))
	MS = *(*int32)(unsafe.Add(a, uint32(vA)+uint32(_consts[236])))
	MT = m.Env.PyDict_SetItem(m, aA, MR, MS)
	a = m.M
	if MT < vz {
		hc = vz
		goto F
	}
	vB = 0
	vC = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[237])))
	MV = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[238])))
	MW = m.Env.PyDict_SetItem(m, aA, MU, MV)
	a = m.M
	if MW < vB {
		hc = vB
		goto F
	}
	vD = 0
	vE = m.G1
	MX = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[123])))
	MY = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[34])))
	MZ = m.Env.PyDict_SetItem(m, aA, MX, MY)
	a = m.M
	if MZ < vD {
		hc = vD
		goto F
	}
	g1 = 0
	e0 = m.G1
	M0 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[239])))
	M1 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[117])))
	M2 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[1])))
	M3 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[240])))
	aB = Fn5783(m, e0+815200, g1, M0, g1, M1, M2, M3)
	a = m.M
	if aB == g1 {
		hc = g1
		goto F
	}
	M4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	M5 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(M5)+uint32(_consts[212])))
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
	M6 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	M7 = m.G9
	M8 = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(M8)+uint32(_consts[241])))
	if M6 != M7 {
		goto fQ
	}
	M9 = m.Env.PyDict_SetItem(m, q, vG, aB)
	a = m.M
	vH = M9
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
	Na = m.Env.PyObject_SetItem(m, q, vG, aB)
	a = m.M
	vH = Na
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
	Nb = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[235])))
	Nc = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[34])))
	Nd = m.Env.PyDict_SetItem(m, S, Nb, Nc)
	a = m.M
	if Nd < vL {
		ce = g2
		cf = q
		cg = S
		ch = vL
		goto o
	}
	vN = 0
	vO = m.G1
	Ne = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[242])))
	Nf = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[34])))
	Ng = m.Env.PyDict_SetItem(m, S, Ne, Nf)
	a = m.M
	if Ng < vN {
		ce = g2
		cf = q
		cg = S
		ch = vN
		goto o
	}
	vP = 0
	vQ = m.G1
	Nh = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[123])))
	Ni = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[37])))
	Nj = m.Env.PyDict_SetItem(m, S, Nh, Ni)
	a = m.M
	if Nj < vP {
		ce = g2
		cf = q
		cg = S
		ch = vP
		goto o
	}
	g3 = 0
	e2 = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[243])))
	Nl = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[117])))
	Nm = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[1])))
	Nn = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[244])))
	aQ = Fn5783(m, e2+815216, g3, Nk, g3, Nl, Nm, Nn)
	a = m.M
	if aQ == g3 {
		ce = g2
		cf = q
		cg = S
		ch = g3
		goto o
	}
	No = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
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
	Np = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Nq = m.G9
	Nr = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(Nr)+uint32(_consts[245])))
	if Np != Nq {
		goto fT
	}
	Ns = m.Env.PyDict_SetItem(m, q, vR, aQ)
	a = m.M
	vS = Ns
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
	Nt = m.Env.PyObject_SetItem(m, q, vR, aQ)
	a = m.M
	vS = Nt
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
	Nu = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[4])))
	Nv = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[221])))
	Nw = m.G8
	ca = Fn5784(m, Nw, Nv, Nu, q)
	a = m.M
	if ca == 0 {
		g4 = 0
		xl = g4
		xm = g4
		xn = g4
		xo = g4
		goto fE
	}
	Nx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
	a = m.M
	vX = 0
	vY = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[1])))
	Nz = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[221])))
	NA = m.Env.PyDict_SetItem(m, Ny, Nz, ca)
	a = m.M
	if !(vX <= NA) {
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
	NB = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[4])))
	v4 = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[246])))
	NC = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[117])))
	ND = *(*int32)(unsafe.Add(a, uint32(g5)+uint32(_consts[247])))
	y = Fn5782(m, v3, NB, v4, v4, NC, ND)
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
	NE = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[235])))
	NF = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[34])))
	NG = m.Env.PyDict_SetItem(m, bv, NE, NF)
	a = m.M
	if NG < v6 {
		xa = v6
		goto dr
	}
	g6 = 0
	e4 = m.G1
	NH = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[248])))
	NI = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[117])))
	NJ = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[1])))
	NK = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[249])))
	aR = Fn5783(m, e4+815232, g6, NH, g6, NI, NJ, NK)
	a = m.M
	if aR == g6 {
		xa = g6
		goto dr
	}
	NL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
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
	NM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	NN = m.G9
	NO = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(NO)+uint32(_consts[230])))
	if NM != NN {
		goto fW
	}
	NP = m.Env.PyDict_SetItem(m, y, v8, aR)
	a = m.M
	v9 = NP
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
	NQ = m.Env.PyObject_SetItem(m, y, v8, aR)
	a = m.M
	v9 = NQ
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
	NR = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[123])))
	NS = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[34])))
	NT = m.Env.PyDict_SetItem(m, aS, NR, NS)
	a = m.M
	if NT < wd {
		ce = we
		cf = y
		cg = aS
		ch = wd
		goto o
	}
	g7 = 0
	e6 = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[250])))
	NV = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[117])))
	NW = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[1])))
	NX = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[251])))
	aT = Fn5783(m, e6+815248, g7, NU, g7, NV, NW, NX)
	a = m.M
	if aT == g7 {
		ce = we
		cf = y
		cg = aS
		ch = g7
		goto o
	}
	NY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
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
	NZ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	N0 = m.G9
	N1 = m.G1
	wg = *(*int32)(unsafe.Add(a, uint32(N1)+uint32(_consts[252])))
	if NZ != N0 {
		goto fZ
	}
	N2 = m.Env.PyDict_SetItem(m, y, wg, aT)
	a = m.M
	wh = N2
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
	N3 = m.Env.PyObject_SetItem(m, y, wg, aT)
	a = m.M
	wh = N3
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
	N4 = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[123])))
	N5 = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[253])))
	N6 = m.Env.PyDict_SetItem(m, bw, N4, N5)
	a = m.M
	if N6 < wm {
		w8 = wm
		goto du
	}
	g8 = 0
	e8 = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[254])))
	N8 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[117])))
	N9 = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[1])))
	Oa = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[255])))
	aU = Fn5783(m, e8+815264, g8, N7, g8, N8, N9, Oa)
	a = m.M
	if aU == g8 {
		w8 = g8
		goto du
	}
	Ob = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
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
	Oc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Od = m.G9
	Oe = m.G1
	wo = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[256])))
	if Oc != Od {
		goto f2
	}
	Of = m.Env.PyDict_SetItem(m, y, wo, aU)
	a = m.M
	wp = Of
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
	Og = m.Env.PyObject_SetItem(m, y, wo, aU)
	a = m.M
	wp = Og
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
	Oh = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[4])))
	Oi = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[246])))
	Oj = m.G8
	cb = Fn5784(m, Oj, Oi, Oh, y)
	a = m.M
	if cb == 0 {
		fg = 745
		fh = y
		goto y
	}
	Ok = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	wu = 0
	wv = m.G1
	Ol = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[1])))
	Om = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[246])))
	On = m.Env.PyDict_SetItem(m, Ol, Om, cb)
	a = m.M
	if !(wu <= On) {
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
	Oo = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[257])))
	Op = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[258])))
	Oq = m.Env.PyDict_SetItem(m, aV, Oo, Op)
	a = m.M
	if Oq < wA {
		i7 = wA
		goto ay
	}
	wC = 0
	wD = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[123])))
	Os = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[259])))
	Ot = m.Env.PyDict_SetItem(m, aV, Or, Os)
	a = m.M
	if Ot < wC {
		i7 = wC
		goto ay
	}
	g9 = 0
	fa = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[260])))
	Ov = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[117])))
	Ow = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[1])))
	Ox = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[261])))
	bx = Fn5783(m, fa+815280, g9, Ou, g9, Ov, Ow, Ox)
	a = m.M
	if bx == g9 {
		i7 = g9
		goto ay
	}
	Oy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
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
	Oz = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[1])))
	OA = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[260])))
	OB = m.Env.PyDict_SetItem(m, Oz, OA, bx)
	a = m.M
	if wE <= OB {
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
	OC = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[257])))
	OD = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[259])))
	OE = m.Env.PyDict_SetItem(m, aW, OC, OD)
	a = m.M
	if OE < wI {
		i6 = wI
		goto aA
	}
	wK = 0
	wL = m.G1
	OF = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[123])))
	OG = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[259])))
	OH = m.Env.PyDict_SetItem(m, aW, OF, OG)
	a = m.M
	if OH < wK {
		i6 = wK
		goto aA
	}
	ha = 0
	fc = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[262])))
	OJ = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[117])))
	OK = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[1])))
	OL = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[263])))
	by = Fn5783(m, fc+815296, ha, OI, ha, OJ, OK, OL)
	a = m.M
	if by == ha {
		i6 = ha
		goto aA
	}
	OM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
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
	ON = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[1])))
	OO = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[262])))
	OP = m.Env.PyDict_SetItem(m, ON, OO, by)
	a = m.M
	if wM <= OP {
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
	OQ = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(OQ)+uint32(_consts[27])))
	cc = Fn5778(m, OR)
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
	OS = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[123])))
	OT = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[136])))
	OU = m.Env.PyDict_SetItem(m, bz, OS, OT)
	a = m.M
	if OU < wR {
		w6 = wR
		goto dB
	}
	hb = 0
	fe = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[264])))
	OW = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[117])))
	OX = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[1])))
	OY = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[265])))
	cd = Fn5783(m, fe+815312, hb, OV, hb, OW, OX, OY)
	a = m.M
	if cd == hb {
		w6 = hb
		goto dB
	}
	OZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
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
	dB = Fn5779(m, cc, b+52, -2147483647, wT)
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
	O0 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[1])))
	O1 = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[264])))
	O2 = m.Env.PyDict_SetItem(m, O0, O1, dB)
	a = m.M
	if wY <= O2 {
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
	O3 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[1])))
	O4 = *(*int32)(unsafe.Add(a, uint32(w3)+uint32(_consts[266])))
	O5 = m.Env.PyDict_SetItem(m, O3, O4, dC)
	a = m.M
	if !(w2 <= O5) {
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
	Pd = m.Env.PyErr_Occurred(m)
	a = m.M
	if Pd != 0 {
		be = c
		goto i
	}
	Pe = m.G1
	Pf = m.G3
	Pg = *(*int32)(unsafe.Add(a, uint32(Pf)))
	m.Env.PyErr_SetString(m, Pg, Pe+47420)
	a = m.M
	be = c
	goto i
dL:
	y2 = 0
	goto dM
}
func Fn5898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var eh, Df, b, m5, ei, m6, Dg, m7, m8, bY, Dh, Di, m9, na, nb, nc int32
	var nd, ne, l, Dj, Dk, Dl, Dm, nf, ng, nh, ni, Dn, Do, cI, s, nj int32
	var nk, ej, ek, el, gx, nl, Dp, Dq, nm, nn, gy, no, Dr, gz, gA, np int32
	var Ds, nq, gB, nr, ns, cJ, Dt, Du, Dv, Dw, gC, nt, nu, nv, Dx, Dy int32
	var Dz, em, nw, gD, nx, gE, ny, cK, nz, nA, aa, nB, nC, DA, DB, en int32
	var bZ, nD, DC, nE, DD, nF, DE, DF, gF, nG, nH, nI, nJ, f, g, gG int32
	var e, nK, DG, gH, DH, cL, nL, nM, DI, DJ, DK, nN, gI, nO, DL, gJ int32
	var nP, gK, gL, b0, DM, aL, nQ, DN, nR, nS, DO, DP, nT, DQ, DR, DS int32
	var DT, nU, nV, nW, nX, DU, DV, DW, nY, eo, ep, nZ, n0, n1, n2, n3 int32
	var n4, gM, n5, n6, n7, n8, gN, cM, DX, n9, DY, DZ, oa, D0, eq, ob int32
	var oc, od, oe, bl, of, og, D1, D2, D3, oh, oi, gO, oj, ok, gP, er int32
	var ol, om, gQ, cN, D4, D5, D6, on, D7, oo, op, oq, es, gR, D8, D9 int32
	var Ea, or, os, Eb, Ec, aY, gS, ot, ou, cO, et, Ed, ov, Ee, ow, Ef int32
	var Eg, gT, ox, oy, cP, gU, Eh, Ei, gV, gW, oz, oA, gX, gY, gZ, oB int32
	var oC, eu, ev, Ej, Ek, El, ew, oD, oE, oF, oG, g0, oH, oI, g1, oJ int32
	var aZ, cQ, cR, oK, oL, oM, oN, oO, oP, g2, g3, oQ, g4, g5, g6, g7 int32
	var g8, g9, oR, oS, oT, oU, oV, oW, oX, oY, oZ, T, ex, Em, o0, En int32
	var o1, Eo, Ep, a0, o2, ha, o3, o4, Eq, Er, hb, hc, o5, o6, o7, o8 int32
	var o9, cS, pa, Es, pb, d, ey, pc, pd, hd, pe, pf, pg, Et, he, Eu int32
	var ez, ph, pi, Ev, Ew, Ex, hf, pj, Ey, pk, Ez, pl, EA, EB, hg, hh int32
	var EC, ED, hi, cT, pm, pn, hj, hk, hl, po, pp, a1, eA, eB, EE, EF int32
	var bm, pq, EG, h, pr, ps, hm, pt, pu, pv, pw, hn, px, py, pz, pA int32
	var EH, pB, EI, pC, EJ, EK, i, pD, U, EL, pE, EM, pF, EN, EO, bn int32
	var pG, EP, EQ, ER, pH, pI, eC, ES, ET, EU, EV, EW, EX, EY, EZ, E0 int32
	var E1, pJ, eD, E2, pK, aM, E3, E4, E5, E6, E7, E8, pL, ho, E9, Fa int32
	var Fb, Fc, Fd, Fe, Ff, Fg, Fh, pM, Fi, Fj, Fk, pN, pO, pP, pQ, Fl int32
	var hp, Fm, cU, pR, pS, Fn, Fo, Fp, pT, pU, ax, bo, Fq, Fr, Fs, pV int32
	var pW, pX, pY, eE, hq, Ft, Fu, Fv, pZ, p0, Fw, Fx, hr, p1, p2, Fy int32
	var cV, hs, ht, Fz, p3, FA, p4, FB, FC, aN, hu, p5, p6, p7, p8, FD int32
	var FE, hv, hw, p9, qa, qb, qc, cW, hx, qd, qe, FF, FG, hy, qf, qg int32
	var qh, qi, qj, FH, FI, FJ, hz, hA, qk, ql, qm, qn, qo, qp, cX, FK int32
	var FL, FM, FN, qq, c, FO, hB, qr, qs, qt, qu, qv, hC, FP, FQ, cY int32
	var hD, FR, FS, hE, cZ, qw, qx, hF, hG, hH, qy, qz, c0, eF, eG, qA int32
	var FT, k, hI, qB, qC, eH, hJ, FU, qD, FV, qE, FW, FX, j, Y, FY int32
	var FZ, b1, qF, qG, qH, qI, qJ, qK, F0, F1, c1, F2, F3, F4, hK, bp int32
	var F5, qL, qM, qN, F6, qO, eI, F7, F8, b2, F9, qP, qQ, qR, qS, qT int32
	var qU, Ga, Gb, c2, hL, hM, Gc, qV, Gd, qW, Ge, Gf, hN, hO, qX, qY int32
	var qZ, Gg, Gh, c3, Gi, Gj, hP, c4, q0, q1, hQ, hR, hS, q2, q3, c5 int32
	var eJ, eK, Gk, Gl, Gm, Gn, hT, q4, q5, q6, Go, hU, Gp, Gq, hV, c6 int32
	var q7, q8, hW, hX, hY, q9, ra, bq, eL, eM, Gr, rb, Gs, c7, rc, Gt int32
	var rd, Gu, eN, hZ, re, rf, h0, rg, rh, h1, ri, rj, h2, rk, rl, Gv int32
	var rm, Gw, rn, Gx, Gy, br, h3, eO, Gz, GA, GB, ro, rp, rq, rr, GC int32
	var b3, GD, GE, GF, rs, rt, GG, eP, ru, rv, rw, GH, GI, b4, rx, GJ int32
	var ry, GK, rz, GL, GM, rA, rB, h4, rC, rD, h5, eQ, rE, GN, rF, GO int32
	var rG, GP, GQ, rH, rI, h6, rJ, rK, eR, GR, GS, c8, c9, GT, rL, GU int32
	var rM, GV, GW, h7, h8, rN, rO, rP, h9, GX, GY, ia, da, rQ, rR, ib int32
	var ic, id, rS, rT, b5, eS, eT, GZ, G2, db, rU, G3, rV, G7, G8, ie int32
	var rW, rX, rY, ig, rZ, r0, r1, ih, Ha, r2, Hb, r3, Hc, Hd, r4, r5 int32
	var ii, r6, r7, r8, He, r9, Hf, sa, Hg, Hh, bs, sb, sc, Hi, sd, ij int32
	var Hj, Hk, Hl, Hm, ik, se, sf, sg, eU, sh, si, Hn, Ho, Hp, Hq, sj int32
	var sk, sl, sm, sn, Hr, so, Hs, sp, Ht, Hu, sq, sr, il, im, eV, Hv int32
	var Hw, ss, in, st, su, sv, Hx, sw, io, Hy, sx, Hz, HA, ip, iq, sy int32
	var sz, eW, HB, HC, HD, sA, ir, sB, sC, HE, eX, HF, HG, HH, bt, sD int32
	var HI, HJ, HK, HL, sE, sF, sG, dc, eY, sH, is, sI, HM, HN, dd, sJ int32
	var sK, HO, bb, HP, HQ, HR, HS, sL, sM, sN, de, HT, HU, HV, HW, sO int32
	var sP, sQ, HX, it, iu, iv, sR, iw, sS, sT, HY, b6, HZ, H0, H1, sU int32
	var sV, H2, eZ, sW, sX, sY, ix, iy, H3, sZ, H4, H5, iz, iA, H6, H7 int32
	var b7, H8, s0, s1, e0, e1, s2, s3, ab, iB, iC, s4, s5, H9, bu, s6 int32
	var ay, Ia, Ib, s7, s8, az, iD, aA, s9, Ic, Id, Ie, If, ta, tb, Ig int32
	var Ih, Ii, tc, Ij, Ik, Il, Im, e2, In, td, Io, te, Ip, Iq, tf, tg int32
	var th, ti, Ir, tj, Is, tk, It, Iu, Iv, Iw, tl, tm, e3, Ix, Iy, tn int32
	var to, a2, tp, df, b8, Iz, n, o, aO, IA, IB, iE, tq, b9, tr, IC int32
	var ts, iF, ID, IE, IF, IG, e4, e5, tt, tu, tv, tw, IH, II, IJ, IK int32
	var tx, ty, tz, iG, IL, IM, tA, e6, IN, IO, bc, IP, IQ, dg, dh, tB int32
	var tC, iH, iI, tD, tE, bv, e7, di, e8, tF, IR, tG, tH, IS, iJ, IT int32
	var IU, iK, iL, tI, tJ, iM, iN, iO, tK, tL, e9, fa, IV, IW, IX, tM int32
	var bw, IY, iP, tN, tO, iQ, tP, tQ, tR, IZ, tS, I0, tT, I1, I2, tU int32
	var tV, tW, tX, I3, I4, I5, a3, I6, I7, tY, I8, I9, dj, tZ, dk, Ja int32
	var Jb, iR, iS, t0, t1, iT, iU, iV, t2, t3, fb, fc, Jc, iW, Jd, fd int32
	var Je, iX, t4, t5, ca, t6, t7, p, dl, Jf, Jg, dm, iY, Jh, Ji, iZ int32
	var i0, t8, t9, i1, i2, i3, ua, ub, fe, ff, Jj, Jk, dn, uc, Jl, ud int32
	var Jm, V, Jn, i4, ue, uf, i5, ug, uh, ui, fg, fh, fi, uj, uk, ul int32
	var um, i6, un, Jo, Jp, do, Jq, Jr, i7, i8, uo, up, i9, ja, jb, uq int32
	var ur, fj, fk, Js, Jt, dp, us, Ju, ut, Jv, fl, Jw, jc, uu, uv, jd int32
	var uw, ux, je, uy, uz, Jx, uA, Jy, uB, Jz, JA, aD, uC, fm, JB, JC int32
	var JD, JE, uD, uE, uF, uG, uH, jf, JF, JG, dq, uI, JH, JI, jg, jh int32
	var uJ, uK, ji, jj, jk, uL, uM, fn, fo, JJ, fp, JK, jl, JL, jm, uN int32
	var uO, uP, JM, fq, dr, JN, JO, bd, JP, JQ, jn, ds, uQ, uR, jo, jp int32
	var uS, uT, bx, fr, fs, JR, JS, ft, JT, JU, uU, uV, JV, aP, uW, uX int32
	var JW, JX, JY, uY, uZ, JZ, J0, J1, u0, u1, J2, J3, J4, jq, dt, J5 int32
	var J6, J7, J8, jr, du, js, J9, Ka, jt, ju, u2, u3, jv, jw, jx, u4 int32
	var u5, fu, fv, Kb, Kc, Kd, u6, dv, Ke, jy, u7, u8, jz, u9, va, jA int32
	var Kf, vb, Kg, vc, Kh, Ki, vd, ve, vf, vg, Kj, Kk, by, Kl, vh, Km int32
	var vi, Kn, Ko, vj, vk, jB, vl, vm, Z, Kp, vn, Kq, vo, Kr, Ks, jC int32
	var jD, vp, Kt, vq, Ku, vr, Kv, Kw, fw, fx, vs, vt, jE, vu, vv, vw int32
	var vx, vy, Kx, jF, vz, Ky, Kz, a4, KA, vA, KB, vB, KC, KD, vC, vD int32
	var vE, vF, a5, vG, KE, vH, KF, vI, KG, KH, cb, jG, cc, KI, vJ, KJ int32
	var vK, KK, KL, jH, jI, vL, vM, jJ, KM, vN, vO, KN, KO, KP, vP, KQ int32
	var KR, vQ, jK, vR, vS, fy, KS, vT, KT, vU, fz, fA, KU, KV, jL, jM int32
	var dw, KW, vV, KX, vW, KY, KZ, fB, K0, jN, vX, vY, K1, jO, vZ, v0 int32
	var v1, K2, v2, K3, v3, K4, K5, v4, v5, v6, v7, K6, v8, K7, v9, K8 int32
	var K9, aE, jP, wa, La, Lb, Lc, Ld, wb, wc, wd, we, wf, jQ, Le, Lf int32
	var dx, Lg, Lh, jR, jS, wg, wh, jT, jU, jV, wi, wj, fC, fD, Li, jW int32
	var Lj, fE, Lk, jX, wk, wl, wm, wn, wo, jY, Ll, Lm, dy, Ln, Lo, jZ int32
	var j0, wp, wq, j1, j2, j3, wr, ws, fF, fG, Lp, Lq, Lr, dz, wt, Ls int32
	var wu, Lt, fH, Lu, j4, wv, ww, j5, wx, wy, wz, wA, wB, wC, Lv, wD int32
	var Lw, wE, Lx, Ly, aF, j6, Lz, LA, LB, LC, wF, wG, wH, wI, wJ, wK int32
	var wL, LD, LE, wM, j7, LF, LG, dA, wN, LH, LI, j8, j9, wO, wP, ka int32
	var kb, kc, wQ, wR, fI, fJ, LJ, kd, LK, fK, LL, ke, wS, wT, wU, wV int32
	var wW, a6, LM, LN, be, LO, fL, LP, wX, LQ, wY, LR, LS, kf, wZ, w0 int32
	var w1, cd, LT, LU, LV, w2, w3, kg, w4, w5, w6, w7, kh, w8, w9, xa int32
	var xb, ce, xc, xd, xe, xf, xg, xh, xi, dB, dC, ki, kj, kk, a7, a8 int32
	var kl, fM, bz, bA, xj, xk, xl, km, kn, ko, kp, xm, kq, kr, fN, fO int32
	var xn, xo, xp, xq, xr, xs, xt, ks, xu, xv, dD, aG, xw, LW, xx, xy int32
	var LX, xz, dE, fP, xA, xB, LY, fQ, xC, LZ, xD, kt, xE, xF, aQ, xG int32
	var L0, xH, xI, Ma, xJ, Mb, xK, Mc, Md, fR, Me, Mf, xL, ku, Mg, xM int32
	var fS, xN, xO, xP, Mh, Mi, Mj, xQ, kv, xR, kw, xS, xT, kx, fT, Mk int32
	var xU, Ml, xV, Mm, Mn, aR, ky, kz, kA, Mo, xW, Mp, Mq, Mr, Ms, Mt int32
	var Mu, Mv, Mw, Mx, My, Mz, MA, dF, kB, xX, xY, MB, MC, MD, fU, xZ int32
	var ME, x0, MF, x1, MG, MH, aS, x2, kC, MI, x3, MJ, MK, ML, MM, MN int32
	var MO, MP, MQ, MR, MS, MT, MU, dG, dH, bf, kD, x4, x5, x6, kE, fV int32
	var fW, MV, MW, MX, MY, MZ, M0, M1, x7, x8, kF, kG, kH, kI, x9, ya int32
	var yb, yc, fX, kJ, yd, ye, kK, yf, yg, yh, yi, M2, kL, M3, t, cf int32
	var yj, yk, M4, M5, yl, ym, kM, fY, yn, M6, yo, aH, kN, fZ, M7, M8 int32
	var yp, f0, M9, kO, yq, kP, yr, kQ, ys, f1, Na, kR, yt, Nb, Nc, Nd int32
	var yu, yv, Ne, Nf, Ng, ac, kS, kT, yw, yx, Nh, Ni, Nj, aT, yy, yz int32
	var Nk, Nl, Nm, yA, yB, yC, yD, a9, yE, yF, X, yG, yH, Nn, No, Np int32
	var yI, yJ, yK, kU, yL, kV, Nq, Nr, kW, yM, yN, yO, dI, kX, yP, yQ int32
	var yR, dJ, yS, yT, Ns, Nt, yU, yV, kY, f2, yW, Nu, yX, aI, kZ, f3 int32
	var Nv, Nw, yY, f4, Nx, k0, yZ, k1, y0, k2, y1, f5, Ny, k3, y2, Nz int32
	var NA, NB, y3, y4, k4, k5, bB, y5, NC, ND, y6, k6, y7, y8, y9, za int32
	var zb, NE, NF, NG, aU, dK, k7, zc, zd, ze, NH, zf, NI, zg, NJ, NK int32
	var ad, f6, k8, k9, NL, zh, NM, NN, NO, NP, NQ, NR, NS, NT, NU, NV int32
	var NW, f7, zi, zj, NX, NY, NZ, aV, zk, la, lb, N0, N1, N2, N3, N4 int32
	var zl, zm, zn, zo, zp, zq, zr, zs, zt, lc, zu, zv, zw, zx, zy, N5 int32
	var zz, ld, zA, zB, le, zC, zD, cg, zE, N6, zF, N7, zG, N8, N9, f8 int32
	var Oa, Ob, dL, dM, zH, zI, zJ, zK, zL, zM, zN, zO, zP, zQ, zR, zS int32
	var zT, zU, zV, zW, zX, zY, zZ, lf, lg, lh, li, lj, lk, ll, lm, ba int32
	var Oc, Od, z0, ln, z1, Oe, Of, bg, bh, bi, bj, ch, Og, Oh, Oi, dN int32
	var Oj, f9, ci, z2, z3, ga, gb, gc, gd, ge, gf, gg, z4, z5, z6, z7 int32
	var z8, z9, Aa, lo, lp, lq, lr, ls, lt, lu, lv, Ab, Ac, Ad, Ae, Af int32
	var Ag, Ah, Ai, Aj, Ak, Al, lw, dO, dP, Am, An, Ao, Ap, bk, lx, ly int32
	var dQ, lz, lA, lB, lC, lD, lE, lF, dR, lG, lH, Aq, Ar, As, At, Au int32
	var lI, Av, Aw, Ax, Ay, Az, AA, AB, cj, AC, AD, lJ, lK, AE, aJ, aK int32
	var AF, AG, AH, AI, AJ, AK, aW, aX, bC, gh, gi, lL, AL, AM, bD, AN int32
	var ck, cl, AO, AP, AQ, AR, aB, lM, AS, AT, dS, dT, dU, AU, AV, AW int32
	var AX, AY, AZ, A0, A1, A2, gj, gk, gl, gm, gn, gp, ae, A3, A4, A5 int32
	var A6, W, A7, A8, A9, Ba, Bb, u, lN, lO, Bc, Bd, Ok, Ol, Om, On int32
	var Oo, lP, lQ, lR, lS, lT, lU, lV, Be, cm, Bf, Bg, gq, Bh, Bi, Bj int32
	var Bk, Bl, Bm, dV, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By int32
	var aC, lW, lX, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, lY, cx, cy int32
	var cz, bE, cA, cB, cC, cD, cE, cF, cG, cH, Bz, BA, lZ, l9, ma, mb int32
	var mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr int32
	var ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, mH int32
	var mI, mJ, mK, BB, BC, BD, BE, BF, BG, BH, BI, BJ, BK, BL, BM, BN int32
	var BO, BP, BQ, BR, BS, BT, BU, BV, BW, BX, BY, BZ, B0, B1, B2, B3 int32
	var B4, B5, B6, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, bX, mL, mM, mN, mO, mP, mQ, mR, mS int32
	var mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, gr, v, w, x int32
	var y, z, A, B, C, q, D, r, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, gs, B7, B8, gt, B9, Ca, Cb, Cc, gu, Cd int32
	var Ce, Cf, Cg, Ch, Ci, dW, dX, Cj, Ck, dY, dZ, Cl, Cm, Cn, d0, Co int32
	var d1, d2, Cp, Cq, Cr, Cs, d3, d4, d5, d6, d7, Ct, Cu, Cv, Cw, Cx int32
	var Cy, Cz, CA, CB, CC, CD, CE, CF, CG, CH, CI, CJ, CK, CL, CM, CN int32
	var CO, CP, CQ, d8, CR, d9, ea, gv, eb, ec, ed, ee, ef, eg, gw, CS int32
	var CT, CU, CV, CW, CX, CY, CZ, C0, C1, C2, C3, C4, C5, C6, C7, C8 int32
	var C9, Da, Db, Dc, Dd int32
	var De int64
	_, _, _, _, _, _, _ = Dh, Dw, Dz, DT, Fh, KP, Oo
	eh = 0
	Df = m.G0
	b = Df - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eh
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eh
	m5 = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[267])))
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[268])))
	if m6 < 1 {
		goto aZ
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(ei)+16))
	if Dg != 20 {
		goto aZ
	}
	m7 = m.G1
	m8 = m6 + -1
	*(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[268]))) = m8
	bY = *(*int32)(unsafe.Add(a, uint32(m7+951364+m8<<2)+2236))
	*(*int32)(unsafe.Add(a, uint32(bY)+16)) = 0
	De = 0
	*(*int64)(unsafe.Add(a, uint32(bY)+8)) = De
	*(*int64)(unsafe.Add(a, uint32(bY))) = De
	Dh = m.Env.PyObject_Init(m, bY, ei)
	a = m.M
	m.Env.PyObject_GC_Track(m, bY)
	a = m.M
	l = bY
dX:
	Dj = m.G22
	if l3 == Dj {
		goto a0
	}
	Dk = m.G21
	if l3 == Dk {
		goto a0
	}
	Dl = m.G5
	if l3 != Dl {
		goto dY
	}
a0:
	Dm = m.G22
	nh = base.B2i32(l3 == Dm)
dZ:
	if nh == 0 {
		goto d0
	}
	ni = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ni {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ni + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l3
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l1
	cI = 0
	s = m.Env.PyObject_VectorcallMethod(m, Do, b+112, int32(-2147483646), cI)
	a = m.M
	nj = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < nj {
		goto a1
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = nk
	if nk != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a1:
	if s != 0 {
		goto d2
	}
	ej = l
	ek = cI
	el = 117
E:
	gx = 0
	g4 = gx
	g5 = ej
	g6 = ek
	g7 = el
	g8 = gx
	g9 = gx
a2:
	oR = 0
	oS = oR
	oT = g4
	oU = g5
	oV = g6
	oW = g7
	oX = g8
	oY = g9
	oZ = oR
d3:
	T = 0
	v = oS
	w = T
	x = T
	y = T
	z = T
	A = T
	B = oT
	C = oU
	q = oV
	D = oW
	r = oX
	E = oY
	F = T
	G = T
	H = T
	I = T
	J = oZ
	K = T
	L = T
	N = T
	O = T
	P = T
	Q = T
	R = T
	S = T
a:
	gs = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if gs == 0 {
		goto F
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < B7 {
		goto F
	}
	B8 = B7 + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = B8
	if B8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
F:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if gt == 0 {
		goto G
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < B9 {
		goto G
	}
	Ca = B9 + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = Ca
	if Ca != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
G:
	if r == 0 {
		goto H
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Cb {
		goto H
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Cc
	if Cc != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	gu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if gu == 0 {
		goto I
	}
	Cd = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < Cd {
		goto I
	}
	Ce = Cd + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = Ce
	if Ce != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
I:
	if q == 0 {
		goto J
	}
	Cf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Cf {
		goto J
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Cg
	if Cg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	Ch = m.G1
	Fn5788(m, Ch+85411, D, Ch+2753)
	a = m.M
	Ci = v
	dW = w
	dX = x
	Cj = 0
	Ck = y
	dY = z
	dZ = A
	Cl = B
	Cm = C
	Cn = E
	d0 = F
	Co = G
	d1 = H
	d2 = I
	Cp = J
	Cq = K
	Cr = L
	Cs = N
	d3 = O
	d4 = P
	d5 = Q
	d6 = R
	d7 = S
d4:
	if d0 == 0 {
		goto K
	}
	Ct = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < Ct {
		goto K
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = Cu
	if Cu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
K:
	if d2 == 0 {
		goto L
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < Cv {
		goto L
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = Cw
	if Cw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
L:
	if d1 == 0 {
		goto M
	}
	Cx = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < Cx {
		goto M
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = Cy
	if Cy != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
M:
	if dY == 0 {
		goto N
	}
	Cz = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < Cz {
		goto N
	}
	CA = Cz + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = CA
	if CA != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
N:
	if d7 == 0 {
		goto O
	}
	CB = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < CB {
		goto O
	}
	CC = CB + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = CC
	if CC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
O:
	if d6 == 0 {
		goto P
	}
	CD = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < CD {
		goto P
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = CE
	if CE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
P:
	if d5 == 0 {
		goto Q
	}
	CF = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < CF {
		goto Q
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = CG
	if CG != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
Q:
	if dX == 0 {
		goto R
	}
	CH = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < CH {
		goto R
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = CI
	if CI != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
R:
	if dW == 0 {
		goto S
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < CJ {
		goto S
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = CK
	if CK != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
S:
	if d4 == 0 {
		goto T
	}
	CL = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < CL {
		goto T
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = CM
	if CM != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
T:
	if d3 == 0 {
		goto U
	}
	CN = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < CN {
		goto U
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = CO
	if CO != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
U:
	if dZ == 0 {
		goto V
	}
	CP = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < CP {
		goto V
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = CQ
	if CQ != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
V:
	d8 = Ci
	CR = Cj
	d9 = Ck
	ea = Cl
	gv = Cm
	eb = Cn
	ec = Co
	ed = Cp
	ee = Cq
	ef = Cr
	eg = Cs
d5:
	gw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if gw == 0 {
		goto W
	}
	CS = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < CS {
		goto W
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = CT
	if CT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
W:
	if eg == 0 {
		goto X
	}
	CU = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < CU {
		goto X
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = CV
	if CV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
X:
	if ef == 0 {
		goto Y
	}
	CW = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < CW {
		goto Y
	}
	CX = CW + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = CX
	if CX != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
Y:
	if d9 == 0 {
		goto Z
	}
	CY = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < CY {
		goto Z
	}
	CZ = CY + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = CZ
	if CZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
Z:
	if ee == 0 {
		goto aa
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < C0 {
		goto aa
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = C1
	if C1 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
aa:
	if ec == 0 {
		goto ab
	}
	C2 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < C2 {
		goto ab
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = C3
	if C3 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
ab:
	if ed == 0 {
		goto ac
	}
	C4 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < C4 {
		goto ac
	}
	C5 = C4 + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = C5
	if C5 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
ac:
	if d8 == 0 {
		goto ad
	}
	C6 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < C6 {
		goto ad
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = C7
	if C7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
ad:
	if eb == 0 {
		goto ae
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < C8 {
		goto ae
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = C9
	if C9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
ae:
	if ea == 0 {
		goto af
	}
	Da = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < Da {
		goto af
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = Db
	if Db != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
af:
	Dc = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < Dc {
		goto a3
	}
	Dd = Dc + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = Dd
	if Dd != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
a3:
	m.G0 = b + 176
	return CR
ag:
	gr = 0
	v = mL
	w = mM
	x = mN
	y = mO
	z = mP
	A = gr
	B = mQ
	C = l
	q = mR
	D = mS
	r = mT
	E = mU
	F = mV
	G = mW
	H = mX
	I = mY
	J = mZ
	K = m0
	L = m1
	N = gr
	O = gr
	P = gr
	Q = m2
	R = m3
	S = m4
	goto a
f:
	mL = bF
	mM = bG
	mN = bH
	mO = bI
	mP = bJ
	mQ = bK
	mR = bL
	mS = bM
	mT = bN
	mU = bO
	mV = bP
	mW = bQ
	mX = bR
	mY = bS
	mZ = bT
	m0 = bU
	m1 = 0
	m2 = bV
	m3 = bW
	m4 = bX
	goto ag
b:
	bF = af
	bG = ag
	bH = ah
	bI = 0
	bJ = ai
	bK = aj
	bL = ak
	bM = al
	bN = am
	bO = an
	bP = ao
	bQ = ap
	bR = aq
	bS = ar
	bT = as
	bU = at
	bV = au
	bW = av
	bX = aw
	goto f
a4:
	B6 = 0
	af = BQ
	ag = BR
	ah = BS
	ai = BT
	aj = BU
	ak = BV
	al = BW
	am = BX
	an = BY
	ao = BZ
	ap = B6
	aq = B0
	ar = B1
	as = B2
	at = B6
	au = B3
	av = B4
	aw = B5
	goto b
a5:
	BQ = BB
	BR = BC
	BS = BD
	BT = BE
	BU = BF
	BV = BG
	BW = BH
	BX = BI
	BY = BJ
	BZ = BK
	B0 = BL
	B1 = BM
	B2 = 0
	B3 = BN
	B4 = BO
	B5 = BP
	goto a4
ah:
	BB = 0
	BC = mx
	BD = my
	BE = mz
	BF = mA
	BG = mB
	BH = mC
	BI = mD
	BJ = mE
	BK = mF
	BL = mG
	BM = mH
	BN = mI
	BO = mJ
	BP = mK
	goto a5
ai:
	mx = mk
	my = ml
	mz = mm
	mA = mn
	mB = mo
	mC = mp
	mD = mq
	mE = 0
	mF = mr
	mG = ms
	mH = mt
	mI = mu
	mJ = mv
	mK = mw
	goto ah
aj:
	mk = lZ
	ml = l9
	mm = ma
	mn = 0
	mo = mb
	mp = mc
	mq = md
	mr = me
	ms = mf
	mt = mg
	mu = mh
	mv = mi
	mw = mj
	goto ai
i:
	Bz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Bz {
		goto a6
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = BA
	if BA != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	lZ = cx
	l9 = cy
	ma = cz
	mb = cI
	mc = cA
	md = cC
	me = cB
	mf = cD
	mg = cE
	mh = cF
	mi = cG
	mj = cH
	goto aj
h:
	lY = 0
	cx = lY
	cy = lY
	cz = co
	bE = cp
	cA = cq
	cB = cr
	cC = lY
	cD = cs
	cE = ct
	cF = cu
	cG = cv
	cH = cw
	goto i
ak:
	cn = 0
	co = cn
	cp = s
	cq = lW
	cr = lX
	cs = cn
	ct = cn
	cu = cn
	cv = cn
	cw = cn
	goto h
a7:
	aC = 0
	v = Bn
	w = aC
	x = aC
	y = aC
	z = Bp
	A = aC
	B = Bq
	C = l
	q = Br
	D = Bs
	r = Bt
	E = Bu
	F = Bo
	G = Bv
	H = Bw
	I = Bx
	J = By
	K = aC
	L = aC
	N = aC
	O = aC
	P = aC
	Q = aC
	R = aC
	S = aC
	goto a
a8:
	Bl = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < Bl {
		goto a9
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = Bm
	if Bm != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
a9:
	dV = 0
	Bn = dV
	Bo = Bf
	Bp = Bg
	Bq = dV
	Br = cI
	Bs = Bh
	Bt = Bi
	Bu = dV
	Bv = dV
	Bw = Bj
	Bx = Bk
	By = dV
	goto a7
ba:
	Be = 0
	if lS != 0 {
		Bf = lQ
		Bg = lR
		gq = lS
		Bh = lT
		Bi = Be
		Bj = lU
		Bk = lV
		goto a8
	}
	cm = 0
	Bn = cm
	Bo = lQ
	Bp = lR
	Bq = cm
	Br = cm
	Bs = lT
	Bt = cm
	Bu = cm
	Bv = Be
	Bw = lU
	Bx = lV
	By = cm
	goto a7
al:
	Bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < Bc {
		goto bb
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = Bd
	if Bd != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bb:
	Ok = Fn5909(m)
	a = m.M
	if Ok != 0 {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lO
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lN
	Ol = m.G1
	Om = m.G17
	On = *(*int32)(unsafe.Add(a, uint32(Om)))
	Oo = m.Env.PyErr_Format(m, On, Ol+52540, b+80)
	a = m.M
d6:
	lP = 0
	lQ = 0
	lR = lP
	lS = bZ
	lT = 117
	lU = lP
	lV = lP
	goto ba
bc:
	u = 0
	v = u
	w = u
	x = u
	y = u
	z = u
	A = u
	B = u
	C = l
	q = A9
	D = Ba
	r = Bb
	E = u
	F = f
	G = u
	H = e
	I = g
	J = u
	K = u
	L = u
	N = u
	O = u
	P = u
	Q = u
	R = u
	S = u
	goto a
bd:
	A9 = A7
	Ba = A8
	Bb = 0
	goto bc
be:
	Em = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[269])))
	En = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	o1 = *(*int32)(unsafe.Add(a, uint32(En)+72))
	if o1 == 0 {
		goto d7
	}
	Eo = m.T0[o1].(func(*base.Module, int32, int32) int32)(m, ex, o0)
	a = m.M
	a0 = Eo
d8:
	o2 = 119
	if a0 != 0 {
		goto d9
	}
	A7 = 0
	A8 = o2
	goto bd
d0:
	DL = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(DL)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gJ
	nP = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < nP {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = nP + 1
ea:
	gK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gK
	gL = gK
	b0 = gK
eb:
	DM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aL = *(*int32)(unsafe.Add(a, uint32(DM+gL<<2+16)))
	nQ = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < nQ {
		nR = gL
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = nQ + 1
	DN = *(*int32)(unsafe.Add(a, uint32(b)+156))
	nR = DN
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = nR + 1
	nS = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	DO = m.G26
	if nS == DO {
		goto bf
	}
	DP = m.G5
	if aL == DP {
		goto bf
	}
	nT = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(nS)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = nT + 27570
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = DQ
	DR = m.G10
	DS = *(*int32)(unsafe.Add(a, uint32(DR)))
	DT = m.Env.PyErr_Format(m, DS, nT+27086, b)
	a = m.M
	nU = 0
	g4 = b0
	g5 = l
	g6 = nU
	g7 = 271
	g8 = aL
	g9 = nU
	goto a2
d2:
	nl = *(*int32)(unsafe.Add(a, uint32(s)+4))
	Dp = m.G29
	if nl == Dp {
		goto ed
	}
	Dq = m.G28
	if nl != Dq {
		goto ee
	}
	nm = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if nm != 3 {
		cJ = nm
		goto bg
	}
	nn = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(nn)))
	no = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < no {
		gz = nn
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(gy))) = no + 1
	Dr = *(*int32)(unsafe.Add(a, uint32(s)+12))
	gz = Dr
ef:
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+4))
	np = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < np {
		nq = gz
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = np + 1
	Ds = *(*int32)(unsafe.Add(a, uint32(s)+12))
	nq = Ds
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(nq)+8))
	nr = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < nr {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = nr + 1
eh:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gB
	cK = gy
bh:
	nz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nz {
		f = cK
		goto p
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nA
	if nA == 0 {
		nI = s
		nJ = cK
		goto bi
	}
	f = cK
p:
	g = *(*int32)(unsafe.Add(a, uint32(b)+168))
	gG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gG
	e = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gG
	nK = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[1])))
	gH = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[60])))
	DH = *(*int32)(unsafe.Add(a, uint32(gH)+12))
	cL = m.Env.X_PyDict_GetItem_KnownHash(m, DG, gH, DH)
	a = m.M
	if cL == gG {
		goto ei
	}
	nL = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nL {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = nL + 1
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cL
	ex = cL
	goto be
aZ:
	Di = *(*int32)(unsafe.Add(a, uint32(ei)+152))
	m9 = m.T0[Di].(func(*base.Module, int32, int32) int32)(m, ei, 0)
	a = m.M
	if m9 != 0 {
		l = m9
		goto dX
	}
	na = 0
	nb = 89
	nc = m.G5
	nd = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < nd {
		ej = nc
		ek = na
		el = nb
		goto E
	}
	ne = m.G5
	*(*int32)(unsafe.Add(a, uint32(ne))) = nd + 1
	ej = ne
	ek = na
	el = nb
	goto E
dY:
	nf = 0
	ng = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if nf <= ng {
		nh = ng
		goto dZ
	}
	ej = l
	ek = nf
	el = 116
	goto E
bi:
	m.Env.X_Py_Dealloc(m, nI)
	a = m.M
	f = nJ
	goto p
ek:
	nB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < nB {
		goto bj
	}
	nC = nB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = nC
	if nC != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
bj:
	DA = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	en = *(*int32)(unsafe.Add(a, uint32(DB)+112))
	bZ = m.T0[en].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	if bZ != 0 {
		goto el
	}
	lN = DA + 27185
	lO = 0
	goto al
bk:
	lW = 117
	lX = 0
	goto ak
ee:
	aa = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if aa != 0 {
		goto ek
	}
	goto bk
em:
	em = *(*int32)(unsafe.Add(a, uint32(s)+16))
	nw = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < nw {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = nw + 1
en:
	gD = *(*int32)(unsafe.Add(a, uint32(s)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gD
	nx = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < nx {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = nx + 1
eo:
	gE = *(*int32)(unsafe.Add(a, uint32(s)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gE
	ny = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < ny {
		cK = em
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = ny + 1
	cK = em
	goto bh
bg:
	if cJ < 4 {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 3
	Dt = m.G1
	Du = m.G17
	Dv = *(*int32)(unsafe.Add(a, uint32(Du)))
	Dw = m.Env.PyErr_Format(m, Dv, Dt+122329, b+48)
	a = m.M
	goto bk
ed:
	ns = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ns == 3 {
		goto em
	}
	cJ = ns
	goto bg
ep:
	gC = 0
	nt = 117
	if cJ < gC {
		lW = nt
		lX = gC
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cJ
	nu = m.G1
	if cJ == 1 {
		goto eq
	}
	nv = 27185
er:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nu + nv
	Dx = m.G17
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)))
	Dz = m.Env.PyErr_Format(m, Dy, nu+52540, b+64)
	a = m.M
	lW = nt
	lX = gC
	goto ak
eq:
	nv = 122704
	goto er
el:
	nD = m.T0[en].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = nD
	DC = m.G1
	if nD == 0 {
		lN = DC + 122704
		lO = 1
		goto al
	}
	nE = m.T0[en].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = nE
	DD = m.G1
	if nE == 0 {
		lN = DD + 27185
		lO = 2
		goto al
	}
	nF = 0
	DE = m.T0[en].(func(*base.Module, int32) int32)(m, aa)
	a = m.M
	DF = Fn5899(m, DE, 3)
	a = m.M
	if !(nF <= DF) {
		gF = 0
		Bf = gF
		Bg = nF
		gq = bZ
		Bh = 117
		Bi = aa
		Bj = gF
		Bk = gF
		goto a8
	}
	nG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < nG {
		f = bZ
		goto p
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = nH
	if nH != 0 {
		f = bZ
		goto p
	}
	nI = aa
	nJ = bZ
	goto bi
ei:
	nM = m.Env.PyErr_Occurred(m)
	a = m.M
	if nM == 0 {
		goto bl
	}
	DI = m.G13
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)))
	DK = m.Env.PyErr_GivenExceptionMatches(m, nM, DJ)
	a = m.M
	if DK != 0 {
		goto es
	}
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = nN
	nO = nN
et:
	A7 = nO
	A8 = 119
	goto bd
bl:
	gI = Fn5791(m, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gI
	if gI != 0 {
		ex = gI
		goto be
	}
	nO = 0
	goto et
es:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bl
am:
	oQ = 0
	g4 = aL
	g5 = l
	g6 = oQ
	g7 = g2
	g8 = oQ
	g9 = g3
	goto a2
eu:
	gM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	n5 = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < n5 {
		goto bm
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = n6
	if n6 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
bm:
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = n7
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l4
	n8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < n8 {
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = n8 + 1
ev:
	gN = 276
	cM = m.Env.PyDict_New(m)
	a = m.M
	if cM == 0 {
		cQ = gN
		cR = n7
		goto j
	}
	DX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = DX
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cM
	n9 = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = DY
	DZ = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[271])))
	oa = 0
	D0 = m.Env.PyObject_VectorcallMethod(m, DZ, b+112, int32(-2147483645), oa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = D0
	eq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if eq == oa {
		goto an
	}
	ob = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < ob {
		goto an
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = oc
	if oc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	od = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < od {
		goto bn
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = oe
	if oe != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bn:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bl != 0 {
		goto ew
	}
	g2 = gN
	g3 = 0
	goto am
bf:
	if b0 == 0 {
		goto ao
	}
	nV = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < nV {
		goto ao
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = nW
	if nW != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = l4
	nX = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < nX {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = nX + 1
ex:
	DU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = DU
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l4
	DV = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(DV)+uint32(_consts[272])))
	nY = 0
	eo = m.Env.PyObject_VectorcallMethod(m, DW, b+112, int32(-2147483645), nY)
	a = m.M
	ep = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ep == nY {
		goto ap
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < nZ {
		goto ap
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = n0
	if n0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
ap:
	n1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = n1
	if eo == 0 {
		g2 = 272
		g3 = n1
		goto am
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < n2 {
		goto bo
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = n3
	if n3 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bo:
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if n4 < 3 {
		gL = n4
		b0 = aL
		goto eb
	}
	goto eu
bp:
	oP = 0
	oS = oP
	oT = aL
	oU = l
	oV = oL
	oW = oM
	oX = oN
	oY = oP
	oZ = oO
	goto d3
j:
	oK = 0
	oL = oK
	oM = cQ
	oN = oK
	oO = cR
	goto bp
ew:
	of = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < of {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = of + 1
ey:
	og = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = og
	D1 = m.G1
	D2 = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bl
	D3 = m.Env.PyObject_VectorcallMethod(m, D2, b+112, int32(-2147483647), og)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D3
	oh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oh {
		goto bq
	}
	oi = oh + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = oi
	if oi != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bq:
	gO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	oj = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < oj {
		goto br
	}
	ok = oj + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = ok
	if ok != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
br:
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gP
	er = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if er == gP {
		cQ = gN
		cR = gP
		goto j
	}
	ol = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < ol {
		goto bs
	}
	om = ol + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = om
	if om != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
bs:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gQ
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cN
	if cN == 0 {
		D4 = m.G1
		D5 = m.G6
		D6 = *(*int32)(unsafe.Add(a, uint32(D5)))
		m.Env.PyErr_SetString(m, D6, D4+50908)
		a = m.M
		g2 = 277
		g3 = gQ
		goto am
	}
	on = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < on {
		oo = cN
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = on + 1
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oo = D7
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = oo
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	op = b + 116
	oq = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[274])))
	gR = *(*int32)(unsafe.Add(a, uint32(es)+4))
	D8 = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[275])))
	if gR != D8 {
		goto eA
	}
	or = 24
eB:
	os = *(*int32)(unsafe.Add(a, uint32(es+or)))
	if os == 0 {
		goto bt
	}
	Eb = m.T0[os].(func(*base.Module, int32, int32, int32, int32) int32)(m, es, op, -2147483646, 0)
	a = m.M
	aY = Eb
eC:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ot = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < ot {
		goto bu
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = ou
	if ou != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
bu:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cO
	et = 277
	if aY == cO {
		cQ = et
		cR = cO
		goto j
	}
	Ed = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[150])))
	Ee = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	ow = *(*int32)(unsafe.Add(a, uint32(Ee)+72))
	if ow == 0 {
		goto eD
	}
	Ef = m.T0[ow].(func(*base.Module, int32, int32) int32)(m, aY, ov)
	a = m.M
	gT = Ef
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gT
	if gT != 0 {
		goto eF
	}
	oL = 0
	oM = et
	oN = aY
	oO = cO
	goto bp
bt:
	Ec = m.Env.PyObject_VectorcallDict(m, es, op, int32(-2147483646), int32(0))
	a = m.M
	aY = Ec
	goto eC
eA:
	D9 = int32(*(*uint8)(unsafe.Add(a, uint32(gR)+85)))
	if D9&8 == 0 {
		goto bt
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(gR)+28))
	or = Ea
	goto eB
eD:
	Eg = m.Env.PyObject_GetAttr(m, aY, ov)
	a = m.M
	gT = Eg
	goto eE
eF:
	ox = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ox {
		goto bv
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = oy
	if oy != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bv:
	cP = m.Env.PyDict_Copy(m, l8)
	a = m.M
	if cP == 0 {
		cQ = et
		cR = cO
		goto j
	}
	gU = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Eh = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	Ei = m.G27
	if Eh == Ei {
		goto eG
	}
	eu = -2147483644
	ev = b + 112 | 4
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	Ej = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Ej
	Ek = *(*int32)(unsafe.Add(a, uint32(b)+160))
	El = m.Env.PyObject_VectorcallDict(m, Ek, ev, eu, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = El
	ew = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ew == 0 {
		goto ar
	}
	oD = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < oD {
		goto ar
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = oE
	if oE != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	oF = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < oF {
		goto bw
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = oG
	if oG != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bw:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	oH = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < oH {
		goto bx
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = oI
	if oI != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
bx:
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = g1
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if oJ == g1 {
		cQ = et
		cR = g1
		goto j
	}
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aZ
	d8 = aZ
	CR = oJ
	d9 = aZ
	ea = aL
	gv = l
	eb = aZ
	ec = aZ
	ed = aZ
	ee = aZ
	ef = aZ
	eg = aZ
	goto d5
eG:
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(gU)+8))
	oz = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < oz {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(gV))) = oz + 1
eH:
	oA = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < oA {
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(gW))) = oA + 1
eI:
	gX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = gW
	gY = 5
	gZ = b + 112
	oB = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < oB {
		eu = gY
		ev = gZ
		goto aq
	}
	oC = oB + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = oC
	if oC != 0 {
		eu = gY
		ev = gZ
		goto aq
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
	eu = gY
	ev = gZ
	goto aq
d7:
	Ep = m.Env.PyObject_GetAttr(m, ex, o0)
	a = m.M
	a0 = Ep
	goto d8
d9:
	ha = *(*int32)(unsafe.Add(a, uint32(b)+168))
	o3 = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < o3 {
		goto by
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = o4
	if o4 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	Eq = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	Er = m.G27
	if Eq == Er {
		goto eJ
	}
	o9 = b + 112 | 4
	cS = a0
	pa = -2147483645
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l8
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l3
	Es = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Es
	pb = 0
	d = Fn5779(m, cS, o9, pa, pb)
	a = m.M
	ey = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ey == pb {
		goto as
	}
	pc = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < pc {
		goto as
	}
	pd = pc + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = pd
	if pd != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
as:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hd
	pe = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < pe {
		goto bz
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = pf
	if pf != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bz:
	if d != 0 {
		goto eL
	}
	A9 = 0
	Ba = o2
	Bb = hd
	goto bc
eJ:
	hb = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	o5 = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < o5 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = o5 + 1
eM:
	o6 = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < o6 {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = o6 + 1
eN:
	o7 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < o7 {
		goto bA
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = o8
	if o8 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bA:
	o9 = b + 112
	cS = hc
	pa = 4
	goto eK
eL:
	pg = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[1])))
	he = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[198])))
	Eu = *(*int32)(unsafe.Add(a, uint32(he)+12))
	ez = m.Env.X_PyDict_GetItem_KnownHash(m, Et, he, Eu)
	a = m.M
	if ez == 0 {
		goto eO
	}
	ph = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ph {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = ph + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ez
eQ:
	Ey = m.G1
	pk = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[194])))
	Ez = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pl = *(*int32)(unsafe.Add(a, uint32(Ez)+72))
	if pl == 0 {
		goto eR
	}
	EA = m.T0[pl].(func(*base.Module, int32, int32) int32)(m, d, pk)
	a = m.M
	hg = EA
eS:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hg
	if hg != 0 {
		goto eT
	}
	A3 = 122
eU:
	A4 = 0
	A5 = A3
	A6 = hd
eV:
	W = 0
	v = W
	w = W
	x = W
	y = W
	z = d
	A = W
	B = W
	C = l
	q = A4
	D = A5
	r = A6
	E = W
	F = f
	G = W
	H = e
	I = g
	J = W
	K = W
	L = W
	N = W
	O = W
	P = W
	Q = W
	R = W
	S = W
	goto a
eO:
	pi = m.Env.PyErr_Occurred(m)
	a = m.M
	if pi == 0 {
		goto bB
	}
	Ev = m.G13
	Ew = *(*int32)(unsafe.Add(a, uint32(Ev)))
	Ex = m.Env.PyErr_GivenExceptionMatches(m, pi, Ew)
	a = m.M
	if Ex != 0 {
		goto eW
	}
	hf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hf
	A4 = hf
	A5 = 120
	A6 = hf
	goto eV
bB:
	pj = Fn5791(m, he)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = pj
	if pj != 0 {
		goto eQ
	}
	A3 = 120
	goto eU
eW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bB
eR:
	EB = m.Env.PyObject_GetAttr(m, d, pk)
	a = m.M
	hg = EB
	goto eS
eT:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+164))
	EC = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	ED = m.G27
	if EC == ED {
		goto eX
	}
	a1 = 0
	eA = -2147483646
	eB = b + 112 | 4
at:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	EE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = EE
	EF = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[276])))
	if bm == 0 {
		pA = a1
		goto eY
	}
	pq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pq {
		goto eZ
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = pq + 1
eZ:
	EG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	h = m.Env.PyObject_Vectorcall(m, EG, eB, eA, bm)
	a = m.M
	if a1 == 0 {
		goto au
	}
	pr = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < pr {
		goto au
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = ps
	if ps != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
au:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	pt = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < pt {
		goto bC
	}
	pu = pt + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = pu
	if pu != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	pv = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pv {
		goto bD
	}
	pw = pv + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = pw
	if pw != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bD:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+164))
	px = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < px {
		goto bE
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = py
	if py != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
bE:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = pz
	if h != 0 {
		goto e0
	}
	pA = pz
eY:
	lQ = f
	lR = d
	lS = pA
	lT = 120
	lU = e
	lV = g
	goto ba
eX:
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	pm = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < pm {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = pm + 1
e1:
	pn = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < pn {
		goto e2
	}
	*(*int32)(unsafe.Add(a, uint32(hi))) = pn + 1
e2:
	hj = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hi
	hk = 3
	hl = b + 112
	po = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < po {
		a1 = cT
		eA = hk
		eB = hl
		goto at
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = pp
	if pp != 0 {
		a1 = cT
		eA = hk
		eB = hl
		goto at
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
	a1 = cT
	eA = hk
	eB = hl
	goto at
e0:
	EH = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[277])))
	EI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(EI)+72))
	if pC == 0 {
		goto e3
	}
	EJ = m.T0[pC].(func(*base.Module, int32, int32) int32)(m, h, pB)
	a = m.M
	i = EJ
e4:
	pD = 0
	if i != 0 {
		goto e5
	}
	U = 0
	v = U
	w = U
	x = U
	y = U
	z = d
	A = U
	B = U
	C = l
	q = U
	D = 126
	r = pD
	E = U
	F = f
	G = U
	H = e
	I = g
	J = U
	K = U
	L = U
	N = U
	O = U
	P = U
	Q = U
	R = U
	S = h
	goto a
e3:
	EK = m.Env.PyObject_GetAttr(m, h, pB)
	a = m.M
	i = EK
	goto e4
e5:
	EL = m.G1
	pE = *(*int32)(unsafe.Add(a, uint32(EL)+uint32(_consts[278])))
	EM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	pF = *(*int32)(unsafe.Add(a, uint32(EM)+72))
	if pF == 0 {
		goto e6
	}
	EN = m.T0[pF].(func(*base.Module, int32, int32) int32)(m, d, pE)
	a = m.M
	bn = EN
e7:
	if bn != 0 {
		goto e8
	}
	dS = 129
	dT = pD
	dU = e
q:
	AU = 0
	AV = dS
	AW = dT
	AX = dU
e9:
	AY = 0
	AZ = AU
	A0 = AV
	A1 = AW
	A2 = AX
fa:
	gj = AY
	gk = AZ
	gl = A0
	gm = A1
	gn = 0
	gp = A2
av:
	ae = 0
	v = ae
	w = ae
	x = ae
	y = ae
	z = d
	A = ae
	B = gj
	C = l
	q = gk
	D = gl
	r = gm
	E = gn
	F = f
	G = ae
	H = gp
	I = g
	J = ae
	K = ae
	L = ae
	N = ae
	O = ae
	P = ae
	Q = ae
	R = i
	S = h
	goto a
e6:
	EO = m.Env.PyObject_GetAttr(m, d, pE)
	a = m.M
	bn = EO
	goto e7
e8:
	pG = 0
	EP = m.G1
	EQ = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[279])))
	ER = m.Env.PyObject_SetItem(m, l4, EQ, bn)
	a = m.M
	if !(pG <= ER) {
		co = d
		cp = bn
		cq = 129
		cr = f
		cs = e
		ct = g
		cu = pG
		cv = i
		cw = h
		goto h
	}
	pH = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < pH {
		goto bF
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = pI
	if pI != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bF:
	eC = 0
	ES = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[280])))
	EU = m.Env.PyObject_SetItem(m, l4, ET, g)
	a = m.M
	if !(eC <= EU) {
		dS = 130
		dT = eC
		dU = e
		goto q
	}
	EV = m.G5
	if e == EV {
		EW = m.G1
		EX = m.G10
		EY = *(*int32)(unsafe.Add(a, uint32(EX)))
		m.Env.PyErr_SetString(m, EY, EW+61584)
		a = m.M
		EZ = m.G5
		dS = 131
		dT = eC
		dU = EZ
		goto q
	}
	E0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	E1 = m.G9
	if E0 != E1 {
		goto fb
	}
	pJ = m.Env.PyDict_Copy(m, e)
	a = m.M
	if pJ != 0 {
		aM = pJ
		goto bG
	}
	AT = eC
fc:
	dS = 131
	dT = AT
	dU = e
	goto q
bG:
	E3 = m.G5
	if i != E3 {
		goto fd
	}
	E4 = m.G1
	E5 = m.G10
	E6 = *(*int32)(unsafe.Add(a, uint32(E5)))
	m.Env.PyErr_SetString(m, E6, E4+61584)
	a = m.M
	E7 = m.G5
	co = d
	cp = aM
	cq = 131
	cr = f
	cs = e
	ct = g
	cu = 0
	cv = E7
	cw = h
	goto h
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	eD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = eD
	E2 = m.G9
	pK = Fn5779(m, E2, b+116, -2147483647, eD)
	a = m.M
	if pK == eD {
		AT = eD
		goto fc
	}
	aM = pK
	goto bG
fd:
	E8 = m.Env.PyDict_Update(m, aM, i)
	a = m.M
	if -1 < E8 {
		goto fe
	}
	pL = 131
	ho = 0
	E9 = m.G4
	Fa = *(*int32)(unsafe.Add(a, uint32(E9)))
	Fb = m.Env.PyErr_ExceptionMatches(m, Fa)
	a = m.M
	if Fb == ho {
		co = d
		cp = aM
		cq = pL
		cr = f
		cs = e
		ct = g
		cu = ho
		cv = i
		cw = h
		goto h
	}
	Fc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fd = *(*int32)(unsafe.Add(a, uint32(Fc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Fd
	Fe = m.G1
	Ff = m.G10
	Fg = *(*int32)(unsafe.Add(a, uint32(Ff)))
	Fh = m.Env.PyErr_Format(m, Fg, Fe+54983, b+16)
	a = m.M
	co = d
	cp = aM
	cq = pL
	cr = f
	cs = e
	ct = g
	cu = ho
	cv = i
	cw = h
	goto h
fe:
	pM = 0
	Fi = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[281])))
	Fk = m.Env.PyObject_SetItem(m, l4, Fj, aM)
	a = m.M
	if !(pM <= Fk) {
		co = d
		cp = aM
		cq = 131
		cr = f
		cs = e
		ct = g
		cu = pM
		cv = i
		cw = h
		goto h
	}
	pN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < pN {
		goto bH
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = pO
	if pO != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bH:
	pP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = pP
	pQ = m.G1
	Fl = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[1])))
	hp = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[39])))
	Fm = *(*int32)(unsafe.Add(a, uint32(hp)+12))
	cU = m.Env.X_PyDict_GetItem_KnownHash(m, Fl, hp, Fm)
	a = m.M
	if cU == pP {
		goto ff
	}
	pR = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < pR {
		ax = cU
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = pR + 1
	ax = cU
bI:
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if bo != 0 {
		goto fg
	}
	Fq = m.G1
	Fr = m.G6
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)))
	m.Env.PyErr_SetString(m, Fs, Fq+50908)
	a = m.M
	pV = 0
	AY = pV
	AZ = pV
	A0 = 133
	A1 = ax
	A2 = e
	goto fa
ff:
	pS = m.Env.PyErr_Occurred(m)
	a = m.M
	if pS == 0 {
		goto bJ
	}
	Fn = m.G13
	Fo = *(*int32)(unsafe.Add(a, uint32(Fn)))
	Fp = m.Env.PyErr_GivenExceptionMatches(m, pS, Fo)
	a = m.M
	if Fp != 0 {
		goto fh
	}
	pT = 0
	AU = pT
	AV = 133
	AW = pT
	AX = e
	goto e9
bJ:
	pU = Fn5791(m, hp)
	a = m.M
	if pU != 0 {
		ax = pU
		goto bI
	}
	dS = 133
	dT = 0
	dU = e
	goto q
fh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bJ
fg:
	pW = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pW {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = pW + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	pX = b + 116
	pY = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[274])))
	hq = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	Ft = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[275])))
	if hq != Ft {
		goto fj
	}
	pZ = 24
fk:
	p0 = *(*int32)(unsafe.Add(a, uint32(eE+pZ)))
	if p0 == 0 {
		goto bK
	}
	Fw = m.T0[p0].(func(*base.Module, int32, int32, int32, int32) int32)(m, eE, pX, -2147483646, 0)
	a = m.M
	hr = Fw
fl:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hr
	p1 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < p1 {
		cV = hr
		goto fm
	}
	p2 = p1 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = p2
	if p2 != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
fn:
	Fy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	cV = Fy
fm:
	hs = 0
	ht = 133
	if cV == hs {
		lM = hs
		goto aw
	}
	Fz = m.G1
	p3 = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[150])))
	FA = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	p4 = *(*int32)(unsafe.Add(a, uint32(FA)+72))
	if p4 == 0 {
		goto fo
	}
	FB = m.T0[p4].(func(*base.Module, int32, int32) int32)(m, cV, p3)
	a = m.M
	aN = FB
fp:
	if aN == 0 {
		lM = hs
		goto aw
	}
	hu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	p5 = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < p5 {
		goto bL
	}
	p6 = p5 + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = p6
	if p6 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
bL:
	p7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p7
	p8 = m.Env.PyDict_Copy(m, l8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p8
	if p8 != 0 {
		goto fq
	}
	gj = 0
	gk = aN
	gl = ht
	gm = ax
	gn = p7
	gp = e
	goto av
bK:
	Fx = m.Env.PyObject_VectorcallDict(m, eE, pX, int32(-2147483646), int32(0))
	a = m.M
	hr = Fx
	goto fl
fj:
	Fu = int32(*(*uint8)(unsafe.Add(a, uint32(hq)+85)))
	if Fu&8 == 0 {
		goto bK
	}
	Fv = *(*int32)(unsafe.Add(a, uint32(hq)+28))
	pZ = Fv
	goto fk
aw:
	AS = 0
	gj = AS
	gk = AS
	gl = ht
	gm = ax
	gn = lM
	gp = e
	goto av
fo:
	FC = m.Env.PyObject_GetAttr(m, cV, p3)
	a = m.M
	aN = FC
	goto fp
fq:
	FD = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	FE = m.G27
	if FD == FE {
		goto fr
	}
	cW = aN
	hx = 0
	qd = -2147483644
	qe = b + 112 | 4
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = hx
	FF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	FG = Fn5779(m, cW, qe, qd, FF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = FG
	Fn5764(m, hx)
	a = m.M
	hy = *(*int32)(unsafe.Add(a, uint32(b)+160))
	qf = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < qf {
		goto bM
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = qg
	if qg != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
bM:
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < qi {
		goto bN
	}
	qj = qi + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = qj
	if qj != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bN:
	FH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if FH == 0 {
		lM = qh
		goto aw
	}
	FI = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	FJ = m.G27
	if FI == FJ {
		goto ft
	}
	qo = b + 116
	qp = -2147483646
	cX = ax
fu:
	FK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = FK
	FL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = FL
	FM = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = FN
	qq = 0
	c = Fn5779(m, cX, qo, qp, qq)
	a = m.M
	FO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5764(m, FO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = qq
	hB = *(*int32)(unsafe.Add(a, uint32(b)+168))
	qr = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < qr {
		goto bO
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = qs
	if qs != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	qt = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < qt {
		goto bP
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = qu
	if qu != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bP:
	qv = 0
	if c != 0 {
		goto fv
	}
	hC = 0
	gj = hC
	gk = hC
	gl = ht
	gm = hC
	gn = qv
	gp = e
	goto av
fr:
	hv = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	hw = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	p9 = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < p9 {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(hw))) = p9 + 1
fw:
	qa = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < qa {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(hv))) = qa + 1
fx:
	qb = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < qb {
		goto bQ
	}
	qc = qb + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = qc
	if qc != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bQ:
	cW = hv
	hx = hw
	qd = 5
	qe = b + 112
	goto fs
ft:
	hz = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	qk = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < qk {
		goto fy
	}
	*(*int32)(unsafe.Add(a, uint32(hz))) = qk + 1
fy:
	ql = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < ql {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(hA))) = ql + 1
fz:
	qm = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < qm {
		goto bR
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = qn
	if qn != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
bR:
	qo = b + 112
	qp = 3
	cX = hA
	goto fu
fv:
	FP = m.G1
	FQ = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[84])))
	cY = Fn5778(m, FQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cY
	if cY != 0 {
		goto fA
	}
	hD = 0
	AO = hD
	AP = hD
	AQ = hD
	AR = qv
fB:
	aB = 0
	v = aB
	w = aB
	x = aB
	y = aB
	z = d
	A = aB
	B = AO
	C = l
	q = AP
	D = 134
	r = AQ
	E = AR
	F = f
	G = aB
	H = e
	I = g
	J = aB
	K = aB
	L = aB
	N = aB
	O = aB
	P = aB
	Q = c
	R = i
	S = h
	goto a
fA:
	FR = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	FS = m.G27
	if FR == FS {
		goto fC
	}
	c0 = 0
	eF = b + 116
	eG = -2147483648
ax:
	qA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = qA
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c0
	FT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	k = Fn5779(m, FT, eF, eG, qA)
	a = m.M
	Fn5764(m, c0)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	qB = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < qB {
		goto bS
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = qC
	if qC != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
bS:
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eH
	if k != 0 {
		goto fD
	}
	hJ = 0
	AO = hJ
	AP = hJ
	AQ = eH
	AR = hJ
	goto fB
fC:
	hE = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	qw = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < qw {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = qw + 1
fE:
	qx = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < qx {
		goto fF
	}
	*(*int32)(unsafe.Add(a, uint32(hE))) = qx + 1
fF:
	hF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hE
	hG = 1
	hH = b + 112
	qy = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < qy {
		c0 = cZ
		eF = hH
		eG = hG
		goto ax
	}
	qz = qy + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = qz
	if qz != 0 {
		c0 = cZ
		eF = hH
		eG = hG
		goto ax
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
	c0 = cZ
	eF = hH
	eG = hG
	goto ax
fD:
	FU = m.G1
	qD = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[282])))
	FV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	qE = *(*int32)(unsafe.Add(a, uint32(FV)+72))
	if qE == 0 {
		goto fG
	}
	FW = m.T0[qE].(func(*base.Module, int32, int32) int32)(m, c, qD)
	a = m.M
	j = FW
fH:
	if j != 0 {
		goto fI
	}
	Y = 0
	v = Y
	w = Y
	x = k
	y = Y
	z = d
	A = Y
	B = Y
	C = l
	q = Y
	D = 136
	r = eH
	E = Y
	F = f
	G = Y
	H = e
	I = g
	J = Y
	K = Y
	L = Y
	N = Y
	O = Y
	P = Y
	Q = c
	R = i
	S = h
	goto a
fG:
	FX = m.Env.PyObject_GetAttr(m, c, qD)
	a = m.M
	j = FX
	goto fH
fI:
	FY = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[35])))
	b1 = Fn5778(m, FZ)
	a = m.M
	if b1 != 0 {
		goto fJ
	}
	ck = 137
	cl = eH
k:
	lZ = j
	l9 = k
	ma = d
	mb = 0
	mc = ck
	md = cl
	me = f
	mf = e
	mg = g
	mh = c
	mi = i
	mj = h
	goto aj
fJ:
	qF = 0
	qG = m.Env.PySequence_Contains(m, j, b1)
	a = m.M
	if !(qF <= qG) {
		cx = j
		cy = k
		cz = d
		bE = b1
		cA = 137
		cB = f
		cC = qF
		cD = e
		cE = g
		cF = c
		cG = i
		cH = h
		goto i
	}
	qH = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < qH {
		goto bT
	}
	qI = qH + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = qI
	if qI != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bT:
	if qG != 1 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	qJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qJ {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = qJ + 1
fK:
	qK = 137
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[35])))
	c1 = Fn5778(m, F1)
	a = m.M
	if c1 == 0 {
		AN = qK
		goto bU
	}
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = F2
	F3 = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c1
	hK = 0
	bp = m.Env.PyObject_VectorcallMethod(m, F4, b+112, int32(-2147483646), hK)
	a = m.M
	F5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5764(m, F5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = hK
	qL = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < qL {
		goto bV
	}
	qM = qL + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = qM
	if qM != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bV:
	if bp == 0 {
		AL = qK
		AM = hK
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	qN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < qN {
		qO = j
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = qN + 1
	F6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	qO = F6
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = qO
	eI = 0
	F7 = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[283])))
	b2 = m.Env.PyObject_VectorcallMethod(m, F8, b+112, int32(-2147483646), eI)
	a = m.M
	F9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5764(m, F9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eI
	qP = 137
	if b2 == eI {
		cx = j
		cy = k
		cz = d
		bE = bp
		cA = qP
		cB = f
		cC = eI
		cD = e
		cE = g
		cF = c
		cG = i
		cH = h
		goto i
	}
	qQ = Fn5900(m, bp, b2)
	a = m.M
	if 0 <= qQ {
		goto fM
	}
	cx = j
	cy = k
	cz = d
	bE = bp
	cA = qP
	cB = f
	cC = b2
	cD = e
	cE = g
	cF = c
	cG = i
	cH = h
	goto i
bU:
	ck = AN
	cl = 0
	goto k
bW:
	bD = 0
	af = bD
	ag = j
	ah = k
	ai = d
	aj = bD
	ak = bD
	al = AL
	am = bD
	an = bD
	ao = f
	ap = bD
	aq = e
	ar = g
	as = AM
	at = bD
	au = c
	av = i
	aw = h
	goto b
r:
	lL = 0
	mx = j
	my = k
	mz = d
	mA = lL
	mB = lL
	mC = gh
	mD = lL
	mE = gi
	mF = f
	mG = e
	mH = g
	mI = c
	mJ = i
	mK = h
	goto ah
d:
	bC = 0
	af = bC
	ag = j
	ah = k
	ai = d
	aj = bC
	ak = bC
	al = aW
	am = bC
	an = bC
	ao = f
	ap = aX
	aq = e
	ar = g
	as = bC
	at = bC
	au = c
	av = i
	aw = h
	goto b
bX:
	AK = 0
	BB = AG
	BC = j
	BD = k
	BE = d
	BF = AK
	BG = AH
	BH = AI
	BI = AJ
	BJ = AK
	BK = f
	BL = e
	BM = g
	BN = c
	BO = i
	BP = h
	goto a5
c:
	AF = 0
	AG = aJ
	AH = AF
	AI = aK
	AJ = AF
	goto bX
bY:
	if sn == 0 {
		goto fN
	}
	Hr = m.G1
	so = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[139])))
	Hs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sp = *(*int32)(unsafe.Add(a, uint32(Hs)+76))
	if sp == 0 {
		goto fO
	}
	Ht = m.T0[sp].(func(*base.Module, int32, int32, int32) int32)(m, c, so, l5)
	a = m.M
	sq = Ht
fP:
	sr = 0
	if sr <= sq {
		goto s
	}
	ck = 155
	cl = sr
	goto k
fQ:
	sl = 0
	sm = 138
	if bq != 0 {
		cx = j
		cy = k
		cz = d
		bE = bq
		cA = sm
		cB = f
		cC = sl
		cD = e
		cE = g
		cF = c
		cG = i
		cH = h
		goto i
	}
	aW = sm
	aX = sl
	goto d
l:
	Gv = m.G1
	rm = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[230])))
	Gw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rn = *(*int32)(unsafe.Add(a, uint32(Gw)+72))
	if rn == 0 {
		goto fR
	}
	Gx = m.T0[rn].(func(*base.Module, int32, int32) int32)(m, c, rm)
	a = m.M
	br = Gx
fS:
	h3 = 0
	eO = 146
	if br == h3 {
		gh = eO
		gi = h3
		goto r
	}
	Gz = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[284])))
	GB = m.G21
	ro = Fn5901(m, br, GA, GB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ro
	if ro != 0 {
		goto fT
	}
	rp = 0
	mx = j
	my = k
	mz = d
	mA = rp
	mB = rp
	mC = eO
	mD = br
	mE = h3
	mF = f
	mG = e
	mH = g
	mI = c
	mJ = i
	mK = h
	goto ah
fM:
	qR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < qR {
		goto bZ
	}
	qS = qR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = qS
	if qS != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
bZ:
	qT = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < qT {
		goto b0
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = qU
	if qU != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
b0:
	if qQ == 0 {
		goto l
	}
	Ga = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(Ga)+uint32(_consts[20])))
	c2 = Fn5778(m, Gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c2
	hL = 0
	hM = 138
	if c2 == hL {
		gh = hM
		gi = hL
		goto r
	}
	Gc = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[285])))
	Gd = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(Gd)+72))
	if qW == 0 {
		goto fU
	}
	Ge = m.T0[qW].(func(*base.Module, int32, int32) int32)(m, c2, qV)
	a = m.M
	hN = Ge
fV:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hN
	if hN == 0 {
		gh = hM
		gi = hL
		goto r
	}
	hO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	qX = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < qX {
		goto b1
	}
	qY = qX + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = qY
	if qY != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
b1:
	qZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = qZ
	Gg = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[57])))
	c3 = Fn5778(m, Gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c3
	if c3 != 0 {
		goto fW
	}
	gh = 139
	gi = qZ
	goto r
fU:
	Gf = m.Env.PyObject_GetAttr(m, c2, qV)
	a = m.M
	hN = Gf
	goto fV
fW:
	Gi = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	Gj = m.G27
	if Gi == Gj {
		goto fX
	}
	c5 = 0
	eJ = b + 116
	eK = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c5
	Gk = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Gl
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Gn = Fn5779(m, Gm, eJ, eK, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Gn
	Fn5764(m, c5)
	a = m.M
	hT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	q4 = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < q4 {
		goto b2
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = q5
	if q5 != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
b2:
	q6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = q6
	Go = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if Go != 0 {
		goto fY
	}
	AL = 139
	AM = q6
	goto bW
fX:
	hP = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+12))
	q0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < q0 {
		goto fZ
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = q0 + 1
fZ:
	q1 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < q1 {
		goto f0
	}
	*(*int32)(unsafe.Add(a, uint32(hP))) = q1 + 1
f0:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = hP
	hR = 2
	hS = b + 112
	q2 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < q2 {
		c5 = c4
		eJ = hS
		eK = hR
		goto ay
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = q3
	if q3 != 0 {
		c5 = c4
		eJ = hS
		eK = hR
		goto ay
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	c5 = c4
	eJ = hS
	eK = hR
	goto ay
fY:
	hU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Gp = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	Gq = m.G27
	if Gp == Gq {
		goto f1
	}
	bq = 0
	eL = -2147483647
	eM = b + 116
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	Gr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Gr
	rb = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Gs
	c7 = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c7
	if c7 == 0 {
		goto fQ
	}
	rc = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < rc {
		rd = c7
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = rc + 1
	Gt = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rd = Gt
f2:
	Gu = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eN = m.Env.PyObject_Vectorcall(m, Gu, eM, eL, rd)
	a = m.M
	Fn5764(m, bq)
	a = m.M
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	re = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < re {
		goto b3
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = rf
	if rf != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rg = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < rg {
		goto b4
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = rh
	if rh != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
b4:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ri = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < ri {
		goto b5
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = rj
	if rj != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
b5:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h2
	if eN == h2 {
		aW = hM
		aX = h2
		goto d
	}
	rk = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < rk {
		goto l
	}
	rl = rk + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = rl
	if rl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
	goto l
f1:
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+8))
	c6 = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	q7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < q7 {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = q7 + 1
f3:
	q8 = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < q8 {
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = q8 + 1
f4:
	hW = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = hV
	hX = 2
	hY = b + 112
	q9 = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < q9 {
		bq = c6
		eL = hX
		eM = hY
		goto az
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = ra
	if ra != 0 {
		bq = c6
		eL = hX
		eM = hY
		goto az
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
	bq = c6
	eL = hX
	eM = hY
	goto az
fR:
	Gy = m.Env.PyObject_GetAttr(m, c, rm)
	a = m.M
	br = Gy
	goto fS
fT:
	rq = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < rq {
		goto b6
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = rr
	if rr != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
b6:
	GC = m.G22
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if GC == b3 {
		goto b7
	}
	GD = m.G21
	if b3 == GD {
		goto b7
	}
	GE = m.G5
	if b3 != GE {
		goto f5
	}
b7:
	GF = m.G22
	eP = b3
	ru = base.B2i32(b3 != GF)
f6:
	rv = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < rv {
		goto b8
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = rw
	if rw != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
b8:
	GH = m.G21
	GI = m.G22
	if ru != 0 {
		goto f7
	}
	b4 = GH
f8:
	rx = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < rx {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = rx + 1
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	GJ = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[288])))
	GK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rz = *(*int32)(unsafe.Add(a, uint32(GK)+76))
	if rz == 0 {
		goto ga
	}
	GL = m.T0[rz].(func(*base.Module, int32, int32, int32) int32)(m, c, ry, b4)
	a = m.M
	rA = GL
gb:
	rB = 0
	if rA < rB {
		aW = eO
		aX = rB
		goto d
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rC = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < rC {
		goto b9
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = rD
	if rD != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
b9:
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = h5
	eQ = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eQ
	rE = 148
	if eQ == h5 {
		aJ = h5
		aK = rE
		goto c
	}
	GN = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[289])))
	GO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	rG = *(*int32)(unsafe.Add(a, uint32(GO)+76))
	if rG == 0 {
		goto gc
	}
	GP = m.T0[rG].(func(*base.Module, int32, int32, int32) int32)(m, c, rF, eQ)
	a = m.M
	rH = GP
gd:
	rI = 0
	if rH < rI {
		aW = rE
		aX = rI
		goto d
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	rJ = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < rJ {
		goto ca
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = rK
	if rK != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
ca:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eR
	GR = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[63])))
	c8 = Fn5778(m, GS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c8
	c9 = 150
	if c8 == eR {
		aJ = eR
		aK = c9
		goto c
	}
	GT = m.G1
	rL = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[290])))
	GU = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	rM = *(*int32)(unsafe.Add(a, uint32(GU)+72))
	if rM == 0 {
		goto ge
	}
	GV = m.T0[rM].(func(*base.Module, int32, int32) int32)(m, c8, rL)
	a = m.M
	h7 = GV
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = h7
	if h7 == 0 {
		aJ = eR
		aK = c9
		goto c
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rN = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < rN {
		goto cb
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = rO
	if rO != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
cb:
	rP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = rP
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	GX = *(*int32)(unsafe.Add(a, uint32(h9)+4))
	GY = m.G27
	if GX == GY {
		goto gg
	}
	b5 = rP
	eS = -2147483647
	eT = b + 116
aA:
	GZ = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = GZ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b5
	G2 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = db
	if db != 0 {
		goto gh
	}
	ck = c9
	cl = b5
	goto k
f5:
	rs = 0
	rt = m.Env.PyObject_IsTrue(m, b3)
	a = m.M
	if rt < rs {
		aJ = rs
		aK = eO
		goto c
	}
	GG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eP = GG
	ru = base.B2i32(rt == 0)
	goto f6
f7:
	b4 = GI
	goto f8
ga:
	GM = m.Env.PyObject_SetAttr(m, c, ry, b4)
	a = m.M
	rA = GM
	goto gb
gc:
	GQ = m.Env.PyObject_SetAttr(m, c, rF, eQ)
	a = m.M
	rH = GQ
	goto gd
ge:
	GW = m.Env.PyObject_GetAttr(m, c8, rL)
	a = m.M
	h7 = GW
	goto gf
gg:
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+8))
	da = *(*int32)(unsafe.Add(a, uint32(h9)+12))
	rQ = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < rQ {
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = rQ + 1
gi:
	rR = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < rR {
		goto gj
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = rR + 1
gj:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ia
	ic = 2
	id = b + 112
	rS = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < rS {
		b5 = da
		eS = ic
		eT = id
		goto aA
	}
	rT = rS + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = rT
	if rT != 0 {
		b5 = da
		eS = ic
		eT = id
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
	b5 = da
	eS = ic
	eT = id
	goto aA
gh:
	rU = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < rU {
		rV = db
		goto gk
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = rU + 1
	G3 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rV = G3
gk:
	G7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	G8 = m.Env.PyObject_Vectorcall(m, G7, eT, eS, rV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = G8
	Fn5764(m, b5)
	a = m.M
	ie = *(*int32)(unsafe.Add(a, uint32(b)+160))
	rW = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < rW {
		goto cc
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = rX
	if rX != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
cc:
	rY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = rY
	ig = *(*int32)(unsafe.Add(a, uint32(b)+168))
	rZ = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < rZ {
		goto cd
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = r0
	if r0 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
cd:
	r1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r1
	ih = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ih == r1 {
		ck = c9
		cl = rY
		goto k
	}
	Ha = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[292])))
	Hb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r3 = *(*int32)(unsafe.Add(a, uint32(Hb)+76))
	if r3 == 0 {
		goto gl
	}
	Hc = m.T0[r3].(func(*base.Module, int32, int32, int32) int32)(m, c, r2, ih)
	a = m.M
	r4 = Hc
gm:
	r5 = 0
	if r4 < r5 {
		aW = c9
		aX = r5
		goto d
	}
	ii = *(*int32)(unsafe.Add(a, uint32(b)+164))
	r6 = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < r6 {
		goto ce
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = r7
	if r7 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
ce:
	r8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r8
	He = m.G1
	r9 = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[292])))
	Hf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sa = *(*int32)(unsafe.Add(a, uint32(Hf)+72))
	if sa == r8 {
		goto gn
	}
	Hg = m.T0[sa].(func(*base.Module, int32, int32) int32)(m, c, r9)
	a = m.M
	bs = Hg
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bs
	sb = 151
	if bs == 0 {
		AN = sb
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bs
	sc = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < sc {
		sd = bs
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = sc + 1
	Hi = *(*int32)(unsafe.Add(a, uint32(b)+168))
	sd = Hi
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = sd
	ij = 0
	Hj = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(Hj)+uint32(_consts[293])))
	Hl = m.Env.PyObject_VectorcallMethod(m, Hk, b+112, int32(-2147483646), ij)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Hl
	Hm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5764(m, Hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(b)+160))
	se = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < se {
		goto cf
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = sf
	if sf != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
cf:
	sg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = sg
	eU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if eU == sg {
		aW = sb
		aX = ij
		goto d
	}
	sh = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < sh {
		goto cg
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = si
	if si != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	Hn = m.G22
	if l5 == Hn {
		goto ch
	}
	Ho = m.G21
	if l5 == Ho {
		goto ch
	}
	Hp = m.G5
	if l5 != Hp {
		goto gr
	}
ch:
	Hq = m.G22
	sn = base.B2i32(l5 == Hq)
	goto bY
gl:
	Hd = m.Env.PyObject_SetAttr(m, c, r2, ih)
	a = m.M
	r4 = Hd
	goto gm
gn:
	Hh = m.Env.PyObject_GetAttr(m, c, r9)
	a = m.M
	bs = Hh
	goto gp
gr:
	sj = 0
	sk = m.Env.PyObject_IsTrue(m, l5)
	a = m.M
	if sj <= sk {
		sn = sk
		goto bY
	}
	ck = 154
	cl = sj
	goto k
aB:
	AE = 0
	mk = j
	ml = k
	mm = d
	mn = lJ
	mo = AE
	mp = lK
	mq = AE
	mr = f
	ms = e
	mt = g
	mu = c
	mv = i
	mw = h
	goto ai
ci:
	lJ = 0
	lK = AD
	goto aB
cj:
	lJ = AC
	lK = 159
	goto aB
ck:
	ks = *(*int32)(unsafe.Add(a, uint32(b)+164))
	xu = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < xu {
		goto cl
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = xv
	if xv != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
cl:
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dD
	aG = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dD
	xw = 163
	LW = *(*int32)(unsafe.Add(a, uint32(l)+16))
	xx = m.Env.PySequence_Contains(m, LW, ab)
	a = m.M
	if xx < dD {
		lG = dD
		lH = xw
		goto aC
	}
	if xx != 1 {
		goto cm
	}
	xy = 0
	LX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	xz = m.Env.PySequence_Contains(m, LX, ab)
	a = m.M
	if xy <= xz {
		goto gs
	}
	dE = 0
	Av = dE
	Aw = dE
	Ax = dE
	Ay = xw
	Az = dE
	AA = dE
	AB = xy
gt:
	cj = 0
	v = Av
	w = j
	x = k
	y = cj
	z = d
	A = cj
	B = Aw
	C = l
	q = Ax
	D = Ay
	r = Az
	E = AA
	F = f
	G = cj
	H = e
	I = g
	J = AB
	K = cj
	L = cj
	N = cj
	O = aG
	P = ab
	Q = c
	R = i
	S = h
	goto a
cn:
	AG = xt
	AH = 0
	AI = iD
	AJ = aA
	goto bX
s:
	Ir = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[294])))
	Is = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tk = *(*int32)(unsafe.Add(a, uint32(Is)+76))
	if tk == 0 {
		goto gu
	}
	It = m.G21
	Iu = m.T0[tk].(func(*base.Module, int32, int32, int32) int32)(m, c, tj, It)
	a = m.M
	tl = Iu
gv:
	tm = 0
	if tm <= tl {
		goto gw
	}
	lJ = tm
	lK = 202
	goto aB
fN:
	il = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = il
	im = 0
	eV = 157
	if il == im {
		aJ = im
		aK = eV
		goto c
	}
	Hv = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[139])))
	ss = Fn5901(m, c, Hw, il)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ss
	if ss == 0 {
		aJ = im
		aK = eV
		goto c
	}
	in = *(*int32)(unsafe.Add(a, uint32(b)+164))
	st = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < st {
		goto co
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = su
	if su != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
co:
	sv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = sv
	Hx = m.G1
	sw = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[271])))
	io = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Hy = *(*int32)(unsafe.Add(a, uint32(io)+4))
	sx = *(*int32)(unsafe.Add(a, uint32(Hy)+72))
	if sx == sv {
		goto gx
	}
	Hz = m.T0[sx].(func(*base.Module, int32, int32) int32)(m, io, sw)
	a = m.M
	ip = Hz
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ip
	if ip == 0 {
		AD = eV
		goto ci
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	sy = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < sy {
		goto cp
	}
	sz = sy + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = sz
	if sz != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
cp:
	eW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eW
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	HD = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[295])))
	sA = Fn5822(m, HC, HD, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = sA
	if sA == eW {
		aW = eV
		aX = eW
		goto d
	}
	ir = *(*int32)(unsafe.Add(a, uint32(b)+164))
	sB = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < sB {
		goto cq
	}
	sC = sB + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = sC
	if sC != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
cq:
	HE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = HE
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eX
	HF = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[296])))
	HH = m.G5
	bt = Fn5901(m, c, HG, HH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bt
	sD = 158
	if bt == eX {
		aJ = eX
		aK = sD
		goto c
	}
	HI = m.G22
	if bt == HI {
		goto cr
	}
	HJ = m.G21
	if bt == HJ {
		goto cr
	}
	HK = m.G5
	if bt != HK {
		goto gz
	}
cr:
	HL = m.G22
	sG = base.B2i32(bt == HL)
gA:
	dc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eY = *(*int32)(unsafe.Add(a, uint32(dc)))
	if sG != 0 {
		goto gB
	}
	if 1073741823 < eY {
		goto cs
	}
	sH = eY + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = sH
	if sH != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(l)+16))
	sI = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < sI {
		bb = is
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(is))) = sI + 1
	HM = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bb = HM
ct:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	HP = m.G22
	if bb == HP {
		goto cu
	}
	HQ = m.G21
	if bb == HQ {
		goto cu
	}
	HR = m.G5
	if bb != HR {
		goto gC
	}
cu:
	HS = m.G22
	sN = base.B2i32(bb == HS)
gD:
	if sN == 0 {
		goto aD
	}
	de = *(*int32)(unsafe.Add(a, uint32(l)+16))
	HT = m.G22
	if de == HT {
		goto cv
	}
	HU = m.G21
	if de == HU {
		goto cv
	}
	HV = m.G5
	if de != HV {
		goto gE
	}
cv:
	HW = m.G22
	sQ = base.B2i32(de == HW)
gF:
	if sQ == 0 {
		goto aD
	}
	HX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	it = Fn5902(m, l, HX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = it
	iu = 0
	iv = 159
	if it == iu {
		aJ = iu
		aK = iv
		goto c
	}
	sR = Fn5903(m, it)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = sR
	if sR == 0 {
		aJ = iu
		aK = iv
		goto c
	}
	iw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	sS = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < sS {
		goto cw
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = sT
	if sT != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	HY = m.G22
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if HY == b6 {
		goto cx
	}
	HZ = m.G21
	if b6 == HZ {
		goto cx
	}
	H0 = m.G5
	if b6 != H0 {
		goto gG
	}
cx:
	H1 = m.G22
	eZ = b6
	sW = base.B2i32(b6 != H1)
gH:
	sX = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < sX {
		goto cy
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = sY
	if sY != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
cy:
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ix
	if sW == ix {
		goto aD
	}
	iy = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H3
	sZ = 160
	H4 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[298])))
	H5 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[299])))
	iz = Fn5776(m, H4, b+112, 1, H5, 2)
	a = m.M
	if iz == 0 {
		aJ = ix
		aK = sZ
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iz
	iA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = iA
	H6 = m.G1
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[297])))
	b7 = Fn5777(m, iz, H7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b7
	if b7 == iA {
		aW = sZ
		aX = iA
		goto d
	}
	H8 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if H8 != 0 {
		e0 = b7
		e1 = 0
		goto cz
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if s0 <= 1073741823 {
		goto gI
	}
	ab = b7
aE:
	iB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	s4 = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < s4 {
		goto cA
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = s5
	if s5 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	H9 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bu = Fn5904(m, l, H9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bu
	s6 = 162
	if bu != 0 {
		goto gJ
	}
	ay = 0
	v = iB
	w = j
	x = k
	y = ay
	z = d
	A = ay
	B = ay
	C = l
	q = ay
	D = s6
	r = ay
	E = ay
	F = f
	G = ay
	H = e
	I = g
	J = ay
	K = ay
	L = ay
	N = ay
	O = ay
	P = ab
	Q = c
	R = i
	S = h
	goto a
fO:
	Hu = m.Env.PyObject_SetAttr(m, c, so, l5)
	a = m.M
	sq = Hu
	goto fP
gx:
	HA = m.Env.PyObject_GetAttr(m, io, sw)
	a = m.M
	ip = HA
	goto gy
gz:
	sE = 0
	sF = m.Env.PyObject_IsTrue(m, bt)
	a = m.M
	if sF < sE {
		aW = sD
		aX = sE
		goto d
	}
	sG = sF
	goto gA
gB:
	if 1073741823 < eY {
		dd = dc
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = eY + 1
	HN = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dd = HN
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dd
	sJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < sJ {
		goto cB
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = sK
	if sK != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	HO = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bb = HO
	goto ct
gC:
	sL = 0
	sM = m.Env.PyObject_IsTrue(m, bb)
	a = m.M
	if sM < sL {
		AC = sL
		goto cj
	}
	sN = sM
	goto gD
aD:
	iD = 197
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		AD = iD
		goto ci
	}
	s9 = 0
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[300])))
	Ie = m.G5
	If = m.Env.PyDict_SetItem(m, aA, Id, Ie)
	a = m.M
	if If < s9 {
		xt = s9
		goto cn
	}
	ta = 0
	tb = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[155])))
	Ih = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[4])))
	Ii = m.Env.PyDict_SetItem(m, aA, Ig, Ih)
	a = m.M
	if Ii < ta {
		xt = ta
		goto cn
	}
	tc = 0
	Ij = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[301])))
	Il = *(*int32)(unsafe.Add(a, uint32(l)+12))
	Im = m.Env.PyDict_SetItem(m, aA, Ik, Il)
	a = m.M
	if tc <= Im {
		goto gL
	}
	e2 = 0
	BQ = e2
	BR = j
	BS = k
	BT = d
	BU = e2
	BV = e2
	BW = iD
	BX = aA
	BY = e2
	BZ = f
	B0 = e
	B1 = g
	B2 = tc
	B3 = c
	B4 = i
	B5 = h
	goto a4
gE:
	sO = 0
	sP = m.Env.PyObject_IsTrue(m, de)
	a = m.M
	if sP < sO {
		AC = sO
		goto cj
	}
	sQ = sP
	goto gF
gG:
	sU = 0
	sV = m.Env.PyObject_IsTrue(m, b6)
	a = m.M
	if sV < sU {
		aW = iv
		aX = sU
		goto d
	}
	H2 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eZ = H2
	sW = base.B2i32(sV == 0)
	goto gH
cz:
	s2 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < s2 {
		ab = e1
		goto aE
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = s3
	if s3 != 0 {
		ab = e1
		goto aE
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
	ab = e1
	goto aE
gI:
	*(*int32)(unsafe.Add(a, uint32(b7))) = s0 + 1
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	e0 = s1
	e1 = s1
	goto cz
gJ:
	Ia = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	Ib = m.G29
	if Ia != Ib {
		goto gM
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < s7 {
		goto gN
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = s7 + 1
gN:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	goto ck
gM:
	s8 = m.Env.PySequence_Tuple(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = s8
	if s8 != 0 {
		goto ck
	}
	az = 0
	v = iB
	w = j
	x = k
	y = az
	z = d
	A = az
	B = az
	C = l
	q = az
	D = s6
	r = az
	E = az
	F = f
	G = az
	H = e
	I = g
	J = az
	K = az
	L = az
	N = az
	O = az
	P = ab
	Q = c
	R = i
	S = h
	goto a
gL:
	In = m.G1
	td = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[139])))
	Io = *(*int32)(unsafe.Add(a, uint32(c)+4))
	te = *(*int32)(unsafe.Add(a, uint32(Io)+76))
	if te == 0 {
		goto gO
	}
	Ip = m.T0[te].(func(*base.Module, int32, int32, int32) int32)(m, c, td, aA)
	a = m.M
	tf = Ip
gP:
	tg = 0
	if tg <= tf {
		goto gQ
	}
	mk = j
	ml = k
	mm = d
	mn = tg
	mo = 0
	mp = 196
	mq = aA
	mr = f
	ms = e
	mt = g
	mu = c
	mv = i
	mw = h
	goto ai
gO:
	Iq = m.Env.PyObject_SetAttr(m, c, td, aA)
	a = m.M
	tf = Iq
	goto gP
gQ:
	th = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < th {
		goto s
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = ti
	if ti != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	goto s
gu:
	Iv = m.G21
	Iw = m.Env.PyObject_SetAttr(m, c, tj, Iv)
	a = m.M
	tl = Iw
	goto gv
gw:
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e3
	Ix = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[302])))
	tn = Fn5905(m, i, e3, Iy, b+96, b+108)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tn
	to = 206
	if tn == e3 {
		aJ = e3
		aK = to
		goto c
	}
	a2 = b + 116
	tp = b + 112 | 4
	df = 0
	Fn5764(m, df)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = df
	Iz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	n = df
	o = df
gR:
	aO = 0
	IA = *(*int32)(unsafe.Add(a, uint32(b)+96))
	IB = Fn5906(m, b8, IA, b+156, b+168, b+164, Iz)
	a = m.M
	switch IB + 1 {
	case 0:
		v = aO
		w = j
		x = k
		y = aO
		z = d
		A = aO
		B = aO
		C = l
		q = df
		D = to
		r = b8
		E = aO
		F = f
		G = n
		H = e
		I = g
		J = aO
		K = o
		L = aO
		N = aO
		O = aO
		P = aO
		Q = c
		R = i
		S = h
		goto a
	case 1:
		goto gS
	default:
	}
	iE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5764(m, o)
	a = m.M
	tq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tq
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5764(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tq
	tr = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < tr {
		ts = b9
		goto gT
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = tr + 1
	IC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ts = IC
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = iE
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ts
	iF = 0
	ID = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[234])))
	IF = m.Env.PyObject_VectorcallMethod(m, IE, b+112, int32(-2147483645), iF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = IF
	IG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5764(m, IG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iF
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if e4 != 0 {
		goto gU
	}
	e5 = 0
	af = e5
	ag = j
	ah = k
	ai = d
	aj = iF
	ak = e5
	al = 207
	am = b8
	an = e5
	ao = f
	ap = b9
	aq = e
	ar = g
	as = e5
	at = iE
	au = c
	av = i
	aw = h
	goto b
gS:
	tv = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < tv {
		goto cC
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = tw
	if tw != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cC:
	IH = m.G22
	if l6 == IH {
		goto cD
	}
	II = m.G21
	if l6 == II {
		goto cD
	}
	IJ = m.G5
	if l6 != IJ {
		goto gV
	}
cD:
	IK = m.G22
	tz = base.B2i32(l6 == IK)
gW:
	if tz == 0 {
		goto t
	}
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iG
	IL = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[260])))
	tA = Fn5778(m, IM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tA
	e6 = 210
	if tA == iG {
		goto cE
	}
	IN = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[97])))
	bc = Fn5778(m, IO)
	a = m.M
	if bc == 0 {
		goto cE
	}
	IP = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	IQ = m.G27
	if IP == IQ {
		goto gX
	}
	bv = bc
	e7 = -2147483648
	di = 0
	e8 = a2
aF:
	tF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = tF
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = di
	IR = Fn5779(m, bv, e8, e7, tF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = IR
	Fn5764(m, di)
	a = m.M
	tG = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < tG {
		goto cF
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = tH
	if tH != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cF:
	IS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if IS != 0 {
		goto gY
	}
	kq = 0
	kr = e6
cG:
	fN = 0
	xn = fN
	xo = kq
	xp = fN
	xq = kr
	xr = fN
	xs = fN
gZ:
	af = xn
	ag = j
	ah = k
	ai = d
	aj = xo
	ak = xp
	al = xq
	am = xr
	an = xs
	ao = f
	ap = n
	aq = e
	ar = g
	as = 0
	at = o
	au = c
	av = i
	aw = h
	goto b
gU:
	tt = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < tt {
		goto cH
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = tu
	if tu != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	n = b9
	o = iE
	goto gR
cE:
	fO = 0
	xn = iG
	xo = fO
	xp = fO
	xq = e6
	xr = fO
	xs = fO
	goto gZ
gV:
	tx = 0
	ty = m.Env.PyObject_IsTrue(m, l6)
	a = m.M
	if tx <= ty {
		tz = ty
		goto gW
	}
	kq = tx
	kr = 209
	goto cG
g0:
	un = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = un
	Jo = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[210])))
	do = Fn5778(m, Jp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = do
	if do == un {
		goto cI
	}
	Jq = *(*int32)(unsafe.Add(a, uint32(do)+4))
	Jr = m.G27
	if Jq != Jr {
		fj = -2147483647
		fk = tp
		goto aG
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(do)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(do)+8))
	uo = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < uo {
		goto g1
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = uo + 1
g1:
	up = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < up {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = up + 1
g2:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = i8
	ja = 2
	jb = b + 112
	uq = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < uq {
		fj = ja
		fk = jb
		goto aG
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = ur
	if ur != 0 {
		fj = ja
		fk = jb
		goto aG
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
	fj = ja
	fk = jb
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	Js = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Js
	Jt = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dp
	if dp == 0 {
		goto cI
	}
	us = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < us {
		ut = dp
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = us + 1
	Ju = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ut = Ju
g3:
	Jv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fl = m.Env.PyObject_Vectorcall(m, Jv, fk, fj, ut)
	a = m.M
	Jw = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5764(m, Jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jc = *(*int32)(unsafe.Add(a, uint32(b)+160))
	uu = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < uu {
		goto cJ
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = uv
	if uv != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
cJ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	jd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	uw = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < uw {
		goto cK
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = ux
	if ux != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if fl != 0 {
		goto g4
	}
cI:
	je = 0
	af = V
	ag = j
	ah = k
	ai = d
	aj = je
	ak = je
	al = 217
	am = ui
	an = je
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
cL:
	i6 = 0
	af = i6
	ag = j
	ah = k
	ai = d
	aj = i6
	ak = uj
	al = uk
	am = ul
	an = i6
	ao = f
	ap = n
	aq = e
	ar = g
	as = um
	at = o
	au = c
	av = i
	aw = h
	goto b
u:
	uj = fg
	uk = fh
	ul = 0
	um = fi
	goto cL
t:
	I3 = m.G1
	I4 = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[304])))
	I5 = m.G5
	a3 = Fn5901(m, c, I4, I5)
	a = m.M
	if a3 != 0 {
		goto g5
	}
	kq = 0
	kr = 211
	goto cG
gX:
	dg = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	tB = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < tB {
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = tB + 1
g6:
	tC = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < tC {
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = tC + 1
g7:
	iH = 1
	iI = b + 112
	tD = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < tD {
		bv = dg
		e7 = iH
		di = dh
		e8 = iI
		goto aF
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = tE
	if tE != 0 {
		bv = dg
		e7 = iH
		di = dh
		e8 = iI
		goto aF
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	bv = dg
	e7 = iH
	di = dh
	e8 = iI
	goto aF
gY:
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	IT = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	IU = m.G27
	if IT != IU {
		e9 = -2147483647
		fa = a2
		goto aH
	}
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(iJ)+8))
	tI = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < tI {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(iK))) = tI + 1
g8:
	tJ = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < tJ {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(iL))) = tJ + 1
g9:
	iM = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iL
	iN = 2
	iO = b + 112
	tK = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < tK {
		e9 = iN
		fa = iO
		goto aH
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = tL
	if tL != 0 {
		e9 = iN
		fa = iO
		goto aH
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
	e9 = iN
	fa = iO
aH:
	IV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = IV
	IW = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = IW
	IX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	tM = 0
	bw = Fn5779(m, IX, fa, e9, tM)
	a = m.M
	IY = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5764(m, IY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = tM
	iP = *(*int32)(unsafe.Add(a, uint32(b)+160))
	tN = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < tN {
		goto cM
	}
	tO = tN + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = tO
	if tO != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	iQ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	tP = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < tP {
		goto cN
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = tQ
	if tQ != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
cN:
	tR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tR
	if bw == 0 {
		fg = 0
		fh = e6
		fi = tR
		goto u
	}
	IZ = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[304])))
	I0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	tT = *(*int32)(unsafe.Add(a, uint32(I0)+76))
	if tT == 0 {
		goto ha
	}
	I1 = m.T0[tT].(func(*base.Module, int32, int32, int32) int32)(m, c, tS, bw)
	a = m.M
	tU = I1
hb:
	tV = 0
	if tV <= tU {
		goto hc
	}
	uj = 0
	uk = e6
	ul = bw
	um = tV
	goto cL
ha:
	I2 = m.Env.PyObject_SetAttr(m, c, tS, bw)
	a = m.M
	tU = I2
	goto hb
hc:
	tW = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < tW {
		goto t
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = tX
	if tX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	goto t
g5:
	I6 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	I7 = int32(*(*uint8)(unsafe.Add(a, uint32(I6)+87)))
	if I7&32 != 0 {
		goto hd
	}
	p = a3
aI:
	dl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dl
	Jf = m.G1
	Jg = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[91])))
	dm = Fn5778(m, Jg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	iY = 215
	if dm == dl {
		fg = dl
		fh = iY
		fi = p
		goto u
	}
	Jh = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	Ji = m.G27
	if Jh != Ji {
		fe = -2147483648
		ff = a2
		goto aJ
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(dm)+8))
	t8 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < t8 {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(iZ))) = t8 + 1
he:
	t9 = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < t9 {
		goto hf
	}
	*(*int32)(unsafe.Add(a, uint32(i0))) = t9 + 1
hf:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i0
	i2 = 1
	i3 = b + 112
	ua = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < ua {
		fe = i2
		ff = i3
		goto aJ
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = ub
	if ub != 0 {
		fe = i2
		ff = i3
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
	fe = i2
	ff = i3
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = p
	Jj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Jj
	Jk = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dn
	if dn == 0 {
		fg = dl
		fh = iY
		fi = p
		goto u
	}
	uc = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < uc {
		ud = dn
		goto hg
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = uc + 1
	Jl = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ud = Jl
hg:
	Jm = *(*int32)(unsafe.Add(a, uint32(b)+168))
	V = m.Env.PyObject_Vectorcall(m, Jm, ff, fe, ud)
	a = m.M
	Jn = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn5764(m, Jn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	ue = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < ue {
		goto cO
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = uf
	if uf != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	i5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ug = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < ug {
		goto cP
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = uh
	if uh != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
cP:
	ui = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ui
	if V != 0 {
		goto g0
	}
	fg = dl
	fh = iY
	fi = p
	goto u
hd:
	tY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = tY
	I8 = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[262])))
	dj = Fn5778(m, I9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dj
	tZ = 213
	if dj == 0 {
		dk = 0
		bF = dk
		bG = j
		bH = k
		bI = tY
		bJ = d
		bK = dk
		bL = dk
		bM = tZ
		bN = dk
		bO = dk
		bP = f
		bQ = n
		bR = e
		bS = g
		bT = a3
		bU = o
		bV = c
		bW = i
		bX = h
		goto f
	}
	Ja = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	Jb = m.G27
	if Ja != Jb {
		fb = -2147483647
		fc = a2
		goto aK
	}
	iR = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(dj)+8))
	t0 = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < t0 {
		goto hh
	}
	*(*int32)(unsafe.Add(a, uint32(iR))) = t0 + 1
hh:
	t1 = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < t1 {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(iS))) = t1 + 1
hi:
	iT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = iS
	iU = 2
	iV = b + 112
	t2 = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < t2 {
		fb = iU
		fc = iV
		goto aK
	}
	t3 = t2 + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = t3
	if t3 != 0 {
		fb = iU
		fc = iV
		goto aK
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
	fb = iU
	fc = iV
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	Jc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Jc
	iW = 0
	Jd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fd = Fn5779(m, Jd, fc, fb, iW)
	a = m.M
	Je = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5764(m, Je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	t4 = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < t4 {
		goto cQ
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = t5
	if t5 != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	if fd == 0 {
		ca = 0
		mL = ca
		mM = j
		mN = k
		mO = ca
		mP = d
		mQ = ca
		mR = ca
		mS = tZ
		mT = ca
		mU = ca
		mV = f
		mW = n
		mX = e
		mY = g
		mZ = a3
		m0 = o
		m1 = iW
		m2 = c
		m3 = i
		m4 = h
		goto ag
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < t6 {
		p = fd
		goto aI
	}
	t7 = t6 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = t7
	if t7 != 0 {
		p = fd
		goto aI
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	p = fd
	goto aI
g4:
	uy = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < uy {
		goto cR
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = uz
	if uz != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
cR:
	Jx = m.G1
	uA = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[281])))
	Jy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	uB = *(*int32)(unsafe.Add(a, uint32(Jy)+72))
	if uB == 0 {
		goto hj
	}
	Jz = m.T0[uB].(func(*base.Module, int32, int32) int32)(m, c, uA)
	a = m.M
	aD = Jz
hk:
	uC = 221
	if aD != 0 {
		goto hl
	}
	fm = 0
	af = V
	ag = j
	ah = k
	ai = d
	aj = fm
	ak = fm
	al = uC
	am = fm
	an = fm
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
hj:
	JA = m.Env.PyObject_GetAttr(m, c, uA)
	a = m.M
	aD = JA
	goto hk
hl:
	JB = m.G22
	if aD == JB {
		goto cS
	}
	JC = m.G21
	if aD == JC {
		goto cS
	}
	JD = m.G5
	if aD != JD {
		goto hm
	}
cS:
	JE = m.G22
	uF = base.B2i32(aD == JE)
hn:
	uG = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < uG {
		goto cT
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = uH
	if uH != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cT:
	if uF != 0 {
		goto ho
	}
	Z = 0
v:
	Kp = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[306])))
	Kq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vo = *(*int32)(unsafe.Add(a, uint32(Kq)+72))
	if vo == 0 {
		goto hp
	}
	Kr = m.T0[vo].(func(*base.Module, int32, int32) int32)(m, c, vn)
	a = m.M
	jC = Kr
hq:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jC
	jD = 0
	vp = 239
	if jC == jD {
		a7 = jD
		a8 = vp
		goto e
	}
	Kt = m.G1
	vq = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[306])))
	Ku = *(*int32)(unsafe.Add(a, uint32(k)+4))
	vr = *(*int32)(unsafe.Add(a, uint32(Ku)+72))
	if vr == 0 {
		goto hr
	}
	Kv = m.T0[vr].(func(*base.Module, int32, int32) int32)(m, k, vq)
	a = m.M
	fw = Kv
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fw
	if fw == 0 {
		a7 = jD
		a8 = vp
		goto e
	}
	fx = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vs = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < vs {
		goto cU
	}
	vt = vs + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = vt
	if vt != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vu = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < vu {
		goto cV
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = vv
	if vv != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if fx != fw {
		goto ht
	}
	vw = m.G5
	vx = *(*int32)(unsafe.Add(a, uint32(vw)))
	if 1073741823 < vx {
		a4 = vw
		goto aL
	}
	vy = m.G5
	*(*int32)(unsafe.Add(a, uint32(vy))) = vx + 1
	a4 = vy
aL:
	KA = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[307])))
	KB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vB = *(*int32)(unsafe.Add(a, uint32(KB)+76))
	if vB == 0 {
		goto hu
	}
	KC = m.T0[vB].(func(*base.Module, int32, int32, int32) int32)(m, c, vA, a4)
	a = m.M
	vC = KC
hv:
	vD = 0
	if vD <= vC {
		goto hw
	}
	af = V
	ag = j
	ah = k
	ai = d
	aj = vD
	ak = 0
	al = 238
	am = a4
	an = Z
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
aM:
	xm = 0
	bF = V
	bG = j
	bH = k
	bI = km
	bJ = d
	bK = xm
	bL = kn
	bM = ko
	bN = kp
	bO = xm
	bP = f
	bQ = n
	bR = e
	bS = g
	bT = p
	bU = o
	bV = c
	bW = i
	bX = h
	goto f
hm:
	uD = 0
	uE = m.Env.PyObject_IsTrue(m, aD)
	a = m.M
	if uD <= uE {
		uF = uE
		goto hn
	}
	km = uD
	kn = 0
	ko = uC
	kp = aD
	goto aM
cW:
	km = xj
	kn = xk
	ko = xl
	kp = 0
	goto aM
g:
	xj = bz
	xk = 0
	xl = bA
	goto cW
w:
	xj = fM
	xk = aP
	xl = dr
	goto cW
ho:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jf
	JF = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[192])))
	dq = Fn5778(m, JG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dq
	uI = 222
	if dq == jf {
		bz = jf
		bA = uI
		goto g
	}
	JH = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	JI = m.G27
	if JH != JI {
		fn = -2147483646
		fo = a2
		goto aN
	}
	jg = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(dq)+8))
	uJ = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < uJ {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = uJ + 1
hx:
	uK = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < uK {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = uK + 1
hy:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jh
	jj = 3
	jk = b + 112
	uL = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < uL {
		fn = jj
		fo = jk
		goto aN
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = uM
	if uM != 0 {
		fn = jj
		fo = jk
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
	fn = jj
	fo = jk
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l4
	JJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = JJ
	fp = 0
	JK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	jl = Fn5779(m, JK, fo, fn, fp)
	a = m.M
	JL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5764(m, JL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fp
	jm = *(*int32)(unsafe.Add(a, uint32(b)+160))
	uN = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < uN {
		goto cX
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = uO
	if uO != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
cX:
	uP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = uP
	if jl == uP {
		bz = fp
		bA = uI
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = jl
	JM = m.G5
	if jl == JM {
		goto hz
	}
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fq
	dr = 226
	JN = m.G1
	JO = *(*int32)(unsafe.Add(a, uint32(JN)+uint32(_consts[29])))
	bd = Fn5778(m, JO)
	a = m.M
	if bd == fq {
		bz = fq
		bA = dr
		goto g
	}
	JP = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	JQ = m.G27
	if JP == JQ {
		goto hA
	}
	bx = bd
	fr = -2147483647
	fs = a2
aO:
	JR = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = JR
	JS = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = JS
	ft = 0
	JT = Fn5779(m, bx, fs, fr, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = JT
	JU = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5764(m, JU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ft
	uU = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < uU {
		goto cY
	}
	uV = uU + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = uV
	if uV != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cY:
	JV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if JV == 0 {
		bz = ft
		bA = dr
		goto g
	}
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		bz = ft
		bA = dr
		goto g
	}
	uW = 0
	uX = m.G1
	JW = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[187])))
	JX = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[111])))
	JY = m.Env.PyDict_SetItem(m, aP, JW, JX)
	a = m.M
	if JY < uW {
		fM = uW
		goto w
	}
	uY = 0
	uZ = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[188])))
	J0 = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[34])))
	J1 = m.Env.PyDict_SetItem(m, aP, JZ, J0)
	a = m.M
	if J1 < uY {
		fM = uY
		goto w
	}
	u0 = 0
	u1 = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[123])))
	J3 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[124])))
	J4 = m.Env.PyDict_SetItem(m, aP, J2, J3)
	a = m.M
	if J4 < u0 {
		fM = u0
		goto w
	}
	jq = 0
	dt = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[308])))
	J6 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[117])))
	J7 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[1])))
	J8 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[309])))
	jr = Fn5783(m, dt+817568, jq, J5, l, J6, J7, J8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jr
	if jr == jq {
		fM = jq
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(jr)+76)) = aP
	du = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < du {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = du + 1
	if du == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = du
	if du != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aP:
	js = *(*int32)(unsafe.Add(a, uint32(b)+164))
	J9 = *(*int32)(unsafe.Add(a, uint32(js)+4))
	Ka = m.G27
	if J9 != Ka {
		fu = -2147483647
		fv = a2
		goto aQ
	}
	jt = *(*int32)(unsafe.Add(a, uint32(js)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(js)+8))
	u2 = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < u2 {
		goto hB
	}
	*(*int32)(unsafe.Add(a, uint32(jt))) = u2 + 1
hB:
	u3 = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < u3 {
		goto hC
	}
	*(*int32)(unsafe.Add(a, uint32(ju))) = u3 + 1
hC:
	jv = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ju
	jw = 2
	jx = b + 112
	u4 = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < u4 {
		fu = jw
		fv = jx
		goto aQ
	}
	u5 = u4 + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = u5
	if u5 != 0 {
		fu = jw
		fv = jx
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
	fu = jw
	fv = jx
aQ:
	Kb = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Kb
	Kc = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Kc
	Kd = *(*int32)(unsafe.Add(a, uint32(b)+164))
	u6 = 0
	dv = Fn5779(m, Kd, fv, fu, u6)
	a = m.M
	Ke = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn5764(m, Ke)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = u6
	jy = *(*int32)(unsafe.Add(a, uint32(b)+168))
	u7 = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < u7 {
		goto cZ
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = u8
	if u8 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
cZ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	u9 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < u9 {
		goto c0
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = va
	if va != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
c0:
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jA
	if dv == jA {
		bz = jA
		bA = dr
		goto g
	}
	Kf = m.G1
	vb = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[306])))
	Kg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vc = *(*int32)(unsafe.Add(a, uint32(Kg)+76))
	if vc == 0 {
		goto hD
	}
	Kh = m.T0[vc].(func(*base.Module, int32, int32, int32) int32)(m, c, vb, dv)
	a = m.M
	vd = Kh
hE:
	ve = 0
	if ve <= vd {
		Z = dv
		goto v
	}
	vf = 0
	af = V
	ag = j
	ah = k
	ai = d
	aj = ve
	ak = vf
	al = 234
	am = vf
	an = dv
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
hz:
	vg = 236
	Kj = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[189])))
	by = Fn5778(m, Kk)
	a = m.M
	if by == 0 {
		bz = fp
		bA = vg
		goto g
	}
	Kl = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[306])))
	Km = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vi = *(*int32)(unsafe.Add(a, uint32(Km)+76))
	if vi == 0 {
		goto hF
	}
	Kn = m.T0[vi].(func(*base.Module, int32, int32, int32) int32)(m, c, vh, by)
	a = m.M
	vj = Kn
hG:
	vk = 0
	if vk <= vj {
		goto hH
	}
	km = vk
	kn = 0
	ko = vg
	kp = by
	goto aM
hA:
	jn = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jn
	ds = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	uQ = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < uQ {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(jn))) = uQ + 1
hI:
	uR = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < uR {
		goto hJ
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = uR + 1
hJ:
	jo = 2
	jp = b + 112
	uS = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < uS {
		bx = ds
		fr = jo
		fs = jp
		goto aO
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = uT
	if uT != 0 {
		bx = ds
		fr = jo
		fs = jp
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	bx = ds
	fr = jo
	fs = jp
	goto aO
hD:
	Ki = m.Env.PyObject_SetAttr(m, c, vb, dv)
	a = m.M
	vd = Ki
	goto hE
hF:
	Ko = m.Env.PyObject_SetAttr(m, c, vh, by)
	a = m.M
	vj = Ko
	goto hG
hH:
	jB = 0
	vl = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < vl {
		Z = jB
		goto v
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = vm
	if vm != 0 {
		Z = jB
		goto v
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	Z = jB
	goto v
hp:
	Ks = m.Env.PyObject_GetAttr(m, c, vn)
	a = m.M
	jC = Ks
	goto hq
e:
	kl = 0
	bF = V
	bG = j
	bH = k
	bI = a7
	bJ = d
	bK = kl
	bL = kl
	bM = a8
	bN = kl
	bO = Z
	bP = f
	bQ = n
	bR = e
	bS = g
	bT = p
	bU = o
	bV = c
	bW = i
	bX = h
	goto f
hr:
	Kw = m.Env.PyObject_GetAttr(m, k, vq)
	a = m.M
	fw = Kw
	goto hs
ht:
	Kx = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[306])))
	vz = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < vz {
		a4 = jF
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(jF))) = vz + 1
	Ky = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[306])))
	a4 = Kz
	goto aL
hu:
	KD = m.Env.PyObject_SetAttr(m, c, vA, a4)
	a = m.M
	vC = KD
	goto hv
hw:
	vE = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < vE {
		goto c1
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = vF
	if vF != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
c1:
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 != 0 {
		goto hK
	}
	dB = 0
	dC = 244
x:
	ki = dB
	kj = 0
	kk = dC
c2:
	Fn5764(m, kj)
	a = m.M
	Fn5764(m, ki)
	a = m.M
	af = V
	ag = j
	ah = k
	ai = d
	aj = 0
	ak = 0
	al = kk
	am = a5
	an = Z
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
hK:
	vG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = vG
	KE = m.G1
	vH = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[292])))
	KF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	vI = *(*int32)(unsafe.Add(a, uint32(KF)+72))
	if vI == vG {
		goto hL
	}
	KG = m.T0[vI].(func(*base.Module, int32, int32) int32)(m, c, vH)
	a = m.M
	cb = KG
hM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cb
	jG = 0
	cc = 245
	if cb == jG {
		dB = jG
		dC = cc
		goto x
	}
	KI = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[310])))
	KJ = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	vK = *(*int32)(unsafe.Add(a, uint32(KJ)+72))
	if vK == 0 {
		goto hN
	}
	KK = m.T0[vK].(func(*base.Module, int32, int32) int32)(m, cb, vJ)
	a = m.M
	jH = KK
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jH
	if jH == 0 {
		dB = jG
		dC = cc
		goto x
	}
	jI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	vL = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < vL {
		goto c3
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = vM
	if vM != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
c3:
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jJ
	KM = m.G5
	vN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if KM != vN {
		goto hP
	}
	vO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = vO + 19817
	KN = m.G4
	KO = *(*int32)(unsafe.Add(a, uint32(KN)))
	KP = m.Env.PyErr_Format(m, KO, vO+122409, b+32)
	a = m.M
	dB = jJ
	dC = cc
	goto x
hL:
	KH = m.Env.PyObject_GetAttr(m, c, vH)
	a = m.M
	cb = KH
	goto hM
hN:
	KL = m.Env.PyObject_GetAttr(m, cb, vJ)
	a = m.M
	jH = KL
	goto hO
hP:
	vP = 0
	KQ = m.G1
	KR = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[302])))
	vQ = Fn5905(m, vN, vP, KR, b+156, b+108)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = vQ
	if vQ == vP {
		dB = jJ
		dC = cc
		goto x
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)+160))
	vR = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < vR {
		goto c4
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = vS
	if vS != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
c4:
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fy
	KS = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5764(m, KS)
	a = m.M
	vT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = vT
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fy
	KT = *(*int32)(unsafe.Add(a, uint32(b)+108))
	vU = vT
	fz = fy
	fA = fy
hQ:
	KU = *(*int32)(unsafe.Add(a, uint32(b)+156))
	KV = Fn5906(m, vU, KU, b+96, b+164, b+160, KT)
	a = m.M
	switch KV + 1 {
	case 0:
		ki = fz
		kj = fA
		kk = cc
		goto c2
	case 1:
		goto hR
	default:
	}
	jL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5764(m, fA)
	a = m.M
	jM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jM
	dw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn5764(m, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jM
	KW = m.G1
	vV = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[311])))
	KX = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	vW = *(*int32)(unsafe.Add(a, uint32(KX)+72))
	if vW == jM {
		goto hS
	}
	KY = m.T0[vW].(func(*base.Module, int32, int32) int32)(m, dw, vV)
	a = m.M
	fB = KY
hT:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fB
	if fB == 0 {
		goto c5
	}
	K0 = m.Env.PyDict_SetItem(m, a5, jL, fB)
	a = m.M
	if K0 != 0 {
		goto c5
	}
	jN = *(*int32)(unsafe.Add(a, uint32(b)+160))
	vX = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < vX {
		goto c6
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = vY
	if vY != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	K1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vU = K1
	fz = dw
	fA = jL
	goto hQ
c5:
	ki = dw
	kj = jL
	kk = cc
	goto c2
hR:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+168))
	vZ = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < vZ {
		goto c7
	}
	v0 = vZ + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = v0
	if v0 != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
c7:
	v1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = v1
	Fn5764(m, fA)
	a = m.M
	Fn5764(m, fz)
	a = m.M
	K2 = m.G1
	v2 = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[312])))
	K3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(K3)+76))
	if v3 == v1 {
		goto hU
	}
	K4 = m.T0[v3].(func(*base.Module, int32, int32, int32) int32)(m, c, v2, a5)
	a = m.M
	v4 = K4
hV:
	v5 = 0
	if v5 <= v4 {
		goto hW
	}
	af = V
	ag = j
	ah = k
	ai = d
	aj = v5
	ak = 0
	al = 244
	am = a5
	an = Z
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
hS:
	KZ = m.Env.PyObject_GetAttr(m, dw, vV)
	a = m.M
	fB = KZ
	goto hT
hU:
	K5 = m.Env.PyObject_SetAttr(m, c, v2, a5)
	a = m.M
	v4 = K5
	goto hV
hW:
	v6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < v6 {
		goto c8
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = v7
	if v7 != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
c8:
	K6 = m.G1
	v8 = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[313])))
	K7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v9 = *(*int32)(unsafe.Add(a, uint32(K7)+72))
	if v9 == 0 {
		goto hX
	}
	K8 = m.T0[v9].(func(*base.Module, int32, int32) int32)(m, d, v8)
	a = m.M
	aE = K8
hY:
	jP = 0
	wa = 248
	if aE == jP {
		a7 = jP
		a8 = wa
		goto e
	}
	La = m.G22
	if aE == La {
		goto c9
	}
	Lb = m.G21
	if aE == Lb {
		goto c9
	}
	Lc = m.G5
	if aE != Lc {
		goto hZ
	}
c9:
	Ld = m.G22
	wd = base.B2i32(aE == Ld)
h0:
	we = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < we {
		goto da
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = wf
	if wf != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
da:
	if wd == 0 {
		goto h1
	}
	jQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jQ
	Le = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[88])))
	dx = Fn5778(m, Lf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dx
	if dx == jQ {
		xc = jQ
		goto db
	}
	Lg = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	Lh = m.G27
	if Lg != Lh {
		fC = -2147483647
		fD = a2
		goto aR
	}
	jR = *(*int32)(unsafe.Add(a, uint32(dx)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	wg = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < wg {
		goto h2
	}
	*(*int32)(unsafe.Add(a, uint32(jR))) = wg + 1
h2:
	wh = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < wh {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(jS))) = wh + 1
h3:
	jT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jS
	jU = 2
	jV = b + 112
	wi = *(*int32)(unsafe.Add(a, uint32(jT)))
	if 1073741823 < wi {
		fC = jU
		fD = jV
		goto aR
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(jT))) = wj
	if wj != 0 {
		fC = jU
		fD = jV
		goto aR
	}
	m.Env.X_Py_Dealloc(m, jT)
	a = m.M
	fC = jU
	fD = jV
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	Li = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Li
	jW = 0
	Lj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fE = Fn5779(m, Lj, fD, fC, jW)
	a = m.M
	Lk = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5764(m, Lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	wk = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < wk {
		goto dc
	}
	wl = wk + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = wl
	if wl != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
dc:
	wm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = wm
	if fE == wm {
		xc = jW
		goto db
	}
	wn = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < wn {
		goto y
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = wo
	if wo == 0 {
		wC = fE
		goto dd
	}
y:
	Lv = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[314])))
	Lw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	wE = *(*int32)(unsafe.Add(a, uint32(Lw)+72))
	if wE == 0 {
		goto h4
	}
	Lx = m.T0[wE].(func(*base.Module, int32, int32) int32)(m, d, wD)
	a = m.M
	aF = Lx
h5:
	j6 = 261
	if aF == 0 {
		a7 = jP
		a8 = j6
		goto e
	}
	Lz = m.G22
	if aF == Lz {
		goto de
	}
	LA = m.G21
	if aF == LA {
		goto de
	}
	LB = m.G5
	if aF != LB {
		goto h6
	}
de:
	LC = m.G22
	wI = base.B2i32(aF == LC)
h7:
	wJ = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < wJ {
		goto df
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = wK
	if wK != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
df:
	if wI == 0 {
		goto z
	}
	wL = 0
	LD = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[315])))
	wM = m.Env.PySequence_Contains(m, l4, LE)
	a = m.M
	if wM < wL {
		a7 = wL
		a8 = j6
		goto e
	}
	if wM != 0 {
		goto z
	}
	j7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j7
	LF = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[202])))
	dA = Fn5778(m, LG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dA
	wN = 262
	if dA == j7 {
		a7 = j7
		a8 = wN
		goto e
	}
	LH = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	LI = m.G27
	if LH != LI {
		fI = -2147483646
		fJ = a2
		goto aS
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	wO = *(*int32)(unsafe.Add(a, uint32(j8)))
	if 1073741823 < wO {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(j8))) = wO + 1
h8:
	wP = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < wP {
		goto h9
	}
	*(*int32)(unsafe.Add(a, uint32(j9))) = wP + 1
h9:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j9
	kb = 3
	kc = b + 112
	wQ = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < wQ {
		fI = kb
		fJ = kc
		goto aS
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = wR
	if wR != 0 {
		fI = kb
		fJ = kc
		goto aS
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
	fI = kb
	fJ = kc
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	LJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = LJ
	kd = 0
	LK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fK = Fn5779(m, LK, fJ, fI, kd)
	a = m.M
	LL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5764(m, LL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kd
	ke = *(*int32)(unsafe.Add(a, uint32(b)+164))
	wS = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < wS {
		goto dg
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = wT
	if wT != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
dg:
	wU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = wU
	if fK == wU {
		a7 = kd
		a8 = wN
		goto e
	}
	wV = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < wV {
		goto z
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = wW
	if wW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
z:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	LM = m.G1
	LN = *(*int32)(unsafe.Add(a, uint32(LM)+uint32(_consts[274])))
	be = Fn5779(m, LN, b+116, -2147483646, a6)
	a = m.M
	LO = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5764(m, LO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a6
	fL = 267
	if be == a6 {
		a7 = a6
		a8 = fL
		goto e
	}
	LP = m.G1
	wX = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[316])))
	LQ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	wY = *(*int32)(unsafe.Add(a, uint32(LQ)+72))
	if wY == 0 {
		goto ia
	}
	LR = m.T0[wY].(func(*base.Module, int32, int32) int32)(m, be, wX)
	a = m.M
	kf = LR
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kf
	if kf != 0 {
		goto ic
	}
	wZ = 0
	bF = V
	bG = j
	bH = k
	bI = a6
	bJ = d
	bK = wZ
	bL = wZ
	bM = fL
	bN = be
	bO = Z
	bP = f
	bQ = n
	bR = e
	bS = g
	bT = p
	bU = o
	bV = c
	bW = i
	bX = h
	goto f
hX:
	K9 = m.Env.PyObject_GetAttr(m, d, v8)
	a = m.M
	aE = K9
	goto hY
dh:
	xi = 0
	mL = V
	mM = j
	mN = k
	mO = xi
	mP = d
	mQ = xi
	mR = xe
	mS = xf
	mT = xg
	mU = Z
	mV = f
	mW = n
	mX = e
	mY = g
	mZ = p
	m0 = o
	m1 = xh
	m2 = c
	m3 = i
	m4 = h
	goto ag
hZ:
	wb = 0
	wc = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	if wb <= wc {
		wd = wc
		goto h0
	}
	xe = 0
	xf = wa
	xg = aE
	xh = wb
	goto dh
db:
	xd = 0
	xe = xd
	xf = 249
	xg = xd
	xh = xc
	goto dh
dd:
	m.Env.X_Py_Dealloc(m, wC)
	a = m.M
	goto y
h1:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jY
	Ll = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[217])))
	dy = Fn5778(m, Lm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dy
	if dy == jY {
		goto di
	}
	Ln = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	Lo = m.G27
	if Ln != Lo {
		fF = -2147483645
		fG = tp
		goto aT
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(dy)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	wp = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < wp {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(jZ))) = wp + 1
id:
	wq = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < wq {
		goto ie
	}
	*(*int32)(unsafe.Add(a, uint32(j0))) = wq + 1
ie:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j0
	j2 = 4
	j3 = b + 112
	wr = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < wr {
		fF = j2
		fG = j3
		goto aT
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(j1))) = ws
	if ws != 0 {
		fF = j2
		fG = j3
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j1)
	a = m.M
	fF = j2
	fG = j3
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l7
	Lp = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Lp
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	Lq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Lq
	Lr = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dz
	if dz == 0 {
		goto di
	}
	wt = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < wt {
		wu = dz
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = wt + 1
	Ls = *(*int32)(unsafe.Add(a, uint32(b)+164))
	wu = Ls
ig:
	Lt = *(*int32)(unsafe.Add(a, uint32(b)+168))
	fH = m.Env.PyObject_Vectorcall(m, Lt, fG, fF, wu)
	a = m.M
	Lu = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Fn5764(m, Lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	wv = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < wv {
		goto dj
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = ww
	if ww != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	wx = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < wx {
		goto dk
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = wy
	if wy != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if fH != 0 {
		goto ih
	}
di:
	wz = 0
	af = V
	ag = j
	ah = k
	ai = d
	aj = wz
	ak = jY
	al = 253
	am = wz
	an = Z
	ao = f
	ap = n
	aq = e
	ar = g
	as = p
	at = o
	au = c
	av = i
	aw = h
	goto b
ih:
	wA = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < wA {
		goto y
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = wB
	if wB != 0 {
		goto y
	}
	wC = fH
	goto dd
h4:
	Ly = m.Env.PyObject_GetAttr(m, d, wD)
	a = m.M
	aF = Ly
	goto h5
h6:
	wF = 0
	wG = m.Env.PyObject_IsTrue(m, aF)
	a = m.M
	if wF <= wG {
		wI = wG
		goto h7
	}
	wH = 0
	bF = V
	bG = j
	bH = k
	bI = wF
	bJ = d
	bK = wH
	bL = wH
	bM = j6
	bN = aF
	bO = Z
	bP = f
	bQ = n
	bR = e
	bS = g
	bT = p
	bU = o
	bV = c
	bW = i
	bX = h
	goto f
ia:
	LS = m.Env.PyObject_GetAttr(m, be, wX)
	a = m.M
	kf = LS
	goto ib
ic:
	w0 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < w0 {
		goto dl
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = w1
	if w1 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
dl:
	cd = m.Env.PyDict_Copy(m, l8)
	a = m.M
	if cd == 0 {
		a7 = a6
		a8 = fL
		goto e
	}
	LT = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	LV = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[4])))
	w2 = Fn5822(m, LU, LV, cd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = w2
	if w2 == 0 {
		w3 = 0
		bF = V
		bG = j
		bH = k
		bI = a6
		bJ = d
		bK = w3
		bL = w3
		bM = fL
		bN = cd
		bO = Z
		bP = f
		bQ = n
		bR = e
		bS = g
		bT = p
		bU = o
		bV = c
		bW = i
		bX = h
		goto f
	}
	kg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	w4 = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < w4 {
		goto dm
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = w5
	if w5 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	w6 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < w6 {
		goto dn
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = w7
	if w7 != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
dn:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+168))
	w8 = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < w8 {
		goto do
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = w9
	if w9 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
do:
	xa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xa
	xb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < xb {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = xb + 1
ii:
	ce = 0
	Ci = V
	dW = j
	dX = k
	Cj = c
	Ck = ce
	dY = d
	dZ = ce
	Cl = xa
	Cm = l
	Cn = Z
	d0 = f
	Co = n
	d1 = e
	d2 = g
	Cp = p
	Cq = o
	Cr = ce
	Cs = ce
	d3 = ce
	d4 = ce
	d5 = c
	d6 = i
	d7 = h
	goto d4
dp:
	lI = 0
	Av = lI
	Aw = Ar
	Ax = As
	Ay = At
	Az = Au
	AA = lI
	AB = lI
	goto gt
aC:
	Aq = 0
	Ar = lG
	As = Aq
	At = lH
	Au = Aq
	goto dp
aU:
	dR = 0
	v = lz
	w = j
	x = k
	y = dR
	z = d
	A = fT
	B = lA
	C = l
	q = lB
	D = lC
	r = lD
	E = lE
	F = f
	G = dR
	H = e
	I = g
	J = lF
	K = dR
	L = dR
	N = dR
	O = aG
	P = ab
	Q = c
	R = i
	S = h
	goto a
aV:
	dQ = 0
	lz = lx
	lA = dQ
	lB = dQ
	lC = ly
	lD = dQ
	lE = dQ
	lF = dQ
	goto aU
dq:
	bk = 0
	v = bk
	w = j
	x = k
	y = bk
	z = d
	A = bk
	B = Am
	C = l
	q = An
	D = Ao
	r = Ap
	E = bk
	F = f
	G = bk
	H = e
	I = g
	J = bk
	K = bk
	L = bk
	N = t
	O = aG
	P = ab
	Q = c
	R = i
	S = h
	goto a
m:
	Fn5764(m, dO)
	a = m.M
	Am = 0
	An = cf
	Ao = 179
	Ap = dP
	goto dq
dr:
	lw = 0
	v = Ac
	w = j
	x = k
	y = Ad
	z = d
	A = Ae
	B = Af
	C = l
	q = Ag
	D = Ah
	r = Ai
	E = Aj
	F = f
	G = lw
	H = e
	I = g
	J = lw
	K = lw
	L = Ak
	N = Al
	O = aG
	P = ab
	Q = c
	R = i
	S = h
	goto a
aW:
	Ab = 0
	Ac = lo
	Ad = lp
	Ae = lq
	Af = Ab
	Ag = lr
	Ah = ls
	Ai = lt
	Aj = Ab
	Ak = lu
	Al = lv
	goto dr
ds:
	Aa = 0
	lo = z4
	lp = z5
	lq = z6
	lr = Aa
	ls = z7
	lt = Aa
	lu = z8
	lv = z9
	goto aW
A:
	gg = 0
	Ac = gg
	Ad = ga
	Ae = gb
	Af = gc
	Ag = gg
	Ah = gd
	Ai = gg
	Aj = gg
	Ak = ge
	Al = gf
	goto dr
n:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ch
	Og = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Og
	Oh = m.G10
	Oi = *(*int32)(unsafe.Add(a, uint32(Oh)))
	dN = Fn5779(m, Oi, b+92, -2147483647, ch)
	a = m.M
	Oj = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn5764(m, Oj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ch
	f9 = 194
	if dN == ch {
		z4 = ch
		z5 = bg
		z6 = bh
		z7 = f9
		z8 = bi
		z9 = bj
		goto ds
	}
	ci = 0
	Fn5821(m, dN, ci, ci, ci)
	a = m.M
	z2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < z2 {
		ga = bg
		gb = bh
		gc = ci
		gd = f9
		ge = bi
		gf = bj
		goto A
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = z3
	if z3 != 0 {
		ga = bg
		gb = bh
		gc = ci
		gd = f9
		ge = bi
		gf = bj
		goto A
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
	ga = bg
	gb = bh
	gc = ci
	gd = f9
	ge = bi
	gf = bj
	goto A
cm:
	M3 = *(*int32)(unsafe.Add(a, uint32(l)+16))
	t = m.Env.PyNumber_Add(m, M3, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = t
	if t != 0 {
		goto ij
	}
	lG = dD
	lH = 178
	goto aC
gs:
	if xz != 0 {
		goto cm
	}
	fP = 0
	xA = m.Env.PyList_New(m, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = xA
	if xA == fP {
		kv = fP
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	xB = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < xB {
		fQ = aG
		goto ik
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = xB + 1
	LY = *(*int32)(unsafe.Add(a, uint32(b)+164))
	fQ = LY
ik:
	xC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = xC
	LZ = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	if LZ < 1 {
		xM = xC
		fS = fQ
		goto il
	}
	xD = 0
	kt = xD
	xE = fQ
	xF = xD
im:
	aQ = *(*int32)(unsafe.Add(a, uint32(xE+kt<<2+16)))
	xG = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < xG {
		xH = kt
		goto in
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = xG + 1
	L0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	xH = L0
in:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = xH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aQ
	Fn5764(m, xF)
	a = m.M
	xI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = xI
	Ma = m.G1
	xJ = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[14])))
	Mb = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	xK = *(*int32)(unsafe.Add(a, uint32(Mb)+72))
	if xK == xI {
		goto io
	}
	Mc = m.T0[xK].(func(*base.Module, int32, int32) int32)(m, aQ, xJ)
	a = m.M
	fR = Mc
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fR
	if fR == 0 {
		kv = aQ
		goto aX
	}
	Me = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Mf = Fn5907(m, Me, fR)
	a = m.M
	if Mf != 0 {
		kv = aQ
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	xL = *(*int32)(unsafe.Add(a, uint32(b)+156))
	ku = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Mg = *(*int32)(unsafe.Add(a, uint32(ku)+8))
	if xL < Mg {
		kt = xL
		xE = ku
		xF = aQ
		goto im
	}
	xM = aQ
	fS = ku
il:
	xN = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < xN {
		goto dt
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = xO
	if xO != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
dt:
	xP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = xP
	Fn5764(m, xM)
	a = m.M
	Mh = m.G1
	Mi = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[318])))
	Mj = *(*int32)(unsafe.Add(a, uint32(b)+160))
	xQ = m.Env.PyUnicode_Join(m, Mi, Mj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = xQ
	if xQ == 0 {
		lG = xP
		lH = 171
		goto aC
	}
	kw = *(*int32)(unsafe.Add(a, uint32(b)+160))
	xS = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < xS {
		goto du
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = xT
	if xT != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
du:
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = kx
	fT = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kx
	Mk = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[14])))
	Ml = *(*int32)(unsafe.Add(a, uint32(c)+4))
	xV = *(*int32)(unsafe.Add(a, uint32(Ml)+72))
	if xV == kx {
		goto iq
	}
	Mm = m.T0[xV].(func(*base.Module, int32, int32) int32)(m, c, xU)
	a = m.M
	aR = Mm
ir:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aR
	ky = 0
	kz = 173
	if aR == ky {
		lx = ky
		ly = kz
		goto aV
	}
	kA = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	Mo = m.G26
	if kA != Mo {
		goto is
	}
	xW = *(*int32)(unsafe.Add(a, uint32(aR)))
	if xW < 1073741824 {
		goto it
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aR
iu:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+164))
	xX = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < xX {
		goto dv
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = xY
	if xY != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	MB = m.G5
	if fT != MB {
		fU = fT
		goto iv
	}
	MC = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[319])))
	fU = MD
iv:
	xZ = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < xZ {
		goto iw
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = xZ + 1
iw:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fU
	ME = m.G1
	x0 = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[14])))
	MF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x1 = *(*int32)(unsafe.Add(a, uint32(MF)+72))
	if x1 == 0 {
		goto ix
	}
	MG = m.T0[x1].(func(*base.Module, int32, int32) int32)(m, c, x0)
	a = m.M
	aS = MG
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aS
	x2 = 0
	if aS != 0 {
		goto iz
	}
	lx = x2
	ly = 175
	goto aV
aX:
	Fn5764(m, kv)
	a = m.M
	xR = 0
	Ar = xR
	As = fP
	At = 171
	Au = xR
	goto dp
io:
	Md = m.Env.PyObject_GetAttr(m, aQ, xJ)
	a = m.M
	fR = Md
	goto ip
iq:
	Mn = m.Env.PyObject_GetAttr(m, c, xU)
	a = m.M
	aR = Mn
	goto ir
B:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dF
	if dF == 0 {
		lx = ky
		ly = kz
		goto aV
	}
	goto iu
is:
	Mq = m.G24
	if kA != Mq {
		goto iA
	}
	Mr = m.G24
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)+44))
	Mt = m.T0[Ms].(func(*base.Module, int32) int32)(m, aR)
	a = m.M
	dF = Mt
	goto B
it:
	*(*int32)(unsafe.Add(a, uint32(aR))) = xW + 1
	Mp = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dF = Mp
	goto B
iA:
	Mu = m.G25
	if kA == Mu {
		Mv = m.G25
		Mw = *(*int32)(unsafe.Add(a, uint32(Mv)+44))
		Mx = m.T0[Mw].(func(*base.Module, int32) int32)(m, aR)
		a = m.M
		dF = Mx
		goto B
	}
	My = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[6])))
	MA = m.Env.PyObject_Format(m, aR, Mz)
	a = m.M
	dF = MA
	goto B
ix:
	MH = m.Env.PyObject_GetAttr(m, c, x0)
	a = m.M
	aS = MH
	goto iy
iz:
	kC = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	MI = m.G26
	if kC != MI {
		goto iB
	}
	x3 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < x3 {
		bf = aS
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = x3 + 1
	MJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	dG = MJ
aY:
	if dG != 0 {
		bf = dG
		goto dw
	}
	dH = 0
	lz = x2
	lA = dH
	lB = dH
	lC = 175
	lD = dH
	lE = dH
	lF = dH
	goto aU
dw:
	kD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	x4 = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < x4 {
		goto dx
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = x5
	if x5 != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
dx:
	x6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = x6
	kE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = kE
	fV = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fV
	fW = m.G1
	MV = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = MV
	MW = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = MW
	MX = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = MX
	MY = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = MY
	MZ = *(*int32)(unsafe.Add(a, uint32(fV)+8))
	M0 = *(*int32)(unsafe.Add(a, uint32(kE)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf
	M1 = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	x7 = M0 + MZ<<1 + M1 + 179
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = x7
	x8 = *(*int32)(unsafe.Add(a, uint32(fV)+16))
	kF = 25
	kG = 31
	kH = 2
	kI = 7
	x9 = *(*int32)(unsafe.Add(a, uint32(kE)+16))
	ya = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	yb = x8<<(uint(kF)%32)>>(uint(kG)%32) + int32(uint32(x8)>>(uint(kH)%32))&kI | (x9<<(uint(kF)%32)>>(uint(kG)%32) + int32(uint32(x9)>>(uint(kH)%32))&kI) | (ya<<(uint(kF)%32)>>(uint(kG)%32) + int32(uint32(ya)>>(uint(kH)%32))&kI)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = yb
	yc = Fn5890(m, b+112, 8, x7, yb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yc
	if yc != 0 {
		goto iC
	}
	fX = 0
	lz = fX
	lA = fX
	lB = fX
	lC = kz
	lD = bf
	lE = fX
	lF = x6
	goto aU
iB:
	MK = m.G24
	if kC == MK {
		ML = m.G24
		MM = *(*int32)(unsafe.Add(a, uint32(ML)+44))
		MN = m.T0[MM].(func(*base.Module, int32) int32)(m, aS)
		a = m.M
		dG = MN
		goto aY
	}
	MO = m.G25
	if kC == MO {
		MP = m.G25
		MQ = *(*int32)(unsafe.Add(a, uint32(MP)+44))
		MR = m.T0[MQ].(func(*base.Module, int32) int32)(m, aS)
		a = m.M
		dG = MR
		goto aY
	}
	MS = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[6])))
	MU = m.Env.PyObject_Format(m, aS, MT)
	a = m.M
	dG = MU
	goto aY
iC:
	kJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	yd = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < yd {
		goto dy
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = ye
	if ye != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	kK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	yf = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < yf {
		goto dz
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = yg
	if yg != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	yh = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < yh {
		goto dA
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = yi
	if yi != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
dA:
	M2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = M2
	kL = 0
	bg = kL
	bh = fT
	bi = kL
	bj = kL
	goto n
ij:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cf
	yj = m.Env.PyList_New(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yj
	if yj == cf {
		dO = cf
		dP = cf
		goto m
	}
	yk = *(*int32)(unsafe.Add(a, uint32(t)+4))
	M4 = m.G28
	if yk == M4 {
		goto iD
	}
	M5 = m.G29
	if yk != M5 {
		goto iE
	}
iD:
	yl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < yl {
		goto iF
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = yl + 1
iF:
	ym = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ym
	aH = t
	kN = ym
iG:
	fZ = 0
iH:
	if kN != 0 {
		goto iI
	}
	M7 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	M8 = m.G28
	yp = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if M7 != M8 {
		goto iJ
	}
	if yp <= f0 {
		goto C
	}
	M9 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	kO = *(*int32)(unsafe.Add(a, uint32(M9+f0<<2)))
	yq = *(*int32)(unsafe.Add(a, uint32(kO)))
	if yq < 1073741824 {
		kQ = kO
		ys = yq
		goto dB
	}
	f1 = kO
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f1
	Na = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Na + 1
	ba = f1
iK:
	Fn5764(m, fZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	Oc = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	Od = m.G26
	if Oc != Od {
		goto iL
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < z0 {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = z0 + 1
iM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ba
	z1 = ba
iN:
	Oe = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Of = Fn5907(m, Oe, z1)
	a = m.M
	if Of != 0 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	fZ = ba
	goto iH
iE:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = -1
	kM = 0
	fY = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if fY == kM {
		dO = kM
		dP = kM
		goto m
	}
	yn = 0
	M6 = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	yo = *(*int32)(unsafe.Add(a, uint32(M6)+112))
	if yo == yn {
		dO = yn
		dP = fY
		goto m
	}
	aH = fY
	kN = yo
	goto iG
iO:
	dO = ba
	dP = aH
	goto m
C:
	yu = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < yu {
		goto dE
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = yv
	if yv != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
dE:
	Fn5764(m, fZ)
	a = m.M
	Ne = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(Ne)+uint32(_consts[318])))
	Ng = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ac = m.Env.PyUnicode_Join(m, Nf, Ng)
	a = m.M
	if ac != 0 {
		goto iP
	}
	kS = 0
	Am = kS
	An = kS
	Ao = 179
	Ap = kS
	goto dq
iI:
	kR = m.T0[kN].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = kR
	if kR != 0 {
		ba = kR
		goto iK
	}
	yt = m.Env.PyErr_Occurred(m)
	a = m.M
	if yt == 0 {
		goto C
	}
	Nb = m.G18
	Nc = *(*int32)(unsafe.Add(a, uint32(Nb)))
	Nd = Fn5810(m, yt, Nc)
	a = m.M
	if Nd != 0 {
		goto iQ
	}
	dO = fZ
	dP = aH
	goto m
dB:
	*(*int32)(unsafe.Add(a, uint32(kQ))) = ys + 1
	f1 = kQ
	goto dC
iJ:
	if yp <= f0 {
		goto C
	}
	kP = *(*int32)(unsafe.Add(a, uint32(aH+16+f0<<2)))
	yr = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < yr {
		f1 = kP
		goto dC
	}
	kQ = kP
	ys = yr
	goto dB
iQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
iP:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+168))
	yw = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < yw {
		goto dF
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = yx
	if yx != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	Nh = m.G5
	if ac != Nh {
		aT = ac
		goto iR
	}
	Ni = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(Ni)+uint32(_consts[319])))
	aT = Nj
iR:
	yy = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < yy {
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = yy + 1
iS:
	yz = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Nk
	Nl = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Nl
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aT
	Nm = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	yA = Nm + 16
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = yA
	yB = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	yC = yB<<25>>31 + int32(uint32(yB)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = yC
	yD = Fn5890(m, b+96, 3, yA, yC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yD
	if yD == 0 {
		a9 = 0
		v = a9
		w = j
		x = k
		y = a9
		z = d
		A = ac
		B = a9
		C = l
		q = a9
		D = 180
		r = aT
		E = a9
		F = f
		G = a9
		H = e
		I = g
		J = a9
		K = a9
		L = a9
		N = t
		O = aG
		P = ab
		Q = c
		R = i
		S = h
		goto a
	}
	yE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < yE {
		goto dG
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = yF
	if yF != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
dG:
	X = *(*int32)(unsafe.Add(a, uint32(b)+168))
	yG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yG
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	yH = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Nn
	No = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = No
	Np = *(*int32)(unsafe.Add(a, uint32(X)+8))
	yI = Np + 75
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = yI
	yJ = *(*int32)(unsafe.Add(a, uint32(X)+16))
	yK = yJ<<25>>31 + int32(uint32(yJ)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = yK
	kU = Fn5890(m, b+96, 3, yI, yK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kU
	if kU != 0 {
		goto iT
	}
	yL = 0
	zP = yG
	zQ = yL
	zR = 182
	zS = yL
iU:
	zT = 0
	zU = zT
	zV = zP
	zW = zQ
	zX = zR
	zY = zS
	zZ = zT
iV:
	lf = zU
	lg = zV
	lh = zW
	li = zX
	lj = zY
	lk = zZ
	ll = 0
dH:
	lm = 0
	v = lf
	w = j
	x = k
	y = lm
	z = d
	A = ac
	B = lg
	C = l
	q = lh
	D = li
	r = lj
	E = lk
	F = f
	G = lm
	H = e
	I = g
	J = ll
	K = lm
	L = X
	N = t
	O = aG
	P = ab
	Q = c
	R = i
	S = h
	goto a
iT:
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kV
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kU
	Nq = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(Nq)+uint32(_consts[35])))
	kW = Fn5778(m, Nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = kW
	yM = 185
	if kW == kV {
		zH = kV
		zI = yM
		goto dI
	}
	yN = 0
	yO = m.Env.PySequence_Contains(m, l3, kW)
	a = m.M
	if yN <= yO {
		goto iW
	}
	dI = 0
	lf = dI
	lg = dI
	lh = dI
	li = yM
	lj = dI
	lk = dI
	ll = yN
	goto dH
dJ:
	zO = 0
	zU = zK
	zV = zO
	zW = zL
	zX = zM
	zY = zN
	zZ = zO
	goto iV
dI:
	zJ = 0
	zK = zH
	zL = zJ
	zM = zI
	zN = zJ
	goto dJ
iW:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+168))
	yP = *(*int32)(unsafe.Add(a, uint32(kX)))
	if 1073741823 < yP {
		goto dK
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(kX))) = yQ
	if yQ != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, kX)
	a = m.M
dK:
	yR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yR
	if yO != 0 {
		bg = yR
		bh = ac
		bi = X
		bj = t
		goto n
	}
	dJ = 0
	yS = m.Env.PyList_New(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = yS
	if yS == dJ {
		dL = dJ
		dM = dJ
		goto o
	}
	yT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Ns = m.G28
	if yT == Ns {
		goto iX
	}
	Nt = m.G29
	if yT != Nt {
		goto iY
	}
iX:
	yU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < yU {
		goto iZ
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = yU + 1
iZ:
	yV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = yV
	aI = l3
	kZ = yV
i0:
	f3 = 0
i1:
	if kZ != 0 {
		goto i2
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	Nw = m.G28
	yY = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if Nv != Nw {
		goto i3
	}
	if yY <= f4 {
		goto D
	}
	Nx = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	k0 = *(*int32)(unsafe.Add(a, uint32(Nx+f4<<2)))
	yZ = *(*int32)(unsafe.Add(a, uint32(k0)))
	if yZ < 1073741824 {
		k2 = k0
		y1 = yZ
		goto dL
	}
	f5 = k0
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f5
	Ny = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Ny + 1
	cg = f5
i4:
	Fn5764(m, f3)
	a = m.M
	zE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = zE
	N6 = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(N6)+uint32(_consts[14])))
	N7 = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	zG = *(*int32)(unsafe.Add(a, uint32(N7)+72))
	if zG == zE {
		goto i5
	}
	N8 = m.T0[zG].(func(*base.Module, int32, int32) int32)(m, cg, zF)
	a = m.M
	f8 = N8
i6:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f8
	if f8 == 0 {
		goto dN
	}
	Oa = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Ob = Fn5907(m, Oa, f8)
	a = m.M
	if Ob != 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	f3 = cg
	goto i1
o:
	Fn5764(m, dL)
	a = m.M
	zP = 0
	zQ = dJ
	zR = 190
	zS = dM
	goto iU
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = -1
	kY = 0
	f2 = m.Env.PyObject_GetIter(m, l3)
	a = m.M
	if f2 == kY {
		dL = kY
		dM = kY
		goto o
	}
	yW = 0
	Nu = *(*int32)(unsafe.Add(a, uint32(f2)+4))
	yX = *(*int32)(unsafe.Add(a, uint32(Nu)+112))
	if yX == yW {
		dL = yW
		dM = f2
		goto o
	}
	aI = f2
	kZ = yX
	goto i0
i7:
	dL = cg
	dM = aI
	goto o
D:
	y3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < y3 {
		goto dO
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = y4
	if y4 != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
dO:
	Fn5764(m, f3)
	a = m.M
	k4 = 0
	k5 = 190
	bB = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bB == k4 {
		zH = k4
		zI = k5
		goto dI
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < y5 {
		goto i8
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = y5 + 1
i8:
	NC = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	*(*int32)(unsafe.Add(a, uint32(NC))) = X
	ND = *(*int32)(unsafe.Add(a, uint32(b)+168))
	y6 = m.Env.PyNumber_Add(m, ND, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = y6
	if y6 != 0 {
		goto i9
	}
	zK = k4
	zL = 0
	zM = k5
	zN = bB
	goto dJ
i2:
	k3 = m.T0[kZ].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = k3
	if k3 != 0 {
		cg = k3
		goto i4
	}
	y2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if y2 == 0 {
		goto D
	}
	Nz = m.G18
	NA = *(*int32)(unsafe.Add(a, uint32(Nz)))
	NB = Fn5810(m, y2, NA)
	a = m.M
	if NB != 0 {
		goto ja
	}
	dL = f3
	dM = aI
	goto o
dL:
	*(*int32)(unsafe.Add(a, uint32(k2))) = y1 + 1
	f5 = k2
	goto dM
i3:
	if yY <= f4 {
		goto D
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(aI+16+f4<<2)))
	y0 = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < y0 {
		f5 = k1
		goto dM
	}
	k2 = k1
	y1 = y0
	goto dL
ja:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
i9:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	y7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < y7 {
		goto dP
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = y8
	if y8 != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
dP:
	y9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = y9
	za = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < za {
		goto dQ
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = zb
	if zb != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dQ:
	NE = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(NE)+uint32(_consts[318])))
	NG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aU = m.Env.PyUnicode_Join(m, NF, NG)
	a = m.M
	if aU == 0 {
		dK = 0
		lf = dK
		lg = dK
		lh = dK
		li = k5
		lj = dK
		lk = dK
		ll = y9
		goto dH
	}
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	zc = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < zc {
		goto dR
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = zd
	if zd != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
dR:
	ze = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ze
	NH = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[14])))
	NI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zg = *(*int32)(unsafe.Add(a, uint32(NI)+72))
	if zg == ze {
		goto jb
	}
	NJ = m.T0[zg].(func(*base.Module, int32, int32) int32)(m, c, zf)
	a = m.M
	ad = NJ
jc:
	f6 = 0
	k8 = 192
	if ad == f6 {
		z4 = f6
		z5 = aU
		z6 = ac
		z7 = k8
		z8 = X
		z9 = t
		goto ds
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	NL = m.G26
	if k9 != NL {
		goto jd
	}
	zh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < zh {
		goto je
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = zh + 1
je:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ad
jf:
	zi = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < zi {
		goto dS
	}
	zj = zi + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = zj
	if zj != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
dS:
	NX = m.G5
	if aU != NX {
		aV = aU
		goto jg
	}
	NY = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(NY)+uint32(_consts[319])))
	aV = NZ
jg:
	zk = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < zk {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = zk + 1
jh:
	la = *(*int32)(unsafe.Add(a, uint32(b)+164))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = la
	lb = m.G1
	N0 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N0
	N1 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = N1
	N2 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N2
	N3 = *(*int32)(unsafe.Add(a, uint32(la)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aV
	N4 = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	zl = N3 + N4 + 54
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = zl
	zm = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	zn = 25
	zo = 31
	zp = 2
	zq = 7
	zr = *(*int32)(unsafe.Add(a, uint32(la)+16))
	zs = zm<<(uint(zn)%32)>>(uint(zo)%32) + int32(uint32(zm)>>(uint(zp)%32))&zq | (zr<<(uint(zn)%32)>>(uint(zo)%32) + int32(uint32(zr)>>(uint(zp)%32))&zq)
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = zs
	zt = Fn5890(m, b+112, 5, zl, zs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = zt
	if zt != 0 {
		goto ji
	}
	lo = f6
	lp = aU
	lq = ac
	lr = 0
	ls = k8
	lt = aV
	lu = X
	lv = t
	goto aW
jb:
	NK = m.Env.PyObject_GetAttr(m, c, zf)
	a = m.M
	ad = NK
	goto jc
jd:
	NM = m.G24
	if k9 != NM {
		goto jj
	}
	NN = m.G24
	NO = *(*int32)(unsafe.Add(a, uint32(NN)+44))
	NP = m.T0[NO].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	f7 = NP
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f7
	if f7 != 0 {
		goto jf
	}
	lo = f6
	lp = aU
	lq = ac
	lr = 0
	ls = k8
	lt = ad
	lu = X
	lv = t
	goto aW
jj:
	NQ = m.G25
	if k9 == NQ {
		NR = m.G25
		NS = *(*int32)(unsafe.Add(a, uint32(NR)+44))
		NT = m.T0[NS].(func(*base.Module, int32) int32)(m, ad)
		a = m.M
		f7 = NT
		goto dT
	}
	NU = m.G1
	NV = *(*int32)(unsafe.Add(a, uint32(NU)+uint32(_consts[6])))
	NW = m.Env.PyObject_Format(m, ad, NV)
	a = m.M
	f7 = NW
	goto dT
ji:
	lc = *(*int32)(unsafe.Add(a, uint32(b)+164))
	zu = *(*int32)(unsafe.Add(a, uint32(lc)))
	if 1073741823 < zu {
		goto dU
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(lc))) = zv
	if zv != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, lc)
	a = m.M
dU:
	zw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = zw
	zx = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < zx {
		goto dV
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = zy
	if zy != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
dV:
	N5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	zz = Fn5908(m, b+172, N5)
	a = m.M
	if zz == 0 {
		ga = aU
		gb = ac
		gc = zw
		gd = 191
		ge = X
		gf = t
		goto A
	}
	ld = *(*int32)(unsafe.Add(a, uint32(b)+168))
	zA = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < zA {
		goto dW
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = zB
	if zB != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	le = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = zz
	zC = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < zC {
		bg = aU
		bh = ac
		bi = X
		bj = t
		goto n
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(le))) = zD
	if zD != 0 {
		bg = aU
		bh = ac
		bi = X
		bj = t
		goto n
	}
	m.Env.X_Py_Dealloc(m, le)
	a = m.M
	bg = aU
	bh = ac
	bi = X
	bj = t
	goto n
i5:
	N9 = m.Env.PyObject_GetAttr(m, cg, zF)
	a = m.M
	f8 = N9
	goto i6
dN:
	goto i7
dD:
	goto iO
iL:
	ln = m.Env.PyObject_Str(m, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ln
	if ln == 0 {
		goto dD
	}
	z1 = ln
	goto iN
a6:
	lZ = cx
	l9 = cy
	ma = cz
	mb = cI
	mc = cA
	md = cC
	me = cB
	mf = cD
	mg = cE
	mh = cF
	mi = cG
	mj = cH
	goto aj
}
func Fn9792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, b5, b, g, aD, b6, J, aE, ai, aF, aj, aG, b7, b8, ak, aH int32
	var al, aI, K, b9, ca, cb, cc, cd, aJ, am, an, aK, ce, aL, aM, ao int32
	var t, u, cf, cg, ch, ci, aN, cj, d, c, ck, cl, cm, aO, aP, ap int32
	var aQ, B, cn, aR, co, cp, aq, cq, aS, i, cr, cs, ct, cu, cv, L int32
	var aT, aU, cw, aV, cx, N, ar, aW, aX, aY, aZ, C, a0, as, at, au int32
	var cy, cz, a1, a2, cA, av, cB, a3, j, cC, cD, cE, cF, cG, O, a4 int32
	var a5, cH, cI, cJ, cK, cL, a6, cM, cN, cO, cP, cQ, a7, cR, cS, cT int32
	var cU, k, cV, cW, cX, cY, cZ, P, a8, a9, aw, ax, n, c0, c1, ba int32
	var Q, bb, bc, ay, bd, v, o, c2, c3, c4, be, bf, e, bg, bh, c5 int32
	var c6, c7, c8, c9, da, db, dc, R, bi, bj, bk, dd, S, bl, bm, bn int32
	var f, D, p, de, df, dg, bo, bp, l, bq, br, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, bs, bt, E, w, dw, dx int32
	var bu, dy, h, bv, bw, bx, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, by, bz, bA, dO, dP, dQ, bB, bC, bD, dR, bE int32
	var dS, dT, az, dU, dV, bF, dW, bG, dX, dY, dZ, d0, aA, aB, aC, bH int32
	var x, y, T, U, V, bI, bJ, W, X, Y, bK, bL, r, s, Z, aa int32
	var bM, bN, z, bO, ab, bP, bQ, q, bR, A, ac, bS, bT, ad, bU, bV int32
	var bW, bX, F, ae, d1, d2, d3, af, bY, bZ, ag, b0, b1, b2, b3, b4 int32
	var G int32
	var d4 int64
	var d5, d6, H, I float64
	_, _, _, _ = cb, dv, dN, d3
	ah = 0
	b5 = m.G0
	b = b5 - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == ah {
		G = ah
		goto k
	}
	aD = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b6
	d4 = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[332])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d4
	if l3 == 0 {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto l
	}
	if J == 0 {
		goto u
	}
	aE = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto v
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 55503
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27185
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, K+122245, b+32)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ag == 0 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
o:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= b2 {
		goto w
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b3
	if b3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	b4 = m.G1
	Fn9731(m, b4+55484, 169, b4+3107)
	a = m.M
	G = ah
k:
	m.G0 = b + 112
	return G
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af == 0 {
		goto m
	}
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bZ
	if bZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = F
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae + 55503
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ae + 27185
	d1 = m.G10
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ae+122245, b+64)
	a = m.M
	goto l
T:
	F = t + 2
	goto h
U:
	F = t + 3
	goto h
n:
	cj = m.G22
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if cj == c {
		goto x
	}
	ck = m.G21
	if c == ck {
		goto x
	}
	cl = m.G5
	if c != cl {
		goto V
	}
x:
	cm = m.G22
	aP = base.B2i32(c == cm)
W:
	if aP != 0 {
		goto X
	}
	ap = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ap != 0 {
		goto Y
	}
	q = 171
c:
	bR = m.G1
	Fn9731(m, bR+55484, q, bR+3107)
	a = m.M
	A = 0
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ac == 0 {
		goto q
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bS {
		goto q
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bT
	if bT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ad == 0 {
		goto r
	}
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bU {
		goto r
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bV
	if bV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	bW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= bW {
		G = A
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bX
	if bX != 0 {
		G = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	G = A
	goto k
y:
	aJ = (2 - l2) & 3
	if aJ == 0 {
		ao = l2
		goto Z
	}
	am = l2
	an = b + 88 + l2<<2
	aK = aJ
aa:
	ce = *(*int32)(unsafe.Add(a, uint32(an)))
	if ce == 0 {
		F = am
		goto h
	}
	aL = am + 1
	aM = aK + -1
	if aM != 0 {
		am = aL
		an = an + 4
		aK = aM
		goto aa
	}
	ao = aL
Z:
	if uint32(l2+1) < 3 {
		goto n
	}
	t = ao
	u = b + 88 + ao<<2
ab:
	cf = *(*int32)(unsafe.Add(a, uint32(u)))
	if cf == 0 {
		F = t
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if cg != 0 {
		goto ac
	}
	F = t + 1
	goto h
Q:
	cc = m.G1
	cd = Fn9773(m, l3, aE, b+96, g, b+88, l2, J, cc+55503, 1)
	a = m.M
	if cd < 0 {
		goto l
	}
	goto y
u:
	if l2 != 2 {
		goto S
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aH {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aH + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aI {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aI + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	goto n
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aj
	b7 = m.G1
	b8 = Fn9773(m, l3, aE, b+96, g, b+88, l2, J, b7+55503, 1)
	a = m.M
	if b8 < 0 {
		goto l
	}
	if 1 < uint32(l2) {
		goto n
	}
	goto y
R:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	goto v
ac:
	ch = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if ch == 0 {
		goto T
	}
	ci = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if ci == 0 {
		goto U
	}
	aN = t + 4
	if aN != 2 {
		t = aN
		u = u + 16
		goto ab
	}
	goto n
V:
	aO = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aO {
		aP = aO
		goto W
	}
	q = 170
	goto c
s:
	o = m.Env.PyDict_New(m)
	a = m.M
	if o != 0 {
		goto ah
	}
	z = 178
i:
	bO = m.G1
	Fn9731(m, bO+55484, z, bO+3107)
	a = m.M
	ab = 0
ai:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		A = ab
		goto p
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		A = ab
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	A = ab
	goto p
X:
	B = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cn = m.G25
	if B != cn {
		goto aj
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G25
	if aR != co {
		goto ak
	}
	d5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	d6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_eq(d5, d6) != 0 {
		goto b
	}
a:
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if Q != 0 {
		goto al
	}
	q = 175
	goto c
Y:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = d
	v = ap
	goto s
b:
	ay = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ay != 0 {
		goto an
	}
	q = 173
	goto c
z:
	if ba != 0 {
		goto b
	}
	goto a
ao:
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c0-c1 == 0 {
		goto b
	}
	goto a
d:
	if 0 <= n {
		ba = n
		goto z
	}
	q = 172
	goto c
t:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	n = ax
	goto d
e:
	k = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if k != 0 {
		goto ap
	}
	q = 172
	goto c
aj:
	cw = m.G24
	if B != cw {
		goto aq
	}
	if c == d {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G24
	if aV != cx {
		goto ar
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N != ar {
		goto as
	}
	C = int32(uint32(N) >> 3)
at:
	if C == 0 {
		goto b
	}
	if C == 1 {
		goto ao
	}
	a0 = C<<2 + 8
	as = C
	at = d + a0
	au = c + a0
au:
	cy = *(*int32)(unsafe.Add(a, uint32(au)))
	cz = *(*int32)(unsafe.Add(a, uint32(at)))
	a1 = cy - cz
	if uint32(as) < 2 {
		goto av
	}
	a2 = -4
	if a1 == 0 {
		as = as + -1
		at = at + a2
		au = au + a2
		goto au
	}
av:
	if a1 == 0 {
		goto b
	}
	goto a
ak:
	cp = m.G24
	if aR != cp {
		goto e
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aq) {
		goto aw
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_eq(H, base.F64_convert_i32_s(cq*(1-aq&3))) != 0 {
		goto b
	}
	goto a
aw:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(H)<<1) {
		goto a
	}
	aS = aq & 3
	if base.F64_ge(H, float64(0)) == 0 {
		goto ax
	}
	if 1 < uint32(aS) {
		goto a
	}
	if base.F64_lt(H, float64(1.073741824e+09)) != 0 {
		goto a
	}
ay:
	i = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if i != 0 {
		goto az
	}
	q = 172
	goto c
ax:
	if aS == 0 {
		goto a
	}
	if base.F64_gt(H, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto ay
az:
	cr = m.G22
	if i == cr {
		goto A
	}
	cs = m.G21
	if i == cs {
		goto A
	}
	ct = m.G5
	if i != ct {
		goto aA
	}
A:
	cu = m.G22
	L = base.B2i32(i == cu)
aB:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		n = L
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU == 0 {
		aw = i
		ax = L
		goto t
	}
	n = L
	goto d
aA:
	cv = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	L = cv
	goto aB
aq:
	cH = m.G26
	if B != cH {
		goto aC
	}
	if c == d {
		goto b
	}
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cJ = m.G26
	if cI != cJ {
		goto e
	}
	cK = m.Env.PyUnicode_Equal(m, c, d)
	a = m.M
	if cK != 0 {
		goto b
	}
	goto a
ar:
	cA = m.G25
	if aV != cA {
		goto e
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(av) {
		goto aD
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if base.F64_ne(I, base.F64_convert_i32_s(cB*(1-av&3))) != 0 {
		goto a
	}
	goto b
as:
	aW = 3
	aX = N & aW
	if aX != ar&aW {
		goto a
	}
	aY = 3
	aZ = int32(uint32(N) >> (uint(aY) % 32))
	if base.B2i32(aZ-int32(uint32(ar)>>(uint(aY)%32)) != 0)&base.B2i32(aX != 1) != 0 {
		goto a
	}
	C = aZ
	goto at
aD:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(I)<<1) {
		goto a
	}
	a3 = av & 3
	if base.F64_ge(I, float64(0)) == 0 {
		goto aE
	}
	if 1 < uint32(a3) {
		goto a
	}
	if base.F64_lt(I, float64(1.073741824e+09)) != 0 {
		goto a
	}
aF:
	j = m.Env.PyObject_RichCompare(m, c, d, int32(2))
	a = m.M
	if j != 0 {
		goto aG
	}
	q = 172
	goto c
aE:
	if a3 == 0 {
		goto a
	}
	if base.F64_gt(I, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto aF
aG:
	cC = m.G22
	if j == cC {
		goto B
	}
	cD = m.G21
	if j == cD {
		goto B
	}
	cE = m.G5
	if j != cE {
		goto aH
	}
B:
	cF = m.G22
	O = base.B2i32(j == cF)
aI:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		n = O
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 == 0 {
		aw = j
		ax = O
		goto t
	}
	n = O
	goto d
aH:
	cG = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	O = cG
	goto aI
aC:
	cL = m.G30
	if B != cL {
		goto aJ
	}
	if c == d {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cM = m.G30
	if a6 != cM {
		goto aK
	}
	cN = Fn9793(m, c, d)
	a = m.M
	if cN != 0 {
		goto b
	}
	goto a
aJ:
	cQ = m.G31
	if B != cQ {
		goto e
	}
	if c == d {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cR = m.G31
	if a7 != cR {
		goto aL
	}
	cS = Fn9795(m, c, d)
	a = m.M
	if cS != 0 {
		goto b
	}
	goto a
aK:
	cO = m.G31
	if a6 != cO {
		goto e
	}
	cP = Fn9794(m, c, d)
	a = m.M
	if cP != 0 {
		goto b
	}
	goto a
aL:
	cT = m.G30
	if a7 != cT {
		goto e
	}
	cU = Fn9796(m, c, d)
	a = m.M
	ba = cU
	goto z
ap:
	cV = m.G22
	if k == cV {
		goto C
	}
	cW = m.G21
	if k == cW {
		goto C
	}
	cX = m.G5
	if k != cX {
		goto aM
	}
C:
	cY = m.G22
	P = base.B2i32(k == cY)
aN:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		n = P
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		n = P
		goto d
	}
	aw = k
	ax = P
	goto t
aM:
	cZ = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	P = cZ
	goto aN
al:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = c
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bc + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = d
	v = Q
	goto s
an:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = c
	v = ay
	goto s
ah:
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[333])))
	c4 = m.Env.PyObject_GetOptionalAttr(m, d, c3, b+96)
	a = m.M
	if c4 != 0 {
		goto aR
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = be + 1
aS:
	e = o
aT:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	c5 = m.G5
	if e != c5 {
		goto aU
	}
	c6 = m.G1
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetString(m, c8, c6+61584)
	a = m.M
	c9 = m.G5
	Z = c9
	aa = 178
aV:
	bM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bM {
		z = aa
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bN
	if bN != 0 {
		z = aa
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	z = aa
	goto i
f:
	if r == 0 {
		z = s
		goto i
	}
	Z = r
	aa = s
	goto aV
E:
	bK = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bK {
		r = X
		s = Y
		goto f
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bL
	if bL != 0 {
		r = X
		s = Y
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	r = X
	s = Y
	goto f
aR:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bf != 0 {
		e = bf
		goto aT
	}
	W = o
	X = 0
	Y = 178
	goto E
aU:
	da = *(*int32)(unsafe.Add(a, uint32(e)+4))
	db = m.G9
	if da != db {
		goto aW
	}
	dc = *(*int32)(unsafe.Add(a, uint32(e)))
	if dc != 1 {
		goto aX
	}
	f = e
j:
	D = 179
	p = m.Env.PyDict_New(m)
	a = m.M
	if p == 0 {
		bH = D
		goto F
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[333])))
	dg = m.Env.PyObject_GetOptionalAttr(m, c, df, b+96)
	a = m.M
	if dg != 0 {
		goto aY
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bo + 1
aZ:
	l = p
a0:
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto G
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	dh = m.G5
	if l != dh {
		goto a1
	}
	di = m.G1
	dj = m.G10
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	m.Env.PyErr_SetString(m, dk, di+61584)
	a = m.M
	dl = m.G5
	T = dl
	U = 0
	V = D
H:
	bI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bI {
		goto I
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ
	if bJ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	if T == 0 {
		r = U
		s = V
		goto f
	}
	W = T
	X = U
	Y = V
	goto E
J:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = bn
	goto j
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bk
	dd = m.G9
	S = Fn9726(m, dd, b+100, -2147483647, bk)
	a = m.M
	if S != 0 {
		goto a2
	}
	r = e
	s = 177
	goto f
aX:
	R = m.Env.PyDict_Copy(m, e)
	a = m.M
	if R == 0 {
		r = e
		s = 178
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		f = R
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj == 0 {
		bn = R
		goto J
	}
	f = R
	goto j
a2:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		f = S
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		f = S
		goto j
	}
	bn = S
	goto J
g:
	T = 0
	U = x
	V = y
	goto H
F:
	x = 0
	y = bH
	goto g
aY:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bp == 0 {
		x = p
		y = D
		goto g
	}
	l = bp
	goto a0
a1:
	dm = m.Env.PyDict_Update(m, f, l)
	a = m.M
	if -1 < dm {
		goto a3
	}
	dn = m.G4
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_ExceptionMatches(m, do)
	a = m.M
	if dp == 0 {
		aB = l
		aC = D
		goto K
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dr
	ds = m.G1
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, ds+54983, b)
	a = m.M
	aB = l
	aC = D
K:
	T = aB
	U = 0
	V = aC
	goto H
a3:
	bs = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	E = 180
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		bH = E
		goto F
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[333])))
	bu = m.Env.PyDict_GetItemWithError(m, g, dx)
	a = m.M
	if bu != 0 {
		h = bu
		goto a4
	}
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy != 0 {
		aB = w
		aC = E
		goto K
	}
	h = w
a4:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bv + 1
a5:
	bw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bw {
		goto M
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bx
	if bx != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	dz = m.G5
	if h == dz {
		dA = m.G1
		dB = m.G10
		dC = *(*int32)(unsafe.Add(a, uint32(dB)))
		m.Env.PyErr_SetString(m, dC, dA+61584)
		a = m.M
		dD = m.G5
		x = dD
		y = E
		goto g
	}
	dE = m.Env.PyDict_Update(m, f, h)
	a = m.M
	if -1 < dE {
		goto a6
	}
	dF = m.G4
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_ExceptionMatches(m, dG)
	a = m.M
	if dH == 0 {
		x = h
		y = E
		goto g
	}
	dI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dJ
	dK = m.G1
	dL = m.G10
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, dK+54983, b+16)
	a = m.M
	x = h
	y = E
	goto g
a6:
	by = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	bA = 0
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[333])))
	dQ = m.Env.PyDict_SetItem(m, g, dP, f)
	a = m.M
	if !(bA <= dQ) {
		x = bA
		y = 177
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	bD = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dR
	bE = b + 96 | 4
	dS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[335])))
	dT = m.G8
	az = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	if dS != az {
		goto a7
	}
	bF = 24
a8:
	dW = m.G8
	bG = *(*int32)(unsafe.Add(a, uint32(dW+bF)))
	if bG == 0 {
		goto P
	}
	dX = m.G8
	dY = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, dX, bE, -2147483645, 0)
	a = m.M
	aA = dY
a9:
	if aA != 0 {
		ab = aA
		goto ai
	}
	z = 183
	goto i
P:
	dZ = m.G8
	d0 = m.Env.PyObject_VectorcallDict(m, dZ, bE, int32(-2147483645), int32(0))
	a = m.M
	aA = d0
	goto a9
a7:
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(az)+85)))
	if dU&8 == 0 {
		goto P
	}
	dV = *(*int32)(unsafe.Add(a, uint32(az)+28))
	bF = dV
	goto a8
}
