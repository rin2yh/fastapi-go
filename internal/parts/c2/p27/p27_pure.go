//go:build !arm64 && !amd64

package p27

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p26"
	"unsafe"
)

func Fn5334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	var GX, GY, GZ, G2, tf, G3, G6, kq, tg, G7, f1, f2, f3, G8, Ha, Hb int32
	var th, bv, aw, kr, dT, Hc, ti, Hd, tj, He, Hf, bw, tk, tl, Hg, ks int32
	var f4, Hh, Hi, aG, kt, Hj, tm, Hk, Hl, Hm, Hn, Ho, Hp, Hq, Hr, Hs int32
	var Ht, Hu, dU, ku, tn, to, y, z, Hv, tp, Hw, tq, Hx, Hy, aH, tr int32
	var ts, Hz, tt, tu, HA, kv, HB, HC, HD, tv, tw, kw, f5, HE, HF, HG int32
	var dV, f6, HH, tx, HI, ty, HJ, HK, kx, ky, tz, tA, tB, kz, HL, HM int32
	var kA, dW, tC, tD, kB, kC, kD, tE, tF, cn, f7, f8, HN, HO, dX, tG int32
	var HP, tH, HQ, HR, kE, tI, tJ, tK, kF, tL, tM, tN, tO, kG, tP, tQ int32
	var kH, tR, HS, tS, kI, HT, tT, HU, HV, f9, tU, HW, kJ, HX, HY, HZ int32
	var H0, kK, tV, tW, tX, ga, tY, tZ, t0, gb, dY, H1, H2, H3, H4, co int32
	var H5, H6, H7, dZ, t1, H8, t2, H9, Ia, Ib, Ic, kL, t3, t4, t5, t6 int32
	var kM, t7, t8, t9, A, ua, kN, Id, Ie, ub, If, Ig, uc, gc, ud, Ih int32
	var Ii, a5, Ij, ue, Ik, uf, Il, Im, kO, ug, uh, In, ui, Io, uj, Ip int32
	var Iq, ax, gd, uk, ul, Ir, um, kP, Is, un, It, Iu, d0, uo, kQ, Iv int32
	var up, Iw, Ix, Iy, kR, Iz, IA, bx, kS, uq, ur, us, IB, IC, ge, ut int32
	var ID, uu, kT, kU, uv, IE, uw, kV, IF, ux, IG, IH, cp, uy, II, IJ int32
	var IK, uz, kW, IL, uA, uB, IM, IN, kX, uC, uD, uE, kY, kZ, uF, uG int32
	var IO, IP, E, uH, k0, IQ, IR, k1, k2, uI, uJ, k3, k4, k5, uK, uL int32
	var gf, gg, IS, IT, IU, a6, uM, IV, IW, IX, uN, uO, k6, uP, uQ, uR int32
	var uS, uT, uU, uV, k7, uW, uX, C, uY, d1, IY, IZ, aI, I0, uZ, k8 int32
	var I1, u0, I2, I3, aJ, u1, I4, u2, gh, I5, I6, cq, I7, u3, u4, I8 int32
	var I9, k9, cr, u5, u6, la, lb, u7, u8, by, gi, gj, Ja, Jb, Jc, u9 int32
	var va, vb, vc, lc, bz, vd, Jd, ve, ld, Je, vf, Jf, Jg, ay, vg, gk int32
	var Jh, Ji, Jj, vh, vi, F, vj, gl, gm, Jk, Jl, aK, Jm, Jn, cs, d2 int32
	var vk, vl, le, lf, vm, vn, bA, d3, gn, gp, Jo, Jp, Jq, vo, vp, lg int32
	var H, vq, vr, vs, Jr, vt, lh, Js, vu, Jt, Ju, V, vv, vw, Jv, vx int32
	var Jw, vy, Jx, Jy, gq, Jz, bB, vz, JA, JB, JC, li, vA, vB, vC, vD int32
	var vE, vF, lj, K, lk, ll, lm, JD, JE, a7, JF, vG, JG, vH, JH, JI int32
	var ln, vI, vJ, vK, d4, bC, lo, JJ, JK, a8, JL, vL, JM, vM, JN, JO int32
	var lp, vN, vO, lq, JP, JQ, lr, ls, vP, vQ, lt, lu, lv, vR, vS, gr int32
	var gs, JR, JS, JT, JU, gt, lw, vT, vU, ct, vV, JV, JW, vW, vX, lx int32
	var vY, JX, vZ, ly, lz, v0, v1, gu, d5, JY, JZ, v2, gv, J0, lA, v3 int32
	var lB, v4, v5, lC, gw, J1, lD, v6, J2, J3, J4, lE, v7, v8, J5, J6 int32
	var gx, v9, J7, wa, lF, J8, wb, J9, Ka, cu, lG, Kb, wc, Kc, wd, Kd int32
	var Ke, lH, lI, we, wf, wg, Kf, wh, lJ, Kg, wi, Kh, Ki, lK, lL, wj int32
	var wk, wl, lM, Kj, Kk, cv, lN, wm, wn, lO, lP, lQ, wo, wp, gy, d6 int32
	var gz, Kl, Km, Kn, d7, wq, Ko, wr, Kp, Kq, ws, wt, wu, wv, lR, ww int32
	var wx, lS, wy, wz, lT, wA, wB, lU, wC, wD, wE, az, wF, wG, lV, wH int32
	var Kr, wI, lW, Ks, wJ, Kt, Ku, bD, lX, wK, Kv, wL, gA, Kw, Kx, Ky int32
	var Kz, lY, wM, wN, wO, KA, lZ, KB, KC, KD, KE, l3, wP, wQ, cw, wR int32
	var wS, gB, KF, KG, d8, KH, KI, l4, l5, wT, wU, l6, l7, l8, wV, wW int32
	var gC, gD, KJ, KK, KL, KM, KN, KO, wX, l9, wY, wZ, w0, cx, w1, w2 int32
	var w3, KP, w4, ma, KQ, w5, KR, KS, bE, w6, KT, w7, mb, KU, KV, KW int32
	var KX, mc, w8, w9, gE, xa, KY, KZ, K0, K1, K2, d9, xb, xc, xd, xe int32
	var md, K3, K4, K5, K6, K7, ea, xf, xg, xh, xi, me, xj, mf, bF, xk int32
	var K8, xl, K9, xm, La, Lb, gF, mg, Lc, aL, aM, xn, xo, xp, xq, mh int32
	var gG, eb, aN, aO, aP, ec, mi, mj, mk, ml, xr, xs, cy, cz, cA, cB int32
	var gH, xt, Ld, Le, xu, xv, Lf, xw, mm, xx, xy, xz, Lg, Lh, cC, ed int32
	var xA, xB, mn, mo, xC, xD, a9, gI, ee, gJ, Li, xE, Lj, ef, xF, Lk int32
	var xG, Ll, mp, xH, xI, mq, xJ, xK, xL, xM, xN, xO, gK, mr, xP, xQ int32
	var xR, cD, cE, cF, cG, xS, xT, xU, cH, cI, cJ, cK, ba, xV, xW, xX int32
	var eg, eh, ei, xY, xZ, gL, gM, cL, cM, cN, aQ, k, v, l, n, o int32
	var p, q, r, s, t, u, w, x, Lm, bb, Ln, Lo, Lp, Lq, Lr, Ls int32
	var x0, Lt, Lu, Lv, ms, aA, x1, x2, mt, x3, x4, x5, Lw, Lx, Ly, Lz int32
	var LA, mu, x6, x7, x8, LB, LC, LD, LE, mv, LF, LG, LH, gN, gO, gP int32
	var gQ, gR, gS, gT, gU, gV, gW, LI, aR, LJ, LK, LL, LM, LN, LO, x9 int32
	var ya, LP, LQ, LR, mw, aS, yb, yc, mx, yd, ye, yf, LS, LT, LU, LV int32
	var LW, my, yg, yh, LX, LY, LZ, L0, mz, L7, L8, L9, Ma, cO, Mb, Mc int32
	var Md, Me, Mf, Mg, Mh, Mi, Mj, Mk, ej, yi, yj, yk, yl, Ml, mA, Mm int32
	var Mn, Mo, Mp, Mq, ek, el, em, en, eo, ep, eq, er, es, et, Mr, Ms int32
	var gX, ym, yn, Mt, mB, yo, yp, yq, yr, bG, ys, aT, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, yt, Mu, yu, mC, Mv, yv, Mw int32
	var Mx, bH, yw, yx, My, yy, mD, Mz, MA, MB, MC, mE, yz, yA, yB, yC int32
	var yD, yE, yF, W, yG, yH, yI, yJ, yK, aB, yL, R, yM, yN, yO, yP int32
	var yQ, yR, yS, yT, yU, yV, yW, yX, yY, yZ, y0, y1, eu, ev, y2, y3 int32
	var y4, y5, y6, y7, y8, aC, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR int32
	var bS, bT, bU, cP, bV, bW, MD, aU, ME, MF, MG, MH, MI, MJ, y9, MK int32
	var ML, MM, mF, aV, za, zb, mG, zc, zd, ze, MN, MO, MP, MQ, MR, mH int32
	var zf, zg, MS, MT, MU, MV, mI, MW, MX, mJ, MY, MZ, bX, bY, bZ, b0 int32
	var hb, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, M0 int32
	var zh, M1, zi, M2, M3, M4, zj, M5, M6, M7, M8, cQ, zk, zl, M9, zm int32
	var Na, zn, zo, O, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH int32
	var eI, mK, eJ, eK, zp, hc, zq, zr, zs, zt, zu, zv, Nb, Nc, hd, zw int32
	var zx, zy, zz, Nd, zA, Ne, zB, Nf, X, Y, c, Z, cf, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, he, zC, zD int32
	var zE, hf, zF, zG, zH, hg, zI, zJ, zK, hh, zL, zM, zN, hi, zO, zP int32
	var zQ, hj, zR, zS, zT, hk, zU, zV, zW, zX, Ng, Nh, Ni, hl, Nj, zY int32
	var Nk, Nl, Nm, zZ, Nn, No, Np, Nq, aq, z0, z1, mL, z2, z3, z4, Nr int32
	var Ns, Nt, Nu, Nv, mM, z5, z6, Nw, Nx, Ny, Nz, mN, z7, hm, z8, z9 int32
	var Aa, Ab, Ac, Ad, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int32
	var eX, eY, eZ, e0, e1, e2, e3, e4, hn, Ae, Af, Ag, ho, Ah, Ai, Aj int32
	var hp, Ak, Al, Am, An, hq, Ao, Ap, Aq, Ar, As, At, Au, Av, Aw, Ax int32
	var Ay, Az, AA, AB, AC, AD, AE, AF, AG, AH, AI, AJ, AK, AL, AM, AN int32
	var NA, NB, AO, NC, ND, NE, NF, cR, AP, AQ, AR, AS, cS, cT, cU, cV int32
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
	_, _, _, _ = BV, EW, GZ, Iy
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
	ds = *(*int32)(unsafe.Add(a, uint32(mT+940308+mU<<2)+uint32(_consts[2])))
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
	Fn4944(m, Bh+76007, hv, Bh+3579)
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
	BZ = m.G13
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
	hS = Fn4947(m, hR)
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
	B7 = m.G27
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
	Ca = Fn4931(m, B9, fa, fb)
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
	Cp = m.G27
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
	Cs = Fn4931(m, Cr, ff, fg)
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
	CO = m.G27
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
	CR = Fn4931(m, CQ, fn, fm)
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
	Nb = m.G1
	Nc = *(*int32)(unsafe.Add(a, uint32(Nb)+uint32(_consts[13])))
	hd = Fn4980(m, D, Nc)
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
	Fn4944(m, zX+76007, 1974, zX+3579)
	a = m.M
	Fn5254(m, dv, c+148, c+192, c+200)
	a = m.M
	Ng = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = Ng
	Nh = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Nh
	Ni = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = Ni
	hl = m.Env.PyTuple_FromArray(m, c+92, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = hl
	if hl == zW {
		goto av
	}
	Nj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	zY = *(*int32)(unsafe.Add(a, uint32(Nj)+64))
	if zY != 0 {
		goto eX
	}
	Nk = m.Env.PyObject_Call(m, i, hl, int32(0))
	a = m.M
	aq = Nk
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
	Nr = m.G22
	if aq == Nr {
		goto bt
	}
	Ns = m.G21
	if aq == Ns {
		goto bt
	}
	Nt = m.G5
	if aq != Nt {
		goto eY
	}
bt:
	Nu = m.G22
	mM = base.B2i32(aq == Nu)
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
	Nw = m.Env.PyThreadState_Get(m)
	a = m.M
	Nx = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Ny = *(*int32)(unsafe.Add(a, uint32(c)+192))
	Nz = *(*int32)(unsafe.Add(a, uint32(c)+200))
	Fn4969(m, Nw, Nx, Ny, Nz)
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
	NA = m.G1
	NB = m.Env.Py_EnterRecursiveCall(m, NA+12537)
	a = m.M
	if NB != 0 {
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
	NC = m.Env.PyErr_Occurred(m)
	a = m.M
	if NC != 0 {
		goto bw
	}
	ND = m.G1
	NE = m.G16
	NF = *(*int32)(unsafe.Add(a, uint32(NE)))
	m.Env.PyErr_SetString(m, NF, ND+50997)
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
	Fn4894(m, U)
	a = m.M
	Fn4894(m, dw)
	a = m.M
	Fn4894(m, bh)
	a = m.M
	M0 = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[13])))
	M1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	zi = *(*int32)(unsafe.Add(a, uint32(M1)+64))
	if zi != 0 {
		goto e4
	}
	M2 = m.Env.PyObject_Call(m, i, zh, int32(0))
	a = m.M
	cQ = M2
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
	M9 = m.G5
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
		eU = M9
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
	Na = m.G5
	if 1073741823 < zm {
		cS = bX
		cT = bY
		cU = bZ
		cV = b0
		cW = b1
		cX = b2
		cY = b3
		cZ = b4
		c0 = Na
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
	MD = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, MD)
	a = m.M
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aU
	ME = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn4894(m, ME)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aU
	MF = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4894(m, MF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aU
	MG = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn4894(m, MG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aU
	Fn4894(m, aU)
	a = m.M
	MH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn4894(m, MH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aU
	MI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn4894(m, MI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aU
	MJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4894(m, MJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	y9 = m.G1
	Fn4944(m, y9+76007, cP, y9+3579)
	a = m.M
	Fn5254(m, dy, b+200, b+192, b+148)
	a = m.M
	MK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = MK
	ML = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ML
	MM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = MM
	mF = m.Env.PyTuple_FromArray(m, b+92, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mF
	if mF == aU {
		goto aE
	}
	aV = Fn4980(m, D, mF)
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
	MN = m.G22
	if aV == MN {
		goto bC
	}
	MO = m.G21
	if aV == MO {
		goto bC
	}
	MP = m.G5
	if aV != MP {
		goto e5
	}
bC:
	MQ = m.G22
	mH = base.B2i32(aV == MQ)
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
	MS = m.Env.PyThreadState_Get(m)
	a = m.M
	MT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	MU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	MV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4969(m, MS, MT, MU, MV)
	a = m.M
	mI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mI
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mI
aE:
	Fn5258(m, dy, aW, dz, aX)
	a = m.M
	MW = m.G5
	X = bI
	Y = bJ
	c = b
	Z = d
	cf = as
	aa = bK
	ab = I
	ac = bL
	ad = bM
	ae = MW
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
	Mu = m.G1
	yu = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[10])))
	mC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Mv = *(*int32)(unsafe.Add(a, uint32(mC)+4))
	yv = *(*int32)(unsafe.Add(a, uint32(Mv)+72))
	if yv == 0 {
		goto e9
	}
	Mw = m.T0[yv].(func(*base.Module, int32, int32) int32)(m, mC, yu)
	a = m.M
	bH = Mw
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
	Fn4894(m, aW)
	a = m.M
	Fn4894(m, dz)
	a = m.M
	Fn4894(m, aX)
	a = m.M
	Mr = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[13])))
	gX = Fn4980(m, D, Ms)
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
	Mt = m.G5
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
	ae = Mt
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
	Ml = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4894(m, Ml)
	a = m.M
	mA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mA
	Mm = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn4894(m, Mm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mA
	Mn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn4894(m, Mn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mA
	Mo = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Mp = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Mq = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn5258(m, dE, Mo, Mp, Mq)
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
	Ma = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn4894(m, Ma)
	a = m.M
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cO
	Mb = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn4894(m, Mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cO
	Mc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4894(m, Mc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cO
	Md = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Me = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Mf = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5258(m, dH, Md, Me, Mf)
	a = m.M
	Mg = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn4894(m, Mg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cO
	Mh = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Fn4894(m, Mh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cO
	Mi = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn4894(m, Mi)
	a = m.M
	Mj = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[13])))
	ej = Fn4980(m, G, Mk)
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
	LI = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, LI)
	a = m.M
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = aR
	LJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn4894(m, LJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aR
	LK = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4894(m, LK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aR
	LL = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn4894(m, LL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aR
	Fn4894(m, aR)
	a = m.M
	LM = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn4894(m, LM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aR
	LN = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn4894(m, LN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aR
	LO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4894(m, LO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	x9 = 2000
	ya = m.G1
	Fn4944(m, ya+76007, x9, ya+3579)
	a = m.M
	Fn5254(m, dE, b+148, b+192, b+200)
	a = m.M
	LP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = LP
	LQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = LQ
	LR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = LR
	mw = m.Env.PyTuple_FromArray(m, b+92, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = mw
	if mw == aR {
		goto aG
	}
	aS = Fn4980(m, G, mw)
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
	LS = m.G22
	if aS == LS {
		goto bV
	}
	LT = m.G21
	if aS == LT {
		goto bV
	}
	LU = m.G5
	if aS != LU {
		goto ff
	}
bV:
	LV = m.G22
	my = base.B2i32(aS == LV)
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
	LX = m.Env.PyThreadState_Get(m)
	a = m.M
	LY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	LZ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	L0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn4969(m, LX, LY, LZ, L0)
	a = m.M
	mz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mz
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mz
aG:
	L7 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	L8 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	L9 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn5258(m, dE, L7, L8, L9)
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
	Lm = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, Lm)
	a = m.M
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bb
	Ln = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn4894(m, Ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bb
	Lo = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4894(m, Lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bb
	Lp = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn4894(m, Lp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bb
	Fn4894(m, v)
	a = m.M
	Lq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn4894(m, Lq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bb
	Lr = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn4894(m, Lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bb
	Ls = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4894(m, Ls)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	Fn4894(m, w)
	a = m.M
	x0 = m.G1
	Fn4944(m, x0+76007, x, x0+3579)
	a = m.M
	Fn5254(m, dH, b+200, b+192, b+148)
	a = m.M
	Lt = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Lt
	Lu = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Lu
	Lv = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Lv
	ms = m.Env.PyTuple_FromArray(m, b+92, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ms
	if ms == bb {
		goto aH
	}
	aA = Fn4980(m, Q, ms)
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
	Lw = m.G22
	if aA == Lw {
		goto bZ
	}
	Lx = m.G21
	if aA == Lx {
		goto bZ
	}
	Ly = m.G5
	if aA != Ly {
		goto fh
	}
bZ:
	Lz = m.G22
	mu = base.B2i32(aA == Lz)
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
	LB = m.Env.PyThreadState_Get(m)
	a = m.M
	LC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	LD = *(*int32)(unsafe.Add(a, uint32(b)+192))
	LE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4969(m, LB, LC, LD, LE)
	a = m.M
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mv
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mv
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mv
aH:
	LF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	LG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	LH = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5258(m, dH, LF, LG, LH)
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
	Fn4894(m, eh)
	a = m.M
	Fn4894(m, eg)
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
	tb = Fn5158(m, GU, GV)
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = te + 19817
	GX = m.G4
	GY = *(*int32)(unsafe.Add(a, uint32(GX)))
	GZ = m.Env.PyErr_Format(m, GY, te+122409, b+16)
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
	Fn4894(m, Gt)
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
	sC = Fn5161(m, sA, Gu, b+160, 0, b+196, sB)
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
	Fn4894(m, f0)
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
	GF = m.G29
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
	sX = Fn4980(m, GI, GJ)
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
	Fn4894(m, FW)
	a = m.M
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bu
	FX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn4894(m, FX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bu
	FY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4894(m, FY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bu
	FZ = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn4894(m, FZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bu
	Fn4894(m, fW)
	a = m.M
	F0 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn4894(m, F0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bu
	F1 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn4894(m, F1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bu
	F2 = m.G11
	F3 = *(*int32)(unsafe.Add(a, uint32(F2)))
	sa = Fn5256(m, fP, F3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = sa
	if sa == bu {
		sv = dP
		goto fz
	}
	sb = m.G1
	Fn4944(m, sb+76007, dP, sb+3579)
	a = m.M
	Fn5254(m, fP, b+200, b+148, b+132)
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
	dQ = Fn4925(m, F6)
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
	Gc = m.G27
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
	dR = Fn4931(m, Ge, fY, fX)
	a = m.M
	Gf = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn4894(m, Gf)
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
	Fn4979(m, dR, sp, sp, ck)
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
	Fn4894(m, Gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cl
	Gh = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn4894(m, Gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cl
	Fn4894(m, cl)
	a = m.M
	Gi = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn4894(m, Gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cl
	Fn5257(m, fZ, b+116, b+112, b+108)
	a = m.M
	Fn5254(m, fZ, b+128, b+124, b+120)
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
	Fn5258(m, fZ, Gj, Gk, Gl)
	a = m.M
	Gm = *(*int32)(unsafe.Add(a, uint32(b)+128))
	Gn = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Go = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn4969(m, fZ, Gm, Gn, Go)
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
	Fn5258(m, fP, Gp, Gq, Gr)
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
	FL = m.G27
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
	Fn4894(m, FS)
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
	Fn4894(m, FT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dO
	FU = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn4894(m, FU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dO
	FV = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn4894(m, FV)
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
	iz = Fn4925(m, C6)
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
	C7 = m.G9
	C8 = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[24])))
	if o2 == C7 {
		goto fW
	}
	C9 = m.G33
	if o2 != C9 {
		goto fX
	}
fW:
	Da = Fn4930(m, e, o3)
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
	o6 = Fn5158(m, fq, Dd)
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
	dA = Fn4925(m, Do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dA
	if dA == pl {
		yL = o9
		goto bI
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	Dq = m.G27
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
	Dt = Fn4931(m, Ds, fs, fr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Dt
	Du = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, Du)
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
	Dv = m.G22
	if aZ == Dv {
		goto cs
	}
	Dw = m.G21
	if aZ == Dw {
		goto cs
	}
	Dx = m.G5
	if aZ != Dx {
		goto f3
	}
cs:
	Dy = m.G22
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
	dB = Fn4925(m, DA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dB
	pw = 1989
	if dB == iL {
		eu = iL
		ev = pw
		goto l
	}
	DB = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	DC = m.G27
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
	DF = Fn4931(m, DE, fu, ft)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = DF
	DG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, DG)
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
	N = Fn5167(m, f, DJ, DK)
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
	Fn4894(m, Dm)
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
	iU = Fn4923(m, DM, b+48, 1, DN, 2)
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
	ci = Fn4924(m, iU, DP)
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
	Fn4894(m, DZ)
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
	G = Fn5264(m, pX, D1)
	a = m.M
	if G == 0 {
		goto bO
	}
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dC
	D2 = m.G1
	D3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	D4 = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[9])))
	dD = Fn5264(m, D3, D4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dD
	if dD == dC {
		goto cA
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	D6 = m.G27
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
	D9 = Fn4931(m, D8, fy, fx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = D9
	Ea = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn4894(m, Ea)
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
	Fn5255(m, dE, b+184, b+180, b+176)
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
	Fn4894(m, Ej)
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
	Q = Fn5264(m, qi, El)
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
	dG = Fn5264(m, En, Eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dG
	if dG == dF {
		goto cF
	}
	Ep = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	Eq = m.G27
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
	Et = Fn4931(m, Es, fC, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Et
	Eu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, Eu)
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
	Fn5255(m, dH, b+172, b+168, b+164)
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
	Ew = m.G27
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
	Ez = Fn4931(m, Ey, fF, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ez
	EA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn4894(m, EA)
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
	EB = m.G22
	if br == EB {
		goto cK
	}
	EC = m.G21
	if br == EC {
		goto cK
	}
	ED = m.G5
	if br != ED {
		goto gv
	}
cK:
	EE = m.G22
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
	Fn4894(m, EJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dJ
	qM = 2002
	bs = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bs == dJ {
		gL = dJ
		gM = qM
		goto v
	}
	EK = m.G22
	if bs == EK {
		goto cM
	}
	EL = m.G21
	if bs == EL {
		goto cM
	}
	EM = m.G5
	if bs != EM {
		goto gz
	}
cM:
	EN = m.G22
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
	ru = Fn4925(m, Fw)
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
	Fn5255(m, fP, b+144, b+140, b+136)
	a = m.M
	rl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = rl
	Fh = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[39])))
	rm = Fn4925(m, Fi)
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
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = qY + 19817
		EU = m.G4
		EV = *(*int32)(unsafe.Add(a, uint32(EU)))
		EW = m.Env.PyErr_Format(m, EV, qY+122409, b+32)
		a = m.M
		eg = qX
		eh = 0
		ei = fI
		goto m
	}
	qZ = 0
	EX = m.G1
	EY = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[41])))
	q0 = Fn5160(m, dK, qZ, EY, b+160, b+156)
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
	Fn4894(m, EZ)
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
	q5 = Fn5161(m, q4, E1, b+188, b+204, b+192, E0)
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
	Fn4894(m, fL)
	a = m.M
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fM
	jp = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn4894(m, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fM
	E2 = m.G1
	E3 = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[42])))
	dL = Fn4925(m, E3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dL
	if dL == fM {
		goto aI
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	E5 = m.G27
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
	E8 = Fn4931(m, E7, fO, fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = E8
	E9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, E9)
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
	Fn4894(m, fL)
	a = m.M
	Fn4894(m, fK)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ri
	Fd = m.G22
	if h == Fd {
		goto cS
	}
	Fe = m.G21
	if h == Fe {
		goto cS
	}
	Ff = m.G5
	if h != Ff {
		goto gS
	}
cS:
	Fg = m.G22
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
	Fr = m.G22
	if h == Fr {
		goto cT
	}
	Fs = m.G21
	if h == Fs {
		goto cT
	}
	Ft = m.G5
	if h != Ft {
		goto gW
	}
cT:
	Fu = m.G22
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
	FC = m.G27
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
	Fn4894(m, FH)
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
	Li = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Li
	xE = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Lj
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
	Ld = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ld
	Le = *(*int32)(unsafe.Add(a, uint32(xt)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Le
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gH
	xu = *(*int32)(unsafe.Add(a, uint32(gH)+16))
	xv = xu<<25>>31 + int32(uint32(xu)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = xv
	Lf = *(*int32)(unsafe.Add(a, uint32(gH)+8))
	xw = Fn5155(m, b+48, 3, Lf+106, xv)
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
	Lg = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	Lh = m.G27
	if Lg == Lh {
		goto g1
	}
	a9 = aG
	gI = -2147483647
	ee = xz
	gJ = b + 96
	goto y
b6:
	Hv = m.G1
	tp = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[22])))
	Hw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	tq = *(*int32)(unsafe.Add(a, uint32(Hw)+72))
	if tq == 0 {
		goto g4
	}
	Hx = m.T0[tq].(func(*base.Module, int32, int32) int32)(m, f, tp)
	a = m.M
	aH = Hx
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
	Hz = *(*int32)(unsafe.Add(a, uint32(b)+204))
	tt = Hz
g6:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = tt
	tu = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = HA
	kv = 0
	HB = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[28])))
	HC = m.Env.PyObject_VectorcallMethod(m, HB, b+48, int32(-2147483646), kv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = HC
	HD = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, HD)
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
	HE = m.G5
	if kw != HE {
		goto g7
	}
	HF = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[49])))
	dV = Fn4925(m, HG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dV
	f6 = 2042
	if dV == 0 {
		mk = f5
		ml = f6
		goto aX
	}
	HH = m.G1
	tx = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[50])))
	HI = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	ty = *(*int32)(unsafe.Add(a, uint32(HI)+72))
	if ty == 0 {
		goto g8
	}
	HJ = m.T0[ty].(func(*base.Module, int32, int32) int32)(m, dV, tx)
	a = m.M
	kx = HJ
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
	HL = *(*int32)(unsafe.Add(a, uint32(kz)+4))
	HM = m.G27
	if HL != HM {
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
	HN = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HN
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	HO = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[51])))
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
	HP = *(*int32)(unsafe.Add(a, uint32(b)+204))
	tH = HP
hc:
	HQ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	HR = m.Env.PyObject_Vectorcall(m, HQ, f8, f7, tH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = HR
	Fn4894(m, cn)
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
	HS = m.G1
	tS = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[14])))
	kI = *(*int32)(unsafe.Add(a, uint32(d)+12))
	HT = *(*int32)(unsafe.Add(a, uint32(kI)+4))
	tT = *(*int32)(unsafe.Add(a, uint32(HT)+72))
	if tT == 0 {
		goto he
	}
	HU = m.T0[tT].(func(*base.Module, int32, int32) int32)(m, kI, tS)
	a = m.M
	f9 = HU
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = f9
	tU = 2043
	if f9 == 0 {
		xr = tU
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f9
	HW = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HW
	kJ = 0
	HX = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[52])))
	HZ = m.Env.PyObject_VectorcallMethod(m, HY, b+48, int32(-2147483646), kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = HZ
	H0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4894(m, H0)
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
	t0 = Fn5335(m, d, g)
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
	kq = Fn5160(m, g, tf, G6, b+160, b+152)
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
	Fn4894(m, G7)
	a = m.M
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = f1
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kq
	f2 = f1
	f3 = aE
hh:
	G8 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Ha = *(*int32)(unsafe.Add(a, uint32(b)+160))
	Hb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	th = Fn5161(m, G8, Ha, b+188, b+132, b+204, Hb)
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
	Fn4894(m, f2)
	a = m.M
	kr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kr
	dT = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kr
	Hc = m.G1
	ti = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[53])))
	Hd = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	tj = *(*int32)(unsafe.Add(a, uint32(Hd)+72))
	if tj == kr {
		goto hj
	}
	He = m.T0[tj].(func(*base.Module, int32, int32) int32)(m, dT, ti)
	a = m.M
	bw = He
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
	Hh = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[54])))
	aG = Fn4925(m, Hi)
	a = m.M
	if aG != 0 {
		goto hn
	}
	cD = 0
	cE = ks
	cF = f4
	goto k
hj:
	Hf = m.Env.PyObject_GetAttr(m, dT, ti)
	a = m.M
	bw = Hf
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
	Hg = m.G21
	if bw != Hg {
		f2 = aw
		f3 = dT
		goto hh
	}
	goto hm
hn:
	kt = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Hj = m.G26
	if kt != Hj {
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
	Hk = m.G24
	if kt != Hk {
		goto hq
	}
	Hl = m.G24
	Hm = *(*int32)(unsafe.Add(a, uint32(Hl)+44))
	Hn = m.T0[Hm].(func(*base.Module, int32) int32)(m, aw)
	a = m.M
	dU = Hn
db:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dU
	if dU != 0 {
		gH = dU
		goto cZ
	}
	goto cY
hq:
	Ho = m.G25
	if kt == Ho {
		Hp = m.G25
		Hq = *(*int32)(unsafe.Add(a, uint32(Hp)+44))
		Hr = m.T0[Hq].(func(*base.Module, int32) int32)(m, aw)
		a = m.M
		dU = Hr
		goto db
	}
	Hs = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[55])))
	Hu = m.Env.PyObject_Format(m, aw, Ht)
	a = m.M
	dU = Hu
	goto db
g4:
	Hy = m.Env.PyObject_GetAttr(m, f, tp)
	a = m.M
	aH = Hy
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
	HK = m.Env.PyObject_GetAttr(m, dV, tx)
	a = m.M
	kx = HK
	goto g9
he:
	HV = m.Env.PyObject_GetAttr(m, kI, tS)
	a = m.M
	f9 = HV
	goto hf
hg:
	gb = 0
	dY = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[56])))
	H2 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[57])))
	H3 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[3])))
	H4 = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[58])))
	co = Fn4932(m, dY+808928, gb, H1, gb, H2, H3, H4)
	a = m.M
	if co == 0 {
		cy = 0
		cz = gb
		cA = 2048
		goto q
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = co
	H6 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H6
	H7 = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[59])))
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
	H8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	t2 = H8
hs:
	H9 = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[60])))
	Ib = m.Env.PyObject_Vectorcall(m, Ia, b+52, int32(-2147483647), t2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ib
	Ic = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, Ic)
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
	Id = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[61])))
	ub = m.Env.PyObject_HasAttrWithError(m, f, Ie)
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
	If = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[62])))
	uc = m.Env.PyObject_HasAttrWithError(m, f, Ig)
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
	Ih = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[63])))
	a5 = Fn4925(m, Ii)
	a = m.M
	if a5 == 0 {
		aN = 0
		aO = gc
		aP = ud
		goto c
	}
	Ij = m.G1
	ue = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[64])))
	Ik = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	uf = *(*int32)(unsafe.Add(a, uint32(Ik)+72))
	if uf == 0 {
		goto hv
	}
	Il = m.T0[uf].(func(*base.Module, int32, int32) int32)(m, a5, ue)
	a = m.M
	kO = Il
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
	In = m.G1
	ui = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[65])))
	Io = *(*int32)(unsafe.Add(a, uint32(f)+4))
	uj = *(*int32)(unsafe.Add(a, uint32(Io)+72))
	if uj == 0 {
		goto hx
	}
	Ip = m.T0[uj].(func(*base.Module, int32, int32) int32)(m, f, ui)
	a = m.M
	ax = Ip
hy:
	if ax != 0 {
		goto hz
	}
	aN = 0
	aO = gc
	aP = 2054
	goto c
hv:
	Im = m.Env.PyObject_GetAttr(m, a5, ue)
	a = m.M
	kO = Im
	goto hw
hx:
	Iq = m.Env.PyObject_GetAttr(m, f, ui)
	a = m.M
	ax = Iq
	goto hy
hz:
	gd = 0
	uk = m.Env.PyList_New(m, gd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = uk
	if uk == 0 {
		Fn4894(m, 0)
		a = m.M
		aN = ax
		aO = gd
		aP = 2056
		goto c
	}
	ul = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ul
	Ir = m.G1
	um = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[66])))
	kP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Is = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	un = *(*int32)(unsafe.Add(a, uint32(Is)+72))
	if un == ul {
		goto hA
	}
	It = m.T0[un].(func(*base.Module, int32, int32) int32)(m, kP, um)
	a = m.M
	d0 = It
hB:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = d0
	uo = 0
	kQ = 2058
	if d0 == uo {
		kY = uo
		kZ = kQ
		goto a0
	}
	Iv = m.G5
	if d0 != Iv {
		goto hC
	}
	up = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = up + 22721
	Iw = m.G4
	Ix = *(*int32)(unsafe.Add(a, uint32(Iw)))
	Iy = m.Env.PyErr_Format(m, Ix, up+122409, b)
	a = m.M
	Fn4894(m, 0)
	a = m.M
	aN = ax
	aO = gd
	aP = kQ
	goto c
hA:
	Iu = m.Env.PyObject_GetAttr(m, kP, um)
	a = m.M
	d0 = Iu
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
	Fn4894(m, ge)
	a = m.M
	IO = m.G21
	IP = m.G22
	if ub != 0 {
		goto hE
	}
	E = IO
hF:
	uH = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < uH {
		goto hG
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = uH + 1
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = E
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	IQ = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	IR = m.G27
	if IQ != IR {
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
	IS = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = IS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	IT = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = IT
	IU = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[67])))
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
	IV = *(*int32)(unsafe.Add(a, uint32(b)+148))
	IW = m.Env.PyObject_Vectorcall(m, IV, gg, gf, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = IW
	IX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn4894(m, IX)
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
	Fn4894(m, kY)
	a = m.M
	aN = ax
	aO = gd
	aP = kZ
	goto c
hC:
	kR = 0
	Iz = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[68])))
	bx = Fn5160(m, d0, kR, IA, b+188, b+152)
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
	IB = *(*int32)(unsafe.Add(a, uint32(b)+132))
	Fn4894(m, IB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bx
	IC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ge = us
hM:
	ut = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ut
	ID = *(*int32)(unsafe.Add(a, uint32(b)+188))
	uu = Fn5161(m, bx, ID, b+160, ut, b+104, IC)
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
	Fn4894(m, ge)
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
	IE = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[69])))
	kV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	IF = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	ux = *(*int32)(unsafe.Add(a, uint32(IF)+72))
	if ux == 0 {
		goto hP
	}
	IG = m.T0[ux].(func(*base.Module, int32, int32) int32)(m, kV, uw)
	a = m.M
	cp = IG
hQ:
	uy = 2057
	if cp == 0 {
		kX = uy
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kT
	II = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = II
	IJ = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cp
	uz = 0
	kW = m.Env.PyObject_VectorcallMethod(m, IK, b+48, int32(-2147483645), uz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = kW
	IL = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn4894(m, IL)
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
	IM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	IN = Fn5278(m, IM, kW)
	a = m.M
	if IN == 0 {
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
	IH = m.Env.PyObject_GetAttr(m, kV, uw)
	a = m.M
	cp = IH
	goto hQ
hE:
	E = IP
	goto hF
hL:
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d1
	IY = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[71])))
	aI = Fn4925(m, IZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	if aI == d1 {
		gG = d1
		goto z
	}
	I0 = m.G1
	uZ = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[72])))
	k8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I1 = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	u0 = *(*int32)(unsafe.Add(a, uint32(I1)+72))
	if u0 == 0 {
		goto hR
	}
	I2 = m.T0[u0].(func(*base.Module, int32, int32) int32)(m, k8, uZ)
	a = m.M
	aJ = I2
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
	I4 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	u2 = I4
hT:
	gh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u2
	I5 = m.G1
	I6 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[68])))
	cq = m.Env.PyObject_VectorcallMethod(m, I6, b+48, int32(-2147483647), gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cq
	I7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, I7)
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
	I8 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	I9 = m.G27
	if I8 == I9 {
		goto hU
	}
	by = aI
	gi = -2147483646
	gj = T
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	Ja = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ja
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cq
	Jb = Fn4931(m, by, gj, gi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Jb
	Jc = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4894(m, Jc)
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
	Jd = m.G1
	ve = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[73])))
	ld = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Je = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	vf = *(*int32)(unsafe.Add(a, uint32(Je)+72))
	if vf == vd {
		goto hV
	}
	Jf = m.T0[vf].(func(*base.Module, int32, int32) int32)(m, ld, ve)
	a = m.M
	ay = Jf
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
	I3 = m.Env.PyObject_GetAttr(m, k8, uZ)
	a = m.M
	aJ = I3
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
	Jg = m.Env.PyObject_GetAttr(m, ld, ve)
	a = m.M
	ay = Jg
	goto hW
h1:
	gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = gm
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gm
	Jk = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[74])))
	aK = Fn4925(m, Jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aK
	if aK == gm {
		xq = gm
		goto ds
	}
	Jm = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	Jn = m.G27
	if Jm == Jn {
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
	Jo = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Jp
	Jq = Fn4931(m, bA, gp, gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Jq
	Fn4894(m, d3)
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
	Jr = m.G1
	vt = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[14])))
	lh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Js = *(*int32)(unsafe.Add(a, uint32(lh)+4))
	vu = *(*int32)(unsafe.Add(a, uint32(Js)+72))
	if vu == vs {
		goto h3
	}
	Jt = m.T0[vu].(func(*base.Module, int32, int32) int32)(m, lh, vt)
	a = m.M
	V = Jt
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
	Jv = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[65])))
	Jw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	vy = *(*int32)(unsafe.Add(a, uint32(Jw)+72))
	if vy == 0 {
		goto h6
	}
	Jx = m.T0[vy].(func(*base.Module, int32, int32) int32)(m, f, vx)
	a = m.M
	gq = Jx
h7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gq
	if gq == 0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gq
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	Jz = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[76])))
	if bB == 0 {
		goto a4
	}
	vz = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < vz {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = vz + 1
h8:
	JA = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[77])))
	JC = m.Env.PyObject_VectorcallMethod(m, JB, b+48, int32(-2147483647), bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = JC
	Fn4894(m, V)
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
	Jh = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[68])))
	Jj = m.Env.PyObject_VectorcallMethod(m, Ji, b+48, int32(-2147483647), gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Jj
	Fn4894(m, ay)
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
	Ju = m.Env.PyObject_GetAttr(m, lh, vt)
	a = m.M
	V = Ju
	goto h4
h9:
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ll
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ll
	lm = 2070
	JD = m.G1
	JE = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[63])))
	a7 = Fn4925(m, JE)
	a = m.M
	if a7 == ll {
		xn = lj
		xo = lm
		goto dz
	}
	JF = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[78])))
	JG = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	vH = *(*int32)(unsafe.Add(a, uint32(JG)+72))
	if vH == 0 {
		goto id
	}
	JH = m.T0[vH].(func(*base.Module, int32, int32) int32)(m, a7, vG)
	a = m.M
	ln = JH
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
	Jy = m.Env.PyObject_GetAttr(m, f, vx)
	a = m.M
	gq = Jy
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
	JI = m.Env.PyObject_GetAttr(m, a7, vG)
	a = m.M
	ln = JI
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
	JJ = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[33])))
	a8 = Fn4925(m, JK)
	a = m.M
	if a8 != 0 {
		goto ii
	}
	aL = lo
	aM = 0
d:
	Fn4894(m, aL)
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
	JL = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[79])))
	JM = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	vM = *(*int32)(unsafe.Add(a, uint32(JM)+72))
	if vM == 0 {
		goto ij
	}
	JN = m.T0[vM].(func(*base.Module, int32, int32) int32)(m, a8, vL)
	a = m.M
	lp = JN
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
	JP = *(*int32)(unsafe.Add(a, uint32(lq)+4))
	JQ = m.G27
	if JP != JQ {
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
	JR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JR
	JS = *(*int32)(unsafe.Add(a, uint32(b)+196))
	JT = Fn4931(m, JS, gs, gr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = JT
	JU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn4894(m, JU)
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
	JO = m.Env.PyObject_GetAttr(m, a8, vL)
	a = m.M
	lp = JO
	goto ik
in:
	vV = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	JV = m.G28
	if vV == JV {
		goto io
	}
	JW = m.G29
	if vV != JW {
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
	JY = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	JZ = m.G28
	v2 = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if JY != JZ {
		goto iu
	}
	if v2 <= gv {
		goto A
	}
	J0 = *(*int32)(unsafe.Add(a, uint32(d5)+12))
	lA = *(*int32)(unsafe.Add(a, uint32(J0+gv<<2)))
	v3 = *(*int32)(unsafe.Add(a, uint32(lA)))
	if v3 < 1073741824 {
		v5 = v3
		lC = lA
		goto dE
	}
	gw = lA
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gw
	J1 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = J1 + 1
	bF = gw
iv:
	Fn4894(m, gu)
	a = m.M
	xk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = xk
	K8 = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(K8)+uint32(_consts[80])))
	K9 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	xm = *(*int32)(unsafe.Add(a, uint32(K9)+72))
	if xm == xk {
		goto iw
	}
	La = m.T0[xm].(func(*base.Module, int32, int32) int32)(m, bF, xl)
	a = m.M
	gF = La
ix:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gF
	mg = 0
	if gF == mg {
		aL = bF
		aM = mg
		goto d
	}
	Lc = Fn5278(m, bC, gF)
	a = m.M
	if Lc == 0 {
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
	JX = *(*int32)(unsafe.Add(a, uint32(lx)+4))
	vZ = *(*int32)(unsafe.Add(a, uint32(JX)+112))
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
	Fn4894(m, gu)
	a = m.M
	J5 = m.G21
	J6 = m.G22
	if uc != 0 {
		goto iy
	}
	gx = J5
iz:
	v9 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < v9 {
		goto iA
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = v9 + 1
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gx
	J7 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(J7)+uint32(_consts[36])))
	lF = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J8 = *(*int32)(unsafe.Add(a, uint32(lF)+4))
	wb = *(*int32)(unsafe.Add(a, uint32(J8)+72))
	if wb == 0 {
		goto iB
	}
	J9 = m.T0[wb].(func(*base.Module, int32, int32) int32)(m, lF, wa)
	a = m.M
	cu = J9
iC:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cu
	lG = 0
	if cu == lG {
		mf = lG
		goto dH
	}
	Kb = m.G1
	wc = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[81])))
	Kc = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	wd = *(*int32)(unsafe.Add(a, uint32(Kc)+72))
	if wd == 0 {
		goto iD
	}
	Kd = m.T0[wd].(func(*base.Module, int32, int32) int32)(m, cu, wc)
	a = m.M
	lH = Kd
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
	Kf = m.G1
	wh = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[82])))
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Kg = *(*int32)(unsafe.Add(a, uint32(lJ)+4))
	wi = *(*int32)(unsafe.Add(a, uint32(Kg)+72))
	if wi == wg {
		goto iF
	}
	Kh = m.T0[wi].(func(*base.Module, int32, int32) int32)(m, lJ, wh)
	a = m.M
	lK = Kh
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
	J2 = m.G18
	J3 = *(*int32)(unsafe.Add(a, uint32(J2)))
	J4 = Fn4968(m, v6, J3)
	a = m.M
	if J4 != 0 {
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
	gx = J6
	goto iz
iB:
	Ka = m.Env.PyObject_GetAttr(m, lF, wa)
	a = m.M
	cu = Ka
	goto iC
iD:
	Ke = m.Env.PyObject_GetAttr(m, cu, wc)
	a = m.M
	lH = Ke
	goto iE
iF:
	Ki = m.Env.PyObject_GetAttr(m, lJ, wh)
	a = m.M
	lK = Ki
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
	Kj = *(*int32)(unsafe.Add(a, uint32(lM)+4))
	Kk = m.G27
	if Kj != Kk {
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
	Kl = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Kl
	Km = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Km
	Kn = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[83])))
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
	Ko = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wr = Ko
iM:
	Kp = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Kq = m.Env.PyObject_Vectorcall(m, Kp, gz, gy, wr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Kq
	Fn4894(m, d6)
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
	Kr = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[84])))
	lW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Ks = *(*int32)(unsafe.Add(a, uint32(lW)+4))
	wJ = *(*int32)(unsafe.Add(a, uint32(Ks)+72))
	if wJ == 0 {
		goto iP
	}
	Kt = m.T0[wJ].(func(*base.Module, int32, int32) int32)(m, lW, wI)
	a = m.M
	bD = Kt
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
	Kv = *(*int32)(unsafe.Add(a, uint32(b)+204))
	wL = Kv
iR:
	gA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wL
	Kw = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[68])))
	Ky = m.Env.PyObject_VectorcallMethod(m, Kx, b+48, int32(-2147483647), gA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Ky
	Kz = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn4894(m, Kz)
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
	Ku = m.Env.PyObject_GetAttr(m, lW, wI)
	a = m.M
	bD = Ku
	goto iQ
iS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	KA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KA
	lZ = 0
	KB = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[85])))
	KD = m.Env.PyObject_VectorcallMethod(m, KC, b+48, int32(-2147483645), lZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = KD
	KE = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4894(m, KE)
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
	KF = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[74])))
	d8 = Fn4925(m, KG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d8
	if d8 == gB {
		xj = gB
		goto dT
	}
	KH = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	KI = m.G27
	if KH != KI {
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
	KJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = KJ
	KK = m.G1
	KL = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = KL
	KM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	KN = Fn4931(m, KM, gC, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = KN
	KO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn4894(m, KO)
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
	KP = m.G1
	w4 = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[10])))
	ma = *(*int32)(unsafe.Add(a, uint32(d)+12))
	KQ = *(*int32)(unsafe.Add(a, uint32(ma)+4))
	w5 = *(*int32)(unsafe.Add(a, uint32(KQ)+72))
	if w5 == w3 {
		goto iV
	}
	KR = m.T0[w5].(func(*base.Module, int32, int32) int32)(m, ma, w4)
	a = m.M
	bE = KR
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
	KS = m.Env.PyObject_GetAttr(m, ma, w4)
	a = m.M
	bE = KS
	goto iW
iZ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	KY = *(*int32)(unsafe.Add(a, uint32(b)+172))
	KZ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	K0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn5258(m, dH, KY, KZ, K0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = gE
	K1 = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[13])))
	d9 = Fn4980(m, Q, K2)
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
	KT = *(*int32)(unsafe.Add(a, uint32(b)+148))
	w7 = KT
i1:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w7
	mb = 0
	KU = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[87])))
	KW = m.Env.PyObject_VectorcallMethod(m, KV, b+48, int32(-2147483646), mb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = KW
	KX = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4894(m, KX)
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
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	K4 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	K5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	Fn5258(m, dE, K3, K4, K5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = gE
	K6 = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[13])))
	ea = Fn4980(m, G, K7)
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
	Lb = m.Env.PyObject_GetAttr(m, bF, xl)
	a = m.M
	gF = Lb
	goto ix
g0:
	xF = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < xF {
		xG = ef
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = xF + 1
	Lk = *(*int32)(unsafe.Add(a, uint32(b)+148))
	xG = Lk
i2:
	Ll = m.Env.PyObject_Vectorcall(m, a9, gJ, gI, xG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Ll
	Fn4894(m, ee)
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
	Fn4979(m, xO, gK, gK, gK)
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
	LA = m.Env.PyObject_IsTrue(m, aA)
	a = m.M
	mu = LA
	goto fi
ff:
	LW = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	my = LW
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
	Mx = m.Env.PyObject_GetAttr(m, mC, yu)
	a = m.M
	bH = Mx
	goto fa
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bH
	yx = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < yx {
		yy = bH
		goto i4
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = yx + 1
	My = *(*int32)(unsafe.Add(a, uint32(b)+196))
	yy = My
i4:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yy
	mD = 0
	Mz = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(Mz)+uint32(_consts[87])))
	MB = m.Env.PyObject_VectorcallMethod(m, MA, b+48, int32(-2147483646), mD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = MB
	MC = *(*int32)(unsafe.Add(a, uint32(b)+196))
	Fn4894(m, MC)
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
	MX = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn4894(m, MX)
	a = m.M
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mJ
	MY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn4894(m, MY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mJ
	MZ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	Fn4894(m, MZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = mJ
	Fn5258(m, dy, aW, dz, aX)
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
	MR = m.Env.PyObject_IsTrue(m, aV)
	a = m.M
	mH = MR
	goto e6
e4:
	M3 = m.G1
	M4 = m.Env.Py_EnterRecursiveCall(m, M3+12537)
	a = m.M
	if M4 != 0 {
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
	M5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if M5 != 0 {
		goto d7
	}
	M6 = m.G1
	M7 = m.G16
	M8 = *(*int32)(unsafe.Add(a, uint32(M7)))
	m.Env.PyErr_SetString(m, M8, M6+50997)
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
	Fn5258(m, dv, U, dw, bh)
	a = m.M
	Nd = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[13])))
	Ne = *(*int32)(unsafe.Add(a, uint32(i)+4))
	zB = *(*int32)(unsafe.Add(a, uint32(Ne)+64))
	if zB != 0 {
		goto e3
	}
	Nf = m.Env.PyObject_Call(m, i, zA, int32(0))
	a = m.M
	cR = Nf
	goto ay
eX:
	Nl = m.G1
	Nm = m.Env.Py_EnterRecursiveCall(m, Nl+12537)
	a = m.M
	if Nm != 0 {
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
	Nn = m.Env.PyErr_Occurred(m)
	a = m.M
	if Nn != 0 {
		goto d9
	}
	No = m.G1
	Np = m.G16
	Nq = *(*int32)(unsafe.Add(a, uint32(Np)))
	m.Env.PyErr_SetString(m, Nq, No+50997)
	a = m.M
d9:
	aq = 0
	goto bq
eY:
	Nv = m.Env.PyObject_IsTrue(m, aq)
	a = m.M
	mM = Nv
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
func Fn6572(m *base.Module, l0 int32) int32 {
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
	var q4, Ha, Hb, q5, q6, q7, q8, ah, q9, ra, rb, Hc, Hd, He, rc, rd int32
	var Hf, Hg, Hh, re, rf, Hi, Hj, Hk, rg, rh, Hl, Hm, Hn, fI, Ho, Hp int32
	var Hq, Hr, bu, Hs, Ht, jc, ri, fJ, cz, rj, rk, Hu, Hv, Hw, rl, Hx int32
	var Hy, rm, rn, jd, je, ro, rp, bv, rq, rr, Hz, HA, HB, jf, rs, HC int32
	var HD, HE, fK, HF, HG, HH, HI, cA, HJ, fL, rt, HK, HL, cB, ru, rv int32
	var rw, HM, HN, HO, rx, HP, HQ, ry, rz, rA, rB, bw, rC, rD, rE, HR int32
	var HS, HT, jg, rF, HU, HV, HW, fM, HX, HY, HZ, H0, b5, H1, fN, cC int32
	var jh, rG, rH, H2, H3, H4, rI, H5, H6, rJ, rK, rL, rM, bx, rN, rO int32
	var H7, H8, H9, rP, Ia, Ib, Ic, fO, Id, Ie, If, Ig, cD, Ih, fP, Ii int32
	var Ij, cE, rQ, rR, Ik, Il, Im, rS, In, Io, rT, rU, rV, rW, b6, rX int32
	var rY, rZ, Ip, Iq, Ir, ji, fQ, Is, It, Iu, Iv, by, Iw, fR, Ix, Iy int32
	var Iz, r0, IA, IB, r1, r2, r3, r4, IC, ID, cF, IE, r5, r6, IF, IG int32
	var IH, r7, r8, r9, sa, sb, sc, sd, se, II, IJ, aZ, IK, IL, IM, IN int32
	var sf, sg, sh, si, sj, a0, sk, IO, IP, IQ, sl, IR, IS, IT, sm, IU int32
	var IV, IW, fS, sn, IX, IY, IZ, I0, b7, I1, fT, so, sp, I2, I3, I4 int32
	var sq, sr, hS, I5, ss, I6, I7, w, jj, a1, st, I8, I9, Ja, su, Jb int32
	var Jc, Jd, sv, Je, Jf, Jg, fU, sw, Jh, Ji, Jj, Jk, bz, Jl, fV, Jm int32
	var Jn, Jo, sx, Jp, Jq, sy, sz, sA, Jr, Js, cG, b8, sB, sC, Jt, Ju int32
	var Jv, jk, fW, Jw, Jx, Jy, Jz, cH, JA, fX, cI, sD, sE, sF, sG, sH int32
	var JB, JC, JD, sI, JE, JF, sJ, sK, sL, sM, a2, sN, JG, JH, JI, sO int32
	var JJ, JK, JL, sP, JM, JN, JO, fY, sQ, JP, JQ, JR, JS, bA, JT, fZ int32
	var JU, JV, JW, sR, JX, JY, sS, sT, sU, sV, sW, JZ, J0, J1, cJ, J2 int32
	var sX, sY, J3, J4, J5, sZ, s0, s1, s2, s3, s4, J6, J7, f0, J8, J9 int32
	var dW, s5, s6, s7, s8, Ka, Kb, Kc, s9, ta, aG, jl, tb, Kd, Ke, Kf int32
	var tc, Kg, Kh, Ki, f1, td, Kj, Kk, Kl, Km, b9, Kn, f2, te, tf, Ko int32
	var Kp, Kq, tg, th, Kr, Ks, dX, ti, tj, Kt, Ku, Kv, tk, tl, a3, tm int32
	var Kw, Kx, Ky, tn, Kz, KA, KB, to, KC, KD, KE, f3, tp, KF, KG, KH int32
	var KI, ca, KJ, f4, tq, tr, KK, KL, KM, ts, tt, an, hT, tu, KN, KO int32
	var KP, tv, KQ, KR, KS, tw, KT, KU, KV, f5, tx, KW, KX, KY, KZ, cb int32
	var K0, f6, ty, tz, K1, K2, K3, tA, tB, tC, hU, K4, tD, K5, K6, y int32
	var bB, tE, tF, K7, K8, K9, La, Lb, Lc, tG, Ld, Le, tH, tI, tJ, aH int32
	var jm, tK, Lf, Lg, Lh, tL, Li, Lj, Lk, f7, tM, Ll, Lm, Ln, Lo, bC int32
	var Lp, f8, Lq, Lr, Ls, tN, Lt, Lu, tO, tP, tQ, tR, jn, Lv, Lw, a4 int32
	var Lx, Ly, Lz, LA, tS, tT, tU, tV, tW, tX, a5, tY, tZ, t0, LB, LC int32
	var LD, t1, t2, LE, LF, LG, t3, f9, LH, LI, LJ, LK, bD, LL, ga, LM int32
	var LN, LO, t4, LP, LQ, t5, t6, t7, t8, t9, LR, LS, LT, aI, LU, jo int32
	var LV, LW, cc, LX, ua, LY, ub, LZ, L0, cK, uc, ud, ue, uf, ug, L3 int32
	var cL, uh, gb, ui, uj, uk, ul, um, jp, jq, jr, js, aJ, dY, un, uo int32
	var up, uq, L5, L7, Ma, ur, us, ut, uu, uv, uw, Mb, Mc, dZ, jt, ju int32
	var Md, Me, cM, ux, d0, uy, uz, uA, uB, uC, jv, uD, uE, uF, uG, uH int32
	var uI, uJ, uK, Mf, Mg, Mh, uL, uM, uN, Mi, Mj, gc, Mk, Ml, d1, uO int32
	var uP, jw, uQ, Mm, Mn, Mo, uR, uS, Mp, Mq, bE, Mr, Ms, cN, Mt, Mu int32
	var d2, d3, uT, uU, uV, uW, d4, uX, uY, uZ, u0, u1, u2, ac, u3, u4 int32
	var u5, x, u6, u7, A, jx, u8, Mv, Mw, j, u9, va, Mx, My, vb, vc int32
	var hV, aK, vd, ve, Mz, MA, MB, vf, MC, MD, ME, gd, vg, MF, MG, MH int32
	var MI, bF, MJ, ge, MK, ML, MM, vh, MN, MO, vi, vj, vk, vl, MP, MQ int32
	var a6, gf, ao, vm, vn, vo, MR, MS, MT, vp, vq, MU, MV, MW, vr, vs int32
	var MX, MY, MZ, jy, gg, M0, M1, M2, M3, cO, M4, gh, cP, vt, vu, vv int32
	var vw, M5, M6, M7, vx, M8, M9, vy, vz, vA, vB, Na, Nb, a7, jz, Nc int32
	var Nd, d5, hW, Ne, vC, Nf, cQ, vD, cR, vE, vF, vG, vH, a8, gi, vI int32
	var vJ, Ng, Nh, Ni, vK, vL, Nj, Nk, Nl, vM, vN, Nm, Nn, No, jA, gj int32
	var Np, Nq, Nr, Ns, cS, Nt, gk, gl, vO, vP, vQ, vR, cT, vS, vT, vU int32
	var vV, Nu, Nv, Nw, vW, Nx, Ny, vX, vY, vZ, v0, ap, v1, hX, v2, Nz int32
	var NA, NB, v3, v4, NC, ND, NE, v5, v6, NF, NG, NH, jB, gm, NI, NJ int32
	var NK, NL, bG, NM, gn, NN, NO, NP, v7, NQ, NR, v8, v9, wa, wb, NS int32
	var NT, cU, wc, NU, wd, we, NV, NW, NX, wf, wg, wh, wi, wj, wk, wl int32
	var wm, cd, wn, NY, NZ, N0, wo, N1, N2, N3, wp, N4, N5, N6, wq, wr int32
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
	var xO, c9, da, db, dc, xP, xQ, xR, N7, N8, N9, jV, jW, xS, xT, xU int32
	var xV, xW, e, d, f, Oa, xX, Ob, Oc, jX, xY, ii, Od, xZ, x0, Oe int32
	var Of, Og, Oh, bQ, Oi, Oj, x1, jY, jZ int32
	var Ok, Ol, Om, On, Oo int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = yb, C0, De, Dv, DM, D0, Ee, EC, ET, Fh, FS, F8, Go, GE, GX, Hs
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = HJ, H1, Ih, Iw, IE, I1, Jl, JA, JT, J2, Kn, KJ, K0, Lp, LL, LU
	_, _, _, _, _ = MJ, M4, Nt, NM, NU
	x2 = m.G0
	b = x2 - 256
	m.G0 = b
	x3 = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[88])))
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
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[88]))) = l0
	hx = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[89]))) = hx
	ij = 0
	if hx != 0 {
		goto d0
	}
	e = ij
	d = b
	f = 1
a:
	Oa = m.G1
	xX = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[88])))
	if xX == 0 {
		goto d1
	}
	Ob = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[89])))
	if e^1|base.B2i32(Oc == 0) != 0 {
		ii = xX
		goto d2
	}
	jX = m.G1
	Fn6592(m, jX+20368, f, jX+1845)
	a = m.M
	xY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[88])))
	if xY == 0 {
		bQ = d
		goto l
	}
	ii = xY
d2:
	Od = m.G1
	*(*int32)(unsafe.Add(a, uint32(Od)+uint32(_consts[88]))) = 0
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
	Oi = m.G1
	Oj = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[88])))
	if Oj != 0 {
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
	m.Env.PyErr_SetString(m, x6, x4+117632)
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
	j5 = m.Env.PyImport_AddModuleRef(m, j4+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[90]))) = j5
	if j5 == 0 {
		e = ij
		d = b
		f = 1
		goto a
	}
	j6 = m.G1
	j7 = m.Env.PyImport_AddModuleRef(m, j6+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[91]))) = j7
	if j7 == 0 {
		e = ij
		d = b
		f = 1
		goto a
	}
	j8 = 0
	ik = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[88])))
	x8 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[90])))
	x9 = m.Env.PyObject_SetAttrString(m, x7, ik+93996, x8)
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
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = im + 20373
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = im + 53884
	ka = b + 48
	yb = m.Env.PyOS_snprintf(m, ka, int32(200), im+71310, b+j9)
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
	*(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[92]))) = kd
	if kd == 0 {
		e = kc
		d = b
		f = 1
		goto a
	}
	ke = 0
	kf = m.G1
	kg = m.Env.PyBytes_FromStringAndSize(m, kf+122704, ke)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[93]))) = kg
	if kg == 0 {
		e = ke
		d = b
		f = 1
		goto a
	}
	kh = 0
	ki = m.G1
	kj = m.Env.PyUnicode_FromStringAndSize(m, ki+122704, kh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[94]))) = kj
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
	yf = int32(*(*uint8)(unsafe.Add(a, uint32(ye+430496+ip))))
	dd = kl
	hy = yf | 65280
	cj = ip + 1
d8:
	if hy&1 == 0 {
		goto d9
	}
	yg = m.G1
	yh = int32(*(*uint8)(unsafe.Add(a, uint32(yg+430496+cj))))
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
	ym = int32(*(*uint16)(unsafe.Add(a, uint32(yl+429328+hC))))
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
	ko = yi + 430496 + cj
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
	yk = int32(*(*uint8)(unsafe.Add(a, uint32(yj+430496+cj+2))))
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
	N7 = m.G1
	N8 = m.G6
	N9 = *(*int32)(unsafe.Add(a, uint32(N8)))
	m.Env.PyErr_SetString(m, N9, N7+70322)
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
	yp = int32(*(*uint16)(unsafe.Add(a, uint32(kw+430368+hF+128))))
	kx = yp & 511
	ky = m.Env.PyBytes_FromStringAndSize(m, e5+ix, kx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kw+957812+hF+1460))) = ky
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
	*(*int32)(unsafe.Add(a, uint32(yo+957812+hC+292))) = hE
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
	yr = *(*int32)(unsafe.Add(a, uint32(yq+957812+iA)))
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
	*(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[95]))) = kF
	if kF == hG {
		e = hG
		d = b
		f = iB
		goto a
	}
	yu = m.G1
	kG = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[96]))) = kG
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
	kJ = Fn6573(m, 0, kI+826592, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[97]))) = kJ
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
	yy = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[97])))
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
	yC = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[98])))
	if yC == 0 {
		goto eq
	}
	iC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[88])))
	yE = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[99])))
	yF = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[100])))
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
	yI = m.Env.PyDict_GetItemString(m, iD, yH+20373)
	a = m.M
	if yI != 0 {
		goto er
	}
	kN = m.G1
	yJ = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[88])))
	yK = m.Env.PyDict_SetItemString(m, iD, kN+20373, yJ)
	a = m.M
	if yK < 0 {
		goto g
	}
er:
	yL = Fn6574(m)
	a = m.M
	if yL < 0 {
		goto g
	}
	yM = Fn6575(m)
	a = m.M
	if yM < 0 {
		goto g
	}
	yN = Fn6576(m)
	a = m.M
	if yN < 0 {
		goto g
	}
	yO = Fn6577(m)
	a = m.M
	if yO < 0 {
		goto g
	}
	yP = Fn6578(m)
	a = m.M
	if yP < 0 {
		goto g
	}
	c = 1
	yQ = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[101])))
	hH = 0
	de = Fn6579(m, yR, hH, hH, hH, hH)
	a = m.M
	if de == 0 {
		e = c
		d = b
		f = 8
		goto a
	}
	kO = 0
	kP = m.G1
	yS = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[89])))
	yT = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[101])))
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
	yW = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[102])))
	df = Fn6579(m, yW, e8, e8, e8, e8)
	a = m.M
	if df == 0 {
		e = c
		d = b
		f = 9
		goto a
	}
	kS = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[89])))
	yY = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[102])))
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
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[103])))
	dg = Fn6579(m, y1, e9, e9, e9, e9)
	a = m.M
	if dg == 0 {
		e = c
		d = b
		f = 10
		goto a
	}
	kV = m.G1
	y2 = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[89])))
	y3 = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[103])))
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
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[104])))
	dh = Fn6579(m, y6, fa, fa, fa, fa)
	a = m.M
	if dh == 0 {
		e = c
		d = b
		f = 11
		goto a
	}
	kY = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[89])))
	y8 = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[104])))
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
	za = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = za
	zb = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zb
	zc = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zc
	iE = 0
	zd = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[108])))
	aj = Fn6579(m, zd, b+48, 3, iE, iE)
	a = m.M
	if aj == 0 {
		e = c
		d = b
		f = 12
		goto a
	}
	iF = m.G1
	k1 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[107])))
	k2 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[106])))
	di = 12
	k3 = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[105])))
	dj = Fn6580(m, aj, k3)
	a = m.M
	if dj == 0 {
		c6 = di
		c7 = aj
		c8 = iE
		goto r
	}
	k4 = 0
	ze = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[89])))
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
	dk = Fn6580(m, aj, k2)
	a = m.M
	if dk == 0 {
		ch = di
		ci = aj
		goto m
	}
	k7 = 0
	zh = m.G1
	zi = *(*int32)(unsafe.Add(a, uint32(zh)+uint32(_consts[89])))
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
	dl = Fn6580(m, aj, k1)
	a = m.M
	if dl == 0 {
		ch = di
		ci = aj
		goto m
	}
	la = 0
	zk = m.G1
	zl = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[89])))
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
	zn = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zn
	zo = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zo
	zp = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zp
	iG = 0
	zq = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[112])))
	ak = Fn6579(m, zq, b+48, 3, iG, iG)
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
	lf = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[111])))
	lg = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[110])))
	dm = 13
	lh = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[109])))
	dn = Fn6580(m, ak, lh)
	a = m.M
	if dn == 0 {
		c6 = dm
		c7 = ak
		c8 = iG
		goto r
	}
	li = 0
	zr = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(zr)+uint32(_consts[89])))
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
	do = Fn6580(m, ak, lg)
	a = m.M
	if do == 0 {
		ch = dm
		ci = ak
		goto m
	}
	ll = 0
	zu = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[89])))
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
	dp = Fn6580(m, ak, lf)
	a = m.M
	if dp == 0 {
		ch = dm
		ci = ak
		goto m
	}
	lo = 0
	zx = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[89])))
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
	zA = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zA
	iI = 0
	zB = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[112])))
	ck = Fn6579(m, zB, b+48, 1, iI, iI)
	a = m.M
	if ck == 0 {
		e = 1
		d = b
		f = 14
		goto a
	}
	lu = 14
	zC = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[113])))
	dq = Fn6580(m, ck, zD)
	a = m.M
	if dq == 0 {
		a9 = lu
		ba = ck
		bb = iI
		goto i
	}
	lv = 0
	lw = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[89])))
	zF = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[114])))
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
	zH = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zH
	iJ = 0
	zI = *(*int32)(unsafe.Add(a, uint32(lB)+uint32(_consts[116])))
	cl = Fn6579(m, zI, b+48, 1, iJ, iJ)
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
	lD = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[115])))
	dr = Fn6580(m, cl, lD)
	a = m.M
	if dr == 0 {
		a9 = lC
		ba = cl
		bb = iJ
		goto i
	}
	lE = 0
	zK = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[89])))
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
	zN = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zN
	iK = 0
	zO = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[118])))
	cm = Fn6579(m, zO, b+48, 1, iK, iK)
	a = m.M
	if cm == 0 {
		e = 1
		d = b
		f = 16
		goto a
	}
	lK = 16
	zP = m.G1
	lL = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[117])))
	ds = Fn6580(m, cm, lL)
	a = m.M
	if ds == 0 {
		a9 = lK
		ba = cm
		bb = iK
		goto i
	}
	lM = 0
	zQ = m.G1
	zR = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[89])))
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
	zT = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zT
	iL = 0
	zU = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[120])))
	cn = Fn6579(m, zU, b+48, 1, iL, iL)
	a = m.M
	if cn == 0 {
		e = 1
		d = b
		f = 17
		goto a
	}
	lS = 17
	zV = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[119])))
	dt = Fn6580(m, cn, lT)
	a = m.M
	if dt == 0 {
		a9 = lS
		ba = cn
		bb = iL
		goto i
	}
	lU = 0
	zW = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[89])))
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
	zZ = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zZ
	iM = 0
	z0 = *(*int32)(unsafe.Add(a, uint32(lZ)+uint32(_consts[122])))
	co = Fn6579(m, z0, b+48, 1, iM, iM)
	a = m.M
	if co == 0 {
		e = 1
		d = b
		f = 18
		goto a
	}
	l1 = 18
	z1 = m.G1
	l2 = *(*int32)(unsafe.Add(a, uint32(z1)+uint32(_consts[121])))
	du = Fn6580(m, co, l2)
	a = m.M
	if du == 0 {
		a9 = l1
		ba = co
		bb = iM
		goto i
	}
	l3 = 0
	z2 = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(z2)+uint32(_consts[89])))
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
	z5 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z5
	z6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z6
	Ok = *(*int64)(unsafe.Add(a, uint32(cp)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Ok
	z7 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z7
	z8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z8
	z9 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z9
	Aa = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[129])))
	l8 = 0
	dv = Fn6579(m, Aa, b+48, 7, l8, l8)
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
	Ab = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ab
	Ac = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ac
	Ol = *(*int64)(unsafe.Add(a, uint32(dw)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Ol
	Ad = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Ad
	Ae = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ae
	Af = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Af
	iN = 0
ez:
	l9 = *(*int32)(unsafe.Add(a, uint32(b+48+iN)))
	dx = Fn6580(m, dv, l9)
	a = m.M
	if dx == 0 {
		goto bo
	}
	Ag = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(Ag)+uint32(_consts[89])))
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
	Aj = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Aj
	Ak = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ak
	Al = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Al
	Am = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Am
	Om = *(*int64)(unsafe.Add(a, uint32(cq)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Om
	An = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = An
	Ao = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[136])))
	mf = 0
	dy = Fn6579(m, Ao, b+48, 7, mf, mf)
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
	Mf = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[89])))
	Mg = *(*int32)(unsafe.Add(a, uint32(uK)+uint32(_consts[137])))
	Mh = m.Env.PyDict_SetItem(m, Mf, Mg, d0)
	a = m.M
	if uJ <= Mh {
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
	dY = Fn6585(m, gb, b+52, -2147483647)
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
	L5 = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[89])))
	L7 = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[138])))
	Ma = m.Env.PyDict_SetItem(m, L5, L7, dY)
	a = m.M
	if up <= Ma {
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
	Be = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[111])))
	bR = Fn6581(m, Be)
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
	Ap = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ap
	Aq = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Aq
	Ar = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ar
	As = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = As
	On = *(*int64)(unsafe.Add(a, uint32(dz)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = On
	At = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = At
	iO = 0
eG:
	mg = *(*int32)(unsafe.Add(a, uint32(b+48+iO)))
	dA = Fn6580(m, dy, mg)
	a = m.M
	if dA == 0 {
		goto bL
	}
	Au = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[89])))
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
	Ax = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ax
	Ay = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ay
	iQ = 0
	Az = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[141])))
	aP = Fn6579(m, Az, b+48, 2, iQ, iQ)
	a = m.M
	if aP == 0 {
		e = 1
		d = b
		f = 22
		goto a
	}
	mm = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[140])))
	hK = 22
	mo = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[139])))
	dB = Fn6580(m, aP, mo)
	a = m.M
	if dB == 0 {
		a9 = hK
		ba = aP
		bb = iQ
		goto i
	}
	mp = 0
	AA = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[89])))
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
	dC = Fn6580(m, aP, mn)
	a = m.M
	if dC == 0 {
		ch = hK
		ci = aP
		goto m
	}
	ms = 0
	AD = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(AD)+uint32(_consts[89])))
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
	AG = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AG
	iR = 0
	AH = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[143])))
	cr = Fn6579(m, AH, b+48, 1, iR, iR)
	a = m.M
	if cr == 0 {
		e = 1
		d = b
		f = 23
		goto a
	}
	my = 23
	AI = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[142])))
	dD = Fn6580(m, cr, mz)
	a = m.M
	if dD == 0 {
		a9 = my
		ba = cr
		bb = iR
		goto i
	}
	mA = 0
	AJ = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[89])))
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
	AM = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AM
	iS = 0
	AN = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[145])))
	cs = Fn6579(m, AN, b+48, 1, iS, iS)
	a = m.M
	if cs == 0 {
		e = 1
		d = b
		f = 25
		goto a
	}
	mG = 25
	AO = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[144])))
	dE = Fn6580(m, cs, mH)
	a = m.M
	if dE == 0 {
		a9 = mG
		ba = cs
		bb = iS
		goto i
	}
	mI = 0
	AP = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(AP)+uint32(_consts[89])))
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
	Oo = *(*int64)(unsafe.Add(a, uint32(iT)+uint32(_consts[146])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Oo
	AS = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[147])))
	AT = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[148])))
	aQ = Fn6579(m, AS, b+48, 2, AT, 1)
	a = m.M
	if aQ == 0 {
		e = 1
		d = b
		f = 27
		goto a
	}
	mN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[149])))
	hL = 27
	mP = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[146])))
	dF = Fn6580(m, aQ, mP)
	a = m.M
	if dF == 0 {
		ch = hL
		ci = aQ
		goto m
	}
	mQ = 0
	AU = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[89])))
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
	dG = Fn6580(m, aQ, mO)
	a = m.M
	if dG == 0 {
		ch = hL
		ci = aQ
		goto m
	}
	mT = 0
	AX = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[89])))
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
	A0 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A0
	A1 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[151])))
	mY = 1
	A2 = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[152])))
	ct = Fn6579(m, A1, b+48, mY, A2, mY)
	a = m.M
	if ct == 0 {
		e = 1
		d = b
		f = 28
		goto a
	}
	mZ = 28
	A3 = m.G1
	m0 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[150])))
	dH = Fn6580(m, ct, m0)
	a = m.M
	if dH == 0 {
		ch = mZ
		ci = ct
		goto m
	}
	m1 = 0
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[89])))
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
	A8 = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[130])))
	aR = Fn6581(m, A8)
	a = m.M
	if aR == 0 {
		e = 1
		d = b
		f = 30
		goto a
	}
	A9 = m.G22
	if aR == A9 {
		goto b0
	}
	Ba = m.G21
	if aR == Ba {
		goto b0
	}
	Bb = m.G5
	if aR != Bb {
		goto eH
	}
b0:
	Bc = m.G22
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
	BH = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[128])))
	L = Fn6581(m, BH)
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
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[131])))
	dI = Fn6581(m, Bg)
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
	aS = Fn6582(m, bR, dJ)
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
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[111])))
	bS = Fn6581(m, Bj)
	a = m.M
	if bS == 0 {
		gx = nh
		gy = aS
		gz = 0
		gA = ni
		goto y
	}
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[131])))
	dK = Fn6581(m, Bl)
	a = m.M
	if dK == 0 {
		gx = nh
		gy = aS
		gz = bS
		gA = ni
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dK
	Bm = m.G26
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
	dM = Fn6582(m, bS, dL)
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
	dN = Fn6583(m, aS, dM)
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
	Bn = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[89])))
	Bo = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[153])))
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
	Br = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[114])))
	dO = Fn6581(m, Br)
	a = m.M
	if dO == 0 {
		e = 1
		d = b
		f = 32
		goto a
	}
	Bs = m.G24
	bT = Fn6582(m, dO, Bs)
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
	Bu = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[114])))
	dP = Fn6581(m, Bu)
	a = m.M
	if dP == hN {
		a9 = iX
		ba = bT
		bb = hN
		goto i
	}
	Bv = m.G26
	dQ = Fn6582(m, dP, Bv)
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
	dR = Fn6583(m, bT, dQ)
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
	Bw = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[89])))
	Bx = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[154])))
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
	Bz = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bz
	BA = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[156])))
	BB = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[157])))
	cw = Fn6579(m, BA, b+48, 1, BB, 2)
	a = m.M
	if cw == 0 {
		e = 1
		d = b
		f = 33
		goto a
	}
	BC = m.G1
	nH = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[155])))
	dS = Fn6580(m, cw, nH)
	a = m.M
	if dS == 0 {
		h3 = 33
		h4 = iY
		h5 = cw
		goto F
	}
	nI = 0
	BD = m.G1
	BE = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[89])))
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
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[125])))
	N = Fn6581(m, BJ)
	a = m.M
	if N == 0 {
		h3 = 46
		h4 = 0
		h5 = L
		goto F
	}
	BK = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[123])))
	O = Fn6581(m, BL)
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
	BN = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[126])))
	P = Fn6581(m, BN)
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
	BP = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[104])))
	bU = Fn6581(m, BP)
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
	nO = *(*int32)(unsafe.Add(a, uint32(BQ)+uint32(_consts[158])))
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
	BV = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[124])))
	T = Fn6581(m, BV)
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
	BX = *(*int32)(unsafe.Add(a, uint32(BW)+uint32(_consts[127])))
	U = Fn6581(m, BX)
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
	nT = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[159])))
	i1 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[160])))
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
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[159])))
	i2 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[161])))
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
	B6 = m.G25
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
	B8 = m.G64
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
	Ca = m.G26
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
	Cc = m.G42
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
	Ce = m.G30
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
	Cr = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[89])))
	Cs = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[162])))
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
	Cv = *(*int32)(unsafe.Add(a, uint32(Cu)+uint32(_consts[105])))
	ad = Fn6581(m, Cv)
	a = m.M
	if ad == 0 {
		e = 1
		d = b
		f = 66
		goto a
	}
	Cw = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[106])))
	ae = Fn6581(m, Cx)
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
	Cz = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[107])))
	af = Fn6581(m, Cz)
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
	CA = m.G28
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
	CC = m.G53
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
	CE = m.G29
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
	CG = m.G40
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
	CI = m.G9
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
	CN = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[89])))
	CO = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[163])))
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
	FA = m.Env.PyDict_SetItemString(m, g, Fz+95045, ab)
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
	CQ = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[164])))
	CR = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[119])))
	CS = m.Env.PyDict_SetItem(m, aD, CQ, CR)
	a = m.M
	if CS < 0 {
		u = i4
		v = aD
		goto c
	}
	oF = m.G1
	CT = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[165])))
	CU = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[166])))
	CV = m.Env.PyDict_SetItem(m, aD, CT, CU)
	a = m.M
	if CV < 0 {
		u = i4
		v = aD
		goto c
	}
	fd = m.G1
	oG = 0
	CW = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[167])))
	CX = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[168])))
	CY = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[89])))
	CZ = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[169])))
	bW = Fn6584(m, fd+826080, oG, CW, CX, CY, CZ)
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
	C1 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[89])))
	C2 = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[167])))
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
	C4 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[170])))
	C5 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[131])))
	C6 = m.Env.PyDict_SetItem(m, bm, C4, C5)
	a = m.M
	if C6 < 0 {
		goto aa
	}
	oM = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[165])))
	C8 = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[166])))
	C9 = m.Env.PyDict_SetItem(m, bm, C7, C8)
	a = m.M
	if C9 < 0 {
		goto aa
	}
	ff = m.G1
	oN = 0
	Da = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[171])))
	Db = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[168])))
	Dc = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[89])))
	Dd = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[172])))
	bX = Fn6584(m, ff+826096, oN, Da, Db, Dc, Dd)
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
	Df = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[89])))
	Dg = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[171])))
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
	Di = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[173])))
	Dj = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[131])))
	Dk = m.Env.PyDict_SetItem(m, al, Di, Dj)
	a = m.M
	if Dk < 0 {
		u = hQ
		v = al
		goto c
	}
	oT = m.G1
	Dl = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[174])))
	Dm = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[175])))
	Dn = m.Env.PyDict_SetItem(m, al, Dl, Dm)
	a = m.M
	if Dn < 0 {
		u = hQ
		v = al
		goto c
	}
	oU = m.G1
	Do = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[165])))
	Dp = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[166])))
	Dq = m.Env.PyDict_SetItem(m, al, Do, Dp)
	a = m.M
	if Dq < 0 {
		u = hQ
		v = al
		goto c
	}
	fh = m.G1
	oV = 0
	Dr = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[176])))
	Ds = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[168])))
	Dt = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[89])))
	Du = *(*int32)(unsafe.Add(a, uint32(fh)+uint32(_consts[177])))
	bY = Fn6584(m, fh+826112, oV, Dr, Ds, Dt, Du)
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
	Dw = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[89])))
	Dx = *(*int32)(unsafe.Add(a, uint32(oX)+uint32(_consts[176])))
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
	Dz = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[178])))
	DA = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[131])))
	DB = m.Env.PyDict_SetItem(m, aT, Dz, DA)
	a = m.M
	if DB < 0 {
		goto G
	}
	o1 = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[174])))
	DD = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[131])))
	DE = m.Env.PyDict_SetItem(m, aT, DC, DD)
	a = m.M
	if DE < 0 {
		goto G
	}
	o2 = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[165])))
	DG = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[166])))
	DH = m.Env.PyDict_SetItem(m, aT, DF, DG)
	a = m.M
	if DH < 0 {
		goto G
	}
	fj = m.G1
	o3 = 0
	DI = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[179])))
	DJ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[168])))
	DK = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[89])))
	DL = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[180])))
	bZ = Fn6584(m, fj+826128, o3, DI, DJ, DK, DL)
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
	DN = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[89])))
	DO = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[179])))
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
	DQ = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[178])))
	DR = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[131])))
	DS = m.Env.PyDict_SetItem(m, aE, DQ, DR)
	a = m.M
	if DS < 0 {
		u = i5
		v = aE
		goto c
	}
	o9 = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[165])))
	DU = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[181])))
	DV = m.Env.PyDict_SetItem(m, aE, DT, DU)
	a = m.M
	if DV < 0 {
		u = i5
		v = aE
		goto c
	}
	fl = m.G1
	pa = 0
	DW = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[182])))
	DX = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[168])))
	DY = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[89])))
	DZ = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[183])))
	b0 = Fn6584(m, fl+826144, pa, DW, DX, DY, DZ)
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
	D1 = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[89])))
	D2 = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[182])))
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
	D4 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[184])))
	D5 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[185])))
	D6 = m.Env.PyDict_SetItem(m, bn, D4, D5)
	a = m.M
	if D6 < 0 {
		goto ab
	}
	pg = m.G1
	D7 = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[165])))
	D8 = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[166])))
	D9 = m.Env.PyDict_SetItem(m, bn, D7, D8)
	a = m.M
	if D9 < 0 {
		goto ab
	}
	fn = m.G1
	ph = 0
	Ea = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[186])))
	Eb = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[168])))
	Ec = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[89])))
	Ed = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[187])))
	b1 = Fn6584(m, fn+826160, ph, Ea, Eb, Ec, Ed)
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
	Ef = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[89])))
	Eg = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[186])))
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
	Ej = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[188])))
	fp = Fn6581(m, Ej)
	a = m.M
	if fp == 0 {
		e = 1
		d = b
		f = pm
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Ek = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = El
	dU = Fn6585(m, fp, b+52, -2147483647)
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
	Em = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[89])))
	En = *(*int32)(unsafe.Add(a, uint32(pq)+uint32(_consts[189])))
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
	Ep = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[190])))
	Eq = *(*int32)(unsafe.Add(a, uint32(pt)+uint32(_consts[191])))
	Er = m.Env.PyDict_SetItem(m, am, Ep, Eq)
	a = m.M
	if Er < 0 {
		u = hR
		v = am
		goto c
	}
	pu = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[192])))
	Et = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[191])))
	Eu = m.Env.PyDict_SetItem(m, am, Es, Et)
	a = m.M
	if Eu < 0 {
		u = hR
		v = am
		goto c
	}
	pv = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[165])))
	Ew = *(*int32)(unsafe.Add(a, uint32(pv)+uint32(_consts[191])))
	Ex = m.Env.PyDict_SetItem(m, am, Ev, Ew)
	a = m.M
	if Ex < 0 {
		u = hR
		v = am
		goto c
	}
	fq = m.G1
	pw = 0
	Ey = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[193])))
	Ez = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[168])))
	EA = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[89])))
	EB = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[194])))
	b2 = Fn6584(m, fq+826176, pw, Ey, Ez, EA, EB)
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
	ED = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[89])))
	EE = *(*int32)(unsafe.Add(a, uint32(py)+uint32(_consts[193])))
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
	EG = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[190])))
	EH = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[195])))
	EI = m.Env.PyDict_SetItem(m, aU, EG, EH)
	a = m.M
	if EI < 0 {
		goto H
	}
	pC = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[196])))
	EK = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[131])))
	EL = m.Env.PyDict_SetItem(m, aU, EJ, EK)
	a = m.M
	if EL < 0 {
		goto H
	}
	pD = m.G1
	EM = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[165])))
	EN = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[197])))
	EO = m.Env.PyDict_SetItem(m, aU, EM, EN)
	a = m.M
	if EO < 0 {
		goto H
	}
	fs = m.G1
	pE = 0
	EP = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[198])))
	EQ = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[168])))
	ER = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[89])))
	ES = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[199])))
	b3 = Fn6584(m, fs+826192, pE, EP, EQ, ER, ES)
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
	EU = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[89])))
	EV = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[198])))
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
	EY = *(*int32)(unsafe.Add(a, uint32(EX)+uint32(_consts[188])))
	fu = Fn6581(m, EY)
	a = m.M
	if fu == 0 {
		e = 1
		d = b
		f = pJ
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	EZ = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E0
	dV = Fn6585(m, fu, b+52, -2147483647)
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
	E1 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[89])))
	E2 = *(*int32)(unsafe.Add(a, uint32(pN)+uint32(_consts[200])))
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
	E4 = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[201])))
	E5 = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[202])))
	E6 = m.Env.PyDict_SetItem(m, ag, E4, E5)
	a = m.M
	if E6 < 0 {
		u = fv
		v = ag
		goto c
	}
	pR = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[203])))
	E8 = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[204])))
	E9 = m.Env.PyDict_SetItem(m, ag, E7, E8)
	a = m.M
	if E9 < 0 {
		u = fv
		v = ag
		goto c
	}
	pS = m.G1
	Fa = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[165])))
	Fb = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[205])))
	Fc = m.Env.PyDict_SetItem(m, ag, Fa, Fb)
	a = m.M
	if Fc < 0 {
		u = fv
		v = ag
		goto c
	}
	fw = m.G1
	pT = 0
	Fd = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[206])))
	Fe = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[168])))
	Ff = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[89])))
	Fg = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[207])))
	aF = Fn6584(m, fw+826208, pT, Fd, Fe, Ff, Fg)
	a = m.M
	if aF == pT {
		u = fv
		v = ag
		goto c
	}
	Fh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	Fi = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[208])))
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
	Fk = m.G26
	pV = *(*int32)(unsafe.Add(a, uint32(Fk)))
	if 1073741823 < pV {
		goto eU
	}
	Fl = m.G26
	*(*int32)(unsafe.Add(a, uint32(Fl))) = pV + 1
eU:
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = ag
	Fm = m.G26
	*(*int32)(unsafe.Add(a, uint32(i6)+8)) = Fm
	Fn = m.G2
	*(*int32)(unsafe.Add(a, uint32(aF)+72)) = Fn + 3564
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
	Fo = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[89])))
	Fp = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[206])))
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
	Fs = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[146])))
	b4 = Fn6581(m, Fs)
	a = m.M
	if b4 == 0 {
		e = 1
		d = b
		f = 171
		goto a
	}
	Ft = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[209])))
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
	i = Fn6587(m, ab)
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
	t = Fn6588(m, i)
	a = m.M
	if t == 0 {
		wU = i
		wV = ab
		goto bt
	}
	i9 = 171
	ja = m.G1
	p9 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[210])))
	Fx = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[168])))
	Fy = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[211])))
	g = Fn6589(m, t, i, p9, p9, Fx, Fy)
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
	FC = m.G9
	qh = m.G1
	qi = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[212])))
	qj = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[213])))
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
	FF = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[214])))
	FG = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[131])))
	FH = m.Env.PyDict_SetItem(m, aV, FF, FG)
	a = m.M
	if FH < 0 {
		goto I
	}
	qm = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[215])))
	FJ = *(*int32)(unsafe.Add(a, uint32(qm)+uint32(_consts[216])))
	FK = m.Env.PyDict_SetItem(m, aV, FI, FJ)
	a = m.M
	if FK < 0 {
		goto I
	}
	qn = m.G1
	FL = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[165])))
	FM = *(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[197])))
	FN = m.Env.PyDict_SetItem(m, aV, FL, FM)
	a = m.M
	if FN < 0 {
		goto I
	}
	fy = m.G1
	qo = 0
	FO = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[217])))
	FP = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[168])))
	FQ = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[89])))
	FR = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[218])))
	bo = Fn6584(m, fy+826224, qo, FO, FP, FQ, FR)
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
	FU = m.G9
	FV = m.G1
	qp = *(*int32)(unsafe.Add(a, uint32(FV)+uint32(_consts[219])))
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
	FY = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[220])))
	FZ = *(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[131])))
	F0 = m.Env.PyDict_SetItem(m, aW, FY, FZ)
	a = m.M
	if F0 < qv {
		wS = qv
		goto bu
	}
	qx = 0
	qy = m.G1
	F1 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[165])))
	F2 = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[166])))
	F3 = m.Env.PyDict_SetItem(m, aW, F1, F2)
	a = m.M
	if F3 < qx {
		wS = qx
		goto bu
	}
	qz = 0
	fA = m.G1
	F4 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[221])))
	F5 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[168])))
	F6 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[89])))
	F7 = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[222])))
	bp = Fn6584(m, fA+826240, qz, F4, F5, F6, F7)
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
	Ga = m.G9
	Gb = m.G1
	qA = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[223])))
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
	Ge = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[220])))
	Gf = *(*int32)(unsafe.Add(a, uint32(qG)+uint32(_consts[131])))
	Gg = m.Env.PyDict_SetItem(m, bq, Ge, Gf)
	a = m.M
	if Gg < 0 {
		goto ac
	}
	qH = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[165])))
	Gi = *(*int32)(unsafe.Add(a, uint32(qH)+uint32(_consts[166])))
	Gj = m.Env.PyDict_SetItem(m, bq, Gh, Gi)
	a = m.M
	if Gj < 0 {
		goto ac
	}
	fC = m.G1
	qI = 0
	Gk = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[224])))
	Gl = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[168])))
	Gm = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[89])))
	Gn = *(*int32)(unsafe.Add(a, uint32(fC)+uint32(_consts[225])))
	br = Fn6584(m, fC+826256, qI, Gk, Gl, Gm, Gn)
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
	Gq = m.G9
	Gr = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[226])))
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
	Gu = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[227])))
	Gv = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[228])))
	Gw = m.Env.PyDict_SetItem(m, aX, Gu, Gv)
	a = m.M
	if Gw < qP {
		wR = qP
		goto bv
	}
	qR = 0
	qS = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[165])))
	Gy = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[229])))
	Gz = m.Env.PyDict_SetItem(m, aX, Gx, Gy)
	a = m.M
	if Gz < qR {
		wR = qR
		goto bv
	}
	qT = 0
	fE = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[230])))
	GB = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[168])))
	GC = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[89])))
	GD = *(*int32)(unsafe.Add(a, uint32(fE)+uint32(_consts[231])))
	bs = Fn6584(m, fE+826272, qT, GA, GB, GC, GD)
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
	GG = m.G9
	GH = m.G1
	qU = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[232])))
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
	GK = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[215])))
	GL = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[153])))
	GM = m.Env.PyDict_SetItem(m, aY, GK, GL)
	a = m.M
	if GM < 0 {
		goto J
	}
	q1 = m.G1
	GN = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[233])))
	GO = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[234])))
	GP = m.Env.PyDict_SetItem(m, aY, GN, GO)
	a = m.M
	if GP < 0 {
		goto J
	}
	q2 = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[165])))
	GR = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[235])))
	GS = m.Env.PyDict_SetItem(m, aY, GQ, GR)
	a = m.M
	if GS < 0 {
		goto J
	}
	fG = m.G1
	q3 = 0
	GT = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[236])))
	GU = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[168])))
	GV = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[89])))
	GW = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[237])))
	bt = Fn6584(m, fG+826288, q3, GT, GU, GV, GW)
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
	GZ = m.G9
	G4 = m.G1
	q4 = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[238])))
	if GY != GZ {
		goto fe
	}
	Ha = m.Env.PyDict_SetItem(m, g, q4, bt)
	a = m.M
	q5 = Ha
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
	Hb = m.Env.PyObject_SetItem(m, g, q4, bt)
	a = m.M
	q5 = Hb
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
	Hc = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[239])))
	Hd = *(*int32)(unsafe.Add(a, uint32(rb)+uint32(_consts[131])))
	He = m.Env.PyDict_SetItem(m, ah, Hc, Hd)
	a = m.M
	if He < ra {
		jd = ah
		je = ra
		goto ax
	}
	rc = 0
	rd = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[240])))
	Hg = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[131])))
	Hh = m.Env.PyDict_SetItem(m, ah, Hf, Hg)
	a = m.M
	if Hh < rc {
		jd = ah
		je = rc
		goto ax
	}
	re = 0
	rf = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[241])))
	Hj = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[166])))
	Hk = m.Env.PyDict_SetItem(m, ah, Hi, Hj)
	a = m.M
	if re <= Hk {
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
	Hl = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[165])))
	Hm = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[131])))
	Hn = m.Env.PyDict_SetItem(m, ah, Hl, Hm)
	a = m.M
	if Hn < rg {
		goto bw
	}
	fI = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[242])))
	Hp = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[168])))
	Hq = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[89])))
	Hr = *(*int32)(unsafe.Add(a, uint32(fI)+uint32(_consts[243])))
	bu = Fn6584(m, fI+826304, 2, Ho, Hp, Hq, Hr)
	a = m.M
	if bu == 0 {
		goto bw
	}
	Hs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	Ht = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[244])))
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
	cz = Fn6590(m, bu)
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
	Hu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Hv = m.G9
	Hw = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[245])))
	if Hu != Hv {
		goto fm
	}
	Hx = m.Env.PyDict_SetItem(m, g, rl, cz)
	a = m.M
	rm = Hx
fn:
	rn = 0
	if rn <= rm {
		goto fi
	}
	jd = cz
	je = rn
	goto ax
fm:
	Hy = m.Env.PyObject_SetItem(m, g, rl, cz)
	a = m.M
	rm = Hy
	goto fn
fo:
	HM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	HN = m.G9
	HO = m.G1
	rx = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[246])))
	if HM != HN {
		goto fp
	}
	HP = m.Env.PyDict_SetItem(m, g, rx, cB)
	a = m.M
	ry = HP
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
	Hz = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[215])))
	HA = *(*int32)(unsafe.Add(a, uint32(rr)+uint32(_consts[216])))
	HB = m.Env.PyDict_SetItem(m, bv, Hz, HA)
	a = m.M
	if HB < rq {
		jL = rq
		goto af
	}
	jf = 0
	rs = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[165])))
	HD = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[153])))
	HE = m.Env.PyDict_SetItem(m, bv, HC, HD)
	a = m.M
	if HE < jf {
		jL = jf
		goto af
	}
	fK = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[247])))
	HG = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[168])))
	HH = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[89])))
	HI = *(*int32)(unsafe.Add(a, uint32(fK)+uint32(_consts[248])))
	cA = Fn6584(m, fK+826320, 1, HF, HG, HH, HI)
	a = m.M
	if cA == 0 {
		jL = jf
		goto af
	}
	HJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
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
	HK = m.G1
	HL = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cA
	cB = Fn6585(m, HL, b+52, -2147483647)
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
	HQ = m.Env.PyObject_SetItem(m, g, rx, cB)
	a = m.M
	ry = HQ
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
	HR = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[214])))
	HS = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[131])))
	HT = m.Env.PyDict_SetItem(m, bw, HR, HS)
	a = m.M
	if HT < rD {
		jK = rD
		goto ag
	}
	jg = 0
	rF = m.G1
	HU = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[165])))
	HV = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[131])))
	HW = m.Env.PyDict_SetItem(m, bw, HU, HV)
	a = m.M
	if HW < jg {
		jK = jg
		goto ag
	}
	fM = m.G1
	HX = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[250])))
	HY = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[168])))
	HZ = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[89])))
	H0 = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[251])))
	b5 = Fn6584(m, fM+826336, 2, HX, HY, HZ, H0)
	a = m.M
	if b5 == 0 {
		jK = jg
		goto ag
	}
	H1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b5)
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
	cC = Fn6590(m, b5)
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
	H2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H3 = m.G9
	H4 = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[252])))
	if H2 != H3 {
		goto fs
	}
	H5 = m.Env.PyDict_SetItem(m, g, rI, cC)
	a = m.M
	rJ = H5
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
	H6 = m.Env.PyObject_SetItem(m, g, rI, cC)
	a = m.M
	rJ = H6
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
	H7 = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[170])))
	H8 = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[131])))
	H9 = m.Env.PyDict_SetItem(m, bx, H7, H8)
	a = m.M
	if H9 < 0 {
		goto ah
	}
	rP = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[165])))
	Ib = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[166])))
	Ic = m.Env.PyDict_SetItem(m, bx, Ia, Ib)
	a = m.M
	if Ic < 0 {
		goto ah
	}
	fO = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[253])))
	Ie = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[168])))
	If = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[89])))
	Ig = *(*int32)(unsafe.Add(a, uint32(fO)+uint32(_consts[254])))
	cD = Fn6584(m, fO+826352, 1, Id, Ie, If, Ig)
	a = m.M
	if cD == 0 {
		goto ah
	}
	Ih = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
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
	Ii = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cD
	cE = Fn6585(m, Ij, b+52, -2147483647)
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
	Ik = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Il = m.G9
	Im = m.G1
	rS = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[255])))
	if Ik != Il {
		goto fv
	}
	In = m.Env.PyDict_SetItem(m, g, rS, cE)
	a = m.M
	rT = In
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
	Io = m.Env.PyObject_SetItem(m, g, rS, cE)
	a = m.M
	rT = Io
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
	Ip = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[165])))
	Iq = *(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[256])))
	Ir = m.Env.PyDict_SetItem(m, b6, Ip, Iq)
	a = m.M
	if Ir < rY {
		wO = rY
		goto bx
	}
	ji = 0
	fQ = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[257])))
	It = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[168])))
	Iu = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[89])))
	Iv = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[258])))
	by = Fn6584(m, fQ+826368, ji, Is, It, Iu, Iv)
	a = m.M
	if by == ji {
		wO = ji
		goto bx
	}
	Iw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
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
	Ix = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Iy = m.G9
	Iz = m.G1
	r0 = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[259])))
	if Ix != Iy {
		goto fy
	}
	IA = m.Env.PyDict_SetItem(m, g, r0, by)
	a = m.M
	r1 = IA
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
	IB = m.Env.PyObject_SetItem(m, g, r0, by)
	a = m.M
	r1 = IB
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
	IC = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[210])))
	cF = Fn6591(m, t, ID, i, g)
	a = m.M
	if cF == 0 {
		jG = i9
		jH = g
		jI = t
		jJ = i
		goto ai
	}
	IE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	r5 = 0
	r6 = m.G1
	IF = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[89])))
	IG = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[210])))
	IH = m.Env.PyDict_SetItem(m, IF, IG, cF)
	a = m.M
	if !(r5 <= IH) {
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
	II = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[130])))
	aZ = Fn6581(m, IJ)
	a = m.M
	if aZ == 0 {
		e = 1
		d = b
		f = 305
		goto a
	}
	IK = m.G22
	if aZ == IK {
		goto c6
	}
	IL = m.G21
	if aZ == IL {
		goto c6
	}
	IM = m.G5
	if aZ != IM {
		goto fB
	}
c6:
	IN = m.G22
	sh = base.B2i32(aZ == IN)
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
	J6 = m.G1
	J7 = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[188])))
	f0 = Fn6581(m, J7)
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
	I5 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[92])))
	ss = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[260])))
	I6 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[168])))
	I7 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[261])))
	w = Fn6589(m, 0, I5, ss, ss, I6, I7)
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
	IO = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[262])))
	IP = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[185])))
	IQ = m.Env.PyDict_SetItem(m, a0, IO, IP)
	a = m.M
	if IQ < 0 {
		goto K
	}
	sl = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[263])))
	IS = *(*int32)(unsafe.Add(a, uint32(sl)+uint32(_consts[264])))
	IT = m.Env.PyDict_SetItem(m, a0, IR, IS)
	a = m.M
	if IT < 0 {
		goto K
	}
	sm = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[165])))
	IV = *(*int32)(unsafe.Add(a, uint32(sm)+uint32(_consts[200])))
	IW = m.Env.PyDict_SetItem(m, a0, IU, IV)
	a = m.M
	if IW < 0 {
		goto K
	}
	fS = m.G1
	sn = 0
	IX = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[260])))
	IY = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[168])))
	IZ = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[89])))
	I0 = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[265])))
	b7 = Fn6584(m, fS+826384, sn, IX, IY, IZ, I0)
	a = m.M
	if b7 == sn {
		goto K
	}
	I1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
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
	I2 = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[89])))
	I3 = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[260])))
	I4 = m.Env.PyDict_SetItem(m, I2, I3, b7)
	a = m.M
	if !(so <= I4) {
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
	I8 = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[262])))
	I9 = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[185])))
	Ja = m.Env.PyDict_SetItem(m, a1, I8, I9)
	a = m.M
	if Ja < 0 {
		goto L
	}
	su = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[263])))
	Jc = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[266])))
	Jd = m.Env.PyDict_SetItem(m, a1, Jb, Jc)
	a = m.M
	if Jd < 0 {
		goto L
	}
	sv = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[165])))
	Jf = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[197])))
	Jg = m.Env.PyDict_SetItem(m, a1, Je, Jf)
	a = m.M
	if Jg < 0 {
		goto L
	}
	fU = m.G1
	sw = 0
	Jh = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[267])))
	Ji = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[168])))
	Jj = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[89])))
	Jk = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[268])))
	bz = Fn6584(m, fU+826400, sw, Jh, Ji, Jj, Jk)
	a = m.M
	if bz == sw {
		goto L
	}
	Jl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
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
	Jm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Jn = m.G9
	Jo = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[219])))
	if Jm != Jn {
		goto fH
	}
	Jp = m.Env.PyDict_SetItem(m, w, sx, bz)
	a = m.M
	sy = Jp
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
	Jq = m.Env.PyObject_SetItem(m, w, sx, bz)
	a = m.M
	sy = Jq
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
	Jr = m.G1
	Js = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[117])))
	cG = Fn6581(m, Js)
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
	Jt = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[165])))
	Ju = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[131])))
	Jv = m.Env.PyDict_SetItem(m, b8, Jt, Ju)
	a = m.M
	if Jv < sB {
		wL = sB
		goto by
	}
	jk = 0
	fW = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[269])))
	Jx = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[168])))
	Jy = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[89])))
	Jz = *(*int32)(unsafe.Add(a, uint32(fW)+uint32(_consts[270])))
	cH = Fn6584(m, fW+826416, jk, Jw, Jx, Jy, Jz)
	a = m.M
	if cH == jk {
		wL = jk
		goto by
	}
	JA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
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
	cI = Fn6585(m, cG, b+52, -2147483647)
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
	JB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	JC = m.G9
	JD = m.G1
	sI = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[214])))
	if JB != JC {
		goto fK
	}
	JE = m.Env.PyDict_SetItem(m, w, sI, cI)
	a = m.M
	sJ = JE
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
	JF = m.Env.PyObject_SetItem(m, w, sI, cI)
	a = m.M
	sJ = JF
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
	JG = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[271])))
	JH = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[131])))
	JI = m.Env.PyDict_SetItem(m, a2, JG, JH)
	a = m.M
	if JI < 0 {
		goto M
	}
	sO = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[272])))
	JK = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[273])))
	JL = m.Env.PyDict_SetItem(m, a2, JJ, JK)
	a = m.M
	if JL < 0 {
		goto M
	}
	sP = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[165])))
	JN = *(*int32)(unsafe.Add(a, uint32(sP)+uint32(_consts[131])))
	JO = m.Env.PyDict_SetItem(m, a2, JM, JN)
	a = m.M
	if JO < 0 {
		goto M
	}
	fY = m.G1
	sQ = 0
	JP = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[274])))
	JQ = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[168])))
	JR = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[89])))
	JS = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[275])))
	bA = Fn6584(m, fY+826432, sQ, JP, JQ, JR, JS)
	a = m.M
	if bA == sQ {
		goto M
	}
	JT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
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
	JU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	JV = m.G9
	JW = m.G1
	sR = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[276])))
	if JU != JV {
		goto fN
	}
	JX = m.Env.PyDict_SetItem(m, w, sR, bA)
	a = m.M
	sS = JX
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
	JY = m.Env.PyObject_SetItem(m, w, sR, bA)
	a = m.M
	sS = JY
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
	JZ = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[92])))
	J0 = *(*int32)(unsafe.Add(a, uint32(sW)+uint32(_consts[260])))
	J1 = m.G8
	cJ = Fn6591(m, J1, J0, JZ, w)
	a = m.M
	if cJ == 0 {
		aq = 311
		ar = w
		as = 0
		goto f
	}
	J2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	sX = 0
	sY = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[89])))
	J4 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[260])))
	J5 = m.Env.PyDict_SetItem(m, J3, J4, cJ)
	a = m.M
	if !(sX <= J5) {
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
	J8 = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J9
	dW = Fn6585(m, f0, b+52, -2147483647)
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
	Ka = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[89])))
	Kb = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[277])))
	Kc = m.Env.PyDict_SetItem(m, Ka, Kb, dW)
	a = m.M
	if !(s7 <= Kc) {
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
	Kd = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[278])))
	Ke = *(*int32)(unsafe.Add(a, uint32(tb)+uint32(_consts[277])))
	Kf = m.Env.PyDict_SetItem(m, aG, Kd, Ke)
	a = m.M
	if Kf < 0 {
		u = jl
		v = aG
		goto c
	}
	tc = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[165])))
	Kh = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[277])))
	Ki = m.Env.PyDict_SetItem(m, aG, Kg, Kh)
	a = m.M
	if Ki < 0 {
		u = jl
		v = aG
		goto c
	}
	f1 = m.G1
	td = 0
	Kj = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[279])))
	Kk = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[168])))
	Kl = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[89])))
	Km = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[280])))
	b9 = Fn6584(m, f1+826448, td, Kj, Kk, Kl, Km)
	a = m.M
	if b9 == td {
		u = jl
		v = aG
		goto c
	}
	Kn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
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
	Ko = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[89])))
	Kp = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[279])))
	Kq = m.Env.PyDict_SetItem(m, Ko, Kp, b9)
	a = m.M
	if !(te <= Kq) {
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
	Kr = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[281])))
	dX = Fn6585(m, Ks, b+52, -2147483648)
	a = m.M
	if dX == 0 {
		e = 1
		d = b
		f = 355
		goto a
	}
	ti = 0
	tj = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[89])))
	Ku = *(*int32)(unsafe.Add(a, uint32(tj)+uint32(_consts[282])))
	Kv = m.Env.PyDict_SetItem(m, Kt, Ku, dX)
	a = m.M
	if !(ti <= Kv) {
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
	Kw = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[283])))
	Kx = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[284])))
	Ky = m.Env.PyDict_SetItem(m, a3, Kw, Kx)
	a = m.M
	if Ky < 0 {
		goto N
	}
	tn = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[285])))
	KA = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[284])))
	KB = m.Env.PyDict_SetItem(m, a3, Kz, KA)
	a = m.M
	if KB < 0 {
		goto N
	}
	to = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[165])))
	KD = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[166])))
	KE = m.Env.PyDict_SetItem(m, a3, KC, KD)
	a = m.M
	if KE < 0 {
		goto N
	}
	f3 = m.G1
	tp = 0
	KF = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[286])))
	KG = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[168])))
	KH = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[89])))
	KI = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[287])))
	ca = Fn6584(m, f3+826464, tp, KF, KG, KH, KI)
	a = m.M
	if ca == tp {
		goto N
	}
	KJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ca)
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
	KK = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[89])))
	KL = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[286])))
	KM = m.Env.PyDict_SetItem(m, KK, KL, ca)
	a = m.M
	if !(tq <= KM) {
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
	KN = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[288])))
	KO = *(*int32)(unsafe.Add(a, uint32(tu)+uint32(_consts[131])))
	KP = m.Env.PyDict_SetItem(m, an, KN, KO)
	a = m.M
	if KP < 0 {
		u = hT
		v = an
		goto c
	}
	tv = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[289])))
	KR = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[131])))
	KS = m.Env.PyDict_SetItem(m, an, KQ, KR)
	a = m.M
	if KS < 0 {
		u = hT
		v = an
		goto c
	}
	tw = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[165])))
	KU = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[131])))
	KV = m.Env.PyDict_SetItem(m, an, KT, KU)
	a = m.M
	if KV < 0 {
		u = hT
		v = an
		goto c
	}
	f5 = m.G1
	tx = 0
	KW = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[290])))
	KX = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[168])))
	KY = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[89])))
	KZ = *(*int32)(unsafe.Add(a, uint32(f5)+uint32(_consts[291])))
	cb = Fn6584(m, f5+826480, tx, KW, KX, KY, KZ)
	a = m.M
	if cb == tx {
		u = hT
		v = an
		goto c
	}
	K0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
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
	K1 = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[89])))
	K2 = *(*int32)(unsafe.Add(a, uint32(tz)+uint32(_consts[290])))
	K3 = m.Env.PyDict_SetItem(m, K1, K2, cb)
	a = m.M
	if !(ty <= K3) {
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
	K4 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[92])))
	tD = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[138])))
	K5 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[168])))
	K6 = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[292])))
	y = Fn6589(m, tC, K4, tD, tD, K5, K6)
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
	K7 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[293])))
	K8 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[294])))
	K9 = m.Env.PyDict_SetItem(m, bB, K7, K8)
	a = m.M
	if K9 < 0 {
		c3 = tE
		c4 = bB
		goto p
	}
	La = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Lb = m.G9
	Lc = m.G1
	tG = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[295])))
	if La != Lb {
		goto fQ
	}
	Ld = m.Env.PyDict_SetItem(m, y, tG, bB)
	a = m.M
	tH = Ld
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
	Le = m.Env.PyObject_SetItem(m, y, tG, bB)
	a = m.M
	tH = Le
	goto fR
fS:
	jm = 387
	tK = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[296])))
	Lg = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[185])))
	Lh = m.Env.PyDict_SetItem(m, aH, Lf, Lg)
	a = m.M
	if Lh < 0 {
		c3 = jm
		c4 = aH
		goto p
	}
	tL = m.G1
	Li = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[165])))
	Lj = *(*int32)(unsafe.Add(a, uint32(tL)+uint32(_consts[131])))
	Lk = m.Env.PyDict_SetItem(m, aH, Li, Lj)
	a = m.M
	if Lk < 0 {
		c3 = jm
		c4 = aH
		goto p
	}
	f7 = m.G1
	tM = 0
	Ll = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[297])))
	Lm = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[168])))
	Ln = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[89])))
	Lo = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[298])))
	bC = Fn6584(m, f7+826496, tM, Ll, Lm, Ln, Lo)
	a = m.M
	if bC == tM {
		c3 = jm
		c4 = aH
		goto p
	}
	Lp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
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
	Lq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Lr = m.G9
	Ls = m.G1
	tN = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[299])))
	if Lq != Lr {
		goto fT
	}
	Lt = m.Env.PyDict_SetItem(m, y, tN, bC)
	a = m.M
	tO = Lt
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
	Lu = m.Env.PyObject_SetItem(m, y, tN, bC)
	a = m.M
	tO = Lu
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
	Lv = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[130])))
	a4 = Fn6581(m, Lw)
	a = m.M
	if a4 == 0 {
		W = c
		X = b
		Y = 394
		Z = y
		aa = jn
		goto e
	}
	Lx = m.G22
	if a4 == Lx {
		goto dn
	}
	Ly = m.G21
	if a4 == Ly {
		goto dn
	}
	Lz = m.G5
	if a4 != Lz {
		goto fW
	}
dn:
	LA = m.G22
	tV = base.B2i32(a4 == LA)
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
	LR = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[92])))
	LS = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[138])))
	LT = m.G8
	aI = Fn6591(m, LT, LS, LR, y)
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
	LB = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[296])))
	LC = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[185])))
	LD = m.Env.PyDict_SetItem(m, a5, LB, LC)
	a = m.M
	if LD < tY {
		wJ = tY
		goto bz
	}
	t1 = 0
	t2 = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[165])))
	LF = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[166])))
	LG = m.Env.PyDict_SetItem(m, a5, LE, LF)
	a = m.M
	if LG < t1 {
		wJ = t1
		goto bz
	}
	t3 = 0
	f9 = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[300])))
	LI = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[168])))
	LJ = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[89])))
	LK = *(*int32)(unsafe.Add(a, uint32(f9)+uint32(_consts[301])))
	bD = Fn6584(m, f9+826512, t3, LH, LI, LJ, LK)
	a = m.M
	if bD == 0 {
		hZ = tZ
		h0 = a5
		h1 = 0
		h2 = t3
		goto O
	}
	LL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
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
	LM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	LN = m.G9
	LO = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[302])))
	if LM != LN {
		goto f0
	}
	LP = m.Env.PyDict_SetItem(m, y, t4, bD)
	a = m.M
	t5 = LP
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
	LQ = m.Env.PyObject_SetItem(m, y, t4, bD)
	a = m.M
	t5 = LQ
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
	LU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	jo = 378
	LV = m.G1
	LW = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[101])))
	cc = Fn6581(m, LW)
	a = m.M
	if cc == 0 {
		c3 = jo
		c4 = aI
		goto p
	}
	LX = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[303])))
	LY = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	ub = *(*int32)(unsafe.Add(a, uint32(LY)+72))
	if ub == 0 {
		goto f3
	}
	LZ = m.T0[ub].(func(*base.Module, int32, int32) int32)(m, cc, ua)
	a = m.M
	cK = LZ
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
	L0 = m.Env.PyObject_GetAttr(m, cc, ua)
	a = m.M
	cK = L0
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
	uf = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uf
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = uf
	ug = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ug
	L3 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[304])))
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
	Mb = m.G1
	Mc = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[188])))
	dZ = Fn6581(m, Mc)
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
	Md = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Md
	Me = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Me
	cM = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[305])))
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
	Mi = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[188])))
	gc = Fn6581(m, Mj)
	a = m.M
	if gc == 0 {
		e = 1
		d = b
		f = uN
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	Mk = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ml
	d1 = Fn6585(m, gc, b+52, -2147483647)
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
	Mm = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[89])))
	Mn = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[306])))
	Mo = m.Env.PyDict_SetItem(m, Mm, Mn, d1)
	a = m.M
	if !(jw <= Mo) {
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
	Mp = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[132])))
	bE = Fn6581(m, Mq)
	a = m.M
	if bE == 0 {
		e = 1
		d = b
		f = 404
		goto a
	}
	Mr = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[137])))
	cN = Fn6581(m, Ms)
	a = m.M
	if cN == 0 {
		W = c
		X = b
		Y = 404
		Z = bE
		aa = jw
		goto e
	}
	Mt = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[306])))
	d2 = Fn6581(m, Mu)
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
	d4 = Fn6582(m, bE, d3)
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
	x = Fn6587(m, ac)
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
	A = Fn6588(m, x)
	a = m.M
	if A == 0 {
		wH = x
		wI = ac
		goto bA
	}
	jx = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[307])))
	Mv = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[168])))
	Mw = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[308])))
	j = Fn6589(m, A, x, u8, u8, Mv, Mw)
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
	Mx = m.G1
	My = m.Env.PyDict_SetItemString(m, j, Mx+95045, ac)
	a = m.M
	if !(va <= My) {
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
	Mz = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[309])))
	MA = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[310])))
	MB = m.Env.PyDict_SetItem(m, aK, Mz, MA)
	a = m.M
	if !(vd <= MB) {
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
	MC = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[165])))
	MD = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[197])))
	ME = m.Env.PyDict_SetItem(m, aK, MC, MD)
	a = m.M
	if ME < 0 {
		cY = hV
		cZ = A
		c0 = x
		c1 = aK
		c2 = j
		goto q
	}
	gd = m.G1
	vg = 0
	MF = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[311])))
	MG = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[168])))
	MH = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[89])))
	MI = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[312])))
	bF = Fn6584(m, gd+826528, vg, MF, MG, MH, MI)
	a = m.M
	if bF == vg {
		cY = hV
		cZ = A
		c0 = x
		c1 = aK
		c2 = j
		goto q
	}
	MJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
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
	MK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ML = m.G9
	MM = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[219])))
	if MK != ML {
		goto gc
	}
	MN = m.Env.PyDict_SetItem(m, j, vh, bF)
	a = m.M
	vi = MN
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
	MO = m.Env.PyObject_SetItem(m, j, vh, bF)
	a = m.M
	vi = MO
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
	MP = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(MP)+uint32(_consts[135])))
	a6 = Fn6581(m, MQ)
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
	MR = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[271])))
	MS = *(*int32)(unsafe.Add(a, uint32(vo)+uint32(_consts[197])))
	MT = m.Env.PyDict_SetItem(m, ao, MR, MS)
	a = m.M
	if MT < vn {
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
	MU = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[313])))
	MV = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[314])))
	MW = m.Env.PyDict_SetItem(m, ao, MU, MV)
	a = m.M
	if MW < vp {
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
	MX = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[165])))
	MY = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[306])))
	MZ = m.Env.PyDict_SetItem(m, ao, MX, MY)
	a = m.M
	if MZ < vr {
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
	M0 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[315])))
	M1 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[168])))
	M2 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[89])))
	M3 = *(*int32)(unsafe.Add(a, uint32(gg)+uint32(_consts[316])))
	cO = Fn6584(m, gg+826544, jy, M0, M1, M2, M3)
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
	M4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cO)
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
	cP = Fn6585(m, a6, b+52, -2147483647)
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
	M5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	M6 = m.G9
	M7 = m.G1
	vx = *(*int32)(unsafe.Add(a, uint32(M7)+uint32(_consts[276])))
	if M5 != M6 {
		goto gf
	}
	M8 = m.Env.PyDict_SetItem(m, j, vx, cP)
	a = m.M
	vy = M8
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
	M9 = m.Env.PyObject_SetItem(m, j, vx, cP)
	a = m.M
	vy = M9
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
	Na = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(Na)+uint32(_consts[135])))
	a7 = Fn6581(m, Nb)
	a = m.M
	if a7 == 0 {
		goto bD
	}
	jz = 419
	Nc = m.G1
	Nd = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[142])))
	d5 = Fn6581(m, Nd)
	a = m.M
	if d5 == 0 {
		goto bE
	}
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hW
	Ne = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ne
	vC = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Nf
	cQ = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[318])))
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
	Ng = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[271])))
	Nh = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[137])))
	Ni = m.Env.PyDict_SetItem(m, a8, Ng, Nh)
	a = m.M
	if Ni < vI {
		hY = vI
		goto P
	}
	vK = 0
	vL = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[313])))
	Nk = *(*int32)(unsafe.Add(a, uint32(vL)+uint32(_consts[314])))
	Nl = m.Env.PyDict_SetItem(m, a8, Nj, Nk)
	a = m.M
	if Nl < vK {
		hY = vK
		goto P
	}
	vM = 0
	vN = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[165])))
	Nn = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[306])))
	No = m.Env.PyDict_SetItem(m, a8, Nm, Nn)
	a = m.M
	if No < vM {
		hY = vM
		goto P
	}
	jA = 0
	gj = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[315])))
	Nq = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[168])))
	Nr = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[89])))
	Ns = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[319])))
	cS = Fn6584(m, gj+826560, jA, Np, Nq, Nr, Ns)
	a = m.M
	if cS == jA {
		hY = jA
		goto P
	}
	Nt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cS)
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
	gl = Fn6585(m, cR, b+52, -2147483647)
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
	cT = Fn6585(m, a7, b+52, -2147483647)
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
	Nu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	Nv = m.G9
	Nw = m.G1
	vW = *(*int32)(unsafe.Add(a, uint32(Nw)+uint32(_consts[276])))
	if Nu != Nv {
		goto gj
	}
	Nx = m.Env.PyDict_SetItem(m, j, vW, cT)
	a = m.M
	vX = Nx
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
	Ny = m.Env.PyObject_SetItem(m, j, vW, cT)
	a = m.M
	vX = Ny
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
	Nz = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[271])))
	NA = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[320])))
	NB = m.Env.PyDict_SetItem(m, ap, Nz, NA)
	a = m.M
	if NB < v1 {
		cV = hX
		cW = ap
		cX = v1
		goto w
	}
	v3 = 0
	v4 = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[313])))
	ND = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[314])))
	NE = m.Env.PyDict_SetItem(m, ap, NC, ND)
	a = m.M
	if NE < v3 {
		cV = hX
		cW = ap
		cX = v3
		goto w
	}
	v5 = 0
	v6 = m.G1
	NF = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[165])))
	NG = *(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[306])))
	NH = m.Env.PyDict_SetItem(m, ap, NF, NG)
	a = m.M
	if NH < v5 {
		cV = hX
		cW = ap
		cX = v5
		goto w
	}
	jB = 0
	gm = m.G1
	NI = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[315])))
	NJ = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[168])))
	NK = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[89])))
	NL = *(*int32)(unsafe.Add(a, uint32(gm)+uint32(_consts[321])))
	bG = Fn6584(m, gm+826576, jB, NI, NJ, NK, NL)
	a = m.M
	if bG == jB {
		cV = hX
		cW = ap
		cX = jB
		goto w
	}
	NM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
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
	NN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	NO = m.G9
	NP = m.G1
	v7 = *(*int32)(unsafe.Add(a, uint32(NP)+uint32(_consts[276])))
	if NN != NO {
		goto gm
	}
	NQ = m.Env.PyDict_SetItem(m, j, v7, bG)
	a = m.M
	v8 = NQ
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
	NR = m.Env.PyObject_SetItem(m, j, v7, bG)
	a = m.M
	v8 = NR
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
	NS = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[307])))
	cU = Fn6591(m, A, NT, x, j)
	a = m.M
	if cU == 0 {
		wc = 0
		wE = wc
		wF = j
		wG = wc
		goto bB
	}
	NU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cU)
	a = m.M
	wd = 0
	we = m.G1
	NV = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[89])))
	NW = *(*int32)(unsafe.Add(a, uint32(we)+uint32(_consts[307])))
	NX = m.Env.PyDict_SetItem(m, NV, NW, cU)
	a = m.M
	if !(wd <= NX) {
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
	NY = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[322])))
	NZ = *(*int32)(unsafe.Add(a, uint32(wn)+uint32(_consts[323])))
	N0 = m.Env.PyDict_SetItem(m, cd, NY, NZ)
	a = m.M
	if N0 < 0 {
		goto aQ
	}
	wo = m.G1
	N1 = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[324])))
	N2 = *(*int32)(unsafe.Add(a, uint32(wo)+uint32(_consts[325])))
	N3 = m.Env.PyDict_SetItem(m, cd, N1, N2)
	a = m.M
	if N3 < 0 {
		goto aQ
	}
	wp = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[89])))
	N5 = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[326])))
	N6 = m.Env.PyDict_SetItem(m, N4, N5, cd)
	a = m.M
	if N6 < 0 {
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
	Oe = m.Env.PyErr_Occurred(m)
	a = m.M
	if Oe != 0 {
		bQ = d
		goto l
	}
	Of = m.G1
	Og = m.G3
	Oh = *(*int32)(unsafe.Add(a, uint32(Og)))
	m.Env.PyErr_SetString(m, Oh, Of+20368)
	a = m.M
	bQ = d
	goto l
d3:
	x1 = 0
	goto d4
}
func Fn9071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, ah, b, ai, t, u, D, v, E, w, F, aj, ak, al, k, am int32
	var an, ao, l, G, H, x, I, y, J, z, K, c, L, f, ap, aq int32
	var n, ar, as, at, o, N, O, p, P, Q, R, g, h, S, T, A int32
	var B, U, V, d, e, q, r, i, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, s, af, ag, j int32
	var au int64
	_, _ = ao, at
	C = 0
	ah = m.G0
	b = ah - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ai = m.G1
	au = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[327])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	if l3 == C {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto j
	}
	switch l2 + -2 {
	case 0:
		goto k
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 60077
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27185
	ar = m.G10
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_Format(m, as, n+122245, b)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if o == 0 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = O
	if O != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	if Q != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	R = m.G1
	Fn8890(m, R+59969, 1992, R+2197)
	a = m.M
	j = 0
b:
	m.G0 = b + 80
	return j
c:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	i = Fn8876(m, e, q, r)
	a = m.M
	if d == 0 {
		goto g
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto g
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto l
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if i != 0 {
		goto p
	}
	aa = m.G1
	Fn8890(m, aa+59969, 1995, aa+2197)
	a = m.M
p:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if f == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ae
	if ae != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if s == 0 {
		j = i
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < af {
		j = i
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ag
	if ag != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = i
	goto b
q:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = S + 1
r:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < T {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = T + 1
s:
	A = 2
	B = b + 72
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		d = h
		e = g
		q = B
		r = A
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		d = h
		e = g
		q = B
		r = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = h
	e = g
	q = B
	r = A
	goto c
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
t:
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = m.G27
	if ap == aq {
		goto q
	}
	d = 0
	e = c
	q = b + 76
	r = -2147483647
	goto c
j:
	if l2 != 3 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = J + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < K {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = K + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z
	goto i
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < E {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < F {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = F + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	aj = m.G1
	ak = Fn8994(m, l3, l1+l2<<2, b+72, b+64, l2+-2, t, aj+60077)
	a = m.M
	if ak < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if al != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 60077
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27185
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, k+122245, b+32)
	a = m.M
	goto d
n:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < D {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = D + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	goto k
}
