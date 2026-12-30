//go:build !arm64 && !amd64

package p11

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p10"
	"unsafe"
)

func Fn229(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+732608)
	return b
}
func Fn853(m *base.Module, l0 int32) int32 {
	a := m.M
	var Vn, b, Vo, rT, Vp, Vq, Vr, rU, rV, kK, nz, rW, rX, rY, rZ, r0 int32
	var r1, nA, Vs, Vt, Vu, Vv, nB, r2, nC, r3, Vw, r4, nD, Vx, r5, Vy int32
	var r6, r7, r8, r9, sa, sb, sc, nE, bJ, h7, sd, se, nF, Vz, VA, gg int32
	var kL, eP, VB, VC, sf, sg, VD, sh, si, nG, h8, VE, VF, nH, kM, nI int32
	var nJ, kN, kO, nK, nL, kP, nM, VG, VH, sj, sk, kQ, VI, kR, sl, sm int32
	var VJ, sn, so, nN, kS, sp, sq, sr, nO, nP, ss, st, su, sv, sw, nQ int32
	var sx, sy, VK, VL, VM, sz, VN, sA, VO, VP, sB, h9, sC, sD, sE, sF int32
	var VQ, VR, sG, VS, VT, nR, VU, sH, VV, VW, VX, nS, VY, VZ, V0, V1 int32
	var nT, V2, V3, sI, V4, V5, V6, V7, V8, V9, Wa, Wb, nU, Wc, Wd, gh int32
	var We, cO, sJ, sK, kT, sL, gi, sM, Wf, Wg, Wh, sN, sO, gj, Wi, Wj int32
	var Wk, sP, sQ, sR, sS, ia, Wl, Wm, Wn, Wo, Wp, aZ, kU, sT, sU, sV int32
	var dO, sW, gk, sX, Wq, Wr, Ws, sY, sZ, gl, s0, Wt, Wu, Wv, s1, s2 int32
	var gm, s3, Ww, Wx, Wy, s4, s5, gn, Wz, WA, WB, s6, s7, s8, s9, ta int32
	var WC, WD, eQ, tb, WE, tc, gp, WF, WG, WH, td, te, tf, tg, th, WI int32
	var WJ, eR, ti, WK, tj, gq, WL, WM, WN, eS, tk, tl, tm, tn, to, WO int32
	var WP, eT, tp, WQ, WR, gr, tq, WS, WT, WU, eU, tr, ts, tt, tu, nV int32
	var WV, WW, WX, cP, tv, tw, kV, tx, gs, ty, WY, WZ, W0, tz, tA, gt int32
	var W1, W2, W3, eV, tB, tC, tD, tE, tF, W4, W5, eW, tG, W6, tH, gu int32
	var W7, W8, W9, eX, tI, tJ, tK, tL, tM, Xa, Xb, eY, tN, Xc, tO, gv int32
	var Xd, Xe, Xf, eZ, tP, tQ, tR, tS, tT, Xg, Xh, e0, tU, Xi, tV, gw int32
	var Xj, Xk, Xl, e1, tW, tX, tY, tZ, t0, Xm, Xn, e2, t1, Xo, t2, gx int32
	var Xp, Xq, Xr, e3, t3, t4, t5, t6, t7, Xs, Xt, e4, t8, Xu, t9, gy int32
	var Xv, Xw, Xx, e5, ua, ub, uc, ud, Xy, Xz, gz, XA, XB, ib, ue, gA int32
	var uf, ug, uh, ui, uj, uk, XC, XD, XE, ul, um, XF, XG, ic, un, XH int32
	var XI, gB, uo, up, uq, ur, XJ, XK, XL, us, ut, XM, XN, id, uu, XO int32
	var XP, gC, uv, uw, ux, uy, XQ, XR, XS, uz, uA, nW, nX, XT, uB, XU int32
	var W, dP, uC, uD, XV, XW, XX, XY, XZ, X0, uE, X1, X2, uF, uG, uH int32
	var uI, X3, X4, X5, uJ, X6, X7, X8, X9, uK, kW, uL, Ya, Yb, Yc, ch int32
	var Yd, kX, Ye, Yf, gD, Yg, kY, Yh, e6, uM, ie, uN, uO, uP, uQ, nY int32
	var gE, uR, uS, kZ, uT, uU, Yi, Yj, Yk, ig, uV, uW, uX, uY, uZ, u0 int32
	var Yl, Ym, gF, nZ, u1, at, u2, u3, u4, P, gG, u5, u6, a0, u7, u8 int32
	var u9, Yn, F, n0, va, Yo, Yp, vb, vc, da, vd, ve, Yq, Yr, Ys, Yt int32
	var Yu, Yv, vf, Yw, Yx, vg, vh, vi, vj, Yy, Yz, YA, vk, YB, YC, YD int32
	var YE, vl, k0, YF, YG, ci, YH, k1, YI, YJ, gH, YK, n1, YL, e7, vm int32
	var ih, vn, vo, vp, vq, n2, gI, vr, vs, vt, vu, YM, YN, YO, k2, vv int32
	var vw, vx, vy, vz, vA, vB, vC, vD, vE, db, vF, YP, YQ, YR, vG, YS int32
	var YT, YU, ii, vH, YV, YW, YX, YY, dQ, YZ, ij, vI, vJ, Y0, Y1, Y2 int32
	var vK, vL, cj, vM, n3, vN, Y3, Y4, Y5, vO, vP, Y6, Y7, Y8, ik, vQ int32
	var Y9, Za, Zb, Zc, dR, Zd, il, vR, vS, Ze, Zf, Zg, vT, vU, dc, vV int32
	var Zh, Zi, Zj, vW, Zk, Zl, Zm, im, vX, Zn, Zo, Zp, Zq, dd, Zr, Zs int32
	var n4, vY, in, vZ, v0, Zt, Zu, Zv, v1, v2, ck, v3, v4, v5, Zw, Zx int32
	var Zy, v6, v7, Zz, ZA, ZB, v8, v9, ZC, ZD, ZE, io, wa, ZF, ZG, ZH int32
	var ZI, de, ZJ, ZK, n5, wb, ip, wc, wd, ZL, ZM, ZN, we, wf, wg, k3 int32
	var ZO, wh, ZP, ZQ, X, df, wi, wj, wk, ZR, ZS, ZT, ZU, ZV, ZW, wl int32
	var ZX, ZY, wm, wn, wo, wp, ZZ, Z0, wq, wr, ws, Z1, Z2, wt, n6, wu int32
	var Z3, Z4, Z5, cQ, Z6, n7, Z7, Z8, gJ, Z9, n8, aaa, e8, wv, iq, ww int32
	var wx, wy, wz, wA, wB, n9, gK, wC, wD, wE, wF, aab, aac, aad, wG, wH int32
	var wI, wJ, wK, wL, aae, aaf, gL, oa, ob, aag, aah, e9, wM, gM, wN, wO int32
	var wP, wQ, wR, oc, od, wS, aai, aaj, aak, wT, wU, aal, aam, cR, aan, aao int32
	var gN, dS, wV, wW, aap, aaq, fa, wX, aar, aas, gO, wY, wZ, k4, gP, w0 int32
	var w1, w2, w3, w4, gQ, w5, w6, w7, w8, w9, bK, xa, xb, xc, xd, aat int32
	var aau, cl, gR, aav, aaw, fb, aax, aay, gS, xe, fc, xf, xg, xh, xi, aaz int32
	var aaA, gT, k5, aaB, gU, ir, xj, xk, xl, xm, gV, gW, xn, xo, xp, xq int32
	var gX, xr, xs, xt, xu, oe, xv, aaC, aaD, aaE, xw, xx, aaF, aaG, gY, a1 int32
	var xy, xz, xA, of, I, xB, xC, au, og, xD, aaH, aaI, A, xE, aaJ, aaK int32
	var xF, xG, xH, is, aaL, aaM, fd, xI, bV, xJ, xK, xL, aaN, aaO, aaP, xM int32
	var xN, aaQ, aaR, aaS, xO, xP, aaT, aaU, aaV, xQ, xR, aaW, aaX, aaY, xS, it int32
	var aaZ, aa0, aa1, aa2, dT, oh, aa3, aa4, oi, xT, iu, xU, fe, xV, xW, xX int32
	var xY, aa5, aa6, aa7, xZ, aa8, aa9, x0, x1, x2, k6, cm, x3, x4, aba, abb int32
	var abc, x5, x6, abd, abe, abf, x7, x8, abg, abh, abi, oj, x9, abj, abk, abl int32
	var iv, abm, abn, abo, abp, ff, abq, iw, ok, abr, abs, fg, ya, yb, abt, abu int32
	var abv, yc, abw, abx, yd, ix, ye, yf, yg, aby, abz, fh, abA, yh, abB, abC int32
	var abD, yi, yj, yk, yl, ym, yn, yo, yp, abE, abF, dg, abG, abH, fi, abI int32
	var abJ, gZ, g0, yq, yr, ys, yt, av, yu, yv, yw, yx, yy, k7, q, fj int32
	var yz, yA, y, yB, yC, yD, abK, p, g1, abL, abM, yE, yF, bW, yG, k8 int32
	var abN, abO, abP, abQ, bw, yH, abR, abS, abT, yI, abU, abV, abW, yJ, abX, abY int32
	var abZ, yK, ab0, ab1, ab2, yL, ab3, ab4, ab5, iy, ab6, ab7, ab8, ab9, cn, k9 int32
	var aca, acb, ol, yM, yN, yO, yP, yQ, yR, yS, acc, acd, ace, yT, acf, acg int32
	var yU, yV, yW, yX, om, dh, yY, ach, aci, acj, yZ, ack, acl, acm, iz, y0 int32
	var acn, aco, acp, acq, di, acr, iA, acs, act, acu, y1, acv, acw, y2, y3, y4 int32
	var acx, acy, dU, y5, on, cS, y6, acz, acA, acB, y7, acC, acD, acE, iB, acF int32
	var acG, acH, acI, fk, y8, acJ, iC, y9, fl, za, zb, zc, zd, ze, acK, acL int32
	var acM, zf, acN, acO, zg, zh, zi, zj, acP, acQ, fm, acR, zk, acS, acT, acU int32
	var zl, zm, zn, zo, zp, zq, zr, zs, acV, acW, fn, acX, acY, g2, zt, g3 int32
	var zu, zv, zw, zx, a2, zy, zz, zA, la, Q, zB, zC, a3, zD, zE, acZ int32
	var zF, Y, ac0, ac1, zG, zH, zI, bX, co, oo, ac2, ac3, ac4, ac5, bl, zJ int32
	var ac6, ac7, ac8, zK, ac9, ada, adb, zL, adc, add, ade, zM, adf, adg, adh, zN int32
	var adi, adj, adk, zO, adl, adm, adn, iD, ado, adp, adq, adr, bY, ads, adt, adu int32
	var op, zP, zQ, zR, zS, zT, zU, zV, adv, adw, adx, zW, ady, adz, zX, zY int32
	var zZ, z0, adA, adB, dV, adC, z1, z2, z3, z4, adD, adE, adF, z5, z6, z7 int32
	var z8, z9, Aa, Ab, Ac, adG, adH, g4, aw, g5, Ad, Ae, Af, bL, iE, Ag int32
	var Ah, cT, lb, oq, Ai, adI, adJ, dj, adK, adL, Aj, Ak, adM, adN, fo, Al int32
	var adO, Am, adP, adQ, adR, or, An, Ao, Ap, Aq, Ar, As, At, Au, adS, adT int32
	var g6, a4, Av, Aw, Ax, lc, J, ld, Ay, Az, ax, os, AA, adU, adV, R int32
	var adW, adX, AB, AC, AD, bM, adY, adZ, dk, le, bx, AE, AF, AG, ad0, ad1 int32
	var ad2, AH, AI, ad3, ad4, ad5, AJ, AK, ad6, ad7, ad8, AL, AM, ad9, aea, aeb int32
	var AN, AO, aec, aed, aee, AP, iF, aef, aeg, aeh, aei, dl, AQ, aej, aek, ael int32
	var ot, AR, iG, AS, fp, AT, AU, AV, AW, aem, aen, aeo, AX, aep, aeq, AY int32
	var AZ, A0, A1, aer, aes, dW, aet, A2, A3, A4, A5, aeu, aev, aew, A6, A7 int32
	var A8, A9, Ba, Bb, Bc, Bd, aex, aey, g7, bm, Be, Bf, Bg, a5, Bh, Bi int32
	var Bj, by, ou, Bk, aez, aeA, a6, Bl, ov, Bm, aeB, aeC, Bn, Bo, aeD, aeE int32
	var dX, ow, bZ, ox, Bp, Bq, aeF, aeG, aeH, Br, Bs, aeI, aeJ, aeK, Bt, Bu int32
	var aeL, aeM, aeN, Bv, Bw, aeO, aeP, aeQ, iH, aeR, aeS, aeT, aeU, dY, Bx, aeV int32
	var aeW, oy, By, iI, Bz, fq, BA, BB, BC, BD, BE, aeX, aeY, aeZ, BF, ae0 int32
	var ae1, BG, BH, BI, BJ, ae2, ae3, fr, ae4, BK, ae5, ae6, ae7, BL, BM, BN int32
	var BO, BP, BQ, BR, BS, ae8, ae9, g8, a7, BT, BU, BV, BW, ay, BX, BY int32
	var Z, BZ, oz, B0, afa, afb, z, B1, B2, afc, afd, B3, B4, oA, bn, b0 int32
	var B5, B6, B7, afe, aff, afg, B8, B9, afh, afi, afj, Ca, Cb, afk, afl, afm int32
	var Cc, Cd, afn, afo, afp, iJ, afq, afr, afs, aft, cp, lf, afu, afv, afw, oB int32
	var Ce, iK, afx, afy, afz, Cf, afA, afB, Cg, Ch, Ci, Cj, Ck, cq, Cl, afC int32
	var afD, afE, Cm, afF, afG, afH, Cn, afI, afJ, afK, Co, afL, afM, afN, iL, Cp int32
	var afO, afP, afQ, afR, cr, afS, afT, afU, oC, Cq, iM, afV, afW, afX, Cr, afY int32
	var afZ, Cs, Ct, oD, Cu, Cv, af0, af1, dZ, lg, lh, li, lj, oE, af2, Cw int32
	var Cx, Cy, Cz, af3, af4, af5, CA, CB, CC, CD, CE, CF, CG, CH, af6, af7 int32
	var g9, af8, af9, ha, CI, fs, CJ, CK, CL, CM, aga, agb, hb, a8, CN, CO int32
	var CP, CQ, CR, oF, K, CS, CT, az, CU, CV, agc, B, CW, CX, agd, age int32
	var CY, CZ, ft, bo, C0, C1, agf, agg, agh, C2, C3, agi, agj, agk, C4, C5 int32
	var agl, agm, agn, C6, C7, ago, agp, agq, oG, iN, agr, ags, agt, agu, cU, agv int32
	var agw, oH, C8, iO, agx, agy, agz, C9, agA, agB, Da, Db, lk, Dc, Dd, oI int32
	var dm, De, Df, agC, agD, agE, Dg, Dh, agF, agG, agH, oJ, iP, agI, agJ, agK int32
	var agL, dn, agM, iQ, agN, agO, agP, Di, agQ, agR, Dj, Dk, Dl, Dm, agS, agT int32
	var fu, agU, Dn, agV, agW, agX, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv, agY, agZ int32
	var hc, aA, Dw, Dx, Dy, aa, Dz, DA, DB, bp, DC, oK, DD, ag0, ag1, aB int32
	var iR, DE, ag2, ag3, DF, DG, DH, iS, ag4, ag5, fv, DI, cs, DJ, DK, ag6 int32
	var ag7, ag8, DL, DM, ag9, aha, ahb, DN, DO, ahc, ahd, ahe, DP, DQ, ahf, ahg int32
	var ahh, oL, iT, ahi, ahj, ahk, ahl, d0, ahm, ahn, oM, DR, iU, DS, fw, DT int32
	var DU, DV, DW, aho, ahp, ahq, DX, ahr, ahs, DY, iV, DZ, D0, aht, ahu, fx int32
	var ahv, D1, ahw, ahx, ahy, iW, D2, D3, D4, D5, D6, D7, D8, D9, ahz, ahA int32
	var hd, oN, Ea, aC, Eb, Ec, Ed, L, he, Ee, Ef, aD, iX, oO, Eg, ahB int32
	var ahC, C, Eh, ahD, ahE, Ei, Ej, ll, bz, ct, Ek, El, ahF, ahG, ahH, Em int32
	var En, ahI, ahJ, ahK, Eo, Ep, ahL, ahM, ahN, Eq, Er, ahO, ahP, ahQ, oP, iY int32
	var ahR, ahS, ahT, ahU, cu, ahV, ahW, ahX, oQ, Es, iZ, ahY, ahZ, ah0, Et, ah1 int32
	var ah2, Eu, Ev, Ew, cv, Ex, Ey, ah3, ah4, ah5, Ez, EA, ah6, ah7, ah8, EB int32
	var EC, ah9, aia, aib, ED, EE, aic, aid, aie, oR, i0, aif, aig, aih, aii, cw int32
	var aij, aik, ail, oS, EF, i1, aim, ain, aio, EG, aip, aiq, EH, EI, EJ, air int32
	var ais, d1, ait, EK, EL, EM, aiu, aiv, aiw, EN, EO, EP, EQ, ER, ES, ET int32
	var EU, EV, aix, aiy, fy, aiz, aiA, hf, fz, EW, EX, EY, EZ, aiB, aiC, hg int32
	var E0, aE, E1, E2, E3, E4, E5, E6, ab, fA, E7, E8, bq, oT, E9, Fa int32
	var Fb, aiD, N, Fc, aiE, aiF, Fd, Fe, oU, cx, Ff, Fg, aiG, aiH, aiI, Fh int32
	var Fi, aiJ, aiK, aiL, Fj, Fk, aiM, aiN, aiO, Fl, Fm, aiP, aiQ, aiR, oV, i2 int32
	var aiS, aiT, aiU, aiV, cV, aiW, aiX, oW, Fn, i3, aiY, aiZ, ai0, Fo, ai1, ai2 int32
	var Fp, Fq, lm, Fr, Fs, oX, do, Ft, Fu, ai3, ai4, ai5, Fv, Fw, ai6, ai7 int32
	var ai8, oY, i4, ai9, aja, ajb, ajc, dp, ajd, i5, aje, ajf, ajg, Fx, ajh, aji int32
	var Fy, Fz, FA, ajj, ajk, fB, FB, ajl, FC, ajm, ajn, ajo, FD, FE, FF, FG int32
	var FH, FI, FJ, FK, FL, ajp, ajq, hh, aF, FM, FN, FO, ln, bN, i6, FP int32
	var FQ, FR, cW, hi, oZ, FS, ajr, ajs, dq, ajt, aju, FT, FU, ajv, ajw, fC int32
	var o0, ajx, FV, FW, ajy, ajz, ajA, FX, FY, FZ, F0, F1, F2, F3, F4, ajB int32
	var ajC, hj, a9, F5, F6, F7, ba, lo, F8, F9, bA, i7, o1, Ga, ajD, ajE int32
	var bb, lp, Gb, Gc, Gd, Ge, Gf, Gg, ajF, ajG, Gh, Gi, o2, o3, cX, o4 int32
	var b1, Gj, Gk, ajH, ajI, ajJ, Gl, Gm, ajK, ajL, ajM, Gn, Go, ajN, ajO, ajP int32
	var Gp, Gq, ajQ, ajR, ajS, Gr, Gs, ajT, ajU, ajV, o5, i8, ajW, ajX, ajY, ajZ int32
	var cy, aj0, aj1, aj2, o6, Gt, i9, aj3, aj4, aj5, Gu, aj6, aj7, Gv, Gw, Gx int32
	var aj8, aj9, d2, aka, Gy, Gz, GA, akb, akc, akd, GB, GC, GD, GE, GF, GG int32
	var GH, GI, ake, akf, hk, akg, akh, hl, hm, fD, ja, GJ, GK, GL, GM, o7 int32
	var GN, aki, akj, hn, aG, GO, GP, GQ, GR, GS, bB, ho, GT, GU, jb, cz int32
	var GV, GW, GX, GY, GZ, G2, G4, akk, bO, Ha, Hb, akl, akm, Hc, Hd, dr int32
	var He, Hf, akn, ako, akp, Hg, Hh, akq, akr, aks, o8, jc, akt, aku, akv, akw int32
	var ds, akx, jd, aky, akz, akA, Hi, akB, akC, Hj, Hk, lq, Hl, Hm, akD, akE int32
	var fE, Hn, Ho, akF, Hp, Hq, akG, akH, akI, lr, Hr, Hs, Ht, Hu, Hv, Hw int32
	var Hx, Hy, akJ, akK, hp, je, Hz, aH, HA, HB, HC, bP, hq, HD, HE, cY int32
	var ls, o9, HF, akL, akM, dt, akN, akO, HG, HH, akP, akQ, fF, akR, HI, HJ int32
	var akS, akT, akU, HK, HL, HM, HN, HO, HP, HQ, HR, akV, akW, hr, aI, HS int32
	var HT, HU, lt, br, HV, HW, HX, HY, b2, pa, HZ, akX, akY, bC, H0, akZ int32
	var ak0, H1, H2, H3, du, pb, b3, H4, ak1, ak2, ak3, H5, ak4, ak5, ak6, H6 int32
	var ak7, ak8, ak9, H7, ala, alb, alc, H8, ald, ale, alf, jf, H9, alg, alh, ali int32
	var alj, cA, alk, all, alm, pc, Ia, jg, aln, alo, alp, Ib, alq, alr, Ic, Id int32
	var pd, Ie, If, als, alt, d3, alu, Ig, Ih, Ii, Ij, alv, alw, alx, Ik, Il int32
	var Im, In, Io, Ip, Iq, Ir, Is, It, Iu, aly, alz, fG, alA, alB, hs, jh int32
	var fH, lu, Iv, Iw, Ix, Iy, alC, alD, ht, bc, Iz, IA, IB, IC, ID, pe int32
	var bQ, lv, IE, IF, cZ, lw, IG, IH, alE, bR, alF, alG, II, IJ, IK, IL int32
	var dv, IM, alH, alI, alJ, IN, alK, alL, alM, ji, IO, alN, alO, alP, alQ, dw int32
	var alR, jj, alS, alT, alU, IP, alV, alW, IQ, IR, IS, IT, alX, alY, fI, alZ int32
	var IU, IV, al0, al1, al2, IW, IX, IY, IZ, I0, I1, I2, I3, al3, al4, hu int32
	var I4, aJ, I5, I6, I7, S, I8, I9, bd, pf, Ja, al5, al6, G, Jb, al7 int32
	var al8, Jc, Jd, pg, jk, al9, ama, fJ, b4, Je, Jf, amb, amc, amd, Jg, Jh int32
	var ame, amf, amg, Ji, Jj, amh, ami, amj, Jk, Jl, amk, aml, amm, Jm, Jn, amn int32
	var amo, amp, ph, jl, amq, amr, ams, amt, d4, amu, amv, pi, Jo, jm, Jp, fK int32
	var Jq, Jr, Js, Jt, amw, amx, amy, Ju, amz, amA, Jv, Jw, Jx, Jy, pj, jn int32
	var amB, amC, fL, cB, lx, Jz, JA, amD, amE, amF, JB, JC, amG, amH, amI, JD int32
	var JE, amJ, amK, amL, JF, JG, amM, amN, amO, pk, jo, amP, amQ, amR, amS, d5 int32
	var amT, amU, pl, JH, jp, JI, fM, JJ, JK, JL, JM, amV, amW, amX, JN, amY int32
	var amZ, JO, JP, JQ, JR, JS, am0, am1, fN, am2, JT, JU, am3, am4, am5, JV int32
	var JW, JX, JY, JZ, J0, J1, J2, am6, am7, hv, aK, ly, J3, J4, J5, O int32
	var pm, J6, J7, J8, aL, pn, J9, am8, am9, D, Ka, ana, anb, Kb, Kc, po int32
	var bD, pp, b5, Kd, Ke, anc, and, ane, Kf, Kg, anf, ang, anh, Kh, Ki, ani int32
	var anj, ank, Kj, Kk, anl, anm, ann, Kl, Km, ano, anp, anq, pq, jq, anr, ans int32
	var ant, anu, cC, anv, anw, anx, pr, Kn, jr, anz, anA, anB, Ko, anC, anD, Kp int32
	var Kq, Kr, Ks, lz, b6, Kt, Ku, anE, anF, anG, Kv, Kw, anH, anI, anJ, Kx int32
	var Ky, anK, anL, anM, Kz, KA, anN, anO, anP, ps, js, anQ, anR, anS, anT, cD int32
	var anU, anV, anW, pt, KB, jt, anX, anY, anZ, KC, an0, an1, KD, KE, pu, KF int32
	var KG, an2, an3, d6, an4, KH, KI, KJ, KK, an5, an6, an7, lA, KL, KM, KN int32
	var KO, KP, KQ, KR, KS, an8, an9, fO, pv, KT, aoa, aob, hw, fP, lB, KU int32
	var KV, KW, KX, aoc, aod, hx, aM, pw, KY, KZ, K0, K1, K2, lC, E, ju int32
	var K3, K4, T, K5, K6, K7, K8, aoe, r, px, K9, aof, aog, La, Lb, Lc int32
	var bs, lD, c0, Ld, aoh, aoi, aoj, aok, bE, Le, Lf, aol, aom, aon, Lg, Lh int32
	var aoo, aop, aoq, Li, Lj, aor, aos, aot, Lk, Ll, aou, aov, aow, Lm, Ln, aox int32
	var aoy, aoz, Lo, Lp, aoA, aoB, aoC, py, jv, aoD, aoE, aoF, aoG, b7, aoH, aoI int32
	var aoJ, pz, Lq, Lr, Ls, Lt, Lu, Lv, Lw, aoK, aoL, aoM, Lx, aoN, aoO, Ly int32
	var lE, Lz, LA, pA, cE, LB, aoP, aoQ, aoR, LC, aoS, aoT, aoU, LD, aoV, aoW int32
	var aoX, LE, aoY, aoZ, ao0, jw, LF, ao1, ao2, ao3, ao4, c1, ao5, ao6, pB, LG int32
	var jx, ao7, ao8, ao9, LH, apa, apb, LI, LJ, pC, LK, LL, pD, dx, LM, LN int32
	var apc, apd, ape, LO, LP, apf, apg, aph, pE, jy, api, apj, apk, apl, dy, apm int32
	var jz, apn, apo, app, LQ, apq, apr, LR, lF, LS, LT, aps, apt, d7, apu, LU int32
	var LV, LW, LX, apv, apw, apx, pF, LY, LZ, L0, L3, L5, L7, Ma, Mb, apy int32
	var apz, hy, aN, Mc, Md, Me, cF, Mf, Mg, d8, pG, Mh, apA, apB, fQ, Mi int32
	var apC, apD, Mj, Mk, Ml, apE, apF, fR, Mm, apG, Mn, apH, apI, apJ, Mo, Mp int32
	var Mq, Mr, Ms, Mt, Mu, Mv, apK, apL, hz, bt, hA, Mw, Mx, My, bF, jA int32
	var Mz, MA, lG, bS, pH, MB, apM, apN, bu, MC, MD, apO, apP, ME, MF, MG int32
	var pI, MH, MI, lH, dz, bT, MJ, apQ, apR, apS, MK, apT, apU, apV, ML, apW int32
	var apX, apY, MM, apZ, ap0, ap1, MN, ap2, ap3, ap4, jB, ap5, ap6, ap7, ap8, cG int32
	var ap9, aqa, aqb, pJ, MO, jC, aqc, aqd, aqe, MP, aqf, aqg, MQ, MR, MS, MT int32
	var aqh, aqi, d9, aqj, MU, MV, MW, aqk, aql, aqm, MX, MY, MZ, M0, M1, M2 int32
	var M3, M4, aqn, aqo, hB, aqp, aqq, hC, fS, M5, M6, M7, M8, aqr, aqs, hD int32
	var aO, M9, Na, Nb, Nc, Nd, lI, be, pK, Ne, Nf, bU, Ng, Nh, aqt, Ni int32
	var bv, aqu, aqv, Nj, Nk, dA, Nl, Nm, aqw, aqx, aqy, Nn, aqz, aqA, aqB, jD int32
	var No, aqC, aqD, aqE, aqF, dB, aqG, jE, aqH, aqI, aqJ, Np, aqK, aqL, Nq, Nr int32
	var Ns, Nt, Nu, aqM, aqN, fT, Nv, aqO, Nw, aqP, aqQ, aqR, Nx, Ny, Nz, NA int32
	var NB, NC, ND, NE, aqS, aqT, hE, bf, NF, NG, NH, lJ, aP, lK, NI, NJ int32
	var bG, pL, NK, aqU, aqV, bg, aqW, aqX, NL, NM, aqY, aqZ, ea, pM, b8, pN int32
	var NN, NO, aq0, aq1, aq2, NP, NQ, aq3, aq4, aq5, NR, NS, aq6, aq7, aq8, NT int32
	var NU, aq9, ara, arb, NV, jF, arc, ard, are, arf, eb, arg, arh, pO, NW, jG int32
	var NX, fU, NY, NZ, N0, N1, ari, arj, ark, N2, arl, arm, N3, N4, N5, N6 int32
	var arn, aro, fV, arp, N7, N8, arq, arr, ars, N9, Oa, Ob, Oc, Od, Oe, Of int32
	var Og, art, aru, hF, bh, Oh, Oi, Oj, pP, U, Ok, Ol, Om, On, pQ, Oo int32
	var Op, bi, pR, Oq, arv, arw, H, Or, arx, ary, Os, Ot, pS, bH, pT, b9 int32
	var Ou, Ov, Ow, arz, arA, arB, Ox, Oy, arC, arD, arE, Oz, OA, arF, arG, arH int32
	var OB, OC, arI, arJ, arK, OD, jH, arL, arM, arN, arO, cH, pU, arP, arQ, arR int32
	var pV, OE, jI, arS, arT, arU, OF, arV, arW, OG, OH, OI, OJ, cI, OK, arX int32
	var arY, arZ, OL, ar0, ar1, ar2, OM, ar3, ar4, ar5, ON, ar6, ar7, ar8, jJ, OO int32
	var ar9, asa, asb, asc, cJ, asd, ase, asf, pW, OP, jK, asg, ash, asi, OQ, asj int32
	var ask, OR, OS, OT, OU, asl, asm, ec, asn, OV, OW, OX, OY, aso, asp, asq int32
	var OZ, O0, O1, O2, O3, O4, O5, O6, asr, ass, fW, ast, asu, hG, fX, O7 int32
	var O8, O9, Pa, Pb, Pc, asv, asw, hH, Pd, Pe, Pf, Pg, Ph, Pi, Pj, Pk int32
	var Pl, Pm, Pn, Po, Pp, Pq, Pr, aQ, Ps, Pt, Pu, Pv, Pw, aR, Px, Py int32
	var Pz, PA, bI, PB, PC, asx, V, PD, asy, asz, PE, PF, pX, cK, PG, PH int32
	var asA, asB, asC, PI, PJ, asD, asE, asF, PK, PL, asG, asH, asI, PM, PN, asJ int32
	var asK, asL, pY, jL, asM, asN, asO, asP, c2, asQ, asR, pZ, PO, jM, asS, asT int32
	var asU, PP, asV, asW, PQ, PR, lL, PS, PT, lM, c3, PU, PV, asX, asY, asZ int32
	var lN, PW, PX, as0, as1, as2, p0, jN, as3, as4, as5, as6, dC, as7, jO, as8 int32
	var as9, ata, PY, atb, atc, PZ, P0, P1, P2, P3, atd, ate, fY, atf, P4, P5 int32
	var atg, ath, ati, P6, P7, P8, P9, Qa, Qb, Qc, Qd, hI, Qe, Qf, atj, atk int32
	var atl, Qg, Qh, Qi, Qj, Qk, Ql, Qm, lO, jP, Qn, p1, Qo, Qp, lP, p2 int32
	var Qq, Qr, Qs, Qt, Qu, Qv, lQ, lR, Qw, Qx, Qy, jQ, jR, jS, jT, Qz int32
	var QA, hJ, QB, QC, QD, QE, QF, QG, p3, p4, p5, p6, p7, p8, QH, QI int32
	var lS, lT, lU, lV, lW, lX, QJ, lY, lZ, l1, l2, l3, l4, fZ, QK, QL int32
	var QM, QN, QO, QP, QQ, QR, p9, QS, qa, l5, QT, QU, hK, qb, jU, qc int32
	var qd, QV, hL, qe, QW, QX, QY, QZ, Q0, Q1, Q2, Q3, Q4, Q5, Q6, Q7 int32
	var Q8, qf, qg, qh, qi, qj, Q9, Ra, Rb, Rc, Rd, qk, Re, Rf, Rg, Rh int32
	var Ri, Rj, Rk, Rl, Rm, hM, ql, l6, l7, l8, l9, ma, mb, mc, md, Rn int32
	var qm, qn, qo, qp, qq, qr, Ro, Rp, Rq, Rr, Rs, Rt, qs, me, jV, Ru int32
	var Rv, jW, jX, Rw, Rx, Ry, Rz, RA, RB, RC, RD, RE, RF, RG, RH, RI int32
	var RJ, RK, RL, RM, RN, RO, mf, mg, mh, mi, mj, mk, RP, jY, RQ, RR int32
	var RS, qt, ml, ed, ee, ef, eg, eh, ei, RT, qu, RU, RV, RW, RX, qv int32
	var qw, qx, qy, RY, RZ, R0, jZ, mm, mn, mo, mp, mq, mr, ej, ek, el int32
	var em, en, eo, ep, qz, qA, R1, R2, R3, R4, R5, R6, R7, R8, ms, qB int32
	var R9, Sa, Sb, qC, qD, Sc, mt, qE, Sd, Se, qF, qG, Sf, Sg, Sh, mu int32
	var mv, mw, mx, qH, qI, qJ, qK, qL, Si, Sj, Sk, Sl, Sm, Sn, So, qM int32
	var qN, qO, qP, qQ, qR, qS, Sp, Sq, Sr, Ss, St, qT, Su, qU, qV, qW int32
	var my, mz, mA, mB, Sv, Sw, Sx, Sy, Sz, SA, eq, er, es, et, eu, ev int32
	var SB, qX, qY, qZ, q0, q1, q2, SC, SD, ew, ex, ey, ez, eA, eB, eC int32
	var eD, SE, SF, SG, SH, SI, SJ, q3, SK, SL, SM, SN, SO, hN, hO, hP int32
	var q4, SP, j0, j1, j2, j3, SQ, mC, j4, SR, q5, q6, q7, q8, q9, SS int32
	var ra, ST, SU, SV, SW, SX, mD, mE, mF, mG, mH, mI, SY, SZ, S0, S1 int32
	var S2, S3, S4, S5, S6, S7, mJ, S8, S9, Ta, Tb, Tc, Td, Te, Tf, Tg int32
	var Th, mK, rb, rc, s, t, u, v, w, x, rd, re, rf, rg, rh, ri int32
	var rj, Ti, mL, mM, mN, mO, mP, Tj, f0, f1, f2, f3, f4, f5, f6, mQ int32
	var mR, mS, mT, mU, mV, mW, mX, Tk, Tl, rk, Tm, Tn, To, Tp, hQ, hR int32
	var hS, hT, hU, mY, mZ, m0, m1, m2, m3, Tq, Tr, Ts, Tt, Tu, Tv, Tw int32
	var Tx, Ty, Tz, rl, ca, cb, cc, cd, ce, cf, cg, rm, rn, ro, rp, rq int32
	var rr, rs, rt, TA, TB, ru, rv, m4, m5, m6, m7, m8, m9, TC, j5, cL int32
	var cM, cN, rw, rx, ry, rz, TD, TE, TF, TG, TH, TI, TJ, TK, hV, j6 int32
	var na, nb, nc, nd, ne, nf, ng, rA, j7, j8, j9, ka, kb, f7, f8, f9 int32
	var ga, gb, gc, TL, rB, rC, TM, TN, TO, TP, TQ, TR, TS, TT, TU, TV int32
	var TW, TX, TY, TZ, T0, T1, T2, T3, T4, T5, nh, ni, nj, nk, rD, T6 int32
	var T7, T8, T9, Ua, Ub, Uc, Ud, Ue, Uf, Ug, rE, rF, rG, rH, Uh, Ui int32
	var Uj, Uk, Ul, Um, Un, Uo, nl, nm, nn, no, np, nq, nr, ns, Up, rI int32
	var rJ, rK, Uq, Ur, Us, Ut, Uu, Uv, Uw, Ux, Uy, Uz, UA, UB, rL, rM int32
	var rN, UC, kc, kd, ke, kf, kg, UD, kh, ki, kj, kk, rO, UE, UF, UG int32
	var UH, UI, UJ, UK, eE, eF, eG, eH, eI, eJ, eK, eL, UL, bj, bk, eM int32
	var eN, eO, UM, nt, nu, nv, nw, nx, UN, UO, UP, UQ, UR, US, UT, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, UU, f, g, h, c, i, j, k, l int32
	var n, o, UV, UW, ac, ad, ae, af, ag, ah, ai, aj, ak, UX, UY, kl int32
	var km, kn, ko, kp, kq, kr, ks, al, am, an, ao, ap, aq, ar, as, UZ int32
	var U0, kt, ku, kv, kw, kx, ky, kz, aS, aT, aU, aV, aW, aX, aY, U1 int32
	var U2, hW, hX, hY, hZ, h0, h1, c4, c5, c6, c7, c8, c9, U3, U4, kA int32
	var kB, kC, kD, kE, h2, h3, h4, h5, h6, U5, U6, kF, gd, kG, kH, U7 int32
	var U8, dL, dM, dN, U9, Va, kI, kJ, ge, gf, Vb, Vc, Vd, atm, atn, ato int32
	var rP, rQ, Ve, Vf, Vg, Vh, d, e, atp, Vi, atq, atr, rR, Vj, ny, ats int32
	var Vk, Vl, att, atu, atv, atw, atx, aty, Vm, rS int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Vw, Yd, YH, YZ, Zd, Zr, ZJ, Z6, aa3, abq, abA, aca, acr, acJ, acR, ads
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = adt, adC, adO, aej, aek, aet, aeV, ae4, afu, afv, afS, afT, af2, agv, agM, agU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ahm, ahv, ahV, ahW, aij, aik, ait, aiW, ajd, ajl, ajx, aj0, aj1, aka, akx, akF
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = akR, alk, all, alu, alR, alZ, amu, amT, am2, anv, anw, anU, anV, an4, aoH, aoI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ao5, apm, apu, apG, ap9, aqa, aqj, aqG, aqO, arg, arp, arP, arQ, asd, ase, asn
	_, _, _ = asQ, as7, atf
	Vn = m.G0
	b = Vn - 256
	m.G0 = b
	Vo = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[0])))
	if rT == 0 {
		goto iS
	}
	if rT != l0 {
		goto iT
	}
	rS = 0
bI:
	m.G0 = b + 256
	return rS
iS:
	rU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < rU {
		goto iU
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = rU + 1
iU:
	rV = m.G1
	*(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[0]))) = l0
	kK = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[1]))) = kK
	nz = 0
	if kK != 0 {
		goto iV
	}
	d = nz
	e = 1
a:
	atp = m.G1
	Vi = *(*int32)(unsafe.Add(a, uint32(atp)+uint32(_consts[0])))
	if Vi == 0 {
		goto iW
	}
	atq = m.G1
	atr = *(*int32)(unsafe.Add(a, uint32(atq)+uint32(_consts[1])))
	if d^1|base.B2i32(atr == 0) != 0 {
		ny = Vi
		goto iX
	}
	rR = m.G1
	Fn874(m, rR+8492, e, rR+1234)
	a = m.M
	Vj = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[0])))
	if Vj == 0 {
		goto l
	}
	ny = Vj
iX:
	ats = m.G1
	*(*int32)(unsafe.Add(a, uint32(ats)+uint32(_consts[0]))) = 0
	Vk = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < Vk {
		goto l
	}
	Vl = Vk + -1
	*(*int32)(unsafe.Add(a, uint32(ny))) = Vl
	if Vl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ny)
	a = m.M
l:
	atx = m.G1
	aty = *(*int32)(unsafe.Add(a, uint32(atx)+uint32(_consts[0])))
	if aty != 0 {
		goto iY
	}
	Vm = -1
iZ:
	rS = Vm
	goto bI
iT:
	Vp = m.G1
	Vq = m.G6
	Vr = *(*int32)(unsafe.Add(a, uint32(Vq)))
	m.Env.PyErr_SetString(m, Vr, Vp+116364)
	a = m.M
	rS = -1
	goto bI
iV:
	rW = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < rW {
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(kK))) = rW + 1
i0:
	rX = m.G1
	rY = m.Env.PyImport_AddModuleRef(m, rX+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[2]))) = rY
	if rY == 0 {
		d = nz
		e = 1
		goto a
	}
	rZ = m.G1
	r0 = m.Env.PyImport_AddModuleRef(m, rZ+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[3]))) = r0
	if r0 == 0 {
		d = nz
		e = 1
		goto a
	}
	r1 = 0
	nA = m.G1
	Vs = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[0])))
	Vt = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[2])))
	Vu = m.Env.PyObject_SetAttrString(m, Vs, nA+93996, Vt)
	a = m.M
	if !(r1 <= Vu) {
		d = r1
		e = 1
		goto a
	}
	Vv = m.G7
	nB = *(*int32)(unsafe.Add(a, uint32(Vv)))
	if nB&-65536 == 51314688 {
		goto i1
	}
	r2 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(nB) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(nB)>>(uint(r2)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	nC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nC + 8497
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nC + 53884
	r3 = b + 48
	Vw = m.Env.PyOS_snprintf(m, r3, int32(200), nC+71310, b+r2)
	a = m.M
	r4 = 1
	nD = 0
	Vx = m.Env.PyErr_WarnEx(m, nD, r3, r4)
	a = m.M
	if Vx < nD {
		d = nD
		e = r4
		goto a
	}
i1:
	r5 = 0
	Vy = m.G1
	r6 = m.Env.PyTuple_New(m, r5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Vy)+uint32(_consts[4]))) = r6
	if r6 == 0 {
		d = r5
		e = 1
		goto a
	}
	r7 = 0
	r8 = m.G1
	r9 = m.Env.PyBytes_FromStringAndSize(m, r8+122704, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[5]))) = r9
	if r9 == 0 {
		d = r7
		e = 1
		goto a
	}
	sa = 0
	sb = m.G1
	sc = m.Env.PyUnicode_FromStringAndSize(m, sb+122704, sa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[6]))) = sc
	if sc == 0 {
		d = sa
		e = 1
		goto a
	}
	nE = 0
	bJ = m.Env.PyBytes_FromStringAndSize(m, nE, int32(6387))
	a = m.M
	if bJ == nE {
		d = nE
		e = 1
		goto a
	}
	h7 = bJ + 16
	sd = 0
	se = sd
	nF = sd
i2:
	Vz = m.G1
	VA = int32(*(*uint8)(unsafe.Add(a, uint32(Vz+159856+nF))))
	gg = se
	kL = VA | 65280
	eP = nF + 1
i3:
	if kL&1 == 0 {
		goto i4
	}
	VB = m.G1
	VC = int32(*(*uint8)(unsafe.Add(a, uint32(VB+159856+eP))))
	*(*uint8)(unsafe.Add(a, uint32(h7+gg))) = uint8(VC)
	sf = 1
	kN = gg + sf
	kO = eP + sf
i5:
	if 6387 <= uint32(kN) {
		goto i6
	}
	if kL&512 == 0 {
		se = kN
		nF = kO
		goto i2
	}
	gg = kN
	kL = int32(uint32(kL) >> 1)
	eP = kO
	goto i3
i6:
	if kO != 2905 {
		goto i7
	}
	nK = 0
	nL = nK
	kP = nK
	nM = nK
i8:
	VG = m.G1
	VH = int32(*(*uint16)(unsafe.Add(a, uint32(VG+158864+kP))))
	sj = VH & 511
	sk = 0
	kQ = m.Env.PyUnicode_DecodeUTF8(m, h7+nL, sj, sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kQ
	if kQ == sk {
		kR = kQ
		goto bJ
	}
	if uint32(nM) < 38 {
		kR = kQ
		goto bJ
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	VI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kR = VI
bJ:
	if kR != 0 {
		goto i9
	}
	sl = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < sl {
		goto bK
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = sm
	if sm != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bK:
	d = 0
	e = 1
	goto a
i4:
	sg = eP + 2
	VD = m.G1
	sh = VD + 159856 + eP
	si = int32(*(*int8)(unsafe.Add(a, uint32(sh))))
	nG = si & 255
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(sh+1))))
	if si <= -1 {
		goto ja
	}
	nH = sg
	kM = h8
	nI = nG
bL:
	nJ = kM + 3
	if nJ == 0 {
		goto jb
	}
	base.MemoryCopy(m, h7+gg, h7+(gg-(nI+kM))+-3, nJ)
jb:
	kN = nJ + gg
	kO = nH
	goto i5
ja:
	if !(base.I32_extend8_s(h8) < 0) {
		nH = sg
		kM = h8 & 31
		nI = h8<<2&384 + nG
		goto bL
	}
	VE = m.G1
	VF = int32(*(*uint8)(unsafe.Add(a, uint32(VE+159856+eP+2))))
	nH = eP + 3
	kM = VF
	nI = h8<<7&16256 + nG
	goto bL
bM:
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	d = Vg
	e = Vh
	goto a
i7:
	atm = m.G1
	atn = m.G6
	ato = *(*int32)(unsafe.Add(a, uint32(atn)))
	m.Env.PyErr_SetString(m, ato, atm+70322)
	a = m.M
	rP = 1
	rQ = 0
	Ve = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Ve {
		d = rQ
		e = rP
		goto a
	}
	Vf = Ve + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Vf
	if Vf != 0 {
		d = rQ
		e = rP
		goto a
	}
	Vg = rQ
	Vh = rP
	goto bM
jc:
	nN = sn
	kS = -116
jd:
	sp = m.G1
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(sp+159728+kS+116))))
	sr = m.Env.PyBytes_FromStringAndSize(m, h7+nN, sq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sp+905156+kS+1300))) = sr
	if sr != 0 {
		goto je
	}
	nO = 1
	nP = 0
	ss = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ss {
		d = nP
		e = nO
		goto a
	}
	st = ss + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = st
	if st == 0 {
		Vg = nP
		Vh = nO
		goto bM
	}
	d = nP
	e = nO
	goto a
i9:
	VJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(VJ+905156+kP+324))) = kR
	sn = nL + sj
	so = nM + 1
	if so != 215 {
		nL = sn
		kP = kP + 4
		nM = so
		goto i8
	}
	goto jc
jf:
	sv = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < sv {
		goto bN
	}
	sw = sv + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = sw
	if sw != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bN:
	nQ = 324
jg:
	sx = 1
	sy = 0
	VK = m.G1
	VL = *(*int32)(unsafe.Add(a, uint32(VK+905156+nQ)))
	VM = m.Env.PyObject_Hash(m, VL)
	a = m.M
	if VM == -1 {
		d = sy
		e = sx
		goto a
	}
	sz = nQ + 4
	if sz != 1300 {
		nQ = sz
		goto jg
	}
	VN = m.G1
	sA = m.Env.PyLong_FromLong(m, int32(10000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(VN)+uint32(_consts[7]))) = sA
	if sA == 0 {
		d = sy
		e = sx
		goto a
	}
	VO = m.Env.PyErr_Occurred(m)
	a = m.M
	if VO != 0 {
		goto h
	}
	VP = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = VP
	sB = 1
	h9 = m.Env.PyTuple_Pack(m, sB, b)
	a = m.M
	if h9 == 0 {
		goto jh
	}
	sC = m.G1
	sD = Fn854(m, 0, sC+742768, h9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[8]))) = sD
	sE = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < sE {
		sG = sD
		goto ji
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = sF
	if sF != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
jj:
	VQ = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(VQ)+uint32(_consts[8])))
	sG = VR
ji:
	if sG != 0 {
		goto bO
	}
jh:
	VS = m.Env.PyErr_Occurred(m)
	a = m.M
	if VS == 0 {
		goto bO
	}
	d = sB
	e = 1
	goto a
je:
	su = kS + 4
	if su != 0 {
		nN = nN + sq
		kS = su
		goto jd
	}
	goto jf
h:
	Vd = 1
	d = Vd
	e = Vd
	goto a
bO:
	VT = m.Env.PyErr_Occurred(m)
	a = m.M
	if VT != 0 {
		goto h
	}
	nR = m.G1
	VU = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[8])))
	sH = Fn854(m, VU, nR+742856, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[9]))) = sH
	if sH != 0 {
		goto jk
	}
	VV = m.Env.PyErr_Occurred(m)
	a = m.M
	if VV != 0 {
		goto h
	}
jk:
	VW = m.G1
	VX = *(*int32)(unsafe.Add(a, uint32(VW)+uint32(_consts[10])))
	if VX == 0 {
		goto jl
	}
	nS = m.G1
	VY = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[0])))
	VZ = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[11])))
	V0 = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[12])))
	V1 = m.Env.PyObject_SetAttr(m, VY, VZ, V0)
	a = m.M
	if V1 < 0 {
		goto h
	}
jl:
	nT = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if nT == 0 {
		goto h
	}
	V2 = m.G1
	V3 = m.Env.PyDict_GetItemString(m, nT, V2+8497)
	a = m.M
	if V3 != 0 {
		goto jm
	}
	sI = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[0])))
	V5 = m.Env.PyDict_SetItemString(m, nT, sI+8497, V4)
	a = m.M
	if V5 < 0 {
		goto h
	}
jm:
	V6 = Fn855(m)
	a = m.M
	if V6 < 0 {
		goto h
	}
	V7 = Fn856(m)
	a = m.M
	if V7 < 0 {
		goto h
	}
	V8 = Fn857(m)
	a = m.M
	if V8 < 0 {
		goto h
	}
	V9 = Fn858(m)
	a = m.M
	if V9 < 0 {
		goto h
	}
	Wa = Fn859(m)
	a = m.M
	if Wa < 0 {
		goto h
	}
	Wb = Fn860(m)
	a = m.M
	if Wb < 0 {
		goto h
	}
	nU = m.G1
	Wc = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Wc
	Wd = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Wd
	gh = 1
	We = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[15])))
	cO = Fn861(m, We, b+48, 2)
	a = m.M
	if cO == 0 {
		d = gh
		e = 7
		goto a
	}
	sJ = m.G1
	sK = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[14])))
	kT = 7
	sL = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[13])))
	gi = Fn862(m, cO, sL)
	a = m.M
	if gi == 0 {
		bj = kT
		bk = cO
		goto d
	}
	sM = 0
	Wf = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(Wf)+uint32(_consts[1])))
	Wh = m.Env.PyDict_SetItem(m, Wg, sL, gi)
	a = m.M
	if Wh < sM {
		kh = gi
		ki = kT
		kj = cO
		kk = sM
		goto E
	}
	sN = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < sN {
		goto bP
	}
	sO = sN + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = sO
	if sO != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
bP:
	gj = Fn862(m, cO, sK)
	a = m.M
	if gj == 0 {
		bj = kT
		bk = cO
		goto d
	}
	Wi = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[1])))
	Wk = m.Env.PyDict_SetItem(m, Wj, sK, gj)
	a = m.M
	if Wk < 0 {
		rL = gj
		rM = kT
		rN = cO
		goto ax
	}
	sP = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < sP {
		goto bQ
	}
	sQ = sP + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = sQ
	if sQ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
bQ:
	sR = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < sR {
		goto bR
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = sS
	if sS != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bR:
	ia = m.G1
	Wl = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Wl
	Wm = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Wm
	Wn = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Wn
	Wo = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Wo
	Wp = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[20])))
	aZ = Fn861(m, Wp, b+48, 4)
	a = m.M
	if aZ != 0 {
		goto jn
	}
	d = gh
	e = 8
	goto a
F:
	Vb = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < Vb {
		d = gh
		e = ge
		goto a
	}
	Vc = Vb + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = Vc
	if Vc != 0 {
		d = gh
		e = ge
		goto a
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
	d = gh
	e = ge
	goto a
X:
	if kJ == 0 {
		d = gh
		e = kI
		goto a
	}
	ge = kI
	gf = kJ
	goto F
t:
	U9 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < U9 {
		kI = dL
		kJ = dN
		goto X
	}
	Va = U9 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = Va
	if Va != 0 {
		kI = dL
		kJ = dN
		goto X
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
	kI = dL
	kJ = dN
	goto X
Y:
	if gd == 0 {
		goto ay
	}
	U7 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < U7 {
		goto ay
	}
	U8 = U7 + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = U8
	if U8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
ay:
	if kG == 0 {
		kI = kF
		kJ = kH
		goto X
	}
	dL = kF
	dM = kG
	dN = kH
	goto t
Z:
	U5 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < U5 {
		kF = h2
		gd = h3
		kG = h4
		kH = h6
		goto Y
	}
	U6 = U5 + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = U6
	if U6 != 0 {
		kF = h2
		gd = h3
		kG = h4
		kH = h6
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
	kF = h2
	gd = h3
	kG = h4
	kH = h6
	goto Y
aa:
	if kD == 0 {
		kF = kA
		gd = kB
		kG = kC
		kH = kE
		goto Y
	}
	h2 = kA
	h3 = kB
	h4 = kC
	h5 = kD
	h6 = kE
	goto Z
m:
	U3 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < U3 {
		kA = c4
		kB = c5
		kC = c6
		kD = c7
		kE = c8
		goto aa
	}
	U4 = U3 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = U4
	if U4 != 0 {
		kA = c4
		kB = c5
		kC = c6
		kD = c7
		kE = c8
		goto aa
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	kA = c4
	kB = c5
	kC = c6
	kD = c7
	kE = c8
	goto aa
G:
	if h1 == 0 {
		kA = hW
		kB = hX
		kC = hY
		kD = hZ
		kE = h0
		goto aa
	}
	c4 = hW
	c5 = hX
	c6 = hY
	c7 = hZ
	c8 = h0
	c9 = h1
	goto m
g:
	U1 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < U1 {
		hW = aS
		hX = aT
		hY = aU
		hZ = aV
		h0 = aW
		h1 = aX
		goto G
	}
	U2 = U1 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = U2
	if U2 != 0 {
		hW = aS
		hX = aT
		hY = aU
		hZ = aV
		h0 = aW
		h1 = aX
		goto G
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	hW = aS
	hX = aT
	hY = aU
	hZ = aV
	h0 = aW
	h1 = aX
	goto G
ab:
	if kz == 0 {
		hW = kt
		hX = ku
		hY = kv
		hZ = kw
		h0 = kx
		h1 = ky
		goto G
	}
	aS = kt
	aT = ku
	aU = kv
	aV = kw
	aW = kx
	aX = ky
	aY = kz
	goto g
e:
	UZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < UZ {
		kt = al
		ku = am
		kv = an
		kw = ao
		kx = aq
		ky = ar
		kz = as
		goto ab
	}
	U0 = UZ + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = U0
	if U0 != 0 {
		kt = al
		ku = am
		kv = an
		kw = ao
		kx = aq
		ky = ar
		kz = as
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	kt = al
	ku = am
	kv = an
	kw = ao
	kx = aq
	ky = ar
	kz = as
	goto ab
ac:
	if kp == 0 {
		kt = kl
		ku = km
		kv = kn
		kw = ko
		kx = kq
		ky = kr
		kz = ks
		goto ab
	}
	al = kl
	am = km
	an = kn
	ao = ko
	ap = kp
	aq = kq
	ar = kr
	as = ks
	goto e
f:
	UX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < UX {
		kl = ad
		km = ae
		kn = af
		ko = ag
		kp = ah
		kq = ai
		kr = aj
		ks = ak
		goto ac
	}
	UY = UX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = UY
	if UY != 0 {
		kl = ad
		km = ae
		kn = af
		ko = ag
		kp = ah
		kq = ai
		kr = aj
		ks = ak
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	kl = ad
	km = ae
	kn = af
	ko = ag
	kp = ah
	kq = ai
	kr = aj
	ks = ak
	goto ac
b:
	UV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < UV {
		goto bS
	}
	UW = UV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = UW
	if UW != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bS:
	if f == 0 {
		kl = g
		km = h
		kn = i
		ko = j
		kp = k
		kq = l
		kr = n
		ks = o
		goto ac
	}
	ac = f
	ad = g
	ae = h
	af = i
	ag = j
	ah = k
	ai = l
	aj = n
	ak = o
	goto f
k:
	UU = 0
	f = UU
	g = dD
	h = dE
	c = dF
	i = dG
	j = dH
	k = UU
	l = dI
	n = dJ
	o = dK
	goto b
bT:
	UT = 0
	dD = UN
	dE = UO
	dF = UP
	dG = UQ
	dH = UR
	dI = US
	dJ = UT
	dK = UT
	goto k
ad:
	UN = nt
	UO = nu
	UP = nv
	UQ = nw
	UR = 0
	US = nx
	goto bT
n:
	UM = 0
	nt = eM
	nu = UM
	nv = eN
	nw = UM
	nx = eO
	goto ad
d:
	eM = bj
	eN = bk
	eO = 0
	goto n
o:
	UL = 0
	f = eE
	g = eF
	h = eG
	c = eH
	i = eI
	j = eJ
	k = UL
	l = eK
	n = eL
	o = UL
	goto b
bU:
	eE = UE
	eF = UF
	eG = UG
	eH = UH
	eI = UI
	eJ = UJ
	eK = UK
	eL = 0
	goto o
E:
	rO = 0
	UE = kh
	UF = ki
	UG = rO
	UH = kj
	UI = rO
	UJ = kk
	UK = rO
	goto bU
H:
	UD = 0
	UE = kc
	UF = kd
	UG = UD
	UH = ke
	UI = kf
	UJ = UD
	UK = kg
	goto bU
ax:
	UC = 0
	kc = rL
	kd = rM
	ke = rN
	kf = UC
	kg = UC
	goto H
jn:
	kU = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[19])))
	sU = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[18])))
	sV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[17])))
	dO = 8
	sW = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[16])))
	gk = Fn862(m, aZ, sW)
	a = m.M
	if gk == 0 {
		bj = dO
		bk = aZ
		goto d
	}
	sX = 0
	Wq = m.G1
	Wr = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[1])))
	Ws = m.Env.PyDict_SetItem(m, Wr, sW, gk)
	a = m.M
	if Ws < sX {
		kh = gk
		ki = dO
		kj = aZ
		kk = sX
		goto E
	}
	sY = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < sY {
		goto bV
	}
	sZ = sY + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = sZ
	if sZ != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
bV:
	gl = Fn862(m, aZ, sV)
	a = m.M
	if gl == 0 {
		bj = dO
		bk = aZ
		goto d
	}
	s0 = 0
	Wt = m.G1
	Wu = *(*int32)(unsafe.Add(a, uint32(Wt)+uint32(_consts[1])))
	Wv = m.Env.PyDict_SetItem(m, Wu, sV, gl)
	a = m.M
	if Wv < s0 {
		kh = gl
		ki = dO
		kj = aZ
		kk = s0
		goto E
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < s1 {
		goto bW
	}
	s2 = s1 + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = s2
	if s2 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
bW:
	gm = Fn862(m, aZ, sU)
	a = m.M
	if gm == 0 {
		bj = dO
		bk = aZ
		goto d
	}
	s3 = 0
	Ww = m.G1
	Wx = *(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[1])))
	Wy = m.Env.PyDict_SetItem(m, Wx, sU, gm)
	a = m.M
	if Wy < s3 {
		kh = gm
		ki = dO
		kj = aZ
		kk = s3
		goto E
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < s4 {
		goto bX
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = s5
	if s5 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
bX:
	gn = Fn862(m, aZ, sT)
	a = m.M
	if gn == 0 {
		bj = dO
		bk = aZ
		goto d
	}
	Wz = m.G1
	WA = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[1])))
	WB = m.Env.PyDict_SetItem(m, WA, sT, gn)
	a = m.M
	if WB < 0 {
		rL = gn
		rM = dO
		rN = aZ
		goto ax
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < s6 {
		goto bY
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = s7
	if s7 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
bY:
	s8 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < s8 {
		goto bZ
	}
	s9 = s8 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = s9
	if s9 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bZ:
	ta = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = WC
	WD = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[22])))
	eQ = Fn861(m, WD, b+48, 1)
	a = m.M
	if eQ == 0 {
		d = 1
		e = 9
		goto a
	}
	tb = 9
	WE = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[21])))
	gp = Fn862(m, eQ, tc)
	a = m.M
	if gp == 0 {
		bj = tb
		bk = eQ
		goto d
	}
	WF = m.G1
	WG = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[1])))
	WH = m.Env.PyDict_SetItem(m, WG, tc, gp)
	a = m.M
	if WH < 0 {
		rL = gp
		rM = tb
		rN = eQ
		goto ax
	}
	td = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < td {
		goto b0
	}
	te = td + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = te
	if te != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
b0:
	tf = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < tf {
		goto b1
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = tg
	if tg != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
b1:
	th = m.G1
	WI = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = WI
	WJ = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[24])))
	eR = Fn861(m, WJ, b+48, 1)
	a = m.M
	if eR == 0 {
		d = 1
		e = 10
		goto a
	}
	ti = 10
	WK = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[23])))
	gq = Fn862(m, eR, tj)
	a = m.M
	if gq == 0 {
		bj = ti
		bk = eR
		goto d
	}
	WL = m.G1
	WM = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[1])))
	WN = m.Env.PyDict_SetItem(m, WM, tj, gq)
	a = m.M
	if !(0 <= WN) {
		eS = 0
		f = gq
		g = ti
		h = eS
		c = eR
		i = eS
		j = eS
		k = eS
		l = eS
		n = eS
		o = eS
		goto b
	}
	tk = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < tk {
		goto b2
	}
	tl = tk + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = tl
	if tl != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
b2:
	tm = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < tm {
		goto b3
	}
	tn = tm + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = tn
	if tn != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
b3:
	to = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = WO
	WP = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[26])))
	eT = Fn861(m, WP, b+48, 1)
	a = m.M
	if eT == 0 {
		d = 1
		e = 11
		goto a
	}
	tp = 11
	WQ = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[25])))
	gr = Fn862(m, eT, WR)
	a = m.M
	if gr == 0 {
		bj = tp
		bk = eT
		goto d
	}
	tq = m.G1
	WS = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[1])))
	WT = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[27])))
	WU = m.Env.PyDict_SetItem(m, WS, WT, gr)
	a = m.M
	if !(0 <= WU) {
		eU = 0
		f = gr
		g = tp
		h = eU
		c = eT
		i = eU
		j = eU
		k = eU
		l = eU
		n = eU
		o = eU
		goto b
	}
	tr = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < tr {
		goto b4
	}
	ts = tr + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = ts
	if ts != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
b4:
	tt = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < tt {
		goto b5
	}
	tu = tt + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = tu
	if tu != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
b5:
	nV = m.G1
	WV = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = WV
	WW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = WW
	WX = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[30])))
	cP = Fn861(m, WX, b+48, 2)
	a = m.M
	if cP == 0 {
		d = 1
		e = 12
		goto a
	}
	tv = m.G1
	tw = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[29])))
	kV = 12
	tx = *(*int32)(unsafe.Add(a, uint32(tv)+uint32(_consts[28])))
	gs = Fn862(m, cP, tx)
	a = m.M
	if gs == 0 {
		bj = kV
		bk = cP
		goto d
	}
	ty = 0
	WY = m.G1
	WZ = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[1])))
	W0 = m.Env.PyDict_SetItem(m, WZ, tx, gs)
	a = m.M
	if W0 < ty {
		kh = gs
		ki = kV
		kj = cP
		kk = ty
		goto E
	}
	tz = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < tz {
		goto b6
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = tA
	if tA != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
b6:
	gt = Fn862(m, cP, tw)
	a = m.M
	if gt == 0 {
		bj = kV
		bk = cP
		goto d
	}
	W1 = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(W1)+uint32(_consts[1])))
	W3 = m.Env.PyDict_SetItem(m, W2, tw, gt)
	a = m.M
	if !(0 <= W3) {
		eV = 0
		f = gt
		g = kV
		h = eV
		c = cP
		i = eV
		j = eV
		k = eV
		l = eV
		n = eV
		o = eV
		goto b
	}
	tB = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < tB {
		goto b7
	}
	tC = tB + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = tC
	if tC != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
b7:
	tD = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < tD {
		goto b8
	}
	tE = tD + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = tE
	if tE != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
b8:
	tF = m.G1
	W4 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W4
	W5 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[32])))
	eW = Fn861(m, W5, b+48, 1)
	a = m.M
	if eW == 0 {
		d = 1
		e = 18
		goto a
	}
	tG = 18
	W6 = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[31])))
	gu = Fn862(m, eW, tH)
	a = m.M
	if gu == 0 {
		bj = tG
		bk = eW
		goto d
	}
	W7 = m.G1
	W8 = *(*int32)(unsafe.Add(a, uint32(W7)+uint32(_consts[1])))
	W9 = m.Env.PyDict_SetItem(m, W8, tH, gu)
	a = m.M
	if !(0 <= W9) {
		eX = 0
		f = gu
		g = tG
		h = eX
		c = eW
		i = eX
		j = eX
		k = eX
		l = eX
		n = eX
		o = eX
		goto b
	}
	tI = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < tI {
		goto b9
	}
	tJ = tI + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = tJ
	if tJ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
b9:
	tK = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < tK {
		goto ca
	}
	tL = tK + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = tL
	if tL != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
ca:
	tM = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Xa
	Xb = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[34])))
	eY = Fn861(m, Xb, b+48, 1)
	a = m.M
	if eY == 0 {
		d = 1
		e = 19
		goto a
	}
	tN = 19
	Xc = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(Xc)+uint32(_consts[33])))
	gv = Fn862(m, eY, tO)
	a = m.M
	if gv == 0 {
		bj = tN
		bk = eY
		goto d
	}
	Xd = m.G1
	Xe = *(*int32)(unsafe.Add(a, uint32(Xd)+uint32(_consts[1])))
	Xf = m.Env.PyDict_SetItem(m, Xe, tO, gv)
	a = m.M
	if !(0 <= Xf) {
		eZ = 0
		f = gv
		g = tN
		h = eZ
		c = eY
		i = eZ
		j = eZ
		k = eZ
		l = eZ
		n = eZ
		o = eZ
		goto b
	}
	tP = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < tP {
		goto cb
	}
	tQ = tP + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = tQ
	if tQ != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
cb:
	tR = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < tR {
		goto cc
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = tS
	if tS != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
cc:
	tT = m.G1
	Xg = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Xg
	Xh = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[36])))
	e0 = Fn861(m, Xh, b+48, 1)
	a = m.M
	if e0 == 0 {
		d = 1
		e = 20
		goto a
	}
	tU = 20
	Xi = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[35])))
	gw = Fn862(m, e0, tV)
	a = m.M
	if gw == 0 {
		bj = tU
		bk = e0
		goto d
	}
	Xj = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[1])))
	Xl = m.Env.PyDict_SetItem(m, Xk, tV, gw)
	a = m.M
	if !(0 <= Xl) {
		e1 = 0
		f = gw
		g = tU
		h = e1
		c = e0
		i = e1
		j = e1
		k = e1
		l = e1
		n = e1
		o = e1
		goto b
	}
	tW = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < tW {
		goto cd
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = tX
	if tX != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
cd:
	tY = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < tY {
		goto ce
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = tZ
	if tZ != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
ce:
	t0 = m.G1
	Xm = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Xm
	Xn = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[38])))
	e2 = Fn861(m, Xn, b+48, 1)
	a = m.M
	if e2 == 0 {
		d = 1
		e = 21
		goto a
	}
	t1 = 21
	Xo = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(Xo)+uint32(_consts[37])))
	gx = Fn862(m, e2, t2)
	a = m.M
	if gx == 0 {
		bj = t1
		bk = e2
		goto d
	}
	Xp = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(Xp)+uint32(_consts[1])))
	Xr = m.Env.PyDict_SetItem(m, Xq, t2, gx)
	a = m.M
	if !(0 <= Xr) {
		e3 = 0
		f = gx
		g = t1
		h = e3
		c = e2
		i = e3
		j = e3
		k = e3
		l = e3
		n = e3
		o = e3
		goto b
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < t3 {
		goto cf
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = t4
	if t4 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
cf:
	t5 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < t5 {
		goto cg
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = t6
	if t6 != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
cg:
	t7 = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Xs
	Xt = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[40])))
	e4 = Fn861(m, Xt, b+48, 1)
	a = m.M
	if e4 == 0 {
		d = 1
		e = 22
		goto a
	}
	t8 = 22
	Xu = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[39])))
	gy = Fn862(m, e4, t9)
	a = m.M
	if gy == 0 {
		bj = t8
		bk = e4
		goto d
	}
	Xv = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(Xv)+uint32(_consts[1])))
	Xx = m.Env.PyDict_SetItem(m, Xw, t9, gy)
	a = m.M
	if !(0 <= Xx) {
		e5 = 0
		f = gy
		g = t8
		h = e5
		c = e4
		i = e5
		j = e5
		k = e5
		l = e5
		n = e5
		o = e5
		goto b
	}
	ua = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < ua {
		goto ch
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = ub
	if ub != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
ch:
	uc = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < uc {
		goto ci
	}
	ud = uc + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = ud
	if ud != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
ci:
	Xy = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(Xy)+uint32(_consts[23])))
	gz = Fn863(m, Xz)
	a = m.M
	if gz == 0 {
		goto cj
	}
	XA = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(XA)+uint32(_consts[11])))
	ib = Fn863(m, XB)
	a = m.M
	if ib != 0 {
		goto jo
	}
	rI = 26
	rJ = gz
	rK = 0
ck:
	Uq = rI
	Ur = 0
	Us = rJ
	Ut = rK
jp:
	Uu = 0
	Uv = Uq
	Uw = Uu
	Ux = Ur
	Uy = Uu
	Uz = Us
	UA = Ut
jq:
	UB = 0
	al = Uv
	am = Uw
	an = Ux
	ao = Uy
	ap = Uz
	aq = UA
	ar = UB
	as = UB
	goto e
cj:
	d = 1
	e = 26
	goto a
jo:
	ue = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ue
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ib
	gA = Fn864(m, gz, b+52, -2147483647, ue)
	a = m.M
	uf = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < uf {
		goto cl
	}
	ug = uf + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = ug
	if ug != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
cl:
	uh = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < uh {
		goto cm
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = ui
	if ui != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
cm:
	if gA == 0 {
		goto cj
	}
	uj = 0
	uk = m.G1
	XC = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[1])))
	XD = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[41])))
	XE = m.Env.PyDict_SetItem(m, XC, XD, gA)
	a = m.M
	if !(uj <= XE) {
		eM = 26
		eN = gA
		eO = uj
		goto n
	}
	ul = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < ul {
		goto cn
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = um
	if um != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
cn:
	XF = m.G1
	XG = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[27])))
	ic = Fn863(m, XG)
	a = m.M
	if ic == 0 {
		goto co
	}
	un = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = un
	XH = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(XH)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = XI
	gB = Fn864(m, ic, b+52, -2147483647, un)
	a = m.M
	uo = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < uo {
		goto cp
	}
	up = uo + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = up
	if up != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
cp:
	if gB == 0 {
		goto co
	}
	uq = 0
	ur = m.G1
	XJ = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[1])))
	XK = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[43])))
	XL = m.Env.PyDict_SetItem(m, XJ, XK, gB)
	a = m.M
	if uq <= XL {
		goto jr
	}
	eM = 28
	eN = gB
	eO = uq
	goto n
co:
	d = 1
	e = 28
	goto a
jr:
	us = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < us {
		goto cq
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = ut
	if ut != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
cq:
	XM = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(XM)+uint32(_consts[27])))
	id = Fn863(m, XN)
	a = m.M
	if id == 0 {
		goto cr
	}
	uu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uu
	XO = m.G1
	XP = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = XP
	gC = Fn864(m, id, b+52, -2147483647, uu)
	a = m.M
	uv = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < uv {
		goto cs
	}
	uw = uv + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = uw
	if uw != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
cs:
	if gC == 0 {
		goto cr
	}
	ux = 0
	uy = m.G1
	XQ = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[1])))
	XR = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[45])))
	XS = m.Env.PyDict_SetItem(m, XQ, XR, gC)
	a = m.M
	if ux <= XS {
		goto js
	}
	eM = 29
	eN = gC
	eO = ux
	goto n
cr:
	d = 1
	e = 29
	goto a
js:
	uz = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < uz {
		goto ct
	}
	uA = uz + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = uA
	if uA != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
ct:
	nW = 0
	nX = m.G1
	XT = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[4])))
	uB = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[46])))
	XU = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[47])))
	W = Fn865(m, nW, XT, uB, uB, XU, nW)
	a = m.M
	if W == 0 {
		d = 1
		e = 33
		goto a
	}
	dP = m.Env.PyDict_New(m)
	a = m.M
	if dP != 0 {
		goto jt
	}
	ni = 33
	nj = W
	nk = nW
az:
	rD = 0
	UN = ni
	UO = rD
	UP = nj
	UQ = rD
	UR = nk
	US = rD
	goto bT
ae:
	Up = 0
	f = Up
	g = nl
	h = nm
	c = nn
	i = no
	j = np
	k = nq
	l = nr
	n = ns
	o = Up
	goto b
cu:
	nl = Ui
	nm = Uj
	nn = Uk
	no = Ul
	np = Um
	nq = Un
	nr = Uo
	ns = 0
	goto ae
aA:
	Uh = 0
	Ui = rE
	Uj = Uh
	Uk = W
	Ul = Uh
	Um = rF
	Un = rG
	Uo = rH
	goto cu
cv:
	rE = 33
	rF = Ug
	rG = dP
	rH = 0
	goto aA
cw:
	Uf = 0
	Ui = Ua
	Uj = Uf
	Uk = Ub
	Ul = Uc
	Um = Uf
	Un = Ud
	Uo = Ue
	goto cu
cx:
	Ua = T6
	Ub = T7
	Uc = 0
	Ud = T8
	Ue = T9
	goto cw
jt:
	uC = 0
	uD = m.G1
	XV = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[48])))
	XW = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[49])))
	XX = m.Env.PyDict_SetItem(m, dP, XV, XW)
	a = m.M
	if XX < uC {
		Ug = uC
		goto cv
	}
	XY = *(*int32)(unsafe.Add(a, uint32(W)+4))
	XZ = m.G9
	X0 = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[50])))
	if XY != XZ {
		goto ju
	}
	X1 = m.Env.PyDict_SetItem(m, W, uE, dP)
	a = m.M
	uF = X1
jv:
	uG = 0
	if uF < uG {
		Ug = uG
		goto cv
	}
	uH = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < uH {
		goto cy
	}
	uI = uH + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = uI
	if uI != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
cy:
	X3 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X4 = m.G9
	X5 = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(X5)+uint32(_consts[48])))
	if X3 != X4 {
		goto jw
	}
	X6 = m.G5
	X7 = m.Env.PyDict_SetItem(m, W, uJ, X6)
	a = m.M
	uK = X7
jx:
	kW = 0
	if kW <= uK {
		goto jy
	}
	eM = 34
	eN = W
	eO = kW
	goto n
ju:
	X2 = m.Env.PyObject_SetItem(m, W, uE, dP)
	a = m.M
	uF = X2
	goto jv
jw:
	X8 = m.G5
	X9 = m.Env.PyObject_SetItem(m, W, uJ, X8)
	a = m.M
	uK = X9
	goto jx
jy:
	uL = m.G1
	Ya = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[4])))
	Yb = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[46])))
	Yc = m.G8
	ch = Fn866(m, Yc, Yb, Ya, W)
	a = m.M
	if ch == 0 {
		eM = 33
		eN = W
		eO = kW
		goto n
	}
	Yd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ch)
	a = m.M
	kX = 32
	Ye = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(Ye)+uint32(_consts[21])))
	gD = Fn863(m, Yf)
	a = m.M
	if gD == 0 {
		T6 = kX
		T7 = W
		T8 = ch
		T9 = kW
		goto cx
	}
	Yg = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Yg
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kY
	Yh = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(Yh)+uint32(_consts[51])))
	if e6 == kY {
		rE = kX
		rF = gD
		rG = ch
		rH = kY
		goto aA
	}
	uM = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < uM {
		goto jz
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = uM + 1
jz:
	ie = m.Env.PyObject_Vectorcall(m, gD, b+52, int32(-2147483648), e6)
	a = m.M
	uN = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < uN {
		goto cz
	}
	uO = uN + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = uO
	if uO != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
cz:
	uP = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < uP {
		goto cA
	}
	uQ = uP + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = uQ
	if uQ != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
cA:
	if ie == 0 {
		rE = kX
		rF = 0
		rG = ch
		rH = kY
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ch
	nY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = nY
	gE = Fn864(m, ie, b+52, -2147483647, nY)
	a = m.M
	uR = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < uR {
		goto cB
	}
	uS = uR + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = uS
	if uS != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
cB:
	if gE != 0 {
		goto jA
	}
	kZ = 0
	l6 = nY
	l7 = kX
	l8 = kZ
	l9 = W
	ma = kZ
	mb = kZ
	mc = ch
	md = kZ
aB:
	Rn = 0
	f = l6
	g = l7
	h = l8
	c = l9
	i = ma
	j = mb
	k = mc
	l = md
	n = Rn
	o = Rn
	goto b
cC:
	nh = 0
	al = T2
	am = nh
	an = nh
	ao = nh
	ap = T3
	aq = T4
	ar = nh
	as = T5
	goto e
cD:
	T1 = 0
	f = T1
	g = TT
	h = T1
	c = TU
	i = TV
	j = TW
	k = TX
	l = TY
	n = TZ
	o = T0
	goto b
cE:
	TT = TM
	TU = TN
	TV = 0
	TW = TO
	TX = TP
	TY = TQ
	TZ = TR
	T0 = TS
	goto cD
aC:
	TM = 38
	TN = a0
	TO = rB
	TP = rC
	TQ = 0
	TR = F
	TS = P
	goto cE
u:
	TL = 0
	dD = f7
	dE = TL
	dF = f8
	dG = f9
	dH = TL
	dI = ga
	dJ = gb
	dK = gc
	goto k
I:
	f7 = j7
	f8 = j8
	f9 = 0
	ga = j9
	gb = ka
	gc = kb
	goto u
af:
	rA = 0
	f = rA
	g = na
	h = rA
	c = nb
	i = nc
	j = rA
	k = nd
	l = ne
	n = nf
	o = ng
	goto b
aD:
	j6 = 0
	aS = 42
	aT = j6
	aU = j6
	aV = j6
	aW = j6
	aX = j6
	aY = db
	goto g
cF:
	hV = 0
	dD = TJ
	dE = hV
	dF = TK
	dG = hV
	dH = hV
	dI = hV
	dJ = hV
	dK = hV
	goto k
cG:
	TI = 0
	aS = TD
	aT = TE
	aU = TI
	aV = TF
	aW = TI
	aX = TG
	aY = TH
	goto g
aE:
	TD = rw
	TE = 0
	TF = rx
	TG = ry
	TH = rz
	goto cG
j:
	rw = cL
	rx = 0
	ry = cM
	rz = cN
	goto aE
aF:
	j5 = 0
	aS = 82
	aT = j5
	aU = j5
	aV = j5
	aW = j5
	aX = j5
	aY = dc
	goto g
ag:
	TC = 0
	dD = m4
	dE = m5
	dF = m6
	dG = m7
	dH = TC
	dI = m8
	dJ = m9
	dK = TC
	goto k
aG:
	rv = 0
	m4 = v4
	m5 = rv
	m6 = ck
	m7 = rv
	m8 = rv
	m9 = ru
	goto ag
cH:
	cL = 103
	cM = TB
	cN = X
	goto j
aH:
	TA = 0
	f = rm
	g = rn
	h = ro
	c = rp
	i = rq
	j = rr
	k = TA
	l = rs
	n = TA
	o = rt
	goto b
i:
	rm = ca
	rn = cb
	ro = cc
	rp = cd
	rq = ce
	rr = 0
	rs = cf
	rt = cg
	goto aH
cI:
	rl = 0
	ca = Tx
	cb = Ty
	cc = rl
	cd = Tz
	ce = rl
	cf = rl
	cg = X
	goto i
cJ:
	dD = Tq
	dE = Tr
	dF = Ts
	dG = Tt
	dH = Tu
	dI = Tv
	dJ = 0
	dK = Tw
	goto k
ah:
	Tq = mY
	Tr = mZ
	Ts = m0
	Tt = m1
	Tu = 0
	Tv = m2
	Tw = m3
	goto cJ
x:
	mY = hQ
	mZ = 0
	m0 = hR
	m1 = hS
	m2 = hT
	m3 = hU
	goto ah
cK:
	hQ = Tm
	hR = Tn
	hS = 0
	hT = To
	hU = Tp
	goto x
cL:
	rk = 0
	aS = 116
	aT = rk
	aU = rk
	aV = od
	aW = rk
	aX = Tl
	aY = cR
	goto g
ai:
	Tk = 0
	f = mQ
	g = mR
	h = mS
	c = mT
	i = mU
	j = Tk
	k = mV
	l = mW
	n = Tk
	o = mX
	goto b
v:
	mQ = f0
	mR = f1
	mS = 0
	mT = f2
	mU = f3
	mV = f4
	mW = f5
	mX = f6
	goto ai
aj:
	Tj = 0
	f0 = mL
	f1 = mM
	f2 = mN
	f3 = Tj
	f4 = mO
	f5 = Tj
	f6 = mP
	goto v
aI:
	Ti = 0
	ac = rd
	ad = re
	ae = rf
	af = Ti
	ag = rg
	ah = rh
	ai = Ti
	aj = ri
	ak = rj
	goto f
c:
	rd = s
	re = t
	rf = 0
	rg = u
	rh = v
	ri = w
	rj = x
	goto aI
aJ:
	rc = 0
	s = mK
	t = rb
	u = rc
	v = rc
	w = rc
	x = mK
	goto c
cM:
	f0 = Tc
	f1 = Td
	f2 = Te
	f3 = Tf
	f4 = Tg
	f5 = 0
	f6 = Th
	goto v
cN:
	Tb = 0
	f = Tb
	g = is
	h = Tb
	c = A
	i = S8
	j = fd
	k = I
	l = S9
	n = Ta
	o = au
	goto b
ak:
	S8 = bV
	S9 = 0
	Ta = mJ
	goto cN
cO:
	S7 = 0
	f = S7
	g = SZ
	h = S0
	c = S1
	i = S2
	j = S3
	k = S4
	l = S5
	n = S7
	o = S6
	goto b
al:
	SY = 0
	SZ = mD
	S0 = SY
	S1 = mE
	S2 = mF
	S3 = SY
	S4 = mG
	S5 = mH
	S6 = mI
	goto cO
cP:
	mD = ST
	mE = SU
	mF = SV
	mG = SW
	mH = 0
	mI = SX
	goto al
aK:
	ST = ra
	SU = A
	SV = 0
	SW = I
	SX = au
	goto cP
aL:
	SS = 0
	f0 = q5
	f1 = q6
	f2 = q7
	f3 = SS
	f4 = q8
	f5 = SS
	f6 = q9
	goto v
J:
	SR = 0
	mQ = j4
	mR = k6
	mS = cm
	mT = A
	mU = SR
	mV = I
	mW = SR
	mX = au
	goto ai
K:
	mC = 0
	f = y
	g = k8
	h = mC
	c = bW
	i = mC
	j = mC
	k = q
	l = mC
	n = bw
	o = p
	goto b
L:
	SQ = 0
	s = j0
	t = j1
	u = SQ
	v = j2
	w = SQ
	x = j3
	goto c
aM:
	s = y
	t = om
	u = dh
	v = q
	w = 0
	x = p
	goto c
cQ:
	SP = 0
	mQ = y
	mR = on
	mS = cS
	mT = dU
	mU = SP
	mV = q
	mW = SP
	mX = p
	goto ai
y:
	q4 = 0
	s = hN
	t = hO
	u = q4
	v = hP
	w = q4
	x = q4
	goto c
cR:
	s = SK
	t = SL
	u = 0
	v = SM
	w = SN
	x = SO
	goto c
cS:
	q3 = 0
	al = SF
	am = q3
	an = SG
	ao = q3
	ap = SH
	aq = q3
	ar = SI
	as = SJ
	goto e
p:
	SE = 0
	f = ew
	g = ex
	h = SE
	c = ey
	i = ez
	j = SE
	k = eA
	l = eB
	n = eC
	o = eD
	goto b
cT:
	SD = 0
	ew = bX
	ex = oo
	ey = co
	ez = SD
	eA = Q
	eB = SD
	eC = Y
	eD = a3
	goto p
z:
	ew = bX
	ex = oo
	ey = co
	ez = bl
	eA = Q
	eB = 0
	eC = Y
	eD = a3
	goto p
aN:
	SC = 0
	al = qX
	am = SC
	an = qY
	ao = qZ
	ap = q0
	aq = SC
	ar = q1
	as = q2
	goto e
q:
	SB = 0
	al = eq
	am = SB
	an = SB
	ao = er
	ap = es
	aq = et
	ar = eu
	as = ev
	goto e
cU:
	eq = Sw
	er = Sx
	es = Sy
	et = 0
	eu = Sz
	ev = SA
	goto q
am:
	Sv = 0
	c4 = my
	c5 = Sv
	c6 = mz
	c7 = Sv
	c8 = mA
	c9 = mB
	goto m
aO:
	my = qU
	mz = qV
	mA = 0
	mB = qW
	goto am
cV:
	al = Sq
	am = Sr
	an = Ss
	ao = St
	ap = qT
	aq = Su
	ar = qT
	as = 0
	goto e
aP:
	Sp = 0
	Uv = qP
	Uw = Sp
	Ux = Sp
	Uy = qQ
	Uz = qR
	UA = qS
	goto jq
aQ:
	qP = qM
	qQ = qN
	qR = qO
	qS = 0
	goto aP
cW:
	So = 0
	al = Si
	am = So
	an = Sj
	ao = Sk
	ap = Sl
	aq = Sm
	ar = Sn
	as = So
	goto e
aR:
	Si = qH
	Sj = 0
	Sk = qI
	Sl = qJ
	Sm = qK
	Sn = qL
	goto cW
an:
	qH = mu
	qI = mv
	qJ = mw
	qK = 0
	qL = mx
	goto aR
cX:
	qX = 214
	qY = 0
	qZ = J
	q0 = bM
	q1 = ax
	q2 = R
	goto aN
cY:
	Sh = 0
	f = Sg
	g = le
	h = bx
	c = dk
	i = Sh
	j = J
	k = bM
	l = Sh
	n = ax
	o = R
	goto b
aS:
	Sf = 0
	f = qG
	g = le
	h = bx
	c = dk
	i = Sf
	j = J
	k = bM
	l = Sf
	n = ax
	o = R
	goto b
cZ:
	qF = 0
	h2 = Sd
	h3 = qF
	h4 = qF
	h5 = Se
	h6 = qF
	goto Z
ao:
	qE = 0
	f = a6
	g = ow
	h = qE
	c = dX
	i = qE
	j = by
	k = mt
	l = bZ
	n = qE
	o = a5
	goto b
aT:
	Sc = 0
	s = a6
	t = qD
	u = by
	v = Sc
	w = Sc
	x = a5
	goto c
c0:
	qC = 0
	aS = 245
	aT = qC
	aU = qC
	aV = R9
	aW = qC
	aX = Sa
	aY = Sb
	goto g
ap:
	qB = 0
	f = ay
	g = B6
	h = qB
	c = b0
	i = qB
	j = bn
	k = ms
	l = qB
	n = z
	o = Z
	goto b
c1:
	R8 = 0
	ac = R1
	ad = R2
	ae = R8
	af = R3
	ag = R4
	ah = R5
	ai = R8
	aj = R6
	ak = R7
	goto f
M:
	qA = 0
	ac = ay
	ad = Ck
	ae = qA
	af = cq
	ag = bn
	ah = qA
	ai = qA
	aj = z
	ak = Z
	goto f
r:
	qz = 0
	f = ej
	g = ek
	h = qz
	c = el
	i = em
	j = qz
	k = qz
	l = en
	n = eo
	o = ep
	goto b
aq:
	ej = mm
	ek = mn
	el = mo
	em = mp
	en = 0
	eo = mq
	ep = mr
	goto r
c2:
	jZ = 0
	ac = g9
	ad = 265
	ae = jZ
	af = jZ
	ag = jZ
	ah = RZ
	ai = jZ
	aj = jZ
	ak = R0
	goto f
aU:
	RY = 0
	s = qv
	t = qw
	u = RY
	v = qx
	w = qy
	x = RY
	goto c
c3:
	qv = RV
	qw = RW
	qx = 0
	qy = RX
	goto aU
aV:
	RU = 0
	f7 = qu
	f8 = B
	f9 = RU
	ga = RU
	gb = K
	gc = az
	goto u
s:
	RT = 0
	ew = ed
	ex = ee
	ey = ef
	ez = RT
	eA = eg
	eB = RT
	eC = eh
	eD = ei
	goto p
aW:
	ml = 0
	f = ml
	g = oI
	h = ml
	c = B
	i = ml
	j = dm
	k = qt
	l = ml
	n = K
	o = az
	goto b
c4:
	RS = 0
	ej = RQ
	ek = RR
	el = B
	em = RS
	en = RS
	eo = K
	ep = az
	goto r
N:
	ew = aB
	ex = iS
	ey = aa
	ez = fv
	eA = cs
	eB = 0
	eC = bp
	eD = jY
	goto p
ar:
	RP = 0
	eE = mf
	eF = mg
	eG = RP
	eH = mh
	eI = mi
	eJ = RP
	eK = mj
	eL = mk
	goto o
c5:
	mf = RK
	mg = RL
	mh = RM
	mi = RN
	mj = 0
	mk = RO
	goto ar
c6:
	RK = RG
	RL = RH
	RM = RI
	RN = 0
	RO = RJ
	goto c5
c7:
	RF = 0
	hQ = RC
	hR = RD
	hS = RF
	hT = RF
	hU = RE
	goto x
c8:
	RB = 0
	f0 = Rw
	f1 = Rx
	f2 = Ry
	f3 = RB
	f4 = Rz
	f5 = RB
	f6 = RA
	goto v
O:
	ew = L
	ex = 311
	ey = aD
	ez = ct
	eA = jX
	eB = 0
	eC = bz
	eD = C
	goto p
P:
	ew = L
	ex = 319
	ey = aD
	ez = 0
	eA = jW
	eB = cv
	eC = bz
	eD = C
	goto p
c9:
	Rv = 0
	mY = Ru
	mZ = Rv
	m0 = bq
	m1 = N
	m2 = Rv
	m3 = ab
	goto ah
Q:
	f0 = cx
	f1 = oU
	f2 = bq
	f3 = N
	f4 = jV
	f5 = 0
	f6 = ab
	goto v
aX:
	me = 0
	f = me
	g = oX
	h = me
	c = bq
	i = N
	j = me
	k = qs
	l = me
	n = do
	o = ab
	goto b
da:
	Rt = 0
	ca = Ro
	cb = Rp
	cc = Rt
	cd = Rq
	ce = Rr
	cf = Rt
	cg = Rs
	goto i
aY:
	ca = qm
	cb = qn
	cc = qo
	cd = qp
	ce = qq
	cf = 0
	cg = qr
	goto i
jA:
	uT = 0
	uU = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[1])))
	Yj = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[46])))
	Yk = m.Env.PyDict_SetItem(m, Yi, Yj, gE)
	a = m.M
	if !(uT <= Yk) {
		ig = 0
		f = uT
		g = 33
		h = ig
		c = W
		i = ig
		j = ig
		k = ch
		l = ig
		n = ig
		o = gE
		goto b
	}
	uV = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < uV {
		goto db
	}
	uW = uV + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = uW
	if uW != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
db:
	uX = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < uX {
		goto dc
	}
	uY = uX + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = uY
	if uY != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
dc:
	uZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < uZ {
		goto dd
	}
	u0 = uZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = u0
	if u0 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dd:
	Yl = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(Yl)+uint32(_consts[46])))
	gF = Fn863(m, Ym)
	a = m.M
	if gF == 0 {
		d = 1
		e = 38
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gF
	nZ = 0
	u1 = 38
	at = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if at == nZ {
		ni = u1
		nj = gF
		nk = nZ
		goto az
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < u2 {
		goto de
	}
	u3 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = u3
	if u3 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
de:
	u4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < u4 {
		goto jB
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = u4 + 1
jB:
	P = Fn867(m, at)
	a = m.M
	if P == 0 {
		gG = 0
		f = gG
		g = u1
		h = gG
		c = at
		i = gG
		j = nZ
		k = at
		l = gG
		n = gG
		o = gG
		goto b
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < u5 {
		goto df
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = u6
	if u6 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
df:
	a0 = Fn868(m, P)
	a = m.M
	if a0 == 0 {
		T2 = 38
		T3 = at
		T4 = 0
		T5 = P
		goto cC
	}
	u7 = 0
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[52])))
	Yn = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[47])))
	F = Fn865(m, a0, P, u9, u9, Yn, u7)
	a = m.M
	if F == 0 {
		n0 = 0
		SZ = 38
		S0 = n0
		S1 = a0
		S2 = n0
		S3 = u7
		S4 = at
		S5 = n0
		S6 = P
		goto cO
	}
	if P == at {
		goto jC
	}
	va = 0
	Yo = m.G1
	Yp = m.Env.PyDict_SetItemString(m, F, Yo+95045, at)
	a = m.M
	if Yp < va {
		rB = va
		rC = at
		goto aC
	}
jC:
	vb = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < vb {
		goto dg
	}
	vc = vb + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = vc
	if vc != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
dg:
	da = m.Env.PyDict_New(m)
	a = m.M
	if da == 0 {
		j7 = 38
		j8 = a0
		j9 = 0
		ka = F
		kb = P
		goto I
	}
	vd = 0
	ve = m.G1
	Yq = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[53])))
	Yr = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[54])))
	Ys = m.Env.PyDict_SetItem(m, da, Yq, Yr)
	a = m.M
	if Ys < vd {
		rB = vd
		rC = da
		goto aC
	}
	Yt = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Yu = m.G9
	Yv = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(Yv)+uint32(_consts[50])))
	if Yt != Yu {
		goto jD
	}
	Yw = m.Env.PyDict_SetItem(m, F, vf, da)
	a = m.M
	vg = Yw
jE:
	vh = 0
	if vg < vh {
		rB = vh
		rC = da
		goto aC
	}
	vi = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < vi {
		goto dh
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = vj
	if vj != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
dh:
	Yy = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Yz = m.G9
	YA = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[53])))
	if Yy != Yz {
		goto jF
	}
	YB = m.G5
	YC = m.Env.PyDict_SetItem(m, F, vk, YB)
	a = m.M
	vl = YC
jG:
	k0 = 0
	if k0 <= vl {
		goto jH
	}
	j7 = 39
	j8 = a0
	j9 = k0
	ka = F
	kb = P
	goto I
jD:
	Yx = m.Env.PyObject_SetItem(m, F, vf, da)
	a = m.M
	vg = Yx
	goto jE
jF:
	YD = m.G5
	YE = m.Env.PyObject_SetItem(m, F, vk, YD)
	a = m.M
	vl = YE
	goto jG
jH:
	YF = m.G1
	YG = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[52])))
	ci = Fn866(m, a0, YG, P, F)
	a = m.M
	if ci == 0 {
		j7 = 38
		j8 = a0
		j9 = k0
		ka = F
		kb = P
		goto I
	}
	YH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	k1 = 37
	YI = m.G1
	YJ = *(*int32)(unsafe.Add(a, uint32(YI)+uint32(_consts[21])))
	gH = Fn863(m, YJ)
	a = m.M
	if gH == 0 {
		na = k1
		nb = a0
		nc = 0
		nd = ci
		ne = k0
		nf = F
		ng = P
		goto af
	}
	YK = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = YK
	n1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n1
	YL = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(YL)+uint32(_consts[51])))
	if e7 == 0 {
		na = k1
		nb = a0
		nc = gH
		nd = ci
		ne = n1
		nf = F
		ng = P
		goto af
	}
	vm = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < vm {
		goto jI
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = vm + 1
jI:
	ih = m.Env.PyObject_Vectorcall(m, gH, b+52, int32(-2147483648), e7)
	a = m.M
	vn = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < vn {
		goto di
	}
	vo = vn + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = vo
	if vo != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
di:
	vp = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < vp {
		goto dj
	}
	vq = vp + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = vq
	if vq != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
dj:
	if ih == 0 {
		na = k1
		nb = a0
		nc = 0
		nd = ci
		ne = n1
		nf = F
		ng = P
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ci
	n2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n2
	gI = Fn864(m, ih, b+52, -2147483647, n2)
	a = m.M
	vr = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < vr {
		goto dk
	}
	vs = vr + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = vs
	if vs != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
dk:
	if gI == 0 {
		vt = 0
		ew = n2
		ex = k1
		ey = a0
		ez = vt
		eA = ci
		eB = vt
		eC = F
		eD = P
		goto p
	}
	vu = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[1])))
	YN = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[52])))
	YO = m.Env.PyDict_SetItem(m, YM, YN, gI)
	a = m.M
	if !(0 <= YO) {
		k2 = 0
		f = gI
		g = 38
		h = k2
		c = a0
		i = k2
		j = k2
		k = ci
		l = k2
		n = F
		o = P
		goto b
	}
	vv = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < vv {
		goto dl
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = vw
	if vw != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
dl:
	vx = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < vx {
		goto dm
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = vy
	if vy != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
dm:
	vz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < vz {
		goto dn
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = vA
	if vA != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
dn:
	vB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < vB {
		goto do
	}
	vC = vB + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = vC
	if vC != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
do:
	vD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < vD {
		goto dp
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = vE
	if vE != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
dp:
	db = m.Env.PyDict_New(m)
	a = m.M
	if db == 0 {
		d = 1
		e = 42
		goto a
	}
	vF = m.G1
	YP = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[55])))
	YQ = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[56])))
	YR = m.Env.PyDict_SetItem(m, db, YP, YQ)
	a = m.M
	if YR < 0 {
		goto aD
	}
	vG = m.G1
	YS = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[57])))
	YT = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[49])))
	YU = m.Env.PyDict_SetItem(m, db, YS, YT)
	a = m.M
	if YU < 0 {
		goto aD
	}
	ii = m.G1
	vH = 0
	YV = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[58])))
	YW = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[47])))
	YX = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[1])))
	YY = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[59])))
	dQ = Fn869(m, ii+742144, vH, YV, YW, YX, YY)
	a = m.M
	if dQ == vH {
		goto aD
	}
	YZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dQ)+76)) = db
	ij = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < ij {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = ij + 1
	if ij == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = ij
	if ij != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
aZ:
	vI = 0
	vJ = m.G1
	Y0 = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[1])))
	Y1 = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[58])))
	Y2 = m.Env.PyDict_SetItem(m, Y0, Y1, dQ)
	a = m.M
	if !(vI <= Y2) {
		eM = 42
		eN = dQ
		eO = vI
		goto n
	}
	vK = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < vK {
		goto dq
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = vL
	if vL != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
dq:
	cj = m.Env.PyDict_New(m)
	a = m.M
	if cj == 0 {
		d = 1
		e = 62
		goto a
	}
	vM = 0
	n3 = 62
	vN = m.G1
	Y3 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[60])))
	Y4 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[61])))
	Y5 = m.Env.PyDict_SetItem(m, cj, Y3, Y4)
	a = m.M
	if Y5 < vM {
		ni = n3
		nj = cj
		nk = vM
		goto az
	}
	vO = 0
	vP = m.G1
	Y6 = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[57])))
	Y7 = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[54])))
	Y8 = m.Env.PyDict_SetItem(m, cj, Y6, Y7)
	a = m.M
	if Y8 < vO {
		ni = n3
		nj = cj
		nk = vO
		goto az
	}
	ik = m.G1
	vQ = 0
	Y9 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[62])))
	Za = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[47])))
	Zb = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[1])))
	Zc = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[63])))
	dR = Fn869(m, ik+742160, vQ, Y9, Za, Zb, Zc)
	a = m.M
	if dR == vQ {
		TJ = n3
		TK = cj
		goto cF
	}
	Zd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+76)) = cj
	il = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < il {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = il + 1
	if il == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = il
	if il != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
a0:
	vR = 0
	vS = m.G1
	Ze = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[1])))
	Zf = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[62])))
	Zg = m.Env.PyDict_SetItem(m, Ze, Zf, dR)
	a = m.M
	if !(vR <= Zg) {
		cL = 62
		cM = vR
		cN = dR
		goto j
	}
	vT = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < vT {
		goto dr
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = vU
	if vU != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
dr:
	dc = m.Env.PyDict_New(m)
	a = m.M
	if dc == 0 {
		d = 1
		e = 82
		goto a
	}
	vV = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[55])))
	Zi = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[56])))
	Zj = m.Env.PyDict_SetItem(m, dc, Zh, Zi)
	a = m.M
	if Zj < 0 {
		goto aF
	}
	vW = m.G1
	Zk = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[57])))
	Zl = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[46])))
	Zm = m.Env.PyDict_SetItem(m, dc, Zk, Zl)
	a = m.M
	if Zm < 0 {
		goto aF
	}
	im = m.G1
	vX = 0
	Zn = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[64])))
	Zo = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[47])))
	Zp = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[1])))
	Zq = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[65])))
	dd = Fn869(m, im+742176, vX, Zn, Zo, Zp, Zq)
	a = m.M
	if dd == vX {
		goto aF
	}
	Zr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	Zs = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(dd)+64)) = n4
	vY = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < vY {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(n4))) = vY + 1
jJ:
	*(*int32)(unsafe.Add(a, uint32(dd)+76)) = dc
	in = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < in {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = in + 1
	if in == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = in
	if in != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
a1:
	vZ = 0
	v0 = m.G1
	Zt = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[1])))
	Zu = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[64])))
	Zv = m.Env.PyDict_SetItem(m, Zt, Zu, dd)
	a = m.M
	if !(vZ <= Zv) {
		eM = 82
		eN = dd
		eO = vZ
		goto n
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < v1 {
		goto ds
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = v2
	if v2 != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ds:
	ck = m.Env.PyDict_New(m)
	a = m.M
	if ck == 0 {
		d = 1
		e = 90
		goto a
	}
	v3 = 0
	v4 = 90
	v5 = m.G1
	Zw = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[55])))
	Zx = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[56])))
	Zy = m.Env.PyDict_SetItem(m, ck, Zw, Zx)
	a = m.M
	if Zy < v3 {
		ru = v3
		goto aG
	}
	v6 = 0
	v7 = m.G1
	Zz = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[60])))
	ZA = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[61])))
	ZB = m.Env.PyDict_SetItem(m, ck, Zz, ZA)
	a = m.M
	if ZB < v6 {
		ru = v6
		goto aG
	}
	v8 = 0
	v9 = m.G1
	ZC = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[57])))
	ZD = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[52])))
	ZE = m.Env.PyDict_SetItem(m, ck, ZC, ZD)
	a = m.M
	if ZE < v8 {
		ru = v8
		goto aG
	}
	io = m.G1
	wa = 0
	ZF = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[67])))
	ZG = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[47])))
	ZH = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[1])))
	ZI = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[68])))
	de = Fn869(m, io+742192, wa, ZF, ZG, ZH, ZI)
	a = m.M
	if de == wa {
		TJ = v4
		TK = ck
		goto cF
	}
	ZJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, de)
	a = m.M
	ZK = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(ZK)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(de)+64)) = n5
	wb = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < wb {
		goto jK
	}
	*(*int32)(unsafe.Add(a, uint32(n5))) = wb + 1
jK:
	*(*int32)(unsafe.Add(a, uint32(de)+76)) = ck
	ip = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ip {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ip + 1
	if ip == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = ip
	if ip != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
a2:
	wc = 0
	wd = m.G1
	ZL = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[1])))
	ZM = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[67])))
	ZN = m.Env.PyDict_SetItem(m, ZL, ZM, de)
	a = m.M
	if !(wc <= ZN) {
		cL = 90
		cM = wc
		cN = de
		goto j
	}
	we = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < we {
		goto dt
	}
	wf = we + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = wf
	if wf != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
dt:
	wg = 0
	k3 = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[4])))
	wh = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[70])))
	ZP = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[47])))
	ZQ = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[71])))
	X = Fn865(m, wg, ZO, wh, wh, ZP, ZQ)
	a = m.M
	if X == 0 {
		d = 1
		e = 103
		goto a
	}
	df = m.Env.PyDict_New(m)
	a = m.M
	if df == 0 {
		TB = wg
		goto cH
	}
	wi = 0
	wj = 103
	wk = m.G1
	ZR = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[72])))
	ZS = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[73])))
	ZT = m.Env.PyDict_SetItem(m, df, ZR, ZS)
	a = m.M
	if !(wi <= ZT) {
		j7 = wj
		j8 = df
		j9 = 0
		ka = wi
		kb = X
		goto I
	}
	ZU = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ZV = m.G9
	ZW = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[50])))
	if ZU != ZV {
		goto jL
	}
	ZX = m.Env.PyDict_SetItem(m, X, wl, df)
	a = m.M
	wm = ZX
jM:
	wn = 0
	if wm < wn {
		Tx = wn
		Ty = wj
		Tz = df
		goto cI
	}
	wo = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < wo {
		goto du
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = wp
	if wp != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
du:
	ZZ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	Z0 = m.G9
	wq = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[7])))
	ws = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[72])))
	if ZZ != Z0 {
		goto jN
	}
	Z1 = m.Env.PyDict_SetItem(m, X, ws, wr)
	a = m.M
	wt = Z1
jO:
	n6 = 0
	if n6 <= wt {
		goto jP
	}
	cL = 111
	cM = n6
	cN = X
	goto j
jL:
	ZY = m.Env.PyObject_SetItem(m, X, wl, df)
	a = m.M
	wm = ZY
	goto jM
jN:
	Z2 = m.Env.PyObject_SetItem(m, X, ws, wr)
	a = m.M
	wt = Z2
	goto jO
jP:
	wu = m.G1
	Z3 = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[4])))
	Z4 = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[70])))
	Z5 = m.G8
	cQ = Fn866(m, Z5, Z4, Z3, X)
	a = m.M
	if cQ == 0 {
		TB = n6
		goto cH
	}
	Z6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cQ)
	a = m.M
	n7 = 102
	Z7 = m.G1
	Z8 = *(*int32)(unsafe.Add(a, uint32(Z7)+uint32(_consts[21])))
	gJ = Fn863(m, Z8)
	a = m.M
	if gJ == 0 {
		Tm = n7
		Tn = cQ
		To = 0
		Tp = X
		goto cK
	}
	Z9 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z9
	n8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n8
	aaa = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(aaa)+uint32(_consts[51])))
	if e8 == n8 {
		wA = gJ
		goto jQ
	}
	wv = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < wv {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = wv + 1
jR:
	iq = m.Env.PyObject_Vectorcall(m, gJ, b+52, int32(-2147483648), e8)
	a = m.M
	ww = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < ww {
		goto dv
	}
	wx = ww + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = wx
	if wx != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
dv:
	wy = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < wy {
		goto dw
	}
	wz = wy + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = wz
	if wz != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
dw:
	if iq != 0 {
		goto jS
	}
	wA = 0
jQ:
	wB = 0
	Tq = n7
	Tr = wB
	Ts = cQ
	Tt = wB
	Tu = wA
	Tv = n8
	Tw = X
	goto cJ
jS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	n9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n9
	gK = Fn864(m, iq, b+52, -2147483647, n9)
	a = m.M
	wC = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < wC {
		goto dx
	}
	wD = wC + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = wD
	if wD != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
dx:
	if gK == 0 {
		Tx = n9
		Ty = n7
		Tz = cQ
		goto cI
	}
	wE = 0
	wF = m.G1
	aab = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[1])))
	aac = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[70])))
	aad = m.Env.PyDict_SetItem(m, aab, aac, gK)
	a = m.M
	if !(wE <= aad) {
		j7 = 103
		j8 = cQ
		j9 = wE
		ka = gK
		kb = X
		goto I
	}
	wG = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < wG {
		goto dy
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = wH
	if wH != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
dy:
	wI = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < wI {
		goto dz
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = wJ
	if wJ != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
dz:
	wK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < wK {
		goto dA
	}
	wL = wK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = wL
	if wL != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
dA:
	aae = m.G1
	aaf = *(*int32)(unsafe.Add(a, uint32(aae)+uint32(_consts[29])))
	gL = Fn863(m, aaf)
	a = m.M
	if gL == 0 {
		d = 1
		e = 114
		goto a
	}
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oa
	ob = m.G1
	aag = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aag
	aah = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aah
	e9 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[76])))
	if e9 == oa {
		wR = gL
		goto jT
	}
	wM = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < wM {
		goto jU
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = wM + 1
jU:
	gM = m.Env.PyObject_Vectorcall(m, gL, b+52, int32(-2147483647), e9)
	a = m.M
	wN = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < wN {
		goto dB
	}
	wO = wN + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = wO
	if wO != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
dB:
	wP = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < wP {
		goto dC
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = wQ
	if wQ != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
dC:
	if gM != 0 {
		goto jV
	}
	wR = 0
jT:
	oc = 0
	hW = 114
	hX = oc
	hY = oc
	hZ = oa
	h0 = oc
	h1 = wR
	goto G
jV:
	od = 0
	wS = m.G1
	aai = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[1])))
	aaj = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[74])))
	aak = m.Env.PyDict_SetItem(m, aai, aaj, gM)
	a = m.M
	if !(od <= aak) {
		rw = 114
		rx = od
		ry = 0
		rz = gM
		goto aE
	}
	wT = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < wT {
		goto dD
	}
	wU = wT + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = wU
	if wU != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
dD:
	aal = m.G1
	aam = *(*int32)(unsafe.Add(a, uint32(aal)+uint32(_consts[16])))
	cR = Fn863(m, aam)
	a = m.M
	if cR == 0 {
		d = 1
		e = 116
		goto a
	}
	aan = m.G1
	aao = *(*int32)(unsafe.Add(a, uint32(aan)+uint32(_consts[70])))
	gN = Fn863(m, aao)
	a = m.M
	if gN == 0 {
		Tl = 0
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gN
	dS = Fn870(m, b+48, 1)
	a = m.M
	if dS == 0 {
		Tl = gN
		goto cL
	}
	wV = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < wV {
		goto dE
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = wW
	if wW != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
dE:
	aap = m.G1
	aaq = *(*int32)(unsafe.Add(a, uint32(aap)+uint32(_consts[18])))
	fa = Fn863(m, aaq)
	a = m.M
	if fa != 0 {
		goto jW
	}
	wX = 0
	wY = wX
	wZ = wX
jX:
	k4 = 0
	ac = dS
	ad = 116
	ae = k4
	af = k4
	ag = k4
	ah = wY
	ai = k4
	aj = wZ
	ak = cR
	goto f
jY:
	gP = Fn871(m, fa, gO)
	a = m.M
	if gP != 0 {
		goto jZ
	}
	w0 = 0
	ej = dS
	ek = 116
	el = gO
	em = w0
	en = w0
	eo = fa
	ep = cR
	goto r
jW:
	aar = m.G1
	aas = *(*int32)(unsafe.Add(a, uint32(aar)+uint32(_consts[35])))
	gO = Fn863(m, aas)
	a = m.M
	if gO != 0 {
		goto jY
	}
	wY = 0
	wZ = fa
	goto jX
jZ:
	w1 = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < w1 {
		goto dF
	}
	w2 = w1 + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = w2
	if w2 != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
dF:
	w3 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < w3 {
		goto dG
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = w4
	if w4 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dS
	gQ = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if gQ == 0 {
		w5 = 0
		s = dS
		t = 116
		u = w5
		v = gP
		w = w5
		x = cR
		goto c
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < w6 {
		goto dH
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = w7
	if w7 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
dH:
	w8 = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < w8 {
		goto dI
	}
	w9 = w8 + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = w9
	if w9 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
dI:
	bK = Fn871(m, cR, gQ)
	a = m.M
	if bK == 0 {
		Tm = 116
		Tn = gQ
		To = 0
		Tp = cR
		goto cK
	}
	xa = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < xa {
		goto dJ
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = xb
	if xb != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
dJ:
	xc = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < xc {
		goto dK
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = xd
	if xd != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
dK:
	aat = m.G1
	aau = *(*int32)(unsafe.Add(a, uint32(aat)+uint32(_consts[17])))
	cl = Fn863(m, aau)
	a = m.M
	if cl == 0 {
		rI = 116
		rJ = bK
		rK = 0
		goto ck
	}
	gR = 116
	aav = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(aav)+uint32(_consts[18])))
	fb = Fn863(m, aaw)
	a = m.M
	if fb == 0 {
		T6 = gR
		T7 = cl
		T8 = bK
		T9 = 0
		goto cx
	}
	aax = m.G1
	aay = *(*int32)(unsafe.Add(a, uint32(aax)+uint32(_consts[35])))
	gS = Fn863(m, aay)
	a = m.M
	if gS == 0 {
		xe = 0
		mD = gR
		mE = cl
		mF = xe
		mG = bK
		mH = xe
		mI = fb
		goto al
	}
	fc = Fn871(m, fb, gS)
	a = m.M
	if fc == 0 {
		mL = gS
		mM = gR
		mN = cl
		mO = bK
		mP = fb
		goto aj
	}
	xf = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < xf {
		goto dL
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = xg
	if xg != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
dL:
	xh = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < xh {
		goto dM
	}
	xi = xh + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = xi
	if xi != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
dM:
	aaz = m.G1
	aaA = *(*int32)(unsafe.Add(a, uint32(aaz)+uint32(_consts[70])))
	gT = Fn863(m, aaA)
	a = m.M
	if gT == 0 {
		k5 = 0
		nl = gR
		nm = k5
		nn = cl
		no = k5
		np = k5
		nq = bK
		nr = k5
		ns = fc
		goto ae
	}
	aaB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aaB
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gT
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fc
	gU = m.Env.PyTuple_FromArray(m, b+48, int32(3))
	a = m.M
	if gU == 0 {
		ir = 0
		f = gT
		g = gR
		h = ir
		c = cl
		i = ir
		j = ir
		k = bK
		l = ir
		n = fc
		o = ir
		goto b
	}
	xj = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < xj {
		goto dN
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = xk
	if xk != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
dN:
	xl = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < xl {
		goto dO
	}
	xm = xl + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = xm
	if xm != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
dO:
	gV = Fn871(m, cl, gU)
	a = m.M
	if gV == 0 {
		gW = 0
		f = gW
		g = gR
		h = gW
		c = cl
		i = gW
		j = gW
		k = bK
		l = gW
		n = gW
		o = gU
		goto b
	}
	xn = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < xn {
		goto dP
	}
	xo = xn + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = xo
	if xo != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
dP:
	xp = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < xp {
		goto dQ
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = xq
	if xq != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
dQ:
	gX = Fn872(m, bK, gV)
	a = m.M
	if gX == 0 {
		hN = gV
		hO = 116
		hP = bK
		goto y
	}
	xr = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < xr {
		goto dR
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = xs
	if xs != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
dR:
	xt = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < xt {
		goto dS
	}
	xu = xt + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = xu
	if xu != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
dS:
	oe = 0
	xv = m.G1
	aaC = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[1])))
	aaD = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[77])))
	aaE = m.Env.PyDict_SetItem(m, aaC, aaD, gX)
	a = m.M
	if !(oe <= aaE) {
		cL = 116
		cM = oe
		cN = gX
		goto j
	}
	xw = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < xw {
		goto dT
	}
	xx = xw + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = xx
	if xx != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
dT:
	aaF = m.G1
	aaG = *(*int32)(unsafe.Add(a, uint32(aaF)+uint32(_consts[13])))
	gY = Fn863(m, aaG)
	a = m.M
	if gY == 0 {
		d = 1
		e = 119
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gY
	a1 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a1 == 0 {
		cL = 119
		cM = oe
		cN = gY
		goto j
	}
	xy = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < xy {
		goto dU
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = xz
	if xz != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
dU:
	xA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < xA {
		goto j0
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = xA + 1
j0:
	of = 119
	I = Fn867(m, a1)
	a = m.M
	if I == 0 {
		mK = a1
		rb = of
		goto aJ
	}
	xB = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < xB {
		goto dV
	}
	xC = xB + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = xC
	if xC != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
dV:
	au = Fn868(m, I)
	a = m.M
	if au == 0 {
		hN = a1
		hO = of
		hP = I
		goto y
	}
	og = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[75])))
	aaH = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[47])))
	aaI = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[78])))
	A = Fn865(m, au, I, xD, xD, aaH, aaI)
	a = m.M
	if A == 0 {
		j0 = a1
		j1 = of
		j2 = I
		j3 = au
		goto L
	}
	if I == a1 {
		goto j1
	}
	xE = 0
	aaJ = m.G1
	aaK = m.Env.PyDict_SetItemString(m, A, aaJ+95045, a1)
	a = m.M
	if !(xE <= aaK) {
		Tc = a1
		Td = 119
		Te = A
		Tf = xE
		Tg = I
		Th = au
		goto cM
	}
j1:
	xF = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < xF {
		goto dW
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = xG
	if xG != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
dW:
	xH = 0
	is = 122
	aaL = m.G1
	aaM = *(*int32)(unsafe.Add(a, uint32(aaL)+uint32(_consts[14])))
	fd = Fn863(m, aaM)
	a = m.M
	if fd == 0 {
		xI = 0
		na = is
		nb = A
		nc = xI
		nd = I
		ne = xI
		nf = xH
		ng = au
		goto af
	}
	bV = m.Env.PyDict_New(m)
	a = m.M
	if bV == 0 {
		xJ = 0
		S8 = xJ
		S9 = xJ
		Ta = xH
		goto cN
	}
	xK = 0
	xL = m.G1
	aaN = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[79])))
	aaO = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[80])))
	aaP = m.Env.PyDict_SetItem(m, bV, aaN, aaO)
	a = m.M
	if aaP < xK {
		mJ = xK
		goto ak
	}
	xM = 0
	xN = m.G1
	aaQ = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[81])))
	aaR = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[80])))
	aaS = m.Env.PyDict_SetItem(m, bV, aaQ, aaR)
	a = m.M
	if aaS < xM {
		mJ = xM
		goto ak
	}
	xO = 0
	xP = m.G1
	aaT = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[82])))
	aaU = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[80])))
	aaV = m.Env.PyDict_SetItem(m, bV, aaT, aaU)
	a = m.M
	if aaV < xO {
		mJ = xO
		goto ak
	}
	xQ = 0
	xR = m.G1
	aaW = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[57])))
	aaX = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[83])))
	aaY = m.Env.PyDict_SetItem(m, bV, aaW, aaX)
	a = m.M
	if aaY < xQ {
		mJ = xQ
		goto ak
	}
	xS = 0
	it = m.G1
	aaZ = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[84])))
	aa0 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[47])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[1])))
	aa2 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[85])))
	dT = Fn869(m, it+742208, xS, aaZ, aa0, aa1, aa2)
	a = m.M
	if dT == 0 {
		oh = 0
		f = xS
		g = is
		h = oh
		c = A
		i = bV
		j = fd
		k = I
		l = oh
		n = oh
		o = au
		goto b
	}
	aa3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dT)
	a = m.M
	aa4 = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(aa4)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(dT)+64)) = oi
	xT = *(*int32)(unsafe.Add(a, uint32(oi)))
	if 1073741823 < xT {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(oi))) = xT + 1
j2:
	*(*int32)(unsafe.Add(a, uint32(dT)+76)) = bV
	iu = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iu {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = iu + 1
	if iu == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = iu
	if iu != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
a3:
	xU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xU
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	fe = Fn864(m, fd, b+52, -2147483647, xU)
	a = m.M
	xV = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < xV {
		goto dX
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = xW
	if xW != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
dX:
	xX = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < xX {
		goto dY
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = xY
	if xY != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
dY:
	if fe == 0 {
		ra = is
		goto aK
	}
	aa5 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aa6 = m.G9
	aa7 = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(aa7)+uint32(_consts[87])))
	if aa5 != aa6 {
		goto j3
	}
	aa8 = m.Env.PyDict_SetItem(m, A, xZ, fe)
	a = m.M
	x0 = aa8
j4:
	if x0 < 0 {
		q5 = fe
		q6 = is
		q7 = A
		q8 = I
		q9 = au
		goto aL
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < x1 {
		goto dZ
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = x2
	if x2 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
dZ:
	k6 = 131
	cm = m.Env.PyDict_New(m)
	a = m.M
	if cm == 0 {
		ra = k6
		goto aK
	}
	x3 = 0
	x4 = m.G1
	aba = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[79])))
	abb = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[80])))
	abc = m.Env.PyDict_SetItem(m, cm, aba, abb)
	a = m.M
	if abc < x3 {
		j4 = x3
		goto J
	}
	x5 = 0
	x6 = m.G1
	abd = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[81])))
	abe = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[80])))
	abf = m.Env.PyDict_SetItem(m, cm, abd, abe)
	a = m.M
	if abf < x5 {
		j4 = x5
		goto J
	}
	x7 = 0
	x8 = m.G1
	abg = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[82])))
	abh = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[80])))
	abi = m.Env.PyDict_SetItem(m, cm, abg, abh)
	a = m.M
	if abi < x7 {
		j4 = x7
		goto J
	}
	oj = 0
	x9 = m.G1
	abj = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[57])))
	abk = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[88])))
	abl = m.Env.PyDict_SetItem(m, cm, abj, abk)
	a = m.M
	if abl < oj {
		j4 = oj
		goto J
	}
	iv = m.G1
	abm = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[89])))
	abn = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[47])))
	abo = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[1])))
	abp = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[90])))
	ff = Fn869(m, iv+742224, 1, abm, abn, abo, abp)
	a = m.M
	if ff == 0 {
		j4 = oj
		goto J
	}
	abq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ff)+76)) = cm
	iw = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < iw {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = iw + 1
	if iw == 1073741823 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = iw
	if iw != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
a4:
	ok = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ok
	abr = m.G1
	abs = *(*int32)(unsafe.Add(a, uint32(abr)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff
	fg = Fn864(m, abs, b+52, -2147483647, ok)
	a = m.M
	ya = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < ya {
		goto d0
	}
	yb = ya + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = yb
	if yb != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
d0:
	if fg == 0 {
		mL = ok
		mM = k6
		mN = A
		mO = I
		mP = au
		goto aj
	}
	abt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	abu = m.G9
	abv = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(abv)+uint32(_consts[92])))
	if abt != abu {
		goto j5
	}
	abw = m.Env.PyDict_SetItem(m, A, yc, fg)
	a = m.M
	yd = abw
j6:
	if 0 <= yd {
		goto j7
	}
	ix = 0
	f = fg
	g = k6
	h = ix
	c = A
	i = ix
	j = ix
	k = I
	l = ix
	n = ix
	o = au
	goto b
j3:
	aa9 = m.Env.PyObject_SetItem(m, A, xZ, fe)
	a = m.M
	x0 = aa9
	goto j4
j5:
	abx = m.Env.PyObject_SetItem(m, A, yc, fg)
	a = m.M
	yd = abx
	goto j6
j7:
	ye = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < ye {
		goto d1
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = yf
	if yf != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
d1:
	yg = 119
	aby = m.G1
	abz = *(*int32)(unsafe.Add(a, uint32(aby)+uint32(_consts[75])))
	fh = Fn866(m, au, abz, I, A)
	a = m.M
	if fh == 0 {
		ra = yg
		goto aK
	}
	abA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fh)
	a = m.M
	yh = m.G1
	abB = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[1])))
	abC = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[75])))
	abD = m.Env.PyDict_SetItem(m, abB, abC, fh)
	a = m.M
	if abD < 0 {
		q5 = fh
		q6 = yg
		q7 = A
		q8 = I
		q9 = au
		goto aL
	}
	yi = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < yi {
		goto d2
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = yj
	if yj != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
d2:
	yk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < yk {
		goto d3
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = yl
	if yl != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
d3:
	ym = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ym {
		goto d4
	}
	yn = ym + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = yn
	if yn != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
d4:
	yo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < yo {
		goto d5
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = yp
	if yp != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
d5:
	abE = m.G1
	abF = *(*int32)(unsafe.Add(a, uint32(abE)+uint32(_consts[13])))
	dg = Fn863(m, abF)
	a = m.M
	if dg == 0 {
		d = 1
		e = 165
		goto a
	}
	abG = m.G1
	abH = *(*int32)(unsafe.Add(a, uint32(abG)+uint32(_consts[28])))
	fi = Fn863(m, abH)
	a = m.M
	if fi == 0 {
		rI = 165
		rJ = dg
		rK = 0
		goto ck
	}
	abI = m.G1
	abJ = *(*int32)(unsafe.Add(a, uint32(abI)+uint32(_consts[74])))
	gZ = Fn863(m, abJ)
	a = m.M
	if gZ == 0 {
		T2 = 165
		T3 = dg
		T4 = 0
		T5 = fi
		goto cC
	}
	g0 = Fn871(m, fi, gZ)
	a = m.M
	if g0 == 0 {
		ST = 165
		SU = gZ
		SV = 0
		SW = dg
		SX = fi
		goto cP
	}
	yq = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < yq {
		goto d6
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = yr
	if yr != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
d6:
	ys = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < ys {
		goto d7
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = yt
	if yt != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
d7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dg
	av = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if av == 0 {
		hN = g0
		hO = 165
		hP = dg
		goto y
	}
	yu = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < yu {
		goto d8
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = yv
	if yv != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
d8:
	yw = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < yw {
		goto d9
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = yx
	if yx != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
d9:
	yy = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < yy {
		goto j8
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = yy + 1
j8:
	k7 = 165
	q = Fn867(m, av)
	a = m.M
	if q == 0 {
		fj = 0
		f = av
		g = k7
		h = fj
		c = av
		i = fj
		j = fj
		k = fj
		l = fj
		n = fj
		o = fj
		goto b
	}
	yz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < yz {
		goto ea
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = yA
	if yA != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ea:
	y = Fn868(m, q)
	a = m.M
	if y == 0 {
		yB = 0
		Ua = k7
		Ub = av
		Uc = yB
		Ud = q
		Ue = yB
		goto cw
	}
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[93])))
	abK = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[47])))
	p = Fn865(m, y, q, yD, yD, abK, 0)
	a = m.M
	if p == 0 {
		g1 = 0
		f = y
		g = k7
		h = g1
		c = av
		i = g1
		j = g1
		k = q
		l = g1
		n = g1
		o = g1
		goto b
	}
	if q == av {
		goto j9
	}
	abL = m.G1
	abM = m.Env.PyDict_SetItemString(m, p, abL+95045, av)
	a = m.M
	if abM < 0 {
		q5 = y
		q6 = k7
		q7 = av
		q8 = q
		q9 = p
		goto aL
	}
j9:
	yE = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < yE {
		goto eb
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = yF
	if yF != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
eb:
	bW = m.Env.PyDict_New(m)
	a = m.M
	if bW == 0 {
		yG = 0
		s = y
		t = 166
		u = yG
		v = q
		w = yG
		x = p
		goto c
	}
	k8 = 166
	abN = m.G1
	abO = *(*int32)(unsafe.Add(a, uint32(abN)+uint32(_consts[94])))
	abP = m.G5
	abQ = m.Env.PyDict_SetItem(m, bW, abO, abP)
	a = m.M
	if abQ < 0 {
		mL = y
		mM = k8
		mN = bW
		mO = q
		mP = p
		goto aj
	}
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		mL = y
		mM = k8
		mN = bW
		mO = q
		mP = p
		goto aj
	}
	yH = m.G1
	abR = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[79])))
	abS = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[80])))
	abT = m.Env.PyDict_SetItem(m, bw, abR, abS)
	a = m.M
	if abT < 0 {
		goto K
	}
	yI = m.G1
	abU = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[81])))
	abV = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[80])))
	abW = m.Env.PyDict_SetItem(m, bw, abU, abV)
	a = m.M
	if abW < 0 {
		goto K
	}
	yJ = m.G1
	abX = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[82])))
	abY = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[80])))
	abZ = m.Env.PyDict_SetItem(m, bw, abX, abY)
	a = m.M
	if abZ < 0 {
		goto K
	}
	yK = m.G1
	ab0 = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[94])))
	ab1 = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[56])))
	ab2 = m.Env.PyDict_SetItem(m, bw, ab0, ab1)
	a = m.M
	if ab2 < 0 {
		goto K
	}
	yL = m.G1
	ab3 = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[57])))
	ab4 = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[83])))
	ab5 = m.Env.PyDict_SetItem(m, bw, ab3, ab4)
	a = m.M
	if ab5 < 0 {
		goto K
	}
	iy = m.G1
	ab6 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[95])))
	ab7 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[47])))
	ab8 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[1])))
	ab9 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[96])))
	cn = Fn869(m, iy+742240, 0, ab6, ab7, ab8, ab9)
	a = m.M
	if cn == 0 {
		k9 = 0
		f = y
		g = k8
		h = k9
		c = bW
		i = k9
		j = k9
		k = q
		l = k9
		n = bw
		o = p
		goto b
	}
	aca = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	acb = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(cn)+64)) = ol
	yM = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1073741823 < yM {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(ol))) = yM + 1
ka:
	*(*int32)(unsafe.Add(a, uint32(cn)+68)) = bW
	yN = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < yN {
		goto kb
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = yN + 1
kb:
	*(*int32)(unsafe.Add(a, uint32(cn)+76)) = bw
	yO = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < yO {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = yO + 1
kc:
	yP = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < yP {
		goto ec
	}
	yQ = yP + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = yQ
	if yQ != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ec:
	yR = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < yR {
		goto ed
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = yS
	if yS != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ed:
	acc = *(*int32)(unsafe.Add(a, uint32(p)+4))
	acd = m.G9
	ace = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(ace)+uint32(_consts[87])))
	if acc != acd {
		goto kd
	}
	acf = m.Env.PyDict_SetItem(m, p, yT, cn)
	a = m.M
	yU = acf
ke:
	yV = 0
	if yV <= yU {
		goto kf
	}
	s = y
	t = 166
	u = cn
	v = q
	w = yV
	x = p
	goto c
kd:
	acg = m.Env.PyObject_SetItem(m, p, yT, cn)
	a = m.M
	yU = acg
	goto ke
kf:
	yW = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < yW {
		goto ee
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = yX
	if yX != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ee:
	om = 180
	dh = m.Env.PyDict_New(m)
	a = m.M
	if dh == 0 {
		j0 = y
		j1 = om
		j2 = q
		j3 = p
		goto L
	}
	yY = m.G1
	ach = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[97])))
	aci = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[98])))
	acj = m.Env.PyDict_SetItem(m, dh, ach, aci)
	a = m.M
	if acj < 0 {
		goto aM
	}
	yZ = m.G1
	ack = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[57])))
	acl = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[83])))
	acm = m.Env.PyDict_SetItem(m, dh, ack, acl)
	a = m.M
	if acm < 0 {
		goto aM
	}
	iz = m.G1
	y0 = 0
	acn = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[99])))
	aco = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[47])))
	acp = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[1])))
	acq = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[100])))
	di = Fn869(m, iz+742256, y0, acn, aco, acp, acq)
	a = m.M
	if di == y0 {
		goto aM
	}
	acr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+76)) = dh
	iA = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < iA {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = iA + 1
	if iA == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = iA
	if iA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
a5:
	acs = *(*int32)(unsafe.Add(a, uint32(p)+4))
	act = m.G9
	acu = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(acu)+uint32(_consts[101])))
	if acs != act {
		goto kg
	}
	acv = m.Env.PyDict_SetItem(m, p, y1, di)
	a = m.M
	y2 = acv
kh:
	if 0 <= y2 {
		goto ki
	}
	s = y
	t = om
	u = 0
	v = q
	w = di
	x = p
	goto c
kg:
	acw = m.Env.PyObject_SetItem(m, p, y1, di)
	a = m.M
	y2 = acw
	goto kh
ki:
	y3 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < y3 {
		goto ef
	}
	y4 = y3 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = y4
	if y4 != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
ef:
	acx = m.G1
	acy = *(*int32)(unsafe.Add(a, uint32(acx)+uint32(_consts[14])))
	dU = Fn863(m, acy)
	a = m.M
	if dU == 0 {
		y5 = 0
		s = y
		t = 188
		u = y5
		v = q
		w = y5
		x = p
		goto c
	}
	on = 188
	cS = m.Env.PyDict_New(m)
	a = m.M
	if cS == 0 {
		Tc = y
		Td = on
		Te = dU
		Tf = 0
		Tg = q
		Th = p
		goto cM
	}
	y6 = m.G1
	acz = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[97])))
	acA = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[98])))
	acB = m.Env.PyDict_SetItem(m, cS, acz, acA)
	a = m.M
	if acB < 0 {
		goto cQ
	}
	y7 = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[57])))
	acD = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[74])))
	acE = m.Env.PyDict_SetItem(m, cS, acC, acD)
	a = m.M
	if acE < 0 {
		goto cQ
	}
	iB = m.G1
	acF = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[102])))
	acG = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[47])))
	acH = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[1])))
	acI = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[103])))
	fk = Fn869(m, iB+742272, 0, acF, acG, acH, acI)
	a = m.M
	if fk == 0 {
		y8 = 0
		mQ = y
		mR = on
		mS = cS
		mT = dU
		mU = y8
		mV = q
		mW = y8
		mX = p
		goto ai
	}
	acJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+76)) = cS
	iC = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < iC {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = iC + 1
	if iC == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = iC
	if iC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
a6:
	y9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fk
	fl = Fn864(m, dU, b+52, -2147483647, y9)
	a = m.M
	za = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < za {
		goto eg
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = zb
	if zb != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
eg:
	zc = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < zc {
		goto eh
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = zd
	if zd != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
eh:
	ze = 188
	if fl == 0 {
		j0 = y
		j1 = ze
		j2 = q
		j3 = p
		goto L
	}
	acK = *(*int32)(unsafe.Add(a, uint32(p)+4))
	acL = m.G9
	acM = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(acM)+uint32(_consts[104])))
	if acK != acL {
		goto kj
	}
	acN = m.Env.PyDict_SetItem(m, p, zf, fl)
	a = m.M
	zg = acN
kk:
	if 0 <= zg {
		goto kl
	}
	s = y
	t = ze
	u = 0
	v = q
	w = fl
	x = p
	goto c
kj:
	acO = m.Env.PyObject_SetItem(m, p, zf, fl)
	a = m.M
	zg = acO
	goto kk
kl:
	zh = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < zh {
		goto ei
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = zi
	if zi != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
ei:
	zj = 165
	acP = m.G1
	acQ = *(*int32)(unsafe.Add(a, uint32(acP)+uint32(_consts[93])))
	fm = Fn866(m, y, acQ, q, p)
	a = m.M
	if fm == 0 {
		j0 = y
		j1 = zj
		j2 = q
		j3 = p
		goto L
	}
	acR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fm)
	a = m.M
	zk = m.G1
	acS = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[1])))
	acT = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[93])))
	acU = m.Env.PyDict_SetItem(m, acS, acT, fm)
	a = m.M
	if !(0 <= acU) {
		s = y
		t = zj
		u = 0
		v = q
		w = fm
		x = p
		goto c
	}
	zl = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < zl {
		goto ej
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = zm
	if zm != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
ej:
	zn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < zn {
		goto ek
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = zo
	if zo != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ek:
	zp = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < zp {
		goto el
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = zq
	if zq != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
el:
	zr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < zr {
		goto em
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = zs
	if zs != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
em:
	acV = m.G1
	acW = *(*int32)(unsafe.Add(a, uint32(acV)+uint32(_consts[93])))
	fn = Fn863(m, acW)
	a = m.M
	if fn == 0 {
		d = 1
		e = 193
		goto a
	}
	acX = m.G1
	acY = *(*int32)(unsafe.Add(a, uint32(acX)+uint32(_consts[74])))
	g2 = Fn863(m, acY)
	a = m.M
	if g2 == 0 {
		zt = 0
		Uq = 193
		Ur = zt
		Us = fn
		Ut = zt
		goto jp
	}
	g3 = Fn871(m, fn, g2)
	a = m.M
	if g3 == 0 {
		hN = g2
		hO = 193
		hP = fn
		goto y
	}
	zu = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < zu {
		goto en
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = zv
	if zv != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
en:
	zw = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < zw {
		goto eo
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = zx
	if zx != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
eo:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g3
	a2 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a2 == 0 {
		cL = 193
		cM = 0
		cN = g3
		goto j
	}
	zy = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < zy {
		goto ep
	}
	zz = zy + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = zz
	if zz != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
ep:
	zA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < zA {
		goto km
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = zA + 1
km:
	la = 193
	Q = Fn867(m, a2)
	a = m.M
	if Q == 0 {
		mK = a2
		rb = la
		goto aJ
	}
	zB = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < zB {
		goto eq
	}
	zC = zB + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = zC
	if zC != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
eq:
	a3 = Fn868(m, Q)
	a = m.M
	if a3 == 0 {
		hN = a2
		hO = la
		hP = Q
		goto y
	}
	zD = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[105])))
	acZ = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[47])))
	zF = 0
	Y = Fn865(m, a3, Q, zE, zE, acZ, zF)
	a = m.M
	if Y == zF {
		j0 = a2
		j1 = la
		j2 = Q
		j3 = a3
		goto L
	}
	if Q == a2 {
		goto kn
	}
	ac0 = m.G1
	ac1 = m.Env.PyDict_SetItemString(m, Y, ac0+95045, a2)
	a = m.M
	if ac1 < 0 {
		SK = a2
		SL = la
		SM = Q
		SN = Y
		SO = a3
		goto cR
	}
kn:
	zG = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < zG {
		goto er
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = zH
	if zH != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
er:
	zI = 0
	bX = m.Env.PyList_New(m, zI)
	a = m.M
	if bX == 0 {
		SF = 193
		SG = zI
		SH = Q
		SI = Y
		SJ = a3
		goto cS
	}
	co = m.Env.PyDict_New(m)
	a = m.M
	if co == 0 {
		s = bX
		t = 194
		u = 0
		v = Q
		w = Y
		x = a3
		goto c
	}
	oo = 194
	ac2 = m.G1
	ac3 = *(*int32)(unsafe.Add(a, uint32(ac2)+uint32(_consts[94])))
	ac4 = m.G5
	ac5 = m.Env.PyDict_SetItem(m, co, ac3, ac4)
	a = m.M
	if ac5 < 0 {
		goto cT
	}
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		goto cT
	}
	zJ = m.G1
	ac6 = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[79])))
	ac7 = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[80])))
	ac8 = m.Env.PyDict_SetItem(m, bl, ac6, ac7)
	a = m.M
	if ac8 < 0 {
		goto z
	}
	zK = m.G1
	ac9 = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[106])))
	ada = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[107])))
	adb = m.Env.PyDict_SetItem(m, bl, ac9, ada)
	a = m.M
	if adb < 0 {
		goto z
	}
	zL = m.G1
	adc = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[81])))
	add = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[80])))
	ade = m.Env.PyDict_SetItem(m, bl, adc, add)
	a = m.M
	if ade < 0 {
		goto z
	}
	zM = m.G1
	adf = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[82])))
	adg = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[80])))
	adh = m.Env.PyDict_SetItem(m, bl, adf, adg)
	a = m.M
	if adh < 0 {
		goto z
	}
	zN = m.G1
	adi = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[94])))
	adj = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[56])))
	adk = m.Env.PyDict_SetItem(m, bl, adi, adj)
	a = m.M
	if adk < 0 {
		goto z
	}
	zO = m.G1
	adl = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[57])))
	adm = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[83])))
	adn = m.Env.PyDict_SetItem(m, bl, adl, adm)
	a = m.M
	if adn < 0 {
		goto z
	}
	iD = m.G1
	ado = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[108])))
	adp = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[47])))
	adq = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[1])))
	adr = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[109])))
	bY = Fn869(m, iD+742288, 0, ado, adp, adq, adr)
	a = m.M
	if bY == 0 {
		ew = bX
		ex = oo
		ey = co
		ez = bl
		eA = Q
		eB = 0
		eC = Y
		eD = a3
		goto p
	}
	ads = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	adt = m.Env.PyList_Append(m, bX, bY)
	a = m.M
	adu = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(adu)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(bY)+64)) = op
	zP = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < zP {
		goto ko
	}
	*(*int32)(unsafe.Add(a, uint32(op))) = zP + 1
ko:
	*(*int32)(unsafe.Add(a, uint32(bY)+68)) = co
	zQ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < zQ {
		goto kp
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = zQ + 1
kp:
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = bl
	zR = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < zR {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = zR + 1
kq:
	zS = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < zS {
		goto es
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = zT
	if zT != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
es:
	zU = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < zU {
		goto et
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = zV
	if zV != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
et:
	adv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	adw = m.G9
	adx = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(adx)+uint32(_consts[87])))
	if adv != adw {
		goto kr
	}
	ady = m.Env.PyDict_SetItem(m, Y, zW, bY)
	a = m.M
	zX = ady
ks:
	zY = 0
	if zY <= zX {
		goto kt
	}
	rd = bX
	re = 194
	rf = zY
	rg = bY
	rh = Q
	ri = Y
	rj = a3
	goto aI
kr:
	adz = m.Env.PyObject_SetItem(m, Y, zW, bY)
	a = m.M
	zX = adz
	goto ks
kt:
	zZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < zZ {
		goto eu
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = z0
	if z0 != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
eu:
	adA = m.G1
	adB = *(*int32)(unsafe.Add(a, uint32(adA)+uint32(_consts[105])))
	dV = Fn866(m, a3, adB, Q, Y)
	a = m.M
	if dV == 0 {
		s = bX
		t = 193
		u = 0
		v = Q
		w = Y
		x = a3
		goto c
	}
	adC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dV)
	a = m.M
	Fn873(m, bX, dV)
	a = m.M
	z1 = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < z1 {
		goto ev
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = z2
	if z2 != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
ev:
	z3 = 0
	z4 = m.G1
	adD = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[1])))
	adE = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[105])))
	adF = m.Env.PyDict_SetItem(m, adD, adE, dV)
	a = m.M
	if !(z3 <= adF) {
		qX = 193
		qY = z3
		qZ = dV
		q0 = Q
		q1 = Y
		q2 = a3
		goto aN
	}
	z5 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < z5 {
		goto ew
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = z6
	if z6 != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
ew:
	z7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < z7 {
		goto ex
	}
	z8 = z7 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = z8
	if z8 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
ex:
	z9 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < z9 {
		goto ey
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Aa
	if Aa != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ey:
	Ab = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < Ab {
		goto ez
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = Ac
	if Ac != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ez:
	adG = m.G1
	adH = *(*int32)(unsafe.Add(a, uint32(adG)+uint32(_consts[75])))
	g4 = Fn863(m, adH)
	a = m.M
	if g4 == 0 {
		d = 1
		e = 207
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g4
	aw = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aw == 0 {
		g5 = 0
		al = 207
		am = g5
		an = g5
		ao = g5
		ap = g4
		aq = g5
		ar = g5
		as = g5
		goto e
	}
	Ad = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < Ad {
		goto eA
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = Ae
	if Ae != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
eA:
	Af = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Af {
		goto ku
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = Af + 1
ku:
	bL = Fn867(m, aw)
	a = m.M
	if bL == 0 {
		iE = 0
		al = 207
		am = iE
		an = iE
		ao = iE
		ap = aw
		aq = iE
		ar = iE
		as = aw
		goto e
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Ag {
		goto eB
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Ah
	if Ah != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
eB:
	cT = Fn868(m, bL)
	a = m.M
	if cT == 0 {
		cL = 207
		cM = bL
		cN = aw
		goto j
	}
	lb = 207
	oq = m.G1
	Ai = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[111])))
	adI = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[47])))
	adJ = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[112])))
	dj = Fn865(m, cT, bL, Ai, Ai, adI, adJ)
	a = m.M
	if dj == 0 {
		SF = lb
		SG = 0
		SH = cT
		SI = bL
		SJ = aw
		goto cS
	}
	if bL == aw {
		goto kv
	}
	adK = m.G1
	adL = m.Env.PyDict_SetItemString(m, dj, adK+95045, aw)
	a = m.M
	if adL < 0 {
		Sw = lb
		Sx = dj
		Sy = cT
		Sz = bL
		SA = aw
		goto cU
	}
kv:
	Aj = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Aj {
		goto eC
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Ak
	if Ak != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
eC:
	adM = m.G1
	adN = *(*int32)(unsafe.Add(a, uint32(adM)+uint32(_consts[111])))
	fo = Fn866(m, cT, adN, bL, dj)
	a = m.M
	if fo == 0 {
		Al = 0
		Si = lb
		Sj = Al
		Sk = dj
		Sl = cT
		Sm = Al
		Sn = bL
		goto cW
	}
	adO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	Am = m.G1
	adP = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[1])))
	adQ = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[111])))
	adR = m.Env.PyDict_SetItem(m, adP, adQ, fo)
	a = m.M
	if !(0 <= adR) {
		or = 0
		al = lb
		am = or
		an = or
		ao = dj
		ap = cT
		aq = or
		ar = bL
		as = fo
		goto e
	}
	An = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < An {
		goto eD
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = Ao
	if Ao != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
eD:
	Ap = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < Ap {
		goto eE
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = Aq
	if Aq != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
eE:
	Ar = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < Ar {
		goto eF
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = As
	if As != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
eF:
	At = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < At {
		goto eG
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = Au
	if Au != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
eG:
	adS = m.G1
	adT = *(*int32)(unsafe.Add(a, uint32(adS)+uint32(_consts[75])))
	g6 = Fn863(m, adT)
	a = m.M
	if g6 == 0 {
		d = 1
		e = 211
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g6
	a4 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a4 == 0 {
		qU = 211
		qV = 0
		qW = g6
		goto aO
	}
	Av = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < Av {
		goto eH
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = Aw
	if Aw != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
eH:
	Ax = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Ax {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = Ax + 1
kw:
	lc = 211
	J = Fn867(m, a4)
	a = m.M
	if J == 0 {
		ld = 0
		Sq = lc
		Sr = ld
		Ss = ld
		St = ld
		qT = a4
		Su = ld
		goto cV
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Ay {
		goto eI
	}
	Az = Ay + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Az
	if Az != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
eI:
	ax = Fn868(m, J)
	a = m.M
	if ax == 0 {
		qM = lc
		qN = J
		qO = a4
		goto aQ
	}
	os = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[113])))
	adU = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[47])))
	adV = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[114])))
	R = Fn865(m, ax, J, AA, AA, adU, adV)
	a = m.M
	if R == 0 {
		mu = lc
		mv = J
		mw = a4
		mx = ax
		goto an
	}
	if J == a4 {
		goto kx
	}
	adW = m.G1
	adX = m.Env.PyDict_SetItemString(m, R, adW+95045, a4)
	a = m.M
	if adX < 0 {
		Sw = lc
		Sx = J
		Sy = a4
		Sz = ax
		SA = R
		goto cU
	}
kx:
	AB = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < AB {
		goto eJ
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = AC
	if AC != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
eJ:
	AD = 0
	bM = m.Env.PyList_New(m, AD)
	a = m.M
	if bM == 0 {
		TD = 211
		TE = AD
		TF = J
		TG = ax
		TH = R
		goto cG
	}
	adY = m.G1
	adZ = *(*int32)(unsafe.Add(a, uint32(adY)+uint32(_consts[14])))
	dk = Fn863(m, adZ)
	a = m.M
	if dk == 0 {
		goto cX
	}
	le = 214
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		AE = 0
		TT = le
		TU = dk
		TV = AE
		TW = J
		TX = bM
		TY = AE
		TZ = ax
		T0 = R
		goto cD
	}
	AF = 0
	AG = m.G1
	ad0 = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[79])))
	ad1 = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[80])))
	ad2 = m.Env.PyDict_SetItem(m, bx, ad0, ad1)
	a = m.M
	if ad2 < AF {
		Sg = AF
		goto cY
	}
	AH = 0
	AI = m.G1
	ad3 = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[106])))
	ad4 = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[107])))
	ad5 = m.Env.PyDict_SetItem(m, bx, ad3, ad4)
	a = m.M
	if ad5 < AH {
		Sg = AH
		goto cY
	}
	AJ = 0
	AK = m.G1
	ad6 = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[81])))
	ad7 = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[80])))
	ad8 = m.Env.PyDict_SetItem(m, bx, ad6, ad7)
	a = m.M
	if ad8 < AJ {
		qG = AJ
		goto aS
	}
	AL = 0
	AM = m.G1
	ad9 = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[82])))
	aea = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[80])))
	aeb = m.Env.PyDict_SetItem(m, bx, ad9, aea)
	a = m.M
	if aeb < AL {
		qG = AL
		goto aS
	}
	AN = 0
	AO = m.G1
	aec = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[57])))
	aed = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[83])))
	aee = m.Env.PyDict_SetItem(m, bx, aec, aed)
	a = m.M
	if aee < AN {
		qG = AN
		goto aS
	}
	AP = 0
	iF = m.G1
	aef = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[115])))
	aeg = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[47])))
	aeh = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[1])))
	aei = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[116])))
	dl = Fn869(m, iF+742304, AP, aef, aeg, aeh, aei)
	a = m.M
	if dl == 0 {
		AQ = 0
		f = AP
		g = le
		h = bx
		c = dk
		i = AQ
		j = J
		k = bM
		l = AQ
		n = ax
		o = R
		goto b
	}
	aej = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
	a = m.M
	aek = m.Env.PyList_Append(m, bM, dl)
	a = m.M
	ael = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(ael)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(dl)+64)) = ot
	AR = *(*int32)(unsafe.Add(a, uint32(ot)))
	if 1073741823 < AR {
		goto ky
	}
	*(*int32)(unsafe.Add(a, uint32(ot))) = AR + 1
ky:
	*(*int32)(unsafe.Add(a, uint32(dl)+76)) = bx
	iG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < iG {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = iG + 1
	if iG == 1073741823 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = iG
	if iG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
a7:
	AS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dl
	fp = Fn864(m, dk, b+52, -2147483647, AS)
	a = m.M
	AT = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < AT {
		goto eK
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = AU
	if AU != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
eK:
	AV = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < AV {
		goto eL
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = AW
	if AW != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
eL:
	if fp == 0 {
		goto cX
	}
	aem = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aen = m.G9
	aeo = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(aeo)+uint32(_consts[87])))
	if aem != aen {
		goto kz
	}
	aep = m.Env.PyDict_SetItem(m, R, AX, fp)
	a = m.M
	AY = aep
kA:
	AZ = 0
	if AZ <= AY {
		goto kB
	}
	rd = fp
	re = 214
	rf = AZ
	rg = J
	rh = bM
	ri = ax
	rj = R
	goto aI
kz:
	aeq = m.Env.PyObject_SetItem(m, R, AX, fp)
	a = m.M
	AY = aeq
	goto kA
kB:
	A0 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < A0 {
		goto eM
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = A1
	if A1 != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
eM:
	aer = m.G1
	aes = *(*int32)(unsafe.Add(a, uint32(aer)+uint32(_consts[113])))
	dW = Fn866(m, ax, aes, J, R)
	a = m.M
	if dW == 0 {
		qX = 211
		qY = 0
		qZ = J
		q0 = bM
		q1 = ax
		q2 = R
		goto aN
	}
	aet = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dW)
	a = m.M
	Fn873(m, bM, dW)
	a = m.M
	A2 = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < A2 {
		goto eN
	}
	A3 = A2 + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = A3
	if A3 != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
eN:
	A4 = 0
	A5 = m.G1
	aeu = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[1])))
	aev = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[113])))
	aew = m.Env.PyDict_SetItem(m, aeu, aev, dW)
	a = m.M
	if !(A4 <= aew) {
		s = dW
		t = 211
		u = J
		v = A4
		w = ax
		x = R
		goto c
	}
	A6 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < A6 {
		goto eO
	}
	A7 = A6 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = A7
	if A7 != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
eO:
	A8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < A8 {
		goto eP
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = A9
	if A9 != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
eP:
	Ba = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Ba {
		goto eQ
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Bb
	if Bb != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
eQ:
	Bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Bc {
		goto eR
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = Bd
	if Bd != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
eR:
	aex = m.G1
	aey = *(*int32)(unsafe.Add(a, uint32(aex)+uint32(_consts[111])))
	g7 = Fn863(m, aey)
	a = m.M
	if g7 == 0 {
		d = 1
		e = 225
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g7
	bm = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bm == 0 {
		Sd = 225
		Se = g7
		goto cZ
	}
	Be = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < Be {
		goto eS
	}
	Bf = Be + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = Bf
	if Bf != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
eS:
	Bg = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Bg {
		goto kC
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = Bg + 1
kC:
	a5 = Fn867(m, bm)
	a = m.M
	if a5 != 0 {
		goto kD
	}
	Bh = 0
	Ol = 225
	Om = Bh
	On = Bh
	pQ = bm
kE:
	c4 = Ol
	c5 = 0
	c6 = Om
	c7 = pQ
	c8 = On
	c9 = pQ
	goto m
A:
	ql = 0
	f = ba
	g = 356
	h = ql
	c = bb
	i = bA
	j = ql
	k = hM
	l = ql
	n = b1
	o = cX
	goto b
eT:
	ac = hk
	ad = 371
	ae = Rh
	af = Ri
	ag = Rj
	ah = Rk
	ai = 0
	aj = Rl
	ak = Rm
	goto f
eU:
	ca = Re
	cb = Rf
	cc = 0
	cd = bB
	ce = cz
	cf = bO
	cg = Rg
	goto i
a8:
	Re = dr
	Rf = 372
	Rg = qk
	goto eU
eV:
	Rd = 0
	kc = Ra
	kd = Rb
	ke = Rc
	kf = Rd
	kg = Rd
	goto H
a9:
	Q9 = 0
	ca = qf
	cb = qg
	cc = Q9
	cd = qh
	ce = Q9
	cf = qi
	cg = qj
	goto i
eW:
	mY = Q7
	mZ = Q8
	m0 = du
	m1 = bC
	m2 = b2
	m3 = br
	goto ah
B:
	ca = b3
	cb = pb
	cc = 0
	cd = du
	ce = bC
	cf = b2
	cg = br
	goto i
eX:
	c4 = Q5
	c5 = Q6
	c6 = bQ
	c7 = 0
	c8 = cZ
	c9 = bR
	goto m
ba:
	Q4 = 0
	aS = 411
	aT = Q4
	aU = bQ
	aV = Q4
	aW = cZ
	aX = bR
	aY = dv
	goto g
eY:
	m4 = Q1
	m5 = Q2
	m6 = Q3
	m7 = bQ
	m8 = cZ
	m9 = bR
	goto ag
eZ:
	m4 = QY
	m5 = QZ
	m6 = G
	m7 = bd
	m8 = Q0
	m9 = S
	goto ag
e0:
	f7 = QW
	f8 = G
	f9 = bd
	ga = 0
	gb = S
	gc = QX
	goto u
C:
	qe = 0
	f = fJ
	g = jk
	h = qe
	c = G
	i = bd
	j = b4
	k = qe
	l = qe
	n = S
	o = hL
	goto b
bb:
	QV = 0
	QY = qd
	QZ = QV
	Q0 = QV
	goto eZ
R:
	qc = 0
	f = jU
	g = jn
	h = qc
	c = G
	i = bd
	j = qc
	k = fL
	l = qc
	n = S
	o = cB
	goto b
D:
	qb = 0
	f = qb
	g = pp
	h = qb
	c = O
	i = bD
	j = qb
	k = b5
	l = D
	n = aL
	o = hK
	goto b
e1:
	m4 = QT
	m5 = QU
	m6 = O
	m7 = bD
	m8 = D
	m9 = aL
	goto ag
as:
	eE = l5
	eF = lz
	eG = 0
	eH = O
	eI = bD
	eJ = b6
	eK = D
	eL = aL
	goto o
e2:
	qa = 0
	nl = QS
	nm = qa
	nn = bs
	no = qa
	np = qa
	nq = r
	nr = E
	ns = T
	goto ae
e3:
	p9 = 0
	f = QL
	g = QM
	h = p9
	c = QN
	i = QO
	j = p9
	k = QP
	l = QQ
	n = QR
	o = p9
	goto b
e4:
	QL = Ld
	QM = lD
	QN = bs
	QO = c0
	QP = r
	QQ = E
	QR = T
	goto e3
w:
	QK = 0
	f = fZ
	g = lD
	h = QK
	c = bs
	i = c0
	j = bE
	k = r
	l = E
	n = T
	o = QK
	goto b
at:
	QL = lY
	QM = lZ
	QN = l1
	QO = 0
	QP = l2
	QQ = l3
	QR = l4
	goto e3
S:
	lY = cE
	lZ = pA
	l1 = bs
	l2 = r
	l3 = E
	l4 = T
	goto at
au:
	QJ = 0
	nl = lS
	nm = QJ
	nn = lT
	no = QJ
	np = lU
	nq = lV
	nr = lW
	ns = lX
	goto ae
e5:
	lS = QH
	lT = bs
	lU = QI
	lV = r
	lW = E
	lX = T
	goto au
bc:
	p8 = 0
	f = p7
	g = pD
	h = p8
	c = bs
	i = p8
	j = dx
	k = r
	l = E
	n = T
	o = p8
	goto b
bd:
	p6 = 0
	ac = fQ
	ad = p3
	ae = p6
	af = p6
	ag = p6
	ah = cF
	ai = d8
	aj = p4
	ak = p5
	goto f
e6:
	QG = 0
	ac = bF
	ad = QD
	ae = QG
	af = QG
	ag = QE
	ah = bS
	ai = dz
	aj = bu
	ak = QF
	goto f
e7:
	QD = QB
	QE = 0
	QF = QC
	goto e6
T:
	lY = bF
	lZ = 530
	l1 = bT
	l2 = bS
	l3 = dz
	l4 = bu
	goto at
e8:
	hJ = 0
	ac = hB
	ad = 546
	ae = hJ
	af = hJ
	ag = hJ
	ah = QA
	ai = hJ
	aj = hJ
	ak = hJ
	goto f
U:
	Qz = 0
	c4 = jQ
	c5 = Qz
	c6 = Qz
	c7 = jR
	c8 = jS
	c9 = jT
	goto m
e9:
	jQ = Qw
	jR = Qx
	jS = 0
	jT = Qy
	goto U
be:
	lR = 0
	ac = dA
	ad = 549
	ae = lR
	af = lR
	ag = bv
	ah = bU
	ai = lR
	aj = be
	ak = lR
	goto f
fa:
	jQ = 562
	jR = aP
	jS = bg
	jT = bG
	goto U
av:
	eE = lQ
	eF = pM
	eG = 0
	eH = ea
	eI = b8
	eJ = aP
	eK = bg
	eL = bG
	goto o
fb:
	eq = Qt
	er = aP
	es = Qu
	et = bg
	eu = bG
	ev = Qv
	goto q
fc:
	eq = 583
	er = bi
	es = H
	et = U
	eu = Qr
	ev = Qs
	goto q
fd:
	eq = 586
	er = bi
	es = H
	et = U
	eu = bH
	ev = Qq
	goto q
aw:
	p2 = 0
	f = lP
	g = Ov
	h = p2
	c = b9
	i = p2
	j = bi
	k = H
	l = U
	n = bH
	o = p2
	goto b
V:
	Qp = 0
	al = OJ
	am = Qp
	an = Qp
	ao = bi
	ap = H
	aq = U
	ar = bH
	as = cI
	goto e
kF:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fX
	aQ = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aQ != 0 {
		goto kG
	}
	mu = 603
	mv = hH
	mw = fX
	mx = Pc
	goto an
fe:
	Pr = 0
	al = Pl
	am = Pm
	an = Pn
	ao = Pr
	ap = Po
	aq = Pp
	ar = Pq
	as = Pr
	goto e
ff:
	Pk = 0
	Pl = Pg
	Pm = Pk
	Pn = Pk
	Po = Ph
	Pp = Pi
	Pq = Pj
	goto fe
fg:
	Pg = Pd
	Ph = Pe
	Pi = 0
	Pj = Pf
	goto ff
kH:
	Oo = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Oo {
		goto fh
	}
	Op = Oo + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Op
	if Op != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
fh:
	bi = Fn868(m, U)
	a = m.M
	if bi != 0 {
		goto kI
	}
	my = pP
	mz = 0
	mA = U
	mB = bh
	goto am
kD:
	Bi = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Bi {
		goto fi
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Bj
	if Bj != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
fi:
	by = Fn868(m, a5)
	a = m.M
	if by != 0 {
		goto kJ
	}
	Bl = 0
kK:
	ov = 0
	aS = 225
	aT = ov
	aU = ov
	aV = Bl
	aW = ov
	aX = bm
	aY = a5
	goto g
kL:
	if a5 == bm {
		goto fj
	}
	Bm = 0
	aeB = m.G1
	aeC = m.Env.PyDict_SetItemString(m, a6, aeB+95045, bm)
	a = m.M
	if Bm <= aeC {
		goto fj
	}
	s = a6
	t = 225
	u = by
	v = Bm
	w = bm
	x = a5
	goto c
kJ:
	ou = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[117])))
	aez = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[47])))
	aeA = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[118])))
	a6 = Fn865(m, by, a5, Bk, Bk, aez, aeA)
	a = m.M
	if a6 != 0 {
		goto kL
	}
	Bl = by
	goto kK
fj:
	Bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Bn {
		goto fk
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Bo
	if Bo != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
fk:
	aeD = m.G1
	aeE = *(*int32)(unsafe.Add(a, uint32(aeD)+uint32(_consts[14])))
	dX = Fn863(m, aeE)
	a = m.M
	if dX == 0 {
		qD = 228
		goto aT
	}
	ow = 228
	bZ = m.Env.PyDict_New(m)
	a = m.M
	if bZ == 0 {
		ox = 0
		rm = a6
		rn = ow
		ro = ox
		rp = dX
		rq = ox
		rr = by
		rs = ox
		rt = a5
		goto aH
	}
	Bp = 0
	Bq = m.G1
	aeF = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[119])))
	aeG = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[73])))
	aeH = m.Env.PyDict_SetItem(m, bZ, aeF, aeG)
	a = m.M
	if aeH < Bp {
		mt = Bp
		goto ao
	}
	Br = 0
	Bs = m.G1
	aeI = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[48])))
	aeJ = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[39])))
	aeK = m.Env.PyDict_SetItem(m, bZ, aeI, aeJ)
	a = m.M
	if aeK < Br {
		mt = Br
		goto ao
	}
	Bt = 0
	Bu = m.G1
	aeL = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[120])))
	aeM = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[121])))
	aeN = m.Env.PyDict_SetItem(m, bZ, aeL, aeM)
	a = m.M
	if aeN < Bt {
		mt = Bt
		goto ao
	}
	Bv = 0
	Bw = m.G1
	aeO = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[57])))
	aeP = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[83])))
	aeQ = m.Env.PyDict_SetItem(m, bZ, aeO, aeP)
	a = m.M
	if aeQ < Bv {
		mt = Bv
		goto ao
	}
	iH = m.G1
	aeR = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[122])))
	aeS = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[47])))
	aeT = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[1])))
	aeU = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[123])))
	dY = Fn869(m, iH+742320, 0, aeR, aeS, aeT, aeU)
	a = m.M
	if dY == 0 {
		Bx = 0
		rm = a6
		rn = ow
		ro = Bx
		rp = dX
		rq = Bx
		rr = by
		rs = bZ
		rt = a5
		goto aH
	}
	aeV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
	a = m.M
	aeW = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(aeW)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(dY)+64)) = oy
	By = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < By {
		goto kM
	}
	*(*int32)(unsafe.Add(a, uint32(oy))) = By + 1
kM:
	*(*int32)(unsafe.Add(a, uint32(dY)+76)) = bZ
	iI = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < iI {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iI + 1
	if iI == 1073741823 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = iI
	if iI != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
bf:
	Bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bz
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dY
	fq = Fn864(m, dX, b+52, -2147483647, Bz)
	a = m.M
	BA = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < BA {
		goto fl
	}
	BB = BA + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = BB
	if BB != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
fl:
	BC = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < BC {
		goto fm
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = BD
	if BD != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
fm:
	BE = 228
	if fq == 0 {
		qD = BE
		goto aT
	}
	aeX = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	aeY = m.G9
	aeZ = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(aeZ)+uint32(_consts[124])))
	if aeX != aeY {
		goto kN
	}
	ae0 = m.Env.PyDict_SetItem(m, a6, BF, fq)
	a = m.M
	BG = ae0
kO:
	if 0 <= BG {
		goto kP
	}
	s = a6
	t = BE
	u = by
	v = 0
	w = fq
	x = a5
	goto c
kN:
	ae1 = m.Env.PyObject_SetItem(m, a6, BF, fq)
	a = m.M
	BG = ae1
	goto kO
kP:
	BH = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < BH {
		goto fn
	}
	BI = BH + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = BI
	if BI != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
fn:
	BJ = 225
	ae2 = m.G1
	ae3 = *(*int32)(unsafe.Add(a, uint32(ae2)+uint32(_consts[117])))
	fr = Fn866(m, by, ae3, a5, a6)
	a = m.M
	if fr == 0 {
		qD = BJ
		goto aT
	}
	ae4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fr)
	a = m.M
	BK = m.G1
	ae5 = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[1])))
	ae6 = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[117])))
	ae7 = m.Env.PyDict_SetItem(m, ae5, ae6, fr)
	a = m.M
	if !(0 <= ae7) {
		s = a6
		t = BJ
		u = by
		v = 0
		w = fr
		x = a5
		goto c
	}
	BL = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < BL {
		goto fo
	}
	BM = BL + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = BM
	if BM != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
fo:
	BN = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < BN {
		goto fp
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = BO
	if BO != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
fp:
	BP = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < BP {
		goto fq
	}
	BQ = BP + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = BQ
	if BQ != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
fq:
	BR = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < BR {
		goto fr
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = BS
	if BS != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
fr:
	ae8 = m.G1
	ae9 = *(*int32)(unsafe.Add(a, uint32(ae8)+uint32(_consts[117])))
	g8 = Fn863(m, ae9)
	a = m.M
	if g8 == 0 {
		d = 1
		e = 245
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g8
	a7 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a7 == 0 {
		BT = 0
		R9 = BT
		Sa = BT
		Sb = g8
		goto c0
	}
	BU = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < BU {
		goto fs
	}
	BV = BU + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = BV
	if BV != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
fs:
	BW = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < BW {
		goto kQ
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = BW + 1
kQ:
	ay = Fn867(m, a7)
	a = m.M
	if ay == 0 {
		R9 = a7
		Sa = 0
		Sb = a7
		goto c0
	}
	BX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < BX {
		goto ft
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = BY
	if BY != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
ft:
	Z = Fn868(m, ay)
	a = m.M
	if Z != 0 {
		goto kR
	}
	BZ = 0
	B1 = BZ
	B2 = BZ
kS:
	lg = a7
	lh = B1
	li = 0
	lj = B2
bg:
	oE = 0
	ac = ay
	ad = 245
	ae = oE
	af = oE
	ag = lg
	ah = lh
	ai = oE
	aj = li
	ak = lj
	goto f
kT:
	af2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dZ)
	a = m.M
	Fn873(m, bn, dZ)
	a = m.M
	Cw = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Cw {
		goto fu
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Cx
	if Cx != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
fu:
	Cy = 0
	Cz = m.G1
	af3 = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[1])))
	af4 = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[125])))
	af5 = m.Env.PyDict_SetItem(m, af3, af4, dZ)
	a = m.M
	if Cy <= af5 {
		goto kU
	}
	mm = ay
	mn = 245
	mo = dZ
	mp = Cy
	mq = z
	mr = Z
	goto aq
kV:
	if ay == a7 {
		goto fv
	}
	afc = m.G1
	afd = m.Env.PyDict_SetItemString(m, z, afc+95045, a7)
	a = m.M
	if 0 <= afd {
		goto fv
	}
	lg = a7
	lh = 0
	li = z
	lj = Z
	goto bg
kR:
	oz = m.G1
	B0 = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[125])))
	afa = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[47])))
	afb = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[126])))
	z = Fn865(m, Z, ay, B0, B0, afa, afb)
	a = m.M
	if z != 0 {
		goto kV
	}
	B1 = 0
	B2 = Z
	goto kS
fv:
	B3 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < B3 {
		goto fw
	}
	B4 = B3 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = B4
	if B4 != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
fw:
	oA = 0
	bn = m.Env.PyList_New(m, oA)
	a = m.M
	if bn == 0 {
		lg = 0
		lh = oA
		li = z
		lj = Z
		goto bg
	}
	b0 = m.Env.PyDict_New(m)
	a = m.M
	if b0 == 0 {
		s = ay
		t = 248
		u = bn
		v = oA
		w = z
		x = Z
		goto c
	}
	B5 = 0
	B6 = 248
	B7 = m.G1
	afe = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[79])))
	aff = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[80])))
	afg = m.Env.PyDict_SetItem(m, b0, afe, aff)
	a = m.M
	if afg < B5 {
		ms = B5
		goto ap
	}
	B8 = 0
	B9 = m.G1
	afh = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[81])))
	afi = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[80])))
	afj = m.Env.PyDict_SetItem(m, b0, afh, afi)
	a = m.M
	if afj < B8 {
		ms = B8
		goto ap
	}
	Ca = 0
	Cb = m.G1
	afk = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[82])))
	afl = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[80])))
	afm = m.Env.PyDict_SetItem(m, b0, afk, afl)
	a = m.M
	if afm < Ca {
		ms = Ca
		goto ap
	}
	Cc = 0
	Cd = m.G1
	afn = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[57])))
	afo = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[83])))
	afp = m.Env.PyDict_SetItem(m, b0, afn, afo)
	a = m.M
	if afp < Cc {
		ms = Cc
		goto ap
	}
	iJ = m.G1
	afq = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[127])))
	afr = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[47])))
	afs = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[1])))
	aft = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[128])))
	cp = Fn869(m, iJ+742336, 0, afq, afr, afs, aft)
	a = m.M
	if cp == 0 {
		lf = 0
		f = ay
		g = B6
		h = lf
		c = b0
		i = lf
		j = bn
		k = lf
		l = lf
		n = z
		o = Z
		goto b
	}
	afu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cp)
	a = m.M
	afv = m.Env.PyList_Append(m, bn, cp)
	a = m.M
	afw = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(afw)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(cp)+64)) = oB
	Ce = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < Ce {
		goto kW
	}
	*(*int32)(unsafe.Add(a, uint32(oB))) = Ce + 1
kW:
	*(*int32)(unsafe.Add(a, uint32(cp)+76)) = b0
	iK = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < iK {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = iK + 1
	if iK == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = iK
	if iK != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bh:
	afx = *(*int32)(unsafe.Add(a, uint32(z)+4))
	afy = m.G9
	afz = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[87])))
	if afx != afy {
		goto kX
	}
	afA = m.Env.PyDict_SetItem(m, z, Cf, cp)
	a = m.M
	Cg = afA
kY:
	Ch = 0
	if Ch <= Cg {
		goto kZ
	}
	R1 = ay
	R2 = 248
	R3 = cp
	R4 = bn
	R5 = Ch
	R6 = z
	R7 = Z
	goto c1
kX:
	afB = m.Env.PyObject_SetItem(m, z, Cf, cp)
	a = m.M
	Cg = afB
	goto kY
kZ:
	Ci = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < Ci {
		goto fx
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = Cj
	if Cj != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
fx:
	Ck = 256
	cq = m.Env.PyDict_New(m)
	a = m.M
	if cq == 0 {
		s = ay
		t = Ck
		u = bn
		v = 0
		w = z
		x = Z
		goto c
	}
	Cl = m.G1
	afC = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[119])))
	afD = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[73])))
	afE = m.Env.PyDict_SetItem(m, cq, afC, afD)
	a = m.M
	if afE < 0 {
		goto M
	}
	Cm = m.G1
	afF = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[48])))
	afG = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[39])))
	afH = m.Env.PyDict_SetItem(m, cq, afF, afG)
	a = m.M
	if afH < 0 {
		goto M
	}
	Cn = m.G1
	afI = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[120])))
	afJ = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[121])))
	afK = m.Env.PyDict_SetItem(m, cq, afI, afJ)
	a = m.M
	if afK < 0 {
		goto M
	}
	Co = m.G1
	afL = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[57])))
	afM = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[83])))
	afN = m.Env.PyDict_SetItem(m, cq, afL, afM)
	a = m.M
	if afN < 0 {
		goto M
	}
	iL = m.G1
	Cp = 0
	afO = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[129])))
	afP = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[47])))
	afQ = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[1])))
	afR = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[130])))
	cr = Fn869(m, iL+742352, Cp, afO, afP, afQ, afR)
	a = m.M
	if cr == Cp {
		goto M
	}
	afS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
	a = m.M
	afT = m.Env.PyList_Append(m, bn, cr)
	a = m.M
	afU = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(afU)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(cr)+64)) = oC
	Cq = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < Cq {
		goto k0
	}
	*(*int32)(unsafe.Add(a, uint32(oC))) = Cq + 1
k0:
	*(*int32)(unsafe.Add(a, uint32(cr)+76)) = cq
	iM = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iM {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = iM + 1
	if iM == 1073741823 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = iM
	if iM != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bi:
	afV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	afW = m.G9
	afX = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(afX)+uint32(_consts[124])))
	if afV != afW {
		goto k1
	}
	afY = m.Env.PyDict_SetItem(m, z, Cr, cr)
	a = m.M
	Cs = afY
k2:
	Ct = 0
	if Ct <= Cs {
		goto k3
	}
	oD = 0
	f = ay
	g = 256
	h = oD
	c = cr
	i = Ct
	j = bn
	k = oD
	l = oD
	n = z
	o = Z
	goto b
k1:
	afZ = m.Env.PyObject_SetItem(m, z, Cr, cr)
	a = m.M
	Cs = afZ
	goto k2
k3:
	Cu = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < Cu {
		goto fy
	}
	Cv = Cu + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = Cv
	if Cv != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
fy:
	af0 = m.G1
	af1 = *(*int32)(unsafe.Add(a, uint32(af0)+uint32(_consts[125])))
	dZ = Fn866(m, Z, af1, ay, z)
	a = m.M
	if dZ != 0 {
		goto kT
	}
	lg = bn
	lh = 0
	li = z
	lj = Z
	goto bg
kU:
	CA = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < CA {
		goto fz
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = CB
	if CB != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
fz:
	CC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < CC {
		goto fA
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = CD
	if CD != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
fA:
	CE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < CE {
		goto fB
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = CF
	if CF != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
fB:
	CG = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < CG {
		goto fC
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = CH
	if CH != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
fC:
	af6 = m.G1
	af7 = *(*int32)(unsafe.Add(a, uint32(af6)+uint32(_consts[93])))
	g9 = Fn863(m, af7)
	a = m.M
	if g9 == 0 {
		d = 1
		e = 265
		goto a
	}
	af8 = m.G1
	af9 = *(*int32)(unsafe.Add(a, uint32(af8)+uint32(_consts[117])))
	ha = Fn863(m, af9)
	a = m.M
	if ha == 0 {
		CI = 0
		RZ = CI
		R0 = CI
		goto c2
	}
	fs = Fn871(m, g9, ha)
	a = m.M
	if fs == 0 {
		RZ = 0
		R0 = ha
		goto c2
	}
	CJ = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < CJ {
		goto fD
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = CK
	if CK != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
fD:
	CL = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < CL {
		goto fE
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = CM
	if CM != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
fE:
	aga = m.G1
	agb = *(*int32)(unsafe.Add(a, uint32(aga)+uint32(_consts[117])))
	hb = Fn863(m, agb)
	a = m.M
	if hb == 0 {
		qU = 265
		qV = 0
		qW = fs
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fs
	a8 = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if a8 == 0 {
		cL = 265
		cM = fs
		cN = hb
		goto j
	}
	CN = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < CN {
		goto fF
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = CO
	if CO != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
fF:
	CP = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < CP {
		goto fG
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = CQ
	if CQ != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
fG:
	CR = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < CR {
		goto k4
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = CR + 1
k4:
	oF = 265
	K = Fn867(m, a8)
	a = m.M
	if K == 0 {
		mK = a8
		rb = oF
		goto aJ
	}
	CS = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < CS {
		goto fH
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = CT
	if CT != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
fH:
	az = Fn868(m, K)
	a = m.M
	if az == 0 {
		RV = a8
		RW = oF
		RX = K
		goto c3
	}
	CU = m.G1
	CV = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[131])))
	agc = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[47])))
	B = Fn865(m, az, K, CV, CV, agc, 0)
	a = m.M
	if B == 0 {
		CW = 0
		s = a8
		t = oF
		u = CW
		v = CW
		w = K
		x = az
		goto c
	}
	if K == a8 {
		goto k5
	}
	CX = 0
	agd = m.G1
	age = m.Env.PyDict_SetItemString(m, B, agd+95045, a8)
	a = m.M
	if !(CX <= age) {
		mm = a8
		mn = 265
		mo = B
		mp = CX
		mq = K
		mr = az
		goto aq
	}
k5:
	CY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < CY {
		goto fI
	}
	CZ = CY + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = CZ
	if CZ != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
fI:
	ft = 266
	bo = m.Env.PyDict_New(m)
	a = m.M
	if bo == 0 {
		qu = ft
		goto aV
	}
	C0 = 0
	C1 = m.G1
	agf = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[119])))
	agg = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[73])))
	agh = m.Env.PyDict_SetItem(m, bo, agf, agg)
	a = m.M
	if agh < C0 {
		ed = bo
		ee = ft
		ef = B
		eg = C0
		eh = K
		ei = az
		goto s
	}
	C2 = 0
	C3 = m.G1
	agi = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[48])))
	agj = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[39])))
	agk = m.Env.PyDict_SetItem(m, bo, agi, agj)
	a = m.M
	if agk < C2 {
		ed = bo
		ee = ft
		ef = B
		eg = C2
		eh = K
		ei = az
		goto s
	}
	C4 = 0
	C5 = m.G1
	agl = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[120])))
	agm = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[121])))
	agn = m.Env.PyDict_SetItem(m, bo, agl, agm)
	a = m.M
	if agn < C4 {
		ed = bo
		ee = ft
		ef = B
		eg = C4
		eh = K
		ei = az
		goto s
	}
	C6 = 0
	C7 = m.G1
	ago = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[57])))
	agp = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[83])))
	agq = m.Env.PyDict_SetItem(m, bo, ago, agp)
	a = m.M
	if agq < C6 {
		ed = bo
		ee = ft
		ef = B
		eg = C6
		eh = K
		ei = az
		goto s
	}
	oG = 0
	iN = m.G1
	agr = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[132])))
	ags = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[47])))
	agt = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[1])))
	agu = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[133])))
	cU = Fn869(m, iN+742368, oG, agr, ags, agt, agu)
	a = m.M
	if cU == oG {
		ed = bo
		ee = ft
		ef = B
		eg = oG
		eh = K
		ei = az
		goto s
	}
	agv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cU)
	a = m.M
	agw = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(agw)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(cU)+64)) = oH
	C8 = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < C8 {
		goto k6
	}
	*(*int32)(unsafe.Add(a, uint32(oH))) = C8 + 1
k6:
	*(*int32)(unsafe.Add(a, uint32(cU)+76)) = bo
	iO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < iO {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = iO + 1
	if iO == 1073741823 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = iO
	if iO != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bj:
	agx = *(*int32)(unsafe.Add(a, uint32(B)+4))
	agy = m.G9
	agz = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(agz)+uint32(_consts[124])))
	if agx != agy {
		goto k7
	}
	agA = m.Env.PyDict_SetItem(m, B, C9, cU)
	a = m.M
	Da = agA
k8:
	Db = 0
	if Db <= Da {
		goto k9
	}
	lk = 0
	f = Db
	g = ft
	h = lk
	c = B
	i = lk
	j = cU
	k = lk
	l = lk
	n = K
	o = az
	goto b
k7:
	agB = m.Env.PyObject_SetItem(m, B, C9, cU)
	a = m.M
	Da = agB
	goto k8
k9:
	Dc = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < Dc {
		goto fJ
	}
	Dd = Dc + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = Dd
	if Dd != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
fJ:
	oI = 275
	dm = m.Env.PyDict_New(m)
	a = m.M
	if dm == 0 {
		qu = oI
		goto aV
	}
	De = 0
	Df = m.G1
	agC = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[97])))
	agD = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[98])))
	agE = m.Env.PyDict_SetItem(m, dm, agC, agD)
	a = m.M
	if agE < De {
		qt = De
		goto aW
	}
	Dg = 0
	Dh = m.G1
	agF = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[57])))
	agG = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[117])))
	agH = m.Env.PyDict_SetItem(m, dm, agF, agG)
	a = m.M
	if agH < Dg {
		qt = Dg
		goto aW
	}
	oJ = 0
	iP = m.G1
	agI = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[134])))
	agJ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[47])))
	agK = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[1])))
	agL = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[135])))
	dn = Fn869(m, iP+742384, oJ, agI, agJ, agK, agL)
	a = m.M
	if dn == oJ {
		qt = oJ
		goto aW
	}
	agM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+76)) = dm
	iQ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < iQ {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = iQ + 1
	if iQ == 1073741823 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = iQ
	if iQ != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bk:
	agN = *(*int32)(unsafe.Add(a, uint32(B)+4))
	agO = m.G9
	agP = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(agP)+uint32(_consts[104])))
	if agN != agO {
		goto la
	}
	agQ = m.Env.PyDict_SetItem(m, B, Di, dn)
	a = m.M
	Dj = agQ
lb:
	if Dj < 0 {
		RQ = dn
		RR = oI
		goto c4
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < Dk {
		goto fK
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = Dl
	if Dl != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
fK:
	Dm = 265
	agS = m.G1
	agT = *(*int32)(unsafe.Add(a, uint32(agS)+uint32(_consts[131])))
	fu = Fn866(m, az, agT, K, B)
	a = m.M
	if fu == 0 {
		qu = Dm
		goto aV
	}
	agU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
	a = m.M
	Dn = m.G1
	agV = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[1])))
	agW = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[131])))
	agX = m.Env.PyDict_SetItem(m, agV, agW, fu)
	a = m.M
	if agX < 0 {
		RQ = fu
		RR = Dm
		goto c4
	}
	Do = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < Do {
		goto fL
	}
	Dp = Do + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = Dp
	if Dp != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
fL:
	Dq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Dq {
		goto fM
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = Dr
	if Dr != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
fM:
	Ds = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Ds {
		goto fN
	}
	Dt = Ds + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Dt
	if Dt != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
fN:
	Du = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Du {
		goto fO
	}
	Dv = Du + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = Dv
	if Dv != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
fO:
	agY = m.G1
	agZ = *(*int32)(unsafe.Add(a, uint32(agY)+uint32(_consts[111])))
	hc = Fn863(m, agZ)
	a = m.M
	if hc != 0 {
		goto lc
	}
	d = 1
	e = 284
	goto a
la:
	agR = m.Env.PyObject_SetItem(m, B, Di, dn)
	a = m.M
	Dj = agR
	goto lb
lc:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hc
	aA = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aA == 0 {
		qU = 284
		qV = 0
		qW = hc
		goto aO
	}
	Dw = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < Dw {
		goto fP
	}
	Dx = Dw + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = Dx
	if Dx != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
fP:
	Dy = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < Dy {
		goto ld
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = Dy + 1
ld:
	aa = Fn867(m, aA)
	a = m.M
	if aa == 0 {
		rw = 284
		rx = 0
		ry = aA
		rz = aA
		goto aE
	}
	Dz = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < Dz {
		goto fQ
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = DA
	if DA != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
fQ:
	DB = 0
	bp = Fn868(m, aa)
	a = m.M
	if bp == 0 {
		DC = 0
		mD = 284
		mE = aa
		mF = DC
		mG = DB
		mH = DC
		mI = aA
		goto al
	}
	oK = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[136])))
	ag0 = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[47])))
	ag1 = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[137])))
	aB = Fn865(m, bp, aa, DD, DD, ag0, ag1)
	a = m.M
	if aB == 0 {
		iR = 0
		f = iR
		g = 284
		h = iR
		c = aa
		i = iR
		j = iR
		k = DB
		l = iR
		n = bp
		o = aA
		goto b
	}
	if aa == aA {
		goto le
	}
	DE = 0
	ag2 = m.G1
	ag3 = m.Env.PyDict_SetItemString(m, aB, ag2+95045, aA)
	a = m.M
	if !(DE <= ag3) {
		ed = aB
		ee = 284
		ef = aa
		eg = DE
		eh = bp
		ei = aA
		goto s
	}
le:
	DF = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < DF {
		goto fR
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = DG
	if DG != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
fR:
	DH = 0
	iS = 287
	ag4 = m.G1
	ag5 = *(*int32)(unsafe.Add(a, uint32(ag4)+uint32(_consts[14])))
	fv = Fn863(m, ag5)
	a = m.M
	if fv == 0 {
		DI = 0
		ej = aB
		ek = iS
		el = aa
		em = DI
		en = DI
		eo = bp
		ep = DH
		goto r
	}
	cs = m.Env.PyDict_New(m)
	a = m.M
	if cs == 0 {
		ej = aB
		ek = iS
		el = aa
		em = fv
		en = 0
		eo = bp
		ep = DH
		goto r
	}
	DJ = 0
	DK = m.G1
	ag6 = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[119])))
	ag7 = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[73])))
	ag8 = m.Env.PyDict_SetItem(m, cs, ag6, ag7)
	a = m.M
	if ag8 < DJ {
		jY = DJ
		goto N
	}
	DL = 0
	DM = m.G1
	ag9 = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[48])))
	aha = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[39])))
	ahb = m.Env.PyDict_SetItem(m, cs, ag9, aha)
	a = m.M
	if ahb < DL {
		jY = DL
		goto N
	}
	DN = 0
	DO = m.G1
	ahc = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[120])))
	ahd = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[121])))
	ahe = m.Env.PyDict_SetItem(m, cs, ahc, ahd)
	a = m.M
	if ahe < DN {
		jY = DN
		goto N
	}
	DP = 0
	DQ = m.G1
	ahf = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[57])))
	ahg = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[83])))
	ahh = m.Env.PyDict_SetItem(m, cs, ahf, ahg)
	a = m.M
	if ahh < DP {
		jY = DP
		goto N
	}
	oL = 0
	iT = m.G1
	ahi = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[138])))
	ahj = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[47])))
	ahk = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[1])))
	ahl = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[139])))
	d0 = Fn869(m, iT+742400, oL, ahi, ahj, ahk, ahl)
	a = m.M
	if d0 == oL {
		jY = oL
		goto N
	}
	ahm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d0)
	a = m.M
	ahn = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(ahn)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(d0)+64)) = oM
	DR = *(*int32)(unsafe.Add(a, uint32(oM)))
	if 1073741823 < DR {
		goto lf
	}
	*(*int32)(unsafe.Add(a, uint32(oM))) = DR + 1
lf:
	*(*int32)(unsafe.Add(a, uint32(d0)+76)) = cs
	iU = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < iU {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = iU + 1
	if iU == 1073741823 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = iU
	if iU != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
bl:
	DS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = DS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d0
	fw = Fn864(m, fv, b+52, -2147483647, DS)
	a = m.M
	DT = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < DT {
		goto fS
	}
	DU = DT + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = DU
	if DU != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
fS:
	DV = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < DV {
		goto fT
	}
	DW = DV + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = DW
	if DW != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
fT:
	if fw == 0 {
		RG = aB
		RH = iS
		RI = aa
		RJ = bp
		goto c6
	}
	aho = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	ahp = m.G9
	ahq = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(ahq)+uint32(_consts[124])))
	if aho != ahp {
		goto lg
	}
	ahr = m.Env.PyDict_SetItem(m, aB, DX, fw)
	a = m.M
	DY = ahr
lh:
	if 0 <= DY {
		goto li
	}
	iV = 0
	f = aB
	g = iS
	h = iV
	c = aa
	i = iV
	j = iV
	k = iV
	l = iV
	n = bp
	o = fw
	goto b
lg:
	ahs = m.Env.PyObject_SetItem(m, aB, DX, fw)
	a = m.M
	DY = ahs
	goto lh
li:
	DZ = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < DZ {
		goto fU
	}
	D0 = DZ + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = D0
	if D0 != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
fU:
	aht = m.G1
	ahu = *(*int32)(unsafe.Add(a, uint32(aht)+uint32(_consts[136])))
	fx = Fn866(m, bp, ahu, aa, aB)
	a = m.M
	if fx == 0 {
		RK = aB
		RL = 284
		RM = aa
		RN = 0
		RO = bp
		goto c5
	}
	ahv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fx)
	a = m.M
	D1 = m.G1
	ahw = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[1])))
	ahx = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[136])))
	ahy = m.Env.PyDict_SetItem(m, ahw, ahx, fx)
	a = m.M
	if !(0 <= ahy) {
		iW = 0
		f = aB
		g = 284
		h = iW
		c = aa
		i = iW
		j = iW
		k = iW
		l = iW
		n = bp
		o = fx
		goto b
	}
	D2 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < D2 {
		goto fV
	}
	D3 = D2 + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = D3
	if D3 != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
fV:
	D4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < D4 {
		goto fW
	}
	D5 = D4 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = D5
	if D5 != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
fW:
	D6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < D6 {
		goto fX
	}
	D7 = D6 + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = D7
	if D7 != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
fX:
	D8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < D8 {
		goto fY
	}
	D9 = D8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = D9
	if D9 != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
fY:
	ahz = m.G1
	ahA = *(*int32)(unsafe.Add(a, uint32(ahz)+uint32(_consts[136])))
	hd = Fn863(m, ahA)
	a = m.M
	if hd == 0 {
		d = 1
		e = 308
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hd
	oN = 0
	Ea = 308
	aC = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aC == oN {
		RC = Ea
		RD = hd
		RE = oN
		goto c7
	}
	Eb = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < Eb {
		goto fZ
	}
	Ec = Eb + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = Ec
	if Ec != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
fZ:
	Ed = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Ed {
		goto lj
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = Ed + 1
lj:
	L = Fn867(m, aC)
	a = m.M
	if L == 0 {
		he = 0
		f = he
		g = Ea
		h = he
		c = aC
		i = he
		j = he
		k = he
		l = he
		n = aC
		o = oN
		goto b
	}
	Ee = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Ee {
		goto f0
	}
	Ef = Ee + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = Ef
	if Ef != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
f0:
	aD = Fn868(m, L)
	a = m.M
	if aD == 0 {
		qv = L
		qw = 308
		qx = 0
		qy = aC
		goto aU
	}
	iX = 308
	oO = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[140])))
	ahB = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[47])))
	ahC = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[141])))
	C = Fn865(m, aD, L, Eg, Eg, ahB, ahC)
	a = m.M
	if C == 0 {
		RG = L
		RH = iX
		RI = aD
		RJ = aC
		goto c6
	}
	if L == aC {
		goto lk
	}
	Eh = 0
	ahD = m.G1
	ahE = m.Env.PyDict_SetItemString(m, C, ahD+95045, aC)
	a = m.M
	if ahE < Eh {
		ed = L
		ee = iX
		ef = aD
		eg = Eh
		eh = aC
		ei = C
		goto s
	}
lk:
	Ei = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Ei {
		goto f1
	}
	Ej = Ei + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = Ej
	if Ej != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
f1:
	ll = 0
	bz = m.Env.PyList_New(m, ll)
	a = m.M
	if bz == ll {
		Rw = L
		Rx = iX
		Ry = aD
		Rz = ll
		RA = C
		goto c8
	}
	ct = m.Env.PyDict_New(m)
	a = m.M
	if ct == 0 {
		ed = L
		ee = 311
		ef = aD
		eg = ll
		eh = bz
		ei = C
		goto s
	}
	Ek = 0
	El = m.G1
	ahF = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[79])))
	ahG = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[80])))
	ahH = m.Env.PyDict_SetItem(m, ct, ahF, ahG)
	a = m.M
	if ahH < Ek {
		jX = Ek
		goto O
	}
	Em = 0
	En = m.G1
	ahI = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[81])))
	ahJ = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[80])))
	ahK = m.Env.PyDict_SetItem(m, ct, ahI, ahJ)
	a = m.M
	if ahK < Em {
		jX = Em
		goto O
	}
	Eo = 0
	Ep = m.G1
	ahL = *(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[82])))
	ahM = *(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[80])))
	ahN = m.Env.PyDict_SetItem(m, ct, ahL, ahM)
	a = m.M
	if ahN < Eo {
		jX = Eo
		goto O
	}
	Eq = 0
	Er = m.G1
	ahO = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[57])))
	ahP = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[83])))
	ahQ = m.Env.PyDict_SetItem(m, ct, ahO, ahP)
	a = m.M
	if ahQ < Eq {
		jX = Eq
		goto O
	}
	oP = 0
	iY = m.G1
	ahR = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[142])))
	ahS = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[47])))
	ahT = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[1])))
	ahU = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[143])))
	cu = Fn869(m, iY+742416, oP, ahR, ahS, ahT, ahU)
	a = m.M
	if cu == oP {
		jX = oP
		goto O
	}
	ahV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	ahW = m.Env.PyList_Append(m, bz, cu)
	a = m.M
	ahX = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(ahX)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(cu)+64)) = oQ
	Es = *(*int32)(unsafe.Add(a, uint32(oQ)))
	if 1073741823 < Es {
		goto ll
	}
	*(*int32)(unsafe.Add(a, uint32(oQ))) = Es + 1
ll:
	*(*int32)(unsafe.Add(a, uint32(cu)+76)) = ct
	iZ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < iZ {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = iZ + 1
	if iZ == 1073741823 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = iZ
	if iZ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bm:
	ahY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ahZ = m.G9
	ah0 = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(ah0)+uint32(_consts[87])))
	if ahY != ahZ {
		goto lm
	}
	ah1 = m.Env.PyDict_SetItem(m, C, Et, cu)
	a = m.M
	Eu = ah1
ln:
	if 0 <= Eu {
		goto lo
	}
	ej = L
	ek = 311
	el = aD
	em = 0
	en = cu
	eo = bz
	ep = C
	goto r
lm:
	ah2 = m.Env.PyObject_SetItem(m, C, Et, cu)
	a = m.M
	Eu = ah2
	goto ln
lo:
	Ev = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < Ev {
		goto f2
	}
	Ew = Ev + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = Ew
	if Ew != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
f2:
	cv = m.Env.PyDict_New(m)
	a = m.M
	if cv == 0 {
		mm = L
		mn = 319
		mo = aD
		mp = 0
		mq = bz
		mr = C
		goto aq
	}
	Ex = 0
	Ey = m.G1
	ah3 = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[119])))
	ah4 = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[73])))
	ah5 = m.Env.PyDict_SetItem(m, cv, ah3, ah4)
	a = m.M
	if ah5 < Ex {
		jW = Ex
		goto P
	}
	Ez = 0
	EA = m.G1
	ah6 = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[48])))
	ah7 = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[39])))
	ah8 = m.Env.PyDict_SetItem(m, cv, ah6, ah7)
	a = m.M
	if ah8 < Ez {
		jW = Ez
		goto P
	}
	EB = 0
	EC = m.G1
	ah9 = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[120])))
	aia = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[121])))
	aib = m.Env.PyDict_SetItem(m, cv, ah9, aia)
	a = m.M
	if aib < EB {
		jW = EB
		goto P
	}
	ED = 0
	EE = m.G1
	aic = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[57])))
	aid = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[83])))
	aie = m.Env.PyDict_SetItem(m, cv, aic, aid)
	a = m.M
	if aie < ED {
		jW = ED
		goto P
	}
	oR = 0
	i0 = m.G1
	aif = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[144])))
	aig = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[47])))
	aih = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[1])))
	aii = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[145])))
	cw = Fn869(m, i0+742432, oR, aif, aig, aih, aii)
	a = m.M
	if cw == oR {
		jW = oR
		goto P
	}
	aij = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	aik = m.Env.PyList_Append(m, bz, cw)
	a = m.M
	ail = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(ail)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(cw)+64)) = oS
	EF = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < EF {
		goto lp
	}
	*(*int32)(unsafe.Add(a, uint32(oS))) = EF + 1
lp:
	*(*int32)(unsafe.Add(a, uint32(cw)+76)) = cv
	i1 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < i1 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = i1 + 1
	if i1 == 1073741823 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = i1
	if i1 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bn:
	aim = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ain = m.G9
	aio = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(aio)+uint32(_consts[124])))
	if aim != ain {
		goto lq
	}
	aip = m.Env.PyDict_SetItem(m, C, EG, cw)
	a = m.M
	EH = aip
lr:
	if 0 <= EH {
		goto ls
	}
	ej = L
	ek = 319
	el = aD
	em = cw
	en = 0
	eo = bz
	ep = C
	goto r
lq:
	aiq = m.Env.PyObject_SetItem(m, C, EG, cw)
	a = m.M
	EH = aiq
	goto lr
ls:
	EI = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < EI {
		goto f3
	}
	EJ = EI + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = EJ
	if EJ != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
f3:
	air = m.G1
	ais = *(*int32)(unsafe.Add(a, uint32(air)+uint32(_consts[140])))
	d1 = Fn866(m, aD, ais, L, C)
	a = m.M
	if d1 == 0 {
		mm = L
		mn = iX
		mo = aD
		mp = 0
		mq = bz
		mr = C
		goto aq
	}
	ait = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d1)
	a = m.M
	Fn873(m, bz, d1)
	a = m.M
	EK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < EK {
		goto f4
	}
	EL = EK + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = EL
	if EL != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
f4:
	EM = m.G1
	aiu = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[1])))
	aiv = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[140])))
	aiw = m.Env.PyDict_SetItem(m, aiu, aiv, d1)
	a = m.M
	if !(0 <= aiw) {
		EN = 0
		ca = L
		cb = iX
		cc = EN
		cd = aD
		ce = d1
		cf = EN
		cg = C
		goto i
	}
	EO = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < EO {
		goto f5
	}
	EP = EO + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = EP
	if EP != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
f5:
	EQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < EQ {
		goto f6
	}
	ER = EQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ER
	if ER != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f6:
	ES = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ES {
		goto f7
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ET
	if ET != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
f7:
	EU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < EU {
		goto f8
	}
	EV = EU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = EV
	if EV != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
f8:
	aix = m.G1
	aiy = *(*int32)(unsafe.Add(a, uint32(aix)+uint32(_consts[93])))
	fy = Fn863(m, aiy)
	a = m.M
	if fy == 0 {
		d = 1
		e = 328
		goto a
	}
	aiz = m.G1
	aiA = *(*int32)(unsafe.Add(a, uint32(aiz)+uint32(_consts[136])))
	hf = Fn863(m, aiA)
	a = m.M
	if hf == 0 {
		hN = fy
		hO = 328
		hP = 0
		goto y
	}
	fz = Fn871(m, fy, hf)
	a = m.M
	if fz != 0 {
		goto lt
	}
	GV = fy
	GW = 328
	GX = hf
	GY = 0
lu:
	kc = GV
	kd = GW
	ke = GX
	kf = GY
	kg = 0
	goto H
lv:
	GZ = 0
	G2 = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[146])))
	akk = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[47])))
	bO = Fn865(m, cz, bB, G4, G4, akk, GZ)
	a = m.M
	if bO != 0 {
		goto lw
	}
	Ha = 0
	ca = aG
	cb = jb
	cc = Ha
	cd = bB
	ce = cz
	cf = Ha
	cg = GZ
	goto i
lt:
	EW = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < EW {
		goto f9
	}
	EX = EW + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = EX
	if EX != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
f9:
	EY = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < EY {
		goto ga
	}
	EZ = EY + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = EZ
	if EZ != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
ga:
	aiB = m.G1
	aiC = *(*int32)(unsafe.Add(a, uint32(aiB)+uint32(_consts[136])))
	hg = Fn863(m, aiC)
	a = m.M
	if hg == 0 {
		cL = 328
		cM = 0
		cN = fz
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hg
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fz
	E0 = 328
	aE = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aE == 0 {
		E1 = 0
		hQ = E0
		hR = hg
		hS = E1
		hT = E1
		hU = fz
		goto x
	}
	E2 = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < E2 {
		goto gb
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = E3
	if E3 != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
gb:
	E4 = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < E4 {
		goto gc
	}
	E5 = E4 + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = E5
	if E5 != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
gc:
	E6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < E6 {
		goto lx
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = E6 + 1
lx:
	ab = Fn867(m, aE)
	a = m.M
	if ab == 0 {
		fA = 0
		f = aE
		g = E0
		h = fA
		c = aE
		i = fA
		j = fA
		k = fA
		l = fA
		n = fA
		o = fA
		goto b
	}
	E7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < E7 {
		goto gd
	}
	E8 = E7 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = E8
	if E8 != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
gd:
	bq = Fn868(m, ab)
	a = m.M
	if bq == 0 {
		oT = 0
		s = aE
		t = 328
		u = oT
		v = oT
		w = oT
		x = ab
		goto c
	}
	E9 = 0
	Fa = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[147])))
	aiD = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[47])))
	N = Fn865(m, bq, ab, Fb, Fb, aiD, E9)
	a = m.M
	if N == 0 {
		Rw = aE
		Rx = 328
		Ry = bq
		Rz = E9
		RA = ab
		goto c8
	}
	if ab == aE {
		goto ly
	}
	Fc = 0
	aiE = m.G1
	aiF = m.Env.PyDict_SetItemString(m, N, aiE+95045, aE)
	a = m.M
	if !(Fc <= aiF) {
		f0 = aE
		f1 = 328
		f2 = bq
		f3 = N
		f4 = Fc
		f5 = 0
		f6 = ab
		goto v
	}
ly:
	Fd = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < Fd {
		goto ge
	}
	Fe = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = Fe
	if Fe != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ge:
	oU = 329
	cx = m.Env.PyDict_New(m)
	a = m.M
	if cx == 0 {
		Ru = oU
		goto c9
	}
	Ff = 0
	Fg = m.G1
	aiG = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[119])))
	aiH = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[73])))
	aiI = m.Env.PyDict_SetItem(m, cx, aiG, aiH)
	a = m.M
	if aiI < Ff {
		jV = Ff
		goto Q
	}
	Fh = 0
	Fi = m.G1
	aiJ = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[48])))
	aiK = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[39])))
	aiL = m.Env.PyDict_SetItem(m, cx, aiJ, aiK)
	a = m.M
	if aiL < Fh {
		jV = Fh
		goto Q
	}
	Fj = 0
	Fk = m.G1
	aiM = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[120])))
	aiN = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[121])))
	aiO = m.Env.PyDict_SetItem(m, cx, aiM, aiN)
	a = m.M
	if aiO < Fj {
		jV = Fj
		goto Q
	}
	Fl = 0
	Fm = m.G1
	aiP = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[57])))
	aiQ = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[83])))
	aiR = m.Env.PyDict_SetItem(m, cx, aiP, aiQ)
	a = m.M
	if aiR < Fl {
		jV = Fl
		goto Q
	}
	oV = 0
	i2 = m.G1
	aiS = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[148])))
	aiT = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[47])))
	aiU = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[1])))
	aiV = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[149])))
	cV = Fn869(m, i2+742448, oV, aiS, aiT, aiU, aiV)
	a = m.M
	if cV == oV {
		jV = oV
		goto Q
	}
	aiW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	aiX = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(aiX)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(cV)+64)) = oW
	Fn = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < Fn {
		goto lz
	}
	*(*int32)(unsafe.Add(a, uint32(oW))) = Fn + 1
lz:
	*(*int32)(unsafe.Add(a, uint32(cV)+76)) = cx
	i3 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < i3 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = i3 + 1
	if i3 == 1073741823 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = i3
	if i3 != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bo:
	aiY = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aiZ = m.G9
	ai0 = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(ai0)+uint32(_consts[124])))
	if aiY != aiZ {
		goto lA
	}
	ai1 = m.Env.PyDict_SetItem(m, N, Fo, cV)
	a = m.M
	Fp = ai1
lB:
	Fq = 0
	if Fq <= Fp {
		goto lC
	}
	lm = 0
	f = Fq
	g = oU
	h = lm
	c = bq
	i = N
	j = lm
	k = lm
	l = lm
	n = cV
	o = ab
	goto b
lA:
	ai2 = m.Env.PyObject_SetItem(m, N, Fo, cV)
	a = m.M
	Fp = ai2
	goto lB
lC:
	Fr = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < Fr {
		goto gf
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = Fs
	if Fs != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
gf:
	oX = 338
	do = m.Env.PyDict_New(m)
	a = m.M
	if do == 0 {
		Ru = oX
		goto c9
	}
	Ft = 0
	Fu = m.G1
	ai3 = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[97])))
	ai4 = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[98])))
	ai5 = m.Env.PyDict_SetItem(m, do, ai3, ai4)
	a = m.M
	if ai5 < Ft {
		qs = Ft
		goto aX
	}
	Fv = 0
	Fw = m.G1
	ai6 = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[57])))
	ai7 = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[136])))
	ai8 = m.Env.PyDict_SetItem(m, do, ai6, ai7)
	a = m.M
	if ai8 < Fv {
		qs = Fv
		goto aX
	}
	oY = 0
	i4 = m.G1
	ai9 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[150])))
	aja = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[47])))
	ajb = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[1])))
	ajc = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[151])))
	dp = Fn869(m, i4+742464, oY, ai9, aja, ajb, ajc)
	a = m.M
	if dp == oY {
		qs = oY
		goto aX
	}
	ajd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+76)) = do
	i5 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < i5 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = i5 + 1
	if i5 == 1073741823 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = i5
	if i5 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
bp:
	aje = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ajf = m.G9
	ajg = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(ajg)+uint32(_consts[104])))
	if aje != ajf {
		goto lD
	}
	ajh = m.Env.PyDict_SetItem(m, N, Fx, dp)
	a = m.M
	Fy = ajh
lE:
	if Fy < 0 {
		Ro = dp
		Rp = oX
		Rq = bq
		Rr = N
		Rs = ab
		goto da
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < Fz {
		goto gg
	}
	FA = Fz + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = FA
	if FA != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
gg:
	ajj = m.G1
	ajk = *(*int32)(unsafe.Add(a, uint32(ajj)+uint32(_consts[147])))
	fB = Fn866(m, bq, ajk, ab, N)
	a = m.M
	if fB != 0 {
		goto lF
	}
	FB = 0
	mY = 328
	mZ = FB
	m0 = bq
	m1 = N
	m2 = FB
	m3 = ab
	goto ah
lD:
	aji = m.Env.PyObject_SetItem(m, N, Fx, dp)
	a = m.M
	Fy = aji
	goto lE
lF:
	ajl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fB)
	a = m.M
	FC = m.G1
	ajm = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[1])))
	ajn = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[147])))
	ajo = m.Env.PyDict_SetItem(m, ajm, ajn, fB)
	a = m.M
	if !(0 <= ajo) {
		FD = 0
		ca = fB
		cb = 328
		cc = FD
		cd = bq
		ce = N
		cf = FD
		cg = ab
		goto i
	}
	FE = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < FE {
		goto gh
	}
	FF = FE + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = FF
	if FF != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
gh:
	FG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < FG {
		goto gi
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = FH
	if FH != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
gi:
	FI = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < FI {
		goto gj
	}
	FJ = FI + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = FJ
	if FJ != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
gj:
	FK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < FK {
		goto gk
	}
	FL = FK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = FL
	if FL != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
gk:
	ajp = m.G1
	ajq = *(*int32)(unsafe.Add(a, uint32(ajp)+uint32(_consts[113])))
	hh = Fn863(m, ajq)
	a = m.M
	if hh == 0 {
		d = 1
		e = 347
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hh
	aF = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aF == 0 {
		cL = 347
		cM = 0
		cN = hh
		goto j
	}
	FM = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < FM {
		goto gl
	}
	FN = FM + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = FN
	if FN != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
gl:
	FO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < FO {
		goto lG
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = FO + 1
lG:
	ln = 347
	bN = Fn867(m, aF)
	a = m.M
	if bN == 0 {
		i6 = 0
		dD = ln
		dE = i6
		dF = aF
		dG = i6
		dH = i6
		dI = i6
		dJ = i6
		dK = aF
		goto k
	}
	FP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < FP {
		goto gm
	}
	FQ = FP + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = FQ
	if FQ != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
gm:
	FR = 0
	cW = Fn868(m, bN)
	a = m.M
	if cW == 0 {
		hi = 0
		f = hi
		g = ln
		h = hi
		c = aF
		i = bN
		j = hi
		k = FR
		l = hi
		n = hi
		o = hi
		goto b
	}
	oZ = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[152])))
	ajr = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[47])))
	ajs = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[153])))
	dq = Fn865(m, cW, bN, FS, FS, ajr, ajs)
	a = m.M
	if dq == 0 {
		mD = ln
		mE = aF
		mF = bN
		mG = FR
		mH = 0
		mI = cW
		goto al
	}
	if bN == aF {
		goto lH
	}
	ajt = m.G1
	aju = m.Env.PyDict_SetItemString(m, dq, ajt+95045, aF)
	a = m.M
	if aju < 0 {
		Ro = dq
		Rp = ln
		Rq = aF
		Rr = bN
		Rs = cW
		goto da
	}
lH:
	FT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < FT {
		goto gn
	}
	FU = FT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = FU
	if FU != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
gn:
	ajv = m.G1
	ajw = *(*int32)(unsafe.Add(a, uint32(ajv)+uint32(_consts[152])))
	fC = Fn866(m, cW, ajw, bN, dq)
	a = m.M
	if fC == 0 {
		o0 = 0
		R1 = dq
		R2 = 347
		R3 = bN
		R4 = o0
		R5 = o0
		R6 = o0
		R7 = cW
		goto c1
	}
	ajx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	FV = 0
	FW = m.G1
	ajy = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[1])))
	ajz = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[152])))
	ajA = m.Env.PyDict_SetItem(m, ajy, ajz, fC)
	a = m.M
	if !(FV <= ajA) {
		qm = dq
		qn = 347
		qo = FV
		qp = fC
		qq = bN
		qr = cW
		goto aY
	}
	FX = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < FX {
		goto gp
	}
	FY = FX + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = FY
	if FY != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
gp:
	FZ = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < FZ {
		goto gq
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = F0
	if F0 != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
gq:
	F1 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < F1 {
		goto gr
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = F2
	if F2 != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
gr:
	F3 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < F3 {
		goto gs
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = F4
	if F4 != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
gs:
	ajB = m.G1
	ajC = *(*int32)(unsafe.Add(a, uint32(ajB)+uint32(_consts[152])))
	hj = Fn863(m, ajC)
	a = m.M
	if hj == 0 {
		d = 1
		e = 353
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hj
	a9 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a9 == 0 {
		dL = 353
		dM = hj
		dN = 0
		goto t
	}
	F5 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < F5 {
		goto gt
	}
	F6 = F5 + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = F6
	if F6 != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
gt:
	F7 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < F7 {
		goto lI
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = F7 + 1
lI:
	ba = Fn867(m, a9)
	a = m.M
	if ba == 0 {
		lo = 0
		aS = 353
		aT = lo
		aU = a9
		aV = lo
		aW = lo
		aX = lo
		aY = a9
		goto g
	}
	F8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < F8 {
		goto gu
	}
	F9 = F8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = F9
	if F9 != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
gu:
	bA = Fn868(m, ba)
	a = m.M
	if bA != 0 {
		goto lJ
	}
	i7 = 0
	Gb = i7
	Gc = i7
	Gd = i7
	Ge = i7
	Gf = i7
lK:
	ac = ba
	ad = 353
	ae = Gb
	af = Gc
	ag = Gd
	ah = Ge
	ai = 0
	aj = Gf
	ak = a9
	goto f
lL:
	if ba == a9 {
		goto gv
	}
	Gg = 0
	ajF = m.G1
	ajG = m.Env.PyDict_SetItemString(m, bb, ajF+95045, a9)
	a = m.M
	if Gg <= ajG {
		goto gv
	}
	qm = ba
	qn = 353
	qo = Gg
	qp = bb
	qq = bA
	qr = a9
	goto aY
lJ:
	o1 = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[154])))
	ajD = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[47])))
	ajE = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[155])))
	bb = Fn865(m, bA, ba, Ga, Ga, ajD, ajE)
	a = m.M
	if bb != 0 {
		goto lL
	}
	lp = 0
	Gb = lp
	Gc = bA
	Gd = lp
	Ge = lp
	Gf = lp
	goto lK
gv:
	Gh = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Gh {
		goto gw
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = Gi
	if Gi != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
gw:
	o2 = 0
	o3 = 353
	cX = m.Env.PyList_New(m, o2)
	a = m.M
	if cX == 0 {
		o4 = 0
		l6 = ba
		l7 = o3
		l8 = o4
		l9 = bb
		ma = bA
		mb = o4
		mc = o2
		md = o4
		goto aB
	}
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		f0 = ba
		f1 = 356
		f2 = bb
		f3 = bA
		f4 = o2
		f5 = 0
		f6 = cX
		goto v
	}
	Gj = 0
	Gk = m.G1
	ajH = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[79])))
	ajI = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[80])))
	ajJ = m.Env.PyDict_SetItem(m, b1, ajH, ajI)
	a = m.M
	if ajJ < Gj {
		hM = Gj
		goto A
	}
	Gl = 0
	Gm = m.G1
	ajK = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[106])))
	ajL = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[107])))
	ajM = m.Env.PyDict_SetItem(m, b1, ajK, ajL)
	a = m.M
	if ajM < Gl {
		hM = Gl
		goto A
	}
	Gn = 0
	Go = m.G1
	ajN = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[81])))
	ajO = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[80])))
	ajP = m.Env.PyDict_SetItem(m, b1, ajN, ajO)
	a = m.M
	if ajP < Gn {
		hM = Gn
		goto A
	}
	Gp = 0
	Gq = m.G1
	ajQ = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[82])))
	ajR = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[80])))
	ajS = m.Env.PyDict_SetItem(m, b1, ajQ, ajR)
	a = m.M
	if ajS < Gp {
		hM = Gp
		goto A
	}
	Gr = 0
	Gs = m.G1
	ajT = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[57])))
	ajU = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[83])))
	ajV = m.Env.PyDict_SetItem(m, b1, ajT, ajU)
	a = m.M
	if ajV < Gr {
		hM = Gr
		goto A
	}
	o5 = 0
	i8 = m.G1
	ajW = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[156])))
	ajX = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[47])))
	ajY = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[1])))
	ajZ = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[157])))
	cy = Fn869(m, i8+742480, o5, ajW, ajX, ajY, ajZ)
	a = m.M
	if cy == o5 {
		hM = o5
		goto A
	}
	aj0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	aj1 = m.Env.PyList_Append(m, cX, cy)
	a = m.M
	aj2 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(aj2)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(cy)+64)) = o6
	Gt = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < Gt {
		goto lM
	}
	*(*int32)(unsafe.Add(a, uint32(o6))) = Gt + 1
lM:
	*(*int32)(unsafe.Add(a, uint32(cy)+76)) = b1
	i9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < i9 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = i9 + 1
	if i9 == 1073741823 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = i9
	if i9 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bq:
	aj3 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	aj4 = m.G9
	aj5 = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(aj5)+uint32(_consts[87])))
	if aj3 != aj4 {
		goto lN
	}
	aj6 = m.Env.PyDict_SetItem(m, bb, Gu, cy)
	a = m.M
	Gv = aj6
lO:
	if 0 <= Gv {
		goto lP
	}
	ca = ba
	cb = 356
	cc = 0
	cd = bb
	ce = bA
	cf = cy
	cg = cX
	goto i
lN:
	aj7 = m.Env.PyObject_SetItem(m, bb, Gu, cy)
	a = m.M
	Gv = aj7
	goto lO
lP:
	Gw = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < Gw {
		goto gx
	}
	Gx = Gw + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = Gx
	if Gx != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
gx:
	aj8 = m.G1
	aj9 = *(*int32)(unsafe.Add(a, uint32(aj8)+uint32(_consts[154])))
	d2 = Fn866(m, bA, aj9, ba, bb)
	a = m.M
	if d2 == 0 {
		qm = ba
		qn = o3
		qo = 0
		qp = bb
		qq = bA
		qr = cX
		goto aY
	}
	aka = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d2)
	a = m.M
	Fn873(m, cX, d2)
	a = m.M
	Gy = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < Gy {
		goto gy
	}
	Gz = Gy + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = Gz
	if Gz != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
gy:
	GA = m.G1
	akb = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[1])))
	akc = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[154])))
	akd = m.Env.PyDict_SetItem(m, akb, akc, d2)
	a = m.M
	if !(0 <= akd) {
		kc = ba
		kd = o3
		ke = bb
		kf = bA
		kg = d2
		goto H
	}
	GB = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < GB {
		goto gz
	}
	GC = GB + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = GC
	if GC != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
gz:
	GD = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < GD {
		goto gA
	}
	GE = GD + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = GE
	if GE != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
gA:
	GF = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < GF {
		goto gB
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = GG
	if GG != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
gB:
	GH = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < GH {
		goto gC
	}
	GI = GH + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = GI
	if GI != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
gC:
	ake = m.G1
	akf = *(*int32)(unsafe.Add(a, uint32(ake)+uint32(_consts[105])))
	hk = Fn863(m, akf)
	a = m.M
	if hk == 0 {
		d = 1
		e = 371
		goto a
	}
	akg = m.G1
	akh = *(*int32)(unsafe.Add(a, uint32(akg)+uint32(_consts[152])))
	hl = Fn863(m, akh)
	a = m.M
	if hl == 0 {
		hm = 0
		Rh = hm
		Ri = hm
		Rj = hm
		Rk = hm
		Rl = hm
		Rm = hm
		goto eT
	}
	fD = Fn871(m, hk, hl)
	a = m.M
	if fD == 0 {
		ja = 0
		Rh = ja
		Ri = hl
		Rj = ja
		Rk = ja
		Rl = ja
		Rm = ja
		goto eT
	}
	GJ = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < GJ {
		goto gD
	}
	GK = GJ + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = GK
	if GK != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
gD:
	GL = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < GL {
		goto gE
	}
	GM = GL + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = GM
	if GM != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
gE:
	o7 = 0
	GN = 371
	aki = m.G1
	akj = *(*int32)(unsafe.Add(a, uint32(aki)+uint32(_consts[152])))
	hn = Fn863(m, akj)
	a = m.M
	if hn == o7 {
		RC = GN
		RD = fD
		RE = o7
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hn
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fD
	aG = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aG == 0 {
		hQ = GN
		hR = fD
		hS = hn
		hT = 0
		hU = o7
		goto x
	}
	GO = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < GO {
		goto gF
	}
	GP = GO + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = GP
	if GP != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
gF:
	GQ = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < GQ {
		goto gG
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = GR
	if GR != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
gG:
	GS = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < GS {
		goto lQ
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = GS + 1
lQ:
	bB = Fn867(m, aG)
	a = m.M
	if bB == 0 {
		ho = 0
		ac = aG
		ad = 371
		ae = ho
		af = aG
		ag = ho
		ah = ho
		ai = ho
		aj = ho
		ak = ho
		goto f
	}
	GT = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < GT {
		goto gH
	}
	GU = GT + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = GU
	if GU != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
gH:
	jb = 371
	cz = Fn868(m, bB)
	a = m.M
	if cz != 0 {
		goto lv
	}
	GV = aG
	GW = jb
	GX = bB
	GY = 0
	goto lu
lw:
	if bB == aG {
		goto lR
	}
	Hb = 0
	akl = m.G1
	akm = m.Env.PyDict_SetItemString(m, bO, akl+95045, aG)
	a = m.M
	if akm < Hb {
		Re = aG
		Rf = jb
		Rg = Hb
		goto eU
	}
lR:
	Hc = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < Hc {
		goto gI
	}
	Hd = Hc + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = Hd
	if Hd != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
gI:
	dr = m.Env.PyDict_New(m)
	a = m.M
	if dr != 0 {
		goto lS
	}
	Hn = 372
	Ho = 0
lT:
	nt = Hn
	nu = Ho
	nv = bB
	nw = cz
	nx = bO
	goto ad
lU:
	akF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fE)
	a = m.M
	Hp = 0
	Hq = m.G1
	akG = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[1])))
	akH = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[146])))
	akI = m.Env.PyDict_SetItem(m, akG, akH, fE)
	a = m.M
	if Hp <= akI {
		goto lV
	}
	lr = 0
	f = Hp
	g = jb
	h = lr
	c = bB
	i = cz
	j = lr
	k = lr
	l = bO
	n = lr
	o = fE
	goto b
lS:
	He = 0
	Hf = m.G1
	akn = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[97])))
	ako = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[98])))
	akp = m.Env.PyDict_SetItem(m, dr, akn, ako)
	a = m.M
	if akp < He {
		qk = He
		goto a8
	}
	Hg = 0
	Hh = m.G1
	akq = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[57])))
	akr = *(*int32)(unsafe.Add(a, uint32(Hh)+uint32(_consts[152])))
	aks = m.Env.PyDict_SetItem(m, dr, akq, akr)
	a = m.M
	if aks < Hg {
		qk = Hg
		goto a8
	}
	o8 = 0
	jc = m.G1
	akt = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[158])))
	aku = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[47])))
	akv = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[1])))
	akw = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[159])))
	ds = Fn869(m, jc+742496, o8, akt, aku, akv, akw)
	a = m.M
	if ds == o8 {
		qk = o8
		goto a8
	}
	akx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ds)+76)) = dr
	jd = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < jd {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = jd + 1
	if jd == 1073741823 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = jd
	if jd != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
br:
	aky = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	akz = m.G9
	akA = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(akA)+uint32(_consts[104])))
	if aky != akz {
		goto lW
	}
	akB = m.Env.PyDict_SetItem(m, bO, Hi, ds)
	a = m.M
	Hj = akB
lX:
	Hk = 0
	if Hk <= Hj {
		goto lY
	}
	lq = 0
	f = Hk
	g = 372
	h = lq
	c = bB
	i = cz
	j = lq
	k = lq
	l = bO
	n = lq
	o = ds
	goto b
lW:
	akC = m.Env.PyObject_SetItem(m, bO, Hi, ds)
	a = m.M
	Hj = akC
	goto lX
lY:
	Hl = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < Hl {
		goto gJ
	}
	Hm = Hl + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = Hm
	if Hm != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
gJ:
	akD = m.G1
	akE = *(*int32)(unsafe.Add(a, uint32(akD)+uint32(_consts[146])))
	fE = Fn866(m, cz, akE, bB, bO)
	a = m.M
	if fE != 0 {
		goto lU
	}
	Hn = jb
	Ho = 0
	goto lT
lV:
	Hr = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < Hr {
		goto gK
	}
	Hs = Hr + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = Hs
	if Hs != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
gK:
	Ht = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Ht {
		goto gL
	}
	Hu = Ht + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = Hu
	if Hu != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
gL:
	Hv = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < Hv {
		goto gM
	}
	Hw = Hv + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = Hw
	if Hw != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
gM:
	Hx = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < Hx {
		goto gN
	}
	Hy = Hx + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = Hy
	if Hy != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
gN:
	akJ = m.G1
	akK = *(*int32)(unsafe.Add(a, uint32(akJ)+uint32(_consts[113])))
	hp = Fn863(m, akK)
	a = m.M
	if hp == 0 {
		d = 1
		e = 382
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hp
	je = 0
	Hz = 382
	aH = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aH == je {
		Ra = je
		Rb = Hz
		Rc = hp
		goto eV
	}
	HA = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < HA {
		goto gO
	}
	HB = HA + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = HB
	if HB != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
gO:
	HC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < HC {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = HC + 1
lZ:
	bP = Fn867(m, aH)
	a = m.M
	if bP == 0 {
		hq = 0
		f = je
		g = Hz
		h = hq
		c = aH
		i = aH
		j = hq
		k = hq
		l = hq
		n = hq
		o = hq
		goto b
	}
	HD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < HD {
		goto gP
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = HE
	if HE != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
gP:
	cY = Fn868(m, bP)
	a = m.M
	if cY == 0 {
		dL = 382
		dM = aH
		dN = bP
		goto t
	}
	ls = 382
	o9 = m.G1
	HF = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[160])))
	akL = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[47])))
	akM = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[161])))
	dt = Fn865(m, cY, bP, HF, HF, akL, akM)
	a = m.M
	if dt == 0 {
		kc = je
		kd = ls
		ke = cY
		kf = aH
		kg = bP
		goto H
	}
	if bP == aH {
		goto l0
	}
	akN = m.G1
	akO = m.Env.PyDict_SetItemString(m, dt, akN+95045, aH)
	a = m.M
	if !(0 <= akO) {
		hQ = ls
		hR = cY
		hS = aH
		hT = bP
		hU = dt
		goto x
	}
l0:
	HG = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < HG {
		goto gQ
	}
	HH = HG + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = HH
	if HH != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
gQ:
	akP = m.G1
	akQ = *(*int32)(unsafe.Add(a, uint32(akP)+uint32(_consts[160])))
	fF = Fn866(m, cY, akQ, bP, dt)
	a = m.M
	if fF == 0 {
		qf = je
		qg = ls
		qh = cY
		qi = bP
		qj = dt
		goto a9
	}
	akR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
	a = m.M
	HI = 0
	HJ = m.G1
	akS = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[1])))
	akT = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[160])))
	akU = m.Env.PyDict_SetItem(m, akS, akT, fF)
	a = m.M
	if !(HI <= akU) {
		ca = HI
		cb = ls
		cc = 0
		cd = cY
		ce = fF
		cf = bP
		cg = dt
		goto i
	}
	HK = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < HK {
		goto gR
	}
	HL = HK + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = HL
	if HL != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
gR:
	HM = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < HM {
		goto gS
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = HN
	if HN != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
gS:
	HO = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < HO {
		goto gT
	}
	HP = HO + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = HP
	if HP != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
gT:
	HQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < HQ {
		goto gU
	}
	HR = HQ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = HR
	if HR != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
gU:
	akV = m.G1
	akW = *(*int32)(unsafe.Add(a, uint32(akV)+uint32(_consts[160])))
	hr = Fn863(m, akW)
	a = m.M
	if hr == 0 {
		d = 1
		e = 389
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hr
	aI = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aI == 0 {
		ge = 389
		gf = hr
		goto F
	}
	HS = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < HS {
		goto gV
	}
	HT = HS + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = HT
	if HT != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
gV:
	HU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < HU {
		goto l1
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = HU + 1
l1:
	lt = 389
	br = Fn867(m, aI)
	a = m.M
	if br == 0 {
		HV = 0
		nt = lt
		nu = HV
		nv = aI
		nw = HV
		nx = aI
		goto ad
	}
	HW = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < HW {
		goto gW
	}
	HX = HW + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = HX
	if HX != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
gW:
	HY = 0
	b2 = Fn868(m, br)
	a = m.M
	if b2 == 0 {
		qf = HY
		qg = lt
		qh = aI
		qi = 0
		qj = br
		goto a9
	}
	pa = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[162])))
	akX = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[47])))
	akY = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[163])))
	bC = Fn865(m, b2, br, HZ, HZ, akX, akY)
	a = m.M
	if bC == 0 {
		qf = HY
		qg = lt
		qh = aI
		qi = b2
		qj = br
		goto a9
	}
	if br == aI {
		goto l2
	}
	H0 = 0
	akZ = m.G1
	ak0 = m.Env.PyDict_SetItemString(m, bC, akZ+95045, aI)
	a = m.M
	if !(H0 <= ak0) {
		ca = H0
		cb = lt
		cc = 0
		cd = aI
		ce = bC
		cf = b2
		cg = br
		goto i
	}
l2:
	H1 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < H1 {
		goto gX
	}
	H2 = H1 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = H2
	if H2 != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
gX:
	H3 = 0
	du = m.Env.PyList_New(m, H3)
	a = m.M
	if du != 0 {
		goto l3
	}
	Ik = 389
	Il = 0
	Im = H3
l4:
	aS = Ik
	aT = 0
	aU = bC
	aV = Il
	aW = b2
	aX = Im
	aY = br
	goto g
l5:
	In = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < In {
		goto gY
	}
	Io = In + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = Io
	if Io != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
gY:
	Ip = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < Ip {
		goto gZ
	}
	Iq = Ip + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = Iq
	if Iq != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
gZ:
	Ir = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < Ir {
		goto g0
	}
	Is = Ir + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = Is
	if Is != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
g0:
	It = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < It {
		goto g1
	}
	Iu = It + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = Iu
	if Iu != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
g1:
	aly = m.G1
	alz = *(*int32)(unsafe.Add(a, uint32(aly)+uint32(_consts[105])))
	fG = Fn863(m, alz)
	a = m.M
	if fG != 0 {
		goto l6
	}
	d = 1
	e = 408
	goto a
l3:
	pb = 392
	b3 = m.Env.PyDict_New(m)
	a = m.M
	if b3 == 0 {
		Q7 = pb
		Q8 = 0
		goto eW
	}
	H4 = m.G1
	ak1 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[79])))
	ak2 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[80])))
	ak3 = m.Env.PyDict_SetItem(m, b3, ak1, ak2)
	a = m.M
	if ak3 < 0 {
		goto B
	}
	H5 = m.G1
	ak4 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[106])))
	ak5 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[107])))
	ak6 = m.Env.PyDict_SetItem(m, b3, ak4, ak5)
	a = m.M
	if ak6 < 0 {
		goto B
	}
	H6 = m.G1
	ak7 = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[81])))
	ak8 = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[80])))
	ak9 = m.Env.PyDict_SetItem(m, b3, ak7, ak8)
	a = m.M
	if ak9 < 0 {
		goto B
	}
	H7 = m.G1
	ala = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[82])))
	alb = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[80])))
	alc = m.Env.PyDict_SetItem(m, b3, ala, alb)
	a = m.M
	if alc < 0 {
		goto B
	}
	H8 = m.G1
	ald = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[57])))
	ale = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[83])))
	alf = m.Env.PyDict_SetItem(m, b3, ald, ale)
	a = m.M
	if alf < 0 {
		goto B
	}
	jf = m.G1
	H9 = 0
	alg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[164])))
	alh = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[47])))
	ali = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[1])))
	alj = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[165])))
	cA = Fn869(m, jf+742512, H9, alg, alh, ali, alj)
	a = m.M
	if cA == H9 {
		goto B
	}
	alk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	all = m.Env.PyList_Append(m, du, cA)
	a = m.M
	alm = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(alm)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(cA)+64)) = pc
	Ia = *(*int32)(unsafe.Add(a, uint32(pc)))
	if 1073741823 < Ia {
		goto l7
	}
	*(*int32)(unsafe.Add(a, uint32(pc))) = Ia + 1
l7:
	*(*int32)(unsafe.Add(a, uint32(cA)+76)) = b3
	jg = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < jg {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = jg + 1
	if jg == 1073741823 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = jg
	if jg != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
bs:
	aln = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	alo = m.G9
	alp = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(alp)+uint32(_consts[87])))
	if aln != alo {
		goto l8
	}
	alq = m.Env.PyDict_SetItem(m, bC, Ib, cA)
	a = m.M
	Ic = alq
l9:
	Id = 0
	if Id <= Ic {
		goto ma
	}
	pd = 0
	f = Id
	g = pb
	h = pd
	c = du
	i = bC
	j = pd
	k = pd
	l = b2
	n = cA
	o = br
	goto b
l8:
	alr = m.Env.PyObject_SetItem(m, bC, Ib, cA)
	a = m.M
	Ic = alr
	goto l9
ma:
	Ie = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < Ie {
		goto g2
	}
	If = Ie + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = If
	if If != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
g2:
	als = m.G1
	alt = *(*int32)(unsafe.Add(a, uint32(als)+uint32(_consts[162])))
	d3 = Fn866(m, b2, alt, br, bC)
	a = m.M
	if d3 == 0 {
		Q7 = 389
		Q8 = 0
		goto eW
	}
	alu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d3)
	a = m.M
	Fn873(m, du, d3)
	a = m.M
	Ig = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < Ig {
		goto g3
	}
	Ih = Ig + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = Ih
	if Ih != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
g3:
	Ii = 0
	Ij = m.G1
	alv = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[1])))
	alw = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[162])))
	alx = m.Env.PyDict_SetItem(m, alv, alw, d3)
	a = m.M
	if Ii <= alx {
		goto l5
	}
	Ik = 389
	Il = Ii
	Im = d3
	goto l4
l6:
	alA = m.G1
	alB = *(*int32)(unsafe.Add(a, uint32(alA)+uint32(_consts[160])))
	hs = Fn863(m, alB)
	a = m.M
	if hs == 0 {
		jh = 0
		aS = 408
		aT = jh
		aU = jh
		aV = jh
		aW = jh
		aX = jh
		aY = fG
		goto g
	}
	fH = Fn871(m, fG, hs)
	a = m.M
	if fH == 0 {
		lu = 0
		aS = 408
		aT = lu
		aU = lu
		aV = lu
		aW = hs
		aX = lu
		aY = fG
		goto g
	}
	Iv = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < Iv {
		goto g4
	}
	Iw = Iv + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = Iw
	if Iw != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
g4:
	Ix = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < Ix {
		goto g5
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = Iy
	if Iy != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
g5:
	alC = m.G1
	alD = *(*int32)(unsafe.Add(a, uint32(alC)+uint32(_consts[160])))
	ht = Fn863(m, alD)
	a = m.M
	if ht == 0 {
		dL = 409
		dM = fH
		dN = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ht
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fH
	bc = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bc == 0 {
		dL = 407
		dM = fH
		dN = ht
		goto t
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < Iz {
		goto g6
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = IA
	if IA != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
g6:
	IB = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < IB {
		goto g7
	}
	IC = IB + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = IC
	if IC != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
g7:
	ID = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ID {
		goto mb
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = ID + 1
mb:
	pe = 407
	bQ = Fn867(m, bc)
	a = m.M
	if bQ == 0 {
		lv = 0
		aS = pe
		aT = lv
		aU = lv
		aV = lv
		aW = bc
		aX = lv
		aY = bc
		goto g
	}
	IE = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < IE {
		goto g8
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = IF
	if IF != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
g8:
	cZ = Fn868(m, bQ)
	a = m.M
	if cZ == 0 {
		lw = 0
		aS = pe
		aT = lw
		aU = bQ
		aV = lw
		aW = lw
		aX = lw
		aY = bc
		goto g
	}
	IG = m.G1
	IH = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[166])))
	alE = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[47])))
	bR = Fn865(m, cZ, bQ, IH, IH, alE, 0)
	a = m.M
	if bR != 0 {
		goto mc
	}
	II = 0
md:
	IJ = 0
	aS = pe
	aT = IJ
	aU = bQ
	aV = IJ
	aW = cZ
	aX = II
	aY = bc
	goto g
g9:
	IK = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < IK {
		goto ha
	}
	IL = IK + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = IL
	if IL != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ha:
	dv = m.Env.PyDict_New(m)
	a = m.M
	if dv != 0 {
		goto me
	}
	Q5 = 411
	Q6 = 0
	goto eX
mc:
	if bQ == bc {
		goto g9
	}
	alF = m.G1
	alG = m.Env.PyDict_SetItemString(m, bR, alF+95045, bc)
	a = m.M
	if 0 <= alG {
		goto g9
	}
	II = bR
	goto md
me:
	IM = m.G1
	alH = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[97])))
	alI = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[98])))
	alJ = m.Env.PyDict_SetItem(m, dv, alH, alI)
	a = m.M
	if alJ < 0 {
		goto ba
	}
	IN = m.G1
	alK = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[57])))
	alL = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[160])))
	alM = m.Env.PyDict_SetItem(m, dv, alK, alL)
	a = m.M
	if alM < 0 {
		goto ba
	}
	ji = m.G1
	IO = 0
	alN = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[167])))
	alO = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[47])))
	alP = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[1])))
	alQ = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[168])))
	dw = Fn869(m, ji+742528, IO, alN, alO, alP, alQ)
	a = m.M
	if dw == IO {
		goto ba
	}
	alR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw)+76)) = dv
	jj = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < jj {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = jj + 1
	if jj == 1073741823 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = jj
	if jj != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
bt:
	alS = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	alT = m.G9
	alU = m.G1
	IP = *(*int32)(unsafe.Add(a, uint32(alU)+uint32(_consts[104])))
	if alS != alT {
		goto mf
	}
	alV = m.Env.PyDict_SetItem(m, bR, IP, dw)
	a = m.M
	IQ = alV
mg:
	IR = 0
	if IR <= IQ {
		goto mh
	}
	Q1 = 411
	Q2 = IR
	Q3 = dw
	goto eY
mf:
	alW = m.Env.PyObject_SetItem(m, bR, IP, dw)
	a = m.M
	IQ = alW
	goto mg
mh:
	IS = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < IS {
		goto hb
	}
	IT = IS + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = IT
	if IT != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
hb:
	alX = m.G1
	alY = *(*int32)(unsafe.Add(a, uint32(alX)+uint32(_consts[166])))
	fI = Fn866(m, cZ, alY, bQ, bR)
	a = m.M
	if fI == 0 {
		Q5 = 407
		Q6 = 0
		goto eX
	}
	alZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fI)
	a = m.M
	IU = 0
	IV = m.G1
	al0 = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[1])))
	al1 = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[166])))
	al2 = m.Env.PyDict_SetItem(m, al0, al1, fI)
	a = m.M
	if !(IU <= al2) {
		Q1 = 407
		Q2 = IU
		Q3 = fI
		goto eY
	}
	IW = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < IW {
		goto hc
	}
	IX = IW + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = IX
	if IX != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
hc:
	IY = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < IY {
		goto hd
	}
	IZ = IY + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = IZ
	if IZ != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
hd:
	I0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < I0 {
		goto he
	}
	I1 = I0 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = I1
	if I1 != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
he:
	I2 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < I2 {
		goto hf
	}
	I3 = I2 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = I3
	if I3 != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
hf:
	al3 = m.G1
	al4 = *(*int32)(unsafe.Add(a, uint32(al3)+uint32(_consts[111])))
	hu = Fn863(m, al4)
	a = m.M
	if hu == 0 {
		d = 1
		e = 421
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hu
	I4 = 421
	aJ = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aJ == 0 {
		dL = I4
		dM = hu
		dN = 0
		goto t
	}
	I5 = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < I5 {
		goto hg
	}
	I6 = I5 + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = I6
	if I6 != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
hg:
	I7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < I7 {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I7 + 1
mi:
	S = Fn867(m, aJ)
	a = m.M
	if S == 0 {
		dL = I4
		dM = aJ
		dN = aJ
		goto t
	}
	I8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < I8 {
		goto hh
	}
	I9 = I8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I9
	if I9 != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
hh:
	bd = Fn868(m, S)
	a = m.M
	if bd == 0 {
		my = 421
		mz = 0
		mA = aJ
		mB = S
		goto am
	}
	pf = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[169])))
	al5 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[47])))
	al6 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[170])))
	G = Fn865(m, bd, S, Ja, Ja, al5, al6)
	a = m.M
	if G == 0 {
		my = 421
		mz = bd
		mA = aJ
		mB = S
		goto am
	}
	if S == aJ {
		goto mj
	}
	Jb = 0
	al7 = m.G1
	al8 = m.Env.PyDict_SetItemString(m, G, al7+95045, aJ)
	a = m.M
	if !(Jb <= al8) {
		QY = 421
		QZ = Jb
		Q0 = aJ
		goto eZ
	}
mj:
	Jc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < Jc {
		goto hi
	}
	Jd = Jc + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Jd
	if Jd != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
hi:
	pg = 0
	jk = 427
	al9 = m.G1
	ama = *(*int32)(unsafe.Add(a, uint32(al9)+uint32(_consts[14])))
	fJ = Fn863(m, ama)
	a = m.M
	if fJ == pg {
		QW = jk
		QX = pg
		goto e0
	}
	b4 = m.Env.PyDict_New(m)
	a = m.M
	if b4 == 0 {
		ej = fJ
		ek = jk
		el = G
		em = bd
		en = 0
		eo = S
		ep = pg
		goto r
	}
	Je = 0
	Jf = m.G1
	amb = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[79])))
	amc = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[80])))
	amd = m.Env.PyDict_SetItem(m, b4, amb, amc)
	a = m.M
	if amd < Je {
		hL = Je
		goto C
	}
	Jg = 0
	Jh = m.G1
	ame = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[81])))
	amf = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[80])))
	amg = m.Env.PyDict_SetItem(m, b4, ame, amf)
	a = m.M
	if amg < Jg {
		hL = Jg
		goto C
	}
	Ji = 0
	Jj = m.G1
	amh = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[82])))
	ami = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[80])))
	amj = m.Env.PyDict_SetItem(m, b4, amh, ami)
	a = m.M
	if amj < Ji {
		hL = Ji
		goto C
	}
	Jk = 0
	Jl = m.G1
	amk = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[60])))
	aml = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[61])))
	amm = m.Env.PyDict_SetItem(m, b4, amk, aml)
	a = m.M
	if amm < Jk {
		hL = Jk
		goto C
	}
	Jm = 0
	Jn = m.G1
	amn = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[57])))
	amo = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[83])))
	amp = m.Env.PyDict_SetItem(m, b4, amn, amo)
	a = m.M
	if amp < Jm {
		hL = Jm
		goto C
	}
	ph = 0
	jl = m.G1
	amq = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[171])))
	amr = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[47])))
	ams = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[1])))
	amt = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[172])))
	d4 = Fn869(m, jl+742544, ph, amq, amr, ams, amt)
	a = m.M
	if d4 == ph {
		hL = ph
		goto C
	}
	amu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d4)
	a = m.M
	amv = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(amv)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(d4)+64)) = pi
	Jo = *(*int32)(unsafe.Add(a, uint32(pi)))
	if 1073741823 < Jo {
		goto mk
	}
	*(*int32)(unsafe.Add(a, uint32(pi))) = Jo + 1
mk:
	*(*int32)(unsafe.Add(a, uint32(d4)+76)) = b4
	jm = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < jm {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = jm + 1
	if jm == 1073741823 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = jm
	if jm != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bu:
	Jp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Jp
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d4
	fK = Fn864(m, fJ, b+52, -2147483647, Jp)
	a = m.M
	Jq = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Jq {
		goto hj
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Jr
	if Jr != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
hj:
	Js = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < Js {
		goto hk
	}
	Jt = Js + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = Jt
	if Jt != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
hk:
	if fK == 0 {
		qd = jk
		goto bb
	}
	amw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	amx = m.G9
	amy = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(amy)+uint32(_consts[87])))
	if amw != amx {
		goto ml
	}
	amz = m.Env.PyDict_SetItem(m, G, Ju, fK)
	a = m.M
	Jv = amz
mm:
	Jw = 0
	if Jw <= Jv {
		goto mn
	}
	mf = Jw
	mg = jk
	mh = G
	mi = bd
	mj = fK
	mk = S
	goto ar
ml:
	amA = m.Env.PyObject_SetItem(m, G, Ju, fK)
	a = m.M
	Jv = amA
	goto mm
mn:
	Jx = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < Jx {
		goto hl
	}
	Jy = Jx + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = Jy
	if Jy != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
hl:
	pj = 0
	jn = 437
	amB = m.G1
	amC = *(*int32)(unsafe.Add(a, uint32(amB)+uint32(_consts[14])))
	fL = Fn863(m, amC)
	a = m.M
	if fL == pj {
		QW = jn
		QX = pj
		goto e0
	}
	cB = m.Env.PyDict_New(m)
	a = m.M
	if cB == 0 {
		lx = 0
		f = lx
		g = jn
		h = lx
		c = G
		i = bd
		j = lx
		k = fL
		l = lx
		n = S
		o = pj
		goto b
	}
	Jz = 0
	JA = m.G1
	amD = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[119])))
	amE = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[73])))
	amF = m.Env.PyDict_SetItem(m, cB, amD, amE)
	a = m.M
	if amF < Jz {
		jU = Jz
		goto R
	}
	JB = 0
	JC = m.G1
	amG = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[48])))
	amH = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[39])))
	amI = m.Env.PyDict_SetItem(m, cB, amG, amH)
	a = m.M
	if amI < JB {
		jU = JB
		goto R
	}
	JD = 0
	JE = m.G1
	amJ = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[120])))
	amK = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[121])))
	amL = m.Env.PyDict_SetItem(m, cB, amJ, amK)
	a = m.M
	if amL < JD {
		jU = JD
		goto R
	}
	JF = 0
	JG = m.G1
	amM = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[57])))
	amN = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[83])))
	amO = m.Env.PyDict_SetItem(m, cB, amM, amN)
	a = m.M
	if amO < JF {
		jU = JF
		goto R
	}
	pk = 0
	jo = m.G1
	amP = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[174])))
	amQ = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[47])))
	amR = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[1])))
	amS = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[175])))
	d5 = Fn869(m, jo+742560, pk, amP, amQ, amR, amS)
	a = m.M
	if d5 == pk {
		jU = pk
		goto R
	}
	amT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d5)
	a = m.M
	amU = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(amU)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(d5)+64)) = pl
	JH = *(*int32)(unsafe.Add(a, uint32(pl)))
	if 1073741823 < JH {
		goto mo
	}
	*(*int32)(unsafe.Add(a, uint32(pl))) = JH + 1
mo:
	*(*int32)(unsafe.Add(a, uint32(d5)+76)) = cB
	jp = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jp {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = jp + 1
	if jp == 1073741823 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = jp
	if jp != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
bv:
	JI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JI
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	fM = Fn864(m, fL, b+52, -2147483647, JI)
	a = m.M
	JJ = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < JJ {
		goto hm
	}
	JK = JJ + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = JK
	if JK != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
hm:
	JL = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < JL {
		goto hn
	}
	JM = JL + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = JM
	if JM != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
hn:
	if fM == 0 {
		qd = jn
		goto bb
	}
	amV = *(*int32)(unsafe.Add(a, uint32(G)+4))
	amW = m.G9
	amX = m.G1
	JN = *(*int32)(unsafe.Add(a, uint32(amX)+uint32(_consts[176])))
	if amV != amW {
		goto mp
	}
	amY = m.Env.PyDict_SetItem(m, G, JN, fM)
	a = m.M
	JO = amY
mq:
	JP = 0
	if JP <= JO {
		goto mr
	}
	mf = JP
	mg = jn
	mh = G
	mi = bd
	mj = fM
	mk = S
	goto ar
mp:
	amZ = m.Env.PyObject_SetItem(m, G, JN, fM)
	a = m.M
	JO = amZ
	goto mq
mr:
	JQ = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < JQ {
		goto ho
	}
	JR = JQ + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = JR
	if JR != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
ho:
	JS = 421
	am0 = m.G1
	am1 = *(*int32)(unsafe.Add(a, uint32(am0)+uint32(_consts[169])))
	fN = Fn866(m, bd, am1, S, G)
	a = m.M
	if fN == 0 {
		qd = JS
		goto bb
	}
	am2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fN)
	a = m.M
	JT = 0
	JU = m.G1
	am3 = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[1])))
	am4 = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[169])))
	am5 = m.Env.PyDict_SetItem(m, am3, am4, fN)
	a = m.M
	if !(JT <= am5) {
		mf = JT
		mg = JS
		mh = G
		mi = bd
		mj = fN
		mk = S
		goto ar
	}
	JV = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < JV {
		goto hp
	}
	JW = JV + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = JW
	if JW != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
hp:
	JX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < JX {
		goto hq
	}
	JY = JX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = JY
	if JY != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
hq:
	JZ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < JZ {
		goto hr
	}
	J0 = JZ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = J0
	if J0 != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
hr:
	J1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < J1 {
		goto hs
	}
	J2 = J1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = J2
	if J2 != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
hs:
	am6 = m.G1
	am7 = *(*int32)(unsafe.Add(a, uint32(am6)+uint32(_consts[169])))
	hv = Fn863(m, am7)
	a = m.M
	if hv == 0 {
		d = 1
		e = 460
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hv
	aK = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aK == 0 {
		ly = 0
		c4 = 460
		c5 = ly
		c6 = ly
		c7 = ly
		c8 = ly
		c9 = hv
		goto m
	}
	J3 = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < J3 {
		goto ht
	}
	J4 = J3 + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = J4
	if J4 != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
ht:
	J5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < J5 {
		goto ms
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = J5 + 1
ms:
	O = Fn867(m, aK)
	a = m.M
	if O == 0 {
		pm = 0
		c4 = 460
		c5 = pm
		c6 = aK
		c7 = pm
		c8 = pm
		c9 = aK
		goto m
	}
	J6 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < J6 {
		goto hu
	}
	J7 = J6 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = J7
	if J7 != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
hu:
	J8 = 0
	aL = Fn868(m, O)
	a = m.M
	if aL == 0 {
		hQ = 460
		hR = O
		hS = aK
		hT = 0
		hU = J8
		goto x
	}
	pn = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[177])))
	am8 = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[47])))
	am9 = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[178])))
	D = Fn865(m, aL, O, J9, J9, am8, am9)
	a = m.M
	if D == 0 {
		f7 = 460
		f8 = O
		f9 = aK
		ga = 0
		gb = aL
		gc = J8
		goto u
	}
	if O == aK {
		goto mt
	}
	Ka = 0
	ana = m.G1
	anb = m.Env.PyDict_SetItemString(m, D, ana+95045, aK)
	a = m.M
	if !(Ka <= anb) {
		f7 = 460
		f8 = O
		f9 = aK
		ga = D
		gb = aL
		gc = Ka
		goto u
	}
mt:
	Kb = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Kb {
		goto hv
	}
	Kc = Kb + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = Kc
	if Kc != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
hv:
	po = 0
	bD = m.Env.PyList_New(m, po)
	a = m.M
	if bD == 0 {
		f7 = 460
		f8 = O
		f9 = 0
		ga = D
		gb = aL
		gc = po
		goto u
	}
	pp = 463
	b5 = m.Env.PyDict_New(m)
	a = m.M
	if b5 == 0 {
		f7 = pp
		f8 = O
		f9 = bD
		ga = D
		gb = aL
		gc = po
		goto u
	}
	Kd = 0
	Ke = m.G1
	anc = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[79])))
	and = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[80])))
	ane = m.Env.PyDict_SetItem(m, b5, anc, and)
	a = m.M
	if ane < Kd {
		hK = Kd
		goto D
	}
	Kf = 0
	Kg = m.G1
	anf = *(*int32)(unsafe.Add(a, uint32(Kg)+uint32(_consts[81])))
	ang = *(*int32)(unsafe.Add(a, uint32(Kg)+uint32(_consts[80])))
	anh = m.Env.PyDict_SetItem(m, b5, anf, ang)
	a = m.M
	if anh < Kf {
		hK = Kf
		goto D
	}
	Kh = 0
	Ki = m.G1
	ani = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[82])))
	anj = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[80])))
	ank = m.Env.PyDict_SetItem(m, b5, ani, anj)
	a = m.M
	if ank < Kh {
		hK = Kh
		goto D
	}
	Kj = 0
	Kk = m.G1
	anl = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[60])))
	anm = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[61])))
	ann = m.Env.PyDict_SetItem(m, b5, anl, anm)
	a = m.M
	if ann < Kj {
		hK = Kj
		goto D
	}
	Kl = 0
	Km = m.G1
	ano = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[57])))
	anp = *(*int32)(unsafe.Add(a, uint32(Km)+uint32(_consts[83])))
	anq = m.Env.PyDict_SetItem(m, b5, ano, anp)
	a = m.M
	if anq < Kl {
		hK = Kl
		goto D
	}
	pq = 0
	jq = m.G1
	anr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[179])))
	ans = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[47])))
	ant = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[1])))
	anu = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[180])))
	cC = Fn869(m, jq+742576, pq, anr, ans, ant, anu)
	a = m.M
	if cC == pq {
		hK = pq
		goto D
	}
	anv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	anw = m.Env.PyList_Append(m, bD, cC)
	a = m.M
	anx = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(anx)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(cC)+64)) = pr
	Kn = *(*int32)(unsafe.Add(a, uint32(pr)))
	if 1073741823 < Kn {
		goto mu
	}
	*(*int32)(unsafe.Add(a, uint32(pr))) = Kn + 1
mu:
	*(*int32)(unsafe.Add(a, uint32(cC)+76)) = b5
	jr = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < jr {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = jr + 1
	if jr == 1073741823 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = jr
	if jr != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
bw:
	anz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	anA = m.G9
	anB = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(anB)+uint32(_consts[87])))
	if anz != anA {
		goto mv
	}
	anC = m.Env.PyDict_SetItem(m, D, Ko, cC)
	a = m.M
	Kp = anC
mw:
	Kq = 0
	if Kq <= Kp {
		goto mx
	}
	eE = Kq
	eF = pp
	eG = 0
	eH = O
	eI = bD
	eJ = cC
	eK = D
	eL = aL
	goto o
mv:
	anD = m.Env.PyObject_SetItem(m, D, Ko, cC)
	a = m.M
	Kp = anD
	goto mw
mx:
	Kr = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < Kr {
		goto hw
	}
	Ks = Kr + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = Ks
	if Ks != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
hw:
	lz = 477
	b6 = m.Env.PyDict_New(m)
	a = m.M
	if b6 == 0 {
		QT = lz
		QU = 0
		goto e1
	}
	Kt = 0
	Ku = m.G1
	anE = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[119])))
	anF = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[73])))
	anG = m.Env.PyDict_SetItem(m, b6, anE, anF)
	a = m.M
	if !(Kt <= anG) {
		dD = lz
		dE = 0
		dF = O
		dG = bD
		dH = b6
		dI = D
		dJ = aL
		dK = Kt
		goto k
	}
	Kv = 0
	Kw = m.G1
	anH = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[48])))
	anI = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[39])))
	anJ = m.Env.PyDict_SetItem(m, b6, anH, anI)
	a = m.M
	if anJ < Kv {
		l5 = Kv
		goto as
	}
	Kx = 0
	Ky = m.G1
	anK = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[120])))
	anL = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[121])))
	anM = m.Env.PyDict_SetItem(m, b6, anK, anL)
	a = m.M
	if anM < Kx {
		l5 = Kx
		goto as
	}
	Kz = 0
	KA = m.G1
	anN = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[57])))
	anO = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[83])))
	anP = m.Env.PyDict_SetItem(m, b6, anN, anO)
	a = m.M
	if anP < Kz {
		l5 = Kz
		goto as
	}
	ps = 0
	js = m.G1
	anQ = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[181])))
	anR = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[47])))
	anS = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[1])))
	anT = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[182])))
	cD = Fn869(m, js+742592, ps, anQ, anR, anS, anT)
	a = m.M
	if cD == ps {
		l5 = ps
		goto as
	}
	anU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
	a = m.M
	anV = m.Env.PyList_Append(m, bD, cD)
	a = m.M
	anW = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(anW)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(cD)+64)) = pt
	KB = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < KB {
		goto my
	}
	*(*int32)(unsafe.Add(a, uint32(pt))) = KB + 1
my:
	*(*int32)(unsafe.Add(a, uint32(cD)+76)) = b6
	jt = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < jt {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = jt + 1
	if jt == 1073741823 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = jt
	if jt != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
bx:
	anX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	anY = m.G9
	anZ = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(anZ)+uint32(_consts[176])))
	if anX != anY {
		goto mz
	}
	an0 = m.Env.PyDict_SetItem(m, D, KC, cD)
	a = m.M
	KD = an0
mA:
	KE = 0
	if KE <= KD {
		goto mB
	}
	pu = 0
	f = KE
	g = lz
	h = pu
	c = O
	i = bD
	j = pu
	k = cD
	l = D
	n = aL
	o = pu
	goto b
mz:
	an1 = m.Env.PyObject_SetItem(m, D, KC, cD)
	a = m.M
	KD = an1
	goto mA
mB:
	KF = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < KF {
		goto hx
	}
	KG = KF + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = KG
	if KG != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
hx:
	an2 = m.G1
	an3 = *(*int32)(unsafe.Add(a, uint32(an2)+uint32(_consts[177])))
	d6 = Fn866(m, aL, an3, O, D)
	a = m.M
	if d6 == 0 {
		QT = 460
		QU = 0
		goto e1
	}
	an4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d6)
	a = m.M
	Fn873(m, bD, d6)
	a = m.M
	KH = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < KH {
		goto hy
	}
	KI = KH + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = KI
	if KI != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
hy:
	KJ = 0
	KK = m.G1
	an5 = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[1])))
	an6 = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[177])))
	an7 = m.Env.PyDict_SetItem(m, an5, an6, d6)
	a = m.M
	if !(KJ <= an7) {
		lA = 0
		f = KJ
		g = 460
		h = lA
		c = O
		i = lA
		j = lA
		k = d6
		l = D
		n = aL
		o = lA
		goto b
	}
	KL = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < KL {
		goto hz
	}
	KM = KL + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = KM
	if KM != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
hz:
	KN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < KN {
		goto hA
	}
	KO = KN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = KO
	if KO != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
hA:
	KP = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < KP {
		goto hB
	}
	KQ = KP + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = KQ
	if KQ != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
hB:
	KR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < KR {
		goto hC
	}
	KS = KR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = KS
	if KS != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
hC:
	an8 = m.G1
	an9 = *(*int32)(unsafe.Add(a, uint32(an8)+uint32(_consts[93])))
	fO = Fn863(m, an9)
	a = m.M
	if fO == 0 {
		d = 1
		e = 486
		goto a
	}
	pv = 0
	KT = 486
	aoa = m.G1
	aob = *(*int32)(unsafe.Add(a, uint32(aoa)+uint32(_consts[169])))
	hw = Fn863(m, aob)
	a = m.M
	if hw == pv {
		Ra = pv
		Rb = KT
		Rc = fO
		goto eV
	}
	fP = Fn871(m, fO, hw)
	a = m.M
	if fP == 0 {
		lB = 0
		eE = pv
		eF = KT
		eG = lB
		eH = fO
		eI = lB
		eJ = lB
		eK = lB
		eL = hw
		goto o
	}
	KU = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < KU {
		goto hD
	}
	KV = KU + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = KV
	if KV != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
hD:
	KW = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < KW {
		goto hE
	}
	KX = KW + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = KX
	if KX != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
hE:
	aoc = m.G1
	aod = *(*int32)(unsafe.Add(a, uint32(aoc)+uint32(_consts[169])))
	hx = Fn863(m, aod)
	a = m.M
	if hx == 0 {
		ge = 486
		gf = fP
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fP
	aM = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aM == 0 {
		pw = 0
		c4 = 486
		c5 = pw
		c6 = pw
		c7 = pw
		c8 = fP
		c9 = hx
		goto m
	}
	KY = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < KY {
		goto hF
	}
	KZ = KY + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = KZ
	if KZ != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
hF:
	K0 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < K0 {
		goto hG
	}
	K1 = K0 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = K1
	if K1 != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
hG:
	K2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < K2 {
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = K2 + 1
mC:
	lC = 486
	E = Fn867(m, aM)
	a = m.M
	if E == 0 {
		ju = 0
		dD = lC
		dE = ju
		dF = aM
		dG = ju
		dH = ju
		dI = ju
		dJ = aM
		dK = ju
		goto k
	}
	K3 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < K3 {
		goto hH
	}
	K4 = K3 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = K4
	if K4 != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
hH:
	T = Fn868(m, E)
	a = m.M
	if T == 0 {
		K5 = 0
		nt = lC
		nu = K5
		nv = aM
		nw = K5
		nx = E
		goto ad
	}
	K6 = 0
	K7 = m.G1
	K8 = *(*int32)(unsafe.Add(a, uint32(K7)+uint32(_consts[183])))
	aoe = *(*int32)(unsafe.Add(a, uint32(K7)+uint32(_consts[47])))
	r = Fn865(m, T, E, K8, K8, aoe, K6)
	a = m.M
	if r == 0 {
		px = 0
		eE = K6
		eF = lC
		eG = px
		eH = aM
		eI = px
		eJ = px
		eK = E
		eL = T
		goto o
	}
	if E == aM {
		goto mD
	}
	K9 = 0
	aof = m.G1
	aog = m.Env.PyDict_SetItemString(m, r, aof+95045, aM)
	a = m.M
	if !(K9 <= aog) {
		lY = K9
		lZ = lC
		l1 = aM
		l2 = r
		l3 = E
		l4 = T
		goto at
	}
mD:
	La = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < La {
		goto hI
	}
	Lb = La + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = Lb
	if Lb != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
hI:
	Lc = 0
	bs = m.Env.PyList_New(m, Lc)
	a = m.M
	if bs == 0 {
		Pl = 486
		Pm = Lc
		Pn = 0
		Po = r
		Pp = E
		Pq = T
		goto fe
	}
	lD = 487
	c0 = m.Env.PyDict_New(m)
	a = m.M
	if c0 == 0 {
		QS = lD
		goto e2
	}
	Ld = 0
	aoh = m.G1
	aoi = *(*int32)(unsafe.Add(a, uint32(aoh)+uint32(_consts[94])))
	aoj = m.G5
	aok = m.Env.PyDict_SetItem(m, c0, aoi, aoj)
	a = m.M
	if aok < Ld {
		goto e4
	}
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		goto e4
	}
	Le = 0
	Lf = m.G1
	aol = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[79])))
	aom = *(*int32)(unsafe.Add(a, uint32(Lf)+uint32(_consts[80])))
	aon = m.Env.PyDict_SetItem(m, bE, aol, aom)
	a = m.M
	if aon < Le {
		fZ = Le
		goto w
	}
	Lg = 0
	Lh = m.G1
	aoo = *(*int32)(unsafe.Add(a, uint32(Lh)+uint32(_consts[81])))
	aop = *(*int32)(unsafe.Add(a, uint32(Lh)+uint32(_consts[80])))
	aoq = m.Env.PyDict_SetItem(m, bE, aoo, aop)
	a = m.M
	if aoq < Lg {
		fZ = Lg
		goto w
	}
	Li = 0
	Lj = m.G1
	aor = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[82])))
	aos = *(*int32)(unsafe.Add(a, uint32(Lj)+uint32(_consts[80])))
	aot = m.Env.PyDict_SetItem(m, bE, aor, aos)
	a = m.M
	if aot < Li {
		fZ = Li
		goto w
	}
	Lk = 0
	Ll = m.G1
	aou = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[60])))
	aov = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[61])))
	aow = m.Env.PyDict_SetItem(m, bE, aou, aov)
	a = m.M
	if aow < Lk {
		fZ = Lk
		goto w
	}
	Lm = 0
	Ln = m.G1
	aox = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[94])))
	aoy = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[56])))
	aoz = m.Env.PyDict_SetItem(m, bE, aox, aoy)
	a = m.M
	if aoz < Lm {
		fZ = Lm
		goto w
	}
	Lo = 0
	Lp = m.G1
	aoA = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[57])))
	aoB = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[83])))
	aoC = m.Env.PyDict_SetItem(m, bE, aoA, aoB)
	a = m.M
	if aoC < Lo {
		fZ = Lo
		goto w
	}
	py = 0
	jv = m.G1
	aoD = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[184])))
	aoE = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[47])))
	aoF = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	aoG = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[185])))
	b7 = Fn869(m, jv+742608, py, aoD, aoE, aoF, aoG)
	a = m.M
	if b7 == py {
		fZ = py
		goto w
	}
	aoH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	aoI = m.Env.PyList_Append(m, bs, b7)
	a = m.M
	aoJ = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(aoJ)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b7)+64)) = pz
	Lq = *(*int32)(unsafe.Add(a, uint32(pz)))
	if 1073741823 < Lq {
		goto mE
	}
	*(*int32)(unsafe.Add(a, uint32(pz))) = Lq + 1
mE:
	*(*int32)(unsafe.Add(a, uint32(b7)+68)) = c0
	Lr = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < Lr {
		goto mF
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = Lr + 1
mF:
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = bE
	Ls = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Ls {
		goto mG
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = Ls + 1
mG:
	Lt = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < Lt {
		goto hJ
	}
	Lu = Lt + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = Lu
	if Lu != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
hJ:
	Lv = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Lv {
		goto hK
	}
	Lw = Lv + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = Lw
	if Lw != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
hK:
	aoK = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aoL = m.G9
	aoM = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(aoM)+uint32(_consts[87])))
	if aoK != aoL {
		goto mH
	}
	aoN = m.Env.PyDict_SetItem(m, r, Lx, b7)
	a = m.M
	Ly = aoN
mI:
	if 0 <= Ly {
		goto mJ
	}
	lE = 0
	f = b7
	g = lD
	h = lE
	c = bs
	i = lE
	j = lE
	k = r
	l = E
	n = T
	o = lE
	goto b
mH:
	aoO = m.Env.PyObject_SetItem(m, r, Lx, b7)
	a = m.M
	Ly = aoO
	goto mI
mJ:
	Lz = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Lz {
		goto hL
	}
	LA = Lz + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = LA
	if LA != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
hL:
	pA = 499
	cE = m.Env.PyDict_New(m)
	a = m.M
	if cE == 0 {
		QS = pA
		goto e2
	}
	LB = m.G1
	aoP = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[119])))
	aoQ = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[73])))
	aoR = m.Env.PyDict_SetItem(m, cE, aoP, aoQ)
	a = m.M
	if aoR < 0 {
		goto S
	}
	LC = m.G1
	aoS = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[48])))
	aoT = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[39])))
	aoU = m.Env.PyDict_SetItem(m, cE, aoS, aoT)
	a = m.M
	if aoU < 0 {
		goto S
	}
	LD = m.G1
	aoV = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[120])))
	aoW = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[121])))
	aoX = m.Env.PyDict_SetItem(m, cE, aoV, aoW)
	a = m.M
	if aoX < 0 {
		goto S
	}
	LE = m.G1
	aoY = *(*int32)(unsafe.Add(a, uint32(LE)+uint32(_consts[57])))
	aoZ = *(*int32)(unsafe.Add(a, uint32(LE)+uint32(_consts[83])))
	ao0 = m.Env.PyDict_SetItem(m, cE, aoY, aoZ)
	a = m.M
	if ao0 < 0 {
		goto S
	}
	jw = m.G1
	LF = 0
	ao1 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[186])))
	ao2 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[47])))
	ao3 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[1])))
	ao4 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[187])))
	c1 = Fn869(m, jw+742624, LF, ao1, ao2, ao3, ao4)
	a = m.M
	if c1 == LF {
		goto S
	}
	ao5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	ao6 = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(ao6)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(c1)+64)) = pB
	LG = *(*int32)(unsafe.Add(a, uint32(pB)))
	if 1073741823 < LG {
		goto mK
	}
	*(*int32)(unsafe.Add(a, uint32(pB))) = LG + 1
mK:
	*(*int32)(unsafe.Add(a, uint32(c1)+76)) = cE
	jx = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jx {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = jx + 1
	if jx == 1073741823 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = jx
	if jx != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
by:
	ao7 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ao8 = m.G9
	ao9 = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(ao9)+uint32(_consts[176])))
	if ao7 != ao8 {
		goto mL
	}
	apa = m.Env.PyDict_SetItem(m, r, LH, c1)
	a = m.M
	LI = apa
mM:
	LJ = 0
	if LJ <= LI {
		goto mN
	}
	pC = 0
	f = LJ
	g = pA
	h = pC
	c = bs
	i = pC
	j = c1
	k = r
	l = E
	n = T
	o = pC
	goto b
mL:
	apb = m.Env.PyObject_SetItem(m, r, LH, c1)
	a = m.M
	LI = apb
	goto mM
mN:
	LK = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < LK {
		goto hM
	}
	LL = LK + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = LL
	if LL != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
hM:
	pD = 508
	dx = m.Env.PyDict_New(m)
	a = m.M
	if dx == 0 {
		QH = pD
		QI = 0
		goto e5
	}
	LM = 0
	LN = m.G1
	apc = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[97])))
	apd = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[98])))
	ape = m.Env.PyDict_SetItem(m, dx, apc, apd)
	a = m.M
	if ape < LM {
		p7 = LM
		goto bc
	}
	LO = 0
	LP = m.G1
	apf = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[57])))
	apg = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[169])))
	aph = m.Env.PyDict_SetItem(m, dx, apf, apg)
	a = m.M
	if aph < LO {
		p7 = LO
		goto bc
	}
	pE = 0
	jy = m.G1
	api = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[188])))
	apj = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[47])))
	apk = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[1])))
	apl = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[189])))
	dy = Fn869(m, jy+742640, pE, api, apj, apk, apl)
	a = m.M
	if dy == pE {
		p7 = pE
		goto bc
	}
	apm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dy)+76)) = dx
	jz = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < jz {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = jz + 1
	if jz == 1073741823 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = jz
	if jz != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bz:
	apn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	apo = m.G9
	app = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(app)+uint32(_consts[104])))
	if apn != apo {
		goto mO
	}
	apq = m.Env.PyDict_SetItem(m, r, LQ, dy)
	a = m.M
	LR = apq
mP:
	if 0 <= LR {
		goto mQ
	}
	lF = 0
	f = dy
	g = pD
	h = lF
	c = bs
	i = lF
	j = lF
	k = r
	l = E
	n = T
	o = lF
	goto b
mO:
	apr = m.Env.PyObject_SetItem(m, r, LQ, dy)
	a = m.M
	LR = apr
	goto mP
mQ:
	LS = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < LS {
		goto hN
	}
	LT = LS + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = LT
	if LT != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
hN:
	aps = m.G1
	apt = *(*int32)(unsafe.Add(a, uint32(aps)+uint32(_consts[183])))
	d7 = Fn866(m, T, apt, E, r)
	a = m.M
	if d7 == 0 {
		QH = 486
		QI = 0
		goto e5
	}
	apu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d7)
	a = m.M
	Fn873(m, bs, d7)
	a = m.M
	LU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < LU {
		goto hO
	}
	LV = LU + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = LV
	if LV != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
hO:
	LW = 0
	LX = m.G1
	apv = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[1])))
	apw = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[183])))
	apx = m.Env.PyDict_SetItem(m, apv, apw, d7)
	a = m.M
	if !(LW <= apx) {
		pF = 0
		ac = d7
		ad = 486
		ae = pF
		af = pF
		ag = pF
		ah = r
		ai = E
		aj = T
		ak = LW
		goto f
	}
	LY = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < LY {
		goto hP
	}
	LZ = LY + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = LZ
	if LZ != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
hP:
	L0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L0 {
		goto hQ
	}
	L3 = L0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = L3
	if L3 != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
hQ:
	L5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < L5 {
		goto hR
	}
	L7 = L5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = L7
	if L7 != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
hR:
	Ma = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Ma {
		goto hS
	}
	Mb = Ma + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = Mb
	if Mb != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
hS:
	apy = m.G1
	apz = *(*int32)(unsafe.Add(a, uint32(apy)+uint32(_consts[113])))
	hy = Fn863(m, apz)
	a = m.M
	if hy == 0 {
		d = 1
		e = 520
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hy
	aN = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aN == 0 {
		ge = 520
		gf = hy
		goto F
	}
	Mc = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < Mc {
		goto hT
	}
	Md = Mc + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = Md
	if Md != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
hT:
	Me = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Me {
		goto mR
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = Me + 1
mR:
	cF = Fn867(m, aN)
	a = m.M
	if cF == 0 {
		jQ = 520
		jR = 0
		jS = aN
		jT = aN
		goto U
	}
	Mf = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Mf {
		goto hU
	}
	Mg = Mf + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = Mg
	if Mg != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
hU:
	d8 = Fn868(m, cF)
	a = m.M
	if d8 == 0 {
		Pd = 520
		Pe = cF
		Pf = aN
		goto fg
	}
	pG = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[190])))
	apA = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[47])))
	apB = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[191])))
	fQ = Fn865(m, d8, cF, Mh, Mh, apA, apB)
	a = m.M
	if fQ == 0 {
		Pg = 520
		Ph = cF
		Pi = d8
		Pj = aN
		goto ff
	}
	if cF == aN {
		goto mS
	}
	Mi = 0
	apC = m.G1
	apD = m.Env.PyDict_SetItemString(m, fQ, apC+95045, aN)
	a = m.M
	if !(Mi <= apD) {
		p3 = 520
		p4 = aN
		p5 = Mi
		goto bd
	}
mS:
	Mj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Mj {
		goto hV
	}
	Mk = Mj + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = Mk
	if Mk != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
hV:
	Ml = 520
	apE = m.G1
	apF = *(*int32)(unsafe.Add(a, uint32(apE)+uint32(_consts[190])))
	fR = Fn866(m, d8, apF, cF, fQ)
	a = m.M
	if fR == 0 {
		Mm = 0
		p3 = Ml
		p4 = Mm
		p5 = Mm
		goto bd
	}
	apG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fR)
	a = m.M
	Mn = m.G1
	apH = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[1])))
	apI = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[190])))
	apJ = m.Env.PyDict_SetItem(m, apH, apI, fR)
	a = m.M
	if !(0 <= apJ) {
		p3 = Ml
		p4 = fR
		p5 = 0
		goto bd
	}
	Mo = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < Mo {
		goto hW
	}
	Mp = Mo + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = Mp
	if Mp != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
hW:
	Mq = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < Mq {
		goto hX
	}
	Mr = Mq + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = Mr
	if Mr != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
hX:
	Ms = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < Ms {
		goto hY
	}
	Mt = Ms + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = Mt
	if Mt != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
hY:
	Mu = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < Mu {
		goto hZ
	}
	Mv = Mu + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = Mv
	if Mv != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
hZ:
	apK = m.G1
	apL = *(*int32)(unsafe.Add(a, uint32(apK)+uint32(_consts[190])))
	hz = Fn863(m, apL)
	a = m.M
	if hz == 0 {
		d = 1
		e = 527
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hz
	bt = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bt == 0 {
		hA = 0
		al = 527
		am = hA
		an = hA
		ao = hA
		ap = hz
		aq = hA
		ar = hA
		as = hA
		goto e
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < Mw {
		goto h0
	}
	Mx = Mw + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = Mx
	if Mx != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
h0:
	My = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < My {
		goto mT
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = My + 1
mT:
	bF = Fn867(m, bt)
	a = m.M
	if bF == 0 {
		jA = 0
		al = 527
		am = jA
		an = jA
		ao = jA
		ap = bt
		aq = bt
		ar = jA
		as = jA
		goto e
	}
	Mz = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < Mz {
		goto h1
	}
	MA = Mz + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = MA
	if MA != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
h1:
	lG = 527
	bS = Fn868(m, bF)
	a = m.M
	if bS != 0 {
		goto mU
	}
	MC = 0
mV:
	MD = 0
	ME = MC
	MF = MD
	MG = MD
mW:
	pI = 0
	ac = bF
	ad = lG
	ae = pI
	af = pI
	ag = pI
	ah = ME
	ai = bt
	aj = MF
	ak = MG
	goto f
h2:
	MH = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < MH {
		goto h3
	}
	MI = MH + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = MI
	if MI != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
h3:
	lH = 0
	dz = m.Env.PyList_New(m, lH)
	a = m.M
	if dz == lH {
		SK = bF
		SL = lG
		SM = bS
		SN = bu
		SO = lH
		goto cR
	}
	bT = m.Env.PyDict_New(m)
	a = m.M
	if bT != 0 {
		goto mX
	}
	QB = 530
	QC = lH
	goto e7
mY:
	if bF == bt {
		goto h2
	}
	apO = m.G1
	apP = m.Env.PyDict_SetItemString(m, bu, apO+95045, bt)
	a = m.M
	if 0 <= apP {
		goto h2
	}
	ME = bS
	MF = bu
	MG = 0
	goto mW
mU:
	pH = m.G1
	MB = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[192])))
	apM = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[47])))
	apN = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[193])))
	bu = Fn865(m, bS, bF, MB, MB, apM, apN)
	a = m.M
	if bu != 0 {
		goto mY
	}
	MC = bS
	goto mV
mX:
	MJ = m.G1
	apQ = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[79])))
	apR = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[80])))
	apS = m.Env.PyDict_SetItem(m, bT, apQ, apR)
	a = m.M
	if apS < 0 {
		goto T
	}
	MK = m.G1
	apT = *(*int32)(unsafe.Add(a, uint32(MK)+uint32(_consts[106])))
	apU = *(*int32)(unsafe.Add(a, uint32(MK)+uint32(_consts[107])))
	apV = m.Env.PyDict_SetItem(m, bT, apT, apU)
	a = m.M
	if apV < 0 {
		goto T
	}
	ML = m.G1
	apW = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[81])))
	apX = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[80])))
	apY = m.Env.PyDict_SetItem(m, bT, apW, apX)
	a = m.M
	if apY < 0 {
		goto T
	}
	MM = m.G1
	apZ = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[82])))
	ap0 = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[80])))
	ap1 = m.Env.PyDict_SetItem(m, bT, apZ, ap0)
	a = m.M
	if ap1 < 0 {
		goto T
	}
	MN = m.G1
	ap2 = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[57])))
	ap3 = *(*int32)(unsafe.Add(a, uint32(MN)+uint32(_consts[83])))
	ap4 = m.Env.PyDict_SetItem(m, bT, ap2, ap3)
	a = m.M
	if ap4 < 0 {
		goto T
	}
	jB = m.G1
	ap5 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[194])))
	ap6 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[47])))
	ap7 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[1])))
	ap8 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[195])))
	cG = Fn869(m, jB+742656, 0, ap5, ap6, ap7, ap8)
	a = m.M
	if cG == 0 {
		lY = bF
		lZ = 530
		l1 = bT
		l2 = bS
		l3 = dz
		l4 = bu
		goto at
	}
	ap9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	aqa = m.Env.PyList_Append(m, dz, cG)
	a = m.M
	aqb = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(aqb)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(cG)+64)) = pJ
	MO = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if 1073741823 < MO {
		goto mZ
	}
	*(*int32)(unsafe.Add(a, uint32(pJ))) = MO + 1
mZ:
	*(*int32)(unsafe.Add(a, uint32(cG)+76)) = bT
	jC = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < jC {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = jC + 1
	if jC == 1073741823 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = jC
	if jC != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bA:
	aqc = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	aqd = m.G9
	aqe = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(aqe)+uint32(_consts[87])))
	if aqc != aqd {
		goto m0
	}
	aqf = m.Env.PyDict_SetItem(m, bu, MP, cG)
	a = m.M
	MQ = aqf
m1:
	MR = 0
	if MR <= MQ {
		goto m2
	}
	QD = 530
	QE = cG
	QF = MR
	goto e6
m0:
	aqg = m.Env.PyObject_SetItem(m, bu, MP, cG)
	a = m.M
	MQ = aqg
	goto m1
m2:
	MS = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < MS {
		goto h4
	}
	MT = MS + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = MT
	if MT != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
h4:
	aqh = m.G1
	aqi = *(*int32)(unsafe.Add(a, uint32(aqh)+uint32(_consts[192])))
	d9 = Fn866(m, bS, aqi, bF, bu)
	a = m.M
	if d9 == 0 {
		QB = lG
		QC = 0
		goto e7
	}
	aqj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d9)
	a = m.M
	Fn873(m, dz, d9)
	a = m.M
	MU = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < MU {
		goto h5
	}
	MV = MU + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = MV
	if MV != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
h5:
	MW = m.G1
	aqk = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[1])))
	aql = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[192])))
	aqm = m.Env.PyDict_SetItem(m, aqk, aql, d9)
	a = m.M
	if !(0 <= aqm) {
		s = bF
		t = lG
		u = d9
		v = bS
		w = bu
		x = 0
		goto c
	}
	MX = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < MX {
		goto h6
	}
	MY = MX + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = MY
	if MY != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
h6:
	MZ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < MZ {
		goto h7
	}
	M0 = MZ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = M0
	if M0 != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
h7:
	M1 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < M1 {
		goto h8
	}
	M2 = M1 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = M2
	if M2 != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
h8:
	M3 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < M3 {
		goto h9
	}
	M4 = M3 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = M4
	if M4 != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
h9:
	aqn = m.G1
	aqo = *(*int32)(unsafe.Add(a, uint32(aqn)+uint32(_consts[105])))
	hB = Fn863(m, aqo)
	a = m.M
	if hB == 0 {
		d = 1
		e = 546
		goto a
	}
	aqp = m.G1
	aqq = *(*int32)(unsafe.Add(a, uint32(aqp)+uint32(_consts[190])))
	hC = Fn863(m, aqq)
	a = m.M
	if hC == 0 {
		QA = 0
		goto e8
	}
	fS = Fn871(m, hB, hC)
	a = m.M
	if fS == 0 {
		QA = hC
		goto e8
	}
	M5 = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < M5 {
		goto ia
	}
	M6 = M5 + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = M6
	if M6 != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
ia:
	M7 = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < M7 {
		goto ib
	}
	M8 = M7 + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = M8
	if M8 != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
ib:
	aqr = m.G1
	aqs = *(*int32)(unsafe.Add(a, uint32(aqr)+uint32(_consts[190])))
	hD = Fn863(m, aqs)
	a = m.M
	if hD == 0 {
		Qw = 547
		Qx = 0
		Qy = fS
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = hD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fS
	aO = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aO == 0 {
		mu = 545
		mv = 0
		mw = hD
		mx = fS
		goto an
	}
	M9 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < M9 {
		goto ic
	}
	Na = M9 + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = Na
	if Na != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
ic:
	Nb = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < Nb {
		goto id
	}
	Nc = Nb + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = Nc
	if Nc != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
id:
	Nd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Nd {
		goto m3
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = Nd + 1
m3:
	lI = 545
	be = Fn867(m, aO)
	a = m.M
	if be == 0 {
		pK = 0
		s = aO
		t = lI
		u = pK
		v = aO
		w = pK
		x = pK
		goto c
	}
	Ne = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Ne {
		goto ie
	}
	Nf = Ne + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = Nf
	if Nf != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ie:
	bU = Fn868(m, be)
	a = m.M
	if bU == 0 {
		RV = aO
		RW = lI
		RX = be
		goto c3
	}
	Ng = m.G1
	Nh = *(*int32)(unsafe.Add(a, uint32(Ng)+uint32(_consts[196])))
	aqt = *(*int32)(unsafe.Add(a, uint32(Ng)+uint32(_consts[47])))
	Ni = 0
	bv = Fn865(m, bU, be, Nh, Nh, aqt, Ni)
	a = m.M
	if bv == Ni {
		qv = aO
		qw = lI
		qx = bU
		qy = be
		goto aU
	}
	if be == aO {
		goto m4
	}
	aqu = m.G1
	aqv = m.Env.PyDict_SetItemString(m, bv, aqu+95045, aO)
	a = m.M
	if !(0 <= aqv) {
		s = aO
		t = lI
		u = bv
		v = bU
		w = be
		x = 0
		goto c
	}
m4:
	Nj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Nj {
		goto ig
	}
	Nk = Nj + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = Nk
	if Nk != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ig:
	dA = m.Env.PyDict_New(m)
	a = m.M
	if dA == 0 {
		Nl = 0
		eq = 549
		er = bv
		es = bU
		et = Nl
		eu = be
		ev = Nl
		goto q
	}
	Nm = m.G1
	aqw = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[97])))
	aqx = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[98])))
	aqy = m.Env.PyDict_SetItem(m, dA, aqw, aqx)
	a = m.M
	if aqy < 0 {
		goto be
	}
	Nn = m.G1
	aqz = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[57])))
	aqA = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[190])))
	aqB = m.Env.PyDict_SetItem(m, dA, aqz, aqA)
	a = m.M
	if aqB < 0 {
		goto be
	}
	jD = m.G1
	No = 0
	aqC = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[197])))
	aqD = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[47])))
	aqE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[1])))
	aqF = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[198])))
	dB = Fn869(m, jD+742672, No, aqC, aqD, aqE, aqF)
	a = m.M
	if dB == No {
		goto be
	}
	aqG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+76)) = dA
	jE = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < jE {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = jE + 1
	if jE == 1073741823 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = jE
	if jE != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bB:
	aqH = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	aqI = m.G9
	aqJ = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(aqJ)+uint32(_consts[104])))
	if aqH != aqI {
		goto m5
	}
	aqK = m.Env.PyDict_SetItem(m, bv, Np, dB)
	a = m.M
	Nq = aqK
m6:
	Nr = 0
	if Nr <= Nq {
		goto m7
	}
	eq = 549
	er = bv
	es = bU
	et = dB
	eu = be
	ev = Nr
	goto q
m5:
	aqL = m.Env.PyObject_SetItem(m, bv, Np, dB)
	a = m.M
	Nq = aqL
	goto m6
m7:
	Ns = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < Ns {
		goto ih
	}
	Nt = Ns + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = Nt
	if Nt != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
ih:
	Nu = 545
	aqM = m.G1
	aqN = *(*int32)(unsafe.Add(a, uint32(aqM)+uint32(_consts[196])))
	fT = Fn866(m, bU, aqN, be, bv)
	a = m.M
	if fT == 0 {
		Nv = 0
		eq = Nu
		er = bv
		es = bU
		et = Nv
		eu = be
		ev = Nv
		goto q
	}
	aqO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fT)
	a = m.M
	Nw = m.G1
	aqP = *(*int32)(unsafe.Add(a, uint32(Nw)+uint32(_consts[1])))
	aqQ = *(*int32)(unsafe.Add(a, uint32(Nw)+uint32(_consts[196])))
	aqR = m.Env.PyDict_SetItem(m, aqP, aqQ, fT)
	a = m.M
	if !(0 <= aqR) {
		qH = Nu
		qI = bv
		qJ = bU
		qK = fT
		qL = be
		goto aR
	}
	Nx = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < Nx {
		goto ii
	}
	Ny = Nx + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = Ny
	if Ny != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
ii:
	Nz = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < Nz {
		goto ij
	}
	NA = Nz + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = NA
	if NA != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ij:
	NB = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < NB {
		goto ik
	}
	NC = NB + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = NC
	if NC != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ik:
	ND = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ND {
		goto il
	}
	NE = ND + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = NE
	if NE != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
il:
	aqS = m.G1
	aqT = *(*int32)(unsafe.Add(a, uint32(aqS)+uint32(_consts[111])))
	hE = Fn863(m, aqT)
	a = m.M
	if hE == 0 {
		d = 1
		e = 559
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hE
	bf = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bf == 0 {
		Qw = 559
		Qx = 0
		Qy = hE
		goto e9
	}
	NF = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < NF {
		goto im
	}
	NG = NF + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = NG
	if NG != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
im:
	NH = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < NH {
		goto m8
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = NH + 1
m8:
	lJ = 559
	aP = Fn867(m, bf)
	a = m.M
	if aP == 0 {
		lK = 0
		Sq = lJ
		Sr = lK
		Ss = lK
		St = lK
		qT = bf
		Su = lK
		goto cV
	}
	NI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < NI {
		goto in
	}
	NJ = NI + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = NJ
	if NJ != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
in:
	bG = Fn868(m, aP)
	a = m.M
	if bG == 0 {
		qM = lJ
		qN = aP
		qO = bf
		goto aQ
	}
	pL = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[199])))
	aqU = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[47])))
	aqV = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[200])))
	bg = Fn865(m, bG, aP, NK, NK, aqU, aqV)
	a = m.M
	if bg == 0 {
		mu = lJ
		mv = aP
		mw = bf
		mx = bG
		goto an
	}
	if aP == bf {
		goto m9
	}
	aqW = m.G1
	aqX = m.Env.PyDict_SetItemString(m, bg, aqW+95045, bf)
	a = m.M
	if !(0 <= aqX) {
		qH = lJ
		qI = aP
		qJ = bf
		qK = bg
		qL = bG
		goto aR
	}
m9:
	NL = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < NL {
		goto io
	}
	NM = NL + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = NM
	if NM != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
io:
	aqY = m.G1
	aqZ = *(*int32)(unsafe.Add(a, uint32(aqY)+uint32(_consts[14])))
	ea = Fn863(m, aqZ)
	a = m.M
	if ea == 0 {
		goto fa
	}
	pM = 562
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 == 0 {
		pN = 0
		dD = pM
		dE = pN
		dF = ea
		dG = pN
		dH = aP
		dI = bg
		dJ = bG
		dK = pN
		goto k
	}
	NN = 0
	NO = m.G1
	aq0 = *(*int32)(unsafe.Add(a, uint32(NO)+uint32(_consts[119])))
	aq1 = *(*int32)(unsafe.Add(a, uint32(NO)+uint32(_consts[73])))
	aq2 = m.Env.PyDict_SetItem(m, b8, aq0, aq1)
	a = m.M
	if aq2 < NN {
		lQ = NN
		goto av
	}
	NP = 0
	NQ = m.G1
	aq3 = *(*int32)(unsafe.Add(a, uint32(NQ)+uint32(_consts[48])))
	aq4 = *(*int32)(unsafe.Add(a, uint32(NQ)+uint32(_consts[39])))
	aq5 = m.Env.PyDict_SetItem(m, b8, aq3, aq4)
	a = m.M
	if aq5 < NP {
		lQ = NP
		goto av
	}
	NR = 0
	NS = m.G1
	aq6 = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[120])))
	aq7 = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[121])))
	aq8 = m.Env.PyDict_SetItem(m, b8, aq6, aq7)
	a = m.M
	if aq8 < NR {
		lQ = NR
		goto av
	}
	NT = 0
	NU = m.G1
	aq9 = *(*int32)(unsafe.Add(a, uint32(NU)+uint32(_consts[57])))
	ara = *(*int32)(unsafe.Add(a, uint32(NU)+uint32(_consts[83])))
	arb = m.Env.PyDict_SetItem(m, b8, aq9, ara)
	a = m.M
	if arb < NT {
		lQ = NT
		goto av
	}
	NV = 0
	jF = m.G1
	arc = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[201])))
	ard = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[47])))
	are = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1])))
	arf = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[202])))
	eb = Fn869(m, jF+742688, NV, arc, ard, are, arf)
	a = m.M
	if eb == 0 {
		eE = NV
		eF = pM
		eG = 0
		eH = ea
		eI = b8
		eJ = aP
		eK = bg
		eL = bG
		goto o
	}
	arg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eb)
	a = m.M
	arh = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(arh)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(eb)+64)) = pO
	NW = *(*int32)(unsafe.Add(a, uint32(pO)))
	if 1073741823 < NW {
		goto na
	}
	*(*int32)(unsafe.Add(a, uint32(pO))) = NW + 1
na:
	*(*int32)(unsafe.Add(a, uint32(eb)+76)) = b8
	jG = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < jG {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = jG + 1
	if jG == 1073741823 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = jG
	if jG != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
bC:
	NX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = NX
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	fU = Fn864(m, ea, b+52, -2147483647, NX)
	a = m.M
	NY = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < NY {
		goto ip
	}
	NZ = NY + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = NZ
	if NZ != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
ip:
	N0 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < N0 {
		goto iq
	}
	N1 = N0 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = N1
	if N1 != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
iq:
	if fU == 0 {
		goto fa
	}
	ari = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	arj = m.G9
	ark = m.G1
	N2 = *(*int32)(unsafe.Add(a, uint32(ark)+uint32(_consts[203])))
	if ari != arj {
		goto nb
	}
	arl = m.Env.PyDict_SetItem(m, bg, N2, fU)
	a = m.M
	N3 = arl
nc:
	N4 = 0
	if N4 <= N3 {
		goto nd
	}
	Qt = 562
	Qu = fU
	Qv = N4
	goto fb
nb:
	arm = m.Env.PyObject_SetItem(m, bg, N2, fU)
	a = m.M
	N3 = arm
	goto nc
nd:
	N5 = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < N5 {
		goto ir
	}
	N6 = N5 + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = N6
	if N6 != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
ir:
	arn = m.G1
	aro = *(*int32)(unsafe.Add(a, uint32(arn)+uint32(_consts[199])))
	fV = Fn866(m, bG, aro, aP, bg)
	a = m.M
	if fV == 0 {
		jQ = 559
		jR = aP
		jS = bg
		jT = bG
		goto U
	}
	arp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fV)
	a = m.M
	N7 = 0
	N8 = m.G1
	arq = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[1])))
	arr = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[199])))
	ars = m.Env.PyDict_SetItem(m, arq, arr, fV)
	a = m.M
	if !(N7 <= ars) {
		Qt = 559
		Qu = fV
		Qv = N7
		goto fb
	}
	N9 = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < N9 {
		goto is
	}
	Oa = N9 + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = Oa
	if Oa != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
is:
	Ob = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Ob {
		goto it
	}
	Oc = Ob + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Oc
	if Oc != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
it:
	Od = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < Od {
		goto iu
	}
	Oe = Od + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = Oe
	if Oe != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
iu:
	Of = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < Of {
		goto iv
	}
	Og = Of + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = Og
	if Og != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
iv:
	art = m.G1
	aru = *(*int32)(unsafe.Add(a, uint32(art)+uint32(_consts[199])))
	hF = Fn863(m, aru)
	a = m.M
	if hF == 0 {
		d = 1
		e = 583
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hF
	bh = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bh == 0 {
		Sd = 583
		Se = hF
		goto cZ
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < Oh {
		goto iw
	}
	Oi = Oh + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = Oi
	if Oi != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
iw:
	Oj = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Oj {
		goto ne
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = Oj + 1
ne:
	pP = 583
	U = Fn867(m, bh)
	a = m.M
	if U != 0 {
		goto kH
	}
	Ok = 0
	Ol = pP
	Om = Ok
	On = Ok
	pQ = bh
	goto kE
kI:
	pR = m.G1
	Oq = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[204])))
	arv = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[47])))
	arw = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[205])))
	H = Fn865(m, bi, U, Oq, Oq, arv, arw)
	a = m.M
	if H == 0 {
		jQ = pP
		jR = bi
		jS = U
		jT = bh
		goto U
	}
	if U == bh {
		goto nf
	}
	Or = 0
	arx = m.G1
	ary = m.Env.PyDict_SetItemString(m, H, arx+95045, bh)
	a = m.M
	if ary < Or {
		Qr = bh
		Qs = Or
		goto fc
	}
nf:
	Os = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Os {
		goto ix
	}
	Ot = Os + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Ot
	if Ot != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
ix:
	pS = 0
	bH = m.Env.PyList_New(m, pS)
	a = m.M
	if bH == 0 {
		pT = 0
		al = 583
		am = pT
		an = pT
		ao = bi
		ap = H
		aq = U
		ar = pT
		as = pS
		goto e
	}
	b9 = m.Env.PyDict_New(m)
	a = m.M
	if b9 == 0 {
		Qq = pS
		goto fd
	}
	Ou = 0
	Ov = 586
	Ow = m.G1
	arz = *(*int32)(unsafe.Add(a, uint32(Ow)+uint32(_consts[79])))
	arA = *(*int32)(unsafe.Add(a, uint32(Ow)+uint32(_consts[80])))
	arB = m.Env.PyDict_SetItem(m, b9, arz, arA)
	a = m.M
	if arB < Ou {
		lP = Ou
		goto aw
	}
	Ox = 0
	Oy = m.G1
	arC = *(*int32)(unsafe.Add(a, uint32(Oy)+uint32(_consts[81])))
	arD = *(*int32)(unsafe.Add(a, uint32(Oy)+uint32(_consts[80])))
	arE = m.Env.PyDict_SetItem(m, b9, arC, arD)
	a = m.M
	if arE < Ox {
		lP = Ox
		goto aw
	}
	Oz = 0
	OA = m.G1
	arF = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[82])))
	arG = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[80])))
	arH = m.Env.PyDict_SetItem(m, b9, arF, arG)
	a = m.M
	if arH < Oz {
		lP = Oz
		goto aw
	}
	OB = 0
	OC = m.G1
	arI = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[57])))
	arJ = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[83])))
	arK = m.Env.PyDict_SetItem(m, b9, arI, arJ)
	a = m.M
	if arK < OB {
		lP = OB
		goto aw
	}
	OD = 0
	jH = m.G1
	arL = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[206])))
	arM = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[47])))
	arN = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[1])))
	arO = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[207])))
	cH = Fn869(m, jH+742704, OD, arL, arM, arN, arO)
	a = m.M
	if cH == 0 {
		pU = 0
		f = OD
		g = Ov
		h = pU
		c = b9
		i = pU
		j = bi
		k = H
		l = U
		n = bH
		o = pU
		goto b
	}
	arP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	arQ = m.Env.PyList_Append(m, bH, cH)
	a = m.M
	arR = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(arR)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(cH)+64)) = pV
	OE = *(*int32)(unsafe.Add(a, uint32(pV)))
	if 1073741823 < OE {
		goto ng
	}
	*(*int32)(unsafe.Add(a, uint32(pV))) = OE + 1
ng:
	*(*int32)(unsafe.Add(a, uint32(cH)+76)) = b9
	jI = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < jI {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = jI + 1
	if jI == 1073741823 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = jI
	if jI != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
bD:
	arS = *(*int32)(unsafe.Add(a, uint32(H)+4))
	arT = m.G9
	arU = m.G1
	OF = *(*int32)(unsafe.Add(a, uint32(arU)+uint32(_consts[87])))
	if arS != arT {
		goto nh
	}
	arV = m.Env.PyDict_SetItem(m, H, OF, cH)
	a = m.M
	OG = arV
ni:
	if OG < 0 {
		Qq = cH
		goto fd
	}
	OH = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < OH {
		goto iy
	}
	OI = OH + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = OI
	if OI != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
iy:
	OJ = 594
	cI = m.Env.PyDict_New(m)
	a = m.M
	if cI != 0 {
		goto nj
	}
	eq = OJ
	er = bi
	es = H
	et = U
	eu = bH
	ev = 0
	goto q
nh:
	arW = m.Env.PyObject_SetItem(m, H, OF, cH)
	a = m.M
	OG = arW
	goto ni
nj:
	OK = m.G1
	arX = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[119])))
	arY = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[73])))
	arZ = m.Env.PyDict_SetItem(m, cI, arX, arY)
	a = m.M
	if arZ < 0 {
		goto V
	}
	OL = m.G1
	ar0 = *(*int32)(unsafe.Add(a, uint32(OL)+uint32(_consts[48])))
	ar1 = *(*int32)(unsafe.Add(a, uint32(OL)+uint32(_consts[39])))
	ar2 = m.Env.PyDict_SetItem(m, cI, ar0, ar1)
	a = m.M
	if ar2 < 0 {
		goto V
	}
	OM = m.G1
	ar3 = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[120])))
	ar4 = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[121])))
	ar5 = m.Env.PyDict_SetItem(m, cI, ar3, ar4)
	a = m.M
	if ar5 < 0 {
		goto V
	}
	ON = m.G1
	ar6 = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[57])))
	ar7 = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[83])))
	ar8 = m.Env.PyDict_SetItem(m, cI, ar6, ar7)
	a = m.M
	if ar8 < 0 {
		goto V
	}
	jJ = m.G1
	OO = 0
	ar9 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[208])))
	asa = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[47])))
	asb = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[1])))
	asc = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[209])))
	cJ = Fn869(m, jJ+742720, OO, ar9, asa, asb, asc)
	a = m.M
	if cJ == OO {
		goto V
	}
	asd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	ase = m.Env.PyList_Append(m, bH, cJ)
	a = m.M
	asf = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(asf)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(cJ)+64)) = pW
	OP = *(*int32)(unsafe.Add(a, uint32(pW)))
	if 1073741823 < OP {
		goto nk
	}
	*(*int32)(unsafe.Add(a, uint32(pW))) = OP + 1
nk:
	*(*int32)(unsafe.Add(a, uint32(cJ)+76)) = cI
	jK = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < jK {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = jK + 1
	if jK == 1073741823 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = jK
	if jK != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bE:
	asg = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ash = m.G9
	asi = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(asi)+uint32(_consts[203])))
	if asg != ash {
		goto nl
	}
	asj = m.Env.PyDict_SetItem(m, H, OQ, cJ)
	a = m.M
	OR = asj
nm:
	OS = 0
	if OS <= OR {
		goto nn
	}
	TM = 594
	TN = cJ
	TO = bi
	TP = H
	TQ = U
	TR = bH
	TS = OS
	goto cE
nl:
	ask = m.Env.PyObject_SetItem(m, H, OQ, cJ)
	a = m.M
	OR = ask
	goto nm
nn:
	OT = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < OT {
		goto iz
	}
	OU = OT + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = OU
	if OU != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
iz:
	asl = m.G1
	asm = *(*int32)(unsafe.Add(a, uint32(asl)+uint32(_consts[204])))
	ec = Fn866(m, bi, asm, U, H)
	a = m.M
	if ec == 0 {
		Qr = bH
		Qs = 0
		goto fc
	}
	asn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ec)
	a = m.M
	Fn873(m, bH, ec)
	a = m.M
	OV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < OV {
		goto iA
	}
	OW = OV + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = OW
	if OW != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
iA:
	OX = 0
	OY = m.G1
	aso = *(*int32)(unsafe.Add(a, uint32(OY)+uint32(_consts[1])))
	asp = *(*int32)(unsafe.Add(a, uint32(OY)+uint32(_consts[204])))
	asq = m.Env.PyDict_SetItem(m, aso, asp, ec)
	a = m.M
	if !(OX <= asq) {
		lS = 583
		lT = ec
		lU = bi
		lV = H
		lW = U
		lX = OX
		goto au
	}
	OZ = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < OZ {
		goto iB
	}
	O0 = OZ + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = O0
	if O0 != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
iB:
	O1 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < O1 {
		goto iC
	}
	O2 = O1 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = O2
	if O2 != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
iC:
	O3 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < O3 {
		goto iD
	}
	O4 = O3 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = O4
	if O4 != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
iD:
	O5 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < O5 {
		goto iE
	}
	O6 = O5 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = O6
	if O6 != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
iE:
	asr = m.G1
	ass = *(*int32)(unsafe.Add(a, uint32(asr)+uint32(_consts[93])))
	fW = Fn863(m, ass)
	a = m.M
	if fW == 0 {
		d = 1
		e = 604
		goto a
	}
	ast = m.G1
	asu = *(*int32)(unsafe.Add(a, uint32(ast)+uint32(_consts[199])))
	hG = Fn863(m, asu)
	a = m.M
	if hG == 0 {
		ge = 604
		gf = fW
		goto F
	}
	fX = Fn871(m, fW, hG)
	a = m.M
	if fX == 0 {
		O7 = 0
		h2 = 604
		h3 = O7
		h4 = O7
		h5 = hG
		h6 = fW
		goto Z
	}
	O8 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < O8 {
		goto iF
	}
	O9 = O8 + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = O9
	if O9 != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
iF:
	Pa = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < Pa {
		goto iG
	}
	Pb = Pa + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = Pb
	if Pb != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
iG:
	Pc = 0
	asv = m.G1
	asw = *(*int32)(unsafe.Add(a, uint32(asv)+uint32(_consts[199])))
	hH = Fn863(m, asw)
	a = m.M
	if hH != 0 {
		goto kF
	}
	Pd = 605
	Pe = fX
	Pf = Pc
	goto fg
kG:
	Ps = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < Ps {
		goto iH
	}
	Pt = Ps + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = Pt
	if Pt != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
iH:
	Pu = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < Pu {
		goto iI
	}
	Pv = Pu + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = Pv
	if Pv != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
iI:
	Pw = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Pw {
		goto no
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Pw + 1
no:
	aR = Fn867(m, aQ)
	a = m.M
	if aR == 0 {
		Px = 0
		h2 = 603
		h3 = Px
		h4 = Px
		h5 = aQ
		h6 = aQ
		goto Z
	}
	Py = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Py {
		goto iJ
	}
	Pz = Py + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Pz
	if Pz != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
iJ:
	PA = 603
	bI = Fn868(m, aR)
	a = m.M
	if bI == 0 {
		qP = PA
		qQ = 0
		qR = aR
		qS = aQ
		goto aP
	}
	PB = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[210])))
	asx = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[47])))
	V = Fn865(m, bI, aR, PC, PC, asx, 0)
	a = m.M
	if V == 0 {
		qP = PA
		qQ = bI
		qR = aR
		qS = aQ
		goto aP
	}
	if aR == aQ {
		goto np
	}
	PD = 0
	asy = m.G1
	asz = m.Env.PyDict_SetItemString(m, V, asy+95045, aQ)
	a = m.M
	if !(PD <= asz) {
		lS = 603
		lT = V
		lU = bI
		lV = aR
		lW = aQ
		lX = PD
		goto au
	}
np:
	PE = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < PE {
		goto iK
	}
	PF = PE + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = PF
	if PF != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
iK:
	pX = 607
	cK = m.Env.PyDict_New(m)
	a = m.M
	if cK == 0 {
		p1 = pX
		goto bF
	}
	PG = 0
	PH = m.G1
	asA = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[119])))
	asB = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[73])))
	asC = m.Env.PyDict_SetItem(m, cK, asA, asB)
	a = m.M
	if asC < PG {
		jP = PG
		goto W
	}
	PI = 0
	PJ = m.G1
	asD = *(*int32)(unsafe.Add(a, uint32(PJ)+uint32(_consts[48])))
	asE = *(*int32)(unsafe.Add(a, uint32(PJ)+uint32(_consts[39])))
	asF = m.Env.PyDict_SetItem(m, cK, asD, asE)
	a = m.M
	if asF < PI {
		jP = PI
		goto W
	}
	PK = 0
	PL = m.G1
	asG = *(*int32)(unsafe.Add(a, uint32(PL)+uint32(_consts[120])))
	asH = *(*int32)(unsafe.Add(a, uint32(PL)+uint32(_consts[121])))
	asI = m.Env.PyDict_SetItem(m, cK, asG, asH)
	a = m.M
	if asI < PK {
		jP = PK
		goto W
	}
	PM = 0
	PN = m.G1
	asJ = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[57])))
	asK = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[83])))
	asL = m.Env.PyDict_SetItem(m, cK, asJ, asK)
	a = m.M
	if asL < PM {
		jP = PM
		goto W
	}
	pY = 0
	jL = m.G1
	asM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[211])))
	asN = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[47])))
	asO = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	asP = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[212])))
	c2 = Fn869(m, jL+742736, pY, asM, asN, asO, asP)
	a = m.M
	if c2 == pY {
		jP = pY
		goto W
	}
	asQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	asR = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(asR)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(c2)+64)) = pZ
	PO = *(*int32)(unsafe.Add(a, uint32(pZ)))
	if 1073741823 < PO {
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(pZ))) = PO + 1
nq:
	*(*int32)(unsafe.Add(a, uint32(c2)+76)) = cK
	jM = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < jM {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = jM + 1
	if jM == 1073741823 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(cK))) = jM
	if jM != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
bG:
	asS = *(*int32)(unsafe.Add(a, uint32(V)+4))
	asT = m.G9
	asU = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(asU)+uint32(_consts[203])))
	if asS != asT {
		goto nr
	}
	asV = m.Env.PyDict_SetItem(m, V, PP, c2)
	a = m.M
	PQ = asV
ns:
	PR = 0
	if PR <= PQ {
		goto nt
	}
	lL = 0
	f = PR
	g = pX
	h = lL
	c = V
	i = lL
	j = bI
	k = aR
	l = lL
	n = c2
	o = lL
	goto b
bF:
	Qo = 0
	lS = p1
	lT = V
	lU = bI
	lV = aR
	lW = Qo
	lX = Qo
	goto au
W:
	Qn = 0
	l6 = jP
	l7 = pX
	l8 = Qn
	l9 = V
	ma = Qn
	mb = bI
	mc = aR
	md = cK
	goto aB
nr:
	asW = m.Env.PyObject_SetItem(m, V, PP, c2)
	a = m.M
	PQ = asW
	goto ns
nt:
	PS = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < PS {
		goto iL
	}
	PT = PS + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = PT
	if PT != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
iL:
	lM = 616
	c3 = m.Env.PyDict_New(m)
	a = m.M
	if c3 == 0 {
		p1 = lM
		goto bF
	}
	PU = 0
	PV = m.G1
	asX = *(*int32)(unsafe.Add(a, uint32(PV)+uint32(_consts[97])))
	asY = *(*int32)(unsafe.Add(a, uint32(PV)+uint32(_consts[98])))
	asZ = m.Env.PyDict_SetItem(m, c3, asX, asY)
	a = m.M
	if !(PU <= asZ) {
		lN = 0
		f = PU
		g = lM
		h = lN
		c = V
		i = lN
		j = bI
		k = aR
		l = lN
		n = c3
		o = lN
		goto b
	}
	PW = 0
	PX = m.G1
	as0 = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[57])))
	as1 = *(*int32)(unsafe.Add(a, uint32(PX)+uint32(_consts[199])))
	as2 = m.Env.PyDict_SetItem(m, c3, as0, as1)
	a = m.M
	if as2 < PW {
		Qm = PW
		goto iM
	}
	p0 = 0
	jN = m.G1
	as3 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[213])))
	as4 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[47])))
	as5 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[1])))
	as6 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[214])))
	dC = Fn869(m, jN+742752, p0, as3, as4, as5, as6)
	a = m.M
	if dC == p0 {
		Qm = p0
		goto iM
	}
	as7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC)+76)) = c3
	jO = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < jO {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = jO + 1
	if jO == 1073741823 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = jO
	if jO != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
bH:
	as8 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	as9 = m.G9
	ata = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(ata)+uint32(_consts[104])))
	if as8 != as9 {
		goto nu
	}
	atb = m.Env.PyDict_SetItem(m, V, PY, dC)
	a = m.M
	PZ = atb
nv:
	P0 = 0
	if P0 <= PZ {
		goto nw
	}
	Qi = P0
	Qj = lM
	Qk = dC
nx:
	Ql = 0
	l6 = Qi
	l7 = Qj
	l8 = Ql
	l9 = V
	ma = Ql
	mb = bI
	mc = aR
	md = Qk
	goto aB
iM:
	lO = 0
	f = Qm
	g = lM
	h = lO
	c = V
	i = lO
	j = bI
	k = aR
	l = lO
	n = c3
	o = lO
	goto b
nu:
	atc = m.Env.PyObject_SetItem(m, V, PY, dC)
	a = m.M
	PZ = atc
	goto nv
nw:
	P1 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < P1 {
		goto iN
	}
	P2 = P1 + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = P2
	if P2 != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
iN:
	P3 = 603
	atd = m.G1
	ate = *(*int32)(unsafe.Add(a, uint32(atd)+uint32(_consts[210])))
	fY = Fn866(m, bI, ate, aR, V)
	a = m.M
	if fY == 0 {
		p1 = P3
		goto bF
	}
	atf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fY)
	a = m.M
	P4 = 0
	P5 = m.G1
	atg = *(*int32)(unsafe.Add(a, uint32(P5)+uint32(_consts[1])))
	ath = *(*int32)(unsafe.Add(a, uint32(P5)+uint32(_consts[210])))
	ati = m.Env.PyDict_SetItem(m, atg, ath, fY)
	a = m.M
	if !(P4 <= ati) {
		Qi = P4
		Qj = P3
		Qk = fY
		goto nx
	}
	P6 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < P6 {
		goto iO
	}
	P7 = P6 + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = P7
	if P7 != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
iO:
	P8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < P8 {
		goto iP
	}
	P9 = P8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = P9
	if P9 != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
iP:
	Qa = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < Qa {
		goto iQ
	}
	Qb = Qa + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = Qb
	if Qb != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
iQ:
	Qc = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < Qc {
		goto iR
	}
	Qd = Qc + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = Qd
	if Qd != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
iR:
	hI = m.Env.PyDict_New(m)
	a = m.M
	if hI == 0 {
		goto h
	}
	Qe = 0
	Qf = m.G1
	atj = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[1])))
	atk = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[215])))
	atl = m.Env.PyDict_SetItem(m, atj, atk, hI)
	a = m.M
	if !(Qe <= atl) {
		qM = 1
		qN = Qe
		qO = hI
		goto aQ
	}
	Qg = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < Qg {
		goto l
	}
	Qh = Qg + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = Qh
	if Qh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
	goto l
iW:
	att = m.Env.PyErr_Occurred(m)
	a = m.M
	if att != 0 {
		goto l
	}
	atu = m.G1
	atv = m.G3
	atw = *(*int32)(unsafe.Add(a, uint32(atv)))
	m.Env.PyErr_SetString(m, atw, atu+8492)
	a = m.M
	goto l
iY:
	Vm = 0
	goto iZ
}
func Fn7056(m *base.Module, l0 int32) int32 {
	a := m.M
	var gc, e, gd, cb, ge, gf, gg, cc, cd, aZ, bw, ce, cf, cg, ch, ci int32
	var cj, bx, gh, gi, gj, gk, by, ck, bz, cl, gl, cm, bA, gm, cn, gn int32
	var co, cp, cq, cr, cs, ct, cu, bB, p, ax, cv, cw, bC, gp, gq, am int32
	var a0, X, gr, gs, cx, cy, gt, cz, cA, bD, ay, gu, gv, bE, a1, bF int32
	var bG, a2, a3, bH, a4, bI, bJ, gw, cB, cC, a5, gx, a6, cD, cE, gy int32
	var cF, cG, gz, Y, cH, gA, cI, gB, cJ, gC, cK, gD, cL, gE, cM, gF int32
	var cN, cO, cP, bK, gG, gH, gI, cQ, gJ, cR, az, cS, cT, cU, cV, gK int32
	var gL, cW, gM, gN, gO, gP, bL, gQ, gR, gS, gT, bM, gU, gV, cX, gW int32
	var gX, gY, gZ, g0, g1, a7, g2, g3, g4, bN, aA, g5, q, bO, cY, cZ int32
	var an, c0, ao, c1, g6, g7, g8, c2, c3, ap, c4, g9, ha, hb, c5, c6 int32
	var aq, c7, hc, hd, he, c8, c9, da, db, dc, hf, bP, hg, Z, dd, hh int32
	var de, ar, df, hi, hj, hk, dg, dh, di, dj, hl, hm, A, hn, ho, hp int32
	var hq, dk, dl, dm, dn, do, bQ, hr, hs, dp, ht, aa, dq, hu, dr, as int32
	var ds, hv, hw, hx, dt, du, dv, dw, bR, hy, hz, B, dx, dy, a8, dz int32
	var at, dA, hA, hB, hC, dB, dC, au, dD, hD, hE, hF, dE, dF, dG, dH int32
	var hG, hH, P, hI, dI, hJ, dJ, hK, hL, C, dK, dL, dM, hM, hN, Q int32
	var hO, dN, hP, dO, hQ, hR, ab, dP, dQ, R, dR, dS, dT, dU, a9, bS int32
	var hS, hT, S, hU, dV, hV, dW, hW, hX, ac, dX, dY, T, dZ, d0, d1 int32
	var d2, hY, hZ, U, d3, h0, d4, h1, d5, h2, h3, ad, d6, d7, V, d8 int32
	var d9, ea, eb, h4, h5, W, h6, ec, h7, ed, h8, h9, ae, ee, ef, av int32
	var eg, eh, ei, ej, ek, el, ia, ib, ic, em, en, bT, id, ie, ig, ih int32
	var bU, ii, ij, ik, f, aB, D, eo, ep, il, im, in, io, ip, iq, eq int32
	var ir, is, er, es, et, eu, E, ev, ew, ex, it, iu, iv, bV, ey, iw int32
	var ix, iy, aC, iz, iA, iB, iC, F, iD, aD, iE, iF, iG, ez, iH, iI int32
	var eA, eB, eC, eD, G, eE, eF, eG, iJ, iK, iL, bW, eH, iM, iN, iO int32
	var aE, iP, iQ, iR, iS, H, iT, aF, iU, iV, iW, eI, iX, iY, eJ, eK int32
	var eL, eM, eN, iZ, i0, af, i1, eO, eP, i2, i3, i4, eQ, eR, eS, eT int32
	var bX, i5, i6, i7, b, aG, x, eU, eV, i8, i9, ja, bY, eW, jb, jc int32
	var jd, aH, je, jf, jg, jh, I, ji, aI, jj, jk, jl, eX, jm, jn, eY int32
	var eZ, e0, e1, aJ, y, e2, e3, jo, jp, jq, bZ, e4, jr, js, jt, aK int32
	var ju, jv, jw, jx, J, jy, aL, jz, jA, jB, e5, jC, jD, e6, e7, e8 int32
	var e9, aM, z, fa, fb, jE, jF, jG, b0, fc, jH, jI, jJ, aN, jK, jL int32
	var jM, jN, K, jO, aO, jP, jQ, jR, fd, jS, jT, fe, ff, fg, fh, aP int32
	var L, b1, fi, jU, jV, jW, aQ, jX, jY, jZ, j0, ag, j1, aR, fj, j2 int32
	var j3, ah, fk, fl, j4, j5, j6, fm, j7, j8, fn, fo, fp, fq, ba, N int32
	var b2, fr, j9, ka, kb, aS, kc, kd, ke, kf, O, kg, aT, kh, ki, kj int32
	var fs, kk, kl, ft, fu, fv, fw, fx, fy, km, kn, ai, ko, fz, fA, kp int32
	var kq, kr, fB, fC, fD, fE, aw, fF, fG, ks, kt, ku, fH, fI, b3, b4 int32
	var k, l, n, o, fJ, fK, fL, bb, bc, bd, fM, r, s, fN, g, h int32
	var i, j, fO, be, bf, bg, t, u, v, w, fP, bh, bi, bj, aU, bk int32
	var bl, fQ, fR, bm, bn, bo, bp, bq, fS, fT, aV, aW, aX, aY, br, bs int32
	var bt, bu, fU, fV, aj, ak, al, fW, fX, fY, fZ, f0, b5, b6, f1, f2 int32
	var kv, kw, kx, b7, b8, f3, f4, f5, f6, c, d, ky, f7, kz, kA, b9 int32
	var f8, bv, kB, f9, ga, kC, kD, kE, kF, kG, kH, gb, ca int32
	var kI int64
	_, _, _, _, _, _, _, _, _, _ = gl, iD, iT, i1, ji, jy, jO, j1, kg, ko
	gc = m.G0
	e = gc - 256
	m.G0 = e
	gd = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[216])))
	if cb == 0 {
		goto aw
	}
	if cb != l0 {
		goto ax
	}
	ca = 0
z:
	m.G0 = e + 256
	return ca
aw:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cc {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cc + 1
ay:
	cd = m.G1
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[216]))) = l0
	aZ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[217]))) = aZ
	bw = 0
	if aZ != 0 {
		goto az
	}
	c = bw
	d = 1
a:
	ky = m.G1
	f7 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[216])))
	if f7 == 0 {
		goto aA
	}
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[217])))
	if c^1|base.B2i32(kA == 0) != 0 {
		bv = f7
		goto aB
	}
	b9 = m.G1
	Fn7070(m, b9+18375, d, b9+1615)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[216])))
	if f8 == 0 {
		goto g
	}
	bv = f8
aB:
	kB = m.G1
	*(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[216]))) = 0
	f9 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < f9 {
		goto g
	}
	ga = f9 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ga
	if ga != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
g:
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[216])))
	if kH != 0 {
		goto aC
	}
	gb = -1
aD:
	ca = gb
	goto z
ax:
	ge = m.G1
	gf = m.G6
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	m.Env.PyErr_SetString(m, gg, ge+117123)
	a = m.M
	ca = -1
	goto z
az:
	ce = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ce {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ce + 1
aE:
	cf = m.G1
	cg = m.Env.PyImport_AddModuleRef(m, cf+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[218]))) = cg
	if cg == 0 {
		c = bw
		d = 1
		goto a
	}
	ch = m.G1
	ci = m.Env.PyImport_AddModuleRef(m, ch+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[219]))) = ci
	if ci == 0 {
		c = bw
		d = 1
		goto a
	}
	cj = 0
	bx = m.G1
	gh = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[216])))
	gi = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[218])))
	gj = m.Env.PyObject_SetAttrString(m, gh, bx+93996, gi)
	a = m.M
	if !(cj <= gj) {
		c = cj
		d = 1
		goto a
	}
	gk = m.G7
	by = *(*int32)(unsafe.Add(a, uint32(gk)))
	if by&-65536 == 51314688 {
		goto aF
	}
	ck = 16
	*(*int32)(unsafe.Add(a, uint32(e+32))) = int32(uint32(by) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+36))) = int32(uint32(by)>>(uint(ck)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 64424509443
	bz = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bz + 18380
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bz + 53884
	cl = e + 48
	gl = m.Env.PyOS_snprintf(m, cl, int32(200), bz+71310, e+ck)
	a = m.M
	cm = 1
	bA = 0
	gm = m.Env.PyErr_WarnEx(m, bA, cl, cm)
	a = m.M
	if gm < bA {
		c = bA
		d = cm
		goto a
	}
aF:
	cn = 0
	gn = m.G1
	co = m.Env.PyTuple_New(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[220]))) = co
	if co == 0 {
		c = cn
		d = 1
		goto a
	}
	cp = 0
	cq = m.G1
	cr = m.Env.PyBytes_FromStringAndSize(m, cq+122704, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[221]))) = cr
	if cr == 0 {
		c = cp
		d = 1
		goto a
	}
	cs = 0
	ct = m.G1
	cu = m.Env.PyUnicode_FromStringAndSize(m, ct+122704, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[222]))) = cu
	if cu == 0 {
		c = cs
		d = 1
		goto a
	}
	bB = 0
	p = m.Env.PyBytes_FromStringAndSize(m, bB, int32(1322))
	a = m.M
	if p == bB {
		c = bB
		d = 1
		goto a
	}
	ax = p + 16
	cv = 0
	cw = cv
	bC = cv
aG:
	gp = m.G1
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp+453888+bC))))
	am = cw
	a0 = gq | 65280
	X = bC + 1
aH:
	if a0&1 == 0 {
		goto aI
	}
	gr = m.G1
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr+453888+X))))
	*(*uint8)(unsafe.Add(a, uint32(ax+am))) = uint8(gs)
	cx = 1
	a2 = am + cx
	a3 = X + cx
aJ:
	if 1322 <= uint32(a2) {
		goto aK
	}
	if a0&512 == 0 {
		cw = a2
		bC = a3
		goto aG
	}
	am = a2
	a0 = int32(uint32(a0) >> 1)
	X = a3
	goto aH
aK:
	if a3 != 749 {
		goto aL
	}
	bH = 0
	a4 = bH
	bI = bH
	bJ = bH
aM:
	gw = m.G1
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(gw+453616+a4))))
	cC = 0
	a5 = m.Env.PyUnicode_DecodeUTF8(m, ax+bI, cB, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = a5
	if a5 == cC {
		a6 = a5
		goto A
	}
	if uint32(bJ) < 9 {
		a6 = a5
		goto A
	}
	m.Env.PyUnicode_InternInPlace(m, e+48)
	a = m.M
	gx = *(*int32)(unsafe.Add(a, uint32(e)+48))
	a6 = gx
A:
	if a6 != 0 {
		goto aN
	}
	cD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cD {
		goto n
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cE
	if cE != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	c = 0
	d = 1
	goto a
aI:
	cy = X + 2
	gt = m.G1
	cz = gt + 453888 + X
	cA = int32(*(*int8)(unsafe.Add(a, uint32(cz))))
	bD = cA & 255
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(cz+1))))
	if cA <= -1 {
		goto aO
	}
	bE = cy
	a1 = ay
	bF = bD
B:
	bG = a1 + 3
	if bG == 0 {
		goto aP
	}
	base.MemoryCopy(m, ax+am, ax+(am-(bF+a1))+-3, bG)
aP:
	a2 = bG + am
	a3 = bE
	goto aJ
aO:
	if !(base.I32_extend8_s(ay) < 0) {
		bE = cy
		a1 = ay & 31
		bF = ay<<2&384 + bD
		goto B
	}
	gu = m.G1
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu+453888+X+2))))
	bE = X + 3
	a1 = gv
	bF = ay<<7&16256 + bD
	goto B
C:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = f5
	d = f6
	goto a
aL:
	kv = m.G1
	kw = m.G6
	kx = *(*int32)(unsafe.Add(a, uint32(kw)))
	m.Env.PyErr_SetString(m, kx, kv+70322)
	a = m.M
	b7 = 1
	b8 = 0
	f3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f3 {
		c = b8
		d = b7
		goto a
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f4
	if f4 != 0 {
		c = b8
		d = b7
		goto a
	}
	f5 = b8
	f6 = b7
	goto C
aQ:
	gz = m.G1
	Y = ax + cF
	cH = m.Env.PyBytes_FromStringAndSize(m, Y, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[223]))) = cH
	if cH == 0 {
		goto h
	}
	gA = m.G1
	cI = m.Env.PyBytes_FromStringAndSize(m, Y+10, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[224]))) = cI
	if cI == 0 {
		goto h
	}
	gB = m.G1
	cJ = m.Env.PyBytes_FromStringAndSize(m, Y+24, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[225]))) = cJ
	if cJ == 0 {
		goto h
	}
	gC = m.G1
	cK = m.Env.PyBytes_FromStringAndSize(m, Y+39, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC)+uint32(_consts[226]))) = cK
	if cK == 0 {
		goto h
	}
	gD = m.G1
	cL = m.Env.PyBytes_FromStringAndSize(m, Y+49, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gD)+uint32(_consts[227]))) = cL
	if cL == 0 {
		goto h
	}
	gE = m.G1
	cM = m.Env.PyBytes_FromStringAndSize(m, Y+63, int32(16))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[228]))) = cM
	if cM == 0 {
		goto h
	}
	gF = m.G1
	cN = m.Env.PyBytes_FromStringAndSize(m, Y+79, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[229]))) = cN
	if cN == 0 {
		goto h
	}
	cO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cO {
		goto D
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cP
	if cP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	bK = 116
aR:
	gG = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(gG+963028+bK)))
	gI = m.Env.PyObject_Hash(m, gH)
	a = m.M
	if gI == -1 {
		goto n
	}
	cQ = bK + 4
	if cQ != 416 {
		bK = cQ
		goto aR
	}
	gJ = m.G8
	*(*int32)(unsafe.Add(a, uint32(e))) = gJ
	cR = 1
	az = m.Env.PyTuple_Pack(m, cR, e)
	a = m.M
	if az == 0 {
		goto aS
	}
	cS = m.G1
	cT = Fn7057(m, 0, cS+832640, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[230]))) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cU {
		cW = cT
		goto aT
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cV
	if cV != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
aU:
	gK = m.G1
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[230])))
	cW = gL
aT:
	if cW != 0 {
		goto E
	}
aS:
	gM = m.Env.PyErr_Occurred(m)
	a = m.M
	if gM == 0 {
		goto E
	}
	c = cR
	d = 1
	goto a
aN:
	gy = m.G1
	*(*int32)(unsafe.Add(a, uint32(gy+963028+a4+116))) = a6
	cF = bI + cB
	cG = bJ + 1
	if cG != 68 {
		a4 = a4 + 4
		bI = cF
		bJ = cG
		goto aM
	}
	goto aQ
h:
	b5 = 1
	b6 = 0
	f1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f1 {
		c = b6
		d = b5
		goto a
	}
	f2 = f1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = f2
	if f2 == 0 {
		f5 = b6
		f6 = b5
		goto C
	}
	c = b6
	d = b5
	goto a
E:
	gN = m.Env.PyErr_Occurred(m)
	a = m.M
	if gN != 0 {
		goto f
	}
	gO = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+uint32(_consts[231])))
	if gP == 0 {
		goto aV
	}
	bL = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[216])))
	gR = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[232])))
	gS = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[233])))
	gT = m.Env.PyObject_SetAttr(m, gQ, gR, gS)
	a = m.M
	if gT < 0 {
		goto f
	}
aV:
	bM = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bM == 0 {
		goto f
	}
	gU = m.G1
	gV = m.Env.PyDict_GetItemString(m, bM, gU+18380)
	a = m.M
	if gV != 0 {
		goto aW
	}
	cX = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[216])))
	gX = m.Env.PyDict_SetItemString(m, bM, cX+18380, gW)
	a = m.M
	if gX < 0 {
		goto f
	}
aW:
	gY = Fn7058(m)
	a = m.M
	if gY < 0 {
		goto f
	}
	gZ = Fn7059(m)
	a = m.M
	if gZ < 0 {
		goto f
	}
	g0 = Fn7060(m)
	a = m.M
	if g0 < 0 {
		goto f
	}
	g1 = Fn7061(m)
	a = m.M
	if g1 < 0 {
		goto f
	}
	a7 = m.G1
	g2 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = g4
	bN = 0
	aA = 1
	g5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[237])))
	q = Fn7062(m, g5, e+48, 3, bN, bN)
	a = m.M
	if q != 0 {
		goto aX
	}
	c = aA
	d = 5
	goto a
f:
	f0 = 1
	c = f0
	d = f0
	goto a
aX:
	bO = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[236])))
	cZ = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[235])))
	an = 5
	c0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[234])))
	ao = Fn7063(m, q, c0)
	a = m.M
	if ao == 0 {
		be = an
		bf = bN
		bg = q
		goto i
	}
	c1 = 0
	g6 = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[217])))
	g8 = m.Env.PyDict_SetItem(m, g7, c0, ao)
	a = m.M
	if g8 < c1 {
		g = ao
		h = an
		i = c1
		j = q
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c2 {
		goto F
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c3
	if c3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
F:
	ap = Fn7063(m, q, cZ)
	a = m.M
	if ap == 0 {
		r = an
		s = q
		goto d
	}
	c4 = 0
	g9 = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+uint32(_consts[217])))
	hb = m.Env.PyDict_SetItem(m, ha, cZ, ap)
	a = m.M
	if hb < c4 {
		g = ap
		h = an
		i = c4
		j = q
		goto b
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c5 {
		goto G
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c6
	if c6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
G:
	aq = Fn7063(m, q, cY)
	a = m.M
	if aq == 0 {
		r = an
		s = q
		goto d
	}
	c7 = 0
	hc = m.G1
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+uint32(_consts[217])))
	he = m.Env.PyDict_SetItem(m, hd, cY, aq)
	a = m.M
	if he < c7 {
		g = aq
		h = an
		i = c7
		j = q
		goto b
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c8 {
		goto H
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c9
	if c9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
H:
	da = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < da {
		goto I
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = db
	if db != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
I:
	dc = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hf
	bP = 0
	hg = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[239])))
	Z = Fn7062(m, hg, e+48, 1, bP, bP)
	a = m.M
	if Z != 0 {
		goto aY
	}
	c = 1
	d = 7
	goto a
j:
	if al == 0 {
		goto o
	}
	fW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fW {
		goto o
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fX
	if fX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	if ak == 0 {
		c = aA
		d = aj
		goto a
	}
	fY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < fY {
		c = aA
		d = aj
		goto a
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = fZ
	if fZ != 0 {
		c = aA
		d = aj
		goto a
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	c = aA
	d = aj
	goto a
J:
	fU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < fU {
		aj = br
		ak = bs
		al = bu
		goto j
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = fV
	if fV != 0 {
		aj = br
		ak = bs
		al = bu
		goto j
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
	aj = br
	ak = bs
	al = bu
	goto j
k:
	if aX == 0 {
		aj = aV
		ak = aW
		al = aY
		goto j
	}
	br = aV
	bs = aW
	bt = aX
	bu = aY
	goto J
K:
	fS = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < fS {
		aV = bn
		aW = bo
		aX = bp
		aY = bq
		goto k
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = fT
	if fT != 0 {
		aV = bn
		aW = bo
		aX = bp
		aY = bq
		goto k
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	aV = bn
	aW = bo
	aX = bp
	aY = bq
	goto k
p:
	fQ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < fQ {
		goto L
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = fR
	if fR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
L:
	if bh == 0 {
		aV = bi
		aW = bj
		aX = bk
		aY = bl
		goto k
	}
	bm = bh
	bn = bi
	bo = bj
	bp = bk
	bq = bl
	goto K
e:
	fP = 0
	bh = fP
	bi = t
	bj = u
	aU = v
	bk = fP
	bl = w
	goto p
i:
	t = be
	u = bf
	v = bg
	w = 0
	goto e
b:
	fO = 0
	bh = g
	bi = h
	bj = i
	aU = j
	bk = fO
	bl = fO
	goto p
d:
	fN = 0
	t = r
	u = fN
	v = s
	w = fN
	goto e
aY:
	dd = 7
	hh = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[238])))
	ar = Fn7063(m, Z, de)
	a = m.M
	if ar == 0 {
		be = dd
		bf = bP
		bg = Z
		goto i
	}
	df = 0
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi)+uint32(_consts[217])))
	hk = m.Env.PyDict_SetItem(m, hj, de, ar)
	a = m.M
	if hk < df {
		g = ar
		h = dd
		i = df
		j = Z
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		goto M
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
M:
	di = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < di {
		goto N
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dj
	if dj != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
N:
	hl = m.G1
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+uint32(_consts[234])))
	A = Fn7064(m, hm)
	a = m.M
	if A == 0 {
		c = 1
		d = 9
		goto a
	}
	hn = m.G22
	if A == hn {
		goto O
	}
	ho = m.G21
	if A == ho {
		goto O
	}
	hp = m.G5
	if A != hp {
		goto aZ
	}
O:
	hq = m.G22
	dm = base.B2i32(A == hq)
a0:
	dn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < dn {
		goto P
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = do
	if do != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
P:
	if dm == 0 {
		goto l
	}
	bQ = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[241])))
	dp = 1
	ht = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[242])))
	aa = Fn7062(m, hs, e+48, dp, ht, dp)
	a = m.M
	if aa != 0 {
		goto a1
	}
	c = 1
	d = 10
	goto a
aZ:
	dk = 0
	dl = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if dk <= dl {
		dm = dl
		goto a0
	}
	t = 9
	u = dk
	v = A
	w = 0
	goto e
m:
	fM = 0
	bm = bb
	bn = bc
	bo = fM
	bp = bd
	bq = fM
	goto K
Q:
	bb = fK
	bc = fL
	bd = 0
	goto m
c:
	fJ = 0
	bh = fJ
	bi = k
	bj = l
	aU = n
	bk = o
	bl = fJ
	goto p
l:
	bT = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[217])))
	ie = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[243])))
	ig = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[244])))
	ih = m.Env.PyDict_SetItem(m, id, ie, ig)
	a = m.M
	if 0 <= ih {
		goto a2
	}
	c = 1
	d = 22
	goto a
a1:
	dq = 10
	hu = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[240])))
	as = Fn7063(m, aa, dr)
	a = m.M
	if as == 0 {
		r = dq
		s = aa
		goto d
	}
	ds = 0
	hv = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[217])))
	hx = m.Env.PyDict_SetItem(m, hw, dr, as)
	a = m.M
	if hx < ds {
		g = as
		h = dq
		i = ds
		j = aa
		goto b
	}
	dt = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < dt {
		goto R
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = du
	if du != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
R:
	dv = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dv {
		goto S
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dw
	if dw != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
S:
	bR = m.G1
	kI = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[245])))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = kI
	hy = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[246])))
	hz = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[247])))
	B = Fn7062(m, hy, e+48, 2, hz, 1)
	a = m.M
	if B == 0 {
		c = 1
		d = 11
		goto a
	}
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[248])))
	a8 = 11
	dz = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[245])))
	at = Fn7063(m, B, dz)
	a = m.M
	if at == 0 {
		r = a8
		s = B
		goto d
	}
	dA = 0
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[217])))
	hC = m.Env.PyDict_SetItem(m, hB, dz, at)
	a = m.M
	if hC < dA {
		g = at
		h = a8
		i = dA
		j = B
		goto b
	}
	dB = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dB {
		goto T
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = dC
	if dC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
T:
	au = Fn7063(m, B, dy)
	a = m.M
	if au == 0 {
		r = a8
		s = B
		goto d
	}
	dD = 0
	hD = m.G1
	hE = *(*int32)(unsafe.Add(a, uint32(hD)+uint32(_consts[217])))
	hF = m.Env.PyDict_SetItem(m, hE, dy, au)
	a = m.M
	if hF < dD {
		g = au
		h = a8
		i = dD
		j = B
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dE {
		goto U
	}
	dF = dE + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dF
	if dF != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
U:
	dG = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < dG {
		goto V
	}
	dH = dG + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dH
	if dH != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	hG = m.G1
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[238])))
	P = Fn7064(m, hH)
	a = m.M
	if P == 0 {
		c = 1
		d = 14
		goto a
	}
	hI = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[249])))
	hJ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(hJ)+72))
	if dJ == 0 {
		goto a3
	}
	hK = m.T0[dJ].(func(*base.Module, int32, int32) int32)(m, P, dI)
	a = m.M
	C = hK
a4:
	if C != 0 {
		goto a5
	}
	dK = 0
	t = 14
	u = dK
	v = P
	w = dK
	goto e
a3:
	hL = m.Env.PyObject_GetAttr(m, P, dI)
	a = m.M
	C = hL
	goto a4
a5:
	dL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dL {
		goto W
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dM
	if dM != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
W:
	hM = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+uint32(_consts[238])))
	Q = Fn7064(m, hN)
	a = m.M
	if Q == 0 {
		fK = C
		fL = 15
		goto Q
	}
	hO = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[250])))
	hP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(hP)+72))
	if dO == 0 {
		goto a6
	}
	hQ = m.T0[dO].(func(*base.Module, int32, int32) int32)(m, Q, dN)
	a = m.M
	ab = hQ
a7:
	if ab != 0 {
		goto a8
	}
	g = C
	h = 15
	i = 0
	j = Q
	goto b
a6:
	hR = m.Env.PyObject_GetAttr(m, Q, dN)
	a = m.M
	ab = hR
	goto a7
a8:
	dP = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dP {
		goto X
	}
	dQ = dP + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dQ
	if dQ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
X:
	R = Fn7065(m, C, ab)
	a = m.M
	if R == 0 {
		bb = C
		bc = 15
		bd = ab
		goto m
	}
	dR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < dR {
		goto Y
	}
	dS = dR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dS
	if dS != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Y:
	dT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dT {
		goto Z
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dU
	if dU != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
Z:
	a9 = 0
	bS = 16
	hS = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(hS)+uint32(_consts[238])))
	S = Fn7064(m, hT)
	a = m.M
	if S == a9 {
		be = bS
		bf = a9
		bg = R
		goto i
	}
	hU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(hU)+uint32(_consts[251])))
	hV = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(hV)+72))
	if dW == 0 {
		goto a9
	}
	hW = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, S, dV)
	a = m.M
	ac = hW
ba:
	if ac == 0 {
		k = bS
		l = a9
		n = R
		o = S
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < dX {
		goto aa
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = dY
	if dY != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aa:
	T = Fn7065(m, R, ac)
	a = m.M
	if T == 0 {
		g = ac
		h = bS
		i = a9
		j = R
		goto b
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < dZ {
		goto ab
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = d0
	if d0 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ab:
	d1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < d1 {
		goto ac
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = d2
	if d2 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ac:
	hY = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[238])))
	U = Fn7064(m, hZ)
	a = m.M
	if U != 0 {
		goto bb
	}
	d3 = 0
	br = 17
	bs = d3
	bt = T
	bu = d3
	goto J
a9:
	hX = m.Env.PyObject_GetAttr(m, S, dV)
	a = m.M
	ac = hX
	goto ba
bb:
	h0 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(h0)+uint32(_consts[252])))
	h1 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(h1)+72))
	if d5 == 0 {
		goto bc
	}
	h2 = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, U, d4)
	a = m.M
	ad = h2
bd:
	if ad != 0 {
		goto be
	}
	bb = U
	bc = 17
	bd = T
	goto m
bc:
	h3 = m.Env.PyObject_GetAttr(m, U, d4)
	a = m.M
	ad = h3
	goto bd
be:
	d6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < d6 {
		goto ad
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = d7
	if d7 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ad:
	V = Fn7065(m, T, ad)
	a = m.M
	if V == 0 {
		k = 17
		l = 0
		n = ad
		o = T
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < d8 {
		goto ae
	}
	d9 = d8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = d9
	if d9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ae:
	ea = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ea {
		goto af
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = eb
	if eb != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
af:
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[238])))
	W = Fn7064(m, h5)
	a = m.M
	if W == 0 {
		fK = V
		fL = 18
		goto Q
	}
	h6 = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[253])))
	h7 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if ed == 0 {
		goto bf
	}
	h8 = m.T0[ed].(func(*base.Module, int32, int32) int32)(m, W, ec)
	a = m.M
	ae = h8
bg:
	if ae != 0 {
		goto bh
	}
	g = V
	h = 18
	i = 0
	j = W
	goto b
bf:
	h9 = m.Env.PyObject_GetAttr(m, W, ec)
	a = m.M
	ae = h9
	goto bg
bh:
	ee = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ee {
		goto ag
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ef
	if ef != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ag:
	av = Fn7065(m, V, ae)
	a = m.M
	if av == 0 {
		bb = V
		bc = 18
		bd = ae
		goto m
	}
	eg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < eg {
		goto ah
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = eh
	if eh != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ah:
	ei = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ei {
		goto ai
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ej
	if ej != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ai:
	ek = 0
	el = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[217])))
	ib = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[254])))
	ic = m.Env.PyDict_SetItem(m, ia, ib, av)
	a = m.M
	if !(ek <= ic) {
		t = 13
		u = ek
		v = av
		w = 0
		goto e
	}
	em = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < em {
		goto l
	}
	en = em + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = en
	if en != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto l
a2:
	bU = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[255])))
	ij = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[256])))
	ik = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[257])))
	f = Fn7066(m, ii, ij, ik)
	a = m.M
	if f == 0 {
		c = 1
		d = 25
		goto a
	}
	aB = 25
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		r = aB
		s = f
		goto d
	}
	eo = 0
	ep = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[258])))
	im = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[245])))
	in = m.Env.PyDict_SetItem(m, D, il, im)
	a = m.M
	if in < eo {
		k = aB
		l = eo
		n = f
		o = D
		goto c
	}
	io = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ip = m.G9
	iq = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[259])))
	if io != ip {
		goto bi
	}
	ir = m.Env.PyDict_SetItem(m, f, eq, D)
	a = m.M
	er = ir
bj:
	es = 0
	if er < es {
		k = aB
		l = es
		n = f
		o = D
		goto c
	}
	et = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < et {
		goto aj
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = eu
	if eu != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
aj:
	E = m.Env.PyDict_New(m)
	a = m.M
	if E != 0 {
		goto bk
	}
	ev = 0
	t = 34
	u = ev
	v = f
	w = ev
	goto e
bi:
	is = m.Env.PyObject_SetItem(m, f, eq, D)
	a = m.M
	er = is
	goto bj
bk:
	ew = 0
	ex = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[238])))
	iu = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[254])))
	iv = m.Env.PyDict_SetItem(m, E, it, iu)
	a = m.M
	if iv < ew {
		b4 = ew
		goto q
	}
	bV = 0
	ey = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[260])))
	ix = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[248])))
	iy = m.Env.PyDict_SetItem(m, E, iw, ix)
	a = m.M
	if iy < bV {
		b4 = bV
		goto q
	}
	aC = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[261])))
	iA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[256])))
	iB = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[217])))
	iC = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[262])))
	F = Fn7067(m, aC+832528, iz, iA, iB, iC)
	a = m.M
	if F == 0 {
		b4 = bV
		goto q
	}
	iD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+76)) = E
	aD = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aD {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD + 1
	if aD == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	iE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iF = m.G9
	iG = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[263])))
	if iE != iF {
		goto bl
	}
	iH = m.Env.PyDict_SetItem(m, f, ez, F)
	a = m.M
	eA = iH
bm:
	eB = 0
	if eB <= eA {
		goto bn
	}
	g = F
	h = 34
	i = eB
	j = f
	goto b
q:
	k = 34
	l = b4
	n = f
	o = E
	goto c
bl:
	iI = m.Env.PyObject_SetItem(m, f, ez, F)
	a = m.M
	eA = iI
	goto bm
bn:
	eC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < eC {
		goto ak
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = eD
	if eD != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ak:
	G = m.Env.PyDict_New(m)
	a = m.M
	if G == 0 {
		eE = 0
		t = 50
		u = eE
		v = f
		w = eE
		goto e
	}
	eF = 0
	eG = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[264])))
	iK = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[248])))
	iL = m.Env.PyDict_SetItem(m, G, iJ, iK)
	a = m.M
	if iL < eF {
		b3 = eF
		goto s
	}
	bW = 0
	eH = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[260])))
	iN = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[248])))
	iO = m.Env.PyDict_SetItem(m, G, iM, iN)
	a = m.M
	if iO < bW {
		b3 = bW
		goto s
	}
	aE = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[265])))
	iQ = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[256])))
	iR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[217])))
	iS = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[266])))
	H = Fn7067(m, aE+832544, iP, iQ, iR, iS)
	a = m.M
	if H == 0 {
		b3 = bW
		goto s
	}
	iT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+76)) = G
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aF {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF + 1
	if aF == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	iU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iV = m.G9
	iW = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[267])))
	if iU != iV {
		goto bo
	}
	iX = m.Env.PyDict_SetItem(m, f, eI, H)
	a = m.M
	eJ = iX
bp:
	eK = 0
	if eK <= eJ {
		goto bq
	}
	k = 50
	l = eK
	n = f
	o = H
	goto c
s:
	g = G
	h = 50
	i = b3
	j = f
	goto b
bo:
	iY = m.Env.PyObject_SetItem(m, f, eI, H)
	a = m.M
	eJ = iY
	goto bp
bq:
	eL = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < eL {
		goto al
	}
	eM = eL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = eM
	if eM != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
al:
	eN = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[255])))
	i0 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[220])))
	af = Fn7068(m, iZ, i0, f)
	a = m.M
	if af == 0 {
		r = aB
		s = f
		goto d
	}
	i1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, af)
	a = m.M
	eO = 0
	eP = m.G1
	i2 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[217])))
	i3 = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[255])))
	i4 = m.Env.PyDict_SetItem(m, i2, i3, af)
	a = m.M
	if i4 < eO {
		k = aB
		l = eO
		n = f
		o = af
		goto c
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < eQ {
		goto am
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = eR
	if eR != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
am:
	eS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eS {
		goto an
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eT
	if eT != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
an:
	bX = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[268])))
	i6 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[256])))
	i7 = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[269])))
	b = Fn7066(m, i5, i6, i7)
	a = m.M
	if b == 0 {
		c = 1
		d = 67
		goto a
	}
	aG = 70
	x = m.Env.PyDict_New(m)
	a = m.M
	if x == 0 {
		r = aG
		s = b
		goto d
	}
	eU = 0
	eV = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[270])))
	i9 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[235])))
	ja = m.Env.PyDict_SetItem(m, x, i8, i9)
	a = m.M
	if ja < eU {
		k = aG
		l = eU
		n = b
		o = x
		goto c
	}
	bY = 0
	eW = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[260])))
	jc = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[271])))
	jd = m.Env.PyDict_SetItem(m, x, jb, jc)
	a = m.M
	if jd < bY {
		k = aG
		l = bY
		n = b
		o = x
		goto c
	}
	aH = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[272])))
	jf = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[256])))
	jg = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[217])))
	jh = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[273])))
	I = Fn7067(m, aH+832560, je, jf, jg, jh)
	a = m.M
	if I == 0 {
		k = aG
		l = bY
		n = b
		o = x
		goto c
	}
	ji = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+76)) = x
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI + 1
	if aI == 1073741823 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	jj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jk = m.G9
	jl = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[263])))
	if jj != jk {
		goto br
	}
	jm = m.Env.PyDict_SetItem(m, b, eX, I)
	a = m.M
	eY = jm
bs:
	eZ = 0
	if eY < eZ {
		g = I
		h = aG
		i = eZ
		j = b
		goto b
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < e0 {
		goto ao
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = e1
	if e1 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
ao:
	aJ = 85
	y = m.Env.PyDict_New(m)
	a = m.M
	if y == 0 {
		r = aJ
		s = b
		goto d
	}
	e2 = 0
	e3 = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[270])))
	jp = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[235])))
	jq = m.Env.PyDict_SetItem(m, y, jo, jp)
	a = m.M
	if jq < e2 {
		g = y
		h = aJ
		i = e2
		j = b
		goto b
	}
	bZ = 0
	e4 = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[260])))
	js = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[271])))
	jt = m.Env.PyDict_SetItem(m, y, jr, js)
	a = m.M
	if jt < bZ {
		g = y
		h = aJ
		i = bZ
		j = b
		goto b
	}
	aK = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[274])))
	jv = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[256])))
	jw = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[217])))
	jx = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[275])))
	J = Fn7067(m, aK+832576, ju, jv, jw, jx)
	a = m.M
	if J == 0 {
		g = y
		h = aJ
		i = bZ
		j = b
		goto b
	}
	jy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+76)) = y
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	if aL == 1073741823 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jA = m.G9
	jB = m.G1
	e5 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[276])))
	if jz != jA {
		goto bt
	}
	jC = m.Env.PyDict_SetItem(m, b, e5, J)
	a = m.M
	e6 = jC
bu:
	e7 = 0
	if e6 < e7 {
		k = aJ
		l = e7
		n = b
		o = J
		goto c
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e8 {
		goto ap
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e9
	if e9 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ap:
	aM = 100
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		r = aM
		s = b
		goto d
	}
	fa = 0
	fb = m.G1
	jE = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[277])))
	jF = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[271])))
	jG = m.Env.PyDict_SetItem(m, z, jE, jF)
	a = m.M
	if jG < fa {
		k = aM
		l = fa
		n = b
		o = z
		goto c
	}
	b0 = 0
	fc = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[260])))
	jI = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[271])))
	jJ = m.Env.PyDict_SetItem(m, z, jH, jI)
	a = m.M
	if jJ < b0 {
		k = aM
		l = b0
		n = b
		o = z
		goto c
	}
	aN = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[278])))
	jL = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[256])))
	jM = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[217])))
	jN = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[279])))
	K = Fn7067(m, aN+832592, jK, jL, jM, jN)
	a = m.M
	if K == 0 {
		k = aM
		l = b0
		n = b
		o = z
		goto c
	}
	jO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+76)) = z
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aO + 1
	if aO == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jQ = m.G9
	jR = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[267])))
	if jP != jQ {
		goto bv
	}
	jS = m.Env.PyDict_SetItem(m, b, fd, K)
	a = m.M
	fe = jS
bw:
	ff = 0
	if fe < ff {
		g = K
		h = aM
		i = ff
		j = b
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fg {
		goto aq
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fh
	if fh != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aq:
	aP = 116
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		r = aP
		s = b
		goto d
	}
	b1 = 0
	fi = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[260])))
	jV = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[280])))
	jW = m.Env.PyDict_SetItem(m, L, jU, jV)
	a = m.M
	if jW < b1 {
		t = aP
		u = b1
		v = b
		w = L
		goto e
	}
	aQ = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[281])))
	jY = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[256])))
	jZ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[217])))
	j0 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[282])))
	ag = Fn7067(m, aQ+832608, jX, jY, jZ, j0)
	a = m.M
	if ag == 0 {
		t = aP
		u = b1
		v = b
		w = L
		goto e
	}
	j1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = L
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aR {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aR + 1
	if aR == 1073741823 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
x:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = fj
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = ag
	ah = Fn7069(m, j3, e+52, -2147483647)
	a = m.M
	fk = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < fk {
		goto ar
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = fl
	if fl != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ar:
	if ah == 0 {
		be = aP
		bf = fj
		bg = b
		goto i
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j5 = m.G9
	j6 = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[284])))
	if j4 != j5 {
		goto bx
	}
	j7 = m.Env.PyDict_SetItem(m, b, fm, ah)
	a = m.M
	fn = j7
by:
	fo = 0
	if fn < fo {
		g = ah
		h = aP
		i = fo
		j = b
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < fp {
		goto as
	}
	fq = fp + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = fq
	if fq != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
as:
	ba = 121
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		r = ba
		s = b
		goto d
	}
	b2 = 0
	fr = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[260])))
	ka = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[240])))
	kb = m.Env.PyDict_SetItem(m, N, j9, ka)
	a = m.M
	if kb < b2 {
		g = N
		h = ba
		i = b2
		j = b
		goto b
	}
	aS = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[285])))
	kd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[256])))
	ke = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[217])))
	kf = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[286])))
	O = Fn7067(m, aS+832624, kc, kd, ke, kf)
	a = m.M
	if O == 0 {
		g = N
		h = ba
		i = b2
		j = b
		goto b
	}
	kg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = N
	aT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aT {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aT + 1
	if aT == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
y:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ki = m.G9
	kj = m.G1
	fs = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[287])))
	if kh != ki {
		goto bz
	}
	kk = m.Env.PyDict_SetItem(m, b, fs, O)
	a = m.M
	ft = kk
bA:
	fu = 0
	if fu <= ft {
		goto bB
	}
	t = ba
	u = O
	v = b
	w = fu
	goto e
br:
	jn = m.Env.PyObject_SetItem(m, b, eX, I)
	a = m.M
	eY = jn
	goto bs
bt:
	jD = m.Env.PyObject_SetItem(m, b, e5, J)
	a = m.M
	e6 = jD
	goto bu
bv:
	jT = m.Env.PyObject_SetItem(m, b, fd, K)
	a = m.M
	fe = jT
	goto bw
bx:
	j8 = m.Env.PyObject_SetItem(m, b, fm, ah)
	a = m.M
	fn = j8
	goto by
bz:
	kl = m.Env.PyObject_SetItem(m, b, fs, O)
	a = m.M
	ft = kl
	goto bA
bB:
	fv = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fv {
		goto at
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fw
	if fw != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
at:
	fx = 67
	fy = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[268])))
	kn = *(*int32)(unsafe.Add(a, uint32(fy)+uint32(_consts[220])))
	ai = Fn7068(m, km, kn, b)
	a = m.M
	if ai == 0 {
		r = fx
		s = b
		goto d
	}
	ko = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	fz = 0
	fA = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[217])))
	kq = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[268])))
	kr = m.Env.PyDict_SetItem(m, kp, kq, ai)
	a = m.M
	if kr < fz {
		t = fx
		u = ai
		v = b
		w = fz
		goto e
	}
	fB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < fB {
		goto au
	}
	fC = fB + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = fC
	if fC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
au:
	fD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < fD {
		goto av
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = fE
	if fE != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
av:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		goto f
	}
	fF = 0
	fG = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[217])))
	kt = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[288])))
	ku = m.Env.PyDict_SetItem(m, ks, kt, aw)
	a = m.M
	if !(fF <= ku) {
		t = 1
		u = fF
		v = aw
		w = 0
		goto e
	}
	fH = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fH {
		goto g
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fI
	if fI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto g
aA:
	kC = m.Env.PyErr_Occurred(m)
	a = m.M
	if kC != 0 {
		goto g
	}
	kD = m.G1
	kE = m.G3
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	m.Env.PyErr_SetString(m, kF, kD+18375)
	a = m.M
	goto g
aC:
	gb = 0
	goto aD
}
