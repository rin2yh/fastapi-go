//go:build !arm64 && !amd64

package p6

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p5"
	"unsafe"
)

func Fn234(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+707712)
	return b
}
func Fn6749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, RR, b, c, RS, RT, hx, r9, RU, RV, RW, sa, RX, hy, RY, b1 int32
	var sb, sc, RZ, R0, R1, sd, hz, R2, se, R3, R4, sf, R5, sg, R6, R7 int32
	var sh, R8, hA, R9, Sa, si, Sb, sj, Sc, Sd, sk, hB, Se, Sf, di, sl int32
	var sm, sn, Sg, Sh, hC, dj, so, dk, Si, Sj, hD, b2, sp, sq, hE, hF int32
	var hG, sr, ss, ao, dl, dm, hH, Sk, Sl, st, su, hI, sv, sw, bb, Sm int32
	var Sn, sx, sy, So, sz, Sp, Sq, sA, sB, Sr, sC, Ss, St, Su, sD, hJ int32
	var Sv, sE, Sw, Sx, U, sF, Sy, sG, sH, Sz, SA, sI, SB, dn, sJ, sK int32
	var sL, sM, sN, sO, SC, SD, SE, SF, hK, sP, SG, sQ, hL, sR, sS, sT int32
	var SH, SI, SJ, SK, sU, SL, do, sV, SM, SN, SO, SP, sW, SQ, sX, SR int32
	var SS, L, sY, ST, SU, SV, SW, sZ, s0, s1, s2, b3, SX, SY, s3, dp int32
	var SZ, dq, s4, S0, S1, S2, S3, s5, S4, s6, S5, S6, hM, hN, S7, S8 int32
	var hO, hP, s7, s8, hQ, hR, hS, s9, ta, dr, ds, S9, Ta, Tb, tb, tc int32
	var Tc, hT, td, te, hU, tf, tg, hV, hW, Td, Te, b4, th, Tf, Tg, hX int32
	var hY, ti, tj, hZ, h0, h1, tk, tl, dt, du, dv, Th, Ti, tm, Tj, h2 int32
	var tn, to, tp, tq, tr, Tk, dw, ts, Tl, Tm, Tn, To, tt, Tp, tu, Tq int32
	var Tr, V, Ts, Tt, Tu, Tv, tv, tw, Tw, dx, tx, ty, tz, dy, Tx, tA int32
	var h3, Ty, tB, Tz, TA, bc, h4, h5, TB, tC, TC, tD, TD, TE, h6, h7 int32
	var tE, tF, dz, TF, TG, TH, tG, h8, tH, tI, dA, tJ, tK, TI, TJ, TK int32
	var h9, tL, tM, tN, tO, TL, tP, ia, TM, tQ, TN, TO, Q, tR, ib, TP int32
	var tS, TQ, TR, TS, TT, TU, TV, TW, TX, TY, TZ, T1, T2, b5, ic, tT int32
	var tU, aC, id, T3, tV, T4, T5, T6, T7, T8, T9, Ua, Ub, Uc, Ud, Ue int32
	var Uf, b6, Ug, dB, tW, Uh, Ui, Uj, Uk, tX, Ul, tY, Um, Un, B, ie int32
	var dC, ig, Uo, tZ, Up, Uq, Ur, Us, Ut, Uu, Uv, Uw, Ux, Uy, Uz, dD int32
	var t0, t1, ih, ii, ij, UA, UB, UC, UD, UE, t2, ik, il, im, in, t3 int32
	var t4, bd, io, t5, t6, ip, t7, t8, iq, t9, ua, UF, UG, ub, UH, UI int32
	var uc, ud, UJ, UK, ue, UL, be, uf, UM, UN, UO, UP, UQ, UR, US, ug int32
	var uh, ui, UT, bf, uj, UU, UV, UW, UX, UY, UZ, U0, uk, ul, um, un int32
	var uo, U1, U2, up, uq, U3, ur, ir, U4, us, U5, U6, bg, is, b7, ut int32
	var U7, U8, bh, b8, U9, Va, Vb, uu, Vc, Vd, uv, uw, ux, uy, it, uz int32
	var uA, iu, Ve, Vf, Vg, uB, Vh, Vi, Vj, iv, Vk, Vl, iw, ix, uC, uD int32
	var iy, iz, iA, uE, uF, dE, dF, Vm, Vn, Vo, Vp, Vq, uG, uH, Vr, iB int32
	var uI, uJ, iC, uK, uL, dG, Vs, uM, iD, Vt, uN, Vu, Vv, R, iE, dH int32
	var dI, Vw, Vx, Vy, Vz, VA, VB, iF, iG, VC, iH, uO, VD, VE, uP, uQ int32
	var uR, iI, uS, uT, uU, VF, uV, iJ, uW, uX, uY, VG, VH, VI, iK, iL int32
	var uZ, u0, iM, u1, VJ, u2, iN, VK, u3, VL, VM, bi, VN, VO, VP, u4 int32
	var VQ, dJ, u5, u6, u7, u8, dK, u9, va, dL, vb, iO, VR, VS, VT, vc int32
	var vd, ve, iP, vf, vg, vh, VU, VV, VW, VX, ap, VY, VZ, V0, V1, vi int32
	var vj, vk, vl, V2, iQ, V3, b9, vm, vn, V4, V5, V6, vo, iR, vp, iS int32
	var vq, V7, vr, iT, V8, vs, V9, Wa, W, vt, vu, vv, Wb, Wc, Wd, vw int32
	var vx, iU, vy, vz, dM, aD, We, Wf, Wg, Wh, vA, vB, vC, Wi, bj, vD int32
	var Wj, Wk, Wl, Wm, Wn, Wo, Wp, vE, vF, vG, vH, Wq, iV, Wr, ca, vI int32
	var vJ, Ws, Wt, Wu, vK, X, Wv, vL, Ww, vM, Wx, Wy, iW, vN, vO, vP int32
	var dN, vQ, Wz, vR, iX, WA, WB, WC, dO, vS, vT, iY, vU, vV, dP, iZ int32
	var i0, WD, WE, WF, WG, dQ, vW, WH, vX, dR, WI, WJ, WK, WL, vY, vZ int32
	var i1, WM, WN, v0, i2, v1, v2, v3, dS, v4, WO, v5, dT, WP, WQ, WR int32
	var WS, i3, i4, i5, WT, WU, v6, dU, v7, WV, v8, v9, WW, i6, WX, WY int32
	var WZ, aE, W0, W1, W2, W3, i7, wa, W4, wb, dV, wc, wd, dW, we, W5 int32
	var wf, dX, W6, W7, W8, W9, wg, wh, wi, i8, wj, wk, wl, wm, Xa, Xb int32
	var Xc, i9, ja, wn, wo, wp, wq, dY, wr, Xd, ws, dZ, Xe, Xf, Xg, Xh int32
	var wt, wu, jb, wv, ww, wx, wy, Xi, Xj, Xk, wz, jc, jd, wA, wB, wC int32
	var wD, Xl, je, Xm, cb, wE, wF, Xn, Xo, Xp, wG, jf, wH, cc, Xq, wI int32
	var wJ, jg, wK, Xr, wL, jh, wM, wN, ji, wO, Xs, wP, jj, wQ, wR, d0 int32
	var wS, wT, wU, d1, wV, wW, wX, d2, wY, wZ, Xt, Xu, w0, Xv, jk, Xw int32
	var cd, w1, w2, Xx, Xy, Xz, w3, jl, ce, XA, w4, w5, w6, w7, w8, jm int32
	var w9, XB, bk, XC, xa, jn, XD, xb, XE, XF, xc, xd, jo, xe, xf, jp int32
	var xg, XG, xh, jq, XH, xi, XI, XJ, aF, xj, XK, xk, xl, XL, XM, xm int32
	var XN, d3, xn, xo, jr, xp, xq, xr, xs, XO, XP, XQ, XR, js, xt, XS int32
	var xu, jt, xv, xw, xx, XT, XU, XV, XW, xy, xz, xA, XX, ju, XY, d4 int32
	var xB, xC, XZ, X0, X1, xD, xE, X2, d5, xF, X3, X4, X5, X6, xG, X7 int32
	var xH, X8, X9, jv, d6, aq, jw, Ya, Yb, jx, jy, xI, xJ, jz, jA, jB int32
	var xK, xL, d7, d8, Yc, Yd, xM, Ye, cf, xN, Yf, xO, Yg, Yh, d9, xP int32
	var xQ, jC, xR, xS, jD, xT, xU, jE, xV, xW, xX, jF, Yi, xY, xZ, aG int32
	var Yj, x0, x1, jG, Yk, Yl, A, x2, Ym, x3, x4, x5, aH, x6, x7, x8 int32
	var ea, Yn, jH, x9, Yo, jI, jJ, ya, yb, jK, jL, jM, yc, yd, eb, ec int32
	var jN, Yp, Yq, Yr, ed, ye, yf, jO, yg, yh, yi, ee, yj, yk, jP, yl int32
	var ym, Ys, jQ, ar, Yt, yn, cg, yo, ef, yp, Yu, yq, jR, jS, yr, ys int32
	var Yv, jT, Yw, ch, yt, yu, Yx, Yy, Yz, jU, eg, jV, YA, yv, YB, YC int32
	var YD, YE, yw, YF, YG, YH, YI, yx, YJ, YK, YL, YM, YN, jW, jX, yy int32
	var yz, jY, jZ, j0, yA, yB, eh, ei, YO, YP, YQ, j1, YR, YS, YT, YU int32
	var YV, ci, yC, YW, yD, YX, YY, ej, yE, yF, j2, yG, yH, j3, yI, yJ int32
	var yK, yL, yM, j4, yN, yO, YZ, bl, bm, bn, Y0, Y1, Y2, yP, Y3, yQ int32
	var Y4, Y5, cj, Y6, yR, j5, Y7, yS, Y8, Y9, yT, j6, yU, yV, yW, Za int32
	var yX, j7, Zb, yY, Zc, Zd, ck, Ze, yZ, j8, Zf, y0, Zg, Zh, y1, j9 int32
	var y2, y3, y4, y5, y6, ek, y7, y8, y9, el, za, zb, zc, aI, Zi, zd int32
	var Zj, ze, Zk, Zl, Zm, zf, Zn, Zo, Zp, Zq, aJ, zg, zh, zi, zj, zk int32
	var Zr, Zs, zl, zm, cl, Y, Z, em, zn, zo, aK, D, zp, en, zq, zr int32
	var zs, eo, zt, zu, zv, ep, zw, zx, zy, eq, zz, zA, zB, zC, Zt, Zu int32
	var Zv, er, Zw, zD, Zx, Zy, Zz, zE, ZA, ZB, ZC, ZD, E, zF, zG, ka int32
	var zH, zI, zJ, ZE, ZF, ZG, ZH, ZI, kb, zK, zL, zM, ZJ, ZK, ZL, ZM int32
	var kc, es, zN, zO, zP, et, zQ, zR, zS, eu, zT, zU, zV, zW, ev, ZN int32
	var ew, ex, zX, zY, zZ, z0, z1, z2, ey, z3, ZO, ZP, ZQ, ZR, z4, ZS int32
	var z5, ZT, ZU, ez, kd, z6, z7, z8, ZV, ZW, ZX, eA, z9, ZY, ZZ, Z0 int32
	var Z1, Aa, Z2, Ab, Z3, Z4, aa, ke, Z5, Z6, Z7, Z8, Ac, Ad, Z9, eB int32
	var Ae, Af, Ag, kf, aaa, aab, kg, cm, aac, aad, aae, aaf, Ah, Ai, Aj, kh int32
	var eC, Ak, Al, aag, aah, aai, Am, An, aaj, aak, aal, aam, ki, cn, aan, aao int32
	var aap, aaq, kj, kk, Ao, kl, Ap, Aq, aar, km, aas, bo, Ar, aat, aau, aav int32
	var aaw, aax, aay, aaz, As, At, Au, Av, eD, Aw, aaA, aaB, aaC, aaD, Ax, aaE int32
	var Ay, aaF, aaG, kn, co, Az, eE, AA, aaH, aaI, aaJ, aaK, AB, aaL, AC, aaM int32
	var aaN, ab, AD, aaO, aaP, aaQ, aaR, aaS, aaT, aaU, AE, ko, AF, AG, kp, aaV int32
	var AH, kq, AI, AJ, AK, aaW, aaX, aaY, aaZ, AL, kr, AM, AN, ks, AO, AP int32
	var aa0, AQ, kt, AR, ku, AS, aa1, aa2, aa3, AT, AU, aa4, aa5, aa6, aa7, kv int32
	var cp, aa8, aa9, aba, abb, kw, kx, AV, ky, AW, AX, abc, bp, abd, abe, AY int32
	var cq, abf, eF, AZ, abg, abh, abi, abj, A0, abk, A1, abl, abm, kz, kA, abn int32
	var abo, kB, kC, A2, A3, kD, kE, kF, A4, A5, eG, eH, abp, abq, abr, A6 int32
	var abs, abt, kG, A7, A8, kH, A9, Ba, kI, aL, abu, abv, abw, abx, Bb, Bc int32
	var aby, eI, Bd, Be, Bf, Bg, eJ, Bh, abz, Bi, eK, abA, abB, abC, abD, Bj int32
	var Bk, abE, abF, cr, Bl, abG, abH, kJ, kK, Bm, Bn, kL, kM, kN, Bo, Bp int32
	var eL, eM, abI, abJ, kO, abK, abL, abM, kP, Bq, Br, Bs, Bt, Bu, kQ, abN int32
	var abO, Bv, kR, kS, kT, Bw, abP, abQ, abR, cs, abS, abT, abU, abV, kU, kV int32
	var Bx, kW, By, Bz, kX, abW, abX, kY, kZ, BA, BB, k0, k1, k2, BC, BD int32
	var eN, eO, abY, abZ, ab0, BE, ab1, ab2, k3, BF, BG, BH, k4, BI, BJ, BK int32
	var BL, k5, k6, eP, BM, BN, ab3, ab4, ab5, BO, BP, ab6, ab7, ab8, ab9, k7 int32
	var ct, aca, acb, acc, acd, k8, k9, BQ, la, BR, BS, ace, cu, acf, acg, BT int32
	var eQ, ach, BU, lb, aci, BV, acj, ack, lc, ld, acl, acm, le, lf, BW, BX int32
	var lg, lh, li, BY, BZ, eR, eS, acn, aco, acp, B0, acq, acr, lj, B1, B2 int32
	var lk, B3, B4, ll, aM, acs, act, acu, acv, B5, B6, acw, eT, B7, B8, B9 int32
	var Ca, acx, acy, lm, ln, Cb, lo, Cc, acz, cv, acA, acB, lp, lq, Cd, Ce int32
	var lr, ls, lt, Cf, Cg, eU, eV, lu, acC, acD, acE, acF, lv, Ch, Ci, Cj int32
	var acG, lw, acH, acI, acJ, acK, lx, Ck, Cl, Cm, Cn, Co, Cp, ly, Cq, Cr int32
	var Cs, acL, eW, lz, Ct, acM, eX, acN, Cu, acO, Cv, acP, acQ, eY, Cw, acR int32
	var acS, acT, Cx, acU, eZ, Cy, Cz, lA, CA, CB, lB, e0, CC, CD, CE, acV int32
	var lC, CF, lD, CG, acW, lE, acX, cw, CH, CI, acY, acZ, ac0, CJ, lF, bq int32
	var CK, ac1, ac2, ac3, ac4, ac5, ac6, ac7, CL, CM, CN, ac8, e1, CO, ac9, ada int32
	var adb, adc, CP, add, CQ, ade, adf, lG, br, aN, e2, CR, adg, adh, adi, adj int32
	var CS, adk, CT, adl, adm, ac, adn, ado, adp, adq, adr, ads, adt, CU, lH, CV int32
	var CW, e3, adu, CX, lI, CY, CZ, lJ, adv, adw, adx, ady, C0, lK, C1, C2 int32
	var C3, lL, C4, C5, adz, lM, lN, e4, C6, C7, adA, adB, adC, C8, C9, adD int32
	var adE, adF, adG, lO, cx, adH, adI, adJ, adK, lP, lQ, Da, lR, Db, Dc, adL int32
	var cy, adM, adN, Dd, De, adO, e5, Df, adP, adQ, adR, adS, Dg, adT, Dh, adU int32
	var adV, lS, lT, adW, adX, lU, lV, Di, Dj, lW, lX, lY, Dk, Dl, e6, e7 int32
	var adY, adZ, ad0, Dm, ad1, ad2, lZ, Dn, Do, l3, Dp, Dq, l4, Dr, aO, ad3 int32
	var ad4, ad5, ad6, Ds, Dt, ad7, e8, Du, Dv, Dw, l5, bs, l6, l7, Dx, ad8 int32
	var ad9, aea, cz, aeb, aec, aed, aee, l8, l9, Dy, ma, Dz, DA, DB, mb, mc int32
	var md, DC, DD, aef, aeg, aeh, me, cA, aei, aej, aek, ael, mf, mg, DE, mh int32
	var DF, DG, DH, mi, mj, aem, aen, cB, aeo, aep, DI, aeq, aer, aes, aet, DJ int32
	var aeu, aev, aew, aex, aey, mk, ml, DK, DL, mm, mn, mo, DM, DN, e9, fa int32
	var aez, aeA, aeB, aeC, aeD, cC, DO, aeE, DP, aeF, aeG, aeH, mp, DQ, DR, mq int32
	var DS, DT, mr, DU, ms, aeI, aeJ, DV, DW, mt, DX, DY, aeK, aeL, aeM, DZ int32
	var mu, D0, aeN, aeO, aeP, aeQ, aeR, mv, aeS, aeT, mw, mx, D1, D2, my, mz int32
	var mA, D3, D4, fb, fc, aeU, aeV, aeW, aeX, aeY, aeZ, mB, D5, D6, mC, D7 int32
	var D8, mD, D9, mE, Ea, Eb, Ec, ae0, Ed, mF, ae1, Ee, ae2, ae3, bt, ae4 int32
	var Ef, ae5, Eg, ae6, ae7, mG, mH, Eh, Ei, mI, Ej, fd, Ek, ae8, ae9, afa int32
	var afb, El, afc, Em, afd, afe, bu, mJ, mK, aff, En, afg, Eo, afh, afi, mL int32
	var mM, Ep, Eq, Er, afj, Es, mN, afk, Et, afl, afm, mO, mP, Eu, Ev, mQ int32
	var afn, afo, afp, afq, afr, afs, mR, Ew, Ex, mS, Ey, Ez, fe, EA, EB, cD int32
	var aft, afu, EC, as, afv, ff, ED, afw, afx, afy, afz, EE, afA, EF, afB, afC int32
	var mT, mU, afD, afE, mV, mW, EG, EH, mX, mY, mZ, EI, EJ, fg, fh, afF int32
	var afG, afH, EK, afI, afJ, m0, EL, EM, m1, EN, EO, m2, aP, afK, afL, afM int32
	var afN, EP, EQ, afO, fi, ER, ES, ET, fj, EU, afP, afQ, EV, afR, fk, EW int32
	var afS, afT, afU, afV, EX, afW, EY, afX, afY, m3, m4, afZ, af0, m5, m6, EZ int32
	var E0, m7, m8, m9, E1, E2, fl, fm, af1, af2, af3, E3, af4, af5, na, E4 int32
	var E5, nb, E6, E7, nc, aQ, af6, af7, af8, af9, E8, E9, aga, fn, Fa, Fb int32
	var Fc, aR, agb, fo, Fd, agc, agd, age, agf, Fe, agg, Ff, agh, agi, nd, cE int32
	var Fg, fp, Fh, agj, agk, agl, agm, Fi, agn, Fj, ago, agp, ad, Fk, agq, agr int32
	var ags, agt, agu, agv, agw, Fl, ne, Fm, Fn, nf, agx, Fo, ng, Fp, Fq, Fr int32
	var agy, agz, agA, agB, Fs, nh, Ft, Fu, fq, ni, Fv, Fw, agC, nj, agD, agE int32
	var Fx, nk, agF, fr, Fy, agG, agH, agI, agJ, Fz, agK, FA, agL, agM, nl, nm int32
	var agN, agO, nn, no, FB, FC, np, nq, nr, FD, FE, fs, ft, agP, agQ, agR int32
	var FF, agS, agT, ns, FG, FH, nt, FI, FJ, aS, agU, agV, agW, agX, FK, FL int32
	var agY, fu, FM, FN, FO, bv, nu, nv, FP, agZ, ag0, ag1, FQ, ag2, ag3, ag4 int32
	var ag5, cF, ag6, ag7, ag8, ag9, nw, nx, FR, ny, FS, FT, aha, fv, FU, ahb int32
	var FV, FW, nz, FX, FY, nA, ahc, FZ, F0, F1, ahd, ahe, cG, nB, ahf, ahg int32
	var F2, ahh, ahi, ahj, ahk, F3, ahl, ahm, ahn, aho, ahp, nC, nD, F4, F5, nE int32
	var nF, nG, F6, F7, fw, fx, ahq, ahr, ahs, aht, ahu, cH, F8, ahv, F9, ahw int32
	var ahx, ahy, nH, Ga, Gb, nI, Gc, Gd, Ge, Gf, ahz, ahA, Gg, ahB, ahC, ahD int32
	var nJ, cI, Gh, ahE, ahF, ahG, ahH, Gi, fy, Gj, ahI, ahJ, ahK, ahL, ahM, ahN int32
	var ahO, ahP, ahQ, ahR, Gk, nK, Gl, Gm, nL, ahS, Gn, Go, Gp, ahT, Gq, nM int32
	var ahU, Gr, ahV, ahW, bw, nN, aT, ahX, Gs, ahY, Gt, ahZ, ah0, nO, nP, Gu int32
	var Gv, nQ, Gw, fz, Gx, ah1, ah2, ah3, ah4, Gy, ah5, Gz, ah6, ah7, bx, nR int32
	var ah8, GA, ah9, GB, aia, aib, nS, nT, GC, GD, GE, aic, GF, nU, aid, GG int32
	var aie, aif, nV, nW, GH, GI, nX, aig, aih, aii, aij, aik, ail, nY, GJ, GK int32
	var nZ, GL, GM, n0, fA, GN, GO, aim, ain, GP, fB, aio, aip, GQ, aiq, air int32
	var ais, fC, GR, ait, aiu, aiv, aiw, GS, aix, GT, aiy, aiz, n1, aiA, aiB, GU int32
	var aiC, aiD, aiE, n2, aiF, aiG, n3, n4, GV, GW, n5, n6, n7, GX, GY, fD int32
	var fE, aiH, aiI, GZ, aiJ, aiK, aiL, cJ, G2, aiM, G3, aiN, aiO, aiP, n8, G6 int32
	var G7, n9, G8, Ha, oa, Hb, Hc, Hd, He, Hf, ob, Hg, Hh, Hi, aiQ, oc int32
	var Hj, Hk, aiR, od, aiS, cK, Hl, Hm, aiT, aiU, aiV, Hn, oe, Ho, aiW, Hp int32
	var of, Hq, Hr, Hs, aiX, Ht, og, aiY, Hu, aiZ, ai0, aU, Hv, Hw, ai1, fF int32
	var Hx, ai2, ai3, ai4, ai5, Hy, ai6, Hz, ai7, ai8, cL, HA, ai9, HB, oh, aja int32
	var HC, ajb, ajc, HD, HE, oi, HF, HG, oj, HH, ajd, HI, ok, HJ, HK, HL int32
	var HM, aje, ol, ajf, cM, HN, HO, ajg, ajh, aji, HP, om, fG, ajj, ajk, HQ int32
	var ajl, ajm, ajn, ajo, HR, ajp, ajq, ajr, ajs, ajt, on, oo, HS, HT, op, oq int32
	var or, HU, HV, fH, fI, aju, ajv, ajw, ajx, ajy, cN, HW, ajz, HX, ajA, ajB int32
	var fJ, HY, HZ, os, H0, H1, ot, H2, H3, H4, H5, H6, H7, H8, ajC, ajD int32
	var ajE, ajF, ajG, H9, ajH, ajI, fK, Ia, ajJ, ajK, ajL, Ib, ajM, ajN, ou, ajO int32
	var Ic, ov, Id, Ie, ow, If, Ig, ajP, ajQ, cO, Ih, ox, at, ajR, ajS, Ii int32
	var ae, ajT, fL, Ij, ajU, ajV, ajW, ajX, Ik, ajY, Il, ajZ, aj0, oy, oz, aj1 int32
	var aj2, oA, oB, Im, In, oC, oD, oE, Io, Ip, fM, fN, aj3, aj4, Iq, aj5 int32
	var cP, Ir, aj6, Is, aj7, aj8, aj9, oF, It, Iu, oG, Iv, Iw, oH, Ix, Iy int32
	var Iz, IA, aka, akb, t, IB, akc, akd, ake, cQ, akf, akg, oI, oJ, IC, ID int32
	var oK, oL, oM, IE, IF, fO, fP, oN, akh, aki, akj, akk, oO, IG, IH, II int32
	var fQ, IJ, IK, oP, IL, IM, oQ, akl, akm, cR, fR, au, akn, IN, ako, akp int32
	var akq, akr, IO, aks, akt, aku, akv, IP, akw, akx, aky, akz, IQ, akA, akB, akC int32
	var akD, IR, akE, akF, akG, akH, IS, akI, akJ, akK, akL, IT, akM, akN, akO, akP int32
	var IU, akQ, akR, akS, akT, akU, oR, oS, IV, IW, oT, oU, oV, IX, IY, fS int32
	var fT, akV, akW, aV, akX, akY, akZ, ak0, ak1, ak2, ak3, ak4, ak5, cS, IZ, ak6 int32
	var I0, ak7, ak8, ak9, oW, I1, I2, oX, I3, I4, I5, I6, I7, oY, I8, I9 int32
	var ala, alb, alc, ald, ale, oZ, by, bz, Ja, Jb, Jc, Jd, fU, Je, Jf, Jg int32
	var fV, Jh, Ji, Jj, alf, Jk, alg, Jl, alh, ali, alj, Jm, alk, all, alm, aln int32
	var aW, o0, Jn, Jo, Jp, Jq, Jr, Js, Jt, x, C, alo, aX, alp, alq, alr int32
	var als, Ju, alt, alu, alv, o1, S, Jv, Jw, o2, Jx, Jy, Jz, alw, alx, aly int32
	var alz, alA, o3, JA, JB, JC, alB, alC, alD, alE, o4, alF, alG, alH, alI, o5 int32
	var alJ, alK, alL, alM, alN, cT, alO, alP, alQ, alR, JD, JE, JF, JG, alS, o6 int32
	var alT, fW, JH, JI, alU, alV, alW, JJ, JK, JL, alX, fX, JM, alY, alZ, al0 int32
	var JN, al1, al2, JO, al3, JP, al4, al5, al6, fY, al7, al8, al9, ama, amb, amc int32
	var JQ, o7, amd, JR, o8, ame, amf, o9, pa, JS, JT, pb, pc, pd, JU, JV int32
	var fZ, f0, amg, amh, ami, amj, amk, f1, JW, JX, pe, JY, JZ, pf, J0, J1 int32
	var J2, J3, pg, J4, J5, ph, pi, f2, J6, J7, aml, amm, amn, J8, amo, amp int32
	var amq, J9, Ka, amr, ams, amt, amu, pj, Kb, f3, amv, amw, amx, amy, pk, amz int32
	var amA, amB, amC, amD, amE, Kc, pl, amF, amG, amH, amI, Kd, pm, Ke, Kf, pn int32
	var Kg, Kh, po, amJ, Ki, Kj, Kk, Kl, amK, Km, pp, amL, Kn, amM, amN, bA int32
	var pq, f4, amO, Ko, amP, Kp, amQ, amR, pr, ps, Kq, Kr, pt, Ks, f5, Kt int32
	var amS, amT, amU, amV, Ku, amW, Kv, amX, amY, bB, amZ, Kw, am0, Kx, am1, am2 int32
	var pu, pv, Ky, Kz, KA, am3, KB, pw, am4, KC, am5, am6, px, KD, py, KE int32
	var KF, pz, am7, am8, am9, ana, anb, f6, KG, KH, pA, KI, KJ, KK, pB, KL int32
	var KM, KN, f7, KO, KP, pC, KQ, anc, pD, and, f8, KR, KS, ane, anf, ang int32
	var KT, KU, anh, KV, pE, ani, KW, anj, ank, pF, pG, pH, anl, anm, pI, pJ int32
	var KX, KY, pK, pL, pM, KZ, K0, f9, ga, ann, ano, anp, K1, anq, gb, K2 int32
	var K3, pN, K4, K5, K6, pO, K7, K8, K9, aY, anr, ans, ant, anu, La, Lb int32
	var anv, gc, Lc, Ld, Le, Lf, Lg, Lh, Li, pP, anw, Lj, anx, anz, Lk, pQ int32
	var anA, Ll, pR, anB, Lm, anC, anD, gd, Ln, Lo, anE, anF, Lp, pS, Lq, Lr int32
	var Ls, anG, Lt, pT, anH, Lu, anI, anJ, ge, Lv, Lw, Lx, anK, anL, anM, pU int32
	var Ly, Lz, gf, anN, anO, LA, anP, anQ, anR, anS, LB, anT, anU, anV, anW, anX int32
	var pV, pW, LC, LD, pX, pY, pZ, LE, LF, gg, gh, anY, anZ, an0, an1, an2 int32
	var cU, LG, an3, LH, an4, an5, gi, LI, LJ, p0, LK, LL, p1, LM, LN, LO int32
	var LP, p2, LQ, an6, p3, an7, gj, LR, LS, an8, an9, aoa, LT, p4, LU, LV int32
	var LW, aob, aoc, aod, LX, p5, LY, aoe, aof, aog, aoh, aoi, p6, aoj, aok, p7 int32
	var p8, LZ, L0, p9, qa, qb, Ma, Mb, gk, gl, aol, aom, aon, aoo, aop, aoq int32
	var qc, Mc, Md, qd, Me, Mf, Mg, qe, Mh, Mi, Mj, aor, Mk, qf, aos, Ml int32
	var aot, aou, gm, Mm, Mn, Mo, aov, aow, aox, qg, Mp, Mq, Mr, aoy, Ms, qh int32
	var aoz, Mt, aoA, aoB, gn, Mu, Mv, Mw, aoC, aoD, aoE, qi, Mx, My, Mz, aoF int32
	var MA, qj, aoG, MB, aoH, aoI, bC, qk, aZ, aoJ, MC, aoK, MD, aoL, aoM, ql int32
	var qm, ME, MF, qn, MG, gp, MH, aoN, aoO, aoP, aoQ, MI, aoR, MJ, aoS, aoT int32
	var bD, qo, aoU, MK, aoV, ML, aoW, aoX, qp, qq, MM, MN, MO, aoY, MP, qr int32
	var aoZ, MQ, ao0, ao1, qs, qt, MR, MS, qu, ao2, ao3, ao4, ao5, ao6, ao7, qv int32
	var MT, MU, qw, MV, MW, qx, gq, MX, MY, r, u, i, cV, ao8, ao9, apa int32
	var apb, MZ, M0, M1, qy, apc, apd, M2, M3, ape, apf, bE, apg, M4, M5, M6 int32
	var M7, M8, qz, M9, aph, gr, qA, api, apj, qB, qC, Na, Nb, qD, qE, qF int32
	var Nc, Nd, gs, gt, apk, apl, apm, apn, apo, cW, Ne, app, Nf, apq, apr, aps int32
	var qG, Ng, Nh, qH, Ni, Nj, qI, Nk, Nl, Nm, Nn, apt, apu, cX, apv, apw int32
	var qJ, qK, No, Np, qL, qM, qN, Nq, Nr, gu, gv, apx, apy, apz, Ns, apA int32
	var apB, qO, Nt, Nu, gw, Nv, Nw, cY, apC, apD, apE, cZ, apF, apG, apH, apI int32
	var Nx, Ny, Nz, gx, apJ, apK, gy, qP, NA, apL, NB, NC, ND, a0, NE, NF int32
	var gz, apM, gA, gB, NG, NH, NI, NJ, c0, gC, NK, NL, NM, qQ, qR, k int32
	var l, n, gD, NN, NO, af, ag, ah, NP, gE, NQ, NR, NS, NT, NU, NV int32
	var NW, gF, NX, NY, NZ, gG, N0, N1, N2, gH, N3, N4, gI, gJ, qS, N5 int32
	var gK, N6, N7, apN, qT, apO, c1, N8, N9, apP, apQ, apR, Oa, ai, apS, Ob int32
	var apT, Oc, apU, apV, qU, Od, Oe, N, z, apW, apX, apY, apZ, Of, ap0, Og int32
	var qV, Oh, qW, qX, Oi, Oj, qY, Ok, ap1, c2, Ol, qZ, q0, Om, ap2, On int32
	var q1, bF, ap3, ap4, ap5, gL, q2, Oo, q3, Op, ap6, Oq, q4, Or, ap7, Os int32
	var c3, q5, ap8, ap9, bG, gM, Ot, Ou, Ov, bH, gN, gO, aqa, aqb, gP, Ow int32
	var Ox, Oy, Oz, OA, OB, gQ, OC, q6, OD, aqc, OE, OF, aqd, q7, aqe, c4 int32
	var OG, OH, aqf, aqg, aqh, OI, s, bI, v, q8, OJ, aqi, aqj, aqk, aql, OK int32
	var q9, aqm, OL, aqn, aqo, ra, av, aqp, rb, OM, aqq, aqr, ON, aqs, rc, aqt int32
	var aqu, aqv, OO, OP, rd, OQ, aqw, aqx, aqy, bJ, OR, aqz, aqA, aqB, OS, OT int32
	var OU, aj, aqC, OV, re, aqD, OW, aqE, aqF, gR, OX, aqG, aqH, aqI, rf, OY int32
	var OZ, rg, aqJ, aqK, aqL, O0, O1, aw, aqM, aqN, O2, rh, aqO, O3, aqP, aqQ int32
	var a1, aqR, aqS, ri, rj, O4, O5, O6, O7, bK, O8, gS, O9, aqT, aqU, c5 int32
	var Pa, aqV, Pb, aqW, Pc, Pd, Pe, Pf, rk, Pg, Ph, Pi, Pj, Pk, rl, Pl int32
	var Pm, Pn, Po, Pp, rm, aqX, aqY, c6, Pq, aqZ, aq0, rn, c7, Pr, Ps, ro int32
	var rp, rq, Pt, Pu, gT, c8, gU, aq1, aq2, aq3, rr, Pv, Pw, bL, gV, Px int32
	var Py, gW, aq4, aq5, gX, gY, rs, Pz, gZ, PA, PB, aq6, rt, aq7, c9, PC int32
	var PD, aq8, aq9, ara, ru, y, O, arb, arc, ard, are, PE, arf, PF, rv, PG int32
	var rw, rx, PH, PI, ry, PJ, arg, da, PK, rz, rA, PL, arh, PM, rB, bM int32
	var ari, arj, ark, g0, rC, PN, rD, PO, arl, PP, rE, PQ, arm, PR, db, rF int32
	var arn, aro, bN, g1, PS, PT, PU, bO, g2, g3, arp, arq, g4, PV, PW, PX int32
	var PY, PZ, P0, dc, P1, P2, bP, g5, g6, arr, ars, g7, P3, P4, P5, P6 int32
	var g8, g9, ha, hb, P7, P8, art, aru, arv, P9, rG, Qa, arw, Qb, arx, ary int32
	var Qc, rH, arz, Qd, rI, arA, Qe, arB, arC, hc, Qf, arD, Qg, rJ, Qh, Qi int32
	var rK, Qj, Qk, rL, rM, arE, arF, ax, arG, arH, rN, rO, Ql, Qm, Qn, Qo int32
	var Qp, dd, Qq, arI, arJ, rP, arK, arL, Qr, Qs, hd, Qt, arM, ay, arN, arO int32
	var arP, arQ, Qu, Qv, arR, Qw, he, Qx, Qy, Qz, QA, arS, arT, arU, rQ, arV int32
	var arW, arX, de, rR, arY, arZ, rS, df, QB, QC, rT, rU, rV, QD, QE, hf int32
	var bQ, hg, rW, ar0, ar1, a2, QF, ar2, ar3, QG, QH, rX, QI, QJ, rY, rZ int32
	var hh, ar4, F, G, dg, ak, ar5, ar6, r0, QK, QL, hi, ar7, ar8, ar9, asa int32
	var asb, asc, r1, r2, QM, QN, QO, a3, a4, a5, a6, H, I, al, J, K int32
	var bR, a7, hj, QP, QQ, QR, QS, QT, QU, QV, QW, QX, QY, QZ, hk, Q0 int32
	var Q1, r3, Q2, am, asd, ase, Q3, Q4, r4, Q5, dh, Q6, r5, Q7, bS, bT int32
	var r6, r7, Q8, Q9, Ra, Rb, hl, Rc, Rd, Re, Rf, Rg, Rh, bU, hm, hn int32
	var asf, asg, ho, Ri, Rj, Rk, Rl, Rm, Rn, r8, bV, bW, bX, bY, bZ, Ro int32
	var Rp, Rq, Rr, Rs, an, az, aA, Rt, hp, ash, hq, hr, Ru, Rv, Rw, Rx int32
	var Ry, Rz, e, f, d, g, h, hs, RA, RB, RC, RD, o, p, j, q int32
	var ht, RE, RF, aB, a8, P, a9, hu, RG, RH, hv, RI, RJ, hw, RK, RL int32
	var asi, RM, ba, b0, T, asj, RN, RO int32
	var RP, RQ, ask int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = SO, S2, Tn, Uj, UO, UW, Vj, Wl, X5, YD, YH, YL, ZQ, Z0, aav, aaC
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aaJ, abi, ac3, adb, adi, adR, aes, aew, afa, afy, afU, age, agl, agI, ahj, ahn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ahD, ah3, ais, aiv, aiE, ai4, ajn, ajr, ajE, ajL, ajW, akq, aku, aky, akC, akG
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = akK, akO, akS, al0, al6, amn, amU, anR, anV, aoP, aqb, arq, ars, arU, asg
	w = 0
	RR = m.G0
	b = RR - 1088
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = w
	RS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch RS {
	case 0:
		goto gL
	case 1:
		goto gM
	case 2:
		goto gN
	case 3:
		goto gO
	case 4:
		goto gP
	case 5:
		goto gQ
	case 6:
		goto gR
	case 7:
		goto gS
	case 8:
		goto gT
	default:
		RN = b
		RO = w
	}
gU:
	m.G0 = RN + 1088
	return RO
g:
	asj = *(*int32)(unsafe.Add(a, uint32(T)+1084))
	RN = T
	RO = asj
	goto gU
m:
	*(*int32)(unsafe.Add(a, uint32(ba)+56)) = -1
	Fn6268(m, ba)
	a = m.M
	T = b0
	goto g
j:
	hu = *(*int32)(unsafe.Add(a, uint32(P)+1072))
	if hu == 0 {
		goto K
	}
	RG = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < RG {
		goto K
	}
	RH = RG + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = RH
	if RH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
K:
	hv = *(*int32)(unsafe.Add(a, uint32(P)+1068))
	if hv == 0 {
		goto L
	}
	RI = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < RI {
		goto L
	}
	RJ = RI + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = RJ
	if RJ != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
L:
	hw = *(*int32)(unsafe.Add(a, uint32(P)+1024))
	if hw == 0 {
		goto M
	}
	RK = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < RK {
		goto M
	}
	RL = RK + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = RL
	if RL != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
M:
	asi = *(*int32)(unsafe.Add(a, uint32(a8)+88))
	if asi == 0 {
		ba = aB
		b0 = P
		goto m
	}
	Fn6696(m, 0)
	a = m.M
	RM = m.G1
	Fn6255(m, RM+46179, a9, RM+2714)
	a = m.M
	ba = aB
	b0 = P
	goto m
c:
	ht = *(*int32)(unsafe.Add(a, uint32(j)+1076))
	if ht == 0 {
		aB = o
		a8 = p
		P = j
		a9 = q
		goto j
	}
	RE = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < RE {
		aB = o
		a8 = p
		P = j
		a9 = q
		goto j
	}
	RF = RE + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = RF
	if RF != 0 {
		aB = o
		a8 = p
		P = j
		a9 = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
	aB = o
	a8 = p
	P = j
	a9 = q
	goto j
a:
	hs = *(*int32)(unsafe.Add(a, uint32(d)+1080))
	if hs == 0 {
		goto N
	}
	RA = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < RA {
		goto N
	}
	RB = RA + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = RB
	if RB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
N:
	if g == 0 {
		o = e
		p = f
		j = d
		q = h
		goto c
	}
	RC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < RC {
		o = e
		p = f
		j = d
		q = h
		goto c
	}
	RD = RC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = RD
	if RD != 0 {
		o = e
		p = f
		j = d
		q = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = e
	p = f
	j = d
	q = h
	goto c
b2:
	e = l0
	f = l1
	d = b
	g = 0
	h = 487
	goto a
n:
	NP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = NP
	gE = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if gE == NP {
		goto O
	}
	NQ = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < NQ {
		goto O
	}
	NR = NQ + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = NR
	if NR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
O:
	NS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = NS
	if ag == NS {
		goto P
	}
	NT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < NT {
		goto P
	}
	NU = NT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = NU
	if NU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
P:
	if af == 0 {
		goto Q
	}
	NV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < NV {
		goto Q
	}
	NW = NV + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = NW
	if NW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Q:
	gF = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if gF == 0 {
		goto R
	}
	NX = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < NX {
		goto R
	}
	NY = NX + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = NY
	if NY != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
R:
	NZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = NZ
	gG = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if gG == NZ {
		goto S
	}
	N0 = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < N0 {
		goto S
	}
	N1 = N0 + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = N1
	if N1 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
S:
	N2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = N2
	gH = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if gH == N2 {
		goto T
	}
	N3 = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < N3 {
		goto T
	}
	N4 = N3 + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = N4
	if N4 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
T:
	gI = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gJ = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = gJ
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = gI
	if gI == gJ {
		goto U
	}
	qS = *(*int32)(unsafe.Add(a, uint32(gI)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = qS
	N5 = *(*int32)(unsafe.Add(a, uint32(qS)))
	if 1073741823 < N5 {
		goto gV
	}
	*(*int32)(unsafe.Add(a, uint32(qS))) = N5 + 1
gV:
	gK = *(*int32)(unsafe.Add(a, uint32(gI)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = gK
	if gK == 0 {
		goto U
	}
	N6 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < N6 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = N6 + 1
U:
	N7 = m.G1
	apN = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[0])))
	qT = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[1])))
	apO = *(*int32)(unsafe.Add(a, uint32(qT)+12))
	c1 = m.Env.X_PyDict_GetItem_KnownHash(m, apN, qT, apO)
	a = m.M
	if c1 == 0 {
		goto gW
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < N8 {
		ai = c1
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = N8 + 1
	ai = c1
b3:
	apS = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(apS)+uint32(_consts[2])))
	apT = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	Oc = *(*int32)(unsafe.Add(a, uint32(apT)+72))
	if Oc == 0 {
		goto gX
	}
	apU = m.T0[Oc].(func(*base.Module, int32, int32) int32)(m, ai, Ob)
	a = m.M
	qU = apU
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = qU
	if qU != 0 {
		goto gZ
	}
	an = l1
	az = ai
	aA = 518
E:
	Rt = *(*int32)(unsafe.Add(a, uint32(an)+92))
	hp = *(*int32)(unsafe.Add(a, uint32(Rt)))
	ash = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	*(*int32)(unsafe.Add(a, uint32(Rt))) = ash
	hq = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	if hp == 0 {
		goto V
	}
	Ru = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < Ru {
		goto V
	}
	Rv = Ru + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = Rv
	if Rv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
V:
	if hr == 0 {
		goto W
	}
	Rw = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < Rw {
		goto W
	}
	Rx = Rw + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = Rx
	if Rx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
W:
	if hq == 0 {
		e = l0
		f = an
		d = b
		g = az
		h = aA
		goto a
	}
	Ry = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < Ry {
		e = l0
		f = an
		d = b
		g = az
		h = aA
		goto a
	}
	Rz = Ry + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = Rz
	if Rz != 0 {
		e = l0
		f = an
		d = b
		g = az
		h = aA
		goto a
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
	e = l0
	f = an
	d = b
	g = az
	h = aA
	goto a
b:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if gD == 0 {
		goto X
	}
	NN = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < NN {
		goto X
	}
	NO = NN + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = NO
	if NO != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
X:
	af = k
	ag = l
	ah = n
	goto n
Y:
	af = qQ
	ag = 0
	ah = qR
	goto n
b4:
	NM = 0
	k = NM
	l = NM
	n = 498
	goto b
F:
	NF = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	gz = *(*int32)(unsafe.Add(a, uint32(NF)))
	apM = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	*(*int32)(unsafe.Add(a, uint32(NF))) = apM
	gA = *(*int32)(unsafe.Add(a, uint32(b)+1020))
	gB = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if gz == 0 {
		goto Z
	}
	NG = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < NG {
		goto Z
	}
	NH = NG + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = NH
	if NH != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
Z:
	if gB == 0 {
		goto aa
	}
	NI = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < NI {
		goto aa
	}
	NJ = NI + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = NJ
	if NJ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
aa:
	c0 = 0
	gC = 556
	if gA == c0 {
		e = l0
		f = l1
		d = b
		g = c0
		h = gC
		goto a
	}
	NK = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < NK {
		e = l0
		f = l1
		d = b
		g = c0
		h = gC
		goto a
	}
	NL = NK + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = NL
	if NL != 0 {
		e = l0
		f = l1
		d = b
		g = c0
		h = gC
		goto a
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
	e = l0
	f = l1
	d = b
	g = c0
	h = gC
	goto a
k:
	NE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = NE
	e = l0
	f = l1
	d = b
	g = NE
	h = a0
	goto a
b5:
	e = l0
	f = l1
	d = b
	g = 0
	h = 719
	goto a
ab:
	e = l0
	f = l1
	d = b
	g = 0
	h = 718
	goto a
f:
	cV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	ao8 = m.G26
	if cV == ao8 {
		goto b6
	}
	ao9 = m.G14
	if cV == ao9 {
		goto b6
	}
	apa = m.G5
	if cV != apa {
		goto g0
	}
b6:
	apb = m.G26
	M1 = base.B2i32(cV == apb)
g1:
	if M1 == 0 {
		goto g2
	}
	qy = 0
	*(*int32)(unsafe.Add(a, uint32(i)+1024)) = qy
	apc = m.G1
	apd = *(*int32)(unsafe.Add(a, uint32(apc)+uint32(_consts[3])))
	M2 = Fn6228(m, apd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+1072)) = M2
	M3 = 838
	if M2 == qy {
		e = r
		f = u
		d = i
		g = qy
		h = M3
		goto a
	}
	ape = m.G1
	apf = *(*int32)(unsafe.Add(a, uint32(ape)+uint32(_consts[4])))
	bE = Fn6228(m, apf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+1080)) = bE
	if bE != 0 {
		goto g3
	}
	o = r
	p = u
	j = i
	q = 840
	goto c
b7:
	anN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	anO = *(*int32)(unsafe.Add(a, uint32(anN)+84))
	if anO != 0 {
		goto g4
	}
	LA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+752)) = LA + 74188
	anP = m.G17
	anQ = *(*int32)(unsafe.Add(a, uint32(anP)))
	anR = m.Env.PyErr_Format(m, anQ, LA+68169, b+752)
	a = m.M
	goto b5
b8:
	e = l0
	f = l1
	d = b
	g = 0
	h = 758
	goto a
b9:
	e = l0
	f = l1
	d = b
	g = 0
	h = 765
	goto a
ca:
	e = l0
	f = l1
	d = b
	g = 0
	h = 800
	goto a
ac:
	e = l0
	f = l1
	d = b
	g = 0
	h = 799
	goto a
ad:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+152))
	alO = m.G26
	if cT == alO {
		goto cb
	}
	alP = m.G14
	if cT == alP {
		goto cb
	}
	alQ = m.G5
	if cT != alQ {
		goto g5
	}
cb:
	alR = m.G26
	JF = base.B2i32(cT == alR)
g6:
	if JF == 0 {
		goto g7
	}
	JG = m.G1
	alS = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[0])))
	o6 = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[5])))
	alT = *(*int32)(unsafe.Add(a, uint32(o6)+12))
	fW = m.Env.X_PyDict_GetItem_KnownHash(m, alS, o6, alT)
	a = m.M
	if fW == 0 {
		goto g8
	}
	JH = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < JH {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = JH + 1
g9:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = fW
ha:
	ph = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = ph
	pi = 0
	f2 = 826
	if ph == pi {
		e = l0
		f = l1
		d = b
		g = pi
		h = f2
		goto a
	}
	J6 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if J6 != 0 {
		goto hb
	}
	J7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = J7 + 10435
	aml = m.G43
	amm = *(*int32)(unsafe.Add(a, uint32(aml)))
	amn = m.Env.PyErr_Format(m, amm, J7+10711, b+320)
	a = m.M
	e = l0
	f = l1
	d = b
	g = pi
	h = f2
	goto a
d:
	alo = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Fn6160(m, alo)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = aX
	alp = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Fn6160(m, alp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = aX
	alq = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Fn6160(m, alq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = aX
	alr = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Fn6160(m, alr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = aX
	als = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	Fn6160(m, als)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = aX
	Ju = m.G1
	Fn6255(m, Ju+45947, C, Ju+2714)
	a = m.M
	Fn6697(m, l1, b+1076, b+1068, b+1072)
	a = m.M
	alt = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = alt
	alu = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = alu
	alv = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = alv
	o1 = m.Env.PyTuple_FromArray(m, b+944, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = o1
	if o1 == aX {
		goto ae
	}
	S = Fn6295(m, x, o1, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = S
	Jv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Jv {
		goto cc
	}
	Jw = Jv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Jw
	if Jw != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = 0
	o2 = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Jx = *(*int32)(unsafe.Add(a, uint32(o2)))
	if 1073741823 < Jx {
		goto cd
	}
	Jy = Jx + -1
	*(*int32)(unsafe.Add(a, uint32(o2))) = Jy
	if Jy != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, o2)
	a = m.M
cd:
	Jz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = Jz
	if S == Jz {
		goto ae
	}
	alw = m.G26
	if S == alw {
		goto ce
	}
	alx = m.G14
	if S == alx {
		goto ce
	}
	aly = m.G5
	if S != aly {
		goto hc
	}
ce:
	alz = m.G26
	o3 = base.B2i32(S == alz)
hd:
	JA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < JA {
		goto cf
	}
	JB = JA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = JB
	if JB != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
cf:
	JC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = JC
	if o3 < JC {
		goto ae
	}
	if o3 != 0 {
		goto he
	}
	alB = m.Env.PyThreadState_Get(m)
	a = m.M
	alC = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	alD = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	alE = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Fn6286(m, alB, alC, alD, alE)
	a = m.M
	o4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = o4
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = o4
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = o4
ae:
	alF = *(*int32)(unsafe.Add(a, uint32(b)+1020))
	alG = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	alH = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	Fn6707(m, l1, alF, alG, alH)
	a = m.M
	e = l0
	f = l1
	d = b
	g = aX
	h = 810
	goto a
cg:
	Js = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Js {
		a0 = ae
		goto k
	}
	Jt = Js + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = Jt
	if Jt != 0 {
		a0 = ae
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	a0 = ae
	goto k
af:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = oZ
	Ja = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Ja
	if by == Ja {
		goto ag
	}
	Jb = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Jb {
		goto ag
	}
	Jc = Jb + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = Jc
	if Jc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ag:
	Jd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = Jd
	fU = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	if fU == Jd {
		goto ah
	}
	Je = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < Je {
		goto ah
	}
	Jf = Je + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = Jf
	if Jf != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
ah:
	Jg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = Jg
	fV = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if fV == Jg {
		goto ai
	}
	Jh = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < Jh {
		goto ai
	}
	Ji = Jh + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = Ji
	if Ji != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
ai:
	Jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = Jj
	if bz == Jj {
		goto ad
	}
	alf = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(alf)+uint32(_consts[6])))
	alg = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	Jl = *(*int32)(unsafe.Add(a, uint32(alg)+64))
	if Jl != 0 {
		goto hf
	}
	alh = m.Env.PyObject_Call(m, bz, Jk, int32(0))
	a = m.M
	aW = alh
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = aW
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	Jn = *(*int32)(unsafe.Add(a, uint32(o0)))
	if 1073741823 < Jn {
		goto ci
	}
	Jo = Jn + -1
	*(*int32)(unsafe.Add(a, uint32(o0))) = Jo
	if Jo != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, o0)
	a = m.M
ci:
	Jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = Jp
	if aW != 0 {
		goto hg
	}
	e = l0
	f = l1
	d = b
	g = Jp
	h = 810
	goto a
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = oc
	Hj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Hj
	Hk = m.G1
	aiR = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[0])))
	od = *(*int32)(unsafe.Add(a, uint32(Hk)+uint32(_consts[5])))
	aiS = *(*int32)(unsafe.Add(a, uint32(od)+12))
	cK = m.Env.X_PyDict_GetItem_KnownHash(m, aiR, od, aiS)
	a = m.M
	if cK == Hj {
		goto hh
	}
	Hl = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < Hl {
		goto hi
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = Hl + 1
hi:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = cK
	Ho = cK
hj:
	aiW = *(*int32)(unsafe.Add(a, uint32(c)+112))
	Hp = m.Env.PyObject_IsInstance(m, aiW, Ho)
	a = m.M
	if Hp == -1 {
		goto cj
	}
	of = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Hq = *(*int32)(unsafe.Add(a, uint32(of)))
	if 1073741823 < Hq {
		goto ck
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(of))) = Hr
	if Hr != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, of)
	a = m.M
ck:
	Hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Hs
	if Hp == Hs {
		goto hk
	}
	aiX = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(aiX)+uint32(_consts[7])))
	og = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aiY = *(*int32)(unsafe.Add(a, uint32(og)+4))
	Hu = *(*int32)(unsafe.Add(a, uint32(aiY)+72))
	if Hu == 0 {
		goto hl
	}
	aiZ = m.T0[Hu].(func(*base.Module, int32, int32) int32)(m, og, Ht)
	a = m.M
	aU = aiZ
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = aU
	if aU != 0 {
		goto hn
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 795
	goto a
ho:
	bq = *(*int32)(unsafe.Add(a, uint32(Av)+44))
	if bq != 0 {
		goto hp
	}
	CK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = CK + 52420
	ac1 = m.G17
	ac2 = *(*int32)(unsafe.Add(a, uint32(ac1)))
	ac3 = m.Env.PyErr_Format(m, ac2, CK+68169, b+112)
	a = m.M
	e = l0
	f = l1
	d = b
	g = 0
	h = 730
	goto a
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = CF
	lD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = lD
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = lD
	CG = m.G1
	acW = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[0])))
	lE = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[8])))
	acX = *(*int32)(unsafe.Add(a, uint32(lE)+12))
	cw = m.Env.X_PyDict_GetItem_KnownHash(m, acW, lE, acX)
	a = m.M
	if cw == lD {
		goto hq
	}
	CH = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < CH {
		goto hr
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = CH + 1
hr:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = cw
	gf = cw
	goto b7
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	lz = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = lz
	Ct = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < Ct {
		eX = eW
		goto hs
	}
	*(*int32)(unsafe.Add(a, uint32(lz))) = Ct + 1
	acM = *(*int32)(unsafe.Add(a, uint32(c)+136))
	eX = acM
hs:
	acN = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(acN)+uint32(_consts[9])))
	acO = *(*int32)(unsafe.Add(a, uint32(eX)+4))
	Cv = *(*int32)(unsafe.Add(a, uint32(acO)+72))
	if Cv == 0 {
		goto ht
	}
	acP = m.T0[Cv].(func(*base.Module, int32, int32) int32)(m, eX, Cu)
	a = m.M
	eY = acP
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = eY
	Cw = 715
	if eY != 0 {
		goto hv
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = Cw
	goto a
o:
	ey = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if ey != 0 {
		goto hw
	}
	z3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z3 + 11158
	ZO = m.G43
	ZP = *(*int32)(unsafe.Add(a, uint32(ZO)))
	ZQ = m.Env.PyErr_Format(m, ZP, z3+10711, b+80)
	a = m.M
hx:
	e = l0
	f = l1
	d = b
	g = 0
	h = 568
	goto a
l:
	zp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = zp
	en = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if en == zp {
		goto al
	}
	zq = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < zq {
		goto al
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = zr
	if zr != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
al:
	zs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = zs
	eo = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if eo == zs {
		goto am
	}
	zt = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < zt {
		goto am
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = zu
	if zu != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
am:
	zv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = zv
	ep = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if ep == zv {
		goto an
	}
	zw = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < zw {
		goto an
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = zx
	if zx != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
an:
	zy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = zy
	eq = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if eq == zy {
		goto ao
	}
	zz = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < zz {
		goto ao
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = zA
	if zA != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
ao:
	zB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = zB
	zC = m.G1
	Fn6255(m, zC+45947, aK, zC+2714)
	a = m.M
	Fn6697(m, l1, b+1080, b+1076, b+1024)
	a = m.M
	Zt = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = Zt
	Zu = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = Zu
	Zv = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = Zv
	er = m.Env.PyTuple_FromArray(m, b+944, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = er
	if er == zB {
		goto F
	}
	Zw = *(*int32)(unsafe.Add(a, uint32(D)+4))
	zD = *(*int32)(unsafe.Add(a, uint32(Zw)+64))
	if zD != 0 {
		goto hy
	}
	Zx = m.Env.PyObject_Call(m, D, er, int32(0))
	a = m.M
	E = Zx
cm:
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = E
	zF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < zF {
		goto cn
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = zG
	if zG != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = 0
	ka = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	zH = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < zH {
		goto co
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(ka))) = zI
	if zI != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ka)
	a = m.M
co:
	zJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = zJ
	if E == zJ {
		goto F
	}
	ZE = m.G26
	if E == ZE {
		goto cp
	}
	ZF = m.G14
	if E == ZF {
		goto cp
	}
	ZG = m.G5
	if E != ZG {
		goto hz
	}
cp:
	ZH = m.G26
	kb = base.B2i32(E == ZH)
hA:
	zK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < zK {
		goto cq
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = zL
	if zL != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
cq:
	zM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = zM
	if kb < zM {
		goto F
	}
	if kb != 0 {
		goto hB
	}
	ZJ = m.Env.PyThreadState_Get(m)
	a = m.M
	ZK = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	ZL = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	ZM = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Fn6286(m, ZJ, ZK, ZL, ZM)
	a = m.M
	kc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = kc
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = kc
	goto F
p:
	em = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if em == 0 {
		aK = Y
		D = Z
		goto l
	}
	zn = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < zn {
		aK = Y
		D = Z
		goto l
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = zo
	if zo != 0 {
		aK = Y
		D = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
	aK = Y
	D = Z
	goto l
u:
	Y = 557
	Z = cl
	goto p
ap:
	zl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < zl {
		a0 = aq
		goto k
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = zm
	if zm != 0 {
		a0 = aq
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	a0 = aq
	goto k
hC:
	Zr = m.G4
	Zs = *(*int32)(unsafe.Add(a, uint32(Zr)))
	m.Env.PyErr_SetObject(m, Zs, x5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	Y0 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Y1 = m.G5
	if Y0 == Y1 {
		goto cr
	}
	Y2 = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(Y2)+uint32(_consts[10])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	yQ = *(*int32)(unsafe.Add(a, uint32(Y3)+72))
	if yQ == 0 {
		goto hD
	}
	Y4 = m.T0[yQ].(func(*base.Module, int32, int32) int32)(m, bl, yP)
	a = m.M
	cj = Y4
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = cj
	if cj != 0 {
		goto hF
	}
	aK = 566
	D = bn
	goto l
h:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	if d0 == 0 {
		goto ar
	}
	wS = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < wS {
		goto ar
	}
	wT = wS + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = wT
	if wT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
ar:
	wU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = wU
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if d1 == wU {
		goto as
	}
	wV = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < wV {
		goto as
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = wW
	if wW != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
as:
	wX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = wX
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	if d2 == wX {
		goto at
	}
	wY = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < wY {
		goto at
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = wZ
	if wZ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = 0
	Xt = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Xu = m.G5
	if Xt == Xu {
		goto cs
	}
	w0 = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[0])))
	jk = *(*int32)(unsafe.Add(a, uint32(w0)+uint32(_consts[4])))
	Xw = *(*int32)(unsafe.Add(a, uint32(jk)+12))
	cd = m.Env.X_PyDict_GetItem_KnownHash(m, Xv, jk, Xw)
	a = m.M
	if cd == 0 {
		goto hG
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < w1 {
		goto hH
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = w1 + 1
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = cd
	ce = cd
hI:
	XA = *(*int32)(unsafe.Add(a, uint32(c)+48))
	w4 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < w4 {
		goto ct
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = w5
	if w5 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	if XA != ce {
		goto hJ
	}
	w6 = m.G5
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)))
	if 1073741823 < w7 {
		bk = w6
		goto au
	}
	w8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(w8))) = w7 + 1
	bk = w8
au:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = bk
	XC = m.G1
	xa = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[11])))
	jn = *(*int32)(unsafe.Add(a, uint32(c)+148))
	XD = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	xb = *(*int32)(unsafe.Add(a, uint32(XD)+76))
	if xb == 0 {
		goto hK
	}
	XE = m.T0[xb].(func(*base.Module, int32, int32, int32) int32)(m, jn, xa, bk)
	a = m.M
	xc = XE
hL:
	xd = 0
	if xd <= xc {
		goto hM
	}
	e = l0
	f = l1
	d = b
	g = xd
	h = 548
	goto a
G:
	wD = m.G1
	Xl = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[0])))
	je = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[4])))
	Xm = *(*int32)(unsafe.Add(a, uint32(je)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, Xl, je, Xm)
	a = m.M
	if cb == 0 {
		goto hN
	}
	wE = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < wE {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = wE + 1
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = cb
	cc = cb
hP:
	Xq = *(*int32)(unsafe.Add(a, uint32(c)+92))
	wI = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < wI {
		goto cu
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = wJ
	if wJ != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	if Xq == cc {
		goto hQ
	}
	jg = *(*int32)(unsafe.Add(a, uint32(c)+92))
	wK = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < wK {
		wL = jg
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(jg))) = wK + 1
	Xr = *(*int32)(unsafe.Add(a, uint32(c)+92))
	wL = Xr
hR:
	jh = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = wL
	wM = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < wM {
		goto h
	}
	wN = wM + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = wN
	if wN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
	goto h
v:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	goto G
cv:
	m.Env.X_Py_Dealloc(m, wC)
	a = m.M
	goto v
av:
	jd = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = jc
	wA = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < wA {
		goto v
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = wB
	if wB != 0 {
		goto v
	}
	wC = jd
	goto cv
hS:
	wz = *(*int32)(unsafe.Add(a, uint32(b)+1084))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = wz
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = 0
	jc = wz
	goto av
hT:
	Xi = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = Xi
	Xj = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = Xj
	Xk = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = Xk
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	T = b
	goto g
cw:
	k = 0
	l = wy
	n = 506
	goto b
cx:
	if wq != 0 {
		goto G
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = dY
	wr = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < wr {
		ws = dY
		goto hU
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = wr + 1
	Xd = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	ws = Xd
hU:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = dZ
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = ws
	Xe = m.G1
	Xf = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[1])))
	Xg = m.Env.PyObject_VectorcallMethod(m, Xf, b+944, int32(-2147483647), dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = Xg
	Xh = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Fn6160(m, Xh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = dZ
	wt = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if wt != 0 {
		goto hV
	}
	qQ = dZ
	qR = 506
	goto Y
cy:
	wp = 0
	k = wp
	l = wp
	n = 508
	goto b
aw:
	ja = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = i9
	wn = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < wn {
		goto v
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = wo
	if wo != 0 {
		goto v
	}
	wC = ja
	goto cv
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	VY = m.G26
	if ap == VY {
		goto cz
	}
	VZ = m.G14
	if ap == VZ {
		goto cz
	}
	V0 = m.G5
	if ap != V0 {
		goto hW
	}
cz:
	V1 = m.G26
	vk = base.B2i32(ap == V1)
hX:
	if vk == 0 {
		goto h
	}
	vl = m.G1
	V2 = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[0])))
	iQ = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[4])))
	V3 = *(*int32)(unsafe.Add(a, uint32(iQ)+12))
	b9 = m.Env.X_PyDict_GetItem_KnownHash(m, V2, iQ, V3)
	a = m.M
	if b9 == 0 {
		goto hY
	}
	vm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < vm {
		iS = b9
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = vm + 1
	iS = b9
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = iS
	vq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = vq
	V7 = m.G1
	vr = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[12])))
	iT = *(*int32)(unsafe.Add(a, uint32(c)+116))
	V8 = *(*int32)(unsafe.Add(a, uint32(iT)+4))
	vs = *(*int32)(unsafe.Add(a, uint32(V8)+72))
	if vs == vq {
		goto hZ
	}
	V9 = m.T0[vs].(func(*base.Module, int32, int32) int32)(m, iT, vr)
	a = m.M
	W = V9
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = W
	vt = 503
	if W != 0 {
		goto h1
	}
	qQ = 0
	qR = vt
	goto Y
h2:
	dL = *(*int32)(unsafe.Add(a, uint32(c)+116))
	vb = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < vb {
		goto h3
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = vb + 1
h3:
	iO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = iO
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = dL
	VR = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(VR)+uint32(_consts[11])))
	VT = m.Env.PyObject_VectorcallMethod(m, VS, b+944, int32(-2147483647), iO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = VT
	Fn6160(m, dL)
	a = m.M
	vc = 500
	vd = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if vd != 0 {
		goto h4
	}
	k = 0
	l = iO
	n = vc
	goto b
ay:
	iL = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = iK
	uZ = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < uZ {
		goto cB
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = u0
	if u0 != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	iM = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = iM
	u1 = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < u1 {
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(iM))) = u1 + 1
h5:
	VJ = m.G1
	u2 = *(*int32)(unsafe.Add(a, uint32(VJ)+uint32(_consts[13])))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+48))
	VK = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	u3 = *(*int32)(unsafe.Add(a, uint32(VK)+72))
	if u3 == 0 {
		goto h6
	}
	VL = m.T0[u3].(func(*base.Module, int32, int32) int32)(m, iN, u2)
	a = m.M
	bi = VL
h7:
	if bi == 0 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = bi
	VN = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = VN
	VO = m.G1
	VP = *(*int32)(unsafe.Add(a, uint32(VO)+uint32(_consts[14])))
	u4 = 0
	VQ = m.Env.PyObject_VectorcallMethod(m, VP, b+944, int32(-2147483646), u4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = VQ
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if dJ == u4 {
		goto az
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < u5 {
		goto az
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = u6
	if u6 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	u7 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < u7 {
		goto cC
	}
	u8 = u7 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = u8
	if u8 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
cC:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if dK == 0 {
		goto b4
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < u9 {
		goto cD
	}
	va = u9 + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = va
	if va != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	goto h
cE:
	Si = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	Sj = m.G32
	if Si == Sj {
		goto h8
	}
	ao = 0
	dl = b + 948
	dm = -2147483648
aA:
	hH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = hH
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = ao
	Sk = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Sl = Fn6235(m, Sk, dl, dm, hH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = Sl
	if ao == hH {
		goto aB
	}
	st = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < st {
		goto aB
	}
	su = st + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = su
	if su != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aB:
	hI = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	sv = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < sv {
		goto cF
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = sw
	if sw != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if bb != 0 {
		goto h9
	}
	aB = l0
	a8 = l1
	P = b
	a9 = 468
	goto j
gT:
	Sg = *(*int32)(unsafe.Add(a, uint32(c)+164))
	Sh = *(*int32)(unsafe.Add(a, uint32(c)+160))
	RQ = 0
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = RQ
	hC = *(*int32)(unsafe.Add(a, uint32(c)+172))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = RQ
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = Sh
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = Sg
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = hC
	if l2 != 0 {
		goto ia
	}
	x = dj
	C = 811
	goto d
gS:
	if l2 != 0 {
		goto ib
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 789
	goto a
gR:
	if l2 != 0 {
		goto ic
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 712
	goto a
gQ:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+164))
	Se = *(*int32)(unsafe.Add(a, uint32(c)+160))
	RP = 0
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = RP
	Sf = *(*int32)(unsafe.Add(a, uint32(c)+172))
	di = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = RP
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = Se
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = hB
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = Sf
	if l2 == 0 {
		cl = di
		goto u
	}
	sl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < sl {
		bl = l2
		bm = hB
		bn = di
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = sl + 1
	bl = l2
	bm = hB
	bn = di
	goto aq
gP:
	Sb = *(*int32)(unsafe.Add(a, uint32(c)+160))
	sj = 0
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = sj
	Sc = *(*int32)(unsafe.Add(a, uint32(c)+168))
	Sd = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = Sb
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = Sd
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = Sc
	if l2 != 0 {
		goto id
	}
	k = 0
	l = sj
	n = 513
	goto b
gO:
	R8 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = hA
	R9 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	Sa = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = R8
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = Sa
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = R9
	if l2 == hA {
		wy = hA
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l2
	si = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < si {
		jc = l2
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = si + 1
	jc = l2
	goto av
gN:
	R5 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	sg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = sg
	R6 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	R7 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = R5
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = R7
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = R6
	if l2 != 0 {
		goto ie
	}
	k = 0
	l = sg
	n = 500
	goto b
gM:
	R2 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	se = 0
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = se
	R3 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	R4 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = R2
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = R4
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = R3
	if l2 != 0 {
		goto ig
	}
	k = 0
	l = se
	n = 497
	goto b
gL:
	RT = m.G5
	if l2 == RT {
		goto ih
	}
	hx = 0
	r9 = 467
	if l2 == hx {
		e = l0
		f = l1
		d = b
		g = hx
		h = r9
		goto a
	}
	RU = m.G1
	RV = m.G16
	RW = *(*int32)(unsafe.Add(a, uint32(RV)))
	m.Env.PyErr_SetString(m, RW, RU+68759)
	a = m.M
	e = l0
	f = l1
	d = b
	g = hx
	h = r9
	goto a
ih:
	sa = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[0])))
	hy = *(*int32)(unsafe.Add(a, uint32(sa)+uint32(_consts[15])))
	RY = *(*int32)(unsafe.Add(a, uint32(hy)+12))
	b1 = m.Env.X_PyDict_GetItem_KnownHash(m, RX, hy, RY)
	a = m.M
	if b1 == 0 {
		goto ii
	}
	sb = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < sb {
		goto ij
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = sb + 1
ij:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = b1
	dk = b1
	goto cE
ii:
	sc = m.Env.PyErr_Occurred(m)
	a = m.M
	if sc == 0 {
		goto cG
	}
	RZ = m.G20
	R0 = *(*int32)(unsafe.Add(a, uint32(RZ)))
	R1 = m.Env.PyErr_GivenExceptionMatches(m, sc, R0)
	a = m.M
	if R1 != 0 {
		goto ik
	}
	sd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = sd
	e = l0
	f = l1
	d = b
	g = sd
	h = 468
	goto a
cG:
	hz = Fn6258(m, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = hz
	if hz != 0 {
		dk = hz
		goto cE
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 468
	goto a
ik:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto cG
ig:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l2
	sf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < sf {
		iK = l2
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = sf + 1
	iK = l2
	goto ay
ie:
	sh = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < sh {
		ap = l2
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = sh + 1
	ap = l2
	goto ax
id:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = l2
	sk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < sk {
		i9 = l2
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = sk + 1
	i9 = l2
	goto aw
ic:
	sm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < sm {
		eW = l2
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = sm + 1
	eW = l2
	goto ak
ib:
	sn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < sn {
		oc = l2
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = sn + 1
	oc = l2
	goto aj
ia:
	so = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < so {
		oZ = l2
		by = hC
		bz = dj
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = so + 1
	oZ = l2
	by = hC
	bz = dj
	goto af
h8:
	hD = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	sp = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < sp {
		goto il
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = sp + 1
il:
	sq = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < sq {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(hD))) = sq + 1
im:
	hE = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = hD
	hF = 1
	hG = b + 944
	sr = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < sr {
		ao = b2
		dl = hG
		dm = hF
		goto aA
	}
	ss = sr + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = ss
	if ss != 0 {
		ao = b2
		dl = hG
		dm = hF
		goto aA
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
	ao = b2
	dl = hG
	dm = hF
	goto aA
h9:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	Sm = m.G5
	if bb == Sm {
		goto in
	}
	Sn = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(Sn)+uint32(_consts[16])))
	sy = *(*int32)(unsafe.Add(a, uint32(c)+116))
	So = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	sz = *(*int32)(unsafe.Add(a, uint32(So)+76))
	if sz == 0 {
		goto io
	}
	Sp = m.T0[sz].(func(*base.Module, int32, int32, int32) int32)(m, bb, sx, sy)
	a = m.M
	sA = Sp
ip:
	sB = 0
	if !(sB <= sA) {
		e = l0
		f = l1
		d = b
		g = sB
		h = 470
		goto a
	}
in:
	Sr = m.G5
	sC = *(*int32)(unsafe.Add(a, uint32(Sr)))
	if 1073741823 < sC {
		goto iq
	}
	Ss = m.G5
	*(*int32)(unsafe.Add(a, uint32(Ss))) = sC + 1
iq:
	St = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = St
	Su = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[17])))
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	Sv = *(*int32)(unsafe.Add(a, uint32(hJ)+4))
	sE = *(*int32)(unsafe.Add(a, uint32(Sv)+72))
	if sE == 0 {
		goto ir
	}
	Sw = m.T0[sE].(func(*base.Module, int32, int32) int32)(m, hJ, sD)
	a = m.M
	U = Sw
is:
	if U != 0 {
		goto it
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 472
	goto a
io:
	Sq = m.Env.PyObject_SetAttr(m, bb, sx, sy)
	a = m.M
	sA = Sq
	goto ip
ir:
	Sx = m.Env.PyObject_GetAttr(m, hJ, sD)
	a = m.M
	U = Sx
	goto is
it:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = U
	sF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < sF {
		sG = U
		goto iu
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = sF + 1
	Sy = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	sG = Sy
iu:
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = sG
	sH = m.G1
	Sz = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = Sz
	SA = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[19])))
	sI = 0
	SB = m.Env.PyObject_VectorcallMethod(m, SA, b+944, int32(-2147483646), sI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = SB
	dn = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if dn == sI {
		goto aC
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < sJ {
		goto aC
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = sK
	if sK != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	sL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < sL {
		goto cH
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = sM
	if sM != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cH:
	sN = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if sN == 0 {
		o = l0
		p = l1
		j = b
		q = 472
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = sN
	sO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = sO
	SC = m.G1
	SD = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[20])))
	if SD == sO {
		goto cI
	}
	SE = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[21])))
	hK = Fn6228(m, SF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = hK
	if hK != 0 {
		goto iv
	}
	o = l0
	p = l1
	j = b
	q = 473
	goto c
cI:
	SL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	do = *(*int32)(unsafe.Add(a, uint32(SL)+20))
	if do != 0 {
		goto iw
	}
	sV = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = sV + 11148
	SM = m.G17
	SN = *(*int32)(unsafe.Add(a, uint32(SM)))
	SO = m.Env.PyErr_Format(m, SN, sV+68169, b)
	a = m.M
	e = l0
	f = l1
	d = b
	g = 0
	h = 480
	goto a
iv:
	sP = 473
	SG = *(*int32)(unsafe.Add(a, uint32(c)+80))
	sQ = m.Env.PyObject_IsInstance(m, SG, hK)
	a = m.M
	if sQ == -1 {
		e = l0
		f = l1
		d = b
		g = 0
		h = sP
		goto a
	}
	hL = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	sR = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < sR {
		goto cJ
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = sS
	if sS != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
cJ:
	sT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = sT
	if sQ != 0 {
		goto cI
	}
	SH = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(SH)+uint32(_consts[22])))
	SJ = m.G12
	SK = *(*int32)(unsafe.Add(a, uint32(SJ)))
	sU = 0
	Fn6291(m, SK, SI, sU, sU)
	a = m.M
	e = l0
	f = l1
	d = b
	g = sT
	h = sP
	goto a
iw:
	SP = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(SP)+uint32(_consts[23])))
	SQ = *(*int32)(unsafe.Add(a, uint32(do)+4))
	sX = *(*int32)(unsafe.Add(a, uint32(SQ)+72))
	if sX == 0 {
		goto ix
	}
	SR = m.T0[sX].(func(*base.Module, int32, int32) int32)(m, do, sW)
	a = m.M
	L = SR
iy:
	sY = 480
	if L != 0 {
		goto iz
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = sY
	goto a
ix:
	SS = m.Env.PyObject_GetAttr(m, do, sW)
	a = m.M
	L = SS
	goto iy
iz:
	ST = m.G26
	if L == ST {
		goto cK
	}
	SU = m.G14
	if L == SU {
		goto cK
	}
	SV = m.G5
	if L != SV {
		goto iA
	}
cK:
	SW = m.G26
	s0 = base.B2i32(L == SW)
iB:
	s1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < s1 {
		goto cL
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = s2
	if s2 != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
cL:
	if s0 == 0 {
		goto iC
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = b3
	SX = m.G1
	SY = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[24])))
	s3 = Fn6228(m, SY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = s3
	dp = 479
	if s3 == b3 {
		e = l0
		f = l1
		d = b
		g = b3
		h = dp
		goto a
	}
	SZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dq = *(*int32)(unsafe.Add(a, uint32(SZ)+20))
	if dq != 0 {
		goto iD
	}
	s4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+928)) = s4 + 11148
	S0 = m.G17
	S1 = *(*int32)(unsafe.Add(a, uint32(S0)))
	S2 = m.Env.PyErr_Format(m, S1, s4+68169, b+928)
	a = m.M
	e = l0
	f = l1
	d = b
	g = b3
	h = dp
	goto a
iA:
	sZ = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if sZ < 0 {
		e = l0
		f = l1
		d = b
		g = L
		h = sY
		goto a
	}
	s0 = sZ
	goto iB
cM:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = tq
	tr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = tr
	Tk = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(Tk)+20))
	if dw != 0 {
		goto iE
	}
	ts = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ts + 11148
	Tl = m.G17
	Tm = *(*int32)(unsafe.Add(a, uint32(Tl)))
	Tn = m.Env.PyErr_Format(m, Tm, ts+68169, b+16)
	a = m.M
	e = l0
	f = l1
	d = b
	g = tr
	h = 484
	goto a
iC:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = hW
	Td = m.G1
	Te = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[25])))
	b4 = Fn6228(m, Te)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = b4
	th = 481
	if b4 == hW {
		e = l0
		f = l1
		d = b
		g = hW
		h = th
		goto a
	}
	Tf = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	Tg = m.G32
	if Tf == Tg {
		goto iF
	}
	dt = b + 948
	du = -2147483648
aD:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = dv
	Th = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = Th
	Ti = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	tm = Fn6235(m, Ti, dt, du, dv)
	a = m.M
	Tj = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Fn6160(m, Tj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = dv
	h2 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	tn = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < tn {
		goto cN
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = to
	if to != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
cN:
	tp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = tp
	if tm == tp {
		e = l0
		f = l1
		d = b
		g = dv
		h = th
		goto a
	}
	tq = tm
	goto cM
iD:
	S3 = m.G1
	s5 = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[23])))
	S4 = *(*int32)(unsafe.Add(a, uint32(dq)+4))
	s6 = *(*int32)(unsafe.Add(a, uint32(S4)+72))
	if s6 == 0 {
		goto iG
	}
	S5 = m.T0[s6].(func(*base.Module, int32, int32) int32)(m, dq, s5)
	a = m.M
	hM = S5
iH:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = hM
	if hM == 0 {
		e = l0
		f = l1
		d = b
		g = b3
		h = dp
		goto a
	}
	hN = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	S7 = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	S8 = m.G32
	if S7 == S8 {
		goto iI
	}
	dr = b + 948
	ds = -2147483647
aE:
	S9 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = S9
	Ta = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = Ta
	Tb = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	tb = 0
	tc = Fn6235(m, Tb, dr, ds, tb)
	a = m.M
	Tc = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Fn6160(m, Tc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = tb
	hT = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	td = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < td {
		goto cO
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = te
	if te != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	tf = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < tf {
		goto cP
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = tg
	if tg != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
cP:
	hV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = hV
	if tc == hV {
		e = l0
		f = l1
		d = b
		g = hV
		h = dp
		goto a
	}
	tq = tc
	goto cM
iG:
	S6 = m.Env.PyObject_GetAttr(m, dq, s5)
	a = m.M
	hM = S6
	goto iH
iI:
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = hO
	hP = *(*int32)(unsafe.Add(a, uint32(hN)+8))
	s7 = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < s7 {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(hO))) = s7 + 1
iJ:
	s8 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < s8 {
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(hP))) = s8 + 1
iK:
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = hP
	hR = 2
	hS = b + 944
	s9 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < s9 {
		dr = hS
		ds = hR
		goto aE
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = ta
	if ta != 0 {
		dr = hS
		ds = hR
		goto aE
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
	dr = hS
	ds = hR
	goto aE
iF:
	hX = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	ti = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < ti {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(hX))) = ti + 1
iL:
	tj = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < tj {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(hY))) = tj + 1
iM:
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = hY
	h0 = 1
	h1 = b + 944
	tk = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < tk {
		dt = h1
		du = h0
		goto aD
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = tl
	if tl != 0 {
		dt = h1
		du = h0
		goto aD
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
	dt = h1
	du = h0
	goto aD
iE:
	To = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(To)+uint32(_consts[26])))
	Tp = *(*int32)(unsafe.Add(a, uint32(dw)+4))
	tu = *(*int32)(unsafe.Add(a, uint32(Tp)+72))
	if tu == 0 {
		goto iN
	}
	Tq = m.T0[tu].(func(*base.Module, int32, int32) int32)(m, dw, tt)
	a = m.M
	V = Tq
iO:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = V
	if V != 0 {
		goto iP
	}
	o = l0
	p = l1
	j = b
	q = 484
	goto c
iN:
	Tr = m.Env.PyObject_GetAttr(m, dw, tt)
	a = m.M
	V = Tr
	goto iO
iP:
	Ts = m.G26
	if V == Ts {
		goto cQ
	}
	Tt = m.G14
	if V == Tt {
		goto cQ
	}
	Tu = m.G5
	if V != Tu {
		goto iQ
	}
cQ:
	Tv = m.G26
	dx = V
	tx = base.B2i32(V != Tv)
iR:
	ty = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < ty {
		goto cR
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = tz
	if tz != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
cR:
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = dy
	if tx != 0 {
		goto H
	}
	Tx = m.G1
	tA = *(*int32)(unsafe.Add(a, uint32(Tx)+uint32(_consts[17])))
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	Ty = *(*int32)(unsafe.Add(a, uint32(h3)+4))
	tB = *(*int32)(unsafe.Add(a, uint32(Ty)+72))
	if tB == 0 {
		goto iS
	}
	Tz = m.T0[tB].(func(*base.Module, int32, int32) int32)(m, h3, tA)
	a = m.M
	bc = Tz
iT:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = bc
	h4 = 0
	h5 = 486
	if bc == h4 {
		e = l0
		f = l1
		d = b
		g = h4
		h = h5
		goto a
	}
	TB = m.G1
	tC = *(*int32)(unsafe.Add(a, uint32(TB)+uint32(_consts[19])))
	TC = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	tD = *(*int32)(unsafe.Add(a, uint32(TC)+72))
	if tD == 0 {
		goto iU
	}
	TD = m.T0[tD].(func(*base.Module, int32, int32) int32)(m, bc, tC)
	a = m.M
	h6 = TD
iV:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = h6
	if h6 == 0 {
		e = l0
		f = l1
		d = b
		g = h4
		h = h5
		goto a
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	tE = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < tE {
		goto cS
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = tF
	if tF != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
cS:
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = dz
	TF = m.G1
	TG = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	TH = *(*int32)(unsafe.Add(a, uint32(TF)+uint32(_consts[27])))
	tG = Fn6295(m, TG, TH, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = tG
	if tG == dz {
		e = l0
		f = l1
		d = b
		g = dz
		h = h5
		goto a
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	tH = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < tH {
		goto cT
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = tI
	if tI != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	dA = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	tJ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < tJ {
		goto iW
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = tJ + 1
iW:
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = dA
	tK = m.G1
	TI = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = TI
	TJ = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[29])))
	TK = m.Env.PyObject_VectorcallMethod(m, TJ, b+944, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = TK
	Fn6160(m, dA)
	a = m.M
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	tL = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < tL {
		goto cU
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = tM
	if tM != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	tN = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if tN != 0 {
		goto iX
	}
	o = l0
	p = l1
	j = b
	q = 486
	goto c
iQ:
	tv = 0
	tw = m.Env.PyObject_IsTrue(m, V)
	a = m.M
	if !(tv <= tw) {
		e = l0
		f = l1
		d = b
		g = tv
		h = 484
		goto a
	}
	Tw = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	dx = Tw
	tx = base.B2i32(tw == 0)
	goto iR
H:
	Fn6706(m, l1, b+1036, b+1032, b+1028)
	a = m.M
	UJ = m.G1
	UK = *(*int32)(unsafe.Add(a, uint32(UJ)+uint32(_consts[4])))
	ue = Fn6228(m, UK)
	a = m.M
	if ue != 0 {
		goto iY
	}
	k = 0
	l = dy
	n = 491
	goto b
iS:
	TA = m.Env.PyObject_GetAttr(m, h3, tA)
	a = m.M
	bc = TA
	goto iT
iU:
	TE = m.Env.PyObject_GetAttr(m, bc, tC)
	a = m.M
	h6 = TE
	goto iV
iX:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = tN
	tO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = tO
	TL = m.G1
	tP = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[30])))
	ia = *(*int32)(unsafe.Add(a, uint32(c)+116))
	TM = *(*int32)(unsafe.Add(a, uint32(ia)+4))
	tQ = *(*int32)(unsafe.Add(a, uint32(TM)+72))
	if tQ == tO {
		goto iZ
	}
	TN = m.T0[tQ].(func(*base.Module, int32, int32) int32)(m, ia, tP)
	a = m.M
	Q = TN
i0:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = Q
	tR = 487
	if Q == 0 {
		o = l0
		p = l1
		j = b
		q = tR
		goto c
	}
	ib = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	TP = m.G33
	if ib != TP {
		goto i1
	}
	tS = *(*int32)(unsafe.Add(a, uint32(Q)))
	if tS < 1073741824 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = Q
i3:
	ic = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	tT = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < tT {
		goto cV
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = tU
	if tU != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	id = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	T3 = m.G33
	if id != T3 {
		goto i4
	}
	tV = *(*int32)(unsafe.Add(a, uint32(aC)))
	if tV < 1073741824 {
		goto i5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = aC
i6:
	Ug = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(Ug)+20))
	if dB != 0 {
		goto i7
	}
	tW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+912)) = tW + 11148
	Uh = m.G17
	Ui = *(*int32)(unsafe.Add(a, uint32(Uh)))
	Uj = m.Env.PyErr_Format(m, Ui, tW+68169, b+912)
	a = m.M
	goto b2
iZ:
	TO = m.Env.PyObject_GetAttr(m, ia, tP)
	a = m.M
	Q = TO
	goto i0
I:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = b5
	if b5 == 0 {
		goto b2
	}
	goto i3
i1:
	TR = m.G27
	if ib != TR {
		goto i8
	}
	TS = m.G27
	TT = *(*int32)(unsafe.Add(a, uint32(TS)+44))
	TU = m.T0[TT].(func(*base.Module, int32) int32)(m, Q)
	a = m.M
	b5 = TU
	goto I
i2:
	*(*int32)(unsafe.Add(a, uint32(Q))) = tS + 1
	TQ = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	b5 = TQ
	goto I
i8:
	TV = m.G25
	if ib == TV {
		TW = m.G25
		TX = *(*int32)(unsafe.Add(a, uint32(TW)+44))
		TY = m.T0[TX].(func(*base.Module, int32) int32)(m, Q)
		a = m.M
		b5 = TY
		goto I
	}
	TZ = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(TZ)+uint32(_consts[31])))
	T2 = m.Env.PyObject_Format(m, Q, T1)
	a = m.M
	b5 = T2
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = b6
	if b6 == 0 {
		o = l0
		p = l1
		j = b
		q = tR
		goto c
	}
	goto i6
i4:
	T5 = m.G27
	if id != T5 {
		goto i9
	}
	T6 = m.G27
	T7 = *(*int32)(unsafe.Add(a, uint32(T6)+44))
	T8 = m.T0[T7].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	b6 = T8
	goto J
i5:
	*(*int32)(unsafe.Add(a, uint32(aC))) = tV + 1
	T4 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	b6 = T4
	goto J
i9:
	T9 = m.G25
	if id == T9 {
		Ua = m.G25
		Ub = *(*int32)(unsafe.Add(a, uint32(Ua)+44))
		Uc = m.T0[Ub].(func(*base.Module, int32) int32)(m, aC)
		a = m.M
		b6 = Uc
		goto J
	}
	Ud = m.G1
	Ue = *(*int32)(unsafe.Add(a, uint32(Ud)+uint32(_consts[31])))
	Uf = m.Env.PyObject_Format(m, aC, Ue)
	a = m.M
	b6 = Uf
	goto J
i7:
	Uk = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[26])))
	Ul = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	tY = *(*int32)(unsafe.Add(a, uint32(Ul)+72))
	if tY == 0 {
		goto ja
	}
	Um = m.T0[tY].(func(*base.Module, int32, int32) int32)(m, dB, tX)
	a = m.M
	B = Um
jb:
	ie = 0
	dC = 487
	if B == ie {
		e = l0
		f = l1
		d = b
		g = ie
		h = dC
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Uo = m.G33
	if ig != Uo {
		goto jc
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < tZ {
		goto jd
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = tZ + 1
jd:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = B
je:
	t0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < t0 {
		goto cW
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = t1
	if t1 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cW:
	ih = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+1040)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+1048)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = ij
	UA = m.G1
	UB = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+1044)) = UB
	UC = *(*int32)(unsafe.Add(a, uint32(ih)+8))
	UD = *(*int32)(unsafe.Add(a, uint32(ii)+8))
	UE = *(*int32)(unsafe.Add(a, uint32(ij)+8))
	t2 = *(*int32)(unsafe.Add(a, uint32(ii)+16))
	ik = 25
	il = 31
	im = 2
	in = 7
	t3 = *(*int32)(unsafe.Add(a, uint32(ih)+16))
	t4 = *(*int32)(unsafe.Add(a, uint32(ij)+16))
	bd = Fn6750(m, b+1040, 4, UC+UD+UE+1, t2<<(uint(ik)%32)>>(uint(il)%32)+int32(uint32(t2)>>(uint(im)%32))&in|(t3<<(uint(ik)%32)>>(uint(il)%32)+int32(uint32(t3)>>(uint(im)%32))&in)|(t4<<(uint(ik)%32)>>(uint(il)%32)+int32(uint32(t4)>>(uint(im)%32))&in))
	a = m.M
	if bd == 0 {
		e = l0
		f = l1
		d = b
		g = ie
		h = dC
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	t5 = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < t5 {
		goto cX
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = t6
	if t6 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	ip = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	t7 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < t7 {
		goto cY
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = t8
	if t8 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	iq = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	t9 = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < t9 {
		goto cZ
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = ua
	if ua != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
cZ:
	UF = m.G1
	UG = *(*int32)(unsafe.Add(a, uint32(UF)+uint32(_consts[26])))
	ub = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = ub
	UH = *(*int32)(unsafe.Add(a, uint32(c)+68))
	UI = m.Env.PyObject_SetItem(m, UH, UG, bd)
	a = m.M
	if ub <= UI {
		goto jf
	}
	e = l0
	f = l1
	d = b
	g = bd
	h = dC
	goto a
ja:
	Un = m.Env.PyObject_GetAttr(m, dB, tX)
	a = m.M
	B = Un
	goto jb
jc:
	Up = m.G27
	if ig != Up {
		goto jg
	}
	Uq = m.G27
	Ur = *(*int32)(unsafe.Add(a, uint32(Uq)+44))
	Us = m.T0[Ur].(func(*base.Module, int32) int32)(m, B)
	a = m.M
	dD = Us
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = dD
	if dD != 0 {
		goto je
	}
	e = l0
	f = l1
	d = b
	g = B
	h = dC
	goto a
jg:
	Ut = m.G25
	if ig == Ut {
		Uu = m.G25
		Uv = *(*int32)(unsafe.Add(a, uint32(Uu)+44))
		Uw = m.T0[Uv].(func(*base.Module, int32) int32)(m, B)
		a = m.M
		dD = Uw
		goto c0
	}
	Ux = m.G1
	Uy = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[31])))
	Uz = m.Env.PyObject_Format(m, B, Uy)
	a = m.M
	dD = Uz
	goto c0
jf:
	uc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < uc {
		goto H
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = ud
	if ud != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	goto H
iY:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ue
	UL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	be = *(*int32)(unsafe.Add(a, uint32(UL)+16))
	if be == 0 {
		uf = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = uf + 76602
		UM = m.G17
		UN = *(*int32)(unsafe.Add(a, uint32(UM)))
		UO = m.Env.PyErr_Format(m, UN, uf+68169, b+48)
		a = m.M
		k = 0
		l = dy
		n = 492
		goto b
	}
	UP = m.G26
	if be == UP {
		goto c1
	}
	UQ = m.G14
	if be == UQ {
		goto c1
	}
	UR = m.G5
	if be != UR {
		goto jh
	}
c1:
	US = m.G26
	ui = base.B2i32(be == US)
ji:
	if ui == 0 {
		goto h
	}
	UT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(UT)+36))
	if bf != 0 {
		goto jj
	}
	uj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+864)) = uj + 51569
	UU = m.G17
	UV = *(*int32)(unsafe.Add(a, uint32(UU)))
	UW = m.Env.PyErr_Format(m, UV, uj+68169, b+864)
	a = m.M
	um = dy
jk:
	k = 0
	l = um
	n = 493
	goto b
jh:
	ug = 0
	uh = m.Env.PyObject_IsTrue(m, be)
	a = m.M
	if ug <= uh {
		ui = uh
		goto ji
	}
	k = ug
	l = 0
	n = 492
	goto b
c2:
	if un == 0 {
		goto h2
	}
	uo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = uo
	U1 = m.G1
	U2 = *(*int32)(unsafe.Add(a, uint32(U1)+uint32(_consts[33])))
	up = Fn6228(m, U2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = up
	uq = 494
	if up != 0 {
		goto jl
	}
	af = 0
	ag = uo
	ah = uq
	goto n
jj:
	UX = m.G26
	if bf == UX {
		goto c3
	}
	UY = m.G14
	if bf == UY {
		goto c3
	}
	UZ = m.G5
	if bf != UZ {
		goto jm
	}
c3:
	U0 = m.G26
	un = base.B2i32(bf == U0)
	goto c2
jm:
	uk = 0
	ul = m.Env.PyObject_IsTrue(m, bf)
	a = m.M
	if uk <= ul {
		un = ul
		goto c2
	}
	um = uk
	goto jk
jl:
	U3 = m.G1
	ur = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[17])))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+116))
	U4 = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	us = *(*int32)(unsafe.Add(a, uint32(U4)+72))
	if us == 0 {
		goto jn
	}
	U5 = m.T0[us].(func(*base.Module, int32, int32) int32)(m, ir, ur)
	a = m.M
	bg = U5
jo:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = bg
	is = 0
	b7 = 495
	if bg != 0 {
		goto jp
	}
	k = is
	l = 0
	n = b7
	goto b
jn:
	U6 = m.Env.PyObject_GetAttr(m, ir, ur)
	a = m.M
	bg = U6
	goto jo
jp:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = bg
	ut = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ut {
		goto jq
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = ut + 1
jq:
	U7 = m.G1
	U8 = *(*int32)(unsafe.Add(a, uint32(U7)+uint32(_consts[34])))
	bh = Fn6228(m, U8)
	a = m.M
	if bh == 0 {
		k = is
		l = 0
		n = b7
		goto b
	}
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 == 0 {
		k = is
		l = bh
		n = b7
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = b8
	U9 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = U9
	Va = m.G1
	Vb = *(*int32)(unsafe.Add(a, uint32(Va)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = bh
	uu = 0
	Vc = m.Env.PyObject_VectorcallMethod(m, Vb, b+944, int32(-2147483645), uu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = Vc
	Vd = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Fn6160(m, Vd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = uu
	uv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < uv {
		goto c4
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = uw
	if uw != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
c4:
	ux = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ux {
		goto c5
	}
	uy = ux + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = uy
	if uy != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
c5:
	it = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	uz = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < uz {
		goto c6
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = uA
	if uA != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
c6:
	iu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = iu
	Ve = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if Ve == 0 {
		k = 0
		l = iu
		n = b7
		goto b
	}
	Vf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Vg = *(*int32)(unsafe.Add(a, uint32(Vf)+32))
	if Vg == 0 {
		uB = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+896)) = uB + 17951
		Vh = m.G17
		Vi = *(*int32)(unsafe.Add(a, uint32(Vh)))
		Vj = m.Env.PyErr_Format(m, Vi, uB+68169, b+896)
		a = m.M
		k = 0
		l = iu
		n = b7
		goto b
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Vk = *(*int32)(unsafe.Add(a, uint32(iv)+4))
	Vl = m.G32
	if Vk == Vl {
		goto jr
	}
	dE = b + 948
	dF = -2147483646
aF:
	Vm = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = Vm
	Vn = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = Vn
	Vo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Vp = *(*int32)(unsafe.Add(a, uint32(Vo)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = Vp
	Vq = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	uG = 0
	uH = Fn6235(m, Vq, dE, dF, uG)
	a = m.M
	Vr = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Fn6160(m, Vr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = uG
	iB = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	uI = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < uI {
		goto c7
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = uJ
	if uJ != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
c7:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	iC = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	uK = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < uK {
		goto c8
	}
	uL = uK + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = uL
	if uL != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
c8:
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = dG
	if uH == dG {
		af = dG
		ag = dG
		ah = uq
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = uH
	Vs = m.G1
	uM = *(*int32)(unsafe.Add(a, uint32(Vs)+uint32(_consts[35])))
	iD = *(*int32)(unsafe.Add(a, uint32(c)+116))
	Vt = *(*int32)(unsafe.Add(a, uint32(iD)+4))
	uN = *(*int32)(unsafe.Add(a, uint32(Vt)+72))
	if uN == 0 {
		goto js
	}
	Vu = m.T0[uN].(func(*base.Module, int32, int32) int32)(m, iD, uM)
	a = m.M
	R = Vu
jt:
	iE = 0
	dH = 497
	if R != 0 {
		goto ju
	}
	k = 0
	l = iE
	n = dH
	goto b
jr:
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(iv)+8))
	uC = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < uC {
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(iw))) = uC + 1
jv:
	uD = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < uD {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(ix))) = uD + 1
jw:
	iy = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = ix
	iz = 3
	iA = b + 944
	uE = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < uE {
		dE = iA
		dF = iz
		goto aF
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = uF
	if uF != 0 {
		dE = iA
		dF = iz
		goto aF
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
	dE = iA
	dF = iz
	goto aF
js:
	Vv = m.Env.PyObject_GetAttr(m, iD, uM)
	a = m.M
	R = Vv
	goto jt
ju:
	dI = *(*int32)(unsafe.Add(a, uint32(c)+100))
	Vw = m.G5
	if dI == Vw {
		Vx = m.G1
		Vy = m.G16
		Vz = *(*int32)(unsafe.Add(a, uint32(Vy)))
		m.Env.PyErr_SetString(m, Vz, Vx+67885)
		a = m.M
		k = R
		l = iE
		n = dH
		goto b
	}
	VA = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	VB = m.G9
	if VA != VB {
		goto jx
	}
	iF = m.Env.PyDict_Copy(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = iF
	if iF != 0 {
		uO = iF
		goto c9
	}
	qQ = R
	qR = 497
	goto Y
c9:
	VD = m.G1
	VE = *(*int32)(unsafe.Add(a, uint32(VD)+uint32(_consts[36])))
	uP = Fn6295(m, R, VE, uO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = uP
	if uP == 0 {
		k = R
		l = iE
		n = dH
		goto b
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < uQ {
		goto da
	}
	uR = uQ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = uR
	if uR != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
da:
	iI = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	uS = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < uS {
		goto db
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = uT
	if uT != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
db:
	uU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = uU
	VF = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	uV = Fn6701(m, l0, VF, b+1084)
	a = m.M
	iJ = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	uW = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < uW {
		goto dc
	}
	uX = uW + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = uX
	if uX != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	if uV == 1 {
		goto jy
	}
	if uV != 0 {
		k = 0
		l = uU
		n = dH
		goto b
	}
	uY = *(*int32)(unsafe.Add(a, uint32(b)+1084))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = uY
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = 0
	iK = uY
	goto ay
jx:
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = dI
	iG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = iG
	VC = m.G9
	iH = Fn6235(m, VC, b+948, -2147483647, iG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = iH
	if iH != 0 {
		uO = iH
		goto c9
	}
	af = R
	ag = iG
	ah = 497
	goto n
jy:
	VG = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = VG
	VH = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = VH
	VI = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = VI
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	T = b
	goto g
h6:
	VM = m.Env.PyObject_GetAttr(m, iN, u2)
	a = m.M
	bi = VM
	goto h7
h4:
	ve = Fn6701(m, l0, vd, b+1084)
	a = m.M
	iP = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	vf = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < vf {
		goto dd
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = vg
	if vg != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
dd:
	vh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = vh
	if ve == 1 {
		goto jz
	}
	if ve != 0 {
		k = 0
		l = vh
		n = vc
		goto b
	}
	VU = *(*int32)(unsafe.Add(a, uint32(b)+1084))
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = 0
	ap = VU
	goto ax
jz:
	VV = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = VV
	VW = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = VW
	VX = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = VX
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	T = b
	goto g
hW:
	vi = 0
	vj = m.Env.PyObject_IsTrue(m, ap)
	a = m.M
	if vi <= vj {
		vk = vj
		goto hX
	}
	k = 0
	l = vi
	n = 501
	goto b
hY:
	vn = m.Env.PyErr_Occurred(m)
	a = m.M
	if vn == 0 {
		goto de
	}
	V4 = m.G20
	V5 = *(*int32)(unsafe.Add(a, uint32(V4)))
	V6 = m.Env.PyErr_GivenExceptionMatches(m, vn, V5)
	a = m.M
	if V6 != 0 {
		goto jA
	}
	vo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = vo
	vp = vo
jB:
	k = 0
	l = vp
	n = 502
	goto b
de:
	iR = Fn6258(m, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = iR
	if iR != 0 {
		iS = iR
		goto cA
	}
	vp = 0
	goto jB
jA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto de
hZ:
	Wa = m.Env.PyObject_GetAttr(m, iT, vr)
	a = m.M
	W = Wa
	goto h0
h1:
	vu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < vu {
		goto jC
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = vu + 1
jC:
	vv = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = Wb
	Wc = *(*int32)(unsafe.Add(a, uint32(vv)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = W
	Wd = m.Env.PyObject_VectorcallMethod(m, Wc, b+944, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = Wd
	vw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < vw {
		goto df
	}
	vx = vw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = vx
	if vx != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
df:
	iU = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	vy = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < vy {
		goto dg
	}
	vz = vy + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = vz
	if vz != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
dg:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = dM
	aD = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if aD == dM {
		af = dM
		ag = dM
		ah = vt
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	We = m.G26
	if aD == We {
		goto dh
	}
	Wf = m.G14
	if aD == Wf {
		goto dh
	}
	Wg = m.G5
	if aD != Wg {
		goto jD
	}
dh:
	Wh = m.G26
	vC = base.B2i32(aD == Wh)
jE:
	if vC != 0 {
		goto jF
	}
	Wi = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bj = *(*int32)(unsafe.Add(a, uint32(Wi)+12))
	if bj != 0 {
		goto jG
	}
	vD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+880)) = vD + 67026
	Wj = m.G17
	Wk = *(*int32)(unsafe.Add(a, uint32(Wj)))
	Wl = m.Env.PyErr_Format(m, Wk, vD+68169, b+880)
	a = m.M
	vG = 0
jH:
	k = 0
	l = vG
	n = 505
	goto b
jD:
	vA = 0
	vB = m.Env.PyObject_IsTrue(m, aD)
	a = m.M
	if vA <= vB {
		vC = vB
		goto jE
	}
	k = 0
	l = vA
	n = 504
	goto b
jF:
	vH = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[0])))
	iV = *(*int32)(unsafe.Add(a, uint32(vH)+uint32(_consts[38])))
	Wr = *(*int32)(unsafe.Add(a, uint32(iV)+12))
	ca = m.Env.X_PyDict_GetItem_KnownHash(m, Wq, iV, Wr)
	a = m.M
	if ca == 0 {
		goto jI
	}
	vI = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < vI {
		X = ca
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = vI + 1
	X = ca
di:
	Wv = m.G1
	vL = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[39])))
	Ww = *(*int32)(unsafe.Add(a, uint32(X)+4))
	vM = *(*int32)(unsafe.Add(a, uint32(Ww)+72))
	if vM == 0 {
		goto jJ
	}
	Wx = m.T0[vM].(func(*base.Module, int32, int32) int32)(m, X, vL)
	a = m.M
	iW = Wx
jK:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = iW
	vN = 508
	if iW != 0 {
		goto jL
	}
	k = X
	l = 0
	n = vN
	goto b
jG:
	Wm = m.G26
	if bj == Wm {
		goto dj
	}
	Wn = m.G14
	if bj == Wn {
		goto dj
	}
	Wo = m.G5
	if bj != Wo {
		goto jM
	}
dj:
	Wp = m.G26
	wq = base.B2i32(bj == Wp)
	goto cx
jM:
	vE = 0
	vF = m.Env.PyObject_IsTrue(m, bj)
	a = m.M
	if vE <= vF {
		wq = vF
		goto cx
	}
	vG = vE
	goto jH
jI:
	vJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if vJ == 0 {
		goto jN
	}
	Ws = m.G20
	Wt = *(*int32)(unsafe.Add(a, uint32(Ws)))
	Wu = m.Env.PyErr_GivenExceptionMatches(m, vJ, Wt)
	a = m.M
	if Wu == 0 {
		goto cy
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jN:
	vK = Fn6258(m, iV)
	a = m.M
	if vK == 0 {
		goto cy
	}
	X = vK
	goto di
jJ:
	Wy = m.Env.PyObject_GetAttr(m, X, vL)
	a = m.M
	iW = Wy
	goto jK
jL:
	vO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < vO {
		goto dk
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = vP
	if vP != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
dk:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = dN
	vQ = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < vQ {
		vR = dN
		goto jO
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = vQ + 1
	Wz = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	vR = Wz
jO:
	iX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = iX
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = vR
	WA = m.G1
	WB = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[40])))
	WC = m.Env.PyObject_VectorcallMethod(m, WB, b+944, int32(-2147483647), iX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = WC
	dO = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if dO == iX {
		goto aG
	}
	vS = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < vS {
		goto aG
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = vT
	if vT != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	vU = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < vU {
		goto dl
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = vV
	if vV != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
dl:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = dP
	iZ = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if iZ == dP {
		k = dP
		l = dP
		n = vN
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = iZ
	i0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = i0
	WD = m.G1
	WE = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[37])))
	WF = *(*int32)(unsafe.Add(a, uint32(c)+60))
	WG = m.Env.PyObject_SetItem(m, iZ, WE, WF)
	a = m.M
	if !(i0 <= WG) {
		k = 0
		l = i0
		n = 509
		goto b
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = dQ
	vW = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < vW {
		vX = dQ
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = vW + 1
	WH = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	vX = WH
jP:
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = dR
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = vX
	WI = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(WI)+uint32(_consts[41])))
	WK = m.Env.PyObject_VectorcallMethod(m, WJ, b+944, int32(-2147483647), dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = WK
	WL = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Fn6160(m, WL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = dR
	vY = 510
	vZ = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if vZ == 0 {
		k = 0
		l = dR
		n = vY
		goto b
	}
	i1 = 0
	WM = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[42])))
	v0 = Fn6751(m, vZ, WN)
	a = m.M
	if v0 < i1 {
		k = i1
		l = i1
		n = vY
		goto b
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	v1 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < v1 {
		goto dm
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = v2
	if v2 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
dm:
	v3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = v3
	if v0 == v3 {
		goto G
	}
	dS = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = dS
	v4 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < v4 {
		v5 = dS
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = v4 + 1
	WO = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	v5 = WO
jQ:
	dT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = v5
	WP = m.G1
	WQ = *(*int32)(unsafe.Add(a, uint32(WP)+uint32(_consts[43])))
	WR = m.Env.PyObject_VectorcallMethod(m, WQ, b+944, int32(-2147483647), dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = WR
	WS = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Fn6160(m, WS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = dT
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if i3 == 0 {
		k = 0
		l = dT
		n = 511
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = i3
	i4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = i4
	i5 = 512
	WT = m.G1
	WU = *(*int32)(unsafe.Add(a, uint32(WT)+uint32(_consts[1])))
	v6 = Fn6751(m, i3, WU)
	a = m.M
	if !(i4 <= v6) {
		k = 0
		l = i4
		n = i5
		goto b
	}
	if v6 != 0 {
		goto dn
	}
	dU = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = dU
	v7 = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < v7 {
		v8 = dU
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = v7 + 1
	WV = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	v8 = WV
jR:
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = v8
	v9 = m.G1
	WW = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = WW
	i6 = 0
	WX = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[45])))
	WY = m.Env.PyObject_VectorcallMethod(m, WX, b+944, int32(-2147483646), i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = WY
	WZ = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Fn6160(m, WZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = i6
	aE = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if aE != 0 {
		goto jS
	}
	k = 0
	l = i6
	n = i5
	goto b
dn:
	dW = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = dW
	we = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < we {
		wf = dW
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = we + 1
	W5 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	wf = W5
jT:
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = dX
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = wf
	W6 = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[1])))
	W8 = m.Env.PyObject_VectorcallMethod(m, W7, b+944, int32(-2147483647), dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = W8
	W9 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Fn6160(m, W9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = dX
	wg = 513
	wh = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if wh != 0 {
		goto jU
	}
	k = 0
	l = dX
	n = wg
	goto b
jS:
	W0 = m.G26
	if aE == W0 {
		goto do
	}
	W1 = m.G14
	if aE == W1 {
		goto do
	}
	W2 = m.G5
	if aE != W2 {
		goto jV
	}
do:
	W3 = m.G26
	wb = base.B2i32(aE != W3)
	dV = aE
jW:
	wc = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < wc {
		goto dp
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = wd
	if wd != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	if wb != 0 {
		goto G
	}
	goto dn
jV:
	i7 = 0
	wa = m.Env.PyObject_IsTrue(m, aE)
	a = m.M
	if wa < i7 {
		k = i7
		l = i7
		n = i5
		goto b
	}
	W4 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	wb = base.B2i32(wa == 0)
	dV = W4
	goto jW
jU:
	wi = Fn6701(m, l0, wh, b+1084)
	a = m.M
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	wj = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < wj {
		goto dq
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = wk
	if wk != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
dq:
	wl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = wl
	if wi == 1 {
		goto jX
	}
	if wi != 0 {
		k = 0
		l = wl
		n = wg
		goto b
	}
	wm = *(*int32)(unsafe.Add(a, uint32(b)+1084))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = wm
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = 0
	i9 = wm
	goto aw
jX:
	Xa = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = Xa
	Xb = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = Xb
	Xc = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = Xc
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	T = b
	goto g
hV:
	wu = Fn6701(m, l0, wt, b+1084)
	a = m.M
	jb = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	wv = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < wv {
		goto dr
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = ww
	if ww != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
dr:
	wx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = wx
	if wu == 1 {
		goto hT
	}
	if wu == 0 {
		goto hS
	}
	wy = wx
	goto cw
hN:
	wF = m.Env.PyErr_Occurred(m)
	a = m.M
	if wF == 0 {
		goto ds
	}
	Xn = m.G20
	Xo = *(*int32)(unsafe.Add(a, uint32(Xn)))
	Xp = m.Env.PyErr_GivenExceptionMatches(m, wF, Xo)
	a = m.M
	if Xp != 0 {
		goto jY
	}
	wG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = wG
	wH = wG
jZ:
	k = 0
	l = wH
	n = 514
	goto b
ds:
	jf = Fn6258(m, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = jf
	if jf != 0 {
		cc = jf
		goto hP
	}
	wH = 0
	goto jZ
jY:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ds
hQ:
	ji = *(*int32)(unsafe.Add(a, uint32(c)+52))
	wO = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < wO {
		wP = ji
		goto j0
	}
	*(*int32)(unsafe.Add(a, uint32(ji))) = wO + 1
	Xs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	wP = Xs
j0:
	jj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = wP
	wQ = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < wQ {
		goto h
	}
	wR = wQ + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = wR
	if wR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
	goto h
cs:
	jp = m.Env.PyList_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = jp
	if jp != 0 {
		goto j1
	}
	o = l0
	p = l1
	j = b
	q = 551
	goto c
hG:
	w2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if w2 == 0 {
		goto dt
	}
	Xx = m.G20
	Xy = *(*int32)(unsafe.Add(a, uint32(Xx)))
	Xz = m.Env.PyErr_GivenExceptionMatches(m, w2, Xy)
	a = m.M
	if Xz != 0 {
		goto j2
	}
	w3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = w3
	e = l0
	f = l1
	d = b
	g = w3
	h = 548
	goto a
dt:
	jl = Fn6258(m, jk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = jl
	if jl != 0 {
		ce = jl
		goto hI
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 548
	goto a
j2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dt
hJ:
	jm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	w9 = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < w9 {
		bk = jm
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(jm))) = w9 + 1
	XB = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bk = XB
	goto au
hK:
	XF = m.Env.PyObject_SetAttr(m, jn, xa, bk)
	a = m.M
	xc = XF
	goto hL
hM:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	xe = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < xe {
		goto du
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = xf
	if xf != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
du:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	goto cs
j1:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = jp
	xg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = xg
	XG = m.G1
	xh = *(*int32)(unsafe.Add(a, uint32(XG)+uint32(_consts[17])))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+116))
	XH = *(*int32)(unsafe.Add(a, uint32(jq)+4))
	xi = *(*int32)(unsafe.Add(a, uint32(XH)+72))
	if xi == xg {
		goto j3
	}
	XI = m.T0[xi].(func(*base.Module, int32, int32) int32)(m, jq, xh)
	a = m.M
	aF = XI
j4:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = aF
	if aF != 0 {
		goto j5
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 552
	goto a
j3:
	XJ = m.Env.PyObject_GetAttr(m, jq, xh)
	a = m.M
	aF = XJ
	goto j4
j5:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = aF
	xj = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < xj {
		xk = aF
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = xj + 1
	XK = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	xk = XK
j6:
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = xk
	xl = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = XL
	XM = *(*int32)(unsafe.Add(a, uint32(xl)+uint32(_consts[19])))
	xm = 0
	XN = m.Env.PyObject_VectorcallMethod(m, XM, b+944, int32(-2147483646), xm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = XN
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if d3 == xm {
		goto aH
	}
	xn = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < xn {
		goto aH
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = xo
	if xo != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	jr = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	xp = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < xp {
		goto dv
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = xq
	if xq != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	xr = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if xr == 0 {
		o = l0
		p = l1
		j = b
		q = 552
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = xr
	xs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = xs
	XO = m.G1
	XP = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[20])))
	if XP == xs {
		goto dw
	}
	XQ = m.G1
	XR = *(*int32)(unsafe.Add(a, uint32(XQ)+uint32(_consts[21])))
	js = Fn6228(m, XR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = js
	if js != 0 {
		goto j7
	}
	o = l0
	p = l1
	j = b
	q = 553
	goto c
dw:
	xz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = xz
	xA = m.G1
	XX = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[0])))
	ju = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[47])))
	XY = *(*int32)(unsafe.Add(a, uint32(ju)+12))
	d4 = m.Env.X_PyDict_GetItem_KnownHash(m, XX, ju, XY)
	a = m.M
	if d4 == xz {
		goto j8
	}
	xB = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < xB {
		goto j9
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = xB + 1
j9:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = d4
ka:
	X2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d5 = *(*int32)(unsafe.Add(a, uint32(X2)+20))
	if d5 != 0 {
		goto kb
	}
	xF = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xF + 11148
	X3 = m.G17
	X4 = *(*int32)(unsafe.Add(a, uint32(X3)))
	X5 = m.Env.PyErr_Format(m, X4, xF+68169, b+64)
	a = m.M
kc:
	e = l0
	f = l1
	d = b
	g = 0
	h = 556
	goto a
j7:
	xt = 553
	XS = *(*int32)(unsafe.Add(a, uint32(c)+44))
	xu = m.Env.PyObject_IsInstance(m, XS, js)
	a = m.M
	if xu == -1 {
		e = l0
		f = l1
		d = b
		g = 0
		h = xt
		goto a
	}
	jt = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	xv = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < xv {
		goto dx
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = xw
	if xw != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
dx:
	xx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = xx
	if xu != 0 {
		goto dw
	}
	XT = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[48])))
	XV = m.G12
	XW = *(*int32)(unsafe.Add(a, uint32(XV)))
	xy = 0
	Fn6291(m, XW, XU, xy, xy)
	a = m.M
	e = l0
	f = l1
	d = b
	g = xx
	h = xt
	goto a
kb:
	X6 = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[23])))
	X7 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	xH = *(*int32)(unsafe.Add(a, uint32(X7)+72))
	if xH == 0 {
		goto kd
	}
	X8 = m.T0[xH].(func(*base.Module, int32, int32) int32)(m, d5, xG)
	a = m.M
	jv = X8
ke:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = jv
	d6 = 0
	aq = 556
	if jv == d6 {
		e = l0
		f = l1
		d = b
		g = d6
		h = aq
		goto a
	}
	jw = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Ya = *(*int32)(unsafe.Add(a, uint32(jw)+4))
	Yb = m.G32
	if Ya == Yb {
		goto kf
	}
	d7 = b + 948
	d8 = -2147483648
aI:
	Yc = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = Yc
	Yd = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = Yd
	xM = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = Ye
	cf = *(*int32)(unsafe.Add(a, uint32(xM)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = cf
	if cf == 0 {
		e = l0
		f = l1
		d = b
		g = d6
		h = aq
		goto a
	}
	xN = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < xN {
		xO = cf
		goto kg
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = xN + 1
	Yf = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	xO = Yf
kg:
	Yg = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Yh = m.Env.PyObject_Vectorcall(m, Yg, d7, d8, xO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = Yh
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if d9 == 0 {
		goto aJ
	}
	xP = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < xP {
		goto aJ
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = xQ
	if xQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	jC = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	xR = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < xR {
		goto dy
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = xS
	if xS != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
dy:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	jD = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	xT = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < xT {
		goto dz
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = xU
	if xU != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 0
	jE = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	xV = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < xV {
		goto dA
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = xW
	if xW != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
dA:
	xX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = xX
	jF = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if jF == xX {
		e = l0
		f = l1
		d = b
		g = d6
		h = aq
		goto a
	}
	Yi = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(jF)+4))
	xZ = *(*int32)(unsafe.Add(a, uint32(Yi)+uint32(_consts[51])))
	aG = m.Env.X_PyType_Lookup(m, xY, xZ)
	a = m.M
	if aG == 0 {
		goto kh
	}
	Yj = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	x0 = *(*int32)(unsafe.Add(a, uint32(Yj)+136))
	if x0 != 0 {
		goto ki
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < x1 {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = x1 + 1
kj:
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = aG
	A = aG
kk:
	x2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = x2
	Ym = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	x4 = *(*int32)(unsafe.Add(a, uint32(x3)+4))
	x5 = *(*int32)(unsafe.Add(a, uint32(Ym)+uint32(_consts[52])))
	aH = m.Env.X_PyType_Lookup(m, x4, x5)
	a = m.M
	if aH == x2 {
		goto hC
	}
	x6 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+136))
	if x7 != 0 {
		goto kl
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < x8 {
		goto km
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = x8 + 1
km:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = aH
	jH = aH
	x9 = x6
kn:
	Yo = m.G32
	if x9 == Yo {
		goto ko
	}
	eb = b + 948
	ec = -2147483648
aK:
	jN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = jN
	Yp = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = Yp
	Yq = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Yr = Fn6235(m, Yq, eb, ec, jN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = Yr
	ed = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if ed == jN {
		goto aL
	}
	ye = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < ye {
		goto aL
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = yf
	if yf != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 0
	jO = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	yg = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < yg {
		goto dB
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = yh
	if yh != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
dB:
	yi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = yi
	ee = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if ee == yi {
		goto ap
	}
	yj = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < yj {
		goto dC
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = yk
	if yk != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	jP = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	yl = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < yl {
		goto dD
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = ym
	if ym != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
dD:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	Ys = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	jQ = Ys
kp:
	ar = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if ar == 0 {
		goto kq
	}
	Yt = m.G5
	if ar != Yt {
		goto kr
	}
kq:
	yn = *(*int32)(unsafe.Add(a, uint32(jQ)+4))
	if yn != 0 {
		jQ = yn
		goto kp
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = cg
	yq = cg
	jR = cg
	jS = cg
ks:
	yr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = yr
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = jS
	ys = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[0])))
	jT = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[53])))
	Yw = *(*int32)(unsafe.Add(a, uint32(jT)+12))
	ch = m.Env.X_PyDict_GetItem_KnownHash(m, Yv, jT, Yw)
	a = m.M
	if ch == yr {
		goto kt
	}
	yt = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < yt {
		goto ku
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = yt + 1
ku:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = ch
	eg = ch
kv:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	YA = *(*int32)(unsafe.Add(a, uint32(jV)+20))
	if YA != 0 {
		goto kw
	}
	yv = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+816)) = yv + 11148
	YB = m.G17
	YC = *(*int32)(unsafe.Add(a, uint32(YB)))
	YD = m.Env.PyErr_Format(m, YC, yv+68169, b+816)
	a = m.M
	Y = 559
	Z = A
	goto p
j8:
	xC = m.Env.PyErr_Occurred(m)
	a = m.M
	if xC == 0 {
		goto dE
	}
	XZ = m.G20
	X0 = *(*int32)(unsafe.Add(a, uint32(XZ)))
	X1 = m.Env.PyErr_GivenExceptionMatches(m, xC, X0)
	a = m.M
	if X1 != 0 {
		goto kx
	}
	xD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = xD
	e = l0
	f = l1
	d = b
	g = xD
	h = 556
	goto a
dE:
	xE = Fn6258(m, ju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = xE
	if xE == 0 {
		goto kc
	}
	goto ka
kx:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dE
kd:
	X9 = m.Env.PyObject_GetAttr(m, d5, xG)
	a = m.M
	jv = X9
	goto ke
kf:
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(jw)+8))
	xI = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < xI {
		goto ky
	}
	*(*int32)(unsafe.Add(a, uint32(jx))) = xI + 1
ky:
	xJ = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < xJ {
		goto kz
	}
	*(*int32)(unsafe.Add(a, uint32(jy))) = xJ + 1
kz:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = jy
	jA = 1
	jB = b + 944
	xK = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < xK {
		d7 = jB
		d8 = jA
		goto aI
	}
	xL = xK + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = xL
	if xL != 0 {
		d7 = jB
		d8 = jA
		goto aI
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
	d7 = jB
	d8 = jA
	goto aI
kh:
	Yk = m.G4
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)))
	m.Env.PyErr_SetObject(m, Yl, xZ)
	a = m.M
	a0 = aq
	goto k
ki:
	jG = m.T0[x0].(func(*base.Module, int32, int32, int32) int32)(m, aG, jF, xY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = jG
	if jG != 0 {
		A = jG
		goto kk
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = aq
	goto a
kl:
	ea = m.T0[x7].(func(*base.Module, int32, int32, int32) int32)(m, aH, x3, x4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = ea
	if ea == 0 {
		goto ap
	}
	Yn = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	jH = ea
	x9 = Yn
	goto kn
ko:
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(jH)+8))
	ya = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < ya {
		goto kA
	}
	*(*int32)(unsafe.Add(a, uint32(jI))) = ya + 1
kA:
	yb = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < yb {
		goto kB
	}
	*(*int32)(unsafe.Add(a, uint32(jJ))) = yb + 1
kB:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = jJ
	jL = 1
	jM = b + 944
	yc = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < yc {
		eb = jM
		ec = jL
		goto aK
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = yd
	if yd != 0 {
		eb = jM
		ec = jL
		goto aK
	}
	m.Env.X_Py_Dealloc(m, jK)
	a = m.M
	eb = jM
	ec = jL
	goto aK
kr:
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = ar
	yo = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < yo {
		goto kC
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = yo + 1
kC:
	ef = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = ef
	yp = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < yp {
		goto kD
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = yp + 1
kD:
	Yu = m.Env.PyException_GetTraceback(m, ar)
	a = m.M
	yq = ar
	jR = ef
	jS = Yu
	goto ks
kt:
	yu = m.Env.PyErr_Occurred(m)
	a = m.M
	if yu == 0 {
		goto dF
	}
	Yx = m.G20
	Yy = *(*int32)(unsafe.Add(a, uint32(Yx)))
	Yz = m.Env.PyErr_GivenExceptionMatches(m, yu, Yy)
	a = m.M
	if Yz != 0 {
		goto kE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	cl = A
	goto u
dF:
	jU = Fn6258(m, jT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = jU
	if jU == 0 {
		cl = A
		goto u
	}
	eg = jU
	goto kv
kE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dF
kw:
	YE = *(*int32)(unsafe.Add(a, uint32(jV)+24))
	if YE == 0 {
		yw = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+832)) = yw + 43940
		YF = m.G17
		YG = *(*int32)(unsafe.Add(a, uint32(YF)))
		YH = m.Env.PyErr_Format(m, YG, yw+68169, b+832)
		a = m.M
		Y = 561
		Z = A
		goto p
	}
	YI = *(*int32)(unsafe.Add(a, uint32(jV)+28))
	if YI == 0 {
		yx = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+848)) = yx + 28047
		YJ = m.G17
		YK = *(*int32)(unsafe.Add(a, uint32(YJ)))
		YL = m.Env.PyErr_Format(m, YK, yx+68169, b+848)
		a = m.M
		Y = 563
		Z = A
		goto p
	}
	YM = *(*int32)(unsafe.Add(a, uint32(eg)+4))
	YN = m.G32
	if YM != YN {
		eh = b + 944 | 4
		ei = -2147483648
		goto aM
	}
	jW = *(*int32)(unsafe.Add(a, uint32(eg)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	yy = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < yy {
		goto kF
	}
	*(*int32)(unsafe.Add(a, uint32(jW))) = yy + 1
kF:
	yz = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < yz {
		goto kG
	}
	*(*int32)(unsafe.Add(a, uint32(jX))) = yz + 1
kG:
	jY = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = jX
	jZ = 1
	j0 = b + 944
	yA = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < yA {
		eh = j0
		ei = jZ
		goto aM
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = yB
	if yB != 0 {
		eh = j0
		ei = jZ
		goto aM
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
	eh = j0
	ei = jZ
aM:
	YO = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = YO
	YP = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = YP
	YQ = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = YQ
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	YR = *(*int32)(unsafe.Add(a, uint32(j1)+24))
	YS = *(*int32)(unsafe.Add(a, uint32(j1)+20))
	YT = *(*int32)(unsafe.Add(a, uint32(j1)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = YT
	YU = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = YU
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = YS
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = YR
	YV = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = ci
	if ci == 0 {
		cl = A
		goto u
	}
	yC = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < yC {
		yD = ci
		goto kH
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = yC + 1
	YW = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	yD = YW
kH:
	YX = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	YY = m.Env.PyObject_Vectorcall(m, YX, eh, ei, yD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = YY
	ej = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if ej == 0 {
		goto aN
	}
	yE = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < yE {
		goto aN
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = yF
	if yF != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	yG = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < yG {
		goto dG
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(j2))) = yH
	if yH != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, j2)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 0
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	yI = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < yI {
		goto dH
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(j3))) = yJ
	if yJ != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, j3)
	a = m.M
dH:
	yK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = yK
	yL = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if yL == yK {
		cl = A
		goto u
	}
	yM = Fn6701(m, l0, yL, b+1084)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	yN = *(*int32)(unsafe.Add(a, uint32(j4)))
	if 1073741823 < yN {
		goto dI
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(j4))) = yO
	if yO != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, j4)
	a = m.M
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	if yM == 1 {
		goto kI
	}
	if yM != 0 {
		aK = 557
		D = A
		goto l
	}
	YZ = *(*int32)(unsafe.Add(a, uint32(b)+1084))
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = 0
	bl = YZ
	bm = jR
	bn = A
	goto aq
kI:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = jS
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = jR
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = yq
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	T = b
	goto g
cr:
	if bm == 0 {
		goto aO
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < y4 {
		goto aO
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = y5
	if y5 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aO:
	y6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = y6
	ek = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	if ek == y6 {
		goto aP
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < y7 {
		goto aP
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = y8
	if y8 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
aP:
	y9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1036)) = y9
	el = *(*int32)(unsafe.Add(a, uint32(b)+1020))
	if el == y9 {
		goto aQ
	}
	za = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < za {
		goto aQ
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = zb
	if zb != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
aQ:
	zc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = zc
	aI = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	if aI == zc {
		goto o
	}
	Zi = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(Zi)+uint32(_consts[6])))
	Zj = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ze = *(*int32)(unsafe.Add(a, uint32(Zj)+64))
	if ze != 0 {
		goto kJ
	}
	Zk = m.Env.PyObject_Call(m, aI, zd, int32(0))
	a = m.M
	aJ = Zk
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = aJ
	zg = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < zg {
		goto dK
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = zh
	if zh != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
dK:
	zi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = zi
	if aJ != 0 {
		goto kK
	}
	e = l0
	f = l1
	d = b
	g = zi
	h = 556
	goto a
hD:
	Y5 = m.Env.PyObject_GetAttr(m, bl, yP)
	a = m.M
	cj = Y5
	goto hE
hF:
	Y6 = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(Y6)+uint32(_consts[10])))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Y7 = *(*int32)(unsafe.Add(a, uint32(j5)+4))
	yS = *(*int32)(unsafe.Add(a, uint32(Y7)+76))
	if yS == 0 {
		goto kL
	}
	Y8 = m.T0[yS].(func(*base.Module, int32, int32, int32) int32)(m, j5, yR, cj)
	a = m.M
	yT = Y8
kM:
	if 0 <= yT {
		goto kN
	}
	Y = 566
	Z = bn
	goto p
kL:
	Y9 = m.Env.PyObject_SetAttr(m, j5, yR, cj)
	a = m.M
	yT = Y9
	goto kM
kN:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	yU = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < yU {
		goto dL
	}
	yV = yU + -1
	*(*int32)(unsafe.Add(a, uint32(j6))) = yV
	if yV != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, j6)
	a = m.M
dL:
	yW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = yW
	Za = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(Za)+uint32(_consts[55])))
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	Zb = *(*int32)(unsafe.Add(a, uint32(j7)+4))
	yY = *(*int32)(unsafe.Add(a, uint32(Zb)+72))
	if yY == yW {
		goto kO
	}
	Zc = m.T0[yY].(func(*base.Module, int32, int32) int32)(m, j7, yX)
	a = m.M
	ck = Zc
kP:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = ck
	if ck != 0 {
		goto kQ
	}
	aK = 567
	D = bn
	goto l
kO:
	Zd = m.Env.PyObject_GetAttr(m, j7, yX)
	a = m.M
	ck = Zd
	goto kP
kQ:
	Ze = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(Ze)+uint32(_consts[55])))
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	Zf = *(*int32)(unsafe.Add(a, uint32(j8)+4))
	y0 = *(*int32)(unsafe.Add(a, uint32(Zf)+76))
	if y0 == 0 {
		goto kR
	}
	Zg = m.T0[y0].(func(*base.Module, int32, int32, int32) int32)(m, j8, yZ, ck)
	a = m.M
	y1 = Zg
kS:
	if 0 <= y1 {
		goto kT
	}
	Y = 567
	Z = bn
	goto p
kR:
	Zh = m.Env.PyObject_SetAttr(m, j8, yZ, ck)
	a = m.M
	y1 = Zh
	goto kS
kT:
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	y2 = *(*int32)(unsafe.Add(a, uint32(j9)))
	if 1073741823 < y2 {
		goto dM
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(j9))) = y3
	if y3 != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, j9)
	a = m.M
dM:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	goto cr
kJ:
	Zl = m.G1
	Zm = m.Env.Py_EnterRecursiveCall(m, Zl+14230)
	a = m.M
	if Zm != 0 {
		goto dN
	}
	zf = m.T0[ze].(func(*base.Module, int32, int32, int32) int32)(m, aI, zd, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if zf != 0 {
		aJ = zf
		goto dJ
	}
	Zn = m.Env.PyErr_Occurred(m)
	a = m.M
	if Zn != 0 {
		goto dN
	}
	Zo = m.G1
	Zp = m.G24
	Zq = *(*int32)(unsafe.Add(a, uint32(Zp)))
	m.Env.PyErr_SetString(m, Zq, Zo+53462)
	a = m.M
dN:
	aJ = 0
	goto dJ
kK:
	zj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < zj {
		goto dO
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = zk
	if zk != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = 0
	goto o
hy:
	Zy = m.G1
	Zz = m.Env.Py_EnterRecursiveCall(m, Zy+14230)
	a = m.M
	if Zz != 0 {
		goto dP
	}
	zE = m.T0[zD].(func(*base.Module, int32, int32, int32) int32)(m, D, er, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if zE != 0 {
		E = zE
		goto cm
	}
	ZA = m.Env.PyErr_Occurred(m)
	a = m.M
	if ZA != 0 {
		goto dP
	}
	ZB = m.G1
	ZC = m.G24
	ZD = *(*int32)(unsafe.Add(a, uint32(ZC)))
	m.Env.PyErr_SetString(m, ZD, ZB+53462)
	a = m.M
dP:
	E = 0
	goto cm
hz:
	ZI = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	kb = ZI
	goto hA
hB:
	es = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if es == 0 {
		goto aR
	}
	zN = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < zN {
		goto aR
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = zO
	if zO != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
aR:
	zP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = zP
	et = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if et == zP {
		goto aS
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < zQ {
		goto aS
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = zR
	if zR != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
aS:
	zS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = zS
	eu = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if eu == zS {
		goto aT
	}
	zT = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < zT {
		goto aT
	}
	zU = zT + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = zU
	if zU != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
aT:
	zV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = zV
	zW = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	ev = *(*int32)(unsafe.Add(a, uint32(zW)))
	ZN = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	*(*int32)(unsafe.Add(a, uint32(zW))) = ZN
	ew = *(*int32)(unsafe.Add(a, uint32(b)+1020))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	if ev == zV {
		goto aU
	}
	zX = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < zX {
		goto aU
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = zY
	if zY != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
aU:
	if ex == 0 {
		goto aV
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < zZ {
		goto aV
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = z0
	if z0 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
aV:
	if ew == 0 {
		goto o
	}
	z1 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < z1 {
		goto o
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = z2
	if z2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
	goto o
kU:
	kd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ez
	z6 = *(*int32)(unsafe.Add(a, uint32(kd)))
	if 1073741823 < z6 {
		goto dQ
	}
	z7 = z6 + -1
	*(*int32)(unsafe.Add(a, uint32(kd))) = z7
	if z7 != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, kd)
	a = m.M
dQ:
	z8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = z8
	ZV = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(ZV)+uint32(_consts[20])))
	if ZW == z8 {
		goto dR
	}
	ZX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(ZX)+20))
	if eA != 0 {
		goto kV
	}
	z9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+800)) = z9 + 11148
	ZY = m.G17
	ZZ = *(*int32)(unsafe.Add(a, uint32(ZY)))
	Z0 = m.Env.PyErr_Format(m, ZZ, z9+68169, b+800)
	a = m.M
	e = l0
	f = l1
	d = b
	g = 0
	h = 569
	goto a
hw:
	ZR = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(ZR)+uint32(_consts[55])))
	ZS = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	z5 = *(*int32)(unsafe.Add(a, uint32(ZS)+72))
	if z5 == 0 {
		goto kW
	}
	ZT = m.T0[z5].(func(*base.Module, int32, int32) int32)(m, ey, z4)
	a = m.M
	ez = ZT
kX:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = ez
	if ez != 0 {
		goto kU
	}
	goto hx
kW:
	ZU = m.Env.PyObject_GetAttr(m, ey, z4)
	a = m.M
	ez = ZU
	goto kX
dR:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+76))
	aac = m.G26
	if cm == aac {
		goto dS
	}
	aad = m.G14
	if cm == aad {
		goto dS
	}
	aae = m.G5
	if cm != aae {
		goto kY
	}
dS:
	aaf = m.G26
	Aj = base.B2i32(cm == aaf)
kZ:
	if Aj != 0 {
		r = l0
		u = l1
		i = b
		goto f
	}
	kh = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = kh
	eC = 574
	if kh != 0 {
		goto k0
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = eC
	goto a
kV:
	Z1 = m.G1
	Aa = *(*int32)(unsafe.Add(a, uint32(Z1)+uint32(_consts[23])))
	Z2 = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	Ab = *(*int32)(unsafe.Add(a, uint32(Z2)+72))
	if Ab == 0 {
		goto k1
	}
	Z3 = m.T0[Ab].(func(*base.Module, int32, int32) int32)(m, eA, Aa)
	a = m.M
	aa = Z3
k2:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = aa
	ke = 569
	if aa != 0 {
		goto k3
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = ke
	goto a
k1:
	Z4 = m.Env.PyObject_GetAttr(m, eA, Aa)
	a = m.M
	aa = Z4
	goto k2
k3:
	Z5 = m.G26
	if aa == Z5 {
		goto dT
	}
	Z6 = m.G14
	if aa == Z6 {
		goto dT
	}
	Z7 = m.G5
	if aa != Z7 {
		goto k4
	}
dT:
	Z8 = m.G26
	eB = aa
	Ae = base.B2i32(aa != Z8)
k5:
	Af = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < Af {
		goto dU
	}
	Ag = Af + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = Ag
	if Ag != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
dU:
	kf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = kf
	if Ae == kf {
		goto dR
	}
	aaa = m.G12
	aab = *(*int32)(unsafe.Add(a, uint32(aaa)))
	kg = 0
	Fn6291(m, aab, kg, kg, kg)
	a = m.M
	e = l0
	f = l1
	d = b
	g = kf
	h = ke
	goto a
k4:
	Ac = 0
	Ad = m.Env.PyObject_IsTrue(m, aa)
	a = m.M
	if Ad < Ac {
		e = l0
		f = l1
		d = b
		g = Ac
		h = ke
		goto a
	}
	Z9 = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	eB = Z9
	Ae = base.B2i32(Ad == 0)
	goto k5
kY:
	Ah = 0
	Ai = m.Env.PyObject_IsTrue(m, cm)
	a = m.M
	if Ah <= Ai {
		Aj = Ai
		goto kZ
	}
	e = l0
	f = l1
	d = b
	g = Ah
	h = 570
	goto a
k0:
	Ak = 0
	Al = m.G1
	aag = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[56])))
	aah = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[57])))
	aai = m.Env.PyDict_SetItem(m, kh, aag, aah)
	a = m.M
	if aai < Ak {
		e = l0
		f = l1
		d = b
		g = Ak
		h = eC
		goto a
	}
	Am = m.G1
	An = 0
	aaj = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	aak = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[58])))
	aal = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[59])))
	aam = m.Env.PyDict_SetItem(m, aaj, aak, aal)
	a = m.M
	if aam < An {
		e = l0
		f = l1
		d = b
		g = An
		h = eC
		goto a
	}
	ki = 0
	cn = m.G1
	aan = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[60])))
	aao = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[61])))
	aap = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[0])))
	aaq = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[62])))
	kj = Fn6233(m, cn+819392, ki, aan, c, aao, aap, aaq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = kj
	if kj == ki {
		e = l0
		f = l1
		d = b
		g = ki
		h = eC
		goto a
	}
	kk = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(kj)+76)) = kk
	Ao = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < Ao {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(kk))) = Ao + 1
	kl = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Ap = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < Ap {
		goto aW
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = Aq
	if Aq != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
aW:
	aar = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aar
	km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = km
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = km
	aas = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(aas)+48))
	if bo == 0 {
		Ar = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+96)) = Ar + 52450
		aat = m.G17
		aau = *(*int32)(unsafe.Add(a, uint32(aat)))
		aav = m.Env.PyErr_Format(m, aau, Ar+68169, b+96)
		a = m.M
		e = l0
		f = l1
		d = b
		g = km
		h = 601
		goto a
	}
	aaw = m.G26
	if bo == aaw {
		goto dV
	}
	aax = m.G14
	if bo == aax {
		goto dV
	}
	aay = m.G5
	if bo != aay {
		goto k6
	}
dV:
	aaz = m.G26
	Au = base.B2i32(bo == aaz)
k7:
	Av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Au == 0 {
		goto ho
	}
	eD = *(*int32)(unsafe.Add(a, uint32(Av)+20))
	if eD != 0 {
		goto k8
	}
	Aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = Aw + 11148
	aaA = m.G17
	aaB = *(*int32)(unsafe.Add(a, uint32(aaA)))
	aaC = m.Env.PyErr_Format(m, aaB, Aw+68169, b+704)
	a = m.M
	e = l0
	f = l1
	d = b
	g = 0
	h = 603
	goto a
k6:
	As = 0
	At = m.Env.PyObject_IsTrue(m, bo)
	a = m.M
	if As <= At {
		Au = At
		goto k7
	}
	e = l0
	f = l1
	d = b
	g = As
	h = 601
	goto a
k8:
	aaD = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(aaD)+uint32(_consts[23])))
	aaE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	Ay = *(*int32)(unsafe.Add(a, uint32(aaE)+72))
	if Ay == 0 {
		goto k9
	}
	aaF = m.T0[Ay].(func(*base.Module, int32, int32) int32)(m, eD, Ax)
	a = m.M
	kn = aaF
la:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = kn
	co = 0
	Az = 603
	if kn == co {
		e = l0
		f = l1
		d = b
		g = co
		h = Az
		goto a
	}
	eE = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if eE != 0 {
		goto lb
	}
	AA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+720)) = AA + 11158
	aaH = m.G43
	aaI = *(*int32)(unsafe.Add(a, uint32(aaH)))
	aaJ = m.Env.PyErr_Format(m, aaI, AA+10711, b+720)
	a = m.M
	e = l0
	f = l1
	d = b
	g = co
	h = Az
	goto a
k9:
	aaG = m.Env.PyObject_GetAttr(m, eD, Ax)
	a = m.M
	kn = aaG
	goto la
lb:
	aaK = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(aaK)+uint32(_consts[10])))
	aaL = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	AC = *(*int32)(unsafe.Add(a, uint32(aaL)+72))
	if AC == 0 {
		goto lc
	}
	aaM = m.T0[AC].(func(*base.Module, int32, int32) int32)(m, eE, AB)
	a = m.M
	ab = aaM
ld:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = ab
	AD = 603
	if ab == 0 {
		o = l0
		p = l1
		j = b
		q = AD
		goto c
	}
	aaO = m.G5
	if ab != aaO {
		goto le
	}
	aaP = m.G1
	aaQ = m.G16
	aaR = *(*int32)(unsafe.Add(a, uint32(aaQ)))
	m.Env.PyErr_SetString(m, aaR, aaP+67885)
	a = m.M
	e = l0
	f = l1
	d = b
	g = co
	h = 603
	goto a
lc:
	aaN = m.Env.PyObject_GetAttr(m, eE, AB)
	a = m.M
	ab = aaN
	goto ld
le:
	aaS = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aaT = m.G9
	if aaS != aaT {
		goto lf
	}
	aaU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aaU != 1 {
		goto lg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = ab
q:
	AK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = AK
	aaW = m.G1
	aaX = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	aaY = *(*int32)(unsafe.Add(a, uint32(aaW)+uint32(_consts[36])))
	aaZ = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	AL = Fn6295(m, aaX, aaY, aaZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = AL
	if AL == AK {
		o = l0
		p = l1
		j = b
		q = AD
		goto c
	}
	kr = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	AM = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < AM {
		goto dW
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = AN
	if AN != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, kr)
	a = m.M
dW:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	ks = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	AO = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < AO {
		goto dX
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = AP
	if AP != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
dX:
	aa0 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aa0
	AQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = AQ
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = AQ
	kt = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = kt
	if kt != 0 {
		goto lh
	}
	o = l0
	p = l1
	j = b
	q = 605
	goto c
lf:
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = ab
	kp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = kp
	aaV = m.G9
	AH = Fn6235(m, aaV, b+948, -2147483647, kp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = AH
	if AH != 0 {
		goto li
	}
	e = l0
	f = l1
	d = b
	g = kp
	h = 603
	goto a
lg:
	AE = m.Env.PyDict_Copy(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = AE
	if AE == 0 {
		e = l0
		f = l1
		d = b
		g = co
		h = 603
		goto a
	}
	ko = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	AF = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < AF {
		goto q
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = AG
	if AG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
	goto q
li:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	AI = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < AI {
		goto q
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = AJ
	if AJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
	goto q
lh:
	AR = 0
	ku = 605
	AS = m.G1
	aa1 = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[63])))
	aa2 = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[57])))
	aa3 = m.Env.PyDict_SetItem(m, kt, aa1, aa2)
	a = m.M
	if aa3 < AR {
		e = l0
		f = l1
		d = b
		g = AR
		h = ku
		goto a
	}
	AT = m.G1
	AU = 0
	aa4 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	aa5 = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[58])))
	aa6 = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[59])))
	aa7 = m.Env.PyDict_SetItem(m, aa4, aa5, aa6)
	a = m.M
	if aa7 < AU {
		e = l0
		f = l1
		d = b
		g = AU
		h = ku
		goto a
	}
	kv = 0
	cp = m.G1
	aa8 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[64])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[61])))
	aba = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[0])))
	abb = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[65])))
	kw = Fn6233(m, cp+819408, kv, aa8, c, aa9, aba, abb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = kw
	if kw == kv {
		e = l0
		f = l1
		d = b
		g = kv
		h = ku
		goto a
	}
	kx = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(kw)+76)) = kx
	AV = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < AV {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(kx))) = AV + 1
	ky = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	AW = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < AW {
		goto aX
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(ky))) = AX
	if AX != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
aX:
	abc = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = abc
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = bp
	abd = m.G1
	abe = *(*int32)(unsafe.Add(a, uint32(abd)+uint32(_consts[66])))
	AY = Fn6228(m, abe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = AY
	cq = 638
	if AY == bp {
		e = l0
		f = l1
		d = b
		g = bp
		h = cq
		goto a
	}
	abf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(abf)+20))
	if eF == 0 {
		AZ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+736)) = AZ + 11148
		abg = m.G17
		abh = *(*int32)(unsafe.Add(a, uint32(abg)))
		abi = m.Env.PyErr_Format(m, abh, AZ+68169, b+736)
		a = m.M
		e = l0
		f = l1
		d = b
		g = bp
		h = cq
		goto a
	}
	abj = m.G1
	A0 = *(*int32)(unsafe.Add(a, uint32(abj)+uint32(_consts[23])))
	abk = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	A1 = *(*int32)(unsafe.Add(a, uint32(abk)+72))
	if A1 == 0 {
		goto lj
	}
	abl = m.T0[A1].(func(*base.Module, int32, int32) int32)(m, eF, A0)
	a = m.M
	kz = abl
lk:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = kz
	if kz == 0 {
		e = l0
		f = l1
		d = b
		g = bp
		h = cq
		goto a
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	abn = *(*int32)(unsafe.Add(a, uint32(kA)+4))
	abo = m.G32
	if abn == abo {
		goto ll
	}
	eG = b + 948
	eH = -2147483647
aY:
	abp = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = abp
	abq = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = abq
	abr = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	A6 = 0
	abs = Fn6235(m, abr, eG, eH, A6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = abs
	abt = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Fn6160(m, abt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = A6
	kG = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	A7 = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < A7 {
		goto dY
	}
	A8 = A7 + -1
	*(*int32)(unsafe.Add(a, uint32(kG))) = A8
	if A8 != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	kH = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	A9 = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < A9 {
		goto dZ
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(kH))) = Ba
	if Ba != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, kH)
	a = m.M
dZ:
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = kI
	aL = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if aL == kI {
		e = l0
		f = l1
		d = b
		g = kI
		h = cq
		goto a
	}
	abu = m.G26
	if aL == abu {
		goto d0
	}
	abv = m.G14
	if aL == abv {
		goto d0
	}
	abw = m.G5
	if aL != abw {
		goto lm
	}
d0:
	abx = m.G26
	eI = aL
	Bd = base.B2i32(aL != abx)
ln:
	Be = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < Be {
		goto d1
	}
	Bf = Be + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = Bf
	if Bf != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
d1:
	Bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = Bg
	if Bd != 0 {
		goto lo
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = eJ
	Bh = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < Bh {
		Bi = eJ
		goto lp
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = Bh + 1
	abz = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Bi = abz
lp:
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = eK
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = Bi
	abA = m.G1
	abB = *(*int32)(unsafe.Add(a, uint32(abA)+uint32(_consts[67])))
	abC = m.Env.PyObject_VectorcallMethod(m, abB, b+944, int32(-2147483647), eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = abC
	abD = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Fn6160(m, abD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = eK
	Bj = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if Bj != 0 {
		Bu = Bj
		goto d2
	}
	e = l0
	f = l1
	d = b
	g = eK
	h = 639
	goto a
lj:
	abm = m.Env.PyObject_GetAttr(m, eF, A0)
	a = m.M
	kz = abm
	goto lk
ll:
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = kB
	kC = *(*int32)(unsafe.Add(a, uint32(kA)+8))
	A2 = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < A2 {
		goto lq
	}
	*(*int32)(unsafe.Add(a, uint32(kB))) = A2 + 1
lq:
	A3 = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < A3 {
		goto lr
	}
	*(*int32)(unsafe.Add(a, uint32(kC))) = A3 + 1
lr:
	kD = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = kC
	kE = 2
	kF = b + 944
	A4 = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < A4 {
		eG = kF
		eH = kE
		goto aY
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = A5
	if A5 != 0 {
		eG = kF
		eH = kE
		goto aY
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
	eG = kF
	eH = kE
	goto aY
lm:
	Bb = 0
	Bc = m.Env.PyObject_IsTrue(m, aL)
	a = m.M
	if Bc < Bb {
		e = l0
		f = l1
		d = b
		g = Bb
		h = cq
		goto a
	}
	aby = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	eI = aby
	Bd = base.B2i32(Bc == 0)
	goto ln
d2:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = Bu
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = kQ
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = kQ
	abN = m.G1
	abO = *(*int32)(unsafe.Add(a, uint32(abN)+uint32(_consts[68])))
	Bv = Fn6228(m, abO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Bv
	if Bv != 0 {
		goto ls
	}
	e = l0
	f = l1
	d = b
	g = kQ
	h = 643
	goto a
lo:
	Bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Bk
	abE = m.G1
	abF = *(*int32)(unsafe.Add(a, uint32(abE)+uint32(_consts[69])))
	cr = Fn6228(m, abF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = cr
	Bl = 641
	if cr == Bk {
		e = l0
		f = l1
		d = b
		g = Bg
		h = Bl
		goto a
	}
	abG = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	abH = m.G32
	if abG == abH {
		goto lt
	}
	eL = b + 948
	eM = -2147483647
aZ:
	abI = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = abI
	abJ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = abJ
	kO = 0
	abK = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	abL = Fn6235(m, abK, eL, eM, kO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = abL
	abM = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Fn6160(m, abM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Bq = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < Bq {
		goto d3
	}
	Br = Bq + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = Br
	if Br != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
d3:
	Bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = Bs
	Bt = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if Bt == Bs {
		e = l0
		f = l1
		d = b
		g = kO
		h = Bl
		goto a
	}
	Bu = Bt
	goto d2
lt:
	kJ = *(*int32)(unsafe.Add(a, uint32(cr)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	Bm = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < Bm {
		goto lu
	}
	*(*int32)(unsafe.Add(a, uint32(kJ))) = Bm + 1
lu:
	Bn = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < Bn {
		goto lv
	}
	*(*int32)(unsafe.Add(a, uint32(kK))) = Bn + 1
lv:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = kK
	kM = 2
	kN = b + 944
	Bo = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < Bo {
		eL = kN
		eM = kM
		goto aZ
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(kL))) = Bp
	if Bp != 0 {
		eL = kN
		eM = kM
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, kL)
	a = m.M
	eL = kN
	eM = kM
	goto aZ
ls:
	kR = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = kR
	if kR == 0 {
		o = l0
		p = l1
		j = b
		q = 643
		goto c
	}
	kS = 0
	kT = 643
	Bw = m.G1
	abP = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[58])))
	abQ = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[70])))
	abR = m.Env.PyDict_SetItem(m, kR, abP, abQ)
	a = m.M
	if abR < kS {
		e = l0
		f = l1
		d = b
		g = kS
		h = kT
		goto a
	}
	cs = m.G1
	abS = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[71])))
	abT = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[61])))
	abU = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[0])))
	abV = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[72])))
	kU = Fn6233(m, cs+819424, 8, abS, c, abT, abU, abV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = kU
	if kU == 0 {
		e = l0
		f = l1
		d = b
		g = kS
		h = kT
		goto a
	}
	kV = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(kU)+76)) = kV
	Bx = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < Bx {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(kV))) = Bx + 1
	kW = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	By = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < By {
		goto a0
	}
	Bz = By + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = Bz
	if Bz != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, kW)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	kX = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	abW = *(*int32)(unsafe.Add(a, uint32(kX)+4))
	abX = m.G32
	if abW == abX {
		goto lw
	}
	eN = b + 948
	eO = -2147483647
a1:
	abY = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = abY
	abZ = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = abZ
	ab0 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	BE = 0
	ab1 = Fn6235(m, ab0, eN, eO, BE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = ab1
	ab2 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Fn6160(m, ab2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = BE
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	BF = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < BF {
		goto d4
	}
	BG = BF + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = BG
	if BG != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
d4:
	BH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = BH
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	BI = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 1073741823 < BI {
		goto d5
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(k4))) = BJ
	if BJ != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, k4)
	a = m.M
d5:
	BK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = BK
	BL = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if BL == BK {
		e = l0
		f = l1
		d = b
		g = BH
		h = kT
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = BL
	k5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = k5
	k6 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = k6
	eP = 695
	if k6 == k5 {
		e = l0
		f = l1
		d = b
		g = k5
		h = eP
		goto a
	}
	BM = 0
	BN = m.G1
	ab3 = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[73])))
	ab4 = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[74])))
	ab5 = m.Env.PyDict_SetItem(m, k6, ab3, ab4)
	a = m.M
	if ab5 < BM {
		e = l0
		f = l1
		d = b
		g = BM
		h = eP
		goto a
	}
	BO = m.G1
	BP = 0
	ab6 = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	ab7 = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[58])))
	ab8 = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[75])))
	ab9 = m.Env.PyDict_SetItem(m, ab6, ab7, ab8)
	a = m.M
	if ab9 < BP {
		e = l0
		f = l1
		d = b
		g = BP
		h = eP
		goto a
	}
	k7 = 0
	ct = m.G1
	aca = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[76])))
	acb = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[61])))
	acc = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[0])))
	acd = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[77])))
	k8 = Fn6233(m, ct+819440, 8, aca, k7, acb, acc, acd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = k8
	if k8 == k7 {
		e = l0
		f = l1
		d = b
		g = k7
		h = eP
		goto a
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(k8)+76)) = k9
	BQ = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < BQ {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(k9))) = BQ + 1
	la = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	BR = *(*int32)(unsafe.Add(a, uint32(la)))
	if 1073741823 < BR {
		goto a2
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(la))) = BS
	if BS != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, la)
	a = m.M
a2:
	ace = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ace
	cu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = cu
	acf = m.G1
	acg = *(*int32)(unsafe.Add(a, uint32(acf)+uint32(_consts[78])))
	BT = Fn6228(m, acg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = BT
	eQ = 706
	if BT == cu {
		e = l0
		f = l1
		d = b
		g = cu
		h = eQ
		goto a
	}
	ach = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(ach)+uint32(_consts[17])))
	lb = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aci = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	BV = *(*int32)(unsafe.Add(a, uint32(aci)+72))
	if BV == 0 {
		goto lx
	}
	acj = m.T0[BV].(func(*base.Module, int32, int32) int32)(m, lb, BU)
	a = m.M
	lc = acj
ly:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = lc
	if lc == 0 {
		e = l0
		f = l1
		d = b
		g = cu
		h = eQ
		goto a
	}
	ld = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	acl = *(*int32)(unsafe.Add(a, uint32(ld)+4))
	acm = m.G32
	if acl == acm {
		goto lz
	}
	eR = b + 948
	eS = -2147483647
a3:
	acn = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = acn
	aco = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = aco
	acp = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	B0 = 0
	acq = Fn6235(m, acp, eR, eS, B0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = acq
	acr = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Fn6160(m, acr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = B0
	lj = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	B1 = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < B1 {
		goto d6
	}
	B2 = B1 + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = B2
	if B2 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
d6:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	lk = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	B3 = *(*int32)(unsafe.Add(a, uint32(lk)))
	if 1073741823 < B3 {
		goto d7
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(lk))) = B4
	if B4 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, lk)
	a = m.M
d7:
	ll = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = ll
	aM = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if aM == ll {
		e = l0
		f = l1
		d = b
		g = ll
		h = eQ
		goto a
	}
	acs = m.G26
	if aM == acs {
		goto d8
	}
	act = m.G14
	if aM == act {
		goto d8
	}
	acu = m.G5
	if aM != acu {
		goto lA
	}
d8:
	acv = m.G26
	eT = aM
	B7 = base.B2i32(aM != acv)
lB:
	B8 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < B8 {
		goto d9
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = B9
	if B9 != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
d9:
	Ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Ca
	if B7 != 0 {
		goto lC
	}
	acx = m.G1
	acy = *(*int32)(unsafe.Add(a, uint32(acx)+uint32(_consts[36])))
	lm = m.Env.PyObject_GetIter(m, acy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = lm
	if lm != 0 {
		CF = lm
		goto cl
	}
	e = l0
	f = l1
	d = b
	g = Ca
	h = 708
	goto a
lw:
	kY = *(*int32)(unsafe.Add(a, uint32(kX)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = kY
	kZ = *(*int32)(unsafe.Add(a, uint32(kX)+8))
	BA = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < BA {
		goto lD
	}
	*(*int32)(unsafe.Add(a, uint32(kY))) = BA + 1
lD:
	BB = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < BB {
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(kZ))) = BB + 1
lE:
	k0 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = kZ
	k1 = 2
	k2 = b + 944
	BC = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < BC {
		eN = k2
		eO = k1
		goto a1
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = BD
	if BD != 0 {
		eN = k2
		eO = k1
		goto a1
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
	eN = k2
	eO = k1
	goto a1
lx:
	ack = m.Env.PyObject_GetAttr(m, lb, BU)
	a = m.M
	lc = ack
	goto ly
lz:
	le = *(*int32)(unsafe.Add(a, uint32(ld)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(ld)+8))
	BW = *(*int32)(unsafe.Add(a, uint32(le)))
	if 1073741823 < BW {
		goto lF
	}
	*(*int32)(unsafe.Add(a, uint32(le))) = BW + 1
lF:
	BX = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < BX {
		goto lG
	}
	*(*int32)(unsafe.Add(a, uint32(lf))) = BX + 1
lG:
	lg = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = lf
	lh = 2
	li = b + 944
	BY = *(*int32)(unsafe.Add(a, uint32(lg)))
	if 1073741823 < BY {
		eR = li
		eS = lh
		goto a3
	}
	BZ = BY + -1
	*(*int32)(unsafe.Add(a, uint32(lg))) = BZ
	if BZ != 0 {
		eR = li
		eS = lh
		goto a3
	}
	m.Env.X_Py_Dealloc(m, lg)
	a = m.M
	eR = li
	eS = lh
	goto a3
lA:
	B5 = 0
	B6 = m.Env.PyObject_IsTrue(m, aM)
	a = m.M
	if B6 < B5 {
		e = l0
		f = l1
		d = b
		g = B5
		h = eQ
		goto a
	}
	acw = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	eT = acw
	B7 = base.B2i32(B6 == 0)
	goto lB
lC:
	ln = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = ln
	Cb = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < Cb {
		goto lH
	}
	*(*int32)(unsafe.Add(a, uint32(ln))) = Cb + 1
lH:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 0
	lo = *(*int32)(unsafe.Add(a, uint32(c)+32))
	Cc = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < Cc {
		cv = lo
		goto lI
	}
	*(*int32)(unsafe.Add(a, uint32(lo))) = Cc + 1
	acz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cv = acz
lI:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = cv
	acA = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	acB = m.G32
	if acA == acB {
		goto lJ
	}
	eU = b + 948
	eV = -2147483648
a4:
	lu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = lu
	acC = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = acC
	acD = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	acE = Fn6235(m, acD, eU, eV, lu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = acE
	acF = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Fn6160(m, acF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Ch = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < Ch {
		goto ea
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = Ci
	if Ci != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	Cj = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if Cj != 0 {
		goto lK
	}
	o = l0
	p = l1
	j = b
	q = 713
	goto c
lJ:
	lp = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	Cd = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < Cd {
		goto lL
	}
	*(*int32)(unsafe.Add(a, uint32(lp))) = Cd + 1
lL:
	Ce = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < Ce {
		goto lM
	}
	*(*int32)(unsafe.Add(a, uint32(lq))) = Ce + 1
lM:
	lr = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = lq
	ls = 1
	lt = b + 944
	Cf = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < Cf {
		eU = lt
		eV = ls
		goto a4
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(lr))) = Cg
	if Cg != 0 {
		eU = lt
		eV = ls
		goto a4
	}
	m.Env.X_Py_Dealloc(m, lr)
	a = m.M
	eU = lt
	eV = ls
	goto a4
lK:
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = Cj
	acG = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = acG
	lw = 0
	acH = m.G1
	acI = *(*int32)(unsafe.Add(a, uint32(acH)+uint32(_consts[79])))
	acJ = m.Env.PyObject_VectorcallMethod(m, acI, b+944, int32(-2147483646), lw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = acJ
	acK = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	Fn6160(m, acK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Ck = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < Ck {
		goto eb
	}
	Cl = Ck + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = Cl
	if Cl != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
eb:
	Cm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = Cm
	Cn = 712
	Co = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if Co == Cm {
		e = l0
		f = l1
		d = b
		g = lw
		h = Cn
		goto a
	}
	Cp = Fn6701(m, l0, Co, b+1084)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Cq = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < Cq {
		goto ec
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = Cr
	if Cr != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
ec:
	Cs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Cs
	if Cp == 1 {
		goto lN
	}
	if Cp != 0 {
		e = l0
		f = l1
		d = b
		g = Cs
		h = Cn
		goto a
	}
	acL = *(*int32)(unsafe.Add(a, uint32(b)+1084))
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = 0
	eW = acL
	goto ak
lN:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	T = b
	goto g
ht:
	acQ = m.Env.PyObject_GetAttr(m, eX, Cu)
	a = m.M
	eY = acQ
	goto hu
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = eY
	acR = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = acR
	acS = m.G1
	acT = *(*int32)(unsafe.Add(a, uint32(acS)+uint32(_consts[14])))
	Cx = 0
	acU = m.Env.PyObject_VectorcallMethod(m, acT, b+944, int32(-2147483646), Cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = acU
	eZ = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if eZ == Cx {
		goto a5
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < Cy {
		goto a5
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = Cz
	if Cz != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
a5:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	lA = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	CA = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < CA {
		goto ed
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = CB
	if CB != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
ed:
	lB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = lB
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if e0 == lB {
		e = l0
		f = l1
		d = b
		g = lB
		h = Cw
		goto a
	}
	CC = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < CC {
		goto ee
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = CD
	if CD != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
ee:
	CE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = CE
	acV = *(*int32)(unsafe.Add(a, uint32(c)+136))
	lC = Fn6752(m, acV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = lC
	if lC != 0 {
		CF = lC
		goto cl
	}
	e = l0
	f = l1
	d = b
	g = CE
	h = 716
	goto a
hq:
	CI = m.Env.PyErr_Occurred(m)
	a = m.M
	if CI == 0 {
		goto ef
	}
	acY = m.G20
	acZ = *(*int32)(unsafe.Add(a, uint32(acY)))
	ac0 = m.Env.PyErr_GivenExceptionMatches(m, CI, acZ)
	a = m.M
	if ac0 != 0 {
		goto lO
	}
	CJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = CJ
	e = l0
	f = l1
	d = b
	g = CJ
	h = 718
	goto a
ef:
	lF = Fn6258(m, lE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = lF
	if lF != 0 {
		gf = lF
		goto b7
	}
	goto ab
lO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ef
hp:
	ac4 = m.G26
	if bq == ac4 {
		goto eg
	}
	ac5 = m.G14
	if bq == ac5 {
		goto eg
	}
	ac6 = m.G5
	if bq != ac6 {
		goto lP
	}
eg:
	ac7 = m.G26
	CN = base.B2i32(bq == ac7)
lQ:
	if CN == 0 {
		goto lR
	}
	ac8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(ac8)+20))
	if e1 != 0 {
		goto lS
	}
	CO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+608)) = CO + 11148
	ac9 = m.G17
	ada = *(*int32)(unsafe.Add(a, uint32(ac9)))
	adb = m.Env.PyErr_Format(m, ada, CO+68169, b+608)
	a = m.M
	e = l0
	f = l1
	d = b
	g = 0
	h = 732
	goto a
lP:
	CL = 0
	CM = m.Env.PyObject_IsTrue(m, bq)
	a = m.M
	if CL <= CM {
		CN = CM
		goto lQ
	}
	e = l0
	f = l1
	d = b
	g = CL
	h = 730
	goto a
lR:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = cD
	aft = m.G1
	afu = *(*int32)(unsafe.Add(a, uint32(aft)+uint32(_consts[66])))
	EC = Fn6228(m, afu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = EC
	as = 766
	if EC == cD {
		e = l0
		f = l1
		d = b
		g = cD
		h = as
		goto a
	}
	afv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ff = *(*int32)(unsafe.Add(a, uint32(afv)+20))
	if ff != 0 {
		goto lT
	}
	ED = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ED + 11148
	afw = m.G17
	afx = *(*int32)(unsafe.Add(a, uint32(afw)))
	afy = m.Env.PyErr_Format(m, afx, ED+68169, b+128)
	a = m.M
	e = l0
	f = l1
	d = b
	g = cD
	h = as
	goto a
lS:
	adc = m.G1
	CP = *(*int32)(unsafe.Add(a, uint32(adc)+uint32(_consts[23])))
	add = *(*int32)(unsafe.Add(a, uint32(e1)+4))
	CQ = *(*int32)(unsafe.Add(a, uint32(add)+72))
	if CQ == 0 {
		goto lU
	}
	ade = m.T0[CQ].(func(*base.Module, int32, int32) int32)(m, e1, CP)
	a = m.M
	lG = ade
lV:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = lG
	br = 0
	aN = 732
	if lG == br {
		e = l0
		f = l1
		d = b
		g = br
		h = aN
		goto a
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if e2 != 0 {
		goto lW
	}
	CR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+624)) = CR + 11158
	adg = m.G43
	adh = *(*int32)(unsafe.Add(a, uint32(adg)))
	adi = m.Env.PyErr_Format(m, adh, CR+10711, b+624)
	a = m.M
	e = l0
	f = l1
	d = b
	g = br
	h = aN
	goto a
lU:
	adf = m.Env.PyObject_GetAttr(m, e1, CP)
	a = m.M
	lG = adf
	goto lV
lW:
	adj = m.G1
	CS = *(*int32)(unsafe.Add(a, uint32(adj)+uint32(_consts[10])))
	adk = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	CT = *(*int32)(unsafe.Add(a, uint32(adk)+72))
	if CT == 0 {
		goto lX
	}
	adl = m.T0[CT].(func(*base.Module, int32, int32) int32)(m, e2, CS)
	a = m.M
	ac = adl
lY:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = ac
	if ac == 0 {
		e = l0
		f = l1
		d = b
		g = br
		h = aN
		goto a
	}
	adn = m.G5
	if ac != adn {
		goto lZ
	}
	ado = m.G1
	adp = m.G16
	adq = *(*int32)(unsafe.Add(a, uint32(adp)))
	m.Env.PyErr_SetString(m, adq, ado+67885)
	a = m.M
	e = l0
	f = l1
	d = b
	g = br
	h = aN
	goto a
lX:
	adm = m.Env.PyObject_GetAttr(m, e2, CS)
	a = m.M
	ac = adm
	goto lY
lZ:
	adr = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	ads = m.G9
	if adr != ads {
		goto l0
	}
	adt = *(*int32)(unsafe.Add(a, uint32(ac)))
	if adt != 1 {
		goto l1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = ac
r:
	lJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = lJ
	adv = m.G1
	adw = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	adx = *(*int32)(unsafe.Add(a, uint32(adv)+uint32(_consts[36])))
	ady = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	C0 = Fn6295(m, adw, adx, ady)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = C0
	if C0 == lJ {
		e = l0
		f = l1
		d = b
		g = lJ
		h = aN
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	C1 = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < C1 {
		goto eh
	}
	C2 = C1 + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = C2
	if C2 != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
eh:
	C3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = C3
	lL = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	C4 = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < C4 {
		goto ei
	}
	C5 = C4 + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = C5
	if C5 != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
ei:
	adz = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = adz
	lM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = lM
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = lM
	lN = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = lN
	e4 = 734
	if lN == lM {
		e = l0
		f = l1
		d = b
		g = C3
		h = e4
		goto a
	}
	C6 = 0
	C7 = m.G1
	adA = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[63])))
	adB = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[57])))
	adC = m.Env.PyDict_SetItem(m, lN, adA, adB)
	a = m.M
	if adC < C6 {
		e = l0
		f = l1
		d = b
		g = C6
		h = e4
		goto a
	}
	C8 = m.G1
	C9 = 0
	adD = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	adE = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[58])))
	adF = *(*int32)(unsafe.Add(a, uint32(C8)+uint32(_consts[59])))
	adG = m.Env.PyDict_SetItem(m, adD, adE, adF)
	a = m.M
	if adG < C9 {
		e = l0
		f = l1
		d = b
		g = C9
		h = e4
		goto a
	}
	lO = 0
	cx = m.G1
	adH = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[80])))
	adI = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[61])))
	adJ = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[0])))
	adK = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[81])))
	lP = Fn6233(m, cx+819456, lO, adH, c, adI, adJ, adK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = lP
	if lP == lO {
		e = l0
		f = l1
		d = b
		g = lO
		h = e4
		goto a
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(lP)+76)) = lQ
	Da = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < Da {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(lQ))) = Da + 1
	lR = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	Db = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < Db {
		goto a6
	}
	Dc = Db + -1
	*(*int32)(unsafe.Add(a, uint32(lR))) = Dc
	if Dc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, lR)
	a = m.M
a6:
	adL = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = adL
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = cy
	adM = m.G1
	adN = *(*int32)(unsafe.Add(a, uint32(adM)+uint32(_consts[66])))
	Dd = Fn6228(m, adN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Dd
	De = 737
	if Dd == cy {
		e = l0
		f = l1
		d = b
		g = cy
		h = De
		goto a
	}
	adO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(adO)+20))
	if e5 != 0 {
		goto l2
	}
	Df = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+640)) = Df + 11148
	adP = m.G17
	adQ = *(*int32)(unsafe.Add(a, uint32(adP)))
	adR = m.Env.PyErr_Format(m, adQ, Df+68169, b+640)
	a = m.M
	e = l0
	f = l1
	d = b
	g = cy
	h = De
	goto a
l0:
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = ac
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = e3
	adu = m.G9
	CX = Fn6235(m, adu, b+948, -2147483647, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = CX
	if CX == e3 {
		e = l0
		f = l1
		d = b
		g = e3
		h = aN
		goto a
	}
	lI = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	CY = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < CY {
		goto r
	}
	CZ = CY + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = CZ
	if CZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
	goto r
l1:
	CU = m.Env.PyDict_Copy(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = CU
	if CU == 0 {
		e = l0
		f = l1
		d = b
		g = br
		h = aN
		goto a
	}
	lH = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	CV = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < CV {
		goto r
	}
	CW = CV + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = CW
	if CW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
	goto r
l2:
	adS = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(adS)+uint32(_consts[23])))
	adT = *(*int32)(unsafe.Add(a, uint32(e5)+4))
	Dh = *(*int32)(unsafe.Add(a, uint32(adT)+72))
	if Dh == 0 {
		goto l3
	}
	adU = m.T0[Dh].(func(*base.Module, int32, int32) int32)(m, e5, Dg)
	a = m.M
	lS = adU
l4:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = lS
	if lS != 0 {
		goto l5
	}
	o = l0
	p = l1
	j = b
	q = 737
	goto c
l3:
	adV = m.Env.PyObject_GetAttr(m, e5, Dg)
	a = m.M
	lS = adV
	goto l4
l5:
	lT = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	adW = *(*int32)(unsafe.Add(a, uint32(lT)+4))
	adX = m.G32
	if adW == adX {
		goto l6
	}
	e6 = b + 948
	e7 = -2147483647
a7:
	adY = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = adY
	adZ = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = adZ
	ad0 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Dm = 0
	ad1 = Fn6235(m, ad0, e6, e7, Dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = ad1
	ad2 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	Fn6160(m, ad2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = Dm
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Dn = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < Dn {
		goto ej
	}
	Do = Dn + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = Do
	if Do != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Dp = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < Dp {
		goto ek
	}
	Dq = Dp + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = Dq
	if Dq != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
ek:
	l4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = l4
	Dr = 737
	aO = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if aO == l4 {
		e = l0
		f = l1
		d = b
		g = l4
		h = Dr
		goto a
	}
	ad3 = m.G26
	if aO == ad3 {
		goto el
	}
	ad4 = m.G14
	if aO == ad4 {
		goto el
	}
	ad5 = m.G5
	if aO != ad5 {
		goto l7
	}
el:
	ad6 = m.G26
	e8 = aO
	Du = base.B2i32(aO != ad6)
l8:
	Dv = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < Dv {
		goto em
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = Dw
	if Dw != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
em:
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = l5
	bs = m.Env.PyDict_New(m)
	a = m.M
	if Du != 0 {
		goto l9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = bs
	l6 = 739
	if bs == 0 {
		e = l0
		f = l1
		d = b
		g = l5
		h = l6
		goto a
	}
	l7 = 0
	Dx = m.G1
	ad8 = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[58])))
	ad9 = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[75])))
	aea = m.Env.PyDict_SetItem(m, bs, ad8, ad9)
	a = m.M
	if aea < l7 {
		e = l0
		f = l1
		d = b
		g = l7
		h = l6
		goto a
	}
	cz = m.G1
	aeb = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[82])))
	aec = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[61])))
	aed = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[0])))
	aee = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[83])))
	l8 = Fn6233(m, cz+819472, 8, aeb, c, aec, aed, aee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = l8
	if l8 == 0 {
		e = l0
		f = l1
		d = b
		g = l7
		h = l6
		goto a
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(l8)+76)) = l9
	Dy = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < Dy {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = Dy + 1
	ma = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Dz = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < Dz {
		goto a8
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(ma))) = DA
	if DA != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
a8:
	DB = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = DB
	mb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = mb
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = mb
	mc = Fn6753(m, DB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = mc
	if mc != 0 {
		goto ma
	}
	e = l0
	f = l1
	d = b
	g = mb
	h = 747
	goto a
l6:
	lU = *(*int32)(unsafe.Add(a, uint32(lT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(lT)+8))
	Di = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < Di {
		goto mb
	}
	*(*int32)(unsafe.Add(a, uint32(lU))) = Di + 1
mb:
	Dj = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < Dj {
		goto mc
	}
	*(*int32)(unsafe.Add(a, uint32(lV))) = Dj + 1
mc:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = lV
	lX = 2
	lY = b + 944
	Dk = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < Dk {
		e6 = lY
		e7 = lX
		goto a7
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = Dl
	if Dl != 0 {
		e6 = lY
		e7 = lX
		goto a7
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
	e6 = lY
	e7 = lX
	goto a7
l7:
	Ds = 0
	Dt = m.Env.PyObject_IsTrue(m, aO)
	a = m.M
	if Dt < Ds {
		e = l0
		f = l1
		d = b
		g = Ds
		h = Dr
		goto a
	}
	ad7 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	e8 = ad7
	Du = base.B2i32(Dt == 0)
	goto l8
en:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	aem = m.G1
	aen = *(*int32)(unsafe.Add(a, uint32(aem)+uint32(_consts[8])))
	cB = Fn6228(m, aen)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = cB
	if cB != 0 {
		goto md
	}
	o = l0
	p = l1
	j = b
	q = 757
	goto c
l9:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = bs
	md = 751
	if bs == 0 {
		e = l0
		f = l1
		d = b
		g = l5
		h = md
		goto a
	}
	DC = 0
	DD = m.G1
	aef = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[58])))
	aeg = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[84])))
	aeh = m.Env.PyDict_SetItem(m, bs, aef, aeg)
	a = m.M
	if aeh < DC {
		e = l0
		f = l1
		d = b
		g = DC
		h = md
		goto a
	}
	me = 0
	cA = m.G1
	aei = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[85])))
	aej = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[61])))
	aek = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[0])))
	ael = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[86])))
	mf = Fn6233(m, cA+819488, me, aei, c, aej, aek, ael)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = mf
	if mf == me {
		e = l0
		f = l1
		d = b
		g = me
		h = md
		goto a
	}
	mg = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(mf)+76)) = mg
	DE = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < DE {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(mg))) = DE + 1
	mh = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	DF = *(*int32)(unsafe.Add(a, uint32(mh)))
	if 1073741823 < DF {
		goto a9
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(mh))) = DG
	if DG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, mh)
	a = m.M
a9:
	DH = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = DH
	mi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = mi
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = mi
	mj = Fn6754(m, DH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = mj
	if mj != 0 {
		goto me
	}
	e = l0
	f = l1
	d = b
	g = mi
	h = 755
	goto a
ma:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = mc
	goto en
me:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = mj
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	goto en
md:
	aeo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aep = *(*int32)(unsafe.Add(a, uint32(aeo)+84))
	if aep == 0 {
		DI = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+656)) = DI + 74188
		aeq = m.G17
		aer = *(*int32)(unsafe.Add(a, uint32(aeq)))
		aes = m.Env.PyErr_Format(m, aer, DI+68169, b+656)
		a = m.M
		goto b8
	}
	aet = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if aet == 0 {
		DJ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+672)) = DJ + 11158
		aeu = m.G43
		aev = *(*int32)(unsafe.Add(a, uint32(aeu)))
		aew = m.Env.PyErr_Format(m, aev, DJ+10711, b+672)
		a = m.M
		goto b8
	}
	aex = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	aey = m.G32
	if aex == aey {
		goto mf
	}
	e9 = b + 948
	fa = -2147483648
ba:
	aez = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = aez
	aeA = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = aeA
	aeB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aeC = *(*int32)(unsafe.Add(a, uint32(aeB)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = aeC
	aeD = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aeD)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = cC
	if cC == 0 {
		goto mg
	}
	DO = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < DO {
		DP = cC
		goto mh
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = DO + 1
	aeE = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	DP = aeE
mh:
	aeF = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	aeG = m.Env.PyObject_Vectorcall(m, aeF, e9, fa, DP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = aeG
	aeH = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Fn6160(m, aeH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	mp = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	DQ = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < DQ {
		goto eo
	}
	DR = DQ + -1
	*(*int32)(unsafe.Add(a, uint32(mp))) = DR
	if DR != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, mp)
	a = m.M
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	mq = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	DS = *(*int32)(unsafe.Add(a, uint32(mq)))
	if 1073741823 < DS {
		goto ep
	}
	DT = DS + -1
	*(*int32)(unsafe.Add(a, uint32(mq))) = DT
	if DT != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, mq)
	a = m.M
ep:
	mr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = mr
	DU = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if DU != 0 {
		goto mi
	}
mg:
	e = l0
	f = l1
	d = b
	g = 0
	h = 757
	goto a
mf:
	mk = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	DK = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < DK {
		goto mj
	}
	*(*int32)(unsafe.Add(a, uint32(mk))) = DK + 1
mj:
	DL = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < DL {
		goto mk
	}
	*(*int32)(unsafe.Add(a, uint32(ml))) = DL + 1
mk:
	mm = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = ml
	mn = 1
	mo = b + 944
	DM = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < DM {
		e9 = mo
		fa = mn
		goto ba
	}
	DN = DM + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = DN
	if DN != 0 {
		e9 = mo
		fa = mn
		goto ba
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
	e9 = mo
	fa = mn
	goto ba
mi:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = DU
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = ms
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = ms
	aeI = m.G1
	aeJ = *(*int32)(unsafe.Add(a, uint32(aeI)+uint32(_consts[88])))
	DV = Fn6228(m, aeJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = DV
	DW = 760
	if DV == ms {
		e = l0
		f = l1
		d = b
		g = mr
		h = DW
		goto a
	}
	mt = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = mt
	if mt == 0 {
		e = l0
		f = l1
		d = b
		g = mr
		h = 762
		goto a
	}
	DX = 0
	DY = m.G1
	aeK = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[89])))
	aeL = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[90])))
	aeM = m.Env.PyDict_SetItem(m, mt, aeK, aeL)
	a = m.M
	if !(DX <= aeM) {
		e = l0
		f = l1
		d = b
		g = DX
		h = 762
		goto a
	}
	DZ = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = DZ
	mu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = mu
	D0 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aeN = m.G5
	if D0 == aeN {
		aeO = m.G1
		aeP = m.G16
		aeQ = *(*int32)(unsafe.Add(a, uint32(aeP)))
		m.Env.PyErr_SetString(m, aeQ, aeO+67885)
		a = m.M
		e = l0
		f = l1
		d = b
		g = mu
		h = 763
		goto a
	}
	aeR = Fn6755(m, DZ, D0)
	a = m.M
	if !(0 <= aeR) {
		e = l0
		f = l1
		d = b
		g = mu
		h = 763
		goto a
	}
	mv = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	aeS = *(*int32)(unsafe.Add(a, uint32(mv)+4))
	aeT = m.G32
	if aeS == aeT {
		goto ml
	}
	fb = b + 948
	fc = -2147483647
bb:
	aeU = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = aeU
	aeV = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = aeV
	aeW = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	aeX = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	aeY = Fn6235(m, aeW, fb, fc, aeX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = aeY
	aeZ = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Fn6160(m, aeZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	mB = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	D5 = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < D5 {
		goto eq
	}
	D6 = D5 + -1
	*(*int32)(unsafe.Add(a, uint32(mB))) = D6
	if D6 != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, mB)
	a = m.M
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	mC = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	D7 = *(*int32)(unsafe.Add(a, uint32(mC)))
	if 1073741823 < D7 {
		goto er
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(mC))) = D8
	if D8 != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, mC)
	a = m.M
er:
	mD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = mD
	D9 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if D9 == mD {
		e = l0
		f = l1
		d = b
		g = mD
		h = DW
		goto a
	}
	mE = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = D9
	Ea = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < Ea {
		goto es
	}
	Eb = Ea + -1
	*(*int32)(unsafe.Add(a, uint32(mE))) = Eb
	if Eb != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, mE)
	a = m.M
es:
	Ec = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = Ec
	ae0 = m.G1
	Ed = *(*int32)(unsafe.Add(a, uint32(ae0)+uint32(_consts[12])))
	mF = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ae1 = *(*int32)(unsafe.Add(a, uint32(mF)+4))
	Ee = *(*int32)(unsafe.Add(a, uint32(ae1)+72))
	if Ee == Ec {
		goto mm
	}
	ae2 = m.T0[Ee].(func(*base.Module, int32, int32) int32)(m, mF, Ed)
	a = m.M
	bt = ae2
mn:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = bt
	if bt == 0 {
		goto b9
	}
	ae4 = m.G1
	Ef = *(*int32)(unsafe.Add(a, uint32(ae4)+uint32(_consts[91])))
	ae5 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	Eg = *(*int32)(unsafe.Add(a, uint32(ae5)+72))
	if Eg == 0 {
		goto mo
	}
	ae6 = m.T0[Eg].(func(*base.Module, int32, int32) int32)(m, bt, Ef)
	a = m.M
	mG = ae6
mp:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = mG
	if mG != 0 {
		goto mq
	}
	o = l0
	p = l1
	j = b
	q = 765
	goto c
ml:
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(mv)+8))
	D1 = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < D1 {
		goto mr
	}
	*(*int32)(unsafe.Add(a, uint32(mw))) = D1 + 1
mr:
	D2 = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < D2 {
		goto ms
	}
	*(*int32)(unsafe.Add(a, uint32(mx))) = D2 + 1
ms:
	my = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = mx
	mz = 2
	mA = b + 944
	D3 = *(*int32)(unsafe.Add(a, uint32(my)))
	if 1073741823 < D3 {
		fb = mA
		fc = mz
		goto bb
	}
	D4 = D3 + -1
	*(*int32)(unsafe.Add(a, uint32(my))) = D4
	if D4 != 0 {
		fb = mA
		fc = mz
		goto bb
	}
	m.Env.X_Py_Dealloc(m, my)
	a = m.M
	fb = mA
	fc = mz
	goto bb
mm:
	ae3 = m.Env.PyObject_GetAttr(m, mF, Ed)
	a = m.M
	bt = ae3
	goto mn
mo:
	ae7 = m.Env.PyObject_GetAttr(m, bt, Ef)
	a = m.M
	mG = ae7
	goto mp
mq:
	mH = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Eh = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < Eh {
		goto et
	}
	Ei = Eh + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = Ei
	if Ei != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
et:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	mI = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = mI
	Ej = *(*int32)(unsafe.Add(a, uint32(mI)))
	if 1073741823 < Ej {
		goto mt
	}
	*(*int32)(unsafe.Add(a, uint32(mI))) = Ej + 1
mt:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if fd == 0 {
		Ek = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+688)) = Ek + 11158
		ae8 = m.G43
		ae9 = *(*int32)(unsafe.Add(a, uint32(ae8)))
		afa = m.Env.PyErr_Format(m, ae9, Ek+10711, b+688)
		a = m.M
		goto b9
	}
	afb = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(afb)+uint32(_consts[92])))
	afc = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	Em = *(*int32)(unsafe.Add(a, uint32(afc)+72))
	if Em == 0 {
		goto mu
	}
	afd = m.T0[Em].(func(*base.Module, int32, int32) int32)(m, fd, El)
	a = m.M
	bu = afd
mv:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = bu
	mJ = 0
	mK = 765
	if bu == mJ {
		e = l0
		f = l1
		d = b
		g = mJ
		h = mK
		goto a
	}
	aff = m.G1
	En = *(*int32)(unsafe.Add(a, uint32(aff)+uint32(_consts[12])))
	afg = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	Eo = *(*int32)(unsafe.Add(a, uint32(afg)+72))
	if Eo == 0 {
		goto mw
	}
	afh = m.T0[Eo].(func(*base.Module, int32, int32) int32)(m, bu, En)
	a = m.M
	mL = afh
mx:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = mL
	if mL == 0 {
		e = l0
		f = l1
		d = b
		g = mJ
		h = mK
		goto a
	}
	mM = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Ep = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < Ep {
		goto eu
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = Eq
	if Eq != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, mM)
	a = m.M
eu:
	Er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Er
	afj = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(afj)+uint32(_consts[91])))
	mN = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	afk = *(*int32)(unsafe.Add(a, uint32(mN)+4))
	Et = *(*int32)(unsafe.Add(a, uint32(afk)+72))
	if Et == Er {
		goto my
	}
	afl = m.T0[Et].(func(*base.Module, int32, int32) int32)(m, mN, Es)
	a = m.M
	mO = afl
mz:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = mO
	if mO != 0 {
		goto mA
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = mK
	goto a
mu:
	afe = m.Env.PyObject_GetAttr(m, fd, El)
	a = m.M
	bu = afe
	goto mv
mw:
	afi = m.Env.PyObject_GetAttr(m, bu, En)
	a = m.M
	mL = afi
	goto mx
my:
	afm = m.Env.PyObject_GetAttr(m, mN, Es)
	a = m.M
	mO = afm
	goto mz
mA:
	mP = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Eu = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < Eu {
		goto ev
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(mP))) = Ev
	if Ev != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, mP)
	a = m.M
ev:
	mQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = mQ
	afn = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = afn
	afo = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = afo
	afp = m.G1
	afq = *(*int32)(unsafe.Add(a, uint32(afp)+uint32(_consts[93])))
	afr = m.Env.PyObject_VectorcallMethod(m, afq, b+944, int32(-2147483646), mQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = afr
	afs = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	Fn6160(m, afs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Ew = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < Ew {
		goto ew
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(mR))) = Ex
	if Ex != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, mR)
	a = m.M
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	mS = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Ey = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < Ey {
		goto ex
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(mS))) = Ez
	if Ez != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	fe = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if fe == 0 {
		o = l0
		p = l1
		j = b
		q = 765
		goto c
	}
	EA = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < EA {
		goto ey
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = EB
	if EB != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	r = l0
	u = l1
	i = b
	goto f
lT:
	afz = m.G1
	EE = *(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[23])))
	afA = *(*int32)(unsafe.Add(a, uint32(ff)+4))
	EF = *(*int32)(unsafe.Add(a, uint32(afA)+72))
	if EF == 0 {
		goto mB
	}
	afB = m.T0[EF].(func(*base.Module, int32, int32) int32)(m, ff, EE)
	a = m.M
	mT = afB
mC:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = mT
	if mT == 0 {
		e = l0
		f = l1
		d = b
		g = cD
		h = as
		goto a
	}
	mU = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	afD = *(*int32)(unsafe.Add(a, uint32(mU)+4))
	afE = m.G32
	if afD == afE {
		goto mD
	}
	fg = b + 948
	fh = -2147483647
bc:
	afF = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = afF
	afG = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = afG
	afH = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	EK = 0
	afI = Fn6235(m, afH, fg, fh, EK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = afI
	afJ = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Fn6160(m, afJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = EK
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	EL = *(*int32)(unsafe.Add(a, uint32(m0)))
	if 1073741823 < EL {
		goto ez
	}
	EM = EL + -1
	*(*int32)(unsafe.Add(a, uint32(m0))) = EM
	if EM != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, m0)
	a = m.M
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	EN = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < EN {
		goto eA
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = EO
	if EO != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
eA:
	m2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = m2
	aP = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if aP == m2 {
		e = l0
		f = l1
		d = b
		g = m2
		h = as
		goto a
	}
	afK = m.G26
	if aP == afK {
		goto eB
	}
	afL = m.G14
	if aP == afL {
		goto eB
	}
	afM = m.G5
	if aP != afM {
		goto mE
	}
eB:
	afN = m.G26
	fi = aP
	ER = base.B2i32(aP != afN)
mF:
	ES = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < ES {
		goto eC
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = ET
	if ET != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
eC:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = fj
	if ER == fj {
		goto eD
	}
	EU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = EU
	afP = m.G1
	afQ = *(*int32)(unsafe.Add(a, uint32(afP)+uint32(_consts[94])))
	EV = Fn6228(m, afQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = EV
	if EV == EU {
		e = l0
		f = l1
		d = b
		g = fj
		h = as
		goto a
	}
	afR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fk = *(*int32)(unsafe.Add(a, uint32(afR)+20))
	if fk != 0 {
		goto mG
	}
	EW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = EW + 11148
	afS = m.G17
	afT = *(*int32)(unsafe.Add(a, uint32(afS)))
	afU = m.Env.PyErr_Format(m, afT, EW+68169, b+144)
	a = m.M
	e = l0
	f = l1
	d = b
	g = fj
	h = 767
	goto a
mB:
	afC = m.Env.PyObject_GetAttr(m, ff, EE)
	a = m.M
	mT = afC
	goto mC
mD:
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(mU)+8))
	EG = *(*int32)(unsafe.Add(a, uint32(mV)))
	if 1073741823 < EG {
		goto mH
	}
	*(*int32)(unsafe.Add(a, uint32(mV))) = EG + 1
mH:
	EH = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < EH {
		goto mI
	}
	*(*int32)(unsafe.Add(a, uint32(mW))) = EH + 1
mI:
	mX = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = mW
	mY = 2
	mZ = b + 944
	EI = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < EI {
		fg = mZ
		fh = mY
		goto bc
	}
	EJ = EI + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = EJ
	if EJ != 0 {
		fg = mZ
		fh = mY
		goto bc
	}
	m.Env.X_Py_Dealloc(m, mX)
	a = m.M
	fg = mZ
	fh = mY
	goto bc
mE:
	EP = 0
	EQ = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	if EQ < EP {
		e = l0
		f = l1
		d = b
		g = EP
		h = as
		goto a
	}
	afO = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	fi = afO
	ER = base.B2i32(EQ == 0)
	goto mF
mJ:
	aim = m.G1
	ain = *(*int32)(unsafe.Add(a, uint32(aim)+uint32(_consts[95])))
	GP = Fn6228(m, ain)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = GP
	fB = 789
	if GP == 0 {
		e = l0
		f = l1
		d = b
		g = aR
		h = fB
		goto a
	}
	aio = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aip = *(*int32)(unsafe.Add(a, uint32(aio)+20))
	if aip != 0 {
		goto mK
	}
	GQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = GQ + 11148
	aiq = m.G17
	air = *(*int32)(unsafe.Add(a, uint32(aiq)))
	ais = m.Env.PyErr_Format(m, air, GQ+68169, b+160)
	a = m.M
	e = l0
	f = l1
	d = b
	g = aR
	h = 790
	goto a
eD:
	agb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fo = *(*int32)(unsafe.Add(a, uint32(agb)+20))
	if fo != 0 {
		goto mL
	}
	Fd = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = Fd + 11148
	agc = m.G17
	agd = *(*int32)(unsafe.Add(a, uint32(agc)))
	age = m.Env.PyErr_Format(m, agd, Fd+68169, b+496)
	a = m.M
	e = l0
	f = l1
	d = b
	g = 0
	h = 770
	goto a
mG:
	afV = m.G1
	EX = *(*int32)(unsafe.Add(a, uint32(afV)+uint32(_consts[23])))
	afW = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	EY = *(*int32)(unsafe.Add(a, uint32(afW)+72))
	if EY == 0 {
		goto mM
	}
	afX = m.T0[EY].(func(*base.Module, int32, int32) int32)(m, fk, EX)
	a = m.M
	m3 = afX
mN:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = m3
	if m3 != 0 {
		goto mO
	}
	o = l0
	p = l1
	j = b
	q = 767
	goto c
mM:
	afY = m.Env.PyObject_GetAttr(m, fk, EX)
	a = m.M
	m3 = afY
	goto mN
mO:
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	afZ = *(*int32)(unsafe.Add(a, uint32(m4)+4))
	af0 = m.G32
	if afZ == af0 {
		goto mP
	}
	fl = b + 948
	fm = -2147483647
bd:
	af1 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = af1
	af2 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = af2
	af3 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	E3 = 0
	af4 = Fn6235(m, af3, fl, fm, E3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = af4
	af5 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Fn6160(m, af5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = E3
	na = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	E4 = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < E4 {
		goto eE
	}
	E5 = E4 + -1
	*(*int32)(unsafe.Add(a, uint32(na))) = E5
	if E5 != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, na)
	a = m.M
eE:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	nb = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	E6 = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < E6 {
		goto eF
	}
	E7 = E6 + -1
	*(*int32)(unsafe.Add(a, uint32(nb))) = E7
	if E7 != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, nb)
	a = m.M
eF:
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = nc
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if aQ == nc {
		e = l0
		f = l1
		d = b
		g = nc
		h = as
		goto a
	}
	af6 = m.G26
	if aQ == af6 {
		goto eG
	}
	af7 = m.G14
	if aQ == af7 {
		goto eG
	}
	af8 = m.G5
	if aQ != af8 {
		goto mQ
	}
eG:
	af9 = m.G26
	fn = aQ
	Fa = base.B2i32(aQ != af9)
mR:
	Fb = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < Fb {
		goto eH
	}
	Fc = Fb + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = Fc
	if Fc != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
eH:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = aR
	if Fa != 0 {
		goto mJ
	}
	goto eD
mP:
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(m4)+8))
	EZ = *(*int32)(unsafe.Add(a, uint32(m5)))
	if 1073741823 < EZ {
		goto mS
	}
	*(*int32)(unsafe.Add(a, uint32(m5))) = EZ + 1
mS:
	E0 = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < E0 {
		goto mT
	}
	*(*int32)(unsafe.Add(a, uint32(m6))) = E0 + 1
mT:
	m7 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = m6
	m8 = 2
	m9 = b + 944
	E1 = *(*int32)(unsafe.Add(a, uint32(m7)))
	if 1073741823 < E1 {
		fl = m9
		fm = m8
		goto bd
	}
	E2 = E1 + -1
	*(*int32)(unsafe.Add(a, uint32(m7))) = E2
	if E2 != 0 {
		fl = m9
		fm = m8
		goto bd
	}
	m.Env.X_Py_Dealloc(m, m7)
	a = m.M
	fl = m9
	fm = m8
	goto bd
mQ:
	E8 = 0
	E9 = m.Env.PyObject_IsTrue(m, aQ)
	a = m.M
	if E9 < E8 {
		e = l0
		f = l1
		d = b
		g = E8
		h = as
		goto a
	}
	aga = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	fn = aga
	Fa = base.B2i32(E9 == 0)
	goto mR
mL:
	agf = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(agf)+uint32(_consts[23])))
	agg = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	Ff = *(*int32)(unsafe.Add(a, uint32(agg)+72))
	if Ff == 0 {
		goto mU
	}
	agh = m.T0[Ff].(func(*base.Module, int32, int32) int32)(m, fo, Fe)
	a = m.M
	nd = agh
mV:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = nd
	cE = 0
	Fg = 770
	if nd == cE {
		e = l0
		f = l1
		d = b
		g = cE
		h = Fg
		goto a
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if fp != 0 {
		goto mW
	}
	Fh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = Fh + 11158
	agj = m.G43
	agk = *(*int32)(unsafe.Add(a, uint32(agj)))
	agl = m.Env.PyErr_Format(m, agk, Fh+10711, b+512)
	a = m.M
	e = l0
	f = l1
	d = b
	g = cE
	h = Fg
	goto a
mU:
	agi = m.Env.PyObject_GetAttr(m, fo, Fe)
	a = m.M
	nd = agi
	goto mV
mW:
	agm = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(agm)+uint32(_consts[10])))
	agn = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	Fj = *(*int32)(unsafe.Add(a, uint32(agn)+72))
	if Fj == 0 {
		goto mX
	}
	ago = m.T0[Fj].(func(*base.Module, int32, int32) int32)(m, fp, Fi)
	a = m.M
	ad = ago
mY:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = ad
	Fk = 770
	if ad == 0 {
		o = l0
		p = l1
		j = b
		q = Fk
		goto c
	}
	agq = m.G5
	if ad != agq {
		goto mZ
	}
	agr = m.G1
	ags = m.G16
	agt = *(*int32)(unsafe.Add(a, uint32(ags)))
	m.Env.PyErr_SetString(m, agt, agr+67885)
	a = m.M
	e = l0
	f = l1
	d = b
	g = cE
	h = 770
	goto a
mX:
	agp = m.Env.PyObject_GetAttr(m, fp, Fi)
	a = m.M
	ad = agp
	goto mY
mZ:
	agu = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	agv = m.G9
	if agu != agv {
		goto m0
	}
	agw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if agw != 1 {
		goto m1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = ad
s:
	Fr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = Fr
	agy = m.G1
	agz = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	agA = *(*int32)(unsafe.Add(a, uint32(agy)+uint32(_consts[36])))
	agB = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	Fs = Fn6295(m, agz, agA, agB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = Fs
	if Fs == Fr {
		o = l0
		p = l1
		j = b
		q = Fk
		goto c
	}
	nh = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Ft = *(*int32)(unsafe.Add(a, uint32(nh)))
	if 1073741823 < Ft {
		goto eI
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(nh))) = Fu
	if Fu != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, nh)
	a = m.M
eI:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = fq
	ni = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	Fv = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < Fv {
		goto eJ
	}
	Fw = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(ni))) = Fw
	if Fw != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, ni)
	a = m.M
eJ:
	agC = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = agC
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = nj
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = nj
	agD = m.G1
	agE = *(*int32)(unsafe.Add(a, uint32(agD)+uint32(_consts[66])))
	Fx = Fn6228(m, agE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = Fx
	nk = 771
	if Fx == nj {
		e = l0
		f = l1
		d = b
		g = fq
		h = nk
		goto a
	}
	agF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(agF)+20))
	if fr != 0 {
		goto m2
	}
	Fy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = Fy + 11148
	agG = m.G17
	agH = *(*int32)(unsafe.Add(a, uint32(agG)))
	agI = m.Env.PyErr_Format(m, agH, Fy+68169, b+528)
	a = m.M
	e = l0
	f = l1
	d = b
	g = fq
	h = nk
	goto a
m0:
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = ad
	nf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = nf
	agx = m.G9
	Fo = Fn6235(m, agx, b+948, -2147483647, nf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = Fo
	if Fo != 0 {
		goto m3
	}
	e = l0
	f = l1
	d = b
	g = nf
	h = 770
	goto a
m1:
	Fl = m.Env.PyDict_Copy(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = Fl
	if Fl == 0 {
		e = l0
		f = l1
		d = b
		g = cE
		h = 770
		goto a
	}
	ne = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Fm = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < Fm {
		goto s
	}
	Fn = Fm + -1
	*(*int32)(unsafe.Add(a, uint32(ne))) = Fn
	if Fn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ne)
	a = m.M
	goto s
m3:
	ng = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Fp = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < Fp {
		goto s
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = Fq
	if Fq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
	goto s
m2:
	agJ = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(agJ)+uint32(_consts[23])))
	agK = *(*int32)(unsafe.Add(a, uint32(fr)+4))
	FA = *(*int32)(unsafe.Add(a, uint32(agK)+72))
	if FA == 0 {
		goto m4
	}
	agL = m.T0[FA].(func(*base.Module, int32, int32) int32)(m, fr, Fz)
	a = m.M
	nl = agL
m5:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = nl
	if nl == 0 {
		e = l0
		f = l1
		d = b
		g = fq
		h = nk
		goto a
	}
	nm = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	agN = *(*int32)(unsafe.Add(a, uint32(nm)+4))
	agO = m.G32
	if agN == agO {
		goto m6
	}
	fs = b + 948
	ft = -2147483647
be:
	agP = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = agP
	agQ = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = agQ
	agR = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	FF = 0
	agS = Fn6235(m, agR, fs, ft, FF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = agS
	agT = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	Fn6160(m, agT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = FF
	ns = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	FG = *(*int32)(unsafe.Add(a, uint32(ns)))
	if 1073741823 < FG {
		goto eK
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(ns))) = FH
	if FH != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, ns)
	a = m.M
eK:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	nt = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	FI = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < FI {
		goto eL
	}
	FJ = FI + -1
	*(*int32)(unsafe.Add(a, uint32(nt))) = FJ
	if FJ != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, nt)
	a = m.M
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if aS != 0 {
		goto m7
	}
	o = l0
	p = l1
	j = b
	q = 771
	goto c
m4:
	agM = m.Env.PyObject_GetAttr(m, fr, Fz)
	a = m.M
	nl = agM
	goto m5
m6:
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = nn
	no = *(*int32)(unsafe.Add(a, uint32(nm)+8))
	FB = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < FB {
		goto m8
	}
	*(*int32)(unsafe.Add(a, uint32(nn))) = FB + 1
m8:
	FC = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < FC {
		goto m9
	}
	*(*int32)(unsafe.Add(a, uint32(no))) = FC + 1
m9:
	np = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = no
	nq = 2
	nr = b + 944
	FD = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < FD {
		fs = nr
		ft = nq
		goto be
	}
	FE = FD + -1
	*(*int32)(unsafe.Add(a, uint32(np))) = FE
	if FE != 0 {
		fs = nr
		ft = nq
		goto be
	}
	m.Env.X_Py_Dealloc(m, np)
	a = m.M
	fs = nr
	ft = nq
	goto be
m7:
	agU = m.G26
	if aS == agU {
		goto eM
	}
	agV = m.G14
	if aS == agV {
		goto eM
	}
	agW = m.G5
	if aS != agW {
		goto na
	}
eM:
	agX = m.G26
	fu = aS
	FM = base.B2i32(aS != agX)
nb:
	FN = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < FN {
		goto eN
	}
	FO = FN + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = FO
	if FO != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
eN:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = bv
	if FM != 0 {
		goto eO
	}
	nu = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = nu
	if nu != 0 {
		goto nc
	}
	o = l0
	p = l1
	j = b
	q = 773
	goto c
na:
	FK = 0
	FL = m.Env.PyObject_IsTrue(m, aS)
	a = m.M
	if !(FK <= FL) {
		e = l0
		f = l1
		d = b
		g = FK
		h = 771
		goto a
	}
	agY = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	fu = agY
	FM = base.B2i32(FL == 0)
	goto nb
eO:
	F1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = F1
	ahd = m.G1
	ahe = *(*int32)(unsafe.Add(a, uint32(ahd)+uint32(_consts[8])))
	cG = Fn6228(m, ahe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = cG
	nB = 783
	if cG == F1 {
		e = l0
		f = l1
		d = b
		g = bv
		h = nB
		goto a
	}
	ahf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ahg = *(*int32)(unsafe.Add(a, uint32(ahf)+84))
	if ahg != 0 {
		goto nd
	}
	F2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = F2 + 74188
	ahh = m.G17
	ahi = *(*int32)(unsafe.Add(a, uint32(ahh)))
	ahj = m.Env.PyErr_Format(m, ahi, F2+68169, b+544)
	a = m.M
	e = l0
	f = l1
	d = b
	g = bv
	h = 784
	goto a
nc:
	nv = 773
	FP = m.G1
	agZ = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[96])))
	ag0 = *(*int32)(unsafe.Add(a, uint32(FP)+uint32(_consts[97])))
	ag1 = m.Env.PyDict_SetItem(m, nu, agZ, ag0)
	a = m.M
	if !(0 <= ag1) {
		e = l0
		f = l1
		d = b
		g = 0
		h = nv
		goto a
	}
	FQ = m.G1
	ag2 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	ag3 = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[58])))
	ag4 = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[97])))
	ag5 = m.Env.PyDict_SetItem(m, ag2, ag3, ag4)
	a = m.M
	if !(0 <= ag5) {
		e = l0
		f = l1
		d = b
		g = 0
		h = nv
		goto a
	}
	cF = m.G1
	ag6 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[98])))
	ag7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[61])))
	ag8 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[0])))
	ag9 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[99])))
	nw = Fn6233(m, cF+819504, 8, ag6, 0, ag7, ag8, ag9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = nw
	if nw == 0 {
		e = l0
		f = l1
		d = b
		g = 0
		h = nv
		goto a
	}
	nx = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(nw)+76)) = nx
	FR = *(*int32)(unsafe.Add(a, uint32(nx)))
	if 1073741823 < FR {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(nx))) = FR + 1
	ny = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	FS = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < FS {
		goto bf
	}
	FT = FS + -1
	*(*int32)(unsafe.Add(a, uint32(ny))) = FT
	if FT != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, ny)
	a = m.M
bf:
	aha = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aha
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	fv = *(*int32)(unsafe.Add(a, uint32(c)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = fv
	FU = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < FU {
		FV = fv
		goto ne
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = FU + 1
	ahb = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	FV = ahb
ne:
	FW = Fn6756(m, FV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = FW
	if FW == 0 {
		o = l0
		p = l1
		j = b
		q = 782
		goto c
	}
	nz = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	FX = *(*int32)(unsafe.Add(a, uint32(nz)))
	if 1073741823 < FX {
		goto eP
	}
	FY = FX + -1
	*(*int32)(unsafe.Add(a, uint32(nz))) = FY
	if FY != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, nz)
	a = m.M
eP:
	nA = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ahc = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ahc
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	FZ = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < FZ {
		goto eQ
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(nA))) = F0
	if F0 != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, nA)
	a = m.M
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	goto eO
nd:
	ahk = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if ahk == 0 {
		F3 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+560)) = F3 + 11158
		ahl = m.G43
		ahm = *(*int32)(unsafe.Add(a, uint32(ahl)))
		ahn = m.Env.PyErr_Format(m, ahm, F3+10711, b+560)
		a = m.M
		e = l0
		f = l1
		d = b
		g = bv
		h = 784
		goto a
	}
	aho = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	ahp = m.G32
	if aho == ahp {
		goto nf
	}
	fw = b + 948
	fx = -2147483648
bg:
	ahq = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = ahq
	ahr = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = ahr
	ahs = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aht = *(*int32)(unsafe.Add(a, uint32(ahs)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = aht
	ahu = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(ahu)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = cH
	if cH == 0 {
		e = l0
		f = l1
		d = b
		g = bv
		h = nB
		goto a
	}
	F8 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < F8 {
		F9 = cH
		goto ng
	}
	*(*int32)(unsafe.Add(a, uint32(cH))) = F8 + 1
	ahv = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	F9 = ahv
ng:
	ahw = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	ahx = m.Env.PyObject_Vectorcall(m, ahw, fw, fx, F9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = ahx
	ahy = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Fn6160(m, ahy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	nH = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	Ga = *(*int32)(unsafe.Add(a, uint32(nH)))
	if 1073741823 < Ga {
		goto eR
	}
	Gb = Ga + -1
	*(*int32)(unsafe.Add(a, uint32(nH))) = Gb
	if Gb != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, nH)
	a = m.M
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	nI = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Gc = *(*int32)(unsafe.Add(a, uint32(nI)))
	if 1073741823 < Gc {
		goto eS
	}
	Gd = Gc + -1
	*(*int32)(unsafe.Add(a, uint32(nI))) = Gd
	if Gd != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, nI)
	a = m.M
eS:
	Ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Ge
	Gf = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	if Gf == Ge {
		e = l0
		f = l1
		d = b
		g = bv
		h = nB
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = Gf
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	ahz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ahA = *(*int32)(unsafe.Add(a, uint32(ahz)+8))
	if ahA != 0 {
		goto nh
	}
	Gg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = Gg + 18845
	ahB = m.G17
	ahC = *(*int32)(unsafe.Add(a, uint32(ahB)))
	ahD = m.Env.PyErr_Format(m, ahC, Gg+68169, b+576)
	a = m.M
	e = l0
	f = l1
	d = b
	g = 0
	h = 786
	goto a
nf:
	nC = *(*int32)(unsafe.Add(a, uint32(cG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(cG)+8))
	F4 = *(*int32)(unsafe.Add(a, uint32(nC)))
	if 1073741823 < F4 {
		goto ni
	}
	*(*int32)(unsafe.Add(a, uint32(nC))) = F4 + 1
ni:
	F5 = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < F5 {
		goto nj
	}
	*(*int32)(unsafe.Add(a, uint32(nD))) = F5 + 1
nj:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = nD
	nF = 1
	nG = b + 944
	F6 = *(*int32)(unsafe.Add(a, uint32(nE)))
	if 1073741823 < F6 {
		fw = nG
		fx = nF
		goto bg
	}
	F7 = F6 + -1
	*(*int32)(unsafe.Add(a, uint32(nE))) = F7
	if F7 != 0 {
		fw = nG
		fx = nF
		goto bg
	}
	m.Env.X_Py_Dealloc(m, nE)
	a = m.M
	fw = nG
	fx = nF
	goto bg
nh:
	nJ = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = nJ
	cI = 786
	if nJ == 0 {
		e = l0
		f = l1
		d = b
		g = 0
		h = cI
		goto a
	}
	Gh = 0
	ahE = m.G1
	ahF = *(*int32)(unsafe.Add(a, uint32(ahE)+uint32(_consts[100])))
	ahG = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ahH = m.Env.PyDict_SetItem(m, nJ, ahF, ahG)
	a = m.M
	if ahH < Gh {
		e = l0
		f = l1
		d = b
		g = Gh
		h = cI
		goto a
	}
	Gi = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = Gi
	fy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = fy
	Gj = *(*int32)(unsafe.Add(a, uint32(c)+124))
	ahI = m.G5
	if Gj == ahI {
		ahJ = m.G1
		ahK = m.G16
		ahL = *(*int32)(unsafe.Add(a, uint32(ahK)))
		m.Env.PyErr_SetString(m, ahL, ahJ+67885)
		a = m.M
		e = l0
		f = l1
		d = b
		g = fy
		h = cI
		goto a
	}
	ahM = Fn6755(m, Gi, Gj)
	a = m.M
	if ahM < 0 {
		e = l0
		f = l1
		d = b
		g = fy
		h = cI
		goto a
	}
	ahN = m.G1
	ahO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ahP = *(*int32)(unsafe.Add(a, uint32(ahO)+8))
	ahQ = *(*int32)(unsafe.Add(a, uint32(ahN)+uint32(_consts[36])))
	ahR = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Gk = Fn6295(m, ahP, ahQ, ahR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Gk
	if Gk == 0 {
		e = l0
		f = l1
		d = b
		g = fy
		h = cI
		goto a
	}
	nK = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Gl = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < Gl {
		goto eT
	}
	Gm = Gl + -1
	*(*int32)(unsafe.Add(a, uint32(nK))) = Gm
	if Gm != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, nK)
	a = m.M
eT:
	nL = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ahS = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = ahS
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	Gn = *(*int32)(unsafe.Add(a, uint32(nL)))
	if 1073741823 < Gn {
		goto eU
	}
	Go = Gn + -1
	*(*int32)(unsafe.Add(a, uint32(nL))) = Go
	if Go != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, nL)
	a = m.M
eU:
	Gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Gp
	ahT = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(ahT)+uint32(_consts[12])))
	nM = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ahU = *(*int32)(unsafe.Add(a, uint32(nM)+4))
	Gr = *(*int32)(unsafe.Add(a, uint32(ahU)+72))
	if Gr == Gp {
		goto nk
	}
	ahV = m.T0[Gr].(func(*base.Module, int32, int32) int32)(m, nM, Gq)
	a = m.M
	bw = ahV
nl:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = bw
	nN = 0
	aT = 787
	if bw == nN {
		e = l0
		f = l1
		d = b
		g = nN
		h = aT
		goto a
	}
	ahX = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(ahX)+uint32(_consts[91])))
	ahY = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	Gt = *(*int32)(unsafe.Add(a, uint32(ahY)+72))
	if Gt == 0 {
		goto nm
	}
	ahZ = m.T0[Gt].(func(*base.Module, int32, int32) int32)(m, bw, Gs)
	a = m.M
	nO = ahZ
nn:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = nO
	if nO == 0 {
		e = l0
		f = l1
		d = b
		g = nN
		h = aT
		goto a
	}
	nP = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	Gu = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < Gu {
		goto eV
	}
	Gv = Gu + -1
	*(*int32)(unsafe.Add(a, uint32(nP))) = Gv
	if Gv != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, nP)
	a = m.M
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = nQ
	Gw = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if 1073741823 < Gw {
		goto no
	}
	*(*int32)(unsafe.Add(a, uint32(nQ))) = Gw + 1
no:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if fz != 0 {
		goto np
	}
	Gx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+592)) = Gx + 11158
	ah1 = m.G43
	ah2 = *(*int32)(unsafe.Add(a, uint32(ah1)))
	ah3 = m.Env.PyErr_Format(m, ah2, Gx+10711, b+592)
	a = m.M
	e = l0
	f = l1
	d = b
	g = 0
	h = aT
	goto a
nk:
	ahW = m.Env.PyObject_GetAttr(m, nM, Gq)
	a = m.M
	bw = ahW
	goto nl
nm:
	ah0 = m.Env.PyObject_GetAttr(m, bw, Gs)
	a = m.M
	nO = ah0
	goto nn
np:
	ah4 = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(ah4)+uint32(_consts[92])))
	ah5 = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	Gz = *(*int32)(unsafe.Add(a, uint32(ah5)+72))
	if Gz == 0 {
		goto nq
	}
	ah6 = m.T0[Gz].(func(*base.Module, int32, int32) int32)(m, fz, Gy)
	a = m.M
	bx = ah6
nr:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = bx
	nR = 0
	if bx == nR {
		e = l0
		f = l1
		d = b
		g = nR
		h = aT
		goto a
	}
	ah8 = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(ah8)+uint32(_consts[12])))
	ah9 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	GB = *(*int32)(unsafe.Add(a, uint32(ah9)+72))
	if GB == 0 {
		goto ns
	}
	aia = m.T0[GB].(func(*base.Module, int32, int32) int32)(m, bx, GA)
	a = m.M
	nS = aia
nt:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = nS
	if nS == 0 {
		e = l0
		f = l1
		d = b
		g = nR
		h = aT
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	GC = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < GC {
		goto eW
	}
	GD = GC + -1
	*(*int32)(unsafe.Add(a, uint32(nT))) = GD
	if GD != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, nT)
	a = m.M
eW:
	GE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = GE
	aic = m.G1
	GF = *(*int32)(unsafe.Add(a, uint32(aic)+uint32(_consts[91])))
	nU = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	aid = *(*int32)(unsafe.Add(a, uint32(nU)+4))
	GG = *(*int32)(unsafe.Add(a, uint32(aid)+72))
	if GG == GE {
		goto nu
	}
	aie = m.T0[GG].(func(*base.Module, int32, int32) int32)(m, nU, GF)
	a = m.M
	nV = aie
nv:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = nV
	if nV != 0 {
		goto nw
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = aT
	goto a
nq:
	ah7 = m.Env.PyObject_GetAttr(m, fz, Gy)
	a = m.M
	bx = ah7
	goto nr
ns:
	aib = m.Env.PyObject_GetAttr(m, bx, GA)
	a = m.M
	nS = aib
	goto nt
nu:
	aif = m.Env.PyObject_GetAttr(m, nU, GF)
	a = m.M
	nV = aif
	goto nv
nw:
	nW = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	GH = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < GH {
		goto eX
	}
	GI = GH + -1
	*(*int32)(unsafe.Add(a, uint32(nW))) = GI
	if GI != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
eX:
	nX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = nX
	aig = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = aig
	aih = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = aih
	aii = m.G1
	aij = *(*int32)(unsafe.Add(a, uint32(aii)+uint32(_consts[93])))
	aik = m.Env.PyObject_VectorcallMethod(m, aij, b+944, int32(-2147483646), nX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = aik
	ail = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Fn6160(m, ail)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = nX
	nY = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	GJ = *(*int32)(unsafe.Add(a, uint32(nY)))
	if 1073741823 < GJ {
		goto eY
	}
	GK = GJ + -1
	*(*int32)(unsafe.Add(a, uint32(nY))) = GK
	if GK != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, nY)
	a = m.M
eY:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	GL = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 1073741823 < GL {
		goto eZ
	}
	GM = GL + -1
	*(*int32)(unsafe.Add(a, uint32(nZ))) = GM
	if GM != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, nZ)
	a = m.M
eZ:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = n0
	fA = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if fA == n0 {
		e = l0
		f = l1
		d = b
		g = n0
		h = aT
		goto a
	}
	GN = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < GN {
		goto e0
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = GO
	if GO != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	r = l0
	u = l1
	i = b
	goto f
mK:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if fC == 0 {
		GR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+176)) = GR + 11158
		ait = m.G43
		aiu = *(*int32)(unsafe.Add(a, uint32(ait)))
		aiv = m.Env.PyErr_Format(m, aiu, GR+10711, b+176)
		a = m.M
		e = l0
		f = l1
		d = b
		g = aR
		h = 791
		goto a
	}
	aiw = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(aiw)+uint32(_consts[10])))
	aix = *(*int32)(unsafe.Add(a, uint32(fC)+4))
	GT = *(*int32)(unsafe.Add(a, uint32(aix)+72))
	if GT == 0 {
		goto nx
	}
	aiy = m.T0[GT].(func(*base.Module, int32, int32) int32)(m, fC, GS)
	a = m.M
	n1 = aiy
ny:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = n1
	if n1 != 0 {
		goto nz
	}
	o = l0
	p = l1
	j = b
	q = 791
	goto c
nx:
	aiz = m.Env.PyObject_GetAttr(m, fC, GS)
	a = m.M
	n1 = aiz
	goto ny
nz:
	aiA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aiB = *(*int32)(unsafe.Add(a, uint32(aiA)+40))
	if aiB == 0 {
		GU = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+192)) = GU + 68667
		aiC = m.G17
		aiD = *(*int32)(unsafe.Add(a, uint32(aiC)))
		aiE = m.Env.PyErr_Format(m, aiD, GU+68169, b+192)
		a = m.M
		e = l0
		f = l1
		d = b
		g = aR
		h = 792
		goto a
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	aiF = *(*int32)(unsafe.Add(a, uint32(n2)+4))
	aiG = m.G32
	if aiF == aiG {
		goto nA
	}
	fD = b + 944 | 4
	fE = -2147483648
bh:
	aiH = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = aiH
	aiI = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = aiI
	GZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aiJ = *(*int32)(unsafe.Add(a, uint32(GZ)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = aiJ
	aiK = *(*int32)(unsafe.Add(a, uint32(GZ)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = aiK
	aiL = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aiL)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = cJ
	if cJ == 0 {
		e = l0
		f = l1
		d = b
		g = aR
		h = fB
		goto a
	}
	G2 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < G2 {
		G3 = cJ
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(cJ))) = G2 + 1
	aiM = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	G3 = aiM
nB:
	aiN = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	aiO = m.Env.PyObject_Vectorcall(m, aiN, fD, fE, G3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = aiO
	aiP = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Fn6160(m, aiP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	G6 = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < G6 {
		goto e1
	}
	G7 = G6 + -1
	*(*int32)(unsafe.Add(a, uint32(n8))) = G7
	if G7 != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
e1:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	G8 = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < G8 {
		goto e2
	}
	Ha = G8 + -1
	*(*int32)(unsafe.Add(a, uint32(n9))) = Ha
	if Ha != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, n9)
	a = m.M
e2:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 0
	oa = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	Hb = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < Hb {
		goto e3
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = Hc
	if Hc != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
e3:
	Hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = Hd
	He = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if He == Hd {
		e = l0
		f = l1
		d = b
		g = aR
		h = fB
		goto a
	}
	Hf = Fn6701(m, l0, He, b+1084)
	a = m.M
	ob = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Hg = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1073741823 < Hg {
		goto e4
	}
	Hh = Hg + -1
	*(*int32)(unsafe.Add(a, uint32(ob))) = Hh
	if Hh != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, ob)
	a = m.M
e4:
	Hi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Hi
	if Hf == 1 {
		goto nC
	}
	if Hf != 0 {
		e = l0
		f = l1
		d = b
		g = Hi
		h = fB
		goto a
	}
	aiQ = *(*int32)(unsafe.Add(a, uint32(b)+1084))
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = 0
	oc = aiQ
	goto aj
nA:
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = n3
	n4 = *(*int32)(unsafe.Add(a, uint32(n2)+8))
	GV = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < GV {
		goto nD
	}
	*(*int32)(unsafe.Add(a, uint32(n3))) = GV + 1
nD:
	GW = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < GW {
		goto nE
	}
	*(*int32)(unsafe.Add(a, uint32(n4))) = GW + 1
nE:
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = n4
	n6 = 1
	n7 = b + 944
	GX = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < GX {
		fD = n7
		fE = n6
		goto bh
	}
	GY = GX + -1
	*(*int32)(unsafe.Add(a, uint32(n5))) = GY
	if GY != 0 {
		fD = n7
		fE = n6
		goto bh
	}
	m.Env.X_Py_Dealloc(m, n5)
	a = m.M
	fD = n7
	fE = n6
	goto bh
nC:
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	T = b
	goto g
hk:
	HL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = HL
	HM = m.G1
	aje = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[0])))
	ol = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[8])))
	ajf = *(*int32)(unsafe.Add(a, uint32(ol)+12))
	cM = m.Env.X_PyDict_GetItem_KnownHash(m, aje, ol, ajf)
	a = m.M
	if cM == HL {
		goto nF
	}
	HN = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < HN {
		goto nG
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = HN + 1
nG:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = cM
	fG = cM
nH:
	ajj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ajk = *(*int32)(unsafe.Add(a, uint32(ajj)+84))
	if ajk != 0 {
		goto nI
	}
	HQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = HQ + 74188
	ajl = m.G17
	ajm = *(*int32)(unsafe.Add(a, uint32(ajl)))
	ajn = m.Env.PyErr_Format(m, ajm, HQ+68169, b+208)
	a = m.M
	goto ca
hl:
	ai0 = m.Env.PyObject_GetAttr(m, og, Ht)
	a = m.M
	aU = ai0
	goto hm
cj:
	e = l0
	f = l1
	d = b
	g = 0
	h = 794
	goto a
hh:
	Hm = m.Env.PyErr_Occurred(m)
	a = m.M
	if Hm == 0 {
		goto e5
	}
	aiT = m.G20
	aiU = *(*int32)(unsafe.Add(a, uint32(aiT)))
	aiV = m.Env.PyErr_GivenExceptionMatches(m, Hm, aiU)
	a = m.M
	if aiV != 0 {
		goto nJ
	}
	Hn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Hn
	e = l0
	f = l1
	d = b
	g = Hn
	h = 794
	goto a
e5:
	oe = Fn6258(m, od)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = oe
	if oe == 0 {
		goto cj
	}
	Ho = oe
	goto hj
nJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e5
hn:
	Hv = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < Hv {
		goto e6
	}
	Hw = Hv + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = Hw
	if Hw != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	ai1 = m.G5
	if aU != ai1 {
		goto e7
	}
	fF = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if fF != 0 {
		goto nK
	}
	Hx = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = Hx + 11158
	ai2 = m.G43
	ai3 = *(*int32)(unsafe.Add(a, uint32(ai2)))
	ai4 = m.Env.PyErr_Format(m, ai3, Hx+10711, b+480)
	a = m.M
	e = l0
	f = l1
	d = b
	g = 0
	h = 796
	goto a
e7:
	oj = *(*int32)(unsafe.Add(a, uint32(c)+112))
	HH = *(*int32)(unsafe.Add(a, uint32(oj)))
	if 1073741823 < HH {
		HI = oj
		goto nL
	}
	*(*int32)(unsafe.Add(a, uint32(oj))) = HH + 1
	ajd = *(*int32)(unsafe.Add(a, uint32(c)+112))
	HI = ajd
nL:
	ok = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = HI
	HJ = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < HJ {
		r = l0
		u = l1
		i = b
		goto f
	}
	HK = HJ + -1
	*(*int32)(unsafe.Add(a, uint32(ok))) = HK
	if HK != 0 {
		r = l0
		u = l1
		i = b
		goto f
	}
	m.Env.X_Py_Dealloc(m, ok)
	a = m.M
	r = l0
	u = l1
	i = b
	goto f
nK:
	ai5 = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(ai5)+uint32(_consts[102])))
	ai6 = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	Hz = *(*int32)(unsafe.Add(a, uint32(ai6)+72))
	if Hz == 0 {
		goto nM
	}
	ai7 = m.T0[Hz].(func(*base.Module, int32, int32) int32)(m, fF, Hy)
	a = m.M
	cL = ai7
nN:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = cL
	HA = 796
	if cL != 0 {
		goto nO
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = HA
	goto a
nM:
	ai8 = m.Env.PyObject_GetAttr(m, fF, Hy)
	a = m.M
	cL = ai8
	goto nN
nO:
	ai9 = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(ai9)+uint32(_consts[7])))
	oh = *(*int32)(unsafe.Add(a, uint32(c)+112))
	aja = *(*int32)(unsafe.Add(a, uint32(oh)+4))
	HC = *(*int32)(unsafe.Add(a, uint32(aja)+76))
	if HC == 0 {
		goto nP
	}
	ajb = m.T0[HC].(func(*base.Module, int32, int32, int32) int32)(m, oh, HB, cL)
	a = m.M
	HD = ajb
nQ:
	HE = 0
	if HD < HE {
		e = l0
		f = l1
		d = b
		g = HE
		h = HA
		goto a
	}
	oi = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	HF = *(*int32)(unsafe.Add(a, uint32(oi)))
	if 1073741823 < HF {
		goto e8
	}
	HG = HF + -1
	*(*int32)(unsafe.Add(a, uint32(oi))) = HG
	if HG != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, oi)
	a = m.M
e8:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	goto e7
nP:
	ajc = m.Env.PyObject_SetAttr(m, oh, HB, cL)
	a = m.M
	HD = ajc
	goto nQ
nF:
	HO = m.Env.PyErr_Occurred(m)
	a = m.M
	if HO == 0 {
		goto e9
	}
	ajg = m.G20
	ajh = *(*int32)(unsafe.Add(a, uint32(ajg)))
	aji = m.Env.PyErr_GivenExceptionMatches(m, HO, ajh)
	a = m.M
	if aji != 0 {
		goto nR
	}
	HP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = HP
	e = l0
	f = l1
	d = b
	g = HP
	h = 799
	goto a
e9:
	om = Fn6258(m, ol)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = om
	if om == 0 {
		goto ac
	}
	fG = om
	goto nH
nR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e9
nI:
	ajo = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if ajo == 0 {
		HR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+224)) = HR + 11158
		ajp = m.G43
		ajq = *(*int32)(unsafe.Add(a, uint32(ajp)))
		ajr = m.Env.PyErr_Format(m, ajq, HR+10711, b+224)
		a = m.M
		goto ca
	}
	ajs = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	ajt = m.G32
	if ajs == ajt {
		goto nS
	}
	fH = b + 948
	fI = -2147483648
bi:
	aju = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = aju
	ajv = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = ajv
	ajw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ajx = *(*int32)(unsafe.Add(a, uint32(ajw)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = ajx
	ajy = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(ajy)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = cN
	if cN == 0 {
		goto ac
	}
	HW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < HW {
		HX = cN
		goto nT
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = HW + 1
	ajz = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	HX = ajz
nT:
	ajA = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	ajB = m.Env.PyObject_Vectorcall(m, ajA, fH, fI, HX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = ajB
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if fJ == 0 {
		goto bj
	}
	HY = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < HY {
		goto bj
	}
	HZ = HY + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = HZ
	if HZ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	os = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	H0 = *(*int32)(unsafe.Add(a, uint32(os)))
	if 1073741823 < H0 {
		goto fa
	}
	H1 = H0 + -1
	*(*int32)(unsafe.Add(a, uint32(os))) = H1
	if H1 != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, os)
	a = m.M
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	ot = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	H2 = *(*int32)(unsafe.Add(a, uint32(ot)))
	if 1073741823 < H2 {
		goto fb
	}
	H3 = H2 + -1
	*(*int32)(unsafe.Add(a, uint32(ot))) = H3
	if H3 != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, ot)
	a = m.M
fb:
	H4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = H4
	H5 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if H5 == H4 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = H5
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	H6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H7 = *(*int32)(unsafe.Add(a, uint32(H6)+56))
	if H7 != 0 {
		goto nU
	}
	H8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = H8 + 76906
	ajC = m.G17
	ajD = *(*int32)(unsafe.Add(a, uint32(ajC)))
	ajE = m.Env.PyErr_Format(m, ajD, H8+68169, b+240)
	a = m.M
nV:
	e = l0
	f = l1
	d = b
	g = 0
	h = 807
	goto a
nS:
	on = *(*int32)(unsafe.Add(a, uint32(fG)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = on
	oo = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	HS = *(*int32)(unsafe.Add(a, uint32(on)))
	if 1073741823 < HS {
		goto nW
	}
	*(*int32)(unsafe.Add(a, uint32(on))) = HS + 1
nW:
	HT = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < HT {
		goto nX
	}
	*(*int32)(unsafe.Add(a, uint32(oo))) = HT + 1
nX:
	op = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = oo
	oq = 1
	or = b + 944
	HU = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < HU {
		fH = or
		fI = oq
		goto bi
	}
	HV = HU + -1
	*(*int32)(unsafe.Add(a, uint32(op))) = HV
	if HV != 0 {
		fH = or
		fI = oq
		goto bi
	}
	m.Env.X_Py_Dealloc(m, op)
	a = m.M
	fH = or
	fI = oq
	goto bi
bk:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = ox
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = at
	ajR = m.G1
	ajS = *(*int32)(unsafe.Add(a, uint32(ajR)+uint32(_consts[47])))
	Ii = Fn6228(m, ajS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = Ii
	ae = 810
	if Ii == at {
		e = l0
		f = l1
		d = b
		g = at
		h = ae
		goto a
	}
	ajT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fL = *(*int32)(unsafe.Add(a, uint32(ajT)+20))
	if fL != 0 {
		goto nY
	}
	Ij = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = Ij + 11148
	ajU = m.G17
	ajV = *(*int32)(unsafe.Add(a, uint32(ajU)))
	ajW = m.Env.PyErr_Format(m, ajV, Ij+68169, b+256)
	a = m.M
	e = l0
	f = l1
	d = b
	g = at
	h = ae
	goto a
nZ:
	ov = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Id = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < Id {
		goto fc
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(ov))) = Ie
	if Ie != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, ov)
	a = m.M
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 0
	ow = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	If = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < If {
		goto fd
	}
	Ig = If + -1
	*(*int32)(unsafe.Add(a, uint32(ow))) = Ig
	if Ig != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, ow)
	a = m.M
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	ajP = m.G14
	ajQ = m.G26
	if Ic != 0 {
		goto n0
	}
	cO = ajP
n1:
	Ih = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < Ih {
		ox = cO
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = Ih + 1
	ox = cO
	goto bk
nU:
	ajF = m.G5
	if H7 != ajF {
		goto n2
	}
	ajG = m.G14
	H9 = *(*int32)(unsafe.Add(a, uint32(ajG)))
	if 1073741823 < H9 {
		goto n3
	}
	ajH = m.G14
	*(*int32)(unsafe.Add(a, uint32(ajH))) = H9 + 1
n3:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 0
	ajI = m.G14
	ox = ajI
	goto bk
n2:
	fK = *(*int32)(unsafe.Add(a, uint32(H6)+52))
	if fK == 0 {
		Ia = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+464)) = Ia + 18852
		ajJ = m.G17
		ajK = *(*int32)(unsafe.Add(a, uint32(ajJ)))
		ajL = m.Env.PyErr_Format(m, ajK, Ia+68169, b+464)
		a = m.M
		e = l0
		f = l1
		d = b
		g = 0
		h = 808
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = fK
	Ib = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < Ib {
		goto n4
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = Ib + 1
n4:
	ajM = m.G1
	ajN = *(*int32)(unsafe.Add(a, uint32(ajM)+uint32(_consts[103])))
	ou = Fn6228(m, ajN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = ou
	if ou == 0 {
		o = l0
		p = l1
		j = b
		q = 808
		goto c
	}
	ajO = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Ic = m.Env.PyObject_IsInstance(m, ajO, ou)
	a = m.M
	if Ic != -1 {
		goto nZ
	}
	goto nV
n0:
	cO = ajQ
	goto n1
nY:
	ajX = m.G1
	Ik = *(*int32)(unsafe.Add(a, uint32(ajX)+uint32(_consts[23])))
	ajY = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	Il = *(*int32)(unsafe.Add(a, uint32(ajY)+72))
	if Il == 0 {
		goto n5
	}
	ajZ = m.T0[Il].(func(*base.Module, int32, int32) int32)(m, fL, Ik)
	a = m.M
	oy = ajZ
n6:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = oy
	if oy == 0 {
		e = l0
		f = l1
		d = b
		g = at
		h = ae
		goto a
	}
	oz = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	aj1 = *(*int32)(unsafe.Add(a, uint32(oz)+4))
	aj2 = m.G32
	if aj1 == aj2 {
		goto n7
	}
	fM = b + 948
	fN = -2147483648
bl:
	aj3 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = aj3
	aj4 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = aj4
	Iq = m.G1
	aj5 = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = aj5
	cP = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = cP
	if cP == 0 {
		e = l0
		f = l1
		d = b
		g = at
		h = ae
		goto a
	}
	Ir = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < Ir {
		Is = cP
		goto n8
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = Ir + 1
	aj6 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Is = aj6
n8:
	aj7 = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	aj8 = m.Env.PyObject_Vectorcall(m, aj7, fM, fN, Is)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = aj8
	aj9 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Fn6160(m, aj9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	oF = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	It = *(*int32)(unsafe.Add(a, uint32(oF)))
	if 1073741823 < It {
		goto fe
	}
	Iu = It + -1
	*(*int32)(unsafe.Add(a, uint32(oF))) = Iu
	if Iu != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, oF)
	a = m.M
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	oG = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Iv = *(*int32)(unsafe.Add(a, uint32(oG)))
	if 1073741823 < Iv {
		goto ff
	}
	Iw = Iv + -1
	*(*int32)(unsafe.Add(a, uint32(oG))) = Iw
	if Iw != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, oG)
	a = m.M
ff:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	oH = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Ix = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < Ix {
		goto fg
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(oH))) = Iy
	if Iy != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, oH)
	a = m.M
fg:
	Iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = Iz
	IA = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if IA == Iz {
		e = l0
		f = l1
		d = b
		g = at
		h = ae
		goto a
	}
	aka = m.G1
	akb = *(*int32)(unsafe.Add(a, uint32(aka)+uint32(_consts[51])))
	t = Fn6705(m, IA, akb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1028)) = t
	if t != 0 {
		goto n9
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = ae
	goto a
n5:
	aj0 = m.Env.PyObject_GetAttr(m, fL, Ik)
	a = m.M
	oy = aj0
	goto n6
n7:
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = oA
	oB = *(*int32)(unsafe.Add(a, uint32(oz)+8))
	Im = *(*int32)(unsafe.Add(a, uint32(oA)))
	if 1073741823 < Im {
		goto oa
	}
	*(*int32)(unsafe.Add(a, uint32(oA))) = Im + 1
oa:
	In = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < In {
		goto ob
	}
	*(*int32)(unsafe.Add(a, uint32(oB))) = In + 1
ob:
	oC = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = oB
	oD = 1
	oE = b + 944
	Io = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < Io {
		fM = oE
		fN = oD
		goto bl
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(oC))) = Ip
	if Ip != 0 {
		fM = oE
		fN = oD
		goto bl
	}
	m.Env.X_Py_Dealloc(m, oC)
	a = m.M
	fM = oE
	fN = oD
	goto bl
n9:
	IB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = IB
	akc = m.G1
	akd = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	ake = *(*int32)(unsafe.Add(a, uint32(akc)+uint32(_consts[52])))
	cQ = Fn6705(m, akd, ake)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = cQ
	if cQ == IB {
		goto cg
	}
	akf = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	akg = m.G32
	if akf == akg {
		goto oc
	}
	fO = b + 948
	fP = -2147483648
bm:
	oN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = oN
	akh = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = akh
	aki = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	akj = Fn6235(m, aki, fO, fP, oN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = akj
	akk = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Fn6160(m, akk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = oN
	oO = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	IG = *(*int32)(unsafe.Add(a, uint32(oO)))
	if 1073741823 < IG {
		goto fh
	}
	IH = IG + -1
	*(*int32)(unsafe.Add(a, uint32(oO))) = IH
	if IH != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, oO)
	a = m.M
fh:
	II = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = II
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if fQ == II {
		goto cg
	}
	IJ = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < IJ {
		goto fi
	}
	IK = IJ + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = IK
	if IK != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 0
	oP = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	IL = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < IL {
		goto fj
	}
	IM = IL + -1
	*(*int32)(unsafe.Add(a, uint32(oP))) = IM
	if IM != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, oP)
	a = m.M
fj:
	oQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = oQ
	Fn6706(m, l1, b+1020, b+1036, b+1032)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = oQ
	akl = m.G1
	akm = *(*int32)(unsafe.Add(a, uint32(akl)+uint32(_consts[105])))
	cR = Fn6228(m, akm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = cR
	fR = 811
	if cR == oQ {
		x = t
		C = fR
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	akn = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if akn != 0 {
		goto od
	}
	IN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = IN + 76906
	ako = m.G17
	akp = *(*int32)(unsafe.Add(a, uint32(ako)))
	akq = m.Env.PyErr_Format(m, akp, IN+68169, b+336)
	a = m.M
	x = t
	C = 812
	goto d
oc:
	oI = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = oI
	oJ = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	IC = *(*int32)(unsafe.Add(a, uint32(oI)))
	if 1073741823 < IC {
		goto oe
	}
	*(*int32)(unsafe.Add(a, uint32(oI))) = IC + 1
oe:
	ID = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if 1073741823 < ID {
		goto of
	}
	*(*int32)(unsafe.Add(a, uint32(oJ))) = ID + 1
of:
	oK = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = oJ
	oL = 1
	oM = b + 944
	IE = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < IE {
		fO = oM
		fP = oL
		goto bm
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(oK))) = IF
	if IF != 0 {
		fO = oM
		fP = oL
		goto bm
	}
	m.Env.X_Py_Dealloc(m, oK)
	a = m.M
	fO = oM
	fP = oL
	goto bm
od:
	akr = *(*int32)(unsafe.Add(a, uint32(au)+80))
	if akr == 0 {
		IO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+352)) = IO + 73433
		aks = m.G17
		akt = *(*int32)(unsafe.Add(a, uint32(aks)))
		aku = m.Env.PyErr_Format(m, akt, IO+68169, b+352)
		a = m.M
		x = t
		C = 814
		goto d
	}
	akv = *(*int32)(unsafe.Add(a, uint32(au)+64))
	if akv == 0 {
		IP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+368)) = IP + 73360
		akw = m.G17
		akx = *(*int32)(unsafe.Add(a, uint32(akw)))
		aky = m.Env.PyErr_Format(m, akx, IP+68169, b+368)
		a = m.M
		x = t
		C = 815
		goto d
	}
	akz = *(*int32)(unsafe.Add(a, uint32(au)+60))
	if akz == 0 {
		IQ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+384)) = IQ + 28691
		akA = m.G17
		akB = *(*int32)(unsafe.Add(a, uint32(akA)))
		akC = m.Env.PyErr_Format(m, akB, IQ+68169, b+384)
		a = m.M
		x = t
		C = 816
		goto d
	}
	akD = *(*int32)(unsafe.Add(a, uint32(au)+76))
	if akD == 0 {
		IR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+400)) = IR + 12823
		akE = m.G17
		akF = *(*int32)(unsafe.Add(a, uint32(akE)))
		akG = m.Env.PyErr_Format(m, akF, IR+68169, b+400)
		a = m.M
		x = t
		C = 817
		goto d
	}
	akH = *(*int32)(unsafe.Add(a, uint32(au)+68))
	if akH == 0 {
		IS = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+416)) = IS + 17769
		akI = m.G17
		akJ = *(*int32)(unsafe.Add(a, uint32(akI)))
		akK = m.Env.PyErr_Format(m, akJ, IS+68169, b+416)
		a = m.M
		x = t
		C = 818
		goto d
	}
	akL = *(*int32)(unsafe.Add(a, uint32(au)+72))
	if akL == 0 {
		IT = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+432)) = IT + 68414
		akM = m.G17
		akN = *(*int32)(unsafe.Add(a, uint32(akM)))
		akO = m.Env.PyErr_Format(m, akN, IT+68169, b+432)
		a = m.M
		x = t
		C = 819
		goto d
	}
	akP = *(*int32)(unsafe.Add(a, uint32(au)+40))
	if akP == 0 {
		IU = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+448)) = IU + 68667
		akQ = m.G17
		akR = *(*int32)(unsafe.Add(a, uint32(akQ)))
		akS = m.Env.PyErr_Format(m, akR, IU+68169, b+448)
		a = m.M
		x = t
		C = 820
		goto d
	}
	akT = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	akU = m.G32
	if akT == akU {
		goto og
	}
	fS = b + 944 | 4
	fT = -2147483648
bn:
	akV = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = akV
	akW = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = akW
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	akX = *(*int32)(unsafe.Add(a, uint32(aV)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = akX
	akY = *(*int32)(unsafe.Add(a, uint32(aV)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = akY
	akZ = *(*int32)(unsafe.Add(a, uint32(aV)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+960)) = akZ
	ak0 = *(*int32)(unsafe.Add(a, uint32(aV)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = ak0
	ak1 = *(*int32)(unsafe.Add(a, uint32(aV)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+968)) = ak1
	ask = *(*int64)(unsafe.Add(a, uint32(aV)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+972)) = ask
	ak2 = *(*int32)(unsafe.Add(a, uint32(aV)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = ak2
	ak3 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = ak3
	ak4 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+988)) = ak4
	ak5 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(ak5)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = cS
	if cS == 0 {
		x = t
		C = fR
		goto d
	}
	IZ = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < IZ {
		I0 = cS
		goto oh
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = IZ + 1
	ak6 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	I0 = ak6
oh:
	ak7 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	ak8 = m.Env.PyObject_Vectorcall(m, ak7, fS, fT, I0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = ak8
	ak9 = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Fn6160(m, ak9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 0
	oW = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	I1 = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < I1 {
		goto fk
	}
	I2 = I1 + -1
	*(*int32)(unsafe.Add(a, uint32(oW))) = I2
	if I2 != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, oW)
	a = m.M
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	oX = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	I3 = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < I3 {
		goto fl
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(oX))) = I4
	if I4 != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, oX)
	a = m.M
fl:
	I5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = I5
	I6 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if I6 == I5 {
		x = t
		C = fR
		goto d
	}
	I7 = Fn6701(m, l0, I6, b+1084)
	a = m.M
	oY = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	I8 = *(*int32)(unsafe.Add(a, uint32(oY)))
	if 1073741823 < I8 {
		goto fm
	}
	I9 = I8 + -1
	*(*int32)(unsafe.Add(a, uint32(oY))) = I9
	if I9 != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, oY)
	a = m.M
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	if I7 == 1 {
		goto oi
	}
	if I7 != 0 {
		x = t
		C = fR
		goto d
	}
	ala = *(*int32)(unsafe.Add(a, uint32(b)+1084))
	*(*int32)(unsafe.Add(a, uint32(b)+1084)) = 0
	alb = *(*int32)(unsafe.Add(a, uint32(b)+1020))
	oZ = ala
	by = alb
	bz = t
	goto af
og:
	oR = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = oR
	oS = *(*int32)(unsafe.Add(a, uint32(cR)+8))
	IV = *(*int32)(unsafe.Add(a, uint32(oR)))
	if 1073741823 < IV {
		goto oj
	}
	*(*int32)(unsafe.Add(a, uint32(oR))) = IV + 1
oj:
	IW = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < IW {
		goto ok
	}
	*(*int32)(unsafe.Add(a, uint32(oS))) = IW + 1
ok:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = oS
	oU = 1
	oV = b + 944
	IX = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < IX {
		fS = oV
		fT = oU
		goto bn
	}
	IY = IX + -1
	*(*int32)(unsafe.Add(a, uint32(oT))) = IY
	if IY != 0 {
		fS = oV
		fT = oU
		goto bn
	}
	m.Env.X_Py_Dealloc(m, oT)
	a = m.M
	fS = oV
	fT = oU
	goto bn
oi:
	alc = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = alc
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = t
	ald = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ald
	ale = *(*int32)(unsafe.Add(a, uint32(b)+1020))
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = ale
	Fn6279(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	T = b
	goto g
hf:
	ali = m.G1
	alj = m.Env.Py_EnterRecursiveCall(m, ali+14230)
	a = m.M
	if alj != 0 {
		goto fn
	}
	Jm = m.T0[Jl].(func(*base.Module, int32, int32, int32) int32)(m, bz, Jk, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if Jm != 0 {
		aW = Jm
		goto ch
	}
	alk = m.Env.PyErr_Occurred(m)
	a = m.M
	if alk != 0 {
		goto fn
	}
	all = m.G1
	alm = m.G24
	aln = *(*int32)(unsafe.Add(a, uint32(alm)))
	m.Env.PyErr_SetString(m, aln, all+53462)
	a = m.M
fn:
	aW = 0
	goto ch
hg:
	Jq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Jq {
		goto fo
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = Jr
	if Jr != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
fo:
	*(*int32)(unsafe.Add(a, uint32(b)+1032)) = 0
	goto ad
he:
	alI = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Fn6160(m, alI)
	a = m.M
	o5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = o5
	alJ = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	Fn6160(m, alJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = o5
	alK = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Fn6160(m, alK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = o5
	alL = *(*int32)(unsafe.Add(a, uint32(b)+1020))
	alM = *(*int32)(unsafe.Add(a, uint32(b)+1036))
	alN = *(*int32)(unsafe.Add(a, uint32(b)+1032))
	Fn6707(m, l1, alL, alM, alN)
	a = m.M
	goto ad
hc:
	alA = m.Env.PyObject_IsTrue(m, S)
	a = m.M
	o3 = alA
	goto hd
g5:
	JD = 0
	JE = m.Env.PyObject_IsTrue(m, cT)
	a = m.M
	if JD <= JE {
		JF = JE
		goto g6
	}
	e = l0
	f = l1
	d = b
	g = JD
	h = 824
	goto a
w:
	Kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Kl
	amK = m.G1
	Km = *(*int32)(unsafe.Add(a, uint32(amK)+uint32(_consts[12])))
	pp = *(*int32)(unsafe.Add(a, uint32(c)+120))
	amL = *(*int32)(unsafe.Add(a, uint32(pp)+4))
	Kn = *(*int32)(unsafe.Add(a, uint32(amL)+72))
	if Kn == Kl {
		goto ol
	}
	amM = m.T0[Kn].(func(*base.Module, int32, int32) int32)(m, pp, Km)
	a = m.M
	bA = amM
om:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = bA
	pq = 0
	f4 = 832
	if bA == pq {
		e = l0
		f = l1
		d = b
		g = pq
		h = f4
		goto a
	}
	amO = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(amO)+uint32(_consts[91])))
	amP = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	Kp = *(*int32)(unsafe.Add(a, uint32(amP)+72))
	if Kp == 0 {
		goto on
	}
	amQ = m.T0[Kp].(func(*base.Module, int32, int32) int32)(m, bA, Ko)
	a = m.M
	pr = amQ
oo:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = pr
	if pr == 0 {
		e = l0
		f = l1
		d = b
		g = pq
		h = f4
		goto a
	}
	ps = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Kq = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 1073741823 < Kq {
		goto fp
	}
	Kr = Kq + -1
	*(*int32)(unsafe.Add(a, uint32(ps))) = Kr
	if Kr != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, ps)
	a = m.M
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 0
	pt = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = pt
	Ks = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < Ks {
		goto op
	}
	*(*int32)(unsafe.Add(a, uint32(pt))) = Ks + 1
op:
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if f5 != 0 {
		goto oq
	}
	Kt = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = Kt + 11158
	amS = m.G43
	amT = *(*int32)(unsafe.Add(a, uint32(amS)))
	amU = m.Env.PyErr_Format(m, amT, Kt+10711, b+304)
	a = m.M
	e = l0
	f = l1
	d = b
	g = 0
	h = f4
	goto a
fq:
	m.Env.X_Py_Dealloc(m, Kk)
	a = m.M
	goto w
g7:
	JL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = JL
	alX = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(alX)+8))
	if fX != 0 {
		goto or
	}
	JM = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = JM + 18845
	alY = m.G17
	alZ = *(*int32)(unsafe.Add(a, uint32(alY)))
	al0 = m.Env.PyErr_Format(m, alZ, JM+68169, b+272)
	a = m.M
	e = l0
	f = l1
	d = b
	g = JL
	h = 831
	goto a
g8:
	JI = m.Env.PyErr_Occurred(m)
	a = m.M
	if JI == 0 {
		goto fr
	}
	alU = m.G20
	alV = *(*int32)(unsafe.Add(a, uint32(alU)))
	alW = m.Env.PyErr_GivenExceptionMatches(m, JI, alV)
	a = m.M
	if alW != 0 {
		goto os
	}
	JJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = JJ
	e = l0
	f = l1
	d = b
	g = JJ
	h = 825
	goto a
fr:
	JK = Fn6258(m, o6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = JK
	if JK != 0 {
		goto ha
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 825
	goto a
os:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto fr
or:
	JN = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < JN {
		JO = fX
		goto ot
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = JN + 1
	al1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al2 = *(*int32)(unsafe.Add(a, uint32(al1)+8))
	JO = al2
ot:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = JO
	al3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if al3 != 0 {
		goto ou
	}
	JP = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = JP + 10435
	al4 = m.G43
	al5 = *(*int32)(unsafe.Add(a, uint32(al4)))
	al6 = m.Env.PyErr_Format(m, al5, JP+10711, b+288)
	a = m.M
fs:
	e = l0
	f = l1
	d = b
	g = 0
	h = 831
	goto a
ft:
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	ame = *(*int32)(unsafe.Add(a, uint32(o8)+4))
	amf = m.G32
	if ame == amf {
		goto ov
	}
	fZ = b + 948
	f0 = -2147483647
bo:
	amg = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = amg
	amh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = amh
	ami = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	amj = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	amk = Fn6235(m, ami, fZ, f0, amj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = amk
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if f1 == 0 {
		goto bp
	}
	JW = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < JW {
		goto bp
	}
	JX = JW + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = JX
	if JX != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	pe = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	JY = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < JY {
		goto fu
	}
	JZ = JY + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = JZ
	if JZ != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
fu:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 0
	pf = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	J0 = *(*int32)(unsafe.Add(a, uint32(pf)))
	if 1073741823 < J0 {
		goto fv
	}
	J1 = J0 + -1
	*(*int32)(unsafe.Add(a, uint32(pf))) = J1
	if J1 != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, pf)
	a = m.M
fv:
	J2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = J2
	J3 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if J3 != 0 {
		goto ow
	}
	e = l0
	f = l1
	d = b
	g = J2
	h = 831
	goto a
ox:
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = fY
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = o7
	amd = m.G9
	JR = Fn6235(m, amd, b+948, -2147483647, o7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = JR
	if JR != 0 {
		goto ft
	}
	e = l0
	f = l1
	d = b
	g = o7
	h = 831
	goto a
ou:
	fY = *(*int32)(unsafe.Add(a, uint32(c)+124))
	al7 = m.G5
	if fY == al7 {
		al8 = m.G1
		al9 = m.G16
		ama = *(*int32)(unsafe.Add(a, uint32(al9)))
		m.Env.PyErr_SetString(m, ama, al8+67885)
		a = m.M
		goto fs
	}
	amb = *(*int32)(unsafe.Add(a, uint32(fY)+4))
	amc = m.G9
	if amb != amc {
		goto ox
	}
	JQ = m.Env.PyDict_Copy(m, fY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = JQ
	if JQ != 0 {
		goto ft
	}
	goto fs
ov:
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(o8)+8))
	JS = *(*int32)(unsafe.Add(a, uint32(o9)))
	if 1073741823 < JS {
		goto oy
	}
	*(*int32)(unsafe.Add(a, uint32(o9))) = JS + 1
oy:
	JT = *(*int32)(unsafe.Add(a, uint32(pa)))
	if 1073741823 < JT {
		goto oz
	}
	*(*int32)(unsafe.Add(a, uint32(pa))) = JT + 1
oz:
	pb = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = pa
	pc = 2
	pd = b + 944
	JU = *(*int32)(unsafe.Add(a, uint32(pb)))
	if 1073741823 < JU {
		fZ = pd
		f0 = pc
		goto bo
	}
	JV = JU + -1
	*(*int32)(unsafe.Add(a, uint32(pb))) = JV
	if JV != 0 {
		fZ = pd
		f0 = pc
		goto bo
	}
	m.Env.X_Py_Dealloc(m, pb)
	a = m.M
	fZ = pd
	f0 = pc
	goto bo
ow:
	pg = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = J3
	J4 = *(*int32)(unsafe.Add(a, uint32(pg)))
	if 1073741823 < J4 {
		goto w
	}
	J5 = J4 + -1
	*(*int32)(unsafe.Add(a, uint32(pg))) = J5
	if J5 != 0 {
		goto w
	}
	Kk = pg
	goto fq
hb:
	J8 = 0
	amo = m.G1
	amp = *(*int32)(unsafe.Add(a, uint32(amo)+uint32(_consts[100])))
	amq = m.Env.PyDict_SetItem(m, ph, amp, J6)
	a = m.M
	if amq < J8 {
		e = l0
		f = l1
		d = b
		g = J8
		h = f2
		goto a
	}
	J9 = m.G1
	Ka = 0
	amr = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	ams = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[89])))
	amt = *(*int32)(unsafe.Add(a, uint32(J9)+uint32(_consts[107])))
	amu = m.Env.PyDict_SetItem(m, amr, ams, amt)
	a = m.M
	if amu < Ka {
		e = l0
		f = l1
		d = b
		g = Ka
		h = f2
		goto a
	}
	pj = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = pj
	Kb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Kb
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+124))
	amv = m.G5
	if f3 == amv {
		amw = m.G1
		amx = m.G16
		amy = *(*int32)(unsafe.Add(a, uint32(amx)))
		m.Env.PyErr_SetString(m, amy, amw+67885)
		a = m.M
		e = l0
		f = l1
		d = b
		g = Kb
		h = 828
		goto a
	}
	pk = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	amz = *(*int32)(unsafe.Add(a, uint32(pk)+84))
	amA = m.G10
	if pk == amA {
		goto fw
	}
	if amz&536870912 != 0 {
		goto fw
	}
	amB = m.G10
	amC = m.Env.PyType_IsSubtype(m, pk, amB)
	a = m.M
	if amC == 0 {
		goto oA
	}
fw:
	amD = Fn6757(m, pj, f3)
	a = m.M
	Kc = amD
oB:
	pl = 0
	if pl <= Kc {
		goto oC
	}
	e = l0
	f = l1
	d = b
	g = pl
	h = 828
	goto a
oA:
	amE = Fn6758(m, pj, f3)
	a = m.M
	Kc = amE
	goto oB
oC:
	amF = m.G1
	amG = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	amH = *(*int32)(unsafe.Add(a, uint32(amF)+uint32(_consts[36])))
	amI = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	Kd = Fn6295(m, amG, amH, amI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Kd
	if Kd == 0 {
		e = l0
		f = l1
		d = b
		g = pl
		h = 825
		goto a
	}
	pm = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Ke = *(*int32)(unsafe.Add(a, uint32(pm)))
	if 1073741823 < Ke {
		goto fx
	}
	Kf = Ke + -1
	*(*int32)(unsafe.Add(a, uint32(pm))) = Kf
	if Kf != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, pm)
	a = m.M
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	pn = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	Kg = *(*int32)(unsafe.Add(a, uint32(pn)))
	if 1073741823 < Kg {
		goto fy
	}
	Kh = Kg + -1
	*(*int32)(unsafe.Add(a, uint32(pn))) = Kh
	if Kh != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, pn)
	a = m.M
fy:
	po = *(*int32)(unsafe.Add(a, uint32(c)+120))
	amJ = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = amJ
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	Ki = *(*int32)(unsafe.Add(a, uint32(po)))
	if 1073741823 < Ki {
		goto w
	}
	Kj = Ki + -1
	*(*int32)(unsafe.Add(a, uint32(po))) = Kj
	if Kj != 0 {
		goto w
	}
	Kk = po
	goto fq
ol:
	amN = m.Env.PyObject_GetAttr(m, pp, Km)
	a = m.M
	bA = amN
	goto om
on:
	amR = m.Env.PyObject_GetAttr(m, bA, Ko)
	a = m.M
	pr = amR
	goto oo
oq:
	amV = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(amV)+uint32(_consts[92])))
	amW = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	Kv = *(*int32)(unsafe.Add(a, uint32(amW)+72))
	if Kv == 0 {
		goto oD
	}
	amX = m.T0[Kv].(func(*base.Module, int32, int32) int32)(m, f5, Ku)
	a = m.M
	bB = amX
oE:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = bB
	if bB != 0 {
		goto oF
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = f4
	goto a
oD:
	amY = m.Env.PyObject_GetAttr(m, f5, Ku)
	a = m.M
	bB = amY
	goto oE
oF:
	amZ = m.G1
	Kw = *(*int32)(unsafe.Add(a, uint32(amZ)+uint32(_consts[12])))
	am0 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	Kx = *(*int32)(unsafe.Add(a, uint32(am0)+72))
	if Kx == 0 {
		goto oG
	}
	am1 = m.T0[Kx].(func(*base.Module, int32, int32) int32)(m, bB, Kw)
	a = m.M
	pu = am1
oH:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = pu
	if pu != 0 {
		goto oI
	}
	o = l0
	p = l1
	j = b
	q = 832
	goto c
oG:
	am2 = m.Env.PyObject_GetAttr(m, bB, Kw)
	a = m.M
	pu = am2
	goto oH
oI:
	pv = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Ky = *(*int32)(unsafe.Add(a, uint32(pv)))
	if 1073741823 < Ky {
		goto fz
	}
	Kz = Ky + -1
	*(*int32)(unsafe.Add(a, uint32(pv))) = Kz
	if Kz != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, pv)
	a = m.M
fz:
	KA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = KA
	am3 = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(am3)+uint32(_consts[91])))
	pw = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	am4 = *(*int32)(unsafe.Add(a, uint32(pw)+4))
	KC = *(*int32)(unsafe.Add(a, uint32(am4)+72))
	if KC == KA {
		goto oJ
	}
	am5 = m.T0[KC].(func(*base.Module, int32, int32) int32)(m, pw, KB)
	a = m.M
	px = am5
oK:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = px
	KD = 832
	if px != 0 {
		goto oL
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = KD
	goto a
oJ:
	am6 = m.Env.PyObject_GetAttr(m, pw, KB)
	a = m.M
	px = am6
	goto oK
oL:
	py = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	KE = *(*int32)(unsafe.Add(a, uint32(py)))
	if 1073741823 < KE {
		goto fA
	}
	KF = KE + -1
	*(*int32)(unsafe.Add(a, uint32(py))) = KF
	if KF != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, py)
	a = m.M
fA:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = pz
	am7 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = am7
	am8 = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = am8
	am9 = m.G1
	ana = *(*int32)(unsafe.Add(a, uint32(am9)+uint32(_consts[93])))
	anb = m.Env.PyObject_VectorcallMethod(m, ana, b+944, int32(-2147483646), pz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = anb
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if f6 == pz {
		goto bq
	}
	KG = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < KG {
		goto bq
	}
	KH = KG + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = KH
	if KH != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	pA = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	KI = *(*int32)(unsafe.Add(a, uint32(pA)))
	if 1073741823 < KI {
		goto fB
	}
	KJ = KI + -1
	*(*int32)(unsafe.Add(a, uint32(pA))) = KJ
	if KJ != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, pA)
	a = m.M
fB:
	KK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = KK
	pB = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	KL = *(*int32)(unsafe.Add(a, uint32(pB)))
	if 1073741823 < KL {
		goto fC
	}
	KM = KL + -1
	*(*int32)(unsafe.Add(a, uint32(pB))) = KM
	if KM != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, pB)
	a = m.M
fC:
	KN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = KN
	f7 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if f7 == KN {
		e = l0
		f = l1
		d = b
		g = KK
		h = KD
		goto a
	}
	KO = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < KO {
		goto fD
	}
	KP = KO + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = KP
	if KP != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
fD:
	pC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = pC
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = pC
	KQ = m.G1
	anc = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[0])))
	pD = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[108])))
	and = *(*int32)(unsafe.Add(a, uint32(pD)+12))
	f8 = m.Env.X_PyDict_GetItem_KnownHash(m, anc, pD, and)
	a = m.M
	if f8 == pC {
		goto oM
	}
	KR = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < KR {
		goto oN
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = KR + 1
oN:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = f8
oO:
	anh = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(anh)+uint32(_consts[109])))
	pE = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ani = *(*int32)(unsafe.Add(a, uint32(pE)+4))
	KW = *(*int32)(unsafe.Add(a, uint32(ani)+72))
	if KW == 0 {
		goto oP
	}
	anj = m.T0[KW].(func(*base.Module, int32, int32) int32)(m, pE, KV)
	a = m.M
	pF = anj
oQ:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = pF
	pG = 833
	if pF != 0 {
		goto oR
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = pG
	goto a
oM:
	KS = m.Env.PyErr_Occurred(m)
	a = m.M
	if KS == 0 {
		goto fE
	}
	ane = m.G20
	anf = *(*int32)(unsafe.Add(a, uint32(ane)))
	ang = m.Env.PyErr_GivenExceptionMatches(m, KS, anf)
	a = m.M
	if ang != 0 {
		goto oS
	}
	KT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = KT
	e = l0
	f = l1
	d = b
	g = KT
	h = 833
	goto a
fE:
	KU = Fn6258(m, pD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = KU
	if KU != 0 {
		goto oO
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = 833
	goto a
oS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto fE
oP:
	ank = m.Env.PyObject_GetAttr(m, pE, KV)
	a = m.M
	pF = ank
	goto oQ
oR:
	pH = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	anl = *(*int32)(unsafe.Add(a, uint32(pH)+4))
	anm = m.G32
	if anl == anm {
		goto oT
	}
	f9 = b + 948
	ga = -2147483647
br:
	ann = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = ann
	ano = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = ano
	anp = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	K1 = 0
	anq = Fn6235(m, anp, f9, ga, K1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = anq
	gb = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if gb == K1 {
		goto bs
	}
	K2 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < K2 {
		goto bs
	}
	K3 = K2 + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = K3
	if K3 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	pN = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	K4 = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 1073741823 < K4 {
		goto fF
	}
	K5 = K4 + -1
	*(*int32)(unsafe.Add(a, uint32(pN))) = K5
	if K5 != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, pN)
	a = m.M
fF:
	K6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = K6
	pO = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	K7 = *(*int32)(unsafe.Add(a, uint32(pO)))
	if 1073741823 < K7 {
		goto fG
	}
	K8 = K7 + -1
	*(*int32)(unsafe.Add(a, uint32(pO))) = K8
	if K8 != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, pO)
	a = m.M
fG:
	K9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = K9
	aY = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if aY == K9 {
		e = l0
		f = l1
		d = b
		g = K6
		h = pG
		goto a
	}
	anr = m.G26
	if aY == anr {
		goto fH
	}
	ans = m.G14
	if aY == ans {
		goto fH
	}
	ant = m.G5
	if aY != ant {
		goto oU
	}
fH:
	anu = m.G26
	gc = aY
	Lc = base.B2i32(aY != anu)
oV:
	Ld = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < Ld {
		goto fI
	}
	Le = Ld + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = Le
	if Le != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
fI:
	Lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Lf
	if Lc == Lf {
		r = l0
		u = l1
		i = b
		goto f
	}
	Lg = m.G1
	Lh = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[110])))
	Li = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[11])))
	pP = *(*int32)(unsafe.Add(a, uint32(c)+120))
	anw = *(*int32)(unsafe.Add(a, uint32(pP)+4))
	Lj = *(*int32)(unsafe.Add(a, uint32(anw)+76))
	if Lj == 0 {
		goto oW
	}
	anx = m.T0[Lj].(func(*base.Module, int32, int32, int32) int32)(m, pP, Li, Lh)
	a = m.M
	Lk = anx
oX:
	pQ = 0
	if pQ <= Lk {
		goto oY
	}
	e = l0
	f = l1
	d = b
	g = pQ
	h = 834
	goto a
oT:
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = pI
	pJ = *(*int32)(unsafe.Add(a, uint32(pH)+8))
	KX = *(*int32)(unsafe.Add(a, uint32(pI)))
	if 1073741823 < KX {
		goto oZ
	}
	*(*int32)(unsafe.Add(a, uint32(pI))) = KX + 1
oZ:
	KY = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if 1073741823 < KY {
		goto o0
	}
	*(*int32)(unsafe.Add(a, uint32(pJ))) = KY + 1
o0:
	pK = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = pJ
	pL = 2
	pM = b + 944
	KZ = *(*int32)(unsafe.Add(a, uint32(pK)))
	if 1073741823 < KZ {
		f9 = pM
		ga = pL
		goto br
	}
	K0 = KZ + -1
	*(*int32)(unsafe.Add(a, uint32(pK))) = K0
	if K0 != 0 {
		f9 = pM
		ga = pL
		goto br
	}
	m.Env.X_Py_Dealloc(m, pK)
	a = m.M
	f9 = pM
	ga = pL
	goto br
oU:
	La = 0
	Lb = m.Env.PyObject_IsTrue(m, aY)
	a = m.M
	if Lb < La {
		e = l0
		f = l1
		d = b
		g = La
		h = pG
		goto a
	}
	anv = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	gc = anv
	Lc = base.B2i32(Lb == 0)
	goto oV
oW:
	anz = m.Env.PyObject_SetAttr(m, pP, Li, Lh)
	a = m.M
	Lk = anz
	goto oX
oY:
	anA = m.G1
	Ll = *(*int32)(unsafe.Add(a, uint32(anA)+uint32(_consts[109])))
	pR = *(*int32)(unsafe.Add(a, uint32(c)+120))
	anB = *(*int32)(unsafe.Add(a, uint32(pR)+4))
	Lm = *(*int32)(unsafe.Add(a, uint32(anB)+72))
	if Lm == 0 {
		goto o1
	}
	anC = m.T0[Lm].(func(*base.Module, int32, int32) int32)(m, pR, Ll)
	a = m.M
	gd = anC
o2:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = gd
	Ln = 835
	if gd == 0 {
		e = l0
		f = l1
		d = b
		g = pQ
		h = Ln
		goto a
	}
	Lo = 0
	anE = m.G1
	anF = *(*int32)(unsafe.Add(a, uint32(anE)+uint32(_consts[111])))
	Lp = Fn6759(m, gd, anF)
	a = m.M
	if Lp < Lo {
		e = l0
		f = l1
		d = b
		g = Lo
		h = Ln
		goto a
	}
	pS = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Lq = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 1073741823 < Lq {
		goto fJ
	}
	Lr = Lq + -1
	*(*int32)(unsafe.Add(a, uint32(pS))) = Lr
	if Lr != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, pS)
	a = m.M
fJ:
	Ls = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Ls
	if Lp == Ls {
		r = l0
		u = l1
		i = b
		goto f
	}
	anG = m.G1
	Lt = *(*int32)(unsafe.Add(a, uint32(anG)+uint32(_consts[12])))
	pT = *(*int32)(unsafe.Add(a, uint32(c)+120))
	anH = *(*int32)(unsafe.Add(a, uint32(pT)+4))
	Lu = *(*int32)(unsafe.Add(a, uint32(anH)+72))
	if Lu == 0 {
		goto o3
	}
	anI = m.T0[Lu].(func(*base.Module, int32, int32) int32)(m, pT, Lt)
	a = m.M
	ge = anI
o4:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = ge
	Lv = 836
	if ge != 0 {
		goto o5
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = Lv
	goto a
o1:
	anD = m.Env.PyObject_GetAttr(m, pR, Ll)
	a = m.M
	gd = anD
	goto o2
o3:
	anJ = m.Env.PyObject_GetAttr(m, pT, Lt)
	a = m.M
	ge = anJ
	goto o4
o5:
	Lw = 0
	Lx = m.G1
	anK = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[112])))
	anL = *(*int32)(unsafe.Add(a, uint32(Lx)+uint32(_consts[113])))
	anM = m.Env.PyObject_SetItem(m, ge, anK, anL)
	a = m.M
	if anM < Lw {
		e = l0
		f = l1
		d = b
		g = Lw
		h = Lv
		goto a
	}
	pU = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Ly = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < Ly {
		goto fK
	}
	Lz = Ly + -1
	*(*int32)(unsafe.Add(a, uint32(pU))) = Lz
	if Lz != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	r = l0
	u = l1
	i = b
	goto f
g4:
	anS = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if anS == 0 {
		LB = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+768)) = LB + 11158
		anT = m.G43
		anU = *(*int32)(unsafe.Add(a, uint32(anT)))
		anV = m.Env.PyErr_Format(m, anU, LB+10711, b+768)
		a = m.M
		goto b5
	}
	anW = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	anX = m.G32
	if anW == anX {
		goto o6
	}
	gg = b + 948
	gh = -2147483648
bt:
	anY = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = anY
	anZ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = anZ
	an0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	an1 = *(*int32)(unsafe.Add(a, uint32(an0)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = an1
	an2 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(an2)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = cU
	if cU == 0 {
		goto ab
	}
	LG = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < LG {
		LH = cU
		goto o7
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = LG + 1
	an3 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	LH = an3
o7:
	an4 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	an5 = m.Env.PyObject_Vectorcall(m, an4, gg, gh, LH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = an5
	gi = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if gi == 0 {
		goto bu
	}
	LI = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < LI {
		goto bu
	}
	LJ = LI + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = LJ
	if LJ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	LK = *(*int32)(unsafe.Add(a, uint32(p0)))
	if 1073741823 < LK {
		goto fL
	}
	LL = LK + -1
	*(*int32)(unsafe.Add(a, uint32(p0))) = LL
	if LL != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, p0)
	a = m.M
fL:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	LM = *(*int32)(unsafe.Add(a, uint32(p1)))
	if 1073741823 < LM {
		goto fM
	}
	LN = LM + -1
	*(*int32)(unsafe.Add(a, uint32(p1))) = LN
	if LN != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, p1)
	a = m.M
fM:
	LO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = LO
	LP = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if LP == LO {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = LP
	p2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = p2
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = p2
	LQ = m.G1
	an6 = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[0])))
	p3 = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[88])))
	an7 = *(*int32)(unsafe.Add(a, uint32(p3)+12))
	gj = m.Env.X_PyDict_GetItem_KnownHash(m, an6, p3, an7)
	a = m.M
	if gj == p2 {
		goto o8
	}
	LR = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < LR {
		goto o9
	}
	*(*int32)(unsafe.Add(a, uint32(gj))) = LR + 1
o9:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = gj
pa:
	p4 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = p4
	LU = 723
	if p4 != 0 {
		goto pb
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = LU
	goto a
o6:
	pV = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(gf)+8))
	LC = *(*int32)(unsafe.Add(a, uint32(pV)))
	if 1073741823 < LC {
		goto pc
	}
	*(*int32)(unsafe.Add(a, uint32(pV))) = LC + 1
pc:
	LD = *(*int32)(unsafe.Add(a, uint32(pW)))
	if 1073741823 < LD {
		goto pd
	}
	*(*int32)(unsafe.Add(a, uint32(pW))) = LD + 1
pd:
	pX = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = pW
	pY = 1
	pZ = b + 944
	LE = *(*int32)(unsafe.Add(a, uint32(pX)))
	if 1073741823 < LE {
		gg = pZ
		gh = pY
		goto bt
	}
	LF = LE + -1
	*(*int32)(unsafe.Add(a, uint32(pX))) = LF
	if LF != 0 {
		gg = pZ
		gh = pY
		goto bt
	}
	m.Env.X_Py_Dealloc(m, pX)
	a = m.M
	gg = pZ
	gh = pY
	goto bt
o8:
	LS = m.Env.PyErr_Occurred(m)
	a = m.M
	if LS == 0 {
		goto fN
	}
	an8 = m.G20
	an9 = *(*int32)(unsafe.Add(a, uint32(an8)))
	aoa = m.Env.PyErr_GivenExceptionMatches(m, LS, an9)
	a = m.M
	if aoa != 0 {
		goto pe
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
pf:
	o = l0
	p = l1
	j = b
	q = 721
	goto c
fN:
	LT = Fn6258(m, p3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = LT
	if LT != 0 {
		goto pa
	}
	goto pf
pe:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto fN
pb:
	LV = 0
	LW = m.G1
	aob = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[89])))
	aoc = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[114])))
	aod = m.Env.PyDict_SetItem(m, p4, aob, aoc)
	a = m.M
	if aod < LV {
		e = l0
		f = l1
		d = b
		g = LV
		h = LU
		goto a
	}
	LX = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = LX
	p5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = p5
	LY = *(*int32)(unsafe.Add(a, uint32(c)+124))
	aoe = m.G5
	if LY == aoe {
		aof = m.G1
		aog = m.G16
		aoh = *(*int32)(unsafe.Add(a, uint32(aog)))
		m.Env.PyErr_SetString(m, aoh, aof+67885)
		a = m.M
		e = l0
		f = l1
		d = b
		g = p5
		h = 724
		goto a
	}
	aoi = Fn6755(m, LX, LY)
	a = m.M
	if !(0 <= aoi) {
		e = l0
		f = l1
		d = b
		g = p5
		h = 724
		goto a
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	aoj = *(*int32)(unsafe.Add(a, uint32(p6)+4))
	aok = m.G32
	if aoj == aok {
		goto pg
	}
	gk = b + 948
	gl = -2147483647
bv:
	aol = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = aol
	aom = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = aom
	aon = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	aoo = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	aop = Fn6235(m, aon, gk, gl, aoo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = aop
	aoq = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Fn6160(m, aoq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = 0
	qc = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	Mc = *(*int32)(unsafe.Add(a, uint32(qc)))
	if 1073741823 < Mc {
		goto fO
	}
	Md = Mc + -1
	*(*int32)(unsafe.Add(a, uint32(qc))) = Md
	if Md != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, qc)
	a = m.M
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	qd = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Me = *(*int32)(unsafe.Add(a, uint32(qd)))
	if 1073741823 < Me {
		goto fP
	}
	Mf = Me + -1
	*(*int32)(unsafe.Add(a, uint32(qd))) = Mf
	if Mf != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, qd)
	a = m.M
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = 0
	Mg = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if Mg != 0 {
		goto ph
	}
	aB = l0
	a8 = l1
	P = b
	a9 = 721
	goto j
pg:
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = p7
	p8 = *(*int32)(unsafe.Add(a, uint32(p6)+8))
	LZ = *(*int32)(unsafe.Add(a, uint32(p7)))
	if 1073741823 < LZ {
		goto pi
	}
	*(*int32)(unsafe.Add(a, uint32(p7))) = LZ + 1
pi:
	L0 = *(*int32)(unsafe.Add(a, uint32(p8)))
	if 1073741823 < L0 {
		goto pj
	}
	*(*int32)(unsafe.Add(a, uint32(p8))) = L0 + 1
pj:
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = p8
	qa = 2
	qb = b + 944
	Ma = *(*int32)(unsafe.Add(a, uint32(p9)))
	if 1073741823 < Ma {
		gk = qb
		gl = qa
		goto bv
	}
	Mb = Ma + -1
	*(*int32)(unsafe.Add(a, uint32(p9))) = Mb
	if Mb != 0 {
		gk = qb
		gl = qa
		goto bv
	}
	m.Env.X_Py_Dealloc(m, p9)
	a = m.M
	gk = qb
	gl = qa
	goto bv
ph:
	qe = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = Mg
	Mh = *(*int32)(unsafe.Add(a, uint32(qe)))
	if 1073741823 < Mh {
		goto fQ
	}
	Mi = Mh + -1
	*(*int32)(unsafe.Add(a, uint32(qe))) = Mi
	if Mi != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, qe)
	a = m.M
fQ:
	Mj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Mj
	aor = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(aor)+uint32(_consts[12])))
	qf = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aos = *(*int32)(unsafe.Add(a, uint32(qf)+4))
	Ml = *(*int32)(unsafe.Add(a, uint32(aos)+72))
	if Ml == Mj {
		goto pk
	}
	aot = m.T0[Ml].(func(*base.Module, int32, int32) int32)(m, qf, Mk)
	a = m.M
	gm = aot
pl:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = gm
	Mm = 726
	if gm != 0 {
		goto pm
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = Mm
	goto a
pk:
	aou = m.Env.PyObject_GetAttr(m, qf, Mk)
	a = m.M
	gm = aou
	goto pl
pm:
	Mn = 0
	Mo = m.G1
	aov = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[115])))
	aow = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[116])))
	aox = m.Env.PyObject_SetItem(m, gm, aov, aow)
	a = m.M
	if aox < Mn {
		e = l0
		f = l1
		d = b
		g = Mn
		h = Mm
		goto a
	}
	qg = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Mp = *(*int32)(unsafe.Add(a, uint32(qg)))
	if 1073741823 < Mp {
		goto fR
	}
	Mq = Mp + -1
	*(*int32)(unsafe.Add(a, uint32(qg))) = Mq
	if Mq != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, qg)
	a = m.M
fR:
	Mr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Mr
	aoy = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(aoy)+uint32(_consts[12])))
	qh = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aoz = *(*int32)(unsafe.Add(a, uint32(qh)+4))
	Mt = *(*int32)(unsafe.Add(a, uint32(aoz)+72))
	if Mt == Mr {
		goto pn
	}
	aoA = m.T0[Mt].(func(*base.Module, int32, int32) int32)(m, qh, Ms)
	a = m.M
	gn = aoA
po:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = gn
	Mu = 728
	if gn != 0 {
		goto pp
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = Mu
	goto a
pn:
	aoB = m.Env.PyObject_GetAttr(m, qh, Ms)
	a = m.M
	gn = aoB
	goto po
pp:
	Mv = 0
	Mw = m.G1
	aoC = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[117])))
	aoD = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[118])))
	aoE = m.Env.PyObject_SetItem(m, gn, aoC, aoD)
	a = m.M
	if aoE < Mv {
		e = l0
		f = l1
		d = b
		g = Mv
		h = Mu
		goto a
	}
	qi = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Mx = *(*int32)(unsafe.Add(a, uint32(qi)))
	if 1073741823 < Mx {
		goto fS
	}
	My = Mx + -1
	*(*int32)(unsafe.Add(a, uint32(qi))) = My
	if My != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, qi)
	a = m.M
fS:
	Mz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Mz
	aoF = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(aoF)+uint32(_consts[12])))
	qj = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aoG = *(*int32)(unsafe.Add(a, uint32(qj)+4))
	MB = *(*int32)(unsafe.Add(a, uint32(aoG)+72))
	if MB == Mz {
		goto pq
	}
	aoH = m.T0[MB].(func(*base.Module, int32, int32) int32)(m, qj, MA)
	a = m.M
	bC = aoH
pr:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = bC
	qk = 0
	aZ = 729
	if bC == qk {
		e = l0
		f = l1
		d = b
		g = qk
		h = aZ
		goto a
	}
	aoJ = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(aoJ)+uint32(_consts[91])))
	aoK = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	MD = *(*int32)(unsafe.Add(a, uint32(aoK)+72))
	if MD == 0 {
		goto ps
	}
	aoL = m.T0[MD].(func(*base.Module, int32, int32) int32)(m, bC, MC)
	a = m.M
	ql = aoL
pt:
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = ql
	if ql == 0 {
		e = l0
		f = l1
		d = b
		g = qk
		h = aZ
		goto a
	}
	qm = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	ME = *(*int32)(unsafe.Add(a, uint32(qm)))
	if 1073741823 < ME {
		goto fT
	}
	MF = ME + -1
	*(*int32)(unsafe.Add(a, uint32(qm))) = MF
	if MF != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, qm)
	a = m.M
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	qn = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = qn
	MG = *(*int32)(unsafe.Add(a, uint32(qn)))
	if 1073741823 < MG {
		goto pu
	}
	*(*int32)(unsafe.Add(a, uint32(qn))) = MG + 1
pu:
	gp = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if gp != 0 {
		goto pv
	}
	MH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+784)) = MH + 11158
	aoN = m.G43
	aoO = *(*int32)(unsafe.Add(a, uint32(aoN)))
	aoP = m.Env.PyErr_Format(m, aoO, MH+10711, b+784)
	a = m.M
	e = l0
	f = l1
	d = b
	g = 0
	h = aZ
	goto a
pq:
	aoI = m.Env.PyObject_GetAttr(m, qj, MA)
	a = m.M
	bC = aoI
	goto pr
ps:
	aoM = m.Env.PyObject_GetAttr(m, bC, MC)
	a = m.M
	ql = aoM
	goto pt
pv:
	aoQ = m.G1
	MI = *(*int32)(unsafe.Add(a, uint32(aoQ)+uint32(_consts[92])))
	aoR = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	MJ = *(*int32)(unsafe.Add(a, uint32(aoR)+72))
	if MJ == 0 {
		goto pw
	}
	aoS = m.T0[MJ].(func(*base.Module, int32, int32) int32)(m, gp, MI)
	a = m.M
	bD = aoS
px:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = bD
	qo = 0
	if bD == qo {
		e = l0
		f = l1
		d = b
		g = qo
		h = aZ
		goto a
	}
	aoU = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(aoU)+uint32(_consts[12])))
	aoV = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	ML = *(*int32)(unsafe.Add(a, uint32(aoV)+72))
	if ML == 0 {
		goto py
	}
	aoW = m.T0[ML].(func(*base.Module, int32, int32) int32)(m, bD, MK)
	a = m.M
	qp = aoW
pz:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = qp
	if qp == 0 {
		e = l0
		f = l1
		d = b
		g = qo
		h = aZ
		goto a
	}
	qq = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	MM = *(*int32)(unsafe.Add(a, uint32(qq)))
	if 1073741823 < MM {
		goto fU
	}
	MN = MM + -1
	*(*int32)(unsafe.Add(a, uint32(qq))) = MN
	if MN != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, qq)
	a = m.M
fU:
	MO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = MO
	aoY = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(aoY)+uint32(_consts[91])))
	qr = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	aoZ = *(*int32)(unsafe.Add(a, uint32(qr)+4))
	MQ = *(*int32)(unsafe.Add(a, uint32(aoZ)+72))
	if MQ == MO {
		goto pA
	}
	ao0 = m.T0[MQ].(func(*base.Module, int32, int32) int32)(m, qr, MP)
	a = m.M
	qs = ao0
pB:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = qs
	if qs != 0 {
		goto pC
	}
	e = l0
	f = l1
	d = b
	g = 0
	h = aZ
	goto a
pw:
	aoT = m.Env.PyObject_GetAttr(m, gp, MI)
	a = m.M
	bD = aoT
	goto px
py:
	aoX = m.Env.PyObject_GetAttr(m, bD, MK)
	a = m.M
	qp = aoX
	goto pz
pA:
	ao1 = m.Env.PyObject_GetAttr(m, qr, MP)
	a = m.M
	qs = ao1
	goto pB
pC:
	qt = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	MR = *(*int32)(unsafe.Add(a, uint32(qt)))
	if 1073741823 < MR {
		goto fV
	}
	MS = MR + -1
	*(*int32)(unsafe.Add(a, uint32(qt))) = MS
	if MS != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, qt)
	a = m.M
fV:
	qu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = qu
	ao2 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = ao2
	ao3 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = ao3
	ao4 = m.G1
	ao5 = *(*int32)(unsafe.Add(a, uint32(ao4)+uint32(_consts[93])))
	ao6 = m.Env.PyObject_VectorcallMethod(m, ao5, b+944, int32(-2147483646), qu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = ao6
	ao7 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	Fn6160(m, ao7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = qu
	qv = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	MT = *(*int32)(unsafe.Add(a, uint32(qv)))
	if 1073741823 < MT {
		goto fW
	}
	MU = MT + -1
	*(*int32)(unsafe.Add(a, uint32(qv))) = MU
	if MU != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, qv)
	a = m.M
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = 0
	qw = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	MV = *(*int32)(unsafe.Add(a, uint32(qw)))
	if 1073741823 < MV {
		goto fX
	}
	MW = MV + -1
	*(*int32)(unsafe.Add(a, uint32(qw))) = MW
	if MW != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, qw)
	a = m.M
fX:
	qx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = qx
	gq = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if gq == qx {
		e = l0
		f = l1
		d = b
		g = qx
		h = aZ
		goto a
	}
	MX = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < MX {
		goto fY
	}
	MY = MX + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = MY
	if MY != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
fY:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	r = l0
	u = l1
	i = b
	goto f
g0:
	MZ = 0
	M0 = m.Env.PyObject_IsTrue(m, cV)
	a = m.M
	if MZ <= M0 {
		M1 = M0
		goto g1
	}
	e = r
	f = u
	d = i
	g = MZ
	h = 837
	goto a
g2:
	apD = m.G1
	apE = *(*int32)(unsafe.Add(a, uint32(apD)+uint32(_consts[20])))
	if apE == 0 {
		goto fZ
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	apF = m.G26
	if cZ == apF {
		goto f0
	}
	apG = m.G14
	if cZ == apG {
		goto f0
	}
	apH = m.G5
	if cZ != apH {
		goto pD
	}
f0:
	apI = m.G26
	Nz = base.B2i32(cZ == apI)
pE:
	if Nz != 0 {
		goto fZ
	}
	gx = 0
	apJ = m.G12
	apK = *(*int32)(unsafe.Add(a, uint32(apJ)))
	Fn6291(m, apK, gx, gx, gx)
	a = m.M
	e = r
	f = u
	d = i
	g = gx
	h = 847
	goto a
g3:
	apg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	M4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < M4 {
		goto f1
	}
	M5 = M4 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = M5
	if M5 != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
f1:
	*(*int32)(unsafe.Add(a, uint32(i)+1080)) = 0
	if apg != bE {
		goto pF
	}
	M6 = m.G5
	M7 = *(*int32)(unsafe.Add(a, uint32(M6)))
	if 1073741823 < M7 {
		gr = M6
		goto bw
	}
	M8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(M8))) = M7 + 1
	gr = M8
bw:
	*(*int32)(unsafe.Add(a, uint32(i)+1068)) = gr
	qA = *(*int32)(unsafe.Add(a, uint32(i)+1072))
	api = *(*int32)(unsafe.Add(a, uint32(qA)+4))
	apj = m.G32
	if api == apj {
		goto pG
	}
	gs = i + 944 | 4
	gt = -2147483647
bx:
	apk = *(*int32)(unsafe.Add(a, uint32(i)+1024))
	*(*int32)(unsafe.Add(a, uint32(i)+944)) = apk
	apl = *(*int32)(unsafe.Add(a, uint32(i)+1068))
	*(*int32)(unsafe.Add(a, uint32(i)+952)) = apl
	apm = *(*int32)(unsafe.Add(a, uint32(c)+76))
	*(*int32)(unsafe.Add(a, uint32(i)+948)) = apm
	apn = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(i)+956)) = apn
	apo = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(apo)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(i)+1080)) = cW
	if cW == 0 {
		goto pH
	}
	Ne = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < Ne {
		Nf = cW
		goto pI
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = Ne + 1
	app = *(*int32)(unsafe.Add(a, uint32(i)+1080))
	Nf = app
pI:
	apq = *(*int32)(unsafe.Add(a, uint32(i)+1072))
	apr = m.Env.PyObject_Vectorcall(m, apq, gs, gt, Nf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+1076)) = apr
	aps = *(*int32)(unsafe.Add(a, uint32(i)+1024))
	Fn6160(m, aps)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+1024)) = 0
	qG = *(*int32)(unsafe.Add(a, uint32(i)+1068))
	Ng = *(*int32)(unsafe.Add(a, uint32(qG)))
	if 1073741823 < Ng {
		goto f2
	}
	Nh = Ng + -1
	*(*int32)(unsafe.Add(a, uint32(qG))) = Nh
	if Nh != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, qG)
	a = m.M
f2:
	*(*int32)(unsafe.Add(a, uint32(i)+1068)) = 0
	qH = *(*int32)(unsafe.Add(a, uint32(i)+1080))
	Ni = *(*int32)(unsafe.Add(a, uint32(qH)))
	if 1073741823 < Ni {
		goto f3
	}
	Nj = Ni + -1
	*(*int32)(unsafe.Add(a, uint32(qH))) = Nj
	if Nj != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, qH)
	a = m.M
f3:
	*(*int32)(unsafe.Add(a, uint32(i)+1080)) = 0
	qI = *(*int32)(unsafe.Add(a, uint32(i)+1072))
	Nk = *(*int32)(unsafe.Add(a, uint32(qI)))
	if 1073741823 < Nk {
		goto f4
	}
	Nl = Nk + -1
	*(*int32)(unsafe.Add(a, uint32(qI))) = Nl
	if Nl != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, qI)
	a = m.M
f4:
	*(*int32)(unsafe.Add(a, uint32(i)+1072)) = 0
	Nm = *(*int32)(unsafe.Add(a, uint32(i)+1076))
	if Nm != 0 {
		goto pJ
	}
pH:
	e = r
	f = u
	d = i
	g = 0
	h = M3
	goto a
pF:
	qz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	M9 = *(*int32)(unsafe.Add(a, uint32(qz)))
	if 1073741823 < M9 {
		gr = qz
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(qz))) = M9 + 1
	aph = *(*int32)(unsafe.Add(a, uint32(c)+48))
	gr = aph
	goto bw
pG:
	qB = *(*int32)(unsafe.Add(a, uint32(qA)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+1024)) = qB
	qC = *(*int32)(unsafe.Add(a, uint32(qA)+8))
	Na = *(*int32)(unsafe.Add(a, uint32(qB)))
	if 1073741823 < Na {
		goto pK
	}
	*(*int32)(unsafe.Add(a, uint32(qB))) = Na + 1
pK:
	Nb = *(*int32)(unsafe.Add(a, uint32(qC)))
	if 1073741823 < Nb {
		goto pL
	}
	*(*int32)(unsafe.Add(a, uint32(qC))) = Nb + 1
pL:
	qD = *(*int32)(unsafe.Add(a, uint32(i)+1072))
	*(*int32)(unsafe.Add(a, uint32(i)+1072)) = qC
	qE = 2
	qF = i + 944
	Nc = *(*int32)(unsafe.Add(a, uint32(qD)))
	if 1073741823 < Nc {
		gs = qF
		gt = qE
		goto bx
	}
	Nd = Nc + -1
	*(*int32)(unsafe.Add(a, uint32(qD))) = Nd
	if Nd != 0 {
		gs = qF
		gt = qE
		goto bx
	}
	m.Env.X_Py_Dealloc(m, qD)
	a = m.M
	gs = qF
	gt = qE
	goto bx
pJ:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = Nm
	Nn = 0
	*(*int32)(unsafe.Add(a, uint32(i)+1076)) = Nn
	*(*int32)(unsafe.Add(a, uint32(i)+1072)) = Nn
	apt = m.G1
	apu = *(*int32)(unsafe.Add(a, uint32(apt)+uint32(_consts[120])))
	cX = Fn6228(m, apu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+1080)) = cX
	if cX == 0 {
		o = r
		p = u
		j = i
		q = 843
		goto c
	}
	apv = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	apw = m.G32
	if apv == apw {
		goto pM
	}
	gu = i + 948
	gv = -2147483647
by:
	apx = *(*int32)(unsafe.Add(a, uint32(i)+1072))
	*(*int32)(unsafe.Add(a, uint32(i)+944)) = apx
	apy = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(i)+948)) = apy
	apz = *(*int32)(unsafe.Add(a, uint32(i)+1080))
	Ns = 0
	apA = Fn6235(m, apz, gu, gv, Ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+1076)) = apA
	apB = *(*int32)(unsafe.Add(a, uint32(i)+1072))
	Fn6160(m, apB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+1072)) = Ns
	qO = *(*int32)(unsafe.Add(a, uint32(i)+1080))
	Nt = *(*int32)(unsafe.Add(a, uint32(qO)))
	if 1073741823 < Nt {
		goto f5
	}
	Nu = Nt + -1
	*(*int32)(unsafe.Add(a, uint32(qO))) = Nu
	if Nu != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, qO)
	a = m.M
f5:
	*(*int32)(unsafe.Add(a, uint32(i)+1080)) = 0
	gw = *(*int32)(unsafe.Add(a, uint32(i)+1076))
	if gw != 0 {
		goto pN
	}
	aB = r
	a8 = u
	P = i
	a9 = 843
	goto j
pM:
	qJ = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+1072)) = qJ
	qK = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	No = *(*int32)(unsafe.Add(a, uint32(qJ)))
	if 1073741823 < No {
		goto pO
	}
	*(*int32)(unsafe.Add(a, uint32(qJ))) = No + 1
pO:
	Np = *(*int32)(unsafe.Add(a, uint32(qK)))
	if 1073741823 < Np {
		goto pP
	}
	*(*int32)(unsafe.Add(a, uint32(qK))) = Np + 1
pP:
	qL = *(*int32)(unsafe.Add(a, uint32(i)+1080))
	*(*int32)(unsafe.Add(a, uint32(i)+1080)) = qK
	qM = 2
	qN = i + 944
	Nq = *(*int32)(unsafe.Add(a, uint32(qL)))
	if 1073741823 < Nq {
		gu = qN
		gv = qM
		goto by
	}
	Nr = Nq + -1
	*(*int32)(unsafe.Add(a, uint32(qL))) = Nr
	if Nr != 0 {
		gu = qN
		gv = qM
		goto by
	}
	m.Env.X_Py_Dealloc(m, qL)
	a = m.M
	gu = qN
	gv = qM
	goto by
pN:
	Nv = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < Nv {
		goto f6
	}
	Nw = Nv + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = Nw
	if Nw != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
f6:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(i)+1076)) = cY
	apC = *(*int32)(unsafe.Add(a, uint32(c)+156))
	Fn6291(m, apC, cY, cY, cY)
	a = m.M
	e = r
	f = u
	d = i
	g = cY
	h = 844
	goto a
fZ:
	gy = *(*int32)(unsafe.Add(a, uint32(i)+1084))
	qP = *(*int32)(unsafe.Add(a, uint32(c)+120))
	NA = *(*int32)(unsafe.Add(a, uint32(qP)))
	if 1073741823 < NA {
		NB = qP
		goto pQ
	}
	*(*int32)(unsafe.Add(a, uint32(qP))) = NA + 1
	apL = *(*int32)(unsafe.Add(a, uint32(c)+120))
	NB = apL
pQ:
	*(*int32)(unsafe.Add(a, uint32(i)+1084)) = NB
	if gy == 0 {
		ba = r
		b0 = i
		goto m
	}
	NC = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < NC {
		ba = r
		b0 = i
		goto m
	}
	ND = NC + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = ND
	if ND != 0 {
		ba = r
		b0 = i
		goto m
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
	ba = r
	b0 = i
	goto m
pD:
	Nx = 0
	Ny = m.Env.PyObject_IsTrue(m, cZ)
	a = m.M
	if Nx <= Ny {
		Nz = Ny
		goto pE
	}
	e = r
	f = u
	d = i
	g = Nx
	h = 847
	goto a
f7:
	an = l1
	az = 0
	aA = 518
	goto E
gW:
	N9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if N9 == 0 {
		goto pR
	}
	apP = m.G20
	apQ = *(*int32)(unsafe.Add(a, uint32(apP)))
	apR = m.Env.PyErr_GivenExceptionMatches(m, N9, apQ)
	a = m.M
	if apR == 0 {
		goto f7
	}
	m.Env.PyErr_Clear(m)
	a = m.M
pR:
	Oa = Fn6258(m, qT)
	a = m.M
	if Oa == 0 {
		goto f7
	}
	ai = Oa
	goto b3
gX:
	apV = m.Env.PyObject_GetAttr(m, ai, Ob)
	a = m.M
	qU = apV
	goto gY
gZ:
	Od = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Od {
		goto f8
	}
	Oe = Od + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Oe
	if Oe != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
f8:
	N = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	z = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if N == z {
		bG = z
		gM = 1
		goto bz
	}
	apW = *(*int32)(unsafe.Add(a, uint32(N)+4))
	apX = *(*int32)(unsafe.Add(a, uint32(apW)+84))
	if -1 < apX {
		goto bA
	}
	apY = int32(*(*uint8)(unsafe.Add(a, uint32(N)+87)))
	if apY&64 == 0 {
		goto bA
	}
	apZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	Of = *(*int32)(unsafe.Add(a, uint32(apZ)+84))
	if -1 < Of {
		goto f9
	}
	ap0 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+87)))
	if ap0&64 == 0 {
		goto f9
	}
	Og = 1
	if N == z {
		c2 = Og
		goto x
	}
	qV = *(*int32)(unsafe.Add(a, uint32(N)+172))
	if qV == 0 {
		goto pS
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(qV)+8))
	if 1 <= Oh {
		goto pT
	}
	Ol = 0
pU:
	bG = z
	gM = Ol
bz:
	Ot = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < Ot {
		goto ga
	}
	Ou = Ot + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = Ou
	if Ou != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
ga:
	Ov = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = Ov
	bH = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	gO = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if gO == Ov {
		goto gb
	}
	aqa = *(*int32)(unsafe.Add(a, uint32(gO)+20))
	if aqa == bH {
		goto gb
	}
	aqb = m.Env.PyException_SetTraceback(m, gO, bH)
	a = m.M
gb:
	gP = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = gO
	if gP == 0 {
		goto bB
	}
	Ow = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < Ow {
		goto bB
	}
	Ox = Ow + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = Ox
	if Ox != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
bB:
	if gN == 0 {
		goto bC
	}
	Oy = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < Oy {
		goto bC
	}
	Oz = Oy + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = Oz
	if Oz != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
bC:
	if bH == 0 {
		goto bD
	}
	OA = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < OA {
		goto bD
	}
	OB = OA + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = OB
	if OB != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
bD:
	gQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = gQ
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = gQ
	if gM == gQ {
		goto pV
	}
	OC = m.G1
	Fn6255(m, OC+45947, ah, OC+2714)
	a = m.M
	Fn6697(m, l1, b+1080, b+1072, b+1068)
	a = m.M
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	OD = *(*int32)(unsafe.Add(a, uint32(q6)))
	if 1073741823 < OD {
		OE = q6
		goto pW
	}
	*(*int32)(unsafe.Add(a, uint32(q6))) = OD + 1
	aqc = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	OE = aqc
pW:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = OE
	OF = m.G1
	aqd = *(*int32)(unsafe.Add(a, uint32(OF)+uint32(_consts[0])))
	q7 = *(*int32)(unsafe.Add(a, uint32(OF)+uint32(_consts[3])))
	aqe = *(*int32)(unsafe.Add(a, uint32(q7)+12))
	c4 = m.Env.X_PyDict_GetItem_KnownHash(m, aqd, q7, aqe)
	a = m.M
	if c4 == 0 {
		goto pX
	}
	OG = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < OG {
		s = c4
		goto gc
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = OG + 1
	s = c4
gc:
	bI = 522
	v = m.Env.PyDict_New(m)
	a = m.M
	if v != 0 {
		goto pY
	}
	QM = s
	QN = bI
	QO = 0
pZ:
	a3 = 0
	a4 = QM
	a5 = QN
	a6 = QO
t:
	H = a3
	I = a4
	al = a5
	J = a6
	K = 0
i:
	bR = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = a7
	hj = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if hj == a7 {
		goto bE
	}
	QP = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < QP {
		goto bE
	}
	QQ = QP + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = QQ
	if QQ != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
bE:
	QR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = QR
	if H == QR {
		goto bF
	}
	QS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < QS {
		goto bF
	}
	QT = QS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = QT
	if QT != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bF:
	if I == 0 {
		goto bG
	}
	QU = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < QU {
		goto bG
	}
	QV = QU + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = QV
	if QV != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bG:
	if J == 0 {
		goto bH
	}
	QW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < QW {
		goto bH
	}
	QX = QW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = QX
	if QX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bH:
	if K == 0 {
		goto bI
	}
	QY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < QY {
		goto bI
	}
	QZ = QY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = QZ
	if QZ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bI:
	hk = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if hk == 0 {
		goto bJ
	}
	Q0 = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < Q0 {
		goto bJ
	}
	Q1 = Q0 + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = Q1
	if Q1 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
bJ:
	r3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = r3
	Q2 = *(*int32)(unsafe.Add(a, uint32(bR)+92))
	am = *(*int32)(unsafe.Add(a, uint32(Q2)))
	asd = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	*(*int32)(unsafe.Add(a, uint32(Q2))) = asd
	if am == r3 {
		goto p0
	}
	ase = m.G5
	if am != ase {
		goto p1
	}
p0:
	if am == 0 {
		goto bK
	}
	Q3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < Q3 {
		goto bK
	}
	Q4 = Q3 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = Q4
	if Q4 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bK:
	Q7 = 0
	bS = Q7
	bT = Q7
	r6 = r3
p2:
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = r6
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = bT
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = bS
	Fn6697(m, bR, b+1020, b+1016, b+1012)
	a = m.M
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Q8 = *(*int32)(unsafe.Add(a, uint32(r7)))
	if 1073741823 < Q8 {
		goto gd
	}
	Q9 = Q8 + -1
	*(*int32)(unsafe.Add(a, uint32(r7))) = Q9
	if Q9 != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, r7)
	a = m.M
gd:
	Ra = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Ra
	Rb = *(*int32)(unsafe.Add(a, uint32(bR)+92))
	hl = *(*int32)(unsafe.Add(a, uint32(Rb)))
	*(*int32)(unsafe.Add(a, uint32(Rb))) = r6
	if hl == Ra {
		goto bL
	}
	Rc = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < Rc {
		goto bL
	}
	Rd = Rc + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = Rd
	if Rd != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
bL:
	if bT == 0 {
		goto bM
	}
	Re = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Re {
		goto bM
	}
	Rf = Re + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = Rf
	if Rf != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bM:
	if bS == 0 {
		goto bN
	}
	Rg = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < Rg {
		goto bN
	}
	Rh = Rg + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = Rh
	if Rh != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bN:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+1012))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+1020))
	hn = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	if hn == 0 {
		goto ge
	}
	asf = *(*int32)(unsafe.Add(a, uint32(hn)+20))
	if asf == bU {
		goto ge
	}
	asg = m.Env.PyException_SetTraceback(m, hn, bU)
	a = m.M
ge:
	ho = *(*int32)(unsafe.Add(a, uint32(bR)+88))
	*(*int32)(unsafe.Add(a, uint32(bR)+88)) = hn
	if ho == 0 {
		goto bO
	}
	Ri = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < Ri {
		goto bO
	}
	Rj = Ri + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = Rj
	if Rj != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
bO:
	if hm == 0 {
		goto bP
	}
	Rk = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < Rk {
		goto bP
	}
	Rl = Rk + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = Rl
	if Rl != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
bP:
	if bU == 0 {
		goto bQ
	}
	Rm = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Rm {
		goto bQ
	}
	Rn = Rm + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = Rn
	if Rn != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bQ:
	r8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = r8
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = r8
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = r8
	bV = bR
	bW = b + 1004
	bX = b + 1000
	bY = b + 1008
	bZ = al
y:
	Ro = 0
	*(*int32)(unsafe.Add(a, uint32(bW))) = Ro
	*(*int32)(unsafe.Add(a, uint32(bY))) = Ro
	Rp = bV
	Rq = bX
	Rr = bZ
p3:
	Rs = 0
	*(*int32)(unsafe.Add(a, uint32(Rq))) = Rs
	an = Rp
	az = Rs
	aA = Rr
	goto E
bA:
	ap8 = m.Env.PyErr_GivenExceptionMatches(m, N, z)
	a = m.M
	ap9 = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	bG = ap9
	gM = ap8
	goto bz
f9:
	if Of&67108864 == 0 {
		goto bA
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 1 <= qZ {
		goto p4
	}
	q5 = 0
gf:
	bG = z
	gM = q5
	goto bz
x:
	Ol = c2
	goto pU
pS:
	qY = N
p5:
	if qY == 0 {
		goto p6
	}
	Ok = *(*int32)(unsafe.Add(a, uint32(qY)+128))
	if Ok != z {
		qY = Ok
		goto p5
	}
	c2 = Og
	goto x
pT:
	qW = qV + 16
	qX = Oh + -1
p7:
	Oi = *(*int32)(unsafe.Add(a, uint32(qW)))
	Oj = base.B2i32(Oi == z)
	if Oi == z {
		c2 = Oj
		goto x
	}
	if qX != 0 {
		qW = qW + 4
		qX = qX + -1
		goto p7
	}
	c2 = Oj
	goto x
p6:
	ap1 = m.G23
	c2 = base.B2i32(z == ap1)
	goto x
p4:
	q0 = z + 16
	Om = qZ
p8:
	ap2 = *(*int32)(unsafe.Add(a, uint32(q0)))
	if N == ap2 {
		goto p9
	}
	On = Om + -1
	if On != 0 {
		q0 = q0 + 4
		Om = On
		goto p8
	}
	q1 = 0
qa:
	bF = *(*int32)(unsafe.Add(a, uint32(z+16+q1<<2)))
	ap3 = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ap4 = *(*int32)(unsafe.Add(a, uint32(ap3)+84))
	if -1 < ap4 {
		goto z
	}
	ap5 = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+87)))
	if ap5&64 == 0 {
		goto z
	}
	gL = 1
	if N == bF {
		c3 = gL
		goto A
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(N)+172))
	if q2 == 0 {
		goto qb
	}
	Oo = *(*int32)(unsafe.Add(a, uint32(q2)+8))
	if Oo < 1 {
		goto z
	}
	q3 = q2 + 16
	Op = Oo
qc:
	ap6 = *(*int32)(unsafe.Add(a, uint32(q3)))
	if ap6 == bF {
		c3 = gL
		goto A
	}
	Oq = Op + -1
	if Oq == 0 {
		goto z
	}
	q3 = q3 + 4
	Op = Oq
	goto qc
p9:
	q5 = 1
	goto gf
A:
	q5 = c3
	goto gf
qd:
	c3 = 0
	goto A
z:
	Os = q1 + 1
	if Os != qZ {
		q1 = Os
		goto qa
	}
	goto qd
qb:
	q4 = N
qe:
	if q4 == 0 {
		goto qf
	}
	Or = *(*int32)(unsafe.Add(a, uint32(q4)+128))
	if Or != bF {
		q4 = Or
		goto qe
	}
	c3 = gL
	goto A
qf:
	ap7 = m.G23
	if bF == ap7 {
		c3 = gL
		goto A
	}
	goto z
bR:
	QM = 0
	QN = r1
	QO = r2
	goto pZ
gg:
	r1 = 519
	r2 = 0
	goto bR
gh:
	a3 = v
	a4 = s
	a5 = 523
	a6 = q8
	goto t
pV:
	gX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	gY = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = gY
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = gY
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = gY
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = gX
	if gX == gY {
		goto bS
	}
	rs = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = rs
	Pz = *(*int32)(unsafe.Add(a, uint32(rs)))
	if 1073741823 < Pz {
		goto qg
	}
	*(*int32)(unsafe.Add(a, uint32(rs))) = Pz + 1
qg:
	gZ = *(*int32)(unsafe.Add(a, uint32(gX)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = gZ
	if gZ == 0 {
		goto bS
	}
	PA = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < PA {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = PA + 1
bS:
	PB = m.G1
	aq6 = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[0])))
	rt = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[121])))
	aq7 = *(*int32)(unsafe.Add(a, uint32(rt)+12))
	c9 = m.Env.X_PyDict_GetItem_KnownHash(m, aq6, rt, aq7)
	a = m.M
	if c9 == 0 {
		goto qh
	}
	PC = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < PC {
		goto qi
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = PC + 1
qi:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = c9
	y = c9
qj:
	O = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	if O == y {
		bN = y
		g1 = 1
		goto bT
	}
	arb = *(*int32)(unsafe.Add(a, uint32(O)+4))
	arc = *(*int32)(unsafe.Add(a, uint32(arb)+84))
	if -1 < arc {
		goto bU
	}
	ard = int32(*(*uint8)(unsafe.Add(a, uint32(O)+87)))
	if ard&64 == 0 {
		goto bU
	}
	are = *(*int32)(unsafe.Add(a, uint32(y)+4))
	PE = *(*int32)(unsafe.Add(a, uint32(are)+84))
	if -1 < PE {
		goto gi
	}
	arf = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if arf&64 == 0 {
		goto gi
	}
	PF = 1
	if O == y {
		da = PF
		goto B
	}
	rv = *(*int32)(unsafe.Add(a, uint32(O)+172))
	if rv == 0 {
		goto qk
	}
	PG = *(*int32)(unsafe.Add(a, uint32(rv)+8))
	if 1 <= PG {
		goto ql
	}
	PK = 0
qm:
	bN = y
	g1 = PK
bT:
	PS = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < PS {
		goto gj
	}
	PT = PS + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = PT
	if PT != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
gj:
	PU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = PU
	bO = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if g3 == PU {
		goto gk
	}
	arp = *(*int32)(unsafe.Add(a, uint32(g3)+20))
	if arp == bO {
		goto gk
	}
	arq = m.Env.PyException_SetTraceback(m, g3, bO)
	a = m.M
gk:
	g4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g3
	if g4 == 0 {
		goto bV
	}
	PV = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < PV {
		goto bV
	}
	PW = PV + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = PW
	if PW != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
bV:
	if g2 == 0 {
		goto bW
	}
	PX = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < PX {
		goto bW
	}
	PY = PX + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = PY
	if PY != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
bW:
	if bO == 0 {
		goto bX
	}
	PZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < PZ {
		goto bX
	}
	P0 = PZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = P0
	if P0 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bX:
	dc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1072)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = dc
	if g1 == dc {
		goto qn
	}
	P1 = m.G1
	Fn6255(m, P1+45947, ah, P1+2714)
	a = m.M
	Fn6697(m, l1, b+1080, b+1072, b+1068)
	a = m.M
	P2 = m.Env.PyThreadState_Get(m)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	if g6 == 0 {
		goto gl
	}
	arr = *(*int32)(unsafe.Add(a, uint32(g6)+20))
	if arr == bP {
		goto gl
	}
	ars = m.Env.PyException_SetTraceback(m, g6, bP)
	a = m.M
gl:
	g7 = *(*int32)(unsafe.Add(a, uint32(P2)+88))
	*(*int32)(unsafe.Add(a, uint32(P2)+88)) = g6
	if g7 == 0 {
		goto bY
	}
	P3 = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < P3 {
		goto bY
	}
	P4 = P3 + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = P4
	if P4 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
bY:
	if g5 == 0 {
		goto bZ
	}
	P5 = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < P5 {
		goto bZ
	}
	P6 = P5 + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = P6
	if P6 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
bZ:
	g8 = 536
	g9 = b + 1068
	ha = b + 1072
	hb = b + 1080
	if bP == 0 {
		bV = l1
		bW = ha
		bX = g9
		bY = hb
		bZ = g8
		goto y
	}
	P7 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < P7 {
		bV = l1
		bW = ha
		bX = g9
		bY = hb
		bZ = g8
		goto y
	}
	P8 = P7 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = P8
	if P8 != 0 {
		bV = l1
		bW = ha
		bX = g9
		bY = hb
		bZ = g8
		goto y
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	bV = l1
	bW = ha
	bX = g9
	bY = hb
	bZ = g8
	goto y
pX:
	OH = m.Env.PyErr_Occurred(m)
	a = m.M
	if OH == 0 {
		goto qo
	}
	aqf = m.G20
	aqg = *(*int32)(unsafe.Add(a, uint32(aqf)))
	aqh = m.Env.PyErr_GivenExceptionMatches(m, OH, aqg)
	a = m.M
	if aqh == 0 {
		goto gg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
qo:
	OI = Fn6258(m, q7)
	a = m.M
	if OI == 0 {
		goto gg
	}
	s = OI
	goto gc
pY:
	q8 = 0
	OJ = m.G1
	aqi = *(*int32)(unsafe.Add(a, uint32(OJ)+uint32(_consts[122])))
	aqj = *(*int32)(unsafe.Add(a, uint32(OJ)+uint32(_consts[123])))
	aqk = m.Env.PyDict_SetItem(m, v, aqi, aqj)
	a = m.M
	if aqk < q8 {
		a3 = v
		a4 = s
		a5 = bI
		a6 = q8
		goto t
	}
	aql = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(aql)+uint32(_consts[124])))
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aqm = *(*int32)(unsafe.Add(a, uint32(q9)+4))
	OL = *(*int32)(unsafe.Add(a, uint32(aqm)+72))
	if OL == 0 {
		goto qp
	}
	aqn = m.T0[OL].(func(*base.Module, int32, int32) int32)(m, q9, OK)
	a = m.M
	ra = aqn
qq:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = ra
	if ra == 0 {
		goto gh
	}
	av = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if av == 0 {
		goto gh
	}
	aqp = m.G1
	rb = *(*int32)(unsafe.Add(a, uint32(aqp)+uint32(_consts[11])))
	OM = *(*int32)(unsafe.Add(a, uint32(rb)))
	if 1073741823 < OM {
		ON = rb
		goto qr
	}
	*(*int32)(unsafe.Add(a, uint32(rb))) = OM + 1
	aqq = m.G1
	aqr = *(*int32)(unsafe.Add(a, uint32(aqq)+uint32(_consts[11])))
	ON = aqr
qr:
	aqs = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = aqs
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = ON
	rc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = rc
	aqt = m.G1
	aqu = *(*int32)(unsafe.Add(a, uint32(aqt)+uint32(_consts[125])))
	aqv = m.Env.PyDict_SetItem(m, v, aqu, av)
	a = m.M
	if rc <= aqv {
		goto qs
	}
	H = v
	I = s
	al = bI
	J = av
	K = rc
	goto i
qp:
	aqo = m.Env.PyObject_GetAttr(m, q9, OK)
	a = m.M
	ra = aqo
	goto qq
qs:
	OO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < OO {
		goto gm
	}
	OP = OO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = OP
	if OP != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
gm:
	rd = 0
	OQ = m.G1
	aqw = *(*int32)(unsafe.Add(a, uint32(OQ)+uint32(_consts[126])))
	aqx = *(*int32)(unsafe.Add(a, uint32(OQ)+uint32(_consts[127])))
	aqy = m.Env.PyDict_SetItem(m, v, aqw, aqx)
	a = m.M
	if aqy < rd {
		a3 = v
		a4 = s
		a5 = bI
		a6 = rd
		goto t
	}
	bJ = m.Env.PyDict_New(m)
	a = m.M
	if bJ == 0 {
		a3 = v
		a4 = s
		a5 = 525
		a6 = rd
		goto t
	}
	OR = 0
	aqz = m.G1
	aqA = *(*int32)(unsafe.Add(a, uint32(aqz)+uint32(_consts[128])))
	aqB = m.Env.PyDict_SetItem(m, v, aqA, bJ)
	a = m.M
	if !(OR <= aqB) {
		H = v
		I = s
		al = bI
		J = bJ
		K = OR
		goto i
	}
	OS = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < OS {
		goto gn
	}
	OT = OS + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = OT
	if OT != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
gn:
	OU = 0
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		H = v
		I = s
		al = 526
		J = 0
		K = OU
		goto i
	}
	aqC = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(aqC)+uint32(_consts[126])))
	re = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aqD = *(*int32)(unsafe.Add(a, uint32(re)+4))
	OW = *(*int32)(unsafe.Add(a, uint32(aqD)+72))
	if OW == 0 {
		goto qt
	}
	aqE = m.T0[OW].(func(*base.Module, int32, int32) int32)(m, re, OV)
	a = m.M
	gR = aqE
qu:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = gR
	if gR != 0 {
		goto qv
	}
	H = v
	I = s
	al = 526
	J = aj
	K = OU
	goto i
qt:
	aqF = m.Env.PyObject_GetAttr(m, re, OV)
	a = m.M
	gR = aqF
	goto qu
qv:
	OX = 0
	aqG = m.G1
	aqH = *(*int32)(unsafe.Add(a, uint32(aqG)+uint32(_consts[129])))
	aqI = m.Env.PyDict_SetItem(m, aj, aqH, gR)
	a = m.M
	if !(OX <= aqI) {
		H = v
		I = s
		al = 526
		J = aj
		K = OX
		goto i
	}
	rf = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	OY = *(*int32)(unsafe.Add(a, uint32(rf)))
	if 1073741823 < OY {
		goto gp
	}
	OZ = OY + -1
	*(*int32)(unsafe.Add(a, uint32(rf))) = OZ
	if OZ != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, rf)
	a = m.M
gp:
	rg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = rg
	aqJ = m.G1
	aqK = *(*int32)(unsafe.Add(a, uint32(aqJ)+uint32(_consts[130])))
	aqL = m.Env.PyDict_SetItem(m, v, aqK, aj)
	a = m.M
	if aqL < rg {
		H = v
		I = s
		al = bI
		J = aj
		K = rg
		goto i
	}
	O0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < O0 {
		goto gq
	}
	O1 = O0 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = O1
	if O1 != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
gq:
	aw = m.Env.PyList_New(m, int32(1))
	a = m.M
	if aw == 0 {
		a3 = v
		a4 = s
		a5 = 520
		a6 = 0
		goto t
	}
	aqM = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	*(*int32)(unsafe.Add(a, uint32(aqM))) = v
	aqN = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(aqN)+uint32(_consts[131])))
	rh = *(*int32)(unsafe.Add(a, uint32(c)+64))
	aqO = *(*int32)(unsafe.Add(a, uint32(rh)+4))
	O3 = *(*int32)(unsafe.Add(a, uint32(aqO)+72))
	if O3 == 0 {
		goto qw
	}
	aqP = m.T0[O3].(func(*base.Module, int32, int32) int32)(m, rh, O2)
	a = m.M
	a1 = aqP
qx:
	if a1 != 0 {
		goto qy
	}
	a3 = 0
	a4 = s
	a5 = 529
	a6 = aw
	goto t
qw:
	aqQ = m.Env.PyObject_GetAttr(m, rh, O2)
	a = m.M
	a1 = aqQ
	goto qx
qy:
	aqR = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aqS = m.G32
	if aqR == aqS {
		goto qz
	}
	bK = s
	O8 = b + 944 | 4
	gS = 0
	O9 = -2147483647
qA:
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = gS
	aqT = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = aqT
	aqU = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(aqU)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = c5
	if c5 == 0 {
		Pm = a1
		Pn = bK
		Po = aw
		Pp = gS
		goto qB
	}
	Pa = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < Pa {
		Pb = c5
		goto qC
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = Pa + 1
	aqV = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Pb = aqV
qC:
	aqW = m.Env.PyObject_Vectorcall(m, bK, O8, O9, Pb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = aqW
	Fn6160(m, gS)
	a = m.M
	Pc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Pc {
		goto gr
	}
	Pd = Pc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Pd
	if Pd != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
gr:
	Pe = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Pe {
		goto gs
	}
	Pf = Pe + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = Pf
	if Pf != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
gs:
	rk = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Pg = *(*int32)(unsafe.Add(a, uint32(rk)))
	if 1073741823 < Pg {
		goto gt
	}
	Ph = Pg + -1
	*(*int32)(unsafe.Add(a, uint32(rk))) = Ph
	if Ph != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, rk)
	a = m.M
gt:
	Pi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = Pi
	Pj = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < Pj {
		goto gu
	}
	Pk = Pj + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = Pk
	if Pk != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
gu:
	rl = 0
	Pl = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if Pl != 0 {
		goto qD
	}
	Pm = rl
	Pn = rl
	Po = Pi
	Pp = rl
qB:
	H = Pm
	I = Pn
	al = 519
	J = Po
	K = Pp
	goto i
qz:
	ri = *(*int32)(unsafe.Add(a, uint32(s)+8))
	rj = *(*int32)(unsafe.Add(a, uint32(s)+12))
	O4 = *(*int32)(unsafe.Add(a, uint32(rj)))
	if 1073741823 < O4 {
		goto qE
	}
	*(*int32)(unsafe.Add(a, uint32(rj))) = O4 + 1
qE:
	O5 = *(*int32)(unsafe.Add(a, uint32(ri)))
	if 1073741823 < O5 {
		goto qF
	}
	*(*int32)(unsafe.Add(a, uint32(ri))) = O5 + 1
qF:
	O6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O6 {
		goto gv
	}
	O7 = O6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = O7
	if O7 != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
gv:
	bK = ri
	O8 = b + 944
	gS = rj
	O9 = 2
	goto qA
qD:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = Pl
	rm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = rm
	aqX = m.G1
	aqY = *(*int32)(unsafe.Add(a, uint32(aqX)+uint32(_consts[120])))
	c6 = Fn6228(m, aqY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = c6
	Pq = 532
	if c6 == rm {
		r1 = Pq
		r2 = rm
		goto bR
	}
	aqZ = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	aq0 = m.G32
	if aqZ == aq0 {
		goto qG
	}
	gT = -2147483647
	c8 = 0
	gU = b + 948
b0:
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = c8
	aq1 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = aq1
	aq2 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	aq3 = Fn6235(m, aq2, gU, gT, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = aq3
	Fn6160(m, c8)
	a = m.M
	rr = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Pv = *(*int32)(unsafe.Add(a, uint32(rr)))
	if 1073741823 < Pv {
		goto gw
	}
	Pw = Pv + -1
	*(*int32)(unsafe.Add(a, uint32(rr))) = Pw
	if Pw != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, rr)
	a = m.M
gw:
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = bL
	gV = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	if gV == bL {
		H = bL
		I = bL
		al = Pq
		J = bL
		K = bL
		goto i
	}
	Px = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < Px {
		goto gx
	}
	Py = Px + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = Py
	if Py != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
gx:
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = gW
	aq4 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	aq5 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn6291(m, aq4, gW, gW, aq5)
	a = m.M
	r1 = 533
	r2 = gW
	goto bR
qG:
	rn = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+12))
	Pr = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Pr {
		goto qH
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = Pr + 1
qH:
	Ps = *(*int32)(unsafe.Add(a, uint32(rn)))
	if 1073741823 < Ps {
		goto qI
	}
	*(*int32)(unsafe.Add(a, uint32(rn))) = Ps + 1
qI:
	ro = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = rn
	rp = 2
	rq = b + 944
	Pt = *(*int32)(unsafe.Add(a, uint32(ro)))
	if 1073741823 < Pt {
		gT = rp
		c8 = c7
		gU = rq
		goto b0
	}
	Pu = Pt + -1
	*(*int32)(unsafe.Add(a, uint32(ro))) = Pu
	if Pu != 0 {
		gT = rp
		c8 = c7
		gU = rq
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ro)
	a = m.M
	gT = rp
	c8 = c7
	gU = rq
	goto b0
qh:
	PD = m.Env.PyErr_Occurred(m)
	a = m.M
	if PD == 0 {
		goto gy
	}
	aq8 = m.G20
	aq9 = *(*int32)(unsafe.Add(a, uint32(aq8)))
	ara = m.Env.PyErr_GivenExceptionMatches(m, PD, aq9)
	a = m.M
	if ara != 0 {
		goto qJ
	}
	Rp = l1
	Rq = b + 1024
	Rr = 534
	goto p3
gy:
	ru = Fn6258(m, rt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = ru
	if ru != 0 {
		y = ru
		goto qj
	}
	an = l1
	az = 0
	aA = 534
	goto E
qJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto gy
bU:
	arn = m.Env.PyErr_GivenExceptionMatches(m, O, y)
	a = m.M
	aro = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	bN = aro
	g1 = arn
	goto bT
gi:
	if PE&67108864 == 0 {
		goto bU
	}
	rz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if 1 <= rz {
		goto qK
	}
	rF = 0
gz:
	bN = y
	g1 = rF
	goto bT
B:
	PK = da
	goto qm
qk:
	ry = O
qL:
	if ry == 0 {
		goto qM
	}
	PJ = *(*int32)(unsafe.Add(a, uint32(ry)+128))
	if PJ != y {
		ry = PJ
		goto qL
	}
	da = PF
	goto B
ql:
	rw = rv + 16
	rx = PG + -1
qN:
	PH = *(*int32)(unsafe.Add(a, uint32(rw)))
	PI = base.B2i32(PH == y)
	if PH == y {
		da = PI
		goto B
	}
	if rx != 0 {
		rw = rw + 4
		rx = rx + -1
		goto qN
	}
	da = PI
	goto B
qM:
	arg = m.G23
	da = base.B2i32(y == arg)
	goto B
qK:
	rA = y + 16
	PL = rz
qO:
	arh = *(*int32)(unsafe.Add(a, uint32(rA)))
	if O == arh {
		goto qP
	}
	PM = PL + -1
	if PM != 0 {
		rA = rA + 4
		PL = PM
		goto qO
	}
	rB = 0
qQ:
	bM = *(*int32)(unsafe.Add(a, uint32(y+16+rB<<2)))
	ari = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	arj = *(*int32)(unsafe.Add(a, uint32(ari)+84))
	if -1 < arj {
		goto C
	}
	ark = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+87)))
	if ark&64 == 0 {
		goto C
	}
	g0 = 1
	if O == bM {
		db = g0
		goto D
	}
	rC = *(*int32)(unsafe.Add(a, uint32(O)+172))
	if rC == 0 {
		goto qR
	}
	PN = *(*int32)(unsafe.Add(a, uint32(rC)+8))
	if PN < 1 {
		goto C
	}
	rD = rC + 16
	PO = PN
qS:
	arl = *(*int32)(unsafe.Add(a, uint32(rD)))
	if arl == bM {
		db = g0
		goto D
	}
	PP = PO + -1
	if PP == 0 {
		goto C
	}
	rD = rD + 4
	PO = PP
	goto qS
qP:
	rF = 1
	goto gz
D:
	rF = db
	goto gz
qT:
	db = 0
	goto D
C:
	PR = rB + 1
	if PR != rz {
		rB = PR
		goto qQ
	}
	goto qT
qR:
	rE = O
qU:
	if rE == 0 {
		goto qV
	}
	PQ = *(*int32)(unsafe.Add(a, uint32(rE)+128))
	if PQ != bM {
		rE = PQ
		goto qU
	}
	db = g0
	goto D
qV:
	arm = m.G23
	if bM == arm {
		db = g0
		goto D
	}
	goto C
qn:
	art = m.G20
	aru = *(*int32)(unsafe.Add(a, uint32(art)))
	arv = Fn6734(m, l1, aru)
	a = m.M
	if arv == 0 {
		an = l1
		az = dc
		aA = ah
		goto E
	}
	P9 = m.G1
	Fn6255(m, P9+45947, ah, P9+2714)
	a = m.M
	Fn6697(m, l1, b+1068, b+1072, b+1080)
	a = m.M
	rG = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Qa = *(*int32)(unsafe.Add(a, uint32(rG)))
	if 1073741823 < Qa {
		Qb = rG
		goto qW
	}
	*(*int32)(unsafe.Add(a, uint32(rG))) = Qa + 1
	arw = *(*int32)(unsafe.Add(a, uint32(b)+1072))
	Qb = arw
qW:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Qb
	arx = m.G1
	ary = *(*int32)(unsafe.Add(a, uint32(arx)+uint32(_consts[132])))
	Qc = Fn6228(m, ary)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = Qc
	rH = 538
	if Qc != 0 {
		goto qX
	}
	F = 0
	G = rH
e:
	dg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1012)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1016)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+1020)) = ak
	ar5 = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Fn6160(m, ar5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = ak
	Fn6160(m, ak)
	a = m.M
	Fn6160(m, F)
	a = m.M
	ar6 = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Fn6160(m, ar6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = ak
	Fn6760(m, dg, b+1012, b+1016, b+1020)
	a = m.M
	Fn6697(m, dg, b+1000, b+1004, b+1008)
	a = m.M
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	QK = *(*int32)(unsafe.Add(a, uint32(r0)))
	if 1073741823 < QK {
		goto gA
	}
	QL = QK + -1
	*(*int32)(unsafe.Add(a, uint32(r0))) = QL
	if QL != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, r0)
	a = m.M
gA:
	hi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = hi
	ar7 = *(*int32)(unsafe.Add(a, uint32(b)+1012))
	ar8 = *(*int32)(unsafe.Add(a, uint32(b)+1016))
	ar9 = *(*int32)(unsafe.Add(a, uint32(b)+1020))
	Fn6707(m, dg, ar7, ar8, ar9)
	a = m.M
	asa = *(*int32)(unsafe.Add(a, uint32(b)+1000))
	asb = *(*int32)(unsafe.Add(a, uint32(b)+1004))
	asc = *(*int32)(unsafe.Add(a, uint32(b)+1008))
	Fn6286(m, dg, asa, asb, asc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1004)) = hi
	*(*int32)(unsafe.Add(a, uint32(b)+1000)) = hi
	*(*int32)(unsafe.Add(a, uint32(b)+1008)) = hi
	bV = dg
	bW = b + 1016
	bX = b + 1020
	bY = b + 1012
	bZ = G
	goto y
qX:
	arz = m.G1
	Qd = *(*int32)(unsafe.Add(a, uint32(arz)+uint32(_consts[17])))
	rI = *(*int32)(unsafe.Add(a, uint32(c)+116))
	arA = *(*int32)(unsafe.Add(a, uint32(rI)+4))
	Qe = *(*int32)(unsafe.Add(a, uint32(arA)+72))
	if Qe == 0 {
		goto qY
	}
	arB = m.T0[Qe].(func(*base.Module, int32, int32) int32)(m, rI, Qd)
	a = m.M
	hc = arB
qZ:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = hc
	if hc != 0 {
		goto q0
	}
	F = 0
	G = rH
	goto e
qY:
	arC = m.Env.PyObject_GetAttr(m, rI, Qd)
	a = m.M
	hc = arC
	goto qZ
q0:
	Qf = 0
	arD = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Qg = m.Env.PySequence_Contains(m, hc, arD)
	a = m.M
	if Qg < Qf {
		F = Qf
		G = rH
		goto e
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Qh = *(*int32)(unsafe.Add(a, uint32(rJ)))
	if 1073741823 < Qh {
		goto gB
	}
	Qi = Qh + -1
	*(*int32)(unsafe.Add(a, uint32(rJ))) = Qi
	if Qi != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, rJ)
	a = m.M
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = 0
	rK = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Qj = *(*int32)(unsafe.Add(a, uint32(rK)))
	if 1073741823 < Qj {
		goto gC
	}
	Qk = Qj + -1
	*(*int32)(unsafe.Add(a, uint32(rK))) = Qk
	if Qk != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, rK)
	a = m.M
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	if Qg != 1 {
		goto gD
	}
	rL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = rL
	rM = 539
	arE = m.G1
	arF = *(*int32)(unsafe.Add(a, uint32(arE)+uint32(_consts[133])))
	ax = Fn6228(m, arF)
	a = m.M
	if ax == rL {
		F = rL
		G = rM
		goto e
	}
	arG = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	arH = m.G32
	if arG == arH {
		goto q1
	}
	Qp = b + 948
	dd = ax
	Qq = -2147483647
q2:
	arI = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = arI
	arJ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = arJ
	rP = 0
	arK = Fn6235(m, dd, Qp, Qq, rP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = arK
	arL = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	Fn6160(m, arL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = rP
	Qr = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < Qr {
		goto gE
	}
	Qs = Qr + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = Qs
	if Qs != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
gE:
	hd = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if hd == 0 {
		F = rP
		G = rM
		goto e
	}
	Qt = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < Qt {
		ay = hd
		goto q3
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = Qt + 1
	arM = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	ay = arM
q3:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ay
	arN = m.G26
	if ay == arN {
		goto gF
	}
	arO = m.G14
	if ay == arO {
		goto gF
	}
	arP = m.G5
	if ay != arP {
		goto q4
	}
gF:
	arQ = m.G26
	Qw = base.B2i32(ay != arQ)
	he = ay
q5:
	Qx = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < Qx {
		goto gG
	}
	Qy = Qx + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = Qy
	if Qy != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = 0
	if Qw != 0 {
		goto gD
	}
	Qz = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Qz != 0 {
		goto q6
	}
	QA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = QA + 39610
	arS = m.G43
	arT = *(*int32)(unsafe.Add(a, uint32(arS)))
	arU = m.Env.PyErr_Format(m, arT, QA+10711, b+32)
	a = m.M
	F = 0
	G = 541
	goto e
gD:
	arW = m.G1
	arX = *(*int32)(unsafe.Add(a, uint32(arW)+uint32(_consts[121])))
	de = Fn6228(m, arX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = de
	rR = 542
	if de != 0 {
		goto q7
	}
	F = 0
	G = rR
	goto e
q1:
	rN = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = rN
	rO = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	Ql = *(*int32)(unsafe.Add(a, uint32(rN)))
	if 1073741823 < Ql {
		goto q8
	}
	*(*int32)(unsafe.Add(a, uint32(rN))) = Ql + 1
q8:
	Qm = *(*int32)(unsafe.Add(a, uint32(rO)))
	if 1073741823 < Qm {
		goto q9
	}
	*(*int32)(unsafe.Add(a, uint32(rO))) = Qm + 1
q9:
	Qn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Qn {
		goto gH
	}
	Qo = Qn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Qo
	if Qo != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
gH:
	Qp = b + 944
	dd = rO
	Qq = 2
	goto q2
q4:
	Qu = 0
	Qv = m.Env.PyObject_IsTrue(m, ay)
	a = m.M
	if Qv < Qu {
		F = Qu
		G = rM
		goto e
	}
	arR = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	Qw = base.B2i32(Qv == 0)
	he = arR
	goto q5
q6:
	rQ = 0
	arV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn6291(m, Qz, rQ, rQ, arV)
	a = m.M
	F = rQ
	G = 541
	goto e
q7:
	arY = *(*int32)(unsafe.Add(a, uint32(de)+4))
	arZ = m.G32
	if arY == arZ {
		goto ra
	}
	hf = b + 948
	bQ = 0
	hg = -2147483648
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+944)) = bQ
	rW = m.G1
	ar0 = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+948)) = ar0
	ar1 = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+952)) = ar1
	a2 = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[136])))
	if a2 == 0 {
		F = bQ
		G = rR
		goto e
	}
	QF = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < QF {
		goto rb
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = QF + 1
rb:
	ar2 = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	ar3 = m.Env.PyObject_Vectorcall(m, ar2, hf, hg, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = ar3
	Fn6160(m, bQ)
	a = m.M
	QG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < QG {
		goto gI
	}
	QH = QG + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = QH
	if QH != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
gI:
	rX = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	QI = *(*int32)(unsafe.Add(a, uint32(rX)))
	if 1073741823 < QI {
		goto gJ
	}
	QJ = QI + -1
	*(*int32)(unsafe.Add(a, uint32(rX))) = QJ
	if QJ != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, rX)
	a = m.M
gJ:
	rY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = rY
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+1076))
	if rZ == rY {
		F = rY
		G = rR
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = rZ
	hh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1076)) = hh
	ar4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	Fn6291(m, rZ, hh, hh, ar4)
	a = m.M
	F = hh
	G = 545
	goto e
ra:
	rS = *(*int32)(unsafe.Add(a, uint32(de)+8))
	df = *(*int32)(unsafe.Add(a, uint32(de)+12))
	QB = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < QB {
		goto rc
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = QB + 1
rc:
	QC = *(*int32)(unsafe.Add(a, uint32(rS)))
	if 1073741823 < QC {
		goto rd
	}
	*(*int32)(unsafe.Add(a, uint32(rS))) = QC + 1
rd:
	rT = *(*int32)(unsafe.Add(a, uint32(b)+1024))
	*(*int32)(unsafe.Add(a, uint32(b)+1024)) = rS
	rU = 1
	rV = b + 944
	QD = *(*int32)(unsafe.Add(a, uint32(rT)))
	if 1073741823 < QD {
		hf = rV
		bQ = df
		hg = rU
		goto b1
	}
	QE = QD + -1
	*(*int32)(unsafe.Add(a, uint32(rT))) = QE
	if QE != 0 {
		hf = rV
		bQ = df
		hg = rU
		goto b1
	}
	m.Env.X_Py_Dealloc(m, rT)
	a = m.M
	hf = rV
	bQ = df
	hg = rU
	goto b1
p1:
	r4 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	Q5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	if 1073741823 < Q5 {
		goto re
	}
	*(*int32)(unsafe.Add(a, uint32(r4))) = Q5 + 1
re:
	dh = *(*int32)(unsafe.Add(a, uint32(am)+20))
	if dh != 0 {
		goto rf
	}
	r5 = 0
gK:
	bS = r5
	bT = r4
	r6 = am
	goto p2
rf:
	Q6 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < Q6 {
		r5 = dh
		goto gK
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = Q6 + 1
	r5 = dh
	goto gK
}
func Fn8831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var df, b, aP, dg, U, aQ, ap, aR, aq, aS, dh, di, ar, aT, as, aU int32
	var V, dj, dk, dl, dm, dn, aV, at, au, aW, do, aX, aY, av, z, A int32
	var dp, dq, dr, ds, aZ, k, g, aw, a0, t, dt, ax, du, H, a1, a2 int32
	var dv, dw, dx, a3, ay, a4, u, dy, a5, dz, a6, dA, dB, v, a7, a8 int32
	var a9, ba, bb, bc, bd, be, W, bf, dC, dD, dE, bg, dF, h, bh, dG int32
	var az, dH, I, bi, bj, dI, dJ, dK, bk, aA, bl, dL, aB, dM, J, bm int32
	var bn, dN, dO, dP, bo, aC, w, dQ, bp, dR, bq, dS, dT, x, br, bs int32
	var bt, bu, bv, bw, bx, by, X, bz, dU, dV, dW, bA, dX, f, dY, dZ int32
	var bB, aD, d0, d1, bC, d2, B, bD, d3, d4, d5, d6, d7, d8, d9, bE int32
	var bF, bG, bH, ea, aE, eb, K, bI, bJ, ec, ed, ee, bK, p, ef, bL int32
	var eg, bM, eh, ei, y, bN, bO, bP, bQ, bR, bS, Y, bT, ej, ek, el int32
	var bU, em, q, en, C, eo, ep, bV, aF, bW, eq, er, aG, es, et, eu int32
	var Z, aH, bX, bY, bZ, b0, L, D, b1, b2, aa, b3, b4, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ev, ab, ce, ew, ex, cf, aI, cg, ey, ez int32
	var ch, eA, eB, eC, ac, aJ, ci, cj, ck, cl, N, E, cm, cn, ad, ae int32
	var co, cp, cq, cr, cs, ct, cu, cv, cw, cx, s, eD, eE, af, aK, cy int32
	var cz, cA, cB, cC, O, F, cD, P, cE, cF, cG, cH, aL, cI, eF, eG int32
	var eH, ag, aM, cJ, cK, cL, cM, G, cN, Q, cO, aN, cP, cQ, cR, cS int32
	var cT, cU, aO, i, j, c, d, e, ah, cV, cW, l, n, o, ai, cX int32
	var cY, cZ, c0, c1, c2, R, aj, c3, c4, c5, r, ak, c6, c7, al, c8 int32
	var c9, S, am, eI, eJ, eK, an, da, db, ao, dc, dd, de, T int32
	var eL int64
	_, _, _, _, _, _ = dl, dE, dW, d5, el, eK
	df = m.G0
	b = df - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	aP = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dg
	eL = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eL
	if l3 == 0 {
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto f
	}
	if U == 0 {
		goto v
	}
	aQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto ac
	case 1:
		goto w
	case 2:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V + 64442
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = V + 29282
	dj = m.G16
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_Format(m, dk, V+107209, b+64)
	a = m.M
g:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ao == 0 {
		goto k
	}
	dc = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dc {
		goto k
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dd
	if dd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
k:
	de = m.G1
	Fn8638(m, de+64403, 711, de+1614)
	a = m.M
	T = 0
h:
	m.G0 = b + 160
	return T
f:
	an = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if an == 0 {
		goto g
	}
	da = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < da {
		goto g
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = db
	if db != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am + 64442
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = am + 29282
	eI = m.G16
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, am+107209, b+96)
	a = m.M
	goto f
af:
	S = z + 2
	goto d
ag:
	S = z + 3
	goto d
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	a0 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	dt = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[139])))
	ax = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[140])))
	du = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dt, ax, du)
	a = m.M
	if H == aw {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a1 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a1 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	u = H
aj:
	dy = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[141])))
	dz = *(*int32)(unsafe.Add(a, uint32(u)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if a6 == 0 {
		goto ak
	}
	dA = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, u, a5)
	a = m.M
	v = dA
al:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = v
	if v != 0 {
		goto am
	}
	i = 0
	j = 712
a:
	c = i
	d = 0
	e = j
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ah == 0 {
		l = c
		n = d
		o = e
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cV {
		l = c
		n = d
		o = e
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cW
	if cW != 0 {
		l = c
		n = d
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	l = c
	n = d
	o = e
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ai == 0 {
		goto l
	}
	cX = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cX {
		goto l
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cY
	if cY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cZ {
		goto m
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c0
	if c0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	if l == 0 {
		R = o
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < c1 {
		R = o
		goto j
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = c2
	if c2 != 0 {
		R = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	R = o
j:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if aj == 0 {
		goto n
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < c3 {
		goto n
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = c4
	if c4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
n:
	c5 = m.G1
	Fn8638(m, c5+64403, R, c5+1614)
	a = m.M
	r = 0
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ak == 0 {
		goto o
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < c6 {
		goto o
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = c7
	if c7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if al == 0 {
		T = r
		goto h
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < c8 {
		T = r
		goto h
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = c9
	if c9 != 0 {
		T = r
		goto h
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	T = r
	goto h
x:
	aV = (2 - l2) & 3
	if aV == 0 {
		av = l2
		goto an
	}
	at = l2
	au = b + 128 + l2<<2
	aW = aV
ao:
	do = *(*int32)(unsafe.Add(a, uint32(au)))
	if do == 0 {
		S = at
		goto d
	}
	aX = at + 1
	aY = aW + -1
	if aY != 0 {
		at = aX
		au = au + 4
		aW = aY
		goto ao
	}
	av = aX
an:
	if uint32(l2+1) < 3 {
		goto i
	}
	z = av
	A = b + 128 + av<<2
ap:
	dp = *(*int32)(unsafe.Add(a, uint32(A)))
	if dp == 0 {
		S = z
		goto d
	}
	dq = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if dq != 0 {
		goto aq
	}
	S = z + 1
	goto d
ac:
	dm = m.G1
	dn = Fn8739(m, l3, aQ, b+136, b+128, l2, U, dm+64442)
	a = m.M
	if dn < 0 {
		goto f
	}
	goto x
v:
	if l2 != 2 {
		goto ae
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aT + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = as
	goto i
w:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aS + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aq
	dh = m.G1
	di = Fn8739(m, l3, aQ, b+136, b+128, l2, U, dh+64442)
	a = m.M
	if di < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto x
ad:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aR {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aR + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	goto w
aq:
	dr = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if dr == 0 {
		goto af
	}
	ds = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if ds == 0 {
		goto ag
	}
	aZ = z + 4
	if aZ != 2 {
		z = aZ
		A = A + 16
		goto ap
	}
	goto i
av:
	bc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = be
	if ba == be {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	W = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if W != 0 {
		goto ax
	}
	bf = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bf + 38705
	dC = m.G17
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, bf+68169, b+48)
	a = m.M
	i = 0
	j = 714
	goto a
z:
	l = 0
	n = bb
	o = 712
	goto c
ah:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto A
	}
	dv = m.G20
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, a2, dw)
	a = m.M
	if dx != 0 {
		goto ay
	}
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a3
	bb = a3
	goto z
A:
	ay = Fn8634(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ay
	if ay != 0 {
		u = ay
		goto aj
	}
	a4 = 0
	l = a4
	n = a4
	o = 712
	goto c
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ak:
	dB = m.Env.PyObject_GetAttr(m, u, a5)
	a = m.M
	v = dB
	goto al
am:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a9
	ba = m.Env.PyObject_IsInstance(m, k, v)
	a = m.M
	if ba != -1 {
		goto av
	}
	bb = a9
	goto z
p:
	i = 0
	j = aO
	goto a
C:
	eD = *(*int32)(unsafe.Add(a, uint32(s)+4))
	eE = m.G32
	if eD == eE {
		goto az
	}
	cC = b + 140
	O = s
	F = 0
	cD = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	P = Fn8624(m, O, cC, cD)
	a = m.M
	if F == 0 {
		goto q
	}
	cE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cE {
		goto q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cF
	if cF != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
q:
	cG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cG {
		goto D
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cH
	if cH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
D:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aL
	cI = 714
	if P == aL {
		c = aL
		d = h
		e = cI
		goto b
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eG = m.G32
	if eF == eG {
		goto aB
	}
	eH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	G = eH
	cN = -2147483646
	Q = h
	cO = b + 140
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	aN = Fn8624(m, Q, cO, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aN
	if G == 0 {
		goto r
	}
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cP {
		goto r
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cQ
	if cQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		goto E
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
E:
	cT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cT {
		goto F
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cU
	if cU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
F:
	if aN != 0 {
		r = aN
		goto e
	}
	aO = cI
	goto p
aw:
	bl = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[139])))
	aB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[140])))
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dL, aB, dM)
	a = m.M
	if J == 0 {
		goto aD
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bm + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = J
	w = J
aF:
	dQ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[142])))
	dR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dR)+72))
	if bq == 0 {
		goto aG
	}
	dS = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, w, bp)
	a = m.M
	x = dS
aH:
	br = 715
	if x == 0 {
		aO = br
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
G:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bu
	bv = m.Env.PyObject_IsInstance(m, k, x)
	a = m.M
	if bv == -1 {
		c = bu
		d = x
		e = br
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	if bv == 0 {
		goto aI
	}
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = by
	X = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if X != 0 {
		goto aJ
	}
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bz + 38687
	dU = m.G17
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_Format(m, dV, bz+68169, b+32)
	a = m.M
	i = by
	j = 716
	goto a
ax:
	bg = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bg {
		h = W
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bg + 1
	dF = *(*int32)(unsafe.Add(a, uint32(t)+16))
	h = dF
aK:
	bh = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[139])))
	az = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[143])))
	dH = *(*int32)(unsafe.Add(a, uint32(az)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dG, az, dH)
	a = m.M
	if I == 0 {
		goto aL
	}
	bi = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bi {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bi + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	s = I
	goto C
aL:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto I
	}
	dI = m.G20
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bj, dJ)
	a = m.M
	if dK != 0 {
		goto aN
	}
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bk
	c = bk
	d = h
	e = 714
	goto b
I:
	aA = Fn8634(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aA
	if aA != 0 {
		s = aA
		goto C
	}
	c = 0
	d = h
	e = 714
	goto b
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aD:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto J
	}
	dN = m.G20
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	dP = m.Env.PyErr_GivenExceptionMatches(m, bn, dO)
	a = m.M
	if dP != 0 {
		goto aO
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bo
	i = bo
	j = 715
	goto a
J:
	aC = Fn8634(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aC
	if aC != 0 {
		w = aC
		goto aF
	}
	i = 0
	j = 715
	goto a
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aG:
	dT = m.Env.PyObject_GetAttr(m, w, bp)
	a = m.M
	x = dT
	goto aH
s:
	ew = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ex = m.G25
	if ew != ex {
		goto aP
	}
	cf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cf {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = cf + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = g
K:
	eB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eC = m.G32
	if eB == eC {
		goto aR
	}
	N = f
	E = 0
	cm = b + 140
	cn = -2147483646
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = E
	ad = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(b)+148))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ae
	co = Fn8624(m, N, cm, cn)
	a = m.M
	if E == 0 {
		goto t
	}
	cp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cp {
		goto t
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cq
	if cq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto L
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	ct = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ct {
		goto M
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cu
	if cu != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
M:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cw {
		goto N
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cx
	if cx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	if co != 0 {
		r = co
		goto e
	}
	c = 0
	d = cv
	e = 716
	goto b
aI:
	B = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if B != 0 {
		goto aT
	}
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bD + 5124
	d3 = m.G17
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, bD+68169, b)
	a = m.M
O:
	i = 0
	j = 717
	goto a
aJ:
	bA = *(*int32)(unsafe.Add(a, uint32(X)))
	if bA <= 1073741823 {
		goto aU
	}
	f = X
aV:
	dY = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dZ = m.G25
	if dY != dZ {
		goto aW
	}
	bB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bB {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bB + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = k
	goto s
aU:
	*(*int32)(unsafe.Add(a, uint32(X))) = bA + 1
	dX = *(*int32)(unsafe.Add(a, uint32(t)+8))
	f = dX
	goto aV
aW:
	aD = Fn8825(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aD
	if aD == 0 {
		l = f
		n = 0
		o = 716
		goto c
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	d1 = m.G25
	if d0 == d1 {
		goto s
	}
	bC = 0
	d2 = Fn8826(m, b+156)
	a = m.M
	if bC <= d2 {
		goto s
	}
	c = f
	d = bC
	e = 716
	goto b
P:
	ev = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[144])))
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		r = ab
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce + 1
	r = ab
	goto e
aT:
	d6 = m.G26
	if B == d6 {
		goto Q
	}
	d7 = m.G14
	if B == d7 {
		goto Q
	}
	d8 = m.G5
	if B != d8 {
		goto aY
	}
Q:
	d9 = m.G26
	bG = base.B2i32(B == d9)
aZ:
	if bG == 0 {
		goto P
	}
	bH = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[139])))
	aE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[140])))
	eb = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, ea, aE, eb)
	a = m.M
	if K == 0 {
		goto a0
	}
	bI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bI {
		p = K
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bI + 1
	p = K
R:
	ef = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[145])))
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if bM == 0 {
		goto a1
	}
	eh = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, p, bL)
	a = m.M
	y = eh
a2:
	bN = 717
	if y != 0 {
		goto a3
	}
	c = 0
	d = p
	e = bN
	goto b
aY:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if bE <= bF {
		bG = bF
		goto aZ
	}
	i = bE
	j = 717
	goto a
a0:
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ == 0 {
		goto a4
	}
	ec = m.G20
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_GivenExceptionMatches(m, bJ, ed)
	a = m.M
	if ee == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a4:
	bK = Fn8634(m, aE)
	a = m.M
	if bK == 0 {
		goto O
	}
	p = bK
	goto R
a1:
	ei = m.Env.PyObject_GetAttr(m, p, bL)
	a = m.M
	y = ei
	goto a2
a3:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto S
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	bQ = m.Env.PyObject_IsInstance(m, k, y)
	a = m.M
	if bQ == -1 {
		i = y
		j = bN
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bR {
		goto T
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bS
	if bS != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
T:
	if bQ == 0 {
		goto P
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if Y != 0 {
		goto a5
	}
	bT = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bT + 38687
	ej = m.G17
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, bT+68169, b+16)
	a = m.M
	cd = 0
a6:
	i = cd
	j = 718
	goto a
a5:
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		q = Y
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bU + 1
	em = *(*int32)(unsafe.Add(a, uint32(t)+8))
	q = em
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	en = m.G75
	C = Fn8624(m, en, b+140, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	if C == 0 {
		R = 718
		goto j
	}
	eo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ep = m.G25
	if eo != ep {
		goto a8
	}
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bV {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bV + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = g
U:
	et = *(*int32)(unsafe.Add(a, uint32(q)+4))
	eu = m.G32
	if et == eu {
		goto ba
	}
	L = q
	D = 0
	b1 = b + 140
	b2 = -2147483646
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = D
	aa = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aa
	b3 = Fn8624(m, L, b1, b2)
	a = m.M
	if D == 0 {
		goto u
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b4 {
		goto u
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b5
	if b5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b6 {
		goto V
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b7
	if b7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto W
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b9
	if b9 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ca {
		goto X
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cb
	if cb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
X:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cc
	if b3 != 0 {
		r = b3
		goto e
	}
	cd = cc
	goto a6
a8:
	aF = Fn8825(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aF
	bW = 718
	if aF == 0 {
		aO = bW
		goto p
	}
	eq = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	er = m.G25
	if eq == er {
		goto U
	}
	aG = 0
	es = Fn8826(m, b+152)
	a = m.M
	if es < aG {
		c = aG
		d = aG
		e = bW
		goto b
	}
	goto U
ba:
	Z = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(q)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bX {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bX + 1
bc:
	bY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bY {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bY + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Z
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto Y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	L = Z
	D = aH
	b1 = b + 136
	b2 = 3
	goto bb
aP:
	aI = Fn8825(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aI
	cg = 716
	if aI == 0 {
		i = f
		j = cg
		goto a
	}
	ey = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	ez = m.G25
	if ey == ez {
		goto K
	}
	ch = 0
	eA = Fn8826(m, b+148)
	a = m.M
	if eA < ch {
		c = f
		d = ch
		e = cg
		goto b
	}
	goto K
aR:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ac
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ci = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ci {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ci + 1
be:
	cj = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cj {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cj + 1
bf:
	ck = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Z:
	N = aJ
	E = ac
	cm = b + 136
	cn = 3
	goto aS
az:
	af = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < cy {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = cy + 1
bg:
	cz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cz {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = cz + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = af
	cA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cA {
		goto aa
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cB
	if cB != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aa:
	cC = b + 136
	O = af
	F = aK
	cD = 2
	goto aA
aB:
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ag
	aM = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cJ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = cJ + 1
bi:
	cK = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < cK {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = cK + 1
bj:
	cL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	G = ag
	cN = 3
	Q = aM
	cO = b + 136
	goto aC
}
