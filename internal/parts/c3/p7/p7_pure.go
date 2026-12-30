//go:build !arm64 && !amd64

package p7

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p6"
	"unsafe"
)

func Fn500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var dT, Uj, b, u1, hV, u2, Uk, u3, u4, fx, Ul, Um, u5, u6, u7, u8 int32
	var u9, va, e, vb, c, l9, ma, mb, ao, vc, vd, Un, mc, Uo, fy, ve int32
	var vf, Up, Uq, Ur, vg, md, vh, ap, bE, bL, aq, vi, b4, vj, at, vk int32
	var b5, au, hW, f, ax, ab, ay, Us, vl, Ut, vm, Uu, Uv, cn, Uw, vn int32
	var Ux, vo, Uy, Uz, vp, vq, UA, UB, UC, UD, me, vr, vs, bX, vt, vu int32
	var do, mf, UE, UF, vv, hX, vw, vx, UG, az, mg, ag, vy, vz, vA, ac int32
	var aA, UH, vB, UI, hY, UJ, UK, vC, hZ, vD, vE, UL, dU, mh, UM, vF int32
	var vG, UN, UO, vH, vI, mi, UP, UQ, vJ, UR, mj, mk, vK, vL, aB, h0 int32
	var vM, US, vN, an, ah, ai, bz, bY, ad, fz, UT, UU, vO, h1, UV, ml int32
	var vP, mm, vQ, mn, vR, h2, UW, mo, vS, UX, UY, UZ, h3, mp, vT, vU int32
	var vV, U0, U1, U2, U3, vW, U4, U5, mq, mr, af, eP, vX, dV, ms, vY int32
	var U6, U7, vZ, v0, mt, U8, v1, aL, mu, mv, v2, v3, v4, bM, fA, U9 int32
	var Va, v5, h4, Vb, mw, v6, mx, v7, my, v8, h5, Vc, mz, v9, Vd, Ve int32
	var Vf, mA, wa, wb, fB, wc, wd, al, we, wf, Vg, eQ, Vh, mB, wg, Vi int32
	var wh, Vj, mC, Vk, Vl, Vm, Vn, Vo, Vp, Vq, Vr, fC, Vs, wi, wj, Vt int32
	var Vu, Vv, Vw, wk, wl, Vx, wm, dp, wn, mD, wo, wp, fD, wq, Vy, Vz int32
	var wr, ws, mE, mF, VA, wt, mG, mH, wu, wv, bN, fE, VB, VC, ww, h6 int32
	var VD, mI, wx, mJ, wy, mK, wz, h7, VE, mL, wA, VF, VG, VH, mM, wB int32
	var wC, wD, wE, wF, am, wG, wH, VI, mN, VJ, wI, h8, wJ, wK, VK, aj int32
	var aP, wL, VL, VM, VN, VO, VP, wM, wN, wO, fF, VQ, VR, VS, VT, VU int32
	var VV, wP, wQ, dW, h9, mO, wR, wS, fG, wT, wU, VW, mP, VX, ia, wV int32
	var wW, VY, VZ, V0, wX, wY, wZ, w0, mQ, V1, V2, mR, mS, w1, w2, mT int32
	var mU, mV, w3, w4, ib, ic, V3, V4, V5, V6, id, w5, w6, mW, w7, w8 int32
	var mX, w9, xa, xb, d, aR, xc, xd, mY, xe, V7, mZ, V8, ie, xf, xg int32
	var V9, Wa, Wb, dX, xh, xi, xj, Wc, m0, Wd, fH, xk, xl, We, Wf, Wg int32
	var xm, co, Wh, Wi, eR, fI, xn, xo, m1, m2, xp, xq, dY, ig, ih, ii int32
	var xr, Wj, ij, xs, xt, xu, xv, xw, xx, Wk, dZ, m3, Wl, Wm, m4, m5 int32
	var xy, xz, m6, m7, m8, xA, xB, ik, il, Wn, Wo, Wp, xC, Wq, im, xD int32
	var xE, m9, xF, xG, xH, na, xI, xJ, ar, aS, xK, xL, nb, Wr, Ws, fJ int32
	var xM, aT, Wt, Wu, nc, nd, xN, xO, ne, nf, ng, xP, xQ, in, io, Wv int32
	var nh, Ww, Wx, Wy, ni, xR, xS, ae, aU, xT, Wz, xU, WA, xV, nj, as int32
	var av, xW, aV, WB, xX, WC, bi, xY, xZ, x0, WD, x1, WE, WF, x2, x3 int32
	var ip, x4, x5, WG, fK, nk, aW, x6, x7, x8, WH, x9, WI, ya, WJ, WK int32
	var iq, cp, WL, WM, WN, yb, WO, ir, yc, yd, nl, ye, yf, nm, cq, cr int32
	var yg, yh, WP, WQ, WR, WS, yi, yj, nn, yk, yl, is, WT, WU, fL, ym int32
	var WV, WW, no, np, yn, yo, nq, nr, ns, yp, yq, it, iu, WX, nt, WY int32
	var WZ, W0, nu, yr, ys, yt, iv, yu, yv, yw, W1, W2, nv, d0, nw, nx int32
	var iw, yx, yy, W3, W4, W5, yz, yA, W6, W7, W8, W9, ny, fM, Xa, Xb int32
	var Xc, Xd, nz, nA, yB, nB, yC, yD, aD, yE, yF, yG, Xe, Xf, nC, Xg int32
	var Xh, yH, Xi, yI, yJ, Xj, fN, Xk, Xl, Xm, Xn, fO, Xo, Xp, ix, Xq int32
	var Xr, Xs, yK, nD, yL, yM, bw, Xt, Xu, fP, yN, yO, Xv, yP, Xw, yQ int32
	var Xx, Xy, nE, nF, yR, yS, nG, Xz, XA, XB, XC, yT, nH, yU, yV, fQ int32
	var XD, XE, yW, yX, XF, XG, yY, XH, XI, XJ, iy, yZ, iz, iA, XK, XL int32
	var XM, y0, XN, y1, fR, nI, XO, XP, XQ, y2, d1, d2, d3, XR, XS, bO int32
	var y3, y4, y5, y6, y7, y8, y9, eS, iB, iC, iD, za, zb, XT, iE, iF int32
	var iG, iH, zc, zd, ze, fS, XU, zf, XV, XW, iI, XX, XY, zg, zh, nJ int32
	var zi, bj, bZ, dq, dr, nK, zj, zk, zl, zm, XZ, X0, nL, nM, zn, zo int32
	var nN, nO, nP, zp, zq, iJ, iK, X1, nQ, X2, X3, X4, nR, zr, zs, fT int32
	var zt, zu, zv, zw, zx, a1, zy, X5, zz, X6, zA, X7, zB, X8, X9, nS int32
	var zC, nT, Ya, Yb, nU, nV, zD, zE, nW, nX, nY, zF, zG, iL, iM, Yc int32
	var Yd, Ye, d4, zH, Yf, Yg, Yh, nZ, zI, zJ, zK, zL, n0, zM, zN, zO int32
	var eT, n1, zP, eU, zQ, zR, zS, zT, zU, zV, zW, zX, zY, bP, iN, iO int32
	var d5, bF, bG, bH, bI, bA, iP, Yi, Yj, zZ, z0, Yk, z1, Yl, z2, Ym int32
	var Yn, iQ, n2, Yo, Yp, z3, n3, z4, z5, z6, n4, Yq, Yr, n5, fU, z7 int32
	var z8, n6, n7, n8, z9, Aa, iR, fV, iS, Ys, Yt, Yu, n9, Ab, Ac, Ad int32
	var oa, Ae, Af, bx, bp, ob, Yv, Ag, Yw, Yx, Yy, Yz, YA, YB, Ah, Ai int32
	var Aj, Ak, bs, YC, Al, eV, oc, bk, by, cs, ct, bQ, YD, YE, YF, bB int32
	var ds, bR, YG, YH, dt, YI, YJ, od, fW, Am, An, oe, of, Ao, Ap, d6 int32
	var iT, iU, YK, Aq, YL, YM, Ar, As, d7, YN, YO, YP, YQ, At, Au, YR int32
	var iV, Av, Aw, Ax, YS, YT, YU, Ay, Az, YV, YW, og, YX, YY, AA, YZ int32
	var oh, AB, AC, AD, Y0, oi, Y1, Y2, oj, fX, AE, AF, ok, ol, om, AG int32
	var AH, iW, fY, iX, Y3, Y4, Y5, on, AI, AJ, oo, AK, AL, iY, d8, Y6 int32
	var Y7, Y8, Y9, AM, AN, Za, iZ, AO, AP, AQ, Zb, op, Zc, Zd, fZ, Ze int32
	var Zf, oq, or, AR, AS, os, ot, ou, AT, AU, i0, i1, Zg, Zh, AV, Zi int32
	var Zj, ov, AW, AX, ow, d9, Zk, Zl, Zm, Zn, AY, AZ, Zo, A0, i2, A1 int32
	var A2, ox, Zp, Zq, f0, Zr, Zs, oy, oz, A3, A4, oA, oB, oC, A5, A6 int32
	var i3, i4, Zt, Zu, A7, Zv, Zw, oD, A8, A9, i5, i6, Ba, Bb, Bc, Zx int32
	var Zy, oE, Zz, ZA, ZB, Bd, ZC, ZD, oF, Be, Bf, Bg, b6, i7, ZE, ZF int32
	var cu, oG, ZG, ZH, cv, ZI, ZJ, i8, oH, Bh, Bi, Bj, Bk, oI, f1, Bl int32
	var Bm, Bn, ZK, Bo, Bp, oJ, ZL, ZM, ZN, oK, f2, Bq, Br, oL, oM, Bs int32
	var Bt, i9, ea, ja, ZO, ZP, Bu, ZQ, ZR, oN, Bv, Bw, Bx, By, jb, eb int32
	var ZS, ZT, ZU, ZV, Bz, BA, cw, ZW, BB, jc, BC, BD, ZX, ZY, f3, ZZ int32
	var Z0, oO, f4, BE, BF, oP, oQ, oR, BG, BH, jd, f5, je, Z1, Z2, oS int32
	var BI, BJ, BK, BL, b7, oT, BM, Z3, oU, cx, jf, du, Z4, Z5, Z6, Z7 int32
	var BN, BO, Z8, jg, BP, BQ, BR, Z9, aaa, oV, oW, BS, oX, BT, BU, BV int32
	var oY, BW, oZ, BX, BY, aab, eW, aac, aad, aae, BZ, B0, aaf, jh, B1, B2 int32
	var B3, B4, aag, o0, aah, aai, f6, aaj, B5, aak, B6, aal, aam, b8, o1, B7 int32
	var B8, B9, aan, Ca, o2, aao, aap, aaq, aar, aas, aat, aau, o3, f7, Cb, Cc int32
	var o4, o5, Cd, Ce, dv, ji, jj, aav, aaw, aax, f8, Cf, aay, Cg, aaz, aaA int32
	var o6, Ch, Ci, o7, Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, b0, Cr, aaB, o8 int32
	var Cs, Ct, o9, Cu, aaC, Cv, aaD, Cw, aaE, aaF, cy, aaG, aaH, aaI, aaJ, Cx int32
	var Cy, aaK, Cz, jk, CA, CB, aaL, aaM, f9, aaN, aaO, pa, ga, CC, CD, pb int32
	var pc, pd, CE, CF, jl, gb, jm, CG, aaP, aaQ, pe, CH, CI, pf, CJ, CK int32
	var aaR, pg, CL, CM, CN, CO, CP, CQ, CR, jn, jo, gc, gd, aaS, ph, CS int32
	var CT, pi, aaT, aaU, CU, CV, aaV, CW, aaW, CX, aaX, aaY, jp, CY, aaZ, CZ int32
	var bS, pj, C0, C1, pk, C2, C3, pl, aa0, C4, C5, pm, aa1, C6, aa2, aa3 int32
	var aa4, aa5, aa6, C7, C8, C9, dw, aa7, Da, ge, jq, bC, jr, Db, eX, cz int32
	var aa8, aa9, aba, ak, js, ec, Dc, pn, Dd, dx, abb, abc, abd, abe, De, b9 int32
	var abf, jt, Df, Dg, Dh, abg, abh, ju, Di, Dj, po, bJ, gf, abi, abj, pp int32
	var Dk, dy, pq, Dl, Dm, Dn, eY, abk, abl, dz, abm, abn, pr, gg, Do, Dp int32
	var ps, pt, Dq, Dr, jv, ed, jw, abo, Ds, abp, abq, Dt, Du, ee, abr, abs int32
	var abt, abu, Dv, abv, jx, Dw, Dx, Dy, Dz, pu, abw, DA, abx, aby, abz, abA int32
	var abB, abC, abD, abE, abF, abG, abH, jy, pv, abI, DB, abJ, abK, abL, abM, abN int32
	var abO, abP, abQ, abR, abS, abT, jz, DC, pw, abU, DD, abV, abW, abX, abY, abZ int32
	var ab0, ab1, ab2, ab3, ab4, ab5, gh, eZ, DE, ab6, ab7, DF, ab8, DG, ab9, aca int32
	var cA, acb, acc, acd, ace, DH, DI, acf, jA, DJ, DK, DL, px, acg, ach, dA int32
	var aci, acj, py, pz, DM, DN, DO, DP, gi, pA, DQ, DR, DS, ack, DT, DU int32
	var pB, ef, acl, acm, acn, aco, DV, DW, cB, acp, jB, DX, DY, DZ, acq, acr int32
	var acs, D0, pC, D1, D2, D3, act, acu, cC, acv, acw, jC, pD, D4, D5, D6 int32
	var D7, gj, D8, D9, jD, acx, gk, Ea, acy, Eb, acz, pE, Ec, Ed, Ee, Ef int32
	var Eg, Eh, Ei, acA, pF, Ej, Ek, pG, acB, acC, gl, acD, acE, pH, gm, El int32
	var Em, pI, pJ, pK, En, Eo, gn, jE, jF, acF, Ep, acG, pL, Eq, Er, pM int32
	var eg, acH, acI, acJ, acK, Es, Et, acL, jG, Eu, Ev, Ew, Ex, Ey, acM, acN int32
	var acO, Ez, EA, EB, acP, acQ, cD, acR, acS, pN, e0, EC, ED, pO, pP, EE int32
	var EF, eh, jH, jI, acT, EG, acU, acV, EH, EI, jJ, EJ, EK, gp, acW, acX int32
	var gq, acY, EL, acZ, EM, ac0, ac1, bT, pQ, EN, EO, EP, ac2, ac3, pR, ac4 int32
	var ac5, ac6, EQ, ac7, ac8, pS, ER, ES, ET, ac9, dB, EU, ada, EV, pT, adb int32
	var adc, add, ade, adf, adg, adh, jK, pU, EW, EX, EY, EZ, E0, e1, E1, E2 int32
	var adi, adj, adk, gr, E3, adl, E4, adm, adn, pV, E5, E6, pW, E7, E8, pX int32
	var E9, Fa, Fb, Fc, ca, Fd, ei, Fe, ado, adp, Ff, adq, Fg, adr, Fh, ads int32
	var adt, pY, gs, adu, Fi, adv, Fj, adw, adx, ej, pZ, Fk, Fl, Fm, p0, ady int32
	var adz, p1, gt, Fn, Fo, p2, p3, p4, Fp, Fq, gu, jL, jM, adA, adB, adC int32
	var p5, Fr, Fs, Ft, Fu, p6, Fv, Fw, gv, ek, adD, adE, adF, adG, Fx, adH int32
	var jN, Fy, Fz, FA, gw, adI, FB, adJ, FC, adK, adL, p7, p8, FD, FE, FF int32
	var adM, FG, FH, adN, FI, adO, adP, FJ, p9, FK, FL, FM, adQ, qa, adR, FN int32
	var adS, adT, adU, adV, adW, adX, adY, adZ, ad0, ad1, ad2, gx, el, qb, ad3, FO int32
	var ad4, ad5, ad6, ad7, ad8, ad9, aea, aeb, aec, aed, aee, gy, jO, qc, aef, aeg int32
	var aeh, FP, aei, aej, FQ, FR, FS, FT, FU, gz, FV, FW, qd, FX, FY, qe int32
	var aek, ael, aem, aen, aeo, FZ, F0, F1, F2, jP, qf, F3, F4, em, F5, en int32
	var jQ, eo, ep, e2, qg, qh, qi, qj, qk, ql, qm, qn, qo, jR, e3, aep int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, aeq, aer, qp int32
	var qq, qr, F6, F7, aes, aet, bf, F8, aeu, aev, aew, F9, dC, cE, aex, aey int32
	var qs, gA, Ga, Gb, qt, qu, Gc, Gd, eq, jS, jT, aez, Ge, aeA, aeB, Gf int32
	var Gg, jU, aeC, cF, Gh, Gi, Gj, qv, aeD, aeE, aeF, jV, Gk, Gl, Gm, aeG int32
	var Gn, aeH, Go, aeI, aeJ, cG, Gp, aeK, aeL, aeM, aeN, Gq, aeO, Gr, jW, Gs int32
	var Gt, qw, aeP, aeQ, Gu, Gv, aeR, aeS, Gw, aeT, Gx, aeU, Gy, aeV, aeW, qx int32
	var qy, aeX, aeY, qz, gB, Gz, GA, qA, qB, qC, GB, GC, jX, gC, jY, aeZ int32
	var ae0, ae1, ae2, qD, GD, GE, qE, GF, GG, qF, GH, GI, GJ, GK, ae3, ae4 int32
	var qG, bt, qH, ae5, ae6, gD, qI, ae7, ae8, qJ, qK, GL, GM, qL, qM, qN int32
	var GN, GO, jZ, j0, ae9, gE, afa, afb, afc, qO, GP, GQ, GR, cH, GS, afd int32
	var afe, GT, GU, qP, GV, aff, GW, qQ, GX, GY, gF, afg, afh, afi, afj, qR int32
	var GZ, G2, afk, afl, afm, qS, G3, qT, G7, qU, G8, Ha, qV, Hb, Hc, qW int32
	var Hd, afn, qX, qY, afo, He, Hf, qZ, Hg, Hh, q0, afp, Hi, Hj, afq, afr int32
	var afs, aft, afu, afv, q1, Hk, Hl, Hm, Hn, Ho, Hp, Hq, gG, q2, bU, bV int32
	var afw, afx, afy, Hr, afz, q3, afA, Hs, afB, Ht, afC, afD, q4, afE, q5, afF int32
	var afG, q6, q7, Hu, Hv, q8, q9, ra, Hw, Hx, j1, j2, afH, afI, afJ, Hy int32
	var afK, afL, rb, Hz, HA, rc, HB, HC, HD, afM, e4, afN, HE, afO, HF, afP int32
	var bu, rd, gH, HG, re, HH, HI, rf, rg, afQ, afR, afS, afT, afU, HJ, rh int32
	var HK, HL, ri, HM, HN, rj, cb, rk, afV, afW, afX, afY, afZ, af0, af1, HO int32
	var rl, af2, HP, HQ, j3, j4, j5, j6, j7, HR, af3, HS, af4, e5, rm, b1 int32
	var af5, HT, af6, HU, af7, af8, e6, af9, HV, aga, HW, agb, agc, er, rn, HX int32
	var HY, HZ, H0, agd, age, H1, agf, H2, agg, agh, cI, agi, H3, agj, H4, agk int32
	var agl, ro, H5, H6, agm, agn, ago, rp, rq, H7, H8, H9, Ia, agp, gI, agq int32
	var agr, ags, Ib, Ic, Id, gJ, j8, Ie, agt, If, agu, Ig, agv, gK, Ih, Ii int32
	var agw, Ij, agx, agy, agz, agA, rr, Ik, Il, Im, In, rs, agB, Io, Ip, j9 int32
	var ka, kb, kc, kd, Iq, agC, Ir, agD, e7, Is, b2, agE, It, agF, Iu, agG int32
	var agH, cJ, agI, Iv, agJ, Iw, agK, agL, ke, Ix, Iy, agM, gL, Iz, IA, agN int32
	var agO, IB, agP, IC, agQ, agR, e8, agS, ID, agT, IE, agU, agV, es, rt, IF int32
	var IG, agW, agX, ru, IH, II, IJ, IK, agY, gM, agZ, ag0, ag1, IL, IM, IN int32
	var gN, kf, IO, ag2, IP, ag3, IQ, ag4, gO, IR, IS, ag5, IT, ag6, ag7, ag8 int32
	var ag9, rv, IU, IV, IW, aha, IX, ahb, IY, ahc, ahd, kg, IZ, ahe, ahf, ahg int32
	var ahh, rw, I0, I1, rx, ry, ahi, ahj, cc, e9, gP, gQ, ahk, ahl, ahm, ahn int32
	var I2, aho, ahp, rz, gR, I3, I4, rA, rB, I5, I6, kh, dD, ki, ahq, ahr int32
	var ahs, dE, I7, aht, ahu, I8, I9, rC, Ja, Jb, Jc, Jd, Je, Jf, Jg, ahv int32
	var ahw, ahx, ahy, rD, Jh, Ji, Jj, ahz, ahA, Jk, rE, Jl, Jm, gS, Jn, ahB int32
	var ahC, ahD, ahE, fa, Jo, et, ahF, ahG, kj, rF, Jp, Jq, Jr, Js, kk, gT int32
	var Jt, Ju, ahH, ahI, gU, Jv, ahJ, Jw, ahK, rG, Jx, Jy, Jz, JA, rH, JB int32
	var JC, JD, JE, JF, JG, ahL, ahM, ahN, ahO, rI, JH, JI, rJ, JJ, ahP, ahQ int32
	var ahR, ahS, rK, JK, JL, gV, ahT, ahU, ahV, JM, JN, ahW, ahX, ahY, ahZ, rL int32
	var JO, JP, JQ, ah0, ah1, ah2, ah3, rM, rN, ah4, ah5, ah6, ah7, ah8, ah9, aia int32
	var aib, aic, aid, JR, aie, aif, aig, aih, aii, rO, JS, JT, JU, rP, JV, fb int32
	var rQ, JW, JX, JY, aij, aik, ail, aim, JZ, J0, J1, ain, aio, aip, aiq, air int32
	var ais, ait, aiu, aiv, gW, J2, rR, aiw, J3, aix, aiy, aiz, rS, aiA, aiB, J4 int32
	var aiC, gX, rT, aiD, gY, gZ, aiE, aiF, fc, rU, g0, J5, aiG, aiH, fd, fe int32
	var J6, J7, J8, aiI, aiJ, aiK, J9, aiL, aiM, aiN, aiO, aiP, aiQ, aiR, aiS, aiT int32
	var aiU, Ka, rV, Kb, Kc, kl, cK, g1, aiV, aiW, aiX, km, Kd, aiY, aiZ, Ke int32
	var Kf, ai0, ai1, Kg, dF, ai2, rW, Kh, Ki, Kj, ai3, Kk, ai4, Kl, ai5, ai6 int32
	var rX, Km, Kn, ff, rY, ai7, ai8, rZ, r0, Ko, Kp, r1, r2, r3, Kq, Kr int32
	var kn, ko, ai9, aja, ajb, ajc, Ks, Kt, r4, Ku, Kv, Kw, aZ, r5, ajd, aje int32
	var cL, fg, Kx, ajf, ajg, cM, ajh, Ky, aji, Kz, ajj, ajk, r6, ajl, ajm, r7 int32
	var fh, KA, KB, r8, r9, KC, KD, kp, eu, kq, ajn, ajo, KE, ajp, ajq, sa int32
	var KF, KG, KH, KI, KJ, ajr, ajs, ajt, sb, fi, KK, KL, sc, sd, KM, KN int32
	var ev, kr, ks, aju, ajv, ajw, ajx, KO, ajy, ajz, se, KP, KQ, KR, KS, KT int32
	var sf, ajA, KU, ajB, KV, ajC, ajD, KW, sg, KX, KY, KZ, ajE, ajF, dG, K0 int32
	var ajG, ajH, ajI, ajJ, K1, ajK, kt, K2, K3, K4, K5, sh, si, ajL, ajM, K6 int32
	var sj, K7, K8, ku, K9, sk, ajN, ajO, ajP, sl, La, Lb, Lc, kv, Ld, Le int32
	var ajQ, ajR, ajS, ajT, Lf, Lg, Lh, ajU, Li, sm, ajV, ajW, ajX, ajY, kw, Lj int32
	var sn, Lk, Ll, so, ajZ, aj0, Lm, Ln, aj1, Lo, kx, fj, Lp, fk, ky, aj2 int32
	var aj3, aj4, kz, Lq, Lr, sp, sq, Ls, aj5, aj6, aj7, b3, Lt, Lu, aj8, Lv int32
	var aj9, sr, ss, Lw, Lx, st, su, sv, Ly, Lz, kA, kB, aka, akb, LA, g2 int32
	var akc, sw, LB, LC, LD, LE, sx, akd, sy, LF, LG, LH, LI, LJ, LK, LL int32
	var bW, sz, kC, sA, sB, sC, sD, sE, sF, sG, sH, bl, bm, bn, sI, dH int32
	var g3, ew, ex, fl, sJ, ey, kD, ez, dI, fm, LM, eA, sK, sL, fn, sM int32
	var sN, sO, sP, sQ, sR, sS, sT, LN, cd, kE, kF, kG, ake, akf, sU, sV int32
	var akg, akh, LO, LP, kH, aki, akj, akk, sW, sX, sY, LQ, fo, sZ, LR, LS int32
	var s0, LT, LU, s1, LV, LW, kI, akl, akm, LX, LY, LZ, akn, s2, L0, eB int32
	var eC, L7, L8, L9, eD, kJ, s3, Ma, Mb, Mc, g4, Md, kK, kL, kM, g5 int32
	var kN, kO, Me, Mf, Mg, g6, s4, s5, s6, s7, s8, s9, ta, tb, Mh, tc int32
	var td, te, tf, tg, th, ti, tj, tk, tl, kP, kQ, kR, kS, kT, kU, kV int32
	var kW, kX, kY, kZ, k0, cN, tm, tn, to, tp, tq, tr, ts, tt, tu, tv int32
	var tw, tx, ty, dJ, Mi, Mj, Mk, Ml, Mm, Mn, Mo, Mp, Mq, Mr, k1, Ms int32
	var Mt, Mu, cO, Mv, tz, tA, ce, k2, k3, cf, Mw, Mx, My, Mz, MA, MB int32
	var MC, MD, ME, MF, MG, MH, MI, MJ, k4, MK, ML, MM, dK, MN, MO, MP int32
	var MQ, MR, MS, MT, MU, MV, MW, MX, MY, MZ, M0, M1, M2, M3, M4, M5 int32
	var M6, M7, M8, M9, Na, Nb, Nc, k5, k6, dL, tB, fp, fq, cg, k7, k8 int32
	var dM, Nd, Ne, Nf, Ng, Nh, Ni, Nj, Nk, Nl, Nm, Nn, No, Np, Nq, Nr int32
	var Ns, Nt, Nu, Nv, Nw, Nx, Ny, Nz, NA, NB, NC, ND, NE, NF, NG, NH int32
	var NI, NJ, NK, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll int32
	var lm, ln, lo, tC, bq, dN, NL, NM, bo, tD, eE, NN, NO, NP, NQ, NR int32
	var NS, NT, NU, NV, NW, NX, NY, NZ, N0, N1, N2, N3, N4, N5, ch, tE int32
	var tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU int32
	var tV, tW, tX, lp, N6, N7, aX, lq, lr, eF, N8, N9, Oa, Ob, Oc, Od int32
	var Oe, Of, Og, bv, Oh, ako, Oi, akp, Oj, akq, akr, eG, Ok, ci, Ol, aks int32
	var Om, akt, aku, On, akv, ls, Oo, Op, tY, Oq, Or, Os, lt, cj, Ot, Ou int32
	var Ov, akw, Ow, tZ, akx, aky, Ox, lu, Oy, Oz, akz, g7, OA, OB, OC, akA int32
	var OD, OE, ck, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, bK int32
	var OF, OG, OH, OI, OJ, OK, OL, OM, ON, OO, bD, fr, OP, OQ, OR, OS int32
	var OT, OU, OV, OW, OX, OY, OZ, O0, O1, O2, O3, O4, O5, bg, lv, lw int32
	var lx, O6, O7, O8, O9, Pa, Pb, uc, Pc, Pd, Pe, Pf, Pg, Ph, Pi, Pj int32
	var Pk, bh, cl, Pl, Pm, akB, akC, akD, ud, akE, akF, ue, Pn, Po, cP, aM int32
	var br, Pp, Pq, Pr, akG, Ps, Pt, akH, akI, Pu, Pv, ly, Pw, Px, akJ, dO int32
	var Py, lz, akK, akL, akM, akN, Pz, akO, lA, PA, PB, PC, PD, akP, PE, PF int32
	var akQ, akR, PG, PH, lB, PI, PJ, akS, dP, PK, akT, akU, akV, akW, PL, akX int32
	var lC, PM, PN, PO, PP, akY, akZ, dQ, eH, PQ, PR, PS, aN, g8, g9, aO int32
	var PT, PU, PV, PW, PX, aQ, aw, PY, PZ, P0, P1, ak0, uf, ak1, ha, P2 int32
	var P3, ak2, ak3, ak4, ug, eI, ak5, ak6, ak7, ak8, P4, P5, ak9, lD, P6, P7 int32
	var P8, P9, ala, uh, alb, hb, Qa, Qb, alc, ald, ale, ui, Qc, Qd, uj, Qe int32
	var Qf, Qg, Qh, alf, uk, alg, hc, Qi, Qj, alh, ali, alj, ul, Qk, lE, Ql int32
	var um, Qm, Qn, Qo, Qp, Qq, alk, un, all, lF, Qr, Qs, alm, aln, alo, Qt int32
	var Qu, alp, Qv, alq, Qw, alr, als, eJ, uo, alt, alu, up, uq, Qx, Qy, ur int32
	var us, ut, Qz, QA, lG, lH, alv, alw, QB, alx, lI, QC, QD, QE, QF, uu int32
	var QG, QH, fs, QI, aly, QJ, uv, QK, QL, uw, QM, QN, ux, QO, alz, uy int32
	var alA, hd, QP, QQ, alB, alC, alD, QR, uz, eK, alE, QS, alF, QT, alG, alH int32
	var uA, alI, alJ, alK, uB, ft, QU, QV, uC, uD, QW, QX, eL, lJ, lK, alL int32
	var alM, QY, alN, lL, QZ, Q0, uE, Q1, Q2, Q3, Q4, he, dR, Q5, Q6, uF int32
	var Q7, alO, uG, alP, lM, Q8, Q9, alQ, alR, alS, Ra, Rb, Rc, aF, alT, Rd int32
	var alU, Re, alV, alW, uH, uI, alX, alY, alZ, fu, uJ, Rf, Rg, uK, uL, uM int32
	var Rh, Ri, dS, lN, lO, al0, al1, Rj, al2, Rk, Rl, uN, Rm, Rn, uO, Ro int32
	var Rp, eM, fv, Rq, Rr, Rs, al3, Rt, al4, Ru, al5, al6, lP, Rv, uP, Rw int32
	var Rx, lQ, Ry, Rz, RA, al7, RB, al8, RC, al9, ama, lR, RD, uQ, RE, RF int32
	var uR, RG, RH, RI, amb, RJ, amc, RK, amd, ame, lS, amf, RL, uS, RM, RN int32
	var uT, RO, RP, RQ, amg, RR, amh, RS, ami, amj, lT, amk, RT, uU, RU, RV int32
	var uV, RW, RX, RY, aml, RZ, amm, R0, amn, amo, lU, aG, R1, R2, R3, aH int32
	var aI, aJ, R4, aK, R5, uW, eN, eO, uX, cQ, R6, uY, uZ, R7, R8, R9 int32
	var Sa, Sb, fw, Sc, Sd, Se, Sf, Sg, Sh, Si, Sj, Sk, Sl, Sm, a0, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn int32
	var u0, aE, Sn, aC, So, Sp, cm, Sq, Sr, Ss, St, Su, Sv, Sw, Sx, Sy int32
	var Sz, SA, SB, aY, h, i, j, k, g, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, lV, SC, SD, lW, SE, SF, lX, SG, SH, lY, SI, SJ, lZ, SK, SL int32
	var SM, SN, l6, SO, SP, l7, SQ, SR, SS, hf, ST, hg, hh, l8, hi, hj int32
	var hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz int32
	var hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP int32
	var hQ, hR, hS, hT, hU, SU, SV, SW, SX, SY, SZ, S0, S1, S2, S3, S4 int32
	var S5, S6, S7, S8, S9, Ta, Tb, Tc, Td, Te, Tf, Tg, Th, Ti, Tj, Tk int32
	var Tl, Tm, Tn, To, Tp, Tq, Tr, Ts, Tt, Tu, Tv, Tw, Tx, Ty, Tz, TA int32
	var TB, TC, TD, TE, TF, TG, TH, TI, TJ, TK, TL, TM, TN, TO, TP, TQ int32
	var TR, TS, TT, TU, TV, TW, TX, TY, TZ, T1, T2, T3, T4, T5, T6, T7 int32
	var T8, T9, Ua, Ub, Uc, Ud, Ue, Uf, Ug, Uh, Ui int32
	_, _, _, _, _, _, _, _, _ = Ul, Yy, aa4, afj, afm, afs, aid, aiz, aiU
	dT = 0
	Uj = m.G0
	b = Uj - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dT
	u1 = m.G1
	hV = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[0])))
	u2 = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[1])))
	if u2 < 1 {
		goto b0
	}
	Uk = *(*int32)(unsafe.Add(a, uint32(hV)+16))
	if Uk != 12 {
		goto b0
	}
	u3 = m.G1
	u4 = u2 + -1
	*(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[1]))) = u4
	fx = *(*int32)(unsafe.Add(a, uint32(u3+860884+u4<<2)+2808))
	*(*int32)(unsafe.Add(a, uint32(fx)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(fx))) = 0
	Ul = m.Env.PyObject_Init(m, fx, hV)
	a = m.M
	m.Env.PyObject_GC_Track(m, fx)
	a = m.M
	e = fx
hp:
	vb = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < vb {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = vb + 1
hq:
	c = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	if c != 0 {
		goto hr
	}
	l9 = e
	ma = 0
	mb = 125
b1:
	ao = 0
	h = l2
	i = ao
	j = ao
	k = l9
	g = ma
	l = mb
	n = ao
	o = ao
	p = ao
	q = ao
	r = ao
	s = ao
	t = ao
	u = ao
	v = ao
	w = ao
	x = ao
	y = ao
	z = ao
	A = ao
	B = ao
	C = ao
	D = ao
	E = ao
	F = ao
	G = ao
	H = ao
	I = ao
	J = ao
	K = ao
	L = ao
	N = ao
	O = ao
	P = ao
	Q = ao
	R = ao
	S = ao
	T = ao
	U = ao
	V = ao
	W = ao
	X = ao
	Y = ao
	Z = ao
	aa = ao
a:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if lV == 0 {
		goto Q
	}
	SC = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < SC {
		goto Q
	}
	SD = SC + -1
	*(*int32)(unsafe.Add(a, uint32(lV))) = SD
	if SD != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, lV)
	a = m.M
Q:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if lW == 0 {
		goto R
	}
	SE = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < SE {
		goto R
	}
	SF = SE + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = SF
	if SF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
R:
	lX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if lX == 0 {
		goto S
	}
	SG = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < SG {
		goto S
	}
	SH = SG + -1
	*(*int32)(unsafe.Add(a, uint32(lX))) = SH
	if SH != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
S:
	lY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if lY == 0 {
		goto T
	}
	SI = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < SI {
		goto T
	}
	SJ = SI + -1
	*(*int32)(unsafe.Add(a, uint32(lY))) = SJ
	if SJ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, lY)
	a = m.M
T:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if lZ == 0 {
		goto U
	}
	SK = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < SK {
		goto U
	}
	SL = SK + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = SL
	if SL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
U:
	if g == 0 {
		goto V
	}
	SM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < SM {
		goto V
	}
	SN = SM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = SN
	if SN != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
V:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if l6 == 0 {
		goto W
	}
	SO = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < SO {
		goto W
	}
	SP = SO + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = SP
	if SP != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
W:
	l7 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if l7 == 0 {
		goto X
	}
	SQ = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < SQ {
		goto X
	}
	SR = SQ + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = SR
	if SR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
X:
	SS = m.G1
	Fn359(m, SS+72129, l, SS+2146)
	a = m.M
	hf = h
	ST = 0
	hg = i
	hh = j
	l8 = k
	hi = n
	hj = o
	hk = p
	hl = q
	hm = r
	hn = s
	ho = t
	hp = u
	hq = v
	hr = w
	hs = x
	ht = y
	hu = z
	hv = A
	hw = B
	hx = C
	hy = D
	hz = E
	hA = F
	hB = G
	hC = H
	hD = I
	hE = J
	hF = K
	hG = L
	hH = N
	hI = O
	hJ = P
	hK = Q
	hL = R
	hM = S
	hN = T
	hO = U
	hP = V
	hQ = W
	hR = X
	hS = Y
	hT = Z
	hU = aa
hs:
	if hi == 0 {
		goto Y
	}
	SU = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < SU {
		goto Y
	}
	SV = SU + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = SV
	if SV != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
Y:
	if hU == 0 {
		goto Z
	}
	SW = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < SW {
		goto Z
	}
	SX = SW + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = SX
	if SX != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
Z:
	if hT == 0 {
		goto aa
	}
	SY = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < SY {
		goto aa
	}
	SZ = SY + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = SZ
	if SZ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
aa:
	if hS == 0 {
		goto ab
	}
	S0 = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < S0 {
		goto ab
	}
	S1 = S0 + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = S1
	if S1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
ab:
	if hR == 0 {
		goto ac
	}
	S2 = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < S2 {
		goto ac
	}
	S3 = S2 + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = S3
	if S3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
ac:
	if hQ == 0 {
		goto ad
	}
	S4 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < S4 {
		goto ad
	}
	S5 = S4 + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = S5
	if S5 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
ad:
	if hP == 0 {
		goto ae
	}
	S6 = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < S6 {
		goto ae
	}
	S7 = S6 + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = S7
	if S7 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
ae:
	if hO == 0 {
		goto af
	}
	S8 = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < S8 {
		goto af
	}
	S9 = S8 + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = S9
	if S9 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
af:
	if hN == 0 {
		goto ag
	}
	Ta = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < Ta {
		goto ag
	}
	Tb = Ta + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = Tb
	if Tb != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
ag:
	if hM == 0 {
		goto ah
	}
	Tc = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < Tc {
		goto ah
	}
	Td = Tc + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = Td
	if Td != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
ah:
	if hh == 0 {
		goto ai
	}
	Te = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < Te {
		goto ai
	}
	Tf = Te + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = Tf
	if Tf != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
ai:
	if hL == 0 {
		goto aj
	}
	Tg = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < Tg {
		goto aj
	}
	Th = Tg + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = Th
	if Th != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
aj:
	if hK == 0 {
		goto ak
	}
	Ti = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < Ti {
		goto ak
	}
	Tj = Ti + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = Tj
	if Tj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
ak:
	if hJ == 0 {
		goto al
	}
	Tk = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < Tk {
		goto al
	}
	Tl = Tk + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = Tl
	if Tl != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
al:
	if hI == 0 {
		goto am
	}
	Tm = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < Tm {
		goto am
	}
	Tn = Tm + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = Tn
	if Tn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
am:
	if hH == 0 {
		goto an
	}
	To = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < To {
		goto an
	}
	Tp = To + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = Tp
	if Tp != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
an:
	if hG == 0 {
		goto ao
	}
	Tq = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < Tq {
		goto ao
	}
	Tr = Tq + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = Tr
	if Tr != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
ao:
	if hF == 0 {
		goto ap
	}
	Ts = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < Ts {
		goto ap
	}
	Tt = Ts + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = Tt
	if Tt != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
ap:
	if hE == 0 {
		goto aq
	}
	Tu = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < Tu {
		goto aq
	}
	Tv = Tu + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = Tv
	if Tv != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
aq:
	if hD == 0 {
		goto ar
	}
	Tw = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < Tw {
		goto ar
	}
	Tx = Tw + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = Tx
	if Tx != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
ar:
	if hC == 0 {
		goto as
	}
	Ty = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < Ty {
		goto as
	}
	Tz = Ty + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = Tz
	if Tz != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
as:
	if hB == 0 {
		goto at
	}
	TA = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < TA {
		goto at
	}
	TB = TA + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = TB
	if TB != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
at:
	if hA == 0 {
		goto au
	}
	TC = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < TC {
		goto au
	}
	TD = TC + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = TD
	if TD != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
au:
	if hz == 0 {
		goto av
	}
	TE = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < TE {
		goto av
	}
	TF = TE + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = TF
	if TF != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
av:
	if hy == 0 {
		goto aw
	}
	TG = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < TG {
		goto aw
	}
	TH = TG + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = TH
	if TH != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
aw:
	if hx == 0 {
		goto ax
	}
	TI = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < TI {
		goto ax
	}
	TJ = TI + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = TJ
	if TJ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
ax:
	if hw == 0 {
		goto ay
	}
	TK = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < TK {
		goto ay
	}
	TL = TK + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = TL
	if TL != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
ay:
	if hv == 0 {
		goto az
	}
	TM = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < TM {
		goto az
	}
	TN = TM + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = TN
	if TN != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
az:
	if hu == 0 {
		goto aA
	}
	TO = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < TO {
		goto aA
	}
	TP = TO + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = TP
	if TP != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
aA:
	if ht == 0 {
		goto aB
	}
	TQ = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < TQ {
		goto aB
	}
	TR = TQ + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = TR
	if TR != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
aB:
	if hs == 0 {
		goto aC
	}
	TS = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < TS {
		goto aC
	}
	TT = TS + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = TT
	if TT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
aC:
	if hr == 0 {
		goto aD
	}
	TU = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < TU {
		goto aD
	}
	TV = TU + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = TV
	if TV != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
aD:
	if hq == 0 {
		goto aE
	}
	TW = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < TW {
		goto aE
	}
	TX = TW + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = TX
	if TX != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
aE:
	if hp == 0 {
		goto aF
	}
	TY = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < TY {
		goto aF
	}
	TZ = TY + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = TZ
	if TZ != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
aF:
	if ho == 0 {
		goto aG
	}
	T1 = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < T1 {
		goto aG
	}
	T2 = T1 + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = T2
	if T2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
aG:
	if hg == 0 {
		goto aH
	}
	T3 = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < T3 {
		goto aH
	}
	T4 = T3 + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = T4
	if T4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
aH:
	if hn == 0 {
		goto aI
	}
	T5 = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < T5 {
		goto aI
	}
	T6 = T5 + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = T6
	if T6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
aI:
	if hm == 0 {
		goto aJ
	}
	T7 = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < T7 {
		goto aJ
	}
	T8 = T7 + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = T8
	if T8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
aJ:
	if hl == 0 {
		goto aK
	}
	T9 = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < T9 {
		goto aK
	}
	Ua = T9 + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = Ua
	if Ua != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
aK:
	if hk == 0 {
		goto aL
	}
	Ub = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < Ub {
		goto aL
	}
	Uc = Ub + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = Uc
	if Uc != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
aL:
	if hj == 0 {
		goto aM
	}
	Ud = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < Ud {
		goto aM
	}
	Ue = Ud + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = Ue
	if Ue != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
aM:
	if hf == 0 {
		goto aN
	}
	Uf = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < Uf {
		goto aN
	}
	Ug = Uf + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = Ug
	if Ug != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
aN:
	Uh = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < Uh {
		goto b2
	}
	Ui = Uh + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = Ui
	if Ui != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
b2:
	m.G0 = b + 208
	return ST
hr:
	vc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = vc
	vd = m.G1
	Un = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[2])))
	mc = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[3])))
	Uo = *(*int32)(unsafe.Add(a, uint32(mc)+12))
	fy = m.Env.X_PyDict_GetItem_KnownHash(m, Un, mc, Uo)
	a = m.M
	if fy == vc {
		goto ht
	}
	ve = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < ve {
		bE = fy
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(fy))) = ve + 1
	bE = fy
b3:
	bL = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bL
	if bL != 0 {
		goto hu
	}
	aq = 0
	h = l2
	i = aq
	j = aq
	k = e
	g = aq
	l = 127
	n = c
	o = aq
	p = aq
	q = aq
	r = aq
	s = aq
	t = aq
	u = aq
	v = aq
	w = aq
	x = aq
	y = aq
	z = aq
	A = aq
	B = aq
	C = aq
	D = aq
	E = aq
	F = aq
	G = aq
	H = aq
	I = aq
	J = aq
	K = aq
	L = aq
	N = aq
	O = aq
	P = aq
	Q = aq
	R = aq
	S = aq
	T = aq
	U = aq
	V = aq
	W = aq
	X = aq
	Y = aq
	Z = aq
	aa = bE
	goto a
b0:
	Um = *(*int32)(unsafe.Add(a, uint32(hV)+152))
	u5 = m.T0[Um].(func(*base.Module, int32, int32) int32)(m, hV, 0)
	a = m.M
	if u5 != 0 {
		e = u5
		goto hp
	}
	u6 = 0
	u7 = 123
	u8 = m.G5
	u9 = *(*int32)(unsafe.Add(a, uint32(u8)))
	if 1073741823 < u9 {
		l9 = u8
		ma = u6
		mb = u7
		goto b1
	}
	va = m.G5
	*(*int32)(unsafe.Add(a, uint32(va))) = u9 + 1
	l9 = va
	ma = u6
	mb = u7
	goto b1
ht:
	vf = m.Env.PyErr_Occurred(m)
	a = m.M
	if vf == 0 {
		goto b4
	}
	Up = m.G17
	Uq = *(*int32)(unsafe.Add(a, uint32(Up)))
	Ur = m.Env.PyErr_GivenExceptionMatches(m, vf, Uq)
	a = m.M
	if Ur != 0 {
		goto hv
	}
	vg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = vg
	vh = vg
hw:
	ap = 0
	h = l2
	i = ap
	j = ap
	k = e
	g = ap
	l = 126
	n = c
	o = vh
	p = ap
	q = ap
	r = ap
	s = ap
	t = ap
	u = ap
	v = ap
	w = ap
	x = ap
	y = ap
	z = ap
	A = ap
	B = ap
	C = ap
	D = ap
	E = ap
	F = ap
	G = ap
	H = ap
	I = ap
	J = ap
	K = ap
	L = ap
	N = ap
	O = ap
	P = ap
	Q = ap
	R = ap
	S = ap
	T = ap
	U = ap
	V = ap
	W = ap
	X = ap
	Y = ap
	Z = ap
	aa = ap
	goto a
b4:
	md = Fn362(m, mc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = md
	if md != 0 {
		bE = md
		goto b3
	}
	vh = 0
	goto hw
hv:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b4
hu:
	vi = 0
	b4 = m.Env.PyList_New(m, vi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = b4
	vj = 129
	if b4 == 0 {
		at = 0
		h = l2
		i = vi
		j = at
		k = e
		g = at
		l = vj
		n = c
		o = at
		p = at
		q = at
		r = at
		s = at
		t = at
		u = at
		v = at
		w = at
		x = at
		y = at
		z = at
		A = at
		B = at
		C = at
		D = at
		E = at
		F = at
		G = at
		H = at
		I = at
		J = at
		K = at
		L = at
		N = at
		O = at
		P = at
		Q = at
		R = at
		S = at
		T = at
		U = at
		V = at
		W = at
		X = at
		Y = at
		Z = bL
		aa = bE
		goto a
	}
	vk = 0
	b5 = m.Env.PyList_New(m, vk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b5
	if b5 == 0 {
		au = 0
		h = l2
		i = au
		j = au
		k = e
		g = au
		l = vj
		n = c
		o = au
		p = au
		q = au
		r = au
		s = au
		t = au
		u = au
		v = au
		w = au
		x = vk
		y = au
		z = au
		A = au
		B = au
		C = au
		D = au
		E = au
		F = au
		G = au
		H = au
		I = au
		J = au
		K = au
		L = au
		N = au
		O = au
		P = au
		Q = au
		R = au
		S = au
		T = au
		U = au
		V = au
		W = au
		X = au
		Y = au
		Z = bL
		aa = bE
		goto a
	}
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hW
	f = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = f
	if f == 0 {
		ax = 0
		h = l2
		i = ax
		j = ax
		k = e
		g = ax
		l = 130
		n = c
		o = hW
		p = ax
		q = ax
		r = ax
		s = ax
		t = ax
		u = ax
		v = ax
		w = ax
		x = ax
		y = ax
		z = ax
		A = ax
		B = ax
		C = ax
		D = ax
		E = ax
		F = ax
		G = ax
		H = ax
		I = ax
		J = ax
		K = ax
		L = ax
		N = ax
		O = ax
		P = ax
		Q = ax
		R = ax
		S = ax
		T = ax
		U = ax
		V = ax
		W = ax
		X = b5
		Y = b4
		Z = bL
		aa = bE
		goto a
	}
	ab = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ab
	if ab == 0 {
		ay = 0
		h = l2
		i = ay
		j = ay
		k = e
		g = ay
		l = 131
		n = c
		o = hW
		p = ay
		q = ay
		r = ay
		s = ay
		t = ay
		u = ay
		v = ay
		w = ay
		x = ay
		y = ay
		z = ay
		A = ay
		B = ay
		C = ay
		D = ay
		E = ay
		F = ay
		G = ay
		H = ay
		I = ay
		J = ay
		K = ay
		L = ay
		N = ay
		O = ay
		P = ay
		Q = ay
		R = ay
		S = ay
		T = ay
		U = ay
		V = ay
		W = f
		X = b5
		Y = b4
		Z = bL
		aa = bE
		goto a
	}
	Us = m.G1
	vl = *(*int32)(unsafe.Add(a, uint32(Us)+uint32(_consts[4])))
	Ut = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	vm = *(*int32)(unsafe.Add(a, uint32(Ut)+72))
	if vm == 0 {
		goto hx
	}
	Uu = m.T0[vm].(func(*base.Module, int32, int32) int32)(m, l4, vl)
	a = m.M
	cn = Uu
hy:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cn
	if cn != 0 {
		goto hz
	}
	So = 0
	Sp = hW
hA:
	cm = 0
	Sq = cm
	Sr = So
	Ss = Sp
	St = cm
	Su = cm
	Sv = cm
	Sw = cm
	Sx = cm
	Sy = cm
	Sz = cm
	SA = cm
	SB = cm
hB:
	aY = 0
	h = l2
	i = Sq
	j = aY
	k = e
	g = Sr
	l = 132
	n = c
	o = Ss
	p = St
	q = Su
	r = Sv
	s = Sw
	t = Sx
	u = Sy
	v = Sz
	w = SA
	x = SB
	y = aY
	z = aY
	A = aY
	B = aY
	C = aY
	D = aY
	E = aY
	F = aY
	G = aY
	H = aY
	I = aY
	J = aY
	K = aY
	L = aY
	N = aY
	O = aY
	P = aY
	Q = aY
	R = aY
	S = aY
	T = aY
	U = aY
	V = ab
	W = f
	X = b5
	Y = b4
	Z = bL
	aa = bE
	goto a
hx:
	Uv = m.Env.PyObject_GetAttr(m, l4, vl)
	a = m.M
	cn = Uv
	goto hy
hz:
	Uw = m.G1
	vn = *(*int32)(unsafe.Add(a, uint32(Uw)+uint32(_consts[5])))
	Ux = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	vo = *(*int32)(unsafe.Add(a, uint32(Ux)+64))
	if vo == 0 {
		goto hC
	}
	Uy = m.G1
	Uz = m.Env.Py_EnterRecursiveCall(m, Uy+10679)
	a = m.M
	if Uz != 0 {
		goto aO
	}
	vp = 0
	vq = m.T0[vo].(func(*base.Module, int32, int32, int32) int32)(m, cn, vn, vp)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if vq == vp {
		goto hD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = vq
hE:
	vt = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < vt {
		goto b5
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = vu
	if vu != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
b5:
	do = *(*int32)(unsafe.Add(a, uint32(b)+204))
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mf
	UE = *(*int32)(unsafe.Add(a, uint32(do)+4))
	UF = int32(*(*uint8)(unsafe.Add(a, uint32(UE)+87)))
	if UF&16 == mf {
		goto hF
	}
	vv = 0
	hX = m.Env.PySet_New(m, vv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hX
	vw = 133
	if hX == vv {
		Sn = vw
		goto b6
	}
	vx = 0
	UG = m.Env.PySet_Add(m, hX, do)
	a = m.M
	if vx <= UG {
		ag = hX
		goto b7
	}
	az = 0
	h = l2
	i = az
	j = az
	k = e
	g = az
	l = vw
	n = c
	o = az
	p = az
	q = az
	r = az
	s = az
	t = az
	u = az
	v = az
	w = az
	x = vx
	y = az
	z = az
	A = az
	B = az
	C = az
	D = az
	E = az
	F = az
	G = az
	H = az
	I = az
	J = az
	K = az
	L = az
	N = az
	O = az
	P = az
	Q = az
	R = az
	S = az
	T = az
	U = do
	V = ab
	W = f
	X = b5
	Y = b4
	Z = bL
	aa = bE
	goto a
hC:
	vr = 0
	vs = m.Env.PyObject_Call(m, cn, vn, vr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = vs
	if vs != 0 {
		goto hE
	}
	bX = 0
	Sq = bX
	Sr = bX
	Ss = bX
	St = bX
	Su = bX
	Sv = bX
	Sw = bX
	Sx = bX
	Sy = bX
	Sz = bX
	SA = bX
	SB = vr
	goto hB
aO:
	me = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = me
	So = me
	Sp = me
	goto hA
hD:
	UA = m.Env.PyErr_Occurred(m)
	a = m.M
	if UA != 0 {
		goto aO
	}
	UB = m.G1
	UC = m.G16
	UD = *(*int32)(unsafe.Add(a, uint32(UC)))
	m.Env.PyErr_SetString(m, UD, UB+42561)
	a = m.M
	goto aO
b6:
	aC = 0
	h = l2
	i = aC
	j = aC
	k = e
	g = aC
	l = Sn
	n = c
	o = mf
	p = aC
	q = aC
	r = aC
	s = aC
	t = aC
	u = aC
	v = aC
	w = aC
	x = aC
	y = aC
	z = aC
	A = aC
	B = aC
	C = aC
	D = aC
	E = aC
	F = aC
	G = aC
	H = aC
	I = aC
	J = aC
	K = aC
	L = aC
	N = aC
	O = aC
	P = aC
	Q = aC
	R = aC
	S = aC
	T = aC
	U = do
	V = ab
	W = f
	X = b5
	Y = b4
	Z = bL
	aa = bE
	goto a
b7:
	vy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vy
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ag
	vz = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < vz {
		goto b8
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = vA
	if vA != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
b8:
	ac = m.Env.PySet_New(m, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ac
	if ac != 0 {
		goto hG
	}
	aA = 0
	h = l2
	i = aA
	j = aA
	k = e
	g = aA
	l = 134
	n = c
	o = aA
	p = vy
	q = aA
	r = aA
	s = aA
	t = aA
	u = aA
	v = aA
	w = aA
	x = aA
	y = aA
	z = aA
	A = aA
	B = aA
	C = aA
	D = aA
	E = aA
	F = aA
	G = aA
	H = aA
	I = aA
	J = aA
	K = aA
	L = aA
	N = aA
	O = aA
	P = aA
	Q = aA
	R = aA
	S = aA
	T = aA
	U = ag
	V = ab
	W = f
	X = b5
	Y = b4
	Z = bL
	aa = bE
	goto a
hF:
	mg = m.Env.PySet_New(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mg
	if mg != 0 {
		ag = mg
		goto b7
	}
	Sn = 133
	goto b6
hG:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	UH = m.G5
	vB = *(*int32)(unsafe.Add(a, uint32(UH)))
	if 1073741823 < vB {
		goto hH
	}
	UI = m.G5
	*(*int32)(unsafe.Add(a, uint32(UI))) = vB + 1
hH:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = hY
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hY
	UJ = m.G1
	UK = *(*int32)(unsafe.Add(a, uint32(UJ)+uint32(_consts[6])))
	vC = Fn345(m, UK, b+132, -2147483647, hY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = vC
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if hZ == hY {
		dU = vC
		goto hI
	}
	vD = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < vD {
		goto b9
	}
	vE = vD + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = vE
	if vE != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
b9:
	UL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	dU = UL
hI:
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mh
	UM = m.G5
	vF = 137
	if dU == mh {
		u0 = UM
		goto aP
	}
	vG = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	UN = m.G12
	if vG == UN {
		goto hJ
	}
	UO = m.G29
	if vG != UO {
		goto hK
	}
hJ:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dU
	vH = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < vH {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = vH + 1
hL:
	vI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = vI
	mj = vI
hM:
	mk = *(*int32)(unsafe.Add(a, uint32(b)+204))
	vK = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < vK {
		goto ca
	}
	vL = vK + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = vL
	if vL != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
ca:
	aB = b + 132
	h0 = b + 128 | 4
	vM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = vM
	US = m.G5
	vN = vM
	an = US
	ah = b5
	ai = b4
	bz = bL
	bY = bE
hN:
	ad = vN
aQ:
	fz = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if mj != 0 {
		goto hO
	}
	UT = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	UU = m.G12
	vO = *(*int32)(unsafe.Add(a, uint32(fz)+8))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if UT != UU {
		goto hP
	}
	if vO <= h1 {
		goto u
	}
	UV = *(*int32)(unsafe.Add(a, uint32(fz)+12))
	ml = *(*int32)(unsafe.Add(a, uint32(UV+h1<<2)))
	vP = *(*int32)(unsafe.Add(a, uint32(ml)))
	if vP < 1073741824 {
		mn = ml
		vR = vP
		goto cb
	}
	h2 = ml
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = h2
	UW = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = UW + 1
	aw = h2
hQ:
	if ad == 0 {
		goto aR
	}
	PY = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < PY {
		goto aR
	}
	PZ = PY + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = PZ
	if PZ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aR:
	P0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = P0
	P1 = m.G1
	ak0 = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[2])))
	uf = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[7])))
	ak1 = *(*int32)(unsafe.Add(a, uint32(uf)+12))
	ha = m.Env.X_PyDict_GetItem_KnownHash(m, ak0, uf, ak1)
	a = m.M
	if ha == P0 {
		goto hR
	}
	P2 = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < P2 {
		goto hS
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = P2 + 1
hS:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ha
	eI = ha
hT:
	ak5 = m.G23
	if eI == ak5 {
		goto cd
	}
	ak6 = m.G24
	if eI == ak6 {
		goto cd
	}
	ak7 = m.G5
	if eI != ak7 {
		goto hU
	}
cd:
	ak8 = m.G23
	lD = eI
	P6 = base.B2i32(eI != ak8)
hV:
	P7 = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < P7 {
		goto ce
	}
	P8 = P7 + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = P8
	if P8 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if P6 != 0 {
		ad = aw
		goto aQ
	}
	P9 = m.G1
	ala = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[2])))
	uh = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[8])))
	alb = *(*int32)(unsafe.Add(a, uint32(uh)+12))
	hb = m.Env.X_PyDict_GetItem_KnownHash(m, ala, uh, alb)
	a = m.M
	if hb == 0 {
		goto hW
	}
	Qa = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < Qa {
		goto hX
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = Qa + 1
hX:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hb
	Qc = hb
hY:
	Qd = m.Env.PyObject_IsSubclass(m, aw, Qc)
	a = m.M
	if Qd == -1 {
		goto cf
	}
	uj = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Qe = *(*int32)(unsafe.Add(a, uint32(uj)))
	if 1073741823 < Qe {
		goto cg
	}
	Qf = Qe + -1
	*(*int32)(unsafe.Add(a, uint32(uj))) = Qf
	if Qf != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, uj)
	a = m.M
cg:
	Qg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Qg
	if Qd == Qg {
		ad = aw
		goto aQ
	}
	Qh = m.G1
	alf = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[2])))
	uk = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[8])))
	alg = *(*int32)(unsafe.Add(a, uint32(uk)+12))
	hc = m.Env.X_PyDict_GetItem_KnownHash(m, alf, uk, alg)
	a = m.M
	if hc == 0 {
		goto hZ
	}
	Qi = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < Qi {
		goto h0
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = Qi + 1
h0:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = hc
	Qk = hc
h1:
	lE = 0
	Ql = Fn507(m, aw, Qk)
	a = m.M
	if lE <= Ql {
		goto h2
	}
	eN = 138
	eO = lE
j:
	uX = 0
	R7 = uX
	R8 = eN
	R9 = uX
	Sa = uX
	Sb = eO
h3:
	fw = 0
	Sc = fw
	Sd = R7
	Se = R8
	Sf = R9
	Sg = Sa
	Sh = Sb
	Si = fw
	Sj = fw
	Sk = fw
	Sl = fw
	Sm = fw
h4:
	a0 = 0
	cR = Sc
	cS = aw
	cT = Sd
	cU = Se
	cV = Sf
	cW = Sg
	cX = Sh
	cY = Si
	cZ = Sj
	c0 = Sk
	c1 = Sl
	c2 = Sm
	c3 = a0
	c4 = a0
	c5 = a0
	c6 = a0
	c7 = a0
	c8 = a0
	c9 = a0
	da = a0
	db = a0
	dc = a0
	dd = a0
	de = a0
	df = a0
	dg = a0
	dh = a0
	di = a0
	dj = a0
	dk = a0
	dl = a0
	dm = a0
	dn = a0
f:
	h = l2
	i = cR
	j = cS
	k = e
	g = cT
	l = cU
	n = c
	o = cV
	p = cW
	q = cX
	r = cY
	s = cZ
	t = c0
	u = c1
	v = c2
	w = c3
	x = c4
	y = c5
	z = c6
	A = c7
	B = c8
	C = c9
	D = da
	E = db
	F = dc
	G = dd
	H = de
	I = df
	J = dg
	K = dh
	L = di
	N = dj
	O = dk
	P = dl
	Q = dm
	R = dn
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = bz
	aa = bY
	goto a
aP:
	aE = 0
	h = l2
	i = mh
	j = aE
	k = e
	g = aE
	l = vF
	n = c
	o = aE
	p = aE
	q = aE
	r = aE
	s = aE
	t = aE
	u = aE
	v = aE
	w = aE
	x = aE
	y = aE
	z = aE
	A = aE
	B = aE
	C = aE
	D = aE
	E = aE
	F = aE
	G = aE
	H = aE
	I = aE
	J = aE
	K = aE
	L = aE
	N = aE
	O = aE
	P = aE
	Q = aE
	R = aE
	S = u0
	T = ac
	U = ag
	V = ab
	W = f
	X = b5
	Y = b4
	Z = bL
	aa = bE
	goto a
hK:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = -1
	mi = m.Env.PyObject_GetIter(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mi
	UP = m.G5
	if mi == 0 {
		u0 = UP
		goto aP
	}
	UQ = *(*int32)(unsafe.Add(a, uint32(mi)+4))
	vJ = *(*int32)(unsafe.Add(a, uint32(UQ)+112))
	UR = m.G5
	if vJ == 0 {
		u0 = UR
		goto aP
	}
	mj = vJ
	goto hM
aS:
	uZ = 0
	R7 = uZ
	R8 = 138
	R9 = uZ
	Sa = uY
	Sb = uZ
	goto h3
aT:
	R6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = R6
	uY = R6
	goto aS
ch:
	uY = 0
	goto aS
cf:
	cQ = 0
	Sc = cQ
	Sd = cQ
	Se = 138
	Sf = cQ
	Sg = cQ
	Sh = cQ
	Si = cQ
	Sj = cQ
	Sk = cQ
	Sl = cQ
	Sm = 0
	goto h4
aU:
	eN = 139
	eO = uW
	goto j
ci:
	eN = 140
	eO = R5
	goto j
cj:
	aK = 0
	h = l2
	i = aK
	j = aw
	k = e
	g = aK
	l = 141
	n = c
	o = aK
	p = aK
	q = R4
	r = aK
	s = aK
	t = aK
	u = aK
	v = aK
	w = aK
	x = aK
	y = aK
	z = aK
	A = aK
	B = aK
	C = aK
	D = aK
	E = aK
	F = aK
	G = aK
	H = aK
	I = aK
	J = aK
	K = aK
	L = aK
	N = aK
	O = aK
	P = aK
	Q = aK
	R = aK
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = bz
	aa = dR
	goto a
ck:
	aJ = 0
	h = l2
	i = aJ
	j = aw
	k = e
	g = aJ
	l = 142
	n = c
	o = aJ
	p = aJ
	q = eM
	r = aJ
	s = aJ
	t = aJ
	u = aJ
	v = aJ
	w = aJ
	x = aJ
	y = aJ
	z = aJ
	A = aJ
	B = aJ
	C = aJ
	D = aJ
	E = aJ
	F = aJ
	G = aJ
	H = aJ
	I = aJ
	J = aJ
	K = aJ
	L = aJ
	N = aJ
	O = aJ
	P = aJ
	Q = aJ
	R = aJ
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = fv
	aa = dR
	goto a
cl:
	aI = 0
	h = l2
	i = aI
	j = aw
	k = e
	g = aI
	l = 143
	n = c
	o = aI
	p = aI
	q = eM
	r = aI
	s = aI
	t = aI
	u = aI
	v = aI
	w = aI
	x = aI
	y = aI
	z = aI
	A = aI
	B = aI
	C = aI
	D = aI
	E = aI
	F = aI
	G = aI
	H = aI
	I = aI
	J = aI
	K = aI
	L = aI
	N = aI
	O = aI
	P = aI
	Q = aI
	R = aI
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = lQ
	Z = fv
	aa = dR
	goto a
cm:
	aH = 0
	h = l2
	i = aH
	j = aw
	k = e
	g = aH
	l = R3
	n = c
	o = aH
	p = aH
	q = eM
	r = aH
	s = aH
	t = aH
	u = aH
	v = aH
	w = aH
	x = aH
	y = aH
	z = aH
	A = aH
	B = aH
	C = aH
	D = aH
	E = aH
	F = aH
	G = aH
	H = aH
	I = aH
	J = aH
	K = aH
	L = aH
	N = aH
	O = aH
	P = aH
	Q = aH
	R = aH
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = uR
	Y = lQ
	Z = fv
	aa = dR
	goto a
cn:
	R3 = 144
	goto cm
h5:
	R3 = 145
	goto cm
h6:
	Qp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Qp
	Qq = m.G1
	alk = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[2])))
	un = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[9])))
	all = *(*int32)(unsafe.Add(a, uint32(un)+12))
	lF = m.Env.X_PyDict_GetItem_KnownHash(m, alk, un, all)
	a = m.M
	if lF == Qp {
		goto h7
	}
	Qr = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < Qr {
		goto h8
	}
	*(*int32)(unsafe.Add(a, uint32(lF))) = Qr + 1
h8:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lF
h9:
	alp = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(alp)+uint32(_consts[10])))
	alq = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Qw = *(*int32)(unsafe.Add(a, uint32(alq)+72))
	if Qw == 0 {
		goto ia
	}
	alr = m.T0[Qw].(func(*base.Module, int32, int32) int32)(m, aw, Qv)
	a = m.M
	eJ = alr
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eJ
	if eJ == 0 {
		uW = lE
		goto aU
	}
	uo = *(*int32)(unsafe.Add(a, uint32(b)+188))
	alt = *(*int32)(unsafe.Add(a, uint32(uo)+4))
	alu = m.G28
	if alt != alu {
		lG = -2147483647
		lH = aB
		goto aV
	}
	up = *(*int32)(unsafe.Add(a, uint32(uo)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = up
	uq = *(*int32)(unsafe.Add(a, uint32(uo)+8))
	Qx = *(*int32)(unsafe.Add(a, uint32(up)))
	if 1073741823 < Qx {
		goto ic
	}
	*(*int32)(unsafe.Add(a, uint32(up))) = Qx + 1
ic:
	Qy = *(*int32)(unsafe.Add(a, uint32(uq)))
	if 1073741823 < Qy {
		goto id
	}
	*(*int32)(unsafe.Add(a, uint32(uq))) = Qy + 1
id:
	ur = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = uq
	us = 2
	ut = b + 128
	Qz = *(*int32)(unsafe.Add(a, uint32(ur)))
	if 1073741823 < Qz {
		lG = us
		lH = ut
		goto aV
	}
	QA = Qz + -1
	*(*int32)(unsafe.Add(a, uint32(ur))) = QA
	if QA != 0 {
		lG = us
		lH = ut
		goto aV
	}
	m.Env.X_Py_Dealloc(m, ur)
	a = m.M
	lG = us
	lH = ut
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = eJ
	alv = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = alv
	alw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	QB = 0
	alx = Fn345(m, alw, lH, lG, QB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = alx
	lI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if lI == QB {
		goto aW
	}
	QC = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < QC {
		goto aW
	}
	QD = QC + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = QD
	if QD != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	QE = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < QE {
		goto co
	}
	QF = QE + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = QF
	if QF != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
co:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	uu = *(*int32)(unsafe.Add(a, uint32(b)+188))
	QG = *(*int32)(unsafe.Add(a, uint32(uu)))
	if 1073741823 < QG {
		goto cp
	}
	QH = QG + -1
	*(*int32)(unsafe.Add(a, uint32(uu))) = QH
	if QH != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, uu)
	a = m.M
cp:
	fs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fs
	QI = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if QI == fs {
		uW = fs
		goto aU
	}
	aly = m.G1
	QJ = Fn517(m, aly+861068, c, QI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = QJ
	if QJ == 0 {
		uW = fs
		goto aU
	}
	uv = *(*int32)(unsafe.Add(a, uint32(b)+204))
	QK = *(*int32)(unsafe.Add(a, uint32(uv)))
	if 1073741823 < QK {
		goto cq
	}
	QL = QK + -1
	*(*int32)(unsafe.Add(a, uint32(uv))) = QL
	if QL != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, uv)
	a = m.M
cq:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	uw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	QM = *(*int32)(unsafe.Add(a, uint32(uw)))
	if 1073741823 < QM {
		goto cr
	}
	QN = QM + -1
	*(*int32)(unsafe.Add(a, uint32(uw))) = QN
	if QN != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, uw)
	a = m.M
cr:
	ux = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ux
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ux
	QO = m.G1
	alz = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[2])))
	uy = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[11])))
	alA = *(*int32)(unsafe.Add(a, uint32(uy)+12))
	hd = m.Env.X_PyDict_GetItem_KnownHash(m, alz, uy, alA)
	a = m.M
	if hd == ux {
		goto ie
	}
	QP = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < QP {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(hd))) = QP + 1
ig:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = hd
	eK = hd
ih:
	alE = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(alE)+uint32(_consts[12])))
	alF = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	QT = *(*int32)(unsafe.Add(a, uint32(alF)+72))
	if QT == 0 {
		goto ii
	}
	alG = m.T0[QT].(func(*base.Module, int32, int32) int32)(m, aw, QS)
	a = m.M
	uA = alG
ij:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = uA
	if uA == 0 {
		R5 = fs
		goto ci
	}
	alI = *(*int32)(unsafe.Add(a, uint32(eK)+4))
	alJ = m.G28
	if alI == alJ {
		goto ik
	}
	alK = *(*int32)(unsafe.Add(a, uint32(b)+184))
	eL = alK
	lJ = -2147483646
	lK = aB
aX:
	alL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = alL
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	alM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = alM
	QY = 0
	alN = Fn345(m, eL, lK, lJ, QY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = alN
	lL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if lL == QY {
		goto aY
	}
	QZ = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < QZ {
		goto aY
	}
	Q0 = QZ + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = Q0
	if Q0 != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	uE = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Q1 = *(*int32)(unsafe.Add(a, uint32(uE)))
	if 1073741823 < Q1 {
		goto cs
	}
	Q2 = Q1 + -1
	*(*int32)(unsafe.Add(a, uint32(uE))) = Q2
	if Q2 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, uE)
	a = m.M
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	Q3 = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < Q3 {
		goto ct
	}
	Q4 = Q3 + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = Q4
	if Q4 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
ct:
	he = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = he
	dR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if dR == he {
		R5 = he
		goto ci
	}
	Q5 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Q5 {
		goto cu
	}
	Q6 = Q5 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Q6
	if Q6 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
cu:
	uF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = uF
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = uF
	Q7 = m.G1
	alO = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[2])))
	uG = *(*int32)(unsafe.Add(a, uint32(Q7)+uint32(_consts[13])))
	alP = *(*int32)(unsafe.Add(a, uint32(uG)+12))
	lM = m.Env.X_PyDict_GetItem_KnownHash(m, alO, uG, alP)
	a = m.M
	if lM == uF {
		goto il
	}
	Q8 = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < Q8 {
		goto im
	}
	*(*int32)(unsafe.Add(a, uint32(lM))) = Q8 + 1
im:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lM
in:
	alT = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(alT)+uint32(_consts[14])))
	alU = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Re = *(*int32)(unsafe.Add(a, uint32(alU)+72))
	if Re == 0 {
		goto io
	}
	alV = m.T0[Re].(func(*base.Module, int32, int32) int32)(m, aw, Rd)
	a = m.M
	uH = alV
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = uH
	if uH == 0 {
		R4 = he
		goto cj
	}
	uI = *(*int32)(unsafe.Add(a, uint32(b)+192))
	alX = *(*int32)(unsafe.Add(a, uint32(uI)+4))
	alY = m.G28
	if alX == alY {
		goto iq
	}
	alZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	dS = alZ
	lN = -2147483646
	lO = aB
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
	al0 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = al0
	al1 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Rj = 0
	al2 = Fn345(m, al1, lO, lN, Rj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = al2
	if dS == Rj {
		goto a0
	}
	Rk = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < Rk {
		goto a0
	}
	Rl = Rk + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = Rl
	if Rl != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	uN = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Rm = *(*int32)(unsafe.Add(a, uint32(uN)))
	if 1073741823 < Rm {
		goto cv
	}
	Rn = Rm + -1
	*(*int32)(unsafe.Add(a, uint32(uN))) = Rn
	if Rn != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, uN)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	uO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Ro = *(*int32)(unsafe.Add(a, uint32(uO)))
	if 1073741823 < Ro {
		goto cw
	}
	Rp = Ro + -1
	*(*int32)(unsafe.Add(a, uint32(uO))) = Rp
	if Rp != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, uO)
	a = m.M
cw:
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eM
	fv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if fv == eM {
		R4 = eM
		goto cj
	}
	Rq = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < Rq {
		goto cx
	}
	Rr = Rq + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = Rr
	if Rr != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cx:
	Rs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Rs
	al3 = m.G1
	Rt = *(*int32)(unsafe.Add(a, uint32(al3)+uint32(_consts[15])))
	al4 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Ru = *(*int32)(unsafe.Add(a, uint32(al4)+72))
	if Ru == Rs {
		goto ir
	}
	al5 = m.T0[Ru].(func(*base.Module, int32, int32) int32)(m, aw, Rt)
	a = m.M
	lP = al5
is:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lP
	if lP == 0 {
		goto ck
	}
	Rv = Fn510(m, ai, lP, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Rv
	if Rv == 0 {
		goto ck
	}
	uP = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Rw = *(*int32)(unsafe.Add(a, uint32(uP)))
	if 1073741823 < Rw {
		goto cy
	}
	Rx = Rw + -1
	*(*int32)(unsafe.Add(a, uint32(uP))) = Rx
	if Rx != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, uP)
	a = m.M
cy:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Ry = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Ry {
		goto cz
	}
	Rz = Ry + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Rz
	if Rz != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
cz:
	RA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = RA
	al7 = m.G1
	RB = *(*int32)(unsafe.Add(a, uint32(al7)+uint32(_consts[16])))
	al8 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	RC = *(*int32)(unsafe.Add(a, uint32(al8)+72))
	if RC == RA {
		goto it
	}
	al9 = m.T0[RC].(func(*base.Module, int32, int32) int32)(m, aw, RB)
	a = m.M
	lR = al9
iu:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lR
	if lR == 0 {
		goto cl
	}
	RD = Fn510(m, ah, lR, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = RD
	if RD == 0 {
		goto cl
	}
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	RE = *(*int32)(unsafe.Add(a, uint32(uQ)))
	if 1073741823 < RE {
		goto cA
	}
	RF = RE + -1
	*(*int32)(unsafe.Add(a, uint32(uQ))) = RF
	if RF != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, uQ)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	uR = *(*int32)(unsafe.Add(a, uint32(b)+188))
	RG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < RG {
		goto cB
	}
	RH = RG + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = RH
	if RH != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
cB:
	RI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = RI
	amb = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[17])))
	amc = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	RK = *(*int32)(unsafe.Add(a, uint32(amc)+72))
	if RK == RI {
		goto iv
	}
	amd = m.T0[RK].(func(*base.Module, int32, int32) int32)(m, aw, RJ)
	a = m.M
	lS = amd
iw:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lS
	if lS == 0 {
		goto cn
	}
	amf = m.G1
	RL = Fn517(m, amf+861068, ab, lS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = RL
	if RL == 0 {
		goto cn
	}
	uS = *(*int32)(unsafe.Add(a, uint32(b)+188))
	RM = *(*int32)(unsafe.Add(a, uint32(uS)))
	if 1073741823 < RM {
		goto cC
	}
	RN = RM + -1
	*(*int32)(unsafe.Add(a, uint32(uS))) = RN
	if RN != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, uS)
	a = m.M
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	uT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	RO = *(*int32)(unsafe.Add(a, uint32(uT)))
	if 1073741823 < RO {
		goto cD
	}
	RP = RO + -1
	*(*int32)(unsafe.Add(a, uint32(uT))) = RP
	if RP != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, uT)
	a = m.M
cD:
	RQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = RQ
	amg = m.G1
	RR = *(*int32)(unsafe.Add(a, uint32(amg)+uint32(_consts[18])))
	amh = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	RS = *(*int32)(unsafe.Add(a, uint32(amh)+72))
	if RS == RQ {
		goto ix
	}
	ami = m.T0[RS].(func(*base.Module, int32, int32) int32)(m, aw, RR)
	a = m.M
	lT = ami
iy:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lT
	if lT == 0 {
		goto cE
	}
	amk = m.G1
	RT = Fn517(m, amk+861088, ac, lT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = RT
	if RT == 0 {
		goto cE
	}
	uU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	RU = *(*int32)(unsafe.Add(a, uint32(uU)))
	if 1073741823 < RU {
		goto cF
	}
	RV = RU + -1
	*(*int32)(unsafe.Add(a, uint32(uU))) = RV
	if RV != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, uU)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	uV = *(*int32)(unsafe.Add(a, uint32(b)+188))
	RW = *(*int32)(unsafe.Add(a, uint32(uV)))
	if 1073741823 < RW {
		goto cG
	}
	RX = RW + -1
	*(*int32)(unsafe.Add(a, uint32(uV))) = RX
	if RX != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, uV)
	a = m.M
cG:
	RY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = RY
	aml = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(aml)+uint32(_consts[19])))
	amm = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	R0 = *(*int32)(unsafe.Add(a, uint32(amm)+72))
	if R0 == RY {
		goto iz
	}
	amn = m.T0[R0].(func(*base.Module, int32, int32) int32)(m, aw, RZ)
	a = m.M
	lU = amn
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = lU
	if lU != 0 {
		goto iB
	}
	aG = 0
	h = l2
	i = aG
	j = aw
	k = e
	g = aG
	l = 146
	n = c
	o = aG
	p = aG
	q = eM
	r = aG
	s = aG
	t = aG
	u = aG
	v = aG
	w = aG
	x = aG
	y = aG
	z = aG
	A = aG
	B = aG
	C = aG
	D = aG
	E = aG
	F = aG
	G = aG
	H = aG
	I = aG
	J = aG
	K = aG
	L = aG
	N = aG
	O = aG
	P = aG
	Q = aG
	R = aG
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = uR
	Y = lQ
	Z = fv
	aa = dR
	goto a
cH:
	aQ = 0
	cR = aQ
	cS = ad
	cT = PT
	cU = PU
	cV = PV
	cW = PW
	cX = PX
	cY = aQ
	cZ = aQ
	c0 = aQ
	c1 = aQ
	c2 = aQ
	c3 = aQ
	c4 = aQ
	c5 = aQ
	c6 = aQ
	c7 = aQ
	c8 = aQ
	c9 = aQ
	da = aQ
	db = aQ
	dc = aQ
	dd = aQ
	de = aQ
	df = aQ
	dg = aQ
	dh = aQ
	di = aQ
	dj = aQ
	dk = aQ
	dl = aQ
	dm = aQ
	dn = aQ
	goto f
u:
	mp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	vT = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < vT {
		goto cI
	}
	vU = vT + -1
	*(*int32)(unsafe.Add(a, uint32(mp))) = vU
	if vU != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, mp)
	a = m.M
cI:
	vV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vV
	U0 = m.G1
	U1 = *(*int32)(unsafe.Add(a, uint32(U0)+uint32(_consts[20])))
	U2 = m.Env.PyDict_Pop(m, l5, U1, b+128)
	a = m.M
	if U2 != 0 {
		goto iC
	}
	U3 = m.G23
	vW = *(*int32)(unsafe.Add(a, uint32(U3)))
	if 1073741823 < vW {
		goto iD
	}
	U4 = m.G23
	*(*int32)(unsafe.Add(a, uint32(U4))) = vW + 1
iD:
	U5 = m.G23
	af = U5
iE:
	eP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eP
	vX = m.Env.PySet_New(m, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = vX
	if vX != 0 {
		goto iF
	}
	g8 = 149
	g9 = eP
v:
	aO = 0
	cR = aO
	cS = ad
	cT = aO
	cU = g8
	cV = aO
	cW = aO
	cX = aO
	cY = g9
	cZ = aO
	c0 = aO
	c1 = aO
	c2 = aO
	c3 = aO
	c4 = aO
	c5 = aO
	c6 = aO
	c7 = aO
	c8 = aO
	c9 = aO
	da = aO
	db = aO
	dc = aO
	dd = aO
	de = aO
	df = aO
	dg = aO
	dh = aO
	di = aO
	dj = aO
	dk = aO
	dl = aO
	dm = aO
	dn = af
	goto f
hO:
	mo = m.T0[mj].(func(*base.Module, int32) int32)(m, fz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = mo
	if mo != 0 {
		aw = mo
		goto hQ
	}
	vS = m.Env.PyErr_Occurred(m)
	a = m.M
	if vS == 0 {
		goto u
	}
	UX = m.G30
	UY = *(*int32)(unsafe.Add(a, uint32(UX)))
	UZ = Fn383(m, vS, UY)
	a = m.M
	if UZ != 0 {
		goto iG
	}
	h3 = 0
	PT = h3
	PU = vF
	PV = h3
	PW = h3
	PX = h3
	goto cH
cb:
	*(*int32)(unsafe.Add(a, uint32(mn))) = vR + 1
	h2 = mn
	goto cc
hP:
	if vO <= h1 {
		goto u
	}
	mm = *(*int32)(unsafe.Add(a, uint32(fz+h1<<2+16)))
	vQ = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < vQ {
		h2 = mm
		goto cc
	}
	mn = mm
	vR = vQ
	goto cb
iG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
iC:
	mq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mq
	if mq != 0 {
		af = mq
		goto iE
	}
	mr = 0
	PT = mr
	PU = 148
	PV = mr
	PW = mr
	PX = vV
	goto cH
iF:
	dV = m.Env.PyObject_Dir(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dV
	ms = 151
	if dV == 0 {
		g8 = ms
		g9 = eP
		goto v
	}
	vY = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	U6 = m.G12
	if vY == U6 {
		goto iH
	}
	U7 = m.G29
	if vY != U7 {
		goto iI
	}
iH:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dV
	vZ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < vZ {
		goto iJ
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = vZ + 1
iJ:
	v0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = v0
	mu = v0
iK:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	v2 = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < v2 {
		goto cJ
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(mv))) = v3
	if v3 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, mv)
	a = m.M
cJ:
	v4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = v4
	bM = v4
cK:
	fA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if mu != 0 {
		goto iL
	}
	U9 = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	Va = m.G12
	v5 = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if U9 != Va {
		goto iM
	}
	if v5 <= h4 {
		goto w
	}
	Vb = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	mw = *(*int32)(unsafe.Add(a, uint32(Vb+h4<<2)))
	v6 = *(*int32)(unsafe.Add(a, uint32(mw)))
	if v6 < 1073741824 {
		my = mw
		v8 = v6
		goto cL
	}
	h5 = mw
cM:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h5
	Vc = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Vc + 1
	br = h5
iN:
	if bM == 0 {
		goto a1
	}
	Pp = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Pp {
		goto a1
	}
	Pq = Pp + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = Pq
	if Pq != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	Pr = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < Pr {
		Ps = br
		goto iO
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = Pr + 1
	akG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Ps = akG
iO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ps
	Pt = m.G1
	akH = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = akH
	akI = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[22])))
	Pu = 0
	Pv = m.Env.PyObject_VectorcallMethod(m, akI, b+128, int32(-2147483646), Pu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Pv
	ly = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ly == Pu {
		dO = Pv
		goto iP
	}
	Pw = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < Pw {
		goto cN
	}
	Px = Pw + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = Px
	if Px != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
cN:
	akJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dO = akJ
iP:
	Py = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Py
	lz = 152
	if dO == Py {
		dQ = br
		eH = lz
		goto o
	}
	akK = m.G23
	if dO == akK {
		goto cO
	}
	akL = m.G24
	if dO == akL {
		goto cO
	}
	akM = m.G5
	if dO != akM {
		goto iQ
	}
cO:
	akN = m.G23
	lA = dO
	PA = base.B2i32(dO != akN)
iR:
	PB = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < PB {
		goto cP
	}
	PC = PB + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = PC
	if PC != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
cP:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if PA != 0 {
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = br
	PD = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < PD {
		PE = br
		goto iT
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = PD + 1
	akP = *(*int32)(unsafe.Add(a, uint32(b)+204))
	PE = akP
iT:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = PE
	PF = m.G1
	akQ = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = akQ
	akR = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[23])))
	PG = 0
	PH = m.Env.PyObject_VectorcallMethod(m, akR, b+128, int32(-2147483646), PG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = PH
	lB = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if lB == PG {
		dP = PH
		goto iU
	}
	PI = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < PI {
		goto cQ
	}
	PJ = PI + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = PJ
	if PJ != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
cQ:
	akS = *(*int32)(unsafe.Add(a, uint32(b)+188))
	dP = akS
iU:
	PK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = PK
	if dP == PK {
		dQ = br
		eH = lz
		goto o
	}
	akT = m.G23
	if dP == akT {
		goto cR
	}
	akU = m.G24
	if dP == akU {
		goto cR
	}
	akV = m.G5
	if dP != akV {
		goto iV
	}
cR:
	akW = m.G23
	lC = dP
	PM = base.B2i32(dP != akW)
iW:
	PN = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < PN {
		goto cS
	}
	PO = PN + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = PO
	if PO != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
cS:
	PP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = PP
	if PM == PP {
		bM = br
		goto cK
	}
iS:
	akY = *(*int32)(unsafe.Add(a, uint32(b)+200))
	akZ = m.Env.PySet_Add(m, akY, br)
	a = m.M
	if akZ == 0 {
		bM = br
		goto cK
	}
	dQ = br
	eH = 150
o:
	PQ = 0
	PR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < PR {
		goto cT
	}
	PS = PR + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = PS
	if PS != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
	g8 = eH
	g9 = PQ
	goto v
iI:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = -1
	mt = m.Env.PyObject_GetIter(m, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mt
	if mt == 0 {
		g8 = ms
		g9 = eP
		goto v
	}
	U8 = *(*int32)(unsafe.Add(a, uint32(mt)+4))
	v1 = *(*int32)(unsafe.Add(a, uint32(U8)+112))
	if v1 != 0 {
		mu = v1
		goto iK
	}
	aL = 0
	cR = aL
	cS = ad
	cT = aL
	cU = ms
	cV = aL
	cW = aL
	cX = aL
	cY = eP
	cZ = aL
	c0 = aL
	c1 = aL
	c2 = aL
	c3 = aL
	c4 = aL
	c5 = aL
	c6 = aL
	c7 = aL
	c8 = aL
	c9 = aL
	da = aL
	db = aL
	dc = aL
	dd = aL
	de = aL
	df = aL
	dg = aL
	dh = aL
	di = aL
	dj = aL
	dk = aL
	dl = aL
	dm = aL
	dn = af
	goto f
e:
	Fn325(m, cP)
	a = m.M
	aM = 0
	cR = aM
	cS = ad
	cT = aM
	cU = 154
	cV = aM
	cW = aM
	cX = aM
	cY = aM
	cZ = aM
	c0 = aM
	c1 = aM
	c2 = aM
	c3 = aM
	c4 = aM
	c5 = aM
	c6 = aM
	c7 = aM
	c8 = aM
	c9 = aM
	da = aM
	db = aM
	dc = aM
	dd = aM
	de = aM
	df = aM
	dg = aM
	dh = aM
	di = aM
	dj = aM
	dk = aM
	dl = aM
	dm = al
	dn = af
	goto f
iX:
	g8 = wg
	g9 = 0
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dp
	if dp == 0 {
		cP = fB
		goto e
	}
	wn = m.Env.PyNumber_And(m, dp, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = wn
	if wn == 0 {
		cP = fB
		goto e
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wo = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < wo {
		goto cU
	}
	wp = wo + -1
	*(*int32)(unsafe.Add(a, uint32(mD))) = wp
	if wp != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	fD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	wq = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	Vy = m.G12
	if wq == Vy {
		goto iY
	}
	Vz = m.G29
	if wq != Vz {
		goto iZ
	}
iY:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fD
	wr = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < wr {
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = wr + 1
i0:
	ws = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ws
	mG = ws
i1:
	mH = *(*int32)(unsafe.Add(a, uint32(b)+188))
	wu = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < wu {
		goto cV
	}
	wv = wu + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = wv
	if wv != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
cV:
	bN = 0
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	fE = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if mG != 0 {
		goto i2
	}
	VB = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	VC = m.G12
	ww = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if VB != VC {
		goto i3
	}
	if ww <= h6 {
		goto x
	}
	VD = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	mI = *(*int32)(unsafe.Add(a, uint32(VD+h6<<2)))
	wx = *(*int32)(unsafe.Add(a, uint32(mI)))
	if wx < 1073741824 {
		mK = mI
		wz = wx
		goto cW
	}
	h7 = mI
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h7
	VE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = VE + 1
	cl = h7
i4:
	if bN == 0 {
		goto a3
	}
	Pl = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Pl {
		goto a3
	}
	Pm = Pl + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = Pm
	if Pm != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	akB = m.Env.PyDict_Pop(m, l5, cl, b+128)
	a = m.M
	if akB != 0 {
		goto i5
	}
	akC = m.G31
	akD = *(*int32)(unsafe.Add(a, uint32(akC)))
	m.Env.PyErr_SetObject(m, akD, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	cP = cl
	goto e
a4:
	Vr = m.G0
	fC = Vr - 16
	m.G0 = fC
	Vs = m.G1
	wi = *(*int32)(unsafe.Add(a, uint32(Vs)+uint32(_consts[24])))
	if wi != 0 {
		wk = wi
		goto i6
	}
	wj = 0
	Vt = m.G1
	Vu = Fn522(m, Vt+861008)
	a = m.M
	if Vu < wj {
		wm = wj
		goto i7
	}
	Vv = m.G1
	Vw = *(*int32)(unsafe.Add(a, uint32(Vv)+uint32(_consts[24])))
	wk = Vw
i6:
	*(*int32)(unsafe.Add(a, uint32(fC)+12)) = l5
	wl = 0
	*(*int32)(unsafe.Add(a, uint32(fC)+8)) = wl
	Vx = Fn345(m, wk, fC+12, -2147483647, wl)
	a = m.M
	wm = Vx
i7:
	m.G0 = fC + 16
	dp = wm
	goto k
i8:
	Vo = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[25])))
	Vq = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, l5, Vp)
	a = m.M
	dp = Vq
	goto k
i9:
	Vl = m.G1
	Vm = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[25])))
	Vn = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, l5, Vm, 0)
	a = m.M
	dp = Vn
	goto k
ja:
	mC = 0
	Vk = m.T0[eQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l5, mC, mC, mC)
	a = m.M
	dp = Vk
	goto k
jb:
	wh = 0
	Vj = m.T0[eQ].(func(*base.Module, int32, int32, int32) int32)(m, l5, wh, wh)
	a = m.M
	dp = Vj
	goto k
jc:
	Vi = m.T0[eQ].(func(*base.Module, int32, int32) int32)(m, l5, 0)
	a = m.M
	dp = Vi
	goto k
jd:
	switch mB + -1 {
	case 0:
		goto i8
	default:
		goto a4
	case 2:
		goto i9
	}
je:
	wg = 151
	if bM == 0 {
		goto iX
	}
	dQ = bM
	eH = wg
	goto o
w:
	mA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wa = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < wa {
		goto cY
	}
	wb = wa + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = wb
	if wb != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, mA)
	a = m.M
cY:
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fB
	if bM == fB {
		goto a5
	}
	wc = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < wc {
		goto a5
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = wd
	if wd != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a5:
	al = *(*int32)(unsafe.Add(a, uint32(b)+200))
	we = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = we
	wf = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = wf
	if wf == we {
		cP = fB
		goto e
	}
	Vg = m.G1
	eQ = *(*int32)(unsafe.Add(a, uint32(Vg)+uint32(_consts[26])))
	if eQ == 0 {
		goto a4
	}
	Vh = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[27])))
	if mB == 4 {
		goto jc
	}
	switch mB + -128 {
	case 0:
		goto jb
	case 1:
		goto a4
	case 2:
		goto ja
	default:
		goto jd
	}
iL:
	mz = m.T0[mu].(func(*base.Module, int32) int32)(m, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = mz
	if mz != 0 {
		br = mz
		goto iN
	}
	v9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if v9 == 0 {
		goto w
	}
	Vd = m.G30
	Ve = *(*int32)(unsafe.Add(a, uint32(Vd)))
	Vf = Fn383(m, v9, Ve)
	a = m.M
	if Vf == 0 {
		goto je
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
cL:
	*(*int32)(unsafe.Add(a, uint32(my))) = v8 + 1
	h5 = my
	goto cM
iM:
	if v5 <= h4 {
		goto w
	}
	mx = *(*int32)(unsafe.Add(a, uint32(fA+h4<<2+16)))
	v7 = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < v7 {
		h5 = mx
		goto cM
	}
	my = mx
	v8 = v7
	goto cL
iZ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = -1
	mE = m.Env.PyObject_GetIter(m, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mE
	mF = 0
	if mE == mF {
		cP = mF
		goto e
	}
	VA = *(*int32)(unsafe.Add(a, uint32(mE)+4))
	wt = *(*int32)(unsafe.Add(a, uint32(VA)+112))
	if wt == 0 {
		cP = mF
		goto e
	}
	mG = wt
	goto i1
x:
	mM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	wB = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < wB {
		goto cZ
	}
	wC = wB + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = wC
	if wC != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, mM)
	a = m.M
cZ:
	wD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = wD
	if bN == wD {
		goto a6
	}
	wE = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < wE {
		goto a6
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = wF
	if wF != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
a6:
	am = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l4
	wG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < wG {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = wG + 1
jf:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	wH = m.G1
	VI = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = VI
	mN = 0
	VJ = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[4])))
	wI = m.Env.PyObject_VectorcallMethod(m, VJ, b+128, int32(-2147483646), mN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = wI
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if h8 == mN {
		aj = wI
		goto jg
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < wJ {
		goto c0
	}
	wK = wJ + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = wK
	if wK != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
c0:
	VK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aj = VK
jg:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	if aj != 0 {
		goto jh
	}
	aP = 0
	cR = aP
	cS = ad
	cT = aP
	cU = 155
	cV = aP
	cW = aP
	cX = aP
	cY = mN
	cZ = aP
	c0 = aP
	c1 = aP
	c2 = aP
	c3 = aP
	c4 = aP
	c5 = aP
	c6 = aP
	c7 = aP
	c8 = aP
	c9 = aP
	da = aP
	db = aP
	dc = aP
	dd = aP
	de = aP
	df = aP
	dg = aP
	dh = aP
	di = aP
	dj = aP
	dk = aP
	dl = am
	dm = al
	dn = af
	goto f
i2:
	mL = m.T0[mG].(func(*base.Module, int32) int32)(m, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = mL
	if mL != 0 {
		cl = mL
		goto i4
	}
	wA = m.Env.PyErr_Occurred(m)
	a = m.M
	if wA == 0 {
		goto x
	}
	VF = m.G30
	VG = *(*int32)(unsafe.Add(a, uint32(VF)))
	VH = Fn383(m, wA, VG)
	a = m.M
	if VH != 0 {
		goto ji
	}
	cP = bN
	goto e
cW:
	*(*int32)(unsafe.Add(a, uint32(mK))) = wz + 1
	h7 = mK
	goto cX
i3:
	if ww <= h6 {
		goto x
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(fE+h6<<2+16)))
	wy = *(*int32)(unsafe.Add(a, uint32(mJ)))
	if 1073741823 < wy {
		h7 = mJ
		goto cX
	}
	mK = mJ
	wz = wy
	goto cW
ji:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
jh:
	wL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = wL
	VL = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if VL == wL {
		goto c1
	}
	VM = m.G23
	if aj == VM {
		goto c2
	}
	VN = m.G24
	if aj == VN {
		goto c2
	}
	VO = m.G5
	if aj != VO {
		goto jj
	}
c2:
	VP = m.G23
	wO = base.B2i32(aj == VP)
jk:
	if wO == 0 {
		goto c1
	}
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fF
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fF
	VQ = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(VQ)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = VR
	VS = m.G15
	VT = *(*int32)(unsafe.Add(a, uint32(VS)))
	VU = Fn345(m, VT, b+132, -2147483647, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = VU
	VV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn325(m, VV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fF
	wP = 157
	wQ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if wQ != 0 {
		goto jl
	}
	dW = 0
	Pc = dW
	Pd = dW
	Pe = wP
	Pf = dW
	Pg = dW
	Ph = dW
	Pi = dW
	Pj = dW
	Pk = fF
jm:
	bh = 0
	cR = Pc
	cS = ad
	cT = Pd
	cU = Pe
	cV = Pf
	cW = Pg
	cX = Ph
	cY = Pi
	cZ = Pj
	c0 = Pk
	c1 = bh
	c2 = bh
	c3 = bh
	c4 = bh
	c5 = bh
	c6 = bh
	c7 = bh
	c8 = bh
	c9 = bh
	da = bh
	db = bh
	dc = bh
	dd = bh
	de = bh
	df = bh
	dg = bh
	dh = bh
	di = bh
	dj = bh
	dk = aj
	dl = am
	dm = al
	dn = af
	goto f
c3:
	uc = 0
	Pc = uc
	Pd = O6
	Pe = O7
	Pf = O8
	Pg = O9
	Ph = Pa
	Pi = Pb
	Pj = uc
	Pk = uc
	goto jm
y:
	lx = 0
	O6 = lx
	O7 = lv
	O8 = lx
	O9 = lx
	Pa = lx
	Pb = lw
	goto c3
c1:
	wT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = wT
	wU = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[2])))
	mP = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[11])))
	VX = *(*int32)(unsafe.Add(a, uint32(mP)+12))
	ia = m.Env.X_PyDict_GetItem_KnownHash(m, VW, mP, VX)
	a = m.M
	if ia == wT {
		goto jn
	}
	wV = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < wV {
		goto jo
	}
	*(*int32)(unsafe.Add(a, uint32(ia))) = wV + 1
jo:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ia
jp:
	wZ = m.Env.PyDict_Copy(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = wZ
	w0 = 158
	if wZ != 0 {
		goto jq
	}
	lv = w0
	lw = 0
	goto y
jj:
	wM = 0
	wN = m.Env.PyObject_IsTrue(m, aj)
	a = m.M
	if wM <= wN {
		wO = wN
		goto jk
	}
	lv = 156
	lw = wM
	goto y
jl:
	h9 = 0
	Fn394(m, wQ, h9, h9, h9)
	a = m.M
	mO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	wR = *(*int32)(unsafe.Add(a, uint32(mO)))
	if 1073741823 < wR {
		goto c4
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(mO))) = wS
	if wS != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, mO)
	a = m.M
c4:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fG
	O6 = h9
	O7 = wP
	O8 = fG
	O9 = fG
	Pa = fG
	Pb = fG
	goto c3
jn:
	wW = m.Env.PyErr_Occurred(m)
	a = m.M
	if wW == 0 {
		goto c5
	}
	VY = m.G17
	VZ = *(*int32)(unsafe.Add(a, uint32(VY)))
	V0 = m.Env.PyErr_GivenExceptionMatches(m, wW, VZ)
	a = m.M
	if V0 != 0 {
		goto jr
	}
	wX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = wX
	lv = 158
	lw = wX
	goto y
c5:
	wY = Fn362(m, mP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = wY
	if wY != 0 {
		goto jp
	}
	lv = 158
	lw = 0
	goto y
jr:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c5
jq:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	V1 = *(*int32)(unsafe.Add(a, uint32(mQ)+4))
	V2 = m.G28
	if V1 != V2 {
		ib = -2147483646
		ic = aB
		goto a7
	}
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(mQ)+8))
	w1 = *(*int32)(unsafe.Add(a, uint32(mR)))
	if 1073741823 < w1 {
		goto js
	}
	*(*int32)(unsafe.Add(a, uint32(mR))) = w1 + 1
js:
	w2 = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < w2 {
		goto jt
	}
	*(*int32)(unsafe.Add(a, uint32(mS))) = w2 + 1
jt:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = mS
	mU = 3
	mV = b + 128
	w3 = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < w3 {
		ib = mU
		ic = mV
		goto a7
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(mT))) = w4
	if w4 != 0 {
		ib = mU
		ic = mV
		goto a7
	}
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
	ib = mU
	ic = mV
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	V3 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = V3
	V4 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	V5 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	V6 = Fn345(m, V4, ic, ib, V5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = V6
	id = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if id == 0 {
		goto a8
	}
	w5 = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < w5 {
		goto a8
	}
	w6 = w5 + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = w6
	if w6 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	mW = *(*int32)(unsafe.Add(a, uint32(b)+204))
	w7 = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < w7 {
		goto c6
	}
	w8 = w7 + -1
	*(*int32)(unsafe.Add(a, uint32(mW))) = w8
	if w8 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, mW)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	mX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	w9 = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < w9 {
		goto c7
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = xa
	if xa != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, mX)
	a = m.M
c7:
	xb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = xb
	d = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if d == 0 {
		aR = 0
		cR = aR
		cS = ad
		cT = aR
		cU = w0
		cV = aR
		cW = aR
		cX = aR
		cY = aR
		cZ = aR
		c0 = aR
		c1 = aR
		c2 = aR
		c3 = xb
		c4 = aR
		c5 = aR
		c6 = aR
		c7 = aR
		c8 = aR
		c9 = aR
		da = aR
		db = aR
		dc = aR
		dd = aR
		de = aR
		df = aR
		dg = aR
		dh = aR
		di = aR
		dj = aR
		dk = aj
		dl = am
		dm = al
		dn = af
		goto f
	}
	xc = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < xc {
		goto c8
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = xd
	if xd != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
c8:
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = mY
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = mY
	xe = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[2])))
	mZ = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[13])))
	V8 = *(*int32)(unsafe.Add(a, uint32(mZ)+12))
	ie = m.Env.X_PyDict_GetItem_KnownHash(m, V7, mZ, V8)
	a = m.M
	if ie == mY {
		goto ju
	}
	xf = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < xf {
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(ie))) = xf + 1
jv:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ie
jw:
	xi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = xi
	xj = m.G1
	Wc = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[2])))
	m0 = *(*int32)(unsafe.Add(a, uint32(xj)+uint32(_consts[30])))
	Wd = *(*int32)(unsafe.Add(a, uint32(m0)+12))
	fH = m.Env.X_PyDict_GetItem_KnownHash(m, Wc, m0, Wd)
	a = m.M
	if fH == xi {
		goto jx
	}
	xk = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < xk {
		co = fH
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = xk + 1
	co = fH
c9:
	Wh = *(*int32)(unsafe.Add(a, uint32(co)+4))
	Wi = m.G28
	if Wh == Wi {
		goto jy
	}
	dY = co
	ig = 0
	ih = aB
	ii = -2147483647
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ig
	xr = 0
	Wj = Fn345(m, dY, ih, ii, xr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Wj
	ij = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ij == xr {
		goto ba
	}
	xs = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < xs {
		goto ba
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = xt
	if xt != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
ba:
	xu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = xu
	xv = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < xv {
		goto da
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = xw
	if xw != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
da:
	xx = 160
	Wk = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if Wk != 0 {
		goto jz
	}
	dZ = 0
	OX = dZ
	OY = dZ
	OZ = xx
	O0 = dZ
	O1 = dZ
	O2 = dZ
	O3 = dZ
	O4 = dZ
	O5 = xu
jA:
	bg = 0
	h = l2
	i = OX
	j = ad
	k = e
	g = OY
	l = OZ
	n = c
	o = O0
	p = O1
	q = O2
	r = O3
	s = O4
	t = O5
	u = bg
	v = bg
	w = bg
	x = bg
	y = bg
	z = bg
	A = bg
	B = bg
	C = bg
	D = bg
	E = bg
	F = bg
	G = bg
	H = bg
	I = bg
	J = bg
	K = bg
	L = bg
	N = bg
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = bz
	aa = d
	goto a
db:
	OW = 0
	OX = OW
	OY = OP
	OZ = OQ
	O0 = OR
	O1 = OS
	O2 = OT
	O3 = OU
	O4 = OV
	O5 = OW
	goto jA
bb:
	fr = 0
	OP = fr
	OQ = 160
	OR = fr
	OS = fr
	OT = fr
	OU = fr
	OV = fr
	goto db
ju:
	xg = m.Env.PyErr_Occurred(m)
	a = m.M
	if xg == 0 {
		goto dc
	}
	V9 = m.G17
	Wa = *(*int32)(unsafe.Add(a, uint32(V9)))
	Wb = m.Env.PyErr_GivenExceptionMatches(m, xg, Wa)
	a = m.M
	if Wb != 0 {
		goto jB
	}
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dX
	OP = dX
	OQ = 160
	OR = dX
	OS = dX
	OT = dX
	OU = dX
	OV = dX
	goto db
dc:
	xh = Fn362(m, mZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = xh
	if xh == 0 {
		goto bb
	}
	goto jw
jB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto dc
jx:
	xl = m.Env.PyErr_Occurred(m)
	a = m.M
	if xl == 0 {
		goto jC
	}
	We = m.G17
	Wf = *(*int32)(unsafe.Add(a, uint32(We)))
	Wg = m.Env.PyErr_GivenExceptionMatches(m, xl, Wf)
	a = m.M
	if Wg == 0 {
		goto bb
	}
	m.Env.PyErr_Clear(m)
	a = m.M
jC:
	xm = Fn362(m, m0)
	a = m.M
	if xm == 0 {
		goto bb
	}
	co = xm
	goto c9
jy:
	eR = *(*int32)(unsafe.Add(a, uint32(co)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eR
	fI = *(*int32)(unsafe.Add(a, uint32(co)+8))
	xn = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < xn {
		goto jD
	}
	*(*int32)(unsafe.Add(a, uint32(eR))) = xn + 1
jD:
	xo = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < xo {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = xo + 1
jE:
	m1 = 2
	m2 = b + 128
	xp = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < xp {
		dY = fI
		ig = eR
		ih = m2
		ii = m1
		goto a9
	}
	xq = xp + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = xq
	if xq != 0 {
		dY = fI
		ig = eR
		ih = m2
		ii = m1
		goto a9
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	dY = fI
	ig = eR
	ih = m2
	ii = m1
	goto a9
jz:
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Wl = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	Wm = m.G28
	if Wl != Wm {
		ik = -2147483646
		il = aB
		goto bc
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(m3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = m4
	m5 = *(*int32)(unsafe.Add(a, uint32(m3)+8))
	xy = *(*int32)(unsafe.Add(a, uint32(m4)))
	if 1073741823 < xy {
		goto jF
	}
	*(*int32)(unsafe.Add(a, uint32(m4))) = xy + 1
jF:
	xz = *(*int32)(unsafe.Add(a, uint32(m5)))
	if 1073741823 < xz {
		goto jG
	}
	*(*int32)(unsafe.Add(a, uint32(m5))) = xz + 1
jG:
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = m5
	m7 = 3
	m8 = b + 128
	xA = *(*int32)(unsafe.Add(a, uint32(m6)))
	if 1073741823 < xA {
		ik = m7
		il = m8
		goto bc
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(m6))) = xB
	if xB != 0 {
		ik = m7
		il = m8
		goto bc
	}
	m.Env.X_Py_Dealloc(m, m6)
	a = m.M
	ik = m7
	il = m8
bc:
	Wn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Wn
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bz
	Wo = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Wo
	Wp = *(*int32)(unsafe.Add(a, uint32(b)+204))
	xC = 0
	Wq = Fn345(m, Wp, il, ik, xC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Wq
	im = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if im == xC {
		goto bd
	}
	xD = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < xD {
		goto bd
	}
	xE = xD + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = xE
	if xE != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	xF = *(*int32)(unsafe.Add(a, uint32(m9)))
	if 1073741823 < xF {
		goto dd
	}
	xG = xF + -1
	*(*int32)(unsafe.Add(a, uint32(m9))) = xG
	if xG != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, m9)
	a = m.M
dd:
	xH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = xH
	na = *(*int32)(unsafe.Add(a, uint32(b)+204))
	xI = *(*int32)(unsafe.Add(a, uint32(na)))
	if 1073741823 < xI {
		goto de
	}
	xJ = xI + -1
	*(*int32)(unsafe.Add(a, uint32(na))) = xJ
	if xJ != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, na)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ar == 0 {
		aS = 0
		h = l2
		i = aS
		j = ad
		k = e
		g = aS
		l = xx
		n = c
		o = aS
		p = aS
		q = aS
		r = aS
		s = aS
		t = aS
		u = aS
		v = aS
		w = xH
		x = aS
		y = aS
		z = aS
		A = aS
		B = aS
		C = aS
		D = aS
		E = aS
		F = aS
		G = aS
		H = aS
		I = aS
		J = aS
		K = aS
		L = aS
		N = aS
		O = aj
		P = am
		Q = al
		R = af
		S = an
		T = ac
		U = ag
		V = ab
		W = f
		X = ah
		Y = ai
		Z = bz
		aa = d
		goto a
	}
	xK = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < xK {
		goto df
	}
	xL = xK + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = xL
	if xL != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
df:
	nb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nb
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nb
	Wr = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(Wr)+uint32(_consts[31])))
	fJ = Fn344(m, Ws)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fJ
	xM = 161
	if fJ == 0 {
		aT = 0
		h = l2
		i = aT
		j = ad
		k = e
		g = aT
		l = xM
		n = c
		o = aT
		p = aT
		q = aT
		r = aT
		s = aT
		t = nb
		u = aT
		v = aT
		w = aT
		x = aT
		y = aT
		z = aT
		A = aT
		B = aT
		C = aT
		D = aT
		E = aT
		F = aT
		G = aT
		H = aT
		I = aT
		J = aT
		K = aT
		L = aT
		N = aT
		O = aj
		P = am
		Q = al
		R = af
		S = an
		T = ac
		U = ag
		V = ab
		W = f
		X = ah
		Y = ai
		Z = ar
		aa = d
		goto a
	}
	Wt = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	Wu = m.G28
	if Wt != Wu {
		in = -2147483647
		io = aB
		goto be
	}
	nc = *(*int32)(unsafe.Add(a, uint32(fJ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(fJ)+8))
	xN = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < xN {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(nc))) = xN + 1
jH:
	xO = *(*int32)(unsafe.Add(a, uint32(nd)))
	if 1073741823 < xO {
		goto jI
	}
	*(*int32)(unsafe.Add(a, uint32(nd))) = xO + 1
jI:
	ne = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nd
	nf = 2
	ng = b + 128
	xP = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < xP {
		in = nf
		io = ng
		goto be
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(ne))) = xQ
	if xQ != 0 {
		in = nf
		io = ng
		goto be
	}
	m.Env.X_Py_Dealloc(m, ne)
	a = m.M
	in = nf
	io = ng
be:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	Wv = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Wv
	nh = 0
	Ww = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Wx = Fn345(m, Ww, io, in, nh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Wx
	Wy = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn325(m, Wy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nh
	ni = *(*int32)(unsafe.Add(a, uint32(b)+192))
	xR = *(*int32)(unsafe.Add(a, uint32(ni)))
	if 1073741823 < xR {
		goto dg
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(ni))) = xS
	if xS != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ni)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	ae = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ae == 0 {
		aU = 0
		h = l2
		i = aU
		j = ad
		k = e
		g = aU
		l = xM
		n = c
		o = aU
		p = aU
		q = aU
		r = aU
		s = aU
		t = aU
		u = aU
		v = aU
		w = aU
		x = nh
		y = aU
		z = aU
		A = aU
		B = aU
		C = aU
		D = aU
		E = aU
		F = aU
		G = aU
		H = aU
		I = aU
		J = aU
		K = aU
		L = aU
		N = aU
		O = aj
		P = am
		Q = al
		R = af
		S = an
		T = ac
		U = ag
		V = ab
		W = f
		X = ah
		Y = ai
		Z = ar
		aa = d
		goto a
	}
	xT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = xT
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = xT
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	Wz = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Wz
	xU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < xU {
		goto jJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = xU + 1
jJ:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = c
	WA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn325(m, WA)
	a = m.M
	xV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = xV
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nj
	as = nj
	av = nj
	xW = xV
jK:
	aV = 0
	WB = *(*int32)(unsafe.Add(a, uint32(b)+180))
	xX = 1
	WC = Fn502(m, xW, WB, b+196, aV, b+192, xX)
	a = m.M
	switch WC + xX {
	case 0:
		h = l2
		i = aV
		j = ad
		k = e
		g = aV
		l = 163
		n = c
		o = aV
		p = aV
		q = aV
		r = aV
		s = aV
		t = aV
		u = aV
		v = aV
		w = aV
		x = aV
		y = aV
		z = aV
		A = aV
		B = aV
		C = aV
		D = aV
		E = aV
		F = aV
		G = aV
		H = aV
		I = aV
		J = aV
		K = as
		L = av
		N = ae
		O = aj
		P = am
		Q = al
		R = af
		S = an
		T = ac
		U = ag
		V = ab
		W = f
		X = ah
		Y = ai
		Z = ar
		aa = d
		goto a
	case 1:
		goto jL
	default:
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if av == 0 {
		goto bf
	}
	xY = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < xY {
		goto bf
	}
	xZ = xY + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = xZ
	if xZ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bf:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bi
	x0 = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < x0 {
		x1 = bi
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = x0 + 1
	WD = *(*int32)(unsafe.Add(a, uint32(b)+204))
	x1 = WD
jM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x1
	WE = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[32])))
	x2 = 0
	x3 = m.Env.PyObject_VectorcallMethod(m, WF, b+128, int32(-2147483646), x2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = x3
	ip = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ip == x2 {
		fK = x3
		goto jN
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < x4 {
		goto dh
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = x5
	if x5 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
dh:
	WG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	fK = WG
jN:
	nk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nk
	if fK != 0 {
		goto jO
	}
	aW = 0
	h = l2
	i = aW
	j = ad
	k = e
	g = aW
	l = 164
	n = c
	o = aW
	p = aW
	q = aW
	r = aW
	s = nk
	t = aW
	u = aW
	v = aW
	w = aW
	x = aW
	y = aW
	z = aW
	A = aW
	B = aW
	C = aW
	D = aW
	E = aW
	F = aW
	G = aW
	H = aW
	I = aW
	J = aW
	K = as
	L = bi
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
di:
	bD = 0
	h = l2
	i = OF
	j = ad
	k = e
	g = OG
	l = 165
	n = c
	o = OH
	p = OI
	q = OJ
	r = OK
	s = OL
	t = OM
	u = ON
	v = OO
	w = bD
	x = bD
	y = bD
	z = bD
	A = bD
	B = bD
	C = bD
	D = bD
	E = bD
	F = bD
	G = bD
	H = bD
	I = bD
	J = bD
	K = as
	L = bi
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
bg:
	bK = 0
	h = l2
	i = t0
	j = ad
	k = e
	g = t1
	l = t2
	n = c
	o = t3
	p = t4
	q = t5
	r = t6
	s = t7
	t = t8
	u = t9
	v = ua
	w = ub
	x = bK
	y = bK
	z = bK
	A = bK
	B = bK
	C = bK
	D = bK
	E = bK
	F = bK
	G = bK
	H = bK
	I = bK
	J = bK
	K = cq
	L = bi
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
dj:
	ck = 0
	t0 = ck
	t1 = ck
	t2 = OD
	t3 = ck
	t4 = ck
	t5 = ck
	t6 = ck
	t7 = OE
	t8 = ck
	t9 = ck
	ua = ck
	ub = ck
	goto bg
dk:
	if Oh == 0 {
		goto dl
	}
	ako = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(ako)+uint32(_consts[33])))
	akp = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	Oj = *(*int32)(unsafe.Add(a, uint32(akp)+72))
	if Oj == 0 {
		goto jP
	}
	akq = m.T0[Oj].(func(*base.Module, int32, int32) int32)(m, bi, Oi)
	a = m.M
	eG = akq
jQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eG
	Ok = 167
	if eG != 0 {
		goto jR
	}
	ci = 0
	t0 = ci
	t1 = ci
	t2 = Ok
	t3 = ci
	t4 = ci
	t5 = ci
	t6 = ci
	t7 = ci
	t8 = ci
	t9 = ci
	ua = nm
	ub = ci
	goto bg
jL:
	nn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	yk = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < yk {
		goto dm
	}
	yl = yk + -1
	*(*int32)(unsafe.Add(a, uint32(nn))) = yl
	if yl != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, nn)
	a = m.M
dm:
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = is
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = is
	WT = m.G1
	WU = *(*int32)(unsafe.Add(a, uint32(WT)+uint32(_consts[34])))
	fL = Fn344(m, WU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = fL
	ym = 171
	if fL == is {
		lq = ym
		lr = is
		goto z
	}
	WV = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	WW = m.G28
	if WV != WW {
		it = -2147483646
		iu = aB
		goto bh
	}
	no = *(*int32)(unsafe.Add(a, uint32(fL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = no
	np = *(*int32)(unsafe.Add(a, uint32(fL)+8))
	yn = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < yn {
		goto jS
	}
	*(*int32)(unsafe.Add(a, uint32(no))) = yn + 1
jS:
	yo = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < yo {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(np))) = yo + 1
jT:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = np
	nr = 3
	ns = b + 128
	yp = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < yp {
		it = nr
		iu = ns
		goto bh
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = yq
	if yq != 0 {
		it = nr
		iu = ns
		goto bh
	}
	m.Env.X_Py_Dealloc(m, nq)
	a = m.M
	it = nr
	iu = ns
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = d
	WX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = WX
	nt = 0
	WY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	WZ = Fn345(m, WY, iu, it, nt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = WZ
	W0 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn325(m, W0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nt
	nu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	yr = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < yr {
		goto dn
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = ys
	if ys != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
dn:
	yt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = yt
	iv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if iv == yt {
		N6 = ym
		N7 = nt
		goto do
	}
	yu = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < yu {
		goto dp
	}
	yv = yu + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = yv
	if yv != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
dp:
	yw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = yw
	W1 = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(W1)+uint32(_consts[35])))
	nv = Fn344(m, W2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nv
	if nv != 0 {
		goto jU
	}
	d0 = 0
	N8 = d0
	N9 = d0
	Oa = 173
	Ob = d0
	Oc = d0
	Od = d0
	Oe = d0
	Of = yw
	Og = d0
jV:
	bv = 0
	h = l2
	i = N8
	j = ad
	k = e
	g = N9
	l = Oa
	n = c
	o = Ob
	p = Oc
	q = Od
	r = Oe
	s = Of
	t = Og
	u = bv
	v = bv
	w = bv
	x = bv
	y = bv
	z = bv
	A = bv
	B = bv
	C = bv
	D = bv
	E = bv
	F = bv
	G = bv
	H = bv
	I = bv
	J = bv
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
jO:
	x6 = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < x6 {
		goto dq
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = x7
	if x7 != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ae
	x8 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < x8 {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = x8 + 1
jW:
	WH = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(WH)+uint32(_consts[36])))
	WI = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	ya = *(*int32)(unsafe.Add(a, uint32(WI)+72))
	if ya == 0 {
		goto jX
	}
	WJ = m.T0[ya].(func(*base.Module, int32, int32) int32)(m, bi, x9)
	a = m.M
	iq = WJ
jY:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iq
	if iq != 0 {
		goto jZ
	}
	cp = 0
	OF = cp
	OG = cp
	OH = cp
	OI = cp
	OJ = cp
	OK = cp
	OL = nk
	OM = cp
	ON = cp
	OO = cp
	goto di
jX:
	WK = m.Env.PyObject_GetAttr(m, bi, x9)
	a = m.M
	iq = WK
	goto jY
jZ:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = iq
	WL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = WL
	WM = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[37])))
	yb = 0
	WO = m.Env.PyObject_VectorcallMethod(m, WN, b+128, int32(-2147483646), yb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = WO
	ir = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ir == yb {
		goto bi
	}
	yc = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < yc {
		goto bi
	}
	yd = yc + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = yd
	if yd != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
bi:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	nl = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ye = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < ye {
		goto dr
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(nl))) = yf
	if yf != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
dr:
	nm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = nm
	cq = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cq == 0 {
		cr = 0
		OF = cr
		OG = cr
		OH = cr
		OI = cr
		OJ = cr
		OK = cr
		OL = cr
		OM = cr
		ON = cr
		OO = nm
		goto di
	}
	if as == 0 {
		goto bj
	}
	yg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < yg {
		goto bj
	}
	yh = yg + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = yh
	if yh != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	WP = m.G23
	if cq == WP {
		goto ds
	}
	WQ = m.G24
	if cq == WQ {
		goto ds
	}
	WR = m.G5
	if cq != WR {
		goto j0
	}
ds:
	WS = m.G23
	Oh = base.B2i32(cq == WS)
	goto dk
j0:
	yi = 0
	yj = m.Env.PyObject_IsTrue(m, cq)
	a = m.M
	if yi <= yj {
		Oh = yj
		goto dk
	}
	OD = 166
	OE = yi
	goto dj
z:
	eF = 0
	N8 = eF
	N9 = eF
	Oa = lq
	Ob = eF
	Oc = eF
	Od = eF
	Oe = eF
	Of = eF
	Og = lr
	goto jV
do:
	aX = 0
	h = l2
	i = aX
	j = ad
	k = e
	g = aX
	l = N6
	n = c
	o = aX
	p = aX
	q = aX
	r = aX
	s = aX
	t = aX
	u = aX
	v = aX
	w = N7
	x = aX
	y = aX
	z = aX
	A = aX
	B = aX
	C = aX
	D = aX
	E = aX
	F = aX
	G = aX
	H = aX
	I = aX
	J = aX
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
jU:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = nv
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nw
	nx = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nx
	iw = 175
	if nx == nw {
		lq = iw
		lr = nw
		goto z
	}
	yx = 0
	yy = m.G1
	W3 = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[38])))
	W4 = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[39])))
	W5 = m.Env.PyDict_SetItem(m, nx, W3, W4)
	a = m.M
	if W5 < yx {
		lq = iw
		lr = yx
		goto z
	}
	yz = m.G1
	yA = 0
	W6 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	W7 = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[40])))
	W8 = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[41])))
	W9 = m.Env.PyDict_SetItem(m, W6, W7, W8)
	a = m.M
	if W9 < yA {
		lq = iw
		lr = yA
		goto z
	}
	ny = 0
	fM = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[42])))
	Xb = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[43])))
	Xc = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[2])))
	Xd = *(*int32)(unsafe.Add(a, uint32(fM)+uint32(_consts[44])))
	nz = Fn346(m, fM+676580, ny, Xa, e, Xb, Xc, Xd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nz
	if nz == ny {
		N6 = iw
		N7 = ny
		goto do
	}
	nA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(nz)+76)) = nA
	yB = *(*int32)(unsafe.Add(a, uint32(nA)))
	if 1073741823 < yB {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(nA))) = yB + 1
	nB = *(*int32)(unsafe.Add(a, uint32(b)+200))
	yC = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < yC {
		goto bk
	}
	yD = yC + -1
	*(*int32)(unsafe.Add(a, uint32(nB))) = yD
	if yD != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
bk:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+204))
	yE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = yE
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l4
	yF = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < yF {
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = yF + 1
j1:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	yG = m.G1
	Xe = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Xe
	Xf = *(*int32)(unsafe.Add(a, uint32(yG)+uint32(_consts[4])))
	nC = 0
	Xg = m.Env.PyObject_VectorcallMethod(m, Xf, b+128, int32(-2147483646), nC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Xg
	Xh = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn325(m, Xh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nC
	yH = 178
	Xi = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if Xi == nC {
		tD = yE
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l4
	yI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < yI {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = yI + 1
j2:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	yJ = m.G1
	Xj = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Xj
	fN = 0
	Xk = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[4])))
	Xl = m.Env.PyObject_VectorcallMethod(m, Xk, b+128, int32(-2147483646), fN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Xl
	Xm = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn325(m, Xm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fN
	Xn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if Xn == fN {
		tD = fN
		goto bl
	}
	fO = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fO
	if fO == 0 {
		tD = fN
		goto bl
	}
	Xo = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(fO)+16)) = Xo
	Xp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(fO)+20)) = Xp
	ix = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ix
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ix
	Xq = m.G1
	Xr = *(*int32)(unsafe.Add(a, uint32(Xq)+uint32(_consts[47])))
	Xs = m.Env.PyObject_RichCompare(m, fO, Xr, int32(3))
	a = m.M
	yK = Fn503(m, Xs)
	a = m.M
	if yK < ix {
		NL = yH
		NM = ix
		goto dt
	}
	nD = *(*int32)(unsafe.Add(a, uint32(b)+192))
	yL = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < yL {
		goto du
	}
	yM = yL + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = yM
	if yM != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, nD)
	a = m.M
du:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bw
	if yK == bw {
		a2 = bw
		a3 = bw
		a4 = bw
		a5 = bw
		a6 = bw
		a7 = bw
		a8 = bw
		a9 = bw
		ba = bw
		bb = bw
		bc = bw
		bd = bw
		be = bw
		goto dv
	}
	Xt = m.G1
	Xu = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[48])))
	fP = Fn344(m, Xu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fP
	yN = 0
	yO = 179
	if fP == yN {
		goto dw
	}
	Xv = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(Xv)+uint32(_consts[49])))
	Xw = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	yQ = *(*int32)(unsafe.Add(a, uint32(Xw)+72))
	if yQ == 0 {
		goto j3
	}
	Xx = m.T0[yQ].(func(*base.Module, int32, int32) int32)(m, fP, yP)
	a = m.M
	nE = Xx
j4:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = nE
	if nE == 0 {
		goto dw
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b)+192))
	yR = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < yR {
		goto dx
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(nF))) = yS
	if yS != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, nF)
	a = m.M
dx:
	nG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nG
	Xz = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	XB = *(*int32)(unsafe.Add(a, uint32(Xz)+uint32(_consts[50])))
	XC = m.Env.PyObject_RichCompare(m, XA, XB, int32(5))
	a = m.M
	yT = Fn503(m, XC)
	a = m.M
	if yT < nG {
		NL = yO
		NM = nG
		goto dt
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b)+200))
	yU = *(*int32)(unsafe.Add(a, uint32(nH)))
	if 1073741823 < yU {
		goto dy
	}
	yV = yU + -1
	*(*int32)(unsafe.Add(a, uint32(nH))) = yV
	if yV != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, nH)
	a = m.M
dy:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fQ
	if yT == fQ {
		goto j5
	}
	XD = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(XD)+uint32(_consts[51])))
	yW = m.Env.PySequence_Contains(m, l4, XE)
	a = m.M
	if 0 <= yW {
		goto j6
	}
	iN = 180
	iO = fQ
bm:
	d5 = 0
	NN = d5
	NO = d5
	NP = iN
	NQ = d5
	NR = d5
	NS = d5
	NT = d5
	NU = iO
	NV = d5
j7:
	NW = NN
	NX = NO
	NY = NP
	NZ = NQ
	N0 = NR
	N1 = NS
	N2 = NT
	N3 = NU
	N4 = NV
	N5 = 0
j8:
	ch = 0
	tE = NW
	tF = NX
	tG = NY
	tH = NZ
	tI = N0
	tJ = N1
	tK = N2
	tL = N3
	tM = N4
	tN = N5
	tO = ch
	tP = ch
	tQ = ch
	tR = ch
	tS = ch
	tT = ch
	tU = ch
	tV = ch
	tW = ch
	tX = ch
dz:
	lp = 0
	h = l2
	i = tE
	j = ad
	k = e
	g = tF
	l = tG
	n = c
	o = tH
	p = tI
	q = tJ
	r = tK
	s = tL
	t = tM
	u = tN
	v = tO
	w = tP
	x = tQ
	y = tR
	z = tS
	A = tT
	B = tU
	C = tV
	D = tW
	E = tX
	F = lp
	G = lp
	H = lp
	I = lp
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
bl:
	eE = 0
	NN = eE
	NO = eE
	NP = yH
	NQ = eE
	NR = eE
	NS = eE
	NT = eE
	NU = eE
	NV = tD
	goto j7
dt:
	bo = 0
	tE = bo
	tF = bo
	tG = NL
	tH = bo
	tI = bo
	tJ = bo
	tK = bo
	tL = bo
	tM = bo
	tN = bo
	tO = bo
	tP = NM
	tQ = bo
	tR = bo
	tS = bo
	tT = bo
	tU = bo
	tV = bo
	tW = bo
	tX = bo
	goto dz
dw:
	dN = 0
	NW = dN
	NX = dN
	NY = yO
	NZ = dN
	N0 = dN
	N1 = dN
	N2 = dN
	N3 = dN
	N4 = dN
	N5 = yN
	goto j8
bn:
	bq = 0
	h = l2
	i = bq
	j = ad
	k = e
	g = bq
	l = z0
	n = c
	o = bq
	p = bq
	q = bq
	r = bq
	s = bq
	t = bq
	u = tC
	v = bq
	w = bq
	x = bq
	y = bq
	z = bq
	A = bq
	B = bq
	C = bq
	D = bq
	E = bF
	F = bG
	G = bH
	H = bI
	I = bA
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
A:
	h = l2
	i = k9
	j = ad
	k = e
	g = la
	l = lb
	n = c
	o = lc
	p = ld
	q = le
	r = lf
	s = lg
	t = lh
	u = li
	v = lj
	w = lk
	x = ll
	y = lm
	z = ln
	A = lo
	B = bR
	C = bB
	D = bx
	E = bF
	F = bG
	G = bH
	H = bI
	I = bA
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
dA:
	NK = 0
	k9 = Ny
	la = Nz
	lb = NA
	lc = NB
	ld = NC
	le = ND
	lf = NE
	lg = NF
	lh = NG
	li = NH
	lj = NI
	lk = NJ
	ll = NK
	lm = NK
	ln = bk
	lo = by
	goto A
dB:
	Ny = Nn
	Nz = No
	NA = Np
	NB = Nq
	NC = Nr
	ND = Ns
	NE = Nt
	NF = Nu
	NG = Nv
	NH = Nw
	NI = Nx
	NJ = 0
	goto dA
dC:
	Nn = Nd
	No = Ne
	Np = Nf
	Nq = Ng
	Nr = Nh
	Ns = Ni
	Nt = Nj
	Nu = Nk
	Nv = Nl
	Nw = Nm
	Nx = 0
	goto dB
B:
	dM = 0
	Nd = k7
	Ne = dM
	Nf = k8
	Ng = dM
	Nh = dM
	Ni = dM
	Nj = dM
	Nk = dM
	Nl = dM
	Nm = dM
	goto dC
dD:
	k7 = ds
	k8 = 198
	goto B
l:
	cg = 0
	Ny = cg
	Nz = cg
	NA = fp
	NB = cg
	NC = cg
	ND = cg
	NE = cg
	NF = cg
	NG = cg
	NH = cg
	NI = cg
	NJ = fq
	goto dA
bo:
	k7 = tB
	k8 = 200
	goto B
C:
	dL = 0
	Nd = dL
	Ne = dL
	Nf = k5
	Ng = dL
	Nh = dL
	Ni = dL
	Nj = dL
	Nk = dL
	Nl = dL
	Nm = k6
	goto dC
dE:
	k5 = 202
	k6 = Nc
	goto C
dF:
	k5 = 203
	k6 = Nb
	goto C
dG:
	Na = 0
	k9 = MY
	la = MZ
	lb = M0
	lc = M1
	ld = M2
	le = M3
	lf = M4
	lg = M5
	lh = M6
	li = M7
	lj = M8
	lk = M9
	ll = Na
	lm = Na
	ln = bk
	lo = b6
	goto A
dH:
	MY = MN
	MZ = MO
	M0 = MP
	M1 = MQ
	M2 = MR
	M3 = MS
	M4 = MT
	M5 = MU
	M6 = MV
	M7 = MW
	M8 = MX
	M9 = 0
	goto dG
dI:
	dK = 0
	MN = dK
	MO = MK
	MP = ML
	MQ = dK
	MR = dK
	MS = dK
	MT = dK
	MU = dK
	MV = dK
	MW = MM
	MX = dK
	goto dH
D:
	MK = 0
	ML = 205
	MM = k4
	goto dI
dJ:
	MK = cu
	ML = 205
	MM = MJ
	goto dI
dK:
	MI = 0
	k9 = Mw
	la = Mx
	lb = My
	lc = Mz
	ld = MA
	le = MB
	lf = MC
	lg = MD
	lh = ME
	li = MF
	lj = MG
	lk = MH
	ll = MI
	lm = MI
	ln = cx
	lo = b6
	goto A
E:
	cf = 0
	Mw = cf
	Mx = cf
	My = k2
	Mz = cf
	MA = cf
	MB = cf
	MC = cf
	MD = cf
	ME = cf
	MF = cf
	MG = k3
	MH = cf
	goto dK
bp:
	ce = 0
	Mw = ce
	Mx = ce
	My = tz
	Mz = ce
	MA = ce
	MB = ce
	MC = ce
	MD = ce
	ME = ce
	MF = ce
	MG = ce
	MH = tA
	goto dK
dL:
	k2 = 208
	k3 = Mv
	goto E
dM:
	k2 = 210
	k3 = oW
	goto E
dN:
	k2 = 214
	k3 = o0
	goto E
dO:
	cO = 0
	Nn = cO
	No = cO
	Np = Mt
	Nq = cO
	Nr = cO
	Ns = cO
	Nt = cO
	Nu = cO
	Nv = cO
	Nw = cO
	Nx = Mu
	goto dB
dP:
	Mt = 221
	Mu = o9
	goto dO
dQ:
	Mt = 222
	Mu = Ms
	goto dO
dR:
	k1 = 0
	h = l2
	i = Mi
	j = ad
	k = e
	g = Mj
	l = Mk
	n = c
	o = Ml
	p = Mm
	q = Mn
	r = Mo
	s = Mp
	t = Mq
	u = Mr
	v = k1
	w = k1
	x = k1
	y = k1
	z = bk
	A = by
	B = ct
	C = cs
	D = bx
	E = bF
	F = bG
	G = bH
	H = bI
	I = bA
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
dS:
	dJ = 0
	Mi = dJ
	Mj = dJ
	Mk = CV
	Ml = dJ
	Mm = dJ
	Mn = dJ
	Mo = dJ
	Mp = dJ
	Mq = dJ
	Mr = pi
	goto dR
bq:
	h = l2
	i = tm
	j = ad
	k = e
	g = tn
	l = to
	n = c
	o = tp
	p = tq
	q = tr
	r = ts
	s = tt
	t = tu
	u = tv
	v = tw
	w = tx
	x = ty
	y = ak
	z = bk
	A = ec
	B = ct
	C = cs
	D = bx
	E = bF
	F = bG
	G = bH
	H = bI
	I = bA
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
dT:
	cN = 0
	tm = cN
	tn = cN
	to = 226
	tp = cN
	tq = cN
	tr = cN
	ts = cN
	tt = cN
	tu = cN
	tv = js
	tw = cN
	tx = bC
	ty = eX
	goto bq
F:
	tm = kP
	tn = kQ
	to = kR
	tp = kS
	tq = kT
	tr = kU
	ts = kV
	tt = kW
	tu = kX
	tv = kY
	tw = kZ
	tx = k0
	ty = bJ
	goto bq
br:
	kP = tc
	kQ = td
	kR = te
	kS = tf
	kT = tg
	kU = th
	kV = ti
	kW = tj
	kX = tk
	kY = tl
	kZ = 0
	k0 = bC
	goto F
bs:
	Mh = 0
	tc = s4
	td = s5
	te = s6
	tf = s7
	tg = s8
	th = s9
	ti = ta
	tj = tb
	tk = Mh
	tl = Mh
	goto br
dU:
	g6 = 0
	s4 = Me
	s5 = Mf
	s6 = Mg
	s7 = g6
	s8 = g6
	s9 = g6
	ta = g6
	tb = g6
	goto bs
G:
	Me = kN
	Mf = 0
	Mg = kO
	goto dU
dV:
	kN = eY
	kO = 228
	goto G
H:
	g5 = 0
	s4 = g5
	s5 = kK
	s6 = kL
	s7 = kM
	s8 = g5
	s9 = g5
	ta = g5
	tb = g5
	goto bs
p:
	Md = 0
	kK = Md
	kL = g4
	kM = Md
	goto H
dW:
	kN = eY
	kO = 230
	goto G
j9:
	kJ = 0
	Fn394(m, s2, kJ, kJ, kJ)
	a = m.M
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Ma = *(*int32)(unsafe.Add(a, uint32(s3)))
	if 1073741823 < Ma {
		goto dX
	}
	Mb = Ma + -1
	*(*int32)(unsafe.Add(a, uint32(s3))) = Mb
	if Mb != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, s3)
	a = m.M
dX:
	Mc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Mc
	kK = kJ
	kL = L0
	kM = Mc
	goto H
dY:
	eD = 0
	tc = eD
	td = L7
	te = L8
	tf = eD
	tg = eD
	th = eD
	ti = eD
	tj = eD
	tk = eD
	tl = L9
	goto br
h:
	L7 = 0
	L8 = eB
	L9 = eC
	goto dY
dZ:
	kG = m.G1
	ake = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ake
	akf = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = akf
	sU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = sU
	sV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = sV
	akg = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = akg
	akh = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = akh
	LO = *(*int32)(unsafe.Add(a, uint32(sU)+16))
	LP = *(*int32)(unsafe.Add(a, uint32(sV)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kF
	kH = 7
	aki = *(*int32)(unsafe.Add(a, uint32(sU)+8))
	akj = *(*int32)(unsafe.Add(a, uint32(sV)+8))
	akk = *(*int32)(unsafe.Add(a, uint32(kF)+8))
	sW = 25
	sX = 31
	sY = 2
	LQ = *(*int32)(unsafe.Add(a, uint32(kF)+16))
	fo = Fn512(m, b+128, kH, aki+akj+akk+101, LP<<(uint(sW)%32)>>(uint(sX)%32)+int32(uint32(LP)>>(uint(sY)%32))&kH|(LO<<(uint(sW)%32)>>(uint(sX)%32)+int32(uint32(LO)>>(uint(sY)%32))&kH)|(LQ<<(uint(sW)%32)>>(uint(sX)%32)+int32(uint32(LQ)>>(uint(sY)%32))&kH))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fo
	if fo == 0 {
		goto dW
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	LR = *(*int32)(unsafe.Add(a, uint32(sZ)))
	if 1073741823 < LR {
		goto d0
	}
	LS = LR + -1
	*(*int32)(unsafe.Add(a, uint32(sZ))) = LS
	if LS != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, sZ)
	a = m.M
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	LT = *(*int32)(unsafe.Add(a, uint32(s0)))
	if 1073741823 < LT {
		goto d1
	}
	LU = LT + -1
	*(*int32)(unsafe.Add(a, uint32(s0))) = LU
	if LU != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, s0)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	LV = *(*int32)(unsafe.Add(a, uint32(s1)))
	if 1073741823 < LV {
		goto d2
	}
	LW = LV + -1
	*(*int32)(unsafe.Add(a, uint32(s1))) = LW
	if LW != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, s1)
	a = m.M
d2:
	kI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = kI
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = kI
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = fo
	akl = m.G18
	akm = *(*int32)(unsafe.Add(a, uint32(akl)))
	LX = Fn345(m, akm, b+124, -2147483647, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = LX
	LY = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < LY {
		s2 = LX
		goto ka
	}
	LZ = LY + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = LZ
	if LZ != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
kb:
	akn = *(*int32)(unsafe.Add(a, uint32(b)+200))
	s2 = akn
ka:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	L0 = 229
	if s2 != 0 {
		goto j9
	}
	eB = L0
	eC = kI
	goto h
I:
	eB = 234
	eC = kE
	goto h
dv:
	aeq = m.G1
	aer = *(*int32)(unsafe.Add(a, uint32(aeq)+uint32(_consts[56])))
	qp = Fn344(m, aer)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qp
	if qp == 0 {
		goto d3
	}
	qq = m.Env.PyDict_Contains(m, c, qp)
	a = m.M
	if qq < 0 {
		goto d3
	}
	qr = *(*int32)(unsafe.Add(a, uint32(b)+192))
	F6 = *(*int32)(unsafe.Add(a, uint32(qr)))
	if 1073741823 < F6 {
		goto d4
	}
	F7 = F6 + -1
	*(*int32)(unsafe.Add(a, uint32(qr))) = F7
	if F7 != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, qr)
	a = m.M
d4:
	aes = m.G24
	aet = m.G23
	if qq == 1 {
		goto kc
	}
	bf = aes
kd:
	F8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < F8 {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = F8 + 1
ke:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	if qq != 1 {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	aeu = m.G1
	aev = *(*int32)(unsafe.Add(a, uint32(aeu)+uint32(_consts[57])))
	aew = m.G23
	F9 = 257
	dC = Fn344(m, aev)
	a = m.M
	if dC != 0 {
		goto kf
	}
	cE = 0
	h = l2
	i = cE
	j = ad
	k = e
	g = cE
	l = F9
	n = c
	o = cE
	p = cE
	q = cE
	r = cE
	s = cE
	t = cE
	u = cE
	v = aew
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
j3:
	Xy = m.Env.PyObject_GetAttr(m, fP, yP)
	a = m.M
	nE = Xy
	goto j4
J:
	iP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iP
	Yi = m.G1
	Yj = *(*int32)(unsafe.Add(a, uint32(Yi)+uint32(_consts[58])))
	zZ = Fn344(m, Yj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = zZ
	z0 = 195
	if zZ == iP {
		tC = iP
		goto bn
	}
	Yk = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[4])))
	Yl = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	z2 = *(*int32)(unsafe.Add(a, uint32(Yl)+72))
	if z2 == 0 {
		goto kg
	}
	Ym = m.T0[z2].(func(*base.Module, int32, int32) int32)(m, l4, z1)
	a = m.M
	iQ = Ym
kh:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = iQ
	if iQ == 0 {
		tC = iP
		goto bn
	}
	n2 = 0
	Yo = m.G1
	Yp = *(*int32)(unsafe.Add(a, uint32(Yo)+uint32(_consts[59])))
	z3 = Fn395(m, iQ, Yp, n2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = z3
	if z3 == n2 {
		tC = n2
		goto bn
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	z4 = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < z4 {
		goto d6
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = z5
	if z5 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, n3)
	a = m.M
d6:
	z6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = z6
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Yq = *(*int32)(unsafe.Add(a, uint32(n4)+4))
	Yr = m.G28
	if Yq != Yr {
		iR = -2147483646
		fV = z6
		iS = aB
		goto bt
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(n4)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(n4)+12))
	z7 = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < z7 {
		goto ki
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = z7 + 1
ki:
	z8 = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < z8 {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(n5))) = z8 + 1
kj:
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = n5
	n7 = 3
	n8 = b + 128
	z9 = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < z9 {
		iR = n7
		fV = fU
		iS = n8
		goto bt
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(n6))) = Aa
	if Aa != 0 {
		iR = n7
		fV = fU
		iS = n8
		goto bt
	}
	m.Env.X_Py_Dealloc(m, n6)
	a = m.M
	iR = n7
	fV = fU
	iS = n8
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fV
	Ys = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Ys
	Yt = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Yu = Fn345(m, Yt, iS, iR, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Yu
	Fn325(m, fV)
	a = m.M
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Ab = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < Ab {
		goto d7
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(n9))) = Ac
	if Ac != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, n9)
	a = m.M
d7:
	Ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Ad
	oa = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Ae = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < Ae {
		goto d8
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = Af
	if Af != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
d8:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if bx != 0 {
		goto kk
	}
	bp = 0
	h = l2
	i = bp
	j = ad
	k = e
	g = bp
	l = z0
	n = c
	o = bp
	p = bp
	q = bp
	r = bp
	s = bp
	t = bp
	u = bp
	v = bp
	w = Ad
	x = bp
	y = bp
	z = bp
	A = bp
	B = bp
	C = bp
	D = bp
	E = bF
	F = bG
	G = bH
	H = bI
	I = bA
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
kl:
	zy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = zy
	X5 = m.G5
	if fT == X5 {
		goto km
	}
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	zz = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < zz {
		goto kn
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = zz + 1
kn:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = dq
	X6 = m.G1
	zA = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[60])))
	X7 = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	zB = *(*int32)(unsafe.Add(a, uint32(X7)+72))
	if zB == 0 {
		goto ko
	}
	X8 = m.T0[zB].(func(*base.Module, int32, int32) int32)(m, dr, zA)
	a = m.M
	nS = X8
kp:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = nS
	zC = 0
	if nS == zC {
		goto d9
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Ya = *(*int32)(unsafe.Add(a, uint32(nT)+4))
	Yb = m.G28
	if Ya != Yb {
		iL = -2147483647
		iM = aB
		goto bu
	}
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(nT)+8))
	zD = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < zD {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(nU))) = zD + 1
kq:
	zE = *(*int32)(unsafe.Add(a, uint32(nV)))
	if 1073741823 < zE {
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(nV))) = zE + 1
kr:
	nW = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nV
	nX = 2
	nY = b + 128
	zF = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < zF {
		iL = nX
		iM = nY
		goto bu
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(nW))) = zG
	if zG != 0 {
		iL = nX
		iM = nY
		goto bu
	}
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
	iL = nX
	iM = nY
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fT
	Yc = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Yc
	Yd = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Yd
	Ye = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(Ye)+uint32(_consts[61])))
	if d4 == 0 {
		goto d9
	}
	zH = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < zH {
		goto ks
	}
	*(*int32)(unsafe.Add(a, uint32(d4))) = zH + 1
ks:
	Yf = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Yg = m.Env.PyObject_Vectorcall(m, Yf, iM, iL, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Yg
	Yh = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn325(m, Yh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	zI = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 1073741823 < zI {
		goto ea
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(nZ))) = zJ
	if zJ != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, nZ)
	a = m.M
ea:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	zK = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < zK {
		goto eb
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = zL
	if zL != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
eb:
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	zM = *(*int32)(unsafe.Add(a, uint32(n0)))
	if 1073741823 < zM {
		goto ec
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(n0))) = zN
	if zN != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, n0)
	a = m.M
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	zO = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if zO != 0 {
		bF = fT
		bG = bZ
		bH = dq
		bI = dr
		bA = zO
		goto J
	}
d9:
	eT = 0
	zQ = eT
	zR = zC
	zS = 189
	zT = eT
	zU = eT
	zV = eT
	zW = eT
	zX = eT
	zY = fT
kt:
	bP = 0
	h = l2
	i = zQ
	j = ad
	k = e
	g = zR
	l = zS
	n = c
	o = zT
	p = zU
	q = zV
	r = zW
	s = zX
	t = bP
	u = bP
	v = bP
	w = bP
	x = bP
	y = bP
	z = bP
	A = bP
	B = bP
	C = bP
	D = bP
	E = zY
	F = bZ
	G = dq
	H = dr
	I = bP
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
ed:
	a1 = 0
	h = l2
	i = a1
	j = ad
	k = e
	g = a1
	l = zt
	n = c
	o = a1
	p = a1
	q = a1
	r = a1
	s = zu
	t = a1
	u = a1
	v = a1
	w = a1
	x = a1
	y = a1
	z = a1
	A = a1
	B = a1
	C = a1
	D = a1
	E = a1
	F = zv
	G = zw
	H = zx
	I = a1
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
ee:
	nK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	zj = *(*int32)(unsafe.Add(a, uint32(nK)))
	if 1073741823 < zj {
		goto ef
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(nK))) = zk
	if zk != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, nK)
	a = m.M
ef:
	zl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = zl
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = zl
	zm = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < zm {
		goto ku
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = zm + 1
ku:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bZ
	XZ = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	X0 = m.G28
	if XZ != X0 {
		iJ = -2147483647
		iK = aB
		goto bv
	}
	nL = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nL
	nM = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	zn = *(*int32)(unsafe.Add(a, uint32(nL)))
	if 1073741823 < zn {
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(nL))) = zn + 1
kv:
	zo = *(*int32)(unsafe.Add(a, uint32(nM)))
	if 1073741823 < zo {
		goto kw
	}
	*(*int32)(unsafe.Add(a, uint32(nM))) = zo + 1
kw:
	nN = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = nM
	nO = 2
	nP = b + 128
	zp = *(*int32)(unsafe.Add(a, uint32(nN)))
	if 1073741823 < zp {
		iJ = nO
		iK = nP
		goto bv
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(nN))) = zq
	if zq != 0 {
		iJ = nO
		iK = nP
		goto bv
	}
	m.Env.X_Py_Dealloc(m, nN)
	a = m.M
	iJ = nO
	iK = nP
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l4
	X1 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X1
	nQ = 0
	X2 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	X3 = Fn345(m, X2, iK, iJ, nQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = X3
	X4 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn325(m, X4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = nQ
	nR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	zr = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < zr {
		goto eg
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(nR))) = zs
	if zs != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, nR)
	a = m.M
eg:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if fT != 0 {
		goto kl
	}
	zt = 187
	zu = nQ
	zv = bZ
	zw = dq
	zx = dr
	goto ed
j5:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l4
	zd = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < zd {
		goto kx
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = zd + 1
kx:
	ze = 193
	fS = m.Env.PyDict_New(m)
	a = m.M
	if fS == 0 {
		iN = ze
		iO = fQ
		goto bm
	}
	XU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = XU
	zf = m.G1
	XV = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = XV
	XW = *(*int32)(unsafe.Add(a, uint32(zf)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fS
	iI = 0
	XX = m.Env.PyObject_VectorcallMethod(m, XW, b+128, int32(-2147483645), iI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = XX
	XY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn325(m, XY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iI
	zg = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < zg {
		goto eh
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = zh
	if zh != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
eh:
	nJ = 0
	zi = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if zi != 0 {
		bF = iI
		bG = nJ
		bH = nJ
		bI = nJ
		bA = zi
		goto J
	}
	bj = 0
	tE = bj
	tF = bj
	tG = ze
	tH = bj
	tI = bj
	tJ = bj
	tK = bj
	tL = bj
	tM = bj
	tN = bj
	tO = bj
	tP = bj
	tQ = bj
	tR = bj
	tS = bj
	tT = bj
	tU = bj
	tV = bj
	tW = bj
	tX = iI
	goto dz
j6:
	if yW != 1 {
		goto ky
	}
	yX = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	XF = m.G9
	XG = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(XG)+uint32(_consts[51])))
	if yX == XF {
		goto kz
	}
	XH = m.G33
	if yX != XH {
		goto kA
	}
kz:
	XI = Fn504(m, l4, yY)
	a = m.M
	iy = XI
kB:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iy
	yZ = 0
	if iy == yZ {
		goto kC
	}
	iz = 0
	bF = iz
	bG = iz
	bH = iz
	bI = iz
	bA = iy
	goto J
ky:
	iA = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = XK
	XL = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = XL
	XM = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = XM
	y0 = 185
	XN = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[65])))
	y1 = Fn342(m, XN, b+128, 3)
	a = m.M
	if y1 == 0 {
		iN = y0
		iO = fQ
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = y1
	fR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = fR
	nI = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = XO
	XP = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = XP
	XQ = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = XQ
	y2 = fR
	d1 = fR
	d2 = fR
	d3 = fR
kD:
	XR = *(*int32)(unsafe.Add(a, uint32(b)+200))
	XS = *(*int32)(unsafe.Add(a, uint32(b+128+y2<<2)))
	bO = Fn343(m, XR, XS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bO
	if bO == 0 {
		goto kE
	}
	y3 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	switch y3 {
	case 0:
		goto kF
	case 1:
		goto kG
	case 2:
		goto kH
	default:
		eS = bO
		iB = d1
		iC = d2
		iD = d3
	}
bw:
	za = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < za {
		goto ei
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = zb
	if zb != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
ei:
	XT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	iE = XT
	iF = iB
	iG = iC
	iH = iD
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	zc = iE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = zc
	if iE < 2 {
		y2 = zc
		d1 = iF
		d2 = iG
		d3 = iH
		goto kD
	}
	bZ = iF
	dq = iG
	dr = iH
	goto ee
kA:
	XJ = m.Env.PyObject_GetItem(m, l4, yY)
	a = m.M
	iy = XJ
	goto kB
kC:
	iN = 182
	iO = yZ
	goto bm
kE:
	zt = y0
	zu = 0
	zv = d1
	zw = d2
	zx = d3
	goto ed
kH:
	y8 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if y8 < 1073741824 {
		goto kI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = y3 + 1
	bZ = bO
	dq = d2
	dr = d3
	goto ee
kG:
	y6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if y6 <= 1073741823 {
		goto kJ
	}
	iE = 1
	iF = d1
	iG = bO
	iH = d3
	goto ej
kF:
	y4 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if !(y4 <= 1073741823) {
		iE = 0
		iF = d1
		iG = d2
		iH = bO
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = y4 + 1
	y5 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	eS = y5
	iB = d1
	iC = d2
	iD = y5
	goto bw
kJ:
	*(*int32)(unsafe.Add(a, uint32(bO))) = y6 + 1
	y7 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	eS = y7
	iB = d1
	iC = y7
	iD = d3
	goto bw
kI:
	*(*int32)(unsafe.Add(a, uint32(bO))) = y8 + 1
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	eS = y9
	iB = y9
	iC = d2
	iD = d3
	goto bw
km:
	n1 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = n1
	zP = m.G5
	if n1 != 0 {
		bF = zP
		bG = bZ
		bH = dq
		bI = dr
		bA = n1
		goto J
	}
	eU = 0
	zQ = zy
	zR = eU
	zS = 191
	zT = eU
	zU = eU
	zV = eU
	zW = eU
	zX = eU
	zY = zP
	goto kt
ko:
	X9 = m.Env.PyObject_GetAttr(m, dr, zA)
	a = m.M
	nS = X9
	goto kp
kg:
	Yn = m.Env.PyObject_GetAttr(m, l4, z1)
	a = m.M
	iQ = Yn
	goto kh
kk:
	ob = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ob
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ob
	Yv = m.G5
	if bx != Yv {
		goto kK
	}
	Ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Ag + 16104
	Yw = m.G4
	Yx = *(*int32)(unsafe.Add(a, uint32(Yw)))
	Yy = m.Env.PyErr_Format(m, Yx, Ag+102649, b+96)
	a = m.M
	Yz = m.G5
	Aj = 197
	Ak = Yz
kL:
	bs = 0
	h = l2
	i = ob
	j = ad
	k = e
	g = bs
	l = Aj
	n = c
	o = bs
	p = bs
	q = bs
	r = bs
	s = bs
	t = bs
	u = bs
	v = bs
	w = bs
	x = bs
	y = bs
	z = bs
	A = bs
	B = bs
	C = bs
	D = Ak
	E = bF
	F = bG
	G = bH
	H = bI
	I = bA
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
kM:
	YC = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn325(m, YC)
	a = m.M
	Al = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Al
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = eV
	oc = Al
	bk = eV
	by = eV
	cs = eV
	ct = eV
ek:
	bQ = 0
	YD = *(*int32)(unsafe.Add(a, uint32(b)+196))
	YE = *(*int32)(unsafe.Add(a, uint32(b)+176))
	YF = Fn502(m, oc, YD, b+180, b+192, b+204, YE)
	a = m.M
	switch YF + 1 {
	case 0:
		h = l2
		i = bQ
		j = ad
		k = e
		g = eV
		l = Ai
		n = c
		o = bQ
		p = bQ
		q = bQ
		r = bQ
		s = bQ
		t = bQ
		u = bQ
		v = bQ
		w = bQ
		x = bQ
		y = bQ
		z = bk
		A = by
		B = ct
		C = cs
		D = bx
		E = bF
		F = bG
		G = bH
		H = bI
		I = bA
		J = aD
		K = as
		L = av
		N = ae
		O = aj
		P = am
		Q = al
		R = af
		S = an
		T = ac
		U = ag
		V = ab
		W = f
		X = ah
		Y = ai
		Z = ar
		aa = d
		goto a
	case 1:
		goto kN
	default:
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn325(m, cs)
	a = m.M
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ds
	bR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn325(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ds
	YG = m.G1
	YH = *(*int32)(unsafe.Add(a, uint32(YG)+uint32(_consts[66])))
	dt = Fn344(m, YH)
	a = m.M
	if dt == ds {
		goto dD
	}
	YI = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	YJ = m.G28
	if YI == YJ {
		goto kO
	}
	d6 = dt
	iT = aB
	iU = -2147483647
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	YK = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = YK
	Aq = 0
	YL = Fn345(m, d6, iT, iU, Aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = YL
	YM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn325(m, YM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Aq
	Ar = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < Ar {
		goto el
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = As
	if As != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
el:
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if d7 == 0 {
		goto dD
	}
	YN = m.G23
	if d7 == YN {
		goto em
	}
	YO = m.G24
	if d7 == YO {
		goto em
	}
	YP = m.G5
	if d7 != YP {
		goto kP
	}
em:
	YQ = m.G23
	iV = d7
	Av = base.B2i32(d7 != YQ)
kQ:
	Aw = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < Aw {
		goto en
	}
	Ax = Aw + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = Ax
	if Ax != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
en:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if Av != 0 {
		goto kR
	}
	YS = m.Env.PySet_Add(m, ac, bB)
	a = m.M
	if YS != -1 {
		gc = bk
		gd = by
		goto q
	}
	k7 = ds
	k8 = 199
	goto B
kK:
	YA = m.G1
	YB = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[67])))
	Ah = Fn505(m, bx, 0, YB, b+196, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Ah
	Ai = 197
	if Ah != 0 {
		goto kM
	}
	Aj = Ai
	Ak = bx
	goto kL
kN:
	ph = *(*int32)(unsafe.Add(a, uint32(b)+200))
	CS = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < CS {
		goto eo
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(ph))) = CT
	if CT != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, ph)
	a = m.M
eo:
	pi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = pi
	aaT = m.G1
	aaU = *(*int32)(unsafe.Add(a, uint32(aaT)+uint32(_consts[68])))
	CU = Fn344(m, aaU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = CU
	CV = 224
	if CU == pi {
		goto dS
	}
	aaV = m.G1
	CW = *(*int32)(unsafe.Add(a, uint32(aaV)+uint32(_consts[69])))
	aaW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CX = *(*int32)(unsafe.Add(a, uint32(aaW)+72))
	if CX == 0 {
		goto kS
	}
	aaX = m.T0[CX].(func(*base.Module, int32, int32) int32)(m, d, CW)
	a = m.M
	jp = aaX
kT:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jp
	if jp == 0 {
		goto dS
	}
	CY = 0
	aaZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	CZ = Fn510(m, aaZ, jp, CY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = CZ
	if CZ != 0 {
		goto kU
	}
	bS = 0
	h = l2
	i = bS
	j = ad
	k = e
	g = bS
	l = CV
	n = c
	o = bS
	p = bS
	q = bS
	r = bS
	s = bS
	t = bS
	u = bS
	v = bS
	w = CY
	x = bS
	y = bS
	z = bk
	A = by
	B = ct
	C = cs
	D = bx
	E = bF
	F = bG
	G = bH
	H = bI
	I = bA
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
kO:
	od = *(*int32)(unsafe.Add(a, uint32(dt)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = od
	fW = *(*int32)(unsafe.Add(a, uint32(dt)+8))
	Am = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < Am {
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(od))) = Am + 1
kV:
	An = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < An {
		goto kW
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = An + 1
kW:
	oe = 2
	of = b + 128
	Ao = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < Ao {
		d6 = fW
		iT = of
		iU = oe
		goto bx
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = Ap
	if Ap != 0 {
		d6 = fW
		iT = of
		iU = oe
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
	d6 = fW
	iT = of
	iU = oe
	goto bx
kP:
	At = 0
	Au = m.Env.PyObject_IsTrue(m, d7)
	a = m.M
	if !(At <= Au) {
		fp = 198
		fq = At
		goto l
	}
	YR = *(*int32)(unsafe.Add(a, uint32(b)+204))
	iV = YR
	Av = base.B2i32(Au == 0)
	goto kQ
q:
	aaS = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oc = aaS
	bk = gc
	by = gd
	cs = bB
	ct = bR
	goto ek
kR:
	YT = m.G1
	YU = *(*int32)(unsafe.Add(a, uint32(YT)+uint32(_consts[70])))
	Ay = Fn344(m, YU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Ay
	if Ay == 0 {
		tB = ds
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l4
	Az = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < Az {
		goto kX
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = Az + 1
kX:
	YV = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[71])))
	og = Fn344(m, YW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = og
	if og == 0 {
		tB = ds
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = og
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l4
	YX = m.G1
	YY = *(*int32)(unsafe.Add(a, uint32(YX)+uint32(_consts[4])))
	AA = 0
	YZ = m.Env.PyObject_VectorcallMethod(m, YY, b+128, int32(-2147483645), AA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = YZ
	Fn325(m, l4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = AA
	oh = *(*int32)(unsafe.Add(a, uint32(b)+172))
	AB = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < AB {
		goto ep
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = AC
	if AC != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
ep:
	AD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = AD
	Y0 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if Y0 == 0 {
		k5 = 200
		k6 = AD
		goto C
	}
	oi = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Y1 = *(*int32)(unsafe.Add(a, uint32(oi)+4))
	Y2 = m.G28
	if Y1 == Y2 {
		goto kY
	}
	iW = -2147483646
	fY = 0
	iX = aB
by:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = fY
	Y3 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Y3
	Y4 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Y5 = Fn345(m, Y4, iX, iW, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Y5
	Fn325(m, fY)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(b)+188))
	AI = *(*int32)(unsafe.Add(a, uint32(on)))
	if 1073741823 < AI {
		goto eq
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(on))) = AJ
	if AJ != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, on)
	a = m.M
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	oo = *(*int32)(unsafe.Add(a, uint32(b)+192))
	AK = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < AK {
		goto er
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(oo))) = AL
	if AL != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, oo)
	a = m.M
er:
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iY
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if d8 == iY {
		tB = iY
		goto bo
	}
	Y6 = m.G23
	if d8 == Y6 {
		goto es
	}
	Y7 = m.G24
	if d8 == Y7 {
		goto es
	}
	Y8 = m.G5
	if d8 != Y8 {
		goto kZ
	}
es:
	Y9 = m.G23
	iZ = d8
	AO = base.B2i32(d8 != Y9)
k0:
	AP = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < AP {
		goto et
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = AQ
	if AQ != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
et:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if AO != 0 {
		goto k1
	}
	Zb = m.Env.PySet_Add(m, ac, bB)
	a = m.M
	if Zb != -1 {
		gc = bk
		gd = by
		goto q
	}
	k7 = iY
	k8 = 201
	goto B
kY:
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+8))
	fX = *(*int32)(unsafe.Add(a, uint32(oi)+12))
	AE = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < AE {
		goto k2
	}
	*(*int32)(unsafe.Add(a, uint32(fX))) = AE + 1
k2:
	AF = *(*int32)(unsafe.Add(a, uint32(oj)))
	if 1073741823 < AF {
		goto k3
	}
	*(*int32)(unsafe.Add(a, uint32(oj))) = AF + 1
k3:
	ok = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oj
	ol = 3
	om = b + 128
	AG = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < AG {
		iW = ol
		fY = fX
		iX = om
		goto by
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(ok))) = AH
	if AH != 0 {
		iW = ol
		fY = fX
		iX = om
		goto by
	}
	m.Env.X_Py_Dealloc(m, ok)
	a = m.M
	iW = ol
	fY = fX
	iX = om
	goto by
kZ:
	AM = 0
	AN = m.Env.PyObject_IsTrue(m, d8)
	a = m.M
	if !(AM <= AN) {
		fp = 200
		fq = AM
		goto l
	}
	Za = *(*int32)(unsafe.Add(a, uint32(b)+204))
	iZ = Za
	AO = base.B2i32(AN == 0)
	goto k0
k1:
	op = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = op
	Zc = m.G1
	Zd = *(*int32)(unsafe.Add(a, uint32(Zc)+uint32(_consts[72])))
	fZ = Fn344(m, Zd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = fZ
	if fZ == op {
		Nc = op
		goto dE
	}
	Ze = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	Zf = m.G28
	if Ze != Zf {
		i0 = -2147483647
		i1 = aB
		goto bz
	}
	oq = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oq
	or = *(*int32)(unsafe.Add(a, uint32(fZ)+8))
	AR = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < AR {
		goto k4
	}
	*(*int32)(unsafe.Add(a, uint32(oq))) = AR + 1
k4:
	AS = *(*int32)(unsafe.Add(a, uint32(or)))
	if 1073741823 < AS {
		goto k5
	}
	*(*int32)(unsafe.Add(a, uint32(or))) = AS + 1
k5:
	os = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = or
	ot = 2
	ou = b + 128
	AT = *(*int32)(unsafe.Add(a, uint32(os)))
	if 1073741823 < AT {
		i0 = ot
		i1 = ou
		goto bz
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(os))) = AU
	if AU != 0 {
		i0 = ot
		i1 = ou
		goto bz
	}
	m.Env.X_Py_Dealloc(m, os)
	a = m.M
	i0 = ot
	i1 = ou
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	Zg = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Zg
	Zh = *(*int32)(unsafe.Add(a, uint32(b)+188))
	AV = 0
	Zi = Fn345(m, Zh, i1, i0, AV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Zi
	Zj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn325(m, Zj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = AV
	ov = *(*int32)(unsafe.Add(a, uint32(b)+188))
	AW = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < AW {
		goto eu
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(ov))) = AX
	if AX != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, ov)
	a = m.M
eu:
	ow = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ow
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if d9 == ow {
		Nc = ow
		goto dE
	}
	Zk = m.G23
	if d9 == Zk {
		goto ev
	}
	Zl = m.G24
	if d9 == Zl {
		goto ev
	}
	Zm = m.G5
	if d9 != Zm {
		goto k6
	}
ev:
	Zn = m.G23
	A0 = base.B2i32(d9 != Zn)
	i2 = d9
k7:
	A1 = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < A1 {
		goto ew
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = A2
	if A2 != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
ew:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if A0 != 0 {
		goto k8
	}
	ox = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ox
	Zp = m.G1
	Zq = *(*int32)(unsafe.Add(a, uint32(Zp)+uint32(_consts[73])))
	f0 = Fn344(m, Zq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f0
	if f0 == ox {
		Nb = ox
		goto dF
	}
	Zr = *(*int32)(unsafe.Add(a, uint32(f0)+4))
	Zs = m.G28
	if Zr != Zs {
		i3 = -2147483646
		i4 = aB
		goto bA
	}
	oy = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = oy
	oz = *(*int32)(unsafe.Add(a, uint32(f0)+8))
	A3 = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < A3 {
		goto k9
	}
	*(*int32)(unsafe.Add(a, uint32(oy))) = A3 + 1
k9:
	A4 = *(*int32)(unsafe.Add(a, uint32(oz)))
	if 1073741823 < A4 {
		goto la
	}
	*(*int32)(unsafe.Add(a, uint32(oz))) = A4 + 1
la:
	oA = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oz
	oB = 3
	oC = b + 128
	A5 = *(*int32)(unsafe.Add(a, uint32(oA)))
	if 1073741823 < A5 {
		i3 = oB
		i4 = oC
		goto bA
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(oA))) = A6
	if A6 != 0 {
		i3 = oB
		i4 = oC
		goto bA
	}
	m.Env.X_Py_Dealloc(m, oA)
	a = m.M
	i3 = oB
	i4 = oC
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	Zt = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Zt
	Zu = *(*int32)(unsafe.Add(a, uint32(b)+192))
	A7 = 0
	Zv = Fn345(m, Zu, i4, i3, A7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Zv
	Zw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn325(m, Zw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = A7
	oD = *(*int32)(unsafe.Add(a, uint32(b)+192))
	A8 = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < A8 {
		goto ex
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = A9
	if A9 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, oD)
	a = m.M
ex:
	i5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i5
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if i6 == i5 {
		Nb = i5
		goto dF
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < Ba {
		goto ey
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = Bb
	if Bb != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = l4
	Bc = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < Bc {
		goto lb
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = Bc + 1
lb:
	Zx = m.G1
	Zy = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[71])))
	oE = Fn344(m, Zy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = oE
	if oE != 0 {
		goto lc
	}
	k5 = 204
	k6 = i5
	goto C
k6:
	AY = 0
	AZ = m.Env.PyObject_IsTrue(m, d9)
	a = m.M
	if !(AY <= AZ) {
		fp = 202
		fq = AY
		goto l
	}
	Zo = *(*int32)(unsafe.Add(a, uint32(b)+204))
	A0 = base.B2i32(AZ == 0)
	i2 = Zo
	goto k7
K:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	gc = jn
	gd = jo
	goto q
ez:
	jn = CQ
	jo = CR
	goto K
eA:
	m.Env.X_Py_Dealloc(m, CO)
	a = m.M
	CQ = CN
	CR = CP
	goto ez
k8:
	o9 = 0
	Cu = m.Env.PySequence_Contains(m, l4, bB)
	a = m.M
	if Cu < o9 {
		goto dP
	}
	if Cu != 0 {
		gc = bk
		gd = by
		goto q
	}
	aaC = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(aaC)+uint32(_consts[74])))
	aaD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Cw = *(*int32)(unsafe.Add(a, uint32(aaD)+72))
	if Cw == 0 {
		goto ld
	}
	aaE = m.T0[Cw].(func(*base.Module, int32, int32) int32)(m, d, Cv)
	a = m.M
	cy = aaE
le:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cy
	if cy == 0 {
		goto dP
	}
	aaG = m.G23
	if cy == aaG {
		goto eB
	}
	aaH = m.G24
	if cy == aaH {
		goto eB
	}
	aaI = m.G5
	if cy != aaI {
		goto lf
	}
eB:
	aaJ = m.G23
	Cz = base.B2i32(cy != aaJ)
	jk = cy
lg:
	CA = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < CA {
		goto eC
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = CB
	if CB != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if Cz != 0 {
		gc = bk
		gd = by
		goto q
	}
	aaL = m.G1
	aaM = *(*int32)(unsafe.Add(a, uint32(aaL)+uint32(_consts[75])))
	f9 = Fn344(m, aaM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f9
	if f9 == 0 {
		Ms = o9
		goto dQ
	}
	aaN = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	aaO = m.G28
	if aaN == aaO {
		goto lh
	}
	jl = -2147483648
	gb = 0
	jm = aB
bB:
	CG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = CG
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gb
	aaP = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aaQ = Fn345(m, aaP, jm, jl, CG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aaQ
	Fn325(m, gb)
	a = m.M
	pe = *(*int32)(unsafe.Add(a, uint32(b)+192))
	CH = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < CH {
		goto eD
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = CI
	if CI != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
eD:
	pf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pf
	CJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if CJ == pf {
		Ms = pf
		goto dQ
	}
	CK = 0
	aaR = m.Env.PyDict_SetItem(m, f, bB, CJ)
	a = m.M
	if CK <= aaR {
		goto li
	}
	fp = 222
	fq = CK
	goto l
lc:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = oE
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	Zz = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Zz
	ZA = m.G1
	ZB = *(*int32)(unsafe.Add(a, uint32(ZA)+uint32(_consts[4])))
	Bd = 0
	ZC = m.Env.PyObject_VectorcallMethod(m, ZB, b+128, int32(-2147483645), Bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ZC
	ZD = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn325(m, ZD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Bd
	oF = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Be = *(*int32)(unsafe.Add(a, uint32(oF)))
	if 1073741823 < Be {
		goto eE
	}
	Bf = Be + -1
	*(*int32)(unsafe.Add(a, uint32(oF))) = Bf
	if Bf != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, oF)
	a = m.M
eE:
	Bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Bg
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if b6 == 0 {
		fp = 204
		fq = Bg
		goto l
	}
	Fn325(m, by)
	a = m.M
	i7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = i7
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = i7
	ZE = m.G1
	ZF = *(*int32)(unsafe.Add(a, uint32(ZE)+uint32(_consts[76])))
	cu = Fn344(m, ZF)
	a = m.M
	if cu == i7 {
		k4 = i7
		goto D
	}
	oG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = oG
	ZG = m.G1
	ZH = *(*int32)(unsafe.Add(a, uint32(ZG)+uint32(_consts[77])))
	cv = Fn344(m, ZH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cv
	if cv == oG {
		MJ = oG
		goto dJ
	}
	ZI = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	ZJ = m.G28
	if ZI == ZJ {
		goto lj
	}
	oI = 0
	f1 = cv
	Bl = aB
	Bm = -2147483647
lk:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = oI
	Bn = 0
	ZK = Fn345(m, f1, Bl, Bm, Bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ZK
	Fn325(m, oI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Bn
	Bo = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < Bo {
		goto eF
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = Bp
	if Bp != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
eF:
	oJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = oJ
	ZL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ZL == oJ {
		MJ = oJ
		goto dJ
	}
	ZM = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	ZN = m.G28
	if ZM == ZN {
		goto ll
	}
	i9 = -2147483647
	ea = cu
	ja = aB
bC:
	ZO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ZO
	ZP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ZP
	Bu = 0
	ZQ = Fn345(m, ea, ja, i9, Bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ZQ
	ZR = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn325(m, ZR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Bu
	oN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Bv = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < Bv {
		goto eG
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(oN))) = Bw
	if Bw != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, oN)
	a = m.M
eG:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	Bx = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < Bx {
		goto eH
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = By
	if By != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
eH:
	jb = 0
	eb = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if eb == jb {
		k4 = jb
		goto D
	}
	ZS = m.G23
	if eb == ZS {
		goto eI
	}
	ZT = m.G24
	if eb == ZT {
		goto eI
	}
	ZU = m.G5
	if eb != ZU {
		goto lm
	}
eI:
	ZV = m.G23
	BB = base.B2i32(eb != ZV)
	jc = eb
ln:
	BC = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < BC {
		goto eJ
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = BD
	if BD != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
eJ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	if BB != 0 {
		goto lo
	}
	ZX = m.G1
	ZY = *(*int32)(unsafe.Add(a, uint32(ZX)+uint32(_consts[78])))
	f3 = Fn344(m, ZY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f3
	if f3 == 0 {
		k4 = jb
		goto D
	}
	ZZ = *(*int32)(unsafe.Add(a, uint32(f3)+4))
	Z0 = m.G28
	if ZZ == Z0 {
		goto lp
	}
	jd = -2147483647
	f5 = 0
	je = aB
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = f5
	Z1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Z2 = Fn345(m, Z1, je, jd, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Z2
	Fn325(m, f5)
	a = m.M
	oS = *(*int32)(unsafe.Add(a, uint32(b)+172))
	BI = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < BI {
		goto eK
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(oS))) = BJ
	if BJ != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
eK:
	BK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = BK
	BL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if BL != 0 {
		cx = BL
		goto eL
	}
	b7 = 0
	MY = b7
	MZ = b7
	M0 = 205
	M1 = b7
	M2 = b7
	M3 = b7
	M4 = b7
	M5 = b7
	M6 = b7
	M7 = b7
	M8 = b7
	M9 = BK
	goto dG
lj:
	i8 = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	oH = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	Bh = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < Bh {
		goto lq
	}
	*(*int32)(unsafe.Add(a, uint32(oH))) = Bh + 1
lq:
	Bi = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < Bi {
		goto lr
	}
	*(*int32)(unsafe.Add(a, uint32(i8))) = Bi + 1
lr:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i8
	Bj = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < Bj {
		goto eM
	}
	Bk = Bj + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = Bk
	if Bk != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
eM:
	oI = oH
	f1 = i8
	Bl = b + 128
	Bm = 2
	goto lk
ll:
	oK = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = oK
	f2 = *(*int32)(unsafe.Add(a, uint32(cu)+8))
	Bq = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < Bq {
		goto ls
	}
	*(*int32)(unsafe.Add(a, uint32(oK))) = Bq + 1
ls:
	Br = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < Br {
		goto lt
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = Br + 1
lt:
	oL = 2
	oM = b + 128
	Bs = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < Bs {
		i9 = oL
		ea = f2
		ja = oM
		goto bC
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = Bt
	if Bt != 0 {
		i9 = oL
		ea = f2
		ja = oM
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	i9 = oL
	ea = f2
	ja = oM
	goto bC
lm:
	Bz = 0
	BA = m.Env.PyObject_IsTrue(m, eb)
	a = m.M
	if !(Bz <= BA) {
		cw = 0
		MN = cw
		MO = cw
		MP = 205
		MQ = cw
		MR = cw
		MS = cw
		MT = cw
		MU = cw
		MV = cw
		MW = cw
		MX = Bz
		goto dH
	}
	ZW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	BB = base.B2i32(BA == 0)
	jc = ZW
	goto ln
eL:
	jf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jf
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = cx
	Fn325(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = jf
	du = Fn506(m, aD, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = du
	if du != 0 {
		goto lu
	}
	k2 = 207
	k3 = jf
	goto E
lo:
	oT = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = oT
	if oT == 0 {
		k4 = jb
		goto D
	}
	BM = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < BM {
		oU = oT
		goto lv
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = BM + 1
	Z3 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	oU = Z3
lv:
	*(*int32)(unsafe.Add(a, uint32(oU)+16)) = bR
	cx = oU
	goto eL
lp:
	oO = *(*int32)(unsafe.Add(a, uint32(f3)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	BE = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < BE {
		goto lw
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = BE + 1
lw:
	BF = *(*int32)(unsafe.Add(a, uint32(oO)))
	if 1073741823 < BF {
		goto lx
	}
	*(*int32)(unsafe.Add(a, uint32(oO))) = BF + 1
lx:
	oP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = oO
	oQ = 2
	oR = b + 128
	BG = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < BG {
		jd = oQ
		f5 = f4
		je = oR
		goto bD
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(oP))) = BH
	if BH != 0 {
		jd = oQ
		f5 = f4
		je = oR
		goto bD
	}
	m.Env.X_Py_Dealloc(m, oP)
	a = m.M
	jd = oQ
	f5 = f4
	je = oR
	goto bD
lu:
	Z4 = m.G23
	if du == Z4 {
		goto eN
	}
	Z5 = m.G24
	if du == Z5 {
		goto eN
	}
	Z6 = m.G5
	if du != Z6 {
		goto ly
	}
eN:
	Z7 = m.G23
	jg = du
	BP = base.B2i32(du != Z7)
lz:
	BQ = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < BQ {
		goto eO
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = BR
	if BR != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
eO:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	if BP != 0 {
		goto bE
	}
	Z9 = m.G1
	aaa = *(*int32)(unsafe.Add(a, uint32(Z9)+uint32(_consts[79])))
	oV = Fn344(m, aaa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oV
	if oV == 0 {
		Mv = jf
		goto dL
	}
	oW = 0
	BS = Fn507(m, bR, oV)
	a = m.M
	if BS < oW {
		Mv = oW
		goto dL
	}
	oX = *(*int32)(unsafe.Add(a, uint32(b)+204))
	BT = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < BT {
		goto eP
	}
	BU = BT + -1
	*(*int32)(unsafe.Add(a, uint32(oX))) = BU
	if BU != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, oX)
	a = m.M
eP:
	BV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = BV
	if BS == BV {
		goto bE
	}
	oY = Fn508(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = oY
	if oY == 0 {
		goto dM
	}
	BW = Fn509(m, oY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = BW
	if BW == 0 {
		goto dM
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	BX = *(*int32)(unsafe.Add(a, uint32(oZ)))
	if 1073741823 < BX {
		goto eQ
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(oZ))) = BY
	if BY != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, oZ)
	a = m.M
eQ:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	aab = m.G23
	eW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if aab == eW {
		goto eR
	}
	aac = m.G24
	if eW == aac {
		goto eR
	}
	aad = m.G5
	if eW != aad {
		goto lA
	}
eR:
	aae = m.G23
	jh = eW
	B1 = base.B2i32(eW != aae)
lB:
	B2 = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < B2 {
		goto eS
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = B3
	if B3 != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
eS:
	B4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = B4
	if B1 == B4 {
		goto bE
	}
	aag = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oc = aag
	bk = cx
	by = b6
	cs = bB
	ct = bR
	goto ek
ly:
	BN = 0
	BO = m.Env.PyObject_IsTrue(m, du)
	a = m.M
	if !(BN <= BO) {
		tz = 207
		tA = BN
		goto bp
	}
	Z8 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	jg = Z8
	BP = base.B2i32(BO == 0)
	goto lz
bE:
	o0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o0
	aah = m.G1
	aai = *(*int32)(unsafe.Add(a, uint32(aah)+uint32(_consts[80])))
	f6 = Fn344(m, aai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = f6
	if f6 == o0 {
		goto dN
	}
	aaj = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(aaj)+uint32(_consts[81])))
	aak = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	B6 = *(*int32)(unsafe.Add(a, uint32(aak)+72))
	if B6 == 0 {
		goto lC
	}
	aal = m.T0[B6].(func(*base.Module, int32, int32) int32)(m, f6, B5)
	a = m.M
	b8 = aal
lD:
	if b8 == 0 {
		goto dN
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	B7 = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < B7 {
		goto eT
	}
	B8 = B7 + -1
	*(*int32)(unsafe.Add(a, uint32(o1))) = B8
	if B8 != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, o1)
	a = m.M
eT:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae
	B9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < B9 {
		Ca = ae
		goto lE
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = B9 + 1
	aan = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Ca = aan
lE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ca
	o2 = 0
	aao = m.G1
	aap = *(*int32)(unsafe.Add(a, uint32(aao)+uint32(_consts[37])))
	aaq = m.Env.PyObject_VectorcallMethod(m, aap, b+128, int32(-2147483646), o2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aaq
	aar = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn325(m, aar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = o2
	aas = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aas != 0 {
		goto lF
	}
	Cp = b8
	Cq = 218
lG:
	b0 = 0
	k9 = b0
	la = Cp
	lb = Cq
	lc = o2
	ld = b0
	le = b0
	lf = b0
	lg = b0
	lh = b0
	li = b0
	lj = b0
	lk = b0
	ll = b0
	lm = b0
	ln = cx
	lo = b6
	goto A
lA:
	BZ = 0
	B0 = m.Env.PyObject_IsTrue(m, eW)
	a = m.M
	if !(BZ <= B0) {
		tz = 210
		tA = BZ
		goto bp
	}
	aaf = *(*int32)(unsafe.Add(a, uint32(b)+188))
	jh = aaf
	B1 = base.B2i32(B0 == 0)
	goto lB
lC:
	aam = m.Env.PyObject_GetAttr(m, f6, B5)
	a = m.M
	b8 = aam
	goto lD
lH:
	Cr = 0
	aaB = m.Env.PyDict_SetItem(m, c, bB, Cn)
	a = m.M
	if Cr <= aaB {
		goto lI
	}
	tz = 214
	tA = Cr
	goto bp
lF:
	aat = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aau = m.G28
	if aat == aau {
		goto lJ
	}
	dv = b8
	ji = h0
	jj = -2147483648
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	aav = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aav
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	aaw = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aaw
	aax = m.G1
	f8 = *(*int32)(unsafe.Add(a, uint32(aax)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = f8
	if f8 != 0 {
		goto lK
	}
	Co = dv
lL:
	Cp = Co
	Cq = 214
	goto lG
lJ:
	o3 = *(*int32)(unsafe.Add(a, uint32(b8)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = o3
	f7 = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	Cb = *(*int32)(unsafe.Add(a, uint32(o3)))
	if 1073741823 < Cb {
		goto lM
	}
	*(*int32)(unsafe.Add(a, uint32(o3))) = Cb + 1
lM:
	Cc = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < Cc {
		goto lN
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = Cc + 1
lN:
	o4 = 1
	o5 = b + 128
	Cd = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Cd {
		dv = f7
		ji = o5
		jj = o4
		goto bF
	}
	Ce = Cd + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Ce
	if Ce != 0 {
		dv = f7
		ji = o5
		jj = o4
		goto bF
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
	dv = f7
	ji = o5
	jj = o4
	goto bF
lK:
	Cf = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < Cf {
		Cg = f8
		goto lO
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = Cf + 1
	aay = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Cg = aay
lO:
	aaz = m.Env.PyObject_Vectorcall(m, dv, ji, jj, Cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aaz
	aaA = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn325(m, aaA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Ch = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < Ch {
		goto eU
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(o6))) = Ci
	if Ci != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Cj = *(*int32)(unsafe.Add(a, uint32(o7)))
	if 1073741823 < Cj {
		goto eV
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(o7))) = Ck
	if Ck != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, o7)
	a = m.M
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	Cl = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < Cl {
		goto eW
	}
	Cm = Cl + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = Cm
	if Cm != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
eW:
	Cn = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if Cn != 0 {
		goto lH
	}
	Co = 0
	goto lL
lI:
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Cs = *(*int32)(unsafe.Add(a, uint32(o8)))
	if 1073741823 < Cs {
		CQ = cx
		CR = b6
		goto ez
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(o8))) = Ct
	if Ct == 0 {
		CN = cx
		CO = o8
		CP = b6
		goto eA
	}
	jn = cx
	jo = b6
	goto K
ld:
	aaF = m.Env.PyObject_GetAttr(m, d, Cv)
	a = m.M
	cy = aaF
	goto le
lf:
	Cx = 0
	Cy = m.Env.PyObject_IsTrue(m, cy)
	a = m.M
	if !(Cx <= Cy) {
		fp = 221
		fq = Cx
		goto l
	}
	aaK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Cz = base.B2i32(Cy == 0)
	jk = aaK
	goto lg
lh:
	pa = *(*int32)(unsafe.Add(a, uint32(f9)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	CC = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < CC {
		goto lP
	}
	*(*int32)(unsafe.Add(a, uint32(ga))) = CC + 1
lP:
	CD = *(*int32)(unsafe.Add(a, uint32(pa)))
	if 1073741823 < CD {
		goto lQ
	}
	*(*int32)(unsafe.Add(a, uint32(pa))) = CD + 1
lQ:
	pb = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pa
	pc = 1
	pd = b + 128
	CE = *(*int32)(unsafe.Add(a, uint32(pb)))
	if 1073741823 < CE {
		jl = pc
		gb = ga
		jm = pd
		goto bB
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(pb))) = CF
	if CF != 0 {
		jl = pc
		gb = ga
		jm = pd
		goto bB
	}
	m.Env.X_Py_Dealloc(m, pb)
	a = m.M
	jl = pc
	gb = ga
	jm = pd
	goto bB
li:
	pg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	CL = *(*int32)(unsafe.Add(a, uint32(pg)))
	if 1073741823 < CL {
		jn = bk
		jo = by
		goto K
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(pg))) = CM
	if CM != 0 {
		jn = bk
		jo = by
		goto K
	}
	CN = bk
	CO = pg
	CP = by
	goto eA
kS:
	aaY = m.Env.PyObject_GetAttr(m, d, CW)
	a = m.M
	jp = aaY
	goto kT
kU:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+200))
	C0 = *(*int32)(unsafe.Add(a, uint32(pj)))
	if 1073741823 < C0 {
		goto eX
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(pj))) = C1
	if C1 != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, pj)
	a = m.M
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	pk = *(*int32)(unsafe.Add(a, uint32(b)+188))
	C2 = *(*int32)(unsafe.Add(a, uint32(pk)))
	if 1073741823 < C2 {
		goto eY
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(pk))) = C3
	if C3 != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, pk)
	a = m.M
eY:
	pl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa0 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	C4 = *(*int32)(unsafe.Add(a, uint32(pl)))
	if 1073741823 < C4 {
		goto eZ
	}
	C5 = C4 + -1
	*(*int32)(unsafe.Add(a, uint32(pl))) = C5
	if C5 != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, pl)
	a = m.M
eZ:
	pm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = pm
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = pm
	aa1 = m.G5
	if l4 != aa1 {
		goto lR
	}
	C6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C6 + 16104
	aa2 = m.G4
	aa3 = *(*int32)(unsafe.Add(a, uint32(aa2)))
	aa4 = m.Env.PyErr_Format(m, aa3, C6+102649, b+112)
	a = m.M
	C9 = 225
lS:
	dw = 0
	Mi = pm
	Mj = dw
	Mk = C9
	Ml = dw
	Mm = dw
	Mn = dw
	Mo = dw
	Mp = dw
	Mq = dw
	Mr = dw
	goto dR
lT:
	aa7 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn325(m, aa7)
	a = m.M
	Da = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Da
	ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ge
	jq = ge
	bC = ge
	jr = by
	Db = Da
	eX = ge
lU:
	cz = 0
	aa8 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aa9 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aba = Fn502(m, Db, aa8, b+196, b+188, b+200, aa9)
	a = m.M
	switch aba + 1 {
	case 0:
		h = l2
		i = cz
		j = ad
		k = e
		g = ge
		l = C8
		n = c
		o = cz
		p = cz
		q = cz
		r = cz
		s = cz
		t = cz
		u = cz
		v = cz
		w = bC
		x = eX
		y = jq
		z = bk
		A = jr
		B = ct
		C = cs
		D = bx
		E = bF
		F = bG
		G = bH
		H = bI
		I = bA
		J = aD
		K = as
		L = av
		N = ae
		O = aj
		P = am
		Q = al
		R = af
		S = an
		T = ac
		U = ag
		V = ab
		W = f
		X = ah
		Y = ai
		Z = ar
		aa = d
		goto a
	case 1:
		goto lV
	default:
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn325(m, jq)
	a = m.M
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = js
	ec = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn325(m, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = js
	Dc = Fn511(m, ak, ac)
	a = m.M
	if Dc < js {
		goto dT
	}
	if Dc != 0 {
		goto lW
	}
	pn = m.G24
	Dd = *(*int32)(unsafe.Add(a, uint32(pn)))
	if Dd < 1073741824 {
		Dj = Dd
		po = pn
		goto e0
	}
	bJ = pn
e1:
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gf
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bJ
	Fn325(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gf
	abi = m.G1
	abj = *(*int32)(unsafe.Add(a, uint32(abi)+uint32(_consts[83])))
	pp = Fn344(m, abj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = pp
	if pp != 0 {
		goto lX
	}
	eB = 227
	eC = gf
	goto h
lR:
	aa5 = m.G1
	aa6 = *(*int32)(unsafe.Add(a, uint32(aa5)+uint32(_consts[67])))
	C7 = Fn505(m, l4, 0, aa6, b+180, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = C7
	C8 = 225
	if C7 != 0 {
		goto lT
	}
	C9 = C8
	goto lS
m:
	aep = *(*int32)(unsafe.Add(a, uint32(b)+192))
	jq = ak
	bC = e3
	jr = ec
	Db = aep
	eX = bJ
	goto lU
bG:
	pG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = pG
	acB = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(acB)+uint32(_consts[72])))
	gl = Fn344(m, acC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gl
	if gl == pG {
		jR = pG
		goto L
	}
	acD = *(*int32)(unsafe.Add(a, uint32(gl)+4))
	acE = m.G28
	if acD == acE {
		goto lY
	}
	gn = 0
	jE = -2147483647
	jF = aB
bH:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gn
	acF = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Ep = 0
	acG = Fn345(m, acF, jF, jE, Ep)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = acG
	Fn325(m, gn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Ep
	pL = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Eq = *(*int32)(unsafe.Add(a, uint32(pL)))
	if 1073741823 < Eq {
		goto e2
	}
	Er = Eq + -1
	*(*int32)(unsafe.Add(a, uint32(pL))) = Er
	if Er != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, pL)
	a = m.M
e2:
	pM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pM
	eg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if eg == pM {
		jR = pM
		goto L
	}
	acH = m.G23
	if eg == acH {
		goto e3
	}
	acI = m.G24
	if eg == acI {
		goto e3
	}
	acJ = m.G5
	if eg != acJ {
		goto lZ
	}
e3:
	acK = m.G23
	jG = eg
	Eu = base.B2i32(eg != acK)
l0:
	Ev = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < Ev {
		goto e4
	}
	Ew = Ev + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = Ew
	if Ew != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
e4:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if Eu != 0 {
		e3 = bC
		goto m
	}
	Ex = 0
	Ey = m.Env.PySequence_Contains(m, bx, ak)
	a = m.M
	if Ey < Ex {
		jR = Ex
		goto L
	}
	if Ey != 0 {
		e3 = bC
		goto m
	}
	acM = m.G23
	if bJ == acM {
		goto l1
	}
	acN = m.G24
	if bJ != acN {
		goto l2
	}
l1:
	acO = m.G23
	EA = base.B2i32(bJ == acO)
l3:
	if EA == 0 {
		e3 = bC
		goto m
	}
	EB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = EB
	acP = m.G1
	acQ = *(*int32)(unsafe.Add(a, uint32(acP)+uint32(_consts[73])))
	cD = Fn344(m, acQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cD
	if cD != 0 {
		goto l4
	}
	eB = 237
	eC = EB
	goto h
e5:
	if D3 == 0 {
		goto bG
	}
	act = m.G1
	acu = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[75])))
	cC = Fn344(m, acu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cC
	if cC != 0 {
		goto l5
	}
	eB = 235
	eC = pB
	goto h
lV:
	pC = *(*int32)(unsafe.Add(a, uint32(b)+192))
	D1 = *(*int32)(unsafe.Add(a, uint32(pC)))
	if 1073741823 < D1 {
		goto e6
	}
	D2 = D1 + -1
	*(*int32)(unsafe.Add(a, uint32(pC))) = D2
	if D2 != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, pC)
	a = m.M
e6:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	a2 = bC
	a3 = eX
	a4 = jq
	a5 = bk
	a6 = jr
	a7 = ct
	a8 = cs
	a9 = bx
	ba = bF
	bb = bG
	bc = bH
	bd = bI
	be = bA
	goto dv
e0:
	*(*int32)(unsafe.Add(a, uint32(po))) = Dj + 1
	bJ = po
	goto e1
lW:
	dx = Fn506(m, aD, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = dx
	if dx == 0 {
		goto dT
	}
	abb = m.G23
	if dx == abb {
		goto e7
	}
	abc = m.G24
	if dx == abc {
		goto e7
	}
	abd = m.G5
	if dx != abd {
		goto l6
	}
e7:
	abe = m.G23
	jt = dx
	Df = base.B2i32(dx != abe)
l7:
	Dg = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < Dg {
		goto e8
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = Dh
	if Dh != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
e8:
	abg = m.G24
	abh = m.G23
	if Df != 0 {
		goto l8
	}
	ju = abg
l9:
	Di = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < Di {
		bJ = ju
		goto e1
	}
	Dj = Di
	po = ju
	goto e0
l6:
	De = m.Env.PyObject_IsTrue(m, dx)
	a = m.M
	if !(0 <= De) {
		b9 = 0
		tm = b9
		tn = b9
		to = 226
		tp = b9
		tq = b9
		tr = b9
		ts = b9
		tt = b9
		tu = b9
		tv = b9
		tw = b9
		tx = bC
		ty = eX
		goto bq
	}
	abf = *(*int32)(unsafe.Add(a, uint32(b)+188))
	jt = abf
	Df = base.B2i32(De == 0)
	goto l7
l8:
	ju = abh
	goto l9
lX:
	Dk = m.Env.PyObject_IsInstance(m, ec, pp)
	a = m.M
	if Dk == -1 {
		dy = 0
		tc = dy
		td = dy
		te = 227
		tf = dy
		tg = dy
		th = dy
		ti = dy
		tj = dy
		tk = dy
		tl = gf
		goto br
	}
	pq = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Dl = *(*int32)(unsafe.Add(a, uint32(pq)))
	if 1073741823 < Dl {
		goto e9
	}
	Dm = Dl + -1
	*(*int32)(unsafe.Add(a, uint32(pq))) = Dm
	if Dm != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, pq)
	a = m.M
e9:
	Dn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Dn
	if Dk == Dn {
		goto ma
	}
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eY
	abk = m.G1
	abl = *(*int32)(unsafe.Add(a, uint32(abk)+uint32(_consts[84])))
	dz = Fn344(m, abl)
	a = m.M
	if dz == eY {
		goto dV
	}
	abm = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	abn = m.G28
	if abm == abn {
		goto mb
	}
	jv = aB
	ed = dz
	jw = -2147483647
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	abo = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = abo
	Ds = 0
	abp = Fn345(m, ed, jv, jw, Ds)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = abp
	abq = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn325(m, abq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Ds
	Dt = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < Dt {
		goto fa
	}
	Du = Dt + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = Du
	if Du != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
fa:
	ee = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ee == 0 {
		goto dV
	}
	abr = m.G23
	if ee == abr {
		goto fb
	}
	abs = m.G24
	if ee == abs {
		goto fb
	}
	abt = m.G5
	if ee != abt {
		goto mc
	}
fb:
	abu = m.G23
	jx = ee
	Dw = base.B2i32(ee != abu)
md:
	Dx = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < Dx {
		goto fc
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = Dy
	if Dy != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
fc:
	Dz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Dz
	if Dw == Dz {
		goto me
	}
	pu = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	abw = m.G11
	if pu != abw {
		goto mf
	}
	DA = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < DA {
		goto mg
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = DA + 1
mg:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ak
mh:
	DB = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < DB {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = DB + 1
mi:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
mj:
	DD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < DD {
		goto mk
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = DD + 1
mk:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ak
	kF = ak
	goto dZ
ma:
	ab7 = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(ab7)+uint32(_consts[74])))
	ab8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	DG = *(*int32)(unsafe.Add(a, uint32(ab8)+72))
	if DG == 0 {
		goto ml
	}
	ab9 = m.T0[DG].(func(*base.Module, int32, int32) int32)(m, d, DF)
	a = m.M
	cA = ab9
mm:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cA
	if cA == 0 {
		kE = gf
		goto I
	}
	acb = m.G23
	if cA == acb {
		goto fd
	}
	acc = m.G24
	if cA == acc {
		goto fd
	}
	acd = m.G5
	if cA != acd {
		goto mn
	}
fd:
	ace = m.G23
	jA = cA
	DJ = base.B2i32(cA != ace)
mo:
	DK = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < DK {
		goto fe
	}
	DL = DK + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = DL
	if DL != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if DJ != 0 {
		goto bG
	}
	px = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = px
	acg = m.G1
	ach = *(*int32)(unsafe.Add(a, uint32(acg)+uint32(_consts[84])))
	dA = Fn344(m, ach)
	a = m.M
	if dA == px {
		kE = px
		goto I
	}
	aci = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	acj = m.G28
	if aci == acj {
		goto mp
	}
	gi = dA
	pA = 0
	DQ = aB
	DR = -2147483647
mq:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = pA
	DS = 0
	ack = Fn345(m, gi, DQ, DR, DS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ack
	Fn325(m, pA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = DS
	DT = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < DT {
		goto ff
	}
	DU = DT + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = DU
	if DU != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
ff:
	pB = 0
	ef = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ef == pB {
		kE = pB
		goto I
	}
	acl = m.G23
	if ef == acl {
		goto fg
	}
	acm = m.G24
	if ef == acm {
		goto fg
	}
	acn = m.G5
	if ef != acn {
		goto mr
	}
fg:
	aco = m.G23
	jB = ef
	DX = base.B2i32(ef != aco)
ms:
	DY = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < DY {
		goto fh
	}
	DZ = DY + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = DZ
	if DZ != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if DX != 0 {
		goto bG
	}
	acq = m.G23
	if bJ == acq {
		goto mt
	}
	acr = m.G24
	if bJ != acr {
		goto mu
	}
mt:
	acs = m.G23
	D3 = base.B2i32(bJ == acs)
	goto e5
mb:
	pr = *(*int32)(unsafe.Add(a, uint32(dz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pr
	gg = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	Do = *(*int32)(unsafe.Add(a, uint32(pr)))
	if 1073741823 < Do {
		goto mv
	}
	*(*int32)(unsafe.Add(a, uint32(pr))) = Do + 1
mv:
	Dp = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < Dp {
		goto mw
	}
	*(*int32)(unsafe.Add(a, uint32(gg))) = Dp + 1
mw:
	ps = 2
	pt = b + 128
	Dq = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Dq {
		jv = pt
		ed = gg
		jw = ps
		goto bI
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = Dr
	if Dr != 0 {
		jv = pt
		ed = gg
		jw = ps
		goto bI
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	jv = pt
	ed = gg
	jw = ps
	goto bI
mc:
	Dv = m.Env.PyObject_IsTrue(m, ee)
	a = m.M
	if !(0 <= Dv) {
		g4 = 228
		goto p
	}
	abv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jx = abv
	Dw = base.B2i32(Dv == 0)
	goto md
me:
	DE = 0
	ab6 = m.Env.PyDict_SetItem(m, f, ak, ec)
	a = m.M
	if DE <= ab6 {
		e3 = bC
		goto m
	}
	kN = DE
	kO = 233
	goto G
mx:
	abV = m.G25
	if pw != abV {
		goto my
	}
	abW = m.G25
	abX = *(*int32)(unsafe.Add(a, uint32(abW)+44))
	abY = m.T0[abX].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	gh = abY
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gh
	if gh != 0 {
		kF = gh
		goto dZ
	}
	eZ = 0
	s4 = eY
	s5 = eZ
	s6 = DC
	s7 = eZ
	s8 = eZ
	s9 = eZ
	ta = eZ
	tb = eZ
	goto bs
mz:
	abJ = m.G25
	if pv != abJ {
		goto mA
	}
	abK = m.G25
	abL = *(*int32)(unsafe.Add(a, uint32(abK)+44))
	abM = m.T0[abL].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	jz = abM
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jz
	DC = 231
	if jz == 0 {
		kN = eY
		kO = DC
		goto G
	}
	pw = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	abU = m.G11
	if pw != abU {
		goto mx
	}
	goto mj
mf:
	abx = m.G25
	if pu != abx {
		goto mB
	}
	aby = m.G25
	abz = *(*int32)(unsafe.Add(a, uint32(aby)+44))
	abA = m.T0[abz].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	jy = abA
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = jy
	if jy == 0 {
		goto dW
	}
	pv = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	abI = m.G11
	if pv != abI {
		goto mz
	}
	goto mh
mB:
	abB = m.G22
	if pu == abB {
		abC = m.G22
		abD = *(*int32)(unsafe.Add(a, uint32(abC)+44))
		abE = m.T0[abD].(func(*base.Module, int32) int32)(m, ak)
		a = m.M
		jy = abE
		goto fk
	}
	abF = m.G1
	abG = *(*int32)(unsafe.Add(a, uint32(abF)+uint32(_consts[85])))
	abH = m.Env.PyObject_Format(m, ak, abG)
	a = m.M
	jy = abH
	goto fk
mA:
	abN = m.G22
	if pv == abN {
		abO = m.G22
		abP = *(*int32)(unsafe.Add(a, uint32(abO)+44))
		abQ = m.T0[abP].(func(*base.Module, int32) int32)(m, ak)
		a = m.M
		jz = abQ
		goto fj
	}
	abR = m.G1
	abS = *(*int32)(unsafe.Add(a, uint32(abR)+uint32(_consts[85])))
	abT = m.Env.PyObject_Format(m, ak, abS)
	a = m.M
	jz = abT
	goto fj
my:
	abZ = m.G22
	if pw == abZ {
		ab0 = m.G22
		ab1 = *(*int32)(unsafe.Add(a, uint32(ab0)+44))
		ab2 = m.T0[ab1].(func(*base.Module, int32) int32)(m, ak)
		a = m.M
		gh = ab2
		goto fi
	}
	ab3 = m.G1
	ab4 = *(*int32)(unsafe.Add(a, uint32(ab3)+uint32(_consts[85])))
	ab5 = m.Env.PyObject_Format(m, ak, ab4)
	a = m.M
	gh = ab5
	goto fi
ml:
	aca = m.Env.PyObject_GetAttr(m, d, DF)
	a = m.M
	cA = aca
	goto mm
mn:
	DH = 0
	DI = m.Env.PyObject_IsTrue(m, cA)
	a = m.M
	if DI < DH {
		kE = DH
		goto I
	}
	acf = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jA = acf
	DJ = base.B2i32(DI == 0)
	goto mo
mp:
	py = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	pz = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	DM = *(*int32)(unsafe.Add(a, uint32(pz)))
	if 1073741823 < DM {
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(pz))) = DM + 1
mC:
	DN = *(*int32)(unsafe.Add(a, uint32(py)))
	if 1073741823 < DN {
		goto mD
	}
	*(*int32)(unsafe.Add(a, uint32(py))) = DN + 1
mD:
	DO = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < DO {
		goto fl
	}
	DP = DO + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = DP
	if DP != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
fl:
	gi = py
	pA = pz
	DQ = b + 128
	DR = 2
	goto mq
mr:
	DV = 0
	DW = m.Env.PyObject_IsTrue(m, ef)
	a = m.M
	if !(DV <= DW) {
		cB = 0
		kP = cB
		kQ = cB
		kR = 234
		kS = cB
		kT = cB
		kU = cB
		kV = cB
		kW = cB
		kX = cB
		kY = cB
		kZ = DV
		k0 = bC
		goto F
	}
	acp = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jB = acp
	DX = base.B2i32(DW == 0)
	goto ms
mu:
	D0 = m.Env.PyObject_IsTrue(m, bJ)
	a = m.M
	if 0 <= D0 {
		D3 = D0
		goto e5
	}
	g4 = 234
	goto p
l5:
	acv = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	acw = m.G28
	if acv == acw {
		goto mE
	}
	gj = cC
	D8 = aB
	D9 = -2147483648
	jD = 0
mF:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = jD
	acx = m.G1
	gk = *(*int32)(unsafe.Add(a, uint32(acx)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gk
	if gk == 0 {
		Ei = jD
		goto mG
	}
	Ea = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < Ea {
		Eb = gk
		goto mH
	}
	*(*int32)(unsafe.Add(a, uint32(gk))) = Ea + 1
	acy = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Eb = acy
mH:
	acz = m.Env.PyObject_Vectorcall(m, gj, D8, D9, Eb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = acz
	Fn325(m, jD)
	a = m.M
	pE = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Ec = *(*int32)(unsafe.Add(a, uint32(pE)))
	if 1073741823 < Ec {
		goto fm
	}
	Ed = Ec + -1
	*(*int32)(unsafe.Add(a, uint32(pE))) = Ed
	if Ed != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, pE)
	a = m.M
fm:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Ee = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < Ee {
		goto fn
	}
	Ef = Ee + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = Ef
	if Ef != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
fn:
	Eg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Eg
	Eh = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if Eh != 0 {
		goto mI
	}
	Ei = Eg
mG:
	kK = Ei
	kL = 235
	kM = 0
	goto H
mE:
	jC = *(*int32)(unsafe.Add(a, uint32(cC)+8))
	pD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	D4 = *(*int32)(unsafe.Add(a, uint32(pD)))
	if 1073741823 < D4 {
		goto mJ
	}
	*(*int32)(unsafe.Add(a, uint32(pD))) = D4 + 1
mJ:
	D5 = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < D5 {
		goto mK
	}
	*(*int32)(unsafe.Add(a, uint32(jC))) = D5 + 1
mK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jC
	D6 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < D6 {
		goto fo
	}
	D7 = D6 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = D7
	if D7 != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
fo:
	gj = jC
	D8 = b + 128
	D9 = 1
	jD = pD
	goto mF
mI:
	acA = m.Env.PyDict_SetItem(m, f, ak, Eh)
	a = m.M
	if !(0 <= acA) {
		g4 = 235
		goto p
	}
	pF = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Ej = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 1073741823 < Ej {
		goto fp
	}
	Ek = Ej + -1
	*(*int32)(unsafe.Add(a, uint32(pF))) = Ek
	if Ek != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, pF)
	a = m.M
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	e3 = bC
	goto m
L:
	eB = 236
	eC = jR
	goto h
lY:
	pH = *(*int32)(unsafe.Add(a, uint32(gl)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	El = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < El {
		goto mL
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = El + 1
mL:
	Em = *(*int32)(unsafe.Add(a, uint32(pH)))
	if 1073741823 < Em {
		goto mM
	}
	*(*int32)(unsafe.Add(a, uint32(pH))) = Em + 1
mM:
	pI = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pH
	pJ = 2
	pK = b + 128
	En = *(*int32)(unsafe.Add(a, uint32(pI)))
	if 1073741823 < En {
		gn = gm
		jE = pJ
		jF = pK
		goto bH
	}
	Eo = En + -1
	*(*int32)(unsafe.Add(a, uint32(pI))) = Eo
	if Eo != 0 {
		gn = gm
		jE = pJ
		jF = pK
		goto bH
	}
	m.Env.X_Py_Dealloc(m, pI)
	a = m.M
	gn = gm
	jE = pJ
	jF = pK
	goto bH
lZ:
	Es = 0
	Et = m.Env.PyObject_IsTrue(m, eg)
	a = m.M
	if Et < Es {
		jR = Es
		goto L
	}
	acL = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jG = acL
	Eu = base.B2i32(Et == 0)
	goto l0
l2:
	Ez = m.Env.PyObject_IsTrue(m, bJ)
	a = m.M
	if 0 <= Ez {
		EA = Ez
		goto l3
	}
	g4 = 236
	goto p
l4:
	acR = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	acS = m.G28
	if acR == acS {
		goto mN
	}
	eh = cD
	jH = aB
	jI = -2147483646
bJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l3
	acT = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = acT
	EG = 0
	acU = Fn345(m, eh, jH, jI, EG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = acU
	acV = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn325(m, acV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = EG
	EH = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < EH {
		goto fq
	}
	EI = EH + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = EI
	if EI != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if jJ != 0 {
		goto mO
	}
	g4 = 237
	goto p
mN:
	pN = *(*int32)(unsafe.Add(a, uint32(cD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = pN
	e0 = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	EC = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 1073741823 < EC {
		goto mP
	}
	*(*int32)(unsafe.Add(a, uint32(pN))) = EC + 1
mP:
	ED = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < ED {
		goto mQ
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = ED + 1
mQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e0
	pO = 3
	pP = b + 128
	EE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < EE {
		eh = e0
		jH = pP
		jI = pO
		goto bJ
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = EF
	if EF != 0 {
		eh = e0
		jH = pP
		jI = pO
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
	eh = e0
	jH = pP
	jI = pO
	goto bJ
mO:
	EJ = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < EJ {
		goto fr
	}
	EK = EJ + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = EK
	if EK != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
fr:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gp
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gp
	acW = m.G1
	acX = *(*int32)(unsafe.Add(a, uint32(acW)+uint32(_consts[80])))
	gq = Fn344(m, acX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gq
	if gq == gp {
		goto fs
	}
	acY = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[81])))
	acZ = *(*int32)(unsafe.Add(a, uint32(gq)+4))
	EM = *(*int32)(unsafe.Add(a, uint32(acZ)+72))
	if EM == 0 {
		goto mR
	}
	ac0 = m.T0[EM].(func(*base.Module, int32, int32) int32)(m, gq, EL)
	a = m.M
	bT = ac0
mS:
	if bT == 0 {
		goto fs
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	EN = *(*int32)(unsafe.Add(a, uint32(pQ)))
	if 1073741823 < EN {
		goto ft
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(pQ))) = EO
	if EO != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, pQ)
	a = m.M
ft:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bx
	EP = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < EP {
		goto mT
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = EP + 1
mT:
	ac2 = m.G1
	ac3 = *(*int32)(unsafe.Add(a, uint32(ac2)+uint32(_consts[71])))
	pR = Fn344(m, ac3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pR
	if pR != 0 {
		goto mU
	}
	L7 = bT
	L8 = 241
	L9 = gp
	goto dY
fs:
	eB = 238
	eC = gp
	goto h
mR:
	ac1 = m.Env.PyObject_GetAttr(m, gq, EL)
	a = m.M
	bT = ac1
	goto mS
mU:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = pR
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	ac4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ac4
	ac5 = m.G1
	ac6 = *(*int32)(unsafe.Add(a, uint32(ac5)+uint32(_consts[4])))
	EQ = 0
	ac7 = m.Env.PyObject_VectorcallMethod(m, ac6, b+128, int32(-2147483645), EQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ac7
	ac8 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn325(m, ac8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = EQ
	pS = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ER = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 1073741823 < ER {
		goto fu
	}
	ES = ER + -1
	*(*int32)(unsafe.Add(a, uint32(pS))) = ES
	if ES != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, pS)
	a = m.M
fu:
	ET = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ET
	ac9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ac9 == 0 {
		dB = 0
		kP = dB
		kQ = bT
		kR = 241
		kS = dB
		kT = dB
		kU = dB
		kV = dB
		kW = dB
		kX = dB
		kY = dB
		kZ = ET
		k0 = bC
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ae
	EU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < EU {
		EV = ae
		goto mV
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = EU + 1
	ada = *(*int32)(unsafe.Add(a, uint32(b)+172))
	EV = ada
mV:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = EV
	pT = 0
	adb = m.G1
	adc = *(*int32)(unsafe.Add(a, uint32(adb)+uint32(_consts[37])))
	add = m.Env.PyObject_VectorcallMethod(m, adc, b+128, int32(-2147483646), pT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = add
	ade = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn325(m, ade)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = pT
	adf = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if adf == 0 {
		Me = pT
		Mf = bT
		Mg = 242
		goto dU
	}
	adg = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	adh = m.G28
	if adg == adh {
		goto mW
	}
	E0 = 0
	e1 = bT
	E1 = h0
	E2 = -2147483648
mX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = E0
	adi = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = adi
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	adj = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = adj
	adk = m.G1
	gr = *(*int32)(unsafe.Add(a, uint32(adk)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gr
	if gr != 0 {
		goto mY
	}
	Fd = e1
mZ:
	kK = Fd
	kL = 238
	kM = 0
	goto H
mW:
	jK = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jK
	pU = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	EW = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < EW {
		goto m0
	}
	*(*int32)(unsafe.Add(a, uint32(jK))) = EW + 1
m0:
	EX = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < EX {
		goto m1
	}
	*(*int32)(unsafe.Add(a, uint32(pU))) = EX + 1
m1:
	EY = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < EY {
		goto fv
	}
	EZ = EY + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = EZ
	if EZ != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
fv:
	E0 = jK
	e1 = pU
	E1 = b + 128
	E2 = 1
	goto mX
m2:
	Fn325(m, bC)
	a = m.M
	ei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ei
	Fe = m.Env.PyDict_Contains(m, c, ak)
	a = m.M
	if ei <= Fe {
		goto m3
	}
	eo = ei
	ep = 245
n:
	e2 = 0
	qg = eo
	qh = e2
	qi = ep
	qj = e2
	qk = e2
	ql = e2
	qm = e2
	qn = e2
fw:
	qo = 0
	kP = qg
	kQ = qh
	kR = qi
	kS = qj
	kT = qk
	kU = ql
	kV = qm
	kW = qn
	kX = qo
	kY = qo
	kZ = qo
	k0 = ca
	goto F
mY:
	E3 = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < E3 {
		E4 = gr
		goto m4
	}
	*(*int32)(unsafe.Add(a, uint32(gr))) = E3 + 1
	adl = *(*int32)(unsafe.Add(a, uint32(b)+172))
	E4 = adl
m4:
	adm = m.Env.PyObject_Vectorcall(m, e1, E1, E2, E4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = adm
	adn = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn325(m, adn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	pV = *(*int32)(unsafe.Add(a, uint32(b)+204))
	E5 = *(*int32)(unsafe.Add(a, uint32(pV)))
	if 1073741823 < E5 {
		goto fx
	}
	E6 = E5 + -1
	*(*int32)(unsafe.Add(a, uint32(pV))) = E6
	if E6 != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, pV)
	a = m.M
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	pW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	E7 = *(*int32)(unsafe.Add(a, uint32(pW)))
	if 1073741823 < E7 {
		goto fy
	}
	E8 = E7 + -1
	*(*int32)(unsafe.Add(a, uint32(pW))) = E8
	if E8 != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, pW)
	a = m.M
fy:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	pX = *(*int32)(unsafe.Add(a, uint32(b)+172))
	E9 = *(*int32)(unsafe.Add(a, uint32(pX)))
	if 1073741823 < E9 {
		goto fz
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(pX))) = Fa
	if Fa != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, pX)
	a = m.M
fz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	Fb = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < Fb {
		goto fA
	}
	Fc = Fb + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = Fc
	if Fc != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
fA:
	ca = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ca != 0 {
		goto m2
	}
	Fd = 0
	goto mZ
m3:
	if Fe != 1 {
		goto fB
	}
	ado = m.G1
	adp = *(*int32)(unsafe.Add(a, uint32(ado)+uint32(_consts[87])))
	Ff = Fn344(m, adp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Ff
	if Ff != 0 {
		goto m5
	}
	eo = ei
	ep = 246
	goto n
M:
	eo = jQ
	ep = 246
	goto n
fC:
	en = 0
	qg = en
	qh = en
	qi = F5
	qj = en
	qk = en
	ql = en
	qm = en
	qn = en
	goto fw
fD:
	eo = gv
	ep = 247
	goto n
bK:
	eo = gv
	ep = 250
	goto n
fE:
	qb = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	ad3 = m.G11
	if qb != ad3 {
		goto m6
	}
	FO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < FO {
		goto m7
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = FO + 1
m7:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ak
	jO = ak
m8:
	qc = m.G1
	aef = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aef
	aeg = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aeg
	aeh = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aeh
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = el
	FP = *(*int32)(unsafe.Add(a, uint32(el)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = jO
	aei = *(*int32)(unsafe.Add(a, uint32(el)+8))
	aej = *(*int32)(unsafe.Add(a, uint32(jO)+8))
	FQ = *(*int32)(unsafe.Add(a, uint32(jO)+16))
	FR = 25
	FS = 31
	FT = 2
	FU = 7
	gz = Fn512(m, b+128, 5, aei+aej+124, FQ<<(uint(FR)%32)>>(uint(FS)%32)+int32(uint32(FQ)>>(uint(FT)%32))&FU|(FP<<(uint(FR)%32)>>(uint(FS)%32)+int32(uint32(FP)>>(uint(FT)%32))&FU))
	a = m.M
	if gz == 0 {
		goto bK
	}
	FV = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < FV {
		goto fF
	}
	FW = FV + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = FW
	if FW != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	qd = *(*int32)(unsafe.Add(a, uint32(b)+188))
	FX = *(*int32)(unsafe.Add(a, uint32(qd)))
	if 1073741823 < FX {
		goto fG
	}
	FY = FX + -1
	*(*int32)(unsafe.Add(a, uint32(qd))) = FY
	if FY != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, qd)
	a = m.M
fG:
	qe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qe
	aek = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aek
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = gz
	ael = m.G15
	aem = *(*int32)(unsafe.Add(a, uint32(ael)))
	aen = Fn345(m, aem, b+124, -2147483647, qe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aen
	aeo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn325(m, aeo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = qe
	FZ = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < FZ {
		goto fH
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = F0
	if F0 != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
fH:
	F1 = 249
	F2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if F2 != 0 {
		goto m9
	}
	eo = 0
	ep = F1
	goto n
na:
	eo = FM
	ep = 253
	goto n
nb:
	qa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	adR = m.G11
	if qa != adR {
		goto nc
	}
	FN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < FN {
		goto nd
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = FN + 1
nd:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = l2
	el = l2
	goto fE
fB:
	FM = 0
	adQ = m.Env.PyDict_SetItem(m, c, ak, ca)
	a = m.M
	if adQ < FM {
		goto na
	}
	e3 = ca
	goto m
m5:
	adq = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(adq)+uint32(_consts[91])))
	adr = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	Fh = *(*int32)(unsafe.Add(a, uint32(adr)+72))
	if Fh == 0 {
		goto ne
	}
	ads = m.T0[Fh].(func(*base.Module, int32, int32) int32)(m, ca, Fg)
	a = m.M
	pY = ads
nf:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = pY
	if pY == 0 {
		jQ = ei
		goto M
	}
	gs = Fn504(m, c, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = gs
	if gs == 0 {
		jQ = ei
		goto M
	}
	adu = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(adu)+uint32(_consts[91])))
	adv = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	Fj = *(*int32)(unsafe.Add(a, uint32(adv)+72))
	if Fj == 0 {
		goto ng
	}
	adw = m.T0[Fj].(func(*base.Module, int32, int32) int32)(m, gs, Fi)
	a = m.M
	ej = adw
nh:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ej
	if ej == 0 {
		jQ = ei
		goto M
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fk = *(*int32)(unsafe.Add(a, uint32(pZ)))
	if 1073741823 < Fk {
		goto fI
	}
	Fl = Fk + -1
	*(*int32)(unsafe.Add(a, uint32(pZ))) = Fl
	if Fl != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, pZ)
	a = m.M
fI:
	Fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Fm
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ady = *(*int32)(unsafe.Add(a, uint32(p0)+4))
	adz = m.G28
	if ady != adz {
		gu = Fm
		jL = aB
		jM = -2147483646
		goto bL
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+8))
	gt = *(*int32)(unsafe.Add(a, uint32(p0)+12))
	Fn = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < Fn {
		goto ni
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = Fn + 1
ni:
	Fo = *(*int32)(unsafe.Add(a, uint32(p1)))
	if 1073741823 < Fo {
		goto nj
	}
	*(*int32)(unsafe.Add(a, uint32(p1))) = Fo + 1
nj:
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p1
	p3 = 3
	p4 = b + 128
	Fp = *(*int32)(unsafe.Add(a, uint32(p2)))
	if 1073741823 < Fp {
		gu = gt
		jL = p4
		jM = p3
		goto bL
	}
	Fq = Fp + -1
	*(*int32)(unsafe.Add(a, uint32(p2))) = Fq
	if Fq != 0 {
		gu = gt
		jL = p4
		jM = p3
		goto bL
	}
	m.Env.X_Py_Dealloc(m, p2)
	a = m.M
	gu = gt
	jL = p4
	jM = p3
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gu
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ej
	adA = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = adA
	adB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	adC = Fn345(m, adB, jL, jM, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = adC
	Fn325(m, gu)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fr = *(*int32)(unsafe.Add(a, uint32(p5)))
	if 1073741823 < Fr {
		goto fJ
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(p5))) = Fs
	if Fs != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, p5)
	a = m.M
fJ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	Ft = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < Ft {
		goto fK
	}
	Fu = Ft + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = Fu
	if Fu != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fv = *(*int32)(unsafe.Add(a, uint32(p6)))
	if 1073741823 < Fv {
		goto fL
	}
	Fw = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(p6))) = Fw
	if Fw != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, p6)
	a = m.M
fL:
	gv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gv
	ek = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ek == gv {
		jQ = gv
		goto M
	}
	adD = m.G23
	if ek == adD {
		goto fM
	}
	adE = m.G24
	if ek == adE {
		goto fM
	}
	adF = m.G5
	if ek != adF {
		goto nk
	}
fM:
	adG = m.G23
	jN = ek
	Fy = base.B2i32(ek != adG)
nl:
	Fz = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < Fz {
		goto fN
	}
	FA = Fz + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = FA
	if FA != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	if Fy != 0 {
		goto nb
	}
	gw = Fn504(m, c, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = gw
	if gw == 0 {
		goto fD
	}
	adI = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(adI)+uint32(_consts[91])))
	adJ = *(*int32)(unsafe.Add(a, uint32(gw)+4))
	FC = *(*int32)(unsafe.Add(a, uint32(adJ)+72))
	if FC == 0 {
		goto nm
	}
	adK = m.T0[FC].(func(*base.Module, int32, int32) int32)(m, gw, FB)
	a = m.M
	p7 = adK
nn:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = p7
	if p7 == 0 {
		goto fD
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	FD = *(*int32)(unsafe.Add(a, uint32(p8)))
	if 1073741823 < FD {
		goto fO
	}
	FE = FD + -1
	*(*int32)(unsafe.Add(a, uint32(p8))) = FE
	if FE != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, p8)
	a = m.M
fO:
	FF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = FF
	adM = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(adM)+uint32(_consts[91])))
	FH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	adN = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	FI = *(*int32)(unsafe.Add(a, uint32(adN)+76))
	if FI == FF {
		goto no
	}
	adO = m.T0[FI].(func(*base.Module, int32, int32, int32) int32)(m, ca, FG, FH)
	a = m.M
	FJ = adO
np:
	if 0 <= FJ {
		goto nq
	}
	F5 = 247
	goto fC
ne:
	adt = m.Env.PyObject_GetAttr(m, ca, Fg)
	a = m.M
	pY = adt
	goto nf
ng:
	adx = m.Env.PyObject_GetAttr(m, gs, Fi)
	a = m.M
	ej = adx
	goto nh
nk:
	Fx = m.Env.PyObject_IsTrue(m, ek)
	a = m.M
	if !(0 <= Fx) {
		F5 = 246
		goto fC
	}
	adH = *(*int32)(unsafe.Add(a, uint32(b)+200))
	jN = adH
	Fy = base.B2i32(Fx == 0)
	goto nl
nm:
	adL = m.Env.PyObject_GetAttr(m, gw, FB)
	a = m.M
	p7 = adL
	goto nn
no:
	adP = m.Env.PyObject_SetAttr(m, ca, FG, FH)
	a = m.M
	FJ = adP
	goto np
nq:
	p9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	FK = *(*int32)(unsafe.Add(a, uint32(p9)))
	if 1073741823 < FK {
		goto fP
	}
	FL = FK + -1
	*(*int32)(unsafe.Add(a, uint32(p9))) = FL
	if FL != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, p9)
	a = m.M
fP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	goto fB
nc:
	adS = m.G25
	if qa != adS {
		goto nr
	}
	adT = m.G25
	adU = *(*int32)(unsafe.Add(a, uint32(adT)+44))
	adV = m.T0[adU].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	gx = adV
fQ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gx
	if gx != 0 {
		el = gx
		goto fE
	}
	goto bK
nr:
	adW = m.G22
	if qa == adW {
		adX = m.G22
		adY = *(*int32)(unsafe.Add(a, uint32(adX)+44))
		adZ = m.T0[adY].(func(*base.Module, int32) int32)(m, l2)
		a = m.M
		gx = adZ
		goto fQ
	}
	ad0 = m.G1
	ad1 = *(*int32)(unsafe.Add(a, uint32(ad0)+uint32(_consts[85])))
	ad2 = m.Env.PyObject_Format(m, l2, ad1)
	a = m.M
	gx = ad2
	goto fQ
m6:
	ad4 = m.G25
	if qb != ad4 {
		goto ns
	}
	ad5 = m.G25
	ad6 = *(*int32)(unsafe.Add(a, uint32(ad5)+44))
	ad7 = m.T0[ad6].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	gy = ad7
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gy
	if gy == 0 {
		goto bK
	}
	jO = gy
	goto m8
ns:
	ad8 = m.G22
	if qb == ad8 {
		ad9 = m.G22
		aea = *(*int32)(unsafe.Add(a, uint32(ad9)+44))
		aeb = m.T0[aea].(func(*base.Module, int32) int32)(m, ak)
		a = m.M
		gy = aeb
		goto fR
	}
	aec = m.G1
	aed = *(*int32)(unsafe.Add(a, uint32(aec)+uint32(_consts[85])))
	aee = m.Env.PyObject_Format(m, ak, aed)
	a = m.M
	gy = aee
	goto fR
m9:
	jP = 0
	Fn394(m, F2, jP, jP, jP)
	a = m.M
	qf = *(*int32)(unsafe.Add(a, uint32(b)+172))
	F3 = *(*int32)(unsafe.Add(a, uint32(qf)))
	if 1073741823 < F3 {
		goto fS
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(qf))) = F4
	if F4 != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, qf)
	a = m.M
fS:
	em = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = em
	qg = em
	qh = jP
	qi = F1
	qj = em
	qk = em
	ql = em
	qm = em
	qn = em
	goto fw
d3:
	cd = 0
	h = l2
	i = cd
	j = ad
	k = e
	g = cd
	l = 255
	n = c
	o = cd
	p = cd
	q = cd
	r = cd
	s = cd
	t = cd
	u = cd
	v = cd
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
kc:
	bf = aet
	goto kd
d5:
	Gj = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < Gj {
		goto nt
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = Gj + 1
nt:
	qv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = qv
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ae
	aeD = m.G1
	aeE = *(*int32)(unsafe.Add(a, uint32(aeD)+uint32(_consts[92])))
	aeF = m.Env.PyObject_VectorcallMethod(m, aeE, b+128, int32(-2147483647), qv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aeF
	Fn325(m, ae)
	a = m.M
	jV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if jV != 0 {
		goto nu
	}
	sK = qv
	sL = 258
fT:
	fn = 0
	sM = sK
	sN = fn
	sO = sL
	sP = fn
	sQ = fn
	sR = fn
	sS = fn
	sT = fn
fU:
	LN = 0
	h = l2
	i = sM
	j = ad
	k = e
	g = sN
	l = sO
	n = c
	o = sP
	p = sQ
	q = sR
	r = sS
	s = sT
	t = LN
	u = LN
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
kf:
	aex = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	aey = m.G28
	if aex == aey {
		goto nv
	}
	eq = dC
	jS = -2147483647
	jT = aB
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	aez = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aez
	Ge = 0
	aeA = Fn345(m, eq, jT, jS, Ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aeA
	aeB = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn325(m, aeB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Ge
	Gf = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < Gf {
		goto fV
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = Gg
	if Gg != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
fV:
	jU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aeC = m.G23
	if jU != 0 {
		goto nw
	}
	cF = 0
	h = l2
	i = cF
	j = ad
	k = e
	g = cF
	l = F9
	n = c
	o = cF
	p = cF
	q = cF
	r = cF
	s = cF
	t = cF
	u = cF
	v = aeC
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
nv:
	qs = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qs
	gA = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	Ga = *(*int32)(unsafe.Add(a, uint32(qs)))
	if 1073741823 < Ga {
		goto nx
	}
	*(*int32)(unsafe.Add(a, uint32(qs))) = Ga + 1
nx:
	Gb = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < Gb {
		goto ny
	}
	*(*int32)(unsafe.Add(a, uint32(gA))) = Gb + 1
ny:
	qt = 2
	qu = b + 128
	Gc = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < Gc {
		eq = gA
		jS = qt
		jT = qu
		goto bM
	}
	Gd = Gc + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = Gd
	if Gd != 0 {
		eq = gA
		jS = qt
		jT = qu
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	eq = gA
	jS = qt
	jT = qu
	goto bM
nw:
	Gh = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < Gh {
		goto fW
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(jU))) = Gi
	if Gi != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, jU)
	a = m.M
fW:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	goto d5
nu:
	Gk = *(*int32)(unsafe.Add(a, uint32(jV)))
	if 1073741823 < Gk {
		goto fX
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(jV))) = Gl
	if Gl != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, jV)
	a = m.M
fX:
	Gm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Gm
	aeG = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(aeG)+uint32(_consts[93])))
	aeH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Go = *(*int32)(unsafe.Add(a, uint32(aeH)+72))
	if Go == Gm {
		goto nz
	}
	aeI = m.T0[Go].(func(*base.Module, int32, int32) int32)(m, d, Gn)
	a = m.M
	cG = aeI
nA:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cG
	Gp = 259
	if cG != 0 {
		goto nB
	}
	sK = 0
	sL = Gp
	goto fT
nz:
	aeJ = m.Env.PyObject_GetAttr(m, d, Gn)
	a = m.M
	cG = aeJ
	goto nA
nB:
	aeK = m.G23
	if cG == aeK {
		goto fY
	}
	aeL = m.G24
	if cG == aeL {
		goto fY
	}
	aeM = m.G5
	if cG != aeM {
		goto nC
	}
fY:
	aeN = m.G23
	Gr = base.B2i32(cG != aeN)
	jW = cG
nD:
	Gs = *(*int32)(unsafe.Add(a, uint32(jW)))
	if 1073741823 < Gs {
		goto fZ
	}
	Gt = Gs + -1
	*(*int32)(unsafe.Add(a, uint32(jW))) = Gt
	if Gt != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, jW)
	a = m.M
fZ:
	qw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qw
	if Gr != 0 {
		goto nE
	}
	aeP = m.G1
	aeQ = *(*int32)(unsafe.Add(a, uint32(aeP)+uint32(_consts[94])))
	Gu = Fn344(m, aeQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Gu
	Gv = 260
	if Gu == 0 {
		goto bN
	}
	aeR = m.G1
	aeS = *(*int32)(unsafe.Add(a, uint32(aeR)+uint32(_consts[95])))
	Gw = Fn344(m, aeS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Gw
	if Gw == 0 {
		goto bN
	}
	aeT = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(aeT)+uint32(_consts[93])))
	aeU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Gy = *(*int32)(unsafe.Add(a, uint32(aeU)+72))
	if Gy == 0 {
		goto nF
	}
	aeV = m.T0[Gy].(func(*base.Module, int32, int32) int32)(m, d, Gx)
	a = m.M
	qx = aeV
nG:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qx
	if qx == 0 {
		goto bN
	}
	qy = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aeX = *(*int32)(unsafe.Add(a, uint32(qy)+4))
	aeY = m.G28
	if aeX != aeY {
		jX = -2147483646
		gC = 0
		jY = aB
		goto bO
	}
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(qy)+12))
	Gz = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < Gz {
		goto nH
	}
	*(*int32)(unsafe.Add(a, uint32(gB))) = Gz + 1
nH:
	GA = *(*int32)(unsafe.Add(a, uint32(qz)))
	if 1073741823 < GA {
		goto nI
	}
	*(*int32)(unsafe.Add(a, uint32(qz))) = GA + 1
nI:
	qA = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qz
	qB = 3
	qC = b + 128
	GB = *(*int32)(unsafe.Add(a, uint32(qA)))
	if 1073741823 < GB {
		jX = qB
		gC = gB
		jY = qC
		goto bO
	}
	GC = GB + -1
	*(*int32)(unsafe.Add(a, uint32(qA))) = GC
	if GC != 0 {
		jX = qB
		gC = gB
		jY = qC
		goto bO
	}
	m.Env.X_Py_Dealloc(m, qA)
	a = m.M
	jX = qB
	gC = gB
	jY = qC
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gC
	aeZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aeZ
	ae0 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ae0
	ae1 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	ae2 = Fn345(m, ae1, jY, jX, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ae2
	Fn325(m, gC)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, uint32(b)+200))
	GD = *(*int32)(unsafe.Add(a, uint32(qD)))
	if 1073741823 < GD {
		goto f0
	}
	GE = GD + -1
	*(*int32)(unsafe.Add(a, uint32(qD))) = GE
	if GE != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, qD)
	a = m.M
f0:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	qE = *(*int32)(unsafe.Add(a, uint32(b)+188))
	GF = *(*int32)(unsafe.Add(a, uint32(qE)))
	if 1073741823 < GF {
		goto f1
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(qE))) = GG
	if GG != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, qE)
	a = m.M
f1:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	qF = *(*int32)(unsafe.Add(a, uint32(b)+172))
	GH = *(*int32)(unsafe.Add(a, uint32(qF)))
	if 1073741823 < GH {
		goto f2
	}
	GI = GH + -1
	*(*int32)(unsafe.Add(a, uint32(qF))) = GI
	if GI != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, qF)
	a = m.M
f2:
	GJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = GJ
	GK = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if GK == GJ {
		LM = Gv
		goto f3
	}
	bt = GK
nJ:
	qH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qH
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qH
	ae5 = m.G1
	ae6 = *(*int32)(unsafe.Add(a, uint32(ae5)+uint32(_consts[96])))
	gD = Fn344(m, ae6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gD
	qI = 263
	if gD == qH {
		goto f4
	}
	ae7 = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	ae8 = m.G28
	if ae7 != ae8 {
		jZ = -2147483647
		j0 = aB
		goto bP
	}
	qJ = *(*int32)(unsafe.Add(a, uint32(gD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qJ
	qK = *(*int32)(unsafe.Add(a, uint32(gD)+8))
	GL = *(*int32)(unsafe.Add(a, uint32(qJ)))
	if 1073741823 < GL {
		goto nK
	}
	*(*int32)(unsafe.Add(a, uint32(qJ))) = GL + 1
nK:
	GM = *(*int32)(unsafe.Add(a, uint32(qK)))
	if 1073741823 < GM {
		goto nL
	}
	*(*int32)(unsafe.Add(a, uint32(qK))) = GM + 1
nL:
	qL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qK
	qM = 2
	qN = b + 128
	GN = *(*int32)(unsafe.Add(a, uint32(qL)))
	if 1073741823 < GN {
		jZ = qM
		j0 = qN
		goto bP
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(qL))) = GO
	if GO != 0 {
		jZ = qM
		j0 = qN
		goto bP
	}
	m.Env.X_Py_Dealloc(m, qL)
	a = m.M
	jZ = qM
	j0 = qN
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l4
	ae9 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ae9
	gE = 0
	afa = *(*int32)(unsafe.Add(a, uint32(b)+188))
	afb = Fn345(m, afa, j0, jZ, gE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = afb
	afc = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn325(m, afc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gE
	qO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	GP = *(*int32)(unsafe.Add(a, uint32(qO)))
	if 1073741823 < GP {
		goto f5
	}
	GQ = GP + -1
	*(*int32)(unsafe.Add(a, uint32(qO))) = GQ
	if GQ != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, qO)
	a = m.M
f5:
	GR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = GR
	cH = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cH == GR {
		kD = gE
		goto N
	}
	GS = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	afd = m.G29
	if GS == afd {
		goto nM
	}
	afe = m.G12
	if GS != afe {
		goto nN
	}
	GT = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if GT != 2 {
		gF = GT
		goto f6
	}
	GU = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	qP = *(*int32)(unsafe.Add(a, uint32(GU)))
	GV = *(*int32)(unsafe.Add(a, uint32(qP)))
	if 1073741823 < GV {
		GW = GU
		goto nO
	}
	*(*int32)(unsafe.Add(a, uint32(qP))) = GV + 1
	aff = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	GW = aff
nO:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qP
	qQ = *(*int32)(unsafe.Add(a, uint32(GW)+4))
	GX = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < GX {
		goto nP
	}
	*(*int32)(unsafe.Add(a, uint32(qQ))) = GX + 1
nP:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qQ
f7:
	qU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	G8 = *(*int32)(unsafe.Add(a, uint32(qU)))
	if G8 <= 1073741823 {
		goto nQ
	}
	gG = b + 192
O:
	q2 = 0
	*(*int32)(unsafe.Add(a, uint32(gG))) = q2
	bU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = q2
	bV = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q2
	afw = m.G5
	if an != afw {
		bu = an
		goto f8
	}
	afx = m.G1
	afy = *(*int32)(unsafe.Add(a, uint32(afx)+uint32(_consts[97])))
	Hr = Fn344(m, afy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Hr
	afz = m.G5
	q3 = 266
	if Hr == 0 {
		ew = q3
		ex = afz
		goto i
	}
	afA = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(afA)+uint32(_consts[98])))
	afB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Ht = *(*int32)(unsafe.Add(a, uint32(afB)+72))
	if Ht == 0 {
		goto nR
	}
	afC = m.T0[Ht].(func(*base.Module, int32, int32) int32)(m, d, Hs)
	a = m.M
	q4 = afC
nS:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = q4
	afE = m.G5
	if q4 == 0 {
		ew = q3
		ex = afE
		goto i
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	afF = *(*int32)(unsafe.Add(a, uint32(q5)+4))
	afG = m.G28
	if afF != afG {
		j1 = -2147483647
		j2 = aB
		goto bQ
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(q5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = q6
	q7 = *(*int32)(unsafe.Add(a, uint32(q5)+8))
	Hu = *(*int32)(unsafe.Add(a, uint32(q6)))
	if 1073741823 < Hu {
		goto nT
	}
	*(*int32)(unsafe.Add(a, uint32(q6))) = Hu + 1
nT:
	Hv = *(*int32)(unsafe.Add(a, uint32(q7)))
	if 1073741823 < Hv {
		goto nU
	}
	*(*int32)(unsafe.Add(a, uint32(q7))) = Hv + 1
nU:
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = q7
	q9 = 2
	ra = b + 128
	Hw = *(*int32)(unsafe.Add(a, uint32(q8)))
	if 1073741823 < Hw {
		j1 = q9
		j2 = ra
		goto bQ
	}
	Hx = Hw + -1
	*(*int32)(unsafe.Add(a, uint32(q8))) = Hx
	if Hx != 0 {
		j1 = q9
		j2 = ra
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, q8)
	a = m.M
	j1 = q9
	j2 = ra
bQ:
	afH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = afH
	afI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = afI
	afJ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Hy = 0
	afK = Fn345(m, afJ, j2, j1, Hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = afK
	afL = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn325(m, afL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Hy
	rb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Hz = *(*int32)(unsafe.Add(a, uint32(rb)))
	if 1073741823 < Hz {
		goto f9
	}
	HA = Hz + -1
	*(*int32)(unsafe.Add(a, uint32(rb))) = HA
	if HA != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, rb)
	a = m.M
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	rc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	HB = *(*int32)(unsafe.Add(a, uint32(rc)))
	if 1073741823 < HB {
		goto ga
	}
	HC = HB + -1
	*(*int32)(unsafe.Add(a, uint32(rc))) = HC
	if HC != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, rc)
	a = m.M
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	HD = *(*int32)(unsafe.Add(a, uint32(b)+192))
	afM = m.G5
	if HD != 0 {
		goto nV
	}
	e4 = 0
	h = l2
	i = bV
	j = ad
	k = e
	g = e4
	l = q3
	n = c
	o = e4
	p = e4
	q = e4
	r = e4
	s = e4
	t = bU
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = afM
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
f3:
	eA = 0
	sM = eA
	sN = eA
	sO = LM
	sP = eA
	sQ = eA
	sR = eA
	sS = eA
	sT = eA
	goto fU
nC:
	Gq = m.Env.PyObject_IsTrue(m, cG)
	a = m.M
	if Gq < 0 {
		LM = Gp
		goto f3
	}
	aeO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Gr = base.B2i32(Gq == 0)
	jW = aeO
	goto nD
bN:
	fm = 0
	sM = qw
	sN = fm
	sO = Gv
	sP = fm
	sQ = fm
	sR = fm
	sS = fm
	sT = fm
	goto fU
nE:
	ae3 = m.G1
	ae4 = *(*int32)(unsafe.Add(a, uint32(ae3)+uint32(_consts[99])))
	qG = Fn344(m, ae4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qG
	if qG != 0 {
		bt = qG
		goto nJ
	}
	sK = qw
	sL = 262
	goto fT
nF:
	aeW = m.Env.PyObject_GetAttr(m, d, Gx)
	a = m.M
	qx = aeW
	goto nG
f4:
	dI = 0
	h = l2
	i = dI
	j = ad
	k = e
	g = dI
	l = qI
	n = c
	o = dI
	p = dI
	q = dI
	r = dI
	s = dI
	t = dI
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
N:
	ez = 0
	h = l2
	i = kD
	j = ad
	k = e
	g = ez
	l = qI
	n = c
	o = ez
	p = ez
	q = ez
	r = ez
	s = ez
	t = ez
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
bR:
	ey = 0
	h = l2
	i = sJ
	j = ad
	k = e
	g = ey
	l = qI
	n = c
	o = ey
	p = ey
	q = ey
	r = ey
	s = ey
	t = ey
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
gb:
	m.Env.X_Py_Dealloc(m, Hp)
	a = m.M
	gG = Hq
	goto O
nQ:
	Hn = G8 + -1
	*(*int32)(unsafe.Add(a, uint32(qU))) = Hn
	Ho = b + 192
	if Hn != 0 {
		gG = Ho
		goto O
	}
	Hp = qU
	Hq = Ho
	goto gb
nN:
	Ha = m.Env.PyObject_GetIter(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Ha
	if Ha == 0 {
		kD = gE
		goto N
	}
	qV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Hb = *(*int32)(unsafe.Add(a, uint32(qV)))
	if 1073741823 < Hb {
		goto gc
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(qV))) = Hc
	if Hc != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, qV)
	a = m.M
gc:
	qW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qW
	Hd = *(*int32)(unsafe.Add(a, uint32(b)+200))
	afn = *(*int32)(unsafe.Add(a, uint32(Hd)+4))
	qX = *(*int32)(unsafe.Add(a, uint32(afn)+112))
	qY = m.T0[qX].(func(*base.Module, int32) int32)(m, Hd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qY
	if qY == qW {
		Hf = qW
		goto nW
	}
	afo = *(*int32)(unsafe.Add(a, uint32(b)+200))
	He = m.T0[qX].(func(*base.Module, int32) int32)(m, afo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = He
	if He != 0 {
		goto nX
	}
	Hf = 1
nW:
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Hg = *(*int32)(unsafe.Add(a, uint32(qZ)))
	if 1073741823 < Hg {
		goto gd
	}
	Hh = Hg + -1
	*(*int32)(unsafe.Add(a, uint32(qZ))) = Hh
	if Hh != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, qZ)
	a = m.M
gd:
	q0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = q0
	afp = Fn513(m)
	a = m.M
	if afp != 0 {
		kD = q0
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Hf
	Hi = m.G1
	if qY != 0 {
		goto nY
	}
	Hj = 21592
nZ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Hi + Hj
	afq = m.G35
	afr = *(*int32)(unsafe.Add(a, uint32(afq)))
	afs = m.Env.PyErr_Format(m, afr, Hi+44210, b+80)
	a = m.M
	sJ = q0
	goto bR
n0:
	qS = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = qS
	G3 = *(*int32)(unsafe.Add(a, uint32(qS)))
	if 1073741823 < G3 {
		goto n1
	}
	*(*int32)(unsafe.Add(a, uint32(qS))) = G3 + 1
n1:
	qT = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = qT
	G7 = *(*int32)(unsafe.Add(a, uint32(qT)))
	if 1073741823 < G7 {
		goto f7
	}
	*(*int32)(unsafe.Add(a, uint32(qT))) = G7 + 1
	goto f7
f6:
	if gF < 3 {
		goto n2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	afg = m.G1
	afh = m.G35
	afi = *(*int32)(unsafe.Add(a, uint32(afh)))
	afj = m.Env.PyErr_Format(m, afi, afg+102482, b+48)
	a = m.M
	sJ = gE
	goto bR
nM:
	GY = *(*int32)(unsafe.Add(a, uint32(cH)+8))
	if GY == 2 {
		goto n0
	}
	gF = GY
	goto f6
n2:
	qR = 0
	if gF < qR {
		kD = qR
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gF
	GZ = m.G1
	if gF == 1 {
		goto n3
	}
	G2 = 21592
n4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = GZ + G2
	afk = m.G35
	afl = *(*int32)(unsafe.Add(a, uint32(afk)))
	afm = m.Env.PyErr_Format(m, afl, GZ+44210, b+64)
	a = m.M
	sJ = qR
	goto bR
n3:
	G2 = 102944
	goto n4
nX:
	aft = *(*int32)(unsafe.Add(a, uint32(b)+200))
	afu = m.T0[qX].(func(*base.Module, int32) int32)(m, aft)
	a = m.M
	afv = Fn514(m, afu, 2)
	a = m.M
	if afv < 0 {
		goto f4
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Hk = *(*int32)(unsafe.Add(a, uint32(q1)))
	if Hk <= 1073741823 {
		goto n5
	}
	gG = b + 200
	goto O
nY:
	Hj = 102944
	goto nZ
n5:
	Hl = Hk + -1
	*(*int32)(unsafe.Add(a, uint32(q1))) = Hl
	Hm = b + 200
	if Hl == 0 {
		Hp = q1
		Hq = Hm
		goto gb
	}
	gG = Hm
	goto O
i:
	fl = 0
	h = l2
	i = bV
	j = ad
	k = e
	g = fl
	l = ew
	n = c
	o = fl
	p = fl
	q = fl
	r = fl
	s = fl
	t = bU
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = ex
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
f8:
	rd = Fn515(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rd
	gH = 268
	if rd == 0 {
		ew = gH
		ex = bu
		goto i
	}
	HG = m.Env.PyNumber_Or(m, c, rd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = HG
	if HG == 0 {
		ew = gH
		ex = bu
		goto i
	}
	re = *(*int32)(unsafe.Add(a, uint32(b)+192))
	HH = *(*int32)(unsafe.Add(a, uint32(re)))
	if 1073741823 < HH {
		goto ge
	}
	HI = HH + -1
	*(*int32)(unsafe.Add(a, uint32(re))) = HI
	if HI != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, re)
	a = m.M
ge:
	rf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rf
	rg = m.Env.PySet_New(m, rf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rg
	if rg == rf {
		ew = gH
		ex = bu
		goto i
	}
	afQ = m.G1
	afR = *(*int32)(unsafe.Add(a, uint32(afQ)+uint32(_consts[100])))
	afS = m.Env.PySet_Add(m, rg, afR)
	a = m.M
	if afS < 0 {
		ew = gH
		ex = bu
		goto i
	}
	afT = *(*int32)(unsafe.Add(a, uint32(b)+188))
	afU = *(*int32)(unsafe.Add(a, uint32(b)+192))
	HJ = m.Env.PyNumber_Or(m, afT, afU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = HJ
	if HJ == 0 {
		ew = gH
		ex = bu
		goto i
	}
	rh = *(*int32)(unsafe.Add(a, uint32(b)+188))
	HK = *(*int32)(unsafe.Add(a, uint32(rh)))
	if 1073741823 < HK {
		goto gf
	}
	HL = HK + -1
	*(*int32)(unsafe.Add(a, uint32(rh))) = HL
	if HL != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, rh)
	a = m.M
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	ri = *(*int32)(unsafe.Add(a, uint32(b)+192))
	HM = *(*int32)(unsafe.Add(a, uint32(ri)))
	if 1073741823 < HM {
		goto gg
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(ri))) = HN
	if HN != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, ri)
	a = m.M
gg:
	rj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rj
	cb = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = rj
	rk = m.Env.X_PyDict_NewPresized(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rk
	if rk == rj {
		goto c
	}
	afV = m.G1
	afW = *(*int32)(unsafe.Add(a, uint32(afV)+uint32(_consts[12])))
	afX = m.Env.PyDict_SetItem(m, rk, afW, d)
	a = m.M
	if afX < 0 {
		goto c
	}
	afY = m.G1
	afZ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	af0 = *(*int32)(unsafe.Add(a, uint32(afY)+uint32(_consts[10])))
	af1 = m.Env.PyDict_SetItem(m, afZ, af0, c)
	a = m.M
	if af1 < 0 {
		goto c
	}
	HO = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = HO
	if HO != 0 {
		goto n6
	}
	rl = 0
	sE = rl
	sF = 272
	sG = rl
	sH = rl
gh:
	Fn325(m, sG)
	a = m.M
	Fn325(m, sH)
	a = m.M
	bl = sE
	bm = sF
	bn = 0
b:
	sI = 0
	h = l2
	i = bV
	j = ad
	k = e
	g = bl
	l = bm
	n = c
	o = bn
	p = sI
	q = sI
	r = sI
	s = cb
	t = bU
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = bu
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
nR:
	afD = m.Env.PyObject_GetAttr(m, d, Hs)
	a = m.M
	q4 = afD
	goto nS
nV:
	afN = m.G5
	HE = *(*int32)(unsafe.Add(a, uint32(afN)))
	if 1073741823 < HE {
		goto gi
	}
	afO = m.G5
	HF = HE + -1
	*(*int32)(unsafe.Add(a, uint32(afO))) = HF
	if HF != 0 {
		goto gi
	}
	afP = m.G5
	m.Env.X_Py_Dealloc(m, afP)
	a = m.M
gi:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	bu = HD
	goto f8
g:
	g3 = 0
	h = l2
	i = bV
	j = ad
	k = e
	g = g3
	l = dH
	n = c
	o = g3
	p = g3
	q = g3
	r = g3
	s = cb
	t = bU
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = bu
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
c:
	dH = 270
	goto g
n6:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = 0
	af2 = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = af2
	HP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < HP {
		goto n7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = HP + 1
n7:
	HQ = 0
	j3 = b + 168
	j4 = HQ
	j5 = HQ
bS:
	*(*int32)(unsafe.Add(a, uint32(j3))) = 0
	j6 = j4
	j7 = j5
n8:
	HR = 273
	af3 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	HS = 1
	af4 = Fn502(m, c, af3, b+180, b+168, b+204, HS)
	a = m.M
	switch af4 + HS {
	case 0:
		sE = c
		sF = HR
		sG = j6
		sH = j7
		goto gh
	case 1:
		goto n9
	default:
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn325(m, j7)
	a = m.M
	rm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = rm
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn325(m, j6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = rm
	af5 = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(af5)+uint32(_consts[101])))
	af6 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	HU = *(*int32)(unsafe.Add(a, uint32(af6)+72))
	if HU == rm {
		goto oa
	}
	af7 = m.T0[HU].(func(*base.Module, int32, int32) int32)(m, b1, HT)
	a = m.M
	e6 = af7
ob:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e6
	if e6 == 0 {
		goto r
	}
	af9 = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(af9)+uint32(_consts[102])))
	aga = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	HW = *(*int32)(unsafe.Add(a, uint32(aga)+72))
	if HW == 0 {
		goto oc
	}
	agb = m.T0[HW].(func(*base.Module, int32, int32) int32)(m, e6, HV)
	a = m.M
	er = agb
od:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = er
	if er == 0 {
		goto r
	}
	rn = *(*int32)(unsafe.Add(a, uint32(b)+204))
	HX = *(*int32)(unsafe.Add(a, uint32(rn)))
	if 1073741823 < HX {
		goto gj
	}
	HY = HX + -1
	*(*int32)(unsafe.Add(a, uint32(rn))) = HY
	if HY != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, rn)
	a = m.M
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	HZ = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < HZ {
		goto gk
	}
	H0 = HZ + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = H0
	if H0 != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	agd = m.G5
	if er == agd {
		j6 = b1
		j7 = e5
		goto n8
	}
	age = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(age)+uint32(_consts[101])))
	agf = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	H2 = *(*int32)(unsafe.Add(a, uint32(agf)+72))
	if H2 == 0 {
		goto oe
	}
	agg = m.T0[H2].(func(*base.Module, int32, int32) int32)(m, b1, H1)
	a = m.M
	cI = agg
of:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cI
	if cI == 0 {
		goto r
	}
	agi = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(agi)+uint32(_consts[102])))
	agj = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	H4 = *(*int32)(unsafe.Add(a, uint32(agj)+72))
	if H4 == 0 {
		goto og
	}
	agk = m.T0[H4].(func(*base.Module, int32, int32) int32)(m, cI, H3)
	a = m.M
	ro = agk
oh:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ro
	if ro == 0 {
		goto r
	}
	H5 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < H5 {
		goto gl
	}
	H6 = H5 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = H6
	if H6 != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	agm = *(*int32)(unsafe.Add(a, uint32(b)+172))
	agn = *(*int32)(unsafe.Add(a, uint32(b)+204))
	ago = m.Env.PyDict_SetItem(m, agm, e5, agn)
	a = m.M
	if ago != 0 {
		goto r
	}
	rp = b + 204
	rq = *(*int32)(unsafe.Add(a, uint32(b)+204))
	H7 = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 1073741823 < H7 {
		j3 = rp
		j4 = b1
		j5 = e5
		goto bS
	}
	H8 = H7 + -1
	*(*int32)(unsafe.Add(a, uint32(rq))) = H8
	if H8 != 0 {
		j3 = rp
		j4 = b1
		j5 = e5
		goto bS
	}
	m.Env.X_Py_Dealloc(m, rq)
	a = m.M
	j3 = rp
	j4 = b1
	j5 = e5
	goto bS
r:
	sE = c
	sF = HR
	sG = b1
	sH = e5
	goto gh
n9:
	H9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H9 {
		goto gm
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Ia
	if Ia != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
gm:
	Fn325(m, j6)
	a = m.M
	Fn325(m, j7)
	a = m.M
	agp = m.G23
	gI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if agp == gI {
		goto gn
	}
	agq = m.G24
	if gI == agq {
		goto gn
	}
	agr = m.G5
	if gI != agr {
		goto oi
	}
gn:
	ags = m.G23
	Id = base.B2i32(gI == ags)
oj:
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	j8 = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if Id != 0 {
		goto ok
	}
	if 1073741823 < j8 {
		goto gp
	}
	Ie = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = Ie
	if Ie != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	agt = m.G5
	If = *(*int32)(unsafe.Add(a, uint32(agt)))
	if 1073741823 < If {
		goto ol
	}
	agu = m.G5
	*(*int32)(unsafe.Add(a, uint32(agu))) = If + 1
ol:
	Ig = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Ig
	Ij = Ig
om:
	agx = m.G1
	agy = *(*int32)(unsafe.Add(a, uint32(b)+192))
	agz = *(*int32)(unsafe.Add(a, uint32(agx)+uint32(_consts[103])))
	agA = m.Env.PyDict_SetItem(m, agy, agz, Ij)
	a = m.M
	if agA < 0 {
		goto c
	}
	rr = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Ik = *(*int32)(unsafe.Add(a, uint32(rr)))
	if 1073741823 < Ik {
		goto gq
	}
	Il = Ik + -1
	*(*int32)(unsafe.Add(a, uint32(rr))) = Il
	if Il != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, rr)
	a = m.M
gq:
	Im = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Im
	In = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = In
	if In != 0 {
		goto on
	}
	rs = 0
	sA = rs
	sB = rs
	sC = 276
	sD = rs
gr:
	Fn325(m, sA)
	a = m.M
	Fn325(m, sD)
	a = m.M
	bl = sB
	bm = sC
	bn = Im
	goto b
oa:
	af8 = m.Env.PyObject_GetAttr(m, b1, HT)
	a = m.M
	e6 = af8
	goto ob
oc:
	agc = m.Env.PyObject_GetAttr(m, e6, HV)
	a = m.M
	er = agc
	goto od
oe:
	agh = m.Env.PyObject_GetAttr(m, b1, H1)
	a = m.M
	cI = agh
	goto of
og:
	agl = m.Env.PyObject_GetAttr(m, cI, H3)
	a = m.M
	ro = agl
	goto oh
oi:
	Ib = m.Env.PyObject_IsTrue(m, gI)
	a = m.M
	if 0 <= Ib {
		Id = Ib
		goto oj
	}
	Ic = 0
	bl = Ic
	bm = 272
	bn = Ic
	goto b
ok:
	if 1073741823 < j8 {
		gK = gJ
		goto oo
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = j8 + 1
	agv = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gK = agv
oo:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gK
	Ih = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < Ih {
		goto gs
	}
	Ii = Ih + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = Ii
	if Ii != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
gs:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	agw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Ij = agw
	goto om
on:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	agB = m.Env.PyDict_Size(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = agB
	Io = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Io {
		goto op
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Io + 1
op:
	Ip = 0
	j9 = Ip
	ka = b + 204
	kb = Ip
bT:
	*(*int32)(unsafe.Add(a, uint32(ka))) = 0
	kc = j9
	kd = kb
oq:
	Iq = 277
	agC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	Ir = 1
	agD = Fn502(m, c, agC, b+196, b+204, b+168, Ir)
	a = m.M
	switch agD + Ir {
	case 0:
		sA = kc
		sB = c
		sC = Iq
		sD = kd
		goto gr
	case 1:
		goto or
	default:
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Fn325(m, kd)
	a = m.M
	Is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Is
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	Fn325(m, kc)
	a = m.M
	agE = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(agE)+uint32(_consts[101])))
	agF = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	Iu = *(*int32)(unsafe.Add(a, uint32(agF)+72))
	if Iu == Is {
		goto os
	}
	agG = m.T0[Iu].(func(*base.Module, int32, int32) int32)(m, b2, It)
	a = m.M
	cJ = agG
ot:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cJ
	if cJ == 0 {
		goto s
	}
	agI = m.G1
	Iv = *(*int32)(unsafe.Add(a, uint32(agI)+uint32(_consts[104])))
	agJ = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	Iw = *(*int32)(unsafe.Add(a, uint32(agJ)+72))
	if Iw == 0 {
		goto ou
	}
	agK = m.T0[Iw].(func(*base.Module, int32, int32) int32)(m, cJ, Iv)
	a = m.M
	ke = agK
ov:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ke
	if ke == 0 {
		goto s
	}
	Ix = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < Ix {
		gL = ke
		goto ow
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = Iy
	if Iy != 0 {
		goto ox
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
ox:
	agM = *(*int32)(unsafe.Add(a, uint32(b)+204))
	gL = agM
ow:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	Iz = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < Iz {
		goto gt
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = IA
	if IA != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
gt:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	agN = m.G5
	if gL == agN {
		kc = b2
		kd = e7
		goto oq
	}
	agO = m.G1
	IB = *(*int32)(unsafe.Add(a, uint32(agO)+uint32(_consts[101])))
	agP = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	IC = *(*int32)(unsafe.Add(a, uint32(agP)+72))
	if IC == 0 {
		goto oy
	}
	agQ = m.T0[IC].(func(*base.Module, int32, int32) int32)(m, b2, IB)
	a = m.M
	e8 = agQ
oz:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e8
	if e8 == 0 {
		goto s
	}
	agS = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(agS)+uint32(_consts[104])))
	agT = *(*int32)(unsafe.Add(a, uint32(e8)+4))
	IE = *(*int32)(unsafe.Add(a, uint32(agT)+72))
	if IE == 0 {
		goto oA
	}
	agU = m.T0[IE].(func(*base.Module, int32, int32) int32)(m, e8, ID)
	a = m.M
	es = agU
oB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = es
	if es == 0 {
		goto s
	}
	rt = *(*int32)(unsafe.Add(a, uint32(b)+204))
	IF = *(*int32)(unsafe.Add(a, uint32(rt)))
	if 1073741823 < IF {
		goto gu
	}
	IG = IF + -1
	*(*int32)(unsafe.Add(a, uint32(rt))) = IG
	if IG != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, rt)
	a = m.M
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	agW = *(*int32)(unsafe.Add(a, uint32(b)+172))
	agX = m.Env.PyDict_SetItem(m, agW, e7, es)
	a = m.M
	if agX != 0 {
		goto s
	}
	ru = b + 168
	IH = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < IH {
		j9 = b2
		ka = ru
		kb = e7
		goto bT
	}
	II = IH + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = II
	if II != 0 {
		j9 = b2
		ka = ru
		kb = e7
		goto bT
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
	j9 = b2
	ka = ru
	kb = e7
	goto bT
s:
	sA = b2
	sB = c
	sC = Iq
	sD = e7
	goto gr
or:
	IJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < IJ {
		goto gv
	}
	IK = IJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = IK
	if IK != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
gv:
	Fn325(m, kc)
	a = m.M
	Fn325(m, kd)
	a = m.M
	agY = m.G23
	gM = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if agY == gM {
		goto gw
	}
	agZ = m.G24
	if gM == agZ {
		goto gw
	}
	ag0 = m.G5
	if gM != ag0 {
		goto oC
	}
gw:
	ag1 = m.G23
	IN = base.B2i32(gM == ag1)
oD:
	gN = *(*int32)(unsafe.Add(a, uint32(b)+172))
	kf = *(*int32)(unsafe.Add(a, uint32(gN)))
	if IN != 0 {
		goto oE
	}
	if 1073741823 < kf {
		goto gx
	}
	IO = kf + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = IO
	if IO != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ag2 = m.G5
	IP = *(*int32)(unsafe.Add(a, uint32(ag2)))
	if 1073741823 < IP {
		goto oF
	}
	ag3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(ag3))) = IP + 1
oF:
	IQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = IQ
	IT = IQ
oG:
	ag6 = m.G1
	ag7 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ag8 = *(*int32)(unsafe.Add(a, uint32(ag6)+uint32(_consts[105])))
	ag9 = m.Env.PyDict_SetItem(m, ag7, ag8, IT)
	a = m.M
	if ag9 < 0 {
		goto c
	}
	rv = *(*int32)(unsafe.Add(a, uint32(b)+188))
	IU = *(*int32)(unsafe.Add(a, uint32(rv)))
	if 1073741823 < IU {
		goto gy
	}
	IV = IU + -1
	*(*int32)(unsafe.Add(a, uint32(rv))) = IV
	if IV != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, rv)
	a = m.M
gy:
	IW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = IW
	aha = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(aha)+uint32(_consts[106])))
	ahb = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	IY = *(*int32)(unsafe.Add(a, uint32(ahb)+72))
	if IY == IW {
		goto oH
	}
	ahc = m.T0[IY].(func(*base.Module, int32, int32) int32)(m, ae, IX)
	a = m.M
	kg = ahc
oI:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = kg
	if kg != 0 {
		goto oJ
	}
	IZ = 0
	bl = IZ
	bm = 280
	bn = IZ
	goto b
os:
	agH = m.Env.PyObject_GetAttr(m, b2, It)
	a = m.M
	cJ = agH
	goto ot
ou:
	agL = m.Env.PyObject_GetAttr(m, cJ, Iv)
	a = m.M
	ke = agL
	goto ov
oy:
	agR = m.Env.PyObject_GetAttr(m, b2, IB)
	a = m.M
	e8 = agR
	goto oz
oA:
	agV = m.Env.PyObject_GetAttr(m, e8, ID)
	a = m.M
	es = agV
	goto oB
oC:
	IL = m.Env.PyObject_IsTrue(m, gM)
	a = m.M
	if 0 <= IL {
		IN = IL
		goto oD
	}
	IM = 0
	bl = IM
	bm = 276
	bn = IM
	goto b
oE:
	if 1073741823 < kf {
		gO = gN
		goto oK
	}
	*(*int32)(unsafe.Add(a, uint32(gN))) = kf + 1
	ag4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	gO = ag4
oK:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gO
	IR = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < IR {
		goto gz
	}
	IS = IR + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = IS
	if IS != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
gz:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	ag5 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	IT = ag5
	goto oG
oH:
	ahd = m.Env.PyObject_GetAttr(m, ae, IX)
	a = m.M
	kg = ahd
	goto oI
oJ:
	ahe = m.G1
	ahf = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ahg = *(*int32)(unsafe.Add(a, uint32(ahe)+uint32(_consts[14])))
	ahh = m.Env.PyDict_SetItem(m, ahf, ahg, kg)
	a = m.M
	if ahh < 0 {
		goto c
	}
	rw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	I0 = *(*int32)(unsafe.Add(a, uint32(rw)))
	if 1073741823 < I0 {
		goto gA
	}
	I1 = I0 + -1
	*(*int32)(unsafe.Add(a, uint32(rw))) = I1
	if I1 != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, rw)
	a = m.M
gA:
	rx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = rx
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rx
	ry = 281
	ahi = m.G1
	ahj = *(*int32)(unsafe.Add(a, uint32(ahi)+uint32(_consts[107])))
	cc = Fn344(m, ahj)
	a = m.M
	if cc == rx {
		dH = ry
		goto g
	}
	e9 = Fn510(m, ai, bU, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e9
	if e9 == 0 {
		bl = cc
		bm = 282
		bn = 0
		goto b
	}
	gP = 0
	gQ = m.G1
	ahk = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[108])))
	ahl = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[43])))
	ahm = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[2])))
	ahn = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[109])))
	I2 = Fn346(m, gQ+676596, gP, ahk, gP, ahl, ahm, ahn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = I2
	if I2 == 0 {
		bl = cc
		bm = 283
		bn = gP
		goto b
	}
	aho = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	ahp = m.G28
	if aho == ahp {
		goto oL
	}
	kh = -2147483647
	dD = cc
	ki = aB
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = e9
	ahq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ahq
	ahr = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ahr
	ahs = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(ahs)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dE
	if dE != 0 {
		goto oM
	}
	bl = dD
	bm = ry
	bn = gP
	goto b
oL:
	rz = *(*int32)(unsafe.Add(a, uint32(cc)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = rz
	gR = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	I3 = *(*int32)(unsafe.Add(a, uint32(rz)))
	if 1073741823 < I3 {
		goto oN
	}
	*(*int32)(unsafe.Add(a, uint32(rz))) = I3 + 1
oN:
	I4 = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < I4 {
		goto oO
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = I4 + 1
oO:
	rA = 2
	rB = b + 128
	I5 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < I5 {
		kh = rA
		dD = gR
		ki = rB
		goto bU
	}
	I6 = I5 + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = I6
	if I6 != 0 {
		kh = rA
		dD = gR
		ki = rB
		goto bU
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
	kh = rA
	dD = gR
	ki = rB
	goto bU
oM:
	I7 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < I7 {
		goto oP
	}
	*(*int32)(unsafe.Add(a, uint32(dE))) = I7 + 1
oP:
	aht = m.Env.PyObject_Vectorcall(m, dD, ki, kh, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aht
	ahu = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn325(m, ahu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	I8 = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < I8 {
		goto gB
	}
	I9 = I8 + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = I9
	if I9 != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
gB:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	rC = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Ja = *(*int32)(unsafe.Add(a, uint32(rC)))
	if 1073741823 < Ja {
		goto gC
	}
	Jb = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(rC))) = Jb
	if Jb != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, rC)
	a = m.M
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Jc = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < Jc {
		goto gD
	}
	Jd = Jc + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = Jd
	if Jd != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	Je = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < Je {
		goto gE
	}
	Jf = Je + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = Jf
	if Jf != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
gE:
	Jg = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if Jg == 0 {
		bl = 0
		bm = ry
		bn = gP
		goto b
	}
	ahv = m.G1
	ahw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ahx = *(*int32)(unsafe.Add(a, uint32(ahv)+uint32(_consts[15])))
	ahy = m.Env.PyDict_SetItem(m, ahw, ahx, Jg)
	a = m.M
	if ahy < 0 {
		goto c
	}
	rD = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Jh = *(*int32)(unsafe.Add(a, uint32(rD)))
	if 1073741823 < Jh {
		goto gF
	}
	Ji = Jh + -1
	*(*int32)(unsafe.Add(a, uint32(rD))) = Ji
	if Ji != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, rD)
	a = m.M
gF:
	Jj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Jj
	ahz = m.G1
	ahA = *(*int32)(unsafe.Add(a, uint32(ahz)+uint32(_consts[107])))
	Jk = Fn344(m, ahA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Jk
	rE = 285
	if Jk == Jj {
		dH = rE
		goto g
	}
	Jl = Fn510(m, ah, bV, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Jl
	if Jl == 0 {
		Jm = 0
		bl = Jm
		bm = 286
		bn = Jm
		goto b
	}
	gS = m.G1
	Jn = 0
	ahB = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[108])))
	ahC = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[43])))
	ahD = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[2])))
	ahE = *(*int32)(unsafe.Add(a, uint32(gS)+uint32(_consts[111])))
	fa = Fn346(m, gS+676612, Jn, ahB, Jn, ahC, ahD, ahE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fa
	if fa == 0 {
		Jo = 0
		bl = Jo
		bm = 287
		bn = Jo
		goto b
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+184))
	ahF = *(*int32)(unsafe.Add(a, uint32(et)+4))
	ahG = m.G28
	if ahF == ahG {
		goto oQ
	}
	kk = 0
	gT = et
	Jt = -2147483647
	Ju = aB
oR:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kk
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fa
	ahH = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ahH
	ahI = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(ahI)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gU
	if gU != 0 {
		goto oS
	}
	bl = kk
	bm = rE
	bn = 0
	goto b
oQ:
	kj = *(*int32)(unsafe.Add(a, uint32(et)+8))
	rF = *(*int32)(unsafe.Add(a, uint32(et)+12))
	Jp = *(*int32)(unsafe.Add(a, uint32(rF)))
	if 1073741823 < Jp {
		goto oT
	}
	*(*int32)(unsafe.Add(a, uint32(rF))) = Jp + 1
oT:
	Jq = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < Jq {
		goto oU
	}
	*(*int32)(unsafe.Add(a, uint32(kj))) = Jq + 1
oU:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = kj
	Jr = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < Jr {
		goto gG
	}
	Js = Jr + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = Js
	if Js != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
gG:
	kk = rF
	gT = kj
	Jt = 2
	Ju = b + 128
	goto oR
oS:
	Jv = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < Jv {
		Jw = gU
		goto oV
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = Jv + 1
	ahJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Jw = ahJ
oV:
	ahK = m.Env.PyObject_Vectorcall(m, gT, Ju, Jt, Jw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ahK
	Fn325(m, kk)
	a = m.M
	rG = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Jx = *(*int32)(unsafe.Add(a, uint32(rG)))
	if 1073741823 < Jx {
		goto gH
	}
	Jy = Jx + -1
	*(*int32)(unsafe.Add(a, uint32(rG))) = Jy
	if Jy != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, rG)
	a = m.M
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	Jz = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < Jz {
		goto gI
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = JA
	if JA != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
gI:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	rH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	JB = *(*int32)(unsafe.Add(a, uint32(rH)))
	if 1073741823 < JB {
		goto gJ
	}
	JC = JB + -1
	*(*int32)(unsafe.Add(a, uint32(rH))) = JC
	if JC != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, rH)
	a = m.M
gJ:
	JD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = JD
	JE = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < JE {
		goto gK
	}
	JF = JE + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = JF
	if JF != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	JG = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if JG == 0 {
		bl = JD
		bm = rE
		bn = 0
		goto b
	}
	ahL = m.G1
	ahM = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ahN = *(*int32)(unsafe.Add(a, uint32(ahL)+uint32(_consts[16])))
	ahO = m.Env.PyDict_SetItem(m, ahM, ahN, JG)
	a = m.M
	if ahO < 0 {
		goto c
	}
	rI = *(*int32)(unsafe.Add(a, uint32(b)+188))
	JH = *(*int32)(unsafe.Add(a, uint32(rI)))
	if 1073741823 < JH {
		goto gL
	}
	JI = JH + -1
	*(*int32)(unsafe.Add(a, uint32(rI))) = JI
	if JI != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, rI)
	a = m.M
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	rJ = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rJ
	if rJ == 0 {
		JJ = 0
		bl = JJ
		bm = 289
		bn = JJ
		goto b
	}
	ahP = m.G1
	ahQ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ahR = *(*int32)(unsafe.Add(a, uint32(ahP)+uint32(_consts[112])))
	ahS = m.Env.PyDict_SetItem(m, ahQ, ahR, rJ)
	a = m.M
	if ahS < 0 {
		goto c
	}
	rK = *(*int32)(unsafe.Add(a, uint32(b)+188))
	JK = *(*int32)(unsafe.Add(a, uint32(rK)))
	if 1073741823 < JK {
		goto gM
	}
	JL = JK + -1
	*(*int32)(unsafe.Add(a, uint32(rK))) = JL
	if JL != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, rK)
	a = m.M
gM:
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = gV
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = gV
	ahT = m.G1
	ahU = *(*int32)(unsafe.Add(a, uint32(ahT)+uint32(_consts[113])))
	ahV = Fn345(m, ahU, b+132, -2147483647, gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ahV
	Fn325(m, gV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gV
	JM = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if JM == 0 {
		JN = 0
		bl = JN
		bm = 290
		bn = JN
		goto b
	}
	ahW = m.G1
	ahX = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ahY = *(*int32)(unsafe.Add(a, uint32(ahW)+uint32(_consts[114])))
	ahZ = m.Env.PyDict_SetItem(m, ahX, ahY, JM)
	a = m.M
	if ahZ < 0 {
		goto c
	}
	rL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	JO = *(*int32)(unsafe.Add(a, uint32(rL)))
	if 1073741823 < JO {
		goto gN
	}
	JP = JO + -1
	*(*int32)(unsafe.Add(a, uint32(rL))) = JP
	if JP != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, rL)
	a = m.M
gN:
	JQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = JQ
	ah0 = m.G1
	ah1 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ah2 = *(*int32)(unsafe.Add(a, uint32(ah0)+uint32(_consts[115])))
	ah3 = m.Env.PyDict_SetItem(m, ah1, ah2, bf)
	a = m.M
	if ah3 < JQ {
		goto c
	}
	rM = m.Env.PyDict_Copy(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rM
	rN = 292
	if rM == 0 {
		dH = rN
		goto g
	}
	ah4 = m.Env.PyDict_Update(m, rM, f)
	a = m.M
	if -1 < ah4 {
		goto oW
	}
	ah5 = m.G4
	ah6 = *(*int32)(unsafe.Add(a, uint32(ah5)))
	ah7 = m.Env.PyErr_ExceptionMatches(m, ah6)
	a = m.M
	if ah7 == 0 {
		dH = rN
		goto g
	}
	ah8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ah9 = *(*int32)(unsafe.Add(a, uint32(ah8)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = ah9
	aia = m.G1
	aib = m.G15
	aic = *(*int32)(unsafe.Add(a, uint32(aib)))
	aid = m.Env.PyErr_Format(m, aic, aia+46014, b)
	a = m.M
	JR = 0
	bl = JR
	bm = rN
	bn = JR
	goto b
oW:
	aie = m.G1
	aif = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aig = *(*int32)(unsafe.Add(a, uint32(aie)+uint32(_consts[17])))
	aih = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aii = m.Env.PyDict_SetItem(m, aif, aig, aih)
	a = m.M
	if aii < 0 {
		goto c
	}
	rO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	JS = *(*int32)(unsafe.Add(a, uint32(rO)))
	if 1073741823 < JS {
		goto gO
	}
	JT = JS + -1
	*(*int32)(unsafe.Add(a, uint32(rO))) = JT
	if JT != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, rO)
	a = m.M
gO:
	JU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = JU
	rP = Fn515(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rP
	JV = 293
	if rP == JU {
		dH = JV
		goto g
	}
	fb = m.Env.PyNumber_Or(m, ag, rP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fb
	if fb == 0 {
		dH = JV
		goto g
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+188))
	JW = *(*int32)(unsafe.Add(a, uint32(rQ)))
	if 1073741823 < JW {
		goto gP
	}
	JX = JW + -1
	*(*int32)(unsafe.Add(a, uint32(rQ))) = JX
	if JX != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, rQ)
	a = m.M
gP:
	JY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = JY
	aij = m.G1
	aik = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ail = *(*int32)(unsafe.Add(a, uint32(aij)+uint32(_consts[100])))
	aim = m.Env.PyDict_SetItem(m, aik, ail, fb)
	a = m.M
	if aim < JY {
		goto c
	}
	JZ = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < JZ {
		goto gQ
	}
	J0 = JZ + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = J0
	if J0 != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
gQ:
	J1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = J1
	ain = m.G1
	aio = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aip = *(*int32)(unsafe.Add(a, uint32(ain)+uint32(_consts[19])))
	aiq = m.Env.PyDict_SetItem(m, aio, aip, bu)
	a = m.M
	if aiq < J1 {
		goto c
	}
	air = m.G1
	ais = *(*int32)(unsafe.Add(a, uint32(b)+192))
	ait = *(*int32)(unsafe.Add(a, uint32(air)+uint32(_consts[18])))
	aiu = m.Env.PyDict_SetItem(m, ais, ait, ac)
	a = m.M
	if aiu < 0 {
		goto c
	}
	aiv = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aiv
	gW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = gW
	J2 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = J2
	if J2 == gW {
		fd = gW
		fe = gW
		goto t
	}
	rR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = rR
	aiw = m.G5
	if l4 != aiw {
		goto oX
	}
	J3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J3 + 16104
	aix = m.G4
	aiy = *(*int32)(unsafe.Add(a, uint32(aix)))
	aiz = m.Env.PyErr_Format(m, aiy, J3+102649, b+16)
	a = m.M
	fd = rR
	fe = 0
t:
	Fn325(m, fe)
	a = m.M
	Fn325(m, fd)
	a = m.M
	bl = gW
	bm = 296
	bn = 0
	goto b
oY:
	J6 = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < J6 {
		goto gR
	}
	J7 = J6 + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = J7
	if J7 != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
gR:
	J8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = J8
	Fn325(m, gZ)
	a = m.M
	Fn325(m, gY)
	a = m.M
	aiI = *(*int32)(unsafe.Add(a, uint32(b)+200))
	aiJ = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aiK = m.Env.PyDict_Update(m, aiI, aiJ)
	a = m.M
	if J8 <= aiK {
		goto oZ
	}
	J9 = 296
	aiL = m.G4
	aiM = *(*int32)(unsafe.Add(a, uint32(aiL)))
	aiN = m.Env.PyErr_ExceptionMatches(m, aiM)
	a = m.M
	if aiN == 0 {
		dH = J9
		goto g
	}
	aiO = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aiP = *(*int32)(unsafe.Add(a, uint32(aiO)+4))
	aiQ = *(*int32)(unsafe.Add(a, uint32(aiP)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aiQ
	aiR = m.G1
	aiS = m.G15
	aiT = *(*int32)(unsafe.Add(a, uint32(aiS)))
	aiU = m.Env.PyErr_Format(m, aiT, aiR+46014, b+32)
	a = m.M
	Ka = 0
	bl = Ka
	bm = J9
	bn = Ka
	goto b
oX:
	rS = 0
	aiA = m.G1
	aiB = *(*int32)(unsafe.Add(a, uint32(aiA)+uint32(_consts[67])))
	J4 = Fn505(m, l4, rS, aiB, b+196, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = J4
	if J4 == rS {
		fd = rR
		fe = rS
		goto t
	}
	aiC = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn325(m, aiC)
	a = m.M
	gX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gX
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rT
	aiD = *(*int32)(unsafe.Add(a, uint32(b)+176))
	gY = rT
	gZ = rT
gS:
	aiE = *(*int32)(unsafe.Add(a, uint32(b)+196))
	aiF = Fn502(m, gX, aiE, b+180, b+188, b+172, aiD)
	a = m.M
	switch aiF + 1 {
	case 0:
		fd = gY
		fe = gZ
		goto t
	case 1:
		goto oY
	default:
	}
	fc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn325(m, gZ)
	a = m.M
	rU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rU
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn325(m, gY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = rU
	J5 = m.Env.PySequence_Contains(m, cb, fc)
	a = m.M
	if rU <= J5 {
		goto o0
	}
	fd = g0
	fe = fc
	goto t
o1:
	fd = g0
	fe = fc
	goto t
o0:
	if J5 != 0 {
		gY = g0
		gZ = fc
		goto gS
	}
	aiG = *(*int32)(unsafe.Add(a, uint32(b)+192))
	aiH = m.Env.PyDict_SetItem(m, aiG, fc, g0)
	a = m.M
	if aiH == 0 {
		gY = g0
		gZ = fc
		goto gS
	}
	goto o1
oZ:
	rV = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Kb = *(*int32)(unsafe.Add(a, uint32(rV)))
	if 1073741823 < Kb {
		goto gT
	}
	Kc = Kb + -1
	*(*int32)(unsafe.Add(a, uint32(rV))) = Kc
	if Kc != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, rV)
	a = m.M
gT:
	kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = kl
	cK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = kl
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = kl
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g1
	if g1 == 0 {
		aiV = m.G1
		aiW = m.G6
		aiX = *(*int32)(unsafe.Add(a, uint32(aiW)))
		m.Env.PyErr_SetString(m, aiX, aiV+42410)
		a = m.M
		km = 0
		h = l2
		i = bV
		j = ad
		k = e
		g = km
		l = 299
		n = c
		o = km
		p = km
		q = km
		r = cK
		s = cb
		t = bU
		u = bt
		v = bf
		w = a2
		x = a3
		y = a4
		z = a5
		A = a6
		B = a7
		C = a8
		D = a9
		E = ba
		F = bb
		G = bc
		H = bd
		I = be
		J = aD
		K = as
		L = av
		N = ae
		O = aj
		P = am
		Q = al
		R = af
		S = bu
		T = ac
		U = ag
		V = ab
		W = f
		X = ah
		Y = ai
		Z = ar
		aa = d
		goto a
	}
	Kd = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < Kd {
		Ke = g1
		Kf = kl
		goto o2
	}
	*(*int32)(unsafe.Add(a, uint32(g1))) = Kd + 1
	aiY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	aiZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Ke = aiY
	Kf = aiZ
o2:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Ke
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Kf
	ai0 = m.G1
	ai1 = *(*int32)(unsafe.Add(a, uint32(ai0)+uint32(_consts[116])))
	Kg = 0
	dF = Fn345(m, ai1, b+132, -2147483646, Kg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dF
	ai2 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn325(m, ai2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Kg
	rW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Kh = *(*int32)(unsafe.Add(a, uint32(rW)))
	if 1073741823 < Kh {
		goto gU
	}
	Ki = Kh + -1
	*(*int32)(unsafe.Add(a, uint32(rW))) = Ki
	if Ki != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, rW)
	a = m.M
gU:
	Kj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Kj
	if dF == Kj {
		goto P
	}
	ai3 = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(ai3)+uint32(_consts[117])))
	ai4 = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	Kl = *(*int32)(unsafe.Add(a, uint32(ai4)+72))
	if Kl == 0 {
		goto o3
	}
	ai5 = m.T0[Kl].(func(*base.Module, int32, int32) int32)(m, dF, Kk)
	a = m.M
	rX = ai5
o4:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = rX
	if rX == 0 {
		goto P
	}
	Km = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < Km {
		goto gV
	}
	Kn = Km + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = Kn
	if Kn != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
gV:
	ff = m.Env.PyDict_Copy(m, l5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ff
	if ff == 0 {
		goto P
	}
	rY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ai7 = *(*int32)(unsafe.Add(a, uint32(rY)+4))
	ai8 = m.G28
	if ai7 == ai8 {
		goto o5
	}
	kn = -2147483644
	ko = h0
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l1
	ai9 = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai9
	aja = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ajb = Fn345(m, aja, ko, kn, ff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ajb
	ajc = *(*int32)(unsafe.Add(a, uint32(b)+192))
	Fn325(m, ajc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	Ks = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < Ks {
		goto gW
	}
	Kt = Ks + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = Kt
	if Kt != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
gW:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Ku = *(*int32)(unsafe.Add(a, uint32(r4)))
	if 1073741823 < Ku {
		goto gX
	}
	Kv = Ku + -1
	*(*int32)(unsafe.Add(a, uint32(r4))) = Kv
	if Kv != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, r4)
	a = m.M
gX:
	Kw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Kw
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if aZ == Kw {
		goto P
	}
	r5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = r5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = r5
	ajd = m.G1
	aje = *(*int32)(unsafe.Add(a, uint32(ajd)+uint32(_consts[118])))
	cL = Fn344(m, aje)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cL
	fg = 301
	if cL == r5 {
		bW = fg
		goto d
	}
	Kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = Kx
	ajf = m.G1
	ajg = *(*int32)(unsafe.Add(a, uint32(ajf)+uint32(_consts[119])))
	cM = Fn344(m, ajg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cM
	if cM == Kx {
		bW = fg
		goto d
	}
	ajh = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(ajh)+uint32(_consts[120])))
	aji = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	Kz = *(*int32)(unsafe.Add(a, uint32(aji)+72))
	if Kz == 0 {
		goto o6
	}
	ajj = m.T0[Kz].(func(*base.Module, int32, int32) int32)(m, aZ, Ky)
	a = m.M
	r6 = ajj
o7:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = r6
	if r6 == 0 {
		bW = fg
		goto d
	}
	ajl = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	ajm = m.G28
	if ajl == ajm {
		goto o8
	}
	kp = -2147483645
	eu = cM
	kq = h0
bW:
	ajn = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ajn
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c
	ajo = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ajo
	KE = 0
	ajp = Fn345(m, eu, kq, kp, KE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ajp
	ajq = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Fn325(m, ajq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = KE
	sa = *(*int32)(unsafe.Add(a, uint32(b)+204))
	KF = *(*int32)(unsafe.Add(a, uint32(sa)))
	if 1073741823 < KF {
		goto gY
	}
	KG = KF + -1
	*(*int32)(unsafe.Add(a, uint32(sa))) = KG
	if KG != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, sa)
	a = m.M
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = 0
	KH = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < KH {
		goto gZ
	}
	KI = KH + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = KI
	if KI != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
gZ:
	KJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = KJ
	ajr = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if ajr == KJ {
		bW = fg
		goto d
	}
	ajs = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	ajt = m.G28
	if ajs == ajt {
		goto o9
	}
	ev = cL
	kr = -2147483646
	ks = aB
bX:
	aju = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aju
	ajv = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ajv
	ajw = m.G1
	ajx = *(*int32)(unsafe.Add(a, uint32(ajw)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ajx
	KO = 0
	ajy = Fn345(m, ev, ks, kr, KO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ajy
	ajz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn325(m, ajz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = KO
	se = *(*int32)(unsafe.Add(a, uint32(b)+192))
	KP = *(*int32)(unsafe.Add(a, uint32(se)))
	if 1073741823 < KP {
		goto g0
	}
	KQ = KP + -1
	*(*int32)(unsafe.Add(a, uint32(se))) = KQ
	if KQ != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, se)
	a = m.M
g0:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	KR = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < KR {
		goto g1
	}
	KS = KR + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = KS
	if KS != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
g1:
	KT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = KT
	sf = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if sf == KT {
		bW = fg
		goto d
	}
	ajA = m.G1
	KU = *(*int32)(unsafe.Add(a, uint32(ajA)+uint32(_consts[121])))
	ajB = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	KV = *(*int32)(unsafe.Add(a, uint32(ajB)+76))
	if KV == 0 {
		goto pa
	}
	ajC = m.T0[KV].(func(*base.Module, int32, int32, int32) int32)(m, aZ, KU, sf)
	a = m.M
	KW = ajC
pb:
	if KW < 0 {
		bW = fg
		goto d
	}
	sg = *(*int32)(unsafe.Add(a, uint32(b)+200))
	KX = *(*int32)(unsafe.Add(a, uint32(sg)))
	if 1073741823 < KX {
		goto g2
	}
	KY = KX + -1
	*(*int32)(unsafe.Add(a, uint32(sg))) = KY
	if KY != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, sg)
	a = m.M
g2:
	KZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = KZ
	ajE = m.G1
	ajF = *(*int32)(unsafe.Add(a, uint32(ajE)+uint32(_consts[7])))
	dG = Fn344(m, ajF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = dG
	K0 = 303
	if dG == KZ {
		bW = K0
		goto d
	}
	ajG = m.G23
	if dG == ajG {
		goto g3
	}
	ajH = m.G24
	if dG == ajH {
		goto g3
	}
	ajI = m.G5
	if dG != ajI {
		goto pc
	}
g3:
	ajJ = m.G23
	kt = dG
	K2 = base.B2i32(dG != ajJ)
pd:
	K3 = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < K3 {
		goto g4
	}
	K4 = K3 + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = K4
	if K4 != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
g4:
	K5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = K5
	if K2 == K5 {
		goto pe
	}
	sh = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = sh
	si = 306
	if sh == 0 {
		bW = si
		goto d
	}
	ajL = m.G1
	ajM = *(*int32)(unsafe.Add(a, uint32(ajL)+uint32(_consts[51])))
	K6 = Fn516(m, aZ, ajM, sh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = K6
	if K6 == 0 {
		bW = si
		goto d
	}
	sj = *(*int32)(unsafe.Add(a, uint32(b)+192))
	K7 = *(*int32)(unsafe.Add(a, uint32(sj)))
	if 1073741823 < K7 {
		goto g5
	}
	K8 = K7 + -1
	*(*int32)(unsafe.Add(a, uint32(sj))) = K8
	if K8 != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, sj)
	a = m.M
g5:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	ku = *(*int32)(unsafe.Add(a, uint32(b)+188))
	K9 = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < K9 {
		goto pf
	}
	*(*int32)(unsafe.Add(a, uint32(ku))) = K9 + 1
pf:
	sk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = sk
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ku
	ajN = m.G1
	ajO = *(*int32)(unsafe.Add(a, uint32(ajN)+uint32(_consts[122])))
	ajP = m.Env.PyObject_VectorcallMethod(m, ajO, b+128, int32(-2147483647), sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ajP
	Fn325(m, ku)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = sk
	sl = *(*int32)(unsafe.Add(a, uint32(b)+188))
	La = *(*int32)(unsafe.Add(a, uint32(sl)))
	if 1073741823 < La {
		goto g6
	}
	Lb = La + -1
	*(*int32)(unsafe.Add(a, uint32(sl))) = Lb
	if Lb != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, sl)
	a = m.M
g6:
	Lc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Lc
	kv = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if kv == Lc {
		bW = si
		goto d
	}
	Ld = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < Ld {
		goto g7
	}
	Le = Ld + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = Le
	if Le != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
g7:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
pe:
	ajQ = m.G23
	if af == ajQ {
		goto g8
	}
	ajR = m.G24
	if af == ajR {
		goto g8
	}
	ajS = m.G5
	if af != ajS {
		goto pg
	}
g8:
	ajT = m.G23
	Lg = base.B2i32(af == ajT)
ph:
	if Lg == 0 {
		goto g9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = aZ
	Lh = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Lh {
		Li = aZ
		goto pi
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Lh + 1
	ajU = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Li = ajU
pi:
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = sm
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Li
	ajV = m.G1
	ajW = *(*int32)(unsafe.Add(a, uint32(ajV)+uint32(_consts[123])))
	ajX = m.Env.PyObject_VectorcallMethod(m, ajW, b+128, int32(-2147483647), sm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ajX
	ajY = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn325(m, ajY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = sm
	kw = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if kw != 0 {
		goto pj
	}
	Lj = 309
pk:
	sn = 0
	h = l2
	i = bV
	j = ad
	k = e
	g = sn
	l = Lj
	n = c
	o = sn
	p = sn
	q = aZ
	r = cK
	s = cb
	t = bU
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = bu
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
P:
	kC = 0
	h = l2
	i = bV
	j = ad
	k = e
	g = kC
	l = 299
	n = c
	o = kC
	p = kC
	q = kC
	r = cK
	s = cb
	t = bU
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = bu
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
o3:
	ai6 = m.Env.PyObject_GetAttr(m, dF, Kk)
	a = m.M
	rX = ai6
	goto o4
o5:
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rZ
	r0 = *(*int32)(unsafe.Add(a, uint32(rY)+8))
	Ko = *(*int32)(unsafe.Add(a, uint32(rZ)))
	if 1073741823 < Ko {
		goto pl
	}
	*(*int32)(unsafe.Add(a, uint32(rZ))) = Ko + 1
pl:
	Kp = *(*int32)(unsafe.Add(a, uint32(r0)))
	if 1073741823 < Kp {
		goto pm
	}
	*(*int32)(unsafe.Add(a, uint32(r0))) = Kp + 1
pm:
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = r0
	r2 = 5
	r3 = b + 128
	Kq = *(*int32)(unsafe.Add(a, uint32(r1)))
	if 1073741823 < Kq {
		kn = r2
		ko = r3
		goto bV
	}
	Kr = Kq + -1
	*(*int32)(unsafe.Add(a, uint32(r1))) = Kr
	if Kr != 0 {
		kn = r2
		ko = r3
		goto bV
	}
	m.Env.X_Py_Dealloc(m, r1)
	a = m.M
	kn = r2
	ko = r3
	goto bV
d:
	sz = 0
	h = l2
	i = bV
	j = ad
	k = e
	g = sz
	l = bW
	n = c
	o = sz
	p = sz
	q = aZ
	r = cK
	s = cb
	t = bU
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = bu
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
o6:
	ajk = m.Env.PyObject_GetAttr(m, aZ, Ky)
	a = m.M
	r6 = ajk
	goto o7
o8:
	r7 = *(*int32)(unsafe.Add(a, uint32(cM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = r7
	fh = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	KA = *(*int32)(unsafe.Add(a, uint32(r7)))
	if 1073741823 < KA {
		goto pn
	}
	*(*int32)(unsafe.Add(a, uint32(r7))) = KA + 1
pn:
	KB = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < KB {
		goto po
	}
	*(*int32)(unsafe.Add(a, uint32(fh))) = KB + 1
po:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fh
	r8 = 4
	r9 = b + 128
	KC = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < KC {
		kp = r8
		eu = fh
		kq = r9
		goto bW
	}
	KD = KC + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = KD
	if KD != 0 {
		kp = r8
		eu = fh
		kq = r9
		goto bW
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	kp = r8
	eu = fh
	kq = r9
	goto bW
o9:
	sb = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = sb
	fi = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	KK = *(*int32)(unsafe.Add(a, uint32(sb)))
	if 1073741823 < KK {
		goto pp
	}
	*(*int32)(unsafe.Add(a, uint32(sb))) = KK + 1
pp:
	KL = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < KL {
		goto pq
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = KL + 1
pq:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fi
	sc = 3
	sd = b + 128
	KM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < KM {
		ev = fi
		kr = sc
		ks = sd
		goto bX
	}
	KN = KM + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = KN
	if KN != 0 {
		ev = fi
		kr = sc
		ks = sd
		goto bX
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	ev = fi
	kr = sc
	ks = sd
	goto bX
pa:
	ajD = m.Env.PyObject_SetAttr(m, aZ, KU, sf)
	a = m.M
	KW = ajD
	goto pb
pc:
	K1 = m.Env.PyObject_IsTrue(m, dG)
	a = m.M
	if K1 < 0 {
		bW = K0
		goto d
	}
	ajK = *(*int32)(unsafe.Add(a, uint32(b)+200))
	kt = ajK
	K2 = base.B2i32(K1 == 0)
	goto pd
g9:
	so = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = so
	ajZ = m.G1
	aj0 = *(*int32)(unsafe.Add(a, uint32(ajZ)+uint32(_consts[67])))
	Lm = Fn505(m, l4, so, aj0, b+180, b+176)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Lm
	Ln = 313
	if Lm == so {
		bW = Ln
		goto d
	}
	aj1 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	Fn325(m, aj1)
	a = m.M
	Lo = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = Lo
	kx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = kx
	fj = l2
	Lp = Lo
	fk = kx
	ky = kx
pr:
	aj2 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	aj3 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	aj4 = Fn502(m, Lp, aj2, b+196, b+188, b+184, aj3)
	a = m.M
	switch aj4 + 1 {
	case 0:
		h = fj
		i = bV
		j = ad
		k = e
		g = kx
		l = Ln
		n = c
		o = fk
		p = ky
		q = aZ
		r = cK
		s = cb
		t = bU
		u = bt
		v = bf
		w = a2
		x = a3
		y = a4
		z = a5
		A = a6
		B = a7
		C = a8
		D = a9
		E = ba
		F = bb
		G = bc
		H = bd
		I = be
		J = aD
		K = as
		L = av
		N = ae
		O = aj
		P = am
		Q = al
		R = af
		S = bu
		T = ac
		U = ag
		V = ab
		W = f
		X = ah
		Y = ai
		Z = ar
		aa = d
		goto a
	case 1:
		goto ps
	default:
	}
	kz = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Lq = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < Lq {
		goto ha
	}
	Lr = Lq + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = Lr
	if Lr != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
ha:
	sp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = sp
	sq = *(*int32)(unsafe.Add(a, uint32(b)+184))
	Fn325(m, ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = sp
	Ls = m.Env.PyDict_Contains(m, cK, kz)
	a = m.M
	if sp <= Ls {
		goto pt
	}
	LI = 314
pu:
	LJ = 0
	LK = LI
	LL = fk
pv:
	h = kz
	i = bV
	j = ad
	k = e
	g = LJ
	l = LK
	n = c
	o = LL
	p = sq
	q = aZ
	r = cK
	s = cb
	t = bU
	u = bt
	v = bf
	w = a2
	x = a3
	y = a4
	z = a5
	A = a6
	B = a7
	C = a8
	D = a9
	E = ba
	F = bb
	G = bc
	H = bd
	I = be
	J = aD
	K = as
	L = av
	N = ae
	O = aj
	P = am
	Q = al
	R = af
	S = bu
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = ar
	aa = d
	goto a
pj:
	Lk = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < Lk {
		goto hb
	}
	Ll = Lk + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = Ll
	if Ll != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
hb:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	goto g9
pg:
	Lf = m.Env.PyObject_IsTrue(m, af)
	a = m.M
	if 0 <= Lf {
		Lg = Lf
		goto ph
	}
	Lj = 308
	goto pk
ps:
	sy = *(*int32)(unsafe.Add(a, uint32(b)+200))
	LF = *(*int32)(unsafe.Add(a, uint32(sy)))
	if 1073741823 < LF {
		goto hc
	}
	LG = LF + -1
	*(*int32)(unsafe.Add(a, uint32(sy))) = LG
	if LG != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, sy)
	a = m.M
hc:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 0
	LH = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < LH {
		goto pw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = LH + 1
pw:
	hf = fj
	ST = aZ
	hg = bV
	hh = ad
	l8 = e
	hi = c
	hj = fk
	hk = ky
	hl = aZ
	hm = cK
	hn = cb
	ho = bU
	hp = bt
	hq = bf
	hr = a2
	hs = a3
	ht = a4
	hu = a5
	hv = a6
	hw = a7
	hx = a8
	hy = a9
	hz = ba
	hA = bb
	hB = bc
	hC = bd
	hD = be
	hE = aD
	hF = as
	hG = av
	hH = ae
	hI = aj
	hJ = am
	hK = al
	hL = af
	hM = bu
	hN = ac
	hO = ag
	hP = ab
	hQ = f
	hR = ah
	hS = ai
	hT = ar
	hU = d
	goto hs
pt:
	if Ls == 0 {
		goto px
	}
	sx = fk
hd:
	akd = *(*int32)(unsafe.Add(a, uint32(b)+200))
	fj = kz
	Lp = akd
	fk = sx
	ky = sq
	goto pr
px:
	aj5 = m.G1
	aj6 = *(*int32)(unsafe.Add(a, uint32(aj5)+uint32(_consts[124])))
	aj7 = m.G5
	b3 = Fn516(m, sq, aj6, aj7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b3
	if b3 == 0 {
		LI = 315
		goto pu
	}
	Fn325(m, fk)
	a = m.M
	Lt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = Lt
	Lu = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	aj8 = *(*int32)(unsafe.Add(a, uint32(Lu)+64))
	if aj8 == Lt {
		sx = b3
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	Lv = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < Lv {
		goto py
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = Lv + 1
py:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b3
	aj9 = m.G28
	if Lu != aj9 {
		kA = aB
		kB = -2147483646
		goto bY
	}
	sr = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = sr
	ss = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	Lw = *(*int32)(unsafe.Add(a, uint32(sr)))
	if 1073741823 < Lw {
		goto pz
	}
	*(*int32)(unsafe.Add(a, uint32(sr))) = Lw + 1
pz:
	Lx = *(*int32)(unsafe.Add(a, uint32(ss)))
	if 1073741823 < Lx {
		goto pA
	}
	*(*int32)(unsafe.Add(a, uint32(ss))) = Lx + 1
pA:
	st = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ss
	su = 3
	sv = b + 128
	Ly = *(*int32)(unsafe.Add(a, uint32(st)))
	if 1073741823 < Ly {
		kA = sv
		kB = su
		goto bY
	}
	Lz = Ly + -1
	*(*int32)(unsafe.Add(a, uint32(st))) = Lz
	if Lz != 0 {
		kA = sv
		kB = su
		goto bY
	}
	m.Env.X_Py_Dealloc(m, st)
	a = m.M
	kA = sv
	kB = su
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kz
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aZ
	aka = *(*int32)(unsafe.Add(a, uint32(b)+188))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aka
	akb = *(*int32)(unsafe.Add(a, uint32(b)+192))
	LA = 0
	g2 = Fn345(m, akb, kA, kB, LA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = g2
	akc = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Fn325(m, akc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = LA
	sw = *(*int32)(unsafe.Add(a, uint32(b)+192))
	LB = *(*int32)(unsafe.Add(a, uint32(sw)))
	if 1073741823 < LB {
		goto he
	}
	LC = LB + -1
	*(*int32)(unsafe.Add(a, uint32(sw))) = LC
	if LC != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, sw)
	a = m.M
he:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	if g2 == 0 {
		LJ = 0
		LK = 317
		LL = b3
		goto pv
	}
	LD = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < LD {
		goto hf
	}
	LE = LD + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = LE
	if LE != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
hf:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 0
	sx = b3
	goto hd
dl:
	akA = *(*int32)(unsafe.Add(a, uint32(b)+200))
	as = cq
	av = bi
	xW = akA
	goto jK
jP:
	akr = m.Env.PyObject_GetAttr(m, bi, Oi)
	a = m.M
	eG = akr
	goto jQ
jR:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = eG
	Ol = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < Ol {
		Om = eG
		goto pB
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = Ol + 1
	aks = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Om = aks
pB:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cq
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Om
	akt = m.G1
	aku = *(*int32)(unsafe.Add(a, uint32(akt)+uint32(_consts[125])))
	On = 0
	akv = m.Env.PyObject_VectorcallMethod(m, aku, b+128, int32(-2147483646), On)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = akv
	ls = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ls == On {
		goto bZ
	}
	Oo = *(*int32)(unsafe.Add(a, uint32(ls)))
	if 1073741823 < Oo {
		goto bZ
	}
	Op = Oo + -1
	*(*int32)(unsafe.Add(a, uint32(ls))) = Op
	if Op != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ls)
	a = m.M
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	tY = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Oq = *(*int32)(unsafe.Add(a, uint32(tY)))
	if 1073741823 < Oq {
		goto hg
	}
	Or = Oq + -1
	*(*int32)(unsafe.Add(a, uint32(tY))) = Or
	if Or != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, tY)
	a = m.M
hg:
	Os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Os
	lt = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if lt == 0 {
		cj = 0
		t0 = cj
		t1 = cj
		t2 = Ok
		t3 = cj
		t4 = cj
		t5 = cj
		t6 = cj
		t7 = cj
		t8 = cj
		t9 = cj
		ua = cj
		ub = Os
		goto bg
	}
	Ot = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < Ot {
		goto hh
	}
	Ou = Ot + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = Ou
	if Ou != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
hh:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bi
	Ov = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Ov {
		Ow = bi
		goto pC
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = Ov + 1
	akw = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Ow = akw
pC:
	tZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = tZ
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Ow
	akx = m.G1
	aky = *(*int32)(unsafe.Add(a, uint32(akx)+uint32(_consts[126])))
	Ox = m.Env.PyObject_VectorcallMethod(m, aky, b+128, int32(-2147483647), tZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Ox
	lu = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if lu == tZ {
		g7 = Ox
		goto pD
	}
	Oy = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < Oy {
		goto hi
	}
	Oz = Oy + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = Oz
	if Oz != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
hi:
	akz = *(*int32)(unsafe.Add(a, uint32(b)+192))
	g7 = akz
pD:
	OA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = OA
	if g7 == 0 {
		OD = 169
		OE = OA
		goto dj
	}
	OB = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < OB {
		goto hj
	}
	OC = OB + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = OC
	if OC != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
hj:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 0
	goto dl
i5:
	ud = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ud
	if ud == 0 {
		cP = cl
		goto e
	}
	akE = *(*int32)(unsafe.Add(a, uint32(b)+200))
	akF = m.Env.PyDict_SetItem(m, akE, cl, ud)
	a = m.M
	if akF != 0 {
		cP = cl
		goto e
	}
	ue = *(*int32)(unsafe.Add(a, uint32(b)+188))
	Pn = *(*int32)(unsafe.Add(a, uint32(ue)))
	if 1073741823 < Pn {
		bN = cl
		goto a2
	}
	Po = Pn + -1
	*(*int32)(unsafe.Add(a, uint32(ue))) = Po
	if Po != 0 {
		bN = cl
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ue)
	a = m.M
	bN = cl
	goto a2
iQ:
	Pz = m.Env.PyObject_IsTrue(m, dO)
	a = m.M
	if Pz < 0 {
		dQ = br
		eH = lz
		goto o
	}
	akO = *(*int32)(unsafe.Add(a, uint32(b)+188))
	lA = akO
	PA = base.B2i32(Pz == 0)
	goto iR
iV:
	PL = m.Env.PyObject_IsTrue(m, dP)
	a = m.M
	if PL < 0 {
		dQ = br
		eH = lz
		goto o
	}
	akX = *(*int32)(unsafe.Add(a, uint32(b)+188))
	lC = akX
	PM = base.B2i32(PL == 0)
	goto iW
cT:
	aN = 0
	cR = aN
	cS = ad
	cT = aN
	cU = eH
	cV = aN
	cW = aN
	cX = aN
	cY = PQ
	cZ = aN
	c0 = aN
	c1 = aN
	c2 = aN
	c3 = aN
	c4 = aN
	c5 = aN
	c6 = aN
	c7 = aN
	c8 = aN
	c9 = aN
	da = aN
	db = aN
	dc = aN
	dd = aN
	de = aN
	df = aN
	dg = aN
	dh = aN
	di = aN
	dj = aN
	dk = aN
	dl = aN
	dm = aN
	dn = af
	goto f
hR:
	P3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if P3 == 0 {
		goto pE
	}
	ak2 = m.G17
	ak3 = *(*int32)(unsafe.Add(a, uint32(ak2)))
	ak4 = m.Env.PyErr_GivenExceptionMatches(m, P3, ak3)
	a = m.M
	if ak4 == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
pE:
	ug = Fn362(m, uf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ug
	if ug == 0 {
		goto ch
	}
	eI = ug
	goto hT
hU:
	P4 = 0
	P5 = m.Env.PyObject_IsTrue(m, eI)
	a = m.M
	if P5 < P4 {
		uY = P4
		goto aS
	}
	ak9 = *(*int32)(unsafe.Add(a, uint32(b)+204))
	lD = ak9
	P6 = base.B2i32(P5 == 0)
	goto hV
hW:
	Qb = m.Env.PyErr_Occurred(m)
	a = m.M
	if Qb == 0 {
		goto pF
	}
	alc = m.G17
	ald = *(*int32)(unsafe.Add(a, uint32(alc)))
	ale = m.Env.PyErr_GivenExceptionMatches(m, Qb, ald)
	a = m.M
	if ale == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
pF:
	ui = Fn362(m, uh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ui
	if ui == 0 {
		goto ch
	}
	Qc = ui
	goto hY
hZ:
	Qj = m.Env.PyErr_Occurred(m)
	a = m.M
	if Qj == 0 {
		goto pG
	}
	alh = m.G17
	ali = *(*int32)(unsafe.Add(a, uint32(alh)))
	alj = m.Env.PyErr_GivenExceptionMatches(m, Qj, ali)
	a = m.M
	if alj == 0 {
		goto aT
	}
	m.Env.PyErr_Clear(m)
	a = m.M
pG:
	ul = Fn362(m, uk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ul
	if ul == 0 {
		goto cf
	}
	Qk = ul
	goto h1
h2:
	um = *(*int32)(unsafe.Add(a, uint32(b)+204))
	Qm = *(*int32)(unsafe.Add(a, uint32(um)))
	if 1073741823 < Qm {
		goto hk
	}
	Qn = Qm + -1
	*(*int32)(unsafe.Add(a, uint32(um))) = Qn
	if Qn != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, um)
	a = m.M
hk:
	Qo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = Qo
	if Ql == Qo {
		ad = aw
		goto aQ
	}
	goto h6
h7:
	Qs = m.Env.PyErr_Occurred(m)
	a = m.M
	if Qs == 0 {
		goto hl
	}
	alm = m.G17
	aln = *(*int32)(unsafe.Add(a, uint32(alm)))
	alo = m.Env.PyErr_GivenExceptionMatches(m, Qs, aln)
	a = m.M
	if alo != 0 {
		goto pH
	}
	Qt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Qt
	eN = 139
	eO = Qt
	goto j
hl:
	Qu = Fn362(m, un)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = Qu
	if Qu != 0 {
		goto h9
	}
	eN = 139
	eO = lE
	goto j
pH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto hl
ia:
	als = m.Env.PyObject_GetAttr(m, aw, Qv)
	a = m.M
	eJ = als
	goto ib
ie:
	QQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if QQ == 0 {
		goto hm
	}
	alB = m.G17
	alC = *(*int32)(unsafe.Add(a, uint32(alB)))
	alD = m.Env.PyErr_GivenExceptionMatches(m, QQ, alC)
	a = m.M
	if alD != 0 {
		goto pI
	}
	QR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = QR
	eN = 140
	eO = QR
	goto j
hm:
	uz = Fn362(m, uy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = uz
	if uz != 0 {
		eK = uz
		goto ih
	}
	eN = 140
	eO = fs
	goto j
pI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto hm
ii:
	alH = m.Env.PyObject_GetAttr(m, aw, QS)
	a = m.M
	uA = alH
	goto ij
ik:
	uB = *(*int32)(unsafe.Add(a, uint32(eK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = uB
	ft = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	QU = *(*int32)(unsafe.Add(a, uint32(uB)))
	if 1073741823 < QU {
		goto pJ
	}
	*(*int32)(unsafe.Add(a, uint32(uB))) = QU + 1
pJ:
	QV = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < QV {
		goto pK
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = QV + 1
pK:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ft
	uC = 3
	uD = b + 128
	QW = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < QW {
		eL = ft
		lJ = uC
		lK = uD
		goto aX
	}
	QX = QW + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = QX
	if QX != 0 {
		eL = ft
		lJ = uC
		lK = uD
		goto aX
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
	eL = ft
	lJ = uC
	lK = uD
	goto aX
il:
	Q9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q9 == 0 {
		goto hn
	}
	alQ = m.G17
	alR = *(*int32)(unsafe.Add(a, uint32(alQ)))
	alS = m.Env.PyErr_GivenExceptionMatches(m, Q9, alR)
	a = m.M
	if alS != 0 {
		goto pL
	}
	Ra = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Ra
	Rc = Ra
pM:
	aF = 0
	h = l2
	i = aF
	j = aw
	k = e
	g = aF
	l = 141
	n = c
	o = aF
	p = aF
	q = Rc
	r = aF
	s = aF
	t = aF
	u = aF
	v = aF
	w = aF
	x = aF
	y = aF
	z = aF
	A = aF
	B = aF
	C = aF
	D = aF
	E = aF
	F = aF
	G = aF
	H = aF
	I = aF
	J = aF
	K = aF
	L = aF
	N = aF
	O = aF
	P = aF
	Q = aF
	R = aF
	S = an
	T = ac
	U = ag
	V = ab
	W = f
	X = ah
	Y = ai
	Z = bz
	aa = dR
	goto a
hn:
	Rb = Fn362(m, uG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Rb
	if Rb != 0 {
		goto in
	}
	Rc = he
	goto pM
pL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto hn
io:
	alW = m.Env.PyObject_GetAttr(m, aw, Rd)
	a = m.M
	uH = alW
	goto ip
iq:
	fu = *(*int32)(unsafe.Add(a, uint32(uI)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = fu
	uJ = *(*int32)(unsafe.Add(a, uint32(uI)+8))
	Rf = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < Rf {
		goto pN
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = Rf + 1
pN:
	Rg = *(*int32)(unsafe.Add(a, uint32(uJ)))
	if 1073741823 < Rg {
		goto pO
	}
	*(*int32)(unsafe.Add(a, uint32(uJ))) = Rg + 1
pO:
	uK = *(*int32)(unsafe.Add(a, uint32(b)+192))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = uJ
	uL = 3
	uM = b + 128
	Rh = *(*int32)(unsafe.Add(a, uint32(uK)))
	if 1073741823 < Rh {
		dS = fu
		lN = uL
		lO = uM
		goto aZ
	}
	Ri = Rh + -1
	*(*int32)(unsafe.Add(a, uint32(uK))) = Ri
	if Ri != 0 {
		dS = fu
		lN = uL
		lO = uM
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, uK)
	a = m.M
	dS = fu
	lN = uL
	lO = uM
	goto aZ
ir:
	al6 = m.Env.PyObject_GetAttr(m, aw, Rt)
	a = m.M
	lP = al6
	goto is
it:
	ama = m.Env.PyObject_GetAttr(m, aw, RB)
	a = m.M
	lR = ama
	goto iu
iv:
	ame = m.Env.PyObject_GetAttr(m, aw, RJ)
	a = m.M
	lS = ame
	goto iw
ix:
	amj = m.Env.PyObject_GetAttr(m, aw, RR)
	a = m.M
	lT = amj
	goto iy
cE:
	goto h5
iz:
	amo = m.Env.PyObject_GetAttr(m, aw, RZ)
	a = m.M
	lU = amo
	goto iA
iB:
	R1 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < R1 {
		goto ho
	}
	R2 = R1 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = R2
	if R2 != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = 0
	vN = aw
	an = lU
	ah = uR
	ai = lQ
	bz = fv
	bY = dR
	goto hN
}
func Fn8079(m *base.Module) int32 {
	a := m.M
	var bA, b, as, c, B, bB, bC, bD, bE, ao, bF, bG, at, C, bH, bI int32
	var bJ, bK, bL, bM, bN, au, N, bO, bP, ap, bQ, bR, av, O, bS, bT int32
	var bU, bV, bW, bX, aw, D, bY, bZ, b0, b1, b2, b3, b4, ax, o, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, ay, v, cg, ch, ci, cj int32
	var ck, cl, cm, cn, co, az, E, cp, cq, cr, cs, ct, cu, cv, aA, F int32
	var cw, cx, cy, cz, cA, cB, cC, aB, G, cD, cE, cF, cG, cH, cI, cJ int32
	var aC, ag, cK, cL, cM, cN, aD, P, cO, cP, cQ, cR, cS, aE, ah, cT int32
	var cU, cV, cW, aF, ai, cX, cY, cZ, c0, aG, V, c1, c2, c3, c4, c5 int32
	var aH, w, c6, c7, c8, c9, da, db, dc, dd, de, aI, p, df, dg, dh int32
	var di, dj, dk, dl, dm, dn, do, dp, aJ, H, dq, dr, ds, dt, du, dv int32
	var dw, aK, e, dx, dy, dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ int32
	var dK, dL, dM, aL, I, dN, dO, dP, dQ, dR, dS, dT, aM, Q, dU, dV int32
	var aN, dW, dX, dY, aO, W, dZ, aP, d0, d1, d2, aQ, aj, d3, d4, d5 int32
	var d6, aR, x, d7, d8, d9, ea, eb, ec, ed, ee, ef, aS, d, eg, eh int32
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, aT, X, eB, eC, eD, eE, eF, aU, R, eG, eH, eI, eJ int32
	var eK, eL, aV, f, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX int32
	var eY, eZ, e0, e1, aW, q, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb int32
	var aX, s, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, aY, Y, fm, fn int32
	var fo, fp, fq, aZ, y, fr, fs, ft, fu, fv, fw, fx, fy, a0, l, fz int32
	var fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, a1, r, fL, fM, fN int32
	var fO, fP, fQ, fR, fS, fT, fU, a2, t, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, a3, Z, f5, f6, f7, f8, f9, a4, ak, ga, gb, gc, gd int32
	var a5, h, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr, a6 int32
	var al, gs, gt, gu, gv, a7, g, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, gG, gH, gI, a8, i, gJ, gK, gL, gM, gN, gO, gP, gQ, gR, gS int32
	var gT, gU, gV, a9, aa, gW, gX, gY, gZ, g0, ba, S, g1, g2, g3, g4 int32
	var g5, g6, bb, J, g7, g8, g9, ha, hb, hc, hd, bc, am, he, hf, hg int32
	var hh, bd, j, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, be int32
	var n, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, bf, ab, hG int32
	var hH, hI, hJ, hK, bg, T, hL, hM, hN, hO, hP, hQ, bh, ac, hR, hS int32
	var hT, hU, hV, bi, U, hW, hX, bj, hY, hZ, h0, bk, ad, h1, h2, h3 int32
	var h4, h5, bl, ae, h6, h7, h8, h9, ia, bm, k, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, bn, K, ip, iq, ir, is, it, iu int32
	var iv, bo, af, iw, ix, iy, iz, iA, bp, z, iB, iC, iD, iE, iF, iG int32
	var iH, iI, bq, L, iJ, br, iK, iL, iM, iN, iO, bs, u, iP, iQ, iR int32
	var iS, iT, iU, iV, iW, iX, iY, bt, A, iZ, i0, i1, i2, i3, i4, i5 int32
	var i6, bu, bv, bw, aq, bx, ar, by, bz, an int32
	var i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm int64
	var jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy, jz, jA, jB, jC int64
	var jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO, jP, jQ, jR, jS int64
	var jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5, j6, j7, j8 int64
	var j9, ka, kb int64
	bA = m.G0
	b = bA - 560
	m.G0 = b
	as = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		an = as
		goto b
	}
	B = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bE
	ao = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ao
	i7 = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = i7
	bF = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[133])))
	bG = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[134])))
	at = Fn8114(m, b+472, b+480, bF, ao, bG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[135]))) = at
	if at == 0 {
		goto a
	}
	C = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bK
	i8 = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = i8
	bL = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	bM = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[131])))
	bN = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[138])))
	au = Fn8114(m, b+464, b+480, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[139]))) = au
	if au == 0 {
		goto a
	}
	N = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bP
	i9 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = i9
	ap = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ap
	ja = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = ja
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[133])))
	bR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[134])))
	av = Fn8114(m, b+456, b+480, bQ, ap, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[141]))) = av
	if av == 0 {
		goto a
	}
	O = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bU
	jb = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = jb
	bV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[133])))
	bW = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[131])))
	bX = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[138])))
	aw = Fn8114(m, b+448, b+480, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[143]))) = aw
	if aw == 0 {
		goto a
	}
	D = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = b1
	jc = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = jc
	b2 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[133])))
	b3 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[146])))
	b4 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[147])))
	ax = Fn8114(m, b+440, b+480, b2, b3, b4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[148]))) = ax
	if ax == 0 {
		goto a
	}
	o = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	ce = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	cf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	jd = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = jd
	ay = Fn8114(m, b+432, b+480, cd, ce, cf, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155]))) = ay
	if ay == 0 {
		goto a
	}
	v = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = cl
	je = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = je
	cm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[133])))
	cn = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[146])))
	co = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[147])))
	az = Fn8114(m, b+424, b+480, cm, cn, co, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[158]))) = az
	if az == 0 {
		goto a
	}
	E = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cs
	jf = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = jf
	ct = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[133])))
	cu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[146])))
	cv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[147])))
	aA = Fn8114(m, b+416, b+480, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[160]))) = aA
	if aA == 0 {
		goto a
	}
	F = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cz
	jg = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = jg
	cA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[133])))
	cB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[146])))
	cC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[147])))
	aB = Fn8114(m, b+408, b+480, cA, cB, cC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[162]))) = aB
	if aB == 0 {
		goto a
	}
	G = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cG
	jh = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = jh
	cH = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[133])))
	cI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146])))
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[147])))
	aC = Fn8114(m, b+400, b+480, cH, cI, cJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[164]))) = aC
	if aC == 0 {
		goto a
	}
	ag = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cK
	ji = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = ji
	cL = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[133])))
	cM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[166])))
	cN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[167])))
	aD = Fn8114(m, b+392, b+480, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[168]))) = aD
	if aD == 0 {
		goto a
	}
	P = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cO
	jj = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+484)) = jj
	cP = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = cP
	jk = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = jk
	cQ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[133])))
	cR = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[172])))
	cS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[173])))
	aE = Fn8114(m, b+384, b+480, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[174]))) = aE
	if aE == 0 {
		goto a
	}
	ah = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cT
	jl = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = jl
	cU = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[133])))
	cV = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[176])))
	cW = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[177])))
	aF = Fn8114(m, b+376, b+480, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[178]))) = aF
	if aF == 0 {
		goto a
	}
	ai = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = cX
	jm = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = jm
	cY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[133])))
	cZ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[166])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[167])))
	aG = Fn8114(m, b+368, b+480, cY, cZ, c0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[180]))) = aG
	if aG == 0 {
		goto a
	}
	V = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = c2
	jn = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = jn
	c3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[133])))
	c4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[172])))
	c5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[183])))
	aH = Fn8114(m, b+360, b+480, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[184]))) = aH
	if aH == 0 {
		goto a
	}
	w = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = da
	db = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = db
	jo = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = jo
	dc = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[133])))
	dd = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[186])))
	de = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[187])))
	aI = Fn8114(m, b+352, b+480, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[188]))) = aI
	if aI == 0 {
		goto a
	}
	p = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[133])))
	do = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[192])))
	dp = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[153])))
	jp = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = jp
	aJ = Fn8114(m, b+344, b+480, dn, do, dp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[194]))) = aJ
	if aJ == 0 {
		goto a
	}
	H = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dt
	jq = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = jq
	du = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[133])))
	dv = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[152])))
	dw = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[153])))
	aK = Fn8114(m, b+336, b+480, du, dv, dw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[196]))) = aK
	if aK == 0 {
		goto a
	}
	e = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = dJ
	jr = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = jr
	dK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	dL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	dM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
	aL = Fn8114(m, b+328, b+480, dK, dL, dM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205]))) = aL
	if aL == 0 {
		goto a
	}
	I = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = dQ
	js = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[209])))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = js
	dR = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[133])))
	dS = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[210])))
	dT = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[211])))
	aM = Fn8114(m, b+320, b+480, dR, dS, dT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[212]))) = aM
	if aM == 0 {
		goto a
	}
	Q = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = dV
	aN = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = aN
	jt = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = jt
	dW = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133])))
	dX = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[216])))
	dY = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[217])))
	aO = Fn8114(m, b+312, b+480, dW, dX, dY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[218]))) = aO
	if aO == 0 {
		goto a
	}
	W = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dZ
	aP = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = aP
	ju = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ju
	d0 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[133])))
	d1 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[220])))
	d2 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[221])))
	aQ = Fn8114(m, b+304, b+480, d0, d1, d2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[222]))) = aQ
	if aQ == 0 {
		goto a
	}
	aj = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = d3
	jv = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[224])))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = jv
	d4 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[133])))
	d5 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[225])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[226])))
	aR = Fn8114(m, b+296, b+480, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[227]))) = aR
	if aR == 0 {
		goto a
	}
	x = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ec
	jw = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = jw
	ed = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[133])))
	ee = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[234])))
	ef = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[235])))
	aS = Fn8114(m, b+288, b+480, ed, ee, ef, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[236]))) = aS
	if aS == 0 {
		goto a
	}
	d = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = el
	em = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = em
	jx = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+508)) = jx
	en = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = ep
	eq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eq
	er = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+532)) = er
	es = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = es
	et = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+540)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+544)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+548)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+552)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+556)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[253])))
	ez = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[254])))
	eA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	jy = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = jy
	aT = Fn8114(m, b+280, b+480, eA, ez, ey, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[256]))) = aT
	if aT == 0 {
		goto a
	}
	X = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eC
	jz = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = jz
	eD = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[133])))
	eE = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[258])))
	eF = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[259])))
	aU = Fn8114(m, b+272, b+480, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[260]))) = aU
	if aU == 0 {
		goto a
	}
	R = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eI
	jA = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = jA
	eJ = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[133])))
	eK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[262])))
	eL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[263])))
	aV = Fn8114(m, b+264, b+480, eJ, eK, eL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[264]))) = aV
	if aV == 0 {
		goto a
	}
	f = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = eY
	jB = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[274])))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = jB
	eZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[275])))
	aW = Fn8114(m, b+256, b+480, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[276]))) = aW
	if aW == 0 {
		goto a
	}
	q = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = e5
	jC = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jC
	e6 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[278])))
	fa = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[258])))
	fb = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[133])))
	jD = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[279])))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = jD
	aX = Fn8114(m, b+248, b+480, fb, fa, e9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[280]))) = aX
	if aX == 0 {
		goto a
	}
	s = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fc
	fd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	fk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[262])))
	fl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[284])))
	jE = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = jE
	aY = Fn8114(m, b+240, b+480, fj, fk, fl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[286]))) = aY
	if aY == 0 {
		goto a
	}
	Y = m.G1
	fm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fm
	fn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fn
	jF = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = jF
	fo = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[133])))
	fp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[289])))
	fq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[290])))
	aZ = Fn8114(m, b+232, b+480, fo, fp, fq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[291]))) = aZ
	if aZ == 0 {
		goto a
	}
	y = m.G1
	fr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ft
	fu = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fu
	fv = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fv
	jG = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = jG
	fw = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	fx = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[294])))
	fy = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[295])))
	a0 = Fn8114(m, b+224, b+480, fw, fx, fy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[296]))) = a0
	if a0 == 0 {
		goto a
	}
	l = m.G1
	fz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fz
	fA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fA
	fB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = fE
	fF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fG
	fH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fH
	jH = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = jH
	fI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[210])))
	fK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[298])))
	a1 = Fn8114(m, b+216, b+480, fI, fJ, fK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[299]))) = a1
	if a1 == 0 {
		goto a
	}
	r = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fL
	fM = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fM
	fN = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fO
	jI = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = jI
	fP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[300])))
	fT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[258])))
	fU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[133])))
	jJ = *(*int64)(unsafe.Add(a, uint32(r)+uint32(_consts[301])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = jJ
	a2 = Fn8114(m, b+208, b+480, fU, fT, fS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[302]))) = a2
	if a2 == 0 {
		goto a
	}
	t = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = f1
	f2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[133])))
	f3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[262])))
	f4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[284])))
	jK = *(*int64)(unsafe.Add(a, uint32(t)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = jK
	a3 = Fn8114(m, b+200, b+480, f2, f3, f4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[304]))) = a3
	if a3 == 0 {
		goto a
	}
	Z = m.G1
	f5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = f6
	jL = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = jL
	f7 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[133])))
	f8 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[289])))
	f9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[306])))
	a4 = Fn8114(m, b+192, b+480, f7, f8, f9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[307]))) = a4
	if a4 == 0 {
		goto a
	}
	ak = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ga
	jM = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[308])))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = jM
	gb = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[133])))
	gc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[294])))
	gd = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[309])))
	a5 = Fn8114(m, b+184, b+480, gb, gc, gd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[310]))) = a5
	if a5 == 0 {
		goto a
	}
	h = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gg
	gh = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gm
	gn = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gn
	jN = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[312])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = jN
	gp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	gq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	gr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[313])))
	a6 = Fn8114(m, b+176, b+480, gp, gq, gr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[314]))) = a6
	if a6 == 0 {
		goto a
	}
	al = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gs
	jO = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = jO
	gt = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[133])))
	gu = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[311])))
	gv = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[316])))
	a7 = Fn8114(m, b+168, b+480, gt, gu, gv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[317]))) = a7
	if a7 == 0 {
		goto a
	}
	g = m.G1
	gw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gw
	gx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gx
	gy = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gy
	gz = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gA
	jP = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = jP
	gB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+524)) = gF
	jQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = jQ
	gG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	gH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[258])))
	gI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[322])))
	a8 = Fn8114(m, b+160, b+480, gG, gH, gI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[323]))) = a8
	if a8 == 0 {
		goto a
	}
	i = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gK
	gL = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = gL
	gM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = gR
	gS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gS
	jR = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[328])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = jR
	gT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	gU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[262])))
	gV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[329])))
	a9 = Fn8114(m, b+152, b+480, gT, gU, gV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[330]))) = a9
	if a9 == 0 {
		goto a
	}
	aa = m.G1
	gW = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = gW
	gX = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = gX
	jS = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[331])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = jS
	gY = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[133])))
	gZ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[289])))
	g0 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[332])))
	ba = Fn8114(m, b+144, b+480, gY, gZ, g0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[333]))) = ba
	if ba == 0 {
		goto a
	}
	S = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = g2
	g3 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = g3
	jT = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = jT
	g4 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[133])))
	g5 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[294])))
	g6 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[335])))
	bb = Fn8114(m, b+136, b+480, g4, g5, g6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[336]))) = bb
	if bb == 0 {
		goto a
	}
	J = m.G1
	g7 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = g7
	g8 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = g8
	g9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = g9
	ha = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ha
	jU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[338])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = jU
	hb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[133])))
	hc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[210])))
	hd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[339])))
	bc = Fn8114(m, b+128, b+480, hb, hc, hd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[340]))) = bc
	if bc == 0 {
		goto a
	}
	am = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = he
	jV = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[341])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = jV
	hf = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[133])))
	hg = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[311])))
	hh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[342])))
	bd = Fn8114(m, b+120, b+480, hf, hg, hh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[343]))) = bd
	if bd == 0 {
		goto a
	}
	j = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hi
	hj = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hk
	hl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hm
	jW = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+500)) = jW
	hn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ho
	hp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = hp
	hq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = hq
	jX = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = jX
	hr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	hs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[258])))
	ht = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[346])))
	be = Fn8114(m, b+112, b+480, hr, hs, ht, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[347]))) = be
	if be == 0 {
		goto a
	}
	n = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hv
	hw = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = hz
	hA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = hA
	hB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = hC
	jY = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[348])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = jY
	hD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	hE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[262])))
	hF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[349])))
	bf = Fn8114(m, b+104, b+480, hD, hE, hF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[350]))) = bf
	if bf == 0 {
		goto a
	}
	ab = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hH
	jZ = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[351])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = jZ
	hI = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[133])))
	hJ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[289])))
	hK = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[352])))
	bg = Fn8114(m, b+96, b+480, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[353]))) = bg
	if bg == 0 {
		goto a
	}
	T = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = hN
	j0 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[354])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j0
	hO = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[133])))
	hP = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[294])))
	hQ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[335])))
	bh = Fn8114(m, b+88, b+480, hO, hP, hQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[355]))) = bh
	if bh == 0 {
		goto a
	}
	ac = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hS
	j1 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[357])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j1
	hT = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[133])))
	hU = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[210])))
	hV = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[358])))
	bi = Fn8114(m, b+80, b+480, hT, hU, hV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[359]))) = bi
	if bi == 0 {
		goto a
	}
	U = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = hX
	bj = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = bj
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = bj
	j2 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[362])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j2
	hY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[133])))
	hZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[363])))
	h0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[364])))
	bk = Fn8114(m, b+72, b+480, hY, hZ, h0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[365]))) = bk
	if bk == 0 {
		goto a
	}
	ad = m.G1
	h1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = h1
	h2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = h2
	j3 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[367])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j3
	h3 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[133])))
	h4 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[210])))
	h5 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[368])))
	bl = Fn8114(m, b+64, b+480, h3, h4, h5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[369]))) = bl
	if bl == 0 {
		goto a
	}
	ae = m.G1
	h6 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = h7
	j4 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[370])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j4
	h8 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[133])))
	h9 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[152])))
	ia = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[371])))
	bm = Fn8114(m, b+56, b+480, h8, h9, ia, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[372]))) = bm
	if bm == 0 {
		goto a
	}
	k = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ib
	ic = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = ii
	ij = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+508)) = ij
	ik = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = ik
	il = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = il
	j5 = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[375])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j5
	im = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	in = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[210])))
	io = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[376])))
	bn = Fn8114(m, b+48, b+480, im, in, io, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[377]))) = bn
	if bn == 0 {
		goto a
	}
	K = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = ip
	iq = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = is
	j6 = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[378])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j6
	it = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[133])))
	iu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[262])))
	iv = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[379])))
	bo = Fn8114(m, b+40, b+480, it, iu, iv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[380]))) = bo
	if bo == 0 {
		goto a
	}
	af = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[287])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = ix
	j7 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[381])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j7
	iy = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[133])))
	iz = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[289])))
	iA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[382])))
	bp = Fn8114(m, b+32, b+480, iy, iz, iA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[383]))) = bp
	if bp == 0 {
		goto a
	}
	z = m.G1
	iB = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iF
	j8 = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[384])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j8
	iG = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[133])))
	iH = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[385])))
	iI = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[386])))
	bq = Fn8114(m, b+24, b+480, iG, iH, iI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[387]))) = bq
	if bq == 0 {
		goto a
	}
	L = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = iJ
	br = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = br
	iK = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iM
	j9 = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[388])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j9
	iN = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[133])))
	iO = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[389])))
	bs = Fn8114(m, b+16, b+480, iN, br, iO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[390]))) = bs
	if bs == 0 {
		goto a
	}
	u = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = iQ
	iR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = iR
	iS = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+500)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+504)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[133])))
	iX = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[391])))
	iY = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[392])))
	ka = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[393])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ka
	bt = Fn8114(m, b+8, b+480, iW, iX, iY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[394]))) = bt
	if bt == 0 {
		goto a
	}
	A = m.G1
	iZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = iZ
	i0 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = i0
	i1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+488)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+492)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+496)) = i3
	kb = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[395])))
	*(*int64)(unsafe.Add(a, uint32(b))) = kb
	i4 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[133])))
	i5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[396])))
	i6 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[397])))
	bu = Fn8114(m, b, b+480, i4, i5, i6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[398]))) = bu
	if bu == 0 {
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		an = 0
		goto b
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	aq = 0
	if bw == aq {
		bz = aq
		goto c
	}
	an = aq
b:
	m.G0 = b + 560
	return an
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	an = bz
	goto b
a:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		an = as
		goto b
	}
	ar = -1
	by = bx + ar
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		an = ar
		goto b
	}
	bz = ar
	goto c
}
func Fn12334(m *base.Module, l0 int32, l1 int32) int32 {
	var a, c, b int32
	a = m.Env.PySet_Discard(m, l0, l1)
	if a == 1 {
		b = 0
	} else {
		c = Fn12345(m, l0, l1, a)
		b = c
	}
	return b
}
