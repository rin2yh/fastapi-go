//go:build !arm64 && !amd64

package p13

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p12"
	"unsafe"
)

func Fn2316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var gB, ZS, b, wj, jy, wk, ZT, wl, wm, gC, ZU, ZV, wn, wo, wp, wq int32
	var wr, ws, i, wt, ZW, n5, ZX, gD, wu, wv, ZY, ZZ, Z0, ww, ct, Z1 int32
	var Z2, n6, n7, wx, wy, wz, wA, e3, gE, wB, wC, wD, Z3, wE, wF, wG int32
	var wH, d, wI, jz, Z4, Z5, Z6, wJ, Z7, n8, wK, ao, b0, a8, gF, n9 int32
	var wL, Z8, Z9, wM, oa, aaa, aab, bF, wN, wO, aac, wP, wQ, ob, oc, wR int32
	var wS, wT, wU, f, od, wV, wW, wX, aad, wY, aae, wZ, aaf, aag, e, w0 int32
	var g, aq, jA, aah, aai, d9, w1, w2, aaj, aak, w3, w4, jB, aal, w5, gG int32
	var bG, oe, of, w6, w7, og, w8, aX, t, aam, aan, w9, jC, aao, oh, xa int32
	var oi, xb, xc, oj, jD, aap, ok, xd, aaq, aar, aas, gH, xe, xf, xg, xh int32
	var aat, ol, aau, gI, xi, xj, aav, aaw, aax, xk, cu, aay, xl, aaz, xm, aaA int32
	var aaB, cv, xn, e4, xo, xp, aaC, aaD, om, gJ, xq, xr, on, oo, xs, xt int32
	var c3, jE, jF, aaE, aaF, ea, xu, j, jG, xv, xw, xx, xy, xz, xA, xB int32
	var jH, xC, aaG, op, aaH, gK, xD, xE, aaI, aaJ, aaK, xF, cw, aaL, xG, aaM int32
	var xH, aaN, aaO, oq, xI, e5, xJ, xK, or, aaP, aaQ, os, gL, xL, xM, ot int32
	var ou, ov, xN, xO, c4, jI, jJ, aaR, x, xP, xQ, ow, xR, xS, ox, av int32
	var al, ax, oy, aaS, xT, aaT, aaU, xU, jK, e6, aaV, aaW, c5, jL, aaX, aaY int32
	var oz, gM, xV, xW, oA, oB, xX, xY, jM, c6, jN, aaZ, aa0, xZ, aa1, eb int32
	var x0, gN, aa2, x1, x2, x3, x4, gO, x5, x6, x7, x8, oC, aa3, aa4, x9 int32
	var aa5, ya, aa6, yb, aa7, aa8, bH, aa9, aba, abb, abc, yc, yd, aB, ye, yf int32
	var yg, gP, abd, abe, c7, abf, abg, oD, oE, yh, yi, yj, yk, e7, jO, yl int32
	var ym, oF, abh, abi, gQ, yn, abj, yo, gR, oG, yp, yq, yr, ys, yt, yu int32
	var yv, gS, gT, yw, yx, abk, yy, abl, yz, abm, abn, bv, oH, yA, abo, abp int32
	var yB, yC, jP, gU, abq, yD, gV, bw, oI, yE, yF, yG, cx, bl, abr, abs int32
	var yH, jQ, abt, oJ, yI, oK, yJ, oL, yK, oM, abu, yL, yM, abv, abw, abx int32
	var cy, yN, yO, aby, yP, abz, yQ, abA, abB, bI, yR, yS, ec, yT, abC, abD int32
	var yU, yV, jR, e8, abE, yW, gW, yX, yY, yZ, y0, y1, y2, y3, y4, y5 int32
	var y6, y7, y8, y9, za, bd, oN, zb, zc, ed, abF, abG, zd, jS, abH, oO int32
	var ze, oP, zf, oQ, zg, oR, abI, zh, zi, abJ, abK, abL, c8, zj, zk, aD int32
	var zl, zm, oS, zn, abM, zo, abN, zp, abO, abP, ee, zq, zr, zs, b1, zt int32
	var zu, abQ, abR, zv, jT, e9, abS, jU, abT, abU, abV, zw, c9, zx, abW, abX int32
	var abY, zy, zz, zA, zB, gX, zC, zD, oT, abZ, ab0, oU, gY, zE, zF, oV int32
	var oW, oX, zG, zH, jV, jW, fa, ab1, zI, ab2, ef, zJ, ab3, gZ, oY, zK int32
	var zL, zM, zN, oZ, zO, zP, o0, g0, zQ, zR, ab4, zS, ab5, zT, ab6, ab7 int32
	var eg, o1, zU, zV, g1, zW, zX, zY, zZ, z0, z1, z2, z3, z4, z5, z6 int32
	var jX, fb, z7, g2, ab8, ab9, b2, aca, g3, fc, acb, acc, acd, o2, ace, acf int32
	var z8, g4, o3, acg, z9, ach, aci, acj, ack, acl, acm, acn, aco, acp, acq, acr int32
	var jY, bJ, acs, jZ, act, acu, acv, Aa, cz, o4, acw, Ab, acx, acy, acz, acA int32
	var acB, acC, acD, acE, acF, acG, acH, j0, j1, cA, j2, acI, acJ, acK, acL, acM int32
	var acN, acO, Ac, Ad, o5, o6, o7, j3, Ae, Af, Ag, fd, aU, Ah, Ai, Aj int32
	var Ak, Al, Am, o8, acP, acQ, o9, g5, An, Ao, pa, pb, pc, Ap, Aq, fe int32
	var j4, j5, Ar, acR, eh, As, acS, acT, At, Au, Av, Aw, pd, Ax, Ay, pe int32
	var Az, AA, AB, AC, g6, pf, AD, AE, g7, j6, j7, j8, AF, acU, acV, acW int32
	var AG, AH, AI, ff, pg, AJ, AK, AL, acX, acY, ph, g8, g9, AM, AN, pi int32
	var pj, AO, AP, da, fg, j9, ka, AQ, acZ, ha, AR, ac0, AS, ac1, AT, AU int32
	var pk, AV, AW, AX, AY, AZ, A0, A1, A2, A3, A4, pl, hb, pm, A5, A6 int32
	var fh, ei, pn, A7, A8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, Bh, Bi, po int32
	var pp, pq, pr, ps, pt, pu, kb, kc, kd, ke, kf, kg, kh, ki, aY, ej int32
	var ek, hc, pv, pw, db, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH int32
	var pI, a5, bK, Bj, Bk, Bl, ac2, Bm, ac3, ac4, Bn, fi, kj, Bo, Bp, hd int32
	var he, Bq, Br, ac5, Bs, Bt, ac6, pJ, ac7, hf, Bu, Bv, ac8, ac9, ada, Bw int32
	var cB, adb, Bx, adc, By, add, ade, b3, kk, kl, Bz, BA, pK, hg, dc, adf int32
	var adg, pL, hh, BB, BC, pM, pN, BD, BE, km, el, kn, adh, b4, ko, BF int32
	var BG, BH, BI, BJ, BK, adi, adj, adk, adl, BL, BM, hi, BN, BO, BP, BQ int32
	var BR, BS, BT, BU, BV, BW, BX, BY, BZ, adm, pO, adn, hj, B0, B1, ado int32
	var adp, adq, B2, bL, B3, adr, B4, ads, B5, adt, adu, b5, kp, B6, B7, B8 int32
	var B9, Ca, adv, adw, adx, ady, dd, Cb, Cc, pP, adz, adA, pQ, hk, Cd, Ce int32
	var pR, pS, pT, Cf, Cg, cC, kq, kr, adB, em, Ch, adC, adD, Ci, Cj, Ck int32
	var Cl, Cm, Cn, pU, Co, Cp, pV, adE, Cq, Cr, adF, adG, pW, pX, Cs, Ct int32
	var Cu, Cv, Cw, fj, Cx, hl, adH, adI, adJ, fk, Cy, Cz, pY, CA, CB, CC int32
	var CD, CE, adK, hm, CF, CG, adL, fl, aE, aF, aw, en, CH, adM, adN, hn int32
	var b6, adO, adP, pZ, p0, CI, CJ, p1, p2, p3, CK, CL, ks, kt, ho, adQ int32
	var adR, a9, adS, p4, CM, CN, fm, CO, adT, adU, CP, CQ, p5, CR, adV, CS int32
	var p6, CT, CU, hp, adW, adX, adY, adZ, p7, bM, CV, CW, ad0, ad1, ad2, p8 int32
	var CX, p9, CY, CZ, C0, bx, qa, hq, C1, C2, ad3, qb, qc, C3, C4, ad4 int32
	var ad5, bN, C5, C6, C7, aK, ku, aL, ay, aP, qd, ad6, C8, ad7, ad8, ad9 int32
	var aea, aR, aeb, aec, aS, aT, bj, aed, aee, aef, qe, C9, Da, as, aj, au int32
	var u, am, ar, az, aA, at, aZ, a0, ak, aI, aG, aH, bO, aeg, aeh, aei int32
	var c, Db, Dc, de, Dd, aej, aek, De, Df, qf, Dg, ael, Dh, qg, Di, Dj int32
	var hr, aem, aen, aeo, aep, fn, qh, Dk, Dl, aeq, aer, aes, qi, Dm, qj, Dn int32
	var Do, qk, ql, qm, Dp, Dq, by, fo, qn, Dr, Ds, qo, aet, qp, qq, hs int32
	var Dt, Du, Dv, Dw, aeu, Dx, Dy, aev, aew, aex, Dz, ht, DA, aey, aez, fp int32
	var DB, DC, h, k, DD, DE, DF, DG, DH, aeA, hu, aeB, aeC, qr, aeD, aeE int32
	var aeF, aeG, DI, DJ, aeH, DK, aeI, DL, aeJ, aeK, bP, DM, DN, aeL, aeM, aeN int32
	var aeO, DO, DP, hv, DQ, DR, DS, aeP, aeQ, hw, DT, aeR, aeS, qs, hx, DU int32
	var DV, qt, qu, qv, DW, DX, kv, hy, kw, aeT, kx, qw, DY, DZ, D0, fq int32
	var D1, D2, aeU, D3, aeV, D4, aeW, aeX, D5, aeY, cD, aeZ, D6, ae0, D7, ae1 int32
	var qx, ae2, ae3, D8, ae4, fr, D9, ae5, ae6, Ea, Eb, ae7, Ec, ky, ae8, Ed int32
	var Ee, df, bm, qy, kz, ae9, afa, Ef, hz, afb, qz, Eg, qA, Eh, qB, Ei int32
	var kA, qC, Ej, afc, afd, Ek, afe, cE, El, Em, bn, En, aff, afg, qD, aV int32
	var eo, afh, Eo, afi, Ep, afj, afk, Eq, Er, Es, Et, afl, Eu, afm, Ev, afn int32
	var Ew, afo, afp, bQ, afq, Ex, afr, afs, aft, afu, Ey, Ez, afv, dg, EA, EB int32
	var EC, ED, afw, afx, afy, EE, bz, qE, afz, afA, afB, dh, EF, afC, EG, afD int32
	var EH, afE, afF, b7, afG, qF, EI, EJ, afH, EK, afI, EL, afJ, afK, fs, afL int32
	var hA, afM, afN, qG, qH, EM, EN, EO, EP, hB, qI, EQ, ER, afO, ES, ET int32
	var EU, EV, afP, afQ, EW, ep, afR, afS, qJ, hC, EX, EY, qK, qL, EZ, E0 int32
	var di, kB, kC, afT, afU, afV, afW, eq, E1, kD, afX, qM, E2, E3, E4, E5 int32
	var E6, E7, E8, afY, kE, afZ, E9, Fa, af0, Fb, hD, Fc, af1, Fd, Fe, af2 int32
	var Ff, hE, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft int32
	var Fu, Fv, Fw, Fx, Fy, Fz, FA, FB, FC, FD, bR, FE, af3, af4, FF, af5 int32
	var af6, af7, a6, af8, hF, FG, af9, aga, FH, FI, kF, FJ, agb, FK, qN, FL int32
	var FM, hG, agc, agd, age, agf, agg, hH, qO, agh, ft, FN, FO, agi, agj, agk int32
	var agl, fu, kG, FP, qP, FQ, FR, qQ, FS, hI, hJ, FT, FU, FV, agm, hK int32
	var FW, FX, FY, agn, qR, fv, ago, qS, agp, agq, agr, FZ, er, qT, F0, F1 int32
	var ba, bS, ags, agt, agu, agv, F2, F3, agw, fw, F4, agx, agy, agz, F5, dj int32
	var qU, agA, F6, agB, F7, agC, agD, qV, agE, F8, F9, Ga, qW, agF, agG, qX int32
	var hL, Gb, Gc, qY, qZ, q0, Gd, Ge, hM, kH, kI, agH, Gf, q1, Gg, Gh int32
	var Gi, Gj, es, Gk, Gl, et, q2, agI, agJ, agK, Gm, dk, fx, agL, agM, q3 int32
	var hN, Gn, Go, q4, q5, Gp, Gq, dl, kJ, kK, agN, agO, eu, Gr, kL, agP int32
	var Gs, Gt, Gu, Gv, Gw, agQ, hO, Gx, Gy, q6, Gz, q7, q8, q9, ra, rb int32
	var agR, cF, cG, cH, cI, bA, fy, ev, GA, GB, GC, GD, GE, GF, GG, GH int32
	var kM, GI, rc, GJ, GK, kN, agS, agT, fz, GL, GM, agU, agV, agW, agX, fA int32
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int32
	var k4, k5, k6, hP, GN, GO, GP, hQ, GQ, GR, GS, GT, GU, GV, GW, GX int32
	var rd, GY, GZ, G2, fB, k7, k8, k9, la, lb, lc, ld, le, lf, re, G3 int32
	var G6, G7, G8, G9, Ha, Hb, Hc, Hd, He, Hf, rf, Hg, Hh, Hi, Hj, Hk int32
	var Hl, Hm, Hn, hR, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, fP, Ho, b8, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, Hp, cJ, agY, agZ, ag0, ag1, ag2, rg, Hq, Hr, Hs, Ht, ag3, ag4, Hu int32
	var Hv, ag5, Hw, ag6, Hx, ag7, ag8, dz, ag9, Hy, aha, Hz, ahb, ahc, ew, rh int32
	var ahd, ahe, ri, hS, HA, HB, rj, rk, rl, HC, HD, fQ, lg, lh, ahf, ex int32
	var HE, ahg, ahh, HF, HG, HH, HI, HJ, HK, rm, HL, HM, li, lj, HN, HO int32
	var HP, HQ, HR, dA, lk, ahi, ahj, dB, ahk, HS, ahl, HT, ahm, ahn, cK, hT int32
	var HU, HV, aho, ahp, rn, hU, HW, HX, ro, rp, HY, HZ, ey, ll, lm, ahq int32
	var ahr, ahs, H0, H1, ez, aht, ahu, ahv, ahw, H2, H3, ahx, ln, H4, H5, H6 int32
	var ahy, ahz, ahA, hV, rq, ahB, ahC, rr, hW, H7, H8, rs, rt, ru, H9, Ia int32
	var hX, lo, lp, ahD, ahE, rv, Ib, Ic, hY, eA, ahF, ahG, ahH, ahI, Id, Ie int32
	var ahJ, lq, If, Ig, Ih, Ii, ahK, lr, rw, ahL, ahM, dC, ahN, ahO, rx, hZ int32
	var Ij, Ik, ry, rz, Il, Im, eB, ls, lt, ahP, ahQ, ahR, In, Io, eC, ahS int32
	var ahT, ahU, ahV, Ip, Iq, ahW, lu, Ir, Is, It, Iu, Iv, rA, Iw, ahX, Ix int32
	var ahY, Iy, ahZ, ah0, lv, Iz, rB, IA, rC, IB, IC, ah1, ID, ah2, IE, ah3 int32
	var ah4, lw, IF, rD, IG, rE, IH, II, ah5, IJ, ah6, IK, ah7, ah8, lx, IL int32
	var rF, IM, rG, IN, IO, ah9, aia, aib, rH, IP, ly, aic, aid, IQ, rI, IR int32
	var IS, IT, aie, IU, aif, aig, aih, h0, aii, fR, aij, IV, aik, IW, ail, aim int32
	var bT, ain, rJ, IX, IY, IZ, aio, aip, aiq, dD, h1, air, ais, rK, rL, I0 int32
	var I1, I2, I3, h2, rM, I4, I5, ait, I6, I7, aiu, aiv, aiw, aix, rN, rO int32
	var I8, I9, Ja, Jb, rP, h3, Jc, Jd, aiy, aiz, rQ, Je, Jf, Jg, Jh, eD int32
	var aiA, rR, aiB, aiC, aiD, aiE, Ji, Jj, aiF, aiG, lz, Jk, Jl, Jm, Jn, aiH int32
	var aiI, h4, aiJ, fS, aiK, aiL, rS, h5, Jo, Jp, rT, rU, rV, Jq, Jr, h6 int32
	var lA, lB, aiM, aiN, rW, Js, Jt, fT, Ju, aiO, aiP, bU, rX, Jv, Jw, Jx int32
	var aiQ, aiR, Jy, aiS, fU, h7, Jz, JA, aiT, aiU, rY, JB, aiV, aiW, aiX, aiY int32
	var JC, JD, lC, lD, rZ, aiZ, JE, ai0, r0, b9, r1, JF, JG, ai1, JH, ai2 int32
	var JI, ai3, ai4, eE, eF, r2, ai5, ai6, JJ, ai7, r3, JK, ai8, ai9, h8, h9 int32
	var JL, JM, r4, r5, JN, JO, lE, eG, ia, lF, ib, JP, JQ, aja, r6, ajb int32
	var ajc, r7, r8, JR, JS, r9, sa, sb, JT, JU, lG, lH, ajd, aje, ajf, ajg int32
	var lI, ajh, JV, JW, sc, JX, JY, JZ, aji, ca, ajj, J0, ajk, J1, ajl, bV int32
	var fV, fW, J2, ajm, J3, sd, ajn, ajo, lJ, ajp, J4, J5, J6, ajq, cb, J7 int32
	var ajr, ajs, fX, J8, se, J9, Ka, cc, eH, ajt, aju, fY, ic, Kb, Kc, Kd int32
	var ajv, ajw, sf, Ke, fZ, lK, Kf, dE, sg, Kg, Kh, ajx, ajy, ajz, id, ie int32
	var Ki, ajA, f0, lL, Kj, Kk, ajB, Kl, ajC, ajD, sh, Km, f1, Kn, Ko, cd int32
	var si, Kp, Kq, sj, ajE, ajF, sk, ig, Kr, Ks, aM, w, ajG, Kt, ajH, Ku int32
	var ajI, ajJ, cL, sl, ajK, ajL, ajM, ajN, Kv, Kw, ajO, lM, Kx, Ky, Kz, sm int32
	var ajP, ajQ, KA, sn, ajR, ajS, ce, ajT, ih, KB, ajU, ajV, ajW, so, KC, ajX int32
	var ajY, KD, KE, KF, sp, KG, ajZ, KH, sq, lN, a1, bt, a2, a3, ii, aj0 int32
	var aj1, KI, aj2, sr, KJ, ss, KK, st, KL, su, KM, KN, aj3, aj4, aj5, sv int32
	var KO, KP, cf, aj6, aj7, f2, KQ, KR, lO, KS, KT, sw, ij, KU, KV, KW int32
	var aj8, aj9, dF, KX, aka, KY, akb, KZ, akc, akd, eI, K0, K1, ake, eJ, K2 int32
	var akf, akg, akh, K3, K4, K5, K6, bB, K7, K8, K9, sx, La, aki, Lb, akj int32
	var Lc, akk, akl, Ld, Le, akm, akn, ako, akp, Lf, Lg, Lh, cg, Li, Lj, akq int32
	var akr, Lk, Ll, sy, Lm, Ln, Lo, aks, ch, Lp, Lq, ik, Lr, Ls, akt, aku int32
	var dG, cM, akv, akw, sz, sA, Lt, Lu, Lv, Lw, f3, lP, Lx, Ly, akx, aky int32
	var eK, Lz, akz, LA, LB, LC, LD, LE, LF, LG, LH, lQ, LI, LJ, LK, LL int32
	var LM, LN, LO, lR, LP, il, ci, akA, akB, akC, cN, LQ, akD, LR, akE, LS int32
	var akF, akG, f4, lS, akH, akI, sB, sC, LT, LU, LV, LW, im, sD, LX, LY int32
	var akJ, LZ, L0, L6, L7, lT, eL, akK, akL, akM, akN, L8, L9, cj, akO, lU int32
	var Ma, Mb, Mc, akP, Md, akQ, Me, akR, akS, bW, Mf, Mg, akT, akU, akV, Mh int32
	var Mi, sE, Mj, Mk, Ml, akW, cO, Mm, akX, Mn, akY, Mo, akZ, ak0, Mp, sF int32
	var cP, ak1, Mq, ak2, Mr, ak3, ak4, lV, Ms, cQ, Mt, ak5, ak6, ak7, ck, sG int32
	var Mu, Mv, be, Mw, lW, ak8, ak9, dH, ala, Mx, alb, My, alc, ald, eM, sH int32
	var Mz, MA, ale, eN, MB, alf, alg, alh, MC, MD, ME, MF, aQ, sI, sJ, sK int32
	var MG, MH, MI, MJ, MK, ML, sL, MM, ali, MN, alj, MO, alk, all, MP, MQ int32
	var alm, MR, aln, MS, alo, alp, MT, sM, alq, alr, als, alt, MU, MV, MW, MX int32
	var alu, MY, MZ, alv, alw, alx, aly, M0, M1, alz, M2, M3, alA, alB, lX, lY int32
	var f5, M4, alC, alD, M5, dI, sN, M6, M7, M8, cR, alE, alF, alG, eO, alH int32
	var alI, alJ, alK, M9, Na, alL, lZ, Nb, Nc, Nd, Ne, sO, alM, alN, dJ, alO int32
	var Nf, alP, Ng, alQ, alR, bk, Nh, Ni, alS, l5, alT, alU, alV, Nj, bX, alW int32
	var l6, alX, alY, alZ, Nk, cl, al0, in, l7, al1, al2, al3, sP, Nl, f6, al4 int32
	var al5, cS, al6, al7, al8, al9, l8, Nm, Nn, No, ama, amb, amc, amd, ame, amf int32
	var amg, sQ, amh, ami, l9, ma, amj, amk, aml, amm, Np, Nq, mb, amn, amo, amp int32
	var sR, sS, sT, Nr, eP, Ns, Nt, Nu, Nv, Nw, sU, Nx, Ny, Nz, amq, amr int32
	var NA, ams, amt, sV, sW, NB, NC, ND, NE, mc, NF, f7, NG, amu, NH, amv int32
	var eQ, NI, amw, NJ, NK, sX, NL, NM, NN, NO, NP, NQ, md, sY, NR, NS int32
	var NT, NU, NV, NW, amx, NX, NY, NZ, cm, N0, N1, N2, N3, N4, sZ, s0 int32
	var s1, s2, s3, s4, s5, s6, s7, N5, s8, s9, ta, tb, tc, td, te, N6 int32
	var N7, tf, N8, N9, Oa, Ob, Oc, Od, Oe, Of, Og, Oh, Oi, Oj, Ok, Ol int32
	var Om, On, Oo, Op, Oq, Or, Os, Ot, Ou, Ov, Ow, amy, Ox, amz, Oy, amA int32
	var amB, amC, amD, Oz, OA, a7, bo, bp, amE, OB, amF, OC, amG, amH, f8, OD int32
	var amI, amJ, OE, amK, amL, amM, bu, tg, OF, OG, OH, amN, OI, amO, OJ, amP int32
	var amQ, eR, OK, f9, OL, OM, ON, OO, OP, io, amR, me, mf, amS, amT, amU int32
	var OQ, cT, amV, OR, amW, OS, amX, amY, mg, amZ, mh, am0, am1, am2, OT, dK int32
	var th, OU, OV, OW, ti, am3, am4, am5, OX, am6, am7, OY, OZ, O0, O1, O2 int32
	var O3, tj, O4, O5, O6, O7, am8, am9, ana, anb, ip, anc, O8, tk, O9, Pa int32
	var Pb, mi, iq, Pc, Pd, tl, and, Pe, Pf, cU, ane, Pg, anf, Ph, ang, anh int32
	var bY, Pi, ani, anj, ank, anl, Pj, Pk, Pl, Pm, Pn, Po, Pp, anm, ann, ir int32
	var Pq, dL, ano, anp, tm, tn, Pr, Ps, to, tp, tq, Pt, Pu, mj, mk, anq int32
	var anr, ml, ans, tr, Pv, Pw, Px, ts, Py, Pz, tt, tu, ga, mm, tv, tw int32
	var is, PA, PB, PC, PD, PE, PF, PG, mn, tx, ty, tz, tA, tB, PH, PI int32
	var PJ, PK, PL, PM, PN, PO, it, PP, PQ, PR, PS, PT, PU, PV, PW, PX int32
	var PY, PZ, P0, P1, P2, P3, P4, P5, P6, P7, P8, P9, Qa, Qb, Qc, Qd int32
	var Qe, Qf, Qg, Qh, Qi, Qj, Qk, Ql, Qm, Qn, gb, mo, mp, mq, mr, tC int32
	var Qo, Qp, Qq, Qr, Qs, Qt, Qu, tD, ms, mt, mu, mv, mw, mx, my, mz int32
	var mA, mB, mC, Qv, Qw, Qx, Qy, Qz, QA, QB, QC, QD, QE, QF, QG, QH int32
	var QI, QJ, QK, QL, QM, QN, QO, QP, QQ, QR, QS, QT, mD, mE, mF, mG int32
	var mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, QU, QV, QW, QX, QY int32
	var QZ, Q0, Q1, mS, Q2, Q3, Q4, mT, mU, mV, mW, mX, mY, mZ, m0, m1 int32
	var gc, gd, cV, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, a4, d1, Q5, Q6, cn, ant, iu, Q7, tE, ge, anu, anv, d2, Q8 int32
	var Q9, Ra, anw, Rb, Rc, anx, anz, Rd, d3, anA, Re, Rf, Rg, cW, eS, anB int32
	var anC, d4, anD, Rh, anE, Ri, anF, anG, cX, Rj, Rk, anH, anI, tF, tG, Rl int32
	var Rm, Rn, Ro, iv, tH, Rp, Rq, anJ, Rr, Rs, iw, eT, anK, anL, anM, anN int32
	var Rt, anO, m2, Ru, Rv, Rw, anP, anQ, d5, anR, Rx, anS, Ry, anT, anU, cY int32
	var Rz, RA, anV, anW, tI, tJ, RB, RC, RD, RE, ix, RF, tK, RG, anX, RH int32
	var RI, RJ, anY, tL, RK, anZ, an0, bZ, RL, an1, an2, RM, RN, RO, RP, tM int32
	var an3, RQ, an4, tN, m3, m4, RR, iy, m5, cZ, c0, iz, an5, an6, RS, an7 int32
	var tO, RT, tP, RU, tQ, RV, tR, RW, RX, an8, an9, aoa, tS, RY, RZ, tT int32
	var R0, R1, c1, tU, aob, aoc, d6, m6, aod, R2, aoe, R3, aof, aog, bq, tV int32
	var R4, R5, tW, aoh, R6, aoi, aoj, aok, aol, aom, aon, aoo, aop, aoq, aor, aos int32
	var m7, bC, aot, R7, aou, R8, aov, aow, br, tX, aox, R9, Sa, aoy, aoz, aoA int32
	var aoB, aoC, aoD, aoE, aoF, aoG, aoH, aoI, m8, Sb, aoJ, m9, tY, Sc, bD, aoK int32
	var Sd, aoL, Se, aoM, aoN, bs, tZ, aoO, Sf, Sg, aoP, aoQ, aoR, aoS, aoT, aoU int32
	var aoV, aoW, aoX, aoY, aoZ, na, ao0, nb, t0, Sh, co, nc, ao1, ao2, ao3, ao4 int32
	var Si, nd, ao5, ao6, ao7, Sj, t1, t2, t3, Sk, gf, Sl, Sm, Sn, So, Sp int32
	var Sq, ao8, ao9, t4, iA, Sr, Ss, t5, t6, St, Su, d7, ne, nf, apa, apb int32
	var apc, Sv, apd, eU, Sw, ng, ape, Sx, Sy, Sz, SA, SB, SC, SD, SE, SF int32
	var t7, SG, SH, SI, SJ, SK, SL, SM, SN, SO, iB, iC, iD, iE, iF, iG int32
	var nh, ni, nj, nk, nl, nm, nn, no, c2, np, SP, SQ, apf, SR, apg, SS int32
	var aph, api, eV, t8, apj, ST, SU, SV, nq, SW, SX, SY, SZ, t9, S0, S1 int32
	var S2, S3, S4, iH, iI, iJ, iK, iL, iM, S5, S6, S7, S8, S9, Ta, Tb int32
	var Tc, Td, Te, Tf, Tg, nr, Th, apk, apl, apm, Ti, gg, ua, Tj, Tk, Tl int32
	var apn, apo, iN, iO, Tm, Tn, ub, uc, To, Tp, d8, ns, gh, nt, app, apq int32
	var iP, Tq, apr, Tr, aps, Ts, Tt, ud, Tu, Tv, Tw, Tx, Ty, Tz, TA, TB int32
	var TC, TD, TE, ue, uf, TF, TG, TH, gi, TI, TJ, TK, TL, TM, TN, TO int32
	var TP, TQ, TR, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur, us int32
	var ut, uu, uv, uw, ux, uy, uz, TS, TT, TU, TV, TW, TX, cp, TY, TZ int32
	var T1, T2, T3, cq, uA, uB, uC, uD, uE, uF, iQ, uG, uH, uI, uJ, uK int32
	var uL, uM, gj, gk, gl, gm, gn, gp, gq, gr, gs, uN, T4, T5, T6, T7 int32
	var T8, T9, Ua, Ub, Uc, Ud, Ue, Uf, bf, bg, bh, gt, uO, uP, uQ, uR int32
	var uS, uT, uU, uV, uW, nu, eW, eX, eY, eZ, nv, Ug, Uh, Ui, Uj, Uk int32
	var Ul, Um, Un, Uo, Up, Uq, Ur, Us, Ut, Uu, Uv, Uw, Ux, Uy, Uz, uX int32
	var uY, uZ, u0, u1, UA, UB, UC, UD, UE, UF, UG, UH, iR, iS, iT, cr int32
	var UI, nw, nx, ny, nz, iU, u2, u3, u4, u5, u6, u7, u8, u9, va, vb int32
	var vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr int32
	var vs, UJ, UK, UL, UM, UN, UO, UP, UQ, UR, US, UT, UU, UV, UW, UX int32
	var UY, UZ, U0, U1, iV, nA, nB, nC, nD, nE, nF, nG, vt, U2, U3, U4 int32
	var U5, U6, U7, U8, U9, Va, Vb, Vc, Vd, Ve, Vf, apt, Vg, Vh, apu, apv int32
	var apw, gu, vu, vv, vw, vx, vy, vz, vA, nH, Vi, Vj, Vk, Vl, Vm, Vn int32
	var Vo, Vp, Vq, Vr, Vs, Vt, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK int32
	var vL, vM, vN, bi, Vu, Vv, Vw, Vx, Vy, Vz, VA, VB, VC, VD, VE, VF int32
	var vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, VG, VH int32
	var VI, VJ, VK, VL, VM, VN, VO, VP, VQ, VR, VS, VT, VU, VV, bb, VW int32
	var VX, VY, v2, v3, v4, v5, v6, v7, v8, v9, iW, VZ, nI, V0, V1, V2 int32
	var V3, V4, V5, V6, iX, nJ, nK, nL, nM, nN, nO, nP, nQ, V7, V8, V9 int32
	var Wa, Wb, Wc, Wd, We, Wf, Wg, Wh, Wi, Wj, Wk, Wl, Wm, Wn, Wo, Wp int32
	var Wq, Wr, Ws, Wt, Wu, Wv, bc, nR, nS, nT, gv, Ww, Wx, Wy, Wz, WA int32
	var WB, WC, WD, WE, WF, WG, WH, WI, WJ, WK, gw, gx, gy, wa, WL, WM int32
	var WN, WO, WP, WQ, WR, WS, WT, WU, WV, WW, WX, WY, WZ, W0, W1, W2 int32
	var W3, W4, W5, W6, W7, W8, W9, Xa, aW, e0, Xb, Xc, Xd, Xe, Xf, Xg int32
	var Xh, Xi, aN, iY, Xj, Xk, Xl, Xm, Xn, Xo, Xp, Xq, Xr, Xs, Xt, Xu int32
	var Xv, Xw, Xx, Xy, Xz, XA, XB, XC, XD, aJ, iZ, XE, XF, apx, apy, apz int32
	var apA, wb, apB, XG, XH, XI, nU, e1, apC, wc, wd, apD, cs, XJ, XK, apE int32
	var gz, apF, apG, apH, XL, XM, apI, nV, XN, XO, XP, apJ, nW, apK, nX, apL int32
	var apM, apN, apO, apP, apQ, apR, apS, apT, we, e2, XQ, XR, XS, apU, apV, apW int32
	var nY, XT, XU, XV, nZ, wf, apX, apY, apZ, XW, XX, ap0, ap1, n0, ap2, bE int32
	var XY, XZ, X0, X1, X2, X3, X4, X5, X6, n1, X7, X8, X9, Ya, Yb, Yc int32
	var Yd, Ye, Yf, aO, gA, Yg, Yh, Yi, Yj, Yk, Yl, aC, Ym, Yn, Yo, ap int32
	var wg, wh, wi, an, v, y, z, A, l, B, n, C, o, D, p, q int32
	var r, s, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var n2, Yp, Yq, Yr, Ys, Yt, Yu, Yv, Yw, Yx, Yy, Yz, YA, n3, YB, YC int32
	var YD, YE, YF, YG, YH, YI, i0, i1, YJ, n4, i2, i3, i4, i5, i6, i7 int32
	var i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn int32
	var jo, jp, jq, jr, js, jt, ju, jv, jw, jx, YK, YL, YM, YN, YO, YP int32
	var YQ, YR, YS, YT, YU, YV, YW, YX, YY, YZ, Y0, Y1, Y2, Y3, Y4, Y5 int32
	var Y6, Y7, Y8, Y9, Za, Zb, Zc, Zd, Ze, Zf, Zg, Zh, Zi, Zj, Zk, Zl int32
	var Zm, Zn, Zo, Zp, Zq, Zr, Zs, Zt, Zu, Zv, Zw, Zx, Zy, Zz, ZA, ZB int32
	var ZC, ZD, ZE, ZF, ZG, ZH, ZI, ZJ, ZK, ZL, ZM, ZN, ZO, ZP, ZQ, ZR int32
	_, _, _, _, _, _, _, _, _, _, _, _ = ZU, adZ, ad2, ad9, aep, aes, aex, agf, agk, agW, aiX, apw
	gB = 0
	ZS = m.G0
	b = ZS - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = gB
	wj = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[0])))
	wk = *(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[1])))
	if wk < 1 {
		goto bW
	}
	ZT = *(*int32)(unsafe.Add(a, uint32(jy)+16))
	if ZT != 12 {
		goto bW
	}
	wl = m.G1
	wm = wk + -1
	*(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[1]))) = wm
	gC = *(*int32)(unsafe.Add(a, uint32(wl+803396+wm<<2)+2072))
	*(*int32)(unsafe.Add(a, uint32(gC)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(gC))) = 0
	ZU = m.Env.PyObject_Init(m, gC, jy)
	a = m.M
	m.Env.PyObject_GC_Track(m, gC)
	a = m.M
	i = gC
hq:
	wt = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[2])))
	n5 = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[3])))
	ZX = *(*int32)(unsafe.Add(a, uint32(n5)+12))
	gD = m.Env.X_PyDict_GetItem_KnownHash(m, ZW, n5, ZX)
	a = m.M
	if gD == 0 {
		goto hr
	}
	wu = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < wu {
		ct = gD
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = wu + 1
	ct = gD
bX:
	Z1 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	Z2 = m.G22
	if Z1 == Z2 {
		goto hs
	}
	e3 = 0
	gE = ct
	wB = b + 228
	wC = -2147483648
ht:
	wD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = wD
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = e3
	Z3 = Fn2168(m, gE, wB, wC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Z3
	if e3 == wD {
		goto R
	}
	wE = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < wE {
		goto R
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = wF
	if wF != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
R:
	wG = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < wG {
		goto bY
	}
	wH = wG + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = wH
	if wH != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
bY:
	d = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if d == 0 {
		goto S
	}
	wI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = wI
	jz = m.G1
	Z4 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Z4
	Z5 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Z5
	Z6 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[6])))
	wJ = 2
	Z7 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[7])))
	n8 = Fn2161(m, Z6, b+224, wJ, Z7, wJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = n8
	wK = 311
	if n8 != 0 {
		goto hu
	}
	ao = 0
	v = b
	y = ao
	z = ao
	A = i
	l = ao
	B = wK
	n = wI
	C = ao
	o = ao
	D = d
	p = ao
	q = ao
	r = ao
	s = ao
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
	ab = ao
	ac = ao
	ad = ao
	ae = ao
	af = ao
	ag = ao
	ah = ao
	ai = ao
a:
	n2 = *(*int32)(unsafe.Add(a, uint32(v)+284))
	if n2 == 0 {
		goto T
	}
	Yp = *(*int32)(unsafe.Add(a, uint32(n2)))
	if 1073741823 < Yp {
		goto T
	}
	Yq = Yp + -1
	*(*int32)(unsafe.Add(a, uint32(n2))) = Yq
	if Yq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n2)
	a = m.M
T:
	if o == 0 {
		goto U
	}
	Yr = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Yr {
		goto U
	}
	Ys = Yr + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Ys
	if Ys != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	if n == 0 {
		goto V
	}
	Yt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Yt {
		goto V
	}
	Yu = Yt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Yu
	if Yu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	if s == 0 {
		goto W
	}
	Yv = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Yv {
		goto W
	}
	Yw = Yv + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Yw
	if Yw != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	if r == 0 {
		goto X
	}
	Yx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Yx {
		goto X
	}
	Yy = Yx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Yy
	if Yy != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	if q == 0 {
		goto Y
	}
	Yz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Yz {
		goto Y
	}
	YA = Yz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = YA
	if YA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	n3 = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if n3 == 0 {
		goto Z
	}
	YB = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < YB {
		goto Z
	}
	YC = YB + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = YC
	if YC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n3)
	a = m.M
Z:
	if l == 0 {
		goto aa
	}
	YD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < YD {
		goto aa
	}
	YE = YD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = YE
	if YE != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	if p == 0 {
		goto ab
	}
	YF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < YF {
		goto ab
	}
	YG = YF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = YG
	if YG != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	YH = m.G1
	Fn2171(m, YH+20241, B, YH+1602)
	a = m.M
	YI = v
	i0 = y
	i1 = z
	YJ = 0
	n4 = A
	i2 = C
	i3 = D
	i4 = E
	i5 = F
	i6 = G
	i7 = H
	i8 = I
	i9 = J
	ja = K
	jb = L
	jc = N
	jd = O
	je = P
	jf = Q
	jg = R
	jh = S
	ji = T
	jj = U
	jk = V
	jl = W
	jm = X
	jn = Y
	jo = Z
	jp = aa
	jq = ab
	jr = ac
	js = ad
	jt = ae
	ju = af
	jv = ag
	jw = ah
	jx = ai
hv:
	if i3 == 0 {
		goto ac
	}
	YK = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < YK {
		goto ac
	}
	YL = YK + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = YL
	if YL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
ac:
	if jx == 0 {
		goto ad
	}
	YM = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < YM {
		goto ad
	}
	YN = YM + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = YN
	if YN != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
ad:
	if jw == 0 {
		goto ae
	}
	YO = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < YO {
		goto ae
	}
	YP = YO + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = YP
	if YP != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
ae:
	if jv == 0 {
		goto af
	}
	YQ = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < YQ {
		goto af
	}
	YR = YQ + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = YR
	if YR != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
af:
	if i1 == 0 {
		goto ag
	}
	YS = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < YS {
		goto ag
	}
	YT = YS + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = YT
	if YT != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
ag:
	if ju == 0 {
		goto ah
	}
	YU = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < YU {
		goto ah
	}
	YV = YU + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = YV
	if YV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
ah:
	if jt == 0 {
		goto ai
	}
	YW = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < YW {
		goto ai
	}
	YX = YW + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = YX
	if YX != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
ai:
	if js == 0 {
		goto aj
	}
	YY = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < YY {
		goto aj
	}
	YZ = YY + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = YZ
	if YZ != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
aj:
	if i0 == 0 {
		goto ak
	}
	Y0 = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < Y0 {
		goto ak
	}
	Y1 = Y0 + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = Y1
	if Y1 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
ak:
	if jr == 0 {
		goto al
	}
	Y2 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < Y2 {
		goto al
	}
	Y3 = Y2 + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = Y3
	if Y3 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
al:
	if jq == 0 {
		goto am
	}
	Y4 = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < Y4 {
		goto am
	}
	Y5 = Y4 + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = Y5
	if Y5 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
am:
	if jp == 0 {
		goto an
	}
	Y6 = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < Y6 {
		goto an
	}
	Y7 = Y6 + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = Y7
	if Y7 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
an:
	if jo == 0 {
		goto ao
	}
	Y8 = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < Y8 {
		goto ao
	}
	Y9 = Y8 + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = Y9
	if Y9 != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
ao:
	if jn == 0 {
		goto ap
	}
	Za = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < Za {
		goto ap
	}
	Zb = Za + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = Zb
	if Zb != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
ap:
	if jm == 0 {
		goto aq
	}
	Zc = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < Zc {
		goto aq
	}
	Zd = Zc + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = Zd
	if Zd != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
aq:
	if jl == 0 {
		goto ar
	}
	Ze = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < Ze {
		goto ar
	}
	Zf = Ze + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = Zf
	if Zf != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
ar:
	if jk == 0 {
		goto as
	}
	Zg = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < Zg {
		goto as
	}
	Zh = Zg + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = Zh
	if Zh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
as:
	if jj == 0 {
		goto at
	}
	Zi = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < Zi {
		goto at
	}
	Zj = Zi + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = Zj
	if Zj != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
at:
	if ji == 0 {
		goto au
	}
	Zk = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < Zk {
		goto au
	}
	Zl = Zk + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = Zl
	if Zl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
au:
	if jh == 0 {
		goto av
	}
	Zm = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < Zm {
		goto av
	}
	Zn = Zm + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = Zn
	if Zn != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
av:
	if jg == 0 {
		goto aw
	}
	Zo = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < Zo {
		goto aw
	}
	Zp = Zo + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = Zp
	if Zp != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
aw:
	if jf == 0 {
		goto ax
	}
	Zq = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < Zq {
		goto ax
	}
	Zr = Zq + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = Zr
	if Zr != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
ax:
	if je == 0 {
		goto ay
	}
	Zs = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < Zs {
		goto ay
	}
	Zt = Zs + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = Zt
	if Zt != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
ay:
	if jd == 0 {
		goto az
	}
	Zu = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < Zu {
		goto az
	}
	Zv = Zu + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = Zv
	if Zv != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
az:
	if jc == 0 {
		goto aA
	}
	Zw = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < Zw {
		goto aA
	}
	Zx = Zw + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = Zx
	if Zx != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
aA:
	if jb == 0 {
		goto aB
	}
	Zy = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < Zy {
		goto aB
	}
	Zz = Zy + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = Zz
	if Zz != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
aB:
	if ja == 0 {
		goto aC
	}
	ZA = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < ZA {
		goto aC
	}
	ZB = ZA + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = ZB
	if ZB != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
aC:
	if i9 == 0 {
		goto aD
	}
	ZC = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < ZC {
		goto aD
	}
	ZD = ZC + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = ZD
	if ZD != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
aD:
	if i8 == 0 {
		goto aE
	}
	ZE = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < ZE {
		goto aE
	}
	ZF = ZE + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = ZF
	if ZF != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
aE:
	if i7 == 0 {
		goto aF
	}
	ZG = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < ZG {
		goto aF
	}
	ZH = ZG + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = ZH
	if ZH != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
aF:
	if i6 == 0 {
		goto aG
	}
	ZI = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < ZI {
		goto aG
	}
	ZJ = ZI + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = ZJ
	if ZJ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
aG:
	if i5 == 0 {
		goto aH
	}
	ZK = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < ZK {
		goto aH
	}
	ZL = ZK + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = ZL
	if ZL != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
aH:
	if i2 == 0 {
		goto aI
	}
	ZM = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < ZM {
		goto aI
	}
	ZN = ZM + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = ZN
	if ZN != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
aI:
	if i4 == 0 {
		goto aJ
	}
	ZO = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < ZO {
		goto aJ
	}
	ZP = ZO + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = ZP
	if ZP != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
aJ:
	ZQ = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < ZQ {
		goto bZ
	}
	ZR = ZQ + -1
	*(*int32)(unsafe.Add(a, uint32(n4))) = ZR
	if ZR != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
bZ:
	m.G0 = YI + 288
	return YJ
aK:
	an = 0
	v = b
	y = an
	z = an
	A = wg
	l = wh
	B = wi
	n = an
	C = an
	o = an
	D = an
	p = an
	q = an
	r = an
	s = an
	E = an
	F = an
	G = an
	H = an
	I = an
	J = an
	K = an
	L = an
	N = an
	O = an
	P = an
	Q = an
	R = an
	S = an
	T = an
	U = an
	V = an
	W = an
	X = an
	Y = an
	Z = an
	aa = an
	ab = an
	ac = an
	ad = an
	ae = an
	af = an
	ag = an
	ah = an
	ai = an
	goto a
bW:
	ZV = *(*int32)(unsafe.Add(a, uint32(jy)+152))
	wn = m.T0[ZV].(func(*base.Module, int32, int32) int32)(m, jy, 0)
	a = m.M
	if wn != 0 {
		i = wn
		goto hq
	}
	wo = 0
	wp = 276
	wq = m.G5
	wr = *(*int32)(unsafe.Add(a, uint32(wq)))
	if 1073741823 < wr {
		wg = wq
		wh = wo
		wi = wp
		goto aK
	}
	ws = m.G5
	*(*int32)(unsafe.Add(a, uint32(ws))) = wr + 1
	wg = ws
	wh = wo
	wi = wp
	goto aK
S:
	wg = i
	wh = 0
	wi = 309
	goto aK
hr:
	wv = m.Env.PyErr_Occurred(m)
	a = m.M
	if wv == 0 {
		goto hw
	}
	ZY = m.G17
	ZZ = *(*int32)(unsafe.Add(a, uint32(ZY)))
	Z0 = m.Env.PyErr_GivenExceptionMatches(m, wv, ZZ)
	a = m.M
	if Z0 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hw:
	ww = Fn2174(m, n5)
	a = m.M
	if ww == 0 {
		goto S
	}
	ct = ww
	goto bX
hs:
	n6 = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	n7 = *(*int32)(unsafe.Add(a, uint32(ct)+12))
	wx = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < wx {
		goto hx
	}
	*(*int32)(unsafe.Add(a, uint32(n7))) = wx + 1
hx:
	wy = *(*int32)(unsafe.Add(a, uint32(n6)))
	if 1073741823 < wy {
		goto hy
	}
	*(*int32)(unsafe.Add(a, uint32(n6))) = wy + 1
hy:
	wz = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < wz {
		goto b0
	}
	wA = wz + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = wA
	if wA != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
b0:
	e3 = n7
	gE = n6
	wB = b + 224
	wC = 1
	goto ht
hu:
	b0 = b + 228
	a8 = b + 196
	gF = b + 192 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n8
	n9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = n9
	wL = m.G1
	Z8 = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Z8
	Z9 = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Z9
	wM = n9
	oa = n9
hz:
	aaa = *(*int32)(unsafe.Add(a, uint32(b)+284))
	aab = *(*int32)(unsafe.Add(a, uint32(b+224+wM<<2)))
	bF = Fn2162(m, aaa, aab)
	a = m.M
	if bF == 0 {
		goto hA
	}
	wN = *(*int32)(unsafe.Add(a, uint32(b)+276))
	switch wN {
	case 0:
		goto hB
	case 1:
		goto hC
	default:
	}
hD:
	aac = *(*int32)(unsafe.Add(a, uint32(bF)))
	ob = aac
	oc = oa
hE:
	if 1073741823 < ob {
		goto b1
	}
	wR = ob + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = wR
	if wR != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
b1:
	wS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	wT = 1
	wU = wS + wT
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = wU
	if wS < wT {
		wM = wU
		oa = oc
		goto hz
	}
	f = oc
hF:
	od = *(*int32)(unsafe.Add(a, uint32(b)+284))
	wV = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < wV {
		goto b2
	}
	wW = wV + -1
	*(*int32)(unsafe.Add(a, uint32(od))) = wW
	if wW != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, od)
	a = m.M
b2:
	wX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = wX
	aad = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(aad)+uint32(_consts[8])))
	aae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(aae)+72))
	if wZ == wX {
		goto hG
	}
	aaf = m.T0[wZ].(func(*base.Module, int32, int32) int32)(m, l0, wY)
	a = m.M
	e = aaf
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e
	w0 = 0
	if e != 0 {
		goto hI
	}
	Ym = 313
	Yn = w0
	Yo = f
hJ:
	ap = 0
	v = b
	y = ap
	z = ap
	A = i
	l = ap
	B = Ym
	n = ap
	C = ap
	o = ap
	D = d
	p = ap
	q = Yn
	r = ap
	s = ap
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
	ab = ap
	ac = ap
	ad = ap
	ae = ap
	af = ap
	ag = ap
	ah = ap
	ai = Yo
	goto a
hA:
	Ym = wK
	Yn = 0
	Yo = oa
	goto hJ
hC:
	wP = *(*int32)(unsafe.Add(a, uint32(bF)))
	if wP < 1073741824 {
		goto hK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = wN + 1
	f = bF
	goto hF
hB:
	wO = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < wO {
		goto hL
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = wO + 1
hL:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bF
	goto hD
hK:
	wQ = wP + 1
	*(*int32)(unsafe.Add(a, uint32(bF))) = wQ
	ob = wQ
	oc = bF
	goto hE
hG:
	aag = m.Env.PyObject_GetAttr(m, l0, wY)
	a = m.M
	e = aag
	goto hH
hI:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	g = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = g
	if g == 0 {
		aq = 0
		v = b
		y = aq
		z = aq
		A = i
		l = aq
		B = 314
		n = aq
		C = aq
		o = aq
		D = d
		p = aq
		q = w0
		r = aq
		s = aq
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
		aa = aq
		ab = aq
		ac = aq
		ad = aq
		ae = aq
		af = aq
		ag = aq
		ah = e
		ai = f
		goto a
	}
	jA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = jA
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jA
	aah = m.G1
	aai = *(*int32)(unsafe.Add(a, uint32(aah)+uint32(_consts[9])))
	d9 = Fn2168(m, aai, b+228, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d9
	w1 = 315
	if d9 == jA {
		goto b3
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	aaj = m.G37
	if w2 == aaj {
		goto hM
	}
	aak = m.G32
	if w2 != aak {
		goto hN
	}
hM:
	w3 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < w3 {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = w3 + 1
hO:
	w4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = w4
	bG = d9
	oe = w4
hP:
	of = *(*int32)(unsafe.Add(a, uint32(b)+284))
	w6 = *(*int32)(unsafe.Add(a, uint32(of)))
	if 1073741823 < w6 {
		goto b4
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(of))) = w7
	if w7 != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, of)
	a = m.M
b4:
	og = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = og
	w8 = b + 228
	aX = og
	t = og
b5:
	if oe != 0 {
		goto hQ
	}
	aam = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	aan = m.G37
	w9 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aam != aan {
		goto hR
	}
	if w9 <= jC {
		goto s
	}
	aao = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	oh = *(*int32)(unsafe.Add(a, uint32(aao+jC<<2)))
	xa = *(*int32)(unsafe.Add(a, uint32(oh)))
	if xa < 1073741824 {
		xc = xa
		oj = oh
		goto b6
	}
	jD = oh
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = jD
	aap = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aap + 1
	iZ = jD
hS:
	if aX == 0 {
		goto aL
	}
	XE = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < XE {
		goto aL
	}
	XF = XE + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = XF
	if XF != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	apx = m.G1
	apy = *(*int32)(unsafe.Add(a, uint32(apx)+uint32(_consts[10])))
	apz = m.Env.PyObject_GetOptionalAttr(m, iZ, apy, b+224)
	a = m.M
	if apz != 0 {
		goto hT
	}
	apA = m.G5
	wb = *(*int32)(unsafe.Add(a, uint32(apA)))
	if 1073741823 < wb {
		XH = wb
		goto hU
	}
	apB = m.G5
	XG = wb + 1
	*(*int32)(unsafe.Add(a, uint32(apB))) = XG
	XH = XG
hU:
	XI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = XI
	wc = XI
	wd = XH
hV:
	if 1073741823 < wd {
		cs = wc
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(wc))) = wd + 1
	apD = *(*int32)(unsafe.Add(a, uint32(b)+284))
	cs = apD
hW:
	if t == 0 {
		goto aM
	}
	XJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < XJ {
		goto aM
	}
	XK = XJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = XK
	if XK != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	apE = m.G12
	gz = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if apE == gz {
		goto b8
	}
	apF = m.G11
	if gz == apF {
		goto b8
	}
	apG = m.G5
	if gz != apG {
		goto hX
	}
b8:
	apH = m.G12
	nV = gz
	XN = base.B2i32(gz != apH)
hY:
	XO = *(*int32)(unsafe.Add(a, uint32(nV)))
	if 1073741823 < XO {
		goto b9
	}
	XP = XO + -1
	*(*int32)(unsafe.Add(a, uint32(nV))) = XP
	if XP != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, nV)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if XN != 0 {
		aX = iZ
		t = cs
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	apJ = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(apJ)+uint32(_consts[11])))
	if nW == 0 {
		goto hZ
	}
	apK = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(apK)+uint32(_consts[12])))
	switch nX + -128 {
	case 0:
		goto h0
	case 1:
		we = nX
		goto aN
	case 2:
		goto h1
	default:
	}
	if nX != 8 {
		we = nX
		goto aN
	}
	apL = m.T0[nW].(func(*base.Module, int32, int32) int32)(m, g, cs)
	a = m.M
	bE = apL
f:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bE
	if bE != 0 {
		goto h2
	}
	X0 = 317
	X1 = 0
h3:
	X2 = 0
	X3 = X2
	X4 = X0
	X5 = X2
	X6 = X1
h4:
	n1 = 0
	X7 = X3
	X8 = X4
	X9 = cs
	Ya = n1
	Yb = X5
	Yc = X6
	Yd = n1
	Ye = n1
	Yf = n1
h5:
	aO = 0
	v = b
	y = aO
	z = iZ
	A = i
	l = X7
	B = X8
	n = bG
	C = X9
	o = Ya
	D = d
	p = Yb
	q = Yc
	r = Yd
	s = Ye
	E = Yf
	F = aO
	G = aO
	H = aO
	I = aO
	J = aO
	K = aO
	L = aO
	N = aO
	O = aO
	P = aO
	Q = aO
	R = aO
	S = aO
	T = aO
	U = aO
	V = aO
	W = aO
	X = aO
	Y = aO
	Z = aO
	aa = aO
	ab = aO
	ac = aO
	ad = aO
	ae = aO
	af = aO
	ag = g
	ah = e
	ai = f
	goto a
ca:
	aC = 0
	v = b
	y = aC
	z = aC
	A = i
	l = Yg
	B = w1
	n = Yh
	C = aC
	o = aC
	D = d
	p = Yi
	q = Yj
	r = Yk
	s = Yl
	E = jA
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
	U = aC
	V = aC
	W = aC
	X = aC
	Y = aC
	Z = aC
	aa = aC
	ab = aC
	ac = aC
	ad = aC
	ae = aC
	af = aC
	ag = g
	ah = e
	ai = f
	goto a
b3:
	gA = 0
	Yg = gA
	Yh = gA
	Yi = gA
	Yj = gA
	Yk = gA
	Yl = gA
	goto ca
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = -1
	jB = m.Env.PyObject_GetIter(m, d9)
	a = m.M
	if jB == 0 {
		goto b3
	}
	aal = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	w5 = *(*int32)(unsafe.Add(a, uint32(aal)+112))
	if w5 != 0 {
		bG = jB
		oe = w5
		goto hP
	}
	gG = 0
	Yg = gG
	Yh = jB
	Yi = gG
	Yj = gG
	Yk = gG
	Yl = gG
	goto ca
cb:
	aJ = 0
	v = b
	y = aJ
	z = aX
	A = i
	l = Xw
	B = Xx
	n = Xy
	C = t
	o = Xz
	D = d
	p = XA
	q = XB
	r = XC
	s = XD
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
	S = aJ
	T = aJ
	U = aJ
	V = aJ
	W = aJ
	X = aJ
	Y = aJ
	Z = aJ
	aa = aJ
	ab = aJ
	ac = aJ
	ad = aJ
	ae = aJ
	af = aJ
	ag = g
	ah = e
	ai = f
	goto a
cc:
	Xw = Xp
	Xx = Xq
	Xy = Xr
	Xz = 0
	XA = Xs
	XB = Xt
	XC = Xu
	XD = Xv
	goto cb
s:
	xe = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < xe {
		goto cd
	}
	xf = xe + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = xf
	if xf != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cd:
	xg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = xg
	xh = m.G1
	aat = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[2])))
	ol = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[13])))
	aau = *(*int32)(unsafe.Add(a, uint32(ol)+12))
	gI = m.Env.X_PyDict_GetItem_KnownHash(m, aat, ol, aau)
	a = m.M
	if gI == xg {
		goto h6
	}
	xi = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < xi {
		cu = gI
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(gI))) = xi + 1
	cu = gI
ce:
	aay = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(aay)+uint32(_consts[14])))
	aaz = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	xm = *(*int32)(unsafe.Add(a, uint32(aaz)+72))
	if xm == 0 {
		goto h7
	}
	aaA = m.T0[xm].(func(*base.Module, int32, int32) int32)(m, cu, xl)
	a = m.M
	cv = aaA
h8:
	xn = 319
	if cv != 0 {
		goto h9
	}
	e4 = 0
	Xw = e4
	Xx = xn
	Xy = e4
	Xz = cu
	XA = e4
	XB = e4
	XC = e4
	XD = e4
	goto cb
hQ:
	ok = m.T0[oe].(func(*base.Module, int32) int32)(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ok
	if ok != 0 {
		iZ = ok
		goto hS
	}
	xd = m.Env.PyErr_Occurred(m)
	a = m.M
	if xd == 0 {
		goto s
	}
	aaq = m.G27
	aar = *(*int32)(unsafe.Add(a, uint32(aaq)))
	aas = Fn2193(m, xd, aar)
	a = m.M
	if aas != 0 {
		goto ia
	}
	gH = 0
	Xp = gH
	Xq = w1
	Xr = bG
	Xs = gH
	Xt = gH
	Xu = gH
	Xv = gH
	goto cc
b6:
	*(*int32)(unsafe.Add(a, uint32(oj))) = xc + 1
	jD = oj
	goto b7
hR:
	if w9 <= jC {
		goto s
	}
	oi = *(*int32)(unsafe.Add(a, uint32(bG+16+jC<<2)))
	xb = *(*int32)(unsafe.Add(a, uint32(oi)))
	if 1073741823 < xb {
		jD = oi
		goto b7
	}
	xc = xb
	oj = oi
	goto b6
ia:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
cf:
	Xp = Xj
	Xq = Xk
	Xr = 0
	Xs = Xl
	Xt = Xm
	Xu = Xn
	Xv = Xo
	goto cc
cg:
	iY = 0
	Xj = iY
	Xk = 319
	Xl = iY
	Xm = iY
	Xn = iY
	Xo = iY
	goto cf
h6:
	xj = m.Env.PyErr_Occurred(m)
	a = m.M
	if xj == 0 {
		goto ib
	}
	aav = m.G17
	aaw = *(*int32)(unsafe.Add(a, uint32(aav)))
	aax = m.Env.PyErr_GivenExceptionMatches(m, xj, aaw)
	a = m.M
	if aax == 0 {
		goto cg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ib:
	xk = Fn2174(m, ol)
	a = m.M
	if xk == 0 {
		goto cg
	}
	cu = xk
	goto ce
h7:
	aaB = m.Env.PyObject_GetAttr(m, cu, xl)
	a = m.M
	cv = aaB
	goto h8
h9:
	xo = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < xo {
		goto ch
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = xp
	if xp != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
ch:
	aaC = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	aaD = m.G22
	if aaC == aaD {
		goto ic
	}
	c3 = cv
	jE = -2147483647
	jF = b0
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = l0
	aaE = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aaE
	aaF = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(aaF)+uint32(_consts[15])))
	if ea != 0 {
		goto id
	}
	xB = c3
ie:
	jH = 0
	Xj = jH
	Xk = xn
	Xl = jH
	Xm = jH
	Xn = jH
	Xo = xB
	goto cf
ic:
	om = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = om
	gJ = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	xq = *(*int32)(unsafe.Add(a, uint32(om)))
	if 1073741823 < xq {
		goto ig
	}
	*(*int32)(unsafe.Add(a, uint32(om))) = xq + 1
ig:
	xr = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < xr {
		goto ih
	}
	*(*int32)(unsafe.Add(a, uint32(gJ))) = xr + 1
ih:
	on = 2
	oo = b + 224
	xs = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < xs {
		c3 = gJ
		jE = on
		jF = oo
		goto aO
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = xt
	if xt != 0 {
		c3 = gJ
		jE = on
		jF = oo
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	c3 = gJ
	jE = on
	jF = oo
	goto aO
ii:
	xC = m.G1
	aaG = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[2])))
	op = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[13])))
	aaH = *(*int32)(unsafe.Add(a, uint32(op)+12))
	gK = m.Env.X_PyDict_GetItem_KnownHash(m, aaG, op, aaH)
	a = m.M
	if gK == 0 {
		goto ij
	}
	xD = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < xD {
		cw = gK
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(gK))) = xD + 1
	cw = gK
ci:
	aaL = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(aaL)+uint32(_consts[16])))
	aaM = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	xH = *(*int32)(unsafe.Add(a, uint32(aaM)+72))
	if xH == 0 {
		goto ik
	}
	aaN = m.T0[xH].(func(*base.Module, int32, int32) int32)(m, cw, xG)
	a = m.M
	oq = aaN
il:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = oq
	xI = 322
	if oq != 0 {
		goto im
	}
	e5 = 0
	Xb = e5
	Xc = xI
	Xd = e5
	Xe = cw
	Xf = e5
	Xg = e5
	Xh = e5
	Xi = e5
in:
	aN = 0
	v = b
	y = aN
	z = aX
	A = i
	l = Xb
	B = Xc
	n = Xd
	C = t
	o = Xe
	D = d
	p = Xf
	q = Xg
	r = Xh
	s = Xi
	E = aN
	F = aN
	G = aN
	H = aN
	I = aN
	J = aN
	K = aN
	L = aN
	N = aN
	O = aN
	P = aN
	Q = aN
	R = aN
	S = aN
	T = aN
	U = aN
	V = aN
	W = aN
	X = aN
	Y = aN
	Z = aN
	aa = aN
	ab = aN
	ac = aN
	ad = aN
	ae = aN
	af = j
	ag = g
	ah = e
	ai = f
	goto a
id:
	xu = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < xu {
		goto io
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = xu + 1
io:
	j = m.Env.PyObject_Vectorcall(m, c3, jF, jE, ea)
	a = m.M
	jG = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if jG == 0 {
		goto aP
	}
	xv = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < xv {
		goto aP
	}
	xw = xv + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = xw
	if xw != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	xx = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < xx {
		goto cj
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = xy
	if xy != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
cj:
	xz = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < xz {
		goto ck
	}
	xA = xz + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = xA
	if xA != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ck:
	if j != 0 {
		goto ii
	}
	xB = 0
	goto ie
cl:
	e0 = 0
	Xb = e0
	Xc = 322
	Xd = e0
	Xe = e0
	Xf = e0
	Xg = e0
	Xh = e0
	Xi = e0
	goto in
ij:
	xE = m.Env.PyErr_Occurred(m)
	a = m.M
	if xE == 0 {
		goto ip
	}
	aaI = m.G17
	aaJ = *(*int32)(unsafe.Add(a, uint32(aaI)))
	aaK = m.Env.PyErr_GivenExceptionMatches(m, xE, aaJ)
	a = m.M
	if aaK == 0 {
		goto cl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ip:
	xF = Fn2174(m, op)
	a = m.M
	if xF == 0 {
		goto cl
	}
	cw = xF
	goto ci
ik:
	aaO = m.Env.PyObject_GetAttr(m, cw, xG)
	a = m.M
	oq = aaO
	goto il
im:
	xJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < xJ {
		goto cm
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = xK
	if xK != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
cm:
	or = *(*int32)(unsafe.Add(a, uint32(b)+284))
	aaP = *(*int32)(unsafe.Add(a, uint32(or)+4))
	aaQ = m.G22
	if aaP == aaQ {
		goto iq
	}
	c4 = 0
	jI = -2147483647
	jJ = b0
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c4
	aaR = *(*int32)(unsafe.Add(a, uint32(b)+284))
	x = Fn2168(m, aaR, jJ, jI)
	a = m.M
	if c4 == 0 {
		goto aR
	}
	xP = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < xP {
		goto aR
	}
	xQ = xP + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = xQ
	if xQ != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
aR:
	ow = *(*int32)(unsafe.Add(a, uint32(b)+284))
	xR = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < xR {
		goto cn
	}
	xS = xR + -1
	*(*int32)(unsafe.Add(a, uint32(ow))) = xS
	if xS != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, ow)
	a = m.M
cn:
	ox = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ox
	if x != 0 {
		goto ir
	}
	av = 0
	v = b
	y = av
	z = aX
	A = i
	l = av
	B = xI
	n = av
	C = t
	o = av
	D = d
	p = av
	q = av
	r = ox
	s = av
	E = av
	F = av
	G = av
	H = av
	I = av
	J = av
	K = av
	L = av
	N = av
	O = av
	P = av
	Q = av
	R = av
	S = av
	T = av
	U = av
	V = av
	W = av
	X = av
	Y = av
	Z = av
	aa = av
	ab = av
	ac = av
	ad = av
	ae = av
	af = j
	ag = g
	ah = e
	ai = f
	goto a
iq:
	os = *(*int32)(unsafe.Add(a, uint32(or)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(or)+12))
	xL = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < xL {
		goto is
	}
	*(*int32)(unsafe.Add(a, uint32(gL))) = xL + 1
is:
	xM = *(*int32)(unsafe.Add(a, uint32(os)))
	if 1073741823 < xM {
		goto it
	}
	*(*int32)(unsafe.Add(a, uint32(os))) = xM + 1
it:
	ot = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = os
	ou = 2
	ov = b + 224
	xN = *(*int32)(unsafe.Add(a, uint32(ot)))
	if 1073741823 < xN {
		c4 = gL
		jI = ou
		jJ = ov
		goto aQ
	}
	xO = xN + -1
	*(*int32)(unsafe.Add(a, uint32(ot))) = xO
	if xO != 0 {
		c4 = gL
		jI = ou
		jJ = ov
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ot)
	a = m.M
	c4 = gL
	jI = ou
	jJ = ov
	goto aQ
ir:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		ax = 0
		v = b
		y = ax
		z = aX
		A = i
		l = ax
		B = 324
		n = ax
		C = t
		o = ax
		D = d
		p = ax
		q = ax
		r = ox
		s = ax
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
		X = ax
		Y = ax
		Z = ax
		aa = ax
		ab = ax
		ac = ax
		ad = ax
		ae = x
		af = j
		ag = g
		ah = e
		ai = f
		goto a
	}
	oy = 0
	aaS = m.G5
	if l4 == aaS {
		aE = oy
		aF = oy
		goto co
	}
	xT = 0
	aaT = m.G1
	aaU = *(*int32)(unsafe.Add(a, uint32(aaT)+uint32(_consts[17])))
	xU = m.Env.PySequence_Contains(m, x, aaU)
	a = m.M
	if xT <= xU {
		goto iu
	}
	gw = 327
	gx = 0
	gy = xT
o:
	wa = 0
	WL = wa
	WM = gw
	WN = gx
	WO = wa
	WP = wa
	WQ = gy
iv:
	WR = 0
	WS = WL
	WT = WM
	WU = WR
	WV = WR
	WW = WN
	WX = WO
	WY = WP
	WZ = WQ
iw:
	W0 = 0
	W1 = WS
	W2 = WT
	W3 = WU
	W4 = WV
	W5 = WW
	W6 = WX
	W7 = WY
	W8 = WZ
	W9 = W0
	Xa = W0
ix:
	aW = 0
	v = b
	y = aW
	z = aX
	A = i
	l = W1
	B = W2
	n = W3
	C = t
	o = W4
	D = d
	p = W5
	q = W6
	r = W7
	s = W8
	E = W9
	F = Xa
	G = aW
	H = aW
	I = aW
	J = aW
	K = aW
	L = aW
	N = aW
	O = aW
	P = aW
	Q = aW
	R = aW
	S = aW
	T = aW
	U = aW
	V = aW
	W = aW
	X = aW
	Y = aW
	Z = aW
	aa = aW
	ab = aW
	ac = aW
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
cp:
	W1 = WD
	W2 = WE
	W3 = WF
	W4 = WG
	W5 = WH
	W6 = WI
	W7 = WJ
	W8 = WK
	W9 = 0
	Xa = x8
	goto ix
cq:
	WD = Ww
	WE = Wx
	WF = Wy
	WG = 0
	WH = Wz
	WI = WA
	WJ = WB
	WK = WC
	goto cp
t:
	gv = 0
	Ww = gv
	Wx = nT
	Wy = gv
	Wz = gv
	WA = gv
	WB = gv
	WC = gv
	goto cq
u:
	gw = nR
	gx = 0
	gy = nS
	goto o
cr:
	bc = 0
	v = b
	y = bK
	z = aX
	A = i
	l = Wj
	B = Wk
	n = Wl
	C = t
	o = bw
	D = d
	p = Wm
	q = Wn
	r = Wo
	s = Wp
	E = Wq
	F = Wr
	G = Ws
	H = Wt
	I = Wu
	J = Wv
	K = bc
	L = bc
	N = bc
	O = bc
	P = bc
	Q = bc
	R = bc
	S = bc
	T = bc
	U = bc
	V = bc
	W = bc
	X = bc
	Y = bc
	Z = bc
	aa = bc
	ab = bc
	ac = fi
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
cs:
	Wi = 0
	Wj = V7
	Wk = V8
	Wl = V9
	Wm = Wa
	Wn = Wb
	Wo = Wc
	Wp = Wd
	Wq = We
	Wr = Wf
	Ws = Wg
	Wt = Wh
	Wu = Wi
	Wv = Wi
	goto cr
v:
	nQ = 0
	V7 = nJ
	V8 = nK
	V9 = nL
	Wa = nM
	Wb = nN
	Wc = nO
	Wd = nP
	We = nQ
	Wf = nQ
	Wg = nQ
	Wh = nQ
	goto cs
ct:
	iX = 0
	nJ = iX
	nK = V6
	nL = hd
	nM = iX
	nN = iX
	nO = iX
	nP = iX
	goto v
cu:
	V6 = 343
	goto ct
cv:
	V5 = 0
	nJ = V0
	nK = V1
	nL = V5
	nM = V2
	nN = V3
	nO = V5
	nP = V4
	goto v
cw:
	nI = 0
	V0 = nI
	V1 = VZ
	V2 = nI
	V3 = nI
	V4 = nI
	goto cv
aS:
	iW = 0
	Wj = v2
	Wk = v3
	Wl = v4
	Wm = v5
	Wn = v6
	Wo = v7
	Wp = v8
	Wq = iW
	Wr = iW
	Ws = iW
	Wt = iW
	Wu = iW
	Wv = v9
	goto cr
cx:
	V6 = 347
	goto ct
cy:
	VY = 0
	nJ = VW
	nK = kp
	nL = hd
	nM = VX
	nN = VY
	nO = VY
	nP = bL
	goto v
cz:
	bb = 0
	v = b
	y = VG
	z = aX
	A = i
	l = VH
	B = VI
	n = VJ
	C = t
	o = VK
	D = d
	p = VL
	q = VM
	r = VN
	s = VO
	E = VP
	F = VQ
	G = VR
	H = VS
	I = VT
	J = VU
	K = bb
	L = bb
	N = bb
	O = bb
	P = bb
	Q = bb
	R = bb
	S = bb
	T = bb
	U = bb
	V = bb
	W = bb
	X = bb
	Y = bb
	Z = bb
	aa = bb
	ab = bb
	ac = VV
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
aT:
	v1 = 0
	VG = vO
	VH = vP
	VI = vQ
	VJ = vR
	VK = vS
	VL = vT
	VM = vU
	VN = vV
	VO = vW
	VP = vX
	VQ = vY
	VR = vZ
	VS = v1
	VT = v1
	VU = v1
	VV = v0
	goto cz
cA:
	VF = 0
	vO = Vu
	vP = Vv
	vQ = Vw
	vR = Vx
	vS = Vy
	vT = Vz
	vU = VA
	vV = VB
	vW = VC
	vX = VD
	vY = VF
	vZ = VF
	v0 = VE
	goto aT
co:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw != 0 {
		goto iy
	}
	en = 0
	Vu = aE
	Vv = en
	Vw = 372
	Vx = en
	Vy = en
	Vz = en
	VA = en
	VB = en
	VC = en
	VD = oy
	VE = aF
	goto cA
iu:
	if xU != 1 {
		goto iz
	}
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = jK
	e6 = 329
	aaV = m.G1
	aaW = *(*int32)(unsafe.Add(a, uint32(aaV)+uint32(_consts[18])))
	c5 = Fn2163(m, aaW)
	a = m.M
	if c5 != 0 {
		goto iA
	}
	jL = 0
	WL = jL
	WM = e6
	WN = jK
	WO = jL
	WP = jL
	WQ = jL
	goto iv
iz:
	x8 = 0
	oC = 333
	aa3 = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(aa3)+uint32(_consts[19])))
	x9 = m.Env.PySequence_Contains(m, x, aa4)
	a = m.M
	if x9 < x8 {
		nT = oC
		goto t
	}
	if x9 != 1 {
		goto cB
	}
	aa5 = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(aa5)+uint32(_consts[20])))
	aa6 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	yb = *(*int32)(unsafe.Add(a, uint32(aa6)+72))
	if yb == 0 {
		goto iB
	}
	aa7 = m.T0[yb].(func(*base.Module, int32, int32) int32)(m, l4, ya)
	a = m.M
	bH = aa7
iC:
	if bH == 0 {
		nT = oC
		goto t
	}
	aa9 = m.G12
	if bH == aa9 {
		goto cC
	}
	aba = m.G11
	if bH == aba {
		goto cC
	}
	abb = m.G5
	if bH != abb {
		goto iD
	}
cC:
	abc = m.G12
	ye = base.B2i32(bH == abc)
iE:
	yf = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < yf {
		goto cD
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = yg
	if yg != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cD:
	if ye != 0 {
		goto cB
	}
	gP = 334
	abd = m.G1
	abe = *(*int32)(unsafe.Add(a, uint32(abd)+uint32(_consts[18])))
	c7 = Fn2163(m, abe)
	a = m.M
	if c7 == 0 {
		nT = gP
		goto t
	}
	abf = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	abg = m.G22
	if abf == abg {
		goto iF
	}
	e7 = c7
	jO = 0
	yl = -2147483647
	ym = b0
iG:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jO
	oF = m.G1
	abh = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = abh
	abi = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = abi
	gQ = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gQ
	if gQ != 0 {
		goto iH
	}
	yu = e7
	yv = jO
iI:
	gS = 0
	WS = gS
	WT = gP
	WU = gS
	WV = yu
	WW = gS
	WX = gS
	WY = gS
	WZ = yv
	goto iw
iA:
	aaX = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	aaY = m.G22
	if aaX == aaY {
		goto iJ
	}
	jM = -2147483647
	c6 = c5
	jN = b0
aU:
	aaZ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aaZ
	aa0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aa0
	xZ = m.G1
	aa1 = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aa1
	eb = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[23])))
	if eb != 0 {
		goto iK
	}
	gw = e6
	gx = jK
	gy = c6
	goto o
iJ:
	oz = *(*int32)(unsafe.Add(a, uint32(c5)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = oz
	gM = *(*int32)(unsafe.Add(a, uint32(c5)+8))
	xV = *(*int32)(unsafe.Add(a, uint32(oz)))
	if 1073741823 < xV {
		goto iL
	}
	*(*int32)(unsafe.Add(a, uint32(oz))) = xV + 1
iL:
	xW = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < xW {
		goto iM
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = xW + 1
iM:
	oA = 2
	oB = b + 224
	xX = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < xX {
		jM = oA
		c6 = gM
		jN = oB
		goto aU
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = xY
	if xY != 0 {
		jM = oA
		c6 = gM
		jN = oB
		goto aU
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
	jM = oA
	c6 = gM
	jN = oB
	goto aU
iK:
	x0 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < x0 {
		goto iN
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = x0 + 1
iN:
	gN = m.Env.PyObject_Vectorcall(m, c6, jN, jM, eb)
	a = m.M
	aa2 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn2148(m, aa2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	x1 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < x1 {
		goto cE
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = x2
	if x2 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
cE:
	x3 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < x3 {
		goto cF
	}
	x4 = x3 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = x4
	if x4 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
cF:
	gO = 0
	if gN == gO {
		gw = e6
		gx = jK
		gy = gO
		goto o
	}
	x5 = 0
	Fn2204(m, gN, x5, x5)
	a = m.M
	x6 = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < x6 {
		nR = e6
		nS = gO
		goto u
	}
	x7 = x6 + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = x7
	if x7 != 0 {
		nR = e6
		nS = gO
		goto u
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
	gw = e6
	gx = 0
	gy = gO
	goto o
cB:
	abk = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(abk)+uint32(_consts[25])))
	abl = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	yz = *(*int32)(unsafe.Add(a, uint32(abl)+72))
	if yz == 0 {
		goto iO
	}
	abm = m.T0[yz].(func(*base.Module, int32, int32) int32)(m, l4, yy)
	a = m.M
	bv = abm
iP:
	oH = 339
	if bv == 0 {
		nT = oH
		goto t
	}
	yA = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	abo = m.G37
	if yA == abo {
		goto iQ
	}
	abp = m.G32
	if yA != abp {
		goto iR
	}
iQ:
	yB = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < yB {
		goto iS
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = yB + 1
iS:
	yC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = yC
	bw = bv
	oI = yC
iT:
	yE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < yE {
		goto cG
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = yF
	if yF != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cG:
	yG = 0
	cx = yG
	bl = yG
cH:
	if oI != 0 {
		goto iU
	}
	abr = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	abs = m.G37
	yH = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if abr != abs {
		goto iV
	}
	if yH <= jQ {
		goto w
	}
	abt = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	oJ = *(*int32)(unsafe.Add(a, uint32(abt+jQ<<2)))
	yI = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if yI < 1073741824 {
		oL = oJ
		yK = yI
		goto cI
	}
	oM = oJ
cJ:
	abu = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = abu + 1
	bK = oM
iW:
	if cx == 0 {
		goto aV
	}
	Bj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < Bj {
		goto aV
	}
	Bk = Bj + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = Bk
	if Bk != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = j
	Bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Bl {
		Bm = j
		goto iX
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = Bl + 1
	ac2 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Bm = ac2
iX:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Bm
	ac3 = m.G1
	ac4 = *(*int32)(unsafe.Add(a, uint32(ac3)+uint32(_consts[26])))
	Bn = 0
	fi = m.Env.PyObject_VectorcallMethod(m, ac4, b+224, int32(-2147483646), Bn)
	a = m.M
	kj = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if kj == Bn {
		goto aW
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < Bo {
		goto aW
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = Bp
	if Bp != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
aW:
	hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hd
	if fi != 0 {
		goto iY
	}
	he = 0
	BN = bK
	BO = he
	BP = 342
	BQ = hd
	BR = bw
	BS = he
	BT = he
	BU = he
	BV = he
iZ:
	Vu = BN
	Vv = BO
	Vw = BP
	Vx = BQ
	Vy = BR
	Vz = BS
	VA = BT
	VB = BU
	VC = BV
	VD = 0
	VE = bl
	goto cA
iB:
	aa8 = m.Env.PyObject_GetAttr(m, l4, ya)
	a = m.M
	bH = aa8
	goto iC
iD:
	yc = 0
	yd = m.Env.PyObject_IsTrue(m, bH)
	a = m.M
	if yc <= yd {
		ye = yd
		goto iE
	}
	aB = 0
	v = b
	y = aB
	z = aX
	A = i
	l = aB
	B = oC
	n = bH
	C = t
	o = aB
	D = d
	p = aB
	q = aB
	r = aB
	s = aB
	E = aB
	F = aB
	G = aB
	H = aB
	I = aB
	J = yc
	K = aB
	L = aB
	N = aB
	O = aB
	P = aB
	Q = aB
	R = aB
	S = aB
	T = aB
	U = aB
	V = aB
	W = aB
	X = aB
	Y = aB
	Z = aB
	aa = aB
	ab = aB
	ac = aB
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
iF:
	oD = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	oE = *(*int32)(unsafe.Add(a, uint32(c7)+12))
	yh = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < yh {
		goto i0
	}
	*(*int32)(unsafe.Add(a, uint32(oE))) = yh + 1
i0:
	yi = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < yi {
		goto i1
	}
	*(*int32)(unsafe.Add(a, uint32(oD))) = yi + 1
i1:
	yj = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < yj {
		goto cK
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = yk
	if yk != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
cK:
	e7 = oD
	jO = oE
	yl = 2
	ym = b + 224
	goto iG
i2:
	gT = 0
	Fn2204(m, gR, gT, gT)
	a = m.M
	yw = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < yw {
		nR = gP
		nS = gT
		goto u
	}
	yx = yw + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = yx
	if yx != 0 {
		nR = gP
		nS = gT
		goto u
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
	gw = gP
	gx = 0
	gy = gT
	goto o
iH:
	yn = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < yn {
		yo = gQ
		goto i3
	}
	*(*int32)(unsafe.Add(a, uint32(gQ))) = yn + 1
	abj = *(*int32)(unsafe.Add(a, uint32(b)+284))
	yo = abj
i3:
	gR = m.Env.PyObject_Vectorcall(m, e7, ym, yl, yo)
	a = m.M
	Fn2148(m, jO)
	a = m.M
	oG = *(*int32)(unsafe.Add(a, uint32(b)+284))
	yp = *(*int32)(unsafe.Add(a, uint32(oG)))
	if 1073741823 < yp {
		goto cL
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(oG))) = yq
	if yq != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, oG)
	a = m.M
cL:
	yr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = yr
	ys = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < ys {
		goto cM
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = yt
	if yt != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
cM:
	if gR != 0 {
		goto i2
	}
	yu = 0
	yv = yr
	goto iI
iO:
	abn = m.Env.PyObject_GetAttr(m, l4, yy)
	a = m.M
	bv = abn
	goto iP
iR:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = -1
	jP = m.Env.PyObject_GetIter(m, bv)
	a = m.M
	if jP == 0 {
		gU = 0
		Ww = gU
		Wx = oH
		Wy = bv
		Wz = gU
		WA = gU
		WB = gU
		WC = gU
		goto cq
	}
	abq = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	yD = *(*int32)(unsafe.Add(a, uint32(abq)+112))
	if yD != 0 {
		bw = jP
		oI = yD
		goto iT
	}
	gV = 0
	WD = gV
	WE = oH
	WF = bv
	WG = jP
	WH = gV
	WI = gV
	WJ = gV
	WK = gV
	goto cp
i4:
	fl = 0
	v2 = fl
	v3 = 348
	v4 = fl
	v5 = fl
	v6 = fl
	v7 = fl
	v8 = fl
	v9 = 0
	goto aS
cN:
	BZ = m.G1
	adm = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[2])))
	pO = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[27])))
	adn = *(*int32)(unsafe.Add(a, uint32(pO)+12))
	hj = m.Env.X_PyDict_GetItem_KnownHash(m, adm, pO, adn)
	a = m.M
	if hj == 0 {
		goto i5
	}
	B0 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < B0 {
		bL = hj
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(hj))) = B0 + 1
	bL = hj
cO:
	B3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B3 {
		goto i6
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B3 + 1
i6:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = f
	adr = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(adr)+uint32(_consts[28])))
	ads = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B5 = *(*int32)(unsafe.Add(a, uint32(ads)+72))
	if B5 == 0 {
		goto i7
	}
	adt = m.T0[B5].(func(*base.Module, int32, int32) int32)(m, l0, B4)
	a = m.M
	b5 = adt
i8:
	kp = 347
	if b5 != 0 {
		goto i9
	}
	B6 = 0
	VW = B6
	VX = B6
	goto cy
cP:
	BX = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < BX {
		goto cQ
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = BY
	if BY != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
cQ:
	if BW != 0 {
		cx = bK
		bl = fi
		goto cH
	}
	goto cN
aX:
	a5 = 0
	v = b
	y = px
	z = aX
	A = i
	l = py
	B = pz
	n = pA
	C = t
	o = pB
	D = d
	p = pC
	q = pD
	r = pE
	s = pF
	E = pG
	F = pH
	G = pI
	H = a5
	I = a5
	J = a5
	K = a5
	L = a5
	N = a5
	O = a5
	P = a5
	Q = a5
	R = a5
	S = a5
	T = a5
	U = a5
	V = a5
	W = a5
	X = a5
	Y = a5
	Z = a5
	aa = a5
	ab = a5
	ac = bl
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
w:
	yN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < yN {
		goto cR
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = yO
	if yO != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cR:
	aby = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(aby)+uint32(_consts[29])))
	abz = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	yQ = *(*int32)(unsafe.Add(a, uint32(abz)+72))
	if yQ == 0 {
		goto ja
	}
	abA = m.T0[yQ].(func(*base.Module, int32, int32) int32)(m, l4, yP)
	a = m.M
	bI = abA
jb:
	yR = 0
	yS = 350
	if bI != 0 {
		goto jc
	}
	ec = 0
	y3 = ec
	y4 = ec
	y5 = ec
	y6 = ec
	y7 = ec
	y8 = ec
	y9 = ec
jd:
	za = 0
	px = cx
	py = y3
	pz = yS
	pA = y4
	pB = y5
	pC = y6
	pD = y7
	pE = y8
	pF = y9
	pG = za
	pH = za
	pI = yR
	goto aX
iU:
	yL = m.T0[oI].(func(*base.Module, int32) int32)(m, bw)
	a = m.M
	if yL != 0 {
		bK = yL
		goto iW
	}
	yM = m.Env.PyErr_Occurred(m)
	a = m.M
	if yM == 0 {
		goto w
	}
	abv = m.G27
	abw = *(*int32)(unsafe.Add(a, uint32(abv)))
	abx = Fn2193(m, yM, abw)
	a = m.M
	if abx != 0 {
		goto je
	}
	cy = 0
	px = cx
	py = cy
	pz = 339
	pA = cy
	pB = bw
	pC = cy
	pD = cy
	pE = cy
	pF = cy
	pG = cy
	pH = cy
	pI = cy
	goto aX
cI:
	*(*int32)(unsafe.Add(a, uint32(oL))) = yK + 1
	oM = oL
	goto cJ
iV:
	if yH <= jQ {
		goto w
	}
	oK = *(*int32)(unsafe.Add(a, uint32(bw+16+jQ<<2)))
	yJ = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < yJ {
		oM = oK
		goto cJ
	}
	oL = oK
	yK = yJ
	goto cI
je:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ja:
	abB = m.Env.PyObject_GetAttr(m, l4, yP)
	a = m.M
	bI = abB
	goto jb
cS:
	zb = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < zb {
		goto cT
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = zc
	if zc != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cT:
	ed = cx
jf:
	if oN != 0 {
		goto jg
	}
	abF = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	abG = m.G37
	zd = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	jS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if abF != abG {
		goto jh
	}
	if zd <= jS {
		goto x
	}
	abH = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	oO = *(*int32)(unsafe.Add(a, uint32(abH+jS<<2)))
	ze = *(*int32)(unsafe.Add(a, uint32(oO)))
	if ze < 1073741824 {
		oQ = oO
		zg = ze
		goto cU
	}
	oR = oO
cV:
	abI = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = abI + 1
	aD = oR
ji:
	if ed == 0 {
		goto aY
	}
	zl = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < zl {
		goto aY
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = zm
	if zm != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
aY:
	oS = 0
	zn = m.Env.PySequence_Contains(m, x, aD)
	a = m.M
	if oS <= zn {
		goto jj
	}
	ej = 351
	ek = oS
j:
	hc = 0
	BN = aD
	BO = hc
	BP = ej
	BQ = bd
	BR = hc
	BS = hc
	BT = hc
	BU = hc
	BV = ek
	goto iZ
jc:
	yT = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	abC = m.G37
	if yT == abC {
		goto jk
	}
	abD = m.G32
	if yT != abD {
		goto jl
	}
jk:
	yU = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < yU {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = yU + 1
jm:
	yV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = yV
	bd = bI
	oN = yV
	goto cS
jl:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = -1
	jR = m.Env.PyObject_GetIter(m, bI)
	a = m.M
	if jR != 0 {
		goto jn
	}
	e8 = 0
	yX = e8
	yY = e8
	yZ = e8
	y0 = e8
	y1 = e8
	y2 = e8
jo:
	y3 = yX
	y4 = yY
	y5 = bI
	y6 = yZ
	y7 = y0
	y8 = y1
	y9 = y2
	goto jd
jn:
	abE = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	yW = *(*int32)(unsafe.Add(a, uint32(abE)+112))
	if yW != 0 {
		bd = jR
		oN = yW
		goto cS
	}
	gW = 0
	yX = gW
	yY = jR
	yZ = gW
	y0 = gW
	y1 = gW
	y2 = gW
	goto jo
aZ:
	db = 0
	vO = aD
	vP = db
	vQ = pv
	vR = bd
	vS = db
	vT = db
	vU = db
	vV = db
	vW = db
	vX = db
	vY = db
	vZ = pw
	v0 = bl
	goto aT
cW:
	pv = 355
	pw = jT
	goto aZ
jp:
	abM = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(abM)+uint32(_consts[30])))
	abN = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	zp = *(*int32)(unsafe.Add(a, uint32(abN)+72))
	if zp == 0 {
		goto jq
	}
	abO = m.T0[zp].(func(*base.Module, int32, int32) int32)(m, l4, zo)
	a = m.M
	ee = abO
jr:
	zq = 353
	if ee == 0 {
		ej = zq
		ek = oS
		goto j
	}
	zr = 0
	zs = m.Env.PySequence_Contains(m, ee, aD)
	a = m.M
	if zr <= zs {
		goto js
	}
	b1 = 0
	VG = aD
	VH = b1
	VI = zq
	VJ = bd
	VK = ee
	VL = b1
	VM = b1
	VN = b1
	VO = b1
	VP = b1
	VQ = b1
	VR = b1
	VS = b1
	VT = b1
	VU = zr
	VV = bl
	goto cz
x:
	zj = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < zj {
		goto cX
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = zk
	if zk != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
cX:
	aE = ed
	aF = bl
	goto co
jg:
	zh = m.T0[oN].(func(*base.Module, int32) int32)(m, bd)
	a = m.M
	if zh != 0 {
		aD = zh
		goto ji
	}
	zi = m.Env.PyErr_Occurred(m)
	a = m.M
	if zi == 0 {
		goto x
	}
	abJ = m.G27
	abK = *(*int32)(unsafe.Add(a, uint32(abJ)))
	abL = Fn2193(m, zi, abK)
	a = m.M
	if abL != 0 {
		goto jt
	}
	c8 = 0
	px = ed
	py = c8
	pz = yS
	pA = bd
	pB = c8
	pC = c8
	pD = c8
	pE = c8
	pF = c8
	pG = c8
	pH = c8
	pI = yR
	goto aX
cU:
	*(*int32)(unsafe.Add(a, uint32(oQ))) = zg + 1
	oR = oQ
	goto cV
jh:
	if zd <= jS {
		goto x
	}
	oP = *(*int32)(unsafe.Add(a, uint32(bd+16+jS<<2)))
	zf = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < zf {
		oR = oP
		goto cV
	}
	oQ = oP
	zg = zf
	goto cU
jt:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
jj:
	if zn == 1 {
		ed = aD
		goto jf
	}
	goto jp
jq:
	abP = m.Env.PyObject_GetAttr(m, l4, zo)
	a = m.M
	ee = abP
	goto jr
js:
	zt = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < zt {
		goto cY
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = zu
	if zu != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
cY:
	if zs != 1 {
		goto ju
	}
	abQ = m.G1
	abR = *(*int32)(unsafe.Add(a, uint32(abQ)+uint32(_consts[18])))
	zv = Fn2163(m, abR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = zv
	jT = 0
	e9 = 354
	if zv == jT {
		pv = e9
		pw = jT
		goto aZ
	}
	abS = m.G1
	jU = m.Env.PyObject_Repr(m, aD)
	a = m.M
	if jU == 0 {
		goto cW
	}
	abT = *(*int32)(unsafe.Add(a, uint32(abS)+uint32(_consts[31])))
	abU = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	abV = m.G25
	if abU == abV {
		c9 = jU
		goto jv
	}
	zw = Fn2287(m, jU, abT)
	a = m.M
	if zw == 0 {
		goto cW
	}
	c9 = zw
jv:
	zx = m.G1
	abW = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = abW
	abX = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = abX
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c9
	abY = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	zy = abY + 146
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = zy
	zz = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	zA = zz<<25>>31 + int32(uint32(zz)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = zA
	zB = Fn2286(m, b+192, 3, zy, zA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = zB
	if zB != 0 {
		goto jw
	}
	gX = 0
	zW = gX
	zX = 355
	zY = gX
	zZ = gX
	z0 = gX
	z1 = c9
	z2 = gX
	z3 = jT
jx:
	z4 = 0
	vO = aD
	vP = zW
	vQ = zX
	vR = bd
	vS = zY
	vT = zZ
	vU = z0
	vV = z1
	vW = z2
	vX = z4
	vY = z4
	vZ = z3
	v0 = bl
	goto aT
jy:
	z5 = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < z5 {
		goto cZ
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = z6
	if z6 != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
cZ:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+284))
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fb
	z7 = m.Env.PyObject_IsInstance(m, jX, d)
	a = m.M
	if z7 == fb {
		goto jz
	}
	if z7 != -1 {
		goto jA
	}
	j6 = 360
a0:
	j7 = 0
	A7 = j7
	A8 = j6
	A9 = j7
	Ba = j7
	Bb = j7
jB:
	Bc = 0
	kb = A7
	kc = A8
	kd = Bc
	ke = A9
	kf = Ba
	kg = Bb
	kh = Bc
	ki = fb
a1:
	aY = 0
	v = b
	y = aD
	z = aX
	A = i
	l = kb
	B = kc
	n = bd
	C = t
	o = kd
	D = d
	p = ke
	q = kf
	r = kg
	s = kh
	E = ki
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
	V = aY
	W = aY
	X = aY
	Y = aY
	Z = aY
	aa = aY
	ab = jX
	ac = bl
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
ju:
	ab4 = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(ab4)+uint32(_consts[28])))
	ab5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	zT = *(*int32)(unsafe.Add(a, uint32(ab5)+72))
	if zT == 0 {
		goto jC
	}
	ab6 = m.T0[zT].(func(*base.Module, int32, int32) int32)(m, l0, zS)
	a = m.M
	eg = ab6
jD:
	o1 = 0
	zU = 359
	if eg == o1 {
		pv = zU
		pw = o1
		goto aZ
	}
	zV = Fn2297(m, eg, aD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = zV
	if zV != 0 {
		goto jy
	}
	g1 = 0
	zW = g1
	zX = zU
	zY = eg
	zZ = g1
	z0 = g1
	z1 = g1
	z2 = g1
	z3 = o1
	goto jx
jw:
	zC = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < zC {
		goto c0
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = zD
	if zD != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
c0:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	abZ = *(*int32)(unsafe.Add(a, uint32(oT)+4))
	ab0 = m.G22
	if abZ == ab0 {
		goto jE
	}
	jV = b0
	jW = -2147483647
	fa = 0
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fa
	ab1 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ab1
	zI = m.G1
	ab2 = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ab2
	ef = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[23])))
	if ef != 0 {
		goto jF
	}
	ej = e9
	ek = fa
	goto j
jE:
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+8))
	gY = *(*int32)(unsafe.Add(a, uint32(oT)+12))
	zE = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < zE {
		goto jG
	}
	*(*int32)(unsafe.Add(a, uint32(gY))) = zE + 1
jG:
	zF = *(*int32)(unsafe.Add(a, uint32(oU)))
	if 1073741823 < zF {
		goto jH
	}
	*(*int32)(unsafe.Add(a, uint32(oU))) = zF + 1
jH:
	oV = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = oU
	oW = 2
	oX = b + 224
	zG = *(*int32)(unsafe.Add(a, uint32(oV)))
	if 1073741823 < zG {
		jV = oX
		jW = oW
		fa = gY
		goto a2
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(oV))) = zH
	if zH != 0 {
		jV = oX
		jW = oW
		fa = gY
		goto a2
	}
	m.Env.X_Py_Dealloc(m, oV)
	a = m.M
	jV = oX
	jW = oW
	fa = gY
	goto a2
jF:
	zJ = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < zJ {
		goto jI
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = zJ + 1
jI:
	ab3 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	gZ = m.Env.PyObject_Vectorcall(m, ab3, jV, jW, ef)
	a = m.M
	Fn2148(m, fa)
	a = m.M
	oY = *(*int32)(unsafe.Add(a, uint32(b)+272))
	zK = *(*int32)(unsafe.Add(a, uint32(oY)))
	if 1073741823 < zK {
		goto c1
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(oY))) = zL
	if zL != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, oY)
	a = m.M
c1:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	zM = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < zM {
		goto c2
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = zN
	if zN != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
c2:
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	zO = *(*int32)(unsafe.Add(a, uint32(oZ)))
	if 1073741823 < zO {
		goto c3
	}
	zP = zO + -1
	*(*int32)(unsafe.Add(a, uint32(oZ))) = zP
	if zP != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, oZ)
	a = m.M
c3:
	o0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = o0
	if gZ == o0 {
		ej = e9
		ek = o0
		goto j
	}
	g0 = 0
	Fn2204(m, gZ, g0, g0)
	a = m.M
	zQ = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < zQ {
		ej = e9
		ek = g0
		goto j
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = zR
	if zR != 0 {
		ej = e9
		ek = g0
		goto j
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
	ej = e9
	ek = g0
	goto j
jC:
	ab7 = m.Env.PyObject_GetAttr(m, l0, zS)
	a = m.M
	eg = ab7
	goto jD
a3:
	kb = po
	kc = pp
	kd = pq
	ke = pr
	kf = ps
	kg = pt
	kh = pu
	ki = 0
	goto a1
c4:
	Bi = 0
	po = Bd
	pp = Be
	pq = Bi
	pr = Bf
	ps = Bg
	pt = Bh
	pu = Bi
	goto a3
k:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ei
	pn = 0
	Bd = pn
	Be = fh
	Bf = ei
	Bg = pn
	Bh = pn
	goto c4
y:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ff
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fg
	AQ = m.G1
	acZ = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = acZ
	ha = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ha
	if ha != 0 {
		goto jJ
	}
	A2 = fg
	A3 = da
	A4 = ff
jK:
	pl = 0
	po = pl
	pp = g2
	pq = A2
	pr = pl
	ps = pl
	pt = A3
	pu = A4
	goto a3
jL:
	g8 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	g9 = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	AM = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < AM {
		goto jM
	}
	*(*int32)(unsafe.Add(a, uint32(g9))) = AM + 1
jM:
	AN = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < AN {
		goto jN
	}
	*(*int32)(unsafe.Add(a, uint32(g8))) = AN + 1
jN:
	pi = 2
	pj = b + 224
	AO = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < AO {
		da = g8
		fg = g9
		j9 = pj
		ka = pi
		goto y
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = AP
	if AP != 0 {
		da = g8
		fg = g9
		j9 = pj
		ka = pi
		goto y
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	da = g8
	fg = g9
	j9 = pj
	ka = pi
	goto y
c5:
	ph = 0
	A7 = ph
	A8 = 362
	A9 = ph
	Ba = ph
	Bb = b2
	goto jB
c6:
	AF = m.G1
	acU = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = acU
	acV = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = acV
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j8
	acW = *(*int32)(unsafe.Add(a, uint32(j8)+8))
	AG = acW + 33
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = AG
	AH = *(*int32)(unsafe.Add(a, uint32(j8)+16))
	AI = AH<<25>>31 + int32(uint32(AH)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = AI
	ff = Fn2286(m, b+192, 3, AG, AI)
	a = m.M
	if ff == 0 {
		goto c5
	}
	pg = *(*int32)(unsafe.Add(a, uint32(b)+272))
	AJ = *(*int32)(unsafe.Add(a, uint32(pg)))
	if 1073741823 < AJ {
		goto c7
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(pg))) = AK
	if AK != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, pg)
	a = m.M
c7:
	AL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = AL
	acX = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	acY = m.G22
	if acX == acY {
		goto jL
	}
	da = b2
	fg = AL
	j9 = b0
	ka = -2147483647
	goto y
jz:
	ace = m.G1
	acf = *(*int32)(unsafe.Add(a, uint32(ace)+uint32(_consts[18])))
	z8 = Fn2163(m, acf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = z8
	g4 = 365
	if z8 == 0 {
		j6 = g4
		goto a0
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	acg = m.G25
	if o3 != acg {
		goto jO
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < z9 {
		bJ = aD
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = z9 + 1
	bJ = aD
c8:
	acs = m.G1
	jZ = m.Env.PyObject_Repr(m, jX)
	a = m.M
	if jZ == 0 {
		goto c9
	}
	act = *(*int32)(unsafe.Add(a, uint32(acs)+uint32(_consts[31])))
	acu = *(*int32)(unsafe.Add(a, uint32(jZ)+4))
	acv = m.G25
	if acu != acv {
		goto jP
	}
	cz = jZ
jQ:
	o4 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	acw = m.G25
	if o4 != acw {
		goto jR
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Ab {
		cA = aD
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = Ab + 1
	cA = aD
da:
	j2 = m.G1
	acI = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = acI
	acJ = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = acJ
	acK = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = acK
	acL = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = acL
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cz
	acM = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bJ
	acN = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cA
	acO = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	Ac = acN + acM + acO + 240
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Ac
	Ad = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	o5 = 25
	o6 = 31
	o7 = 2
	j3 = 7
	Ae = *(*int32)(unsafe.Add(a, uint32(bJ)+16))
	Af = *(*int32)(unsafe.Add(a, uint32(cA)+16))
	Ag = Ad<<(uint(o5)%32)>>(uint(o6)%32) + int32(uint32(Ad)>>(uint(o7)%32))&j3 | (Ae<<(uint(o5)%32)>>(uint(o6)%32) + int32(uint32(Ae)>>(uint(o7)%32))&j3) | (Af<<(uint(o5)%32)>>(uint(o6)%32) + int32(uint32(Af)>>(uint(o7)%32))&j3)
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = Ag
	fd = Fn2286(m, b+224, j3, Ac, Ag)
	a = m.M
	if fd != 0 {
		goto jS
	}
	aU = 0
	v = b
	y = aD
	z = aX
	A = i
	l = cA
	B = 366
	n = bd
	C = t
	o = cz
	D = d
	p = aU
	q = aU
	r = aU
	s = bJ
	E = fb
	F = aU
	G = aU
	H = aU
	I = aU
	J = aU
	K = aU
	L = aU
	N = aU
	O = aU
	P = aU
	Q = aU
	R = aU
	S = aU
	T = aU
	U = aU
	V = aU
	W = aU
	X = aU
	Y = aU
	Z = aU
	aa = aU
	ab = jX
	ac = bl
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
jA:
	g2 = 361
	ab8 = m.G1
	ab9 = *(*int32)(unsafe.Add(a, uint32(ab8)+uint32(_consts[18])))
	b2 = Fn2163(m, ab9)
	a = m.M
	if b2 == 0 {
		j6 = g2
		goto a0
	}
	aca = m.G1
	g3 = m.Env.PyObject_Repr(m, aD)
	a = m.M
	if g3 == 0 {
		fc = 0
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = fc
		po = fc
		pp = 362
		pq = fc
		pr = fc
		ps = fc
		pt = b2
		pu = fc
		goto a3
	}
	acb = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[31])))
	acc = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	acd = m.G25
	if acc == acd {
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = g3
		j8 = g3
		goto c6
	}
	o2 = Fn2287(m, g3, acb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o2
	if o2 != 0 {
		j8 = o2
		goto c6
	}
	goto c5
jO:
	ach = m.G24
	if o3 != ach {
		goto jT
	}
	aci = m.G24
	acj = *(*int32)(unsafe.Add(a, uint32(aci)+44))
	ack = m.T0[acj].(func(*base.Module, int32) int32)(m, aD)
	a = m.M
	jY = ack
db:
	if jY != 0 {
		bJ = jY
		goto c8
	}
	j6 = 366
	goto a0
jT:
	acl = m.G23
	if o3 == acl {
		acm = m.G23
		acn = *(*int32)(unsafe.Add(a, uint32(acm)+44))
		aco = m.T0[acn].(func(*base.Module, int32) int32)(m, aD)
		a = m.M
		jY = aco
		goto db
	}
	acp = m.G1
	acq = *(*int32)(unsafe.Add(a, uint32(acp)+uint32(_consts[31])))
	acr = m.Env.PyObject_Format(m, aD, acq)
	a = m.M
	jY = acr
	goto db
c9:
	g7 = 0
	kb = g7
	kc = 366
	kd = g7
	ke = g7
	kf = g7
	kg = g7
	kh = bJ
	ki = fb
	goto a1
jP:
	Aa = Fn2287(m, jZ, act)
	a = m.M
	if Aa == 0 {
		goto c9
	}
	cz = Aa
	goto jQ
jR:
	acx = m.G24
	if o4 != acx {
		goto jU
	}
	acy = m.G24
	acz = *(*int32)(unsafe.Add(a, uint32(acy)+44))
	acA = m.T0[acz].(func(*base.Module, int32) int32)(m, aD)
	a = m.M
	j0 = acA
dc:
	if j0 != 0 {
		cA = j0
		goto da
	}
	j1 = 0
	kb = j1
	kc = 367
	kd = cz
	ke = j1
	kf = j1
	kg = j1
	kh = bJ
	ki = fb
	goto a1
jU:
	acB = m.G23
	if o4 == acB {
		acC = m.G23
		acD = *(*int32)(unsafe.Add(a, uint32(acC)+44))
		acE = m.T0[acD].(func(*base.Module, int32) int32)(m, aD)
		a = m.M
		j0 = acE
		goto dc
	}
	acF = m.G1
	acG = *(*int32)(unsafe.Add(a, uint32(acF)+uint32(_consts[31])))
	acH = m.Env.PyObject_Format(m, aD, acG)
	a = m.M
	j0 = acH
	goto dc
jS:
	Ah = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < Ah {
		goto dd
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = Ai
	if Ai != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
dd:
	Aj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < Aj {
		goto de
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = Ak
	if Ak != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
de:
	Al = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < Al {
		goto df
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = Am
	if Am != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
df:
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	acP = *(*int32)(unsafe.Add(a, uint32(o8)+4))
	acQ = m.G22
	if acP == acQ {
		goto jV
	}
	fe = 0
	j4 = -2147483647
	j5 = a8
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fe
	Ar = m.G1
	acR = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = acR
	eh = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[23])))
	if eh != 0 {
		goto jW
	}
	AA = fe
	AB = fd
jX:
	AC = 0
	Bd = AC
	Be = g4
	Bf = AB
	Bg = AC
	Bh = AA
	goto c4
jV:
	o9 = *(*int32)(unsafe.Add(a, uint32(o8)+8))
	g5 = *(*int32)(unsafe.Add(a, uint32(o8)+12))
	An = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < An {
		goto jY
	}
	*(*int32)(unsafe.Add(a, uint32(g5))) = An + 1
jY:
	Ao = *(*int32)(unsafe.Add(a, uint32(o9)))
	if 1073741823 < Ao {
		goto jZ
	}
	*(*int32)(unsafe.Add(a, uint32(o9))) = Ao + 1
jZ:
	pa = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o9
	pb = 2
	pc = b + 192
	Ap = *(*int32)(unsafe.Add(a, uint32(pa)))
	if 1073741823 < Ap {
		fe = g5
		j4 = pb
		j5 = pc
		goto a4
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(pa))) = Aq
	if Aq != 0 {
		fe = g5
		j4 = pb
		j5 = pc
		goto a4
	}
	m.Env.X_Py_Dealloc(m, pa)
	a = m.M
	fe = g5
	j4 = pb
	j5 = pc
	goto a4
j0:
	g6 = 0
	Fn2204(m, Az, g6, g6)
	a = m.M
	pf = *(*int32)(unsafe.Add(a, uint32(b)+284))
	AD = *(*int32)(unsafe.Add(a, uint32(pf)))
	if 1073741823 < AD {
		fh = g4
		ei = g6
		goto k
	}
	AE = AD + -1
	*(*int32)(unsafe.Add(a, uint32(pf))) = AE
	if AE != 0 {
		fh = g4
		ei = g6
		goto k
	}
	m.Env.X_Py_Dealloc(m, pf)
	a = m.M
	fh = g4
	ei = g6
	goto k
jW:
	As = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < As {
		goto j1
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = As + 1
j1:
	acS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	acT = m.Env.PyObject_Vectorcall(m, acS, j5, j4, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = acT
	Fn2148(m, fe)
	a = m.M
	At = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < At {
		goto dg
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = Au
	if Au != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
dg:
	Av = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < Av {
		goto dh
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = Aw
	if Aw != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
dh:
	pd = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Ax = *(*int32)(unsafe.Add(a, uint32(pd)))
	if 1073741823 < Ax {
		goto di
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(pd))) = Ay
	if Ay != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, pd)
	a = m.M
di:
	pe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = pe
	Az = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if Az != 0 {
		goto j0
	}
	AA = pe
	AB = pe
	goto jX
j2:
	hb = 0
	Fn2204(m, A1, hb, hb)
	a = m.M
	pm = *(*int32)(unsafe.Add(a, uint32(b)+284))
	A5 = *(*int32)(unsafe.Add(a, uint32(pm)))
	if 1073741823 < A5 {
		fh = g2
		ei = hb
		goto k
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(pm))) = A6
	if A6 != 0 {
		fh = g2
		ei = hb
		goto k
	}
	m.Env.X_Py_Dealloc(m, pm)
	a = m.M
	fh = g2
	ei = hb
	goto k
jJ:
	AR = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < AR {
		AS = ha
		goto j3
	}
	*(*int32)(unsafe.Add(a, uint32(ha))) = AR + 1
	ac0 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	AS = ac0
j3:
	ac1 = m.Env.PyObject_Vectorcall(m, da, j9, ka, AS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ac1
	Fn2148(m, fg)
	a = m.M
	AT = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < AT {
		goto dj
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = AU
	if AU != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
dj:
	pk = *(*int32)(unsafe.Add(a, uint32(b)+272))
	AV = *(*int32)(unsafe.Add(a, uint32(pk)))
	if 1073741823 < AV {
		goto dk
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(pk))) = AW
	if AW != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, pk)
	a = m.M
dk:
	AX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = AX
	AY = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < AY {
		goto dl
	}
	AZ = AY + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = AZ
	if AZ != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
dl:
	A0 = 0
	A1 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if A1 != 0 {
		goto j2
	}
	A2 = A0
	A3 = AX
	A4 = A0
	goto jK
iY:
	if bl == 0 {
		goto a5
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Bq {
		goto a5
	}
	Br = Bq + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Br
	if Br != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
a5:
	ac5 = m.G5
	if fi == ac5 {
		goto cN
	}
	Bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Bs
	Bt = m.G1
	ac6 = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[2])))
	pJ = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[13])))
	ac7 = *(*int32)(unsafe.Add(a, uint32(pJ)+12))
	hf = m.Env.X_PyDict_GetItem_KnownHash(m, ac6, pJ, ac7)
	a = m.M
	if hf == Bs {
		goto j4
	}
	Bu = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < Bu {
		cB = hf
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(hf))) = Bu + 1
	cB = hf
dm:
	adb = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(adb)+uint32(_consts[41])))
	adc = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	By = *(*int32)(unsafe.Add(a, uint32(adc)+72))
	if By == 0 {
		goto j5
	}
	add = m.T0[By].(func(*base.Module, int32, int32) int32)(m, cB, Bx)
	a = m.M
	b3 = add
j6:
	kk = 343
	if b3 != 0 {
		goto j7
	}
	kl = 0
	nJ = kl
	nK = kk
	nL = hd
	nM = kl
	nN = kl
	nO = kl
	nP = cB
	goto v
j4:
	Bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if Bv == 0 {
		goto j8
	}
	ac8 = m.G17
	ac9 = *(*int32)(unsafe.Add(a, uint32(ac8)))
	ada = m.Env.PyErr_GivenExceptionMatches(m, Bv, ac9)
	a = m.M
	if ada == 0 {
		goto cu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
j8:
	Bw = Fn2174(m, pJ)
	a = m.M
	if Bw == 0 {
		goto cu
	}
	cB = Bw
	goto dm
j5:
	ade = m.Env.PyObject_GetAttr(m, cB, Bx)
	a = m.M
	b3 = ade
	goto j6
j7:
	Bz = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < Bz {
		goto dn
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = BA
	if BA != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
dn:
	pK = 0
	hg = Fn2300(m, fi, pK, pK)
	a = m.M
	if hg == 0 {
		dc = 0
		V7 = dc
		V8 = kk
		V9 = dc
		Wa = dc
		Wb = dc
		Wc = b3
		Wd = dc
		We = dc
		Wf = dc
		Wg = dc
		Wh = pK
		goto cs
	}
	adf = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	adg = m.G22
	if adf == adg {
		goto j9
	}
	km = -2147483647
	el = b3
	kn = b0
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hg
	adh = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = adh
	b4 = Fn2168(m, el, kn, km)
	a = m.M
	ko = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if ko == 0 {
		goto a7
	}
	BF = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < BF {
		goto a7
	}
	BG = BF + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = BG
	if BG != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	BH = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < BH {
		goto do
	}
	BI = BH + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = BI
	if BI != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
do:
	BJ = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < BJ {
		goto dp
	}
	BK = BJ + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = BK
	if BK != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
dp:
	if b4 == 0 {
		VZ = kk
		goto cw
	}
	adi = m.G12
	if b4 == adi {
		goto dq
	}
	adj = m.G11
	if b4 == adj {
		goto dq
	}
	adk = m.G5
	if b4 != adk {
		goto ka
	}
dq:
	adl = m.G12
	BW = base.B2i32(b4 == adl)
	goto cP
j9:
	pL = *(*int32)(unsafe.Add(a, uint32(b3)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = pL
	hh = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	BB = *(*int32)(unsafe.Add(a, uint32(pL)))
	if 1073741823 < BB {
		goto kb
	}
	*(*int32)(unsafe.Add(a, uint32(pL))) = BB + 1
kb:
	BC = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < BC {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(hh))) = BC + 1
kc:
	pM = 2
	pN = b + 224
	BD = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < BD {
		km = pM
		el = hh
		kn = pN
		goto a6
	}
	BE = BD + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = BE
	if BE != 0 {
		km = pM
		el = hh
		kn = pN
		goto a6
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	km = pM
	el = hh
	kn = pN
	goto a6
ka:
	BL = 0
	BM = m.Env.PyObject_IsTrue(m, b4)
	a = m.M
	if BL <= BM {
		BW = BM
		goto cP
	}
	hi = 0
	v2 = hi
	v3 = kk
	v4 = b4
	v5 = hi
	v6 = hi
	v7 = hi
	v8 = hi
	v9 = BL
	goto aS
i5:
	B1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if B1 == 0 {
		goto kd
	}
	ado = m.G17
	adp = *(*int32)(unsafe.Add(a, uint32(ado)))
	adq = m.Env.PyErr_GivenExceptionMatches(m, B1, adp)
	a = m.M
	if adq == 0 {
		goto cx
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kd:
	B2 = Fn2174(m, pO)
	a = m.M
	if B2 == 0 {
		goto cx
	}
	bL = B2
	goto cO
i7:
	adu = m.Env.PyObject_GetAttr(m, l0, B4)
	a = m.M
	b5 = adu
	goto i8
i9:
	B7 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+52))
	B9 = *(*int32)(unsafe.Add(a, uint32(B7)+56))
	if B9 == 0 {
		goto dr
	}
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+4))
	if Ca == 0 {
		goto dr
	}
	adv = m.T0[Ca].(func(*base.Module, int32, int32) int32)(m, b5, bK)
	a = m.M
	dd = adv
ds:
	if dd != 0 {
		goto ke
	}
	VW = b5
	VX = 0
	goto cy
dr:
	if B8 == 0 {
		goto kf
	}
	adw = *(*int32)(unsafe.Add(a, uint32(B8)+12))
	if adw != 0 {
		adx = Fn2291(m, b5, bK)
		a = m.M
		dd = adx
		goto ds
	}
kf:
	ady = Fn2292(m, b5, bK)
	a = m.M
	dd = ady
	goto ds
ke:
	Cb = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < Cb {
		goto dt
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = Cc
	if Cc != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
dt:
	pP = *(*int32)(unsafe.Add(a, uint32(b)+272))
	adz = *(*int32)(unsafe.Add(a, uint32(pP)+4))
	adA = m.G22
	if adz == adA {
		goto kg
	}
	cC = 0
	kq = b0
	kr = -2147483648
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cC
	adB = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(adB)+uint32(_consts[42])))
	if em != 0 {
		goto kh
	}
	Cq = dd
	Cr = cC
ki:
	V0 = 0
	V1 = kp
	V2 = Cq
	V3 = Cr
	V4 = bL
	goto cv
kg:
	pQ = *(*int32)(unsafe.Add(a, uint32(pP)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(pP)+12))
	Cd = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < Cd {
		goto kj
	}
	*(*int32)(unsafe.Add(a, uint32(hk))) = Cd + 1
kj:
	Ce = *(*int32)(unsafe.Add(a, uint32(pQ)))
	if 1073741823 < Ce {
		goto kk
	}
	*(*int32)(unsafe.Add(a, uint32(pQ))) = Ce + 1
kk:
	pR = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = pQ
	pS = 1
	pT = b + 224
	Cf = *(*int32)(unsafe.Add(a, uint32(pR)))
	if 1073741823 < Cf {
		cC = hk
		kq = pT
		kr = pS
		goto a8
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(pR))) = Cg
	if Cg != 0 {
		cC = hk
		kq = pT
		kr = pS
		goto a8
	}
	m.Env.X_Py_Dealloc(m, pR)
	a = m.M
	cC = hk
	kq = pT
	kr = pS
	goto a8
kl:
	adF = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	adG = m.G22
	if adF == adG {
		goto km
	}
	Cw = -2147483646
	fj = 0
	Cx = b0
	hl = bL
kn:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fj
	adH = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = adH
	adI = m.G1
	adJ = *(*int32)(unsafe.Add(a, uint32(adI)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = adJ
	fk = Fn2168(m, hl, Cx, Cw)
	a = m.M
	if fj == 0 {
		goto a9
	}
	Cy = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < Cy {
		goto a9
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = Cz
	if Cz != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
a9:
	pY = *(*int32)(unsafe.Add(a, uint32(b)+284))
	CA = *(*int32)(unsafe.Add(a, uint32(pY)))
	if 1073741823 < CA {
		goto du
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(pY))) = CB
	if CB != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, pY)
	a = m.M
du:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	CC = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < CC {
		goto dv
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = CD
	if CD != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
dv:
	if fk == 0 {
		VZ = kp
		goto cw
	}
	CE = 0
	adK = m.Env.PyDict_SetItem(m, al, bK, fk)
	a = m.M
	if CE <= adK {
		goto ko
	}
	hm = 0
	v2 = hm
	v3 = kp
	v4 = fk
	v5 = hm
	v6 = hm
	v7 = hm
	v8 = hm
	v9 = CE
	goto aS
kh:
	Ch = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < Ch {
		goto kp
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = Ch + 1
kp:
	adC = *(*int32)(unsafe.Add(a, uint32(b)+272))
	adD = m.Env.PyObject_Vectorcall(m, adC, kq, kr, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = adD
	if cC == 0 {
		goto ba
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < Ci {
		goto ba
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = Cj
	if Cj != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
ba:
	Ck = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < Ck {
		goto dw
	}
	Cl = Ck + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = Cl
	if Cl != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
dw:
	Cm = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < Cm {
		goto dx
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = Cn
	if Cn != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
dx:
	pU = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Co = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < Co {
		goto dy
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(pU))) = Cp
	if Cp != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
dy:
	pV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = pV
	adE = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if adE != 0 {
		goto kl
	}
	Cq = pV
	Cr = pV
	goto ki
km:
	pW = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	pX = *(*int32)(unsafe.Add(a, uint32(bL)+12))
	Cs = *(*int32)(unsafe.Add(a, uint32(pX)))
	if 1073741823 < Cs {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(pX))) = Cs + 1
kq:
	Ct = *(*int32)(unsafe.Add(a, uint32(pW)))
	if 1073741823 < Ct {
		goto kr
	}
	*(*int32)(unsafe.Add(a, uint32(pW))) = Ct + 1
kr:
	Cu = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Cu {
		goto dz
	}
	Cv = Cu + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = Cv
	if Cv != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
dz:
	Cw = 3
	fj = pX
	Cx = b + 224
	hl = pW
	goto kn
ko:
	CF = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < CF {
		goto dA
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = CG
	if CG != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
dA:
	adL = m.Env.PyObject_DelAttr(m, l0, bK)
	a = m.M
	if adL != -1 {
		cx = bK
		bl = fi
		goto cH
	}
	goto i4
iy:
	CH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = CH
	adM = m.G1
	adN = *(*int32)(unsafe.Add(a, uint32(adM)+uint32(_consts[43])))
	hn = Fn2163(m, adN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hn
	if hn != 0 {
		goto ks
	}
	b6 = 0
	Vi = b6
	Vj = b6
	Vk = b6
	Vl = b6
	Vm = b6
	Vn = b6
	Vo = b6
	Vp = b6
	Vq = b6
	Vr = b6
	Vs = CH
kt:
	Vt = 0
	vB = Vi
	vC = Vj
	vD = Vk
	vE = Vl
	vF = Vm
	vG = Vn
	vH = Vo
	vI = Vp
	vJ = Vq
	vK = Vr
	vL = Vs
	vM = Vt
	vN = Vt
dB:
	bi = 0
	v = b
	y = aE
	z = aX
	A = i
	l = vB
	B = 374
	n = vC
	C = t
	o = vD
	D = d
	p = vE
	q = vF
	r = vG
	s = vH
	E = vI
	F = vJ
	G = vK
	H = vL
	I = vM
	J = vN
	K = bi
	L = bi
	N = bi
	O = bi
	P = bi
	Q = bi
	R = bi
	S = bi
	T = bi
	U = bi
	V = bi
	W = bi
	X = bi
	Y = bi
	Z = bi
	aa = aw
	ab = bi
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
ks:
	adO = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	adP = m.G22
	if adO != adP {
		ks = -2147483648
		kt = b0
		goto bb
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(hn)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = pZ
	p0 = *(*int32)(unsafe.Add(a, uint32(hn)+8))
	CI = *(*int32)(unsafe.Add(a, uint32(pZ)))
	if 1073741823 < CI {
		goto ku
	}
	*(*int32)(unsafe.Add(a, uint32(pZ))) = CI + 1
ku:
	CJ = *(*int32)(unsafe.Add(a, uint32(p0)))
	if 1073741823 < CJ {
		goto kv
	}
	*(*int32)(unsafe.Add(a, uint32(p0))) = CJ + 1
kv:
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = p0
	p2 = 1
	p3 = b + 224
	CK = *(*int32)(unsafe.Add(a, uint32(p1)))
	if 1073741823 < CK {
		ks = p2
		kt = p3
		goto bb
	}
	CL = CK + -1
	*(*int32)(unsafe.Add(a, uint32(p1))) = CL
	if CL != 0 {
		ks = p2
		kt = p3
		goto bb
	}
	m.Env.X_Py_Dealloc(m, p1)
	a = m.M
	ks = p2
	kt = p3
bb:
	ho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ho
	adQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = adQ
	adR = *(*int32)(unsafe.Add(a, uint32(b)+272))
	a9 = Fn2168(m, adR, kt, ks)
	a = m.M
	adS = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn2148(m, adS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ho
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	CM = *(*int32)(unsafe.Add(a, uint32(p4)))
	if 1073741823 < CM {
		goto dC
	}
	CN = CM + -1
	*(*int32)(unsafe.Add(a, uint32(p4))) = CN
	if CN != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, p4)
	a = m.M
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	if a9 != 0 {
		goto kw
	}
	fm = 0
	vu = fm
	vv = fm
	vw = ho
	vx = fm
	vy = fm
	vz = fm
	vA = fm
dD:
	nH = 0
	Vi = vu
	Vj = vv
	Vk = vw
	Vl = vx
	Vm = vy
	Vn = vz
	Vo = vA
	Vp = nH
	Vq = nH
	Vr = nH
	Vs = nH
	goto kt
kw:
	CO = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	adT = m.G32
	if CO == adT {
		goto kx
	}
	adU = m.G37
	if CO != adU {
		goto ky
	}
	CP = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if CP != 2 {
		hp = CP
		goto dE
	}
	CQ = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	p5 = *(*int32)(unsafe.Add(a, uint32(CQ)))
	CR = *(*int32)(unsafe.Add(a, uint32(p5)))
	if 1073741823 < CR {
		CS = CQ
		goto kz
	}
	*(*int32)(unsafe.Add(a, uint32(p5))) = CR + 1
	adV = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	CS = adV
kz:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = p5
	p6 = *(*int32)(unsafe.Add(a, uint32(CS)+4))
	CT = *(*int32)(unsafe.Add(a, uint32(p6)))
	if 1073741823 < CT {
		goto kA
	}
	*(*int32)(unsafe.Add(a, uint32(p6))) = CT + 1
kA:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = p6
dF:
	CZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < CZ {
		goto z
	}
	C0 = CZ + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = C0
	if C0 == 0 {
		C7 = a9
		goto dG
	}
z:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ku
	aL = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ku
	ay = m.Env.PySet_New(m, ku)
	a = m.M
	if ay != 0 {
		goto kB
	}
	aP = 0
	v = b
	y = aE
	z = aX
	A = i
	l = aP
	B = 376
	n = ku
	C = t
	o = aP
	D = d
	p = aP
	q = aP
	r = aP
	s = aP
	E = aP
	F = aP
	G = aP
	H = aP
	I = aP
	J = aP
	K = aP
	L = aP
	N = aP
	O = aP
	P = aP
	Q = aP
	R = aP
	S = aP
	T = aP
	U = aP
	V = aP
	W = aP
	X = aP
	Y = aL
	Z = aK
	aa = aw
	ab = aP
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
dH:
	Ve = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < Ve {
		goto dI
	}
	Vf = Ve + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = Vf
	if Vf != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dI:
	apt = Fn2294(m)
	a = m.M
	if apt != 0 {
		goto kC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Vd
	Vg = m.G1
	if qc != 0 {
		goto kD
	}
	Vh = 21106
kE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Vg + Vh
	apu = m.G26
	apv = *(*int32)(unsafe.Add(a, uint32(apu)))
	apw = m.Env.PyErr_Format(m, apv, Vg+41674, b+160)
	a = m.M
kC:
	gu = 0
	vu = gu
	vv = 0
	vw = gu
	vx = gu
	vy = gu
	vz = gu
	vA = gu
	goto dD
dG:
	m.Env.X_Py_Dealloc(m, C7)
	a = m.M
	goto z
kF:
	C1 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < C1 {
		goto dJ
	}
	C2 = C1 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = C2
	if C2 != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
dJ:
	ad3 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(ad3)+112))
	qc = m.T0[qb].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = qc
	if qc != 0 {
		goto kG
	}
	Vd = 0
	goto dH
bc:
	hq = 0
	vu = hq
	vv = a9
	vw = qa
	vx = hq
	vy = hq
	vz = hq
	vA = hq
	goto dD
ky:
	bx = m.Env.PyObject_GetIter(m, a9)
	a = m.M
	if bx != 0 {
		goto kF
	}
	qa = ho
	goto bc
kH:
	p8 = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = p8
	CX = *(*int32)(unsafe.Add(a, uint32(p8)))
	if 1073741823 < CX {
		goto kI
	}
	*(*int32)(unsafe.Add(a, uint32(p8))) = CX + 1
kI:
	p9 = *(*int32)(unsafe.Add(a, uint32(a9)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = p9
	CY = *(*int32)(unsafe.Add(a, uint32(p9)))
	if 1073741823 < CY {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(p9))) = CY + 1
	goto dF
dE:
	if hp < 3 {
		goto kJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 2
	adW = m.G1
	adX = m.G26
	adY = *(*int32)(unsafe.Add(a, uint32(adX)))
	adZ = m.Env.PyErr_Format(m, adY, adW+104471, b+128)
	a = m.M
	qa = ho
	goto bc
kx:
	CU = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if CU == 2 {
		goto kH
	}
	hp = CU
	goto dE
kJ:
	p7 = 0
	if !(p7 <= hp) {
		bM = 0
		vB = bM
		vC = a9
		vD = p7
		vE = bM
		vF = bM
		vG = bM
		vH = bM
		vI = bM
		vJ = bM
		vK = bM
		vL = bM
		vM = bM
		vN = bM
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hp
	CV = m.G1
	if hp == 1 {
		goto kK
	}
	CW = 21106
kL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = CV + CW
	ad0 = m.G26
	ad1 = *(*int32)(unsafe.Add(a, uint32(ad0)))
	ad2 = m.Env.PyErr_Format(m, ad1, CV+41674, b+144)
	a = m.M
	qa = p7
	goto bc
kK:
	CW = 104795
	goto kL
kG:
	C3 = m.T0[qb].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = C3
	if C3 == 0 {
		Vd = 1
		goto dH
	}
	C4 = 0
	ad4 = m.T0[qb].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	ad5 = Fn2298(m, ad4, 2)
	a = m.M
	if !(C4 <= ad5) {
		bN = 0
		vB = bx
		vC = bN
		vD = bN
		vE = bN
		vF = bN
		vG = bN
		vH = bN
		vI = bN
		vJ = bN
		vK = bN
		vL = bN
		vM = bN
		vN = C4
		goto dB
	}
	C5 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < C5 {
		goto z
	}
	C6 = C5 + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = C6
	if C6 != 0 {
		goto z
	}
	C7 = bx
	goto dG
kB:
	qd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = qd
	ad6 = m.G5
	if j == ad6 {
		C8 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = C8 + 14935
		ad7 = m.G4
		ad8 = *(*int32)(unsafe.Add(a, uint32(ad7)))
		ad9 = m.Env.PyErr_Format(m, ad8, C8+104551, b)
		a = m.M
		aea = m.G5
		aR = 0
		v = b
		y = aE
		z = aX
		A = i
		l = aR
		B = 377
		n = aR
		C = t
		o = qd
		D = d
		p = aR
		q = aR
		r = aR
		s = aR
		E = aR
		F = aR
		G = aR
		H = aR
		I = aR
		J = aR
		K = aR
		L = aR
		N = aR
		O = aR
		P = aR
		Q = aR
		R = aR
		S = aR
		T = aR
		U = aR
		V = aR
		W = aR
		X = ay
		Y = aL
		Z = aK
		aa = aw
		ab = aR
		ac = aF
		ad = al
		ae = x
		af = aea
		ag = g
		ah = e
		ai = f
		goto a
	}
	aeb = m.G1
	aec = *(*int32)(unsafe.Add(a, uint32(aeb)+uint32(_consts[44])))
	aS = Fn2293(m, j, 0, aec, b+268, b+264)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aS
	if aS == 0 {
		aT = 0
		v = b
		y = aE
		z = aX
		A = i
		l = aT
		B = 377
		n = aT
		C = t
		o = qd
		D = d
		p = aT
		q = aT
		r = aT
		s = aT
		E = aT
		F = aT
		G = aT
		H = aT
		I = aT
		J = aT
		K = aT
		L = aT
		N = aT
		O = aT
		P = aT
		Q = aT
		R = aT
		S = aT
		T = aT
		U = aT
		V = aT
		W = aT
		X = ay
		Y = aL
		Z = aK
		aa = aw
		ab = aT
		ac = aF
		ad = al
		ae = x
		af = j
		ag = g
		ah = e
		ai = f
		goto a
	}
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bj
	aed = m.G5
	aee = m.G11
	aef = m.G12
	qe = base.B2i32(l3 == aef)
	C9 = qe | (base.B2i32(l3 == aee) | base.B2i32(l3 == aed))
	Da = b + 196
	as = aX
	aj = bj
	au = bj
	u = bj
	am = bj
	ar = bj
	az = bj
	aA = bj
	at = bj
	aZ = bj
	a0 = bj
	ak = bj
	aI = bj
	aG = bj
	aH = bj
b:
	bO = 0
	aeg = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aeh = *(*int32)(unsafe.Add(a, uint32(b)+264))
	aei = Fn2290(m, aS, aeg, b+276, b+284, b+272, aeh)
	a = m.M
	switch aei + 1 {
	case 0:
		v = b
		y = aE
		z = as
		A = i
		l = bO
		B = 377
		n = aS
		C = t
		o = bO
		D = d
		p = bO
		q = bO
		r = bO
		s = bO
		E = aj
		F = bO
		G = bO
		H = bO
		I = bO
		J = au
		K = u
		L = am
		N = ar
		O = az
		P = aA
		Q = at
		R = aZ
		S = a0
		T = ak
		U = aG
		V = aH
		W = aI
		X = ay
		Y = aL
		Z = aK
		aa = aw
		ab = bO
		ac = aF
		ad = al
		ae = x
		af = j
		ag = g
		ah = e
		ai = f
		goto a
	case 1:
		goto kM
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if aI == 0 {
		goto bd
	}
	Db = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Db {
		goto bd
	}
	Dc = Db + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = Dc
	if Dc != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	de = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Dd = *(*int32)(unsafe.Add(a, uint32(de)+4))
	aej = m.G32
	if Dd == aej {
		goto kN
	}
	aek = m.G37
	if Dd != aek {
		goto kO
	}
	De = *(*int32)(unsafe.Add(a, uint32(de)+8))
	if De != 2 {
		hr = De
		goto dK
	}
	Df = *(*int32)(unsafe.Add(a, uint32(de)+12))
	qf = *(*int32)(unsafe.Add(a, uint32(Df)))
	Dg = *(*int32)(unsafe.Add(a, uint32(qf)))
	if 1073741823 < Dg {
		Dh = Df
		goto kP
	}
	*(*int32)(unsafe.Add(a, uint32(qf))) = Dg + 1
	ael = *(*int32)(unsafe.Add(a, uint32(de)+12))
	Dh = ael
kP:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = qf
	qg = *(*int32)(unsafe.Add(a, uint32(Dh)+4))
	Di = *(*int32)(unsafe.Add(a, uint32(qg)))
	if Di <= 1073741823 {
		Do = Di
		qk = qg
		goto dL
	}
	ql = qg
dM:
	qm = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Dp = *(*int32)(unsafe.Add(a, uint32(qm)))
	if 1073741823 < Dp {
		goto dN
	}
	Dq = Dp + -1
	*(*int32)(unsafe.Add(a, uint32(qm))) = Dq
	if Dq != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, qm)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	h = ql
be:
	k = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if aH == 0 {
		goto bf
	}
	DD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < DD {
		goto bf
	}
	DE = DD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = DE
	if DE != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bf:
	DF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = DF
	if aG == DF {
		goto bg
	}
	DG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < DG {
		goto bg
	}
	DH = DG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = DH
	if DH != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bg:
	aeA = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(aeA)+uint32(_consts[19])))
	aeB = m.G5
	if hu != aeB {
		goto kQ
	}
	aeC = m.G5
	if c == aeC {
		aI = c
		aG = h
		aH = k
		goto b
	}
bh:
	Hp = 378
	cJ = m.Env.PyObject_RichCompare(m, c, hu, int32(2))
	a = m.M
	if cJ == 0 {
		UI = Hp
		goto dO
	}
	agY = m.G12
	if cJ == agY {
		goto dP
	}
	agZ = m.G11
	if cJ == agZ {
		goto dP
	}
	ag0 = m.G5
	if cJ != ag0 {
		goto kR
	}
dP:
	ag1 = m.G12
	rg = base.B2i32(cJ == ag1)
kS:
	Hq = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < Hq {
		goto dQ
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = Hr
	if Hr != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
dQ:
	Hs = 0
	if rg < Hs {
		iR = Hp
		iS = ak
		iT = Hs
		goto p
	}
	Ht = rg
kT:
	if Ht != 0 {
		aI = c
		aG = h
		aH = k
		goto b
	}
	ag3 = m.G1
	ag4 = *(*int32)(unsafe.Add(a, uint32(ag3)+uint32(_consts[45])))
	Hu = Fn2163(m, ag4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Hu
	Hv = 384
	if Hu == 0 {
		UI = Hv
		goto dO
	}
	ag5 = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(ag5)+uint32(_consts[46])))
	ag6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Hx = *(*int32)(unsafe.Add(a, uint32(ag6)+72))
	if Hx == 0 {
		goto kU
	}
	ag7 = m.T0[Hx].(func(*base.Module, int32, int32) int32)(m, l1, Hw)
	a = m.M
	dz = ag7
kV:
	if dz != 0 {
		goto kW
	}
	uX = 385
	uY = 0
	uZ = aj
	u0 = at
dR:
	u1 = 0
	UA = u1
	UB = uX
	UC = uY
	UD = u1
	UE = u1
	UF = uZ
	UG = u0
kX:
	UH = 0
	u2 = as
	u3 = UA
	u4 = UB
	u5 = UH
	u6 = UC
	u7 = UD
	u8 = UE
	u9 = UH
	va = UF
	vb = az
	vc = aA
	vd = UG
	ve = ak
dS:
	vf = u2
	vg = u3
	vh = u4
	vi = u5
	vj = u6
	vk = u7
	vl = u8
	vm = u9
	vn = va
	vo = 0
	vp = vb
	vq = vc
	vr = vd
	vs = ve
dT:
	UJ = 0
	UK = vf
	UL = vg
	UM = vh
	UN = vi
	UO = vj
	UP = vk
	UQ = vl
	UR = vm
	US = vn
	UT = vo
	UU = UJ
	UV = UJ
	UW = vp
	UX = vq
	UY = vr
	UZ = vs
kY:
	U0 = 0
	v = b
	y = aE
	z = UK
	A = i
	l = UL
	B = UM
	n = aS
	C = t
	o = UN
	D = d
	p = UO
	q = UP
	r = UQ
	s = UR
	E = US
	F = UT
	G = UU
	H = UV
	I = U0
	J = au
	K = u
	L = am
	N = ar
	O = UW
	P = UX
	Q = UY
	R = aZ
	S = a0
	T = UZ
	U = h
	V = k
	W = c
	X = ay
	Y = aL
	Z = aK
	aa = aw
	ab = U0
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
dU:
	Vc = 0
	v = b
	y = aE
	z = as
	A = i
	l = U2
	B = U3
	n = aS
	C = t
	o = U4
	D = d
	p = U5
	q = U6
	r = U7
	s = U8
	E = aj
	F = U9
	G = Va
	H = Vb
	I = Vc
	J = au
	K = u
	L = am
	N = ar
	O = az
	P = aA
	Q = at
	R = aZ
	S = a0
	T = ak
	U = aG
	V = aH
	W = c
	X = ay
	Y = aL
	Z = aK
	aa = aw
	ab = Vc
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
A:
	vt = 0
	U2 = nA
	U3 = nB
	U4 = nC
	U5 = nD
	U6 = nE
	U7 = nF
	U8 = nG
	U9 = vt
	Va = vt
	Vb = vt
	goto dU
dV:
	iV = 0
	nA = iV
	nB = 377
	nC = U1
	nD = iV
	nE = iV
	nF = iV
	nG = iV
	goto A
B:
	iU = 0
	u2 = as
	u3 = iU
	u4 = nw
	u5 = iU
	u6 = nx
	u7 = iU
	u8 = iU
	u9 = iU
	va = ny
	vb = az
	vc = aA
	vd = nz
	ve = ak
	goto dS
dO:
	nw = UI
	nx = 0
	ny = aj
	nz = at
	goto B
p:
	cr = 0
	v = b
	y = aE
	z = as
	A = i
	l = cr
	B = iR
	n = aS
	C = t
	o = cr
	D = d
	p = cr
	q = cr
	r = cr
	s = cr
	E = aj
	F = cr
	G = cr
	H = cr
	I = cr
	J = au
	K = u
	L = am
	N = ar
	O = az
	P = aA
	Q = at
	R = aZ
	S = a0
	T = iS
	U = h
	V = k
	W = c
	X = ay
	Y = aL
	Z = aK
	aa = aw
	ab = iT
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
dW:
	Uz = 0
	UK = as
	UL = Up
	UM = Uq
	UN = Ur
	UO = Us
	UP = Ut
	UQ = Uu
	UR = Uv
	US = Uw
	UT = Uz
	UU = Uz
	UV = Ux
	UW = az
	UX = aA
	UY = Uy
	UZ = ak
	goto kY
dX:
	Uo = 0
	Up = Ug
	Uq = Uh
	Ur = Uo
	Us = Ui
	Ut = Uj
	Uu = Uk
	Uv = Uo
	Uw = Ul
	Ux = Um
	Uy = Un
	goto dW
g:
	nv = 0
	Ug = nv
	Uh = eW
	Ui = nv
	Uj = nv
	Uk = nv
	Ul = eX
	Um = eY
	Un = eZ
	goto dX
bi:
	nu = 0
	v = b
	y = aE
	z = as
	A = i
	l = uO
	B = uP
	n = aS
	C = t
	o = uQ
	D = d
	p = uR
	q = uS
	r = uT
	s = uU
	E = aj
	F = nu
	G = nu
	H = nu
	I = uV
	J = au
	K = u
	L = am
	N = ar
	O = az
	P = aA
	Q = at
	R = aZ
	S = a0
	T = uW
	U = h
	V = k
	W = c
	X = ay
	Y = aL
	Z = aK
	aa = aw
	ab = nu
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
c:
	gt = 0
	uO = gt
	uP = bf
	uQ = gt
	uR = gt
	uS = gt
	uT = gt
	uU = gt
	uV = bg
	uW = bh
	goto bi
dY:
	u2 = T4
	u3 = T5
	u4 = T6
	u5 = T7
	u6 = T8
	u7 = T9
	u8 = Ua
	u9 = 0
	va = Ub
	vb = Uc
	vc = Ud
	vd = Ue
	ve = Uf
	goto dS
l:
	uN = 0
	T4 = gj
	T5 = uN
	T6 = gk
	T7 = gl
	T8 = gm
	T9 = uN
	Ua = uN
	Ub = gn
	Uc = gp
	Ud = gq
	Ue = gr
	Uf = gs
	goto dY
bj:
	gj = uG
	gk = uH
	gl = uI
	gm = 0
	gn = uJ
	gp = uK
	gq = uL
	gr = uM
	gs = ak
	goto l
bk:
	iQ = 0
	vf = as
	vg = iQ
	vh = uA
	vi = uB
	vj = iQ
	vk = iQ
	vl = iQ
	vm = iQ
	vn = uC
	vo = uD
	vp = az
	vq = aA
	vr = uE
	vs = uF
	goto dT
dZ:
	cq = 0
	v = b
	y = aE
	z = as
	A = i
	l = cq
	B = TY
	n = aS
	C = t
	o = cq
	D = d
	p = cq
	q = cq
	r = cq
	s = cq
	E = aj
	F = cq
	G = cq
	H = cq
	I = TZ
	J = au
	K = u
	L = am
	N = ar
	O = az
	P = aA
	Q = at
	R = T3
	S = T2
	T = T1
	U = h
	V = k
	W = c
	X = ay
	Y = aL
	Z = aK
	aa = aw
	ab = cq
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
d0:
	cp = 0
	v = b
	y = aE
	z = as
	A = i
	l = cp
	B = TT
	n = aS
	C = t
	o = TU
	D = d
	p = cp
	q = cp
	r = cp
	s = cp
	E = aj
	F = cp
	G = cp
	H = cp
	I = cp
	J = au
	K = u
	L = am
	N = ar
	O = az
	P = aA
	Q = at
	R = TX
	S = TW
	T = TV
	U = h
	V = k
	W = c
	X = ay
	Y = aL
	Z = aK
	aa = aw
	ab = cp
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
bl:
	TS = 0
	v = b
	y = aE
	z = as
	A = i
	l = up
	B = uq
	n = aS
	C = t
	o = ur
	D = d
	p = us
	q = ut
	r = uu
	s = uv
	E = uw
	F = ux
	G = uy
	H = uz
	I = TS
	J = au
	K = u
	L = am
	N = ar
	O = az
	P = aA
	Q = cc
	R = aZ
	S = a0
	T = ak
	U = h
	V = k
	W = c
	X = ay
	Y = aL
	Z = aK
	aa = aw
	ab = TS
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
bm:
	uo = 0
	up = ug
	uq = uh
	ur = ui
	us = uj
	ut = uk
	uu = ul
	uv = um
	uw = un
	ux = uo
	uy = uo
	uz = uo
	goto bl
d1:
	TR = 0
	up = TI
	uq = TJ
	ur = TK
	us = TL
	ut = TM
	uu = TN
	uv = TO
	uw = TP
	ux = TR
	uy = TR
	uz = TQ
	goto bl
d2:
	gi = 0
	vf = as
	vg = gi
	vh = TH
	vi = gi
	vj = gi
	vk = gi
	vl = gi
	vm = gi
	vn = aM
	vo = sm
	vp = az
	vq = aA
	vr = w
	vs = ak
	goto dT
C:
	app = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = app
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gh
	apq = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(apq)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iP
	if iP != 0 {
		goto kZ
	}
	TB = d8
	TC = gg
	TD = gh
k0:
	TE = 0
	T4 = as
	T5 = TE
	T6 = sn
	T7 = TB
	T8 = TC
	T9 = TE
	Ua = TD
	Ub = aM
	Uc = az
	Ud = aA
	Ue = w
	Uf = ak
	goto dY
k1:
	iN = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	Tm = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < Tm {
		goto k2
	}
	*(*int32)(unsafe.Add(a, uint32(iO))) = Tm + 1
k2:
	Tn = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < Tn {
		goto k3
	}
	*(*int32)(unsafe.Add(a, uint32(iN))) = Tn + 1
k3:
	ub = 2
	uc = b + 180
	To = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < To {
		d8 = iN
		ns = ub
		gh = iO
		nt = uc
		goto C
	}
	Tp = To + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = Tp
	if Tp != 0 {
		d8 = iN
		ns = ub
		gh = iO
		nt = uc
		goto C
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
	d8 = iN
	ns = ub
	gh = iO
	nt = uc
	goto C
d3:
	uA = 433
	uB = ce
	uC = aM
	uD = sm
	uE = w
	uF = ak
	goto bk
d4:
	Th = m.G1
	apk = *(*int32)(unsafe.Add(a, uint32(Th)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = apk
	apl = *(*int32)(unsafe.Add(a, uint32(Th)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = apl
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nr
	apm = *(*int32)(unsafe.Add(a, uint32(nr)+8))
	Ti = *(*int32)(unsafe.Add(a, uint32(nr)+16))
	gg = Fn2286(m, b+192, 3, apm+79, Ti<<25>>31+int32(uint32(Ti)>>2)&7)
	a = m.M
	if gg == 0 {
		goto d3
	}
	ua = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Tj = *(*int32)(unsafe.Add(a, uint32(ua)))
	if 1073741823 < Tj {
		goto d5
	}
	Tk = Tj + -1
	*(*int32)(unsafe.Add(a, uint32(ua))) = Tk
	if Tk != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, ua)
	a = m.M
d5:
	Tl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Tl
	apn = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	apo = m.G22
	if apn == apo {
		goto k1
	}
	d8 = ce
	ns = -2147483647
	gh = Tl
	nt = b + 184
	goto C
d6:
	v = b
	y = aE
	z = a4
	A = i
	l = S5
	B = S6
	n = aS
	C = t
	o = S7
	D = d
	p = S8
	q = S9
	r = Ta
	s = Tb
	E = aM
	F = Tc
	G = Td
	H = Te
	I = Tf
	J = au
	K = u
	L = am
	N = ar
	O = Tg
	P = d3
	Q = w
	R = aZ
	S = a0
	T = ak
	U = h
	V = k
	W = c
	X = ay
	Y = aL
	Z = aK
	aa = aw
	ab = 0
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
q:
	Fn2148(m, iL)
	a = m.M
	iM = 0
	S5 = iH
	S6 = iI
	S7 = cW
	S8 = iJ
	S9 = Rg
	Ta = iK
	Tb = iM
	Tc = iM
	Td = iM
	Te = iM
	Tf = iM
	Tg = a2
	goto d6
d7:
	S4 = 0
	iH = S1
	iI = S2
	iJ = S3
	iK = S4
	iL = S4
	goto q
bn:
	S0 = 0
	S1 = S0
	S2 = t9
	S3 = S0
	goto d7
d8:
	SZ = 0
	iH = SZ
	iI = eS
	iJ = SZ
	iK = bZ
	iL = iw
	goto q
d9:
	SY = 0
	iH = SY
	iI = eS
	iJ = SW
	iK = SY
	iL = SX
	goto q
k4:
	SW = 0
	SX = nq
	goto d9
kM:
	DI = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < DI {
		goto ea
	}
	DJ = DI + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = DJ
	if DJ != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ea:
	aeH = m.G1
	DK = *(*int32)(unsafe.Add(a, uint32(aeH)+uint32(_consts[49])))
	aeI = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	DL = *(*int32)(unsafe.Add(a, uint32(aeI)+72))
	if DL == 0 {
		goto k5
	}
	aeJ = m.T0[DL].(func(*base.Module, int32, int32) int32)(m, l1, DK)
	a = m.M
	bP = aeJ
k6:
	DM = 0
	DN = 545
	if bP == DM {
		Ho = DN
		goto eb
	}
	aeL = m.G12
	if bP == aeL {
		goto ec
	}
	aeM = m.G11
	if bP == aeM {
		goto ec
	}
	aeN = m.G5
	if bP != aeN {
		goto k7
	}
ec:
	aeO = m.G12
	DQ = base.B2i32(bP == aeO)
k8:
	DR = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < DR {
		goto ed
	}
	DS = DR + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = DS
	if DS != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
ed:
	if DQ == 0 {
		goto D
	}
	aeP = m.G1
	aeQ = *(*int32)(unsafe.Add(a, uint32(aeP)+uint32(_consts[50])))
	hw = Fn2163(m, aeQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hw
	DT = 546
	if hw == 0 {
		Ho = DT
		goto eb
	}
	aeR = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	aeS = m.G22
	if aeR == aeS {
		goto k9
	}
	kv = -2147483646
	hy = 0
	kw = a8
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hy
	aeT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	kx = Fn2168(m, aeT, kw, kv)
	a = m.M
	Fn2148(m, hy)
	a = m.M
	qw = *(*int32)(unsafe.Add(a, uint32(b)+284))
	DY = *(*int32)(unsafe.Add(a, uint32(qw)))
	if 1073741823 < DY {
		goto ee
	}
	DZ = DY + -1
	*(*int32)(unsafe.Add(a, uint32(qw))) = DZ
	if DZ != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, qw)
	a = m.M
ee:
	D0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = D0
	if kx != 0 {
		goto la
	}
	fq = 0
	Hg = fq
	Hh = DT
	Hi = fq
	Hj = fq
	Hk = fq
	Hl = fq
	Hm = fq
	Hn = D0
lb:
	hR = 0
	fC = as
	fD = Hg
	fE = Hh
	fF = Hi
	fG = hR
	fH = Hj
	fI = Hk
	fJ = Hl
	fK = Hm
	fL = hR
	fM = hR
	fN = hR
	fO = hR
	fP = Hn
r:
	v = b
	y = aE
	z = fC
	A = i
	l = fD
	B = fE
	n = fF
	C = t
	o = fG
	D = d
	p = fH
	q = fI
	r = fJ
	s = fK
	E = aj
	F = fL
	G = fM
	H = fN
	I = fO
	J = au
	K = u
	L = am
	N = ar
	O = az
	P = aA
	Q = at
	R = aZ
	S = a0
	T = ak
	U = aG
	V = aH
	W = aI
	X = ay
	Y = aL
	Z = aK
	aa = aw
	ab = fP
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
lc:
	DA = 0
	aey = m.T0[qp].(func(*base.Module, int32) int32)(m, by)
	a = m.M
	aez = Fn2298(m, aey, 2)
	a = m.M
	if DA <= aez {
		goto ld
	}
	fp = 0
	U2 = hs
	U3 = 377
	U4 = fp
	U5 = by
	U6 = fp
	U7 = fp
	U8 = fp
	U9 = fp
	Va = fp
	Vb = DA
	goto dU
ef:
	ht = 0
	nA = ht
	nB = 377
	nC = Dz
	nD = ht
	nE = ht
	nF = ht
	nG = ht
	goto A
kO:
	by = m.Env.PyObject_GetIter(m, de)
	a = m.M
	if by != 0 {
		goto le
	}
	fo = 0
	nA = fo
	nB = 377
	nC = fo
	nD = fo
	nE = fo
	nF = fo
	nG = fo
	goto A
dL:
	*(*int32)(unsafe.Add(a, uint32(qk))) = Do + 1
	ql = qk
	goto dM
lf:
	qi = *(*int32)(unsafe.Add(a, uint32(de)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = qi
	Dm = *(*int32)(unsafe.Add(a, uint32(qi)))
	if 1073741823 < Dm {
		goto lg
	}
	*(*int32)(unsafe.Add(a, uint32(qi))) = Dm + 1
lg:
	qj = *(*int32)(unsafe.Add(a, uint32(de)+20))
	Dn = *(*int32)(unsafe.Add(a, uint32(qj)))
	if 1073741824 <= Dn {
		ql = qj
		goto dM
	}
	Do = Dn
	qk = qj
	goto dL
dK:
	if hr < 3 {
		goto lh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	aem = m.G1
	aen = m.G26
	aeo = *(*int32)(unsafe.Add(a, uint32(aen)))
	aep = m.Env.PyErr_Format(m, aeo, aem+104471, b+32)
	a = m.M
	fn = 0
	nA = fn
	nB = 377
	nC = fn
	nD = fn
	nE = fn
	nF = fn
	nG = fn
	goto A
kN:
	Dj = *(*int32)(unsafe.Add(a, uint32(de)+8))
	if Dj == 2 {
		goto lf
	}
	hr = Dj
	goto dK
lh:
	qh = 0
	if hr < qh {
		U1 = qh
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hr
	Dk = m.G1
	if hr == 1 {
		goto li
	}
	Dl = 21106
lj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Dk + Dl
	aeq = m.G26
	aer = *(*int32)(unsafe.Add(a, uint32(aeq)))
	aes = m.Env.PyErr_Format(m, aer, Dk+41674, b+48)
	a = m.M
	Dz = qh
	goto ef
li:
	Dl = 104795
	goto lj
le:
	qn = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Dr = *(*int32)(unsafe.Add(a, uint32(qn)))
	if 1073741823 < Dr {
		goto eg
	}
	Ds = Dr + -1
	*(*int32)(unsafe.Add(a, uint32(qn))) = Ds
	if Ds != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, qn)
	a = m.M
eg:
	qo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = qo
	aet = *(*int32)(unsafe.Add(a, uint32(by)+4))
	qp = *(*int32)(unsafe.Add(a, uint32(aet)+112))
	qq = m.T0[qp].(func(*base.Module, int32) int32)(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = qq
	if qq == qo {
		Dt = qo
		goto lk
	}
	hs = m.T0[qp].(func(*base.Module, int32) int32)(m, by)
	a = m.M
	if hs != 0 {
		goto lc
	}
	Dt = 1
lk:
	Du = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Du {
		goto eh
	}
	Dv = Du + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = Dv
	if Dv != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
eh:
	Dw = 0
	aeu = Fn2294(m)
	a = m.M
	if aeu != 0 {
		U1 = Dw
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Dt
	Dx = m.G1
	if qq != 0 {
		goto ll
	}
	Dy = 21106
lm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Dx + Dy
	aev = m.G26
	aew = *(*int32)(unsafe.Add(a, uint32(aev)))
	aex = m.Env.PyErr_Format(m, aew, Dx+41674, b+64)
	a = m.M
	Dz = Dw
	goto ef
ll:
	Dy = 104795
	goto lm
ld:
	DB = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < DB {
		h = hs
		goto be
	}
	DC = DB + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = DC
	if DC != 0 {
		h = hs
		goto be
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
	h = hs
	goto be
kQ:
	qr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aeD = m.G23
	if qr == aeD {
		goto bh
	}
	aeE = m.G24
	if qr != aeE {
		goto ln
	}
	if c == hu {
		aI = c
		aG = h
		aH = k
		goto b
	}
	goto bh
ln:
	aeF = m.G25
	if qr != aeF {
		goto bh
	}
	if c == hu {
		aI = c
		aG = h
		aH = k
		goto b
	}
	aeG = m.Env.PyUnicode_Equal(m, c, hu)
	a = m.M
	Ht = base.B2i32(aeG != 0)
	goto kT
k5:
	aeK = m.Env.PyObject_GetAttr(m, l1, DK)
	a = m.M
	bP = aeK
	goto k6
d:
	v = b
	y = aE
	z = dm
	A = i
	l = dn
	B = do
	n = dp
	C = t
	o = dq
	D = d
	p = dr
	q = ds
	r = dt
	s = du
	E = aj
	F = dv
	G = dw
	H = dx
	I = dy
	J = au
	K = u
	L = am
	N = ar
	O = az
	P = aA
	Q = at
	R = aZ
	S = a0
	T = ak
	U = aG
	V = aH
	W = aI
	X = ay
	Y = aL
	Z = aK
	aa = aw
	ab = 0
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
eb:
	b8 = 0
	dm = as
	dn = b8
	do = Ho
	dp = b8
	dq = b8
	dr = b8
	ds = b8
	dt = b8
	du = b8
	dv = b8
	dw = b8
	dx = DM
	dy = b8
	goto d
k7:
	DO = 0
	DP = m.Env.PyObject_IsTrue(m, bP)
	a = m.M
	if DO <= DP {
		DQ = DP
		goto k8
	}
	hv = 0
	Hg = hv
	Hh = DN
	Hi = bP
	Hj = hv
	Hk = hv
	Hl = hv
	Hm = hv
	Hn = DO
	goto lb
D:
	aeU = m.G5
	D3 = *(*int32)(unsafe.Add(a, uint32(aeU)))
	if 1073741823 < D3 {
		goto lo
	}
	aeV = m.G5
	*(*int32)(unsafe.Add(a, uint32(aeV))) = D3 + 1
lo:
	D4 = 0
	aeW = m.G1
	aeX = *(*int32)(unsafe.Add(a, uint32(aeW)+uint32(_consts[51])))
	D5 = m.Env.PySequence_Contains(m, j, aeX)
	a = m.M
	aeY = m.G5
	if D4 <= D5 {
		goto lp
	}
	cD = 0
	dm = as
	dn = cD
	do = 549
	dp = D4
	dq = cD
	dr = cD
	ds = cD
	dt = cD
	du = cD
	dv = cD
	dw = cD
	dx = cD
	dy = aeY
	goto d
k9:
	qs = *(*int32)(unsafe.Add(a, uint32(hw)+8))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+12))
	DU = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < DU {
		goto lq
	}
	*(*int32)(unsafe.Add(a, uint32(hx))) = DU + 1
lq:
	DV = *(*int32)(unsafe.Add(a, uint32(qs)))
	if 1073741823 < DV {
		goto lr
	}
	*(*int32)(unsafe.Add(a, uint32(qs))) = DV + 1
lr:
	qt = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = qs
	qu = 3
	qv = b + 192
	DW = *(*int32)(unsafe.Add(a, uint32(qt)))
	if 1073741823 < DW {
		kv = qu
		hy = hx
		kw = qv
		goto bo
	}
	DX = DW + -1
	*(*int32)(unsafe.Add(a, uint32(qt))) = DX
	if DX != 0 {
		kv = qu
		hy = hx
		kw = qv
		goto bo
	}
	m.Env.X_Py_Dealloc(m, qt)
	a = m.M
	kv = qu
	hy = hx
	kw = qv
	goto bo
la:
	D1 = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < D1 {
		goto D
	}
	D2 = D1 + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = D2
	if D2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
	goto D
lp:
	aeZ = m.G5
	if D5 == 1 {
		goto ls
	}
	D6 = 0
	cF = as
	cG = 0
	cH = D6
	cI = D6
	bA = aeZ
h:
	fy = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if fy != 0 {
		goto lt
	}
	ev = 0
	dm = cF
	dn = ev
	do = 580
	dp = ev
	dq = ev
	dr = ev
	ds = ev
	dt = ev
	du = ev
	dv = cG
	dw = cH
	dx = cI
	dy = bA
	goto d
ei:
	fC = G3
	fD = G6
	fE = G7
	fF = G8
	fG = G9
	fH = Ha
	fI = Hb
	fJ = Hc
	fK = Hd
	fL = He
	fM = Hf
	fN = rf
	fO = rf
	fP = qx
	goto r
E:
	re = 0
	G3 = k7
	G6 = k8
	G7 = k9
	G8 = la
	G9 = re
	Ha = lb
	Hb = lc
	Hc = ld
	Hd = le
	He = re
	Hf = re
	rf = lf
	goto ei
ej:
	fB = 0
	k7 = GY
	k8 = fB
	k9 = GZ
	la = fB
	lb = fB
	lc = fB
	ld = fB
	le = fB
	lf = G2
	goto E
ek:
	rd = 0
	dm = bn
	dn = GQ
	do = GR
	dp = GS
	dq = rd
	dr = GT
	ds = GU
	dt = GV
	du = GW
	dv = rd
	dw = rd
	dx = aV
	dy = GX
	goto d
el:
	hQ = 0
	GQ = hQ
	GR = GN
	GS = GO
	GT = hQ
	GU = hQ
	GV = hQ
	GW = hQ
	GX = GP
	goto ek
F:
	dm = bR
	dn = kX
	do = kY
	dp = kZ
	dq = k0
	dr = k1
	ds = k2
	dt = k3
	du = k4
	dv = k5
	dw = k6
	dx = hP
	dy = hP
	goto d
G:
	kX = kO
	kY = hF
	kZ = kP
	k0 = kQ
	k1 = kR
	k2 = kS
	k3 = kT
	k4 = kU
	k5 = kV
	k6 = 0
	hP = kW
	goto F
em:
	rc = *(*int32)(unsafe.Add(a, uint32(b)+272))
	GJ = *(*int32)(unsafe.Add(a, uint32(rc)))
	if 1073741823 < GJ {
		goto en
	}
	GK = GJ + -1
	*(*int32)(unsafe.Add(a, uint32(rc))) = GK
	if GK != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, rc)
	a = m.M
en:
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = kN
	agS = m.G5
	agT = Fn2294(m)
	a = m.M
	if agT == kN {
		goto lu
	}
	fz = 0
	kO = fz
	kP = kN
	kQ = fz
	kR = fz
	kS = fv
	kT = fz
	kU = fz
	kV = fz
	kW = agS
	goto G
eo:
	kM = 0
	G3 = bR
	G6 = GE
	G7 = F5
	G8 = kM
	G9 = kM
	Ha = GF
	Hb = GG
	Hc = kM
	Hd = kM
	He = ba
	Hf = bS
	rf = GH
	goto ei
ls:
	ae0 = m.G5
	D7 = *(*int32)(unsafe.Add(a, uint32(ae0)))
	if 1073741823 < D7 {
		goto lv
	}
	ae1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae1))) = D7 + 1
lv:
	qx = 0
	ae2 = m.G1
	ae3 = *(*int32)(unsafe.Add(a, uint32(ae2)+uint32(_consts[51])))
	D8 = m.Env.PySequence_Contains(m, x, ae3)
	a = m.M
	ae4 = m.G5
	if !(qx <= D8) {
		fr = 0
		k7 = as
		k8 = fr
		k9 = 551
		la = fr
		lb = fr
		lc = fr
		ld = fr
		le = fr
		lf = ae4
		goto E
	}
	if D8 != 0 {
		bR = as
		goto ep
	}
	D9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae5 = m.G37
	if D9 == ae5 {
		goto lw
	}
	ae6 = m.G32
	if D9 != ae6 {
		goto lx
	}
lw:
	Ea = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Ea {
		goto ly
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = Ea + 1
ly:
	Eb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = Eb
	bm = e
	qy = Eb
lz:
	kz = as
lA:
	if qy != 0 {
		goto lB
	}
	ae9 = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	afa = m.G37
	Ef = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if ae9 != afa {
		goto lC
	}
	if Ef <= hz {
		goto H
	}
	afb = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	qz = *(*int32)(unsafe.Add(a, uint32(afb+hz<<2)))
	Eg = *(*int32)(unsafe.Add(a, uint32(qz)))
	if Eg < 1073741824 {
		qB = qz
		Ei = Eg
		goto eq
	}
	kA = qz
er:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = kA
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = hz + 1
	bn = kA
lD:
	Fn2148(m, kz)
	a = m.M
	En = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = En
	aff = m.G1
	afg = *(*int32)(unsafe.Add(a, uint32(aff)+uint32(_consts[52])))
	qD = m.G5
	aV = Fn2288(m, bn, afg, qD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aV
	if aV != 0 {
		goto lE
	}
	eo = 0
	dm = bn
	dn = eo
	do = 555
	dp = bm
	dq = eo
	dr = eo
	ds = eo
	dt = eo
	du = eo
	dv = En
	dw = eo
	dx = qD
	dy = qD
	goto d
bp:
	agR = m.G5
	m.Env.X_Py_Dealloc(m, agR)
	a = m.M
	cF = q7
	cG = q8
	cH = q9
	cI = ra
	bA = rb
	goto h
ep:
	FE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af3 = m.G10
	af4 = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(af4)+uint32(_consts[51])))
	if FE == af3 {
		goto lF
	}
	af5 = m.G38
	if FE != af5 {
		goto lG
	}
lF:
	af6 = Fn2317(m, j, FF)
	a = m.M
	a6 = af6
lH:
	af8 = m.G5
	hF = 571
	if a6 == 0 {
		GY = bR
		GZ = hF
		G2 = af8
		goto ej
	}
	FG = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	af9 = m.G32
	if FG == af9 {
		goto lI
	}
	aga = m.G37
	if FG != aga {
		goto lJ
	}
	FH = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if FH != 2 {
		hG = FH
		goto es
	}
	FI = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	kF = *(*int32)(unsafe.Add(a, uint32(FI)))
	FJ = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < FJ {
		FK = FI
		goto lK
	}
	*(*int32)(unsafe.Add(a, uint32(kF))) = FJ + 1
	agb = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	FK = agb
lK:
	qN = *(*int32)(unsafe.Add(a, uint32(FK)+4))
	FL = *(*int32)(unsafe.Add(a, uint32(qN)))
	if FL <= 1073741823 {
		FR = FL
		qQ = qN
		FS = kF
		goto et
	}
	hI = qN
	hJ = kF
eu:
	FT = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < FT {
		ba = hI
		bS = hJ
		goto bq
	}
	FU = FT + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = FU
	if FU != 0 {
		ba = hI
		bS = hJ
		goto bq
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	ba = hI
	bS = hJ
bq:
	ags = m.G12
	if ba == ags {
		goto ev
	}
	agt = m.G11
	if ba == agt {
		goto ev
	}
	agu = m.G5
	if ba != agu {
		goto lL
	}
ev:
	agv = m.G12
	F4 = base.B2i32(ba == agv)
lM:
	if F4 == 0 {
		et = bS
		goto ew
	}
	agx = m.G1
	agy = *(*int32)(unsafe.Add(a, uint32(agx)+uint32(_consts[53])))
	agz = m.G5
	F5 = 574
	dj = Fn2163(m, agy)
	a = m.M
	if dj != 0 {
		goto lN
	}
	qU = 0
	GE = qU
	GF = qU
	GG = qU
	GH = agz
	goto eo
lx:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = -1
	ae7 = m.G5
	Ec = 554
	ky = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if ky == 0 {
		GY = as
		GZ = Ec
		G2 = ae7
		goto ej
	}
	ae8 = *(*int32)(unsafe.Add(a, uint32(ky)+4))
	Ed = *(*int32)(unsafe.Add(a, uint32(ae8)+112))
	Ee = m.G5
	if Ed != 0 {
		bm = ky
		qy = Ed
		goto lz
	}
	df = 0
	fC = as
	fD = df
	fE = Ec
	fF = ky
	fG = df
	fH = df
	fI = df
	fJ = df
	fK = df
	fL = df
	fM = df
	fN = Ee
	fO = Ee
	fP = qx
	goto r
lO:
	Eq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Eq {
		goto ex
	}
	Er = Eq + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Er
	if Er != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ex:
	if C9 != 0 {
		Eu = qe
		goto ey
	}
	Es = 0
	Et = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	afl = m.G5
	if Es <= Et {
		Eu = Et
		goto ey
	}
	GN = 562
	GO = Es
	GP = afl
	goto el
H:
	El = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < El {
		goto ez
	}
	Em = El + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Em
	if Em != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
ez:
	bR = kz
	goto ep
lB:
	qC = m.T0[qy].(func(*base.Module, int32) int32)(m, bm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = qC
	if qC != 0 {
		bn = qC
		goto lD
	}
	Ej = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ej == 0 {
		goto H
	}
	afc = m.G27
	afd = *(*int32)(unsafe.Add(a, uint32(afc)))
	Ek = m.G5
	afe = Fn2193(m, Ej, afd)
	a = m.M
	if afe != 0 {
		goto lP
	}
	cE = 0
	v = b
	y = aE
	z = kz
	A = i
	l = cE
	B = 554
	n = bm
	C = t
	o = cE
	D = d
	p = cE
	q = cE
	r = cE
	s = cE
	E = aj
	F = cE
	G = cE
	H = Ek
	I = Ek
	J = au
	K = u
	L = am
	N = ar
	O = az
	P = aA
	Q = at
	R = aZ
	S = a0
	T = ak
	U = aG
	V = aH
	W = aI
	X = ay
	Y = aL
	Z = aK
	aa = aw
	ab = cE
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
eq:
	*(*int32)(unsafe.Add(a, uint32(qB))) = Ei + 1
	kA = qB
	goto er
lC:
	if Ef <= hz {
		goto H
	}
	qA = *(*int32)(unsafe.Add(a, uint32(bm+16+hz<<2)))
	Eh = *(*int32)(unsafe.Add(a, uint32(qA)))
	if 1073741823 < Eh {
		kA = qA
		goto er
	}
	qB = qA
	Ei = Eh
	goto eq
lP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
lE:
	afh = m.G5
	Eo = *(*int32)(unsafe.Add(a, uint32(afh)))
	if 1073741823 < Eo {
		goto eA
	}
	afi = m.G5
	Ep = Eo + -1
	*(*int32)(unsafe.Add(a, uint32(afi))) = Ep
	if Ep != 0 {
		goto eA
	}
	afj = m.G5
	m.Env.X_Py_Dealloc(m, afj)
	a = m.M
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	afk = m.G5
	if aV == afk {
		kz = bn
		goto lA
	}
	goto lO
ey:
	if Eu == 0 {
		goto eB
	}
	afm = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(afm)+uint32(_consts[54])))
	afn = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	Ew = *(*int32)(unsafe.Add(a, uint32(afn)+72))
	if Ew == 0 {
		goto lQ
	}
	afo = m.T0[Ew].(func(*base.Module, int32, int32) int32)(m, aV, Ev)
	a = m.M
	bQ = afo
lR:
	afq = m.G5
	Ex = 562
	if bQ != 0 {
		goto lS
	}
	GN = Ex
	GO = 0
	GP = afq
	goto el
eC:
	FD = 0
	fC = bn
	fD = Fu
	fE = Fv
	fF = Fw
	fG = Fx
	fH = Fy
	fI = Fz
	fJ = FA
	fK = FB
	fL = FD
	fM = FD
	fN = aV
	fO = FC
	fP = ED
	goto r
eD:
	Ft = 0
	Fu = Fm
	Fv = Fn
	Fw = Ft
	Fx = Ft
	Fy = Fo
	Fz = Fp
	FA = Fq
	FB = Fr
	FC = Fs
	goto eC
eE:
	Fl = 0
	Fm = Fg
	Fn = Fh
	Fo = Fi
	Fp = Fj
	Fq = Fl
	Fr = Fl
	Fs = Fk
	goto eD
eB:
	Fc = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < Fc {
		goto lT
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = Fc + 1
lT:
	af1 = m.G5
	Fd = *(*int32)(unsafe.Add(a, uint32(af1)))
	if Fd <= 1073741823 {
		goto lU
	}
	Fe = 0
	cF = bn
	cG = Fe
	cH = Fe
	cI = aV
	bA = aV
	goto h
lQ:
	afp = m.Env.PyObject_GetAttr(m, aV, Ev)
	a = m.M
	bQ = afp
	goto lR
lS:
	afr = m.G12
	if bQ == afr {
		goto eF
	}
	afs = m.G11
	if bQ == afs {
		goto eF
	}
	aft = m.G5
	if bQ != aft {
		goto lV
	}
eF:
	afu = m.G12
	EA = base.B2i32(bQ == afu)
lW:
	EB = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < EB {
		goto eG
	}
	EC = EB + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = EC
	if EC != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
eG:
	if EA == 0 {
		goto eB
	}
	ED = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ED
	afw = m.G1
	afx = *(*int32)(unsafe.Add(a, uint32(afw)+uint32(_consts[55])))
	afy = m.G5
	EE = 564
	bz = Fn2163(m, afx)
	a = m.M
	if bz != 0 {
		goto lX
	}
	qE = 0
	Fg = qE
	Fh = EE
	Fi = qE
	Fj = qE
	Fk = afy
	goto eE
lV:
	Ey = 0
	Ez = m.Env.PyObject_IsTrue(m, bQ)
	a = m.M
	afv = m.G5
	if Ey <= Ez {
		EA = Ez
		goto lW
	}
	dg = 0
	fC = bn
	fD = dg
	fE = Ex
	fF = bQ
	fG = dg
	fH = dg
	fI = dg
	fJ = dg
	fK = dg
	fL = dg
	fM = dg
	fN = aV
	fO = afv
	fP = Ey
	goto r
lX:
	afz = m.G1
	afA = *(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[53])))
	afB = m.G5
	dh = Fn2163(m, afA)
	a = m.M
	if dh == 0 {
		EF = 0
		Fg = EF
		Fh = 565
		Fi = EF
		Fj = bz
		Fk = afB
		goto eE
	}
	afC = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(afC)+uint32(_consts[56])))
	afD = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	EH = *(*int32)(unsafe.Add(a, uint32(afD)+72))
	if EH == 0 {
		goto lY
	}
	afE = m.T0[EH].(func(*base.Module, int32, int32) int32)(m, dh, EG)
	a = m.M
	b7 = afE
lZ:
	afG = m.G5
	if b7 != 0 {
		goto l0
	}
	qF = 0
	Fm = qF
	Fn = 565
	Fo = qF
	Fp = bz
	Fq = qF
	Fr = dh
	Fs = afG
	goto eD
lY:
	afF = m.Env.PyObject_GetAttr(m, dh, EG)
	a = m.M
	b7 = afF
	goto lZ
l0:
	EI = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < EI {
		goto eH
	}
	EJ = EI + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = EJ
	if EJ != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
eH:
	afH = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(afH)+uint32(_consts[57])))
	afI = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	EL = *(*int32)(unsafe.Add(a, uint32(afI)+72))
	if EL == 0 {
		goto l1
	}
	afJ = m.T0[EL].(func(*base.Module, int32, int32) int32)(m, aV, EK)
	a = m.M
	fs = afJ
l2:
	afL = m.G5
	if fs != 0 {
		goto l3
	}
	hA = 0
	Fu = hA
	Fv = 565
	Fw = hA
	Fx = b7
	Fy = hA
	Fz = bz
	FA = hA
	FB = hA
	FC = afL
	goto eC
l1:
	afK = m.Env.PyObject_GetAttr(m, aV, EK)
	a = m.M
	fs = afK
	goto l2
l3:
	afM = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	afN = m.G22
	if afM == afN {
		goto l4
	}
	hB = b7
	qI = 0
	EQ = -2147483646
	ER = a8
l5:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = qI
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fs
	afO = Fn2168(m, hB, ER, EQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = afO
	Fn2148(m, qI)
	a = m.M
	ES = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ES {
		goto eI
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = ET
	if ET != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
eI:
	EU = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < EU {
		goto eJ
	}
	EV = EU + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = EV
	if EV != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
eJ:
	afP = *(*int32)(unsafe.Add(a, uint32(b)+272))
	afQ = m.G5
	EW = 0
	if afP != 0 {
		goto l6
	}
	ep = 0
	dm = bn
	dn = EW
	do = 565
	dp = ep
	dq = ep
	dr = ep
	ds = bz
	dt = ep
	du = ep
	dv = ep
	dw = ep
	dx = aV
	dy = afQ
	goto d
l4:
	qG = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	qH = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	EM = *(*int32)(unsafe.Add(a, uint32(qH)))
	if 1073741823 < EM {
		goto l7
	}
	*(*int32)(unsafe.Add(a, uint32(qH))) = EM + 1
l7:
	EN = *(*int32)(unsafe.Add(a, uint32(qG)))
	if 1073741823 < EN {
		goto l8
	}
	*(*int32)(unsafe.Add(a, uint32(qG))) = EN + 1
l8:
	EO = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < EO {
		goto eK
	}
	EP = EO + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = EP
	if EP != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
eK:
	hB = qG
	qI = qH
	EQ = 3
	ER = b + 192
	goto l5
l6:
	afR = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	afS = m.G22
	if afR == afS {
		goto l9
	}
	di = bz
	kB = -2147483648
	kC = a8
br:
	afT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = afT
	afU = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = afU
	afV = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = afV
	afW = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(afW)+uint32(_consts[58])))
	if eq != 0 {
		goto ma
	}
	E8 = di
mb:
	afY = m.G5
	kE = 0
	GQ = EW
	GR = EE
	GS = kE
	GT = kE
	GU = E8
	GV = kE
	GW = kE
	GX = afY
	goto ek
l9:
	qJ = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = qJ
	hC = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	EX = *(*int32)(unsafe.Add(a, uint32(qJ)))
	if 1073741823 < EX {
		goto mc
	}
	*(*int32)(unsafe.Add(a, uint32(qJ))) = EX + 1
mc:
	EY = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < EY {
		goto md
	}
	*(*int32)(unsafe.Add(a, uint32(hC))) = EY + 1
md:
	qK = 1
	qL = b + 192
	EZ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < EZ {
		di = hC
		kB = qK
		kC = qL
		goto br
	}
	E0 = EZ + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = E0
	if E0 != 0 {
		di = hC
		kB = qK
		kC = qL
		goto br
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	di = hC
	kB = qK
	kC = qL
	goto br
me:
	afZ = m.G5
	E9 = *(*int32)(unsafe.Add(a, uint32(afZ)))
	if E9 <= 1073741823 {
		goto mf
	}
	Fa = 0
	cF = bn
	cG = Fa
	cH = Fa
	cI = aV
	bA = kD
	goto h
ma:
	E1 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < E1 {
		goto mg
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = E1 + 1
mg:
	kD = m.Env.PyObject_Vectorcall(m, di, kC, kB, eq)
	a = m.M
	afX = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn2148(m, afX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	qM = *(*int32)(unsafe.Add(a, uint32(b)+272))
	E2 = *(*int32)(unsafe.Add(a, uint32(qM)))
	if 1073741823 < E2 {
		goto eL
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(qM))) = E3
	if E3 != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, qM)
	a = m.M
eL:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	E4 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < E4 {
		goto eM
	}
	E5 = E4 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = E5
	if E5 != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
eM:
	E6 = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < E6 {
		goto eN
	}
	E7 = E6 + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = E7
	if E7 != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
eN:
	if kD != 0 {
		goto me
	}
	E8 = 0
	goto mb
mf:
	af0 = m.G5
	Fb = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(af0))) = Fb
	hD = 0
	if Fb == hD {
		q7 = bn
		q8 = hD
		q9 = hD
		ra = aV
		rb = kD
		goto bp
	}
	cF = bn
	cG = hD
	cH = hD
	cI = aV
	bA = kD
	goto h
lU:
	af2 = m.G5
	Ff = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(af2))) = Ff
	hE = 0
	if Ff == hE {
		q7 = bn
		q8 = hE
		q9 = hE
		ra = aV
		rb = aV
		goto bp
	}
	cF = bn
	cG = hE
	cH = hE
	cI = aV
	bA = aV
	goto h
lG:
	af7 = m.Env.PyObject_GetItem(m, j, FF)
	a = m.M
	a6 = af7
	goto lH
lJ:
	FV = m.Env.PyObject_GetIter(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = FV
	agm = m.G5
	if FV != 0 {
		goto mh
	}
	hK = 0
	k7 = bR
	k8 = hK
	k9 = hF
	la = a6
	lb = hK
	lc = hK
	ld = hK
	le = hK
	lf = agm
	goto E
et:
	*(*int32)(unsafe.Add(a, uint32(qQ))) = FR + 1
	hI = qQ
	hJ = FS
	goto eu
mi:
	kG = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	FP = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < FP {
		goto mj
	}
	*(*int32)(unsafe.Add(a, uint32(kG))) = FP + 1
mj:
	qP = *(*int32)(unsafe.Add(a, uint32(a6)+20))
	FQ = *(*int32)(unsafe.Add(a, uint32(qP)))
	if 1073741824 <= FQ {
		hI = qP
		hJ = kG
		goto eu
	}
	FR = FQ
	qQ = qP
	FS = kG
	goto et
es:
	if hG < 3 {
		goto mk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 2
	agc = m.G1
	agd = m.G26
	age = *(*int32)(unsafe.Add(a, uint32(agd)))
	agf = m.Env.PyErr_Format(m, age, agc+104471, b+80)
	a = m.M
	agg = m.G5
	hH = 0
	k7 = bR
	k8 = hH
	k9 = hF
	la = a6
	lb = hH
	lc = hH
	ld = hH
	le = hH
	lf = agg
	goto E
lI:
	FM = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if FM == 2 {
		goto mi
	}
	hG = FM
	goto es
mk:
	qO = 0
	agh = m.G5
	if !(qO <= hG) {
		ft = 0
		kO = ft
		kP = a6
		kQ = ft
		kR = ft
		kS = ft
		kT = ft
		kU = ft
		kV = qO
		kW = agh
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hG
	FN = m.G1
	if hG == 1 {
		goto ml
	}
	FO = 21106
mm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = FN + FO
	agi = m.G26
	agj = *(*int32)(unsafe.Add(a, uint32(agi)))
	agk = m.Env.PyErr_Format(m, agj, FN+41674, b+96)
	a = m.M
	agl = m.G5
	fu = 0
	kO = fu
	kP = a6
	kQ = fu
	kR = fu
	kS = fu
	kT = fu
	kU = fu
	kV = qO
	kW = agl
	goto G
ml:
	FO = 104795
	goto mm
mh:
	FW = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < FW {
		goto eO
	}
	FX = FW + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = FX
	if FX != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
eO:
	FY = *(*int32)(unsafe.Add(a, uint32(b)+272))
	agn = *(*int32)(unsafe.Add(a, uint32(FY)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(agn)+112))
	fv = m.T0[qR].(func(*base.Module, int32) int32)(m, FY)
	a = m.M
	if fv == 0 {
		GI = 0
		goto em
	}
	ago = *(*int32)(unsafe.Add(a, uint32(b)+272))
	qS = m.T0[qR].(func(*base.Module, int32) int32)(m, ago)
	a = m.M
	if qS == 0 {
		GI = 1
		goto em
	}
	agp = *(*int32)(unsafe.Add(a, uint32(b)+272))
	agq = m.T0[qR].(func(*base.Module, int32) int32)(m, agp)
	a = m.M
	agr = Fn2298(m, agq, 2)
	a = m.M
	FZ = m.G5
	if !(0 <= agr) {
		er = 0
		dm = bR
		dn = er
		do = hF
		dp = er
		dq = qS
		dr = er
		ds = fv
		dt = er
		du = er
		dv = er
		dw = er
		dx = FZ
		dy = FZ
		goto d
	}
	qT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	F0 = *(*int32)(unsafe.Add(a, uint32(qT)))
	if 1073741823 < F0 {
		goto eP
	}
	F1 = F0 + -1
	*(*int32)(unsafe.Add(a, uint32(qT))) = F1
	if F1 != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, qT)
	a = m.M
eP:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	ba = qS
	bS = fv
	goto bq
lL:
	F2 = 0
	F3 = m.Env.PyObject_IsTrue(m, ba)
	a = m.M
	agw = m.G5
	if F2 <= F3 {
		F4 = F3
		goto lM
	}
	fw = 0
	kX = fw
	kY = 572
	kZ = F2
	k0 = fw
	k1 = fw
	k2 = fw
	k3 = fw
	k4 = fw
	k5 = ba
	k6 = bS
	hP = agw
	goto F
ew:
	q2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = q2
	agI = m.G1
	agJ = *(*int32)(unsafe.Add(a, uint32(agI)+uint32(_consts[55])))
	agK = m.G5
	Gm = 575
	dk = Fn2163(m, agJ)
	a = m.M
	if dk != 0 {
		goto mn
	}
	fx = 0
	kX = q2
	kY = Gm
	kZ = fx
	k0 = fx
	k1 = fx
	k2 = fx
	k3 = fx
	k4 = fx
	k5 = ba
	k6 = et
	hP = agK
	goto F
lN:
	agA = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(agA)+uint32(_consts[56])))
	agB = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	F7 = *(*int32)(unsafe.Add(a, uint32(agB)+72))
	if F7 == 0 {
		goto mo
	}
	agC = m.T0[F7].(func(*base.Module, int32, int32) int32)(m, dj, F6)
	a = m.M
	qV = agC
mp:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = qV
	agE = m.G5
	if qV != 0 {
		goto mq
	}
	F8 = 0
	GE = F8
	GF = F8
	GG = dj
	GH = agE
	goto eo
mo:
	agD = m.Env.PyObject_GetAttr(m, dj, F6)
	a = m.M
	qV = agD
	goto mp
mq:
	F9 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < F9 {
		goto eQ
	}
	Ga = F9 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = Ga
	if Ga != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
eQ:
	qW = *(*int32)(unsafe.Add(a, uint32(b)+272))
	agF = *(*int32)(unsafe.Add(a, uint32(qW)+4))
	agG = m.G22
	if agF == agG {
		goto mr
	}
	hM = 0
	kH = -2147483646
	kI = a8
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hM
	agH = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Gf = Fn2168(m, agH, kI, kH)
	a = m.M
	Fn2148(m, hM)
	a = m.M
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Gg = *(*int32)(unsafe.Add(a, uint32(q1)))
	if 1073741823 < Gg {
		goto eR
	}
	Gh = Gg + -1
	*(*int32)(unsafe.Add(a, uint32(q1))) = Gh
	if Gh != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, q1)
	a = m.M
eR:
	Gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Gi
	Gj = m.G5
	if Gf != 0 {
		goto ms
	}
	es = 0
	fC = bR
	fD = es
	fE = F5
	fF = es
	fG = es
	fH = es
	fI = es
	fJ = es
	fK = es
	fL = ba
	fM = bS
	fN = Gj
	fO = Gj
	fP = Gi
	goto r
mr:
	qX = *(*int32)(unsafe.Add(a, uint32(qW)+8))
	hL = *(*int32)(unsafe.Add(a, uint32(qW)+12))
	Gb = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < Gb {
		goto mt
	}
	*(*int32)(unsafe.Add(a, uint32(hL))) = Gb + 1
mt:
	Gc = *(*int32)(unsafe.Add(a, uint32(qX)))
	if 1073741823 < Gc {
		goto mu
	}
	*(*int32)(unsafe.Add(a, uint32(qX))) = Gc + 1
mu:
	qY = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = qX
	qZ = 3
	q0 = b + 192
	Gd = *(*int32)(unsafe.Add(a, uint32(qY)))
	if 1073741823 < Gd {
		hM = hL
		kH = qZ
		kI = q0
		goto bs
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(qY))) = Ge
	if Ge != 0 {
		hM = hL
		kH = qZ
		kI = q0
		goto bs
	}
	m.Env.X_Py_Dealloc(m, qY)
	a = m.M
	hM = hL
	kH = qZ
	kI = q0
	goto bs
ms:
	Gk = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < Gk {
		goto eS
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = Gl
	if Gl != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
eS:
	et = Gf
	goto ew
mn:
	agL = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	agM = m.G22
	if agL == agM {
		goto mv
	}
	dl = dk
	kJ = -2147483648
	kK = a8
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = et
	agN = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = agN
	agO = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(agO)+uint32(_consts[58])))
	if eu != 0 {
		goto mw
	}
	Gw = dl
mx:
	agQ = m.G5
	hO = 0
	kX = q2
	kY = Gm
	kZ = hO
	k0 = Gw
	k1 = hO
	k2 = hO
	k3 = hO
	k4 = hO
	k5 = ba
	k6 = et
	hP = agQ
	goto F
mv:
	q3 = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = q3
	hN = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	Gn = *(*int32)(unsafe.Add(a, uint32(q3)))
	if 1073741823 < Gn {
		goto my
	}
	*(*int32)(unsafe.Add(a, uint32(q3))) = Gn + 1
my:
	Go = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < Go {
		goto mz
	}
	*(*int32)(unsafe.Add(a, uint32(hN))) = Go + 1
mz:
	q4 = 1
	q5 = b + 192
	Gp = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < Gp {
		dl = hN
		kJ = q4
		kK = q5
		goto bt
	}
	Gq = Gp + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = Gq
	if Gq != 0 {
		dl = hN
		kJ = q4
		kK = q5
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
	dl = hN
	kJ = q4
	kK = q5
	goto bt
mA:
	Gx = m.G5
	Gy = *(*int32)(unsafe.Add(a, uint32(Gx)))
	if 1073741823 < Gy {
		cF = bR
		cG = ba
		cH = et
		cI = Gx
		bA = kL
		goto h
	}
	q6 = m.G5
	Gz = Gy + -1
	*(*int32)(unsafe.Add(a, uint32(q6))) = Gz
	if Gz != 0 {
		cF = bR
		cG = ba
		cH = et
		cI = q6
		bA = kL
		goto h
	}
	q7 = bR
	q8 = ba
	q9 = et
	ra = q6
	rb = kL
	goto bp
mw:
	Gr = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < Gr {
		goto mB
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = Gr + 1
mB:
	kL = m.Env.PyObject_Vectorcall(m, dl, kK, kJ, eu)
	a = m.M
	agP = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn2148(m, agP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	Gs = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < Gs {
		goto eT
	}
	Gt = Gs + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = Gt
	if Gt != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
eT:
	Gu = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Gu {
		goto eU
	}
	Gv = Gu + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = Gv
	if Gv != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
eU:
	if kL != 0 {
		goto mA
	}
	Gw = 0
	goto mx
lt:
	GA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < GA {
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = GA + 1
mC:
	*(*int32)(unsafe.Add(a, uint32(fy)+16)) = aw
	GB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < GB {
		goto mD
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = GB + 1
mD:
	*(*int32)(unsafe.Add(a, uint32(fy)+20)) = bA
	GC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < GC {
		goto mE
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = GC + 1
mE:
	*(*int32)(unsafe.Add(a, uint32(fy)+24)) = ay
	GD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < GD {
		goto mF
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = GD + 1
mF:
	*(*int32)(unsafe.Add(a, uint32(fy)+28)) = al
	YI = b
	i0 = aE
	i1 = cF
	YJ = fy
	n4 = i
	i2 = t
	i3 = d
	i4 = aj
	i5 = cG
	i6 = cH
	i7 = cI
	i8 = bA
	i9 = au
	ja = u
	jb = am
	jc = ar
	jd = az
	je = aA
	jf = at
	jg = aZ
	jh = a0
	ji = ak
	jj = aG
	jk = aH
	jl = aI
	jm = ay
	jn = aL
	jo = aK
	jp = aw
	jq = 0
	jr = aF
	js = al
	jt = x
	ju = j
	jv = g
	jw = e
	jx = f
	goto hv
lu:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = GI
	GL = m.G1
	if fv != 0 {
		goto mG
	}
	GM = 21106
mH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = GL + GM
	agU = m.G26
	agV = *(*int32)(unsafe.Add(a, uint32(agU)))
	agW = m.Env.PyErr_Format(m, agV, GL+41674, b+112)
	a = m.M
	agX = m.G5
	fA = 0
	kO = fA
	kP = kN
	kQ = fA
	kR = fA
	kS = fv
	kT = fA
	kU = fA
	kV = fA
	kW = agX
	goto G
mG:
	GM = 104795
	goto mH
kR:
	ag2 = m.Env.PyObject_IsTrue(m, cJ)
	a = m.M
	rg = ag2
	goto kS
kU:
	ag8 = m.Env.PyObject_GetAttr(m, l1, Hw)
	a = m.M
	dz = ag8
	goto kV
kW:
	ag9 = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(ag9)+uint32(_consts[59])))
	aha = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Hz = *(*int32)(unsafe.Add(a, uint32(aha)+72))
	if Hz == 0 {
		goto mI
	}
	ahb = m.T0[Hz].(func(*base.Module, int32, int32) int32)(m, l0, Hy)
	a = m.M
	ew = ahb
mJ:
	if ew != 0 {
		goto mK
	}
	uX = 388
	uY = dz
	uZ = aj
	u0 = at
	goto dR
mI:
	ahc = m.Env.PyObject_GetAttr(m, l0, Hy)
	a = m.M
	ew = ahc
	goto mJ
mK:
	rh = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ahd = *(*int32)(unsafe.Add(a, uint32(rh)+4))
	ahe = m.G22
	if ahd == ahe {
		goto mL
	}
	fQ = 0
	lg = gF
	lh = -2147483648
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ew
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fQ
	ahf = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ahf)+uint32(_consts[60])))
	if ex != 0 {
		goto mM
	}
	HN = dz
	HO = fQ
	HP = ew
mN:
	UA = HO
	UB = Hv
	UC = HN
	UD = 0
	UE = HP
	UF = aj
	UG = at
	goto kX
mL:
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(rh)+12))
	HA = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < HA {
		goto mO
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = HA + 1
mO:
	HB = *(*int32)(unsafe.Add(a, uint32(ri)))
	if 1073741823 < HB {
		goto mP
	}
	*(*int32)(unsafe.Add(a, uint32(ri))) = HB + 1
mP:
	rj = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ri
	rk = 1
	rl = b + 192
	HC = *(*int32)(unsafe.Add(a, uint32(rj)))
	if 1073741823 < HC {
		fQ = hS
		lg = rl
		lh = rk
		goto bu
	}
	HD = HC + -1
	*(*int32)(unsafe.Add(a, uint32(rj))) = HD
	if HD != 0 {
		fQ = hS
		lg = rl
		lh = rk
		goto bu
	}
	m.Env.X_Py_Dealloc(m, rj)
	a = m.M
	fQ = hS
	lg = rl
	lh = rk
	goto bu
mQ:
	HQ = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < HQ {
		goto eV
	}
	HR = HQ + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = HR
	if HR != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
eV:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dA
	lk = 391
	ahi = m.G1
	ahj = *(*int32)(unsafe.Add(a, uint32(ahi)+uint32(_consts[13])))
	dB = Fn2163(m, ahj)
	a = m.M
	if dB == dA {
		eW = lk
		eX = aj
		eY = dA
		eZ = at
		goto g
	}
	ahk = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(ahk)+uint32(_consts[41])))
	ahl = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	HT = *(*int32)(unsafe.Add(a, uint32(ahl)+72))
	if HT == 0 {
		goto mR
	}
	ahm = m.T0[HT].(func(*base.Module, int32, int32) int32)(m, dB, HS)
	a = m.M
	cK = ahm
mS:
	if cK != 0 {
		goto mT
	}
	hT = 0
	Up = hT
	Uq = lk
	Ur = dB
	Us = hT
	Ut = hT
	Uu = hT
	Uv = hT
	Uw = aj
	Ux = dA
	Uy = at
	goto dW
mM:
	HE = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < HE {
		goto mU
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = HE + 1
mU:
	ahg = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ahh = m.Env.PyObject_Vectorcall(m, ahg, lg, lh, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ahh
	Fn2148(m, fQ)
	a = m.M
	HF = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < HF {
		goto eW
	}
	HG = HF + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = HG
	if HG != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
eW:
	HH = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < HH {
		goto eX
	}
	HI = HH + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = HI
	if HI != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
eX:
	HJ = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < HJ {
		goto eY
	}
	HK = HJ + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = HK
	if HK != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
eY:
	rm = *(*int32)(unsafe.Add(a, uint32(b)+284))
	HL = *(*int32)(unsafe.Add(a, uint32(rm)))
	if 1073741823 < HL {
		goto eZ
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(rm))) = HM
	if HM != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, rm)
	a = m.M
eZ:
	li = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = li
	lj = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if lj != 0 {
		goto mQ
	}
	HN = li
	HO = li
	HP = li
	goto mN
mR:
	ahn = m.Env.PyObject_GetAttr(m, dB, HS)
	a = m.M
	cK = ahn
	goto mS
mT:
	HU = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < HU {
		goto e0
	}
	HV = HU + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = HV
	if HV != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
e0:
	aho = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	ahp = m.G22
	if aho == ahp {
		goto mV
	}
	ey = cK
	ll = -2147483647
	lm = a8
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	ahq = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ahq
	ahr = Fn2168(m, ey, lm, ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ahr
	ahs = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn2148(m, ahs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	H0 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < H0 {
		goto e1
	}
	H1 = H0 + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = H1
	if H1 != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
e1:
	ez = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if ez == 0 {
		eW = lk
		eX = aj
		eY = dA
		eZ = at
		goto g
	}
	aht = m.G12
	if ez == aht {
		goto e2
	}
	ahu = m.G11
	if ez == ahu {
		goto e2
	}
	ahv = m.G5
	if ez != ahv {
		goto mW
	}
e2:
	ahw = m.G12
	ln = ez
	H4 = base.B2i32(ez != ahw)
mX:
	H5 = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < H5 {
		goto e3
	}
	H6 = H5 + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = H6
	if H6 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	if H4 != 0 {
		goto mY
	}
	ahy = m.Env.PySet_Add(m, ay, c)
	a = m.M
	if ahy != -1 {
		aI = c
		aG = h
		aH = k
		goto b
	}
	eW = 392
	eX = aj
	eY = dA
	eZ = at
	goto g
mV:
	rn = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = rn
	hU = *(*int32)(unsafe.Add(a, uint32(cK)+8))
	HW = *(*int32)(unsafe.Add(a, uint32(rn)))
	if 1073741823 < HW {
		goto mZ
	}
	*(*int32)(unsafe.Add(a, uint32(rn))) = HW + 1
mZ:
	HX = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < HX {
		goto m0
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = HX + 1
m0:
	ro = 2
	rp = b + 192
	HY = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < HY {
		ey = hU
		ll = ro
		lm = rp
		goto bv
	}
	HZ = HY + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = HZ
	if HZ != 0 {
		ey = hU
		ll = ro
		lm = rp
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
	ey = hU
	ll = ro
	lm = rp
	goto bv
mW:
	H2 = 0
	H3 = m.Env.PyObject_IsTrue(m, ez)
	a = m.M
	if H3 < H2 {
		iR = lk
		iS = ak
		iT = H2
		goto p
	}
	ahx = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ln = ahx
	H4 = base.B2i32(H3 == 0)
	goto mX
mY:
	ahz = m.G1
	ahA = *(*int32)(unsafe.Add(a, uint32(ahz)+uint32(_consts[61])))
	hV = Fn2163(m, ahA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hV
	rq = 395
	if hV == 0 {
		eW = rq
		eX = aj
		eY = dA
		eZ = at
		goto g
	}
	ahB = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	ahC = m.G22
	if ahB == ahC {
		goto m1
	}
	hX = 0
	lo = -2147483647
	lp = a8
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hX
	ahD = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ahE = Fn2168(m, ahD, lp, lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ahE
	Fn2148(m, hX)
	a = m.M
	rv = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Ib = *(*int32)(unsafe.Add(a, uint32(rv)))
	if 1073741823 < Ib {
		goto e4
	}
	Ic = Ib + -1
	*(*int32)(unsafe.Add(a, uint32(rv))) = Ic
	if Ic != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, rv)
	a = m.M
e4:
	hY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hY
	eA = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if eA == hY {
		eW = rq
		eX = aj
		eY = hY
		eZ = at
		goto g
	}
	ahF = m.G12
	if eA == ahF {
		goto e5
	}
	ahG = m.G11
	if eA == ahG {
		goto e5
	}
	ahH = m.G5
	if eA != ahH {
		goto m2
	}
e5:
	ahI = m.G12
	lq = eA
	If = base.B2i32(eA != ahI)
m3:
	Ig = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < Ig {
		goto e6
	}
	Ih = Ig + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = Ih
	if Ih != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
e6:
	Ii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Ii
	if If == Ii {
		goto m4
	}
	ahK = m.G5
	if l4 == ahK {
		aI = c
		aG = h
		aH = k
		goto b
	}
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = lr
	rw = 398
	ahL = m.G1
	ahM = *(*int32)(unsafe.Add(a, uint32(ahL)+uint32(_consts[62])))
	dC = Fn2163(m, ahM)
	a = m.M
	if dC == lr {
		bf = rw
		bg = lr
		bh = ak
		goto c
	}
	ahN = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	ahO = m.G22
	if ahN == ahO {
		goto m5
	}
	eB = dC
	ls = -2147483647
	lt = a8
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	ahP = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ahP
	ahQ = Fn2168(m, eB, lt, ls)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ahQ
	ahR = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn2148(m, ahR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	In = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < In {
		goto e7
	}
	Io = In + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = Io
	if Io != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
e7:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if eC == 0 {
		bf = rw
		bg = lr
		bh = ak
		goto c
	}
	ahS = m.G12
	if eC == ahS {
		goto e8
	}
	ahT = m.G11
	if eC == ahT {
		goto e8
	}
	ahU = m.G5
	if eC != ahU {
		goto m6
	}
e8:
	ahV = m.G12
	lu = eC
	Ir = base.B2i32(eC != ahV)
m7:
	Is = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < Is {
		goto e9
	}
	It = Is + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = It
	if It != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	if Ir != 0 {
		aI = c
		aG = h
		aH = k
		goto b
	}
	Iu = 0
	Iv = m.Env.PySequence_Contains(m, x, c)
	a = m.M
	if Iu <= Iv {
		goto m8
	}
	gj = as
	gk = 399
	gl = Iu
	gm = 0
	gn = aj
	gp = az
	gq = aA
	gr = at
	gs = ak
	goto l
m1:
	rr = *(*int32)(unsafe.Add(a, uint32(hV)+8))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+12))
	H7 = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < H7 {
		goto m9
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = H7 + 1
m9:
	H8 = *(*int32)(unsafe.Add(a, uint32(rr)))
	if 1073741823 < H8 {
		goto na
	}
	*(*int32)(unsafe.Add(a, uint32(rr))) = H8 + 1
na:
	rs = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = rr
	rt = 2
	ru = b + 192
	H9 = *(*int32)(unsafe.Add(a, uint32(rs)))
	if 1073741823 < H9 {
		hX = hW
		lo = rt
		lp = ru
		goto bw
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(rs))) = Ia
	if Ia != 0 {
		hX = hW
		lo = rt
		lp = ru
		goto bw
	}
	m.Env.X_Py_Dealloc(m, rs)
	a = m.M
	hX = hW
	lo = rt
	lp = ru
	goto bw
m2:
	Id = 0
	Ie = m.Env.PyObject_IsTrue(m, eA)
	a = m.M
	if Ie < Id {
		iR = rq
		iS = ak
		iT = Id
		goto p
	}
	ahJ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	lq = ahJ
	If = base.B2i32(Ie == 0)
	goto m3
m4:
	J7 = 418
	ajr = m.G1
	ajs = *(*int32)(unsafe.Add(a, uint32(ajr)+uint32(_consts[63])))
	fX = Fn2163(m, ajs)
	a = m.M
	if fX == 0 {
		eW = J7
		eX = aj
		eY = hY
		eZ = at
		goto g
	}
	J8 = Fn2288(m, l0, c, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = J8
	if J8 != 0 {
		goto nb
	}
	se = 0
	Ug = se
	Uh = J7
	Ui = se
	Uj = se
	Uk = fX
	Ul = aj
	Um = hY
	Un = at
	goto dX
m5:
	rx = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = rx
	hZ = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	Ij = *(*int32)(unsafe.Add(a, uint32(rx)))
	if 1073741823 < Ij {
		goto nc
	}
	*(*int32)(unsafe.Add(a, uint32(rx))) = Ij + 1
nc:
	Ik = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < Ik {
		goto nd
	}
	*(*int32)(unsafe.Add(a, uint32(hZ))) = Ik + 1
nd:
	ry = 2
	rz = b + 192
	Il = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < Il {
		eB = hZ
		ls = ry
		lt = rz
		goto bx
	}
	Im = Il + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = Im
	if Im != 0 {
		eB = hZ
		ls = ry
		lt = rz
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
	eB = hZ
	ls = ry
	lt = rz
	goto bx
m6:
	Ip = 0
	Iq = m.Env.PyObject_IsTrue(m, eC)
	a = m.M
	if Iq < Ip {
		iR = rw
		iS = ak
		iT = Ip
		goto p
	}
	ahW = *(*int32)(unsafe.Add(a, uint32(b)+272))
	lu = ahW
	Ir = base.B2i32(Iq == 0)
	goto m7
m8:
	if Iv != 1 {
		aI = c
		aG = h
		aH = k
		goto b
	}
	rA = 0
	Iw = m.Env.PyDict_Contains(m, al, c)
	a = m.M
	if !(rA <= Iw) {
		gj = as
		gk = 400
		gl = rA
		gm = 0
		gn = aj
		gp = az
		gq = aA
		gr = at
		gs = ak
		goto l
	}
	if Iw != 0 {
		aI = c
		aG = h
		aH = k
		goto b
	}
	ahX = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(ahX)+uint32(_consts[64])))
	ahY = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	Iy = *(*int32)(unsafe.Add(a, uint32(ahY)+72))
	if Iy == 0 {
		goto ne
	}
	ahZ = m.T0[Iy].(func(*base.Module, int32, int32) int32)(m, l4, Ix)
	a = m.M
	lv = ahZ
nf:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = lv
	Iz = 401
	if lv == 0 {
		uG = as
		uH = Iz
		uI = rA
		uJ = aj
		uK = az
		uL = aA
		uM = at
		goto bj
	}
	rB = 0
	IA = m.Env.PySequence_Contains(m, lv, c)
	a = m.M
	if IA < rB {
		bf = Iz
		bg = rB
		bh = ak
		goto c
	}
	rC = *(*int32)(unsafe.Add(a, uint32(b)+272))
	IB = *(*int32)(unsafe.Add(a, uint32(rC)))
	if 1073741823 < IB {
		goto fa
	}
	IC = IB + -1
	*(*int32)(unsafe.Add(a, uint32(rC))) = IC
	if IC != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, rC)
	a = m.M
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	if IA != 0 {
		aI = c
		aG = h
		aH = k
		goto b
	}
	ah1 = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(ah1)+uint32(_consts[65])))
	ah2 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	IE = *(*int32)(unsafe.Add(a, uint32(ah2)+72))
	if IE == 0 {
		goto ng
	}
	ah3 = m.T0[IE].(func(*base.Module, int32, int32) int32)(m, l4, ID)
	a = m.M
	lw = ah3
nh:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = lw
	IF = 402
	if lw == 0 {
		bf = IF
		bg = rB
		bh = ak
		goto c
	}
	rD = 0
	IG = m.Env.PySequence_Contains(m, lw, c)
	a = m.M
	if IG < rD {
		bf = IF
		bg = rD
		bh = ak
		goto c
	}
	rE = *(*int32)(unsafe.Add(a, uint32(b)+272))
	IH = *(*int32)(unsafe.Add(a, uint32(rE)))
	if 1073741823 < IH {
		goto fb
	}
	II = IH + -1
	*(*int32)(unsafe.Add(a, uint32(rE))) = II
	if II != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, rE)
	a = m.M
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	if IG != 0 {
		aI = c
		aG = h
		aH = k
		goto b
	}
	ah5 = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(ah5)+uint32(_consts[66])))
	ah6 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	IK = *(*int32)(unsafe.Add(a, uint32(ah6)+72))
	if IK == 0 {
		goto ni
	}
	ah7 = m.T0[IK].(func(*base.Module, int32, int32) int32)(m, l4, IJ)
	a = m.M
	lx = ah7
nj:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = lx
	IL = 403
	if lx == 0 {
		bf = IL
		bg = rD
		bh = ak
		goto c
	}
	rF = 0
	IM = m.Env.PySequence_Contains(m, lx, k)
	a = m.M
	if IM < rF {
		bf = IL
		bg = rF
		bh = ak
		goto c
	}
	rG = *(*int32)(unsafe.Add(a, uint32(b)+272))
	IN = *(*int32)(unsafe.Add(a, uint32(rG)))
	if 1073741823 < IN {
		goto fc
	}
	IO = IN + -1
	*(*int32)(unsafe.Add(a, uint32(rG))) = IO
	if IO != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, rG)
	a = m.M
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	if IM != 0 {
		aI = c
		aG = h
		aH = k
		goto b
	}
	ah9 = m.G1
	aia = *(*int32)(unsafe.Add(a, uint32(ah9)+uint32(_consts[67])))
	aib = m.G5
	rH = Fn2288(m, k, aia, aib)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = rH
	IP = 404
	if rH == 0 {
		bf = IP
		bg = rF
		bh = ak
		goto c
	}
	ly = 0
	aic = m.G1
	aid = *(*int32)(unsafe.Add(a, uint32(aic)+uint32(_consts[68])))
	IQ = Fn2318(m, rH, aid)
	a = m.M
	if IQ < ly {
		bf = IP
		bg = ly
		bh = ak
		goto c
	}
	rI = *(*int32)(unsafe.Add(a, uint32(b)+272))
	IR = *(*int32)(unsafe.Add(a, uint32(rI)))
	if 1073741823 < IR {
		goto fd
	}
	IS = IR + -1
	*(*int32)(unsafe.Add(a, uint32(rI))) = IS
	if IS != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, rI)
	a = m.M
fd:
	IT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = IT
	if IQ == IT {
		aI = c
		aG = h
		aH = k
		goto b
	}
	aie = m.G5
	IU = *(*int32)(unsafe.Add(a, uint32(aie)))
	if 1073741823 < IU {
		goto nk
	}
	aif = m.G5
	*(*int32)(unsafe.Add(a, uint32(aif))) = IU + 1
nk:
	Fn2148(m, ak)
	a = m.M
	aig = m.G1
	aih = *(*int32)(unsafe.Add(a, uint32(aig)+uint32(_consts[69])))
	h0 = Fn2163(m, aih)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = h0
	aii = m.G5
	fR = 409
	if h0 == 0 {
		bf = fR
		bg = ly
		bh = aii
		goto c
	}
	aij = m.G1
	IV = *(*int32)(unsafe.Add(a, uint32(aij)+uint32(_consts[70])))
	aik = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	IW = *(*int32)(unsafe.Add(a, uint32(aik)+72))
	if IW == 0 {
		goto nl
	}
	ail = m.T0[IW].(func(*base.Module, int32, int32) int32)(m, h0, IV)
	a = m.M
	bT = ail
nm:
	ain = m.G5
	if bT == 0 {
		bf = fR
		bg = ly
		bh = ain
		goto c
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	IX = *(*int32)(unsafe.Add(a, uint32(rJ)))
	if 1073741823 < IX {
		goto fe
	}
	IY = IX + -1
	*(*int32)(unsafe.Add(a, uint32(rJ))) = IY
	if IY != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, rJ)
	a = m.M
fe:
	IZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = IZ
	aio = m.G1
	aip = *(*int32)(unsafe.Add(a, uint32(aio)+uint32(_consts[71])))
	aiq = m.G5
	dD = Fn2163(m, aip)
	a = m.M
	if dD != 0 {
		goto nn
	}
	h1 = 0
	uO = h1
	uP = fR
	uQ = bT
	uR = h1
	uS = h1
	uT = h1
	uU = h1
	uV = IZ
	uW = aiq
	goto bi
ne:
	ah0 = m.Env.PyObject_GetAttr(m, l4, Ix)
	a = m.M
	lv = ah0
	goto nf
ng:
	ah4 = m.Env.PyObject_GetAttr(m, l4, ID)
	a = m.M
	lw = ah4
	goto nh
ni:
	ah8 = m.Env.PyObject_GetAttr(m, l4, IJ)
	a = m.M
	lx = ah8
	goto nj
nl:
	aim = m.Env.PyObject_GetAttr(m, h0, IV)
	a = m.M
	bT = aim
	goto nm
nn:
	air = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	ais = m.G22
	if air == ais {
		goto no
	}
	h2 = dD
	rM = 0
	I4 = -2147483647
	I5 = a8
np:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rM
	ait = Fn2168(m, h2, I5, I4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ait
	Fn2148(m, rM)
	a = m.M
	I6 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < I6 {
		goto ff
	}
	I7 = I6 + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = I7
	if I7 != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
ff:
	aiu = *(*int32)(unsafe.Add(a, uint32(b)+284))
	aiv = m.G5
	if aiu != 0 {
		goto nq
	}
	uA = fR
	uB = bT
	uC = aj
	uD = 0
	uE = at
	uF = aiv
	goto bk
no:
	rK = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	rL = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	I0 = *(*int32)(unsafe.Add(a, uint32(rL)))
	if 1073741823 < I0 {
		goto nr
	}
	*(*int32)(unsafe.Add(a, uint32(rL))) = I0 + 1
nr:
	I1 = *(*int32)(unsafe.Add(a, uint32(rK)))
	if 1073741823 < I1 {
		goto ns
	}
	*(*int32)(unsafe.Add(a, uint32(rK))) = I1 + 1
ns:
	I2 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < I2 {
		goto fg
	}
	I3 = I2 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = I3
	if I3 != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
fg:
	h2 = rK
	rM = rL
	I4 = 2
	I5 = b + 192
	goto np
nq:
	aiw = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	aix = m.G22
	if aiw == aix {
		goto nt
	}
	rP = 0
	h3 = bT
	Jc = -2147483647
	Jd = a8
nu:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rP
	aiy = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aiy
	aiz = Fn2168(m, h3, Jd, Jc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aiz
	Fn2148(m, rP)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Je = *(*int32)(unsafe.Add(a, uint32(rQ)))
	if 1073741823 < Je {
		goto fh
	}
	Jf = Je + -1
	*(*int32)(unsafe.Add(a, uint32(rQ))) = Jf
	if Jf != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, rQ)
	a = m.M
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	Jg = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < Jg {
		goto fi
	}
	Jh = Jg + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = Jh
	if Jh != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
fi:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aiA = m.G5
	rR = 0
	if eD == rR {
		bf = fR
		bg = rR
		bh = aiA
		goto c
	}
	aiB = m.G12
	if eD == aiB {
		goto fj
	}
	aiC = m.G11
	if eD == aiC {
		goto fj
	}
	aiD = m.G5
	if eD != aiD {
		goto nv
	}
fj:
	aiE = m.G12
	lz = eD
	Jk = base.B2i32(eD != aiE)
nw:
	Jl = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < Jl {
		goto fk
	}
	Jm = Jl + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = Jm
	if Jm != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
fk:
	Jn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Jn
	if Jk == Jn {
		goto nx
	}
	eE = a0
	eF = aZ
ny:
	r2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = r2
	ai5 = m.G1
	ai6 = *(*int32)(unsafe.Add(a, uint32(ai5)+uint32(_consts[27])))
	JJ = Fn2163(m, ai6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = JJ
	ai7 = m.G5
	r3 = 413
	if JJ == r2 {
		TY = r3
		TZ = r2
		T1 = ai7
		T2 = eE
		T3 = eF
		goto dZ
	}
	JK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < JK {
		goto nz
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = JK + 1
nz:
	ai8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ai9 = m.G22
	if ai8 == ai9 {
		goto nA
	}
	lE = -2147483648
	eG = f
	ia = 0
	lF = a8
by:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ia
	ib = Fn2168(m, eG, lF, lE)
	a = m.M
	Fn2148(m, ia)
	a = m.M
	JP = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < JP {
		goto fl
	}
	JQ = JP + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = JQ
	if JQ != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
fl:
	aja = m.G5
	if ib != 0 {
		goto nB
	}
	TT = r3
	TU = 0
	TV = aja
	TW = eE
	TX = eF
	goto d0
nt:
	rN = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	rO = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	I8 = *(*int32)(unsafe.Add(a, uint32(rO)))
	if 1073741823 < I8 {
		goto nC
	}
	*(*int32)(unsafe.Add(a, uint32(rO))) = I8 + 1
nC:
	I9 = *(*int32)(unsafe.Add(a, uint32(rN)))
	if 1073741823 < I9 {
		goto nD
	}
	*(*int32)(unsafe.Add(a, uint32(rN))) = I9 + 1
nD:
	Ja = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Ja {
		goto fm
	}
	Jb = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = Jb
	if Jb != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
fm:
	rP = rO
	h3 = rN
	Jc = 2
	Jd = b + 192
	goto nu
nv:
	Ji = 0
	Jj = m.Env.PyObject_IsTrue(m, eD)
	a = m.M
	aiF = m.G5
	if Jj < Ji {
		iR = fR
		iS = aiF
		iT = Ji
		goto p
	}
	aiG = *(*int32)(unsafe.Add(a, uint32(b)+272))
	lz = aiG
	Jk = base.B2i32(Jj == 0)
	goto nw
I:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bV
	J2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < J2 {
		J3 = bV
		goto nE
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = J2 + 1
	ajm = *(*int32)(unsafe.Add(a, uint32(b)+284))
	J3 = ajm
nE:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = J3
	sd = 0
	ajn = m.G1
	ajo = *(*int32)(unsafe.Add(a, uint32(ajn)+uint32(_consts[72])))
	lJ = m.Env.PyObject_VectorcallMethod(m, ajo, b+192, int32(-2147483645), sd)
	a = m.M
	ajp = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn2148(m, ajp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = sd
	if lJ != 0 {
		goto nF
	}
	TT = 414
	TU = sd
	TV = bV
	TW = fV
	TX = fW
	goto d0
nx:
	aiH = m.G1
	aiI = *(*int32)(unsafe.Add(a, uint32(aiH)+uint32(_consts[73])))
	h4 = Fn2163(m, aiI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = h4
	aiJ = m.G5
	fS = 410
	if h4 == 0 {
		bf = fS
		bg = rR
		bh = aiJ
		goto c
	}
	aiK = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	aiL = m.G22
	if aiK == aiL {
		goto nG
	}
	h6 = 0
	lA = -2147483647
	lB = a8
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h6
	aiM = *(*int32)(unsafe.Add(a, uint32(b)+284))
	aiN = Fn2168(m, aiM, lB, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aiN
	Fn2148(m, h6)
	a = m.M
	rW = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Js = *(*int32)(unsafe.Add(a, uint32(rW)))
	if 1073741823 < Js {
		goto fn
	}
	Jt = Js + -1
	*(*int32)(unsafe.Add(a, uint32(rW))) = Jt
	if Jt != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, rW)
	a = m.M
fn:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fT
	Ju = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aiO = m.G5
	if Ju == fT {
		bf = fS
		bg = fT
		bh = aiO
		goto c
	}
	aiP = m.G5
	bU = m.Env.PyObject_GetIter(m, Ju)
	a = m.M
	if bU == 0 {
		bf = fS
		bg = fT
		bh = aiP
		goto c
	}
	rX = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Jv = *(*int32)(unsafe.Add(a, uint32(rX)))
	if 1073741823 < Jv {
		goto fo
	}
	Jw = Jv + -1
	*(*int32)(unsafe.Add(a, uint32(rX))) = Jw
	if Jw != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, rX)
	a = m.M
fo:
	Jx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Jx
	aiQ = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	aiR = *(*int32)(unsafe.Add(a, uint32(aiQ)+112))
	Jy = m.T0[aiR].(func(*base.Module, int32) int32)(m, bU)
	a = m.M
	if Jy == Jx {
		goto nH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Jy
	aiS = m.G5
	fU = m.Env.PySequence_List(m, bU)
	a = m.M
	if fU != 0 {
		goto nI
	}
	h7 = 0
	uO = h7
	uP = fS
	uQ = bU
	uR = h7
	uS = h7
	uT = h7
	uU = h7
	uV = fT
	uW = aiS
	goto bi
nG:
	rS = *(*int32)(unsafe.Add(a, uint32(h4)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+12))
	Jo = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < Jo {
		goto nJ
	}
	*(*int32)(unsafe.Add(a, uint32(h5))) = Jo + 1
nJ:
	Jp = *(*int32)(unsafe.Add(a, uint32(rS)))
	if 1073741823 < Jp {
		goto nK
	}
	*(*int32)(unsafe.Add(a, uint32(rS))) = Jp + 1
nK:
	rT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = rS
	rU = 2
	rV = b + 192
	Jq = *(*int32)(unsafe.Add(a, uint32(rT)))
	if 1073741823 < Jq {
		h6 = h5
		lA = rU
		lB = rV
		goto bz
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(rT))) = Jr
	if Jr != 0 {
		h6 = h5
		lA = rU
		lB = rV
		goto bz
	}
	m.Env.X_Py_Dealloc(m, rT)
	a = m.M
	h6 = h5
	lA = rU
	lB = rV
	goto bz
nI:
	JC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < JC {
		goto fp
	}
	JD = JC + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = JD
	if JD != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
fp:
	lC = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn2148(m, a0)
	a = m.M
	lD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = lD
	Fn2148(m, aZ)
	a = m.M
	rZ = Fn2319(m, i, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = rZ
	aiZ = m.G5
	JE = 411
	if rZ == lD {
		TY = JE
		TZ = lD
		T1 = aiZ
		T2 = lC
		T3 = fU
		goto dZ
	}
	ai0 = m.G5
	r0 = Fn2320(m, rZ)
	a = m.M
	if r0 != 0 {
		goto nL
	}
	b9 = 0
	v = b
	y = aE
	z = as
	A = i
	l = b9
	B = JE
	n = aS
	C = t
	o = b9
	D = d
	p = b9
	q = b9
	r = b9
	s = b9
	E = aj
	F = b9
	G = b9
	H = b9
	I = lD
	J = au
	K = u
	L = am
	N = ar
	O = az
	P = aA
	Q = at
	R = fU
	S = lC
	T = ai0
	U = h
	V = k
	W = c
	X = ay
	Y = aL
	Z = aK
	aa = aw
	ab = b9
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
nH:
	Jz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Jz {
		goto fq
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = JA
	if JA != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
fq:
	aiT = m.G5
	aiU = Fn2294(m)
	a = m.M
	if aiU != 0 {
		bf = fS
		bg = fT
		bh = aiT
		goto c
	}
	rY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rY
	JB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = JB + 21106
	aiV = m.G26
	aiW = *(*int32)(unsafe.Add(a, uint32(aiV)))
	aiX = m.Env.PyErr_Format(m, aiW, JB+41674, b+16)
	a = m.M
	aiY = m.G5
	gj = as
	gk = fS
	gl = rY
	gm = rY
	gn = aj
	gp = az
	gq = aA
	gr = at
	gs = aiY
	goto l
nL:
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	JF = *(*int32)(unsafe.Add(a, uint32(r1)))
	if 1073741823 < JF {
		goto fr
	}
	JG = JF + -1
	*(*int32)(unsafe.Add(a, uint32(r1))) = JG
	if JG != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, r1)
	a = m.M
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	ai1 = m.G5
	JH = *(*int32)(unsafe.Add(a, uint32(ai1)))
	if 1073741823 < JH {
		goto fs
	}
	ai2 = m.G5
	JI = JH + -1
	*(*int32)(unsafe.Add(a, uint32(ai2))) = JI
	if JI != 0 {
		goto fs
	}
	ai3 = m.G5
	m.Env.X_Py_Dealloc(m, ai3)
	a = m.M
fs:
	ai4 = m.G5
	if r0 != ai4 {
		bV = r0
		fV = lC
		fW = fU
		goto I
	}
	eE = lC
	eF = fU
	goto ny
nA:
	h8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	JL = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < JL {
		goto nM
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = JL + 1
nM:
	JM = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < JM {
		goto nN
	}
	*(*int32)(unsafe.Add(a, uint32(h8))) = JM + 1
nN:
	r4 = 1
	r5 = b + 192
	JN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < JN {
		lE = r4
		eG = h8
		ia = h9
		lF = r5
		goto by
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = JO
	if JO != 0 {
		lE = r4
		eG = h8
		ia = h9
		lF = r5
		goto by
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	lE = r4
	eG = h8
	ia = h9
	lF = r5
	goto by
nB:
	r6 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ajb = *(*int32)(unsafe.Add(a, uint32(r6)+4))
	ajc = m.G22
	if ajb != ajc {
		lG = -2147483646
		lH = a8
		goto bA
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(r6)+8))
	JR = *(*int32)(unsafe.Add(a, uint32(r7)))
	if 1073741823 < JR {
		goto nO
	}
	*(*int32)(unsafe.Add(a, uint32(r7))) = JR + 1
nO:
	JS = *(*int32)(unsafe.Add(a, uint32(r8)))
	if 1073741823 < JS {
		goto nP
	}
	*(*int32)(unsafe.Add(a, uint32(r8))) = JS + 1
nP:
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = r8
	sa = 3
	sb = b + 192
	JT = *(*int32)(unsafe.Add(a, uint32(r9)))
	if 1073741823 < JT {
		lG = sa
		lH = sb
		goto bA
	}
	JU = JT + -1
	*(*int32)(unsafe.Add(a, uint32(r9))) = JU
	if JU != 0 {
		lG = sa
		lH = sb
		goto bA
	}
	m.Env.X_Py_Dealloc(m, r9)
	a = m.M
	lG = sa
	lH = sb
bA:
	ajd = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ajd
	aje = m.G1
	ajf = *(*int32)(unsafe.Add(a, uint32(aje)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ajf
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ib
	ajg = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lI = Fn2168(m, ajg, lH, lG)
	a = m.M
	ajh = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn2148(m, ajh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	JV = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < JV {
		goto ft
	}
	JW = JV + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = JW
	if JW != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
ft:
	sc = *(*int32)(unsafe.Add(a, uint32(b)+284))
	JX = *(*int32)(unsafe.Add(a, uint32(sc)))
	if 1073741823 < JX {
		goto fu
	}
	JY = JX + -1
	*(*int32)(unsafe.Add(a, uint32(sc))) = JY
	if JY != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, sc)
	a = m.M
fu:
	JZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = JZ
	aji = m.G5
	if lI == 0 {
		ca = 0
		v = b
		y = aE
		z = as
		A = i
		l = ca
		B = r3
		n = aS
		C = t
		o = ca
		D = d
		p = ca
		q = ca
		r = ca
		s = ca
		E = aj
		F = ca
		G = ca
		H = ca
		I = ca
		J = au
		K = u
		L = am
		N = ar
		O = az
		P = aA
		Q = at
		R = eF
		S = eE
		T = aji
		U = h
		V = k
		W = c
		X = ay
		Y = aL
		Z = aK
		aa = aw
		ab = JZ
		ac = aF
		ad = al
		ae = x
		af = j
		ag = g
		ah = e
		ai = f
		goto a
	}
	ajj = m.G5
	J0 = *(*int32)(unsafe.Add(a, uint32(ajj)))
	if 1073741823 < J0 {
		bV = lI
		fV = eE
		fW = eF
		goto I
	}
	ajk = m.G5
	J1 = J0 + -1
	*(*int32)(unsafe.Add(a, uint32(ajk))) = J1
	if J1 != 0 {
		bV = lI
		fV = eE
		fW = eF
		goto I
	}
	ajl = m.G5
	m.Env.X_Py_Dealloc(m, ajl)
	a = m.M
	bV = lI
	fV = eE
	fW = eF
	goto I
nF:
	J4 = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < J4 {
		goto fv
	}
	J5 = J4 + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = J5
	if J5 != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
fv:
	J6 = 0
	ajq = m.Env.PyDict_SetItem(m, al, c, bV)
	a = m.M
	if J6 <= ajq {
		aZ = fW
		a0 = fV
		ak = bV
		aI = c
		aG = h
		aH = k
		goto b
	}
	cb = 0
	v = b
	y = aE
	z = as
	A = i
	l = cb
	B = 415
	n = aS
	C = t
	o = cb
	D = d
	p = cb
	q = cb
	r = cb
	s = cb
	E = aj
	F = cb
	G = cb
	H = cb
	I = cb
	J = au
	K = u
	L = am
	N = ar
	O = az
	P = aA
	Q = at
	R = fW
	S = fV
	T = bV
	U = h
	V = k
	W = c
	X = ay
	Y = aL
	Z = aK
	aa = aw
	ab = J6
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
nb:
	J9 = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < J9 {
		goto fw
	}
	Ka = J9 + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = Ka
	if Ka != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
fw:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn2148(m, at)
	a = m.M
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eH
	ajt = m.G1
	aju = *(*int32)(unsafe.Add(a, uint32(ajt)+uint32(_consts[63])))
	fY = Fn2163(m, aju)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fY
	if fY == 0 {
		ic = 0
		ug = ic
		uh = 419
		ui = ic
		uj = eH
		uk = ic
		ul = ic
		um = ic
		un = aj
		goto bm
	}
	Kb = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < Kb {
		goto fx
	}
	Kc = Kb + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = Kc
	if Kc != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
fx:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if cc != fY {
		goto nQ
	}
	aM = aj
	w = cc
fy:
	ajG = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(ajG)+uint32(_consts[74])))
	ajH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Ku = *(*int32)(unsafe.Add(a, uint32(ajH)+72))
	if Ku == 0 {
		goto nR
	}
	ajI = m.T0[Ku].(func(*base.Module, int32, int32) int32)(m, l0, Kt)
	a = m.M
	cL = ajI
nS:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cL
	sl = 431
	if cL == 0 {
		nw = sl
		nx = eH
		ny = aM
		nz = w
		goto B
	}
	ajK = m.G12
	if cL == ajK {
		goto fz
	}
	ajL = m.G11
	if cL == ajL {
		goto fz
	}
	ajM = m.G5
	if cL != ajM {
		goto nT
	}
fz:
	ajN = m.G12
	lM = cL
	Kx = base.B2i32(cL != ajN)
nU:
	Ky = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < Ky {
		goto fA
	}
	Kz = Ky + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = Kz
	if Kz != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if Kx != 0 {
		goto fB
	}
	sm = 0
	ajP = m.G1
	ajQ = *(*int32)(unsafe.Add(a, uint32(ajP)+uint32(_consts[75])))
	KA = Fn2318(m, c, ajQ)
	a = m.M
	if KA < sm {
		TH = sl
		goto d2
	}
	if KA == 0 {
		goto fB
	}
	sn = 432
	ajR = m.G1
	ajS = *(*int32)(unsafe.Add(a, uint32(ajR)+uint32(_consts[18])))
	ce = Fn2163(m, ajS)
	a = m.M
	if ce == 0 {
		TH = sn
		goto d2
	}
	ajT = m.G1
	ih = m.Env.PyObject_Repr(m, c)
	a = m.M
	if ih != 0 {
		goto nV
	}
	KB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = KB
	uA = 433
	uB = ce
	uC = aM
	uD = KB
	uE = w
	uF = ak
	goto bk
nQ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cc
	Kd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Kd
	ajv = m.G1
	ajw = *(*int32)(unsafe.Add(a, uint32(ajv)+uint32(_consts[76])))
	sf = Fn2168(m, ajw, Da, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = sf
	Ke = 421
	if sf == 0 {
		fZ = 0
		TI = fZ
		TJ = Ke
		TK = fZ
		TL = fZ
		TM = fZ
		TN = fZ
		TO = fZ
		TP = aj
		TQ = Kd
		goto d1
	}
	lK = 0
	Kf = m.Env.PySequence_Contains(m, aK, sf)
	a = m.M
	if !(lK <= Kf) {
		dE = 0
		up = dE
		uq = Ke
		ur = lK
		us = dE
		ut = dE
		uu = dE
		uv = dE
		uw = aj
		ux = dE
		uy = dE
		uz = dE
		goto bl
	}
	sg = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Kg = *(*int32)(unsafe.Add(a, uint32(sg)))
	if 1073741823 < Kg {
		goto fC
	}
	Kh = Kg + -1
	*(*int32)(unsafe.Add(a, uint32(sg))) = Kh
	if Kh != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, sg)
	a = m.M
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if Kf != 1 {
		goto nW
	}
	sj = aj
nX:
	ajE = m.G1
	ajF = *(*int32)(unsafe.Add(a, uint32(ajE)+uint32(_consts[63])))
	sk = Fn2163(m, ajF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = sk
	if sk != 0 {
		goto nY
	}
	ig = 0
	ug = ig
	uh = 429
	ui = lK
	uj = ig
	uk = ig
	ul = ig
	um = ig
	un = sj
	goto bm
fD:
	aM = f0
	w = cc
	goto fy
nW:
	ajx = m.G1
	ajy = *(*int32)(unsafe.Add(a, uint32(ajx)+uint32(_consts[77])))
	ajz = m.G5
	id = Fn2288(m, cc, ajy, ajz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = id
	if id == 0 {
		ie = 0
		ug = ie
		uh = 424
		ui = lK
		uj = ie
		uk = ie
		ul = ie
		um = ie
		un = aj
		goto bm
	}
	Ki = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < Ki {
		f0 = id
		goto nZ
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = Ki + 1
	ajA = *(*int32)(unsafe.Add(a, uint32(b)+284))
	f0 = ajA
nZ:
	Fn2148(m, aj)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Kj = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < Kj {
		goto fE
	}
	Kk = Kj + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = Kk
	if Kk != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	ajB = m.G5
	if lL == ajB {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f0
	Kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Kl
	ajC = m.G1
	ajD = *(*int32)(unsafe.Add(a, uint32(ajC)+uint32(_consts[76])))
	sh = Fn2168(m, ajD, Da, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = sh
	Km = 425
	if sh == 0 {
		f1 = 0
		TI = f1
		TJ = Km
		TK = f1
		TL = f1
		TM = f1
		TN = f1
		TO = f1
		TP = f0
		TQ = Kl
		goto d1
	}
	Kn = 0
	Ko = m.Env.PySequence_Contains(m, aL, sh)
	a = m.M
	if !(Kn <= Ko) {
		cd = 0
		v = b
		y = aE
		z = as
		A = i
		l = cd
		B = Km
		n = aS
		C = t
		o = cd
		D = d
		p = cd
		q = cd
		r = cd
		s = cd
		E = f0
		F = cd
		G = cd
		H = cd
		I = cd
		J = au
		K = u
		L = am
		N = ar
		O = az
		P = aA
		Q = cc
		R = aZ
		S = a0
		T = ak
		U = h
		V = k
		W = c
		X = ay
		Y = aL
		Z = aK
		aa = aw
		ab = Kn
		ac = aF
		ad = al
		ae = x
		af = j
		ag = g
		ah = e
		ai = f
		goto a
	}
	si = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Kp = *(*int32)(unsafe.Add(a, uint32(si)))
	if 1073741823 < Kp {
		goto fF
	}
	Kq = Kp + -1
	*(*int32)(unsafe.Add(a, uint32(si))) = Kq
	if Kq != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, si)
	a = m.M
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if Ko != 1 {
		goto fD
	}
	sj = f0
	goto nX
nY:
	Kr = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Kr {
		goto fG
	}
	Ks = Kr + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Ks
	if Ks != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
fG:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	aM = sj
	w = sk
	goto fy
nR:
	ajJ = m.Env.PyObject_GetAttr(m, l0, Kt)
	a = m.M
	cL = ajJ
	goto nS
nT:
	Kv = 0
	Kw = m.Env.PyObject_IsTrue(m, cL)
	a = m.M
	if Kw < Kv {
		eW = sl
		eX = aM
		eY = Kv
		eZ = w
		goto g
	}
	ajO = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lM = ajO
	Kx = base.B2i32(Kw == 0)
	goto nU
fB:
	KC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ajX = m.G37
	if KC == ajX {
		goto n0
	}
	ajY = m.G32
	if KC != ajY {
		goto n1
	}
n0:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e
	KD = 0
	KE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < KE {
		sq = KD
		lN = KD
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = KE + 1
	KF = 0
	sq = KF
	lN = KF
fH:
	a1 = as
	bt = sq
	a2 = az
	a3 = aA
i:
	ii = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if lN != 0 {
		goto n2
	}
	aj0 = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	aj1 = m.G37
	KI = *(*int32)(unsafe.Add(a, uint32(ii)+8))
	if aj0 != aj1 {
		goto n3
	}
	if KI <= bt {
		goto J
	}
	aj2 = *(*int32)(unsafe.Add(a, uint32(ii)+12))
	sr = *(*int32)(unsafe.Add(a, uint32(aj2+bt<<2)))
	KJ = *(*int32)(unsafe.Add(a, uint32(sr)))
	if KJ < 1073741824 {
		st = sr
		KL = KJ
		goto fI
	}
	su = sr
fJ:
	a4 = su
	d1 = bt + 1
n4:
	if a1 == 0 {
		goto bB
	}
	Q5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Q5 {
		goto bB
	}
	Q6 = Q5 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = Q6
	if Q6 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bB:
	cn = 0
	ant = m.Env.PyObject_HasAttrWithError(m, a4, c)
	a = m.M
	switch ant + 1 {
	case 0:
		v = b
		y = aE
		z = a4
		A = i
		l = cn
		B = 438
		n = aS
		C = t
		o = cn
		D = d
		p = eH
		q = cn
		r = cn
		s = cn
		E = aM
		F = cn
		G = cn
		H = cn
		I = cn
		J = au
		K = u
		L = am
		N = ar
		O = a2
		P = a3
		Q = w
		R = aZ
		S = a0
		T = ak
		U = h
		V = k
		W = c
		X = ay
		Y = aL
		Z = aK
		aa = aw
		ab = cn
		ac = aF
		ad = al
		ae = x
		af = j
		ag = g
		ah = e
		ai = f
		goto a
	case 1:
		a1 = a4
		bt = d1
		goto i
	default:
	}
	iu = 0
	Q7 = m.Env.PySequence_Contains(m, x, c)
	a = m.M
	if iu <= Q7 {
		goto n5
	}
	gj = a4
	gk = 439
	gl = iu
	gm = 0
	gn = aM
	gp = a2
	gq = a3
	gr = w
	gs = ak
	goto l
nV:
	ajU = *(*int32)(unsafe.Add(a, uint32(ajT)+uint32(_consts[31])))
	ajV = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	ajW = m.G25
	if ajV == ajW {
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = ih
		nr = ih
		goto d4
	}
	so = Fn2287(m, ih, ajU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = so
	if so != 0 {
		nr = so
		goto d4
	}
	goto d3
n1:
	sp = m.Env.PyObject_GetIter(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = sp
	KG = 437
	if sp == 0 {
		nw = KG
		nx = eH
		ny = aM
		nz = w
		goto B
	}
	ajZ = *(*int32)(unsafe.Add(a, uint32(sp)+4))
	KH = *(*int32)(unsafe.Add(a, uint32(ajZ)+112))
	if KH == 0 {
		nw = KG
		nx = eH
		ny = aM
		nz = w
		goto B
	}
	sq = -1
	lN = KH
	goto fH
e:
	v = b
	y = aE
	z = a1
	A = i
	l = dM
	B = dN
	n = aS
	C = t
	o = dO
	D = d
	p = dP
	q = dQ
	r = dR
	s = dS
	E = aM
	F = dT
	G = dU
	H = dV
	I = dW
	J = dX
	K = dY
	L = dZ
	N = d0
	O = a2
	P = a3
	Q = w
	R = aZ
	S = a0
	T = ak
	U = h
	V = k
	W = c
	X = ay
	Y = aL
	Z = aK
	aa = aw
	ab = 0
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
m:
	cV = 0
	dM = cV
	dN = gc
	dO = cV
	dP = cV
	dQ = cV
	dR = cV
	dS = cV
	dT = cV
	dU = cV
	dV = gd
	dW = cV
	dX = au
	dY = u
	dZ = am
	d0 = ar
	goto e
K:
	m1 = 0
	dM = mT
	dN = mU
	dO = mV
	dP = mW
	dQ = mX
	dR = mY
	dS = mZ
	dT = m1
	dU = m1
	dV = m1
	dW = m1
	dX = au
	dY = m0
	dZ = am
	d0 = ar
	goto e
fK:
	Q4 = 0
	mT = Q2
	mU = KW
	mV = d
	mW = Q3
	mX = Q4
	mY = lO
	mZ = Q4
	m0 = u
	goto K
fL:
	mS = 0
	dM = QU
	dN = QV
	dO = QW
	dP = QX
	dQ = QY
	dR = QZ
	dS = Q0
	dT = mS
	dU = mS
	dV = mS
	dW = mS
	dX = au
	dY = Q1
	dZ = am
	d0 = ar
	goto e
L:
	dM = mE
	dN = mF
	dO = mG
	dP = mH
	dQ = mI
	dR = mJ
	dS = mK
	dT = mL
	dU = mM
	dV = mN
	dW = mO
	dX = mP
	dY = mQ
	dZ = mR
	d0 = mD
	goto e
fM:
	mD = QH
	mE = QI
	mF = QJ
	mG = QK
	mH = QL
	mI = QM
	mJ = QN
	mK = QO
	mL = QP
	mM = QQ
	mN = QR
	mO = 0
	mP = au
	mQ = QS
	mR = QT
	goto L
fN:
	QH = Qv
	QI = Qw
	QJ = Qx
	QK = Qy
	QL = Qz
	QM = QA
	QN = QB
	QO = QC
	QP = QD
	QQ = QE
	QR = 0
	QS = QF
	QT = QG
	goto fM
M:
	Qv = ms
	Qw = mt
	Qx = mu
	Qy = mv
	Qz = mw
	QA = mx
	QB = my
	QC = mz
	QD = mA
	QE = 0
	QF = mB
	QG = mC
	goto fN
fO:
	tD = 0
	ms = Qo
	mt = Qp
	mu = Qq
	mv = Qr
	mw = Qs
	mx = Qt
	my = tD
	mz = tD
	mA = tD
	mB = Qu
	mC = am
	goto M
N:
	tC = 0
	Qo = mo
	Qp = tC
	Qq = mp
	Qr = mq
	Qs = tC
	Qt = tC
	Qu = mr
	goto fO
fP:
	gb = 0
	ms = a7
	mt = gb
	mu = 533
	mv = gb
	mw = cf
	mx = gb
	my = gb
	mz = gb
	mA = gb
	mB = bo
	mC = bp
	goto M
fQ:
	mD = a7
	mE = Qe
	mF = Qf
	mG = Qg
	mH = Qh
	mI = Qi
	mJ = Qj
	mK = Qk
	mL = Ql
	mM = Qm
	mN = Qn
	mO = 0
	mP = bu
	mQ = bo
	mR = bp
	goto L
fR:
	Qd = 0
	Qe = P5
	Qf = P6
	Qg = P7
	Qh = P8
	Qi = P9
	Qj = Qa
	Qk = Qb
	Ql = Qc
	Qm = Qd
	Qn = Qd
	goto fQ
fS:
	v = b
	y = aE
	z = a1
	A = i
	l = PQ
	B = PR
	n = aS
	C = t
	o = PS
	D = d
	p = PT
	q = PU
	r = PV
	s = PW
	E = aM
	F = PX
	G = PY
	H = PZ
	I = P0
	J = P1
	K = P2
	L = P3
	N = PP
	O = a2
	P = a3
	Q = w
	R = aZ
	S = a0
	T = ak
	U = h
	V = k
	W = c
	X = ay
	Y = aL
	Z = aK
	aa = aw
	ab = P4
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
n:
	amE = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(amE)+uint32(_consts[28])))
	amF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	OC = *(*int32)(unsafe.Add(a, uint32(amF)+72))
	if OC == 0 {
		goto n6
	}
	amG = m.T0[OC].(func(*base.Module, int32, int32) int32)(m, l0, OB)
	a = m.M
	f8 = amG
n7:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f8
	if f8 == 0 {
		goto fP
	}
	OD = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	amI = m.G10
	amJ = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(amJ)+uint32(_consts[78])))
	if OD == amI {
		goto n8
	}
	amK = m.G38
	if OD != amK {
		goto n9
	}
n8:
	amL = Fn2317(m, f8, OE)
	a = m.M
	bu = amL
oa:
	if bu == 0 {
		goto fP
	}
	tg = *(*int32)(unsafe.Add(a, uint32(b)+284))
	OF = *(*int32)(unsafe.Add(a, uint32(tg)))
	if 1073741823 < OF {
		goto fT
	}
	OG = OF + -1
	*(*int32)(unsafe.Add(a, uint32(tg))) = OG
	if OG != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, tg)
	a = m.M
fT:
	OH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = OH
	Fn2148(m, au)
	a = m.M
	amN = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(amN)+uint32(_consts[79])))
	amO = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	OJ = *(*int32)(unsafe.Add(a, uint32(amO)+72))
	if OJ == OH {
		goto ob
	}
	amP = m.T0[OJ].(func(*base.Module, int32, int32) int32)(m, bu, OI)
	a = m.M
	eR = amP
oc:
	OK = 534
	if eR != 0 {
		goto od
	}
	f9 = 0
	P5 = f9
	P6 = OK
	P7 = f9
	P8 = cf
	P9 = f9
	Qa = f9
	Qb = f9
	Qc = f9
	goto fR
fU:
	if Ow != 0 {
		a7 = bB
		bo = u
		bp = am
		goto n
	}
	amy = m.G1
	Ox = *(*int32)(unsafe.Add(a, uint32(amy)+uint32(_consts[80])))
	amz = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	Oy = *(*int32)(unsafe.Add(a, uint32(amz)+76))
	if Oy == 0 {
		goto oe
	}
	amA = m.G11
	amB = m.T0[Oy].(func(*base.Module, int32, int32, int32) int32)(m, bB, Ox, amA)
	a = m.M
	Oz = amB
of:
	OA = 0
	if OA <= Oz {
		a7 = bB
		bo = u
		bp = am
		goto n
	}
	mo = bB
	mp = 475
	mq = OA
	mr = u
	goto N
fV:
	Ov = 0
	mT = Op
	mU = Oq
	mV = Ov
	mW = Or
	mX = Os
	mY = Ot
	mZ = Ov
	m0 = Ou
	goto K
fW:
	Op = Ol
	Oq = Om
	Or = cf
	Os = On
	Ot = 0
	Ou = Oo
	goto fV
fX:
	ms = aQ
	mt = Oe
	mu = Of
	mv = 0
	mw = Og
	mx = Oh
	my = Oi
	mz = Oj
	mA = Ok
	mB = be
	mC = am
	goto M
fY:
	Od = 0
	Oe = N8
	Of = N9
	Og = Oa
	Oh = Ob
	Oi = Od
	Oj = Od
	Ok = Oc
	goto fX
fZ:
	tf = 0
	N8 = tf
	N9 = N7
	Oa = tf
	Ob = tf
	Oc = sM
	goto fY
bC:
	N6 = 0
	Qv = aQ
	Qw = s8
	Qx = s9
	Qy = N6
	Qz = ta
	QA = tb
	QB = tc
	QC = td
	QD = N6
	QE = te
	QF = be
	QG = am
	goto fN
bD:
	N5 = 0
	s8 = s3
	s9 = s4
	ta = s5
	tb = s6
	tc = N5
	td = N5
	te = s7
	goto bC
bE:
	s3 = sZ
	s4 = s0
	s5 = s1
	s6 = 0
	s7 = s2
	goto bD
f0:
	N4 = 0
	sZ = N4
	s0 = N2
	s1 = N4
	s2 = N3
	goto bE
f1:
	MX = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if MW != 0 {
		goto og
	}
	alu = m.G1
	MY = *(*int32)(unsafe.Add(a, uint32(alu)+uint32(_consts[80])))
	MZ = *(*int32)(unsafe.Add(a, uint32(MX)+76))
	if MZ == 0 {
		goto oh
	}
	alv = m.G11
	alw = m.T0[MZ].(func(*base.Module, int32, int32, int32) int32)(m, aQ, MY, alv)
	a = m.M
	M0 = alw
oi:
	M1 = 0
	if M1 <= M0 {
		goto bF
	}
	N2 = 510
	N3 = M1
	goto f0
oj:
	Fn2148(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	a7 = LE
	bo = u
	bp = ch
	goto n
ok:
	Fn2148(m, ar)
	a = m.M
	MM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = MM
	ali = m.G1
	MN = *(*int32)(unsafe.Add(a, uint32(ali)+uint32(_consts[81])))
	alj = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	MO = *(*int32)(unsafe.Add(a, uint32(alj)+76))
	if MO == MM {
		goto ol
	}
	alk = m.T0[MO].(func(*base.Module, int32, int32, int32) int32)(m, aQ, MN, w)
	a = m.M
	MP = alk
om:
	MQ = 0
	if MQ <= MP {
		goto on
	}
	mo = aQ
	mp = 507
	mq = MQ
	mr = be
	goto N
f2:
	sL = 0
	QU = MH
	QV = MI
	QW = sL
	QX = MJ
	QY = MK
	QZ = sL
	Q0 = sL
	Q1 = ML
	goto fL
bG:
	MG = 0
	MH = MG
	MI = sI
	MJ = sJ
	MK = MG
	ML = sK
	goto f2
J:
	sv = *(*int32)(unsafe.Add(a, uint32(b)+284))
	KO = *(*int32)(unsafe.Add(a, uint32(sv)))
	if 1073741823 < KO {
		goto f3
	}
	KP = KO + -1
	*(*int32)(unsafe.Add(a, uint32(sv))) = KP
	if KP != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, sv)
	a = m.M
f3:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cf
	aj6 = m.G1
	aj7 = *(*int32)(unsafe.Add(a, uint32(aj6)+uint32(_consts[63])))
	f2 = Fn2163(m, aj7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f2
	if f2 != 0 {
		goto oo
	}
	sI = 465
	sJ = cf
	sK = u
	goto bG
n2:
	KM = m.T0[lN].(func(*base.Module, int32) int32)(m, ii)
	a = m.M
	if KM != 0 {
		a4 = KM
		d1 = bt
		goto n4
	}
	KN = m.Env.PyErr_Occurred(m)
	a = m.M
	if KN == 0 {
		goto J
	}
	aj3 = m.G27
	aj4 = *(*int32)(unsafe.Add(a, uint32(aj3)))
	aj5 = Fn2193(m, KN, aj4)
	a = m.M
	if aj5 != 0 {
		goto op
	}
	sI = 437
	sJ = eH
	sK = u
	goto bG
fI:
	*(*int32)(unsafe.Add(a, uint32(st))) = KL + 1
	su = st
	goto fJ
n3:
	if KI <= bt {
		goto J
	}
	ss = *(*int32)(unsafe.Add(a, uint32(ii+bt<<2+16)))
	KK = *(*int32)(unsafe.Add(a, uint32(ss)))
	if 1073741823 < KK {
		su = ss
		goto fJ
	}
	st = ss
	KL = KK
	goto fI
op:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
oo:
	KQ = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < KQ {
		goto f4
	}
	KR = KQ + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = KR
	if KR != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if w != f2 {
		goto oq
	}
	lO = 0
	KS = 466
	KT = m.Env.PySequence_Contains(m, x, c)
	a = m.M
	if lO <= KT {
		goto or
	}
	sw = 0
	Op = sw
	Oq = KS
	Or = sw
	Os = sw
	Ot = lO
	Ou = u
	goto fV
oq:
	il = 494
	ci = 0
	akA = m.Env.PyObject_IsInstance(m, w, d)
	a = m.M
	switch akA + 1 {
	case 0:
		v = b
		y = aE
		z = a1
		A = i
		l = ci
		B = il
		n = aS
		C = t
		o = ci
		D = d
		p = cf
		q = ci
		r = ci
		s = ci
		E = aM
		F = ci
		G = ci
		H = ci
		I = ci
		J = au
		K = u
		L = am
		N = ar
		O = a2
		P = a3
		Q = w
		R = aZ
		S = a0
		T = ak
		U = h
		V = k
		W = c
		X = ay
		Y = aL
		Z = aK
		aa = aw
		ab = ci
		ac = aF
		ad = al
		ae = x
		af = j
		ag = g
		ah = e
		ai = f
		goto a
	case 1:
		be = u
		goto bH
	default:
	}
	akB = m.G1
	akC = *(*int32)(unsafe.Add(a, uint32(akB)+uint32(_consts[82])))
	cN = Fn2163(m, akC)
	a = m.M
	if cN != 0 {
		goto os
	}
	LQ = 0
	Ol = LQ
	Om = il
	On = LQ
	Oo = u
	goto fW
or:
	if KT == 1 {
		goto ot
	}
	ij = 0
	KU = m.Env.PyDict_Contains(m, g, c)
	a = m.M
	if KU < ij {
		gc = KS
		gd = ij
		goto m
	}
	if KU != 0 {
		goto ou
	}
ot:
	KV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < KV {
		goto ov
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = KV + 1
ov:
	KW = 472
	aj8 = m.G1
	aj9 = *(*int32)(unsafe.Add(a, uint32(aj8)+uint32(_consts[83])))
	dF = Fn2163(m, aj9)
	a = m.M
	if dF != 0 {
		goto ow
	}
	KX = 0
	Q2 = KX
	Q3 = KX
	goto fK
ou:
	Lh = 480
	cg = Fn2317(m, g, c)
	a = m.M
	if cg == 0 {
		gc = Lh
		gd = ij
		goto m
	}
	Li = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < Li {
		goto ox
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = Li + 1
ox:
	Lj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Lj
	akq = m.G1
	akr = *(*int32)(unsafe.Add(a, uint32(akq)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cg
	Lk = m.Env.PyObject_VectorcallMethod(m, akr, b+192, int32(-2147483647), Lj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Lk
	Ll = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < Ll {
		ch = Lk
		goto oy
	}
	sy = Ll + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = sy
	if sy != 0 {
		Ln = sy
		goto oz
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	Lm = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < Lm {
		goto f5
	}
	Ln = Lm
oz:
	Lo = Ln + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = Lo
	if Lo != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
f5:
	aks = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ch = aks
oy:
	if ch == 0 {
		gc = Lh
		gd = ij
		goto m
	}
	Fn2148(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if C9 != 0 {
		Lr = qe
		goto f6
	}
	Lp = 0
	Lq = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if Lp <= Lq {
		Lr = Lq
		goto f6
	}
	ik = 0
	LI = ik
	LJ = 486
	LK = Lp
	LL = ik
	LM = ik
	LN = ik
	LO = ik
oA:
	lR = 0
	dM = LI
	dN = LJ
	dO = LK
	dP = LL
	dQ = LM
	dR = LN
	dS = LO
	dT = lR
	dU = lR
	dV = lR
	dW = lR
	dX = au
	dY = u
	dZ = ch
	d0 = ar
	goto e
ow:
	aka = m.G1
	KY = *(*int32)(unsafe.Add(a, uint32(aka)+uint32(_consts[85])))
	akb = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	KZ = *(*int32)(unsafe.Add(a, uint32(akb)+72))
	if KZ == 0 {
		goto oB
	}
	akc = m.T0[KZ].(func(*base.Module, int32, int32) int32)(m, dF, KY)
	a = m.M
	eI = akc
oC:
	if eI != 0 {
		goto oD
	}
	Q2 = dF
	Q3 = 0
	goto fK
oB:
	akd = m.Env.PyObject_GetAttr(m, dF, KY)
	a = m.M
	eI = akd
	goto oC
oD:
	K0 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < K0 {
		goto f7
	}
	K1 = K0 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = K1
	if K1 != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	ake = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(ake)+uint32(_consts[86])))
	if eJ != 0 {
		goto oE
	}
	K8 = d
	K9 = eI
oF:
	sx = 0
	QU = sx
	QV = KW
	QW = K8
	QX = sx
	QY = K9
	QZ = lO
	Q0 = sx
	Q1 = u
	goto fL
oG:
	Fn2148(m, ar)
	a = m.M
	La = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = La
	aki = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(aki)+uint32(_consts[87])))
	akj = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	Lc = *(*int32)(unsafe.Add(a, uint32(akj)+76))
	if Lc == La {
		goto oH
	}
	akk = m.T0[Lc].(func(*base.Module, int32, int32, int32) int32)(m, bB, Lb, k)
	a = m.M
	Ld = akk
oI:
	Le = 0
	if Le <= Ld {
		goto oJ
	}
	mo = bB
	mp = 473
	mq = Le
	mr = u
	goto N
oE:
	K2 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < K2 {
		goto oK
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = K2 + 1
oK:
	akf = m.G1
	akg = *(*int32)(unsafe.Add(a, uint32(akf)+uint32(_consts[88])))
	akh = m.Env.PyObject_VectorcallMethod(m, akg, b+192, int32(-2147483646), eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = akh
	Fn2148(m, d)
	a = m.M
	K3 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < K3 {
		goto f8
	}
	K4 = K3 + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = K4
	if K4 != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
f8:
	K5 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < K5 {
		goto f9
	}
	K6 = K5 + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = K6
	if K6 != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
f9:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bB != 0 {
		goto oG
	}
	K7 = 0
	K8 = K7
	K9 = K7
	goto oF
oH:
	akl = m.Env.PyObject_SetAttr(m, bB, Lb, k)
	a = m.M
	Ld = akl
	goto oI
oJ:
	akm = m.G12
	if h == akm {
		goto ga
	}
	akn = m.G11
	if h == akn {
		goto ga
	}
	ako = m.G5
	if h != ako {
		goto oL
	}
ga:
	akp = m.G12
	Ow = base.B2i32(h == akp)
	goto fU
oL:
	Lf = 0
	Lg = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if Lf <= Lg {
		Ow = Lg
		goto fU
	}
	mo = bB
	mp = 474
	mq = Lf
	mr = u
	goto N
oM:
	LP = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < LP {
		goto oN
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = LP + 1
oN:
	Fn2148(m, ar)
	a = m.M
	a7 = ch
	bo = u
	bp = ch
	goto n
f6:
	if Lr == 0 {
		goto oM
	}
	Ls = 487
	akt = m.G1
	aku = *(*int32)(unsafe.Add(a, uint32(akt)+uint32(_consts[89])))
	dG = Fn2163(m, aku)
	a = m.M
	if dG == 0 {
		cM = 0
		dM = cM
		dN = Ls
		dO = cM
		dP = cM
		dQ = cM
		dR = cM
		dS = cM
		dT = cM
		dU = cM
		dV = ij
		dW = cM
		dX = au
		dY = u
		dZ = ch
		d0 = ar
		goto e
	}
	akv = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	akw = m.G22
	if akv == akw {
		goto oO
	}
	f3 = dG
	lP = 0
	Lx = -2147483647
	Ly = gF
oP:
	akx = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = akx
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lP
	aky = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(aky)+uint32(_consts[90])))
	if eK != 0 {
		goto oQ
	}
	LG = f3
	LH = lP
oR:
	lQ = 0
	LI = LG
	LJ = Ls
	LK = lQ
	LL = lQ
	LM = LH
	LN = lQ
	LO = lQ
	goto oA
oO:
	sz = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	sA = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	Lt = *(*int32)(unsafe.Add(a, uint32(sA)))
	if 1073741823 < Lt {
		goto oS
	}
	*(*int32)(unsafe.Add(a, uint32(sA))) = Lt + 1
oS:
	Lu = *(*int32)(unsafe.Add(a, uint32(sz)))
	if 1073741823 < Lu {
		goto oT
	}
	*(*int32)(unsafe.Add(a, uint32(sz))) = Lu + 1
oT:
	Lv = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Lv {
		goto gb
	}
	Lw = Lv + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Lw
	if Lw != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
gb:
	f3 = sz
	lP = sA
	Lx = 2
	Ly = b + 192
	goto oP
oQ:
	Lz = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < Lz {
		goto oU
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = Lz + 1
oU:
	akz = m.Env.PyObject_Vectorcall(m, f3, Ly, Lx, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = akz
	Fn2148(m, lP)
	a = m.M
	LA = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < LA {
		goto gc
	}
	LB = LA + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = LB
	if LB != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
gc:
	LC = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < LC {
		goto gd
	}
	LD = LC + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = LD
	if LD != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
gd:
	LE = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if LE != 0 {
		goto oj
	}
	LF = 0
	LG = LF
	LH = LF
	goto oR
bH:
	Mw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Mw {
		goto oV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Mw + 1
oV:
	lW = 504
	ak8 = m.G1
	ak9 = *(*int32)(unsafe.Add(a, uint32(ak8)+uint32(_consts[83])))
	dH = Fn2163(m, ak9)
	a = m.M
	if dH != 0 {
		goto oW
	}
	Ol = 0
	Om = lW
	On = d
	Oo = be
	goto fW
os:
	akD = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(akD)+uint32(_consts[91])))
	akE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	LS = *(*int32)(unsafe.Add(a, uint32(akE)+72))
	if LS == 0 {
		goto oX
	}
	akF = m.T0[LS].(func(*base.Module, int32, int32) int32)(m, w, LR)
	a = m.M
	f4 = akF
oY:
	if f4 != 0 {
		goto oZ
	}
	lS = 0
	mT = lS
	mU = il
	mV = cN
	mW = cf
	mX = lS
	mY = lS
	mZ = lS
	m0 = u
	goto K
oX:
	akG = m.Env.PyObject_GetAttr(m, w, LR)
	a = m.M
	f4 = akG
	goto oY
oZ:
	akH = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	akI = m.G22
	if akH == akI {
		goto o0
	}
	im = cN
	sD = 0
	LX = -2147483647
	LY = a8
o1:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = sD
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f4
	akJ = Fn2168(m, im, LY, LX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = akJ
	Fn2148(m, sD)
	a = m.M
	LZ = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < LZ {
		goto ge
	}
	L0 = LZ + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = L0
	if L0 != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
ge:
	L6 = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < L6 {
		goto gf
	}
	L7 = L6 + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = L7
	if L7 != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
gf:
	lT = 0
	eL = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if eL == lT {
		gc = il
		gd = lT
		goto m
	}
	akK = m.G12
	if eL == akK {
		goto gg
	}
	akL = m.G11
	if eL == akL {
		goto gg
	}
	akM = m.G5
	if eL != akM {
		goto o2
	}
gg:
	akN = m.G12
	lU = eL
	Ma = base.B2i32(eL != akN)
o3:
	Mb = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < Mb {
		goto gh
	}
	Mc = Mb + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = Mc
	if Mc != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, lU)
	a = m.M
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if Ma != 0 {
		be = u
		goto bH
	}
	akP = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(akP)+uint32(_consts[91])))
	akQ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Me = *(*int32)(unsafe.Add(a, uint32(akQ)+72))
	if Me == 0 {
		goto o4
	}
	akR = m.T0[Me].(func(*base.Module, int32, int32) int32)(m, w, Md)
	a = m.M
	bW = akR
o5:
	Mf = 500
	if bW == 0 {
		gc = Mf
		gd = lT
		goto m
	}
	Mg = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Mg {
		goto o6
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = Mg + 1
o6:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l0
	akT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = akT
	akU = m.G1
	akV = *(*int32)(unsafe.Add(a, uint32(akU)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bW
	Mh = m.Env.PyObject_VectorcallMethod(m, akV, b+192, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Mh
	Mi = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Mi {
		cO = Mh
		goto o7
	}
	sE = Mi + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = sE
	if sE != 0 {
		Mk = sE
		goto o8
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	Mj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Mj {
		goto gi
	}
	Mk = Mj
o8:
	Ml = Mk + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = Ml
	if Ml != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
gi:
	akW = *(*int32)(unsafe.Add(a, uint32(b)+284))
	cO = akW
o7:
	if cO == 0 {
		gc = Mf
		gd = lT
		goto m
	}
	Fn2148(m, u)
	a = m.M
	Mm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Mm
	akX = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(akX)+uint32(_consts[91])))
	akY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Mo = *(*int32)(unsafe.Add(a, uint32(akY)+76))
	if Mo == Mm {
		goto o9
	}
	akZ = m.T0[Mo].(func(*base.Module, int32, int32, int32) int32)(m, w, Mn, cO)
	a = m.M
	Mp = akZ
pa:
	sF = 0
	if sF <= Mp {
		goto pb
	}
	cP = 0
	dM = cP
	dN = 501
	dO = sF
	dP = cP
	dQ = cP
	dR = cP
	dS = cP
	dT = cP
	dU = cP
	dV = cP
	dW = cP
	dX = au
	dY = cO
	dZ = am
	d0 = ar
	goto e
o0:
	sB = *(*int32)(unsafe.Add(a, uint32(cN)+8))
	sC = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	LT = *(*int32)(unsafe.Add(a, uint32(sC)))
	if 1073741823 < LT {
		goto pc
	}
	*(*int32)(unsafe.Add(a, uint32(sC))) = LT + 1
pc:
	LU = *(*int32)(unsafe.Add(a, uint32(sB)))
	if 1073741823 < LU {
		goto pd
	}
	*(*int32)(unsafe.Add(a, uint32(sB))) = LU + 1
pd:
	LV = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < LV {
		goto gj
	}
	LW = LV + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = LW
	if LW != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
gj:
	im = sB
	sD = sC
	LX = 2
	LY = b + 192
	goto o1
o2:
	L8 = 0
	L9 = m.Env.PyObject_IsTrue(m, eL)
	a = m.M
	if !(L8 <= L9) {
		cj = 0
		v = b
		y = aE
		z = a1
		A = i
		l = cj
		B = il
		n = aS
		C = t
		o = cj
		D = d
		p = cj
		q = cj
		r = cj
		s = cj
		E = aM
		F = cj
		G = cj
		H = cj
		I = cj
		J = au
		K = u
		L = am
		N = ar
		O = a2
		P = a3
		Q = w
		R = aZ
		S = a0
		T = ak
		U = h
		V = k
		W = c
		X = ay
		Y = aL
		Z = aK
		aa = aw
		ab = L8
		ac = aF
		ad = al
		ae = x
		af = j
		ag = g
		ah = e
		ai = f
		goto a
	}
	akO = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lU = akO
	Ma = base.B2i32(L9 == 0)
	goto o3
o4:
	akS = m.Env.PyObject_GetAttr(m, w, Md)
	a = m.M
	bW = akS
	goto o5
o9:
	ak0 = m.Env.PyObject_SetAttr(m, w, Mn, cO)
	a = m.M
	Mp = ak0
	goto pa
pb:
	ak1 = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(ak1)+uint32(_consts[93])))
	ak2 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Mr = *(*int32)(unsafe.Add(a, uint32(ak2)+72))
	if Mr == 0 {
		goto pe
	}
	ak3 = m.T0[Mr].(func(*base.Module, int32, int32) int32)(m, w, Mq)
	a = m.M
	lV = ak3
pf:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = lV
	Ms = 502
	if lV != 0 {
		goto pg
	}
	cQ = 0
	dM = cQ
	dN = Ms
	dO = sF
	dP = cQ
	dQ = cQ
	dR = cQ
	dS = cQ
	dT = cQ
	dU = cQ
	dV = cQ
	dW = cQ
	dX = au
	dY = cO
	dZ = am
	d0 = ar
	goto e
pe:
	ak4 = m.Env.PyObject_GetAttr(m, w, Mq)
	a = m.M
	lV = ak4
	goto pf
pg:
	Mt = 0
	ak5 = m.G1
	ak6 = *(*int32)(unsafe.Add(a, uint32(ak5)+uint32(_consts[91])))
	ak7 = m.Env.PyObject_SetItem(m, lV, ak6, cO)
	a = m.M
	if !(Mt <= ak7) {
		ck = 0
		v = b
		y = aE
		z = a1
		A = i
		l = ck
		B = Ms
		n = aS
		C = t
		o = ck
		D = d
		p = ck
		q = ck
		r = ck
		s = ck
		E = aM
		F = ck
		G = ck
		H = ck
		I = ck
		J = au
		K = cO
		L = am
		N = ar
		O = a2
		P = a3
		Q = w
		R = aZ
		S = a0
		T = ak
		U = h
		V = k
		W = c
		X = ay
		Y = aL
		Z = aK
		aa = aw
		ab = Mt
		ac = aF
		ad = al
		ae = x
		af = j
		ag = g
		ah = e
		ai = f
		goto a
	}
	sG = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Mu = *(*int32)(unsafe.Add(a, uint32(sG)))
	if 1073741823 < Mu {
		goto gk
	}
	Mv = Mu + -1
	*(*int32)(unsafe.Add(a, uint32(sG))) = Mv
	if Mv != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, sG)
	a = m.M
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	be = cO
	goto bH
oW:
	ala = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(ala)+uint32(_consts[85])))
	alb = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	My = *(*int32)(unsafe.Add(a, uint32(alb)+72))
	if My == 0 {
		goto ph
	}
	alc = m.T0[My].(func(*base.Module, int32, int32) int32)(m, dH, Mx)
	a = m.M
	eM = alc
pi:
	if eM != 0 {
		goto pj
	}
	sH = 0
	mT = sH
	mU = lW
	mV = dH
	mW = cf
	mX = d
	mY = sH
	mZ = sH
	m0 = be
	goto K
ph:
	ald = m.Env.PyObject_GetAttr(m, dH, Mx)
	a = m.M
	eM = ald
	goto pi
pj:
	Mz = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < Mz {
		goto gl
	}
	MA = Mz + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = MA
	if MA != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	ale = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(ale)+uint32(_consts[86])))
	if eN == 0 {
		MH = eM
		MI = lW
		MJ = cf
		MK = d
		ML = be
		goto f2
	}
	MB = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < MB {
		goto pk
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = MB + 1
pk:
	alf = m.G1
	alg = *(*int32)(unsafe.Add(a, uint32(alf)+uint32(_consts[94])))
	alh = m.Env.PyObject_VectorcallMethod(m, alg, b+192, int32(-2147483645), eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = alh
	Fn2148(m, d)
	a = m.M
	MC = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < MC {
		goto gm
	}
	MD = MC + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = MD
	if MD != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
gm:
	ME = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < ME {
		goto gn
	}
	MF = ME + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = MF
	if MF != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
gn:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if aQ != 0 {
		goto ok
	}
	sI = lW
	sJ = cf
	sK = be
	goto bG
ol:
	all = m.Env.PyObject_SetAttr(m, aQ, MN, w)
	a = m.M
	MP = all
	goto om
on:
	alm = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(alm)+uint32(_consts[87])))
	aln = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	MS = *(*int32)(unsafe.Add(a, uint32(aln)+76))
	if MS == 0 {
		goto pl
	}
	alo = m.T0[MS].(func(*base.Module, int32, int32, int32) int32)(m, aQ, MR, k)
	a = m.M
	MT = alo
pm:
	sM = 0
	if sM <= MT {
		goto pn
	}
	N7 = 508
	goto fZ
pl:
	alp = m.Env.PyObject_SetAttr(m, aQ, MR, k)
	a = m.M
	MT = alp
	goto pm
pn:
	alq = m.G12
	if h == alq {
		goto gp
	}
	alr = m.G11
	if h == alr {
		goto gp
	}
	als = m.G5
	if h != als {
		goto po
	}
gp:
	alt = m.G12
	MW = base.B2i32(h == alt)
	goto f1
po:
	MU = 0
	MV = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if MU <= MV {
		MW = MV
		goto f1
	}
	N2 = 509
	N3 = MU
	goto f0
gq:
	N1 = 0
	sZ = N1
	s0 = N0
	s1 = N1
	s2 = cR
	goto bE
gr:
	cm = 0
	PP = aQ
	PQ = cm
	PR = NY
	PS = cm
	PT = cm
	PU = cm
	PV = cm
	PW = cm
	PX = cm
	PY = cm
	PZ = cm
	P0 = cm
	P1 = au
	P2 = be
	P3 = am
	P4 = NZ
	goto fS
gs:
	NX = 0
	s3 = NX
	s4 = 513
	s5 = NX
	s6 = bk
	s7 = cR
	goto bD
gt:
	s3 = bX
	s4 = 513
	s5 = 0
	s6 = bk
	s7 = cR
	goto bD
gu:
	ma = m.G1
	amj = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = amj
	amk = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = amk
	aml = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aml
	amm = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = amm
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bX
	Np = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cl
	Nq = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l9
	mb = 7
	amn = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	amo = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	amp = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	sR = 25
	sS = 31
	sT = 2
	Nr = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	eP = Fn2286(m, b+224, mb, amn+amo+amp+280, Nq<<(uint(sR)%32)>>(uint(sS)%32)+int32(uint32(Nq)>>(uint(sT)%32))&mb|(Np<<(uint(sR)%32)>>(uint(sS)%32)+int32(uint32(Np)>>(uint(sT)%32))&mb)|(Nr<<(uint(sR)%32)>>(uint(sS)%32)+int32(uint32(Nr)>>(uint(sT)%32))&mb))
	a = m.M
	if eP != 0 {
		goto pp
	}
	Ns = 0
	s8 = bX
	s9 = 513
	ta = Ns
	tb = bk
	tc = Ns
	td = cl
	te = cR
	goto bC
bF:
	f6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2321(m, f6, b+280, b+220, b+216)
	a = m.M
	al4 = m.Env.PyObject_DelAttr(m, l0, c)
	a = m.M
	if al4 != -1 {
		goto pq
	}
	al5 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn2148(m, al5)
	a = m.M
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cS
	Fn2148(m, cS)
	a = m.M
	Fn2148(m, cS)
	a = m.M
	al6 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn2148(m, al6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cS
	Fn2148(m, cS)
	a = m.M
	Fn2148(m, cS)
	a = m.M
	Fn2148(m, cS)
	a = m.M
	Fn2148(m, cS)
	a = m.M
	al7 = m.G4
	al8 = *(*int32)(unsafe.Add(a, uint32(al7)))
	al9 = Fn2322(m, f6, al8)
	a = m.M
	if al9 == cS {
		goto pr
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(f6)+88))
	Nm = 0
	*(*int32)(unsafe.Add(a, uint32(f6)+88)) = Nm
	if l8 == Nm {
		goto bI
	}
	Nn = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < Nn {
		goto bI
	}
	No = Nn + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = No
	if No != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
bI:
	ama = *(*int32)(unsafe.Add(a, uint32(b)+280))
	amb = *(*int32)(unsafe.Add(a, uint32(b)+220))
	amc = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn2323(m, f6, ama, amb, amc)
	a = m.M
	a7 = aQ
	bo = be
	bp = am
	goto n
og:
	alz = m.G1
	M2 = *(*int32)(unsafe.Add(a, uint32(alz)+uint32(_consts[99])))
	M3 = *(*int32)(unsafe.Add(a, uint32(MX)+72))
	if M3 == 0 {
		goto ps
	}
	alA = m.T0[M3].(func(*base.Module, int32, int32) int32)(m, aQ, M2)
	a = m.M
	lX = alA
pt:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = lX
	lY = 511
	if lX != 0 {
		goto pu
	}
	f5 = 0
	ms = aQ
	mt = f5
	mu = lY
	mv = f5
	mw = f5
	mx = f5
	my = f5
	mz = f5
	mA = sM
	mB = be
	mC = am
	goto M
oh:
	alx = m.G11
	aly = m.Env.PyObject_SetAttr(m, aQ, MY, alx)
	a = m.M
	M0 = aly
	goto oi
ps:
	alB = m.Env.PyObject_GetAttr(m, aQ, M2)
	a = m.M
	lX = alB
	goto pt
pu:
	M4 = 0
	alC = m.G1
	alD = *(*int32)(unsafe.Add(a, uint32(alC)+uint32(_consts[100])))
	M5 = m.Env.PySequence_Contains(m, lX, alD)
	a = m.M
	if !(M4 <= M5) {
		dI = 0
		QH = aQ
		QI = dI
		QJ = lY
		QK = dI
		QL = dI
		QM = dI
		QN = dI
		QO = dI
		QP = dI
		QQ = dI
		QR = M4
		QS = be
		QT = am
		goto fM
	}
	sN = *(*int32)(unsafe.Add(a, uint32(b)+284))
	M6 = *(*int32)(unsafe.Add(a, uint32(sN)))
	if 1073741823 < M6 {
		goto gv
	}
	M7 = M6 + -1
	*(*int32)(unsafe.Add(a, uint32(sN))) = M7
	if M7 != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, sN)
	a = m.M
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if M5 != 1 {
		goto bF
	}
	M8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < M8 {
		goto pv
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = M8 + 1
pv:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aQ
	alE = m.G1
	alF = *(*int32)(unsafe.Add(a, uint32(alE)+uint32(_consts[101])))
	alG = m.Env.PyObject_VectorcallMethod(m, alF, b+192, int32(-2147483647), cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = alG
	Fn2148(m, aQ)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if eO == cR {
		N0 = lY
		goto gq
	}
	alH = m.G12
	if eO == alH {
		goto gw
	}
	alI = m.G11
	if eO == alI {
		goto gw
	}
	alJ = m.G5
	if eO != alJ {
		goto pw
	}
gw:
	alK = m.G12
	lZ = eO
	Nb = base.B2i32(eO != alK)
px:
	Nc = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < Nc {
		goto gx
	}
	Nd = Nc + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = Nd
	if Nd != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
gx:
	Ne = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Ne
	if Nb == Ne {
		goto bF
	}
	sO = 512
	alM = m.G1
	alN = *(*int32)(unsafe.Add(a, uint32(alM)+uint32(_consts[102])))
	dJ = Fn2163(m, alN)
	a = m.M
	if dJ == 0 {
		N0 = sO
		goto gq
	}
	alO = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(alO)+uint32(_consts[103])))
	alP = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	Ng = *(*int32)(unsafe.Add(a, uint32(alP)+72))
	if Ng == 0 {
		goto py
	}
	alQ = m.T0[Ng].(func(*base.Module, int32, int32) int32)(m, dJ, Nf)
	a = m.M
	bk = alQ
pz:
	if bk != 0 {
		goto pA
	}
	sZ = dJ
	s0 = sO
	s1 = 0
	s2 = cR
	goto bE
pw:
	M9 = 0
	Na = m.Env.PyObject_IsTrue(m, eO)
	a = m.M
	if Na < M9 {
		NY = lY
		NZ = M9
		goto gr
	}
	alL = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lZ = alL
	Nb = base.B2i32(Na == 0)
	goto px
py:
	alR = m.Env.PyObject_GetAttr(m, dJ, Nf)
	a = m.M
	bk = alR
	goto pz
pA:
	Nh = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < Nh {
		goto gy
	}
	Ni = Nh + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = Ni
	if Ni != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
gy:
	alS = m.G1
	l5 = m.Env.PyObject_Repr(m, c)
	a = m.M
	if l5 == 0 {
		goto gs
	}
	alT = *(*int32)(unsafe.Add(a, uint32(alS)+uint32(_consts[31])))
	alU = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	alV = m.G25
	if alU == alV {
		bX = l5
		goto pB
	}
	Nj = Fn2287(m, l5, alT)
	a = m.M
	if Nj == 0 {
		goto gs
	}
	bX = Nj
pB:
	alW = m.G1
	l6 = m.Env.PyObject_Repr(m, c)
	a = m.M
	if l6 == 0 {
		goto gt
	}
	alX = *(*int32)(unsafe.Add(a, uint32(alW)+uint32(_consts[31])))
	alY = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	alZ = m.G25
	if alY == alZ {
		cl = l6
		goto pC
	}
	Nk = Fn2287(m, l6, alX)
	a = m.M
	if Nk == 0 {
		goto gt
	}
	cl = Nk
pC:
	al0 = m.G1
	in = m.Env.PyObject_Repr(m, c)
	a = m.M
	if in == 0 {
		l7 = 0
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = l7
		Oe = bX
		Of = 515
		Og = l7
		Oh = bk
		Oi = l7
		Oj = cl
		Ok = l7
		goto fX
	}
	al1 = *(*int32)(unsafe.Add(a, uint32(al0)+uint32(_consts[31])))
	al2 = *(*int32)(unsafe.Add(a, uint32(in)+4))
	al3 = m.G25
	if al2 == al3 {
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = in
		l9 = in
		goto gu
	}
	sP = Fn2287(m, in, al1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = sP
	if sP != 0 {
		l9 = sP
		goto gu
	}
	Nl = 0
	s8 = bX
	s9 = 515
	ta = Nl
	tb = bk
	tc = Nl
	td = cl
	te = cR
	goto bC
pq:
	amg = *(*int32)(unsafe.Add(a, uint32(b)+280))
	Fn2148(m, amg)
	a = m.M
	sQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = sQ
	amh = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn2148(m, amh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = sQ
	ami = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn2148(m, ami)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = sQ
	a7 = aQ
	bo = be
	bp = am
	goto n
pr:
	amd = *(*int32)(unsafe.Add(a, uint32(b)+280))
	ame = *(*int32)(unsafe.Add(a, uint32(b)+220))
	amf = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn2323(m, f6, amd, ame, amf)
	a = m.M
	N7 = 527
	goto fZ
pp:
	Nt = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Nt {
		goto gz
	}
	Nu = Nt + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Nu
	if Nu != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
gz:
	Nv = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < Nv {
		goto gA
	}
	Nw = Nv + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = Nw
	if Nw != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
gA:
	sU = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Nx = *(*int32)(unsafe.Add(a, uint32(sU)))
	if 1073741823 < Nx {
		goto gB
	}
	Ny = Nx + -1
	*(*int32)(unsafe.Add(a, uint32(sU))) = Ny
	if Ny != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, sU)
	a = m.M
gB:
	Nz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Nz
	amq = m.G1
	amr = *(*int32)(unsafe.Add(a, uint32(amq)+uint32(_consts[104])))
	NA = Fn2163(m, amr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = NA
	if NA == 0 {
		N8 = 0
		N9 = 516
		Oa = eP
		Ob = bk
		Oc = Nz
		goto fY
	}
	ams = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	amt = m.G22
	if ams == amt {
		goto pD
	}
	mc = 0
	NF = -2147483647
	f7 = bk
	NG = gF
pE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mc
	amu = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = amu
	NH = m.G1
	amv = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = amv
	eQ = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[106])))
	if eQ != 0 {
		goto pF
	}
	NR = mc
	NS = f7
	NT = eP
pG:
	Qo = aQ
	Qp = 0
	Qq = sO
	Qr = NR
	Qs = NT
	Qt = NS
	Qu = be
	goto fO
pD:
	sV = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	sW = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	NB = *(*int32)(unsafe.Add(a, uint32(sW)))
	if 1073741823 < NB {
		goto pH
	}
	*(*int32)(unsafe.Add(a, uint32(sW))) = NB + 1
pH:
	NC = *(*int32)(unsafe.Add(a, uint32(sV)))
	if 1073741823 < NC {
		goto pI
	}
	*(*int32)(unsafe.Add(a, uint32(sV))) = NC + 1
pI:
	ND = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ND {
		goto gC
	}
	NE = ND + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = NE
	if NE != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
gC:
	mc = sW
	NF = 2
	f7 = sV
	NG = b + 192
	goto pE
pJ:
	NU = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < NU {
		goto gD
	}
	NV = NU + -1
	*(*int32)(unsafe.Add(a, uint32(md))) = NV
	if NV != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, md)
	a = m.M
gD:
	NW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = NW
	amx = m.Env.PySet_Add(m, ay, c)
	a = m.M
	if amx != -1 {
		as = a1
		aj = aM
		u = be
		ar = aQ
		az = a2
		aA = a3
		at = w
		aI = c
		aG = h
		aH = k
		goto b
	}
	NY = 520
	NZ = NW
	goto gr
pF:
	NI = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < NI {
		goto pK
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = NI + 1
pK:
	amw = m.Env.PyObject_Vectorcall(m, f7, NG, NF, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = amw
	Fn2148(m, mc)
	a = m.M
	NJ = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < NJ {
		goto gE
	}
	NK = NJ + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = NK
	if NK != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
gE:
	sX = *(*int32)(unsafe.Add(a, uint32(b)+272))
	NL = *(*int32)(unsafe.Add(a, uint32(sX)))
	if 1073741823 < NL {
		goto gF
	}
	NM = NL + -1
	*(*int32)(unsafe.Add(a, uint32(sX))) = NM
	if NM != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, sX)
	a = m.M
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	NN = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < NN {
		goto gG
	}
	NO = NN + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = NO
	if NO != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
gG:
	NP = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < NP {
		goto gH
	}
	NQ = NP + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = NQ
	if NQ != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
gH:
	md = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if md != 0 {
		goto pJ
	}
	sY = 0
	NR = sY
	NS = sY
	NT = sY
	goto pG
oe:
	amC = m.G11
	amD = m.Env.PyObject_SetAttr(m, bB, Ox, amC)
	a = m.M
	Oz = amD
	goto of
n6:
	amH = m.Env.PyObject_GetAttr(m, l0, OB)
	a = m.M
	f8 = amH
	goto n7
n9:
	amM = m.Env.PyObject_GetItem(m, f8, OE)
	a = m.M
	bu = amM
	goto oa
ob:
	amQ = m.Env.PyObject_GetAttr(m, bu, OI)
	a = m.M
	eR = amQ
	goto oc
od:
	OL = 0
	OM = m.Env.PySequence_Contains(m, eR, c)
	a = m.M
	if OL <= OM {
		goto pL
	}
	ON = 0
	tx = ON
	ty = OK
	tz = ON
	tA = eR
	tB = OL
gI:
	PH = 0
	PI = tx
	PJ = ty
	PK = tz
	PL = tA
	PM = PH
	PN = PH
	PO = tB
pM:
	it = 0
	PP = a7
	PQ = PI
	PR = PJ
	PS = it
	PT = PK
	PU = PL
	PV = PM
	PW = PN
	PX = it
	PY = it
	PZ = it
	P0 = it
	P1 = bu
	P2 = bo
	P3 = bp
	P4 = PO
	goto fS
pL:
	OO = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < OO {
		goto gJ
	}
	OP = OO + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = OP
	if OP != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
gJ:
	if OM != 1 {
		goto pN
	}
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = io
	amR = m.G1
	me = 536
	mf = m.Env.PyObject_Repr(m, c)
	a = m.M
	if mf == io {
		tv = me
		tw = io
		goto bJ
	}
	amS = *(*int32)(unsafe.Add(a, uint32(amR)+uint32(_consts[31])))
	amT = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	amU = m.G25
	if amT == amU {
		cT = mf
		goto pO
	}
	OQ = Fn2287(m, mf, amS)
	a = m.M
	if OQ == 0 {
		tv = me
		tw = io
		goto bJ
	}
	cT = OQ
pO:
	amV = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(amV)+uint32(_consts[59])))
	amW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	OS = *(*int32)(unsafe.Add(a, uint32(amW)+72))
	if OS == 0 {
		goto pP
	}
	amX = m.T0[OS].(func(*base.Module, int32, int32) int32)(m, l0, OR)
	a = m.M
	mg = amX
pQ:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mg
	if mg == 0 {
		goto bK
	}
	amZ = m.G1
	mh = m.Env.PyObject_Repr(m, mg)
	a = m.M
	if mh == 0 {
		goto bK
	}
	am0 = *(*int32)(unsafe.Add(a, uint32(amZ)+uint32(_consts[31])))
	am1 = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	am2 = m.G25
	if am1 == am2 {
		dK = mh
		goto pR
	}
	OT = Fn2287(m, mh, am0)
	a = m.M
	if OT == 0 {
		goto bK
	}
	dK = OT
pR:
	th = *(*int32)(unsafe.Add(a, uint32(b)+272))
	OU = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < OU {
		goto gK
	}
	OV = OU + -1
	*(*int32)(unsafe.Add(a, uint32(th))) = OV
	if OV != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, th)
	a = m.M
gK:
	OW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = OW
	ti = m.G1
	am3 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = am3
	am4 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = am4
	am5 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = am5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cT
	OX = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dK
	am6 = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	am7 = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	OY = *(*int32)(unsafe.Add(a, uint32(dK)+16))
	OZ = 25
	O0 = 31
	O1 = 2
	O2 = 7
	O3 = Fn2286(m, b+192, 5, am6+am7+118, OY<<(uint(OZ)%32)>>(uint(O0)%32)+int32(uint32(OY)>>(uint(O1)%32))&O2|(OX<<(uint(OZ)%32)>>(uint(O0)%32)+int32(uint32(OX)>>(uint(O1)%32))&O2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = O3
	if O3 != 0 {
		goto pS
	}
	tj = 0
	PI = tj
	PJ = me
	PK = dK
	PL = tj
	PM = tj
	PN = cT
	PO = OW
	goto pM
gL:
	mn = 0
	mD = a7
	mE = PA
	mF = PB
	mG = mn
	mH = PC
	mI = PD
	mJ = PE
	mK = PF
	mL = mn
	mM = mn
	mN = mn
	mO = PG
	mP = bu
	mQ = bo
	mR = bp
	goto L
bJ:
	is = 0
	PA = is
	PB = tv
	PC = is
	PD = is
	PE = is
	PF = is
	PG = tw
	goto gL
bK:
	mm = 0
	PA = mm
	PB = me
	PC = mm
	PD = mm
	PE = mm
	PF = cT
	PG = io
	goto gL
bL:
	ga = 0
	P5 = ga
	P6 = tt
	P7 = ga
	P8 = ga
	P9 = ga
	Qa = ga
	Qb = ga
	Qc = tu
	goto fR
pT:
	ane = m.G1
	Pg = *(*int32)(unsafe.Add(a, uint32(ane)+uint32(_consts[80])))
	anf = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Ph = *(*int32)(unsafe.Add(a, uint32(anf)+72))
	if Ph == 0 {
		goto pU
	}
	ang = m.T0[Ph].(func(*base.Module, int32, int32) int32)(m, a7, Pg)
	a = m.M
	bY = ang
pV:
	Pi = 541
	if bY == 0 {
		tt = Pi
		tu = tl
		goto bL
	}
	ani = m.G12
	if bY == ani {
		goto gM
	}
	anj = m.G11
	if bY == anj {
		goto gM
	}
	ank = m.G5
	if bY != ank {
		goto pW
	}
gM:
	anl = m.G12
	Pm = base.B2i32(bY == anl)
pX:
	Pn = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Pn {
		goto gN
	}
	Po = Pn + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Po
	if Po != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
gN:
	if Pm == 0 {
		as = a1
		aj = aM
		au = bu
		u = bo
		am = bp
		ar = a7
		az = a2
		aA = a3
		at = w
		aI = c
		aG = h
		aH = k
		goto b
	}
	Pp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Pp
	anm = m.G1
	ann = *(*int32)(unsafe.Add(a, uint32(anm)+uint32(_consts[109])))
	ir = Fn2163(m, ann)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ir
	Pq = 543
	if ir != 0 {
		goto pY
	}
	dL = 0
	Qe = dL
	Qf = Pq
	Qg = dL
	Qh = dL
	Qi = dL
	Qj = dL
	Qk = dL
	Ql = dL
	Qm = dL
	Qn = Pp
	goto fQ
gO:
	cU = 0
	mD = a7
	mE = cU
	mF = Pe
	mG = cU
	mH = cU
	mI = cU
	mJ = cU
	mK = cU
	mL = Pf
	mM = cU
	mN = cU
	mO = cU
	mP = bu
	mQ = bo
	mR = bp
	goto L
pN:
	tl = 0
	and = m.Env.PyDict_SetItem(m, aw, c, a7)
	a = m.M
	if tl <= and {
		goto pT
	}
	Pe = 539
	Pf = tl
	goto gO
pP:
	amY = m.Env.PyObject_GetAttr(m, l0, OR)
	a = m.M
	mg = amY
	goto pQ
pS:
	O4 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < O4 {
		goto gP
	}
	O5 = O4 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = O5
	if O5 != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
gP:
	O6 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < O6 {
		goto gQ
	}
	O7 = O6 + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = O7
	if O7 != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
gQ:
	am8 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = am8
	am9 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = am9
	ana = m.G13
	anb = *(*int32)(unsafe.Add(a, uint32(ana)))
	ip = Fn2168(m, anb, b+184, -2147483647)
	a = m.M
	anc = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn2148(m, anc)
	a = m.M
	O8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = O8
	tk = *(*int32)(unsafe.Add(a, uint32(b)+272))
	O9 = *(*int32)(unsafe.Add(a, uint32(tk)))
	if 1073741823 < O9 {
		goto gR
	}
	Pa = O9 + -1
	*(*int32)(unsafe.Add(a, uint32(tk))) = Pa
	if Pa != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, tk)
	a = m.M
gR:
	Pb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Pb
	mi = 535
	if ip == Pb {
		tv = mi
		tw = O8
		goto bJ
	}
	iq = 0
	Fn2204(m, ip, iq, iq)
	a = m.M
	Pc = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < Pc {
		tt = mi
		tu = iq
		goto bL
	}
	Pd = Pc + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = Pd
	if Pd != 0 {
		tt = mi
		tu = iq
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
	Pe = mi
	Pf = iq
	goto gO
pU:
	anh = m.Env.PyObject_GetAttr(m, a7, Pg)
	a = m.M
	bY = anh
	goto pV
pW:
	Pj = 0
	Pk = m.Env.PyObject_IsTrue(m, bY)
	a = m.M
	if Pj <= Pk {
		Pm = Pk
		goto pX
	}
	Pl = 0
	tx = Pl
	ty = Pi
	tz = Pl
	tA = bY
	tB = Pj
	goto gI
pY:
	ano = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	anp = m.G22
	if ano != anp {
		mj = -2147483645
		mk = gF
		goto bM
	}
	tm = *(*int32)(unsafe.Add(a, uint32(ir)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = tm
	tn = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	Pr = *(*int32)(unsafe.Add(a, uint32(tm)))
	if 1073741823 < Pr {
		goto pZ
	}
	*(*int32)(unsafe.Add(a, uint32(tm))) = Pr + 1
pZ:
	Ps = *(*int32)(unsafe.Add(a, uint32(tn)))
	if 1073741823 < Ps {
		goto p0
	}
	*(*int32)(unsafe.Add(a, uint32(tn))) = Ps + 1
p0:
	to = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = tn
	tp = 4
	tq = b + 192
	Pt = *(*int32)(unsafe.Add(a, uint32(to)))
	if 1073741823 < Pt {
		mj = tp
		mk = tq
		goto bM
	}
	Pu = Pt + -1
	*(*int32)(unsafe.Add(a, uint32(to))) = Pu
	if Pu != 0 {
		mj = tp
		mk = tq
		goto bM
	}
	m.Env.X_Py_Dealloc(m, to)
	a = m.M
	mj = tp
	mk = tq
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l1
	anq = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = anq
	anr = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ml = Fn2168(m, anr, mk, mj)
	a = m.M
	ans = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn2148(m, ans)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	tr = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Pv = *(*int32)(unsafe.Add(a, uint32(tr)))
	if 1073741823 < Pv {
		goto gS
	}
	Pw = Pv + -1
	*(*int32)(unsafe.Add(a, uint32(tr))) = Pw
	if Pw != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, tr)
	a = m.M
gS:
	Px = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Px
	if ml == 0 {
		ts = 0
		tx = ts
		ty = Pq
		tz = ts
		tA = ts
		tB = Px
		goto gI
	}
	Py = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < Py {
		as = a1
		aj = aM
		au = bu
		u = bo
		am = bp
		ar = a7
		az = a2
		aA = a3
		at = w
		aI = c
		aG = h
		aH = k
		goto b
	}
	Pz = Py + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = Pz
	if Pz != 0 {
		as = a1
		aj = aM
		au = bu
		u = bo
		am = bp
		ar = a7
		az = a2
		aA = a3
		at = w
		aI = c
		aG = h
		aH = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, ml)
	a = m.M
	as = a1
	aj = aM
	au = bu
	u = bo
	am = bp
	ar = a7
	az = a2
	aA = a3
	at = w
	aI = c
	aG = h
	aH = k
	goto b
n5:
	if Q7 == 0 {
		a1 = a4
		bt = d1
		goto i
	}
	tE = 445
	ge = m.Env.PyDict_New(m)
	a = m.M
	if ge == 0 {
		uG = a4
		uH = tE
		uI = iu
		uJ = aM
		uK = a2
		uL = a3
		uM = w
		goto bj
	}
	anu = m.G1
	anv = *(*int32)(unsafe.Add(a, uint32(anu)+uint32(_consts[110])))
	d2 = Fn2288(m, l0, anv, ge)
	a = m.M
	if d2 == 0 {
		gj = a4
		gk = tE
		gl = iu
		gm = ge
		gn = aM
		gp = a2
		gq = a3
		gr = w
		gs = ak
		goto l
	}
	Q8 = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < Q8 {
		goto gT
	}
	Q9 = Q8 + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = Q9
	if Q9 != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d2
	Ra = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < Ra {
		Rb = d2
		goto p1
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = Ra + 1
	anw = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Rb = anw
p1:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Rb
	Rc = m.G1
	anx = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = anx
	anz = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[26])))
	Rd = 0
	d3 = m.Env.PyObject_VectorcallMethod(m, anz, b+192, int32(-2147483646), Rd)
	a = m.M
	anA = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn2148(m, anA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Rd
	Re = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < Re {
		goto gU
	}
	Rf = Re + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = Rf
	if Rf != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
gU:
	if d3 == 0 {
		uG = a4
		uH = tE
		uI = iu
		uJ = aM
		uK = a2
		uL = a3
		uM = w
		goto bj
	}
	Fn2148(m, a3)
	a = m.M
	if a4 == d3 {
		a1 = a4
		bt = d1
		a3 = d3
		goto i
	}
	Rg = 0
	cW = m.Env.PySet_New(m, Rg)
	a = m.M
	if cW == 0 {
		t9 = 450
		goto bn
	}
	eS = 451
	anB = m.G1
	anC = *(*int32)(unsafe.Add(a, uint32(anB)+uint32(_consts[112])))
	d4 = Fn2163(m, anC)
	a = m.M
	if d4 == 0 {
		t9 = eS
		goto bn
	}
	anD = m.G1
	Rh = *(*int32)(unsafe.Add(a, uint32(anD)+uint32(_consts[113])))
	anE = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	Ri = *(*int32)(unsafe.Add(a, uint32(anE)+72))
	if Ri == 0 {
		goto p2
	}
	anF = m.T0[Ri].(func(*base.Module, int32, int32) int32)(m, d4, Rh)
	a = m.M
	cX = anF
p3:
	if cX != 0 {
		goto p4
	}
	S1 = d4
	S2 = eS
	S3 = 0
	goto d7
p2:
	anG = m.Env.PyObject_GetAttr(m, d4, Rh)
	a = m.M
	cX = anG
	goto p3
p4:
	Rj = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Rj {
		goto gV
	}
	Rk = Rj + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Rk
	if Rk != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
gV:
	anH = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	anI = m.G22
	if anH == anI {
		goto p5
	}
	iv = cX
	tH = 0
	Rp = a8
	Rq = -2147483647
p6:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = tH
	anJ = Fn2168(m, iv, Rp, Rq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = anJ
	Fn2148(m, tH)
	a = m.M
	Rr = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < Rr {
		goto gW
	}
	Rs = Rr + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = Rs
	if Rs != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
gW:
	iw = 0
	eT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if eT == iw {
		nq = iw
		goto O
	}
	anK = m.G12
	if eT == anK {
		goto gX
	}
	anL = m.G11
	if eT == anL {
		goto gX
	}
	anM = m.G5
	if eT != anM {
		goto p7
	}
gX:
	anN = m.G12
	m2 = eT
	Ru = base.B2i32(eT != anN)
p8:
	Rv = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < Rv {
		goto gY
	}
	Rw = Rv + -1
	*(*int32)(unsafe.Add(a, uint32(m2))) = Rw
	if Rw != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, m2)
	a = m.M
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	if Ru != 0 {
		goto p9
	}
	anP = m.G1
	anQ = *(*int32)(unsafe.Add(a, uint32(anP)+uint32(_consts[112])))
	d5 = Fn2163(m, anQ)
	a = m.M
	if d5 == 0 {
		nq = iw
		goto O
	}
	anR = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(anR)+uint32(_consts[6])))
	anS = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	Ry = *(*int32)(unsafe.Add(a, uint32(anS)+72))
	if Ry == 0 {
		goto qa
	}
	anT = m.T0[Ry].(func(*base.Module, int32, int32) int32)(m, d5, Rx)
	a = m.M
	cY = anT
qb:
	if cY != 0 {
		goto qc
	}
	SW = d5
	SX = iw
	goto d9
p5:
	tF = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	tG = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	Rl = *(*int32)(unsafe.Add(a, uint32(tG)))
	if 1073741823 < Rl {
		goto qd
	}
	*(*int32)(unsafe.Add(a, uint32(tG))) = Rl + 1
qd:
	Rm = *(*int32)(unsafe.Add(a, uint32(tF)))
	if 1073741823 < Rm {
		goto qe
	}
	*(*int32)(unsafe.Add(a, uint32(tF))) = Rm + 1
qe:
	Rn = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < Rn {
		goto gZ
	}
	Ro = Rn + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = Ro
	if Ro != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
gZ:
	iv = tF
	tH = tG
	Rp = b + 192
	Rq = 2
	goto p6
O:
	goto k4
p7:
	Rt = m.Env.PyObject_IsTrue(m, eT)
	a = m.M
	if Rt < 0 {
		t9 = eS
		goto bn
	}
	anO = *(*int32)(unsafe.Add(a, uint32(b)+272))
	m2 = anO
	Ru = base.B2i32(Rt == 0)
	goto p8
bN:
	RL = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	an1 = m.G37
	if RL == an1 {
		goto qf
	}
	an2 = m.G32
	if RL != an2 {
		goto qg
	}
qf:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bZ
	RM = 0
	RN = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < RN {
		iy = RM
		m5 = RM
		goto bO
	}
	RO = RN + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = RO
	RP = 0
	tN = RO
	m3 = RP
	m4 = RP
qh:
	if 1073741823 < tN {
		iy = m3
		m5 = m4
		goto bO
	}
	RR = tN + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = RR
	if RR != 0 {
		iy = m3
		m5 = m4
		goto bO
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	iy = m3
	m5 = m4
bO:
	cZ = 0
	c0 = m5
bP:
	iz = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if iy != 0 {
		goto qi
	}
	an5 = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	an6 = m.G37
	RS = *(*int32)(unsafe.Add(a, uint32(iz)+8))
	if an5 != an6 {
		goto qj
	}
	if RS <= c0 {
		goto P
	}
	an7 = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	tO = *(*int32)(unsafe.Add(a, uint32(an7+c0<<2)))
	RT = *(*int32)(unsafe.Add(a, uint32(tO)))
	if RT < 1073741824 {
		tQ = tO
		RV = RT
		goto g0
	}
	tR = tO
g1:
	c2 = tR
	np = c0 + 1
qk:
	if cZ == 0 {
		goto bQ
	}
	SP = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < SP {
		goto bQ
	}
	SQ = SP + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = SQ
	if SQ != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bQ:
	apf = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(apf)+uint32(_consts[114])))
	apg = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	SS = *(*int32)(unsafe.Add(a, uint32(apg)+72))
	if SS == 0 {
		goto ql
	}
	aph = m.T0[SS].(func(*base.Module, int32, int32) int32)(m, c2, SR)
	a = m.M
	eV = aph
qm:
	if eV != 0 {
		goto qn
	}
	t8 = 0
	iH = t8
	iI = eS
	iJ = t8
	iK = t8
	iL = c2
	goto q
p9:
	anY = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(anY)+uint32(_consts[115])))
	RK = *(*int32)(unsafe.Add(a, uint32(tL)))
	if 1073741823 < RK {
		bZ = tL
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(tL))) = RK + 1
	anZ = m.G1
	an0 = *(*int32)(unsafe.Add(a, uint32(anZ)+uint32(_consts[115])))
	bZ = an0
	goto bN
qa:
	anU = m.Env.PyObject_GetAttr(m, d5, Rx)
	a = m.M
	cY = anU
	goto qb
qc:
	Rz = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < Rz {
		goto g2
	}
	RA = Rz + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = RA
	if RA != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
g2:
	anV = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	anW = m.G22
	if anV == anW {
		goto qo
	}
	ix = cY
	RF = a8
	tK = 0
	RG = -2147483647
qp:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = tK
	anX = Fn2168(m, ix, RF, RG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = anX
	Fn2148(m, tK)
	a = m.M
	RH = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < RH {
		goto g3
	}
	RI = RH + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = RI
	if RI != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
g3:
	RJ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if RJ != 0 {
		goto qq
	}
	nq = 0
	goto O
qo:
	tI = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	tJ = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	RB = *(*int32)(unsafe.Add(a, uint32(tJ)))
	if 1073741823 < RB {
		goto qr
	}
	*(*int32)(unsafe.Add(a, uint32(tJ))) = RB + 1
qr:
	RC = *(*int32)(unsafe.Add(a, uint32(tI)))
	if 1073741823 < RC {
		goto qs
	}
	*(*int32)(unsafe.Add(a, uint32(tI))) = RC + 1
qs:
	RD = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < RD {
		goto g4
	}
	RE = RD + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = RE
	if RE != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
g4:
	ix = tI
	RF = b + 192
	tK = tJ
	RG = 2
	goto qp
qq:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	bZ = RJ
	goto bN
qg:
	tM = m.Env.PyObject_GetIter(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = tM
	if tM == 0 {
		goto d8
	}
	an3 = *(*int32)(unsafe.Add(a, uint32(tM)+4))
	RQ = *(*int32)(unsafe.Add(a, uint32(an3)+112))
	if RQ == 0 {
		goto d8
	}
	an4 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	tN = an4
	m3 = RQ
	m4 = -1
	goto qh
P:
	tS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	RY = *(*int32)(unsafe.Add(a, uint32(tS)))
	if 1073741823 < RY {
		goto g5
	}
	RZ = RY + -1
	*(*int32)(unsafe.Add(a, uint32(tS))) = RZ
	if RZ != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, tS)
	a = m.M
g5:
	tT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = tT
	Fn2148(m, cZ)
	a = m.M
	Fn2148(m, a2)
	a = m.M
	R0 = Fn2324(m, c, cW)
	a = m.M
	if tT <= R0 {
		goto qt
	}
	R1 = 0
	SK = R1
	SL = 453
	SM = tT
	SN = R1
qu:
	SO = 0
	iB = SK
	iC = SL
	iD = SM
	iE = SN
	iF = SO
	iG = SO
Q:
	nh = iB
	ni = iC
	nj = iD
	nk = iE
	nl = iF
	nm = iG
	nn = 0
bR:
	no = 0
	S5 = nh
	S6 = ni
	S7 = nj
	S8 = nk
	S9 = nl
	Ta = nm
	Tb = nn
	Tc = no
	Td = no
	Te = no
	Tf = no
	Tg = cW
	goto d6
qi:
	RW = m.T0[iy].(func(*base.Module, int32) int32)(m, iz)
	a = m.M
	if RW != 0 {
		c2 = RW
		np = c0
		goto qk
	}
	RX = m.Env.PyErr_Occurred(m)
	a = m.M
	if RX == 0 {
		goto P
	}
	an8 = m.G27
	an9 = *(*int32)(unsafe.Add(a, uint32(an8)))
	aoa = Fn2193(m, RX, an9)
	a = m.M
	if aoa == 0 {
		nq = cZ
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
g0:
	*(*int32)(unsafe.Add(a, uint32(tQ))) = RV + 1
	tR = tQ
	goto g1
qj:
	if RS <= c0 {
		goto P
	}
	tP = *(*int32)(unsafe.Add(a, uint32(iz+c0<<2+16)))
	RU = *(*int32)(unsafe.Add(a, uint32(tP)))
	if 1073741823 < RU {
		tR = tP
		goto g1
	}
	tQ = tP
	RV = RU
	goto g0
qt:
	if R0 != 0 {
		a1 = a4
		bt = d1
		a2 = cW
		a3 = d3
		goto i
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c1
	tU = 458
	aob = m.G1
	aoc = *(*int32)(unsafe.Add(a, uint32(aob)+uint32(_consts[102])))
	d6 = Fn2163(m, aoc)
	a = m.M
	if d6 == 0 {
		m6 = 0
		iB = m6
		iC = tU
		iD = c1
		iE = m6
		iF = m6
		iG = m6
		goto Q
	}
	aod = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(aod)+uint32(_consts[103])))
	aoe = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	R3 = *(*int32)(unsafe.Add(a, uint32(aoe)+72))
	if R3 == 0 {
		goto qv
	}
	aof = m.T0[R3].(func(*base.Module, int32, int32) int32)(m, d6, R2)
	a = m.M
	bq = aof
qw:
	if bq != 0 {
		goto qx
	}
	tV = 0
	iB = tV
	iC = tU
	iD = c1
	iE = tV
	iF = tV
	iG = d6
	goto Q
qv:
	aog = m.Env.PyObject_GetAttr(m, d6, R2)
	a = m.M
	bq = aog
	goto qw
qx:
	R4 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < R4 {
		goto g6
	}
	R5 = R4 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = R5
	if R5 != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
g6:
	tW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aoh = m.G25
	if tW != aoh {
		goto qy
	}
	R6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R6 {
		bC = c
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R6 + 1
	bC = c
g7:
	aot = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(aot)+uint32(_consts[116])))
	aou = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R8 = *(*int32)(unsafe.Add(a, uint32(aou)+72))
	if R8 == 0 {
		goto qz
	}
	aov = m.T0[R8].(func(*base.Module, int32, int32) int32)(m, l0, R7)
	a = m.M
	br = aov
qA:
	if br != 0 {
		goto qB
	}
	SI = 459
	SJ = 0
qC:
	iB = bq
	iC = SI
	iD = c1
	iE = SJ
	iF = 0
	iG = bC
	goto Q
qy:
	aoi = m.G24
	if tW != aoi {
		goto qD
	}
	aoj = m.G24
	aok = *(*int32)(unsafe.Add(a, uint32(aoj)+44))
	aol = m.T0[aok].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	m7 = aol
g8:
	if m7 != 0 {
		bC = m7
		goto g7
	}
	SK = bq
	SL = 459
	SM = c1
	SN = 0
	goto qu
qD:
	aom = m.G23
	if tW == aom {
		aon = m.G23
		aoo = *(*int32)(unsafe.Add(a, uint32(aon)+44))
		aop = m.T0[aoo].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		m7 = aop
		goto g8
	}
	aoq = m.G1
	aor = *(*int32)(unsafe.Add(a, uint32(aoq)+uint32(_consts[31])))
	aos = m.Env.PyObject_Format(m, c, aor)
	a = m.M
	m7 = aos
	goto g8
qz:
	aow = m.Env.PyObject_GetAttr(m, l0, R7)
	a = m.M
	br = aow
	goto qA
qB:
	tX = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aox = m.G25
	if tX != aox {
		goto qE
	}
	R9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if R9 <= 1073741823 {
		goto qF
	}
	bD = br
bS:
	aoK = m.G1
	Sd = *(*int32)(unsafe.Add(a, uint32(aoK)+uint32(_consts[116])))
	aoL = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	Se = *(*int32)(unsafe.Add(a, uint32(aoL)+72))
	if Se == 0 {
		goto qG
	}
	aoM = m.T0[Se].(func(*base.Module, int32, int32) int32)(m, a4, Sd)
	a = m.M
	bs = aoM
qH:
	if bs != 0 {
		goto qI
	}
	SI = 460
	SJ = bD
	goto qC
g9:
	if 1073741823 < tY {
		bD = m9
		goto bS
	}
	Sc = tY + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = Sc
	if Sc != 0 {
		bD = m9
		goto bS
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	bD = m9
	goto bS
qE:
	aoy = m.G24
	if tX != aoy {
		goto qJ
	}
	aoz = m.G24
	aoA = *(*int32)(unsafe.Add(a, uint32(aoz)+44))
	aoB = m.T0[aoA].(func(*base.Module, int32) int32)(m, br)
	a = m.M
	m8 = aoB
ha:
	if m8 != 0 {
		goto qK
	}
	Sb = 0
	nh = bq
	ni = 459
	nj = c1
	nk = Sb
	nl = Sb
	nm = bC
	nn = br
	goto bR
qF:
	Sa = R9 + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = Sa
	m9 = br
	tY = Sa
	goto g9
qJ:
	aoC = m.G23
	if tX == aoC {
		aoD = m.G23
		aoE = *(*int32)(unsafe.Add(a, uint32(aoD)+44))
		aoF = m.T0[aoE].(func(*base.Module, int32) int32)(m, br)
		a = m.M
		m8 = aoF
		goto ha
	}
	aoG = m.G1
	aoH = *(*int32)(unsafe.Add(a, uint32(aoG)+uint32(_consts[31])))
	aoI = m.Env.PyObject_Format(m, br, aoH)
	a = m.M
	m8 = aoI
	goto ha
qK:
	aoJ = *(*int32)(unsafe.Add(a, uint32(br)))
	m9 = m8
	tY = aoJ
	goto g9
qG:
	aoN = m.Env.PyObject_GetAttr(m, a4, Sd)
	a = m.M
	bs = aoN
	goto qH
qI:
	tZ = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	aoO = m.G25
	if tZ != aoO {
		goto qL
	}
	Sf = *(*int32)(unsafe.Add(a, uint32(bs)))
	if Sf <= 1073741823 {
		goto qM
	}
	co = bs
bT:
	nc = m.G1
	ao1 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ao1
	ao2 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ao2
	ao3 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ao3
	ao4 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ao4
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bC
	Si = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bD
	nd = 7
	ao5 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	ao6 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ao7 = *(*int32)(unsafe.Add(a, uint32(co)+8))
	Sj = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	t1 = 25
	t2 = 31
	t3 = 2
	Sk = *(*int32)(unsafe.Add(a, uint32(co)+16))
	gf = Fn2286(m, b+224, nd, ao5+ao6+ao7+53, Sj<<(uint(t1)%32)>>(uint(t2)%32)+int32(uint32(Sj)>>(uint(t3)%32))&nd|(Si<<(uint(t1)%32)>>(uint(t2)%32)+int32(uint32(Si)>>(uint(t3)%32))&nd)|(Sk<<(uint(t1)%32)>>(uint(t2)%32)+int32(uint32(Sk)>>(uint(t3)%32))&nd))
	a = m.M
	if gf != 0 {
		goto qN
	}
	iB = bq
	iC = 459
	iD = c1
	iE = bD
	iF = co
	iG = bC
	goto Q
hb:
	if 1073741823 < t0 {
		co = nb
		goto bT
	}
	Sh = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = Sh
	if Sh != 0 {
		co = nb
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	co = nb
	goto bT
qL:
	aoP = m.G24
	if tZ != aoP {
		goto qO
	}
	aoQ = m.G24
	aoR = *(*int32)(unsafe.Add(a, uint32(aoQ)+44))
	aoS = m.T0[aoR].(func(*base.Module, int32) int32)(m, bs)
	a = m.M
	na = aoS
hc:
	if na != 0 {
		goto qP
	}
	nh = bq
	ni = 460
	nj = c1
	nk = bD
	nl = 0
	nm = bC
	nn = bs
	goto bR
qM:
	Sg = Sf + 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = Sg
	nb = bs
	t0 = Sg
	goto hb
qO:
	aoT = m.G23
	if tZ == aoT {
		aoU = m.G23
		aoV = *(*int32)(unsafe.Add(a, uint32(aoU)+44))
		aoW = m.T0[aoV].(func(*base.Module, int32) int32)(m, bs)
		a = m.M
		na = aoW
		goto hc
	}
	aoX = m.G1
	aoY = *(*int32)(unsafe.Add(a, uint32(aoX)+uint32(_consts[31])))
	aoZ = m.Env.PyObject_Format(m, bs, aoY)
	a = m.M
	na = aoZ
	goto hc
qP:
	ao0 = *(*int32)(unsafe.Add(a, uint32(bs)))
	nb = na
	t0 = ao0
	goto hb
qN:
	Sl = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < Sl {
		goto hd
	}
	Sm = Sl + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = Sm
	if Sm != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
hd:
	Sn = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Sn {
		goto he
	}
	So = Sn + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = So
	if So != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
he:
	Sp = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < Sp {
		goto hf
	}
	Sq = Sp + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = Sq
	if Sq != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
hf:
	ao8 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	ao9 = m.G22
	if ao8 == ao9 {
		goto qQ
	}
	d7 = bq
	ne = -2147483646
	nf = gF
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gf
	apa = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = apa
	apb = m.G57
	apc = *(*int32)(unsafe.Add(a, uint32(apb)))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = apc
	Sv = m.G1
	apd = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = apd
	eU = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[121])))
	if eU != 0 {
		goto qR
	}
	SE = d7
	SF = gf
qS:
	t7 = 0
	nh = SE
	ni = tU
	nj = c1
	nk = t7
	nl = t7
	nm = t7
	nn = SF
	goto bR
qQ:
	t4 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = t4
	iA = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	Sr = *(*int32)(unsafe.Add(a, uint32(t4)))
	if 1073741823 < Sr {
		goto qT
	}
	*(*int32)(unsafe.Add(a, uint32(t4))) = Sr + 1
qT:
	Ss = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < Ss {
		goto qU
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = Ss + 1
qU:
	t5 = 3
	t6 = b + 192
	St = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < St {
		d7 = iA
		ne = t5
		nf = t6
		goto bU
	}
	Su = St + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Su
	if Su != 0 {
		d7 = iA
		ne = t5
		nf = t6
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	d7 = iA
	ne = t5
	nf = t6
	goto bU
qV:
	SG = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < SG {
		a1 = a4
		bt = d1
		a2 = cW
		a3 = d3
		goto i
	}
	SH = SG + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = SH
	if SH != 0 {
		a1 = a4
		bt = d1
		a2 = cW
		a3 = d3
		goto i
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
	a1 = a4
	bt = d1
	a2 = cW
	a3 = d3
	goto i
qR:
	Sw = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < Sw {
		goto qW
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = Sw + 1
qW:
	ng = m.Env.PyObject_Vectorcall(m, d7, nf, ne, eU)
	a = m.M
	ape = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn2148(m, ape)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	Sx = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < Sx {
		goto hg
	}
	Sy = Sx + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = Sy
	if Sy != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
hg:
	Sz = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < Sz {
		goto hh
	}
	SA = Sz + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = SA
	if SA != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
hh:
	SB = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < SB {
		goto hi
	}
	SC = SB + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = SC
	if SC != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
hi:
	if ng != 0 {
		goto qV
	}
	SD = 0
	SE = SD
	SF = SD
	goto qS
ql:
	api = m.Env.PyObject_GetAttr(m, c2, SR)
	a = m.M
	eV = api
	goto qm
qn:
	apj = m.Env.PySet_Add(m, cW, eV)
	a = m.M
	if apj != 0 {
		ST = 0
		iH = ST
		iI = eS
		iJ = ST
		iK = eV
		iL = c2
		goto q
	}
	SU = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < SU {
		cZ = c2
		c0 = np
		goto bP
	}
	SV = SU + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = SV
	if SV != 0 {
		cZ = c2
		c0 = np
		goto bP
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
	cZ = c2
	c0 = np
	goto bP
qX:
	ue = 0
	Fn2204(m, TA, ue, ue)
	a = m.M
	uf = *(*int32)(unsafe.Add(a, uint32(b)+284))
	TF = *(*int32)(unsafe.Add(a, uint32(uf)))
	if 1073741823 < TF {
		goto hj
	}
	TG = TF + -1
	*(*int32)(unsafe.Add(a, uint32(uf))) = TG
	if TG != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, uf)
	a = m.M
hj:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	uX = sn
	uY = ue
	uZ = aM
	u0 = w
	goto dR
kZ:
	Tq = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < Tq {
		Tr = iP
		goto qY
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = Tq + 1
	apr = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Tr = apr
qY:
	aps = m.Env.PyObject_Vectorcall(m, d8, nt, ns, Tr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aps
	Fn2148(m, gh)
	a = m.M
	Ts = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < Ts {
		goto hk
	}
	Tt = Ts + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = Tt
	if Tt != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
hk:
	ud = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Tu = *(*int32)(unsafe.Add(a, uint32(ud)))
	if 1073741823 < Tu {
		goto hl
	}
	Tv = Tu + -1
	*(*int32)(unsafe.Add(a, uint32(ud))) = Tv
	if Tv != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, ud)
	a = m.M
hl:
	Tw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Tw
	Tx = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < Tx {
		goto hm
	}
	Ty = Tx + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = Ty
	if Ty != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
hm:
	Tz = 0
	TA = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if TA != 0 {
		goto qX
	}
	TB = Tz
	TC = Tw
	TD = Tz
	goto k0
kD:
	Vh = 104795
	goto kE
hT:
	nU = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = nU
	if nU == 0 {
		e1 = 0
		X7 = e1
		X8 = 316
		X9 = t
		Ya = e1
		Yb = e1
		Yc = e1
		Yd = e1
		Ye = e1
		Yf = e1
		goto h5
	}
	apC = *(*int32)(unsafe.Add(a, uint32(nU)))
	wc = nU
	wd = apC
	goto hV
hX:
	XL = 0
	XM = m.Env.PyObject_IsTrue(m, gz)
	a = m.M
	if !(XL <= XM) {
		X0 = 316
		X1 = XL
		goto h3
	}
	apI = *(*int32)(unsafe.Add(a, uint32(b)+284))
	nV = apI
	XN = base.B2i32(XM == 0)
	goto hY
h0:
	ap2 = m.T0[nW].(func(*base.Module, int32, int32, int32) int32)(m, g, b+192, 1)
	a = m.M
	bE = ap2
	goto f
hn:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n0
	X3 = n0
	X4 = 317
	X5 = n0
	X6 = n0
	goto h4
bV:
	XV = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(XV)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	wf = *(*int32)(unsafe.Add(a, uint32(nZ)+4))
	apX = *(*int32)(unsafe.Add(a, uint32(XV)+uint32(_consts[123])))
	if wf != apX {
		goto qZ
	}
	XW = 24
q0:
	XX = *(*int32)(unsafe.Add(a, uint32(nZ+XW)))
	if XX == 0 {
		goto ho
	}
	ap0 = m.T0[XX].(func(*base.Module, int32, int32, int32, int32) int32)(m, nZ, w8, -2147483646, 0)
	a = m.M
	bE = ap0
	goto f
aN:
	if we&1 == 0 {
		goto bV
	}
	e2 = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if e2 == 0 {
		goto hn
	}
	XQ = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < XQ {
		goto q1
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = XQ + 1
q1:
	*(*int32)(unsafe.Add(a, uint32(e2)+16)) = cs
	XR = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[11])))
	apU = int32(*(*uint8)(unsafe.Add(a, uint32(XR)+uint32(_consts[12]))))
	if apU&2 == 0 {
		goto q2
	}
	apV = m.T0[XS].(func(*base.Module, int32, int32, int32) int32)(m, g, e2, 0)
	a = m.M
	nY = apV
q3:
	XT = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < XT {
		bE = nY
		goto f
	}
	XU = XT + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = XU
	if XU != 0 {
		bE = nY
		goto f
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
	bE = nY
	goto f
hZ:
	apN = m.G1
	apO = *(*int32)(unsafe.Add(a, uint32(apN)+uint32(_consts[122])))
	if apO != 0 {
		goto bV
	}
	apP = Fn2325(m)
	a = m.M
	if apP < 0 {
		goto hn
	}
	apQ = m.G1
	apR = *(*int32)(unsafe.Add(a, uint32(apQ)+uint32(_consts[11])))
	if apR == 0 {
		goto bV
	}
	apS = m.G1
	apT = *(*int32)(unsafe.Add(a, uint32(apS)+uint32(_consts[12])))
	we = apT
	goto aN
h1:
	apM = m.T0[nW].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, b+192, 1, 0)
	a = m.M
	bE = apM
	goto f
q2:
	apW = m.T0[XS].(func(*base.Module, int32, int32) int32)(m, g, e2)
	a = m.M
	nY = apW
	goto q3
ho:
	ap1 = m.Env.PyObject_VectorcallDict(m, nZ, w8, int32(-2147483646), int32(0))
	a = m.M
	bE = ap1
	goto f
qZ:
	apY = int32(*(*uint8)(unsafe.Add(a, uint32(wf)+85)))
	if apY&8 == 0 {
		goto ho
	}
	apZ = *(*int32)(unsafe.Add(a, uint32(wf)+28))
	XW = apZ
	goto q0
h2:
	XY = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < XY {
		goto hp
	}
	XZ = XY + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = XZ
	if XZ != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
hp:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	aX = iZ
	t = cs
	goto b5
}
func Fn6659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var nZ, b, gr, dH, gs, n0, gt, gu, bT, n1, e8, n2, gv, gw, gx, gy int32
	var gz, l, gA, gB, gC, ao, e9, fa, fb, aq, gD, fc, gE, n3, n4, n5 int32
	var gF, gG, gH, n6, n7, n8, gI, bU, n9, oa, ob, oc, d, bV, gJ, od int32
	var oe, gK, of, og, oh, Z, oi, bW, oj, ok, fd, ol, om, on, aP, oo int32
	var op, oq, or, os, fe, gL, gM, gN, gO, x, ot, bX, gP, gQ, gR, s int32
	var gS, gT, aQ, ou, gU, ov, ff, ow, bH, ox, oy, oz, oA, t, bY, gV int32
	var gW, gX, gY, oB, oC, gZ, oD, oE, oF, bI, oG, a1, oH, oI, bZ, b0 int32
	var g0, g1, fg, fh, g2, g3, a2, a7, dI, dJ, b1, g4, g5, g6, g7, g8 int32
	var g9, oJ, ha, hb, hc, oK, hd, oL, oM, he, oN, oO, hf, oP, oQ, oR int32
	var z, oS, b2, oT, oU, fi, oV, oW, oX, hg, aR, oY, oZ, o0, o1, o2 int32
	var fj, hh, hi, hj, o3, b3, hk, hl, hm, fk, o4, o5, aS, hn, ho, hp int32
	var hq, hr, hs, o6, o7, ht, dK, hu, hv, a3, hw, hx, q, e, hy, o8 int32
	var o9, hz, pa, pb, pc, A, dL, pd, b4, pe, pf, fl, pg, ph, pi, hA int32
	var aT, pj, pk, pl, pm, pn, fm, hB, hC, hD, po, b5, hE, hF, hG, pp int32
	var fn, pq, b6, hH, hI, pr, ps, pt, hJ, aU, pu, hK, pv, hL, pw, px int32
	var ar, B, hM, hN, bJ, dM, dN, dO, dP, dQ, b7, hO, py, pz, pA, fo int32
	var fp, hP, hQ, hR, hS, bK, b8, hT, hU, hV, hW, hX, hY, hZ, h0, h1 int32
	var h2, h3, c, f, h4, pB, pC, h5, pD, pE, pF, C, a8, h6, pG, pH int32
	var h7, h8, h9, dR, D, pI, ia, b9, pJ, fq, dS, dT, dU, ib, i, dV int32
	var ca, ic, dW, n, o, g, h, a9, pK, pL, id, pM, fr, ie, fs, ig int32
	var ih, ft, fu, ii, ij, pN, pO, pP, ik, il, im, pQ, in, pR, io, pS int32
	var pT, dX, dY, fv, pU, ip, iq, pV, ir, pW, dZ, pX, is, pY, it, pZ int32
	var iu, p0, E, p1, iv, p2, iw, p3, p4, d0, ix, p5, iy, iz, p6, iA int32
	var p7, d1, p8, p9, iB, qa, iC, qb, v, qc, iD, qd, iE, qe, qf, d2 int32
	var qg, iF, iG, qh, qi, d3, qj, qk, iH, ql, iI, qm, F, qn, iJ, iK int32
	var qo, qp, iL, qq, qr, qs, iM, iN, fw, d4, iO, aa, iP, qt, fx, qu int32
	var cb, iQ, iR, qv, qw, qx, iS, aV, qy, iT, qz, iU, qA, qB, G, bL int32
	var iV, iW, qC, iX, qD, iY, qE, qF, as, iZ, i0, qG, qH, i1, aW, i2 int32
	var i3, i4, i5, i6, qI, i7, qJ, a4, i8, i9, ja, jb, jc, jd, je, qK int32
	var jf, qL, ba, jg, jh, ji, qM, jj, jk, qN, bM, qO, qP, cc, cd, jl int32
	var jm, fy, fz, jn, jo, bN, a5, d5, d6, qQ, bb, jp, jq, jr, js, jt int32
	var ju, jv, jw, jx, jy, jz, jA, jB, jC, jD, jE, bc, jF, jG, jH, jI int32
	var jJ, jK, jL, jM, jN, jO, r, jP, jQ, jR, qR, jS, qS, jT, jU, fA int32
	var qT, qU, qV, qW, jV, jW, d7, jX, qX, jY, d8, jZ, j0, ce, qY, qZ int32
	var q0, q1, j1, q2, fB, j2, q3, j3, j4, q4, q5, q6, q7, d9, j5, ea int32
	var j6, fC, q8, ab, q9, fD, bd, cf, j7, ra, rb, rc, j8, j9, aX, aY int32
	var ka, kb, rd, kc, re, kd, rf, j, u, ke, rg, fE, rh, cg, kf, kg int32
	var ri, rj, rk, kh, at, ki, kj, rl, rm, ch, kk, kl, km, rn, ro, fF int32
	var fG, kn, ko, kp, kq, bO, ci, kr, ks, rp, rq, p, kt, ku, kv, kw int32
	var kx, ky, fH, kz, kA, rr, kB, kC, rs, rt, y, kD, kE, kF, ru, rv int32
	var rw, rx, kG, kH, kI, be, kJ, kK, kL, ry, eb, fI, kM, bP, rz, kN int32
	var rA, rB, kO, rC, rD, rE, H, fJ, rF, rG, cj, rH, rI, fK, rJ, rK int32
	var rL, rM, aZ, fL, rN, rO, rP, rQ, rR, fM, kP, kQ, kR, rS, rT, ck int32
	var kS, kT, rU, k, kU, kV, kW, kX, kY, kZ, k0, rV, fN, rW, cl, k1 int32
	var k2, rX, rY, rZ, r0, r1, k3, au, k4, k5, r2, r3, cm, k6, k7, k8 int32
	var r4, k9, r5, r6, fO, fP, la, lb, lc, ld, bQ, le, lf, cn, r7, r8 int32
	var ap, lg, lh, li, lj, lk, ll, lm, r9, ln, lo, lp, lq, lr, sa, sb int32
	var fQ, ls, lt, sc, sd, lu, se, lv, sf, sg, lw, lx, w, bf, bg, sh int32
	var si, fR, sj, av, fS, sk, ly, sl, sm, sn, so, sp, sq, sr, ss, st int32
	var su, sv, ec, sw, a0, lz, sx, sy, lA, sz, sA, bR, lB, lC, sB, sC int32
	var fT, fU, lD, lE, lF, lG, lH, bS, ed, lI, lJ, sD, bh, lK, co, lL int32
	var lM, lN, lO, lP, lQ, fV, lR, lS, lT, sE, lU, lV, lW, lX, lY, lZ int32
	var l4, l5, l6, fW, l7, sF, l8, sG, sH, fX, l9, ma, mb, mc, ee, ef int32
	var eg, eh, ei, md, me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp int32
	var mq, ej, ek, fY, fZ, mr, sI, f0, f1, f2, f3, f4, f5, ms, mt, mu int32
	var mv, mw, mx, my, mz, mA, mB, mC, mD, mE, cp, mF, mG, mH, mI, sJ int32
	var sK, mJ, mK, sL, sM, sN, sO, mL, mM, mN, mO, mP, mQ, mR, mS, mT int32
	var mU, mV, mW, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, mX int32
	var mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7, m8, m9, na, cq, bi, cr int32
	var cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, nb, nc, el, f6 int32
	var f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm int32
	var gn, gp, nd, ne, nf, ng, em, en, eo, ep, eq, I, aw, ax, ay, az int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, nh int32
	var ni, cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, gq, er, es, et, eu, ev, ew, ex, ey, ez, eA, eB, eC int32
	var eD, eE, eF, eG, eH, eI, eJ, eK, eL, nj, nk, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, dd, de, df, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2 int32
	var e3, e4, e5, nl, nm, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, nn, no, np, nq, nr, ns, nt, nu int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, e6 int32
	var bC, bD, bE, bF, bG, a6, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, W, X, Y, nv, dv, dw, dx, nw, dy, dz, dA, e7, dB, dC int32
	var dD, dE, dF, dG, nx, ny, nz, nA, nB, nC, nD, nE, nF, nG, nH, nI int32
	var nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX int32
	var nY int64
	_, _, _, _ = n1, q1, q6, sN
	nZ = m.G0
	b = nZ - 112
	m.G0 = b
	gr = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[124])))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+uint32(_consts[125])))
	if gs < 1 {
		goto aj
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(dH)+16))
	if n0 != 16 {
		goto aj
	}
	gt = m.G1
	gu = gs + -1
	*(*int32)(unsafe.Add(a, uint32(gt)+uint32(_consts[125]))) = gu
	bT = *(*int32)(unsafe.Add(a, uint32(gt+849780+gu<<2)+uint32(_consts[126])))
	nY = 0
	*(*int64)(unsafe.Add(a, uint32(bT)+8)) = nY
	*(*int64)(unsafe.Add(a, uint32(bT))) = nY
	n1 = m.Env.PyObject_Init(m, bT, dH)
	a = m.M
	m.Env.PyObject_GC_Track(m, bT)
	a = m.M
	l = bT
bG:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l2
	gA = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < gA {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = gA + 1
bH:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l3
	gB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < gB {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = gB + 1
bI:
	gC = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < gC {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = gC + 1
bJ:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao != 0 {
		goto bK
	}
	e9 = l
	fa = 0
	fb = 3123
ak:
	aq = 0
	J = l1
	K = aq
	L = aq
	N = b
	O = aq
	P = aq
	Q = aq
	R = e9
	S = fa
	T = fb
	U = aq
	V = aq
	W = aq
	X = aq
	Y = aq
a:
	nv = m.G1
	Fn6406(m, nv+60245, T, nv+1553)
	a = m.M
	dv = J
	dw = K
	dx = L
	nw = N
	dy = O
	dz = P
	dA = Q
	e7 = R
	dB = S
	dC = U
	dD = V
	dE = W
	dF = X
	dG = Y
	nx = 0
bL:
	if dG == 0 {
		goto x
	}
	ny = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < ny {
		goto x
	}
	nz = ny + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = nz
	if nz != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
x:
	if dF == 0 {
		goto y
	}
	nA = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < nA {
		goto y
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = nB
	if nB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
y:
	if dy == 0 {
		goto z
	}
	nC = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < nC {
		goto z
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = nD
	if nD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
z:
	if dE == 0 {
		goto A
	}
	nE = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < nE {
		goto A
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = nF
	if nF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
A:
	if dx == 0 {
		goto B
	}
	nG = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < nG {
		goto B
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = nH
	if nH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
B:
	if dw == 0 {
		goto C
	}
	nI = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < nI {
		goto C
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = nJ
	if nJ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
C:
	if dD == 0 {
		goto D
	}
	nK = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < nK {
		goto D
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = nL
	if nL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
D:
	if dC == 0 {
		goto E
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < nM {
		goto E
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = nN
	if nN != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
E:
	if dz == 0 {
		goto F
	}
	nO = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < nO {
		goto F
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = nP
	if nP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
F:
	if dA == 0 {
		goto G
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < nQ {
		goto G
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = nR
	if nR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
G:
	if dB == 0 {
		goto H
	}
	nS = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < nS {
		goto H
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = nT
	if nT != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
H:
	if dv == 0 {
		goto I
	}
	nU = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < nU {
		goto I
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = nV
	if nV != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
I:
	nW = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < nW {
		goto al
	}
	nX = nW + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = nX
	if nX != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
al:
	m.G0 = nw + 112
	return nx
bK:
	gD = 0
	fc = 3123
	gE = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[127])))
	n4 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[128])))
	n5 = m.Env.PyDict_SetItem(m, ao, n3, n4)
	a = m.M
	if gD <= n5 {
		goto bM
	}
	gF = 0
	dM = l1
	dN = ao
	dO = fc
	dP = gF
	dQ = gF
J:
	b7 = 0
	mM = dM
	mN = dN
	mO = dO
	mP = b7
	mQ = b7
	mR = b7
	mS = dP
	mT = dQ
	mU = b7
	mV = b7
bN:
	mW = 0
	ac = mM
	ad = mN
	ae = mW
	af = mW
	ag = mO
	ah = mP
	ai = mQ
	aj = mR
	ak = mS
	al = mT
	am = mU
	an = mV
b:
	mX = ac
	mY = ad
	mZ = ae
	m0 = 0
	m1 = af
	m2 = ag
	m3 = ah
	m4 = ai
	m5 = aj
	m6 = ak
	m7 = al
	m8 = am
	m9 = an
bO:
	na = 0
	cq = mX
	bi = mY
	cr = mZ
	cs = m0
	ct = m1
	cu = m2
	cv = m3
	cw = m4
	cx = m5
	cy = m6
	cz = m7
	cA = m8
	cB = na
	cC = na
	cD = m9
f:
	nb = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < nb {
		goto am
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = nc
	if nc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
am:
	el = 0
	f6 = cq
	f7 = cD
	f8 = cA
	f9 = cr
	ga = cs
	gb = ct
	gc = cu
	gd = cv
	ge = cw
	gf = cx
	gg = cy
	gh = cz
	gi = gD
	gj = el
	gk = el
	gl = cB
	gm = cC
	gn = el
	gp = el
bP:
	if f9 == 0 {
		cE = f6
		cF = f7
		cG = f8
		cH = ga
		cI = gb
		cJ = gc
		cK = gd
		cL = ge
		cM = gf
		cN = gg
		cO = gh
		cP = gi
		cQ = gj
		cR = gk
		cS = gl
		cT = gm
		cU = gn
		cV = gp
		goto K
	}
	aw = f6
	ax = f7
	ay = f8
	az = f9
	aA = ga
	aB = gb
	aC = gc
	aD = gd
	aE = ge
	aF = gf
	aG = gg
	aH = gh
	aI = gi
	aJ = gj
	aK = gk
	aL = gl
	aM = gm
	aN = gn
	aO = gp
c:
	nh = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nh {
		cE = aw
		cF = ax
		cG = ay
		cH = aA
		cI = aB
		cJ = aC
		cK = aD
		cL = aE
		cM = aF
		cN = aG
		cO = aH
		cP = aI
		cQ = aJ
		cR = aK
		cS = aL
		cT = aM
		cU = aN
		cV = aO
		goto K
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = ni
	if ni != 0 {
		cE = aw
		cF = ax
		cG = ay
		cH = aA
		cI = aB
		cJ = aC
		cK = aD
		cL = aE
		cM = aF
		cN = aG
		cO = aH
		cP = aI
		cQ = aJ
		cR = aK
		cS = aL
		cT = aM
		cU = aN
		cV = aO
		goto K
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	cE = aw
	cF = ax
	cG = ay
	cH = aA
	cI = aB
	cJ = aC
	cK = aD
	cL = aE
	cM = aF
	cN = aG
	cO = aH
	cP = aI
	cQ = aJ
	cR = aK
	cS = aL
	cT = aM
	cU = aN
	cV = aO
K:
	gq = 0
	if cI == gq {
		cW = cE
		cX = cF
		cY = cG
		cZ = b
		c0 = gq
		c1 = cH
		c2 = l
		c3 = cJ
		c4 = cK
		c5 = cL
		c6 = cM
		c7 = cN
		c8 = cO
		c9 = cP
		da = cQ
		db = cR
		dc = cS
		dd = cT
		de = cU
		df = cV
		goto L
	}
	er = cE
	es = cF
	et = cG
	eu = b
	ev = gq
	ew = cH
	ex = l
	ey = cI
	ez = cJ
	eA = cK
	eB = cL
	eC = cM
	eD = cN
	eE = cO
	eF = cP
	eG = cQ
	eH = cR
	eI = cS
	eJ = cT
	eK = cU
	eL = cV
bQ:
	nj = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < nj {
		cW = er
		cX = es
		cY = et
		cZ = eu
		c0 = ev
		c1 = ew
		c2 = ex
		c3 = ez
		c4 = eA
		c5 = eB
		c6 = eC
		c7 = eD
		c8 = eE
		c9 = eF
		da = eG
		db = eH
		dc = eI
		dd = eJ
		de = eK
		df = eL
		goto L
	}
	nk = nj + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = nk
	if nk != 0 {
		cW = er
		cX = es
		cY = et
		cZ = eu
		c0 = ev
		c1 = ew
		c2 = ex
		c3 = ez
		c4 = eA
		c5 = eB
		c6 = eC
		c7 = eD
		c8 = eE
		c9 = eF
		da = eG
		db = eH
		dc = eI
		dd = eJ
		de = eK
		df = eL
		goto L
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
	cW = er
	cX = es
	cY = et
	cZ = eu
	c0 = ev
	c1 = ew
	c2 = ex
	c3 = ez
	c4 = eA
	c5 = eB
	c6 = eC
	c7 = eD
	c8 = eE
	c9 = eF
	da = eG
	db = eH
	dc = eI
	dd = eJ
	de = eK
	df = eL
L:
	if c1 == 0 {
		bj = cW
		bk = cX
		bl = cY
		bm = cZ
		bn = c0
		bo = c2
		bp = c3
		bq = c4
		br = c5
		bs = c6
		bt = c7
		bu = c8
		bv = c9
		bw = da
		bx = db
		by = dc
		bz = dd
		bA = de
		bB = df
		goto M
	}
	eM = cW
	eN = cX
	eO = cY
	eP = cZ
	eQ = c0
	eR = c1
	eS = c2
	eT = c3
	eU = c4
	eV = c5
	eW = c6
	eX = c7
	eY = c8
	eZ = c9
	e0 = da
	e1 = db
	e2 = dc
	e3 = dd
	e4 = de
	e5 = df
bR:
	nl = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < nl {
		bj = eM
		bk = eN
		bl = eO
		bm = eP
		bn = eQ
		bo = eS
		bp = eT
		bq = eU
		br = eV
		bs = eW
		bt = eX
		bu = eY
		bv = eZ
		bw = e0
		bx = e1
		by = e2
		bz = e3
		bA = e4
		bB = e5
		goto M
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = nm
	if nm != 0 {
		bj = eM
		bk = eN
		bl = eO
		bm = eP
		bn = eQ
		bo = eS
		bp = eT
		bq = eU
		br = eV
		bs = eW
		bt = eX
		bu = eY
		bv = eZ
		bw = e0
		bx = e1
		by = e2
		bz = e3
		bA = e4
		bB = e5
		goto M
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
	bj = eM
	bk = eN
	bl = eO
	bm = eP
	bn = eQ
	bo = eS
	bp = eT
	bq = eU
	br = eV
	bs = eW
	bt = eX
	bu = eY
	bv = eZ
	bw = e0
	bx = e1
	by = e2
	bz = e3
	bA = e4
	bB = e5
M:
	if bz == 0 {
		goto N
	}
	nn = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < nn {
		goto N
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = no
	if no != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
N:
	if by == 0 {
		goto O
	}
	np = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < np {
		goto O
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = nq
	if nq != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
O:
	if bx == 0 {
		goto P
	}
	nr = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < nr {
		goto P
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ns
	if ns != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
P:
	if bw == 0 {
		dg = bj
		dh = bk
		di = bl
		dj = bm
		dk = bn
		dl = bo
		dm = bp
		dn = bq
		do = br
		dp = bs
		dq = bt
		dr = bu
		ds = bv
		dt = bA
		du = bB
		goto g
	}
	nt = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < nt {
		dg = bj
		dh = bk
		di = bl
		dj = bm
		dk = bn
		dl = bo
		dm = bp
		dn = bq
		do = br
		dp = bs
		dq = bt
		dr = bu
		ds = bv
		dt = bA
		du = bB
		goto g
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = nu
	if nu != 0 {
		dg = bj
		dh = bk
		di = bl
		dj = bm
		dk = bn
		dl = bo
		dm = bp
		dn = bq
		do = br
		dp = bs
		dq = bt
		dr = bu
		ds = bv
		dt = bA
		du = bB
		goto g
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	dg = bj
	dh = bk
	di = bl
	dj = bm
	dk = bn
	dl = bo
	dm = bp
	dn = bq
	do = br
	dp = bs
	dq = bt
	dr = bu
	ds = bv
	dt = bA
	du = bB
g:
	J = dg
	K = dh
	L = di
	N = dj
	O = dk
	P = ds
	Q = du
	R = dl
	S = dt
	T = dm
	U = dn
	V = do
	W = dp
	X = dq
	Y = dr
	goto a
aj:
	e8 = 0
	n2 = *(*int32)(unsafe.Add(a, uint32(dH)+152))
	gv = m.T0[n2].(func(*base.Module, int32, int32) int32)(m, dH, e8)
	a = m.M
	if gv != 0 {
		l = gv
		goto bG
	}
	gw = 3117
	gx = m.G5
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < gy {
		e9 = gx
		fa = e8
		fb = gw
		goto ak
	}
	gz = m.G5
	*(*int32)(unsafe.Add(a, uint32(gz))) = gy + 1
	e9 = gz
	fa = e8
	fb = gw
	goto ak
d:
	a6 = 0
	J = bD
	K = a6
	L = a6
	N = b
	O = a6
	P = a6
	Q = a6
	R = l
	S = bE
	T = bF
	U = a6
	V = a6
	W = a6
	X = bG
	Y = d
	goto a
h:
	bC = 0
	J = l1
	K = bC
	L = bC
	N = b
	O = t
	P = bC
	Q = bC
	R = l
	S = ha
	T = 3143
	U = bC
	V = bC
	W = bC
	X = e6
	Y = d
	goto a
i:
	I = 0
	aw = em
	ax = I
	ay = I
	az = en
	aA = I
	aB = I
	aC = eo
	aD = I
	aE = I
	aF = I
	aG = ep
	aH = d
	aI = I
	aJ = eq
	aK = I
	aL = I
	aM = I
	aN = I
	aO = I
	goto c
an:
	em = nd
	en = ne
	eo = nf
	ep = ng
	eq = 0
	goto i
ao:
	bD = q
	bE = dL
	bF = 3155
	bG = e
	goto d
ap:
	mH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mH {
		goto aq
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mI
	if mI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
aq:
	sJ = m.G5
	sK = Fn6416(m)
	a = m.M
	if sK != 0 {
		mL = sJ
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = mG
	mJ = m.G1
	if bd != 0 {
		goto bT
	}
	mK = 21106
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mJ + mK
	sL = m.G26
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = m.Env.PyErr_Format(m, sM, mJ+41674, b+32)
	a = m.M
	sO = m.G5
	mL = sO
bS:
	ac = c
	ad = i
	ae = bd
	af = 0
	ag = fC
	ah = g
	ai = h
	aj = f
	ak = e
	al = d
	am = r
	an = mL
	goto b
ar:
	mF = 0
	ac = c
	ad = i
	ae = mF
	af = mF
	ag = 3162
	ah = g
	ai = h
	aj = f
	ak = e
	al = d
	am = j
	an = u
	goto b
as:
	cp = 0
	er = ms
	es = mt
	et = mu
	eu = b
	ev = mv
	ew = cp
	ex = l
	ey = mw
	ez = mx
	eA = my
	eB = mz
	eC = mA
	eD = mB
	eE = d
	eF = mC
	eG = cp
	eH = cp
	eI = cp
	eJ = cp
	eK = mD
	eL = mE
	goto bQ
at:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto bV
	}
	bD = c
	bE = dL
	bF = 3157
	bG = e
	goto d
bW:
	hO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < hO {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = hO + 1
bX:
	py = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	*(*int32)(unsafe.Add(a, uint32(py))) = q
	pz = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	pA = m.G22
	if pz == pA {
		goto bY
	}
	bK = 0
	b8 = ar
	hT = b + 52
	hU = -2147483647
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bK
	hV = Fn6392(m, b8, hT, hU)
	a = m.M
	if bK == 0 {
		goto Q
	}
	hW = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < hW {
		goto Q
	}
	hX = hW + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = hX
	if hX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
Q:
	hY = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < hY {
		goto au
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = hZ
	if hZ != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
au:
	h0 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < h0 {
		goto av
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = h1
	if h1 != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
av:
	if hV != 0 {
		goto b0
	}
	bD = q
	bE = 0
	bF = 3155
	bG = e
	goto d
bM:
	gG = 0
	gH = m.G1
	n6 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[129])))
	n7 = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[130])))
	n8 = m.Env.PyDict_SetItem(m, ao, n6, n7)
	a = m.M
	if !(gG <= n8) {
		dM = l1
		dN = ao
		dO = fc
		dP = 0
		dQ = gG
		goto J
	}
	gI = 0
	bU = m.G1
	n9 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[131])))
	oa = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[132])))
	ob = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[133])))
	oc = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[134])))
	d = Fn6396(m, bU+739796, gI, n9, l, oa, ob, oc)
	a = m.M
	if d == 0 {
		dM = l1
		dN = ao
		dO = fc
		dP = gI
		dQ = 0
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ao
	bV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bV {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bV + 1
	if bV == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bV
	if bV != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
R:
	gJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	od = m.G10
	oe = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[135])))
	if gJ == od {
		goto b1
	}
	of = m.G38
	if gJ != of {
		goto b2
	}
b1:
	og = Fn6538(m, l1, gK)
	a = m.M
	Z = og
b3:
	if Z != 0 {
		goto b4
	}
	gS = 0
	gT = 3137
b5:
	aQ = 0
	J = l1
	K = aQ
	L = aQ
	N = b
	O = aQ
	P = aQ
	Q = aQ
	R = l
	S = gS
	T = gT
	U = aQ
	V = aQ
	W = aQ
	X = aQ
	Y = d
	goto a
b2:
	oh = m.Env.PyObject_GetItem(m, l1, gK)
	a = m.M
	Z = oh
	goto b3
S:
	hy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	o8 = m.G10
	o9 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[135])))
	if hy == o8 {
		goto b6
	}
	pa = m.G38
	if hy != pa {
		goto b7
	}
b6:
	pb = Fn6538(m, q, hz)
	a = m.M
	A = pb
b8:
	dL = 0
	if A != 0 {
		goto b9
	}
	bD = q
	bE = dL
	bF = 3150
	bG = e
	goto d
ca:
	ou = m.G5
	if s != ou {
		goto cb
	}
	gU = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ov
	ff = 0
	ow = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[137])))
	bH = Fn6389(m, ow, b+48, 1, ff, ff)
	a = m.M
	ox = m.G5
	if bH != 0 {
		goto cc
	}
	bD = l1
	bE = ff
	bF = 3141
	bG = ox
	goto d
b4:
	oi = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[138])))
	oj = m.G5
	if bW != oj {
		goto cd
	}
	ok = m.G5
	if Z != ok {
		goto j
	}
	bX = 1
k:
	gP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < gP {
		goto aw
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = gQ
	if gQ != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aw:
	if bX != 0 {
		goto ce
	}
	q = l1
	e = 0
	goto S
cf:
	ot = m.Env.PyUnicode_Equal(m, Z, bW)
	a = m.M
	bX = base.B2i32(ot != 0)
	goto k
j:
	aP = m.Env.PyObject_RichCompare(m, Z, bW, int32(2))
	a = m.M
	if aP != 0 {
		goto cg
	}
	gO = 0
ch:
	x = 0
	aw = l1
	ax = x
	ay = x
	az = Z
	aA = x
	aB = x
	aC = 3137
	aD = x
	aE = x
	aF = x
	aG = x
	aH = d
	aI = x
	aJ = gO
	aK = x
	aL = x
	aM = x
	aN = x
	aO = x
	goto c
cd:
	fd = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ol = m.G23
	if fd == ol {
		goto j
	}
	om = m.G24
	if fd != om {
		goto ci
	}
	if Z != bW {
		goto j
	}
	bX = 1
	goto k
ci:
	on = m.G25
	if fd != on {
		goto j
	}
	if Z != bW {
		goto cf
	}
	bX = 1
	goto k
cg:
	oo = m.G12
	if aP == oo {
		goto ax
	}
	op = m.G11
	if aP == op {
		goto ax
	}
	oq = m.G5
	if aP != oq {
		goto cj
	}
ax:
	or = m.G12
	fe = base.B2i32(aP == or)
ck:
	gL = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < gL {
		goto ay
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = gM
	if gM != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ay:
	gN = 0
	if gN <= fe {
		bX = fe
		goto k
	}
	gO = gN
	goto ch
cj:
	os = m.Env.PyObject_IsTrue(m, aP)
	a = m.M
	fe = os
	goto ck
ce:
	gR = 0
	s = Fn6660(m, d, l1)
	a = m.M
	if s != 0 {
		goto ca
	}
	gS = gR
	gT = 3139
	goto b5
cb:
	he = *(*int32)(unsafe.Add(a, uint32(s)+4))
	oN = m.G10
	oO = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[135])))
	if he == oN {
		goto cl
	}
	oP = m.G38
	if he != oP {
		goto cm
	}
cl:
	oQ = Fn6538(m, s, hf)
	a = m.M
	z = oQ
cn:
	if z != 0 {
		goto co
	}
	bD = l1
	bE = gR
	bF = 3146
	bG = s
	goto d
cc:
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[136])))
	oA = m.G5
	t = Fn6390(m, bH, oz)
	a = m.M
	if t == 0 {
		em = l1
		en = bH
		eo = 3141
		ep = oA
		eq = 0
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bY {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bY + 1
	if bY == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	gV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < gV {
		goto az
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = gW
	if gW != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
az:
	gX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < gX {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = gX + 1
cp:
	gY = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	oB = m.G10
	oC = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[139])))
	if gY == oB {
		goto cq
	}
	oD = m.G38
	if gY != oD {
		goto cr
	}
cq:
	oE = Fn6538(m, l1, gZ)
	a = m.M
	bI = oE
cs:
	oG = m.G5
	if bI != 0 {
		goto ct
	}
	a1 = 0
	ms = l1
	mt = a1
	mu = a1
	mv = t
	mw = t
	mx = 3143
	my = a1
	mz = a1
	mA = a1
	mB = oG
	mC = a1
	mD = a1
	mE = a1
	goto as
cr:
	oF = m.Env.PyObject_GetItem(m, l1, gZ)
	a = m.M
	bI = oF
	goto cs
ct:
	oH = *(*int32)(unsafe.Add(a, uint32(t)+4))
	oI = m.G22
	if oH == oI {
		goto cu
	}
	a2 = 0
	a7 = t
	dI = b + 52
	dJ = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	b1 = Fn6392(m, a7, dI, dJ)
	a = m.M
	if a2 == 0 {
		goto V
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < g4 {
		goto V
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = g5
	if g5 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
V:
	g6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < g6 {
		goto aA
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = g7
	if g7 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aA:
	g8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g8 {
		goto aB
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g9
	if g9 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aB:
	oJ = m.G5
	ha = 0
	if b1 == ha {
		e6 = oJ
		goto h
	}
	hb = 0
	Fn6447(m, b1, hb, hb)
	a = m.M
	hc = *(*int32)(unsafe.Add(a, uint32(b1)))
	oK = m.G5
	if 1073741823 < hc {
		e6 = oK
		goto h
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hd
	oL = m.G5
	if hd != 0 {
		e6 = oL
		goto h
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	oM = m.G5
	e6 = oM
	goto h
cu:
	bZ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b0 = *(*int32)(unsafe.Add(a, uint32(t)+12))
	g0 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < g0 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = g0 + 1
cv:
	g1 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < g1 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = g1 + 1
cw:
	fg = 2
	fh = b + 48
	g2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < g2 {
		a2 = b0
		a7 = bZ
		dI = fh
		dJ = fg
		goto U
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = g3
	if g3 != 0 {
		a2 = b0
		a7 = bZ
		dI = fh
		dJ = fg
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	a2 = b0
	a7 = bZ
	dI = fh
	dJ = fg
	goto U
cm:
	oR = m.Env.PyObject_GetItem(m, s, hf)
	a = m.M
	z = oR
	goto cn
co:
	oS = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[140])))
	oT = m.G5
	if b2 != oT {
		goto cx
	}
	oU = m.G5
	if z != oU {
		goto l
	}
	b3 = 1
m:
	hk = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hk {
		goto aC
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hl
	if hl != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aC:
	if b3 == 0 {
		q = l1
		e = s
		goto S
	}
	hm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hm {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = hm + 1
cy:
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fk
	o4 = m.G1
	o5 = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = s
	aS = m.Env.PyObject_VectorcallMethod(m, o5, b+48, int32(-2147483647), fk)
	a = m.M
	hn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hn {
		goto aD
	}
	ho = hn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ho
	if ho != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aD:
	if aS != 0 {
		goto cz
	}
	bD = l1
	bE = fk
	bF = 3147
	bG = s
	goto d
cA:
	o3 = m.Env.PyUnicode_Equal(m, z, b2)
	a = m.M
	b3 = base.B2i32(o3 != 0)
	goto m
l:
	hg = 3146
	aR = m.Env.PyObject_RichCompare(m, z, b2, int32(2))
	a = m.M
	if aR == 0 {
		nd = l1
		ne = z
		nf = hg
		ng = s
		goto an
	}
	oY = m.G12
	if aR == oY {
		goto aE
	}
	oZ = m.G11
	if aR == oZ {
		goto aE
	}
	o0 = m.G5
	if aR != o0 {
		goto cB
	}
aE:
	o1 = m.G12
	fj = base.B2i32(aR == o1)
cC:
	hh = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < hh {
		goto aF
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = hi
	if hi != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aF:
	hj = 0
	if hj <= fj {
		b3 = fj
		goto m
	}
	em = l1
	en = z
	eo = hg
	ep = s
	eq = hj
	goto i
cx:
	fi = *(*int32)(unsafe.Add(a, uint32(z)+4))
	oV = m.G23
	if fi == oV {
		goto l
	}
	oW = m.G24
	if fi != oW {
		goto cD
	}
	if z != b2 {
		goto l
	}
	b3 = 1
	goto m
cD:
	oX = m.G25
	if fi != oX {
		goto l
	}
	if z != b2 {
		goto cA
	}
	b3 = 1
	goto m
cB:
	o2 = m.Env.PyObject_IsTrue(m, aR)
	a = m.M
	fj = o2
	goto cC
cz:
	hp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < hp {
		goto aG
	}
	hq = hp + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = hq
	if hq != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
aG:
	hr = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hr {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = hr + 1
cE:
	hs = m.G1
	o6 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o6
	o7 = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aS
	ht = 0
	dK = m.Env.PyObject_VectorcallMethod(m, o7, b+48, int32(-2147483646), ht)
	a = m.M
	hu = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hu {
		goto aH
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = hv
	if hv != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
aH:
	if dK == 0 {
		a3 = 0
		J = aS
		K = a3
		L = a3
		N = b
		O = a3
		P = a3
		Q = a3
		R = l
		S = ht
		T = 3148
		U = a3
		V = a3
		W = a3
		X = s
		Y = d
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < hw {
		goto aI
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = hx
	if hx != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
aI:
	q = aS
	e = s
	goto S
b7:
	pc = m.Env.PyObject_GetItem(m, q, hz)
	a = m.M
	A = pc
	goto b8
b9:
	pd = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[140])))
	pe = m.G5
	if b4 != pe {
		goto cF
	}
	pf = m.G5
	if A != pf {
		goto n
	}
	b5 = 0
o:
	hE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hE {
		goto aJ
	}
	hF = hE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hF
	if hF != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aJ:
	if b5 == 0 {
		c = q
		goto at
	}
	hG = m.G1
	pp = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[133])))
	fn = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[144])))
	pq = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	b6 = m.Env.X_PyDict_GetItem_KnownHash(m, pp, fn, pq)
	a = m.M
	if b6 == 0 {
		goto cG
	}
	hH = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < hH {
		aU = b6
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = hH + 1
	aU = b6
aK:
	pu = m.G1
	hK = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[145])))
	pv = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(pv)+72))
	if hL == 0 {
		goto cH
	}
	pw = m.T0[hL].(func(*base.Module, int32, int32) int32)(m, aU, hK)
	a = m.M
	ar = pw
cI:
	if ar != 0 {
		goto cJ
	}
	B = 0
	eM = q
	eN = B
	eO = B
	eP = b
	eQ = B
	eR = aU
	eS = l
	eT = 3155
	eU = B
	eV = B
	eW = B
	eX = e
	eY = d
	eZ = B
	e0 = B
	e1 = B
	e2 = B
	e3 = B
	e4 = B
	e5 = B
	goto bR
cK:
	po = m.Env.PyUnicode_Equal(m, A, b4)
	a = m.M
	b5 = base.B2i32(po == 0)
	goto o
n:
	hA = 3150
	aT = m.Env.PyObject_RichCompare(m, A, b4, int32(3))
	a = m.M
	if aT == 0 {
		nd = q
		ne = A
		nf = hA
		ng = e
		goto an
	}
	pj = m.G12
	if aT == pj {
		goto aL
	}
	pk = m.G11
	if aT == pk {
		goto aL
	}
	pl = m.G5
	if aT != pl {
		goto cL
	}
aL:
	pm = m.G12
	fm = base.B2i32(aT == pm)
cM:
	hB = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < hB {
		goto aM
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = hC
	if hC != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
aM:
	hD = 0
	if fm < hD {
		em = q
		en = A
		eo = hA
		ep = e
		eq = hD
		goto i
	}
	b5 = fm
	goto o
cF:
	fl = *(*int32)(unsafe.Add(a, uint32(A)+4))
	pg = m.G23
	if fl == pg {
		goto n
	}
	ph = m.G24
	if fl != ph {
		goto cN
	}
	if A != b4 {
		goto n
	}
	b5 = 0
	goto o
cN:
	pi = m.G25
	if fl != pi {
		goto n
	}
	if A != b4 {
		goto cK
	}
	b5 = 0
	goto o
cL:
	pn = m.Env.PyObject_IsTrue(m, aT)
	a = m.M
	fm = pn
	goto cM
cG:
	hI = m.Env.PyErr_Occurred(m)
	a = m.M
	if hI == 0 {
		goto cO
	}
	pr = m.G17
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = m.Env.PyErr_GivenExceptionMatches(m, hI, ps)
	a = m.M
	if pt == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	hJ = Fn6409(m, fn)
	a = m.M
	if hJ == 0 {
		goto ao
	}
	aU = hJ
	goto aK
cH:
	px = m.Env.PyObject_GetAttr(m, aU, hK)
	a = m.M
	ar = px
	goto cI
cJ:
	hM = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < hM {
		goto aN
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = hN
	if hN != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
aN:
	bJ = m.Env.PyList_New(m, int32(1))
	a = m.M
	if bJ != 0 {
		goto bW
	}
	dM = q
	dN = ar
	dO = 3155
	dP = e
	dQ = d
	goto J
bY:
	fo = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < hP {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(fp))) = hP + 1
cP:
	hQ = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < hQ {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(fo))) = hQ + 1
cQ:
	hR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < hR {
		goto aO
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = hS
	if hS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
aO:
	bK = fp
	b8 = fo
	hT = b + 48
	hU = 2
	goto bZ
b0:
	h2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < h2 {
		goto aP
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = h3
	if h3 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aP:
	c = hV
	goto at
bV:
	h4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	pB = m.G10
	pC = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[146])))
	if h4 == pB {
		goto cR
	}
	pD = m.G38
	if h4 != pD {
		goto cS
	}
cR:
	pE = Fn6538(m, c, h5)
	a = m.M
	C = pE
cT:
	if C != 0 {
		goto cU
	}
	a8 = 0
	J = c
	K = a8
	L = a8
	N = b
	O = a8
	P = a8
	Q = a8
	R = l
	S = dL
	T = 3158
	U = a8
	V = a8
	W = f
	X = e
	Y = d
	goto a
cS:
	pF = m.Env.PyObject_GetItem(m, c, h5)
	a = m.M
	C = pF
	goto cT
cU:
	h6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	pG = m.G37
	if h6 == pG {
		goto cV
	}
	pH = m.G32
	if h6 != pH {
		goto cW
	}
cV:
	h7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if h7 <= 1073741823 {
		goto cX
	}
	i = C
	dV = 0
	ca = 0
W:
	ic = b + 52
	dW = 0
	n = dW
	o = dW
	g = dW
	h = dW
	a9 = dV
cY:
	if ca != 0 {
		goto cZ
	}
	pK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	pL = m.G37
	id = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if pK != pL {
		goto c0
	}
	if id <= a9 {
		goto p
	}
	pM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fr = *(*int32)(unsafe.Add(a, uint32(pM+a9<<2)))
	ie = *(*int32)(unsafe.Add(a, uint32(fr)))
	if ie < 1073741824 {
		ih = ie
		ft = fr
		goto aQ
	}
	fu = fr
aR:
	r = fu
	jP = a9 + 1
c1:
	if o == 0 {
		goto X
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < jQ {
		goto X
	}
	jR = jQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = jR
	if jR != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
X:
	qR = m.G5
	jS = *(*int32)(unsafe.Add(a, uint32(qR)))
	if 1073741823 < jS {
		goto c2
	}
	qS = m.G5
	*(*int32)(unsafe.Add(a, uint32(qS))) = jS + 1
c2:
	if n == 0 {
		goto Y
	}
	jT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < jT {
		goto Y
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = jU
	if jU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Y:
	fA = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(fA)+87)))
	qU = m.G5
	if qT&4 != 0 {
		goto c3
	}
	j = r
	u = qU
Z:
	ke = m.G1
	rg = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[133])))
	fE = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[147])))
	rh = *(*int32)(unsafe.Add(a, uint32(fE)+12))
	cg = m.Env.X_PyDict_GetItem_KnownHash(m, rg, fE, rh)
	a = m.M
	if cg == 0 {
		goto c4
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < kf {
		at = cg
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = kf + 1
	at = cg
aS:
	ki = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ki {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ki + 1
c5:
	kj = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rl
	rm = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	ch = m.Env.PyObject_VectorcallMethod(m, rm, b+48, int32(-2147483646), int32(0))
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kk {
		goto aT
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kl
	if kl != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aT:
	km = 3162
	if ch != 0 {
		goto c6
	}
	ac = c
	ad = i
	ae = 0
	af = at
	ag = km
	ah = g
	ai = h
	aj = f
	ak = e
	al = d
	am = j
	an = u
	goto b
aU:
	if 1073741823 < fq {
		i = dS
		dV = dT
		ca = dU
		goto W
	}
	ib = fq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ib
	if ib != 0 {
		i = dS
		dV = dT
		ca = dU
		goto W
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	i = dS
	dV = dT
	ca = dU
	goto W
cW:
	dR = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if dR != 0 {
		goto c7
	}
	D = 0
	aw = c
	ax = D
	ay = D
	az = C
	aA = D
	aB = D
	aC = 3158
	aD = D
	aE = D
	aF = f
	aG = e
	aH = d
	aI = D
	aJ = D
	aK = D
	aL = D
	aM = D
	aN = D
	aO = D
	goto c
cX:
	h8 = h7 + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = h8
	h9 = 0
	fq = h8
	dS = C
	dT = h9
	dU = h9
	goto aU
c7:
	pI = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(pI)+112))
	if ia == 0 {
		b9 = 0
		ac = c
		ad = dR
		ae = C
		af = b9
		ag = 3158
		ah = b9
		ai = b9
		aj = f
		ak = e
		al = d
		am = b9
		an = b9
		goto b
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(C)))
	fq = pJ
	dS = dR
	dT = -1
	dU = ia
	goto aU
aa:
	ac = c
	ad = i
	ae = f0
	af = 0
	ag = f2
	ah = f1
	ai = f3
	aj = f
	ak = e
	al = d
	am = f4
	an = f5
	goto b
c8:
	f0 = mr
	f1 = fY
	f2 = 3180
	f3 = fZ
	f4 = ek
	f5 = ej
	goto aa
p:
	il = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < il {
		goto aV
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = im
	if im != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aV:
	pQ = m.G1
	in = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[150])))
	pR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	io = *(*int32)(unsafe.Add(a, uint32(pR)+72))
	if io == 0 {
		goto c9
	}
	pS = m.T0[io].(func(*base.Module, int32, int32) int32)(m, l0, in)
	a = m.M
	dX = pS
da:
	dY = 0
	if dX != 0 {
		goto db
	}
	fv = 0
	J = c
	K = n
	L = o
	N = b
	O = dY
	P = fv
	Q = fv
	R = l
	S = fv
	T = 3183
	U = g
	V = h
	W = f
	X = e
	Y = d
	goto a
cZ:
	ii = m.T0[ca].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ii != 0 {
		r = ii
		jP = a9
		goto c1
	}
	ij = m.Env.PyErr_Occurred(m)
	a = m.M
	if ij == 0 {
		goto p
	}
	pN = m.G27
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = Fn6436(m, ij, pO)
	a = m.M
	if pP != 0 {
		goto dc
	}
	ik = 0
	ac = c
	ad = i
	ae = ik
	af = ik
	ag = 3158
	ah = g
	ai = h
	aj = f
	ak = e
	al = d
	am = o
	an = n
	goto b
aQ:
	*(*int32)(unsafe.Add(a, uint32(ft))) = ih + 1
	fu = ft
	goto aR
c0:
	if id <= a9 {
		goto p
	}
	fs = *(*int32)(unsafe.Add(a, uint32(i+16+a9<<2)))
	ig = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < ig {
		fu = fs
		goto aR
	}
	ih = ig
	ft = fs
	goto aQ
dc:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
c9:
	pT = m.Env.PyObject_GetAttr(m, l0, in)
	a = m.M
	dX = pT
	goto da
db:
	pU = m.G5
	if dX != pU {
		E = dX
		goto q
	}
	ip = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ip {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ip + 1
dd:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	iq = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = pV
	ir = 0
	pW = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[149])))
	dZ = m.Env.PyObject_VectorcallMethod(m, pW, b+48, int32(-2147483646), ir)
	a = m.M
	Fn6378(m, c)
	a = m.M
	pX = m.G5
	if dZ != 0 {
		goto de
	}
	is = 0
	J = c
	K = n
	L = o
	N = b
	O = is
	P = pX
	Q = is
	R = l
	S = ir
	T = 3185
	U = g
	V = h
	W = f
	X = e
	Y = d
	goto a
q:
	p1 = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(p1)+uint32(_consts[151])))
	p2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iw = *(*int32)(unsafe.Add(a, uint32(p2)+72))
	if iw == 0 {
		goto df
	}
	p3 = m.T0[iw].(func(*base.Module, int32, int32) int32)(m, l0, iv)
	a = m.M
	d0 = p3
dg:
	if d0 != 0 {
		goto dh
	}
	ix = 0
	J = c
	K = n
	L = o
	N = b
	O = dY
	P = E
	Q = ix
	R = l
	S = ix
	T = 3187
	U = g
	V = h
	W = f
	X = e
	Y = d
	goto a
de:
	pY = m.G5
	it = *(*int32)(unsafe.Add(a, uint32(pY)))
	if 1073741823 < it {
		E = dZ
		goto q
	}
	pZ = m.G5
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(pZ))) = iu
	if iu != 0 {
		E = dZ
		goto q
	}
	p0 = m.G5
	m.Env.X_Py_Dealloc(m, p0)
	a = m.M
	E = dZ
	goto q
df:
	p4 = m.Env.PyObject_GetAttr(m, l0, iv)
	a = m.M
	d0 = p4
	goto dg
dh:
	p5 = m.G5
	if d0 != p5 {
		v = d0
		goto r
	}
	iy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iy {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iy + 1
di:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	iz = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = p6
	iA = 0
	p7 = *(*int32)(unsafe.Add(a, uint32(iz)+uint32(_consts[149])))
	d1 = m.Env.PyObject_VectorcallMethod(m, p7, b+48, int32(-2147483646), iA)
	a = m.M
	Fn6378(m, c)
	a = m.M
	p8 = m.G5
	if d1 != 0 {
		goto dj
	}
	jM = p8
	jN = iA
	jO = 3189
dk:
	J = c
	K = n
	L = o
	N = b
	O = 0
	P = E
	Q = jM
	R = l
	S = jN
	T = jO
	U = g
	V = h
	W = f
	X = e
	Y = d
	goto a
r:
	qc = m.G1
	iD = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[152])))
	qd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(qd)+72))
	if iE == 0 {
		goto dl
	}
	qe = m.T0[iE].(func(*base.Module, int32, int32) int32)(m, l0, iD)
	a = m.M
	d2 = qe
dm:
	if d2 != 0 {
		goto dn
	}
	J = c
	K = n
	L = o
	N = b
	O = dY
	P = E
	Q = v
	R = l
	S = 0
	T = 3191
	U = g
	V = h
	W = f
	X = e
	Y = d
	goto a
dj:
	p9 = m.G5
	iB = *(*int32)(unsafe.Add(a, uint32(p9)))
	if 1073741823 < iB {
		v = d1
		goto r
	}
	qa = m.G5
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(qa))) = iC
	if iC != 0 {
		v = d1
		goto r
	}
	qb = m.G5
	m.Env.X_Py_Dealloc(m, qb)
	a = m.M
	v = d1
	goto r
dl:
	qf = m.Env.PyObject_GetAttr(m, l0, iD)
	a = m.M
	d2 = qf
	goto dm
dn:
	qg = m.G5
	if d2 != qg {
		F = d2
		goto s
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iF {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iF + 1
do:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	iG = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qh
	qi = *(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[149])))
	d3 = m.Env.PyObject_VectorcallMethod(m, qi, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn6378(m, c)
	a = m.M
	qj = m.G5
	if d3 != 0 {
		goto dp
	}
	jM = v
	jN = qj
	jO = 3193
	goto dk
s:
	qn = m.G5
	if E != qn {
		goto dq
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iJ {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iJ + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	iK = m.G1
	qo = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qo
	qp = *(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[149])))
	iL = m.Env.PyObject_VectorcallMethod(m, qp, b+48, int32(-2147483646), int32(0))
	a = m.M
	Fn6378(m, c)
	a = m.M
	qq = m.G5
	if iL != 0 {
		goto ds
	}
	J = c
	K = n
	L = o
	N = b
	O = 0
	P = qq
	Q = v
	R = l
	S = F
	T = 3195
	U = g
	V = h
	W = f
	X = e
	Y = d
	goto a
dp:
	qk = m.G5
	iH = *(*int32)(unsafe.Add(a, uint32(qk)))
	if 1073741823 < iH {
		F = d3
		goto s
	}
	ql = m.G5
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ql))) = iI
	if iI != 0 {
		F = d3
		goto s
	}
	qm = m.G5
	m.Env.X_Py_Dealloc(m, qm)
	a = m.M
	F = d3
	goto s
t:
	iP = m.G1
	qt = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[133])))
	fx = *(*int32)(unsafe.Add(a, uint32(iP)+uint32(_consts[144])))
	qu = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	cb = m.Env.X_PyDict_GetItem_KnownHash(m, qt, fx, qu)
	a = m.M
	if cb == 0 {
		goto dt
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < iQ {
		aV = cb
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = iQ + 1
	aV = cb
aW:
	qy = m.G1
	iT = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[153])))
	qz = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(qz)+72))
	if iU == 0 {
		goto du
	}
	qA = m.T0[iU].(func(*base.Module, int32, int32) int32)(m, aV, iT)
	a = m.M
	G = qA
dv:
	if G != 0 {
		goto dw
	}
	bL = 0
	aw = c
	ax = n
	ay = o
	az = aV
	aA = bL
	aB = bL
	aC = 3196
	aD = g
	aE = h
	aF = f
	aG = e
	aH = d
	aI = aa
	aJ = bL
	aK = bL
	aL = bL
	aM = bL
	aN = F
	aO = v
	goto c
aX:
	if 1073741823 < fw {
		aa = d4
		goto t
	}
	iO = fw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = iO
	if iO != 0 {
		aa = d4
		goto t
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	aa = d4
	goto t
dq:
	iM = *(*int32)(unsafe.Add(a, uint32(E)))
	if iM <= 1073741823 {
		goto dx
	}
	aa = E
	goto t
ds:
	qr = m.G5
	qs = *(*int32)(unsafe.Add(a, uint32(qr)))
	fw = qs
	d4 = iL
	goto aX
dx:
	iN = iM + 1
	*(*int32)(unsafe.Add(a, uint32(E))) = iN
	fw = iN
	d4 = E
	goto aX
aY:
	dg = c
	dh = n
	di = o
	dj = b
	dk = dY
	dl = l
	dm = 3196
	dn = g
	do = h
	dp = f
	dq = e
	dr = d
	ds = aa
	dt = F
	du = v
	goto g
dt:
	iR = m.Env.PyErr_Occurred(m)
	a = m.M
	if iR == 0 {
		goto dy
	}
	qv = m.G17
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	qx = m.Env.PyErr_GivenExceptionMatches(m, iR, qw)
	a = m.M
	if qx == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dy:
	iS = Fn6409(m, fx)
	a = m.M
	if iS == 0 {
		goto aY
	}
	aV = iS
	goto aW
du:
	qB = m.Env.PyObject_GetAttr(m, aV, iT)
	a = m.M
	G = qB
	goto dv
dw:
	iV = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iV {
		goto aZ
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iW
	if iW != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aZ:
	qC = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(qC)+uint32(_consts[154])))
	qD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(qD)+72))
	if iY == 0 {
		goto dz
	}
	qE = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, l0, iX)
	a = m.M
	as = qE
dA:
	if as != 0 {
		goto dB
	}
	ms = c
	mt = n
	mu = o
	mv = 0
	mw = G
	mx = 3198
	my = g
	mz = h
	mA = f
	mB = e
	mC = aa
	mD = F
	mE = v
	goto as
dz:
	qF = m.Env.PyObject_GetAttr(m, l0, iX)
	a = m.M
	as = qF
	goto dA
dB:
	iZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iZ {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iZ + 1
dC:
	i0 = m.G1
	qG = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qG
	qH = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	i1 = 0
	aW = m.Env.PyObject_VectorcallMethod(m, qH, b+48, int32(-2147483646), i1)
	a = m.M
	i2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i2 {
		goto a0
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i3
	if i3 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a0:
	if aW != 0 {
		goto dD
	}
	i4 = 0
	i8 = 3202
	i9 = i1
	ja = i4
	jb = i4
dE:
	jc = 0
	aw = c
	ax = n
	ay = o
	az = as
	aA = jc
	aB = G
	aC = i8
	aD = g
	aE = h
	aF = f
	aG = e
	aH = d
	aI = aa
	aJ = i9
	aK = ja
	aL = jb
	aM = jc
	aN = F
	aO = v
	goto c
dF:
	jd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jd {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jd + 1
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	je = m.G1
	qK = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qK
	jf = 0
	qL = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[149])))
	ba = m.Env.PyObject_VectorcallMethod(m, qL, b+48, int32(-2147483646), jf)
	a = m.M
	Fn6378(m, c)
	a = m.M
	if ba != 0 {
		goto dH
	}
	jg = 0
	aw = c
	ax = n
	ay = o
	az = as
	aA = jg
	aB = G
	aC = 3204
	aD = g
	aE = h
	aF = f
	aG = e
	aH = d
	aI = aa
	aJ = jf
	aK = jg
	aL = aW
	aM = a4
	aN = F
	aO = v
	goto c
dD:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i5 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i5 + 1
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	i6 = m.G1
	qI = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qI
	i7 = 0
	qJ = *(*int32)(unsafe.Add(a, uint32(i6)+uint32(_consts[149])))
	a4 = m.Env.PyObject_VectorcallMethod(m, qJ, b+48, int32(-2147483646), i7)
	a = m.M
	Fn6378(m, c)
	a = m.M
	if a4 != 0 {
		goto dF
	}
	i8 = 3203
	i9 = i7
	ja = 0
	jb = aW
	goto dE
dH:
	jh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < jh {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = jh + 1
dJ:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	ji = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qM
	jj = 0
	jk = -2147483646
	qN = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[149])))
	bM = m.Env.PyObject_VectorcallMethod(m, qN, b+48, jk, jj)
	a = m.M
	Fn6378(m, c)
	a = m.M
	if bM == 0 {
		aw = c
		ax = n
		ay = o
		az = as
		aA = 0
		aB = G
		aC = 3205
		aD = g
		aE = h
		aF = f
		aG = e
		aH = d
		aI = aa
		aJ = jj
		aK = ba
		aL = aW
		aM = a4
		aN = F
		aO = v
		goto c
	}
	qO = *(*int32)(unsafe.Add(a, uint32(G)+4))
	qP = m.G22
	if qO == qP {
		goto dK
	}
	bN = 0
	a5 = G
	d5 = jk
	d6 = b + 48 | 4
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bN
	qQ = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[157])))
	if bb != 0 {
		goto dL
	}
	jF = as
	jG = bN
	jH = a5
	jI = bM
	jJ = ba
	jK = aW
	jL = a4
dM:
	f6 = c
	f7 = n
	f8 = o
	f9 = jF
	ga = jG
	gb = jH
	gc = 3196
	gd = g
	ge = h
	gf = f
	gg = e
	gh = d
	gi = aa
	gj = jI
	gk = jJ
	gl = jK
	gm = jL
	gn = F
	gp = v
	goto bP
dK:
	cc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(G)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < jl {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = jl + 1
dN:
	jm = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < jm {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = jm + 1
dO:
	fy = 3
	fz = b + 48
	jn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jn {
		bN = cd
		a5 = cc
		d5 = fy
		d6 = fz
		goto ab
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jo
	if jo != 0 {
		bN = cd
		a5 = cc
		d5 = fy
		d6 = fz
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	bN = cd
	a5 = cc
	d5 = fy
	d6 = fz
	goto ab
dP:
	dv = c
	dw = n
	dx = o
	nw = b
	dy = 0
	dz = aa
	dA = v
	e7 = l
	dB = F
	dC = g
	dD = h
	dE = f
	dF = e
	dG = d
	nx = jq
	goto bL
dL:
	jp = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jp {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = jp + 1
dQ:
	jq = m.Env.PyObject_Vectorcall(m, a5, d6, d5, bb)
	a = m.M
	Fn6378(m, bN)
	a = m.M
	jr = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < jr {
		goto a1
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = js
	if js != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a1:
	jt = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < jt {
		goto a2
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ju
	if ju != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
a2:
	jv = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < jv {
		goto a3
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = jw
	if jw != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a3:
	jx = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < jx {
		goto a4
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = jy
	if jy != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
a4:
	jz = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < jz {
		goto a5
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = jA
	if jA != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
a5:
	jB = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < jB {
		goto a6
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = jC
	if jC != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
a6:
	jD = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < jD {
		goto a7
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = jE
	if jE != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
a7:
	if jq != 0 {
		goto dP
	}
	bc = 0
	jF = bc
	jG = bc
	jH = bc
	jI = bc
	jJ = bc
	jK = bc
	jL = bc
	goto dM
c3:
	qV = m.G32
	if fA == qV {
		goto dR
	}
	qW = m.G37
	if fA != qW {
		goto dS
	}
	jV = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if jV != 2 {
		ce = jV
		goto a8
	}
	jW = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(jW)))
	jX = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < jX {
		jY = jW
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = jX + 1
	qX = *(*int32)(unsafe.Add(a, uint32(r)+12))
	jY = qX
dT:
	d8 = *(*int32)(unsafe.Add(a, uint32(jY)+4))
	jZ = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < jZ {
		aX = d7
		aY = d8
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = jZ + 1
	aX = d7
	aY = d8
e:
	ka = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ka {
		goto a9
	}
	kb = ka + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = kb
	if kb != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
a9:
	rd = m.G5
	kc = *(*int32)(unsafe.Add(a, uint32(rd)))
	if 1073741823 < kc {
		j = aX
		u = aY
		goto Z
	}
	re = m.G5
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(re))) = kd
	if kd != 0 {
		j = aX
		u = aY
		goto Z
	}
	rf = m.G5
	m.Env.X_Py_Dealloc(m, rf)
	a = m.M
	j = aX
	u = aY
	goto Z
dS:
	fC = 3161
	q8 = m.G5
	ab = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if ab == 0 {
		mM = c
		mN = i
		mO = fC
		mP = g
		mQ = h
		mR = f
		mS = e
		mT = d
		mU = r
		mV = q8
		goto bN
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(q9)+112))
	bd = m.T0[fD].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	if bd != 0 {
		goto dU
	}
	mG = 0
	goto ap
dV:
	d9 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	j5 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < j5 {
		goto dW
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = j5 + 1
dW:
	ea = *(*int32)(unsafe.Add(a, uint32(r)+20))
	j6 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < j6 {
		aX = d9
		aY = ea
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = j6 + 1
	aX = d9
	aY = ea
	goto e
a8:
	if ce < 3 {
		goto dX
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	qY = m.G1
	qZ = m.G26
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = m.Env.PyErr_Format(m, q0, qY+104471, b)
	a = m.M
	j1 = 0
	q2 = m.G5
	ac = c
	ad = i
	ae = j1
	af = j1
	ag = 3161
	ah = g
	ai = h
	aj = f
	ak = e
	al = d
	am = r
	an = q2
	goto b
dR:
	j0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if j0 == 2 {
		goto dV
	}
	ce = j0
	goto a8
dX:
	fB = 0
	j2 = 3161
	q3 = m.G5
	if !(fB <= ce) {
		ac = c
		ad = i
		ae = fB
		af = 0
		ag = j2
		ah = g
		ai = h
		aj = f
		ak = e
		al = d
		am = r
		an = q3
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ce
	j3 = m.G1
	if ce == 1 {
		goto dY
	}
	j4 = 21106
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j3 + j4
	q4 = m.G26
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = m.Env.PyErr_Format(m, q5, j3+41674, b+16)
	a = m.M
	q7 = m.G5
	ac = c
	ad = i
	ae = fB
	af = 0
	ag = j2
	ah = g
	ai = h
	aj = f
	ak = e
	al = d
	am = r
	an = q7
	goto b
dY:
	j4 = 104795
	goto dZ
dU:
	cf = m.T0[fD].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	if cf == 0 {
		mG = 1
		goto ap
	}
	j7 = 0
	ra = m.T0[fD].(func(*base.Module, int32) int32)(m, ab)
	a = m.M
	rb = Fn6601(m, ra)
	a = m.M
	rc = m.G5
	if !(j7 <= rb) {
		cq = c
		bi = i
		cr = bd
		cs = cf
		ct = ab
		cu = fC
		cv = g
		cw = h
		cx = f
		cy = e
		cz = d
		cA = r
		cB = 0
		cC = j7
		cD = rc
		goto f
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < j8 {
		aX = bd
		aY = cf
		goto e
	}
	j9 = j8 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = j9
	if j9 != 0 {
		aX = bd
		aY = cf
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	aX = bd
	aY = cf
	goto e
c4:
	kg = m.Env.PyErr_Occurred(m)
	a = m.M
	if kg == 0 {
		goto d0
	}
	ri = m.G17
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = m.Env.PyErr_GivenExceptionMatches(m, kg, rj)
	a = m.M
	if rk == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d0:
	kh = Fn6409(m, fE)
	a = m.M
	if kh == 0 {
		goto ar
	}
	at = kh
	goto aS
c6:
	rn = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ro = m.G22
	if rn == ro {
		goto d1
	}
	bO = 0
	ci = at
	kr = -2147483646
	ks = ic
d2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ch
	rp = m.G1
	rq = *(*int32)(unsafe.Add(a, uint32(rp)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rq
	p = Fn6392(m, ci, ks, kr)
	a = m.M
	if bO == 0 {
		goto ac
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kt {
		goto ac
	}
	ku = kt + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ku
	if ku != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ac:
	kv = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kv {
		goto ba
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kw
	if kw != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ba:
	kx = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kx {
		goto bb
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ky
	if ky != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
bb:
	fH = 0
	if p != 0 {
		goto d3
	}
	ee = km
	ef = g
	eg = h
	eh = j
	ei = u
ad:
	md = 0
	me = ee
	mf = ef
	mg = eg
	mh = eh
	mi = ei
d4:
	mj = md
	mk = 0
	ml = me
	mm = mf
	mn = mg
	mo = mh
	mp = mi
d5:
	mq = 0
	cq = c
	bi = i
	cr = mj
	cs = mq
	ct = mk
	cu = ml
	cv = mm
	cw = mn
	cx = f
	cy = e
	cz = d
	cA = mo
	cB = fH
	cC = mq
	cD = mp
	goto f
d1:
	fF = *(*int32)(unsafe.Add(a, uint32(at)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(at)+12))
	kn = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < kn {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = kn + 1
d6:
	ko = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < ko {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = ko + 1
d7:
	kp = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < kp {
		goto bc
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = kq
	if kq != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bc:
	bO = fG
	ci = fF
	kr = 3
	ks = b + 48
	goto d2
bd:
	mr = 0
	sI = m.Env.PyDict_SetItem(m, f, ej, ek)
	a = m.M
	if mr <= sI {
		n = ej
		o = ek
		g = fY
		h = fZ
		a9 = jP
		goto cY
	}
	goto c8
d3:
	if h == 0 {
		goto ae
	}
	kz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < kz {
		goto ae
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = kA
	if kA != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ae:
	rr = m.G5
	if p != rr {
		goto d8
	}
	bP = u
u:
	rz = m.G5
	if bP == rz {
		goto d9
	}
	ej = bP
	ek = j
	fY = g
	fZ = p
	goto bd
be:
	ee = mb
	ef = g
	eg = p
	eh = j
	ei = mc
	goto ad
d8:
	kB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kB {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = kB + 1
ea:
	kC = m.G1
	rs = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rs
	rt = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	y = m.Env.PyObject_VectorcallMethod(m, rt, b+48, int32(-2147483646), int32(0))
	a = m.M
	kD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kD {
		goto bf
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = kE
	if kE != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bf:
	kF = 3164
	if y == 0 {
		mb = kF
		mc = u
		goto be
	}
	ru = m.G12
	if y == ru {
		goto bg
	}
	rv = m.G11
	if y == rv {
		goto bg
	}
	rw = m.G5
	if y != rw {
		goto eb
	}
bg:
	rx = m.G12
	kI = base.B2i32(y == rx)
ec:
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if kI != 0 {
		goto ed
	}
	if 1073741823 < be {
		goto bh
	}
	kJ = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = kJ
	if kJ != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bh:
	kK = *(*int32)(unsafe.Add(a, uint32(u)))
	if kK <= 1073741823 {
		goto ee
	}
	bP = u
	goto u
eb:
	kG = 0
	kH = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if kG <= kH {
		kI = kH
		goto ec
	}
	ac = c
	ad = i
	ae = kG
	af = y
	ag = kF
	ah = g
	ai = p
	aj = f
	ak = e
	al = d
	am = j
	an = u
	goto b
bi:
	if 1073741823 < fI {
		bP = eb
		goto u
	}
	kM = fI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kM
	if kM != 0 {
		bP = eb
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	bP = eb
	goto u
ed:
	if 1073741823 < be {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = be + 1
	if be == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
af:
	ry = *(*int32)(unsafe.Add(a, uint32(u)))
	eb = y
	fI = ry
	goto bi
ee:
	kL = kK + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = kL
	eb = u
	fI = kL
	goto bi
d9:
	kN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	rA = m.G10
	rB = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[135])))
	if kN == rA {
		goto ef
	}
	rC = m.G38
	if kN != rC {
		goto eg
	}
ef:
	rD = Fn6538(m, j, kO)
	a = m.M
	H = rD
eh:
	fJ = 3166
	rF = m.G5
	if H == 0 {
		l9 = fJ
		ma = rF
		goto ei
	}
	rG = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[138])))
	rH = m.G5
	if cj != rH {
		goto ej
	}
	rI = m.G5
	if H != rI {
		goto v
	}
	ck = 1
w:
	kS = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < kS {
		goto bj
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = kT
	if kT != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bj:
	if ck == 0 {
		lx = g
		goto bk
	}
	rU = m.G5
	k = Fn6660(m, d, j)
	a = m.M
	if k != 0 {
		goto ek
	}
	l9 = 3168
	ma = rU
ei:
	mb = l9
	mc = ma
	goto be
eg:
	rE = m.Env.PyObject_GetItem(m, j, kO)
	a = m.M
	H = rE
	goto eh
el:
	rT = m.Env.PyUnicode_Equal(m, H, cj)
	a = m.M
	ck = base.B2i32(rT != 0)
	goto w
v:
	rM = m.G5
	aZ = m.Env.PyObject_RichCompare(m, H, cj, int32(2))
	a = m.M
	if aZ != 0 {
		goto em
	}
	fL = 0
	cq = c
	bi = i
	cr = fL
	cs = H
	ct = fL
	cu = fJ
	cv = g
	cw = p
	cx = f
	cy = e
	cz = d
	cA = j
	cB = fH
	cC = fL
	cD = rM
	goto f
ej:
	fK = *(*int32)(unsafe.Add(a, uint32(H)+4))
	rJ = m.G23
	if fK == rJ {
		goto v
	}
	rK = m.G24
	if fK != rK {
		goto en
	}
	if H != cj {
		goto v
	}
	ck = 1
	goto w
en:
	rL = m.G25
	if fK != rL {
		goto v
	}
	if H != cj {
		goto el
	}
	ck = 1
	goto w
em:
	rN = m.G12
	if aZ == rN {
		goto bl
	}
	rO = m.G11
	if aZ == rO {
		goto bl
	}
	rP = m.G5
	if aZ != rP {
		goto eo
	}
bl:
	rQ = m.G12
	fM = base.B2i32(aZ == rQ)
ep:
	kP = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kP {
		goto bm
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kQ
	if kQ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bm:
	kR = 0
	rS = m.G5
	if kR <= fM {
		ck = fM
		goto w
	}
	mX = c
	mY = i
	mZ = kR
	m0 = H
	m1 = 0
	m2 = fJ
	m3 = g
	m4 = p
	m5 = f
	m6 = e
	m7 = d
	m8 = j
	m9 = rS
	goto bO
eo:
	rR = m.Env.PyObject_IsTrue(m, aZ)
	a = m.M
	fM = rR
	goto ep
eq:
	fW = 0
	Fn6447(m, co, fW, fW)
	a = m.M
	l7 = *(*int32)(unsafe.Add(a, uint32(co)))
	sF = m.G5
	if 1073741823 < l7 {
		fX = sF
		goto bn
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = l8
	sG = m.G5
	if l8 != 0 {
		fX = sG
		goto bn
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
	sH = m.G5
	fX = sH
bn:
	ac = c
	ad = i
	ae = fW
	af = 0
	ag = fR
	ah = bf
	ai = bg
	aj = f
	ak = e
	al = d
	am = w
	an = fX
	goto b
bo:
	cq = c
	bi = i
	cr = lU
	cs = 0
	ct = lV
	cu = lW
	cv = lX
	cw = lY
	cx = f
	cy = e
	cz = d
	cA = lZ
	cB = l4
	cC = l5
	cD = l6
	goto f
ag:
	sh = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(sh)+uint32(_consts[160])))
	fR = 3176
	sj = m.G5
	av = Fn6391(m, si)
	a = m.M
	if av != 0 {
		goto er
	}
	ee = fR
	ef = bf
	eg = bg
	eh = w
	ei = sj
	goto ad
bk:
	w = j
	bf = lx
	bg = p
	goto ag
ek:
	if g == 0 {
		goto ah
	}
	kU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kU {
		goto ah
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kV
	if kV != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ah:
	kW = m.G5
	if k == kW {
		lx = kW
		goto bk
	}
	kX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kX {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = kX + 1
es:
	kY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < kY {
		goto bp
	}
	kZ = kY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = kZ
	if kZ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
bp:
	k0 = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[133])))
	fN = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[147])))
	rW = *(*int32)(unsafe.Add(a, uint32(fN)+12))
	cl = m.Env.X_PyDict_GetItem_KnownHash(m, rV, fN, rW)
	a = m.M
	if cl == 0 {
		goto et
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < k1 {
		au = cl
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cl))) = k1 + 1
	au = cl
bq:
	k4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < k4 {
		goto eu
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = k4 + 1
eu:
	k5 = m.G1
	r2 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r2
	r3 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k
	cm = m.Env.PyObject_VectorcallMethod(m, r3, b+48, int32(-2147483646), int32(0))
	a = m.M
	k6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < k6 {
		goto br
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = k7
	if k7 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
br:
	k8 = 3171
	r4 = m.G5
	if cm != 0 {
		goto ev
	}
	k9 = 0
	lU = k9
	lV = k9
	lW = k8
	lX = k
	lY = p
	lZ = k
	l4 = fH
	l5 = au
	l6 = r4
	goto bo
bs:
	ee = 3171
	ef = k
	eg = p
	eh = k
	ei = lw
	goto ad
et:
	k2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if k2 == 0 {
		goto ew
	}
	rX = m.G17
	rY = *(*int32)(unsafe.Add(a, uint32(rX)))
	rZ = m.G5
	r0 = m.Env.PyErr_GivenExceptionMatches(m, k2, rY)
	a = m.M
	if r0 == 0 {
		lw = rZ
		goto bs
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ew:
	r1 = m.G5
	k3 = Fn6409(m, fN)
	a = m.M
	if k3 == 0 {
		lw = r1
		goto bs
	}
	au = k3
	goto bq
ev:
	r5 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	r6 = m.G22
	if r5 == r6 {
		goto ex
	}
	bQ = 0
	le = -2147483646
	lf = ic
	cn = au
ey:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cm
	r7 = m.G1
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r8
	ap = Fn6392(m, cn, lf, le)
	a = m.M
	if bQ == 0 {
		goto ai
	}
	lg = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < lg {
		goto ai
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = lh
	if lh != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ai:
	li = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < li {
		goto bt
	}
	lj = li + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lj
	if lj != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bt:
	lk = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < lk {
		goto bu
	}
	ll = lk + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ll
	if ll != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bu:
	lm = 0
	r9 = m.G5
	if ap != 0 {
		goto ez
	}
	f0 = lm
	f1 = k
	f2 = k8
	f3 = p
	f4 = k
	f5 = r9
	goto aa
ex:
	fO = *(*int32)(unsafe.Add(a, uint32(au)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(au)+12))
	la = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < la {
		goto eA
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = la + 1
eA:
	lb = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < lb {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(fO))) = lb + 1
eB:
	lc = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < lc {
		goto bv
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ld
	if ld != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bv:
	bQ = fP
	le = 3
	lf = b + 48
	cn = fO
	goto ey
ez:
	ln = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ln {
		goto bw
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = lo
	if lo != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
bw:
	lp = m.G5
	if ap == lp {
		w = k
		bf = k
		bg = lp
		goto ag
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < lq {
		goto eC
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = lq + 1
eC:
	lr = m.G1
	sa = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = sa
	sb = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ap
	fQ = m.Env.PyObject_VectorcallMethod(m, sb, b+48, int32(-2147483646), int32(0))
	a = m.M
	ls = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ls {
		goto bx
	}
	lt = ls + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = lt
	if lt != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bx:
	sc = m.G5
	if fQ == 0 {
		f0 = lm
		f1 = k
		f2 = 3173
		f3 = ap
		f4 = k
		f5 = sc
		goto aa
	}
	sd = m.G5
	lu = *(*int32)(unsafe.Add(a, uint32(sd)))
	if 1073741823 < lu {
		goto by
	}
	se = m.G5
	lv = lu + -1
	*(*int32)(unsafe.Add(a, uint32(se))) = lv
	if lv != 0 {
		goto by
	}
	sf = m.G5
	m.Env.X_Py_Dealloc(m, sf)
	a = m.M
by:
	sg = m.G5
	if fQ != sg {
		ej = fQ
		ek = k
		fY = k
		fZ = ap
		goto bd
	}
	w = k
	bf = k
	bg = ap
	goto ag
er:
	fS = *(*int32)(unsafe.Add(a, uint32(w)+4))
	sk = m.G25
	if fS != sk {
		goto eD
	}
	ly = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ly {
		a0 = w
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ly + 1
	a0 = w
bz:
	lz = m.G1
	sx = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sx
	sy = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sy
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a0
	lA = *(*int32)(unsafe.Add(a, uint32(a0)+16))
	sz = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	sA = m.G5
	bR = Fn6531(m, b+48, 3, sz+56, lA<<25>>31+int32(uint32(lA)>>2)&7)
	a = m.M
	if bR != 0 {
		goto eE
	}
	mj = av
	mk = a0
	ml = 3177
	mm = bf
	mn = bg
	mo = w
	mp = sA
	goto d5
eD:
	sl = m.G24
	if fS != sl {
		goto eF
	}
	sm = m.G24
	sn = *(*int32)(unsafe.Add(a, uint32(sm)+44))
	so = m.T0[sn].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	ec = so
bA:
	sw = m.G5
	if ec != 0 {
		a0 = ec
		goto bz
	}
	md = av
	me = 3177
	mf = bf
	mg = bg
	mh = w
	mi = sw
	goto d4
eF:
	sp = m.G23
	if fS == sp {
		sq = m.G23
		sr = *(*int32)(unsafe.Add(a, uint32(sq)+44))
		ss = m.T0[sr].(func(*base.Module, int32) int32)(m, w)
		a = m.M
		ec = ss
		goto bA
	}
	st = m.G1
	su = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[163])))
	sv = m.Env.PyObject_Format(m, w, su)
	a = m.M
	ec = sv
	goto bA
eE:
	lB = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < lB {
		goto bB
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = lC
	if lC != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bB:
	sB = *(*int32)(unsafe.Add(a, uint32(av)+4))
	sC = m.G22
	if sB == sC {
		goto eG
	}
	lH = -2147483647
	bS = av
	ed = 0
	lI = b + 104
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ed
	lJ = m.G1
	sD = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = sD
	bh = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[165])))
	if bh != 0 {
		goto eI
	}
	lR = bS
	lS = bR
	lT = ed
eJ:
	sE = m.G5
	lU = lR
	lV = 0
	lW = fR
	lX = bf
	lY = bg
	lZ = w
	l4 = lS
	l5 = lT
	l6 = sE
	goto bo
eG:
	fT = *(*int32)(unsafe.Add(a, uint32(av)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(av)+12))
	lD = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < lD {
		goto eK
	}
	*(*int32)(unsafe.Add(a, uint32(fU))) = lD + 1
eK:
	lE = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < lE {
		goto eL
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = lE + 1
eL:
	lF = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < lF {
		goto bC
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = lG
	if lG != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
bC:
	lH = 2
	bS = fT
	ed = fU
	lI = b + 100
	goto eH
eI:
	lK = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < lK {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(bh))) = lK + 1
eM:
	co = m.Env.PyObject_Vectorcall(m, bS, lI, lH, bh)
	a = m.M
	Fn6378(m, ed)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < lL {
		goto bD
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = lM
	if lM != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bD:
	lN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < lN {
		goto bE
	}
	lO = lN + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = lO
	if lO != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
bE:
	lP = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < lP {
		goto bF
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = lQ
	if lQ != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bF:
	if co != 0 {
		goto eq
	}
	fV = 0
	lR = fV
	lS = fV
	lT = fV
	goto eJ
bT:
	mK = 104795
	goto bU
}
