//go:build !arm64 && !amd64

package p12

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p11"
	"unsafe"
)

func Fn230(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+768800)
	return b
}
func Fn1589(m *base.Module, l0 int32) int32 {
	a := m.M
	var Vm, b, Vn, rT, Vo, Vp, Vq, rU, rV, kK, nz, rW, rX, rY, rZ, r0 int32
	var r1, nA, Vr, Vs, Vt, Vu, nB, r2, nC, r3, Vv, r4, nD, Vw, r5, Vx int32
	var r6, r7, r8, r9, sa, sb, sc, nE, bJ, h7, sd, se, nF, Vy, Vz, gg int32
	var kL, eP, VA, VB, sf, sg, VC, sh, si, nG, h8, VD, VE, nH, kM, nI int32
	var nJ, kN, kO, nK, nL, kP, nM, VF, VG, sj, sk, kQ, VH, kR, sl, sm int32
	var VI, sn, so, nN, kS, sp, sq, sr, nO, nP, ss, st, su, sv, sw, nQ int32
	var sx, sy, VJ, VK, VL, sz, VM, sA, VN, VO, sB, h9, sC, sD, sE, sF int32
	var VP, VQ, sG, VR, VS, nR, VT, sH, VU, VV, VW, nS, VX, VY, VZ, V0 int32
	var nT, V1, V2, sI, V3, V4, V5, V6, V7, V8, V9, Wa, nU, Wb, Wc, gh int32
	var Wd, cO, sJ, sK, kT, sL, gi, sM, We, Wf, Wg, sN, sO, gj, Wh, Wi int32
	var Wj, sP, sQ, sR, sS, ia, Wk, Wl, Wm, Wn, Wo, aZ, kU, sT, sU, sV int32
	var dO, sW, gk, sX, Wp, Wq, Wr, sY, sZ, gl, s0, Ws, Wt, Wu, s1, s2 int32
	var gm, s3, Wv, Ww, Wx, s4, s5, gn, Wy, Wz, WA, s6, s7, s8, s9, ta int32
	var WB, WC, eQ, tb, WD, tc, gp, WE, WF, WG, td, te, tf, tg, th, WH int32
	var WI, eR, ti, WJ, tj, gq, WK, WL, WM, eS, tk, tl, tm, tn, to, WN int32
	var WO, eT, tp, WP, WQ, gr, tq, WR, WS, WT, eU, tr, ts, tt, tu, nV int32
	var WU, WV, WW, cP, tv, tw, kV, tx, gs, ty, WX, WY, WZ, tz, tA, gt int32
	var W0, W1, W2, eV, tB, tC, tD, tE, tF, W3, W4, eW, tG, W5, tH, gu int32
	var W6, W7, W8, eX, tI, tJ, tK, tL, tM, W9, Xa, eY, tN, Xb, tO, gv int32
	var Xc, Xd, Xe, eZ, tP, tQ, tR, tS, tT, Xf, Xg, e0, tU, Xh, tV, gw int32
	var Xi, Xj, Xk, e1, tW, tX, tY, tZ, t0, Xl, Xm, e2, t1, Xn, t2, gx int32
	var Xo, Xp, Xq, e3, t3, t4, t5, t6, t7, Xr, Xs, e4, t8, Xt, t9, gy int32
	var Xu, Xv, Xw, e5, ua, ub, uc, ud, Xx, Xy, gz, Xz, XA, ib, ue, gA int32
	var uf, ug, uh, ui, uj, uk, XB, XC, XD, ul, um, XE, XF, ic, un, XG int32
	var XH, gB, uo, up, uq, ur, XI, XJ, XK, us, ut, XL, XM, id, uu, XN int32
	var XO, gC, uv, uw, ux, uy, XP, XQ, XR, uz, uA, nW, nX, XS, uB, XT int32
	var W, dP, uC, uD, XU, XV, XW, XX, XY, XZ, uE, X0, X1, uF, uG, uH int32
	var uI, X2, X3, X4, uJ, X5, X6, X7, X8, uK, kW, uL, X9, Ya, Yb, ch int32
	var Yc, kX, Yd, Ye, gD, Yf, kY, Yg, e6, uM, ie, uN, uO, uP, uQ, nY int32
	var gE, uR, uS, kZ, uT, uU, Yh, Yi, Yj, ig, uV, uW, uX, uY, uZ, u0 int32
	var Yk, Yl, gF, nZ, u1, at, u2, u3, u4, P, gG, u5, u6, a0, u7, u8 int32
	var u9, Ym, F, n0, va, Yn, Yo, vb, vc, da, vd, ve, Yp, Yq, Yr, Ys int32
	var Yt, Yu, vf, Yv, Yw, vg, vh, vi, vj, Yx, Yy, Yz, vk, YA, YB, YC int32
	var YD, vl, k0, YE, YF, ci, YG, k1, YH, YI, gH, YJ, n1, YK, e7, vm int32
	var ih, vn, vo, vp, vq, n2, gI, vr, vs, vt, vu, YL, YM, YN, k2, vv int32
	var vw, vx, vy, vz, vA, vB, vC, vD, vE, db, vF, YO, YP, YQ, vG, YR int32
	var YS, YT, ii, vH, YU, YV, YW, YX, dQ, YY, ij, vI, vJ, YZ, Y0, Y1 int32
	var vK, vL, cj, vM, n3, vN, Y2, Y3, Y4, vO, vP, Y5, Y6, Y7, ik, vQ int32
	var Y8, Y9, Za, Zb, dR, Zc, il, vR, vS, Zd, Ze, Zf, vT, vU, dc, vV int32
	var Zg, Zh, Zi, vW, Zj, Zk, Zl, im, vX, Zm, Zn, Zo, Zp, dd, Zq, Zr int32
	var n4, vY, in, vZ, v0, Zs, Zt, Zu, v1, v2, ck, v3, v4, v5, Zv, Zw int32
	var Zx, v6, v7, Zy, Zz, ZA, v8, v9, ZB, ZC, ZD, io, wa, ZE, ZF, ZG int32
	var ZH, de, ZI, ZJ, n5, wb, ip, wc, wd, ZK, ZL, ZM, we, wf, wg, k3 int32
	var ZN, wh, ZO, ZP, X, df, wi, wj, wk, ZQ, ZR, ZS, ZT, ZU, ZV, wl int32
	var ZW, ZX, wm, wn, wo, wp, ZY, ZZ, wq, wr, ws, Z0, Z1, wt, n6, wu int32
	var Z2, Z3, Z4, cQ, Z5, n7, Z6, Z7, gJ, Z8, n8, Z9, e8, wv, iq, ww int32
	var wx, wy, wz, wA, wB, n9, gK, wC, wD, wE, wF, aaa, aab, aac, wG, wH int32
	var wI, wJ, wK, wL, aad, aae, gL, oa, ob, aaf, aag, e9, wM, gM, wN, wO int32
	var wP, wQ, wR, oc, od, wS, aah, aai, aaj, wT, wU, aak, aal, cR, aam, aan int32
	var gN, dS, wV, wW, aao, aap, fa, wX, aaq, aar, gO, wY, wZ, k4, gP, w0 int32
	var w1, w2, w3, w4, gQ, w5, w6, w7, w8, w9, bK, xa, xb, xc, xd, aas int32
	var aat, cl, gR, aau, aav, fb, aaw, aax, gS, xe, fc, xf, xg, xh, xi, aay int32
	var aaz, gT, k5, aaA, gU, ir, xj, xk, xl, xm, gV, gW, xn, xo, xp, xq int32
	var gX, xr, xs, xt, xu, oe, xv, aaB, aaC, aaD, xw, xx, aaE, aaF, gY, a1 int32
	var xy, xz, xA, of, I, xB, xC, au, og, xD, aaG, aaH, A, xE, aaI, aaJ int32
	var xF, xG, xH, is, aaK, aaL, fd, xI, bV, xJ, xK, xL, aaM, aaN, aaO, xM int32
	var xN, aaP, aaQ, aaR, xO, xP, aaS, aaT, aaU, xQ, xR, aaV, aaW, aaX, xS, it int32
	var aaY, aaZ, aa0, aa1, dT, oh, aa2, aa3, oi, xT, iu, xU, fe, xV, xW, xX int32
	var xY, aa4, aa5, aa6, xZ, aa7, aa8, x0, x1, x2, k6, cm, x3, x4, aa9, aba int32
	var abb, x5, x6, abc, abd, abe, x7, x8, abf, abg, abh, oj, x9, abi, abj, abk int32
	var iv, abl, abm, abn, abo, ff, abp, iw, ok, abq, abr, fg, ya, yb, abs, abt int32
	var abu, yc, abv, abw, yd, ix, ye, yf, yg, abx, aby, fh, abz, yh, abA, abB int32
	var abC, yi, yj, yk, yl, ym, yn, yo, yp, abD, abE, dg, abF, abG, fi, abH int32
	var abI, gZ, g0, yq, yr, ys, yt, av, yu, yv, yw, yx, yy, k7, q, fj int32
	var yz, yA, y, yB, yC, yD, abJ, p, g1, abK, abL, yE, yF, bW, yG, k8 int32
	var abM, abN, abO, abP, bw, yH, abQ, abR, abS, yI, abT, abU, abV, yJ, abW, abX int32
	var abY, yK, abZ, ab0, ab1, yL, ab2, ab3, ab4, iy, ab5, ab6, ab7, ab8, cn, k9 int32
	var ab9, aca, ol, yM, yN, yO, yP, yQ, yR, yS, acb, acc, acd, yT, ace, acf int32
	var yU, yV, yW, yX, om, dh, yY, acg, ach, aci, yZ, acj, ack, acl, iz, y0 int32
	var acm, acn, aco, acp, di, acq, iA, acr, acs, act, y1, acu, acv, y2, y3, y4 int32
	var acw, acx, dU, y5, on, cS, y6, acy, acz, acA, y7, acB, acC, acD, iB, acE int32
	var acF, acG, acH, fk, y8, acI, iC, y9, fl, za, zb, zc, zd, ze, acJ, acK int32
	var acL, zf, acM, acN, zg, zh, zi, zj, acO, acP, fm, acQ, zk, acR, acS, acT int32
	var zl, zm, zn, zo, zp, zq, zr, zs, acU, acV, fn, acW, acX, g2, zt, g3 int32
	var zu, zv, zw, zx, a2, zy, zz, zA, la, Q, zB, zC, a3, zD, zE, acY int32
	var zF, Y, acZ, ac0, zG, zH, zI, bX, co, oo, ac1, ac2, ac3, ac4, bl, zJ int32
	var ac5, ac6, ac7, zK, ac8, ac9, ada, zL, adb, adc, add, zM, ade, adf, adg, zN int32
	var adh, adi, adj, zO, adk, adl, adm, iD, adn, ado, adp, adq, bY, adr, ads, adt int32
	var op, zP, zQ, zR, zS, zT, zU, zV, adu, adv, adw, zW, adx, ady, zX, zY int32
	var zZ, z0, adz, adA, dV, adB, z1, z2, z3, z4, adC, adD, adE, z5, z6, z7 int32
	var z8, z9, Aa, Ab, Ac, adF, adG, g4, aw, g5, Ad, Ae, Af, bL, iE, Ag int32
	var Ah, cT, lb, oq, Ai, adH, adI, dj, adJ, adK, Aj, Ak, adL, adM, fo, Al int32
	var adN, Am, adO, adP, adQ, or, An, Ao, Ap, Aq, Ar, As, At, Au, adR, adS int32
	var g6, a4, Av, Aw, Ax, lc, J, ld, Ay, Az, ax, os, AA, adT, adU, R int32
	var adV, adW, AB, AC, AD, bM, adX, adY, dk, le, bx, AE, AF, AG, adZ, ad0 int32
	var ad1, AH, AI, ad2, ad3, ad4, AJ, AK, ad5, ad6, ad7, AL, AM, ad8, ad9, aea int32
	var AN, AO, aeb, aec, aed, AP, iF, aee, aef, aeg, aeh, dl, AQ, aei, aej, aek int32
	var ot, AR, iG, AS, fp, AT, AU, AV, AW, ael, aem, aen, AX, aeo, aep, AY int32
	var AZ, A0, A1, aeq, aer, dW, aes, A2, A3, A4, A5, aet, aeu, aev, A6, A7 int32
	var A8, A9, Ba, Bb, Bc, Bd, aew, aex, g7, bm, Be, Bf, Bg, a5, Bh, Bi int32
	var Bj, by, ou, Bk, aey, aez, a6, Bl, ov, Bm, aeA, aeB, Bn, Bo, aeC, aeD int32
	var dX, ow, bZ, ox, Bp, Bq, aeE, aeF, aeG, Br, Bs, aeH, aeI, aeJ, Bt, Bu int32
	var aeK, aeL, aeM, Bv, Bw, aeN, aeO, aeP, iH, aeQ, aeR, aeS, aeT, dY, Bx, aeU int32
	var aeV, oy, By, iI, Bz, fq, BA, BB, BC, BD, BE, aeW, aeX, aeY, BF, aeZ int32
	var ae0, BG, BH, BI, BJ, ae1, ae2, fr, ae3, BK, ae4, ae5, ae6, BL, BM, BN int32
	var BO, BP, BQ, BR, BS, ae7, ae8, g8, a7, BT, BU, BV, BW, ay, BX, BY int32
	var Z, BZ, oz, B0, ae9, afa, z, B1, B2, afb, afc, B3, B4, oA, bn, b0 int32
	var B5, B6, B7, afd, afe, aff, B8, B9, afg, afh, afi, Ca, Cb, afj, afk, afl int32
	var Cc, Cd, afm, afn, afo, iJ, afp, afq, afr, afs, cp, lf, aft, afu, afv, oB int32
	var Ce, iK, afw, afx, afy, Cf, afz, afA, Cg, Ch, Ci, Cj, Ck, cq, Cl, afB int32
	var afC, afD, Cm, afE, afF, afG, Cn, afH, afI, afJ, Co, afK, afL, afM, iL, Cp int32
	var afN, afO, afP, afQ, cr, afR, afS, afT, oC, Cq, iM, afU, afV, afW, Cr, afX int32
	var afY, Cs, Ct, oD, Cu, Cv, afZ, af0, dZ, lg, lh, li, lj, oE, af1, Cw int32
	var Cx, Cy, Cz, af2, af3, af4, CA, CB, CC, CD, CE, CF, CG, CH, af5, af6 int32
	var g9, af7, af8, ha, CI, fs, CJ, CK, CL, CM, af9, aga, hb, a8, CN, CO int32
	var CP, CQ, CR, oF, K, CS, CT, az, CU, CV, agb, B, CW, CX, agc, agd int32
	var CY, CZ, ft, bo, C0, C1, age, agf, agg, C2, C3, agh, agi, agj, C4, C5 int32
	var agk, agl, agm, C6, C7, agn, ago, agp, oG, iN, agq, agr, ags, agt, cU, agu int32
	var agv, oH, C8, iO, agw, agx, agy, C9, agz, agA, Da, Db, lk, Dc, Dd, oI int32
	var dm, De, Df, agB, agC, agD, Dg, Dh, agE, agF, agG, oJ, iP, agH, agI, agJ int32
	var agK, dn, agL, iQ, agM, agN, agO, Di, agP, agQ, Dj, Dk, Dl, Dm, agR, agS int32
	var fu, agT, Dn, agU, agV, agW, Do, Dp, Dq, Dr, Ds, Dt, Du, Dv, agX, agY int32
	var hc, aA, Dw, Dx, Dy, aa, Dz, DA, DB, bp, DC, oK, DD, agZ, ag0, aB int32
	var iR, DE, ag1, ag2, DF, DG, DH, iS, ag3, ag4, fv, DI, cs, DJ, DK, ag5 int32
	var ag6, ag7, DL, DM, ag8, ag9, aha, DN, DO, ahb, ahc, ahd, DP, DQ, ahe, ahf int32
	var ahg, oL, iT, ahh, ahi, ahj, ahk, d0, ahl, ahm, oM, DR, iU, DS, fw, DT int32
	var DU, DV, DW, ahn, aho, ahp, DX, ahq, ahr, DY, iV, DZ, D0, ahs, aht, fx int32
	var ahu, D1, ahv, ahw, ahx, iW, D2, D3, D4, D5, D6, D7, D8, D9, ahy, ahz int32
	var hd, oN, Ea, aC, Eb, Ec, Ed, L, he, Ee, Ef, aD, iX, oO, Eg, ahA int32
	var ahB, C, Eh, ahC, ahD, Ei, Ej, ll, bz, ct, Ek, El, ahE, ahF, ahG, Em int32
	var En, ahH, ahI, ahJ, Eo, Ep, ahK, ahL, ahM, Eq, Er, ahN, ahO, ahP, oP, iY int32
	var ahQ, ahR, ahS, ahT, cu, ahU, ahV, ahW, oQ, Es, iZ, ahX, ahY, ahZ, Et, ah0 int32
	var ah1, Eu, Ev, Ew, cv, Ex, Ey, ah2, ah3, ah4, Ez, EA, ah5, ah6, ah7, EB int32
	var EC, ah8, ah9, aia, ED, EE, aib, aic, aid, oR, i0, aie, aif, aig, aih, cw int32
	var aii, aij, aik, oS, EF, i1, ail, aim, ain, EG, aio, aip, EH, EI, EJ, aiq int32
	var air, d1, ais, EK, EL, EM, ait, aiu, aiv, EN, EO, EP, EQ, ER, ES, ET int32
	var EU, EV, aiw, aix, fy, aiy, aiz, hf, fz, EW, EX, EY, EZ, aiA, aiB, hg int32
	var E0, aE, E1, E2, E3, E4, E5, E6, ab, fA, E7, E8, bq, oT, E9, Fa int32
	var Fb, aiC, N, Fc, aiD, aiE, Fd, Fe, oU, cx, Ff, Fg, aiF, aiG, aiH, Fh int32
	var Fi, aiI, aiJ, aiK, Fj, Fk, aiL, aiM, aiN, Fl, Fm, aiO, aiP, aiQ, oV, i2 int32
	var aiR, aiS, aiT, aiU, cV, aiV, aiW, oW, Fn, i3, aiX, aiY, aiZ, Fo, ai0, ai1 int32
	var Fp, Fq, lm, Fr, Fs, oX, do, Ft, Fu, ai2, ai3, ai4, Fv, Fw, ai5, ai6 int32
	var ai7, oY, i4, ai8, ai9, aja, ajb, dp, ajc, i5, ajd, aje, ajf, Fx, ajg, ajh int32
	var Fy, Fz, FA, aji, ajj, fB, FB, ajk, FC, ajl, ajm, ajn, FD, FE, FF, FG int32
	var FH, FI, FJ, FK, FL, ajo, ajp, hh, aF, FM, FN, FO, ln, bN, i6, FP int32
	var FQ, FR, cW, hi, oZ, FS, ajq, ajr, dq, ajs, ajt, FT, FU, aju, ajv, fC int32
	var o0, ajw, FV, FW, ajx, ajy, ajz, FX, FY, FZ, F0, F1, F2, F3, F4, ajA int32
	var ajB, hj, a9, F5, F6, F7, ba, lo, F8, F9, bA, i7, o1, Ga, ajC, ajD int32
	var bb, lp, Gb, Gc, Gd, Ge, Gf, Gg, ajE, ajF, Gh, Gi, o2, o3, cX, o4 int32
	var b1, Gj, Gk, ajG, ajH, ajI, Gl, Gm, ajJ, ajK, ajL, Gn, Go, ajM, ajN, ajO int32
	var Gp, Gq, ajP, ajQ, ajR, Gr, Gs, ajS, ajT, ajU, o5, i8, ajV, ajW, ajX, ajY int32
	var cy, ajZ, aj0, aj1, o6, Gt, i9, aj2, aj3, aj4, Gu, aj5, aj6, Gv, Gw, Gx int32
	var aj7, aj8, d2, aj9, Gy, Gz, GA, aka, akb, akc, GB, GC, GD, GE, GF, GG int32
	var GH, GI, akd, ake, hk, akf, akg, hl, hm, fD, ja, GJ, GK, GL, GM, o7 int32
	var GN, akh, aki, hn, aG, GO, GP, GQ, GR, GS, bB, ho, GT, GU, jb, cz int32
	var GV, GW, GX, GY, GZ, G2, G4, akj, bO, G9, Ha, akk, akl, Hb, Hc, dr int32
	var Hd, He, akm, akn, ako, Hf, Hg, akp, akq, akr, o8, jc, aks, akt, aku, akv int32
	var ds, akw, jd, akx, aky, akz, Hh, akA, akB, Hi, Hj, lq, Hk, Hl, akC, akD int32
	var fE, Hm, Hn, akE, Ho, Hp, akF, akG, akH, lr, Hq, Hr, Hs, Ht, Hu, Hv int32
	var Hw, Hx, akI, akJ, hp, je, Hy, aH, Hz, HA, HB, bP, hq, HC, HD, cY int32
	var ls, o9, HE, akK, akL, dt, akM, akN, HF, HG, akO, akP, fF, akQ, HH, HI int32
	var akR, akS, akT, HJ, HK, HL, HM, HN, HO, HP, HQ, akU, akV, hr, aI, HR int32
	var HS, HT, lt, br, HU, HV, HW, HX, b2, pa, HY, akW, akX, bC, HZ, akY int32
	var akZ, H0, H1, H2, du, pb, b3, H3, ak0, ak1, ak2, H4, ak3, ak4, ak5, H5 int32
	var ak6, ak7, ak8, H6, ak9, ala, alb, H7, alc, ald, ale, jf, H8, alf, alg, alh int32
	var ali, cA, alj, alk, all, pc, H9, jg, alm, aln, alo, Ia, alp, alq, Ib, Ic int32
	var pd, Id, Ie, alr, als, d3, alt, If, Ig, Ih, Ii, alu, alv, alw, Ij, Ik int32
	var Il, Im, In, Io, Ip, Iq, Ir, Is, It, alx, aly, fG, alz, alA, hs, jh int32
	var fH, lu, Iu, Iv, Iw, Ix, alB, alC, ht, bc, Iy, Iz, IA, IB, IC, pe int32
	var bQ, lv, ID, IE, cZ, lw, IF, IG, alD, bR, alE, alF, IH, II, IJ, IK int32
	var dv, IL, alG, alH, alI, IM, alJ, alK, alL, ji, IN, alM, alN, alO, alP, dw int32
	var alQ, jj, alR, alS, alT, IO, alU, alV, IP, IQ, IR, IS, alW, alX, fI, alY int32
	var IT, IU, alZ, al0, al1, IV, IW, IX, IY, IZ, I0, I1, I2, al2, al3, hu int32
	var I3, aJ, I4, I5, I6, S, I7, I8, bd, pf, I9, al4, al5, G, Ja, al6 int32
	var al7, Jb, Jc, pg, jk, al8, al9, fJ, b4, Jd, Je, ama, amb, amc, Jf, Jg int32
	var amd, ame, amf, Jh, Ji, amg, amh, ami, Jj, Jk, amj, amk, aml, Jl, Jm, amm int32
	var amn, amo, ph, jl, amp, amq, amr, ams, d4, amt, amu, pi, Jn, jm, Jo, fK int32
	var Jp, Jq, Jr, Js, amv, amw, amx, Jt, amy, amz, Ju, Jv, Jw, Jx, pj, jn int32
	var amA, amB, fL, cB, lx, Jy, Jz, amC, amD, amE, JA, JB, amF, amG, amH, JC int32
	var JD, amI, amJ, amK, JE, JF, amL, amM, amN, pk, jo, amO, amP, amQ, amR, d5 int32
	var amS, amT, pl, JG, jp, JH, fM, JI, JJ, JK, JL, amU, amV, amW, JM, amX int32
	var amY, JN, JO, JP, JQ, JR, amZ, am0, fN, am1, JS, JT, am2, am3, am4, JU int32
	var JV, JW, JX, JY, JZ, J0, J1, am5, am6, hv, aK, ly, J2, J3, J4, O int32
	var pm, J5, J6, J7, aL, pn, J8, am7, am8, D, J9, am9, ana, Ka, Kb, po int32
	var bD, pp, b5, Kc, Kd, anb, anc, and, Ke, Kf, ane, anf, ang, Kg, Kh, anh int32
	var ani, anj, Ki, Kj, ank, anl, anm, Kk, Kl, ann, ano, anp, pq, jq, anq, anr int32
	var ans, ant, cC, anu, anv, anw, pr, Km, jr, anx, anz, anA, Kn, anB, anC, Ko int32
	var Kp, Kq, Kr, lz, b6, Ks, Kt, anD, anE, anF, Ku, Kv, anG, anH, anI, Kw int32
	var Kx, anJ, anK, anL, Ky, Kz, anM, anN, anO, ps, js, anP, anQ, anR, anS, cD int32
	var anT, anU, anV, pt, KA, jt, anW, anX, anY, KB, anZ, an0, KC, KD, pu, KE int32
	var KF, an1, an2, d6, an3, KG, KH, KI, KJ, an4, an5, an6, lA, KK, KL, KM int32
	var KN, KO, KP, KQ, KR, an7, an8, fO, pv, KS, an9, aoa, hw, fP, lB, KT int32
	var KU, KV, KW, aob, aoc, hx, aM, pw, KX, KY, KZ, K0, K1, lC, E, ju int32
	var K2, K3, T, K4, K5, K6, K7, aod, r, px, K8, aoe, aof, K9, La, Lb int32
	var bs, lD, c0, Lc, aog, aoh, aoi, aoj, bE, Ld, Le, aok, aol, aom, Lf, Lg int32
	var aon, aoo, aop, Lh, Li, aoq, aor, aos, Lj, Lk, aot, aou, aov, Ll, Lm, aow int32
	var aox, aoy, Ln, Lo, aoz, aoA, aoB, py, jv, aoC, aoD, aoE, aoF, b7, aoG, aoH int32
	var aoI, pz, Lp, Lq, Lr, Ls, Lt, Lu, Lv, aoJ, aoK, aoL, Lw, aoM, aoN, Lx int32
	var lE, Ly, Lz, pA, cE, LA, aoO, aoP, aoQ, LB, aoR, aoS, aoT, LC, aoU, aoV int32
	var aoW, LD, aoX, aoY, aoZ, jw, LE, ao0, ao1, ao2, ao3, c1, ao4, ao5, pB, LF int32
	var jx, ao6, ao7, ao8, LG, ao9, apa, LH, LI, pC, LJ, LK, pD, dx, LL, LM int32
	var apb, apc, apd, LN, LO, ape, apf, apg, pE, jy, aph, api, apj, apk, dy, apl int32
	var jz, apm, apn, apo, LP, app, apq, LQ, lF, LR, LS, apr, aps, d7, apt, LT int32
	var LU, LV, LW, apu, apv, apw, pF, LX, LY, LZ, L0, L3, L5, L7, Ma, apx int32
	var apy, hy, aN, Mb, Mc, Md, cF, Me, Mf, d8, pG, Mg, apz, apA, fQ, Mh int32
	var apB, apC, Mi, Mj, Mk, apD, apE, fR, Ml, apF, Mm, apG, apH, apI, Mn, Mo int32
	var Mp, Mq, Mr, Ms, Mt, Mu, apJ, apK, hz, bt, hA, Mv, Mw, Mx, bF, jA int32
	var My, Mz, lG, bS, pH, MA, apL, apM, bu, MB, MC, apN, apO, MD, ME, MF int32
	var pI, MG, MH, lH, dz, bT, MI, apP, apQ, apR, MJ, apS, apT, apU, MK, apV int32
	var apW, apX, ML, apY, apZ, ap0, MM, ap1, ap2, ap3, jB, ap4, ap5, ap6, ap7, cG int32
	var ap8, ap9, aqa, pJ, MN, jC, aqb, aqc, aqd, MO, aqe, aqf, MP, MQ, MR, MS int32
	var aqg, aqh, d9, aqi, MT, MU, MV, aqj, aqk, aql, MW, MX, MY, MZ, M0, M1 int32
	var M2, M3, aqm, aqn, hB, aqo, aqp, hC, fS, M4, M5, M6, M7, aqq, aqr, hD int32
	var aO, M8, M9, Na, Nb, Nc, lI, be, pK, Nd, Ne, bU, Nf, Ng, aqs, Nh int32
	var bv, aqt, aqu, Ni, Nj, dA, Nk, Nl, aqv, aqw, aqx, Nm, aqy, aqz, aqA, jD int32
	var Nn, aqB, aqC, aqD, aqE, dB, aqF, jE, aqG, aqH, aqI, No, aqJ, aqK, Np, Nq int32
	var Nr, Ns, Nt, aqL, aqM, fT, Nu, aqN, Nv, aqO, aqP, aqQ, Nw, Nx, Ny, Nz int32
	var NA, NB, NC, ND, aqR, aqS, hE, bf, NE, NF, NG, lJ, aP, lK, NH, NI int32
	var bG, pL, NJ, aqT, aqU, bg, aqV, aqW, NK, NL, aqX, aqY, ea, pM, b8, pN int32
	var NM, NN, aqZ, aq0, aq1, NO, NP, aq2, aq3, aq4, NQ, NR, aq5, aq6, aq7, NS int32
	var NT, aq8, aq9, ara, NU, jF, arb, arc, ard, are, eb, arf, arg, pO, NV, jG int32
	var NW, fU, NX, NY, NZ, N0, arh, ari, arj, N1, ark, arl, N2, N3, N4, N5 int32
	var arm, arn, fV, aro, N6, N7, arp, arq, arr, N8, N9, Oa, Ob, Oc, Od, Oe int32
	var Of, ars, art, hF, bh, Og, Oh, Oi, pP, U, Oj, Ok, Ol, Om, pQ, On int32
	var Oo, bi, pR, Op, aru, arv, H, Oq, arw, arx, Or, Os, pS, bH, pT, b9 int32
	var Ot, Ou, Ov, ary, arz, arA, Ow, Ox, arB, arC, arD, Oy, Oz, arE, arF, arG int32
	var OA, OB, arH, arI, arJ, OC, jH, arK, arL, arM, arN, cH, pU, arO, arP, arQ int32
	var pV, OD, jI, arR, arS, arT, OE, arU, arV, OF, OG, OH, OI, cI, OJ, arW int32
	var arX, arY, OK, arZ, ar0, ar1, OL, ar2, ar3, ar4, OM, ar5, ar6, ar7, jJ, ON int32
	var ar8, ar9, asa, asb, cJ, asc, asd, ase, pW, OO, jK, asf, asg, ash, OP, asi int32
	var asj, OQ, OR, OS, OT, ask, asl, ec, asm, OU, OV, OW, OX, asn, aso, asp int32
	var OY, OZ, O0, O1, O2, O3, O4, O5, asq, asr, fW, ass, ast, hG, fX, O6 int32
	var O7, O8, O9, Pa, Pb, asu, asv, hH, Pc, Pd, Pe, Pf, Pg, Ph, Pi, Pj int32
	var Pk, Pl, Pm, Pn, Po, Pp, Pq, aQ, Pr, Ps, Pt, Pu, Pv, aR, Pw, Px int32
	var Py, Pz, bI, PA, PB, asw, V, PC, asx, asy, PD, PE, pX, cK, PF, PG int32
	var asz, asA, asB, PH, PI, asC, asD, asE, PJ, PK, asF, asG, asH, PL, PM, asI int32
	var asJ, asK, pY, jL, asL, asM, asN, asO, c2, asP, asQ, pZ, PN, jM, asR, asS int32
	var asT, PO, asU, asV, PP, PQ, lL, PR, PS, lM, c3, PT, PU, asW, asX, asY int32
	var lN, PV, PW, asZ, as0, as1, p0, jN, as2, as3, as4, as5, dC, as6, jO, as7 int32
	var as8, as9, PX, ata, atb, PY, PZ, P0, P1, P2, atc, atd, fY, ate, P3, P4 int32
	var atf, atg, ath, P5, P6, P7, P8, P9, Qa, Qb, Qc, hI, Qd, Qe, ati, atj int32
	var atk, Qf, Qg, Qh, Qi, Qj, Qk, Ql, lO, jP, Qm, p1, Qn, Qo, lP, p2 int32
	var Qp, Qq, Qr, Qs, Qt, Qu, lQ, lR, Qv, Qw, Qx, jQ, jR, jS, jT, Qy int32
	var Qz, hJ, QA, QB, QC, QD, QE, QF, p3, p4, p5, p6, p7, p8, QG, QH int32
	var lS, lT, lU, lV, lW, lX, QI, lY, lZ, l1, l2, l3, l4, fZ, QJ, QK int32
	var QL, QM, QN, QO, QP, QQ, p9, QR, qa, l5, QS, QT, hK, qb, jU, qc int32
	var qd, QU, hL, qe, QV, QW, QX, QY, QZ, Q0, Q1, Q2, Q3, Q4, Q5, Q6 int32
	var Q7, qf, qg, qh, qi, qj, Q8, Q9, Ra, Rb, Rc, qk, Rd, Re, Rf, Rg int32
	var Rh, Ri, Rj, Rk, Rl, hM, ql, l6, l7, l8, l9, ma, mb, mc, md, Rm int32
	var qm, qn, qo, qp, qq, qr, Rn, Ro, Rp, Rq, Rr, Rs, qs, me, jV, Rt int32
	var Ru, jW, jX, Rv, Rw, Rx, Ry, Rz, RA, RB, RC, RD, RE, RF, RG, RH int32
	var RI, RJ, RK, RL, RM, RN, mf, mg, mh, mi, mj, mk, RO, jY, RP, RQ int32
	var RR, qt, ml, ed, ee, ef, eg, eh, ei, RS, qu, RT, RU, RV, RW, qv int32
	var qw, qx, qy, RX, RY, RZ, jZ, mm, mn, mo, mp, mq, mr, ej, ek, el int32
	var em, en, eo, ep, qz, qA, R0, R1, R2, R3, R4, R5, R6, R7, ms, qB int32
	var R8, R9, Sa, qC, qD, Sb, mt, qE, Sc, Sd, qF, qG, Se, Sf, Sg, mu int32
	var mv, mw, mx, qH, qI, qJ, qK, qL, Sh, Si, Sj, Sk, Sl, Sm, Sn, qM int32
	var qN, qO, qP, qQ, qR, qS, So, Sp, Sq, Sr, Ss, qT, St, qU, qV, qW int32
	var my, mz, mA, mB, Su, Sv, Sw, Sx, Sy, Sz, eq, er, es, et, eu, ev int32
	var SA, qX, qY, qZ, q0, q1, q2, SB, SC, ew, ex, ey, ez, eA, eB, eC int32
	var eD, SD, SE, SF, SG, SH, SI, q3, SJ, SK, SL, SM, SN, hN, hO, hP int32
	var q4, SO, j0, j1, j2, j3, SP, mC, j4, SQ, q5, q6, q7, q8, q9, SR int32
	var ra, SS, ST, SU, SV, SW, mD, mE, mF, mG, mH, mI, SX, SY, SZ, S0 int32
	var S1, S2, S3, S4, S5, S6, mJ, S7, S8, S9, Ta, Tb, Tc, Td, Te, Tf int32
	var Tg, mK, rb, rc, s, t, u, v, w, x, rd, re, rf, rg, rh, ri int32
	var rj, Th, mL, mM, mN, mO, mP, Ti, f0, f1, f2, f3, f4, f5, f6, mQ int32
	var mR, mS, mT, mU, mV, mW, mX, Tj, Tk, rk, Tl, Tm, Tn, To, hQ, hR int32
	var hS, hT, hU, mY, mZ, m0, m1, m2, m3, Tp, Tq, Tr, Ts, Tt, Tu, Tv int32
	var Tw, Tx, Ty, rl, ca, cb, cc, cd, ce, cf, cg, rm, rn, ro, rp, rq int32
	var rr, rs, rt, Tz, TA, ru, rv, m4, m5, m6, m7, m8, m9, TB, j5, cL int32
	var cM, cN, rw, rx, ry, rz, TC, TD, TE, TF, TG, TH, TI, TJ, hV, j6 int32
	var na, nb, nc, nd, ne, nf, ng, rA, j7, j8, j9, ka, kb, f7, f8, f9 int32
	var ga, gb, gc, TK, rB, rC, TL, TM, TN, TO, TP, TQ, TR, TS, TT, TU int32
	var TV, TW, TX, TY, TZ, T0, T1, T2, T3, T4, nh, ni, nj, nk, rD, T5 int32
	var T6, T7, T8, T9, Ua, Ub, Uc, Ud, Ue, Uf, rE, rF, rG, rH, Ug, Uh int32
	var Ui, Uj, Uk, Ul, Um, Un, nl, nm, nn, no, np, nq, nr, ns, Uo, rI int32
	var rJ, rK, Up, Uq, Ur, Us, Ut, Uu, Uv, Uw, Ux, Uy, Uz, UA, rL, rM int32
	var rN, UB, kc, kd, ke, kf, kg, UC, kh, ki, kj, kk, rO, UD, UE, UF int32
	var UG, UH, UI, UJ, eE, eF, eG, eH, eI, eJ, eK, eL, UK, bj, bk, eM int32
	var eN, eO, UL, nt, nu, nv, nw, nx, UM, UN, UO, UP, UQ, UR, US, dD int32
	var dE, dF, dG, dH, dI, dJ, dK, UT, f, g, h, c, i, j, k, l int32
	var n, o, UU, UV, ac, ad, ae, af, ag, ah, ai, aj, ak, UW, UX, kl int32
	var km, kn, ko, kp, kq, kr, ks, al, am, an, ao, ap, aq, ar, as, UY int32
	var UZ, kt, ku, kv, kw, kx, ky, kz, aS, aT, aU, aV, aW, aX, aY, U0 int32
	var U1, hW, hX, hY, hZ, h0, h1, c4, c5, c6, c7, c8, c9, U2, U3, kA int32
	var kB, kC, kD, kE, h2, h3, h4, h5, h6, U4, U5, kF, gd, kG, kH, U6 int32
	var U7, dL, dM, dN, U8, U9, kI, kJ, ge, gf, Va, Vb, Vc, atl, atm, atn int32
	var rP, rQ, Vd, Ve, Vf, Vg, d, e, ato, Vh, atp, atq, rR, Vi, ny, atr int32
	var Vj, Vk, ats, att, atu, atv, atw, atx, Vl, rS int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Vv, Yc, YG, YY, Zc, Zq, ZI, Z5, aa2, abp, abz, ab9, acq, acI, acQ, adr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ads, adB, adN, aei, aej, aes, aeU, ae3, aft, afu, afR, afS, af1, agu, agL, agT
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ahl, ahu, ahU, ahV, aii, aij, ais, aiV, ajc, ajk, ajw, ajZ, aj0, aj9, akw, akE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = akQ, alj, alk, alt, alQ, alY, amt, amS, am1, anu, anv, anT, anU, an3, aoG, aoH
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ao4, apl, apt, apF, ap8, ap9, aqi, aqF, aqN, arf, aro, arO, arP, asc, asd, asm
	_, _, _ = asP, as6, ate
	Vm = m.G0
	b = Vm - 256
	m.G0 = b
	Vn = m.G1
	rT = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[0])))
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
	ato = m.G1
	Vh = *(*int32)(unsafe.Add(a, uint32(ato)+uint32(_consts[0])))
	if Vh == 0 {
		goto iW
	}
	atp = m.G1
	atq = *(*int32)(unsafe.Add(a, uint32(atp)+uint32(_consts[1])))
	if d^1|base.B2i32(atq == 0) != 0 {
		ny = Vh
		goto iX
	}
	rR = m.G1
	Fn1610(m, rR+8786, e, rR+1428)
	a = m.M
	Vi = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[0])))
	if Vi == 0 {
		goto l
	}
	ny = Vi
iX:
	atr = m.G1
	*(*int32)(unsafe.Add(a, uint32(atr)+uint32(_consts[0]))) = 0
	Vj = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < Vj {
		goto l
	}
	Vk = Vj + -1
	*(*int32)(unsafe.Add(a, uint32(ny))) = Vk
	if Vk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ny)
	a = m.M
l:
	atw = m.G1
	atx = *(*int32)(unsafe.Add(a, uint32(atw)+uint32(_consts[0])))
	if atx != 0 {
		goto iY
	}
	Vl = -1
iZ:
	rS = Vl
	goto bI
iT:
	Vo = m.G1
	Vp = m.G6
	Vq = *(*int32)(unsafe.Add(a, uint32(Vp)))
	m.Env.PyErr_SetString(m, Vq, Vo+118188)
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
	rY = m.Env.PyImport_AddModuleRef(m, rX+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[2]))) = rY
	if rY == 0 {
		d = nz
		e = 1
		goto a
	}
	rZ = m.G1
	r0 = m.Env.PyImport_AddModuleRef(m, rZ+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rZ)+uint32(_consts[3]))) = r0
	if r0 == 0 {
		d = nz
		e = 1
		goto a
	}
	r1 = 0
	nA = m.G1
	Vr = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[0])))
	Vs = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[2])))
	Vt = m.Env.PyObject_SetAttrString(m, Vr, nA+95542, Vs)
	a = m.M
	if !(r1 <= Vt) {
		d = r1
		e = 1
		goto a
	}
	Vu = m.G7
	nB = *(*int32)(unsafe.Add(a, uint32(Vu)))
	if nB&-65536 == 51314688 {
		goto i1
	}
	r2 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(nB) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(nB)>>(uint(r2)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	nC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nC + 8791
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nC + 54148
	r3 = b + 48
	Vv = m.Env.PyOS_snprintf(m, r3, int32(200), nC+72410, b+r2)
	a = m.M
	r4 = 1
	nD = 0
	Vw = m.Env.PyErr_WarnEx(m, nD, r3, r4)
	a = m.M
	if Vw < nD {
		d = nD
		e = r4
		goto a
	}
i1:
	r5 = 0
	Vx = m.G1
	r6 = m.Env.PyTuple_New(m, r5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Vx)+uint32(_consts[4]))) = r6
	if r6 == 0 {
		d = r5
		e = 1
		goto a
	}
	r7 = 0
	r8 = m.G1
	r9 = m.Env.PyBytes_FromStringAndSize(m, r8+124857, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r8)+uint32(_consts[5]))) = r9
	if r9 == 0 {
		d = r7
		e = 1
		goto a
	}
	sa = 0
	sb = m.G1
	sc = m.Env.PyUnicode_FromStringAndSize(m, sb+124857, sa)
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
	Vy = m.G1
	Vz = int32(*(*uint8)(unsafe.Add(a, uint32(Vy+213248+nF))))
	gg = se
	kL = Vz | 65280
	eP = nF + 1
i3:
	if kL&1 == 0 {
		goto i4
	}
	VA = m.G1
	VB = int32(*(*uint8)(unsafe.Add(a, uint32(VA+213248+eP))))
	*(*uint8)(unsafe.Add(a, uint32(h7+gg))) = uint8(VB)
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
	VF = m.G1
	VG = int32(*(*uint16)(unsafe.Add(a, uint32(VF+212256+kP))))
	sj = VG & 511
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
	VH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	kR = VH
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
	VC = m.G1
	sh = VC + 213248 + eP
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
	VD = m.G1
	VE = int32(*(*uint8)(unsafe.Add(a, uint32(VD+213248+eP+2))))
	nH = eP + 3
	kM = VE
	nI = h8<<7&16256 + nG
	goto bL
bM:
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	d = Vf
	e = Vg
	goto a
i7:
	atl = m.G1
	atm = m.G6
	atn = *(*int32)(unsafe.Add(a, uint32(atm)))
	m.Env.PyErr_SetString(m, atn, atl+71391)
	a = m.M
	rP = 1
	rQ = 0
	Vd = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Vd {
		d = rQ
		e = rP
		goto a
	}
	Ve = Vd + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Ve
	if Ve != 0 {
		d = rQ
		e = rP
		goto a
	}
	Vf = rQ
	Vg = rP
	goto bM
jc:
	nN = sn
	kS = -116
jd:
	sp = m.G1
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(sp+213120+kS+116))))
	sr = m.Env.PyBytes_FromStringAndSize(m, h7+nN, sq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(sp+960260+kS+1300))) = sr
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
		Vf = nP
		Vg = nO
		goto bM
	}
	d = nP
	e = nO
	goto a
i9:
	VI = m.G1
	*(*int32)(unsafe.Add(a, uint32(VI+960260+kP+324))) = kR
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
	VJ = m.G1
	VK = *(*int32)(unsafe.Add(a, uint32(VJ+960260+nQ)))
	VL = m.Env.PyObject_Hash(m, VK)
	a = m.M
	if VL == -1 {
		d = sy
		e = sx
		goto a
	}
	sz = nQ + 4
	if sz != 1300 {
		nQ = sz
		goto jg
	}
	VM = m.G1
	sA = m.Env.PyLong_FromLong(m, int32(10000))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[7]))) = sA
	if sA == 0 {
		d = sy
		e = sx
		goto a
	}
	VN = m.Env.PyErr_Occurred(m)
	a = m.M
	if VN != 0 {
		goto h
	}
	VO = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = VO
	sB = 1
	h9 = m.Env.PyTuple_Pack(m, sB, b)
	a = m.M
	if h9 == 0 {
		goto jh
	}
	sC = m.G1
	sD = Fn1590(m, 0, sC+788928, h9)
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
	VP = m.G1
	VQ = *(*int32)(unsafe.Add(a, uint32(VP)+uint32(_consts[8])))
	sG = VQ
ji:
	if sG != 0 {
		goto bO
	}
jh:
	VR = m.Env.PyErr_Occurred(m)
	a = m.M
	if VR == 0 {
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
	Vc = 1
	d = Vc
	e = Vc
	goto a
bO:
	VS = m.Env.PyErr_Occurred(m)
	a = m.M
	if VS != 0 {
		goto h
	}
	nR = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[8])))
	sH = Fn1590(m, VT, nR+789016, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[9]))) = sH
	if sH != 0 {
		goto jk
	}
	VU = m.Env.PyErr_Occurred(m)
	a = m.M
	if VU != 0 {
		goto h
	}
jk:
	VV = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(VV)+uint32(_consts[10])))
	if VW == 0 {
		goto jl
	}
	nS = m.G1
	VX = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[0])))
	VY = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[11])))
	VZ = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[12])))
	V0 = m.Env.PyObject_SetAttr(m, VX, VY, VZ)
	a = m.M
	if V0 < 0 {
		goto h
	}
jl:
	nT = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if nT == 0 {
		goto h
	}
	V1 = m.G1
	V2 = m.Env.PyDict_GetItemString(m, nT, V1+8791)
	a = m.M
	if V2 != 0 {
		goto jm
	}
	sI = m.G1
	V3 = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[0])))
	V4 = m.Env.PyDict_SetItemString(m, nT, sI+8791, V3)
	a = m.M
	if V4 < 0 {
		goto h
	}
jm:
	V5 = Fn1591(m)
	a = m.M
	if V5 < 0 {
		goto h
	}
	V6 = Fn1592(m)
	a = m.M
	if V6 < 0 {
		goto h
	}
	V7 = Fn1593(m)
	a = m.M
	if V7 < 0 {
		goto h
	}
	V8 = Fn1594(m)
	a = m.M
	if V8 < 0 {
		goto h
	}
	V9 = Fn1595(m)
	a = m.M
	if V9 < 0 {
		goto h
	}
	Wa = Fn1596(m)
	a = m.M
	if Wa < 0 {
		goto h
	}
	nU = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Wb
	Wc = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Wc
	gh = 1
	Wd = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[15])))
	cO = Fn1597(m, Wd, b+48, 2)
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
	gi = Fn1598(m, cO, sL)
	a = m.M
	if gi == 0 {
		bj = kT
		bk = cO
		goto d
	}
	sM = 0
	We = m.G1
	Wf = *(*int32)(unsafe.Add(a, uint32(We)+uint32(_consts[1])))
	Wg = m.Env.PyDict_SetItem(m, Wf, sL, gi)
	a = m.M
	if Wg < sM {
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
	gj = Fn1598(m, cO, sK)
	a = m.M
	if gj == 0 {
		bj = kT
		bk = cO
		goto d
	}
	Wh = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[1])))
	Wj = m.Env.PyDict_SetItem(m, Wi, sK, gj)
	a = m.M
	if Wj < 0 {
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
	Wk = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Wk
	Wl = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Wl
	Wm = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Wm
	Wn = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Wn
	Wo = *(*int32)(unsafe.Add(a, uint32(ia)+uint32(_consts[20])))
	aZ = Fn1597(m, Wo, b+48, 4)
	a = m.M
	if aZ != 0 {
		goto jn
	}
	d = gh
	e = 8
	goto a
F:
	Va = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < Va {
		d = gh
		e = ge
		goto a
	}
	Vb = Va + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = Vb
	if Vb != 0 {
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
	U8 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < U8 {
		kI = dL
		kJ = dN
		goto X
	}
	U9 = U8 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = U9
	if U9 != 0 {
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
	U6 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < U6 {
		goto ay
	}
	U7 = U6 + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = U7
	if U7 != 0 {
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
	U4 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < U4 {
		kF = h2
		gd = h3
		kG = h4
		kH = h6
		goto Y
	}
	U5 = U4 + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = U5
	if U5 != 0 {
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
	U2 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < U2 {
		kA = c4
		kB = c5
		kC = c6
		kD = c7
		kE = c8
		goto aa
	}
	U3 = U2 + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = U3
	if U3 != 0 {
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
	U0 = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < U0 {
		hW = aS
		hX = aT
		hY = aU
		hZ = aV
		h0 = aW
		h1 = aX
		goto G
	}
	U1 = U0 + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = U1
	if U1 != 0 {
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
	UY = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < UY {
		kt = al
		ku = am
		kv = an
		kw = ao
		kx = aq
		ky = ar
		kz = as
		goto ab
	}
	UZ = UY + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = UZ
	if UZ != 0 {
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
	UW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < UW {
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
	UX = UW + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = UX
	if UX != 0 {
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
	UU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < UU {
		goto bS
	}
	UV = UU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = UV
	if UV != 0 {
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
	UT = 0
	f = UT
	g = dD
	h = dE
	c = dF
	i = dG
	j = dH
	k = UT
	l = dI
	n = dJ
	o = dK
	goto b
bT:
	US = 0
	dD = UM
	dE = UN
	dF = UO
	dG = UP
	dH = UQ
	dI = UR
	dJ = US
	dK = US
	goto k
ad:
	UM = nt
	UN = nu
	UO = nv
	UP = nw
	UQ = 0
	UR = nx
	goto bT
n:
	UL = 0
	nt = eM
	nu = UL
	nv = eN
	nw = UL
	nx = eO
	goto ad
d:
	eM = bj
	eN = bk
	eO = 0
	goto n
o:
	UK = 0
	f = eE
	g = eF
	h = eG
	c = eH
	i = eI
	j = eJ
	k = UK
	l = eK
	n = eL
	o = UK
	goto b
bU:
	eE = UD
	eF = UE
	eG = UF
	eH = UG
	eI = UH
	eJ = UI
	eK = UJ
	eL = 0
	goto o
E:
	rO = 0
	UD = kh
	UE = ki
	UF = rO
	UG = kj
	UH = rO
	UI = kk
	UJ = rO
	goto bU
H:
	UC = 0
	UD = kc
	UE = kd
	UF = UC
	UG = ke
	UH = kf
	UI = UC
	UJ = kg
	goto bU
ax:
	UB = 0
	kc = rL
	kd = rM
	ke = rN
	kf = UB
	kg = UB
	goto H
jn:
	kU = m.G1
	sT = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[19])))
	sU = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[18])))
	sV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[17])))
	dO = 8
	sW = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[16])))
	gk = Fn1598(m, aZ, sW)
	a = m.M
	if gk == 0 {
		bj = dO
		bk = aZ
		goto d
	}
	sX = 0
	Wp = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(Wp)+uint32(_consts[1])))
	Wr = m.Env.PyDict_SetItem(m, Wq, sW, gk)
	a = m.M
	if Wr < sX {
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
	gl = Fn1598(m, aZ, sV)
	a = m.M
	if gl == 0 {
		bj = dO
		bk = aZ
		goto d
	}
	s0 = 0
	Ws = m.G1
	Wt = *(*int32)(unsafe.Add(a, uint32(Ws)+uint32(_consts[1])))
	Wu = m.Env.PyDict_SetItem(m, Wt, sV, gl)
	a = m.M
	if Wu < s0 {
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
	gm = Fn1598(m, aZ, sU)
	a = m.M
	if gm == 0 {
		bj = dO
		bk = aZ
		goto d
	}
	s3 = 0
	Wv = m.G1
	Ww = *(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[1])))
	Wx = m.Env.PyDict_SetItem(m, Ww, sU, gm)
	a = m.M
	if Wx < s3 {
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
	gn = Fn1598(m, aZ, sT)
	a = m.M
	if gn == 0 {
		bj = dO
		bk = aZ
		goto d
	}
	Wy = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[1])))
	WA = m.Env.PyDict_SetItem(m, Wz, sT, gn)
	a = m.M
	if WA < 0 {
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
	WB = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = WB
	WC = *(*int32)(unsafe.Add(a, uint32(ta)+uint32(_consts[22])))
	eQ = Fn1597(m, WC, b+48, 1)
	a = m.M
	if eQ == 0 {
		d = 1
		e = 9
		goto a
	}
	tb = 9
	WD = m.G1
	tc = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[21])))
	gp = Fn1598(m, eQ, tc)
	a = m.M
	if gp == 0 {
		bj = tb
		bk = eQ
		goto d
	}
	WE = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[1])))
	WG = m.Env.PyDict_SetItem(m, WF, tc, gp)
	a = m.M
	if WG < 0 {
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
	WH = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = WH
	WI = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[24])))
	eR = Fn1597(m, WI, b+48, 1)
	a = m.M
	if eR == 0 {
		d = 1
		e = 10
		goto a
	}
	ti = 10
	WJ = m.G1
	tj = *(*int32)(unsafe.Add(a, uint32(WJ)+uint32(_consts[23])))
	gq = Fn1598(m, eR, tj)
	a = m.M
	if gq == 0 {
		bj = ti
		bk = eR
		goto d
	}
	WK = m.G1
	WL = *(*int32)(unsafe.Add(a, uint32(WK)+uint32(_consts[1])))
	WM = m.Env.PyDict_SetItem(m, WL, tj, gq)
	a = m.M
	if !(0 <= WM) {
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
	WN = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = WN
	WO = *(*int32)(unsafe.Add(a, uint32(to)+uint32(_consts[26])))
	eT = Fn1597(m, WO, b+48, 1)
	a = m.M
	if eT == 0 {
		d = 1
		e = 11
		goto a
	}
	tp = 11
	WP = m.G1
	WQ = *(*int32)(unsafe.Add(a, uint32(WP)+uint32(_consts[25])))
	gr = Fn1598(m, eT, WQ)
	a = m.M
	if gr == 0 {
		bj = tp
		bk = eT
		goto d
	}
	tq = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[1])))
	WS = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[27])))
	WT = m.Env.PyDict_SetItem(m, WR, WS, gr)
	a = m.M
	if !(0 <= WT) {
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
	WU = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = WU
	WV = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = WV
	WW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[30])))
	cP = Fn1597(m, WW, b+48, 2)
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
	gs = Fn1598(m, cP, tx)
	a = m.M
	if gs == 0 {
		bj = kV
		bk = cP
		goto d
	}
	ty = 0
	WX = m.G1
	WY = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[1])))
	WZ = m.Env.PyDict_SetItem(m, WY, tx, gs)
	a = m.M
	if WZ < ty {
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
	gt = Fn1598(m, cP, tw)
	a = m.M
	if gt == 0 {
		bj = kV
		bk = cP
		goto d
	}
	W0 = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[1])))
	W2 = m.Env.PyDict_SetItem(m, W1, tw, gt)
	a = m.M
	if !(0 <= W2) {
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
	W3 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W3
	W4 = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[32])))
	eW = Fn1597(m, W4, b+48, 1)
	a = m.M
	if eW == 0 {
		d = 1
		e = 18
		goto a
	}
	tG = 18
	W5 = m.G1
	tH = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[31])))
	gu = Fn1598(m, eW, tH)
	a = m.M
	if gu == 0 {
		bj = tG
		bk = eW
		goto d
	}
	W6 = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[1])))
	W8 = m.Env.PyDict_SetItem(m, W7, tH, gu)
	a = m.M
	if !(0 <= W8) {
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
	W9 = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W9
	Xa = *(*int32)(unsafe.Add(a, uint32(tM)+uint32(_consts[34])))
	eY = Fn1597(m, Xa, b+48, 1)
	a = m.M
	if eY == 0 {
		d = 1
		e = 19
		goto a
	}
	tN = 19
	Xb = m.G1
	tO = *(*int32)(unsafe.Add(a, uint32(Xb)+uint32(_consts[33])))
	gv = Fn1598(m, eY, tO)
	a = m.M
	if gv == 0 {
		bj = tN
		bk = eY
		goto d
	}
	Xc = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(Xc)+uint32(_consts[1])))
	Xe = m.Env.PyDict_SetItem(m, Xd, tO, gv)
	a = m.M
	if !(0 <= Xe) {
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
	Xf = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Xf
	Xg = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[36])))
	e0 = Fn1597(m, Xg, b+48, 1)
	a = m.M
	if e0 == 0 {
		d = 1
		e = 20
		goto a
	}
	tU = 20
	Xh = m.G1
	tV = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[35])))
	gw = Fn1598(m, e0, tV)
	a = m.M
	if gw == 0 {
		bj = tU
		bk = e0
		goto d
	}
	Xi = m.G1
	Xj = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[1])))
	Xk = m.Env.PyDict_SetItem(m, Xj, tV, gw)
	a = m.M
	if !(0 <= Xk) {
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
	Xl = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Xl
	Xm = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[38])))
	e2 = Fn1597(m, Xm, b+48, 1)
	a = m.M
	if e2 == 0 {
		d = 1
		e = 21
		goto a
	}
	t1 = 21
	Xn = m.G1
	t2 = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[37])))
	gx = Fn1598(m, e2, t2)
	a = m.M
	if gx == 0 {
		bj = t1
		bk = e2
		goto d
	}
	Xo = m.G1
	Xp = *(*int32)(unsafe.Add(a, uint32(Xo)+uint32(_consts[1])))
	Xq = m.Env.PyDict_SetItem(m, Xp, t2, gx)
	a = m.M
	if !(0 <= Xq) {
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
	Xr = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Xr
	Xs = *(*int32)(unsafe.Add(a, uint32(t7)+uint32(_consts[40])))
	e4 = Fn1597(m, Xs, b+48, 1)
	a = m.M
	if e4 == 0 {
		d = 1
		e = 22
		goto a
	}
	t8 = 22
	Xt = m.G1
	t9 = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[39])))
	gy = Fn1598(m, e4, t9)
	a = m.M
	if gy == 0 {
		bj = t8
		bk = e4
		goto d
	}
	Xu = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[1])))
	Xw = m.Env.PyDict_SetItem(m, Xv, t9, gy)
	a = m.M
	if !(0 <= Xw) {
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
	Xx = m.G1
	Xy = *(*int32)(unsafe.Add(a, uint32(Xx)+uint32(_consts[23])))
	gz = Fn1599(m, Xy)
	a = m.M
	if gz == 0 {
		goto cj
	}
	Xz = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(Xz)+uint32(_consts[11])))
	ib = Fn1599(m, XA)
	a = m.M
	if ib != 0 {
		goto jo
	}
	rI = 26
	rJ = gz
	rK = 0
ck:
	Up = rI
	Uq = 0
	Ur = rJ
	Us = rK
jp:
	Ut = 0
	Uu = Up
	Uv = Ut
	Uw = Uq
	Ux = Ut
	Uy = Ur
	Uz = Us
jq:
	UA = 0
	al = Uu
	am = Uv
	an = Uw
	ao = Ux
	ap = Uy
	aq = Uz
	ar = UA
	as = UA
	goto e
cj:
	d = 1
	e = 26
	goto a
jo:
	ue = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ue
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ib
	gA = Fn1600(m, gz, b+52, -2147483647, ue)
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
	XB = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[1])))
	XC = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[41])))
	XD = m.Env.PyDict_SetItem(m, XB, XC, gA)
	a = m.M
	if !(uj <= XD) {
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
	XE = m.G1
	XF = *(*int32)(unsafe.Add(a, uint32(XE)+uint32(_consts[27])))
	ic = Fn1599(m, XF)
	a = m.M
	if ic == 0 {
		goto co
	}
	un = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = un
	XG = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(XG)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = XH
	gB = Fn1600(m, ic, b+52, -2147483647, un)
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
	XI = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[1])))
	XJ = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[43])))
	XK = m.Env.PyDict_SetItem(m, XI, XJ, gB)
	a = m.M
	if uq <= XK {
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
	XL = m.G1
	XM = *(*int32)(unsafe.Add(a, uint32(XL)+uint32(_consts[27])))
	id = Fn1599(m, XM)
	a = m.M
	if id == 0 {
		goto cr
	}
	uu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = uu
	XN = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = XO
	gC = Fn1600(m, id, b+52, -2147483647, uu)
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
	XP = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[1])))
	XQ = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[45])))
	XR = m.Env.PyDict_SetItem(m, XP, XQ, gC)
	a = m.M
	if ux <= XR {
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
	XS = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[4])))
	uB = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[46])))
	XT = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[47])))
	W = Fn1601(m, nW, XS, uB, uB, XT, nW)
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
	UM = ni
	UN = rD
	UO = nj
	UP = rD
	UQ = nk
	UR = rD
	goto bT
ae:
	Uo = 0
	f = Uo
	g = nl
	h = nm
	c = nn
	i = no
	j = np
	k = nq
	l = nr
	n = ns
	o = Uo
	goto b
cu:
	nl = Uh
	nm = Ui
	nn = Uj
	no = Uk
	np = Ul
	nq = Um
	nr = Un
	ns = 0
	goto ae
aA:
	Ug = 0
	Uh = rE
	Ui = Ug
	Uj = W
	Uk = Ug
	Ul = rF
	Um = rG
	Un = rH
	goto cu
cv:
	rE = 33
	rF = Uf
	rG = dP
	rH = 0
	goto aA
cw:
	Ue = 0
	Uh = T9
	Ui = Ue
	Uj = Ua
	Uk = Ub
	Ul = Ue
	Um = Uc
	Un = Ud
	goto cu
cx:
	T9 = T5
	Ua = T6
	Ub = 0
	Uc = T7
	Ud = T8
	goto cw
jt:
	uC = 0
	uD = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[48])))
	XV = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[49])))
	XW = m.Env.PyDict_SetItem(m, dP, XU, XV)
	a = m.M
	if XW < uC {
		Uf = uC
		goto cv
	}
	XX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	XY = m.G16
	XZ = m.G1
	uE = *(*int32)(unsafe.Add(a, uint32(XZ)+uint32(_consts[50])))
	if XX != XY {
		goto ju
	}
	X0 = m.Env.PyDict_SetItem(m, W, uE, dP)
	a = m.M
	uF = X0
jv:
	uG = 0
	if uF < uG {
		Uf = uG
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
	X2 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	X3 = m.G16
	X4 = m.G1
	uJ = *(*int32)(unsafe.Add(a, uint32(X4)+uint32(_consts[48])))
	if X2 != X3 {
		goto jw
	}
	X5 = m.G5
	X6 = m.Env.PyDict_SetItem(m, W, uJ, X5)
	a = m.M
	uK = X6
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
	X1 = m.Env.PyObject_SetItem(m, W, uE, dP)
	a = m.M
	uF = X1
	goto jv
jw:
	X7 = m.G5
	X8 = m.Env.PyObject_SetItem(m, W, uJ, X7)
	a = m.M
	uK = X8
	goto jx
jy:
	uL = m.G1
	X9 = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[4])))
	Ya = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[46])))
	Yb = m.G8
	ch = Fn1602(m, Yb, Ya, X9, W)
	a = m.M
	if ch == 0 {
		eM = 33
		eN = W
		eO = kW
		goto n
	}
	Yc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ch)
	a = m.M
	kX = 32
	Yd = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(Yd)+uint32(_consts[21])))
	gD = Fn1599(m, Ye)
	a = m.M
	if gD == 0 {
		T5 = kX
		T6 = W
		T7 = ch
		T8 = kW
		goto cx
	}
	Yf = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Yf
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kY
	Yg = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(Yg)+uint32(_consts[51])))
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
	gE = Fn1600(m, ie, b+52, -2147483647, nY)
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
	Rm = 0
	f = l6
	g = l7
	h = l8
	c = l9
	i = ma
	j = mb
	k = mc
	l = md
	n = Rm
	o = Rm
	goto b
cC:
	nh = 0
	al = T1
	am = nh
	an = nh
	ao = nh
	ap = T2
	aq = T3
	ar = nh
	as = T4
	goto e
cD:
	T0 = 0
	f = T0
	g = TS
	h = T0
	c = TT
	i = TU
	j = TV
	k = TW
	l = TX
	n = TY
	o = TZ
	goto b
cE:
	TS = TL
	TT = TM
	TU = 0
	TV = TN
	TW = TO
	TX = TP
	TY = TQ
	TZ = TR
	goto cD
aC:
	TL = 38
	TM = a0
	TN = rB
	TO = rC
	TP = 0
	TQ = F
	TR = P
	goto cE
u:
	TK = 0
	dD = f7
	dE = TK
	dF = f8
	dG = f9
	dH = TK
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
	dD = TI
	dE = hV
	dF = TJ
	dG = hV
	dH = hV
	dI = hV
	dJ = hV
	dK = hV
	goto k
cG:
	TH = 0
	aS = TC
	aT = TD
	aU = TH
	aV = TE
	aW = TH
	aX = TF
	aY = TG
	goto g
aE:
	TC = rw
	TD = 0
	TE = rx
	TF = ry
	TG = rz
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
	TB = 0
	dD = m4
	dE = m5
	dF = m6
	dG = m7
	dH = TB
	dI = m8
	dJ = m9
	dK = TB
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
	cM = TA
	cN = X
	goto j
aH:
	Tz = 0
	f = rm
	g = rn
	h = ro
	c = rp
	i = rq
	j = rr
	k = Tz
	l = rs
	n = Tz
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
	ca = Tw
	cb = Tx
	cc = rl
	cd = Ty
	ce = rl
	cf = rl
	cg = X
	goto i
cJ:
	dD = Tp
	dE = Tq
	dF = Tr
	dG = Ts
	dH = Tt
	dI = Tu
	dJ = 0
	dK = Tv
	goto k
ah:
	Tp = mY
	Tq = mZ
	Tr = m0
	Ts = m1
	Tt = 0
	Tu = m2
	Tv = m3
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
	hQ = Tl
	hR = Tm
	hS = 0
	hT = Tn
	hU = To
	goto x
cL:
	rk = 0
	aS = 116
	aT = rk
	aU = rk
	aV = od
	aW = rk
	aX = Tk
	aY = cR
	goto g
ai:
	Tj = 0
	f = mQ
	g = mR
	h = mS
	c = mT
	i = mU
	j = Tj
	k = mV
	l = mW
	n = Tj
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
	Ti = 0
	f0 = mL
	f1 = mM
	f2 = mN
	f3 = Ti
	f4 = mO
	f5 = Ti
	f6 = mP
	goto v
aI:
	Th = 0
	ac = rd
	ad = re
	ae = rf
	af = Th
	ag = rg
	ah = rh
	ai = Th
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
	f0 = Tb
	f1 = Tc
	f2 = Td
	f3 = Te
	f4 = Tf
	f5 = 0
	f6 = Tg
	goto v
cN:
	Ta = 0
	f = Ta
	g = is
	h = Ta
	c = A
	i = S7
	j = fd
	k = I
	l = S8
	n = S9
	o = au
	goto b
ak:
	S7 = bV
	S8 = 0
	S9 = mJ
	goto cN
cO:
	S6 = 0
	f = S6
	g = SY
	h = SZ
	c = S0
	i = S1
	j = S2
	k = S3
	l = S4
	n = S6
	o = S5
	goto b
al:
	SX = 0
	SY = mD
	SZ = SX
	S0 = mE
	S1 = mF
	S2 = SX
	S3 = mG
	S4 = mH
	S5 = mI
	goto cO
cP:
	mD = SS
	mE = ST
	mF = SU
	mG = SV
	mH = 0
	mI = SW
	goto al
aK:
	SS = ra
	ST = A
	SU = 0
	SV = I
	SW = au
	goto cP
aL:
	SR = 0
	f0 = q5
	f1 = q6
	f2 = q7
	f3 = SR
	f4 = q8
	f5 = SR
	f6 = q9
	goto v
J:
	SQ = 0
	mQ = j4
	mR = k6
	mS = cm
	mT = A
	mU = SQ
	mV = I
	mW = SQ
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
	SP = 0
	s = j0
	t = j1
	u = SP
	v = j2
	w = SP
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
	SO = 0
	mQ = y
	mR = on
	mS = cS
	mT = dU
	mU = SO
	mV = q
	mW = SO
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
	s = SJ
	t = SK
	u = 0
	v = SL
	w = SM
	x = SN
	goto c
cS:
	q3 = 0
	al = SE
	am = q3
	an = SF
	ao = q3
	ap = SG
	aq = q3
	ar = SH
	as = SI
	goto e
p:
	SD = 0
	f = ew
	g = ex
	h = SD
	c = ey
	i = ez
	j = SD
	k = eA
	l = eB
	n = eC
	o = eD
	goto b
cT:
	SC = 0
	ew = bX
	ex = oo
	ey = co
	ez = SC
	eA = Q
	eB = SC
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
	SB = 0
	al = qX
	am = SB
	an = qY
	ao = qZ
	ap = q0
	aq = SB
	ar = q1
	as = q2
	goto e
q:
	SA = 0
	al = eq
	am = SA
	an = SA
	ao = er
	ap = es
	aq = et
	ar = eu
	as = ev
	goto e
cU:
	eq = Sv
	er = Sw
	es = Sx
	et = 0
	eu = Sy
	ev = Sz
	goto q
am:
	Su = 0
	c4 = my
	c5 = Su
	c6 = mz
	c7 = Su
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
	al = Sp
	am = Sq
	an = Sr
	ao = Ss
	ap = qT
	aq = St
	ar = qT
	as = 0
	goto e
aP:
	So = 0
	Uu = qP
	Uv = So
	Uw = So
	Ux = qQ
	Uy = qR
	Uz = qS
	goto jq
aQ:
	qP = qM
	qQ = qN
	qR = qO
	qS = 0
	goto aP
cW:
	Sn = 0
	al = Sh
	am = Sn
	an = Si
	ao = Sj
	ap = Sk
	aq = Sl
	ar = Sm
	as = Sn
	goto e
aR:
	Sh = qH
	Si = 0
	Sj = qI
	Sk = qJ
	Sl = qK
	Sm = qL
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
	Sg = 0
	f = Sf
	g = le
	h = bx
	c = dk
	i = Sg
	j = J
	k = bM
	l = Sg
	n = ax
	o = R
	goto b
aS:
	Se = 0
	f = qG
	g = le
	h = bx
	c = dk
	i = Se
	j = J
	k = bM
	l = Se
	n = ax
	o = R
	goto b
cZ:
	qF = 0
	h2 = Sc
	h3 = qF
	h4 = qF
	h5 = Sd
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
	Sb = 0
	s = a6
	t = qD
	u = by
	v = Sb
	w = Sb
	x = a5
	goto c
c0:
	qC = 0
	aS = 245
	aT = qC
	aU = qC
	aV = R8
	aW = qC
	aX = R9
	aY = Sa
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
	R7 = 0
	ac = R0
	ad = R1
	ae = R7
	af = R2
	ag = R3
	ah = R4
	ai = R7
	aj = R5
	ak = R6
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
	ah = RY
	ai = jZ
	aj = jZ
	ak = RZ
	goto f
aU:
	RX = 0
	s = qv
	t = qw
	u = RX
	v = qx
	w = qy
	x = RX
	goto c
c3:
	qv = RU
	qw = RV
	qx = 0
	qy = RW
	goto aU
aV:
	RT = 0
	f7 = qu
	f8 = B
	f9 = RT
	ga = RT
	gb = K
	gc = az
	goto u
s:
	RS = 0
	ew = ed
	ex = ee
	ey = ef
	ez = RS
	eA = eg
	eB = RS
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
	RR = 0
	ej = RP
	ek = RQ
	el = B
	em = RR
	en = RR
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
	RO = 0
	eE = mf
	eF = mg
	eG = RO
	eH = mh
	eI = mi
	eJ = RO
	eK = mj
	eL = mk
	goto o
c5:
	mf = RJ
	mg = RK
	mh = RL
	mi = RM
	mj = 0
	mk = RN
	goto ar
c6:
	RJ = RF
	RK = RG
	RL = RH
	RM = 0
	RN = RI
	goto c5
c7:
	RE = 0
	hQ = RB
	hR = RC
	hS = RE
	hT = RE
	hU = RD
	goto x
c8:
	RA = 0
	f0 = Rv
	f1 = Rw
	f2 = Rx
	f3 = RA
	f4 = Ry
	f5 = RA
	f6 = Rz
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
	Ru = 0
	mY = Rt
	mZ = Ru
	m0 = bq
	m1 = N
	m2 = Ru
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
	Rs = 0
	ca = Rn
	cb = Ro
	cc = Rs
	cd = Rp
	ce = Rq
	cf = Rs
	cg = Rr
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
	Yh = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[1])))
	Yi = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[46])))
	Yj = m.Env.PyDict_SetItem(m, Yh, Yi, gE)
	a = m.M
	if !(uT <= Yj) {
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
	Yk = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[46])))
	gF = Fn1599(m, Yl)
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
	P = Fn1603(m, at)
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
	a0 = Fn1604(m, P)
	a = m.M
	if a0 == 0 {
		T1 = 38
		T2 = at
		T3 = 0
		T4 = P
		goto cC
	}
	u7 = 0
	u8 = m.G1
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[52])))
	Ym = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[47])))
	F = Fn1601(m, a0, P, u9, u9, Ym, u7)
	a = m.M
	if F == 0 {
		n0 = 0
		SY = 38
		SZ = n0
		S0 = a0
		S1 = n0
		S2 = u7
		S3 = at
		S4 = n0
		S5 = P
		goto cO
	}
	if P == at {
		goto jC
	}
	va = 0
	Yn = m.G1
	Yo = m.Env.PyDict_SetItemString(m, F, Yn+96495, at)
	a = m.M
	if Yo < va {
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
	Yp = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[53])))
	Yq = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[54])))
	Yr = m.Env.PyDict_SetItem(m, da, Yp, Yq)
	a = m.M
	if Yr < vd {
		rB = vd
		rC = da
		goto aC
	}
	Ys = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Yt = m.G16
	Yu = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[50])))
	if Ys != Yt {
		goto jD
	}
	Yv = m.Env.PyDict_SetItem(m, F, vf, da)
	a = m.M
	vg = Yv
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
	Yx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	Yy = m.G16
	Yz = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[53])))
	if Yx != Yy {
		goto jF
	}
	YA = m.G5
	YB = m.Env.PyDict_SetItem(m, F, vk, YA)
	a = m.M
	vl = YB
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
	Yw = m.Env.PyObject_SetItem(m, F, vf, da)
	a = m.M
	vg = Yw
	goto jE
jF:
	YC = m.G5
	YD = m.Env.PyObject_SetItem(m, F, vk, YC)
	a = m.M
	vl = YD
	goto jG
jH:
	YE = m.G1
	YF = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[52])))
	ci = Fn1602(m, a0, YF, P, F)
	a = m.M
	if ci == 0 {
		j7 = 38
		j8 = a0
		j9 = k0
		ka = F
		kb = P
		goto I
	}
	YG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	k1 = 37
	YH = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(YH)+uint32(_consts[21])))
	gH = Fn1599(m, YI)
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
	YJ = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = YJ
	n1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n1
	YK = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(YK)+uint32(_consts[51])))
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
	gI = Fn1600(m, ih, b+52, -2147483647, n2)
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
	YL = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[1])))
	YM = *(*int32)(unsafe.Add(a, uint32(vu)+uint32(_consts[52])))
	YN = m.Env.PyDict_SetItem(m, YL, YM, gI)
	a = m.M
	if !(0 <= YN) {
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
	YO = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[55])))
	YP = *(*int32)(unsafe.Add(a, uint32(vF)+uint32(_consts[56])))
	YQ = m.Env.PyDict_SetItem(m, db, YO, YP)
	a = m.M
	if YQ < 0 {
		goto aD
	}
	vG = m.G1
	YR = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[57])))
	YS = *(*int32)(unsafe.Add(a, uint32(vG)+uint32(_consts[49])))
	YT = m.Env.PyDict_SetItem(m, db, YR, YS)
	a = m.M
	if YT < 0 {
		goto aD
	}
	ii = m.G1
	vH = 0
	YU = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[58])))
	YV = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[47])))
	YW = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[1])))
	YX = *(*int32)(unsafe.Add(a, uint32(ii)+uint32(_consts[59])))
	dQ = Fn1605(m, ii+788304, vH, YU, YV, YW, YX)
	a = m.M
	if dQ == vH {
		goto aD
	}
	YY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dQ)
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
	YZ = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[1])))
	Y0 = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[58])))
	Y1 = m.Env.PyDict_SetItem(m, YZ, Y0, dQ)
	a = m.M
	if !(vI <= Y1) {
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
	Y2 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[60])))
	Y3 = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[61])))
	Y4 = m.Env.PyDict_SetItem(m, cj, Y2, Y3)
	a = m.M
	if Y4 < vM {
		ni = n3
		nj = cj
		nk = vM
		goto az
	}
	vO = 0
	vP = m.G1
	Y5 = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[57])))
	Y6 = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[54])))
	Y7 = m.Env.PyDict_SetItem(m, cj, Y5, Y6)
	a = m.M
	if Y7 < vO {
		ni = n3
		nj = cj
		nk = vO
		goto az
	}
	ik = m.G1
	vQ = 0
	Y8 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[62])))
	Y9 = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[47])))
	Za = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[1])))
	Zb = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[63])))
	dR = Fn1605(m, ik+788320, vQ, Y8, Y9, Za, Zb)
	a = m.M
	if dR == vQ {
		TI = n3
		TJ = cj
		goto cF
	}
	Zc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dR)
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
	Zd = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[1])))
	Ze = *(*int32)(unsafe.Add(a, uint32(vS)+uint32(_consts[62])))
	Zf = m.Env.PyDict_SetItem(m, Zd, Ze, dR)
	a = m.M
	if !(vR <= Zf) {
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
	Zg = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[55])))
	Zh = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[56])))
	Zi = m.Env.PyDict_SetItem(m, dc, Zg, Zh)
	a = m.M
	if Zi < 0 {
		goto aF
	}
	vW = m.G1
	Zj = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[57])))
	Zk = *(*int32)(unsafe.Add(a, uint32(vW)+uint32(_consts[46])))
	Zl = m.Env.PyDict_SetItem(m, dc, Zj, Zk)
	a = m.M
	if Zl < 0 {
		goto aF
	}
	im = m.G1
	vX = 0
	Zm = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[64])))
	Zn = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[47])))
	Zo = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[1])))
	Zp = *(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[65])))
	dd = Fn1605(m, im+788336, vX, Zm, Zn, Zo, Zp)
	a = m.M
	if dd == vX {
		goto aF
	}
	Zq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	Zr = m.G1
	n4 = *(*int32)(unsafe.Add(a, uint32(Zr)+uint32(_consts[66])))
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
	Zs = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[1])))
	Zt = *(*int32)(unsafe.Add(a, uint32(v0)+uint32(_consts[64])))
	Zu = m.Env.PyDict_SetItem(m, Zs, Zt, dd)
	a = m.M
	if !(vZ <= Zu) {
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
	Zv = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[55])))
	Zw = *(*int32)(unsafe.Add(a, uint32(v5)+uint32(_consts[56])))
	Zx = m.Env.PyDict_SetItem(m, ck, Zv, Zw)
	a = m.M
	if Zx < v3 {
		ru = v3
		goto aG
	}
	v6 = 0
	v7 = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[60])))
	Zz = *(*int32)(unsafe.Add(a, uint32(v7)+uint32(_consts[61])))
	ZA = m.Env.PyDict_SetItem(m, ck, Zy, Zz)
	a = m.M
	if ZA < v6 {
		ru = v6
		goto aG
	}
	v8 = 0
	v9 = m.G1
	ZB = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[57])))
	ZC = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[52])))
	ZD = m.Env.PyDict_SetItem(m, ck, ZB, ZC)
	a = m.M
	if ZD < v8 {
		ru = v8
		goto aG
	}
	io = m.G1
	wa = 0
	ZE = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[67])))
	ZF = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[47])))
	ZG = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[1])))
	ZH = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[68])))
	de = Fn1605(m, io+788352, wa, ZE, ZF, ZG, ZH)
	a = m.M
	if de == wa {
		TI = v4
		TJ = ck
		goto cF
	}
	ZI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, de)
	a = m.M
	ZJ = m.G1
	n5 = *(*int32)(unsafe.Add(a, uint32(ZJ)+uint32(_consts[69])))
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
	ZK = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[1])))
	ZL = *(*int32)(unsafe.Add(a, uint32(wd)+uint32(_consts[67])))
	ZM = m.Env.PyDict_SetItem(m, ZK, ZL, de)
	a = m.M
	if !(wc <= ZM) {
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
	ZN = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[4])))
	wh = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[70])))
	ZO = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[47])))
	ZP = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[71])))
	X = Fn1601(m, wg, ZN, wh, wh, ZO, ZP)
	a = m.M
	if X == 0 {
		d = 1
		e = 103
		goto a
	}
	df = m.Env.PyDict_New(m)
	a = m.M
	if df == 0 {
		TA = wg
		goto cH
	}
	wi = 0
	wj = 103
	wk = m.G1
	ZQ = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[72])))
	ZR = *(*int32)(unsafe.Add(a, uint32(wk)+uint32(_consts[73])))
	ZS = m.Env.PyDict_SetItem(m, df, ZQ, ZR)
	a = m.M
	if !(wi <= ZS) {
		j7 = wj
		j8 = df
		j9 = 0
		ka = wi
		kb = X
		goto I
	}
	ZT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ZU = m.G16
	ZV = m.G1
	wl = *(*int32)(unsafe.Add(a, uint32(ZV)+uint32(_consts[50])))
	if ZT != ZU {
		goto jL
	}
	ZW = m.Env.PyDict_SetItem(m, X, wl, df)
	a = m.M
	wm = ZW
jM:
	wn = 0
	if wm < wn {
		Tw = wn
		Tx = wj
		Ty = df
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
	ZY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ZZ = m.G16
	wq = m.G1
	wr = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[7])))
	ws = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[72])))
	if ZY != ZZ {
		goto jN
	}
	Z0 = m.Env.PyDict_SetItem(m, X, ws, wr)
	a = m.M
	wt = Z0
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
	ZX = m.Env.PyObject_SetItem(m, X, wl, df)
	a = m.M
	wm = ZX
	goto jM
jN:
	Z1 = m.Env.PyObject_SetItem(m, X, ws, wr)
	a = m.M
	wt = Z1
	goto jO
jP:
	wu = m.G1
	Z2 = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[4])))
	Z3 = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[70])))
	Z4 = m.G8
	cQ = Fn1602(m, Z4, Z3, Z2, X)
	a = m.M
	if cQ == 0 {
		TA = n6
		goto cH
	}
	Z5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cQ)
	a = m.M
	n7 = 102
	Z6 = m.G1
	Z7 = *(*int32)(unsafe.Add(a, uint32(Z6)+uint32(_consts[21])))
	gJ = Fn1599(m, Z7)
	a = m.M
	if gJ == 0 {
		Tl = n7
		Tm = cQ
		Tn = 0
		To = X
		goto cK
	}
	Z8 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z8
	n8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n8
	Z9 = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(Z9)+uint32(_consts[51])))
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
	Tp = n7
	Tq = wB
	Tr = cQ
	Ts = wB
	Tt = wA
	Tu = n8
	Tv = X
	goto cJ
jS:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cQ
	n9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n9
	gK = Fn1600(m, iq, b+52, -2147483647, n9)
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
		Tw = n9
		Tx = n7
		Ty = cQ
		goto cI
	}
	wE = 0
	wF = m.G1
	aaa = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[1])))
	aab = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[70])))
	aac = m.Env.PyDict_SetItem(m, aaa, aab, gK)
	a = m.M
	if !(wE <= aac) {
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
	aad = m.G1
	aae = *(*int32)(unsafe.Add(a, uint32(aad)+uint32(_consts[29])))
	gL = Fn1599(m, aae)
	a = m.M
	if gL == 0 {
		d = 1
		e = 114
		goto a
	}
	oa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oa
	ob = m.G1
	aaf = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aaf
	aag = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aag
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
	aah = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[1])))
	aai = *(*int32)(unsafe.Add(a, uint32(wS)+uint32(_consts[74])))
	aaj = m.Env.PyDict_SetItem(m, aah, aai, gM)
	a = m.M
	if !(od <= aaj) {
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
	aak = m.G1
	aal = *(*int32)(unsafe.Add(a, uint32(aak)+uint32(_consts[16])))
	cR = Fn1599(m, aal)
	a = m.M
	if cR == 0 {
		d = 1
		e = 116
		goto a
	}
	aam = m.G1
	aan = *(*int32)(unsafe.Add(a, uint32(aam)+uint32(_consts[70])))
	gN = Fn1599(m, aan)
	a = m.M
	if gN == 0 {
		Tk = 0
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = gN
	dS = Fn1606(m, b+48, 1)
	a = m.M
	if dS == 0 {
		Tk = gN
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
	aao = m.G1
	aap = *(*int32)(unsafe.Add(a, uint32(aao)+uint32(_consts[18])))
	fa = Fn1599(m, aap)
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
	gP = Fn1607(m, fa, gO)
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
	aaq = m.G1
	aar = *(*int32)(unsafe.Add(a, uint32(aaq)+uint32(_consts[35])))
	gO = Fn1599(m, aar)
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
	bK = Fn1607(m, cR, gQ)
	a = m.M
	if bK == 0 {
		Tl = 116
		Tm = gQ
		Tn = 0
		To = cR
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
	aas = m.G1
	aat = *(*int32)(unsafe.Add(a, uint32(aas)+uint32(_consts[17])))
	cl = Fn1599(m, aat)
	a = m.M
	if cl == 0 {
		rI = 116
		rJ = bK
		rK = 0
		goto ck
	}
	gR = 116
	aau = m.G1
	aav = *(*int32)(unsafe.Add(a, uint32(aau)+uint32(_consts[18])))
	fb = Fn1599(m, aav)
	a = m.M
	if fb == 0 {
		T5 = gR
		T6 = cl
		T7 = bK
		T8 = 0
		goto cx
	}
	aaw = m.G1
	aax = *(*int32)(unsafe.Add(a, uint32(aaw)+uint32(_consts[35])))
	gS = Fn1599(m, aax)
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
	fc = Fn1607(m, fb, gS)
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
	aay = m.G1
	aaz = *(*int32)(unsafe.Add(a, uint32(aay)+uint32(_consts[70])))
	gT = Fn1599(m, aaz)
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
	aaA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aaA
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
	gV = Fn1607(m, cl, gU)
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
	gX = Fn1608(m, bK, gV)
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
	aaB = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[1])))
	aaC = *(*int32)(unsafe.Add(a, uint32(xv)+uint32(_consts[77])))
	aaD = m.Env.PyDict_SetItem(m, aaB, aaC, gX)
	a = m.M
	if !(oe <= aaD) {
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
	aaE = m.G1
	aaF = *(*int32)(unsafe.Add(a, uint32(aaE)+uint32(_consts[13])))
	gY = Fn1599(m, aaF)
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
	I = Fn1603(m, a1)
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
	au = Fn1604(m, I)
	a = m.M
	if au == 0 {
		hN = a1
		hO = of
		hP = I
		goto y
	}
	og = m.G1
	xD = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[75])))
	aaG = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[47])))
	aaH = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[78])))
	A = Fn1601(m, au, I, xD, xD, aaG, aaH)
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
	aaI = m.G1
	aaJ = m.Env.PyDict_SetItemString(m, A, aaI+96495, a1)
	a = m.M
	if !(xE <= aaJ) {
		Tb = a1
		Tc = 119
		Td = A
		Te = xE
		Tf = I
		Tg = au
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
	aaK = m.G1
	aaL = *(*int32)(unsafe.Add(a, uint32(aaK)+uint32(_consts[14])))
	fd = Fn1599(m, aaL)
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
		S7 = xJ
		S8 = xJ
		S9 = xH
		goto cN
	}
	xK = 0
	xL = m.G1
	aaM = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[79])))
	aaN = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[80])))
	aaO = m.Env.PyDict_SetItem(m, bV, aaM, aaN)
	a = m.M
	if aaO < xK {
		mJ = xK
		goto ak
	}
	xM = 0
	xN = m.G1
	aaP = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[81])))
	aaQ = *(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[80])))
	aaR = m.Env.PyDict_SetItem(m, bV, aaP, aaQ)
	a = m.M
	if aaR < xM {
		mJ = xM
		goto ak
	}
	xO = 0
	xP = m.G1
	aaS = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[82])))
	aaT = *(*int32)(unsafe.Add(a, uint32(xP)+uint32(_consts[80])))
	aaU = m.Env.PyDict_SetItem(m, bV, aaS, aaT)
	a = m.M
	if aaU < xO {
		mJ = xO
		goto ak
	}
	xQ = 0
	xR = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[57])))
	aaW = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[83])))
	aaX = m.Env.PyDict_SetItem(m, bV, aaV, aaW)
	a = m.M
	if aaX < xQ {
		mJ = xQ
		goto ak
	}
	xS = 0
	it = m.G1
	aaY = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[84])))
	aaZ = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[47])))
	aa0 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[1])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(it)+uint32(_consts[85])))
	dT = Fn1605(m, it+788368, xS, aaY, aaZ, aa0, aa1)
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
	aa2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dT)
	a = m.M
	aa3 = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(aa3)+uint32(_consts[86])))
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
	fe = Fn1600(m, fd, b+52, -2147483647, xU)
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
	aa4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aa5 = m.G16
	aa6 = m.G1
	xZ = *(*int32)(unsafe.Add(a, uint32(aa6)+uint32(_consts[87])))
	if aa4 != aa5 {
		goto j3
	}
	aa7 = m.Env.PyDict_SetItem(m, A, xZ, fe)
	a = m.M
	x0 = aa7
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
	aa9 = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[79])))
	aba = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[80])))
	abb = m.Env.PyDict_SetItem(m, cm, aa9, aba)
	a = m.M
	if abb < x3 {
		j4 = x3
		goto J
	}
	x5 = 0
	x6 = m.G1
	abc = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[81])))
	abd = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[80])))
	abe = m.Env.PyDict_SetItem(m, cm, abc, abd)
	a = m.M
	if abe < x5 {
		j4 = x5
		goto J
	}
	x7 = 0
	x8 = m.G1
	abf = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[82])))
	abg = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[80])))
	abh = m.Env.PyDict_SetItem(m, cm, abf, abg)
	a = m.M
	if abh < x7 {
		j4 = x7
		goto J
	}
	oj = 0
	x9 = m.G1
	abi = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[57])))
	abj = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[88])))
	abk = m.Env.PyDict_SetItem(m, cm, abi, abj)
	a = m.M
	if abk < oj {
		j4 = oj
		goto J
	}
	iv = m.G1
	abl = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[89])))
	abm = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[47])))
	abn = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[1])))
	abo = *(*int32)(unsafe.Add(a, uint32(iv)+uint32(_consts[90])))
	ff = Fn1605(m, iv+788384, 1, abl, abm, abn, abo)
	a = m.M
	if ff == 0 {
		j4 = oj
		goto J
	}
	abp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ff)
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
	abq = m.G1
	abr = *(*int32)(unsafe.Add(a, uint32(abq)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ff
	fg = Fn1600(m, abr, b+52, -2147483647, ok)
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
	abs = *(*int32)(unsafe.Add(a, uint32(A)+4))
	abt = m.G16
	abu = m.G1
	yc = *(*int32)(unsafe.Add(a, uint32(abu)+uint32(_consts[92])))
	if abs != abt {
		goto j5
	}
	abv = m.Env.PyDict_SetItem(m, A, yc, fg)
	a = m.M
	yd = abv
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
	aa8 = m.Env.PyObject_SetItem(m, A, xZ, fe)
	a = m.M
	x0 = aa8
	goto j4
j5:
	abw = m.Env.PyObject_SetItem(m, A, yc, fg)
	a = m.M
	yd = abw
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
	abx = m.G1
	aby = *(*int32)(unsafe.Add(a, uint32(abx)+uint32(_consts[75])))
	fh = Fn1602(m, au, aby, I, A)
	a = m.M
	if fh == 0 {
		ra = yg
		goto aK
	}
	abz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fh)
	a = m.M
	yh = m.G1
	abA = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[1])))
	abB = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[75])))
	abC = m.Env.PyDict_SetItem(m, abA, abB, fh)
	a = m.M
	if abC < 0 {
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
	abD = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(abD)+uint32(_consts[13])))
	dg = Fn1599(m, abE)
	a = m.M
	if dg == 0 {
		d = 1
		e = 165
		goto a
	}
	abF = m.G1
	abG = *(*int32)(unsafe.Add(a, uint32(abF)+uint32(_consts[28])))
	fi = Fn1599(m, abG)
	a = m.M
	if fi == 0 {
		rI = 165
		rJ = dg
		rK = 0
		goto ck
	}
	abH = m.G1
	abI = *(*int32)(unsafe.Add(a, uint32(abH)+uint32(_consts[74])))
	gZ = Fn1599(m, abI)
	a = m.M
	if gZ == 0 {
		T1 = 165
		T2 = dg
		T3 = 0
		T4 = fi
		goto cC
	}
	g0 = Fn1607(m, fi, gZ)
	a = m.M
	if g0 == 0 {
		SS = 165
		ST = gZ
		SU = 0
		SV = dg
		SW = fi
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
	q = Fn1603(m, av)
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
	y = Fn1604(m, q)
	a = m.M
	if y == 0 {
		yB = 0
		T9 = k7
		Ua = av
		Ub = yB
		Uc = q
		Ud = yB
		goto cw
	}
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[93])))
	abJ = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[47])))
	p = Fn1601(m, y, q, yD, yD, abJ, 0)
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
	abK = m.G1
	abL = m.Env.PyDict_SetItemString(m, p, abK+96495, av)
	a = m.M
	if abL < 0 {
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
	abM = m.G1
	abN = *(*int32)(unsafe.Add(a, uint32(abM)+uint32(_consts[94])))
	abO = m.G5
	abP = m.Env.PyDict_SetItem(m, bW, abN, abO)
	a = m.M
	if abP < 0 {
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
	abQ = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[79])))
	abR = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[80])))
	abS = m.Env.PyDict_SetItem(m, bw, abQ, abR)
	a = m.M
	if abS < 0 {
		goto K
	}
	yI = m.G1
	abT = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[81])))
	abU = *(*int32)(unsafe.Add(a, uint32(yI)+uint32(_consts[80])))
	abV = m.Env.PyDict_SetItem(m, bw, abT, abU)
	a = m.M
	if abV < 0 {
		goto K
	}
	yJ = m.G1
	abW = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[82])))
	abX = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[80])))
	abY = m.Env.PyDict_SetItem(m, bw, abW, abX)
	a = m.M
	if abY < 0 {
		goto K
	}
	yK = m.G1
	abZ = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[94])))
	ab0 = *(*int32)(unsafe.Add(a, uint32(yK)+uint32(_consts[56])))
	ab1 = m.Env.PyDict_SetItem(m, bw, abZ, ab0)
	a = m.M
	if ab1 < 0 {
		goto K
	}
	yL = m.G1
	ab2 = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[57])))
	ab3 = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[83])))
	ab4 = m.Env.PyDict_SetItem(m, bw, ab2, ab3)
	a = m.M
	if ab4 < 0 {
		goto K
	}
	iy = m.G1
	ab5 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[95])))
	ab6 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[47])))
	ab7 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[1])))
	ab8 = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[96])))
	cn = Fn1605(m, iy+788400, 0, ab5, ab6, ab7, ab8)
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
	ab9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	aca = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[86])))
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
	acb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	acc = m.G16
	acd = m.G1
	yT = *(*int32)(unsafe.Add(a, uint32(acd)+uint32(_consts[87])))
	if acb != acc {
		goto kd
	}
	ace = m.Env.PyDict_SetItem(m, p, yT, cn)
	a = m.M
	yU = ace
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
	acf = m.Env.PyObject_SetItem(m, p, yT, cn)
	a = m.M
	yU = acf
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
	acg = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[97])))
	ach = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[98])))
	aci = m.Env.PyDict_SetItem(m, dh, acg, ach)
	a = m.M
	if aci < 0 {
		goto aM
	}
	yZ = m.G1
	acj = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[57])))
	ack = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[83])))
	acl = m.Env.PyDict_SetItem(m, dh, acj, ack)
	a = m.M
	if acl < 0 {
		goto aM
	}
	iz = m.G1
	y0 = 0
	acm = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[99])))
	acn = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[47])))
	aco = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[1])))
	acp = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[100])))
	di = Fn1605(m, iz+788416, y0, acm, acn, aco, acp)
	a = m.M
	if di == y0 {
		goto aM
	}
	acq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, di)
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
	acr = *(*int32)(unsafe.Add(a, uint32(p)+4))
	acs = m.G16
	act = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[101])))
	if acr != acs {
		goto kg
	}
	acu = m.Env.PyDict_SetItem(m, p, y1, di)
	a = m.M
	y2 = acu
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
	acv = m.Env.PyObject_SetItem(m, p, y1, di)
	a = m.M
	y2 = acv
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
	acw = m.G1
	acx = *(*int32)(unsafe.Add(a, uint32(acw)+uint32(_consts[14])))
	dU = Fn1599(m, acx)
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
		Tb = y
		Tc = on
		Td = dU
		Te = 0
		Tf = q
		Tg = p
		goto cM
	}
	y6 = m.G1
	acy = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[97])))
	acz = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[98])))
	acA = m.Env.PyDict_SetItem(m, cS, acy, acz)
	a = m.M
	if acA < 0 {
		goto cQ
	}
	y7 = m.G1
	acB = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[57])))
	acC = *(*int32)(unsafe.Add(a, uint32(y7)+uint32(_consts[74])))
	acD = m.Env.PyDict_SetItem(m, cS, acB, acC)
	a = m.M
	if acD < 0 {
		goto cQ
	}
	iB = m.G1
	acE = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[102])))
	acF = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[47])))
	acG = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[1])))
	acH = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[103])))
	fk = Fn1605(m, iB+788432, 0, acE, acF, acG, acH)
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
	acI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fk)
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
	fl = Fn1600(m, dU, b+52, -2147483647, y9)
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
	acJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	acK = m.G16
	acL = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(acL)+uint32(_consts[104])))
	if acJ != acK {
		goto kj
	}
	acM = m.Env.PyDict_SetItem(m, p, zf, fl)
	a = m.M
	zg = acM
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
	acN = m.Env.PyObject_SetItem(m, p, zf, fl)
	a = m.M
	zg = acN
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
	acO = m.G1
	acP = *(*int32)(unsafe.Add(a, uint32(acO)+uint32(_consts[93])))
	fm = Fn1602(m, y, acP, q, p)
	a = m.M
	if fm == 0 {
		j0 = y
		j1 = zj
		j2 = q
		j3 = p
		goto L
	}
	acQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fm)
	a = m.M
	zk = m.G1
	acR = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[1])))
	acS = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[93])))
	acT = m.Env.PyDict_SetItem(m, acR, acS, fm)
	a = m.M
	if !(0 <= acT) {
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
	acU = m.G1
	acV = *(*int32)(unsafe.Add(a, uint32(acU)+uint32(_consts[93])))
	fn = Fn1599(m, acV)
	a = m.M
	if fn == 0 {
		d = 1
		e = 193
		goto a
	}
	acW = m.G1
	acX = *(*int32)(unsafe.Add(a, uint32(acW)+uint32(_consts[74])))
	g2 = Fn1599(m, acX)
	a = m.M
	if g2 == 0 {
		zt = 0
		Up = 193
		Uq = zt
		Ur = fn
		Us = zt
		goto jp
	}
	g3 = Fn1607(m, fn, g2)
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
	Q = Fn1603(m, a2)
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
	a3 = Fn1604(m, Q)
	a = m.M
	if a3 == 0 {
		hN = a2
		hO = la
		hP = Q
		goto y
	}
	zD = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[105])))
	acY = *(*int32)(unsafe.Add(a, uint32(zD)+uint32(_consts[47])))
	zF = 0
	Y = Fn1601(m, a3, Q, zE, zE, acY, zF)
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
	acZ = m.G1
	ac0 = m.Env.PyDict_SetItemString(m, Y, acZ+96495, a2)
	a = m.M
	if ac0 < 0 {
		SJ = a2
		SK = la
		SL = Q
		SM = Y
		SN = a3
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
		SE = 193
		SF = zI
		SG = Q
		SH = Y
		SI = a3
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
	ac1 = m.G1
	ac2 = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[94])))
	ac3 = m.G5
	ac4 = m.Env.PyDict_SetItem(m, co, ac2, ac3)
	a = m.M
	if ac4 < 0 {
		goto cT
	}
	bl = m.Env.PyDict_New(m)
	a = m.M
	if bl == 0 {
		goto cT
	}
	zJ = m.G1
	ac5 = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[79])))
	ac6 = *(*int32)(unsafe.Add(a, uint32(zJ)+uint32(_consts[80])))
	ac7 = m.Env.PyDict_SetItem(m, bl, ac5, ac6)
	a = m.M
	if ac7 < 0 {
		goto z
	}
	zK = m.G1
	ac8 = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[106])))
	ac9 = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[107])))
	ada = m.Env.PyDict_SetItem(m, bl, ac8, ac9)
	a = m.M
	if ada < 0 {
		goto z
	}
	zL = m.G1
	adb = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[81])))
	adc = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[80])))
	add = m.Env.PyDict_SetItem(m, bl, adb, adc)
	a = m.M
	if add < 0 {
		goto z
	}
	zM = m.G1
	ade = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[82])))
	adf = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[80])))
	adg = m.Env.PyDict_SetItem(m, bl, ade, adf)
	a = m.M
	if adg < 0 {
		goto z
	}
	zN = m.G1
	adh = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[94])))
	adi = *(*int32)(unsafe.Add(a, uint32(zN)+uint32(_consts[56])))
	adj = m.Env.PyDict_SetItem(m, bl, adh, adi)
	a = m.M
	if adj < 0 {
		goto z
	}
	zO = m.G1
	adk = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[57])))
	adl = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[83])))
	adm = m.Env.PyDict_SetItem(m, bl, adk, adl)
	a = m.M
	if adm < 0 {
		goto z
	}
	iD = m.G1
	adn = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[108])))
	ado = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[47])))
	adp = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[1])))
	adq = *(*int32)(unsafe.Add(a, uint32(iD)+uint32(_consts[109])))
	bY = Fn1605(m, iD+788448, 0, adn, ado, adp, adq)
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
	adr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	ads = m.Env.PyList_Append(m, bX, bY)
	a = m.M
	adt = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(adt)+uint32(_consts[110])))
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
	adu = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	adv = m.G16
	adw = m.G1
	zW = *(*int32)(unsafe.Add(a, uint32(adw)+uint32(_consts[87])))
	if adu != adv {
		goto kr
	}
	adx = m.Env.PyDict_SetItem(m, Y, zW, bY)
	a = m.M
	zX = adx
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
	ady = m.Env.PyObject_SetItem(m, Y, zW, bY)
	a = m.M
	zX = ady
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
	adz = m.G1
	adA = *(*int32)(unsafe.Add(a, uint32(adz)+uint32(_consts[105])))
	dV = Fn1602(m, a3, adA, Q, Y)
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
	adB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dV)
	a = m.M
	Fn1609(m, bX, dV)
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
	adC = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[1])))
	adD = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[105])))
	adE = m.Env.PyDict_SetItem(m, adC, adD, dV)
	a = m.M
	if !(z3 <= adE) {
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
	adF = m.G1
	adG = *(*int32)(unsafe.Add(a, uint32(adF)+uint32(_consts[75])))
	g4 = Fn1599(m, adG)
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
	bL = Fn1603(m, aw)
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
	cT = Fn1604(m, bL)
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
	adH = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[47])))
	adI = *(*int32)(unsafe.Add(a, uint32(oq)+uint32(_consts[112])))
	dj = Fn1601(m, cT, bL, Ai, Ai, adH, adI)
	a = m.M
	if dj == 0 {
		SE = lb
		SF = 0
		SG = cT
		SH = bL
		SI = aw
		goto cS
	}
	if bL == aw {
		goto kv
	}
	adJ = m.G1
	adK = m.Env.PyDict_SetItemString(m, dj, adJ+96495, aw)
	a = m.M
	if adK < 0 {
		Sv = lb
		Sw = dj
		Sx = cT
		Sy = bL
		Sz = aw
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
	adL = m.G1
	adM = *(*int32)(unsafe.Add(a, uint32(adL)+uint32(_consts[111])))
	fo = Fn1602(m, cT, adM, bL, dj)
	a = m.M
	if fo == 0 {
		Al = 0
		Sh = lb
		Si = Al
		Sj = dj
		Sk = cT
		Sl = Al
		Sm = bL
		goto cW
	}
	adN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	Am = m.G1
	adO = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[1])))
	adP = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[111])))
	adQ = m.Env.PyDict_SetItem(m, adO, adP, fo)
	a = m.M
	if !(0 <= adQ) {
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
	adR = m.G1
	adS = *(*int32)(unsafe.Add(a, uint32(adR)+uint32(_consts[75])))
	g6 = Fn1599(m, adS)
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
	J = Fn1603(m, a4)
	a = m.M
	if J == 0 {
		ld = 0
		Sp = lc
		Sq = ld
		Sr = ld
		Ss = ld
		qT = a4
		St = ld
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
	ax = Fn1604(m, J)
	a = m.M
	if ax == 0 {
		qM = lc
		qN = J
		qO = a4
		goto aQ
	}
	os = m.G1
	AA = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[113])))
	adT = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[47])))
	adU = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[114])))
	R = Fn1601(m, ax, J, AA, AA, adT, adU)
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
	adV = m.G1
	adW = m.Env.PyDict_SetItemString(m, R, adV+96495, a4)
	a = m.M
	if adW < 0 {
		Sv = lc
		Sw = J
		Sx = a4
		Sy = ax
		Sz = R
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
		TC = 211
		TD = AD
		TE = J
		TF = ax
		TG = R
		goto cG
	}
	adX = m.G1
	adY = *(*int32)(unsafe.Add(a, uint32(adX)+uint32(_consts[14])))
	dk = Fn1599(m, adY)
	a = m.M
	if dk == 0 {
		goto cX
	}
	le = 214
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		AE = 0
		TS = le
		TT = dk
		TU = AE
		TV = J
		TW = bM
		TX = AE
		TY = ax
		TZ = R
		goto cD
	}
	AF = 0
	AG = m.G1
	adZ = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[79])))
	ad0 = *(*int32)(unsafe.Add(a, uint32(AG)+uint32(_consts[80])))
	ad1 = m.Env.PyDict_SetItem(m, bx, adZ, ad0)
	a = m.M
	if ad1 < AF {
		Sf = AF
		goto cY
	}
	AH = 0
	AI = m.G1
	ad2 = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[106])))
	ad3 = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[107])))
	ad4 = m.Env.PyDict_SetItem(m, bx, ad2, ad3)
	a = m.M
	if ad4 < AH {
		Sf = AH
		goto cY
	}
	AJ = 0
	AK = m.G1
	ad5 = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[81])))
	ad6 = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[80])))
	ad7 = m.Env.PyDict_SetItem(m, bx, ad5, ad6)
	a = m.M
	if ad7 < AJ {
		qG = AJ
		goto aS
	}
	AL = 0
	AM = m.G1
	ad8 = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[82])))
	ad9 = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[80])))
	aea = m.Env.PyDict_SetItem(m, bx, ad8, ad9)
	a = m.M
	if aea < AL {
		qG = AL
		goto aS
	}
	AN = 0
	AO = m.G1
	aeb = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[57])))
	aec = *(*int32)(unsafe.Add(a, uint32(AO)+uint32(_consts[83])))
	aed = m.Env.PyDict_SetItem(m, bx, aeb, aec)
	a = m.M
	if aed < AN {
		qG = AN
		goto aS
	}
	AP = 0
	iF = m.G1
	aee = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[115])))
	aef = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[47])))
	aeg = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[1])))
	aeh = *(*int32)(unsafe.Add(a, uint32(iF)+uint32(_consts[116])))
	dl = Fn1605(m, iF+788464, AP, aee, aef, aeg, aeh)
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
	aei = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
	a = m.M
	aej = m.Env.PyList_Append(m, bM, dl)
	a = m.M
	aek = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(aek)+uint32(_consts[110])))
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
	fp = Fn1600(m, dk, b+52, -2147483647, AS)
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
	ael = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aem = m.G16
	aen = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(aen)+uint32(_consts[87])))
	if ael != aem {
		goto kz
	}
	aeo = m.Env.PyDict_SetItem(m, R, AX, fp)
	a = m.M
	AY = aeo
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
	aep = m.Env.PyObject_SetItem(m, R, AX, fp)
	a = m.M
	AY = aep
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
	aeq = m.G1
	aer = *(*int32)(unsafe.Add(a, uint32(aeq)+uint32(_consts[113])))
	dW = Fn1602(m, ax, aer, J, R)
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
	aes = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dW)
	a = m.M
	Fn1609(m, bM, dW)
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
	aet = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[1])))
	aeu = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[113])))
	aev = m.Env.PyDict_SetItem(m, aet, aeu, dW)
	a = m.M
	if !(A4 <= aev) {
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
	aew = m.G1
	aex = *(*int32)(unsafe.Add(a, uint32(aew)+uint32(_consts[111])))
	g7 = Fn1599(m, aex)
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
		Sc = 225
		Sd = g7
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
	a5 = Fn1603(m, bm)
	a = m.M
	if a5 != 0 {
		goto kD
	}
	Bh = 0
	Ok = 225
	Ol = Bh
	Om = Bh
	pQ = bm
kE:
	c4 = Ok
	c5 = 0
	c6 = Ol
	c7 = pQ
	c8 = Om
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
	ae = Rg
	af = Rh
	ag = Ri
	ah = Rj
	ai = 0
	aj = Rk
	ak = Rl
	goto f
eU:
	ca = Rd
	cb = Re
	cc = 0
	cd = bB
	ce = cz
	cf = bO
	cg = Rf
	goto i
a8:
	Rd = dr
	Re = 372
	Rf = qk
	goto eU
eV:
	Rc = 0
	kc = Q9
	kd = Ra
	ke = Rb
	kf = Rc
	kg = Rc
	goto H
a9:
	Q8 = 0
	ca = qf
	cb = qg
	cc = Q8
	cd = qh
	ce = Q8
	cf = qi
	cg = qj
	goto i
eW:
	mY = Q6
	mZ = Q7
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
	c4 = Q4
	c5 = Q5
	c6 = bQ
	c7 = 0
	c8 = cZ
	c9 = bR
	goto m
ba:
	Q3 = 0
	aS = 411
	aT = Q3
	aU = bQ
	aV = Q3
	aW = cZ
	aX = bR
	aY = dv
	goto g
eY:
	m4 = Q0
	m5 = Q1
	m6 = Q2
	m7 = bQ
	m8 = cZ
	m9 = bR
	goto ag
eZ:
	m4 = QX
	m5 = QY
	m6 = G
	m7 = bd
	m8 = QZ
	m9 = S
	goto ag
e0:
	f7 = QV
	f8 = G
	f9 = bd
	ga = 0
	gb = S
	gc = QW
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
	QU = 0
	QX = qd
	QY = QU
	QZ = QU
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
	m4 = QS
	m5 = QT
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
	nl = QR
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
	f = QK
	g = QL
	h = p9
	c = QM
	i = QN
	j = p9
	k = QO
	l = QP
	n = QQ
	o = p9
	goto b
e4:
	QK = Lc
	QL = lD
	QM = bs
	QN = c0
	QO = r
	QP = E
	QQ = T
	goto e3
w:
	QJ = 0
	f = fZ
	g = lD
	h = QJ
	c = bs
	i = c0
	j = bE
	k = r
	l = E
	n = T
	o = QJ
	goto b
at:
	QK = lY
	QL = lZ
	QM = l1
	QN = 0
	QO = l2
	QP = l3
	QQ = l4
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
	QI = 0
	nl = lS
	nm = QI
	nn = lT
	no = QI
	np = lU
	nq = lV
	nr = lW
	ns = lX
	goto ae
e5:
	lS = QG
	lT = bs
	lU = QH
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
	QF = 0
	ac = bF
	ad = QC
	ae = QF
	af = QF
	ag = QD
	ah = bS
	ai = dz
	aj = bu
	ak = QE
	goto f
e7:
	QC = QA
	QD = 0
	QE = QB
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
	ah = Qz
	ai = hJ
	aj = hJ
	ak = hJ
	goto f
U:
	Qy = 0
	c4 = jQ
	c5 = Qy
	c6 = Qy
	c7 = jR
	c8 = jS
	c9 = jT
	goto m
e9:
	jQ = Qv
	jR = Qw
	jS = 0
	jT = Qx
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
	eq = Qs
	er = aP
	es = Qt
	et = bg
	eu = bG
	ev = Qu
	goto q
fc:
	eq = 583
	er = bi
	es = H
	et = U
	eu = Qq
	ev = Qr
	goto q
fd:
	eq = 586
	er = bi
	es = H
	et = U
	eu = bH
	ev = Qp
	goto q
aw:
	p2 = 0
	f = lP
	g = Ou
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
	Qo = 0
	al = OI
	am = Qo
	an = Qo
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
	mx = Pb
	goto an
fe:
	Pq = 0
	al = Pk
	am = Pl
	an = Pm
	ao = Pq
	ap = Pn
	aq = Po
	ar = Pp
	as = Pq
	goto e
ff:
	Pj = 0
	Pk = Pf
	Pl = Pj
	Pm = Pj
	Pn = Pg
	Po = Ph
	Pp = Pi
	goto fe
fg:
	Pf = Pc
	Pg = Pd
	Ph = 0
	Pi = Pe
	goto ff
kH:
	On = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < On {
		goto fh
	}
	Oo = On + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Oo
	if Oo != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
fh:
	bi = Fn1604(m, U)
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
	by = Fn1604(m, a5)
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
	aeA = m.G1
	aeB = m.Env.PyDict_SetItemString(m, a6, aeA+96495, bm)
	a = m.M
	if Bm <= aeB {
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
	aey = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[47])))
	aez = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[118])))
	a6 = Fn1601(m, by, a5, Bk, Bk, aey, aez)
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
	aeC = m.G1
	aeD = *(*int32)(unsafe.Add(a, uint32(aeC)+uint32(_consts[14])))
	dX = Fn1599(m, aeD)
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
	aeE = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[119])))
	aeF = *(*int32)(unsafe.Add(a, uint32(Bq)+uint32(_consts[73])))
	aeG = m.Env.PyDict_SetItem(m, bZ, aeE, aeF)
	a = m.M
	if aeG < Bp {
		mt = Bp
		goto ao
	}
	Br = 0
	Bs = m.G1
	aeH = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[48])))
	aeI = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[39])))
	aeJ = m.Env.PyDict_SetItem(m, bZ, aeH, aeI)
	a = m.M
	if aeJ < Br {
		mt = Br
		goto ao
	}
	Bt = 0
	Bu = m.G1
	aeK = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[120])))
	aeL = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[121])))
	aeM = m.Env.PyDict_SetItem(m, bZ, aeK, aeL)
	a = m.M
	if aeM < Bt {
		mt = Bt
		goto ao
	}
	Bv = 0
	Bw = m.G1
	aeN = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[57])))
	aeO = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[83])))
	aeP = m.Env.PyDict_SetItem(m, bZ, aeN, aeO)
	a = m.M
	if aeP < Bv {
		mt = Bv
		goto ao
	}
	iH = m.G1
	aeQ = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[122])))
	aeR = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[47])))
	aeS = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[1])))
	aeT = *(*int32)(unsafe.Add(a, uint32(iH)+uint32(_consts[123])))
	dY = Fn1605(m, iH+788480, 0, aeQ, aeR, aeS, aeT)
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
	aeU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
	a = m.M
	aeV = m.G1
	oy = *(*int32)(unsafe.Add(a, uint32(aeV)+uint32(_consts[69])))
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
	fq = Fn1600(m, dX, b+52, -2147483647, Bz)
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
	aeW = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	aeX = m.G16
	aeY = m.G1
	BF = *(*int32)(unsafe.Add(a, uint32(aeY)+uint32(_consts[124])))
	if aeW != aeX {
		goto kN
	}
	aeZ = m.Env.PyDict_SetItem(m, a6, BF, fq)
	a = m.M
	BG = aeZ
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
	ae0 = m.Env.PyObject_SetItem(m, a6, BF, fq)
	a = m.M
	BG = ae0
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
	ae1 = m.G1
	ae2 = *(*int32)(unsafe.Add(a, uint32(ae1)+uint32(_consts[117])))
	fr = Fn1602(m, by, ae2, a5, a6)
	a = m.M
	if fr == 0 {
		qD = BJ
		goto aT
	}
	ae3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fr)
	a = m.M
	BK = m.G1
	ae4 = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[1])))
	ae5 = *(*int32)(unsafe.Add(a, uint32(BK)+uint32(_consts[117])))
	ae6 = m.Env.PyDict_SetItem(m, ae4, ae5, fr)
	a = m.M
	if !(0 <= ae6) {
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
	ae7 = m.G1
	ae8 = *(*int32)(unsafe.Add(a, uint32(ae7)+uint32(_consts[117])))
	g8 = Fn1599(m, ae8)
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
		R8 = BT
		R9 = BT
		Sa = g8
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
	ay = Fn1603(m, a7)
	a = m.M
	if ay == 0 {
		R8 = a7
		R9 = 0
		Sa = a7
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
	Z = Fn1604(m, ay)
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
	af1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dZ)
	a = m.M
	Fn1609(m, bn, dZ)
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
	af2 = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[1])))
	af3 = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[125])))
	af4 = m.Env.PyDict_SetItem(m, af2, af3, dZ)
	a = m.M
	if Cy <= af4 {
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
	afb = m.G1
	afc = m.Env.PyDict_SetItemString(m, z, afb+96495, a7)
	a = m.M
	if 0 <= afc {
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
	ae9 = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[47])))
	afa = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[126])))
	z = Fn1601(m, Z, ay, B0, B0, ae9, afa)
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
	afd = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[79])))
	afe = *(*int32)(unsafe.Add(a, uint32(B7)+uint32(_consts[80])))
	aff = m.Env.PyDict_SetItem(m, b0, afd, afe)
	a = m.M
	if aff < B5 {
		ms = B5
		goto ap
	}
	B8 = 0
	B9 = m.G1
	afg = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[81])))
	afh = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[80])))
	afi = m.Env.PyDict_SetItem(m, b0, afg, afh)
	a = m.M
	if afi < B8 {
		ms = B8
		goto ap
	}
	Ca = 0
	Cb = m.G1
	afj = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[82])))
	afk = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[80])))
	afl = m.Env.PyDict_SetItem(m, b0, afj, afk)
	a = m.M
	if afl < Ca {
		ms = Ca
		goto ap
	}
	Cc = 0
	Cd = m.G1
	afm = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[57])))
	afn = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[83])))
	afo = m.Env.PyDict_SetItem(m, b0, afm, afn)
	a = m.M
	if afo < Cc {
		ms = Cc
		goto ap
	}
	iJ = m.G1
	afp = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[127])))
	afq = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[47])))
	afr = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[1])))
	afs = *(*int32)(unsafe.Add(a, uint32(iJ)+uint32(_consts[128])))
	cp = Fn1605(m, iJ+788496, 0, afp, afq, afr, afs)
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
	aft = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cp)
	a = m.M
	afu = m.Env.PyList_Append(m, bn, cp)
	a = m.M
	afv = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(afv)+uint32(_consts[86])))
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
	afw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	afx = m.G16
	afy = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(afy)+uint32(_consts[87])))
	if afw != afx {
		goto kX
	}
	afz = m.Env.PyDict_SetItem(m, z, Cf, cp)
	a = m.M
	Cg = afz
kY:
	Ch = 0
	if Ch <= Cg {
		goto kZ
	}
	R0 = ay
	R1 = 248
	R2 = cp
	R3 = bn
	R4 = Ch
	R5 = z
	R6 = Z
	goto c1
kX:
	afA = m.Env.PyObject_SetItem(m, z, Cf, cp)
	a = m.M
	Cg = afA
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
	afB = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[119])))
	afC = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[73])))
	afD = m.Env.PyDict_SetItem(m, cq, afB, afC)
	a = m.M
	if afD < 0 {
		goto M
	}
	Cm = m.G1
	afE = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[48])))
	afF = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[39])))
	afG = m.Env.PyDict_SetItem(m, cq, afE, afF)
	a = m.M
	if afG < 0 {
		goto M
	}
	Cn = m.G1
	afH = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[120])))
	afI = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[121])))
	afJ = m.Env.PyDict_SetItem(m, cq, afH, afI)
	a = m.M
	if afJ < 0 {
		goto M
	}
	Co = m.G1
	afK = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[57])))
	afL = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[83])))
	afM = m.Env.PyDict_SetItem(m, cq, afK, afL)
	a = m.M
	if afM < 0 {
		goto M
	}
	iL = m.G1
	Cp = 0
	afN = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[129])))
	afO = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[47])))
	afP = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[1])))
	afQ = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[130])))
	cr = Fn1605(m, iL+788512, Cp, afN, afO, afP, afQ)
	a = m.M
	if cr == Cp {
		goto M
	}
	afR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
	a = m.M
	afS = m.Env.PyList_Append(m, bn, cr)
	a = m.M
	afT = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(afT)+uint32(_consts[69])))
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
	afU = *(*int32)(unsafe.Add(a, uint32(z)+4))
	afV = m.G16
	afW = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(afW)+uint32(_consts[124])))
	if afU != afV {
		goto k1
	}
	afX = m.Env.PyDict_SetItem(m, z, Cr, cr)
	a = m.M
	Cs = afX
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
	afY = m.Env.PyObject_SetItem(m, z, Cr, cr)
	a = m.M
	Cs = afY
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
	afZ = m.G1
	af0 = *(*int32)(unsafe.Add(a, uint32(afZ)+uint32(_consts[125])))
	dZ = Fn1602(m, Z, af0, ay, z)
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
	af5 = m.G1
	af6 = *(*int32)(unsafe.Add(a, uint32(af5)+uint32(_consts[93])))
	g9 = Fn1599(m, af6)
	a = m.M
	if g9 == 0 {
		d = 1
		e = 265
		goto a
	}
	af7 = m.G1
	af8 = *(*int32)(unsafe.Add(a, uint32(af7)+uint32(_consts[117])))
	ha = Fn1599(m, af8)
	a = m.M
	if ha == 0 {
		CI = 0
		RY = CI
		RZ = CI
		goto c2
	}
	fs = Fn1607(m, g9, ha)
	a = m.M
	if fs == 0 {
		RY = 0
		RZ = ha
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
	af9 = m.G1
	aga = *(*int32)(unsafe.Add(a, uint32(af9)+uint32(_consts[117])))
	hb = Fn1599(m, aga)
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
	K = Fn1603(m, a8)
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
	az = Fn1604(m, K)
	a = m.M
	if az == 0 {
		RU = a8
		RV = oF
		RW = K
		goto c3
	}
	CU = m.G1
	CV = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[131])))
	agb = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[47])))
	B = Fn1601(m, az, K, CV, CV, agb, 0)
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
	agc = m.G1
	agd = m.Env.PyDict_SetItemString(m, B, agc+96495, a8)
	a = m.M
	if !(CX <= agd) {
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
	age = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[119])))
	agf = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[73])))
	agg = m.Env.PyDict_SetItem(m, bo, age, agf)
	a = m.M
	if agg < C0 {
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
	agh = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[48])))
	agi = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[39])))
	agj = m.Env.PyDict_SetItem(m, bo, agh, agi)
	a = m.M
	if agj < C2 {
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
	agk = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[120])))
	agl = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[121])))
	agm = m.Env.PyDict_SetItem(m, bo, agk, agl)
	a = m.M
	if agm < C4 {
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
	agn = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[57])))
	ago = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[83])))
	agp = m.Env.PyDict_SetItem(m, bo, agn, ago)
	a = m.M
	if agp < C6 {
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
	agq = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[132])))
	agr = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[47])))
	ags = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[1])))
	agt = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[133])))
	cU = Fn1605(m, iN+788528, oG, agq, agr, ags, agt)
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
	agu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cU)
	a = m.M
	agv = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(agv)+uint32(_consts[69])))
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
	agw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	agx = m.G16
	agy = m.G1
	C9 = *(*int32)(unsafe.Add(a, uint32(agy)+uint32(_consts[124])))
	if agw != agx {
		goto k7
	}
	agz = m.Env.PyDict_SetItem(m, B, C9, cU)
	a = m.M
	Da = agz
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
	agA = m.Env.PyObject_SetItem(m, B, C9, cU)
	a = m.M
	Da = agA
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
	agB = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[97])))
	agC = *(*int32)(unsafe.Add(a, uint32(Df)+uint32(_consts[98])))
	agD = m.Env.PyDict_SetItem(m, dm, agB, agC)
	a = m.M
	if agD < De {
		qt = De
		goto aW
	}
	Dg = 0
	Dh = m.G1
	agE = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[57])))
	agF = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[117])))
	agG = m.Env.PyDict_SetItem(m, dm, agE, agF)
	a = m.M
	if agG < Dg {
		qt = Dg
		goto aW
	}
	oJ = 0
	iP = m.G1
	agH = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[134])))
	agI = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[47])))
	agJ = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[1])))
	agK = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[135])))
	dn = Fn1605(m, iP+788544, oJ, agH, agI, agJ, agK)
	a = m.M
	if dn == oJ {
		qt = oJ
		goto aW
	}
	agL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dn)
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
	agM = *(*int32)(unsafe.Add(a, uint32(B)+4))
	agN = m.G16
	agO = m.G1
	Di = *(*int32)(unsafe.Add(a, uint32(agO)+uint32(_consts[104])))
	if agM != agN {
		goto la
	}
	agP = m.Env.PyDict_SetItem(m, B, Di, dn)
	a = m.M
	Dj = agP
lb:
	if Dj < 0 {
		RP = dn
		RQ = oI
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
	agR = m.G1
	agS = *(*int32)(unsafe.Add(a, uint32(agR)+uint32(_consts[131])))
	fu = Fn1602(m, az, agS, K, B)
	a = m.M
	if fu == 0 {
		qu = Dm
		goto aV
	}
	agT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
	a = m.M
	Dn = m.G1
	agU = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[1])))
	agV = *(*int32)(unsafe.Add(a, uint32(Dn)+uint32(_consts[131])))
	agW = m.Env.PyDict_SetItem(m, agU, agV, fu)
	a = m.M
	if agW < 0 {
		RP = fu
		RQ = Dm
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
	agX = m.G1
	agY = *(*int32)(unsafe.Add(a, uint32(agX)+uint32(_consts[111])))
	hc = Fn1599(m, agY)
	a = m.M
	if hc != 0 {
		goto lc
	}
	d = 1
	e = 284
	goto a
la:
	agQ = m.Env.PyObject_SetItem(m, B, Di, dn)
	a = m.M
	Dj = agQ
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
	aa = Fn1603(m, aA)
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
	bp = Fn1604(m, aa)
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
	agZ = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[47])))
	ag0 = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[137])))
	aB = Fn1601(m, bp, aa, DD, DD, agZ, ag0)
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
	ag1 = m.G1
	ag2 = m.Env.PyDict_SetItemString(m, aB, ag1+96495, aA)
	a = m.M
	if !(DE <= ag2) {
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
	ag3 = m.G1
	ag4 = *(*int32)(unsafe.Add(a, uint32(ag3)+uint32(_consts[14])))
	fv = Fn1599(m, ag4)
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
	ag5 = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[119])))
	ag6 = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[73])))
	ag7 = m.Env.PyDict_SetItem(m, cs, ag5, ag6)
	a = m.M
	if ag7 < DJ {
		jY = DJ
		goto N
	}
	DL = 0
	DM = m.G1
	ag8 = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[48])))
	ag9 = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[39])))
	aha = m.Env.PyDict_SetItem(m, cs, ag8, ag9)
	a = m.M
	if aha < DL {
		jY = DL
		goto N
	}
	DN = 0
	DO = m.G1
	ahb = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[120])))
	ahc = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[121])))
	ahd = m.Env.PyDict_SetItem(m, cs, ahb, ahc)
	a = m.M
	if ahd < DN {
		jY = DN
		goto N
	}
	DP = 0
	DQ = m.G1
	ahe = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[57])))
	ahf = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[83])))
	ahg = m.Env.PyDict_SetItem(m, cs, ahe, ahf)
	a = m.M
	if ahg < DP {
		jY = DP
		goto N
	}
	oL = 0
	iT = m.G1
	ahh = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[138])))
	ahi = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[47])))
	ahj = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[1])))
	ahk = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[139])))
	d0 = Fn1605(m, iT+788560, oL, ahh, ahi, ahj, ahk)
	a = m.M
	if d0 == oL {
		jY = oL
		goto N
	}
	ahl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d0)
	a = m.M
	ahm = m.G1
	oM = *(*int32)(unsafe.Add(a, uint32(ahm)+uint32(_consts[69])))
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
	fw = Fn1600(m, fv, b+52, -2147483647, DS)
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
		RF = aB
		RG = iS
		RH = aa
		RI = bp
		goto c6
	}
	ahn = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aho = m.G16
	ahp = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(ahp)+uint32(_consts[124])))
	if ahn != aho {
		goto lg
	}
	ahq = m.Env.PyDict_SetItem(m, aB, DX, fw)
	a = m.M
	DY = ahq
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
	ahr = m.Env.PyObject_SetItem(m, aB, DX, fw)
	a = m.M
	DY = ahr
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
	ahs = m.G1
	aht = *(*int32)(unsafe.Add(a, uint32(ahs)+uint32(_consts[136])))
	fx = Fn1602(m, bp, aht, aa, aB)
	a = m.M
	if fx == 0 {
		RJ = aB
		RK = 284
		RL = aa
		RM = 0
		RN = bp
		goto c5
	}
	ahu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fx)
	a = m.M
	D1 = m.G1
	ahv = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[1])))
	ahw = *(*int32)(unsafe.Add(a, uint32(D1)+uint32(_consts[136])))
	ahx = m.Env.PyDict_SetItem(m, ahv, ahw, fx)
	a = m.M
	if !(0 <= ahx) {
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
	ahy = m.G1
	ahz = *(*int32)(unsafe.Add(a, uint32(ahy)+uint32(_consts[136])))
	hd = Fn1599(m, ahz)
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
		RB = Ea
		RC = hd
		RD = oN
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
	L = Fn1603(m, aC)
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
	aD = Fn1604(m, L)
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
	ahA = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[47])))
	ahB = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[141])))
	C = Fn1601(m, aD, L, Eg, Eg, ahA, ahB)
	a = m.M
	if C == 0 {
		RF = L
		RG = iX
		RH = aD
		RI = aC
		goto c6
	}
	if L == aC {
		goto lk
	}
	Eh = 0
	ahC = m.G1
	ahD = m.Env.PyDict_SetItemString(m, C, ahC+96495, aC)
	a = m.M
	if ahD < Eh {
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
		Rv = L
		Rw = iX
		Rx = aD
		Ry = ll
		Rz = C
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
	ahE = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[79])))
	ahF = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[80])))
	ahG = m.Env.PyDict_SetItem(m, ct, ahE, ahF)
	a = m.M
	if ahG < Ek {
		jX = Ek
		goto O
	}
	Em = 0
	En = m.G1
	ahH = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[81])))
	ahI = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[80])))
	ahJ = m.Env.PyDict_SetItem(m, ct, ahH, ahI)
	a = m.M
	if ahJ < Em {
		jX = Em
		goto O
	}
	Eo = 0
	Ep = m.G1
	ahK = *(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[82])))
	ahL = *(*int32)(unsafe.Add(a, uint32(Ep)+uint32(_consts[80])))
	ahM = m.Env.PyDict_SetItem(m, ct, ahK, ahL)
	a = m.M
	if ahM < Eo {
		jX = Eo
		goto O
	}
	Eq = 0
	Er = m.G1
	ahN = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[57])))
	ahO = *(*int32)(unsafe.Add(a, uint32(Er)+uint32(_consts[83])))
	ahP = m.Env.PyDict_SetItem(m, ct, ahN, ahO)
	a = m.M
	if ahP < Eq {
		jX = Eq
		goto O
	}
	oP = 0
	iY = m.G1
	ahQ = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[142])))
	ahR = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[47])))
	ahS = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[1])))
	ahT = *(*int32)(unsafe.Add(a, uint32(iY)+uint32(_consts[143])))
	cu = Fn1605(m, iY+788576, oP, ahQ, ahR, ahS, ahT)
	a = m.M
	if cu == oP {
		jX = oP
		goto O
	}
	ahU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	ahV = m.Env.PyList_Append(m, bz, cu)
	a = m.M
	ahW = m.G1
	oQ = *(*int32)(unsafe.Add(a, uint32(ahW)+uint32(_consts[86])))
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
	ahX = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ahY = m.G16
	ahZ = m.G1
	Et = *(*int32)(unsafe.Add(a, uint32(ahZ)+uint32(_consts[87])))
	if ahX != ahY {
		goto lm
	}
	ah0 = m.Env.PyDict_SetItem(m, C, Et, cu)
	a = m.M
	Eu = ah0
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
	ah1 = m.Env.PyObject_SetItem(m, C, Et, cu)
	a = m.M
	Eu = ah1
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
	ah2 = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[119])))
	ah3 = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[73])))
	ah4 = m.Env.PyDict_SetItem(m, cv, ah2, ah3)
	a = m.M
	if ah4 < Ex {
		jW = Ex
		goto P
	}
	Ez = 0
	EA = m.G1
	ah5 = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[48])))
	ah6 = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[39])))
	ah7 = m.Env.PyDict_SetItem(m, cv, ah5, ah6)
	a = m.M
	if ah7 < Ez {
		jW = Ez
		goto P
	}
	EB = 0
	EC = m.G1
	ah8 = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[120])))
	ah9 = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[121])))
	aia = m.Env.PyDict_SetItem(m, cv, ah8, ah9)
	a = m.M
	if aia < EB {
		jW = EB
		goto P
	}
	ED = 0
	EE = m.G1
	aib = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[57])))
	aic = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[83])))
	aid = m.Env.PyDict_SetItem(m, cv, aib, aic)
	a = m.M
	if aid < ED {
		jW = ED
		goto P
	}
	oR = 0
	i0 = m.G1
	aie = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[144])))
	aif = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[47])))
	aig = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[1])))
	aih = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[145])))
	cw = Fn1605(m, i0+788592, oR, aie, aif, aig, aih)
	a = m.M
	if cw == oR {
		jW = oR
		goto P
	}
	aii = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	aij = m.Env.PyList_Append(m, bz, cw)
	a = m.M
	aik = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(aik)+uint32(_consts[69])))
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
	ail = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aim = m.G16
	ain = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(ain)+uint32(_consts[124])))
	if ail != aim {
		goto lq
	}
	aio = m.Env.PyDict_SetItem(m, C, EG, cw)
	a = m.M
	EH = aio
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
	aip = m.Env.PyObject_SetItem(m, C, EG, cw)
	a = m.M
	EH = aip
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
	aiq = m.G1
	air = *(*int32)(unsafe.Add(a, uint32(aiq)+uint32(_consts[140])))
	d1 = Fn1602(m, aD, air, L, C)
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
	ais = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d1)
	a = m.M
	Fn1609(m, bz, d1)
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
	ait = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[1])))
	aiu = *(*int32)(unsafe.Add(a, uint32(EM)+uint32(_consts[140])))
	aiv = m.Env.PyDict_SetItem(m, ait, aiu, d1)
	a = m.M
	if !(0 <= aiv) {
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
	aiw = m.G1
	aix = *(*int32)(unsafe.Add(a, uint32(aiw)+uint32(_consts[93])))
	fy = Fn1599(m, aix)
	a = m.M
	if fy == 0 {
		d = 1
		e = 328
		goto a
	}
	aiy = m.G1
	aiz = *(*int32)(unsafe.Add(a, uint32(aiy)+uint32(_consts[136])))
	hf = Fn1599(m, aiz)
	a = m.M
	if hf == 0 {
		hN = fy
		hO = 328
		hP = 0
		goto y
	}
	fz = Fn1607(m, fy, hf)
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
	akj = *(*int32)(unsafe.Add(a, uint32(G2)+uint32(_consts[47])))
	bO = Fn1601(m, cz, bB, G4, G4, akj, GZ)
	a = m.M
	if bO != 0 {
		goto lw
	}
	G9 = 0
	ca = aG
	cb = jb
	cc = G9
	cd = bB
	ce = cz
	cf = G9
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
	aiA = m.G1
	aiB = *(*int32)(unsafe.Add(a, uint32(aiA)+uint32(_consts[136])))
	hg = Fn1599(m, aiB)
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
	ab = Fn1603(m, aE)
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
	bq = Fn1604(m, ab)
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
	aiC = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[47])))
	N = Fn1601(m, bq, ab, Fb, Fb, aiC, E9)
	a = m.M
	if N == 0 {
		Rv = aE
		Rw = 328
		Rx = bq
		Ry = E9
		Rz = ab
		goto c8
	}
	if ab == aE {
		goto ly
	}
	Fc = 0
	aiD = m.G1
	aiE = m.Env.PyDict_SetItemString(m, N, aiD+96495, aE)
	a = m.M
	if !(Fc <= aiE) {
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
		Rt = oU
		goto c9
	}
	Ff = 0
	Fg = m.G1
	aiF = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[119])))
	aiG = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[73])))
	aiH = m.Env.PyDict_SetItem(m, cx, aiF, aiG)
	a = m.M
	if aiH < Ff {
		jV = Ff
		goto Q
	}
	Fh = 0
	Fi = m.G1
	aiI = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[48])))
	aiJ = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[39])))
	aiK = m.Env.PyDict_SetItem(m, cx, aiI, aiJ)
	a = m.M
	if aiK < Fh {
		jV = Fh
		goto Q
	}
	Fj = 0
	Fk = m.G1
	aiL = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[120])))
	aiM = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[121])))
	aiN = m.Env.PyDict_SetItem(m, cx, aiL, aiM)
	a = m.M
	if aiN < Fj {
		jV = Fj
		goto Q
	}
	Fl = 0
	Fm = m.G1
	aiO = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[57])))
	aiP = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[83])))
	aiQ = m.Env.PyDict_SetItem(m, cx, aiO, aiP)
	a = m.M
	if aiQ < Fl {
		jV = Fl
		goto Q
	}
	oV = 0
	i2 = m.G1
	aiR = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[148])))
	aiS = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[47])))
	aiT = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[1])))
	aiU = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[149])))
	cV = Fn1605(m, i2+788608, oV, aiR, aiS, aiT, aiU)
	a = m.M
	if cV == oV {
		jV = oV
		goto Q
	}
	aiV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	aiW = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(aiW)+uint32(_consts[69])))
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
	aiX = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aiY = m.G16
	aiZ = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(aiZ)+uint32(_consts[124])))
	if aiX != aiY {
		goto lA
	}
	ai0 = m.Env.PyDict_SetItem(m, N, Fo, cV)
	a = m.M
	Fp = ai0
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
	ai1 = m.Env.PyObject_SetItem(m, N, Fo, cV)
	a = m.M
	Fp = ai1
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
		Rt = oX
		goto c9
	}
	Ft = 0
	Fu = m.G1
	ai2 = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[97])))
	ai3 = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[98])))
	ai4 = m.Env.PyDict_SetItem(m, do, ai2, ai3)
	a = m.M
	if ai4 < Ft {
		qs = Ft
		goto aX
	}
	Fv = 0
	Fw = m.G1
	ai5 = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[57])))
	ai6 = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[136])))
	ai7 = m.Env.PyDict_SetItem(m, do, ai5, ai6)
	a = m.M
	if ai7 < Fv {
		qs = Fv
		goto aX
	}
	oY = 0
	i4 = m.G1
	ai8 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[150])))
	ai9 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[47])))
	aja = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[1])))
	ajb = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[151])))
	dp = Fn1605(m, i4+788624, oY, ai8, ai9, aja, ajb)
	a = m.M
	if dp == oY {
		qs = oY
		goto aX
	}
	ajc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dp)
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
	ajd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aje = m.G16
	ajf = m.G1
	Fx = *(*int32)(unsafe.Add(a, uint32(ajf)+uint32(_consts[104])))
	if ajd != aje {
		goto lD
	}
	ajg = m.Env.PyDict_SetItem(m, N, Fx, dp)
	a = m.M
	Fy = ajg
lE:
	if Fy < 0 {
		Rn = dp
		Ro = oX
		Rp = bq
		Rq = N
		Rr = ab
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
	aji = m.G1
	ajj = *(*int32)(unsafe.Add(a, uint32(aji)+uint32(_consts[147])))
	fB = Fn1602(m, bq, ajj, ab, N)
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
	ajh = m.Env.PyObject_SetItem(m, N, Fx, dp)
	a = m.M
	Fy = ajh
	goto lE
lF:
	ajk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fB)
	a = m.M
	FC = m.G1
	ajl = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[1])))
	ajm = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[147])))
	ajn = m.Env.PyDict_SetItem(m, ajl, ajm, fB)
	a = m.M
	if !(0 <= ajn) {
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
	ajo = m.G1
	ajp = *(*int32)(unsafe.Add(a, uint32(ajo)+uint32(_consts[113])))
	hh = Fn1599(m, ajp)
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
	bN = Fn1603(m, aF)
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
	cW = Fn1604(m, bN)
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
	ajq = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[47])))
	ajr = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[153])))
	dq = Fn1601(m, cW, bN, FS, FS, ajq, ajr)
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
	ajs = m.G1
	ajt = m.Env.PyDict_SetItemString(m, dq, ajs+96495, aF)
	a = m.M
	if ajt < 0 {
		Rn = dq
		Ro = ln
		Rp = aF
		Rq = bN
		Rr = cW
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
	aju = m.G1
	ajv = *(*int32)(unsafe.Add(a, uint32(aju)+uint32(_consts[152])))
	fC = Fn1602(m, cW, ajv, bN, dq)
	a = m.M
	if fC == 0 {
		o0 = 0
		R0 = dq
		R1 = 347
		R2 = bN
		R3 = o0
		R4 = o0
		R5 = o0
		R6 = cW
		goto c1
	}
	ajw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	FV = 0
	FW = m.G1
	ajx = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[1])))
	ajy = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[152])))
	ajz = m.Env.PyDict_SetItem(m, ajx, ajy, fC)
	a = m.M
	if !(FV <= ajz) {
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
	ajA = m.G1
	ajB = *(*int32)(unsafe.Add(a, uint32(ajA)+uint32(_consts[152])))
	hj = Fn1599(m, ajB)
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
	ba = Fn1603(m, a9)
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
	bA = Fn1604(m, ba)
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
	ajE = m.G1
	ajF = m.Env.PyDict_SetItemString(m, bb, ajE+96495, a9)
	a = m.M
	if Gg <= ajF {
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
	ajC = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[47])))
	ajD = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[155])))
	bb = Fn1601(m, bA, ba, Ga, Ga, ajC, ajD)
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
	ajG = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[79])))
	ajH = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[80])))
	ajI = m.Env.PyDict_SetItem(m, b1, ajG, ajH)
	a = m.M
	if ajI < Gj {
		hM = Gj
		goto A
	}
	Gl = 0
	Gm = m.G1
	ajJ = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[106])))
	ajK = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[107])))
	ajL = m.Env.PyDict_SetItem(m, b1, ajJ, ajK)
	a = m.M
	if ajL < Gl {
		hM = Gl
		goto A
	}
	Gn = 0
	Go = m.G1
	ajM = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[81])))
	ajN = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[80])))
	ajO = m.Env.PyDict_SetItem(m, b1, ajM, ajN)
	a = m.M
	if ajO < Gn {
		hM = Gn
		goto A
	}
	Gp = 0
	Gq = m.G1
	ajP = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[82])))
	ajQ = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[80])))
	ajR = m.Env.PyDict_SetItem(m, b1, ajP, ajQ)
	a = m.M
	if ajR < Gp {
		hM = Gp
		goto A
	}
	Gr = 0
	Gs = m.G1
	ajS = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[57])))
	ajT = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[83])))
	ajU = m.Env.PyDict_SetItem(m, b1, ajS, ajT)
	a = m.M
	if ajU < Gr {
		hM = Gr
		goto A
	}
	o5 = 0
	i8 = m.G1
	ajV = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[156])))
	ajW = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[47])))
	ajX = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[1])))
	ajY = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[157])))
	cy = Fn1605(m, i8+788640, o5, ajV, ajW, ajX, ajY)
	a = m.M
	if cy == o5 {
		hM = o5
		goto A
	}
	ajZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	aj0 = m.Env.PyList_Append(m, cX, cy)
	a = m.M
	aj1 = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(aj1)+uint32(_consts[110])))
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
	aj2 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	aj3 = m.G16
	aj4 = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(aj4)+uint32(_consts[87])))
	if aj2 != aj3 {
		goto lN
	}
	aj5 = m.Env.PyDict_SetItem(m, bb, Gu, cy)
	a = m.M
	Gv = aj5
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
	aj6 = m.Env.PyObject_SetItem(m, bb, Gu, cy)
	a = m.M
	Gv = aj6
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
	aj7 = m.G1
	aj8 = *(*int32)(unsafe.Add(a, uint32(aj7)+uint32(_consts[154])))
	d2 = Fn1602(m, bA, aj8, ba, bb)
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
	aj9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d2)
	a = m.M
	Fn1609(m, cX, d2)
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
	aka = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[1])))
	akb = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[154])))
	akc = m.Env.PyDict_SetItem(m, aka, akb, d2)
	a = m.M
	if !(0 <= akc) {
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
	akd = m.G1
	ake = *(*int32)(unsafe.Add(a, uint32(akd)+uint32(_consts[105])))
	hk = Fn1599(m, ake)
	a = m.M
	if hk == 0 {
		d = 1
		e = 371
		goto a
	}
	akf = m.G1
	akg = *(*int32)(unsafe.Add(a, uint32(akf)+uint32(_consts[152])))
	hl = Fn1599(m, akg)
	a = m.M
	if hl == 0 {
		hm = 0
		Rg = hm
		Rh = hm
		Ri = hm
		Rj = hm
		Rk = hm
		Rl = hm
		goto eT
	}
	fD = Fn1607(m, hk, hl)
	a = m.M
	if fD == 0 {
		ja = 0
		Rg = ja
		Rh = hl
		Ri = ja
		Rj = ja
		Rk = ja
		Rl = ja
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
	akh = m.G1
	aki = *(*int32)(unsafe.Add(a, uint32(akh)+uint32(_consts[152])))
	hn = Fn1599(m, aki)
	a = m.M
	if hn == o7 {
		RB = GN
		RC = fD
		RD = o7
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
	bB = Fn1603(m, aG)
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
	cz = Fn1604(m, bB)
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
	Ha = 0
	akk = m.G1
	akl = m.Env.PyDict_SetItemString(m, bO, akk+96495, aG)
	a = m.M
	if akl < Ha {
		Rd = aG
		Re = jb
		Rf = Ha
		goto eU
	}
lR:
	Hb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < Hb {
		goto gI
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = Hc
	if Hc != 0 {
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
	Hm = 372
	Hn = 0
lT:
	nt = Hm
	nu = Hn
	nv = bB
	nw = cz
	nx = bO
	goto ad
lU:
	akE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fE)
	a = m.M
	Ho = 0
	Hp = m.G1
	akF = *(*int32)(unsafe.Add(a, uint32(Hp)+uint32(_consts[1])))
	akG = *(*int32)(unsafe.Add(a, uint32(Hp)+uint32(_consts[146])))
	akH = m.Env.PyDict_SetItem(m, akF, akG, fE)
	a = m.M
	if Ho <= akH {
		goto lV
	}
	lr = 0
	f = Ho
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
	Hd = 0
	He = m.G1
	akm = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[97])))
	akn = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[98])))
	ako = m.Env.PyDict_SetItem(m, dr, akm, akn)
	a = m.M
	if ako < Hd {
		qk = Hd
		goto a8
	}
	Hf = 0
	Hg = m.G1
	akp = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[57])))
	akq = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[152])))
	akr = m.Env.PyDict_SetItem(m, dr, akp, akq)
	a = m.M
	if akr < Hf {
		qk = Hf
		goto a8
	}
	o8 = 0
	jc = m.G1
	aks = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[158])))
	akt = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[47])))
	aku = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[1])))
	akv = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[159])))
	ds = Fn1605(m, jc+788656, o8, aks, akt, aku, akv)
	a = m.M
	if ds == o8 {
		qk = o8
		goto a8
	}
	akw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ds)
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
	akx = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	aky = m.G16
	akz = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(akz)+uint32(_consts[104])))
	if akx != aky {
		goto lW
	}
	akA = m.Env.PyDict_SetItem(m, bO, Hh, ds)
	a = m.M
	Hi = akA
lX:
	Hj = 0
	if Hj <= Hi {
		goto lY
	}
	lq = 0
	f = Hj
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
	akB = m.Env.PyObject_SetItem(m, bO, Hh, ds)
	a = m.M
	Hi = akB
	goto lX
lY:
	Hk = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < Hk {
		goto gJ
	}
	Hl = Hk + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = Hl
	if Hl != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
gJ:
	akC = m.G1
	akD = *(*int32)(unsafe.Add(a, uint32(akC)+uint32(_consts[146])))
	fE = Fn1602(m, cz, akD, bB, bO)
	a = m.M
	if fE != 0 {
		goto lU
	}
	Hm = jb
	Hn = 0
	goto lT
lV:
	Hq = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < Hq {
		goto gK
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = Hr
	if Hr != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
gK:
	Hs = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Hs {
		goto gL
	}
	Ht = Hs + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = Ht
	if Ht != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
gL:
	Hu = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < Hu {
		goto gM
	}
	Hv = Hu + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = Hv
	if Hv != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
gM:
	Hw = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < Hw {
		goto gN
	}
	Hx = Hw + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = Hx
	if Hx != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
gN:
	akI = m.G1
	akJ = *(*int32)(unsafe.Add(a, uint32(akI)+uint32(_consts[113])))
	hp = Fn1599(m, akJ)
	a = m.M
	if hp == 0 {
		d = 1
		e = 382
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hp
	je = 0
	Hy = 382
	aH = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aH == je {
		Q9 = je
		Ra = Hy
		Rb = hp
		goto eV
	}
	Hz = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < Hz {
		goto gO
	}
	HA = Hz + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = HA
	if HA != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
gO:
	HB = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < HB {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = HB + 1
lZ:
	bP = Fn1603(m, aH)
	a = m.M
	if bP == 0 {
		hq = 0
		f = je
		g = Hy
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
	HC = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < HC {
		goto gP
	}
	HD = HC + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = HD
	if HD != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
gP:
	cY = Fn1604(m, bP)
	a = m.M
	if cY == 0 {
		dL = 382
		dM = aH
		dN = bP
		goto t
	}
	ls = 382
	o9 = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[160])))
	akK = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[47])))
	akL = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[161])))
	dt = Fn1601(m, cY, bP, HE, HE, akK, akL)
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
	akM = m.G1
	akN = m.Env.PyDict_SetItemString(m, dt, akM+96495, aH)
	a = m.M
	if !(0 <= akN) {
		hQ = ls
		hR = cY
		hS = aH
		hT = bP
		hU = dt
		goto x
	}
l0:
	HF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < HF {
		goto gQ
	}
	HG = HF + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = HG
	if HG != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
gQ:
	akO = m.G1
	akP = *(*int32)(unsafe.Add(a, uint32(akO)+uint32(_consts[160])))
	fF = Fn1602(m, cY, akP, bP, dt)
	a = m.M
	if fF == 0 {
		qf = je
		qg = ls
		qh = cY
		qi = bP
		qj = dt
		goto a9
	}
	akQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
	a = m.M
	HH = 0
	HI = m.G1
	akR = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[1])))
	akS = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[160])))
	akT = m.Env.PyDict_SetItem(m, akR, akS, fF)
	a = m.M
	if !(HH <= akT) {
		ca = HH
		cb = ls
		cc = 0
		cd = cY
		ce = fF
		cf = bP
		cg = dt
		goto i
	}
	HJ = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < HJ {
		goto gR
	}
	HK = HJ + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = HK
	if HK != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
gR:
	HL = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < HL {
		goto gS
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = HM
	if HM != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
gS:
	HN = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < HN {
		goto gT
	}
	HO = HN + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = HO
	if HO != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
gT:
	HP = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < HP {
		goto gU
	}
	HQ = HP + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = HQ
	if HQ != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
gU:
	akU = m.G1
	akV = *(*int32)(unsafe.Add(a, uint32(akU)+uint32(_consts[160])))
	hr = Fn1599(m, akV)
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
	HR = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < HR {
		goto gV
	}
	HS = HR + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = HS
	if HS != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
gV:
	HT = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < HT {
		goto l1
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = HT + 1
l1:
	lt = 389
	br = Fn1603(m, aI)
	a = m.M
	if br == 0 {
		HU = 0
		nt = lt
		nu = HU
		nv = aI
		nw = HU
		nx = aI
		goto ad
	}
	HV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < HV {
		goto gW
	}
	HW = HV + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = HW
	if HW != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
gW:
	HX = 0
	b2 = Fn1604(m, br)
	a = m.M
	if b2 == 0 {
		qf = HX
		qg = lt
		qh = aI
		qi = 0
		qj = br
		goto a9
	}
	pa = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[162])))
	akW = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[47])))
	akX = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[163])))
	bC = Fn1601(m, b2, br, HY, HY, akW, akX)
	a = m.M
	if bC == 0 {
		qf = HX
		qg = lt
		qh = aI
		qi = b2
		qj = br
		goto a9
	}
	if br == aI {
		goto l2
	}
	HZ = 0
	akY = m.G1
	akZ = m.Env.PyDict_SetItemString(m, bC, akY+96495, aI)
	a = m.M
	if !(HZ <= akZ) {
		ca = HZ
		cb = lt
		cc = 0
		cd = aI
		ce = bC
		cf = b2
		cg = br
		goto i
	}
l2:
	H0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < H0 {
		goto gX
	}
	H1 = H0 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = H1
	if H1 != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
gX:
	H2 = 0
	du = m.Env.PyList_New(m, H2)
	a = m.M
	if du != 0 {
		goto l3
	}
	Ij = 389
	Ik = 0
	Il = H2
l4:
	aS = Ij
	aT = 0
	aU = bC
	aV = Ik
	aW = b2
	aX = Il
	aY = br
	goto g
l5:
	Im = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < Im {
		goto gY
	}
	In = Im + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = In
	if In != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
gY:
	Io = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < Io {
		goto gZ
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = Ip
	if Ip != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
gZ:
	Iq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < Iq {
		goto g0
	}
	Ir = Iq + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = Ir
	if Ir != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
g0:
	Is = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < Is {
		goto g1
	}
	It = Is + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = It
	if It != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
g1:
	alx = m.G1
	aly = *(*int32)(unsafe.Add(a, uint32(alx)+uint32(_consts[105])))
	fG = Fn1599(m, aly)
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
		Q6 = pb
		Q7 = 0
		goto eW
	}
	H3 = m.G1
	ak0 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[79])))
	ak1 = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[80])))
	ak2 = m.Env.PyDict_SetItem(m, b3, ak0, ak1)
	a = m.M
	if ak2 < 0 {
		goto B
	}
	H4 = m.G1
	ak3 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[106])))
	ak4 = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[107])))
	ak5 = m.Env.PyDict_SetItem(m, b3, ak3, ak4)
	a = m.M
	if ak5 < 0 {
		goto B
	}
	H5 = m.G1
	ak6 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[81])))
	ak7 = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[80])))
	ak8 = m.Env.PyDict_SetItem(m, b3, ak6, ak7)
	a = m.M
	if ak8 < 0 {
		goto B
	}
	H6 = m.G1
	ak9 = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[82])))
	ala = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[80])))
	alb = m.Env.PyDict_SetItem(m, b3, ak9, ala)
	a = m.M
	if alb < 0 {
		goto B
	}
	H7 = m.G1
	alc = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[57])))
	ald = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[83])))
	ale = m.Env.PyDict_SetItem(m, b3, alc, ald)
	a = m.M
	if ale < 0 {
		goto B
	}
	jf = m.G1
	H8 = 0
	alf = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[164])))
	alg = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[47])))
	alh = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[1])))
	ali = *(*int32)(unsafe.Add(a, uint32(jf)+uint32(_consts[165])))
	cA = Fn1605(m, jf+788672, H8, alf, alg, alh, ali)
	a = m.M
	if cA == H8 {
		goto B
	}
	alj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	alk = m.Env.PyList_Append(m, du, cA)
	a = m.M
	all = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(all)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(cA)+64)) = pc
	H9 = *(*int32)(unsafe.Add(a, uint32(pc)))
	if 1073741823 < H9 {
		goto l7
	}
	*(*int32)(unsafe.Add(a, uint32(pc))) = H9 + 1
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
	alm = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	aln = m.G16
	alo = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(alo)+uint32(_consts[87])))
	if alm != aln {
		goto l8
	}
	alp = m.Env.PyDict_SetItem(m, bC, Ia, cA)
	a = m.M
	Ib = alp
l9:
	Ic = 0
	if Ic <= Ib {
		goto ma
	}
	pd = 0
	f = Ic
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
	alq = m.Env.PyObject_SetItem(m, bC, Ia, cA)
	a = m.M
	Ib = alq
	goto l9
ma:
	Id = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < Id {
		goto g2
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = Ie
	if Ie != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
g2:
	alr = m.G1
	als = *(*int32)(unsafe.Add(a, uint32(alr)+uint32(_consts[162])))
	d3 = Fn1602(m, b2, als, br, bC)
	a = m.M
	if d3 == 0 {
		Q6 = 389
		Q7 = 0
		goto eW
	}
	alt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d3)
	a = m.M
	Fn1609(m, du, d3)
	a = m.M
	If = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < If {
		goto g3
	}
	Ig = If + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = Ig
	if Ig != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
g3:
	Ih = 0
	Ii = m.G1
	alu = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[1])))
	alv = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[162])))
	alw = m.Env.PyDict_SetItem(m, alu, alv, d3)
	a = m.M
	if Ih <= alw {
		goto l5
	}
	Ij = 389
	Ik = Ih
	Il = d3
	goto l4
l6:
	alz = m.G1
	alA = *(*int32)(unsafe.Add(a, uint32(alz)+uint32(_consts[160])))
	hs = Fn1599(m, alA)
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
	fH = Fn1607(m, fG, hs)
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
	Iu = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < Iu {
		goto g4
	}
	Iv = Iu + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = Iv
	if Iv != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
g4:
	Iw = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < Iw {
		goto g5
	}
	Ix = Iw + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = Ix
	if Ix != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
g5:
	alB = m.G1
	alC = *(*int32)(unsafe.Add(a, uint32(alB)+uint32(_consts[160])))
	ht = Fn1599(m, alC)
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
	Iy = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < Iy {
		goto g6
	}
	Iz = Iy + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = Iz
	if Iz != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
g6:
	IA = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < IA {
		goto g7
	}
	IB = IA + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = IB
	if IB != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
g7:
	IC = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < IC {
		goto mb
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = IC + 1
mb:
	pe = 407
	bQ = Fn1603(m, bc)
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
	ID = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ID {
		goto g8
	}
	IE = ID + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = IE
	if IE != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
g8:
	cZ = Fn1604(m, bQ)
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
	IF = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[166])))
	alD = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[47])))
	bR = Fn1601(m, cZ, bQ, IG, IG, alD, 0)
	a = m.M
	if bR != 0 {
		goto mc
	}
	IH = 0
md:
	II = 0
	aS = pe
	aT = II
	aU = bQ
	aV = II
	aW = cZ
	aX = IH
	aY = bc
	goto g
g9:
	IJ = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < IJ {
		goto ha
	}
	IK = IJ + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = IK
	if IK != 0 {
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
	Q4 = 411
	Q5 = 0
	goto eX
mc:
	if bQ == bc {
		goto g9
	}
	alE = m.G1
	alF = m.Env.PyDict_SetItemString(m, bR, alE+96495, bc)
	a = m.M
	if 0 <= alF {
		goto g9
	}
	IH = bR
	goto md
me:
	IL = m.G1
	alG = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[97])))
	alH = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[98])))
	alI = m.Env.PyDict_SetItem(m, dv, alG, alH)
	a = m.M
	if alI < 0 {
		goto ba
	}
	IM = m.G1
	alJ = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[57])))
	alK = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[160])))
	alL = m.Env.PyDict_SetItem(m, dv, alJ, alK)
	a = m.M
	if alL < 0 {
		goto ba
	}
	ji = m.G1
	IN = 0
	alM = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[167])))
	alN = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[47])))
	alO = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[1])))
	alP = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[168])))
	dw = Fn1605(m, ji+788688, IN, alM, alN, alO, alP)
	a = m.M
	if dw == IN {
		goto ba
	}
	alQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dw)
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
	alR = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	alS = m.G16
	alT = m.G1
	IO = *(*int32)(unsafe.Add(a, uint32(alT)+uint32(_consts[104])))
	if alR != alS {
		goto mf
	}
	alU = m.Env.PyDict_SetItem(m, bR, IO, dw)
	a = m.M
	IP = alU
mg:
	IQ = 0
	if IQ <= IP {
		goto mh
	}
	Q0 = 411
	Q1 = IQ
	Q2 = dw
	goto eY
mf:
	alV = m.Env.PyObject_SetItem(m, bR, IO, dw)
	a = m.M
	IP = alV
	goto mg
mh:
	IR = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < IR {
		goto hb
	}
	IS = IR + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = IS
	if IS != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
hb:
	alW = m.G1
	alX = *(*int32)(unsafe.Add(a, uint32(alW)+uint32(_consts[166])))
	fI = Fn1602(m, cZ, alX, bQ, bR)
	a = m.M
	if fI == 0 {
		Q4 = 407
		Q5 = 0
		goto eX
	}
	alY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fI)
	a = m.M
	IT = 0
	IU = m.G1
	alZ = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[1])))
	al0 = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[166])))
	al1 = m.Env.PyDict_SetItem(m, alZ, al0, fI)
	a = m.M
	if !(IT <= al1) {
		Q0 = 407
		Q1 = IT
		Q2 = fI
		goto eY
	}
	IV = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < IV {
		goto hc
	}
	IW = IV + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = IW
	if IW != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
hc:
	IX = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < IX {
		goto hd
	}
	IY = IX + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = IY
	if IY != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
hd:
	IZ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < IZ {
		goto he
	}
	I0 = IZ + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = I0
	if I0 != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
he:
	I1 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < I1 {
		goto hf
	}
	I2 = I1 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = I2
	if I2 != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
hf:
	al2 = m.G1
	al3 = *(*int32)(unsafe.Add(a, uint32(al2)+uint32(_consts[111])))
	hu = Fn1599(m, al3)
	a = m.M
	if hu == 0 {
		d = 1
		e = 421
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hu
	I3 = 421
	aJ = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aJ == 0 {
		dL = I3
		dM = hu
		dN = 0
		goto t
	}
	I4 = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < I4 {
		goto hg
	}
	I5 = I4 + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = I5
	if I5 != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
hg:
	I6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < I6 {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I6 + 1
mi:
	S = Fn1603(m, aJ)
	a = m.M
	if S == 0 {
		dL = I3
		dM = aJ
		dN = aJ
		goto t
	}
	I7 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < I7 {
		goto hh
	}
	I8 = I7 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = I8
	if I8 != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
hh:
	bd = Fn1604(m, S)
	a = m.M
	if bd == 0 {
		my = 421
		mz = 0
		mA = aJ
		mB = S
		goto am
	}
	pf = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[169])))
	al4 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[47])))
	al5 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[170])))
	G = Fn1601(m, bd, S, I9, I9, al4, al5)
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
	Ja = 0
	al6 = m.G1
	al7 = m.Env.PyDict_SetItemString(m, G, al6+96495, aJ)
	a = m.M
	if !(Ja <= al7) {
		QX = 421
		QY = Ja
		QZ = aJ
		goto eZ
	}
mj:
	Jb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < Jb {
		goto hi
	}
	Jc = Jb + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Jc
	if Jc != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
hi:
	pg = 0
	jk = 427
	al8 = m.G1
	al9 = *(*int32)(unsafe.Add(a, uint32(al8)+uint32(_consts[14])))
	fJ = Fn1599(m, al9)
	a = m.M
	if fJ == pg {
		QV = jk
		QW = pg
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
	Jd = 0
	Je = m.G1
	ama = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[79])))
	amb = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[80])))
	amc = m.Env.PyDict_SetItem(m, b4, ama, amb)
	a = m.M
	if amc < Jd {
		hL = Jd
		goto C
	}
	Jf = 0
	Jg = m.G1
	amd = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[81])))
	ame = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[80])))
	amf = m.Env.PyDict_SetItem(m, b4, amd, ame)
	a = m.M
	if amf < Jf {
		hL = Jf
		goto C
	}
	Jh = 0
	Ji = m.G1
	amg = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[82])))
	amh = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[80])))
	ami = m.Env.PyDict_SetItem(m, b4, amg, amh)
	a = m.M
	if ami < Jh {
		hL = Jh
		goto C
	}
	Jj = 0
	Jk = m.G1
	amj = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[60])))
	amk = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[61])))
	aml = m.Env.PyDict_SetItem(m, b4, amj, amk)
	a = m.M
	if aml < Jj {
		hL = Jj
		goto C
	}
	Jl = 0
	Jm = m.G1
	amm = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[57])))
	amn = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[83])))
	amo = m.Env.PyDict_SetItem(m, b4, amm, amn)
	a = m.M
	if amo < Jl {
		hL = Jl
		goto C
	}
	ph = 0
	jl = m.G1
	amp = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[171])))
	amq = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[47])))
	amr = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[1])))
	ams = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[172])))
	d4 = Fn1605(m, jl+788704, ph, amp, amq, amr, ams)
	a = m.M
	if d4 == ph {
		hL = ph
		goto C
	}
	amt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d4)
	a = m.M
	amu = m.G1
	pi = *(*int32)(unsafe.Add(a, uint32(amu)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(d4)+64)) = pi
	Jn = *(*int32)(unsafe.Add(a, uint32(pi)))
	if 1073741823 < Jn {
		goto mk
	}
	*(*int32)(unsafe.Add(a, uint32(pi))) = Jn + 1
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
	Jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Jo
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d4
	fK = Fn1600(m, fJ, b+52, -2147483647, Jo)
	a = m.M
	Jp = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Jp {
		goto hj
	}
	Jq = Jp + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Jq
	if Jq != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
hj:
	Jr = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < Jr {
		goto hk
	}
	Js = Jr + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = Js
	if Js != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
hk:
	if fK == 0 {
		qd = jk
		goto bb
	}
	amv = *(*int32)(unsafe.Add(a, uint32(G)+4))
	amw = m.G16
	amx = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(amx)+uint32(_consts[87])))
	if amv != amw {
		goto ml
	}
	amy = m.Env.PyDict_SetItem(m, G, Jt, fK)
	a = m.M
	Ju = amy
mm:
	Jv = 0
	if Jv <= Ju {
		goto mn
	}
	mf = Jv
	mg = jk
	mh = G
	mi = bd
	mj = fK
	mk = S
	goto ar
ml:
	amz = m.Env.PyObject_SetItem(m, G, Jt, fK)
	a = m.M
	Ju = amz
	goto mm
mn:
	Jw = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < Jw {
		goto hl
	}
	Jx = Jw + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = Jx
	if Jx != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
hl:
	pj = 0
	jn = 437
	amA = m.G1
	amB = *(*int32)(unsafe.Add(a, uint32(amA)+uint32(_consts[14])))
	fL = Fn1599(m, amB)
	a = m.M
	if fL == pj {
		QV = jn
		QW = pj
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
	Jy = 0
	Jz = m.G1
	amC = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[119])))
	amD = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[73])))
	amE = m.Env.PyDict_SetItem(m, cB, amC, amD)
	a = m.M
	if amE < Jy {
		jU = Jy
		goto R
	}
	JA = 0
	JB = m.G1
	amF = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[48])))
	amG = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[39])))
	amH = m.Env.PyDict_SetItem(m, cB, amF, amG)
	a = m.M
	if amH < JA {
		jU = JA
		goto R
	}
	JC = 0
	JD = m.G1
	amI = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[120])))
	amJ = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[121])))
	amK = m.Env.PyDict_SetItem(m, cB, amI, amJ)
	a = m.M
	if amK < JC {
		jU = JC
		goto R
	}
	JE = 0
	JF = m.G1
	amL = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[57])))
	amM = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[83])))
	amN = m.Env.PyDict_SetItem(m, cB, amL, amM)
	a = m.M
	if amN < JE {
		jU = JE
		goto R
	}
	pk = 0
	jo = m.G1
	amO = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[174])))
	amP = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[47])))
	amQ = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[1])))
	amR = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[175])))
	d5 = Fn1605(m, jo+788720, pk, amO, amP, amQ, amR)
	a = m.M
	if d5 == pk {
		jU = pk
		goto R
	}
	amS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d5)
	a = m.M
	amT = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(amT)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(d5)+64)) = pl
	JG = *(*int32)(unsafe.Add(a, uint32(pl)))
	if 1073741823 < JG {
		goto mo
	}
	*(*int32)(unsafe.Add(a, uint32(pl))) = JG + 1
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
	JH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = JH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d5
	fM = Fn1600(m, fL, b+52, -2147483647, JH)
	a = m.M
	JI = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < JI {
		goto hm
	}
	JJ = JI + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = JJ
	if JJ != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
hm:
	JK = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < JK {
		goto hn
	}
	JL = JK + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = JL
	if JL != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
hn:
	if fM == 0 {
		qd = jn
		goto bb
	}
	amU = *(*int32)(unsafe.Add(a, uint32(G)+4))
	amV = m.G16
	amW = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(amW)+uint32(_consts[176])))
	if amU != amV {
		goto mp
	}
	amX = m.Env.PyDict_SetItem(m, G, JM, fM)
	a = m.M
	JN = amX
mq:
	JO = 0
	if JO <= JN {
		goto mr
	}
	mf = JO
	mg = jn
	mh = G
	mi = bd
	mj = fM
	mk = S
	goto ar
mp:
	amY = m.Env.PyObject_SetItem(m, G, JM, fM)
	a = m.M
	JN = amY
	goto mq
mr:
	JP = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < JP {
		goto ho
	}
	JQ = JP + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = JQ
	if JQ != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
ho:
	JR = 421
	amZ = m.G1
	am0 = *(*int32)(unsafe.Add(a, uint32(amZ)+uint32(_consts[169])))
	fN = Fn1602(m, bd, am0, S, G)
	a = m.M
	if fN == 0 {
		qd = JR
		goto bb
	}
	am1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fN)
	a = m.M
	JS = 0
	JT = m.G1
	am2 = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[1])))
	am3 = *(*int32)(unsafe.Add(a, uint32(JT)+uint32(_consts[169])))
	am4 = m.Env.PyDict_SetItem(m, am2, am3, fN)
	a = m.M
	if !(JS <= am4) {
		mf = JS
		mg = JR
		mh = G
		mi = bd
		mj = fN
		mk = S
		goto ar
	}
	JU = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < JU {
		goto hp
	}
	JV = JU + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = JV
	if JV != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
hp:
	JW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < JW {
		goto hq
	}
	JX = JW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = JX
	if JX != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
hq:
	JY = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < JY {
		goto hr
	}
	JZ = JY + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = JZ
	if JZ != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
hr:
	J0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < J0 {
		goto hs
	}
	J1 = J0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = J1
	if J1 != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
hs:
	am5 = m.G1
	am6 = *(*int32)(unsafe.Add(a, uint32(am5)+uint32(_consts[169])))
	hv = Fn1599(m, am6)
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
	J2 = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < J2 {
		goto ht
	}
	J3 = J2 + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = J3
	if J3 != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
ht:
	J4 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < J4 {
		goto ms
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = J4 + 1
ms:
	O = Fn1603(m, aK)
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
	J5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < J5 {
		goto hu
	}
	J6 = J5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = J6
	if J6 != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
hu:
	J7 = 0
	aL = Fn1604(m, O)
	a = m.M
	if aL == 0 {
		hQ = 460
		hR = O
		hS = aK
		hT = 0
		hU = J7
		goto x
	}
	pn = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[177])))
	am7 = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[47])))
	am8 = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[178])))
	D = Fn1601(m, aL, O, J8, J8, am7, am8)
	a = m.M
	if D == 0 {
		f7 = 460
		f8 = O
		f9 = aK
		ga = 0
		gb = aL
		gc = J7
		goto u
	}
	if O == aK {
		goto mt
	}
	J9 = 0
	am9 = m.G1
	ana = m.Env.PyDict_SetItemString(m, D, am9+96495, aK)
	a = m.M
	if !(J9 <= ana) {
		f7 = 460
		f8 = O
		f9 = aK
		ga = D
		gb = aL
		gc = J9
		goto u
	}
mt:
	Ka = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < Ka {
		goto hv
	}
	Kb = Ka + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = Kb
	if Kb != 0 {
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
	Kc = 0
	Kd = m.G1
	anb = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[79])))
	anc = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[80])))
	and = m.Env.PyDict_SetItem(m, b5, anb, anc)
	a = m.M
	if and < Kc {
		hK = Kc
		goto D
	}
	Ke = 0
	Kf = m.G1
	ane = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[81])))
	anf = *(*int32)(unsafe.Add(a, uint32(Kf)+uint32(_consts[80])))
	ang = m.Env.PyDict_SetItem(m, b5, ane, anf)
	a = m.M
	if ang < Ke {
		hK = Ke
		goto D
	}
	Kg = 0
	Kh = m.G1
	anh = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[82])))
	ani = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[80])))
	anj = m.Env.PyDict_SetItem(m, b5, anh, ani)
	a = m.M
	if anj < Kg {
		hK = Kg
		goto D
	}
	Ki = 0
	Kj = m.G1
	ank = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[60])))
	anl = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[61])))
	anm = m.Env.PyDict_SetItem(m, b5, ank, anl)
	a = m.M
	if anm < Ki {
		hK = Ki
		goto D
	}
	Kk = 0
	Kl = m.G1
	ann = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[57])))
	ano = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[83])))
	anp = m.Env.PyDict_SetItem(m, b5, ann, ano)
	a = m.M
	if anp < Kk {
		hK = Kk
		goto D
	}
	pq = 0
	jq = m.G1
	anq = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[179])))
	anr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[47])))
	ans = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[1])))
	ant = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[180])))
	cC = Fn1605(m, jq+788736, pq, anq, anr, ans, ant)
	a = m.M
	if cC == pq {
		hK = pq
		goto D
	}
	anu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	anv = m.Env.PyList_Append(m, bD, cC)
	a = m.M
	anw = m.G1
	pr = *(*int32)(unsafe.Add(a, uint32(anw)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(cC)+64)) = pr
	Km = *(*int32)(unsafe.Add(a, uint32(pr)))
	if 1073741823 < Km {
		goto mu
	}
	*(*int32)(unsafe.Add(a, uint32(pr))) = Km + 1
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
	anx = *(*int32)(unsafe.Add(a, uint32(D)+4))
	anz = m.G16
	anA = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(anA)+uint32(_consts[87])))
	if anx != anz {
		goto mv
	}
	anB = m.Env.PyDict_SetItem(m, D, Kn, cC)
	a = m.M
	Ko = anB
mw:
	Kp = 0
	if Kp <= Ko {
		goto mx
	}
	eE = Kp
	eF = pp
	eG = 0
	eH = O
	eI = bD
	eJ = cC
	eK = D
	eL = aL
	goto o
mv:
	anC = m.Env.PyObject_SetItem(m, D, Kn, cC)
	a = m.M
	Ko = anC
	goto mw
mx:
	Kq = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < Kq {
		goto hw
	}
	Kr = Kq + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = Kr
	if Kr != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
hw:
	lz = 477
	b6 = m.Env.PyDict_New(m)
	a = m.M
	if b6 == 0 {
		QS = lz
		QT = 0
		goto e1
	}
	Ks = 0
	Kt = m.G1
	anD = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[119])))
	anE = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[73])))
	anF = m.Env.PyDict_SetItem(m, b6, anD, anE)
	a = m.M
	if !(Ks <= anF) {
		dD = lz
		dE = 0
		dF = O
		dG = bD
		dH = b6
		dI = D
		dJ = aL
		dK = Ks
		goto k
	}
	Ku = 0
	Kv = m.G1
	anG = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[48])))
	anH = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[39])))
	anI = m.Env.PyDict_SetItem(m, b6, anG, anH)
	a = m.M
	if anI < Ku {
		l5 = Ku
		goto as
	}
	Kw = 0
	Kx = m.G1
	anJ = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[120])))
	anK = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[121])))
	anL = m.Env.PyDict_SetItem(m, b6, anJ, anK)
	a = m.M
	if anL < Kw {
		l5 = Kw
		goto as
	}
	Ky = 0
	Kz = m.G1
	anM = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[57])))
	anN = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[83])))
	anO = m.Env.PyDict_SetItem(m, b6, anM, anN)
	a = m.M
	if anO < Ky {
		l5 = Ky
		goto as
	}
	ps = 0
	js = m.G1
	anP = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[181])))
	anQ = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[47])))
	anR = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[1])))
	anS = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[182])))
	cD = Fn1605(m, js+788752, ps, anP, anQ, anR, anS)
	a = m.M
	if cD == ps {
		l5 = ps
		goto as
	}
	anT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
	a = m.M
	anU = m.Env.PyList_Append(m, bD, cD)
	a = m.M
	anV = m.G1
	pt = *(*int32)(unsafe.Add(a, uint32(anV)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(cD)+64)) = pt
	KA = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < KA {
		goto my
	}
	*(*int32)(unsafe.Add(a, uint32(pt))) = KA + 1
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
	anW = *(*int32)(unsafe.Add(a, uint32(D)+4))
	anX = m.G16
	anY = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(anY)+uint32(_consts[176])))
	if anW != anX {
		goto mz
	}
	anZ = m.Env.PyDict_SetItem(m, D, KB, cD)
	a = m.M
	KC = anZ
mA:
	KD = 0
	if KD <= KC {
		goto mB
	}
	pu = 0
	f = KD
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
	an0 = m.Env.PyObject_SetItem(m, D, KB, cD)
	a = m.M
	KC = an0
	goto mA
mB:
	KE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < KE {
		goto hx
	}
	KF = KE + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = KF
	if KF != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
hx:
	an1 = m.G1
	an2 = *(*int32)(unsafe.Add(a, uint32(an1)+uint32(_consts[177])))
	d6 = Fn1602(m, aL, an2, O, D)
	a = m.M
	if d6 == 0 {
		QS = 460
		QT = 0
		goto e1
	}
	an3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d6)
	a = m.M
	Fn1609(m, bD, d6)
	a = m.M
	KG = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < KG {
		goto hy
	}
	KH = KG + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = KH
	if KH != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
hy:
	KI = 0
	KJ = m.G1
	an4 = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[1])))
	an5 = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[177])))
	an6 = m.Env.PyDict_SetItem(m, an4, an5, d6)
	a = m.M
	if !(KI <= an6) {
		lA = 0
		f = KI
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
	KK = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < KK {
		goto hz
	}
	KL = KK + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = KL
	if KL != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
hz:
	KM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < KM {
		goto hA
	}
	KN = KM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = KN
	if KN != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
hA:
	KO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < KO {
		goto hB
	}
	KP = KO + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = KP
	if KP != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
hB:
	KQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < KQ {
		goto hC
	}
	KR = KQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = KR
	if KR != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
hC:
	an7 = m.G1
	an8 = *(*int32)(unsafe.Add(a, uint32(an7)+uint32(_consts[93])))
	fO = Fn1599(m, an8)
	a = m.M
	if fO == 0 {
		d = 1
		e = 486
		goto a
	}
	pv = 0
	KS = 486
	an9 = m.G1
	aoa = *(*int32)(unsafe.Add(a, uint32(an9)+uint32(_consts[169])))
	hw = Fn1599(m, aoa)
	a = m.M
	if hw == pv {
		Q9 = pv
		Ra = KS
		Rb = fO
		goto eV
	}
	fP = Fn1607(m, fO, hw)
	a = m.M
	if fP == 0 {
		lB = 0
		eE = pv
		eF = KS
		eG = lB
		eH = fO
		eI = lB
		eJ = lB
		eK = lB
		eL = hw
		goto o
	}
	KT = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < KT {
		goto hD
	}
	KU = KT + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = KU
	if KU != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
hD:
	KV = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < KV {
		goto hE
	}
	KW = KV + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = KW
	if KW != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
hE:
	aob = m.G1
	aoc = *(*int32)(unsafe.Add(a, uint32(aob)+uint32(_consts[169])))
	hx = Fn1599(m, aoc)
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
	KX = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < KX {
		goto hF
	}
	KY = KX + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = KY
	if KY != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
hF:
	KZ = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < KZ {
		goto hG
	}
	K0 = KZ + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = K0
	if K0 != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
hG:
	K1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < K1 {
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = K1 + 1
mC:
	lC = 486
	E = Fn1603(m, aM)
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
	K2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < K2 {
		goto hH
	}
	K3 = K2 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = K3
	if K3 != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
hH:
	T = Fn1604(m, E)
	a = m.M
	if T == 0 {
		K4 = 0
		nt = lC
		nu = K4
		nv = aM
		nw = K4
		nx = E
		goto ad
	}
	K5 = 0
	K6 = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[183])))
	aod = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[47])))
	r = Fn1601(m, T, E, K7, K7, aod, K5)
	a = m.M
	if r == 0 {
		px = 0
		eE = K5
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
	K8 = 0
	aoe = m.G1
	aof = m.Env.PyDict_SetItemString(m, r, aoe+96495, aM)
	a = m.M
	if !(K8 <= aof) {
		lY = K8
		lZ = lC
		l1 = aM
		l2 = r
		l3 = E
		l4 = T
		goto at
	}
mD:
	K9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < K9 {
		goto hI
	}
	La = K9 + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = La
	if La != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
hI:
	Lb = 0
	bs = m.Env.PyList_New(m, Lb)
	a = m.M
	if bs == 0 {
		Pk = 486
		Pl = Lb
		Pm = 0
		Pn = r
		Po = E
		Pp = T
		goto fe
	}
	lD = 487
	c0 = m.Env.PyDict_New(m)
	a = m.M
	if c0 == 0 {
		QR = lD
		goto e2
	}
	Lc = 0
	aog = m.G1
	aoh = *(*int32)(unsafe.Add(a, uint32(aog)+uint32(_consts[94])))
	aoi = m.G5
	aoj = m.Env.PyDict_SetItem(m, c0, aoh, aoi)
	a = m.M
	if aoj < Lc {
		goto e4
	}
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		goto e4
	}
	Ld = 0
	Le = m.G1
	aok = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[79])))
	aol = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[80])))
	aom = m.Env.PyDict_SetItem(m, bE, aok, aol)
	a = m.M
	if aom < Ld {
		fZ = Ld
		goto w
	}
	Lf = 0
	Lg = m.G1
	aon = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[81])))
	aoo = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[80])))
	aop = m.Env.PyDict_SetItem(m, bE, aon, aoo)
	a = m.M
	if aop < Lf {
		fZ = Lf
		goto w
	}
	Lh = 0
	Li = m.G1
	aoq = *(*int32)(unsafe.Add(a, uint32(Li)+uint32(_consts[82])))
	aor = *(*int32)(unsafe.Add(a, uint32(Li)+uint32(_consts[80])))
	aos = m.Env.PyDict_SetItem(m, bE, aoq, aor)
	a = m.M
	if aos < Lh {
		fZ = Lh
		goto w
	}
	Lj = 0
	Lk = m.G1
	aot = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[60])))
	aou = *(*int32)(unsafe.Add(a, uint32(Lk)+uint32(_consts[61])))
	aov = m.Env.PyDict_SetItem(m, bE, aot, aou)
	a = m.M
	if aov < Lj {
		fZ = Lj
		goto w
	}
	Ll = 0
	Lm = m.G1
	aow = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[94])))
	aox = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[56])))
	aoy = m.Env.PyDict_SetItem(m, bE, aow, aox)
	a = m.M
	if aoy < Ll {
		fZ = Ll
		goto w
	}
	Ln = 0
	Lo = m.G1
	aoz = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[57])))
	aoA = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[83])))
	aoB = m.Env.PyDict_SetItem(m, bE, aoz, aoA)
	a = m.M
	if aoB < Ln {
		fZ = Ln
		goto w
	}
	py = 0
	jv = m.G1
	aoC = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[184])))
	aoD = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[47])))
	aoE = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	aoF = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[185])))
	b7 = Fn1605(m, jv+788768, py, aoC, aoD, aoE, aoF)
	a = m.M
	if b7 == py {
		fZ = py
		goto w
	}
	aoG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b7)
	a = m.M
	aoH = m.Env.PyList_Append(m, bs, b7)
	a = m.M
	aoI = m.G1
	pz = *(*int32)(unsafe.Add(a, uint32(aoI)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b7)+64)) = pz
	Lp = *(*int32)(unsafe.Add(a, uint32(pz)))
	if 1073741823 < Lp {
		goto mE
	}
	*(*int32)(unsafe.Add(a, uint32(pz))) = Lp + 1
mE:
	*(*int32)(unsafe.Add(a, uint32(b7)+68)) = c0
	Lq = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < Lq {
		goto mF
	}
	*(*int32)(unsafe.Add(a, uint32(c0))) = Lq + 1
mF:
	*(*int32)(unsafe.Add(a, uint32(b7)+76)) = bE
	Lr = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Lr {
		goto mG
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = Lr + 1
mG:
	Ls = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < Ls {
		goto hJ
	}
	Lt = Ls + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = Lt
	if Lt != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
hJ:
	Lu = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Lu {
		goto hK
	}
	Lv = Lu + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = Lv
	if Lv != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
hK:
	aoJ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aoK = m.G16
	aoL = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(aoL)+uint32(_consts[87])))
	if aoJ != aoK {
		goto mH
	}
	aoM = m.Env.PyDict_SetItem(m, r, Lw, b7)
	a = m.M
	Lx = aoM
mI:
	if 0 <= Lx {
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
	aoN = m.Env.PyObject_SetItem(m, r, Lw, b7)
	a = m.M
	Lx = aoN
	goto mI
mJ:
	Ly = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Ly {
		goto hL
	}
	Lz = Ly + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = Lz
	if Lz != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
hL:
	pA = 499
	cE = m.Env.PyDict_New(m)
	a = m.M
	if cE == 0 {
		QR = pA
		goto e2
	}
	LA = m.G1
	aoO = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[119])))
	aoP = *(*int32)(unsafe.Add(a, uint32(LA)+uint32(_consts[73])))
	aoQ = m.Env.PyDict_SetItem(m, cE, aoO, aoP)
	a = m.M
	if aoQ < 0 {
		goto S
	}
	LB = m.G1
	aoR = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[48])))
	aoS = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[39])))
	aoT = m.Env.PyDict_SetItem(m, cE, aoR, aoS)
	a = m.M
	if aoT < 0 {
		goto S
	}
	LC = m.G1
	aoU = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[120])))
	aoV = *(*int32)(unsafe.Add(a, uint32(LC)+uint32(_consts[121])))
	aoW = m.Env.PyDict_SetItem(m, cE, aoU, aoV)
	a = m.M
	if aoW < 0 {
		goto S
	}
	LD = m.G1
	aoX = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[57])))
	aoY = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[83])))
	aoZ = m.Env.PyDict_SetItem(m, cE, aoX, aoY)
	a = m.M
	if aoZ < 0 {
		goto S
	}
	jw = m.G1
	LE = 0
	ao0 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[186])))
	ao1 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[47])))
	ao2 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[1])))
	ao3 = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[187])))
	c1 = Fn1605(m, jw+788784, LE, ao0, ao1, ao2, ao3)
	a = m.M
	if c1 == LE {
		goto S
	}
	ao4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	ao5 = m.G1
	pB = *(*int32)(unsafe.Add(a, uint32(ao5)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(c1)+64)) = pB
	LF = *(*int32)(unsafe.Add(a, uint32(pB)))
	if 1073741823 < LF {
		goto mK
	}
	*(*int32)(unsafe.Add(a, uint32(pB))) = LF + 1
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
	ao6 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ao7 = m.G16
	ao8 = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(ao8)+uint32(_consts[176])))
	if ao6 != ao7 {
		goto mL
	}
	ao9 = m.Env.PyDict_SetItem(m, r, LG, c1)
	a = m.M
	LH = ao9
mM:
	LI = 0
	if LI <= LH {
		goto mN
	}
	pC = 0
	f = LI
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
	apa = m.Env.PyObject_SetItem(m, r, LG, c1)
	a = m.M
	LH = apa
	goto mM
mN:
	LJ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < LJ {
		goto hM
	}
	LK = LJ + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = LK
	if LK != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
hM:
	pD = 508
	dx = m.Env.PyDict_New(m)
	a = m.M
	if dx == 0 {
		QG = pD
		QH = 0
		goto e5
	}
	LL = 0
	LM = m.G1
	apb = *(*int32)(unsafe.Add(a, uint32(LM)+uint32(_consts[97])))
	apc = *(*int32)(unsafe.Add(a, uint32(LM)+uint32(_consts[98])))
	apd = m.Env.PyDict_SetItem(m, dx, apb, apc)
	a = m.M
	if apd < LL {
		p7 = LL
		goto bc
	}
	LN = 0
	LO = m.G1
	ape = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[57])))
	apf = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[169])))
	apg = m.Env.PyDict_SetItem(m, dx, ape, apf)
	a = m.M
	if apg < LN {
		p7 = LN
		goto bc
	}
	pE = 0
	jy = m.G1
	aph = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[188])))
	api = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[47])))
	apj = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[1])))
	apk = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[189])))
	dy = Fn1605(m, jy+788800, pE, aph, api, apj, apk)
	a = m.M
	if dy == pE {
		p7 = pE
		goto bc
	}
	apl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dy)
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
	apm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	apn = m.G16
	apo = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(apo)+uint32(_consts[104])))
	if apm != apn {
		goto mO
	}
	app = m.Env.PyDict_SetItem(m, r, LP, dy)
	a = m.M
	LQ = app
mP:
	if 0 <= LQ {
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
	apq = m.Env.PyObject_SetItem(m, r, LP, dy)
	a = m.M
	LQ = apq
	goto mP
mQ:
	LR = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < LR {
		goto hN
	}
	LS = LR + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = LS
	if LS != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
hN:
	apr = m.G1
	aps = *(*int32)(unsafe.Add(a, uint32(apr)+uint32(_consts[183])))
	d7 = Fn1602(m, T, aps, E, r)
	a = m.M
	if d7 == 0 {
		QG = 486
		QH = 0
		goto e5
	}
	apt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d7)
	a = m.M
	Fn1609(m, bs, d7)
	a = m.M
	LT = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < LT {
		goto hO
	}
	LU = LT + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = LU
	if LU != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
hO:
	LV = 0
	LW = m.G1
	apu = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[1])))
	apv = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[183])))
	apw = m.Env.PyDict_SetItem(m, apu, apv, d7)
	a = m.M
	if !(LV <= apw) {
		pF = 0
		ac = d7
		ad = 486
		ae = pF
		af = pF
		ag = pF
		ah = r
		ai = E
		aj = T
		ak = LV
		goto f
	}
	LX = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < LX {
		goto hP
	}
	LY = LX + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = LY
	if LY != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
hP:
	LZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < LZ {
		goto hQ
	}
	L0 = LZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = L0
	if L0 != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
hQ:
	L3 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < L3 {
		goto hR
	}
	L5 = L3 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = L5
	if L5 != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
hR:
	L7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < L7 {
		goto hS
	}
	Ma = L7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = Ma
	if Ma != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
hS:
	apx = m.G1
	apy = *(*int32)(unsafe.Add(a, uint32(apx)+uint32(_consts[113])))
	hy = Fn1599(m, apy)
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
	Mb = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < Mb {
		goto hT
	}
	Mc = Mb + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = Mc
	if Mc != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
hT:
	Md = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Md {
		goto mR
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = Md + 1
mR:
	cF = Fn1603(m, aN)
	a = m.M
	if cF == 0 {
		jQ = 520
		jR = 0
		jS = aN
		jT = aN
		goto U
	}
	Me = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Me {
		goto hU
	}
	Mf = Me + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = Mf
	if Mf != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
hU:
	d8 = Fn1604(m, cF)
	a = m.M
	if d8 == 0 {
		Pc = 520
		Pd = cF
		Pe = aN
		goto fg
	}
	pG = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[190])))
	apz = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[47])))
	apA = *(*int32)(unsafe.Add(a, uint32(pG)+uint32(_consts[191])))
	fQ = Fn1601(m, d8, cF, Mg, Mg, apz, apA)
	a = m.M
	if fQ == 0 {
		Pf = 520
		Pg = cF
		Ph = d8
		Pi = aN
		goto ff
	}
	if cF == aN {
		goto mS
	}
	Mh = 0
	apB = m.G1
	apC = m.Env.PyDict_SetItemString(m, fQ, apB+96495, aN)
	a = m.M
	if !(Mh <= apC) {
		p3 = 520
		p4 = aN
		p5 = Mh
		goto bd
	}
mS:
	Mi = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Mi {
		goto hV
	}
	Mj = Mi + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = Mj
	if Mj != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
hV:
	Mk = 520
	apD = m.G1
	apE = *(*int32)(unsafe.Add(a, uint32(apD)+uint32(_consts[190])))
	fR = Fn1602(m, d8, apE, cF, fQ)
	a = m.M
	if fR == 0 {
		Ml = 0
		p3 = Mk
		p4 = Ml
		p5 = Ml
		goto bd
	}
	apF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fR)
	a = m.M
	Mm = m.G1
	apG = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[1])))
	apH = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[190])))
	apI = m.Env.PyDict_SetItem(m, apG, apH, fR)
	a = m.M
	if !(0 <= apI) {
		p3 = Mk
		p4 = fR
		p5 = 0
		goto bd
	}
	Mn = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < Mn {
		goto hW
	}
	Mo = Mn + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = Mo
	if Mo != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
hW:
	Mp = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < Mp {
		goto hX
	}
	Mq = Mp + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = Mq
	if Mq != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
hX:
	Mr = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < Mr {
		goto hY
	}
	Ms = Mr + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = Ms
	if Ms != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
hY:
	Mt = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < Mt {
		goto hZ
	}
	Mu = Mt + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = Mu
	if Mu != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
hZ:
	apJ = m.G1
	apK = *(*int32)(unsafe.Add(a, uint32(apJ)+uint32(_consts[190])))
	hz = Fn1599(m, apK)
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
	Mv = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < Mv {
		goto h0
	}
	Mw = Mv + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = Mw
	if Mw != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
h0:
	Mx = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < Mx {
		goto mT
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = Mx + 1
mT:
	bF = Fn1603(m, bt)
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
	My = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < My {
		goto h1
	}
	Mz = My + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = Mz
	if Mz != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
h1:
	lG = 527
	bS = Fn1604(m, bF)
	a = m.M
	if bS != 0 {
		goto mU
	}
	MB = 0
mV:
	MC = 0
	MD = MB
	ME = MC
	MF = MC
mW:
	pI = 0
	ac = bF
	ad = lG
	ae = pI
	af = pI
	ag = pI
	ah = MD
	ai = bt
	aj = ME
	ak = MF
	goto f
h2:
	MG = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < MG {
		goto h3
	}
	MH = MG + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = MH
	if MH != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
h3:
	lH = 0
	dz = m.Env.PyList_New(m, lH)
	a = m.M
	if dz == lH {
		SJ = bF
		SK = lG
		SL = bS
		SM = bu
		SN = lH
		goto cR
	}
	bT = m.Env.PyDict_New(m)
	a = m.M
	if bT != 0 {
		goto mX
	}
	QA = 530
	QB = lH
	goto e7
mY:
	if bF == bt {
		goto h2
	}
	apN = m.G1
	apO = m.Env.PyDict_SetItemString(m, bu, apN+96495, bt)
	a = m.M
	if 0 <= apO {
		goto h2
	}
	MD = bS
	ME = bu
	MF = 0
	goto mW
mU:
	pH = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[192])))
	apL = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[47])))
	apM = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[193])))
	bu = Fn1601(m, bS, bF, MA, MA, apL, apM)
	a = m.M
	if bu != 0 {
		goto mY
	}
	MB = bS
	goto mV
mX:
	MI = m.G1
	apP = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[79])))
	apQ = *(*int32)(unsafe.Add(a, uint32(MI)+uint32(_consts[80])))
	apR = m.Env.PyDict_SetItem(m, bT, apP, apQ)
	a = m.M
	if apR < 0 {
		goto T
	}
	MJ = m.G1
	apS = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[106])))
	apT = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[107])))
	apU = m.Env.PyDict_SetItem(m, bT, apS, apT)
	a = m.M
	if apU < 0 {
		goto T
	}
	MK = m.G1
	apV = *(*int32)(unsafe.Add(a, uint32(MK)+uint32(_consts[81])))
	apW = *(*int32)(unsafe.Add(a, uint32(MK)+uint32(_consts[80])))
	apX = m.Env.PyDict_SetItem(m, bT, apV, apW)
	a = m.M
	if apX < 0 {
		goto T
	}
	ML = m.G1
	apY = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[82])))
	apZ = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[80])))
	ap0 = m.Env.PyDict_SetItem(m, bT, apY, apZ)
	a = m.M
	if ap0 < 0 {
		goto T
	}
	MM = m.G1
	ap1 = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[57])))
	ap2 = *(*int32)(unsafe.Add(a, uint32(MM)+uint32(_consts[83])))
	ap3 = m.Env.PyDict_SetItem(m, bT, ap1, ap2)
	a = m.M
	if ap3 < 0 {
		goto T
	}
	jB = m.G1
	ap4 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[194])))
	ap5 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[47])))
	ap6 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[1])))
	ap7 = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[195])))
	cG = Fn1605(m, jB+788816, 0, ap4, ap5, ap6, ap7)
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
	ap8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	ap9 = m.Env.PyList_Append(m, dz, cG)
	a = m.M
	aqa = m.G1
	pJ = *(*int32)(unsafe.Add(a, uint32(aqa)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(cG)+64)) = pJ
	MN = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if 1073741823 < MN {
		goto mZ
	}
	*(*int32)(unsafe.Add(a, uint32(pJ))) = MN + 1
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
	aqb = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	aqc = m.G16
	aqd = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(aqd)+uint32(_consts[87])))
	if aqb != aqc {
		goto m0
	}
	aqe = m.Env.PyDict_SetItem(m, bu, MO, cG)
	a = m.M
	MP = aqe
m1:
	MQ = 0
	if MQ <= MP {
		goto m2
	}
	QC = 530
	QD = cG
	QE = MQ
	goto e6
m0:
	aqf = m.Env.PyObject_SetItem(m, bu, MO, cG)
	a = m.M
	MP = aqf
	goto m1
m2:
	MR = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < MR {
		goto h4
	}
	MS = MR + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = MS
	if MS != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
h4:
	aqg = m.G1
	aqh = *(*int32)(unsafe.Add(a, uint32(aqg)+uint32(_consts[192])))
	d9 = Fn1602(m, bS, aqh, bF, bu)
	a = m.M
	if d9 == 0 {
		QA = lG
		QB = 0
		goto e7
	}
	aqi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d9)
	a = m.M
	Fn1609(m, dz, d9)
	a = m.M
	MT = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < MT {
		goto h5
	}
	MU = MT + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = MU
	if MU != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
h5:
	MV = m.G1
	aqj = *(*int32)(unsafe.Add(a, uint32(MV)+uint32(_consts[1])))
	aqk = *(*int32)(unsafe.Add(a, uint32(MV)+uint32(_consts[192])))
	aql = m.Env.PyDict_SetItem(m, aqj, aqk, d9)
	a = m.M
	if !(0 <= aql) {
		s = bF
		t = lG
		u = d9
		v = bS
		w = bu
		x = 0
		goto c
	}
	MW = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < MW {
		goto h6
	}
	MX = MW + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = MX
	if MX != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
h6:
	MY = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < MY {
		goto h7
	}
	MZ = MY + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = MZ
	if MZ != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
h7:
	M0 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < M0 {
		goto h8
	}
	M1 = M0 + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = M1
	if M1 != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
h8:
	M2 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < M2 {
		goto h9
	}
	M3 = M2 + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = M3
	if M3 != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
h9:
	aqm = m.G1
	aqn = *(*int32)(unsafe.Add(a, uint32(aqm)+uint32(_consts[105])))
	hB = Fn1599(m, aqn)
	a = m.M
	if hB == 0 {
		d = 1
		e = 546
		goto a
	}
	aqo = m.G1
	aqp = *(*int32)(unsafe.Add(a, uint32(aqo)+uint32(_consts[190])))
	hC = Fn1599(m, aqp)
	a = m.M
	if hC == 0 {
		Qz = 0
		goto e8
	}
	fS = Fn1607(m, hB, hC)
	a = m.M
	if fS == 0 {
		Qz = hC
		goto e8
	}
	M4 = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < M4 {
		goto ia
	}
	M5 = M4 + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = M5
	if M5 != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
ia:
	M6 = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < M6 {
		goto ib
	}
	M7 = M6 + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = M7
	if M7 != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
ib:
	aqq = m.G1
	aqr = *(*int32)(unsafe.Add(a, uint32(aqq)+uint32(_consts[190])))
	hD = Fn1599(m, aqr)
	a = m.M
	if hD == 0 {
		Qv = 547
		Qw = 0
		Qx = fS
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
	M8 = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < M8 {
		goto ic
	}
	M9 = M8 + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = M9
	if M9 != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
ic:
	Na = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < Na {
		goto id
	}
	Nb = Na + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = Nb
	if Nb != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
id:
	Nc = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Nc {
		goto m3
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = Nc + 1
m3:
	lI = 545
	be = Fn1603(m, aO)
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
	Nd = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Nd {
		goto ie
	}
	Ne = Nd + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = Ne
	if Ne != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ie:
	bU = Fn1604(m, be)
	a = m.M
	if bU == 0 {
		RU = aO
		RV = lI
		RW = be
		goto c3
	}
	Nf = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[196])))
	aqs = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[47])))
	Nh = 0
	bv = Fn1601(m, bU, be, Ng, Ng, aqs, Nh)
	a = m.M
	if bv == Nh {
		qv = aO
		qw = lI
		qx = bU
		qy = be
		goto aU
	}
	if be == aO {
		goto m4
	}
	aqt = m.G1
	aqu = m.Env.PyDict_SetItemString(m, bv, aqt+96495, aO)
	a = m.M
	if !(0 <= aqu) {
		s = aO
		t = lI
		u = bv
		v = bU
		w = be
		x = 0
		goto c
	}
m4:
	Ni = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Ni {
		goto ig
	}
	Nj = Ni + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = Nj
	if Nj != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
ig:
	dA = m.Env.PyDict_New(m)
	a = m.M
	if dA == 0 {
		Nk = 0
		eq = 549
		er = bv
		es = bU
		et = Nk
		eu = be
		ev = Nk
		goto q
	}
	Nl = m.G1
	aqv = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[97])))
	aqw = *(*int32)(unsafe.Add(a, uint32(Nl)+uint32(_consts[98])))
	aqx = m.Env.PyDict_SetItem(m, dA, aqv, aqw)
	a = m.M
	if aqx < 0 {
		goto be
	}
	Nm = m.G1
	aqy = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[57])))
	aqz = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[190])))
	aqA = m.Env.PyDict_SetItem(m, dA, aqy, aqz)
	a = m.M
	if aqA < 0 {
		goto be
	}
	jD = m.G1
	Nn = 0
	aqB = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[197])))
	aqC = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[47])))
	aqD = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[1])))
	aqE = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[198])))
	dB = Fn1605(m, jD+788832, Nn, aqB, aqC, aqD, aqE)
	a = m.M
	if dB == Nn {
		goto be
	}
	aqF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dB)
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
	aqG = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	aqH = m.G16
	aqI = m.G1
	No = *(*int32)(unsafe.Add(a, uint32(aqI)+uint32(_consts[104])))
	if aqG != aqH {
		goto m5
	}
	aqJ = m.Env.PyDict_SetItem(m, bv, No, dB)
	a = m.M
	Np = aqJ
m6:
	Nq = 0
	if Nq <= Np {
		goto m7
	}
	eq = 549
	er = bv
	es = bU
	et = dB
	eu = be
	ev = Nq
	goto q
m5:
	aqK = m.Env.PyObject_SetItem(m, bv, No, dB)
	a = m.M
	Np = aqK
	goto m6
m7:
	Nr = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < Nr {
		goto ih
	}
	Ns = Nr + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = Ns
	if Ns != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
ih:
	Nt = 545
	aqL = m.G1
	aqM = *(*int32)(unsafe.Add(a, uint32(aqL)+uint32(_consts[196])))
	fT = Fn1602(m, bU, aqM, be, bv)
	a = m.M
	if fT == 0 {
		Nu = 0
		eq = Nt
		er = bv
		es = bU
		et = Nu
		eu = be
		ev = Nu
		goto q
	}
	aqN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fT)
	a = m.M
	Nv = m.G1
	aqO = *(*int32)(unsafe.Add(a, uint32(Nv)+uint32(_consts[1])))
	aqP = *(*int32)(unsafe.Add(a, uint32(Nv)+uint32(_consts[196])))
	aqQ = m.Env.PyDict_SetItem(m, aqO, aqP, fT)
	a = m.M
	if !(0 <= aqQ) {
		qH = Nt
		qI = bv
		qJ = bU
		qK = fT
		qL = be
		goto aR
	}
	Nw = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < Nw {
		goto ii
	}
	Nx = Nw + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = Nx
	if Nx != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
ii:
	Ny = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < Ny {
		goto ij
	}
	Nz = Ny + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = Nz
	if Nz != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
ij:
	NA = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < NA {
		goto ik
	}
	NB = NA + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = NB
	if NB != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ik:
	NC = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < NC {
		goto il
	}
	ND = NC + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = ND
	if ND != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
il:
	aqR = m.G1
	aqS = *(*int32)(unsafe.Add(a, uint32(aqR)+uint32(_consts[111])))
	hE = Fn1599(m, aqS)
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
		Qv = 559
		Qw = 0
		Qx = hE
		goto e9
	}
	NE = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < NE {
		goto im
	}
	NF = NE + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = NF
	if NF != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
im:
	NG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < NG {
		goto m8
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = NG + 1
m8:
	lJ = 559
	aP = Fn1603(m, bf)
	a = m.M
	if aP == 0 {
		lK = 0
		Sp = lJ
		Sq = lK
		Sr = lK
		Ss = lK
		qT = bf
		St = lK
		goto cV
	}
	NH = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < NH {
		goto in
	}
	NI = NH + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = NI
	if NI != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
in:
	bG = Fn1604(m, aP)
	a = m.M
	if bG == 0 {
		qM = lJ
		qN = aP
		qO = bf
		goto aQ
	}
	pL = m.G1
	NJ = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[199])))
	aqT = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[47])))
	aqU = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[200])))
	bg = Fn1601(m, bG, aP, NJ, NJ, aqT, aqU)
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
	aqV = m.G1
	aqW = m.Env.PyDict_SetItemString(m, bg, aqV+96495, bf)
	a = m.M
	if !(0 <= aqW) {
		qH = lJ
		qI = aP
		qJ = bf
		qK = bg
		qL = bG
		goto aR
	}
m9:
	NK = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < NK {
		goto io
	}
	NL = NK + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = NL
	if NL != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
io:
	aqX = m.G1
	aqY = *(*int32)(unsafe.Add(a, uint32(aqX)+uint32(_consts[14])))
	ea = Fn1599(m, aqY)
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
	NM = 0
	NN = m.G1
	aqZ = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[119])))
	aq0 = *(*int32)(unsafe.Add(a, uint32(NN)+uint32(_consts[73])))
	aq1 = m.Env.PyDict_SetItem(m, b8, aqZ, aq0)
	a = m.M
	if aq1 < NM {
		lQ = NM
		goto av
	}
	NO = 0
	NP = m.G1
	aq2 = *(*int32)(unsafe.Add(a, uint32(NP)+uint32(_consts[48])))
	aq3 = *(*int32)(unsafe.Add(a, uint32(NP)+uint32(_consts[39])))
	aq4 = m.Env.PyDict_SetItem(m, b8, aq2, aq3)
	a = m.M
	if aq4 < NO {
		lQ = NO
		goto av
	}
	NQ = 0
	NR = m.G1
	aq5 = *(*int32)(unsafe.Add(a, uint32(NR)+uint32(_consts[120])))
	aq6 = *(*int32)(unsafe.Add(a, uint32(NR)+uint32(_consts[121])))
	aq7 = m.Env.PyDict_SetItem(m, b8, aq5, aq6)
	a = m.M
	if aq7 < NQ {
		lQ = NQ
		goto av
	}
	NS = 0
	NT = m.G1
	aq8 = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[57])))
	aq9 = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[83])))
	ara = m.Env.PyDict_SetItem(m, b8, aq8, aq9)
	a = m.M
	if ara < NS {
		lQ = NS
		goto av
	}
	NU = 0
	jF = m.G1
	arb = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[201])))
	arc = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[47])))
	ard = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1])))
	are = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[202])))
	eb = Fn1605(m, jF+788848, NU, arb, arc, ard, are)
	a = m.M
	if eb == 0 {
		eE = NU
		eF = pM
		eG = 0
		eH = ea
		eI = b8
		eJ = aP
		eK = bg
		eL = bG
		goto o
	}
	arf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eb)
	a = m.M
	arg = m.G1
	pO = *(*int32)(unsafe.Add(a, uint32(arg)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(eb)+64)) = pO
	NV = *(*int32)(unsafe.Add(a, uint32(pO)))
	if 1073741823 < NV {
		goto na
	}
	*(*int32)(unsafe.Add(a, uint32(pO))) = NV + 1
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
	NW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = NW
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eb
	fU = Fn1600(m, ea, b+52, -2147483647, NW)
	a = m.M
	NX = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < NX {
		goto ip
	}
	NY = NX + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = NY
	if NY != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
ip:
	NZ = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < NZ {
		goto iq
	}
	N0 = NZ + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = N0
	if N0 != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
iq:
	if fU == 0 {
		goto fa
	}
	arh = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	ari = m.G16
	arj = m.G1
	N1 = *(*int32)(unsafe.Add(a, uint32(arj)+uint32(_consts[203])))
	if arh != ari {
		goto nb
	}
	ark = m.Env.PyDict_SetItem(m, bg, N1, fU)
	a = m.M
	N2 = ark
nc:
	N3 = 0
	if N3 <= N2 {
		goto nd
	}
	Qs = 562
	Qt = fU
	Qu = N3
	goto fb
nb:
	arl = m.Env.PyObject_SetItem(m, bg, N1, fU)
	a = m.M
	N2 = arl
	goto nc
nd:
	N4 = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < N4 {
		goto ir
	}
	N5 = N4 + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = N5
	if N5 != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
ir:
	arm = m.G1
	arn = *(*int32)(unsafe.Add(a, uint32(arm)+uint32(_consts[199])))
	fV = Fn1602(m, bG, arn, aP, bg)
	a = m.M
	if fV == 0 {
		jQ = 559
		jR = aP
		jS = bg
		jT = bG
		goto U
	}
	aro = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fV)
	a = m.M
	N6 = 0
	N7 = m.G1
	arp = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[1])))
	arq = *(*int32)(unsafe.Add(a, uint32(N7)+uint32(_consts[199])))
	arr = m.Env.PyDict_SetItem(m, arp, arq, fV)
	a = m.M
	if !(N6 <= arr) {
		Qs = 559
		Qt = fV
		Qu = N6
		goto fb
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < N8 {
		goto is
	}
	N9 = N8 + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = N9
	if N9 != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
is:
	Oa = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Oa {
		goto it
	}
	Ob = Oa + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Ob
	if Ob != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
it:
	Oc = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < Oc {
		goto iu
	}
	Od = Oc + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = Od
	if Od != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
iu:
	Oe = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < Oe {
		goto iv
	}
	Of = Oe + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = Of
	if Of != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
iv:
	ars = m.G1
	art = *(*int32)(unsafe.Add(a, uint32(ars)+uint32(_consts[199])))
	hF = Fn1599(m, art)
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
		Sc = 583
		Sd = hF
		goto cZ
	}
	Og = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < Og {
		goto iw
	}
	Oh = Og + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = Oh
	if Oh != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
iw:
	Oi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Oi {
		goto ne
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = Oi + 1
ne:
	pP = 583
	U = Fn1603(m, bh)
	a = m.M
	if U != 0 {
		goto kH
	}
	Oj = 0
	Ok = pP
	Ol = Oj
	Om = Oj
	pQ = bh
	goto kE
kI:
	pR = m.G1
	Op = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[204])))
	aru = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[47])))
	arv = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[205])))
	H = Fn1601(m, bi, U, Op, Op, aru, arv)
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
	Oq = 0
	arw = m.G1
	arx = m.Env.PyDict_SetItemString(m, H, arw+96495, bh)
	a = m.M
	if arx < Oq {
		Qq = bh
		Qr = Oq
		goto fc
	}
nf:
	Or = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Or {
		goto ix
	}
	Os = Or + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Os
	if Os != 0 {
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
		Qp = pS
		goto fd
	}
	Ot = 0
	Ou = 586
	Ov = m.G1
	ary = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[79])))
	arz = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[80])))
	arA = m.Env.PyDict_SetItem(m, b9, ary, arz)
	a = m.M
	if arA < Ot {
		lP = Ot
		goto aw
	}
	Ow = 0
	Ox = m.G1
	arB = *(*int32)(unsafe.Add(a, uint32(Ox)+uint32(_consts[81])))
	arC = *(*int32)(unsafe.Add(a, uint32(Ox)+uint32(_consts[80])))
	arD = m.Env.PyDict_SetItem(m, b9, arB, arC)
	a = m.M
	if arD < Ow {
		lP = Ow
		goto aw
	}
	Oy = 0
	Oz = m.G1
	arE = *(*int32)(unsafe.Add(a, uint32(Oz)+uint32(_consts[82])))
	arF = *(*int32)(unsafe.Add(a, uint32(Oz)+uint32(_consts[80])))
	arG = m.Env.PyDict_SetItem(m, b9, arE, arF)
	a = m.M
	if arG < Oy {
		lP = Oy
		goto aw
	}
	OA = 0
	OB = m.G1
	arH = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[57])))
	arI = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[83])))
	arJ = m.Env.PyDict_SetItem(m, b9, arH, arI)
	a = m.M
	if arJ < OA {
		lP = OA
		goto aw
	}
	OC = 0
	jH = m.G1
	arK = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[206])))
	arL = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[47])))
	arM = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[1])))
	arN = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[207])))
	cH = Fn1605(m, jH+788864, OC, arK, arL, arM, arN)
	a = m.M
	if cH == 0 {
		pU = 0
		f = OC
		g = Ou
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
	arO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	arP = m.Env.PyList_Append(m, bH, cH)
	a = m.M
	arQ = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(arQ)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(cH)+64)) = pV
	OD = *(*int32)(unsafe.Add(a, uint32(pV)))
	if 1073741823 < OD {
		goto ng
	}
	*(*int32)(unsafe.Add(a, uint32(pV))) = OD + 1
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
	arR = *(*int32)(unsafe.Add(a, uint32(H)+4))
	arS = m.G16
	arT = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(arT)+uint32(_consts[87])))
	if arR != arS {
		goto nh
	}
	arU = m.Env.PyDict_SetItem(m, H, OE, cH)
	a = m.M
	OF = arU
ni:
	if OF < 0 {
		Qp = cH
		goto fd
	}
	OG = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < OG {
		goto iy
	}
	OH = OG + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = OH
	if OH != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
iy:
	OI = 594
	cI = m.Env.PyDict_New(m)
	a = m.M
	if cI != 0 {
		goto nj
	}
	eq = OI
	er = bi
	es = H
	et = U
	eu = bH
	ev = 0
	goto q
nh:
	arV = m.Env.PyObject_SetItem(m, H, OE, cH)
	a = m.M
	OF = arV
	goto ni
nj:
	OJ = m.G1
	arW = *(*int32)(unsafe.Add(a, uint32(OJ)+uint32(_consts[119])))
	arX = *(*int32)(unsafe.Add(a, uint32(OJ)+uint32(_consts[73])))
	arY = m.Env.PyDict_SetItem(m, cI, arW, arX)
	a = m.M
	if arY < 0 {
		goto V
	}
	OK = m.G1
	arZ = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[48])))
	ar0 = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[39])))
	ar1 = m.Env.PyDict_SetItem(m, cI, arZ, ar0)
	a = m.M
	if ar1 < 0 {
		goto V
	}
	OL = m.G1
	ar2 = *(*int32)(unsafe.Add(a, uint32(OL)+uint32(_consts[120])))
	ar3 = *(*int32)(unsafe.Add(a, uint32(OL)+uint32(_consts[121])))
	ar4 = m.Env.PyDict_SetItem(m, cI, ar2, ar3)
	a = m.M
	if ar4 < 0 {
		goto V
	}
	OM = m.G1
	ar5 = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[57])))
	ar6 = *(*int32)(unsafe.Add(a, uint32(OM)+uint32(_consts[83])))
	ar7 = m.Env.PyDict_SetItem(m, cI, ar5, ar6)
	a = m.M
	if ar7 < 0 {
		goto V
	}
	jJ = m.G1
	ON = 0
	ar8 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[208])))
	ar9 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[47])))
	asa = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[1])))
	asb = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[209])))
	cJ = Fn1605(m, jJ+788880, ON, ar8, ar9, asa, asb)
	a = m.M
	if cJ == ON {
		goto V
	}
	asc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	asd = m.Env.PyList_Append(m, bH, cJ)
	a = m.M
	ase = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(ase)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(cJ)+64)) = pW
	OO = *(*int32)(unsafe.Add(a, uint32(pW)))
	if 1073741823 < OO {
		goto nk
	}
	*(*int32)(unsafe.Add(a, uint32(pW))) = OO + 1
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
	asf = *(*int32)(unsafe.Add(a, uint32(H)+4))
	asg = m.G16
	ash = m.G1
	OP = *(*int32)(unsafe.Add(a, uint32(ash)+uint32(_consts[203])))
	if asf != asg {
		goto nl
	}
	asi = m.Env.PyDict_SetItem(m, H, OP, cJ)
	a = m.M
	OQ = asi
nm:
	OR = 0
	if OR <= OQ {
		goto nn
	}
	TL = 594
	TM = cJ
	TN = bi
	TO = H
	TP = U
	TQ = bH
	TR = OR
	goto cE
nl:
	asj = m.Env.PyObject_SetItem(m, H, OP, cJ)
	a = m.M
	OQ = asj
	goto nm
nn:
	OS = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < OS {
		goto iz
	}
	OT = OS + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = OT
	if OT != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
iz:
	ask = m.G1
	asl = *(*int32)(unsafe.Add(a, uint32(ask)+uint32(_consts[204])))
	ec = Fn1602(m, bi, asl, U, H)
	a = m.M
	if ec == 0 {
		Qq = bH
		Qr = 0
		goto fc
	}
	asm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ec)
	a = m.M
	Fn1609(m, bH, ec)
	a = m.M
	OU = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < OU {
		goto iA
	}
	OV = OU + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = OV
	if OV != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
iA:
	OW = 0
	OX = m.G1
	asn = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[1])))
	aso = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[204])))
	asp = m.Env.PyDict_SetItem(m, asn, aso, ec)
	a = m.M
	if !(OW <= asp) {
		lS = 583
		lT = ec
		lU = bi
		lV = H
		lW = U
		lX = OW
		goto au
	}
	OY = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < OY {
		goto iB
	}
	OZ = OY + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = OZ
	if OZ != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
iB:
	O0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < O0 {
		goto iC
	}
	O1 = O0 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = O1
	if O1 != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
iC:
	O2 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < O2 {
		goto iD
	}
	O3 = O2 + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = O3
	if O3 != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
iD:
	O4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < O4 {
		goto iE
	}
	O5 = O4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = O5
	if O5 != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
iE:
	asq = m.G1
	asr = *(*int32)(unsafe.Add(a, uint32(asq)+uint32(_consts[93])))
	fW = Fn1599(m, asr)
	a = m.M
	if fW == 0 {
		d = 1
		e = 604
		goto a
	}
	ass = m.G1
	ast = *(*int32)(unsafe.Add(a, uint32(ass)+uint32(_consts[199])))
	hG = Fn1599(m, ast)
	a = m.M
	if hG == 0 {
		ge = 604
		gf = fW
		goto F
	}
	fX = Fn1607(m, fW, hG)
	a = m.M
	if fX == 0 {
		O6 = 0
		h2 = 604
		h3 = O6
		h4 = O6
		h5 = hG
		h6 = fW
		goto Z
	}
	O7 = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < O7 {
		goto iF
	}
	O8 = O7 + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = O8
	if O8 != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
iF:
	O9 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < O9 {
		goto iG
	}
	Pa = O9 + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = Pa
	if Pa != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
iG:
	Pb = 0
	asu = m.G1
	asv = *(*int32)(unsafe.Add(a, uint32(asu)+uint32(_consts[199])))
	hH = Fn1599(m, asv)
	a = m.M
	if hH != 0 {
		goto kF
	}
	Pc = 605
	Pd = fX
	Pe = Pb
	goto fg
kG:
	Pr = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < Pr {
		goto iH
	}
	Ps = Pr + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = Ps
	if Ps != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
iH:
	Pt = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < Pt {
		goto iI
	}
	Pu = Pt + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = Pu
	if Pu != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
iI:
	Pv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Pv {
		goto no
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Pv + 1
no:
	aR = Fn1603(m, aQ)
	a = m.M
	if aR == 0 {
		Pw = 0
		h2 = 603
		h3 = Pw
		h4 = Pw
		h5 = aQ
		h6 = aQ
		goto Z
	}
	Px = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Px {
		goto iJ
	}
	Py = Px + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Py
	if Py != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
iJ:
	Pz = 603
	bI = Fn1604(m, aR)
	a = m.M
	if bI == 0 {
		qP = Pz
		qQ = 0
		qR = aR
		qS = aQ
		goto aP
	}
	PA = m.G1
	PB = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[210])))
	asw = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[47])))
	V = Fn1601(m, bI, aR, PB, PB, asw, 0)
	a = m.M
	if V == 0 {
		qP = Pz
		qQ = bI
		qR = aR
		qS = aQ
		goto aP
	}
	if aR == aQ {
		goto np
	}
	PC = 0
	asx = m.G1
	asy = m.Env.PyDict_SetItemString(m, V, asx+96495, aQ)
	a = m.M
	if !(PC <= asy) {
		lS = 603
		lT = V
		lU = bI
		lV = aR
		lW = aQ
		lX = PC
		goto au
	}
np:
	PD = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < PD {
		goto iK
	}
	PE = PD + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = PE
	if PE != 0 {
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
	PF = 0
	PG = m.G1
	asz = *(*int32)(unsafe.Add(a, uint32(PG)+uint32(_consts[119])))
	asA = *(*int32)(unsafe.Add(a, uint32(PG)+uint32(_consts[73])))
	asB = m.Env.PyDict_SetItem(m, cK, asz, asA)
	a = m.M
	if asB < PF {
		jP = PF
		goto W
	}
	PH = 0
	PI = m.G1
	asC = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[48])))
	asD = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[39])))
	asE = m.Env.PyDict_SetItem(m, cK, asC, asD)
	a = m.M
	if asE < PH {
		jP = PH
		goto W
	}
	PJ = 0
	PK = m.G1
	asF = *(*int32)(unsafe.Add(a, uint32(PK)+uint32(_consts[120])))
	asG = *(*int32)(unsafe.Add(a, uint32(PK)+uint32(_consts[121])))
	asH = m.Env.PyDict_SetItem(m, cK, asF, asG)
	a = m.M
	if asH < PJ {
		jP = PJ
		goto W
	}
	PL = 0
	PM = m.G1
	asI = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[57])))
	asJ = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[83])))
	asK = m.Env.PyDict_SetItem(m, cK, asI, asJ)
	a = m.M
	if asK < PL {
		jP = PL
		goto W
	}
	pY = 0
	jL = m.G1
	asL = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[211])))
	asM = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[47])))
	asN = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	asO = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[212])))
	c2 = Fn1605(m, jL+788896, pY, asL, asM, asN, asO)
	a = m.M
	if c2 == pY {
		jP = pY
		goto W
	}
	asP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	asQ = m.G1
	pZ = *(*int32)(unsafe.Add(a, uint32(asQ)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(c2)+64)) = pZ
	PN = *(*int32)(unsafe.Add(a, uint32(pZ)))
	if 1073741823 < PN {
		goto nq
	}
	*(*int32)(unsafe.Add(a, uint32(pZ))) = PN + 1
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
	asR = *(*int32)(unsafe.Add(a, uint32(V)+4))
	asS = m.G16
	asT = m.G1
	PO = *(*int32)(unsafe.Add(a, uint32(asT)+uint32(_consts[203])))
	if asR != asS {
		goto nr
	}
	asU = m.Env.PyDict_SetItem(m, V, PO, c2)
	a = m.M
	PP = asU
ns:
	PQ = 0
	if PQ <= PP {
		goto nt
	}
	lL = 0
	f = PQ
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
	Qn = 0
	lS = p1
	lT = V
	lU = bI
	lV = aR
	lW = Qn
	lX = Qn
	goto au
W:
	Qm = 0
	l6 = jP
	l7 = pX
	l8 = Qm
	l9 = V
	ma = Qm
	mb = bI
	mc = aR
	md = cK
	goto aB
nr:
	asV = m.Env.PyObject_SetItem(m, V, PO, c2)
	a = m.M
	PP = asV
	goto ns
nt:
	PR = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < PR {
		goto iL
	}
	PS = PR + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = PS
	if PS != 0 {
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
	PT = 0
	PU = m.G1
	asW = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[97])))
	asX = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[98])))
	asY = m.Env.PyDict_SetItem(m, c3, asW, asX)
	a = m.M
	if !(PT <= asY) {
		lN = 0
		f = PT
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
	PV = 0
	PW = m.G1
	asZ = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[57])))
	as0 = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[199])))
	as1 = m.Env.PyDict_SetItem(m, c3, asZ, as0)
	a = m.M
	if as1 < PV {
		Ql = PV
		goto iM
	}
	p0 = 0
	jN = m.G1
	as2 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[213])))
	as3 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[47])))
	as4 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[1])))
	as5 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[214])))
	dC = Fn1605(m, jN+788912, p0, as2, as3, as4, as5)
	a = m.M
	if dC == p0 {
		Ql = p0
		goto iM
	}
	as6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dC)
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
	as7 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	as8 = m.G16
	as9 = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(as9)+uint32(_consts[104])))
	if as7 != as8 {
		goto nu
	}
	ata = m.Env.PyDict_SetItem(m, V, PX, dC)
	a = m.M
	PY = ata
nv:
	PZ = 0
	if PZ <= PY {
		goto nw
	}
	Qh = PZ
	Qi = lM
	Qj = dC
nx:
	Qk = 0
	l6 = Qh
	l7 = Qi
	l8 = Qk
	l9 = V
	ma = Qk
	mb = bI
	mc = aR
	md = Qj
	goto aB
iM:
	lO = 0
	f = Ql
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
	atb = m.Env.PyObject_SetItem(m, V, PX, dC)
	a = m.M
	PY = atb
	goto nv
nw:
	P0 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < P0 {
		goto iN
	}
	P1 = P0 + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = P1
	if P1 != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
iN:
	P2 = 603
	atc = m.G1
	atd = *(*int32)(unsafe.Add(a, uint32(atc)+uint32(_consts[210])))
	fY = Fn1602(m, bI, atd, aR, V)
	a = m.M
	if fY == 0 {
		p1 = P2
		goto bF
	}
	ate = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fY)
	a = m.M
	P3 = 0
	P4 = m.G1
	atf = *(*int32)(unsafe.Add(a, uint32(P4)+uint32(_consts[1])))
	atg = *(*int32)(unsafe.Add(a, uint32(P4)+uint32(_consts[210])))
	ath = m.Env.PyDict_SetItem(m, atf, atg, fY)
	a = m.M
	if !(P3 <= ath) {
		Qh = P3
		Qi = P2
		Qj = fY
		goto nx
	}
	P5 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < P5 {
		goto iO
	}
	P6 = P5 + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = P6
	if P6 != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
iO:
	P7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < P7 {
		goto iP
	}
	P8 = P7 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = P8
	if P8 != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
iP:
	P9 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < P9 {
		goto iQ
	}
	Qa = P9 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = Qa
	if Qa != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
iQ:
	Qb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < Qb {
		goto iR
	}
	Qc = Qb + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = Qc
	if Qc != 0 {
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
	Qd = 0
	Qe = m.G1
	ati = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[1])))
	atj = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[215])))
	atk = m.Env.PyDict_SetItem(m, ati, atj, hI)
	a = m.M
	if !(Qd <= atk) {
		qM = 1
		qN = Qd
		qO = hI
		goto aQ
	}
	Qf = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < Qf {
		goto l
	}
	Qg = Qf + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = Qg
	if Qg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
	goto l
iW:
	ats = m.Env.PyErr_Occurred(m)
	a = m.M
	if ats != 0 {
		goto l
	}
	att = m.G1
	atu = m.G3
	atv = *(*int32)(unsafe.Add(a, uint32(atu)))
	m.Env.PyErr_SetString(m, atv, att+8786)
	a = m.M
	goto l
iY:
	Vl = 0
	goto iZ
}
func Fn7792(m *base.Module, l0 int32) int32 {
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
	Fn7806(m, b9+18430, d, b9+1809)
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
	m.Env.PyErr_SetString(m, gg, ge+118947)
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
	cg = m.Env.PyImport_AddModuleRef(m, cf+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[218]))) = cg
	if cg == 0 {
		c = bw
		d = 1
		goto a
	}
	ch = m.G1
	ci = m.Env.PyImport_AddModuleRef(m, ch+63221)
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
	gj = m.Env.PyObject_SetAttrString(m, gh, bx+95542, gi)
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
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bz + 18435
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = bz + 54148
	cl = e + 48
	gl = m.Env.PyOS_snprintf(m, cl, int32(200), bz+72410, e+ck)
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
	cr = m.Env.PyBytes_FromStringAndSize(m, cq+124857, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[221]))) = cr
	if cr == 0 {
		c = cp
		d = 1
		goto a
	}
	cs = 0
	ct = m.G1
	cu = m.Env.PyUnicode_FromStringAndSize(m, ct+124857, cs)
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
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(gp+507280+bC))))
	am = cw
	a0 = gq | 65280
	X = bC + 1
aH:
	if a0&1 == 0 {
		goto aI
	}
	gr = m.G1
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr+507280+X))))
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
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(gw+507008+a4))))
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
	cz = gt + 507280 + X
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
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu+507280+X+2))))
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
	m.Env.PyErr_SetString(m, kx, kv+71391)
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
	gH = *(*int32)(unsafe.Add(a, uint32(gG+1018132+bK)))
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
	cT = Fn7793(m, 0, cS+878800, az)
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
	*(*int32)(unsafe.Add(a, uint32(gy+1018132+a4+116))) = a6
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
	gV = m.Env.PyDict_GetItemString(m, bM, gU+18435)
	a = m.M
	if gV != 0 {
		goto aW
	}
	cX = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[216])))
	gX = m.Env.PyDict_SetItemString(m, bM, cX+18435, gW)
	a = m.M
	if gX < 0 {
		goto f
	}
aW:
	gY = Fn7794(m)
	a = m.M
	if gY < 0 {
		goto f
	}
	gZ = Fn7795(m)
	a = m.M
	if gZ < 0 {
		goto f
	}
	g0 = Fn7796(m)
	a = m.M
	if g0 < 0 {
		goto f
	}
	g1 = Fn7797(m)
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
	q = Fn7798(m, g5, e+48, 3, bN, bN)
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
	ao = Fn7799(m, q, c0)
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
	ap = Fn7799(m, q, cZ)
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
	aq = Fn7799(m, q, cY)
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
	Z = Fn7798(m, hg, e+48, 1, bP, bP)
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
	ar = Fn7799(m, Z, de)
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
	A = Fn7800(m, hm)
	a = m.M
	if A == 0 {
		c = 1
		d = 9
		goto a
	}
	hn = m.G18
	if A == hn {
		goto O
	}
	ho = m.G17
	if A == ho {
		goto O
	}
	hp = m.G5
	if A != hp {
		goto aZ
	}
O:
	hq = m.G18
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
	aa = Fn7798(m, hs, e+48, dp, ht, dp)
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
	as = Fn7799(m, aa, dr)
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
	B = Fn7798(m, hy, e+48, 2, hz, 1)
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
	at = Fn7799(m, B, dz)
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
	au = Fn7799(m, B, dy)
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
	P = Fn7800(m, hH)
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
	Q = Fn7800(m, hN)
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
	R = Fn7801(m, C, ab)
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
	S = Fn7800(m, hT)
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
	T = Fn7801(m, R, ac)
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
	U = Fn7800(m, hZ)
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
	V = Fn7801(m, T, ad)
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
	W = Fn7800(m, h5)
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
	av = Fn7801(m, V, ae)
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
	f = Fn7802(m, ii, ij, ik)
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
	ip = m.G16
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
	F = Fn7803(m, aC+878688, iz, iA, iB, iC)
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
	iF = m.G16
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
	H = Fn7803(m, aE+878704, iP, iQ, iR, iS)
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
	iV = m.G16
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
	af = Fn7804(m, iZ, i0, f)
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
	b = Fn7802(m, i5, i6, i7)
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
	I = Fn7803(m, aH+878720, je, jf, jg, jh)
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
	jk = m.G16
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
	J = Fn7803(m, aK+878736, ju, jv, jw, jx)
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
	jA = m.G16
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
	K = Fn7803(m, aN+878752, jK, jL, jM, jN)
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
	jQ = m.G16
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
	ag = Fn7803(m, aQ+878768, jX, jY, jZ, j0)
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
	ah = Fn7805(m, j3, e+52, -2147483647)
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
	j5 = m.G16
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
	O = Fn7803(m, aS+878784, kc, kd, ke, kf)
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
	ki = m.G16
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
	ai = Fn7804(m, km, kn, b)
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
	m.Env.PyErr_SetString(m, kF, kD+18430)
	a = m.M
	goto g
aC:
	gb = 0
	goto aD
}
