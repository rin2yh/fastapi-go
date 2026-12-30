//go:build !arm64 && !amd64

package p24

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p23"
	"unsafe"
)

func Fn2850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, BT, b, mR, e9, mS, BU, mT, mU, ds, BV, BW, mV, mW, mX, mY int32
	var mZ, m0, d, m1, m2, m3, m4, BX, hR, BY, dt, m5, m6, BZ, B0, B1 int32
	var m7, hS, bc, B2, m8, B3, m9, B4, B5, hT, na, nb, nc, hU, B6, B7 int32
	var hV, hW, nd, ne, hX, hY, hZ, nf, ng, fa, fb, B8, B9, Ca, fc, nh int32
	var ni, nj, h0, nk, nl, I, h1, nm, Cb, nn, h2, Cc, no, Cd, Ce, bd int32
	var as, np, Cf, nq, Cg, Ch, nr, Ci, fd, ns, nt, h3, nu, nv, du, h4 int32
	var Cj, nw, nx, be, Ck, ny, nz, Cl, Cm, nA, i, nB, Cn, nC, nD, nE int32
	var bf, nF, nG, nH, fe, Co, h5, nI, Cp, h6, h7, nJ, nK, h8, h9, ia int32
	var nL, nM, ff, fg, nN, Cq, Cr, Cs, fh, nO, nP, ib, nQ, nR, nS, fi int32
	var nT, nU, ic, nV, nW, T, ch, dv, Ct, id, bg, Cu, nX, ie, nY, ig int32
	var nZ, Cv, dw, bh, U, Cw, n0, ih, Cx, n1, Cy, Cz, bi, fj, n2, CA int32
	var n3, CB, dx, n4, CC, n5, CD, CE, CF, fk, n6, n7, ii, n8, n9, ij int32
	var oa, ob, oc, ik, CG, od, oe, bj, CH, of, og, CI, CJ, oh, CK, CL int32
	var il, oi, oj, D, ok, CM, ol, om, on, bk, oo, op, oq, fl, CN, im int32
	var or, CO, in, io, os, ot, ip, iq, ir, ou, ov, fm, fn, ow, CP, CQ int32
	var CR, fo, ox, oy, is, oz, oA, oB, oC, it, oD, oE, dy, CS, iu, bl int32
	var CT, oF, iv, oG, iw, oH, CU, dz, aW, aX, bm, oI, CV, oJ, CW, oK int32
	var CX, oL, CY, CZ, bn, oM, oN, C0, oO, oP, C1, C2, oQ, C3, fp, oR int32
	var oS, ix, oT, oU, oV, e, oW, oX, P, iy, C4, C5, C6, iz, oY, oZ int32
	var iA, o0, o1, o2, C7, C8, o3, C9, Da, Db, fq, o4, o5, Dc, Dd, o6 int32
	var iB, o7, o8, o9, De, pa, iC, Df, pb, Dg, Dh, bo, pc, pd, Di, pe int32
	var iD, Dj, Dk, Dl, Dm, iE, pf, pg, ph, pi, pj, pk, aY, pl, Dn, Do int32
	var dA, Dp, Dq, iF, iG, pm, pn, iH, iI, iJ, po, pp, fr, fs, Dr, Ds int32
	var Dt, Du, pq, iK, pr, ps, pt, aZ, Dv, Dw, Dx, Dy, pu, pv, iL, Dz int32
	var DA, dB, pw, DB, DC, iM, iN, px, py, iO, iP, iQ, pz, pA, ft, fu int32
	var DD, DE, DF, DG, pB, iR, pC, pD, pE, h, pF, DH, pG, pH, pI, f int32
	var DI, DJ, DK, N, at, iS, iT, DL, DM, DN, iU, iV, DO, DP, ci, DQ int32
	var pJ, pK, fv, fw, pL, pM, B, iW, pN, pO, pP, DR, pQ, iX, DS, pR int32
	var DT, DU, bp, iY, pS, DV, pT, iZ, DW, DX, DY, DZ, i0, pU, pV, pW int32
	var pX, D0, D1, G, dC, D2, D3, D4, dD, D5, D6, i1, i2, pY, pZ, i3 int32
	var i4, i5, p0, p1, fx, fy, p2, D7, D8, D9, Ea, i6, p3, p4, p5, fz int32
	var p6, p7, i7, p8, p9, qa, dE, Eb, qb, i8, Ec, qc, Ed, Ee, bq, qd int32
	var Ef, qe, fA, Eg, Eh, Ei, Ej, i9, qf, qg, qh, qi, Ek, El, Q, dF int32
	var Em, En, Eo, dG, Ep, Eq, ja, jb, qj, qk, jc, jd, je, ql, qm, fB int32
	var fC, qn, Er, Es, Et, Eu, jf, qo, qp, qq, fD, qr, qs, jg, qt, qu int32
	var qv, dH, qw, Ev, Ew, jh, ji, qx, qy, jj, jk, jl, qz, qA, fE, fF int32
	var Ex, Ey, Ez, EA, qB, jm, qC, qD, qE, qF, br, EB, EC, ED, EE, qG int32
	var qH, EF, fG, qI, qJ, qK, dI, qL, dJ, EG, EH, EI, EJ, qM, bs, EK int32
	var EL, EM, EN, qN, qO, EO, fH, qP, qQ, qR, qS, qT, qU, EP, qV, EQ int32
	var qW, ER, ES, dK, qX, fI, ET, qY, EU, EV, EW, qZ, EX, EY, q0, jn int32
	var q1, q2, fJ, EZ, q3, E0, fK, fL, q4, E1, q5, jo, fM, jp, E2, E3 int32
	var dL, E4, E5, jq, jr, q6, q7, js, jt, ju, q8, q9, fN, fO, E6, E7 int32
	var E8, E9, jv, ra, rb, rc, rd, Fa, Fb, jw, re, rf, Fc, jx, rg, rh int32
	var ri, a0, Fd, Fe, Ff, Fg, rj, rk, aD, fP, rl, Fh, Fi, rm, jy, Fj int32
	var rn, jz, Fk, ro, Fl, Fm, jA, Fn, rp, jB, Fo, rq, Fp, Fq, jC, Fr int32
	var Fs, Ft, Fu, rr, rs, rt, Fv, Fw, ru, jD, Fx, rv, jE, Fy, rw, Fz int32
	var FA, bt, jF, FB, FC, jG, jH, rx, ry, jI, jJ, jK, rz, rA, fQ, fR int32
	var FD, FE, dM, rB, FF, rC, FG, jL, FH, rD, rE, jM, rF, rG, rH, jN int32
	var rI, rJ, rK, rL, cj, a1, rM, rN, fS, FI, FJ, jO, rO, rP, a2, J int32
	var rQ, rR, au, dN, av, jP, FK, FL, jQ, jR, rS, rT, jS, jT, jU, rU int32
	var rV, fT, fU, FM, FN, FO, FP, a3, rW, FQ, FR, FS, jV, rX, rY, jW int32
	var rZ, r0, r1, r2, r3, r4, r5, jX, r6, r7, r8, r9, dO, FT, FU, FV int32
	var fV, fW, dP, FW, bu, FX, FY, FZ, F0, F1, F2, F3, sa, sb, jY, sc int32
	var F4, ck, sd, F5, F6, dQ, F7, se, F8, sf, F9, Ga, jZ, j0, sg, sh int32
	var j1, Gb, Gc, j2, j3, si, sj, j4, j5, j6, sk, sl, fX, fY, Gd, Ge int32
	var dR, Gf, j7, sm, sn, so, sp, sq, sr, fZ, cl, Gg, Gh, Gi, ss, st int32
	var su, Gj, Gk, Gl, Gm, Gn, Go, cm, sv, Gp, Gq, Gr, sw, Gs, sx, Gt int32
	var sy, sz, sA, f0, Gu, sB, sC, dS, sD, Gv, sE, Gw, sF, Gx, Gy, j8 int32
	var j9, sG, Gz, sH, GA, sI, ka, GB, sJ, GC, GD, a4, GE, GF, sK, sL int32
	var kb, sM, sN, kc, sO, sP, sQ, GG, GH, sR, kd, sS, sT, ke, sU, sV int32
	var sW, GI, GJ, sX, kf, sY, sZ, kg, s0, s1, kh, s2, s3, GK, s4, g int32
	var aE, GL, s5, ki, GM, s6, GN, GO, aF, kj, kk, GP, s7, GQ, s8, GR int32
	var GS, kl, s9, ta, km, GT, GU, GV, tb, kn, tc, td, ko, kp, GW, te int32
	var GX, GY, GZ, G2, tf, G3, G6, kq, tg, G7, f1, f2, f3, G8, G9, Ha int32
	var th, bv, aw, kr, dT, Hb, ti, Hc, tj, Hd, He, bw, tk, tl, Hf, ks int32
	var f4, Hg, Hh, aG, kt, Hi, tm, Hj, Hk, Hl, Hm, Hn, Ho, Hp, Hq, Hr int32
	var Hs, Ht, dU, ku, tn, to, y, z, Hu, tp, Hv, tq, Hw, Hx, aH, tr int32
	var ts, Hy, tt, tu, Hz, kv, HA, HB, HC, tv, tw, kw, f5, HD, HE, HF int32
	var dV, f6, HG, tx, HH, ty, HI, HJ, kx, ky, tz, tA, tB, kz, HK, HL int32
	var kA, dW, tC, tD, kB, kC, kD, tE, tF, cn, f7, f8, HM, HN, dX, tG int32
	var HO, tH, HP, HQ, kE, tI, tJ, tK, kF, tL, tM, tN, tO, kG, tP, tQ int32
	var kH, tR, HR, tS, kI, HS, tT, HT, HU, f9, tU, HV, kJ, HW, HX, HY int32
	var HZ, kK, tV, tW, tX, ga, tY, tZ, t0, gb, dY, H0, H1, H2, H3, co int32
	var H4, H5, H6, dZ, t1, H7, t2, H8, H9, Ia, Ib, kL, t3, t4, t5, t6 int32
	var kM, t7, t8, t9, A, ua, kN, Ic, Id, ub, Ie, If, uc, gc, ud, Ig int32
	var Ih, a5, Ii, ue, Ij, uf, Ik, Il, kO, ug, uh, Im, ui, In, uj, Io int32
	var Ip, ax, gd, uk, ul, Iq, um, kP, Ir, un, Is, It, d0, uo, kQ, Iu int32
	var up, Iv, Iw, Ix, kR, Iy, Iz, bx, kS, uq, ur, us, IA, IB, ge, ut int32
	var IC, uu, kT, kU, uv, ID, uw, kV, IE, ux, IF, IG, cp, uy, IH, II int32
	var IJ, uz, kW, IK, uA, uB, IL, IM, kX, uC, uD, uE, kY, kZ, uF, uG int32
	var IN, IO, E, uH, k0, IP, IQ, k1, k2, uI, uJ, k3, k4, k5, uK, uL int32
	var gf, gg, IR, IS, IT, a6, uM, IU, IV, IW, uN, uO, k6, uP, uQ, uR int32
	var uS, uT, uU, uV, k7, uW, uX, C, uY, d1, IX, IY, aI, IZ, uZ, k8 int32
	var I0, u0, I1, I2, aJ, u1, I3, u2, gh, I4, I5, cq, I6, u3, u4, I7 int32
	var I8, k9, cr, u5, u6, la, lb, u7, u8, by, gi, gj, I9, Ja, Jb, u9 int32
	var va, vb, vc, lc, bz, vd, Jc, ve, ld, Jd, vf, Je, Jf, ay, vg, gk int32
	var Jg, Jh, Ji, vh, vi, F, vj, gl, gm, Jj, Jk, aK, Jl, Jm, cs, d2 int32
	var vk, vl, le, lf, vm, vn, bA, d3, gn, gp, Jn, Jo, Jp, vo, vp, lg int32
	var H, vq, vr, vs, Jq, vt, lh, Jr, vu, Js, Jt, V, vv, vw, Ju, vx int32
	var Jv, vy, Jw, Jx, gq, Jy, bB, vz, Jz, JA, JB, li, vA, vB, vC, vD int32
	var vE, vF, lj, K, lk, ll, lm, JC, JD, a7, JE, vG, JF, vH, JG, JH int32
	var ln, vI, vJ, vK, d4, bC, lo, JI, JJ, a8, JK, vL, JL, vM, JM, JN int32
	var lp, vN, vO, lq, JO, JP, lr, ls, vP, vQ, lt, lu, lv, vR, vS, gr int32
	var gs, JQ, JR, JS, JT, gt, lw, vT, vU, ct, vV, JU, JV, vW, vX, lx int32
	var vY, JW, vZ, ly, lz, v0, v1, gu, d5, JX, JY, v2, gv, JZ, lA, v3 int32
	var lB, v4, v5, lC, gw, J0, lD, v6, J1, J2, J3, lE, v7, v8, J4, J5 int32
	var gx, v9, J6, wa, lF, J7, wb, J8, J9, cu, lG, Ka, wc, Kb, wd, Kc int32
	var Kd, lH, lI, we, wf, wg, Ke, wh, lJ, Kf, wi, Kg, Kh, lK, lL, wj int32
	var wk, wl, lM, Ki, Kj, cv, lN, wm, wn, lO, lP, lQ, wo, wp, gy, d6 int32
	var gz, Kk, Kl, Km, d7, wq, Kn, wr, Ko, Kp, ws, wt, wu, wv, lR, ww int32
	var wx, lS, wy, wz, lT, wA, wB, lU, wC, wD, wE, az, wF, wG, lV, wH int32
	var Kq, wI, lW, Kr, wJ, Ks, Kt, bD, lX, wK, Ku, wL, gA, Kv, Kw, Kx int32
	var Ky, lY, wM, wN, wO, Kz, lZ, KA, KB, KC, KD, l3, wP, wQ, cw, wR int32
	var wS, gB, KE, KF, d8, KG, KH, l4, l5, wT, wU, l6, l7, l8, wV, wW int32
	var gC, gD, KI, KJ, KK, KL, KM, KN, wX, l9, wY, wZ, w0, cx, w1, w2 int32
	var w3, KO, w4, ma, KP, w5, KQ, KR, bE, w6, KS, w7, mb, KT, KU, KV int32
	var KW, mc, w8, w9, gE, xa, KX, KY, KZ, K0, K1, d9, xb, xc, xd, xe int32
	var md, K2, K3, K4, K5, K6, ea, xf, xg, xh, xi, me, xj, mf, bF, xk int32
	var K7, xl, K8, xm, K9, La, gF, mg, Lb, aL, aM, xn, xo, xp, xq, mh int32
	var gG, eb, aN, aO, aP, ec, mi, mj, mk, ml, xr, xs, cy, cz, cA, cB int32
	var gH, xt, Lc, Ld, xu, xv, Le, xw, mm, xx, xy, xz, Lf, Lg, cC, ed int32
	var xA, xB, mn, mo, xC, xD, a9, gI, ee, gJ, Lh, xE, Li, ef, xF, Lj int32
	var xG, Lk, mp, xH, xI, mq, xJ, xK, xL, xM, xN, xO, gK, mr, xP, xQ int32
	var xR, cD, cE, cF, cG, xS, xT, xU, cH, cI, cJ, cK, ba, xV, xW, xX int32
	var eg, eh, ei, xY, xZ, gL, gM, cL, cM, cN, aQ, k, v, l, n, o int32
	var p, q, r, s, t, u, w, x, Ll, bb, Lm, Ln, Lo, Lp, Lq, Lr int32
	var x0, Ls, Lt, Lu, ms, aA, x1, x2, mt, x3, x4, x5, Lv, Lw, Lx, Ly int32
	var Lz, mu, x6, x7, x8, LA, LB, LC, LD, mv, LE, LF, LG, gN, gO, gP int32
	var gQ, gR, gS, gT, gU, gV, gW, LH, aR, LI, LJ, LK, LL, LM, LN, x9 int32
	var ya, LO, LP, LQ, mw, aS, yb, yc, mx, yd, ye, yf, LR, LS, LT, LU int32
	var LV, my, yg, yh, LW, LX, LY, LZ, mz, L0, L7, L8, L9, cO, Ma, Mb int32
	var Mc, Md, Me, Mf, Mg, Mh, Mi, Mj, ej, yi, yj, yk, yl, Mk, mA, Ml int32
	var Mm, Mn, Mo, Mp, ek, el, em, en, eo, ep, eq, er, es, et, Mq, Mr int32
	var gX, ym, yn, Ms, mB, yo, yp, yq, yr, bG, ys, aT, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, yt, Mt, yu, mC, Mu, yv, Mv int32
	var Mw, bH, yw, yx, Mx, yy, mD, My, Mz, MA, MB, mE, yz, yA, yB, yC int32
	var yD, yE, yF, W, yG, yH, yI, yJ, yK, aB, yL, R, yM, yN, yO, yP int32
	var yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, eu, ev, y2, y3 int32
	var y4, y5, y6, y7, y8, aC, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, cP, bV, bW, MC, aU, MD, ME, MF, MG, MH, MI, y9, MJ int32
	var MK, ML, mF, aV, za, zb, mG, zc, zd, ze, MM, MN, MO, MP, MQ, mH int32
	var zf, zg, MR, MS, MT, MU, mI, MV, MW, mJ, MX, MY, bX, bY, bZ, b0 int32
	var hb, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, MZ int32
	var zh, M0, zi, M1, M2, M3, zj, M4, M5, M6, M7, cQ, zk, zl, M8, zm int32
	var M9, zn, zo, O, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, mK, eJ, eK, zp, hc, zq, zr, zs, zt, zu, zv, Na, Nb, hd, zw int32
	var zx, zy, zz, Nc, zA, Nd, zB, Ne, X, Y, c, Z, cf, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, he, zC, zD int32
	var zE, hf, zF, zG, zH, hg, zI, zJ, zK, hh, zL, zM, zN, hi, zO, zP int32
	var zQ, hj, zR, zS, zT, hk, zU, zV, zW, zX, Nf, Ng, Nh, hl, Ni, zY int32
	var Nj, Nk, Nl, zZ, Nm, Nn, No, Np, aq, z0, z1, mL, z2, z3, z4, Nq int32
	var Nr, Ns, Nt, Nu, mM, z5, z6, Nv, Nw, Nx, Ny, mN, z7, hm, z8, z9 int32
	var Aa, Ab, Ac, Ad, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, hn, Ae, Af, Ag, ho, Ah, Ai, Aj int32
	var hp, Ak, Al, Am, An, hq, Ao, Ap, Aq, Ar, As, At, Au, Av, Aw, Ax int32
	var Ay, Az, AA, AB, AC, AD, AE, AF, AG, AH, AI, AJ, AK, AL, AM, AN int32
	var Nz, NA, AO, NB, NC, ND, NE, cR, AP, AQ, AR, AS, cS, cT, cU, cV int32
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, AT int32
	var AU, AV, AW, cg, L, e5, e6, e7, mO, AX, AY, AZ, A0, A1, A2, S int32
	var hr, hs, ht, ar, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, A3, A4, hL, A5, A6, hM, A7, A8, hN, A9, Ba int32
	var hO, Bb, Bc, hP, Bd, Be, hQ, Bf, Bg, Bh, db, dc, dd, mP, e8, de int32
	var df, dg, dh, di, dj, dk, dl, dm, dn, do, dp, mQ, dq, dr, Bi, Bj int32
	var Bk, Bl, Bm, Bn, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, Bz int32
	var BA, BB, BC, BD, BE, BF, BG, BH, BI, BJ, BK, BL, BM, BN, BO, BP int32
	var BQ, BR int32
	var BS int64
	_, _, _, _ = BV, EW, GZ, Ix
	j = 0
	BT = m.G0
	b = BT - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	mR = m.G1
	e9 = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[0])))
	mS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[1])))
	if mS < 1 {
		goto a8
	}
	BU = *(*int32)(unsafe.Add(a, uint32(e9)+16))
	if BU != 16 {
		goto a8
	}
	mT = m.G1
	mU = mS + -1
	*(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[1]))) = mU
	ds = *(*int32)(unsafe.Add(a, uint32(mT+805924+mU<<2)+uint32(_consts[2])))
	BS = 0
	*(*int64)(unsafe.Add(a, uint32(ds)+8)) = BS
	*(*int64)(unsafe.Add(a, uint32(ds))) = BS
	BV = m.Env.PyObject_Init(m, ds, e9)
	a = m.M
	m.Env.PyObject_GC_Track(m, ds)
	a = m.M
	d = ds
eb:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < m1 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = m1 + 1
ec:
	m2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < m2 {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = m2 + 1
ed:
	m3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = m3
	m4 = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[3])))
	hR = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[4])))
	BY = *(*int32)(unsafe.Add(a, uint32(hR)+12))
	dt = m.Env.X_PyDict_GetItem_KnownHash(m, BX, hR, BY)
	a = m.M
	if dt == m3 {
		goto ee
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < m5 {
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = m5 + 1
ef:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dt
	bc = dt
eg:
	B2 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[5])))
	B3 = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	m9 = *(*int32)(unsafe.Add(a, uint32(B3)+72))
	if m9 == 0 {
		goto eh
	}
	B4 = m.T0[m9].(func(*base.Module, int32, int32) int32)(m, bc, m8)
	a = m.M
	hT = B4
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hT
	na = 1971
	if hT != 0 {
		goto ej
	}
	e5 = 0
	e6 = d
	e7 = na
r:
	mO = 0
	AX = e5
	AY = e6
	AZ = e7
	A0 = mO
	A1 = mO
	A2 = mO
ek:
	S = 0
	hr = AX
	hs = l1
	ht = S
	ar = b
	hu = AY
	hv = AZ
	hw = A0
	hx = S
	hy = A1
	hz = A2
	hA = S
	hB = S
	hC = S
	hD = S
	hE = S
	hF = S
	hG = S
	hH = S
	hI = S
	hJ = S
B:
	hK = *(*int32)(unsafe.Add(a, uint32(ar)+204))
	if hK == 0 {
		goto C
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < A3 {
		goto C
	}
	A4 = A3 + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = A4
	if A4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
C:
	hL = *(*int32)(unsafe.Add(a, uint32(ar)+200))
	if hL == 0 {
		goto D
	}
	A5 = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < A5 {
		goto D
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = A6
	if A6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
D:
	hM = *(*int32)(unsafe.Add(a, uint32(ar)+196))
	if hM == 0 {
		goto E
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < A7 {
		goto E
	}
	A8 = A7 + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = A8
	if A8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
E:
	hN = *(*int32)(unsafe.Add(a, uint32(ar)+192))
	if hN == 0 {
		goto F
	}
	A9 = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < A9 {
		goto F
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = Ba
	if Ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
F:
	hO = *(*int32)(unsafe.Add(a, uint32(ar)+148))
	if hO == 0 {
		goto G
	}
	Bb = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < Bb {
		goto G
	}
	Bc = Bb + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = Bc
	if Bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
G:
	hP = *(*int32)(unsafe.Add(a, uint32(ar)+132))
	if hP == 0 {
		goto H
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < Bd {
		goto H
	}
	Be = Bd + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = Be
	if Be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
H:
	hQ = *(*int32)(unsafe.Add(a, uint32(ar)+104))
	if hQ == 0 {
		goto I
	}
	Bf = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < Bf {
		goto I
	}
	Bg = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = Bg
	if Bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
I:
	Bh = m.G1
	Fn2460(m, Bh+62074, hv, Bh+2690)
	a = m.M
	db = hr
	dc = hs
	dd = ht
	mP = ar
	e8 = hu
	de = hw
	df = hx
	dg = hy
	dh = hz
	di = hA
	dj = hB
	dk = hC
	dl = hD
	dm = hE
	dn = hF
	do = hG
	dp = hH
	mQ = 0
	dq = hI
	dr = hJ
a9:
	if df == 0 {
		goto J
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < Bi {
		goto J
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = Bj
	if Bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
J:
	if di == 0 {
		goto K
	}
	Bk = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < Bk {
		goto K
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = Bl
	if Bl != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
K:
	if dq == 0 {
		goto L
	}
	Bm = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < Bm {
		goto L
	}
	Bn = Bm + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = Bn
	if Bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
L:
	if dd == 0 {
		goto M
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < Bo {
		goto M
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = Bp
	if Bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
M:
	if dj == 0 {
		goto N
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < Bq {
		goto N
	}
	Br = Bq + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = Br
	if Br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
N:
	if dk == 0 {
		goto O
	}
	Bs = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < Bs {
		goto O
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = Bt
	if Bt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
O:
	if dr == 0 {
		goto P
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < Bu {
		goto P
	}
	Bv = Bu + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = Bv
	if Bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
P:
	if dl == 0 {
		goto Q
	}
	Bw = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Bw {
		goto Q
	}
	Bx = Bw + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = Bx
	if Bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
Q:
	if dp == 0 {
		goto R
	}
	By = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < By {
		goto R
	}
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = Bz
	if Bz != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
R:
	if dm == 0 {
		goto S
	}
	BA = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < BA {
		goto S
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = BB
	if BB != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
S:
	if do == 0 {
		goto T
	}
	BC = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < BC {
		goto T
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = BD
	if BD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
T:
	if dn == 0 {
		goto U
	}
	BE = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < BE {
		goto U
	}
	BF = BE + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = BF
	if BF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
U:
	if de == 0 {
		goto V
	}
	BG = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < BG {
		goto V
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = BH
	if BH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
V:
	if dh == 0 {
		goto W
	}
	BI = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < BI {
		goto W
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = BJ
	if BJ != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
W:
	if dg == 0 {
		goto X
	}
	BK = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < BK {
		goto X
	}
	BL = BK + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = BL
	if BL != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
X:
	if db == 0 {
		goto Y
	}
	BM = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < BM {
		goto Y
	}
	BN = BM + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = BN
	if BN != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
Y:
	if dc == 0 {
		goto Z
	}
	BO = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < BO {
		goto Z
	}
	BP = BO + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = BP
	if BP != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
Z:
	BQ = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < BQ {
		goto ba
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = BR
	if BR != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
ba:
	m.G0 = mP + 208
	return mQ
a8:
	BW = *(*int32)(unsafe.Add(a, uint32(e9)+152))
	mV = m.T0[BW].(func(*base.Module, int32, int32) int32)(m, e9, 0)
	a = m.M
	if mV != 0 {
		d = mV
		goto eb
	}
	mW = 0
	mX = 1967
	mY = m.G5
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)))
	if 1073741823 < mZ {
		e5 = mW
		e6 = mY
		e7 = mX
		goto r
	}
	m0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(m0))) = mZ + 1
	e5 = mW
	e6 = m0
	e7 = mX
	goto r
ee:
	m6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if m6 == 0 {
		goto bb
	}
	BZ = m.G17
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)))
	B1 = m.Env.PyErr_GivenExceptionMatches(m, m6, B0)
	a = m.M
	if B1 != 0 {
		goto el
	}
	m7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = m7
	e5 = m7
	e6 = d
	e7 = 1971
	goto r
bb:
	hS = Fn2463(m, hR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = hS
	if hS != 0 {
		bc = hS
		goto eg
	}
	e5 = 0
	e6 = d
	e7 = 1971
	goto r
el:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bb
eh:
	B5 = m.Env.PyObject_GetAttr(m, bc, m8)
	a = m.M
	hT = B5
	goto ei
ej:
	nb = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nb {
		goto bc
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = nc
	if nc != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	B6 = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	B7 = m.G22
	if B6 == B7 {
		goto em
	}
	fa = b + 52
	fb = -2147483646
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	B8 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B8
	B9 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Ca = Fn2447(m, B9, fa, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Ca
	fc = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if fc == 0 {
		goto ab
	}
	nh = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < nh {
		goto ab
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = ni
	if ni != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
ab:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nj
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nk = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < nk {
		goto bd
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = nl
	if nl != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if I != 0 {
		goto en
	}
	h1 = 0
	AX = h1
	AY = d
	AZ = na
	A0 = nj
	A1 = h1
	A2 = h1
	goto ek
em:
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(hU)+8))
	nd = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < nd {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(hV))) = nd + 1
eo:
	ne = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < ne {
		goto ep
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = ne + 1
ep:
	hX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hW
	hY = 3
	hZ = b + 48
	nf = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < nf {
		fa = hZ
		fb = hY
		goto aa
	}
	ng = nf + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = ng
	if ng != 0 {
		fa = hZ
		fb = hY
		goto aa
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
	fa = hZ
	fb = hY
	goto aa
en:
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nm
	Cb = m.G1
	nn = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[6])))
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Cc = *(*int32)(unsafe.Add(a, uint32(h2)+4))
	no = *(*int32)(unsafe.Add(a, uint32(Cc)+72))
	if no == nm {
		goto eq
	}
	Cd = m.T0[no].(func(*base.Module, int32, int32) int32)(m, h2, nn)
	a = m.M
	bd = Cd
er:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bd
	as = 1973
	if bd != 0 {
		goto es
	}
	cg = 0
e:
	L = 0
	hr = cg
	hs = l1
	ht = L
	ar = b
	hu = d
	hv = as
	hw = L
	hx = I
	hy = L
	hz = L
	hA = L
	hB = L
	hC = L
	hD = L
	hE = L
	hF = L
	hG = L
	hH = L
	hI = L
	hJ = L
	goto B
eq:
	Ce = m.Env.PyObject_GetAttr(m, h2, nn)
	a = m.M
	bd = Ce
	goto er
es:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bd
	np = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < np {
		nq = bd
		goto et
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = np + 1
	Cf = *(*int32)(unsafe.Add(a, uint32(b)+192))
	nq = Cf
et:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nq
	Cg = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[7])))
	nr = 0
	Ci = m.Env.PyObject_VectorcallMethod(m, Ch, b+48, int32(-2147483646), nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Ci
	fd = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fd == nr {
		goto ac
	}
	ns = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < ns {
		goto ac
	}
	nt = ns + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = nt
	if nt != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	nu = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < nu {
		goto be
	}
	nv = nu + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = nv
	if nv != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
be:
	du = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = du
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if h4 == du {
		cg = du
		goto e
	}
	Cj = m.G1
	nw = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[8])))
	be = m.Env.X_PyType_Lookup(m, nw, nx)
	a = m.M
	if be == 0 {
		goto eu
	}
	Ck = *(*int32)(unsafe.Add(a, uint32(be)+4))
	ny = *(*int32)(unsafe.Add(a, uint32(Ck)+136))
	if ny != 0 {
		goto ev
	}
	nz = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nz {
		i = be
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = nz + 1
	i = be
bf:
	nB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nB
	Cn = m.G1
	nC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	nD = *(*int32)(unsafe.Add(a, uint32(nC)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[9])))
	bf = m.Env.X_PyType_Lookup(m, nD, nE)
	a = m.M
	if bf == nB {
		goto ew
	}
	nF = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)+136))
	if nG != 0 {
		goto ex
	}
	nH = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < nH {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = nH + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bf
	h5 = bf
	nI = nF
ez:
	Cp = m.G22
	if nI == Cp {
		goto eA
	}
	ff = b + 52
	fg = -2147483648
ad:
	nN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nN
	Cq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Cq
	Cr = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Cs = Fn2447(m, Cr, ff, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Cs
	fh = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fh == nN {
		goto ae
	}
	nO = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < nO {
		goto ae
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = nP
	if nP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	ib = *(*int32)(unsafe.Add(a, uint32(b)+196))
	nQ = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < nQ {
		goto bg
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = nR
	if nR != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
bg:
	nS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nS
	fi = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if fi == nS {
		goto af
	}
	nT = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < nT {
		goto bh
	}
	nU = nT + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = nU
	if nU != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	ic = *(*int32)(unsafe.Add(a, uint32(b)+204))
	nV = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < nV {
		goto bi
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = nW
	if nW != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
bi:
	T = b + 52
	ch = b + 48 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	dv = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Ct = *(*int32)(unsafe.Add(a, uint32(dv)+92))
	id = Ct
eB:
	bg = *(*int32)(unsafe.Add(a, uint32(id)))
	if bg == 0 {
		goto eC
	}
	Cu = m.G5
	if bg != Cu {
		goto eD
	}
eC:
	nX = *(*int32)(unsafe.Add(a, uint32(id)+4))
	if nX != 0 {
		id = nX
		goto eB
	}
	ie = 0
	dw = ie
	bh = ie
	U = ie
eE:
	Cw = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[10])))
	ih = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Cx = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	n1 = *(*int32)(unsafe.Add(a, uint32(Cx)+72))
	if n1 == 0 {
		goto eF
	}
	Cy = m.T0[n1].(func(*base.Module, int32, int32) int32)(m, ih, n0)
	a = m.M
	bi = Cy
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bi
	fj = 0
	if bi == fj {
		a2 = fj
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bi
	n2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < n2 {
		n3 = bi
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = n2 + 1
	CA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	n3 = CA
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n3
	CB = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dx
	if dx == 0 {
		a2 = fj
		goto b
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < n4 {
		n5 = dx
		goto eI
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = n4 + 1
	CC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	n5 = CC
eI:
	CD = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[12])))
	CF = m.Env.PyObject_VectorcallMethod(m, CE, b+48, int32(-2147483647), n5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = CF
	fk = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if fk == 0 {
		goto ag
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < n6 {
		goto ag
	}
	n7 = n6 + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = n7
	if n7 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	ii = *(*int32)(unsafe.Add(a, uint32(b)+192))
	n8 = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < n8 {
		goto bj
	}
	n9 = n8 + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = n9
	if n9 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	ij = *(*int32)(unsafe.Add(a, uint32(b)+196))
	oa = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < oa {
		goto bk
	}
	ob = oa + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = ob
	if ob != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
bk:
	oc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = oc
	ik = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ik == oc {
		a2 = fj
		goto b
	}
	CG = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	oe = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[8])))
	bj = m.Env.X_PyType_Lookup(m, od, oe)
	a = m.M
	if bj == 0 {
		goto eJ
	}
	CH = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	of = *(*int32)(unsafe.Add(a, uint32(CH)+136))
	if of != 0 {
		goto eK
	}
	og = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < og {
		D = bj
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = og + 1
	D = bj
bl:
	ok = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ok
	CM = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(b)+204))
	om = *(*int32)(unsafe.Add(a, uint32(ol)+4))
	on = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[9])))
	bk = m.Env.X_PyType_Lookup(m, om, on)
	a = m.M
	if bk == ok {
		goto eL
	}
	oo = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	op = *(*int32)(unsafe.Add(a, uint32(oo)+136))
	if op != 0 {
		goto eM
	}
	oq = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < oq {
		goto eN
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = oq + 1
eN:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bk
	im = bk
	or = oo
eO:
	CO = m.G22
	if or == CO {
		goto eP
	}
	fm = -2147483648
	fn = T
ah:
	ow = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ow
	CP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CP
	CQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	CR = Fn2447(m, CQ, fn, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = CR
	fo = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fo == ow {
		goto ai
	}
	ox = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < ox {
		goto ai
	}
	oy = ox + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = oy
	if oy != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	is = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oz = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < oz {
		goto bm
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = oA
	if oA != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
bm:
	oB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = oB
	oC = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if oC == oB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = oC
	it = *(*int32)(unsafe.Add(a, uint32(b)+204))
	oD = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < oD {
		goto bn
	}
	oE = oD + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = oE
	if oE != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	dy = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	CS = *(*int32)(unsafe.Add(a, uint32(dy)+92))
	iu = CS
eQ:
	bl = *(*int32)(unsafe.Add(a, uint32(iu)))
	if bl == 0 {
		goto eR
	}
	CT = m.G5
	if bl != CT {
		goto eS
	}
eR:
	oF = *(*int32)(unsafe.Add(a, uint32(iu)+4))
	if oF != 0 {
		iu = oF
		goto eQ
	}
	iv = 0
	dz = iv
	aW = iv
	aX = iv
eT:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = oI
	CV = m.G5
	if bm == CV {
		goto eU
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < oJ {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = oJ + 1
eV:
	O = 0
	ew = oI
	ex = O
	ey = O
	ez = O
	eA = O
	eB = O
	eC = O
	eD = O
	eE = O
	eF = O
	eG = O
	eH = O
	eI = O
	mK = bm
	eJ = O
	eK = l1
bo:
	zp = *(*int32)(unsafe.Add(a, uint32(dy)+92))
	hc = *(*int32)(unsafe.Add(a, uint32(zp)))
	*(*int32)(unsafe.Add(a, uint32(zp))) = dz
	if hc == 0 {
		goto ak
	}
	zq = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < zq {
		goto ak
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = zr
	if zr != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
ak:
	if aW == 0 {
		goto al
	}
	zs = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < zs {
		goto al
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = zt
	if zt != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
al:
	if aX == 0 {
		goto am
	}
	zu = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < zu {
		goto am
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = zv
	if zv != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
am:
	Na = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)+uint32(_consts[13])))
	hd = Fn2496(m, D, Nb)
	a = m.M
	zw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < zw {
		goto bp
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = zx
	if zx != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bp:
	if hd != 0 {
		goto eW
	}
	X = ew
	Y = ex
	c = b
	Z = d
	cf = as
	aa = ey
	ab = I
	ac = ez
	ad = eA
	ae = bm
	af = eB
	ag = eC
	ah = eD
	ai = eE
	aj = eF
	ak = eG
	al = eH
	am = bh
	an = eI
	ao = eJ
	ap = eK
an:
	he = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if he == 0 {
		goto ao
	}
	zC = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < zC {
		goto ao
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = zD
	if zD != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
ao:
	zE = 0
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = zE
	hf = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if hf == zE {
		goto ap
	}
	zF = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < zF {
		goto ap
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = zG
	if zG != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
ap:
	zH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = zH
	hg = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if hg == zH {
		goto aq
	}
	zI = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < zI {
		goto aq
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = zJ
	if zJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
aq:
	zK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = zK
	hh = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if hh == zK {
		goto ar
	}
	zL = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < zL {
		goto ar
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = zM
	if zM != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
ar:
	zN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = zN
	hi = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if hi == zN {
		goto as
	}
	zO = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < zO {
		goto as
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = zP
	if zP != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
as:
	zQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = zQ
	hj = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if hj == zQ {
		goto at
	}
	zR = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < zR {
		goto at
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = zS
	if zS != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
at:
	zT = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = zT
	hk = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if hk == zT {
		goto au
	}
	zU = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < zU {
		goto au
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = zV
	if zV != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
au:
	zW = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = zW
	zX = m.G1
	Fn2460(m, zX+62074, 1974, zX+2690)
	a = m.M
	Fn2770(m, dv, c+148, c+192, c+200)
	a = m.M
	Nf = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Nf
	Ng = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Ng
	Nh = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = Nh
	hl = m.Env.PyTuple_FromArray(m, c+92, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = hl
	if hl == zW {
		goto av
	}
	Ni = *(*int32)(unsafe.Add(a, uint32(i)+4))
	zY = *(*int32)(unsafe.Add(a, uint32(Ni)+64))
	if zY != 0 {
		goto eX
	}
	Nj = m.Env.PyObject_Call(m, i, hl, int32(0))
	a = m.M
	aq = Nj
bq:
	z0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z0 {
		goto br
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z1
	if z1 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
br:
	mL = *(*int32)(unsafe.Add(a, uint32(c)+196))
	z2 = *(*int32)(unsafe.Add(a, uint32(mL)))
	if 1073741823 < z2 {
		goto bs
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(mL))) = z3
	if z3 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, mL)
	a = m.M
bs:
	z4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = z4
	if aq == z4 {
		goto av
	}
	Nq = m.G12
	if aq == Nq {
		goto bt
	}
	Nr = m.G11
	if aq == Nr {
		goto bt
	}
	Ns = m.G5
	if aq != Ns {
		goto eY
	}
bt:
	Nt = m.G12
	mM = base.B2i32(aq == Nt)
eZ:
	z5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < z5 {
		goto bu
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = z6
	if z6 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bu:
	if mM < 0 {
		goto av
	}
	if mM != 0 {
		goto e0
	}
	Nv = m.Env.PyThreadState_Get(m)
	a = m.M
	Nw = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Nx = *(*int32)(unsafe.Add(a, uint32(c)+192))
	Ny = *(*int32)(unsafe.Add(a, uint32(c)+200))
	Fn2485(m, Nv, Nw, Nx, Ny)
	a = m.M
	mN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = mN
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = mN
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = mN
av:
	z7 = *(*int32)(unsafe.Add(a, uint32(dv)+92))
	hm = *(*int32)(unsafe.Add(a, uint32(z7)))
	*(*int32)(unsafe.Add(a, uint32(z7))) = dw
	if hm == 0 {
		goto aw
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < z8 {
		goto aw
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = z9
	if z9 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
aw:
	if U == 0 {
		goto ax
	}
	Aa = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < Aa {
		goto ax
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Ab
	if Ab != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ax:
	if am == 0 {
		eL = X
		eM = Y
		eN = c
		eO = Z
		eP = cf
		eQ = aa
		eR = ab
		eS = ac
		eT = ad
		eU = ae
		eV = af
		eW = ag
		eX = ah
		eY = ai
		eZ = aj
		e0 = ak
		e1 = al
		e2 = an
		e3 = ao
		e4 = ap
		goto s
	}
	Ac = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < Ac {
		eL = X
		eM = Y
		eN = c
		eO = Z
		eP = cf
		eQ = aa
		eR = ab
		eS = ac
		eT = ad
		eU = ae
		eV = af
		eW = ag
		eX = ah
		eY = ai
		eZ = aj
		e0 = ak
		e1 = al
		e2 = an
		e3 = ao
		e4 = ap
		goto s
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = Ad
	if Ad != 0 {
		eL = X
		eM = Y
		eN = c
		eO = Z
		eP = cf
		eQ = aa
		eR = ab
		eS = ac
		eT = ad
		eU = ae
		eV = af
		eW = ag
		eX = ah
		eY = ai
		eZ = aj
		e0 = ak
		e1 = al
		e2 = an
		e3 = ao
		e4 = ap
		goto s
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	eL = X
	eM = Y
	eN = c
	eO = Z
	eP = cf
	eQ = aa
	eR = ab
	eS = ac
	eT = ad
	eU = ae
	eV = af
	eW = ag
	eX = ah
	eY = ai
	eZ = aj
	e0 = ak
	e1 = al
	e2 = an
	e3 = ao
	e4 = ap
s:
	hr = eL
	hs = e4
	ht = eM
	ar = eN
	hu = eO
	hv = eP
	hw = eQ
	hx = eR
	hy = eS
	hz = eT
	hA = eU
	hB = eV
	hC = eW
	hD = eX
	hE = eY
	hF = eZ
	hG = e0
	hH = e1
	hI = e2
	hJ = e3
	goto B
ev:
	nA = m.T0[ny].(func(*base.Module, int32, int32, int32) int32)(m, be, h4, nw)
	a = m.M
	if nA == 0 {
		cg = du
		goto e
	}
	i = nA
	goto bf
eu:
	Cl = m.G4
	Cm = *(*int32)(unsafe.Add(a, uint32(Cl)))
	m.Env.PyErr_SetObject(m, Cm, nx)
	a = m.M
	cg = du
	goto e
f:
	AT = m.G5
	AU = *(*int32)(unsafe.Add(a, uint32(AT)))
	if 1073741823 < AU {
		AW = AT
		goto e1
	}
	AV = m.G5
	*(*int32)(unsafe.Add(a, uint32(AV))) = AU + 1
	AW = AV
e1:
	db = cS
	dc = da
	dd = cT
	mP = cU
	e8 = cV
	de = cW
	df = cX
	dg = cY
	dh = cZ
	di = c0
	dj = c1
	dk = c2
	dl = c3
	dm = c4
	dn = c5
	do = c6
	dp = c7
	mQ = AW
	dq = c8
	dr = c9
	goto a9
ay:
	AP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < AP {
		goto bv
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = AQ
	if AQ != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bv:
	if cR != 0 {
		goto e2
	}
	hr = ew
	hs = eK
	ht = ex
	ar = b
	hu = d
	hv = as
	hw = ey
	hx = I
	hy = ez
	hz = eA
	hA = bm
	hB = eB
	hC = eC
	hD = eD
	hE = eE
	hF = eF
	hG = eG
	hH = eH
	hI = eI
	hJ = eJ
	goto B
e3:
	Nz = m.G1
	NA = m.Env.Py_EnterRecursiveCall(m, Nz+8445)
	a = m.M
	if NA != 0 {
		goto bw
	}
	AO = m.T0[zB].(func(*base.Module, int32, int32, int32) int32)(m, i, zA, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if AO != 0 {
		cR = AO
		goto ay
	}
	NB = m.Env.PyErr_Occurred(m)
	a = m.M
	if NB != 0 {
		goto bw
	}
	NC = m.G1
	ND = m.G18
	NE = *(*int32)(unsafe.Add(a, uint32(ND)))
	m.Env.PyErr_SetString(m, NE, NC+40250)
	a = m.M
bw:
	cR = 0
	goto ay
bx:
	m.Env.X_Py_Dealloc(m, AK)
	a = m.M
	cS = Au
	cT = Av
	cU = Aw
	cV = Ax
	cW = Ay
	cX = Az
	cY = AA
	cZ = AB
	c0 = AC
	c1 = AD
	c2 = AE
	c3 = AF
	c4 = AG
	c5 = AH
	c6 = AI
	c7 = AJ
	c8 = AL
	c9 = AM
	da = AN
	goto f
e0:
	hn = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if hn == 0 {
		goto az
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < Ae {
		goto az
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = Af
	if Af != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
az:
	Ag = 0
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = Ag
	ho = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if ho == Ag {
		goto aA
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < Ah {
		goto aA
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = Ai
	if Ai != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
aA:
	Aj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = Aj
	hp = *(*int32)(unsafe.Add(a, uint32(c)+200))
	if hp == Aj {
		goto aB
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < Ak {
		goto aB
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = Al
	if Al != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
aB:
	Am = 0
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = Am
	An = *(*int32)(unsafe.Add(a, uint32(dv)+92))
	hq = *(*int32)(unsafe.Add(a, uint32(An)))
	*(*int32)(unsafe.Add(a, uint32(An))) = dw
	if hq == Am {
		goto aC
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < Ao {
		goto aC
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = Ap
	if Ap != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
aC:
	if U == 0 {
		goto aD
	}
	Aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < Aq {
		goto aD
	}
	Ar = Aq + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Ar
	if Ar != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aD:
	if am == 0 {
		cS = X
		cT = Y
		cU = c
		cV = Z
		cW = aa
		cX = ab
		cY = ac
		cZ = ad
		c0 = ae
		c1 = af
		c2 = ag
		c3 = ah
		c4 = ai
		c5 = aj
		c6 = ak
		c7 = al
		c8 = an
		c9 = ao
		da = ap
		goto f
	}
	As = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < As {
		cS = X
		cT = Y
		cU = c
		cV = Z
		cW = aa
		cX = ab
		cY = ac
		cZ = ad
		c0 = ae
		c1 = af
		c2 = ag
		c3 = ah
		c4 = ai
		c5 = aj
		c6 = ak
		c7 = al
		c8 = an
		c9 = ao
		da = ap
		goto f
	}
	At = As + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = At
	if At != 0 {
		cS = X
		cT = Y
		cU = c
		cV = Z
		cW = aa
		cX = ab
		cY = ac
		cZ = ad
		c0 = ae
		c1 = af
		c2 = ag
		c3 = ah
		c4 = ai
		c5 = aj
		c6 = ak
		c7 = al
		c8 = an
		c9 = ao
		da = ap
		goto f
	}
	Au = X
	Av = Y
	Aw = c
	Ax = Z
	Ay = aa
	Az = ab
	AA = ac
	AB = ad
	AC = ae
	AD = af
	AE = ag
	AF = ah
	AG = ai
	AH = aj
	AI = ak
	AJ = al
	AK = am
	AL = an
	AM = ao
	AN = ap
	goto bx
t:
	Fn2410(m, U)
	a = m.M
	Fn2410(m, dw)
	a = m.M
	Fn2410(m, bh)
	a = m.M
	MZ = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(MZ)+uint32(_consts[13])))
	M0 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	zi = *(*int32)(unsafe.Add(a, uint32(M0)+64))
	if zi != 0 {
		goto e4
	}
	M1 = m.Env.PyObject_Call(m, i, zh, int32(0))
	a = m.M
	cQ = M1
by:
	zk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < zk {
		goto bz
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = zl
	if zl != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bz:
	M8 = m.G5
	if cQ == 0 {
		eL = bX
		eM = bY
		eN = bZ
		eO = b0
		eP = hb
		eQ = b1
		eR = b2
		eS = b3
		eT = b4
		eU = M8
		eV = b5
		eW = b6
		eX = b7
		eY = b8
		eZ = b9
		e0 = ca
		e1 = cb
		e2 = cc
		e3 = cd
		e4 = ce
		goto s
	}
	zm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	M9 = m.G5
	if 1073741823 < zm {
		cS = bX
		cT = bY
		cU = bZ
		cV = b0
		cW = b1
		cX = b2
		cY = b3
		cZ = b4
		c0 = M9
		c1 = b5
		c2 = b6
		c3 = b7
		c4 = b8
		c5 = b9
		c6 = ca
		c7 = cb
		c8 = cc
		c9 = cd
		da = ce
		goto f
	}
	zn = zm + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = zn
	zo = m.G5
	if zn != 0 {
		cS = bX
		cT = bY
		cU = bZ
		cV = b0
		cW = b1
		cX = b2
		cY = b3
		cZ = b4
		c0 = zo
		c1 = b5
		c2 = b6
		c3 = b7
		c4 = b8
		c5 = b9
		c6 = ca
		c7 = cb
		c8 = cc
		c9 = cd
		da = ce
		goto f
	}
	Au = bX
	Av = bY
	Aw = bZ
	Ax = b0
	Ay = b1
	Az = b2
	AA = b3
	AB = b4
	AC = zo
	AD = b5
	AE = b6
	AF = b7
	AG = b8
	AH = b9
	AI = ca
	AJ = cb
	AK = cQ
	AL = cc
	AM = cd
	AN = ce
	goto bx
g:
	MC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, MC)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aU
	MD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2410(m, MD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aU
	ME = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2410(m, ME)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	MF = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2410(m, MF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aU
	Fn2410(m, aU)
	a = m.M
	MG = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn2410(m, MG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	MH = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2410(m, MH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aU
	MI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2410(m, MI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	y9 = m.G1
	Fn2460(m, y9+62074, cP, y9+2690)
	a = m.M
	Fn2770(m, dy, b+200, b+192, b+148)
	a = m.M
	MJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = MJ
	MK = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = MK
	ML = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ML
	mF = m.Env.PyTuple_FromArray(m, b+92, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mF
	if mF == aU {
		goto aE
	}
	aV = Fn2496(m, D, mF)
	a = m.M
	za = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < za {
		goto bA
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = zb
	if zb != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bA:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+196))
	zc = *(*int32)(unsafe.Add(a, uint32(mG)))
	if 1073741823 < zc {
		goto bB
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(mG))) = zd
	if zd != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, mG)
	a = m.M
bB:
	ze = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ze
	if aV == ze {
		goto aE
	}
	MM = m.G12
	if aV == MM {
		goto bC
	}
	MN = m.G11
	if aV == MN {
		goto bC
	}
	MO = m.G5
	if aV != MO {
		goto e5
	}
bC:
	MP = m.G12
	mH = base.B2i32(aV == MP)
e6:
	zf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < zf {
		goto bD
	}
	zg = zf + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = zg
	if zg != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
bD:
	if mH < 0 {
		goto aE
	}
	if mH != 0 {
		goto e7
	}
	MR = m.Env.PyThreadState_Get(m)
	a = m.M
	MS = *(*int32)(unsafe.Add(a, uint32(b)+200))
	MT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	MU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2485(m, MR, MS, MT, MU)
	a = m.M
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mI
aE:
	Fn2774(m, dy, aW, dz, aX)
	a = m.M
	MV = m.G5
	X = bI
	Y = bJ
	c = b
	Z = d
	cf = as
	aa = bK
	ab = I
	ac = bL
	ad = bM
	ae = MV
	af = bN
	ag = bO
	ah = bP
	ai = bQ
	aj = bR
	ak = bS
	al = bT
	am = bh
	an = bU
	ao = bV
	ap = bW
	goto an
bE:
	aC = 0
	bI = y5
	bJ = aC
	bK = aC
	bL = y6
	bM = y7
	bN = aC
	bO = aC
	bP = aC
	bQ = aC
	bR = aC
	bS = aC
	bT = aC
	bU = e
	cP = y8
	bV = aC
	bW = l1
	goto g
bF:
	y5 = y2
	y6 = y3
	y7 = 0
	y8 = y4
	goto bE
l:
	y2 = 0
	y3 = eu
	y4 = ev
	goto bF
bG:
	y1 = 0
	y2 = y1
	y3 = y1
	y4 = y0
	goto bF
bH:
	bI = yM
	bJ = yN
	bK = yO
	bL = yP
	bM = yQ
	bN = yR
	bO = yS
	bP = yT
	bQ = yU
	bR = yV
	bS = yW
	bT = yX
	bU = aY
	cP = yY
	bV = yZ
	bW = l1
	goto g
bI:
	R = 0
	yM = R
	yN = R
	yO = R
	yP = yL
	yQ = R
	yR = R
	yS = R
	yT = R
	yU = R
	yV = R
	yW = R
	yX = R
	yY = 1983
	yZ = R
	goto bH
bJ:
	aB = 0
	yM = yI
	yN = aZ
	yO = aB
	yP = yJ
	yQ = aB
	yR = aB
	yS = aB
	yT = aB
	yU = aB
	yV = aB
	yW = aB
	yX = aB
	yY = yK
	yZ = aB
	goto bH
bK:
	yI = yG
	yJ = 0
	yK = yH
	goto bJ
bL:
	if yt == 0 {
		goto e8
	}
	Mt = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[10])))
	mC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Mu = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	yv = *(*int32)(unsafe.Add(a, uint32(Mu)+72))
	if yv == 0 {
		goto e9
	}
	Mv = m.T0[yv].(func(*base.Module, int32, int32) int32)(m, mC, yu)
	a = m.M
	bH = Mv
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bH
	yw = 1985
	if bH != 0 {
		goto fb
	}
	yG = 0
	yH = yw
	goto bK
u:
	bI = gY
	bJ = 0
	bK = gZ
	bL = g0
	bM = g1
	bN = h
	bO = g2
	bP = g3
	bQ = g4
	bR = g5
	bS = g6
	bT = g7
	bU = g8
	cP = g9
	bV = ha
	bW = f
	goto g
bM:
	aT = 0
	gY = aT
	gZ = aT
	g0 = ys
	g1 = aT
	g2 = N
	g3 = aT
	g4 = aT
	g5 = aT
	g6 = aT
	g7 = aT
	g8 = e
	g9 = 1998
	ha = aT
	goto u
bN:
	bG = 0
	gY = yq
	gZ = bG
	g0 = yr
	g1 = bG
	g2 = N
	g3 = bG
	g4 = bG
	g5 = bG
	g6 = bG
	g7 = bG
	g8 = e
	g9 = iY
	ha = B
	goto u
bO:
	yq = 0
	yr = iZ
	goto bN
bP:
	Fn2410(m, aW)
	a = m.M
	Fn2410(m, dz)
	a = m.M
	Fn2410(m, aX)
	a = m.M
	Mq = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[13])))
	gX = Fn2496(m, D, Mr)
	a = m.M
	ym = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ym {
		goto bQ
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = yn
	if yn != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
bQ:
	Ms = m.G5
	if gX != 0 {
		goto fc
	}
	X = ek
	Y = 0
	c = b
	Z = d
	cf = as
	aa = el
	ab = I
	ac = em
	ad = en
	ae = Ms
	af = h
	ag = N
	ah = eo
	ai = ep
	aj = eq
	ak = er
	al = es
	am = bh
	an = et
	ao = B
	ap = f
	goto an
fd:
	Mk = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2410(m, Mk)
	a = m.M
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mA
	Ml = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2410(m, Ml)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mA
	Mm = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2410(m, Mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mA
	Mn = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Mo = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Mp = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn2774(m, dE, Mn, Mo, Mp)
	a = m.M
	ek = gN
	el = gO
	em = gP
	en = gQ
	eo = gR
	ep = gS
	eq = gT
	er = gU
	es = gV
	et = gW
	goto bP
fe:
	L9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2410(m, L9)
	a = m.M
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cO
	Ma = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2410(m, Ma)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cO
	Mb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2410(m, Mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cO
	Mc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Md = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Me = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2774(m, dH, Mc, Md, Me)
	a = m.M
	Mf = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn2410(m, Mf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cO
	Mg = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn2410(m, Mg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cO
	Mh = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn2410(m, Mh)
	a = m.M
	Mi = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[13])))
	ej = Fn2496(m, G, Mj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ej
	yi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < yi {
		goto bR
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = yj
	if yj != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bR:
	if ej == 0 {
		bI = k
		bJ = cO
		bK = l
		bL = n
		bM = o
		bN = h
		bO = N
		bP = p
		bQ = q
		bR = r
		bS = s
		bT = t
		bU = u
		cP = iY
		bV = B
		bW = f
		goto g
	}
	yk = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < yk {
		goto bS
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = yl
	if yl != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 0
	ek = k
	el = l
	em = n
	en = o
	eo = p
	ep = q
	eq = r
	er = s
	es = t
	et = u
	goto bP
aF:
	LH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, LH)
	a = m.M
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aR
	LI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2410(m, LI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aR
	LJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2410(m, LJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	LK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2410(m, LK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aR
	Fn2410(m, aR)
	a = m.M
	LL = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn2410(m, LL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	LM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2410(m, LM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aR
	LN = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2410(m, LN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	x9 = 2000
	ya = m.G1
	Fn2460(m, ya+62074, x9, ya+2690)
	a = m.M
	Fn2770(m, dE, b+148, b+192, b+200)
	a = m.M
	LO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = LO
	LP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = LP
	LQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LQ
	mw = m.Env.PyTuple_FromArray(m, b+92, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mw
	if mw == aR {
		goto aG
	}
	aS = Fn2496(m, G, mw)
	a = m.M
	yb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < yb {
		goto bT
	}
	yc = yb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = yc
	if yc != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bT:
	mx = *(*int32)(unsafe.Add(a, uint32(b)+196))
	yd = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < yd {
		goto bU
	}
	ye = yd + -1
	*(*int32)(unsafe.Add(a, uint32(mx))) = ye
	if ye != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, mx)
	a = m.M
bU:
	yf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = yf
	if aS == yf {
		goto aG
	}
	LR = m.G12
	if aS == LR {
		goto bV
	}
	LS = m.G11
	if aS == LS {
		goto bV
	}
	LT = m.G5
	if aS != LT {
		goto ff
	}
bV:
	LU = m.G12
	my = base.B2i32(aS == LU)
fg:
	yg = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < yg {
		goto bW
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = yh
	if yh != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bW:
	if my < 0 {
		goto aG
	}
	if my != 0 {
		goto fd
	}
	LW = m.Env.PyThreadState_Get(m)
	a = m.M
	LX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	LY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	LZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2485(m, LW, LX, LY, LZ)
	a = m.M
	mz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mz
aG:
	L0 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	L7 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	L8 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn2774(m, dE, L0, L7, L8)
	a = m.M
	gY = gN
	gZ = gO
	g0 = gP
	g1 = gQ
	g2 = N
	g3 = gR
	g4 = gS
	g5 = gT
	g6 = gU
	g7 = gV
	g8 = gW
	g9 = x9
	ha = B
	goto u
a:
	Ll = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, Ll)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bb
	Lm = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2410(m, Lm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bb
	Ln = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2410(m, Ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bb
	Lo = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2410(m, Lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bb
	Fn2410(m, v)
	a = m.M
	Lp = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn2410(m, Lp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	Lq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2410(m, Lq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bb
	Lr = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2410(m, Lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	Fn2410(m, w)
	a = m.M
	x0 = m.G1
	Fn2460(m, x0+62074, x, x0+2690)
	a = m.M
	Fn2770(m, dH, b+200, b+192, b+148)
	a = m.M
	Ls = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Ls
	Lt = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Lt
	Lu = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Lu
	ms = m.Env.PyTuple_FromArray(m, b+92, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ms
	if ms == bb {
		goto aH
	}
	aA = Fn2496(m, Q, ms)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	x1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < x1 {
		goto bX
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = x2
	if x2 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bX:
	mt = *(*int32)(unsafe.Add(a, uint32(b)+196))
	x3 = *(*int32)(unsafe.Add(a, uint32(mt)))
	if 1073741823 < x3 {
		goto bY
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(mt))) = x4
	if x4 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, mt)
	a = m.M
bY:
	x5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = x5
	if aA == x5 {
		goto aH
	}
	Lv = m.G12
	if aA == Lv {
		goto bZ
	}
	Lw = m.G11
	if aA == Lw {
		goto bZ
	}
	Lx = m.G5
	if aA != Lx {
		goto fh
	}
bZ:
	Ly = m.G12
	mu = base.B2i32(aA == Ly)
fi:
	x6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < x6 {
		goto b0
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = x7
	if x7 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
b0:
	x8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x8
	if mu < x8 {
		goto aH
	}
	if mu != 0 {
		goto fe
	}
	LA = m.Env.PyThreadState_Get(m)
	a = m.M
	LB = *(*int32)(unsafe.Add(a, uint32(b)+200))
	LC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	LD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2485(m, LA, LB, LC, LD)
	a = m.M
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mv
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mv
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mv
aH:
	LE = *(*int32)(unsafe.Add(a, uint32(b)+172))
	LF = *(*int32)(unsafe.Add(a, uint32(b)+168))
	LG = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2774(m, dH, LE, LF, LG)
	a = m.M
	gN = k
	gO = l
	gP = n
	gQ = o
	gR = p
	gS = q
	gT = r
	gU = s
	gV = t
	gW = u
	goto aF
h:
	aQ = 0
	k = aQ
	v = cL
	l = aQ
	n = aQ
	o = aQ
	p = aQ
	q = aQ
	r = aQ
	s = aQ
	t = aQ
	u = e
	w = cM
	x = cN
	goto a
v:
	cL = 0
	cM = gL
	cN = gM
	goto h
b1:
	xZ = 0
	cL = xZ
	cM = xZ
	cN = xY
	goto h
m:
	Fn2410(m, eh)
	a = m.M
	Fn2410(m, eg)
	a = m.M
	xY = ei
	goto b1
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = xX
	eg = xV
	eh = xW
	ei = fI
	goto m
aI:
	xV = jp
	xW = jo
	xX = 1
	goto b2
i:
	ba = 0
	k = ba
	v = ba
	l = ba
	n = ba
	o = ba
	p = cH
	q = ba
	r = ba
	s = ba
	t = cI
	u = e
	w = cJ
	x = cK
	goto a
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = xS
	cH = a0
	cI = xT
	cJ = 0
	cK = xU
	goto i
j:
	xS = 1
	xT = dS
	xU = 2012
	goto b3
aJ:
	GL = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[14])))
	ki = *(*int32)(unsafe.Add(a, uint32(d)+12))
	GM = *(*int32)(unsafe.Add(a, uint32(ki)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(GM)+72))
	if s6 == 0 {
		goto fj
	}
	GN = m.T0[s6].(func(*base.Module, int32, int32) int32)(m, ki, s5)
	a = m.M
	aF = GN
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aF
	kj = 0
	kk = 2030
	if aF == kj {
		cH = g
		cI = aE
		cJ = kj
		cK = kk
		goto i
	}
	GP = m.G1
	s7 = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[15])))
	GQ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	s8 = *(*int32)(unsafe.Add(a, uint32(GQ)+72))
	if s8 == 0 {
		goto fl
	}
	GR = m.T0[s8].(func(*base.Module, int32, int32) int32)(m, aF, s7)
	a = m.M
	kl = GR
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kl
	if kl == 0 {
		cH = g
		cI = aE
		cJ = kj
		cK = kk
		goto i
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < s9 {
		goto b4
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ta
	if ta != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
b4:
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = km
	GT = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	GV = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[16])))
	tb = Fn2674(m, GU, GV)
	a = m.M
	if tb < km {
		cH = g
		cI = aE
		cJ = km
		cK = kk
		goto i
	}
	kn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	tc = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < tc {
		goto b5
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = td
	if td != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
b5:
	ko = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ko
	if tb == ko {
		y = ko
		z = aE
		goto b6
	}
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = kp
	GW = m.G5
	if g != GW {
		goto fn
	}
	te = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = te + 14935
	GX = m.G4
	GY = *(*int32)(unsafe.Add(a, uint32(GX)))
	GZ = m.Env.PyErr_Format(m, GY, te+104551, b+16)
	a = m.M
	G2 = m.G5
	cH = G2
	cI = aE
	cJ = kp
	cK = 2032
	goto i
b7:
	g = s4
	aE = 0
	goto aJ
b8:
	if sw == 0 {
		s4 = a0
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 0
	Gs = m.Env.PyDict_Size(m, a0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Gs
	sx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < sx {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = sx + 1
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a0
	Gt = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2410(m, Gt)
	a = m.M
	sy = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = sy
	sz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = sz
	sA = sy
	f0 = sz
fp:
	Gu = *(*int32)(unsafe.Add(a, uint32(b)+188))
	sB = 1
	sC = Fn2677(m, sA, Gu, b+160, 0, b+196, sB)
	a = m.M
	switch sC + sB {
	case 0:
		xS = sC
		xT = f0
		xU = 2011
		goto b3
	case 1:
		goto fq
	default:
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2410(m, f0)
	a = m.M
	sD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = sD
	Gv = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[17])))
	Gw = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	sF = *(*int32)(unsafe.Add(a, uint32(Gw)+72))
	if sF == sD {
		goto fr
	}
	Gx = m.T0[sF].(func(*base.Module, int32, int32) int32)(m, dS, sE)
	a = m.M
	j8 = Gx
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j8
	if j8 == 0 {
		goto j
	}
	j9 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j9
	if j9 == 0 {
		goto j
	}
	sG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < sG {
		sH = j9
		goto ft
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = sG + 1
	Gz = *(*int32)(unsafe.Add(a, uint32(b)+192))
	sH = Gz
ft:
	*(*int32)(unsafe.Add(a, uint32(sH)+16)) = h
	GA = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[18])))
	ka = *(*int32)(unsafe.Add(a, uint32(d)+12))
	GB = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	sJ = *(*int32)(unsafe.Add(a, uint32(GB)+72))
	if sJ == 0 {
		goto fu
	}
	GC = m.T0[sJ].(func(*base.Module, int32, int32) int32)(m, ka, sI)
	a = m.M
	a4 = GC
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a4
	if a4 == 0 {
		goto j
	}
	GE = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	GF = m.G32
	if GE != GF {
		goto fw
	}
	sK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < sK {
		goto fx
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = sK + 1
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a4
fy:
	kc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	sO = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < sO {
		goto b9
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = sP
	if sP != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, kc)
	a = m.M
b9:
	sQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sQ
	GG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	GH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	sR = m.Env.PyNumber_Add(m, GG, GH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = sR
	if sR == sQ {
		goto j
	}
	kd = *(*int32)(unsafe.Add(a, uint32(b)+192))
	sS = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < sS {
		goto ca
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = sT
	if sT != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	ke = *(*int32)(unsafe.Add(a, uint32(b)+204))
	sU = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < sU {
		goto cb
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = sV
	if sV != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
cb:
	sW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sW
	GI = *(*int32)(unsafe.Add(a, uint32(b)+196))
	GJ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	sX = Fn2496(m, GI, GJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sX
	if sX == sW {
		goto j
	}
	kf = *(*int32)(unsafe.Add(a, uint32(b)+196))
	sY = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < sY {
		goto cc
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = sZ
	if sZ != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	kg = *(*int32)(unsafe.Add(a, uint32(b)+148))
	s0 = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < s0 {
		goto cd
	}
	s1 = s0 + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = s1
	if s1 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	kh = *(*int32)(unsafe.Add(a, uint32(b)+204))
	s2 = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < s2 {
		goto ce
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = s3
	if s3 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	GK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	sA = GK
	f0 = dS
	goto fp
w:
	FW = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, FW)
	a = m.M
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bu
	FX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2410(m, FX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bu
	FY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2410(m, FY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	FZ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2410(m, FZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bu
	Fn2410(m, fW)
	a = m.M
	F0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn2410(m, F0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bu
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2410(m, F1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bu
	F2 = m.G14
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)))
	sa = Fn2772(m, fP, F3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sa
	if sa == bu {
		sv = dP
		goto fz
	}
	sb = m.G1
	Fn2460(m, sb+62074, dP, sb+2690)
	a = m.M
	Fn2770(m, fP, b+200, b+148, b+132)
	a = m.M
	jY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	sc = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < sc {
		ck = jY
		goto fA
	}
	*(*int32)(unsafe.Add(a, uint32(jY))) = sc + 1
	F4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ck = F4
fA:
	sd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = sd
	F5 = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(F5)+uint32(_consts[19])))
	dQ = Fn2441(m, F6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dQ
	if dQ == sd {
		goto n
	}
	F7 = m.G1
	se = *(*int32)(unsafe.Add(a, uint32(F7)+uint32(_consts[20])))
	F8 = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	sf = *(*int32)(unsafe.Add(a, uint32(F8)+72))
	if sf == 0 {
		goto fB
	}
	F9 = m.T0[sf].(func(*base.Module, int32, int32) int32)(m, dQ, se)
	a = m.M
	jZ = F9
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jZ
	if jZ == 0 {
		goto n
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	sg = *(*int32)(unsafe.Add(a, uint32(j0)))
	if 1073741823 < sg {
		goto cf
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(j0))) = sh
	if sh != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, j0)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Gb = *(*int32)(unsafe.Add(a, uint32(j1)+4))
	Gc = m.G22
	if Gb != Gc {
		fX = -2147483647
		fY = T
		goto aK
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(j1)+8))
	si = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < si {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(j2))) = si + 1
fD:
	sj = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < sj {
		goto fE
	}
	*(*int32)(unsafe.Add(a, uint32(j3))) = sj + 1
fE:
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j3
	j5 = 2
	j6 = b + 48
	sk = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < sk {
		fX = j5
		fY = j6
		goto aK
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = sl
	if sl != 0 {
		fX = j5
		fY = j6
		goto aK
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
	fX = j5
	fY = j6
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ck
	Gd = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gd
	Ge = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dR = Fn2447(m, Ge, fY, fX)
	a = m.M
	Gf = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2410(m, Gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	j7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	sm = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < sm {
		goto cg
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = sn
	if sn != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
cg:
	so = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = so
	if dR == so {
		goto n
	}
	sp = 0
	Fn2495(m, dR, sp, sp, ck)
	a = m.M
	sq = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < sq {
		goto n
	}
	sr = sq + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = sr
	if sr != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
n:
	fZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cl
	Gg = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, Gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cl
	Gh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2410(m, Gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cl
	Fn2410(m, cl)
	a = m.M
	Gi = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2410(m, Gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	Fn2773(m, fZ, b+116, b+112, b+108)
	a = m.M
	Fn2770(m, fZ, b+128, b+124, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cl
	ss = 2022
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ss
	st = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < st {
		goto ch
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = su
	if su != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ch:
	Gj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Gk = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Gl = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn2774(m, fZ, Gj, Gk, Gl)
	a = m.M
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Go = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn2485(m, fZ, Gm, Gn, Go)
	a = m.M
	cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cm
	sv = ss
fz:
	Gp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Gq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Gr = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn2774(m, fP, Gp, Gq, Gr)
	a = m.M
	xY = sv
	goto b1
x:
	fW = 0
	dP = fV
	goto w
ci:
	if rQ == 0 {
		goto fF
	}
	rR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < rR {
		av = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = rR + 1
	av = h
o:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	FK = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	FL = m.G22
	if FK != FL {
		fT = -2147483647
		fU = ch
		goto aL
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jQ
	jR = *(*int32)(unsafe.Add(a, uint32(jP)+8))
	rS = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < rS {
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(jQ))) = rS + 1
fG:
	rT = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < rT {
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(jR))) = rT + 1
fH:
	jS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jR
	jT = 2
	jU = b + 48
	rU = *(*int32)(unsafe.Add(a, uint32(jS)))
	if 1073741823 < rU {
		fT = jT
		fU = jU
		goto aL
	}
	rV = rU + -1
	*(*int32)(unsafe.Add(a, uint32(jS))) = rV
	if rV != 0 {
		fT = jT
		fU = jU
		goto aL
	}
	m.Env.X_Py_Dealloc(m, jS)
	a = m.M
	fT = jT
	fU = jU
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	FM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FM
	FN = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = FN
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	FO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = FO
	FP = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a3
	if a3 == 0 {
		fW = av
		dP = jy
		goto w
	}
	rW = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < rW {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = rW + 1
fI:
	FQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	FR = m.Env.PyObject_Vectorcall(m, FQ, fU, fT, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = FR
	FS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, FS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	jV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	rX = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < rX {
		goto cj
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = rY
	if rY != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	jW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	rZ = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < rZ {
		goto ck
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = r0
	if r0 != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	r1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < r1 {
		goto cl
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = r2
	if r2 != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cl:
	r3 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < r3 {
		goto cm
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = r4
	if r4 != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cm:
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = r5
	jX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	r6 = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < r6 {
		goto cn
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = r7
	if r7 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
cn:
	r8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = r8
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if r9 == r8 {
		fW = r5
		dP = jy
		goto w
	}
	dO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dO
	FT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn2410(m, FT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dO
	FU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn2410(m, FU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dO
	FV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn2410(m, FV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dO
	g = r9
	aE = dO
	goto aJ
b:
	J = 0
	X = a2
	Y = J
	c = b
	Z = d
	cf = as
	aa = J
	ab = I
	ac = J
	ad = J
	ae = J
	af = J
	ag = J
	ah = J
	ai = J
	aj = J
	ak = J
	al = J
	am = bh
	an = J
	ao = J
	ap = l1
	goto an
af:
	il = 0
	oi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < oi {
		cg = il
		goto e
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = oj
	if oj != 0 {
		cg = il
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	cg = il
	goto e
ew:
	CK = m.G4
	CL = *(*int32)(unsafe.Add(a, uint32(CK)))
	m.Env.PyErr_SetObject(m, CL, nE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	goto af
ex:
	fe = m.T0[nG].(func(*base.Module, int32, int32, int32) int32)(m, bf, nC, nD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fe
	if fe == 0 {
		goto af
	}
	Co = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	h5 = fe
	nI = Co
	goto ez
eA:
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(h5)+8))
	nJ = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < nJ {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, uint32(h6))) = nJ + 1
fJ:
	nK = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < nK {
		goto fK
	}
	*(*int32)(unsafe.Add(a, uint32(h7))) = nK + 1
fK:
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = h7
	h9 = 1
	ia = b + 48
	nL = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < nL {
		ff = ia
		fg = h9
		goto ad
	}
	nM = nL + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = nM
	if nM != 0 {
		ff = ia
		fg = h9
		goto ad
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
	ff = ia
	fg = h9
	goto ad
eD:
	nY = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < nY {
		goto fL
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = nY + 1
fL:
	ig = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	nZ = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < nZ {
		goto fM
	}
	*(*int32)(unsafe.Add(a, uint32(ig))) = nZ + 1
fM:
	Cv = m.Env.PyException_GetTraceback(m, bg)
	a = m.M
	dw = bg
	bh = Cv
	U = ig
	goto eE
eF:
	Cz = m.Env.PyObject_GetAttr(m, ih, n0)
	a = m.M
	bi = Cz
	goto eG
eK:
	oh = m.T0[of].(func(*base.Module, int32, int32, int32) int32)(m, bj, ik, od)
	a = m.M
	if oh != 0 {
		D = oh
		goto bl
	}
	a2 = 0
	goto b
eJ:
	CI = m.G4
	CJ = *(*int32)(unsafe.Add(a, uint32(CI)))
	m.Env.PyErr_SetObject(m, CJ, oe)
	a = m.M
	a2 = 0
	goto b
aj:
	jO = 0
	rO = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < rO {
		a2 = jO
		goto b
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = rP
	if rP != 0 {
		a2 = jO
		goto b
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	a2 = jO
	goto b
eL:
	FI = m.G4
	FJ = *(*int32)(unsafe.Add(a, uint32(FI)))
	m.Env.PyErr_SetObject(m, FJ, on)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	goto aj
eM:
	fl = m.T0[op].(func(*base.Module, int32, int32, int32) int32)(m, bk, ol, om)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fl
	if fl == 0 {
		goto aj
	}
	CN = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	im = fl
	or = CN
	goto eO
eP:
	in = *(*int32)(unsafe.Add(a, uint32(im)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = in
	io = *(*int32)(unsafe.Add(a, uint32(im)+8))
	os = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < os {
		goto fN
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = os + 1
fN:
	ot = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < ot {
		goto fO
	}
	*(*int32)(unsafe.Add(a, uint32(io))) = ot + 1
fO:
	ip = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = io
	iq = 1
	ir = b + 48
	ou = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < ou {
		fm = iq
		fn = ir
		goto ah
	}
	ov = ou + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = ov
	if ov != 0 {
		fm = iq
		fn = ir
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
	fm = iq
	fn = ir
	goto ah
eS:
	oG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < oG {
		goto fP
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = oG + 1
fP:
	iw = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	oH = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < oH {
		goto fQ
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = oH + 1
fQ:
	CU = m.Env.PyException_GetTraceback(m, bl)
	a = m.M
	dz = bl
	aW = iw
	aX = CU
	goto eT
eU:
	CW = m.G1
	oK = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[22])))
	CX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oL = *(*int32)(unsafe.Add(a, uint32(CX)+72))
	if oL == 0 {
		goto fR
	}
	CY = m.T0[oL].(func(*base.Module, int32, int32) int32)(m, l1, oK)
	a = m.M
	bn = CY
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bn
	if bn != 0 {
		goto fT
	}
	oM = 0
	oW = oM
	oX = oM
fU:
	P = 0
	bI = oW
	bJ = P
	bK = P
	bL = oX
	bM = P
	bN = P
	bO = P
	bP = P
	bQ = P
	bR = P
	bS = P
	bT = P
	bU = P
	cP = 1979
	bV = P
	bW = l1
	goto g
fR:
	CZ = m.Env.PyObject_GetAttr(m, l1, oK)
	a = m.M
	bn = CZ
	goto fS
fV:
	iy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iy
	C4 = m.G5
	if e == C4 {
		goto co
	}
	C5 = m.G1
	C6 = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[23])))
	iz = Fn2441(m, C6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iz
	oY = 1980
	if iz == 0 {
		eu = iy
		ev = oY
		goto l
	}
	oZ = m.Env.PyObject_IsInstance(m, e, iz)
	a = m.M
	if oZ == -1 {
		eu = iy
		ev = oY
		goto l
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	o0 = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < o0 {
		goto cp
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = o1
	if o1 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if oZ != 0 {
		goto co
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	C7 = m.G10
	C8 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[24])))
	if o2 == C7 {
		goto fW
	}
	C9 = m.G38
	if o2 != C9 {
		goto fX
	}
fW:
	Da = Fn2446(m, e, o3)
	a = m.M
	fq = Da
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fq
	o4 = 1981
	if fq == 0 {
		y0 = o4
		goto bG
	}
	o5 = 0
	Dc = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[25])))
	o6 = Fn2674(m, fq, Dd)
	a = m.M
	if o6 < o5 {
		eu = o5
		ev = o4
		goto l
	}
	iB = *(*int32)(unsafe.Add(a, uint32(b)+200))
	o7 = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < o7 {
		goto cq
	}
	o8 = o7 + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = o8
	if o8 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
cq:
	o9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = o9
	if o6 != 0 {
		goto fZ
	}
	aY = e
f0:
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pl
	Dn = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[26])))
	dA = Fn2441(m, Do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dA
	if dA == pl {
		yL = o9
		goto bI
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	Dq = m.G22
	if Dp != Dq {
		fr = -2147483647
		fs = T
		goto aM
	}
	iF = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	pm = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < pm {
		goto f1
	}
	*(*int32)(unsafe.Add(a, uint32(iF))) = pm + 1
f1:
	pn = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < pn {
		goto f2
	}
	*(*int32)(unsafe.Add(a, uint32(iG))) = pn + 1
f2:
	iH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iG
	iI = 2
	iJ = b + 48
	po = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < po {
		fr = iI
		fs = iJ
		goto aM
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = pp
	if pp != 0 {
		fr = iI
		fs = iJ
		goto aM
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
	fr = iI
	fs = iJ
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	Dr = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dr
	Ds = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Dt = Fn2447(m, Ds, fs, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Dt
	Du = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, Du)
	a = m.M
	pq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pq
	iK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pr = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < pr {
		goto cr
	}
	ps = pr + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = ps
	if ps != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
cr:
	pt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = pt
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aZ == pt {
		yL = pq
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	Dv = m.G12
	if aZ == Dv {
		goto cs
	}
	Dw = m.G11
	if aZ == Dw {
		goto cs
	}
	Dx = m.G5
	if aZ != Dx {
		goto f3
	}
cs:
	Dy = m.G12
	yt = base.B2i32(aZ == Dy)
	goto bL
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bn
	oN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < oN {
		oO = bn
		goto f4
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = oN + 1
	C0 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	oO = C0
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oO
	oP = m.G1
	C1 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C1
	C2 = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[28])))
	oQ = 0
	C3 = m.Env.PyObject_VectorcallMethod(m, C2, b+48, int32(-2147483646), oQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = C3
	fp = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if fp == oQ {
		goto aN
	}
	oR = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < oR {
		goto aN
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = oS
	if oS != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	ix = *(*int32)(unsafe.Add(a, uint32(b)+196))
	oT = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < oT {
		goto ct
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = oU
	if oU != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
ct:
	oV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = oV
	e = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if e != 0 {
		goto fV
	}
	oW = 0
	oX = oV
	goto fU
co:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iL
	Dz = m.G1
	DA = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[29])))
	dB = Fn2441(m, DA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dB
	pw = 1989
	if dB == iL {
		eu = iL
		ev = pw
		goto l
	}
	DB = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	DC = m.G22
	if DB != DC {
		ft = -2147483647
		fu = T
		goto aO
	}
	iM = *(*int32)(unsafe.Add(a, uint32(dB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	px = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < px {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(iM))) = px + 1
f5:
	py = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < py {
		goto f6
	}
	*(*int32)(unsafe.Add(a, uint32(iN))) = py + 1
f6:
	iO = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iN
	iP = 2
	iQ = b + 48
	pz = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < pz {
		ft = iP
		fu = iQ
		goto aO
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = pA
	if pA != 0 {
		ft = iP
		fu = iQ
		goto aO
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
	ft = iP
	fu = iQ
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l1
	DD = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DD
	DE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	DF = Fn2447(m, DE, fu, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = DF
	DG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, DG)
	a = m.M
	pB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pB
	iR = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pC = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < pC {
		goto cu
	}
	pD = pC + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = pD
	if pD != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
cu:
	pE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = pE
	h = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if h == pE {
		eu = pB
		ev = pw
		goto l
	}
	pF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = pF
	DH = m.G5
	if l2 != DH {
		goto f7
	}
	f = l1
aP:
	DI = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[30])))
	DK = m.G5
	N = Fn2683(m, f, DJ, DK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = N
	if N != 0 {
		goto f8
	}
	at = 0
	gY = pF
	gZ = at
	g0 = at
	g1 = at
	g2 = at
	g3 = at
	g4 = at
	g5 = at
	g6 = at
	g7 = at
	g8 = e
	g9 = 1996
	ha = at
	goto u
fX:
	Db = m.Env.PyObject_GetItem(m, e, o3)
	a = m.M
	fq = Db
	goto fY
fZ:
	De = m.G1
	pa = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[10])))
	iC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Df = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(Df)+72))
	if pb == 0 {
		goto f9
	}
	Dg = m.T0[pb].(func(*base.Module, int32, int32) int32)(m, iC, pa)
	a = m.M
	bo = Dg
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bo
	pc = 1982
	if bo == 0 {
		y0 = pc
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bo
	pd = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < pd {
		pe = bo
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = pd + 1
	Di = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pe = Di
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pe
	iD = 0
	Dj = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[31])))
	Dl = m.Env.PyObject_VectorcallMethod(m, Dk, b+48, int32(-2147483646), iD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Dl
	Dm = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2410(m, Dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	pf = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < pf {
		goto cv
	}
	pg = pf + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = pg
	if pg != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	ph = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ph != 0 {
		goto gc
	}
	pi = 0
	y5 = pi
	y6 = pi
	y7 = iD
	y8 = pc
	goto bE
f9:
	Dh = m.Env.PyObject_GetAttr(m, iC, pa)
	a = m.M
	bo = Dh
	goto ga
gc:
	pj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < pj {
		goto cw
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = pk
	if pk != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	aY = ph
	goto f0
f3:
	pu = 0
	pv = m.Env.PyObject_IsTrue(m, aZ)
	a = m.M
	if pu <= pv {
		yt = pv
		goto bL
	}
	yG = pu
	yH = 1984
	goto bK
f7:
	pG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < pG {
		goto gd
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = pG + 1
gd:
	pH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < pH {
		f = l2
		goto aP
	}
	pI = pH + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = pI
	if pI != 0 {
		f = l2
		goto aP
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	f = l2
	goto aP
f8:
	iS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iS
	iT = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DL
	DM = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[33])))
	DN = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[34])))
	iU = Fn2439(m, DM, b+48, 1, DN, 2)
	a = m.M
	if iU == iS {
		ys = iS
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iU
	iV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iV
	DO = m.G1
	DP = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[32])))
	ci = Fn2440(m, iU, DP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ci
	if ci == iV {
		ys = iV
		goto bM
	}
	DQ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if DQ != 0 {
		fv = ci
		fw = 0
		goto cx
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if pJ <= 1073741823 {
		goto ge
	}
	B = ci
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	iW = *(*int32)(unsafe.Add(a, uint32(b)+200))
	pN = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < pN {
		goto cy
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = pO
	if pO != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
cy:
	pP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = pP
	DR = m.G1
	pQ = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[35])))
	iX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	DS = *(*int32)(unsafe.Add(a, uint32(iX)+4))
	pR = *(*int32)(unsafe.Add(a, uint32(DS)+72))
	if pR == pP {
		goto gf
	}
	DT = m.T0[pR].(func(*base.Module, int32, int32) int32)(m, iX, pQ)
	a = m.M
	bp = DT
gg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bp
	iY = 2000
	if bp != 0 {
		goto gh
	}
	fS = 0
aR:
	yq = fS
	yr = 0
	goto bN
cx:
	pL = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < pL {
		B = fw
		goto aQ
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = pM
	if pM != 0 {
		B = fw
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
	B = fw
	goto aQ
ge:
	*(*int32)(unsafe.Add(a, uint32(ci))) = pJ + 1
	pK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	fv = pK
	fw = pK
	goto cx
gf:
	DU = m.Env.PyObject_GetAttr(m, iX, pQ)
	a = m.M
	bp = DU
	goto gg
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bp
	pS = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < pS {
		pT = bp
		goto gi
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = pS + 1
	DV = *(*int32)(unsafe.Add(a, uint32(b)+196))
	pT = DV
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = pT
	iZ = 0
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[7])))
	DY = m.Env.PyObject_VectorcallMethod(m, DX, b+48, int32(-2147483646), iZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = DY
	DZ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2410(m, DZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	pU = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < pU {
		goto cz
	}
	pV = pU + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = pV
	if pV != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
cz:
	pW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pW
	pX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if pX == pW {
		goto bO
	}
	D0 = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[8])))
	G = Fn2780(m, pX, D1)
	a = m.M
	if G == 0 {
		goto bO
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dC
	D2 = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	D4 = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[9])))
	dD = Fn2780(m, D3, D4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dD
	if dD == dC {
		goto cA
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	D6 = m.G22
	if D5 == D6 {
		goto gj
	}
	fx = -2147483648
	fy = T
aS:
	p2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p2
	D7 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D7
	D8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	D9 = Fn2447(m, D8, fy, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D9
	Ea = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2410(m, Ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = p2
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	p3 = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < p3 {
		goto cB
	}
	p4 = p3 + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = p4
	if p4 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
cB:
	p5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = p5
	fz = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if fz == p5 {
		goto cA
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < p6 {
		goto cC
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = p7
	if p7 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	p8 = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < p8 {
		goto cD
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = p9
	if p9 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
cD:
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = qa
	dE = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2771(m, dE, b+184, b+180, b+176)
	a = m.M
	Eb = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[36])))
	i8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Ec = *(*int32)(unsafe.Add(a, uint32(i8)+4))
	qc = *(*int32)(unsafe.Add(a, uint32(Ec)+72))
	if qc == qa {
		goto gk
	}
	Ed = m.T0[qc].(func(*base.Module, int32, int32) int32)(m, i8, qb)
	a = m.M
	bq = Ed
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bq
	if bq != 0 {
		goto gm
	}
	cj = 0
p:
	a1 = 0
	gN = cj
	gO = a1
	gP = a1
	gQ = a1
	gR = a1
	gS = a1
	gT = a1
	gU = a1
	gV = a1
	gW = e
	goto aF
cA:
	rM = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < rM {
		fS = dC
		goto aR
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = rN
	if rN != 0 {
		fS = dC
		goto aR
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	fS = dC
	goto aR
gj:
	i1 = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	pY = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < pY {
		goto gn
	}
	*(*int32)(unsafe.Add(a, uint32(i1))) = pY + 1
gn:
	pZ = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < pZ {
		goto gp
	}
	*(*int32)(unsafe.Add(a, uint32(i2))) = pZ + 1
gp:
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i2
	i4 = 1
	i5 = b + 48
	p0 = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < p0 {
		fx = i4
		fy = i5
		goto aS
	}
	p1 = p0 + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = p1
	if p1 != 0 {
		fx = i4
		fy = i5
		goto aS
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
	fx = i4
	fy = i5
	goto aS
gk:
	Ee = m.Env.PyObject_GetAttr(m, i8, qb)
	a = m.M
	bq = Ee
	goto gl
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bq
	qd = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qd {
		qe = bq
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = qd + 1
	Ef = *(*int32)(unsafe.Add(a, uint32(b)+204))
	qe = Ef
gq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = qe
	fA = 0
	Eg = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[7])))
	Ei = m.Env.PyObject_VectorcallMethod(m, Eh, b+48, int32(-2147483646), fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ei
	Ej = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, Ej)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fA
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	qf = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < qf {
		goto cE
	}
	qg = qf + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = qg
	if qg != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
cE:
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if qi == qh {
		cj = fA
		goto p
	}
	Ek = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[8])))
	Q = Fn2780(m, qi, El)
	a = m.M
	if Q == 0 {
		cj = fA
		goto p
	}
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dF
	Em = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Eo = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[9])))
	dG = Fn2780(m, En, Eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dG
	if dG == dF {
		goto cF
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	Eq = m.G22
	if Ep == Eq {
		goto gr
	}
	fB = -2147483648
	fC = T
aT:
	qn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qn
	Er = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Er
	Es = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Et = Fn2447(m, Es, fC, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Et
	Eu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, Eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = qn
	jf = *(*int32)(unsafe.Add(a, uint32(b)+196))
	qo = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < qo {
		goto cG
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = qp
	if qp != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
cG:
	qq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = qq
	fD = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fD == qq {
		goto cF
	}
	qr = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < qr {
		goto cH
	}
	qs = qr + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = qs
	if qs != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	jg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	qt = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < qt {
		goto cI
	}
	qu = qt + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = qu
	if qu != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
cI:
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = qv
	dH = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2771(m, dH, b+172, b+168, b+164)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qv
	qw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < qw {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = qw + 1
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = B
	Ev = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Ew = m.G22
	if Ev != Ew {
		fE = -2147483647
		fF = T
		goto aU
	}
	jh = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(B)+8))
	qx = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < qx {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(jh))) = qx + 1
gt:
	qy = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < qy {
		goto gu
	}
	*(*int32)(unsafe.Add(a, uint32(ji))) = qy + 1
gu:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ji
	jk = 2
	jl = b + 48
	qz = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < qz {
		fE = jk
		fF = jl
		goto aU
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = qA
	if qA != 0 {
		fE = jk
		fF = jl
		goto aU
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
	fE = jk
	fF = jl
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	Ex = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ex
	Ey = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Ez = Fn2447(m, Ey, fF, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ez
	EA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2410(m, EA)
	a = m.M
	qB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qB
	jm = *(*int32)(unsafe.Add(a, uint32(b)+196))
	qC = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < qC {
		goto cJ
	}
	qD = qC + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = qD
	if qD != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
cJ:
	qE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = qE
	qF = 2001
	br = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if br == qE {
		gL = qB
		gM = qF
		goto v
	}
	EB = m.G12
	if br == EB {
		goto cK
	}
	EC = m.G11
	if br == EC {
		goto cK
	}
	ED = m.G5
	if br != ED {
		goto gv
	}
cK:
	EE = m.G12
	fG = br
	qI = base.B2i32(br != EE)
gw:
	qJ = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < qJ {
		goto cL
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = qK
	if qK != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
cL:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dI
	if qI != 0 {
		goto gx
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f
	qL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < qL {
		goto gy
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = qL + 1
gy:
	dJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	EG = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[37])))
	EI = m.Env.PyObject_VectorcallMethod(m, EH, b+48, int32(-2147483647), dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = EI
	EJ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2410(m, EJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dJ
	qM = 2002
	bs = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bs == dJ {
		gL = dJ
		gM = qM
		goto v
	}
	EK = m.G12
	if bs == EK {
		goto cM
	}
	EL = m.G11
	if bs == EL {
		goto cM
	}
	EM = m.G5
	if bs != EM {
		goto gz
	}
cM:
	EN = m.G12
	fH = bs
	qP = base.B2i32(bs != EN)
gA:
	qQ = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < qQ {
		goto cN
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = qR
	if qR != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
cN:
	qS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = qS
	if qP != 0 {
		goto gB
	}
	qT = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = qT
	if qT != 0 {
		goto gC
	}
	eg = qS
	eh = 0
	ei = 2007
	goto m
cF:
	rK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < rK {
		cj = dF
		goto p
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = rL
	if rL != 0 {
		cj = dF
		goto p
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	cj = dF
	goto p
gr:
	ja = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ja
	jb = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	qj = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < qj {
		goto gD
	}
	*(*int32)(unsafe.Add(a, uint32(ja))) = qj + 1
gD:
	qk = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < qk {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(jb))) = qk + 1
gE:
	jc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jb
	jd = 1
	je = b + 48
	ql = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < ql {
		fB = jd
		fC = je
		goto aT
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = qm
	if qm != 0 {
		fB = jd
		fC = je
		goto aT
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
	fB = jd
	fC = je
	goto aT
gv:
	qG = 0
	qH = m.Env.PyObject_IsTrue(m, br)
	a = m.M
	if qH < qG {
		gL = qG
		gM = qF
		goto v
	}
	EF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	fG = EF
	qI = base.B2i32(qH == 0)
	goto gw
gx:
	rt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rt
	Fv = m.G1
	Fw = *(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[38])))
	ru = Fn2441(m, Fw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ru
	jD = 2024
	if ru == rt {
		gL = dI
		gM = jD
		goto v
	}
	Fx = m.G1
	rv = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[14])))
	jE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fy = *(*int32)(unsafe.Add(a, uint32(jE)+4))
	rw = *(*int32)(unsafe.Add(a, uint32(Fy)+72))
	if rw == 0 {
		goto gF
	}
	Fz = m.T0[rw].(func(*base.Module, int32, int32) int32)(m, jE, rv)
	a = m.M
	bt = Fz
gG:
	if bt != 0 {
		goto gH
	}
	cL = 0
	cM = dI
	cN = 2027
	goto h
gz:
	qN = 0
	qO = m.Env.PyObject_IsTrue(m, bs)
	a = m.M
	if !(qN <= qO) {
		cL = qN
		cM = 0
		cN = qM
		goto h
	}
	EO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	fH = EO
	qP = base.B2i32(qO == 0)
	goto gA
gB:
	fP = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2771(m, fP, b+144, b+140, b+136)
	a = m.M
	rl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = rl
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[39])))
	rm = Fn2441(m, Fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rm
	jy = 2015
	if rm == rl {
		fV = jy
		goto x
	}
	Fj = m.G1
	rn = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[14])))
	jz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fk = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	ro = *(*int32)(unsafe.Add(a, uint32(Fk)+72))
	if ro == 0 {
		goto gI
	}
	Fl = m.T0[ro].(func(*base.Module, int32, int32) int32)(m, jz, rn)
	a = m.M
	jA = Fl
gJ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = jA
	if jA != 0 {
		goto gK
	}
	fV = 2017
	goto x
gC:
	qU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qU
	EP = m.G1
	qV = *(*int32)(unsafe.Add(a, uint32(EP)+uint32(_consts[40])))
	EQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(EQ)+72))
	if qW == qU {
		goto gL
	}
	ER = m.T0[qW].(func(*base.Module, int32, int32) int32)(m, f, qV)
	a = m.M
	dK = ER
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dK
	qX = 0
	fI = 2008
	if dK != 0 {
		goto gN
	}
	eg = qX
	eh = 0
	ei = fI
	goto m
gL:
	ES = m.Env.PyObject_GetAttr(m, f, qV)
	a = m.M
	dK = ES
	goto gM
gN:
	ET = m.G5
	if dK == ET {
		qY = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = qY + 14935
		EU = m.G4
		EV = *(*int32)(unsafe.Add(a, uint32(EU)))
		EW = m.Env.PyErr_Format(m, EV, qY+104551, b+32)
		a = m.M
		eg = qX
		eh = 0
		ei = fI
		goto m
	}
	qZ = 0
	EX = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[41])))
	q0 = Fn2676(m, dK, qZ, EY, b+160, b+156)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = q0
	if q0 == 0 {
		eg = qZ
		eh = 0
		ei = fI
		goto m
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	q1 = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < q1 {
		goto cO
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = q2
	if q2 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
cO:
	fJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fJ
	EZ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2410(m, EZ)
	a = m.M
	q3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = q3
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fJ
	E0 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fK = fJ
	fL = fJ
	q4 = q3
gO:
	E1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	q5 = Fn2677(m, q4, E1, b+188, b+204, b+192, E0)
	a = m.M
	switch q5 + 1 {
	case 0:
		xV = fK
		xW = fL
		xX = q5
		goto b2
	case 1:
		goto gP
	default:
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, fL)
	a = m.M
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fM
	jp = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2410(m, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fM
	E2 = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[42])))
	dL = Fn2441(m, E3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dL
	if dL == fM {
		goto aI
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	E5 = m.G22
	if E4 != E5 {
		fN = -2147483647
		fO = T
		goto aV
	}
	jq = *(*int32)(unsafe.Add(a, uint32(dL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	q6 = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < q6 {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(jq))) = q6 + 1
gQ:
	q7 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < q7 {
		goto gR
	}
	*(*int32)(unsafe.Add(a, uint32(jr))) = q7 + 1
gR:
	js = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jr
	jt = 2
	ju = b + 48
	q8 = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < q8 {
		fN = jt
		fO = ju
		goto aV
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = q9
	if q9 != 0 {
		fN = jt
		fO = ju
		goto aV
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
	fN = jt
	fO = ju
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jp
	E6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E6
	E7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	E8 = Fn2447(m, E7, fO, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = E8
	E9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, E9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	jv = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ra = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < ra {
		goto cP
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = rb
	if rb != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
cP:
	rc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = rc
	rd = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if rd == rc {
		goto aI
	}
	Fa = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fb = m.Env.PyDict_SetItem(m, Fa, jo, rd)
	a = m.M
	if Fb != 0 {
		goto aI
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	re = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < re {
		goto cQ
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = rf
	if rf != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	Fc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	fK = jp
	fL = jo
	q4 = Fc
	goto gO
gP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	jx = *(*int32)(unsafe.Add(a, uint32(b)+196))
	rg = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < rg {
		goto cR
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = rh
	if rh != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
cR:
	ri = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ri
	Fn2410(m, fL)
	a = m.M
	Fn2410(m, fK)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ri
	Fd = m.G12
	if h == Fd {
		goto cS
	}
	Fe = m.G11
	if h == Fe {
		goto cS
	}
	Ff = m.G5
	if h != Ff {
		goto gS
	}
cS:
	Fg = m.G12
	sw = base.B2i32(h == Fg)
	goto b8
gS:
	rj = 0
	rk = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if rj <= rk {
		sw = rk
		goto b8
	}
	aD = 0
	k = aD
	v = aD
	l = aD
	n = aD
	o = aD
	p = a0
	q = aD
	r = aD
	s = aD
	t = aD
	u = e
	w = rj
	x = 2010
	goto a
gI:
	Fm = m.Env.PyObject_GetAttr(m, jz, rn)
	a = m.M
	jA = Fm
	goto gJ
gK:
	Fn = m.G1
	rp = *(*int32)(unsafe.Add(a, uint32(Fn)+uint32(_consts[35])))
	jB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fo = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	rq = *(*int32)(unsafe.Add(a, uint32(Fo)+72))
	if rq == 0 {
		goto gT
	}
	Fp = m.T0[rq].(func(*base.Module, int32, int32) int32)(m, jB, rp)
	a = m.M
	jC = Fp
gU:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = jC
	if jC != 0 {
		goto gV
	}
	fV = 2018
	goto x
gT:
	Fq = m.Env.PyObject_GetAttr(m, jB, rp)
	a = m.M
	jC = Fq
	goto gU
gV:
	Fr = m.G12
	if h == Fr {
		goto cT
	}
	Fs = m.G11
	if h == Fs {
		goto cT
	}
	Ft = m.G5
	if h != Ft {
		goto gW
	}
cT:
	Fu = m.G12
	rQ = base.B2i32(h == Fu)
	goto ci
gW:
	rr = 0
	rs = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if rr <= rs {
		rQ = rs
		goto ci
	}
	fW = rr
	dP = 2019
	goto w
gF:
	FA = m.Env.PyObject_GetAttr(m, jE, rv)
	a = m.M
	bt = FA
	goto gG
gH:
	jF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	FB = *(*int32)(unsafe.Add(a, uint32(jF)+4))
	FC = m.G22
	if FB != FC {
		fQ = -2147483647
		fR = ch
		goto aW
	}
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(jF)+8))
	rx = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < rx {
		goto gX
	}
	*(*int32)(unsafe.Add(a, uint32(jG))) = rx + 1
gX:
	ry = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < ry {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(jH))) = ry + 1
gY:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = jH
	jJ = 2
	jK = b + 48
	rz = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < rz {
		fQ = jJ
		fR = jK
		goto aW
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = rA
	if rA != 0 {
		fQ = jJ
		fR = jK
		goto aW
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
	fQ = jJ
	fR = jK
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	FD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FD
	FE = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dM
	if dM == 0 {
		cL = bt
		cM = dI
		cN = jD
		goto h
	}
	rB = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < rB {
		rC = dM
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = rB + 1
	FF = *(*int32)(unsafe.Add(a, uint32(b)+204))
	rC = FF
gZ:
	FG = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jL = m.Env.PyObject_Vectorcall(m, FG, fR, fQ, rC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = jL
	FH = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2410(m, FH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	rD = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < rD {
		goto cU
	}
	rE = rD + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = rE
	if rE != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cU:
	jM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	rF = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < rF {
		goto cV
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = rG
	if rG != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
cV:
	rH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = rH
	jN = *(*int32)(unsafe.Add(a, uint32(b)+200))
	rI = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < rI {
		goto cW
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = rJ
	if rJ != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
cW:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if jL != 0 {
		s4 = jL
		goto b7
	}
	cL = rH
	cM = dI
	cN = jD
	goto h
fF:
	au = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = au
	if au == 0 {
		fV = 2019
		goto x
	}
	dN = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dN {
		av = au
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dN + 1
	if dN == 1073741823 {
		av = au
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dN
	if dN != 0 {
		av = au
		goto o
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	av = au
	goto o
fB:
	Ga = m.Env.PyObject_GetAttr(m, dQ, se)
	a = m.M
	jZ = Ga
	goto fC
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	kb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	sM = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 1073741823 < sM {
		goto cX
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(kb))) = sN
	if sN != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, kb)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	g = a0
	aE = f0
	goto aJ
fr:
	Gy = m.Env.PyObject_GetAttr(m, dS, sE)
	a = m.M
	j8 = Gy
	goto fs
fu:
	GD = m.Env.PyObject_GetAttr(m, ka, sI)
	a = m.M
	a4 = GD
	goto fv
fw:
	sL = m.Env.PySequence_Tuple(m, a4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = sL
	if sL == 0 {
		goto j
	}
	goto fy
fj:
	GO = m.Env.PyObject_GetAttr(m, ki, s5)
	a = m.M
	aF = GO
	goto fk
fl:
	GS = m.Env.PyObject_GetAttr(m, aF, s7)
	a = m.M
	kl = GS
	goto fm
k:
	cG = 0
	k = cG
	v = cD
	l = cG
	n = cG
	o = cG
	p = g
	q = aw
	r = cG
	s = cG
	t = dT
	u = e
	w = cE
	x = cF
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ee
	Lh = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Lh
	xE = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Li
	ef = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ef
	if ef != 0 {
		goto g0
	}
	cD = a9
	cE = 0
	cF = f4
	goto k
g1:
	cC = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cC
	ed = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	xA = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < xA {
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = xA + 1
g2:
	xB = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < xB {
		goto g3
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = xB + 1
g3:
	mn = 2
	mo = b + 92
	xC = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < xC {
		a9 = ed
		gI = mn
		ee = cC
		gJ = mo
		goto y
	}
	xD = xC + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = xD
	if xD != 0 {
		a9 = ed
		gI = mn
		ee = cC
		gJ = mo
		goto y
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	a9 = ed
	gI = mn
	ee = cC
	gJ = mo
	goto y
cY:
	cD = aG
	cE = ks
	cF = 2035
	goto k
cZ:
	xt = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Lc
	Ld = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ld
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gH
	xu = *(*int32)(unsafe.Add(a, uint32(gH)+16))
	xv = xu<<25>>31 + int32(uint32(xu)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = xv
	Le = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	xw = Fn2671(m, b+48, 3, Le+106, xv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = xw
	if xw == 0 {
		goto cY
	}
	mm = *(*int32)(unsafe.Add(a, uint32(b)+148))
	xx = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < xx {
		goto c0
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = xy
	if xy != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
c0:
	xz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xz
	Lf = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Lg = m.G22
	if Lf == Lg {
		goto g1
	}
	a9 = aG
	gI = -2147483647
	ee = xz
	gJ = b + 96
	goto y
b6:
	Hu = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(Hu)+uint32(_consts[22])))
	Hv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	tq = *(*int32)(unsafe.Add(a, uint32(Hv)+72))
	if tq == 0 {
		goto g4
	}
	Hw = m.T0[tq].(func(*base.Module, int32, int32) int32)(m, f, tp)
	a = m.M
	aH = Hw
g5:
	tr = 2040
	if aH == 0 {
		xr = tr
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aH
	ts = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < ts {
		tt = aH
		goto g6
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ts + 1
	Hy = *(*int32)(unsafe.Add(a, uint32(b)+204))
	tt = Hy
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tt
	tu = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Hz
	kv = 0
	HA = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[28])))
	HB = m.Env.PyObject_VectorcallMethod(m, HA, b+48, int32(-2147483646), kv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = HB
	HC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, HC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kv
	tv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < tv {
		goto c2
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = tw
	if tw != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
c2:
	kw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if kw == 0 {
		mk = kv
		ml = tr
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = kw
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f5
	HD = m.G5
	if kw != HD {
		goto g7
	}
	HE = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(HE)+uint32(_consts[49])))
	dV = Fn2441(m, HF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dV
	f6 = 2042
	if dV == 0 {
		mk = f5
		ml = f6
		goto aX
	}
	HG = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[50])))
	HH = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	ty = *(*int32)(unsafe.Add(a, uint32(HH)+72))
	if ty == 0 {
		goto g8
	}
	HI = m.T0[ty].(func(*base.Module, int32, int32) int32)(m, dV, tx)
	a = m.M
	kx = HI
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kx
	if kx == 0 {
		mk = f5
		ml = f6
		goto aX
	}
	ky = *(*int32)(unsafe.Add(a, uint32(b)+204))
	tz = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < tz {
		goto c3
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(ky))) = tA
	if tA != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
c3:
	tB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = tB
	kz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	HK = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	HL = m.G22
	if HK != HL {
		cn = tB
		f7 = -2147483647
		f8 = T
		goto aY
	}
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(kz)+12))
	tC = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < tC {
		goto ha
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = tC + 1
ha:
	tD = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < tD {
		goto hb
	}
	*(*int32)(unsafe.Add(a, uint32(kA))) = tD + 1
hb:
	kB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kA
	kC = 2
	kD = b + 48
	tE = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < tE {
		cn = dW
		f7 = kC
		f8 = kD
		goto aY
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = tF
	if tF != 0 {
		cn = dW
		f7 = kC
		f8 = kD
		goto aY
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
	cn = dW
	f7 = kC
	f8 = kD
aY:
	HM = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	HN = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dX
	if dX == 0 {
		mi = cn
		mj = f6
		goto aZ
	}
	tG = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < tG {
		tH = dX
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = tG + 1
	HO = *(*int32)(unsafe.Add(a, uint32(b)+204))
	tH = HO
hc:
	HP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	HQ = m.Env.PyObject_Vectorcall(m, HP, f8, f7, tH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = HQ
	Fn2410(m, cn)
	a = m.M
	kE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	tI = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < tI {
		goto c4
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = tJ
	if tJ != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
c4:
	tK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = tK
	kF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	tL = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < tL {
		goto c5
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = tM
	if tM != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
c5:
	tN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = tN
	tO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if tO == tN {
		mi = tK
		mj = f6
		goto aZ
	}
	kG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = tO
	tP = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < tP {
		goto c6
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(kG))) = tQ
	if tQ != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kH
	tR = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < tR {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(kH))) = tR + 1
hd:
	HR = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[14])))
	kI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	HS = *(*int32)(unsafe.Add(a, uint32(kI)+4))
	tT = *(*int32)(unsafe.Add(a, uint32(HS)+72))
	if tT == 0 {
		goto he
	}
	HT = m.T0[tT].(func(*base.Module, int32, int32) int32)(m, kI, tS)
	a = m.M
	f9 = HT
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f9
	tU = 2043
	if f9 == 0 {
		xr = tU
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f9
	HV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HV
	kJ = 0
	HW = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[52])))
	HY = m.Env.PyObject_VectorcallMethod(m, HX, b+48, int32(-2147483646), kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = HY
	HZ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2410(m, HZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(b)+204))
	tV = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < tV {
		goto c7
	}
	tW = tV + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = tW
	if tW != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
c7:
	tX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = tX
	ga = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ga == tX {
		mi = kJ
		mj = tU
		goto aZ
	}
	tY = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < tY {
		goto c8
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = tZ
	if tZ != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	t0 = Fn2851(m, d, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = t0
	if t0 != 0 {
		goto hg
	}
	cy = 0
	cz = f5
	cA = 2047
q:
	cB = 0
	k = cB
	v = cy
	l = cB
	n = cB
	o = cB
	p = g
	q = y
	r = cB
	s = cB
	t = z
	u = e
	w = cz
	x = cA
	goto a
fn:
	tf = 0
	G3 = m.G1
	G6 = *(*int32)(unsafe.Add(a, uint32(G3)+uint32(_consts[41])))
	kq = Fn2676(m, g, tf, G6, b+160, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kq
	tg = 2032
	if kq == tf {
		cH = g
		cI = aE
		cJ = kp
		cK = tg
		goto i
	}
	G7 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2410(m, G7)
	a = m.M
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kq
	f2 = f1
	f3 = aE
hh:
	G8 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	G9 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Ha = *(*int32)(unsafe.Add(a, uint32(b)+152))
	th = Fn2677(m, G8, G9, b+188, b+132, b+204, Ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = th
	bv = 0
	switch th + 1 {
	case 0:
		k = bv
		v = bv
		l = bv
		n = bv
		o = bv
		p = g
		q = f2
		r = bv
		s = bv
		t = f3
		u = e
		w = f1
		x = tg
		goto a
	case 1:
		goto hi
	default:
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn2410(m, f2)
	a = m.M
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kr
	dT = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kr
	Hb = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(Hb)+uint32(_consts[53])))
	Hc = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	tj = *(*int32)(unsafe.Add(a, uint32(Hc)+72))
	if tj == kr {
		goto hj
	}
	Hd = m.T0[tj].(func(*base.Module, int32, int32) int32)(m, dT, ti)
	a = m.M
	bw = Hd
hk:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bw
	if bw != 0 {
		goto hl
	}
	cD = 0
	cE = f1
	cF = 2033
	goto k
hi:
	ku = *(*int32)(unsafe.Add(a, uint32(b)+200))
	tn = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < tn {
		goto c9
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = to
	if to != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	y = f2
	z = f3
	goto b6
hm:
	ks = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ks
	f4 = 2034
	Hg = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[54])))
	aG = Fn2441(m, Hh)
	a = m.M
	if aG != 0 {
		goto hn
	}
	cD = 0
	cE = ks
	cF = f4
	goto k
hj:
	He = m.Env.PyObject_GetAttr(m, dT, ti)
	a = m.M
	bw = He
	goto hk
hl:
	tk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < tk {
		goto da
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = tl
	if tl != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
da:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Hf = m.G11
	if bw != Hf {
		f2 = aw
		f3 = dT
		goto hh
	}
	goto hm
hn:
	kt = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Hi = m.G25
	if kt != Hi {
		goto ho
	}
	tm = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < tm {
		goto hp
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = tm + 1
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	gH = aw
	goto cZ
ho:
	Hj = m.G24
	if kt != Hj {
		goto hq
	}
	Hk = m.G24
	Hl = *(*int32)(unsafe.Add(a, uint32(Hk)+44))
	Hm = m.T0[Hl].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	dU = Hm
db:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dU
	if dU != 0 {
		gH = dU
		goto cZ
	}
	goto cY
hq:
	Hn = m.G23
	if kt == Hn {
		Ho = m.G23
		Hp = *(*int32)(unsafe.Add(a, uint32(Ho)+44))
		Hq = m.T0[Hp].(func(*base.Module, int32) int32)(m, aw)
		a = m.M
		dU = Hq
		goto db
	}
	Hr = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[55])))
	Ht = m.Env.PyObject_Format(m, aw, Hs)
	a = m.M
	dU = Ht
	goto db
g4:
	Hx = m.Env.PyObject_GetAttr(m, f, tp)
	a = m.M
	aH = Hx
	goto g5
c1:
	xs = 0
	cy = xs
	cz = xs
	cA = xr
	goto q
aX:
	cy = 0
	cz = mk
	cA = ml
	goto q
aZ:
	cy = mi
	cz = 0
	cA = mj
	goto q
g8:
	HJ = m.Env.PyObject_GetAttr(m, dV, tx)
	a = m.M
	kx = HJ
	goto g9
he:
	HU = m.Env.PyObject_GetAttr(m, kI, tS)
	a = m.M
	f9 = HU
	goto hf
hg:
	gb = 0
	dY = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[56])))
	H1 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[57])))
	H2 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[3])))
	H3 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[58])))
	co = Fn2448(m, dY+682944, gb, H0, gb, H1, H2, H3)
	a = m.M
	if co == 0 {
		cy = 0
		cz = gb
		cA = 2048
		goto q
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H4
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H5
	H6 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dZ
	if dZ == 0 {
		ua = co
		goto hr
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < t1 {
		t2 = dZ
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = t1 + 1
	H7 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	t2 = H7
hs:
	H8 = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[60])))
	Ia = m.Env.PyObject_Vectorcall(m, H9, b+52, int32(-2147483647), t2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ia
	Ib = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, Ib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	kL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	t3 = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < t3 {
		goto dc
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(kL))) = t4
	if t4 != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, kL)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	t5 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < t5 {
		goto dd
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = t6
	if t6 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
dd:
	kM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	t7 = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < t7 {
		goto de
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = t8
	if t8 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
de:
	t9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = t9
	A = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if A != 0 {
		goto ht
	}
	ua = t9
hr:
	cy = ua
	cz = gb
	cA = 2046
	goto q
ht:
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kN
	Ic = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[61])))
	ub = m.Env.PyObject_HasAttrWithError(m, f, Id)
	a = m.M
	if ub != -1 {
		goto hu
	}
	aN = 0
	aO = kN
	aP = 2050
c:
	ec = 0
	k = ec
	v = aN
	l = ec
	n = ec
	o = ec
	p = g
	q = y
	r = ec
	s = A
	t = z
	u = e
	w = aO
	x = aP
	goto a
hu:
	Ie = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[62])))
	uc = m.Env.PyObject_HasAttrWithError(m, f, If)
	a = m.M
	if uc == -1 {
		aN = 0
		aO = kN
		aP = 2051
		goto c
	}
	gc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gc
	ud = 2053
	Ig = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[63])))
	a5 = Fn2441(m, Ih)
	a = m.M
	if a5 == 0 {
		aN = 0
		aO = gc
		aP = ud
		goto c
	}
	Ii = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[64])))
	Ij = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(Ij)+72))
	if uf == 0 {
		goto hv
	}
	Ik = m.T0[uf].(func(*base.Module, int32, int32) int32)(m, a5, ue)
	a = m.M
	kO = Ik
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kO
	if kO == 0 {
		aN = a5
		aO = gc
		aP = ud
		goto c
	}
	ug = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ug {
		goto df
	}
	uh = ug + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = uh
	if uh != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
df:
	Im = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[65])))
	In = *(*int32)(unsafe.Add(a, uint32(f)+4))
	uj = *(*int32)(unsafe.Add(a, uint32(In)+72))
	if uj == 0 {
		goto hx
	}
	Io = m.T0[uj].(func(*base.Module, int32, int32) int32)(m, f, ui)
	a = m.M
	ax = Io
hy:
	if ax != 0 {
		goto hz
	}
	aN = 0
	aO = gc
	aP = 2054
	goto c
hv:
	Il = m.Env.PyObject_GetAttr(m, a5, ue)
	a = m.M
	kO = Il
	goto hw
hx:
	Ip = m.Env.PyObject_GetAttr(m, f, ui)
	a = m.M
	ax = Ip
	goto hy
hz:
	gd = 0
	uk = m.Env.PyList_New(m, gd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = uk
	if uk == 0 {
		Fn2410(m, 0)
		a = m.M
		aN = ax
		aO = gd
		aP = 2056
		goto c
	}
	ul = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ul
	Iq = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[66])))
	kP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Ir = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	un = *(*int32)(unsafe.Add(a, uint32(Ir)+72))
	if un == ul {
		goto hA
	}
	Is = m.T0[un].(func(*base.Module, int32, int32) int32)(m, kP, um)
	a = m.M
	d0 = Is
hB:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d0
	uo = 0
	kQ = 2058
	if d0 == uo {
		kY = uo
		kZ = kQ
		goto a0
	}
	Iu = m.G5
	if d0 != Iu {
		goto hC
	}
	up = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = up + 17717
	Iv = m.G4
	Iw = *(*int32)(unsafe.Add(a, uint32(Iv)))
	Ix = m.Env.PyErr_Format(m, Iw, up+104551, b)
	a = m.M
	Fn2410(m, 0)
	a = m.M
	aN = ax
	aO = gd
	aP = kQ
	goto c
hA:
	It = m.Env.PyObject_GetAttr(m, kP, um)
	a = m.M
	d0 = It
	goto hB
hD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	uF = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < uF {
		goto dg
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = uG
	if uG != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dg:
	Fn2410(m, ge)
	a = m.M
	IN = m.G11
	IO = m.G12
	if ub != 0 {
		goto hE
	}
	E = IN
hF:
	uH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < uH {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = uH + 1
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	IP = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	IQ = m.G22
	if IP != IQ {
		gf = -2147483646
		gg = ch
		goto a1
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(k0)+8))
	uI = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < uI {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(k1))) = uI + 1
hH:
	uJ = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < uJ {
		goto hI
	}
	*(*int32)(unsafe.Add(a, uint32(k2))) = uJ + 1
hI:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k2
	k4 = 3
	k5 = b + 48
	uK = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < uK {
		gf = k4
		gg = k5
		goto a1
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = uL
	if uL != 0 {
		gf = k4
		gg = k5
		goto a1
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
	gf = k4
	gg = k5
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	IR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	IS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = IS
	IT = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a6
	if a6 == 0 {
		uY = ax
		goto hJ
	}
	uM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < uM {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = uM + 1
hK:
	IU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	IV = m.Env.PyObject_Vectorcall(m, IU, gg, gf, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = IV
	IW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2410(m, IW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	uN = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < uN {
		goto dh
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = uO
	if uO != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
dh:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	uP = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < uP {
		goto di
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = uQ
	if uQ != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
di:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	uR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < uR {
		goto dj
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = uS
	if uS != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	uT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < uT {
		goto dk
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = uU
	if uU != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
dk:
	uV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = uV
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	uW = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < uW {
		goto dl
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = uX
	if uX != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
dl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if C != 0 {
		goto hL
	}
	uY = uV
hJ:
	aN = uY
	aO = 0
	aP = 2053
	goto c
a0:
	Fn2410(m, kY)
	a = m.M
	aN = ax
	aO = gd
	aP = kZ
	goto c
hC:
	kR = 0
	Iy = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[68])))
	bx = Fn2676(m, d0, kR, Iz, b+188, b+152)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bx
	if bx == kR {
		kY = kR
		kZ = kQ
		goto a0
	}
	kS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	uq = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < uq {
		goto dm
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = ur
	if ur != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
dm:
	us = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = us
	IA = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn2410(m, IA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	IB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ge = us
hM:
	ut = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ut
	IC = *(*int32)(unsafe.Add(a, uint32(b)+188))
	uu = Fn2677(m, bx, IC, b+160, ut, b+104, IB)
	a = m.M
	switch uu + 1 {
	case 0:
		uC = ge
		uD = uu
		uE = 2058
		goto hN
	case 1:
		goto hD
	default:
	}
	kT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn2410(m, ge)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = kU
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	uv = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < uv {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(kU))) = uv + 1
hO:
	ID = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[69])))
	kV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	IE = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	ux = *(*int32)(unsafe.Add(a, uint32(IE)+72))
	if ux == 0 {
		goto hP
	}
	IF = m.T0[ux].(func(*base.Module, int32, int32) int32)(m, kV, uw)
	a = m.M
	cp = IF
hQ:
	uy = 2057
	if cp == 0 {
		kX = uy
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kT
	IH = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IH
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	uz = 0
	kW = m.Env.PyObject_VectorcallMethod(m, IJ, b+48, int32(-2147483645), uz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kW
	IK = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2410(m, IK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = uz
	uA = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < uA {
		goto do
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = uB
	if uB != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
do:
	if kW == 0 {
		kX = uy
		goto dn
	}
	IL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	IM = Fn2794(m, IL, kW)
	a = m.M
	if IM == 0 {
		ge = kT
		goto hM
	}
	kX = 2056
dn:
	uC = kT
	uD = 1
	uE = kX
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = uD
	kY = uC
	kZ = uE
	goto a0
hP:
	IG = m.Env.PyObject_GetAttr(m, kV, uw)
	a = m.M
	cp = IG
	goto hQ
hE:
	E = IO
	goto hF
hL:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d1
	IX = m.G1
	IY = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[71])))
	aI = Fn2441(m, IY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	if aI == d1 {
		gG = d1
		goto z
	}
	IZ = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[72])))
	k8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I0 = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	u0 = *(*int32)(unsafe.Add(a, uint32(I0)+72))
	if u0 == 0 {
		goto hR
	}
	I1 = m.T0[u0].(func(*base.Module, int32, int32) int32)(m, k8, uZ)
	a = m.M
	aJ = I1
hS:
	if aJ == 0 {
		gG = d1
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aJ
	u1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < u1 {
		u2 = aJ
		goto hT
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = u1 + 1
	I3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	u2 = I3
hT:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u2
	I4 = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[68])))
	cq = m.Env.PyObject_VectorcallMethod(m, I5, b+48, int32(-2147483647), gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cq
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, I6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gh
	u3 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < u3 {
		goto dp
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = u4
	if u4 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
dp:
	if cq == 0 {
		gG = gh
		goto z
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	I8 = m.G22
	if I7 == I8 {
		goto hU
	}
	by = aI
	gi = -2147483646
	gj = T
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	I9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cq
	Ja = Fn2447(m, by, gj, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ja
	Jb = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2410(m, Jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	u9 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < u9 {
		goto dq
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = va
	if va != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	vb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < vb {
		goto dr
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = vc
	if vc != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
dr:
	lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lc
	bz = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bz == lc {
		gG = lc
		goto z
	}
	vd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vd
	Jc = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[73])))
	ld = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Jd = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	vf = *(*int32)(unsafe.Add(a, uint32(Jd)+72))
	if vf == vd {
		goto hV
	}
	Je = m.T0[vf].(func(*base.Module, int32, int32) int32)(m, ld, ve)
	a = m.M
	ay = Je
hW:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ay
	if ay != 0 {
		goto hX
	}
	vj = 0
hY:
	gl = 0
	k = gl
	v = gl
	l = bz
	n = gl
	o = gl
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = vj
	x = 2065
	goto a
z:
	eb = 0
	k = eb
	v = eb
	l = eb
	n = eb
	o = eb
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = gG
	x = 2063
	goto a
hR:
	I2 = m.Env.PyObject_GetAttr(m, k8, uZ)
	a = m.M
	aJ = I2
	goto hS
hU:
	k9 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = k9
	cr = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	u5 = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < u5 {
		goto hZ
	}
	*(*int32)(unsafe.Add(a, uint32(k9))) = u5 + 1
hZ:
	u6 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < u6 {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = u6 + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cr
	la = 3
	lb = b + 48
	u7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < u7 {
		by = cr
		gi = la
		gj = lb
		goto a2
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = u8
	if u8 != 0 {
		by = cr
		gi = la
		gj = lb
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	by = cr
	gi = la
	gj = lb
	goto a2
hV:
	Jf = m.Env.PyObject_GetAttr(m, ld, ve)
	a = m.M
	ay = Jf
	goto hW
h1:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gm
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gm
	Jj = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[74])))
	aK = Fn2441(m, Jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	if aK == gm {
		xq = gm
		goto ds
	}
	Jl = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	Jm = m.G22
	if Jl == Jm {
		goto h2
	}
	bA = aK
	d3 = 0
	gn = -2147483645
	gp = ch
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d3
	Jn = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Jo
	Jp = Fn2447(m, bA, gp, gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Jp
	Fn2410(m, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	vo = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < vo {
		goto dt
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = vp
	if vp != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
dt:
	lg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = lg
	H = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if H == lg {
		xq = lg
		goto ds
	}
	vq = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < vq {
		goto du
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = vr
	if vr != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
du:
	vs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vs
	Jq = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[14])))
	lh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Jr = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	vu = *(*int32)(unsafe.Add(a, uint32(Jr)+72))
	if vu == vs {
		goto h3
	}
	Js = m.T0[vu].(func(*base.Module, int32, int32) int32)(m, lh, vt)
	a = m.M
	V = Js
h4:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	vv = 0
	if V == vv {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	vw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < vw {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = vw + 1
h5:
	Ju = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[65])))
	Jv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	vy = *(*int32)(unsafe.Add(a, uint32(Jv)+72))
	if vy == 0 {
		goto h6
	}
	Jw = m.T0[vy].(func(*base.Module, int32, int32) int32)(m, f, vx)
	a = m.M
	gq = Jw
h7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gq
	if gq == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	Jy = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[76])))
	if bB == 0 {
		goto a4
	}
	vz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < vz {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = vz + 1
h8:
	Jz = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[77])))
	JB = m.Env.PyObject_VectorcallMethod(m, JA, b+48, int32(-2147483647), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = JB
	Fn2410(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	li = *(*int32)(unsafe.Add(a, uint32(b)+148))
	vA = *(*int32)(unsafe.Add(a, uint32(li)))
	if 1073741823 < vA {
		goto dv
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(li))) = vB
	if vB != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, li)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	vC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < vC {
		goto dw
	}
	vD = vC + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = vD
	if vD != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
dw:
	vE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < vE {
		goto dx
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = vF
	if vF != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
dx:
	lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = lj
	K = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if K != 0 {
		goto h9
	}
a4:
	lk = 0
	k = lk
	v = lk
	l = H
	n = lk
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = vv
	x = 2068
	goto a
hX:
	vg = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < vg {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = vg + 1
ia:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gk
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	Jg = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[68])))
	Ji = m.Env.PyObject_VectorcallMethod(m, Jh, b+48, int32(-2147483647), gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ji
	Fn2410(m, ay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gk
	vh = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < vh {
		goto dy
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = vi
	if vi != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if F != 0 {
		goto h1
	}
	vj = gk
	goto hY
ds:
	mh = 0
	k = mh
	v = mh
	l = bz
	n = mh
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = xq
	x = 2066
	goto a
h2:
	cs = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	d2 = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	vk = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < vk {
		goto ib
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = vk + 1
ib:
	vl = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < vl {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = vl + 1
ic:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cs
	le = 4
	lf = b + 48
	vm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < vm {
		bA = cs
		d3 = d2
		gn = le
		gp = lf
		goto a3
	}
	vn = vm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = vn
	if vn != 0 {
		bA = cs
		d3 = d2
		gn = le
		gp = lf
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	bA = cs
	d3 = d2
	gn = le
	gp = lf
	goto a3
h3:
	Jt = m.Env.PyObject_GetAttr(m, lh, vt)
	a = m.M
	V = Jt
	goto h4
h9:
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ll
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ll
	lm = 2070
	JC = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[63])))
	a7 = Fn2441(m, JD)
	a = m.M
	if a7 == ll {
		xn = lj
		xo = lm
		goto dz
	}
	JE = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[78])))
	JF = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	vH = *(*int32)(unsafe.Add(a, uint32(JF)+72))
	if vH == 0 {
		goto id
	}
	JG = m.T0[vH].(func(*base.Module, int32, int32) int32)(m, a7, vG)
	a = m.M
	ln = JG
ie:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ln
	if ln != 0 {
		goto ig
	}
	k = lj
	v = a7
	l = H
	n = K
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = 0
	x = lm
	goto a
h6:
	Jx = m.Env.PyObject_GetAttr(m, f, vx)
	a = m.M
	gq = Jx
	goto h7
dz:
	xp = 0
	k = xn
	v = xp
	l = H
	n = K
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = xp
	x = xo
	goto a
id:
	JH = m.Env.PyObject_GetAttr(m, a7, vG)
	a = m.M
	ln = JH
	goto ie
ig:
	vI = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < vI {
		goto dA
	}
	vJ = vI + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = vJ
	if vJ != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
dA:
	vK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < vK {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = vK + 1
ih:
	d4 = 0
	bC = m.Env.PyList_New(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bC
	if bC == d4 {
		aL = d4
		aM = d4
		goto d
	}
	lo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lo
	JI = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[33])))
	a8 = Fn2441(m, JJ)
	a = m.M
	if a8 != 0 {
		goto ii
	}
	aL = lo
	aM = 0
d:
	Fn2410(m, aL)
	a = m.M
	k = d4
	v = E
	l = H
	n = K
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = aM
	x = 2076
	goto a
ii:
	JK = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[79])))
	JL = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	vM = *(*int32)(unsafe.Add(a, uint32(JL)+72))
	if vM == 0 {
		goto ij
	}
	JM = m.T0[vM].(func(*base.Module, int32, int32) int32)(m, a8, vL)
	a = m.M
	lp = JM
ik:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lp
	if lp == 0 {
		aL = lo
		aM = a8
		goto d
	}
	vN = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < vN {
		goto dB
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = vO
	if vO != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
dB:
	lq = *(*int32)(unsafe.Add(a, uint32(b)+196))
	JO = *(*int32)(unsafe.Add(a, uint32(lq)+4))
	JP = m.G22
	if JO != JP {
		gr = -2147483647
		gs = T
		goto a5
	}
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lr
	ls = *(*int32)(unsafe.Add(a, uint32(lq)+8))
	vP = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < vP {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(lr))) = vP + 1
il:
	vQ = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < vQ {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(ls))) = vQ + 1
im:
	lt = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ls
	lu = 2
	lv = b + 48
	vR = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < vR {
		gr = lu
		gs = lv
		goto a5
	}
	vS = vR + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = vS
	if vS != 0 {
		gr = lu
		gs = lv
		goto a5
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
	gr = lu
	gs = lv
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	JQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JQ
	JR = *(*int32)(unsafe.Add(a, uint32(b)+196))
	JS = Fn2447(m, JR, gs, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = JS
	JT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2410(m, JT)
	a = m.M
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gt
	lw = *(*int32)(unsafe.Add(a, uint32(b)+196))
	vT = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < vT {
		goto dC
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = vU
	if vU != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ct != 0 {
		goto in
	}
	aL = 0
	aM = gt
	goto d
ij:
	JN = m.Env.PyObject_GetAttr(m, a8, vL)
	a = m.M
	lp = JN
	goto ik
in:
	vV = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	JU = m.G37
	if vV == JU {
		goto io
	}
	JV = m.G32
	if vV != JV {
		goto ip
	}
io:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ct
	vW = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < vW {
		goto iq
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = vW + 1
iq:
	vX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = vX
	ly = vX
ir:
	lz = *(*int32)(unsafe.Add(a, uint32(b)+204))
	v0 = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < v0 {
		goto dD
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = v1
	if v1 != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
dD:
	gu = 0
is:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	d5 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ly != 0 {
		goto it
	}
	JX = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	JY = m.G37
	v2 = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if JX != JY {
		goto iu
	}
	if v2 <= gv {
		goto A
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(JZ+gv<<2)))
	v3 = *(*int32)(unsafe.Add(a, uint32(lA)))
	if v3 < 1073741824 {
		v5 = v3
		lC = lA
		goto dE
	}
	gw = lA
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gw
	J0 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = J0 + 1
	bF = gw
iv:
	Fn2410(m, gu)
	a = m.M
	xk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = xk
	K7 = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(K7)+uint32(_consts[80])))
	K8 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	xm = *(*int32)(unsafe.Add(a, uint32(K8)+72))
	if xm == xk {
		goto iw
	}
	K9 = m.T0[xm].(func(*base.Module, int32, int32) int32)(m, bF, xl)
	a = m.M
	gF = K9
ix:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gF
	mg = 0
	if gF == mg {
		aL = bF
		aM = mg
		goto d
	}
	Lb = Fn2794(m, bC, gF)
	a = m.M
	if Lb == 0 {
		gu = bF
		goto is
	}
	aL = bF
	aM = mg
	goto d
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = -1
	lx = m.Env.PyObject_GetIter(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = lx
	if lx == 0 {
		aL = 0
		aM = gt
		goto d
	}
	vY = 0
	JW = *(*int32)(unsafe.Add(a, uint32(lx)+4))
	vZ = *(*int32)(unsafe.Add(a, uint32(JW)+112))
	if vZ == vY {
		aL = vY
		aM = gt
		goto d
	}
	ly = vZ
	goto ir
A:
	lE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	v7 = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < v7 {
		goto dG
	}
	v8 = v7 + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = v8
	if v8 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	Fn2410(m, gu)
	a = m.M
	J4 = m.G11
	J5 = m.G12
	if uc != 0 {
		goto iy
	}
	gx = J4
iz:
	v9 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < v9 {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = v9 + 1
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gx
	J6 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[36])))
	lF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J7 = *(*int32)(unsafe.Add(a, uint32(lF)+4))
	wb = *(*int32)(unsafe.Add(a, uint32(J7)+72))
	if wb == 0 {
		goto iB
	}
	J8 = m.T0[wb].(func(*base.Module, int32, int32) int32)(m, lF, wa)
	a = m.M
	cu = J8
iC:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cu
	lG = 0
	if cu == lG {
		mf = lG
		goto dH
	}
	Ka = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(Ka)+uint32(_consts[81])))
	Kb = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	wd = *(*int32)(unsafe.Add(a, uint32(Kb)+72))
	if wd == 0 {
		goto iD
	}
	Kc = m.T0[wd].(func(*base.Module, int32, int32) int32)(m, cu, wc)
	a = m.M
	lH = Kc
iE:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lH
	if lH == 0 {
		mf = lG
		goto dH
	}
	lI = *(*int32)(unsafe.Add(a, uint32(b)+204))
	we = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < we {
		goto dI
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = wf
	if wf != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
dI:
	wg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = wg
	Ke = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[82])))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Kf = *(*int32)(unsafe.Add(a, uint32(lJ)+4))
	wi = *(*int32)(unsafe.Add(a, uint32(Kf)+72))
	if wi == wg {
		goto iF
	}
	Kg = m.T0[wi].(func(*base.Module, int32, int32) int32)(m, lJ, wh)
	a = m.M
	lK = Kg
iG:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lK
	if lK != 0 {
		goto iH
	}
	mf = 0
dH:
	k = 0
	v = E
	l = H
	n = K
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = mf
	x = 2081
	goto a
it:
	lD = m.T0[ly].(func(*base.Module, int32) int32)(m, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = lD
	if lD != 0 {
		bF = lD
		goto iv
	}
	v6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v6 == 0 {
		goto A
	}
	J1 = m.G27
	J2 = *(*int32)(unsafe.Add(a, uint32(J1)))
	J3 = Fn2484(m, v6, J2)
	a = m.M
	if J3 != 0 {
		goto iI
	}
	aL = gu
	aM = 0
	goto d
dE:
	*(*int32)(unsafe.Add(a, uint32(lC))) = v5 + 1
	gw = lC
	goto dF
iu:
	if v2 <= gv {
		goto A
	}
	lB = *(*int32)(unsafe.Add(a, uint32(d5+gv<<2+16)))
	v4 = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < v4 {
		gw = lB
		goto dF
	}
	v5 = v4
	lC = lB
	goto dE
iI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
iy:
	gx = J5
	goto iz
iB:
	J9 = m.Env.PyObject_GetAttr(m, lF, wa)
	a = m.M
	cu = J9
	goto iC
iD:
	Kd = m.Env.PyObject_GetAttr(m, cu, wc)
	a = m.M
	lH = Kd
	goto iE
iF:
	Kh = m.Env.PyObject_GetAttr(m, lJ, wh)
	a = m.M
	lK = Kh
	goto iG
iH:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wj = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < wj {
		goto dJ
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = wk
	if wk != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
dJ:
	wl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = wl
	lM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Ki = *(*int32)(unsafe.Add(a, uint32(lM)+4))
	Kj = m.G22
	if Ki != Kj {
		gy = -2147483646
		d6 = wl
		gz = ch
		goto a6
	}
	cv = *(*int32)(unsafe.Add(a, uint32(lM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	lN = *(*int32)(unsafe.Add(a, uint32(lM)+8))
	wm = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < wm {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = wm + 1
iJ:
	wn = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < wn {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(lN))) = wn + 1
iK:
	lO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lN
	lP = 3
	lQ = b + 48
	wo = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < wo {
		gy = lP
		d6 = cv
		gz = lQ
		goto a6
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = wp
	if wp != 0 {
		gy = lP
		d6 = cv
		gz = lQ
		goto a6
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
	gy = lP
	d6 = cv
	gz = lQ
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d6
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K
	Kk = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Kk
	Kl = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Kl
	Km = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d7
	if d7 == 0 {
		wF = E
		goto iL
	}
	wq = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < wq {
		wr = d7
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = wq + 1
	Kn = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wr = Kn
iM:
	Ko = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Kp = m.Env.PyObject_Vectorcall(m, Ko, gz, gy, wr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Kp
	Fn2410(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	ws = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ws {
		goto dK
	}
	wt = ws + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = wt
	if wt != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
dK:
	wu = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < wu {
		goto dL
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = wv
	if wv != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	lR = *(*int32)(unsafe.Add(a, uint32(b)+196))
	ww = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < ww {
		goto dM
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(lR))) = wx
	if wx != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, lR)
	a = m.M
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	lS = *(*int32)(unsafe.Add(a, uint32(b)+204))
	wy = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < wy {
		goto dN
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(lS))) = wz
	if wz != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	lT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wA = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < wA {
		goto dO
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = wB
	if wB != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	lU = *(*int32)(unsafe.Add(a, uint32(b)+148))
	wC = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < wC {
		goto dP
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = wD
	if wD != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, lU)
	a = m.M
dP:
	wE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = wE
	az = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if az != 0 {
		goto iN
	}
	wF = wE
iL:
	wG = 0
	k = wG
	v = wF
	l = H
	n = K
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = wG
	x = lm
	goto a
iN:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	lV = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lV
	wH = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < wH {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(lV))) = wH + 1
iO:
	Kq = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[84])))
	lW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Kr = *(*int32)(unsafe.Add(a, uint32(lW)+4))
	wJ = *(*int32)(unsafe.Add(a, uint32(Kr)+72))
	if wJ == 0 {
		goto iP
	}
	Ks = m.T0[wJ].(func(*base.Module, int32, int32) int32)(m, lW, wI)
	a = m.M
	bD = Ks
iQ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bD
	lX = 2083
	if bD == 0 {
		xn = az
		xo = lX
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bD
	wK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < wK {
		wL = bD
		goto iR
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = wK + 1
	Ku = *(*int32)(unsafe.Add(a, uint32(b)+204))
	wL = Ku
iR:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wL
	Kv = m.G1
	Kw = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[68])))
	Kx = m.Env.PyObject_VectorcallMethod(m, Kw, b+48, int32(-2147483647), gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Kx
	Ky = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn2410(m, Ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gA
	lY = *(*int32)(unsafe.Add(a, uint32(b)+196))
	wM = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < wM {
		goto dQ
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(lY))) = wN
	if wN != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, lY)
	a = m.M
dQ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	wO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if wO != 0 {
		goto iS
	}
	k = az
	v = 0
	l = H
	n = K
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = e
	w = gA
	x = lX
	goto a
iP:
	Kt = m.Env.PyObject_GetAttr(m, lW, wI)
	a = m.M
	bD = Kt
	goto iQ
iS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	Kz = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Kz
	lZ = 0
	KA = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[85])))
	KC = m.Env.PyObject_VectorcallMethod(m, KB, b+48, int32(-2147483645), lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = KC
	KD = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2410(m, KD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lZ
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < wP {
		goto dR
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = wQ
	if wQ != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	cw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cw == 0 {
		k = az
		v = 0
		l = H
		n = K
		o = F
		p = g
		q = y
		r = C
		s = A
		t = z
		u = e
		w = lZ
		x = lX
		goto a
	}
	wR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < wR {
		goto dS
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = wS
	if wS != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dS:
	gB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gB
	KE = m.G1
	KF = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[74])))
	d8 = Fn2441(m, KF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d8
	if d8 == gB {
		xj = gB
		goto dT
	}
	KG = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	KH = m.G22
	if KG != KH {
		gC = ch
		gD = -2147483645
		goto a7
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l4
	l5 = *(*int32)(unsafe.Add(a, uint32(d8)+8))
	wT = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < wT {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = wT + 1
iT:
	wU = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < wU {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = wU + 1
iU:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l5
	l7 = 4
	l8 = b + 48
	wV = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < wV {
		gC = l8
		gD = l7
		goto a7
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = wW
	if wW != 0 {
		gC = l8
		gD = l7
		goto a7
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
	gC = l8
	gD = l7
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cw
	KI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KI
	KJ = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = KK
	KL = *(*int32)(unsafe.Add(a, uint32(b)+148))
	KM = Fn2447(m, KL, gC, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = KM
	KN = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2410(m, KN)
	a = m.M
	wX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = wX
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	wY = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < wY {
		goto dU
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(l9))) = wZ
	if wZ != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, l9)
	a = m.M
dU:
	w0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w0
	cx = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cx == w0 {
		xj = wX
		goto dT
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < w1 {
		goto dV
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = w2
	if w2 != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
dV:
	w3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = w3
	KO = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(KO)+uint32(_consts[10])))
	ma = *(*int32)(unsafe.Add(a, uint32(d)+12))
	KP = *(*int32)(unsafe.Add(a, uint32(ma)+4))
	w5 = *(*int32)(unsafe.Add(a, uint32(KP)+72))
	if w5 == w3 {
		goto iV
	}
	KQ = m.T0[w5].(func(*base.Module, int32, int32) int32)(m, ma, w4)
	a = m.M
	bE = KQ
iW:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bE
	if bE != 0 {
		goto iX
	}
	xa = 0
iY:
	k = az
	v = 0
	l = H
	n = K
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = cx
	w = xa
	x = 2085
	goto a
dT:
	k = az
	v = 0
	l = H
	n = K
	o = F
	p = g
	q = y
	r = C
	s = A
	t = z
	u = cw
	w = xj
	x = 2084
	goto a
iV:
	KR = m.Env.PyObject_GetAttr(m, ma, w4)
	a = m.M
	bE = KR
	goto iW
iZ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	KX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	KY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	KZ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn2774(m, dH, KX, KY, KZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gE
	K0 = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[13])))
	d9 = Fn2496(m, Q, K1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d9
	xb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < xb {
		goto dW
	}
	xc = xb + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = xc
	if xc != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
dW:
	if d9 != 0 {
		goto i0
	}
	gN = az
	gO = H
	gP = K
	gQ = F
	gR = g
	gS = y
	gT = C
	gU = A
	gV = z
	gW = cx
	goto aF
iX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bE
	w6 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < w6 {
		w7 = bE
		goto i1
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = w6 + 1
	KS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	w7 = KS
i1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w7
	mb = 0
	KT = m.G1
	KU = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[87])))
	KV = m.Env.PyObject_VectorcallMethod(m, KU, b+48, int32(-2147483646), mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = KV
	KW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2410(m, KW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(b)+192))
	w8 = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < w8 {
		goto dX
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(mc))) = w9
	if w9 != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, mc)
	a = m.M
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	gE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if gE != 0 {
		goto iZ
	}
	xa = mb
	goto iY
i0:
	xd = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < xd {
		goto dY
	}
	xe = xd + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = xe
	if xe != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
dY:
	md = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = md
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = md
	K2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	K4 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn2774(m, dE, K2, K3, K4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gE
	K5 = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[13])))
	ea = Fn2496(m, G, K6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ea
	xf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= xf {
		goto dZ
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = xg
	if xg != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
dZ:
	if ea == 0 {
		bI = az
		bJ = md
		bK = H
		bL = K
		bM = F
		bN = h
		bO = N
		bP = g
		bQ = y
		bR = C
		bS = A
		bT = z
		bU = cx
		cP = iY
		bV = B
		bW = f
		goto g
	}
	xh = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < xh {
		goto d0
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = xi
	if xi != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
d0:
	me = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = me
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = me
	ew = az
	ex = me
	ey = H
	ez = K
	eA = F
	eB = h
	eC = N
	eD = g
	eE = y
	eF = C
	eG = A
	eH = z
	eI = cx
	mK = gE
	eJ = B
	eK = f
	goto bo
iw:
	La = m.Env.PyObject_GetAttr(m, bF, xl)
	a = m.M
	gF = La
	goto ix
g0:
	xF = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < xF {
		xG = ef
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = xF + 1
	Lj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	xG = Lj
i2:
	Lk = m.Env.PyObject_Vectorcall(m, a9, gJ, gI, xG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Lk
	Fn2410(m, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	mp = *(*int32)(unsafe.Add(a, uint32(b)+192))
	xH = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < xH {
		goto d1
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(mp))) = xI
	if xI != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, mp)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	mq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	xJ = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < xJ {
		goto d2
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = xK
	if xK != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
d2:
	xL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = xL
	xM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < xM {
		goto d3
	}
	xN = xM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = xN
	if xN != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
d3:
	xO = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if xO == 0 {
		cD = xL
		cE = 0
		cF = f4
		goto k
	}
	gK = 0
	Fn2495(m, xO, gK, gK, gK)
	a = m.M
	mr = *(*int32)(unsafe.Add(a, uint32(b)+204))
	xP = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < xP {
		goto d4
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(mr))) = xQ
	if xQ != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, mr)
	a = m.M
d4:
	xR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = xR
	cD = xR
	cE = gK
	cF = f4
	goto k
fh:
	Lz = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	mu = Lz
	goto fi
ff:
	LV = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	my = LV
	goto fg
fc:
	mB = 0
	yo = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < yo {
		bX = ek
		bY = mB
		bZ = b
		b0 = d
		hb = as
		b1 = el
		b2 = I
		b3 = em
		b4 = en
		b5 = h
		b6 = N
		b7 = eo
		b8 = ep
		b9 = eq
		ca = er
		cb = es
		cc = et
		cd = B
		ce = f
		goto t
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = yp
	if yp != 0 {
		bX = ek
		bY = mB
		bZ = b
		b0 = d
		hb = as
		b1 = el
		b2 = I
		b3 = em
		b4 = en
		b5 = h
		b6 = N
		b7 = eo
		b8 = ep
		b9 = eq
		ca = er
		cb = es
		cc = et
		cd = B
		ce = f
		goto t
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
	bX = ek
	bY = mB
	bZ = b
	b0 = d
	hb = as
	b1 = el
	b2 = I
	b3 = em
	b4 = en
	b5 = h
	b6 = N
	b7 = eo
	b8 = ep
	b9 = eq
	ca = er
	cb = es
	cc = et
	cd = B
	ce = f
	goto t
d5:
	W = 0
	ew = yE
	ex = aZ
	ey = W
	ez = W
	eA = W
	eB = W
	eC = W
	eD = W
	eE = W
	eF = W
	eG = W
	eH = W
	eI = aY
	mK = yF
	eJ = W
	eK = l1
	goto bo
e8:
	yD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < yD {
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = yD + 1
i3:
	yE = 0
	yF = aY
	goto d5
e9:
	Mw = m.Env.PyObject_GetAttr(m, mC, yu)
	a = m.M
	bH = Mw
	goto fa
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bH
	yx = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < yx {
		yy = bH
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = yx + 1
	Mx = *(*int32)(unsafe.Add(a, uint32(b)+196))
	yy = Mx
i4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yy
	mD = 0
	My = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[87])))
	MA = m.Env.PyObject_VectorcallMethod(m, Mz, b+48, int32(-2147483646), mD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = MA
	MB = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn2410(m, MB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	yz = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < yz {
		goto d6
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(mE))) = yA
	if yA != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, mE)
	a = m.M
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	yB = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if yB == 0 {
		yI = 0
		yJ = mD
		yK = yw
		goto bJ
	}
	yC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = yC
	yE = yC
	yF = yB
	goto d5
e7:
	MW = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn2410(m, MW)
	a = m.M
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mJ
	MX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn2410(m, MX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mJ
	MY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn2410(m, MY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mJ
	Fn2774(m, dy, aW, dz, aX)
	a = m.M
	bX = bI
	bY = bJ
	bZ = b
	b0 = d
	hb = as
	b1 = bK
	b2 = I
	b3 = bL
	b4 = bM
	b5 = bN
	b6 = bO
	b7 = bP
	b8 = bQ
	b9 = bR
	ca = bS
	cb = bT
	cc = bU
	cd = bV
	ce = bW
	goto t
e5:
	MQ = m.Env.PyObject_IsTrue(m, aV)
	a = m.M
	mH = MQ
	goto e6
e4:
	M2 = m.G1
	M3 = m.Env.Py_EnterRecursiveCall(m, M2+8445)
	a = m.M
	if M3 != 0 {
		goto d7
	}
	zj = m.T0[zi].(func(*base.Module, int32, int32, int32) int32)(m, i, zh, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if zj != 0 {
		cQ = zj
		goto by
	}
	M4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if M4 != 0 {
		goto d7
	}
	M5 = m.G1
	M6 = m.G18
	M7 = *(*int32)(unsafe.Add(a, uint32(M6)))
	m.Env.PyErr_SetString(m, M7, M5+40250)
	a = m.M
d7:
	cQ = 0
	goto by
eW:
	zy = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < zy {
		goto d8
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = zz
	if zz != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
d8:
	Fn2774(m, dv, U, dw, bh)
	a = m.M
	Nc = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[13])))
	Nd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	zB = *(*int32)(unsafe.Add(a, uint32(Nd)+64))
	if zB != 0 {
		goto e3
	}
	Ne = m.Env.PyObject_Call(m, i, zA, int32(0))
	a = m.M
	cR = Ne
	goto ay
eX:
	Nk = m.G1
	Nl = m.Env.Py_EnterRecursiveCall(m, Nk+8445)
	a = m.M
	if Nl != 0 {
		goto d9
	}
	zZ = m.T0[zY].(func(*base.Module, int32, int32, int32) int32)(m, i, hl, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if zZ != 0 {
		aq = zZ
		goto bq
	}
	Nm = m.Env.PyErr_Occurred(m)
	a = m.M
	if Nm != 0 {
		goto d9
	}
	Nn = m.G1
	No = m.G18
	Np = *(*int32)(unsafe.Add(a, uint32(No)))
	m.Env.PyErr_SetString(m, Np, Nn+40250)
	a = m.M
d9:
	aq = 0
	goto bq
eY:
	Nu = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	mM = Nu
	goto eZ
e2:
	AR = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < AR {
		goto ea
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = AS
	if AS != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
ea:
	db = ew
	dc = eK
	dd = ex
	mP = b
	e8 = d
	de = ey
	df = I
	dg = ez
	dh = eA
	di = bm
	dj = eB
	dk = eC
	dl = eD
	dm = eE
	dn = eF
	do = eG
	dp = eH
	mQ = mK
	dq = eI
	dr = eJ
	goto a9
}
func Fn2853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, F, b, G, l, n, p, H, I, d, h, J, K, L, i, q int32
	var c, r, s, N, O, e, t, u, v, w, x, P, f, y, j, Q int32
	var R, S, z, A, B, g, C, D, E, k int32
	var T int64
	_, _ = L, S
	o = 0
	F = m.G0
	b = F - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	G = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 94745
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104795
	Q = m.G13
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, j+104387, b)
	a = m.M
a:
	E = m.G1
	Fn2460(m, E+94676, 2048, E+2690)
	a = m.M
	k = 0
c:
	m.G0 = b + 64
	return k
d:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		k = g
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = g
	goto c
k:
	B = m.G1
	Fn2460(m, B+94676, 2048, B+2690)
	a = m.M
	g = 0
	goto d
l:
	if d == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
m:
	s = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	O = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, O, b+56, int32(-2147483646), int32(0))
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if e == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto h
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	x = m.G11
	P = m.G12
	if e == x {
		goto n
	}
	f = P
o:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	g = f
	goto d
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	c = i
	goto b
f:
	H = m.G1
	I = Fn2662(m, l3, l1+l2<<2, b+56, b+52, l2, l, H+94745)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if I < 0 {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 94745
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104795
	J = m.G13
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, h+104387, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	goto f
n:
	f = x
	goto o
}
func Fn7318(m *base.Module, l0 int32) int32 {
	a := m.M
	var f2, yj, b, yk, iR, yl, ym, yn, iS, iT, f3, hf, iU, iV, iW, iX int32
	var iY, iZ, hg, yo, yp, yq, yr, hh, i0, hi, i1, ys, i2, hj, yt, i3 int32
	var yu, i4, i5, i6, i7, i8, i9, ja, hk, ac, ex, jb, jc, hl, yv, yw int32
	var c0, f4, cb, yx, yy, jd, je, yz, jf, jg, hm, ey, yA, yB, hn, f5 int32
	var ho, hp, f6, f7, hq, hr, f8, hs, yC, yD, jh, ji, f9, yE, ga, jj int32
	var jk, yF, jl, jm, ht, gb, jn, yG, jo, jp, hu, hv, jq, jr, js, jt int32
	var ju, hw, jv, yH, yI, yJ, jw, cc, yK, jx, ez, yL, jy, yM, jz, yN int32
	var jA, yO, jB, yP, yQ, jC, eA, jD, jE, jF, jG, yR, yS, jH, yT, yU int32
	var hx, yV, jI, yW, yX, yY, hy, yZ, y0, y1, y2, hz, y3, y4, jJ, y5 int32
	var y6, y7, y8, y9, za, zb, zc, zd, ze, zf, zg, hA, zh, zi, cd, g int32
	var jK, zj, zk, zl, jL, jM, hB, zm, zn, ce, jN, zo, zp, zq, jO, jP int32
	var gc, zr, zs, cf, jQ, zt, zu, zv, jR, jS, jT, zw, zx, a1, jU, zy int32
	var jV, c1, jW, zz, zA, zB, jX, jY, jZ, j0, j1, zC, zD, a2, j2, zE int32
	var j3, c2, j4, zF, zG, zH, j5, j6, j7, j8, c3, j9, zI, hC, zJ, c4 int32
	var zK, ka, c5, zL, zM, zN, hD, zO, zP, zQ, gd, kb, kc, kd, zR, zS int32
	var zT, ke, kf, kg, kh, zU, ki, zV, zW, am, zX, zY, zZ, z0, z1, z2 int32
	var z3, z4, z5, z6, cg, az, z7, z8, z9, Aa, Ab, Ac, Ad, Ae, Af, hE int32
	var kj, c6, Ag, Ah, Ai, kk, kl, km, kn, ko, kp, Aj, Ak, a3, kq, Al int32
	var kr, c7, ks, Am, An, Ao, kt, ku, kv, kw, kx, Ap, Aq, a4, ky, Ar int32
	var kz, c8, kA, As, At, Au, kB, kC, kD, kE, eB, Av, Aw, Ax, Ay, Az int32
	var I, ge, kF, kG, kH, a5, kI, c9, kJ, AA, AB, AC, kK, kL, da, kM int32
	var AD, AE, AF, kN, kO, db, kP, AG, AH, AI, kQ, kR, dc, kS, AJ, AK int32
	var AL, kT, kU, kV, kW, kX, AM, AN, a6, kY, AO, kZ, dd, k0, AP, AQ int32
	var AR, k1, k2, k3, k4, k5, AS, AT, a7, k6, AU, k7, de, k8, AV, AW int32
	var AX, k9, la, lb, lc, gf, AY, AZ, A0, J, gg, ld, le, lf, a8, lg int32
	var df, lh, A1, A2, A3, li, lj, dg, lk, A4, A5, A6, ll, lm, dh, ln int32
	var A7, A8, A9, lo, lp, di, lq, Ba, Bb, Bc, lr, ls, lt, lu, hF, Bd int32
	var Be, Bf, an, lv, lw, gh, lx, dj, ly, Bg, Bh, Bi, lz, lA, dk, lB int32
	var Bj, Bk, Bl, lC, lD, lE, lF, lG, Bm, Bn, a9, lH, Bo, lI, dl, lJ int32
	var Bp, Bq, Br, lK, lL, lM, lN, Bs, Bt, aA, Bu, Bv, Bw, Bx, lO, lP int32
	var By, Bz, BA, lQ, lR, lS, lT, lU, BB, BC, ba, lV, BD, lW, dm, lX int32
	var BE, BF, BG, lY, lZ, l1, l2, hG, BH, BI, BJ, ao, l3, l4, gi, l5 int32
	var dn, l6, BK, BL, BM, l7, l8, do, l9, BN, BO, BP, ma, mb, mc, md int32
	var BQ, BR, dp, hH, hI, BS, BT, ch, me, dq, mf, mg, mh, mi, mj, eC int32
	var dr, mk, BU, BV, BW, ml, mm, BX, BY, aJ, gj, BZ, B0, bb, mn, B1 int32
	var B2, mo, B3, B4, B5, ci, mp, mq, B6, B7, ds, mr, ms, dt, mt, mu int32
	var mv, mw, hJ, mx, B8, B9, Ca, my, mz, mA, Cb, Cc, h, i, mB, aB int32
	var mC, Cd, Ce, Cf, mD, mE, Cg, Ch, Ci, mF, mG, Cj, Ck, Cl, mH, mI int32
	var Cm, Cn, Co, mJ, mK, Cp, Cq, Cr, mL, mM, Cs, Ct, Cu, mN, mO, Cv int32
	var Cw, Cx, mP, mQ, Cy, Cz, CA, mR, mS, CB, CC, CD, CE, CF, CG, mT int32
	var CH, CI, mU, mV, mW, mX, ad, mY, gk, mZ, CJ, CK, CL, m0, m1, CM int32
	var CN, CO, m2, m3, CP, CQ, CR, gl, eD, CS, CT, CU, CV, aK, CW, eE int32
	var CX, CY, CZ, m4, C0, C1, m5, m6, m7, m8, ap, m9, hK, na, C2, C3 int32
	var C4, nb, nc, C5, C6, C7, hL, eF, C8, C9, Da, Db, bc, Dc, eG, cj int32
	var nd, ne, Dd, De, Df, nf, Dg, Dh, ng, nh, ni, nj, ae, nk, gm, nl int32
	var Di, Dj, Dk, nm, nn, Dl, Dm, Dn, no, np, Do, Dp, Dq, hM, eH, Dr int32
	var Ds, Dt, Du, bd, Dv, eI, ck, nq, nr, Dw, Dx, Dy, ns, Dz, DA, nt int32
	var nu, nv, nw, nx, DB, DC, cl, DD, ny, nz, DE, DF, DG, nA, nB, nC int32
	var nD, eJ, DH, DI, DJ, DK, DL, du, nE, nF, DM, DN, DO, nG, nH, nI int32
	var DP, DQ, eK, nJ, DR, DS, dv, nK, nL, hN, nM, DT, DU, DV, nN, nO int32
	var DW, DX, be, DY, nP, DZ, nQ, D0, D1, cm, nR, nS, nT, D2, D3, D4 int32
	var nU, nV, nW, D5, D6, x, hO, D7, D8, bf, hP, D9, nX, Ea, nY, Eb int32
	var Ec, bg, hQ, nZ, n0, Ed, Ee, dw, n1, dx, n2, n3, n4, n5, n6, n7 int32
	var Ef, cn, n8, aC, n9, oa, ob, oc, od, oe, of, og, oh, oi, oj, ok int32
	var Eg, Eh, bh, hR, y, ol, om, Ei, Ej, Ek, El, on, Em, En, Eo, Ep int32
	var oo, Eq, Er, Es, Et, op, Eu, Ev, Ew, Ex, oq, Ey, Ez, EA, EB, or int32
	var EC, ED, EE, EF, os, EG, EH, EI, EJ, ot, EK, EL, EM, EN, ou, EO int32
	var EP, EQ, ER, hS, ES, ET, EU, EV, z, ov, ow, EW, EX, EY, ox, oy int32
	var EZ, E0, E1, oz, oA, E2, E3, E4, oB, oC, E5, E6, E7, oD, oE, E8 int32
	var E9, Fa, oF, oG, Fb, Fc, Fd, oH, oI, Fe, Ff, Fg, oJ, oK, Fh, Fi int32
	var Fj, oL, oM, Fk, Fl, Fm, oN, oO, Fn, Fo, Fp, oP, oQ, Fq, Fr, Fs int32
	var gn, eL, Ft, Fu, Fv, Fw, bi, Fx, oR, oS, oT, oU, oV, oW, oX, eM int32
	var oY, oZ, o0, o1, o2, dy, o3, o4, o5, o6, o7, o8, Fy, Fz, FA, o9 int32
	var pa, FB, FC, aD, pb, FD, FE, bj, FF, pc, FG, pd, FH, FI, bk, pe int32
	var pf, pg, FJ, FK, dz, dA, ph, pi, pj, pk, hT, FL, co, pl, bl, pm int32
	var pn, po, pp, pq, pr, ps, pt, pu, hU, FM, FN, cp, E, FO, FP, FQ int32
	var FR, FS, FT, FU, FV, FW, FX, FY, FZ, F0, F1, F2, F3, F4, F5, F6 int32
	var F7, F8, F9, Ga, Gb, Gc, Gd, Ge, Gf, Gg, Gh, Gi, Gj, Gk, Gl, Gm int32
	var Gn, Go, Gp, Gq, Gr, p, pv, Gs, Gt, Gu, pw, Gv, Gw, Gx, px, Gy int32
	var Gz, GA, py, GB, GC, GD, pz, GE, GF, GG, pA, GH, GI, GJ, pB, GK int32
	var GL, GM, pC, GN, GO, GP, pD, GQ, GR, GS, pE, GT, GU, GV, pF, GW int32
	var GX, GY, pG, GZ, G4, G9, eN, hV, Ha, Hb, Hc, Hd, bm, He, pH, pI int32
	var pJ, pK, pL, pM, pN, eO, pO, pP, pQ, pR, pS, dB, pT, pU, pV, pW int32
	var pX, pY, Hf, Hg, Hh, pZ, p0, Hi, Hj, bn, p1, Hk, p2, Hl, p3, Hm int32
	var Hn, bo, gp, p4, p5, Ho, Hp, dC, dD, eP, p6, p7, p8, p9, qa, Hq int32
	var cq, qb, aE, qc, qd, qe, qf, qg, qh, qi, qj, qk, ql, Hr, Hs, bp int32
	var F, qm, qn, qo, qp, qq, Ht, Hu, Hv, Hw, qr, Hx, Hy, Hz, HA, qs int32
	var HB, HC, HD, HE, qt, HF, HG, HH, HI, qu, HJ, HK, HL, HM, qv, HN int32
	var HO, HP, HQ, qw, HR, HS, HT, HU, qx, HV, HW, HX, HY, hW, HZ, H0 int32
	var H1, H2, G, qy, qz, H3, H4, H5, qA, qB, H6, H7, H8, qC, qD, H9 int32
	var Ia, Ib, qE, qF, Ic, Id, Ie, qG, qH, If, Ig, Ih, qI, qJ, Ii, Ij int32
	var Ik, qK, qL, Il, Im, In, qM, qN, Io, Ip, Iq, qO, qP, Ir, Is, It int32
	var qQ, qR, Iu, Iv, Iw, gq, eQ, Ix, Iy, Iz, IA, bq, IB, qS, qT, qU int32
	var qV, qW, qX, qY, eR, qZ, q0, q1, q2, q3, dE, q4, q5, q6, q7, q8 int32
	var q9, IC, ID, IE, ra, rb, IF, IG, aL, IH, II, br, IJ, rc, IK, rd int32
	var IL, IM, cr, re, rf, IN, IO, dF, dG, rg, rh, ri, rj, rk, rl, IP int32
	var cs, rm, aF, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, IQ, IR int32
	var bs, H, IS, IT, IU, IV, IW, IX, IY, IZ, I0, I1, I2, I3, I4, I5 int32
	var I6, I7, I8, I9, Ja, Jb, Jc, Jd, Je, Jf, Jg, Jh, Ji, Jj, Jk, Jl int32
	var Jm, Jn, Jo, Jp, Jq, Jr, A, ry, rz, Js, Jt, Ju, rA, rB, Jv, Jw int32
	var Jx, rC, rD, Jy, Jz, JA, rE, rF, JB, JC, JD, rG, rH, JE, JF, JG int32
	var rI, rJ, JH, JI, JJ, rK, rL, JK, JL, JM, rM, rN, JN, JO, JP, rO int32
	var rP, JQ, JR, JS, rQ, rR, JT, JU, JV, rS, rT, JW, JX, JY, gr, eS int32
	var JZ, J0, J1, J2, bt, J3, rU, rV, rW, rX, rY, rZ, r0, eT, r1, r2 int32
	var r3, r4, r5, r6, dH, r7, r8, r9, sa, sb, sc, J4, J5, J6, sd, se int32
	var sf, J7, J8, aG, J9, Ka, bu, Kb, sg, Kc, sh, Kd, Ke, bv, si, sj int32
	var Kf, Kg, dI, gs, dJ, sk, sl, sm, sn, hX, Kh, ct, so, aM, sp, sq int32
	var sr, ss, st, su, sv, sw, sx, gt, sy, q, sz, sA, hY, Ki, Kj, Kk int32
	var Kl, Km, Kn, Ko, Kp, Kq, Kr, Ks, Kt, Ku, Kv, Kw, Kx, Ky, Kz, KA int32
	var KB, KC, KD, KE, KF, KG, KH, KI, KJ, KK, KL, KM, KN, KO, KP, KQ int32
	var KR, KS, KT, KU, KV, k, sB, sC, sD, KW, KX, KY, sE, sF, KZ, K0 int32
	var K1, sG, sH, K2, K3, K4, sI, sJ, K5, K6, K7, sK, sL, K8, K9, La int32
	var sM, sN, Lb, Lc, Ld, sO, sP, Le, Lf, Lg, sQ, sR, Lh, Li, Lj, sS int32
	var sT, Lk, Ll, Lm, sU, sV, Ln, Lo, Lp, sW, sX, Lq, Lr, Ls, sY, sZ int32
	var Lt, Lu, Lv, gu, eU, Lw, Lx, Ly, Lz, aN, LA, LB, hZ, s0, s1, s2 int32
	var s3, s4, s5, s6, s7, dK, s8, s9, ta, tb, tc, td, LC, LD, LE, te int32
	var tf, LF, LG, cu, tg, aH, th, ti, tj, LH, LI, LJ, tk, tl, LK, LL int32
	var LM, tm, tn, LN, LO, LP, gv, eV, LQ, LR, LS, LT, cv, LU, eW, to int32
	var dL, tp, tq, tr, ts, tt, tu, LV, LW, LX, tv, tw, tx, LY, LZ, f int32
	var L0, L3, ty, tz, tA, L4, L6, tB, h0, aq, tC, h1, tD, Ma, Mb, Mc int32
	var tE, tF, Md, Me, Mf, gw, eX, Mg, Mh, Mi, Mj, aO, Mk, eY, Ml, Mm int32
	var Mn, tG, Mo, Mp, tH, tI, tJ, tK, aj, tL, h2, tM, Mq, Mr, Ms, tN int32
	var tO, Mt, Mu, Mv, tP, tQ, Mw, Mx, My, gx, eZ, Mz, MA, MB, MC, aP int32
	var MD, e0, ME, MF, MG, tR, MH, MI, tS, tT, tU, tV, ar, tW, h3, tX int32
	var MJ, MK, ML, tY, tZ, MM, MN, MO, gy, e1, MP, MQ, MR, MS, aQ, MT int32
	var e2, MU, MV, MW, t0, MX, MY, t1, t2, t3, t4, af, t5, gz, t6, MZ int32
	var M0, M1, t7, t8, M2, M3, M4, t9, ua, M5, M6, M7, gA, e3, M8, M9 int32
	var Na, Nb, aR, Nc, e4, Nd, Ne, Nf, ub, Ng, Nh, uc, ud, ue, uf, as int32
	var ug, h4, uh, Ni, Nj, Nk, ui, uj, Nl, Nm, Nn, gB, e5, No, Np, Nq int32
	var Nr, aS, Ns, e6, Nt, Nu, Nv, uk, Nw, Nx, ul, um, un, uo, aT, up int32
	var uq, ur, Ny, Nz, NA, gC, e7, NB, NC, ND, NE, aU, NF, e8, NG, NH int32
	var NI, us, NJ, NK, ut, uu, uv, uw, at, ux, h5, uy, NL, NM, NN, uz int32
	var uA, NO, NP, NQ, gD, e9, NR, NS, NT, NU, aV, NV, fa, NW, NX, NY int32
	var uB, NZ, N0, uC, uD, uE, uF, uG, N1, N2, cw, N3, uH, uI, N4, N5 int32
	var N6, uJ, uK, uL, uM, K, uN, dM, uO, N7, N8, N9, uP, uQ, Oa, Ob int32
	var Oc, uR, uS, Od, Oe, Of, uT, uU, Og, Oh, Oi, uV, uW, Oj, Ok, Ol int32
	var gE, fb, Om, On, Oo, Op, bw, Oq, fc, uX, uY, Or, Os, Ot, uZ, u0 int32
	var au, u1, h6, u2, Ou, Ov, Ow, u3, u4, Ox, Oy, Oz, gF, fd, OA, OB int32
	var OC, OD, bx, OE, fe, u5, u6, OF, OG, OH, u7, u8, ag, u9, gG, va int32
	var OI, OJ, OK, vb, vc, OL, OM, ON, vd, ve, OO, OP, OQ, gH, ff, OR int32
	var OS, OT, OU, by, OV, fg, vf, vg, OW, OX, OY, vh, vi, L, vj, dN int32
	var vk, OZ, O0, O1, vl, vm, O2, O3, O4, vn, vo, O5, O6, O7, vp, vq int32
	var O8, O9, Pa, gI, fh, Pb, Pc, Pd, Pe, ah, Pf, h7, Pg, Ph, vr, vs int32
	var Pi, Pj, vt, Pk, Pl, fi, h8, vu, Pm, Pn, Po, vv, vw, Pp, Pq, bz int32
	var Pr, vx, Ps, vy, Pt, Pu, cx, vz, vA, vB, Pv, Pw, Px, vC, vD, vE int32
	var j, vF, gJ, vG, Py, Pz, PA, vH, vI, PB, PC, PD, vJ, vK, PE, PF int32
	var PG, gK, fj, PH, PI, PJ, PK, bA, PL, fk, vL, vM, PM, PN, PO, vN int32
	var vO, vP, vQ, PP, PQ, PR, vR, vS, PS, PT, PU, vT, vU, PV, PW, PX int32
	var gL, fl, PY, PZ, P0, P1, bB, P2, fm, vV, vW, P3, P4, P5, vX, vY int32
	var vZ, av, v0, h9, v1, P6, P7, P8, v2, v3, P9, Qa, Qb, gM, fn, Qc int32
	var Qd, Qe, Qf, bC, Qg, fo, v4, v5, Qh, Qi, Qj, v6, v7, R, v8, fp int32
	var v9, Qk, Ql, Qm, wa, wb, Qn, Qo, Qp, wc, wd, Qq, Qr, Qs, we, wf int32
	var Qt, Qu, Qv, gN, fq, Qw, Qx, Qy, Qz, bD, QA, fr, wg, wh, QB, QC int32
	var QD, wi, wj, aw, wk, ia, wl, QE, QF, QG, wm, wn, QH, QI, QJ, gO int32
	var fs, QK, QL, QM, QN, bE, QO, ft, wo, wp, QP, QQ, QR, wq, wr, ai int32
	var ws, gP, wt, QS, QT, QU, wu, wv, QV, QW, QX, ww, wx, QY, QZ, Q0 int32
	var gQ, fu, Q1, Q2, Q3, Q4, bF, Q5, fv, wy, wz, Q6, Q7, Q8, wA, wB int32
	var dO, wC, wD, Q9, Ra, Rb, wE, wF, wG, wH, wI, gR, fw, S, T, U int32
	var wJ, gS, gT, gU, wK, B, C, D, fx, bG, bH, bI, gV, wL, wM, N int32
	var O, P, Q, wN, gW, ib, gX, aW, ic, id, ie, ig, ih, wO, ak, ii int32
	var wP, wQ, wR, wS, wT, wU, ij, ik, il, im, in, io, ip, wV, ax, aI int32
	var wW, wX, wY, wZ, w0, w1, w2, w3, iq, al, ay, w4, w5, w6, l, n int32
	var o, w7, w8, w9, xa, gY, xb, xc, xd, gZ, cy, cz, cA, V, W, X int32
	var g0, aX, aY, aZ, xe, xf, xg, xh, ir, fy, fz, fA, fB, is, it, iu int32
	var iv, iw, xi, bJ, bK, bL, bM, xj, ix, iy, iz, iA, iB, iC, xk, r int32
	var s, xl, t, u, v, w, xm, xn, xo, xp, xq, xr, xs, xt, xu, xv int32
	var xw, xx, xy, xz, xA, xB, xC, xD, xE, xF, xG, xH, Y, Z, aa, ab int32
	var xI, cB, cC, cD, cE, cF, cG, xJ, xK, xL, xM, xN, xO, xP, iD, iE int32
	var iF, iG, iH, iI, iJ, iK, g1, g2, g3, g4, g5, g6, g7, g8, g9, xQ int32
	var xR, fC, fD, fE, fF, fG, fH, fI, fJ, iL, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, dZ, xS, xT, d0, d1, d2, d3, d4, d5, d6, d7, d8 int32
	var d9, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, xU, xV, fK, fL, fM int32
	var fN, fO, fP, fQ, fR, fS, ea, eb, ec, ed, ee, ef, eg, eh, ei, xW int32
	var xX, ej, ek, el, em, en, eo, ep, eq, bX, bY, bZ, b0, b1, b2, b3 int32
	var b4, xY, xZ, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, x0, x1, er, es, et, eu, ev, ew, b5, b6, b7, b8, b9, ca, x2 int32
	var x3, fT, fU, fV, fW, fX, cV, cW, cX, cY, cZ, x4, x5, fY, fZ, f0 int32
	var f1, ha, hb, hc, hd, x6, x7, x8, Rc, Rd, Re, iM, iN, x9, ya, yb int32
	var yc, yd, d, c, e, Rf, ye, Rg, Rh, iO, yf, he, Ri, yg, yh, Rj int32
	var Rk, Rl, Rm, a0, Rn, Ro, yi, iP, iQ int32
	var Rp, Rq, Rr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ys, CW, Dc, Dv, DD, Fx, He, IB, J3, LA, LU, Mk, MD, MT, Nc, Ns
	_, _, _, _, _, _, _, _, _, _, _, _, _ = NF, NV, N3, Oq, OE, OV, Pf, PL, P2, Qg, QA, QO, Q5
	f2 = 0
	yj = m.G0
	b = yj - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f2
	yk = m.G1
	iR = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[90])))
	if iR == f2 {
		goto dn
	}
	if iR == l0 {
		iP = b
		iQ = f2
		goto ax
	}
	yl = m.G1
	ym = m.G6
	yn = *(*int32)(unsafe.Add(a, uint32(ym)))
	m.Env.PyErr_SetString(m, yn, yl+101252)
	a = m.M
	iP = b
	iQ = -1
ax:
	m.G0 = iP + 272
	return iQ
dn:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	iS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iS {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iS + 1
do:
	iT = m.G1
	*(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[90]))) = l0
	f3 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[91]))) = f3
	hf = 0
	if f3 != 0 {
		goto dp
	}
	d = hf
	c = b
	e = 1
a:
	Rf = m.G1
	ye = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[90])))
	if ye == 0 {
		goto dq
	}
	Rg = m.G1
	Rh = *(*int32)(unsafe.Add(a, uint32(Rg)+uint32(_consts[91])))
	if d^1|base.B2i32(Rh == 0) != 0 {
		he = ye
		goto dr
	}
	iO = m.G1
	Fn7346(m, iO+18486, e, iO+1454)
	a = m.M
	yf = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[90])))
	if yf == 0 {
		a0 = c
		goto v
	}
	he = yf
dr:
	Ri = m.G1
	*(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[90]))) = 0
	yg = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < yg {
		a0 = c
		goto v
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = yh
	if yh != 0 {
		a0 = c
		goto v
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
	a0 = c
v:
	Rn = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(Rn)+uint32(_consts[90])))
	if Ro != 0 {
		goto ds
	}
	yi = -1
dt:
	iP = a0
	iQ = yi
	goto ax
dp:
	iU = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < iU {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = iU + 1
du:
	iV = m.G1
	iW = m.Env.PyImport_AddModuleRef(m, iV+14628)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[92]))) = iW
	if iW == 0 {
		d = hf
		c = b
		e = 1
		goto a
	}
	iX = m.G1
	iY = m.Env.PyImport_AddModuleRef(m, iX+50455)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[93]))) = iY
	if iY == 0 {
		d = hf
		c = b
		e = 1
		goto a
	}
	iZ = 0
	hg = m.G1
	yo = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[90])))
	yp = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[92])))
	yq = m.Env.PyObject_SetAttrString(m, yo, hg+79008, yp)
	a = m.M
	if !(iZ <= yq) {
		d = iZ
		c = b
		e = 1
		goto a
	}
	yr = m.G7
	hh = *(*int32)(unsafe.Add(a, uint32(yr)))
	if hh&-65536 == 51314688 {
		goto dv
	}
	i0 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(hh) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(hh)>>(uint(i0)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	hi = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hi + 18491
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hi + 43003
	i1 = b + 64
	ys = m.Env.PyOS_snprintf(m, i1, int32(200), hi+57353, b+i0)
	a = m.M
	i2 = 1
	hj = 0
	yt = m.Env.PyErr_WarnEx(m, hj, i1, i2)
	a = m.M
	if yt < hj {
		d = hj
		c = b
		e = i2
		goto a
	}
dv:
	i3 = 0
	yu = m.G1
	i4 = m.Env.PyTuple_New(m, i3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[94]))) = i4
	if i4 == 0 {
		d = i3
		c = b
		e = 1
		goto a
	}
	i5 = 0
	i6 = m.G1
	i7 = m.Env.PyBytes_FromStringAndSize(m, i6+104795, i5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[95]))) = i7
	if i7 == 0 {
		d = i5
		c = b
		e = 1
		goto a
	}
	i8 = 0
	i9 = m.G1
	ja = m.Env.PyUnicode_FromStringAndSize(m, i9+104795, i8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[96]))) = ja
	if ja == 0 {
		d = i8
		c = b
		e = 1
		goto a
	}
	hk = 0
	ac = m.Env.PyBytes_FromStringAndSize(m, hk, int32(5741))
	a = m.M
	if ac == hk {
		d = hk
		c = b
		e = 1
		goto a
	}
	ex = ac + 16
	jb = 0
	jc = jb
	hl = jb
dw:
	yv = m.G1
	yw = int32(*(*uint8)(unsafe.Add(a, uint32(yv+551648+hl))))
	c0 = jc
	f4 = yw | 65280
	cb = hl + 1
dx:
	if f4&1 == 0 {
		goto dy
	}
	yx = m.G1
	yy = int32(*(*uint8)(unsafe.Add(a, uint32(yx+551648+cb))))
	*(*uint8)(unsafe.Add(a, uint32(ex+c0))) = uint8(yy)
	jd = 1
	f6 = c0 + jd
	f7 = cb + jd
dz:
	if 5741 <= uint32(f6) {
		goto dA
	}
	if f4&512 == 0 {
		jc = f6
		hl = f7
		goto dw
	}
	c0 = f6
	f4 = int32(uint32(f4) >> 1)
	cb = f7
	goto dx
dA:
	if f7 != 3670 {
		goto dB
	}
	hq = 0
	hr = hq
	f8 = hq
	hs = hq
dC:
	yC = m.G1
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(yC+550496+f8))))
	jh = yD & 127
	ji = 0
	f9 = m.Env.PyUnicode_DecodeUTF8(m, ex+hr, jh, ji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f9
	if f9 == ji {
		ga = f9
		goto ay
	}
	if uint32(hs) < 32 {
		ga = f9
		goto ay
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	yE = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ga = yE
ay:
	if ga != 0 {
		goto dD
	}
	jj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jj {
		goto az
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jk
	if jk != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
az:
	yd = 1
dE:
	d = 0
	c = b
	e = yd
	goto a
dy:
	je = cb + 2
	yz = m.G1
	jf = yz + 551648 + cb
	jg = int32(*(*int8)(unsafe.Add(a, uint32(jf))))
	hm = jg & 255
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(jf+1))))
	if jg <= -1 {
		goto dF
	}
	hn = je
	f5 = ey
	ho = hm
aA:
	hp = f5 + 3
	if hp == 0 {
		goto dG
	}
	base.MemoryCopy(m, ex+c0, ex+(c0-(ho+f5))+-3, hp)
dG:
	f6 = hp + c0
	f7 = hn
	goto dz
dF:
	if !(base.I32_extend8_s(ey) < 0) {
		hn = je
		f5 = ey & 31
		ho = ey<<2&384 + hm
		goto aA
	}
	yA = m.G1
	yB = int32(*(*uint8)(unsafe.Add(a, uint32(yA+551648+cb+2))))
	hn = cb + 3
	f5 = yB
	ho = ey<<7&16256 + hm
	goto aA
aB:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	d = yb
	c = b
	e = yc
	goto a
dB:
	Rc = m.G1
	Rd = m.G6
	Re = *(*int32)(unsafe.Add(a, uint32(Rd)))
	m.Env.PyErr_SetString(m, Re, Rc+56996)
	a = m.M
	iM = 1
	iN = 0
	x9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < x9 {
		d = iN
		c = b
		e = iM
		goto a
	}
	ya = x9 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ya
	if ya != 0 {
		d = iN
		c = b
		e = iM
		goto a
	}
	yb = iN
	yc = iM
	goto aB
dH:
	ht = jl
	gb = -120
dI:
	jn = m.G1
	yG = int32(*(*uint16)(unsafe.Add(a, uint32(jn+551520+gb+120))))
	jo = yG & 511
	jp = m.Env.PyBytes_FromStringAndSize(m, ex+ht, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jn+861268+gb+1460))) = jp
	if jp != 0 {
		goto dJ
	}
	hu = 1
	hv = 0
	jq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jq {
		d = hv
		c = b
		e = hu
		goto a
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = jr
	if jr == 0 {
		yb = hv
		yc = hu
		goto aB
	}
	d = hv
	c = b
	e = hu
	goto a
dD:
	yF = m.G1
	*(*int32)(unsafe.Add(a, uint32(yF+861268+f8+320))) = ga
	jl = hr + jh
	jm = hs + 1
	if jm != 255 {
		hr = jl
		f8 = f8 + 4
		hs = jm
		goto dC
	}
	goto dH
dK:
	jt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jt {
		goto aC
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ju
	if ju != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aC:
	hw = 320
dL:
	jv = 1
	yH = m.G1
	yI = *(*int32)(unsafe.Add(a, uint32(yH+861268+hw)))
	yJ = m.Env.PyObject_Hash(m, yI)
	a = m.M
	if yJ == -1 {
		yd = jv
		goto dE
	}
	jw = hw + 4
	if jw != 1460 {
		hw = jw
		goto dL
	}
	cc = 0
	yK = m.G1
	jx = m.Env.PyLong_FromLong(m, cc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[97]))) = jx
	if jx == cc {
		d = cc
		c = b
		e = jv
		goto a
	}
	ez = 1
	yL = m.G1
	jy = m.Env.PyLong_FromLong(m, ez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[98]))) = jy
	if jy == 0 {
		d = cc
		c = b
		e = ez
		goto a
	}
	yM = m.G1
	jz = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[99]))) = jz
	if jz == 0 {
		d = cc
		c = b
		e = ez
		goto a
	}
	yN = m.G1
	jA = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yN)+uint32(_consts[100]))) = jA
	if jA == 0 {
		d = cc
		c = b
		e = ez
		goto a
	}
	yO = m.G1
	jB = m.Env.PyLong_FromLong(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[101]))) = jB
	if jB == 0 {
		d = cc
		c = b
		e = ez
		goto a
	}
	yP = m.Env.PyErr_Occurred(m)
	a = m.M
	if yP != 0 {
		goto f
	}
	yQ = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = yQ
	jC = 1
	eA = m.Env.PyTuple_Pack(m, jC, b)
	a = m.M
	if eA == 0 {
		goto dM
	}
	jD = m.G1
	jE = Fn7319(m, 0, jD+750720, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[102]))) = jE
	jF = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < jF {
		jH = jE
		goto dN
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = jG
	if jG != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
dO:
	yR = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[102])))
	jH = yS
dN:
	if jH != 0 {
		goto aD
	}
dM:
	yT = m.Env.PyErr_Occurred(m)
	a = m.M
	if yT == 0 {
		goto aD
	}
	d = jC
	c = b
	e = 1
	goto a
dJ:
	js = gb + 4
	if js != 0 {
		ht = ht + jo
		gb = js
		goto dI
	}
	goto dK
f:
	x8 = 1
	d = x8
	c = b
	e = x8
	goto a
aD:
	yU = m.Env.PyErr_Occurred(m)
	a = m.M
	if yU != 0 {
		goto f
	}
	hx = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[102])))
	jI = Fn7319(m, yV, hx+750808, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[103]))) = jI
	if jI != 0 {
		goto dP
	}
	yW = m.Env.PyErr_Occurred(m)
	a = m.M
	if yW != 0 {
		goto f
	}
dP:
	yX = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[104])))
	if yY == 0 {
		goto dQ
	}
	hy = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[90])))
	y0 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[105])))
	y1 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[106])))
	y2 = m.Env.PyObject_SetAttr(m, yZ, y0, y1)
	a = m.M
	if y2 < 0 {
		goto f
	}
dQ:
	hz = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if hz == 0 {
		goto f
	}
	y3 = m.G1
	y4 = m.Env.PyDict_GetItemString(m, hz, y3+18491)
	a = m.M
	if y4 != 0 {
		goto dR
	}
	jJ = m.G1
	y5 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[90])))
	y6 = m.Env.PyDict_SetItemString(m, hz, jJ+18491, y5)
	a = m.M
	if y6 < 0 {
		goto f
	}
dR:
	y7 = Fn7320(m)
	a = m.M
	if y7 < 0 {
		goto f
	}
	y8 = Fn7321(m)
	a = m.M
	if y8 < 0 {
		goto f
	}
	y9 = Fn7322(m)
	a = m.M
	if y9 < 0 {
		goto f
	}
	za = Fn7323(m)
	a = m.M
	if za < 0 {
		goto f
	}
	zb = Fn7324(m)
	a = m.M
	if zb < 0 {
		goto f
	}
	zc = Fn7325(m)
	a = m.M
	if zc < 0 {
		goto f
	}
	zd = Fn7326(m)
	a = m.M
	if zd < 0 {
		goto f
	}
	ze = Fn7327(m)
	a = m.M
	if ze < 0 {
		goto f
	}
	zf = Fn7328(m)
	a = m.M
	if zf < 0 {
		goto f
	}
	zg = Fn7329(m)
	a = m.M
	if zg < 0 {
		goto f
	}
	hA = 0
	zh = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[107])))
	cd = Fn7330(m, zi, hA, hA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cd
	g = 1
	if cd == 0 {
		d = g
		c = b
		e = 34
		goto a
	}
	jK = m.G1
	zj = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[91])))
	zk = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[107])))
	zl = m.Env.PyDict_SetItem(m, zj, zk, cd)
	a = m.M
	if 0 <= zl {
		goto dS
	}
	Y = 34
	Z = cd
	aa = hA
	ab = 0
j:
	xI = 0
	cB = Y
	cC = Z
	cD = xI
	cE = aa
	cF = ab
	cG = xI
z:
	xJ = cB
	xK = cC
	xL = 0
	xM = cD
	xN = cE
	xO = cF
	xP = cG
dT:
	iD = xJ
	iE = xK
	iF = xL
	iG = xM
	iH = xN
	iI = xO
	iJ = xP
	iK = 0
aE:
	g1 = iD
	g2 = iE
	g3 = iF
	g4 = 0
	g5 = iG
	g6 = iH
	g7 = iI
	g8 = iJ
	g9 = iK
dU:
	xQ = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < xQ {
		fC = g1
		fD = g3
		fE = g4
		fF = g5
		fG = g6
		fH = g7
		fI = g8
		fJ = g9
		goto R
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = xR
	if xR != 0 {
		fC = g1
		fD = g3
		fE = g4
		fF = g5
		fG = g6
		fH = g7
		fI = g8
		fJ = g9
		goto R
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
	fC = g1
	fD = g3
	fE = g4
	fF = g5
	fG = g6
	fH = g7
	fI = g8
	fJ = g9
R:
	iL = 0
	if fE == iL {
		d0 = g
		d1 = b
		d2 = fC
		d3 = fD
		d4 = fF
		d5 = fG
		d6 = fH
		d7 = fI
		d8 = fJ
		d9 = iL
		goto H
	}
	dP = g
	dQ = b
	dR = fC
	dS = fD
	dT = fE
	dU = fF
	dV = fG
	dW = fH
	dX = fI
	dY = fJ
	dZ = iL
S:
	xS = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < xS {
		d0 = dP
		d1 = dQ
		d2 = dR
		d3 = dS
		d4 = dU
		d5 = dV
		d6 = dW
		d7 = dX
		d8 = dY
		d9 = dZ
		goto H
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = xT
	if xT != 0 {
		d0 = dP
		d1 = dQ
		d2 = dR
		d3 = dS
		d4 = dU
		d5 = dV
		d6 = dW
		d7 = dX
		d8 = dY
		d9 = dZ
		goto H
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
	d0 = dP
	d1 = dQ
	d2 = dR
	d3 = dS
	d4 = dU
	d5 = dV
	d6 = dW
	d7 = dX
	d8 = dY
	d9 = dZ
H:
	if d8 == 0 {
		fK = d0
		fL = d1
		fM = d2
		fN = d3
		fO = d4
		fP = d5
		fQ = d6
		fR = d7
		fS = d9
		goto T
	}
	bN = d0
	bO = d1
	bP = d2
	bQ = d3
	bR = d4
	bS = d5
	bT = d6
	bU = d7
	bV = d8
	bW = d9
A:
	xU = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < xU {
		fK = bN
		fL = bO
		fM = bP
		fN = bQ
		fO = bR
		fP = bS
		fQ = bT
		fR = bU
		fS = bW
		goto T
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = xV
	if xV != 0 {
		fK = bN
		fL = bO
		fM = bP
		fN = bQ
		fO = bR
		fP = bS
		fQ = bT
		fR = bU
		fS = bW
		goto T
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	fK = bN
	fL = bO
	fM = bP
	fN = bQ
	fO = bR
	fP = bS
	fQ = bT
	fR = bU
	fS = bW
T:
	if fN == 0 {
		ej = fK
		ek = fL
		el = fM
		em = fO
		en = fP
		eo = fQ
		ep = fR
		eq = fS
		goto I
	}
	ea = fK
	eb = fL
	ec = fM
	ed = fN
	ee = fO
	ef = fP
	eg = fQ
	eh = fR
	ei = fS
U:
	xW = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < xW {
		ej = ea
		ek = eb
		el = ec
		em = ee
		en = ef
		eo = eg
		ep = eh
		eq = ei
		goto I
	}
	xX = xW + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = xX
	if xX != 0 {
		ej = ea
		ek = eb
		el = ec
		em = ee
		en = ef
		eo = eg
		ep = eh
		eq = ei
		goto I
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
	ej = ea
	ek = eb
	el = ec
	em = ee
	en = ef
	eo = eg
	ep = eh
	eq = ei
I:
	if eq == 0 {
		cH = ej
		cI = ek
		cJ = el
		cK = em
		cL = en
		cM = eo
		cN = ep
		goto B
	}
	bX = ej
	bY = ek
	bZ = el
	b0 = em
	b1 = en
	b2 = eo
	b3 = ep
	b4 = eq
C:
	xY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < xY {
		cH = bX
		cI = bY
		cJ = bZ
		cK = b0
		cL = b1
		cM = b2
		cN = b3
		goto B
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = xZ
	if xZ != 0 {
		cH = bX
		cI = bY
		cJ = bZ
		cK = b0
		cL = b1
		cM = b2
		cN = b3
		goto B
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	cH = bX
	cI = bY
	cJ = bZ
	cK = b0
	cL = b1
	cM = b2
	cN = b3
B:
	if cK == 0 {
		er = cH
		es = cI
		et = cJ
		eu = cL
		ev = cM
		ew = cN
		goto J
	}
	cO = cH
	cP = cI
	cQ = cJ
	cR = cK
	cS = cL
	cT = cM
	cU = cN
K:
	x0 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < x0 {
		er = cO
		es = cP
		et = cQ
		eu = cS
		ev = cT
		ew = cU
		goto J
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = x1
	if x1 != 0 {
		er = cO
		es = cP
		et = cQ
		eu = cS
		ev = cT
		ew = cU
		goto J
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
	er = cO
	es = cP
	et = cQ
	eu = cS
	ev = cT
	ew = cU
J:
	if ew == 0 {
		fT = er
		fU = es
		fV = et
		fW = eu
		fX = ev
		goto V
	}
	b5 = er
	b6 = es
	b7 = et
	b8 = eu
	b9 = ev
	ca = ew
D:
	x2 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < x2 {
		fT = b5
		fU = b6
		fV = b7
		fW = b8
		fX = b9
		goto V
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = x3
	if x3 != 0 {
		fT = b5
		fU = b6
		fV = b7
		fW = b8
		fX = b9
		goto V
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	fT = b5
	fU = b6
	fV = b7
	fW = b8
	fX = b9
V:
	if fX == 0 {
		fY = fT
		fZ = fU
		f0 = fV
		f1 = fW
		goto W
	}
	cV = fT
	cW = fU
	cX = fV
	cY = fW
	cZ = fX
L:
	x4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < x4 {
		fY = cV
		fZ = cW
		f0 = cX
		f1 = cY
		goto W
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = x5
	if x5 != 0 {
		fY = cV
		fZ = cW
		f0 = cX
		f1 = cY
		goto W
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
	fY = cV
	fZ = cW
	f0 = cX
	f1 = cY
W:
	if f1 == 0 {
		d = fY
		c = fZ
		e = f0
		goto a
	}
	ha = fY
	hb = fZ
	hc = f0
	hd = f1
dV:
	x6 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < x6 {
		d = ha
		c = hb
		e = hc
		goto a
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = x7
	if x7 != 0 {
		d = ha
		c = hb
		e = hc
		goto a
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
	d = ha
	c = hb
	e = hc
	goto a
dS:
	jL = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jL {
		goto aF
	}
	jM = jL + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = jM
	if jM != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aF:
	hB = 0
	zm = m.G1
	zn = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[108])))
	ce = Fn7330(m, zn, hB, hB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ce
	if ce == 0 {
		d = g
		c = b
		e = 35
		goto a
	}
	jN = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[91])))
	zp = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[108])))
	zq = m.Env.PyDict_SetItem(m, zo, zp, ce)
	a = m.M
	if !(0 <= zq) {
		Y = 35
		Z = ce
		aa = hB
		ab = 0
		goto j
	}
	jO = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < jO {
		goto aG
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = jP
	if jP != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aG:
	gc = 0
	zr = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[109])))
	cf = Fn7330(m, zs, gc, gc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cf
	if cf == 0 {
		d = g
		c = b
		e = 36
		goto a
	}
	jQ = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[91])))
	zu = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[109])))
	zv = m.Env.PyDict_SetItem(m, zt, zu, cf)
	a = m.M
	if !(0 <= zv) {
		Y = 36
		Z = cf
		aa = gc
		ab = 0
		goto j
	}
	jR = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < jR {
		goto aH
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = jS
	if jS != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aH:
	jT = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zw
	zx = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[111])))
	a1 = Fn7330(m, zx, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	if a1 == 0 {
		d = 1
		c = b
		e = 37
		goto a
	}
	jU = 37
	zy = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[110])))
	c1 = Fn7331(m, a1, jV)
	a = m.M
	if c1 == 0 {
		xF = jU
		xG = a1
		xH = gc
		goto aI
	}
	jW = 0
	zz = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[91])))
	zB = m.Env.PyDict_SetItem(m, zA, jV, c1)
	a = m.M
	if zB < jW {
		t = jU
		u = a1
		v = c1
		w = jW
		goto b
	}
	jX = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < jX {
		goto aJ
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = jY
	if jY != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
aJ:
	jZ = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jZ {
		goto aK
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = j0
	if j0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aK:
	j1 = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zC
	zD = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[113])))
	a2 = Fn7330(m, zD, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a2
	if a2 != 0 {
		goto dW
	}
	d = 1
	c = b
	e = 38
	goto a
aI:
	Y = xF
	Z = xG
	aa = xH
	ab = 0
	goto j
aL:
	xE = 0
	g1 = xx
	g2 = xy
	g3 = xE
	g4 = xz
	g5 = xA
	g6 = xB
	g7 = xC
	g8 = xD
	g9 = xE
	goto dU
aM:
	xx = xr
	xy = xs
	xz = xt
	xA = 0
	xB = xu
	xC = xv
	xD = xw
	goto aL
aN:
	xr = xm
	xs = xn
	xt = xo
	xu = xp
	xv = xq
	xw = 0
	goto aM
b:
	xm = t
	xn = u
	xo = v
	xp = 0
	xq = w
	goto aN
dW:
	j2 = 38
	zE = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[112])))
	c2 = Fn7331(m, a2, j3)
	a = m.M
	if c2 == 0 {
		r = j2
		s = a2
		goto c
	}
	j4 = 0
	zF = m.G1
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+uint32(_consts[91])))
	zH = m.Env.PyDict_SetItem(m, zG, j3, c2)
	a = m.M
	if zH < j4 {
		t = j2
		u = a2
		v = c2
		w = j4
		goto b
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < j5 {
		goto aO
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = j6
	if j6 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
aO:
	j7 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < j7 {
		goto aP
	}
	j8 = j7 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = j8
	if j8 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aP:
	c3 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn7332(m, c3, b+60, b+56, b+52)
	a = m.M
	j9 = m.G1
	zI = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zI
	hC = 0
	zJ = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[113])))
	c4 = Fn7330(m, zJ, b+64, 1)
	a = m.M
	if c4 == hC {
		hD = hC
		goto aQ
	}
	zK = m.G1
	ka = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[114])))
	c5 = Fn7331(m, c4, ka)
	a = m.M
	if c5 == 0 {
		hD = hC
		goto aQ
	}
	zL = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[91])))
	zN = m.Env.PyDict_SetItem(m, zM, ka, c5)
	a = m.M
	if 0 <= zN {
		goto dX
	}
	hD = c5
aQ:
	Fn7317(m, c4)
	a = m.M
	Fn7317(m, hD)
	a = m.M
	zO = m.G3
	zP = *(*int32)(unsafe.Add(a, uint32(zO)))
	zQ = Fn7333(m, c3, zP)
	a = m.M
	if zQ == 0 {
		goto dY
	}
	gd = *(*int32)(unsafe.Add(a, uint32(c3)+88))
	kb = 0
	*(*int32)(unsafe.Add(a, uint32(c3)+88)) = kb
	if gd == kb {
		goto X
	}
	kc = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < kc {
		goto X
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = kd
	if kd != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
X:
	zR = *(*int32)(unsafe.Add(a, uint32(b)+60))
	zS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn7334(m, c3, zR, zS, zT)
	a = m.M
dZ:
	am = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zX
	zY = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zY
	zZ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = zZ
	z0 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z0
	z1 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z1
	z2 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z2
	z3 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z3
	Rp = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = Rp
	z4 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z4
	z5 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z5
	z6 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[125])))
	cg = Fn7330(m, z6, b+64, 11)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg
	if cg != 0 {
		goto d0
	}
	d = 1
	c = b
	e = 46
	goto a
c:
	xl = 0
	Y = r
	Z = s
	aa = xl
	ab = xl
	goto j
aR:
	lS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < lS {
		goto aS
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = lT
	if lT != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
aS:
	if lR == 0 {
		goto M
	}
	lU = m.G1
	BB = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = BB
	BC = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[127])))
	ba = Fn7330(m, BC, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ba
	if ba != 0 {
		goto d1
	}
	d = 1
	c = b
	e = 59
	goto a
aT:
	lQ = 0
	xm = 46
	xn = cg
	xo = c6
	xp = lQ
	xq = lQ
	goto aN
dY:
	By = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Bz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn7334(m, c3, By, Bz, BA)
	a = m.M
	d = 1
	c = b
	e = 41
	goto a
dX:
	ke = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ke {
		goto aU
	}
	kf = ke + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = kf
	if kf != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
aU:
	kg = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < kg {
		goto aV
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = kh
	if kh != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aV:
	zU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn7317(m, zU)
	a = m.M
	ki = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ki
	zV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn7317(m, zV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ki
	zW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn7317(m, zW)
	a = m.M
	goto dZ
d0:
	az = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z7
	z8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z8
	z9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z9
	Aa = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Aa
	Ab = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ab
	Ac = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Ac
	Ad = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Ad
	Rq = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = Rq
	Ae = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Ae
	Af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Af
	hE = 0
d2:
	kj = *(*int32)(unsafe.Add(a, uint32(b+64+hE)))
	c6 = Fn7331(m, cg, kj)
	a = m.M
	if c6 == 0 {
		goto aT
	}
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[91])))
	Ai = m.Env.PyDict_SetItem(m, Ah, kj, c6)
	a = m.M
	if Ai < 0 {
		goto aT
	}
	kk = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kk {
		goto aW
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = kl
	if kl != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
aW:
	km = hE + 4
	if km != 44 {
		hE = km
		goto d2
	}
	kn = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kn {
		goto aX
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = ko
	if ko != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aX:
	kp = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Aj
	Ak = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[129])))
	a3 = Fn7330(m, Ak, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	if a3 == 0 {
		d = 1
		c = b
		e = 48
		goto a
	}
	kq = 48
	Al = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[128])))
	c7 = Fn7331(m, a3, kr)
	a = m.M
	if c7 == 0 {
		r = kq
		s = a3
		goto c
	}
	ks = 0
	Am = m.G1
	An = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[91])))
	Ao = m.Env.PyDict_SetItem(m, An, kr, c7)
	a = m.M
	if Ao < ks {
		t = kq
		u = a3
		v = c7
		w = ks
		goto b
	}
	kt = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < kt {
		goto aY
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = ku
	if ku != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
aY:
	kv = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < kv {
		goto aZ
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = kw
	if kw != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
aZ:
	kx = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ap
	Aq = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[131])))
	a4 = Fn7330(m, Aq, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	if a4 == 0 {
		d = 1
		c = b
		e = 50
		goto a
	}
	ky = 50
	Ar = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[130])))
	c8 = Fn7331(m, a4, kz)
	a = m.M
	if c8 == 0 {
		r = ky
		s = a4
		goto c
	}
	kA = 0
	As = m.G1
	At = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[91])))
	Au = m.Env.PyDict_SetItem(m, At, kz, c8)
	a = m.M
	if Au < kA {
		t = ky
		u = a4
		v = c8
		w = kA
		goto b
	}
	kB = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kB {
		goto a0
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = kC
	if kC != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
a0:
	kD = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < kD {
		goto a1
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = kE
	if kE != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a1:
	eB = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Av
	Aw = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Aw
	Ax = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ax
	Ay = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Ay
	Az = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[136])))
	I = Fn7330(m, Az, b+64, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	if I == 0 {
		d = 1
		c = b
		e = 51
		goto a
	}
	ge = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[135])))
	kG = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[134])))
	kH = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[133])))
	a5 = 51
	kI = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[132])))
	c9 = Fn7331(m, I, kI)
	a = m.M
	if c9 == 0 {
		r = a5
		s = I
		goto c
	}
	kJ = 0
	AA = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[91])))
	AC = m.Env.PyDict_SetItem(m, AB, kI, c9)
	a = m.M
	if AC < kJ {
		t = a5
		u = I
		v = c9
		w = kJ
		goto b
	}
	kK = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < kK {
		goto a2
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = kL
	if kL != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
a2:
	da = Fn7331(m, I, kH)
	a = m.M
	if da == 0 {
		r = a5
		s = I
		goto c
	}
	kM = 0
	AD = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[91])))
	AF = m.Env.PyDict_SetItem(m, AE, kH, da)
	a = m.M
	if AF < kM {
		t = a5
		u = I
		v = da
		w = kM
		goto b
	}
	kN = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < kN {
		goto a3
	}
	kO = kN + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = kO
	if kO != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
a3:
	db = Fn7331(m, I, kG)
	a = m.M
	if db == 0 {
		r = a5
		s = I
		goto c
	}
	kP = 0
	AG = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[91])))
	AI = m.Env.PyDict_SetItem(m, AH, kG, db)
	a = m.M
	if AI < kP {
		t = a5
		u = I
		v = db
		w = kP
		goto b
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < kQ {
		goto a4
	}
	kR = kQ + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = kR
	if kR != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
a4:
	dc = Fn7331(m, I, kF)
	a = m.M
	if dc == 0 {
		r = a5
		s = I
		goto c
	}
	kS = 0
	AJ = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[91])))
	AL = m.Env.PyDict_SetItem(m, AK, kF, dc)
	a = m.M
	if AL < kS {
		t = a5
		u = I
		v = dc
		w = kS
		goto b
	}
	kT = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < kT {
		goto a5
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = kU
	if kU != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
a5:
	kV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < kV {
		goto a6
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = kW
	if kW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a6:
	kX = m.G1
	AM = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = AM
	AN = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[138])))
	a6 = Fn7330(m, AN, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	if a6 == 0 {
		d = 1
		c = b
		e = 52
		goto a
	}
	kY = 52
	AO = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[137])))
	dd = Fn7331(m, a6, kZ)
	a = m.M
	if dd == 0 {
		r = kY
		s = a6
		goto c
	}
	k0 = 0
	AP = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[91])))
	AR = m.Env.PyDict_SetItem(m, AQ, kZ, dd)
	a = m.M
	if AR < k0 {
		t = kY
		u = a6
		v = dd
		w = k0
		goto b
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < k1 {
		goto a7
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = k2
	if k2 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
a7:
	k3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < k3 {
		goto a8
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = k4
	if k4 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
a8:
	k5 = m.G1
	AS = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = AS
	AT = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[140])))
	a7 = Fn7330(m, AT, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	if a7 == 0 {
		d = 1
		c = b
		e = 53
		goto a
	}
	k6 = 53
	AU = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[139])))
	de = Fn7331(m, a7, k7)
	a = m.M
	if de == 0 {
		r = k6
		s = a7
		goto c
	}
	k8 = 0
	AV = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[91])))
	AX = m.Env.PyDict_SetItem(m, AW, k7, de)
	a = m.M
	if AX < k8 {
		t = k6
		u = a7
		v = de
		w = k8
		goto b
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < k9 {
		goto a9
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = la
	if la != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
a9:
	lb = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < lb {
		goto ba
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = lc
	if lc != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ba:
	gf = m.G1
	Rr = *(*int64)(unsafe.Add(a, uint32(gf)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Rr
	AY = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = AY
	AZ = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = AZ
	A0 = *(*int32)(unsafe.Add(a, uint32(gf)+uint32(_consts[144])))
	J = Fn7330(m, A0, b+64, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	if J == 0 {
		d = 1
		c = b
		e = 54
		goto a
	}
	gg = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[143])))
	le = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[142])))
	lf = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[145])))
	a8 = 54
	lg = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[141])))
	df = Fn7331(m, J, lg)
	a = m.M
	if df == 0 {
		r = a8
		s = J
		goto c
	}
	lh = 0
	A1 = m.G1
	A2 = *(*int32)(unsafe.Add(a, uint32(A1)+uint32(_consts[91])))
	A3 = m.Env.PyDict_SetItem(m, A2, lg, df)
	a = m.M
	if A3 < lh {
		t = a8
		u = J
		v = df
		w = lh
		goto b
	}
	li = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < li {
		goto bb
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = lj
	if lj != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bb:
	dg = Fn7331(m, J, lf)
	a = m.M
	if dg == 0 {
		r = a8
		s = J
		goto c
	}
	lk = 0
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[91])))
	A6 = m.Env.PyDict_SetItem(m, A5, lf, dg)
	a = m.M
	if A6 < lk {
		t = a8
		u = J
		v = dg
		w = lk
		goto b
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < ll {
		goto bc
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = lm
	if lm != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bc:
	dh = Fn7331(m, J, le)
	a = m.M
	if dh == 0 {
		r = a8
		s = J
		goto c
	}
	ln = 0
	A7 = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[91])))
	A9 = m.Env.PyDict_SetItem(m, A8, le, dh)
	a = m.M
	if A9 < ln {
		t = a8
		u = J
		v = dh
		w = ln
		goto b
	}
	lo = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < lo {
		goto bd
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = lp
	if lp != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bd:
	di = Fn7331(m, J, ld)
	a = m.M
	if di == 0 {
		r = a8
		s = J
		goto c
	}
	lq = 0
	Ba = m.G1
	Bb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[91])))
	Bc = m.Env.PyDict_SetItem(m, Bb, ld, di)
	a = m.M
	if Bc < lq {
		t = a8
		u = J
		v = di
		w = lq
		goto b
	}
	lr = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < lr {
		goto be
	}
	ls = lr + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = ls
	if ls != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
be:
	lt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < lt {
		goto bf
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = lu
	if lu != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bf:
	hF = m.G1
	Bd = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Bd
	Be = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Be
	Bf = *(*int32)(unsafe.Add(a, uint32(hF)+uint32(_consts[127])))
	an = Fn7330(m, Bf, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	if an == 0 {
		d = 1
		c = b
		e = 55
		goto a
	}
	lv = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[147])))
	gh = 55
	lx = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[146])))
	dj = Fn7331(m, an, lx)
	a = m.M
	if dj == 0 {
		r = gh
		s = an
		goto c
	}
	ly = 0
	Bg = m.G1
	Bh = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[91])))
	Bi = m.Env.PyDict_SetItem(m, Bh, lx, dj)
	a = m.M
	if Bi < ly {
		t = gh
		u = an
		v = dj
		w = ly
		goto b
	}
	lz = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < lz {
		goto bg
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = lA
	if lA != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bg:
	dk = Fn7331(m, an, lw)
	a = m.M
	if dk == 0 {
		r = gh
		s = an
		goto c
	}
	lB = 0
	Bj = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[91])))
	Bl = m.Env.PyDict_SetItem(m, Bk, lw, dk)
	a = m.M
	if Bl < lB {
		t = gh
		u = an
		v = dk
		w = lB
		goto b
	}
	lC = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lC {
		goto bh
	}
	lD = lC + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = lD
	if lD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bh:
	lE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < lE {
		goto bi
	}
	lF = lE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = lF
	if lF != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bi:
	lG = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Bm
	Bn = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[149])))
	a9 = Fn7330(m, Bn, b+64, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	if a9 == 0 {
		d = 1
		c = b
		e = 56
		goto a
	}
	lH = 56
	Bo = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[148])))
	dl = Fn7331(m, a9, lI)
	a = m.M
	if dl == 0 {
		r = lH
		s = a9
		goto c
	}
	lJ = 0
	Bp = m.G1
	Bq = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[91])))
	Br = m.Env.PyDict_SetItem(m, Bq, lI, dl)
	a = m.M
	if Br < lJ {
		t = lH
		u = a9
		v = dl
		w = lJ
		goto b
	}
	lK = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < lK {
		goto bj
	}
	lL = lK + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = lL
	if lL != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bj:
	lM = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < lM {
		goto bk
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = lN
	if lN != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
bk:
	Bs = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[115])))
	aA = Fn7335(m, Bt)
	a = m.M
	if aA == 0 {
		d = 1
		c = b
		e = 58
		goto a
	}
	Bu = m.G12
	if aA == Bu {
		goto bl
	}
	Bv = m.G11
	if aA == Bv {
		goto bl
	}
	Bw = m.G5
	if aA != Bw {
		goto d3
	}
bl:
	Bx = m.G12
	lR = base.B2i32(aA == Bx)
	goto aR
d3:
	lO = 0
	lP = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	if lO <= lP {
		lR = lP
		goto aR
	}
	Y = 58
	Z = aA
	aa = lO
	ab = 0
	goto j
Y:
	xk = 0
	iD = ix
	iE = iy
	iF = xk
	iG = xk
	iH = iz
	iI = iA
	iJ = iB
	iK = iC
	goto aE
w:
	xj = 0
	ix = bJ
	iy = bK
	iz = bL
	iA = xj
	iB = xj
	iC = bM
	goto Y
Z:
	xi = 0
	xJ = is
	xK = it
	xL = iu
	xM = xi
	xN = iv
	xO = iw
	xP = xi
	goto dT
E:
	is = fy
	it = fz
	iu = fA
	iv = fB
	iw = 0
	goto Z
bm:
	ir = 0
	ea = g
	eb = b
	ec = xe
	ed = xf
	ee = xg
	ef = ir
	eg = ir
	eh = ir
	ei = xh
	goto U
t:
	xe = aX
	xf = aY
	xg = 0
	xh = aZ
	goto bm
h:
	g0 = 0
	bN = g
	bO = b
	bP = V
	bQ = h
	bR = g0
	bS = g0
	bT = g0
	bU = g0
	bV = W
	bW = X
	goto A
y:
	is = cy
	it = cz
	iu = h
	iv = 0
	iw = cA
	goto Z
bn:
	gZ = 0
	bN = g
	bO = b
	bP = xb
	bQ = h
	bR = gZ
	bS = xc
	bT = gZ
	bU = gZ
	bV = xd
	bW = gZ
	goto A
M:
	eJ = m.G1
	DH = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = DH
	DI = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = DI
	DJ = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = DJ
	DK = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = DK
	DL = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = DL
	du = Fn7342(m, b+64, 5)
	a = m.M
	if du != 0 {
		goto d4
	}
	d = 1
	c = b
	e = 92
	goto a
d1:
	lV = 59
	BD = m.G1
	lW = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[126])))
	dm = Fn7331(m, ba, lW)
	a = m.M
	if dm == 0 {
		r = lV
		s = ba
		goto c
	}
	lX = 0
	BE = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[91])))
	BG = m.Env.PyDict_SetItem(m, BF, lW, dm)
	a = m.M
	if BG < lX {
		t = lV
		u = ba
		v = dm
		w = lX
		goto b
	}
	lY = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < lY {
		goto bo
	}
	lZ = lY + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = lZ
	if lZ != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bo:
	l1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < l1 {
		goto bp
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = l2
	if l2 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
bp:
	hG = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = BH
	BI = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = BI
	BJ = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[157])))
	ao = Fn7330(m, BJ, b+64, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	if ao == 0 {
		d = 1
		c = b
		e = 60
		goto a
	}
	l3 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[156])))
	gi = 60
	l5 = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[155])))
	dn = Fn7331(m, ao, l5)
	a = m.M
	if dn == 0 {
		r = gi
		s = ao
		goto c
	}
	l6 = 0
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[91])))
	BM = m.Env.PyDict_SetItem(m, BL, l5, dn)
	a = m.M
	if BM < l6 {
		t = gi
		u = ao
		v = dn
		w = l6
		goto b
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < l7 {
		goto bq
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = l8
	if l8 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
bq:
	do = Fn7331(m, ao, l4)
	a = m.M
	if do == 0 {
		r = gi
		s = ao
		goto c
	}
	l9 = 0
	BN = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[91])))
	BP = m.Env.PyDict_SetItem(m, BO, l4, do)
	a = m.M
	if BP < l9 {
		t = gi
		u = ao
		v = do
		w = l9
		goto b
	}
	ma = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < ma {
		goto br
	}
	mb = ma + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = mb
	if mb != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
br:
	mc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < mc {
		goto bs
	}
	md = mc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = md
	if md != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bs:
	BQ = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[158])))
	dp = Fn7335(m, BR)
	a = m.M
	if dp == 0 {
		d = 1
		c = b
		e = 62
		goto a
	}
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hH
	hI = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = BS
	BT = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = BT
	ch = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[161])))
	if ch == hH {
		mj = dp
		goto d5
	}
	me = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < me {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = me + 1
d6:
	dq = m.Env.PyObject_Vectorcall(m, dp, b+68, int32(-2147483647), ch)
	a = m.M
	mf = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < mf {
		goto bt
	}
	mg = mf + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = mg
	if mg != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bt:
	mh = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < mh {
		goto bu
	}
	mi = mh + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = mi
	if mi != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bu:
	if dq != 0 {
		goto d7
	}
	mj = 0
d5:
	eC = 0
	d0 = g
	d1 = b
	d2 = 62
	d3 = hH
	d4 = eC
	d5 = eC
	d6 = eC
	d7 = eC
	d8 = mj
	d9 = eC
	goto H
d7:
	dr = 0
	mk = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[91])))
	BV = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[159])))
	BW = m.Env.PyDict_SetItem(m, BU, BV, dq)
	a = m.M
	if !(dr <= BW) {
		Y = 62
		Z = dq
		aa = dr
		ab = 0
		goto j
	}
	ml = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ml {
		goto bv
	}
	mm = ml + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = mm
	if mm != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bv:
	BX = m.G1
	BY = *(*int32)(unsafe.Add(a, uint32(BX)+uint32(_consts[123])))
	aJ = Fn7335(m, BY)
	a = m.M
	if aJ == 0 {
		d = 1
		c = b
		e = 64
		goto a
	}
	gj = 64
	BZ = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[122])))
	bb = Fn7335(m, B0)
	a = m.M
	if bb == 0 {
		xF = gj
		xG = aJ
		xH = dr
		goto aI
	}
	mn = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	B1 = m.G10
	B2 = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[160])))
	if mn == B1 {
		goto d8
	}
	B3 = m.G38
	if mn != B3 {
		goto d9
	}
d8:
	B4 = Fn7336(m, bb, mo)
	a = m.M
	ci = B4
ea:
	if ci == 0 {
		bJ = gj
		bK = aJ
		bL = dr
		bM = bb
		goto w
	}
	mp = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < mp {
		goto bw
	}
	mq = mp + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = mq
	if mq != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ci
	B6 = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B7
	ds = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if ds == 0 {
		fy = gj
		fz = aJ
		fA = ci
		fB = dr
		goto E
	}
	mr = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < mr {
		goto bx
	}
	ms = mr + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ms
	if ms != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bx:
	dt = Fn7337(m, aJ, ds)
	a = m.M
	if dt == 0 {
		bJ = gj
		bK = aJ
		bL = dr
		bM = ds
		goto w
	}
	mt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mt {
		goto by
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mu
	if mu != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
by:
	mv = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < mv {
		goto bz
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = mw
	if mw != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bz:
	hJ = 0
	mx = m.G1
	B8 = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[91])))
	B9 = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[163])))
	Ca = m.Env.PyDict_SetItem(m, B8, B9, dt)
	a = m.M
	if hJ <= Ca {
		goto eb
	}
	aX = 64
	aY = dt
	aZ = hJ
	goto t
d9:
	B5 = m.Env.PyObject_GetItem(m, bb, mo)
	a = m.M
	ci = B5
	goto ea
eb:
	my = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < my {
		goto bA
	}
	mz = my + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = mz
	if mz != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
bA:
	mA = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[160])))
	Cc = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[164])))
	h = Fn7338(m, Cb, Cc)
	a = m.M
	if h == 0 {
		d = 1
		c = b
		e = 66
		goto a
	}
	i = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if i == 0 {
		aX = 66
		aY = h
		aZ = hJ
		goto t
	}
	mB = 0
	aB = 66
	mC = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[165])))
	Ce = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[166])))
	Cf = m.Env.PyDict_SetItem(m, i, Cd, Ce)
	a = m.M
	if Cf < mB {
		V = aB
		W = i
		X = mB
		goto h
	}
	mD = 0
	mE = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[167])))
	Ch = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[168])))
	Ci = m.Env.PyDict_SetItem(m, i, Cg, Ch)
	a = m.M
	if Ci < mD {
		V = aB
		W = i
		X = mD
		goto h
	}
	mF = 0
	mG = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[169])))
	Ck = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[170])))
	Cl = m.Env.PyDict_SetItem(m, i, Cj, Ck)
	a = m.M
	if Cl < mF {
		V = aB
		W = i
		X = mF
		goto h
	}
	mH = 0
	mI = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[171])))
	Cn = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[172])))
	Co = m.Env.PyDict_SetItem(m, i, Cm, Cn)
	a = m.M
	if Co < mH {
		V = aB
		W = i
		X = mH
		goto h
	}
	mJ = 0
	mK = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[173])))
	Cq = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[170])))
	Cr = m.Env.PyDict_SetItem(m, i, Cp, Cq)
	a = m.M
	if Cr < mJ {
		V = aB
		W = i
		X = mJ
		goto h
	}
	mL = 0
	mM = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[174])))
	Ct = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[172])))
	Cu = m.Env.PyDict_SetItem(m, i, Cs, Ct)
	a = m.M
	if Cu < mL {
		V = aB
		W = i
		X = mL
		goto h
	}
	mN = 0
	mO = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[175])))
	Cw = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[176])))
	Cx = m.Env.PyDict_SetItem(m, i, Cv, Cw)
	a = m.M
	if Cx < mN {
		V = aB
		W = i
		X = mN
		goto h
	}
	mP = 0
	mQ = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[177])))
	Cz = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[178])))
	CA = m.Env.PyDict_SetItem(m, i, Cy, Cz)
	a = m.M
	if CA < mP {
		V = aB
		W = i
		X = mP
		goto h
	}
	mR = 0
	mS = m.G1
	CB = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[179])))
	CC = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[172])))
	CD = m.Env.PyDict_SetItem(m, i, CB, CC)
	a = m.M
	if CD < mR {
		V = aB
		W = i
		X = mR
		goto h
	}
	CE = *(*int32)(unsafe.Add(a, uint32(h)+4))
	CF = m.G10
	CG = m.G1
	mT = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[180])))
	if CE != CF {
		goto ec
	}
	CH = m.Env.PyDict_SetItem(m, h, mT, i)
	a = m.M
	mU = CH
ed:
	mV = 0
	if mU < mV {
		V = aB
		W = i
		X = mV
		goto h
	}
	mW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < mW {
		goto bB
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = mX
	if mX != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bB:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad != 0 {
		goto ee
	}
	aX = 80
	aY = h
	aZ = 0
	goto t
ec:
	CI = m.Env.PyObject_SetItem(m, h, mT, i)
	a = m.M
	mU = CI
	goto ed
ee:
	mY = 0
	gk = 80
	mZ = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[181])))
	CK = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[182])))
	CL = m.Env.PyDict_SetItem(m, ad, CJ, CK)
	a = m.M
	if CL < mY {
		V = gk
		W = ad
		X = mY
		goto h
	}
	m0 = 0
	m1 = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[183])))
	CN = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[182])))
	CO = m.Env.PyDict_SetItem(m, ad, CM, CN)
	a = m.M
	if CO < m0 {
		V = gk
		W = ad
		X = m0
		goto h
	}
	m2 = 0
	m3 = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[184])))
	CQ = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[185])))
	CR = m.Env.PyDict_SetItem(m, ad, CP, CQ)
	a = m.M
	if CR < m2 {
		V = gk
		W = ad
		X = m2
		goto h
	}
	gl = 0
	eD = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[186])))
	CT = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[164])))
	CU = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[91])))
	CV = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[187])))
	aK = Fn7339(m, eD+750304, gl, CS, gl, CT, CU, CV)
	a = m.M
	if aK == gl {
		V = gk
		W = ad
		X = gl
		goto h
	}
	CW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+76)) = ad
	eE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < eE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eE + 1
	if eE == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = eE
	if eE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aa:
	CX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	CY = m.G10
	CZ = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[188])))
	if CX != CY {
		goto ef
	}
	C0 = m.Env.PyDict_SetItem(m, h, m4, aK)
	a = m.M
	m5 = C0
eg:
	m6 = 0
	if m6 <= m5 {
		goto eh
	}
	fy = 80
	fz = aK
	fA = h
	fB = m6
	goto E
ef:
	C1 = m.Env.PyObject_SetItem(m, h, m4, aK)
	a = m.M
	m5 = C1
	goto eg
eh:
	m7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < m7 {
		goto bC
	}
	m8 = m7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = m8
	if m8 != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bC:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		aX = 83
		aY = h
		aZ = 0
		goto t
	}
	m9 = 0
	hK = 83
	na = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[189])))
	C3 = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[190])))
	C4 = m.Env.PyDict_SetItem(m, ap, C2, C3)
	a = m.M
	if C4 < m9 {
		cy = hK
		cz = ap
		cA = m9
		goto y
	}
	nb = 0
	nc = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[184])))
	C6 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[191])))
	C7 = m.Env.PyDict_SetItem(m, ap, C5, C6)
	a = m.M
	if C7 < nb {
		cy = hK
		cz = ap
		cA = nb
		goto y
	}
	hL = 0
	eF = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[192])))
	C9 = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[164])))
	Da = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[91])))
	Db = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[193])))
	bc = Fn7339(m, eF+750320, 2, C8, hL, C9, Da, Db)
	a = m.M
	if bc == hL {
		cy = hK
		cz = ap
		cA = hL
		goto y
	}
	Dc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bc)+76)) = ap
	eG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eG {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eG + 1
	if eG == 1073741823 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eG
	if eG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
ab:
	cj = Fn7340(m, bc)
	a = m.M
	if cj == 0 {
		xb = 83
		xc = 0
		xd = bc
		goto bn
	}
	nd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < nd {
		goto bD
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = ne
	if ne != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bD:
	Dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	De = m.G10
	Df = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[194])))
	if Dd != De {
		goto ei
	}
	Dg = m.Env.PyDict_SetItem(m, h, nf, cj)
	a = m.M
	ng = Dg
ej:
	nh = 0
	if nh <= ng {
		goto ek
	}
	fy = 83
	fz = cj
	fA = h
	fB = nh
	goto E
ei:
	Dh = m.Env.PyObject_SetItem(m, h, nf, cj)
	a = m.M
	ng = Dh
	goto ej
ek:
	ni = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ni {
		goto bE
	}
	nj = ni + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = nj
	if nj != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
bE:
	ae = m.Env.PyDict_New(m)
	a = m.M
	if ae == 0 {
		aX = 87
		aY = h
		aZ = 0
		goto t
	}
	nk = 0
	gm = 87
	nl = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[189])))
	Dj = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[195])))
	Dk = m.Env.PyDict_SetItem(m, ae, Di, Dj)
	a = m.M
	if Dk < nk {
		cy = gm
		cz = ae
		cA = nk
		goto y
	}
	nm = 0
	nn = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[196])))
	Dm = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[116])))
	Dn = m.Env.PyDict_SetItem(m, ae, Dl, Dm)
	a = m.M
	if Dn < nm {
		cy = gm
		cz = ae
		cA = nm
		goto y
	}
	no = 0
	np = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[184])))
	Dp = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[197])))
	Dq = m.Env.PyDict_SetItem(m, ae, Do, Dp)
	a = m.M
	if Dq < no {
		cy = gm
		cz = ae
		cA = no
		goto y
	}
	hM = 0
	eH = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[198])))
	Ds = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[164])))
	Dt = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[91])))
	Du = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[199])))
	bd = Fn7339(m, eH+750336, 2, Dr, hM, Ds, Dt, Du)
	a = m.M
	if bd == hM {
		cy = gm
		cz = ae
		cA = hM
		goto y
	}
	Dv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bd)+76)) = ae
	eI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < eI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = eI + 1
	if eI == 1073741823 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = eI
	if eI != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ac:
	ck = Fn7340(m, bd)
	a = m.M
	if ck == 0 {
		xb = 87
		xc = 0
		xd = bd
		goto bn
	}
	nq = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < nq {
		goto bF
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = nr
	if nr != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bF:
	Dw = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Dx = m.G10
	Dy = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[200])))
	if Dw != Dx {
		goto el
	}
	Dz = m.Env.PyDict_SetItem(m, h, ns, ck)
	a = m.M
	nt = Dz
em:
	nu = 0
	if nu <= nt {
		goto en
	}
	fy = 87
	fz = ck
	fA = h
	fB = nu
	goto E
el:
	DA = m.Env.PyObject_SetItem(m, h, ns, ck)
	a = m.M
	nt = DA
	goto em
en:
	nv = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < nv {
		goto bG
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = nw
	if nw != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bG:
	nx = m.G1
	DB = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[160])))
	DC = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[94])))
	cl = Fn7341(m, DB, DC, h)
	a = m.M
	if cl == 0 {
		aX = 66
		aY = h
		aZ = 0
		goto t
	}
	DD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	ny = 0
	nz = m.G1
	DE = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[91])))
	DF = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[160])))
	DG = m.Env.PyDict_SetItem(m, DE, DF, cl)
	a = m.M
	if !(ny <= DG) {
		fy = 66
		fz = cl
		fA = h
		fB = ny
		goto E
	}
	nA = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < nA {
		goto bH
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = nB
	if nB != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bH:
	nC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < nC {
		goto M
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = nD
	if nD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto M
d4:
	nE = 0
	nF = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[91])))
	DN = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[201])))
	DO = m.Env.PyDict_SetItem(m, DM, DN, du)
	a = m.M
	if !(nE <= DO) {
		aX = 92
		aY = du
		aZ = nE
		goto t
	}
	nG = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < nG {
		goto bI
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = nH
	if nH != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
bI:
	nI = 100
	DP = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(DP)+uint32(_consts[158])))
	eK = Fn7335(m, DQ)
	a = m.M
	if eK == 0 {
		d = 1
		c = b
		e = nI
		goto a
	}
	nJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nJ
	DR = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(DR)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = DS
	dv = Fn7343(m, eK, b+68, -2147483647, nJ)
	a = m.M
	nK = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < nK {
		goto bJ
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = nL
	if nL != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bJ:
	if dv == 0 {
		d = 1
		c = b
		e = nI
		goto a
	}
	hN = 0
	nM = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[91])))
	DU = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[202])))
	DV = m.Env.PyDict_SetItem(m, DT, DU, dv)
	a = m.M
	if !(hN <= DV) {
		aX = 100
		aY = dv
		aZ = hN
		goto t
	}
	nN = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < nN {
		goto bK
	}
	nO = nN + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = nO
	if nO != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
bK:
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[109])))
	be = Fn7335(m, DX)
	a = m.M
	if be == 0 {
		d = 1
		c = b
		e = 102
		goto a
	}
	DY = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[203])))
	DZ = *(*int32)(unsafe.Add(a, uint32(be)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(DZ)+72))
	if nQ == 0 {
		goto eo
	}
	D0 = m.T0[nQ].(func(*base.Module, int32, int32) int32)(m, be, nP)
	a = m.M
	cm = D0
ep:
	if cm != 0 {
		goto eq
	}
	aX = 102
	aY = be
	aZ = hN
	goto t
eo:
	D1 = m.Env.PyObject_GetAttr(m, be, nP)
	a = m.M
	cm = D1
	goto ep
eq:
	nR = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nR {
		goto bL
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = nS
	if nS != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bL:
	nT = 0
	D2 = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[204])))
	D4 = m.Env.PyObject_RichCompare(m, cm, D3, int32(5))
	a = m.M
	nU = Fn7344(m, D4)
	a = m.M
	if nT <= nU {
		goto er
	}
	l = 102
	n = nT
	o = cm
d:
	w7 = l
	w8 = n
	w9 = 0
	xa = o
es:
	gY = 0
	bN = g
	bO = b
	bP = w7
	bQ = gY
	bR = gY
	bS = w8
	bT = w9
	bU = gY
	bV = xa
	bW = gY
	goto A
er:
	nV = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < nV {
		goto bM
	}
	nW = nV + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = nW
	if nW != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bM:
	D5 = m.G1
	D6 = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[128])))
	x = Fn7335(m, D6)
	a = m.M
	if nU == 0 {
		goto et
	}
	if x == 0 {
		goto bN
	}
	hO = 104
	D7 = m.G1
	D8 = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[108])))
	bf = Fn7335(m, D8)
	a = m.M
	if bf != 0 {
		goto eu
	}
	hP = 0
	w4 = hP
	w5 = hP
	w6 = hP
ev:
	bX = g
	bY = b
	bZ = hO
	b0 = 0
	b1 = w4
	b2 = w5
	b3 = w6
	b4 = x
	goto C
bN:
	d = 1
	c = b
	e = 104
	goto a
n:
	xr = 104
	xs = aC
	xt = y
	xu = 0
	xv = bh
	xw = ay
	goto aM
l:
	xx = 104
	xy = aC
	xz = y
	xA = al
	xB = 0
	xC = bh
	xD = z
	goto aL
bO:
	d = 1
	c = b
	e = 121
	goto a
bP:
	iq = 0
	bX = g
	bY = b
	bZ = 122
	b0 = iq
	b1 = w3
	b2 = iq
	b3 = iq
	b4 = bl
	goto C
bQ:
	w2 = 0
	bX = g
	bY = b
	bZ = wY
	b0 = w2
	b1 = wZ
	b2 = w2
	b3 = w0
	b4 = w1
	goto C
bR:
	wX = 0
	ea = g
	eb = b
	ec = 121
	ed = E
	ee = wW
	ef = wX
	eg = wX
	eh = cp
	ei = bl
	goto U
o:
	wW = 0
	goto bR
k:
	wW = p
	goto bR
bS:
	d = 1
	c = b
	e = 141
	goto a
r:
	cB = 141
	cC = F
	cD = bp
	cE = 0
	cF = aE
	cG = aI
	goto z
p:
	cB = 141
	cC = F
	cD = bp
	cE = G
	cF = aE
	cG = ax
	goto z
bT:
	d = 1
	c = b
	e = 157
	goto a
ad:
	wV = 0
	dP = g
	dQ = b
	dR = ij
	dS = ik
	dT = il
	dU = im
	dV = wV
	dW = wV
	dX = in
	dY = io
	dZ = ip
	goto S
bU:
	ij = wP
	ik = wQ
	il = wR
	im = wS
	in = 0
	io = wT
	ip = wU
	goto ad
s:
	wY = 157
	wZ = bs
	w0 = aF
	w1 = H
	goto bQ
m:
	ii = 0
	dP = g
	dQ = b
	dR = 157
	dS = ii
	dT = A
	dU = ii
	dV = bs
	dW = ii
	dX = aF
	dY = ak
	dZ = H
	goto S
bV:
	d = 1
	c = b
	e = 175
	goto a
ew:
	Ki = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[205])))
	Kk = m.G12
	Kl = m.Env.PyDict_SetItem(m, q, Kj, Kk)
	a = m.M
	if Kl < 0 {
		goto q
	}
	Km = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[206])))
	Ko = m.G12
	Kp = m.Env.PyDict_SetItem(m, q, Kn, Ko)
	a = m.M
	if Kp < 0 {
		goto q
	}
	Kq = m.G1
	Kr = *(*int32)(unsafe.Add(a, uint32(Kq)+uint32(_consts[207])))
	Ks = m.G12
	Kt = m.Env.PyDict_SetItem(m, q, Kr, Ks)
	a = m.M
	if Kt < 0 {
		goto q
	}
	Ku = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[208])))
	Kw = m.G11
	Kx = m.Env.PyDict_SetItem(m, q, Kv, Kw)
	a = m.M
	if Kx < 0 {
		goto q
	}
	Ky = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[209])))
	KA = m.G11
	KB = m.Env.PyDict_SetItem(m, q, Kz, KA)
	a = m.M
	if KB < 0 {
		goto q
	}
	KC = m.G1
	KD = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[210])))
	KE = m.G11
	KF = m.Env.PyDict_SetItem(m, q, KD, KE)
	a = m.M
	if KF < 0 {
		goto q
	}
	KG = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[211])))
	KI = m.G5
	KJ = m.Env.PyDict_SetItem(m, q, KH, KI)
	a = m.M
	if KJ < 0 {
		goto q
	}
	KK = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[212])))
	KM = m.G5
	KN = m.Env.PyDict_SetItem(m, q, KL, KM)
	a = m.M
	if KN < 0 {
		goto q
	}
	KO = m.G1
	KP = *(*int32)(unsafe.Add(a, uint32(KO)+uint32(_consts[213])))
	KQ = m.G5
	KR = m.Env.PyDict_SetItem(m, q, KP, KQ)
	a = m.M
	if KR < 0 {
		goto q
	}
	KS = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[214])))
	KU = m.G11
	KV = m.Env.PyDict_SetItem(m, q, KT, KU)
	a = m.M
	if KV < 0 {
		goto q
	}
	k = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if k == 0 {
		goto q
	}
	sB = 0
	sC = 175
	sD = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[215])))
	KX = *(*int32)(unsafe.Add(a, uint32(sD)+uint32(_consts[216])))
	KY = m.Env.PyDict_SetItem(m, k, KW, KX)
	a = m.M
	if KY < sB {
		aW = sB
		goto u
	}
	sE = 0
	sF = m.G1
	KZ = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[205])))
	K0 = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[217])))
	K1 = m.Env.PyDict_SetItem(m, k, KZ, K0)
	a = m.M
	if K1 < sE {
		aW = sE
		goto u
	}
	sG = 0
	sH = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[206])))
	K3 = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[217])))
	K4 = m.Env.PyDict_SetItem(m, k, K2, K3)
	a = m.M
	if K4 < sG {
		aW = sG
		goto u
	}
	sI = 0
	sJ = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[207])))
	K6 = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[217])))
	K7 = m.Env.PyDict_SetItem(m, k, K5, K6)
	a = m.M
	if K7 < sI {
		aW = sI
		goto u
	}
	sK = 0
	sL = m.G1
	K8 = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[208])))
	K9 = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[217])))
	La = m.Env.PyDict_SetItem(m, k, K8, K9)
	a = m.M
	if La < sK {
		aW = sK
		goto u
	}
	sM = 0
	sN = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[209])))
	Lc = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[217])))
	Ld = m.Env.PyDict_SetItem(m, k, Lb, Lc)
	a = m.M
	if Ld < sM {
		aW = sM
		goto u
	}
	sO = 0
	sP = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[210])))
	Lf = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[217])))
	Lg = m.Env.PyDict_SetItem(m, k, Le, Lf)
	a = m.M
	if Lg < sO {
		aW = sO
		goto u
	}
	sQ = 0
	sR = m.G1
	Lh = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[211])))
	Li = *(*int32)(unsafe.Add(a, uint32(sR)+uint32(_consts[218])))
	Lj = m.Env.PyDict_SetItem(m, k, Lh, Li)
	a = m.M
	if Lj < sQ {
		aW = sQ
		goto u
	}
	sS = 0
	sT = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[212])))
	Ll = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[219])))
	Lm = m.Env.PyDict_SetItem(m, k, Lk, Ll)
	a = m.M
	if Lm < sS {
		aW = sS
		goto u
	}
	sU = 0
	sV = m.G1
	Ln = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[213])))
	Lo = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[219])))
	Lp = m.Env.PyDict_SetItem(m, k, Ln, Lo)
	a = m.M
	if Lp < sU {
		gX = sU
		goto N
	}
	sW = 0
	sX = m.G1
	Lq = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[214])))
	Lr = *(*int32)(unsafe.Add(a, uint32(sX)+uint32(_consts[217])))
	Ls = m.Env.PyDict_SetItem(m, k, Lq, Lr)
	a = m.M
	if Ls < sW {
		gX = sW
		goto N
	}
	sY = 0
	sZ = m.G1
	Lt = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[184])))
	Lu = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[220])))
	Lv = m.Env.PyDict_SetItem(m, k, Lt, Lu)
	a = m.M
	if Lv < sY {
		gX = sY
		goto N
	}
	gu = 0
	eU = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[150])))
	Lx = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[164])))
	Ly = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[91])))
	Lz = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[221])))
	aN = Fn7339(m, eU+750416, gu, Lw, gu, Lx, Ly, Lz)
	a = m.M
	if aN == gu {
		gX = gu
		goto N
	}
	LA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	LB = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(aN)+64)) = hZ
	s0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < s0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(hZ))) = s0 + 1
ex:
	*(*int32)(unsafe.Add(a, uint32(aN)+68)) = q
	s1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s1 {
		goto ey
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = s1 + 1
ey:
	*(*int32)(unsafe.Add(a, uint32(aN)+76)) = k
	s2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s2 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = s2 + 1
ez:
	s3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < s3 {
		goto bW
	}
	s4 = s3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = s4
	if s4 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
bW:
	s5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s5 {
		goto bX
	}
	s6 = s5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = s6
	if s6 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bX:
	s7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	dK = Fn7343(m, aM, b+68, -2147483647, s7)
	a = m.M
	s8 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < s8 {
		goto bY
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = s9
	if s9 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bY:
	ta = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ta {
		goto bZ
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = tb
	if tb != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bZ:
	if dK == 0 {
		goto bV
	}
	tc = 0
	td = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[91])))
	LD = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[150])))
	LE = m.Env.PyDict_SetItem(m, LC, LD, dK)
	a = m.M
	if tc <= LE {
		goto eA
	}
	l = 175
	n = tc
	o = dK
	goto d
b0:
	hY = 0
	cO = g
	cP = b
	cQ = sz
	cR = sA
	cS = hY
	cT = hY
	cU = hY
	goto K
F:
	J7 = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[128])))
	aG = Fn7335(m, J8)
	a = m.M
	if aG == 0 {
		goto bV
	}
	J9 = m.G1
	Ka = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[108])))
	bu = Fn7335(m, Ka)
	a = m.M
	if bu != 0 {
		goto eB
	}
	ha = g
	hb = b
	hc = 175
	hd = aG
	goto dV
b1:
	m.Env.X_Py_Dealloc(m, sf)
	a = m.M
	goto F
eC:
	qq = 0
	Ht = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[205])))
	Hv = m.G12
	Hw = m.Env.PyDict_SetItem(m, F, Hu, Hv)
	a = m.M
	if Hw < qq {
		aI = qq
		goto r
	}
	qr = 0
	Hx = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[206])))
	Hz = m.G12
	HA = m.Env.PyDict_SetItem(m, F, Hy, Hz)
	a = m.M
	if HA < qr {
		aI = qr
		goto r
	}
	qs = 0
	HB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[207])))
	HD = m.G12
	HE = m.Env.PyDict_SetItem(m, F, HC, HD)
	a = m.M
	if HE < qs {
		aI = qs
		goto r
	}
	qt = 0
	HF = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[208])))
	HH = m.G11
	HI = m.Env.PyDict_SetItem(m, F, HG, HH)
	a = m.M
	if HI < qt {
		aI = qt
		goto r
	}
	qu = 0
	HJ = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[209])))
	HL = m.G11
	HM = m.Env.PyDict_SetItem(m, F, HK, HL)
	a = m.M
	if HM < qu {
		aI = qu
		goto r
	}
	qv = 0
	HN = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[210])))
	HP = m.G11
	HQ = m.Env.PyDict_SetItem(m, F, HO, HP)
	a = m.M
	if HQ < qv {
		aI = qv
		goto r
	}
	qw = 0
	HR = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(HR)+uint32(_consts[211])))
	HT = m.G5
	HU = m.Env.PyDict_SetItem(m, F, HS, HT)
	a = m.M
	if HU < qw {
		aI = qw
		goto r
	}
	qx = 0
	HV = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[212])))
	HX = m.G5
	HY = m.Env.PyDict_SetItem(m, F, HW, HX)
	a = m.M
	if HY < qx {
		aI = qx
		goto r
	}
	hW = 0
	HZ = m.G1
	H0 = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[213])))
	H1 = m.G5
	H2 = m.Env.PyDict_SetItem(m, F, H0, H1)
	a = m.M
	if H2 < hW {
		aI = hW
		goto r
	}
	G = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if G == 0 {
		aI = hW
		goto r
	}
	qy = 0
	qz = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[205])))
	H4 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[217])))
	H5 = m.Env.PyDict_SetItem(m, G, H3, H4)
	a = m.M
	if H5 < qy {
		ax = qy
		goto p
	}
	qA = 0
	qB = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[206])))
	H7 = *(*int32)(unsafe.Add(a, uint32(qB)+uint32(_consts[217])))
	H8 = m.Env.PyDict_SetItem(m, G, H6, H7)
	a = m.M
	if H8 < qA {
		ax = qA
		goto p
	}
	qC = 0
	qD = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[207])))
	Ia = *(*int32)(unsafe.Add(a, uint32(qD)+uint32(_consts[217])))
	Ib = m.Env.PyDict_SetItem(m, G, H9, Ia)
	a = m.M
	if Ib < qC {
		ax = qC
		goto p
	}
	qE = 0
	qF = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[208])))
	Id = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[217])))
	Ie = m.Env.PyDict_SetItem(m, G, Ic, Id)
	a = m.M
	if Ie < qE {
		ax = qE
		goto p
	}
	qG = 0
	qH = m.G1
	If = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[209])))
	Ig = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[217])))
	Ih = m.Env.PyDict_SetItem(m, G, If, Ig)
	a = m.M
	if Ih < qG {
		ax = qG
		goto p
	}
	qI = 0
	qJ = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[210])))
	Ij = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[217])))
	Ik = m.Env.PyDict_SetItem(m, G, Ii, Ij)
	a = m.M
	if Ik < qI {
		ax = qI
		goto p
	}
	qK = 0
	qL = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[211])))
	Im = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[218])))
	In = m.Env.PyDict_SetItem(m, G, Il, Im)
	a = m.M
	if In < qK {
		ax = qK
		goto p
	}
	qM = 0
	qN = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[212])))
	Ip = *(*int32)(unsafe.Add(a, uint32(qN)+uint32(_consts[219])))
	Iq = m.Env.PyDict_SetItem(m, G, Io, Ip)
	a = m.M
	if Iq < qM {
		ax = qM
		goto p
	}
	qO = 0
	qP = m.G1
	Ir = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[213])))
	Is = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[219])))
	It = m.Env.PyDict_SetItem(m, G, Ir, Is)
	a = m.M
	if It < qO {
		ax = qO
		goto p
	}
	qQ = 0
	qR = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[184])))
	Iv = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[223])))
	Iw = m.Env.PyDict_SetItem(m, G, Iu, Iv)
	a = m.M
	if Iw < qQ {
		ax = qQ
		goto p
	}
	gq = 0
	eQ = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[150])))
	Iy = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[164])))
	Iz = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[91])))
	IA = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[224])))
	bq = Fn7339(m, eQ+750384, gq, Ix, gq, Iy, Iz, IA)
	a = m.M
	if bq == gq {
		ax = gq
		goto p
	}
	IB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+68)) = F
	qS = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < qS {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = qS + 1
eD:
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = G
	qT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qT {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = qT + 1
eE:
	qU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < qU {
		goto b2
	}
	qV = qU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = qV
	if qV != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
b2:
	qW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < qW {
		goto b3
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = qX
	if qX != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b3:
	qY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	eR = Fn7343(m, bp, b+68, -2147483647, qY)
	a = m.M
	qZ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < qZ {
		goto b4
	}
	q0 = qZ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = q0
	if q0 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
b4:
	q1 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < q1 {
		goto b5
	}
	q2 = q1 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = q2
	if q2 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b5:
	if eR != 0 {
		goto eF
	}
	cV = g
	cW = b
	cX = ql
	cY = 0
	cZ = aE
	goto L
b6:
	qp = 0
	cO = g
	cP = b
	cQ = qm
	cR = qn
	cS = qp
	cT = qo
	cU = qp
	goto K
et:
	if x == 0 {
		goto bS
	}
	Hi = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(Hi)+uint32(_consts[108])))
	bn = Fn7335(m, Hj)
	a = m.M
	if bn != 0 {
		goto eG
	}
	p1 = 0
	b5 = g
	b6 = b
	b7 = 141
	b8 = p1
	b9 = p1
	ca = x
	goto D
eu:
	D9 = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[225])))
	Ea = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(Ea)+72))
	if nY == 0 {
		goto eH
	}
	Eb = m.T0[nY].(func(*base.Module, int32, int32) int32)(m, bf, nX)
	a = m.M
	bg = Eb
eI:
	if bg != 0 {
		goto eJ
	}
	hQ = 0
	bX = g
	bY = b
	bZ = hO
	b0 = bf
	b1 = hQ
	b2 = hQ
	b3 = hQ
	b4 = x
	goto C
eH:
	Ec = m.Env.PyObject_GetAttr(m, bf, nX)
	a = m.M
	bg = Ec
	goto eI
eJ:
	nZ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < nZ {
		goto b7
	}
	n0 = nZ + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = n0
	if n0 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
b7:
	Ed = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[141])))
	dw = Fn7335(m, Ee)
	a = m.M
	if dw == 0 {
		n1 = 0
		w4 = n1
		w5 = n1
		w6 = bg
		goto ev
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dw
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bg
	dx = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if dx == 0 {
		n2 = 0
		bX = g
		bY = b
		bZ = hO
		b0 = dw
		b1 = n2
		b2 = n2
		b3 = bg
		b4 = x
		goto C
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < n3 {
		goto b8
	}
	n4 = n3 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = n4
	if n4 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
b8:
	n5 = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < n5 {
		goto b9
	}
	n6 = n5 + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = n6
	if n6 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dx
	n7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n7
	Ef = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[226])))
	if cn != 0 {
		goto eK
	}
	og = dx
	oh = x
eL:
	oi = 0
	ej = g
	ek = b
	el = 104
	em = n7
	en = oi
	eo = og
	ep = oi
	eq = oh
	goto I
eM:
	oj = 0
	ok = 105
	Eg = m.G1
	Eh = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[124])))
	bh = Fn7335(m, Eh)
	a = m.M
	if bh != 0 {
		goto eN
	}
	hR = 0
	cB = ok
	cC = aC
	cD = hR
	cE = hR
	cF = hR
	cG = oj
	goto z
eK:
	n8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < n8 {
		goto eO
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = n8 + 1
eO:
	aC = m.Env.PyObject_Vectorcall(m, x, b+68, int32(-2147483648), cn)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < n9 {
		goto ca
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = oa
	if oa != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
ca:
	ob = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < ob {
		goto cb
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = oc
	if oc != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cb:
	od = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < od {
		goto cc
	}
	oe = od + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = oe
	if oe != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cc:
	if aC != 0 {
		goto eM
	}
	of = 0
	og = of
	oh = of
	goto eL
eN:
	y = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if y == 0 {
		ol = 0
		cB = 104
		cC = aC
		cD = ol
		cE = ol
		cF = bh
		cG = oj
		goto z
	}
	om = 0
	Ei = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[205])))
	Ek = m.G12
	El = m.Env.PyDict_SetItem(m, y, Ej, Ek)
	a = m.M
	if El < om {
		ay = om
		goto n
	}
	on = 0
	Em = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[206])))
	Eo = m.G12
	Ep = m.Env.PyDict_SetItem(m, y, En, Eo)
	a = m.M
	if Ep < on {
		ay = on
		goto n
	}
	oo = 0
	Eq = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(Eq)+uint32(_consts[207])))
	Es = m.G12
	Et = m.Env.PyDict_SetItem(m, y, Er, Es)
	a = m.M
	if Et < oo {
		ay = oo
		goto n
	}
	op = 0
	Eu = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[208])))
	Ew = m.G11
	Ex = m.Env.PyDict_SetItem(m, y, Ev, Ew)
	a = m.M
	if Ex < op {
		ay = op
		goto n
	}
	oq = 0
	Ey = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[209])))
	EA = m.G11
	EB = m.Env.PyDict_SetItem(m, y, Ez, EA)
	a = m.M
	if EB < oq {
		ay = oq
		goto n
	}
	or = 0
	EC = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[210])))
	EE = m.G11
	EF = m.Env.PyDict_SetItem(m, y, ED, EE)
	a = m.M
	if EF < or {
		ay = or
		goto n
	}
	os = 0
	EG = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[211])))
	EI = m.G5
	EJ = m.Env.PyDict_SetItem(m, y, EH, EI)
	a = m.M
	if EJ < os {
		ay = os
		goto n
	}
	ot = 0
	EK = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(EK)+uint32(_consts[212])))
	EM = m.G5
	EN = m.Env.PyDict_SetItem(m, y, EL, EM)
	a = m.M
	if EN < ot {
		ay = ot
		goto n
	}
	ou = 0
	EO = m.G1
	EP = *(*int32)(unsafe.Add(a, uint32(EO)+uint32(_consts[213])))
	EQ = m.G5
	ER = m.Env.PyDict_SetItem(m, y, EP, EQ)
	a = m.M
	if ER < ou {
		ay = ou
		goto n
	}
	hS = 0
	ES = m.G1
	ET = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[214])))
	EU = m.G49
	EV = m.Env.PyDict_SetItem(m, y, ET, EU)
	a = m.M
	if EV < hS {
		ay = hS
		goto n
	}
	z = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if z == 0 {
		ay = hS
		goto n
	}
	ov = 0
	ow = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[205])))
	EX = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[217])))
	EY = m.Env.PyDict_SetItem(m, z, EW, EX)
	a = m.M
	if EY < ov {
		al = ov
		goto l
	}
	ox = 0
	oy = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[206])))
	E0 = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[217])))
	E1 = m.Env.PyDict_SetItem(m, z, EZ, E0)
	a = m.M
	if E1 < ox {
		al = ox
		goto l
	}
	oz = 0
	oA = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[207])))
	E3 = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[217])))
	E4 = m.Env.PyDict_SetItem(m, z, E2, E3)
	a = m.M
	if E4 < oz {
		al = oz
		goto l
	}
	oB = 0
	oC = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[208])))
	E6 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[217])))
	E7 = m.Env.PyDict_SetItem(m, z, E5, E6)
	a = m.M
	if E7 < oB {
		al = oB
		goto l
	}
	oD = 0
	oE = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[209])))
	E9 = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[217])))
	Fa = m.Env.PyDict_SetItem(m, z, E8, E9)
	a = m.M
	if Fa < oD {
		al = oD
		goto l
	}
	oF = 0
	oG = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[210])))
	Fc = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[217])))
	Fd = m.Env.PyDict_SetItem(m, z, Fb, Fc)
	a = m.M
	if Fd < oF {
		al = oF
		goto l
	}
	oH = 0
	oI = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[211])))
	Ff = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[218])))
	Fg = m.Env.PyDict_SetItem(m, z, Fe, Ff)
	a = m.M
	if Fg < oH {
		al = oH
		goto l
	}
	oJ = 0
	oK = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[212])))
	Fi = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[219])))
	Fj = m.Env.PyDict_SetItem(m, z, Fh, Fi)
	a = m.M
	if Fj < oJ {
		al = oJ
		goto l
	}
	oL = 0
	oM = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[213])))
	Fl = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[219])))
	Fm = m.Env.PyDict_SetItem(m, z, Fk, Fl)
	a = m.M
	if Fm < oL {
		al = oL
		goto l
	}
	oN = 0
	oO = m.G1
	Fn = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[214])))
	Fo = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[217])))
	Fp = m.Env.PyDict_SetItem(m, z, Fn, Fo)
	a = m.M
	if Fp < oN {
		al = oN
		goto l
	}
	oP = 0
	oQ = m.G1
	Fq = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[184])))
	Fr = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[223])))
	Fs = m.Env.PyDict_SetItem(m, z, Fq, Fr)
	a = m.M
	if Fs < oP {
		al = oP
		goto l
	}
	gn = 0
	eL = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[150])))
	Fu = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[164])))
	Fv = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[91])))
	Fw = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[227])))
	bi = Fn7339(m, eL+750352, gn, Ft, gn, Fu, Fv, Fw)
	a = m.M
	if bi == gn {
		al = gn
		goto l
	}
	Fx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bi)+68)) = y
	oR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < oR {
		goto eP
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = oR + 1
eP:
	*(*int32)(unsafe.Add(a, uint32(bi)+76)) = z
	oS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < oS {
		goto eQ
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = oS + 1
eQ:
	oT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < oT {
		goto cd
	}
	oU = oT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = oU
	if oU != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
cd:
	oV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < oV {
		goto ce
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = oW
	if oW != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ce:
	oX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	eM = Fn7343(m, bh, b+68, -2147483647, oX)
	a = m.M
	oY = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < oY {
		goto cf
	}
	oZ = oY + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = oZ
	if oZ != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cf:
	o0 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < o0 {
		goto cg
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = o1
	if o1 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
cg:
	if eM == 0 {
		r = ok
		s = aC
		goto c
	}
	o2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	dy = Fn7343(m, aC, b+68, -2147483647, o2)
	a = m.M
	o3 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < o3 {
		goto ch
	}
	o4 = o3 + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = o4
	if o4 != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
ch:
	o5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < o5 {
		goto ci
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = o6
	if o6 != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
ci:
	if dy == 0 {
		goto bN
	}
	o7 = 0
	o8 = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[91])))
	Fz = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[150])))
	FA = m.Env.PyDict_SetItem(m, Fy, Fz, dy)
	a = m.M
	if !(o7 <= FA) {
		l = 104
		n = o7
		o = dy
		goto d
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < o9 {
		goto cj
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = pa
	if pa != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
cj:
	FB = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[128])))
	aD = Fn7335(m, FC)
	a = m.M
	if aD == 0 {
		goto bO
	}
	pb = 121
	FD = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[108])))
	bj = Fn7335(m, FE)
	a = m.M
	if bj == 0 {
		cV = g
		cW = b
		cX = pb
		cY = 0
		cZ = aD
		goto L
	}
	FF = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[225])))
	FG = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	pd = *(*int32)(unsafe.Add(a, uint32(FG)+72))
	if pd == 0 {
		goto eR
	}
	FH = m.T0[pd].(func(*base.Module, int32, int32) int32)(m, bj, pc)
	a = m.M
	bk = FH
eS:
	if bk != 0 {
		goto eT
	}
	cV = g
	cW = b
	cX = pb
	cY = bj
	cZ = aD
	goto L
eR:
	FI = m.Env.PyObject_GetAttr(m, bj, pc)
	a = m.M
	bk = FI
	goto eS
eT:
	pe = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < pe {
		goto ck
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = pf
	if pf != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
ck:
	pg = 121
	FJ = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[141])))
	dz = Fn7335(m, FK)
	a = m.M
	if dz == 0 {
		qm = pg
		qn = bk
		qo = aD
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	dA = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if dA == 0 {
		cO = g
		cP = b
		cQ = pg
		cR = bk
		cS = dz
		cT = aD
		cU = 0
		goto K
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ph {
		goto cl
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = pi
	if pi != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
cl:
	pj = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < pj {
		goto cm
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = pk
	if pk != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dA
	hT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hT
	FL = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[226])))
	if co == hT {
		pt = aD
		pu = dA
		goto eU
	}
	pl = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < pl {
		goto eV
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = pl + 1
eV:
	bl = m.Env.PyObject_Vectorcall(m, aD, b+68, int32(-2147483648), co)
	a = m.M
	pm = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < pm {
		goto cn
	}
	pn = pm + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = pn
	if pn != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
cn:
	po = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < po {
		goto co
	}
	pp = po + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = pp
	if pp != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
co:
	pq = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < pq {
		goto cp
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = pr
	if pr != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cp:
	if bl != 0 {
		goto eW
	}
	ps = 0
	pt = ps
	pu = ps
eU:
	er = g
	es = b
	et = 121
	eu = hT
	ev = pt
	ew = pu
	goto J
eW:
	hU = 0
	FM = m.G1
	FN = *(*int32)(unsafe.Add(a, uint32(FM)+uint32(_consts[124])))
	cp = Fn7335(m, FN)
	a = m.M
	if cp == hU {
		w3 = hU
		goto bP
	}
	E = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if E == 0 {
		wY = 121
		wZ = hU
		w0 = cp
		w1 = bl
		goto bQ
	}
	FO = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[205])))
	FQ = m.G12
	FR = m.Env.PyDict_SetItem(m, E, FP, FQ)
	a = m.M
	if FR < 0 {
		goto o
	}
	FS = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[206])))
	FU = m.G12
	FV = m.Env.PyDict_SetItem(m, E, FT, FU)
	a = m.M
	if FV < 0 {
		goto o
	}
	FW = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[207])))
	FY = m.G12
	FZ = m.Env.PyDict_SetItem(m, E, FX, FY)
	a = m.M
	if FZ < 0 {
		goto o
	}
	F0 = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[208])))
	F2 = m.G11
	F3 = m.Env.PyDict_SetItem(m, E, F1, F2)
	a = m.M
	if F3 < 0 {
		goto o
	}
	F4 = m.G1
	F5 = *(*int32)(unsafe.Add(a, uint32(F4)+uint32(_consts[209])))
	F6 = m.G11
	F7 = m.Env.PyDict_SetItem(m, E, F5, F6)
	a = m.M
	if F7 < 0 {
		goto o
	}
	F8 = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[210])))
	Ga = m.G11
	Gb = m.Env.PyDict_SetItem(m, E, F9, Ga)
	a = m.M
	if Gb < 0 {
		goto o
	}
	Gc = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(Gc)+uint32(_consts[211])))
	Ge = m.G5
	Gf = m.Env.PyDict_SetItem(m, E, Gd, Ge)
	a = m.M
	if Gf < 0 {
		goto o
	}
	Gg = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(Gg)+uint32(_consts[212])))
	Gi = m.G5
	Gj = m.Env.PyDict_SetItem(m, E, Gh, Gi)
	a = m.M
	if Gj < 0 {
		goto o
	}
	Gk = m.G1
	Gl = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[213])))
	Gm = m.G5
	Gn = m.Env.PyDict_SetItem(m, E, Gl, Gm)
	a = m.M
	if Gn < 0 {
		goto o
	}
	Go = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[214])))
	Gq = m.G49
	Gr = m.Env.PyDict_SetItem(m, E, Gp, Gq)
	a = m.M
	if Gr < 0 {
		goto o
	}
	p = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if p == 0 {
		goto o
	}
	pv = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[215])))
	Gt = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[228])))
	Gu = m.Env.PyDict_SetItem(m, p, Gs, Gt)
	a = m.M
	if Gu < 0 {
		goto k
	}
	pw = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[205])))
	Gw = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[217])))
	Gx = m.Env.PyDict_SetItem(m, p, Gv, Gw)
	a = m.M
	if Gx < 0 {
		goto k
	}
	px = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[206])))
	Gz = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[217])))
	GA = m.Env.PyDict_SetItem(m, p, Gy, Gz)
	a = m.M
	if GA < 0 {
		goto k
	}
	py = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[207])))
	GC = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[217])))
	GD = m.Env.PyDict_SetItem(m, p, GB, GC)
	a = m.M
	if GD < 0 {
		goto k
	}
	pz = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[208])))
	GF = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[217])))
	GG = m.Env.PyDict_SetItem(m, p, GE, GF)
	a = m.M
	if GG < 0 {
		goto k
	}
	pA = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[209])))
	GI = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[217])))
	GJ = m.Env.PyDict_SetItem(m, p, GH, GI)
	a = m.M
	if GJ < 0 {
		goto k
	}
	pB = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[210])))
	GL = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[217])))
	GM = m.Env.PyDict_SetItem(m, p, GK, GL)
	a = m.M
	if GM < 0 {
		goto k
	}
	pC = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[211])))
	GO = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[218])))
	GP = m.Env.PyDict_SetItem(m, p, GN, GO)
	a = m.M
	if GP < 0 {
		goto k
	}
	pD = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[212])))
	GR = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[219])))
	GS = m.Env.PyDict_SetItem(m, p, GQ, GR)
	a = m.M
	if GS < 0 {
		goto k
	}
	pE = m.G1
	GT = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[213])))
	GU = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[219])))
	GV = m.Env.PyDict_SetItem(m, p, GT, GU)
	a = m.M
	if GV < 0 {
		goto k
	}
	pF = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[214])))
	GX = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[217])))
	GY = m.Env.PyDict_SetItem(m, p, GW, GX)
	a = m.M
	if GY < 0 {
		goto k
	}
	pG = m.G1
	GZ = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[184])))
	G4 = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[229])))
	G9 = m.Env.PyDict_SetItem(m, p, GZ, G4)
	a = m.M
	if G9 < 0 {
		goto k
	}
	eN = m.G1
	hV = 0
	Ha = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[150])))
	Hb = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[164])))
	Hc = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[91])))
	Hd = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[230])))
	bm = Fn7339(m, eN+750368, hV, Ha, hV, Hb, Hc, Hd)
	a = m.M
	if bm == hV {
		goto k
	}
	He = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+68)) = E
	pH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pH {
		goto eX
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = pH + 1
eX:
	*(*int32)(unsafe.Add(a, uint32(bm)+76)) = p
	pI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < pI {
		goto eY
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = pI + 1
eY:
	pJ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < pJ {
		goto cq
	}
	pK = pJ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = pK
	if pK != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cq:
	pL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < pL {
		goto cr
	}
	pM = pL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = pM
	if pM != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
cr:
	pN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pN
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	eO = Fn7343(m, cp, b+68, -2147483647, pN)
	a = m.M
	pO = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < pO {
		goto cs
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = pP
	if pP != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
cs:
	pQ = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < pQ {
		goto ct
	}
	pR = pQ + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = pR
	if pR != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ct:
	if eO == 0 {
		w3 = 0
		goto bP
	}
	pS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO
	dB = Fn7343(m, bl, b+68, -2147483647, pS)
	a = m.M
	pT = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < pT {
		goto cu
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = pU
	if pU != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
cu:
	pV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < pV {
		goto cv
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = pW
	if pW != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
cv:
	if dB == 0 {
		goto bO
	}
	pX = 0
	pY = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[91])))
	Hg = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[150])))
	Hh = m.Env.PyDict_SetItem(m, Hf, Hg, dB)
	a = m.M
	if !(pX <= Hh) {
		l = 121
		n = pX
		o = dB
		goto d
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < pZ {
		goto F
	}
	p0 = pZ + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = p0
	if p0 == 0 {
		sf = dB
		goto b1
	}
	goto F
eG:
	Hk = m.G1
	p2 = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[225])))
	Hl = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(Hl)+72))
	if p3 == 0 {
		goto eZ
	}
	Hm = m.T0[p3].(func(*base.Module, int32, int32) int32)(m, bn, p2)
	a = m.M
	bo = Hm
e0:
	if bo != 0 {
		goto e1
	}
	gp = 0
	ij = 141
	ik = gp
	il = bn
	im = gp
	in = x
	io = gp
	ip = gp
	goto ad
eZ:
	Hn = m.Env.PyObject_GetAttr(m, bn, p2)
	a = m.M
	bo = Hn
	goto e0
e1:
	p4 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < p4 {
		goto cw
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = p5
	if p5 != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
cw:
	Ho = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[141])))
	dC = Fn7335(m, Hp)
	a = m.M
	if dC == 0 {
		b5 = g
		b6 = b
		b7 = 141
		b8 = bo
		b9 = 0
		ca = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	dD = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if dD == 0 {
		eP = 0
		dP = g
		dQ = b
		dR = 141
		dS = eP
		dT = dC
		dU = eP
		dV = bo
		dW = eP
		dX = x
		dY = eP
		dZ = eP
		goto S
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < p6 {
		goto cx
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = p7
	if p7 != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
cx:
	p8 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < p8 {
		goto cy
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = p9
	if p9 != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qa
	Hq = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[226])))
	if cq != 0 {
		goto e2
	}
	qj = dD
	qk = x
e3:
	cH = g
	cI = b
	cJ = 141
	cK = qj
	cL = qa
	cM = 0
	cN = qk
	goto B
e4:
	ql = 142
	Hr = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[124])))
	bp = Fn7335(m, Hs)
	a = m.M
	if bp != 0 {
		goto e5
	}
	cV = g
	cW = b
	cX = ql
	cY = 0
	cZ = aE
	goto L
e2:
	qb = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < qb {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = qb + 1
e6:
	aE = m.Env.PyObject_Vectorcall(m, x, b+68, int32(-2147483648), cq)
	a = m.M
	qc = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < qc {
		goto cz
	}
	qd = qc + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = qd
	if qd != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
cz:
	qe = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < qe {
		goto cA
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = qf
	if qf != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
cA:
	qg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < qg {
		goto cB
	}
	qh = qg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = qh
	if qh != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cB:
	if aE != 0 {
		goto e4
	}
	qi = 0
	qj = qi
	qk = qi
	goto e3
e5:
	F = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if F != 0 {
		goto eC
	}
	qm = 141
	qn = bp
	qo = aE
	goto b6
eF:
	q3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q3
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eR
	dE = Fn7343(m, aE, b+68, -2147483647, q3)
	a = m.M
	q4 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < q4 {
		goto cC
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = q5
	if q5 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
cC:
	q6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < q6 {
		goto cD
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = q7
	if q7 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cD:
	if dE == 0 {
		goto bS
	}
	q8 = 0
	q9 = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[91])))
	ID = *(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[150])))
	IE = m.Env.PyDict_SetItem(m, IC, ID, dE)
	a = m.M
	if !(q8 <= IE) {
		l = 141
		n = q8
		o = dE
		goto d
	}
	ra = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < ra {
		goto cE
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = rb
	if rb != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
cE:
	IF = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[128])))
	aL = Fn7335(m, IG)
	a = m.M
	if aL == 0 {
		goto bT
	}
	IH = m.G1
	II = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[108])))
	br = Fn7335(m, II)
	a = m.M
	if br == 0 {
		sz = 157
		sA = aL
		goto b0
	}
	IJ = m.G1
	rc = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[225])))
	IK = *(*int32)(unsafe.Add(a, uint32(br)+4))
	rd = *(*int32)(unsafe.Add(a, uint32(IK)+72))
	if rd == 0 {
		goto e7
	}
	IL = m.T0[rd].(func(*base.Module, int32, int32) int32)(m, br, rc)
	a = m.M
	cr = IL
e8:
	if cr != 0 {
		goto e9
	}
	xe = 157
	xf = br
	xg = aL
	xh = 0
	goto bm
e7:
	IM = m.Env.PyObject_GetAttr(m, br, rc)
	a = m.M
	cr = IM
	goto e8
e9:
	re = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < re {
		goto cF
	}
	rf = re + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = rf
	if rf != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
cF:
	IN = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[141])))
	dF = Fn7335(m, IO)
	a = m.M
	if dF != 0 {
		goto fa
	}
	rg = 0
fb:
	wP = 157
	wQ = rg
	wR = cr
	wS = aL
	wT = 0
	wU = 0
	goto bU
fc:
	rh = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < rh {
		goto cG
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ri
	if ri != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
cG:
	rj = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < rj {
		goto cH
	}
	rk = rj + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = rk
	if rk != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dG
	rl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rl
	IP = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[226])))
	if cs != 0 {
		goto fd
	}
	ru = aL
	rv = dG
fe:
	cH = g
	cI = b
	cJ = 157
	cK = ru
	cL = rv
	cM = rl
	cN = 0
	goto B
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cr
	dG = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if dG != 0 {
		goto fc
	}
	rg = dF
	goto fb
ff:
	rw = 0
	rx = 158
	IQ = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[124])))
	bs = Fn7335(m, IR)
	a = m.M
	if bs != 0 {
		goto fg
	}
	b5 = g
	b6 = b
	b7 = rx
	b8 = 0
	b9 = rw
	ca = aF
	goto D
fd:
	rm = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < rm {
		goto fh
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = rm + 1
fh:
	aF = m.Env.PyObject_Vectorcall(m, aL, b+68, int32(-2147483648), cs)
	a = m.M
	rn = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < rn {
		goto cI
	}
	ro = rn + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = ro
	if ro != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
cI:
	rp = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < rp {
		goto cJ
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = rq
	if rq != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
cJ:
	rr = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < rr {
		goto cK
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = rs
	if rs != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
cK:
	if aF != 0 {
		goto ff
	}
	rt = 0
	ru = rt
	rv = rt
	goto fe
fg:
	H = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if H == 0 {
		b5 = g
		b6 = b
		b7 = 157
		b8 = bs
		b9 = rw
		ca = aF
		goto D
	}
	IS = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[205])))
	IU = m.G12
	IV = m.Env.PyDict_SetItem(m, H, IT, IU)
	a = m.M
	if IV < 0 {
		goto s
	}
	IW = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[206])))
	IY = m.G12
	IZ = m.Env.PyDict_SetItem(m, H, IX, IY)
	a = m.M
	if IZ < 0 {
		goto s
	}
	I0 = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[207])))
	I2 = m.G12
	I3 = m.Env.PyDict_SetItem(m, H, I1, I2)
	a = m.M
	if I3 < 0 {
		goto s
	}
	I4 = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[208])))
	I6 = m.G11
	I7 = m.Env.PyDict_SetItem(m, H, I5, I6)
	a = m.M
	if I7 < 0 {
		goto s
	}
	I8 = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[209])))
	Ja = m.G11
	Jb = m.Env.PyDict_SetItem(m, H, I9, Ja)
	a = m.M
	if Jb < 0 {
		goto s
	}
	Jc = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[210])))
	Je = m.G11
	Jf = m.Env.PyDict_SetItem(m, H, Jd, Je)
	a = m.M
	if Jf < 0 {
		goto s
	}
	Jg = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[211])))
	Ji = m.G5
	Jj = m.Env.PyDict_SetItem(m, H, Jh, Ji)
	a = m.M
	if Jj < 0 {
		goto s
	}
	Jk = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[212])))
	Jm = m.G5
	Jn = m.Env.PyDict_SetItem(m, H, Jl, Jm)
	a = m.M
	if Jn < 0 {
		goto s
	}
	Jo = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[213])))
	Jq = m.G5
	Jr = m.Env.PyDict_SetItem(m, H, Jp, Jq)
	a = m.M
	if Jr < 0 {
		goto s
	}
	A = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if A == 0 {
		goto s
	}
	ry = 0
	rz = m.G1
	Js = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[215])))
	Jt = *(*int32)(unsafe.Add(a, uint32(rz)+uint32(_consts[228])))
	Ju = m.Env.PyDict_SetItem(m, A, Js, Jt)
	a = m.M
	if Ju < ry {
		ak = ry
		goto m
	}
	rA = 0
	rB = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[205])))
	Jw = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[217])))
	Jx = m.Env.PyDict_SetItem(m, A, Jv, Jw)
	a = m.M
	if Jx < rA {
		ak = rA
		goto m
	}
	rC = 0
	rD = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[206])))
	Jz = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[217])))
	JA = m.Env.PyDict_SetItem(m, A, Jy, Jz)
	a = m.M
	if JA < rC {
		ak = rC
		goto m
	}
	rE = 0
	rF = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[207])))
	JC = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[217])))
	JD = m.Env.PyDict_SetItem(m, A, JB, JC)
	a = m.M
	if JD < rE {
		ak = rE
		goto m
	}
	rG = 0
	rH = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[208])))
	JF = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[217])))
	JG = m.Env.PyDict_SetItem(m, A, JE, JF)
	a = m.M
	if JG < rG {
		ak = rG
		goto m
	}
	rI = 0
	rJ = m.G1
	JH = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[209])))
	JI = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[217])))
	JJ = m.Env.PyDict_SetItem(m, A, JH, JI)
	a = m.M
	if JJ < rI {
		ak = rI
		goto m
	}
	rK = 0
	rL = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[210])))
	JL = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[217])))
	JM = m.Env.PyDict_SetItem(m, A, JK, JL)
	a = m.M
	if JM < rK {
		ak = rK
		goto m
	}
	rM = 0
	rN = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[211])))
	JO = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[218])))
	JP = m.Env.PyDict_SetItem(m, A, JN, JO)
	a = m.M
	if JP < rM {
		ak = rM
		goto m
	}
	rO = 0
	rP = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[212])))
	JR = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[219])))
	JS = m.Env.PyDict_SetItem(m, A, JQ, JR)
	a = m.M
	if JS < rO {
		ak = rO
		goto m
	}
	rQ = 0
	rR = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[213])))
	JU = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[219])))
	JV = m.Env.PyDict_SetItem(m, A, JT, JU)
	a = m.M
	if JV < rQ {
		ak = rQ
		goto m
	}
	rS = 0
	rT = m.G1
	JW = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[184])))
	JX = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[229])))
	JY = m.Env.PyDict_SetItem(m, A, JW, JX)
	a = m.M
	if JY < rS {
		ak = rS
		goto m
	}
	gr = 0
	eS = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[150])))
	J0 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[164])))
	J1 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[91])))
	J2 = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[231])))
	bt = Fn7339(m, eS+750400, gr, JZ, gr, J0, J1, J2)
	a = m.M
	if bt == gr {
		ak = gr
		goto m
	}
	J3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+68)) = H
	rU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < rU {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = rU + 1
fi:
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = A
	rV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rV {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = rV + 1
fj:
	rW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < rW {
		goto cL
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = rX
	if rX != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
cL:
	rY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rY {
		goto cM
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = rZ
	if rZ != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cM:
	r0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	eT = Fn7343(m, bs, b+68, -2147483647, r0)
	a = m.M
	r1 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < r1 {
		goto cN
	}
	r2 = r1 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = r2
	if r2 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
cN:
	r3 = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < r3 {
		goto cO
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = r4
	if r4 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
cO:
	if eT == 0 {
		r5 = 0
		b5 = g
		b6 = b
		b7 = rx
		b8 = r5
		b9 = r5
		ca = aF
		goto D
	}
	r6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eT
	dH = Fn7343(m, aF, b+68, -2147483647, r6)
	a = m.M
	r7 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < r7 {
		goto cP
	}
	r8 = r7 + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = r8
	if r8 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
cP:
	r9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < r9 {
		goto cQ
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = sa
	if sa != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cQ:
	if dH == 0 {
		goto bT
	}
	sb = 0
	sc = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[91])))
	J5 = *(*int32)(unsafe.Add(a, uint32(sc)+uint32(_consts[150])))
	J6 = m.Env.PyDict_SetItem(m, J4, J5, dH)
	a = m.M
	if !(sb <= J6) {
		l = 157
		n = sb
		o = dH
		goto d
	}
	sd = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < sd {
		goto F
	}
	se = sd + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = se
	if se != 0 {
		goto F
	}
	sf = dH
	goto b1
eB:
	Kb = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[225])))
	Kc = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(Kc)+72))
	if sh == 0 {
		goto fk
	}
	Kd = m.T0[sh].(func(*base.Module, int32, int32) int32)(m, bu, sg)
	a = m.M
	bv = Kd
fl:
	if bv != 0 {
		goto fm
	}
	Y = 175
	Z = bu
	aa = aG
	ab = 0
	goto j
fk:
	Ke = m.Env.PyObject_GetAttr(m, bu, sg)
	a = m.M
	bv = Ke
	goto fl
fm:
	si = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < si {
		goto cR
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = sj
	if sj != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
cR:
	Kf = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[141])))
	dI = Fn7335(m, Kg)
	a = m.M
	if dI == 0 {
		gs = 0
		ea = g
		eb = b
		ec = 175
		ed = bv
		ee = gs
		ef = aG
		eg = gs
		eh = gs
		ei = gs
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	dJ = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if dJ == 0 {
		is = 175
		it = dI
		iu = bv
		iv = aG
		iw = 0
		goto Z
	}
	sk = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < sk {
		goto cS
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = sl
	if sl != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cS:
	sm = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < sm {
		goto cT
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = sn
	if sn != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dJ
	hX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hX
	Kh = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[226])))
	if ct == hX {
		sw = dJ
		sx = aG
		goto fn
	}
	so = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < so {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = so + 1
fo:
	aM = m.Env.PyObject_Vectorcall(m, aG, b+68, int32(-2147483648), ct)
	a = m.M
	sp = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < sp {
		goto cU
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = sq
	if sq != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
cU:
	sr = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < sr {
		goto cV
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ss
	if ss != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
cV:
	st = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < st {
		goto cW
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = su
	if su != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
cW:
	if aM != 0 {
		goto fp
	}
	sv = 0
	sw = sv
	sx = sv
fn:
	gt = 0
	fC = 175
	fD = gt
	fE = sw
	fF = gt
	fG = sx
	fH = hX
	fI = gt
	fJ = gt
	goto R
fp:
	sy = 175
	q = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if q != 0 {
		goto ew
	}
	sz = sy
	sA = aM
	goto b0
q:
	wO = 0
	cO = g
	cP = b
	cQ = sy
	cR = aM
	cS = q
	cT = wO
	cU = wO
	goto K
ae:
	cB = ic
	cC = id
	cD = ie
	cE = ig
	cF = ih
	cG = 0
	goto z
u:
	ic = sC
	id = k
	ie = aM
	ig = q
	ih = aW
	goto ae
N:
	cB = sC
	cC = k
	cD = aM
	cE = q
	cF = 0
	cG = gX
	goto z
eA:
	te = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < te {
		goto cX
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = tf
	if tf != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
cX:
	LF = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[110])))
	cu = Fn7335(m, LG)
	a = m.M
	if cu == 0 {
		goto cY
	}
	tg = 242
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH != 0 {
		goto fq
	}
	th = 0
	N = tg
	O = th
	P = cu
	Q = th
g:
	wN = 0
	wP = N
	wQ = O
	wR = P
	wS = wN
	wT = Q
	wU = wN
	goto bU
cY:
	d = 1
	c = b
	e = 242
	goto a
O:
	ib = 0
	ij = tg
	ik = ib
	il = cu
	im = ib
	in = aH
	io = gW
	ip = ib
	goto ad
fq:
	ti = 0
	tj = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[189])))
	LI = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[195])))
	LJ = m.Env.PyDict_SetItem(m, aH, LH, LI)
	a = m.M
	if LJ < ti {
		gW = ti
		goto O
	}
	tk = 0
	tl = m.G1
	LK = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[232])))
	LL = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[217])))
	LM = m.Env.PyDict_SetItem(m, aH, LK, LL)
	a = m.M
	if LM < tk {
		gW = tk
		goto O
	}
	tm = 0
	tn = m.G1
	LN = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[184])))
	LO = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[233])))
	LP = m.Env.PyDict_SetItem(m, aH, LN, LO)
	a = m.M
	if LP < tm {
		gW = tm
		goto O
	}
	gv = 0
	eV = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[151])))
	LR = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[164])))
	LS = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[91])))
	LT = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[234])))
	cv = Fn7339(m, eV+750432, gv, LQ, gv, LR, LS, LT)
	a = m.M
	if cv == gv {
		gW = gv
		goto O
	}
	LU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+76)) = aH
	eW = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < eW {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eW + 1
	if eW == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = eW
	if eW != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
af:
	to = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = to
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cv
	dL = Fn7343(m, cu, b+68, -2147483647, to)
	a = m.M
	tp = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < tp {
		goto cZ
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = tq
	if tq != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
cZ:
	tr = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < tr {
		goto c0
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ts
	if ts != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
c0:
	if dL == 0 {
		goto cY
	}
	tt = 0
	tu = m.G1
	LV = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[91])))
	LW = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[151])))
	LX = m.Env.PyDict_SetItem(m, LV, LW, dL)
	a = m.M
	if !(tt <= LX) {
		l = 242
		n = tt
		o = dL
		goto d
	}
	tv = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < tv {
		goto c1
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = tw
	if tw != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
c1:
	tx = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[162])))
	LZ = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[164])))
	f = Fn7338(m, LY, LZ)
	a = m.M
	if f == 0 {
		d = 1
		c = b
		e = 252
		goto a
	}
	L0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	L3 = m.G10
	ty = m.G1
	tz = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[235])))
	tA = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[236])))
	if L0 != L3 {
		goto fr
	}
	L4 = m.Env.PyDict_SetItem(m, f, tA, tz)
	a = m.M
	tB = L4
fs:
	h0 = 0
	if h0 <= tB {
		goto ft
	}
	l = 253
	n = h0
	o = f
	goto d
fr:
	L6 = m.Env.PyObject_SetItem(m, f, tA, tz)
	a = m.M
	tB = L6
	goto fs
ft:
	aq = m.Env.PyDict_New(m)
	a = m.M
	if aq == 0 {
		l = 255
		n = h0
		o = f
		goto d
	}
	tC = 0
	h1 = 255
	tD = m.G1
	Ma = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[237])))
	Mb = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[190])))
	Mc = m.Env.PyDict_SetItem(m, aq, Ma, Mb)
	a = m.M
	if Mc < tC {
		N = h1
		O = tC
		P = aq
		Q = f
		goto g
	}
	tE = 0
	tF = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[184])))
	Me = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[185])))
	Mf = m.Env.PyDict_SetItem(m, aq, Md, Me)
	a = m.M
	if Mf < tE {
		N = h1
		O = tE
		P = aq
		Q = f
		goto g
	}
	gw = 0
	eX = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[238])))
	Mh = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[164])))
	Mi = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[91])))
	Mj = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[239])))
	aO = Fn7339(m, eX+750448, gw, Mg, gw, Mh, Mi, Mj)
	a = m.M
	if aO == gw {
		N = h1
		O = gw
		P = aq
		Q = f
		goto g
	}
	Mk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = aq
	eY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eY {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eY + 1
	if eY == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eY
	if eY != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ag:
	Ml = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Mm = m.G10
	Mn = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[188])))
	if Ml != Mm {
		goto fu
	}
	Mo = m.Env.PyDict_SetItem(m, f, tG, aO)
	a = m.M
	tH = Mo
fv:
	tI = 0
	if tI <= tH {
		goto fw
	}
	bJ = 255
	bK = aO
	bL = tI
	bM = f
	goto w
fu:
	Mp = m.Env.PyObject_SetItem(m, f, tG, aO)
	a = m.M
	tH = Mp
	goto fv
fw:
	tJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < tJ {
		goto c2
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = tK
	if tK != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
c2:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		l = 258
		n = 0
		o = f
		goto d
	}
	tL = 0
	h2 = 258
	tM = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[181])))
	Mr = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[116])))
	Ms = m.Env.PyDict_SetItem(m, aj, Mq, Mr)
	a = m.M
	if Ms < tL {
		wL = tL
		goto c3
	}
	tN = 0
	tO = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[183])))
	Mu = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[116])))
	Mv = m.Env.PyDict_SetItem(m, aj, Mt, Mu)
	a = m.M
	if Mv < tN {
		wL = tN
		goto c3
	}
	tP = 0
	tQ = m.G1
	Mw = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[184])))
	Mx = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[116])))
	My = m.Env.PyDict_SetItem(m, aj, Mw, Mx)
	a = m.M
	if My < tP {
		bG = h2
		bH = aj
		bI = tP
		goto x
	}
	gx = 0
	eZ = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[240])))
	MA = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[164])))
	MB = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[91])))
	MC = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[241])))
	aP = Fn7339(m, eZ+750464, gx, Mz, gx, MA, MB, MC)
	a = m.M
	if aP == gx {
		bG = h2
		bH = aj
		bI = gx
		goto x
	}
	MD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+76)) = aj
	e0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e0 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = e0 + 1
	if e0 == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = e0
	if e0 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
ah:
	ME = *(*int32)(unsafe.Add(a, uint32(f)+4))
	MF = m.G10
	MG = m.G1
	tR = *(*int32)(unsafe.Add(a, uint32(MG)+uint32(_consts[242])))
	if ME != MF {
		goto fx
	}
	MH = m.Env.PyDict_SetItem(m, f, tR, aP)
	a = m.M
	tS = MH
fy:
	tT = 0
	if tT <= tS {
		goto fz
	}
	N = 258
	O = tT
	P = aP
	Q = f
	goto g
c3:
	wM = 0
	ix = h2
	iy = aj
	iz = wM
	iA = wM
	iB = wL
	iC = f
	goto Y
x:
	gV = 0
	iD = bG
	iE = bH
	iF = gV
	iG = bI
	iH = gV
	iI = gV
	iJ = gV
	iK = f
	goto aE
fx:
	MI = m.Env.PyObject_SetItem(m, f, tR, aP)
	a = m.M
	tS = MI
	goto fy
fz:
	tU = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < tU {
		goto c4
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = tV
	if tV != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
c4:
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		l = 262
		n = 0
		o = f
		goto d
	}
	tW = 0
	h3 = 262
	tX = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[243])))
	MK = *(*int32)(unsafe.Add(a, uint32(tX)+uint32(_consts[244])))
	ML = m.Env.PyDict_SetItem(m, ar, MJ, MK)
	a = m.M
	if ML < tW {
		N = h3
		O = tW
		P = ar
		Q = f
		goto g
	}
	tY = 0
	tZ = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[184])))
	MN = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[116])))
	MO = m.Env.PyDict_SetItem(m, ar, MM, MN)
	a = m.M
	if MO < tY {
		N = h3
		O = tY
		P = ar
		Q = f
		goto g
	}
	gy = 0
	e1 = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[245])))
	MQ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[164])))
	MR = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[91])))
	MS = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[246])))
	aQ = Fn7339(m, e1+750480, gy, MP, gy, MQ, MR, MS)
	a = m.M
	if aQ == gy {
		N = h3
		O = gy
		P = ar
		Q = f
		goto g
	}
	MT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+76)) = ar
	e2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < e2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = e2 + 1
	if e2 == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = e2
	if e2 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ai:
	MU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	MV = m.G10
	MW = m.G1
	t0 = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[247])))
	if MU != MV {
		goto fA
	}
	MX = m.Env.PyDict_SetItem(m, f, t0, aQ)
	a = m.M
	t1 = MX
fB:
	t2 = 0
	if t2 <= t1 {
		goto fC
	}
	bJ = 262
	bK = aQ
	bL = t2
	bM = f
	goto w
fA:
	MY = m.Env.PyObject_SetItem(m, f, t0, aQ)
	a = m.M
	t1 = MY
	goto fB
fC:
	t3 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < t3 {
		goto c5
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = t4
	if t4 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
c5:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		l = 265
		n = 0
		o = f
		goto d
	}
	t5 = 0
	gz = 265
	t6 = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[248])))
	M0 = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[244])))
	M1 = m.Env.PyDict_SetItem(m, af, MZ, M0)
	a = m.M
	if M1 < t5 {
		bG = gz
		bH = af
		bI = t5
		goto x
	}
	t7 = 0
	t8 = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[249])))
	M3 = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[116])))
	M4 = m.Env.PyDict_SetItem(m, af, M2, M3)
	a = m.M
	if M4 < t7 {
		bG = gz
		bH = af
		bI = t7
		goto x
	}
	t9 = 0
	ua = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[184])))
	M6 = *(*int32)(unsafe.Add(a, uint32(ua)+uint32(_consts[185])))
	M7 = m.Env.PyDict_SetItem(m, af, M5, M6)
	a = m.M
	if M7 < t9 {
		bG = gz
		bH = af
		bI = t9
		goto x
	}
	gA = 0
	e3 = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[250])))
	M9 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[164])))
	Na = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[91])))
	Nb = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[251])))
	aR = Fn7339(m, e3+750496, gA, M8, gA, M9, Na, Nb)
	a = m.M
	if aR == gA {
		bG = gz
		bH = af
		bI = gA
		goto x
	}
	Nc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+76)) = af
	e4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < e4 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = e4 + 1
	if e4 == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = e4
	if e4 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
aj:
	Nd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Ne = m.G10
	Nf = m.G1
	ub = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[252])))
	if Nd != Ne {
		goto fD
	}
	Ng = m.Env.PyDict_SetItem(m, f, ub, aR)
	a = m.M
	uc = Ng
fE:
	ud = 0
	if ud <= uc {
		goto fF
	}
	N = 265
	O = ud
	P = aR
	Q = f
	goto g
fD:
	Nh = m.Env.PyObject_SetItem(m, f, ub, aR)
	a = m.M
	uc = Nh
	goto fE
fF:
	ue = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ue {
		goto c6
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = uf
	if uf != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
c6:
	as = m.Env.PyDict_New(m)
	a = m.M
	if as == 0 {
		l = 268
		n = 0
		o = f
		goto d
	}
	ug = 0
	h4 = 268
	uh = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[253])))
	Nj = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[116])))
	Nk = m.Env.PyDict_SetItem(m, as, Ni, Nj)
	a = m.M
	if Nk < ug {
		N = h4
		O = ug
		P = as
		Q = f
		goto g
	}
	ui = 0
	uj = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[184])))
	Nm = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[217])))
	Nn = m.Env.PyDict_SetItem(m, as, Nl, Nm)
	a = m.M
	if Nn < ui {
		N = h4
		O = ui
		P = as
		Q = f
		goto g
	}
	gB = 0
	e5 = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[254])))
	Np = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[164])))
	Nq = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[91])))
	Nr = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[255])))
	aS = Fn7339(m, e5+750512, gB, No, gB, Np, Nq, Nr)
	a = m.M
	if aS == gB {
		N = h4
		O = gB
		P = as
		Q = f
		goto g
	}
	Ns = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+76)) = as
	e6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < e6 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = e6 + 1
	if e6 == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = e6
	if e6 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ak:
	Nt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Nu = m.G10
	Nv = m.G1
	uk = *(*int32)(unsafe.Add(a, uint32(Nv)+uint32(_consts[256])))
	if Nt != Nu {
		goto fG
	}
	Nw = m.Env.PyDict_SetItem(m, f, uk, aS)
	a = m.M
	ul = Nw
fH:
	um = 0
	if um <= ul {
		goto fI
	}
	bJ = 268
	bK = aS
	bL = um
	bM = f
	goto w
fG:
	Nx = m.Env.PyObject_SetItem(m, f, uk, aS)
	a = m.M
	ul = Nx
	goto fH
fI:
	un = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < un {
		goto c7
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = uo
	if uo != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
c7:
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		l = 271
		n = 0
		o = f
		goto d
	}
	up = 0
	uq = 271
	ur = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[184])))
	Nz = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[257])))
	NA = m.Env.PyDict_SetItem(m, aT, Ny, Nz)
	a = m.M
	if NA < up {
		bG = uq
		bH = aT
		bI = up
		goto x
	}
	gC = 0
	e7 = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[258])))
	NC = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[164])))
	ND = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[91])))
	NE = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[259])))
	aU = Fn7339(m, e7+750528, gC, NB, gC, NC, ND, NE)
	a = m.M
	if aU == gC {
		bG = uq
		bH = aT
		bI = gC
		goto x
	}
	NF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+76)) = aT
	e8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < e8 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = e8 + 1
	if e8 == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = e8
	if e8 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
al:
	NG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	NH = m.G10
	NI = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[260])))
	if NG != NH {
		goto fJ
	}
	NJ = m.Env.PyDict_SetItem(m, f, us, aU)
	a = m.M
	ut = NJ
fK:
	uu = 0
	if uu <= ut {
		goto fL
	}
	N = 271
	O = uu
	P = aU
	Q = f
	goto g
fJ:
	NK = m.Env.PyObject_SetItem(m, f, us, aU)
	a = m.M
	ut = NK
	goto fK
fL:
	uv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < uv {
		goto c8
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = uw
	if uw != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
c8:
	at = m.Env.PyDict_New(m)
	a = m.M
	if at == 0 {
		l = 274
		n = 0
		o = f
		goto d
	}
	ux = 0
	h5 = 274
	uy = m.G1
	NL = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[261])))
	NM = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[116])))
	NN = m.Env.PyDict_SetItem(m, at, NL, NM)
	a = m.M
	if NN < ux {
		N = h5
		O = ux
		P = at
		Q = f
		goto g
	}
	uz = 0
	uA = m.G1
	NO = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[184])))
	NP = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[257])))
	NQ = m.Env.PyDict_SetItem(m, at, NO, NP)
	a = m.M
	if NQ < uz {
		N = h5
		O = uz
		P = at
		Q = f
		goto g
	}
	gD = 0
	e9 = m.G1
	NR = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[262])))
	NS = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[164])))
	NT = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[91])))
	NU = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[263])))
	aV = Fn7339(m, e9+750544, gD, NR, gD, NS, NT, NU)
	a = m.M
	if aV == gD {
		N = h5
		O = gD
		P = at
		Q = f
		goto g
	}
	NV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+76)) = at
	fa = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fa {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fa + 1
	if fa == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = fa
	if fa != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	NW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	NX = m.G10
	NY = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(NY)+uint32(_consts[264])))
	if NW != NX {
		goto fM
	}
	NZ = m.Env.PyDict_SetItem(m, f, uB, aV)
	a = m.M
	uC = NZ
fN:
	uD = 0
	if uD <= uC {
		goto fO
	}
	bJ = 274
	bK = aV
	bL = uD
	bM = f
	goto w
fM:
	N0 = m.Env.PyObject_SetItem(m, f, uB, aV)
	a = m.M
	uC = N0
	goto fN
fO:
	uE = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < uE {
		goto c9
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = uF
	if uF != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
c9:
	uG = m.G1
	N1 = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[162])))
	N2 = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[94])))
	cw = Fn7341(m, N1, N2, f)
	a = m.M
	if cw == 0 {
		l = 252
		n = 0
		o = f
		goto d
	}
	N3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	uH = 0
	uI = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[91])))
	N5 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[162])))
	N6 = m.Env.PyDict_SetItem(m, N4, N5, cw)
	a = m.M
	if !(uH <= N6) {
		bJ = 252
		bK = cw
		bL = uH
		bM = f
		goto w
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < uJ {
		goto da
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = uK
	if uK != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
da:
	uL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < uL {
		goto db
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = uM
	if uM != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
db:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		d = 1
		c = b
		e = 278
		goto a
	}
	uN = 0
	dM = 278
	uO = m.G1
	N7 = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[237])))
	N8 = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[190])))
	N9 = m.Env.PyDict_SetItem(m, K, N7, N8)
	a = m.M
	if N9 < uN {
		B = dM
		C = K
		D = uN
		goto e
	}
	uP = 0
	uQ = m.G1
	Oa = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[211])))
	Ob = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[265])))
	Oc = m.Env.PyDict_SetItem(m, K, Oa, Ob)
	a = m.M
	if Oc < uP {
		B = dM
		C = K
		D = uP
		goto e
	}
	uR = 0
	uS = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[212])))
	Oe = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[217])))
	Of = m.Env.PyDict_SetItem(m, K, Od, Oe)
	a = m.M
	if Of < uR {
		B = dM
		C = K
		D = uR
		goto e
	}
	uT = 0
	uU = m.G1
	Og = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[266])))
	Oh = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[244])))
	Oi = m.Env.PyDict_SetItem(m, K, Og, Oh)
	a = m.M
	if Oi < uT {
		B = dM
		C = K
		D = uT
		goto e
	}
	uV = 0
	uW = m.G1
	Oj = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[184])))
	Ok = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[185])))
	Ol = m.Env.PyDict_SetItem(m, K, Oj, Ok)
	a = m.M
	if Ol < uV {
		B = dM
		C = K
		D = uV
		goto e
	}
	gE = 0
	fb = m.G1
	Om = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[267])))
	On = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[164])))
	Oo = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[91])))
	Op = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[268])))
	bw = Fn7339(m, fb+750560, gE, Om, gE, On, Oo, Op)
	a = m.M
	if bw == gE {
		B = dM
		C = K
		D = gE
		goto e
	}
	Oq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+76)) = K
	fc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fc {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fc + 1
	if fc == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = fc
	if fc != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
an:
	uX = 0
	uY = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[91])))
	Os = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[267])))
	Ot = m.Env.PyDict_SetItem(m, Or, Os, bw)
	a = m.M
	if uX <= Ot {
		goto fP
	}
	Y = 278
	Z = bw
	aa = uX
	ab = 0
	goto j
e:
	fx = 0
	bN = g
	bO = b
	bP = B
	bQ = fx
	bR = fx
	bS = fx
	bT = fx
	bU = fx
	bV = C
	bW = D
	goto A
fP:
	uZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < uZ {
		goto dc
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = u0
	if u0 != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
dc:
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		d = 1
		c = b
		e = 366
		goto a
	}
	u1 = 0
	h6 = 366
	u2 = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[189])))
	Ov = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[229])))
	Ow = m.Env.PyDict_SetItem(m, au, Ou, Ov)
	a = m.M
	if Ow < u1 {
		gS = h6
		gT = au
		gU = u1
		goto P
	}
	u3 = 0
	u4 = m.G1
	Ox = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[184])))
	Oy = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[191])))
	Oz = m.Env.PyDict_SetItem(m, au, Ox, Oy)
	a = m.M
	if Oz < u3 {
		gS = h6
		gT = au
		gU = u3
		goto P
	}
	gF = 0
	fd = m.G1
	OA = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[269])))
	OB = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[164])))
	OC = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[91])))
	OD = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[270])))
	bx = Fn7339(m, fd+750576, gF, OA, gF, OB, OC, OD)
	a = m.M
	if bx == gF {
		gS = h6
		gT = au
		gU = gF
		goto P
	}
	OE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = au
	fe = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fe {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fe + 1
	if fe == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = fe
	if fe != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ao:
	u5 = 0
	u6 = m.G1
	OF = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[91])))
	OG = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[269])))
	OH = m.Env.PyDict_SetItem(m, OF, OG, bx)
	a = m.M
	if u5 <= OH {
		goto fQ
	}
	l = 366
	n = u5
	o = bx
	goto d
P:
	wK = 0
	ic = gS
	id = gT
	ie = gU
	ig = wK
	ih = wK
	goto ae
fQ:
	u7 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < u7 {
		goto dd
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = u8
	if u8 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dd:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		d = 1
		c = b
		e = 370
		goto a
	}
	u9 = 0
	gG = 370
	va = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[189])))
	OJ = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[195])))
	OK = m.Env.PyDict_SetItem(m, ag, OI, OJ)
	a = m.M
	if OK < u9 {
		B = gG
		C = ag
		D = u9
		goto e
	}
	vb = 0
	vc = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[196])))
	OM = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[116])))
	ON = m.Env.PyDict_SetItem(m, ag, OL, OM)
	a = m.M
	if ON < vb {
		B = gG
		C = ag
		D = vb
		goto e
	}
	vd = 0
	ve = m.G1
	OO = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[184])))
	OP = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[197])))
	OQ = m.Env.PyDict_SetItem(m, ag, OO, OP)
	a = m.M
	if OQ < vd {
		B = gG
		C = ag
		D = vd
		goto e
	}
	gH = 0
	ff = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[271])))
	OS = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[164])))
	OT = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[91])))
	OU = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[272])))
	by = Fn7339(m, ff+750592, gH, OR, gH, OS, OT, OU)
	a = m.M
	if by == gH {
		B = gG
		C = ag
		D = gH
		goto e
	}
	OV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+76)) = ag
	fg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fg {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fg + 1
	if fg == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = fg
	if fg != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ap:
	vf = 0
	vg = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[91])))
	OX = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[271])))
	OY = m.Env.PyDict_SetItem(m, OW, OX, by)
	a = m.M
	if !(vf <= OY) {
		Y = 370
		Z = by
		aa = vf
		ab = 0
		goto j
	}
	vh = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < vh {
		goto de
	}
	vi = vh + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = vi
	if vi != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
de:
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		d = 1
		c = b
		e = 383
		goto a
	}
	vj = 0
	dN = 383
	vk = m.G1
	OZ = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[237])))
	O0 = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[190])))
	O1 = m.Env.PyDict_SetItem(m, L, OZ, O0)
	a = m.M
	if O1 < vj {
		gS = dN
		gT = L
		gU = vj
		goto P
	}
	vl = 0
	vm = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[211])))
	O3 = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[273])))
	O4 = m.Env.PyDict_SetItem(m, L, O2, O3)
	a = m.M
	if O4 < vl {
		S = dN
		T = L
		U = vl
		goto i
	}
	vn = 0
	vo = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[266])))
	O6 = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[274])))
	O7 = m.Env.PyDict_SetItem(m, L, O5, O6)
	a = m.M
	if O7 < vn {
		S = dN
		T = L
		U = vn
		goto i
	}
	vp = 0
	vq = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[184])))
	O9 = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[275])))
	Pa = m.Env.PyDict_SetItem(m, L, O8, O9)
	a = m.M
	if Pa < vp {
		S = dN
		T = L
		U = vp
		goto i
	}
	gI = 0
	fh = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[152])))
	Pc = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[164])))
	Pd = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[91])))
	Pe = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[276])))
	ah = Fn7339(m, fh+750608, gI, Pb, gI, Pc, Pd, Pe)
	a = m.M
	if ah == gI {
		S = dN
		T = L
		U = gI
		goto i
	}
	Pf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ah)
	a = m.M
	h7 = 0
	Pg = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[277])))
	vr = m.Env.PyObject_CallObject(m, Ph, h7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+56)) = vr
	if vr != 0 {
		goto fR
	}
	vs = 0
	ix = dN
	iy = L
	iz = h7
	iA = vs
	iB = vs
	iC = ah
	goto Y
i:
	wJ = 0
	ic = S
	id = T
	ie = U
	ig = wJ
	ih = wJ
	goto ae
fR:
	Pi = m.G1
	Pj = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[132])))
	vt = Fn7335(m, Pj)
	a = m.M
	if vt == 0 {
		bJ = 385
		bK = L
		bL = h7
		bM = ah
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+76)) = L
	Pk = *(*int32)(unsafe.Add(a, uint32(ah)+56))
	*(*int32)(unsafe.Add(a, uint32(Pk)+8)) = vt
	Pl = m.G2
	*(*int32)(unsafe.Add(a, uint32(ah)+72)) = Pl + 4022
	fi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fi {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = fi + 1
	if fi == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = fi
	if fi != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aq:
	h8 = 0
	vu = m.G1
	Pm = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[91])))
	Pn = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[152])))
	Po = m.Env.PyDict_SetItem(m, Pm, Pn, ah)
	a = m.M
	if !(h8 <= Po) {
		l = 383
		n = h8
		o = ah
		goto d
	}
	vv = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < vv {
		goto df
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = vw
	if vw != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
df:
	Pp = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(Pp)+uint32(_consts[109])))
	bz = Fn7335(m, Pq)
	a = m.M
	if bz == 0 {
		d = 1
		c = b
		e = 422
		goto a
	}
	Pr = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(Pr)+uint32(_consts[203])))
	Ps = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	vy = *(*int32)(unsafe.Add(a, uint32(Ps)+72))
	if vy == 0 {
		goto fS
	}
	Pt = m.T0[vy].(func(*base.Module, int32, int32) int32)(m, bz, vx)
	a = m.M
	cx = Pt
fT:
	if cx != 0 {
		goto fU
	}
	l = 422
	n = h8
	o = bz
	goto d
fS:
	Pu = m.Env.PyObject_GetAttr(m, bz, vx)
	a = m.M
	cx = Pu
	goto fT
fU:
	vz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < vz {
		goto dg
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = vA
	if vA != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
dg:
	vB = 0
	Pv = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[278])))
	Px = m.Env.PyObject_RichCompare(m, cx, Pw, int32(5))
	a = m.M
	vC = Fn7344(m, Px)
	a = m.M
	if !(vB <= vC) {
		Y = 422
		Z = cx
		aa = vB
		ab = 0
		goto j
	}
	vD = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < vD {
		goto dh
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = vE
	if vE != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
dh:
	j = m.Env.PyDict_New(m)
	a = m.M
	if vC == 0 {
		goto fV
	}
	if j != 0 {
		goto fW
	}
	d = 1
	c = b
	e = 424
	goto a
Q:
	fw = 0
	bN = g
	bO = b
	bP = 429
	bQ = fw
	bR = fw
	bS = fw
	bT = fw
	bU = fw
	bV = j
	bW = gR
	goto A
G:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av != 0 {
		goto fX
	}
	d = 1
	c = b
	e = 433
	goto a
di:
	m.Env.X_Py_Dealloc(m, vZ)
	a = m.M
	goto G
fV:
	if j != 0 {
		goto fY
	}
	d = 1
	c = b
	e = 429
	goto a
fW:
	vF = 0
	gJ = 424
	vG = m.G1
	Py = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[279])))
	Pz = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[280])))
	PA = m.Env.PyDict_SetItem(m, j, Py, Pz)
	a = m.M
	if PA < vF {
		S = gJ
		T = j
		U = vF
		goto i
	}
	vH = 0
	vI = m.G1
	PB = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[281])))
	PC = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[244])))
	PD = m.Env.PyDict_SetItem(m, j, PB, PC)
	a = m.M
	if PD < vH {
		S = gJ
		T = j
		U = vH
		goto i
	}
	vJ = 0
	vK = m.G1
	PE = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[184])))
	PF = *(*int32)(unsafe.Add(a, uint32(vK)+uint32(_consts[217])))
	PG = m.Env.PyDict_SetItem(m, j, PE, PF)
	a = m.M
	if PG < vJ {
		S = gJ
		T = j
		U = vJ
		goto i
	}
	gK = 0
	fj = m.G1
	PH = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[282])))
	PI = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[164])))
	PJ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[91])))
	PK = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[283])))
	bA = Fn7339(m, fj+750624, gK, PH, gK, PI, PJ, PK)
	a = m.M
	if bA == gK {
		S = gJ
		T = j
		U = gK
		goto i
	}
	PL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+76)) = j
	fk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fk {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fk + 1
	if fk == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fk
	if fk != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ar:
	vL = 0
	vM = m.G1
	PM = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[91])))
	PN = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[282])))
	PO = m.Env.PyDict_SetItem(m, PM, PN, bA)
	a = m.M
	if !(vL <= PO) {
		l = 424
		n = vL
		o = bA
		goto d
	}
	vN = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < vN {
		goto G
	}
	vO = vN + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = vO
	if vO == 0 {
		vZ = bA
		goto di
	}
	goto G
fY:
	vP = 0
	vQ = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[279])))
	PQ = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[280])))
	PR = m.Env.PyDict_SetItem(m, j, PP, PQ)
	a = m.M
	if PR < vP {
		gR = vP
		goto Q
	}
	vR = 0
	vS = m.G1
	PS = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[281])))
	PT = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[244])))
	PU = m.Env.PyDict_SetItem(m, j, PS, PT)
	a = m.M
	if PU < vR {
		gR = vR
		goto Q
	}
	vT = 0
	vU = m.G1
	PV = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[184])))
	PW = *(*int32)(unsafe.Add(a, uint32(vU)+uint32(_consts[217])))
	PX = m.Env.PyDict_SetItem(m, j, PV, PW)
	a = m.M
	if PX < vT {
		gR = vT
		goto Q
	}
	gL = 0
	fl = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[282])))
	PZ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[164])))
	P0 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[91])))
	P1 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[284])))
	bB = Fn7339(m, fl+750640, gL, PY, gL, PZ, P0, P1)
	a = m.M
	if bB == gL {
		gR = gL
		goto Q
	}
	P2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = j
	fm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fm {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fm + 1
	if fm == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fm
	if fm != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
as:
	vV = 0
	vW = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[91])))
	P4 = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[282])))
	P5 = m.Env.PyDict_SetItem(m, P3, P4, bB)
	a = m.M
	if !(vV <= P5) {
		Y = 429
		Z = bB
		aa = vV
		ab = 0
		goto j
	}
	vX = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < vX {
		goto G
	}
	vY = vX + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = vY
	if vY != 0 {
		goto G
	}
	vZ = bB
	goto di
fX:
	v0 = 0
	h9 = 433
	v1 = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[285])))
	P7 = *(*int32)(unsafe.Add(a, uint32(v1)+uint32(_consts[280])))
	P8 = m.Env.PyDict_SetItem(m, av, P6, P7)
	a = m.M
	if P8 < v0 {
		S = h9
		T = av
		U = v0
		goto i
	}
	v2 = 0
	v3 = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[184])))
	Qa = *(*int32)(unsafe.Add(a, uint32(v3)+uint32(_consts[185])))
	Qb = m.Env.PyDict_SetItem(m, av, P9, Qa)
	a = m.M
	if Qb < v2 {
		S = h9
		T = av
		U = v2
		goto i
	}
	gM = 0
	fn = m.G1
	Qc = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[286])))
	Qd = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[164])))
	Qe = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[91])))
	Qf = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[287])))
	bC = Fn7339(m, fn+750656, gM, Qc, gM, Qd, Qe, Qf)
	a = m.M
	if bC == gM {
		S = h9
		T = av
		U = gM
		goto i
	}
	Qg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = av
	fo = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fo {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fo + 1
	if fo == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = fo
	if fo != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
at:
	v4 = 0
	v5 = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[91])))
	Qi = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[286])))
	Qj = m.Env.PyDict_SetItem(m, Qh, Qi, bC)
	a = m.M
	if !(v4 <= Qj) {
		l = 433
		n = v4
		o = bC
		goto d
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < v6 {
		goto dj
	}
	v7 = v6 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = v7
	if v7 != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
dj:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		d = 1
		c = b
		e = 455
		goto a
	}
	v8 = 0
	fp = 455
	v9 = m.G1
	Qk = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[285])))
	Ql = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[280])))
	Qm = m.Env.PyDict_SetItem(m, R, Qk, Ql)
	a = m.M
	if Qm < v8 {
		B = fp
		C = R
		D = v8
		goto e
	}
	wa = 0
	wb = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[243])))
	Qo = *(*int32)(unsafe.Add(a, uint32(wb)+uint32(_consts[244])))
	Qp = m.Env.PyDict_SetItem(m, R, Qn, Qo)
	a = m.M
	if Qp < wa {
		B = fp
		C = R
		D = wa
		goto e
	}
	wc = 0
	wd = m.G1
	Qq = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[232])))
	Qr = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[116])))
	Qs = m.Env.PyDict_SetItem(m, R, Qq, Qr)
	a = m.M
	if Qs < wc {
		B = fp
		C = R
		D = wc
		goto e
	}
	we = 0
	wf = m.G1
	Qt = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[184])))
	Qu = *(*int32)(unsafe.Add(a, uint32(wf)+uint32(_consts[185])))
	Qv = m.Env.PyDict_SetItem(m, R, Qt, Qu)
	a = m.M
	if Qv < we {
		B = fp
		C = R
		D = we
		goto e
	}
	gN = 0
	fq = m.G1
	Qw = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[288])))
	Qx = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[164])))
	Qy = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[91])))
	Qz = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[289])))
	bD = Fn7339(m, fq+750672, gN, Qw, gN, Qx, Qy, Qz)
	a = m.M
	if bD == gN {
		B = fp
		C = R
		D = gN
		goto e
	}
	QA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = R
	fr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fr {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fr + 1
	if fr == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = fr
	if fr != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
au:
	wg = 0
	wh = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[91])))
	QC = *(*int32)(unsafe.Add(a, uint32(wh)+uint32(_consts[288])))
	QD = m.Env.PyDict_SetItem(m, QB, QC, bD)
	a = m.M
	if !(wg <= QD) {
		Y = 455
		Z = bD
		aa = wg
		ab = 0
		goto j
	}
	wi = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < wi {
		goto dk
	}
	wj = wi + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = wj
	if wj != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
dk:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		d = 1
		c = b
		e = 468
		goto a
	}
	wk = 0
	ia = 468
	wl = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[215])))
	QF = *(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[273])))
	QG = m.Env.PyDict_SetItem(m, aw, QE, QF)
	a = m.M
	if QG < wk {
		S = ia
		T = aw
		U = wk
		goto i
	}
	wm = 0
	wn = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[184])))
	QI = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[217])))
	QJ = m.Env.PyDict_SetItem(m, aw, QH, QI)
	a = m.M
	if QJ < wm {
		S = ia
		T = aw
		U = wm
		goto i
	}
	gO = 0
	fs = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[153])))
	QL = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[164])))
	QM = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[91])))
	QN = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[290])))
	bE = Fn7339(m, fs+750688, gO, QK, gO, QL, QM, QN)
	a = m.M
	if bE == gO {
		S = ia
		T = aw
		U = gO
		goto i
	}
	QO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = aw
	ft = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ft {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ft + 1
	if ft == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ft
	if ft != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
av:
	wo = 0
	wp = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[91])))
	QQ = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[153])))
	QR = m.Env.PyDict_SetItem(m, QP, QQ, bE)
	a = m.M
	if !(wo <= QR) {
		w7 = 468
		w8 = 0
		w9 = wo
		xa = bE
		goto es
	}
	wq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < wq {
		goto dl
	}
	wr = wq + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = wr
	if wr != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
dl:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		d = 1
		c = b
		e = 497
		goto a
	}
	ws = 0
	gP = 497
	wt = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[237])))
	QT = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[190])))
	QU = m.Env.PyDict_SetItem(m, ai, QS, QT)
	a = m.M
	if QU < ws {
		B = gP
		C = ai
		D = ws
		goto e
	}
	wu = 0
	wv = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[211])))
	QW = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[265])))
	QX = m.Env.PyDict_SetItem(m, ai, QV, QW)
	a = m.M
	if QX < wu {
		B = gP
		C = ai
		D = wu
		goto e
	}
	ww = 0
	wx = m.G1
	QY = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[184])))
	QZ = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[191])))
	Q0 = m.Env.PyDict_SetItem(m, ai, QY, QZ)
	a = m.M
	if Q0 < ww {
		B = gP
		C = ai
		D = ww
		goto e
	}
	gQ = 0
	fu = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[154])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[164])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[91])))
	Q4 = *(*int32)(unsafe.Add(a, uint32(fu)+uint32(_consts[291])))
	bF = Fn7339(m, fu+750704, gQ, Q1, gQ, Q2, Q3, Q4)
	a = m.M
	if bF == gQ {
		B = gP
		C = ai
		D = gQ
		goto e
	}
	Q5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = ai
	fv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fv {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fv + 1
	if fv == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = fv
	if fv != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aw:
	wy = 0
	wz = m.G1
	Q6 = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[91])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[154])))
	Q8 = m.Env.PyDict_SetItem(m, Q6, Q7, bF)
	a = m.M
	if wy <= Q8 {
		goto fZ
	}
	wG = 497
	wH = bF
	wI = wy
f0:
	Y = wG
	Z = wH
	aa = 0
	ab = wI
	goto j
fZ:
	wA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < wA {
		goto dm
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = wB
	if wB != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
dm:
	dO = m.Env.PyDict_New(m)
	a = m.M
	if dO == 0 {
		goto f
	}
	wC = 0
	wD = m.G1
	Q9 = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[91])))
	Ra = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[292])))
	Rb = m.Env.PyDict_SetItem(m, Q9, Ra, dO)
	a = m.M
	if !(wC <= Rb) {
		wG = 1
		wH = dO
		wI = wC
		goto f0
	}
	wE = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < wE {
		a0 = b
		goto v
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = wF
	if wF != 0 {
		a0 = b
		goto v
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
	a0 = b
	goto v
dq:
	Rj = m.Env.PyErr_Occurred(m)
	a = m.M
	if Rj != 0 {
		a0 = c
		goto v
	}
	Rk = m.G1
	Rl = m.G3
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)))
	m.Env.PyErr_SetString(m, Rm, Rk+18486)
	a = m.M
	a0 = c
	goto v
ds:
	yi = 0
	goto dt
}
