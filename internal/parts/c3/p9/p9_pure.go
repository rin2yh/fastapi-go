//go:build !arm64 && !amd64

package p9

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p8"
	"unsafe"
)

func Fn279(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b < 0 {
		goto a
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if c != 0 {
		goto b
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
a:
	Fn280(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
b:
	return
}
func Fn514(m *base.Module, l0 int32) int32 {
	a := m.M
	var Qc, b, Qd, qh, Qe, Qf, Qg, qi, qj, jX, l3, qk, ql, qm, qn, qo int32
	var qp, l4, Qh, Qi, Qj, Qk, l5, qq, l6, qr, Ql, qs, l7, Qm, qt, Qn int32
	var qu, qv, qw, qx, qy, qz, qA, l8, bH, hi, qB, qC, l9, Qo, Qp, f0 int32
	var jY, ej, Qq, Qr, qD, qE, Qs, qF, qG, ma, hj, Qt, Qu, mb, jZ, mc int32
	var md, j0, j1, me, mf, j2, mg, Qv, qH, qI, j3, Qw, j4, qJ, qK, Qx int32
	var qL, qM, mh, j5, qN, Qy, qO, qP, mi, mj, qQ, qR, qS, qT, qU, mk int32
	var f1, Qz, QA, QB, qV, f2, QC, qW, QD, qX, QE, qY, QF, qZ, QG, q0 int32
	var QH, q1, QI, hk, hl, q2, q3, q4, q5, q6, QJ, q7, QK, QL, QM, q8 int32
	var hm, q9, ra, rb, rc, QN, QO, rd, QP, QQ, ml, QR, re, QS, QT, QU int32
	var mm, QV, QW, QX, QY, mn, QZ, Q0, rf, Q1, Q2, Q3, Q4, Q5, Q6, Q7 int32
	var Q8, Q9, Ra, Rb, Rc, Rd, Re, j6, Rf, Rg, f3, rg, Rh, Ri, Rj, rh int32
	var ri, hn, rj, Rk, f4, j7, mo, rk, f5, Rl, Rm, Rn, rl, rm, rn, ro int32
	var rp, bI, Ro, Rp, Rq, Rr, Rs, Rt, Ru, Rv, Rw, Rx, Ry, Rz, f6, bL int32
	var RA, RB, RC, RD, RE, RF, RG, RH, RI, RJ, RK, mp, rq, f7, RL, RM int32
	var RN, rr, rs, rt, ru, rv, rw, RO, ah, RP, ek, rx, RQ, ry, f8, rz int32
	var RR, RS, RT, f9, rA, rB, rC, rD, mq, RU, RV, RW, cw, rE, rF, j8 int32
	var rG, ga, rH, RX, RY, RZ, rI, rJ, gb, rK, R0, R1, R2, gc, rL, rM int32
	var rN, rO, mr, R3, R4, R5, cx, rP, rQ, j9, rR, gd, rS, R6, R7, R8 int32
	var rT, rU, ge, rV, R9, Sa, Sb, gf, rW, rX, rY, rZ, Sc, Sd, cy, Se int32
	var Sf, Sg, Sh, r0, r1, r2, r3, r4, ka, Si, Sj, gg, r5, Sk, Sl, Sm int32
	var r6, r7, r8, Sn, So, el, r9, Sp, sa, gh, sb, Sq, Sr, Ss, gi, sc int32
	var sd, se, sf, sg, St, Su, em, sh, Sv, si, gj, sj, Sw, Sx, Sy, gk int32
	var sk, sl, sm, sn, so, Sz, SA, en, sp, SB, sq, gl, sr, SC, SD, SE int32
	var gm, ss, st, su, sv, sw, SF, SG, eo, sx, SH, sy, gn, sz, SI, SJ int32
	var SK, gp, sA, sB, sC, sD, SL, SM, di, kb, ms, SN, SO, gq, sE, gr int32
	var sF, sG, gs, gt, sH, sI, sJ, sK, mt, sL, SP, SQ, SR, sM, sN, SS int32
	var ST, gu, sO, aO, sP, sQ, sR, ai, sS, sT, aS, ar, ho, mu, SU, SV int32
	var SW, SX, aC, sU, sV, SY, aw, kc, sW, SZ, S0, sX, sY, V, sZ, s0 int32
	var S1, S2, S3, s1, s2, S4, S5, S6, s3, s4, S7, S8, S9, s5, s6, Ta int32
	var Tb, Tc, s7, s8, Td, Te, Tf, s9, ta, Tg, Th, Ti, tb, tc, Tj, Tk int32
	var Tl, td, te, Tm, Tn, To, tf, tg, Tp, Tq, Tr, th, ti, Ts, Tt, Tu int32
	var Tv, Tw, Tx, tj, Ty, Tz, tk, tl, tm, tn, TA, TB, ep, TC, to, TD int32
	var TE, TF, kd, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, TG, TH, gv int32
	var mv, tz, aT, tA, tB, tC, bM, gw, tD, tE, b8, tF, ke, TI, TJ, TK int32
	var TL, cz, tG, tH, TM, b9, mw, tI, TN, TO, tJ, tK, aU, mx, tL, tM int32
	var TP, TQ, TR, tN, tO, TS, TT, TU, tP, tQ, TV, TW, TX, tR, tS, TY int32
	var TZ, T1, tT, tU, T2, T3, T4, T5, T6, T7, tV, T8, T9, tW, tX, tY int32
	var tZ, Ua, Ub, t0, eq, t1, t2, t3, t4, t5, Uc, t6, Ud, Ue, Uf, kf int32
	var t7, t8, t9, ua, ub, uc, ud, ue, uf, ug, uh, Ug, Uh, Ui, Uj, Uk int32
	var aV, ui, bN, er, uj, uk, ul, cA, my, um, kg, un, uo, Ul, cN, mz int32
	var up, Um, Un, kh, uq, ur, us, Uo, Up, es, mA, Uq, ut, Ur, Us, Ut int32
	var hp, uu, uv, uw, ux, uy, uz, uA, uB, uC, Uu, Uv, a8, Uw, Ux, bO int32
	var dj, dk, Uy, Uz, et, mB, uD, UA, gx, mC, cO, ki, uE, uF, uG, uH int32
	var UB, UC, eu, UD, gy, uI, gz, uJ, uK, uL, uM, gA, uN, uO, uP, uQ int32
	var gB, hq, uR, uS, uT, uU, UE, UF, UG, gC, uV, uW, gD, uX, uY, uZ int32
	var u0, u1, u2, UH, UI, UJ, u3, u4, aW, UK, UL, UM, UN, UO, UP, UQ int32
	var UR, US, UT, UU, UV, UW, UX, UY, UZ, U0, gE, u5, u6, U1, U2, U3 int32
	var u7, u8, u9, U4, U5, U6, U7, va, U8, U9, Va, Vb, vb, Vc, Vd, Ve int32
	var Vf, vc, Vg, Vh, Vi, Vj, vd, Vk, Vl, Vm, Vn, mD, Vo, Vp, Vq, Vr int32
	var mE, Vs, Vt, Vu, Vv, mF, Vw, Vx, Vy, Vz, mG, VA, VB, VC, VD, mH int32
	var VE, VF, VG, VH, mI, VI, VJ, VK, VL, dl, ve, VM, VN, VO, hr, vf int32
	var VP, VQ, VR, VS, dm, VT, hs, vg, vh, VU, VV, VW, vi, vj, dn, vk int32
	var vl, VX, VY, VZ, mJ, ht, V0, V1, V2, V3, do, V4, hu, vm, vn, V5 int32
	var V6, V7, vo, vp, dp, vq, V8, V9, Wa, hv, vr, Wb, Wc, Wd, We, dq int32
	var Wf, hw, vs, vt, Wg, Wh, Wi, vu, vv, dr, vw, vx, Wj, Wk, Wl, mK int32
	var hx, Wm, Wn, Wo, Wp, ds, Wq, hy, vy, vz, Wr, Ws, Wt, vA, vB, dt int32
	var vC, Wu, Wv, Ww, hz, vD, Wx, Wy, Wz, WA, du, WB, hA, mL, vE, WC int32
	var WD, WE, vF, vG, WF, vH, aX, vI, mM, s, vJ, vK, vL, t, vM, vN int32
	var vO, vP, kj, vQ, vR, WG, c, kk, vS, WH, WI, vT, vU, mN, r, mO int32
	var ca, vV, vW, WJ, WK, WL, vX, vY, WM, WN, WO, vZ, v0, WP, WQ, WR int32
	var v1, v2, WS, WT, WU, v3, v4, WV, WW, WX, WY, WZ, W0, v5, W1, W2 int32
	var v6, v7, v8, v9, W3, W4, W5, wa, W6, W7, W8, W9, wb, wc, Xa, Xb int32
	var wd, we, wf, Xc, Xd, wg, wh, Xe, Xf, wi, wj, wk, Xg, Xh, wl, wm int32
	var Xi, Xj, Xk, wn, Xl, Xm, Xn, Xo, wo, wp, Xp, Xq, Xr, wq, Xs, Xt int32
	var Xu, Xv, wr, ws, Xw, Xx, Xy, wt, Xz, XA, XB, XC, wu, wv, XD, XE int32
	var XF, ww, XG, XH, XI, XJ, wx, wy, wz, wA, ev, wB, wC, XK, XL, XM int32
	var wD, XN, XO, wE, kl, wF, wG, XP, XQ, wH, wI, wJ, XR, XS, wK, km int32
	var hB, XT, XU, ew, cP, wL, wM, XV, XW, XX, mP, wN, XY, XZ, X0, hC int32
	var X1, X2, X3, X4, ex, X5, hD, wO, gF, wP, wQ, wR, wS, X6, X7, X8 int32
	var kn, wT, wU, bP, W, wV, X9, Ya, Yb, Yc, wW, Yd, Ye, Yf, Yg, wX int32
	var Yh, Yi, Yj, Yk, wY, Yl, Ym, Yn, Yo, wZ, w0, Yp, Yq, Yr, w1, Ys int32
	var Yt, Yu, Yv, w2, Yw, Yx, Yy, Yz, w3, YA, YB, YC, YD, mQ, YE, YF int32
	var YG, YH, aD, w4, w5, YI, YJ, YK, w6, w7, YL, YM, YN, w8, w9, YO int32
	var YP, YQ, xa, xb, YR, YS, YT, xc, xd, YU, YV, YW, xe, xf, YX, YY int32
	var YZ, xg, xh, Y0, Y1, Y2, xi, xj, Y3, Y4, Y5, xk, xl, Y6, Y7, Y8 int32
	var xm, xn, Y9, Za, Zb, xo, xp, Zc, Zd, Ze, xq, xr, Zf, Zg, Zh, mR int32
	var hE, Zi, Zj, Zk, Zl, cB, Zm, xs, xt, xu, xv, xw, xx, Zn, Zo, Zp int32
	var xy, Zq, Zr, xz, xA, mS, xB, xC, hF, bE, xD, Zs, Zt, Zu, Zv, xE int32
	var Zw, Zx, Zy, Zz, xF, ZA, ZB, ZC, ZD, xG, ZE, ZF, ZG, ZH, xH, ZI int32
	var ZJ, ZK, ZL, mT, ZM, ZN, ZO, ZP, aP, xI, xJ, ZQ, ZR, ZS, xK, xL int32
	var ZT, ZU, ZV, xM, xN, ZW, ZX, ZY, xO, xP, ZZ, Z0, Z1, xQ, xR, Z2 int32
	var Z3, Z4, xS, xT, Z5, Z6, Z7, xU, xV, Z8, Z9, aaa, xW, xX, aab, aac int32
	var aad, xY, xZ, aae, aaf, aag, mU, x0, aah, aai, aaj, hG, aak, aal, aam, aan int32
	var cQ, aao, x1, x2, x3, x4, x5, x6, ey, x7, x8, aap, aaq, aar, x9, aas int32
	var aat, ya, yb, mV, yc, yd, ko, cR, ye, yf, aau, aav, aaw, mW, yg, aax int32
	var aay, aaz, hH, aaA, aaB, aaC, aaD, dv, aaE, hI, ez, yh, yi, aaF, aaG, aaH int32
	var yj, aaI, aaJ, yk, yl, ym, yn, kp, dw, yo, yp, aaK, aaL, aaM, hJ, aaN int32
	var aaO, aaP, aaQ, dx, aaR, hK, eA, yq, yr, aaS, aaT, aaU, ys, aaV, aaW, yt int32
	var yu, yv, yw, gG, bQ, yx, yy, aaX, aaY, aaZ, mX, yz, yA, aa0, aa1, aa2 int32
	var yB, yC, aa3, aa4, aa5, yD, aa6, aa7, aa8, hL, aa9, aba, abb, abc, dy, abd int32
	var hM, eB, yE, yF, abe, abf, abg, yG, abh, abi, yH, yI, yJ, yK, hN, cb int32
	var yL, yM, abj, abk, abl, yN, yO, abm, abn, abo, yP, yQ, abp, abq, abr, yR int32
	var abs, abt, abu, hO, abv, abw, abx, aby, dz, abz, hP, eC, yS, yT, abA, abB int32
	var abC, yU, abD, abE, yV, yW, yX, yY, kq, cS, yZ, y0, abF, abG, abH, mY int32
	var y1, abI, abJ, abK, hQ, abL, abM, abN, abO, eD, abP, hR, mZ, abQ, abR, eE int32
	var y2, y3, abS, abT, abU, y4, abV, abW, y5, y6, y7, y8, gH, cd, y9, abX int32
	var abY, abZ, za, ab0, ab1, ab2, hS, ab3, ab4, ab5, ab6, eF, ab7, hT, m0, ab8 int32
	var ab9, eG, zb, zc, aca, acb, acc, zd, acd, ace, ze, zf, zg, zh, kr, cC int32
	var zi, zj, acf, acg, ach, zk, zl, aci, acj, ack, m1, zm, acl, acm, acn, hU int32
	var aco, acp, acq, acr, cT, acs, act, m2, zn, hV, eH, zo, zp, acu, acv, acw int32
	var zq, acx, acy, zr, zs, zt, zu, ks, cU, zv, zw, acz, acA, acB, m3, zx int32
	var acC, acD, acE, hW, acF, acG, acH, acI, dA, acJ, hX, eI, zy, zz, acK, acL int32
	var acM, zA, acN, acO, zB, zC, zD, zE, kt, cV, zF, zG, acP, acQ, acR, m4 int32
	var zH, acS, acT, acU, hY, acV, acW, acX, acY, eJ, acZ, hZ, m5, ac0, ac1, eK int32
	var zI, zJ, ac2, ac3, ac4, zK, ac5, ac6, zL, zM, zN, zO, h0, cD, zP, zQ int32
	var ac7, ac8, ac9, m6, zR, ada, adb, adc, h1, add, ade, adf, adg, dB, adh, h2 int32
	var eL, zS, zT, adi, adj, adk, zU, adl, adm, zV, zW, zX, zY, m7, dC, zZ int32
	var z0, adn, ado, adp, m8, h3, adq, adr, ads, adt, cE, adu, adv, h4, adw, adx int32
	var ady, z1, adz, adA, z2, ku, z3, z4, z5, adB, adC, dD, adD, z6, z7, z8 int32
	var adE, adF, adG, h5, z9, Aa, Ab, Ac, Ad, Ae, Af, Ag, adH, adI, gI, Ah int32
	var a9, Ai, Aj, Ak, aY, Al, Am, m9, h6, bJ, na, An, Ao, adJ, aJ, Ap int32
	var adK, adL, Aq, Ar, As, cF, At, adM, adN, adO, Au, adP, adQ, adR, adS, adT int32
	var adU, Av, adV, adW, Aw, nb, Ax, Ay, adX, adY, Az, AA, AB, adZ, ad0, AC int32
	var AD, nc, nd, ad1, ad2, eM, ad3, AE, ad4, ad5, ad6, ne, AF, AG, AH, AI int32
	var AJ, AK, AL, AM, ad7, ad8, gJ, AN, AO, ba, kv, AP, AQ, AR, aE, AS int32
	var AT, AU, aZ, AV, AW, AX, ad9, U, h7, AY, aea, aeb, AZ, A0, aec, aed int32
	var aee, A1, aef, aeg, aeh, aei, A2, A3, aej, aek, A4, A5, A6, ael, aem, A7 int32
	var A8, nf, ng, cW, A9, aen, aeo, aep, kw, aeq, aer, aes, Ba, aet, aeu, Bb int32
	var nh, Bc, Bd, kx, cX, Be, Bf, aev, aew, aex, ni, Bg, aey, aez, aeA, h8 int32
	var aeB, aeC, aeD, aeE, eN, aeF, h9, nj, aeG, aeH, eO, Bh, Bi, aeI, aeJ, aeK int32
	var Bj, aeL, aeM, Bk, nk, Bl, Bm, Bn, aeN, aeO, eP, aeP, Bo, aeQ, aeR, aeS int32
	var nl, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw, aeT, aeU, gK, bb, Bx, By, Bz int32
	var ky, a0, nm, BA, BB, BC, bK, nn, BD, BE, BF, aeV, az, ia, aeW, aeX int32
	var BG, BH, BI, cY, BJ, BK, aeY, aeZ, ae0, ae1, ae2, ae3, BL, ae4, ae5, BM int32
	var BN, BO, ae6, ae7, ae8, BP, ae9, afa, afb, afc, BQ, BR, afd, afe, BS, BT int32
	var BU, aff, afg, BV, BW, BX, afh, afi, eQ, afj, BY, BZ, afk, afl, afm, B0 int32
	var B1, B2, B3, B4, B5, B6, B7, afn, afo, gL, a1, B8, B9, Ca, no, S int32
	var np, Cb, Cc, X, Cd, Ce, Cf, afp, C, Cg, Ch, afq, afr, Ci, Cj, kz int32
	var as, kA, afs, aft, dE, afu, Ck, afv, Cl, afw, afx, eR, Cm, Cn, afy, afz int32
	var eS, kB, Co, Cp, afA, afB, afC, Cq, afD, afE, Cr, Cs, Ct, kC, cG, Cu int32
	var afF, afG, afH, afI, ce, Cv, afJ, afK, afL, Cw, afM, afN, afO, Cx, afP, afQ int32
	var afR, ib, Cy, afS, afT, afU, afV, cf, afW, afX, Cz, CA, CB, CC, CD, CE int32
	var afY, afZ, af0, CF, af1, af2, CG, CH, CI, CJ, kD, cZ, CK, CL, af3, af4 int32
	var af5, nq, CM, af6, af7, af8, ic, af9, aga, agb, agc, eT, agd, id, nr, age int32
	var agf, eU, CN, CO, agg, agh, agi, CP, agj, agk, CQ, CR, CS, CT, kE, cH int32
	var CU, CV, agl, agm, agn, CW, CX, ago, agp, agq, ns, CY, agr, ags, agt, ie int32
	var agu, agv, agw, agx, cI, agy, agz, agA, nt, CZ, ig, eV, C0, C1, agB, agC int32
	var agD, C2, agE, agF, C3, C4, C5, C6, kF, cg, C7, C8, agG, agH, agI, C9 int32
	var Da, agJ, agK, agL, Db, Dc, agM, agN, agO, nu, Dd, agP, agQ, agR, ih, agS int32
	var agT, agU, agV, dF, agW, ii, eW, De, Df, agX, agY, agZ, Dg, ag0, ag1, Dh int32
	var Di, Dj, Dk, Dl, ag2, ag3, dG, ag4, Dm, Dn, Do, ag5, ag6, ag7, Dp, Dq int32
	var Dr, Ds, Dt, Du, Dv, Dw, Dx, ag8, ag9, gM, Dy, bc, Dz, DA, DB, aK int32
	var DC, DD, nv, ij, bd, nw, DE, DF, aha, at, DG, ahb, ahc, DH, DI, DJ int32
	var aL, nx, DK, ahd, ahe, ahf, DL, ahg, ahh, ahi, DM, ahj, ahk, ahl, DN, ahm int32
	var ahn, aho, DO, ahp, ahq, ahr, DP, ahs, aht, ahu, DQ, ahv, ahw, ahx, DR, ahy int32
	var ahz, ahA, ahB, ahC, ahD, ahE, ahF, ahG, DS, ahH, ahI, DT, DU, DV, DW, ahJ int32
	var ahK, ahL, DX, ahM, ahN, ahO, ahP, DY, DZ, ahQ, ahR, D0, D1, D2, ahS, ahT int32
	var D3, D4, ny, ahU, ahV, eX, ahW, D5, ahX, ahY, ahZ, D6, D7, D8, D9, Ea int32
	var Eb, Ec, Ed, Ee, ah0, ah1, gN, nz, Ef, be, Eg, Eh, Ei, aQ, Ej, Ek int32
	var El, bF, Em, kG, En, Eo, ah2, aF, nA, Ep, ah3, ah4, Eq, Er, Es, cc int32
	var Et, ah5, ah6, ah7, Eu, ah8, ah9, aia, aib, aic, aid, aie, aif, aig, Ev, aih int32
	var aii, Ew, Ex, Ey, Ez, aij, aik, ail, EA, aim, ain, aio, aip, EB, EC, nB int32
	var aiq, air, eY, ais, ED, ait, aiu, aiv, EE, EF, EG, EH, EI, EJ, EK, EL int32
	var EM, aiw, aix, gO, a2, EN, EO, EP, EQ, kH, aR, kI, ER, ES, ET, bG int32
	var nC, EU, EV, EW, aiy, aG, EX, EY, EZ, E0, E1, nD, aiz, aiA, E2, E3 int32
	var E4, ch, E5, nE, aiB, aiC, aiD, E6, aiE, aiF, aiG, aiH, aiI, aiJ, E7, aiK int32
	var aiL, E8, E9, Fa, aiM, aiN, aiO, Fb, aiP, aiQ, aiR, aiS, Fc, Fd, Fe, aiT int32
	var aiU, eZ, aiV, Ff, Fg, aiW, aiX, aiY, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo int32
	var aiZ, ai0, gP, Fp, a3, Fq, Fr, Fs, aM, Ft, Fu, Fv, Fw, bf, Fx, Fy int32
	var Fz, ai1, Y, FA, ai2, ai3, FB, FC, ai4, ai5, FD, FE, FF, ai6, ai7, FG int32
	var FH, nF, nG, cJ, FI, ai8, ai9, aja, FJ, ajb, ajc, ajd, aje, ajf, ajg, FK int32
	var ajh, aji, FL, FM, FN, FO, ajj, ajk, ajl, FP, ajm, ajn, ajo, ajp, FQ, nH int32
	var kJ, c0, FR, FS, FT, ajq, ajr, ajs, nI, FU, ajt, aju, ajv, ik, ajw, ajx int32
	var ajy, ajz, e0, ajA, il, nJ, ajB, ajC, e1, FV, FW, ajD, ajE, ajF, FX, ajG int32
	var ajH, FY, FZ, F0, F1, nK, F2, ajI, ajJ, e2, ajK, F3, ajL, ajM, ajN, F4 int32
	var F5, F6, F7, F8, F9, Ga, Gb, Gc, ajO, ajP, gQ, Gd, bg, Ge, Gf, Gg int32
	var aA, Gh, Gi, Gj, aN, nL, Gk, Gl, Gm, ajQ, au, Gn, ajR, ajS, Go, Gp int32
	var nM, nN, c1, Gq, ajT, ajU, ajV, Gr, ajW, ajX, ajY, Gs, ajZ, aj0, Gt, Gu int32
	var Gv, Gw, gR, ci, Gx, Gy, aj1, aj2, aj3, nO, Gz, aj4, aj5, aj6, im, aj7 int32
	var aj8, aj9, aka, e3, akb, in, nP, akc, akd, e4, GA, GB, ake, akf, akg, GC int32
	var akh, aki, GD, GE, GF, GG, GH, akj, akk, e5, akl, GI, akm, akn, ako, GJ int32
	var GK, GL, GM, GN, GO, GP, GQ, GR, akp, akq, gS, nQ, GS, bh, GT, GU int32
	var GV, aH, GW, GX, GY, a4, GZ, G2, G4, akr, aB, Ha, aks, akt, Hb, Hc int32
	var nR, nS, c2, Hd, aku, akv, akw, He, akx, aky, akz, Hf, akA, akB, Hg, Hh int32
	var Hi, Hj, kK, c3, Hk, Hl, akC, akD, akE, nT, Hm, akF, akG, akH, io, akI int32
	var akJ, akK, akL, e6, akM, ip, nU, akN, akO, e7, Hn, Ho, akP, akQ, akR, Hp int32
	var akS, akT, Hq, Hr, Hs, Ht, Hu, akU, akV, e8, akW, Hv, akX, akY, akZ, Hw int32
	var Hx, Hy, Hz, HA, HB, HC, HD, HE, HF, bi, ak0, ak1, ak2, ak3, HG, ak4 int32
	var ak5, ak6, HH, ak7, ak8, ak9, ala, alb, alc, ald, ale, alf, alg, alh, ali, alj int32
	var alk, all, bj, HI, HJ, HK, alm, aln, alo, HL, HM, alp, alq, alr, HN, HO int32
	var als, alt, alu, HP, HQ, alv, alw, alx, HR, HS, aly, alz, alA, HT, HU, alB int32
	var alC, alD, HV, HW, alE, alF, alG, HX, iq, alH, alI, alJ, alK, c4, nV, alL int32
	var HY, HZ, H0, H1, H2, H3, H4, H5, alM, alN, alO, H6, H7, dH, H8, alP int32
	var alQ, alR, ir, H9, alS, alT, alU, alV, dI, alW, is, nW, Ia, alX, alY, alZ int32
	var Ib, Ic, al0, nX, a5, Id, kL, T, nY, Ie, If, nZ, Z, n0, Ig, Ih int32
	var al1, E, al2, al3, Ii, Ij, cj, Ik, Il, n1, Im, al4, al5, al6, In, al7 int32
	var al8, al9, it, ama, amb, amc, amd, dJ, ame, iu, e9, Io, Ip, amf, amg, amh int32
	var Iq, ami, amj, Ir, Is, It, Iu, c5, Iv, Iw, Ix, amk, aml, amm, iv, amn int32
	var amo, amp, amq, dK, amr, iw, fa, Iy, Iz, ams, amt, amu, IA, amv, amw, IB int32
	var IC, ID, IE, ck, IF, IG, n2, IH, amx, amy, amz, II, amA, amB, amC, ix int32
	var amD, amE, amF, amG, dL, amH, iy, fb, IJ, IK, amI, amJ, amK, IL, amL, amM int32
	var IM, IN, IO, IP, amN, amO, fc, amP, IQ, IR, amQ, amR, amS, IS, IT, IU int32
	var IV, IW, IX, IY, IZ, amT, amU, gT, a6, I0, I1, I2, D, I3, I4, I5 int32
	var P, I6, I7, I8, I9, Ja, Jb, Jc, Jd, amV, u, Je, amW, amX, Jf, Jg int32
	var amY, amZ, Jh, Ji, Jj, am0, am1, Jk, n3, n4, c6, Jl, Jm, am2, am3, am4 int32
	var Jn, Jo, am5, am6, am7, n5, iz, am8, am9, ana, anb, c7, anc, iA, and, ane int32
	var anf, Jp, ang, anh, Jq, iB, Jr, Js, iC, cl, Jt, Ju, ani, anj, ank, Jv int32
	var Jw, anl, anm, ann, n6, iD, ano, anp, anq, anr, c8, ans, iE, ant, anu, anv int32
	var Jx, anw, anx, Jy, Jz, JA, JB, gU, cm, JC, JD, anz, anA, anB, JE, anC int32
	var anD, anE, iF, anF, anG, anH, anI, dM, anJ, iG, fd, JF, JG, anK, anL, anM int32
	var JH, anN, anO, JI, JJ, JK, JL, iH, c9, JM, anP, anQ, anR, iI, anS, anT int32
	var anU, anV, dN, anW, iJ, fe, JN, JO, anX, anY, anZ, JP, an0, an1, JQ, JR int32
	var JS, JT, gV, cn, JU, JV, an2, an3, an4, JW, an5, an6, an7, iK, an8, an9 int32
	var aoa, aob, dO, aoc, iL, ff, JX, JY, aod, aoe, aof, JZ, aog, aoh, J0, J1 int32
	var J2, J3, kM, da, J4, J5, aoi, aoj, aok, n7, iM, aol, aom, aon, aoo, db int32
	var aop, iN, aoq, aor, aos, J6, aot, aou, J7, iO, J8, J9, n8, Ka, aov, aow int32
	var fg, aox, Kb, aoy, aoz, aoA, iP, Kc, Kd, Ke, Kf, Kg, Kh, Ki, Kj, aoB int32
	var aoC, gW, Kk, a7, Kl, Km, Kn, ax, n9, Ko, Kp, Kq, aI, oa, Kr, Ks int32
	var Kt, aoD, R, Ku, aoE, aoF, ob, Kv, Kw, aoG, aoH, Kx, Ky, Kz, aoI, aoJ int32
	var KA, oc, kN, dc, KB, aoK, aoL, aoM, KC, aoN, aoO, aoP, iQ, aoQ, aoR, aoS int32
	var aoT, dP, aoU, iR, fh, KD, KE, aoV, aoW, aoX, KF, aoY, aoZ, KG, od, KH int32
	var KI, kO, dQ, KJ, ao0, ao1, ao2, iS, ao3, ao4, ao5, ao6, dR, ao7, iT, fi int32
	var KK, KL, ao8, ao9, apa, KM, apb, apc, KN, oe, KO, KP, kP, dd, KQ, apd int32
	var ape, apf, KR, apg, aph, api, iU, apj, apk, apl, apm, dS, apn, iV, fj, KS int32
	var KT, apo, app, apq, KU, apr, aps, KV, of, KW, KX, apt, apu, fk, apv, KY int32
	var apw, apx, apy, og, KZ, K0, K1, K2, K3, K4, K5, K6, apz, apA, gX, K7 int32
	var bk, iW, K8, K9, La, ag, kQ, Lb, Lc, Ld, ay, Le, Lf, apB, F, apC int32
	var apD, Lg, Lh, apE, apF, Li, Lj, Lk, apG, apH, Ll, oh, gY, co, Lm, apI int32
	var apJ, apK, Ln, apL, apM, apN, iX, apO, apP, apQ, apR, dT, apS, iY, fl, Lo int32
	var Lp, apT, apU, apV, Lq, apW, apX, Lr, Ls, Lt, iZ, de, Lu, apY, apZ, ap0 int32
	var i0, ap1, ap2, ap3, ap4, dU, ap5, i1, fm, Lv, Lw, ap6, ap7, ap8, Lx, ap9 int32
	var aqa, Ly, Lz, LA, gZ, cp, LB, aqb, aqc, aqd, LC, aqe, aqf, aqg, i2, aqh int32
	var aqi, aqj, aqk, dV, aql, i3, fn, LD, LE, aqm, aqn, aqo, LF, aqp, aqq, LG int32
	var LH, LI, oi, aqr, aqs, fo, aqt, LJ, aqu, aqv, aqw, oj, LK, LL, LM, LN int32
	var LO, LP, LQ, LR, aqx, aqy, g0, bl, LS, LT, LU, kR, aa, ok, LV, LW int32
	var ol, av, LX, LY, aqz, Q, om, aqA, aqB, LZ, L0, cq, on, L3, aqC, aqD int32
	var aqE, L5, aqF, aqG, aqH, i4, aqI, aqJ, aqK, aqL, dW, aqM, i5, fp, L7, Ma int32
	var aqN, aqO, aqP, Mb, aqQ, aqR, Mc, Md, Me, Mf, df, Mg, Mh, aqS, aqT, aqU int32
	var i6, aqV, aqW, aqX, aqY, dX, aqZ, i7, fq, Mi, Mj, aq0, aq1, aq2, Mk, aq3 int32
	var aq4, Ml, Mm, Mn, Mo, cr, oo, Mp, aq5, aq6, aq7, Mq, aq8, aq9, ara, i8 int32
	var arb, arc, ard, are, dY, arf, i9, fr, Mr, Ms, arg, arh, ari, Mt, arj, ark int32
	var Mu, Mv, Mw, Mx, My, arl, arm, fs, arn, Mz, MA, aro, arp, arq, MB, MC int32
	var MD, ME, MF, MG, MH, MI, kS, arr, ars, dZ, art, MJ, aru, MK, arv, arw int32
	var g1, ML, MM, MN, arx, ary, g2, MO, MP, MQ, arz, arA, arB, MR, MS, op int32
	var arC, arD, arE, arF, dg, MT, arG, arH, arI, MU, arJ, arK, arL, ja, MV, arM int32
	var arN, arO, arP, d0, arQ, jb, MW, MX, arR, arS, arT, MY, MZ, g3, M0, M1 int32
	var arU, arV, arW, M2, M3, M4, oq, M5, M6, M7, M8, ft, fu, fv, fw, fx int32
	var or, os, ot, M9, Na, Nb, Nc, Nd, Ne, Nf, Ng, kT, ou, ov, Nh, ow int32
	var ox, oy, bm, bn, bo, bp, bq, oz, oA, oB, jc, oC, Ni, Nj, Nk, Nl int32
	var Nm, Nn, No, Np, Nq, Nr, Ns, Nt, Nu, Nv, g4, g5, g6, g7, g8, Nw int32
	var Nx, Ny, Nz, NA, NB, NC, ND, NE, NF, NG, oD, fy, oE, NH, oF, kU int32
	var oG, kV, NI, NJ, oH, oI, NK, NL, NM, oJ, oK, oL, oM, NN, NO, NP int32
	var NQ, oN, br, bs, bt, bu, bv, bw, NR, NS, NT, NU, NV, NW, NX, NY int32
	var oO, oP, oQ, oR, oS, oT, NZ, N0, N1, N2, N3, N4, N5, N6, N7, kW int32
	var ab, ac, ad, ae, af, N8, oU, oV, oW, oX, oY, N9, fz, Oa, Ob, Oc int32
	var Od, jd, oZ, Oe, Of, kX, kY, o0, o1, o2, kZ, o3, o4, o5, o6, o7 int32
	var o8, Og, Oh, Oi, k0, k1, k2, k3, k4, k5, Oj, Ok, o9, Ol, Om, On int32
	var k6, Oo, Op, Oq, pa, Or, pb, pc, Os, pd, pe, pf, pg, Ot, Ou, ph int32
	var Ov, Ow, Ox, pi, je, jf, jg, jh, ji, pj, Oy, k7, Oz, OA, OB, OC int32
	var OD, OE, OF, OG, OH, k8, pk, k9, pl, la, lb, OI, OJ, OK, pm, OL int32
	var pn, OM, po, pp, pq, pr, lc, ps, bR, bS, bT, bU, bV, bW, ON, pt int32
	var OO, pu, pv, d1, OP, pw, px, OQ, OR, OS, py, pz, pA, pB, pC, pD int32
	var OT, fA, fB, fC, fD, fE, fF, fG, fH, OU, cs, OV, fI, bX, OW, g9 int32
	var pE, OX, pF, pG, pH, pI, pJ, pK, OY, OZ, O0, O1, pL, ha, ct, cu int32
	var cv, pM, cK, cL, cM, ld, le, lf, lg, aj, ak, al, am, an, ao, ap int32
	var aq, O2, O3, jj, O4, jk, pN, pO, pP, pQ, O5, O6, O7, O8, O9, Pa int32
	var Pb, bY, bZ, b0, Pc, d2, d3, d4, d5, d6, d7, Pd, pR, pS, pT, pU int32
	var pV, pW, fJ, fK, pX, lh, Pe, Pf, Pg, Ph, pY, Pi, Pj, Pk, Pl, Pm int32
	var Pn, Po, Pp, Pq, b1, b2, b3, b4, b5, b6, b7, pZ, jl, Pr, Ps, li int32
	var lj, lk, ll, lm, ln, lo, lp, lq, fL, fM, fN, fO, fP, fQ, p0, p1 int32
	var p2, p3, p4, p5, p6, Pt, lr, ls, lt, lu, p7, p8, p9, qa, Pu, d8 int32
	var d9, jm, jn, jo, Pv, Pw, Px, Py, qb, v, w, x, y, z, A, B int32
	var lv, lw, lx, ly, lz, lA, lB, lC, Pz, PA, PB, PC, PD, PE, PF, PG int32
	var PH, PI, PJ, PK, hb, hc, hd, he, hf, hg, hh, G, H, I, J, K int32
	var L, N, O, PL, h, i, j, g, k, l, n, o, p, q, PM, PN int32
	var lD, lE, lF, lG, lH, lI, lJ, lK, lL, PO, PP, jp, jq, jr, js, jt int32
	var ju, jv, jw, ea, eb, ec, ed, ee, ef, eg, eh, ei, PQ, PR, jx, jy int32
	var jz, jA, jB, jC, jD, jE, lM, lN, lO, lP, lQ, lR, lS, lT, PS, PT int32
	var jF, jG, jH, jI, jJ, jK, jL, bx, by, bz, bA, bB, bC, bD, PU, PV int32
	var jM, jN, jO, jP, jQ, jR, lU, lV, lW, lX, lY, lZ, PW, PX, jS, jT int32
	var jU, jV, jW, fR, fS, fT, fU, fV, PY, PZ, fW, fX, fY, fZ, P0, P1 int32
	var l1, P2, P3, P4, arX, arY, arZ, qc, qd, P5, P6, e, d, f, ar0, P7 int32
	var ar1, ar2, qe, P8, l2, ar3, P9, Qa, ar4, ar5, ar6, ar7, dh, ar8, ar9, Qb int32
	var qf, qg int32
	var asa, asb, asc, asd, ase, asf, asg, ash, asi, asj, ask, asl, asm, asn int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ql, TC, Uc, Uq, VT, V4, Wf, Wq, WB, X5, Zm, aao, aaE, aaR, abd, abz
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = abP, ab7, acs, acJ, acZ, adh, adu, adv, adD, ad3, aeF, aeP, afj, afW, afX, agd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = agy, agz, agW, ag4, ahW, ais, aiV, ajA, ajK, akb, akl, akM, akW, alL, alW, ame
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = amr, amH, amP, anc, ans, anJ, anW, aoc, aop, aox, aoU, ao7, apn, apv, apS, ap5
	_, _, _, _, _, _, _ = aql, aqt, aqM, aqZ, arf, arn, arQ
	Qc = m.G0
	b = Qc - 256
	m.G0 = b
	Qd = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(Qd)+uint32(_consts[0])))
	if qh == 0 {
		goto g6
	}
	if qh != l0 {
		goto g7
	}
	qf = 0
	qg = b
bv:
	m.G0 = qg + 256
	return qf
g6:
	qi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < qi {
		goto g8
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = qi + 1
g8:
	qj = m.G1
	*(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[0]))) = l0
	jX = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qj)+uint32(_consts[1]))) = jX
	l3 = 0
	if jX != 0 {
		goto g9
	}
	e = 1
	d = b
	f = l3
a:
	ar0 = m.G1
	P7 = *(*int32)(unsafe.Add(a, uint32(ar0)+uint32(_consts[0])))
	if P7 == 0 {
		goto ha
	}
	ar1 = m.G1
	ar2 = *(*int32)(unsafe.Add(a, uint32(ar1)+uint32(_consts[1])))
	if f^1|base.B2i32(ar2 == 0) != 0 {
		l2 = P7
		goto hb
	}
	qe = m.G1
	Fn543(m, qe+17241, e, qe+1637)
	a = m.M
	P8 = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[0])))
	if P8 == 0 {
		dh = d
		goto r
	}
	l2 = P8
hb:
	ar3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(ar3)+uint32(_consts[0]))) = 0
	P9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < P9 {
		dh = d
		goto r
	}
	Qa = P9 + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = Qa
	if Qa != 0 {
		dh = d
		goto r
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	dh = d
r:
	ar8 = m.G1
	ar9 = *(*int32)(unsafe.Add(a, uint32(ar8)+uint32(_consts[0])))
	if ar9 != 0 {
		goto hc
	}
	Qb = -1
hd:
	qf = Qb
	qg = dh
	goto bv
g7:
	Qe = m.G1
	Qf = m.G6
	Qg = *(*int32)(unsafe.Add(a, uint32(Qf)))
	m.Env.PyErr_SetString(m, Qg, Qe+100737)
	a = m.M
	qf = -1
	qg = b
	goto bv
g9:
	qk = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < qk {
		goto he
	}
	*(*int32)(unsafe.Add(a, uint32(jX))) = qk + 1
he:
	ql = m.G1
	qm = m.Env.PyImport_AddModuleRef(m, ql+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[2]))) = qm
	if qm == 0 {
		e = 1
		d = b
		f = l3
		goto a
	}
	qn = m.G1
	qo = m.Env.PyImport_AddModuleRef(m, qn+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qn)+uint32(_consts[3]))) = qo
	if qo == 0 {
		e = 1
		d = b
		f = l3
		goto a
	}
	qp = 0
	l4 = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[0])))
	Qi = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[2])))
	Qj = m.Env.PyObject_SetAttrString(m, Qh, l4+84169, Qi)
	a = m.M
	if !(qp <= Qj) {
		e = 1
		d = b
		f = qp
		goto a
	}
	Qk = m.G7
	l5 = *(*int32)(unsafe.Add(a, uint32(Qk)))
	if l5&-65536 == 51314688 {
		goto hf
	}
	qq = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(l5) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(l5)>>(uint(qq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	l6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l6 + 17246
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l6 + 46433
	qr = b + 48
	Ql = m.Env.PyOS_snprintf(m, qr, int32(200), l6+68343, b+qq)
	a = m.M
	qs = 1
	l7 = 0
	Qm = m.Env.PyErr_WarnEx(m, l7, qr, qs)
	a = m.M
	if Qm < l7 {
		e = qs
		d = b
		f = l7
		goto a
	}
hf:
	qt = 0
	Qn = m.G1
	qu = m.Env.PyTuple_New(m, qt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[4]))) = qu
	if qu == 0 {
		e = 1
		d = b
		f = qt
		goto a
	}
	qv = 0
	qw = m.G1
	qx = m.Env.PyBytes_FromStringAndSize(m, qw+104833, qv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qw)+uint32(_consts[5]))) = qx
	if qx == 0 {
		e = 1
		d = b
		f = qv
		goto a
	}
	qy = 0
	qz = m.G1
	qA = m.Env.PyUnicode_FromStringAndSize(m, qz+104833, qy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[6]))) = qA
	if qA == 0 {
		e = 1
		d = b
		f = qy
		goto a
	}
	l8 = 0
	bH = m.Env.PyBytes_FromStringAndSize(m, l8, int32(7605))
	a = m.M
	if bH == l8 {
		e = 1
		d = b
		f = l8
		goto a
	}
	hi = bH + 16
	qB = 0
	qC = qB
	l9 = qB
hg:
	Qo = m.G1
	Qp = int32(*(*uint8)(unsafe.Add(a, uint32(Qo+121248+l9))))
	f0 = qC
	jY = Qp | 65280
	ej = l9 + 1
hh:
	if jY&1 == 0 {
		goto hi
	}
	Qq = m.G1
	Qr = int32(*(*uint8)(unsafe.Add(a, uint32(Qq+121248+ej))))
	*(*uint8)(unsafe.Add(a, uint32(hi+f0))) = uint8(Qr)
	qD = 1
	j0 = f0 + qD
	j1 = ej + qD
hj:
	if 7605 <= uint32(j0) {
		goto hk
	}
	if jY&512 == 0 {
		qC = j0
		l9 = j1
		goto hg
	}
	f0 = j0
	jY = int32(uint32(jY) >> 1)
	ej = j1
	goto hh
hk:
	if j1 != 4892 {
		goto hl
	}
	me = 0
	mf = me
	j2 = me
	mg = me
hm:
	Qv = m.G1
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(Qv+119600+j2))))
	qI = 0
	j3 = m.Env.PyUnicode_DecodeUTF8(m, hi+mf, qH, qI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j3
	if j3 == qI {
		j4 = j3
		goto bw
	}
	if uint32(mg) < 75 {
		j4 = j3
		goto bw
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	Qw = *(*int32)(unsafe.Add(a, uint32(b)+48))
	j4 = Qw
bw:
	if j4 != 0 {
		goto hn
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qJ {
		goto bx
	}
	qK = qJ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = qK
	if qK != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bx:
	e = 1
	d = b
	f = 0
	goto a
hi:
	qE = ej + 2
	Qs = m.G1
	qF = Qs + 121248 + ej
	qG = int32(*(*int8)(unsafe.Add(a, uint32(qF))))
	ma = qG & 255
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(qF+1))))
	if qG <= -1 {
		goto ho
	}
	mb = qE
	jZ = hj
	mc = ma
by:
	md = jZ + 3
	if md == 0 {
		goto hp
	}
	base.MemoryCopy(m, hi+f0, hi+(f0-(mc+jZ))+-3, md)
hp:
	j0 = md + f0
	j1 = mb
	goto hj
ho:
	if !(base.I32_extend8_s(hj) < 0) {
		mb = qE
		jZ = hj & 31
		mc = hj<<2&384 + ma
		goto by
	}
	Qt = m.G1
	Qu = int32(*(*uint8)(unsafe.Add(a, uint32(Qt+121248+ej+2))))
	mb = ej + 3
	jZ = Qu
	mc = hj<<7&16256 + ma
	goto by
hl:
	arX = m.G1
	arY = m.G6
	arZ = *(*int32)(unsafe.Add(a, uint32(arY)))
	m.Env.PyErr_SetString(m, arZ, arX+67512)
	a = m.M
	qc = 1
	qd = 0
	P5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < P5 {
		e = qc
		d = b
		f = qd
		goto a
	}
	P6 = P5 + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = P6
	if P6 != 0 {
		e = qc
		d = b
		f = qd
		goto a
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	e = qc
	d = b
	f = qd
	goto a
hq:
	mh = qL
	j5 = -160
hr:
	qN = m.G1
	Qy = int32(*(*uint16)(unsafe.Add(a, uint32(qN+121088+j5+160))))
	qO = Qy & 511
	qP = m.Env.PyBytes_FromStringAndSize(m, hi+mh, qO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qN+875540+j5+2040))) = qP
	if qP != 0 {
		goto hs
	}
	mi = 1
	mj = 0
	qQ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qQ {
		e = mi
		d = b
		f = mj
		goto a
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = qR
	if qR != 0 {
		e = mi
		d = b
		f = mj
		goto a
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	e = mi
	d = b
	f = mj
	goto a
hn:
	Qx = m.G1
	*(*int32)(unsafe.Add(a, uint32(Qx+875540+j2+392))) = j4
	qL = mf + qH
	qM = mg + 1
	if qM != 372 {
		mf = qL
		j2 = j2 + 4
		mg = qM
		goto hm
	}
	goto hq
ht:
	qT = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < qT {
		goto bz
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = qU
	if qU != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bz:
	mk = 392
hu:
	f1 = 0
	Qz = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(Qz+875540+mk)))
	QB = m.Env.PyObject_Hash(m, QA)
	a = m.M
	if QB == -1 {
		goto hv
	}
	qV = mk + 4
	if qV == 2040 {
		goto hw
	}
	mk = qV
	goto hu
hs:
	qS = j5 + 4
	if qS != 0 {
		mh = mh + qO
		j5 = qS
		goto hr
	}
	goto ht
hw:
	f2 = 1
	QC = m.G1
	qW = m.Env.PyLong_FromLong(m, f2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(QC)+uint32(_consts[7]))) = qW
	if qW == 0 {
		e = f2
		d = b
		f = f1
		goto a
	}
	QD = m.G1
	qX = m.Env.PyLong_FromLong(m, int32(2048))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[8]))) = qX
	if qX == 0 {
		e = f2
		d = b
		f = f1
		goto a
	}
	QE = m.G1
	qY = m.Env.PyLong_FromLong(m, int32(2083))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[9]))) = qY
	if qY == 0 {
		e = f2
		d = b
		f = f1
		goto a
	}
	QF = m.G1
	qZ = m.Env.PyLong_FromLong(m, int32(65535))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[10]))) = qZ
	if qZ == 0 {
		e = f2
		d = b
		f = f1
		goto a
	}
	QG = m.G1
	q0 = m.Env.PyLong_FromLong(m, int32(65536))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[11]))) = q0
	if q0 == 0 {
		e = f2
		d = b
		f = f1
		goto a
	}
	QH = m.Env.PyErr_Occurred(m)
	a = m.M
	if QH != 0 {
		goto g
	}
	q1 = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if q1 == 0 {
		goto M
	}
	QI = m.G1
	hk = m.Env.PyUnicode_FromStringAndSize(m, QI+94257, int32(9))
	a = m.M
	if hk == 0 {
		goto M
	}
	hl = m.Env.PyObject_GetItem(m, q1, hk)
	a = m.M
	q2 = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < q2 {
		goto bA
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = q3
	if q3 != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
bA:
	if hl == 0 {
		goto M
	}
	q4 = m.Env.PyObject_IsTrue(m, hl)
	a = m.M
	q5 = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < q5 {
		goto bB
	}
	q6 = q5 + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = q6
	if q6 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
bB:
	if q4 == -1 {
		goto M
	}
	QJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[12]))) = q4
hx:
	QM = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = QM
	q8 = 1
	hm = m.Env.PyTuple_Pack(m, q8, b)
	a = m.M
	if hm == 0 {
		goto hy
	}
	q9 = m.G1
	ra = Fn515(m, 0, q9+681624, hm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q9)+uint32(_consts[13]))) = ra
	rb = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < rb {
		rd = ra
		goto hz
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = rc
	if rc != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
hA:
	QN = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[13])))
	rd = QO
hz:
	if rd != 0 {
		goto bC
	}
hy:
	QP = m.Env.PyErr_Occurred(m)
	a = m.M
	if QP == 0 {
		goto bC
	}
	e = 1
	d = b
	f = q8
	goto a
hv:
	e = 1
	d = b
	f = f1
	goto a
g:
	P4 = 1
	e = P4
	d = b
	f = P4
	goto a
M:
	q7 = 1
	QK = m.G1
	*(*int32)(unsafe.Add(a, uint32(QK)+uint32(_consts[12]))) = q7
	QL = m.Env.PyErr_Occurred(m)
	a = m.M
	if QL == 0 {
		goto hx
	}
	e = 1
	d = b
	f = q7
	goto a
bC:
	QQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if QQ != 0 {
		goto g
	}
	ml = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[13])))
	re = Fn515(m, QR, ml+681704, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[14]))) = re
	if re != 0 {
		goto hB
	}
	QS = m.Env.PyErr_Occurred(m)
	a = m.M
	if QS != 0 {
		goto g
	}
hB:
	QT = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[15])))
	if QU == 0 {
		goto hC
	}
	mm = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[0])))
	QW = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[16])))
	QX = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[17])))
	QY = m.Env.PyObject_SetAttr(m, QV, QW, QX)
	a = m.M
	if QY < 0 {
		goto g
	}
hC:
	mn = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if mn == 0 {
		goto g
	}
	QZ = m.G1
	Q0 = m.Env.PyDict_GetItemString(m, mn, QZ+17246)
	a = m.M
	if Q0 != 0 {
		goto hD
	}
	rf = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[0])))
	Q2 = m.Env.PyDict_SetItemString(m, mn, rf+17246, Q1)
	a = m.M
	if Q2 < 0 {
		goto g
	}
hD:
	Q3 = Fn516(m)
	a = m.M
	if Q3 < 0 {
		goto g
	}
	Q4 = Fn517(m)
	a = m.M
	if Q4 < 0 {
		goto g
	}
	Q5 = Fn518(m)
	a = m.M
	if Q5 < 0 {
		goto g
	}
	Q6 = Fn519(m)
	a = m.M
	if Q6 < 0 {
		goto g
	}
	Q7 = Fn520(m)
	a = m.M
	if Q7 < 0 {
		goto g
	}
	Q8 = Fn521(m)
	a = m.M
	if Q8 < 0 {
		goto g
	}
	Q9 = Fn522(m)
	a = m.M
	if Q9 < 0 {
		goto g
	}
	Ra = Fn523(m)
	a = m.M
	if Ra < 0 {
		goto g
	}
	Rb = Fn524(m)
	a = m.M
	if Rb < 0 {
		goto g
	}
	Rc = Fn525(m)
	a = m.M
	if Rc < 0 {
		goto g
	}
	Rd = Fn526(m)
	a = m.M
	if Rd < 0 {
		goto g
	}
	Re = Fn527(m)
	a = m.M
	if Re < 0 {
		goto g
	}
	j6 = 0
	Rf = m.G1
	Rg = *(*int32)(unsafe.Add(a, uint32(Rf)+uint32(_consts[18])))
	f3 = Fn528(m, Rg, j6, j6)
	a = m.M
	if f3 == j6 {
		goto g
	}
	rg = m.G1
	Rh = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[1])))
	Ri = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[18])))
	Rj = m.Env.PyDict_SetItem(m, Rh, Ri, f3)
	a = m.M
	if 0 <= Rj {
		goto hE
	}
	jm = 1
	jn = f3
	jo = j6
N:
	Pv = jm
	Pw = jn
	Px = jo
	Py = 0
hF:
	qb = 0
	v = Pv
	w = Pw
	x = Px
	y = qb
	z = qb
	A = Py
	B = qb
c:
	lv = v
	lw = w
	lx = 0
	ly = x
	lz = y
	lA = z
	lB = A
	lC = B
Z:
	Pz = 0
	h = lv
	i = Pz
	j = Pz
	g = lw
	k = lx
	l = ly
	n = lz
	o = lA
	p = lB
	q = lC
b:
	PM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < PM {
		goto bD
	}
	PN = PM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = PN
	if PN != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bD:
	if i == 0 {
		jp = h
		jq = j
		jr = k
		js = l
		jt = n
		ju = o
		jv = p
		jw = q
		goto aa
	}
	lD = h
	lE = i
	lF = j
	lG = k
	lH = l
	lI = n
	lJ = o
	lK = p
	lL = q
hG:
	PO = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < PO {
		jp = lD
		jq = lF
		jr = lG
		js = lH
		jt = lI
		ju = lJ
		jv = lK
		jw = lL
		goto aa
	}
	PP = PO + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = PP
	if PP != 0 {
		jp = lD
		jq = lF
		jr = lG
		js = lH
		jt = lI
		ju = lJ
		jv = lK
		jw = lL
		goto aa
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
	jp = lD
	jq = lF
	jr = lG
	js = lH
	jt = lI
	ju = lJ
	jv = lK
	jw = lL
aa:
	if jq == 0 {
		jx = jp
		jy = b
		jz = jr
		jA = js
		jB = jt
		jC = ju
		jD = jv
		jE = jw
		goto ab
	}
	ea = jp
	eb = b
	ec = jq
	ed = jr
	ee = js
	ef = jt
	eg = ju
	eh = jv
	ei = jw
H:
	PQ = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < PQ {
		jx = ea
		jy = eb
		jz = ed
		jA = ee
		jB = ef
		jC = eg
		jD = eh
		jE = ei
		goto ab
	}
	PR = PQ + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = PR
	if PR != 0 {
		jx = ea
		jy = eb
		jz = ed
		jA = ee
		jB = ef
		jC = eg
		jD = eh
		jE = ei
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
	jx = ea
	jy = eb
	jz = ed
	jA = ee
	jB = ef
	jC = eg
	jD = eh
	jE = ei
ab:
	if jz == 0 {
		jF = jx
		jG = jy
		jH = jA
		jI = jB
		jJ = jC
		jK = jD
		jL = jE
		goto ac
	}
	lM = jx
	lN = jy
	lO = jz
	lP = jA
	lQ = jB
	lR = jC
	lS = jD
	lT = jE
hH:
	PS = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < PS {
		jF = lM
		jG = lN
		jH = lP
		jI = lQ
		jJ = lR
		jK = lS
		jL = lT
		goto ac
	}
	PT = PS + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = PT
	if PT != 0 {
		jF = lM
		jG = lN
		jH = lP
		jI = lQ
		jJ = lR
		jK = lS
		jL = lT
		goto ac
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
	jF = lM
	jG = lN
	jH = lP
	jI = lQ
	jJ = lR
	jK = lS
	jL = lT
ac:
	if jI == 0 {
		jM = jF
		jN = jG
		jO = jH
		jP = jJ
		jQ = jK
		jR = jL
		goto ad
	}
	bx = jF
	by = jG
	bz = jH
	bA = jI
	bB = jJ
	bC = jK
	bD = jL
j:
	PU = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < PU {
		jM = bx
		jN = by
		jO = bz
		jP = bB
		jQ = bC
		jR = bD
		goto ad
	}
	PV = PU + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = PV
	if PV != 0 {
		jM = bx
		jN = by
		jO = bz
		jP = bB
		jQ = bC
		jR = bD
		goto ad
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	jM = bx
	jN = by
	jO = bz
	jP = bB
	jQ = bC
	jR = bD
ad:
	if jR == 0 {
		jS = jM
		jT = jN
		jU = jO
		jV = jP
		jW = jQ
		goto ae
	}
	lU = jM
	lV = jN
	lW = jO
	lX = jP
	lY = jQ
	lZ = jR
hI:
	PW = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < PW {
		jS = lU
		jT = lV
		jU = lW
		jV = lX
		jW = lY
		goto ae
	}
	PX = PW + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = PX
	if PX != 0 {
		jS = lU
		jT = lV
		jU = lW
		jV = lX
		jW = lY
		goto ae
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
	jS = lU
	jT = lV
	jU = lW
	jV = lX
	jW = lY
ae:
	if jV == 0 {
		fW = jS
		fX = jT
		fY = jU
		fZ = jW
		goto af
	}
	fR = jS
	fS = jT
	fT = jU
	fU = jV
	fV = jW
O:
	PY = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < PY {
		fW = fR
		fX = fS
		fY = fT
		fZ = fV
		goto af
	}
	PZ = PY + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = PZ
	if PZ != 0 {
		fW = fR
		fX = fS
		fY = fT
		fZ = fV
		goto af
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	fW = fR
	fX = fS
	fY = fT
	fZ = fV
af:
	if fZ == 0 {
		goto ag
	}
	P0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < P0 {
		goto ag
	}
	P1 = P0 + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = P1
	if P1 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
ag:
	l1 = 1
	if fY == 0 {
		e = fW
		d = fX
		f = l1
		goto a
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < P2 {
		e = fW
		d = fX
		f = l1
		goto a
	}
	P3 = P2 + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = P3
	if P3 != 0 {
		e = fW
		d = fX
		f = l1
		goto a
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
	e = fW
	d = fX
	f = l1
	goto a
d:
	PL = 0
	h = G
	i = H
	j = PL
	g = I
	k = PL
	l = J
	n = K
	o = L
	p = N
	q = O
	goto b
D:
	G = hb
	H = hc
	I = hd
	J = he
	K = 0
	L = hf
	N = hg
	O = hh
	goto d
bE:
	hb = PF
	hc = PG
	hd = PH
	he = PI
	hf = PJ
	hg = PK
	hh = 0
	goto D
bF:
	PE = 0
	PF = PA
	PG = PB
	PH = PC
	PI = PD
	PJ = PE
	PK = PE
	goto bE
hE:
	rh = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < rh {
		goto bG
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = ri
	if ri != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
bG:
	hn = m.G1
	asa = *(*int64)(unsafe.Add(a, uint32(hn)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = asa
	asb = *(*int64)(unsafe.Add(a, uint32(hn)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = asb
	asc = *(*int64)(unsafe.Add(a, uint32(hn)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = asc
	asd = *(*int64)(unsafe.Add(a, uint32(hn)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = asd
	rj = 1
	Rk = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[23])))
	f4 = Fn528(m, Rk, b+48, 8)
	a = m.M
	if f4 == 0 {
		e = 2
		d = b
		f = rj
		goto a
	}
	j7 = m.G1
	ase = *(*int64)(unsafe.Add(a, uint32(j7)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ase
	asf = *(*int64)(unsafe.Add(a, uint32(j7)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = asf
	asg = *(*int64)(unsafe.Add(a, uint32(j7)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = asg
	ash = *(*int64)(unsafe.Add(a, uint32(j7)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ash
	mo = 0
hJ:
	rk = *(*int32)(unsafe.Add(a, uint32(b+48+mo)))
	f5 = Fn529(m, f4, rk)
	a = m.M
	if f5 == 0 {
		goto bH
	}
	Rl = m.G1
	Rm = *(*int32)(unsafe.Add(a, uint32(Rl)+uint32(_consts[1])))
	Rn = m.Env.PyDict_SetItem(m, Rm, rk, f5)
	a = m.M
	if Rn < 0 {
		goto bH
	}
	rl = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < rl {
		goto bI
	}
	rm = rl + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = rm
	if rm != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
bI:
	rn = mo + 4
	if rn != 32 {
		mo = rn
		goto hJ
	}
	ro = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < ro {
		goto bJ
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = rp
	if rp != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
bJ:
	bI = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ro
	Rp = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Rp
	asi = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = asi
	Rq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Rq
	Rr = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Rr
	Rs = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Rs
	Rt = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Rt
	Ru = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ru
	Rv = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Rv
	asj = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = asj
	Rw = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Rw
	Rx = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Rx
	Ry = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Ry
	Rz = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[37])))
	f6 = Fn528(m, Rz, b+48, 15)
	a = m.M
	if f6 == 0 {
		e = 12
		d = b
		f = rj
		goto a
	}
	bL = m.G1
	RA = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = RA
	RB = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = RB
	ask = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ask
	RC = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = RC
	RD = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = RD
	RE = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = RE
	RF = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = RF
	RG = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = RG
	RH = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = RH
	asl = *(*int64)(unsafe.Add(a, uint32(bL)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = asl
	RI = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = RI
	RJ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = RJ
	RK = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = RK
	mp = 0
hK:
	rq = *(*int32)(unsafe.Add(a, uint32(b+48+mp)))
	f7 = Fn529(m, f6, rq)
	a = m.M
	if f7 == 0 {
		goto bK
	}
	RL = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(RL)+uint32(_consts[1])))
	RN = m.Env.PyDict_SetItem(m, RM, rq, f7)
	a = m.M
	if RN < 0 {
		goto bK
	}
	rr = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < rr {
		goto bL
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = rs
	if rs != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
bL:
	rt = mp + 4
	if rt != 60 {
		mp = rt
		goto hK
	}
	ru = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < ru {
		goto bM
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = rv
	if rv != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
bM:
	rw = m.G1
	RO = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = RO
	ah = 1
	RP = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[39])))
	ek = Fn528(m, RP, b+48, ah)
	a = m.M
	if ek != 0 {
		goto hL
	}
	e = 30
	d = b
	f = ah
	goto a
bH:
	PA = 2
	PB = f5
	PC = f4
	PD = 0
	goto bF
s:
	jm = d8
	jn = d9
	jo = 0
	goto N
ah:
	Pu = 0
	PF = p7
	PG = p8
	PH = p9
	PI = Pu
	PJ = qa
	PK = Pu
	goto bE
bN:
	r3 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < r3 {
		goto bO
	}
	r4 = r3 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = r4
	if r4 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
bO:
	if r2 == 0 {
		goto hM
	}
	ka = 0
	Si = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[40])))
	gg = Fn528(m, Sj, ka, ka)
	a = m.M
	if gg != 0 {
		goto hN
	}
	e = 35
	d = b
	f = ah
	goto a
bK:
	PA = 12
	PB = f7
	PC = f6
	PD = 0
	goto bF
hL:
	rx = 30
	RQ = m.G1
	ry = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[38])))
	f8 = Fn529(m, ek, ry)
	a = m.M
	if f8 == 0 {
		d8 = rx
		d9 = ek
		goto s
	}
	rz = 0
	RR = m.G1
	RS = *(*int32)(unsafe.Add(a, uint32(RR)+uint32(_consts[1])))
	RT = m.Env.PyDict_SetItem(m, RS, ry, f8)
	a = m.M
	if !(rz <= RT) {
		f9 = 0
		h = rx
		i = f8
		j = f9
		g = ek
		k = f9
		l = f9
		n = rz
		o = f9
		p = f9
		q = f9
		goto b
	}
	rA = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < rA {
		goto bP
	}
	rB = rA + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = rB
	if rB != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
bP:
	rC = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < rC {
		goto bQ
	}
	rD = rC + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = rD
	if rD != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
bQ:
	mq = m.G1
	RU = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = RU
	RV = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = RV
	RW = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[43])))
	cw = Fn528(m, RW, b+48, 2)
	a = m.M
	if cw == 0 {
		e = 31
		d = b
		f = ah
		goto a
	}
	rE = m.G1
	rF = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[42])))
	j8 = 31
	rG = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[41])))
	ga = Fn529(m, cw, rG)
	a = m.M
	if ga == 0 {
		d8 = j8
		d9 = cw
		goto s
	}
	rH = 0
	RX = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[1])))
	RZ = m.Env.PyDict_SetItem(m, RY, rG, ga)
	a = m.M
	if RZ < rH {
		p7 = j8
		p8 = ga
		p9 = cw
		qa = rH
		goto ah
	}
	rI = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < rI {
		goto bR
	}
	rJ = rI + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = rJ
	if rJ != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
bR:
	gb = Fn529(m, cw, rF)
	a = m.M
	if gb == 0 {
		d8 = j8
		d9 = cw
		goto s
	}
	rK = 0
	R0 = m.G1
	R1 = *(*int32)(unsafe.Add(a, uint32(R0)+uint32(_consts[1])))
	R2 = m.Env.PyDict_SetItem(m, R1, rF, gb)
	a = m.M
	if !(rK <= R2) {
		gc = 0
		h = j8
		i = gb
		j = gc
		g = cw
		k = gc
		l = gc
		n = rK
		o = gc
		p = gc
		q = gc
		goto b
	}
	rL = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < rL {
		goto bS
	}
	rM = rL + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = rM
	if rM != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
bS:
	rN = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < rN {
		goto bT
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = rO
	if rO != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bT:
	mr = m.G1
	R3 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = R3
	R4 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R4
	R5 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[46])))
	cx = Fn528(m, R5, b+48, 2)
	a = m.M
	if cx == 0 {
		e = 32
		d = b
		f = ah
		goto a
	}
	rP = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[45])))
	j9 = 32
	rR = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[44])))
	gd = Fn529(m, cx, rR)
	a = m.M
	if gd == 0 {
		d8 = j9
		d9 = cx
		goto s
	}
	rS = 0
	R6 = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[1])))
	R8 = m.Env.PyDict_SetItem(m, R7, rR, gd)
	a = m.M
	if R8 < rS {
		p7 = j9
		p8 = gd
		p9 = cx
		qa = rS
		goto ah
	}
	rT = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < rT {
		goto bU
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = rU
	if rU != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
bU:
	ge = Fn529(m, cx, rQ)
	a = m.M
	if ge == 0 {
		d8 = j9
		d9 = cx
		goto s
	}
	rV = 0
	R9 = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[1])))
	Sb = m.Env.PyDict_SetItem(m, Sa, rQ, ge)
	a = m.M
	if !(rV <= Sb) {
		gf = 0
		h = j9
		i = ge
		j = gf
		g = cx
		k = gf
		l = gf
		n = rV
		o = gf
		p = gf
		q = gf
		goto b
	}
	rW = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < rW {
		goto bV
	}
	rX = rW + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = rX
	if rX != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
bV:
	rY = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < rY {
		goto bW
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = rZ
	if rZ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bW:
	Sc = m.G1
	Sd = *(*int32)(unsafe.Add(a, uint32(Sc)+uint32(_consts[24])))
	cy = Fn530(m, Sd)
	a = m.M
	if cy == 0 {
		e = 34
		d = b
		f = ah
		goto a
	}
	Se = m.G9
	if cy == Se {
		goto bX
	}
	Sf = m.G10
	if cy == Sf {
		goto bX
	}
	Sg = m.G5
	if cy != Sg {
		goto hO
	}
bX:
	Sh = m.G9
	r2 = base.B2i32(cy == Sh)
	goto bN
hO:
	r0 = 0
	r1 = m.Env.PyObject_IsTrue(m, cy)
	a = m.M
	if r0 <= r1 {
		r2 = r1
		goto bN
	}
	jm = 34
	jn = cy
	jo = r0
	goto N
P:
	lu = 0
	v = lr
	w = ls
	x = lu
	y = lu
	z = lt
	A = lu
	B = lu
	goto c
ai:
	Pt = 0
	lD = p0
	lE = p1
	lF = p2
	lG = p3
	lH = Pt
	lI = p4
	lJ = p5
	lK = Pt
	lL = p6
	goto hG
v:
	p0 = fL
	p1 = fM
	p2 = fN
	p3 = fO
	p4 = fP
	p5 = 0
	p6 = fQ
	goto ai
Q:
	fL = lm
	fM = ln
	fN = lo
	fO = lp
	fP = lq
	fQ = 0
	goto v
R:
	lm = li
	ln = lj
	lo = lk
	lp = ll
	lq = 0
	goto Q
bY:
	li = Pr
	lj = Ps
	lk = 0
	ll = mt
	goto R
bZ:
	jl = 0
	h = aS
	i = ar
	j = aO
	g = ai
	k = jl
	l = jl
	n = jl
	o = mu
	p = jl
	q = jl
	goto b
k:
	pZ = 0
	h = b1
	i = b2
	j = b3
	g = b4
	k = b5
	l = pZ
	n = b6
	o = b7
	p = pZ
	q = pZ
	goto b
b0:
	Pq = 0
	h = Pi
	i = Pj
	j = Pq
	g = Pk
	k = Pl
	l = Pm
	n = Pn
	o = Po
	p = Pp
	q = Pq
	goto b
b1:
	pY = 0
	Pi = aS
	Pj = ar
	Pk = ai
	Pl = aC
	Pm = pY
	Pn = aw
	Po = pY
	Pp = pY
	goto b0
b2:
	h = ke
	i = aT
	j = 0
	g = b8
	k = bM
	l = Pe
	n = Pf
	o = tF
	p = Pg
	q = Ph
	goto b
b3:
	lh = 0
	Pe = lh
	Pf = lh
	Pg = lh
	Ph = lh
	goto b2
w:
	pX = 0
	h = ke
	i = fJ
	j = b9
	g = b8
	k = bM
	l = pX
	n = cz
	o = fK
	p = pX
	q = pX
	goto b
aj:
	pW = 0
	G = pR
	H = pS
	I = pT
	J = pW
	K = pU
	L = pV
	N = pW
	O = pW
	goto d
t:
	Pd = 0
	G = d2
	H = d3
	I = d4
	J = Pd
	K = d5
	L = d6
	N = Pd
	O = d7
	goto d
l:
	Pc = 0
	lU = bY
	lV = b
	lW = Pc
	lX = bZ
	lY = Pc
	lZ = b0
	goto hI
b4:
	bY = 113
	bZ = 0
	b0 = dl
	goto l
b5:
	Pb = 0
	ea = O5
	eb = b
	ec = O6
	ed = Pb
	ee = O7
	ef = Pb
	eg = O8
	eh = O9
	ei = Pa
	goto H
ak:
	pQ = 0
	O5 = pN
	O6 = pO
	O7 = pP
	O8 = pQ
	O9 = pQ
	Pa = pQ
	goto b5
b6:
	jk = 0
	ea = 123
	eb = b
	ec = dn
	ed = jk
	ee = jk
	ef = O4
	eg = jk
	eh = jk
	ei = jk
	goto H
b7:
	bY = 141
	bZ = 0
	b0 = dp
	goto l
b8:
	jj = 0
	ea = 152
	eb = b
	ec = dr
	ed = jj
	ee = jj
	ef = O3
	eg = jj
	eh = jj
	ei = jj
	goto H
b9:
	bY = 161
	bZ = 0
	b0 = dt
	goto l
f:
	O2 = 0
	h = aj
	i = O2
	j = ak
	g = al
	k = O2
	l = am
	n = an
	o = ao
	p = ap
	q = aq
	goto b
I:
	Uu = m.G1
	Uv = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[34])))
	a8 = Fn530(m, Uv)
	a = m.M
	if a8 != 0 {
		goto hP
	}
	e = 70
	d = b
	f = ah
	goto a
ca:
	m.Env.X_Py_Dealloc(m, uC)
	a = m.M
	goto I
hM:
	uh = m.G1
	Ug = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[1])))
	Uh = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[40])))
	Ui = m.G5
	Uj = m.Env.PyDict_SetItem(m, Ug, Uh, Ui)
	a = m.M
	if 0 <= Uj {
		goto hQ
	}
	e = 64
	d = b
	f = ah
	goto a
hN:
	r5 = m.G1
	Sk = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[1])))
	Sl = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[40])))
	Sm = m.Env.PyDict_SetItem(m, Sk, Sl, gg)
	a = m.M
	if !(0 <= Sm) {
		jm = 35
		jn = gg
		jo = ka
		goto N
	}
	r6 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < r6 {
		goto cb
	}
	r7 = r6 + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = r7
	if r7 != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
cb:
	r8 = m.G1
	Sn = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Sn
	So = *(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[48])))
	el = Fn528(m, So, b+48, 1)
	a = m.M
	if el == 0 {
		e = 36
		d = b
		f = 1
		goto a
	}
	r9 = 36
	Sp = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(Sp)+uint32(_consts[47])))
	gh = Fn529(m, el, sa)
	a = m.M
	if gh == 0 {
		jm = r9
		jn = el
		jo = ka
		goto N
	}
	sb = 0
	Sq = m.G1
	Sr = *(*int32)(unsafe.Add(a, uint32(Sq)+uint32(_consts[1])))
	Ss = m.Env.PyDict_SetItem(m, Sr, sa, gh)
	a = m.M
	if !(sb <= Ss) {
		gi = 0
		h = r9
		i = gh
		j = gi
		g = el
		k = gi
		l = gi
		n = sb
		o = gi
		p = gi
		q = gi
		goto b
	}
	sc = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < sc {
		goto cc
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = sd
	if sd != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
cc:
	se = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < se {
		goto cd
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = sf
	if sf != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
cd:
	sg = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = St
	Su = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[50])))
	em = Fn528(m, Su, b+48, 1)
	a = m.M
	if em == 0 {
		e = 38
		d = b
		f = 1
		goto a
	}
	sh = 38
	Sv = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[49])))
	gj = Fn529(m, em, si)
	a = m.M
	if gj == 0 {
		d8 = sh
		d9 = em
		goto s
	}
	sj = 0
	Sw = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[1])))
	Sy = m.Env.PyDict_SetItem(m, Sx, si, gj)
	a = m.M
	if !(sj <= Sy) {
		gk = 0
		h = sh
		i = gj
		j = gk
		g = em
		k = gk
		l = gk
		n = sj
		o = gk
		p = gk
		q = gk
		goto b
	}
	sk = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < sk {
		goto ce
	}
	sl = sk + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = sl
	if sl != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
ce:
	sm = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < sm {
		goto cf
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = sn
	if sn != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
cf:
	so = m.G1
	Sz = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Sz
	SA = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[52])))
	en = Fn528(m, SA, b+48, 1)
	a = m.M
	if en == 0 {
		e = 39
		d = b
		f = 1
		goto a
	}
	sp = 39
	SB = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[51])))
	gl = Fn529(m, en, sq)
	a = m.M
	if gl == 0 {
		d8 = sp
		d9 = en
		goto s
	}
	sr = 0
	SC = m.G1
	SD = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[1])))
	SE = m.Env.PyDict_SetItem(m, SD, sq, gl)
	a = m.M
	if !(sr <= SE) {
		gm = 0
		h = sp
		i = gl
		j = gm
		g = en
		k = gm
		l = gm
		n = sr
		o = gm
		p = gm
		q = gm
		goto b
	}
	ss = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < ss {
		goto cg
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = st
	if st != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
cg:
	su = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < su {
		goto ch
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = sv
	if sv != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
ch:
	sw = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SF
	SG = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[54])))
	eo = Fn528(m, SG, b+48, 1)
	a = m.M
	if eo == 0 {
		e = 40
		d = b
		f = 1
		goto a
	}
	sx = 40
	SH = m.G1
	sy = *(*int32)(unsafe.Add(a, uint32(SH)+uint32(_consts[53])))
	gn = Fn529(m, eo, sy)
	a = m.M
	if gn == 0 {
		d8 = sx
		d9 = eo
		goto s
	}
	sz = 0
	SI = m.G1
	SJ = *(*int32)(unsafe.Add(a, uint32(SI)+uint32(_consts[1])))
	SK = m.Env.PyDict_SetItem(m, SJ, sy, gn)
	a = m.M
	if !(sz <= SK) {
		gp = 0
		h = sx
		i = gn
		j = gp
		g = eo
		k = gp
		l = gp
		n = sz
		o = gp
		p = gp
		q = gp
		goto b
	}
	sA = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < sA {
		goto ci
	}
	sB = sA + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = sB
	if sB != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
ci:
	sC = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < sC {
		goto cj
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = sD
	if sD != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cj:
	SL = m.G1
	SM = *(*int32)(unsafe.Add(a, uint32(SL)+uint32(_consts[27])))
	di = Fn530(m, SM)
	a = m.M
	if di == 0 {
		e = 42
		d = b
		f = 1
		goto a
	}
	kb = 0
	ms = 42
	SN = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(SN)+uint32(_consts[53])))
	gq = Fn530(m, SO)
	a = m.M
	if gq == kb {
		lr = ms
		ls = di
		lt = kb
		goto P
	}
	sE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gq
	gr = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if gr == 0 {
		p7 = ms
		p8 = gq
		p9 = di
		qa = kb
		goto ah
	}
	sF = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < sF {
		goto ck
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = sG
	if sG != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
ck:
	gs = Fn531(m, di, gr)
	a = m.M
	if gs == 0 {
		gt = 0
		h = ms
		i = gt
		j = gr
		g = di
		k = gt
		l = gt
		n = gt
		o = kb
		p = gt
		q = gt
		goto b
	}
	sH = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < sH {
		goto cl
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = sI
	if sI != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
cl:
	sJ = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < sJ {
		goto cm
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = sK
	if sK != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
cm:
	mt = 0
	sL = m.G1
	SP = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[1])))
	SQ = *(*int32)(unsafe.Add(a, uint32(sL)+uint32(_consts[55])))
	SR = m.Env.PyDict_SetItem(m, SP, SQ, gs)
	a = m.M
	if !(mt <= SR) {
		Pr = 42
		Ps = gs
		goto bY
	}
	sM = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < sM {
		goto cn
	}
	sN = sM + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = sN
	if sN != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
cn:
	SS = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[47])))
	gu = Fn530(m, ST)
	a = m.M
	if gu == 0 {
		e = 44
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gu
	sO = 44
	aO = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aO == 0 {
		Pr = sO
		Ps = gu
		goto bY
	}
	sP = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < sP {
		goto co
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = sQ
	if sQ != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
co:
	sR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sR {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = sR + 1
hR:
	ai = Fn532(m, aO)
	a = m.M
	if ai == 0 {
		li = sO
		lj = aO
		lk = aO
		ll = mt
		goto R
	}
	sS = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sS {
		goto cp
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = sT
	if sT != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cp:
	aS = 44
	ar = m.Env.PyDict_New(m)
	a = m.M
	if ar == 0 {
		ho = 0
		aj = aS
		ak = aO
		al = ai
		am = ho
		an = ho
		ao = ho
		ap = ho
		aq = ho
		goto f
	}
	mu = 0
	SU = m.G1
	SV = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[56])))
	SW = m.G10
	SX = m.Env.PyDict_SetItem(m, ar, SV, SW)
	a = m.M
	if SX < mu {
		goto bZ
	}
	aC = Fn533(m, ai, ar)
	a = m.M
	if aC == 0 {
		goto bZ
	}
	sU = m.G1
	sV = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[57])))
	SY = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[58])))
	aw = Fn534(m, aC, ai, sV, sV, ar, SY)
	a = m.M
	if aw == 0 {
		kc = 0
		h = aS
		i = ar
		j = aO
		g = ai
		k = aC
		l = kc
		n = kc
		o = mu
		p = kc
		q = kc
		goto b
	}
	if ai == aO {
		goto hS
	}
	sW = 0
	SZ = m.G1
	S0 = m.Env.PyDict_SetItemString(m, aw, SZ+84701, aO)
	a = m.M
	if S0 < sW {
		b1 = aS
		b2 = ar
		b3 = aO
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = sW
		goto k
	}
hS:
	sX = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < sX {
		goto cq
	}
	sY = sX + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = sY
	if sY != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
cq:
	V = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if V == 0 {
		goto b1
	}
	sZ = 0
	s0 = m.G1
	S1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[59])))
	S2 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[60])))
	S3 = m.Env.PyDict_SetItem(m, V, S1, S2)
	a = m.M
	if S3 < sZ {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = sZ
		goto k
	}
	s1 = 0
	s2 = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[61])))
	S5 = *(*int32)(unsafe.Add(a, uint32(s2)+uint32(_consts[62])))
	S6 = m.Env.PyDict_SetItem(m, V, S4, S5)
	a = m.M
	if S6 < s1 {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = s1
		goto k
	}
	s3 = 0
	s4 = m.G1
	S7 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[63])))
	S8 = *(*int32)(unsafe.Add(a, uint32(s4)+uint32(_consts[62])))
	S9 = m.Env.PyDict_SetItem(m, V, S7, S8)
	a = m.M
	if S9 < s3 {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = s3
		goto k
	}
	s5 = 0
	s6 = m.G1
	Ta = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[64])))
	Tb = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[62])))
	Tc = m.Env.PyDict_SetItem(m, V, Ta, Tb)
	a = m.M
	if Tc < s5 {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = s5
		goto k
	}
	s7 = 0
	s8 = m.G1
	Td = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[65])))
	Te = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[62])))
	Tf = m.Env.PyDict_SetItem(m, V, Td, Te)
	a = m.M
	if Tf < s7 {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = s7
		goto k
	}
	s9 = 0
	ta = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[66])))
	Th = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[62])))
	Ti = m.Env.PyDict_SetItem(m, V, Tg, Th)
	a = m.M
	if Ti < s9 {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = s9
		goto k
	}
	tb = 0
	tc = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[67])))
	Tk = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[62])))
	Tl = m.Env.PyDict_SetItem(m, V, Tj, Tk)
	a = m.M
	if Tl < tb {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = tb
		goto k
	}
	td = 0
	te = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[68])))
	Tn = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[62])))
	To = m.Env.PyDict_SetItem(m, V, Tm, Tn)
	a = m.M
	if To < td {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = td
		goto k
	}
	tf = 0
	tg = m.G1
	Tp = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[69])))
	Tq = *(*int32)(unsafe.Add(a, uint32(tg)+uint32(_consts[62])))
	Tr = m.Env.PyDict_SetItem(m, V, Tp, Tq)
	a = m.M
	if Tr < tf {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = tf
		goto k
	}
	th = 0
	ti = m.G1
	Ts = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[70])))
	Tt = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[62])))
	Tu = m.Env.PyDict_SetItem(m, V, Ts, Tt)
	a = m.M
	if Tu < th {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = th
		goto k
	}
	Tv = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Tw = m.G11
	Tx = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(Tx)+uint32(_consts[71])))
	if Tv != Tw {
		goto hT
	}
	Ty = m.Env.PyDict_SetItem(m, aw, tj, V)
	a = m.M
	tk = Ty
hU:
	tl = 0
	if tk < tl {
		b1 = aS
		b2 = ar
		b3 = V
		b4 = ai
		b5 = aC
		b6 = aw
		b7 = tl
		goto k
	}
	tm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < tm {
		goto cr
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = tn
	if tn != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
cr:
	TA = m.G1
	TB = *(*int32)(unsafe.Add(a, uint32(TA)+uint32(_consts[57])))
	ep = Fn535(m, aC, TB, ai, aw, ar)
	a = m.M
	if ep == 0 {
		goto b1
	}
	TC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ep)
	a = m.M
	to = m.G1
	TD = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[1])))
	TE = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[57])))
	TF = m.Env.PyDict_SetItem(m, TD, TE, ep)
	a = m.M
	if 0 <= TF {
		goto hV
	}
	kd = 0
	h = aS
	i = ar
	j = ep
	g = ai
	k = aC
	l = kd
	n = aw
	o = kd
	p = kd
	q = kd
	goto b
hT:
	Tz = m.Env.PyObject_SetItem(m, aw, tj, V)
	a = m.M
	tk = Tz
	goto hU
hV:
	tp = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < tp {
		goto cs
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = tq
	if tq != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cs:
	tr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < tr {
		goto ct
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ts
	if ts != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
ct:
	tt = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < tt {
		goto cu
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = tu
	if tu != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cu:
	tv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < tv {
		goto cv
	}
	tw = tv + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = tw
	if tw != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
cv:
	tx = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < tx {
		goto cw
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ty
	if ty != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cw:
	TG = m.G1
	TH = *(*int32)(unsafe.Add(a, uint32(TG)+uint32(_consts[47])))
	gv = Fn530(m, TH)
	a = m.M
	if gv == 0 {
		e = 56
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gv
	mv = 0
	tz = 56
	aT = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aT == mv {
		lr = tz
		ls = gv
		lt = mv
		goto P
	}
	tA = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < tA {
		goto cx
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = tB
	if tB != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
cx:
	tC = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < tC {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = tC + 1
hW:
	bM = Fn532(m, aT)
	a = m.M
	if bM == 0 {
		gw = 0
		h = tz
		i = aT
		j = gw
		g = aT
		k = gw
		l = gw
		n = gw
		o = mv
		p = gw
		q = gw
		goto b
	}
	tD = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < tD {
		goto cy
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = tE
	if tE != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cy:
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 == 0 {
		li = 56
		lj = aT
		lk = 0
		ll = bM
		goto R
	}
	tF = 0
	ke = 56
	TI = m.G1
	TJ = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[56])))
	TK = m.G10
	TL = m.Env.PyDict_SetItem(m, b8, TJ, TK)
	a = m.M
	if TL < tF {
		goto b3
	}
	cz = Fn533(m, bM, b8)
	a = m.M
	if cz == 0 {
		goto b3
	}
	tG = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[72])))
	TM = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[58])))
	b9 = Fn534(m, cz, bM, tH, tH, b8, TM)
	a = m.M
	if b9 == 0 {
		mw = 0
		Pe = mw
		Pf = cz
		Pg = mw
		Ph = mw
		goto b2
	}
	if bM == aT {
		goto hX
	}
	tI = 0
	TN = m.G1
	TO = m.Env.PyDict_SetItemString(m, b9, TN+84701, aT)
	a = m.M
	if TO < tI {
		fJ = aT
		fK = tI
		goto w
	}
hX:
	tJ = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < tJ {
		goto cz
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = tK
	if tK != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cz:
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU != 0 {
		goto hY
	}
	mx = 0
	t2 = mx
	t3 = mx
	t4 = mx
hZ:
	t5 = 0
	h = ke
	i = t5
	j = b9
	g = b8
	k = bM
	l = t2
	n = cz
	o = t3
	p = t4
	q = t5
	goto b
h0:
	Uc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eq)
	a = m.M
	t6 = m.G1
	Ud = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[1])))
	Ue = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[72])))
	Uf = m.Env.PyDict_SetItem(m, Ud, Ue, eq)
	a = m.M
	if 0 <= Uf {
		goto h1
	}
	kf = 0
	h = ke
	i = eq
	j = b9
	g = b8
	k = bM
	l = kf
	n = cz
	o = kf
	p = kf
	q = kf
	goto b
hY:
	tL = 0
	tM = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[73])))
	TQ = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[60])))
	TR = m.Env.PyDict_SetItem(m, aU, TP, TQ)
	a = m.M
	if TR < tL {
		fJ = aU
		fK = tL
		goto w
	}
	tN = 0
	tO = m.G1
	TS = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[74])))
	TT = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[62])))
	TU = m.Env.PyDict_SetItem(m, aU, TS, TT)
	a = m.M
	if TU < tN {
		fJ = aU
		fK = tN
		goto w
	}
	tP = 0
	tQ = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[75])))
	TW = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[62])))
	TX = m.Env.PyDict_SetItem(m, aU, TV, TW)
	a = m.M
	if TX < tP {
		fJ = aU
		fK = tP
		goto w
	}
	tR = 0
	tS = m.G1
	TY = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[67])))
	TZ = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[62])))
	T1 = m.Env.PyDict_SetItem(m, aU, TY, TZ)
	a = m.M
	if T1 < tR {
		fJ = aU
		fK = tR
		goto w
	}
	tT = 0
	tU = m.G1
	T2 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[76])))
	T3 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[77])))
	T4 = m.Env.PyDict_SetItem(m, aU, T2, T3)
	a = m.M
	if T4 < tT {
		fJ = aU
		fK = tT
		goto w
	}
	T5 = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	T6 = m.G11
	T7 = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[71])))
	if T5 != T6 {
		goto h2
	}
	T8 = m.Env.PyDict_SetItem(m, b9, tV, aU)
	a = m.M
	tW = T8
h3:
	tX = 0
	if tW < tX {
		fJ = aU
		fK = tX
		goto w
	}
	tY = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < tY {
		goto cA
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = tZ
	if tZ != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
cA:
	Ua = m.G1
	Ub = *(*int32)(unsafe.Add(a, uint32(Ua)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ub
	t0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t0
	eq = m.Env.PyObject_VectorcallDict(m, cz, b+48|4, int32(-2147483645), b8)
	a = m.M
	if eq != 0 {
		goto h0
	}
	t1 = 0
	t2 = t1
	t3 = t0
	t4 = t1
	goto hZ
h2:
	T9 = m.Env.PyObject_SetItem(m, b9, tV, aU)
	a = m.M
	tW = T9
	goto h3
h1:
	t7 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < t7 {
		goto cB
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = t8
	if t8 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
cB:
	t9 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < t9 {
		goto cC
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = ua
	if ua != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
cC:
	ub = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ub {
		goto cD
	}
	uc = ub + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = uc
	if uc != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
cD:
	ud = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ud {
		goto cE
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ue
	if ue != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
cE:
	uf = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < uf {
		goto I
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = ug
	if ug == 0 {
		uC = bM
		goto ca
	}
	goto I
hQ:
	Uk = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Uk
	aV = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aV == 0 {
		e = 66
		d = b
		f = 1
		goto a
	}
	ui = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < ui {
		goto h4
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = ui + 1
h4:
	bN = Fn532(m, aV)
	a = m.M
	if bN == 0 {
		er = 0
		h = 66
		i = er
		j = er
		g = aV
		k = aV
		l = er
		n = er
		o = er
		p = er
		q = er
		goto b
	}
	uj = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < uj {
		goto cF
	}
	uk = uj + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = uk
	if uk != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cF:
	ul = 0
	cA = Fn536(m, ul, bN)
	a = m.M
	if cA == 0 {
		my = 0
		lM = 66
		lN = b
		lO = aV
		lP = my
		lQ = bN
		lR = my
		lS = my
		lT = ul
		goto hH
	}
	um = 0
	kg = 66
	un = m.G1
	uo = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[57])))
	Ul = *(*int32)(unsafe.Add(a, uint32(un)+uint32(_consts[58])))
	cN = Fn534(m, cA, bN, uo, uo, um, Ul)
	a = m.M
	if cN == 0 {
		mz = 0
		lv = kg
		lw = cA
		lx = aV
		ly = mz
		lz = bN
		lA = um
		lB = mz
		lC = mz
		goto Z
	}
	if bN == aV {
		goto h5
	}
	up = 0
	Um = m.G1
	Un = m.Env.PyDict_SetItemString(m, cN, Um+84701, aV)
	a = m.M
	if !(up <= Un) {
		kh = 0
		h = kg
		i = kh
		j = cN
		g = cA
		k = aV
		l = kh
		n = bN
		o = up
		p = kh
		q = kh
		goto b
	}
h5:
	uq = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < uq {
		goto cG
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = ur
	if ur != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
cG:
	us = 0
	Uo = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(Uo)+uint32(_consts[57])))
	es = Fn535(m, cA, Up, bN, cN, us)
	a = m.M
	if es == 0 {
		mA = 0
		aj = kg
		ak = cN
		al = cA
		am = mA
		an = bN
		ao = us
		ap = mA
		aq = mA
		goto f
	}
	Uq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, es)
	a = m.M
	ut = m.G1
	Ur = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[1])))
	Us = *(*int32)(unsafe.Add(a, uint32(ut)+uint32(_consts[57])))
	Ut = m.Env.PyDict_SetItem(m, Ur, Us, es)
	a = m.M
	if !(0 <= Ut) {
		hp = 0
		h = kg
		i = hp
		j = cN
		g = cA
		k = es
		l = hp
		n = bN
		o = hp
		p = hp
		q = hp
		goto b
	}
	uu = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < uu {
		goto cH
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = uv
	if uv != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
cH:
	uw = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < uw {
		goto cI
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ux
	if ux != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
cI:
	uy = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < uy {
		goto cJ
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = uz
	if uz != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
cJ:
	uA = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < uA {
		goto I
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = uB
	if uB != 0 {
		goto I
	}
	uC = bN
	goto ca
hP:
	Uw = m.G1
	Ux = *(*int32)(unsafe.Add(a, uint32(Uw)+uint32(_consts[33])))
	bO = Fn530(m, Ux)
	a = m.M
	if bO != 0 {
		goto h6
	}
	OI = 70
	OJ = 0
	OK = a8
h7:
	pm = 0
	bx = OI
	by = b
	bz = OJ
	bA = OK
	bB = pm
	bC = pm
	bD = pm
	goto j
S:
	aj = ld
	ak = le
	al = c
	am = lf
	an = s
	ao = 0
	ap = lg
	aq = t
	goto f
q:
	ld = cK
	le = cL
	lf = cM
	lg = 0
	goto S
o:
	pM = 0
	h = ct
	i = cu
	j = r
	g = c
	k = cv
	l = pM
	n = s
	o = pM
	p = pM
	q = t
	goto b
E:
	ct = 171
	cu = ca
	cv = ha
	goto o
cK:
	pL = 0
	h = OZ
	i = pL
	j = r
	g = c
	k = O0
	l = O1
	n = s
	o = pL
	p = pL
	q = t
	goto b
al:
	OY = 0
	aj = pF
	ak = pG
	al = pH
	am = pI
	an = pJ
	ao = OY
	ap = OY
	aq = pK
	goto f
am:
	OX = 0
	h = hB
	i = OX
	j = r
	g = c
	k = pE
	l = OX
	n = s
	o = ew
	p = cP
	q = t
	goto b
F:
	cK = g9
	cL = r
	cM = 0
	goto q
m:
	OW = 0
	h = bP
	i = W
	j = r
	g = c
	k = bX
	l = OW
	n = s
	o = aD
	p = OW
	q = t
	goto b
x:
	OZ = hF
	O0 = fI
	O1 = bE
	goto cK
p:
	OV = 0
	h = hF
	i = OV
	j = r
	g = c
	k = cs
	l = bE
	n = s
	o = aP
	p = OV
	q = t
	goto b
y:
	OU = 0
	h = fA
	i = fB
	j = fC
	g = fD
	k = OU
	l = fE
	n = fF
	o = OU
	p = fG
	q = fH
	goto b
an:
	OT = 0
	fA = pC
	fB = pD
	fC = r
	fD = c
	fE = OT
	fF = s
	fG = OT
	fH = t
	goto y
ao:
	pB = 0
	h = ko
	i = pB
	j = r
	g = c
	k = pA
	l = pB
	n = s
	o = cR
	p = pB
	q = t
	goto b
cL:
	pz = 0
	h = kp
	i = pz
	j = r
	g = c
	k = yo
	l = pz
	n = s
	o = dw
	p = pz
	q = t
	goto b
cM:
	py = 0
	h = gG
	i = OS
	j = r
	g = c
	k = py
	l = py
	n = s
	o = bQ
	p = py
	q = t
	goto b
cN:
	OR = 0
	aj = gG
	ak = r
	al = c
	am = OR
	an = s
	ao = bQ
	ap = OR
	aq = t
	goto f
ap:
	OQ = 0
	fA = pw
	fB = px
	fC = r
	fD = c
	fE = OQ
	fF = s
	fG = OQ
	fH = t
	goto y
u:
	OP = 0
	ld = d1
	le = r
	lf = OP
	lg = OP
	goto S
aq:
	pv = 0
	h = hN
	i = pu
	j = r
	g = c
	k = pv
	l = pv
	n = s
	o = cb
	p = pv
	q = t
	goto b
cO:
	OO = 0
	aj = hN
	ak = r
	al = c
	am = OO
	an = s
	ao = cb
	ap = OO
	aq = t
	goto f
ar:
	fA = kq
	fB = pt
	fC = r
	fD = c
	fE = cS
	fF = s
	fG = 0
	fH = t
	goto y
n:
	ON = 0
	fA = bR
	fB = bS
	fC = bT
	fD = bU
	fE = ON
	fF = bV
	fG = ON
	fH = bW
	goto y
T:
	ps = 0
	h = kr
	i = lc
	j = r
	g = c
	k = ps
	l = ps
	n = s
	o = cC
	p = ps
	q = t
	goto b
as:
	pr = 0
	h = ks
	i = pq
	j = r
	g = c
	k = pr
	l = pr
	n = s
	o = cU
	p = pr
	q = t
	goto b
at:
	pp = 0
	h = kt
	i = po
	j = r
	g = c
	k = cV
	l = pp
	n = s
	o = pp
	p = pp
	q = t
	goto b
cP:
	OM = 0
	aj = h0
	ak = r
	al = c
	am = OM
	an = s
	ao = cD
	ap = OM
	aq = t
	goto f
cQ:
	pn = 0
	h = m7
	i = OL
	j = r
	g = c
	k = pn
	l = pn
	n = s
	o = dC
	p = pn
	q = t
	goto b
h6:
	dj = 0
	dk = 70
	Uy = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(Uy)+uint32(_consts[34])))
	et = Fn530(m, Uz)
	a = m.M
	if et == 0 {
		mB = 0
		v = dk
		w = bO
		x = mB
		y = a8
		z = dj
		A = mB
		B = mB
		goto c
	}
	uD = m.G1
	UA = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = UA
	asm = *(*int64)(unsafe.Add(a, uint32(uD)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = asm
	gx = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if gx == 0 {
		mC = 0
		aj = dk
		ak = et
		al = bO
		am = mC
		an = a8
		ao = dj
		ap = mC
		aq = mC
		goto f
	}
	cO = Fn531(m, et, gx)
	a = m.M
	if cO == 0 {
		ki = 0
		h = dk
		i = ki
		j = et
		g = bO
		k = gx
		l = ki
		n = a8
		o = dj
		p = ki
		q = ki
		goto b
	}
	uE = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < uE {
		goto cR
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = uF
	if uF != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
cR:
	uG = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < uG {
		goto cS
	}
	uH = uG + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = uH
	if uH != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
cS:
	UB = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[34])))
	eu = Fn530(m, UC)
	a = m.M
	if eu == 0 {
		pR = dk
		pS = cO
		pT = bO
		pU = a8
		pV = dj
		goto aj
	}
	UD = m.G1
	asn = *(*int64)(unsafe.Add(a, uint32(UD)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = asn
	gy = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if gy == 0 {
		uI = 0
		Pi = dk
		Pj = cO
		Pk = bO
		Pl = eu
		Pm = uI
		Pn = a8
		Po = dj
		Pp = uI
		goto b0
	}
	gz = Fn531(m, eu, gy)
	a = m.M
	if gz == 0 {
		b1 = dk
		b2 = cO
		b3 = gy
		b4 = bO
		b5 = eu
		b6 = a8
		b7 = dj
		goto k
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < uJ {
		goto cT
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = uK
	if uK != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
cT:
	uL = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < uL {
		goto cU
	}
	uM = uL + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = uM
	if uM != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cO
	gA = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if gA == 0 {
		d2 = dk
		d3 = cO
		d4 = bO
		d5 = a8
		d6 = dj
		d7 = gz
		goto t
	}
	uN = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < uN {
		goto cV
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = uO
	if uO != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
cV:
	uP = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < uP {
		goto cW
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = uQ
	if uQ != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
cW:
	gB = Fn531(m, bO, gA)
	a = m.M
	if gB == 0 {
		hq = 0
		h = dk
		i = hq
		j = gA
		g = bO
		k = hq
		l = hq
		n = a8
		o = dj
		p = hq
		q = hq
		goto b
	}
	uR = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < uR {
		goto cX
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = uS
	if uS != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cX:
	uT = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < uT {
		goto cY
	}
	uU = uT + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = uU
	if uU != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gB
	UE = m.G28
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = UE
	UF = m.G35
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = UF
	UG = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = UG
	gC = m.Env.PyTuple_FromArray(m, b+48, int32(4))
	a = m.M
	if gC != 0 {
		goto h8
	}
	I6 = 70
	I7 = 0
	I8 = a8
	I9 = gB
h9:
	Ja = 0
	bx = I6
	by = b
	bz = I7
	bA = I8
	bB = Ja
	bC = Ja
	bD = I9
	goto j
U:
	OI = la
	OJ = 0
	OK = lb
	goto h7
au:
	pl = 0
	bx = pk
	by = b
	bz = pl
	bA = k9
	bB = pl
	bC = pl
	bD = k9
	goto j
cZ:
	k8 = 0
	aj = OE
	ak = OF
	al = OG
	am = k8
	an = k8
	ao = k8
	ap = k8
	aq = OH
	goto f
c0:
	pF = Oz
	pG = OA
	pH = OB
	pI = 0
	pJ = OC
	pK = OD
	goto al
c1:
	k7 = 0
	h = 400
	i = aJ
	j = Oy
	g = aY
	k = k7
	l = k7
	n = bJ
	o = k7
	p = k7
	q = cF
	goto b
J:
	pj = 0
	G = je
	H = jf
	I = jg
	J = pj
	K = jh
	L = pj
	N = pj
	O = ji
	goto d
c2:
	pi = 0
	h = Ot
	i = pi
	j = pi
	g = ph
	k = pi
	l = Ou
	n = ph
	o = Ov
	p = Ow
	q = Ox
	goto b
av:
	pg = 0
	Ot = pd
	Ou = pg
	ph = pe
	Ov = pg
	Ow = pg
	Ox = pf
	goto c2
aw:
	Os = 0
	hb = pb
	hc = aE
	hd = aZ
	he = Os
	hf = Os
	hg = pc
	hh = U
	goto D
ax:
	Or = 0
	G = kx
	H = aE
	I = aZ
	J = Or
	K = pa
	L = cX
	N = Or
	O = U
	goto d
c3:
	Oq = 0
	li = Oo
	lj = Op
	lk = Oq
	ll = Oq
	goto R
c4:
	k6 = 0
	h = Ok
	i = o9
	j = k6
	g = o9
	k = k6
	l = Ol
	n = k6
	o = Om
	p = On
	q = k6
	goto b
V:
	Oj = 0
	G = k0
	H = k1
	I = k2
	J = k3
	K = k4
	L = Oj
	N = Oj
	O = k5
	goto d
c5:
	k0 = Oh
	k1 = bK
	k2 = Oi
	k3 = 0
	k4 = az
	k5 = a0
	goto V
ay:
	Og = 0
	G = o3
	H = o4
	I = o5
	J = Og
	K = o6
	L = Og
	N = o7
	O = o8
	goto d
W:
	o3 = kZ
	o4 = as
	o5 = C
	o6 = S
	o7 = 0
	o8 = X
	goto ay
c6:
	fA = kC
	fB = as
	fC = Cu
	fD = C
	fE = cG
	fF = S
	fG = 0
	fH = X
	goto y
X:
	o2 = 0
	h = kC
	i = as
	j = ce
	g = C
	k = o2
	l = cG
	n = S
	o = o2
	p = o2
	q = X
	goto b
az:
	fA = kD
	fB = as
	fC = o1
	fD = C
	fE = cZ
	fF = S
	fG = 0
	fH = X
	goto y
Y:
	o0 = 0
	h = kE
	i = as
	j = kY
	g = C
	k = o0
	l = o0
	n = S
	o = cH
	p = o0
	q = X
	goto b
c7:
	kX = 0
	h = Oe
	i = as
	j = kX
	g = C
	k = Of
	l = kX
	n = S
	o = kX
	p = kX
	q = X
	goto b
K:
	oZ = 0
	h = kF
	i = as
	j = jd
	g = C
	k = oZ
	l = oZ
	n = S
	o = cg
	p = oZ
	q = X
	goto b
c8:
	Od = 0
	aj = Oa
	ak = Ob
	al = aK
	am = Od
	an = bd
	ao = at
	ap = Od
	aq = Oc
	goto f
z:
	Oa = 489
	Ob = fz
	Oc = aL
	goto c8
aA:
	N9 = 0
	v = oU
	w = oV
	x = N9
	y = oW
	z = oX
	A = oY
	B = N9
	goto c
e:
	N8 = 0
	v = ab
	w = ac
	x = N8
	y = ad
	z = ae
	A = N8
	B = af
	goto c
c9:
	kW = 0
	v = N5
	w = N6
	x = kW
	y = kW
	z = kW
	A = kW
	B = N7
	goto c
da:
	N4 = 0
	bx = N0
	by = b
	bz = N4
	bA = N1
	bB = N2
	bC = N3
	bD = N4
	goto j
aB:
	NZ = 0
	aj = oO
	ak = oP
	al = oQ
	am = NZ
	an = oR
	ao = oS
	ap = NZ
	aq = oT
	goto f
db:
	oO = 506
	oP = NY
	oQ = bF
	oR = cc
	oS = aQ
	oT = aF
	goto aB
dc:
	NX = 0
	v = NS
	w = NT
	x = NX
	y = NX
	z = NU
	A = NV
	B = NW
	goto c
h:
	NR = 0
	G = br
	H = bs
	I = bt
	J = NR
	K = bu
	L = bv
	N = NR
	O = bw
	goto d
dd:
	oN = 0
	bx = NO
	by = b
	bz = oN
	bA = NP
	bB = NQ
	bC = oN
	bD = oN
	goto j
aC:
	NN = 0
	bx = oJ
	by = b
	bz = NN
	bA = oK
	bB = oL
	bC = NN
	bD = oM
	goto j
de:
	NM = 0
	v = NK
	w = Y
	x = NM
	y = aM
	z = NM
	A = NL
	B = bf
	goto c
aD:
	k0 = oH
	k1 = oI
	k2 = Y
	k3 = 0
	k4 = aM
	k5 = bf
	goto V
df:
	NJ = 0
	G = nG
	H = NI
	I = Y
	J = NJ
	K = aM
	L = cJ
	N = NJ
	O = bf
	goto d
aE:
	kV = 0
	h = kJ
	i = oG
	j = kV
	g = Y
	k = c0
	l = kV
	n = aM
	o = kV
	p = kV
	q = bf
	goto b
aF:
	kU = 0
	h = kK
	i = kU
	j = c3
	g = a4
	k = kU
	l = kU
	n = oF
	o = aH
	p = kU
	q = aB
	goto b
A:
	NH = 0
	fR = 554
	fS = b
	fT = NH
	fU = bi
	fV = NH
	goto O
B:
	oE = 0
	v = HJ
	w = bj
	x = oE
	y = oE
	z = bi
	A = oE
	B = fy
	goto c
dg:
	bY = 575
	bZ = 0
	b0 = dH
	goto l
dh:
	oD = 0
	v = ND
	w = NE
	x = oD
	y = NF
	z = NG
	A = oD
	B = oD
	goto c
di:
	NC = 0
	hb = Nx
	hc = Ny
	hd = Nz
	he = NC
	hf = NA
	hg = NC
	hh = NB
	goto D
G:
	Nw = 0
	p0 = g4
	p1 = g5
	p2 = Nw
	p3 = Nw
	p4 = g6
	p5 = g7
	p6 = g8
	goto ai
dj:
	Nv = 0
	lv = Np
	lw = Nq
	lx = Nr
	ly = Nv
	lz = Ns
	lA = Nt
	lB = Nv
	lC = Nu
	goto Z
dk:
	No = 0
	fR = Nm
	fS = b
	fT = No
	fU = Nn
	fV = No
	goto O
dl:
	Nl = 0
	v = Nj
	w = u
	x = Nl
	y = D
	z = P
	A = Nl
	B = Nk
	goto c
aG:
	Ni = 0
	G = n4
	H = oC
	I = u
	J = Ni
	K = D
	L = P
	N = Ni
	O = c6
	goto d
L:
	Nj = jc
	Nk = 0
	goto dl
aH:
	d2 = oA
	d3 = oB
	d4 = u
	d5 = D
	d6 = P
	d7 = 0
	goto t
i:
	oz = 0
	G = bm
	H = bn
	I = bo
	J = oz
	K = bp
	L = bq
	N = oz
	O = oz
	goto d
ia:
	Jb = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[81])))
	Jd = 0
	amV = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[58])))
	u = Fn534(m, P, D, Jc, Jc, Jd, amV)
	a = m.M
	if u == Jd {
		oJ = I5
		oK = D
		oL = P
		oM = a6
		goto aC
	}
	if D == a6 {
		goto dm
	}
	Je = 0
	amW = m.G1
	amX = m.Env.PyDict_SetItemString(m, u, amW+84701, a6)
	a = m.M
	if Je <= amX {
		goto dm
	}
	Np = 601
	Nq = u
	Nr = Je
	Ns = D
	Nt = P
	Nu = a6
	goto dj
h8:
	uV = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < uV {
		goto dn
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = uW
	if uW != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
dn:
	gD = Fn531(m, a8, gC)
	a = m.M
	if gD != 0 {
		goto ib
	}
	vM = 70
	vN = gC
	vO = 0
	vP = a8
ic:
	kj = 0
	ea = vM
	eb = b
	ec = vN
	ed = kj
	ee = vO
	ef = vP
	eg = kj
	eh = kj
	ei = kj
	goto H
id:
	vQ = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[82])))
	WG = *(*int32)(unsafe.Add(a, uint32(vQ)+uint32(_consts[58])))
	c = Fn534(m, t, s, vR, vR, 0, WG)
	a = m.M
	if c != 0 {
		goto ie
	}
	kk = 0
	ea = mM
	eb = b
	ec = aX
	ed = kk
	ee = kk
	ef = s
	eg = kk
	eh = kk
	ei = t
	goto H
ib:
	uX = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < uX {
		goto do
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = uY
	if uY != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
do:
	uZ = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < uZ {
		goto dp
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = u0
	if u0 != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
dp:
	u1 = 0
	u2 = m.G1
	UH = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[1])))
	UI = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[83])))
	UJ = m.Env.PyDict_SetItem(m, UH, UI, gD)
	a = m.M
	if !(u1 <= UJ) {
		bY = 70
		bZ = u1
		b0 = gD
		goto l
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < u3 {
		goto dq
	}
	u4 = u3 + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = u4
	if u4 != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
dq:
	aW = m.G1
	UK = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = UK
	UL = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = UL
	UM = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = UM
	UN = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = UN
	UO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = UO
	UP = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = UP
	UQ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UQ
	UR = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = UR
	US = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = US
	UT = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = UT
	UU = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = UU
	UV = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = UV
	UW = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = UW
	UX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = UX
	UY = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = UY
	UZ = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = UZ
	U0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U0
	gE = Fn537(m, b+48, 17)
	a = m.M
	if gE == 0 {
		e = 72
		d = b
		f = ah
		goto a
	}
	u5 = 0
	u6 = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[1])))
	U2 = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[99])))
	U3 = m.Env.PyDict_SetItem(m, U1, U2, gE)
	a = m.M
	if !(u5 <= U3) {
		bY = 72
		bZ = u5
		b0 = gE
		goto l
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < u7 {
		goto dr
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = u8
	if u8 != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
dr:
	u9 = m.G1
	U4 = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[1])))
	U5 = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[100])))
	U6 = m.G5
	U7 = m.Env.PyDict_SetItem(m, U4, U5, U6)
	a = m.M
	if !(0 <= U7) {
		e = 92
		d = b
		f = ah
		goto a
	}
	va = m.G1
	U8 = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[1])))
	U9 = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[101])))
	Va = m.G5
	Vb = m.Env.PyDict_SetItem(m, U8, U9, Va)
	a = m.M
	if !(0 <= Vb) {
		e = 93
		d = b
		f = ah
		goto a
	}
	vb = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[1])))
	Vd = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[102])))
	Ve = m.G5
	Vf = m.Env.PyDict_SetItem(m, Vc, Vd, Ve)
	a = m.M
	if !(0 <= Vf) {
		e = 94
		d = b
		f = ah
		goto a
	}
	vc = m.G1
	Vg = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[1])))
	Vh = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[103])))
	Vi = m.G5
	Vj = m.Env.PyDict_SetItem(m, Vg, Vh, Vi)
	a = m.M
	if !(0 <= Vj) {
		e = 95
		d = b
		f = ah
		goto a
	}
	vd = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[1])))
	Vl = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[104])))
	Vm = m.G5
	Vn = m.Env.PyDict_SetItem(m, Vk, Vl, Vm)
	a = m.M
	if !(0 <= Vn) {
		e = 96
		d = b
		f = ah
		goto a
	}
	mD = m.G1
	Vo = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[1])))
	Vp = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[105])))
	Vq = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[106])))
	Vr = m.Env.PyDict_SetItem(m, Vo, Vp, Vq)
	a = m.M
	if !(0 <= Vr) {
		e = 98
		d = b
		f = ah
		goto a
	}
	mE = m.G1
	Vs = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[1])))
	Vt = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[107])))
	Vu = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[108])))
	Vv = m.Env.PyDict_SetItem(m, Vs, Vt, Vu)
	a = m.M
	if !(0 <= Vv) {
		e = 106
		d = b
		f = ah
		goto a
	}
	mF = m.G1
	Vw = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[1])))
	Vx = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[109])))
	Vy = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[110])))
	Vz = m.Env.PyDict_SetItem(m, Vw, Vx, Vy)
	a = m.M
	if !(0 <= Vz) {
		e = 107
		d = b
		f = ah
		goto a
	}
	mG = m.G1
	VA = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[1])))
	VB = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[111])))
	VC = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[112])))
	VD = m.Env.PyDict_SetItem(m, VA, VB, VC)
	a = m.M
	if !(0 <= VD) {
		e = 108
		d = b
		f = ah
		goto a
	}
	mH = m.G1
	VE = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[1])))
	VF = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[113])))
	VG = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[114])))
	VH = m.Env.PyDict_SetItem(m, VE, VF, VG)
	a = m.M
	if !(0 <= VH) {
		e = 109
		d = b
		f = ah
		goto a
	}
	mI = m.G1
	VI = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[1])))
	VJ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[115])))
	VK = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[116])))
	VL = m.Env.PyDict_SetItem(m, VI, VJ, VK)
	a = m.M
	if !(0 <= VL) {
		e = 110
		d = b
		f = ah
		goto a
	}
	dl = m.Env.PyDict_New(m)
	a = m.M
	if dl == 0 {
		e = 113
		d = b
		f = ah
		goto a
	}
	ve = m.G1
	VM = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[117])))
	VN = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[118])))
	VO = m.Env.PyDict_SetItem(m, dl, VM, VN)
	a = m.M
	if VO < 0 {
		goto b4
	}
	hr = m.G1
	vf = 0
	VP = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[119])))
	VQ = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[58])))
	VR = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[1])))
	VS = *(*int32)(unsafe.Add(a, uint32(hr)+uint32(_consts[120])))
	dm = Fn538(m, hr+680856, vf, VP, VQ, VR, VS)
	a = m.M
	if dm == vf {
		goto b4
	}
	VT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+76)) = dl
	hs = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hs {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hs + 1
	if hs == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hs
	if hs != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
aI:
	vg = 0
	vh = m.G1
	VU = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[1])))
	VV = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[119])))
	VW = m.Env.PyDict_SetItem(m, VU, VV, dm)
	a = m.M
	if !(vg <= VW) {
		pN = 113
		pO = dm
		pP = vg
		goto ak
	}
	vi = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < vi {
		goto ds
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = vj
	if vj != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
ds:
	dn = m.Env.PyDict_New(m)
	a = m.M
	if dn == 0 {
		e = 123
		d = b
		f = ah
		goto a
	}
	vk = 0
	vl = m.G1
	VX = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[117])))
	VY = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[118])))
	VZ = m.Env.PyDict_SetItem(m, dn, VX, VY)
	a = m.M
	if VZ < vk {
		O4 = vk
		goto b6
	}
	mJ = 0
	ht = m.G1
	V0 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[121])))
	V1 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[58])))
	V2 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[1])))
	V3 = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[122])))
	do = Fn538(m, ht+680872, mJ, V0, V1, V2, V3)
	a = m.M
	if do == mJ {
		O4 = mJ
		goto b6
	}
	V4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+76)) = dn
	hu = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < hu {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = hu + 1
	if hu == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = hu
	if hu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aJ:
	vm = 0
	vn = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[1])))
	V6 = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[121])))
	V7 = m.Env.PyDict_SetItem(m, V5, V6, do)
	a = m.M
	if !(vm <= V7) {
		bY = 123
		bZ = vm
		b0 = do
		goto l
	}
	vo = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < vo {
		goto dt
	}
	vp = vo + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = vp
	if vp != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
dt:
	dp = m.Env.PyDict_New(m)
	a = m.M
	if dp == 0 {
		e = 141
		d = b
		f = ah
		goto a
	}
	vq = m.G1
	V8 = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[117])))
	V9 = *(*int32)(unsafe.Add(a, uint32(vq)+uint32(_consts[118])))
	Wa = m.Env.PyDict_SetItem(m, dp, V8, V9)
	a = m.M
	if Wa < 0 {
		goto b7
	}
	hv = m.G1
	vr = 0
	Wb = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[123])))
	Wc = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[58])))
	Wd = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[1])))
	We = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[124])))
	dq = Fn538(m, hv+680888, vr, Wb, Wc, Wd, We)
	a = m.M
	if dq == vr {
		goto b7
	}
	Wf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+76)) = dp
	hw = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < hw {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = hw + 1
	if hw == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = hw
	if hw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
aK:
	vs = 0
	vt = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[1])))
	Wh = *(*int32)(unsafe.Add(a, uint32(vt)+uint32(_consts[123])))
	Wi = m.Env.PyDict_SetItem(m, Wg, Wh, dq)
	a = m.M
	if !(vs <= Wi) {
		pN = 141
		pO = dq
		pP = vs
		goto ak
	}
	vu = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < vu {
		goto du
	}
	vv = vu + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = vv
	if vv != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
du:
	dr = m.Env.PyDict_New(m)
	a = m.M
	if dr == 0 {
		e = 152
		d = b
		f = ah
		goto a
	}
	vw = 0
	vx = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[117])))
	Wk = *(*int32)(unsafe.Add(a, uint32(vx)+uint32(_consts[118])))
	Wl = m.Env.PyDict_SetItem(m, dr, Wj, Wk)
	a = m.M
	if Wl < vw {
		O3 = vw
		goto b8
	}
	mK = 0
	hx = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[125])))
	Wn = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[58])))
	Wo = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[1])))
	Wp = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[126])))
	ds = Fn538(m, hx+680904, mK, Wm, Wn, Wo, Wp)
	a = m.M
	if ds == mK {
		O3 = mK
		goto b8
	}
	Wq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+76)) = dr
	hy = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < hy {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = hy + 1
	if hy == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = hy
	if hy != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
aL:
	vy = 0
	vz = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[1])))
	Ws = *(*int32)(unsafe.Add(a, uint32(vz)+uint32(_consts[125])))
	Wt = m.Env.PyDict_SetItem(m, Wr, Ws, ds)
	a = m.M
	if !(vy <= Wt) {
		bY = 152
		bZ = vy
		b0 = ds
		goto l
	}
	vA = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < vA {
		goto dv
	}
	vB = vA + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = vB
	if vB != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
dv:
	dt = m.Env.PyDict_New(m)
	a = m.M
	if dt == 0 {
		e = 161
		d = b
		f = ah
		goto a
	}
	vC = m.G1
	Wu = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[117])))
	Wv = *(*int32)(unsafe.Add(a, uint32(vC)+uint32(_consts[118])))
	Ww = m.Env.PyDict_SetItem(m, dt, Wu, Wv)
	a = m.M
	if Ww < 0 {
		goto b9
	}
	hz = m.G1
	vD = 0
	Wx = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[127])))
	Wy = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[58])))
	Wz = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[1])))
	WA = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[128])))
	du = Fn538(m, hz+680920, vD, Wx, Wy, Wz, WA)
	a = m.M
	if du == vD {
		goto b9
	}
	WB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+76)) = dt
	hA = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < hA {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = hA + 1
	if hA == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = hA
	if hA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
aM:
	mL = 0
	vE = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[1])))
	WD = *(*int32)(unsafe.Add(a, uint32(vE)+uint32(_consts[127])))
	WE = m.Env.PyDict_SetItem(m, WC, WD, du)
	a = m.M
	if !(mL <= WE) {
		pN = 161
		pO = du
		pP = mL
		goto ak
	}
	vF = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < vF {
		goto dw
	}
	vG = vF + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = vG
	if vG != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
dw:
	WF = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = WF
	vH = 1
	aX = m.Env.PyTuple_FromArray(m, b+48, vH)
	a = m.M
	if aX == 0 {
		e = 171
		d = b
		f = vH
		goto a
	}
	vI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < vI {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = vI + 1
ig:
	mM = 171
	s = Fn532(m, aX)
	a = m.M
	if s == 0 {
		vJ = 0
		O5 = mM
		O6 = aX
		O7 = mL
		O8 = vJ
		O9 = vJ
		Pa = aX
		goto b5
	}
	vK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < vK {
		goto dx
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = vL
	if vL != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
dx:
	t = Fn536(m, 0, s)
	a = m.M
	if t != 0 {
		goto id
	}
	vM = mM
	vN = aX
	vO = 0
	vP = s
	goto ic
ie:
	if s == aX {
		goto ih
	}
	vS = 0
	WH = m.G1
	WI = m.Env.PyDict_SetItemString(m, c, WH+84701, aX)
	a = m.M
	if !(vS <= WI) {
		cK = 171
		cL = aX
		cM = vS
		goto q
	}
ih:
	vT = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < vT {
		goto dy
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = vU
	if vU != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
dy:
	mN = 0
	r = m.Env.PyList_New(m, mN)
	a = m.M
	if r == 0 {
		mO = 0
		lv = 171
		lw = c
		lx = mN
		ly = mO
		lz = s
		lA = mO
		lB = mO
		lC = t
		goto Z
	}
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca != 0 {
		goto ii
	}
	wB = 171
	wC = mN
ij:
	OZ = wB
	O0 = wC
	O1 = 0
	goto cK
ik:
	XK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	XL = m.G11
	XM = m.G1
	wD = *(*int32)(unsafe.Add(a, uint32(XM)+uint32(_consts[129])))
	if XK != XL {
		goto il
	}
	XN = m.Env.PyDict_SetItem(m, c, wD, ev)
	a = m.M
	wE = XN
im:
	if 0 <= wE {
		goto in
	}
	kl = 0
	h = wA
	i = ev
	j = r
	g = c
	k = kl
	l = kl
	n = s
	o = kl
	p = kl
	q = t
	goto b
ii:
	vV = 0
	vW = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[130])))
	WK = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[131])))
	WL = m.Env.PyDict_SetItem(m, ca, WJ, WK)
	a = m.M
	if WL < vV {
		ha = vV
		goto E
	}
	vX = 0
	vY = m.G1
	WM = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[132])))
	WN = *(*int32)(unsafe.Add(a, uint32(vY)+uint32(_consts[77])))
	WO = m.Env.PyDict_SetItem(m, ca, WM, WN)
	a = m.M
	if WO < vX {
		ha = vX
		goto E
	}
	vZ = 0
	v0 = m.G1
	WP = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[133])))
	WQ = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[77])))
	WR = m.Env.PyDict_SetItem(m, ca, WP, WQ)
	a = m.M
	if WR < vZ {
		ha = vZ
		goto E
	}
	v1 = 0
	v2 = m.G1
	WS = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[134])))
	WT = *(*int32)(unsafe.Add(a, uint32(v2)+uint32(_consts[77])))
	WU = m.Env.PyDict_SetItem(m, ca, WS, WT)
	a = m.M
	if WU < v1 {
		ha = v1
		goto E
	}
	v3 = 0
	v4 = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[129])))
	WW = *(*int32)(unsafe.Add(a, uint32(v4)+uint32(_consts[135])))
	WX = m.Env.PyDict_SetItem(m, ca, WV, WW)
	a = m.M
	if WX < v3 {
		ha = v3
		goto E
	}
	WY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	WZ = m.G11
	W0 = m.G1
	v5 = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[71])))
	if WY != WZ {
		goto io
	}
	W1 = m.Env.PyDict_SetItem(m, c, v5, ca)
	a = m.M
	v6 = W1
ip:
	v7 = 0
	if v6 < v7 {
		ha = v7
		goto E
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < v8 {
		goto dz
	}
	v9 = v8 + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = v9
	if v9 != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
dz:
	W3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W4 = m.G11
	W5 = m.G1
	wa = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[136])))
	if W3 != W4 {
		goto iq
	}
	W6 = m.G9
	W7 = m.Env.PyDict_SetItem(m, c, wa, W6)
	a = m.M
	wb = W7
ir:
	wc = 0
	if wc <= wb {
		goto is
	}
	cK = 172
	cL = r
	cM = wc
	goto q
io:
	W2 = m.Env.PyObject_SetItem(m, c, v5, ca)
	a = m.M
	v6 = W2
	goto ip
iq:
	W8 = m.G9
	W9 = m.Env.PyObject_SetItem(m, c, wa, W8)
	a = m.M
	wb = W9
	goto ir
is:
	Xa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Xb = m.G11
	wd = m.G1
	we = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[7])))
	wf = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[137])))
	if Xa != Xb {
		goto it
	}
	Xc = m.Env.PyDict_SetItem(m, c, wf, we)
	a = m.M
	wg = Xc
iu:
	wh = 0
	if wh <= wg {
		goto iv
	}
	cK = 173
	cL = r
	cM = wh
	goto q
it:
	Xd = m.Env.PyObject_SetItem(m, c, wf, we)
	a = m.M
	wg = Xd
	goto iu
iv:
	Xe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Xf = m.G11
	wi = m.G1
	wj = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[11])))
	wk = *(*int32)(unsafe.Add(a, uint32(wi)+uint32(_consts[138])))
	if Xe != Xf {
		goto iw
	}
	Xg = m.Env.PyDict_SetItem(m, c, wk, wj)
	a = m.M
	wl = Xg
ix:
	wm = 0
	if wm <= wl {
		goto iy
	}
	cK = 174
	cL = r
	cM = wm
	goto q
iw:
	Xh = m.Env.PyObject_SetItem(m, c, wk, wj)
	a = m.M
	wl = Xh
	goto ix
iy:
	Xi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Xj = m.G11
	Xk = m.G1
	wn = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[130])))
	if Xi != Xj {
		goto iz
	}
	Xl = m.G5
	Xm = m.Env.PyDict_SetItem(m, c, wn, Xl)
	a = m.M
	wo = Xm
iA:
	wp = 0
	if wp <= wo {
		goto iB
	}
	cK = 175
	cL = r
	cM = wp
	goto q
iz:
	Xn = m.G5
	Xo = m.Env.PyObject_SetItem(m, c, wn, Xn)
	a = m.M
	wo = Xo
	goto iA
iB:
	Xp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Xq = m.G11
	Xr = m.G1
	wq = *(*int32)(unsafe.Add(a, uint32(Xr)+uint32(_consts[132])))
	if Xp != Xq {
		goto iC
	}
	Xs = m.G10
	Xt = m.Env.PyDict_SetItem(m, c, wq, Xs)
	a = m.M
	wr = Xt
iD:
	ws = 0
	if ws <= wr {
		goto iE
	}
	cK = 176
	cL = r
	cM = ws
	goto q
iC:
	Xu = m.G10
	Xv = m.Env.PyObject_SetItem(m, c, wq, Xu)
	a = m.M
	wr = Xv
	goto iD
iE:
	Xw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Xx = m.G11
	Xy = m.G1
	wt = *(*int32)(unsafe.Add(a, uint32(Xy)+uint32(_consts[133])))
	if Xw != Xx {
		goto iF
	}
	Xz = m.G10
	XA = m.Env.PyDict_SetItem(m, c, wt, Xz)
	a = m.M
	wu = XA
iG:
	wv = 0
	if wv <= wu {
		goto iH
	}
	cK = 177
	cL = r
	cM = wv
	goto q
iF:
	XB = m.G10
	XC = m.Env.PyObject_SetItem(m, c, wt, XB)
	a = m.M
	wu = XC
	goto iG
iH:
	XD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	XE = m.G11
	XF = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[134])))
	if XD != XE {
		goto iI
	}
	XG = m.G9
	XH = m.Env.PyDict_SetItem(m, c, ww, XG)
	a = m.M
	wx = XH
iJ:
	wy = 0
	if wy <= wx {
		goto iK
	}
	cK = 178
	cL = r
	cM = wy
	goto q
iI:
	XI = m.G9
	XJ = m.Env.PyObject_SetItem(m, c, ww, XI)
	a = m.M
	wx = XJ
	goto iJ
iK:
	wz = 0
	wA = 179
	ev = m.Env.PySet_New(m, wz)
	a = m.M
	if ev != 0 {
		goto ik
	}
	wB = wA
	wC = wz
	goto ij
il:
	XO = m.Env.PyObject_SetItem(m, c, wD, ev)
	a = m.M
	wE = XO
	goto im
in:
	wF = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < wF {
		goto dA
	}
	wG = wF + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = wG
	if wG != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
dA:
	XP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	XQ = m.G11
	wH = m.G1
	wI = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[139])))
	wJ = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[140])))
	if XP != XQ {
		goto iL
	}
	XR = m.Env.PyDict_SetItem(m, c, wJ, wI)
	a = m.M
	wK = XR
iM:
	km = 0
	if km <= wK {
		goto iN
	}
	cK = 181
	cL = r
	cM = km
	goto q
iL:
	XS = m.Env.PyObject_SetItem(m, c, wJ, wI)
	a = m.M
	wK = XS
	goto iM
iN:
	hB = 183
	XT = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[36])))
	ew = Fn530(m, XU)
	a = m.M
	if ew == 0 {
		pF = hB
		pG = r
		pH = c
		pI = km
		pJ = s
		pK = t
		goto al
	}
	cP = m.Env.PyDict_New(m)
	a = m.M
	if cP == 0 {
		aj = hB
		ak = r
		al = c
		am = km
		an = s
		ao = ew
		ap = 0
		aq = t
		goto f
	}
	wL = 0
	wM = m.G1
	XV = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[141])))
	XW = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[62])))
	XX = m.Env.PyDict_SetItem(m, cP, XV, XW)
	a = m.M
	if XX < wL {
		pE = wL
		goto am
	}
	mP = 0
	wN = m.G1
	XY = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[117])))
	XZ = *(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[142])))
	X0 = m.Env.PyDict_SetItem(m, cP, XY, XZ)
	a = m.M
	if X0 < mP {
		pE = mP
		goto am
	}
	hC = m.G1
	X1 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[143])))
	X2 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[58])))
	X3 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[1])))
	X4 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[144])))
	ex = Fn538(m, hC+680936, 1, X1, X2, X3, X4)
	a = m.M
	if ex == 0 {
		pE = mP
		goto am
	}
	X5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ex)+76)) = cP
	hD = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < hD {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hD + 1
	if hD == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = hD
	if hD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aN:
	wO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = wO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ex
	gF = Fn539(m, ew, b+52, -2147483647, wO)
	a = m.M
	wP = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < wP {
		goto dB
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = wQ
	if wQ != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
dB:
	wR = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < wR {
		goto dC
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = wS
	if wS != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
dC:
	if gF == 0 {
		g9 = hB
		goto F
	}
	X6 = m.G1
	X7 = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[145])))
	X8 = Fn540(m, c, X7, gF)
	a = m.M
	if !(0 <= X8) {
		kn = 0
		h = hB
		i = gF
		j = r
		g = c
		k = kn
		l = kn
		n = s
		o = kn
		p = kn
		q = t
		goto b
	}
	wT = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < wT {
		goto dD
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = wU
	if wU != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
dD:
	bP = 187
	W = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if W == 0 {
		g9 = bP
		goto F
	}
	wV = 0
	X9 = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[61])))
	Yb = m.G5
	Yc = m.Env.PyDict_SetItem(m, W, Ya, Yb)
	a = m.M
	if Yc < wV {
		ct = bP
		cu = W
		cv = wV
		goto o
	}
	wW = 0
	Yd = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[63])))
	Yf = m.G5
	Yg = m.Env.PyDict_SetItem(m, W, Ye, Yf)
	a = m.M
	if Yg < wW {
		ct = bP
		cu = W
		cv = wW
		goto o
	}
	wX = 0
	Yh = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(Yh)+uint32(_consts[73])))
	Yj = m.G5
	Yk = m.Env.PyDict_SetItem(m, W, Yi, Yj)
	a = m.M
	if Yk < wX {
		ct = bP
		cu = W
		cv = wX
		goto o
	}
	wY = 0
	Yl = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(Yl)+uint32(_consts[74])))
	Yn = m.G5
	Yo = m.Env.PyDict_SetItem(m, W, Ym, Yn)
	a = m.M
	if Yo < wY {
		ct = bP
		cu = W
		cv = wY
		goto o
	}
	wZ = 0
	w0 = m.G1
	Yp = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[75])))
	Yq = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[66])))
	Yr = m.Env.PyDict_SetItem(m, W, Yp, Yq)
	a = m.M
	if Yr < wZ {
		ct = bP
		cu = W
		cv = wZ
		goto o
	}
	w1 = 0
	Ys = m.G1
	Yt = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[67])))
	Yu = m.G5
	Yv = m.Env.PyDict_SetItem(m, W, Yt, Yu)
	a = m.M
	if Yv < w1 {
		ct = bP
		cu = W
		cv = w1
		goto o
	}
	w2 = 0
	Yw = m.G1
	Yx = *(*int32)(unsafe.Add(a, uint32(Yw)+uint32(_consts[68])))
	Yy = m.G5
	Yz = m.Env.PyDict_SetItem(m, W, Yx, Yy)
	a = m.M
	if Yz < w2 {
		ct = bP
		cu = W
		cv = w2
		goto o
	}
	w3 = 0
	YA = m.G1
	YB = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[69])))
	YC = m.G5
	YD = m.Env.PyDict_SetItem(m, W, YB, YC)
	a = m.M
	if YD < w3 {
		ct = bP
		cu = W
		cv = w3
		goto o
	}
	mQ = 0
	YE = m.G1
	YF = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[70])))
	YG = m.G5
	YH = m.Env.PyDict_SetItem(m, W, YF, YG)
	a = m.M
	if YH < mQ {
		ct = bP
		cu = W
		cv = mQ
		goto o
	}
	aD = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if aD == 0 {
		ct = bP
		cu = W
		cv = mQ
		goto o
	}
	w4 = 0
	w5 = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[141])))
	YJ = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[60])))
	YK = m.Env.PyDict_SetItem(m, aD, YI, YJ)
	a = m.M
	if YK < w4 {
		bX = w4
		goto m
	}
	w6 = 0
	w7 = m.G1
	YL = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[59])))
	YM = *(*int32)(unsafe.Add(a, uint32(w7)+uint32(_consts[60])))
	YN = m.Env.PyDict_SetItem(m, aD, YL, YM)
	a = m.M
	if YN < w6 {
		bX = w6
		goto m
	}
	w8 = 0
	w9 = m.G1
	YO = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[61])))
	YP = *(*int32)(unsafe.Add(a, uint32(w9)+uint32(_consts[62])))
	YQ = m.Env.PyDict_SetItem(m, aD, YO, YP)
	a = m.M
	if YQ < w8 {
		bX = w8
		goto m
	}
	xa = 0
	xb = m.G1
	YR = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[63])))
	YS = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[62])))
	YT = m.Env.PyDict_SetItem(m, aD, YR, YS)
	a = m.M
	if YT < xa {
		bX = xa
		goto m
	}
	xc = 0
	xd = m.G1
	YU = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[73])))
	YV = *(*int32)(unsafe.Add(a, uint32(xd)+uint32(_consts[62])))
	YW = m.Env.PyDict_SetItem(m, aD, YU, YV)
	a = m.M
	if YW < xc {
		bX = xc
		goto m
	}
	xe = 0
	xf = m.G1
	YX = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[74])))
	YY = *(*int32)(unsafe.Add(a, uint32(xf)+uint32(_consts[62])))
	YZ = m.Env.PyDict_SetItem(m, aD, YX, YY)
	a = m.M
	if YZ < xe {
		bX = xe
		goto m
	}
	xg = 0
	xh = m.G1
	Y0 = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[75])))
	Y1 = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[60])))
	Y2 = m.Env.PyDict_SetItem(m, aD, Y0, Y1)
	a = m.M
	if Y2 < xg {
		bX = xg
		goto m
	}
	xi = 0
	xj = m.G1
	Y3 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[67])))
	Y4 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[62])))
	Y5 = m.Env.PyDict_SetItem(m, aD, Y3, Y4)
	a = m.M
	if Y5 < xi {
		bX = xi
		goto m
	}
	xk = 0
	xl = m.G1
	Y6 = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[68])))
	Y7 = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[62])))
	Y8 = m.Env.PyDict_SetItem(m, aD, Y6, Y7)
	a = m.M
	if Y8 < xk {
		bX = xk
		goto m
	}
	xm = 0
	xn = m.G1
	Y9 = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[69])))
	Za = *(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[62])))
	Zb = m.Env.PyDict_SetItem(m, aD, Y9, Za)
	a = m.M
	if Zb < xm {
		bX = xm
		goto m
	}
	xo = 0
	xp = m.G1
	Zc = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[70])))
	Zd = *(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[62])))
	Ze = m.Env.PyDict_SetItem(m, aD, Zc, Zd)
	a = m.M
	if Ze < xo {
		bX = xo
		goto m
	}
	xq = 0
	xr = m.G1
	Zf = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[117])))
	Zg = *(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[146])))
	Zh = m.Env.PyDict_SetItem(m, aD, Zf, Zg)
	a = m.M
	if Zh < xq {
		bX = xq
		goto m
	}
	mR = 0
	hE = m.G1
	Zi = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[147])))
	Zj = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[58])))
	Zk = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[1])))
	Zl = *(*int32)(unsafe.Add(a, uint32(hE)+uint32(_consts[148])))
	cB = Fn538(m, hE+680952, mR, Zi, Zj, Zk, Zl)
	a = m.M
	if cB == mR {
		bX = mR
		goto m
	}
	Zm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+68)) = W
	xs = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < xs {
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = xs + 1
iO:
	*(*int32)(unsafe.Add(a, uint32(cB)+76)) = aD
	xt = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < xt {
		goto iP
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = xt + 1
iP:
	xu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < xu {
		goto dE
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = xv
	if xv != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dE:
	xw = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < xw {
		goto dF
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = xx
	if xx != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
dF:
	Zn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Zo = m.G11
	Zp = m.G1
	xy = *(*int32)(unsafe.Add(a, uint32(Zp)+uint32(_consts[149])))
	if Zn != Zo {
		goto iQ
	}
	Zq = m.Env.PyDict_SetItem(m, c, xy, cB)
	a = m.M
	xz = Zq
iR:
	xA = 0
	if xA <= xz {
		goto iS
	}
	mS = 0
	h = bP
	i = xA
	j = r
	g = c
	k = mS
	l = cB
	n = s
	o = mS
	p = mS
	q = t
	goto b
iQ:
	Zr = m.Env.PyObject_SetItem(m, c, xy, cB)
	a = m.M
	xz = Zr
	goto iR
iS:
	xB = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < xB {
		goto dG
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = xC
	if xC != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
dG:
	hF = 214
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		g9 = hF
		goto F
	}
	xD = 0
	Zs = m.G1
	Zt = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[61])))
	Zu = m.G5
	Zv = m.Env.PyDict_SetItem(m, bE, Zt, Zu)
	a = m.M
	if Zv < xD {
		fI = xD
		goto x
	}
	xE = 0
	Zw = m.G1
	Zx = *(*int32)(unsafe.Add(a, uint32(Zw)+uint32(_consts[63])))
	Zy = m.G5
	Zz = m.Env.PyDict_SetItem(m, bE, Zx, Zy)
	a = m.M
	if Zz < xE {
		fI = xE
		goto x
	}
	xF = 0
	ZA = m.G1
	ZB = *(*int32)(unsafe.Add(a, uint32(ZA)+uint32(_consts[67])))
	ZC = m.G5
	ZD = m.Env.PyDict_SetItem(m, bE, ZB, ZC)
	a = m.M
	if ZD < xF {
		fI = xF
		goto x
	}
	xG = 0
	ZE = m.G1
	ZF = *(*int32)(unsafe.Add(a, uint32(ZE)+uint32(_consts[68])))
	ZG = m.G5
	ZH = m.Env.PyDict_SetItem(m, bE, ZF, ZG)
	a = m.M
	if ZH < xG {
		fI = xG
		goto x
	}
	xH = 0
	ZI = m.G1
	ZJ = *(*int32)(unsafe.Add(a, uint32(ZI)+uint32(_consts[69])))
	ZK = m.G5
	ZL = m.Env.PyDict_SetItem(m, bE, ZJ, ZK)
	a = m.M
	if ZL < xH {
		fI = xH
		goto x
	}
	mT = 0
	ZM = m.G1
	ZN = *(*int32)(unsafe.Add(a, uint32(ZM)+uint32(_consts[70])))
	ZO = m.G5
	ZP = m.Env.PyDict_SetItem(m, bE, ZN, ZO)
	a = m.M
	if ZP < mT {
		fI = mT
		goto x
	}
	aP = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if aP == 0 {
		fI = mT
		goto x
	}
	xI = 0
	xJ = m.G1
	ZQ = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[59])))
	ZR = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[60])))
	ZS = m.Env.PyDict_SetItem(m, aP, ZQ, ZR)
	a = m.M
	if ZS < xI {
		cs = xI
		goto p
	}
	xK = 0
	xL = m.G1
	ZT = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[61])))
	ZU = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[62])))
	ZV = m.Env.PyDict_SetItem(m, aP, ZT, ZU)
	a = m.M
	if ZV < xK {
		cs = xK
		goto p
	}
	xM = 0
	xN = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[63])))
	ZX = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[62])))
	ZY = m.Env.PyDict_SetItem(m, aP, ZW, ZX)
	a = m.M
	if ZY < xM {
		cs = xM
		goto p
	}
	xO = 0
	xP = m.G1
	ZZ = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[73])))
	Z0 = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[60])))
	Z1 = m.Env.PyDict_SetItem(m, aP, ZZ, Z0)
	a = m.M
	if Z1 < xO {
		cs = xO
		goto p
	}
	xQ = 0
	xR = m.G1
	Z2 = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[67])))
	Z3 = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[62])))
	Z4 = m.Env.PyDict_SetItem(m, aP, Z2, Z3)
	a = m.M
	if Z4 < xQ {
		cs = xQ
		goto p
	}
	xS = 0
	xT = m.G1
	Z5 = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[68])))
	Z6 = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[62])))
	Z7 = m.Env.PyDict_SetItem(m, aP, Z5, Z6)
	a = m.M
	if Z7 < xS {
		cs = xS
		goto p
	}
	xU = 0
	xV = m.G1
	Z8 = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[69])))
	Z9 = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[62])))
	aaa = m.Env.PyDict_SetItem(m, aP, Z8, Z9)
	a = m.M
	if aaa < xU {
		cs = xU
		goto p
	}
	xW = 0
	xX = m.G1
	aab = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[70])))
	aac = *(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[62])))
	aad = m.Env.PyDict_SetItem(m, aP, aab, aac)
	a = m.M
	if aad < xW {
		cs = xW
		goto p
	}
	xY = 0
	xZ = m.G1
	aae = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[150])))
	aaf = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[60])))
	aag = m.Env.PyDict_SetItem(m, aP, aae, aaf)
	a = m.M
	if aag < xY {
		cs = xY
		goto p
	}
	mU = 0
	x0 = m.G1
	aah = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[117])))
	aai = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[60])))
	aaj = m.Env.PyDict_SetItem(m, aP, aah, aai)
	a = m.M
	if aaj < mU {
		cs = mU
		goto p
	}
	hG = m.G1
	aak = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[151])))
	aal = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[58])))
	aam = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[1])))
	aan = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[152])))
	cQ = Fn538(m, hG+680968, 2, aak, aal, aam, aan)
	a = m.M
	if cQ == 0 {
		cs = mU
		goto p
	}
	aao = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+68)) = bE
	x1 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < x1 {
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = x1 + 1
iT:
	*(*int32)(unsafe.Add(a, uint32(cQ)+76)) = aP
	x2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < x2 {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = x2 + 1
iU:
	x3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < x3 {
		goto dH
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = x4
	if x4 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
dH:
	x5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < x5 {
		goto dI
	}
	x6 = x5 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = x6
	if x6 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
dI:
	ey = Fn541(m, cQ)
	a = m.M
	if ey == 0 {
		pC = hF
		pD = cQ
		goto an
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < x7 {
		goto dJ
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = x8
	if x8 != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dJ:
	aap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aaq = m.G11
	aar = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(aar)+uint32(_consts[153])))
	if aap != aaq {
		goto iV
	}
	aas = m.Env.PyDict_SetItem(m, c, x9, ey)
	a = m.M
	ya = aas
iW:
	yb = 0
	if yb <= ya {
		goto iX
	}
	mV = 0
	h = hF
	i = yb
	j = r
	g = c
	k = mV
	l = mV
	n = s
	o = ey
	p = mV
	q = t
	goto b
iV:
	aat = m.Env.PyObject_SetItem(m, c, x9, ey)
	a = m.M
	ya = aat
	goto iW
iX:
	yc = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < yc {
		goto dK
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = yd
	if yd != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
dK:
	ko = 258
	cR = m.Env.PyDict_New(m)
	a = m.M
	if cR == 0 {
		g9 = ko
		goto F
	}
	ye = 0
	yf = m.G1
	aau = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[154])))
	aav = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[155])))
	aaw = m.Env.PyDict_SetItem(m, cR, aau, aav)
	a = m.M
	if aaw < ye {
		pA = ye
		goto ao
	}
	mW = 0
	yg = m.G1
	aax = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[117])))
	aay = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[146])))
	aaz = m.Env.PyDict_SetItem(m, cR, aax, aay)
	a = m.M
	if aaz < mW {
		pA = mW
		goto ao
	}
	hH = m.G1
	aaA = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[156])))
	aaB = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[58])))
	aaC = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[1])))
	aaD = *(*int32)(unsafe.Add(a, uint32(hH)+uint32(_consts[157])))
	dv = Fn538(m, hH+680984, 2, aaA, aaB, aaC, aaD)
	a = m.M
	if dv == 0 {
		pA = mW
		goto ao
	}
	aaE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dv)+76)) = cR
	hI = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < hI {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hI + 1
	if hI == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = hI
	if hI != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
aO:
	ez = Fn541(m, dv)
	a = m.M
	if ez == 0 {
		pC = ko
		pD = dv
		goto an
	}
	yh = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < yh {
		goto dL
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = yi
	if yi != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
dL:
	aaF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aaG = m.G11
	aaH = m.G1
	yj = *(*int32)(unsafe.Add(a, uint32(aaH)+uint32(_consts[158])))
	if aaF != aaG {
		goto iY
	}
	aaI = m.Env.PyDict_SetItem(m, c, yj, ez)
	a = m.M
	yk = aaI
iZ:
	if 0 <= yk {
		goto i0
	}
	yl = 0
	aj = ko
	ak = r
	al = c
	am = yl
	an = s
	ao = ez
	ap = yl
	aq = t
	goto f
iY:
	aaJ = m.Env.PyObject_SetItem(m, c, yj, ez)
	a = m.M
	yk = aaJ
	goto iZ
i0:
	ym = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < ym {
		goto dM
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = yn
	if yn != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
dM:
	kp = 262
	dw = m.Env.PyDict_New(m)
	a = m.M
	if dw == 0 {
		g9 = kp
		goto F
	}
	yo = 0
	yp = m.G1
	aaK = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[117])))
	aaL = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[159])))
	aaM = m.Env.PyDict_SetItem(m, dw, aaK, aaL)
	a = m.M
	if aaM < yo {
		goto cL
	}
	hJ = m.G1
	aaN = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[160])))
	aaO = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[58])))
	aaP = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[1])))
	aaQ = *(*int32)(unsafe.Add(a, uint32(hJ)+uint32(_consts[161])))
	dx = Fn538(m, hJ+681000, 2, aaN, aaO, aaP, aaQ)
	a = m.M
	if dx == 0 {
		goto cL
	}
	aaR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dx)+76)) = dw
	hK = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < hK {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hK + 1
	if hK == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = hK
	if hK != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
aP:
	eA = Fn541(m, dx)
	a = m.M
	if eA == 0 {
		pC = kp
		pD = dx
		goto an
	}
	yq = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < yq {
		goto dN
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = yr
	if yr != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
dN:
	aaS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aaT = m.G11
	aaU = m.G1
	ys = *(*int32)(unsafe.Add(a, uint32(aaU)+uint32(_consts[162])))
	if aaS != aaT {
		goto i1
	}
	aaV = m.Env.PyDict_SetItem(m, c, ys, eA)
	a = m.M
	yt = aaV
i2:
	if 0 <= yt {
		goto i3
	}
	yu = 0
	aj = kp
	ak = r
	al = c
	am = yu
	an = s
	ao = eA
	ap = yu
	aq = t
	goto f
i1:
	aaW = m.Env.PyObject_SetItem(m, c, ys, eA)
	a = m.M
	yt = aaW
	goto i2
i3:
	yv = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < yv {
		goto dO
	}
	yw = yv + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = yw
	if yw != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
dO:
	gG = 266
	bQ = m.Env.PyDict_New(m)
	a = m.M
	if bQ == 0 {
		g9 = gG
		goto F
	}
	yx = 0
	yy = m.G1
	aaX = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[163])))
	aaY = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[25])))
	aaZ = m.Env.PyDict_SetItem(m, bQ, aaX, aaY)
	a = m.M
	if !(yx <= aaZ) {
		mX = 0
		h = gG
		i = mX
		j = r
		g = c
		k = yx
		l = mX
		n = s
		o = bQ
		p = mX
		q = t
		goto b
	}
	yz = 0
	yA = m.G1
	aa0 = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[164])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[165])))
	aa2 = m.Env.PyDict_SetItem(m, bQ, aa0, aa1)
	a = m.M
	if aa2 < yz {
		OS = yz
		goto cM
	}
	yB = 0
	yC = m.G1
	aa3 = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[166])))
	aa4 = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[167])))
	aa5 = m.Env.PyDict_SetItem(m, bQ, aa3, aa4)
	a = m.M
	if aa5 < yB {
		OS = yB
		goto cM
	}
	yD = m.G1
	aa6 = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[117])))
	aa7 = *(*int32)(unsafe.Add(a, uint32(yD)+uint32(_consts[168])))
	aa8 = m.Env.PyDict_SetItem(m, bQ, aa6, aa7)
	a = m.M
	if aa8 < 0 {
		goto cN
	}
	hL = m.G1
	aa9 = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[169])))
	aba = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[58])))
	abb = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[1])))
	abc = *(*int32)(unsafe.Add(a, uint32(hL)+uint32(_consts[170])))
	dy = Fn538(m, hL+681016, 2, aa9, aba, abb, abc)
	a = m.M
	if dy == 0 {
		goto cN
	}
	abd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+76)) = bQ
	hM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < hM {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hM + 1
	if hM == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = hM
	if hM != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aQ:
	eB = Fn541(m, dy)
	a = m.M
	if eB == 0 {
		pw = gG
		px = dy
		goto ap
	}
	yE = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < yE {
		goto dP
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = yF
	if yF != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
dP:
	abe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abf = m.G11
	abg = m.G1
	yG = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[171])))
	if abe != abf {
		goto i4
	}
	abh = m.Env.PyDict_SetItem(m, c, yG, eB)
	a = m.M
	yH = abh
i5:
	if 0 <= yH {
		goto i6
	}
	yI = 0
	aj = gG
	ak = r
	al = c
	am = yI
	an = s
	ao = eB
	ap = yI
	aq = t
	goto f
i4:
	abi = m.Env.PyObject_SetItem(m, c, yG, eB)
	a = m.M
	yH = abi
	goto i5
i6:
	yJ = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < yJ {
		goto dQ
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = yK
	if yK != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
dQ:
	hN = 288
	cb = m.Env.PyDict_New(m)
	a = m.M
	if cb == 0 {
		d1 = hN
		goto u
	}
	yL = 0
	yM = m.G1
	abj = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[172])))
	abk = *(*int32)(unsafe.Add(a, uint32(yM)+uint32(_consts[173])))
	abl = m.Env.PyDict_SetItem(m, cb, abj, abk)
	a = m.M
	if abl < yL {
		pu = yL
		goto aq
	}
	yN = 0
	yO = m.G1
	abm = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[141])))
	abn = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[60])))
	abo = m.Env.PyDict_SetItem(m, cb, abm, abn)
	a = m.M
	if abo < yN {
		pu = yN
		goto aq
	}
	yP = 0
	yQ = m.G1
	abp = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[174])))
	abq = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[175])))
	abr = m.Env.PyDict_SetItem(m, cb, abp, abq)
	a = m.M
	if abr < yP {
		pu = yP
		goto aq
	}
	yR = m.G1
	abs = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[117])))
	abt = *(*int32)(unsafe.Add(a, uint32(yR)+uint32(_consts[168])))
	abu = m.Env.PyDict_SetItem(m, cb, abs, abt)
	a = m.M
	if abu < 0 {
		goto cO
	}
	hO = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[176])))
	abw = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[58])))
	abx = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[1])))
	aby = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[177])))
	dz = Fn538(m, hO+681032, 2, abv, abw, abx, aby)
	a = m.M
	if dz == 0 {
		goto cO
	}
	abz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+76)) = cb
	hP = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < hP {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hP + 1
	if hP == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = hP
	if hP != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aR:
	eC = Fn541(m, dz)
	a = m.M
	if eC == 0 {
		pw = hN
		px = dz
		goto ap
	}
	yS = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < yS {
		goto dR
	}
	yT = yS + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = yT
	if yT != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
dR:
	abA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abB = m.G11
	abC = m.G1
	yU = *(*int32)(unsafe.Add(a, uint32(abC)+uint32(_consts[178])))
	if abA != abB {
		goto i7
	}
	abD = m.Env.PyDict_SetItem(m, c, yU, eC)
	a = m.M
	yV = abD
i8:
	if 0 <= yV {
		goto i9
	}
	yW = 0
	aj = hN
	ak = r
	al = c
	am = yW
	an = s
	ao = eC
	ap = yW
	aq = t
	goto f
i7:
	abE = m.Env.PyObject_SetItem(m, c, yU, eC)
	a = m.M
	yV = abE
	goto i8
i9:
	yX = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < yX {
		goto dS
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = yY
	if yY != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
dS:
	kq = 310
	cS = m.Env.PyDict_New(m)
	a = m.M
	if cS == 0 {
		d1 = kq
		goto u
	}
	yZ = 0
	y0 = m.G1
	abF = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[141])))
	abG = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[60])))
	abH = m.Env.PyDict_SetItem(m, cS, abF, abG)
	a = m.M
	if abH < yZ {
		pt = yZ
		goto ar
	}
	mY = 0
	y1 = m.G1
	abI = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[117])))
	abJ = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[179])))
	abK = m.Env.PyDict_SetItem(m, cS, abI, abJ)
	a = m.M
	if abK < mY {
		pt = mY
		goto ar
	}
	hQ = m.G1
	abL = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[180])))
	abM = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[58])))
	abN = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[1])))
	abO = *(*int32)(unsafe.Add(a, uint32(hQ)+uint32(_consts[181])))
	eD = Fn538(m, hQ+681048, 1, abL, abM, abN, abO)
	a = m.M
	if eD == 0 {
		pt = mY
		goto ar
	}
	abP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eD)+76)) = cS
	hR = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < hR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hR + 1
	if hR == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = hR
	if hR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aS:
	mZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mZ
	abQ = m.G1
	abR = *(*int32)(unsafe.Add(a, uint32(abQ)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eD
	eE = Fn539(m, abR, b+52, -2147483647, mZ)
	a = m.M
	y2 = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < y2 {
		goto dT
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = y3
	if y3 != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
dT:
	if eE == 0 {
		bR = kq
		bS = mZ
		bT = r
		bU = c
		bV = s
		bW = t
		goto n
	}
	abS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	abT = m.G11
	abU = m.G1
	y4 = *(*int32)(unsafe.Add(a, uint32(abU)+uint32(_consts[183])))
	if abS != abT {
		goto ja
	}
	abV = m.Env.PyDict_SetItem(m, c, y4, eE)
	a = m.M
	y5 = abV
jb:
	if 0 <= y5 {
		goto jc
	}
	y6 = 0
	aj = kq
	ak = r
	al = c
	am = y6
	an = s
	ao = eE
	ap = y6
	aq = t
	goto f
ja:
	abW = m.Env.PyObject_SetItem(m, c, y4, eE)
	a = m.M
	y5 = abW
	goto jb
jc:
	y7 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < y7 {
		goto dU
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = y8
	if y8 != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
dU:
	gH = 314
	cd = m.Env.PyDict_New(m)
	a = m.M
	if cd == 0 {
		d1 = gH
		goto u
	}
	y9 = m.G1
	abX = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[67])))
	abY = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[62])))
	abZ = m.Env.PyDict_SetItem(m, cd, abX, abY)
	a = m.M
	if abZ < 0 {
		bR = gH
		bS = cd
		bT = r
		bU = c
		bV = s
		bW = t
		goto n
	}
	za = m.G1
	ab0 = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[117])))
	ab1 = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[146])))
	ab2 = m.Env.PyDict_SetItem(m, cd, ab0, ab1)
	a = m.M
	if ab2 < 0 {
		bR = gH
		bS = cd
		bT = r
		bU = c
		bV = s
		bW = t
		goto n
	}
	hS = m.G1
	ab3 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[184])))
	ab4 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[58])))
	ab5 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[1])))
	ab6 = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[185])))
	eF = Fn538(m, hS+681064, 1, ab3, ab4, ab5, ab6)
	a = m.M
	if eF == 0 {
		bR = gH
		bS = cd
		bT = r
		bU = c
		bV = s
		bW = t
		goto n
	}
	ab7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eF)+76)) = cd
	hT = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hT {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = hT + 1
	if hT == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = hT
	if hT != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aT:
	m0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m0
	ab8 = m.G1
	ab9 = *(*int32)(unsafe.Add(a, uint32(ab8)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eF
	eG = Fn539(m, ab9, b+52, -2147483647, m0)
	a = m.M
	zb = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < zb {
		goto dV
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = zc
	if zc != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
dV:
	if eG == 0 {
		bR = gH
		bS = m0
		bT = r
		bU = c
		bV = s
		bW = t
		goto n
	}
	aca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	acb = m.G11
	acc = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(acc)+uint32(_consts[186])))
	if aca != acb {
		goto jd
	}
	acd = m.Env.PyDict_SetItem(m, c, zd, eG)
	a = m.M
	ze = acd
je:
	if 0 <= ze {
		goto jf
	}
	zf = 0
	aj = gH
	ak = r
	al = c
	am = zf
	an = s
	ao = eG
	ap = zf
	aq = t
	goto f
jd:
	ace = m.Env.PyObject_SetItem(m, c, zd, eG)
	a = m.M
	ze = ace
	goto je
jf:
	zg = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < zg {
		goto dW
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = zh
	if zh != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
dW:
	kr = 319
	cC = m.Env.PyDict_New(m)
	a = m.M
	if cC == 0 {
		d1 = kr
		goto u
	}
	zi = 0
	zj = m.G1
	acf = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[174])))
	acg = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[175])))
	ach = m.Env.PyDict_SetItem(m, cC, acf, acg)
	a = m.M
	if ach < zi {
		lc = zi
		goto T
	}
	zk = 0
	zl = m.G1
	aci = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[187])))
	acj = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[77])))
	ack = m.Env.PyDict_SetItem(m, cC, aci, acj)
	a = m.M
	if ack < zk {
		lc = zk
		goto T
	}
	m1 = 0
	zm = m.G1
	acl = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[117])))
	acm = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[175])))
	acn = m.Env.PyDict_SetItem(m, cC, acl, acm)
	a = m.M
	if acn < m1 {
		lc = m1
		goto T
	}
	hU = m.G1
	aco = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[188])))
	acp = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[58])))
	acq = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[1])))
	acr = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[189])))
	cT = Fn538(m, hU+681080, 2, aco, acp, acq, acr)
	a = m.M
	if cT == 0 {
		lc = m1
		goto T
	}
	acs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	act = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(cT)+64)) = m2
	zn = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < zn {
		goto jg
	}
	*(*int32)(unsafe.Add(a, uint32(m2))) = zn + 1
jg:
	*(*int32)(unsafe.Add(a, uint32(cT)+76)) = cC
	hV = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < hV {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = hV + 1
	if hV == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = hV
	if hV != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aU:
	eH = Fn541(m, cT)
	a = m.M
	if eH == 0 {
		ld = kr
		le = r
		lf = cT
		lg = 0
		goto S
	}
	zo = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < zo {
		goto dX
	}
	zp = zo + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = zp
	if zp != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
dX:
	acu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	acv = m.G11
	acw = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(acw)+uint32(_consts[191])))
	if acu != acv {
		goto jh
	}
	acx = m.Env.PyDict_SetItem(m, c, zq, eH)
	a = m.M
	zr = acx
ji:
	if 0 <= zr {
		goto jj
	}
	zs = 0
	aj = kr
	ak = r
	al = c
	am = zs
	an = s
	ao = eH
	ap = zs
	aq = t
	goto f
jh:
	acy = m.Env.PyObject_SetItem(m, c, zq, eH)
	a = m.M
	zr = acy
	goto ji
jj:
	zt = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < zt {
		goto dY
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = zu
	if zu != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
dY:
	ks = 341
	cU = m.Env.PyDict_New(m)
	a = m.M
	if cU == 0 {
		d1 = ks
		goto u
	}
	zv = 0
	zw = m.G1
	acz = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[174])))
	acA = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[175])))
	acB = m.Env.PyDict_SetItem(m, cU, acz, acA)
	a = m.M
	if acB < zv {
		pq = zv
		goto as
	}
	m3 = 0
	zx = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[117])))
	acD = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[192])))
	acE = m.Env.PyDict_SetItem(m, cU, acC, acD)
	a = m.M
	if acE < m3 {
		pq = m3
		goto as
	}
	hW = m.G1
	acF = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[193])))
	acG = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[58])))
	acH = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[1])))
	acI = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[194])))
	dA = Fn538(m, hW+681096, 2, acF, acG, acH, acI)
	a = m.M
	if dA == 0 {
		pq = m3
		goto as
	}
	acJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+76)) = cU
	hX = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < hX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hX + 1
	if hX == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = hX
	if hX != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
aV:
	eI = Fn541(m, dA)
	a = m.M
	if eI == 0 {
		ld = ks
		le = r
		lf = dA
		lg = 0
		goto S
	}
	zy = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < zy {
		goto dZ
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = zz
	if zz != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
dZ:
	acK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	acL = m.G11
	acM = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(acM)+uint32(_consts[195])))
	if acK != acL {
		goto jk
	}
	acN = m.Env.PyDict_SetItem(m, c, zA, eI)
	a = m.M
	zB = acN
jl:
	if 0 <= zB {
		goto jm
	}
	zC = 0
	aj = ks
	ak = r
	al = c
	am = zC
	an = s
	ao = eI
	ap = zC
	aq = t
	goto f
jk:
	acO = m.Env.PyObject_SetItem(m, c, zA, eI)
	a = m.M
	zB = acO
	goto jl
jm:
	zD = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < zD {
		goto d0
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = zE
	if zE != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
d0:
	kt = 383
	cV = m.Env.PyDict_New(m)
	a = m.M
	if cV == 0 {
		d1 = kt
		goto u
	}
	zF = 0
	zG = m.G1
	acP = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[174])))
	acQ = *(*int32)(unsafe.Add(a, uint32(zG)+uint32(_consts[175])))
	acR = m.Env.PyDict_SetItem(m, cV, acP, acQ)
	a = m.M
	if acR < zF {
		po = zF
		goto at
	}
	m4 = 0
	zH = m.G1
	acS = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[117])))
	acT = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[175])))
	acU = m.Env.PyDict_SetItem(m, cV, acS, acT)
	a = m.M
	if acU < m4 {
		po = m4
		goto at
	}
	hY = m.G1
	acV = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[196])))
	acW = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[58])))
	acX = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[1])))
	acY = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[197])))
	eJ = Fn538(m, hY+681112, 1, acV, acW, acX, acY)
	a = m.M
	if eJ == 0 {
		po = m4
		goto at
	}
	acZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+76)) = cV
	hZ = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < hZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = hZ + 1
	if hZ == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = hZ
	if hZ != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
aW:
	m5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m5
	ac0 = m.G1
	ac1 = *(*int32)(unsafe.Add(a, uint32(ac0)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eJ
	eK = Fn539(m, ac1, b+52, -2147483647, m5)
	a = m.M
	zI = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < zI {
		goto d1
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = zJ
	if zJ != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
d1:
	if eK == 0 {
		bR = kt
		bS = m5
		bT = r
		bU = c
		bV = s
		bW = t
		goto n
	}
	ac2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac3 = m.G11
	ac4 = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(ac4)+uint32(_consts[198])))
	if ac2 != ac3 {
		goto jn
	}
	ac5 = m.Env.PyDict_SetItem(m, c, zK, eK)
	a = m.M
	zL = ac5
jo:
	if 0 <= zL {
		goto jp
	}
	zM = 0
	aj = kt
	ak = r
	al = c
	am = zM
	an = s
	ao = eK
	ap = zM
	aq = t
	goto f
jn:
	ac6 = m.Env.PyObject_SetItem(m, c, zK, eK)
	a = m.M
	zL = ac6
	goto jo
jp:
	zN = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < zN {
		goto d2
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = zO
	if zO != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
d2:
	h0 = 387
	cD = m.Env.PyDict_New(m)
	a = m.M
	if cD == 0 {
		d1 = h0
		goto u
	}
	zP = 0
	zQ = m.G1
	ac7 = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[174])))
	ac8 = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[175])))
	ac9 = m.Env.PyDict_SetItem(m, cD, ac7, ac8)
	a = m.M
	if !(zP <= ac9) {
		m6 = 0
		h = h0
		i = zP
		j = r
		g = c
		k = m6
		l = m6
		n = s
		o = cD
		p = m6
		q = t
		goto b
	}
	zR = m.G1
	ada = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[117])))
	adb = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[175])))
	adc = m.Env.PyDict_SetItem(m, cD, ada, adb)
	a = m.M
	if adc < 0 {
		goto cP
	}
	h1 = m.G1
	add = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[199])))
	ade = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[58])))
	adf = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[1])))
	adg = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[200])))
	dB = Fn538(m, h1+681128, 2, add, ade, adf, adg)
	a = m.M
	if dB == 0 {
		goto cP
	}
	adh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+76)) = cD
	h2 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < h2 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = h2 + 1
	if h2 == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = h2
	if h2 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aX:
	eL = Fn541(m, dB)
	a = m.M
	if eL == 0 {
		pw = h0
		px = dB
		goto ap
	}
	zS = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < zS {
		goto d3
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = zT
	if zT != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
d3:
	adi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	adj = m.G11
	adk = m.G1
	zU = *(*int32)(unsafe.Add(a, uint32(adk)+uint32(_consts[201])))
	if adi != adj {
		goto jq
	}
	adl = m.Env.PyDict_SetItem(m, c, zU, eL)
	a = m.M
	zV = adl
jr:
	if 0 <= zV {
		goto js
	}
	zW = 0
	aj = h0
	ak = r
	al = c
	am = zW
	an = s
	ao = eL
	ap = zW
	aq = t
	goto f
jq:
	adm = m.Env.PyObject_SetItem(m, c, zU, eL)
	a = m.M
	zV = adm
	goto jr
js:
	zX = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < zX {
		goto d4
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = zY
	if zY != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
d4:
	m7 = 394
	dC = m.Env.PyDict_New(m)
	a = m.M
	if dC == 0 {
		d1 = m7
		goto u
	}
	zZ = 0
	z0 = m.G1
	adn = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[117])))
	ado = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[60])))
	adp = m.Env.PyDict_SetItem(m, dC, adn, ado)
	a = m.M
	if adp < zZ {
		OL = zZ
		goto cQ
	}
	m8 = 0
	h3 = m.G1
	adq = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[202])))
	adr = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[58])))
	ads = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[1])))
	adt = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[203])))
	cE = Fn538(m, h3+681144, m8, adq, adr, ads, adt)
	a = m.M
	if cE == m8 {
		OL = m8
		goto cQ
	}
	adu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cE)
	a = m.M
	adv = m.Env.PyList_Append(m, r, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+76)) = dC
	h4 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < h4 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = h4 + 1
	if h4 == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = h4
	if h4 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
aY:
	adw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	adx = m.G11
	ady = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(ady)+uint32(_consts[204])))
	if adw != adx {
		goto jt
	}
	adz = m.Env.PyDict_SetItem(m, c, z1, cE)
	a = m.M
	z2 = adz
ju:
	if 0 <= z2 {
		goto jv
	}
	ku = 0
	h = m7
	i = cE
	j = r
	g = c
	k = ku
	l = ku
	n = s
	o = ku
	p = ku
	q = t
	goto b
jt:
	adA = m.Env.PyObject_SetItem(m, c, z1, cE)
	a = m.M
	z2 = adA
	goto ju
jv:
	z3 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < z3 {
		goto d5
	}
	z4 = z3 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = z4
	if z4 != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
d5:
	z5 = 0
	adB = m.G1
	adC = *(*int32)(unsafe.Add(a, uint32(adB)+uint32(_consts[82])))
	dD = Fn535(m, t, adC, s, c, z5)
	a = m.M
	if dD == 0 {
		bR = 171
		bS = z5
		bT = r
		bU = c
		bV = s
		bW = t
		goto n
	}
	adD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dD)
	a = m.M
	Fn542(m, r, dD)
	a = m.M
	z6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < z6 {
		goto d6
	}
	z7 = z6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = z7
	if z7 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
d6:
	z8 = m.G1
	adE = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[1])))
	adF = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[82])))
	adG = m.Env.PyDict_SetItem(m, adE, adF, dD)
	a = m.M
	if !(0 <= adG) {
		h5 = 0
		h = 171
		i = dD
		j = h5
		g = c
		k = h5
		l = h5
		n = s
		o = h5
		p = h5
		q = t
		goto b
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < z9 {
		goto d7
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = Aa
	if Aa != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
d7:
	Ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Ab {
		goto d8
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Ac
	if Ac != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
d8:
	Ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Ad {
		goto d9
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Ae
	if Ae != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
d9:
	Af = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Af {
		goto ea
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Ag
	if Ag != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ea:
	adH = m.G1
	adI = *(*int32)(unsafe.Add(a, uint32(adH)+uint32(_consts[82])))
	gI = Fn530(m, adI)
	a = m.M
	if gI == 0 {
		e = 399
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gI
	Ah = 399
	a9 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a9 == 0 {
		la = Ah
		lb = gI
		goto U
	}
	Ai = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < Ai {
		goto eb
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = Aj
	if Aj != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
eb:
	Ak = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Ak {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = Ak + 1
jw:
	aY = Fn532(m, a9)
	a = m.M
	if aY == 0 {
		pk = Ah
		k9 = a9
		goto au
	}
	Al = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Al {
		goto ec
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = Am
	if Am != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ec:
	m9 = 0
	h6 = 399
	bJ = Fn536(m, m9, aY)
	a = m.M
	if bJ == m9 {
		OE = h6
		OF = m9
		OG = aY
		OH = a9
		goto cZ
	}
	na = 0
	An = m.G1
	Ao = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[84])))
	adJ = *(*int32)(unsafe.Add(a, uint32(An)+uint32(_consts[58])))
	aJ = Fn534(m, bJ, aY, Ao, Ao, na, adJ)
	a = m.M
	if aJ == na {
		Oz = h6
		OA = na
		OB = aY
		OC = bJ
		OD = a9
		goto c0
	}
	if aY == a9 {
		goto jx
	}
	Ap = 0
	adK = m.G1
	adL = m.Env.PyDict_SetItemString(m, aJ, adK+84701, a9)
	a = m.M
	if adL < Ap {
		bR = h6
		bS = aJ
		bT = Ap
		bU = aY
		bV = bJ
		bW = a9
		goto n
	}
jx:
	Aq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Aq {
		goto ed
	}
	Ar = Aq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = Ar
	if Ar != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
ed:
	As = 0
	cF = m.Env.PySet_New(m, As)
	a = m.M
	if cF == 0 {
		je = 400
		jf = aJ
		jg = aY
		jh = bJ
		ji = As
		goto J
	}
	At = 0
	adM = m.G1
	adN = *(*int32)(unsafe.Add(a, uint32(adM)+uint32(_consts[205])))
	adO = m.Env.PySet_Add(m, cF, adN)
	a = m.M
	if adO < At {
		Oy = At
		goto c1
	}
	Au = 0
	adP = m.G1
	adQ = *(*int32)(unsafe.Add(a, uint32(adP)+uint32(_consts[206])))
	adR = m.Env.PySet_Add(m, cF, adQ)
	a = m.M
	if adR < Au {
		Oy = Au
		goto c1
	}
	adS = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	adT = m.G11
	adU = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(adU)+uint32(_consts[130])))
	if adS != adT {
		goto jy
	}
	adV = m.Env.PyDict_SetItem(m, aJ, Av, cF)
	a = m.M
	Aw = adV
jz:
	if 0 <= Aw {
		goto jA
	}
	nb = 0
	G = 400
	H = aJ
	I = aY
	J = nb
	K = bJ
	L = nb
	N = nb
	O = cF
	goto d
jy:
	adW = m.Env.PyObject_SetItem(m, aJ, Av, cF)
	a = m.M
	Aw = adW
	goto jz
jA:
	Ax = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < Ax {
		goto ee
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = Ay
	if Ay != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
ee:
	adX = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	adY = m.G11
	Az = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[4])))
	AB = *(*int32)(unsafe.Add(a, uint32(Az)+uint32(_consts[140])))
	if adX != adY {
		goto jB
	}
	adZ = m.Env.PyDict_SetItem(m, aJ, AB, AA)
	a = m.M
	AC = adZ
jC:
	AD = 0
	if AD <= AC {
		goto jD
	}
	nc = 0
	G = 402
	H = aJ
	I = aY
	J = nc
	K = bJ
	L = nc
	N = AD
	O = nc
	goto d
jB:
	ad0 = m.Env.PyObject_SetItem(m, aJ, AB, AA)
	a = m.M
	AC = ad0
	goto jC
jD:
	nd = 0
	ad1 = m.G1
	ad2 = *(*int32)(unsafe.Add(a, uint32(ad1)+uint32(_consts[84])))
	eM = Fn535(m, bJ, ad2, aY, aJ, nd)
	a = m.M
	if eM == nd {
		je = h6
		jf = aJ
		jg = aY
		jh = bJ
		ji = nd
		goto J
	}
	ad3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eM)
	a = m.M
	AE = m.G1
	ad4 = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[1])))
	ad5 = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[84])))
	ad6 = m.Env.PyDict_SetItem(m, ad4, ad5, eM)
	a = m.M
	if !(0 <= ad6) {
		ne = 0
		G = h6
		H = aJ
		I = aY
		J = ne
		K = bJ
		L = ne
		N = ne
		O = eM
		goto d
	}
	AF = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < AF {
		goto ef
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = AG
	if AG != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
ef:
	AH = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < AH {
		goto eg
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = AI
	if AI != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
eg:
	AJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < AJ {
		goto eh
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = AK
	if AK != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
eh:
	AL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < AL {
		goto ei
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = AM
	if AM != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
ei:
	ad7 = m.G1
	ad8 = *(*int32)(unsafe.Add(a, uint32(ad7)+uint32(_consts[84])))
	gJ = Fn530(m, ad8)
	a = m.M
	if gJ == 0 {
		e = 405
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gJ
	AN = 0
	AO = 405
	ba = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ba == 0 {
		kv = 0
		v = AO
		w = gJ
		x = kv
		y = kv
		z = kv
		A = kv
		B = AN
		goto c
	}
	AP = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < AP {
		goto ej
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = AQ
	if AQ != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
ej:
	AR = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < AR {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = AR + 1
jE:
	aE = Fn532(m, ba)
	a = m.M
	if aE == 0 {
		pd = AO
		pe = ba
		pf = AN
		goto av
	}
	AS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < AS {
		goto ek
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = AT
	if AT != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
ek:
	AU = 0
	aZ = Fn536(m, AU, aE)
	a = m.M
	if aZ == 0 {
		lm = 405
		ln = aE
		lo = AU
		lp = 0
		lq = ba
		goto Q
	}
	AV = 0
	AW = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[86])))
	ad9 = *(*int32)(unsafe.Add(a, uint32(AW)+uint32(_consts[58])))
	U = Fn534(m, aZ, aE, AX, AX, AV, ad9)
	a = m.M
	if U == 0 {
		h7 = 0
		h = 405
		i = aE
		j = AV
		g = aZ
		k = h7
		l = h7
		n = ba
		o = h7
		p = h7
		q = h7
		goto b
	}
	if aE == ba {
		goto jF
	}
	AY = 0
	aea = m.G1
	aeb = m.Env.PyDict_SetItemString(m, U, aea+84701, ba)
	a = m.M
	if !(AY <= aeb) {
		bR = 405
		bS = aE
		bT = AY
		bU = aZ
		bV = ba
		bW = U
		goto n
	}
jF:
	AZ = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < AZ {
		goto el
	}
	A0 = AZ + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = A0
	if A0 != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
el:
	aec = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aed = m.G11
	aee = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(aee)+uint32(_consts[132])))
	if aec != aed {
		goto jG
	}
	aef = m.G9
	aeg = m.Env.PyDict_SetItem(m, U, A1, aef)
	a = m.M
	A2 = aeg
jH:
	A3 = 0
	if A3 <= A2 {
		goto jI
	}
	pb = 406
	pc = A3
	goto aw
jG:
	aeh = m.G9
	aei = m.Env.PyObject_SetItem(m, U, A1, aeh)
	a = m.M
	A2 = aei
	goto jH
jI:
	aej = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aek = m.G11
	A4 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[9])))
	A6 = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[138])))
	if aej != aek {
		goto jJ
	}
	ael = m.Env.PyDict_SetItem(m, U, A6, A5)
	a = m.M
	A7 = ael
jK:
	A8 = 0
	if A8 <= A7 {
		goto jL
	}
	pb = 408
	pc = A8
	goto aw
jJ:
	aem = m.Env.PyObject_SetItem(m, U, A6, A5)
	a = m.M
	A7 = aem
	goto jK
jL:
	nf = 0
	ng = 409
	cW = m.Env.PySet_New(m, nf)
	a = m.M
	if cW == nf {
		je = ng
		jf = aE
		jg = aZ
		jh = nf
		ji = U
		goto J
	}
	A9 = 0
	aen = m.G1
	aeo = *(*int32)(unsafe.Add(a, uint32(aen)+uint32(_consts[67])))
	aep = m.Env.PySet_Add(m, cW, aeo)
	a = m.M
	if !(A9 <= aep) {
		kw = 0
		h = ng
		i = aE
		j = A9
		g = aZ
		k = kw
		l = kw
		n = cW
		o = kw
		p = kw
		q = U
		goto b
	}
	aeq = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aer = m.G11
	aes = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(aes)+uint32(_consts[129])))
	if aeq != aer {
		goto jM
	}
	aet = m.Env.PyDict_SetItem(m, U, Ba, cW)
	a = m.M
	Bb = aet
jN:
	if 0 <= Bb {
		goto jO
	}
	nh = 0
	G = ng
	H = aE
	I = aZ
	J = nh
	K = cW
	L = nh
	N = nh
	O = U
	goto d
jM:
	aeu = m.Env.PyObject_SetItem(m, U, Ba, cW)
	a = m.M
	Bb = aeu
	goto jN
jO:
	Bc = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < Bc {
		goto em
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = Bd
	if Bd != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
em:
	kx = 411
	cX = m.Env.PyDict_New(m)
	a = m.M
	if cX == 0 {
		pb = kx
		pc = 0
		goto aw
	}
	Be = 0
	Bf = m.G1
	aev = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[174])))
	aew = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[175])))
	aex = m.Env.PyDict_SetItem(m, cX, aev, aew)
	a = m.M
	if aex < Be {
		pa = Be
		goto ax
	}
	ni = 0
	Bg = m.G1
	aey = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[117])))
	aez = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[175])))
	aeA = m.Env.PyDict_SetItem(m, cX, aey, aez)
	a = m.M
	if aeA < ni {
		pa = ni
		goto ax
	}
	h8 = m.G1
	aeB = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[207])))
	aeC = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[58])))
	aeD = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[1])))
	aeE = *(*int32)(unsafe.Add(a, uint32(h8)+uint32(_consts[208])))
	eN = Fn538(m, h8+681160, 1, aeB, aeC, aeD, aeE)
	a = m.M
	if eN == 0 {
		pa = ni
		goto ax
	}
	aeF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eN)+76)) = cX
	h9 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < h9 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = h9 + 1
	if h9 == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = h9
	if h9 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
aZ:
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nj
	aeG = m.G1
	aeH = *(*int32)(unsafe.Add(a, uint32(aeG)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eN
	eO = Fn539(m, aeH, b+52, -2147483647, nj)
	a = m.M
	Bh = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < Bh {
		goto en
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = Bi
	if Bi != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
en:
	if eO == 0 {
		je = kx
		jf = aE
		jg = aZ
		jh = nj
		ji = U
		goto J
	}
	aeI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aeJ = m.G11
	aeK = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(aeK)+uint32(_consts[198])))
	if aeI != aeJ {
		goto jP
	}
	aeL = m.Env.PyDict_SetItem(m, U, Bj, eO)
	a = m.M
	Bk = aeL
jQ:
	if 0 <= Bk {
		goto jR
	}
	nk = 0
	G = kx
	H = aE
	I = aZ
	J = nk
	K = eO
	L = nk
	N = nk
	O = U
	goto d
jP:
	aeM = m.Env.PyObject_SetItem(m, U, Bj, eO)
	a = m.M
	Bk = aeM
	goto jQ
jR:
	Bl = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < Bl {
		goto eo
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = Bm
	if Bm != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
eo:
	Bn = 0
	aeN = m.G1
	aeO = *(*int32)(unsafe.Add(a, uint32(aeN)+uint32(_consts[86])))
	eP = Fn535(m, aZ, aeO, aE, U, Bn)
	a = m.M
	if eP == 0 {
		je = 405
		jf = aE
		jg = aZ
		jh = Bn
		ji = U
		goto J
	}
	aeP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eP)
	a = m.M
	Bo = m.G1
	aeQ = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[1])))
	aeR = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[86])))
	aeS = m.Env.PyDict_SetItem(m, aeQ, aeR, eP)
	a = m.M
	if !(0 <= aeS) {
		nl = 0
		G = 405
		H = aE
		I = aZ
		J = nl
		K = eP
		L = nl
		N = nl
		O = U
		goto d
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < Bp {
		goto ep
	}
	Bq = Bp + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = Bq
	if Bq != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
ep:
	Br = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < Br {
		goto eq
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = Bs
	if Bs != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
eq:
	Bt = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Bt {
		goto er
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Bu
	if Bu != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
er:
	Bv = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Bv {
		goto es
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = Bw
	if Bw != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
es:
	aeT = m.G1
	aeU = *(*int32)(unsafe.Add(a, uint32(aeT)+uint32(_consts[82])))
	gK = Fn530(m, aeU)
	a = m.M
	if gK == 0 {
		e = 416
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gK
	bb = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bb == 0 {
		Oo = 416
		Op = gK
		goto c3
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < Bx {
		goto et
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = By
	if By != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
et:
	Bz = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < Bz {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = Bz + 1
jS:
	ky = 416
	a0 = Fn532(m, bb)
	a = m.M
	if a0 == 0 {
		nm = 0
		Ok = ky
		o9 = bb
		Ol = nm
		Om = nm
		On = nm
		goto c4
	}
	BA = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < BA {
		goto eu
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = BB
	if BB != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
eu:
	BC = 0
	bK = Fn536(m, BC, a0)
	a = m.M
	if bK == 0 {
		nn = 0
		v = ky
		w = bb
		x = nn
		y = BC
		z = nn
		A = nn
		B = a0
		goto c
	}
	BD = 0
	BE = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[85])))
	aeV = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[58])))
	az = Fn534(m, bK, a0, BF, BF, BD, aeV)
	a = m.M
	if az == 0 {
		ia = 0
		h = ky
		i = bK
		j = BD
		g = bb
		k = ia
		l = ia
		n = ia
		o = ia
		p = ia
		q = a0
		goto b
	}
	if a0 == bb {
		goto jT
	}
	aeW = m.G1
	aeX = m.Env.PyDict_SetItemString(m, az, aeW+84701, bb)
	a = m.M
	if aeX < 0 {
		Oh = ky
		Oi = bb
		goto c5
	}
jT:
	BG = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < BG {
		goto ev
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = BH
	if BH != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
ev:
	BI = 0
	cY = m.Env.PySet_New(m, BI)
	a = m.M
	if cY == 0 {
		fL = 417
		fM = bK
		fN = BI
		fO = 0
		fP = az
		fQ = a0
		goto v
	}
	BJ = 0
	BK = 417
	aeY = m.G1
	aeZ = *(*int32)(unsafe.Add(a, uint32(aeY)+uint32(_consts[209])))
	ae0 = m.Env.PySet_Add(m, cY, aeZ)
	a = m.M
	if ae0 < BJ {
		bR = BK
		bS = bK
		bT = BJ
		bU = cY
		bV = az
		bW = a0
		goto n
	}
	ae1 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ae2 = m.G11
	ae3 = m.G1
	BL = *(*int32)(unsafe.Add(a, uint32(ae3)+uint32(_consts[130])))
	if ae1 != ae2 {
		goto jU
	}
	ae4 = m.Env.PyDict_SetItem(m, az, BL, cY)
	a = m.M
	BM = ae4
jV:
	if BM < 0 {
		Oh = BK
		Oi = cY
		goto c5
	}
	BN = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < BN {
		goto ew
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = BO
	if BO != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
ew:
	ae6 = *(*int32)(unsafe.Add(a, uint32(az)+4))
	ae7 = m.G11
	ae8 = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(ae8)+uint32(_consts[134])))
	if ae6 != ae7 {
		goto jW
	}
	ae9 = m.G10
	afa = m.Env.PyDict_SetItem(m, az, BP, ae9)
	a = m.M
	BQ = afa
jX:
	BR = 0
	if BR <= BQ {
		goto jY
	}
	fL = 418
	fM = bK
	fN = BR
	fO = 0
	fP = az
	fQ = a0
	goto v
jU:
	ae5 = m.Env.PyObject_SetItem(m, az, BL, cY)
	a = m.M
	BM = ae5
	goto jV
jW:
	afb = m.G10
	afc = m.Env.PyObject_SetItem(m, az, BP, afb)
	a = m.M
	BQ = afc
	goto jX
jY:
	afd = *(*int32)(unsafe.Add(a, uint32(az)+4))
	afe = m.G11
	BS = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[4])))
	BU = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[140])))
	if afd != afe {
		goto jZ
	}
	aff = m.Env.PyDict_SetItem(m, az, BU, BT)
	a = m.M
	BV = aff
j0:
	BW = 0
	if BW <= BV {
		goto j1
	}
	fL = 420
	fM = bK
	fN = BW
	fO = 0
	fP = az
	fQ = a0
	goto v
jZ:
	afg = m.Env.PyObject_SetItem(m, az, BU, BT)
	a = m.M
	BV = afg
	goto j0
j1:
	BX = 0
	afh = m.G1
	afi = *(*int32)(unsafe.Add(a, uint32(afh)+uint32(_consts[85])))
	eQ = Fn535(m, bK, afi, a0, az, BX)
	a = m.M
	if eQ == 0 {
		fL = 416
		fM = bK
		fN = BX
		fO = 0
		fP = az
		fQ = a0
		goto v
	}
	afj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eQ)
	a = m.M
	BY = 0
	BZ = m.G1
	afk = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[1])))
	afl = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[85])))
	afm = m.Env.PyDict_SetItem(m, afk, afl, eQ)
	a = m.M
	if !(BY <= afm) {
		o3 = 416
		o4 = bK
		o5 = eQ
		o6 = az
		o7 = BY
		o8 = a0
		goto ay
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < B0 {
		goto ex
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = B1
	if B1 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
ex:
	B2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < B2 {
		goto ey
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = B3
	if B3 != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ey:
	B4 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < B4 {
		goto ez
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = B5
	if B5 != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ez:
	B6 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < B6 {
		goto eA
	}
	B7 = B6 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = B7
	if B7 != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
eA:
	afn = m.G1
	afo = *(*int32)(unsafe.Add(a, uint32(afn)+uint32(_consts[82])))
	gL = Fn530(m, afo)
	a = m.M
	if gL == 0 {
		e = 423
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gL
	a1 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a1 == 0 {
		bY = 423
		bZ = 0
		b0 = gL
		goto l
	}
	B8 = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < B8 {
		goto eB
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = B9
	if B9 != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
eB:
	Ca = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Ca {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = Ca + 1
j2:
	no = 423
	S = Fn532(m, a1)
	a = m.M
	if S == 0 {
		np = 0
		fL = no
		fM = a1
		fN = np
		fO = np
		fP = np
		fQ = a1
		goto v
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Cb {
		goto eC
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = Cc
	if Cc != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
eC:
	X = Fn536(m, 0, S)
	a = m.M
	if X == 0 {
		Cd = 0
		lm = no
		ln = a1
		lo = Cd
		lp = Cd
		lq = S
		goto Q
	}
	Ce = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[210])))
	afp = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[58])))
	C = Fn534(m, X, S, Cf, Cf, 0, afp)
	a = m.M
	if C == 0 {
		Cg = 0
		fL = no
		fM = a1
		fN = Cg
		fO = Cg
		fP = S
		fQ = X
		goto v
	}
	if S == a1 {
		goto j3
	}
	Ch = 0
	afq = m.G1
	afr = m.Env.PyDict_SetItemString(m, C, afq+84701, a1)
	a = m.M
	if !(Ch <= afr) {
		o3 = 423
		o4 = a1
		o5 = C
		o6 = S
		o7 = Ch
		o8 = X
		goto ay
	}
j3:
	Ci = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Ci {
		goto eD
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = Cj
	if Cj != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
eD:
	kz = 0
	as = m.Env.PyList_New(m, kz)
	a = m.M
	if as == 0 {
		pF = 423
		pG = kz
		pH = C
		pI = 0
		pJ = S
		pK = X
		goto al
	}
	kA = 424
	afs = m.G1
	aft = *(*int32)(unsafe.Add(a, uint32(afs)+uint32(_consts[82])))
	dE = Fn530(m, aft)
	a = m.M
	if dE == 0 {
		bR = kA
		bS = as
		bT = kz
		bU = C
		bV = S
		bW = X
		goto n
	}
	afu = m.G1
	Ck = *(*int32)(unsafe.Add(a, uint32(afu)+uint32(_consts[140])))
	afv = *(*int32)(unsafe.Add(a, uint32(dE)+4))
	Cl = *(*int32)(unsafe.Add(a, uint32(afv)+72))
	if Cl == 0 {
		goto j4
	}
	afw = m.T0[Cl].(func(*base.Module, int32, int32) int32)(m, dE, Ck)
	a = m.M
	eR = afw
j5:
	if eR != 0 {
		goto j6
	}
	fA = kA
	fB = as
	fC = kz
	fD = C
	fE = dE
	fF = S
	fG = 0
	fH = X
	goto y
j4:
	afx = m.Env.PyObject_GetAttr(m, dE, Ck)
	a = m.M
	eR = afx
	goto j5
j6:
	Cm = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < Cm {
		goto eE
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = Cn
	if Cn != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
eE:
	afy = m.G1
	afz = *(*int32)(unsafe.Add(a, uint32(afy)+uint32(_consts[211])))
	eS = m.Env.PyNumber_Add(m, eR, afz)
	a = m.M
	if eS == 0 {
		kB = 0
		h = kA
		i = as
		j = eR
		g = C
		k = kB
		l = kB
		n = S
		o = kB
		p = kB
		q = X
		goto b
	}
	Co = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < Co {
		goto eF
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = Cp
	if Cp != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
eF:
	afA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	afB = m.G11
	afC = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(afC)+uint32(_consts[140])))
	if afA != afB {
		goto j7
	}
	afD = m.Env.PyDict_SetItem(m, C, Cq, eS)
	a = m.M
	Cr = afD
j8:
	if 0 <= Cr {
		goto j9
	}
	k0 = kA
	k1 = as
	k2 = C
	k3 = eS
	k4 = S
	k5 = X
	goto V
j7:
	afE = m.Env.PyObject_SetItem(m, C, Cq, eS)
	a = m.M
	Cr = afE
	goto j8
j9:
	Cs = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < Cs {
		goto eG
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = Ct
	if Ct != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
eG:
	kC = 426
	cG = m.Env.PyDict_New(m)
	a = m.M
	if cG == 0 {
		kZ = kC
		goto W
	}
	Cu = 0
	afF = m.G1
	afG = *(*int32)(unsafe.Add(a, uint32(afF)+uint32(_consts[212])))
	afH = m.G5
	afI = m.Env.PyDict_SetItem(m, cG, afG, afH)
	a = m.M
	if afI < Cu {
		goto c6
	}
	ce = m.Env.PyDict_New(m)
	a = m.M
	if ce == 0 {
		goto c6
	}
	Cv = m.G1
	afJ = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[212])))
	afK = *(*int32)(unsafe.Add(a, uint32(Cv)+uint32(_consts[213])))
	afL = m.Env.PyDict_SetItem(m, ce, afJ, afK)
	a = m.M
	if afL < 0 {
		goto X
	}
	Cw = m.G1
	afM = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[214])))
	afN = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[25])))
	afO = m.Env.PyDict_SetItem(m, ce, afM, afN)
	a = m.M
	if afO < 0 {
		goto X
	}
	Cx = m.G1
	afP = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[215])))
	afQ = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[25])))
	afR = m.Env.PyDict_SetItem(m, ce, afP, afQ)
	a = m.M
	if afR < 0 {
		goto X
	}
	ib = m.G1
	Cy = 0
	afS = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[216])))
	afT = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[58])))
	afU = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[1])))
	afV = *(*int32)(unsafe.Add(a, uint32(ib)+uint32(_consts[217])))
	cf = Fn538(m, ib+681176, Cy, afS, afT, afU, afV)
	a = m.M
	if cf == Cy {
		goto X
	}
	afW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	afX = m.Env.PyList_Append(m, as, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+68)) = cG
	Cz = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < Cz {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = Cz + 1
ka:
	*(*int32)(unsafe.Add(a, uint32(cf)+76)) = ce
	CA = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < CA {
		goto kb
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = CA + 1
kb:
	CB = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < CB {
		goto eH
	}
	CC = CB + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = CC
	if CC != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
eH:
	CD = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < CD {
		goto eI
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = CE
	if CE != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
eI:
	afY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	afZ = m.G11
	af0 = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(af0)+uint32(_consts[149])))
	if afY != afZ {
		goto kc
	}
	af1 = m.Env.PyDict_SetItem(m, C, CF, cf)
	a = m.M
	CG = af1
kd:
	if 0 <= CG {
		goto ke
	}
	CH = 0
	G = kC
	H = as
	I = C
	J = CH
	K = S
	L = cf
	N = CH
	O = X
	goto d
kc:
	af2 = m.Env.PyObject_SetItem(m, C, CF, cf)
	a = m.M
	CG = af2
	goto kd
ke:
	CI = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < CI {
		goto eJ
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = CJ
	if CJ != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
eJ:
	kD = 430
	cZ = m.Env.PyDict_New(m)
	a = m.M
	if cZ == 0 {
		kZ = kD
		goto W
	}
	CK = 0
	CL = m.G1
	af3 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[141])))
	af4 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[60])))
	af5 = m.Env.PyDict_SetItem(m, cZ, af3, af4)
	a = m.M
	if af5 < CK {
		o1 = CK
		goto az
	}
	nq = 0
	CM = m.G1
	af6 = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[117])))
	af7 = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[179])))
	af8 = m.Env.PyDict_SetItem(m, cZ, af6, af7)
	a = m.M
	if af8 < nq {
		o1 = nq
		goto az
	}
	ic = m.G1
	af9 = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[218])))
	aga = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[58])))
	agb = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[1])))
	agc = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[219])))
	eT = Fn538(m, ic+681192, 1, af9, aga, agb, agc)
	a = m.M
	if eT == 0 {
		o1 = nq
		goto az
	}
	agd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eT)+76)) = cZ
	id = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < id {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = id + 1
	if id == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = id
	if id != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
a0:
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nr
	age = m.G1
	agf = *(*int32)(unsafe.Add(a, uint32(age)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eT
	eU = Fn539(m, agf, b+52, -2147483647, nr)
	a = m.M
	CN = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < CN {
		goto eK
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = CO
	if CO != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
eK:
	if eU == 0 {
		bR = kD
		bS = as
		bT = nr
		bU = C
		bV = S
		bW = X
		goto n
	}
	agg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	agh = m.G11
	agi = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(agi)+uint32(_consts[183])))
	if agg != agh {
		goto kf
	}
	agj = m.Env.PyDict_SetItem(m, C, CP, eU)
	a = m.M
	CQ = agj
kg:
	if 0 <= CQ {
		goto kh
	}
	CR = 0
	G = kD
	H = as
	I = C
	J = CR
	K = S
	L = eU
	N = CR
	O = X
	goto d
kf:
	agk = m.Env.PyObject_SetItem(m, C, CP, eU)
	a = m.M
	CQ = agk
	goto kg
kh:
	CS = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < CS {
		goto eL
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = CT
	if CT != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
eL:
	kE = 434
	cH = m.Env.PyDict_New(m)
	a = m.M
	if cH == 0 {
		kZ = kE
		goto W
	}
	CU = 0
	CV = m.G1
	agl = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[174])))
	agm = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[175])))
	agn = m.Env.PyDict_SetItem(m, cH, agl, agm)
	a = m.M
	if agn < CU {
		kY = CU
		goto Y
	}
	CW = 0
	CX = m.G1
	ago = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[187])))
	agp = *(*int32)(unsafe.Add(a, uint32(CX)+uint32(_consts[77])))
	agq = m.Env.PyDict_SetItem(m, cH, ago, agp)
	a = m.M
	if agq < CW {
		kY = CW
		goto Y
	}
	ns = 0
	CY = m.G1
	agr = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[117])))
	ags = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[175])))
	agt = m.Env.PyDict_SetItem(m, cH, agr, ags)
	a = m.M
	if agt < ns {
		kY = ns
		goto Y
	}
	ie = m.G1
	agu = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[220])))
	agv = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[58])))
	agw = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[1])))
	agx = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[221])))
	cI = Fn538(m, ie+681208, 2, agu, agv, agw, agx)
	a = m.M
	if cI == 0 {
		kY = ns
		goto Y
	}
	agy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	agz = m.Env.PyList_Append(m, as, cI)
	a = m.M
	agA = m.G1
	nt = *(*int32)(unsafe.Add(a, uint32(agA)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(cI)+64)) = nt
	CZ = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < CZ {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(nt))) = CZ + 1
ki:
	*(*int32)(unsafe.Add(a, uint32(cI)+76)) = cH
	ig = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < ig {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ig + 1
	if ig == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = ig
	if ig != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
a1:
	eV = Fn541(m, cI)
	a = m.M
	if eV == 0 {
		Oe = kE
		Of = cI
		goto c7
	}
	C0 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < C0 {
		goto eM
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = C1
	if C1 != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
eM:
	agB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	agC = m.G11
	agD = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(agD)+uint32(_consts[191])))
	if agB != agC {
		goto kj
	}
	agE = m.Env.PyDict_SetItem(m, C, C2, eV)
	a = m.M
	C3 = agE
kk:
	if 0 <= C3 {
		goto kl
	}
	C4 = 0
	G = kE
	H = as
	I = C
	J = C4
	K = S
	L = eV
	N = C4
	O = X
	goto d
kj:
	agF = m.Env.PyObject_SetItem(m, C, C2, eV)
	a = m.M
	C3 = agF
	goto kk
kl:
	C5 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < C5 {
		goto eN
	}
	C6 = C5 + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = C6
	if C6 != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
eN:
	kF = 438
	cg = m.Env.PyDict_New(m)
	a = m.M
	if cg == 0 {
		kZ = kF
		goto W
	}
	C7 = 0
	C8 = m.G1
	agG = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[172])))
	agH = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[173])))
	agI = m.Env.PyDict_SetItem(m, cg, agG, agH)
	a = m.M
	if agI < C7 {
		jd = C7
		goto K
	}
	C9 = 0
	Da = m.G1
	agJ = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[141])))
	agK = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[60])))
	agL = m.Env.PyDict_SetItem(m, cg, agJ, agK)
	a = m.M
	if agL < C9 {
		jd = C9
		goto K
	}
	Db = 0
	Dc = m.G1
	agM = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[174])))
	agN = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[175])))
	agO = m.Env.PyDict_SetItem(m, cg, agM, agN)
	a = m.M
	if agO < Db {
		jd = Db
		goto K
	}
	nu = 0
	Dd = m.G1
	agP = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[117])))
	agQ = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[222])))
	agR = m.Env.PyDict_SetItem(m, cg, agP, agQ)
	a = m.M
	if agR < nu {
		jd = nu
		goto K
	}
	ih = m.G1
	agS = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[223])))
	agT = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[58])))
	agU = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[1])))
	agV = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[224])))
	dF = Fn538(m, ih+681224, 2, agS, agT, agU, agV)
	a = m.M
	if dF == 0 {
		jd = nu
		goto K
	}
	agW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+76)) = cg
	ii = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ii {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ii + 1
	if ii == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = ii
	if ii != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
a2:
	eW = Fn541(m, dF)
	a = m.M
	if eW == 0 {
		Oe = kF
		Of = dF
		goto c7
	}
	De = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < De {
		goto eO
	}
	Df = De + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = Df
	if Df != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
eO:
	agX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	agY = m.G11
	agZ = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(agZ)+uint32(_consts[178])))
	if agX != agY {
		goto km
	}
	ag0 = m.Env.PyDict_SetItem(m, C, Dg, eW)
	a = m.M
	Dh = ag0
kn:
	if 0 <= Dh {
		goto ko
	}
	Di = 0
	G = kF
	H = as
	I = C
	J = Di
	K = S
	L = eW
	N = Di
	O = X
	goto d
km:
	ag1 = m.Env.PyObject_SetItem(m, C, Dg, eW)
	a = m.M
	Dh = ag1
	goto kn
ko:
	Dj = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < Dj {
		goto eP
	}
	Dk = Dj + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = Dk
	if Dk != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
eP:
	Dl = 0
	ag2 = m.G1
	ag3 = *(*int32)(unsafe.Add(a, uint32(ag2)+uint32(_consts[210])))
	dG = Fn535(m, X, ag3, S, C, Dl)
	a = m.M
	if dG == 0 {
		bR = 423
		bS = as
		bT = Dl
		bU = C
		bV = S
		bW = X
		goto n
	}
	ag4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	Fn542(m, as, dG)
	a = m.M
	Dm = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Dm {
		goto eQ
	}
	Dn = Dm + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = Dn
	if Dn != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
eQ:
	Do = m.G1
	ag5 = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[1])))
	ag6 = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[210])))
	ag7 = m.Env.PyDict_SetItem(m, ag5, ag6, dG)
	a = m.M
	if !(0 <= ag7) {
		Dp = 0
		v = 423
		w = C
		x = Dp
		y = S
		z = dG
		A = Dp
		B = X
		goto c
	}
	Dq = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Dq {
		goto eR
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Dr
	if Dr != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
eR:
	Ds = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Ds {
		goto eS
	}
	Dt = Ds + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = Dt
	if Dt != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
eS:
	Du = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Du {
		goto eT
	}
	Dv = Du + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = Dv
	if Dv != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
eT:
	Dw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < Dw {
		goto eU
	}
	Dx = Dw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = Dx
	if Dx != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
eU:
	ag8 = m.G1
	ag9 = *(*int32)(unsafe.Add(a, uint32(ag8)+uint32(_consts[210])))
	gM = Fn530(m, ag9)
	a = m.M
	if gM == 0 {
		e = 487
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gM
	Dy = 487
	bc = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bc == 0 {
		la = Dy
		lb = gM
		goto U
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < Dz {
		goto eV
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = DA
	if DA != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
eV:
	DB = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < DB {
		goto kp
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = DB + 1
kp:
	aK = Fn532(m, bc)
	a = m.M
	if aK == 0 {
		pk = Dy
		k9 = bc
		goto au
	}
	DC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < DC {
		goto eW
	}
	DD = DC + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = DD
	if DD != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
eW:
	nv = 0
	ij = 487
	bd = Fn536(m, nv, aK)
	a = m.M
	if bd == nv {
		OE = ij
		OF = nv
		OG = aK
		OH = bc
		goto cZ
	}
	nw = 0
	DE = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[92])))
	aha = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[58])))
	at = Fn534(m, bd, aK, DF, DF, nw, aha)
	a = m.M
	if at == nw {
		Oz = ij
		OA = nw
		OB = aK
		OC = bd
		OD = bc
		goto c0
	}
	if aK == bc {
		goto kq
	}
	DG = 0
	ahb = m.G1
	ahc = m.Env.PyDict_SetItemString(m, at, ahb+84701, bc)
	a = m.M
	if ahc < DG {
		Oa = ij
		Ob = DG
		Oc = bc
		goto c8
	}
kq:
	DH = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < DH {
		goto eX
	}
	DI = DH + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = DI
	if DI != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
eX:
	DJ = 0
	aL = m.Env.PySet_New(m, DJ)
	a = m.M
	if aL == 0 {
		nx = 0
		aj = 489
		ak = DJ
		al = aK
		am = nx
		an = bd
		ao = at
		ap = nx
		aq = nx
		goto f
	}
	DK = 0
	ahd = m.G1
	ahe = *(*int32)(unsafe.Add(a, uint32(ahd)+uint32(_consts[225])))
	ahf = m.Env.PySet_Add(m, aL, ahe)
	a = m.M
	if ahf < DK {
		fz = DK
		goto z
	}
	DL = 0
	ahg = m.G1
	ahh = *(*int32)(unsafe.Add(a, uint32(ahg)+uint32(_consts[226])))
	ahi = m.Env.PySet_Add(m, aL, ahh)
	a = m.M
	if ahi < DL {
		fz = DL
		goto z
	}
	DM = 0
	ahj = m.G1
	ahk = *(*int32)(unsafe.Add(a, uint32(ahj)+uint32(_consts[227])))
	ahl = m.Env.PySet_Add(m, aL, ahk)
	a = m.M
	if ahl < DM {
		fz = DM
		goto z
	}
	DN = 0
	ahm = m.G1
	ahn = *(*int32)(unsafe.Add(a, uint32(ahm)+uint32(_consts[228])))
	aho = m.Env.PySet_Add(m, aL, ahn)
	a = m.M
	if aho < DN {
		fz = DN
		goto z
	}
	DO = 0
	ahp = m.G1
	ahq = *(*int32)(unsafe.Add(a, uint32(ahp)+uint32(_consts[229])))
	ahr = m.Env.PySet_Add(m, aL, ahq)
	a = m.M
	if ahr < DO {
		fz = DO
		goto z
	}
	DP = 0
	ahs = m.G1
	aht = *(*int32)(unsafe.Add(a, uint32(ahs)+uint32(_consts[230])))
	ahu = m.Env.PySet_Add(m, aL, aht)
	a = m.M
	if ahu < DP {
		fz = DP
		goto z
	}
	DQ = 0
	ahv = m.G1
	ahw = *(*int32)(unsafe.Add(a, uint32(ahv)+uint32(_consts[231])))
	ahx = m.Env.PySet_Add(m, aL, ahw)
	a = m.M
	if ahx < DQ {
		fz = DQ
		goto z
	}
	DR = 0
	ahy = m.G1
	ahz = *(*int32)(unsafe.Add(a, uint32(ahy)+uint32(_consts[232])))
	ahA = m.Env.PySet_Add(m, aL, ahz)
	a = m.M
	if !(DR <= ahA) {
		oO = 489
		oP = DR
		oQ = aK
		oR = bd
		oS = at
		oT = aL
		goto aB
	}
	ahB = m.G1
	ahC = *(*int32)(unsafe.Add(a, uint32(ahB)+uint32(_consts[233])))
	ahD = m.Env.PySet_Add(m, aL, ahC)
	a = m.M
	if !(0 <= ahD) {
		ab = 489
		ac = aK
		ad = bd
		ae = at
		af = aL
		goto e
	}
	ahE = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ahF = m.G11
	ahG = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(ahG)+uint32(_consts[130])))
	if ahE != ahF {
		goto kr
	}
	ahH = m.Env.PyDict_SetItem(m, at, DS, aL)
	a = m.M
	DT = ahH
ks:
	DU = 0
	if DU <= DT {
		goto kt
	}
	v = 488
	w = aK
	x = 0
	y = bd
	z = at
	A = DU
	B = aL
	goto c
kr:
	ahI = m.Env.PyObject_SetItem(m, at, DS, aL)
	a = m.M
	DT = ahI
	goto ks
kt:
	DV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < DV {
		goto eY
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = DW
	if DW != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
eY:
	ahJ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ahK = m.G11
	ahL = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(ahL)+uint32(_consts[133])))
	if ahJ != ahK {
		goto ku
	}
	ahM = m.G9
	ahN = m.Env.PyDict_SetItem(m, at, DX, ahM)
	a = m.M
	DY = ahN
kv:
	DZ = 0
	if DZ <= DY {
		goto kw
	}
	oU = 499
	oV = aK
	oW = bd
	oX = at
	oY = DZ
	goto aA
ku:
	ahO = m.G9
	ahP = m.Env.PyObject_SetItem(m, at, DX, ahO)
	a = m.M
	DY = ahP
	goto kv
kw:
	ahQ = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ahR = m.G11
	D0 = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[4])))
	D2 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[140])))
	if ahQ != ahR {
		goto kx
	}
	ahS = m.Env.PyDict_SetItem(m, at, D2, D1)
	a = m.M
	D3 = ahS
ky:
	D4 = 0
	if D4 <= D3 {
		goto kz
	}
	oU = 501
	oV = aK
	oW = bd
	oX = at
	oY = D4
	goto aA
kx:
	ahT = m.Env.PyObject_SetItem(m, at, D2, D1)
	a = m.M
	D3 = ahT
	goto ky
kz:
	ny = 0
	ahU = m.G1
	ahV = *(*int32)(unsafe.Add(a, uint32(ahU)+uint32(_consts[92])))
	eX = Fn535(m, bd, ahV, aK, at, ny)
	a = m.M
	if eX == ny {
		ab = ij
		ac = aK
		ad = bd
		ae = at
		af = ny
		goto e
	}
	ahW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eX)
	a = m.M
	D5 = m.G1
	ahX = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[1])))
	ahY = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[92])))
	ahZ = m.Env.PyDict_SetItem(m, ahX, ahY, eX)
	a = m.M
	if !(0 <= ahZ) {
		D6 = 0
		v = ij
		w = aK
		x = D6
		y = bd
		z = at
		A = D6
		B = eX
		goto c
	}
	D7 = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < D7 {
		goto eZ
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = D8
	if D8 != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
eZ:
	D9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < D9 {
		goto e0
	}
	Ea = D9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = Ea
	if Ea != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
e0:
	Eb = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < Eb {
		goto e1
	}
	Ec = Eb + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = Ec
	if Ec != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
e1:
	Ed = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Ed {
		goto e2
	}
	Ee = Ed + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = Ee
	if Ee != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
e2:
	ah0 = m.G1
	ah1 = *(*int32)(unsafe.Add(a, uint32(ah0)+uint32(_consts[82])))
	gN = Fn530(m, ah1)
	a = m.M
	if gN == 0 {
		e = 504
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gN
	nz = 0
	Ef = 504
	be = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if be == nz {
		N5 = Ef
		N6 = gN
		N7 = nz
		goto c9
	}
	Eg = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < Eg {
		goto e3
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = Eh
	if Eh != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
e3:
	Ei = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Ei {
		goto kA
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = Ei + 1
kA:
	aQ = Fn532(m, be)
	a = m.M
	if aQ == 0 {
		pd = Ef
		pe = be
		pf = nz
		goto av
	}
	Ej = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Ej {
		goto e4
	}
	Ek = Ej + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Ek
	if Ek != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
e4:
	El = 0
	bF = Fn536(m, El, aQ)
	a = m.M
	if bF == 0 {
		N0 = 504
		N1 = be
		N2 = aQ
		N3 = El
		goto da
	}
	Em = 0
	kG = 504
	En = m.G1
	Eo = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[93])))
	ah2 = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[58])))
	aF = Fn534(m, bF, aQ, Eo, Eo, Em, ah2)
	a = m.M
	if aF == 0 {
		nA = 0
		aj = kG
		ak = Em
		al = bF
		am = nA
		an = be
		ao = aQ
		ap = nA
		aq = nA
		goto f
	}
	if aQ == be {
		goto kB
	}
	Ep = 0
	ah3 = m.G1
	ah4 = m.Env.PyDict_SetItemString(m, aF, ah3+84701, be)
	a = m.M
	if ah4 < Ep {
		oO = kG
		oP = Ep
		oQ = bF
		oR = be
		oS = aQ
		oT = aF
		goto aB
	}
kB:
	Eq = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Eq {
		goto e5
	}
	Er = Eq + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Er
	if Er != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
e5:
	Es = 0
	cc = m.Env.PySet_New(m, Es)
	a = m.M
	if cc != 0 {
		goto kC
	}
	EX = 506
	EY = Es
	EZ = bF
	E0 = aQ
	E1 = aF
kD:
	nD = 0
	aj = EX
	ak = EY
	al = EZ
	am = nD
	an = nD
	ao = E0
	ap = nD
	aq = E1
	goto f
kE:
	if aR == a2 {
		goto kF
	}
	aiz = m.G1
	aiA = m.Env.PyDict_SetItemString(m, aG, aiz+84701, a2)
	a = m.M
	if aiA < 0 {
		ab = kH
		ac = a2
		ad = aG
		ae = bG
		af = aR
		goto e
	}
kF:
	E2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < E2 {
		goto e6
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = E3
	if E3 != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
e6:
	E4 = 0
	ch = m.Env.PySet_New(m, E4)
	a = m.M
	if ch != 0 {
		goto kG
	}
	bx = 514
	by = b
	bz = 0
	bA = aG
	bB = bG
	bC = E4
	bD = aR
	goto j
kC:
	Et = 0
	ah5 = m.G1
	ah6 = *(*int32)(unsafe.Add(a, uint32(ah5)+uint32(_consts[234])))
	ah7 = m.Env.PySet_Add(m, cc, ah6)
	a = m.M
	if ah7 < Et {
		NY = Et
		goto db
	}
	Eu = 0
	ah8 = m.G1
	ah9 = *(*int32)(unsafe.Add(a, uint32(ah8)+uint32(_consts[235])))
	aia = m.Env.PySet_Add(m, cc, ah9)
	a = m.M
	if aia < Eu {
		NY = Eu
		goto db
	}
	aib = m.G1
	aic = *(*int32)(unsafe.Add(a, uint32(aib)+uint32(_consts[236])))
	aid = m.Env.PySet_Add(m, cc, aic)
	a = m.M
	if !(0 <= aid) {
		ab = 506
		ac = bF
		ad = cc
		ae = aQ
		af = aF
		goto e
	}
	aie = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aif = m.G11
	aig = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(aig)+uint32(_consts[130])))
	if aie != aif {
		goto kH
	}
	aih = m.Env.PyDict_SetItem(m, aF, Ev, cc)
	a = m.M
	Ew = aih
kI:
	Ex = 0
	if Ex <= Ew {
		goto kJ
	}
	v = 505
	w = bF
	x = 0
	y = cc
	z = aQ
	A = Ex
	B = aF
	goto c
kH:
	aii = m.Env.PyObject_SetItem(m, aF, Ev, cc)
	a = m.M
	Ew = aii
	goto kI
kJ:
	Ey = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Ey {
		goto e7
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Ez
	if Ez != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
e7:
	aij = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aik = m.G11
	ail = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(ail)+uint32(_consts[133])))
	if aij != aik {
		goto kK
	}
	aim = m.G9
	ain = m.Env.PyDict_SetItem(m, aF, EA, aim)
	a = m.M
	EB = ain
kL:
	EC = 0
	if EC <= EB {
		goto kM
	}
	NS = 510
	NT = bF
	NU = aQ
	NV = EC
	NW = aF
	goto dc
kK:
	aio = m.G9
	aip = m.Env.PyObject_SetItem(m, aF, EA, aio)
	a = m.M
	EB = aip
	goto kL
kM:
	nB = 0
	aiq = m.G1
	air = *(*int32)(unsafe.Add(a, uint32(aiq)+uint32(_consts[93])))
	eY = Fn535(m, bF, air, aQ, aF, nB)
	a = m.M
	if eY == nB {
		ab = kG
		ac = bF
		ad = nB
		ae = aQ
		af = aF
		goto e
	}
	ais = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eY)
	a = m.M
	ED = m.G1
	ait = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[1])))
	aiu = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[93])))
	aiv = m.Env.PyDict_SetItem(m, ait, aiu, eY)
	a = m.M
	if !(0 <= aiv) {
		EE = 0
		v = kG
		w = bF
		x = EE
		y = eY
		z = aQ
		A = EE
		B = aF
		goto c
	}
	EF = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < EF {
		goto e8
	}
	EG = EF + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = EG
	if EG != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
e8:
	EH = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < EH {
		goto e9
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = EI
	if EI != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
e9:
	EJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < EJ {
		goto fa
	}
	EK = EJ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = EK
	if EK != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
fa:
	EL = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < EL {
		goto fb
	}
	EM = EL + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = EM
	if EM != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
fb:
	aiw = m.G1
	aix = *(*int32)(unsafe.Add(a, uint32(aiw)+uint32(_consts[82])))
	gO = Fn530(m, aix)
	a = m.M
	if gO == 0 {
		e = 513
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gO
	a2 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a2 == 0 {
		EN = 0
		fR = 513
		fS = b
		fT = EN
		fU = gO
		fV = EN
		goto O
	}
	EO = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < EO {
		goto fc
	}
	EP = EO + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = EP
	if EP != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
fc:
	EQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < EQ {
		goto kN
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = EQ + 1
kN:
	kH = 513
	aR = Fn532(m, a2)
	a = m.M
	if aR == 0 {
		kI = 0
		v = kH
		w = a2
		x = kI
		y = kI
		z = a2
		A = kI
		B = kI
		goto c
	}
	ER = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ER {
		goto fd
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ES
	if ES != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
fd:
	ET = 0
	bG = Fn536(m, ET, aR)
	a = m.M
	if bG == 0 {
		nC = 0
		v = kH
		w = a2
		x = nC
		y = ET
		z = nC
		A = nC
		B = aR
		goto c
	}
	EU = 0
	EV = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[94])))
	aiy = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[58])))
	aG = Fn534(m, bG, aR, EW, EW, EU, aiy)
	a = m.M
	if aG != 0 {
		goto kE
	}
	EX = kH
	EY = EU
	EZ = a2
	E0 = bG
	E1 = aR
	goto kD
kG:
	E5 = 0
	nE = 514
	aiB = m.G1
	aiC = *(*int32)(unsafe.Add(a, uint32(aiB)+uint32(_consts[237])))
	aiD = m.Env.PySet_Add(m, ch, aiC)
	a = m.M
	if aiD < E5 {
		br = nE
		bs = E5
		bt = ch
		bu = aG
		bv = bG
		bw = aR
		goto h
	}
	E6 = 0
	aiE = m.G1
	aiF = *(*int32)(unsafe.Add(a, uint32(aiE)+uint32(_consts[238])))
	aiG = m.Env.PySet_Add(m, ch, aiF)
	a = m.M
	if aiG < E6 {
		br = nE
		bs = E6
		bt = ch
		bu = aG
		bv = bG
		bw = aR
		goto h
	}
	aiH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aiI = m.G11
	aiJ = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(aiJ)+uint32(_consts[130])))
	if aiH != aiI {
		goto kO
	}
	aiK = m.Env.PyDict_SetItem(m, aG, E7, ch)
	a = m.M
	E8 = aiK
kP:
	if E8 < 0 {
		ab = nE
		ac = ch
		ad = aG
		ae = bG
		af = aR
		goto e
	}
	E9 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < E9 {
		goto fe
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = Fa
	if Fa != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
fe:
	aiM = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	aiN = m.G11
	aiO = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(aiO)+uint32(_consts[134])))
	if aiM != aiN {
		goto kQ
	}
	aiP = m.G10
	aiQ = m.Env.PyDict_SetItem(m, aG, Fb, aiP)
	a = m.M
	Fc = aiQ
kR:
	Fd = 0
	if Fd <= Fc {
		goto kS
	}
	bx = 515
	by = b
	bz = 0
	bA = aG
	bB = bG
	bC = Fd
	bD = aR
	goto j
kO:
	aiL = m.Env.PyObject_SetItem(m, aG, E7, ch)
	a = m.M
	E8 = aiL
	goto kP
kQ:
	aiR = m.G10
	aiS = m.Env.PyObject_SetItem(m, aG, Fb, aiR)
	a = m.M
	Fc = aiS
	goto kR
kS:
	Fe = 0
	aiT = m.G1
	aiU = *(*int32)(unsafe.Add(a, uint32(aiT)+uint32(_consts[94])))
	eZ = Fn535(m, bG, aiU, aR, aG, Fe)
	a = m.M
	if eZ == 0 {
		bx = 513
		by = b
		bz = 0
		bA = aG
		bB = bG
		bC = Fe
		bD = aR
		goto j
	}
	aiV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eZ)
	a = m.M
	Ff = 0
	Fg = m.G1
	aiW = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[1])))
	aiX = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[94])))
	aiY = m.Env.PyDict_SetItem(m, aiW, aiX, eZ)
	a = m.M
	if !(Ff <= aiY) {
		v = 513
		w = eZ
		x = 0
		y = aG
		z = bG
		A = Ff
		B = aR
		goto c
	}
	Fh = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < Fh {
		goto ff
	}
	Fi = Fh + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = Fi
	if Fi != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
ff:
	Fj = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < Fj {
		goto fg
	}
	Fk = Fj + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = Fk
	if Fk != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
fg:
	Fl = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < Fl {
		goto fh
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = Fm
	if Fm != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
fh:
	Fn = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < Fn {
		goto fi
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = Fo
	if Fo != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
fi:
	aiZ = m.G1
	ai0 = *(*int32)(unsafe.Add(a, uint32(aiZ)+uint32(_consts[82])))
	gP = Fn530(m, ai0)
	a = m.M
	if gP == 0 {
		e = 518
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gP
	Fp = 518
	a3 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a3 == 0 {
		bY = Fp
		bZ = 0
		b0 = gP
		goto l
	}
	Fq = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < Fq {
		goto fj
	}
	Fr = Fq + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = Fr
	if Fr != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
fj:
	Fs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Fs {
		goto kT
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = Fs + 1
kT:
	aM = Fn532(m, a3)
	a = m.M
	if aM == 0 {
		bY = Fp
		bZ = a3
		b0 = a3
		goto l
	}
	Ft = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Ft {
		goto fk
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Fu
	if Fu != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
fk:
	Fv = 518
	Fw = 0
	bf = Fn536(m, Fw, aM)
	a = m.M
	if bf == Fw {
		NO = Fv
		NP = aM
		NQ = a3
		goto dd
	}
	Fx = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[95])))
	Fz = 0
	ai1 = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[58])))
	Y = Fn534(m, bf, aM, Fy, Fy, Fz, ai1)
	a = m.M
	if Y == Fz {
		oJ = Fv
		oK = aM
		oL = a3
		oM = bf
		goto aC
	}
	if aM == a3 {
		goto kU
	}
	FA = 0
	ai2 = m.G1
	ai3 = m.Env.PyDict_SetItemString(m, Y, ai2+84701, a3)
	a = m.M
	if !(FA <= ai3) {
		v = 518
		w = Y
		x = 0
		y = aM
		z = a3
		A = FA
		B = bf
		goto c
	}
kU:
	FB = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < FB {
		goto fl
	}
	FC = FB + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = FC
	if FC != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
fl:
	ai4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ai5 = m.G11
	FD = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[4])))
	FF = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[140])))
	if ai4 != ai5 {
		goto kV
	}
	ai6 = m.Env.PyDict_SetItem(m, Y, FF, FE)
	a = m.M
	FG = ai6
kW:
	FH = 0
	if FH <= FG {
		goto kX
	}
	NK = 519
	NL = FH
	goto de
kV:
	ai7 = m.Env.PyObject_SetItem(m, Y, FF, FE)
	a = m.M
	FG = ai7
	goto kW
kX:
	nF = 0
	nG = 520
	cJ = m.Env.PySet_New(m, nF)
	a = m.M
	if cJ == nF {
		oH = nG
		oI = nF
		goto aD
	}
	FI = 0
	ai8 = m.G1
	ai9 = *(*int32)(unsafe.Add(a, uint32(ai8)+uint32(_consts[239])))
	aja = m.Env.PySet_Add(m, cJ, ai9)
	a = m.M
	if aja < FI {
		NI = FI
		goto df
	}
	FJ = 0
	ajb = m.G1
	ajc = *(*int32)(unsafe.Add(a, uint32(ajb)+uint32(_consts[240])))
	ajd = m.Env.PySet_Add(m, cJ, ajc)
	a = m.M
	if ajd < FJ {
		NI = FJ
		goto df
	}
	aje = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ajf = m.G11
	ajg = m.G1
	FK = *(*int32)(unsafe.Add(a, uint32(ajg)+uint32(_consts[130])))
	if aje != ajf {
		goto kY
	}
	ajh = m.Env.PyDict_SetItem(m, Y, FK, cJ)
	a = m.M
	FL = ajh
kZ:
	if 0 <= FL {
		goto k0
	}
	FM = 0
	v = nG
	w = Y
	x = FM
	y = aM
	z = cJ
	A = FM
	B = bf
	goto c
kY:
	aji = m.Env.PyObject_SetItem(m, Y, FK, cJ)
	a = m.M
	FL = aji
	goto kZ
k0:
	FN = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < FN {
		goto fm
	}
	FO = FN + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = FO
	if FO != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
fm:
	ajj = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ajk = m.G11
	ajl = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(ajl)+uint32(_consts[134])))
	if ajj != ajk {
		goto k1
	}
	ajm = m.G10
	ajn = m.Env.PyDict_SetItem(m, Y, FP, ajm)
	a = m.M
	FQ = ajn
k2:
	nH = 0
	if nH <= FQ {
		goto k3
	}
	NK = 521
	NL = nH
	goto de
k1:
	ajo = m.G10
	ajp = m.Env.PyObject_SetItem(m, Y, FP, ajo)
	a = m.M
	FQ = ajp
	goto k2
k3:
	kJ = 523
	c0 = m.Env.PyDict_New(m)
	a = m.M
	if c0 == 0 {
		FR = 0
		v = kJ
		w = Y
		x = FR
		y = aM
		z = FR
		A = nH
		B = bf
		goto c
	}
	FS = 0
	FT = m.G1
	ajq = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[174])))
	ajr = *(*int32)(unsafe.Add(a, uint32(FT)+uint32(_consts[175])))
	ajs = m.Env.PyDict_SetItem(m, c0, ajq, ajr)
	a = m.M
	if ajs < FS {
		oG = FS
		goto aE
	}
	nI = 0
	FU = m.G1
	ajt = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[117])))
	aju = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[175])))
	ajv = m.Env.PyDict_SetItem(m, c0, ajt, aju)
	a = m.M
	if ajv < nI {
		oG = nI
		goto aE
	}
	ik = m.G1
	ajw = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[241])))
	ajx = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[58])))
	ajy = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[1])))
	ajz = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[242])))
	e0 = Fn538(m, ik+681240, 1, ajw, ajx, ajy, ajz)
	a = m.M
	if e0 == 0 {
		oG = nI
		goto aE
	}
	ajA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e0)+76)) = c0
	il = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < il {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = il + 1
	if il == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = il
	if il != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
a3:
	nJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nJ
	ajB = m.G1
	ajC = *(*int32)(unsafe.Add(a, uint32(ajB)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e0
	e1 = Fn539(m, ajC, b+52, -2147483647, nJ)
	a = m.M
	FV = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < FV {
		goto fn
	}
	FW = FV + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = FW
	if FW != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
fn:
	if e1 == 0 {
		oH = kJ
		oI = nJ
		goto aD
	}
	ajD = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	ajE = m.G11
	ajF = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(ajF)+uint32(_consts[198])))
	if ajD != ajE {
		goto k4
	}
	ajG = m.Env.PyDict_SetItem(m, Y, FX, e1)
	a = m.M
	FY = ajG
k5:
	if 0 <= FY {
		goto k6
	}
	FZ = 0
	v = kJ
	w = Y
	x = FZ
	y = aM
	z = e1
	A = FZ
	B = bf
	goto c
k4:
	ajH = m.Env.PyObject_SetItem(m, Y, FX, e1)
	a = m.M
	FY = ajH
	goto k5
k6:
	F0 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < F0 {
		goto fo
	}
	F1 = F0 + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = F1
	if F1 != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
fo:
	nK = 0
	F2 = 518
	ajI = m.G1
	ajJ = *(*int32)(unsafe.Add(a, uint32(ajI)+uint32(_consts[95])))
	e2 = Fn535(m, bf, ajJ, aM, Y, nK)
	a = m.M
	if e2 == nK {
		oH = F2
		oI = nK
		goto aD
	}
	ajK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e2)
	a = m.M
	F3 = m.G1
	ajL = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[1])))
	ajM = *(*int32)(unsafe.Add(a, uint32(F3)+uint32(_consts[95])))
	ajN = m.Env.PyDict_SetItem(m, ajL, ajM, e2)
	a = m.M
	if !(0 <= ajN) {
		F4 = 0
		v = F2
		w = Y
		x = F4
		y = aM
		z = e2
		A = F4
		B = bf
		goto c
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < F5 {
		goto fp
	}
	F6 = F5 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = F6
	if F6 != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
fp:
	F7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < F7 {
		goto fq
	}
	F8 = F7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = F8
	if F8 != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
fq:
	F9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < F9 {
		goto fr
	}
	Ga = F9 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = Ga
	if Ga != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
fr:
	Gb = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < Gb {
		goto fs
	}
	Gc = Gb + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = Gc
	if Gc != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
fs:
	ajO = m.G1
	ajP = *(*int32)(unsafe.Add(a, uint32(ajO)+uint32(_consts[82])))
	gQ = Fn530(m, ajP)
	a = m.M
	if gQ == 0 {
		e = 532
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gQ
	Gd = 532
	bg = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bg == 0 {
		la = Gd
		lb = gQ
		goto U
	}
	Ge = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < Ge {
		goto ft
	}
	Gf = Ge + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = Gf
	if Gf != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
ft:
	Gg = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Gg {
		goto k7
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = Gg + 1
k7:
	aA = Fn532(m, bg)
	a = m.M
	if aA == 0 {
		pk = Gd
		k9 = bg
		goto au
	}
	Gh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Gh {
		goto fu
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Gi
	if Gi != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
fu:
	Gj = 0
	aN = Fn536(m, Gj, aA)
	a = m.M
	if aN == 0 {
		nL = 0
		hb = 532
		hc = Gj
		hd = aA
		he = nL
		hf = nL
		hg = nL
		hh = bg
		goto D
	}
	Gk = 0
	Gl = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[96])))
	ajQ = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[58])))
	au = Fn534(m, aN, aA, Gm, Gm, Gk, ajQ)
	a = m.M
	if au == 0 {
		k0 = 532
		k1 = Gk
		k2 = aA
		k3 = 0
		k4 = aN
		k5 = bg
		goto V
	}
	if aA == bg {
		goto k8
	}
	Gn = 0
	ajR = m.G1
	ajS = m.Env.PyDict_SetItemString(m, au, ajR+84701, bg)
	a = m.M
	if !(Gn <= ajS) {
		br = 532
		bs = Gn
		bt = aA
		bu = aN
		bv = au
		bw = bg
		goto h
	}
k8:
	Go = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Go {
		goto fv
	}
	Gp = Go + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Gp
	if Gp != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
fv:
	nM = 0
	nN = 533
	c1 = m.Env.PySet_New(m, nM)
	a = m.M
	if c1 == nM {
		ab = nN
		ac = aA
		ad = aN
		ae = au
		af = nM
		goto e
	}
	Gq = 0
	ajT = m.G1
	ajU = *(*int32)(unsafe.Add(a, uint32(ajT)+uint32(_consts[243])))
	ajV = m.Env.PySet_Add(m, c1, ajU)
	a = m.M
	if !(Gq <= ajV) {
		Gr = 0
		G = nN
		H = Gq
		I = aA
		J = Gr
		K = aN
		L = au
		N = Gr
		O = c1
		goto d
	}
	ajW = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ajX = m.G11
	ajY = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(ajY)+uint32(_consts[130])))
	if ajW != ajX {
		goto k9
	}
	ajZ = m.Env.PyDict_SetItem(m, au, Gs, c1)
	a = m.M
	Gt = ajZ
la:
	if 0 <= Gt {
		goto lb
	}
	Gu = 0
	v = nN
	w = aA
	x = Gu
	y = aN
	z = au
	A = Gu
	B = c1
	goto c
k9:
	aj0 = m.Env.PyObject_SetItem(m, au, Gs, c1)
	a = m.M
	Gt = aj0
	goto la
lb:
	Gv = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < Gv {
		goto fw
	}
	Gw = Gv + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = Gw
	if Gw != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
fw:
	gR = 536
	ci = m.Env.PyDict_New(m)
	a = m.M
	if ci == 0 {
		oU = gR
		oV = aA
		oW = aN
		oX = au
		oY = 0
		goto aA
	}
	Gx = 0
	Gy = m.G1
	aj1 = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[174])))
	aj2 = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[175])))
	aj3 = m.Env.PyDict_SetItem(m, ci, aj1, aj2)
	a = m.M
	if aj3 < Gx {
		br = gR
		bs = ci
		bt = aA
		bu = aN
		bv = au
		bw = Gx
		goto h
	}
	nO = 0
	Gz = m.G1
	aj4 = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[117])))
	aj5 = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[175])))
	aj6 = m.Env.PyDict_SetItem(m, ci, aj4, aj5)
	a = m.M
	if aj6 < nO {
		br = gR
		bs = ci
		bt = aA
		bu = aN
		bv = au
		bw = nO
		goto h
	}
	im = m.G1
	aj7 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[244])))
	aj8 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[58])))
	aj9 = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[1])))
	aka = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[245])))
	e3 = Fn538(m, im+681256, 1, aj7, aj8, aj9, aka)
	a = m.M
	if e3 == 0 {
		br = gR
		bs = ci
		bt = aA
		bu = aN
		bv = au
		bw = nO
		goto h
	}
	akb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e3)+76)) = ci
	in = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < in {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = in + 1
	if in == 1073741823 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = in
	if in != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a4:
	nP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nP
	akc = m.G1
	akd = *(*int32)(unsafe.Add(a, uint32(akc)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e3
	e4 = Fn539(m, akd, b+52, -2147483647, nP)
	a = m.M
	GA = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < GA {
		goto fx
	}
	GB = GA + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = GB
	if GB != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
fx:
	if e4 == 0 {
		ab = gR
		ac = aA
		ad = aN
		ae = au
		af = nP
		goto e
	}
	ake = *(*int32)(unsafe.Add(a, uint32(au)+4))
	akf = m.G11
	akg = m.G1
	GC = *(*int32)(unsafe.Add(a, uint32(akg)+uint32(_consts[198])))
	if ake != akf {
		goto lc
	}
	akh = m.Env.PyDict_SetItem(m, au, GC, e4)
	a = m.M
	GD = akh
ld:
	if 0 <= GD {
		goto le
	}
	GE = 0
	v = gR
	w = aA
	x = GE
	y = aN
	z = au
	A = GE
	B = e4
	goto c
lc:
	aki = m.Env.PyObject_SetItem(m, au, GC, e4)
	a = m.M
	GD = aki
	goto ld
le:
	GF = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < GF {
		goto fy
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = GG
	if GG != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
fy:
	GH = 0
	akj = m.G1
	akk = *(*int32)(unsafe.Add(a, uint32(akj)+uint32(_consts[96])))
	e5 = Fn535(m, aN, akk, aA, au, GH)
	a = m.M
	if e5 == 0 {
		ab = 532
		ac = aA
		ad = aN
		ae = au
		af = GH
		goto e
	}
	akl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e5)
	a = m.M
	GI = m.G1
	akm = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[1])))
	akn = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[96])))
	ako = m.Env.PyDict_SetItem(m, akm, akn, e5)
	a = m.M
	if !(0 <= ako) {
		GJ = 0
		v = 532
		w = aA
		x = GJ
		y = aN
		z = au
		A = GJ
		B = e5
		goto c
	}
	GK = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < GK {
		goto fz
	}
	GL = GK + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = GL
	if GL != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
fz:
	GM = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < GM {
		goto fA
	}
	GN = GM + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = GN
	if GN != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
fA:
	GO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < GO {
		goto fB
	}
	GP = GO + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = GP
	if GP != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
fB:
	GQ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < GQ {
		goto fC
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = GR
	if GR != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
fC:
	akp = m.G1
	akq = *(*int32)(unsafe.Add(a, uint32(akp)+uint32(_consts[82])))
	gS = Fn530(m, akq)
	a = m.M
	if gS == 0 {
		e = 543
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gS
	nQ = 0
	GS = 543
	bh = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bh == nQ {
		N5 = GS
		N6 = gS
		N7 = nQ
		goto c9
	}
	GT = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < GT {
		goto fD
	}
	GU = GT + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = GU
	if GU != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
fD:
	GV = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < GV {
		goto lf
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = GV + 1
lf:
	aH = Fn532(m, bh)
	a = m.M
	if aH == 0 {
		pd = GS
		pe = bh
		pf = nQ
		goto av
	}
	GW = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < GW {
		goto fE
	}
	GX = GW + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = GX
	if GX != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
fE:
	GY = 0
	a4 = Fn536(m, GY, aH)
	a = m.M
	if a4 == 0 {
		N0 = 543
		N1 = bh
		N2 = aH
		N3 = GY
		goto da
	}
	GZ = 0
	G2 = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[97])))
	akr = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[58])))
	aB = Fn534(m, a4, aH, G4, G4, GZ, akr)
	a = m.M
	if aB == 0 {
		bm = 543
		bn = GZ
		bo = a4
		bp = bh
		bq = aH
		goto i
	}
	if aH == bh {
		goto lg
	}
	Ha = 0
	aks = m.G1
	akt = m.Env.PyDict_SetItemString(m, aB, aks+84701, bh)
	a = m.M
	if !(Ha <= akt) {
		br = 543
		bs = Ha
		bt = a4
		bu = bh
		bv = aH
		bw = aB
		goto h
	}
lg:
	Hb = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Hb {
		goto fF
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Hc
	if Hc != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
fF:
	nR = 0
	nS = 544
	c2 = m.Env.PySet_New(m, nR)
	a = m.M
	if c2 == nR {
		ab = nS
		ac = a4
		ad = nR
		ae = aH
		af = aB
		goto e
	}
	Hd = 0
	aku = m.G1
	akv = *(*int32)(unsafe.Add(a, uint32(aku)+uint32(_consts[246])))
	akw = m.Env.PySet_Add(m, c2, akv)
	a = m.M
	if !(Hd <= akw) {
		He = 0
		G = nS
		H = Hd
		I = a4
		J = He
		K = c2
		L = aH
		N = He
		O = aB
		goto d
	}
	akx = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aky = m.G11
	akz = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(akz)+uint32(_consts[130])))
	if akx != aky {
		goto lh
	}
	akA = m.Env.PyDict_SetItem(m, aB, Hf, c2)
	a = m.M
	Hg = akA
li:
	if 0 <= Hg {
		goto lj
	}
	Hh = 0
	v = nS
	w = a4
	x = Hh
	y = c2
	z = aH
	A = Hh
	B = aB
	goto c
lh:
	akB = m.Env.PyObject_SetItem(m, aB, Hf, c2)
	a = m.M
	Hg = akB
	goto li
lj:
	Hi = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < Hi {
		goto fG
	}
	Hj = Hi + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = Hj
	if Hj != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
fG:
	kK = 546
	c3 = m.Env.PyDict_New(m)
	a = m.M
	if c3 == 0 {
		NS = kK
		NT = a4
		NU = aH
		NV = 0
		NW = aB
		goto dc
	}
	Hk = 0
	Hl = m.G1
	akC = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[174])))
	akD = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[175])))
	akE = m.Env.PyDict_SetItem(m, c3, akC, akD)
	a = m.M
	if akE < Hk {
		oF = Hk
		goto aF
	}
	nT = 0
	Hm = m.G1
	akF = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[117])))
	akG = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[175])))
	akH = m.Env.PyDict_SetItem(m, c3, akF, akG)
	a = m.M
	if akH < nT {
		oF = nT
		goto aF
	}
	io = m.G1
	akI = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[247])))
	akJ = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[58])))
	akK = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[1])))
	akL = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[248])))
	e6 = Fn538(m, io+681272, 1, akI, akJ, akK, akL)
	a = m.M
	if e6 == 0 {
		oF = nT
		goto aF
	}
	akM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+76)) = c3
	ip = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < ip {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ip + 1
	if ip == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = ip
	if ip != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
a5:
	nU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nU
	akN = m.G1
	akO = *(*int32)(unsafe.Add(a, uint32(akN)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e6
	e7 = Fn539(m, akO, b+52, -2147483647, nU)
	a = m.M
	Hn = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < Hn {
		goto fH
	}
	Ho = Hn + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = Ho
	if Ho != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
fH:
	if e7 == 0 {
		ab = kK
		ac = a4
		ad = nU
		ae = aH
		af = aB
		goto e
	}
	akP = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	akQ = m.G11
	akR = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(akR)+uint32(_consts[198])))
	if akP != akQ {
		goto lk
	}
	akS = m.Env.PyDict_SetItem(m, aB, Hp, e7)
	a = m.M
	Hq = akS
ll:
	if 0 <= Hq {
		goto lm
	}
	Hr = 0
	v = kK
	w = a4
	x = Hr
	y = e7
	z = aH
	A = Hr
	B = aB
	goto c
lk:
	akT = m.Env.PyObject_SetItem(m, aB, Hp, e7)
	a = m.M
	Hq = akT
	goto ll
lm:
	Hs = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < Hs {
		goto fI
	}
	Ht = Hs + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = Ht
	if Ht != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
fI:
	Hu = 0
	akU = m.G1
	akV = *(*int32)(unsafe.Add(a, uint32(akU)+uint32(_consts[97])))
	e8 = Fn535(m, a4, akV, aH, aB, Hu)
	a = m.M
	if e8 == 0 {
		ab = 543
		ac = a4
		ad = Hu
		ae = aH
		af = aB
		goto e
	}
	akW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e8)
	a = m.M
	Hv = m.G1
	akX = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[1])))
	akY = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[97])))
	akZ = m.Env.PyDict_SetItem(m, akX, akY, e8)
	a = m.M
	if !(0 <= akZ) {
		Hw = 0
		v = 543
		w = a4
		x = Hw
		y = e8
		z = aH
		A = Hw
		B = aB
		goto c
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < Hx {
		goto fJ
	}
	Hy = Hx + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = Hy
	if Hy != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
fJ:
	Hz = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < Hz {
		goto fK
	}
	HA = Hz + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = HA
	if HA != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
fK:
	HB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < HB {
		goto fL
	}
	HC = HB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = HC
	if HC != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
fL:
	HD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < HD {
		goto fM
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = HE
	if HE != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
fM:
	HF = 1
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		e = 554
		d = b
		f = HF
		goto a
	}
	ak0 = m.G1
	ak1 = *(*int32)(unsafe.Add(a, uint32(ak0)+uint32(_consts[136])))
	ak2 = m.G9
	ak3 = m.Env.PyDict_SetItem(m, bi, ak1, ak2)
	a = m.M
	if ak3 < 0 {
		goto A
	}
	HG = m.G1
	ak4 = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[137])))
	ak5 = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[7])))
	ak6 = m.Env.PyDict_SetItem(m, bi, ak4, ak5)
	a = m.M
	if ak6 < 0 {
		goto A
	}
	HH = m.G1
	ak7 = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[138])))
	ak8 = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[11])))
	ak9 = m.Env.PyDict_SetItem(m, bi, ak7, ak8)
	a = m.M
	if ak9 < 0 {
		goto A
	}
	ala = m.G1
	alb = *(*int32)(unsafe.Add(a, uint32(ala)+uint32(_consts[132])))
	alc = m.G9
	ald = m.Env.PyDict_SetItem(m, bi, alb, alc)
	a = m.M
	if ald < 0 {
		goto A
	}
	ale = m.G1
	alf = *(*int32)(unsafe.Add(a, uint32(ale)+uint32(_consts[134])))
	alg = m.G9
	alh = m.Env.PyDict_SetItem(m, bi, alf, alg)
	a = m.M
	if alh < 0 {
		goto A
	}
	ali = m.G1
	alj = *(*int32)(unsafe.Add(a, uint32(ali)+uint32(_consts[130])))
	alk = m.G5
	all = m.Env.PyDict_SetItem(m, bi, alj, alk)
	a = m.M
	if all < 0 {
		goto A
	}
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		goto A
	}
	HI = 0
	HJ = 554
	HK = m.G1
	alm = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[136])))
	aln = *(*int32)(unsafe.Add(a, uint32(HK)+uint32(_consts[77])))
	alo = m.Env.PyDict_SetItem(m, bj, alm, aln)
	a = m.M
	if alo < HI {
		fy = HI
		goto B
	}
	HL = 0
	HM = m.G1
	alp = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[137])))
	alq = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[249])))
	alr = m.Env.PyDict_SetItem(m, bj, alp, alq)
	a = m.M
	if alr < HL {
		fy = HL
		goto B
	}
	HN = 0
	HO = m.G1
	als = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[138])))
	alt = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[249])))
	alu = m.Env.PyDict_SetItem(m, bj, als, alt)
	a = m.M
	if alu < HN {
		fy = HN
		goto B
	}
	HP = 0
	HQ = m.G1
	alv = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[132])))
	alw = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[77])))
	alx = m.Env.PyDict_SetItem(m, bj, alv, alw)
	a = m.M
	if alx < HP {
		fy = HP
		goto B
	}
	HR = 0
	HS = m.G1
	aly = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[134])))
	alz = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[77])))
	alA = m.Env.PyDict_SetItem(m, bj, aly, alz)
	a = m.M
	if alA < HR {
		fy = HR
		goto B
	}
	HT = 0
	HU = m.G1
	alB = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[130])))
	alC = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[131])))
	alD = m.Env.PyDict_SetItem(m, bj, alB, alC)
	a = m.M
	if alD < HT {
		fy = HT
		goto B
	}
	HV = 0
	HW = m.G1
	alE = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[117])))
	alF = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[250])))
	alG = m.Env.PyDict_SetItem(m, bj, alE, alF)
	a = m.M
	if alG < HV {
		fy = HV
		goto B
	}
	HX = 0
	iq = m.G1
	alH = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[87])))
	alI = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[58])))
	alJ = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[1])))
	alK = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[251])))
	c4 = Fn538(m, iq+681288, HX, alH, alI, alJ, alK)
	a = m.M
	if c4 == 0 {
		nV = 0
		v = HJ
		w = bj
		x = nV
		y = HX
		z = bi
		A = nV
		B = nV
		goto c
	}
	alL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+68)) = bi
	HY = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < HY {
		goto ln
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = HY + 1
ln:
	*(*int32)(unsafe.Add(a, uint32(c4)+76)) = bj
	HZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < HZ {
		goto lo
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = HZ + 1
lo:
	H0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < H0 {
		goto fN
	}
	H1 = H0 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = H1
	if H1 != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
fN:
	H2 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < H2 {
		goto fO
	}
	H3 = H2 + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = H3
	if H3 != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
fO:
	H4 = 0
	H5 = m.G1
	alM = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[1])))
	alN = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[87])))
	alO = m.Env.PyDict_SetItem(m, alM, alN, c4)
	a = m.M
	if !(H4 <= alO) {
		bY = 554
		bZ = H4
		b0 = c4
		goto l
	}
	H6 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < H6 {
		goto fP
	}
	H7 = H6 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = H7
	if H7 != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
fP:
	dH = m.Env.PyDict_New(m)
	a = m.M
	if dH == 0 {
		e = 575
		d = b
		f = HF
		goto a
	}
	H8 = m.G1
	alP = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[117])))
	alQ = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[146])))
	alR = m.Env.PyDict_SetItem(m, dH, alP, alQ)
	a = m.M
	if alR < 0 {
		goto dg
	}
	ir = m.G1
	H9 = 0
	alS = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[252])))
	alT = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[58])))
	alU = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[1])))
	alV = *(*int32)(unsafe.Add(a, uint32(ir)+uint32(_consts[253])))
	dI = Fn538(m, ir+681304, H9, alS, alT, alU, alV)
	a = m.M
	if dI == H9 {
		goto dg
	}
	alW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+76)) = dH
	is = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < is {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = is + 1
	if is == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = is
	if is != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
a6:
	nW = 0
	Ia = m.G1
	alX = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[1])))
	alY = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[252])))
	alZ = m.Env.PyDict_SetItem(m, alX, alY, dI)
	a = m.M
	if !(nW <= alZ) {
		Pv = 575
		Pw = dI
		Px = 0
		Py = nW
		goto hF
	}
	Ib = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < Ib {
		goto fQ
	}
	Ic = Ib + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = Ic
	if Ic != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
fQ:
	al0 = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al0
	nX = 1
	a5 = m.Env.PyTuple_FromArray(m, b+48, nX)
	a = m.M
	if a5 == 0 {
		e = 583
		d = b
		f = nX
		goto a
	}
	Id = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Id {
		goto lp
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = Id + 1
lp:
	kL = 583
	T = Fn532(m, a5)
	a = m.M
	if T == 0 {
		nY = 0
		v = kL
		w = a5
		x = nY
		y = nY
		z = nY
		A = nW
		B = a5
		goto c
	}
	Ie = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Ie {
		goto fR
	}
	If = Ie + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = If
	if If != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
fR:
	nZ = 0
	Z = Fn536(m, nZ, T)
	a = m.M
	if Z == nZ {
		ND = kL
		NE = a5
		NF = nZ
		NG = T
		goto dh
	}
	n0 = 0
	Ig = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[88])))
	al1 = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[58])))
	E = Fn534(m, Z, T, Ih, Ih, n0, al1)
	a = m.M
	if E == n0 {
		Nx = kL
		Ny = n0
		Nz = a5
		NA = T
		NB = Z
		goto di
	}
	if T == a5 {
		goto lq
	}
	al2 = m.G1
	al3 = m.Env.PyDict_SetItemString(m, E, al2+84701, a5)
	a = m.M
	if al3 < 0 {
		ab = kL
		ac = a5
		ad = E
		ae = T
		af = Z
		goto e
	}
lq:
	Ii = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Ii {
		goto fS
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = Ij
	if Ij != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
fS:
	cj = m.Env.PyDict_New(m)
	a = m.M
	if cj == 0 {
		Ik = 0
		bx = 584
		by = b
		bz = Ik
		bA = E
		bB = T
		bC = Ik
		bD = Z
		goto j
	}
	Il = 0
	n1 = 584
	Im = m.G1
	al4 = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[154])))
	al5 = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[155])))
	al6 = m.Env.PyDict_SetItem(m, cj, al4, al5)
	a = m.M
	if al6 < Il {
		br = n1
		bs = Il
		bt = cj
		bu = E
		bv = T
		bw = Z
		goto h
	}
	In = m.G1
	al7 = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[117])))
	al8 = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[146])))
	al9 = m.Env.PyDict_SetItem(m, cj, al7, al8)
	a = m.M
	if al9 < 0 {
		ab = n1
		ac = cj
		ad = E
		ae = T
		af = Z
		goto e
	}
	it = m.G1
	ama = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[254])))
	amb = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[58])))
	amc = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[1])))
	amd = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[255])))
	dJ = Fn538(m, it+681320, 2, ama, amb, amc, amd)
	a = m.M
	if dJ == 0 {
		ab = n1
		ac = cj
		ad = E
		ae = T
		af = Z
		goto e
	}
	ame = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+76)) = cj
	iu = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iu {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = iu + 1
	if iu == 1073741823 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = iu
	if iu != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a7:
	e9 = Fn541(m, dJ)
	a = m.M
	if e9 == 0 {
		g4 = 584
		g5 = dJ
		g6 = E
		g7 = T
		g8 = Z
		goto G
	}
	Io = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < Io {
		goto fT
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = Ip
	if Ip != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
fT:
	amf = *(*int32)(unsafe.Add(a, uint32(E)+4))
	amg = m.G11
	amh = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(amh)+uint32(_consts[158])))
	if amf != amg {
		goto lr
	}
	ami = m.Env.PyDict_SetItem(m, E, Iq, e9)
	a = m.M
	Ir = ami
ls:
	Is = 0
	if Is <= Ir {
		goto lt
	}
	v = 584
	w = e9
	x = 0
	y = E
	z = T
	A = Is
	B = Z
	goto c
lr:
	amj = m.Env.PyObject_SetItem(m, E, Iq, e9)
	a = m.M
	Ir = amj
	goto ls
lt:
	It = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < It {
		goto fU
	}
	Iu = It + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = Iu
	if Iu != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
fU:
	c5 = m.Env.PyDict_New(m)
	a = m.M
	if c5 == 0 {
		Iv = 0
		bx = 588
		by = b
		bz = Iv
		bA = E
		bB = T
		bC = Iv
		bD = Z
		goto j
	}
	Iw = 588
	Ix = m.G1
	amk = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[117])))
	aml = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[159])))
	amm = m.Env.PyDict_SetItem(m, c5, amk, aml)
	a = m.M
	if amm < 0 {
		ab = Iw
		ac = c5
		ad = E
		ae = T
		af = Z
		goto e
	}
	iv = m.G1
	amn = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[256])))
	amo = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[58])))
	amp = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[1])))
	amq = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[257])))
	dK = Fn538(m, iv+681336, 2, amn, amo, amp, amq)
	a = m.M
	if dK == 0 {
		ab = Iw
		ac = c5
		ad = E
		ae = T
		af = Z
		goto e
	}
	amr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+76)) = c5
	iw = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < iw {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = iw + 1
	if iw == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = iw
	if iw != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
a8:
	fa = Fn541(m, dK)
	a = m.M
	if fa == 0 {
		g4 = 588
		g5 = dK
		g6 = E
		g7 = T
		g8 = Z
		goto G
	}
	Iy = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < Iy {
		goto fV
	}
	Iz = Iy + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Iz
	if Iz != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
fV:
	ams = *(*int32)(unsafe.Add(a, uint32(E)+4))
	amt = m.G11
	amu = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(amu)+uint32(_consts[162])))
	if ams != amt {
		goto lu
	}
	amv = m.Env.PyDict_SetItem(m, E, IA, fa)
	a = m.M
	IB = amv
lv:
	IC = 0
	if IC <= IB {
		goto lw
	}
	v = 588
	w = fa
	x = 0
	y = E
	z = T
	A = IC
	B = Z
	goto c
lu:
	amw = m.Env.PyObject_SetItem(m, E, IA, fa)
	a = m.M
	IB = amw
	goto lv
lw:
	ID = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < ID {
		goto fW
	}
	IE = ID + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = IE
	if IE != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
fW:
	ck = m.Env.PyDict_New(m)
	a = m.M
	if ck == 0 {
		IF = 0
		bx = 596
		by = b
		bz = IF
		bA = E
		bB = T
		bC = IF
		bD = Z
		goto j
	}
	IG = 0
	n2 = 596
	IH = m.G1
	amx = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[163])))
	amy = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[258])))
	amz = m.Env.PyDict_SetItem(m, ck, amx, amy)
	a = m.M
	if amz < IG {
		br = n2
		bs = IG
		bt = ck
		bu = E
		bv = T
		bw = Z
		goto h
	}
	II = m.G1
	amA = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[117])))
	amB = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[60])))
	amC = m.Env.PyDict_SetItem(m, ck, amA, amB)
	a = m.M
	if amC < 0 {
		ab = n2
		ac = ck
		ad = E
		ae = T
		af = Z
		goto e
	}
	ix = m.G1
	amD = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[259])))
	amE = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[58])))
	amF = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[1])))
	amG = *(*int32)(unsafe.Add(a, uint32(ix)+uint32(_consts[260])))
	dL = Fn538(m, ix+681352, 2, amD, amE, amF, amG)
	a = m.M
	if dL == 0 {
		ab = n2
		ac = ck
		ad = E
		ae = T
		af = Z
		goto e
	}
	amH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+76)) = ck
	iy = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iy {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = iy + 1
	if iy == 1073741823 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = iy
	if iy != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
a9:
	fb = Fn541(m, dL)
	a = m.M
	if fb == 0 {
		g4 = 596
		g5 = dL
		g6 = E
		g7 = T
		g8 = Z
		goto G
	}
	IJ = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < IJ {
		goto fX
	}
	IK = IJ + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = IK
	if IK != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
fX:
	amI = *(*int32)(unsafe.Add(a, uint32(E)+4))
	amJ = m.G11
	amK = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(amK)+uint32(_consts[171])))
	if amI != amJ {
		goto lx
	}
	amL = m.Env.PyDict_SetItem(m, E, IL, fb)
	a = m.M
	IM = amL
ly:
	IN = 0
	if IN <= IM {
		goto lz
	}
	v = 596
	w = fb
	x = 0
	y = E
	z = T
	A = IN
	B = Z
	goto c
lx:
	amM = m.Env.PyObject_SetItem(m, E, IL, fb)
	a = m.M
	IM = amM
	goto ly
lz:
	IO = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < IO {
		goto fY
	}
	IP = IO + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = IP
	if IP != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
fY:
	amN = m.G1
	amO = *(*int32)(unsafe.Add(a, uint32(amN)+uint32(_consts[88])))
	fc = Fn535(m, Z, amO, T, E, 0)
	a = m.M
	if fc == 0 {
		oJ = 583
		oK = E
		oL = T
		oM = Z
		goto aC
	}
	amP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fc)
	a = m.M
	IQ = 0
	IR = m.G1
	amQ = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[1])))
	amR = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[88])))
	amS = m.Env.PyDict_SetItem(m, amQ, amR, fc)
	a = m.M
	if !(IQ <= amS) {
		Np = 583
		Nq = fc
		Nr = IQ
		Ns = E
		Nt = T
		Nu = Z
		goto dj
	}
	IS = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < IS {
		goto fZ
	}
	IT = IS + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = IT
	if IT != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
fZ:
	IU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < IU {
		goto f0
	}
	IV = IU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = IV
	if IV != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f0:
	IW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < IW {
		goto f1
	}
	IX = IW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = IX
	if IX != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
f1:
	IY = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < IY {
		goto f2
	}
	IZ = IY + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = IZ
	if IZ != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
f2:
	amT = m.G1
	amU = *(*int32)(unsafe.Add(a, uint32(amT)+uint32(_consts[41])))
	gT = Fn530(m, amU)
	a = m.M
	if gT == 0 {
		e = 601
		d = b
		f = nX
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gT
	a6 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a6 == 0 {
		Nm = 601
		Nn = gT
		goto dk
	}
	I0 = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < I0 {
		goto f3
	}
	I1 = I0 + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = I1
	if I1 != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
f3:
	I2 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < I2 {
		goto lA
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = I2 + 1
lA:
	D = Fn532(m, a6)
	a = m.M
	if D == 0 {
		bY = 601
		bZ = a6
		b0 = a6
		goto l
	}
	I3 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < I3 {
		goto f4
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = I4
	if I4 != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
f4:
	I5 = 601
	P = Fn536(m, 0, D)
	a = m.M
	if P != 0 {
		goto ia
	}
	I6 = I5
	I7 = 0
	I8 = D
	I9 = a6
	goto h9
dm:
	Jf = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < Jf {
		goto f5
	}
	Jg = Jf + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = Jg
	if Jg != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
f5:
	amY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	amZ = m.G11
	Jh = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[261])))
	Jj = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[140])))
	if amY != amZ {
		goto lB
	}
	am0 = m.Env.PyDict_SetItem(m, u, Jj, Ji)
	a = m.M
	Jk = am0
lC:
	n3 = 0
	if n3 <= Jk {
		goto lD
	}
	Nj = 602
	Nk = n3
	goto dl
lB:
	am1 = m.Env.PyObject_SetItem(m, u, Jj, Ji)
	a = m.M
	Jk = am1
	goto lC
lD:
	n4 = 604
	c6 = m.Env.PyDict_New(m)
	a = m.M
	if c6 == 0 {
		ab = n4
		ac = u
		ad = D
		ae = P
		af = n3
		goto e
	}
	Jl = 0
	Jm = m.G1
	am2 = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[262])))
	am3 = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[60])))
	am4 = m.Env.PyDict_SetItem(m, c6, am2, am3)
	a = m.M
	if am4 < Jl {
		oC = Jl
		goto aG
	}
	Jn = 0
	Jo = m.G1
	am5 = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[263])))
	am6 = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[60])))
	am7 = m.Env.PyDict_SetItem(m, c6, am5, am6)
	a = m.M
	if am7 < Jn {
		oC = Jn
		goto aG
	}
	n5 = 0
	iz = m.G1
	am8 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[264])))
	am9 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[58])))
	ana = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[1])))
	anb = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[265])))
	c7 = Fn538(m, iz+681368, n5, am8, am9, ana, anb)
	a = m.M
	if c7 == n5 {
		oC = n5
		goto aG
	}
	anc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+76)) = c6
	iA = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < iA {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = iA + 1
	if iA == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = iA
	if iA != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
ba:
	and = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ane = m.G11
	anf = m.G1
	Jp = *(*int32)(unsafe.Add(a, uint32(anf)+uint32(_consts[149])))
	if and != ane {
		goto lE
	}
	ang = m.Env.PyDict_SetItem(m, u, Jp, c7)
	a = m.M
	Jq = ang
lF:
	if 0 <= Jq {
		goto lG
	}
	iB = 0
	h = n4
	i = c7
	j = iB
	g = u
	k = iB
	l = iB
	n = D
	o = P
	p = iB
	q = iB
	goto b
lE:
	anh = m.Env.PyObject_SetItem(m, u, Jp, c7)
	a = m.M
	Jq = anh
	goto lF
lG:
	Jr = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Jr {
		goto f6
	}
	Js = Jr + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = Js
	if Js != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
f6:
	iC = 608
	cl = m.Env.PyDict_New(m)
	a = m.M
	if cl == 0 {
		jc = iC
		goto L
	}
	Jt = 0
	Ju = m.G1
	ani = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[266])))
	anj = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[25])))
	ank = m.Env.PyDict_SetItem(m, cl, ani, anj)
	a = m.M
	if ank < Jt {
		br = iC
		bs = cl
		bt = u
		bu = D
		bv = P
		bw = Jt
		goto h
	}
	Jv = 0
	Jw = m.G1
	anl = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[117])))
	anm = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[77])))
	ann = m.Env.PyDict_SetItem(m, cl, anl, anm)
	a = m.M
	if ann < Jv {
		br = iC
		bs = cl
		bt = u
		bu = D
		bv = P
		bw = Jv
		goto h
	}
	n6 = 0
	iD = m.G1
	ano = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[267])))
	anp = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[58])))
	anq = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[1])))
	anr = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[268])))
	c8 = Fn538(m, iD+681384, n6, ano, anp, anq, anr)
	a = m.M
	if c8 == n6 {
		br = iC
		bs = cl
		bt = u
		bu = D
		bv = P
		bw = n6
		goto h
	}
	ans = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+76)) = cl
	iE = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iE {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = iE + 1
	if iE == 1073741823 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = iE
	if iE != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bb:
	ant = *(*int32)(unsafe.Add(a, uint32(u)+4))
	anu = m.G11
	anv = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(anv)+uint32(_consts[269])))
	if ant != anu {
		goto lH
	}
	anw = m.Env.PyDict_SetItem(m, u, Jx, c8)
	a = m.M
	Jy = anw
lI:
	if 0 <= Jy {
		goto lJ
	}
	Jz = 0
	v = iC
	w = u
	x = Jz
	y = D
	z = P
	A = Jz
	B = c8
	goto c
lH:
	anx = m.Env.PyObject_SetItem(m, u, Jx, c8)
	a = m.M
	Jy = anx
	goto lI
lJ:
	JA = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < JA {
		goto f7
	}
	JB = JA + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = JB
	if JB != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
f7:
	gU = 611
	cm = m.Env.PyDict_New(m)
	a = m.M
	if cm == 0 {
		jc = gU
		goto L
	}
	JC = 0
	JD = m.G1
	anz = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[154])))
	anA = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[155])))
	anB = m.Env.PyDict_SetItem(m, cm, anz, anA)
	a = m.M
	if anB < JC {
		br = gU
		bs = JC
		bt = u
		bu = D
		bv = P
		bw = cm
		goto h
	}
	JE = m.G1
	anC = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[117])))
	anD = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[146])))
	anE = m.Env.PyDict_SetItem(m, cm, anC, anD)
	a = m.M
	if anE < 0 {
		ab = gU
		ac = u
		ad = D
		ae = P
		af = cm
		goto e
	}
	iF = m.G1
	anF = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[270])))
	anG = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[58])))
	anH = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[1])))
	anI = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[271])))
	dM = Fn538(m, iF+681400, 2, anF, anG, anH, anI)
	a = m.M
	if dM == 0 {
		ab = gU
		ac = u
		ad = D
		ae = P
		af = cm
		goto e
	}
	anJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+76)) = cm
	iG = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iG {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = iG + 1
	if iG == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = iG
	if iG != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bc:
	fd = Fn541(m, dM)
	a = m.M
	if fd == 0 {
		oA = gU
		oB = dM
		goto aH
	}
	JF = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < JF {
		goto f8
	}
	JG = JF + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = JG
	if JG != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
f8:
	anK = *(*int32)(unsafe.Add(a, uint32(u)+4))
	anL = m.G11
	anM = m.G1
	JH = *(*int32)(unsafe.Add(a, uint32(anM)+uint32(_consts[158])))
	if anK != anL {
		goto lK
	}
	anN = m.Env.PyDict_SetItem(m, u, JH, fd)
	a = m.M
	JI = anN
lL:
	if 0 <= JI {
		goto lM
	}
	JJ = 0
	v = gU
	w = u
	x = JJ
	y = D
	z = P
	A = JJ
	B = fd
	goto c
lK:
	anO = m.Env.PyObject_SetItem(m, u, JH, fd)
	a = m.M
	JI = anO
	goto lL
lM:
	JK = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < JK {
		goto f9
	}
	JL = JK + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = JL
	if JL != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
f9:
	iH = 615
	c9 = m.Env.PyDict_New(m)
	a = m.M
	if c9 == 0 {
		jc = iH
		goto L
	}
	JM = m.G1
	anP = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[117])))
	anQ = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[159])))
	anR = m.Env.PyDict_SetItem(m, c9, anP, anQ)
	a = m.M
	if anR < 0 {
		ab = iH
		ac = u
		ad = D
		ae = P
		af = c9
		goto e
	}
	iI = m.G1
	anS = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[272])))
	anT = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[58])))
	anU = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[1])))
	anV = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[273])))
	dN = Fn538(m, iI+681416, 2, anS, anT, anU, anV)
	a = m.M
	if dN == 0 {
		ab = iH
		ac = u
		ad = D
		ae = P
		af = c9
		goto e
	}
	anW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+76)) = c9
	iJ = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < iJ {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = iJ + 1
	if iJ == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = iJ
	if iJ != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bd:
	fe = Fn541(m, dN)
	a = m.M
	if fe == 0 {
		oA = iH
		oB = dN
		goto aH
	}
	JN = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < JN {
		goto ga
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = JO
	if JO != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
ga:
	anX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	anY = m.G11
	anZ = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(anZ)+uint32(_consts[162])))
	if anX != anY {
		goto lN
	}
	an0 = m.Env.PyDict_SetItem(m, u, JP, fe)
	a = m.M
	JQ = an0
lO:
	if 0 <= JQ {
		goto lP
	}
	JR = 0
	v = iH
	w = u
	x = JR
	y = D
	z = P
	A = JR
	B = fe
	goto c
lN:
	an1 = m.Env.PyObject_SetItem(m, u, JP, fe)
	a = m.M
	JQ = an1
	goto lO
lP:
	JS = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < JS {
		goto gb
	}
	JT = JS + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = JT
	if JT != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
gb:
	gV = 621
	cn = m.Env.PyDict_New(m)
	a = m.M
	if cn == 0 {
		jc = gV
		goto L
	}
	JU = 0
	JV = m.G1
	an2 = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[163])))
	an3 = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[25])))
	an4 = m.Env.PyDict_SetItem(m, cn, an2, an3)
	a = m.M
	if an4 < JU {
		br = gV
		bs = JU
		bt = u
		bu = D
		bv = P
		bw = cn
		goto h
	}
	JW = m.G1
	an5 = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[117])))
	an6 = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[274])))
	an7 = m.Env.PyDict_SetItem(m, cn, an5, an6)
	a = m.M
	if an7 < 0 {
		ab = gV
		ac = u
		ad = D
		ae = P
		af = cn
		goto e
	}
	iK = m.G1
	an8 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[275])))
	an9 = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[58])))
	aoa = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[1])))
	aob = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[276])))
	dO = Fn538(m, iK+681432, 2, an8, an9, aoa, aob)
	a = m.M
	if dO == 0 {
		ab = gV
		ac = u
		ad = D
		ae = P
		af = cn
		goto e
	}
	aoc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+76)) = cn
	iL = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iL {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = iL + 1
	if iL == 1073741823 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = iL
	if iL != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
be:
	ff = Fn541(m, dO)
	a = m.M
	if ff == 0 {
		oA = gV
		oB = dO
		goto aH
	}
	JX = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < JX {
		goto gc
	}
	JY = JX + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = JY
	if JY != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
gc:
	aod = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aoe = m.G11
	aof = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(aof)+uint32(_consts[171])))
	if aod != aoe {
		goto lQ
	}
	aog = m.Env.PyDict_SetItem(m, u, JZ, ff)
	a = m.M
	J0 = aog
lR:
	if 0 <= J0 {
		goto lS
	}
	J1 = 0
	v = gV
	w = u
	x = J1
	y = D
	z = P
	A = J1
	B = ff
	goto c
lQ:
	aoh = m.Env.PyObject_SetItem(m, u, JZ, ff)
	a = m.M
	J0 = aoh
	goto lR
lS:
	J2 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < J2 {
		goto gd
	}
	J3 = J2 + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = J3
	if J3 != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
gd:
	kM = 628
	da = m.Env.PyDict_New(m)
	a = m.M
	if da == 0 {
		jc = kM
		goto L
	}
	J4 = 0
	J5 = m.G1
	aoi = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[117])))
	aoj = *(*int32)(unsafe.Add(a, uint32(J5)+uint32(_consts[60])))
	aok = m.Env.PyDict_SetItem(m, da, aoi, aoj)
	a = m.M
	if aok < J4 {
		br = kM
		bs = J4
		bt = u
		bu = D
		bv = P
		bw = da
		goto h
	}
	n7 = 0
	iM = m.G1
	aol = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[277])))
	aom = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[58])))
	aon = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[1])))
	aoo = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[278])))
	db = Fn538(m, iM+681448, n7, aol, aom, aon, aoo)
	a = m.M
	if db == n7 {
		br = kM
		bs = n7
		bt = u
		bu = D
		bv = P
		bw = da
		goto h
	}
	aop = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+76)) = da
	iN = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < iN {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = iN + 1
	if iN == 1073741823 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = iN
	if iN != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bf:
	aoq = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aor = m.G11
	aos = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(aos)+uint32(_consts[279])))
	if aoq != aor {
		goto lT
	}
	aot = m.Env.PyDict_SetItem(m, u, J6, db)
	a = m.M
	J7 = aot
lU:
	if 0 <= J7 {
		goto lV
	}
	iO = 0
	h = kM
	i = db
	j = iO
	g = u
	k = iO
	l = iO
	n = D
	o = P
	p = iO
	q = iO
	goto b
lT:
	aou = m.Env.PyObject_SetItem(m, u, J6, db)
	a = m.M
	J7 = aou
	goto lU
lV:
	J8 = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < J8 {
		goto ge
	}
	J9 = J8 + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = J9
	if J9 != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
ge:
	n8 = 0
	Ka = 601
	aov = m.G1
	aow = *(*int32)(unsafe.Add(a, uint32(aov)+uint32(_consts[81])))
	fg = Fn535(m, P, aow, D, u, n8)
	a = m.M
	if fg == n8 {
		ab = Ka
		ac = u
		ad = D
		ae = P
		af = n8
		goto e
	}
	aox = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fg)
	a = m.M
	Kb = m.G1
	aoy = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[1])))
	aoz = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[81])))
	aoA = m.Env.PyDict_SetItem(m, aoy, aoz, fg)
	a = m.M
	if !(0 <= aoA) {
		iP = 0
		h = Ka
		i = fg
		j = iP
		g = u
		k = iP
		l = iP
		n = D
		o = P
		p = iP
		q = iP
		goto b
	}
	Kc = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < Kc {
		goto gf
	}
	Kd = Kc + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = Kd
	if Kd != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
gf:
	Ke = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Ke {
		goto gg
	}
	Kf = Ke + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Kf
	if Kf != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
gg:
	Kg = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Kg {
		goto gh
	}
	Kh = Kg + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Kh
	if Kh != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
gh:
	Ki = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Ki {
		goto gi
	}
	Kj = Ki + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = Kj
	if Kj != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
gi:
	aoB = m.G1
	aoC = *(*int32)(unsafe.Add(a, uint32(aoB)+uint32(_consts[22])))
	gW = Fn530(m, aoC)
	a = m.M
	if gW == 0 {
		e = 632
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gW
	Kk = 632
	a7 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a7 == 0 {
		la = Kk
		lb = gW
		goto U
	}
	Kl = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < Kl {
		goto gj
	}
	Km = Kl + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = Km
	if Km != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
gj:
	Kn = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Kn {
		goto lW
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = Kn + 1
lW:
	ax = Fn532(m, a7)
	a = m.M
	if ax == 0 {
		n9 = 0
		bx = Kk
		by = b
		bz = n9
		bA = a7
		bB = a7
		bC = n9
		bD = n9
		goto j
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Ko {
		goto gk
	}
	Kp = Ko + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = Kp
	if Kp != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
gk:
	Kq = 0
	aI = Fn536(m, Kq, ax)
	a = m.M
	if aI == 0 {
		oa = 0
		v = 632
		w = ax
		x = oa
		y = oa
		z = a7
		A = oa
		B = Kq
		goto c
	}
	Kr = 0
	Ks = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[89])))
	aoD = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[58])))
	R = Fn534(m, aI, ax, Kt, Kt, Kr, aoD)
	a = m.M
	if R == 0 {
		Ku = 0
		v = 632
		w = ax
		x = Ku
		y = aI
		z = a7
		A = Ku
		B = Kr
		goto c
	}
	if ax == a7 {
		goto lX
	}
	aoE = m.G1
	aoF = m.Env.PyDict_SetItemString(m, R, aoE+84701, a7)
	a = m.M
	if !(0 <= aoF) {
		ob = 0
		G = 632
		H = R
		I = ax
		J = ob
		K = aI
		L = a7
		N = ob
		O = ob
		goto d
	}
lX:
	Kv = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Kv {
		goto gl
	}
	Kw = Kv + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = Kw
	if Kw != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
gl:
	aoG = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aoH = m.G11
	Kx = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[4])))
	Kz = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[140])))
	if aoG != aoH {
		goto lY
	}
	aoI = m.Env.PyDict_SetItem(m, R, Kz, Ky)
	a = m.M
	KA = aoI
lZ:
	oc = 0
	if oc <= KA {
		goto l0
	}
	pR = 633
	pS = R
	pT = ax
	pU = aI
	pV = oc
	goto aj
lY:
	aoJ = m.Env.PyObject_SetItem(m, R, Kz, Ky)
	a = m.M
	KA = aoJ
	goto lZ
l0:
	kN = 635
	dc = m.Env.PyDict_New(m)
	a = m.M
	if dc == 0 {
		bm = kN
		bn = R
		bo = ax
		bp = aI
		bq = oc
		goto i
	}
	KB = m.G1
	aoK = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[154])))
	aoL = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[155])))
	aoM = m.Env.PyDict_SetItem(m, dc, aoK, aoL)
	a = m.M
	if aoM < 0 {
		goto bg
	}
	KC = m.G1
	aoN = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[117])))
	aoO = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[146])))
	aoP = m.Env.PyDict_SetItem(m, dc, aoN, aoO)
	a = m.M
	if aoP < 0 {
		goto bg
	}
	iQ = m.G1
	aoQ = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[280])))
	aoR = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[58])))
	aoS = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[1])))
	aoT = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[281])))
	dP = Fn538(m, iQ+681464, 2, aoQ, aoR, aoS, aoT)
	a = m.M
	if dP == 0 {
		goto bg
	}
	aoU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+76)) = dc
	iR = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < iR {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = iR + 1
	if iR == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = iR
	if iR != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bh:
	fh = Fn541(m, dP)
	a = m.M
	if fh == 0 {
		ow = kN
		ox = dP
		goto bi
	}
	KD = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < KD {
		goto gm
	}
	KE = KD + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = KE
	if KE != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
gm:
	aoV = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aoW = m.G11
	aoX = m.G1
	KF = *(*int32)(unsafe.Add(a, uint32(aoX)+uint32(_consts[158])))
	if aoV != aoW {
		goto l1
	}
	aoY = m.Env.PyDict_SetItem(m, R, KF, fh)
	a = m.M
	KG = aoY
l2:
	if 0 <= KG {
		goto l3
	}
	od = 0
	G = kN
	H = R
	I = ax
	J = od
	K = aI
	L = fh
	N = od
	O = od
	goto d
bg:
	oy = 0
	G = kN
	H = R
	I = ax
	J = oy
	K = aI
	L = dc
	N = oy
	O = oy
	goto d
bi:
	d2 = ow
	d3 = R
	d4 = ax
	d5 = aI
	d6 = 0
	d7 = ox
	goto t
l1:
	aoZ = m.Env.PyObject_SetItem(m, R, KF, fh)
	a = m.M
	KG = aoZ
	goto l2
l3:
	KH = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < KH {
		goto gn
	}
	KI = KH + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = KI
	if KI != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
gn:
	kO = 639
	dQ = m.Env.PyDict_New(m)
	a = m.M
	if dQ == 0 {
		Nh = kO
		goto gp
	}
	KJ = m.G1
	ao0 = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[117])))
	ao1 = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[159])))
	ao2 = m.Env.PyDict_SetItem(m, dQ, ao0, ao1)
	a = m.M
	if ao2 < 0 {
		goto gq
	}
	iS = m.G1
	ao3 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[282])))
	ao4 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[58])))
	ao5 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[1])))
	ao6 = *(*int32)(unsafe.Add(a, uint32(iS)+uint32(_consts[283])))
	dR = Fn538(m, iS+681480, 2, ao3, ao4, ao5, ao6)
	a = m.M
	if dR == 0 {
		goto gq
	}
	ao7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+76)) = dQ
	iT = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < iT {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = iT + 1
	if iT == 1073741823 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = iT
	if iT != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bj:
	fi = Fn541(m, dR)
	a = m.M
	if fi == 0 {
		ow = kO
		ox = dR
		goto bi
	}
	KK = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < KK {
		goto gr
	}
	KL = KK + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = KL
	if KL != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
gr:
	ao8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	ao9 = m.G11
	apa = m.G1
	KM = *(*int32)(unsafe.Add(a, uint32(apa)+uint32(_consts[162])))
	if ao8 != ao9 {
		goto l4
	}
	apb = m.Env.PyDict_SetItem(m, R, KM, fi)
	a = m.M
	KN = apb
l5:
	if 0 <= KN {
		goto l6
	}
	oe = 0
	G = kO
	H = R
	I = ax
	J = oe
	K = aI
	L = fi
	N = oe
	O = oe
	goto d
gp:
	pR = Nh
	pS = R
	pT = ax
	pU = aI
	pV = 0
	goto aj
gq:
	ov = 0
	G = kO
	H = R
	I = ax
	J = ov
	K = aI
	L = dQ
	N = ov
	O = ov
	goto d
l4:
	apc = m.Env.PyObject_SetItem(m, R, KM, fi)
	a = m.M
	KN = apc
	goto l5
l6:
	KO = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < KO {
		goto gs
	}
	KP = KO + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = KP
	if KP != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
gs:
	kP = 643
	dd = m.Env.PyDict_New(m)
	a = m.M
	if dd == 0 {
		Nh = kP
		goto gp
	}
	KQ = m.G1
	apd = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[163])))
	ape = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[284])))
	apf = m.Env.PyDict_SetItem(m, dd, apd, ape)
	a = m.M
	if apf < 0 {
		goto bk
	}
	KR = m.G1
	apg = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[117])))
	aph = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[285])))
	api = m.Env.PyDict_SetItem(m, dd, apg, aph)
	a = m.M
	if api < 0 {
		goto bk
	}
	iU = m.G1
	apj = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[286])))
	apk = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[58])))
	apl = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[1])))
	apm = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[287])))
	dS = Fn538(m, iU+681496, 2, apj, apk, apl, apm)
	a = m.M
	if dS == 0 {
		goto bk
	}
	apn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+76)) = dd
	iV = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < iV {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = iV + 1
	if iV == 1073741823 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = iV
	if iV != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bl:
	fj = Fn541(m, dS)
	a = m.M
	if fj == 0 {
		ow = kP
		ox = dS
		goto bi
	}
	KS = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < KS {
		goto gt
	}
	KT = KS + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = KT
	if KT != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
gt:
	apo = *(*int32)(unsafe.Add(a, uint32(R)+4))
	app = m.G11
	apq = m.G1
	KU = *(*int32)(unsafe.Add(a, uint32(apq)+uint32(_consts[171])))
	if apo != app {
		goto l7
	}
	apr = m.Env.PyDict_SetItem(m, R, KU, fj)
	a = m.M
	KV = apr
l8:
	if 0 <= KV {
		goto l9
	}
	of = 0
	G = kP
	H = R
	I = ax
	J = of
	K = aI
	L = fj
	N = of
	O = of
	goto d
bk:
	ou = 0
	G = kP
	H = R
	I = ax
	J = ou
	K = aI
	L = dd
	N = ou
	O = ou
	goto d
l7:
	aps = m.Env.PyObject_SetItem(m, R, KU, fj)
	a = m.M
	KV = aps
	goto l8
l9:
	KW = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < KW {
		goto gu
	}
	KX = KW + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = KX
	if KX != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
gu:
	apt = m.G1
	apu = *(*int32)(unsafe.Add(a, uint32(apt)+uint32(_consts[89])))
	fk = Fn535(m, aI, apu, ax, R, 0)
	a = m.M
	if fk != 0 {
		goto ma
	}
	Nd = 632
	Ne = R
	Nf = ax
	Ng = aI
mb:
	kT = 0
	G = Nd
	H = Ne
	I = Nf
	J = kT
	K = Ng
	L = kT
	N = kT
	O = kT
	goto d
ma:
	apv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fk)
	a = m.M
	KY = m.G1
	apw = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[1])))
	apx = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[89])))
	apy = m.Env.PyDict_SetItem(m, apw, apx, fk)
	a = m.M
	if !(0 <= apy) {
		og = 0
		G = 632
		H = R
		I = ax
		J = og
		K = aI
		L = fk
		N = og
		O = og
		goto d
	}
	KZ = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < KZ {
		goto gv
	}
	K0 = KZ + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = K0
	if K0 != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
gv:
	K1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < K1 {
		goto gw
	}
	K2 = K1 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = K2
	if K2 != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
gw:
	K3 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < K3 {
		goto gx
	}
	K4 = K3 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = K4
	if K4 != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
gx:
	K5 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < K5 {
		goto gy
	}
	K6 = K5 + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = K6
	if K6 != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
gy:
	apz = m.G1
	apA = *(*int32)(unsafe.Add(a, uint32(apz)+uint32(_consts[22])))
	gX = Fn530(m, apA)
	a = m.M
	if gX == 0 {
		e = 656
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gX
	K7 = 656
	bk = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bk == 0 {
		iW = 0
		v = K7
		w = gX
		x = iW
		y = iW
		z = iW
		A = iW
		B = iW
		goto c
	}
	K8 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < K8 {
		goto gz
	}
	K9 = K8 + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = K9
	if K9 != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
gz:
	La = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < La {
		goto mc
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = La + 1
mc:
	ag = Fn532(m, bk)
	a = m.M
	if ag == 0 {
		kQ = 0
		Ot = K7
		Ou = kQ
		ph = bk
		Ov = kQ
		Ow = kQ
		Ox = kQ
		goto c2
	}
	Lb = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Lb {
		goto gA
	}
	Lc = Lb + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Lc
	if Lc != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
gA:
	Ld = 0
	ay = Fn536(m, Ld, ag)
	a = m.M
	if ay == 0 {
		lm = 656
		ln = ag
		lo = Ld
		lp = 0
		lq = bk
		goto Q
	}
	Le = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[90])))
	apB = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[58])))
	F = Fn534(m, ay, ag, Lf, Lf, 0, apB)
	a = m.M
	if F == 0 {
		Nd = 656
		Ne = ag
		Nf = ay
		Ng = bk
		goto mb
	}
	if ag == bk {
		goto md
	}
	apC = m.G1
	apD = m.Env.PyDict_SetItemString(m, F, apC+84701, bk)
	a = m.M
	if apD < 0 {
		Nc = bk
		goto gB
	}
md:
	Lg = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Lg {
		goto gC
	}
	Lh = Lg + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Lh
	if Lh != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
gC:
	apE = *(*int32)(unsafe.Add(a, uint32(F)+4))
	apF = m.G11
	Li = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(Li)+uint32(_consts[4])))
	Lk = *(*int32)(unsafe.Add(a, uint32(Li)+uint32(_consts[140])))
	if apE != apF {
		goto me
	}
	apG = m.Env.PyDict_SetItem(m, F, Lk, Lj)
	a = m.M
	Ll = apG
mf:
	oh = 0
	if oh <= Ll {
		goto mg
	}
	M9 = 657
	Na = oh
mh:
	Nb = 0
	hb = M9
	hc = ag
	hd = ay
	he = Nb
	hf = F
	hg = Nb
	hh = Na
	goto D
gB:
	bm = 656
	bn = ag
	bo = ay
	bp = Nc
	bq = F
	goto i
me:
	apH = m.Env.PyObject_SetItem(m, F, Lk, Lj)
	a = m.M
	Ll = apH
	goto mf
mg:
	gY = 659
	co = m.Env.PyDict_New(m)
	a = m.M
	if co == 0 {
		Nx = gY
		Ny = ag
		Nz = ay
		NA = F
		NB = oh
		goto di
	}
	Lm = m.G1
	apI = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[154])))
	apJ = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[155])))
	apK = m.Env.PyDict_SetItem(m, co, apI, apJ)
	a = m.M
	if apK < 0 {
		bm = gY
		bn = ag
		bo = ay
		bp = co
		bq = F
		goto i
	}
	Ln = m.G1
	apL = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[117])))
	apM = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[146])))
	apN = m.Env.PyDict_SetItem(m, co, apL, apM)
	a = m.M
	if apN < 0 {
		bm = gY
		bn = ag
		bo = ay
		bp = co
		bq = F
		goto i
	}
	iX = m.G1
	apO = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[288])))
	apP = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[58])))
	apQ = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[1])))
	apR = *(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[289])))
	dT = Fn538(m, iX+681512, 2, apO, apP, apQ, apR)
	a = m.M
	if dT == 0 {
		bm = gY
		bn = ag
		bo = ay
		bp = co
		bq = F
		goto i
	}
	apS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+76)) = co
	iY = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iY {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = iY + 1
	if iY == 1073741823 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = iY
	if iY != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
bm:
	fl = Fn541(m, dT)
	a = m.M
	if fl == 0 {
		os = gY
		ot = dT
		goto bn
	}
	Lo = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < Lo {
		goto gD
	}
	Lp = Lo + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = Lp
	if Lp != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
gD:
	apT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	apU = m.G11
	apV = m.G1
	Lq = *(*int32)(unsafe.Add(a, uint32(apV)+uint32(_consts[158])))
	if apT != apU {
		goto mi
	}
	apW = m.Env.PyDict_SetItem(m, F, Lq, fl)
	a = m.M
	Lr = apW
mj:
	if Lr < 0 {
		ft = gY
		fu = ag
		fv = ay
		fw = fl
		fx = F
		goto C
	}
	Ls = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < Ls {
		goto gE
	}
	Lt = Ls + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = Lt
	if Lt != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
gE:
	iZ = 663
	de = m.Env.PyDict_New(m)
	a = m.M
	if de == 0 {
		M8 = iZ
		goto gF
	}
	Lu = m.G1
	apY = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[117])))
	apZ = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[159])))
	ap0 = m.Env.PyDict_SetItem(m, de, apY, apZ)
	a = m.M
	if ap0 < 0 {
		bm = iZ
		bn = ag
		bo = ay
		bp = de
		bq = F
		goto i
	}
	i0 = m.G1
	ap1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[290])))
	ap2 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[58])))
	ap3 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[1])))
	ap4 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[291])))
	dU = Fn538(m, i0+681528, 2, ap1, ap2, ap3, ap4)
	a = m.M
	if dU == 0 {
		bm = iZ
		bn = ag
		bo = ay
		bp = de
		bq = F
		goto i
	}
	ap5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+76)) = de
	i1 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < i1 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = i1 + 1
	if i1 == 1073741823 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = i1
	if i1 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bo:
	fm = Fn541(m, dU)
	a = m.M
	if fm == 0 {
		os = iZ
		ot = dU
		goto bn
	}
	Lv = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < Lv {
		goto gG
	}
	Lw = Lv + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = Lw
	if Lw != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
gG:
	ap6 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ap7 = m.G11
	ap8 = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(ap8)+uint32(_consts[162])))
	if ap6 != ap7 {
		goto mk
	}
	ap9 = m.Env.PyDict_SetItem(m, F, Lx, fm)
	a = m.M
	Ly = ap9
ml:
	if Ly < 0 {
		ft = iZ
		fu = ag
		fv = ay
		fw = fm
		fx = F
		goto C
	}
	Lz = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < Lz {
		goto gH
	}
	LA = Lz + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = LA
	if LA != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
gH:
	gZ = 667
	cp = m.Env.PyDict_New(m)
	a = m.M
	if cp == 0 {
		M8 = gZ
		goto gF
	}
	LB = m.G1
	aqb = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[163])))
	aqc = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[83])))
	aqd = m.Env.PyDict_SetItem(m, cp, aqb, aqc)
	a = m.M
	if aqd < 0 {
		bm = gZ
		bn = ag
		bo = ay
		bp = cp
		bq = F
		goto i
	}
	LC = m.G1
	aqe = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[117])))
	aqf = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[292])))
	aqg = m.Env.PyDict_SetItem(m, cp, aqe, aqf)
	a = m.M
	if aqg < 0 {
		bm = gZ
		bn = ag
		bo = ay
		bp = cp
		bq = F
		goto i
	}
	i2 = m.G1
	aqh = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[293])))
	aqi = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[58])))
	aqj = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[1])))
	aqk = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[294])))
	dV = Fn538(m, i2+681544, 2, aqh, aqi, aqj, aqk)
	a = m.M
	if dV == 0 {
		bm = gZ
		bn = ag
		bo = ay
		bp = cp
		bq = F
		goto i
	}
	aql = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+76)) = cp
	i3 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < i3 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = i3 + 1
	if i3 == 1073741823 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = i3
	if i3 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bp:
	fn = Fn541(m, dV)
	a = m.M
	if fn == 0 {
		os = gZ
		ot = dV
		goto bn
	}
	LD = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < LD {
		goto gI
	}
	LE = LD + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = LE
	if LE != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
gI:
	aqm = *(*int32)(unsafe.Add(a, uint32(F)+4))
	aqn = m.G11
	aqo = m.G1
	LF = *(*int32)(unsafe.Add(a, uint32(aqo)+uint32(_consts[171])))
	if aqm != aqn {
		goto mm
	}
	aqp = m.Env.PyDict_SetItem(m, F, LF, fn)
	a = m.M
	LG = aqp
mn:
	if LG < 0 {
		ft = gZ
		fu = ag
		fv = ay
		fw = fn
		fx = F
		goto C
	}
	LH = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < LH {
		goto gJ
	}
	LI = LH + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = LI
	if LI != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
gJ:
	oi = 0
	aqr = m.G1
	aqs = *(*int32)(unsafe.Add(a, uint32(aqr)+uint32(_consts[90])))
	fo = Fn535(m, ay, aqs, ag, F, oi)
	a = m.M
	if fo == oi {
		Nc = oi
		goto gB
	}
	aqt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	LJ = m.G1
	aqu = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[1])))
	aqv = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[90])))
	aqw = m.Env.PyDict_SetItem(m, aqu, aqv, fo)
	a = m.M
	if 0 <= aqw {
		goto mo
	}
	oj = 0
	G = 656
	H = ag
	I = ay
	J = oj
	K = fo
	L = F
	N = oj
	O = oj
	goto d
bn:
	d2 = os
	d3 = ag
	d4 = ay
	d5 = 0
	d6 = F
	d7 = ot
	goto t
mi:
	apX = m.Env.PyObject_SetItem(m, F, Lq, fl)
	a = m.M
	Lr = apX
	goto mj
C:
	or = 0
	G = ft
	H = fu
	I = fv
	J = or
	K = fw
	L = fx
	N = or
	O = or
	goto d
gF:
	M9 = M8
	Na = 0
	goto mh
mk:
	aqa = m.Env.PyObject_SetItem(m, F, Lx, fm)
	a = m.M
	Ly = aqa
	goto ml
mm:
	aqq = m.Env.PyObject_SetItem(m, F, LF, fn)
	a = m.M
	LG = aqq
	goto mn
mo:
	LK = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < LK {
		goto gK
	}
	LL = LK + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = LL
	if LL != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
gK:
	LM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < LM {
		goto gL
	}
	LN = LM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = LN
	if LN != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
gL:
	LO = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < LO {
		goto gM
	}
	LP = LO + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = LP
	if LP != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
gM:
	LQ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < LQ {
		goto gN
	}
	LR = LQ + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = LR
	if LR != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
gN:
	aqx = m.G1
	aqy = *(*int32)(unsafe.Add(a, uint32(aqx)+uint32(_consts[295])))
	g0 = Fn530(m, aqy)
	a = m.M
	if g0 == 0 {
		e = 680
		d = b
		f = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g0
	bl = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bl == 0 {
		Oo = 680
		Op = g0
		goto c3
	}
	LS = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < LS {
		goto gO
	}
	LT = LS + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = LT
	if LT != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
gO:
	LU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < LU {
		goto mp
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = LU + 1
mp:
	kR = 680
	aa = Fn532(m, bl)
	a = m.M
	if aa == 0 {
		ok = 0
		Ok = kR
		o9 = bl
		Ol = ok
		Om = ok
		On = ok
		goto c4
	}
	LV = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < LV {
		goto gP
	}
	LW = LV + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = LW
	if LW != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
gP:
	ol = 0
	av = Fn536(m, ol, aa)
	a = m.M
	if av == ol {
		ND = kR
		NE = bl
		NF = ol
		NG = aa
		goto dh
	}
	LX = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[91])))
	aqz = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[58])))
	Q = Fn534(m, av, aa, LY, LY, 0, aqz)
	a = m.M
	if Q == 0 {
		om = 0
		hb = kR
		hc = av
		hd = bl
		he = om
		hf = aa
		hg = om
		hh = om
		goto D
	}
	if aa == bl {
		goto mq
	}
	aqA = m.G1
	aqB = m.Env.PyDict_SetItemString(m, Q, aqA+84701, bl)
	a = m.M
	if aqB < 0 {
		ft = kR
		fu = av
		fv = bl
		fw = Q
		fx = aa
		goto C
	}
mq:
	LZ = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < LZ {
		goto gQ
	}
	L0 = LZ + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = L0
	if L0 != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
gQ:
	cq = m.Env.PyDict_New(m)
	a = m.M
	if cq != 0 {
		goto mr
	}
	oq = 681
gR:
	M5 = oq
	M6 = 0
ms:
	M7 = 0
	p0 = M5
	p1 = av
	p2 = M6
	p3 = M7
	p4 = Q
	p5 = aa
	p6 = M7
	goto ai
mr:
	on = 681
	L3 = m.G1
	aqC = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[154])))
	aqD = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[155])))
	aqE = m.Env.PyDict_SetItem(m, cq, aqC, aqD)
	a = m.M
	if aqE < 0 {
		bm = on
		bn = av
		bo = cq
		bp = Q
		bq = aa
		goto i
	}
	L5 = m.G1
	aqF = *(*int32)(unsafe.Add(a, uint32(L5)+uint32(_consts[117])))
	aqG = *(*int32)(unsafe.Add(a, uint32(L5)+uint32(_consts[146])))
	aqH = m.Env.PyDict_SetItem(m, cq, aqF, aqG)
	a = m.M
	if aqH < 0 {
		bm = on
		bn = av
		bo = cq
		bp = Q
		bq = aa
		goto i
	}
	i4 = m.G1
	aqI = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[296])))
	aqJ = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[58])))
	aqK = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[1])))
	aqL = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[297])))
	dW = Fn538(m, i4+681560, 2, aqI, aqJ, aqK, aqL)
	a = m.M
	if dW == 0 {
		ft = on
		fu = av
		fv = cq
		fw = Q
		fx = aa
		goto C
	}
	aqM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+76)) = cq
	i5 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < i5 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = i5 + 1
	if i5 == 1073741823 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = i5
	if i5 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bq:
	fp = Fn541(m, dW)
	a = m.M
	if fp == 0 {
		g4 = 681
		g5 = av
		g6 = Q
		g7 = aa
		g8 = dW
		goto G
	}
	L7 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < L7 {
		goto gS
	}
	Ma = L7 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = Ma
	if Ma != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
gS:
	aqN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aqO = m.G11
	aqP = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(aqP)+uint32(_consts[158])))
	if aqN != aqO {
		goto mt
	}
	aqQ = m.Env.PyDict_SetItem(m, Q, Mb, fp)
	a = m.M
	Mc = aqQ
mu:
	Md = 0
	if Md <= Mc {
		goto mv
	}
	d2 = 681
	d3 = av
	d4 = fp
	d5 = Q
	d6 = aa
	d7 = Md
	goto t
mt:
	aqR = m.Env.PyObject_SetItem(m, Q, Mb, fp)
	a = m.M
	Mc = aqR
	goto mu
mv:
	Me = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < Me {
		goto gT
	}
	Mf = Me + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = Mf
	if Mf != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
gT:
	df = m.Env.PyDict_New(m)
	a = m.M
	if df == 0 {
		oq = 685
		goto gR
	}
	Mg = 685
	Mh = m.G1
	aqS = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[117])))
	aqT = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[159])))
	aqU = m.Env.PyDict_SetItem(m, df, aqS, aqT)
	a = m.M
	if aqU < 0 {
		bm = Mg
		bn = av
		bo = df
		bp = Q
		bq = aa
		goto i
	}
	i6 = m.G1
	aqV = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[298])))
	aqW = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[58])))
	aqX = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[1])))
	aqY = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[299])))
	dX = Fn538(m, i6+681576, 2, aqV, aqW, aqX, aqY)
	a = m.M
	if dX == 0 {
		ft = Mg
		fu = av
		fv = df
		fw = Q
		fx = aa
		goto C
	}
	aqZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+76)) = df
	i7 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < i7 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = i7 + 1
	if i7 == 1073741823 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = i7
	if i7 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
br:
	fq = Fn541(m, dX)
	a = m.M
	if fq == 0 {
		g4 = 685
		g5 = av
		g6 = Q
		g7 = aa
		g8 = dX
		goto G
	}
	Mi = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < Mi {
		goto gU
	}
	Mj = Mi + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = Mj
	if Mj != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
gU:
	aq0 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aq1 = m.G11
	aq2 = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(aq2)+uint32(_consts[162])))
	if aq0 != aq1 {
		goto mw
	}
	aq3 = m.Env.PyDict_SetItem(m, Q, Mk, fq)
	a = m.M
	Ml = aq3
mx:
	Mm = 0
	if Mm <= Ml {
		goto my
	}
	d2 = 685
	d3 = av
	d4 = fq
	d5 = Q
	d6 = aa
	d7 = Mm
	goto t
mw:
	aq4 = m.Env.PyObject_SetItem(m, Q, Mk, fq)
	a = m.M
	Ml = aq4
	goto mx
my:
	Mn = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < Mn {
		goto gV
	}
	Mo = Mn + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = Mo
	if Mo != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
gV:
	cr = m.Env.PyDict_New(m)
	a = m.M
	if cr == 0 {
		oq = 689
		goto gR
	}
	oo = 689
	Mp = m.G1
	aq5 = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[163])))
	aq6 = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[83])))
	aq7 = m.Env.PyDict_SetItem(m, cr, aq5, aq6)
	a = m.M
	if aq7 < 0 {
		bm = oo
		bn = av
		bo = cr
		bp = Q
		bq = aa
		goto i
	}
	Mq = m.G1
	aq8 = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[117])))
	aq9 = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[300])))
	ara = m.Env.PyDict_SetItem(m, cr, aq8, aq9)
	a = m.M
	if ara < 0 {
		bm = oo
		bn = av
		bo = cr
		bp = Q
		bq = aa
		goto i
	}
	i8 = m.G1
	arb = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[301])))
	arc = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[58])))
	ard = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[1])))
	are = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[302])))
	dY = Fn538(m, i8+681592, 2, arb, arc, ard, are)
	a = m.M
	if dY == 0 {
		ft = oo
		fu = av
		fv = cr
		fw = Q
		fx = aa
		goto C
	}
	arf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+76)) = cr
	i9 = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < i9 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = i9 + 1
	if i9 == 1073741823 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = i9
	if i9 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bs:
	fr = Fn541(m, dY)
	a = m.M
	if fr == 0 {
		g4 = 689
		g5 = av
		g6 = Q
		g7 = aa
		g8 = dY
		goto G
	}
	Mr = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < Mr {
		goto gW
	}
	Ms = Mr + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = Ms
	if Ms != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
gW:
	arg = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	arh = m.G11
	ari = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(ari)+uint32(_consts[171])))
	if arg != arh {
		goto mz
	}
	arj = m.Env.PyDict_SetItem(m, Q, Mt, fr)
	a = m.M
	Mu = arj
mA:
	Mv = 0
	if Mv <= Mu {
		goto mB
	}
	d2 = 689
	d3 = av
	d4 = fr
	d5 = Q
	d6 = aa
	d7 = Mv
	goto t
mz:
	ark = m.Env.PyObject_SetItem(m, Q, Mt, fr)
	a = m.M
	Mu = ark
	goto mA
mB:
	Mw = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < Mw {
		goto gX
	}
	Mx = Mw + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = Mx
	if Mx != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
gX:
	My = 0
	arl = m.G1
	arm = *(*int32)(unsafe.Add(a, uint32(arl)+uint32(_consts[91])))
	fs = Fn535(m, av, arm, aa, Q, My)
	a = m.M
	if fs == 0 {
		M5 = 680
		M6 = My
		goto ms
	}
	arn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fs)
	a = m.M
	Mz = 0
	MA = m.G1
	aro = *(*int32)(unsafe.Add(a, uint32(MA)+uint32(_consts[1])))
	arp = *(*int32)(unsafe.Add(a, uint32(MA)+uint32(_consts[91])))
	arq = m.Env.PyDict_SetItem(m, aro, arp, fs)
	a = m.M
	if !(Mz <= arq) {
		d2 = 680
		d3 = av
		d4 = fs
		d5 = Q
		d6 = aa
		d7 = Mz
		goto t
	}
	MB = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < MB {
		goto gY
	}
	MC = MB + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = MC
	if MC != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
gY:
	MD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < MD {
		goto gZ
	}
	ME = MD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ME
	if ME != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
gZ:
	MF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < MF {
		goto g0
	}
	MG = MF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = MG
	if MG != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
g0:
	MH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < MH {
		goto g1
	}
	MI = MH + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = MI
	if MI != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
g1:
	kS = 1
	arr = m.G1
	ars = *(*int32)(unsafe.Add(a, uint32(arr)+uint32(_consts[18])))
	dZ = Fn530(m, ars)
	a = m.M
	if dZ == 0 {
		e = 704
		d = b
		f = kS
		goto a
	}
	art = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(art)+uint32(_consts[303])))
	aru = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	MK = *(*int32)(unsafe.Add(a, uint32(aru)+72))
	if MK == 0 {
		goto mC
	}
	arv = m.T0[MK].(func(*base.Module, int32, int32) int32)(m, dZ, MJ)
	a = m.M
	g1 = arv
mD:
	if g1 != 0 {
		goto mE
	}
	NO = 704
	NP = dZ
	NQ = 0
	goto dd
mC:
	arw = m.Env.PyObject_GetAttr(m, dZ, MJ)
	a = m.M
	g1 = arw
	goto mD
mE:
	ML = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ML {
		goto g2
	}
	MM = ML + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = MM
	if MM != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
g2:
	MN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = MN
	arx = m.G1
	ary = *(*int32)(unsafe.Add(a, uint32(arx)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ary
	g2 = Fn539(m, g1, b+52, -2147483647, MN)
	a = m.M
	MO = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < MO {
		goto g3
	}
	MP = MO + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = MP
	if MP != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
g3:
	if g2 == 0 {
		e = 704
		d = b
		f = kS
		goto a
	}
	MQ = m.G1
	arz = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[1])))
	arA = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[305])))
	arB = m.Env.PyDict_SetItem(m, arz, arA, g2)
	a = m.M
	if !(0 <= arB) {
		Nm = 704
		Nn = g2
		goto dk
	}
	MR = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < MR {
		goto g4
	}
	MS = MR + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = MS
	if MS != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
g4:
	op = m.G1
	arC = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[1])))
	arD = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[306])))
	arE = *(*int32)(unsafe.Add(a, uint32(op)+uint32(_consts[8])))
	arF = m.Env.PyDict_SetItem(m, arC, arD, arE)
	a = m.M
	if !(0 <= arF) {
		e = 705
		d = b
		f = kS
		goto a
	}
	dg = m.Env.PyDict_New(m)
	a = m.M
	if dg == 0 {
		e = 711
		d = b
		f = kS
		goto a
	}
	MT = m.G1
	arG = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[163])))
	arH = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[258])))
	arI = m.Env.PyDict_SetItem(m, dg, arG, arH)
	a = m.M
	if arI < 0 {
		goto bt
	}
	MU = m.G1
	arJ = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[117])))
	arK = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[307])))
	arL = m.Env.PyDict_SetItem(m, dg, arJ, arK)
	a = m.M
	if arL < 0 {
		goto bt
	}
	ja = m.G1
	MV = 0
	arM = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[98])))
	arN = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[58])))
	arO = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[1])))
	arP = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[308])))
	d0 = Fn538(m, ja+681608, MV, arM, arN, arO, arP)
	a = m.M
	if d0 == MV {
		goto bt
	}
	arQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+76)) = dg
	jb = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < jb {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = jb + 1
	if jb == 1073741823 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = jb
	if jb != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bu:
	MW = 0
	MX = m.G1
	arR = *(*int32)(unsafe.Add(a, uint32(MX)+uint32(_consts[1])))
	arS = *(*int32)(unsafe.Add(a, uint32(MX)+uint32(_consts[98])))
	arT = m.Env.PyDict_SetItem(m, arR, arS, d0)
	a = m.M
	if MW <= arT {
		goto mF
	}
	lr = 711
	ls = d0
	lt = MW
	goto P
bt:
	M4 = 0
	fR = 711
	fS = b
	fT = M4
	fU = dg
	fV = M4
	goto O
mF:
	MY = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < MY {
		goto g5
	}
	MZ = MY + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = MZ
	if MZ != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
g5:
	g3 = m.Env.PyDict_New(m)
	a = m.M
	if g3 == 0 {
		goto g
	}
	M0 = 0
	M1 = m.G1
	arU = *(*int32)(unsafe.Add(a, uint32(M1)+uint32(_consts[1])))
	arV = *(*int32)(unsafe.Add(a, uint32(M1)+uint32(_consts[309])))
	arW = m.Env.PyDict_SetItem(m, arU, arV, g3)
	a = m.M
	if !(M0 <= arW) {
		lr = 1
		ls = g3
		lt = M0
		goto P
	}
	M2 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < M2 {
		dh = b
		goto r
	}
	M3 = M2 + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = M3
	if M3 != 0 {
		dh = b
		goto r
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
	dh = b
	goto r
ha:
	ar4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar4 != 0 {
		dh = d
		goto r
	}
	ar5 = m.G1
	ar6 = m.G3
	ar7 = *(*int32)(unsafe.Add(a, uint32(ar6)))
	m.Env.PyErr_SetString(m, ar7, ar5+17241)
	a = m.M
	dh = d
	goto r
hc:
	Qb = 0
	goto hd
}
func Fn1050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var fe, ln, b, b9, d0, lo, d1, ff, lp, lq, fg, lr, fh, ls, fi, fj int32
	var fk, lt, fl, lu, fm, fn, fo, ca, fp, fq, fr, lv, fs, lw, ft, j int32
	var fu, lx, fv, ly, fw, fx, lz, fy, fz, lA, lB, lC, lD, lE, d2, lF int32
	var lG, lH, lI, cb, lJ, lK, lL, cc, lM, lN, lO, cd, fA, fB, ce, fC int32
	var fD, cf, fE, fF, cg, fG, fH, ch, fI, fJ, ci, fK, fL, cj, fM, fN int32
	var fO, i, fP, fQ, d3, lP, lQ, lR, U, fR, fS, lS, fT, lT, k, aY int32
	var f, aZ, fU, fV, lU, lV, lW, lX, fW, fX, fY, fZ, f0, d4, an, a0 int32
	var lY, f1, d5, f2, d, f3, lZ, d6, l4, a1, f4, f5, l5, l6, l7, f6 int32
	var E, f7, l8, d7, l9, a2, f8, f9, ma, mb, mc, ga, ao, md, me, d8 int32
	var d9, gb, gc, gd, ge, a3, gf, ap, gg, F, gh, gi, gj, gk, gl, gm int32
	var a4, mf, mg, mh, mi, gn, gp, ea, gq, gr, gs, gt, mj, ck, mk, G int32
	var gu, gv, ml, mm, mn, gw, H, gx, mo, eb, mp, a5, gy, gz, mq, mr int32
	var ms, gA, s, gB, mt, ec, mu, a6, gC, gD, mv, mw, mx, gE, gF, gG int32
	var my, mz, mA, gH, C, gI, mB, ed, mC, a7, gJ, gK, mD, mE, mF, gL int32
	var I, gM, mG, mH, gN, mI, mJ, mK, aq, ee, gO, gP, mL, mM, ef, eg int32
	var gQ, gR, gS, gT, ar, a8, gU, gV, e, gW, gX, gY, gZ, g0, g1, eh int32
	var g2, g3, c, mN, g4, mO, g5, mP, mQ, J, cl, cm, mR, g6, mS, g7 int32
	var mT, mU, p, as, g8, g9, mV, mW, mX, mY, ha, hb, at, hc, V, hd int32
	var mZ, he, m0, hf, m1, m2, K, a9, ei, D, hg, m3, m4, m5, hh, hi int32
	var hj, m6, m7, ba, bb, hk, hl, ej, ek, hm, hn, cn, P, W, co, h int32
	var ho, hp, hq, hr, bc, m8, m9, na, nb, hs, ht, hu, hv, nc, nd, ne int32
	var hw, nf, ng, el, cp, hx, hy, hz, hA, nh, ni, Q, nj, nk, em, en int32
	var hB, hC, hD, hE, hF, au, hG, cq, nl, X, hH, l, hI, hJ, hK, hL int32
	var hM, hN, hO, hP, nm, nn, hQ, hR, cr, hS, no, eo, cs, hT, np, hU int32
	var ep, hV, hW, bd, nq, nr, ns, nt, eq, hX, hY, hZ, nu, nv, nw, ct int32
	var h0, cu, h1, er, h2, h3, h4, h5, es, be, bf, bg, h6, h7, r, h8 int32
	var h9, nx, ny, cv, av, ia, nz, aw, nA, bh, nB, nC, ib, ic, id, ie int32
	var ig, ih, n, q, o, ii, nD, nE, et, cw, ij, ik, il, im, nF, in int32
	var nG, io, nH, nI, L, nJ, ip, nK, iq, nL, nM, g, ir, is, nN, nO int32
	var it, nP, nQ, bi, bj, iu, iv, eu, ev, iw, ix, cx, Y, bk, cy, R int32
	var iy, iz, nR, iA, nS, iB, nT, nU, Z, iC, iD, iE, iF, iG, cz, nV int32
	var nW, bl, bm, iH, iI, ew, ex, iJ, iK, bn, cA, aa, cB, cC, iL, iM int32
	var iN, iO, nX, nY, bo, bp, iP, iQ, ey, ez, iR, iS, bq, cD, ab, cE int32
	var cF, iT, iU, iV, iW, iX, nZ, n0, cG, iY, iZ, i0, i1, eA, br, i2 int32
	var i3, i4, eB, eC, eD, i5, i6, n1, n2, n3, n4, n5, eE, eF, i7, i8 int32
	var i9, ja, jb, eG, eH, eI, eJ, eK, eL, eM, ax, cH, cI, eN, jc, eO int32
	var N, jd, je, jf, jg, n6, n7, n8, n9, ac, jh, ji, jj, jk, oa, ob int32
	var eP, eQ, jl, jm, jn, jo, ay, bs, jp, jq, S, jr, js, jt, ju, jv int32
	var jw, eR, jx, jy, jz, oc, eS, od, bt, jA, jB, oe, of, og, jC, O int32
	var oh, oi, eT, eU, jD, jE, jF, jG, jH, jI, ad, az, oj, ae, jJ, T int32
	var jK, jL, jM, jN, jO, jP, jQ, jR, jS, aA, cJ, bu, jT, cK, eV, bv int32
	var eW, jU, bw, jV, jW, jX, bx, cL, eX, eY, jY, jZ, j0, cM, cN, cO int32
	var by, eZ, e0, e1, e2, e3, cP, j1, j2, j3, j4, j5, j6, j7, j8, j9 int32
	var ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, bz, bA, bB, bC, t, u int32
	var v, w, x, y, z, A, B, kk, kl, e4, e5, e6, e7, e8, e9, fa int32
	var km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA, kB int32
	var kC, kD, bD, aB, bE, bF, bG, bH, bI, bJ, bK, bL, bM, kE, kF, af int32
	var aC, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, kG, kH, c2 int32
	var c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, dp, kI, kJ, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, fb, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA int32
	var dB, kK, kL, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, dC, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, dL, dM, kM, kN, bY, bZ, b0, b1, b2 int32
	var b3, b4, dN, b5, b6, kO, fc, aO, aP, aQ, aR, aS, aT, aU, aV, aW int32
	var aX, kP, kQ, dO, dP, ag, ah, ai, aj, ak, al, am, dQ, kR, kS, kT int32
	var kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, dR, b7, dS, k5, k6 int32
	var k7, k8, dT, k9, la, dU, lb, lc, dV, ld, le, dW, lf, lg, dX, lh int32
	var li, dY, lj, lk, dZ, ll, lm, b8 int32
	var fd, ok, ol, om, on int64
	_, _, _, _, _, _, _ = lE, lI, lL, lO, nt, nw, n5
	fe = 0
	ln = m.G0
	b = ln - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fe
	fd = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = fd
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = fd
	b9 = m.G1
	ok = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ok
	ol = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[311])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ol
	om = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = om
	on = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = on
	if l3 == fe {
		goto ae
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d0 < 0 {
		goto d
	}
	if d0 == 0 {
		goto ae
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch l2 {
	case 0:
		goto af
	case 1:
		goto bB
	default:
	}
bC:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	cb = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cb + 70422
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cb + 104833
	lJ = m.G12
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = m.Env.PyErr_Format(m, lK, cb+104287, b+16)
	a = m.M
f:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if ce == 0 {
		goto p
	}
	fC = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < fC {
		goto p
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = fD
	if fD != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
p:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cf == 0 {
		goto q
	}
	fE = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < fE {
		goto q
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = fF
	if fF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
q:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cg == 0 {
		goto r
	}
	fG = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < fG {
		goto r
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = fH
	if fH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
r:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ch == 0 {
		goto s
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < fI {
		goto s
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = fJ
	if fJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
s:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if ci == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < fK {
		goto t
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = fL
	if fL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
t:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cj == 0 {
		goto u
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < fM {
		goto u
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = fN
	if fN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
u:
	fO = m.G1
	Fn868(m, fO+70403, 551, fO+2649)
	a = m.M
	b8 = 0
g:
	m.G0 = b + 208
	return b8
bD:
	i = *(*int32)(unsafe.Add(a, uint32(b)+176))
	fP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fP {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = fP + 1
bE:
	fQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fQ {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = fQ + 1
bF:
	d3 = m.G1
	lP = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = lQ
	lR = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[317])))
	U = Fn854(m, lR, b+144, 2)
	a = m.M
	if U != 0 {
		goto bG
	}
	fR = m.G1
	Fn868(m, fR+70403, 568, fR+2649)
	a = m.M
	dR = i
	b7 = 0
	dS = j
bH:
	k5 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < k5 {
		goto ag
	}
	k6 = k5 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = k6
	if k6 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
ag:
	k7 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < k7 {
		goto ah
	}
	k8 = k7 + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = k8
	if k8 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
ah:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if dT == 0 {
		goto v
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < k9 {
		goto v
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = la
	if la != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
v:
	dU = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if dU == 0 {
		goto w
	}
	lb = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < lb {
		goto w
	}
	lc = lb + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = lc
	if lc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
w:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if dV == 0 {
		goto x
	}
	ld = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < ld {
		goto x
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = le
	if le != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
x:
	dW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if dW == 0 {
		goto y
	}
	lf = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < lf {
		goto y
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = lg
	if lg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
y:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if dX == 0 {
		goto z
	}
	lh = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < lh {
		goto z
	}
	li = lh + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = li
	if li != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
z:
	dY = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if dY == 0 {
		goto A
	}
	lj = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < lj {
		goto A
	}
	lk = lj + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = lk
	if lk != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
A:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if dZ == 0 {
		b8 = b7
		goto g
	}
	ll = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < ll {
		b8 = b7
		goto g
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = lm
	if lm != 0 {
		b8 = b7
		goto g
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	b8 = b7
	goto g
d:
	cd = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cd == 0 {
		goto f
	}
	fA = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < fA {
		goto f
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = fB
	if fB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	goto f
bI:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	cc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cc + 70422
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cc + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cc + 104833
	lM = m.G12
	lN = *(*int32)(unsafe.Add(a, uint32(lM)))
	lO = m.Env.PyErr_Format(m, lN, cc+104287, b+48)
	a = m.M
	goto d
ae:
	if l2 != 1 {
		goto bC
	}
	d2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d2 + 70422
	lF = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lF
	lG = m.G12
	lH = *(*int32)(unsafe.Add(a, uint32(lG)))
	lI = m.Env.PyErr_Format(m, lH, d2+96090, b)
	a = m.M
	goto d
af:
	lp = m.G1
	lq = Fn1009(m, l3, l1+l2<<2, b+144, b+176, l2, d0, lp+70422)
	a = m.M
	if lq < 0 {
		goto d
	}
	fg = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if fg != 0 {
		fj = fg
		goto bJ
	}
	lr = m.G9
	fh = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < fh {
		goto bK
	}
	ls = m.G9
	*(*int32)(unsafe.Add(a, uint32(ls))) = fh + 1
bK:
	fi = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fi
	fj = fi
bJ:
	fk = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fk != 0 {
		fn = fk
		goto bL
	}
	lt = m.G5
	fl = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < fl {
		goto bM
	}
	lu = m.G5
	*(*int32)(unsafe.Add(a, uint32(lu))) = fl + 1
bM:
	fm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fm
	fn = fm
bL:
	fo = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if fo != 0 {
		fq = fo
		goto bN
	}
	ca = *(*int32)(unsafe.Add(a, uint32(lo)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < fp {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = fp + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ca
	fq = ca
bN:
	fr = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if fr != 0 {
		j = fr
		goto bP
	}
	lv = m.G5
	fs = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < fs {
		goto bQ
	}
	lw = m.G5
	*(*int32)(unsafe.Add(a, uint32(lw))) = fs + 1
bQ:
	ft = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ft
	j = ft
bP:
	fu = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if fu != 0 {
		fx = fu
		goto bR
	}
	lx = m.G5
	fv = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < fv {
		goto bS
	}
	ly = m.G5
	*(*int32)(unsafe.Add(a, uint32(ly))) = fv + 1
bS:
	fw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fw
	fx = fw
bR:
	if l2 != 0 {
		goto bT
	}
	lz = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if lz == 0 {
		goto bI
	}
bT:
	fy = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if fy != 0 {
		goto bD
	}
	fz = m.G1
	lA = *(*int32)(unsafe.Add(a, uint32(b)+148))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fz + 70422
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lB
	lC = m.G12
	lD = *(*int32)(unsafe.Add(a, uint32(lC)))
	lE = m.Env.PyErr_Format(m, lD, fz+96090, b+80)
	a = m.M
	goto d
bB:
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ff = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < ff {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = ff + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d1
	goto af
bG:
	fS = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[316])))
	fT = 0
	lT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[315])))
	k = Fn855(m, U, lT)
	a = m.M
	if k == fT {
		goto ai
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aY + 1
	if aY == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	f = Fn855(m, U, lS)
	a = m.M
	if f == 0 {
		goto ai
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ + 1
	if aZ == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	fU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fU {
		goto aj
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fV
	if fV != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aj:
	lU = m.G9
	if j == lU {
		goto ak
	}
	lV = m.G10
	if j == lV {
		goto ak
	}
	lW = m.G5
	if j != lW {
		goto bV
	}
ak:
	lX = m.G9
	fY = base.B2i32(j == lX)
bW:
	if fY == 0 {
		goto bX
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fZ {
		d = j
		goto bY
	}
	f0 = fZ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = f0
	f1 = j
	d5 = f0
bZ:
	if 1073741823 < d5 {
		goto al
	}
	f2 = d5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = f2
	if f2 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
al:
	d = f1
bY:
	f3 = m.G1
	lZ = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[318])))
	d6 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[319])))
	l4 = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, lZ, d6, l4)
	a = m.M
	if a1 == 0 {
		goto b0
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < f4 {
		E = a1
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = f4 + 1
	E = a1
am:
	f7 = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[318])))
	d7 = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[320])))
	l9 = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, l8, d7, l9)
	a = m.M
	if a2 == 0 {
		goto b1
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < f8 {
		ao = a2
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = f8 + 1
	ao = a2
an:
	md = *(*int32)(unsafe.Add(a, uint32(E)+4))
	me = m.G21
	if md == me {
		goto b2
	}
	a3 = E
	gf = b + 148
	ap = 0
	gg = -2147483646
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ap
	F = Fn878(m, a3, gf, gg)
	a = m.M
	if ap == 0 {
		goto D
	}
	gh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < gh {
		goto D
	}
	gi = gh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = gi
	if gi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
D:
	gj = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < gj {
		goto ao
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = gk
	if gk != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
ao:
	gl = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < gl {
		goto ap
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gm
	if gm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ap:
	a4 = 0
	if F != 0 {
		goto b4
	}
	bz = 571
	bA = d
	bB = a4
h:
	bC = 0
	t = bz
	u = bA
	v = bB
	w = bC
	x = bC
	y = bC
	z = bC
	A = bC
	B = i
a:
	kk = m.G1
	Fn868(m, kk+70403, t, kk+2649)
	a = m.M
	aO = 0
	aP = u
	aQ = v
	aR = w
	aS = x
	aT = y
	aU = z
	aV = A
	aW = f
	aX = B
E:
	kP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kP {
		dO = aO
		dP = aP
		ag = aQ
		ah = aR
		ai = aS
		aj = aT
		ak = aU
		al = aV
		am = aW
		dQ = aX
		goto F
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kQ
	if kQ != 0 {
		dO = aO
		dP = aP
		ag = aQ
		ah = aR
		ai = aS
		aj = aT
		ak = aU
		al = aV
		am = aW
		dQ = aX
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	dO = aO
	dP = aP
	ag = aQ
	ah = aR
	ai = aS
	aj = aT
	ak = aU
	al = aV
	am = aW
	dQ = aX
F:
	if am == 0 {
		goto G
	}
	kR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < kR {
		goto G
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = kS
	if kS != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
G:
	if ah == 0 {
		goto H
	}
	kT = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < kT {
		goto H
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = kU
	if kU != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
H:
	if al == 0 {
		goto I
	}
	kV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < kV {
		goto I
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = kW
	if kW != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
I:
	if aj == 0 {
		goto J
	}
	kX = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < kX {
		goto J
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = kY
	if kY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
J:
	if ai == 0 {
		goto K
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < kZ {
		goto K
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = k0
	if k0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
K:
	if ak == 0 {
		goto L
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < k1 {
		goto L
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = k2
	if k2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
L:
	if ag == 0 {
		goto M
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < k3 {
		goto M
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = k4
	if k4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
M:
	dR = dQ
	b7 = dO
	dS = dP
	goto bH
i:
	kO = m.G1
	Fn868(m, kO+70403, dN, kO+2649)
	a = m.M
	fc = 0
	if k == fc {
		dO = fc
		dP = bY
		ag = bZ
		ah = b0
		ai = b1
		aj = b2
		ak = b3
		al = b4
		am = b5
		dQ = b6
		goto F
	}
	aO = fc
	aP = bY
	aQ = bZ
	aR = b0
	aS = b1
	aT = b2
	aU = b3
	aV = b4
	aW = b5
	aX = b6
	goto E
aq:
	kM = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < kM {
		bY = dC
		bZ = dD
		b0 = dE
		b1 = dF
		b2 = dG
		b3 = dH
		b4 = dI
		dN = dJ
		b5 = dK
		b6 = dL
		goto i
	}
	kN = kM + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = kN
	if kN != 0 {
		bY = dC
		bZ = dD
		b0 = dE
		b1 = dF
		b2 = dG
		b3 = dH
		b4 = dI
		dN = dJ
		b5 = dK
		b6 = dL
		goto i
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
	bY = dC
	bZ = dD
	b0 = dE
	b1 = dF
	b2 = dG
	b3 = dH
	b4 = dI
	dN = dJ
	b5 = dK
	b6 = dL
	goto i
j:
	if bX == 0 {
		bY = bN
		bZ = bO
		b0 = bP
		b1 = bQ
		b2 = bR
		b3 = bS
		b4 = bT
		dN = bU
		b5 = bV
		b6 = bW
		goto i
	}
	dC = bN
	dD = bO
	dE = bP
	dF = bQ
	dG = bR
	dH = bS
	dI = bT
	dJ = bU
	dK = bV
	dL = bW
	dM = bX
	goto aq
ar:
	kK = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < kK {
		bN = dq
		bO = dr
		bP = ds
		bQ = dt
		bR = du
		bS = dv
		bT = dw
		bU = dx
		bV = dy
		bW = dz
		bX = dB
		goto j
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = kL
	if kL != 0 {
		bN = dq
		bO = dr
		bP = ds
		bQ = dt
		bR = du
		bS = dv
		bT = dw
		bU = dx
		bV = dy
		bW = dz
		bX = dB
		goto j
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
	bN = dq
	bO = dr
	bP = ds
	bQ = dt
	bR = du
	bS = dv
	bT = dw
	bU = dx
	bV = dy
	bW = dz
	bX = dB
	goto j
e:
	fb = 0
	if aM == fb {
		bN = aD
		bO = fb
		bP = aE
		bQ = aF
		bR = aG
		bS = aH
		bT = aI
		bU = aJ
		bV = aK
		bW = aL
		bX = aN
		goto j
	}
	dq = aD
	dr = fb
	ds = aE
	dt = aF
	du = aG
	dv = aH
	dw = aI
	dx = aJ
	dy = aK
	dz = aL
	dA = aM
	dB = aN
	goto ar
as:
	kI = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kI {
		aD = df
		aE = dg
		aF = dh
		aG = di
		aH = dj
		aI = dk
		aJ = dl
		aK = dm
		aL = dn
		aM = do
		aN = dp
		goto e
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = kJ
	if kJ != 0 {
		aD = df
		aE = dg
		aF = dh
		aG = di
		aH = dj
		aI = dk
		aJ = dl
		aK = dm
		aL = dn
		aM = do
		aN = dp
		goto e
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
	aD = df
	aE = dg
	aF = dh
	aG = di
	aH = dj
	aI = dk
	aJ = dl
	aK = dm
	aL = dn
	aM = do
	aN = dp
	goto e
N:
	if c2 == 0 {
		aD = c3
		aE = c4
		aF = c5
		aG = c6
		aH = c7
		aI = c8
		aJ = c9
		aK = da
		aL = db
		aM = dc
		aN = dd
		goto e
	}
	de = c2
	df = c3
	dg = c4
	dh = c5
	di = c6
	dj = c7
	dk = c8
	dl = c9
	dm = da
	dn = db
	do = dc
	dp = dd
	goto as
k:
	kG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kG {
		goto at
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kH
	if kH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
at:
	c2 = cQ
	c3 = cR
	c4 = cT
	c5 = cS
	c6 = cU
	c7 = cW
	c8 = cV
	c9 = cX
	da = cY
	db = cZ
	dc = c0
	dd = c1
	goto N
l:
	kE = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < kE {
		goto au
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = kF
	if kF != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
au:
	af = 0
	if bD == af {
		c2 = bE
		c3 = bF
		c4 = bG
		c5 = af
		c6 = af
		c7 = af
		c8 = bH
		c9 = bI
		da = bJ
		db = bK
		dc = bL
		dd = bM
		goto N
	}
	aC = bD
	cQ = bE
	cR = bF
	cS = af
	cT = bG
	cU = af
	cV = bH
	cW = af
	cX = bI
	cY = bJ
	cZ = bK
	c0 = bL
	c1 = bM
	goto k
av:
	kD = 0
	bD = ku
	aB = kv
	bE = kw
	bF = kx
	bG = ky
	bH = kz
	bI = kA
	bJ = kB
	bK = kC
	bL = kD
	bM = kD
	goto l
aw:
	ku = km
	kv = kn
	kw = 0
	kx = ko
	ky = kp
	kz = kq
	kA = kr
	kB = ks
	kC = kt
	goto av
O:
	km = 0
	kn = e4
	ko = e5
	kp = e6
	kq = e7
	kr = e8
	ks = e9
	kt = fa
	goto aw
ai:
	kl = 0
	e4 = U
	e5 = j
	e6 = fT
	e7 = kl
	e8 = 568
	e9 = kl
	fa = i
	goto O
ax:
	bz = 570
	bA = j
	bB = kj
	goto h
bV:
	fW = 0
	fX = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if fX < fW {
		kj = fW
		goto ax
	}
	fY = fX
	goto bW
bX:
	d4 = 0
	an = m.Env.PySet_New(m, d4)
	a = m.M
	if an == d4 {
		kj = d4
		goto ax
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a0 + 1
	if a0 == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a0
	if a0 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	lY = *(*int32)(unsafe.Add(a, uint32(j)))
	f1 = an
	d5 = lY
	goto bZ
ay:
	bz = 571
	bA = d
	bB = 0
	goto h
b0:
	f5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f5 == 0 {
		goto b5
	}
	l5 = m.G16
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_GivenExceptionMatches(m, f5, l6)
	a = m.M
	if l7 == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	f6 = Fn871(m, d6)
	a = m.M
	if f6 == 0 {
		goto ay
	}
	E = f6
	goto am
az:
	ki = 0
	aC = j9
	cQ = ka
	cR = d
	cS = kb
	cT = kc
	cU = kd
	cV = ke
	cW = kf
	cX = kg
	cY = f
	cZ = kh
	c0 = ki
	c1 = ki
	goto k
aA:
	j9 = j1
	ka = 0
	kb = j2
	kc = j3
	kd = j4
	ke = j5
	kf = j6
	kg = j7
	kh = j8
	goto az
Q:
	cP = 0
	j1 = e0
	j2 = cP
	j3 = e1
	j4 = cP
	j5 = cP
	j6 = cP
	j7 = e2
	j8 = e3
	goto aA
aB:
	e0 = E
	e1 = 0
	e2 = 571
	e3 = i
	goto Q
b1:
	f9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f9 == 0 {
		goto b6
	}
	ma = m.G16
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, f9, mb)
	a = m.M
	if mc == 0 {
		goto aB
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	ga = Fn871(m, d7)
	a = m.M
	if ga == 0 {
		goto aB
	}
	ao = ga
	goto an
b2:
	d8 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < gb {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = gb + 1
b7:
	gc = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < gc {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = gc + 1
b8:
	gd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gd {
		goto aC
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ge
	if ge != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aC:
	a3 = d8
	gf = b + 144
	ap = d9
	gg = 3
	goto b3
b4:
	mf = m.G9
	if F == mf {
		goto aD
	}
	mg = m.G10
	if F == mg {
		goto aD
	}
	mh = m.G5
	if F != mh {
		goto b9
	}
aD:
	mi = m.G9
	gq = base.B2i32(F == mi)
ca:
	gr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gr {
		goto aE
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gs
	if gs != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aE:
	gt = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[318])))
	ck = *(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[321])))
	mk = *(*int32)(unsafe.Add(a, uint32(ck)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, mj, ck, mk)
	a = m.M
	if gq == 0 {
		goto cb
	}
	if G == 0 {
		goto cc
	}
	gu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gu {
		H = G
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gu + 1
	H = G
aF:
	gx = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[318])))
	eb = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[322])))
	mp = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, mo, eb, mp)
	a = m.M
	if a5 == 0 {
		goto cd
	}
	gy = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gy {
		s = a5
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = gy + 1
	s = a5
aG:
	gB = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[318])))
	ec = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[320])))
	mu = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, mt, ec, mu)
	a = m.M
	if a6 == 0 {
		goto ce
	}
	gC = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < gC {
		N = a6
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = gC + 1
	N = a6
aH:
	jd = *(*int32)(unsafe.Add(a, uint32(s)+4))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+52))
	jf = *(*int32)(unsafe.Add(a, uint32(jd)+56))
	if jf == 0 {
		goto aI
	}
	jg = *(*int32)(unsafe.Add(a, uint32(jf)+4))
	if jg == 0 {
		goto aI
	}
	n6 = m.T0[jg].(func(*base.Module, int32, int32) int32)(m, s, N)
	a = m.M
	ac = n6
aJ:
	if ac == 0 {
		cL = N
		goto aK
	}
	jh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jh {
		goto aL
	}
	ji = jh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ji
	if ji != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aL:
	jj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < jj {
		goto aM
	}
	jk = jj + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = jk
	if jk != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aM:
	oa = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ob = m.G21
	if oa == ob {
		goto cf
	}
	ay = 0
	bs = H
	jp = b + 148
	jq = -2147483646
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ay
	S = Fn878(m, bs, jp, jq)
	a = m.M
	if ay == 0 {
		goto R
	}
	jr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < jr {
		goto R
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = js
	if js != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
R:
	jt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < jt {
		goto aN
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ju
	if ju != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
aN:
	jv = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jv {
		goto aO
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = jw
	if jw != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aO:
	eR = 0
	if S == eR {
		eZ = eR
		goto S
	}
	jx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jx {
		goto aP
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jy
	if jy != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aP:
	jz = m.G1
	oc = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[318])))
	eS = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[323])))
	od = *(*int32)(unsafe.Add(a, uint32(eS)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, oc, eS, od)
	a = m.M
	if bt == 0 {
		goto ch
	}
	jA = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jA {
		O = bt
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = jA + 1
	O = bt
aQ:
	oh = *(*int32)(unsafe.Add(a, uint32(O)+4))
	oi = m.G21
	if oh == oi {
		goto ci
	}
	jH = -2147483647
	jI = b + 148
	ad = 0
	az = O
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fx
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ad
	oj = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[324])))
	if ae == 0 {
		jR = ad
		jS = az
		goto ck
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jJ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = jJ + 1
cl:
	T = m.Env.PyObject_Vectorcall(m, az, jI, jH, ae)
	a = m.M
	if ad == 0 {
		goto T
	}
	jK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < jK {
		goto T
	}
	jL = jK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = jL
	if jL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
T:
	jM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < jM {
		goto aR
	}
	jN = jM + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = jN
	if jN != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aR:
	jO = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < jO {
		goto aS
	}
	jP = jO + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = jP
	if jP != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aS:
	if T != 0 {
		goto cm
	}
	jQ = 0
	jR = jQ
	jS = jQ
ck:
	aA = 0
	c2 = jR
	c3 = d
	c4 = aA
	c5 = aA
	c6 = aA
	c7 = aA
	c8 = aA
	c9 = 573
	da = f
	db = S
	dc = aA
	dd = jS
	goto N
S:
	bz = 572
	bA = d
	bB = eZ
	goto h
m:
	by = 0
	de = H
	df = d
	dg = by
	dh = by
	di = by
	dj = by
	dk = by
	dl = cM
	dm = f
	dn = i
	do = cN
	dp = cO
	goto as
aT:
	j0 = 0
	cM = 572
	cN = j0
	cO = j0
	goto m
aK:
	eX = 0
	eY = 572
	jY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < jY {
		cM = eY
		cN = cL
		cO = eX
		goto m
	}
	jZ = jY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = jZ
	if jZ != 0 {
		cM = eY
		cN = cL
		cO = eX
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	cM = eY
	cN = cL
	cO = eX
	goto m
aU:
	bx = 0
	t = jV
	u = d
	v = jW
	w = bx
	x = bx
	y = bx
	z = bx
	A = bx
	B = jX
	goto a
aV:
	cL = 0
	goto aK
U:
	bz = 575
	bA = d
	bB = eO
	goto h
aW:
	jc = 0
	e4 = C
	e5 = d
	e6 = jc
	e7 = jc
	e8 = 575
	e9 = f
	fa = i
	goto O
n:
	eN = 0
	t = cH
	u = d
	v = cI
	w = c
	x = eN
	y = eN
	z = eN
	A = h
	B = e
	goto a
aX:
	ax = 0
	if eG == ax {
		aD = d
		aE = eH
		aF = ax
		aG = ax
		aH = ax
		aI = eI
		aJ = eJ
		aK = f
		aL = eK
		aM = eL
		aN = eM
		goto e
	}
	bD = ax
	aB = eG
	bE = ax
	bF = d
	bG = eH
	bH = eI
	bI = eJ
	bJ = f
	bK = eK
	bL = eL
	bM = eM
	goto l
b9:
	gn = 0
	gp = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if gn <= gp {
		gq = gp
		goto ca
	}
	ea = 0
	eG = F
	eH = ea
	eI = ea
	eJ = 571
	eK = i
	eL = ea
	eM = gn
	goto aX
cb:
	if G == 0 {
		goto cn
	}
	gF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gF {
		C = G
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = gF + 1
	C = G
aY:
	gI = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[318])))
	ed = *(*int32)(unsafe.Add(a, uint32(gI)+uint32(_consts[322])))
	mC = *(*int32)(unsafe.Add(a, uint32(ed)+12))
	a7 = m.Env.X_PyDict_GetItem_KnownHash(m, mB, ed, mC)
	a = m.M
	if a7 == 0 {
		goto co
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < gJ {
		I = a7
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = gJ + 1
	I = a7
aZ:
	gM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	mG = m.G11
	mH = m.G1
	gN = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[325])))
	if gM == mG {
		goto cp
	}
	mI = m.G33
	if gM != mI {
		goto cq
	}
cp:
	mJ = Fn857(m, I, gN)
	a = m.M
	aq = mJ
cr:
	if aq != 0 {
		goto cs
	}
	ee = 0
	ku = ee
	kv = C
	kw = I
	kx = d
	ky = ee
	kz = ee
	kA = 575
	kB = f
	kC = i
	goto av
cc:
	gv = m.Env.PyErr_Occurred(m)
	a = m.M
	if gv == 0 {
		goto ct
	}
	ml = m.G16
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	mn = m.Env.PyErr_GivenExceptionMatches(m, gv, mm)
	a = m.M
	if mn == 0 {
		eZ = a4
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	gw = Fn871(m, ck)
	a = m.M
	if gw == 0 {
		eZ = a4
		goto S
	}
	H = gw
	goto aF
cd:
	gz = m.Env.PyErr_Occurred(m)
	a = m.M
	if gz == 0 {
		goto cu
	}
	mq = m.G16
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	ms = m.Env.PyErr_GivenExceptionMatches(m, gz, mr)
	a = m.M
	if ms == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	gA = Fn871(m, eb)
	a = m.M
	if gA == 0 {
		goto aT
	}
	s = gA
	goto aG
ce:
	gD = m.Env.PyErr_Occurred(m)
	a = m.M
	if gD == 0 {
		goto cv
	}
	mv = m.G16
	mw = *(*int32)(unsafe.Add(a, uint32(mv)))
	mx = m.Env.PyErr_GivenExceptionMatches(m, gD, mw)
	a = m.M
	if mx == 0 {
		goto aV
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	gE = Fn871(m, ec)
	a = m.M
	if gE != 0 {
		N = gE
		goto aH
	}
	goto aV
cn:
	gG = m.Env.PyErr_Occurred(m)
	a = m.M
	if gG == 0 {
		goto cw
	}
	my = m.G16
	mz = *(*int32)(unsafe.Add(a, uint32(my)))
	mA = m.Env.PyErr_GivenExceptionMatches(m, gG, mz)
	a = m.M
	if mA == 0 {
		eO = a4
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cw:
	gH = Fn871(m, ck)
	a = m.M
	if gH == 0 {
		eO = a4
		goto U
	}
	C = gH
	goto aY
co:
	gK = m.Env.PyErr_Occurred(m)
	a = m.M
	if gK == 0 {
		goto cx
	}
	mD = m.G16
	mE = *(*int32)(unsafe.Add(a, uint32(mD)))
	mF = m.Env.PyErr_GivenExceptionMatches(m, gK, mE)
	a = m.M
	if mF == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cx:
	gL = Fn871(m, ed)
	a = m.M
	if gL == 0 {
		goto aW
	}
	I = gL
	goto aZ
cq:
	mK = m.Env.PyObject_GetItem(m, I, gN)
	a = m.M
	aq = mK
	goto cr
cs:
	gO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gO {
		goto a0
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gP
	if gP != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
a0:
	mL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	mM = m.G21
	if mL == mM {
		goto cy
	}
	ar = 0
	a8 = C
	gU = b + 148
	gV = -2147483646
cz:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ar
	e = Fn878(m, a8, gU, gV)
	a = m.M
	if ar == 0 {
		goto V
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gW {
		goto V
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gX
	if gX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
V:
	gY = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gY {
		goto a1
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gZ
	if gZ != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a1:
	g0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < g0 {
		goto a2
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = g1
	if g1 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
a2:
	eh = 0
	if e == eh {
		eO = eh
		goto U
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g2 {
		goto a3
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = g3
	if g3 != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a3:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto cA
	}
	jV = 576
	jW = eh
	jX = e
	goto aU
cy:
	ef = *(*int32)(unsafe.Add(a, uint32(C)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(C)+12))
	gQ = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < gQ {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = gQ + 1
cB:
	gR = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < gR {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = gR + 1
cC:
	gS = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < gS {
		goto a4
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = gT
	if gT != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
a4:
	ar = eg
	a8 = ef
	gU = b + 144
	gV = 3
	goto cz
cA:
	mN = m.G1
	g4 = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[326])))
	mO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	g5 = *(*int32)(unsafe.Add(a, uint32(mO)+72))
	if g5 == 0 {
		goto cD
	}
	mP = m.T0[g5].(func(*base.Module, int32, int32) int32)(m, e, g4)
	a = m.M
	J = mP
cE:
	cl = 576
	cm = 0
	if J == cm {
		e0 = c
		e1 = cm
		e2 = cl
		e3 = e
		goto Q
	}
	mR = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[327])))
	mS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(mS)+72))
	if g7 == 0 {
		goto cF
	}
	mT = m.T0[g7].(func(*base.Module, int32, int32) int32)(m, J, g6)
	a = m.M
	p = mT
cG:
	if p != 0 {
		goto cH
	}
	as = 0
	aC = c
	cQ = as
	cR = d
	cS = as
	cT = cm
	cU = as
	cV = as
	cW = as
	cX = cl
	cY = f
	cZ = e
	c0 = J
	c1 = as
	goto k
cD:
	mQ = m.Env.PyObject_GetAttr(m, e, g4)
	a = m.M
	J = mQ
	goto cE
cF:
	mU = m.Env.PyObject_GetAttr(m, J, g6)
	a = m.M
	p = mU
	goto cG
cH:
	g8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < g8 {
		goto a5
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = g9
	if g9 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
a5:
	mV = m.G9
	if p == mV {
		goto a6
	}
	mW = m.G10
	if p == mW {
		goto a6
	}
	mX = m.G5
	if p != mX {
		goto cI
	}
a6:
	mY = m.G9
	hc = base.B2i32(p == mY)
cJ:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	if hc != 0 {
		goto cK
	}
	if 1073741823 < V {
		goto a7
	}
	hd = V + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = hd
	if hd != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a7:
	mZ = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[328])))
	m0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(m0)+72))
	if hf == 0 {
		goto cL
	}
	m1 = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, e, he)
	a = m.M
	K = m1
cM:
	if K == 0 {
		e0 = c
		e1 = cm
		e2 = cl
		e3 = e
		goto Q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		D = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a9 + 1
	if a9 == 1073741823 {
		D = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a9
	if a9 == 0 {
		ei = K
		goto a8
	}
	D = K
c:
	hg = 0
	m3 = m.G1
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[327])))
	m5 = m.Env.PyDict_SetItem(m, c, m4, D)
	a = m.M
	if hg <= m5 {
		goto cN
	}
	km = c
	kn = D
	ko = d
	kp = hg
	kq = 0
	kr = 576
	ks = f
	kt = e
	goto aw
cI:
	ha = 0
	hb = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if ha <= hb {
		hc = hb
		goto cJ
	}
	at = 0
	aC = c
	cQ = at
	cR = d
	cS = at
	cT = at
	cU = at
	cV = ha
	cW = at
	cX = cl
	cY = f
	cZ = e
	c0 = at
	c1 = p
	goto k
a8:
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
	D = ei
	goto c
cK:
	if 1073741823 < V {
		D = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V + 1
	if V == 1073741823 {
		D = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = V
	if V != 0 {
		D = p
		goto c
	}
	ei = p
	goto a8
cL:
	m2 = m.Env.PyObject_GetAttr(m, e, he)
	a = m.M
	K = m2
	goto cM
cN:
	hh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < hh {
		goto a9
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = hi
	if hi != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a9:
	hj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hj {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = hj + 1
cO:
	m6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	m7 = m.G21
	if m6 == m7 {
		goto cP
	}
	cn = b + 148
	P = 0
	W = k
	co = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	h = Fn878(m, W, cn, co)
	a = m.M
	if P == 0 {
		goto X
	}
	ho = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ho {
		goto X
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = hp
	if hp != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	hq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < hq {
		goto ba
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hr
	if hr != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ba:
	if h != 0 {
		goto cQ
	}
	bc = 0
	t = 577
	u = d
	v = bc
	w = c
	x = bc
	y = bc
	z = bc
	A = bc
	B = e
	goto a
cP:
	ba = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(k)+12))
	hk = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hk {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hk + 1
cR:
	hl = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < hl {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = hl + 1
cS:
	ej = 2
	ek = b + 144
	hm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < hm {
		cn = ek
		P = bb
		W = ba
		co = ej
		goto W
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hn
	if hn != 0 {
		cn = ek
		P = bb
		W = ba
		co = ej
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	cn = ek
	P = bb
	W = ba
	co = ej
	goto W
cQ:
	m8 = m.G9
	if h == m8 {
		goto bb
	}
	m9 = m.G10
	if h == m9 {
		goto bb
	}
	na = m.G5
	if h != na {
		goto cT
	}
bb:
	nb = m.G9
	hu = base.B2i32(h == nb)
cU:
	if hu == 0 {
		goto bc
	}
	hv = 0
	nc = m.G1
	nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[329])))
	ne = m.Env.PyObject_SetItem(m, c, nd, h)
	a = m.M
	if hv <= ne {
		goto bc
	}
	cH = 579
	cI = hv
	goto n
cT:
	hs = 0
	ht = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if hs <= ht {
		hu = ht
		goto cU
	}
	cH = 578
	cI = hs
	goto n
bc:
	hw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hw {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hw + 1
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	nf = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = d
	el = 0
	cp = m.Env.PyObject_VectorcallMethod(m, ng, b+144, int32(-2147483646), el)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hx {
		goto bd
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hy
	if hy != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bd:
	if cp == 0 {
		cH = 580
		cI = el
		goto n
	}
	hz = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < hz {
		goto be
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = hA
	if hA != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
be:
	nh = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(nh)+uint32(_consts[331])))
	Q = Fn856(m, ni)
	a = m.M
	if Q == 0 {
		cH = 581
		cI = el
		goto n
	}
	nj = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	nk = m.G21
	if nj == nk {
		goto cW
	}
	hF = b + 144 | 4
	au = Q
	hG = -2147483647
	cq = 0
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fq
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = fn
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fy
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fj
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cq
	nl = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[332])))
	if X == 0 {
		hN = au
		hO = cq
		goto cY
	}
	hH = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hH {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = hH + 1
cZ:
	l = m.Env.PyObject_Vectorcall(m, au, hF, hG, X)
	a = m.M
	Fn836(m, cq)
	a = m.M
	hI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hI {
		goto bf
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hJ
	if hJ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bf:
	hK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < hK {
		goto bg
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = hL
	if hL != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bg:
	if l != 0 {
		goto c0
	}
	hM = 0
	hN = hM
	hO = hM
cY:
	i8 = hN
	i9 = 581
	ja = 0
	jb = hO
c1:
	eG = i8
	eH = c
	eI = h
	eJ = i9
	eK = e
	eL = ja
	eM = jb
	goto aX
cW:
	em = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	en = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < hB {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = hB + 1
c2:
	hC = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < hC {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = hC + 1
c3:
	hD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hD {
		goto bh
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hE
	if hE != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bh:
	hF = b + 144
	au = em
	hG = 2
	cq = en
	goto cX
c0:
	hP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	nm = m.G31
	if hP == nm {
		goto c4
	}
	nn = m.G32
	if hP != nn {
		goto c5
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hQ != 3 {
		bd = hQ
		goto bi
	}
	hR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(hR)))
	hS = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < hS {
		eo = hR
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = hS + 1
	no = *(*int32)(unsafe.Add(a, uint32(l)+12))
	eo = no
c6:
	cs = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < hT {
		hU = eo
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = hT + 1
	np = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hU = np
c7:
	ep = *(*int32)(unsafe.Add(a, uint32(hU)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(ep)))
	if hV <= 1073741823 {
		h3 = hV
		h4 = cs
		h5 = cr
		es = ep
		goto bj
	}
	be = cs
	bf = cr
	bg = ep
bk:
	h6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < h6 {
		n = be
		q = bf
		o = bg
		goto o
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h7
	if h7 == 0 {
		id = l
		ie = be
		ig = bf
		ih = bg
		goto bl
	}
	n = be
	q = bf
	o = bg
o:
	ii = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ii {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ii + 1
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	nD = m.G1
	nE = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	et = 0
	cw = m.Env.PyObject_VectorcallMethod(m, nE, b+144, int32(-2147483646), et)
	a = m.M
	ij = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ij {
		goto bm
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ik
	if ik != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bm:
	if cw != 0 {
		goto c9
	}
	t = 589
	u = d
	v = et
	w = c
	x = n
	y = q
	z = o
	A = h
	B = e
	goto a
Y:
	i7 = 0
	j1 = l
	j2 = i7
	j3 = c
	j4 = eE
	j5 = h
	j6 = i7
	j7 = eF
	j8 = e
	goto aA
Z:
	i5 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < i5 {
		goto bn
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = i6
	if i6 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bn:
	n1 = Fn1018(m)
	a = m.M
	if n1 != 0 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eB
	n2 = m.G1
	n3 = m.G22
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	n5 = m.Env.PyErr_Format(m, n4, n2+45284, b+128)
	a = m.M
da:
	i8 = av
	i9 = 581
	ja = eD
	jb = 0
	goto c1
bl:
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
	n = ie
	q = ig
	o = ih
	goto o
db:
	h8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < h8 {
		goto bo
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = h9
	if h9 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bo:
	nx = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(ny)+112))
	av = m.T0[cv].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if av != 0 {
		goto dc
	}
	ia = 0
	eB = nx + 21920
	eC = ia
	eD = ia
	goto Z
bp:
	eE = 0
	eF = 581
	goto Y
c5:
	r = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if r != 0 {
		goto db
	}
	goto bp
bj:
	*(*int32)(unsafe.Add(a, uint32(es))) = h3 + 1
	be = h4
	bf = h5
	bg = es
	goto bk
dd:
	ct = *(*int32)(unsafe.Add(a, uint32(l)+16))
	h0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < h0 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = h0 + 1
de:
	cu = *(*int32)(unsafe.Add(a, uint32(l)+20))
	h1 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < h1 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = h1 + 1
df:
	er = *(*int32)(unsafe.Add(a, uint32(l)+24))
	h2 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741824 <= h2 {
		be = cu
		bf = ct
		bg = er
		goto bk
	}
	h3 = h2
	h4 = cu
	h5 = ct
	es = er
	goto bj
bi:
	if bd < 4 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 3
	nq = m.G1
	nr = m.G22
	ns = *(*int32)(unsafe.Add(a, uint32(nr)))
	nt = m.Env.PyErr_Format(m, ns, nq+104371, b+96)
	a = m.M
	goto bp
c4:
	hW = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hW == 3 {
		goto dd
	}
	bd = hW
	goto bi
dg:
	eq = 0
	hX = 581
	if bd < eq {
		eE = eq
		eF = hX
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bd
	hY = m.G1
	if bd == 1 {
		goto dh
	}
	hZ = 21920
di:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hY + hZ
	nu = m.G22
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	nw = m.Env.PyErr_Format(m, nv, hY+45284, b+112)
	a = m.M
	eE = eq
	eF = hX
	goto Y
dh:
	hZ = 104833
	goto di
dc:
	nz = m.G1
	aw = m.T0[cv].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if aw == 0 {
		eB = nz + 104833
		eC = 1
		eD = 0
		goto Z
	}
	nA = m.G1
	bh = m.T0[cv].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bh == 0 {
		eB = nA + 21920
		eC = 2
		eD = aw
		goto Z
	}
	nB = m.T0[cv].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	nC = Fn1016(m, nB, 3)
	a = m.M
	if !(0 <= nC) {
		bD = 0
		aB = av
		bE = r
		bF = d
		bG = c
		bH = h
		bI = 581
		bJ = f
		bK = e
		bL = aw
		bM = bh
		goto l
	}
	ib = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ib {
		n = aw
		q = av
		o = bh
		goto o
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ic
	if ic != 0 {
		n = aw
		q = av
		o = bh
		goto o
	}
	id = r
	ie = aw
	ig = av
	ih = bh
	goto bl
c9:
	il = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < il {
		goto bq
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = im
	if im != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bq:
	nF = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[326])))
	nG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	io = *(*int32)(unsafe.Add(a, uint32(nG)+72))
	if io == 0 {
		goto dj
	}
	nH = m.T0[io].(func(*base.Module, int32, int32) int32)(m, e, in)
	a = m.M
	L = nH
dk:
	if L != 0 {
		goto dl
	}
	t = 590
	u = d
	v = et
	w = c
	x = n
	y = q
	z = o
	A = h
	B = e
	goto a
dj:
	nI = m.Env.PyObject_GetAttr(m, e, in)
	a = m.M
	L = nI
	goto dk
dl:
	nJ = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[334])))
	nK = *(*int32)(unsafe.Add(a, uint32(L)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(nK)+72))
	if iq == 0 {
		goto dm
	}
	nL = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, L, ip)
	a = m.M
	g = nL
dn:
	if g != 0 {
		goto do
	}
	j9 = L
	ka = 0
	kb = n
	kc = c
	kd = q
	ke = h
	kf = o
	kg = 590
	kh = e
	goto az
dm:
	nM = m.Env.PyObject_GetAttr(m, L, ip)
	a = m.M
	g = nM
	goto dn
do:
	ir = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ir {
		goto br
	}
	is = ir + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = is
	if is != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
br:
	nN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+64))
	if nO == 0 {
		goto dp
	}
	it = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < it {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = it + 1
dq:
	nP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nQ = m.G21
	if nP == nQ {
		goto dr
	}
	cx = b + 148
	Y = f
	bk = 0
	cy = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bk
	R = Fn878(m, Y, cx, cy)
	a = m.M
	Fn836(m, bk)
	a = m.M
	iy = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < iy {
		goto bs
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = iz
	if iz != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
bs:
	if R != 0 {
		goto ds
	}
	t = 592
	u = d
	v = g
	w = c
	x = n
	y = q
	z = o
	A = h
	B = e
	goto a
b:
	br = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if br != 0 {
		goto dt
	}
	t = 598
	u = d
	v = g
	w = c
	x = n
	y = q
	z = o
	A = h
	B = e
	goto a
ab:
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
	goto b
dp:
	iX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iX {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iX + 1
du:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
	nZ = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c
	cG = m.Env.PyObject_VectorcallMethod(m, n0, b+144, int32(-2147483646), int32(0))
	a = m.M
	iY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iY {
		goto bt
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iZ
	if iZ != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bt:
	if cG != 0 {
		goto dv
	}
	t = 597
	u = d
	v = g
	w = c
	x = n
	y = q
	z = o
	A = h
	B = e
	goto a
dr:
	bi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < iu {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = iu + 1
dw:
	iv = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iv {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = iv + 1
dx:
	eu = 2
	ev = b + 144
	iw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < iw {
		cx = ev
		Y = bi
		bk = bj
		cy = eu
		goto aa
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ix
	if ix != 0 {
		cx = ev
		Y = bi
		bk = bj
		cy = eu
		goto aa
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	cx = ev
	Y = bi
	bk = bj
	cy = eu
	goto aa
ds:
	nR = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[335])))
	nS = *(*int32)(unsafe.Add(a, uint32(R)+4))
	iB = *(*int32)(unsafe.Add(a, uint32(nS)+72))
	if iB == 0 {
		goto dy
	}
	nT = m.T0[iB].(func(*base.Module, int32, int32) int32)(m, R, iA)
	a = m.M
	Z = nT
dz:
	if Z != 0 {
		goto dA
	}
	dC = d
	dD = g
	dE = c
	dF = n
	dG = q
	dH = o
	dI = h
	dJ = 592
	dK = f
	dL = e
	dM = R
	goto aq
dy:
	nU = m.Env.PyObject_GetAttr(m, R, iA)
	a = m.M
	Z = nU
	goto dz
dA:
	iC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < iC {
		goto bu
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = iD
	if iD != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bu:
	iE = m.Env.PyObject_Size(m, Z)
	a = m.M
	if iE == -1 {
		dq = d
		dr = g
		ds = c
		dt = n
		du = q
		dv = o
		dw = h
		dx = 592
		dy = f
		dz = e
		dA = Z
		dB = 0
		goto ar
	}
	iF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iF {
		goto bv
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iG
	if iG != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bv:
	cz = *(*int32)(unsafe.Add(a, uint32(g)))
	if iE != 1 {
		goto dB
	}
	if 1073741823 < cz {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cz + 1
dC:
	nV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nW = m.G21
	if nV == nW {
		goto dD
	}
	bn = 0
	cA = b + 148
	aa = g
	cB = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bn
	cC = Fn878(m, aa, cA, cB)
	a = m.M
	Fn836(m, bn)
	a = m.M
	iL = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iL {
		goto bw
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iM
	if iM != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bw:
	if cC != 0 {
		goto dE
	}
	t = 593
	u = d
	v = g
	w = c
	x = n
	y = q
	z = o
	A = h
	B = e
	goto a
dB:
	if 1073741823 < cz {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cz + 1
dF:
	nX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	nY = m.G21
	if nX == nY {
		goto dG
	}
	bq = 0
	cD = b + 148
	ab = g
	cE = -2147483646
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bq
	cF = Fn878(m, ab, cD, cE)
	a = m.M
	Fn836(m, bq)
	a = m.M
	iT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < iT {
		goto bx
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = iU
	if iU != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bx:
	if cF != 0 {
		goto dH
	}
	t = 595
	u = d
	v = g
	w = c
	x = n
	y = q
	z = o
	A = h
	B = e
	goto a
dD:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	iH = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < iH {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = iH + 1
dI:
	iI = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < iI {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = iI + 1
dJ:
	ew = 2
	ex = b + 144
	iJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iJ {
		bn = bm
		cA = ex
		aa = bl
		cB = ew
		goto ac
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iK
	if iK != 0 {
		bn = bm
		cA = ex
		aa = bl
		cB = ew
		goto ac
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bn = bm
	cA = ex
	aa = bl
	cB = ew
	goto ac
dE:
	iN = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < iN {
		goto b
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = iO
	if iO == 0 {
		eA = cC
		goto ab
	}
	goto b
dG:
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(g)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < iP {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = iP + 1
dK:
	iQ = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iQ {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = iQ + 1
dL:
	ey = 3
	ez = b + 144
	iR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iR {
		bq = bp
		cD = ez
		ab = bo
		cE = ey
		goto ad
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iS
	if iS != 0 {
		bq = bp
		cD = ez
		ab = bo
		cE = ey
		goto ad
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bq = bp
	cD = ez
	ab = bo
	cE = ey
	goto ad
dH:
	iV = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < iV {
		goto b
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = iW
	if iW == 0 {
		eA = cF
		goto ab
	}
	goto b
dv:
	i0 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < i0 {
		goto b
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = i1
	if i1 != 0 {
		goto b
	}
	eA = cG
	goto ab
dt:
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i2 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i2 + 1
dM:
	*(*int32)(unsafe.Add(a, uint32(br)+16)) = c
	i3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < i3 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = i3 + 1
dN:
	*(*int32)(unsafe.Add(a, uint32(br)+20)) = n
	i4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i4 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = i4 + 1
dO:
	*(*int32)(unsafe.Add(a, uint32(br)+24)) = o
	aO = br
	aP = d
	aQ = g
	aR = c
	aS = n
	aT = q
	aU = o
	aV = h
	aW = f
	aX = e
	goto E
aI:
	if je == 0 {
		goto dP
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(je)+12))
	if n7 != 0 {
		n8 = Fn872(m, s, N)
		a = m.M
		ac = n8
		goto aJ
	}
dP:
	n9 = Fn873(m, s, N)
	a = m.M
	ac = n9
	goto aJ
cf:
	eP = *(*int32)(unsafe.Add(a, uint32(H)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(H)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < jl {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = jl + 1
dQ:
	jm = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < jm {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(eP))) = jm + 1
dR:
	jn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jn {
		goto by
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = jo
	if jo != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
by:
	ay = eQ
	bs = eP
	jp = b + 144
	jq = 3
	goto cg
bz:
	jV = 573
	jW = eR
	jX = S
	goto aU
ch:
	jB = m.Env.PyErr_Occurred(m)
	a = m.M
	if jB == 0 {
		goto dS
	}
	oe = m.G16
	of = *(*int32)(unsafe.Add(a, uint32(oe)))
	og = m.Env.PyErr_GivenExceptionMatches(m, jB, of)
	a = m.M
	if og == 0 {
		goto bz
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dS:
	jC = Fn871(m, eS)
	a = m.M
	if jC == 0 {
		goto bz
	}
	O = jC
	goto aQ
ci:
	eT = *(*int32)(unsafe.Add(a, uint32(O)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(O)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < jD {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = jD + 1
dT:
	jE = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < jE {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(eT))) = jE + 1
dU:
	jF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < jF {
		goto bA
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = jG
	if jG != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bA:
	jH = 2
	jI = b + 144
	ad = eU
	az = eT
	goto cj
cm:
	cJ = m.Env.PyDict_New(m)
	a = m.M
	if cJ == 0 {
		bu = 0
		t = 574
		u = d
		v = bu
		w = T
		x = bu
		y = bu
		z = bu
		A = bu
		B = S
		goto a
	}
	jT = 574
	cK = 0
	eV = m.Env.PySet_New(m, cK)
	a = m.M
	if eV == cK {
		e4 = cJ
		e5 = d
		e6 = T
		e7 = cK
		e8 = jT
		e9 = f
		fa = S
		goto O
	}
	bv = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if bv == 0 {
		eW = 0
		bD = eW
		aB = cJ
		bE = eW
		bF = d
		bG = T
		bH = cK
		bI = jT
		bJ = f
		bK = S
		bL = eW
		bM = eV
		goto l
	}
	jU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jU {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = jU + 1
dV:
	*(*int32)(unsafe.Add(a, uint32(bv)+24)) = eV
	*(*int32)(unsafe.Add(a, uint32(bv)+20)) = cJ
	*(*int32)(unsafe.Add(a, uint32(bv)+16)) = T
	bw = 0
	aO = bv
	aP = d
	aQ = bw
	aR = T
	aS = bw
	aT = bw
	aU = bw
	aV = bw
	aW = f
	aX = S
	goto E
}
