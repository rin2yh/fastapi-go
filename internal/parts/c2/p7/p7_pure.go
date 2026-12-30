//go:build !arm64 && !amd64

package p7

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p6"
	"unsafe"
)

func Fn7519(m *base.Module, l0 int32) int32 {
	a := m.M
	var V1, b, V2, pW, V3, V4, V5, pX, pY, l9, ma, pZ, p0, p1, p2, p3 int32
	var p4, nm, V6, V7, V8, V9, nn, p5, no, p6, Wa, p7, np, Wb, nq, Wc int32
	var p8, nr, p9, qa, ns, qb, qc, nt, bz, iE, qd, qe, nu, Wd, We, gc int32
	var mb, eK, Wf, Wg, qf, qg, Wh, qh, qi, nv, iF, Wi, Wj, nw, mc, nx int32
	var ny, md, me, nz, nA, mf, nB, Wk, Wl, qj, qk, mg, Wm, mh, ql, qm int32
	var Wn, qn, qo, nC, mi, qp, Wo, qq, qr, nD, nE, qs, qt, qu, qv, qw int32
	var nF, gd, Wp, Wq, Wr, qx, ge, Ws, qy, Wt, qz, Wu, qA, Wv, qB, Ww int32
	var qC, Wx, Wy, qD, iG, qE, qF, qG, qH, Wz, WA, qI, WB, WC, nG, WD int32
	var qJ, WE, WF, WG, nH, WH, WI, WJ, WK, nI, WL, WM, qK, WN, WO, WP int32
	var WQ, WR, WS, WT, WU, WV, WW, WX, WY, WZ, W0, am, W1, W2, W3, mj int32
	var gf, qL, qM, W4, W5, W6, qN, qO, iH, W7, W8, gg, qP, W9, Xa, Xb int32
	var qQ, qR, iI, Xc, Xd, gh, qS, Xe, Xf, Xg, qT, qU, iJ, Xh, Xi, gi int32
	var qV, Xj, Xk, Xl, qW, qX, nJ, Xm, Xn, nK, Xo, ch, qY, qZ, mk, q0 int32
	var gj, q1, Xp, Xq, Xr, q2, q3, gk, Xs, Xt, Xu, dm, q4, q5, q6, q7 int32
	var Xv, q8, nL, eL, Xw, q9, gl, Xx, Xy, Xz, dn, ra, rb, rc, rd, re int32
	var XA, nM, XB, eM, XC, XD, gm, rf, XE, XF, XG, do, rg, rh, ri, rj int32
	var rk, XH, nN, XI, eN, XJ, rl, gn, XK, XL, XM, dp, rm, rn, ro, rp int32
	var rq, XN, nO, XO, eO, XP, rr, gp, XQ, XR, XS, dq, rs, rt, ru, rv int32
	var ci, XT, XU, XV, XW, XX, XY, XZ, X0, X1, X2, rw, gq, cO, X3, X4 int32
	var X5, X6, X7, X8, X9, Ya, Yb, nP, rx, gr, Yc, Yd, Ye, ry, rz, rA int32
	var rB, rC, rD, Yf, nQ, Yg, eP, Yh, rE, gs, Yi, Yj, Yk, dr, rF, rG int32
	var rH, rI, iK, Yl, Ym, gt, rJ, Yn, Yo, Yp, rK, rL, iL, Yq, Yr, gu int32
	var rM, Ys, Yt, Yu, rN, rO, nR, Yv, Yw, nS, Yx, cj, rP, rQ, ml, rR int32
	var gv, rS, Yy, Yz, YA, rT, rU, gw, YB, YC, YD, ds, rV, rW, rX, rY int32
	var gx, YE, YF, YG, YH, YI, nT, YJ, a1, iM, rZ, r0, r1, r2, ck, r3 int32
	var gy, r4, YK, YL, YM, r5, r6, gz, r7, YN, YO, YP, r8, r9, gA, sa int32
	var YQ, YR, YS, sb, sc, gB, sd, YT, YU, YV, se, sf, gC, YW, YX, YY int32
	var dt, sg, sh, si, sj, sk, YZ, nU, Y0, eQ, Y1, sl, gD, Y2, Y3, Y4 int32
	var du, sm, sn, so, sp, gE, Y5, Y6, Y7, Y8, Y9, nV, Za, a2, iN, sq int32
	var sr, ss, st, cl, su, gF, sv, Zb, Zc, Zd, sw, sx, gG, sy, Ze, Zf int32
	var Zg, sz, sA, gH, sB, Zh, Zi, Zj, sC, sD, gI, sE, Zk, Zl, Zm, sF int32
	var sG, gJ, Zn, Zo, Zp, dv, sH, sI, sJ, sK, nW, Zq, Zr, sL, Zs, eR int32
	var sM, Zt, sN, gK, Zu, Zv, Zw, dw, sO, sP, sQ, sR, dx, Zx, Zy, Zz int32
	var ZA, ZB, ZC, ZD, ZE, gL, gM, ZF, ZG, ZH, ZI, ZJ, ZK, nX, sS, gN int32
	var ZL, ZM, ZN, sT, sU, sV, sW, sX, mm, ZO, ZP, ZQ, ZR, cm, sY, sZ int32
	var mn, s0, gO, s1, ZS, ZT, ZU, s2, s3, gP, ZV, ZW, ZX, dy, s4, s5 int32
	var s6, s7, mo, ZY, ZZ, Z0, bA, nY, s8, s9, gQ, ta, gR, tb, Z1, Z2 int32
	var Z3, tc, td, gS, te, Z4, Z5, Z6, tf, tg, gT, Z7, Z8, Z9, dz, th int32
	var ti, tj, tk, nZ, aaa, aab, tl, aac, eS, tm, aad, tn, gU, aae, aaf, aag int32
	var dA, to, tp, tq, tr, mp, aah, aai, aaj, aak, cn, ts, tt, mq, tu, gV int32
	var tv, aal, aam, aan, tw, tx, gW, aao, aap, aaq, dB, ty, tz, tA, tB, n0 int32
	var aar, aas, tC, aat, eT, tD, aau, tE, gX, aav, aaw, aax, dC, tF, tG, tH int32
	var tI, n1, aay, aaz, tJ, aaA, eU, tK, aaB, tL, gY, aaC, aaD, aaE, dD, tM int32
	var tN, tO, tP, aaF, aaG, co, aaH, aaI, aaJ, aaK, tQ, tR, tS, tT, tU, n2 int32
	var aaL, aaM, tV, aaN, eV, tW, aaO, tX, gZ, aaP, aaQ, aaR, dE, tY, tZ, t0 int32
	var t1, n3, aaS, aaT, t2, aaU, eW, t3, aaV, t4, g0, aaW, aaX, aaY, dF, t5 int32
	var t6, t7, t8, n4, aaZ, aa0, aa1, aa2, aa3, aa4, g1, n5, t9, aa5, aa6, aa7 int32
	var ua, ub, aa8, aa9, dG, aba, uc, abb, ud, abc, abd, eX, ue, uf, ug, abe int32
	var abf, abg, uh, ui, uj, g2, abh, abi, g3, uk, abj, abk, abl, ul, um, abm int32
	var abn, dH, abo, un, abp, uo, abq, abr, dI, up, uq, ur, abs, abt, g4, g5 int32
	var eY, us, ut, uu, uv, uw, ux, abu, abv, abw, uy, uz, abx, aby, g6, uA int32
	var uB, abz, abA, abB, uC, uD, uE, abC, abD, g7, a7, uF, uG, uH, L, uI int32
	var uJ, ai, N, uK, abE, abF, abG, abH, Q, n6, uL, abI, abJ, P, abK, abL int32
	var uM, uN, w, uO, abM, abN, abO, uP, abP, abQ, abR, uQ, abS, abT, abU, uR int32
	var abV, abW, abX, uS, abY, abZ, ab0, uT, ab1, ab2, ab3, uU, ab4, ab5, ab6, uV int32
	var ab7, ab8, ab9, uW, aca, acb, acc, uX, acd, ace, acf, uY, acg, ach, aci, uZ int32
	var acj, ack, acl, u0, acm, acn, aco, u1, acp, acq, acr, u2, acs, act, acu, u3 int32
	var acv, acw, acx, u4, acy, acz, acA, u5, acB, acC, acD, u6, acE, acF, acG, u7 int32
	var acH, acI, acJ, u8, acK, acL, acM, u9, acN, acO, acP, va, acQ, acR, acS, vb int32
	var acT, acU, acV, vc, acW, acX, acY, vd, acZ, ac0, ac1, ve, ac2, ac3, ac4, vf int32
	var ac5, ac6, ac7, vg, ac8, ac9, ada, vh, adb, adc, add, vi, ade, adf, adg, vj int32
	var adh, adi, adj, vk, adk, adl, adm, vl, adn, ado, adp, vm, adq, adr, ads, vn int32
	var adt, adu, adv, adw, adx, ady, vo, adz, adA, vp, vq, vr, adB, adC, eZ, adD int32
	var vs, adE, adF, adG, iO, vt, vu, vv, vw, vx, vy, vz, vA, vB, vC, adH int32
	var adI, g8, vD, a3, vE, vF, vG, a9, e0, vH, vI, bu, g9, n7, dJ, adJ int32
	var adK, adL, adM, bW, vJ, vK, adN, bx, ha, adO, adP, vL, vM, cp, vN, adQ int32
	var adR, adS, vO, adT, adU, adV, vP, adW, adX, adY, adZ, ad0, ad1, vQ, ad2, ad3 int32
	var vR, vS, vT, ad4, ad5, vU, e1, ad6, vV, ad7, ad8, ad9, iP, vW, vX, vY int32
	var vZ, v0, v1, v2, v3, v4, v5, aea, aeb, dK, aec, v6, aed, v7, aee, aef int32
	var e2, v8, v9, wa, wb, ba, hb, wc, wd, we, d, e3, wf, wg, wh, e int32
	var wi, wj, wk, wl, mr, n8, wm, aeg, aeh, c, iQ, aei, aej, wn, wo, aC int32
	var n9, wp, aek, ael, aem, wq, aen, aeo, aep, wr, aeq, aer, aes, ws, aet, aeu int32
	var aev, wt, aew, aex, aey, wu, aez, aeA, aeB, wv, aeC, aeD, aeE, ww, aeF, aeG int32
	var aeH, wx, aeI, aeJ, aeK, wy, aeL, aeM, aeN, wz, aeO, aeP, aeQ, wA, aeR, aeS int32
	var aeT, wB, aeU, aeV, aeW, wC, aeX, aeY, aeZ, wD, ae0, ae1, ae2, wE, ae3, ae4 int32
	var ae5, wF, ae6, ae7, ae8, wG, ae9, afa, afb, wH, afc, afd, afe, wI, aff, afg int32
	var afh, wJ, afi, afj, afk, wK, afl, afm, afn, wL, afo, afp, afq, wM, afr, afs int32
	var aft, afu, afv, afw, wN, afx, afy, wO, wP, wQ, afz, afA, wR, wS, wT, afB int32
	var afC, wU, iR, wV, K, afD, afE, dL, afF, wW, afG, wX, afH, afI, e4, ms int32
	var wY, wZ, afJ, afK, afL, iS, w0, w1, afM, afN, dM, afO, w2, afP, w3, afQ int32
	var afR, e5, iT, w4, w5, afS, afT, afU, iU, w6, w7, afV, afW, dN, afX, w8 int32
	var afY, w9, afZ, af0, e6, iV, xa, xb, af1, af2, af3, iW, xc, xd, af4, af5 int32
	var dO, af6, xe, af7, xf, af8, af9, e7, iX, xg, xh, aga, agb, agc, iY, xi int32
	var xj, agd, age, dP, agf, xk, agg, xl, agh, agi, e8, iZ, xm, xn, agj, agk int32
	var agl, i0, xo, xp, agm, agn, dQ, ago, xq, agp, xr, agq, agr, e9, i1, xs int32
	var xt, ags, agt, agu, i2, xu, xv, agv, agw, dR, agx, xw, agy, xx, agz, agA int32
	var fa, i3, xy, xz, agB, agC, agD, i4, xA, xB, agE, agF, dS, agG, xC, agH int32
	var xD, agI, agJ, fb, i5, xE, xF, agK, agL, agM, i6, xG, xH, agN, agO, agP int32
	var agQ, agR, agS, dT, agT, xI, agU, xJ, agV, agW, fc, i7, xK, xL, agX, agY int32
	var agZ, i8, xM, xN, ag0, ag1, ag2, ag3, ag4, ag5, ag6, ag7, ag8, ag9, aha, ahb int32
	var ahc, ahd, ahe, ahf, ahg, ahh, dU, ahi, xO, ahj, xP, ahk, ahl, fd, i9, xQ int32
	var xR, ahm, ahn, aho, ja, xS, xT, ahp, ahq, ahr, xU, ahs, aht, xV, xW, xX int32
	var xY, au, u, oa, xZ, ahu, ahv, ahw, x0, ahx, ahy, ahz, x1, ahA, ahB, ahC int32
	var x2, ahD, ahE, ahF, x3, ahG, ahH, ahI, x4, ahJ, ahK, ahL, x5, ahM, ahN, ahO int32
	var x6, ahP, ahQ, ahR, x7, ahS, ahT, ahU, x8, ahV, ahW, ahX, x9, ahY, ahZ, ah0 int32
	var ya, ah1, ah2, ah3, yb, ah4, ah5, ah6, yc, ah7, ah8, ah9, yd, aia, aib, aic int32
	var ye, aid, aie, aif, yf, aig, aih, aii, yg, aij, aik, ail, yh, aim, ain, aio int32
	var yi, aip, aiq, air, yj, ais, ait, aiu, yk, aiv, aiw, aix, yl, aiy, aiz, aiA int32
	var ym, aiB, aiC, aiD, yn, aiE, aiF, aiG, yo, aiH, aiI, aiJ, yp, aiK, aiL, aiM int32
	var yq, aiN, aiO, aiP, yr, aiQ, aiR, aiS, ys, aiT, aiU, aiV, yt, aiW, aiX, aiY int32
	var yu, aiZ, ai0, ai1, yv, ai2, ai3, ai4, yw, ai5, ai6, ai7, yx, ai8, ai9, aja int32
	var yy, ajb, ajc, ajd, yz, aje, ajf, ajg, yA, ajh, aji, ajj, yB, ajk, ajl, ajm int32
	var jb, ob, ajn, ajo, ajp, ajq, O, ajr, oc, ajs, ajt, yC, mt, aju, ajv, yD int32
	var ajw, ajx, ajy, yE, ajz, ajA, ajB, yF, ajC, ajD, ajE, yG, ajF, ajG, ajH, yH int32
	var ajI, ajJ, ajK, yI, ajL, ajM, ajN, yJ, ajO, ajP, ajQ, yK, ajR, ajS, ajT, yL int32
	var ajU, ajV, ajW, yM, ajX, ajY, ajZ, yN, aj0, aj1, aj2, yO, aj3, aj4, aj5, yP int32
	var aj6, aj7, aj8, yQ, aj9, aka, akb, yR, akc, akd, ake, yS, akf, akg, akh, yT int32
	var aki, akj, akk, yU, akl, akm, akn, yV, ako, akp, akq, yW, akr, aks, akt, yX int32
	var aku, akv, akw, yY, akx, aky, akz, yZ, akA, akB, akC, y0, akD, akE, akF, y1 int32
	var akG, akH, akI, y2, akJ, akK, akL, y3, akM, akN, akO, y4, akP, akQ, akR, y5 int32
	var akS, akT, akU, y6, akV, akW, akX, y7, akY, akZ, ak0, y8, ak1, ak2, ak3, y9 int32
	var ak4, ak5, ak6, za, ak7, ak8, ak9, zb, ala, alb, alc, zc, ald, ale, alf, zd int32
	var alg, alh, jc, ali, alj, alk, ze, all, alm, zf, hc, zg, zh, dV, bw, zi int32
	var aln, alo, alp, zj, alq, alr, als, zk, alt, alu, alv, jd, alw, zl, alx, aly int32
	var alz, bX, alA, od, alB, alC, zm, zn, alD, alE, zo, zp, alF, alG, je, zq int32
	var alH, alI, fe, zr, zs, alJ, alK, alL, zt, alM, alN, zu, hd, zv, zw, jf int32
	var cq, zx, alO, alP, alQ, zy, alR, alS, alT, zz, alU, alV, alW, jg, alX, zA int32
	var alY, alZ, al0, bY, al1, al2, al3, zB, zC, al4, al5, dW, al6, zD, al7, zE int32
	var al8, al9, oe, of, zF, zG, ama, amb, jh, zH, amc, amd, ff, zI, zJ, ame int32
	var amf, amg, zK, amh, ami, zL, he, zM, zN, ji, bB, zO, amj, amk, aml, zP int32
	var amm, amn, amo, zQ, amp, amq, amr, zR, ams, amt, amu, jj, amv, zS, amw, amx int32
	var amy, bZ, amz, amA, amB, zT, zU, amC, amD, dX, amE, zV, amF, zW, amG, amH int32
	var og, mu, zX, zY, amI, amJ, jk, zZ, amK, amL, fg, z0, z1, amM, amN, amO int32
	var z2, amP, amQ, z3, hf, z4, z5, mv, cr, z6, amR, amS, amT, z7, amU, amV int32
	var amW, z8, amX, amY, amZ, jl, am0, z9, am1, am2, am3, dY, am4, jm, fh, oh int32
	var Aa, Ab, am5, am6, am7, Ac, am8, am9, Ad, hg, Ae, Af, jn, ana, anb, dZ int32
	var anc, Ag, and, Ah, ane, anf, fi, Ai, Aj, Ak, oi, ang, Al, anh, fj, Am int32
	var d0, An, Ao, Ap, Aq, Ar, cs, mw, As, ani, anj, ank, At, anl, anm, ann int32
	var Au, ano, anp, anq, jo, anr, Av, ans, ant, anu, fk, anv, jp, Aw, anw, anx int32
	var jq, Ax, Ay, Az, fl, AA, AB, AC, AD, anz, anA, anB, AE, anC, anD, AF int32
	var hh, AG, AH, mx, cP, AI, anE, anF, anG, AJ, anH, anI, anJ, jr, anK, AK int32
	var anL, anM, anN, fm, anO, js, AL, anP, anQ, fn, AM, AN, anR, anS, anT, AO int32
	var anU, anV, AP, hi, AQ, AR, my, cQ, AS, anW, anX, anY, AT, anZ, an0, an1 int32
	var jt, an2, AU, an3, an4, an5, fo, an6, ju, AV, an7, an8, fp, AW, AX, an9 int32
	var aoa, aob, AY, aoc, aod, AZ, hj, A0, A1, mz, d1, A2, aoe, aof, aog, jv int32
	var oj, aoh, aoi, aoj, aok, fq, aol, jw, A3, aom, aon, fr, A4, A5, aoo, aop int32
	var aoq, A6, aor, aos, A7, hk, A8, A9, mA, d2, Ba, aot, aou, aov, jx, ok int32
	var aow, aox, aoy, aoz, fs, aoA, jy, Bb, aoB, aoC, ft, Bc, Bd, aoD, aoE, aoF int32
	var Be, aoG, aoH, Bf, hl, Bg, Bh, mB, aoI, aoJ, hm, cR, Bi, aoK, aoL, aoM int32
	var aoN, b5, Bj, aoO, aoP, aoQ, Bk, aoR, aoS, aoT, Bl, aoU, aoV, aoW, jz, ol int32
	var aoX, aoY, aoZ, ao0, d3, ao1, Bm, Bn, Bo, Bp, Bq, Br, Bs, fu, Bt, Bu int32
	var Bv, Bw, ao2, ao3, ao4, Bx, ao5, ao6, By, hn, Bz, BA, jA, ao7, ao8, fv int32
	var cS, BB, ao9, apa, apb, apc, ct, BC, apd, ape, apf, BD, apg, aph, api, jB int32
	var om, apj, apk, apl, apm, d4, apn, BE, BF, BG, BH, BI, BJ, BK, fw, BL int32
	var BM, BN, BO, apo, app, apq, BP, apr, aps, BQ, ho, BR, BS, on, cu, apt int32
	var apu, apv, apw, apx, apy, apz, apA, b6, BT, apB, apC, apD, BU, apE, apF, apG int32
	var BV, apH, apI, apJ, jC, oo, apK, apL, apM, apN, cv, apO, BW, BX, BY, BZ int32
	var B0, B1, apP, apQ, apR, B2, apS, apT, B3, B4, B5, op, d5, B6, apU, apV int32
	var apW, jD, oq, apX, apY, apZ, ap0, cT, ap1, jE, ap2, ap3, ap4, B7, ap5, ap6 int32
	var B8, B9, Ca, Cb, or, d6, Cc, ap7, ap8, ap9, jF, os, aqa, aqb, aqc, aqd int32
	var cU, aqe, jG, aqf, aqg, aqh, Cd, aqi, aqj, Ce, Cf, Cg, ot, b7, Ch, aqk int32
	var aql, aqm, Ci, aqn, aqo, aqp, Cj, aqq, aqr, aqs, Ck, aqt, aqu, aqv, jH, ou int32
	var aqw, aqx, aqy, aqz, cw, aqA, aqB, ov, Cl, jI, aqC, aqD, aqE, Cm, aqF, aqG int32
	var Cn, Co, Cp, Cq, ow, d7, Cr, aqH, aqI, aqJ, jJ, ox, aqK, aqL, aqM, aqN int32
	var cV, aqO, jK, aqP, aqQ, aqR, Cs, aqS, aqT, Ct, Cu, Cv, oy, d8, Cw, aqU int32
	var aqV, aqW, jL, oz, aqX, aqY, aqZ, aq0, cW, aq1, jM, aq2, aq3, aq4, Cx, aq5 int32
	var aq6, Cy, Cz, CA, CB, oA, d9, CC, aq7, aq8, aq9, jN, oB, ara, arb, arc int32
	var ard, cX, are, jO, arf, arg, arh, CD, ari, arj, CE, CF, CG, ark, arl, cY int32
	var arm, arn, aro, jP, CH, hp, CI, CJ, CK, arp, arq, arr, CL, CM, CN, CO int32
	var CP, CQ, CR, CS, CT, CU, ars, art, hq, bb, CV, CW, CX, mC, bC, hr int32
	var CY, CZ, cx, hs, oC, C0, C1, aru, arv, cZ, arw, arx, C2, C3, C4, ary int32
	var arz, fx, jQ, arA, C5, C6, arB, arC, arD, C7, C8, C9, Da, Db, Dc, Dd int32
	var De, aD, arE, arF, arG, arH, arI, arJ, arK, arL, arM, arN, arO, arP, arQ, arR int32
	var arS, arT, arU, arV, arW, arX, arY, arZ, ar0, ar1, ar2, ar3, ar4, ar5, ar6, ar7 int32
	var ar8, ar9, asa, asb, asc, asd, ase, asf, asg, ash, asi, asj, ask, asl, asm, asn int32
	var aso, asp, asq, asr, ass, ast, asu, asv, asw, asx, asy, asz, asA, asB, asC, asD int32
	var asE, asF, asG, asH, asI, asJ, asK, asL, asM, asN, asO, asP, asQ, asR, asS, asT int32
	var asU, asV, asW, asX, asY, asZ, Df, Dg, as0, as1, as2, Dh, Di, Dj, as3, as4 int32
	var jR, Dk, as5, as6, ht, Dl, Dm, Dn, Do, as7, as8, as9, Dp, Dq, ata, atb int32
	var cy, R, Dr, Ds, atc, atd, ate, Dt, Du, atf, atg, ath, Dv, Dw, ati, atj int32
	var atk, Dx, Dy, atl, atm, atn, Dz, DA, ato, atp, atq, DB, DC, atr, ats, att int32
	var DD, DE, atu, atv, atw, DF, DG, atx, aty, atz, DH, DI, atA, atB, atC, DJ int32
	var DK, atD, atE, atF, DL, DM, atG, atH, atI, DN, DO, atJ, atK, atL, DP, DQ int32
	var atM, atN, atO, DR, DS, atP, atQ, atR, DT, DU, atS, atT, atU, DV, DW, atV int32
	var atW, atX, DX, DY, atY, atZ, at0, DZ, D0, at1, at2, at3, D1, D2, at4, at5 int32
	var at6, D3, D4, at7, at8, at9, D5, D6, aua, aub, auc, D7, D8, aud, aue, auf int32
	var D9, aug, auh, aui, Ea, auj, auk, aul, Eb, aum, aun, auo, Ec, aup, auq, aur int32
	var Ed, aus, aut, auu, Ee, auv, auw, aux, Ef, auy, auz, auA, Eg, auB, auC, auD int32
	var Eh, auE, auF, auG, Ei, auH, auI, auJ, Ej, auK, auL, auM, Ek, auN, auO, auP int32
	var El, auQ, auR, auS, Em, auT, auU, auV, En, auW, auX, auY, jS, oD, auZ, au0 int32
	var au1, au2, Z, au3, oE, au4, au5, Eo, Ep, au6, au7, Eq, au8, au9, ava, Er int32
	var avb, avc, avd, Es, ave, avf, avg, Et, avh, avi, avj, Eu, avk, avl, avm, Ev int32
	var avn, avo, avp, Ew, avq, avr, avs, Ex, avt, avu, avv, Ey, avw, avx, avy, Ez int32
	var avz, avA, avB, EA, avC, avD, avE, EB, avF, avG, avH, EC, avI, avJ, avK, ED int32
	var avL, avM, avN, EE, avO, avP, avQ, EF, avR, avS, avT, EG, avU, avV, avW, EH int32
	var avX, avY, avZ, EI, av0, av1, av2, EJ, av3, av4, av5, EK, av6, av7, av8, EL int32
	var av9, awa, awb, EM, awc, awd, awe, EN, awf, awg, awh, EO, awi, awj, awk, EP int32
	var awl, awm, awn, EQ, awo, awp, awq, ER, awr, aws, awt, ES, awu, awv, aww, ET int32
	var awx, awy, awz, EU, awA, awB, awC, EV, awD, awE, awF, EW, awG, awH, awI, EX int32
	var awJ, awK, jT, EY, hu, EZ, E0, E1, E2, E3, E4, awL, awM, awN, E5, E6 int32
	var awO, awP, c0, E7, S, E8, E9, awQ, awR, awS, Fa, awT, awU, awV, Fb, awW int32
	var awX, awY, Fc, awZ, aw0, aw1, Fd, aw2, aw3, aw4, Fe, aw5, aw6, aw7, Ff, aw8 int32
	var aw9, axa, Fg, axb, axc, axd, Fh, axe, axf, axg, Fi, axh, axi, axj, Fj, axk int32
	var axl, axm, Fk, axn, axo, axp, Fl, axq, axr, axs, Fm, axt, axu, axv, Fn, axw int32
	var axx, axy, Fo, axz, axA, axB, Fp, axC, axD, axE, Fq, axF, axG, axH, Fr, axI int32
	var axJ, axK, Fs, axL, axM, axN, Ft, axO, axP, axQ, Fu, axR, axS, axT, Fv, axU int32
	var axV, axW, Fw, axX, axY, axZ, Fx, ax0, ax1, ax2, Fy, ax3, ax4, ax5, Fz, ax6 int32
	var ax7, ax8, FA, ax9, aya, ayb, FB, ayc, ayd, aye, FC, ayf, ayg, ayh, FD, ayi int32
	var ayj, ayk, FE, ayl, aym, ayn, FF, ayo, ayp, ayq, FG, ayr, ays, ayt, FH, ayu int32
	var ayv, ayw, FI, ayx, ayy, ayz, FJ, ayA, ayB, ayC, jU, oF, ayD, ayE, ayF, ayG int32
	var ac, ayH, oG, ayI, ayJ, FK, ayK, ayL, FL, ayM, ayN, ayO, FM, ayP, ayQ, ayR int32
	var FN, ayS, ayT, ayU, FO, ayV, ayW, ayX, FP, ayY, ayZ, ay0, FQ, ay1, ay2, ay3 int32
	var FR, ay4, ay5, ay6, FS, ay7, ay8, ay9, FT, aza, azb, azc, FU, azd, aze, azf int32
	var FV, azg, azh, azi, FW, azj, azk, azl, FX, azm, azn, azo, FY, azp, azq, azr int32
	var FZ, azs, azt, azu, F0, azv, azw, azx, F1, azy, azz, azA, F2, azB, azC, azD int32
	var F3, azE, azF, azG, F4, azH, azI, azJ, F5, azK, azL, azM, F6, azN, azO, azP int32
	var F7, azQ, azR, azS, F8, azT, azU, azV, F9, azW, azX, azY, Ga, azZ, az0, az1 int32
	var Gb, az2, az3, az4, Gc, az5, az6, az7, Gd, az8, az9, aAa, Ge, aAb, aAc, aAd int32
	var Gf, aAe, aAf, aAg, Gg, aAh, aAi, aAj, Gh, aAk, aAl, jV, Gi, hv, Gj, Gk int32
	var Gl, Gm, Gn, Go, aAm, aAn, aAo, Gp, Gq, aAp, aAq, T, an, g, jW, Gr int32
	var aAr, aAs, aAt, Gs, aAu, aAv, aAw, Gt, aAx, aAy, aAz, Gu, aAA, aAB, aAC, Gv int32
	var aAD, aAE, aAF, Gw, aAG, aAH, aAI, Gx, aAJ, aAK, aAL, Gy, aAM, aAN, aAO, Gz int32
	var aAP, aAQ, aAR, GA, aAS, aAT, aAU, GB, aAV, aAW, aAX, GC, aAY, aAZ, aA0, GD int32
	var aA1, aA2, aA3, GE, aA4, aA5, aA6, GF, aA7, aA8, aA9, GG, aBa, aBb, aBc, GH int32
	var aBd, aBe, aBf, GI, aBg, aBh, aBi, GJ, aBj, aBk, aBl, GK, aBm, aBn, aBo, GL int32
	var aBp, aBq, aBr, GM, aBs, aBt, aBu, GN, aBv, aBw, aBx, GO, aBy, aBz, aBA, GP int32
	var aBB, aBC, aBD, GQ, aBE, aBF, aBG, GR, aBH, aBI, aBJ, GS, aBK, aBL, aBM, GT int32
	var aBN, aBO, aBP, GU, aBQ, aBR, aBS, GV, aBT, aBU, aBV, GW, aBW, aBX, aBY, GX int32
	var aBZ, aB0, aB1, GY, aB2, aB3, aB4, GZ, aB5, aB6, aB7, G4, aB8, aB9, aCa, Ha int32
	var aCb, aCc, aCd, jX, oH, aCe, aCf, aCg, aCh, ad, aCi, oI, aCj, aCk, Hb, Hc int32
	var aCl, aCm, Hd, aCn, aCo, aCp, He, aCq, aCr, aCs, Hf, aCt, aCu, aCv, Hg, aCw int32
	var aCx, aCy, Hh, aCz, aCA, aCB, Hi, aCC, aCD, aCE, Hj, aCF, aCG, aCH, Hk, aCI int32
	var aCJ, aCK, Hl, aCL, aCM, aCN, Hm, aCO, aCP, aCQ, Hn, aCR, aCS, aCT, Ho, aCU int32
	var aCV, aCW, Hp, aCX, aCY, aCZ, Hq, aC0, aC1, aC2, Hr, aC3, aC4, aC5, Hs, aC6 int32
	var aC7, aC8, Ht, aC9, aDa, aDb, Hu, aDc, aDd, aDe, Hv, aDf, aDg, aDh, Hw, aDi int32
	var aDj, aDk, Hx, aDl, aDm, aDn, Hy, aDo, aDp, aDq, Hz, aDr, aDs, aDt, HA, aDu int32
	var aDv, aDw, HB, aDx, aDy, aDz, HC, aDA, aDB, aDC, HD, aDD, aDE, aDF, HE, aDG int32
	var aDH, aDI, HF, aDJ, aDK, aDL, HG, aDM, aDN, aDO, HH, aDP, aDQ, aDR, HI, aDS int32
	var aDT, aDU, HJ, aDV, aDW, jY, HK, hw, HL, HM, HN, HO, HP, HQ, aDX, aDY int32
	var aDZ, HR, HS, aD0, aD1, ea, aa, HT, aD2, aD3, aD4, HU, aD5, aD6, aD7, HV int32
	var aD8, aD9, aEa, HW, aEb, aEc, aEd, HX, aEe, aEf, aEg, HY, aEh, aEi, aEj, HZ int32
	var aEk, aEl, aEm, H0, aEn, aEo, aEp, H1, aEq, aEr, aEs, H2, aEt, aEu, aEv, H3 int32
	var aEw, aEx, aEy, H4, aEz, aEA, aEB, H5, aEC, aED, aEE, H6, aEF, aEG, aEH, H7 int32
	var aEI, aEJ, aEK, H8, aEL, aEM, aEN, H9, aEO, aEP, aEQ, Ia, aER, aES, aET, Ib int32
	var aEU, aEV, aEW, Ic, aEX, aEY, aEZ, Id, aE0, aE1, aE2, Ie, aE3, aE4, aE5, If int32
	var aE6, aE7, aE8, Ig, aE9, aFa, aFb, Ih, aFc, aFd, aFe, Ii, aFf, aFg, aFh, Ij int32
	var aFi, aFj, aFk, Ik, aFl, aFm, aFn, Il, aFo, aFp, aFq, Im, aFr, aFs, aFt, In int32
	var aFu, aFv, aFw, Io, aFx, aFy, aFz, Ip, aFA, aFB, aFC, Iq, aFD, aFE, aFF, Ir int32
	var aFG, aFH, aFI, Is, aFJ, aFK, aFL, It, aFM, aFN, aFO, jZ, oJ, aFP, aFQ, aFR int32
	var aFS, aj, aFT, aFU, aFV, Iu, aFW, aFX, Iv, aFY, aFZ, aF0, Iw, aF1, aF2, aF3 int32
	var Ix, aF4, aF5, aF6, Iy, aF7, aF8, aF9, Iz, aGa, aGb, aGc, IA, aGd, aGe, aGf int32
	var IB, aGg, aGh, aGi, IC, aGj, aGk, aGl, ID, aGm, aGn, aGo, IE, aGp, aGq, aGr int32
	var IF, aGs, aGt, aGu, IG, aGv, aGw, aGx, IH, aGy, aGz, aGA, II, aGB, aGC, aGD int32
	var IJ, aGE, aGF, aGG, IK, aGH, aGI, aGJ, IL, aGK, aGL, aGM, IM, aGN, aGO, aGP int32
	var IN, aGQ, aGR, aGS, IO, aGT, aGU, aGV, IP, aGW, aGX, aGY, IQ, aGZ, aG0, aG1 int32
	var IR, aG2, aG3, aG4, IS, aG5, aG6, aG7, IT, aG8, aG9, aHa, IU, aHb, aHc, aHd int32
	var IV, aHe, aHf, aHg, IW, aHh, aHi, aHj, IX, aHk, aHl, aHm, IY, aHn, aHo, aHp int32
	var IZ, aHq, aHr, aHs, I0, aHt, aHu, aHv, I1, aHw, aHx, j0, I2, hx, I3, I4 int32
	var I5, I6, I7, I8, aHy, aHz, aHA, I9, Ja, aHB, aHC, eb, ab, Jb, aHD, aHE int32
	var aHF, Jc, aHG, aHH, aHI, Jd, aHJ, aHK, aHL, Je, aHM, aHN, aHO, Jf, aHP, aHQ int32
	var aHR, Jg, aHS, aHT, aHU, Jh, aHV, aHW, aHX, Ji, aHY, aHZ, aH0, Jj, aH1, aH2 int32
	var aH3, Jk, aH4, aH5, aH6, Jl, aH7, aH8, aH9, Jm, aIa, aIb, aIc, Jn, aId, aIe int32
	var aIf, Jo, aIg, aIh, aIi, Jp, aIj, aIk, aIl, Jq, aIm, aIn, aIo, Jr, aIp, aIq int32
	var aIr, Js, aIs, aIt, aIu, Jt, aIv, aIw, aIx, Ju, aIy, aIz, aIA, Jv, aIB, aIC int32
	var aID, Jw, aIE, aIF, aIG, Jx, aIH, aII, aIJ, Jy, aIK, aIL, aIM, Jz, aIN, aIO int32
	var aIP, JA, aIQ, aIR, aIS, JB, aIT, aIU, aIV, JC, aIW, aIX, aIY, JD, aIZ, aI0 int32
	var aI1, JE, aI2, aI3, aI4, JF, aI5, aI6, aI7, JG, aI8, aI9, aJa, JH, aJb, aJc int32
	var aJd, JI, aJe, aJf, aJg, JJ, aJh, aJi, aJj, JK, aJk, aJl, aJm, JL, aJn, aJo int32
	var aJp, j1, oK, aJq, aJr, aJs, aJt, ae, aJu, JM, aJv, aJw, JN, aJx, aJy, JO int32
	var aJz, aJA, aJB, JP, aJC, aJD, aJE, JQ, aJF, aJG, aJH, JR, aJI, aJJ, aJK, JS int32
	var aJL, aJM, aJN, JT, aJO, aJP, aJQ, JU, aJR, aJS, aJT, JV, aJU, aJV, aJW, JW int32
	var aJX, aJY, aJZ, JX, aJ0, aJ1, aJ2, JY, aJ3, aJ4, aJ5, JZ, aJ6, aJ7, aJ8, J0 int32
	var aJ9, aKa, aKb, J1, aKc, aKd, aKe, J2, aKf, aKg, aKh, J3, aKi, aKj, aKk, J4 int32
	var aKl, aKm, aKn, J5, aKo, aKp, aKq, J6, aKr, aKs, aKt, J7, aKu, aKv, aKw, J8 int32
	var aKx, aKy, aKz, J9, aKA, aKB, aKC, Ka, aKD, aKE, aKF, Kb, aKG, aKH, aKI, Kc int32
	var aKJ, aKK, aKL, Kd, aKM, aKN, aKO, Ke, aKP, aKQ, aKR, Kf, aKS, aKT, aKU, Kg int32
	var aKV, aKW, aKX, Kh, aKY, aKZ, aK0, Ki, aK1, aK2, aK3, Kj, aK4, aK5, aK6, Kk int32
	var aK7, aK8, aK9, Kl, aLa, aLb, j2, Km, hy, Kn, Ko, Kp, Kq, Kr, Ks, aLc int32
	var aLd, aLe, fy, Kt, Ku, aLf, aLg, fz, af, Kv, aLh, aLi, aLj, Kw, aLk, aLl int32
	var aLm, Kx, aLn, aLo, aLp, Ky, aLq, aLr, aLs, Kz, aLt, aLu, aLv, KA, aLw, aLx int32
	var aLy, KB, aLz, aLA, aLB, KC, aLC, aLD, aLE, KD, aLF, aLG, aLH, KE, aLI, aLJ int32
	var aLK, KF, aLL, aLM, aLN, KG, aLO, aLP, aLQ, KH, aLR, aLS, aLT, KI, aLU, aLV int32
	var aLW, KJ, aLX, aLY, aLZ, KK, aL0, aL1, aL2, KL, aL3, aL4, aL5, KM, aL6, aL7 int32
	var aL8, KN, aL9, aMa, aMb, KO, aMc, aMd, aMe, KP, aMf, aMg, aMh, KQ, aMi, aMj int32
	var aMk, KR, aMl, aMm, aMn, KS, aMo, aMp, aMq, KT, aMr, aMs, aMt, KU, aMu, aMv int32
	var aMw, KV, aMx, aMy, aMz, KW, aMA, aMB, aMC, KX, aMD, aME, aMF, KY, aMG, aMH int32
	var aMI, KZ, aMJ, aMK, aML, K0, aMM, aMN, aMO, K1, aMP, aMQ, aMR, K2, aMS, aMT int32
	var aMU, K3, aMV, aMW, aMX, K4, aMY, aMZ, aM0, j3, oL, aM1, aM2, aM3, aM4, ag int32
	var aM5, K5, aM6, aM7, K6, aM8, aM9, K7, aNa, aNb, aNc, K8, aNd, aNe, aNf, K9 int32
	var aNg, aNh, aNi, La, aNj, aNk, aNl, Lb, aNm, aNn, aNo, Lc, aNp, aNq, aNr, Ld int32
	var aNs, aNt, aNu, Le, aNv, aNw, aNx, Lf, aNy, aNz, aNA, Lg, aNB, aNC, aND, Lh int32
	var aNE, aNF, aNG, Li, aNH, aNI, aNJ, Lj, aNK, aNL, aNM, Lk, aNN, aNO, aNP, Ll int32
	var aNQ, aNR, aNS, Lm, aNT, aNU, aNV, Ln, aNW, aNX, aNY, Lo, aNZ, aN0, aN1, Lp int32
	var aN2, aN3, aN4, Lq, aN5, aN6, aN7, Lr, aN8, aN9, aOa, Ls, aOb, aOc, aOd, Lt int32
	var aOe, aOf, aOg, Lu, aOh, aOi, aOj, Lv, aOk, aOl, aOm, Lw, aOn, aOo, aOp, Lx int32
	var aOq, aOr, aOs, Ly, aOt, aOu, aOv, Lz, aOw, aOx, aOy, LA, aOz, aOA, aOB, LB int32
	var aOC, aOD, aOE, LC, aOF, aOG, aOH, LD, aOI, aOJ, aOK, LE, aOL, aOM, j4, LF int32
	var hz, LG, LH, LI, LJ, LK, LL, aON, aOO, aOP, fA, LM, LN, v, LO, aOQ int32
	var aOR, aOS, LP, aOT, aOU, aOV, LQ, aOW, aOX, aOY, LR, aOZ, aO0, aO1, LS, aO2 int32
	var aO3, aO4, LT, aO5, aO6, aO7, LU, aO8, aO9, aPa, LV, aPb, aPc, aPd, LW, aPe int32
	var aPf, aPg, LX, aPh, aPi, aPj, LY, aPk, aPl, aPm, LZ, aPn, aPo, aPp, L0, aPq int32
	var aPr, aPs, L3, aPt, aPu, aPv, L5, aPw, aPx, aPy, L7, aPz, aPA, aPB, Ma, aPC int32
	var aPD, aPE, Mb, aPF, aPG, aPH, Mc, aPI, aPJ, aPK, Md, aPL, aPM, aPN, Me, aPO int32
	var aPP, aPQ, Mf, aPR, aPS, aPT, Mg, aPU, aPV, aPW, Mh, aPX, aPY, aPZ, Mi, aP0 int32
	var aP1, aP2, Mj, aP3, aP4, aP5, Mk, aP6, aP7, aP8, Ml, aP9, aQa, aQb, Mm, aQc int32
	var aQd, aQe, Mn, aQf, aQg, aQh, Mo, aQi, aQj, aQk, Mp, aQl, aQm, aQn, Mq, aQo int32
	var aQp, aQq, Mr, aQr, aQs, aQt, Ms, aQu, aQv, aQw, Mt, aQx, aQy, aQz, Mu, aQA int32
	var aQB, aQC, Mv, aQD, aQE, aQF, j5, oM, aQG, aQH, aQI, aQJ, h, aQK, av, aQL int32
	var aQM, Mw, mD, aQN, aQO, Mx, hA, aQP, aQQ, aQR, My, hB, aQS, aQT, aQU, Mz int32
	var hC, aQV, aQW, aQX, MA, hD, aQY, aQZ, aQ0, MB, hE, aQ1, aQ2, aQ3, MC, hF int32
	var aQ4, aQ5, aQ6, MD, hG, aQ7, aQ8, aQ9, ME, hH, aRa, aRb, aRc, MF, hI, aRd int32
	var aRe, aRf, MG, hJ, aRg, aRh, aRi, MH, hK, aRj, aRk, aRl, MI, hL, aRm, aRn int32
	var aRo, MJ, hM, aRp, aRq, aRr, MK, hN, aRs, aRt, aRu, ML, hO, aRv, aRw, aRx int32
	var MM, hP, aRy, aRz, aRA, MN, hQ, aRB, aRC, aRD, MO, hR, aRE, aRF, aRG, MP int32
	var hS, aRH, aRI, aRJ, MQ, hT, aRK, aRL, aRM, MR, hU, aRN, aRO, aRP, MS, hV int32
	var aRQ, aRR, aRS, MT, hW, aRT, aRU, aRV, MU, hX, aRW, aRX, aRY, MV, hY, aRZ int32
	var aR0, aR1, MW, hZ, aR2, aR3, aR4, MX, h0, aR5, aR6, aR7, MY, h1, aR8, aR9 int32
	var aSa, MZ, h2, aSb, aSc, aSd, M0, h3, aSe, aSf, aSg, M1, h4, aSh, aSi, aSj int32
	var M2, h5, aSk, aSl, aSm, M3, h6, aSn, aSo, aSp, M4, h7, aSq, aSr, aSs, M5 int32
	var h8, aSt, aSu, aSv, M6, h9, aSw, aSx, j6, M7, aSy, aSz, aSA, M8, M9, Na int32
	var aSB, aSC, ec, aSD, Nb, aSE, Nc, aSF, aSG, fB, Nd, Ne, aSH, aSI, j7, Nf int32
	var ed, Ng, Nh, Ni, Nj, aSJ, Nk, aSK, Nl, aSL, aSM, fC, Nm, Nn, ia, No int32
	var Np, Nq, aSN, aSO, aSP, Nr, Ns, aSQ, aSR, ee, aSS, Nt, aST, Nu, aSU, aSV int32
	var ib, Nv, Nw, Nx, aSW, aSX, mE, Ny, Nz, NA, NB, aSY, aSZ, ef, aS0, NC int32
	var aS1, ND, aS2, aS3, fD, NE, NF, NG, bv, ic, NH, NI, NJ, ah, oN, NK int32
	var NL, ak, NM, oO, NN, aS4, aS5, z, NO, NP, NQ, NR, NS, NT, NU, NV int32
	var NW, NX, NY, NZ, N0, N1, aS6, aS7, N2, N3, N4, aS8, aS9, N5, N6, N7 int32
	var aTa, aTb, N8, b0, N9, aTc, aTd, aTe, Oa, aTf, aTg, aTh, Ob, aTi, aTj, aTk int32
	var j8, oP, aTl, aTm, aTn, aTo, by, aTp, aTq, aTr, Oc, aTs, aTt, Od, aTu, aTv int32
	var j9, aTw, aTx, aTy, Oe, aTz, aTA, Of, Og, Oh, aTB, aTC, cz, aTD, aTE, aTF int32
	var aTG, Oi, Oj, Ok, Ol, c1, Om, aTH, aTI, aTJ, On, aTK, aTL, aTM, ka, oQ int32
	var aTN, aTO, aTP, aTQ, c2, aTR, kb, aTS, aTT, aTU, Oo, aTV, aTW, Op, Oq, Or int32
	var Os, cA, Ot, aTX, aTY, aTZ, Ou, aT0, aT1, aT2, Ov, aT3, aT4, aT5, kc, oR int32
	var aT6, aT7, aT8, aT9, c3, aUa, kd, aUb, aUc, aUd, Ow, aUe, aUf, Ox, Oy, Oz int32
	var eg, OA, aUg, aUh, aUi, ke, oS, aUj, aUk, aUl, aUm, fE, aUn, kf, OB, aUo int32
	var aUp, fF, OC, OD, aUq, aUr, aUs, OE, aUt, aUu, OF, OG, OH, aUv, aUw, fG int32
	var c4, OI, aUx, aUy, aUz, aUA, b8, OJ, aUB, aUC, aUD, OK, aUE, aUF, aUG, OL int32
	var aUH, aUI, aUJ, kg, oT, aUK, aUL, aUM, aUN, eh, aUO, OM, ON, OO, OP, OQ int32
	var OR, OS, fH, OT, OU, OV, OW, aUP, aUQ, aUR, OX, aUS, aUT, OY, OZ, O0 int32
	var aUU, aUV, fI, c5, id, aUW, aUX, aUY, aUZ, cB, O1, aU0, aU1, aU2, O2, aU3 int32
	var aU4, aU5, kh, oU, aU6, aU7, aU8, aU9, ei, aVa, O3, O4, O5, O6, O7, O8 int32
	var O9, fJ, Pa, Pb, Pc, Pd, aVb, aVc, aVd, Pe, aVe, aVf, Pf, Pg, Ph, b9 int32
	var aVg, aVh, aVi, aVj, aVk, aVl, aVm, aVn, ca, Pi, aVo, aVp, aVq, Pj, aVr, aVs int32
	var aVt, Pk, aVu, aVv, aVw, ki, oV, aVx, aVy, aVz, aVA, cC, aVB, Pl, Pm, Pn int32
	var Po, Pp, Pq, aVC, aVD, aVE, Pr, aVF, aVG, Ps, mF, Pt, Pu, c6, Pv, aVH int32
	var aVI, aVJ, Pw, aVK, aVL, aVM, kj, oW, aVN, aVO, aVP, aVQ, c7, aVR, kk, aVS int32
	var aVT, aVU, Px, aVV, aVW, Py, ie, Pz, PA, ej, PB, aVX, aVY, aVZ, kl, oX int32
	var aV0, aV1, aV2, aV3, c8, aV4, km, aV5, aV6, aV7, PC, aV8, aV9, PD, mG, PE int32
	var PF, aWa, aWb, fK, aWc, PG, aWd, aWe, aWf, mH, PH, PI, PJ, PK, PL, PM int32
	var PN, PO, aWg, aWh, cD, b1, PP, aWi, aWj, aWk, aWl, bD, PQ, PR, aWm, aWn int32
	var aWo, mI, PS, aWp, aWq, aWr, PT, aWs, aWt, aWu, kn, PU, aWv, aWw, aWx, aWy int32
	var ek, ko, aWz, PV, PW, PX, PY, PZ, P0, P1, ig, P2, P3, P4, P5, P6 int32
	var aWA, aWB, aWC, P7, P8, aWD, aWE, fL, c9, aWF, aWG, aWH, aWI, cb, P9, aWJ int32
	var aWK, aWL, Qa, aWM, aWN, aWO, Qb, aWP, aWQ, aWR, kp, oY, aWS, aWT, aWU, aWV int32
	var el, aWW, Qc, Qd, Qe, Qf, Qg, Qh, Qi, ih, Qj, Qk, Ql, Qm, Qn, aWX int32
	var aWY, aWZ, Qo, Qp, aW0, aW1, da, cc, mJ, aW2, aW3, aW4, aW5, cd, Qq, aW6 int32
	var aW7, aW8, Qr, aW9, aXa, aXb, kq, Qs, aXc, aXd, aXe, aXf, em, kr, aXg, Qt int32
	var Qu, Qv, Qw, Qx, Qy, Qz, ii, QA, QB, QC, QD, QE, aXh, aXi, aXj, QF int32
	var QG, b2, QH, aXk, aXl, aXm, QI, aXn, aXo, aXp, QJ, aXq, aXr, aXs, QK, aXt int32
	var aXu, aXv, ks, oZ, aXw, aXx, aXy, aXz, b3, aXA, aXB, aXC, QL, aXD, aXE, QM int32
	var QN, mK, aXF, aXG, kt, QO, aXH, aXI, aXJ, mL, QP, QQ, QR, mM, aXK, QS int32
	var aXL, aXM, al, aX, QT, aXN, aXO, aXP, QU, aXQ, aXR, aXS, QV, aXT, aXU, aXV int32
	var QW, aXW, aXX, aXY, QX, aXZ, aX0, aX1, QY, aX2, aX3, aX4, QZ, aX5, aX6, aX7 int32
	var Q0, aX8, aX9, aYa, Q1, aYb, aYc, aYd, Q2, aYe, aYf, aYg, Q3, aYh, aYi, aYj int32
	var Q4, aYk, aYl, aYm, Q5, aYn, aYo, aYp, aYq, aYr, aYs, Q6, aYt, aYu, Q7, Q8 int32
	var Q9, aYv, aYw, Ra, Rb, Rc, aYx, aYy, Rd, mN, en, mO, Re, aYz, aYA, aYB int32
	var ku, o0, aYC, aYD, aYE, aYF, db, aYG, kv, aYH, aYI, aYJ, Rf, aYK, aYL, Rg int32
	var Rh, ij, Ri, Rj, eo, Rk, aYM, aYN, aYO, kw, o1, aYP, aYQ, aYR, aYS, fM int32
	var aYT, kx, Rl, aYU, aYV, fN, Rm, Rn, aYW, aYX, aYY, Ro, aYZ, aY0, Rp, Rq int32
	var ik, Rr, Rs, cE, mP, Rt, aY1, aY2, aY3, Ru, aY4, aY5, aY6, Rv, aY7, aY8 int32
	var aY9, ky, o2, aZa, aZb, aZc, aZd, dc, aZe, kz, aZf, aZg, aZh, Rw, aZi, aZj int32
	var Rx, Ry, mQ, Rz, RA, cF, mR, RB, aZk, aZl, aZm, RC, aZn, aZo, aZp, RD int32
	var aZq, aZr, aZs, kA, o3, aZt, aZu, aZv, aZw, dd, aZx, kB, aZy, aZz, aZA, RE int32
	var aZB, aZC, RF, RG, il, RH, RI, RJ, aZD, aZE, aZF, RK, cG, aZG, o4, aZH int32
	var aZI, ep, aZJ, RL, aZK, RM, aZL, aZM, fO, mS, RN, RO, aZN, RP, aZO, fP int32
	var RQ, kC, RR, RS, RT, RU, RV, kD, RW, im, RX, RY, RZ, R0, aZP, aZQ int32
	var aZR, kE, R1, R2, R3, R4, R5, R6, de, R7, aZS, aZT, aZU, R8, aZV, aZW int32
	var aZX, kF, o5, aZY, aZZ, aZ0, aZ1, eq, aZ2, kG, R9, Sa, aZ3, aZ4, aZ5, fQ int32
	var Sb, Sc, Sd, aZ6, aZ7, kH, Se, aZ8, aZ9, in, Sf, Sg, Sh, Si, a0a, a0b int32
	var a0c, fR, Sj, Sk, a0d, a0e, io, df, o6, Sl, a0f, a0g, a0h, Sm, a0i, a0j int32
	var a0k, kI, o7, a0l, a0m, a0n, a0o, fS, a0p, kJ, Sn, ip, So, Sp, Sq, Sr int32
	var Ss, St, a0q, a0r, a0s, fT, Su, Sv, a0t, a0u, er, aY, Sw, a0v, a0w, a0x int32
	var Sx, a0y, a0z, a0A, Sy, a0B, a0C, a0D, Sz, a0E, a0F, a0G, SA, a0H, a0I, a0J int32
	var SB, a0K, a0L, a0M, SC, a0N, a0O, a0P, SD, a0Q, a0R, a0S, SE, a0T, a0U, a0V int32
	var SF, a0W, a0X, a0Y, SG, a0Z, a00, a01, SH, a02, a03, a04, kK, o8, a05, a06 int32
	var a07, a08, b4, a09, a1a, a1b, SI, o9, a1c, a1d, SJ, mT, a1e, a1f, kL, SK int32
	var iq, SL, SM, SN, SO, SP, SQ, a1g, a1h, a1i, fU, SR, SS, aR, ST, a1j int32
	var a1k, a1l, SU, a1m, a1n, a1o, SV, a1p, a1q, a1r, SW, a1s, a1t, a1u, SX, a1v int32
	var a1w, a1x, SY, a1y, a1z, a1A, SZ, a1B, a1C, a1D, S0, a1E, a1F, a1G, S1, a1H int32
	var a1I, a1J, S2, a1K, a1L, a1M, S3, a1N, a1O, a1P, S4, a1Q, a1R, a1S, S5, a1T int32
	var a1U, a1V, kM, S6, a1W, a1X, a1Y, a1Z, bE, pa, a10, a11, a12, S7, S8, S9 int32
	var Ta, Tb, kN, a13, a14, Tc, fV, a15, a16, kO, Td, a17, a18, a19, Te, Tf int32
	var ir, Tg, a2a, a2b, a2c, Th, Ti, es, mU, Tj, Tk, Tl, Tm, Tn, To, Tp int32
	var Tq, mV, pb, kP, fW, Tr, pc, Ts, Tt, Tu, mW, mX, mY, kQ, is, Tv int32
	var Tw, Tx, kR, kS, kT, it, mZ, kU, Ty, Tz, m0, TA, TB, TC, m1, TD int32
	var TE, et, TF, TG, TH, TI, iu, TJ, TK, TL, TM, TN, TO, TP, ax, TQ int32
	var ay, m2, dg, dh, pd, az, aB, aT, aU, aV, iv, aW, TR, TS, TT, TU int32
	var TV, TW, TX, TY, TZ, bF, T1, aA, m3, T2, T3, T4, T5, T6, T7, T8 int32
	var T9, a4, a5, a6, eu, aS, ev, Ua, Ub, Uc, Ud, m4, m5, m6, m7, m8 int32
	var Ue, Uf, Ug, Uh, Ui, pe, Uj, Uk, Ul, pf, Um, m9, Un, Uo, Up, Uq int32
	var iw, na, pg, ix, Ur, kV, ph, Us, nb, kW, pi, pj, pk, pl, pm, pn int32
	var bG, bH, bI, bJ, Ut, kX, kY, nc, a8, po, aw, nd, iy, iz, U, V int32
	var W, X, Y, Uu, kZ, Uv, Uw, Ux, Uy, Uz, UA, pp, pq, pr, ps, pt int32
	var pu, pv, UB, UC, UD, UE, UF, UG, UH, UI, pw, iA, ao, ap, aq, ar int32
	var as, at, k0, px, py, pz, pA, pB, iB, fX, pC, pD, pE, iC, di, dj int32
	var dk, UJ, UK, UL, UM, UN, UO, UP, UQ, UR, US, UT, UU, UV, UW, UX int32
	var UY, UZ, U0, U1, U2, U3, pF, pG, U4, ew, ex, ey, ez, U5, aL, aM int32
	var aN, aO, aP, aQ, ne, nf, ng, iD, U6, U7, U8, U9, Va, Vb, Vc, Vd int32
	var Ve, nh, aZ, a0, bK, bL, bM, bN, pH, aE, aF, aG, aH, aI, aJ, aK int32
	var Vf, Vg, Vh, Vi, Vj, Vk, Vl, Vm, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, Vn, ce, cf, cg, pI, pJ, pK, pL, pM, pN, pO, pP, fY, fZ, f0 int32
	var k1, k2, k3, k4, pQ, Vo, Vp, Vq, Vr, Vs, Vt, Vu, Vv, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, Vw, f, i, j, k, l, n, o, p, q int32
	var r, s, Vx, Vy, A, B, C, D, E, F, G, H, I, J, Vz, VA int32
	var k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk int32
	var ll, lm, ln, lo, lp, lq, VB, VC, lr, ls, lt, lu, lv, lw, lx, ly int32
	var lz, lA, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, VD, VE, lB, lC int32
	var lD, lE, lF, lG, lH, lI, lJ, f1, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var VF, VG, lK, lL, lM, lN, lO, lP, lQ, lR, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, VH, VI, lS, lT, lU, ga, lV, lW, lX, VJ, VK, cH, cI, cJ int32
	var cK, cL, cM, VL, VM, lY, lZ, l1, l2, l3, l4, l5, l6, l7, l8, VN int32
	var VO, ni, nj, gb, nk, VP, VQ, VR, a2d, a2e, a2f, pR, pS, VS, VT, VU int32
	var VV, cN, x, t, y, a2g, VW, a2h, a2i, pT, VX, nl, a2j, VY, VZ, a2k int32
	var a2l, a2m, a2n, dl, a2o, a2p, V0, pU, pV int32
	var a2q int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Wa, adD, ad6, ajr, alA, al1, amz, am4, anv, anO, an6, aol, aoA, ao1, apn, apO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ap1, aqe, aqA, aqO, aq1, are, arm, arA, au3, ayH, aCi, aFT, aJu, aM5, aQK, aTp
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aTR, aUa, aUn, aUO, aVa, aVB, aVR, aV4, aWc, aWz, aWW, aXg, aXA, aYG, aYT, aZe
	_, _, _, _, _, _ = aZx, aZG, aZ2, a0p, a09, a10
	V1 = m.G0
	b = V1 - 256
	m.G0 = b
	V2 = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(V2)+uint32(_consts[0])))
	if pW == 0 {
		goto gW
	}
	if pW != l0 {
		goto gX
	}
	pU = 0
	pV = b
bu:
	m.G0 = pV + 256
	return pU
gW:
	pX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < pX {
		goto gY
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = pX + 1
gY:
	pY = m.G1
	*(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[0]))) = l0
	l9 = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[1]))) = l9
	ma = 0
	if l9 == ma {
		cN = ma
		goto L
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(l9)))
	if 1073741823 < pZ {
		goto gZ
	}
	*(*int32)(unsafe.Add(a, uint32(l9))) = pZ + 1
gZ:
	p0 = m.G1
	p1 = m.Env.PyImport_AddModuleRef(m, p0+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[2]))) = p1
	if p1 == 0 {
		cN = ma
		goto L
	}
	p2 = m.G1
	p3 = m.Env.PyImport_AddModuleRef(m, p2+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[3]))) = p3
	if p3 == 0 {
		cN = ma
		goto L
	}
	p4 = 0
	nm = m.G1
	V6 = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[0])))
	V7 = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[2])))
	V8 = m.Env.PyObject_SetAttrString(m, V6, nm+93996, V7)
	a = m.M
	if V8 < p4 {
		cN = p4
		goto L
	}
	V9 = m.G7
	nn = *(*int32)(unsafe.Add(a, uint32(V9)))
	if nn&-65536 == 51314688 {
		goto g0
	}
	p5 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(nn) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(nn)>>(uint(p5)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	no = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = no + 26523
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = no + 53884
	p6 = b + 48
	Wa = m.Env.PyOS_snprintf(m, p6, int32(200), no+71310, b+p5)
	a = m.M
	p7 = 1
	np = 0
	Wb = m.Env.PyErr_WarnEx(m, np, p6, p7)
	a = m.M
	if Wb < np {
		x = p7
		t = b
		y = np
		goto b
	}
g0:
	nq = 0
	Wc = m.G1
	p8 = m.Env.PyTuple_New(m, nq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Wc)+uint32(_consts[4]))) = p8
	if p8 == nq {
		cN = nq
		goto L
	}
	nr = 0
	p9 = m.G1
	qa = m.Env.PyBytes_FromStringAndSize(m, p9+122704, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[5]))) = qa
	if qa == nr {
		cN = nr
		goto L
	}
	ns = 0
	qb = m.G1
	qc = m.Env.PyUnicode_FromStringAndSize(m, qb+122704, ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[6]))) = qc
	if qc == ns {
		cN = ns
		goto L
	}
	nt = 0
	bz = m.Env.PyBytes_FromStringAndSize(m, nt, int32(19169))
	a = m.M
	if bz == nt {
		x = 1
		t = b
		y = nt
		goto b
	}
	iE = bz + 16
	qd = 0
	qe = qd
	nu = qd
g1:
	Wd = m.G1
	We = int32(*(*uint8)(unsafe.Add(a, uint32(Wd+478432+nu))))
	gc = qe
	mb = We | 65280
	eK = nu + 1
g2:
	if mb&1 == 0 {
		goto g3
	}
	Wf = m.G1
	Wg = int32(*(*uint8)(unsafe.Add(a, uint32(Wf+478432+eK))))
	*(*uint8)(unsafe.Add(a, uint32(iE+gc))) = uint8(Wg)
	qf = 1
	md = gc + qf
	me = eK + qf
g4:
	if 19169 <= uint32(md) {
		goto g5
	}
	if mb&512 == 0 {
		qe = md
		nu = me
		goto g1
	}
	gc = md
	mb = int32(uint32(mb) >> 1)
	eK = me
	goto g2
gX:
	V3 = m.G1
	V4 = m.G6
	V5 = *(*int32)(unsafe.Add(a, uint32(V4)))
	m.Env.PyErr_SetString(m, V5, V3+118706)
	a = m.M
	pU = -1
	pV = b
	goto bu
N:
	a2o = m.G1
	a2p = *(*int32)(unsafe.Add(a, uint32(a2o)+uint32(_consts[0])))
	if a2p != 0 {
		goto g6
	}
	V0 = -1
g7:
	pU = V0
	pV = dl
	goto bu
b:
	a2g = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(a2g)+uint32(_consts[0])))
	if VW == 0 {
		goto g8
	}
	a2h = m.G1
	a2i = *(*int32)(unsafe.Add(a, uint32(a2h)+uint32(_consts[1])))
	if y^1|base.B2i32(a2i == 0) != 0 {
		nl = VW
		goto g9
	}
	pT = m.G1
	Fn7562(m, pT+26518, x, pT+2283)
	a = m.M
	VX = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[0])))
	if VX == 0 {
		dl = t
		goto N
	}
	nl = VX
g9:
	a2j = m.G1
	*(*int32)(unsafe.Add(a, uint32(a2j)+uint32(_consts[0]))) = 0
	VY = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < VY {
		dl = t
		goto N
	}
	VZ = VY + -1
	*(*int32)(unsafe.Add(a, uint32(nl))) = VZ
	if VZ != 0 {
		dl = t
		goto N
	}
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
	dl = t
	goto N
L:
	x = 1
	t = b
	y = cN
	goto b
g5:
	if me != 10153 {
		goto ha
	}
	nz = 0
	nA = nz
	mf = nz
	nB = nz
hb:
	Wk = m.G1
	Wl = int32(*(*uint16)(unsafe.Add(a, uint32(Wk+476480+mf))))
	qj = Wl & 4095
	qk = 0
	mg = m.Env.PyUnicode_DecodeUTF8(m, iE+nA, qj, qk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = mg
	if mg == qk {
		mh = mg
		goto bv
	}
	if uint32(nB) < 88 {
		mh = mg
		goto bv
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	Wm = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mh = Wm
bv:
	if mh != 0 {
		goto hc
	}
	ql = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ql {
		goto bw
	}
	qm = ql + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = qm
	if qm != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bw:
	cN = 0
	goto L
g3:
	qg = eK + 2
	Wh = m.G1
	qh = Wh + 478432 + eK
	qi = int32(*(*int8)(unsafe.Add(a, uint32(qh))))
	nv = qi & 255
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(qh+1))))
	if qi <= -1 {
		goto hd
	}
	nw = qg
	mc = iF
	nx = nv
bx:
	ny = mc + 3
	if ny == 0 {
		goto he
	}
	base.MemoryCopy(m, iE+gc, iE+(gc-(nx+mc))+-3, ny)
he:
	md = ny + gc
	me = nw
	goto g4
hd:
	if !(base.I32_extend8_s(iF) < 0) {
		nw = qg
		mc = iF & 31
		nx = iF<<2&384 + nv
		goto bx
	}
	Wi = m.G1
	Wj = int32(*(*uint8)(unsafe.Add(a, uint32(Wi+478432+eK+2))))
	nw = eK + 3
	mc = Wj
	nx = iF<<7&16256 + nv
	goto bx
by:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	x = VU
	t = b
	y = VV
	goto b
ha:
	a2d = m.G1
	a2e = m.G6
	a2f = *(*int32)(unsafe.Add(a, uint32(a2e)))
	m.Env.PyErr_SetString(m, a2f, a2d+70322)
	a = m.M
	pR = 0
	pS = 1
	VS = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < VS {
		x = pS
		t = b
		y = pR
		goto b
	}
	VT = VS + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = VT
	if VT != 0 {
		x = pS
		t = b
		y = pR
		goto b
	}
	VU = pS
	VV = pR
	goto by
hf:
	nC = qn
	mi = -176
hg:
	qp = m.G1
	Wo = int32(*(*uint16)(unsafe.Add(a, uint32(qp+478256+mi+176))))
	qq = Wo & 2047
	qr = m.Env.PyBytes_FromStringAndSize(m, iE+nC, qq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qp+968836+mi+2408))) = qr
	if qr != 0 {
		goto hh
	}
	nD = 0
	nE = 1
	qs = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < qs {
		x = nE
		t = b
		y = nD
		goto b
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = qt
	if qt == 0 {
		VU = nE
		VV = nD
		goto by
	}
	x = nE
	t = b
	y = nD
	goto b
hc:
	Wn = m.G1
	*(*int32)(unsafe.Add(a, uint32(Wn+968836+mf+464))) = mh
	qn = nA + qj
	qo = nB + 1
	if qo != 442 {
		nA = qn
		mf = mf + 4
		nB = qo
		goto hb
	}
	goto hf
hi:
	qv = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < qv {
		goto bz
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = qw
	if qw != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
bz:
	nF = 464
hj:
	gd = 0
	Wp = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(Wp+968836+nF)))
	Wr = m.Env.PyObject_Hash(m, Wq)
	a = m.M
	if Wr == -1 {
		cN = gd
		goto L
	}
	qx = nF + 4
	if qx != 2408 {
		nF = qx
		goto hj
	}
	ge = 1
	Ws = m.G1
	qy = m.Env.PyLong_FromLong(m, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ws)+uint32(_consts[7]))) = qy
	if qy == 0 {
		x = ge
		t = b
		y = gd
		goto b
	}
	Wt = m.G1
	qz = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Wt)+uint32(_consts[8]))) = qz
	if qz == 0 {
		x = ge
		t = b
		y = gd
		goto b
	}
	Wu = m.G1
	qA = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Wu)+uint32(_consts[9]))) = qA
	if qA == 0 {
		x = ge
		t = b
		y = gd
		goto b
	}
	Wv = m.G1
	qB = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[10]))) = qB
	if qB == 0 {
		x = ge
		t = b
		y = gd
		goto b
	}
	Ww = m.G1
	qC = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ww)+uint32(_consts[11]))) = qC
	if qC == 0 {
		x = ge
		t = b
		y = gd
		goto b
	}
	Wx = m.Env.PyErr_Occurred(m)
	a = m.M
	if Wx != 0 {
		goto y
	}
	Wy = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = Wy
	qD = 1
	iG = m.Env.PyTuple_Pack(m, qD, b)
	a = m.M
	if iG == 0 {
		goto hk
	}
	qE = m.G1
	qF = Fn7520(m, 0, qE+840112, iG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qE)+uint32(_consts[12]))) = qF
	qG = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < qG {
		qI = qF
		goto hl
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = qH
	if qH != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
hm:
	Wz = m.G1
	WA = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[12])))
	qI = WA
hl:
	if qI != 0 {
		goto bA
	}
hk:
	WB = m.Env.PyErr_Occurred(m)
	a = m.M
	if WB == 0 {
		goto bA
	}
	x = qD
	t = b
	y = 1
	goto b
hh:
	qu = mi + 4
	if qu != 0 {
		nC = nC + qq
		mi = qu
		goto hg
	}
	goto hi
y:
	VR = 1
	x = VR
	t = b
	y = VR
	goto b
bA:
	WC = m.Env.PyErr_Occurred(m)
	a = m.M
	if WC != 0 {
		goto y
	}
	nG = m.G1
	WD = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[12])))
	qJ = Fn7520(m, WD, nG+840200, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[13]))) = qJ
	if qJ != 0 {
		goto hn
	}
	WE = m.Env.PyErr_Occurred(m)
	a = m.M
	if WE != 0 {
		goto y
	}
hn:
	WF = m.G1
	WG = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[14])))
	if WG == 0 {
		goto ho
	}
	nH = m.G1
	WH = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[0])))
	WI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[15])))
	WJ = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[16])))
	WK = m.Env.PyObject_SetAttr(m, WH, WI, WJ)
	a = m.M
	if WK < 0 {
		goto y
	}
ho:
	nI = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if nI == 0 {
		goto y
	}
	WL = m.G1
	WM = m.Env.PyDict_GetItemString(m, nI, WL+26523)
	a = m.M
	if WM != 0 {
		goto hp
	}
	qK = m.G1
	WN = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[0])))
	WO = m.Env.PyDict_SetItemString(m, nI, qK+26523, WN)
	a = m.M
	if WO < 0 {
		goto y
	}
hp:
	WP = Fn7521(m)
	a = m.M
	if WP < 0 {
		goto y
	}
	WQ = Fn7522(m)
	a = m.M
	if WQ < 0 {
		goto y
	}
	WR = Fn7523(m)
	a = m.M
	if WR < 0 {
		goto y
	}
	WS = Fn7524(m)
	a = m.M
	if WS < 0 {
		goto y
	}
	WT = Fn7525(m)
	a = m.M
	if WT < 0 {
		goto y
	}
	WU = Fn7526(m)
	a = m.M
	if WU < 0 {
		goto y
	}
	WV = Fn7527(m)
	a = m.M
	if WV < 0 {
		goto y
	}
	WW = Fn7528(m)
	a = m.M
	if WW < 0 {
		goto y
	}
	WX = Fn7529(m)
	a = m.M
	if WX < 0 {
		goto y
	}
	WY = Fn7530(m)
	a = m.M
	if WY < 0 {
		goto y
	}
	WZ = Fn7531(m)
	a = m.M
	if WZ < 0 {
		goto y
	}
	W0 = Fn7532(m)
	a = m.M
	if W0 < 0 {
		goto y
	}
	am = 1
	W1 = Fn7533(m)
	a = m.M
	if W1 < 0 {
		cN = am
		goto L
	}
	W2 = m.G1
	W3 = *(*int32)(unsafe.Add(a, uint32(W2)+uint32(_consts[17])))
	mj = 0
	gf = Fn7534(m, W3, mj, mj, mj, mj)
	a = m.M
	if gf == 0 {
		x = 5
		t = b
		y = am
		goto b
	}
	qL = 0
	qM = m.G1
	W4 = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[1])))
	W5 = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[17])))
	W6 = m.Env.PyDict_SetItem(m, W4, W5, gf)
	a = m.M
	if qL <= W6 {
		goto hq
	}
	fY = gf
	fZ = qL
	f0 = 5
T:
	k1 = fY
	k2 = fZ
	k3 = 0
	k4 = f0
ac:
	pQ = 0
	Vo = k1
	Vp = k2
	Vq = pQ
	Vr = pQ
	Vs = k3
	Vt = pQ
	Vu = k4
hr:
	Vv = 0
	bl = Vo
	bm = Vp
	bn = Vq
	bo = Vr
	bp = Vv
	bq = Vs
	br = Vt
	bs = Vu
	bt = Vv
C:
	Vw = 0
	f = bl
	i = bm
	j = bn
	k = Vw
	l = bo
	n = bp
	o = bq
	p = br
	q = bs
	r = bt
	s = Vw
a:
	Vx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Vx {
		goto bB
	}
	Vy = Vx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Vy
	if Vy != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bB:
	if k == 0 {
		k5 = b
		k6 = am
		k7 = i
		k8 = j
		k9 = l
		la = n
		lb = o
		lc = p
		ld = q
		le = r
		lf = s
		goto at
	}
	A = i
	B = j
	C = k
	D = l
	E = n
	F = o
	G = p
	H = q
	I = r
	J = s
c:
	Vz = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Vz {
		k5 = b
		k6 = am
		k7 = A
		k8 = B
		k9 = D
		la = E
		lb = F
		lc = G
		ld = H
		le = I
		lf = J
		goto at
	}
	VA = Vz + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = VA
	if VA != 0 {
		k5 = b
		k6 = am
		k7 = A
		k8 = B
		k9 = D
		la = E
		lb = F
		lc = G
		ld = H
		le = I
		lf = J
		goto at
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k5 = b
	k6 = am
	k7 = A
	k8 = B
	k9 = D
	la = E
	lb = F
	lc = G
	ld = H
	le = I
	lf = J
at:
	if lf == 0 {
		lr = k5
		ls = k6
		lt = k7
		lu = k8
		lv = k9
		lw = la
		lx = lb
		ly = lc
		lz = ld
		lA = le
		goto au
	}
	lg = k5
	lh = k6
	li = k7
	lj = k8
	lk = k9
	ll = la
	lm = lb
	ln = lc
	lo = ld
	lp = le
	lq = lf
bC:
	VB = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < VB {
		lr = lg
		ls = lh
		lt = li
		lu = lj
		lv = lk
		lw = ll
		lx = lm
		ly = ln
		lz = lo
		lA = lp
		goto au
	}
	VC = VB + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = VC
	if VC != 0 {
		lr = lg
		ls = lh
		lt = li
		lu = lj
		lv = lk
		lw = ll
		lx = lm
		ly = ln
		lz = lo
		lA = lp
		goto au
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
	lr = lg
	ls = lh
	lt = li
	lu = lj
	lv = lk
	lw = ll
	lx = lm
	ly = ln
	lz = lo
	lA = lp
au:
	if lA == 0 {
		lB = lr
		lC = ls
		lD = lt
		lE = lu
		lF = lv
		lG = lw
		lH = lx
		lI = ly
		lJ = lz
		goto av
	}
	eA = lr
	eB = ls
	eC = lt
	eD = lu
	eE = lv
	eF = lw
	eG = lx
	eH = ly
	eI = lz
	eJ = lA
V:
	VD = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < VD {
		lB = eA
		lC = eB
		lD = eC
		lE = eD
		lF = eE
		lG = eF
		lH = eG
		lI = eH
		lJ = eI
		goto av
	}
	VE = VD + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = VE
	if VE != 0 {
		lB = eA
		lC = eB
		lD = eC
		lE = eD
		lF = eE
		lG = eF
		lH = eG
		lI = eH
		lJ = eI
		goto av
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
	lB = eA
	lC = eB
	lD = eC
	lE = eD
	lF = eE
	lG = eF
	lH = eG
	lI = eH
	lJ = eI
av:
	if lG == 0 {
		lK = lB
		lL = lC
		lM = lD
		lN = lE
		lO = lF
		lP = lH
		lQ = lI
		lR = lJ
		goto aw
	}
	f1 = lB
	f2 = lC
	f3 = lD
	f4 = lE
	f5 = lF
	f6 = lG
	f7 = lH
	f8 = lI
	f9 = lJ
ad:
	VF = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < VF {
		lK = f1
		lL = f2
		lM = f3
		lN = f4
		lO = f5
		lP = f7
		lQ = f8
		lR = f9
		goto aw
	}
	VG = VF + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = VG
	if VG != 0 {
		lK = f1
		lL = f2
		lM = f3
		lN = f4
		lO = f5
		lP = f7
		lQ = f8
		lR = f9
		goto aw
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
	lK = f1
	lL = f2
	lM = f3
	lN = f4
	lO = f5
	lP = f7
	lQ = f8
	lR = f9
aw:
	if lN == 0 {
		lS = lK
		lT = lL
		lU = lM
		ga = lO
		lV = lP
		lW = lQ
		lX = lR
		goto ax
	}
	bO = lK
	bP = lL
	bQ = lM
	bR = lN
	bS = lO
	bT = lP
	bU = lQ
	bV = lR
M:
	VH = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < VH {
		lS = bO
		lT = bP
		lU = bQ
		ga = bS
		lV = bT
		lW = bU
		lX = bV
		goto ax
	}
	VI = VH + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = VI
	if VI != 0 {
		lS = bO
		lT = bP
		lU = bQ
		ga = bS
		lV = bT
		lW = bU
		lX = bV
		goto ax
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	lS = bO
	lT = bP
	lU = bQ
	ga = bS
	lV = bT
	lW = bU
	lX = bV
ax:
	if ga == 0 {
		goto ay
	}
	VJ = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < VJ {
		goto ay
	}
	VK = VJ + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = VK
	if VK != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
ay:
	if lW == 0 {
		lY = lS
		lZ = lT
		l1 = lU
		l2 = lV
		l3 = lX
		goto az
	}
	cH = lS
	cI = lT
	cJ = lU
	cK = lV
	cL = lW
	cM = lX
R:
	VL = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < VL {
		lY = cH
		lZ = cI
		l1 = cJ
		l2 = cK
		l3 = cM
		goto az
	}
	VM = VL + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = VM
	if VM != 0 {
		lY = cH
		lZ = cI
		l1 = cJ
		l2 = cK
		l3 = cM
		goto az
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	lY = cH
	lZ = cI
	l1 = cJ
	l2 = cK
	l3 = cM
az:
	if l2 == 0 {
		ni = lY
		nj = lZ
		gb = l1
		nk = l3
		goto aA
	}
	l4 = lY
	l5 = lZ
	l6 = l1
	l7 = l2
	l8 = l3
bD:
	VN = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < VN {
		ni = l4
		nj = l5
		gb = l6
		nk = l8
		goto aA
	}
	VO = VN + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = VO
	if VO != 0 {
		ni = l4
		nj = l5
		gb = l6
		nk = l8
		goto aA
	}
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
	ni = l4
	nj = l5
	gb = l6
	nk = l8
aA:
	if gb == 0 {
		goto aB
	}
	VP = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < VP {
		goto aB
	}
	VQ = VP + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = VQ
	if VQ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
aB:
	x = nk
	t = ni
	y = nj
	goto b
hq:
	qN = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < qN {
		goto bE
	}
	qO = qN + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = qO
	if qO != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
bE:
	iH = 0
	W7 = m.G1
	W8 = *(*int32)(unsafe.Add(a, uint32(W7)+uint32(_consts[18])))
	gg = Fn7534(m, W8, iH, iH, iH, iH)
	a = m.M
	if gg == 0 {
		x = 6
		t = b
		y = am
		goto b
	}
	qP = m.G1
	W9 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[1])))
	Xa = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[18])))
	Xb = m.Env.PyDict_SetItem(m, W9, Xa, gg)
	a = m.M
	if !(0 <= Xb) {
		fY = gg
		fZ = iH
		f0 = 6
		goto T
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < qQ {
		goto bF
	}
	qR = qQ + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = qR
	if qR != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
bF:
	iI = 0
	Xc = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(Xc)+uint32(_consts[19])))
	gh = Fn7534(m, Xd, iI, iI, iI, iI)
	a = m.M
	if gh == 0 {
		x = 7
		t = b
		y = am
		goto b
	}
	qS = m.G1
	Xe = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[1])))
	Xf = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[19])))
	Xg = m.Env.PyDict_SetItem(m, Xe, Xf, gh)
	a = m.M
	if !(0 <= Xg) {
		fY = gh
		fZ = iI
		f0 = 7
		goto T
	}
	qT = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < qT {
		goto bG
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = qU
	if qU != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
bG:
	iJ = 0
	Xh = m.G1
	Xi = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[20])))
	gi = Fn7534(m, Xi, iJ, iJ, iJ, iJ)
	a = m.M
	if gi == 0 {
		x = 8
		t = b
		y = am
		goto b
	}
	qV = m.G1
	Xj = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[1])))
	Xk = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[20])))
	Xl = m.Env.PyDict_SetItem(m, Xj, Xk, gi)
	a = m.M
	if !(0 <= Xl) {
		fY = gi
		fZ = iJ
		f0 = 8
		goto T
	}
	qW = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < qW {
		goto bH
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = qX
	if qX != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
bH:
	nJ = m.G1
	Xm = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Xm
	Xn = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Xn
	nK = 0
	Xo = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[23])))
	ch = Fn7534(m, Xo, b+48, 2, nK, nK)
	a = m.M
	if ch == 0 {
		x = 9
		t = b
		y = am
		goto b
	}
	qY = m.G1
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[22])))
	mk = 9
	q0 = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[21])))
	gj = Fn7535(m, ch, q0)
	a = m.M
	if gj == 0 {
		ce = ch
		cf = nK
		cg = mk
		goto K
	}
	q1 = 0
	Xp = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(Xp)+uint32(_consts[1])))
	Xr = m.Env.PyDict_SetItem(m, Xq, q0, gj)
	a = m.M
	if Xr < q1 {
		bK = ch
		bL = gj
		bM = q1
		bN = mk
		goto F
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < q2 {
		goto bI
	}
	q3 = q2 + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = q3
	if q3 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
bI:
	gk = Fn7535(m, ch, qZ)
	a = m.M
	if gk == 0 {
		aZ = ch
		a0 = mk
		goto w
	}
	Xs = m.G1
	Xt = *(*int32)(unsafe.Add(a, uint32(Xs)+uint32(_consts[1])))
	Xu = m.Env.PyDict_SetItem(m, Xt, qZ, gk)
	a = m.M
	if 0 <= Xu {
		goto hs
	}
	dm = 0
	f = ch
	i = dm
	j = dm
	k = gk
	l = dm
	n = dm
	o = dm
	p = dm
	q = mk
	r = dm
	s = dm
	goto a
aC:
	pP = 0
	bl = pJ
	bm = pK
	bn = pP
	bo = pP
	bp = pL
	bq = pM
	br = pN
	bs = pO
	bt = pP
	goto C
K:
	pI = 0
	pJ = ce
	pK = pI
	pL = cf
	pM = pI
	pN = pI
	pO = cg
	goto aC
B:
	Vn = 0
	f = bc
	i = bd
	j = be
	k = bf
	l = bg
	n = bh
	o = bi
	p = bj
	q = bk
	r = Vn
	s = Vn
	goto a
bJ:
	bc = Vf
	bd = Vg
	be = 0
	bf = Vh
	bg = Vi
	bh = Vj
	bi = Vk
	bj = Vl
	bk = Vm
	goto B
q:
	Vf = aE
	Vg = aF
	Vh = aG
	Vi = 0
	Vj = aH
	Vk = aI
	Vl = aJ
	Vm = aK
	goto bJ
F:
	pH = 0
	aE = bK
	aF = pH
	aG = bL
	aH = bM
	aI = pH
	aJ = pH
	aK = bN
	goto q
w:
	fY = aZ
	fZ = 0
	f0 = a0
	goto T
hs:
	q4 = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < q4 {
		goto bK
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = q5
	if q5 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
bK:
	q6 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < q6 {
		goto bL
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = q7
	if q7 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
bL:
	Xv = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(Xv)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q8
	nL = 0
	eL = Fn7534(m, q8, b+48, 1, nL, nL)
	a = m.M
	if eL == 0 {
		x = 10
		t = b
		y = 1
		goto b
	}
	Xw = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(Xw)+uint32(_consts[24])))
	gl = Fn7535(m, eL, q9)
	a = m.M
	if gl == 0 {
		ce = eL
		cf = nL
		cg = 10
		goto K
	}
	Xx = m.G1
	Xy = *(*int32)(unsafe.Add(a, uint32(Xx)+uint32(_consts[1])))
	Xz = m.Env.PyDict_SetItem(m, Xy, q9, gl)
	a = m.M
	if !(0 <= Xz) {
		dn = 0
		f = eL
		i = dn
		j = dn
		k = gl
		l = dn
		n = dn
		o = dn
		p = dn
		q = 10
		r = dn
		s = dn
		goto a
	}
	ra = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < ra {
		goto bM
	}
	rb = ra + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = rb
	if rb != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
bM:
	rc = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < rc {
		goto bN
	}
	rd = rc + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = rd
	if rd != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bN:
	re = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XA
	nM = 0
	XB = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[17])))
	eM = Fn7534(m, XB, b+48, 1, nM, nM)
	a = m.M
	if eM == 0 {
		x = 11
		t = b
		y = 1
		goto b
	}
	XC = m.G1
	XD = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[25])))
	gm = Fn7535(m, eM, XD)
	a = m.M
	if gm == 0 {
		ce = eM
		cf = nM
		cg = 11
		goto K
	}
	rf = m.G1
	XE = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[1])))
	XF = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[26])))
	XG = m.Env.PyDict_SetItem(m, XE, XF, gm)
	a = m.M
	if !(0 <= XG) {
		do = 0
		f = eM
		i = do
		j = do
		k = gm
		l = do
		n = do
		o = do
		p = do
		q = 11
		r = do
		s = do
		goto a
	}
	rg = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < rg {
		goto bO
	}
	rh = rg + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = rh
	if rh != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
bO:
	ri = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < ri {
		goto bP
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = rj
	if rj != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
bP:
	rk = m.G1
	XH = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XH
	nN = 0
	XI = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[28])))
	eN = Fn7534(m, XI, b+48, 1, nN, nN)
	a = m.M
	if eN == 0 {
		x = 12
		t = b
		y = 1
		goto b
	}
	XJ = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[27])))
	gn = Fn7535(m, eN, rl)
	a = m.M
	if gn == 0 {
		ce = eN
		cf = nN
		cg = 12
		goto K
	}
	XK = m.G1
	XL = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[1])))
	XM = m.Env.PyDict_SetItem(m, XL, rl, gn)
	a = m.M
	if !(0 <= XM) {
		dp = 0
		f = eN
		i = dp
		j = dp
		k = gn
		l = dp
		n = dp
		o = dp
		p = dp
		q = 12
		r = dp
		s = dp
		goto a
	}
	rm = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < rm {
		goto bQ
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = rn
	if rn != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
bQ:
	ro = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < ro {
		goto bR
	}
	rp = ro + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = rp
	if rp != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bR:
	rq = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XN
	nO = 0
	XO = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[30])))
	eO = Fn7534(m, XO, b+48, 1, nO, nO)
	a = m.M
	if eO == 0 {
		x = 13
		t = b
		y = 1
		goto b
	}
	XP = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[29])))
	gp = Fn7535(m, eO, rr)
	a = m.M
	if gp == 0 {
		ce = eO
		cf = nO
		cg = 13
		goto K
	}
	XQ = m.G1
	XR = *(*int32)(unsafe.Add(a, uint32(XQ)+uint32(_consts[1])))
	XS = m.Env.PyDict_SetItem(m, XR, rr, gp)
	a = m.M
	if !(0 <= XS) {
		dq = 0
		f = eO
		i = dq
		j = dq
		k = gp
		l = dq
		n = dq
		o = dq
		p = dq
		q = 13
		r = dq
		s = dq
		goto a
	}
	rs = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < rs {
		goto bS
	}
	rt = rs + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = rt
	if rt != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
bS:
	ru = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < ru {
		goto bT
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = rv
	if rv != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
bT:
	ci = m.G1
	XT = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XT
	XU = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = XU
	XV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = XV
	XW = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = XW
	XX = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = XX
	XY = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = XY
	XZ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = XZ
	X0 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X0
	X1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X1
	X2 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[40])))
	rw = 0
	gq = Fn7534(m, X2, b+48, 9, rw, rw)
	a = m.M
	if gq == 0 {
		x = 14
		t = b
		y = 1
		goto b
	}
	cO = m.G1
	X3 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X3
	X4 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X4
	X5 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X5
	X6 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X6
	X7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X7
	X8 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X8
	X9 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X9
	Ya = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Ya
	Yb = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Yb
	nP = 0
ht:
	rx = *(*int32)(unsafe.Add(a, uint32(b+48+nP)))
	gr = Fn7535(m, gq, rx)
	a = m.M
	if gr == 0 {
		goto bU
	}
	Yc = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(Yc)+uint32(_consts[1])))
	Ye = m.Env.PyDict_SetItem(m, Yd, rx, gr)
	a = m.M
	if Ye < 0 {
		goto bU
	}
	ry = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < ry {
		goto bV
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = rz
	if rz != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
bV:
	rA = nP + 4
	if rA != 36 {
		nP = rA
		goto ht
	}
	rB = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < rB {
		goto bW
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = rC
	if rC != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
bW:
	rD = m.G1
	Yf = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Yf
	nQ = 0
	Yg = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[42])))
	eP = Fn7534(m, Yg, b+48, 1, nQ, nQ)
	a = m.M
	if eP != 0 {
		goto hu
	}
	x = 15
	t = b
	y = 1
	goto b
bX:
	nh = 0
	bc = Va
	bd = Vb
	be = nh
	bf = Vc
	bg = nh
	bh = nh
	bi = Vd
	bj = nh
	bk = Ve
	goto B
bY:
	Va = U6
	Vb = U7
	Vc = U8
	Vd = 0
	Ve = U9
	goto bX
hu:
	Yh = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(Yh)+uint32(_consts[41])))
	gs = Fn7535(m, eP, rE)
	a = m.M
	if gs != 0 {
		goto hv
	}
	ce = eP
	cf = nQ
	cg = 15
	goto K
bU:
	U6 = gq
	U7 = 0
	U8 = gr
	U9 = 14
	goto bY
hv:
	Yi = m.G1
	Yj = *(*int32)(unsafe.Add(a, uint32(Yi)+uint32(_consts[1])))
	Yk = m.Env.PyDict_SetItem(m, Yj, rE, gs)
	a = m.M
	if !(0 <= Yk) {
		dr = 0
		f = eP
		i = dr
		j = dr
		k = gs
		l = dr
		n = dr
		o = dr
		p = dr
		q = 15
		r = dr
		s = dr
		goto a
	}
	rF = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < rF {
		goto bZ
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = rG
	if rG != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
bZ:
	rH = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < rH {
		goto b0
	}
	rI = rH + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = rI
	if rI != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
b0:
	iK = 0
	Yl = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(Yl)+uint32(_consts[43])))
	gt = Fn7534(m, Ym, iK, iK, iK, iK)
	a = m.M
	if gt == 0 {
		x = 17
		t = b
		y = 1
		goto b
	}
	rJ = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[1])))
	Yo = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[43])))
	Yp = m.Env.PyDict_SetItem(m, Yn, Yo, gt)
	a = m.M
	if !(0 <= Yp) {
		fY = gt
		fZ = iK
		f0 = 17
		goto T
	}
	rK = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < rK {
		goto b1
	}
	rL = rK + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = rL
	if rL != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
b1:
	iL = 0
	Yq = m.G1
	Yr = *(*int32)(unsafe.Add(a, uint32(Yq)+uint32(_consts[44])))
	gu = Fn7534(m, Yr, iL, iL, iL, iL)
	a = m.M
	if gu == 0 {
		x = 18
		t = b
		y = 1
		goto b
	}
	rM = m.G1
	Ys = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[1])))
	Yt = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[44])))
	Yu = m.Env.PyDict_SetItem(m, Ys, Yt, gu)
	a = m.M
	if !(0 <= Yu) {
		fY = gu
		fZ = iL
		f0 = 18
		goto T
	}
	rN = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < rN {
		goto b2
	}
	rO = rN + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = rO
	if rO != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
b2:
	nR = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Yv
	Yw = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Yw
	nS = 0
	Yx = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[47])))
	cj = Fn7534(m, Yx, b+48, 2, nS, nS)
	a = m.M
	if cj == 0 {
		x = 19
		t = b
		y = 1
		goto b
	}
	rP = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[46])))
	ml = 19
	rR = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[45])))
	gv = Fn7535(m, cj, rR)
	a = m.M
	if gv == 0 {
		ce = cj
		cf = nS
		cg = ml
		goto K
	}
	rS = 0
	Yy = m.G1
	Yz = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[1])))
	YA = m.Env.PyDict_SetItem(m, Yz, rR, gv)
	a = m.M
	if YA < rS {
		bK = cj
		bL = gv
		bM = rS
		bN = ml
		goto F
	}
	rT = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < rT {
		goto b3
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = rU
	if rU != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
b3:
	gw = Fn7535(m, cj, rQ)
	a = m.M
	if gw == 0 {
		aZ = cj
		a0 = ml
		goto w
	}
	YB = m.G1
	YC = *(*int32)(unsafe.Add(a, uint32(YB)+uint32(_consts[1])))
	YD = m.Env.PyDict_SetItem(m, YC, rQ, gw)
	a = m.M
	if !(0 <= YD) {
		ds = 0
		f = cj
		i = ds
		j = ds
		k = gw
		l = ds
		n = ds
		o = ds
		p = ds
		q = ml
		r = ds
		s = ds
		goto a
	}
	rV = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < rV {
		goto b4
	}
	rW = rV + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = rW
	if rW != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
b4:
	rX = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < rX {
		goto b5
	}
	rY = rX + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = rY
	if rY != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
b5:
	gx = m.G1
	YE = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = YE
	YF = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = YF
	YG = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = YG
	YH = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = YH
	YI = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = YI
	nT = 0
	YJ = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[44])))
	a1 = Fn7534(m, YJ, b+48, 5, nT, nT)
	a = m.M
	if a1 == 0 {
		x = 20
		t = b
		y = 1
		goto b
	}
	iM = m.G1
	rZ = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[52])))
	r0 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[51])))
	r1 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[50])))
	r2 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[49])))
	ck = 20
	r3 = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[48])))
	gy = Fn7535(m, a1, r3)
	a = m.M
	if gy == 0 {
		ce = a1
		cf = nT
		cg = ck
		goto K
	}
	r4 = 0
	YK = m.G1
	YL = *(*int32)(unsafe.Add(a, uint32(YK)+uint32(_consts[1])))
	YM = m.Env.PyDict_SetItem(m, YL, r3, gy)
	a = m.M
	if YM < r4 {
		bK = a1
		bL = gy
		bM = r4
		bN = ck
		goto F
	}
	r5 = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < r5 {
		goto b6
	}
	r6 = r5 + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = r6
	if r6 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
b6:
	gz = Fn7535(m, a1, r2)
	a = m.M
	if gz == 0 {
		aZ = a1
		a0 = ck
		goto w
	}
	r7 = 0
	YN = m.G1
	YO = *(*int32)(unsafe.Add(a, uint32(YN)+uint32(_consts[1])))
	YP = m.Env.PyDict_SetItem(m, YO, r2, gz)
	a = m.M
	if YP < r7 {
		bK = a1
		bL = gz
		bM = r7
		bN = ck
		goto F
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < r8 {
		goto b7
	}
	r9 = r8 + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = r9
	if r9 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
b7:
	gA = Fn7535(m, a1, r1)
	a = m.M
	if gA == 0 {
		aZ = a1
		a0 = ck
		goto w
	}
	sa = 0
	YQ = m.G1
	YR = *(*int32)(unsafe.Add(a, uint32(YQ)+uint32(_consts[1])))
	YS = m.Env.PyDict_SetItem(m, YR, r1, gA)
	a = m.M
	if YS < sa {
		bK = a1
		bL = gA
		bM = sa
		bN = ck
		goto F
	}
	sb = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < sb {
		goto b8
	}
	sc = sb + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = sc
	if sc != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
b8:
	gB = Fn7535(m, a1, r0)
	a = m.M
	if gB == 0 {
		aZ = a1
		a0 = ck
		goto w
	}
	sd = 0
	YT = m.G1
	YU = *(*int32)(unsafe.Add(a, uint32(YT)+uint32(_consts[1])))
	YV = m.Env.PyDict_SetItem(m, YU, r0, gB)
	a = m.M
	if YV < sd {
		bK = a1
		bL = gB
		bM = sd
		bN = ck
		goto F
	}
	se = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < se {
		goto b9
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = sf
	if sf != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
b9:
	gC = Fn7535(m, a1, rZ)
	a = m.M
	if gC == 0 {
		aZ = a1
		a0 = ck
		goto w
	}
	YW = m.G1
	YX = *(*int32)(unsafe.Add(a, uint32(YW)+uint32(_consts[1])))
	YY = m.Env.PyDict_SetItem(m, YX, rZ, gC)
	a = m.M
	if !(0 <= YY) {
		dt = 0
		f = a1
		i = dt
		j = dt
		k = gC
		l = dt
		n = dt
		o = dt
		p = dt
		q = ck
		r = dt
		s = dt
		goto a
	}
	sg = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < sg {
		goto ca
	}
	sh = sg + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = sh
	if sh != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
ca:
	si = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < si {
		goto cb
	}
	sj = si + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = sj
	if sj != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
cb:
	sk = m.G1
	YZ = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = YZ
	nU = 0
	Y0 = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[54])))
	eQ = Fn7534(m, Y0, b+48, 1, nU, nU)
	a = m.M
	if eQ == 0 {
		x = 21
		t = b
		y = 1
		goto b
	}
	Y1 = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(Y1)+uint32(_consts[53])))
	gD = Fn7535(m, eQ, sl)
	a = m.M
	if gD != 0 {
		goto hw
	}
	ne = eQ
	nf = nU
	ng = 21
aD:
	iD = 0
	bl = ne
	bm = iD
	bn = iD
	bo = iD
	bp = nf
	bq = iD
	br = iD
	bs = ng
	bt = iD
	goto C
hw:
	Y2 = m.G1
	Y3 = *(*int32)(unsafe.Add(a, uint32(Y2)+uint32(_consts[1])))
	Y4 = m.Env.PyDict_SetItem(m, Y3, sl, gD)
	a = m.M
	if !(0 <= Y4) {
		du = 0
		f = eQ
		i = du
		j = du
		k = gD
		l = du
		n = du
		o = du
		p = du
		q = 21
		r = du
		s = du
		goto a
	}
	sm = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < sm {
		goto cc
	}
	sn = sm + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = sn
	if sn != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
cc:
	so = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < so {
		goto cd
	}
	sp = so + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = sp
	if sp != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
cd:
	gE = m.G1
	Y5 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y5
	Y6 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y6
	Y7 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y7
	Y8 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y8
	Y9 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y9
	nV = 0
	Za = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[60])))
	a2 = Fn7534(m, Za, b+48, 5, nV, nV)
	a = m.M
	if a2 == 0 {
		x = 22
		t = b
		y = 1
		goto b
	}
	iN = m.G1
	sq = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[59])))
	sr = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[58])))
	ss = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[57])))
	st = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[56])))
	cl = 22
	su = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[55])))
	gF = Fn7535(m, a2, su)
	a = m.M
	if gF == 0 {
		ne = a2
		nf = nV
		ng = cl
		goto aD
	}
	sv = 0
	Zb = m.G1
	Zc = *(*int32)(unsafe.Add(a, uint32(Zb)+uint32(_consts[1])))
	Zd = m.Env.PyDict_SetItem(m, Zc, su, gF)
	a = m.M
	if Zd < sv {
		ew = a2
		ex = gF
		ey = sv
		ez = cl
		goto O
	}
	sw = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < sw {
		goto ce
	}
	sx = sw + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = sx
	if sx != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
ce:
	gG = Fn7535(m, a2, st)
	a = m.M
	if gG == 0 {
		aZ = a2
		a0 = cl
		goto w
	}
	sy = 0
	Ze = m.G1
	Zf = *(*int32)(unsafe.Add(a, uint32(Ze)+uint32(_consts[1])))
	Zg = m.Env.PyDict_SetItem(m, Zf, st, gG)
	a = m.M
	if Zg < sy {
		ew = a2
		ex = gG
		ey = sy
		ez = cl
		goto O
	}
	sz = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < sz {
		goto cf
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = sA
	if sA != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
cf:
	gH = Fn7535(m, a2, ss)
	a = m.M
	if gH == 0 {
		aZ = a2
		a0 = cl
		goto w
	}
	sB = 0
	Zh = m.G1
	Zi = *(*int32)(unsafe.Add(a, uint32(Zh)+uint32(_consts[1])))
	Zj = m.Env.PyDict_SetItem(m, Zi, ss, gH)
	a = m.M
	if Zj < sB {
		ew = a2
		ex = gH
		ey = sB
		ez = cl
		goto O
	}
	sC = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < sC {
		goto cg
	}
	sD = sC + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = sD
	if sD != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
cg:
	gI = Fn7535(m, a2, sr)
	a = m.M
	if gI == 0 {
		aZ = a2
		a0 = cl
		goto w
	}
	sE = 0
	Zk = m.G1
	Zl = *(*int32)(unsafe.Add(a, uint32(Zk)+uint32(_consts[1])))
	Zm = m.Env.PyDict_SetItem(m, Zl, sr, gI)
	a = m.M
	if Zm < sE {
		ew = a2
		ex = gI
		ey = sE
		ez = cl
		goto O
	}
	sF = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < sF {
		goto ch
	}
	sG = sF + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = sG
	if sG != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
ch:
	gJ = Fn7535(m, a2, sq)
	a = m.M
	if gJ == 0 {
		aZ = a2
		a0 = cl
		goto w
	}
	Zn = m.G1
	Zo = *(*int32)(unsafe.Add(a, uint32(Zn)+uint32(_consts[1])))
	Zp = m.Env.PyDict_SetItem(m, Zo, sq, gJ)
	a = m.M
	if 0 <= Zp {
		goto hx
	}
	dv = 0
	f = a2
	i = dv
	j = dv
	k = gJ
	l = dv
	n = dv
	o = dv
	p = dv
	q = cl
	r = dv
	s = dv
	goto a
s:
	aE = aL
	aF = aM
	aG = aN
	aH = aO
	aI = aP
	aJ = 0
	aK = aQ
	goto q
O:
	U5 = 0
	aL = ew
	aM = U5
	aN = ex
	aO = ey
	aP = U5
	aQ = ez
	goto s
hx:
	sH = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < sH {
		goto ci
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = sI
	if sI != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
ci:
	sJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < sJ {
		goto cj
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = sK
	if sK != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cj:
	nW = m.G1
	Zq = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Zq
	Zr = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[61])))
	sL = 1
	Zs = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[62])))
	eR = Fn7534(m, Zr, b+48, sL, Zs, sL)
	a = m.M
	if eR == 0 {
		x = 24
		t = b
		y = 1
		goto b
	}
	sM = 24
	Zt = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[30])))
	gK = Fn7535(m, eR, sN)
	a = m.M
	if gK == 0 {
		aZ = eR
		a0 = sM
		goto w
	}
	Zu = m.G1
	Zv = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[1])))
	Zw = m.Env.PyDict_SetItem(m, Zv, sN, gK)
	a = m.M
	if !(0 <= Zw) {
		dw = 0
		f = eR
		i = dw
		j = dw
		k = gK
		l = dw
		n = dw
		o = dw
		p = dw
		q = sM
		r = dw
		s = dw
		goto a
	}
	sO = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < sO {
		goto ck
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = sP
	if sP != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
ck:
	sQ = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < sQ {
		goto cl
	}
	sR = sQ + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = sR
	if sR != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
cl:
	dx = m.G1
	Zx = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Zx
	Zy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Zy
	Zz = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Zz
	ZA = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ZA
	ZB = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ZB
	ZC = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ZC
	ZD = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[69])))
	ZE = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[70])))
	gL = Fn7534(m, ZD, b+48, 6, ZE, 1)
	a = m.M
	if gL == 0 {
		x = 25
		t = b
		y = 1
		goto b
	}
	gM = m.G1
	ZF = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ZF
	ZG = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ZG
	ZH = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ZH
	ZI = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ZI
	ZJ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ZJ
	ZK = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ZK
	nX = 0
hy:
	sS = *(*int32)(unsafe.Add(a, uint32(b+48+nX)))
	gN = Fn7535(m, gL, sS)
	a = m.M
	if gN == 0 {
		goto cm
	}
	ZL = m.G1
	ZM = *(*int32)(unsafe.Add(a, uint32(ZL)+uint32(_consts[1])))
	ZN = m.Env.PyDict_SetItem(m, ZM, sS, gN)
	a = m.M
	if ZN < 0 {
		goto cm
	}
	sT = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < sT {
		goto cn
	}
	sU = sT + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = sU
	if sU != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
cn:
	sV = nX + 4
	if sV != 24 {
		nX = sV
		goto hy
	}
	sW = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < sW {
		goto co
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = sX
	if sX != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
co:
	mm = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ZO
	ZP = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ZP
	ZQ = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[73])))
	ZR = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[74])))
	cm = Fn7534(m, ZQ, b+48, 2, ZR, 1)
	a = m.M
	if cm != 0 {
		goto hz
	}
	x = 26
	t = b
	y = 1
	goto b
aE:
	U4 = 0
	k1 = pF
	k2 = U4
	k3 = U4
	k4 = pG
	goto ac
cp:
	tT = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < tT {
		goto cq
	}
	tU = tT + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = tU
	if tU != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
cq:
	if tS == 0 {
		goto ae
	}
	n2 = m.G1
	aaL = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aaL
	aaM = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[76])))
	tV = 1
	aaN = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[77])))
	eV = Fn7534(m, aaM, b+48, tV, aaN, tV)
	a = m.M
	if eV != 0 {
		goto hA
	}
	x = 34
	t = b
	y = 1
	goto b
cm:
	U6 = gL
	U7 = 0
	U8 = gN
	U9 = 25
	goto bY
hz:
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[72])))
	mn = 26
	s0 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[71])))
	gO = Fn7535(m, cm, s0)
	a = m.M
	if gO == 0 {
		aZ = cm
		a0 = mn
		goto w
	}
	s1 = 0
	ZS = m.G1
	ZT = *(*int32)(unsafe.Add(a, uint32(ZS)+uint32(_consts[1])))
	ZU = m.Env.PyDict_SetItem(m, ZT, s0, gO)
	a = m.M
	if ZU < s1 {
		ew = cm
		ex = gO
		ey = s1
		ez = mn
		goto O
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < s2 {
		goto cr
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = s3
	if s3 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
cr:
	gP = Fn7535(m, cm, sZ)
	a = m.M
	if gP == 0 {
		aZ = cm
		a0 = mn
		goto w
	}
	ZV = m.G1
	ZW = *(*int32)(unsafe.Add(a, uint32(ZV)+uint32(_consts[1])))
	ZX = m.Env.PyDict_SetItem(m, ZW, sZ, gP)
	a = m.M
	if !(0 <= ZX) {
		dy = 0
		f = cm
		i = dy
		j = dy
		k = gP
		l = dy
		n = dy
		o = dy
		p = dy
		q = mn
		r = dy
		s = dy
		goto a
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < s4 {
		goto cs
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = s5
	if s5 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
cs:
	s6 = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < s6 {
		goto ct
	}
	s7 = s6 + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = s7
	if s7 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ct:
	mo = m.G1
	ZY = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ZY
	a2q = *(*int64)(unsafe.Add(a, uint32(mo)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = a2q
	ZZ = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[80])))
	Z0 = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[81])))
	bA = Fn7534(m, ZZ, b+48, 3, Z0, 1)
	a = m.M
	if bA == 0 {
		x = 27
		t = b
		y = 1
		goto b
	}
	nY = m.G1
	s8 = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[82])))
	s9 = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[79])))
	gQ = 27
	ta = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[78])))
	gR = Fn7535(m, bA, ta)
	a = m.M
	if gR == 0 {
		aZ = bA
		a0 = gQ
		goto w
	}
	tb = 0
	Z1 = m.G1
	Z2 = *(*int32)(unsafe.Add(a, uint32(Z1)+uint32(_consts[1])))
	Z3 = m.Env.PyDict_SetItem(m, Z2, ta, gR)
	a = m.M
	if Z3 < tb {
		ew = bA
		ex = gR
		ey = tb
		ez = gQ
		goto O
	}
	tc = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < tc {
		goto cu
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = td
	if td != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
cu:
	gS = Fn7535(m, bA, s9)
	a = m.M
	if gS == 0 {
		aZ = bA
		a0 = gQ
		goto w
	}
	te = 0
	Z4 = m.G1
	Z5 = *(*int32)(unsafe.Add(a, uint32(Z4)+uint32(_consts[1])))
	Z6 = m.Env.PyDict_SetItem(m, Z5, s9, gS)
	a = m.M
	if Z6 < te {
		ew = bA
		ex = gS
		ey = te
		ez = gQ
		goto O
	}
	tf = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < tf {
		goto cv
	}
	tg = tf + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = tg
	if tg != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
cv:
	gT = Fn7535(m, bA, s8)
	a = m.M
	if gT == 0 {
		aZ = bA
		a0 = gQ
		goto w
	}
	Z7 = m.G1
	Z8 = *(*int32)(unsafe.Add(a, uint32(Z7)+uint32(_consts[1])))
	Z9 = m.Env.PyDict_SetItem(m, Z8, s8, gT)
	a = m.M
	if !(0 <= Z9) {
		dz = 0
		f = bA
		i = dz
		j = dz
		k = gT
		l = dz
		n = dz
		o = dz
		p = dz
		q = gQ
		r = dz
		s = dz
		goto a
	}
	th = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < th {
		goto cw
	}
	ti = th + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = ti
	if ti != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
cw:
	tj = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < tj {
		goto cx
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = tk
	if tk != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cx:
	nZ = m.G1
	aaa = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aaa
	aab = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[84])))
	tl = 1
	aac = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[85])))
	eS = Fn7534(m, aab, b+48, tl, aac, tl)
	a = m.M
	if eS == 0 {
		x = 28
		t = b
		y = 1
		goto b
	}
	tm = 28
	aad = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(aad)+uint32(_consts[83])))
	gU = Fn7535(m, eS, tn)
	a = m.M
	if gU == 0 {
		aZ = eS
		a0 = tm
		goto w
	}
	aae = m.G1
	aaf = *(*int32)(unsafe.Add(a, uint32(aae)+uint32(_consts[1])))
	aag = m.Env.PyDict_SetItem(m, aaf, tn, gU)
	a = m.M
	if !(0 <= aag) {
		dA = 0
		f = eS
		i = dA
		j = dA
		k = gU
		l = dA
		n = dA
		o = dA
		p = dA
		q = tm
		r = dA
		s = dA
		goto a
	}
	to = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < to {
		goto cy
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = tp
	if tp != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
cy:
	tq = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < tq {
		goto cz
	}
	tr = tq + -1
	*(*int32)(unsafe.Add(a, uint32(eS))) = tr
	if tr != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
cz:
	mp = m.G1
	aah = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aah
	aai = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aai
	aaj = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[88])))
	aak = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[89])))
	cn = Fn7534(m, aaj, b+48, 2, aak, 1)
	a = m.M
	if cn == 0 {
		x = 29
		t = b
		y = 1
		goto b
	}
	ts = m.G1
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[87])))
	mq = 29
	tu = *(*int32)(unsafe.Add(a, uint32(ts)+uint32(_consts[86])))
	gV = Fn7535(m, cn, tu)
	a = m.M
	if gV == 0 {
		aZ = cn
		a0 = mq
		goto w
	}
	tv = 0
	aal = m.G1
	aam = *(*int32)(unsafe.Add(a, uint32(aal)+uint32(_consts[1])))
	aan = m.Env.PyDict_SetItem(m, aam, tu, gV)
	a = m.M
	if aan < tv {
		ew = cn
		ex = gV
		ey = tv
		ez = mq
		goto O
	}
	tw = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < tw {
		goto cA
	}
	tx = tw + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = tx
	if tx != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
cA:
	gW = Fn7535(m, cn, tt)
	a = m.M
	if gW == 0 {
		aZ = cn
		a0 = mq
		goto w
	}
	aao = m.G1
	aap = *(*int32)(unsafe.Add(a, uint32(aao)+uint32(_consts[1])))
	aaq = m.Env.PyDict_SetItem(m, aap, tt, gW)
	a = m.M
	if !(0 <= aaq) {
		dB = 0
		f = cn
		i = dB
		j = dB
		k = gW
		l = dB
		n = dB
		o = dB
		p = dB
		q = mq
		r = dB
		s = dB
		goto a
	}
	ty = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < ty {
		goto cB
	}
	tz = ty + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = tz
	if tz != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
cB:
	tA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < tA {
		goto cC
	}
	tB = tA + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = tB
	if tB != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
cC:
	n0 = m.G1
	aar = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aar
	aas = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[91])))
	tC = 1
	aat = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[92])))
	eT = Fn7534(m, aas, b+48, tC, aat, tC)
	a = m.M
	if eT == 0 {
		x = 30
		t = b
		y = 1
		goto b
	}
	tD = 30
	aau = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(aau)+uint32(_consts[90])))
	gX = Fn7535(m, eT, tE)
	a = m.M
	if gX == 0 {
		aZ = eT
		a0 = tD
		goto w
	}
	aav = m.G1
	aaw = *(*int32)(unsafe.Add(a, uint32(aav)+uint32(_consts[1])))
	aax = m.Env.PyDict_SetItem(m, aaw, tE, gX)
	a = m.M
	if !(0 <= aax) {
		dC = 0
		f = eT
		i = dC
		j = dC
		k = gX
		l = dC
		n = dC
		o = dC
		p = dC
		q = tD
		r = dC
		s = dC
		goto a
	}
	tF = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < tF {
		goto cD
	}
	tG = tF + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = tG
	if tG != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
cD:
	tH = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < tH {
		goto cE
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = tI
	if tI != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
cE:
	n1 = m.G1
	aay = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aay
	aaz = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[42])))
	tJ = 1
	aaA = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[94])))
	eU = Fn7534(m, aaz, b+48, tJ, aaA, tJ)
	a = m.M
	if eU == 0 {
		x = 31
		t = b
		y = 1
		goto b
	}
	tK = 31
	aaB = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(aaB)+uint32(_consts[93])))
	gY = Fn7535(m, eU, tL)
	a = m.M
	if gY == 0 {
		pF = eU
		pG = tK
		goto aE
	}
	aaC = m.G1
	aaD = *(*int32)(unsafe.Add(a, uint32(aaC)+uint32(_consts[1])))
	aaE = m.Env.PyDict_SetItem(m, aaD, tL, gY)
	a = m.M
	if !(0 <= aaE) {
		dD = 0
		f = eU
		i = dD
		j = dD
		k = gY
		l = dD
		n = dD
		o = dD
		p = dD
		q = tK
		r = dD
		s = dD
		goto a
	}
	tM = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < tM {
		goto cF
	}
	tN = tM + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = tN
	if tN != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
cF:
	tO = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < tO {
		goto cG
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = tP
	if tP != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cG:
	aaF = m.G1
	aaG = *(*int32)(unsafe.Add(a, uint32(aaF)+uint32(_consts[31])))
	co = Fn7536(m, aaG)
	a = m.M
	if co == 0 {
		x = 33
		t = b
		y = 1
		goto b
	}
	aaH = m.G22
	if co == aaH {
		goto cH
	}
	aaI = m.G21
	if co == aaI {
		goto cH
	}
	aaJ = m.G5
	if co != aaJ {
		goto hB
	}
cH:
	aaK = m.G22
	tS = base.B2i32(co == aaK)
	goto cp
hB:
	tQ = 0
	tR = m.Env.PyObject_IsTrue(m, co)
	a = m.M
	if tQ <= tR {
		tS = tR
		goto cp
	}
	k1 = co
	k2 = 0
	k3 = tQ
	k4 = 33
	goto ac
ae:
	n4 = m.G1
	aaZ = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[1])))
	aa0 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[95])))
	aa1 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[96])))
	aa2 = m.Env.PyDict_SetItem(m, aaZ, aa0, aa1)
	a = m.M
	if 0 <= aa2 {
		goto hC
	}
	x = 38
	t = b
	y = 1
	goto b
hA:
	tW = 34
	aaO = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(aaO)+uint32(_consts[75])))
	gZ = Fn7535(m, eV, tX)
	a = m.M
	if gZ == 0 {
		pF = eV
		pG = tW
		goto aE
	}
	aaP = m.G1
	aaQ = *(*int32)(unsafe.Add(a, uint32(aaP)+uint32(_consts[1])))
	aaR = m.Env.PyDict_SetItem(m, aaQ, tX, gZ)
	a = m.M
	if !(0 <= aaR) {
		dE = 0
		f = eV
		i = dE
		j = dE
		k = gZ
		l = dE
		n = dE
		o = dE
		p = dE
		q = tW
		r = dE
		s = dE
		goto a
	}
	tY = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < tY {
		goto cI
	}
	tZ = tY + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = tZ
	if tZ != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
cI:
	t0 = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < t0 {
		goto cJ
	}
	t1 = t0 + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = t1
	if t1 != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
cJ:
	n3 = m.G1
	aaS = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aaS
	aaT = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[98])))
	t2 = 1
	aaU = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[99])))
	eW = Fn7534(m, aaT, b+48, t2, aaU, t2)
	a = m.M
	if eW == 0 {
		x = 35
		t = b
		y = 1
		goto b
	}
	t3 = 35
	aaV = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(aaV)+uint32(_consts[97])))
	g0 = Fn7535(m, eW, t4)
	a = m.M
	if g0 == 0 {
		pF = eW
		pG = t3
		goto aE
	}
	aaW = m.G1
	aaX = *(*int32)(unsafe.Add(a, uint32(aaW)+uint32(_consts[1])))
	aaY = m.Env.PyDict_SetItem(m, aaX, t4, g0)
	a = m.M
	if !(0 <= aaY) {
		dF = 0
		f = eW
		i = dF
		j = dF
		k = g0
		l = dF
		n = dF
		o = dF
		p = dF
		q = t3
		r = dF
		s = dF
		goto a
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < t5 {
		goto cK
	}
	t6 = t5 + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = t6
	if t6 != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
cK:
	t7 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < t7 {
		goto ae
	}
	t8 = t7 + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = t8
	if t8 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
	goto ae
hC:
	aa3 = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(aa3)+uint32(_consts[46])))
	g1 = Fn7536(m, aa4)
	a = m.M
	if g1 == 0 {
		x = 41
		t = b
		y = 1
		goto b
	}
	n5 = 0
	t9 = m.G1
	aa5 = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[1])))
	aa6 = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[100])))
	aa7 = m.Env.PyDict_SetItem(m, aa5, aa6, g1)
	a = m.M
	if !(n5 <= aa7) {
		k1 = g1
		k2 = 0
		k3 = n5
		k4 = 41
		goto ac
	}
	ua = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < ua {
		goto cL
	}
	ub = ua + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = ub
	if ub != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
cL:
	aa8 = m.G1
	aa9 = *(*int32)(unsafe.Add(a, uint32(aa8)+uint32(_consts[20])))
	dG = Fn7536(m, aa9)
	a = m.M
	if dG == 0 {
		x = 43
		t = b
		y = 1
		goto b
	}
	aba = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(aba)+uint32(_consts[101])))
	abb = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	ud = *(*int32)(unsafe.Add(a, uint32(abb)+72))
	if ud == 0 {
		goto hD
	}
	abc = m.T0[ud].(func(*base.Module, int32, int32) int32)(m, dG, uc)
	a = m.M
	eX = abc
hE:
	if eX != 0 {
		goto hF
	}
	k1 = dG
	k2 = 0
	k3 = n5
	k4 = 43
	goto ac
hD:
	abd = m.Env.PyObject_GetAttr(m, dG, uc)
	a = m.M
	eX = abd
	goto hE
hF:
	ue = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < ue {
		goto cM
	}
	uf = ue + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = uf
	if uf != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
cM:
	ug = 0
	abe = m.G1
	abf = *(*int32)(unsafe.Add(a, uint32(abe)+uint32(_consts[102])))
	abg = m.Env.PyObject_RichCompare(m, eX, abf, int32(5))
	a = m.M
	uh = Fn7537(m, abg)
	a = m.M
	if ug <= uh {
		goto hG
	}
	di = eX
	dj = 43
	dk = ug
P:
	UJ = di
	UK = dj
	UL = 0
	UM = dk
hH:
	UN = 0
	UO = UN
	UP = UJ
	UQ = UN
	UR = UK
	US = UL
	UT = UM
hI:
	UU = 0
	UV = UO
	UW = UP
	UX = UU
	UY = UQ
	UZ = UU
	U0 = UR
	U1 = US
	U2 = UT
hJ:
	U3 = 0
	A = U3
	B = UV
	C = UW
	D = UX
	E = UY
	F = U3
	G = UZ
	H = U0
	I = U1
	J = U2
	goto c
hG:
	ui = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < ui {
		goto cN
	}
	uj = ui + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = uj
	if uj != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
cN:
	if uh == 0 {
		goto hK
	}
	g2 = 0
	abh = m.G1
	abi = *(*int32)(unsafe.Add(a, uint32(abh)+uint32(_consts[42])))
	g3 = Fn7534(m, abi, g2, g2, g2, g2)
	a = m.M
	if g3 != 0 {
		goto hL
	}
	x = 44
	t = b
	y = 1
	goto b
aF:
	iC = 0
	lg = b
	lh = am
	li = iC
	lj = iC
	lk = iC
	ll = iC
	lm = pC
	ln = iC
	lo = pD
	lp = iC
	lq = pE
	goto bC
W:
	abC = m.G1
	abD = *(*int32)(unsafe.Add(a, uint32(abC)+uint32(_consts[49])))
	g7 = Fn7536(m, abD)
	a = m.M
	if g7 != 0 {
		goto hM
	}
	x = 51
	t = b
	y = 1
	goto b
cO:
	m.Env.X_Py_Dealloc(m, uE)
	a = m.M
	goto W
hK:
	abx = m.G1
	aby = *(*int32)(unsafe.Add(a, uint32(abx)+uint32(_consts[52])))
	g6 = Fn7536(m, aby)
	a = m.M
	if g6 != 0 {
		goto hN
	}
	x = 48
	t = b
	y = 1
	goto b
hL:
	uk = m.G1
	abj = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[1])))
	abk = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[42])))
	abl = m.Env.PyDict_SetItem(m, abj, abk, g3)
	a = m.M
	if !(0 <= abl) {
		di = g3
		dj = 44
		dk = g2
		goto P
	}
	ul = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < ul {
		goto cP
	}
	um = ul + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = um
	if um != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
cP:
	abm = m.G1
	abn = *(*int32)(unsafe.Add(a, uint32(abm)+uint32(_consts[42])))
	dH = Fn7536(m, abn)
	a = m.M
	if dH == 0 {
		x = 46
		t = b
		y = 1
		goto b
	}
	abo = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(abo)+uint32(_consts[52])))
	abp = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	uo = *(*int32)(unsafe.Add(a, uint32(abp)+72))
	if uo == 0 {
		goto hO
	}
	abq = m.T0[uo].(func(*base.Module, int32, int32) int32)(m, dH, un)
	a = m.M
	dI = abq
hP:
	if dI != 0 {
		goto hQ
	}
	di = dH
	dj = 46
	dk = g2
	goto P
hO:
	abr = m.Env.PyObject_GetAttr(m, dH, un)
	a = m.M
	dI = abr
	goto hP
hQ:
	up = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < up {
		goto cQ
	}
	uq = up + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = uq
	if uq != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
cQ:
	ur = 0
	abs = m.G1
	abt = *(*int32)(unsafe.Add(a, uint32(abs)+uint32(_consts[52])))
	g4 = Fn7536(m, abt)
	a = m.M
	if g4 == 0 {
		ne = dI
		nf = ur
		ng = 46
		goto aD
	}
	g5 = Fn7538(m, dI, g4)
	a = m.M
	if g5 == 0 {
		eY = 0
		f = dI
		i = eY
		j = eY
		k = g4
		l = eY
		n = ur
		o = eY
		p = eY
		q = 46
		r = eY
		s = eY
		goto a
	}
	us = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < us {
		goto cR
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = ut
	if ut != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
cR:
	uu = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < uu {
		goto cS
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = uv
	if uv != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
cS:
	uw = 0
	ux = m.G1
	abu = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[1])))
	abv = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[103])))
	abw = m.Env.PyDict_SetItem(m, abu, abv, g5)
	a = m.M
	if !(uw <= abw) {
		pC = uw
		pD = 46
		pE = g5
		goto aF
	}
	uy = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < uy {
		goto W
	}
	uz = uy + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = uz
	if uz == 0 {
		uE = g5
		goto cO
	}
	goto W
hN:
	uA = 0
	uB = m.G1
	abz = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[1])))
	abA = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[103])))
	abB = m.Env.PyDict_SetItem(m, abz, abA, g6)
	a = m.M
	if !(uA <= abB) {
		pC = uA
		pD = 48
		pE = g6
		goto aF
	}
	uC = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < uC {
		goto W
	}
	uD = uC + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = uD
	if uD != 0 {
		goto W
	}
	uE = g6
	goto cO
hM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g7
	a7 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a7 == 0 {
		pC = 0
		pD = 51
		pE = g7
		goto aF
	}
	uF = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < uF {
		goto cT
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = uG
	if uG != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
cT:
	uH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < uH {
		goto hR
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = uH + 1
hR:
	L = Fn7539(m, a7)
	a = m.M
	if L == 0 {
		UJ = a7
		UK = 51
		UL = 0
		UM = a7
		goto hH
	}
	uI = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < uI {
		goto cU
	}
	uJ = uI + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = uJ
	if uJ != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cU:
	ai = 51
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		uK = 0
		Va = L
		Vb = uK
		Vc = a7
		Vd = uK
		Ve = ai
		goto bX
	}
	abE = m.G1
	abF = *(*int32)(unsafe.Add(a, uint32(abE)+uint32(_consts[104])))
	abG = m.G21
	abH = m.Env.PyDict_SetItem(m, N, abF, abG)
	a = m.M
	if abH < 0 {
		goto cV
	}
	Q = Fn7540(m, L, N)
	a = m.M
	if Q == 0 {
		goto cV
	}
	n6 = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[105])))
	abI = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[106])))
	abJ = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[107])))
	P = Fn7541(m, Q, L, uL, uL, N, abI, abJ)
	a = m.M
	if P == 0 {
		px = L
		py = a7
		pz = ai
		pA = Q
		pB = N
		goto aG
	}
	if L == a7 {
		goto hS
	}
	abK = m.G1
	abL = m.Env.PyDict_SetItemString(m, P, abK+95045, a7)
	a = m.M
	if abL < 0 {
		ao = L
		ap = a7
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
hS:
	uM = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < uM {
		goto cW
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = uN
	if uN != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cW:
	w = m.Env.X_PyDict_NewPresized(m, int32(36))
	a = m.M
	if w == 0 {
		goto cX
	}
	uO = m.G1
	abM = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[108])))
	abN = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[109])))
	abO = m.Env.PyDict_SetItem(m, w, abM, abN)
	a = m.M
	if abO < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uP = m.G1
	abP = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[110])))
	abQ = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[111])))
	abR = m.Env.PyDict_SetItem(m, w, abP, abQ)
	a = m.M
	if abR < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uQ = m.G1
	abS = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[112])))
	abT = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[113])))
	abU = m.Env.PyDict_SetItem(m, w, abS, abT)
	a = m.M
	if abU < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uR = m.G1
	abV = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[114])))
	abW = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[115])))
	abX = m.Env.PyDict_SetItem(m, w, abV, abW)
	a = m.M
	if abX < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uS = m.G1
	abY = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[116])))
	abZ = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[117])))
	ab0 = m.Env.PyDict_SetItem(m, w, abY, abZ)
	a = m.M
	if ab0 < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uT = m.G1
	ab1 = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[118])))
	ab2 = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[113])))
	ab3 = m.Env.PyDict_SetItem(m, w, ab1, ab2)
	a = m.M
	if ab3 < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uU = m.G1
	ab4 = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[119])))
	ab5 = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[113])))
	ab6 = m.Env.PyDict_SetItem(m, w, ab4, ab5)
	a = m.M
	if ab6 < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uV = m.G1
	ab7 = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[120])))
	ab8 = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[121])))
	ab9 = m.Env.PyDict_SetItem(m, w, ab7, ab8)
	a = m.M
	if ab9 < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uW = m.G1
	aca = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[122])))
	acb = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[113])))
	acc = m.Env.PyDict_SetItem(m, w, aca, acb)
	a = m.M
	if acc < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uX = m.G1
	acd = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[123])))
	ace = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[124])))
	acf = m.Env.PyDict_SetItem(m, w, acd, ace)
	a = m.M
	if acf < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uY = m.G1
	acg = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[125])))
	ach = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[126])))
	aci = m.Env.PyDict_SetItem(m, w, acg, ach)
	a = m.M
	if aci < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uZ = m.G1
	acj = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[127])))
	ack = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[128])))
	acl = m.Env.PyDict_SetItem(m, w, acj, ack)
	a = m.M
	if acl < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u0 = m.G1
	acm = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[129])))
	acn = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[130])))
	aco = m.Env.PyDict_SetItem(m, w, acm, acn)
	a = m.M
	if aco < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u1 = m.G1
	acp = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[131])))
	acq = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[132])))
	acr = m.Env.PyDict_SetItem(m, w, acp, acq)
	a = m.M
	if acr < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u2 = m.G1
	acs = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[133])))
	act = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[134])))
	acu = m.Env.PyDict_SetItem(m, w, acs, act)
	a = m.M
	if acu < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u3 = m.G1
	acv = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[135])))
	acw = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[136])))
	acx = m.Env.PyDict_SetItem(m, w, acv, acw)
	a = m.M
	if acx < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u4 = m.G1
	acy = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[137])))
	acz = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[138])))
	acA = m.Env.PyDict_SetItem(m, w, acy, acz)
	a = m.M
	if acA < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u5 = m.G1
	acB = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[139])))
	acC = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[126])))
	acD = m.Env.PyDict_SetItem(m, w, acB, acC)
	a = m.M
	if acD < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u6 = m.G1
	acE = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[140])))
	acF = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[115])))
	acG = m.Env.PyDict_SetItem(m, w, acE, acF)
	a = m.M
	if acG < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u7 = m.G1
	acH = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[141])))
	acI = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[115])))
	acJ = m.Env.PyDict_SetItem(m, w, acH, acI)
	a = m.M
	if acJ < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u8 = m.G1
	acK = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[142])))
	acL = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[143])))
	acM = m.Env.PyDict_SetItem(m, w, acK, acL)
	a = m.M
	if acM < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u9 = m.G1
	acN = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[144])))
	acO = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[126])))
	acP = m.Env.PyDict_SetItem(m, w, acN, acO)
	a = m.M
	if acP < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	va = m.G1
	acQ = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[145])))
	acR = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[115])))
	acS = m.Env.PyDict_SetItem(m, w, acQ, acR)
	a = m.M
	if acS < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vb = m.G1
	acT = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[146])))
	acU = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[115])))
	acV = m.Env.PyDict_SetItem(m, w, acT, acU)
	a = m.M
	if acV < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vc = m.G1
	acW = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[147])))
	acX = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[148])))
	acY = m.Env.PyDict_SetItem(m, w, acW, acX)
	a = m.M
	if acY < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vd = m.G1
	acZ = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[149])))
	ac0 = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[150])))
	ac1 = m.Env.PyDict_SetItem(m, w, acZ, ac0)
	a = m.M
	if ac1 < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	ve = m.G1
	ac2 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[52])))
	ac3 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[151])))
	ac4 = m.Env.PyDict_SetItem(m, w, ac2, ac3)
	a = m.M
	if ac4 < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vf = m.G1
	ac5 = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[152])))
	ac6 = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[153])))
	ac7 = m.Env.PyDict_SetItem(m, w, ac5, ac6)
	a = m.M
	if ac7 < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vg = m.G1
	ac8 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[154])))
	ac9 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[126])))
	ada = m.Env.PyDict_SetItem(m, w, ac8, ac9)
	a = m.M
	if ada < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vh = m.G1
	adb = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[155])))
	adc = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[126])))
	add = m.Env.PyDict_SetItem(m, w, adb, adc)
	a = m.M
	if add < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vi = m.G1
	ade = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[156])))
	adf = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[157])))
	adg = m.Env.PyDict_SetItem(m, w, ade, adf)
	a = m.M
	if adg < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vj = m.G1
	adh = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[158])))
	adi = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[126])))
	adj = m.Env.PyDict_SetItem(m, w, adh, adi)
	a = m.M
	if adj < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vk = m.G1
	adk = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[159])))
	adl = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[126])))
	adm = m.Env.PyDict_SetItem(m, w, adk, adl)
	a = m.M
	if adm < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vl = m.G1
	adn = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[160])))
	ado = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[126])))
	adp = m.Env.PyDict_SetItem(m, w, adn, ado)
	a = m.M
	if adp < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vm = m.G1
	adq = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[161])))
	adr = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[126])))
	ads = m.Env.PyDict_SetItem(m, w, adq, adr)
	a = m.M
	if ads < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vn = m.G1
	adt = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[162])))
	adu = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[126])))
	adv = m.Env.PyDict_SetItem(m, w, adt, adu)
	a = m.M
	if adv < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	adw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	adx = m.G9
	ady = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(ady)+uint32(_consts[163])))
	if adw != adx {
		goto hT
	}
	adz = m.Env.PyDict_SetItem(m, P, vo, w)
	a = m.M
	vp = adz
hU:
	if vp < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < vq {
		goto cY
	}
	vr = vq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = vr
	if vr != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
cY:
	adB = m.G1
	adC = *(*int32)(unsafe.Add(a, uint32(adB)+uint32(_consts[105])))
	eZ = Fn7542(m, Q, adC, L, P, N)
	a = m.M
	if eZ == 0 {
		goto cX
	}
	adD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eZ)
	a = m.M
	vs = m.G1
	adE = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[1])))
	adF = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[105])))
	adG = m.Env.PyDict_SetItem(m, adE, adF, eZ)
	a = m.M
	if 0 <= adG {
		goto hV
	}
	iO = 0
	f = L
	i = iO
	j = iO
	k = eZ
	l = iO
	n = P
	o = iO
	p = iO
	q = ai
	r = Q
	s = N
	goto a
cV:
	fX = 0
	f = L
	i = fX
	j = fX
	k = a7
	l = fX
	n = fX
	o = fX
	p = fX
	q = ai
	r = fX
	s = N
	goto a
aG:
	iB = 0
	f = px
	i = iB
	j = iB
	k = py
	l = iB
	n = iB
	o = iB
	p = iB
	q = pz
	r = pA
	s = pB
	goto a
e:
	k0 = 0
	f = ao
	i = k0
	j = k0
	k = ap
	l = k0
	n = aq
	o = k0
	p = k0
	q = ar
	r = as
	s = at
	goto a
cX:
	iA = 0
	f = L
	i = iA
	j = iA
	k = iA
	l = iA
	n = P
	o = iA
	p = iA
	q = ai
	r = Q
	s = N
	goto a
hT:
	adA = m.Env.PyObject_SetItem(m, P, vo, w)
	a = m.M
	vp = adA
	goto hU
hV:
	vt = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < vt {
		goto cZ
	}
	vu = vt + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = vu
	if vu != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
cZ:
	vv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < vv {
		goto c0
	}
	vw = vv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = vw
	if vw != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
c0:
	vx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < vx {
		goto c1
	}
	vy = vx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = vy
	if vy != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
c1:
	vz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < vz {
		goto c2
	}
	vA = vz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = vA
	if vA != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
c2:
	vB = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < vB {
		goto c3
	}
	vC = vB + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = vC
	if vC != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
c3:
	adH = m.G1
	adI = *(*int32)(unsafe.Add(a, uint32(adH)+uint32(_consts[49])))
	g8 = Fn7536(m, adI)
	a = m.M
	if g8 == 0 {
		x = 92
		t = b
		y = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = g8
	vD = 0
	a3 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a3 == 0 {
		ne = g8
		nf = vD
		ng = 92
		goto aD
	}
	vE = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < vE {
		goto c4
	}
	vF = vE + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = vF
	if vF != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
c4:
	vG = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < vG {
		goto hW
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = vG + 1
hW:
	a9 = Fn7539(m, a3)
	a = m.M
	if a9 == 0 {
		e0 = 0
		f = a3
		i = e0
		j = e0
		k = e0
		l = e0
		n = vD
		o = e0
		p = e0
		q = 92
		r = e0
		s = a3
		goto a
	}
	vH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < vH {
		goto c5
	}
	vI = vH + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = vI
	if vI != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
c5:
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		g9 = 0
		lg = b
		lh = am
		li = g9
		lj = g9
		lk = g9
		ll = g9
		lm = g9
		ln = g9
		lo = 92
		lp = a9
		lq = a3
		goto bC
	}
	n7 = 0
	dJ = 92
	adJ = m.G1
	adK = *(*int32)(unsafe.Add(a, uint32(adJ)+uint32(_consts[164])))
	adL = m.G22
	adM = m.Env.PyDict_SetItem(m, bu, adK, adL)
	a = m.M
	if adM < n7 {
		px = bu
		py = n7
		pz = dJ
		pA = a9
		pB = a3
		goto aG
	}
	bW = Fn7540(m, a9, bu)
	a = m.M
	if bW == 0 {
		px = bu
		py = n7
		pz = dJ
		pA = a9
		pB = a3
		goto aG
	}
	vJ = m.G1
	vK = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[165])))
	adN = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[106])))
	bx = Fn7541(m, bW, a9, vK, vK, bu, adN, 0)
	a = m.M
	if bx == 0 {
		ha = 0
		f = bu
		i = ha
		j = ha
		k = ha
		l = ha
		n = bW
		o = ha
		p = ha
		q = dJ
		r = a9
		s = a3
		goto a
	}
	if a9 == a3 {
		goto hX
	}
	adO = m.G1
	adP = m.Env.PyDict_SetItemString(m, bx, adO+95045, a3)
	a = m.M
	if adP < 0 {
		ao = bu
		ap = bx
		aq = bW
		ar = dJ
		as = a9
		at = a3
		goto e
	}
hX:
	vL = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < vL {
		goto c6
	}
	vM = vL + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = vM
	if vM != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
c6:
	cp = m.Env.PyDict_New(m)
	a = m.M
	if cp != 0 {
		goto hY
	}
	Uv = bu
	Uw = bx
	Ux = bW
	Uy = 0
	Uz = dJ
	UA = a9
hZ:
	pp = Uv
	pq = 0
	pr = Uw
	ps = Ux
	pt = Uy
	pu = Uz
	pv = UA
c7:
	UB = pp
	UC = pq
	UD = pr
	UE = ps
	UF = pt
	UG = 0
	UH = pu
	UI = pv
h0:
	pw = 0
	f = UB
	i = UC
	j = pw
	k = UD
	l = pw
	n = UE
	o = UF
	p = UG
	q = UH
	r = UI
	s = pw
	goto a
hY:
	vN = m.G1
	adQ = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[108])))
	adR = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[166])))
	adS = m.Env.PyDict_SetItem(m, cp, adQ, adR)
	a = m.M
	if adS < 0 {
		goto af
	}
	vO = m.G1
	adT = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[167])))
	adU = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[168])))
	adV = m.Env.PyDict_SetItem(m, cp, adT, adU)
	a = m.M
	if adV < 0 {
		goto af
	}
	vP = m.G1
	adW = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[169])))
	adX = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[170])))
	adY = m.Env.PyDict_SetItem(m, cp, adW, adX)
	a = m.M
	if adY < 0 {
		goto af
	}
	adZ = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	ad0 = m.G9
	ad1 = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(ad1)+uint32(_consts[163])))
	if adZ != ad0 {
		goto h1
	}
	ad2 = m.Env.PyDict_SetItem(m, bx, vQ, cp)
	a = m.M
	vR = ad2
h2:
	if vR < 0 {
		goto af
	}
	vS = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < vS {
		goto c8
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = vT
	if vT != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
c8:
	ad4 = m.G1
	ad5 = *(*int32)(unsafe.Add(a, uint32(ad4)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad5
	vU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vU
	e1 = m.Env.PyObject_VectorcallDict(m, bW, b+48|4, int32(-2147483645), bu)
	a = m.M
	if e1 == vU {
		U = bu
		V = bx
		W = bW
		X = dJ
		Y = a9
		goto d
	}
	ad6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e1)
	a = m.M
	vV = m.G1
	ad7 = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[1])))
	ad8 = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[165])))
	ad9 = m.Env.PyDict_SetItem(m, ad7, ad8, e1)
	a = m.M
	if 0 <= ad9 {
		goto h3
	}
	iP = 0
	f = bu
	i = iP
	j = iP
	k = bx
	l = iP
	n = bW
	o = iP
	p = iP
	q = dJ
	r = a9
	s = e1
	goto a
af:
	kZ = 0
	f = bu
	i = kZ
	j = kZ
	k = bx
	l = kZ
	n = bW
	o = kZ
	p = kZ
	q = dJ
	r = a9
	s = cp
	goto a
h1:
	ad3 = m.Env.PyObject_SetItem(m, bx, vQ, cp)
	a = m.M
	vR = ad3
	goto h2
d:
	Uu = 0
	pp = U
	pq = Uu
	pr = V
	ps = W
	pt = Uu
	pu = X
	pv = Y
	goto c7
h3:
	vW = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < vW {
		goto c9
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = vX
	if vX != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
c9:
	vY = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < vY {
		goto da
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = vZ
	if vZ != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
da:
	v0 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < v0 {
		goto db
	}
	v1 = v0 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = v1
	if v1 != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
db:
	v2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < v2 {
		goto dc
	}
	v3 = v2 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = v3
	if v3 != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
dc:
	v4 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < v4 {
		goto dd
	}
	v5 = v4 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = v5
	if v5 != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
dd:
	aea = m.G1
	aeb = *(*int32)(unsafe.Add(a, uint32(aea)+uint32(_consts[66])))
	dK = Fn7536(m, aeb)
	a = m.M
	if dK == 0 {
		x = 99
		t = b
		y = 1
		goto b
	}
	aec = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(aec)+uint32(_consts[171])))
	aed = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(aed)+72))
	if v7 == 0 {
		goto h4
	}
	aee = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, dK, v6)
	a = m.M
	e2 = aee
h5:
	if e2 != 0 {
		goto h6
	}
	v8 = 0
	wi = v8
	wj = v8
	wk = 99
	wl = dK
h7:
	mr = 0
	eA = b
	eB = am
	eC = mr
	eD = wi
	eE = mr
	eF = wj
	eG = mr
	eH = mr
	eI = wk
	eJ = wl
	goto V
h4:
	aef = m.Env.PyObject_GetAttr(m, dK, v6)
	a = m.M
	e2 = aef
	goto h5
h8:
	n8 = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[172])))
	aeg = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[106])))
	aeh = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[173])))
	c = Fn7541(m, e, d, wm, wm, 0, aeg, aeh)
	a = m.M
	if c != 0 {
		goto h9
	}
	iQ = 0
	bl = e
	bm = iQ
	bn = iQ
	bo = iQ
	bp = d
	bq = iQ
	br = iQ
	bs = 99
	bt = ba
	goto C
h6:
	v9 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < v9 {
		goto de
	}
	wa = v9 + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = wa
	if wa != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e2
	wb = 0
	ba = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if ba == 0 {
		hb = 0
		bc = e2
		bd = hb
		be = hb
		bf = wb
		bg = hb
		bh = hb
		bi = hb
		bj = hb
		bk = 99
		goto B
	}
	wc = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < wc {
		goto df
	}
	wd = wc + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = wd
	if wd != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
df:
	we = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < we {
		goto ia
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = we + 1
ia:
	d = Fn7539(m, ba)
	a = m.M
	if d == 0 {
		e3 = 0
		f = ba
		i = e3
		j = e3
		k = wb
		l = e3
		n = e3
		o = e3
		p = e3
		q = 99
		r = ba
		s = e3
		goto a
	}
	wf = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < wf {
		goto dg
	}
	wg = wf + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = wg
	if wg != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
dg:
	wh = 0
	e = Fn7543(m, wh, d)
	a = m.M
	if e != 0 {
		goto h8
	}
	wi = wh
	wj = d
	wk = 99
	wl = ba
	goto h7
h9:
	if d == ba {
		goto ib
	}
	aei = m.G1
	aej = m.Env.PyDict_SetItemString(m, c, aei+95045, ba)
	a = m.M
	if !(0 <= aej) {
		U = e
		V = c
		W = d
		X = 99
		Y = ba
		goto d
	}
ib:
	wn = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < wn {
		goto dh
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = wo
	if wo != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
dh:
	aC = m.Env.X_PyDict_NewPresized(m, int32(24))
	a = m.M
	if aC == 0 {
		n9 = 0
		aE = e
		aF = n9
		aG = c
		aH = d
		aI = n9
		aJ = n9
		aK = 99
		goto q
	}
	wp = m.G1
	aek = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[108])))
	ael = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[166])))
	aem = m.Env.PyDict_SetItem(m, aC, aek, ael)
	a = m.M
	if aem < 0 {
		goto r
	}
	wq = m.G1
	aen = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[174])))
	aeo = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[33])))
	aep = m.Env.PyDict_SetItem(m, aC, aen, aeo)
	a = m.M
	if aep < 0 {
		goto r
	}
	wr = m.G1
	aeq = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[110])))
	aer = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[111])))
	aes = m.Env.PyDict_SetItem(m, aC, aeq, aer)
	a = m.M
	if aes < 0 {
		goto r
	}
	ws = m.G1
	aet = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[112])))
	aeu = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[113])))
	aev = m.Env.PyDict_SetItem(m, aC, aet, aeu)
	a = m.M
	if aev < 0 {
		goto r
	}
	wt = m.G1
	aew = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[114])))
	aex = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[115])))
	aey = m.Env.PyDict_SetItem(m, aC, aew, aex)
	a = m.M
	if aey < 0 {
		goto r
	}
	wu = m.G1
	aez = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[116])))
	aeA = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[117])))
	aeB = m.Env.PyDict_SetItem(m, aC, aez, aeA)
	a = m.M
	if aeB < 0 {
		goto r
	}
	wv = m.G1
	aeC = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[118])))
	aeD = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[113])))
	aeE = m.Env.PyDict_SetItem(m, aC, aeC, aeD)
	a = m.M
	if aeE < 0 {
		goto r
	}
	ww = m.G1
	aeF = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[119])))
	aeG = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[113])))
	aeH = m.Env.PyDict_SetItem(m, aC, aeF, aeG)
	a = m.M
	if aeH < 0 {
		goto r
	}
	wx = m.G1
	aeI = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[120])))
	aeJ = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[121])))
	aeK = m.Env.PyDict_SetItem(m, aC, aeI, aeJ)
	a = m.M
	if aeK < 0 {
		goto r
	}
	wy = m.G1
	aeL = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[122])))
	aeM = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[113])))
	aeN = m.Env.PyDict_SetItem(m, aC, aeL, aeM)
	a = m.M
	if aeN < 0 {
		goto r
	}
	wz = m.G1
	aeO = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[123])))
	aeP = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[124])))
	aeQ = m.Env.PyDict_SetItem(m, aC, aeO, aeP)
	a = m.M
	if aeQ < 0 {
		goto r
	}
	wA = m.G1
	aeR = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[125])))
	aeS = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[126])))
	aeT = m.Env.PyDict_SetItem(m, aC, aeR, aeS)
	a = m.M
	if aeT < 0 {
		goto r
	}
	wB = m.G1
	aeU = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[127])))
	aeV = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[128])))
	aeW = m.Env.PyDict_SetItem(m, aC, aeU, aeV)
	a = m.M
	if aeW < 0 {
		goto r
	}
	wC = m.G1
	aeX = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[149])))
	aeY = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[150])))
	aeZ = m.Env.PyDict_SetItem(m, aC, aeX, aeY)
	a = m.M
	if aeZ < 0 {
		goto r
	}
	wD = m.G1
	ae0 = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[52])))
	ae1 = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[151])))
	ae2 = m.Env.PyDict_SetItem(m, aC, ae0, ae1)
	a = m.M
	if ae2 < 0 {
		goto r
	}
	wE = m.G1
	ae3 = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[152])))
	ae4 = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[153])))
	ae5 = m.Env.PyDict_SetItem(m, aC, ae3, ae4)
	a = m.M
	if ae5 < 0 {
		goto r
	}
	wF = m.G1
	ae6 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[154])))
	ae7 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[126])))
	ae8 = m.Env.PyDict_SetItem(m, aC, ae6, ae7)
	a = m.M
	if ae8 < 0 {
		goto r
	}
	wG = m.G1
	ae9 = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[155])))
	afa = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[126])))
	afb = m.Env.PyDict_SetItem(m, aC, ae9, afa)
	a = m.M
	if afb < 0 {
		goto r
	}
	wH = m.G1
	afc = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[156])))
	afd = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[157])))
	afe = m.Env.PyDict_SetItem(m, aC, afc, afd)
	a = m.M
	if afe < 0 {
		goto r
	}
	wI = m.G1
	aff = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[158])))
	afg = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[126])))
	afh = m.Env.PyDict_SetItem(m, aC, aff, afg)
	a = m.M
	if afh < 0 {
		goto r
	}
	wJ = m.G1
	afi = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[159])))
	afj = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[126])))
	afk = m.Env.PyDict_SetItem(m, aC, afi, afj)
	a = m.M
	if afk < 0 {
		goto r
	}
	wK = m.G1
	afl = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[160])))
	afm = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[126])))
	afn = m.Env.PyDict_SetItem(m, aC, afl, afm)
	a = m.M
	if afn < 0 {
		goto r
	}
	wL = m.G1
	afo = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[167])))
	afp = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[168])))
	afq = m.Env.PyDict_SetItem(m, aC, afo, afp)
	a = m.M
	if afq < 0 {
		goto r
	}
	wM = m.G1
	afr = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[175])))
	afs = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[176])))
	aft = m.Env.PyDict_SetItem(m, aC, afr, afs)
	a = m.M
	if aft < 0 {
		goto r
	}
	afu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	afv = m.G9
	afw = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(afw)+uint32(_consts[163])))
	if afu != afv {
		goto ic
	}
	afx = m.Env.PyDict_SetItem(m, c, wN, aC)
	a = m.M
	wO = afx
id:
	if wO < 0 {
		goto r
	}
	wP = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < wP {
		goto di
	}
	wQ = wP + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = wQ
	if wQ != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
di:
	afz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	afA = m.G9
	wR = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[177])))
	wT = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[178])))
	if afz != afA {
		goto ie
	}
	afB = m.Env.PyDict_SetItem(m, c, wT, wS)
	a = m.M
	wU = afB
ig:
	iR = 0
	if iR <= wU {
		goto ih
	}
	wV = 0
	aE = e
	aF = wV
	aG = c
	aH = d
	aI = iR
	aJ = wV
	aK = 168
	goto q
r:
	iz = 0
	f = e
	i = iz
	j = iz
	k = c
	l = iz
	n = d
	o = iz
	p = iz
	q = 99
	r = aC
	s = iz
	goto a
ic:
	afy = m.Env.PyObject_SetItem(m, c, wN, aC)
	a = m.M
	wO = afy
	goto id
ie:
	afC = m.Env.PyObject_SetItem(m, c, wT, wS)
	a = m.M
	wU = afC
	goto ig
ih:
	K = m.Env.X_PyDict_NewPresized(m, int32(15))
	a = m.M
	if K == 0 {
		aL = e
		aM = 0
		aN = c
		aO = d
		aP = iR
		aQ = 203
		goto s
	}
	afD = m.G1
	afE = *(*int32)(unsafe.Add(a, uint32(afD)+uint32(_consts[30])))
	dL = Fn7536(m, afE)
	a = m.M
	if dL == 0 {
		pp = e
		pq = 0
		pr = c
		ps = d
		pt = iR
		pu = 203
		pv = K
		goto c7
	}
	afF = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(afF)+uint32(_consts[179])))
	afG = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	wX = *(*int32)(unsafe.Add(a, uint32(afG)+72))
	if wX == 0 {
		goto ii
	}
	afH = m.T0[wX].(func(*base.Module, int32, int32) int32)(m, dL, wW)
	a = m.M
	e4 = afH
ij:
	if e4 != 0 {
		goto ik
	}
	ms = 0
	f = e
	i = ms
	j = ms
	k = c
	l = ms
	n = d
	o = iR
	p = ms
	q = 203
	r = K
	s = dL
	goto a
ii:
	afI = m.Env.PyObject_GetAttr(m, dL, wW)
	a = m.M
	e4 = afI
	goto ij
ik:
	wY = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < wY {
		goto dj
	}
	wZ = wY + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = wZ
	if wZ != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
dj:
	afJ = m.G1
	afK = *(*int32)(unsafe.Add(a, uint32(afJ)+uint32(_consts[139])))
	afL = m.Env.PyDict_SetItem(m, K, afK, e4)
	a = m.M
	if !(0 <= afL) {
		iS = 0
		f = e
		i = iS
		j = e4
		k = c
		l = iS
		n = d
		o = iS
		p = iS
		q = 203
		r = K
		s = iS
		goto a
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < w0 {
		goto dk
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = w1
	if w1 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
dk:
	afM = m.G1
	afN = *(*int32)(unsafe.Add(a, uint32(afM)+uint32(_consts[43])))
	dM = Fn7536(m, afN)
	a = m.M
	if dM == 0 {
		U = e
		V = c
		W = d
		X = 204
		Y = K
		goto d
	}
	afO = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(afO)+uint32(_consts[180])))
	afP = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	w3 = *(*int32)(unsafe.Add(a, uint32(afP)+72))
	if w3 == 0 {
		goto il
	}
	afQ = m.T0[w3].(func(*base.Module, int32, int32) int32)(m, dM, w2)
	a = m.M
	e5 = afQ
im:
	if e5 != 0 {
		goto in
	}
	iT = 0
	f = e
	i = iT
	j = dM
	k = c
	l = iT
	n = d
	o = iT
	p = iT
	q = 204
	r = K
	s = iT
	goto a
il:
	afR = m.Env.PyObject_GetAttr(m, dM, w2)
	a = m.M
	e5 = afR
	goto im
in:
	w4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < w4 {
		goto dl
	}
	w5 = w4 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = w5
	if w5 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
dl:
	afS = m.G1
	afT = *(*int32)(unsafe.Add(a, uint32(afS)+uint32(_consts[129])))
	afU = m.Env.PyDict_SetItem(m, K, afT, e5)
	a = m.M
	if !(0 <= afU) {
		iU = 0
		f = e
		i = iU
		j = iU
		k = c
		l = iU
		n = d
		o = iU
		p = iU
		q = 203
		r = K
		s = e5
		goto a
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < w6 {
		goto dm
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = w7
	if w7 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
dm:
	afV = m.G1
	afW = *(*int32)(unsafe.Add(a, uint32(afV)+uint32(_consts[43])))
	dN = Fn7536(m, afW)
	a = m.M
	if dN == 0 {
		U = e
		V = c
		W = d
		X = 205
		Y = K
		goto d
	}
	afX = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(afX)+uint32(_consts[181])))
	afY = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	w9 = *(*int32)(unsafe.Add(a, uint32(afY)+72))
	if w9 == 0 {
		goto io
	}
	afZ = m.T0[w9].(func(*base.Module, int32, int32) int32)(m, dN, w8)
	a = m.M
	e6 = afZ
ip:
	if e6 != 0 {
		goto iq
	}
	iV = 0
	f = e
	i = iV
	j = iV
	k = c
	l = iV
	n = d
	o = iV
	p = iV
	q = 205
	r = K
	s = dN
	goto a
io:
	af0 = m.Env.PyObject_GetAttr(m, dN, w8)
	a = m.M
	e6 = af0
	goto ip
iq:
	xa = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < xa {
		goto dn
	}
	xb = xa + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = xb
	if xb != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
dn:
	af1 = m.G1
	af2 = *(*int32)(unsafe.Add(a, uint32(af1)+uint32(_consts[131])))
	af3 = m.Env.PyDict_SetItem(m, K, af2, e6)
	a = m.M
	if !(0 <= af3) {
		iW = 0
		f = e
		i = iW
		j = e6
		k = c
		l = iW
		n = d
		o = iW
		p = iW
		q = 203
		r = K
		s = iW
		goto a
	}
	xc = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < xc {
		goto do
	}
	xd = xc + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = xd
	if xd != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
do:
	af4 = m.G1
	af5 = *(*int32)(unsafe.Add(a, uint32(af4)+uint32(_consts[43])))
	dO = Fn7536(m, af5)
	a = m.M
	if dO == 0 {
		U = e
		V = c
		W = d
		X = 206
		Y = K
		goto d
	}
	af6 = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(af6)+uint32(_consts[182])))
	af7 = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	xf = *(*int32)(unsafe.Add(a, uint32(af7)+72))
	if xf == 0 {
		goto ir
	}
	af8 = m.T0[xf].(func(*base.Module, int32, int32) int32)(m, dO, xe)
	a = m.M
	e7 = af8
is:
	if e7 != 0 {
		goto it
	}
	iX = 0
	f = e
	i = iX
	j = dO
	k = c
	l = iX
	n = d
	o = iX
	p = iX
	q = 206
	r = K
	s = iX
	goto a
ir:
	af9 = m.Env.PyObject_GetAttr(m, dO, xe)
	a = m.M
	e7 = af9
	goto is
it:
	xg = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < xg {
		goto dp
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = xh
	if xh != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
dp:
	aga = m.G1
	agb = *(*int32)(unsafe.Add(a, uint32(aga)+uint32(_consts[133])))
	agc = m.Env.PyDict_SetItem(m, K, agb, e7)
	a = m.M
	if !(0 <= agc) {
		iY = 0
		f = e
		i = iY
		j = iY
		k = c
		l = iY
		n = d
		o = iY
		p = iY
		q = 203
		r = K
		s = e7
		goto a
	}
	xi = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < xi {
		goto dq
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = xj
	if xj != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
dq:
	agd = m.G1
	age = *(*int32)(unsafe.Add(a, uint32(agd)+uint32(_consts[43])))
	dP = Fn7536(m, age)
	a = m.M
	if dP == 0 {
		U = e
		V = c
		W = d
		X = 207
		Y = K
		goto d
	}
	agf = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(agf)+uint32(_consts[183])))
	agg = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	xl = *(*int32)(unsafe.Add(a, uint32(agg)+72))
	if xl == 0 {
		goto iu
	}
	agh = m.T0[xl].(func(*base.Module, int32, int32) int32)(m, dP, xk)
	a = m.M
	e8 = agh
iv:
	if e8 != 0 {
		goto iw
	}
	iZ = 0
	f = e
	i = iZ
	j = iZ
	k = c
	l = iZ
	n = d
	o = iZ
	p = iZ
	q = 207
	r = K
	s = dP
	goto a
iu:
	agi = m.Env.PyObject_GetAttr(m, dP, xk)
	a = m.M
	e8 = agi
	goto iv
iw:
	xm = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < xm {
		goto dr
	}
	xn = xm + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = xn
	if xn != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
dr:
	agj = m.G1
	agk = *(*int32)(unsafe.Add(a, uint32(agj)+uint32(_consts[135])))
	agl = m.Env.PyDict_SetItem(m, K, agk, e8)
	a = m.M
	if !(0 <= agl) {
		i0 = 0
		f = e
		i = i0
		j = e8
		k = c
		l = i0
		n = d
		o = i0
		p = i0
		q = 203
		r = K
		s = i0
		goto a
	}
	xo = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < xo {
		goto ds
	}
	xp = xo + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = xp
	if xp != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
ds:
	agm = m.G1
	agn = *(*int32)(unsafe.Add(a, uint32(agm)+uint32(_consts[43])))
	dQ = Fn7536(m, agn)
	a = m.M
	if dQ == 0 {
		U = e
		V = c
		W = d
		X = 208
		Y = K
		goto d
	}
	ago = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(ago)+uint32(_consts[184])))
	agp = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	xr = *(*int32)(unsafe.Add(a, uint32(agp)+72))
	if xr == 0 {
		goto ix
	}
	agq = m.T0[xr].(func(*base.Module, int32, int32) int32)(m, dQ, xq)
	a = m.M
	e9 = agq
iy:
	if e9 != 0 {
		goto iz
	}
	i1 = 0
	f = e
	i = i1
	j = dQ
	k = c
	l = i1
	n = d
	o = i1
	p = i1
	q = 208
	r = K
	s = i1
	goto a
ix:
	agr = m.Env.PyObject_GetAttr(m, dQ, xq)
	a = m.M
	e9 = agr
	goto iy
iz:
	xs = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < xs {
		goto dt
	}
	xt = xs + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = xt
	if xt != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
dt:
	ags = m.G1
	agt = *(*int32)(unsafe.Add(a, uint32(ags)+uint32(_consts[137])))
	agu = m.Env.PyDict_SetItem(m, K, agt, e9)
	a = m.M
	if !(0 <= agu) {
		i2 = 0
		f = e
		i = i2
		j = i2
		k = c
		l = i2
		n = d
		o = i2
		p = i2
		q = 203
		r = K
		s = e9
		goto a
	}
	xu = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < xu {
		goto du
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = xv
	if xv != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
du:
	agv = m.G1
	agw = *(*int32)(unsafe.Add(a, uint32(agv)+uint32(_consts[43])))
	dR = Fn7536(m, agw)
	a = m.M
	if dR == 0 {
		U = e
		V = c
		W = d
		X = 209
		Y = K
		goto d
	}
	agx = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(agx)+uint32(_consts[185])))
	agy = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	xx = *(*int32)(unsafe.Add(a, uint32(agy)+72))
	if xx == 0 {
		goto iA
	}
	agz = m.T0[xx].(func(*base.Module, int32, int32) int32)(m, dR, xw)
	a = m.M
	fa = agz
iB:
	if fa != 0 {
		goto iC
	}
	i3 = 0
	f = e
	i = i3
	j = i3
	k = c
	l = i3
	n = d
	o = i3
	p = i3
	q = 209
	r = K
	s = dR
	goto a
iA:
	agA = m.Env.PyObject_GetAttr(m, dR, xw)
	a = m.M
	fa = agA
	goto iB
iC:
	xy = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < xy {
		goto dv
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = xz
	if xz != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
dv:
	agB = m.G1
	agC = *(*int32)(unsafe.Add(a, uint32(agB)+uint32(_consts[140])))
	agD = m.Env.PyDict_SetItem(m, K, agC, fa)
	a = m.M
	if !(0 <= agD) {
		i4 = 0
		f = e
		i = i4
		j = fa
		k = c
		l = i4
		n = d
		o = i4
		p = i4
		q = 203
		r = K
		s = i4
		goto a
	}
	xA = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < xA {
		goto dw
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = xB
	if xB != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
dw:
	agE = m.G1
	agF = *(*int32)(unsafe.Add(a, uint32(agE)+uint32(_consts[43])))
	dS = Fn7536(m, agF)
	a = m.M
	if dS == 0 {
		U = e
		V = c
		W = d
		X = 210
		Y = K
		goto d
	}
	agG = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(agG)+uint32(_consts[186])))
	agH = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	xD = *(*int32)(unsafe.Add(a, uint32(agH)+72))
	if xD == 0 {
		goto iD
	}
	agI = m.T0[xD].(func(*base.Module, int32, int32) int32)(m, dS, xC)
	a = m.M
	fb = agI
iE:
	if fb != 0 {
		goto iF
	}
	i5 = 0
	f = e
	i = i5
	j = dS
	k = c
	l = i5
	n = d
	o = i5
	p = i5
	q = 210
	r = K
	s = i5
	goto a
iD:
	agJ = m.Env.PyObject_GetAttr(m, dS, xC)
	a = m.M
	fb = agJ
	goto iE
iF:
	xE = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < xE {
		goto dx
	}
	xF = xE + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = xF
	if xF != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
dx:
	agK = m.G1
	agL = *(*int32)(unsafe.Add(a, uint32(agK)+uint32(_consts[141])))
	agM = m.Env.PyDict_SetItem(m, K, agL, fb)
	a = m.M
	if !(0 <= agM) {
		i6 = 0
		f = e
		i = i6
		j = i6
		k = c
		l = i6
		n = d
		o = i6
		p = i6
		q = 203
		r = K
		s = fb
		goto a
	}
	xG = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < xG {
		goto dy
	}
	xH = xG + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = xH
	if xH != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
dy:
	agN = m.G1
	agO = *(*int32)(unsafe.Add(a, uint32(agN)+uint32(_consts[142])))
	agP = m.G5
	agQ = m.Env.PyDict_SetItem(m, K, agO, agP)
	a = m.M
	if agQ < 0 {
		goto X
	}
	agR = m.G1
	agS = *(*int32)(unsafe.Add(a, uint32(agR)+uint32(_consts[30])))
	dT = Fn7536(m, agS)
	a = m.M
	if dT != 0 {
		goto iG
	}
	U = e
	V = c
	W = d
	X = 212
	Y = K
	goto d
X:
	U = e
	V = c
	W = d
	X = 203
	Y = K
	goto d
iG:
	agT = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(agT)+uint32(_consts[187])))
	agU = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	xJ = *(*int32)(unsafe.Add(a, uint32(agU)+72))
	if xJ == 0 {
		goto iH
	}
	agV = m.T0[xJ].(func(*base.Module, int32, int32) int32)(m, dT, xI)
	a = m.M
	fc = agV
iI:
	if fc != 0 {
		goto iJ
	}
	i7 = 0
	f = e
	i = i7
	j = i7
	k = c
	l = i7
	n = d
	o = i7
	p = i7
	q = 212
	r = K
	s = dT
	goto a
iH:
	agW = m.Env.PyObject_GetAttr(m, dT, xI)
	a = m.M
	fc = agW
	goto iI
iJ:
	xK = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < xK {
		goto dz
	}
	xL = xK + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = xL
	if xL != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
dz:
	agX = m.G1
	agY = *(*int32)(unsafe.Add(a, uint32(agX)+uint32(_consts[144])))
	agZ = m.Env.PyDict_SetItem(m, K, agY, fc)
	a = m.M
	if !(0 <= agZ) {
		i8 = 0
		f = e
		i = i8
		j = fc
		k = c
		l = i8
		n = d
		o = i8
		p = i8
		q = 203
		r = K
		s = i8
		goto a
	}
	xM = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < xM {
		goto dA
	}
	xN = xM + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = xN
	if xN != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
dA:
	ag0 = m.G1
	ag1 = *(*int32)(unsafe.Add(a, uint32(ag0)+uint32(_consts[145])))
	ag2 = m.G5
	ag3 = m.Env.PyDict_SetItem(m, K, ag1, ag2)
	a = m.M
	if ag3 < 0 {
		goto X
	}
	ag4 = m.G1
	ag5 = *(*int32)(unsafe.Add(a, uint32(ag4)+uint32(_consts[146])))
	ag6 = m.G5
	ag7 = m.Env.PyDict_SetItem(m, K, ag5, ag6)
	a = m.M
	if ag7 < 0 {
		goto X
	}
	ag8 = m.G1
	ag9 = *(*int32)(unsafe.Add(a, uint32(ag8)+uint32(_consts[147])))
	aha = m.G5
	ahb = m.Env.PyDict_SetItem(m, K, ag9, aha)
	a = m.M
	if ahb < 0 {
		goto X
	}
	ahc = m.G1
	ahd = *(*int32)(unsafe.Add(a, uint32(ahc)+uint32(_consts[161])))
	ahe = m.G5
	ahf = m.Env.PyDict_SetItem(m, K, ahd, ahe)
	a = m.M
	if ahf < 0 {
		goto X
	}
	ahg = m.G1
	ahh = *(*int32)(unsafe.Add(a, uint32(ahg)+uint32(_consts[30])))
	dU = Fn7536(m, ahh)
	a = m.M
	if dU == 0 {
		U = e
		V = c
		W = d
		X = 217
		Y = K
		goto d
	}
	ahi = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(ahi)+uint32(_consts[188])))
	ahj = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	xP = *(*int32)(unsafe.Add(a, uint32(ahj)+72))
	if xP == 0 {
		goto iK
	}
	ahk = m.T0[xP].(func(*base.Module, int32, int32) int32)(m, dU, xO)
	a = m.M
	fd = ahk
iL:
	if fd != 0 {
		goto iM
	}
	i9 = 0
	f = e
	i = i9
	j = dU
	k = c
	l = i9
	n = d
	o = i9
	p = i9
	q = 217
	r = K
	s = i9
	goto a
iK:
	ahl = m.Env.PyObject_GetAttr(m, dU, xO)
	a = m.M
	fd = ahl
	goto iL
iM:
	xQ = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < xQ {
		goto dB
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = xR
	if xR != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
dB:
	ahm = m.G1
	ahn = *(*int32)(unsafe.Add(a, uint32(ahm)+uint32(_consts[162])))
	aho = m.Env.PyDict_SetItem(m, K, ahn, fd)
	a = m.M
	if !(0 <= aho) {
		ja = 0
		f = e
		i = ja
		j = ja
		k = c
		l = ja
		n = d
		o = ja
		p = ja
		q = 203
		r = K
		s = fd
		goto a
	}
	xS = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < xS {
		goto dC
	}
	xT = xS + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = xT
	if xT != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
dC:
	ahp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ahq = m.G9
	ahr = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(ahr)+uint32(_consts[175])))
	if ahp != ahq {
		goto iN
	}
	ahs = m.Env.PyDict_SetItem(m, c, xU, K)
	a = m.M
	xV = ahs
iO:
	xW = 0
	if xW <= xV {
		goto iP
	}
	Uv = e
	Uw = c
	Ux = d
	Uy = xW
	Uz = 202
	UA = K
	goto hZ
iN:
	aht = m.Env.PyObject_SetItem(m, c, xU, K)
	a = m.M
	xV = aht
	goto iO
iP:
	xX = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < xX {
		goto dD
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = xY
	if xY != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
dD:
	au = 220
	u = m.Env.X_PyDict_NewPresized(m, int32(39))
	a = m.M
	if u == 0 {
		oa = 0
		aE = e
		aF = oa
		aG = c
		aH = d
		aI = oa
		aJ = oa
		aK = au
		goto q
	}
	xZ = m.G1
	ahu = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[108])))
	ahv = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[166])))
	ahw = m.Env.PyDict_SetItem(m, u, ahu, ahv)
	a = m.M
	if ahw < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x0 = m.G1
	ahx = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[174])))
	ahy = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[33])))
	ahz = m.Env.PyDict_SetItem(m, u, ahx, ahy)
	a = m.M
	if ahz < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x1 = m.G1
	ahA = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[110])))
	ahB = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[111])))
	ahC = m.Env.PyDict_SetItem(m, u, ahA, ahB)
	a = m.M
	if ahC < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x2 = m.G1
	ahD = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[112])))
	ahE = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[113])))
	ahF = m.Env.PyDict_SetItem(m, u, ahD, ahE)
	a = m.M
	if ahF < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x3 = m.G1
	ahG = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[114])))
	ahH = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[115])))
	ahI = m.Env.PyDict_SetItem(m, u, ahG, ahH)
	a = m.M
	if ahI < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x4 = m.G1
	ahJ = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[116])))
	ahK = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[117])))
	ahL = m.Env.PyDict_SetItem(m, u, ahJ, ahK)
	a = m.M
	if ahL < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x5 = m.G1
	ahM = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[118])))
	ahN = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[113])))
	ahO = m.Env.PyDict_SetItem(m, u, ahM, ahN)
	a = m.M
	if ahO < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x6 = m.G1
	ahP = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[119])))
	ahQ = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[113])))
	ahR = m.Env.PyDict_SetItem(m, u, ahP, ahQ)
	a = m.M
	if ahR < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x7 = m.G1
	ahS = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[120])))
	ahT = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[121])))
	ahU = m.Env.PyDict_SetItem(m, u, ahS, ahT)
	a = m.M
	if ahU < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x8 = m.G1
	ahV = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[122])))
	ahW = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[113])))
	ahX = m.Env.PyDict_SetItem(m, u, ahV, ahW)
	a = m.M
	if ahX < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x9 = m.G1
	ahY = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[123])))
	ahZ = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[124])))
	ah0 = m.Env.PyDict_SetItem(m, u, ahY, ahZ)
	a = m.M
	if ah0 < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	ya = m.G1
	ah1 = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[125])))
	ah2 = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[126])))
	ah3 = m.Env.PyDict_SetItem(m, u, ah1, ah2)
	a = m.M
	if ah3 < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yb = m.G1
	ah4 = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[127])))
	ah5 = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[128])))
	ah6 = m.Env.PyDict_SetItem(m, u, ah4, ah5)
	a = m.M
	if ah6 < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yc = m.G1
	ah7 = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[149])))
	ah8 = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[150])))
	ah9 = m.Env.PyDict_SetItem(m, u, ah7, ah8)
	a = m.M
	if ah9 < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yd = m.G1
	aia = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[52])))
	aib = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[151])))
	aic = m.Env.PyDict_SetItem(m, u, aia, aib)
	a = m.M
	if aic < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	ye = m.G1
	aid = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[152])))
	aie = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[153])))
	aif = m.Env.PyDict_SetItem(m, u, aid, aie)
	a = m.M
	if aif < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yf = m.G1
	aig = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[154])))
	aih = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[126])))
	aii = m.Env.PyDict_SetItem(m, u, aig, aih)
	a = m.M
	if aii < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yg = m.G1
	aij = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[155])))
	aik = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[126])))
	ail = m.Env.PyDict_SetItem(m, u, aij, aik)
	a = m.M
	if ail < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yh = m.G1
	aim = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[156])))
	ain = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[157])))
	aio = m.Env.PyDict_SetItem(m, u, aim, ain)
	a = m.M
	if aio < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yi = m.G1
	aip = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[158])))
	aiq = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[126])))
	air = m.Env.PyDict_SetItem(m, u, aip, aiq)
	a = m.M
	if air < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yj = m.G1
	ais = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[159])))
	ait = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[126])))
	aiu = m.Env.PyDict_SetItem(m, u, ais, ait)
	a = m.M
	if aiu < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yk = m.G1
	aiv = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[160])))
	aiw = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[126])))
	aix = m.Env.PyDict_SetItem(m, u, aiv, aiw)
	a = m.M
	if aix < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yl = m.G1
	aiy = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[142])))
	aiz = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[143])))
	aiA = m.Env.PyDict_SetItem(m, u, aiy, aiz)
	a = m.M
	if aiA < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	ym = m.G1
	aiB = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[161])))
	aiC = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[126])))
	aiD = m.Env.PyDict_SetItem(m, u, aiB, aiC)
	a = m.M
	if aiD < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yn = m.G1
	aiE = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[139])))
	aiF = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[126])))
	aiG = m.Env.PyDict_SetItem(m, u, aiE, aiF)
	a = m.M
	if aiG < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yo = m.G1
	aiH = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[129])))
	aiI = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[130])))
	aiJ = m.Env.PyDict_SetItem(m, u, aiH, aiI)
	a = m.M
	if aiJ < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yp = m.G1
	aiK = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[131])))
	aiL = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[132])))
	aiM = m.Env.PyDict_SetItem(m, u, aiK, aiL)
	a = m.M
	if aiM < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yq = m.G1
	aiN = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[133])))
	aiO = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[134])))
	aiP = m.Env.PyDict_SetItem(m, u, aiN, aiO)
	a = m.M
	if aiP < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yr = m.G1
	aiQ = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[135])))
	aiR = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[136])))
	aiS = m.Env.PyDict_SetItem(m, u, aiQ, aiR)
	a = m.M
	if aiS < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	ys = m.G1
	aiT = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[137])))
	aiU = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[138])))
	aiV = m.Env.PyDict_SetItem(m, u, aiT, aiU)
	a = m.M
	if aiV < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yt = m.G1
	aiW = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[140])))
	aiX = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[115])))
	aiY = m.Env.PyDict_SetItem(m, u, aiW, aiX)
	a = m.M
	if aiY < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yu = m.G1
	aiZ = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[141])))
	ai0 = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[115])))
	ai1 = m.Env.PyDict_SetItem(m, u, aiZ, ai0)
	a = m.M
	if ai1 < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yv = m.G1
	ai2 = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[144])))
	ai3 = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[126])))
	ai4 = m.Env.PyDict_SetItem(m, u, ai2, ai3)
	a = m.M
	if ai4 < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yw = m.G1
	ai5 = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[145])))
	ai6 = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[115])))
	ai7 = m.Env.PyDict_SetItem(m, u, ai5, ai6)
	a = m.M
	if ai7 < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yx = m.G1
	ai8 = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[146])))
	ai9 = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[115])))
	aja = m.Env.PyDict_SetItem(m, u, ai8, ai9)
	a = m.M
	if aja < 0 {
		goto U
	}
	yy = m.G1
	ajb = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[147])))
	ajc = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[148])))
	ajd = m.Env.PyDict_SetItem(m, u, ajb, ajc)
	a = m.M
	if ajd < 0 {
		goto U
	}
	yz = m.G1
	aje = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[162])))
	ajf = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[126])))
	ajg = m.Env.PyDict_SetItem(m, u, aje, ajf)
	a = m.M
	if ajg < 0 {
		goto U
	}
	yA = m.G1
	ajh = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[189])))
	aji = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[33])))
	ajj = m.Env.PyDict_SetItem(m, u, ajh, aji)
	a = m.M
	if ajj < 0 {
		goto U
	}
	yB = m.G1
	ajk = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[190])))
	ajl = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[191])))
	ajm = m.Env.PyDict_SetItem(m, u, ajk, ajl)
	a = m.M
	if ajm < 0 {
		goto U
	}
	jb = m.G1
	ob = 0
	ajn = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[192])))
	ajo = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[106])))
	ajp = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[1])))
	ajq = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[193])))
	O = Fn7544(m, jb+839360, ob, ajn, ob, ajo, ajp, ajq)
	a = m.M
	if O == ob {
		goto U
	}
	ajr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	oc = 0
	ajs = m.G1
	ajt = *(*int32)(unsafe.Add(a, uint32(ajs)+uint32(_consts[194])))
	yC = m.Env.PyObject_CallObject(m, ajt, oc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+56)) = yC
	if yC != 0 {
		goto iQ
	}
	mt = 0
	f = e
	i = mt
	j = mt
	k = c
	l = mt
	n = d
	o = oc
	p = mt
	q = au
	r = u
	s = O
	goto a
U:
	iy = 0
	f = e
	i = iy
	j = iy
	k = c
	l = iy
	n = d
	o = iy
	p = iy
	q = au
	r = u
	s = iy
	goto a
iQ:
	aju = m.G1
	ajv = *(*int32)(unsafe.Add(a, uint32(aju)+uint32(_consts[100])))
	yD = Fn7536(m, ajv)
	a = m.M
	if yD != 0 {
		goto iR
	}
	aw = 223
k:
	nd = 0
	f = e
	i = nd
	j = nd
	k = c
	l = nd
	n = d
	o = oc
	p = nd
	q = aw
	r = u
	s = O
	goto a
iR:
	ajw = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajw)+8)) = yD
	ajx = m.G1
	ajy = *(*int32)(unsafe.Add(a, uint32(ajx)+uint32(_consts[100])))
	yE = Fn7536(m, ajy)
	a = m.M
	if yE == 0 {
		aw = 224
		goto k
	}
	ajz = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajz)+12)) = yE
	ajA = m.G1
	ajB = *(*int32)(unsafe.Add(a, uint32(ajA)+uint32(_consts[100])))
	yF = Fn7536(m, ajB)
	a = m.M
	if yF == 0 {
		aw = 225
		goto k
	}
	ajC = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajC)+16)) = yF
	ajD = m.G1
	ajE = *(*int32)(unsafe.Add(a, uint32(ajD)+uint32(_consts[100])))
	yG = Fn7536(m, ajE)
	a = m.M
	if yG == 0 {
		aw = 226
		goto k
	}
	ajF = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajF)+20)) = yG
	ajG = m.G1
	ajH = *(*int32)(unsafe.Add(a, uint32(ajG)+uint32(_consts[100])))
	yH = Fn7536(m, ajH)
	a = m.M
	if yH == 0 {
		aw = 227
		goto k
	}
	ajI = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajI)+24)) = yH
	ajJ = m.G1
	ajK = *(*int32)(unsafe.Add(a, uint32(ajJ)+uint32(_consts[100])))
	yI = Fn7536(m, ajK)
	a = m.M
	if yI == 0 {
		aw = 228
		goto k
	}
	ajL = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajL)+28)) = yI
	ajM = m.G1
	ajN = *(*int32)(unsafe.Add(a, uint32(ajM)+uint32(_consts[100])))
	yJ = Fn7536(m, ajN)
	a = m.M
	if yJ == 0 {
		aw = 229
		goto k
	}
	ajO = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajO)+32)) = yJ
	ajP = m.G1
	ajQ = *(*int32)(unsafe.Add(a, uint32(ajP)+uint32(_consts[100])))
	yK = Fn7536(m, ajQ)
	a = m.M
	if yK == 0 {
		aw = 230
		goto k
	}
	ajR = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajR)+36)) = yK
	ajS = m.G1
	ajT = *(*int32)(unsafe.Add(a, uint32(ajS)+uint32(_consts[100])))
	yL = Fn7536(m, ajT)
	a = m.M
	if yL == 0 {
		aw = 231
		goto k
	}
	ajU = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajU)+40)) = yL
	ajV = m.G1
	ajW = *(*int32)(unsafe.Add(a, uint32(ajV)+uint32(_consts[100])))
	yM = Fn7536(m, ajW)
	a = m.M
	if yM == 0 {
		aw = 232
		goto k
	}
	ajX = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajX)+44)) = yM
	ajY = m.G1
	ajZ = *(*int32)(unsafe.Add(a, uint32(ajY)+uint32(_consts[100])))
	yN = Fn7536(m, ajZ)
	a = m.M
	if yN == 0 {
		aw = 233
		goto k
	}
	aj0 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(aj0)+48)) = yN
	aj1 = m.G1
	aj2 = *(*int32)(unsafe.Add(a, uint32(aj1)+uint32(_consts[100])))
	yO = Fn7536(m, aj2)
	a = m.M
	if yO == 0 {
		aw = 234
		goto k
	}
	aj3 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(aj3)+52)) = yO
	aj4 = m.G1
	aj5 = *(*int32)(unsafe.Add(a, uint32(aj4)+uint32(_consts[100])))
	yP = Fn7536(m, aj5)
	a = m.M
	if yP == 0 {
		aw = 235
		goto k
	}
	aj6 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(aj6)+56)) = yP
	aj7 = m.G1
	aj8 = *(*int32)(unsafe.Add(a, uint32(aj7)+uint32(_consts[100])))
	yQ = Fn7536(m, aj8)
	a = m.M
	if yQ == 0 {
		aw = 236
		goto k
	}
	aj9 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(aj9)+60)) = yQ
	aka = m.G1
	akb = *(*int32)(unsafe.Add(a, uint32(aka)+uint32(_consts[100])))
	yR = Fn7536(m, akb)
	a = m.M
	if yR == 0 {
		aw = 237
		goto k
	}
	akc = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akc)+64)) = yR
	akd = m.G1
	ake = *(*int32)(unsafe.Add(a, uint32(akd)+uint32(_consts[100])))
	yS = Fn7536(m, ake)
	a = m.M
	if yS == 0 {
		aw = 238
		goto k
	}
	akf = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akf)+68)) = yS
	akg = m.G1
	akh = *(*int32)(unsafe.Add(a, uint32(akg)+uint32(_consts[100])))
	yT = Fn7536(m, akh)
	a = m.M
	if yT == 0 {
		aw = 239
		goto k
	}
	aki = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(aki)+72)) = yT
	akj = m.G1
	akk = *(*int32)(unsafe.Add(a, uint32(akj)+uint32(_consts[100])))
	yU = Fn7536(m, akk)
	a = m.M
	if yU == 0 {
		aw = 240
		goto k
	}
	akl = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akl)+76)) = yU
	akm = m.G1
	akn = *(*int32)(unsafe.Add(a, uint32(akm)+uint32(_consts[100])))
	yV = Fn7536(m, akn)
	a = m.M
	if yV == 0 {
		aw = 241
		goto k
	}
	ako = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ako)+80)) = yV
	akp = m.G1
	akq = *(*int32)(unsafe.Add(a, uint32(akp)+uint32(_consts[100])))
	yW = Fn7536(m, akq)
	a = m.M
	if yW == 0 {
		aw = 242
		goto k
	}
	akr = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akr)+84)) = yW
	aks = m.G1
	akt = *(*int32)(unsafe.Add(a, uint32(aks)+uint32(_consts[100])))
	yX = Fn7536(m, akt)
	a = m.M
	if yX == 0 {
		aw = 243
		goto k
	}
	aku = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(aku)+88)) = yX
	akv = m.G1
	akw = *(*int32)(unsafe.Add(a, uint32(akv)+uint32(_consts[100])))
	yY = Fn7536(m, akw)
	a = m.M
	if yY == 0 {
		aw = 244
		goto k
	}
	akx = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akx)+92)) = yY
	aky = m.G1
	akz = *(*int32)(unsafe.Add(a, uint32(aky)+uint32(_consts[100])))
	yZ = Fn7536(m, akz)
	a = m.M
	if yZ == 0 {
		aw = 246
		goto k
	}
	akA = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akA)+96)) = yZ
	akB = m.G1
	akC = *(*int32)(unsafe.Add(a, uint32(akB)+uint32(_consts[100])))
	y0 = Fn7536(m, akC)
	a = m.M
	if y0 == 0 {
		aw = 247
		goto k
	}
	akD = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akD)+100)) = y0
	akE = m.G1
	akF = *(*int32)(unsafe.Add(a, uint32(akE)+uint32(_consts[100])))
	y1 = Fn7536(m, akF)
	a = m.M
	if y1 == 0 {
		aw = 248
		goto k
	}
	akG = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akG)+104)) = y1
	akH = m.G1
	akI = *(*int32)(unsafe.Add(a, uint32(akH)+uint32(_consts[100])))
	y2 = Fn7536(m, akI)
	a = m.M
	if y2 == 0 {
		aw = 249
		goto k
	}
	akJ = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akJ)+108)) = y2
	akK = m.G1
	akL = *(*int32)(unsafe.Add(a, uint32(akK)+uint32(_consts[100])))
	y3 = Fn7536(m, akL)
	a = m.M
	if y3 == 0 {
		aw = 250
		goto k
	}
	akM = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akM)+112)) = y3
	akN = m.G1
	akO = *(*int32)(unsafe.Add(a, uint32(akN)+uint32(_consts[100])))
	y4 = Fn7536(m, akO)
	a = m.M
	if y4 == 0 {
		aw = 251
		goto k
	}
	akP = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akP)+116)) = y4
	akQ = m.G1
	akR = *(*int32)(unsafe.Add(a, uint32(akQ)+uint32(_consts[100])))
	y5 = Fn7536(m, akR)
	a = m.M
	if y5 == 0 {
		aw = 252
		goto k
	}
	akS = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akS)+120)) = y5
	akT = m.G1
	akU = *(*int32)(unsafe.Add(a, uint32(akT)+uint32(_consts[100])))
	y6 = Fn7536(m, akU)
	a = m.M
	if y6 == 0 {
		aw = 253
		goto k
	}
	akV = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akV)+124)) = y6
	akW = m.G1
	akX = *(*int32)(unsafe.Add(a, uint32(akW)+uint32(_consts[100])))
	y7 = Fn7536(m, akX)
	a = m.M
	if y7 == 0 {
		aw = 254
		goto k
	}
	akY = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akY)+128)) = y7
	akZ = m.G1
	ak0 = *(*int32)(unsafe.Add(a, uint32(akZ)+uint32(_consts[100])))
	y8 = Fn7536(m, ak0)
	a = m.M
	if y8 == 0 {
		aw = 255
		goto k
	}
	ak1 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ak1)+132)) = y8
	ak2 = m.G1
	ak3 = *(*int32)(unsafe.Add(a, uint32(ak2)+uint32(_consts[100])))
	y9 = Fn7536(m, ak3)
	a = m.M
	if y9 == 0 {
		aw = 256
		goto k
	}
	ak4 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ak4)+136)) = y9
	ak5 = m.G1
	ak6 = *(*int32)(unsafe.Add(a, uint32(ak5)+uint32(_consts[100])))
	za = Fn7536(m, ak6)
	a = m.M
	if za == 0 {
		aw = 257
		goto k
	}
	ak7 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ak7)+140)) = za
	ak8 = m.G1
	ak9 = *(*int32)(unsafe.Add(a, uint32(ak8)+uint32(_consts[100])))
	zb = Fn7536(m, ak9)
	a = m.M
	if zb == 0 {
		aw = 258
		goto k
	}
	ala = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ala)+144)) = zb
	alb = m.G1
	alc = *(*int32)(unsafe.Add(a, uint32(alb)+uint32(_consts[100])))
	zc = Fn7536(m, alc)
	a = m.M
	if zc == 0 {
		aw = 259
		goto k
	}
	ald = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ald)+148)) = zc
	ale = m.G1
	alf = *(*int32)(unsafe.Add(a, uint32(ale)+uint32(_consts[100])))
	zd = Fn7536(m, alf)
	a = m.M
	if zd == 0 {
		aw = 260
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = u
	alg = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(alg)+152)) = zd
	alh = m.G2
	*(*int32)(unsafe.Add(a, uint32(O)+72)) = alh + 4054
	jc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < jc {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = jc + 1
	if jc == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = jc
	if jc != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aH:
	ali = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alj = m.G9
	alk = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(alk)+uint32(_consts[195])))
	if ali != alj {
		goto iS
	}
	all = m.Env.PyDict_SetItem(m, c, ze, O)
	a = m.M
	zf = all
iT:
	if 0 <= zf {
		goto iU
	}
	hc = 0
	f = e
	i = hc
	j = hc
	k = c
	l = hc
	n = d
	o = hc
	p = hc
	q = au
	r = hc
	s = O
	goto a
iS:
	alm = m.Env.PyObject_SetItem(m, c, ze, O)
	a = m.M
	zf = alm
	goto iT
iU:
	zg = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < zg {
		goto dE
	}
	zh = zg + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = zh
	if zh != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
dE:
	dV = 462
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		a8 = dV
		goto A
	}
	zi = m.G1
	aln = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[174])))
	alo = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[33])))
	alp = m.Env.PyDict_SetItem(m, bw, aln, alo)
	a = m.M
	if alp < 0 {
		kX = bw
		kY = dV
		goto Y
	}
	zj = m.G1
	alq = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[189])))
	alr = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[196])))
	als = m.Env.PyDict_SetItem(m, bw, alq, alr)
	a = m.M
	if als < 0 {
		kX = bw
		kY = dV
		goto Y
	}
	zk = m.G1
	alt = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[190])))
	alu = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[172])))
	alv = m.Env.PyDict_SetItem(m, bw, alt, alu)
	a = m.M
	if alv < 0 {
		kX = bw
		kY = dV
		goto Y
	}
	jd = m.G1
	alw = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[197])))
	zl = 0
	alx = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[106])))
	aly = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[1])))
	alz = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[198])))
	bX = Fn7544(m, jd+839376, 1, alw, zl, alx, aly, alz)
	a = m.M
	if bX == zl {
		kX = bw
		kY = dV
		goto Y
	}
	alA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	od = 0
	alB = m.G1
	alC = *(*int32)(unsafe.Add(a, uint32(alB)+uint32(_consts[199])))
	zm = m.Env.PyObject_CallObject(m, alC, od)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+56)) = zm
	if zm != 0 {
		goto iV
	}
	zn = 0
	bc = e
	bd = zn
	be = bw
	bf = c
	bg = bX
	bh = d
	bi = zn
	bj = od
	bk = dV
	goto B
A:
	po = 0
	aE = e
	aF = po
	aG = c
	aH = d
	aI = po
	aJ = po
	aK = a8
	goto q
Y:
	nc = 0
	bc = e
	bd = nc
	be = kX
	bf = c
	bg = nc
	bh = d
	bi = nc
	bj = nc
	bk = kY
	goto B
iV:
	alD = m.G1
	alE = *(*int32)(unsafe.Add(a, uint32(alD)+uint32(_consts[46])))
	zo = Fn7536(m, alE)
	a = m.M
	if zo == 0 {
		zp = 0
		bc = e
		bd = zp
		be = bw
		bf = c
		bg = bX
		bh = d
		bi = zp
		bj = od
		bk = 463
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(bX)+76)) = bw
	alF = *(*int32)(unsafe.Add(a, uint32(bX)+56))
	*(*int32)(unsafe.Add(a, uint32(alF)+8)) = zo
	alG = m.G2
	*(*int32)(unsafe.Add(a, uint32(bX)+72)) = alG + 4055
	je = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < je {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = je + 1
	if je == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = je
	if je != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aI:
	zq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zq
	alH = m.G1
	alI = *(*int32)(unsafe.Add(a, uint32(alH)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
	fe = Fn7547(m, alI, b+52, -2147483647, zq)
	a = m.M
	zr = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < zr {
		goto dF
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = zs
	if zs != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
dF:
	if fe == 0 {
		bG = e
		bH = c
		bI = d
		bJ = dV
		goto G
	}
	alJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alK = m.G9
	alL = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(alL)+uint32(_consts[201])))
	if alJ != alK {
		goto iW
	}
	alM = m.Env.PyDict_SetItem(m, c, zt, fe)
	a = m.M
	zu = alM
iX:
	if 0 <= zu {
		goto iY
	}
	hd = 0
	f = e
	i = hd
	j = hd
	k = c
	l = hd
	n = d
	o = hd
	p = hd
	q = dV
	r = hd
	s = fe
	goto a
G:
	Ut = 0
	aL = bG
	aM = Ut
	aN = bH
	aO = bI
	aP = Ut
	aQ = bJ
	goto s
iW:
	alN = m.Env.PyObject_SetItem(m, c, zt, fe)
	a = m.M
	zu = alN
	goto iX
iY:
	zv = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < zv {
		goto dG
	}
	zw = zv + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = zw
	if zw != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
dG:
	jf = 490
	cq = m.Env.PyDict_New(m)
	a = m.M
	if cq == 0 {
		a8 = jf
		goto A
	}
	zx = m.G1
	alO = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[108])))
	alP = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[202])))
	alQ = m.Env.PyDict_SetItem(m, cq, alO, alP)
	a = m.M
	if alQ < 0 {
		goto ag
	}
	zy = m.G1
	alR = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[203])))
	alS = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[56])))
	alT = m.Env.PyDict_SetItem(m, cq, alR, alS)
	a = m.M
	if alT < 0 {
		goto ag
	}
	zz = m.G1
	alU = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[190])))
	alV = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[172])))
	alW = m.Env.PyDict_SetItem(m, cq, alU, alV)
	a = m.M
	if alW < 0 {
		goto ag
	}
	jg = m.G1
	alX = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[204])))
	zA = 0
	alY = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[106])))
	alZ = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[1])))
	al0 = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[205])))
	bY = Fn7544(m, jg+839392, 1, alX, zA, alY, alZ, al0)
	a = m.M
	if bY == zA {
		goto ag
	}
	al1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	al2 = m.G1
	al3 = *(*int32)(unsafe.Add(a, uint32(al2)+uint32(_consts[199])))
	zB = 0
	zC = m.Env.PyObject_CallObject(m, al3, zB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+56)) = zC
	if zC == zB {
		Us = jf
		goto iZ
	}
	al4 = m.G1
	al5 = *(*int32)(unsafe.Add(a, uint32(al4)+uint32(_consts[56])))
	dW = Fn7536(m, al5)
	a = m.M
	if dW != 0 {
		goto i0
	}
	Us = 491
iZ:
	nb = 0
	pi = nb
	pj = bY
	pk = nb
	pl = nb
	pm = nb
	pn = Us
dH:
	f = e
	i = pi
	j = pj
	k = c
	l = pk
	n = d
	o = pl
	p = pm
	q = pn
	r = cq
	s = 0
	goto a
ag:
	kW = 0
	pi = kW
	pj = kW
	pk = kW
	pl = kW
	pm = kW
	pn = jf
	goto dH
i0:
	al6 = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(al6)+uint32(_consts[206])))
	al7 = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	zE = *(*int32)(unsafe.Add(a, uint32(al7)+72))
	if zE == 0 {
		goto i1
	}
	al8 = m.T0[zE].(func(*base.Module, int32, int32) int32)(m, dW, zD)
	a = m.M
	oe = al8
i2:
	if oe != 0 {
		goto i3
	}
	of = 0
	pi = of
	pj = bY
	pk = of
	pl = of
	pm = dW
	pn = 491
	goto dH
i1:
	al9 = m.Env.PyObject_GetAttr(m, dW, zD)
	a = m.M
	oe = al9
	goto i2
i3:
	zF = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < zF {
		goto dI
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = zG
	if zG != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
dI:
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = cq
	ama = *(*int32)(unsafe.Add(a, uint32(bY)+56))
	*(*int32)(unsafe.Add(a, uint32(ama)+8)) = oe
	amb = m.G2
	*(*int32)(unsafe.Add(a, uint32(bY)+72)) = amb + 4056
	jh = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jh {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = jh + 1
	if jh == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = jh
	if jh != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aJ:
	zH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zH
	amc = m.G1
	amd = *(*int32)(unsafe.Add(a, uint32(amc)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	ff = Fn7547(m, amd, b+52, -2147483647, zH)
	a = m.M
	zI = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < zI {
		goto dJ
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = zJ
	if zJ != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dJ:
	if ff == 0 {
		bG = e
		bH = c
		bI = d
		bJ = jf
		goto G
	}
	ame = *(*int32)(unsafe.Add(a, uint32(c)+4))
	amf = m.G9
	amg = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(amg)+uint32(_consts[207])))
	if ame != amf {
		goto i4
	}
	amh = m.Env.PyDict_SetItem(m, c, zK, ff)
	a = m.M
	zL = amh
i5:
	if 0 <= zL {
		goto i6
	}
	he = 0
	f = e
	i = he
	j = he
	k = c
	l = he
	n = d
	o = he
	p = he
	q = jf
	r = he
	s = ff
	goto a
i4:
	ami = m.Env.PyObject_SetItem(m, c, zK, ff)
	a = m.M
	zL = ami
	goto i5
i6:
	zM = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < zM {
		goto dK
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = zN
	if zN != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
dK:
	ji = 550
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		a8 = ji
		goto A
	}
	zO = m.G1
	amj = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[108])))
	amk = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[202])))
	aml = m.Env.PyDict_SetItem(m, bB, amj, amk)
	a = m.M
	if aml < 0 {
		goto Z
	}
	zP = m.G1
	amm = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[174])))
	amn = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[33])))
	amo = m.Env.PyDict_SetItem(m, bB, amm, amn)
	a = m.M
	if amo < 0 {
		goto Z
	}
	zQ = m.G1
	amp = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[203])))
	amq = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[56])))
	amr = m.Env.PyDict_SetItem(m, bB, amp, amq)
	a = m.M
	if amr < 0 {
		goto Z
	}
	zR = m.G1
	ams = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[190])))
	amt = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[172])))
	amu = m.Env.PyDict_SetItem(m, bB, ams, amt)
	a = m.M
	if amu < 0 {
		goto Z
	}
	jj = m.G1
	amv = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[208])))
	zS = 0
	amw = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[106])))
	amx = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[1])))
	amy = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[209])))
	bZ = Fn7544(m, jj+839408, 1, amv, zS, amw, amx, amy)
	a = m.M
	if bZ == zS {
		goto Z
	}
	amz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	amA = m.G1
	amB = *(*int32)(unsafe.Add(a, uint32(amA)+uint32(_consts[199])))
	zT = 0
	zU = m.Env.PyObject_CallObject(m, amB, zT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+56)) = zU
	if zU == zT {
		Ur = ji
		goto i7
	}
	amC = m.G1
	amD = *(*int32)(unsafe.Add(a, uint32(amC)+uint32(_consts[56])))
	dX = Fn7536(m, amD)
	a = m.M
	if dX != 0 {
		goto i8
	}
	Ur = 552
i7:
	kV = 0
	f = e
	i = kV
	j = kV
	k = c
	l = bB
	n = d
	o = kV
	p = kV
	q = Ur
	r = bZ
	s = kV
	goto a
Z:
	ph = 0
	Vf = e
	Vg = ph
	Vh = c
	Vi = bB
	Vj = d
	Vk = ph
	Vl = ph
	Vm = ji
	goto bJ
i8:
	amE = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(amE)+uint32(_consts[206])))
	amF = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	zW = *(*int32)(unsafe.Add(a, uint32(amF)+72))
	if zW == 0 {
		goto i9
	}
	amG = m.T0[zW].(func(*base.Module, int32, int32) int32)(m, dX, zV)
	a = m.M
	og = amG
ja:
	if og != 0 {
		goto jb
	}
	mu = 0
	f = e
	i = mu
	j = mu
	k = c
	l = bB
	n = d
	o = dX
	p = mu
	q = 552
	r = bZ
	s = mu
	goto a
i9:
	amH = m.Env.PyObject_GetAttr(m, dX, zV)
	a = m.M
	og = amH
	goto ja
jb:
	zX = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < zX {
		goto dL
	}
	zY = zX + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = zY
	if zY != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
dL:
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = bB
	amI = *(*int32)(unsafe.Add(a, uint32(bZ)+56))
	*(*int32)(unsafe.Add(a, uint32(amI)+8)) = og
	amJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(bZ)+72)) = amJ + 4057
	jk = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jk {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = jk + 1
	if jk == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = jk
	if jk != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
aK:
	zZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zZ
	amK = m.G1
	amL = *(*int32)(unsafe.Add(a, uint32(amK)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	fg = Fn7547(m, amL, b+52, -2147483647, zZ)
	a = m.M
	z0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < z0 {
		goto dM
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = z1
	if z1 != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
dM:
	if fg == 0 {
		bG = e
		bH = c
		bI = d
		bJ = ji
		goto G
	}
	amM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	amN = m.G9
	amO = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(amO)+uint32(_consts[210])))
	if amM != amN {
		goto jc
	}
	amP = m.Env.PyDict_SetItem(m, c, z2, fg)
	a = m.M
	z3 = amP
jd:
	if 0 <= z3 {
		goto je
	}
	hf = 0
	f = e
	i = hf
	j = hf
	k = c
	l = hf
	n = d
	o = hf
	p = hf
	q = ji
	r = hf
	s = fg
	goto a
jc:
	amQ = m.Env.PyObject_SetItem(m, c, z2, fg)
	a = m.M
	z3 = amQ
	goto jd
je:
	z4 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < z4 {
		goto dN
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = z5
	if z5 != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
dN:
	mv = 651
	cr = m.Env.PyDict_New(m)
	a = m.M
	if cr == 0 {
		a8 = mv
		goto A
	}
	z6 = m.G1
	amR = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[167])))
	amS = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[168])))
	amT = m.Env.PyDict_SetItem(m, cr, amR, amS)
	a = m.M
	if amT < 0 {
		goto ah
	}
	z7 = m.G1
	amU = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[211])))
	amV = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[33])))
	amW = m.Env.PyDict_SetItem(m, cr, amU, amV)
	a = m.M
	if amW < 0 {
		goto ah
	}
	z8 = m.G1
	amX = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[190])))
	amY = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[48])))
	amZ = m.Env.PyDict_SetItem(m, cr, amX, amY)
	a = m.M
	if amZ < 0 {
		goto ah
	}
	jl = m.G1
	am0 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[212])))
	z9 = 0
	am1 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[106])))
	am2 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[1])))
	am3 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[213])))
	dY = Fn7544(m, jl+839424, 2, am0, z9, am1, am2, am3)
	a = m.M
	if dY == z9 {
		goto ah
	}
	am4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+76)) = cr
	jm = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jm {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = jm + 1
	if jm == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(cr))) = jm
	if jm != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aL:
	fh = Fn7550(m, dY)
	a = m.M
	if fh != 0 {
		goto jf
	}
	oh = 0
	UB = e
	UC = oh
	UD = c
	UE = d
	UF = oh
	UG = oh
	UH = mv
	UI = dY
	goto h0
ah:
	ix = 0
	f = e
	i = ix
	j = ix
	k = c
	l = ix
	n = d
	o = ix
	p = ix
	q = mv
	r = ix
	s = cr
	goto a
jf:
	Aa = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < Aa {
		goto dO
	}
	Ab = Aa + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = Ab
	if Ab != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
dO:
	am5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am6 = m.G9
	am7 = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(am7)+uint32(_consts[214])))
	if am5 != am6 {
		goto jg
	}
	am8 = m.Env.PyDict_SetItem(m, c, Ac, fh)
	a = m.M
	Ad = am8
jh:
	if 0 <= Ad {
		goto ji
	}
	hg = 0
	f = e
	i = hg
	j = hg
	k = c
	l = hg
	n = d
	o = hg
	p = hg
	q = mv
	r = hg
	s = fh
	goto a
jg:
	am9 = m.Env.PyObject_SetItem(m, c, Ac, fh)
	a = m.M
	Ad = am9
	goto jh
ji:
	Ae = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < Ae {
		goto dP
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = Af
	if Af != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
dP:
	jn = 748
	ana = m.G1
	anb = *(*int32)(unsafe.Add(a, uint32(ana)+uint32(_consts[44])))
	dZ = Fn7536(m, anb)
	a = m.M
	if dZ == 0 {
		bG = e
		bH = c
		bI = d
		bJ = jn
		goto G
	}
	anc = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(anc)+uint32(_consts[52])))
	and = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	Ah = *(*int32)(unsafe.Add(a, uint32(and)+72))
	if Ah == 0 {
		goto jj
	}
	ane = m.T0[Ah].(func(*base.Module, int32, int32) int32)(m, dZ, Ag)
	a = m.M
	fi = ane
jk:
	if fi != 0 {
		goto jl
	}
	Ai = 0
	aE = e
	aF = Ai
	aG = c
	aH = d
	aI = Ai
	aJ = dZ
	aK = jn
	goto q
jj:
	anf = m.Env.PyObject_GetAttr(m, dZ, Ag)
	a = m.M
	fi = anf
	goto jk
jl:
	Aj = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < Aj {
		goto dQ
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = Ak
	if Ak != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
dQ:
	oi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oi
	ang = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ang
	Al = m.G1
	anh = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = anh
	fj = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[216])))
	if fj == 0 {
		aE = e
		aF = oi
		aG = c
		aH = d
		aI = fi
		aJ = 0
		aK = jn
		goto q
	}
	Am = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < Am {
		goto jm
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = Am + 1
jm:
	d0 = m.Env.PyObject_Vectorcall(m, fi, b+52, int32(-2147483647), fj)
	a = m.M
	An = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < An {
		goto dR
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = Ao
	if Ao != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
dR:
	Ap = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < Ap {
		goto dS
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = Aq
	if Aq != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
dS:
	if d0 == 0 {
		Ar = 0
		aE = e
		aF = oi
		aG = c
		aH = d
		aI = Ar
		aJ = Ar
		aK = jn
		goto q
	}
	cs = m.Env.PyDict_New(m)
	a = m.M
	if cs == 0 {
		mw = 0
		bc = e
		bd = mw
		be = d0
		bf = c
		bg = mw
		bh = d
		bi = mw
		bj = mw
		bk = 747
		goto B
	}
	As = m.G1
	ani = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[217])))
	anj = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[172])))
	ank = m.Env.PyDict_SetItem(m, cs, ani, anj)
	a = m.M
	if ank < 0 {
		goto ai
	}
	At = m.G1
	anl = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[218])))
	anm = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[33])))
	ann = m.Env.PyDict_SetItem(m, cs, anl, anm)
	a = m.M
	if ann < 0 {
		goto ai
	}
	Au = m.G1
	ano = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[190])))
	anp = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[172])))
	anq = m.Env.PyDict_SetItem(m, cs, ano, anp)
	a = m.M
	if anq < 0 {
		goto ai
	}
	jo = m.G1
	anr = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[219])))
	Av = 0
	ans = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[106])))
	ant = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[1])))
	anu = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[220])))
	fk = Fn7544(m, jo+839440, 1, anr, Av, ans, ant, anu)
	a = m.M
	if fk == Av {
		goto ai
	}
	anv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+76)) = cs
	jp = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jp {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = jp + 1
	if jp == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = jp
	if jp != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aM:
	Aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Aw
	anw = m.G1
	anx = *(*int32)(unsafe.Add(a, uint32(anw)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fk
	jq = Fn7547(m, anx, b+52, -2147483647, Aw)
	a = m.M
	Ax = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < Ax {
		goto dT
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = Ay
	if Ay != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
dT:
	if jq != 0 {
		goto jn
	}
	kX = d0
	kY = 747
	goto Y
ai:
	pg = 0
	bc = e
	bd = pg
	be = d0
	bf = c
	bg = cs
	bh = d
	bi = pg
	bj = pg
	bk = 747
	goto B
jn:
	Az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Az
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jq
	fl = Fn7547(m, d0, b+52, -2147483647, Az)
	a = m.M
	AA = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < AA {
		goto dU
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = AB
	if AB != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
dU:
	AC = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < AC {
		goto dV
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = AD
	if AD != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
dV:
	if fl == 0 {
		a8 = jn
		goto A
	}
	anz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	anA = m.G9
	anB = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(anB)+uint32(_consts[221])))
	if anz != anA {
		goto jo
	}
	anC = m.Env.PyDict_SetItem(m, c, AE, fl)
	a = m.M
	AF = anC
jp:
	if 0 <= AF {
		goto jq
	}
	hh = 0
	f = e
	i = hh
	j = hh
	k = c
	l = hh
	n = d
	o = hh
	p = hh
	q = 747
	r = hh
	s = fl
	goto a
jo:
	anD = m.Env.PyObject_SetItem(m, c, AE, fl)
	a = m.M
	AF = anD
	goto jp
jq:
	AG = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < AG {
		goto dW
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = AH
	if AH != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
dW:
	mx = 818
	cP = m.Env.PyDict_New(m)
	a = m.M
	if cP == 0 {
		a8 = mx
		goto A
	}
	AI = m.G1
	anE = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[222])))
	anF = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[223])))
	anG = m.Env.PyDict_SetItem(m, cP, anE, anF)
	a = m.M
	if anG < 0 {
		goto aN
	}
	AJ = m.G1
	anH = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[190])))
	anI = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[172])))
	anJ = m.Env.PyDict_SetItem(m, cP, anH, anI)
	a = m.M
	if anJ < 0 {
		goto aN
	}
	jr = m.G1
	anK = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[224])))
	AK = 0
	anL = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[106])))
	anM = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[1])))
	anN = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[225])))
	fm = Fn7544(m, jr+839456, 1, anK, AK, anL, anM, anN)
	a = m.M
	if fm == AK {
		goto aN
	}
	anO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fm)+76)) = cP
	js = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < js {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = js + 1
	if js == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = js
	if js != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
aO:
	AL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AL
	anP = m.G1
	anQ = *(*int32)(unsafe.Add(a, uint32(anP)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fm
	fn = Fn7547(m, anQ, b+52, -2147483647, AL)
	a = m.M
	AM = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < AM {
		goto dX
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = AN
	if AN != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
dX:
	if fn == 0 {
		bG = e
		bH = c
		bI = d
		bJ = mx
		goto G
	}
	anR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	anS = m.G9
	anT = m.G1
	AO = *(*int32)(unsafe.Add(a, uint32(anT)+uint32(_consts[226])))
	if anR != anS {
		goto jr
	}
	anU = m.Env.PyDict_SetItem(m, c, AO, fn)
	a = m.M
	AP = anU
js:
	if 0 <= AP {
		goto jt
	}
	hi = 0
	f = e
	i = hi
	j = hi
	k = c
	l = hi
	n = d
	o = hi
	p = hi
	q = mx
	r = hi
	s = fn
	goto a
aN:
	aL = e
	aM = 0
	aN = c
	aO = d
	aP = cP
	aQ = mx
	goto s
jr:
	anV = m.Env.PyObject_SetItem(m, c, AO, fn)
	a = m.M
	AP = anV
	goto js
jt:
	AQ = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < AQ {
		goto dY
	}
	AR = AQ + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = AR
	if AR != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
dY:
	my = 846
	cQ = m.Env.PyDict_New(m)
	a = m.M
	if cQ == 0 {
		a8 = my
		goto A
	}
	AS = m.G1
	anW = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[189])))
	anX = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[170])))
	anY = m.Env.PyDict_SetItem(m, cQ, anW, anX)
	a = m.M
	if anY < 0 {
		goto aP
	}
	AT = m.G1
	anZ = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[190])))
	an0 = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[168])))
	an1 = m.Env.PyDict_SetItem(m, cQ, anZ, an0)
	a = m.M
	if an1 < 0 {
		goto aP
	}
	jt = m.G1
	an2 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[227])))
	AU = 0
	an3 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[106])))
	an4 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[1])))
	an5 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[228])))
	fo = Fn7544(m, jt+839472, 1, an2, AU, an3, an4, an5)
	a = m.M
	if fo == AU {
		goto aP
	}
	an6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+76)) = cQ
	ju = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ju {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ju + 1
	if ju == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ju
	if ju != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
aQ:
	AV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AV
	an7 = m.G1
	an8 = *(*int32)(unsafe.Add(a, uint32(an7)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fo
	fp = Fn7547(m, an8, b+52, -2147483647, AV)
	a = m.M
	AW = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < AW {
		goto dZ
	}
	AX = AW + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = AX
	if AX != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
dZ:
	if fp == 0 {
		bG = e
		bH = c
		bI = d
		bJ = my
		goto G
	}
	an9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aoa = m.G9
	aob = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(aob)+uint32(_consts[229])))
	if an9 != aoa {
		goto ju
	}
	aoc = m.Env.PyDict_SetItem(m, c, AY, fp)
	a = m.M
	AZ = aoc
jv:
	if 0 <= AZ {
		goto jw
	}
	hj = 0
	f = e
	i = hj
	j = hj
	k = c
	l = hj
	n = d
	o = hj
	p = hj
	q = my
	r = hj
	s = fp
	goto a
aP:
	na = 0
	bc = e
	bd = na
	be = cQ
	bf = c
	bg = na
	bh = d
	bi = na
	bj = na
	bk = my
	goto B
ju:
	aod = m.Env.PyObject_SetItem(m, c, AY, fp)
	a = m.M
	AZ = aod
	goto jv
jw:
	A0 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < A0 {
		goto d0
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = A1
	if A1 != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
d0:
	mz = 875
	d1 = m.Env.PyDict_New(m)
	a = m.M
	if d1 == 0 {
		a8 = mz
		goto A
	}
	A2 = m.G1
	aoe = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[190])))
	aof = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[113])))
	aog = m.Env.PyDict_SetItem(m, d1, aoe, aof)
	a = m.M
	if aog < 0 {
		goto d1
	}
	jv = m.G1
	oj = 0
	aoh = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[230])))
	aoi = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[106])))
	aoj = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	aok = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[231])))
	fq = Fn7544(m, jv+839488, oj, aoh, oj, aoi, aoj, aok)
	a = m.M
	if fq == oj {
		goto d1
	}
	aol = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fq)+76)) = d1
	jw = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < jw {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = jw + 1
	if jw == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = jw
	if jw != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
aR:
	A3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A3
	aom = m.G1
	aon = *(*int32)(unsafe.Add(a, uint32(aom)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fq
	fr = Fn7547(m, aon, b+52, -2147483647, A3)
	a = m.M
	A4 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < A4 {
		goto d2
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = A5
	if A5 != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
d2:
	if fr == 0 {
		bG = e
		bH = c
		bI = d
		bJ = mz
		goto G
	}
	aoo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aop = m.G9
	aoq = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(aoq)+uint32(_consts[233])))
	if aoo != aop {
		goto jx
	}
	aor = m.Env.PyDict_SetItem(m, c, A6, fr)
	a = m.M
	A7 = aor
jy:
	if 0 <= A7 {
		goto jz
	}
	hk = 0
	f = e
	i = hk
	j = hk
	k = c
	l = hk
	n = d
	o = hk
	p = hk
	q = mz
	r = hk
	s = fr
	goto a
d1:
	iw = 0
	f = e
	i = iw
	j = iw
	k = c
	l = iw
	n = d
	o = iw
	p = iw
	q = mz
	r = d1
	s = iw
	goto a
jx:
	aos = m.Env.PyObject_SetItem(m, c, A6, fr)
	a = m.M
	A7 = aos
	goto jy
jz:
	A8 = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < A8 {
		goto d3
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = A9
	if A9 != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
d3:
	mA = 884
	d2 = m.Env.PyDict_New(m)
	a = m.M
	if d2 == 0 {
		a8 = mA
		goto A
	}
	Ba = m.G1
	aot = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[190])))
	aou = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[126])))
	aov = m.Env.PyDict_SetItem(m, d2, aot, aou)
	a = m.M
	if aov < 0 {
		goto d4
	}
	jx = m.G1
	ok = 0
	aow = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[234])))
	aox = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[106])))
	aoy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[1])))
	aoz = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[235])))
	fs = Fn7544(m, jx+839504, ok, aow, ok, aox, aoy, aoz)
	a = m.M
	if fs == ok {
		goto d4
	}
	aoA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fs)+76)) = d2
	jy = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < jy {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = jy + 1
	if jy == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = jy
	if jy != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
aS:
	Bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bb
	aoB = m.G1
	aoC = *(*int32)(unsafe.Add(a, uint32(aoB)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fs
	ft = Fn7547(m, aoC, b+52, -2147483647, Bb)
	a = m.M
	Bc = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < Bc {
		goto d5
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = Bd
	if Bd != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
d5:
	if ft == 0 {
		bG = e
		bH = c
		bI = d
		bJ = mA
		goto G
	}
	aoD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aoE = m.G9
	aoF = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(aoF)+uint32(_consts[236])))
	if aoD != aoE {
		goto jA
	}
	aoG = m.Env.PyDict_SetItem(m, c, Be, ft)
	a = m.M
	Bf = aoG
jB:
	if 0 <= Bf {
		goto jC
	}
	hl = 0
	f = e
	i = hl
	j = hl
	k = c
	l = hl
	n = d
	o = hl
	p = hl
	q = mA
	r = hl
	s = ft
	goto a
d4:
	aL = e
	aM = 0
	aN = c
	aO = d
	aP = d2
	aQ = mA
	goto s
jA:
	aoH = m.Env.PyObject_SetItem(m, c, Be, ft)
	a = m.M
	Bf = aoH
	goto jB
jC:
	Bg = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < Bg {
		goto d6
	}
	Bh = Bg + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = Bh
	if Bh != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
d6:
	mB = 893
	aoI = m.G1
	aoJ = *(*int32)(unsafe.Add(a, uint32(aoI)+uint32(_consts[39])))
	hm = Fn7536(m, aoJ)
	a = m.M
	if hm == 0 {
		bG = e
		bH = c
		bI = d
		bJ = mB
		goto G
	}
	cR = m.Env.PyDict_New(m)
	a = m.M
	if cR != 0 {
		goto jD
	}
	Bi = 0
	Uo = Bi
	Up = Bi
jE:
	Uq = 0
	bc = e
	bd = Uo
	be = hm
	bf = c
	bg = Uq
	bh = d
	bi = Up
	bj = Uq
	bk = mB
	goto B
jD:
	aoK = m.G1
	aoL = *(*int32)(unsafe.Add(a, uint32(aoK)+uint32(_consts[237])))
	aoM = m.G5
	aoN = m.Env.PyDict_SetItem(m, cR, aoL, aoM)
	a = m.M
	if aoN < 0 {
		goto d7
	}
	b5 = m.Env.PyDict_New(m)
	a = m.M
	if b5 == 0 {
		goto d7
	}
	Bj = m.G1
	aoO = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[238])))
	aoP = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[239])))
	aoQ = m.Env.PyDict_SetItem(m, b5, aoO, aoP)
	a = m.M
	if aoQ < 0 {
		goto aj
	}
	Bk = m.G1
	aoR = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[237])))
	aoS = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[240])))
	aoT = m.Env.PyDict_SetItem(m, b5, aoR, aoS)
	a = m.M
	if aoT < 0 {
		goto aj
	}
	Bl = m.G1
	aoU = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[190])))
	aoV = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[33])))
	aoW = m.Env.PyDict_SetItem(m, b5, aoU, aoV)
	a = m.M
	if aoW < 0 {
		goto aj
	}
	jz = m.G1
	ol = 0
	aoX = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[241])))
	aoY = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[106])))
	aoZ = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[1])))
	ao0 = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[242])))
	d3 = Fn7544(m, jz+839520, ol, aoX, ol, aoY, aoZ, ao0)
	a = m.M
	if d3 == ol {
		goto aj
	}
	ao1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+68)) = cR
	Bm = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < Bm {
		goto jF
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = Bm + 1
jF:
	*(*int32)(unsafe.Add(a, uint32(d3)+76)) = b5
	Bn = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < Bn {
		goto jG
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = Bn + 1
jG:
	Bo = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < Bo {
		goto d8
	}
	Bp = Bo + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = Bp
	if Bp != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
d8:
	Bq = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < Bq {
		goto d9
	}
	Br = Bq + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = Br
	if Br != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
d9:
	Bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bs
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d3
	fu = Fn7547(m, hm, b+52, -2147483647, Bs)
	a = m.M
	Bt = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < Bt {
		goto ea
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = Bu
	if Bu != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
ea:
	Bv = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < Bv {
		goto eb
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = Bw
	if Bw != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
eb:
	if fu == 0 {
		a8 = mB
		goto A
	}
	ao2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao3 = m.G9
	ao4 = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(ao4)+uint32(_consts[243])))
	if ao2 != ao3 {
		goto jH
	}
	ao5 = m.Env.PyDict_SetItem(m, c, Bx, fu)
	a = m.M
	By = ao5
jI:
	if 0 <= By {
		goto jJ
	}
	hn = 0
	f = e
	i = hn
	j = hn
	k = c
	l = hn
	n = d
	o = hn
	p = hn
	q = mB
	r = hn
	s = fu
	goto a
ec:
	Uo = Un
	Up = cR
	goto jE
d7:
	Un = 0
	goto ec
aj:
	Un = b5
	goto ec
jH:
	ao6 = m.Env.PyObject_SetItem(m, c, Bx, fu)
	a = m.M
	By = ao6
	goto jI
jJ:
	Bz = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < Bz {
		goto ed
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = BA
	if BA != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
ed:
	jA = 898
	ao7 = m.G1
	ao8 = *(*int32)(unsafe.Add(a, uint32(ao7)+uint32(_consts[39])))
	fv = Fn7536(m, ao8)
	a = m.M
	if fv == 0 {
		bG = e
		bH = c
		bI = d
		bJ = jA
		goto G
	}
	cS = m.Env.PyDict_New(m)
	a = m.M
	if cS == 0 {
		BB = 0
		aE = e
		aF = BB
		aG = c
		aH = d
		aI = BB
		aJ = fv
		aK = jA
		goto q
	}
	ao9 = m.G1
	apa = *(*int32)(unsafe.Add(a, uint32(ao9)+uint32(_consts[238])))
	apb = m.G47
	apc = m.Env.PyDict_SetItem(m, cS, apa, apb)
	a = m.M
	if apc < 0 {
		goto ee
	}
	ct = m.Env.PyDict_New(m)
	a = m.M
	if ct == 0 {
		goto ee
	}
	BC = m.G1
	apd = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[238])))
	ape = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[244])))
	apf = m.Env.PyDict_SetItem(m, ct, apd, ape)
	a = m.M
	if apf < 0 {
		goto aT
	}
	BD = m.G1
	apg = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[190])))
	aph = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[33])))
	api = m.Env.PyDict_SetItem(m, ct, apg, aph)
	a = m.M
	if api < 0 {
		goto aT
	}
	jB = m.G1
	om = 0
	apj = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[241])))
	apk = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[106])))
	apl = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[1])))
	apm = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[245])))
	d4 = Fn7544(m, jB+839536, om, apj, om, apk, apl, apm)
	a = m.M
	if d4 == om {
		goto aT
	}
	apn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+68)) = cS
	BE = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < BE {
		goto jK
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = BE + 1
jK:
	*(*int32)(unsafe.Add(a, uint32(d4)+76)) = ct
	BF = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < BF {
		goto jL
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = BF + 1
jL:
	BG = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < BG {
		goto ef
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = BH
	if BH != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
ef:
	BI = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < BI {
		goto eg
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = BJ
	if BJ != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
eg:
	BK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d4
	fw = Fn7547(m, fv, b+52, -2147483647, BK)
	a = m.M
	BL = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < BL {
		goto eh
	}
	BM = BL + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = BM
	if BM != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
eh:
	BN = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < BN {
		goto ei
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = BO
	if BO != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
ei:
	if fw == 0 {
		a8 = jA
		goto A
	}
	apo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	app = m.G9
	apq = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(apq)+uint32(_consts[243])))
	if apo != app {
		goto jM
	}
	apr = m.Env.PyDict_SetItem(m, c, BP, fw)
	a = m.M
	BQ = apr
jN:
	if 0 <= BQ {
		goto jO
	}
	ho = 0
	f = e
	i = ho
	j = ho
	k = c
	l = ho
	n = d
	o = ho
	p = ho
	q = jA
	r = ho
	s = fw
	goto a
ej:
	m9 = 0
	f = e
	i = Um
	j = m9
	k = c
	l = m9
	n = d
	o = m9
	p = fv
	q = jA
	r = cS
	s = m9
	goto a
ee:
	Um = 0
	goto ej
aT:
	Um = ct
	goto ej
jM:
	aps = m.Env.PyObject_SetItem(m, c, BP, fw)
	a = m.M
	BQ = aps
	goto jN
jO:
	BR = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < BR {
		goto ek
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = BS
	if BS != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
ek:
	on = 901
	cu = m.Env.PyDict_New(m)
	a = m.M
	if cu == 0 {
		a8 = on
		goto A
	}
	apt = m.G1
	apu = *(*int32)(unsafe.Add(a, uint32(apt)+uint32(_consts[238])))
	apv = m.G21
	apw = m.Env.PyDict_SetItem(m, cu, apu, apv)
	a = m.M
	if apw < 0 {
		goto aU
	}
	apx = m.G1
	apy = *(*int32)(unsafe.Add(a, uint32(apx)+uint32(_consts[237])))
	apz = m.G5
	apA = m.Env.PyDict_SetItem(m, cu, apy, apz)
	a = m.M
	if apA < 0 {
		goto aU
	}
	b6 = m.Env.PyDict_New(m)
	a = m.M
	if b6 == 0 {
		goto aU
	}
	BT = m.G1
	apB = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[238])))
	apC = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[157])))
	apD = m.Env.PyDict_SetItem(m, b6, apB, apC)
	a = m.M
	if apD < 0 {
		goto ak
	}
	BU = m.G1
	apE = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[237])))
	apF = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[240])))
	apG = m.Env.PyDict_SetItem(m, b6, apE, apF)
	a = m.M
	if apG < 0 {
		goto ak
	}
	BV = m.G1
	apH = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[190])))
	apI = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[33])))
	apJ = m.Env.PyDict_SetItem(m, b6, apH, apI)
	a = m.M
	if apJ < 0 {
		goto ak
	}
	jC = m.G1
	oo = 0
	apK = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[241])))
	apL = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[106])))
	apM = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[1])))
	apN = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[246])))
	cv = Fn7544(m, jC+839552, oo, apK, oo, apL, apM, apN)
	a = m.M
	if cv == oo {
		goto ak
	}
	apO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+68)) = cu
	BW = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < BW {
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = BW + 1
jP:
	*(*int32)(unsafe.Add(a, uint32(cv)+76)) = b6
	BX = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < BX {
		goto jQ
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = BX + 1
jQ:
	BY = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < BY {
		goto el
	}
	BZ = BY + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = BZ
	if BZ != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
el:
	B0 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < B0 {
		goto em
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = B1
	if B1 != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
em:
	apP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	apQ = m.G9
	apR = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(apR)+uint32(_consts[243])))
	if apP != apQ {
		goto jR
	}
	apS = m.Env.PyDict_SetItem(m, c, B2, cv)
	a = m.M
	B3 = apS
jS:
	if 0 <= B3 {
		goto jT
	}
	aL = e
	aM = 0
	aN = c
	aO = d
	aP = cv
	aQ = on
	goto s
en:
	pf = 0
	f = e
	i = Uj
	j = pf
	k = c
	l = pf
	n = d
	o = Uk
	p = Ul
	q = on
	r = pf
	s = cu
	goto a
aU:
	pe = 0
	Uj = pe
	Uk = pe
	Ul = pe
	goto en
ak:
	Ui = 0
	Uj = Ui
	Uk = Ui
	Ul = b6
	goto en
jR:
	apT = m.Env.PyObject_SetItem(m, c, B2, cv)
	a = m.M
	B3 = apT
	goto jS
jT:
	B4 = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < B4 {
		goto eo
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = B5
	if B5 != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
eo:
	op = 923
	d5 = m.Env.PyDict_New(m)
	a = m.M
	if d5 == 0 {
		a8 = op
		goto A
	}
	B6 = m.G1
	apU = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[190])))
	apV = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[157])))
	apW = m.Env.PyDict_SetItem(m, d5, apU, apV)
	a = m.M
	if apW < 0 {
		goto ep
	}
	jD = m.G1
	oq = 0
	apX = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[247])))
	apY = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[106])))
	apZ = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[1])))
	ap0 = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[248])))
	cT = Fn7544(m, jD+839568, oq, apX, oq, apY, apZ, ap0)
	a = m.M
	if cT == oq {
		goto ep
	}
	ap1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+76)) = d5
	jE = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < jE {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = jE + 1
	if jE == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = jE
	if jE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
aV:
	ap2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap3 = m.G9
	ap4 = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(ap4)+uint32(_consts[249])))
	if ap2 != ap3 {
		goto jU
	}
	ap5 = m.Env.PyDict_SetItem(m, c, B7, cT)
	a = m.M
	B8 = ap5
jV:
	if 0 <= B8 {
		goto jW
	}
	B9 = 0
	aE = e
	aF = B9
	aG = c
	aH = d
	aI = B9
	aJ = cT
	aK = op
	goto q
ep:
	aL = e
	aM = 0
	aN = c
	aO = d
	aP = d5
	aQ = op
	goto s
jU:
	ap6 = m.Env.PyObject_SetItem(m, c, B7, cT)
	a = m.M
	B8 = ap6
	goto jV
jW:
	Ca = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < Ca {
		goto eq
	}
	Cb = Ca + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = Cb
	if Cb != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
eq:
	or = 931
	d6 = m.Env.PyDict_New(m)
	a = m.M
	if d6 == 0 {
		a8 = or
		goto A
	}
	Cc = m.G1
	ap7 = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[190])))
	ap8 = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[33])))
	ap9 = m.Env.PyDict_SetItem(m, d6, ap7, ap8)
	a = m.M
	if ap9 < 0 {
		goto er
	}
	jF = m.G1
	os = 0
	aqa = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[250])))
	aqb = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[106])))
	aqc = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1])))
	aqd = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[251])))
	cU = Fn7544(m, jF+839584, os, aqa, os, aqb, aqc, aqd)
	a = m.M
	if cU == os {
		goto er
	}
	aqe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+76)) = d6
	jG = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < jG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = jG + 1
	if jG == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = jG
	if jG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
aW:
	aqf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqg = m.G9
	aqh = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(aqh)+uint32(_consts[252])))
	if aqf != aqg {
		goto jX
	}
	aqi = m.Env.PyDict_SetItem(m, c, Cd, cU)
	a = m.M
	Ce = aqi
jY:
	if 0 <= Ce {
		goto jZ
	}
	aL = e
	aM = 0
	aN = c
	aO = d
	aP = cU
	aQ = or
	goto s
er:
	Uh = 0
	aE = e
	aF = Uh
	aG = c
	aH = d
	aI = Uh
	aJ = d6
	aK = or
	goto q
jX:
	aqj = m.Env.PyObject_SetItem(m, c, Cd, cU)
	a = m.M
	Ce = aqj
	goto jY
jZ:
	Cf = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < Cf {
		goto es
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = Cg
	if Cg != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
es:
	ot = 950
	b7 = m.Env.PyDict_New(m)
	a = m.M
	if b7 == 0 {
		a8 = ot
		goto A
	}
	Ch = m.G1
	aqk = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[253])))
	aql = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[254])))
	aqm = m.Env.PyDict_SetItem(m, b7, aqk, aql)
	a = m.M
	if aqm < 0 {
		goto aa
	}
	Ci = m.G1
	aqn = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[255])))
	aqo = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[256])))
	aqp = m.Env.PyDict_SetItem(m, b7, aqn, aqo)
	a = m.M
	if aqp < 0 {
		goto aa
	}
	Cj = m.G1
	aqq = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[257])))
	aqr = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[258])))
	aqs = m.Env.PyDict_SetItem(m, b7, aqq, aqr)
	a = m.M
	if aqs < 0 {
		goto aa
	}
	Ck = m.G1
	aqt = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[190])))
	aqu = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[191])))
	aqv = m.Env.PyDict_SetItem(m, b7, aqt, aqu)
	a = m.M
	if aqv < 0 {
		goto aa
	}
	jH = m.G1
	ou = 0
	aqw = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[259])))
	aqx = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[106])))
	aqy = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[1])))
	aqz = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[260])))
	cw = Fn7544(m, jH+839600, ou, aqw, ou, aqx, aqy, aqz)
	a = m.M
	if cw == ou {
		goto aa
	}
	aqA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	aqB = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(aqB)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(cw)+64)) = ov
	Cl = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < Cl {
		goto j0
	}
	*(*int32)(unsafe.Add(a, uint32(ov))) = Cl + 1
j0:
	*(*int32)(unsafe.Add(a, uint32(cw)+76)) = b7
	jI = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < jI {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = jI + 1
	if jI == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = jI
	if jI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
aX:
	aqC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqD = m.G9
	aqE = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(aqE)+uint32(_consts[262])))
	if aqC != aqD {
		goto j1
	}
	aqF = m.Env.PyDict_SetItem(m, c, Cm, cw)
	a = m.M
	Cn = aqF
j2:
	if 0 <= Cn {
		goto j3
	}
	Co = 0
	aE = e
	aF = Co
	aG = c
	aH = d
	aI = Co
	aJ = cw
	aK = ot
	goto q
aa:
	aL = e
	aM = 0
	aN = c
	aO = d
	aP = b7
	aQ = ot
	goto s
j1:
	aqG = m.Env.PyObject_SetItem(m, c, Cm, cw)
	a = m.M
	Cn = aqG
	goto j2
j3:
	Cp = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < Cp {
		goto et
	}
	Cq = Cp + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = Cq
	if Cq != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
et:
	ow = 978
	d7 = m.Env.PyDict_New(m)
	a = m.M
	if d7 == 0 {
		a8 = ow
		goto A
	}
	Cr = m.G1
	aqH = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[190])))
	aqI = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[165])))
	aqJ = m.Env.PyDict_SetItem(m, d7, aqH, aqI)
	a = m.M
	if aqJ < 0 {
		goto eu
	}
	jJ = m.G1
	ox = 0
	aqK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[263])))
	aqL = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[106])))
	aqM = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[1])))
	aqN = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[264])))
	cV = Fn7544(m, jJ+839616, ox, aqK, ox, aqL, aqM, aqN)
	a = m.M
	if cV == ox {
		goto eu
	}
	aqO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+76)) = d7
	jK = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < jK {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = jK + 1
	if jK == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = jK
	if jK != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
aY:
	aqP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqQ = m.G9
	aqR = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(aqR)+uint32(_consts[265])))
	if aqP != aqQ {
		goto j4
	}
	aqS = m.Env.PyDict_SetItem(m, c, Cs, cV)
	a = m.M
	Ct = aqS
j5:
	if 0 <= Ct {
		goto j6
	}
	aL = e
	aM = 0
	aN = c
	aO = d
	aP = cV
	aQ = ow
	goto s
eu:
	Ug = 0
	aE = e
	aF = Ug
	aG = c
	aH = d
	aI = Ug
	aJ = d7
	aK = ow
	goto q
j4:
	aqT = m.Env.PyObject_SetItem(m, c, Cs, cV)
	a = m.M
	Ct = aqT
	goto j5
j6:
	Cu = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < Cu {
		goto ev
	}
	Cv = Cu + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = Cv
	if Cv != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
ev:
	oy = 993
	d8 = m.Env.PyDict_New(m)
	a = m.M
	if d8 == 0 {
		a8 = oy
		goto A
	}
	Cw = m.G1
	aqU = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[190])))
	aqV = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[48])))
	aqW = m.Env.PyDict_SetItem(m, d8, aqU, aqV)
	a = m.M
	if aqW < 0 {
		goto ew
	}
	jL = m.G1
	oz = 0
	aqX = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[266])))
	aqY = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[106])))
	aqZ = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	aq0 = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[267])))
	cW = Fn7544(m, jL+839632, oz, aqX, oz, aqY, aqZ, aq0)
	a = m.M
	if cW == oz {
		goto ew
	}
	aq1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+76)) = d8
	jM = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < jM {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = jM + 1
	if jM == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = jM
	if jM != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
aZ:
	aq2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq3 = m.G9
	aq4 = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(aq4)+uint32(_consts[268])))
	if aq2 != aq3 {
		goto j7
	}
	aq5 = m.Env.PyDict_SetItem(m, c, Cx, cW)
	a = m.M
	Cy = aq5
j8:
	if 0 <= Cy {
		goto j9
	}
	Cz = 0
	aE = e
	aF = Cz
	aG = c
	aH = d
	aI = Cz
	aJ = cW
	aK = oy
	goto q
ew:
	aL = e
	aM = 0
	aN = c
	aO = d
	aP = d8
	aQ = oy
	goto s
j7:
	aq6 = m.Env.PyObject_SetItem(m, c, Cx, cW)
	a = m.M
	Cy = aq6
	goto j8
j9:
	CA = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < CA {
		goto ex
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = CB
	if CB != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
ex:
	oA = 1012
	d9 = m.Env.PyDict_New(m)
	a = m.M
	if d9 == 0 {
		a8 = oA
		goto A
	}
	CC = m.G1
	aq7 = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[190])))
	aq8 = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[97])))
	aq9 = m.Env.PyDict_SetItem(m, d9, aq7, aq8)
	a = m.M
	if aq9 < 0 {
		goto ey
	}
	jN = m.G1
	oB = 0
	ara = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[269])))
	arb = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[106])))
	arc = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[1])))
	ard = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[270])))
	cX = Fn7544(m, jN+839648, oB, ara, oB, arb, arc, ard)
	a = m.M
	if cX == oB {
		goto ey
	}
	are = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+76)) = d9
	jO = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < jO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = jO + 1
	if jO == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = jO
	if jO != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
a0:
	arf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	arg = m.G9
	arh = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(arh)+uint32(_consts[271])))
	if arf != arg {
		goto ka
	}
	ari = m.Env.PyDict_SetItem(m, c, CD, cX)
	a = m.M
	CE = ari
kb:
	if 0 <= CE {
		goto kc
	}
	aL = e
	aM = 0
	aN = c
	aO = d
	aP = cX
	aQ = oA
	goto s
ey:
	Uf = 0
	aE = e
	aF = Uf
	aG = c
	aH = d
	aI = Uf
	aJ = d9
	aK = oA
	goto q
ka:
	arj = m.Env.PyObject_SetItem(m, c, CD, cX)
	a = m.M
	CE = arj
	goto kb
kc:
	CF = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < CF {
		goto ez
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = CG
	if CG != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
ez:
	ark = m.G1
	arl = *(*int32)(unsafe.Add(a, uint32(ark)+uint32(_consts[172])))
	cY = Fn7542(m, e, arl, d, c, 0)
	a = m.M
	if cY == 0 {
		bG = e
		bH = c
		bI = d
		bJ = 99
		goto G
	}
	arm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	arn = m.G1
	aro = *(*int32)(unsafe.Add(a, uint32(arn)+uint32(_consts[38])))
	jP = Fn7536(m, aro)
	a = m.M
	if jP == 0 {
		aL = e
		aM = 0
		aN = c
		aO = d
		aP = cY
		aQ = 98
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cY
	CH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CH
	hp = Fn7547(m, jP, b+52, -2147483647, CH)
	a = m.M
	CI = *(*int32)(unsafe.Add(a, uint32(jP)))
	if 1073741823 < CI {
		goto eA
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(jP))) = CJ
	if CJ != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, jP)
	a = m.M
eA:
	if hp == 0 {
		aL = e
		aM = 0
		aN = c
		aO = d
		aP = cY
		aQ = 98
		goto s
	}
	CK = m.G1
	arp = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[1])))
	arq = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[172])))
	arr = m.Env.PyDict_SetItem(m, arp, arq, hp)
	a = m.M
	if !(0 <= arr) {
		aE = e
		aF = 0
		aG = c
		aH = d
		aI = cY
		aJ = hp
		aK = 99
		goto q
	}
	CL = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < CL {
		goto eB
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = CM
	if CM != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
eB:
	CN = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < CN {
		goto eC
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = CO
	if CO != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
eC:
	CP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < CP {
		goto eD
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = CQ
	if CQ != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
eD:
	CR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < CR {
		goto eE
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = CS
	if CS != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
eE:
	CT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < CT {
		goto eF
	}
	CU = CT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = CU
	if CU != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
eF:
	ars = m.G1
	art = *(*int32)(unsafe.Add(a, uint32(ars)+uint32(_consts[49])))
	hq = Fn7536(m, art)
	a = m.M
	if hq == 0 {
		x = 1049
		t = b
		y = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = hq
	bb = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bb != 0 {
		goto kd
	}
	Ua = hq
	Ub = 0
	Uc = 1049
ke:
	Ud = 0
	m4 = Ud
	m5 = Ua
	m6 = Ud
	m7 = Ub
	m8 = Uc
a1:
	Ue = 0
	f1 = b
	f2 = am
	f3 = m4
	f4 = Ue
	f5 = Ue
	f6 = m5
	f7 = m6
	f8 = m7
	f9 = m8
	goto ad
kd:
	CV = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < CV {
		goto eG
	}
	CW = CV + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = CW
	if CW != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
eG:
	CX = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < CX {
		goto kf
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = CX + 1
kf:
	mC = 1049
	bC = Fn7539(m, bb)
	a = m.M
	if bC == 0 {
		hr = 0
		bl = bb
		bm = hr
		bn = hr
		bo = hr
		bp = bb
		bq = hr
		br = hr
		bs = mC
		bt = hr
		goto C
	}
	CY = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < CY {
		goto eH
	}
	CZ = CY + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = CZ
	if CZ != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
eH:
	cx = Fn7543(m, 0, bC)
	a = m.M
	if cx == 0 {
		hs = 0
		bc = bb
		bd = hs
		be = hs
		bf = bC
		bg = hs
		bh = hs
		bi = hs
		bj = hs
		bk = mC
		goto B
	}
	oC = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[272])))
	C1 = 0
	aru = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[106])))
	arv = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[273])))
	cZ = Fn7541(m, cx, bC, C0, C0, C1, aru, arv)
	a = m.M
	if cZ == C1 {
		bG = bb
		bH = bC
		bI = cx
		bJ = mC
		goto G
	}
	if bC == bb {
		goto kg
	}
	arw = m.G1
	arx = m.Env.PyDict_SetItemString(m, cZ, arw+95045, bb)
	a = m.M
	if !(0 <= arx) {
		aL = bb
		aM = 0
		aN = bC
		aO = cx
		aP = cZ
		aQ = mC
		goto s
	}
kg:
	C2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < C2 {
		goto eI
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = C3
	if C3 != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
eI:
	C4 = 0
	ary = m.G1
	arz = *(*int32)(unsafe.Add(a, uint32(ary)+uint32(_consts[272])))
	fx = Fn7542(m, cx, arz, bC, cZ, C4)
	a = m.M
	if fx == 0 {
		jQ = 0
		A = jQ
		B = jQ
		C = bC
		D = jQ
		E = cx
		F = cZ
		G = jQ
		H = 1049
		I = jQ
		J = C4
		goto c
	}
	arA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fx)
	a = m.M
	C5 = 0
	C6 = m.G1
	arB = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[1])))
	arC = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[272])))
	arD = m.Env.PyDict_SetItem(m, arB, arC, fx)
	a = m.M
	if !(C5 <= arD) {
		aE = fx
		aF = 0
		aG = bC
		aH = cx
		aI = cZ
		aJ = C5
		aK = 1049
		goto q
	}
	C7 = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < C7 {
		goto eJ
	}
	C8 = C7 + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = C8
	if C8 != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
eJ:
	C9 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < C9 {
		goto eK
	}
	Da = C9 + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = Da
	if Da != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
eK:
	Db = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < Db {
		goto eL
	}
	Dc = Db + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = Dc
	if Dc != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
eL:
	Dd = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < Dd {
		goto eM
	}
	De = Dd + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = De
	if De != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
eM:
	aD = m.Env.X_PyDict_NewPresized(m, int32(21))
	a = m.M
	if aD == 0 {
		x = 1054
		t = b
		y = 1
		goto b
	}
	arE = m.G1
	arF = *(*int32)(unsafe.Add(a, uint32(arE)+uint32(_consts[174])))
	arG = m.G47
	arH = m.Env.PyDict_SetItem(m, aD, arF, arG)
	a = m.M
	if arH < 0 {
		goto u
	}
	arI = m.G1
	arJ = *(*int32)(unsafe.Add(a, uint32(arI)+uint32(_consts[110])))
	arK = m.G5
	arL = m.Env.PyDict_SetItem(m, aD, arJ, arK)
	a = m.M
	if arL < 0 {
		goto u
	}
	arM = m.G1
	arN = *(*int32)(unsafe.Add(a, uint32(arM)+uint32(_consts[112])))
	arO = m.G5
	arP = m.Env.PyDict_SetItem(m, aD, arN, arO)
	a = m.M
	if arP < 0 {
		goto u
	}
	arQ = m.G1
	arR = *(*int32)(unsafe.Add(a, uint32(arQ)+uint32(_consts[114])))
	arS = m.G5
	arT = m.Env.PyDict_SetItem(m, aD, arR, arS)
	a = m.M
	if arT < 0 {
		goto u
	}
	arU = m.G1
	arV = *(*int32)(unsafe.Add(a, uint32(arU)+uint32(_consts[116])))
	arW = m.G5
	arX = m.Env.PyDict_SetItem(m, aD, arV, arW)
	a = m.M
	if arX < 0 {
		goto u
	}
	arY = m.G1
	arZ = *(*int32)(unsafe.Add(a, uint32(arY)+uint32(_consts[118])))
	ar0 = m.G5
	ar1 = m.Env.PyDict_SetItem(m, aD, arZ, ar0)
	a = m.M
	if ar1 < 0 {
		goto u
	}
	ar2 = m.G1
	ar3 = *(*int32)(unsafe.Add(a, uint32(ar2)+uint32(_consts[119])))
	ar4 = m.G5
	ar5 = m.Env.PyDict_SetItem(m, aD, ar3, ar4)
	a = m.M
	if ar5 < 0 {
		goto u
	}
	ar6 = m.G1
	ar7 = *(*int32)(unsafe.Add(a, uint32(ar6)+uint32(_consts[120])))
	ar8 = m.G5
	ar9 = m.Env.PyDict_SetItem(m, aD, ar7, ar8)
	a = m.M
	if ar9 < 0 {
		goto u
	}
	asa = m.G1
	asb = *(*int32)(unsafe.Add(a, uint32(asa)+uint32(_consts[122])))
	asc = m.G5
	asd = m.Env.PyDict_SetItem(m, aD, asb, asc)
	a = m.M
	if asd < 0 {
		goto u
	}
	ase = m.G1
	asf = *(*int32)(unsafe.Add(a, uint32(ase)+uint32(_consts[123])))
	asg = m.G5
	ash = m.Env.PyDict_SetItem(m, aD, asf, asg)
	a = m.M
	if ash < 0 {
		goto u
	}
	asi = m.G1
	asj = *(*int32)(unsafe.Add(a, uint32(asi)+uint32(_consts[125])))
	ask = m.G5
	asl = m.Env.PyDict_SetItem(m, aD, asj, ask)
	a = m.M
	if asl < 0 {
		goto u
	}
	asm = m.G1
	asn = *(*int32)(unsafe.Add(a, uint32(asm)+uint32(_consts[127])))
	aso = m.G5
	asp = m.Env.PyDict_SetItem(m, aD, asn, aso)
	a = m.M
	if asp < 0 {
		goto u
	}
	asq = m.G1
	asr = *(*int32)(unsafe.Add(a, uint32(asq)+uint32(_consts[149])))
	ass = m.G5
	ast = m.Env.PyDict_SetItem(m, aD, asr, ass)
	a = m.M
	if ast < 0 {
		goto u
	}
	asu = m.G1
	asv = *(*int32)(unsafe.Add(a, uint32(asu)+uint32(_consts[52])))
	asw = m.G5
	asx = m.Env.PyDict_SetItem(m, aD, asv, asw)
	a = m.M
	if asx < 0 {
		goto u
	}
	asy = m.G1
	asz = *(*int32)(unsafe.Add(a, uint32(asy)+uint32(_consts[152])))
	asA = m.G5
	asB = m.Env.PyDict_SetItem(m, aD, asz, asA)
	a = m.M
	if asB < 0 {
		goto u
	}
	asC = m.G1
	asD = *(*int32)(unsafe.Add(a, uint32(asC)+uint32(_consts[154])))
	asE = m.G5
	asF = m.Env.PyDict_SetItem(m, aD, asD, asE)
	a = m.M
	if asF < 0 {
		goto u
	}
	asG = m.G1
	asH = *(*int32)(unsafe.Add(a, uint32(asG)+uint32(_consts[155])))
	asI = m.G5
	asJ = m.Env.PyDict_SetItem(m, aD, asH, asI)
	a = m.M
	if asJ < 0 {
		goto u
	}
	asK = m.G1
	asL = *(*int32)(unsafe.Add(a, uint32(asK)+uint32(_consts[156])))
	asM = m.G22
	asN = m.Env.PyDict_SetItem(m, aD, asL, asM)
	a = m.M
	if asN < 0 {
		goto u
	}
	asO = m.G1
	asP = *(*int32)(unsafe.Add(a, uint32(asO)+uint32(_consts[158])))
	asQ = m.G5
	asR = m.Env.PyDict_SetItem(m, aD, asP, asQ)
	a = m.M
	if asR < 0 {
		goto u
	}
	asS = m.G1
	asT = *(*int32)(unsafe.Add(a, uint32(asS)+uint32(_consts[159])))
	asU = m.G5
	asV = m.Env.PyDict_SetItem(m, aD, asT, asU)
	a = m.M
	if asV < 0 {
		goto u
	}
	asW = m.G1
	asX = *(*int32)(unsafe.Add(a, uint32(asW)+uint32(_consts[160])))
	asY = m.G5
	asZ = m.Env.PyDict_SetItem(m, aD, asX, asY)
	a = m.M
	if asZ < 0 {
		goto u
	}
	Df = 0
	Dg = m.G1
	as0 = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[1])))
	as1 = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[274])))
	as2 = m.Env.PyDict_SetItem(m, as0, as1, aD)
	a = m.M
	if Df <= as2 {
		goto kh
	}
	di = aD
	dj = 1053
	dk = Df
	goto P
u:
	ev = 0
	A = ev
	B = ev
	C = aD
	D = ev
	E = ev
	F = ev
	G = ev
	H = 1054
	I = ev
	J = ev
	goto c
kh:
	Dh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Dh {
		goto eN
	}
	Di = Dh + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = Di
	if Di != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
eN:
	Dj = 1077
	as3 = m.G1
	as4 = *(*int32)(unsafe.Add(a, uint32(as3)+uint32(_consts[37])))
	jR = Fn7536(m, as4)
	a = m.M
	if jR == 0 {
		x = Dj
		t = b
		y = 1
		goto b
	}
	Dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dk
	as5 = m.G1
	as6 = *(*int32)(unsafe.Add(a, uint32(as5)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as6
	ht = Fn7547(m, jR, b+52, -2147483647, Dk)
	a = m.M
	Dl = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < Dl {
		goto eO
	}
	Dm = Dl + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = Dm
	if Dm != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
eO:
	if ht == 0 {
		x = Dj
		t = b
		y = 1
		goto b
	}
	Dn = 0
	Do = m.G1
	as7 = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[1])))
	as8 = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[275])))
	as9 = m.Env.PyDict_SetItem(m, as7, as8, ht)
	a = m.M
	if !(Dn <= as9) {
		di = ht
		dj = 1077
		dk = Dn
		goto P
	}
	Dp = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < Dp {
		goto eP
	}
	Dq = Dp + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = Dq
	if Dq != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
eP:
	ata = m.G1
	atb = *(*int32)(unsafe.Add(a, uint32(ata)+uint32(_consts[39])))
	cy = Fn7536(m, atb)
	a = m.M
	if cy == 0 {
		goto eQ
	}
	R = m.Env.X_PyDict_NewPresized(m, int32(37))
	a = m.M
	if R != 0 {
		goto ki
	}
	Ua = cy
	Ub = 0
	Uc = 1082
	goto ke
eQ:
	x = 1082
	t = b
	y = 1
	goto b
ki:
	Dr = 0
	Ds = m.G1
	atc = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[174])))
	atd = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[29])))
	ate = m.Env.PyDict_SetItem(m, R, atc, atd)
	a = m.M
	if ate < Dr {
		aS = Dr
		goto t
	}
	Dt = 0
	Du = m.G1
	atf = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[112])))
	atg = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[113])))
	ath = m.Env.PyDict_SetItem(m, R, atf, atg)
	a = m.M
	if ath < Dt {
		aS = Dt
		goto t
	}
	Dv = 0
	Dw = m.G1
	ati = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[114])))
	atj = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[115])))
	atk = m.Env.PyDict_SetItem(m, R, ati, atj)
	a = m.M
	if atk < Dv {
		aS = Dv
		goto t
	}
	Dx = 0
	Dy = m.G1
	atl = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[116])))
	atm = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[117])))
	atn = m.Env.PyDict_SetItem(m, R, atl, atm)
	a = m.M
	if atn < Dx {
		aS = Dx
		goto t
	}
	Dz = 0
	DA = m.G1
	ato = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[118])))
	atp = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[113])))
	atq = m.Env.PyDict_SetItem(m, R, ato, atp)
	a = m.M
	if atq < Dz {
		aS = Dz
		goto t
	}
	DB = 0
	DC = m.G1
	atr = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[119])))
	ats = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[113])))
	att = m.Env.PyDict_SetItem(m, R, atr, ats)
	a = m.M
	if att < DB {
		aS = DB
		goto t
	}
	DD = 0
	DE = m.G1
	atu = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[120])))
	atv = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[121])))
	atw = m.Env.PyDict_SetItem(m, R, atu, atv)
	a = m.M
	if atw < DD {
		aS = DD
		goto t
	}
	DF = 0
	DG = m.G1
	atx = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[122])))
	aty = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[113])))
	atz = m.Env.PyDict_SetItem(m, R, atx, aty)
	a = m.M
	if atz < DF {
		aS = DF
		goto t
	}
	DH = 0
	DI = m.G1
	atA = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[123])))
	atB = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[124])))
	atC = m.Env.PyDict_SetItem(m, R, atA, atB)
	a = m.M
	if atC < DH {
		aS = DH
		goto t
	}
	DJ = 0
	DK = m.G1
	atD = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[125])))
	atE = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[126])))
	atF = m.Env.PyDict_SetItem(m, R, atD, atE)
	a = m.M
	if atF < DJ {
		aS = DJ
		goto t
	}
	DL = 0
	DM = m.G1
	atG = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[127])))
	atH = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[128])))
	atI = m.Env.PyDict_SetItem(m, R, atG, atH)
	a = m.M
	if atI < DL {
		aS = DL
		goto t
	}
	DN = 0
	DO = m.G1
	atJ = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[149])))
	atK = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[150])))
	atL = m.Env.PyDict_SetItem(m, R, atJ, atK)
	a = m.M
	if atL < DN {
		aS = DN
		goto t
	}
	DP = 0
	DQ = m.G1
	atM = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[52])))
	atN = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[151])))
	atO = m.Env.PyDict_SetItem(m, R, atM, atN)
	a = m.M
	if atO < DP {
		aS = DP
		goto t
	}
	DR = 0
	DS = m.G1
	atP = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[152])))
	atQ = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[153])))
	atR = m.Env.PyDict_SetItem(m, R, atP, atQ)
	a = m.M
	if atR < DR {
		aS = DR
		goto t
	}
	DT = 0
	DU = m.G1
	atS = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[154])))
	atT = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[126])))
	atU = m.Env.PyDict_SetItem(m, R, atS, atT)
	a = m.M
	if atU < DT {
		aS = DT
		goto t
	}
	DV = 0
	DW = m.G1
	atV = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[155])))
	atW = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[126])))
	atX = m.Env.PyDict_SetItem(m, R, atV, atW)
	a = m.M
	if atX < DV {
		aS = DV
		goto t
	}
	DX = 0
	DY = m.G1
	atY = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[156])))
	atZ = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[157])))
	at0 = m.Env.PyDict_SetItem(m, R, atY, atZ)
	a = m.M
	if at0 < DX {
		aS = DX
		goto t
	}
	DZ = 0
	D0 = m.G1
	at1 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[158])))
	at2 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[126])))
	at3 = m.Env.PyDict_SetItem(m, R, at1, at2)
	a = m.M
	if at3 < DZ {
		aS = DZ
		goto t
	}
	D1 = 0
	D2 = m.G1
	at4 = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[159])))
	at5 = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[126])))
	at6 = m.Env.PyDict_SetItem(m, R, at4, at5)
	a = m.M
	if at6 < D1 {
		aS = D1
		goto t
	}
	D3 = 0
	D4 = m.G1
	at7 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[160])))
	at8 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[126])))
	at9 = m.Env.PyDict_SetItem(m, R, at7, at8)
	a = m.M
	if at9 < D3 {
		aS = D3
		goto t
	}
	D5 = 0
	D6 = m.G1
	aua = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[142])))
	aub = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[143])))
	auc = m.Env.PyDict_SetItem(m, R, aua, aub)
	a = m.M
	if auc < D5 {
		aS = D5
		goto t
	}
	D7 = 0
	D8 = m.G1
	aud = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[139])))
	aue = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[126])))
	auf = m.Env.PyDict_SetItem(m, R, aud, aue)
	a = m.M
	if auf < D7 {
		aS = D7
		goto t
	}
	D9 = m.G1
	aug = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[161])))
	auh = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[126])))
	aui = m.Env.PyDict_SetItem(m, R, aug, auh)
	a = m.M
	if aui < 0 {
		goto D
	}
	Ea = m.G1
	auj = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[129])))
	auk = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[130])))
	aul = m.Env.PyDict_SetItem(m, R, auj, auk)
	a = m.M
	if aul < 0 {
		goto D
	}
	Eb = m.G1
	aum = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[131])))
	aun = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[132])))
	auo = m.Env.PyDict_SetItem(m, R, aum, aun)
	a = m.M
	if auo < 0 {
		goto D
	}
	Ec = m.G1
	aup = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[133])))
	auq = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[134])))
	aur = m.Env.PyDict_SetItem(m, R, aup, auq)
	a = m.M
	if aur < 0 {
		goto D
	}
	Ed = m.G1
	aus = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[135])))
	aut = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[136])))
	auu = m.Env.PyDict_SetItem(m, R, aus, aut)
	a = m.M
	if auu < 0 {
		goto D
	}
	Ee = m.G1
	auv = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[137])))
	auw = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[138])))
	aux = m.Env.PyDict_SetItem(m, R, auv, auw)
	a = m.M
	if aux < 0 {
		goto D
	}
	Ef = m.G1
	auy = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[144])))
	auz = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[126])))
	auA = m.Env.PyDict_SetItem(m, R, auy, auz)
	a = m.M
	if auA < 0 {
		goto D
	}
	Eg = m.G1
	auB = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[145])))
	auC = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[115])))
	auD = m.Env.PyDict_SetItem(m, R, auB, auC)
	a = m.M
	if auD < 0 {
		goto D
	}
	Eh = m.G1
	auE = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[146])))
	auF = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[115])))
	auG = m.Env.PyDict_SetItem(m, R, auE, auF)
	a = m.M
	if auG < 0 {
		goto D
	}
	Ei = m.G1
	auH = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[140])))
	auI = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[115])))
	auJ = m.Env.PyDict_SetItem(m, R, auH, auI)
	a = m.M
	if auJ < 0 {
		goto D
	}
	Ej = m.G1
	auK = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[141])))
	auL = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[115])))
	auM = m.Env.PyDict_SetItem(m, R, auK, auL)
	a = m.M
	if auM < 0 {
		goto D
	}
	Ek = m.G1
	auN = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[147])))
	auO = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[276])))
	auP = m.Env.PyDict_SetItem(m, R, auN, auO)
	a = m.M
	if auP < 0 {
		goto D
	}
	El = m.G1
	auQ = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[162])))
	auR = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[126])))
	auS = m.Env.PyDict_SetItem(m, R, auQ, auR)
	a = m.M
	if auS < 0 {
		goto D
	}
	Em = m.G1
	auT = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[277])))
	auU = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[278])))
	auV = m.Env.PyDict_SetItem(m, R, auT, auU)
	a = m.M
	if auV < 0 {
		goto D
	}
	En = m.G1
	auW = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[190])))
	auX = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[33])))
	auY = m.Env.PyDict_SetItem(m, R, auW, auX)
	a = m.M
	if auY < 0 {
		goto D
	}
	jS = m.G1
	oD = 0
	auZ = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[25])))
	au0 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[106])))
	au1 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[1])))
	au2 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[279])))
	Z = Fn7544(m, jS+839664, oD, auZ, oD, au0, au1, au2)
	a = m.M
	if Z == oD {
		goto D
	}
	au3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	oE = 0
	au4 = m.G1
	au5 = *(*int32)(unsafe.Add(a, uint32(au4)+uint32(_consts[280])))
	Eo = m.Env.PyObject_CallObject(m, au5, oE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = Eo
	if Eo != 0 {
		goto kj
	}
	Ep = 0
	T2 = R
	T3 = Ep
	T4 = oE
	T5 = cy
	T6 = Ep
	T7 = Z
	T8 = 1082
kk:
	T9 = 0
	bl = T2
	bm = T3
	bn = T9
	bo = T4
	bp = T5
	bq = T6
	br = T7
	bs = T8
	bt = T9
	goto C
t:
	bG = R
	bH = aS
	bI = cy
	bJ = 1082
	goto G
z:
	eu = 0
	f = a4
	i = eu
	j = eu
	k = eu
	l = eu
	n = a5
	o = eu
	p = eu
	q = a6
	r = eu
	s = eu
	goto a
D:
	a4 = R
	a5 = cy
	a6 = 1082
	goto z
kj:
	au6 = m.G1
	au7 = *(*int32)(unsafe.Add(a, uint32(au6)+uint32(_consts[100])))
	Eq = Fn7536(m, au7)
	a = m.M
	if Eq != 0 {
		goto kl
	}
	aA = 1086
n:
	m3 = 0
	bl = R
	bm = m3
	bn = m3
	bo = oE
	bp = cy
	bq = m3
	br = Z
	bs = aA
	bt = m3
	goto C
kl:
	au8 = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(au8)+8)) = Eq
	au9 = m.G1
	ava = *(*int32)(unsafe.Add(a, uint32(au9)+uint32(_consts[100])))
	Er = Fn7536(m, ava)
	a = m.M
	if Er == 0 {
		aA = 1087
		goto n
	}
	avb = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avb)+12)) = Er
	avc = m.G1
	avd = *(*int32)(unsafe.Add(a, uint32(avc)+uint32(_consts[100])))
	Es = Fn7536(m, avd)
	a = m.M
	if Es == 0 {
		aA = 1088
		goto n
	}
	ave = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(ave)+16)) = Es
	avf = m.G1
	avg = *(*int32)(unsafe.Add(a, uint32(avf)+uint32(_consts[100])))
	Et = Fn7536(m, avg)
	a = m.M
	if Et == 0 {
		aA = 1089
		goto n
	}
	avh = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avh)+20)) = Et
	avi = m.G1
	avj = *(*int32)(unsafe.Add(a, uint32(avi)+uint32(_consts[100])))
	Eu = Fn7536(m, avj)
	a = m.M
	if Eu == 0 {
		aA = 1090
		goto n
	}
	avk = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avk)+24)) = Eu
	avl = m.G1
	avm = *(*int32)(unsafe.Add(a, uint32(avl)+uint32(_consts[100])))
	Ev = Fn7536(m, avm)
	a = m.M
	if Ev == 0 {
		aA = 1091
		goto n
	}
	avn = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avn)+28)) = Ev
	avo = m.G1
	avp = *(*int32)(unsafe.Add(a, uint32(avo)+uint32(_consts[100])))
	Ew = Fn7536(m, avp)
	a = m.M
	if Ew == 0 {
		aA = 1092
		goto n
	}
	avq = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avq)+32)) = Ew
	avr = m.G1
	avs = *(*int32)(unsafe.Add(a, uint32(avr)+uint32(_consts[100])))
	Ex = Fn7536(m, avs)
	a = m.M
	if Ex == 0 {
		aA = 1093
		goto n
	}
	avt = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avt)+36)) = Ex
	avu = m.G1
	avv = *(*int32)(unsafe.Add(a, uint32(avu)+uint32(_consts[100])))
	Ey = Fn7536(m, avv)
	a = m.M
	if Ey == 0 {
		aA = 1094
		goto n
	}
	avw = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avw)+40)) = Ey
	avx = m.G1
	avy = *(*int32)(unsafe.Add(a, uint32(avx)+uint32(_consts[100])))
	Ez = Fn7536(m, avy)
	a = m.M
	if Ez == 0 {
		aA = 1095
		goto n
	}
	avz = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avz)+44)) = Ez
	avA = m.G1
	avB = *(*int32)(unsafe.Add(a, uint32(avA)+uint32(_consts[100])))
	EA = Fn7536(m, avB)
	a = m.M
	if EA == 0 {
		aA = 1096
		goto n
	}
	avC = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avC)+48)) = EA
	avD = m.G1
	avE = *(*int32)(unsafe.Add(a, uint32(avD)+uint32(_consts[100])))
	EB = Fn7536(m, avE)
	a = m.M
	if EB == 0 {
		aA = 1097
		goto n
	}
	avF = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avF)+52)) = EB
	avG = m.G1
	avH = *(*int32)(unsafe.Add(a, uint32(avG)+uint32(_consts[100])))
	EC = Fn7536(m, avH)
	a = m.M
	if EC == 0 {
		aA = 1098
		goto n
	}
	avI = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avI)+56)) = EC
	avJ = m.G1
	avK = *(*int32)(unsafe.Add(a, uint32(avJ)+uint32(_consts[100])))
	ED = Fn7536(m, avK)
	a = m.M
	if ED == 0 {
		aA = 1099
		goto n
	}
	avL = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avL)+60)) = ED
	avM = m.G1
	avN = *(*int32)(unsafe.Add(a, uint32(avM)+uint32(_consts[100])))
	EE = Fn7536(m, avN)
	a = m.M
	if EE == 0 {
		aA = 1100
		goto n
	}
	avO = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avO)+64)) = EE
	avP = m.G1
	avQ = *(*int32)(unsafe.Add(a, uint32(avP)+uint32(_consts[100])))
	EF = Fn7536(m, avQ)
	a = m.M
	if EF == 0 {
		aA = 1101
		goto n
	}
	avR = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avR)+68)) = EF
	avS = m.G1
	avT = *(*int32)(unsafe.Add(a, uint32(avS)+uint32(_consts[100])))
	EG = Fn7536(m, avT)
	a = m.M
	if EG == 0 {
		aA = 1102
		goto n
	}
	avU = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avU)+72)) = EG
	avV = m.G1
	avW = *(*int32)(unsafe.Add(a, uint32(avV)+uint32(_consts[100])))
	EH = Fn7536(m, avW)
	a = m.M
	if EH == 0 {
		aA = 1103
		goto n
	}
	avX = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avX)+76)) = EH
	avY = m.G1
	avZ = *(*int32)(unsafe.Add(a, uint32(avY)+uint32(_consts[100])))
	EI = Fn7536(m, avZ)
	a = m.M
	if EI == 0 {
		aA = 1104
		goto n
	}
	av0 = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(av0)+80)) = EI
	av1 = m.G1
	av2 = *(*int32)(unsafe.Add(a, uint32(av1)+uint32(_consts[100])))
	EJ = Fn7536(m, av2)
	a = m.M
	if EJ == 0 {
		aA = 1105
		goto n
	}
	av3 = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(av3)+84)) = EJ
	av4 = m.G1
	av5 = *(*int32)(unsafe.Add(a, uint32(av4)+uint32(_consts[100])))
	EK = Fn7536(m, av5)
	a = m.M
	if EK == 0 {
		aA = 1106
		goto n
	}
	av6 = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(av6)+88)) = EK
	av7 = m.G1
	av8 = *(*int32)(unsafe.Add(a, uint32(av7)+uint32(_consts[100])))
	EL = Fn7536(m, av8)
	a = m.M
	if EL == 0 {
		aA = 1107
		goto n
	}
	av9 = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(av9)+92)) = EL
	awa = m.G1
	awb = *(*int32)(unsafe.Add(a, uint32(awa)+uint32(_consts[100])))
	EM = Fn7536(m, awb)
	a = m.M
	if EM == 0 {
		aA = 1108
		goto n
	}
	awc = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awc)+96)) = EM
	awd = m.G1
	awe = *(*int32)(unsafe.Add(a, uint32(awd)+uint32(_consts[100])))
	EN = Fn7536(m, awe)
	a = m.M
	if EN == 0 {
		aA = 1109
		goto n
	}
	awf = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awf)+100)) = EN
	awg = m.G1
	awh = *(*int32)(unsafe.Add(a, uint32(awg)+uint32(_consts[100])))
	EO = Fn7536(m, awh)
	a = m.M
	if EO == 0 {
		aA = 1110
		goto n
	}
	awi = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awi)+104)) = EO
	awj = m.G1
	awk = *(*int32)(unsafe.Add(a, uint32(awj)+uint32(_consts[100])))
	EP = Fn7536(m, awk)
	a = m.M
	if EP == 0 {
		aA = 1111
		goto n
	}
	awl = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awl)+108)) = EP
	awm = m.G1
	awn = *(*int32)(unsafe.Add(a, uint32(awm)+uint32(_consts[100])))
	EQ = Fn7536(m, awn)
	a = m.M
	if EQ == 0 {
		aA = 1112
		goto n
	}
	awo = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awo)+112)) = EQ
	awp = m.G1
	awq = *(*int32)(unsafe.Add(a, uint32(awp)+uint32(_consts[100])))
	ER = Fn7536(m, awq)
	a = m.M
	if ER == 0 {
		aA = 1113
		goto n
	}
	awr = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awr)+116)) = ER
	aws = m.G1
	awt = *(*int32)(unsafe.Add(a, uint32(aws)+uint32(_consts[100])))
	ES = Fn7536(m, awt)
	a = m.M
	if ES == 0 {
		aA = 1114
		goto n
	}
	awu = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awu)+120)) = ES
	awv = m.G1
	aww = *(*int32)(unsafe.Add(a, uint32(awv)+uint32(_consts[100])))
	ET = Fn7536(m, aww)
	a = m.M
	if ET == 0 {
		aA = 1115
		goto n
	}
	awx = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awx)+124)) = ET
	awy = m.G1
	awz = *(*int32)(unsafe.Add(a, uint32(awy)+uint32(_consts[100])))
	EU = Fn7536(m, awz)
	a = m.M
	if EU == 0 {
		aA = 1116
		goto n
	}
	awA = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awA)+128)) = EU
	awB = m.G1
	awC = *(*int32)(unsafe.Add(a, uint32(awB)+uint32(_consts[100])))
	EV = Fn7536(m, awC)
	a = m.M
	if EV == 0 {
		aA = 1117
		goto n
	}
	awD = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awD)+132)) = EV
	awE = m.G1
	awF = *(*int32)(unsafe.Add(a, uint32(awE)+uint32(_consts[100])))
	EW = Fn7536(m, awF)
	a = m.M
	if EW == 0 {
		aA = 1118
		goto n
	}
	awG = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awG)+136)) = EW
	awH = m.G1
	awI = *(*int32)(unsafe.Add(a, uint32(awH)+uint32(_consts[100])))
	EX = Fn7536(m, awI)
	a = m.M
	if EX == 0 {
		aA = 1119
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = R
	awJ = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awJ)+140)) = EX
	awK = m.G2
	*(*int32)(unsafe.Add(a, uint32(Z)+72)) = awK + 4058
	jT = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < jT {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = jT + 1
	if jT == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = jT
	if jT != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
a2:
	EY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	hu = Fn7547(m, cy, b+52, -2147483647, EY)
	a = m.M
	EZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < EZ {
		goto eR
	}
	E0 = EZ + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = E0
	if E0 != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
eR:
	E1 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < E1 {
		goto eS
	}
	E2 = E1 + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = E2
	if E2 != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
eS:
	if hu == 0 {
		goto eQ
	}
	E3 = 0
	E4 = m.G1
	awL = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[1])))
	awM = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[25])))
	awN = m.Env.PyDict_SetItem(m, awL, awM, hu)
	a = m.M
	if !(E3 <= awN) {
		di = hu
		dj = 1082
		dk = E3
		goto P
	}
	E5 = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < E5 {
		goto eT
	}
	E6 = E5 + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = E6
	if E6 != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
eT:
	awO = m.G1
	awP = *(*int32)(unsafe.Add(a, uint32(awO)+uint32(_consts[39])))
	c0 = Fn7536(m, awP)
	a = m.M
	if c0 == 0 {
		goto eU
	}
	E7 = 1122
	S = m.Env.X_PyDict_NewPresized(m, int32(37))
	a = m.M
	if S != 0 {
		goto km
	}
	E8 = 0
	cH = b
	cI = am
	cJ = E8
	cK = E8
	cL = c0
	cM = E7
	goto R
eU:
	x = 1122
	t = b
	y = 1
	goto b
km:
	E9 = m.G1
	awQ = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[174])))
	awR = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[33])))
	awS = m.Env.PyDict_SetItem(m, S, awQ, awR)
	a = m.M
	if awS < 0 {
		goto g
	}
	Fa = m.G1
	awT = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[112])))
	awU = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[113])))
	awV = m.Env.PyDict_SetItem(m, S, awT, awU)
	a = m.M
	if awV < 0 {
		goto g
	}
	Fb = m.G1
	awW = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[114])))
	awX = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[115])))
	awY = m.Env.PyDict_SetItem(m, S, awW, awX)
	a = m.M
	if awY < 0 {
		goto g
	}
	Fc = m.G1
	awZ = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[116])))
	aw0 = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[117])))
	aw1 = m.Env.PyDict_SetItem(m, S, awZ, aw0)
	a = m.M
	if aw1 < 0 {
		goto g
	}
	Fd = m.G1
	aw2 = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[118])))
	aw3 = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[113])))
	aw4 = m.Env.PyDict_SetItem(m, S, aw2, aw3)
	a = m.M
	if aw4 < 0 {
		goto g
	}
	Fe = m.G1
	aw5 = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[119])))
	aw6 = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[113])))
	aw7 = m.Env.PyDict_SetItem(m, S, aw5, aw6)
	a = m.M
	if aw7 < 0 {
		goto g
	}
	Ff = m.G1
	aw8 = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[120])))
	aw9 = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[121])))
	axa = m.Env.PyDict_SetItem(m, S, aw8, aw9)
	a = m.M
	if axa < 0 {
		goto g
	}
	Fg = m.G1
	axb = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[122])))
	axc = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[113])))
	axd = m.Env.PyDict_SetItem(m, S, axb, axc)
	a = m.M
	if axd < 0 {
		goto g
	}
	Fh = m.G1
	axe = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[123])))
	axf = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[124])))
	axg = m.Env.PyDict_SetItem(m, S, axe, axf)
	a = m.M
	if axg < 0 {
		goto g
	}
	Fi = m.G1
	axh = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[125])))
	axi = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[126])))
	axj = m.Env.PyDict_SetItem(m, S, axh, axi)
	a = m.M
	if axj < 0 {
		goto g
	}
	Fj = m.G1
	axk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[127])))
	axl = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[128])))
	axm = m.Env.PyDict_SetItem(m, S, axk, axl)
	a = m.M
	if axm < 0 {
		goto g
	}
	Fk = m.G1
	axn = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[149])))
	axo = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[150])))
	axp = m.Env.PyDict_SetItem(m, S, axn, axo)
	a = m.M
	if axp < 0 {
		goto g
	}
	Fl = m.G1
	axq = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[52])))
	axr = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[151])))
	axs = m.Env.PyDict_SetItem(m, S, axq, axr)
	a = m.M
	if axs < 0 {
		goto g
	}
	Fm = m.G1
	axt = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[152])))
	axu = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[153])))
	axv = m.Env.PyDict_SetItem(m, S, axt, axu)
	a = m.M
	if axv < 0 {
		goto g
	}
	Fn = m.G1
	axw = *(*int32)(unsafe.Add(a, uint32(Fn)+uint32(_consts[154])))
	axx = *(*int32)(unsafe.Add(a, uint32(Fn)+uint32(_consts[126])))
	axy = m.Env.PyDict_SetItem(m, S, axw, axx)
	a = m.M
	if axy < 0 {
		goto g
	}
	Fo = m.G1
	axz = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[155])))
	axA = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[239])))
	axB = m.Env.PyDict_SetItem(m, S, axz, axA)
	a = m.M
	if axB < 0 {
		goto g
	}
	Fp = m.G1
	axC = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[156])))
	axD = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[157])))
	axE = m.Env.PyDict_SetItem(m, S, axC, axD)
	a = m.M
	if axE < 0 {
		goto g
	}
	Fq = m.G1
	axF = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[158])))
	axG = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[126])))
	axH = m.Env.PyDict_SetItem(m, S, axF, axG)
	a = m.M
	if axH < 0 {
		goto g
	}
	Fr = m.G1
	axI = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[159])))
	axJ = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[126])))
	axK = m.Env.PyDict_SetItem(m, S, axI, axJ)
	a = m.M
	if axK < 0 {
		goto g
	}
	Fs = m.G1
	axL = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[160])))
	axM = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[126])))
	axN = m.Env.PyDict_SetItem(m, S, axL, axM)
	a = m.M
	if axN < 0 {
		goto g
	}
	Ft = m.G1
	axO = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[142])))
	axP = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[143])))
	axQ = m.Env.PyDict_SetItem(m, S, axO, axP)
	a = m.M
	if axQ < 0 {
		goto g
	}
	Fu = m.G1
	axR = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[139])))
	axS = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[126])))
	axT = m.Env.PyDict_SetItem(m, S, axR, axS)
	a = m.M
	if axT < 0 {
		goto g
	}
	Fv = m.G1
	axU = *(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[161])))
	axV = *(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[126])))
	axW = m.Env.PyDict_SetItem(m, S, axU, axV)
	a = m.M
	if axW < 0 {
		goto g
	}
	Fw = m.G1
	axX = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[129])))
	axY = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[130])))
	axZ = m.Env.PyDict_SetItem(m, S, axX, axY)
	a = m.M
	if axZ < 0 {
		goto g
	}
	Fx = m.G1
	ax0 = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[131])))
	ax1 = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[132])))
	ax2 = m.Env.PyDict_SetItem(m, S, ax0, ax1)
	a = m.M
	if ax2 < 0 {
		goto g
	}
	Fy = m.G1
	ax3 = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[133])))
	ax4 = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[134])))
	ax5 = m.Env.PyDict_SetItem(m, S, ax3, ax4)
	a = m.M
	if ax5 < 0 {
		goto g
	}
	Fz = m.G1
	ax6 = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[135])))
	ax7 = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[136])))
	ax8 = m.Env.PyDict_SetItem(m, S, ax6, ax7)
	a = m.M
	if ax8 < 0 {
		goto g
	}
	FA = m.G1
	ax9 = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[137])))
	aya = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[138])))
	ayb = m.Env.PyDict_SetItem(m, S, ax9, aya)
	a = m.M
	if ayb < 0 {
		goto g
	}
	FB = m.G1
	ayc = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[144])))
	ayd = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[126])))
	aye = m.Env.PyDict_SetItem(m, S, ayc, ayd)
	a = m.M
	if aye < 0 {
		goto g
	}
	FC = m.G1
	ayf = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[145])))
	ayg = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[115])))
	ayh = m.Env.PyDict_SetItem(m, S, ayf, ayg)
	a = m.M
	if ayh < 0 {
		goto g
	}
	FD = m.G1
	ayi = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[146])))
	ayj = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[115])))
	ayk = m.Env.PyDict_SetItem(m, S, ayi, ayj)
	a = m.M
	if ayk < 0 {
		goto g
	}
	FE = m.G1
	ayl = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[140])))
	aym = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[115])))
	ayn = m.Env.PyDict_SetItem(m, S, ayl, aym)
	a = m.M
	if ayn < 0 {
		goto g
	}
	FF = m.G1
	ayo = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[141])))
	ayp = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[115])))
	ayq = m.Env.PyDict_SetItem(m, S, ayo, ayp)
	a = m.M
	if ayq < 0 {
		goto g
	}
	FG = m.G1
	ayr = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[147])))
	ays = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[276])))
	ayt = m.Env.PyDict_SetItem(m, S, ayr, ays)
	a = m.M
	if ayt < 0 {
		goto g
	}
	FH = m.G1
	ayu = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[162])))
	ayv = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[126])))
	ayw = m.Env.PyDict_SetItem(m, S, ayu, ayv)
	a = m.M
	if ayw < 0 {
		goto g
	}
	FI = m.G1
	ayx = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[277])))
	ayy = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[278])))
	ayz = m.Env.PyDict_SetItem(m, S, ayx, ayy)
	a = m.M
	if ayz < 0 {
		goto g
	}
	FJ = m.G1
	ayA = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[190])))
	ayB = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[33])))
	ayC = m.Env.PyDict_SetItem(m, S, ayA, ayB)
	a = m.M
	if ayC < 0 {
		goto g
	}
	jU = m.G1
	oF = 0
	ayD = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[25])))
	ayE = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[106])))
	ayF = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[1])))
	ayG = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[281])))
	ac = Fn7544(m, jU+839680, oF, ayD, oF, ayE, ayF, ayG)
	a = m.M
	if ac == oF {
		goto g
	}
	ayH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	oG = 0
	ayI = m.G1
	ayJ = *(*int32)(unsafe.Add(a, uint32(ayI)+uint32(_consts[282])))
	FK = m.Env.PyObject_CallObject(m, ayJ, oG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+56)) = FK
	if FK != 0 {
		goto kn
	}
	bF = 1122
J:
	T1 = 0
	Vo = ac
	Vp = T1
	Vq = oG
	Vr = T1
	Vs = S
	Vt = c0
	Vu = bF
	goto hr
g:
	cH = b
	cI = am
	cJ = 0
	cK = S
	cL = c0
	cM = E7
	goto R
kn:
	ayK = m.G1
	ayL = *(*int32)(unsafe.Add(a, uint32(ayK)+uint32(_consts[100])))
	FL = Fn7536(m, ayL)
	a = m.M
	if FL == 0 {
		bF = 1126
		goto J
	}
	ayM = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ayM)+8)) = FL
	ayN = m.G1
	ayO = *(*int32)(unsafe.Add(a, uint32(ayN)+uint32(_consts[100])))
	FM = Fn7536(m, ayO)
	a = m.M
	if FM == 0 {
		bF = 1127
		goto J
	}
	ayP = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ayP)+12)) = FM
	ayQ = m.G1
	ayR = *(*int32)(unsafe.Add(a, uint32(ayQ)+uint32(_consts[100])))
	FN = Fn7536(m, ayR)
	a = m.M
	if FN == 0 {
		bF = 1128
		goto J
	}
	ayS = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ayS)+16)) = FN
	ayT = m.G1
	ayU = *(*int32)(unsafe.Add(a, uint32(ayT)+uint32(_consts[100])))
	FO = Fn7536(m, ayU)
	a = m.M
	if FO == 0 {
		bF = 1129
		goto J
	}
	ayV = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ayV)+20)) = FO
	ayW = m.G1
	ayX = *(*int32)(unsafe.Add(a, uint32(ayW)+uint32(_consts[100])))
	FP = Fn7536(m, ayX)
	a = m.M
	if FP == 0 {
		bF = 1130
		goto J
	}
	ayY = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ayY)+24)) = FP
	ayZ = m.G1
	ay0 = *(*int32)(unsafe.Add(a, uint32(ayZ)+uint32(_consts[100])))
	FQ = Fn7536(m, ay0)
	a = m.M
	if FQ == 0 {
		bF = 1131
		goto J
	}
	ay1 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ay1)+28)) = FQ
	ay2 = m.G1
	ay3 = *(*int32)(unsafe.Add(a, uint32(ay2)+uint32(_consts[100])))
	FR = Fn7536(m, ay3)
	a = m.M
	if FR == 0 {
		bF = 1132
		goto J
	}
	ay4 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ay4)+32)) = FR
	ay5 = m.G1
	ay6 = *(*int32)(unsafe.Add(a, uint32(ay5)+uint32(_consts[100])))
	FS = Fn7536(m, ay6)
	a = m.M
	if FS == 0 {
		bF = 1133
		goto J
	}
	ay7 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ay7)+36)) = FS
	ay8 = m.G1
	ay9 = *(*int32)(unsafe.Add(a, uint32(ay8)+uint32(_consts[100])))
	FT = Fn7536(m, ay9)
	a = m.M
	if FT == 0 {
		bF = 1134
		goto J
	}
	aza = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(aza)+40)) = FT
	azb = m.G1
	azc = *(*int32)(unsafe.Add(a, uint32(azb)+uint32(_consts[100])))
	FU = Fn7536(m, azc)
	a = m.M
	if FU == 0 {
		bF = 1135
		goto J
	}
	azd = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azd)+44)) = FU
	aze = m.G1
	azf = *(*int32)(unsafe.Add(a, uint32(aze)+uint32(_consts[100])))
	FV = Fn7536(m, azf)
	a = m.M
	if FV == 0 {
		bF = 1136
		goto J
	}
	azg = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azg)+48)) = FV
	azh = m.G1
	azi = *(*int32)(unsafe.Add(a, uint32(azh)+uint32(_consts[100])))
	FW = Fn7536(m, azi)
	a = m.M
	if FW == 0 {
		bF = 1137
		goto J
	}
	azj = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azj)+52)) = FW
	azk = m.G1
	azl = *(*int32)(unsafe.Add(a, uint32(azk)+uint32(_consts[100])))
	FX = Fn7536(m, azl)
	a = m.M
	if FX != 0 {
		goto ko
	}
	aW = 1138
x:
	TR = 0
	TS = ac
	TT = TR
	TU = oG
	TV = TR
	TW = S
	TX = c0
	TY = aW
kp:
	TZ = 0
	bl = TS
	bm = TT
	bn = TU
	bo = TV
	bp = TZ
	bq = TW
	br = TX
	bs = TY
	bt = TZ
	goto C
ko:
	azm = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azm)+56)) = FX
	azn = m.G1
	azo = *(*int32)(unsafe.Add(a, uint32(azn)+uint32(_consts[100])))
	FY = Fn7536(m, azo)
	a = m.M
	if FY == 0 {
		aW = 1139
		goto x
	}
	azp = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azp)+60)) = FY
	azq = m.G1
	azr = *(*int32)(unsafe.Add(a, uint32(azq)+uint32(_consts[100])))
	FZ = Fn7536(m, azr)
	a = m.M
	if FZ == 0 {
		aW = 1141
		goto x
	}
	azs = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azs)+64)) = FZ
	azt = m.G1
	azu = *(*int32)(unsafe.Add(a, uint32(azt)+uint32(_consts[100])))
	F0 = Fn7536(m, azu)
	a = m.M
	if F0 == 0 {
		aW = 1142
		goto x
	}
	azv = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azv)+68)) = F0
	azw = m.G1
	azx = *(*int32)(unsafe.Add(a, uint32(azw)+uint32(_consts[100])))
	F1 = Fn7536(m, azx)
	a = m.M
	if F1 == 0 {
		aW = 1143
		goto x
	}
	azy = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azy)+72)) = F1
	azz = m.G1
	azA = *(*int32)(unsafe.Add(a, uint32(azz)+uint32(_consts[100])))
	F2 = Fn7536(m, azA)
	a = m.M
	if F2 == 0 {
		aW = 1144
		goto x
	}
	azB = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azB)+76)) = F2
	azC = m.G1
	azD = *(*int32)(unsafe.Add(a, uint32(azC)+uint32(_consts[100])))
	F3 = Fn7536(m, azD)
	a = m.M
	if F3 == 0 {
		aW = 1145
		goto x
	}
	azE = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azE)+80)) = F3
	azF = m.G1
	azG = *(*int32)(unsafe.Add(a, uint32(azF)+uint32(_consts[100])))
	F4 = Fn7536(m, azG)
	a = m.M
	if F4 == 0 {
		aW = 1146
		goto x
	}
	azH = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azH)+84)) = F4
	azI = m.G1
	azJ = *(*int32)(unsafe.Add(a, uint32(azI)+uint32(_consts[100])))
	F5 = Fn7536(m, azJ)
	a = m.M
	if F5 == 0 {
		aW = 1147
		goto x
	}
	azK = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azK)+88)) = F5
	azL = m.G1
	azM = *(*int32)(unsafe.Add(a, uint32(azL)+uint32(_consts[100])))
	F6 = Fn7536(m, azM)
	a = m.M
	if F6 == 0 {
		aW = 1148
		goto x
	}
	azN = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azN)+92)) = F6
	azO = m.G1
	azP = *(*int32)(unsafe.Add(a, uint32(azO)+uint32(_consts[100])))
	F7 = Fn7536(m, azP)
	a = m.M
	if F7 == 0 {
		aW = 1149
		goto x
	}
	azQ = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azQ)+96)) = F7
	azR = m.G1
	azS = *(*int32)(unsafe.Add(a, uint32(azR)+uint32(_consts[100])))
	F8 = Fn7536(m, azS)
	a = m.M
	if F8 == 0 {
		aW = 1150
		goto x
	}
	azT = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azT)+100)) = F8
	azU = m.G1
	azV = *(*int32)(unsafe.Add(a, uint32(azU)+uint32(_consts[100])))
	F9 = Fn7536(m, azV)
	a = m.M
	if F9 == 0 {
		aW = 1151
		goto x
	}
	azW = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azW)+104)) = F9
	azX = m.G1
	azY = *(*int32)(unsafe.Add(a, uint32(azX)+uint32(_consts[100])))
	Ga = Fn7536(m, azY)
	a = m.M
	if Ga == 0 {
		aW = 1152
		goto x
	}
	azZ = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azZ)+108)) = Ga
	az0 = m.G1
	az1 = *(*int32)(unsafe.Add(a, uint32(az0)+uint32(_consts[100])))
	Gb = Fn7536(m, az1)
	a = m.M
	if Gb == 0 {
		aW = 1153
		goto x
	}
	az2 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(az2)+112)) = Gb
	az3 = m.G1
	az4 = *(*int32)(unsafe.Add(a, uint32(az3)+uint32(_consts[100])))
	Gc = Fn7536(m, az4)
	a = m.M
	if Gc == 0 {
		aW = 1154
		goto x
	}
	az5 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(az5)+116)) = Gc
	az6 = m.G1
	az7 = *(*int32)(unsafe.Add(a, uint32(az6)+uint32(_consts[100])))
	Gd = Fn7536(m, az7)
	a = m.M
	if Gd == 0 {
		aW = 1155
		goto x
	}
	az8 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(az8)+120)) = Gd
	az9 = m.G1
	aAa = *(*int32)(unsafe.Add(a, uint32(az9)+uint32(_consts[100])))
	Ge = Fn7536(m, aAa)
	a = m.M
	if Ge == 0 {
		aW = 1156
		goto x
	}
	aAb = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(aAb)+124)) = Ge
	aAc = m.G1
	aAd = *(*int32)(unsafe.Add(a, uint32(aAc)+uint32(_consts[100])))
	Gf = Fn7536(m, aAd)
	a = m.M
	if Gf == 0 {
		aW = 1157
		goto x
	}
	aAe = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(aAe)+128)) = Gf
	aAf = m.G1
	aAg = *(*int32)(unsafe.Add(a, uint32(aAf)+uint32(_consts[100])))
	Gg = Fn7536(m, aAg)
	a = m.M
	if Gg == 0 {
		aW = 1158
		goto x
	}
	aAh = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(aAh)+132)) = Gg
	aAi = m.G1
	aAj = *(*int32)(unsafe.Add(a, uint32(aAi)+uint32(_consts[100])))
	Gh = Fn7536(m, aAj)
	a = m.M
	if Gh == 0 {
		aW = 1159
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = S
	aAk = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(aAk)+136)) = Gh
	aAl = m.G2
	*(*int32)(unsafe.Add(a, uint32(ac)+72)) = aAl + 4059
	jV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < jV {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = jV + 1
	if jV == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = jV
	if jV != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
a3:
	Gi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Gi
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	hv = Fn7547(m, c0, b+52, -2147483647, Gi)
	a = m.M
	Gj = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < Gj {
		goto eV
	}
	Gk = Gj + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = Gk
	if Gk != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
eV:
	Gl = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < Gl {
		goto eW
	}
	Gm = Gl + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = Gm
	if Gm != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
eW:
	if hv == 0 {
		goto eU
	}
	Gn = 0
	Go = m.G1
	aAm = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[1])))
	aAn = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[25])))
	aAo = m.Env.PyDict_SetItem(m, aAm, aAn, hv)
	a = m.M
	if !(Gn <= aAo) {
		di = hv
		dj = 1122
		dk = Gn
		goto P
	}
	Gp = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < Gp {
		goto eX
	}
	Gq = Gp + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = Gq
	if Gq != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
eX:
	aAp = m.G1
	aAq = *(*int32)(unsafe.Add(a, uint32(aAp)+uint32(_consts[39])))
	T = Fn7536(m, aAq)
	a = m.M
	if T == 0 {
		goto eY
	}
	an = 1162
	g = m.Env.X_PyDict_NewPresized(m, int32(37))
	a = m.M
	if g != 0 {
		goto kq
	}
	jW = 0
	TS = T
	TT = jW
	TU = jW
	TV = jW
	TW = jW
	TX = jW
	TY = an
	goto kp
eY:
	x = 1162
	t = b
	y = 1
	goto b
kq:
	Gr = m.G1
	aAr = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[174])))
	aAs = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[275])))
	aAt = m.Env.PyDict_SetItem(m, g, aAr, aAs)
	a = m.M
	if aAt < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	Gs = m.G1
	aAu = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[112])))
	aAv = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[113])))
	aAw = m.Env.PyDict_SetItem(m, g, aAu, aAv)
	a = m.M
	if aAw < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	Gt = m.G1
	aAx = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[114])))
	aAy = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[115])))
	aAz = m.Env.PyDict_SetItem(m, g, aAx, aAy)
	a = m.M
	if aAz < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	Gu = m.G1
	aAA = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[116])))
	aAB = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[117])))
	aAC = m.Env.PyDict_SetItem(m, g, aAA, aAB)
	a = m.M
	if aAC < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	Gv = m.G1
	aAD = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[118])))
	aAE = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[113])))
	aAF = m.Env.PyDict_SetItem(m, g, aAD, aAE)
	a = m.M
	if aAF < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	Gw = m.G1
	aAG = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[119])))
	aAH = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[113])))
	aAI = m.Env.PyDict_SetItem(m, g, aAG, aAH)
	a = m.M
	if aAI < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	Gx = m.G1
	aAJ = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[120])))
	aAK = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[121])))
	aAL = m.Env.PyDict_SetItem(m, g, aAJ, aAK)
	a = m.M
	if aAL < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	Gy = m.G1
	aAM = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[122])))
	aAN = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[113])))
	aAO = m.Env.PyDict_SetItem(m, g, aAM, aAN)
	a = m.M
	if aAO < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	Gz = m.G1
	aAP = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[123])))
	aAQ = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[124])))
	aAR = m.Env.PyDict_SetItem(m, g, aAP, aAQ)
	a = m.M
	if aAR < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GA = m.G1
	aAS = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[125])))
	aAT = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[126])))
	aAU = m.Env.PyDict_SetItem(m, g, aAS, aAT)
	a = m.M
	if aAU < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GB = m.G1
	aAV = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[127])))
	aAW = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[128])))
	aAX = m.Env.PyDict_SetItem(m, g, aAV, aAW)
	a = m.M
	if aAX < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GC = m.G1
	aAY = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[149])))
	aAZ = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[150])))
	aA0 = m.Env.PyDict_SetItem(m, g, aAY, aAZ)
	a = m.M
	if aA0 < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GD = m.G1
	aA1 = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[52])))
	aA2 = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[151])))
	aA3 = m.Env.PyDict_SetItem(m, g, aA1, aA2)
	a = m.M
	if aA3 < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GE = m.G1
	aA4 = *(*int32)(unsafe.Add(a, uint32(GE)+uint32(_consts[152])))
	aA5 = *(*int32)(unsafe.Add(a, uint32(GE)+uint32(_consts[153])))
	aA6 = m.Env.PyDict_SetItem(m, g, aA4, aA5)
	a = m.M
	if aA6 < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GF = m.G1
	aA7 = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[154])))
	aA8 = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[126])))
	aA9 = m.Env.PyDict_SetItem(m, g, aA7, aA8)
	a = m.M
	if aA9 < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GG = m.G1
	aBa = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[155])))
	aBb = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[244])))
	aBc = m.Env.PyDict_SetItem(m, g, aBa, aBb)
	a = m.M
	if aBc < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GH = m.G1
	aBd = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[156])))
	aBe = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[157])))
	aBf = m.Env.PyDict_SetItem(m, g, aBd, aBe)
	a = m.M
	if aBf < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GI = m.G1
	aBg = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[158])))
	aBh = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[126])))
	aBi = m.Env.PyDict_SetItem(m, g, aBg, aBh)
	a = m.M
	if aBi < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GJ = m.G1
	aBj = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[159])))
	aBk = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[126])))
	aBl = m.Env.PyDict_SetItem(m, g, aBj, aBk)
	a = m.M
	if aBl < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GK = m.G1
	aBm = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[160])))
	aBn = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[126])))
	aBo = m.Env.PyDict_SetItem(m, g, aBm, aBn)
	a = m.M
	if aBo < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GL = m.G1
	aBp = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[142])))
	aBq = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[143])))
	aBr = m.Env.PyDict_SetItem(m, g, aBp, aBq)
	a = m.M
	if aBr < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GM = m.G1
	aBs = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[139])))
	aBt = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[126])))
	aBu = m.Env.PyDict_SetItem(m, g, aBs, aBt)
	a = m.M
	if aBu < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GN = m.G1
	aBv = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[161])))
	aBw = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[126])))
	aBx = m.Env.PyDict_SetItem(m, g, aBv, aBw)
	a = m.M
	if aBx < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GO = m.G1
	aBy = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[129])))
	aBz = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[130])))
	aBA = m.Env.PyDict_SetItem(m, g, aBy, aBz)
	a = m.M
	if aBA < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GP = m.G1
	aBB = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[131])))
	aBC = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[132])))
	aBD = m.Env.PyDict_SetItem(m, g, aBB, aBC)
	a = m.M
	if aBD < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GQ = m.G1
	aBE = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[133])))
	aBF = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[134])))
	aBG = m.Env.PyDict_SetItem(m, g, aBE, aBF)
	a = m.M
	if aBG < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GR = m.G1
	aBH = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[135])))
	aBI = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[136])))
	aBJ = m.Env.PyDict_SetItem(m, g, aBH, aBI)
	a = m.M
	if aBJ < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GS = m.G1
	aBK = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[137])))
	aBL = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[138])))
	aBM = m.Env.PyDict_SetItem(m, g, aBK, aBL)
	a = m.M
	if aBM < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GT = m.G1
	aBN = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[144])))
	aBO = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[126])))
	aBP = m.Env.PyDict_SetItem(m, g, aBN, aBO)
	a = m.M
	if aBP < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GU = m.G1
	aBQ = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[145])))
	aBR = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[115])))
	aBS = m.Env.PyDict_SetItem(m, g, aBQ, aBR)
	a = m.M
	if aBS < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GV = m.G1
	aBT = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[146])))
	aBU = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[115])))
	aBV = m.Env.PyDict_SetItem(m, g, aBT, aBU)
	a = m.M
	if aBV < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GW = m.G1
	aBW = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[140])))
	aBX = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[115])))
	aBY = m.Env.PyDict_SetItem(m, g, aBW, aBX)
	a = m.M
	if aBY < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GX = m.G1
	aBZ = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[141])))
	aB0 = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[115])))
	aB1 = m.Env.PyDict_SetItem(m, g, aBZ, aB0)
	a = m.M
	if aB1 < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GY = m.G1
	aB2 = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[147])))
	aB3 = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[276])))
	aB4 = m.Env.PyDict_SetItem(m, g, aB2, aB3)
	a = m.M
	if aB4 < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GZ = m.G1
	aB5 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[162])))
	aB6 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[126])))
	aB7 = m.Env.PyDict_SetItem(m, g, aB5, aB6)
	a = m.M
	if aB7 < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	G4 = m.G1
	aB8 = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[277])))
	aB9 = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[278])))
	aCa = m.Env.PyDict_SetItem(m, g, aB8, aB9)
	a = m.M
	if aCa < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	Ha = m.G1
	aCb = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[190])))
	aCc = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[275])))
	aCd = m.Env.PyDict_SetItem(m, g, aCb, aCc)
	a = m.M
	if aCd < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	jX = m.G1
	oH = 0
	aCe = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[25])))
	aCf = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[106])))
	aCg = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[1])))
	aCh = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[283])))
	ad = Fn7544(m, jX+839696, oH, aCe, oH, aCf, aCg, aCh)
	a = m.M
	if ad == oH {
		aT = T
		aU = g
		aV = an
		goto v
	}
	aCi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	oI = 0
	aCj = m.G1
	aCk = *(*int32)(unsafe.Add(a, uint32(aCj)+uint32(_consts[282])))
	Hb = m.Env.PyObject_CallObject(m, aCk, oI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = Hb
	if Hb != 0 {
		goto kr
	}
	Hc = 0
	T2 = T
	T3 = Hc
	T4 = Hc
	T5 = g
	T6 = ad
	T7 = oI
	T8 = an
	goto kk
v:
	iv = 0
	bl = aT
	bm = iv
	bn = iv
	bo = iv
	bp = aU
	bq = iv
	br = iv
	bs = aV
	bt = iv
	goto C
kr:
	aCl = m.G1
	aCm = *(*int32)(unsafe.Add(a, uint32(aCl)+uint32(_consts[100])))
	Hd = Fn7536(m, aCm)
	a = m.M
	if Hd != 0 {
		goto ks
	}
	aB = 1166
p:
	pJ = T
	pK = 0
	pL = g
	pM = ad
	pN = oI
	pO = aB
	goto aC
ks:
	aCn = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCn)+8)) = Hd
	aCo = m.G1
	aCp = *(*int32)(unsafe.Add(a, uint32(aCo)+uint32(_consts[100])))
	He = Fn7536(m, aCp)
	a = m.M
	if He == 0 {
		aB = 1167
		goto p
	}
	aCq = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCq)+12)) = He
	aCr = m.G1
	aCs = *(*int32)(unsafe.Add(a, uint32(aCr)+uint32(_consts[100])))
	Hf = Fn7536(m, aCs)
	a = m.M
	if Hf == 0 {
		aB = 1168
		goto p
	}
	aCt = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCt)+16)) = Hf
	aCu = m.G1
	aCv = *(*int32)(unsafe.Add(a, uint32(aCu)+uint32(_consts[100])))
	Hg = Fn7536(m, aCv)
	a = m.M
	if Hg == 0 {
		aB = 1169
		goto p
	}
	aCw = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCw)+20)) = Hg
	aCx = m.G1
	aCy = *(*int32)(unsafe.Add(a, uint32(aCx)+uint32(_consts[100])))
	Hh = Fn7536(m, aCy)
	a = m.M
	if Hh == 0 {
		aB = 1170
		goto p
	}
	aCz = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCz)+24)) = Hh
	aCA = m.G1
	aCB = *(*int32)(unsafe.Add(a, uint32(aCA)+uint32(_consts[100])))
	Hi = Fn7536(m, aCB)
	a = m.M
	if Hi == 0 {
		aB = 1171
		goto p
	}
	aCC = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCC)+28)) = Hi
	aCD = m.G1
	aCE = *(*int32)(unsafe.Add(a, uint32(aCD)+uint32(_consts[100])))
	Hj = Fn7536(m, aCE)
	a = m.M
	if Hj == 0 {
		aB = 1172
		goto p
	}
	aCF = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCF)+32)) = Hj
	aCG = m.G1
	aCH = *(*int32)(unsafe.Add(a, uint32(aCG)+uint32(_consts[100])))
	Hk = Fn7536(m, aCH)
	a = m.M
	if Hk == 0 {
		aB = 1173
		goto p
	}
	aCI = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCI)+36)) = Hk
	aCJ = m.G1
	aCK = *(*int32)(unsafe.Add(a, uint32(aCJ)+uint32(_consts[100])))
	Hl = Fn7536(m, aCK)
	a = m.M
	if Hl == 0 {
		aB = 1174
		goto p
	}
	aCL = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCL)+40)) = Hl
	aCM = m.G1
	aCN = *(*int32)(unsafe.Add(a, uint32(aCM)+uint32(_consts[100])))
	Hm = Fn7536(m, aCN)
	a = m.M
	if Hm == 0 {
		aB = 1178
		goto p
	}
	aCO = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCO)+44)) = Hm
	aCP = m.G1
	aCQ = *(*int32)(unsafe.Add(a, uint32(aCP)+uint32(_consts[100])))
	Hn = Fn7536(m, aCQ)
	a = m.M
	if Hn == 0 {
		aB = 1179
		goto p
	}
	aCR = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCR)+48)) = Hn
	aCS = m.G1
	aCT = *(*int32)(unsafe.Add(a, uint32(aCS)+uint32(_consts[100])))
	Ho = Fn7536(m, aCT)
	a = m.M
	if Ho == 0 {
		aB = 1180
		goto p
	}
	aCU = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCU)+52)) = Ho
	aCV = m.G1
	aCW = *(*int32)(unsafe.Add(a, uint32(aCV)+uint32(_consts[100])))
	Hp = Fn7536(m, aCW)
	a = m.M
	if Hp == 0 {
		aB = 1181
		goto p
	}
	aCX = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCX)+56)) = Hp
	aCY = m.G1
	aCZ = *(*int32)(unsafe.Add(a, uint32(aCY)+uint32(_consts[100])))
	Hq = Fn7536(m, aCZ)
	a = m.M
	if Hq == 0 {
		aB = 1182
		goto p
	}
	aC0 = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aC0)+60)) = Hq
	aC1 = m.G1
	aC2 = *(*int32)(unsafe.Add(a, uint32(aC1)+uint32(_consts[100])))
	Hr = Fn7536(m, aC2)
	a = m.M
	if Hr == 0 {
		aB = 1184
		goto p
	}
	aC3 = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aC3)+64)) = Hr
	aC4 = m.G1
	aC5 = *(*int32)(unsafe.Add(a, uint32(aC4)+uint32(_consts[100])))
	Hs = Fn7536(m, aC5)
	a = m.M
	if Hs == 0 {
		aB = 1185
		goto p
	}
	aC6 = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aC6)+68)) = Hs
	aC7 = m.G1
	aC8 = *(*int32)(unsafe.Add(a, uint32(aC7)+uint32(_consts[100])))
	Ht = Fn7536(m, aC8)
	a = m.M
	if Ht == 0 {
		aB = 1186
		goto p
	}
	aC9 = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aC9)+72)) = Ht
	aDa = m.G1
	aDb = *(*int32)(unsafe.Add(a, uint32(aDa)+uint32(_consts[100])))
	Hu = Fn7536(m, aDb)
	a = m.M
	if Hu == 0 {
		aB = 1187
		goto p
	}
	aDc = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDc)+76)) = Hu
	aDd = m.G1
	aDe = *(*int32)(unsafe.Add(a, uint32(aDd)+uint32(_consts[100])))
	Hv = Fn7536(m, aDe)
	a = m.M
	if Hv == 0 {
		aB = 1188
		goto p
	}
	aDf = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDf)+80)) = Hv
	aDg = m.G1
	aDh = *(*int32)(unsafe.Add(a, uint32(aDg)+uint32(_consts[100])))
	Hw = Fn7536(m, aDh)
	a = m.M
	if Hw == 0 {
		aB = 1189
		goto p
	}
	aDi = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDi)+84)) = Hw
	aDj = m.G1
	aDk = *(*int32)(unsafe.Add(a, uint32(aDj)+uint32(_consts[100])))
	Hx = Fn7536(m, aDk)
	a = m.M
	if Hx == 0 {
		aB = 1190
		goto p
	}
	aDl = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDl)+88)) = Hx
	aDm = m.G1
	aDn = *(*int32)(unsafe.Add(a, uint32(aDm)+uint32(_consts[100])))
	Hy = Fn7536(m, aDn)
	a = m.M
	if Hy == 0 {
		aB = 1191
		goto p
	}
	aDo = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDo)+92)) = Hy
	aDp = m.G1
	aDq = *(*int32)(unsafe.Add(a, uint32(aDp)+uint32(_consts[100])))
	Hz = Fn7536(m, aDq)
	a = m.M
	if Hz == 0 {
		aB = 1192
		goto p
	}
	aDr = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDr)+96)) = Hz
	aDs = m.G1
	aDt = *(*int32)(unsafe.Add(a, uint32(aDs)+uint32(_consts[100])))
	HA = Fn7536(m, aDt)
	a = m.M
	if HA == 0 {
		aB = 1193
		goto p
	}
	aDu = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDu)+100)) = HA
	aDv = m.G1
	aDw = *(*int32)(unsafe.Add(a, uint32(aDv)+uint32(_consts[100])))
	HB = Fn7536(m, aDw)
	a = m.M
	if HB == 0 {
		aB = 1194
		goto p
	}
	aDx = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDx)+104)) = HB
	aDy = m.G1
	aDz = *(*int32)(unsafe.Add(a, uint32(aDy)+uint32(_consts[100])))
	HC = Fn7536(m, aDz)
	a = m.M
	if HC == 0 {
		aB = 1195
		goto p
	}
	aDA = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDA)+108)) = HC
	aDB = m.G1
	aDC = *(*int32)(unsafe.Add(a, uint32(aDB)+uint32(_consts[100])))
	HD = Fn7536(m, aDC)
	a = m.M
	if HD == 0 {
		aB = 1196
		goto p
	}
	aDD = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDD)+112)) = HD
	aDE = m.G1
	aDF = *(*int32)(unsafe.Add(a, uint32(aDE)+uint32(_consts[100])))
	HE = Fn7536(m, aDF)
	a = m.M
	if HE == 0 {
		aB = 1197
		goto p
	}
	aDG = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDG)+116)) = HE
	aDH = m.G1
	aDI = *(*int32)(unsafe.Add(a, uint32(aDH)+uint32(_consts[100])))
	HF = Fn7536(m, aDI)
	a = m.M
	if HF == 0 {
		aB = 1198
		goto p
	}
	aDJ = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDJ)+120)) = HF
	aDK = m.G1
	aDL = *(*int32)(unsafe.Add(a, uint32(aDK)+uint32(_consts[100])))
	HG = Fn7536(m, aDL)
	a = m.M
	if HG == 0 {
		aB = 1199
		goto p
	}
	aDM = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDM)+124)) = HG
	aDN = m.G1
	aDO = *(*int32)(unsafe.Add(a, uint32(aDN)+uint32(_consts[100])))
	HH = Fn7536(m, aDO)
	a = m.M
	if HH == 0 {
		aB = 1200
		goto p
	}
	aDP = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDP)+128)) = HH
	aDQ = m.G1
	aDR = *(*int32)(unsafe.Add(a, uint32(aDQ)+uint32(_consts[100])))
	HI = Fn7536(m, aDR)
	a = m.M
	if HI == 0 {
		aB = 1201
		goto p
	}
	aDS = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDS)+132)) = HI
	aDT = m.G1
	aDU = *(*int32)(unsafe.Add(a, uint32(aDT)+uint32(_consts[100])))
	HJ = Fn7536(m, aDU)
	a = m.M
	if HJ == 0 {
		aB = 1202
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = g
	aDV = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDV)+136)) = HJ
	aDW = m.G2
	*(*int32)(unsafe.Add(a, uint32(ad)+72)) = aDW + 4060
	jY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < jY {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jY + 1
	if jY == 1073741823 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = jY
	if jY != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
a4:
	HK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	hw = Fn7547(m, T, b+52, -2147483647, HK)
	a = m.M
	HL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < HL {
		goto eZ
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = HM
	if HM != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
eZ:
	HN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < HN {
		goto e0
	}
	HO = HN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = HO
	if HO != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
e0:
	if hw == 0 {
		goto eY
	}
	HP = 0
	HQ = m.G1
	aDX = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[1])))
	aDY = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[25])))
	aDZ = m.Env.PyDict_SetItem(m, aDX, aDY, hw)
	a = m.M
	if !(HP <= aDZ) {
		di = hw
		dj = 1162
		dk = HP
		goto P
	}
	HR = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < HR {
		goto e1
	}
	HS = HR + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = HS
	if HS != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
e1:
	aD0 = m.G1
	aD1 = *(*int32)(unsafe.Add(a, uint32(aD0)+uint32(_consts[39])))
	ea = Fn7536(m, aD1)
	a = m.M
	if ea == 0 {
		goto e2
	}
	aa = m.Env.X_PyDict_NewPresized(m, int32(37))
	a = m.M
	if aa != 0 {
		goto kt
	}
	l4 = b
	l5 = am
	l6 = 0
	l7 = ea
	l8 = 1205
	goto bD
e2:
	x = 1205
	t = b
	y = 1
	goto b
kt:
	HT = m.G1
	aD2 = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[110])))
	aD3 = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[284])))
	aD4 = m.Env.PyDict_SetItem(m, aa, aD2, aD3)
	a = m.M
	if aD4 < 0 {
		goto h
	}
	HU = m.G1
	aD5 = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[112])))
	aD6 = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[113])))
	aD7 = m.Env.PyDict_SetItem(m, aa, aD5, aD6)
	a = m.M
	if aD7 < 0 {
		goto h
	}
	HV = m.G1
	aD8 = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[114])))
	aD9 = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[115])))
	aEa = m.Env.PyDict_SetItem(m, aa, aD8, aD9)
	a = m.M
	if aEa < 0 {
		goto h
	}
	HW = m.G1
	aEb = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[116])))
	aEc = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[117])))
	aEd = m.Env.PyDict_SetItem(m, aa, aEb, aEc)
	a = m.M
	if aEd < 0 {
		goto h
	}
	HX = m.G1
	aEe = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[118])))
	aEf = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[113])))
	aEg = m.Env.PyDict_SetItem(m, aa, aEe, aEf)
	a = m.M
	if aEg < 0 {
		goto h
	}
	HY = m.G1
	aEh = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[119])))
	aEi = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[113])))
	aEj = m.Env.PyDict_SetItem(m, aa, aEh, aEi)
	a = m.M
	if aEj < 0 {
		goto h
	}
	HZ = m.G1
	aEk = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[120])))
	aEl = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[121])))
	aEm = m.Env.PyDict_SetItem(m, aa, aEk, aEl)
	a = m.M
	if aEm < 0 {
		goto h
	}
	H0 = m.G1
	aEn = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[122])))
	aEo = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[113])))
	aEp = m.Env.PyDict_SetItem(m, aa, aEn, aEo)
	a = m.M
	if aEp < 0 {
		goto h
	}
	H1 = m.G1
	aEq = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[123])))
	aEr = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[124])))
	aEs = m.Env.PyDict_SetItem(m, aa, aEq, aEr)
	a = m.M
	if aEs < 0 {
		goto h
	}
	H2 = m.G1
	aEt = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[125])))
	aEu = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[126])))
	aEv = m.Env.PyDict_SetItem(m, aa, aEt, aEu)
	a = m.M
	if aEv < 0 {
		goto h
	}
	H3 = m.G1
	aEw = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[127])))
	aEx = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[128])))
	aEy = m.Env.PyDict_SetItem(m, aa, aEw, aEx)
	a = m.M
	if aEy < 0 {
		goto h
	}
	H4 = m.G1
	aEz = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[149])))
	aEA = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[150])))
	aEB = m.Env.PyDict_SetItem(m, aa, aEz, aEA)
	a = m.M
	if aEB < 0 {
		goto h
	}
	H5 = m.G1
	aEC = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[52])))
	aED = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[151])))
	aEE = m.Env.PyDict_SetItem(m, aa, aEC, aED)
	a = m.M
	if aEE < 0 {
		goto h
	}
	H6 = m.G1
	aEF = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[152])))
	aEG = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[153])))
	aEH = m.Env.PyDict_SetItem(m, aa, aEF, aEG)
	a = m.M
	if aEH < 0 {
		goto h
	}
	H7 = m.G1
	aEI = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[154])))
	aEJ = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[126])))
	aEK = m.Env.PyDict_SetItem(m, aa, aEI, aEJ)
	a = m.M
	if aEK < 0 {
		goto h
	}
	H8 = m.G1
	aEL = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[155])))
	aEM = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[239])))
	aEN = m.Env.PyDict_SetItem(m, aa, aEL, aEM)
	a = m.M
	if aEN < 0 {
		goto h
	}
	H9 = m.G1
	aEO = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[156])))
	aEP = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[157])))
	aEQ = m.Env.PyDict_SetItem(m, aa, aEO, aEP)
	a = m.M
	if aEQ < 0 {
		goto h
	}
	Ia = m.G1
	aER = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[158])))
	aES = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[126])))
	aET = m.Env.PyDict_SetItem(m, aa, aER, aES)
	a = m.M
	if aET < 0 {
		goto h
	}
	Ib = m.G1
	aEU = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[159])))
	aEV = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[126])))
	aEW = m.Env.PyDict_SetItem(m, aa, aEU, aEV)
	a = m.M
	if aEW < 0 {
		goto h
	}
	Ic = m.G1
	aEX = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[160])))
	aEY = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[126])))
	aEZ = m.Env.PyDict_SetItem(m, aa, aEX, aEY)
	a = m.M
	if aEZ < 0 {
		goto h
	}
	Id = m.G1
	aE0 = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[142])))
	aE1 = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[143])))
	aE2 = m.Env.PyDict_SetItem(m, aa, aE0, aE1)
	a = m.M
	if aE2 < 0 {
		goto h
	}
	Ie = m.G1
	aE3 = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[139])))
	aE4 = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[126])))
	aE5 = m.Env.PyDict_SetItem(m, aa, aE3, aE4)
	a = m.M
	if aE5 < 0 {
		goto h
	}
	If = m.G1
	aE6 = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[161])))
	aE7 = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[126])))
	aE8 = m.Env.PyDict_SetItem(m, aa, aE6, aE7)
	a = m.M
	if aE8 < 0 {
		goto h
	}
	Ig = m.G1
	aE9 = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[129])))
	aFa = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[130])))
	aFb = m.Env.PyDict_SetItem(m, aa, aE9, aFa)
	a = m.M
	if aFb < 0 {
		goto h
	}
	Ih = m.G1
	aFc = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[131])))
	aFd = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[132])))
	aFe = m.Env.PyDict_SetItem(m, aa, aFc, aFd)
	a = m.M
	if aFe < 0 {
		goto h
	}
	Ii = m.G1
	aFf = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[133])))
	aFg = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[134])))
	aFh = m.Env.PyDict_SetItem(m, aa, aFf, aFg)
	a = m.M
	if aFh < 0 {
		goto h
	}
	Ij = m.G1
	aFi = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[135])))
	aFj = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[136])))
	aFk = m.Env.PyDict_SetItem(m, aa, aFi, aFj)
	a = m.M
	if aFk < 0 {
		goto h
	}
	Ik = m.G1
	aFl = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[137])))
	aFm = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[138])))
	aFn = m.Env.PyDict_SetItem(m, aa, aFl, aFm)
	a = m.M
	if aFn < 0 {
		goto h
	}
	Il = m.G1
	aFo = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[144])))
	aFp = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[126])))
	aFq = m.Env.PyDict_SetItem(m, aa, aFo, aFp)
	a = m.M
	if aFq < 0 {
		goto h
	}
	Im = m.G1
	aFr = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[145])))
	aFs = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[115])))
	aFt = m.Env.PyDict_SetItem(m, aa, aFr, aFs)
	a = m.M
	if aFt < 0 {
		goto h
	}
	In = m.G1
	aFu = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[146])))
	aFv = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[115])))
	aFw = m.Env.PyDict_SetItem(m, aa, aFu, aFv)
	a = m.M
	if aFw < 0 {
		goto h
	}
	Io = m.G1
	aFx = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[140])))
	aFy = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[115])))
	aFz = m.Env.PyDict_SetItem(m, aa, aFx, aFy)
	a = m.M
	if aFz < 0 {
		goto h
	}
	Ip = m.G1
	aFA = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[141])))
	aFB = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[115])))
	aFC = m.Env.PyDict_SetItem(m, aa, aFA, aFB)
	a = m.M
	if aFC < 0 {
		goto h
	}
	Iq = m.G1
	aFD = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[147])))
	aFE = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[276])))
	aFF = m.Env.PyDict_SetItem(m, aa, aFD, aFE)
	a = m.M
	if aFF < 0 {
		goto h
	}
	Ir = m.G1
	aFG = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[162])))
	aFH = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[126])))
	aFI = m.Env.PyDict_SetItem(m, aa, aFG, aFH)
	a = m.M
	if aFI < 0 {
		goto h
	}
	Is = m.G1
	aFJ = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[277])))
	aFK = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[278])))
	aFL = m.Env.PyDict_SetItem(m, aa, aFJ, aFK)
	a = m.M
	if aFL < 0 {
		goto h
	}
	It = m.G1
	aFM = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[190])))
	aFN = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[33])))
	aFO = m.Env.PyDict_SetItem(m, aa, aFM, aFN)
	a = m.M
	if aFO < 0 {
		goto h
	}
	jZ = m.G1
	oJ = 0
	aFP = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[25])))
	aFQ = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[106])))
	aFR = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[1])))
	aFS = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[285])))
	aj = Fn7544(m, jZ+839712, oJ, aFP, oJ, aFQ, aFR, aFS)
	a = m.M
	if aj == oJ {
		goto h
	}
	aFT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	aFU = m.G1
	aFV = *(*int32)(unsafe.Add(a, uint32(aFU)+uint32(_consts[282])))
	Iu = m.Env.PyObject_CallObject(m, aFV, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+56)) = Iu
	if Iu != 0 {
		goto ku
	}
	az = 1205
o:
	m4 = 0
	m5 = aj
	m6 = ea
	m7 = aa
	m8 = az
	goto a1
h:
	cH = b
	cI = am
	cJ = 0
	cK = ea
	cL = aa
	cM = 1205
	goto R
ku:
	aFW = m.G1
	aFX = *(*int32)(unsafe.Add(a, uint32(aFW)+uint32(_consts[100])))
	Iv = Fn7536(m, aFX)
	a = m.M
	if Iv == 0 {
		az = 1209
		goto o
	}
	aFY = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aFY)+8)) = Iv
	aFZ = m.G1
	aF0 = *(*int32)(unsafe.Add(a, uint32(aFZ)+uint32(_consts[100])))
	Iw = Fn7536(m, aF0)
	a = m.M
	if Iw == 0 {
		az = 1210
		goto o
	}
	aF1 = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aF1)+12)) = Iw
	aF2 = m.G1
	aF3 = *(*int32)(unsafe.Add(a, uint32(aF2)+uint32(_consts[100])))
	Ix = Fn7536(m, aF3)
	a = m.M
	if Ix == 0 {
		az = 1211
		goto o
	}
	aF4 = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aF4)+16)) = Ix
	aF5 = m.G1
	aF6 = *(*int32)(unsafe.Add(a, uint32(aF5)+uint32(_consts[100])))
	Iy = Fn7536(m, aF6)
	a = m.M
	if Iy == 0 {
		az = 1212
		goto o
	}
	aF7 = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aF7)+20)) = Iy
	aF8 = m.G1
	aF9 = *(*int32)(unsafe.Add(a, uint32(aF8)+uint32(_consts[100])))
	Iz = Fn7536(m, aF9)
	a = m.M
	if Iz == 0 {
		az = 1213
		goto o
	}
	aGa = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGa)+24)) = Iz
	aGb = m.G1
	aGc = *(*int32)(unsafe.Add(a, uint32(aGb)+uint32(_consts[100])))
	IA = Fn7536(m, aGc)
	a = m.M
	if IA == 0 {
		az = 1214
		goto o
	}
	aGd = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGd)+28)) = IA
	aGe = m.G1
	aGf = *(*int32)(unsafe.Add(a, uint32(aGe)+uint32(_consts[100])))
	IB = Fn7536(m, aGf)
	a = m.M
	if IB == 0 {
		az = 1215
		goto o
	}
	aGg = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGg)+32)) = IB
	aGh = m.G1
	aGi = *(*int32)(unsafe.Add(a, uint32(aGh)+uint32(_consts[100])))
	IC = Fn7536(m, aGi)
	a = m.M
	if IC == 0 {
		az = 1216
		goto o
	}
	aGj = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGj)+36)) = IC
	aGk = m.G1
	aGl = *(*int32)(unsafe.Add(a, uint32(aGk)+uint32(_consts[100])))
	ID = Fn7536(m, aGl)
	a = m.M
	if ID == 0 {
		az = 1217
		goto o
	}
	aGm = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGm)+40)) = ID
	aGn = m.G1
	aGo = *(*int32)(unsafe.Add(a, uint32(aGn)+uint32(_consts[100])))
	IE = Fn7536(m, aGo)
	a = m.M
	if IE == 0 {
		az = 1218
		goto o
	}
	aGp = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGp)+44)) = IE
	aGq = m.G1
	aGr = *(*int32)(unsafe.Add(a, uint32(aGq)+uint32(_consts[100])))
	IF = Fn7536(m, aGr)
	a = m.M
	if IF == 0 {
		az = 1219
		goto o
	}
	aGs = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGs)+48)) = IF
	aGt = m.G1
	aGu = *(*int32)(unsafe.Add(a, uint32(aGt)+uint32(_consts[100])))
	IG = Fn7536(m, aGu)
	a = m.M
	if IG == 0 {
		az = 1220
		goto o
	}
	aGv = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGv)+52)) = IG
	aGw = m.G1
	aGx = *(*int32)(unsafe.Add(a, uint32(aGw)+uint32(_consts[100])))
	IH = Fn7536(m, aGx)
	a = m.M
	if IH == 0 {
		az = 1221
		goto o
	}
	aGy = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGy)+56)) = IH
	aGz = m.G1
	aGA = *(*int32)(unsafe.Add(a, uint32(aGz)+uint32(_consts[100])))
	II = Fn7536(m, aGA)
	a = m.M
	if II == 0 {
		az = 1222
		goto o
	}
	aGB = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGB)+60)) = II
	aGC = m.G1
	aGD = *(*int32)(unsafe.Add(a, uint32(aGC)+uint32(_consts[100])))
	IJ = Fn7536(m, aGD)
	a = m.M
	if IJ == 0 {
		az = 1224
		goto o
	}
	aGE = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGE)+64)) = IJ
	aGF = m.G1
	aGG = *(*int32)(unsafe.Add(a, uint32(aGF)+uint32(_consts[100])))
	IK = Fn7536(m, aGG)
	a = m.M
	if IK == 0 {
		az = 1225
		goto o
	}
	aGH = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGH)+68)) = IK
	aGI = m.G1
	aGJ = *(*int32)(unsafe.Add(a, uint32(aGI)+uint32(_consts[100])))
	IL = Fn7536(m, aGJ)
	a = m.M
	if IL == 0 {
		az = 1226
		goto o
	}
	aGK = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGK)+72)) = IL
	aGL = m.G1
	aGM = *(*int32)(unsafe.Add(a, uint32(aGL)+uint32(_consts[100])))
	IM = Fn7536(m, aGM)
	a = m.M
	if IM == 0 {
		az = 1227
		goto o
	}
	aGN = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGN)+76)) = IM
	aGO = m.G1
	aGP = *(*int32)(unsafe.Add(a, uint32(aGO)+uint32(_consts[100])))
	IN = Fn7536(m, aGP)
	a = m.M
	if IN == 0 {
		az = 1228
		goto o
	}
	aGQ = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGQ)+80)) = IN
	aGR = m.G1
	aGS = *(*int32)(unsafe.Add(a, uint32(aGR)+uint32(_consts[100])))
	IO = Fn7536(m, aGS)
	a = m.M
	if IO == 0 {
		az = 1229
		goto o
	}
	aGT = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGT)+84)) = IO
	aGU = m.G1
	aGV = *(*int32)(unsafe.Add(a, uint32(aGU)+uint32(_consts[100])))
	IP = Fn7536(m, aGV)
	a = m.M
	if IP == 0 {
		az = 1230
		goto o
	}
	aGW = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGW)+88)) = IP
	aGX = m.G1
	aGY = *(*int32)(unsafe.Add(a, uint32(aGX)+uint32(_consts[100])))
	IQ = Fn7536(m, aGY)
	a = m.M
	if IQ == 0 {
		az = 1231
		goto o
	}
	aGZ = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGZ)+92)) = IQ
	aG0 = m.G1
	aG1 = *(*int32)(unsafe.Add(a, uint32(aG0)+uint32(_consts[100])))
	IR = Fn7536(m, aG1)
	a = m.M
	if IR == 0 {
		az = 1232
		goto o
	}
	aG2 = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aG2)+96)) = IR
	aG3 = m.G1
	aG4 = *(*int32)(unsafe.Add(a, uint32(aG3)+uint32(_consts[100])))
	IS = Fn7536(m, aG4)
	a = m.M
	if IS == 0 {
		az = 1233
		goto o
	}
	aG5 = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aG5)+100)) = IS
	aG6 = m.G1
	aG7 = *(*int32)(unsafe.Add(a, uint32(aG6)+uint32(_consts[100])))
	IT = Fn7536(m, aG7)
	a = m.M
	if IT == 0 {
		az = 1234
		goto o
	}
	aG8 = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aG8)+104)) = IT
	aG9 = m.G1
	aHa = *(*int32)(unsafe.Add(a, uint32(aG9)+uint32(_consts[100])))
	IU = Fn7536(m, aHa)
	a = m.M
	if IU == 0 {
		az = 1235
		goto o
	}
	aHb = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aHb)+108)) = IU
	aHc = m.G1
	aHd = *(*int32)(unsafe.Add(a, uint32(aHc)+uint32(_consts[100])))
	IV = Fn7536(m, aHd)
	a = m.M
	if IV == 0 {
		az = 1236
		goto o
	}
	aHe = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aHe)+112)) = IV
	aHf = m.G1
	aHg = *(*int32)(unsafe.Add(a, uint32(aHf)+uint32(_consts[100])))
	IW = Fn7536(m, aHg)
	a = m.M
	if IW == 0 {
		az = 1237
		goto o
	}
	aHh = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aHh)+116)) = IW
	aHi = m.G1
	aHj = *(*int32)(unsafe.Add(a, uint32(aHi)+uint32(_consts[100])))
	IX = Fn7536(m, aHj)
	a = m.M
	if IX == 0 {
		az = 1238
		goto o
	}
	aHk = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aHk)+120)) = IX
	aHl = m.G1
	aHm = *(*int32)(unsafe.Add(a, uint32(aHl)+uint32(_consts[100])))
	IY = Fn7536(m, aHm)
	a = m.M
	if IY == 0 {
		az = 1239
		goto o
	}
	aHn = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aHn)+124)) = IY
	aHo = m.G1
	aHp = *(*int32)(unsafe.Add(a, uint32(aHo)+uint32(_consts[100])))
	IZ = Fn7536(m, aHp)
	a = m.M
	if IZ == 0 {
		az = 1240
		goto o
	}
	aHq = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aHq)+128)) = IZ
	aHr = m.G1
	aHs = *(*int32)(unsafe.Add(a, uint32(aHr)+uint32(_consts[100])))
	I0 = Fn7536(m, aHs)
	a = m.M
	if I0 == 0 {
		az = 1241
		goto o
	}
	aHt = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aHt)+132)) = I0
	aHu = m.G1
	aHv = *(*int32)(unsafe.Add(a, uint32(aHu)+uint32(_consts[100])))
	I1 = Fn7536(m, aHv)
	a = m.M
	if I1 == 0 {
		az = 1242
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = aa
	aHw = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aHw)+136)) = I1
	aHx = m.G2
	*(*int32)(unsafe.Add(a, uint32(aj)+72)) = aHx + 4061
	j0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < j0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = j0 + 1
	if j0 == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = j0
	if j0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a5:
	I2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	hx = Fn7547(m, ea, b+52, -2147483647, I2)
	a = m.M
	I3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < I3 {
		goto e3
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = I4
	if I4 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
e3:
	I5 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < I5 {
		goto e4
	}
	I6 = I5 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = I6
	if I6 != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
e4:
	if hx == 0 {
		goto e2
	}
	I7 = 0
	I8 = m.G1
	aHy = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[1])))
	aHz = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[25])))
	aHA = m.Env.PyDict_SetItem(m, aHy, aHz, hx)
	a = m.M
	if !(I7 <= aHA) {
		di = hx
		dj = 1205
		dk = I7
		goto P
	}
	I9 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < I9 {
		goto e5
	}
	Ja = I9 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = Ja
	if Ja != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
e5:
	aHB = m.G1
	aHC = *(*int32)(unsafe.Add(a, uint32(aHB)+uint32(_consts[39])))
	eb = Fn7536(m, aHC)
	a = m.M
	if eb == 0 {
		goto e6
	}
	ab = m.Env.X_PyDict_NewPresized(m, int32(37))
	a = m.M
	if ab != 0 {
		goto kv
	}
	dg = eb
	dh = 1245
Q:
	pd = 0
	m4 = pd
	m5 = dg
	m6 = pd
	m7 = pd
	m8 = dh
	goto a1
e6:
	x = 1245
	t = b
	y = 1
	goto b
kv:
	Jb = m.G1
	aHD = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[110])))
	aHE = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[286])))
	aHF = m.Env.PyDict_SetItem(m, ab, aHD, aHE)
	a = m.M
	if aHF < 0 {
		goto i
	}
	Jc = m.G1
	aHG = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[112])))
	aHH = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[113])))
	aHI = m.Env.PyDict_SetItem(m, ab, aHG, aHH)
	a = m.M
	if aHI < 0 {
		goto i
	}
	Jd = m.G1
	aHJ = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[114])))
	aHK = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[115])))
	aHL = m.Env.PyDict_SetItem(m, ab, aHJ, aHK)
	a = m.M
	if aHL < 0 {
		goto i
	}
	Je = m.G1
	aHM = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[116])))
	aHN = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[117])))
	aHO = m.Env.PyDict_SetItem(m, ab, aHM, aHN)
	a = m.M
	if aHO < 0 {
		goto i
	}
	Jf = m.G1
	aHP = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[118])))
	aHQ = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[113])))
	aHR = m.Env.PyDict_SetItem(m, ab, aHP, aHQ)
	a = m.M
	if aHR < 0 {
		goto i
	}
	Jg = m.G1
	aHS = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[119])))
	aHT = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[113])))
	aHU = m.Env.PyDict_SetItem(m, ab, aHS, aHT)
	a = m.M
	if aHU < 0 {
		goto i
	}
	Jh = m.G1
	aHV = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[120])))
	aHW = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[121])))
	aHX = m.Env.PyDict_SetItem(m, ab, aHV, aHW)
	a = m.M
	if aHX < 0 {
		goto i
	}
	Ji = m.G1
	aHY = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[122])))
	aHZ = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[113])))
	aH0 = m.Env.PyDict_SetItem(m, ab, aHY, aHZ)
	a = m.M
	if aH0 < 0 {
		goto i
	}
	Jj = m.G1
	aH1 = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[123])))
	aH2 = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[124])))
	aH3 = m.Env.PyDict_SetItem(m, ab, aH1, aH2)
	a = m.M
	if aH3 < 0 {
		goto i
	}
	Jk = m.G1
	aH4 = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[125])))
	aH5 = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[126])))
	aH6 = m.Env.PyDict_SetItem(m, ab, aH4, aH5)
	a = m.M
	if aH6 < 0 {
		goto i
	}
	Jl = m.G1
	aH7 = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[127])))
	aH8 = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[128])))
	aH9 = m.Env.PyDict_SetItem(m, ab, aH7, aH8)
	a = m.M
	if aH9 < 0 {
		goto i
	}
	Jm = m.G1
	aIa = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[149])))
	aIb = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[150])))
	aIc = m.Env.PyDict_SetItem(m, ab, aIa, aIb)
	a = m.M
	if aIc < 0 {
		goto i
	}
	Jn = m.G1
	aId = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[52])))
	aIe = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[151])))
	aIf = m.Env.PyDict_SetItem(m, ab, aId, aIe)
	a = m.M
	if aIf < 0 {
		goto i
	}
	Jo = m.G1
	aIg = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[152])))
	aIh = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[153])))
	aIi = m.Env.PyDict_SetItem(m, ab, aIg, aIh)
	a = m.M
	if aIi < 0 {
		goto i
	}
	Jp = m.G1
	aIj = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[154])))
	aIk = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[126])))
	aIl = m.Env.PyDict_SetItem(m, ab, aIj, aIk)
	a = m.M
	if aIl < 0 {
		goto i
	}
	Jq = m.G1
	aIm = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[155])))
	aIn = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[287])))
	aIo = m.Env.PyDict_SetItem(m, ab, aIm, aIn)
	a = m.M
	if aIo < 0 {
		goto i
	}
	Jr = m.G1
	aIp = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[156])))
	aIq = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[157])))
	aIr = m.Env.PyDict_SetItem(m, ab, aIp, aIq)
	a = m.M
	if aIr < 0 {
		goto i
	}
	Js = m.G1
	aIs = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[158])))
	aIt = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[126])))
	aIu = m.Env.PyDict_SetItem(m, ab, aIs, aIt)
	a = m.M
	if aIu < 0 {
		goto i
	}
	Jt = m.G1
	aIv = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[159])))
	aIw = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[126])))
	aIx = m.Env.PyDict_SetItem(m, ab, aIv, aIw)
	a = m.M
	if aIx < 0 {
		goto i
	}
	Ju = m.G1
	aIy = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[160])))
	aIz = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[126])))
	aIA = m.Env.PyDict_SetItem(m, ab, aIy, aIz)
	a = m.M
	if aIA < 0 {
		goto i
	}
	Jv = m.G1
	aIB = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[142])))
	aIC = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[143])))
	aID = m.Env.PyDict_SetItem(m, ab, aIB, aIC)
	a = m.M
	if aID < 0 {
		goto i
	}
	Jw = m.G1
	aIE = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[139])))
	aIF = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[126])))
	aIG = m.Env.PyDict_SetItem(m, ab, aIE, aIF)
	a = m.M
	if aIG < 0 {
		goto i
	}
	Jx = m.G1
	aIH = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[161])))
	aII = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[126])))
	aIJ = m.Env.PyDict_SetItem(m, ab, aIH, aII)
	a = m.M
	if aIJ < 0 {
		goto i
	}
	Jy = m.G1
	aIK = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[129])))
	aIL = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[130])))
	aIM = m.Env.PyDict_SetItem(m, ab, aIK, aIL)
	a = m.M
	if aIM < 0 {
		goto i
	}
	Jz = m.G1
	aIN = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[131])))
	aIO = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[132])))
	aIP = m.Env.PyDict_SetItem(m, ab, aIN, aIO)
	a = m.M
	if aIP < 0 {
		goto i
	}
	JA = m.G1
	aIQ = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[133])))
	aIR = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[134])))
	aIS = m.Env.PyDict_SetItem(m, ab, aIQ, aIR)
	a = m.M
	if aIS < 0 {
		goto i
	}
	JB = m.G1
	aIT = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[135])))
	aIU = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[136])))
	aIV = m.Env.PyDict_SetItem(m, ab, aIT, aIU)
	a = m.M
	if aIV < 0 {
		goto i
	}
	JC = m.G1
	aIW = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[137])))
	aIX = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[138])))
	aIY = m.Env.PyDict_SetItem(m, ab, aIW, aIX)
	a = m.M
	if aIY < 0 {
		goto i
	}
	JD = m.G1
	aIZ = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[144])))
	aI0 = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[126])))
	aI1 = m.Env.PyDict_SetItem(m, ab, aIZ, aI0)
	a = m.M
	if aI1 < 0 {
		goto i
	}
	JE = m.G1
	aI2 = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[145])))
	aI3 = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[115])))
	aI4 = m.Env.PyDict_SetItem(m, ab, aI2, aI3)
	a = m.M
	if aI4 < 0 {
		goto i
	}
	JF = m.G1
	aI5 = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[146])))
	aI6 = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[115])))
	aI7 = m.Env.PyDict_SetItem(m, ab, aI5, aI6)
	a = m.M
	if aI7 < 0 {
		goto i
	}
	JG = m.G1
	aI8 = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[140])))
	aI9 = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[115])))
	aJa = m.Env.PyDict_SetItem(m, ab, aI8, aI9)
	a = m.M
	if aJa < 0 {
		goto i
	}
	JH = m.G1
	aJb = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[141])))
	aJc = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[115])))
	aJd = m.Env.PyDict_SetItem(m, ab, aJb, aJc)
	a = m.M
	if aJd < 0 {
		goto i
	}
	JI = m.G1
	aJe = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[147])))
	aJf = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[276])))
	aJg = m.Env.PyDict_SetItem(m, ab, aJe, aJf)
	a = m.M
	if aJg < 0 {
		goto i
	}
	JJ = m.G1
	aJh = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[162])))
	aJi = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[126])))
	aJj = m.Env.PyDict_SetItem(m, ab, aJh, aJi)
	a = m.M
	if aJj < 0 {
		goto i
	}
	JK = m.G1
	aJk = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[277])))
	aJl = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[278])))
	aJm = m.Env.PyDict_SetItem(m, ab, aJk, aJl)
	a = m.M
	if aJm < 0 {
		goto i
	}
	JL = m.G1
	aJn = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[190])))
	aJo = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[275])))
	aJp = m.Env.PyDict_SetItem(m, ab, aJn, aJo)
	a = m.M
	if aJp < 0 {
		goto i
	}
	j1 = m.G1
	oK = 0
	aJq = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[25])))
	aJr = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[106])))
	aJs = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[1])))
	aJt = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[288])))
	ae = Fn7544(m, j1+839728, oK, aJq, oK, aJr, aJs, aJt)
	a = m.M
	if ae == oK {
		goto i
	}
	aJu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	JM = 0
	aJv = m.G1
	aJw = *(*int32)(unsafe.Add(a, uint32(aJv)+uint32(_consts[280])))
	JN = m.Env.PyObject_CallObject(m, aJw, JM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = JN
	if JN != 0 {
		goto kw
	}
	ay = 1245
l:
	m2 = 0
	bl = ab
	bm = m2
	bn = m2
	bo = m2
	bp = eb
	bq = m2
	br = ae
	bs = ay
	bt = JM
	goto C
i:
	aT = ab
	aU = eb
	aV = 1245
	goto v
kw:
	aJx = m.G1
	aJy = *(*int32)(unsafe.Add(a, uint32(aJx)+uint32(_consts[100])))
	JO = Fn7536(m, aJy)
	a = m.M
	if JO == 0 {
		ay = 1249
		goto l
	}
	aJz = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJz)+8)) = JO
	aJA = m.G1
	aJB = *(*int32)(unsafe.Add(a, uint32(aJA)+uint32(_consts[100])))
	JP = Fn7536(m, aJB)
	a = m.M
	if JP == 0 {
		ay = 1250
		goto l
	}
	aJC = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJC)+12)) = JP
	aJD = m.G1
	aJE = *(*int32)(unsafe.Add(a, uint32(aJD)+uint32(_consts[100])))
	JQ = Fn7536(m, aJE)
	a = m.M
	if JQ == 0 {
		ay = 1251
		goto l
	}
	aJF = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJF)+16)) = JQ
	aJG = m.G1
	aJH = *(*int32)(unsafe.Add(a, uint32(aJG)+uint32(_consts[100])))
	JR = Fn7536(m, aJH)
	a = m.M
	if JR == 0 {
		ay = 1252
		goto l
	}
	aJI = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJI)+20)) = JR
	aJJ = m.G1
	aJK = *(*int32)(unsafe.Add(a, uint32(aJJ)+uint32(_consts[100])))
	JS = Fn7536(m, aJK)
	a = m.M
	if JS == 0 {
		ay = 1253
		goto l
	}
	aJL = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJL)+24)) = JS
	aJM = m.G1
	aJN = *(*int32)(unsafe.Add(a, uint32(aJM)+uint32(_consts[100])))
	JT = Fn7536(m, aJN)
	a = m.M
	if JT == 0 {
		ay = 1254
		goto l
	}
	aJO = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJO)+28)) = JT
	aJP = m.G1
	aJQ = *(*int32)(unsafe.Add(a, uint32(aJP)+uint32(_consts[100])))
	JU = Fn7536(m, aJQ)
	a = m.M
	if JU == 0 {
		ay = 1255
		goto l
	}
	aJR = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJR)+32)) = JU
	aJS = m.G1
	aJT = *(*int32)(unsafe.Add(a, uint32(aJS)+uint32(_consts[100])))
	JV = Fn7536(m, aJT)
	a = m.M
	if JV == 0 {
		ay = 1256
		goto l
	}
	aJU = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJU)+36)) = JV
	aJV = m.G1
	aJW = *(*int32)(unsafe.Add(a, uint32(aJV)+uint32(_consts[100])))
	JW = Fn7536(m, aJW)
	a = m.M
	if JW == 0 {
		ay = 1257
		goto l
	}
	aJX = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJX)+40)) = JW
	aJY = m.G1
	aJZ = *(*int32)(unsafe.Add(a, uint32(aJY)+uint32(_consts[100])))
	JX = Fn7536(m, aJZ)
	a = m.M
	if JX == 0 {
		ay = 1261
		goto l
	}
	aJ0 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJ0)+44)) = JX
	aJ1 = m.G1
	aJ2 = *(*int32)(unsafe.Add(a, uint32(aJ1)+uint32(_consts[100])))
	JY = Fn7536(m, aJ2)
	a = m.M
	if JY == 0 {
		ay = 1262
		goto l
	}
	aJ3 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJ3)+48)) = JY
	aJ4 = m.G1
	aJ5 = *(*int32)(unsafe.Add(a, uint32(aJ4)+uint32(_consts[100])))
	JZ = Fn7536(m, aJ5)
	a = m.M
	if JZ == 0 {
		ay = 1263
		goto l
	}
	aJ6 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJ6)+52)) = JZ
	aJ7 = m.G1
	aJ8 = *(*int32)(unsafe.Add(a, uint32(aJ7)+uint32(_consts[100])))
	J0 = Fn7536(m, aJ8)
	a = m.M
	if J0 == 0 {
		ay = 1264
		goto l
	}
	aJ9 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJ9)+56)) = J0
	aKa = m.G1
	aKb = *(*int32)(unsafe.Add(a, uint32(aKa)+uint32(_consts[100])))
	J1 = Fn7536(m, aKb)
	a = m.M
	if J1 == 0 {
		ay = 1265
		goto l
	}
	aKc = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKc)+60)) = J1
	aKd = m.G1
	aKe = *(*int32)(unsafe.Add(a, uint32(aKd)+uint32(_consts[100])))
	J2 = Fn7536(m, aKe)
	a = m.M
	if J2 == 0 {
		ay = 1266
		goto l
	}
	aKf = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKf)+64)) = J2
	aKg = m.G1
	aKh = *(*int32)(unsafe.Add(a, uint32(aKg)+uint32(_consts[100])))
	J3 = Fn7536(m, aKh)
	a = m.M
	if J3 == 0 {
		ay = 1267
		goto l
	}
	aKi = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKi)+68)) = J3
	aKj = m.G1
	aKk = *(*int32)(unsafe.Add(a, uint32(aKj)+uint32(_consts[100])))
	J4 = Fn7536(m, aKk)
	a = m.M
	if J4 == 0 {
		ay = 1268
		goto l
	}
	aKl = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKl)+72)) = J4
	aKm = m.G1
	aKn = *(*int32)(unsafe.Add(a, uint32(aKm)+uint32(_consts[100])))
	J5 = Fn7536(m, aKn)
	a = m.M
	if J5 == 0 {
		ay = 1269
		goto l
	}
	aKo = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKo)+76)) = J5
	aKp = m.G1
	aKq = *(*int32)(unsafe.Add(a, uint32(aKp)+uint32(_consts[100])))
	J6 = Fn7536(m, aKq)
	a = m.M
	if J6 == 0 {
		ay = 1270
		goto l
	}
	aKr = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKr)+80)) = J6
	aKs = m.G1
	aKt = *(*int32)(unsafe.Add(a, uint32(aKs)+uint32(_consts[100])))
	J7 = Fn7536(m, aKt)
	a = m.M
	if J7 == 0 {
		ay = 1271
		goto l
	}
	aKu = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKu)+84)) = J7
	aKv = m.G1
	aKw = *(*int32)(unsafe.Add(a, uint32(aKv)+uint32(_consts[100])))
	J8 = Fn7536(m, aKw)
	a = m.M
	if J8 == 0 {
		ay = 1272
		goto l
	}
	aKx = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKx)+88)) = J8
	aKy = m.G1
	aKz = *(*int32)(unsafe.Add(a, uint32(aKy)+uint32(_consts[100])))
	J9 = Fn7536(m, aKz)
	a = m.M
	if J9 == 0 {
		ay = 1273
		goto l
	}
	aKA = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKA)+92)) = J9
	aKB = m.G1
	aKC = *(*int32)(unsafe.Add(a, uint32(aKB)+uint32(_consts[100])))
	Ka = Fn7536(m, aKC)
	a = m.M
	if Ka == 0 {
		ay = 1274
		goto l
	}
	aKD = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKD)+96)) = Ka
	aKE = m.G1
	aKF = *(*int32)(unsafe.Add(a, uint32(aKE)+uint32(_consts[100])))
	Kb = Fn7536(m, aKF)
	a = m.M
	if Kb == 0 {
		ay = 1275
		goto l
	}
	aKG = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKG)+100)) = Kb
	aKH = m.G1
	aKI = *(*int32)(unsafe.Add(a, uint32(aKH)+uint32(_consts[100])))
	Kc = Fn7536(m, aKI)
	a = m.M
	if Kc == 0 {
		ay = 1276
		goto l
	}
	aKJ = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKJ)+104)) = Kc
	aKK = m.G1
	aKL = *(*int32)(unsafe.Add(a, uint32(aKK)+uint32(_consts[100])))
	Kd = Fn7536(m, aKL)
	a = m.M
	if Kd == 0 {
		ay = 1277
		goto l
	}
	aKM = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKM)+108)) = Kd
	aKN = m.G1
	aKO = *(*int32)(unsafe.Add(a, uint32(aKN)+uint32(_consts[100])))
	Ke = Fn7536(m, aKO)
	a = m.M
	if Ke == 0 {
		ay = 1278
		goto l
	}
	aKP = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKP)+112)) = Ke
	aKQ = m.G1
	aKR = *(*int32)(unsafe.Add(a, uint32(aKQ)+uint32(_consts[100])))
	Kf = Fn7536(m, aKR)
	a = m.M
	if Kf == 0 {
		ay = 1279
		goto l
	}
	aKS = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKS)+116)) = Kf
	aKT = m.G1
	aKU = *(*int32)(unsafe.Add(a, uint32(aKT)+uint32(_consts[100])))
	Kg = Fn7536(m, aKU)
	a = m.M
	if Kg == 0 {
		ay = 1280
		goto l
	}
	aKV = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKV)+120)) = Kg
	aKW = m.G1
	aKX = *(*int32)(unsafe.Add(a, uint32(aKW)+uint32(_consts[100])))
	Kh = Fn7536(m, aKX)
	a = m.M
	if Kh == 0 {
		ay = 1281
		goto l
	}
	aKY = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKY)+124)) = Kh
	aKZ = m.G1
	aK0 = *(*int32)(unsafe.Add(a, uint32(aKZ)+uint32(_consts[100])))
	Ki = Fn7536(m, aK0)
	a = m.M
	if Ki == 0 {
		ay = 1282
		goto l
	}
	aK1 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aK1)+128)) = Ki
	aK2 = m.G1
	aK3 = *(*int32)(unsafe.Add(a, uint32(aK2)+uint32(_consts[100])))
	Kj = Fn7536(m, aK3)
	a = m.M
	if Kj == 0 {
		ay = 1283
		goto l
	}
	aK4 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aK4)+132)) = Kj
	aK5 = m.G1
	aK6 = *(*int32)(unsafe.Add(a, uint32(aK5)+uint32(_consts[100])))
	Kk = Fn7536(m, aK6)
	a = m.M
	if Kk == 0 {
		ay = 1284
		goto l
	}
	aK7 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aK7)+136)) = Kk
	aK8 = m.G1
	aK9 = *(*int32)(unsafe.Add(a, uint32(aK8)+uint32(_consts[100])))
	Kl = Fn7536(m, aK9)
	a = m.M
	if Kl == 0 {
		ay = 1285
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = ab
	aLa = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aLa)+140)) = Kl
	aLb = m.G2
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = aLb + 4062
	j2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < j2 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = j2 + 1
	if j2 == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = j2
	if j2 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
a6:
	Km = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Km
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	hy = Fn7547(m, eb, b+52, -2147483647, Km)
	a = m.M
	Kn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < Kn {
		goto e7
	}
	Ko = Kn + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = Ko
	if Ko != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
e7:
	Kp = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < Kp {
		goto e8
	}
	Kq = Kp + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = Kq
	if Kq != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
e8:
	if hy == 0 {
		goto e6
	}
	Kr = 0
	Ks = m.G1
	aLc = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[1])))
	aLd = *(*int32)(unsafe.Add(a, uint32(Ks)+uint32(_consts[25])))
	aLe = m.Env.PyDict_SetItem(m, aLc, aLd, hy)
	a = m.M
	if !(Kr <= aLe) {
		fy = 0
		A = fy
		B = fy
		C = hy
		D = fy
		E = fy
		F = fy
		G = fy
		H = 1245
		I = fy
		J = Kr
		goto c
	}
	Kt = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < Kt {
		goto e9
	}
	Ku = Kt + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = Ku
	if Ku != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
e9:
	aLf = m.G1
	aLg = *(*int32)(unsafe.Add(a, uint32(aLf)+uint32(_consts[39])))
	fz = Fn7536(m, aLg)
	a = m.M
	if fz == 0 {
		goto fa
	}
	af = m.Env.X_PyDict_NewPresized(m, int32(36))
	a = m.M
	if af != 0 {
		goto kx
	}
	TQ = 0
ky:
	cH = b
	cI = am
	cJ = 0
	cK = TQ
	cL = fz
	cM = 1288
	goto R
fa:
	x = 1288
	t = b
	y = 1
	goto b
kx:
	Kv = m.G1
	aLh = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[112])))
	aLi = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[113])))
	aLj = m.Env.PyDict_SetItem(m, af, aLh, aLi)
	a = m.M
	if aLj < 0 {
		goto j
	}
	Kw = m.G1
	aLk = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[114])))
	aLl = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[115])))
	aLm = m.Env.PyDict_SetItem(m, af, aLk, aLl)
	a = m.M
	if aLm < 0 {
		goto j
	}
	Kx = m.G1
	aLn = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[116])))
	aLo = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[117])))
	aLp = m.Env.PyDict_SetItem(m, af, aLn, aLo)
	a = m.M
	if aLp < 0 {
		goto j
	}
	Ky = m.G1
	aLq = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[118])))
	aLr = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[113])))
	aLs = m.Env.PyDict_SetItem(m, af, aLq, aLr)
	a = m.M
	if aLs < 0 {
		goto j
	}
	Kz = m.G1
	aLt = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[119])))
	aLu = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[113])))
	aLv = m.Env.PyDict_SetItem(m, af, aLt, aLu)
	a = m.M
	if aLv < 0 {
		goto j
	}
	KA = m.G1
	aLw = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[120])))
	aLx = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[121])))
	aLy = m.Env.PyDict_SetItem(m, af, aLw, aLx)
	a = m.M
	if aLy < 0 {
		goto j
	}
	KB = m.G1
	aLz = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[122])))
	aLA = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[113])))
	aLB = m.Env.PyDict_SetItem(m, af, aLz, aLA)
	a = m.M
	if aLB < 0 {
		goto j
	}
	KC = m.G1
	aLC = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[123])))
	aLD = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[124])))
	aLE = m.Env.PyDict_SetItem(m, af, aLC, aLD)
	a = m.M
	if aLE < 0 {
		goto j
	}
	KD = m.G1
	aLF = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[125])))
	aLG = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[126])))
	aLH = m.Env.PyDict_SetItem(m, af, aLF, aLG)
	a = m.M
	if aLH < 0 {
		goto j
	}
	KE = m.G1
	aLI = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[127])))
	aLJ = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[128])))
	aLK = m.Env.PyDict_SetItem(m, af, aLI, aLJ)
	a = m.M
	if aLK < 0 {
		goto j
	}
	KF = m.G1
	aLL = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[149])))
	aLM = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[150])))
	aLN = m.Env.PyDict_SetItem(m, af, aLL, aLM)
	a = m.M
	if aLN < 0 {
		goto j
	}
	KG = m.G1
	aLO = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[52])))
	aLP = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[151])))
	aLQ = m.Env.PyDict_SetItem(m, af, aLO, aLP)
	a = m.M
	if aLQ < 0 {
		goto j
	}
	KH = m.G1
	aLR = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[152])))
	aLS = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[153])))
	aLT = m.Env.PyDict_SetItem(m, af, aLR, aLS)
	a = m.M
	if aLT < 0 {
		goto j
	}
	KI = m.G1
	aLU = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[154])))
	aLV = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[126])))
	aLW = m.Env.PyDict_SetItem(m, af, aLU, aLV)
	a = m.M
	if aLW < 0 {
		goto j
	}
	KJ = m.G1
	aLX = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[155])))
	aLY = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[126])))
	aLZ = m.Env.PyDict_SetItem(m, af, aLX, aLY)
	a = m.M
	if aLZ < 0 {
		goto j
	}
	KK = m.G1
	aL0 = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[156])))
	aL1 = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[157])))
	aL2 = m.Env.PyDict_SetItem(m, af, aL0, aL1)
	a = m.M
	if aL2 < 0 {
		goto j
	}
	KL = m.G1
	aL3 = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[158])))
	aL4 = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[126])))
	aL5 = m.Env.PyDict_SetItem(m, af, aL3, aL4)
	a = m.M
	if aL5 < 0 {
		goto j
	}
	KM = m.G1
	aL6 = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[159])))
	aL7 = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[126])))
	aL8 = m.Env.PyDict_SetItem(m, af, aL6, aL7)
	a = m.M
	if aL8 < 0 {
		goto j
	}
	KN = m.G1
	aL9 = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[160])))
	aMa = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[126])))
	aMb = m.Env.PyDict_SetItem(m, af, aL9, aMa)
	a = m.M
	if aMb < 0 {
		goto j
	}
	KO = m.G1
	aMc = *(*int32)(unsafe.Add(a, uint32(KO)+uint32(_consts[142])))
	aMd = *(*int32)(unsafe.Add(a, uint32(KO)+uint32(_consts[143])))
	aMe = m.Env.PyDict_SetItem(m, af, aMc, aMd)
	a = m.M
	if aMe < 0 {
		goto j
	}
	KP = m.G1
	aMf = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[139])))
	aMg = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[126])))
	aMh = m.Env.PyDict_SetItem(m, af, aMf, aMg)
	a = m.M
	if aMh < 0 {
		goto j
	}
	KQ = m.G1
	aMi = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[161])))
	aMj = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[126])))
	aMk = m.Env.PyDict_SetItem(m, af, aMi, aMj)
	a = m.M
	if aMk < 0 {
		goto j
	}
	KR = m.G1
	aMl = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[129])))
	aMm = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[130])))
	aMn = m.Env.PyDict_SetItem(m, af, aMl, aMm)
	a = m.M
	if aMn < 0 {
		goto j
	}
	KS = m.G1
	aMo = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[131])))
	aMp = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[132])))
	aMq = m.Env.PyDict_SetItem(m, af, aMo, aMp)
	a = m.M
	if aMq < 0 {
		goto j
	}
	KT = m.G1
	aMr = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[133])))
	aMs = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[134])))
	aMt = m.Env.PyDict_SetItem(m, af, aMr, aMs)
	a = m.M
	if aMt < 0 {
		goto j
	}
	KU = m.G1
	aMu = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[135])))
	aMv = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[136])))
	aMw = m.Env.PyDict_SetItem(m, af, aMu, aMv)
	a = m.M
	if aMw < 0 {
		goto j
	}
	KV = m.G1
	aMx = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[137])))
	aMy = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[138])))
	aMz = m.Env.PyDict_SetItem(m, af, aMx, aMy)
	a = m.M
	if aMz < 0 {
		goto j
	}
	KW = m.G1
	aMA = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[144])))
	aMB = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[126])))
	aMC = m.Env.PyDict_SetItem(m, af, aMA, aMB)
	a = m.M
	if aMC < 0 {
		goto j
	}
	KX = m.G1
	aMD = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[145])))
	aME = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[115])))
	aMF = m.Env.PyDict_SetItem(m, af, aMD, aME)
	a = m.M
	if aMF < 0 {
		goto j
	}
	KY = m.G1
	aMG = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[146])))
	aMH = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[115])))
	aMI = m.Env.PyDict_SetItem(m, af, aMG, aMH)
	a = m.M
	if aMI < 0 {
		goto j
	}
	KZ = m.G1
	aMJ = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[140])))
	aMK = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[115])))
	aML = m.Env.PyDict_SetItem(m, af, aMJ, aMK)
	a = m.M
	if aML < 0 {
		goto j
	}
	K0 = m.G1
	aMM = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[141])))
	aMN = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[115])))
	aMO = m.Env.PyDict_SetItem(m, af, aMM, aMN)
	a = m.M
	if aMO < 0 {
		goto j
	}
	K1 = m.G1
	aMP = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[147])))
	aMQ = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[276])))
	aMR = m.Env.PyDict_SetItem(m, af, aMP, aMQ)
	a = m.M
	if aMR < 0 {
		goto j
	}
	K2 = m.G1
	aMS = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[162])))
	aMT = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[126])))
	aMU = m.Env.PyDict_SetItem(m, af, aMS, aMT)
	a = m.M
	if aMU < 0 {
		goto j
	}
	K3 = m.G1
	aMV = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[277])))
	aMW = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[278])))
	aMX = m.Env.PyDict_SetItem(m, af, aMV, aMW)
	a = m.M
	if aMX < 0 {
		goto j
	}
	K4 = m.G1
	aMY = *(*int32)(unsafe.Add(a, uint32(K4)+uint32(_consts[190])))
	aMZ = *(*int32)(unsafe.Add(a, uint32(K4)+uint32(_consts[33])))
	aM0 = m.Env.PyDict_SetItem(m, af, aMY, aMZ)
	a = m.M
	if aM0 < 0 {
		goto j
	}
	j3 = m.G1
	oL = 0
	aM1 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[25])))
	aM2 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[106])))
	aM3 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[1])))
	aM4 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[289])))
	ag = Fn7544(m, j3+839744, oL, aM1, oL, aM2, aM3, aM4)
	a = m.M
	if ag == oL {
		goto j
	}
	aM5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	K5 = 0
	aM6 = m.G1
	aM7 = *(*int32)(unsafe.Add(a, uint32(aM6)+uint32(_consts[280])))
	K6 = m.Env.PyObject_CallObject(m, aM7, K5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = K6
	if K6 != 0 {
		goto kz
	}
	ax = 1288
m:
	pJ = ag
	pK = 0
	pL = K5
	pM = af
	pN = fz
	pO = ax
	goto aC
j:
	TQ = af
	goto ky
kz:
	aM8 = m.G1
	aM9 = *(*int32)(unsafe.Add(a, uint32(aM8)+uint32(_consts[100])))
	K7 = Fn7536(m, aM9)
	a = m.M
	if K7 == 0 {
		ax = 1291
		goto m
	}
	aNa = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNa)+8)) = K7
	aNb = m.G1
	aNc = *(*int32)(unsafe.Add(a, uint32(aNb)+uint32(_consts[100])))
	K8 = Fn7536(m, aNc)
	a = m.M
	if K8 == 0 {
		ax = 1292
		goto m
	}
	aNd = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNd)+12)) = K8
	aNe = m.G1
	aNf = *(*int32)(unsafe.Add(a, uint32(aNe)+uint32(_consts[100])))
	K9 = Fn7536(m, aNf)
	a = m.M
	if K9 == 0 {
		ax = 1293
		goto m
	}
	aNg = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNg)+16)) = K9
	aNh = m.G1
	aNi = *(*int32)(unsafe.Add(a, uint32(aNh)+uint32(_consts[100])))
	La = Fn7536(m, aNi)
	a = m.M
	if La == 0 {
		ax = 1294
		goto m
	}
	aNj = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNj)+20)) = La
	aNk = m.G1
	aNl = *(*int32)(unsafe.Add(a, uint32(aNk)+uint32(_consts[100])))
	Lb = Fn7536(m, aNl)
	a = m.M
	if Lb == 0 {
		ax = 1295
		goto m
	}
	aNm = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNm)+24)) = Lb
	aNn = m.G1
	aNo = *(*int32)(unsafe.Add(a, uint32(aNn)+uint32(_consts[100])))
	Lc = Fn7536(m, aNo)
	a = m.M
	if Lc == 0 {
		ax = 1296
		goto m
	}
	aNp = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNp)+28)) = Lc
	aNq = m.G1
	aNr = *(*int32)(unsafe.Add(a, uint32(aNq)+uint32(_consts[100])))
	Ld = Fn7536(m, aNr)
	a = m.M
	if Ld == 0 {
		ax = 1297
		goto m
	}
	aNs = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNs)+32)) = Ld
	aNt = m.G1
	aNu = *(*int32)(unsafe.Add(a, uint32(aNt)+uint32(_consts[100])))
	Le = Fn7536(m, aNu)
	a = m.M
	if Le == 0 {
		ax = 1298
		goto m
	}
	aNv = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNv)+36)) = Le
	aNw = m.G1
	aNx = *(*int32)(unsafe.Add(a, uint32(aNw)+uint32(_consts[100])))
	Lf = Fn7536(m, aNx)
	a = m.M
	if Lf == 0 {
		ax = 1299
		goto m
	}
	aNy = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNy)+40)) = Lf
	aNz = m.G1
	aNA = *(*int32)(unsafe.Add(a, uint32(aNz)+uint32(_consts[100])))
	Lg = Fn7536(m, aNA)
	a = m.M
	if Lg == 0 {
		ax = 1300
		goto m
	}
	aNB = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNB)+44)) = Lg
	aNC = m.G1
	aND = *(*int32)(unsafe.Add(a, uint32(aNC)+uint32(_consts[100])))
	Lh = Fn7536(m, aND)
	a = m.M
	if Lh == 0 {
		ax = 1301
		goto m
	}
	aNE = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNE)+48)) = Lh
	aNF = m.G1
	aNG = *(*int32)(unsafe.Add(a, uint32(aNF)+uint32(_consts[100])))
	Li = Fn7536(m, aNG)
	a = m.M
	if Li == 0 {
		ax = 1302
		goto m
	}
	aNH = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNH)+52)) = Li
	aNI = m.G1
	aNJ = *(*int32)(unsafe.Add(a, uint32(aNI)+uint32(_consts[100])))
	Lj = Fn7536(m, aNJ)
	a = m.M
	if Lj == 0 {
		ax = 1303
		goto m
	}
	aNK = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNK)+56)) = Lj
	aNL = m.G1
	aNM = *(*int32)(unsafe.Add(a, uint32(aNL)+uint32(_consts[100])))
	Lk = Fn7536(m, aNM)
	a = m.M
	if Lk == 0 {
		ax = 1304
		goto m
	}
	aNN = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNN)+60)) = Lk
	aNO = m.G1
	aNP = *(*int32)(unsafe.Add(a, uint32(aNO)+uint32(_consts[100])))
	Ll = Fn7536(m, aNP)
	a = m.M
	if Ll == 0 {
		ax = 1305
		goto m
	}
	aNQ = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNQ)+64)) = Ll
	aNR = m.G1
	aNS = *(*int32)(unsafe.Add(a, uint32(aNR)+uint32(_consts[100])))
	Lm = Fn7536(m, aNS)
	a = m.M
	if Lm == 0 {
		ax = 1306
		goto m
	}
	aNT = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNT)+68)) = Lm
	aNU = m.G1
	aNV = *(*int32)(unsafe.Add(a, uint32(aNU)+uint32(_consts[100])))
	Ln = Fn7536(m, aNV)
	a = m.M
	if Ln == 0 {
		ax = 1307
		goto m
	}
	aNW = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNW)+72)) = Ln
	aNX = m.G1
	aNY = *(*int32)(unsafe.Add(a, uint32(aNX)+uint32(_consts[100])))
	Lo = Fn7536(m, aNY)
	a = m.M
	if Lo == 0 {
		ax = 1308
		goto m
	}
	aNZ = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNZ)+76)) = Lo
	aN0 = m.G1
	aN1 = *(*int32)(unsafe.Add(a, uint32(aN0)+uint32(_consts[100])))
	Lp = Fn7536(m, aN1)
	a = m.M
	if Lp == 0 {
		ax = 1309
		goto m
	}
	aN2 = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aN2)+80)) = Lp
	aN3 = m.G1
	aN4 = *(*int32)(unsafe.Add(a, uint32(aN3)+uint32(_consts[100])))
	Lq = Fn7536(m, aN4)
	a = m.M
	if Lq == 0 {
		ax = 1310
		goto m
	}
	aN5 = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aN5)+84)) = Lq
	aN6 = m.G1
	aN7 = *(*int32)(unsafe.Add(a, uint32(aN6)+uint32(_consts[100])))
	Lr = Fn7536(m, aN7)
	a = m.M
	if Lr == 0 {
		ax = 1311
		goto m
	}
	aN8 = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aN8)+88)) = Lr
	aN9 = m.G1
	aOa = *(*int32)(unsafe.Add(a, uint32(aN9)+uint32(_consts[100])))
	Ls = Fn7536(m, aOa)
	a = m.M
	if Ls == 0 {
		ax = 1312
		goto m
	}
	aOb = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOb)+92)) = Ls
	aOc = m.G1
	aOd = *(*int32)(unsafe.Add(a, uint32(aOc)+uint32(_consts[100])))
	Lt = Fn7536(m, aOd)
	a = m.M
	if Lt == 0 {
		ax = 1313
		goto m
	}
	aOe = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOe)+96)) = Lt
	aOf = m.G1
	aOg = *(*int32)(unsafe.Add(a, uint32(aOf)+uint32(_consts[100])))
	Lu = Fn7536(m, aOg)
	a = m.M
	if Lu == 0 {
		ax = 1314
		goto m
	}
	aOh = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOh)+100)) = Lu
	aOi = m.G1
	aOj = *(*int32)(unsafe.Add(a, uint32(aOi)+uint32(_consts[100])))
	Lv = Fn7536(m, aOj)
	a = m.M
	if Lv == 0 {
		ax = 1315
		goto m
	}
	aOk = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOk)+104)) = Lv
	aOl = m.G1
	aOm = *(*int32)(unsafe.Add(a, uint32(aOl)+uint32(_consts[100])))
	Lw = Fn7536(m, aOm)
	a = m.M
	if Lw == 0 {
		ax = 1316
		goto m
	}
	aOn = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOn)+108)) = Lw
	aOo = m.G1
	aOp = *(*int32)(unsafe.Add(a, uint32(aOo)+uint32(_consts[100])))
	Lx = Fn7536(m, aOp)
	a = m.M
	if Lx == 0 {
		ax = 1317
		goto m
	}
	aOq = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOq)+112)) = Lx
	aOr = m.G1
	aOs = *(*int32)(unsafe.Add(a, uint32(aOr)+uint32(_consts[100])))
	Ly = Fn7536(m, aOs)
	a = m.M
	if Ly == 0 {
		ax = 1318
		goto m
	}
	aOt = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOt)+116)) = Ly
	aOu = m.G1
	aOv = *(*int32)(unsafe.Add(a, uint32(aOu)+uint32(_consts[100])))
	Lz = Fn7536(m, aOv)
	a = m.M
	if Lz == 0 {
		ax = 1319
		goto m
	}
	aOw = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOw)+120)) = Lz
	aOx = m.G1
	aOy = *(*int32)(unsafe.Add(a, uint32(aOx)+uint32(_consts[100])))
	LA = Fn7536(m, aOy)
	a = m.M
	if LA == 0 {
		ax = 1320
		goto m
	}
	aOz = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOz)+124)) = LA
	aOA = m.G1
	aOB = *(*int32)(unsafe.Add(a, uint32(aOA)+uint32(_consts[100])))
	LB = Fn7536(m, aOB)
	a = m.M
	if LB == 0 {
		ax = 1321
		goto m
	}
	aOC = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOC)+128)) = LB
	aOD = m.G1
	aOE = *(*int32)(unsafe.Add(a, uint32(aOD)+uint32(_consts[100])))
	LC = Fn7536(m, aOE)
	a = m.M
	if LC == 0 {
		ax = 1322
		goto m
	}
	aOF = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOF)+132)) = LC
	aOG = m.G1
	aOH = *(*int32)(unsafe.Add(a, uint32(aOG)+uint32(_consts[100])))
	LD = Fn7536(m, aOH)
	a = m.M
	if LD == 0 {
		ax = 1323
		goto m
	}
	aOI = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOI)+136)) = LD
	aOJ = m.G1
	aOK = *(*int32)(unsafe.Add(a, uint32(aOJ)+uint32(_consts[100])))
	LE = Fn7536(m, aOK)
	a = m.M
	if LE == 0 {
		ax = 1324
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = af
	aOL = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOL)+140)) = LE
	aOM = m.G2
	*(*int32)(unsafe.Add(a, uint32(ag)+72)) = aOM + 4063
	j4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < j4 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = j4 + 1
	if j4 == 1073741823 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = j4
	if j4 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a7:
	LF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = LF
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	hz = Fn7547(m, fz, b+52, -2147483647, LF)
	a = m.M
	LG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < LG {
		goto fb
	}
	LH = LG + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = LH
	if LH != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
fb:
	LI = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < LI {
		goto fc
	}
	LJ = LI + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = LJ
	if LJ != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
fc:
	if hz == 0 {
		goto fa
	}
	LK = 0
	LL = m.G1
	aON = *(*int32)(unsafe.Add(a, uint32(LL)+uint32(_consts[1])))
	aOO = *(*int32)(unsafe.Add(a, uint32(LL)+uint32(_consts[25])))
	aOP = m.Env.PyDict_SetItem(m, aON, aOO, hz)
	a = m.M
	if !(LK <= aOP) {
		fA = 0
		A = fA
		B = fA
		C = hz
		D = fA
		E = LK
		F = fA
		G = fA
		H = 1288
		I = fA
		J = fA
		goto c
	}
	LM = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < LM {
		goto fd
	}
	LN = LM + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = LN
	if LN != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
fd:
	v = m.Env.X_PyDict_NewPresized(m, int32(38))
	a = m.M
	if v == 0 {
		x = 1327
		t = b
		y = 1
		goto b
	}
	LO = m.G1
	aOQ = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[174])))
	aOR = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[33])))
	aOS = m.Env.PyDict_SetItem(m, v, aOQ, aOR)
	a = m.M
	if aOS < 0 {
		goto f
	}
	LP = m.G1
	aOT = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[110])))
	aOU = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[111])))
	aOV = m.Env.PyDict_SetItem(m, v, aOT, aOU)
	a = m.M
	if aOV < 0 {
		goto f
	}
	LQ = m.G1
	aOW = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[112])))
	aOX = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[113])))
	aOY = m.Env.PyDict_SetItem(m, v, aOW, aOX)
	a = m.M
	if aOY < 0 {
		goto f
	}
	LR = m.G1
	aOZ = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[114])))
	aO0 = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[115])))
	aO1 = m.Env.PyDict_SetItem(m, v, aOZ, aO0)
	a = m.M
	if aO1 < 0 {
		goto f
	}
	LS = m.G1
	aO2 = *(*int32)(unsafe.Add(a, uint32(LS)+uint32(_consts[116])))
	aO3 = *(*int32)(unsafe.Add(a, uint32(LS)+uint32(_consts[117])))
	aO4 = m.Env.PyDict_SetItem(m, v, aO2, aO3)
	a = m.M
	if aO4 < 0 {
		goto f
	}
	LT = m.G1
	aO5 = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[118])))
	aO6 = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[113])))
	aO7 = m.Env.PyDict_SetItem(m, v, aO5, aO6)
	a = m.M
	if aO7 < 0 {
		goto f
	}
	LU = m.G1
	aO8 = *(*int32)(unsafe.Add(a, uint32(LU)+uint32(_consts[119])))
	aO9 = *(*int32)(unsafe.Add(a, uint32(LU)+uint32(_consts[113])))
	aPa = m.Env.PyDict_SetItem(m, v, aO8, aO9)
	a = m.M
	if aPa < 0 {
		goto f
	}
	LV = m.G1
	aPb = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[120])))
	aPc = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[121])))
	aPd = m.Env.PyDict_SetItem(m, v, aPb, aPc)
	a = m.M
	if aPd < 0 {
		goto f
	}
	LW = m.G1
	aPe = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[122])))
	aPf = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[113])))
	aPg = m.Env.PyDict_SetItem(m, v, aPe, aPf)
	a = m.M
	if aPg < 0 {
		goto f
	}
	LX = m.G1
	aPh = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[123])))
	aPi = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[124])))
	aPj = m.Env.PyDict_SetItem(m, v, aPh, aPi)
	a = m.M
	if aPj < 0 {
		goto f
	}
	LY = m.G1
	aPk = *(*int32)(unsafe.Add(a, uint32(LY)+uint32(_consts[125])))
	aPl = *(*int32)(unsafe.Add(a, uint32(LY)+uint32(_consts[126])))
	aPm = m.Env.PyDict_SetItem(m, v, aPk, aPl)
	a = m.M
	if aPm < 0 {
		goto f
	}
	LZ = m.G1
	aPn = *(*int32)(unsafe.Add(a, uint32(LZ)+uint32(_consts[127])))
	aPo = *(*int32)(unsafe.Add(a, uint32(LZ)+uint32(_consts[128])))
	aPp = m.Env.PyDict_SetItem(m, v, aPn, aPo)
	a = m.M
	if aPp < 0 {
		goto f
	}
	L0 = m.G1
	aPq = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[149])))
	aPr = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[150])))
	aPs = m.Env.PyDict_SetItem(m, v, aPq, aPr)
	a = m.M
	if aPs < 0 {
		goto f
	}
	L3 = m.G1
	aPt = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[52])))
	aPu = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[151])))
	aPv = m.Env.PyDict_SetItem(m, v, aPt, aPu)
	a = m.M
	if aPv < 0 {
		goto f
	}
	L5 = m.G1
	aPw = *(*int32)(unsafe.Add(a, uint32(L5)+uint32(_consts[152])))
	aPx = *(*int32)(unsafe.Add(a, uint32(L5)+uint32(_consts[153])))
	aPy = m.Env.PyDict_SetItem(m, v, aPw, aPx)
	a = m.M
	if aPy < 0 {
		goto f
	}
	L7 = m.G1
	aPz = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[154])))
	aPA = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[126])))
	aPB = m.Env.PyDict_SetItem(m, v, aPz, aPA)
	a = m.M
	if aPB < 0 {
		goto f
	}
	Ma = m.G1
	aPC = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[155])))
	aPD = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[126])))
	aPE = m.Env.PyDict_SetItem(m, v, aPC, aPD)
	a = m.M
	if aPE < 0 {
		goto f
	}
	Mb = m.G1
	aPF = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[156])))
	aPG = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[157])))
	aPH = m.Env.PyDict_SetItem(m, v, aPF, aPG)
	a = m.M
	if aPH < 0 {
		goto f
	}
	Mc = m.G1
	aPI = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[158])))
	aPJ = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[126])))
	aPK = m.Env.PyDict_SetItem(m, v, aPI, aPJ)
	a = m.M
	if aPK < 0 {
		goto f
	}
	Md = m.G1
	aPL = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[159])))
	aPM = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[126])))
	aPN = m.Env.PyDict_SetItem(m, v, aPL, aPM)
	a = m.M
	if aPN < 0 {
		goto f
	}
	Me = m.G1
	aPO = *(*int32)(unsafe.Add(a, uint32(Me)+uint32(_consts[160])))
	aPP = *(*int32)(unsafe.Add(a, uint32(Me)+uint32(_consts[126])))
	aPQ = m.Env.PyDict_SetItem(m, v, aPO, aPP)
	a = m.M
	if aPQ < 0 {
		goto f
	}
	Mf = m.G1
	aPR = *(*int32)(unsafe.Add(a, uint32(Mf)+uint32(_consts[142])))
	aPS = *(*int32)(unsafe.Add(a, uint32(Mf)+uint32(_consts[143])))
	aPT = m.Env.PyDict_SetItem(m, v, aPR, aPS)
	a = m.M
	if aPT < 0 {
		goto f
	}
	Mg = m.G1
	aPU = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[139])))
	aPV = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[126])))
	aPW = m.Env.PyDict_SetItem(m, v, aPU, aPV)
	a = m.M
	if aPW < 0 {
		goto f
	}
	Mh = m.G1
	aPX = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[161])))
	aPY = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[126])))
	aPZ = m.Env.PyDict_SetItem(m, v, aPX, aPY)
	a = m.M
	if aPZ < 0 {
		goto f
	}
	Mi = m.G1
	aP0 = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[129])))
	aP1 = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[130])))
	aP2 = m.Env.PyDict_SetItem(m, v, aP0, aP1)
	a = m.M
	if aP2 < 0 {
		goto f
	}
	Mj = m.G1
	aP3 = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[131])))
	aP4 = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[132])))
	aP5 = m.Env.PyDict_SetItem(m, v, aP3, aP4)
	a = m.M
	if aP5 < 0 {
		goto f
	}
	Mk = m.G1
	aP6 = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[133])))
	aP7 = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[134])))
	aP8 = m.Env.PyDict_SetItem(m, v, aP6, aP7)
	a = m.M
	if aP8 < 0 {
		goto f
	}
	Ml = m.G1
	aP9 = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[135])))
	aQa = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[136])))
	aQb = m.Env.PyDict_SetItem(m, v, aP9, aQa)
	a = m.M
	if aQb < 0 {
		goto f
	}
	Mm = m.G1
	aQc = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[137])))
	aQd = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[138])))
	aQe = m.Env.PyDict_SetItem(m, v, aQc, aQd)
	a = m.M
	if aQe < 0 {
		goto f
	}
	Mn = m.G1
	aQf = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[144])))
	aQg = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[126])))
	aQh = m.Env.PyDict_SetItem(m, v, aQf, aQg)
	a = m.M
	if aQh < 0 {
		goto f
	}
	Mo = m.G1
	aQi = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[145])))
	aQj = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[115])))
	aQk = m.Env.PyDict_SetItem(m, v, aQi, aQj)
	a = m.M
	if aQk < 0 {
		goto f
	}
	Mp = m.G1
	aQl = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[146])))
	aQm = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[115])))
	aQn = m.Env.PyDict_SetItem(m, v, aQl, aQm)
	a = m.M
	if aQn < 0 {
		goto f
	}
	Mq = m.G1
	aQo = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[140])))
	aQp = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[115])))
	aQq = m.Env.PyDict_SetItem(m, v, aQo, aQp)
	a = m.M
	if aQq < 0 {
		goto f
	}
	Mr = m.G1
	aQr = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[141])))
	aQs = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[115])))
	aQt = m.Env.PyDict_SetItem(m, v, aQr, aQs)
	a = m.M
	if aQt < 0 {
		goto f
	}
	Ms = m.G1
	aQu = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[147])))
	aQv = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[276])))
	aQw = m.Env.PyDict_SetItem(m, v, aQu, aQv)
	a = m.M
	if aQw < 0 {
		goto f
	}
	Mt = m.G1
	aQx = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[162])))
	aQy = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[126])))
	aQz = m.Env.PyDict_SetItem(m, v, aQx, aQy)
	a = m.M
	if aQz < 0 {
		goto f
	}
	Mu = m.G1
	aQA = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[277])))
	aQB = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[278])))
	aQC = m.Env.PyDict_SetItem(m, v, aQA, aQB)
	a = m.M
	if aQC < 0 {
		goto f
	}
	Mv = m.G1
	aQD = *(*int32)(unsafe.Add(a, uint32(Mv)+uint32(_consts[190])))
	aQE = *(*int32)(unsafe.Add(a, uint32(Mv)+uint32(_consts[33])))
	aQF = m.Env.PyDict_SetItem(m, v, aQD, aQE)
	a = m.M
	if aQF < 0 {
		goto f
	}
	j5 = m.G1
	oM = 0
	aQG = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[25])))
	aQH = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[106])))
	aQI = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[1])))
	aQJ = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[290])))
	h = Fn7544(m, j5+839760, oM, aQG, oM, aQH, aQI, aQJ)
	a = m.M
	if h == oM {
		goto f
	}
	aQK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h)
	a = m.M
	av = 0
	aQL = m.G1
	aQM = *(*int32)(unsafe.Add(a, uint32(aQL)+uint32(_consts[291])))
	Mw = m.Env.PyObject_CallObject(m, aQM, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = Mw
	if Mw != 0 {
		goto kA
	}
	mD = 0
	TJ = mD
	TK = mD
	TL = av
	TM = h
	TN = mD
	TO = mD
kB:
	TP = 0
	A = TP
	B = TJ
	C = v
	D = TK
	E = TL
	F = TP
	G = TM
	H = 1327
	I = TN
	J = TO
	goto c
f:
	iu = 0
	TJ = iu
	TK = iu
	TL = iu
	TM = iu
	TN = iu
	TO = iu
	goto kB
kA:
	aQN = m.G1
	aQO = *(*int32)(unsafe.Add(a, uint32(aQN)+uint32(_consts[46])))
	Mx = Fn7536(m, aQO)
	a = m.M
	if Mx == 0 {
		hA = 0
		A = hA
		B = hA
		C = v
		D = hA
		E = av
		F = hA
		G = h
		H = 1328
		I = hA
		J = hA
		goto c
	}
	aQP = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aQP)+8)) = Mx
	aQQ = m.G1
	aQR = *(*int32)(unsafe.Add(a, uint32(aQQ)+uint32(_consts[100])))
	My = Fn7536(m, aQR)
	a = m.M
	if My == 0 {
		hB = 0
		A = hB
		B = hB
		C = v
		D = hB
		E = av
		F = hB
		G = h
		H = 1330
		I = hB
		J = hB
		goto c
	}
	aQS = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aQS)+12)) = My
	aQT = m.G1
	aQU = *(*int32)(unsafe.Add(a, uint32(aQT)+uint32(_consts[100])))
	Mz = Fn7536(m, aQU)
	a = m.M
	if Mz == 0 {
		hC = 0
		A = hC
		B = hC
		C = v
		D = hC
		E = av
		F = hC
		G = h
		H = 1331
		I = hC
		J = hC
		goto c
	}
	aQV = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aQV)+16)) = Mz
	aQW = m.G1
	aQX = *(*int32)(unsafe.Add(a, uint32(aQW)+uint32(_consts[100])))
	MA = Fn7536(m, aQX)
	a = m.M
	if MA == 0 {
		hD = 0
		A = hD
		B = hD
		C = v
		D = hD
		E = av
		F = hD
		G = h
		H = 1332
		I = hD
		J = hD
		goto c
	}
	aQY = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aQY)+20)) = MA
	aQZ = m.G1
	aQ0 = *(*int32)(unsafe.Add(a, uint32(aQZ)+uint32(_consts[100])))
	MB = Fn7536(m, aQ0)
	a = m.M
	if MB == 0 {
		hE = 0
		A = hE
		B = hE
		C = v
		D = hE
		E = av
		F = hE
		G = h
		H = 1333
		I = hE
		J = hE
		goto c
	}
	aQ1 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aQ1)+24)) = MB
	aQ2 = m.G1
	aQ3 = *(*int32)(unsafe.Add(a, uint32(aQ2)+uint32(_consts[100])))
	MC = Fn7536(m, aQ3)
	a = m.M
	if MC == 0 {
		hF = 0
		A = hF
		B = hF
		C = v
		D = hF
		E = av
		F = hF
		G = h
		H = 1334
		I = hF
		J = hF
		goto c
	}
	aQ4 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aQ4)+28)) = MC
	aQ5 = m.G1
	aQ6 = *(*int32)(unsafe.Add(a, uint32(aQ5)+uint32(_consts[100])))
	MD = Fn7536(m, aQ6)
	a = m.M
	if MD == 0 {
		hG = 0
		A = hG
		B = hG
		C = v
		D = hG
		E = av
		F = hG
		G = h
		H = 1335
		I = hG
		J = hG
		goto c
	}
	aQ7 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aQ7)+32)) = MD
	aQ8 = m.G1
	aQ9 = *(*int32)(unsafe.Add(a, uint32(aQ8)+uint32(_consts[100])))
	ME = Fn7536(m, aQ9)
	a = m.M
	if ME == 0 {
		hH = 0
		A = hH
		B = hH
		C = v
		D = hH
		E = av
		F = hH
		G = h
		H = 1336
		I = hH
		J = hH
		goto c
	}
	aRa = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRa)+36)) = ME
	aRb = m.G1
	aRc = *(*int32)(unsafe.Add(a, uint32(aRb)+uint32(_consts[100])))
	MF = Fn7536(m, aRc)
	a = m.M
	if MF == 0 {
		hI = 0
		A = hI
		B = hI
		C = v
		D = hI
		E = av
		F = hI
		G = h
		H = 1337
		I = hI
		J = hI
		goto c
	}
	aRd = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRd)+40)) = MF
	aRe = m.G1
	aRf = *(*int32)(unsafe.Add(a, uint32(aRe)+uint32(_consts[100])))
	MG = Fn7536(m, aRf)
	a = m.M
	if MG == 0 {
		hJ = 0
		A = hJ
		B = hJ
		C = v
		D = hJ
		E = av
		F = hJ
		G = h
		H = 1338
		I = hJ
		J = hJ
		goto c
	}
	aRg = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRg)+44)) = MG
	aRh = m.G1
	aRi = *(*int32)(unsafe.Add(a, uint32(aRh)+uint32(_consts[100])))
	MH = Fn7536(m, aRi)
	a = m.M
	if MH == 0 {
		hK = 0
		A = hK
		B = hK
		C = v
		D = hK
		E = av
		F = hK
		G = h
		H = 1339
		I = hK
		J = hK
		goto c
	}
	aRj = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRj)+48)) = MH
	aRk = m.G1
	aRl = *(*int32)(unsafe.Add(a, uint32(aRk)+uint32(_consts[100])))
	MI = Fn7536(m, aRl)
	a = m.M
	if MI == 0 {
		hL = 0
		A = hL
		B = hL
		C = v
		D = hL
		E = av
		F = hL
		G = h
		H = 1340
		I = hL
		J = hL
		goto c
	}
	aRm = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRm)+52)) = MI
	aRn = m.G1
	aRo = *(*int32)(unsafe.Add(a, uint32(aRn)+uint32(_consts[100])))
	MJ = Fn7536(m, aRo)
	a = m.M
	if MJ == 0 {
		hM = 0
		A = hM
		B = hM
		C = v
		D = hM
		E = av
		F = hM
		G = h
		H = 1341
		I = hM
		J = hM
		goto c
	}
	aRp = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRp)+56)) = MJ
	aRq = m.G1
	aRr = *(*int32)(unsafe.Add(a, uint32(aRq)+uint32(_consts[100])))
	MK = Fn7536(m, aRr)
	a = m.M
	if MK == 0 {
		hN = 0
		A = hN
		B = hN
		C = v
		D = hN
		E = av
		F = hN
		G = h
		H = 1342
		I = hN
		J = hN
		goto c
	}
	aRs = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRs)+60)) = MK
	aRt = m.G1
	aRu = *(*int32)(unsafe.Add(a, uint32(aRt)+uint32(_consts[100])))
	ML = Fn7536(m, aRu)
	a = m.M
	if ML == 0 {
		hO = 0
		A = hO
		B = hO
		C = v
		D = hO
		E = av
		F = hO
		G = h
		H = 1343
		I = hO
		J = hO
		goto c
	}
	aRv = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRv)+64)) = ML
	aRw = m.G1
	aRx = *(*int32)(unsafe.Add(a, uint32(aRw)+uint32(_consts[100])))
	MM = Fn7536(m, aRx)
	a = m.M
	if MM == 0 {
		hP = 0
		A = hP
		B = hP
		C = v
		D = hP
		E = av
		F = hP
		G = h
		H = 1344
		I = hP
		J = hP
		goto c
	}
	aRy = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRy)+68)) = MM
	aRz = m.G1
	aRA = *(*int32)(unsafe.Add(a, uint32(aRz)+uint32(_consts[100])))
	MN = Fn7536(m, aRA)
	a = m.M
	if MN == 0 {
		hQ = 0
		A = hQ
		B = hQ
		C = v
		D = hQ
		E = av
		F = hQ
		G = h
		H = 1345
		I = hQ
		J = hQ
		goto c
	}
	aRB = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRB)+72)) = MN
	aRC = m.G1
	aRD = *(*int32)(unsafe.Add(a, uint32(aRC)+uint32(_consts[100])))
	MO = Fn7536(m, aRD)
	a = m.M
	if MO == 0 {
		hR = 0
		A = hR
		B = hR
		C = v
		D = hR
		E = av
		F = hR
		G = h
		H = 1346
		I = hR
		J = hR
		goto c
	}
	aRE = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRE)+76)) = MO
	aRF = m.G1
	aRG = *(*int32)(unsafe.Add(a, uint32(aRF)+uint32(_consts[100])))
	MP = Fn7536(m, aRG)
	a = m.M
	if MP == 0 {
		hS = 0
		A = hS
		B = hS
		C = v
		D = hS
		E = av
		F = hS
		G = h
		H = 1347
		I = hS
		J = hS
		goto c
	}
	aRH = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRH)+80)) = MP
	aRI = m.G1
	aRJ = *(*int32)(unsafe.Add(a, uint32(aRI)+uint32(_consts[100])))
	MQ = Fn7536(m, aRJ)
	a = m.M
	if MQ == 0 {
		hT = 0
		A = hT
		B = hT
		C = v
		D = hT
		E = av
		F = hT
		G = h
		H = 1348
		I = hT
		J = hT
		goto c
	}
	aRK = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRK)+84)) = MQ
	aRL = m.G1
	aRM = *(*int32)(unsafe.Add(a, uint32(aRL)+uint32(_consts[100])))
	MR = Fn7536(m, aRM)
	a = m.M
	if MR == 0 {
		hU = 0
		A = hU
		B = hU
		C = v
		D = hU
		E = av
		F = hU
		G = h
		H = 1349
		I = hU
		J = hU
		goto c
	}
	aRN = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRN)+88)) = MR
	aRO = m.G1
	aRP = *(*int32)(unsafe.Add(a, uint32(aRO)+uint32(_consts[100])))
	MS = Fn7536(m, aRP)
	a = m.M
	if MS == 0 {
		hV = 0
		A = hV
		B = hV
		C = v
		D = hV
		E = av
		F = hV
		G = h
		H = 1350
		I = hV
		J = hV
		goto c
	}
	aRQ = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRQ)+92)) = MS
	aRR = m.G1
	aRS = *(*int32)(unsafe.Add(a, uint32(aRR)+uint32(_consts[100])))
	MT = Fn7536(m, aRS)
	a = m.M
	if MT == 0 {
		hW = 0
		A = hW
		B = hW
		C = v
		D = hW
		E = av
		F = hW
		G = h
		H = 1351
		I = hW
		J = hW
		goto c
	}
	aRT = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRT)+96)) = MT
	aRU = m.G1
	aRV = *(*int32)(unsafe.Add(a, uint32(aRU)+uint32(_consts[100])))
	MU = Fn7536(m, aRV)
	a = m.M
	if MU == 0 {
		hX = 0
		A = hX
		B = hX
		C = v
		D = hX
		E = av
		F = hX
		G = h
		H = 1352
		I = hX
		J = hX
		goto c
	}
	aRW = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRW)+100)) = MU
	aRX = m.G1
	aRY = *(*int32)(unsafe.Add(a, uint32(aRX)+uint32(_consts[100])))
	MV = Fn7536(m, aRY)
	a = m.M
	if MV == 0 {
		hY = 0
		A = hY
		B = hY
		C = v
		D = hY
		E = av
		F = hY
		G = h
		H = 1353
		I = hY
		J = hY
		goto c
	}
	aRZ = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRZ)+104)) = MV
	aR0 = m.G1
	aR1 = *(*int32)(unsafe.Add(a, uint32(aR0)+uint32(_consts[100])))
	MW = Fn7536(m, aR1)
	a = m.M
	if MW == 0 {
		hZ = 0
		A = hZ
		B = hZ
		C = v
		D = hZ
		E = av
		F = hZ
		G = h
		H = 1354
		I = hZ
		J = hZ
		goto c
	}
	aR2 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aR2)+108)) = MW
	aR3 = m.G1
	aR4 = *(*int32)(unsafe.Add(a, uint32(aR3)+uint32(_consts[100])))
	MX = Fn7536(m, aR4)
	a = m.M
	if MX == 0 {
		h0 = 0
		A = h0
		B = h0
		C = v
		D = h0
		E = av
		F = h0
		G = h
		H = 1355
		I = h0
		J = h0
		goto c
	}
	aR5 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aR5)+112)) = MX
	aR6 = m.G1
	aR7 = *(*int32)(unsafe.Add(a, uint32(aR6)+uint32(_consts[100])))
	MY = Fn7536(m, aR7)
	a = m.M
	if MY == 0 {
		h1 = 0
		A = h1
		B = h1
		C = v
		D = h1
		E = av
		F = h1
		G = h
		H = 1356
		I = h1
		J = h1
		goto c
	}
	aR8 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aR8)+116)) = MY
	aR9 = m.G1
	aSa = *(*int32)(unsafe.Add(a, uint32(aR9)+uint32(_consts[100])))
	MZ = Fn7536(m, aSa)
	a = m.M
	if MZ == 0 {
		h2 = 0
		A = h2
		B = h2
		C = v
		D = h2
		E = av
		F = h2
		G = h
		H = 1357
		I = h2
		J = h2
		goto c
	}
	aSb = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aSb)+120)) = MZ
	aSc = m.G1
	aSd = *(*int32)(unsafe.Add(a, uint32(aSc)+uint32(_consts[100])))
	M0 = Fn7536(m, aSd)
	a = m.M
	if M0 == 0 {
		h3 = 0
		A = h3
		B = h3
		C = v
		D = h3
		E = av
		F = h3
		G = h
		H = 1358
		I = h3
		J = h3
		goto c
	}
	aSe = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aSe)+124)) = M0
	aSf = m.G1
	aSg = *(*int32)(unsafe.Add(a, uint32(aSf)+uint32(_consts[100])))
	M1 = Fn7536(m, aSg)
	a = m.M
	if M1 == 0 {
		h4 = 0
		A = h4
		B = h4
		C = v
		D = h4
		E = av
		F = h4
		G = h
		H = 1359
		I = h4
		J = h4
		goto c
	}
	aSh = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aSh)+128)) = M1
	aSi = m.G1
	aSj = *(*int32)(unsafe.Add(a, uint32(aSi)+uint32(_consts[100])))
	M2 = Fn7536(m, aSj)
	a = m.M
	if M2 == 0 {
		h5 = 0
		A = h5
		B = h5
		C = v
		D = h5
		E = av
		F = h5
		G = h
		H = 1360
		I = h5
		J = h5
		goto c
	}
	aSk = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aSk)+132)) = M2
	aSl = m.G1
	aSm = *(*int32)(unsafe.Add(a, uint32(aSl)+uint32(_consts[100])))
	M3 = Fn7536(m, aSm)
	a = m.M
	if M3 == 0 {
		h6 = 0
		A = h6
		B = h6
		C = v
		D = h6
		E = av
		F = h6
		G = h
		H = 1361
		I = h6
		J = h6
		goto c
	}
	aSn = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aSn)+136)) = M3
	aSo = m.G1
	aSp = *(*int32)(unsafe.Add(a, uint32(aSo)+uint32(_consts[100])))
	M4 = Fn7536(m, aSp)
	a = m.M
	if M4 == 0 {
		h7 = 0
		A = h7
		B = h7
		C = v
		D = h7
		E = av
		F = h7
		G = h
		H = 1362
		I = h7
		J = h7
		goto c
	}
	aSq = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aSq)+140)) = M4
	aSr = m.G1
	aSs = *(*int32)(unsafe.Add(a, uint32(aSr)+uint32(_consts[100])))
	M5 = Fn7536(m, aSs)
	a = m.M
	if M5 == 0 {
		h8 = 0
		A = h8
		B = h8
		C = v
		D = h8
		E = av
		F = h8
		G = h
		H = 1363
		I = h8
		J = h8
		goto c
	}
	aSt = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aSt)+144)) = M5
	aSu = m.G1
	aSv = *(*int32)(unsafe.Add(a, uint32(aSu)+uint32(_consts[100])))
	M6 = Fn7536(m, aSv)
	a = m.M
	if M6 == 0 {
		h9 = 0
		A = h9
		B = h9
		C = v
		D = h9
		E = av
		F = h9
		G = h
		H = 1364
		I = h9
		J = h9
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = v
	aSw = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aSw)+148)) = M6
	aSx = m.G2
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = aSx + 4064
	j6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < j6 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = j6 + 1
	if j6 == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = j6
	if j6 != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a8:
	M7 = m.G1
	aSy = *(*int32)(unsafe.Add(a, uint32(M7)+uint32(_consts[1])))
	aSz = *(*int32)(unsafe.Add(a, uint32(M7)+uint32(_consts[25])))
	aSA = m.Env.PyDict_SetItem(m, aSy, aSz, h)
	a = m.M
	if !(0 <= aSA) {
		M8 = 0
		cH = b
		cI = am
		cJ = M8
		cK = M8
		cL = h
		cM = 1327
		goto R
	}
	M9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < M9 {
		goto fe
	}
	Na = M9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Na
	if Na != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
fe:
	aSB = m.G1
	aSC = *(*int32)(unsafe.Add(a, uint32(aSB)+uint32(_consts[18])))
	ec = Fn7536(m, aSC)
	a = m.M
	if ec == 0 {
		goto ff
	}
	aSD = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(aSD)+uint32(_consts[292])))
	aSE = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	Nc = *(*int32)(unsafe.Add(a, uint32(aSE)+72))
	if Nc == 0 {
		goto kC
	}
	aSF = m.T0[Nc].(func(*base.Module, int32, int32) int32)(m, ec, Nb)
	a = m.M
	fB = aSF
kD:
	if fB != 0 {
		goto kE
	}
	ce = ec
	cf = 0
	cg = 1555
	goto K
ff:
	x = 1555
	t = b
	y = 1
	goto b
kC:
	aSG = m.Env.PyObject_GetAttr(m, ec, Nb)
	a = m.M
	fB = aSG
	goto kD
kE:
	Nd = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < Nd {
		goto fg
	}
	Ne = Nd + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = Ne
	if Ne != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
fg:
	aSH = m.G1
	aSI = *(*int32)(unsafe.Add(a, uint32(aSH)+uint32(_consts[25])))
	j7 = Fn7536(m, aSI)
	a = m.M
	if j7 == 0 {
		TI = fB
		goto fh
	}
	Nf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Nf
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j7
	ed = Fn7547(m, fB, b+52, -2147483647, Nf)
	a = m.M
	Ng = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < Ng {
		goto fi
	}
	Nh = Ng + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = Nh
	if Nh != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
fi:
	Ni = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < Ni {
		goto fj
	}
	Nj = Ni + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = Nj
	if Nj != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
fj:
	if ed == 0 {
		goto ff
	}
	aSJ = m.G1
	Nk = *(*int32)(unsafe.Add(a, uint32(aSJ)+uint32(_consts[293])))
	aSK = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	Nl = *(*int32)(unsafe.Add(a, uint32(aSK)+72))
	if Nl == 0 {
		goto kF
	}
	aSL = m.T0[Nl].(func(*base.Module, int32, int32) int32)(m, ed, Nk)
	a = m.M
	fC = aSL
kG:
	if fC != 0 {
		goto kH
	}
	TG = ed
kI:
	TH = 0
	cH = b
	cI = am
	cJ = TH
	cK = TH
	cL = TG
	cM = 1555
	goto R
fh:
	dg = TI
	dh = 1555
	goto Q
kF:
	aSM = m.Env.PyObject_GetAttr(m, ed, Nk)
	a = m.M
	fC = aSM
	goto kG
kH:
	Nm = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < Nm {
		goto fk
	}
	Nn = Nm + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = Nn
	if Nn != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
fk:
	ia = m.Env.PySet_New(m, fC)
	a = m.M
	if ia == 0 {
		TI = fC
		goto fh
	}
	No = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < No {
		goto fl
	}
	Np = No + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = Np
	if Np != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
fl:
	Nq = m.G1
	aSN = *(*int32)(unsafe.Add(a, uint32(Nq)+uint32(_consts[1])))
	aSO = *(*int32)(unsafe.Add(a, uint32(Nq)+uint32(_consts[294])))
	aSP = m.Env.PyDict_SetItem(m, aSN, aSO, ia)
	a = m.M
	if !(0 <= aSP) {
		TG = ia
		goto kI
	}
	Nr = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < Nr {
		goto fm
	}
	Ns = Nr + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = Ns
	if Ns != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
fm:
	aSQ = m.G1
	aSR = *(*int32)(unsafe.Add(a, uint32(aSQ)+uint32(_consts[294])))
	ee = Fn7536(m, aSR)
	a = m.M
	if ee == 0 {
		goto fn
	}
	aSS = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(aSS)+uint32(_consts[295])))
	aST = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	Nu = *(*int32)(unsafe.Add(a, uint32(aST)+72))
	if Nu == 0 {
		goto kJ
	}
	aSU = m.T0[Nu].(func(*base.Module, int32, int32) int32)(m, ee, Nt)
	a = m.M
	ib = aSU
kK:
	if ib != 0 {
		goto kL
	}
	ce = ee
	cf = 0
	cg = 1556
	goto K
fn:
	x = 1556
	t = b
	y = 1
	goto b
kJ:
	aSV = m.Env.PyObject_GetAttr(m, ee, Nt)
	a = m.M
	ib = aSV
	goto kK
kL:
	Nv = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < Nv {
		goto fo
	}
	Nw = Nv + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = Nw
	if Nw != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
fo:
	Nx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Nx
	aSW = m.G1
	aSX = *(*int32)(unsafe.Add(a, uint32(aSW)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aSX
	mE = Fn7547(m, ib, b+52, -2147483647, Nx)
	a = m.M
	Ny = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < Ny {
		goto fp
	}
	Nz = Ny + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = Nz
	if Nz != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
fp:
	if mE == 0 {
		goto fn
	}
	NA = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < NA {
		goto fq
	}
	NB = NA + -1
	*(*int32)(unsafe.Add(a, uint32(mE))) = NB
	if NB != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, mE)
	a = m.M
fq:
	aSY = m.G1
	aSZ = *(*int32)(unsafe.Add(a, uint32(aSY)+uint32(_consts[66])))
	ef = Fn7536(m, aSZ)
	a = m.M
	if ef == 0 {
		x = 1559
		t = b
		y = 1
		goto b
	}
	aS0 = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(aS0)+uint32(_consts[171])))
	aS1 = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	ND = *(*int32)(unsafe.Add(a, uint32(aS1)+72))
	if ND == 0 {
		goto kM
	}
	aS2 = m.T0[ND].(func(*base.Module, int32, int32) int32)(m, ef, NC)
	a = m.M
	fD = aS2
kN:
	if fD != 0 {
		goto kO
	}
	NE = 0
	cH = b
	cI = am
	cJ = NE
	cK = NE
	cL = ef
	cM = 1559
	goto R
kM:
	aS3 = m.Env.PyObject_GetAttr(m, ef, NC)
	a = m.M
	fD = aS3
	goto kN
kO:
	NF = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < NF {
		goto fr
	}
	NG = NF + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = NG
	if NG != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fD
	bv = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bv != 0 {
		goto kP
	}
	ic = 0
	NU = ic
	NV = fD
	NW = ic
	NX = ic
	NY = ic
	NZ = ic
	N0 = ic
kQ:
	N1 = 0
	A = N1
	B = NU
	C = NV
	D = NW
	E = NX
	F = N1
	G = NY
	H = 1559
	I = NZ
	J = N0
	goto c
kR:
	if ah == bv {
		goto fs
	}
	aS6 = m.G1
	aS7 = m.Env.PyDict_SetItemString(m, z, aS6+95045, bv)
	a = m.M
	if 0 <= aS7 {
		goto fs
	}
	N2 = 0
	aE = z
	aF = N2
	aG = ak
	aH = ah
	aI = N2
	aJ = bv
	aK = 1559
	goto q
kP:
	NH = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < NH {
		goto ft
	}
	NI = NH + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = NI
	if NI != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
ft:
	NJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < NJ {
		goto kS
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = NJ + 1
kS:
	ah = Fn7539(m, bv)
	a = m.M
	if ah != 0 {
		goto kT
	}
	oN = 0
	NP = bv
	NQ = oN
	NR = oN
	NS = oN
kU:
	NT = 0
	NU = NT
	NV = NP
	NW = NT
	NX = NQ
	NY = bv
	NZ = NR
	N0 = NS
	goto kQ
kT:
	NK = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < NK {
		goto fu
	}
	NL = NK + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = NL
	if NL != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
fu:
	ak = Fn7543(m, 0, ah)
	a = m.M
	if ak == 0 {
		NM = 0
		m4 = NM
		m5 = ah
		m6 = NM
		m7 = bv
		m8 = 1559
		goto a1
	}
	oO = m.G1
	NN = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[296])))
	aS4 = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[106])))
	aS5 = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[297])))
	z = Fn7541(m, ak, ah, NN, NN, 0, aS4, aS5)
	a = m.M
	if z != 0 {
		goto kR
	}
	NO = 0
	NP = ak
	NQ = ah
	NR = NO
	NS = NO
	goto kU
fs:
	N3 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < N3 {
		goto fv
	}
	N4 = N3 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = N4
	if N4 != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
fv:
	aS8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aS9 = m.G9
	N5 = m.G1
	N6 = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[298])))
	N7 = *(*int32)(unsafe.Add(a, uint32(N5)+uint32(_consts[178])))
	if aS8 != aS9 {
		goto kV
	}
	aTa = m.Env.PyDict_SetItem(m, z, N7, N6)
	a = m.M
	N8 = aTa
kW:
	if 0 <= N8 {
		goto kX
	}
	bK = z
	bL = ak
	bM = ah
	bN = 1573
	goto F
kV:
	aTb = m.Env.PyObject_SetItem(m, z, N7, N6)
	a = m.M
	N8 = aTb
	goto kW
kX:
	b0 = m.Env.PyDict_New(m)
	a = m.M
	if b0 != 0 {
		goto kY
	}
	et = 1575
S:
	TF = 0
	aL = z
	aM = TF
	aN = ak
	aO = ah
	aP = TF
	aQ = et
	goto s
kY:
	N9 = m.G1
	aTc = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[174])))
	aTd = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[33])))
	aTe = m.Env.PyDict_SetItem(m, b0, aTc, aTd)
	a = m.M
	if aTe < 0 {
		goto al
	}
	Oa = m.G1
	aTf = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[110])))
	aTg = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[111])))
	aTh = m.Env.PyDict_SetItem(m, b0, aTf, aTg)
	a = m.M
	if aTh < 0 {
		goto al
	}
	Ob = m.G1
	aTi = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[190])))
	aTj = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[191])))
	aTk = m.Env.PyDict_SetItem(m, b0, aTi, aTj)
	a = m.M
	if aTk < 0 {
		goto al
	}
	j8 = m.G1
	oP = 0
	aTl = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[299])))
	aTm = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[106])))
	aTn = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[1])))
	aTo = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[300])))
	by = Fn7544(m, j8+839776, oP, aTl, oP, aTm, aTn, aTo)
	a = m.M
	if by == oP {
		goto al
	}
	aTp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	aTq = m.G1
	aTr = *(*int32)(unsafe.Add(a, uint32(aTq)+uint32(_consts[199])))
	Oc = m.Env.PyObject_CallObject(m, aTr, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+56)) = Oc
	if Oc != 0 {
		goto kZ
	}
	aE = z
	aF = 0
	aG = ak
	aH = ah
	aI = by
	aJ = b0
	aK = 1575
	goto q
al:
	TE = 0
	aE = z
	aF = TE
	aG = ak
	aH = ah
	aI = TE
	aJ = b0
	aK = 1575
	goto q
kZ:
	aTs = m.G1
	aTt = *(*int32)(unsafe.Add(a, uint32(aTs)+uint32(_consts[46])))
	Od = Fn7536(m, aTt)
	a = m.M
	if Od == 0 {
		aE = z
		aF = 0
		aG = ak
		aH = ah
		aI = by
		aJ = b0
		aK = 1577
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(by)+76)) = b0
	aTu = *(*int32)(unsafe.Add(a, uint32(by)+56))
	*(*int32)(unsafe.Add(a, uint32(aTu)+8)) = Od
	aTv = m.G2
	*(*int32)(unsafe.Add(a, uint32(by)+72)) = aTv + 4065
	j9 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < j9 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = j9 + 1
	if j9 == 1073741823 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = j9
	if j9 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
a9:
	aTw = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aTx = m.G9
	aTy = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(aTy)+uint32(_consts[195])))
	if aTw != aTx {
		goto k0
	}
	aTz = m.Env.PyDict_SetItem(m, z, Oe, by)
	a = m.M
	Of = aTz
k1:
	if 0 <= Of {
		goto k2
	}
	aL = z
	aM = 0
	aN = ak
	aO = ah
	aP = by
	aQ = 1575
	goto s
k0:
	aTA = m.Env.PyObject_SetItem(m, z, Oe, by)
	a = m.M
	Of = aTA
	goto k1
k2:
	Og = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Og {
		goto fw
	}
	Oh = Og + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = Oh
	if Oh != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
fw:
	aTB = m.G1
	aTC = *(*int32)(unsafe.Add(a, uint32(aTB)+uint32(_consts[31])))
	cz = Fn7536(m, aTC)
	a = m.M
	if cz == 0 {
		et = 1588
		goto S
	}
	aTD = m.G22
	if cz == aTD {
		goto fx
	}
	aTE = m.G21
	if cz == aTE {
		goto fx
	}
	aTF = m.G5
	if cz != aTF {
		goto k3
	}
fx:
	aTG = m.G22
	Oj = base.B2i32(cz == aTG)
k4:
	Ok = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < Ok {
		goto fy
	}
	Ol = Ok + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = Ol
	if Ol != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
fy:
	if Oj != 0 {
		goto am
	}
	c1 = m.Env.PyDict_New(m)
	a = m.M
	if c1 != 0 {
		goto k5
	}
	et = 1591
	goto S
k3:
	Oi = m.Env.PyObject_IsTrue(m, cz)
	a = m.M
	if 0 <= Oi {
		Oj = Oi
		goto k4
	}
	aL = z
	aM = 0
	aN = ak
	aO = ah
	aP = cz
	aQ = 1588
	goto s
ba:
	aL = z
	aM = 0
	aN = ak
	aO = ah
	aP = c1
	aQ = 1591
	goto s
am:
	cA = m.Env.PyDict_New(m)
	a = m.M
	if cA != 0 {
		goto k6
	}
	et = 1600
	goto S
k5:
	Om = m.G1
	aTH = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[301])))
	aTI = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[302])))
	aTJ = m.Env.PyDict_SetItem(m, c1, aTH, aTI)
	a = m.M
	if aTJ < 0 {
		goto ba
	}
	On = m.G1
	aTK = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[190])))
	aTL = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[33])))
	aTM = m.Env.PyDict_SetItem(m, c1, aTK, aTL)
	a = m.M
	if aTM < 0 {
		goto ba
	}
	ka = m.G1
	oQ = 0
	aTN = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[303])))
	aTO = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[106])))
	aTP = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[1])))
	aTQ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[304])))
	c2 = Fn7544(m, ka+839792, oQ, aTN, oQ, aTO, aTP, aTQ)
	a = m.M
	if c2 == oQ {
		goto ba
	}
	aTR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+76)) = c1
	kb = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kb {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = kb + 1
	if kb == 1073741823 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = kb
	if kb != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bb:
	aTS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aTT = m.G9
	aTU = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(aTU)+uint32(_consts[305])))
	if aTS != aTT {
		goto k7
	}
	aTV = m.Env.PyDict_SetItem(m, z, Oo, c2)
	a = m.M
	Op = aTV
k8:
	if 0 <= Op {
		goto k9
	}
	Oq = 0
	aE = z
	aF = Oq
	aG = ak
	aH = ah
	aI = Oq
	aJ = c2
	aK = 1591
	goto q
k7:
	aTW = m.Env.PyObject_SetItem(m, z, Oo, c2)
	a = m.M
	Op = aTW
	goto k8
k9:
	Or = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < Or {
		goto am
	}
	Os = Or + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = Os
	if Os != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	goto am
k6:
	Ot = m.G1
	aTX = *(*int32)(unsafe.Add(a, uint32(Ot)+uint32(_consts[306])))
	aTY = *(*int32)(unsafe.Add(a, uint32(Ot)+uint32(_consts[202])))
	aTZ = m.Env.PyDict_SetItem(m, cA, aTX, aTY)
	a = m.M
	if aTZ < 0 {
		goto an
	}
	Ou = m.G1
	aT0 = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[307])))
	aT1 = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[302])))
	aT2 = m.Env.PyDict_SetItem(m, cA, aT0, aT1)
	a = m.M
	if aT2 < 0 {
		goto an
	}
	Ov = m.G1
	aT3 = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[190])))
	aT4 = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[191])))
	aT5 = m.Env.PyDict_SetItem(m, cA, aT3, aT4)
	a = m.M
	if aT5 < 0 {
		goto an
	}
	kc = m.G1
	oR = 0
	aT6 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[308])))
	aT7 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[106])))
	aT8 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[1])))
	aT9 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[309])))
	c3 = Fn7544(m, kc+839808, oR, aT6, oR, aT7, aT8, aT9)
	a = m.M
	if c3 == oR {
		goto an
	}
	aUa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+76)) = cA
	kd = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kd {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = kd + 1
	if kd == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = kd
	if kd != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
bc:
	aUb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aUc = m.G9
	aUd = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(aUd)+uint32(_consts[310])))
	if aUb != aUc {
		goto la
	}
	aUe = m.Env.PyDict_SetItem(m, z, Ow, c3)
	a = m.M
	Ox = aUe
lb:
	if 0 <= Ox {
		goto lc
	}
	aL = z
	aM = 0
	aN = ak
	aO = ah
	aP = c3
	aQ = 1600
	goto s
an:
	TD = 0
	aE = z
	aF = TD
	aG = ak
	aH = ah
	aI = TD
	aJ = cA
	aK = 1600
	goto q
la:
	aUf = m.Env.PyObject_SetItem(m, z, Ow, c3)
	a = m.M
	Ox = aUf
	goto lb
lc:
	Oy = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Oy {
		goto fz
	}
	Oz = Oy + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = Oz
	if Oz != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
fz:
	eg = m.Env.PyDict_New(m)
	a = m.M
	if eg == 0 {
		bK = z
		bL = ak
		bM = ah
		bN = 1609
		goto F
	}
	OA = m.G1
	aUg = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[190])))
	aUh = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[126])))
	aUi = m.Env.PyDict_SetItem(m, eg, aUg, aUh)
	a = m.M
	if aUi < 0 {
		goto fA
	}
	ke = m.G1
	oS = 0
	aUj = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[311])))
	aUk = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[106])))
	aUl = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[1])))
	aUm = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[312])))
	fE = Fn7544(m, ke+839824, oS, aUj, oS, aUk, aUl, aUm)
	a = m.M
	if fE == oS {
		goto fA
	}
	aUn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fE)+76)) = eg
	kf = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < kf {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = kf + 1
	if kf == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(eg))) = kf
	if kf != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
bd:
	OB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = OB
	aUo = m.G1
	aUp = *(*int32)(unsafe.Add(a, uint32(aUo)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fE
	fF = Fn7547(m, aUp, b+52, -2147483647, OB)
	a = m.M
	OC = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < OC {
		goto fB
	}
	OD = OC + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = OD
	if OD != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
fB:
	if fF != 0 {
		goto ld
	}
	et = 1609
	goto S
fA:
	m1 = 0
	bc = z
	bd = m1
	be = eg
	bf = ak
	bg = m1
	bh = ah
	bi = m1
	bj = m1
	bk = 1609
	goto B
ld:
	aUq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aUr = m.G9
	aUs = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(aUs)+uint32(_consts[236])))
	if aUq != aUr {
		goto le
	}
	aUt = m.Env.PyDict_SetItem(m, z, OE, fF)
	a = m.M
	OF = aUt
lf:
	if 0 <= OF {
		goto lg
	}
	aL = z
	aM = 0
	aN = ak
	aO = ah
	aP = fF
	aQ = 1609
	goto s
le:
	aUu = m.Env.PyObject_SetItem(m, z, OE, fF)
	a = m.M
	OF = aUu
	goto lf
lg:
	OG = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < OG {
		goto fC
	}
	OH = OG + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = OH
	if OH != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
fC:
	aUv = m.G1
	aUw = *(*int32)(unsafe.Add(a, uint32(aUv)+uint32(_consts[39])))
	fG = Fn7536(m, aUw)
	a = m.M
	if fG == 0 {
		et = 1625
		goto S
	}
	c4 = m.Env.PyDict_New(m)
	a = m.M
	if c4 == 0 {
		OI = 0
		aE = z
		aF = OI
		aG = ak
		aH = ah
		aI = OI
		aJ = fG
		aK = 1625
		goto q
	}
	aUx = m.G1
	aUy = *(*int32)(unsafe.Add(a, uint32(aUx)+uint32(_consts[237])))
	aUz = m.G5
	aUA = m.Env.PyDict_SetItem(m, c4, aUy, aUz)
	a = m.M
	if aUA < 0 {
		goto fD
	}
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 == 0 {
		goto fD
	}
	OJ = m.G1
	aUB = *(*int32)(unsafe.Add(a, uint32(OJ)+uint32(_consts[238])))
	aUC = *(*int32)(unsafe.Add(a, uint32(OJ)+uint32(_consts[239])))
	aUD = m.Env.PyDict_SetItem(m, b8, aUB, aUC)
	a = m.M
	if aUD < 0 {
		goto ao
	}
	OK = m.G1
	aUE = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[237])))
	aUF = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[240])))
	aUG = m.Env.PyDict_SetItem(m, b8, aUE, aUF)
	a = m.M
	if aUG < 0 {
		goto ao
	}
	OL = m.G1
	aUH = *(*int32)(unsafe.Add(a, uint32(OL)+uint32(_consts[190])))
	aUI = *(*int32)(unsafe.Add(a, uint32(OL)+uint32(_consts[33])))
	aUJ = m.Env.PyDict_SetItem(m, b8, aUH, aUI)
	a = m.M
	if aUJ < 0 {
		goto ao
	}
	kg = m.G1
	oT = 0
	aUK = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[313])))
	aUL = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[106])))
	aUM = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[1])))
	aUN = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[314])))
	eh = Fn7544(m, kg+839840, oT, aUK, oT, aUL, aUM, aUN)
	a = m.M
	if eh == oT {
		goto ao
	}
	aUO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+68)) = c4
	OM = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < OM {
		goto lh
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = OM + 1
lh:
	*(*int32)(unsafe.Add(a, uint32(eh)+76)) = b8
	ON = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ON {
		goto li
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = ON + 1
li:
	OO = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < OO {
		goto fE
	}
	OP = OO + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = OP
	if OP != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
fE:
	OQ = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < OQ {
		goto fF
	}
	OR = OQ + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = OR
	if OR != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
fF:
	OS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = OS
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eh
	fH = Fn7547(m, fG, b+52, -2147483647, OS)
	a = m.M
	OT = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < OT {
		goto fG
	}
	OU = OT + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = OU
	if OU != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
fG:
	OV = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < OV {
		goto fH
	}
	OW = OV + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = OW
	if OW != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
fH:
	if fH != 0 {
		goto lj
	}
	bK = z
	bL = ak
	bM = ah
	bN = 1625
	goto F
fI:
	TC = 0
	bc = z
	bd = TA
	be = c4
	bf = ak
	bg = TC
	bh = ah
	bi = TC
	bj = fG
	bk = TB
	goto B
fD:
	TA = 0
	TB = 1625
	goto fI
ao:
	TA = b8
	TB = 1625
	goto fI
lj:
	aUP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aUQ = m.G9
	aUR = m.G1
	OX = *(*int32)(unsafe.Add(a, uint32(aUR)+uint32(_consts[243])))
	if aUP != aUQ {
		goto lk
	}
	aUS = m.Env.PyDict_SetItem(m, z, OX, fH)
	a = m.M
	OY = aUS
ll:
	if 0 <= OY {
		goto lm
	}
	aL = z
	aM = 0
	aN = ak
	aO = ah
	aP = fH
	aQ = 1625
	goto s
lk:
	aUT = m.Env.PyObject_SetItem(m, z, OX, fH)
	a = m.M
	OY = aUT
	goto ll
lm:
	OZ = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < OZ {
		goto fJ
	}
	O0 = OZ + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = O0
	if O0 != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
fJ:
	aUU = m.G1
	aUV = *(*int32)(unsafe.Add(a, uint32(aUU)+uint32(_consts[39])))
	fI = Fn7536(m, aUV)
	a = m.M
	if fI == 0 {
		et = 1630
		goto S
	}
	c5 = m.Env.PyDict_New(m)
	a = m.M
	if c5 == 0 {
		id = 0
		f = z
		i = id
		j = id
		k = ak
		l = id
		n = ah
		o = id
		p = id
		q = 1630
		r = fI
		s = id
		goto a
	}
	aUW = m.G1
	aUX = *(*int32)(unsafe.Add(a, uint32(aUW)+uint32(_consts[238])))
	aUY = m.G47
	aUZ = m.Env.PyDict_SetItem(m, c5, aUX, aUY)
	a = m.M
	if aUZ < 0 {
		goto fK
	}
	cB = m.Env.PyDict_New(m)
	a = m.M
	if cB == 0 {
		goto fK
	}
	O1 = m.G1
	aU0 = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[238])))
	aU1 = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[244])))
	aU2 = m.Env.PyDict_SetItem(m, cB, aU0, aU1)
	a = m.M
	if aU2 < 0 {
		goto be
	}
	O2 = m.G1
	aU3 = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[190])))
	aU4 = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[33])))
	aU5 = m.Env.PyDict_SetItem(m, cB, aU3, aU4)
	a = m.M
	if aU5 < 0 {
		goto be
	}
	kh = m.G1
	oU = 0
	aU6 = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[313])))
	aU7 = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[106])))
	aU8 = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[1])))
	aU9 = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[315])))
	ei = Fn7544(m, kh+839856, oU, aU6, oU, aU7, aU8, aU9)
	a = m.M
	if ei == oU {
		goto be
	}
	aVa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ei)+68)) = c5
	O3 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < O3 {
		goto ln
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = O3 + 1
ln:
	*(*int32)(unsafe.Add(a, uint32(ei)+76)) = cB
	O4 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < O4 {
		goto lo
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = O4 + 1
lo:
	O5 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < O5 {
		goto fL
	}
	O6 = O5 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = O6
	if O6 != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
fL:
	O7 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < O7 {
		goto fM
	}
	O8 = O7 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = O8
	if O8 != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
fM:
	O9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	fJ = Fn7547(m, fI, b+52, -2147483647, O9)
	a = m.M
	Pa = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < Pa {
		goto fN
	}
	Pb = Pa + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = Pb
	if Pb != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
fN:
	Pc = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < Pc {
		goto fO
	}
	Pd = Pc + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = Pd
	if Pd != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
fO:
	if fJ != 0 {
		goto lp
	}
	bK = z
	bL = ak
	bM = ah
	bN = 1630
	goto F
fP:
	m0 = 0
	f = z
	i = Ty
	j = m0
	k = ak
	l = m0
	n = ah
	o = m0
	p = m0
	q = Tz
	r = fI
	s = c5
	goto a
fK:
	Ty = 0
	Tz = 1630
	goto fP
be:
	Ty = cB
	Tz = 1630
	goto fP
lp:
	aVb = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aVc = m.G9
	aVd = m.G1
	Pe = *(*int32)(unsafe.Add(a, uint32(aVd)+uint32(_consts[243])))
	if aVb != aVc {
		goto lq
	}
	aVe = m.Env.PyDict_SetItem(m, z, Pe, fJ)
	a = m.M
	Pf = aVe
lr:
	if 0 <= Pf {
		goto ls
	}
	aL = z
	aM = 0
	aN = ak
	aO = ah
	aP = fJ
	aQ = 1630
	goto s
lq:
	aVf = m.Env.PyObject_SetItem(m, z, Pe, fJ)
	a = m.M
	Pf = aVf
	goto lr
ls:
	Pg = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < Pg {
		goto fQ
	}
	Ph = Pg + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = Ph
	if Ph != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
fQ:
	b9 = m.Env.PyDict_New(m)
	a = m.M
	if b9 == 0 {
		bK = z
		bL = ak
		bM = ah
		bN = 1633
		goto F
	}
	aVg = m.G1
	aVh = *(*int32)(unsafe.Add(a, uint32(aVg)+uint32(_consts[238])))
	aVi = m.G21
	aVj = m.Env.PyDict_SetItem(m, b9, aVh, aVi)
	a = m.M
	if aVj < 0 {
		goto bf
	}
	aVk = m.G1
	aVl = *(*int32)(unsafe.Add(a, uint32(aVk)+uint32(_consts[237])))
	aVm = m.G5
	aVn = m.Env.PyDict_SetItem(m, b9, aVl, aVm)
	a = m.M
	if aVn < 0 {
		goto bf
	}
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		goto bf
	}
	Pi = m.G1
	aVo = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[238])))
	aVp = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[157])))
	aVq = m.Env.PyDict_SetItem(m, ca, aVo, aVp)
	a = m.M
	if aVq < 0 {
		goto ap
	}
	Pj = m.G1
	aVr = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[237])))
	aVs = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[240])))
	aVt = m.Env.PyDict_SetItem(m, ca, aVr, aVs)
	a = m.M
	if aVt < 0 {
		goto ap
	}
	Pk = m.G1
	aVu = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[190])))
	aVv = *(*int32)(unsafe.Add(a, uint32(Pk)+uint32(_consts[33])))
	aVw = m.Env.PyDict_SetItem(m, ca, aVu, aVv)
	a = m.M
	if aVw < 0 {
		goto ap
	}
	ki = m.G1
	oV = 0
	aVx = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[313])))
	aVy = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[106])))
	aVz = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[1])))
	aVA = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[316])))
	cC = Fn7544(m, ki+839872, oV, aVx, oV, aVy, aVz, aVA)
	a = m.M
	if cC == oV {
		goto ap
	}
	aVB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+68)) = b9
	Pl = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Pl {
		goto lt
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = Pl + 1
lt:
	*(*int32)(unsafe.Add(a, uint32(cC)+76)) = ca
	Pm = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < Pm {
		goto lu
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = Pm + 1
lu:
	Pn = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Pn {
		goto fR
	}
	Po = Pn + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = Po
	if Po != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
fR:
	Pp = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < Pp {
		goto fS
	}
	Pq = Pp + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = Pq
	if Pq != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
fS:
	aVC = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aVD = m.G9
	aVE = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(aVE)+uint32(_consts[243])))
	if aVC != aVD {
		goto lv
	}
	aVF = m.Env.PyDict_SetItem(m, z, Pr, cC)
	a = m.M
	Ps = aVF
lw:
	if 0 <= Ps {
		goto lx
	}
	mF = 0
	bc = z
	bd = mF
	be = cC
	bf = ak
	bg = mF
	bh = ah
	bi = mF
	bj = mF
	bk = 1633
	goto B
bf:
	aL = z
	aM = 0
	aN = ak
	aO = ah
	aP = b9
	aQ = 1633
	goto s
ap:
	kU = 0
	f = z
	i = kU
	j = kU
	k = ak
	l = kU
	n = ah
	o = b9
	p = kU
	q = 1633
	r = ca
	s = kU
	goto a
lv:
	aVG = m.Env.PyObject_SetItem(m, z, Pr, cC)
	a = m.M
	Ps = aVG
	goto lw
lx:
	Pt = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < Pt {
		goto fT
	}
	Pu = Pt + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = Pu
	if Pu != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
fT:
	c6 = m.Env.PyDict_New(m)
	a = m.M
	if c6 == 0 {
		bK = z
		bL = ak
		bM = ah
		bN = 1655
		goto F
	}
	Pv = m.G1
	aVH = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[317])))
	aVI = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[33])))
	aVJ = m.Env.PyDict_SetItem(m, c6, aVH, aVI)
	a = m.M
	if aVJ < 0 {
		goto bg
	}
	Pw = m.G1
	aVK = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[190])))
	aVL = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[157])))
	aVM = m.Env.PyDict_SetItem(m, c6, aVK, aVL)
	a = m.M
	if aVM < 0 {
		goto bg
	}
	kj = m.G1
	oW = 0
	aVN = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[318])))
	aVO = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[106])))
	aVP = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[1])))
	aVQ = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[319])))
	c7 = Fn7544(m, kj+839888, oW, aVN, oW, aVO, aVP, aVQ)
	a = m.M
	if c7 == oW {
		goto bg
	}
	aVR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+76)) = c6
	kk = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < kk {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = kk + 1
	if kk == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = kk
	if kk != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bh:
	aVS = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aVT = m.G9
	aVU = m.G1
	Px = *(*int32)(unsafe.Add(a, uint32(aVU)+uint32(_consts[320])))
	if aVS != aVT {
		goto ly
	}
	aVV = m.Env.PyDict_SetItem(m, z, Px, c7)
	a = m.M
	Py = aVV
lz:
	if 0 <= Py {
		goto lA
	}
	ie = 0
	f = z
	i = ie
	j = ie
	k = ak
	l = ie
	n = ah
	o = ie
	p = ie
	q = 1655
	r = c7
	s = ie
	goto a
bg:
	mZ = 0
	bc = z
	bd = mZ
	be = c6
	bf = ak
	bg = mZ
	bh = ah
	bi = mZ
	bj = mZ
	bk = 1655
	goto B
ly:
	aVW = m.Env.PyObject_SetItem(m, z, Px, c7)
	a = m.M
	Py = aVW
	goto lz
lA:
	Pz = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Pz {
		goto fU
	}
	PA = Pz + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = PA
	if PA != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
fU:
	ej = m.Env.PyDict_New(m)
	a = m.M
	if ej == 0 {
		bK = z
		bL = ak
		bM = ah
		bN = 1661
		goto F
	}
	PB = m.G1
	aVX = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[190])))
	aVY = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[97])))
	aVZ = m.Env.PyDict_SetItem(m, ej, aVX, aVY)
	a = m.M
	if aVZ < 0 {
		goto fV
	}
	kl = m.G1
	oX = 0
	aV0 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[321])))
	aV1 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[106])))
	aV2 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[1])))
	aV3 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[322])))
	c8 = Fn7544(m, kl+839904, oX, aV0, oX, aV1, aV2, aV3)
	a = m.M
	if c8 == oX {
		goto fV
	}
	aV4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+76)) = ej
	km = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < km {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = km + 1
	if km == 1073741823 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = km
	if km != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
bi:
	aV5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aV6 = m.G9
	aV7 = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(aV7)+uint32(_consts[271])))
	if aV5 != aV6 {
		goto lB
	}
	aV8 = m.Env.PyDict_SetItem(m, z, PC, c8)
	a = m.M
	PD = aV8
lC:
	if 0 <= PD {
		goto lD
	}
	mG = 0
	bc = z
	bd = mG
	be = c8
	bf = ak
	bg = mG
	bh = ah
	bi = mG
	bj = mG
	bk = 1661
	goto B
fV:
	it = 0
	f = z
	i = it
	j = it
	k = ak
	l = it
	n = ah
	o = it
	p = it
	q = 1661
	r = ej
	s = it
	goto a
lB:
	aV9 = m.Env.PyObject_SetItem(m, z, PC, c8)
	a = m.M
	PD = aV9
	goto lC
lD:
	PE = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < PE {
		goto fW
	}
	PF = PE + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = PF
	if PF != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
fW:
	aWa = m.G1
	aWb = *(*int32)(unsafe.Add(a, uint32(aWa)+uint32(_consts[296])))
	fK = Fn7542(m, ak, aWb, ah, z, 0)
	a = m.M
	if fK == 0 {
		et = 1559
		goto S
	}
	aWc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	PG = m.G1
	aWd = *(*int32)(unsafe.Add(a, uint32(PG)+uint32(_consts[1])))
	aWe = *(*int32)(unsafe.Add(a, uint32(PG)+uint32(_consts[296])))
	aWf = m.Env.PyDict_SetItem(m, aWd, aWe, fK)
	a = m.M
	if !(0 <= aWf) {
		mH = 0
		bc = z
		bd = mH
		be = fK
		bf = ak
		bg = mH
		bh = ah
		bi = mH
		bj = mH
		bk = 1559
		goto B
	}
	PH = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < PH {
		goto fX
	}
	PI = PH + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = PI
	if PI != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
fX:
	PJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < PJ {
		goto fY
	}
	PK = PJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = PK
	if PK != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
fY:
	PL = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < PL {
		goto fZ
	}
	PM = PL + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = PM
	if PM != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
fZ:
	PN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < PN {
		goto f0
	}
	PO = PN + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = PO
	if PO != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
f0:
	aWg = m.G1
	aWh = *(*int32)(unsafe.Add(a, uint32(aWg)+uint32(_consts[39])))
	cD = Fn7536(m, aWh)
	a = m.M
	if cD == 0 {
		goto f1
	}
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 != 0 {
		goto lE
	}
	ce = cD
	cf = 0
	cg = 1670
	goto K
f1:
	x = 1670
	t = b
	y = 1
	goto b
lE:
	PP = 0
	aWi = m.G1
	aWj = *(*int32)(unsafe.Add(a, uint32(aWi)+uint32(_consts[158])))
	aWk = m.G21
	aWl = m.Env.PyDict_SetItem(m, b1, aWj, aWk)
	a = m.M
	if aWl < PP {
		goto f2
	}
	bD = m.Env.PyDict_New(m)
	a = m.M
	if bD == 0 {
		goto f2
	}
	PQ = 0
	PR = m.G1
	aWm = *(*int32)(unsafe.Add(a, uint32(PR)+uint32(_consts[174])))
	aWn = *(*int32)(unsafe.Add(a, uint32(PR)+uint32(_consts[275])))
	aWo = m.Env.PyDict_SetItem(m, bD, aWm, aWn)
	a = m.M
	if PQ <= aWo {
		goto lF
	}
	mI = 0
	bl = cD
	bm = mI
	bn = b1
	bo = mI
	bp = PQ
	bq = mI
	br = mI
	bs = 1670
	bt = bD
	goto C
f2:
	kT = 0
	bl = cD
	bm = kT
	bn = b1
	bo = kT
	bp = PP
	bq = kT
	br = kT
	bs = 1670
	bt = kT
	goto C
lF:
	PS = m.G1
	aWp = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[158])))
	aWq = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[244])))
	aWr = m.Env.PyDict_SetItem(m, bD, aWp, aWq)
	a = m.M
	if aWr < 0 {
		goto f3
	}
	PT = m.G1
	aWs = *(*int32)(unsafe.Add(a, uint32(PT)+uint32(_consts[190])))
	aWt = *(*int32)(unsafe.Add(a, uint32(PT)+uint32(_consts[275])))
	aWu = m.Env.PyDict_SetItem(m, bD, aWs, aWt)
	a = m.M
	if aWu < 0 {
		goto f3
	}
	kn = m.G1
	PU = 0
	aWv = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[323])))
	aWw = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[106])))
	aWx = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[1])))
	aWy = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[324])))
	ek = Fn7544(m, kn+839920, PU, aWv, PU, aWw, aWx, aWy)
	a = m.M
	if ek != 0 {
		goto lG
	}
	ko = 0
	bl = cD
	bm = ko
	bn = b1
	bo = ko
	bp = ko
	bq = ko
	br = ko
	bs = 1670
	bt = bD
	goto C
f3:
	kS = 0
	bl = cD
	bm = kS
	bn = b1
	bo = kS
	bp = kS
	bq = kS
	br = kS
	bs = 1670
	bt = bD
	goto C
lG:
	aWz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+68)) = b1
	PV = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < PV {
		goto lH
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = PV + 1
lH:
	*(*int32)(unsafe.Add(a, uint32(ek)+76)) = bD
	PW = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < PW {
		goto lI
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = PW + 1
lI:
	PX = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < PX {
		goto f4
	}
	PY = PX + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = PY
	if PY != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
f4:
	PZ = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < PZ {
		goto f5
	}
	P0 = PZ + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = P0
	if P0 != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
f5:
	P1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ek
	ig = Fn7547(m, cD, b+52, -2147483647, P1)
	a = m.M
	P2 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < P2 {
		goto f6
	}
	P3 = P2 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = P3
	if P3 != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
f6:
	P4 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < P4 {
		goto f7
	}
	P5 = P4 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = P5
	if P5 != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
f7:
	if ig == 0 {
		goto f1
	}
	P6 = m.G1
	aWA = *(*int32)(unsafe.Add(a, uint32(P6)+uint32(_consts[1])))
	aWB = *(*int32)(unsafe.Add(a, uint32(P6)+uint32(_consts[323])))
	aWC = m.Env.PyDict_SetItem(m, aWA, aWB, ig)
	a = m.M
	if !(0 <= aWC) {
		dg = ig
		dh = 1670
		goto Q
	}
	P7 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < P7 {
		goto f8
	}
	P8 = P7 + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = P8
	if P8 != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
f8:
	aWD = m.G1
	aWE = *(*int32)(unsafe.Add(a, uint32(aWD)+uint32(_consts[39])))
	fL = Fn7536(m, aWE)
	a = m.M
	if fL == 0 {
		goto f9
	}
	c9 = m.Env.PyDict_New(m)
	a = m.M
	if c9 != 0 {
		goto lJ
	}
	l4 = b
	l5 = am
	l6 = 0
	l7 = fL
	l8 = 1676
	goto bD
f9:
	x = 1676
	t = b
	y = 1
	goto b
lJ:
	aWF = m.G1
	aWG = *(*int32)(unsafe.Add(a, uint32(aWF)+uint32(_consts[158])))
	aWH = m.G21
	aWI = m.Env.PyDict_SetItem(m, c9, aWG, aWH)
	a = m.M
	if aWI < 0 {
		goto ga
	}
	cb = m.Env.PyDict_New(m)
	a = m.M
	if cb == 0 {
		goto ga
	}
	P9 = m.G1
	aWJ = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[110])))
	aWK = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[286])))
	aWL = m.Env.PyDict_SetItem(m, cb, aWJ, aWK)
	a = m.M
	if aWL < 0 {
		goto aq
	}
	Qa = m.G1
	aWM = *(*int32)(unsafe.Add(a, uint32(Qa)+uint32(_consts[158])))
	aWN = *(*int32)(unsafe.Add(a, uint32(Qa)+uint32(_consts[244])))
	aWO = m.Env.PyDict_SetItem(m, cb, aWM, aWN)
	a = m.M
	if aWO < 0 {
		goto aq
	}
	Qb = m.G1
	aWP = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[190])))
	aWQ = *(*int32)(unsafe.Add(a, uint32(Qb)+uint32(_consts[275])))
	aWR = m.Env.PyDict_SetItem(m, cb, aWP, aWQ)
	a = m.M
	if aWR < 0 {
		goto aq
	}
	kp = m.G1
	oY = 0
	aWS = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[323])))
	aWT = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[106])))
	aWU = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[1])))
	aWV = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[325])))
	el = Fn7544(m, kp+839936, oY, aWS, oY, aWT, aWU, aWV)
	a = m.M
	if el == oY {
		goto aq
	}
	aWW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el)+68)) = c9
	Qc = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < Qc {
		goto lK
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = Qc + 1
lK:
	*(*int32)(unsafe.Add(a, uint32(el)+76)) = cb
	Qd = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Qd {
		goto lL
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = Qd + 1
lL:
	Qe = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < Qe {
		goto gb
	}
	Qf = Qe + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = Qf
	if Qf != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
gb:
	Qg = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Qg {
		goto gc
	}
	Qh = Qg + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = Qh
	if Qh != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
gc:
	Qi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Qi
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = el
	ih = Fn7547(m, fL, b+52, -2147483647, Qi)
	a = m.M
	Qj = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < Qj {
		goto gd
	}
	Qk = Qj + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = Qk
	if Qk != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
gd:
	Ql = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < Ql {
		goto ge
	}
	Qm = Ql + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = Qm
	if Qm != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
ge:
	if ih == 0 {
		goto f9
	}
	Qn = m.G1
	aWX = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[1])))
	aWY = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[323])))
	aWZ = m.Env.PyDict_SetItem(m, aWX, aWY, ih)
	a = m.M
	if 0 <= aWZ {
		goto lM
	}
	dg = ih
	dh = 1676
	goto Q
gf:
	kR = 0
	A = kR
	B = kR
	C = c9
	D = kR
	E = kR
	F = fL
	G = kR
	H = 1676
	I = Tw
	J = Tx
	goto c
ga:
	Tv = 0
	Tw = Tv
	Tx = Tv
	goto gf
aq:
	Tw = cb
	Tx = 0
	goto gf
lM:
	Qo = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < Qo {
		goto gg
	}
	Qp = Qo + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = Qp
	if Qp != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
gg:
	aW0 = m.G1
	aW1 = *(*int32)(unsafe.Add(a, uint32(aW0)+uint32(_consts[39])))
	da = Fn7536(m, aW1)
	a = m.M
	if da == 0 {
		goto gh
	}
	cc = m.Env.PyDict_New(m)
	a = m.M
	if cc != 0 {
		goto lN
	}
	mJ = 0
	bO = b
	bP = am
	bQ = mJ
	bR = da
	bS = mJ
	bT = mJ
	bU = mJ
	bV = 1682
	goto M
gh:
	x = 1682
	t = b
	y = 1
	goto b
lN:
	aW2 = m.G1
	aW3 = *(*int32)(unsafe.Add(a, uint32(aW2)+uint32(_consts[158])))
	aW4 = m.G21
	aW5 = m.Env.PyDict_SetItem(m, cc, aW3, aW4)
	a = m.M
	if aW5 < 0 {
		goto gi
	}
	cd = m.Env.PyDict_New(m)
	a = m.M
	if cd == 0 {
		goto gi
	}
	Qq = m.G1
	aW6 = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[158])))
	aW7 = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[244])))
	aW8 = m.Env.PyDict_SetItem(m, cd, aW6, aW7)
	a = m.M
	if aW8 < 0 {
		goto gj
	}
	Qr = m.G1
	aW9 = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[190])))
	aXa = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[33])))
	aXb = m.Env.PyDict_SetItem(m, cd, aW9, aXa)
	a = m.M
	if aXb < 0 {
		goto gj
	}
	kq = m.G1
	Qs = 0
	aXc = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[323])))
	aXd = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[106])))
	aXe = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[1])))
	aXf = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[326])))
	em = Fn7544(m, kq+839952, Qs, aXc, Qs, aXd, aXe, aXf)
	a = m.M
	if em != 0 {
		goto lO
	}
	kr = 0
	bl = cc
	bm = kr
	bn = da
	bo = kr
	bp = kr
	bq = kr
	br = kr
	bs = 1682
	bt = cd
	goto C
gi:
	is = 0
	bl = cc
	bm = is
	bn = da
	bo = is
	bp = is
	bq = is
	br = is
	bs = 1682
	bt = is
	goto C
gj:
	kQ = 0
	bl = cc
	bm = kQ
	bn = da
	bo = kQ
	bp = kQ
	bq = kQ
	br = kQ
	bs = 1682
	bt = cd
	goto C
lO:
	aXg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em)+68)) = cc
	Qt = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Qt {
		goto lP
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = Qt + 1
lP:
	*(*int32)(unsafe.Add(a, uint32(em)+76)) = cd
	Qu = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Qu {
		goto lQ
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = Qu + 1
lQ:
	Qv = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Qv {
		goto gk
	}
	Qw = Qv + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Qw
	if Qw != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
gk:
	Qx = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Qx {
		goto gl
	}
	Qy = Qx + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Qy
	if Qy != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
gl:
	Qz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Qz
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = em
	ii = Fn7547(m, da, b+52, -2147483647, Qz)
	a = m.M
	QA = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < QA {
		goto gm
	}
	QB = QA + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = QB
	if QB != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
gm:
	QC = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < QC {
		goto gn
	}
	QD = QC + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = QD
	if QD != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
gn:
	if ii == 0 {
		goto gh
	}
	QE = m.G1
	aXh = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[1])))
	aXi = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[323])))
	aXj = m.Env.PyDict_SetItem(m, aXh, aXi, ii)
	a = m.M
	if !(0 <= aXj) {
		dg = ii
		dh = 1682
		goto Q
	}
	QF = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < QF {
		goto gp
	}
	QG = QF + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = QG
	if QG != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
gp:
	b2 = m.Env.PyDict_New(m)
	a = m.M
	if b2 == 0 {
		x = 1687
		t = b
		y = 1
		goto b
	}
	QH = m.G1
	aXk = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[174])))
	aXl = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[33])))
	aXm = m.Env.PyDict_SetItem(m, b2, aXk, aXl)
	a = m.M
	if aXm < 0 {
		goto ab
	}
	QI = m.G1
	aXn = *(*int32)(unsafe.Add(a, uint32(QI)+uint32(_consts[110])))
	aXo = *(*int32)(unsafe.Add(a, uint32(QI)+uint32(_consts[111])))
	aXp = m.Env.PyDict_SetItem(m, b2, aXn, aXo)
	a = m.M
	if aXp < 0 {
		goto ab
	}
	QJ = m.G1
	aXq = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[158])))
	aXr = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[244])))
	aXs = m.Env.PyDict_SetItem(m, b2, aXq, aXr)
	a = m.M
	if aXs < 0 {
		goto ab
	}
	QK = m.G1
	aXt = *(*int32)(unsafe.Add(a, uint32(QK)+uint32(_consts[190])))
	aXu = *(*int32)(unsafe.Add(a, uint32(QK)+uint32(_consts[33])))
	aXv = m.Env.PyDict_SetItem(m, b2, aXt, aXu)
	a = m.M
	if aXv < 0 {
		goto ab
	}
	ks = m.G1
	oZ = 0
	aXw = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[323])))
	aXx = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[106])))
	aXy = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[1])))
	aXz = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[327])))
	b3 = Fn7544(m, ks+839968, oZ, aXw, oZ, aXx, aXy, aXz)
	a = m.M
	if b3 == oZ {
		goto ab
	}
	aXA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	aXB = m.G1
	aXC = *(*int32)(unsafe.Add(a, uint32(aXB)+uint32(_consts[199])))
	QL = m.Env.PyObject_CallObject(m, aXC, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+56)) = QL
	if QL != 0 {
		goto lR
	}
	QN = 1687
lS:
	mK = 0
	f1 = b
	f2 = am
	f3 = mK
	f4 = b3
	f5 = mK
	f6 = b2
	f7 = mK
	f8 = mK
	f9 = QN
	goto ad
ab:
	dg = b2
	dh = 1687
	goto Q
lT:
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = b2
	aXF = *(*int32)(unsafe.Add(a, uint32(b3)+56))
	*(*int32)(unsafe.Add(a, uint32(aXF)+8)) = QM
	aXG = m.G2
	*(*int32)(unsafe.Add(a, uint32(b3)+72)) = aXG + 4066
	kt = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < kt {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = kt + 1
	if kt == 1073741823 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = kt
	if kt != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bj:
	QO = m.G1
	aXH = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[1])))
	aXI = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[323])))
	aXJ = m.Env.PyDict_SetItem(m, aXH, aXI, b3)
	a = m.M
	if 0 <= aXJ {
		goto lU
	}
	mL = 0
	bO = b
	bP = am
	bQ = mL
	bR = b3
	bS = mL
	bT = mL
	bU = mL
	bV = 1687
	goto M
lR:
	aXD = m.G1
	aXE = *(*int32)(unsafe.Add(a, uint32(aXD)+uint32(_consts[46])))
	QM = Fn7536(m, aXE)
	a = m.M
	if QM != 0 {
		goto lT
	}
	QN = 1688
	goto lS
lU:
	QP = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < QP {
		goto gq
	}
	QQ = QP + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = QQ
	if QQ != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
gq:
	QR = 0
	mM = m.G1
	aXK = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[4])))
	QS = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[328])))
	aXL = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[106])))
	aXM = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[329])))
	al = Fn7541(m, QR, aXK, QS, QS, QR, aXL, aXM)
	a = m.M
	if al == 0 {
		x = 1726
		t = b
		y = 1
		goto b
	}
	aX = m.Env.X_PyDict_NewPresized(m, int32(13))
	a = m.M
	if aX == 0 {
		goto gr
	}
	QT = m.G1
	aXN = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[330])))
	aXO = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[331])))
	aXP = m.Env.PyDict_SetItem(m, aX, aXN, aXO)
	a = m.M
	if aXP < 0 {
		goto E
	}
	QU = m.G1
	aXQ = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[332])))
	aXR = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[333])))
	aXS = m.Env.PyDict_SetItem(m, aX, aXQ, aXR)
	a = m.M
	if aXS < 0 {
		goto E
	}
	QV = m.G1
	aXT = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[334])))
	aXU = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[33])))
	aXV = m.Env.PyDict_SetItem(m, aX, aXT, aXU)
	a = m.M
	if aXV < 0 {
		goto E
	}
	QW = m.G1
	aXW = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[112])))
	aXX = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[113])))
	aXY = m.Env.PyDict_SetItem(m, aX, aXW, aXX)
	a = m.M
	if aXY < 0 {
		goto E
	}
	QX = m.G1
	aXZ = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[114])))
	aX0 = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[115])))
	aX1 = m.Env.PyDict_SetItem(m, aX, aXZ, aX0)
	a = m.M
	if aX1 < 0 {
		goto E
	}
	QY = m.G1
	aX2 = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[127])))
	aX3 = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[128])))
	aX4 = m.Env.PyDict_SetItem(m, aX, aX2, aX3)
	a = m.M
	if aX4 < 0 {
		goto E
	}
	QZ = m.G1
	aX5 = *(*int32)(unsafe.Add(a, uint32(QZ)+uint32(_consts[119])))
	aX6 = *(*int32)(unsafe.Add(a, uint32(QZ)+uint32(_consts[113])))
	aX7 = m.Env.PyDict_SetItem(m, aX, aX5, aX6)
	a = m.M
	if aX7 < 0 {
		goto E
	}
	Q0 = m.G1
	aX8 = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[120])))
	aX9 = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[335])))
	aYa = m.Env.PyDict_SetItem(m, aX, aX8, aX9)
	a = m.M
	if aYa < 0 {
		goto E
	}
	Q1 = m.G1
	aYb = *(*int32)(unsafe.Add(a, uint32(Q1)+uint32(_consts[122])))
	aYc = *(*int32)(unsafe.Add(a, uint32(Q1)+uint32(_consts[113])))
	aYd = m.Env.PyDict_SetItem(m, aX, aYb, aYc)
	a = m.M
	if aYd < 0 {
		goto E
	}
	Q2 = m.G1
	aYe = *(*int32)(unsafe.Add(a, uint32(Q2)+uint32(_consts[52])))
	aYf = *(*int32)(unsafe.Add(a, uint32(Q2)+uint32(_consts[151])))
	aYg = m.Env.PyDict_SetItem(m, aX, aYe, aYf)
	a = m.M
	if aYg < 0 {
		goto E
	}
	Q3 = m.G1
	aYh = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[123])))
	aYi = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[124])))
	aYj = m.Env.PyDict_SetItem(m, aX, aYh, aYi)
	a = m.M
	if aYj < 0 {
		goto E
	}
	Q4 = m.G1
	aYk = *(*int32)(unsafe.Add(a, uint32(Q4)+uint32(_consts[152])))
	aYl = *(*int32)(unsafe.Add(a, uint32(Q4)+uint32(_consts[153])))
	aYm = m.Env.PyDict_SetItem(m, aX, aYk, aYl)
	a = m.M
	if aYm < 0 {
		goto E
	}
	Q5 = m.G1
	aYn = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[156])))
	aYo = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[157])))
	aYp = m.Env.PyDict_SetItem(m, aX, aYn, aYo)
	a = m.M
	if aYp < 0 {
		goto E
	}
	aYq = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aYr = m.G9
	aYs = m.G1
	Q6 = *(*int32)(unsafe.Add(a, uint32(aYs)+uint32(_consts[163])))
	if aYq != aYr {
		goto lV
	}
	aYt = m.Env.PyDict_SetItem(m, al, Q6, aX)
	a = m.M
	Q7 = aYt
lW:
	if Q7 < 0 {
		goto E
	}
	Q8 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < Q8 {
		goto gs
	}
	Q9 = Q8 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = Q9
	if Q9 != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
gs:
	aYv = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aYw = m.G9
	Ra = m.G1
	Rb = *(*int32)(unsafe.Add(a, uint32(Ra)+uint32(_consts[336])))
	Rc = *(*int32)(unsafe.Add(a, uint32(Ra)+uint32(_consts[330])))
	if aYv != aYw {
		goto lX
	}
	aYx = m.Env.PyDict_SetItem(m, al, Rc, Rb)
	a = m.M
	Rd = aYx
lY:
	if 0 <= Rd {
		goto lZ
	}
	mN = 0
	bO = b
	bP = am
	bQ = mN
	bR = al
	bS = mN
	bT = mN
	bU = mN
	bV = 1745
	goto M
gr:
	mY = 0
	bO = b
	bP = am
	bQ = mY
	bR = al
	bS = mY
	bT = mY
	bU = mY
	bV = 1726
	goto M
E:
	mX = 0
	f1 = b
	f2 = am
	f3 = mX
	f4 = al
	f5 = mX
	f6 = aX
	f7 = mX
	f8 = mX
	f9 = 1726
	goto ad
lV:
	aYu = m.Env.PyObject_SetItem(m, al, Q6, aX)
	a = m.M
	Q7 = aYu
	goto lW
lX:
	aYy = m.Env.PyObject_SetItem(m, al, Rc, Rb)
	a = m.M
	Rd = aYy
	goto lY
lZ:
	en = m.Env.PyDict_New(m)
	a = m.M
	if en == 0 {
		mO = 0
		bO = b
		bP = am
		bQ = mO
		bR = al
		bS = mO
		bT = mO
		bU = mO
		bV = 1760
		goto M
	}
	Re = m.G1
	aYz = *(*int32)(unsafe.Add(a, uint32(Re)+uint32(_consts[190])))
	aYA = *(*int32)(unsafe.Add(a, uint32(Re)+uint32(_consts[48])))
	aYB = m.Env.PyDict_SetItem(m, en, aYz, aYA)
	a = m.M
	if aYB < 0 {
		goto gt
	}
	ku = m.G1
	o0 = 0
	aYC = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[337])))
	aYD = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[106])))
	aYE = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[1])))
	aYF = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[338])))
	db = Fn7544(m, ku+839984, o0, aYC, o0, aYD, aYE, aYF)
	a = m.M
	if db == o0 {
		goto gt
	}
	aYG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(db)+76)) = en
	kv = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < kv {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = kv + 1
	if kv == 1073741823 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = kv
	if kv != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
bk:
	aYH = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aYI = m.G9
	aYJ = m.G1
	Rf = *(*int32)(unsafe.Add(a, uint32(aYJ)+uint32(_consts[339])))
	if aYH != aYI {
		goto l0
	}
	aYK = m.Env.PyDict_SetItem(m, al, Rf, db)
	a = m.M
	Rg = aYK
l1:
	Rh = 0
	if Rh <= Rg {
		goto l2
	}
	ij = 0
	A = ij
	B = al
	C = db
	D = ij
	E = Rh
	F = ij
	G = ij
	H = 1760
	I = ij
	J = ij
	goto c
gt:
	mW = 0
	f1 = b
	f2 = am
	f3 = mW
	f4 = al
	f5 = mW
	f6 = en
	f7 = mW
	f8 = mW
	f9 = 1760
	goto ad
l0:
	aYL = m.Env.PyObject_SetItem(m, al, Rf, db)
	a = m.M
	Rg = aYL
	goto l1
l2:
	Ri = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < Ri {
		goto gu
	}
	Rj = Ri + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = Rj
	if Rj != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
gu:
	eo = m.Env.PyDict_New(m)
	a = m.M
	if eo == 0 {
		goto gv
	}
	Rk = m.G1
	aYM = *(*int32)(unsafe.Add(a, uint32(Rk)+uint32(_consts[190])))
	aYN = *(*int32)(unsafe.Add(a, uint32(Rk)+uint32(_consts[113])))
	aYO = m.Env.PyDict_SetItem(m, eo, aYM, aYN)
	a = m.M
	if aYO < 0 {
		goto gw
	}
	kw = m.G1
	o1 = 0
	aYP = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[340])))
	aYQ = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[106])))
	aYR = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[1])))
	aYS = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[341])))
	fM = Fn7544(m, kw+840000, o1, aYP, o1, aYQ, aYR, aYS)
	a = m.M
	if fM == o1 {
		goto gw
	}
	aYT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fM)+76)) = eo
	kx = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < kx {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = kx + 1
	if kx == 1073741823 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = kx
	if kx != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
bl:
	Rl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Rl
	aYU = m.G1
	aYV = *(*int32)(unsafe.Add(a, uint32(aYU)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fM
	fN = Fn7547(m, aYV, b+52, -2147483647, Rl)
	a = m.M
	Rm = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < Rm {
		goto gx
	}
	Rn = Rm + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = Rn
	if Rn != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
gx:
	if fN == 0 {
		goto gv
	}
	aYW = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aYX = m.G9
	aYY = m.G1
	Ro = *(*int32)(unsafe.Add(a, uint32(aYY)+uint32(_consts[233])))
	if aYW != aYX {
		goto l3
	}
	aYZ = m.Env.PyDict_SetItem(m, al, Ro, fN)
	a = m.M
	Rp = aYZ
l4:
	Rq = 0
	if Rq <= Rp {
		goto l5
	}
	ik = 0
	A = ik
	B = al
	C = fN
	D = ik
	E = Rq
	F = ik
	G = ik
	H = 1778
	I = ik
	J = ik
	goto c
gy:
	bO = b
	bP = am
	bQ = 0
	bR = al
	bS = Ts
	bT = Tt
	bU = Tu
	bV = 1778
	goto M
gv:
	pc = 0
	Ts = pc
	Tt = pc
	Tu = pc
	goto gy
gw:
	Tr = 0
	Ts = Tr
	Tt = eo
	Tu = Tr
	goto gy
l3:
	aY0 = m.Env.PyObject_SetItem(m, al, Ro, fN)
	a = m.M
	Rp = aY0
	goto l4
l5:
	Rr = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < Rr {
		goto gz
	}
	Rs = Rr + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = Rs
	if Rs != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
gz:
	cE = m.Env.PyDict_New(m)
	a = m.M
	if cE == 0 {
		mP = 0
		bO = b
		bP = am
		bQ = mP
		bR = al
		bS = mP
		bT = mP
		bU = mP
		bV = 1787
		goto M
	}
	Rt = m.G1
	aY1 = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[342])))
	aY2 = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[75])))
	aY3 = m.Env.PyDict_SetItem(m, cE, aY1, aY2)
	a = m.M
	if aY3 < 0 {
		goto ar
	}
	Ru = m.G1
	aY4 = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[307])))
	aY5 = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[302])))
	aY6 = m.Env.PyDict_SetItem(m, cE, aY4, aY5)
	a = m.M
	if aY6 < 0 {
		goto ar
	}
	Rv = m.G1
	aY7 = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[190])))
	aY8 = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[191])))
	aY9 = m.Env.PyDict_SetItem(m, cE, aY7, aY8)
	a = m.M
	if aY9 < 0 {
		goto ar
	}
	ky = m.G1
	o2 = 0
	aZa = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[343])))
	aZb = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[106])))
	aZc = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[1])))
	aZd = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[344])))
	dc = Fn7544(m, ky+840016, o2, aZa, o2, aZb, aZc, aZd)
	a = m.M
	if dc == o2 {
		goto ar
	}
	aZe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+76)) = cE
	kz = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < kz {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = kz + 1
	if kz == 1073741823 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = kz
	if kz != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bm:
	aZf = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aZg = m.G9
	aZh = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(aZh)+uint32(_consts[345])))
	if aZf != aZg {
		goto l6
	}
	aZi = m.Env.PyDict_SetItem(m, al, Rw, dc)
	a = m.M
	Rx = aZi
l7:
	Ry = 0
	if Ry <= Rx {
		goto l8
	}
	mQ = 0
	eA = b
	eB = am
	eC = mQ
	eD = al
	eE = mQ
	eF = Ry
	eG = mQ
	eH = mQ
	eI = 1787
	eJ = dc
	goto V
ar:
	fW = 0
	A = fW
	B = al
	C = cE
	D = fW
	E = fW
	F = fW
	G = fW
	H = 1787
	I = fW
	J = fW
	goto c
l6:
	aZj = m.Env.PyObject_SetItem(m, al, Rw, dc)
	a = m.M
	Rx = aZj
	goto l7
l8:
	Rz = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < Rz {
		goto gA
	}
	RA = Rz + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = RA
	if RA != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
gA:
	cF = m.Env.PyDict_New(m)
	a = m.M
	if cF == 0 {
		mR = 0
		bO = b
		bP = am
		bQ = mR
		bR = al
		bS = mR
		bT = mR
		bU = mR
		bV = 1795
		goto M
	}
	RB = m.G1
	aZk = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[346])))
	aZl = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[347])))
	aZm = m.Env.PyDict_SetItem(m, cF, aZk, aZl)
	a = m.M
	if aZm < 0 {
		goto as
	}
	RC = m.G1
	aZn = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[307])))
	aZo = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[302])))
	aZp = m.Env.PyDict_SetItem(m, cF, aZn, aZo)
	a = m.M
	if aZp < 0 {
		goto as
	}
	RD = m.G1
	aZq = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[190])))
	aZr = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[191])))
	aZs = m.Env.PyDict_SetItem(m, cF, aZq, aZr)
	a = m.M
	if aZs < 0 {
		goto as
	}
	kA = m.G1
	o3 = 0
	aZt = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[348])))
	aZu = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[106])))
	aZv = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[1])))
	aZw = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[349])))
	dd = Fn7544(m, kA+840032, o3, aZt, o3, aZu, aZv, aZw)
	a = m.M
	if dd == o3 {
		goto as
	}
	aZx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+76)) = cF
	kB = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < kB {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = kB + 1
	if kB == 1073741823 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = kB
	if kB != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
bn:
	aZy = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aZz = m.G9
	aZA = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(aZA)+uint32(_consts[350])))
	if aZy != aZz {
		goto l9
	}
	aZB = m.Env.PyDict_SetItem(m, al, RE, dd)
	a = m.M
	RF = aZB
ma:
	RG = 0
	if RG <= RF {
		goto mb
	}
	il = 0
	A = il
	B = al
	C = dd
	D = il
	E = RG
	F = il
	G = il
	H = 1795
	I = il
	J = il
	goto c
as:
	kP = 0
	eA = b
	eB = am
	eC = kP
	eD = al
	eE = kP
	eF = kP
	eG = kP
	eH = kP
	eI = 1795
	eJ = cF
	goto V
l9:
	aZC = m.Env.PyObject_SetItem(m, al, RE, dd)
	a = m.M
	RF = aZC
	goto ma
mb:
	RH = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < RH {
		goto gB
	}
	RI = RH + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = RI
	if RI != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
gB:
	RJ = m.G1
	aZD = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[4])))
	aZE = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[328])))
	aZF = m.G8
	RK = 0
	cG = Fn7542(m, aZF, aZE, aZD, al, RK)
	a = m.M
	if cG == RK {
		goto gr
	}
	aZG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	o4 = 1725
	aZH = m.G1
	aZI = *(*int32)(unsafe.Add(a, uint32(aZH)+uint32(_consts[17])))
	ep = Fn7536(m, aZI)
	a = m.M
	if ep == 0 {
		goto gC
	}
	aZJ = m.G1
	RL = *(*int32)(unsafe.Add(a, uint32(aZJ)+uint32(_consts[351])))
	aZK = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	RM = *(*int32)(unsafe.Add(a, uint32(aZK)+72))
	if RM == 0 {
		goto mc
	}
	aZL = m.T0[RM].(func(*base.Module, int32, int32) int32)(m, ep, RL)
	a = m.M
	fO = aZL
md:
	if fO != 0 {
		goto me
	}
	mS = 0
	UV = al
	UW = cG
	UX = mS
	UY = mS
	UZ = ep
	U0 = o4
	U1 = mS
	U2 = mS
	goto hJ
gC:
	pb = 0
	UO = al
	UP = cG
	UQ = pb
	UR = o4
	US = pb
	UT = pb
	goto hI
mc:
	aZM = m.Env.PyObject_GetAttr(m, ep, RL)
	a = m.M
	fO = aZM
	goto md
me:
	RN = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < RN {
		goto gD
	}
	RO = RN + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = RO
	if RO != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
gD:
	aZN = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZN
	RP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = RP
	aZO = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(aZO)+uint32(_consts[352])))
	if fP != 0 {
		goto mf
	}
	RV = fO
mg:
	kD = 0
	A = RV
	B = al
	C = cG
	D = kD
	E = kD
	F = kD
	G = kD
	H = o4
	I = kD
	J = RP
	goto c
mh:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cG
	RW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = RW
	im = Fn7547(m, kC, b+52, -2147483647, RW)
	a = m.M
	RX = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < RX {
		goto gE
	}
	RY = RX + -1
	*(*int32)(unsafe.Add(a, uint32(kC))) = RY
	if RY != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, kC)
	a = m.M
gE:
	if im == 0 {
		goto gC
	}
	RZ = 0
	R0 = m.G1
	aZP = *(*int32)(unsafe.Add(a, uint32(R0)+uint32(_consts[1])))
	aZQ = *(*int32)(unsafe.Add(a, uint32(R0)+uint32(_consts[328])))
	aZR = m.Env.PyDict_SetItem(m, aZP, aZQ, im)
	a = m.M
	if RZ <= aZR {
		goto mi
	}
	kE = 0
	A = kE
	B = al
	C = cG
	D = kE
	E = RZ
	F = kE
	G = kE
	H = 1726
	I = im
	J = kE
	goto c
mf:
	RQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < RQ {
		goto mj
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = RQ + 1
mj:
	kC = m.Env.PyObject_Vectorcall(m, fO, b+52, int32(-2147483648), fP)
	a = m.M
	RR = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < RR {
		goto gF
	}
	RS = RR + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = RS
	if RS != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
gF:
	RT = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < RT {
		goto gG
	}
	RU = RT + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = RU
	if RU != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
gG:
	if kC != 0 {
		goto mh
	}
	RV = 0
	goto mg
mi:
	R1 = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < R1 {
		goto gH
	}
	R2 = R1 + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = R2
	if R2 != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
gH:
	R3 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < R3 {
		goto gI
	}
	R4 = R3 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = R4
	if R4 != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
gI:
	R5 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < R5 {
		goto gJ
	}
	R6 = R5 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = R6
	if R6 != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
gJ:
	de = m.Env.PyDict_New(m)
	a = m.M
	if de == 0 {
		x = 1827
		t = b
		y = 1
		goto b
	}
	R7 = m.G1
	aZS = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[353])))
	aZT = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[354])))
	aZU = m.Env.PyDict_SetItem(m, de, aZS, aZT)
	a = m.M
	if aZU < 0 {
		goto bo
	}
	R8 = m.G1
	aZV = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[190])))
	aZW = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[157])))
	aZX = m.Env.PyDict_SetItem(m, de, aZV, aZW)
	a = m.M
	if aZX < 0 {
		goto bo
	}
	kF = m.G1
	o5 = 0
	aZY = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[355])))
	aZZ = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[106])))
	aZ0 = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[1])))
	aZ1 = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[356])))
	eq = Fn7544(m, kF+840048, o5, aZY, o5, aZZ, aZ0, aZ1)
	a = m.M
	if eq == o5 {
		goto bo
	}
	aZ2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eq)+76)) = de
	kG = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < kG {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = kG + 1
	if kG == 1073741823 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = kG
	if kG != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bp:
	R9 = 0
	Sa = m.G1
	aZ3 = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[1])))
	aZ4 = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[355])))
	aZ5 = m.Env.PyDict_SetItem(m, aZ3, aZ4, eq)
	a = m.M
	if R9 <= aZ5 {
		goto mk
	}
	fQ = 0
	A = fQ
	B = fQ
	C = eq
	D = fQ
	E = R9
	F = fQ
	G = fQ
	H = 1827
	I = fQ
	J = fQ
	goto c
bo:
	mV = 0
	bO = b
	bP = am
	bQ = mV
	bR = de
	bS = mV
	bT = mV
	bU = mV
	bV = 1827
	goto M
mk:
	Sb = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < Sb {
		goto gK
	}
	Sc = Sb + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = Sc
	if Sc != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
gK:
	Sd = 1841
	aZ6 = m.G1
	aZ7 = *(*int32)(unsafe.Add(a, uint32(aZ6)+uint32(_consts[37])))
	kH = Fn7536(m, aZ7)
	a = m.M
	if kH == 0 {
		x = Sd
		t = b
		y = 1
		goto b
	}
	Se = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Se
	aZ8 = m.G1
	aZ9 = *(*int32)(unsafe.Add(a, uint32(aZ8)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ9
	in = Fn7547(m, kH, b+52, -2147483647, Se)
	a = m.M
	Sf = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < Sf {
		goto gL
	}
	Sg = Sf + -1
	*(*int32)(unsafe.Add(a, uint32(kH))) = Sg
	if Sg != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, kH)
	a = m.M
gL:
	if in == 0 {
		x = Sd
		t = b
		y = 1
		goto b
	}
	Sh = 0
	Si = m.G1
	a0a = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[1])))
	a0b = *(*int32)(unsafe.Add(a, uint32(Si)+uint32(_consts[357])))
	a0c = m.Env.PyDict_SetItem(m, a0a, a0b, in)
	a = m.M
	if !(Sh <= a0c) {
		fR = 0
		A = fR
		B = fR
		C = in
		D = fR
		E = Sh
		F = fR
		G = fR
		H = 1841
		I = fR
		J = fR
		goto c
	}
	Sj = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < Sj {
		goto gM
	}
	Sk = Sj + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = Sk
	if Sk != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
gM:
	a0d = m.G1
	a0e = *(*int32)(unsafe.Add(a, uint32(a0d)+uint32(_consts[39])))
	io = Fn7536(m, a0e)
	a = m.M
	if io == 0 {
		goto gN
	}
	df = m.Env.PyDict_New(m)
	a = m.M
	if df != 0 {
		goto ml
	}
	o6 = 0
	To = o6
	Tp = o6
	Tq = o6
mm:
	bO = b
	bP = am
	bQ = 0
	bR = io
	bS = To
	bT = Tp
	bU = Tq
	bV = 1844
	goto M
gN:
	x = 1844
	t = b
	y = 1
	goto b
ml:
	Sl = m.G1
	a0f = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[358])))
	a0g = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[357])))
	a0h = m.Env.PyDict_SetItem(m, df, a0f, a0g)
	a = m.M
	if a0h < 0 {
		goto bq
	}
	Sm = m.G1
	a0i = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[190])))
	a0j = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[357])))
	a0k = m.Env.PyDict_SetItem(m, df, a0i, a0j)
	a = m.M
	if a0k < 0 {
		goto bq
	}
	kI = m.G1
	o7 = 0
	a0l = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[359])))
	a0m = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[106])))
	a0n = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[1])))
	a0o = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[360])))
	fS = Fn7544(m, kI+840064, o7, a0l, o7, a0m, a0n, a0o)
	a = m.M
	if fS == o7 {
		goto bq
	}
	a0p = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+76)) = df
	kJ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < kJ {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = kJ + 1
	if kJ == 1073741823 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = kJ
	if kJ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
br:
	Sn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Sn
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fS
	ip = Fn7547(m, io, b+52, -2147483647, Sn)
	a = m.M
	So = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < So {
		goto gO
	}
	Sp = So + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = Sp
	if Sp != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
gO:
	Sq = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < Sq {
		goto gP
	}
	Sr = Sq + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = Sr
	if Sr != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
gP:
	if ip == 0 {
		goto gN
	}
	Ss = 0
	St = m.G1
	a0q = *(*int32)(unsafe.Add(a, uint32(St)+uint32(_consts[1])))
	a0r = *(*int32)(unsafe.Add(a, uint32(St)+uint32(_consts[359])))
	a0s = m.Env.PyDict_SetItem(m, a0q, a0r, ip)
	a = m.M
	if Ss <= a0s {
		goto mn
	}
	fT = 0
	A = fT
	B = fT
	C = ip
	D = fT
	E = Ss
	F = fT
	G = fT
	H = 1844
	I = fT
	J = fT
	goto c
bq:
	Tn = 0
	To = Tn
	Tp = df
	Tq = Tn
	goto mm
mn:
	Su = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < Su {
		goto gQ
	}
	Sv = Su + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = Sv
	if Sv != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
gQ:
	a0t = m.G1
	a0u = *(*int32)(unsafe.Add(a, uint32(a0t)+uint32(_consts[39])))
	er = Fn7536(m, a0u)
	a = m.M
	if er == 0 {
		goto gR
	}
	aY = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	if aY != 0 {
		goto mo
	}
	dg = er
	dh = 1848
	goto Q
gR:
	x = 1848
	t = b
	y = 1
	goto b
mo:
	Sw = m.G1
	a0v = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[112])))
	a0w = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[113])))
	a0x = m.Env.PyDict_SetItem(m, aY, a0v, a0w)
	a = m.M
	if a0x < 0 {
		goto H
	}
	Sx = m.G1
	a0y = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[114])))
	a0z = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[115])))
	a0A = m.Env.PyDict_SetItem(m, aY, a0y, a0z)
	a = m.M
	if a0A < 0 {
		goto H
	}
	Sy = m.G1
	a0B = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[127])))
	a0C = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[128])))
	a0D = m.Env.PyDict_SetItem(m, aY, a0B, a0C)
	a = m.M
	if a0D < 0 {
		goto H
	}
	Sz = m.G1
	a0E = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[119])))
	a0F = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[113])))
	a0G = m.Env.PyDict_SetItem(m, aY, a0E, a0F)
	a = m.M
	if a0G < 0 {
		goto H
	}
	SA = m.G1
	a0H = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[120])))
	a0I = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[335])))
	a0J = m.Env.PyDict_SetItem(m, aY, a0H, a0I)
	a = m.M
	if a0J < 0 {
		goto H
	}
	SB = m.G1
	a0K = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[122])))
	a0L = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[113])))
	a0M = m.Env.PyDict_SetItem(m, aY, a0K, a0L)
	a = m.M
	if a0M < 0 {
		goto H
	}
	SC = m.G1
	a0N = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[52])))
	a0O = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[151])))
	a0P = m.Env.PyDict_SetItem(m, aY, a0N, a0O)
	a = m.M
	if a0P < 0 {
		goto H
	}
	SD = m.G1
	a0Q = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[123])))
	a0R = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[124])))
	a0S = m.Env.PyDict_SetItem(m, aY, a0Q, a0R)
	a = m.M
	if a0S < 0 {
		goto H
	}
	SE = m.G1
	a0T = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[152])))
	a0U = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[153])))
	a0V = m.Env.PyDict_SetItem(m, aY, a0T, a0U)
	a = m.M
	if a0V < 0 {
		goto H
	}
	SF = m.G1
	a0W = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[156])))
	a0X = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[157])))
	a0Y = m.Env.PyDict_SetItem(m, aY, a0W, a0X)
	a = m.M
	if a0Y < 0 {
		goto H
	}
	SG = m.G1
	a0Z = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[334])))
	a00 = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[33])))
	a01 = m.Env.PyDict_SetItem(m, aY, a0Z, a00)
	a = m.M
	if a01 < 0 {
		goto H
	}
	SH = m.G1
	a02 = *(*int32)(unsafe.Add(a, uint32(SH)+uint32(_consts[190])))
	a03 = *(*int32)(unsafe.Add(a, uint32(SH)+uint32(_consts[361])))
	a04 = m.Env.PyDict_SetItem(m, aY, a02, a03)
	a = m.M
	if a04 < 0 {
		goto H
	}
	kK = m.G1
	o8 = 0
	a05 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[359])))
	a06 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[106])))
	a07 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[1])))
	a08 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[362])))
	b4 = Fn7544(m, kK+840080, o8, a05, o8, a06, a07, a08)
	a = m.M
	if b4 == o8 {
		goto H
	}
	a09 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	a1a = m.G1
	a1b = *(*int32)(unsafe.Add(a, uint32(a1a)+uint32(_consts[199])))
	SI = m.Env.PyObject_CallObject(m, a1b, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+56)) = SI
	if SI != 0 {
		goto mp
	}
	o9 = 0
	Tj = o9
	Tk = o9
	Tl = b4
	Tm = o9
mq:
	eA = b
	eB = am
	eC = 0
	eD = Tj
	eE = Tk
	eF = er
	eG = Tl
	eH = Tm
	eI = 1848
	eJ = aY
	goto V
H:
	mU = 0
	Tj = mU
	Tk = mU
	Tl = mU
	Tm = mU
	goto mq
mp:
	a1c = m.G1
	a1d = *(*int32)(unsafe.Add(a, uint32(a1c)+uint32(_consts[46])))
	SJ = Fn7536(m, a1d)
	a = m.M
	if SJ == 0 {
		mT = 0
		eA = b
		eB = am
		eC = mT
		eD = mT
		eE = mT
		eF = er
		eG = b4
		eH = mT
		eI = 1861
		eJ = aY
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b4)+76)) = aY
	a1e = *(*int32)(unsafe.Add(a, uint32(b4)+56))
	*(*int32)(unsafe.Add(a, uint32(a1e)+8)) = SJ
	a1f = m.G2
	*(*int32)(unsafe.Add(a, uint32(b4)+72)) = a1f + 4067
	kL = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kL {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = kL + 1
	if kL == 1073741823 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = kL
	if kL != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bs:
	SK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	iq = Fn7547(m, er, b+52, -2147483647, SK)
	a = m.M
	SL = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < SL {
		goto gS
	}
	SM = SL + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = SM
	if SM != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
gS:
	SN = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < SN {
		goto gT
	}
	SO = SN + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = SO
	if SO != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
gT:
	if iq == 0 {
		goto gR
	}
	SP = 0
	SQ = m.G1
	a1g = *(*int32)(unsafe.Add(a, uint32(SQ)+uint32(_consts[1])))
	a1h = *(*int32)(unsafe.Add(a, uint32(SQ)+uint32(_consts[359])))
	a1i = m.Env.PyDict_SetItem(m, a1g, a1h, iq)
	a = m.M
	if !(SP <= a1i) {
		fU = 0
		A = fU
		B = fU
		C = iq
		D = fU
		E = SP
		F = fU
		G = fU
		H = 1848
		I = fU
		J = fU
		goto c
	}
	SR = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < SR {
		goto gU
	}
	SS = SR + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = SS
	if SS != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
gU:
	aR = m.Env.X_PyDict_NewPresized(m, int32(13))
	a = m.M
	if aR == 0 {
		x = 1865
		t = b
		y = 1
		goto b
	}
	ST = m.G1
	a1j = *(*int32)(unsafe.Add(a, uint32(ST)+uint32(_consts[358])))
	a1k = *(*int32)(unsafe.Add(a, uint32(ST)+uint32(_consts[363])))
	a1l = m.Env.PyDict_SetItem(m, aR, a1j, a1k)
	a = m.M
	if a1l < 0 {
		goto I
	}
	SU = m.G1
	a1m = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[112])))
	a1n = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[113])))
	a1o = m.Env.PyDict_SetItem(m, aR, a1m, a1n)
	a = m.M
	if a1o < 0 {
		goto I
	}
	SV = m.G1
	a1p = *(*int32)(unsafe.Add(a, uint32(SV)+uint32(_consts[114])))
	a1q = *(*int32)(unsafe.Add(a, uint32(SV)+uint32(_consts[115])))
	a1r = m.Env.PyDict_SetItem(m, aR, a1p, a1q)
	a = m.M
	if a1r < 0 {
		goto I
	}
	SW = m.G1
	a1s = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[127])))
	a1t = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[128])))
	a1u = m.Env.PyDict_SetItem(m, aR, a1s, a1t)
	a = m.M
	if a1u < 0 {
		goto I
	}
	SX = m.G1
	a1v = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[119])))
	a1w = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[113])))
	a1x = m.Env.PyDict_SetItem(m, aR, a1v, a1w)
	a = m.M
	if a1x < 0 {
		goto I
	}
	SY = m.G1
	a1y = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[120])))
	a1z = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[335])))
	a1A = m.Env.PyDict_SetItem(m, aR, a1y, a1z)
	a = m.M
	if a1A < 0 {
		goto I
	}
	SZ = m.G1
	a1B = *(*int32)(unsafe.Add(a, uint32(SZ)+uint32(_consts[122])))
	a1C = *(*int32)(unsafe.Add(a, uint32(SZ)+uint32(_consts[113])))
	a1D = m.Env.PyDict_SetItem(m, aR, a1B, a1C)
	a = m.M
	if a1D < 0 {
		goto I
	}
	S0 = m.G1
	a1E = *(*int32)(unsafe.Add(a, uint32(S0)+uint32(_consts[52])))
	a1F = *(*int32)(unsafe.Add(a, uint32(S0)+uint32(_consts[151])))
	a1G = m.Env.PyDict_SetItem(m, aR, a1E, a1F)
	a = m.M
	if a1G < 0 {
		goto I
	}
	S1 = m.G1
	a1H = *(*int32)(unsafe.Add(a, uint32(S1)+uint32(_consts[123])))
	a1I = *(*int32)(unsafe.Add(a, uint32(S1)+uint32(_consts[124])))
	a1J = m.Env.PyDict_SetItem(m, aR, a1H, a1I)
	a = m.M
	if a1J < 0 {
		goto I
	}
	S2 = m.G1
	a1K = *(*int32)(unsafe.Add(a, uint32(S2)+uint32(_consts[152])))
	a1L = *(*int32)(unsafe.Add(a, uint32(S2)+uint32(_consts[153])))
	a1M = m.Env.PyDict_SetItem(m, aR, a1K, a1L)
	a = m.M
	if a1M < 0 {
		goto I
	}
	S3 = m.G1
	a1N = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[156])))
	a1O = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[126])))
	a1P = m.Env.PyDict_SetItem(m, aR, a1N, a1O)
	a = m.M
	if a1P < 0 {
		goto I
	}
	S4 = m.G1
	a1Q = *(*int32)(unsafe.Add(a, uint32(S4)+uint32(_consts[334])))
	a1R = *(*int32)(unsafe.Add(a, uint32(S4)+uint32(_consts[33])))
	a1S = m.Env.PyDict_SetItem(m, aR, a1Q, a1R)
	a = m.M
	if a1S < 0 {
		goto I
	}
	S5 = m.G1
	a1T = *(*int32)(unsafe.Add(a, uint32(S5)+uint32(_consts[190])))
	a1U = *(*int32)(unsafe.Add(a, uint32(S5)+uint32(_consts[364])))
	a1V = m.Env.PyDict_SetItem(m, aR, a1T, a1U)
	a = m.M
	if a1V < 0 {
		goto I
	}
	kM = m.G1
	S6 = 0
	a1W = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[359])))
	a1X = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[106])))
	a1Y = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[1])))
	a1Z = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[365])))
	bE = Fn7544(m, kM+840096, S6, a1W, S6, a1X, a1Y, a1Z)
	a = m.M
	if bE != 0 {
		goto mr
	}
	pa = 0
	S9 = pa
	Ta = pa
	Tb = pa
ms:
	kN = 0
	A = kN
	B = kN
	C = aR
	D = kN
	E = S9
	F = kN
	G = kN
	H = 1865
	I = Ta
	J = Tb
	goto c
I:
	es = 0
	A = es
	B = es
	C = aR
	D = es
	E = es
	F = es
	G = es
	H = 1865
	I = es
	J = es
	goto c
mt:
	a13 = m.G1
	a14 = *(*int32)(unsafe.Add(a, uint32(a13)+uint32(_consts[46])))
	Tc = Fn7536(m, a14)
	a = m.M
	if Tc != 0 {
		goto mu
	}
	fV = 0
	A = fV
	B = fV
	C = aR
	D = fV
	E = bE
	F = fV
	G = fV
	H = 1879
	I = fV
	J = fV
	goto c
mr:
	a10 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	a11 = m.G1
	a12 = *(*int32)(unsafe.Add(a, uint32(a11)+uint32(_consts[199])))
	S7 = m.Env.PyObject_CallObject(m, a12, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+56)) = S7
	if S7 != 0 {
		goto mt
	}
	S8 = 0
	S9 = bE
	Ta = S8
	Tb = S8
	goto ms
mu:
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = aR
	a15 = *(*int32)(unsafe.Add(a, uint32(bE)+56))
	*(*int32)(unsafe.Add(a, uint32(a15)+8)) = Tc
	a16 = m.G2
	*(*int32)(unsafe.Add(a, uint32(bE)+72)) = a16 + 4068
	kO = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < kO {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = kO + 1
	if kO == 1073741823 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = kO
	if kO != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bt:
	Td = m.G1
	a17 = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[1])))
	a18 = *(*int32)(unsafe.Add(a, uint32(Td)+uint32(_consts[359])))
	a19 = m.Env.PyDict_SetItem(m, a17, a18, bE)
	a = m.M
	if !(0 <= a19) {
		dg = bE
		dh = 1865
		goto Q
	}
	Te = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Te {
		goto gV
	}
	Tf = Te + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = Tf
	if Tf != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
gV:
	ir = m.Env.PyDict_New(m)
	a = m.M
	if ir == 0 {
		goto y
	}
	Tg = m.G1
	a2a = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[1])))
	a2b = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[366])))
	a2c = m.Env.PyDict_SetItem(m, a2a, a2b, ir)
	a = m.M
	if !(0 <= a2c) {
		dg = ir
		dh = 1
		goto Q
	}
	Th = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < Th {
		dl = b
		goto N
	}
	Ti = Th + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = Ti
	if Ti != 0 {
		dl = b
		goto N
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
	dl = b
	goto N
g8:
	a2k = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2k != 0 {
		dl = t
		goto N
	}
	a2l = m.G1
	a2m = m.G3
	a2n = *(*int32)(unsafe.Add(a, uint32(a2m)))
	m.Env.PyErr_SetString(m, a2n, a2l+26518)
	a = m.M
	dl = t
	goto N
g6:
	V0 = 0
	goto g7
}
