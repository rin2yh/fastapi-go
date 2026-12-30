//go:build !arm64 && !amd64

package p13

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p12"
	"unsafe"
)

func Fn588(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn589(m)
	return a
}
func Fn5556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var gB, ZT, b, wj, jy, wk, ZU, wl, wm, gC, ZV, ZW, wn, wo, wp, wq int32
	var wr, ws, i, wt, ZX, n5, ZY, gD, wu, wv, ZZ, Z0, Z1, ww, ct, Z2 int32
	var Z3, n6, n7, wx, wy, wz, wA, e3, gE, wB, wC, wD, Z4, wE, wF, wG int32
	var wH, d, wI, jz, Z5, Z6, Z7, wJ, Z8, n8, wK, ao, b0, a8, gF, n9 int32
	var wL, Z9, aaa, wM, oa, aab, aac, bF, wN, wO, aad, wP, wQ, ob, oc, wR int32
	var wS, wT, wU, f, od, wV, wW, wX, aae, wY, aaf, wZ, aag, aah, e, w0 int32
	var g, aq, jA, aai, aaj, d9, w1, w2, aak, aal, w3, w4, jB, aam, w5, gG int32
	var bG, oe, of, w6, w7, og, w8, aX, t, aan, aao, w9, jC, aap, oh, xa int32
	var oi, xb, xc, oj, jD, aaq, ok, xd, aar, aas, aat, gH, xe, xf, xg, xh int32
	var aau, ol, aav, gI, xi, xj, aaw, aax, aay, xk, cu, aaz, xl, aaA, xm, aaB int32
	var aaC, cv, xn, e4, xo, xp, aaD, aaE, om, gJ, xq, xr, on, oo, xs, xt int32
	var c3, jE, jF, aaF, aaG, ea, xu, j, jG, xv, xw, xx, xy, xz, xA, xB int32
	var jH, xC, aaH, op, aaI, gK, xD, xE, aaJ, aaK, aaL, xF, cw, aaM, xG, aaN int32
	var xH, aaO, aaP, oq, xI, e5, xJ, xK, or, aaQ, aaR, os, gL, xL, xM, ot int32
	var ou, ov, xN, xO, c4, jI, jJ, aaS, x, xP, xQ, ow, xR, xS, ox, av int32
	var al, ax, oy, aaT, xT, aaU, aaV, xU, jK, e6, aaW, aaX, c5, jL, aaY, aaZ int32
	var oz, gM, xV, xW, oA, oB, xX, xY, jM, c6, jN, aa0, aa1, xZ, aa2, eb int32
	var x0, gN, aa3, x1, x2, x3, x4, gO, x5, x6, x7, x8, oC, aa4, aa5, x9 int32
	var aa6, ya, aa7, yb, aa8, aa9, bH, aba, abb, abc, abd, yc, yd, aB, ye, yf int32
	var yg, gP, abe, abf, c7, abg, abh, oD, oE, yh, yi, yj, yk, e7, jO, yl int32
	var ym, oF, abi, abj, gQ, yn, abk, yo, gR, oG, yp, yq, yr, ys, yt, yu int32
	var yv, gS, gT, yw, yx, abl, yy, abm, yz, abn, abo, bv, oH, yA, abp, abq int32
	var yB, yC, jP, gU, abr, yD, gV, bw, oI, yE, yF, yG, cx, bl, abs, abt int32
	var yH, jQ, abu, oJ, yI, oK, yJ, oL, yK, oM, abv, yL, yM, abw, abx, aby int32
	var cy, yN, yO, abz, yP, abA, yQ, abB, abC, bI, yR, yS, ec, yT, abD, abE int32
	var yU, yV, jR, e8, abF, yW, gW, yX, yY, yZ, y0, y1, y2, y3, y4, y5 int32
	var y6, y7, y8, y9, za, bd, oN, zb, zc, ed, abG, abH, zd, jS, abI, oO int32
	var ze, oP, zf, oQ, zg, oR, abJ, zh, zi, abK, abL, abM, c8, zj, zk, aD int32
	var zl, zm, oS, zn, abN, zo, abO, zp, abP, abQ, ee, zq, zr, zs, b1, zt int32
	var zu, abR, abS, zv, jT, e9, abT, jU, abU, abV, abW, zw, c9, zx, abX, abY int32
	var abZ, zy, zz, zA, zB, gX, zC, zD, oT, ab0, ab1, oU, gY, zE, zF, oV int32
	var oW, oX, zG, zH, jV, jW, fa, ab2, zI, ab3, ef, zJ, ab4, gZ, oY, zK int32
	var zL, zM, zN, oZ, zO, zP, o0, g0, zQ, zR, ab5, zS, ab6, zT, ab7, ab8 int32
	var eg, o1, zU, zV, g1, zW, zX, zY, zZ, z0, z1, z2, z3, z4, z5, z6 int32
	var jX, fb, z7, g2, ab9, aca, b2, acb, g3, fc, acc, acd, ace, o2, acf, acg int32
	var z8, g4, o3, ach, z9, aci, acj, ack, acl, acm, acn, aco, acp, acq, acr, acs int32
	var jY, bJ, act, jZ, acu, acv, acw, Aa, cz, o4, acx, Ab, acy, acz, acA, acB int32
	var acC, acD, acE, acF, acG, acH, acI, j0, j1, cA, j2, acJ, acK, acL, acM, acN int32
	var acO, acP, Ac, Ad, o5, o6, o7, j3, Ae, Af, Ag, fd, aU, Ah, Ai, Aj int32
	var Ak, Al, Am, o8, acQ, acR, o9, g5, An, Ao, pa, pb, pc, Ap, Aq, fe int32
	var j4, j5, Ar, acS, eh, As, acT, acU, At, Au, Av, Aw, pd, Ax, Ay, pe int32
	var Az, AA, AB, AC, g6, pf, AD, AE, g7, j6, j7, j8, AF, acV, acW, acX int32
	var AG, AH, AI, ff, pg, AJ, AK, AL, acY, acZ, ph, g8, g9, AM, AN, pi int32
	var pj, AO, AP, da, fg, j9, ka, AQ, ac0, ha, AR, ac1, AS, ac2, AT, AU int32
	var pk, AV, AW, AX, AY, AZ, A0, A1, A2, A3, A4, pl, hb, pm, A5, A6 int32
	var fh, ei, pn, A7, A8, A9, Ba, Bb, Bc, Bd, Be, Bf, Bg, Bh, Bi, po int32
	var pp, pq, pr, ps, pt, pu, kb, kc, kd, ke, kf, kg, kh, ki, aY, ej int32
	var ek, hc, pv, pw, db, px, py, pz, pA, pB, pC, pD, pE, pF, pG, pH int32
	var pI, a5, bK, Bj, Bk, Bl, ac3, Bm, ac4, ac5, Bn, fi, kj, Bo, Bp, hd int32
	var he, Bq, Br, ac6, Bs, Bt, ac7, pJ, ac8, hf, Bu, Bv, ac9, ada, adb, Bw int32
	var cB, adc, Bx, add, By, ade, adf, b3, kk, kl, Bz, BA, pK, hg, dc, adg int32
	var adh, pL, hh, BB, BC, pM, pN, BD, BE, km, el, kn, adi, b4, ko, BF int32
	var BG, BH, BI, BJ, BK, adj, adk, adl, adm, BL, BM, hi, BN, BO, BP, BQ int32
	var BR, BS, BT, BU, BV, BW, BX, BY, BZ, adn, pO, ado, hj, B0, B1, adp int32
	var adq, adr, B2, bL, B3, ads, B4, adt, B5, adu, adv, b5, kp, B6, B7, B8 int32
	var B9, Ca, adw, adx, ady, adz, dd, Cb, Cc, pP, adA, adB, pQ, hk, Cd, Ce int32
	var pR, pS, pT, Cf, Cg, cC, kq, kr, adC, em, Ch, adD, adE, Ci, Cj, Ck int32
	var Cl, Cm, Cn, pU, Co, Cp, pV, adF, Cq, Cr, adG, adH, pW, pX, Cs, Ct int32
	var Cu, Cv, Cw, fj, Cx, hl, adI, adJ, adK, fk, Cy, Cz, pY, CA, CB, CC int32
	var CD, CE, adL, hm, CF, CG, adM, fl, aE, aF, aw, en, CH, adN, adO, hn int32
	var b6, adP, adQ, pZ, p0, CI, CJ, p1, p2, p3, CK, CL, ks, kt, ho, adR int32
	var adS, a9, adT, p4, CM, CN, fm, CO, adU, adV, CP, CQ, p5, CR, adW, CS int32
	var p6, CT, CU, hp, adX, adY, adZ, ad0, p7, bM, CV, CW, ad1, ad2, ad3, p8 int32
	var CX, p9, CY, CZ, C0, bx, qa, hq, C1, C2, ad4, qb, qc, C3, C4, ad5 int32
	var ad6, bN, C5, C6, C7, aK, ku, aL, ay, aP, qd, ad7, C8, ad8, ad9, aea int32
	var aeb, aR, aec, aed, aS, aT, bj, aee, aef, aeg, qe, C9, Da, as, aj, au int32
	var u, am, ar, az, aA, at, aZ, a0, ak, aI, aG, aH, bO, aeh, aei, aej int32
	var c, Db, Dc, de, Dd, aek, ael, De, Df, qf, Dg, aem, Dh, qg, Di, Dj int32
	var hr, aen, aeo, aep, aeq, fn, qh, Dk, Dl, aer, aes, aet, qi, Dm, qj, Dn int32
	var Do, qk, ql, qm, Dp, Dq, by, fo, qn, Dr, Ds, qo, aeu, qp, qq, hs int32
	var Dt, Du, Dv, Dw, aev, Dx, Dy, aew, aex, aey, Dz, ht, DA, aez, aeA, fp int32
	var DB, DC, h, k, DD, DE, DF, DG, DH, aeB, hu, aeC, aeD, qr, aeE, aeF int32
	var aeG, aeH, DI, DJ, aeI, DK, aeJ, DL, aeK, aeL, bP, DM, DN, aeM, aeN, aeO int32
	var aeP, DO, DP, hv, DQ, DR, DS, aeQ, aeR, hw, DT, aeS, aeT, qs, hx, DU int32
	var DV, qt, qu, qv, DW, DX, kv, hy, kw, aeU, kx, qw, DY, DZ, D0, fq int32
	var D1, D2, aeV, D3, aeW, D4, aeX, aeY, D5, aeZ, cD, ae0, D6, ae1, D7, ae2 int32
	var qx, ae3, ae4, D8, ae5, fr, D9, ae6, ae7, Ea, Eb, ae8, Ec, ky, ae9, Ed int32
	var Ee, df, bm, qy, kz, afa, afb, Ef, hz, afc, qz, Eg, qA, Eh, qB, Ei int32
	var kA, qC, Ej, afd, afe, Ek, aff, cE, El, Em, bn, En, afg, afh, qD, aV int32
	var eo, afi, Eo, afj, Ep, afk, afl, Eq, Er, Es, Et, afm, Eu, afn, Ev, afo int32
	var Ew, afp, afq, bQ, afr, Ex, afs, aft, afu, afv, Ey, Ez, afw, dg, EA, EB int32
	var EC, ED, afx, afy, afz, EE, bz, qE, afA, afB, afC, dh, EF, afD, EG, afE int32
	var EH, afF, afG, b7, afH, qF, EI, EJ, afI, EK, afJ, EL, afK, afL, fs, afM int32
	var hA, afN, afO, qG, qH, EM, EN, EO, EP, hB, qI, EQ, ER, afP, ES, ET int32
	var EU, EV, afQ, afR, EW, ep, afS, afT, qJ, hC, EX, EY, qK, qL, EZ, E0 int32
	var di, kB, kC, afU, afV, afW, afX, eq, E1, kD, afY, qM, E2, E3, E4, E5 int32
	var E6, E7, E8, afZ, kE, af0, E9, Fa, af1, Fb, hD, Fc, af2, Fd, Fe, af3 int32
	var Ff, hE, Fg, Fh, Fi, Fj, Fk, Fl, Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft int32
	var Fu, Fv, Fw, Fx, Fy, Fz, FA, FB, FC, FD, bR, FE, af4, af5, FF, af6 int32
	var af7, af8, a6, af9, hF, FG, aga, agb, FH, FI, kF, FJ, agc, FK, qN, FL int32
	var FM, hG, agd, age, agf, agg, agh, hH, qO, agi, ft, FN, FO, agj, agk, agl int32
	var agm, fu, kG, FP, qP, FQ, FR, qQ, FS, hI, hJ, FT, FU, FV, agn, hK int32
	var FW, FX, FY, ago, qR, fv, agp, qS, agq, agr, ags, FZ, er, qT, F0, F1 int32
	var ba, bS, agt, agu, agv, agw, F2, F3, agx, fw, F4, agy, agz, agA, F5, dj int32
	var qU, agB, F6, agC, F7, agD, agE, qV, agF, F8, F9, Ga, qW, agG, agH, qX int32
	var hL, Gb, Gc, qY, qZ, q0, Gd, Ge, hM, kH, kI, agI, Gf, q1, Gg, Gh int32
	var Gi, Gj, es, Gk, Gl, et, q2, agJ, agK, agL, Gm, dk, fx, agM, agN, q3 int32
	var hN, Gn, Go, q4, q5, Gp, Gq, dl, kJ, kK, agO, agP, eu, Gr, kL, agQ int32
	var Gs, Gt, Gu, Gv, Gw, agR, hO, Gx, Gy, q6, Gz, q7, q8, q9, ra, rb int32
	var agS, cF, cG, cH, cI, bA, fy, ev, GA, GB, GC, GD, GE, GF, GG, GH int32
	var kM, GI, rc, GJ, GK, kN, agT, agU, fz, GL, GM, agV, agW, agX, agY, fA int32
	var kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int32
	var k4, k5, k6, hP, GN, GO, GP, hQ, GQ, GR, GS, GT, GU, GV, GW, GX int32
	var rd, GY, GZ, G2, fB, k7, k8, k9, la, lb, lc, ld, le, lf, re, G3 int32
	var G6, G7, G8, Ha, Hb, Hc, Hd, He, Hf, Hg, rf, Hh, Hi, Hj, Hk, Hl int32
	var Hm, Hn, Ho, hR, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN int32
	var fO, fP, Hp, b8, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx int32
	var dy, Hq, cJ, agZ, ag0, ag1, ag2, ag3, rg, Hr, Hs, Ht, Hu, ag4, ag5, Hv int32
	var Hw, ag6, Hx, ag7, Hy, ag8, ag9, dz, aha, Hz, ahb, HA, ahc, ahd, ew, rh int32
	var ahe, ahf, ri, hS, HB, HC, rj, rk, rl, HD, HE, fQ, lg, lh, ahg, ex int32
	var HF, ahh, ahi, HG, HH, HI, HJ, HK, HL, rm, HM, HN, li, lj, HO, HP int32
	var HQ, HR, HS, dA, lk, ahj, ahk, dB, ahl, HT, ahm, HU, ahn, aho, cK, hT int32
	var HV, HW, ahp, ahq, rn, hU, HX, HY, ro, rp, HZ, H0, ey, ll, lm, ahr int32
	var ahs, aht, H1, H2, ez, ahu, ahv, ahw, ahx, H3, H4, ahy, ln, H5, H6, H7 int32
	var ahz, ahA, ahB, hV, rq, ahC, ahD, rr, hW, H8, H9, rs, rt, ru, Ia, Ib int32
	var hX, lo, lp, ahE, ahF, rv, Ic, Id, hY, eA, ahG, ahH, ahI, ahJ, Ie, If int32
	var ahK, lq, Ig, Ih, Ii, Ij, ahL, lr, rw, ahM, ahN, dC, ahO, ahP, rx, hZ int32
	var Ik, Il, ry, rz, Im, In, eB, ls, lt, ahQ, ahR, ahS, Io, Ip, eC, ahT int32
	var ahU, ahV, ahW, Iq, Ir, ahX, lu, Is, It, Iu, Iv, Iw, rA, Ix, ahY, Iy int32
	var ahZ, Iz, ah0, ah1, lv, IA, rB, IB, rC, IC, ID, ah2, IE, ah3, IF, ah4 int32
	var ah5, lw, IG, rD, IH, rE, II, IJ, ah6, IK, ah7, IL, ah8, ah9, lx, IM int32
	var rF, IN, rG, IO, IP, aia, aib, aic, rH, IQ, ly, aid, aie, IR, rI, IS int32
	var IT, IU, aif, IV, aig, aih, aii, h0, aij, fR, aik, IW, ail, IX, aim, ain int32
	var bT, aio, rJ, IY, IZ, I0, aip, aiq, air, dD, h1, ais, ait, rK, rL, I1 int32
	var I2, I3, I4, h2, rM, I5, I6, aiu, I7, I8, aiv, aiw, aix, aiy, rN, rO int32
	var I9, Ja, Jb, Jc, rP, h3, Jd, Je, aiz, aiA, rQ, Jf, Jg, Jh, Ji, eD int32
	var aiB, rR, aiC, aiD, aiE, aiF, Jj, Jk, aiG, aiH, lz, Jl, Jm, Jn, Jo, aiI int32
	var aiJ, h4, aiK, fS, aiL, aiM, rS, h5, Jp, Jq, rT, rU, rV, Jr, Js, h6 int32
	var lA, lB, aiN, aiO, rW, Jt, Ju, fT, Jv, aiP, aiQ, bU, rX, Jw, Jx, Jy int32
	var aiR, aiS, Jz, aiT, fU, h7, JA, JB, aiU, aiV, rY, JC, aiW, aiX, aiY, aiZ int32
	var JD, JE, lC, lD, rZ, ai0, JF, ai1, r0, b9, r1, JG, JH, ai2, JI, ai3 int32
	var JJ, ai4, ai5, eE, eF, r2, ai6, ai7, JK, ai8, r3, JL, ai9, aja, h8, h9 int32
	var JM, JN, r4, r5, JO, JP, lE, eG, ia, lF, ib, JQ, JR, ajb, r6, ajc int32
	var ajd, r7, r8, JS, JT, r9, sa, sb, JU, JV, lG, lH, aje, ajf, ajg, ajh int32
	var lI, aji, JW, JX, sc, JY, JZ, J0, ajj, ca, ajk, J1, ajl, J2, ajm, bV int32
	var fV, fW, J3, ajn, J4, sd, ajo, ajp, lJ, ajq, J5, J6, J7, ajr, cb, J8 int32
	var ajs, ajt, fX, J9, se, Ka, Kb, cc, eH, aju, ajv, fY, ic, Kc, Kd, Ke int32
	var ajw, ajx, sf, Kf, fZ, lK, Kg, dE, sg, Kh, Ki, ajy, ajz, ajA, id, ie int32
	var Kj, ajB, f0, lL, Kk, Kl, ajC, Km, ajD, ajE, sh, Kn, f1, Ko, Kp, cd int32
	var si, Kq, Kr, sj, ajF, ajG, sk, ig, Ks, Kt, aM, w, ajH, Ku, ajI, Kv int32
	var ajJ, ajK, cL, sl, ajL, ajM, ajN, ajO, Kw, Kx, ajP, lM, Ky, Kz, KA, sm int32
	var ajQ, ajR, KB, sn, ajS, ajT, ce, ajU, ih, KC, ajV, ajW, ajX, so, KD, ajY int32
	var ajZ, KE, KF, KG, sp, KH, aj0, KI, sq, lN, a1, bt, a2, a3, ii, aj1 int32
	var aj2, KJ, aj3, sr, KK, ss, KL, st, KM, su, KN, KO, aj4, aj5, aj6, sv int32
	var KP, KQ, cf, aj7, aj8, f2, KR, KS, lO, KT, KU, sw, ij, KV, KW, KX int32
	var aj9, aka, dF, KY, akb, KZ, akc, K0, akd, ake, eI, K1, K2, akf, eJ, K3 int32
	var akg, akh, aki, K4, K5, K6, K7, bB, K8, K9, La, sx, Lb, akj, Lc, akk int32
	var Ld, akl, akm, Le, Lf, akn, ako, akp, akq, Lg, Lh, Li, cg, Lj, Lk, akr int32
	var aks, Ll, Lm, sy, Ln, Lo, Lp, akt, ch, Lq, Lr, ik, Ls, Lt, aku, akv int32
	var dG, cM, akw, akx, sz, sA, Lu, Lv, Lw, Lx, f3, lP, Ly, Lz, aky, akz int32
	var eK, LA, akA, LB, LC, LD, LE, LF, LG, LH, LI, lQ, LJ, LK, LL, LM int32
	var LN, LO, LP, lR, LQ, il, ci, akB, akC, akD, cN, LR, akE, LS, akF, LT int32
	var akG, akH, f4, lS, akI, akJ, sB, sC, LU, LV, LW, LX, im, sD, LY, LZ int32
	var akK, L0, L6, L7, L8, lT, eL, akL, akM, akN, akO, L9, Ma, cj, akP, lU int32
	var Mb, Mc, Md, akQ, Me, akR, Mf, akS, akT, bW, Mg, Mh, akU, akV, akW, Mi int32
	var Mj, sE, Mk, Ml, Mm, akX, cO, Mn, akY, Mo, akZ, Mp, ak0, ak1, Mq, sF int32
	var cP, ak2, Mr, ak3, Ms, ak4, ak5, lV, Mt, cQ, Mu, ak6, ak7, ak8, ck, sG int32
	var Mv, Mw, be, Mx, lW, ak9, ala, dH, alb, My, alc, Mz, ald, ale, eM, sH int32
	var MA, MB, alf, eN, MC, alg, alh, ali, MD, ME, MF, MG, aQ, sI, sJ, sK int32
	var MH, MI, MJ, MK, ML, MM, sL, MN, alj, MO, alk, MP, all, alm, MQ, MR int32
	var aln, MS, alo, MT, alp, alq, MU, sM, alr, als, alt, alu, MV, MW, MX, MY int32
	var alv, MZ, M0, alw, alx, aly, alz, M1, M2, alA, M3, M4, alB, alC, lX, lY int32
	var f5, M5, alD, alE, M6, dI, sN, M7, M8, M9, cR, alF, alG, alH, eO, alI int32
	var alJ, alK, alL, Na, Nb, alM, lZ, Nc, Nd, Ne, Nf, sO, alN, alO, dJ, alP int32
	var Ng, alQ, Nh, alR, alS, bk, Ni, Nj, alT, l5, alU, alV, alW, Nk, bX, alX int32
	var l6, alY, alZ, al0, Nl, cl, al1, in, l7, al2, al3, al4, sP, Nm, f6, al5 int32
	var al6, cS, al7, al8, al9, ama, l8, Nn, No, Np, amb, amc, amd, ame, amf, amg int32
	var amh, sQ, ami, amj, l9, ma, amk, aml, amm, amn, Nq, Nr, mb, amo, amp, amq int32
	var sR, sS, sT, Ns, eP, Nt, Nu, Nv, Nw, Nx, sU, Ny, Nz, NA, amr, ams int32
	var NB, amt, amu, sV, sW, NC, ND, NE, NF, mc, NG, f7, NH, amv, NI, amw int32
	var eQ, NJ, amx, NK, NL, sX, NM, NN, NO, NP, NQ, NR, md, sY, NS, NT int32
	var NU, NV, NW, NX, amy, NY, NZ, N0, cm, N1, N2, N3, N4, N5, sZ, s0 int32
	var s1, s2, s3, s4, s5, s6, s7, N6, s8, s9, ta, tb, tc, td, te, N7 int32
	var N8, tf, N9, Oa, Ob, Oc, Od, Oe, Of, Og, Oh, Oi, Oj, Ok, Ol, Om int32
	var On, Oo, Op, Oq, Or, Os, Ot, Ou, Ov, Ow, Ox, amz, Oy, amA, Oz, amB int32
	var amC, amD, amE, OA, OB, a7, bo, bp, amF, OC, amG, OD, amH, amI, f8, OE int32
	var amJ, amK, OF, amL, amM, amN, bu, tg, OG, OH, OI, amO, OJ, amP, OK, amQ int32
	var amR, eR, OL, f9, OM, ON, OO, OP, OQ, io, amS, me, mf, amT, amU, amV int32
	var OR, cT, amW, OS, amX, OT, amY, amZ, mg, am0, mh, am1, am2, am3, OU, dK int32
	var th, OV, OW, OX, ti, am4, am5, am6, OY, am7, am8, OZ, O0, O1, O2, O3 int32
	var O4, tj, O5, O6, O7, O8, am9, ana, anb, anc, ip, and, O9, tk, Pa, Pb int32
	var Pc, mi, iq, Pd, Pe, tl, ane, Pf, Pg, cU, anf, Ph, ang, Pi, anh, ani int32
	var bY, Pj, anj, ank, anl, anm, Pk, Pl, Pm, Pn, Po, Pp, Pq, ann, ano, ir int32
	var Pr, dL, anp, anq, tm, tn, Ps, Pt, to, tp, tq, Pu, Pv, mj, mk, anr int32
	var ans, ml, ant, tr, Pw, Px, Py, ts, Pz, PA, tt, tu, ga, mm, tv, tw int32
	var is, PB, PC, PD, PE, PF, PG, PH, mn, tx, ty, tz, tA, tB, PI, PJ int32
	var PK, PL, PM, PN, PO, PP, it, PQ, PR, PS, PT, PU, PV, PW, PX, PY int32
	var PZ, P0, P1, P2, P3, P4, P5, P6, P7, P8, P9, Qa, Qb, Qc, Qd, Qe int32
	var Qf, Qg, Qh, Qi, Qj, Qk, Ql, Qm, Qn, Qo, gb, mo, mp, mq, mr, tC int32
	var Qp, Qq, Qr, Qs, Qt, Qu, Qv, tD, ms, mt, mu, mv, mw, mx, my, mz int32
	var mA, mB, mC, Qw, Qx, Qy, Qz, QA, QB, QC, QD, QE, QF, QG, QH, QI int32
	var QJ, QK, QL, QM, QN, QO, QP, QQ, QR, QS, QT, QU, mD, mE, mF, mG int32
	var mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR, QV, QW, QX, QY, QZ int32
	var Q0, Q1, Q2, mS, Q3, Q4, Q5, mT, mU, mV, mW, mX, mY, mZ, m0, m1 int32
	var gc, gd, cV, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, a4, d1, Q6, Q7, cn, anu, iu, Q8, tE, ge, anv, anw, d2, Q9 int32
	var Ra, Rb, anx, Rc, Rd, anz, anA, Re, d3, anB, Rf, Rg, Rh, cW, eS, anC int32
	var anD, d4, anE, Ri, anF, Rj, anG, anH, cX, Rk, Rl, anI, anJ, tF, tG, Rm int32
	var Rn, Ro, Rp, iv, tH, Rq, Rr, anK, Rs, Rt, iw, eT, anL, anM, anN, anO int32
	var Ru, anP, m2, Rv, Rw, Rx, anQ, anR, d5, anS, Ry, anT, Rz, anU, anV, cY int32
	var RA, RB, anW, anX, tI, tJ, RC, RD, RE, RF, ix, RG, tK, RH, anY, RI int32
	var RJ, RK, anZ, tL, RL, an0, an1, bZ, RM, an2, an3, RN, RO, RP, RQ, tM int32
	var an4, RR, an5, tN, m3, m4, RS, iy, m5, cZ, c0, iz, an6, an7, RT, an8 int32
	var tO, RU, tP, RV, tQ, RW, tR, RX, RY, an9, aoa, aob, tS, RZ, R0, tT int32
	var R1, R2, c1, tU, aoc, aod, d6, m6, aoe, R3, aof, R4, aog, aoh, bq, tV int32
	var R5, R6, tW, aoi, R7, aoj, aok, aol, aom, aon, aoo, aop, aoq, aor, aos, aot int32
	var m7, bC, aou, R8, aov, R9, aow, aox, br, tX, aoy, Sa, Sb, aoz, aoA, aoB int32
	var aoC, aoD, aoE, aoF, aoG, aoH, aoI, aoJ, m8, Sc, aoK, m9, tY, Sd, bD, aoL int32
	var Se, aoM, Sf, aoN, aoO, bs, tZ, aoP, Sg, Sh, aoQ, aoR, aoS, aoT, aoU, aoV int32
	var aoW, aoX, aoY, aoZ, ao0, na, ao1, nb, t0, Si, co, nc, ao2, ao3, ao4, ao5 int32
	var Sj, nd, ao6, ao7, ao8, Sk, t1, t2, t3, Sl, gf, Sm, Sn, So, Sp, Sq int32
	var Sr, ao9, apa, t4, iA, Ss, St, t5, t6, Su, Sv, d7, ne, nf, apb, apc int32
	var apd, Sw, ape, eU, Sx, ng, apf, Sy, Sz, SA, SB, SC, SD, SE, SF, SG int32
	var t7, SH, SI, SJ, SK, SL, SM, SN, SO, SP, iB, iC, iD, iE, iF, iG int32
	var nh, ni, nj, nk, nl, nm, nn, no, c2, np, SQ, SR, apg, SS, aph, ST int32
	var api, apj, eV, t8, apk, SU, SV, SW, nq, SX, SY, SZ, S0, t9, S1, S2 int32
	var S3, S4, S5, iH, iI, iJ, iK, iL, iM, S6, S7, S8, S9, Ta, Tb, Tc int32
	var Td, Te, Tf, Tg, Th, nr, Ti, apl, apm, apn, Tj, gg, ua, Tk, Tl, Tm int32
	var apo, app, iN, iO, Tn, To, ub, uc, Tp, Tq, d8, ns, gh, nt, apq, apr int32
	var iP, Tr, aps, Ts, apt, Tt, Tu, ud, Tv, Tw, Tx, Ty, Tz, TA, TB, TC int32
	var TD, TE, TF, ue, uf, TG, TH, TI, gi, TJ, TK, TL, TM, TN, TO, TP int32
	var TQ, TR, TS, ug, uh, ui, uj, uk, ul, um, un, uo, up, uq, ur, us int32
	var ut, uu, uv, uw, ux, uy, uz, TT, TU, TV, TW, TX, TY, cp, TZ, T1 int32
	var T2, T3, T4, cq, uA, uB, uC, uD, uE, uF, iQ, uG, uH, uI, uJ, uK int32
	var uL, uM, gj, gk, gl, gm, gn, gp, gq, gr, gs, uN, T5, T6, T7, T8 int32
	var T9, Ua, Ub, Uc, Ud, Ue, Uf, Ug, bf, bg, bh, gt, uO, uP, uQ, uR int32
	var uS, uT, uU, uV, uW, nu, eW, eX, eY, eZ, nv, Uh, Ui, Uj, Uk, Ul int32
	var Um, Un, Uo, Up, Uq, Ur, Us, Ut, Uu, Uv, Uw, Ux, Uy, Uz, UA, uX int32
	var uY, uZ, u0, u1, UB, UC, UD, UE, UF, UG, UH, UI, iR, iS, iT, cr int32
	var UJ, nw, nx, ny, nz, iU, u2, u3, u4, u5, u6, u7, u8, u9, va, vb int32
	var vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, vm, vn, vo, vp, vq, vr int32
	var vs, UK, UL, UM, UN, UO, UP, UQ, UR, US, UT, UU, UV, UW, UX, UY int32
	var UZ, U0, U1, U2, iV, nA, nB, nC, nD, nE, nF, nG, vt, U3, U4, U5 int32
	var U6, U7, U8, U9, Va, Vb, Vc, Vd, Ve, Vf, Vg, apu, Vh, Vi, apv, apw int32
	var apx, gu, vu, vv, vw, vx, vy, vz, vA, nH, Vj, Vk, Vl, Vm, Vn, Vo int32
	var Vp, Vq, Vr, Vs, Vt, Vu, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK int32
	var vL, vM, vN, bi, Vv, Vw, Vx, Vy, Vz, VA, VB, VC, VD, VE, VF, VG int32
	var vO, vP, vQ, vR, vS, vT, vU, vV, vW, vX, vY, vZ, v0, v1, VH, VI int32
	var VJ, VK, VL, VM, VN, VO, VP, VQ, VR, VS, VT, VU, VV, VW, bb, VX int32
	var VY, VZ, v2, v3, v4, v5, v6, v7, v8, v9, iW, V0, nI, V1, V2, V3 int32
	var V4, V5, V6, V7, iX, nJ, nK, nL, nM, nN, nO, nP, nQ, V8, V9, Wa int32
	var Wb, Wc, Wd, We, Wf, Wg, Wh, Wi, Wj, Wk, Wl, Wm, Wn, Wo, Wp, Wq int32
	var Wr, Ws, Wt, Wu, Wv, Ww, bc, nR, nS, nT, gv, Wx, Wy, Wz, WA, WB int32
	var WC, WD, WE, WF, WG, WH, WI, WJ, WK, WL, gw, gx, gy, wa, WM, WN int32
	var WO, WP, WQ, WR, WS, WT, WU, WV, WW, WX, WY, WZ, W0, W1, W2, W3 int32
	var W4, W5, W6, W7, W8, W9, Xa, Xb, aW, e0, Xc, Xd, Xe, Xf, Xg, Xh int32
	var Xi, Xj, aN, iY, Xk, Xl, Xm, Xn, Xo, Xp, Xq, Xr, Xs, Xt, Xu, Xv int32
	var Xw, Xx, Xy, Xz, XA, XB, XC, XD, XE, aJ, iZ, XF, XG, apy, apz, apA int32
	var apB, wb, apC, XH, XI, XJ, nU, e1, apD, wc, wd, apE, cs, XK, XL, apF int32
	var gz, apG, apH, apI, XM, XN, apJ, nV, XO, XP, XQ, apK, nW, apL, nX, apM int32
	var apN, apO, apP, apQ, apR, apS, apT, apU, we, e2, XR, XS, XT, apV, apW, apX int32
	var nY, XU, XV, XW, nZ, wf, apY, apZ, ap0, XX, XY, ap1, ap2, n0, ap3, bE int32
	var XZ, X0, X1, X2, X3, X4, X5, X6, X7, n1, X8, X9, Ya, Yb, Yc, Yd int32
	var Ye, Yf, Yg, aO, gA, Yh, Yi, Yj, Yk, Yl, Ym, aC, Yn, Yo, Yp, ap int32
	var wg, wh, wi, an, v, y, z, A, l, B, n, C, o, D, p, q int32
	var r, s, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int32
	var n2, Yq, Yr, Ys, Yt, Yu, Yv, Yw, Yx, Yy, Yz, YA, YB, n3, YC, YD int32
	var YE, YF, YG, YH, YI, YJ, i0, i1, YK, n4, i2, i3, i4, i5, i6, i7 int32
	var i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn int32
	var jo, jp, jq, jr, js, jt, ju, jv, jw, jx, YL, YM, YN, YO, YP, YQ int32
	var YR, YS, YT, YU, YV, YW, YX, YY, YZ, Y0, Y1, Y2, Y3, Y4, Y5, Y6 int32
	var Y7, Y8, Y9, Za, Zb, Zc, Zd, Ze, Zf, Zg, Zh, Zi, Zj, Zk, Zl, Zm int32
	var Zn, Zo, Zp, Zq, Zr, Zs, Zt, Zu, Zv, Zw, Zx, Zy, Zz, ZA, ZB, ZC int32
	var ZD, ZE, ZF, ZG, ZH, ZI, ZJ, ZK, ZL, ZM, ZN, ZO, ZP, ZQ, ZR, ZS int32
	_, _, _, _, _, _, _, _, _, _, _, _ = ZV, ad0, ad3, aea, aeq, aet, aey, agg, agl, agX, aiY, apx
	gB = 0
	ZT = m.G0
	b = ZT - 288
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
	ZU = *(*int32)(unsafe.Add(a, uint32(jy)+16))
	if ZU != 12 {
		goto bW
	}
	wl = m.G1
	wm = wk + -1
	*(*int32)(unsafe.Add(a, uint32(wl)+uint32(_consts[1]))) = wm
	gC = *(*int32)(unsafe.Add(a, uint32(wl+997524+wm<<2)+2072))
	*(*int32)(unsafe.Add(a, uint32(gC)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(gC))) = 0
	ZV = m.Env.PyObject_Init(m, gC, jy)
	a = m.M
	m.Env.PyObject_GC_Track(m, gC)
	a = m.M
	i = gC
hq:
	wt = m.G1
	ZX = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[2])))
	n5 = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[3])))
	ZY = *(*int32)(unsafe.Add(a, uint32(n5)+12))
	gD = m.Env.X_PyDict_GetItem_KnownHash(m, ZX, n5, ZY)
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
	Z2 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	Z3 = m.G12
	if Z2 == Z3 {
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
	Z4 = Fn5407(m, gE, wB, wC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Z4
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
	Z5 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Z5
	Z6 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = Z6
	Z7 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[6])))
	wJ = 2
	Z8 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[7])))
	n8 = Fn5400(m, Z7, b+224, wJ, Z8, wJ)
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
	Yq = *(*int32)(unsafe.Add(a, uint32(n2)))
	if 1073741823 < Yq {
		goto T
	}
	Yr = Yq + -1
	*(*int32)(unsafe.Add(a, uint32(n2))) = Yr
	if Yr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, n2)
	a = m.M
T:
	if o == 0 {
		goto U
	}
	Ys = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Ys {
		goto U
	}
	Yt = Ys + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Yt
	if Yt != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
U:
	if n == 0 {
		goto V
	}
	Yu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Yu {
		goto V
	}
	Yv = Yu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = Yv
	if Yv != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	if s == 0 {
		goto W
	}
	Yw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Yw {
		goto W
	}
	Yx = Yw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = Yx
	if Yx != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
W:
	if r == 0 {
		goto X
	}
	Yy = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < Yy {
		goto X
	}
	Yz = Yy + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = Yz
	if Yz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	if q == 0 {
		goto Y
	}
	YA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < YA {
		goto Y
	}
	YB = YA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = YB
	if YB != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	n3 = *(*int32)(unsafe.Add(a, uint32(v)+272))
	if n3 == 0 {
		goto Z
	}
	YC = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < YC {
		goto Z
	}
	YD = YC + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = YD
	if YD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n3)
	a = m.M
Z:
	if l == 0 {
		goto aa
	}
	YE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < YE {
		goto aa
	}
	YF = YE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = YF
	if YF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aa:
	if p == 0 {
		goto ab
	}
	YG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < YG {
		goto ab
	}
	YH = YG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = YH
	if YH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
ab:
	YI = m.G1
	Fn5410(m, YI+26304, B, YI+2478)
	a = m.M
	YJ = v
	i0 = y
	i1 = z
	YK = 0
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
	YL = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < YL {
		goto ac
	}
	YM = YL + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = YM
	if YM != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
ac:
	if jx == 0 {
		goto ad
	}
	YN = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < YN {
		goto ad
	}
	YO = YN + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = YO
	if YO != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
ad:
	if jw == 0 {
		goto ae
	}
	YP = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < YP {
		goto ae
	}
	YQ = YP + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = YQ
	if YQ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
ae:
	if jv == 0 {
		goto af
	}
	YR = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < YR {
		goto af
	}
	YS = YR + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = YS
	if YS != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
af:
	if i1 == 0 {
		goto ag
	}
	YT = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < YT {
		goto ag
	}
	YU = YT + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = YU
	if YU != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
ag:
	if ju == 0 {
		goto ah
	}
	YV = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < YV {
		goto ah
	}
	YW = YV + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = YW
	if YW != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
ah:
	if jt == 0 {
		goto ai
	}
	YX = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < YX {
		goto ai
	}
	YY = YX + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = YY
	if YY != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
ai:
	if js == 0 {
		goto aj
	}
	YZ = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < YZ {
		goto aj
	}
	Y0 = YZ + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = Y0
	if Y0 != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
aj:
	if i0 == 0 {
		goto ak
	}
	Y1 = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < Y1 {
		goto ak
	}
	Y2 = Y1 + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = Y2
	if Y2 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
ak:
	if jr == 0 {
		goto al
	}
	Y3 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < Y3 {
		goto al
	}
	Y4 = Y3 + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = Y4
	if Y4 != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
al:
	if jq == 0 {
		goto am
	}
	Y5 = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < Y5 {
		goto am
	}
	Y6 = Y5 + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = Y6
	if Y6 != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
am:
	if jp == 0 {
		goto an
	}
	Y7 = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < Y7 {
		goto an
	}
	Y8 = Y7 + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = Y8
	if Y8 != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
an:
	if jo == 0 {
		goto ao
	}
	Y9 = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < Y9 {
		goto ao
	}
	Za = Y9 + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = Za
	if Za != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
ao:
	if jn == 0 {
		goto ap
	}
	Zb = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < Zb {
		goto ap
	}
	Zc = Zb + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = Zc
	if Zc != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
ap:
	if jm == 0 {
		goto aq
	}
	Zd = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < Zd {
		goto aq
	}
	Ze = Zd + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = Ze
	if Ze != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
aq:
	if jl == 0 {
		goto ar
	}
	Zf = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < Zf {
		goto ar
	}
	Zg = Zf + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = Zg
	if Zg != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
ar:
	if jk == 0 {
		goto as
	}
	Zh = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < Zh {
		goto as
	}
	Zi = Zh + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = Zi
	if Zi != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
as:
	if jj == 0 {
		goto at
	}
	Zj = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < Zj {
		goto at
	}
	Zk = Zj + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = Zk
	if Zk != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
at:
	if ji == 0 {
		goto au
	}
	Zl = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < Zl {
		goto au
	}
	Zm = Zl + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = Zm
	if Zm != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
au:
	if jh == 0 {
		goto av
	}
	Zn = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < Zn {
		goto av
	}
	Zo = Zn + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = Zo
	if Zo != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
av:
	if jg == 0 {
		goto aw
	}
	Zp = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < Zp {
		goto aw
	}
	Zq = Zp + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = Zq
	if Zq != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
aw:
	if jf == 0 {
		goto ax
	}
	Zr = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < Zr {
		goto ax
	}
	Zs = Zr + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = Zs
	if Zs != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
ax:
	if je == 0 {
		goto ay
	}
	Zt = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < Zt {
		goto ay
	}
	Zu = Zt + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = Zu
	if Zu != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
ay:
	if jd == 0 {
		goto az
	}
	Zv = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < Zv {
		goto az
	}
	Zw = Zv + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = Zw
	if Zw != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
az:
	if jc == 0 {
		goto aA
	}
	Zx = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < Zx {
		goto aA
	}
	Zy = Zx + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = Zy
	if Zy != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
aA:
	if jb == 0 {
		goto aB
	}
	Zz = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < Zz {
		goto aB
	}
	ZA = Zz + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = ZA
	if ZA != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
aB:
	if ja == 0 {
		goto aC
	}
	ZB = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < ZB {
		goto aC
	}
	ZC = ZB + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = ZC
	if ZC != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
aC:
	if i9 == 0 {
		goto aD
	}
	ZD = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < ZD {
		goto aD
	}
	ZE = ZD + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = ZE
	if ZE != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
aD:
	if i8 == 0 {
		goto aE
	}
	ZF = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < ZF {
		goto aE
	}
	ZG = ZF + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = ZG
	if ZG != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
aE:
	if i7 == 0 {
		goto aF
	}
	ZH = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < ZH {
		goto aF
	}
	ZI = ZH + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = ZI
	if ZI != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
aF:
	if i6 == 0 {
		goto aG
	}
	ZJ = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < ZJ {
		goto aG
	}
	ZK = ZJ + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = ZK
	if ZK != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
aG:
	if i5 == 0 {
		goto aH
	}
	ZL = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < ZL {
		goto aH
	}
	ZM = ZL + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = ZM
	if ZM != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
aH:
	if i2 == 0 {
		goto aI
	}
	ZN = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < ZN {
		goto aI
	}
	ZO = ZN + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = ZO
	if ZO != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
aI:
	if i4 == 0 {
		goto aJ
	}
	ZP = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < ZP {
		goto aJ
	}
	ZQ = ZP + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = ZQ
	if ZQ != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
aJ:
	ZR = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < ZR {
		goto bZ
	}
	ZS = ZR + -1
	*(*int32)(unsafe.Add(a, uint32(n4))) = ZS
	if ZS != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
bZ:
	m.G0 = YJ + 288
	return YK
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
	ZW = *(*int32)(unsafe.Add(a, uint32(jy)+152))
	wn = m.T0[ZW].(func(*base.Module, int32, int32) int32)(m, jy, 0)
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
	ZZ = m.G22
	Z0 = *(*int32)(unsafe.Add(a, uint32(ZZ)))
	Z1 = m.Env.PyErr_GivenExceptionMatches(m, wv, Z0)
	a = m.M
	if Z1 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
hw:
	ww = Fn5413(m, n5)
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
	Z9 = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Z9
	aaa = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aaa
	wM = n9
	oa = n9
hz:
	aab = *(*int32)(unsafe.Add(a, uint32(b)+284))
	aac = *(*int32)(unsafe.Add(a, uint32(b+224+wM<<2)))
	bF = Fn5401(m, aab, aac)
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
	aad = *(*int32)(unsafe.Add(a, uint32(bF)))
	ob = aad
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
	aae = m.G1
	wY = *(*int32)(unsafe.Add(a, uint32(aae)+uint32(_consts[8])))
	aaf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(aaf)+72))
	if wZ == wX {
		goto hG
	}
	aag = m.T0[wZ].(func(*base.Module, int32, int32) int32)(m, l0, wY)
	a = m.M
	e = aag
hH:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e
	w0 = 0
	if e != 0 {
		goto hI
	}
	Yn = 313
	Yo = w0
	Yp = f
hJ:
	ap = 0
	v = b
	y = ap
	z = ap
	A = i
	l = ap
	B = Yn
	n = ap
	C = ap
	o = ap
	D = d
	p = ap
	q = Yo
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
	ai = Yp
	goto a
hA:
	Yn = wK
	Yo = 0
	Yp = oa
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
	aah = m.Env.PyObject_GetAttr(m, l0, wY)
	a = m.M
	e = aah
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
	aai = m.G1
	aaj = *(*int32)(unsafe.Add(a, uint32(aai)+uint32(_consts[9])))
	d9 = Fn5407(m, aaj, b+228, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = d9
	w1 = 315
	if d9 == jA {
		goto b3
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(d9)+4))
	aak = m.G14
	if w2 == aak {
		goto hM
	}
	aal = m.G13
	if w2 != aal {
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
	aan = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	aao = m.G14
	w9 = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if aan != aao {
		goto hR
	}
	if w9 <= jC {
		goto s
	}
	aap = *(*int32)(unsafe.Add(a, uint32(bG)+12))
	oh = *(*int32)(unsafe.Add(a, uint32(aap+jC<<2)))
	xa = *(*int32)(unsafe.Add(a, uint32(oh)))
	if xa < 1073741824 {
		xc = xa
		oj = oh
		goto b6
	}
	jD = oh
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = jD
	aaq = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = aaq + 1
	iZ = jD
hS:
	if aX == 0 {
		goto aL
	}
	XF = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < XF {
		goto aL
	}
	XG = XF + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = XG
	if XG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	apy = m.G1
	apz = *(*int32)(unsafe.Add(a, uint32(apy)+uint32(_consts[10])))
	apA = m.Env.PyObject_GetOptionalAttr(m, iZ, apz, b+224)
	a = m.M
	if apA != 0 {
		goto hT
	}
	apB = m.G5
	wb = *(*int32)(unsafe.Add(a, uint32(apB)))
	if 1073741823 < wb {
		XI = wb
		goto hU
	}
	apC = m.G5
	XH = wb + 1
	*(*int32)(unsafe.Add(a, uint32(apC))) = XH
	XI = XH
hU:
	XJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = XJ
	wc = XJ
	wd = XI
hV:
	if 1073741823 < wd {
		cs = wc
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(wc))) = wd + 1
	apE = *(*int32)(unsafe.Add(a, uint32(b)+284))
	cs = apE
hW:
	if t == 0 {
		goto aM
	}
	XK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < XK {
		goto aM
	}
	XL = XK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = XL
	if XL != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aM:
	apF = m.G18
	gz = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if apF == gz {
		goto b8
	}
	apG = m.G17
	if gz == apG {
		goto b8
	}
	apH = m.G5
	if gz != apH {
		goto hX
	}
b8:
	apI = m.G18
	nV = gz
	XO = base.B2i32(gz != apI)
hY:
	XP = *(*int32)(unsafe.Add(a, uint32(nV)))
	if 1073741823 < XP {
		goto b9
	}
	XQ = XP + -1
	*(*int32)(unsafe.Add(a, uint32(nV))) = XQ
	if XQ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, nV)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if XO != 0 {
		aX = iZ
		t = cs
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cs
	apK = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(apK)+uint32(_consts[11])))
	if nW == 0 {
		goto hZ
	}
	apL = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(apL)+uint32(_consts[12])))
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
	apM = m.T0[nW].(func(*base.Module, int32, int32) int32)(m, g, cs)
	a = m.M
	bE = apM
f:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bE
	if bE != 0 {
		goto h2
	}
	X1 = 317
	X2 = 0
h3:
	X3 = 0
	X4 = X3
	X5 = X1
	X6 = X3
	X7 = X2
h4:
	n1 = 0
	X8 = X4
	X9 = X5
	Ya = cs
	Yb = n1
	Yc = X6
	Yd = X7
	Ye = n1
	Yf = n1
	Yg = n1
h5:
	aO = 0
	v = b
	y = aO
	z = iZ
	A = i
	l = X8
	B = X9
	n = bG
	C = Ya
	o = Yb
	D = d
	p = Yc
	q = Yd
	r = Ye
	s = Yf
	E = Yg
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
	l = Yh
	B = w1
	n = Yi
	C = aC
	o = aC
	D = d
	p = Yj
	q = Yk
	r = Yl
	s = Ym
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
	Yh = gA
	Yi = gA
	Yj = gA
	Yk = gA
	Yl = gA
	Ym = gA
	goto ca
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = -1
	jB = m.Env.PyObject_GetIter(m, d9)
	a = m.M
	if jB == 0 {
		goto b3
	}
	aam = *(*int32)(unsafe.Add(a, uint32(jB)+4))
	w5 = *(*int32)(unsafe.Add(a, uint32(aam)+112))
	if w5 != 0 {
		bG = jB
		oe = w5
		goto hP
	}
	gG = 0
	Yh = gG
	Yi = jB
	Yj = gG
	Yk = gG
	Yl = gG
	Ym = gG
	goto ca
cb:
	aJ = 0
	v = b
	y = aJ
	z = aX
	A = i
	l = Xx
	B = Xy
	n = Xz
	C = t
	o = XA
	D = d
	p = XB
	q = XC
	r = XD
	s = XE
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
	Xx = Xq
	Xy = Xr
	Xz = Xs
	XA = 0
	XB = Xt
	XC = Xu
	XD = Xv
	XE = Xw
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
	aau = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[2])))
	ol = *(*int32)(unsafe.Add(a, uint32(xh)+uint32(_consts[13])))
	aav = *(*int32)(unsafe.Add(a, uint32(ol)+12))
	gI = m.Env.X_PyDict_GetItem_KnownHash(m, aau, ol, aav)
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
	aaz = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(aaz)+uint32(_consts[14])))
	aaA = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	xm = *(*int32)(unsafe.Add(a, uint32(aaA)+72))
	if xm == 0 {
		goto h7
	}
	aaB = m.T0[xm].(func(*base.Module, int32, int32) int32)(m, cu, xl)
	a = m.M
	cv = aaB
h8:
	xn = 319
	if cv != 0 {
		goto h9
	}
	e4 = 0
	Xx = e4
	Xy = xn
	Xz = e4
	XA = cu
	XB = e4
	XC = e4
	XD = e4
	XE = e4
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
	aar = m.G25
	aas = *(*int32)(unsafe.Add(a, uint32(aar)))
	aat = Fn5432(m, xd, aas)
	a = m.M
	if aat != 0 {
		goto ia
	}
	gH = 0
	Xq = gH
	Xr = w1
	Xs = bG
	Xt = gH
	Xu = gH
	Xv = gH
	Xw = gH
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
	Xq = Xk
	Xr = Xl
	Xs = 0
	Xt = Xm
	Xu = Xn
	Xv = Xo
	Xw = Xp
	goto cc
cg:
	iY = 0
	Xk = iY
	Xl = 319
	Xm = iY
	Xn = iY
	Xo = iY
	Xp = iY
	goto cf
h6:
	xj = m.Env.PyErr_Occurred(m)
	a = m.M
	if xj == 0 {
		goto ib
	}
	aaw = m.G22
	aax = *(*int32)(unsafe.Add(a, uint32(aaw)))
	aay = m.Env.PyErr_GivenExceptionMatches(m, xj, aax)
	a = m.M
	if aay == 0 {
		goto cg
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ib:
	xk = Fn5413(m, ol)
	a = m.M
	if xk == 0 {
		goto cg
	}
	cu = xk
	goto ce
h7:
	aaC = m.Env.PyObject_GetAttr(m, cu, xl)
	a = m.M
	cv = aaC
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
	aaD = *(*int32)(unsafe.Add(a, uint32(cv)+4))
	aaE = m.G12
	if aaD == aaE {
		goto ic
	}
	c3 = cv
	jE = -2147483647
	jF = b0
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = l0
	aaF = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aaF
	aaG = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(aaG)+uint32(_consts[15])))
	if ea != 0 {
		goto id
	}
	xB = c3
ie:
	jH = 0
	Xk = jH
	Xl = xn
	Xm = jH
	Xn = jH
	Xo = jH
	Xp = xB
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
	aaH = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[2])))
	op = *(*int32)(unsafe.Add(a, uint32(xC)+uint32(_consts[13])))
	aaI = *(*int32)(unsafe.Add(a, uint32(op)+12))
	gK = m.Env.X_PyDict_GetItem_KnownHash(m, aaH, op, aaI)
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
	aaM = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(aaM)+uint32(_consts[16])))
	aaN = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	xH = *(*int32)(unsafe.Add(a, uint32(aaN)+72))
	if xH == 0 {
		goto ik
	}
	aaO = m.T0[xH].(func(*base.Module, int32, int32) int32)(m, cw, xG)
	a = m.M
	oq = aaO
il:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = oq
	xI = 322
	if oq != 0 {
		goto im
	}
	e5 = 0
	Xc = e5
	Xd = xI
	Xe = e5
	Xf = cw
	Xg = e5
	Xh = e5
	Xi = e5
	Xj = e5
in:
	aN = 0
	v = b
	y = aN
	z = aX
	A = i
	l = Xc
	B = Xd
	n = Xe
	C = t
	o = Xf
	D = d
	p = Xg
	q = Xh
	r = Xi
	s = Xj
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
	Xc = e0
	Xd = 322
	Xe = e0
	Xf = e0
	Xg = e0
	Xh = e0
	Xi = e0
	Xj = e0
	goto in
ij:
	xE = m.Env.PyErr_Occurred(m)
	a = m.M
	if xE == 0 {
		goto ip
	}
	aaJ = m.G22
	aaK = *(*int32)(unsafe.Add(a, uint32(aaJ)))
	aaL = m.Env.PyErr_GivenExceptionMatches(m, xE, aaK)
	a = m.M
	if aaL == 0 {
		goto cl
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ip:
	xF = Fn5413(m, op)
	a = m.M
	if xF == 0 {
		goto cl
	}
	cw = xF
	goto ci
ik:
	aaP = m.Env.PyObject_GetAttr(m, cw, xG)
	a = m.M
	oq = aaP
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
	aaQ = *(*int32)(unsafe.Add(a, uint32(or)+4))
	aaR = m.G12
	if aaQ == aaR {
		goto iq
	}
	c4 = 0
	jI = -2147483647
	jJ = b0
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = c4
	aaS = *(*int32)(unsafe.Add(a, uint32(b)+284))
	x = Fn5407(m, aaS, jJ, jI)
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
	aaT = m.G5
	if l4 == aaT {
		aE = oy
		aF = oy
		goto co
	}
	xT = 0
	aaU = m.G1
	aaV = *(*int32)(unsafe.Add(a, uint32(aaU)+uint32(_consts[17])))
	xU = m.Env.PySequence_Contains(m, x, aaV)
	a = m.M
	if xT <= xU {
		goto iu
	}
	gw = 327
	gx = 0
	gy = xT
o:
	wa = 0
	WM = wa
	WN = gw
	WO = gx
	WP = wa
	WQ = wa
	WR = gy
iv:
	WS = 0
	WT = WM
	WU = WN
	WV = WS
	WW = WS
	WX = WO
	WY = WP
	WZ = WQ
	W0 = WR
iw:
	W1 = 0
	W2 = WT
	W3 = WU
	W4 = WV
	W5 = WW
	W6 = WX
	W7 = WY
	W8 = WZ
	W9 = W0
	Xa = W1
	Xb = W1
ix:
	aW = 0
	v = b
	y = aW
	z = aX
	A = i
	l = W2
	B = W3
	n = W4
	C = t
	o = W5
	D = d
	p = W6
	q = W7
	r = W8
	s = W9
	E = Xa
	F = Xb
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
	W2 = WE
	W3 = WF
	W4 = WG
	W5 = WH
	W6 = WI
	W7 = WJ
	W8 = WK
	W9 = WL
	Xa = 0
	Xb = x8
	goto ix
cq:
	WE = Wx
	WF = Wy
	WG = Wz
	WH = 0
	WI = WA
	WJ = WB
	WK = WC
	WL = WD
	goto cp
t:
	gv = 0
	Wx = gv
	Wy = nT
	Wz = gv
	WA = gv
	WB = gv
	WC = gv
	WD = gv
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
	l = Wk
	B = Wl
	n = Wm
	C = t
	o = bw
	D = d
	p = Wn
	q = Wo
	r = Wp
	s = Wq
	E = Wr
	F = Ws
	G = Wt
	H = Wu
	I = Wv
	J = Ww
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
	Wj = 0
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
	Wv = Wj
	Ww = Wj
	goto cr
v:
	nQ = 0
	V8 = nJ
	V9 = nK
	Wa = nL
	Wb = nM
	Wc = nN
	Wd = nO
	We = nP
	Wf = nQ
	Wg = nQ
	Wh = nQ
	Wi = nQ
	goto cs
ct:
	iX = 0
	nJ = iX
	nK = V7
	nL = hd
	nM = iX
	nN = iX
	nO = iX
	nP = iX
	goto v
cu:
	V7 = 343
	goto ct
cv:
	V6 = 0
	nJ = V1
	nK = V2
	nL = V6
	nM = V3
	nN = V4
	nO = V6
	nP = V5
	goto v
cw:
	nI = 0
	V1 = nI
	V2 = V0
	V3 = nI
	V4 = nI
	V5 = nI
	goto cv
aS:
	iW = 0
	Wk = v2
	Wl = v3
	Wm = v4
	Wn = v5
	Wo = v6
	Wp = v7
	Wq = v8
	Wr = iW
	Ws = iW
	Wt = iW
	Wu = iW
	Wv = iW
	Ww = v9
	goto cr
cx:
	V7 = 347
	goto ct
cy:
	VZ = 0
	nJ = VX
	nK = kp
	nL = hd
	nM = VY
	nN = VZ
	nO = VZ
	nP = bL
	goto v
cz:
	bb = 0
	v = b
	y = VH
	z = aX
	A = i
	l = VI
	B = VJ
	n = VK
	C = t
	o = VL
	D = d
	p = VM
	q = VN
	r = VO
	s = VP
	E = VQ
	F = VR
	G = VS
	H = VT
	I = VU
	J = VV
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
	ac = VW
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
aT:
	v1 = 0
	VH = vO
	VI = vP
	VJ = vQ
	VK = vR
	VL = vS
	VM = vT
	VN = vU
	VO = vV
	VP = vW
	VQ = vX
	VR = vY
	VS = vZ
	VT = v1
	VU = v1
	VV = v1
	VW = v0
	goto cz
cA:
	VG = 0
	vO = Vv
	vP = Vw
	vQ = Vx
	vR = Vy
	vS = Vz
	vT = VA
	vU = VB
	vV = VC
	vW = VD
	vX = VE
	vY = VG
	vZ = VG
	v0 = VF
	goto aT
co:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw != 0 {
		goto iy
	}
	en = 0
	Vv = aE
	Vw = en
	Vx = 372
	Vy = en
	Vz = en
	VA = en
	VB = en
	VC = en
	VD = en
	VE = oy
	VF = aF
	goto cA
iu:
	if xU != 1 {
		goto iz
	}
	jK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = jK
	e6 = 329
	aaW = m.G1
	aaX = *(*int32)(unsafe.Add(a, uint32(aaW)+uint32(_consts[18])))
	c5 = Fn5402(m, aaX)
	a = m.M
	if c5 != 0 {
		goto iA
	}
	jL = 0
	WM = jL
	WN = e6
	WO = jK
	WP = jL
	WQ = jL
	WR = jL
	goto iv
iz:
	x8 = 0
	oC = 333
	aa4 = m.G1
	aa5 = *(*int32)(unsafe.Add(a, uint32(aa4)+uint32(_consts[19])))
	x9 = m.Env.PySequence_Contains(m, x, aa5)
	a = m.M
	if x9 < x8 {
		nT = oC
		goto t
	}
	if x9 != 1 {
		goto cB
	}
	aa6 = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(aa6)+uint32(_consts[20])))
	aa7 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	yb = *(*int32)(unsafe.Add(a, uint32(aa7)+72))
	if yb == 0 {
		goto iB
	}
	aa8 = m.T0[yb].(func(*base.Module, int32, int32) int32)(m, l4, ya)
	a = m.M
	bH = aa8
iC:
	if bH == 0 {
		nT = oC
		goto t
	}
	aba = m.G18
	if bH == aba {
		goto cC
	}
	abb = m.G17
	if bH == abb {
		goto cC
	}
	abc = m.G5
	if bH != abc {
		goto iD
	}
cC:
	abd = m.G18
	ye = base.B2i32(bH == abd)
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
	abe = m.G1
	abf = *(*int32)(unsafe.Add(a, uint32(abe)+uint32(_consts[18])))
	c7 = Fn5402(m, abf)
	a = m.M
	if c7 == 0 {
		nT = gP
		goto t
	}
	abg = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	abh = m.G12
	if abg == abh {
		goto iF
	}
	e7 = c7
	jO = 0
	yl = -2147483647
	ym = b0
iG:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = jO
	oF = m.G1
	abi = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = abi
	abj = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = abj
	gQ = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gQ
	if gQ != 0 {
		goto iH
	}
	yu = e7
	yv = jO
iI:
	gS = 0
	WT = gS
	WU = gP
	WV = gS
	WW = yu
	WX = gS
	WY = gS
	WZ = gS
	W0 = yv
	goto iw
iA:
	aaY = *(*int32)(unsafe.Add(a, uint32(c5)+4))
	aaZ = m.G12
	if aaY == aaZ {
		goto iJ
	}
	jM = -2147483647
	c6 = c5
	jN = b0
aU:
	aa0 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = aa0
	aa1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aa1
	xZ = m.G1
	aa2 = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = aa2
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
	aa3 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn5387(m, aa3)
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
	Fn5443(m, gN, x5, x5)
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
	abl = m.G1
	yy = *(*int32)(unsafe.Add(a, uint32(abl)+uint32(_consts[25])))
	abm = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	yz = *(*int32)(unsafe.Add(a, uint32(abm)+72))
	if yz == 0 {
		goto iO
	}
	abn = m.T0[yz].(func(*base.Module, int32, int32) int32)(m, l4, yy)
	a = m.M
	bv = abn
iP:
	oH = 339
	if bv == 0 {
		nT = oH
		goto t
	}
	yA = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	abp = m.G14
	if yA == abp {
		goto iQ
	}
	abq = m.G13
	if yA != abq {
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
	abs = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	abt = m.G14
	yH = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	jQ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if abs != abt {
		goto iV
	}
	if yH <= jQ {
		goto w
	}
	abu = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	oJ = *(*int32)(unsafe.Add(a, uint32(abu+jQ<<2)))
	yI = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if yI < 1073741824 {
		oL = oJ
		yK = yI
		goto cI
	}
	oM = oJ
cJ:
	abv = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = abv + 1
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
	ac3 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Bm = ac3
iX:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = Bm
	ac4 = m.G1
	ac5 = *(*int32)(unsafe.Add(a, uint32(ac4)+uint32(_consts[26])))
	Bn = 0
	fi = m.Env.PyObject_VectorcallMethod(m, ac5, b+224, int32(-2147483646), Bn)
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
	Vv = BN
	Vw = BO
	Vx = BP
	Vy = BQ
	Vz = BR
	VA = BS
	VB = BT
	VC = BU
	VD = BV
	VE = 0
	VF = bl
	goto cA
iB:
	aa9 = m.Env.PyObject_GetAttr(m, l4, ya)
	a = m.M
	bH = aa9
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
	Fn5443(m, gR, gT, gT)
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
	abk = *(*int32)(unsafe.Add(a, uint32(b)+284))
	yo = abk
i3:
	gR = m.Env.PyObject_Vectorcall(m, e7, ym, yl, yo)
	a = m.M
	Fn5387(m, jO)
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
	abo = m.Env.PyObject_GetAttr(m, l4, yy)
	a = m.M
	bv = abo
	goto iP
iR:
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = -1
	jP = m.Env.PyObject_GetIter(m, bv)
	a = m.M
	if jP == 0 {
		gU = 0
		Wx = gU
		Wy = oH
		Wz = bv
		WA = gU
		WB = gU
		WC = gU
		WD = gU
		goto cq
	}
	abr = *(*int32)(unsafe.Add(a, uint32(jP)+4))
	yD = *(*int32)(unsafe.Add(a, uint32(abr)+112))
	if yD != 0 {
		bw = jP
		oI = yD
		goto iT
	}
	gV = 0
	WE = gV
	WF = oH
	WG = bv
	WH = jP
	WI = gV
	WJ = gV
	WK = gV
	WL = gV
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
	adn = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[2])))
	pO = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[27])))
	ado = *(*int32)(unsafe.Add(a, uint32(pO)+12))
	hj = m.Env.X_PyDict_GetItem_KnownHash(m, adn, pO, ado)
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
	ads = m.G1
	B4 = *(*int32)(unsafe.Add(a, uint32(ads)+uint32(_consts[28])))
	adt = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B5 = *(*int32)(unsafe.Add(a, uint32(adt)+72))
	if B5 == 0 {
		goto i7
	}
	adu = m.T0[B5].(func(*base.Module, int32, int32) int32)(m, l0, B4)
	a = m.M
	b5 = adu
i8:
	kp = 347
	if b5 != 0 {
		goto i9
	}
	B6 = 0
	VX = B6
	VY = B6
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
	abz = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(abz)+uint32(_consts[29])))
	abA = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	yQ = *(*int32)(unsafe.Add(a, uint32(abA)+72))
	if yQ == 0 {
		goto ja
	}
	abB = m.T0[yQ].(func(*base.Module, int32, int32) int32)(m, l4, yP)
	a = m.M
	bI = abB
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
	abw = m.G25
	abx = *(*int32)(unsafe.Add(a, uint32(abw)))
	aby = Fn5432(m, yM, abx)
	a = m.M
	if aby != 0 {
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
	abC = m.Env.PyObject_GetAttr(m, l4, yP)
	a = m.M
	bI = abC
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
	abG = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	abH = m.G14
	zd = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	jS = *(*int32)(unsafe.Add(a, uint32(b)+276))
	if abG != abH {
		goto jh
	}
	if zd <= jS {
		goto x
	}
	abI = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	oO = *(*int32)(unsafe.Add(a, uint32(abI+jS<<2)))
	ze = *(*int32)(unsafe.Add(a, uint32(oO)))
	if ze < 1073741824 {
		oQ = oO
		zg = ze
		goto cU
	}
	oR = oO
cV:
	abJ = *(*int32)(unsafe.Add(a, uint32(b)+276))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = abJ + 1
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
	abD = m.G14
	if yT == abD {
		goto jk
	}
	abE = m.G13
	if yT != abE {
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
	abF = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	yW = *(*int32)(unsafe.Add(a, uint32(abF)+112))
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
	abN = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(abN)+uint32(_consts[30])))
	abO = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	zp = *(*int32)(unsafe.Add(a, uint32(abO)+72))
	if zp == 0 {
		goto jq
	}
	abP = m.T0[zp].(func(*base.Module, int32, int32) int32)(m, l4, zo)
	a = m.M
	ee = abP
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
	VH = aD
	VI = b1
	VJ = zq
	VK = bd
	VL = ee
	VM = b1
	VN = b1
	VO = b1
	VP = b1
	VQ = b1
	VR = b1
	VS = b1
	VT = b1
	VU = b1
	VV = zr
	VW = bl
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
	abK = m.G25
	abL = *(*int32)(unsafe.Add(a, uint32(abK)))
	abM = Fn5432(m, zi, abL)
	a = m.M
	if abM != 0 {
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
	abQ = m.Env.PyObject_GetAttr(m, l4, zo)
	a = m.M
	ee = abQ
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
	abR = m.G1
	abS = *(*int32)(unsafe.Add(a, uint32(abR)+uint32(_consts[18])))
	zv = Fn5402(m, abS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = zv
	jT = 0
	e9 = 354
	if zv == jT {
		pv = e9
		pw = jT
		goto aZ
	}
	abT = m.G1
	jU = m.Env.PyObject_Repr(m, aD)
	a = m.M
	if jU == 0 {
		goto cW
	}
	abU = *(*int32)(unsafe.Add(a, uint32(abT)+uint32(_consts[31])))
	abV = *(*int32)(unsafe.Add(a, uint32(jU)+4))
	abW = m.G27
	if abV == abW {
		c9 = jU
		goto jv
	}
	zw = Fn5527(m, jU, abU)
	a = m.M
	if zw == 0 {
		goto cW
	}
	c9 = zw
jv:
	zx = m.G1
	abX = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = abX
	abY = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = abY
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c9
	abZ = *(*int32)(unsafe.Add(a, uint32(c9)+8))
	zy = abZ + 146
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = zy
	zz = *(*int32)(unsafe.Add(a, uint32(c9)+16))
	zA = zz<<25>>31 + int32(uint32(zz)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = zA
	zB = Fn5526(m, b+192, 3, zy, zA)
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
	ab5 = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(ab5)+uint32(_consts[28])))
	ab6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	zT = *(*int32)(unsafe.Add(a, uint32(ab6)+72))
	if zT == 0 {
		goto jC
	}
	ab7 = m.T0[zT].(func(*base.Module, int32, int32) int32)(m, l0, zS)
	a = m.M
	eg = ab7
jD:
	o1 = 0
	zU = 359
	if eg == o1 {
		pv = zU
		pw = o1
		goto aZ
	}
	zV = Fn5537(m, eg, aD)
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
	ab0 = *(*int32)(unsafe.Add(a, uint32(oT)+4))
	ab1 = m.G12
	if ab0 == ab1 {
		goto jE
	}
	jV = b0
	jW = -2147483647
	fa = 0
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fa
	ab2 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ab2
	zI = m.G1
	ab3 = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ab3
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
	ab4 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	gZ = m.Env.PyObject_Vectorcall(m, ab4, jV, jW, ef)
	a = m.M
	Fn5387(m, fa)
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
	Fn5443(m, gZ, g0, g0)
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
	ab8 = m.Env.PyObject_GetAttr(m, l0, zS)
	a = m.M
	eg = ab8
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
	ac0 = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ac0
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
	acV = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = acV
	acW = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = acW
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = j8
	acX = *(*int32)(unsafe.Add(a, uint32(j8)+8))
	AG = acX + 33
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = AG
	AH = *(*int32)(unsafe.Add(a, uint32(j8)+16))
	AI = AH<<25>>31 + int32(uint32(AH)>>2)&7
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = AI
	ff = Fn5526(m, b+192, 3, AG, AI)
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
	acY = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	acZ = m.G12
	if acY == acZ {
		goto jL
	}
	da = b2
	fg = AL
	j9 = b0
	ka = -2147483647
	goto y
jz:
	acf = m.G1
	acg = *(*int32)(unsafe.Add(a, uint32(acf)+uint32(_consts[18])))
	z8 = Fn5402(m, acg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = z8
	g4 = 365
	if z8 == 0 {
		j6 = g4
		goto a0
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ach = m.G27
	if o3 != ach {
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
	act = m.G1
	jZ = m.Env.PyObject_Repr(m, jX)
	a = m.M
	if jZ == 0 {
		goto c9
	}
	acu = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[31])))
	acv = *(*int32)(unsafe.Add(a, uint32(jZ)+4))
	acw = m.G27
	if acv != acw {
		goto jP
	}
	cz = jZ
jQ:
	o4 = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	acx = m.G27
	if o4 != acx {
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
	acJ = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = acJ
	acK = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = acK
	acL = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = acL
	acM = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = acM
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cz
	acN = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bJ
	acO = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = cA
	acP = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	Ac = acO + acN + acP + 240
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
	fd = Fn5526(m, b+224, j3, Ac, Ag)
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
	ab9 = m.G1
	aca = *(*int32)(unsafe.Add(a, uint32(ab9)+uint32(_consts[18])))
	b2 = Fn5402(m, aca)
	a = m.M
	if b2 == 0 {
		j6 = g2
		goto a0
	}
	acb = m.G1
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
	acc = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[31])))
	acd = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	ace = m.G27
	if acd == ace {
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = g3
		j8 = g3
		goto c6
	}
	o2 = Fn5527(m, g3, acc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = o2
	if o2 != 0 {
		j8 = o2
		goto c6
	}
	goto c5
jO:
	aci = m.G26
	if o3 != aci {
		goto jT
	}
	acj = m.G26
	ack = *(*int32)(unsafe.Add(a, uint32(acj)+44))
	acl = m.T0[ack].(func(*base.Module, int32) int32)(m, aD)
	a = m.M
	jY = acl
db:
	if jY != 0 {
		bJ = jY
		goto c8
	}
	j6 = 366
	goto a0
jT:
	acm = m.G10
	if o3 == acm {
		acn = m.G10
		aco = *(*int32)(unsafe.Add(a, uint32(acn)+44))
		acp = m.T0[aco].(func(*base.Module, int32) int32)(m, aD)
		a = m.M
		jY = acp
		goto db
	}
	acq = m.G1
	acr = *(*int32)(unsafe.Add(a, uint32(acq)+uint32(_consts[31])))
	acs = m.Env.PyObject_Format(m, aD, acr)
	a = m.M
	jY = acs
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
	Aa = Fn5527(m, jZ, acu)
	a = m.M
	if Aa == 0 {
		goto c9
	}
	cz = Aa
	goto jQ
jR:
	acy = m.G26
	if o4 != acy {
		goto jU
	}
	acz = m.G26
	acA = *(*int32)(unsafe.Add(a, uint32(acz)+44))
	acB = m.T0[acA].(func(*base.Module, int32) int32)(m, aD)
	a = m.M
	j0 = acB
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
	acC = m.G10
	if o4 == acC {
		acD = m.G10
		acE = *(*int32)(unsafe.Add(a, uint32(acD)+44))
		acF = m.T0[acE].(func(*base.Module, int32) int32)(m, aD)
		a = m.M
		j0 = acF
		goto dc
	}
	acG = m.G1
	acH = *(*int32)(unsafe.Add(a, uint32(acG)+uint32(_consts[31])))
	acI = m.Env.PyObject_Format(m, aD, acH)
	a = m.M
	j0 = acI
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
	acQ = *(*int32)(unsafe.Add(a, uint32(o8)+4))
	acR = m.G12
	if acQ == acR {
		goto jV
	}
	fe = 0
	j4 = -2147483647
	j5 = a8
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = fd
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = fe
	Ar = m.G1
	acS = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = acS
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
	Fn5443(m, Az, g6, g6)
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
	acT = *(*int32)(unsafe.Add(a, uint32(b)+272))
	acU = m.Env.PyObject_Vectorcall(m, acT, j5, j4, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = acU
	Fn5387(m, fe)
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
	Fn5443(m, A1, hb, hb)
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
	ac1 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	AS = ac1
j3:
	ac2 = m.Env.PyObject_Vectorcall(m, da, j9, ka, AS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ac2
	Fn5387(m, fg)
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
	ac6 = m.G5
	if fi == ac6 {
		goto cN
	}
	Bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Bs
	Bt = m.G1
	ac7 = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[2])))
	pJ = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[13])))
	ac8 = *(*int32)(unsafe.Add(a, uint32(pJ)+12))
	hf = m.Env.X_PyDict_GetItem_KnownHash(m, ac7, pJ, ac8)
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
	adc = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(adc)+uint32(_consts[41])))
	add = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	By = *(*int32)(unsafe.Add(a, uint32(add)+72))
	if By == 0 {
		goto j5
	}
	ade = m.T0[By].(func(*base.Module, int32, int32) int32)(m, cB, Bx)
	a = m.M
	b3 = ade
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
	ac9 = m.G22
	ada = *(*int32)(unsafe.Add(a, uint32(ac9)))
	adb = m.Env.PyErr_GivenExceptionMatches(m, Bv, ada)
	a = m.M
	if adb == 0 {
		goto cu
	}
	m.Env.PyErr_Clear(m)
	a = m.M
j8:
	Bw = Fn5413(m, pJ)
	a = m.M
	if Bw == 0 {
		goto cu
	}
	cB = Bw
	goto dm
j5:
	adf = m.Env.PyObject_GetAttr(m, cB, Bx)
	a = m.M
	b3 = adf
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
	hg = Fn5540(m, fi, pK, pK)
	a = m.M
	if hg == 0 {
		dc = 0
		V8 = dc
		V9 = kk
		Wa = dc
		Wb = dc
		Wc = dc
		Wd = b3
		We = dc
		Wf = dc
		Wg = dc
		Wh = dc
		Wi = pK
		goto cs
	}
	adg = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	adh = m.G12
	if adg == adh {
		goto j9
	}
	km = -2147483647
	el = b3
	kn = b0
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hg
	adi = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = adi
	b4 = Fn5407(m, el, kn, km)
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
		V0 = kk
		goto cw
	}
	adj = m.G18
	if b4 == adj {
		goto dq
	}
	adk = m.G17
	if b4 == adk {
		goto dq
	}
	adl = m.G5
	if b4 != adl {
		goto ka
	}
dq:
	adm = m.G18
	BW = base.B2i32(b4 == adm)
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
	adp = m.G22
	adq = *(*int32)(unsafe.Add(a, uint32(adp)))
	adr = m.Env.PyErr_GivenExceptionMatches(m, B1, adq)
	a = m.M
	if adr == 0 {
		goto cx
	}
	m.Env.PyErr_Clear(m)
	a = m.M
kd:
	B2 = Fn5413(m, pO)
	a = m.M
	if B2 == 0 {
		goto cx
	}
	bL = B2
	goto cO
i7:
	adv = m.Env.PyObject_GetAttr(m, l0, B4)
	a = m.M
	b5 = adv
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
	adw = m.T0[Ca].(func(*base.Module, int32, int32) int32)(m, b5, bK)
	a = m.M
	dd = adw
ds:
	if dd != 0 {
		goto ke
	}
	VX = b5
	VY = 0
	goto cy
dr:
	if B8 == 0 {
		goto kf
	}
	adx = *(*int32)(unsafe.Add(a, uint32(B8)+12))
	if adx != 0 {
		ady = Fn5531(m, b5, bK)
		a = m.M
		dd = ady
		goto ds
	}
kf:
	adz = Fn5532(m, b5, bK)
	a = m.M
	dd = adz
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
	adA = *(*int32)(unsafe.Add(a, uint32(pP)+4))
	adB = m.G12
	if adA == adB {
		goto kg
	}
	cC = 0
	kq = b0
	kr = -2147483648
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = cC
	adC = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(adC)+uint32(_consts[42])))
	if em != 0 {
		goto kh
	}
	Cq = dd
	Cr = cC
ki:
	V1 = 0
	V2 = kp
	V3 = Cq
	V4 = Cr
	V5 = bL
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
	adG = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	adH = m.G12
	if adG == adH {
		goto km
	}
	Cw = -2147483646
	fj = 0
	Cx = b0
	hl = bL
kn:
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = fj
	adI = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = adI
	adJ = m.G1
	adK = *(*int32)(unsafe.Add(a, uint32(adJ)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = adK
	fk = Fn5407(m, hl, Cx, Cw)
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
		V0 = kp
		goto cw
	}
	CE = 0
	adL = m.Env.PyDict_SetItem(m, al, bK, fk)
	a = m.M
	if CE <= adL {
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
	adD = *(*int32)(unsafe.Add(a, uint32(b)+272))
	adE = m.Env.PyObject_Vectorcall(m, adD, kq, kr, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = adE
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
	adF = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if adF != 0 {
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
	adM = m.Env.PyObject_DelAttr(m, l0, bK)
	a = m.M
	if adM != -1 {
		cx = bK
		bl = fi
		goto cH
	}
	goto i4
iy:
	CH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = CH
	adN = m.G1
	adO = *(*int32)(unsafe.Add(a, uint32(adN)+uint32(_consts[43])))
	hn = Fn5402(m, adO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = hn
	if hn != 0 {
		goto ks
	}
	b6 = 0
	Vj = b6
	Vk = b6
	Vl = b6
	Vm = b6
	Vn = b6
	Vo = b6
	Vp = b6
	Vq = b6
	Vr = b6
	Vs = b6
	Vt = CH
kt:
	Vu = 0
	vB = Vj
	vC = Vk
	vD = Vl
	vE = Vm
	vF = Vn
	vG = Vo
	vH = Vp
	vI = Vq
	vJ = Vr
	vK = Vs
	vL = Vt
	vM = Vu
	vN = Vu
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
	adP = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	adQ = m.G12
	if adP != adQ {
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
	adR = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = adR
	adS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	a9 = Fn5407(m, adS, kt, ks)
	a = m.M
	adT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn5387(m, adT)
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
	Vj = vu
	Vk = vv
	Vl = vw
	Vm = vx
	Vn = vy
	Vo = vz
	Vp = vA
	Vq = nH
	Vr = nH
	Vs = nH
	Vt = nH
	goto kt
kw:
	CO = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	adU = m.G13
	if CO == adU {
		goto kx
	}
	adV = m.G14
	if CO != adV {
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
	adW = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	CS = adW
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
	Vf = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < Vf {
		goto dI
	}
	Vg = Vf + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = Vg
	if Vg != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
dI:
	apu = Fn5534(m)
	a = m.M
	if apu != 0 {
		goto kC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = Ve
	Vh = m.G1
	if qc != 0 {
		goto kD
	}
	Vi = 27635
kE:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Vh + Vi
	apv = m.G9
	apw = *(*int32)(unsafe.Add(a, uint32(apv)))
	apx = m.Env.PyErr_Format(m, apw, Vh+53039, b+160)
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
	ad4 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(ad4)+112))
	qc = m.T0[qb].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = qc
	if qc != 0 {
		goto kG
	}
	Ve = 0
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
	adX = m.G1
	adY = m.G9
	adZ = *(*int32)(unsafe.Add(a, uint32(adY)))
	ad0 = m.Env.PyErr_Format(m, adZ, adX+124945, b+128)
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
	CW = 27635
kL:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = CV + CW
	ad1 = m.G9
	ad2 = *(*int32)(unsafe.Add(a, uint32(ad1)))
	ad3 = m.Env.PyErr_Format(m, ad2, CV+53039, b+144)
	a = m.M
	qa = p7
	goto bc
kK:
	CW = 125320
	goto kL
kG:
	C3 = m.T0[qb].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = C3
	if C3 == 0 {
		Ve = 1
		goto dH
	}
	C4 = 0
	ad5 = m.T0[qb].(func(*base.Module, int32) int32)(m, bx)
	a = m.M
	ad6 = Fn5538(m, ad5, 2)
	a = m.M
	if !(C4 <= ad6) {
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
	ad7 = m.G5
	if j == ad7 {
		C8 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = C8 + 20102
		ad8 = m.G4
		ad9 = *(*int32)(unsafe.Add(a, uint32(ad8)))
		aea = m.Env.PyErr_Format(m, ad9, C8+125025, b)
		a = m.M
		aeb = m.G5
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
		af = aeb
		ag = g
		ah = e
		ai = f
		goto a
	}
	aec = m.G1
	aed = *(*int32)(unsafe.Add(a, uint32(aec)+uint32(_consts[44])))
	aS = Fn5533(m, j, 0, aed, b+268, b+264)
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
	aee = m.G5
	aef = m.G17
	aeg = m.G18
	qe = base.B2i32(l3 == aeg)
	C9 = qe | (base.B2i32(l3 == aef) | base.B2i32(l3 == aee))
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
	aeh = *(*int32)(unsafe.Add(a, uint32(b)+268))
	aei = *(*int32)(unsafe.Add(a, uint32(b)+264))
	aej = Fn5530(m, aS, aeh, b+276, b+284, b+272, aei)
	a = m.M
	switch aej + 1 {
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
	aek = m.G13
	if Dd == aek {
		goto kN
	}
	ael = m.G14
	if Dd != ael {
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
	aem = *(*int32)(unsafe.Add(a, uint32(de)+12))
	Dh = aem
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
	aeB = m.G1
	hu = *(*int32)(unsafe.Add(a, uint32(aeB)+uint32(_consts[19])))
	aeC = m.G5
	if hu != aeC {
		goto kQ
	}
	aeD = m.G5
	if c == aeD {
		aI = c
		aG = h
		aH = k
		goto b
	}
bh:
	Hq = 378
	cJ = m.Env.PyObject_RichCompare(m, c, hu, int32(2))
	a = m.M
	if cJ == 0 {
		UJ = Hq
		goto dO
	}
	agZ = m.G18
	if cJ == agZ {
		goto dP
	}
	ag0 = m.G17
	if cJ == ag0 {
		goto dP
	}
	ag1 = m.G5
	if cJ != ag1 {
		goto kR
	}
dP:
	ag2 = m.G18
	rg = base.B2i32(cJ == ag2)
kS:
	Hr = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < Hr {
		goto dQ
	}
	Hs = Hr + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = Hs
	if Hs != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
dQ:
	Ht = 0
	if rg < Ht {
		iR = Hq
		iS = ak
		iT = Ht
		goto p
	}
	Hu = rg
kT:
	if Hu != 0 {
		aI = c
		aG = h
		aH = k
		goto b
	}
	ag4 = m.G1
	ag5 = *(*int32)(unsafe.Add(a, uint32(ag4)+uint32(_consts[45])))
	Hv = Fn5402(m, ag5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Hv
	Hw = 384
	if Hv == 0 {
		UJ = Hw
		goto dO
	}
	ag6 = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(ag6)+uint32(_consts[46])))
	ag7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Hy = *(*int32)(unsafe.Add(a, uint32(ag7)+72))
	if Hy == 0 {
		goto kU
	}
	ag8 = m.T0[Hy].(func(*base.Module, int32, int32) int32)(m, l1, Hx)
	a = m.M
	dz = ag8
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
	UB = u1
	UC = uX
	UD = uY
	UE = u1
	UF = u1
	UG = uZ
	UH = u0
kX:
	UI = 0
	u2 = as
	u3 = UB
	u4 = UC
	u5 = UI
	u6 = UD
	u7 = UE
	u8 = UF
	u9 = UI
	va = UG
	vb = az
	vc = aA
	vd = UH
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
	UK = 0
	UL = vf
	UM = vg
	UN = vh
	UO = vi
	UP = vj
	UQ = vk
	UR = vl
	US = vm
	UT = vn
	UU = vo
	UV = UK
	UW = UK
	UX = vp
	UY = vq
	UZ = vr
	U0 = vs
kY:
	U1 = 0
	v = b
	y = aE
	z = UL
	A = i
	l = UM
	B = UN
	n = aS
	C = t
	o = UO
	D = d
	p = UP
	q = UQ
	r = UR
	s = US
	E = UT
	F = UU
	G = UV
	H = UW
	I = U1
	J = au
	K = u
	L = am
	N = ar
	O = UX
	P = UY
	Q = UZ
	R = aZ
	S = a0
	T = U0
	U = h
	V = k
	W = c
	X = ay
	Y = aL
	Z = aK
	aa = aw
	ab = U1
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
dU:
	Vd = 0
	v = b
	y = aE
	z = as
	A = i
	l = U3
	B = U4
	n = aS
	C = t
	o = U5
	D = d
	p = U6
	q = U7
	r = U8
	s = U9
	E = aj
	F = Va
	G = Vb
	H = Vc
	I = Vd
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
	ab = Vd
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
	U3 = nA
	U4 = nB
	U5 = nC
	U6 = nD
	U7 = nE
	U8 = nF
	U9 = nG
	Va = vt
	Vb = vt
	Vc = vt
	goto dU
dV:
	iV = 0
	nA = iV
	nB = 377
	nC = U2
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
	nw = UJ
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
	UA = 0
	UL = as
	UM = Uq
	UN = Ur
	UO = Us
	UP = Ut
	UQ = Uu
	UR = Uv
	US = Uw
	UT = Ux
	UU = UA
	UV = UA
	UW = Uy
	UX = az
	UY = aA
	UZ = Uz
	U0 = ak
	goto kY
dX:
	Up = 0
	Uq = Uh
	Ur = Ui
	Us = Up
	Ut = Uj
	Uu = Uk
	Uv = Ul
	Uw = Up
	Ux = Um
	Uy = Un
	Uz = Uo
	goto dW
g:
	nv = 0
	Uh = nv
	Ui = eW
	Uj = nv
	Uk = nv
	Ul = nv
	Um = eX
	Un = eY
	Uo = eZ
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
	u2 = T5
	u3 = T6
	u4 = T7
	u5 = T8
	u6 = T9
	u7 = Ua
	u8 = Ub
	u9 = 0
	va = Uc
	vb = Ud
	vc = Ue
	vd = Uf
	ve = Ug
	goto dS
l:
	uN = 0
	T5 = gj
	T6 = uN
	T7 = gk
	T8 = gl
	T9 = gm
	Ua = uN
	Ub = uN
	Uc = gn
	Ud = gp
	Ue = gq
	Uf = gr
	Ug = gs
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
	B = TZ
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
	I = T1
	J = au
	K = u
	L = am
	N = ar
	O = az
	P = aA
	Q = at
	R = T4
	S = T3
	T = T2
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
	B = TU
	n = aS
	C = t
	o = TV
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
	R = TY
	S = TX
	T = TW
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
	TT = 0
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
	I = TT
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
	ab = TT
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
	TS = 0
	up = TJ
	uq = TK
	ur = TL
	us = TM
	ut = TN
	uu = TO
	uv = TP
	uw = TQ
	ux = TS
	uy = TS
	uz = TR
	goto bl
d2:
	gi = 0
	vf = as
	vg = gi
	vh = TI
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
	apq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = apq
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = gg
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = gh
	apr = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(apr)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = iP
	if iP != 0 {
		goto kZ
	}
	TC = d8
	TD = gg
	TE = gh
k0:
	TF = 0
	T5 = as
	T6 = TF
	T7 = sn
	T8 = TC
	T9 = TD
	Ua = TF
	Ub = TE
	Uc = aM
	Ud = az
	Ue = aA
	Uf = w
	Ug = ak
	goto dY
k1:
	iN = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	Tn = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < Tn {
		goto k2
	}
	*(*int32)(unsafe.Add(a, uint32(iO))) = Tn + 1
k2:
	To = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < To {
		goto k3
	}
	*(*int32)(unsafe.Add(a, uint32(iN))) = To + 1
k3:
	ub = 2
	uc = b + 180
	Tp = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < Tp {
		d8 = iN
		ns = ub
		gh = iO
		nt = uc
		goto C
	}
	Tq = Tp + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = Tq
	if Tq != 0 {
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
	Ti = m.G1
	apl = *(*int32)(unsafe.Add(a, uint32(Ti)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = apl
	apm = *(*int32)(unsafe.Add(a, uint32(Ti)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = apm
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = nr
	apn = *(*int32)(unsafe.Add(a, uint32(nr)+8))
	Tj = *(*int32)(unsafe.Add(a, uint32(nr)+16))
	gg = Fn5526(m, b+192, 3, apn+79, Tj<<25>>31+int32(uint32(Tj)>>2)&7)
	a = m.M
	if gg == 0 {
		goto d3
	}
	ua = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Tk = *(*int32)(unsafe.Add(a, uint32(ua)))
	if 1073741823 < Tk {
		goto d5
	}
	Tl = Tk + -1
	*(*int32)(unsafe.Add(a, uint32(ua))) = Tl
	if Tl != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, ua)
	a = m.M
d5:
	Tm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Tm
	apo = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	app = m.G12
	if apo == app {
		goto k1
	}
	d8 = ce
	ns = -2147483647
	gh = Tm
	nt = b + 184
	goto C
d6:
	v = b
	y = aE
	z = a4
	A = i
	l = S6
	B = S7
	n = aS
	C = t
	o = S8
	D = d
	p = S9
	q = Ta
	r = Tb
	s = Tc
	E = aM
	F = Td
	G = Te
	H = Tf
	I = Tg
	J = au
	K = u
	L = am
	N = ar
	O = Th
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
	Fn5387(m, iL)
	a = m.M
	iM = 0
	S6 = iH
	S7 = iI
	S8 = cW
	S9 = iJ
	Ta = Rh
	Tb = iK
	Tc = iM
	Td = iM
	Te = iM
	Tf = iM
	Tg = iM
	Th = a2
	goto d6
d7:
	S5 = 0
	iH = S2
	iI = S3
	iJ = S4
	iK = S5
	iL = S5
	goto q
bn:
	S1 = 0
	S2 = S1
	S3 = t9
	S4 = S1
	goto d7
d8:
	S0 = 0
	iH = S0
	iI = eS
	iJ = S0
	iK = bZ
	iL = iw
	goto q
d9:
	SZ = 0
	iH = SZ
	iI = eS
	iJ = SX
	iK = SZ
	iL = SY
	goto q
k4:
	SX = 0
	SY = nq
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
	aeI = m.G1
	DK = *(*int32)(unsafe.Add(a, uint32(aeI)+uint32(_consts[49])))
	aeJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	DL = *(*int32)(unsafe.Add(a, uint32(aeJ)+72))
	if DL == 0 {
		goto k5
	}
	aeK = m.T0[DL].(func(*base.Module, int32, int32) int32)(m, l1, DK)
	a = m.M
	bP = aeK
k6:
	DM = 0
	DN = 545
	if bP == DM {
		Hp = DN
		goto eb
	}
	aeM = m.G18
	if bP == aeM {
		goto ec
	}
	aeN = m.G17
	if bP == aeN {
		goto ec
	}
	aeO = m.G5
	if bP != aeO {
		goto k7
	}
ec:
	aeP = m.G18
	DQ = base.B2i32(bP == aeP)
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
	aeQ = m.G1
	aeR = *(*int32)(unsafe.Add(a, uint32(aeQ)+uint32(_consts[50])))
	hw = Fn5402(m, aeR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = hw
	DT = 546
	if hw == 0 {
		Hp = DT
		goto eb
	}
	aeS = *(*int32)(unsafe.Add(a, uint32(hw)+4))
	aeT = m.G12
	if aeS == aeT {
		goto k9
	}
	kv = -2147483646
	hy = 0
	kw = a8
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hy
	aeU = *(*int32)(unsafe.Add(a, uint32(b)+284))
	kx = Fn5407(m, aeU, kw, kv)
	a = m.M
	Fn5387(m, hy)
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
	Hh = fq
	Hi = DT
	Hj = fq
	Hk = fq
	Hl = fq
	Hm = fq
	Hn = fq
	Ho = D0
lb:
	hR = 0
	fC = as
	fD = Hh
	fE = Hi
	fF = Hj
	fG = hR
	fH = Hk
	fI = Hl
	fJ = Hm
	fK = Hn
	fL = hR
	fM = hR
	fN = hR
	fO = hR
	fP = Ho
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
	aez = m.T0[qp].(func(*base.Module, int32) int32)(m, by)
	a = m.M
	aeA = Fn5538(m, aez, 2)
	a = m.M
	if DA <= aeA {
		goto ld
	}
	fp = 0
	U3 = hs
	U4 = 377
	U5 = fp
	U6 = by
	U7 = fp
	U8 = fp
	U9 = fp
	Va = fp
	Vb = fp
	Vc = DA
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
	aen = m.G1
	aeo = m.G9
	aep = *(*int32)(unsafe.Add(a, uint32(aeo)))
	aeq = m.Env.PyErr_Format(m, aep, aen+124945, b+32)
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
		U2 = qh
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hr
	Dk = m.G1
	if hr == 1 {
		goto li
	}
	Dl = 27635
lj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Dk + Dl
	aer = m.G9
	aes = *(*int32)(unsafe.Add(a, uint32(aer)))
	aet = m.Env.PyErr_Format(m, aes, Dk+53039, b+48)
	a = m.M
	Dz = qh
	goto ef
li:
	Dl = 125320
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
	aeu = *(*int32)(unsafe.Add(a, uint32(by)+4))
	qp = *(*int32)(unsafe.Add(a, uint32(aeu)+112))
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
	aev = Fn5534(m)
	a = m.M
	if aev != 0 {
		U2 = Dw
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Dt
	Dx = m.G1
	if qq != 0 {
		goto ll
	}
	Dy = 27635
lm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Dx + Dy
	aew = m.G9
	aex = *(*int32)(unsafe.Add(a, uint32(aew)))
	aey = m.Env.PyErr_Format(m, aex, Dx+53039, b+64)
	a = m.M
	Dz = Dw
	goto ef
ll:
	Dy = 125320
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
	aeE = m.G10
	if qr == aeE {
		goto bh
	}
	aeF = m.G26
	if qr != aeF {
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
	aeG = m.G27
	if qr != aeG {
		goto bh
	}
	if c == hu {
		aI = c
		aG = h
		aH = k
		goto b
	}
	aeH = m.Env.PyUnicode_Equal(m, c, hu)
	a = m.M
	Hu = base.B2i32(aeH != 0)
	goto kT
k5:
	aeL = m.Env.PyObject_GetAttr(m, l1, DK)
	a = m.M
	bP = aeL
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
	do = Hp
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
	Hh = hv
	Hi = DN
	Hj = bP
	Hk = hv
	Hl = hv
	Hm = hv
	Hn = hv
	Ho = DO
	goto lb
D:
	aeV = m.G5
	D3 = *(*int32)(unsafe.Add(a, uint32(aeV)))
	if 1073741823 < D3 {
		goto lo
	}
	aeW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aeW))) = D3 + 1
lo:
	D4 = 0
	aeX = m.G1
	aeY = *(*int32)(unsafe.Add(a, uint32(aeX)+uint32(_consts[51])))
	D5 = m.Env.PySequence_Contains(m, j, aeY)
	a = m.M
	aeZ = m.G5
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
	dy = aeZ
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
	ae0 = m.G5
	if D5 == 1 {
		goto ls
	}
	D6 = 0
	cF = as
	cG = 0
	cH = D6
	cI = D6
	bA = ae0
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
	fG = Ha
	fH = Hb
	fI = Hc
	fJ = Hd
	fK = He
	fL = Hf
	fM = Hg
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
	Ha = re
	Hb = lb
	Hc = lc
	Hd = ld
	He = le
	Hf = re
	Hg = re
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
	agT = m.G5
	agU = Fn5534(m)
	a = m.M
	if agU == kN {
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
	kW = agT
	goto G
eo:
	kM = 0
	G3 = bR
	G6 = GE
	G7 = F5
	G8 = kM
	Ha = kM
	Hb = GF
	Hc = GG
	Hd = kM
	He = kM
	Hf = ba
	Hg = bS
	rf = GH
	goto ei
ls:
	ae1 = m.G5
	D7 = *(*int32)(unsafe.Add(a, uint32(ae1)))
	if 1073741823 < D7 {
		goto lv
	}
	ae2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae2))) = D7 + 1
lv:
	qx = 0
	ae3 = m.G1
	ae4 = *(*int32)(unsafe.Add(a, uint32(ae3)+uint32(_consts[51])))
	D8 = m.Env.PySequence_Contains(m, x, ae4)
	a = m.M
	ae5 = m.G5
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
		lf = ae5
		goto E
	}
	if D8 != 0 {
		bR = as
		goto ep
	}
	D9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ae6 = m.G14
	if D9 == ae6 {
		goto lw
	}
	ae7 = m.G13
	if D9 != ae7 {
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
	afa = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	afb = m.G14
	Ef = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	hz = *(*int32)(unsafe.Add(a, uint32(b)+268))
	if afa != afb {
		goto lC
	}
	if Ef <= hz {
		goto H
	}
	afc = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	qz = *(*int32)(unsafe.Add(a, uint32(afc+hz<<2)))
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
	Fn5387(m, kz)
	a = m.M
	En = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = En
	afg = m.G1
	afh = *(*int32)(unsafe.Add(a, uint32(afg)+uint32(_consts[52])))
	qD = m.G5
	aV = Fn5528(m, bn, afh, qD)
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
	agS = m.G5
	m.Env.X_Py_Dealloc(m, agS)
	a = m.M
	cF = q7
	cG = q8
	cH = q9
	cI = ra
	bA = rb
	goto h
ep:
	FE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	af4 = m.G16
	af5 = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(af5)+uint32(_consts[51])))
	if FE == af4 {
		goto lF
	}
	af6 = m.G35
	if FE != af6 {
		goto lG
	}
lF:
	af7 = Fn5557(m, j, FF)
	a = m.M
	a6 = af7
lH:
	af9 = m.G5
	hF = 571
	if a6 == 0 {
		GY = bR
		GZ = hF
		G2 = af9
		goto ej
	}
	FG = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	aga = m.G13
	if FG == aga {
		goto lI
	}
	agb = m.G14
	if FG != agb {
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
	agc = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	FK = agc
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
	agt = m.G18
	if ba == agt {
		goto ev
	}
	agu = m.G17
	if ba == agu {
		goto ev
	}
	agv = m.G5
	if ba != agv {
		goto lL
	}
ev:
	agw = m.G18
	F4 = base.B2i32(ba == agw)
lM:
	if F4 == 0 {
		et = bS
		goto ew
	}
	agy = m.G1
	agz = *(*int32)(unsafe.Add(a, uint32(agy)+uint32(_consts[53])))
	agA = m.G5
	F5 = 574
	dj = Fn5402(m, agz)
	a = m.M
	if dj != 0 {
		goto lN
	}
	qU = 0
	GE = qU
	GF = qU
	GG = qU
	GH = agA
	goto eo
lx:
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = -1
	ae8 = m.G5
	Ec = 554
	ky = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if ky == 0 {
		GY = as
		GZ = Ec
		G2 = ae8
		goto ej
	}
	ae9 = *(*int32)(unsafe.Add(a, uint32(ky)+4))
	Ed = *(*int32)(unsafe.Add(a, uint32(ae9)+112))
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
	afm = m.G5
	if Es <= Et {
		Eu = Et
		goto ey
	}
	GN = 562
	GO = Es
	GP = afm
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
	afd = m.G25
	afe = *(*int32)(unsafe.Add(a, uint32(afd)))
	Ek = m.G5
	aff = Fn5432(m, Ej, afe)
	a = m.M
	if aff != 0 {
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
	afi = m.G5
	Eo = *(*int32)(unsafe.Add(a, uint32(afi)))
	if 1073741823 < Eo {
		goto eA
	}
	afj = m.G5
	Ep = Eo + -1
	*(*int32)(unsafe.Add(a, uint32(afj))) = Ep
	if Ep != 0 {
		goto eA
	}
	afk = m.G5
	m.Env.X_Py_Dealloc(m, afk)
	a = m.M
eA:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	afl = m.G5
	if aV == afl {
		kz = bn
		goto lA
	}
	goto lO
ey:
	if Eu == 0 {
		goto eB
	}
	afn = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(afn)+uint32(_consts[54])))
	afo = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	Ew = *(*int32)(unsafe.Add(a, uint32(afo)+72))
	if Ew == 0 {
		goto lQ
	}
	afp = m.T0[Ew].(func(*base.Module, int32, int32) int32)(m, aV, Ev)
	a = m.M
	bQ = afp
lR:
	afr = m.G5
	Ex = 562
	if bQ != 0 {
		goto lS
	}
	GN = Ex
	GO = 0
	GP = afr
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
	af2 = m.G5
	Fd = *(*int32)(unsafe.Add(a, uint32(af2)))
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
	afq = m.Env.PyObject_GetAttr(m, aV, Ev)
	a = m.M
	bQ = afq
	goto lR
lS:
	afs = m.G18
	if bQ == afs {
		goto eF
	}
	aft = m.G17
	if bQ == aft {
		goto eF
	}
	afu = m.G5
	if bQ != afu {
		goto lV
	}
eF:
	afv = m.G18
	EA = base.B2i32(bQ == afv)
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
	afx = m.G1
	afy = *(*int32)(unsafe.Add(a, uint32(afx)+uint32(_consts[55])))
	afz = m.G5
	EE = 564
	bz = Fn5402(m, afy)
	a = m.M
	if bz != 0 {
		goto lX
	}
	qE = 0
	Fg = qE
	Fh = EE
	Fi = qE
	Fj = qE
	Fk = afz
	goto eE
lV:
	Ey = 0
	Ez = m.Env.PyObject_IsTrue(m, bQ)
	a = m.M
	afw = m.G5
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
	fO = afw
	fP = Ey
	goto r
lX:
	afA = m.G1
	afB = *(*int32)(unsafe.Add(a, uint32(afA)+uint32(_consts[53])))
	afC = m.G5
	dh = Fn5402(m, afB)
	a = m.M
	if dh == 0 {
		EF = 0
		Fg = EF
		Fh = 565
		Fi = EF
		Fj = bz
		Fk = afC
		goto eE
	}
	afD = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(afD)+uint32(_consts[56])))
	afE = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	EH = *(*int32)(unsafe.Add(a, uint32(afE)+72))
	if EH == 0 {
		goto lY
	}
	afF = m.T0[EH].(func(*base.Module, int32, int32) int32)(m, dh, EG)
	a = m.M
	b7 = afF
lZ:
	afH = m.G5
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
	Fs = afH
	goto eD
lY:
	afG = m.Env.PyObject_GetAttr(m, dh, EG)
	a = m.M
	b7 = afG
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
	afI = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(afI)+uint32(_consts[57])))
	afJ = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	EL = *(*int32)(unsafe.Add(a, uint32(afJ)+72))
	if EL == 0 {
		goto l1
	}
	afK = m.T0[EL].(func(*base.Module, int32, int32) int32)(m, aV, EK)
	a = m.M
	fs = afK
l2:
	afM = m.G5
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
	FC = afM
	goto eC
l1:
	afL = m.Env.PyObject_GetAttr(m, aV, EK)
	a = m.M
	fs = afL
	goto l2
l3:
	afN = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	afO = m.G12
	if afN == afO {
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
	afP = Fn5407(m, hB, ER, EQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = afP
	Fn5387(m, qI)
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
	afQ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	afR = m.G5
	EW = 0
	if afQ != 0 {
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
	dy = afR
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
	afS = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	afT = m.G12
	if afS == afT {
		goto l9
	}
	di = bz
	kB = -2147483648
	kC = a8
br:
	afU = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = afU
	afV = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = afV
	afW = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = afW
	afX = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(afX)+uint32(_consts[58])))
	if eq != 0 {
		goto ma
	}
	E8 = di
mb:
	afZ = m.G5
	kE = 0
	GQ = EW
	GR = EE
	GS = kE
	GT = kE
	GU = E8
	GV = kE
	GW = kE
	GX = afZ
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
	af0 = m.G5
	E9 = *(*int32)(unsafe.Add(a, uint32(af0)))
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
	afY = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn5387(m, afY)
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
	af1 = m.G5
	Fb = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(af1))) = Fb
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
	af3 = m.G5
	Ff = Fd + -1
	*(*int32)(unsafe.Add(a, uint32(af3))) = Ff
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
	af8 = m.Env.PyObject_GetItem(m, j, FF)
	a = m.M
	a6 = af8
	goto lH
lJ:
	FV = m.Env.PyObject_GetIter(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = FV
	agn = m.G5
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
	lf = agn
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
	agd = m.G1
	age = m.G9
	agf = *(*int32)(unsafe.Add(a, uint32(age)))
	agg = m.Env.PyErr_Format(m, agf, agd+124945, b+80)
	a = m.M
	agh = m.G5
	hH = 0
	k7 = bR
	k8 = hH
	k9 = hF
	la = a6
	lb = hH
	lc = hH
	ld = hH
	le = hH
	lf = agh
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
	agi = m.G5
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
		kW = agi
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hG
	FN = m.G1
	if hG == 1 {
		goto ml
	}
	FO = 27635
mm:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = FN + FO
	agj = m.G9
	agk = *(*int32)(unsafe.Add(a, uint32(agj)))
	agl = m.Env.PyErr_Format(m, agk, FN+53039, b+96)
	a = m.M
	agm = m.G5
	fu = 0
	kO = fu
	kP = a6
	kQ = fu
	kR = fu
	kS = fu
	kT = fu
	kU = fu
	kV = qO
	kW = agm
	goto G
ml:
	FO = 125320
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
	ago = *(*int32)(unsafe.Add(a, uint32(FY)+4))
	qR = *(*int32)(unsafe.Add(a, uint32(ago)+112))
	fv = m.T0[qR].(func(*base.Module, int32) int32)(m, FY)
	a = m.M
	if fv == 0 {
		GI = 0
		goto em
	}
	agp = *(*int32)(unsafe.Add(a, uint32(b)+272))
	qS = m.T0[qR].(func(*base.Module, int32) int32)(m, agp)
	a = m.M
	if qS == 0 {
		GI = 1
		goto em
	}
	agq = *(*int32)(unsafe.Add(a, uint32(b)+272))
	agr = m.T0[qR].(func(*base.Module, int32) int32)(m, agq)
	a = m.M
	ags = Fn5538(m, agr, 2)
	a = m.M
	FZ = m.G5
	if !(0 <= ags) {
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
	agx = m.G5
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
	hP = agx
	goto F
ew:
	q2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = q2
	agJ = m.G1
	agK = *(*int32)(unsafe.Add(a, uint32(agJ)+uint32(_consts[55])))
	agL = m.G5
	Gm = 575
	dk = Fn5402(m, agK)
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
	hP = agL
	goto F
lN:
	agB = m.G1
	F6 = *(*int32)(unsafe.Add(a, uint32(agB)+uint32(_consts[56])))
	agC = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	F7 = *(*int32)(unsafe.Add(a, uint32(agC)+72))
	if F7 == 0 {
		goto mo
	}
	agD = m.T0[F7].(func(*base.Module, int32, int32) int32)(m, dj, F6)
	a = m.M
	qV = agD
mp:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = qV
	agF = m.G5
	if qV != 0 {
		goto mq
	}
	F8 = 0
	GE = F8
	GF = F8
	GG = dj
	GH = agF
	goto eo
mo:
	agE = m.Env.PyObject_GetAttr(m, dj, F6)
	a = m.M
	qV = agE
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
	agG = *(*int32)(unsafe.Add(a, uint32(qW)+4))
	agH = m.G12
	if agG == agH {
		goto mr
	}
	hM = 0
	kH = -2147483646
	kI = a8
bs:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hM
	agI = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Gf = Fn5407(m, agI, kI, kH)
	a = m.M
	Fn5387(m, hM)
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
	agM = *(*int32)(unsafe.Add(a, uint32(dk)+4))
	agN = m.G12
	if agM == agN {
		goto mv
	}
	dl = dk
	kJ = -2147483648
	kK = a8
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = et
	agO = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = agO
	agP = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(agP)+uint32(_consts[58])))
	if eu != 0 {
		goto mw
	}
	Gw = dl
mx:
	agR = m.G5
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
	hP = agR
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
	agQ = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn5387(m, agQ)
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
	YJ = b
	i0 = aE
	i1 = cF
	YK = fy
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
	GM = 27635
mH:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = GL + GM
	agV = m.G9
	agW = *(*int32)(unsafe.Add(a, uint32(agV)))
	agX = m.Env.PyErr_Format(m, agW, GL+53039, b+112)
	a = m.M
	agY = m.G5
	fA = 0
	kO = fA
	kP = kN
	kQ = fA
	kR = fA
	kS = fv
	kT = fA
	kU = fA
	kV = fA
	kW = agY
	goto G
mG:
	GM = 125320
	goto mH
kR:
	ag3 = m.Env.PyObject_IsTrue(m, cJ)
	a = m.M
	rg = ag3
	goto kS
kU:
	ag9 = m.Env.PyObject_GetAttr(m, l1, Hx)
	a = m.M
	dz = ag9
	goto kV
kW:
	aha = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(aha)+uint32(_consts[59])))
	ahb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	HA = *(*int32)(unsafe.Add(a, uint32(ahb)+72))
	if HA == 0 {
		goto mI
	}
	ahc = m.T0[HA].(func(*base.Module, int32, int32) int32)(m, l0, Hz)
	a = m.M
	ew = ahc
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
	ahd = m.Env.PyObject_GetAttr(m, l0, Hz)
	a = m.M
	ew = ahd
	goto mJ
mK:
	rh = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ahe = *(*int32)(unsafe.Add(a, uint32(rh)+4))
	ahf = m.G12
	if ahe == ahf {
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
	ahg = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ahg)+uint32(_consts[60])))
	if ex != 0 {
		goto mM
	}
	HO = dz
	HP = fQ
	HQ = ew
mN:
	UB = HP
	UC = Hw
	UD = HO
	UE = 0
	UF = HQ
	UG = aj
	UH = at
	goto kX
mL:
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+8))
	hS = *(*int32)(unsafe.Add(a, uint32(rh)+12))
	HB = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < HB {
		goto mO
	}
	*(*int32)(unsafe.Add(a, uint32(hS))) = HB + 1
mO:
	HC = *(*int32)(unsafe.Add(a, uint32(ri)))
	if 1073741823 < HC {
		goto mP
	}
	*(*int32)(unsafe.Add(a, uint32(ri))) = HC + 1
mP:
	rj = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ri
	rk = 1
	rl = b + 192
	HD = *(*int32)(unsafe.Add(a, uint32(rj)))
	if 1073741823 < HD {
		fQ = hS
		lg = rl
		lh = rk
		goto bu
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(rj))) = HE
	if HE != 0 {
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
	HR = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < HR {
		goto eV
	}
	HS = HR + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = HS
	if HS != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
eV:
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = dA
	lk = 391
	ahj = m.G1
	ahk = *(*int32)(unsafe.Add(a, uint32(ahj)+uint32(_consts[13])))
	dB = Fn5402(m, ahk)
	a = m.M
	if dB == dA {
		eW = lk
		eX = aj
		eY = dA
		eZ = at
		goto g
	}
	ahl = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(ahl)+uint32(_consts[41])))
	ahm = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	HU = *(*int32)(unsafe.Add(a, uint32(ahm)+72))
	if HU == 0 {
		goto mR
	}
	ahn = m.T0[HU].(func(*base.Module, int32, int32) int32)(m, dB, HT)
	a = m.M
	cK = ahn
mS:
	if cK != 0 {
		goto mT
	}
	hT = 0
	Uq = hT
	Ur = lk
	Us = dB
	Ut = hT
	Uu = hT
	Uv = hT
	Uw = hT
	Ux = aj
	Uy = dA
	Uz = at
	goto dW
mM:
	HF = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < HF {
		goto mU
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = HF + 1
mU:
	ahh = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ahi = m.Env.PyObject_Vectorcall(m, ahh, lg, lh, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ahi
	Fn5387(m, fQ)
	a = m.M
	HG = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < HG {
		goto eW
	}
	HH = HG + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = HH
	if HH != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
eW:
	HI = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < HI {
		goto eX
	}
	HJ = HI + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = HJ
	if HJ != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
eX:
	HK = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < HK {
		goto eY
	}
	HL = HK + -1
	*(*int32)(unsafe.Add(a, uint32(ex))) = HL
	if HL != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
eY:
	rm = *(*int32)(unsafe.Add(a, uint32(b)+284))
	HM = *(*int32)(unsafe.Add(a, uint32(rm)))
	if 1073741823 < HM {
		goto eZ
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(rm))) = HN
	if HN != 0 {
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
	HO = li
	HP = li
	HQ = li
	goto mN
mR:
	aho = m.Env.PyObject_GetAttr(m, dB, HT)
	a = m.M
	cK = aho
	goto mS
mT:
	HV = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < HV {
		goto e0
	}
	HW = HV + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = HW
	if HW != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
e0:
	ahp = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	ahq = m.G12
	if ahp == ahq {
		goto mV
	}
	ey = cK
	ll = -2147483647
	lm = a8
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	ahr = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ahr
	ahs = Fn5407(m, ey, lm, ll)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ahs
	aht = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn5387(m, aht)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	H1 = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < H1 {
		goto e1
	}
	H2 = H1 + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = H2
	if H2 != 0 {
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
	ahu = m.G18
	if ez == ahu {
		goto e2
	}
	ahv = m.G17
	if ez == ahv {
		goto e2
	}
	ahw = m.G5
	if ez != ahw {
		goto mW
	}
e2:
	ahx = m.G18
	ln = ez
	H5 = base.B2i32(ez != ahx)
mX:
	H6 = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < H6 {
		goto e3
	}
	H7 = H6 + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = H7
	if H7 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	if H5 != 0 {
		goto mY
	}
	ahz = m.Env.PySet_Add(m, ay, c)
	a = m.M
	if ahz != -1 {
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
	HX = *(*int32)(unsafe.Add(a, uint32(rn)))
	if 1073741823 < HX {
		goto mZ
	}
	*(*int32)(unsafe.Add(a, uint32(rn))) = HX + 1
mZ:
	HY = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < HY {
		goto m0
	}
	*(*int32)(unsafe.Add(a, uint32(hU))) = HY + 1
m0:
	ro = 2
	rp = b + 192
	HZ = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < HZ {
		ey = hU
		ll = ro
		lm = rp
		goto bv
	}
	H0 = HZ + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = H0
	if H0 != 0 {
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
	H3 = 0
	H4 = m.Env.PyObject_IsTrue(m, ez)
	a = m.M
	if H4 < H3 {
		iR = lk
		iS = ak
		iT = H3
		goto p
	}
	ahy = *(*int32)(unsafe.Add(a, uint32(b)+272))
	ln = ahy
	H5 = base.B2i32(H4 == 0)
	goto mX
mY:
	ahA = m.G1
	ahB = *(*int32)(unsafe.Add(a, uint32(ahA)+uint32(_consts[61])))
	hV = Fn5402(m, ahB)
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
	ahC = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	ahD = m.G12
	if ahC == ahD {
		goto m1
	}
	hX = 0
	lo = -2147483647
	lp = a8
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = hX
	ahE = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ahF = Fn5407(m, ahE, lp, lo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ahF
	Fn5387(m, hX)
	a = m.M
	rv = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Ic = *(*int32)(unsafe.Add(a, uint32(rv)))
	if 1073741823 < Ic {
		goto e4
	}
	Id = Ic + -1
	*(*int32)(unsafe.Add(a, uint32(rv))) = Id
	if Id != 0 {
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
	ahG = m.G18
	if eA == ahG {
		goto e5
	}
	ahH = m.G17
	if eA == ahH {
		goto e5
	}
	ahI = m.G5
	if eA != ahI {
		goto m2
	}
e5:
	ahJ = m.G18
	lq = eA
	Ig = base.B2i32(eA != ahJ)
m3:
	Ih = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < Ih {
		goto e6
	}
	Ii = Ih + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = Ii
	if Ii != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
e6:
	Ij = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Ij
	if Ig == Ij {
		goto m4
	}
	ahL = m.G5
	if l4 == ahL {
		aI = c
		aG = h
		aH = k
		goto b
	}
	lr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = lr
	rw = 398
	ahM = m.G1
	ahN = *(*int32)(unsafe.Add(a, uint32(ahM)+uint32(_consts[62])))
	dC = Fn5402(m, ahN)
	a = m.M
	if dC == lr {
		bf = rw
		bg = lr
		bh = ak
		goto c
	}
	ahO = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	ahP = m.G12
	if ahO == ahP {
		goto m5
	}
	eB = dC
	ls = -2147483647
	lt = a8
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = c
	ahQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ahQ
	ahR = Fn5407(m, eB, lt, ls)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = ahR
	ahS = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn5387(m, ahS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	Io = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < Io {
		goto e7
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(eB))) = Ip
	if Ip != 0 {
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
	ahT = m.G18
	if eC == ahT {
		goto e8
	}
	ahU = m.G17
	if eC == ahU {
		goto e8
	}
	ahV = m.G5
	if eC != ahV {
		goto m6
	}
e8:
	ahW = m.G18
	lu = eC
	Is = base.B2i32(eC != ahW)
m7:
	It = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < It {
		goto e9
	}
	Iu = It + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = Iu
	if Iu != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	if Is != 0 {
		aI = c
		aG = h
		aH = k
		goto b
	}
	Iv = 0
	Iw = m.Env.PySequence_Contains(m, x, c)
	a = m.M
	if Iv <= Iw {
		goto m8
	}
	gj = as
	gk = 399
	gl = Iv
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
	H8 = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < H8 {
		goto m9
	}
	*(*int32)(unsafe.Add(a, uint32(hW))) = H8 + 1
m9:
	H9 = *(*int32)(unsafe.Add(a, uint32(rr)))
	if 1073741823 < H9 {
		goto na
	}
	*(*int32)(unsafe.Add(a, uint32(rr))) = H9 + 1
na:
	rs = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = rr
	rt = 2
	ru = b + 192
	Ia = *(*int32)(unsafe.Add(a, uint32(rs)))
	if 1073741823 < Ia {
		hX = hW
		lo = rt
		lp = ru
		goto bw
	}
	Ib = Ia + -1
	*(*int32)(unsafe.Add(a, uint32(rs))) = Ib
	if Ib != 0 {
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
	Ie = 0
	If = m.Env.PyObject_IsTrue(m, eA)
	a = m.M
	if If < Ie {
		iR = rq
		iS = ak
		iT = Ie
		goto p
	}
	ahK = *(*int32)(unsafe.Add(a, uint32(b)+272))
	lq = ahK
	Ig = base.B2i32(If == 0)
	goto m3
m4:
	J8 = 418
	ajs = m.G1
	ajt = *(*int32)(unsafe.Add(a, uint32(ajs)+uint32(_consts[63])))
	fX = Fn5402(m, ajt)
	a = m.M
	if fX == 0 {
		eW = J8
		eX = aj
		eY = hY
		eZ = at
		goto g
	}
	J9 = Fn5528(m, l0, c, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = J9
	if J9 != 0 {
		goto nb
	}
	se = 0
	Uh = se
	Ui = J8
	Uj = se
	Uk = se
	Ul = fX
	Um = aj
	Un = hY
	Uo = at
	goto dX
m5:
	rx = *(*int32)(unsafe.Add(a, uint32(dC)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = rx
	hZ = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	Ik = *(*int32)(unsafe.Add(a, uint32(rx)))
	if 1073741823 < Ik {
		goto nc
	}
	*(*int32)(unsafe.Add(a, uint32(rx))) = Ik + 1
nc:
	Il = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < Il {
		goto nd
	}
	*(*int32)(unsafe.Add(a, uint32(hZ))) = Il + 1
nd:
	ry = 2
	rz = b + 192
	Im = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < Im {
		eB = hZ
		ls = ry
		lt = rz
		goto bx
	}
	In = Im + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = In
	if In != 0 {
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
	Iq = 0
	Ir = m.Env.PyObject_IsTrue(m, eC)
	a = m.M
	if Ir < Iq {
		iR = rw
		iS = ak
		iT = Iq
		goto p
	}
	ahX = *(*int32)(unsafe.Add(a, uint32(b)+272))
	lu = ahX
	Is = base.B2i32(Ir == 0)
	goto m7
m8:
	if Iw != 1 {
		aI = c
		aG = h
		aH = k
		goto b
	}
	rA = 0
	Ix = m.Env.PyDict_Contains(m, al, c)
	a = m.M
	if !(rA <= Ix) {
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
	if Ix != 0 {
		aI = c
		aG = h
		aH = k
		goto b
	}
	ahY = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(ahY)+uint32(_consts[64])))
	ahZ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	Iz = *(*int32)(unsafe.Add(a, uint32(ahZ)+72))
	if Iz == 0 {
		goto ne
	}
	ah0 = m.T0[Iz].(func(*base.Module, int32, int32) int32)(m, l4, Iy)
	a = m.M
	lv = ah0
nf:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = lv
	IA = 401
	if lv == 0 {
		uG = as
		uH = IA
		uI = rA
		uJ = aj
		uK = az
		uL = aA
		uM = at
		goto bj
	}
	rB = 0
	IB = m.Env.PySequence_Contains(m, lv, c)
	a = m.M
	if IB < rB {
		bf = IA
		bg = rB
		bh = ak
		goto c
	}
	rC = *(*int32)(unsafe.Add(a, uint32(b)+272))
	IC = *(*int32)(unsafe.Add(a, uint32(rC)))
	if 1073741823 < IC {
		goto fa
	}
	ID = IC + -1
	*(*int32)(unsafe.Add(a, uint32(rC))) = ID
	if ID != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, rC)
	a = m.M
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	if IB != 0 {
		aI = c
		aG = h
		aH = k
		goto b
	}
	ah2 = m.G1
	IE = *(*int32)(unsafe.Add(a, uint32(ah2)+uint32(_consts[65])))
	ah3 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	IF = *(*int32)(unsafe.Add(a, uint32(ah3)+72))
	if IF == 0 {
		goto ng
	}
	ah4 = m.T0[IF].(func(*base.Module, int32, int32) int32)(m, l4, IE)
	a = m.M
	lw = ah4
nh:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = lw
	IG = 402
	if lw == 0 {
		bf = IG
		bg = rB
		bh = ak
		goto c
	}
	rD = 0
	IH = m.Env.PySequence_Contains(m, lw, c)
	a = m.M
	if IH < rD {
		bf = IG
		bg = rD
		bh = ak
		goto c
	}
	rE = *(*int32)(unsafe.Add(a, uint32(b)+272))
	II = *(*int32)(unsafe.Add(a, uint32(rE)))
	if 1073741823 < II {
		goto fb
	}
	IJ = II + -1
	*(*int32)(unsafe.Add(a, uint32(rE))) = IJ
	if IJ != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, rE)
	a = m.M
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	if IH != 0 {
		aI = c
		aG = h
		aH = k
		goto b
	}
	ah6 = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(ah6)+uint32(_consts[66])))
	ah7 = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	IL = *(*int32)(unsafe.Add(a, uint32(ah7)+72))
	if IL == 0 {
		goto ni
	}
	ah8 = m.T0[IL].(func(*base.Module, int32, int32) int32)(m, l4, IK)
	a = m.M
	lx = ah8
nj:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = lx
	IM = 403
	if lx == 0 {
		bf = IM
		bg = rD
		bh = ak
		goto c
	}
	rF = 0
	IN = m.Env.PySequence_Contains(m, lx, k)
	a = m.M
	if IN < rF {
		bf = IM
		bg = rF
		bh = ak
		goto c
	}
	rG = *(*int32)(unsafe.Add(a, uint32(b)+272))
	IO = *(*int32)(unsafe.Add(a, uint32(rG)))
	if 1073741823 < IO {
		goto fc
	}
	IP = IO + -1
	*(*int32)(unsafe.Add(a, uint32(rG))) = IP
	if IP != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, rG)
	a = m.M
fc:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	if IN != 0 {
		aI = c
		aG = h
		aH = k
		goto b
	}
	aia = m.G1
	aib = *(*int32)(unsafe.Add(a, uint32(aia)+uint32(_consts[67])))
	aic = m.G5
	rH = Fn5528(m, k, aib, aic)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = rH
	IQ = 404
	if rH == 0 {
		bf = IQ
		bg = rF
		bh = ak
		goto c
	}
	ly = 0
	aid = m.G1
	aie = *(*int32)(unsafe.Add(a, uint32(aid)+uint32(_consts[68])))
	IR = Fn5558(m, rH, aie)
	a = m.M
	if IR < ly {
		bf = IQ
		bg = ly
		bh = ak
		goto c
	}
	rI = *(*int32)(unsafe.Add(a, uint32(b)+272))
	IS = *(*int32)(unsafe.Add(a, uint32(rI)))
	if 1073741823 < IS {
		goto fd
	}
	IT = IS + -1
	*(*int32)(unsafe.Add(a, uint32(rI))) = IT
	if IT != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, rI)
	a = m.M
fd:
	IU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = IU
	if IR == IU {
		aI = c
		aG = h
		aH = k
		goto b
	}
	aif = m.G5
	IV = *(*int32)(unsafe.Add(a, uint32(aif)))
	if 1073741823 < IV {
		goto nk
	}
	aig = m.G5
	*(*int32)(unsafe.Add(a, uint32(aig))) = IV + 1
nk:
	Fn5387(m, ak)
	a = m.M
	aih = m.G1
	aii = *(*int32)(unsafe.Add(a, uint32(aih)+uint32(_consts[69])))
	h0 = Fn5402(m, aii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = h0
	aij = m.G5
	fR = 409
	if h0 == 0 {
		bf = fR
		bg = ly
		bh = aij
		goto c
	}
	aik = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(aik)+uint32(_consts[70])))
	ail = *(*int32)(unsafe.Add(a, uint32(h0)+4))
	IX = *(*int32)(unsafe.Add(a, uint32(ail)+72))
	if IX == 0 {
		goto nl
	}
	aim = m.T0[IX].(func(*base.Module, int32, int32) int32)(m, h0, IW)
	a = m.M
	bT = aim
nm:
	aio = m.G5
	if bT == 0 {
		bf = fR
		bg = ly
		bh = aio
		goto c
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	IY = *(*int32)(unsafe.Add(a, uint32(rJ)))
	if 1073741823 < IY {
		goto fe
	}
	IZ = IY + -1
	*(*int32)(unsafe.Add(a, uint32(rJ))) = IZ
	if IZ != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, rJ)
	a = m.M
fe:
	I0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = I0
	aip = m.G1
	aiq = *(*int32)(unsafe.Add(a, uint32(aip)+uint32(_consts[71])))
	air = m.G5
	dD = Fn5402(m, aiq)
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
	uV = I0
	uW = air
	goto bi
ne:
	ah1 = m.Env.PyObject_GetAttr(m, l4, Iy)
	a = m.M
	lv = ah1
	goto nf
ng:
	ah5 = m.Env.PyObject_GetAttr(m, l4, IE)
	a = m.M
	lw = ah5
	goto nh
ni:
	ah9 = m.Env.PyObject_GetAttr(m, l4, IK)
	a = m.M
	lx = ah9
	goto nj
nl:
	ain = m.Env.PyObject_GetAttr(m, h0, IW)
	a = m.M
	bT = ain
	goto nm
nn:
	ais = *(*int32)(unsafe.Add(a, uint32(dD)+4))
	ait = m.G12
	if ais == ait {
		goto no
	}
	h2 = dD
	rM = 0
	I5 = -2147483647
	I6 = a8
np:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rM
	aiu = Fn5407(m, h2, I6, I5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aiu
	Fn5387(m, rM)
	a = m.M
	I7 = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < I7 {
		goto ff
	}
	I8 = I7 + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = I8
	if I8 != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
ff:
	aiv = *(*int32)(unsafe.Add(a, uint32(b)+284))
	aiw = m.G5
	if aiv != 0 {
		goto nq
	}
	uA = fR
	uB = bT
	uC = aj
	uD = 0
	uE = at
	uF = aiw
	goto bk
no:
	rK = *(*int32)(unsafe.Add(a, uint32(dD)+8))
	rL = *(*int32)(unsafe.Add(a, uint32(dD)+12))
	I1 = *(*int32)(unsafe.Add(a, uint32(rL)))
	if 1073741823 < I1 {
		goto nr
	}
	*(*int32)(unsafe.Add(a, uint32(rL))) = I1 + 1
nr:
	I2 = *(*int32)(unsafe.Add(a, uint32(rK)))
	if 1073741823 < I2 {
		goto ns
	}
	*(*int32)(unsafe.Add(a, uint32(rK))) = I2 + 1
ns:
	I3 = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < I3 {
		goto fg
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = I4
	if I4 != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
fg:
	h2 = rK
	rM = rL
	I5 = 2
	I6 = b + 192
	goto np
nq:
	aix = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	aiy = m.G12
	if aix == aiy {
		goto nt
	}
	rP = 0
	h3 = bT
	Jd = -2147483647
	Je = a8
nu:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = rP
	aiz = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = aiz
	aiA = Fn5407(m, h3, Je, Jd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aiA
	Fn5387(m, rP)
	a = m.M
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Jf = *(*int32)(unsafe.Add(a, uint32(rQ)))
	if 1073741823 < Jf {
		goto fh
	}
	Jg = Jf + -1
	*(*int32)(unsafe.Add(a, uint32(rQ))) = Jg
	if Jg != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, rQ)
	a = m.M
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	Jh = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < Jh {
		goto fi
	}
	Ji = Jh + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = Ji
	if Ji != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
fi:
	eD = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aiB = m.G5
	rR = 0
	if eD == rR {
		bf = fR
		bg = rR
		bh = aiB
		goto c
	}
	aiC = m.G18
	if eD == aiC {
		goto fj
	}
	aiD = m.G17
	if eD == aiD {
		goto fj
	}
	aiE = m.G5
	if eD != aiE {
		goto nv
	}
fj:
	aiF = m.G18
	lz = eD
	Jl = base.B2i32(eD != aiF)
nw:
	Jm = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < Jm {
		goto fk
	}
	Jn = Jm + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = Jn
	if Jn != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
fk:
	Jo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Jo
	if Jl == Jo {
		goto nx
	}
	eE = a0
	eF = aZ
ny:
	r2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = r2
	ai6 = m.G1
	ai7 = *(*int32)(unsafe.Add(a, uint32(ai6)+uint32(_consts[27])))
	JK = Fn5402(m, ai7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = JK
	ai8 = m.G5
	r3 = 413
	if JK == r2 {
		TZ = r3
		T1 = r2
		T2 = ai8
		T3 = eE
		T4 = eF
		goto dZ
	}
	JL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < JL {
		goto nz
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = JL + 1
nz:
	ai9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aja = m.G12
	if ai9 == aja {
		goto nA
	}
	lE = -2147483648
	eG = f
	ia = 0
	lF = a8
by:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ia
	ib = Fn5407(m, eG, lF, lE)
	a = m.M
	Fn5387(m, ia)
	a = m.M
	JQ = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < JQ {
		goto fl
	}
	JR = JQ + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = JR
	if JR != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
fl:
	ajb = m.G5
	if ib != 0 {
		goto nB
	}
	TU = r3
	TV = 0
	TW = ajb
	TX = eE
	TY = eF
	goto d0
nt:
	rN = *(*int32)(unsafe.Add(a, uint32(bT)+8))
	rO = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	I9 = *(*int32)(unsafe.Add(a, uint32(rO)))
	if 1073741823 < I9 {
		goto nC
	}
	*(*int32)(unsafe.Add(a, uint32(rO))) = I9 + 1
nC:
	Ja = *(*int32)(unsafe.Add(a, uint32(rN)))
	if 1073741823 < Ja {
		goto nD
	}
	*(*int32)(unsafe.Add(a, uint32(rN))) = Ja + 1
nD:
	Jb = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Jb {
		goto fm
	}
	Jc = Jb + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = Jc
	if Jc != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
fm:
	rP = rO
	h3 = rN
	Jd = 2
	Je = b + 192
	goto nu
nv:
	Jj = 0
	Jk = m.Env.PyObject_IsTrue(m, eD)
	a = m.M
	aiG = m.G5
	if Jk < Jj {
		iR = fR
		iS = aiG
		iT = Jj
		goto p
	}
	aiH = *(*int32)(unsafe.Add(a, uint32(b)+272))
	lz = aiH
	Jl = base.B2i32(Jk == 0)
	goto nw
I:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = bV
	J3 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < J3 {
		J4 = bV
		goto nE
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = J3 + 1
	ajn = *(*int32)(unsafe.Add(a, uint32(b)+284))
	J4 = ajn
nE:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = J4
	sd = 0
	ajo = m.G1
	ajp = *(*int32)(unsafe.Add(a, uint32(ajo)+uint32(_consts[72])))
	lJ = m.Env.PyObject_VectorcallMethod(m, ajp, b+192, int32(-2147483645), sd)
	a = m.M
	ajq = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn5387(m, ajq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = sd
	if lJ != 0 {
		goto nF
	}
	TU = 414
	TV = sd
	TW = bV
	TX = fV
	TY = fW
	goto d0
nx:
	aiI = m.G1
	aiJ = *(*int32)(unsafe.Add(a, uint32(aiI)+uint32(_consts[73])))
	h4 = Fn5402(m, aiJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = h4
	aiK = m.G5
	fS = 410
	if h4 == 0 {
		bf = fS
		bg = rR
		bh = aiK
		goto c
	}
	aiL = *(*int32)(unsafe.Add(a, uint32(h4)+4))
	aiM = m.G12
	if aiL == aiM {
		goto nG
	}
	h6 = 0
	lA = -2147483647
	lB = a8
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = h6
	aiN = *(*int32)(unsafe.Add(a, uint32(b)+284))
	aiO = Fn5407(m, aiN, lB, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = aiO
	Fn5387(m, h6)
	a = m.M
	rW = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Jt = *(*int32)(unsafe.Add(a, uint32(rW)))
	if 1073741823 < Jt {
		goto fn
	}
	Ju = Jt + -1
	*(*int32)(unsafe.Add(a, uint32(rW))) = Ju
	if Ju != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, rW)
	a = m.M
fn:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = fT
	Jv = *(*int32)(unsafe.Add(a, uint32(b)+272))
	aiP = m.G5
	if Jv == fT {
		bf = fS
		bg = fT
		bh = aiP
		goto c
	}
	aiQ = m.G5
	bU = m.Env.PyObject_GetIter(m, Jv)
	a = m.M
	if bU == 0 {
		bf = fS
		bg = fT
		bh = aiQ
		goto c
	}
	rX = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Jw = *(*int32)(unsafe.Add(a, uint32(rX)))
	if 1073741823 < Jw {
		goto fo
	}
	Jx = Jw + -1
	*(*int32)(unsafe.Add(a, uint32(rX))) = Jx
	if Jx != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, rX)
	a = m.M
fo:
	Jy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Jy
	aiR = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	aiS = *(*int32)(unsafe.Add(a, uint32(aiR)+112))
	Jz = m.T0[aiS].(func(*base.Module, int32) int32)(m, bU)
	a = m.M
	if Jz == Jy {
		goto nH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Jz
	aiT = m.G5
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
	uW = aiT
	goto bi
nG:
	rS = *(*int32)(unsafe.Add(a, uint32(h4)+8))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+12))
	Jp = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < Jp {
		goto nJ
	}
	*(*int32)(unsafe.Add(a, uint32(h5))) = Jp + 1
nJ:
	Jq = *(*int32)(unsafe.Add(a, uint32(rS)))
	if 1073741823 < Jq {
		goto nK
	}
	*(*int32)(unsafe.Add(a, uint32(rS))) = Jq + 1
nK:
	rT = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = rS
	rU = 2
	rV = b + 192
	Jr = *(*int32)(unsafe.Add(a, uint32(rT)))
	if 1073741823 < Jr {
		h6 = h5
		lA = rU
		lB = rV
		goto bz
	}
	Js = Jr + -1
	*(*int32)(unsafe.Add(a, uint32(rT))) = Js
	if Js != 0 {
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
	JD = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < JD {
		goto fp
	}
	JE = JD + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = JE
	if JE != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
fp:
	lC = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn5387(m, a0)
	a = m.M
	lD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = lD
	Fn5387(m, aZ)
	a = m.M
	rZ = Fn5559(m, i, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = rZ
	ai0 = m.G5
	JF = 411
	if rZ == lD {
		TZ = JF
		T1 = lD
		T2 = ai0
		T3 = lC
		T4 = fU
		goto dZ
	}
	ai1 = m.G5
	r0 = Fn5560(m, rZ)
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
	B = JF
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
	T = ai1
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
	JA = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < JA {
		goto fq
	}
	JB = JA + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = JB
	if JB != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
fq:
	aiU = m.G5
	aiV = Fn5534(m)
	a = m.M
	if aiV != 0 {
		bf = fS
		bg = fT
		bh = aiU
		goto c
	}
	rY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = rY
	JC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = JC + 27635
	aiW = m.G9
	aiX = *(*int32)(unsafe.Add(a, uint32(aiW)))
	aiY = m.Env.PyErr_Format(m, aiX, JC+53039, b+16)
	a = m.M
	aiZ = m.G5
	gj = as
	gk = fS
	gl = rY
	gm = rY
	gn = aj
	gp = az
	gq = aA
	gr = at
	gs = aiZ
	goto l
nL:
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	JG = *(*int32)(unsafe.Add(a, uint32(r1)))
	if 1073741823 < JG {
		goto fr
	}
	JH = JG + -1
	*(*int32)(unsafe.Add(a, uint32(r1))) = JH
	if JH != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, r1)
	a = m.M
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	ai2 = m.G5
	JI = *(*int32)(unsafe.Add(a, uint32(ai2)))
	if 1073741823 < JI {
		goto fs
	}
	ai3 = m.G5
	JJ = JI + -1
	*(*int32)(unsafe.Add(a, uint32(ai3))) = JJ
	if JJ != 0 {
		goto fs
	}
	ai4 = m.G5
	m.Env.X_Py_Dealloc(m, ai4)
	a = m.M
fs:
	ai5 = m.G5
	if r0 != ai5 {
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
	JM = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < JM {
		goto nM
	}
	*(*int32)(unsafe.Add(a, uint32(h9))) = JM + 1
nM:
	JN = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < JN {
		goto nN
	}
	*(*int32)(unsafe.Add(a, uint32(h8))) = JN + 1
nN:
	r4 = 1
	r5 = b + 192
	JO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < JO {
		lE = r4
		eG = h8
		ia = h9
		lF = r5
		goto by
	}
	JP = JO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = JP
	if JP != 0 {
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
	ajc = *(*int32)(unsafe.Add(a, uint32(r6)+4))
	ajd = m.G12
	if ajc != ajd {
		lG = -2147483646
		lH = a8
		goto bA
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(r6)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = r7
	r8 = *(*int32)(unsafe.Add(a, uint32(r6)+8))
	JS = *(*int32)(unsafe.Add(a, uint32(r7)))
	if 1073741823 < JS {
		goto nO
	}
	*(*int32)(unsafe.Add(a, uint32(r7))) = JS + 1
nO:
	JT = *(*int32)(unsafe.Add(a, uint32(r8)))
	if 1073741823 < JT {
		goto nP
	}
	*(*int32)(unsafe.Add(a, uint32(r8))) = JT + 1
nP:
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = r8
	sa = 3
	sb = b + 192
	JU = *(*int32)(unsafe.Add(a, uint32(r9)))
	if 1073741823 < JU {
		lG = sa
		lH = sb
		goto bA
	}
	JV = JU + -1
	*(*int32)(unsafe.Add(a, uint32(r9))) = JV
	if JV != 0 {
		lG = sa
		lH = sb
		goto bA
	}
	m.Env.X_Py_Dealloc(m, r9)
	a = m.M
	lG = sa
	lH = sb
bA:
	aje = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aje
	ajf = m.G1
	ajg = *(*int32)(unsafe.Add(a, uint32(ajf)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ajg
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ib
	ajh = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lI = Fn5407(m, ajh, lH, lG)
	a = m.M
	aji = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn5387(m, aji)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	JW = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < JW {
		goto ft
	}
	JX = JW + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = JX
	if JX != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
ft:
	sc = *(*int32)(unsafe.Add(a, uint32(b)+284))
	JY = *(*int32)(unsafe.Add(a, uint32(sc)))
	if 1073741823 < JY {
		goto fu
	}
	JZ = JY + -1
	*(*int32)(unsafe.Add(a, uint32(sc))) = JZ
	if JZ != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, sc)
	a = m.M
fu:
	J0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = J0
	ajj = m.G5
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
		T = ajj
		U = h
		V = k
		W = c
		X = ay
		Y = aL
		Z = aK
		aa = aw
		ab = J0
		ac = aF
		ad = al
		ae = x
		af = j
		ag = g
		ah = e
		ai = f
		goto a
	}
	ajk = m.G5
	J1 = *(*int32)(unsafe.Add(a, uint32(ajk)))
	if 1073741823 < J1 {
		bV = lI
		fV = eE
		fW = eF
		goto I
	}
	ajl = m.G5
	J2 = J1 + -1
	*(*int32)(unsafe.Add(a, uint32(ajl))) = J2
	if J2 != 0 {
		bV = lI
		fV = eE
		fW = eF
		goto I
	}
	ajm = m.G5
	m.Env.X_Py_Dealloc(m, ajm)
	a = m.M
	bV = lI
	fV = eE
	fW = eF
	goto I
nF:
	J5 = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < J5 {
		goto fv
	}
	J6 = J5 + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = J6
	if J6 != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
fv:
	J7 = 0
	ajr = m.Env.PyDict_SetItem(m, al, c, bV)
	a = m.M
	if J7 <= ajr {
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
	ab = J7
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
nb:
	Ka = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < Ka {
		goto fw
	}
	Kb = Ka + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = Kb
	if Kb != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
fw:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn5387(m, at)
	a = m.M
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = eH
	aju = m.G1
	ajv = *(*int32)(unsafe.Add(a, uint32(aju)+uint32(_consts[63])))
	fY = Fn5402(m, ajv)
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
	Kc = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < Kc {
		goto fx
	}
	Kd = Kc + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = Kd
	if Kd != 0 {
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
	ajH = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(ajH)+uint32(_consts[74])))
	ajI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Kv = *(*int32)(unsafe.Add(a, uint32(ajI)+72))
	if Kv == 0 {
		goto nR
	}
	ajJ = m.T0[Kv].(func(*base.Module, int32, int32) int32)(m, l0, Ku)
	a = m.M
	cL = ajJ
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
	ajL = m.G18
	if cL == ajL {
		goto fz
	}
	ajM = m.G17
	if cL == ajM {
		goto fz
	}
	ajN = m.G5
	if cL != ajN {
		goto nT
	}
fz:
	ajO = m.G18
	lM = cL
	Ky = base.B2i32(cL != ajO)
nU:
	Kz = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < Kz {
		goto fA
	}
	KA = Kz + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = KA
	if KA != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
fA:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if Ky != 0 {
		goto fB
	}
	sm = 0
	ajQ = m.G1
	ajR = *(*int32)(unsafe.Add(a, uint32(ajQ)+uint32(_consts[75])))
	KB = Fn5558(m, c, ajR)
	a = m.M
	if KB < sm {
		TI = sl
		goto d2
	}
	if KB == 0 {
		goto fB
	}
	sn = 432
	ajS = m.G1
	ajT = *(*int32)(unsafe.Add(a, uint32(ajS)+uint32(_consts[18])))
	ce = Fn5402(m, ajT)
	a = m.M
	if ce == 0 {
		TI = sn
		goto d2
	}
	ajU = m.G1
	ih = m.Env.PyObject_Repr(m, c)
	a = m.M
	if ih != 0 {
		goto nV
	}
	KC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = KC
	uA = 433
	uB = ce
	uC = aM
	uD = KC
	uE = w
	uF = ak
	goto bk
nQ:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cc
	Ke = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Ke
	ajw = m.G1
	ajx = *(*int32)(unsafe.Add(a, uint32(ajw)+uint32(_consts[76])))
	sf = Fn5407(m, ajx, Da, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = sf
	Kf = 421
	if sf == 0 {
		fZ = 0
		TJ = fZ
		TK = Kf
		TL = fZ
		TM = fZ
		TN = fZ
		TO = fZ
		TP = fZ
		TQ = aj
		TR = Ke
		goto d1
	}
	lK = 0
	Kg = m.Env.PySequence_Contains(m, aK, sf)
	a = m.M
	if !(lK <= Kg) {
		dE = 0
		up = dE
		uq = Kf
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
	Kh = *(*int32)(unsafe.Add(a, uint32(sg)))
	if 1073741823 < Kh {
		goto fC
	}
	Ki = Kh + -1
	*(*int32)(unsafe.Add(a, uint32(sg))) = Ki
	if Ki != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, sg)
	a = m.M
fC:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if Kg != 1 {
		goto nW
	}
	sj = aj
nX:
	ajF = m.G1
	ajG = *(*int32)(unsafe.Add(a, uint32(ajF)+uint32(_consts[63])))
	sk = Fn5402(m, ajG)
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
	ajy = m.G1
	ajz = *(*int32)(unsafe.Add(a, uint32(ajy)+uint32(_consts[77])))
	ajA = m.G5
	id = Fn5528(m, cc, ajz, ajA)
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
	Kj = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < Kj {
		f0 = id
		goto nZ
	}
	*(*int32)(unsafe.Add(a, uint32(id))) = Kj + 1
	ajB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	f0 = ajB
nZ:
	Fn5387(m, aj)
	a = m.M
	lL = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Kk = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < Kk {
		goto fE
	}
	Kl = Kk + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = Kl
	if Kl != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
fE:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	ajC = m.G5
	if lL == ajC {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f0
	Km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Km
	ajD = m.G1
	ajE = *(*int32)(unsafe.Add(a, uint32(ajD)+uint32(_consts[76])))
	sh = Fn5407(m, ajE, Da, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = sh
	Kn = 425
	if sh == 0 {
		f1 = 0
		TJ = f1
		TK = Kn
		TL = f1
		TM = f1
		TN = f1
		TO = f1
		TP = f1
		TQ = f0
		TR = Km
		goto d1
	}
	Ko = 0
	Kp = m.Env.PySequence_Contains(m, aL, sh)
	a = m.M
	if !(Ko <= Kp) {
		cd = 0
		v = b
		y = aE
		z = as
		A = i
		l = cd
		B = Kn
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
		ab = Ko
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
	Kq = *(*int32)(unsafe.Add(a, uint32(si)))
	if 1073741823 < Kq {
		goto fF
	}
	Kr = Kq + -1
	*(*int32)(unsafe.Add(a, uint32(si))) = Kr
	if Kr != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, si)
	a = m.M
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if Kp != 1 {
		goto fD
	}
	sj = f0
	goto nX
nY:
	Ks = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Ks {
		goto fG
	}
	Kt = Ks + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Kt
	if Kt != 0 {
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
	ajK = m.Env.PyObject_GetAttr(m, l0, Ku)
	a = m.M
	cL = ajK
	goto nS
nT:
	Kw = 0
	Kx = m.Env.PyObject_IsTrue(m, cL)
	a = m.M
	if Kx < Kw {
		eW = sl
		eX = aM
		eY = Kw
		eZ = w
		goto g
	}
	ajP = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lM = ajP
	Ky = base.B2i32(Kx == 0)
	goto nU
fB:
	KD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ajY = m.G14
	if KD == ajY {
		goto n0
	}
	ajZ = m.G13
	if KD != ajZ {
		goto n1
	}
n0:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = e
	KE = 0
	KF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < KF {
		sq = KE
		lN = KE
		goto fH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = KF + 1
	KG = 0
	sq = KG
	lN = KG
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
	aj1 = *(*int32)(unsafe.Add(a, uint32(ii)+4))
	aj2 = m.G14
	KJ = *(*int32)(unsafe.Add(a, uint32(ii)+8))
	if aj1 != aj2 {
		goto n3
	}
	if KJ <= bt {
		goto J
	}
	aj3 = *(*int32)(unsafe.Add(a, uint32(ii)+12))
	sr = *(*int32)(unsafe.Add(a, uint32(aj3+bt<<2)))
	KK = *(*int32)(unsafe.Add(a, uint32(sr)))
	if KK < 1073741824 {
		st = sr
		KM = KK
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
	Q6 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Q6 {
		goto bB
	}
	Q7 = Q6 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = Q7
	if Q7 != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bB:
	cn = 0
	anu = m.Env.PyObject_HasAttrWithError(m, a4, c)
	a = m.M
	switch anu + 1 {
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
	Q8 = m.Env.PySequence_Contains(m, x, c)
	a = m.M
	if iu <= Q8 {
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
	ajV = *(*int32)(unsafe.Add(a, uint32(ajU)+uint32(_consts[31])))
	ajW = *(*int32)(unsafe.Add(a, uint32(ih)+4))
	ajX = m.G27
	if ajW == ajX {
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = ih
		nr = ih
		goto d4
	}
	so = Fn5527(m, ih, ajV)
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
	KH = 437
	if sp == 0 {
		nw = KH
		nx = eH
		ny = aM
		nz = w
		goto B
	}
	aj0 = *(*int32)(unsafe.Add(a, uint32(sp)+4))
	KI = *(*int32)(unsafe.Add(a, uint32(aj0)+112))
	if KI == 0 {
		nw = KH
		nx = eH
		ny = aM
		nz = w
		goto B
	}
	sq = -1
	lN = KI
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
	Q5 = 0
	mT = Q3
	mU = KX
	mV = d
	mW = Q4
	mX = Q5
	mY = lO
	mZ = Q5
	m0 = u
	goto K
fL:
	mS = 0
	dM = QV
	dN = QW
	dO = QX
	dP = QY
	dQ = QZ
	dR = Q0
	dS = Q1
	dT = mS
	dU = mS
	dV = mS
	dW = mS
	dX = au
	dY = Q2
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
	mD = QI
	mE = QJ
	mF = QK
	mG = QL
	mH = QM
	mI = QN
	mJ = QO
	mK = QP
	mL = QQ
	mM = QR
	mN = QS
	mO = 0
	mP = au
	mQ = QT
	mR = QU
	goto L
fN:
	QI = Qw
	QJ = Qx
	QK = Qy
	QL = Qz
	QM = QA
	QN = QB
	QO = QC
	QP = QD
	QQ = QE
	QR = QF
	QS = 0
	QT = QG
	QU = QH
	goto fM
M:
	Qw = ms
	Qx = mt
	Qy = mu
	Qz = mv
	QA = mw
	QB = mx
	QC = my
	QD = mz
	QE = mA
	QF = 0
	QG = mB
	QH = mC
	goto fN
fO:
	tD = 0
	ms = Qp
	mt = Qq
	mu = Qr
	mv = Qs
	mw = Qt
	mx = Qu
	my = tD
	mz = tD
	mA = tD
	mB = Qv
	mC = am
	goto M
N:
	tC = 0
	Qp = mo
	Qq = tC
	Qr = mp
	Qs = mq
	Qt = tC
	Qu = tC
	Qv = mr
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
	mE = Qf
	mF = Qg
	mG = Qh
	mH = Qi
	mI = Qj
	mJ = Qk
	mK = Ql
	mL = Qm
	mM = Qn
	mN = Qo
	mO = 0
	mP = bu
	mQ = bo
	mR = bp
	goto L
fR:
	Qe = 0
	Qf = P6
	Qg = P7
	Qh = P8
	Qi = P9
	Qj = Qa
	Qk = Qb
	Ql = Qc
	Qm = Qd
	Qn = Qe
	Qo = Qe
	goto fQ
fS:
	v = b
	y = aE
	z = a1
	A = i
	l = PR
	B = PS
	n = aS
	C = t
	o = PT
	D = d
	p = PU
	q = PV
	r = PW
	s = PX
	E = aM
	F = PY
	G = PZ
	H = P0
	I = P1
	J = P2
	K = P3
	L = P4
	N = PQ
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
	ab = P5
	ac = aF
	ad = al
	ae = x
	af = j
	ag = g
	ah = e
	ai = f
	goto a
n:
	amF = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(amF)+uint32(_consts[28])))
	amG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	OD = *(*int32)(unsafe.Add(a, uint32(amG)+72))
	if OD == 0 {
		goto n6
	}
	amH = m.T0[OD].(func(*base.Module, int32, int32) int32)(m, l0, OC)
	a = m.M
	f8 = amH
n7:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = f8
	if f8 == 0 {
		goto fP
	}
	OE = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	amJ = m.G16
	amK = m.G1
	OF = *(*int32)(unsafe.Add(a, uint32(amK)+uint32(_consts[78])))
	if OE == amJ {
		goto n8
	}
	amL = m.G35
	if OE != amL {
		goto n9
	}
n8:
	amM = Fn5557(m, f8, OF)
	a = m.M
	bu = amM
oa:
	if bu == 0 {
		goto fP
	}
	tg = *(*int32)(unsafe.Add(a, uint32(b)+284))
	OG = *(*int32)(unsafe.Add(a, uint32(tg)))
	if 1073741823 < OG {
		goto fT
	}
	OH = OG + -1
	*(*int32)(unsafe.Add(a, uint32(tg))) = OH
	if OH != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, tg)
	a = m.M
fT:
	OI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = OI
	Fn5387(m, au)
	a = m.M
	amO = m.G1
	OJ = *(*int32)(unsafe.Add(a, uint32(amO)+uint32(_consts[79])))
	amP = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	OK = *(*int32)(unsafe.Add(a, uint32(amP)+72))
	if OK == OI {
		goto ob
	}
	amQ = m.T0[OK].(func(*base.Module, int32, int32) int32)(m, bu, OJ)
	a = m.M
	eR = amQ
oc:
	OL = 534
	if eR != 0 {
		goto od
	}
	f9 = 0
	P6 = f9
	P7 = OL
	P8 = f9
	P9 = cf
	Qa = f9
	Qb = f9
	Qc = f9
	Qd = f9
	goto fR
fU:
	if Ox != 0 {
		a7 = bB
		bo = u
		bp = am
		goto n
	}
	amz = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(amz)+uint32(_consts[80])))
	amA = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	Oz = *(*int32)(unsafe.Add(a, uint32(amA)+76))
	if Oz == 0 {
		goto oe
	}
	amB = m.G17
	amC = m.T0[Oz].(func(*base.Module, int32, int32, int32) int32)(m, bB, Oy, amB)
	a = m.M
	OA = amC
of:
	OB = 0
	if OB <= OA {
		a7 = bB
		bo = u
		bp = am
		goto n
	}
	mo = bB
	mp = 475
	mq = OB
	mr = u
	goto N
fV:
	Ow = 0
	mT = Oq
	mU = Or
	mV = Ow
	mW = Os
	mX = Ot
	mY = Ou
	mZ = Ow
	m0 = Ov
	goto K
fW:
	Oq = Om
	Or = On
	Os = cf
	Ot = Oo
	Ou = 0
	Ov = Op
	goto fV
fX:
	ms = aQ
	mt = Of
	mu = Og
	mv = 0
	mw = Oh
	mx = Oi
	my = Oj
	mz = Ok
	mA = Ol
	mB = be
	mC = am
	goto M
fY:
	Oe = 0
	Of = N9
	Og = Oa
	Oh = Ob
	Oi = Oc
	Oj = Oe
	Ok = Oe
	Ol = Od
	goto fX
fZ:
	tf = 0
	N9 = tf
	Oa = N8
	Ob = tf
	Oc = tf
	Od = sM
	goto fY
bC:
	N7 = 0
	Qw = aQ
	Qx = s8
	Qy = s9
	Qz = N7
	QA = ta
	QB = tb
	QC = tc
	QD = td
	QE = N7
	QF = te
	QG = be
	QH = am
	goto fN
bD:
	N6 = 0
	s8 = s3
	s9 = s4
	ta = s5
	tb = s6
	tc = N6
	td = N6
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
	N5 = 0
	sZ = N5
	s0 = N3
	s1 = N5
	s2 = N4
	goto bE
f1:
	MY = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	if MX != 0 {
		goto og
	}
	alv = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(alv)+uint32(_consts[80])))
	M0 = *(*int32)(unsafe.Add(a, uint32(MY)+76))
	if M0 == 0 {
		goto oh
	}
	alw = m.G17
	alx = m.T0[M0].(func(*base.Module, int32, int32, int32) int32)(m, aQ, MZ, alw)
	a = m.M
	M1 = alx
oi:
	M2 = 0
	if M2 <= M1 {
		goto bF
	}
	N3 = 510
	N4 = M2
	goto f0
oj:
	Fn5387(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	a7 = LF
	bo = u
	bp = ch
	goto n
ok:
	Fn5387(m, ar)
	a = m.M
	MN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = MN
	alj = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(alj)+uint32(_consts[81])))
	alk = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	MP = *(*int32)(unsafe.Add(a, uint32(alk)+76))
	if MP == MN {
		goto ol
	}
	all = m.T0[MP].(func(*base.Module, int32, int32, int32) int32)(m, aQ, MO, w)
	a = m.M
	MQ = all
om:
	MR = 0
	if MR <= MQ {
		goto on
	}
	mo = aQ
	mp = 507
	mq = MR
	mr = be
	goto N
f2:
	sL = 0
	QV = MI
	QW = MJ
	QX = sL
	QY = MK
	QZ = ML
	Q0 = sL
	Q1 = sL
	Q2 = MM
	goto fL
bG:
	MH = 0
	MI = MH
	MJ = sI
	MK = sJ
	ML = MH
	MM = sK
	goto f2
J:
	sv = *(*int32)(unsafe.Add(a, uint32(b)+284))
	KP = *(*int32)(unsafe.Add(a, uint32(sv)))
	if 1073741823 < KP {
		goto f3
	}
	KQ = KP + -1
	*(*int32)(unsafe.Add(a, uint32(sv))) = KQ
	if KQ != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, sv)
	a = m.M
f3:
	cf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cf
	aj7 = m.G1
	aj8 = *(*int32)(unsafe.Add(a, uint32(aj7)+uint32(_consts[63])))
	f2 = Fn5402(m, aj8)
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
	KN = m.T0[lN].(func(*base.Module, int32) int32)(m, ii)
	a = m.M
	if KN != 0 {
		a4 = KN
		d1 = bt
		goto n4
	}
	KO = m.Env.PyErr_Occurred(m)
	a = m.M
	if KO == 0 {
		goto J
	}
	aj4 = m.G25
	aj5 = *(*int32)(unsafe.Add(a, uint32(aj4)))
	aj6 = Fn5432(m, KO, aj5)
	a = m.M
	if aj6 != 0 {
		goto op
	}
	sI = 437
	sJ = eH
	sK = u
	goto bG
fI:
	*(*int32)(unsafe.Add(a, uint32(st))) = KM + 1
	su = st
	goto fJ
n3:
	if KJ <= bt {
		goto J
	}
	ss = *(*int32)(unsafe.Add(a, uint32(ii+bt<<2+16)))
	KL = *(*int32)(unsafe.Add(a, uint32(ss)))
	if 1073741823 < KL {
		su = ss
		goto fJ
	}
	st = ss
	KM = KL
	goto fI
op:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
oo:
	KR = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < KR {
		goto f4
	}
	KS = KR + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = KS
	if KS != 0 {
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
	KT = 466
	KU = m.Env.PySequence_Contains(m, x, c)
	a = m.M
	if lO <= KU {
		goto or
	}
	sw = 0
	Oq = sw
	Or = KT
	Os = sw
	Ot = sw
	Ou = lO
	Ov = u
	goto fV
oq:
	il = 494
	ci = 0
	akB = m.Env.PyObject_IsInstance(m, w, d)
	a = m.M
	switch akB + 1 {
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
	akC = m.G1
	akD = *(*int32)(unsafe.Add(a, uint32(akC)+uint32(_consts[82])))
	cN = Fn5402(m, akD)
	a = m.M
	if cN != 0 {
		goto os
	}
	LR = 0
	Om = LR
	On = il
	Oo = LR
	Op = u
	goto fW
or:
	if KU == 1 {
		goto ot
	}
	ij = 0
	KV = m.Env.PyDict_Contains(m, g, c)
	a = m.M
	if KV < ij {
		gc = KT
		gd = ij
		goto m
	}
	if KV != 0 {
		goto ou
	}
ot:
	KW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < KW {
		goto ov
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = KW + 1
ov:
	KX = 472
	aj9 = m.G1
	aka = *(*int32)(unsafe.Add(a, uint32(aj9)+uint32(_consts[83])))
	dF = Fn5402(m, aka)
	a = m.M
	if dF != 0 {
		goto ow
	}
	KY = 0
	Q3 = KY
	Q4 = KY
	goto fK
ou:
	Li = 480
	cg = Fn5557(m, g, c)
	a = m.M
	if cg == 0 {
		gc = Li
		gd = ij
		goto m
	}
	Lj = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < Lj {
		goto ox
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = Lj + 1
ox:
	Lk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = Lk
	akr = m.G1
	aks = *(*int32)(unsafe.Add(a, uint32(akr)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cg
	Ll = m.Env.PyObject_VectorcallMethod(m, aks, b+192, int32(-2147483647), Lk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Ll
	Lm = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < Lm {
		ch = Ll
		goto oy
	}
	sy = Lm + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = sy
	if sy != 0 {
		Lo = sy
		goto oz
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
	Ln = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < Ln {
		goto f5
	}
	Lo = Ln
oz:
	Lp = Lo + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = Lp
	if Lp != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
f5:
	akt = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ch = akt
oy:
	if ch == 0 {
		gc = Li
		gd = ij
		goto m
	}
	Fn5387(m, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if C9 != 0 {
		Ls = qe
		goto f6
	}
	Lq = 0
	Lr = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if Lq <= Lr {
		Ls = Lr
		goto f6
	}
	ik = 0
	LJ = ik
	LK = 486
	LL = Lq
	LM = ik
	LN = ik
	LO = ik
	LP = ik
oA:
	lR = 0
	dM = LJ
	dN = LK
	dO = LL
	dP = LM
	dQ = LN
	dR = LO
	dS = LP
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
	akb = m.G1
	KZ = *(*int32)(unsafe.Add(a, uint32(akb)+uint32(_consts[85])))
	akc = *(*int32)(unsafe.Add(a, uint32(dF)+4))
	K0 = *(*int32)(unsafe.Add(a, uint32(akc)+72))
	if K0 == 0 {
		goto oB
	}
	akd = m.T0[K0].(func(*base.Module, int32, int32) int32)(m, dF, KZ)
	a = m.M
	eI = akd
oC:
	if eI != 0 {
		goto oD
	}
	Q3 = dF
	Q4 = 0
	goto fK
oB:
	ake = m.Env.PyObject_GetAttr(m, dF, KZ)
	a = m.M
	eI = ake
	goto oC
oD:
	K1 = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < K1 {
		goto f7
	}
	K2 = K1 + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = K2
	if K2 != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
f7:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eI
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	akf = m.G1
	eJ = *(*int32)(unsafe.Add(a, uint32(akf)+uint32(_consts[86])))
	if eJ != 0 {
		goto oE
	}
	K9 = d
	La = eI
oF:
	sx = 0
	QV = sx
	QW = KX
	QX = K9
	QY = sx
	QZ = La
	Q0 = lO
	Q1 = sx
	Q2 = u
	goto fL
oG:
	Fn5387(m, ar)
	a = m.M
	Lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Lb
	akj = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(akj)+uint32(_consts[87])))
	akk = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	Ld = *(*int32)(unsafe.Add(a, uint32(akk)+76))
	if Ld == Lb {
		goto oH
	}
	akl = m.T0[Ld].(func(*base.Module, int32, int32, int32) int32)(m, bB, Lc, k)
	a = m.M
	Le = akl
oI:
	Lf = 0
	if Lf <= Le {
		goto oJ
	}
	mo = bB
	mp = 473
	mq = Lf
	mr = u
	goto N
oE:
	K3 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < K3 {
		goto oK
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = K3 + 1
oK:
	akg = m.G1
	akh = *(*int32)(unsafe.Add(a, uint32(akg)+uint32(_consts[88])))
	aki = m.Env.PyObject_VectorcallMethod(m, akh, b+192, int32(-2147483646), eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = aki
	Fn5387(m, d)
	a = m.M
	K4 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < K4 {
		goto f8
	}
	K5 = K4 + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = K5
	if K5 != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
f8:
	K6 = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < K6 {
		goto f9
	}
	K7 = K6 + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = K7
	if K7 != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
f9:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if bB != 0 {
		goto oG
	}
	K8 = 0
	K9 = K8
	La = K8
	goto oF
oH:
	akm = m.Env.PyObject_SetAttr(m, bB, Lc, k)
	a = m.M
	Le = akm
	goto oI
oJ:
	akn = m.G18
	if h == akn {
		goto ga
	}
	ako = m.G17
	if h == ako {
		goto ga
	}
	akp = m.G5
	if h != akp {
		goto oL
	}
ga:
	akq = m.G18
	Ox = base.B2i32(h == akq)
	goto fU
oL:
	Lg = 0
	Lh = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if Lg <= Lh {
		Ox = Lh
		goto fU
	}
	mo = bB
	mp = 474
	mq = Lg
	mr = u
	goto N
oM:
	LQ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < LQ {
		goto oN
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = LQ + 1
oN:
	Fn5387(m, ar)
	a = m.M
	a7 = ch
	bo = u
	bp = ch
	goto n
f6:
	if Ls == 0 {
		goto oM
	}
	Lt = 487
	aku = m.G1
	akv = *(*int32)(unsafe.Add(a, uint32(aku)+uint32(_consts[89])))
	dG = Fn5402(m, akv)
	a = m.M
	if dG == 0 {
		cM = 0
		dM = cM
		dN = Lt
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
	akw = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	akx = m.G12
	if akw == akx {
		goto oO
	}
	f3 = dG
	lP = 0
	Ly = -2147483647
	Lz = gF
oP:
	aky = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = aky
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = lP
	akz = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(akz)+uint32(_consts[90])))
	if eK != 0 {
		goto oQ
	}
	LH = f3
	LI = lP
oR:
	lQ = 0
	LJ = LH
	LK = Lt
	LL = lQ
	LM = lQ
	LN = LI
	LO = lQ
	LP = lQ
	goto oA
oO:
	sz = *(*int32)(unsafe.Add(a, uint32(dG)+8))
	sA = *(*int32)(unsafe.Add(a, uint32(dG)+12))
	Lu = *(*int32)(unsafe.Add(a, uint32(sA)))
	if 1073741823 < Lu {
		goto oS
	}
	*(*int32)(unsafe.Add(a, uint32(sA))) = Lu + 1
oS:
	Lv = *(*int32)(unsafe.Add(a, uint32(sz)))
	if 1073741823 < Lv {
		goto oT
	}
	*(*int32)(unsafe.Add(a, uint32(sz))) = Lv + 1
oT:
	Lw = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < Lw {
		goto gb
	}
	Lx = Lw + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = Lx
	if Lx != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
gb:
	f3 = sz
	lP = sA
	Ly = 2
	Lz = b + 192
	goto oP
oQ:
	LA = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < LA {
		goto oU
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = LA + 1
oU:
	akA = m.Env.PyObject_Vectorcall(m, f3, Lz, Ly, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = akA
	Fn5387(m, lP)
	a = m.M
	LB = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < LB {
		goto gc
	}
	LC = LB + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = LC
	if LC != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
gc:
	LD = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < LD {
		goto gd
	}
	LE = LD + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = LE
	if LE != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
gd:
	LF = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if LF != 0 {
		goto oj
	}
	LG = 0
	LH = LG
	LI = LG
	goto oR
bH:
	Mx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Mx {
		goto oV
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Mx + 1
oV:
	lW = 504
	ak9 = m.G1
	ala = *(*int32)(unsafe.Add(a, uint32(ak9)+uint32(_consts[83])))
	dH = Fn5402(m, ala)
	a = m.M
	if dH != 0 {
		goto oW
	}
	Om = 0
	On = lW
	Oo = d
	Op = be
	goto fW
os:
	akE = m.G1
	LS = *(*int32)(unsafe.Add(a, uint32(akE)+uint32(_consts[91])))
	akF = *(*int32)(unsafe.Add(a, uint32(w)+4))
	LT = *(*int32)(unsafe.Add(a, uint32(akF)+72))
	if LT == 0 {
		goto oX
	}
	akG = m.T0[LT].(func(*base.Module, int32, int32) int32)(m, w, LS)
	a = m.M
	f4 = akG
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
	akH = m.Env.PyObject_GetAttr(m, w, LS)
	a = m.M
	f4 = akH
	goto oY
oZ:
	akI = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	akJ = m.G12
	if akI == akJ {
		goto o0
	}
	im = cN
	sD = 0
	LY = -2147483647
	LZ = a8
o1:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = sD
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = f4
	akK = Fn5407(m, im, LZ, LY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = akK
	Fn5387(m, sD)
	a = m.M
	L0 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < L0 {
		goto ge
	}
	L6 = L0 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = L6
	if L6 != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
ge:
	L7 = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < L7 {
		goto gf
	}
	L8 = L7 + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = L8
	if L8 != 0 {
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
	akL = m.G18
	if eL == akL {
		goto gg
	}
	akM = m.G17
	if eL == akM {
		goto gg
	}
	akN = m.G5
	if eL != akN {
		goto o2
	}
gg:
	akO = m.G18
	lU = eL
	Mb = base.B2i32(eL != akO)
o3:
	Mc = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < Mc {
		goto gh
	}
	Md = Mc + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = Md
	if Md != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, lU)
	a = m.M
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if Mb != 0 {
		be = u
		goto bH
	}
	akQ = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(akQ)+uint32(_consts[91])))
	akR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Mf = *(*int32)(unsafe.Add(a, uint32(akR)+72))
	if Mf == 0 {
		goto o4
	}
	akS = m.T0[Mf].(func(*base.Module, int32, int32) int32)(m, w, Me)
	a = m.M
	bW = akS
o5:
	Mg = 500
	if bW == 0 {
		gc = Mg
		gd = lT
		goto m
	}
	Mh = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Mh {
		goto o6
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = Mh + 1
o6:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = l0
	akU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = akU
	akV = m.G1
	akW = *(*int32)(unsafe.Add(a, uint32(akV)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bW
	Mi = m.Env.PyObject_VectorcallMethod(m, akW, b+192, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Mi
	Mj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Mj {
		cO = Mi
		goto o7
	}
	sE = Mj + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = sE
	if sE != 0 {
		Ml = sE
		goto o8
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	Mk = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Mk {
		goto gi
	}
	Ml = Mk
o8:
	Mm = Ml + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = Mm
	if Mm != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
gi:
	akX = *(*int32)(unsafe.Add(a, uint32(b)+284))
	cO = akX
o7:
	if cO == 0 {
		gc = Mg
		gd = lT
		goto m
	}
	Fn5387(m, u)
	a = m.M
	Mn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Mn
	akY = m.G1
	Mo = *(*int32)(unsafe.Add(a, uint32(akY)+uint32(_consts[91])))
	akZ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Mp = *(*int32)(unsafe.Add(a, uint32(akZ)+76))
	if Mp == Mn {
		goto o9
	}
	ak0 = m.T0[Mp].(func(*base.Module, int32, int32, int32) int32)(m, w, Mo, cO)
	a = m.M
	Mq = ak0
pa:
	sF = 0
	if sF <= Mq {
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
	LU = *(*int32)(unsafe.Add(a, uint32(sC)))
	if 1073741823 < LU {
		goto pc
	}
	*(*int32)(unsafe.Add(a, uint32(sC))) = LU + 1
pc:
	LV = *(*int32)(unsafe.Add(a, uint32(sB)))
	if 1073741823 < LV {
		goto pd
	}
	*(*int32)(unsafe.Add(a, uint32(sB))) = LV + 1
pd:
	LW = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < LW {
		goto gj
	}
	LX = LW + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = LX
	if LX != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
gj:
	im = sB
	sD = sC
	LY = 2
	LZ = b + 192
	goto o1
o2:
	L9 = 0
	Ma = m.Env.PyObject_IsTrue(m, eL)
	a = m.M
	if !(L9 <= Ma) {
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
		ab = L9
		ac = aF
		ad = al
		ae = x
		af = j
		ag = g
		ah = e
		ai = f
		goto a
	}
	akP = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lU = akP
	Mb = base.B2i32(Ma == 0)
	goto o3
o4:
	akT = m.Env.PyObject_GetAttr(m, w, Me)
	a = m.M
	bW = akT
	goto o5
o9:
	ak1 = m.Env.PyObject_SetAttr(m, w, Mo, cO)
	a = m.M
	Mq = ak1
	goto pa
pb:
	ak2 = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(ak2)+uint32(_consts[93])))
	ak3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	Ms = *(*int32)(unsafe.Add(a, uint32(ak3)+72))
	if Ms == 0 {
		goto pe
	}
	ak4 = m.T0[Ms].(func(*base.Module, int32, int32) int32)(m, w, Mr)
	a = m.M
	lV = ak4
pf:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = lV
	Mt = 502
	if lV != 0 {
		goto pg
	}
	cQ = 0
	dM = cQ
	dN = Mt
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
	ak5 = m.Env.PyObject_GetAttr(m, w, Mr)
	a = m.M
	lV = ak5
	goto pf
pg:
	Mu = 0
	ak6 = m.G1
	ak7 = *(*int32)(unsafe.Add(a, uint32(ak6)+uint32(_consts[91])))
	ak8 = m.Env.PyObject_SetItem(m, lV, ak7, cO)
	a = m.M
	if !(Mu <= ak8) {
		ck = 0
		v = b
		y = aE
		z = a1
		A = i
		l = ck
		B = Mt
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
		ab = Mu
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
	Mv = *(*int32)(unsafe.Add(a, uint32(sG)))
	if 1073741823 < Mv {
		goto gk
	}
	Mw = Mv + -1
	*(*int32)(unsafe.Add(a, uint32(sG))) = Mw
	if Mw != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, sG)
	a = m.M
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	be = cO
	goto bH
oW:
	alb = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(alb)+uint32(_consts[85])))
	alc = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	Mz = *(*int32)(unsafe.Add(a, uint32(alc)+72))
	if Mz == 0 {
		goto ph
	}
	ald = m.T0[Mz].(func(*base.Module, int32, int32) int32)(m, dH, My)
	a = m.M
	eM = ald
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
	ale = m.Env.PyObject_GetAttr(m, dH, My)
	a = m.M
	eM = ale
	goto pi
pj:
	MA = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < MA {
		goto gl
	}
	MB = MA + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = MB
	if MB != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
gl:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = d
	alf = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(alf)+uint32(_consts[86])))
	if eN == 0 {
		MI = eM
		MJ = lW
		MK = cf
		ML = d
		MM = be
		goto f2
	}
	MC = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < MC {
		goto pk
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = MC + 1
pk:
	alg = m.G1
	alh = *(*int32)(unsafe.Add(a, uint32(alg)+uint32(_consts[94])))
	ali = m.Env.PyObject_VectorcallMethod(m, alh, b+192, int32(-2147483645), eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ali
	Fn5387(m, d)
	a = m.M
	MD = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < MD {
		goto gm
	}
	ME = MD + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = ME
	if ME != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
gm:
	MF = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < MF {
		goto gn
	}
	MG = MF + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = MG
	if MG != 0 {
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
	alm = m.Env.PyObject_SetAttr(m, aQ, MO, w)
	a = m.M
	MQ = alm
	goto om
on:
	aln = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(aln)+uint32(_consts[87])))
	alo = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	MT = *(*int32)(unsafe.Add(a, uint32(alo)+76))
	if MT == 0 {
		goto pl
	}
	alp = m.T0[MT].(func(*base.Module, int32, int32, int32) int32)(m, aQ, MS, k)
	a = m.M
	MU = alp
pm:
	sM = 0
	if sM <= MU {
		goto pn
	}
	N8 = 508
	goto fZ
pl:
	alq = m.Env.PyObject_SetAttr(m, aQ, MS, k)
	a = m.M
	MU = alq
	goto pm
pn:
	alr = m.G18
	if h == alr {
		goto gp
	}
	als = m.G17
	if h == als {
		goto gp
	}
	alt = m.G5
	if h != alt {
		goto po
	}
gp:
	alu = m.G18
	MX = base.B2i32(h == alu)
	goto f1
po:
	MV = 0
	MW = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if MV <= MW {
		MX = MW
		goto f1
	}
	N3 = 509
	N4 = MV
	goto f0
gq:
	N2 = 0
	sZ = N2
	s0 = N1
	s1 = N2
	s2 = cR
	goto bE
gr:
	cm = 0
	PQ = aQ
	PR = cm
	PS = NZ
	PT = cm
	PU = cm
	PV = cm
	PW = cm
	PX = cm
	PY = cm
	PZ = cm
	P0 = cm
	P1 = cm
	P2 = au
	P3 = be
	P4 = am
	P5 = N0
	goto fS
gs:
	NY = 0
	s3 = NY
	s4 = 513
	s5 = NY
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
	amk = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = amk
	aml = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = aml
	amm = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = amm
	amn = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = amn
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bX
	Nq = *(*int32)(unsafe.Add(a, uint32(bX)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = cl
	Nr = *(*int32)(unsafe.Add(a, uint32(cl)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = l9
	mb = 7
	amo = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	amp = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	amq = *(*int32)(unsafe.Add(a, uint32(l9)+8))
	sR = 25
	sS = 31
	sT = 2
	Ns = *(*int32)(unsafe.Add(a, uint32(l9)+16))
	eP = Fn5526(m, b+224, mb, amo+amp+amq+280, Nr<<(uint(sR)%32)>>(uint(sS)%32)+int32(uint32(Nr)>>(uint(sT)%32))&mb|(Nq<<(uint(sR)%32)>>(uint(sS)%32)+int32(uint32(Nq)>>(uint(sT)%32))&mb)|(Ns<<(uint(sR)%32)>>(uint(sS)%32)+int32(uint32(Ns)>>(uint(sT)%32))&mb))
	a = m.M
	if eP != 0 {
		goto pp
	}
	Nt = 0
	s8 = bX
	s9 = 513
	ta = Nt
	tb = bk
	tc = Nt
	td = cl
	te = cR
	goto bC
bF:
	f6 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5561(m, f6, b+280, b+220, b+216)
	a = m.M
	al5 = m.Env.PyObject_DelAttr(m, l0, c)
	a = m.M
	if al5 != -1 {
		goto pq
	}
	al6 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn5387(m, al6)
	a = m.M
	cS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = cS
	Fn5387(m, cS)
	a = m.M
	Fn5387(m, cS)
	a = m.M
	al7 = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn5387(m, al7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = cS
	Fn5387(m, cS)
	a = m.M
	Fn5387(m, cS)
	a = m.M
	Fn5387(m, cS)
	a = m.M
	Fn5387(m, cS)
	a = m.M
	al8 = m.G4
	al9 = *(*int32)(unsafe.Add(a, uint32(al8)))
	ama = Fn5562(m, f6, al9)
	a = m.M
	if ama == cS {
		goto pr
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(f6)+88))
	Nn = 0
	*(*int32)(unsafe.Add(a, uint32(f6)+88)) = Nn
	if l8 == Nn {
		goto bI
	}
	No = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < No {
		goto bI
	}
	Np = No + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = Np
	if Np != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
bI:
	amb = *(*int32)(unsafe.Add(a, uint32(b)+280))
	amc = *(*int32)(unsafe.Add(a, uint32(b)+220))
	amd = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn5563(m, f6, amb, amc, amd)
	a = m.M
	a7 = aQ
	bo = be
	bp = am
	goto n
og:
	alA = m.G1
	M3 = *(*int32)(unsafe.Add(a, uint32(alA)+uint32(_consts[99])))
	M4 = *(*int32)(unsafe.Add(a, uint32(MY)+72))
	if M4 == 0 {
		goto ps
	}
	alB = m.T0[M4].(func(*base.Module, int32, int32) int32)(m, aQ, M3)
	a = m.M
	lX = alB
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
	aly = m.G17
	alz = m.Env.PyObject_SetAttr(m, aQ, MZ, aly)
	a = m.M
	M1 = alz
	goto oi
ps:
	alC = m.Env.PyObject_GetAttr(m, aQ, M3)
	a = m.M
	lX = alC
	goto pt
pu:
	M5 = 0
	alD = m.G1
	alE = *(*int32)(unsafe.Add(a, uint32(alD)+uint32(_consts[100])))
	M6 = m.Env.PySequence_Contains(m, lX, alE)
	a = m.M
	if !(M5 <= M6) {
		dI = 0
		QI = aQ
		QJ = dI
		QK = lY
		QL = dI
		QM = dI
		QN = dI
		QO = dI
		QP = dI
		QQ = dI
		QR = dI
		QS = M5
		QT = be
		QU = am
		goto fM
	}
	sN = *(*int32)(unsafe.Add(a, uint32(b)+284))
	M7 = *(*int32)(unsafe.Add(a, uint32(sN)))
	if 1073741823 < M7 {
		goto gv
	}
	M8 = M7 + -1
	*(*int32)(unsafe.Add(a, uint32(sN))) = M8
	if M8 != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, sN)
	a = m.M
gv:
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = 0
	if M6 != 1 {
		goto bF
	}
	M9 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < M9 {
		goto pv
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = M9 + 1
pv:
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cR
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = aQ
	alF = m.G1
	alG = *(*int32)(unsafe.Add(a, uint32(alF)+uint32(_consts[101])))
	alH = m.Env.PyObject_VectorcallMethod(m, alG, b+192, int32(-2147483647), cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = alH
	Fn5387(m, aQ)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if eO == cR {
		N1 = lY
		goto gq
	}
	alI = m.G18
	if eO == alI {
		goto gw
	}
	alJ = m.G17
	if eO == alJ {
		goto gw
	}
	alK = m.G5
	if eO != alK {
		goto pw
	}
gw:
	alL = m.G18
	lZ = eO
	Nc = base.B2i32(eO != alL)
px:
	Nd = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < Nd {
		goto gx
	}
	Ne = Nd + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = Ne
	if Ne != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
gx:
	Nf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Nf
	if Nc == Nf {
		goto bF
	}
	sO = 512
	alN = m.G1
	alO = *(*int32)(unsafe.Add(a, uint32(alN)+uint32(_consts[102])))
	dJ = Fn5402(m, alO)
	a = m.M
	if dJ == 0 {
		N1 = sO
		goto gq
	}
	alP = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(alP)+uint32(_consts[103])))
	alQ = *(*int32)(unsafe.Add(a, uint32(dJ)+4))
	Nh = *(*int32)(unsafe.Add(a, uint32(alQ)+72))
	if Nh == 0 {
		goto py
	}
	alR = m.T0[Nh].(func(*base.Module, int32, int32) int32)(m, dJ, Ng)
	a = m.M
	bk = alR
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
	Na = 0
	Nb = m.Env.PyObject_IsTrue(m, eO)
	a = m.M
	if Nb < Na {
		NZ = lY
		N0 = Na
		goto gr
	}
	alM = *(*int32)(unsafe.Add(a, uint32(b)+284))
	lZ = alM
	Nc = base.B2i32(Nb == 0)
	goto px
py:
	alS = m.Env.PyObject_GetAttr(m, dJ, Ng)
	a = m.M
	bk = alS
	goto pz
pA:
	Ni = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < Ni {
		goto gy
	}
	Nj = Ni + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = Nj
	if Nj != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
gy:
	alT = m.G1
	l5 = m.Env.PyObject_Repr(m, c)
	a = m.M
	if l5 == 0 {
		goto gs
	}
	alU = *(*int32)(unsafe.Add(a, uint32(alT)+uint32(_consts[31])))
	alV = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	alW = m.G27
	if alV == alW {
		bX = l5
		goto pB
	}
	Nk = Fn5527(m, l5, alU)
	a = m.M
	if Nk == 0 {
		goto gs
	}
	bX = Nk
pB:
	alX = m.G1
	l6 = m.Env.PyObject_Repr(m, c)
	a = m.M
	if l6 == 0 {
		goto gt
	}
	alY = *(*int32)(unsafe.Add(a, uint32(alX)+uint32(_consts[31])))
	alZ = *(*int32)(unsafe.Add(a, uint32(l6)+4))
	al0 = m.G27
	if alZ == al0 {
		cl = l6
		goto pC
	}
	Nl = Fn5527(m, l6, alY)
	a = m.M
	if Nl == 0 {
		goto gt
	}
	cl = Nl
pC:
	al1 = m.G1
	in = m.Env.PyObject_Repr(m, c)
	a = m.M
	if in == 0 {
		l7 = 0
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = l7
		Of = bX
		Og = 515
		Oh = l7
		Oi = bk
		Oj = l7
		Ok = cl
		Ol = l7
		goto fX
	}
	al2 = *(*int32)(unsafe.Add(a, uint32(al1)+uint32(_consts[31])))
	al3 = *(*int32)(unsafe.Add(a, uint32(in)+4))
	al4 = m.G27
	if al3 == al4 {
		*(*int32)(unsafe.Add(a, uint32(b)+272)) = in
		l9 = in
		goto gu
	}
	sP = Fn5527(m, in, al2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = sP
	if sP != 0 {
		l9 = sP
		goto gu
	}
	Nm = 0
	s8 = bX
	s9 = 515
	ta = Nm
	tb = bk
	tc = Nm
	td = cl
	te = cR
	goto bC
pq:
	amh = *(*int32)(unsafe.Add(a, uint32(b)+280))
	Fn5387(m, amh)
	a = m.M
	sQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = sQ
	ami = *(*int32)(unsafe.Add(a, uint32(b)+220))
	Fn5387(m, ami)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = sQ
	amj = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn5387(m, amj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = sQ
	a7 = aQ
	bo = be
	bp = am
	goto n
pr:
	ame = *(*int32)(unsafe.Add(a, uint32(b)+280))
	amf = *(*int32)(unsafe.Add(a, uint32(b)+220))
	amg = *(*int32)(unsafe.Add(a, uint32(b)+216))
	Fn5563(m, f6, ame, amf, amg)
	a = m.M
	N8 = 527
	goto fZ
pp:
	Nu = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Nu {
		goto gz
	}
	Nv = Nu + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Nv
	if Nv != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
gz:
	Nw = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < Nw {
		goto gA
	}
	Nx = Nw + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = Nx
	if Nx != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
gA:
	sU = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Ny = *(*int32)(unsafe.Add(a, uint32(sU)))
	if 1073741823 < Ny {
		goto gB
	}
	Nz = Ny + -1
	*(*int32)(unsafe.Add(a, uint32(sU))) = Nz
	if Nz != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, sU)
	a = m.M
gB:
	NA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = NA
	amr = m.G1
	ams = *(*int32)(unsafe.Add(a, uint32(amr)+uint32(_consts[104])))
	NB = Fn5402(m, ams)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = NB
	if NB == 0 {
		N9 = 0
		Oa = 516
		Ob = eP
		Oc = bk
		Od = NA
		goto fY
	}
	amt = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	amu = m.G12
	if amt == amu {
		goto pD
	}
	mc = 0
	NG = -2147483647
	f7 = bk
	NH = gF
pE:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eP
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = mc
	amv = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = amv
	NI = m.G1
	amw = *(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = amw
	eQ = *(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[106])))
	if eQ != 0 {
		goto pF
	}
	NS = mc
	NT = f7
	NU = eP
pG:
	Qp = aQ
	Qq = 0
	Qr = sO
	Qs = NS
	Qt = NU
	Qu = NT
	Qv = be
	goto fO
pD:
	sV = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	sW = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	NC = *(*int32)(unsafe.Add(a, uint32(sW)))
	if 1073741823 < NC {
		goto pH
	}
	*(*int32)(unsafe.Add(a, uint32(sW))) = NC + 1
pH:
	ND = *(*int32)(unsafe.Add(a, uint32(sV)))
	if 1073741823 < ND {
		goto pI
	}
	*(*int32)(unsafe.Add(a, uint32(sV))) = ND + 1
pI:
	NE = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < NE {
		goto gC
	}
	NF = NE + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = NF
	if NF != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
gC:
	mc = sW
	NG = 2
	f7 = sV
	NH = b + 192
	goto pE
pJ:
	NV = *(*int32)(unsafe.Add(a, uint32(md)))
	if 1073741823 < NV {
		goto gD
	}
	NW = NV + -1
	*(*int32)(unsafe.Add(a, uint32(md))) = NW
	if NW != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, md)
	a = m.M
gD:
	NX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = NX
	amy = m.Env.PySet_Add(m, ay, c)
	a = m.M
	if amy != -1 {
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
	NZ = 520
	N0 = NX
	goto gr
pF:
	NJ = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < NJ {
		goto pK
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = NJ + 1
pK:
	amx = m.Env.PyObject_Vectorcall(m, f7, NH, NG, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = amx
	Fn5387(m, mc)
	a = m.M
	NK = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < NK {
		goto gE
	}
	NL = NK + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = NL
	if NL != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
gE:
	sX = *(*int32)(unsafe.Add(a, uint32(b)+272))
	NM = *(*int32)(unsafe.Add(a, uint32(sX)))
	if 1073741823 < NM {
		goto gF
	}
	NN = NM + -1
	*(*int32)(unsafe.Add(a, uint32(sX))) = NN
	if NN != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, sX)
	a = m.M
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	NO = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < NO {
		goto gG
	}
	NP = NO + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = NP
	if NP != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
gG:
	NQ = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < NQ {
		goto gH
	}
	NR = NQ + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = NR
	if NR != 0 {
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
	NS = sY
	NT = sY
	NU = sY
	goto pG
oe:
	amD = m.G17
	amE = m.Env.PyObject_SetAttr(m, bB, Oy, amD)
	a = m.M
	OA = amE
	goto of
n6:
	amI = m.Env.PyObject_GetAttr(m, l0, OC)
	a = m.M
	f8 = amI
	goto n7
n9:
	amN = m.Env.PyObject_GetItem(m, f8, OF)
	a = m.M
	bu = amN
	goto oa
ob:
	amR = m.Env.PyObject_GetAttr(m, bu, OJ)
	a = m.M
	eR = amR
	goto oc
od:
	OM = 0
	ON = m.Env.PySequence_Contains(m, eR, c)
	a = m.M
	if OM <= ON {
		goto pL
	}
	OO = 0
	tx = OO
	ty = OL
	tz = OO
	tA = eR
	tB = OM
gI:
	PI = 0
	PJ = tx
	PK = ty
	PL = tz
	PM = tA
	PN = PI
	PO = PI
	PP = tB
pM:
	it = 0
	PQ = a7
	PR = PJ
	PS = PK
	PT = it
	PU = PL
	PV = PM
	PW = PN
	PX = PO
	PY = it
	PZ = it
	P0 = it
	P1 = it
	P2 = bu
	P3 = bo
	P4 = bp
	P5 = PP
	goto fS
pL:
	OP = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < OP {
		goto gJ
	}
	OQ = OP + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = OQ
	if OQ != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
gJ:
	if ON != 1 {
		goto pN
	}
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = io
	amS = m.G1
	me = 536
	mf = m.Env.PyObject_Repr(m, c)
	a = m.M
	if mf == io {
		tv = me
		tw = io
		goto bJ
	}
	amT = *(*int32)(unsafe.Add(a, uint32(amS)+uint32(_consts[31])))
	amU = *(*int32)(unsafe.Add(a, uint32(mf)+4))
	amV = m.G27
	if amU == amV {
		cT = mf
		goto pO
	}
	OR = Fn5527(m, mf, amT)
	a = m.M
	if OR == 0 {
		tv = me
		tw = io
		goto bJ
	}
	cT = OR
pO:
	amW = m.G1
	OS = *(*int32)(unsafe.Add(a, uint32(amW)+uint32(_consts[59])))
	amX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	OT = *(*int32)(unsafe.Add(a, uint32(amX)+72))
	if OT == 0 {
		goto pP
	}
	amY = m.T0[OT].(func(*base.Module, int32, int32) int32)(m, l0, OS)
	a = m.M
	mg = amY
pQ:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = mg
	if mg == 0 {
		goto bK
	}
	am0 = m.G1
	mh = m.Env.PyObject_Repr(m, mg)
	a = m.M
	if mh == 0 {
		goto bK
	}
	am1 = *(*int32)(unsafe.Add(a, uint32(am0)+uint32(_consts[31])))
	am2 = *(*int32)(unsafe.Add(a, uint32(mh)+4))
	am3 = m.G27
	if am2 == am3 {
		dK = mh
		goto pR
	}
	OU = Fn5527(m, mh, am1)
	a = m.M
	if OU == 0 {
		goto bK
	}
	dK = OU
pR:
	th = *(*int32)(unsafe.Add(a, uint32(b)+272))
	OV = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < OV {
		goto gK
	}
	OW = OV + -1
	*(*int32)(unsafe.Add(a, uint32(th))) = OW
	if OW != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, th)
	a = m.M
gK:
	OX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = OX
	ti = m.G1
	am4 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = am4
	am5 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = am5
	am6 = *(*int32)(unsafe.Add(a, uint32(ti)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = am6
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cT
	OY = *(*int32)(unsafe.Add(a, uint32(cT)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = dK
	am7 = *(*int32)(unsafe.Add(a, uint32(cT)+8))
	am8 = *(*int32)(unsafe.Add(a, uint32(dK)+8))
	OZ = *(*int32)(unsafe.Add(a, uint32(dK)+16))
	O0 = 25
	O1 = 31
	O2 = 2
	O3 = 7
	O4 = Fn5526(m, b+192, 5, am7+am8+118, OZ<<(uint(O0)%32)>>(uint(O1)%32)+int32(uint32(OZ)>>(uint(O2)%32))&O3|(OY<<(uint(O0)%32)>>(uint(O1)%32)+int32(uint32(OY)>>(uint(O2)%32))&O3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = O4
	if O4 != 0 {
		goto pS
	}
	tj = 0
	PJ = tj
	PK = me
	PL = dK
	PM = tj
	PN = tj
	PO = cT
	PP = OX
	goto pM
gL:
	mn = 0
	mD = a7
	mE = PB
	mF = PC
	mG = mn
	mH = PD
	mI = PE
	mJ = PF
	mK = PG
	mL = mn
	mM = mn
	mN = mn
	mO = PH
	mP = bu
	mQ = bo
	mR = bp
	goto L
bJ:
	is = 0
	PB = is
	PC = tv
	PD = is
	PE = is
	PF = is
	PG = is
	PH = tw
	goto gL
bK:
	mm = 0
	PB = mm
	PC = me
	PD = mm
	PE = mm
	PF = mm
	PG = cT
	PH = io
	goto gL
bL:
	ga = 0
	P6 = ga
	P7 = tt
	P8 = ga
	P9 = ga
	Qa = ga
	Qb = ga
	Qc = ga
	Qd = tu
	goto fR
pT:
	anf = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(anf)+uint32(_consts[80])))
	ang = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	Pi = *(*int32)(unsafe.Add(a, uint32(ang)+72))
	if Pi == 0 {
		goto pU
	}
	anh = m.T0[Pi].(func(*base.Module, int32, int32) int32)(m, a7, Ph)
	a = m.M
	bY = anh
pV:
	Pj = 541
	if bY == 0 {
		tt = Pj
		tu = tl
		goto bL
	}
	anj = m.G18
	if bY == anj {
		goto gM
	}
	ank = m.G17
	if bY == ank {
		goto gM
	}
	anl = m.G5
	if bY != anl {
		goto pW
	}
gM:
	anm = m.G18
	Pn = base.B2i32(bY == anm)
pX:
	Po = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Po {
		goto gN
	}
	Pp = Po + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Pp
	if Pp != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
gN:
	if Pn == 0 {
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
	Pq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Pq
	ann = m.G1
	ano = *(*int32)(unsafe.Add(a, uint32(ann)+uint32(_consts[109])))
	ir = Fn5402(m, ano)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = ir
	Pr = 543
	if ir != 0 {
		goto pY
	}
	dL = 0
	Qf = dL
	Qg = Pr
	Qh = dL
	Qi = dL
	Qj = dL
	Qk = dL
	Ql = dL
	Qm = dL
	Qn = dL
	Qo = Pq
	goto fQ
gO:
	cU = 0
	mD = a7
	mE = cU
	mF = Pf
	mG = cU
	mH = cU
	mI = cU
	mJ = cU
	mK = cU
	mL = Pg
	mM = cU
	mN = cU
	mO = cU
	mP = bu
	mQ = bo
	mR = bp
	goto L
pN:
	tl = 0
	ane = m.Env.PyDict_SetItem(m, aw, c, a7)
	a = m.M
	if tl <= ane {
		goto pT
	}
	Pf = 539
	Pg = tl
	goto gO
pP:
	amZ = m.Env.PyObject_GetAttr(m, l0, OS)
	a = m.M
	mg = amZ
	goto pQ
pS:
	O5 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < O5 {
		goto gP
	}
	O6 = O5 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = O6
	if O6 != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
gP:
	O7 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < O7 {
		goto gQ
	}
	O8 = O7 + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = O8
	if O8 != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
gQ:
	am9 = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = am9
	ana = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ana
	anb = m.G15
	anc = *(*int32)(unsafe.Add(a, uint32(anb)))
	ip = Fn5407(m, anc, b+184, -2147483647)
	a = m.M
	and = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Fn5387(m, and)
	a = m.M
	O9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = O9
	tk = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Pa = *(*int32)(unsafe.Add(a, uint32(tk)))
	if 1073741823 < Pa {
		goto gR
	}
	Pb = Pa + -1
	*(*int32)(unsafe.Add(a, uint32(tk))) = Pb
	if Pb != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, tk)
	a = m.M
gR:
	Pc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Pc
	mi = 535
	if ip == Pc {
		tv = mi
		tw = O9
		goto bJ
	}
	iq = 0
	Fn5443(m, ip, iq, iq)
	a = m.M
	Pd = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < Pd {
		tt = mi
		tu = iq
		goto bL
	}
	Pe = Pd + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = Pe
	if Pe != 0 {
		tt = mi
		tu = iq
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
	Pf = mi
	Pg = iq
	goto gO
pU:
	ani = m.Env.PyObject_GetAttr(m, a7, Ph)
	a = m.M
	bY = ani
	goto pV
pW:
	Pk = 0
	Pl = m.Env.PyObject_IsTrue(m, bY)
	a = m.M
	if Pk <= Pl {
		Pn = Pl
		goto pX
	}
	Pm = 0
	tx = Pm
	ty = Pj
	tz = Pm
	tA = bY
	tB = Pk
	goto gI
pY:
	anp = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	anq = m.G12
	if anp != anq {
		mj = -2147483645
		mk = gF
		goto bM
	}
	tm = *(*int32)(unsafe.Add(a, uint32(ir)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = tm
	tn = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	Ps = *(*int32)(unsafe.Add(a, uint32(tm)))
	if 1073741823 < Ps {
		goto pZ
	}
	*(*int32)(unsafe.Add(a, uint32(tm))) = Ps + 1
pZ:
	Pt = *(*int32)(unsafe.Add(a, uint32(tn)))
	if 1073741823 < Pt {
		goto p0
	}
	*(*int32)(unsafe.Add(a, uint32(tn))) = Pt + 1
p0:
	to = *(*int32)(unsafe.Add(a, uint32(b)+284))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = tn
	tp = 4
	tq = b + 192
	Pu = *(*int32)(unsafe.Add(a, uint32(to)))
	if 1073741823 < Pu {
		mj = tp
		mk = tq
		goto bM
	}
	Pv = Pu + -1
	*(*int32)(unsafe.Add(a, uint32(to))) = Pv
	if Pv != 0 {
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
	anr = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = anr
	ans = *(*int32)(unsafe.Add(a, uint32(b)+284))
	ml = Fn5407(m, ans, mk, mj)
	a = m.M
	ant = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn5387(m, ant)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	tr = *(*int32)(unsafe.Add(a, uint32(b)+284))
	Pw = *(*int32)(unsafe.Add(a, uint32(tr)))
	if 1073741823 < Pw {
		goto gS
	}
	Px = Pw + -1
	*(*int32)(unsafe.Add(a, uint32(tr))) = Px
	if Px != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, tr)
	a = m.M
gS:
	Py = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = Py
	if ml == 0 {
		ts = 0
		tx = ts
		ty = Pr
		tz = ts
		tA = ts
		tB = Py
		goto gI
	}
	Pz = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < Pz {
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
	PA = Pz + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = PA
	if PA != 0 {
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
	if Q8 == 0 {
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
	anv = m.G1
	anw = *(*int32)(unsafe.Add(a, uint32(anv)+uint32(_consts[110])))
	d2 = Fn5528(m, l0, anw, ge)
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
	Q9 = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < Q9 {
		goto gT
	}
	Ra = Q9 + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = Ra
	if Ra != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
gT:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = d2
	Rb = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < Rb {
		Rc = d2
		goto p1
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = Rb + 1
	anx = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Rc = anx
p1:
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Rc
	Rd = m.G1
	anz = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = anz
	anA = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[26])))
	Re = 0
	d3 = m.Env.PyObject_VectorcallMethod(m, anA, b+192, int32(-2147483646), Re)
	a = m.M
	anB = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn5387(m, anB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Re
	Rf = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < Rf {
		goto gU
	}
	Rg = Rf + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = Rg
	if Rg != 0 {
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
	Fn5387(m, a3)
	a = m.M
	if a4 == d3 {
		a1 = a4
		bt = d1
		a3 = d3
		goto i
	}
	Rh = 0
	cW = m.Env.PySet_New(m, Rh)
	a = m.M
	if cW == 0 {
		t9 = 450
		goto bn
	}
	eS = 451
	anC = m.G1
	anD = *(*int32)(unsafe.Add(a, uint32(anC)+uint32(_consts[112])))
	d4 = Fn5402(m, anD)
	a = m.M
	if d4 == 0 {
		t9 = eS
		goto bn
	}
	anE = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(anE)+uint32(_consts[113])))
	anF = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	Rj = *(*int32)(unsafe.Add(a, uint32(anF)+72))
	if Rj == 0 {
		goto p2
	}
	anG = m.T0[Rj].(func(*base.Module, int32, int32) int32)(m, d4, Ri)
	a = m.M
	cX = anG
p3:
	if cX != 0 {
		goto p4
	}
	S2 = d4
	S3 = eS
	S4 = 0
	goto d7
p2:
	anH = m.Env.PyObject_GetAttr(m, d4, Ri)
	a = m.M
	cX = anH
	goto p3
p4:
	Rk = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Rk {
		goto gV
	}
	Rl = Rk + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Rl
	if Rl != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
gV:
	anI = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	anJ = m.G12
	if anI == anJ {
		goto p5
	}
	iv = cX
	tH = 0
	Rq = a8
	Rr = -2147483647
p6:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = tH
	anK = Fn5407(m, iv, Rq, Rr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = anK
	Fn5387(m, tH)
	a = m.M
	Rs = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < Rs {
		goto gW
	}
	Rt = Rs + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = Rt
	if Rt != 0 {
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
	anL = m.G18
	if eT == anL {
		goto gX
	}
	anM = m.G17
	if eT == anM {
		goto gX
	}
	anN = m.G5
	if eT != anN {
		goto p7
	}
gX:
	anO = m.G18
	m2 = eT
	Rv = base.B2i32(eT != anO)
p8:
	Rw = *(*int32)(unsafe.Add(a, uint32(m2)))
	if 1073741823 < Rw {
		goto gY
	}
	Rx = Rw + -1
	*(*int32)(unsafe.Add(a, uint32(m2))) = Rx
	if Rx != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, m2)
	a = m.M
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	if Rv != 0 {
		goto p9
	}
	anQ = m.G1
	anR = *(*int32)(unsafe.Add(a, uint32(anQ)+uint32(_consts[112])))
	d5 = Fn5402(m, anR)
	a = m.M
	if d5 == 0 {
		nq = iw
		goto O
	}
	anS = m.G1
	Ry = *(*int32)(unsafe.Add(a, uint32(anS)+uint32(_consts[6])))
	anT = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	Rz = *(*int32)(unsafe.Add(a, uint32(anT)+72))
	if Rz == 0 {
		goto qa
	}
	anU = m.T0[Rz].(func(*base.Module, int32, int32) int32)(m, d5, Ry)
	a = m.M
	cY = anU
qb:
	if cY != 0 {
		goto qc
	}
	SX = d5
	SY = iw
	goto d9
p5:
	tF = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	tG = *(*int32)(unsafe.Add(a, uint32(cX)+12))
	Rm = *(*int32)(unsafe.Add(a, uint32(tG)))
	if 1073741823 < Rm {
		goto qd
	}
	*(*int32)(unsafe.Add(a, uint32(tG))) = Rm + 1
qd:
	Rn = *(*int32)(unsafe.Add(a, uint32(tF)))
	if 1073741823 < Rn {
		goto qe
	}
	*(*int32)(unsafe.Add(a, uint32(tF))) = Rn + 1
qe:
	Ro = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < Ro {
		goto gZ
	}
	Rp = Ro + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = Rp
	if Rp != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
gZ:
	iv = tF
	tH = tG
	Rq = b + 192
	Rr = 2
	goto p6
O:
	goto k4
p7:
	Ru = m.Env.PyObject_IsTrue(m, eT)
	a = m.M
	if Ru < 0 {
		t9 = eS
		goto bn
	}
	anP = *(*int32)(unsafe.Add(a, uint32(b)+272))
	m2 = anP
	Rv = base.B2i32(Ru == 0)
	goto p8
bN:
	RM = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	an2 = m.G14
	if RM == an2 {
		goto qf
	}
	an3 = m.G13
	if RM != an3 {
		goto qg
	}
qf:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = bZ
	RN = 0
	RO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < RO {
		iy = RN
		m5 = RN
		goto bO
	}
	RP = RO + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = RP
	RQ = 0
	tN = RP
	m3 = RQ
	m4 = RQ
qh:
	if 1073741823 < tN {
		iy = m3
		m5 = m4
		goto bO
	}
	RS = tN + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = RS
	if RS != 0 {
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
	an6 = *(*int32)(unsafe.Add(a, uint32(iz)+4))
	an7 = m.G14
	RT = *(*int32)(unsafe.Add(a, uint32(iz)+8))
	if an6 != an7 {
		goto qj
	}
	if RT <= c0 {
		goto P
	}
	an8 = *(*int32)(unsafe.Add(a, uint32(iz)+12))
	tO = *(*int32)(unsafe.Add(a, uint32(an8+c0<<2)))
	RU = *(*int32)(unsafe.Add(a, uint32(tO)))
	if RU < 1073741824 {
		tQ = tO
		RW = RU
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
	SQ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < SQ {
		goto bQ
	}
	SR = SQ + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = SR
	if SR != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bQ:
	apg = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(apg)+uint32(_consts[114])))
	aph = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	ST = *(*int32)(unsafe.Add(a, uint32(aph)+72))
	if ST == 0 {
		goto ql
	}
	api = m.T0[ST].(func(*base.Module, int32, int32) int32)(m, c2, SS)
	a = m.M
	eV = api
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
	anZ = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(anZ)+uint32(_consts[115])))
	RL = *(*int32)(unsafe.Add(a, uint32(tL)))
	if 1073741823 < RL {
		bZ = tL
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(tL))) = RL + 1
	an0 = m.G1
	an1 = *(*int32)(unsafe.Add(a, uint32(an0)+uint32(_consts[115])))
	bZ = an1
	goto bN
qa:
	anV = m.Env.PyObject_GetAttr(m, d5, Ry)
	a = m.M
	cY = anV
	goto qb
qc:
	RA = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < RA {
		goto g2
	}
	RB = RA + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = RB
	if RB != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
g2:
	anW = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	anX = m.G12
	if anW == anX {
		goto qo
	}
	ix = cY
	RG = a8
	tK = 0
	RH = -2147483647
qp:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = tK
	anY = Fn5407(m, ix, RG, RH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = anY
	Fn5387(m, tK)
	a = m.M
	RI = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < RI {
		goto g3
	}
	RJ = RI + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = RJ
	if RJ != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
g3:
	RK = *(*int32)(unsafe.Add(a, uint32(b)+272))
	if RK != 0 {
		goto qq
	}
	nq = 0
	goto O
qo:
	tI = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	tJ = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	RC = *(*int32)(unsafe.Add(a, uint32(tJ)))
	if 1073741823 < RC {
		goto qr
	}
	*(*int32)(unsafe.Add(a, uint32(tJ))) = RC + 1
qr:
	RD = *(*int32)(unsafe.Add(a, uint32(tI)))
	if 1073741823 < RD {
		goto qs
	}
	*(*int32)(unsafe.Add(a, uint32(tI))) = RD + 1
qs:
	RE = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < RE {
		goto g4
	}
	RF = RE + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = RF
	if RF != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
g4:
	ix = tI
	RG = b + 192
	tK = tJ
	RH = 2
	goto qp
qq:
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	bZ = RK
	goto bN
qg:
	tM = m.Env.PyObject_GetIter(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = tM
	if tM == 0 {
		goto d8
	}
	an4 = *(*int32)(unsafe.Add(a, uint32(tM)+4))
	RR = *(*int32)(unsafe.Add(a, uint32(an4)+112))
	if RR == 0 {
		goto d8
	}
	an5 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	tN = an5
	m3 = RR
	m4 = -1
	goto qh
P:
	tS = *(*int32)(unsafe.Add(a, uint32(b)+272))
	RZ = *(*int32)(unsafe.Add(a, uint32(tS)))
	if 1073741823 < RZ {
		goto g5
	}
	R0 = RZ + -1
	*(*int32)(unsafe.Add(a, uint32(tS))) = R0
	if R0 != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, tS)
	a = m.M
g5:
	tT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = tT
	Fn5387(m, cZ)
	a = m.M
	Fn5387(m, a2)
	a = m.M
	R1 = Fn5564(m, c, cW)
	a = m.M
	if tT <= R1 {
		goto qt
	}
	R2 = 0
	SL = R2
	SM = 453
	SN = tT
	SO = R2
qu:
	SP = 0
	iB = SL
	iC = SM
	iD = SN
	iE = SO
	iF = SP
	iG = SP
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
	S6 = nh
	S7 = ni
	S8 = nj
	S9 = nk
	Ta = nl
	Tb = nm
	Tc = nn
	Td = no
	Te = no
	Tf = no
	Tg = no
	Th = cW
	goto d6
qi:
	RX = m.T0[iy].(func(*base.Module, int32) int32)(m, iz)
	a = m.M
	if RX != 0 {
		c2 = RX
		np = c0
		goto qk
	}
	RY = m.Env.PyErr_Occurred(m)
	a = m.M
	if RY == 0 {
		goto P
	}
	an9 = m.G25
	aoa = *(*int32)(unsafe.Add(a, uint32(an9)))
	aob = Fn5432(m, RY, aoa)
	a = m.M
	if aob == 0 {
		nq = cZ
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
g0:
	*(*int32)(unsafe.Add(a, uint32(tQ))) = RW + 1
	tR = tQ
	goto g1
qj:
	if RT <= c0 {
		goto P
	}
	tP = *(*int32)(unsafe.Add(a, uint32(iz+c0<<2+16)))
	RV = *(*int32)(unsafe.Add(a, uint32(tP)))
	if 1073741823 < RV {
		tR = tP
		goto g1
	}
	tQ = tP
	RW = RV
	goto g0
qt:
	if R1 != 0 {
		a1 = a4
		bt = d1
		a2 = cW
		a3 = d3
		goto i
	}
	c1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = c1
	tU = 458
	aoc = m.G1
	aod = *(*int32)(unsafe.Add(a, uint32(aoc)+uint32(_consts[102])))
	d6 = Fn5402(m, aod)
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
	aoe = m.G1
	R3 = *(*int32)(unsafe.Add(a, uint32(aoe)+uint32(_consts[103])))
	aof = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	R4 = *(*int32)(unsafe.Add(a, uint32(aof)+72))
	if R4 == 0 {
		goto qv
	}
	aog = m.T0[R4].(func(*base.Module, int32, int32) int32)(m, d6, R3)
	a = m.M
	bq = aog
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
	aoh = m.Env.PyObject_GetAttr(m, d6, R3)
	a = m.M
	bq = aoh
	goto qw
qx:
	R5 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < R5 {
		goto g6
	}
	R6 = R5 + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = R6
	if R6 != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
g6:
	tW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aoi = m.G27
	if tW != aoi {
		goto qy
	}
	R7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R7 {
		bC = c
		goto g7
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R7 + 1
	bC = c
g7:
	aou = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(aou)+uint32(_consts[116])))
	aov = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R9 = *(*int32)(unsafe.Add(a, uint32(aov)+72))
	if R9 == 0 {
		goto qz
	}
	aow = m.T0[R9].(func(*base.Module, int32, int32) int32)(m, l0, R8)
	a = m.M
	br = aow
qA:
	if br != 0 {
		goto qB
	}
	SJ = 459
	SK = 0
qC:
	iB = bq
	iC = SJ
	iD = c1
	iE = SK
	iF = 0
	iG = bC
	goto Q
qy:
	aoj = m.G26
	if tW != aoj {
		goto qD
	}
	aok = m.G26
	aol = *(*int32)(unsafe.Add(a, uint32(aok)+44))
	aom = m.T0[aol].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	m7 = aom
g8:
	if m7 != 0 {
		bC = m7
		goto g7
	}
	SL = bq
	SM = 459
	SN = c1
	SO = 0
	goto qu
qD:
	aon = m.G10
	if tW == aon {
		aoo = m.G10
		aop = *(*int32)(unsafe.Add(a, uint32(aoo)+44))
		aoq = m.T0[aop].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		m7 = aoq
		goto g8
	}
	aor = m.G1
	aos = *(*int32)(unsafe.Add(a, uint32(aor)+uint32(_consts[31])))
	aot = m.Env.PyObject_Format(m, c, aos)
	a = m.M
	m7 = aot
	goto g8
qz:
	aox = m.Env.PyObject_GetAttr(m, l0, R8)
	a = m.M
	br = aox
	goto qA
qB:
	tX = *(*int32)(unsafe.Add(a, uint32(br)+4))
	aoy = m.G27
	if tX != aoy {
		goto qE
	}
	Sa = *(*int32)(unsafe.Add(a, uint32(br)))
	if Sa <= 1073741823 {
		goto qF
	}
	bD = br
bS:
	aoL = m.G1
	Se = *(*int32)(unsafe.Add(a, uint32(aoL)+uint32(_consts[116])))
	aoM = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	Sf = *(*int32)(unsafe.Add(a, uint32(aoM)+72))
	if Sf == 0 {
		goto qG
	}
	aoN = m.T0[Sf].(func(*base.Module, int32, int32) int32)(m, a4, Se)
	a = m.M
	bs = aoN
qH:
	if bs != 0 {
		goto qI
	}
	SJ = 460
	SK = bD
	goto qC
g9:
	if 1073741823 < tY {
		bD = m9
		goto bS
	}
	Sd = tY + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = Sd
	if Sd != 0 {
		bD = m9
		goto bS
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	bD = m9
	goto bS
qE:
	aoz = m.G26
	if tX != aoz {
		goto qJ
	}
	aoA = m.G26
	aoB = *(*int32)(unsafe.Add(a, uint32(aoA)+44))
	aoC = m.T0[aoB].(func(*base.Module, int32) int32)(m, br)
	a = m.M
	m8 = aoC
ha:
	if m8 != 0 {
		goto qK
	}
	Sc = 0
	nh = bq
	ni = 459
	nj = c1
	nk = Sc
	nl = Sc
	nm = bC
	nn = br
	goto bR
qF:
	Sb = Sa + 1
	*(*int32)(unsafe.Add(a, uint32(br))) = Sb
	m9 = br
	tY = Sb
	goto g9
qJ:
	aoD = m.G10
	if tX == aoD {
		aoE = m.G10
		aoF = *(*int32)(unsafe.Add(a, uint32(aoE)+44))
		aoG = m.T0[aoF].(func(*base.Module, int32) int32)(m, br)
		a = m.M
		m8 = aoG
		goto ha
	}
	aoH = m.G1
	aoI = *(*int32)(unsafe.Add(a, uint32(aoH)+uint32(_consts[31])))
	aoJ = m.Env.PyObject_Format(m, br, aoI)
	a = m.M
	m8 = aoJ
	goto ha
qK:
	aoK = *(*int32)(unsafe.Add(a, uint32(br)))
	m9 = m8
	tY = aoK
	goto g9
qG:
	aoO = m.Env.PyObject_GetAttr(m, a4, Se)
	a = m.M
	bs = aoO
	goto qH
qI:
	tZ = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	aoP = m.G27
	if tZ != aoP {
		goto qL
	}
	Sg = *(*int32)(unsafe.Add(a, uint32(bs)))
	if Sg <= 1073741823 {
		goto qM
	}
	co = bs
bT:
	nc = m.G1
	ao2 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ao2
	ao3 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ao3
	ao4 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ao4
	ao5 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ao5
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = bC
	Sj = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = bD
	nd = 7
	ao6 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	ao7 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	ao8 = *(*int32)(unsafe.Add(a, uint32(co)+8))
	Sk = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	t1 = 25
	t2 = 31
	t3 = 2
	Sl = *(*int32)(unsafe.Add(a, uint32(co)+16))
	gf = Fn5526(m, b+224, nd, ao6+ao7+ao8+53, Sk<<(uint(t1)%32)>>(uint(t2)%32)+int32(uint32(Sk)>>(uint(t3)%32))&nd|(Sj<<(uint(t1)%32)>>(uint(t2)%32)+int32(uint32(Sj)>>(uint(t3)%32))&nd)|(Sl<<(uint(t1)%32)>>(uint(t2)%32)+int32(uint32(Sl)>>(uint(t3)%32))&nd))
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
	Si = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = Si
	if Si != 0 {
		co = nb
		goto bT
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	co = nb
	goto bT
qL:
	aoQ = m.G26
	if tZ != aoQ {
		goto qO
	}
	aoR = m.G26
	aoS = *(*int32)(unsafe.Add(a, uint32(aoR)+44))
	aoT = m.T0[aoS].(func(*base.Module, int32) int32)(m, bs)
	a = m.M
	na = aoT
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
	Sh = Sg + 1
	*(*int32)(unsafe.Add(a, uint32(bs))) = Sh
	nb = bs
	t0 = Sh
	goto hb
qO:
	aoU = m.G10
	if tZ == aoU {
		aoV = m.G10
		aoW = *(*int32)(unsafe.Add(a, uint32(aoV)+44))
		aoX = m.T0[aoW].(func(*base.Module, int32) int32)(m, bs)
		a = m.M
		na = aoX
		goto hc
	}
	aoY = m.G1
	aoZ = *(*int32)(unsafe.Add(a, uint32(aoY)+uint32(_consts[31])))
	ao0 = m.Env.PyObject_Format(m, bs, aoZ)
	a = m.M
	na = ao0
	goto hc
qP:
	ao1 = *(*int32)(unsafe.Add(a, uint32(bs)))
	nb = na
	t0 = ao1
	goto hb
qN:
	Sm = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < Sm {
		goto hd
	}
	Sn = Sm + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = Sn
	if Sn != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
hd:
	So = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < So {
		goto he
	}
	Sp = So + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = Sp
	if Sp != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
he:
	Sq = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < Sq {
		goto hf
	}
	Sr = Sq + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = Sr
	if Sr != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
hf:
	ao9 = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	apa = m.G12
	if ao9 == apa {
		goto qQ
	}
	d7 = bq
	ne = -2147483646
	nf = gF
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = gf
	apb = *(*int32)(unsafe.Add(a, uint32(b)+272))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = apb
	apc = m.G61
	apd = *(*int32)(unsafe.Add(a, uint32(apc)))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = apd
	Sw = m.G1
	ape = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ape
	eU = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[121])))
	if eU != 0 {
		goto qR
	}
	SF = d7
	SG = gf
qS:
	t7 = 0
	nh = SF
	ni = tU
	nj = c1
	nk = t7
	nl = t7
	nm = t7
	nn = SG
	goto bR
qQ:
	t4 = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = t4
	iA = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	Ss = *(*int32)(unsafe.Add(a, uint32(t4)))
	if 1073741823 < Ss {
		goto qT
	}
	*(*int32)(unsafe.Add(a, uint32(t4))) = Ss + 1
qT:
	St = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < St {
		goto qU
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = St + 1
qU:
	t5 = 3
	t6 = b + 192
	Su = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Su {
		d7 = iA
		ne = t5
		nf = t6
		goto bU
	}
	Sv = Su + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Sv
	if Sv != 0 {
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
	SH = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < SH {
		a1 = a4
		bt = d1
		a2 = cW
		a3 = d3
		goto i
	}
	SI = SH + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = SI
	if SI != 0 {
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
	Sx = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < Sx {
		goto qW
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = Sx + 1
qW:
	ng = m.Env.PyObject_Vectorcall(m, d7, nf, ne, eU)
	a = m.M
	apf = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Fn5387(m, apf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = 0
	Sy = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < Sy {
		goto hg
	}
	Sz = Sy + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = Sz
	if Sz != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
hg:
	SA = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < SA {
		goto hh
	}
	SB = SA + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = SB
	if SB != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
hh:
	SC = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < SC {
		goto hi
	}
	SD = SC + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = SD
	if SD != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
hi:
	if ng != 0 {
		goto qV
	}
	SE = 0
	SF = SE
	SG = SE
	goto qS
ql:
	apj = m.Env.PyObject_GetAttr(m, c2, SS)
	a = m.M
	eV = apj
	goto qm
qn:
	apk = m.Env.PySet_Add(m, cW, eV)
	a = m.M
	if apk != 0 {
		SU = 0
		iH = SU
		iI = eS
		iJ = SU
		iK = eV
		iL = c2
		goto q
	}
	SV = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < SV {
		cZ = c2
		c0 = np
		goto bP
	}
	SW = SV + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = SW
	if SW != 0 {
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
	Fn5443(m, TB, ue, ue)
	a = m.M
	uf = *(*int32)(unsafe.Add(a, uint32(b)+284))
	TG = *(*int32)(unsafe.Add(a, uint32(uf)))
	if 1073741823 < TG {
		goto hj
	}
	TH = TG + -1
	*(*int32)(unsafe.Add(a, uint32(uf))) = TH
	if TH != 0 {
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
	Tr = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < Tr {
		Ts = iP
		goto qY
	}
	*(*int32)(unsafe.Add(a, uint32(iP))) = Tr + 1
	aps = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Ts = aps
qY:
	apt = m.Env.PyObject_Vectorcall(m, d8, nt, ns, Ts)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = apt
	Fn5387(m, gh)
	a = m.M
	Tt = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < Tt {
		goto hk
	}
	Tu = Tt + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = Tu
	if Tu != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
hk:
	ud = *(*int32)(unsafe.Add(a, uint32(b)+272))
	Tv = *(*int32)(unsafe.Add(a, uint32(ud)))
	if 1073741823 < Tv {
		goto hl
	}
	Tw = Tv + -1
	*(*int32)(unsafe.Add(a, uint32(ud))) = Tw
	if Tw != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, ud)
	a = m.M
hl:
	Tx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = Tx
	Ty = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < Ty {
		goto hm
	}
	Tz = Ty + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = Tz
	if Tz != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
hm:
	TA = 0
	TB = *(*int32)(unsafe.Add(a, uint32(b)+284))
	if TB != 0 {
		goto qX
	}
	TC = TA
	TD = Tx
	TE = TA
	goto k0
kD:
	Vi = 125320
	goto kE
hT:
	nU = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = nU
	if nU == 0 {
		e1 = 0
		X8 = e1
		X9 = 316
		Ya = t
		Yb = e1
		Yc = e1
		Yd = e1
		Ye = e1
		Yf = e1
		Yg = e1
		goto h5
	}
	apD = *(*int32)(unsafe.Add(a, uint32(nU)))
	wc = nU
	wd = apD
	goto hV
hX:
	XM = 0
	XN = m.Env.PyObject_IsTrue(m, gz)
	a = m.M
	if !(XM <= XN) {
		X1 = 316
		X2 = XM
		goto h3
	}
	apJ = *(*int32)(unsafe.Add(a, uint32(b)+284))
	nV = apJ
	XO = base.B2i32(XN == 0)
	goto hY
h0:
	ap3 = m.T0[nW].(func(*base.Module, int32, int32, int32) int32)(m, g, b+192, 1)
	a = m.M
	bE = ap3
	goto f
hn:
	n0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = n0
	X4 = n0
	X5 = 317
	X6 = n0
	X7 = n0
	goto h4
bV:
	XW = m.G1
	nZ = *(*int32)(unsafe.Add(a, uint32(XW)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = cs
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	wf = *(*int32)(unsafe.Add(a, uint32(nZ)+4))
	apY = *(*int32)(unsafe.Add(a, uint32(XW)+uint32(_consts[123])))
	if wf != apY {
		goto qZ
	}
	XX = 24
q0:
	XY = *(*int32)(unsafe.Add(a, uint32(nZ+XX)))
	if XY == 0 {
		goto ho
	}
	ap1 = m.T0[XY].(func(*base.Module, int32, int32, int32, int32) int32)(m, nZ, w8, -2147483646, 0)
	a = m.M
	bE = ap1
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
	XR = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < XR {
		goto q1
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = XR + 1
q1:
	*(*int32)(unsafe.Add(a, uint32(e2)+16)) = cs
	XS = m.G1
	XT = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[11])))
	apV = int32(*(*uint8)(unsafe.Add(a, uint32(XS)+uint32(_consts[12]))))
	if apV&2 == 0 {
		goto q2
	}
	apW = m.T0[XT].(func(*base.Module, int32, int32, int32) int32)(m, g, e2, 0)
	a = m.M
	nY = apW
q3:
	XU = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < XU {
		bE = nY
		goto f
	}
	XV = XU + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = XV
	if XV != 0 {
		bE = nY
		goto f
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
	bE = nY
	goto f
hZ:
	apO = m.G1
	apP = *(*int32)(unsafe.Add(a, uint32(apO)+uint32(_consts[122])))
	if apP != 0 {
		goto bV
	}
	apQ = Fn5565(m)
	a = m.M
	if apQ < 0 {
		goto hn
	}
	apR = m.G1
	apS = *(*int32)(unsafe.Add(a, uint32(apR)+uint32(_consts[11])))
	if apS == 0 {
		goto bV
	}
	apT = m.G1
	apU = *(*int32)(unsafe.Add(a, uint32(apT)+uint32(_consts[12])))
	we = apU
	goto aN
h1:
	apN = m.T0[nW].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, b+192, 1, 0)
	a = m.M
	bE = apN
	goto f
q2:
	apX = m.T0[XT].(func(*base.Module, int32, int32) int32)(m, g, e2)
	a = m.M
	nY = apX
	goto q3
ho:
	ap2 = m.Env.PyObject_VectorcallDict(m, nZ, w8, int32(-2147483646), int32(0))
	a = m.M
	bE = ap2
	goto f
qZ:
	apZ = int32(*(*uint8)(unsafe.Add(a, uint32(wf)+85)))
	if apZ&8 == 0 {
		goto ho
	}
	ap0 = *(*int32)(unsafe.Add(a, uint32(wf)+28))
	XX = ap0
	goto q0
h2:
	XZ = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < XZ {
		goto hp
	}
	X0 = XZ + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = X0
	if X0 != 0 {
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
func Fn9911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bT = *(*int32)(unsafe.Add(a, uint32(gt+1043908+gu<<2)+uint32(_consts[126])))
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
	Fn9657(m, nv+75602, T, nv+2429)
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
	sK = Fn9667(m)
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
	mK = 27635
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = mJ + mK
	sL = m.G9
	sM = *(*int32)(unsafe.Add(a, uint32(sL)))
	sN = m.Env.PyErr_Format(m, sM, mJ+53039, b+32)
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
	pA = m.G12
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
	hV = Fn9643(m, b8, hT, hU)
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
	d = Fn9647(m, bU+915444, gI, n9, l, oa, ob, oc)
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
	od = m.G16
	oe = m.G1
	gK = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[135])))
	if gJ == od {
		goto b1
	}
	of = m.G35
	if gJ != of {
		goto b2
	}
b1:
	og = Fn9790(m, l1, gK)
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
	o8 = m.G16
	o9 = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[135])))
	if hy == o8 {
		goto b6
	}
	pa = m.G35
	if hy != pa {
		goto b7
	}
b6:
	pb = Fn9790(m, q, hz)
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
	bH = Fn9640(m, ow, b+48, 1, ff, ff)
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
	ol = m.G10
	if fd == ol {
		goto j
	}
	om = m.G26
	if fd != om {
		goto ci
	}
	if Z != bW {
		goto j
	}
	bX = 1
	goto k
ci:
	on = m.G27
	if fd != on {
		goto j
	}
	if Z != bW {
		goto cf
	}
	bX = 1
	goto k
cg:
	oo = m.G18
	if aP == oo {
		goto ax
	}
	op = m.G17
	if aP == op {
		goto ax
	}
	oq = m.G5
	if aP != oq {
		goto cj
	}
ax:
	or = m.G18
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
	s = Fn9912(m, d, l1)
	a = m.M
	if s != 0 {
		goto ca
	}
	gS = gR
	gT = 3139
	goto b5
cb:
	he = *(*int32)(unsafe.Add(a, uint32(s)+4))
	oN = m.G16
	oO = m.G1
	hf = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[135])))
	if he == oN {
		goto cl
	}
	oP = m.G35
	if he != oP {
		goto cm
	}
cl:
	oQ = Fn9790(m, s, hf)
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
	t = Fn9641(m, bH, oz)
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
	oB = m.G16
	oC = m.G1
	gZ = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[139])))
	if gY == oB {
		goto cq
	}
	oD = m.G35
	if gY != oD {
		goto cr
	}
cq:
	oE = Fn9790(m, l1, gZ)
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
	oI = m.G12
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
	b1 = Fn9643(m, a7, dI, dJ)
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
	Fn9698(m, b1, hb, hb)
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
	oY = m.G18
	if aR == oY {
		goto aE
	}
	oZ = m.G17
	if aR == oZ {
		goto aE
	}
	o0 = m.G5
	if aR != o0 {
		goto cB
	}
aE:
	o1 = m.G18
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
	oV = m.G10
	if fi == oV {
		goto l
	}
	oW = m.G26
	if fi != oW {
		goto cD
	}
	if z != b2 {
		goto l
	}
	b3 = 1
	goto m
cD:
	oX = m.G27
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
	pj = m.G18
	if aT == pj {
		goto aL
	}
	pk = m.G17
	if aT == pk {
		goto aL
	}
	pl = m.G5
	if aT != pl {
		goto cL
	}
aL:
	pm = m.G18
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
	pg = m.G10
	if fl == pg {
		goto n
	}
	ph = m.G26
	if fl != ph {
		goto cN
	}
	if A != b4 {
		goto n
	}
	b5 = 0
	goto o
cN:
	pi = m.G27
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
	pr = m.G22
	ps = *(*int32)(unsafe.Add(a, uint32(pr)))
	pt = m.Env.PyErr_GivenExceptionMatches(m, hI, ps)
	a = m.M
	if pt == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cO:
	hJ = Fn9660(m, fn)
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
	pB = m.G16
	pC = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[146])))
	if h4 == pB {
		goto cR
	}
	pD = m.G35
	if h4 != pD {
		goto cS
	}
cR:
	pE = Fn9790(m, c, h5)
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
	pG = m.G14
	if h6 == pG {
		goto cV
	}
	pH = m.G13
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
	pL = m.G14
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
	pN = m.G25
	pO = *(*int32)(unsafe.Add(a, uint32(pN)))
	pP = Fn9687(m, ij, pO)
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
	Fn9629(m, c)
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
	Fn9629(m, c)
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
	Fn9629(m, c)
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
	Fn9629(m, c)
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
	qv = m.G22
	qw = *(*int32)(unsafe.Add(a, uint32(qv)))
	qx = m.Env.PyErr_GivenExceptionMatches(m, iR, qw)
	a = m.M
	if qx == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dy:
	iS = Fn9660(m, fx)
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
	Fn9629(m, c)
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
	Fn9629(m, c)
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
	Fn9629(m, c)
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
	qP = m.G12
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
	Fn9629(m, bN)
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
	qV = m.G13
	if fA == qV {
		goto dR
	}
	qW = m.G14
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
	qZ = m.G9
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)))
	q1 = m.Env.PyErr_Format(m, q0, qY+124945, b)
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
	j4 = 27635
dZ:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j3 + j4
	q4 = m.G9
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	q6 = m.Env.PyErr_Format(m, q5, j3+53039, b+16)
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
	j4 = 125320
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
	rb = Fn9853(m, ra)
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
	ri = m.G22
	rj = *(*int32)(unsafe.Add(a, uint32(ri)))
	rk = m.Env.PyErr_GivenExceptionMatches(m, kg, rj)
	a = m.M
	if rk == 0 {
		goto ar
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d0:
	kh = Fn9660(m, fE)
	a = m.M
	if kh == 0 {
		goto ar
	}
	at = kh
	goto aS
c6:
	rn = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ro = m.G12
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
	p = Fn9643(m, ci, ks, kr)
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
	ru = m.G18
	if y == ru {
		goto bg
	}
	rv = m.G17
	if y == rv {
		goto bg
	}
	rw = m.G5
	if y != rw {
		goto eb
	}
bg:
	rx = m.G18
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
	rA = m.G16
	rB = m.G1
	kO = *(*int32)(unsafe.Add(a, uint32(rB)+uint32(_consts[135])))
	if kN == rA {
		goto ef
	}
	rC = m.G35
	if kN != rC {
		goto eg
	}
ef:
	rD = Fn9790(m, j, kO)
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
	k = Fn9912(m, d, j)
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
	rJ = m.G10
	if fK == rJ {
		goto v
	}
	rK = m.G26
	if fK != rK {
		goto en
	}
	if H != cj {
		goto v
	}
	ck = 1
	goto w
en:
	rL = m.G27
	if fK != rL {
		goto v
	}
	if H != cj {
		goto el
	}
	ck = 1
	goto w
em:
	rN = m.G18
	if aZ == rN {
		goto bl
	}
	rO = m.G17
	if aZ == rO {
		goto bl
	}
	rP = m.G5
	if aZ != rP {
		goto eo
	}
bl:
	rQ = m.G18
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
	Fn9698(m, co, fW, fW)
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
	av = Fn9642(m, si)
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
	rX = m.G22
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
	k3 = Fn9660(m, fN)
	a = m.M
	if k3 == 0 {
		lw = r1
		goto bs
	}
	au = k3
	goto bq
ev:
	r5 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	r6 = m.G12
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
	ap = Fn9643(m, cn, lf, le)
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
	sk = m.G27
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
	bR = Fn9783(m, b+48, 3, sz+56, lA<<25>>31+int32(uint32(lA)>>2)&7)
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
	sl = m.G26
	if fS != sl {
		goto eF
	}
	sm = m.G26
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
	sp = m.G10
	if fS == sp {
		sq = m.G10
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
	sC = m.G12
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
	Fn9629(m, ed)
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
	mK = 125320
	goto bU
}
