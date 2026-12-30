//go:build !arm64 && !amd64

package p7

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p6"
	"unsafe"
)

func Fn8255(m *base.Module, l0 int32) int32 {
	a := m.M
	var V0, b, V1, pW, V2, V3, V4, pX, pY, l9, ma, pZ, p0, p1, p2, p3 int32
	var p4, nm, V5, V6, V7, V8, nn, p5, no, p6, V9, p7, np, Wa, nq, Wb int32
	var p8, nr, p9, qa, ns, qb, qc, nt, bz, iE, qd, qe, nu, Wc, Wd, gc int32
	var mb, eK, We, Wf, qf, qg, Wg, qh, qi, nv, iF, Wh, Wi, nw, mc, nx int32
	var ny, md, me, nz, nA, mf, nB, Wj, Wk, qj, qk, mg, Wl, mh, ql, qm int32
	var Wm, qn, qo, nC, mi, qp, Wn, qq, qr, nD, nE, qs, qt, qu, qv, qw int32
	var nF, gd, Wo, Wp, Wq, qx, ge, Wr, qy, Ws, qz, Wt, qA, Wu, qB, Wv int32
	var qC, Ww, Wx, qD, iG, qE, qF, qG, qH, Wy, Wz, qI, WA, WB, nG, WC int32
	var qJ, WD, WE, WF, nH, WG, WH, WI, WJ, nI, WK, WL, qK, WM, WN, WO int32
	var WP, WQ, WR, WS, WT, WU, WV, WW, WX, WY, WZ, am, W0, W1, W2, mj int32
	var gf, qL, qM, W3, W4, W5, qN, qO, iH, W6, W7, gg, qP, W8, W9, Xa int32
	var qQ, qR, iI, Xb, Xc, gh, qS, Xd, Xe, Xf, qT, qU, iJ, Xg, Xh, gi int32
	var qV, Xi, Xj, Xk, qW, qX, nJ, Xl, Xm, nK, Xn, ch, qY, qZ, mk, q0 int32
	var gj, q1, Xo, Xp, Xq, q2, q3, gk, Xr, Xs, Xt, dm, q4, q5, q6, q7 int32
	var Xu, q8, nL, eL, Xv, q9, gl, Xw, Xx, Xy, dn, ra, rb, rc, rd, re int32
	var Xz, nM, XA, eM, XB, XC, gm, rf, XD, XE, XF, do, rg, rh, ri, rj int32
	var rk, XG, nN, XH, eN, XI, rl, gn, XJ, XK, XL, dp, rm, rn, ro, rp int32
	var rq, XM, nO, XN, eO, XO, rr, gp, XP, XQ, XR, dq, rs, rt, ru, rv int32
	var ci, XS, XT, XU, XV, XW, XX, XY, XZ, X0, X1, rw, gq, cO, X2, X3 int32
	var X4, X5, X6, X7, X8, X9, Ya, nP, rx, gr, Yb, Yc, Yd, ry, rz, rA int32
	var rB, rC, rD, Ye, nQ, Yf, eP, Yg, rE, gs, Yh, Yi, Yj, dr, rF, rG int32
	var rH, rI, iK, Yk, Yl, gt, rJ, Ym, Yn, Yo, rK, rL, iL, Yp, Yq, gu int32
	var rM, Yr, Ys, Yt, rN, rO, nR, Yu, Yv, nS, Yw, cj, rP, rQ, ml, rR int32
	var gv, rS, Yx, Yy, Yz, rT, rU, gw, YA, YB, YC, ds, rV, rW, rX, rY int32
	var gx, YD, YE, YF, YG, YH, nT, YI, a1, iM, rZ, r0, r1, r2, ck, r3 int32
	var gy, r4, YJ, YK, YL, r5, r6, gz, r7, YM, YN, YO, r8, r9, gA, sa int32
	var YP, YQ, YR, sb, sc, gB, sd, YS, YT, YU, se, sf, gC, YV, YW, YX int32
	var dt, sg, sh, si, sj, sk, YY, nU, YZ, eQ, Y0, sl, gD, Y1, Y2, Y3 int32
	var du, sm, sn, so, sp, gE, Y4, Y5, Y6, Y7, Y8, nV, Y9, a2, iN, sq int32
	var sr, ss, st, cl, su, gF, sv, Za, Zb, Zc, sw, sx, gG, sy, Zd, Ze int32
	var Zf, sz, sA, gH, sB, Zg, Zh, Zi, sC, sD, gI, sE, Zj, Zk, Zl, sF int32
	var sG, gJ, Zm, Zn, Zo, dv, sH, sI, sJ, sK, nW, Zp, Zq, sL, Zr, eR int32
	var sM, Zs, sN, gK, Zt, Zu, Zv, dw, sO, sP, sQ, sR, dx, Zw, Zx, Zy int32
	var Zz, ZA, ZB, ZC, ZD, gL, gM, ZE, ZF, ZG, ZH, ZI, ZJ, nX, sS, gN int32
	var ZK, ZL, ZM, sT, sU, sV, sW, sX, mm, ZN, ZO, ZP, ZQ, cm, sY, sZ int32
	var mn, s0, gO, s1, ZR, ZS, ZT, s2, s3, gP, ZU, ZV, ZW, dy, s4, s5 int32
	var s6, s7, mo, ZX, ZY, ZZ, bA, nY, s8, s9, gQ, ta, gR, tb, Z0, Z1 int32
	var Z2, tc, td, gS, te, Z3, Z4, Z5, tf, tg, gT, Z6, Z7, Z8, dz, th int32
	var ti, tj, tk, nZ, Z9, aaa, tl, aab, eS, tm, aac, tn, gU, aad, aae, aaf int32
	var dA, to, tp, tq, tr, mp, aag, aah, aai, aaj, cn, ts, tt, mq, tu, gV int32
	var tv, aak, aal, aam, tw, tx, gW, aan, aao, aap, dB, ty, tz, tA, tB, n0 int32
	var aaq, aar, tC, aas, eT, tD, aat, tE, gX, aau, aav, aaw, dC, tF, tG, tH int32
	var tI, n1, aax, aay, tJ, aaz, eU, tK, aaA, tL, gY, aaB, aaC, aaD, dD, tM int32
	var tN, tO, tP, aaE, aaF, co, aaG, aaH, aaI, aaJ, tQ, tR, tS, tT, tU, n2 int32
	var aaK, aaL, tV, aaM, eV, tW, aaN, tX, gZ, aaO, aaP, aaQ, dE, tY, tZ, t0 int32
	var t1, n3, aaR, aaS, t2, aaT, eW, t3, aaU, t4, g0, aaV, aaW, aaX, dF, t5 int32
	var t6, t7, t8, n4, aaY, aaZ, aa0, aa1, aa2, aa3, g1, n5, t9, aa4, aa5, aa6 int32
	var ua, ub, aa7, aa8, dG, aa9, uc, aba, ud, abb, abc, eX, ue, uf, ug, abd int32
	var abe, abf, uh, ui, uj, g2, abg, abh, g3, uk, abi, abj, abk, ul, um, abl int32
	var abm, dH, abn, un, abo, uo, abp, abq, dI, up, uq, ur, abr, abs, g4, g5 int32
	var eY, us, ut, uu, uv, uw, ux, abt, abu, abv, uy, uz, abw, abx, g6, uA int32
	var uB, aby, abz, abA, uC, uD, uE, abB, abC, g7, a7, uF, uG, uH, L, uI int32
	var uJ, ai, N, uK, abD, abE, abF, abG, Q, n6, uL, abH, abI, P, abJ, abK int32
	var uM, uN, w, uO, abL, abM, abN, uP, abO, abP, abQ, uQ, abR, abS, abT, uR int32
	var abU, abV, abW, uS, abX, abY, abZ, uT, ab0, ab1, ab2, uU, ab3, ab4, ab5, uV int32
	var ab6, ab7, ab8, uW, ab9, aca, acb, uX, acc, acd, ace, uY, acf, acg, ach, uZ int32
	var aci, acj, ack, u0, acl, acm, acn, u1, aco, acp, acq, u2, acr, acs, act, u3 int32
	var acu, acv, acw, u4, acx, acy, acz, u5, acA, acB, acC, u6, acD, acE, acF, u7 int32
	var acG, acH, acI, u8, acJ, acK, acL, u9, acM, acN, acO, va, acP, acQ, acR, vb int32
	var acS, acT, acU, vc, acV, acW, acX, vd, acY, acZ, ac0, ve, ac1, ac2, ac3, vf int32
	var ac4, ac5, ac6, vg, ac7, ac8, ac9, vh, ada, adb, adc, vi, add, ade, adf, vj int32
	var adg, adh, adi, vk, adj, adk, adl, vl, adm, adn, ado, vm, adp, adq, adr, vn int32
	var ads, adt, adu, adv, adw, adx, vo, ady, adz, vp, vq, vr, adA, adB, eZ, adC int32
	var vs, adD, adE, adF, iO, vt, vu, vv, vw, vx, vy, vz, vA, vB, vC, adG int32
	var adH, g8, vD, a3, vE, vF, vG, a9, e0, vH, vI, bu, g9, n7, dJ, adI int32
	var adJ, adK, adL, bW, vJ, vK, adM, bx, ha, adN, adO, vL, vM, cp, vN, adP int32
	var adQ, adR, vO, adS, adT, adU, vP, adV, adW, adX, adY, adZ, ad0, vQ, ad1, ad2 int32
	var vR, vS, vT, ad3, ad4, vU, e1, ad5, vV, ad6, ad7, ad8, iP, vW, vX, vY int32
	var vZ, v0, v1, v2, v3, v4, v5, ad9, aea, dK, aeb, v6, aec, v7, aed, aee int32
	var e2, v8, v9, wa, wb, ba, hb, wc, wd, we, d, e3, wf, wg, wh, e int32
	var wi, wj, wk, wl, mr, n8, wm, aef, aeg, c, iQ, aeh, aei, wn, wo, aC int32
	var n9, wp, aej, aek, ael, wq, aem, aen, aeo, wr, aep, aeq, aer, ws, aes, aet int32
	var aeu, wt, aev, aew, aex, wu, aey, aez, aeA, wv, aeB, aeC, aeD, ww, aeE, aeF int32
	var aeG, wx, aeH, aeI, aeJ, wy, aeK, aeL, aeM, wz, aeN, aeO, aeP, wA, aeQ, aeR int32
	var aeS, wB, aeT, aeU, aeV, wC, aeW, aeX, aeY, wD, aeZ, ae0, ae1, wE, ae2, ae3 int32
	var ae4, wF, ae5, ae6, ae7, wG, ae8, ae9, afa, wH, afb, afc, afd, wI, afe, aff int32
	var afg, wJ, afh, afi, afj, wK, afk, afl, afm, wL, afn, afo, afp, wM, afq, afr int32
	var afs, aft, afu, afv, wN, afw, afx, wO, wP, wQ, afy, afz, wR, wS, wT, afA int32
	var afB, wU, iR, wV, K, afC, afD, dL, afE, wW, afF, wX, afG, afH, e4, ms int32
	var wY, wZ, afI, afJ, afK, iS, w0, w1, afL, afM, dM, afN, w2, afO, w3, afP int32
	var afQ, e5, iT, w4, w5, afR, afS, afT, iU, w6, w7, afU, afV, dN, afW, w8 int32
	var afX, w9, afY, afZ, e6, iV, xa, xb, af0, af1, af2, iW, xc, xd, af3, af4 int32
	var dO, af5, xe, af6, xf, af7, af8, e7, iX, xg, xh, af9, aga, agb, iY, xi int32
	var xj, agc, agd, dP, age, xk, agf, xl, agg, agh, e8, iZ, xm, xn, agi, agj int32
	var agk, i0, xo, xp, agl, agm, dQ, agn, xq, ago, xr, agp, agq, e9, i1, xs int32
	var xt, agr, ags, agt, i2, xu, xv, agu, agv, dR, agw, xw, agx, xx, agy, agz int32
	var fa, i3, xy, xz, agA, agB, agC, i4, xA, xB, agD, agE, dS, agF, xC, agG int32
	var xD, agH, agI, fb, i5, xE, xF, agJ, agK, agL, i6, xG, xH, agM, agN, agO int32
	var agP, agQ, agR, dT, agS, xI, agT, xJ, agU, agV, fc, i7, xK, xL, agW, agX int32
	var agY, i8, xM, xN, agZ, ag0, ag1, ag2, ag3, ag4, ag5, ag6, ag7, ag8, ag9, aha int32
	var ahb, ahc, ahd, ahe, ahf, ahg, dU, ahh, xO, ahi, xP, ahj, ahk, fd, i9, xQ int32
	var xR, ahl, ahm, ahn, ja, xS, xT, aho, ahp, ahq, xU, ahr, ahs, xV, xW, xX int32
	var xY, au, u, oa, xZ, aht, ahu, ahv, x0, ahw, ahx, ahy, x1, ahz, ahA, ahB int32
	var x2, ahC, ahD, ahE, x3, ahF, ahG, ahH, x4, ahI, ahJ, ahK, x5, ahL, ahM, ahN int32
	var x6, ahO, ahP, ahQ, x7, ahR, ahS, ahT, x8, ahU, ahV, ahW, x9, ahX, ahY, ahZ int32
	var ya, ah0, ah1, ah2, yb, ah3, ah4, ah5, yc, ah6, ah7, ah8, yd, ah9, aia, aib int32
	var ye, aic, aid, aie, yf, aif, aig, aih, yg, aii, aij, aik, yh, ail, aim, ain int32
	var yi, aio, aip, aiq, yj, air, ais, ait, yk, aiu, aiv, aiw, yl, aix, aiy, aiz int32
	var ym, aiA, aiB, aiC, yn, aiD, aiE, aiF, yo, aiG, aiH, aiI, yp, aiJ, aiK, aiL int32
	var yq, aiM, aiN, aiO, yr, aiP, aiQ, aiR, ys, aiS, aiT, aiU, yt, aiV, aiW, aiX int32
	var yu, aiY, aiZ, ai0, yv, ai1, ai2, ai3, yw, ai4, ai5, ai6, yx, ai7, ai8, ai9 int32
	var yy, aja, ajb, ajc, yz, ajd, aje, ajf, yA, ajg, ajh, aji, yB, ajj, ajk, ajl int32
	var jb, ob, ajm, ajn, ajo, ajp, O, ajq, oc, ajr, ajs, yC, mt, ajt, aju, yD int32
	var ajv, ajw, ajx, yE, ajy, ajz, ajA, yF, ajB, ajC, ajD, yG, ajE, ajF, ajG, yH int32
	var ajH, ajI, ajJ, yI, ajK, ajL, ajM, yJ, ajN, ajO, ajP, yK, ajQ, ajR, ajS, yL int32
	var ajT, ajU, ajV, yM, ajW, ajX, ajY, yN, ajZ, aj0, aj1, yO, aj2, aj3, aj4, yP int32
	var aj5, aj6, aj7, yQ, aj8, aj9, aka, yR, akb, akc, akd, yS, ake, akf, akg, yT int32
	var akh, aki, akj, yU, akk, akl, akm, yV, akn, ako, akp, yW, akq, akr, aks, yX int32
	var akt, aku, akv, yY, akw, akx, aky, yZ, akz, akA, akB, y0, akC, akD, akE, y1 int32
	var akF, akG, akH, y2, akI, akJ, akK, y3, akL, akM, akN, y4, akO, akP, akQ, y5 int32
	var akR, akS, akT, y6, akU, akV, akW, y7, akX, akY, akZ, y8, ak0, ak1, ak2, y9 int32
	var ak3, ak4, ak5, za, ak6, ak7, ak8, zb, ak9, ala, alb, zc, alc, ald, ale, zd int32
	var alf, alg, jc, alh, ali, alj, ze, alk, all, zf, hc, zg, zh, dV, bw, zi int32
	var alm, aln, alo, zj, alp, alq, alr, zk, als, alt, alu, jd, alv, zl, alw, alx int32
	var aly, bX, alz, od, alA, alB, zm, zn, alC, alD, zo, zp, alE, alF, je, zq int32
	var alG, alH, fe, zr, zs, alI, alJ, alK, zt, alL, alM, zu, hd, zv, zw, jf int32
	var cq, zx, alN, alO, alP, zy, alQ, alR, alS, zz, alT, alU, alV, jg, alW, zA int32
	var alX, alY, alZ, bY, al0, al1, al2, zB, zC, al3, al4, dW, al5, zD, al6, zE int32
	var al7, al8, oe, of, zF, zG, al9, ama, jh, zH, amb, amc, ff, zI, zJ, amd int32
	var ame, amf, zK, amg, amh, zL, he, zM, zN, ji, bB, zO, ami, amj, amk, zP int32
	var aml, amm, amn, zQ, amo, amp, amq, zR, amr, ams, amt, jj, amu, zS, amv, amw int32
	var amx, bZ, amy, amz, amA, zT, zU, amB, amC, dX, amD, zV, amE, zW, amF, amG int32
	var og, mu, zX, zY, amH, amI, jk, zZ, amJ, amK, fg, z0, z1, amL, amM, amN int32
	var z2, amO, amP, z3, hf, z4, z5, mv, cr, z6, amQ, amR, amS, z7, amT, amU int32
	var amV, z8, amW, amX, amY, jl, amZ, z9, am0, am1, am2, dY, am3, jm, fh, oh int32
	var Aa, Ab, am4, am5, am6, Ac, am7, am8, Ad, hg, Ae, Af, jn, am9, ana, dZ int32
	var anb, Ag, anc, Ah, and, ane, fi, Ai, Aj, Ak, oi, anf, Al, ang, fj, Am int32
	var d0, An, Ao, Ap, Aq, Ar, cs, mw, As, anh, ani, anj, At, ank, anl, anm int32
	var Au, ann, ano, anp, jo, anq, Av, anr, ans, ant, fk, anu, jp, Aw, anv, anw int32
	var jq, Ax, Ay, Az, fl, AA, AB, AC, AD, anx, anz, anA, AE, anB, anC, AF int32
	var hh, AG, AH, mx, cP, AI, anD, anE, anF, AJ, anG, anH, anI, jr, anJ, AK int32
	var anK, anL, anM, fm, anN, js, AL, anO, anP, fn, AM, AN, anQ, anR, anS, AO int32
	var anT, anU, AP, hi, AQ, AR, my, cQ, AS, anV, anW, anX, AT, anY, anZ, an0 int32
	var jt, an1, AU, an2, an3, an4, fo, an5, ju, AV, an6, an7, fp, AW, AX, an8 int32
	var an9, aoa, AY, aob, aoc, AZ, hj, A0, A1, mz, d1, A2, aod, aoe, aof, jv int32
	var oj, aog, aoh, aoi, aoj, fq, aok, jw, A3, aol, aom, fr, A4, A5, aon, aoo int32
	var aop, A6, aoq, aor, A7, hk, A8, A9, mA, d2, Ba, aos, aot, aou, jx, ok int32
	var aov, aow, aox, aoy, fs, aoz, jy, Bb, aoA, aoB, ft, Bc, Bd, aoC, aoD, aoE int32
	var Be, aoF, aoG, Bf, hl, Bg, Bh, mB, aoH, aoI, hm, cR, Bi, aoJ, aoK, aoL int32
	var aoM, b5, Bj, aoN, aoO, aoP, Bk, aoQ, aoR, aoS, Bl, aoT, aoU, aoV, jz, ol int32
	var aoW, aoX, aoY, aoZ, d3, ao0, Bm, Bn, Bo, Bp, Bq, Br, Bs, fu, Bt, Bu int32
	var Bv, Bw, ao1, ao2, ao3, Bx, ao4, ao5, By, hn, Bz, BA, jA, ao6, ao7, fv int32
	var cS, BB, ao8, ao9, apa, apb, ct, BC, apc, apd, ape, BD, apf, apg, aph, jB int32
	var om, api, apj, apk, apl, d4, apm, BE, BF, BG, BH, BI, BJ, BK, fw, BL int32
	var BM, BN, BO, apn, apo, app, BP, apq, apr, BQ, ho, BR, BS, on, cu, aps int32
	var apt, apu, apv, apw, apx, apy, apz, b6, BT, apA, apB, apC, BU, apD, apE, apF int32
	var BV, apG, apH, apI, jC, oo, apJ, apK, apL, apM, cv, apN, BW, BX, BY, BZ int32
	var B0, B1, apO, apP, apQ, B2, apR, apS, B3, B4, B5, op, d5, B6, apT, apU int32
	var apV, jD, oq, apW, apX, apY, apZ, cT, ap0, jE, ap1, ap2, ap3, B7, ap4, ap5 int32
	var B8, B9, Ca, Cb, or, d6, Cc, ap6, ap7, ap8, jF, os, ap9, aqa, aqb, aqc int32
	var cU, aqd, jG, aqe, aqf, aqg, Cd, aqh, aqi, Ce, Cf, Cg, ot, b7, Ch, aqj int32
	var aqk, aql, Ci, aqm, aqn, aqo, Cj, aqp, aqq, aqr, Ck, aqs, aqt, aqu, jH, ou int32
	var aqv, aqw, aqx, aqy, cw, aqz, aqA, ov, Cl, jI, aqB, aqC, aqD, Cm, aqE, aqF int32
	var Cn, Co, Cp, Cq, ow, d7, Cr, aqG, aqH, aqI, jJ, ox, aqJ, aqK, aqL, aqM int32
	var cV, aqN, jK, aqO, aqP, aqQ, Cs, aqR, aqS, Ct, Cu, Cv, oy, d8, Cw, aqT int32
	var aqU, aqV, jL, oz, aqW, aqX, aqY, aqZ, cW, aq0, jM, aq1, aq2, aq3, Cx, aq4 int32
	var aq5, Cy, Cz, CA, CB, oA, d9, CC, aq6, aq7, aq8, jN, oB, aq9, ara, arb int32
	var arc, cX, ard, jO, are, arf, arg, CD, arh, ari, CE, CF, CG, arj, ark, cY int32
	var arl, arm, arn, jP, CH, hp, CI, CJ, CK, aro, arp, arq, CL, CM, CN, CO int32
	var CP, CQ, CR, CS, CT, CU, arr, ars, hq, bb, CV, CW, CX, mC, bC, hr int32
	var CY, CZ, cx, hs, oC, C0, C1, art, aru, cZ, arv, arw, C2, C3, C4, arx int32
	var ary, fx, jQ, arz, C5, C6, arA, arB, arC, C7, C8, C9, Da, Db, Dc, Dd int32
	var De, aD, arD, arE, arF, arG, arH, arI, arJ, arK, arL, arM, arN, arO, arP, arQ int32
	var arR, arS, arT, arU, arV, arW, arX, arY, arZ, ar0, ar1, ar2, ar3, ar4, ar5, ar6 int32
	var ar7, ar8, ar9, asa, asb, asc, asd, ase, asf, asg, ash, asi, asj, ask, asl, asm int32
	var asn, aso, asp, asq, asr, ass, ast, asu, asv, asw, asx, asy, asz, asA, asB, asC int32
	var asD, asE, asF, asG, asH, asI, asJ, asK, asL, asM, asN, asO, asP, asQ, asR, asS int32
	var asT, asU, asV, asW, asX, asY, Df, Dg, asZ, as0, as1, Dh, Di, Dj, as2, as3 int32
	var jR, Dk, as4, as5, ht, Dl, Dm, Dn, Do, as6, as7, as8, Dp, Dq, as9, ata int32
	var cy, R, Dr, Ds, atb, atc, atd, Dt, Du, ate, atf, atg, Dv, Dw, ath, ati int32
	var atj, Dx, Dy, atk, atl, atm, Dz, DA, atn, ato, atp, DB, DC, atq, atr, ats int32
	var DD, DE, att, atu, atv, DF, DG, atw, atx, aty, DH, DI, atz, atA, atB, DJ int32
	var DK, atC, atD, atE, DL, DM, atF, atG, atH, DN, DO, atI, atJ, atK, DP, DQ int32
	var atL, atM, atN, DR, DS, atO, atP, atQ, DT, DU, atR, atS, atT, DV, DW, atU int32
	var atV, atW, DX, DY, atX, atY, atZ, DZ, D0, at0, at1, at2, D1, D2, at3, at4 int32
	var at5, D3, D4, at6, at7, at8, D5, D6, at9, aua, aub, D7, D8, auc, aud, aue int32
	var D9, auf, aug, auh, Ea, aui, auj, auk, Eb, aul, aum, aun, Ec, auo, aup, auq int32
	var Ed, aur, aus, aut, Ee, auu, auv, auw, Ef, aux, auy, auz, Eg, auA, auB, auC int32
	var Eh, auD, auE, auF, Ei, auG, auH, auI, Ej, auJ, auK, auL, Ek, auM, auN, auO int32
	var El, auP, auQ, auR, Em, auS, auT, auU, En, auV, auW, auX, jS, oD, auY, auZ int32
	var au0, au1, Z, au2, oE, au3, au4, Eo, Ep, au5, au6, Eq, au7, au8, au9, Er int32
	var ava, avb, avc, Es, avd, ave, avf, Et, avg, avh, avi, Eu, avj, avk, avl, Ev int32
	var avm, avn, avo, Ew, avp, avq, avr, Ex, avs, avt, avu, Ey, avv, avw, avx, Ez int32
	var avy, avz, avA, EA, avB, avC, avD, EB, avE, avF, avG, EC, avH, avI, avJ, ED int32
	var avK, avL, avM, EE, avN, avO, avP, EF, avQ, avR, avS, EG, avT, avU, avV, EH int32
	var avW, avX, avY, EI, avZ, av0, av1, EJ, av2, av3, av4, EK, av5, av6, av7, EL int32
	var av8, av9, awa, EM, awb, awc, awd, EN, awe, awf, awg, EO, awh, awi, awj, EP int32
	var awk, awl, awm, EQ, awn, awo, awp, ER, awq, awr, aws, ES, awt, awu, awv, ET int32
	var aww, awx, awy, EU, awz, awA, awB, EV, awC, awD, awE, EW, awF, awG, awH, EX int32
	var awI, awJ, jT, EY, hu, EZ, E0, E1, E2, E3, E4, awK, awL, awM, E5, E6 int32
	var awN, awO, c0, E7, S, E8, E9, awP, awQ, awR, Fa, awS, awT, awU, Fb, awV int32
	var awW, awX, Fc, awY, awZ, aw0, Fd, aw1, aw2, aw3, Fe, aw4, aw5, aw6, Ff, aw7 int32
	var aw8, aw9, Fg, axa, axb, axc, Fh, axd, axe, axf, Fi, axg, axh, axi, Fj, axj int32
	var axk, axl, Fk, axm, axn, axo, Fl, axp, axq, axr, Fm, axs, axt, axu, Fn, axv int32
	var axw, axx, Fo, axy, axz, axA, Fp, axB, axC, axD, Fq, axE, axF, axG, Fr, axH int32
	var axI, axJ, Fs, axK, axL, axM, Ft, axN, axO, axP, Fu, axQ, axR, axS, Fv, axT int32
	var axU, axV, Fw, axW, axX, axY, Fx, axZ, ax0, ax1, Fy, ax2, ax3, ax4, Fz, ax5 int32
	var ax6, ax7, FA, ax8, ax9, aya, FB, ayb, ayc, ayd, FC, aye, ayf, ayg, FD, ayh int32
	var ayi, ayj, FE, ayk, ayl, aym, FF, ayn, ayo, ayp, FG, ayq, ayr, ays, FH, ayt int32
	var ayu, ayv, FI, ayw, ayx, ayy, FJ, ayz, ayA, ayB, jU, oF, ayC, ayD, ayE, ayF int32
	var ac, ayG, oG, ayH, ayI, FK, ayJ, ayK, FL, ayL, ayM, ayN, FM, ayO, ayP, ayQ int32
	var FN, ayR, ayS, ayT, FO, ayU, ayV, ayW, FP, ayX, ayY, ayZ, FQ, ay0, ay1, ay2 int32
	var FR, ay3, ay4, ay5, FS, ay6, ay7, ay8, FT, ay9, aza, azb, FU, azc, azd, aze int32
	var FV, azf, azg, azh, FW, azi, azj, azk, FX, azl, azm, azn, FY, azo, azp, azq int32
	var FZ, azr, azs, azt, F0, azu, azv, azw, F1, azx, azy, azz, F2, azA, azB, azC int32
	var F3, azD, azE, azF, F4, azG, azH, azI, F5, azJ, azK, azL, F6, azM, azN, azO int32
	var F7, azP, azQ, azR, F8, azS, azT, azU, F9, azV, azW, azX, Ga, azY, azZ, az0 int32
	var Gb, az1, az2, az3, Gc, az4, az5, az6, Gd, az7, az8, az9, Ge, aAa, aAb, aAc int32
	var Gf, aAd, aAe, aAf, Gg, aAg, aAh, aAi, Gh, aAj, aAk, jV, Gi, hv, Gj, Gk int32
	var Gl, Gm, Gn, Go, aAl, aAm, aAn, Gp, Gq, aAo, aAp, T, an, g, jW, Gr int32
	var aAq, aAr, aAs, Gs, aAt, aAu, aAv, Gt, aAw, aAx, aAy, Gu, aAz, aAA, aAB, Gv int32
	var aAC, aAD, aAE, Gw, aAF, aAG, aAH, Gx, aAI, aAJ, aAK, Gy, aAL, aAM, aAN, Gz int32
	var aAO, aAP, aAQ, GA, aAR, aAS, aAT, GB, aAU, aAV, aAW, GC, aAX, aAY, aAZ, GD int32
	var aA0, aA1, aA2, GE, aA3, aA4, aA5, GF, aA6, aA7, aA8, GG, aA9, aBa, aBb, GH int32
	var aBc, aBd, aBe, GI, aBf, aBg, aBh, GJ, aBi, aBj, aBk, GK, aBl, aBm, aBn, GL int32
	var aBo, aBp, aBq, GM, aBr, aBs, aBt, GN, aBu, aBv, aBw, GO, aBx, aBy, aBz, GP int32
	var aBA, aBB, aBC, GQ, aBD, aBE, aBF, GR, aBG, aBH, aBI, GS, aBJ, aBK, aBL, GT int32
	var aBM, aBN, aBO, GU, aBP, aBQ, aBR, GV, aBS, aBT, aBU, GW, aBV, aBW, aBX, GX int32
	var aBY, aBZ, aB0, GY, aB1, aB2, aB3, GZ, aB4, aB5, aB6, G4, aB7, aB8, aB9, G9 int32
	var aCa, aCb, aCc, jX, oH, aCd, aCe, aCf, aCg, ad, aCh, oI, aCi, aCj, Ha, Hb int32
	var aCk, aCl, Hc, aCm, aCn, aCo, Hd, aCp, aCq, aCr, He, aCs, aCt, aCu, Hf, aCv int32
	var aCw, aCx, Hg, aCy, aCz, aCA, Hh, aCB, aCC, aCD, Hi, aCE, aCF, aCG, Hj, aCH int32
	var aCI, aCJ, Hk, aCK, aCL, aCM, Hl, aCN, aCO, aCP, Hm, aCQ, aCR, aCS, Hn, aCT int32
	var aCU, aCV, Ho, aCW, aCX, aCY, Hp, aCZ, aC0, aC1, Hq, aC2, aC3, aC4, Hr, aC5 int32
	var aC6, aC7, Hs, aC8, aC9, aDa, Ht, aDb, aDc, aDd, Hu, aDe, aDf, aDg, Hv, aDh int32
	var aDi, aDj, Hw, aDk, aDl, aDm, Hx, aDn, aDo, aDp, Hy, aDq, aDr, aDs, Hz, aDt int32
	var aDu, aDv, HA, aDw, aDx, aDy, HB, aDz, aDA, aDB, HC, aDC, aDD, aDE, HD, aDF int32
	var aDG, aDH, HE, aDI, aDJ, aDK, HF, aDL, aDM, aDN, HG, aDO, aDP, aDQ, HH, aDR int32
	var aDS, aDT, HI, aDU, aDV, jY, HJ, hw, HK, HL, HM, HN, HO, HP, aDW, aDX int32
	var aDY, HQ, HR, aDZ, aD0, ea, aa, HS, aD1, aD2, aD3, HT, aD4, aD5, aD6, HU int32
	var aD7, aD8, aD9, HV, aEa, aEb, aEc, HW, aEd, aEe, aEf, HX, aEg, aEh, aEi, HY int32
	var aEj, aEk, aEl, HZ, aEm, aEn, aEo, H0, aEp, aEq, aEr, H1, aEs, aEt, aEu, H2 int32
	var aEv, aEw, aEx, H3, aEy, aEz, aEA, H4, aEB, aEC, aED, H5, aEE, aEF, aEG, H6 int32
	var aEH, aEI, aEJ, H7, aEK, aEL, aEM, H8, aEN, aEO, aEP, H9, aEQ, aER, aES, Ia int32
	var aET, aEU, aEV, Ib, aEW, aEX, aEY, Ic, aEZ, aE0, aE1, Id, aE2, aE3, aE4, Ie int32
	var aE5, aE6, aE7, If, aE8, aE9, aFa, Ig, aFb, aFc, aFd, Ih, aFe, aFf, aFg, Ii int32
	var aFh, aFi, aFj, Ij, aFk, aFl, aFm, Ik, aFn, aFo, aFp, Il, aFq, aFr, aFs, Im int32
	var aFt, aFu, aFv, In, aFw, aFx, aFy, Io, aFz, aFA, aFB, Ip, aFC, aFD, aFE, Iq int32
	var aFF, aFG, aFH, Ir, aFI, aFJ, aFK, Is, aFL, aFM, aFN, jZ, oJ, aFO, aFP, aFQ int32
	var aFR, aj, aFS, aFT, aFU, It, aFV, aFW, Iu, aFX, aFY, aFZ, Iv, aF0, aF1, aF2 int32
	var Iw, aF3, aF4, aF5, Ix, aF6, aF7, aF8, Iy, aF9, aGa, aGb, Iz, aGc, aGd, aGe int32
	var IA, aGf, aGg, aGh, IB, aGi, aGj, aGk, IC, aGl, aGm, aGn, ID, aGo, aGp, aGq int32
	var IE, aGr, aGs, aGt, IF, aGu, aGv, aGw, IG, aGx, aGy, aGz, IH, aGA, aGB, aGC int32
	var II, aGD, aGE, aGF, IJ, aGG, aGH, aGI, IK, aGJ, aGK, aGL, IL, aGM, aGN, aGO int32
	var IM, aGP, aGQ, aGR, IN, aGS, aGT, aGU, IO, aGV, aGW, aGX, IP, aGY, aGZ, aG0 int32
	var IQ, aG1, aG2, aG3, IR, aG4, aG5, aG6, IS, aG7, aG8, aG9, IT, aHa, aHb, aHc int32
	var IU, aHd, aHe, aHf, IV, aHg, aHh, aHi, IW, aHj, aHk, aHl, IX, aHm, aHn, aHo int32
	var IY, aHp, aHq, aHr, IZ, aHs, aHt, aHu, I0, aHv, aHw, j0, I1, hx, I2, I3 int32
	var I4, I5, I6, I7, aHx, aHy, aHz, I8, I9, aHA, aHB, eb, ab, Ja, aHC, aHD int32
	var aHE, Jb, aHF, aHG, aHH, Jc, aHI, aHJ, aHK, Jd, aHL, aHM, aHN, Je, aHO, aHP int32
	var aHQ, Jf, aHR, aHS, aHT, Jg, aHU, aHV, aHW, Jh, aHX, aHY, aHZ, Ji, aH0, aH1 int32
	var aH2, Jj, aH3, aH4, aH5, Jk, aH6, aH7, aH8, Jl, aH9, aIa, aIb, Jm, aIc, aId int32
	var aIe, Jn, aIf, aIg, aIh, Jo, aIi, aIj, aIk, Jp, aIl, aIm, aIn, Jq, aIo, aIp int32
	var aIq, Jr, aIr, aIs, aIt, Js, aIu, aIv, aIw, Jt, aIx, aIy, aIz, Ju, aIA, aIB int32
	var aIC, Jv, aID, aIE, aIF, Jw, aIG, aIH, aII, Jx, aIJ, aIK, aIL, Jy, aIM, aIN int32
	var aIO, Jz, aIP, aIQ, aIR, JA, aIS, aIT, aIU, JB, aIV, aIW, aIX, JC, aIY, aIZ int32
	var aI0, JD, aI1, aI2, aI3, JE, aI4, aI5, aI6, JF, aI7, aI8, aI9, JG, aJa, aJb int32
	var aJc, JH, aJd, aJe, aJf, JI, aJg, aJh, aJi, JJ, aJj, aJk, aJl, JK, aJm, aJn int32
	var aJo, j1, oK, aJp, aJq, aJr, aJs, ae, aJt, JL, aJu, aJv, JM, aJw, aJx, JN int32
	var aJy, aJz, aJA, JO, aJB, aJC, aJD, JP, aJE, aJF, aJG, JQ, aJH, aJI, aJJ, JR int32
	var aJK, aJL, aJM, JS, aJN, aJO, aJP, JT, aJQ, aJR, aJS, JU, aJT, aJU, aJV, JV int32
	var aJW, aJX, aJY, JW, aJZ, aJ0, aJ1, JX, aJ2, aJ3, aJ4, JY, aJ5, aJ6, aJ7, JZ int32
	var aJ8, aJ9, aKa, J0, aKb, aKc, aKd, J1, aKe, aKf, aKg, J2, aKh, aKi, aKj, J3 int32
	var aKk, aKl, aKm, J4, aKn, aKo, aKp, J5, aKq, aKr, aKs, J6, aKt, aKu, aKv, J7 int32
	var aKw, aKx, aKy, J8, aKz, aKA, aKB, J9, aKC, aKD, aKE, Ka, aKF, aKG, aKH, Kb int32
	var aKI, aKJ, aKK, Kc, aKL, aKM, aKN, Kd, aKO, aKP, aKQ, Ke, aKR, aKS, aKT, Kf int32
	var aKU, aKV, aKW, Kg, aKX, aKY, aKZ, Kh, aK0, aK1, aK2, Ki, aK3, aK4, aK5, Kj int32
	var aK6, aK7, aK8, Kk, aK9, aLa, j2, Kl, hy, Km, Kn, Ko, Kp, Kq, Kr, aLb int32
	var aLc, aLd, fy, Ks, Kt, aLe, aLf, fz, af, Ku, aLg, aLh, aLi, Kv, aLj, aLk int32
	var aLl, Kw, aLm, aLn, aLo, Kx, aLp, aLq, aLr, Ky, aLs, aLt, aLu, Kz, aLv, aLw int32
	var aLx, KA, aLy, aLz, aLA, KB, aLB, aLC, aLD, KC, aLE, aLF, aLG, KD, aLH, aLI int32
	var aLJ, KE, aLK, aLL, aLM, KF, aLN, aLO, aLP, KG, aLQ, aLR, aLS, KH, aLT, aLU int32
	var aLV, KI, aLW, aLX, aLY, KJ, aLZ, aL0, aL1, KK, aL2, aL3, aL4, KL, aL5, aL6 int32
	var aL7, KM, aL8, aL9, aMa, KN, aMb, aMc, aMd, KO, aMe, aMf, aMg, KP, aMh, aMi int32
	var aMj, KQ, aMk, aMl, aMm, KR, aMn, aMo, aMp, KS, aMq, aMr, aMs, KT, aMt, aMu int32
	var aMv, KU, aMw, aMx, aMy, KV, aMz, aMA, aMB, KW, aMC, aMD, aME, KX, aMF, aMG int32
	var aMH, KY, aMI, aMJ, aMK, KZ, aML, aMM, aMN, K0, aMO, aMP, aMQ, K1, aMR, aMS int32
	var aMT, K2, aMU, aMV, aMW, K3, aMX, aMY, aMZ, j3, oL, aM0, aM1, aM2, aM3, ag int32
	var aM4, K4, aM5, aM6, K5, aM7, aM8, K6, aM9, aNa, aNb, K7, aNc, aNd, aNe, K8 int32
	var aNf, aNg, aNh, K9, aNi, aNj, aNk, La, aNl, aNm, aNn, Lb, aNo, aNp, aNq, Lc int32
	var aNr, aNs, aNt, Ld, aNu, aNv, aNw, Le, aNx, aNy, aNz, Lf, aNA, aNB, aNC, Lg int32
	var aND, aNE, aNF, Lh, aNG, aNH, aNI, Li, aNJ, aNK, aNL, Lj, aNM, aNN, aNO, Lk int32
	var aNP, aNQ, aNR, Ll, aNS, aNT, aNU, Lm, aNV, aNW, aNX, Ln, aNY, aNZ, aN0, Lo int32
	var aN1, aN2, aN3, Lp, aN4, aN5, aN6, Lq, aN7, aN8, aN9, Lr, aOa, aOb, aOc, Ls int32
	var aOd, aOe, aOf, Lt, aOg, aOh, aOi, Lu, aOj, aOk, aOl, Lv, aOm, aOn, aOo, Lw int32
	var aOp, aOq, aOr, Lx, aOs, aOt, aOu, Ly, aOv, aOw, aOx, Lz, aOy, aOz, aOA, LA int32
	var aOB, aOC, aOD, LB, aOE, aOF, aOG, LC, aOH, aOI, aOJ, LD, aOK, aOL, j4, LE int32
	var hz, LF, LG, LH, LI, LJ, LK, aOM, aON, aOO, fA, LL, LM, v, LN, aOP int32
	var aOQ, aOR, LO, aOS, aOT, aOU, LP, aOV, aOW, aOX, LQ, aOY, aOZ, aO0, LR, aO1 int32
	var aO2, aO3, LS, aO4, aO5, aO6, LT, aO7, aO8, aO9, LU, aPa, aPb, aPc, LV, aPd int32
	var aPe, aPf, LW, aPg, aPh, aPi, LX, aPj, aPk, aPl, LY, aPm, aPn, aPo, LZ, aPp int32
	var aPq, aPr, L0, aPs, aPt, aPu, L3, aPv, aPw, aPx, L5, aPy, aPz, aPA, L7, aPB int32
	var aPC, aPD, Ma, aPE, aPF, aPG, Mb, aPH, aPI, aPJ, Mc, aPK, aPL, aPM, Md, aPN int32
	var aPO, aPP, Me, aPQ, aPR, aPS, Mf, aPT, aPU, aPV, Mg, aPW, aPX, aPY, Mh, aPZ int32
	var aP0, aP1, Mi, aP2, aP3, aP4, Mj, aP5, aP6, aP7, Mk, aP8, aP9, aQa, Ml, aQb int32
	var aQc, aQd, Mm, aQe, aQf, aQg, Mn, aQh, aQi, aQj, Mo, aQk, aQl, aQm, Mp, aQn int32
	var aQo, aQp, Mq, aQq, aQr, aQs, Mr, aQt, aQu, aQv, Ms, aQw, aQx, aQy, Mt, aQz int32
	var aQA, aQB, Mu, aQC, aQD, aQE, j5, oM, aQF, aQG, aQH, aQI, h, aQJ, av, aQK int32
	var aQL, Mv, mD, aQM, aQN, Mw, hA, aQO, aQP, aQQ, Mx, hB, aQR, aQS, aQT, My int32
	var hC, aQU, aQV, aQW, Mz, hD, aQX, aQY, aQZ, MA, hE, aQ0, aQ1, aQ2, MB, hF int32
	var aQ3, aQ4, aQ5, MC, hG, aQ6, aQ7, aQ8, MD, hH, aQ9, aRa, aRb, ME, hI, aRc int32
	var aRd, aRe, MF, hJ, aRf, aRg, aRh, MG, hK, aRi, aRj, aRk, MH, hL, aRl, aRm int32
	var aRn, MI, hM, aRo, aRp, aRq, MJ, hN, aRr, aRs, aRt, MK, hO, aRu, aRv, aRw int32
	var ML, hP, aRx, aRy, aRz, MM, hQ, aRA, aRB, aRC, MN, hR, aRD, aRE, aRF, MO int32
	var hS, aRG, aRH, aRI, MP, hT, aRJ, aRK, aRL, MQ, hU, aRM, aRN, aRO, MR, hV int32
	var aRP, aRQ, aRR, MS, hW, aRS, aRT, aRU, MT, hX, aRV, aRW, aRX, MU, hY, aRY int32
	var aRZ, aR0, MV, hZ, aR1, aR2, aR3, MW, h0, aR4, aR5, aR6, MX, h1, aR7, aR8 int32
	var aR9, MY, h2, aSa, aSb, aSc, MZ, h3, aSd, aSe, aSf, M0, h4, aSg, aSh, aSi int32
	var M1, h5, aSj, aSk, aSl, M2, h6, aSm, aSn, aSo, M3, h7, aSp, aSq, aSr, M4 int32
	var h8, aSs, aSt, aSu, M5, h9, aSv, aSw, j6, M6, aSx, aSy, aSz, M7, M8, M9 int32
	var aSA, aSB, ec, aSC, Na, aSD, Nb, aSE, aSF, fB, Nc, Nd, aSG, aSH, j7, Ne int32
	var ed, Nf, Ng, Nh, Ni, aSI, Nj, aSJ, Nk, aSK, aSL, fC, Nl, Nm, ia, Nn int32
	var No, Np, aSM, aSN, aSO, Nq, Nr, aSP, aSQ, ee, aSR, Ns, aSS, Nt, aST, aSU int32
	var ib, Nu, Nv, Nw, aSV, aSW, mE, Nx, Ny, Nz, NA, aSX, aSY, ef, aSZ, NB int32
	var aS0, NC, aS1, aS2, fD, ND, NE, NF, bv, ic, NG, NH, NI, ah, oN, NJ int32
	var NK, ak, NL, oO, NM, aS3, aS4, z, NN, NO, NP, NQ, NR, NS, NT, NU int32
	var NV, NW, NX, NY, NZ, N0, aS5, aS6, N1, N2, N3, aS7, aS8, N4, N5, N6 int32
	var aS9, aTa, N7, b0, N8, aTb, aTc, aTd, N9, aTe, aTf, aTg, Oa, aTh, aTi, aTj int32
	var j8, oP, aTk, aTl, aTm, aTn, by, aTo, aTp, aTq, Ob, aTr, aTs, Oc, aTt, aTu int32
	var j9, aTv, aTw, aTx, Od, aTy, aTz, Oe, Of, Og, aTA, aTB, cz, aTC, aTD, aTE int32
	var aTF, Oh, Oi, Oj, Ok, c1, Ol, aTG, aTH, aTI, Om, aTJ, aTK, aTL, ka, oQ int32
	var aTM, aTN, aTO, aTP, c2, aTQ, kb, aTR, aTS, aTT, On, aTU, aTV, Oo, Op, Oq int32
	var Or, cA, Os, aTW, aTX, aTY, Ot, aTZ, aT0, aT1, Ou, aT2, aT3, aT4, kc, oR int32
	var aT5, aT6, aT7, aT8, c3, aT9, kd, aUa, aUb, aUc, Ov, aUd, aUe, Ow, Ox, Oy int32
	var eg, Oz, aUf, aUg, aUh, ke, oS, aUi, aUj, aUk, aUl, fE, aUm, kf, OA, aUn int32
	var aUo, fF, OB, OC, aUp, aUq, aUr, OD, aUs, aUt, OE, OF, OG, aUu, aUv, fG int32
	var c4, OH, aUw, aUx, aUy, aUz, b8, OI, aUA, aUB, aUC, OJ, aUD, aUE, aUF, OK int32
	var aUG, aUH, aUI, kg, oT, aUJ, aUK, aUL, aUM, eh, aUN, OL, OM, ON, OO, OP int32
	var OQ, OR, fH, OS, OT, OU, OV, aUO, aUP, aUQ, OW, aUR, aUS, OX, OY, OZ int32
	var aUT, aUU, fI, c5, id, aUV, aUW, aUX, aUY, cB, O0, aUZ, aU0, aU1, O1, aU2 int32
	var aU3, aU4, kh, oU, aU5, aU6, aU7, aU8, ei, aU9, O2, O3, O4, O5, O6, O7 int32
	var O8, fJ, O9, Pa, Pb, Pc, aVa, aVb, aVc, Pd, aVd, aVe, Pe, Pf, Pg, b9 int32
	var aVf, aVg, aVh, aVi, aVj, aVk, aVl, aVm, ca, Ph, aVn, aVo, aVp, Pi, aVq, aVr int32
	var aVs, Pj, aVt, aVu, aVv, ki, oV, aVw, aVx, aVy, aVz, cC, aVA, Pk, Pl, Pm int32
	var Pn, Po, Pp, aVB, aVC, aVD, Pq, aVE, aVF, Pr, mF, Ps, Pt, c6, Pu, aVG int32
	var aVH, aVI, Pv, aVJ, aVK, aVL, kj, oW, aVM, aVN, aVO, aVP, c7, aVQ, kk, aVR int32
	var aVS, aVT, Pw, aVU, aVV, Px, ie, Py, Pz, ej, PA, aVW, aVX, aVY, kl, oX int32
	var aVZ, aV0, aV1, aV2, c8, aV3, km, aV4, aV5, aV6, PB, aV7, aV8, PC, mG, PD int32
	var PE, aV9, aWa, fK, aWb, PF, aWc, aWd, aWe, mH, PG, PH, PI, PJ, PK, PL int32
	var PM, PN, aWf, aWg, cD, b1, PO, aWh, aWi, aWj, aWk, bD, PP, PQ, aWl, aWm int32
	var aWn, mI, PR, aWo, aWp, aWq, PS, aWr, aWs, aWt, kn, PT, aWu, aWv, aWw, aWx int32
	var ek, ko, aWy, PU, PV, PW, PX, PY, PZ, P0, ig, P1, P2, P3, P4, P5 int32
	var aWz, aWA, aWB, P6, P7, aWC, aWD, fL, c9, aWE, aWF, aWG, aWH, cb, P8, aWI int32
	var aWJ, aWK, P9, aWL, aWM, aWN, Qa, aWO, aWP, aWQ, kp, oY, aWR, aWS, aWT, aWU int32
	var el, aWV, Qb, Qc, Qd, Qe, Qf, Qg, Qh, ih, Qi, Qj, Qk, Ql, Qm, aWW int32
	var aWX, aWY, Qn, Qo, aWZ, aW0, da, cc, mJ, aW1, aW2, aW3, aW4, cd, Qp, aW5 int32
	var aW6, aW7, Qq, aW8, aW9, aXa, kq, Qr, aXb, aXc, aXd, aXe, em, kr, aXf, Qs int32
	var Qt, Qu, Qv, Qw, Qx, Qy, ii, Qz, QA, QB, QC, QD, aXg, aXh, aXi, QE int32
	var QF, b2, QG, aXj, aXk, aXl, QH, aXm, aXn, aXo, QI, aXp, aXq, aXr, QJ, aXs int32
	var aXt, aXu, ks, oZ, aXv, aXw, aXx, aXy, b3, aXz, aXA, aXB, QK, aXC, aXD, QL int32
	var QM, mK, aXE, aXF, kt, QN, aXG, aXH, aXI, mL, QO, QP, QQ, mM, aXJ, QR int32
	var aXK, aXL, al, aX, QS, aXM, aXN, aXO, QT, aXP, aXQ, aXR, QU, aXS, aXT, aXU int32
	var QV, aXV, aXW, aXX, QW, aXY, aXZ, aX0, QX, aX1, aX2, aX3, QY, aX4, aX5, aX6 int32
	var QZ, aX7, aX8, aX9, Q0, aYa, aYb, aYc, Q1, aYd, aYe, aYf, Q2, aYg, aYh, aYi int32
	var Q3, aYj, aYk, aYl, Q4, aYm, aYn, aYo, aYp, aYq, aYr, Q5, aYs, aYt, Q6, Q7 int32
	var Q8, aYu, aYv, Q9, Ra, Rb, aYw, aYx, Rc, mN, en, mO, Rd, aYy, aYz, aYA int32
	var ku, o0, aYB, aYC, aYD, aYE, db, aYF, kv, aYG, aYH, aYI, Re, aYJ, aYK, Rf int32
	var Rg, ij, Rh, Ri, eo, Rj, aYL, aYM, aYN, kw, o1, aYO, aYP, aYQ, aYR, fM int32
	var aYS, kx, Rk, aYT, aYU, fN, Rl, Rm, aYV, aYW, aYX, Rn, aYY, aYZ, Ro, Rp int32
	var ik, Rq, Rr, cE, mP, Rs, aY0, aY1, aY2, Rt, aY3, aY4, aY5, Ru, aY6, aY7 int32
	var aY8, ky, o2, aY9, aZa, aZb, aZc, dc, aZd, kz, aZe, aZf, aZg, Rv, aZh, aZi int32
	var Rw, Rx, mQ, Ry, Rz, cF, mR, RA, aZj, aZk, aZl, RB, aZm, aZn, aZo, RC int32
	var aZp, aZq, aZr, kA, o3, aZs, aZt, aZu, aZv, dd, aZw, kB, aZx, aZy, aZz, RD int32
	var aZA, aZB, RE, RF, il, RG, RH, RI, aZC, aZD, aZE, RJ, cG, aZF, o4, aZG int32
	var aZH, ep, aZI, RK, aZJ, RL, aZK, aZL, fO, mS, RM, RN, aZM, RO, aZN, fP int32
	var RP, kC, RQ, RR, RS, RT, RU, kD, RV, im, RW, RX, RY, RZ, aZO, aZP int32
	var aZQ, kE, R0, R1, R2, R3, R4, R5, de, R6, aZR, aZS, aZT, R7, aZU, aZV int32
	var aZW, kF, o5, aZX, aZY, aZZ, aZ0, eq, aZ1, kG, R8, R9, aZ2, aZ3, aZ4, fQ int32
	var Sa, Sb, Sc, aZ5, aZ6, kH, Sd, aZ7, aZ8, in, Se, Sf, Sg, Sh, aZ9, a0a int32
	var a0b, fR, Si, Sj, a0c, a0d, io, df, o6, Sk, a0e, a0f, a0g, Sl, a0h, a0i int32
	var a0j, kI, o7, a0k, a0l, a0m, a0n, fS, a0o, kJ, Sm, ip, Sn, So, Sp, Sq int32
	var Sr, Ss, a0p, a0q, a0r, fT, St, Su, a0s, a0t, er, aY, Sv, a0u, a0v, a0w int32
	var Sw, a0x, a0y, a0z, Sx, a0A, a0B, a0C, Sy, a0D, a0E, a0F, Sz, a0G, a0H, a0I int32
	var SA, a0J, a0K, a0L, SB, a0M, a0N, a0O, SC, a0P, a0Q, a0R, SD, a0S, a0T, a0U int32
	var SE, a0V, a0W, a0X, SF, a0Y, a0Z, a00, SG, a01, a02, a03, kK, o8, a04, a05 int32
	var a06, a07, b4, a08, a09, a1a, SH, o9, a1b, a1c, SI, mT, a1d, a1e, kL, SJ int32
	var iq, SK, SL, SM, SN, SO, SP, a1f, a1g, a1h, fU, SQ, SR, aR, SS, a1i int32
	var a1j, a1k, ST, a1l, a1m, a1n, SU, a1o, a1p, a1q, SV, a1r, a1s, a1t, SW, a1u int32
	var a1v, a1w, SX, a1x, a1y, a1z, SY, a1A, a1B, a1C, SZ, a1D, a1E, a1F, S0, a1G int32
	var a1H, a1I, S1, a1J, a1K, a1L, S2, a1M, a1N, a1O, S3, a1P, a1Q, a1R, S4, a1S int32
	var a1T, a1U, kM, S5, a1V, a1W, a1X, a1Y, bE, pa, a1Z, a10, a11, S6, S7, S8 int32
	var S9, Ta, kN, a12, a13, Tb, fV, a14, a15, kO, Tc, a16, a17, a18, Td, Te int32
	var ir, Tf, a19, a2a, a2b, Tg, Th, es, mU, Ti, Tj, Tk, Tl, Tm, Tn, To int32
	var Tp, mV, pb, kP, fW, Tq, pc, Tr, Ts, Tt, mW, mX, mY, kQ, is, Tu int32
	var Tv, Tw, kR, kS, kT, it, mZ, kU, Tx, Ty, m0, Tz, TA, TB, m1, TC int32
	var TD, et, TE, TF, TG, TH, iu, TI, TJ, TK, TL, TM, TN, TO, ax, TP int32
	var ay, m2, dg, dh, pd, az, aB, aT, aU, aV, iv, aW, TQ, TR, TS, TT int32
	var TU, TV, TW, TX, TY, bF, TZ, aA, m3, T1, T2, T3, T4, T5, T6, T7 int32
	var T8, a4, a5, a6, eu, aS, ev, T9, Ua, Ub, Uc, m4, m5, m6, m7, m8 int32
	var Ud, Ue, Uf, Ug, Uh, pe, Ui, Uj, Uk, pf, Ul, m9, Um, Un, Uo, Up int32
	var iw, na, pg, ix, Uq, kV, ph, Ur, nb, kW, pi, pj, pk, pl, pm, pn int32
	var bG, bH, bI, bJ, Us, kX, kY, nc, a8, po, aw, nd, iy, iz, U, V int32
	var W, X, Y, Ut, kZ, Uu, Uv, Uw, Ux, Uy, Uz, pp, pq, pr, ps, pt int32
	var pu, pv, UA, UB, UC, UD, UE, UF, UG, UH, pw, iA, ao, ap, aq, ar int32
	var as, at, k0, px, py, pz, pA, pB, iB, fX, pC, pD, pE, iC, di, dj int32
	var dk, UI, UJ, UK, UL, UM, UN, UO, UP, UQ, UR, US, UT, UU, UV, UW int32
	var UX, UY, UZ, U0, U1, U2, pF, pG, U3, ew, ex, ey, ez, U4, aL, aM int32
	var aN, aO, aP, aQ, ne, nf, ng, iD, U5, U6, U7, U8, U9, Va, Vb, Vc int32
	var Vd, nh, aZ, a0, bK, bL, bM, bN, pH, aE, aF, aG, aH, aI, aJ, aK int32
	var Ve, Vf, Vg, Vh, Vi, Vj, Vk, Vl, bc, bd, be, bf, bg, bh, bi, bj int32
	var bk, Vm, ce, cf, cg, pI, pJ, pK, pL, pM, pN, pO, pP, fY, fZ, f0 int32
	var k1, k2, k3, k4, pQ, Vn, Vo, Vp, Vq, Vr, Vs, Vt, Vu, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, Vv, f, i, j, k, l, n, o, p, q int32
	var r, s, Vw, Vx, A, B, C, D, E, F, G, H, I, J, Vy, Vz int32
	var k5, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh, li, lj, lk int32
	var ll, lm, ln, lo, lp, lq, VA, VB, lr, ls, lt, lu, lv, lw, lx, ly int32
	var lz, lA, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, VC, VD, lB, lC int32
	var lD, lE, lF, lG, lH, lI, lJ, f1, f2, f3, f4, f5, f6, f7, f8, f9 int32
	var VE, VF, lK, lL, lM, lN, lO, lP, lQ, lR, bO, bP, bQ, bR, bS, bT int32
	var bU, bV, VG, VH, lS, lT, lU, ga, lV, lW, lX, VI, VJ, cH, cI, cJ int32
	var cK, cL, cM, VK, VL, lY, lZ, l1, l2, l3, l4, l5, l6, l7, l8, VM int32
	var VN, ni, nj, gb, nk, VO, VP, VQ, a2c, a2d, a2e, pR, pS, VR, VS, VT int32
	var VU, cN, x, t, y, a2f, VV, a2g, a2h, pT, VW, nl, a2i, VX, VY, a2j int32
	var a2k, a2l, a2m, dl, a2n, a2o, VZ, pU, pV int32
	var a2p int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = V9, adC, ad5, ajq, alz, al0, amy, am3, anu, anN, an5, aok, aoz, ao0, apm, apN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ap0, aqd, aqz, aqN, aq0, ard, arl, arz, au2, ayG, aCh, aFS, aJt, aM4, aQJ, aTo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aTQ, aT9, aUm, aUN, aU9, aVA, aVQ, aV3, aWb, aWy, aWV, aXf, aXz, aYF, aYS, aZd
	_, _, _, _, _, _ = aZw, aZF, aZ1, a0o, a08, a1Z
	V0 = m.G0
	b = V0 - 256
	m.G0 = b
	V1 = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(V1)+uint32(_consts[0])))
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
	p1 = m.Env.PyImport_AddModuleRef(m, p0+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[2]))) = p1
	if p1 == 0 {
		cN = ma
		goto L
	}
	p2 = m.G1
	p3 = m.Env.PyImport_AddModuleRef(m, p2+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[3]))) = p3
	if p3 == 0 {
		cN = ma
		goto L
	}
	p4 = 0
	nm = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[0])))
	V6 = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[2])))
	V7 = m.Env.PyObject_SetAttrString(m, V5, nm+95542, V6)
	a = m.M
	if V7 < p4 {
		cN = p4
		goto L
	}
	V8 = m.G7
	nn = *(*int32)(unsafe.Add(a, uint32(V8)))
	if nn&-65536 == 51314688 {
		goto g0
	}
	p5 = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(nn) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(nn)>>(uint(p5)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	no = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = no + 26885
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = no + 54148
	p6 = b + 48
	V9 = m.Env.PyOS_snprintf(m, p6, int32(200), no+72410, b+p5)
	a = m.M
	p7 = 1
	np = 0
	Wa = m.Env.PyErr_WarnEx(m, np, p6, p7)
	a = m.M
	if Wa < np {
		x = p7
		t = b
		y = np
		goto b
	}
g0:
	nq = 0
	Wb = m.G1
	p8 = m.Env.PyTuple_New(m, nq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Wb)+uint32(_consts[4]))) = p8
	if p8 == nq {
		cN = nq
		goto L
	}
	nr = 0
	p9 = m.G1
	qa = m.Env.PyBytes_FromStringAndSize(m, p9+124857, nr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[5]))) = qa
	if qa == nr {
		cN = nr
		goto L
	}
	ns = 0
	qb = m.G1
	qc = m.Env.PyUnicode_FromStringAndSize(m, qb+124857, ns)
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
	Wc = m.G1
	Wd = int32(*(*uint8)(unsafe.Add(a, uint32(Wc+531824+nu))))
	gc = qe
	mb = Wd | 65280
	eK = nu + 1
g2:
	if mb&1 == 0 {
		goto g3
	}
	We = m.G1
	Wf = int32(*(*uint8)(unsafe.Add(a, uint32(We+531824+eK))))
	*(*uint8)(unsafe.Add(a, uint32(iE+gc))) = uint8(Wf)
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
	V2 = m.G1
	V3 = m.G6
	V4 = *(*int32)(unsafe.Add(a, uint32(V3)))
	m.Env.PyErr_SetString(m, V4, V2+120775)
	a = m.M
	pU = -1
	pV = b
	goto bu
N:
	a2n = m.G1
	a2o = *(*int32)(unsafe.Add(a, uint32(a2n)+uint32(_consts[0])))
	if a2o != 0 {
		goto g6
	}
	VZ = -1
g7:
	pU = VZ
	pV = dl
	goto bu
b:
	a2f = m.G1
	VV = *(*int32)(unsafe.Add(a, uint32(a2f)+uint32(_consts[0])))
	if VV == 0 {
		goto g8
	}
	a2g = m.G1
	a2h = *(*int32)(unsafe.Add(a, uint32(a2g)+uint32(_consts[1])))
	if y^1|base.B2i32(a2h == 0) != 0 {
		nl = VV
		goto g9
	}
	pT = m.G1
	Fn8298(m, pT+26880, x, pT+2515)
	a = m.M
	VW = *(*int32)(unsafe.Add(a, uint32(pT)+uint32(_consts[0])))
	if VW == 0 {
		dl = t
		goto N
	}
	nl = VW
g9:
	a2i = m.G1
	*(*int32)(unsafe.Add(a, uint32(a2i)+uint32(_consts[0]))) = 0
	VX = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < VX {
		dl = t
		goto N
	}
	VY = VX + -1
	*(*int32)(unsafe.Add(a, uint32(nl))) = VY
	if VY != 0 {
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
	Wj = m.G1
	Wk = int32(*(*uint16)(unsafe.Add(a, uint32(Wj+529872+mf))))
	qj = Wk & 4095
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
	Wl = *(*int32)(unsafe.Add(a, uint32(b)+48))
	mh = Wl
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
	Wg = m.G1
	qh = Wg + 531824 + eK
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
	Wh = m.G1
	Wi = int32(*(*uint8)(unsafe.Add(a, uint32(Wh+531824+eK+2))))
	nw = eK + 3
	mc = Wi
	nx = iF<<7&16256 + nv
	goto bx
by:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	x = VT
	t = b
	y = VU
	goto b
ha:
	a2c = m.G1
	a2d = m.G6
	a2e = *(*int32)(unsafe.Add(a, uint32(a2d)))
	m.Env.PyErr_SetString(m, a2e, a2c+71391)
	a = m.M
	pR = 0
	pS = 1
	VR = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < VR {
		x = pS
		t = b
		y = pR
		goto b
	}
	VS = VR + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = VS
	if VS != 0 {
		x = pS
		t = b
		y = pR
		goto b
	}
	VT = pS
	VU = pR
	goto by
hf:
	nC = qn
	mi = -176
hg:
	qp = m.G1
	Wn = int32(*(*uint16)(unsafe.Add(a, uint32(qp+531648+mi+176))))
	qq = Wn & 2047
	qr = m.Env.PyBytes_FromStringAndSize(m, iE+nC, qq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(qp+1023940+mi+2408))) = qr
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
		VT = nE
		VU = nD
		goto by
	}
	x = nE
	t = b
	y = nD
	goto b
hc:
	Wm = m.G1
	*(*int32)(unsafe.Add(a, uint32(Wm+1023940+mf+464))) = mh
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
	Wo = m.G1
	Wp = *(*int32)(unsafe.Add(a, uint32(Wo+1023940+nF)))
	Wq = m.Env.PyObject_Hash(m, Wp)
	a = m.M
	if Wq == -1 {
		cN = gd
		goto L
	}
	qx = nF + 4
	if qx != 2408 {
		nF = qx
		goto hj
	}
	ge = 1
	Wr = m.G1
	qy = m.Env.PyLong_FromLong(m, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Wr)+uint32(_consts[7]))) = qy
	if qy == 0 {
		x = ge
		t = b
		y = gd
		goto b
	}
	Ws = m.G1
	qz = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ws)+uint32(_consts[8]))) = qz
	if qz == 0 {
		x = ge
		t = b
		y = gd
		goto b
	}
	Wt = m.G1
	qA = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Wt)+uint32(_consts[9]))) = qA
	if qA == 0 {
		x = ge
		t = b
		y = gd
		goto b
	}
	Wu = m.G1
	qB = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Wu)+uint32(_consts[10]))) = qB
	if qB == 0 {
		x = ge
		t = b
		y = gd
		goto b
	}
	Wv = m.G1
	qC = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Wv)+uint32(_consts[11]))) = qC
	if qC == 0 {
		x = ge
		t = b
		y = gd
		goto b
	}
	Ww = m.Env.PyErr_Occurred(m)
	a = m.M
	if Ww != 0 {
		goto y
	}
	Wx = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = Wx
	qD = 1
	iG = m.Env.PyTuple_Pack(m, qD, b)
	a = m.M
	if iG == 0 {
		goto hk
	}
	qE = m.G1
	qF = Fn8256(m, 0, qE+886272, iG)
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
	Wy = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[12])))
	qI = Wz
hl:
	if qI != 0 {
		goto bA
	}
hk:
	WA = m.Env.PyErr_Occurred(m)
	a = m.M
	if WA == 0 {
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
	VQ = 1
	x = VQ
	t = b
	y = VQ
	goto b
bA:
	WB = m.Env.PyErr_Occurred(m)
	a = m.M
	if WB != 0 {
		goto y
	}
	nG = m.G1
	WC = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[12])))
	qJ = Fn8256(m, WC, nG+886360, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[13]))) = qJ
	if qJ != 0 {
		goto hn
	}
	WD = m.Env.PyErr_Occurred(m)
	a = m.M
	if WD != 0 {
		goto y
	}
hn:
	WE = m.G1
	WF = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[14])))
	if WF == 0 {
		goto ho
	}
	nH = m.G1
	WG = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[0])))
	WH = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[15])))
	WI = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[16])))
	WJ = m.Env.PyObject_SetAttr(m, WG, WH, WI)
	a = m.M
	if WJ < 0 {
		goto y
	}
ho:
	nI = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if nI == 0 {
		goto y
	}
	WK = m.G1
	WL = m.Env.PyDict_GetItemString(m, nI, WK+26885)
	a = m.M
	if WL != 0 {
		goto hp
	}
	qK = m.G1
	WM = *(*int32)(unsafe.Add(a, uint32(qK)+uint32(_consts[0])))
	WN = m.Env.PyDict_SetItemString(m, nI, qK+26885, WM)
	a = m.M
	if WN < 0 {
		goto y
	}
hp:
	WO = Fn8257(m)
	a = m.M
	if WO < 0 {
		goto y
	}
	WP = Fn8258(m)
	a = m.M
	if WP < 0 {
		goto y
	}
	WQ = Fn8259(m)
	a = m.M
	if WQ < 0 {
		goto y
	}
	WR = Fn8260(m)
	a = m.M
	if WR < 0 {
		goto y
	}
	WS = Fn8261(m)
	a = m.M
	if WS < 0 {
		goto y
	}
	WT = Fn8262(m)
	a = m.M
	if WT < 0 {
		goto y
	}
	WU = Fn8263(m)
	a = m.M
	if WU < 0 {
		goto y
	}
	WV = Fn8264(m)
	a = m.M
	if WV < 0 {
		goto y
	}
	WW = Fn8265(m)
	a = m.M
	if WW < 0 {
		goto y
	}
	WX = Fn8266(m)
	a = m.M
	if WX < 0 {
		goto y
	}
	WY = Fn8267(m)
	a = m.M
	if WY < 0 {
		goto y
	}
	WZ = Fn8268(m)
	a = m.M
	if WZ < 0 {
		goto y
	}
	am = 1
	W0 = Fn8269(m)
	a = m.M
	if W0 < 0 {
		cN = am
		goto L
	}
	W1 = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(W1)+uint32(_consts[17])))
	mj = 0
	gf = Fn8270(m, W2, mj, mj, mj, mj)
	a = m.M
	if gf == 0 {
		x = 5
		t = b
		y = am
		goto b
	}
	qL = 0
	qM = m.G1
	W3 = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[1])))
	W4 = *(*int32)(unsafe.Add(a, uint32(qM)+uint32(_consts[17])))
	W5 = m.Env.PyDict_SetItem(m, W3, W4, gf)
	a = m.M
	if qL <= W5 {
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
	Vn = k1
	Vo = k2
	Vp = pQ
	Vq = pQ
	Vr = k3
	Vs = pQ
	Vt = k4
hr:
	Vu = 0
	bl = Vn
	bm = Vo
	bn = Vp
	bo = Vq
	bp = Vu
	bq = Vr
	br = Vs
	bs = Vt
	bt = Vu
C:
	Vv = 0
	f = bl
	i = bm
	j = bn
	k = Vv
	l = bo
	n = bp
	o = bq
	p = br
	q = bs
	r = bt
	s = Vv
a:
	Vw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < Vw {
		goto bB
	}
	Vx = Vw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Vx
	if Vx != 0 {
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
	Vy = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Vy {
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
	Vz = Vy + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = Vz
	if Vz != 0 {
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
	VA = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < VA {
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
	VB = VA + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = VB
	if VB != 0 {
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
	VC = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < VC {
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
	VD = VC + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = VD
	if VD != 0 {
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
	VE = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < VE {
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
	VF = VE + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = VF
	if VF != 0 {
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
	VG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < VG {
		lS = bO
		lT = bP
		lU = bQ
		ga = bS
		lV = bT
		lW = bU
		lX = bV
		goto ax
	}
	VH = VG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = VH
	if VH != 0 {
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
	VI = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < VI {
		goto ay
	}
	VJ = VI + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = VJ
	if VJ != 0 {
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
	VK = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < VK {
		lY = cH
		lZ = cI
		l1 = cJ
		l2 = cK
		l3 = cM
		goto az
	}
	VL = VK + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = VL
	if VL != 0 {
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
	VM = *(*int32)(unsafe.Add(a, uint32(l7)))
	if 1073741823 < VM {
		ni = l4
		nj = l5
		gb = l6
		nk = l8
		goto aA
	}
	VN = VM + -1
	*(*int32)(unsafe.Add(a, uint32(l7))) = VN
	if VN != 0 {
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
	VO = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < VO {
		goto aB
	}
	VP = VO + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = VP
	if VP != 0 {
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
	W6 = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[18])))
	gg = Fn8270(m, W7, iH, iH, iH, iH)
	a = m.M
	if gg == 0 {
		x = 6
		t = b
		y = am
		goto b
	}
	qP = m.G1
	W8 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[1])))
	W9 = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[18])))
	Xa = m.Env.PyDict_SetItem(m, W8, W9, gg)
	a = m.M
	if !(0 <= Xa) {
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
	Xb = m.G1
	Xc = *(*int32)(unsafe.Add(a, uint32(Xb)+uint32(_consts[19])))
	gh = Fn8270(m, Xc, iI, iI, iI, iI)
	a = m.M
	if gh == 0 {
		x = 7
		t = b
		y = am
		goto b
	}
	qS = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[1])))
	Xe = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[19])))
	Xf = m.Env.PyDict_SetItem(m, Xd, Xe, gh)
	a = m.M
	if !(0 <= Xf) {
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
	Xg = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[20])))
	gi = Fn8270(m, Xh, iJ, iJ, iJ, iJ)
	a = m.M
	if gi == 0 {
		x = 8
		t = b
		y = am
		goto b
	}
	qV = m.G1
	Xi = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[1])))
	Xj = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[20])))
	Xk = m.Env.PyDict_SetItem(m, Xi, Xj, gi)
	a = m.M
	if !(0 <= Xk) {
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
	Xl = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Xl
	Xm = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Xm
	nK = 0
	Xn = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[23])))
	ch = Fn8270(m, Xn, b+48, 2, nK, nK)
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
	gj = Fn8271(m, ch, q0)
	a = m.M
	if gj == 0 {
		ce = ch
		cf = nK
		cg = mk
		goto K
	}
	q1 = 0
	Xo = m.G1
	Xp = *(*int32)(unsafe.Add(a, uint32(Xo)+uint32(_consts[1])))
	Xq = m.Env.PyDict_SetItem(m, Xp, q0, gj)
	a = m.M
	if Xq < q1 {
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
	gk = Fn8271(m, ch, qZ)
	a = m.M
	if gk == 0 {
		aZ = ch
		a0 = mk
		goto w
	}
	Xr = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(Xr)+uint32(_consts[1])))
	Xt = m.Env.PyDict_SetItem(m, Xs, qZ, gk)
	a = m.M
	if 0 <= Xt {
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
	Vm = 0
	f = bc
	i = bd
	j = be
	k = bf
	l = bg
	n = bh
	o = bi
	p = bj
	q = bk
	r = Vm
	s = Vm
	goto a
bJ:
	bc = Ve
	bd = Vf
	be = 0
	bf = Vg
	bg = Vh
	bh = Vi
	bi = Vj
	bj = Vk
	bk = Vl
	goto B
q:
	Ve = aE
	Vf = aF
	Vg = aG
	Vh = 0
	Vi = aH
	Vj = aI
	Vk = aJ
	Vl = aK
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
	Xu = m.G1
	q8 = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q8
	nL = 0
	eL = Fn8270(m, q8, b+48, 1, nL, nL)
	a = m.M
	if eL == 0 {
		x = 10
		t = b
		y = 1
		goto b
	}
	Xv = m.G1
	q9 = *(*int32)(unsafe.Add(a, uint32(Xv)+uint32(_consts[24])))
	gl = Fn8271(m, eL, q9)
	a = m.M
	if gl == 0 {
		ce = eL
		cf = nL
		cg = 10
		goto K
	}
	Xw = m.G1
	Xx = *(*int32)(unsafe.Add(a, uint32(Xw)+uint32(_consts[1])))
	Xy = m.Env.PyDict_SetItem(m, Xx, q9, gl)
	a = m.M
	if !(0 <= Xy) {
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
	Xz = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Xz
	nM = 0
	XA = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[17])))
	eM = Fn8270(m, XA, b+48, 1, nM, nM)
	a = m.M
	if eM == 0 {
		x = 11
		t = b
		y = 1
		goto b
	}
	XB = m.G1
	XC = *(*int32)(unsafe.Add(a, uint32(XB)+uint32(_consts[25])))
	gm = Fn8271(m, eM, XC)
	a = m.M
	if gm == 0 {
		ce = eM
		cf = nM
		cg = 11
		goto K
	}
	rf = m.G1
	XD = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[1])))
	XE = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[26])))
	XF = m.Env.PyDict_SetItem(m, XD, XE, gm)
	a = m.M
	if !(0 <= XF) {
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
	XG = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XG
	nN = 0
	XH = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[28])))
	eN = Fn8270(m, XH, b+48, 1, nN, nN)
	a = m.M
	if eN == 0 {
		x = 12
		t = b
		y = 1
		goto b
	}
	XI = m.G1
	rl = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[27])))
	gn = Fn8271(m, eN, rl)
	a = m.M
	if gn == 0 {
		ce = eN
		cf = nN
		cg = 12
		goto K
	}
	XJ = m.G1
	XK = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[1])))
	XL = m.Env.PyDict_SetItem(m, XK, rl, gn)
	a = m.M
	if !(0 <= XL) {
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
	XM = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XM
	nO = 0
	XN = *(*int32)(unsafe.Add(a, uint32(rq)+uint32(_consts[30])))
	eO = Fn8270(m, XN, b+48, 1, nO, nO)
	a = m.M
	if eO == 0 {
		x = 13
		t = b
		y = 1
		goto b
	}
	XO = m.G1
	rr = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[29])))
	gp = Fn8271(m, eO, rr)
	a = m.M
	if gp == 0 {
		ce = eO
		cf = nO
		cg = 13
		goto K
	}
	XP = m.G1
	XQ = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[1])))
	XR = m.Env.PyDict_SetItem(m, XQ, rr, gp)
	a = m.M
	if !(0 <= XR) {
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
	XS = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XS
	XT = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = XT
	XU = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = XU
	XV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = XV
	XW = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = XW
	XX = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = XX
	XY = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = XY
	XZ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = XZ
	X0 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X0
	X1 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[40])))
	rw = 0
	gq = Fn8270(m, X1, b+48, 9, rw, rw)
	a = m.M
	if gq == 0 {
		x = 14
		t = b
		y = 1
		goto b
	}
	cO = m.G1
	X2 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = X2
	X3 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X3
	X4 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X4
	X5 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X5
	X6 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X6
	X7 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X7
	X8 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X8
	X9 = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X9
	Ya = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Ya
	nP = 0
ht:
	rx = *(*int32)(unsafe.Add(a, uint32(b+48+nP)))
	gr = Fn8271(m, gq, rx)
	a = m.M
	if gr == 0 {
		goto bU
	}
	Yb = m.G1
	Yc = *(*int32)(unsafe.Add(a, uint32(Yb)+uint32(_consts[1])))
	Yd = m.Env.PyDict_SetItem(m, Yc, rx, gr)
	a = m.M
	if Yd < 0 {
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
	Ye = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ye
	nQ = 0
	Yf = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[42])))
	eP = Fn8270(m, Yf, b+48, 1, nQ, nQ)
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
	bc = U9
	bd = Va
	be = nh
	bf = Vb
	bg = nh
	bh = nh
	bi = Vc
	bj = nh
	bk = Vd
	goto B
bY:
	U9 = U5
	Va = U6
	Vb = U7
	Vc = 0
	Vd = U8
	goto bX
hu:
	Yg = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(Yg)+uint32(_consts[41])))
	gs = Fn8271(m, eP, rE)
	a = m.M
	if gs != 0 {
		goto hv
	}
	ce = eP
	cf = nQ
	cg = 15
	goto K
bU:
	U5 = gq
	U6 = 0
	U7 = gr
	U8 = 14
	goto bY
hv:
	Yh = m.G1
	Yi = *(*int32)(unsafe.Add(a, uint32(Yh)+uint32(_consts[1])))
	Yj = m.Env.PyDict_SetItem(m, Yi, rE, gs)
	a = m.M
	if !(0 <= Yj) {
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
	Yk = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[43])))
	gt = Fn8270(m, Yl, iK, iK, iK, iK)
	a = m.M
	if gt == 0 {
		x = 17
		t = b
		y = 1
		goto b
	}
	rJ = m.G1
	Ym = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[1])))
	Yn = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[43])))
	Yo = m.Env.PyDict_SetItem(m, Ym, Yn, gt)
	a = m.M
	if !(0 <= Yo) {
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
	Yp = m.G1
	Yq = *(*int32)(unsafe.Add(a, uint32(Yp)+uint32(_consts[44])))
	gu = Fn8270(m, Yq, iL, iL, iL, iL)
	a = m.M
	if gu == 0 {
		x = 18
		t = b
		y = 1
		goto b
	}
	rM = m.G1
	Yr = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[1])))
	Ys = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[44])))
	Yt = m.Env.PyDict_SetItem(m, Yr, Ys, gu)
	a = m.M
	if !(0 <= Yt) {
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
	Yu = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Yu
	Yv = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Yv
	nS = 0
	Yw = *(*int32)(unsafe.Add(a, uint32(nR)+uint32(_consts[47])))
	cj = Fn8270(m, Yw, b+48, 2, nS, nS)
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
	gv = Fn8271(m, cj, rR)
	a = m.M
	if gv == 0 {
		ce = cj
		cf = nS
		cg = ml
		goto K
	}
	rS = 0
	Yx = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(Yx)+uint32(_consts[1])))
	Yz = m.Env.PyDict_SetItem(m, Yy, rR, gv)
	a = m.M
	if Yz < rS {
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
	gw = Fn8271(m, cj, rQ)
	a = m.M
	if gw == 0 {
		aZ = cj
		a0 = ml
		goto w
	}
	YA = m.G1
	YB = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[1])))
	YC = m.Env.PyDict_SetItem(m, YB, rQ, gw)
	a = m.M
	if !(0 <= YC) {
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
	YD = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = YD
	YE = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = YE
	YF = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = YF
	YG = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = YG
	YH = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = YH
	nT = 0
	YI = *(*int32)(unsafe.Add(a, uint32(gx)+uint32(_consts[44])))
	a1 = Fn8270(m, YI, b+48, 5, nT, nT)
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
	gy = Fn8271(m, a1, r3)
	a = m.M
	if gy == 0 {
		ce = a1
		cf = nT
		cg = ck
		goto K
	}
	r4 = 0
	YJ = m.G1
	YK = *(*int32)(unsafe.Add(a, uint32(YJ)+uint32(_consts[1])))
	YL = m.Env.PyDict_SetItem(m, YK, r3, gy)
	a = m.M
	if YL < r4 {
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
	gz = Fn8271(m, a1, r2)
	a = m.M
	if gz == 0 {
		aZ = a1
		a0 = ck
		goto w
	}
	r7 = 0
	YM = m.G1
	YN = *(*int32)(unsafe.Add(a, uint32(YM)+uint32(_consts[1])))
	YO = m.Env.PyDict_SetItem(m, YN, r2, gz)
	a = m.M
	if YO < r7 {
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
	gA = Fn8271(m, a1, r1)
	a = m.M
	if gA == 0 {
		aZ = a1
		a0 = ck
		goto w
	}
	sa = 0
	YP = m.G1
	YQ = *(*int32)(unsafe.Add(a, uint32(YP)+uint32(_consts[1])))
	YR = m.Env.PyDict_SetItem(m, YQ, r1, gA)
	a = m.M
	if YR < sa {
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
	gB = Fn8271(m, a1, r0)
	a = m.M
	if gB == 0 {
		aZ = a1
		a0 = ck
		goto w
	}
	sd = 0
	YS = m.G1
	YT = *(*int32)(unsafe.Add(a, uint32(YS)+uint32(_consts[1])))
	YU = m.Env.PyDict_SetItem(m, YT, r0, gB)
	a = m.M
	if YU < sd {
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
	gC = Fn8271(m, a1, rZ)
	a = m.M
	if gC == 0 {
		aZ = a1
		a0 = ck
		goto w
	}
	YV = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(YV)+uint32(_consts[1])))
	YX = m.Env.PyDict_SetItem(m, YW, rZ, gC)
	a = m.M
	if !(0 <= YX) {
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
	YY = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = YY
	nU = 0
	YZ = *(*int32)(unsafe.Add(a, uint32(sk)+uint32(_consts[54])))
	eQ = Fn8270(m, YZ, b+48, 1, nU, nU)
	a = m.M
	if eQ == 0 {
		x = 21
		t = b
		y = 1
		goto b
	}
	Y0 = m.G1
	sl = *(*int32)(unsafe.Add(a, uint32(Y0)+uint32(_consts[53])))
	gD = Fn8271(m, eQ, sl)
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
	Y1 = m.G1
	Y2 = *(*int32)(unsafe.Add(a, uint32(Y1)+uint32(_consts[1])))
	Y3 = m.Env.PyDict_SetItem(m, Y2, sl, gD)
	a = m.M
	if !(0 <= Y3) {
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
	Y4 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y4
	Y5 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y5
	Y6 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y6
	Y7 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y7
	Y8 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y8
	nV = 0
	Y9 = *(*int32)(unsafe.Add(a, uint32(gE)+uint32(_consts[60])))
	a2 = Fn8270(m, Y9, b+48, 5, nV, nV)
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
	gF = Fn8271(m, a2, su)
	a = m.M
	if gF == 0 {
		ne = a2
		nf = nV
		ng = cl
		goto aD
	}
	sv = 0
	Za = m.G1
	Zb = *(*int32)(unsafe.Add(a, uint32(Za)+uint32(_consts[1])))
	Zc = m.Env.PyDict_SetItem(m, Zb, su, gF)
	a = m.M
	if Zc < sv {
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
	gG = Fn8271(m, a2, st)
	a = m.M
	if gG == 0 {
		aZ = a2
		a0 = cl
		goto w
	}
	sy = 0
	Zd = m.G1
	Ze = *(*int32)(unsafe.Add(a, uint32(Zd)+uint32(_consts[1])))
	Zf = m.Env.PyDict_SetItem(m, Ze, st, gG)
	a = m.M
	if Zf < sy {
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
	gH = Fn8271(m, a2, ss)
	a = m.M
	if gH == 0 {
		aZ = a2
		a0 = cl
		goto w
	}
	sB = 0
	Zg = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(Zg)+uint32(_consts[1])))
	Zi = m.Env.PyDict_SetItem(m, Zh, ss, gH)
	a = m.M
	if Zi < sB {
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
	gI = Fn8271(m, a2, sr)
	a = m.M
	if gI == 0 {
		aZ = a2
		a0 = cl
		goto w
	}
	sE = 0
	Zj = m.G1
	Zk = *(*int32)(unsafe.Add(a, uint32(Zj)+uint32(_consts[1])))
	Zl = m.Env.PyDict_SetItem(m, Zk, sr, gI)
	a = m.M
	if Zl < sE {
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
	gJ = Fn8271(m, a2, sq)
	a = m.M
	if gJ == 0 {
		aZ = a2
		a0 = cl
		goto w
	}
	Zm = m.G1
	Zn = *(*int32)(unsafe.Add(a, uint32(Zm)+uint32(_consts[1])))
	Zo = m.Env.PyDict_SetItem(m, Zn, sq, gJ)
	a = m.M
	if 0 <= Zo {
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
	U4 = 0
	aL = ew
	aM = U4
	aN = ex
	aO = ey
	aP = U4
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
	Zp = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Zp
	Zq = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[61])))
	sL = 1
	Zr = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[62])))
	eR = Fn8270(m, Zq, b+48, sL, Zr, sL)
	a = m.M
	if eR == 0 {
		x = 24
		t = b
		y = 1
		goto b
	}
	sM = 24
	Zs = m.G1
	sN = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[30])))
	gK = Fn8271(m, eR, sN)
	a = m.M
	if gK == 0 {
		aZ = eR
		a0 = sM
		goto w
	}
	Zt = m.G1
	Zu = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[1])))
	Zv = m.Env.PyDict_SetItem(m, Zu, sN, gK)
	a = m.M
	if !(0 <= Zv) {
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
	Zw = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Zw
	Zx = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Zx
	Zy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Zy
	Zz = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Zz
	ZA = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ZA
	ZB = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ZB
	ZC = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[69])))
	ZD = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[70])))
	gL = Fn8270(m, ZC, b+48, 6, ZD, 1)
	a = m.M
	if gL == 0 {
		x = 25
		t = b
		y = 1
		goto b
	}
	gM = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ZE
	ZF = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ZF
	ZG = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ZG
	ZH = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ZH
	ZI = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ZI
	ZJ = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ZJ
	nX = 0
hy:
	sS = *(*int32)(unsafe.Add(a, uint32(b+48+nX)))
	gN = Fn8271(m, gL, sS)
	a = m.M
	if gN == 0 {
		goto cm
	}
	ZK = m.G1
	ZL = *(*int32)(unsafe.Add(a, uint32(ZK)+uint32(_consts[1])))
	ZM = m.Env.PyDict_SetItem(m, ZL, sS, gN)
	a = m.M
	if ZM < 0 {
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
	ZN = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ZN
	ZO = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ZO
	ZP = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[73])))
	ZQ = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[74])))
	cm = Fn8270(m, ZP, b+48, 2, ZQ, 1)
	a = m.M
	if cm != 0 {
		goto hz
	}
	x = 26
	t = b
	y = 1
	goto b
aE:
	U3 = 0
	k1 = pF
	k2 = U3
	k3 = U3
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
	aaK = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aaK
	aaL = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[76])))
	tV = 1
	aaM = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[77])))
	eV = Fn8270(m, aaL, b+48, tV, aaM, tV)
	a = m.M
	if eV != 0 {
		goto hA
	}
	x = 34
	t = b
	y = 1
	goto b
cm:
	U5 = gL
	U6 = 0
	U7 = gN
	U8 = 25
	goto bY
hz:
	sY = m.G1
	sZ = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[72])))
	mn = 26
	s0 = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[71])))
	gO = Fn8271(m, cm, s0)
	a = m.M
	if gO == 0 {
		aZ = cm
		a0 = mn
		goto w
	}
	s1 = 0
	ZR = m.G1
	ZS = *(*int32)(unsafe.Add(a, uint32(ZR)+uint32(_consts[1])))
	ZT = m.Env.PyDict_SetItem(m, ZS, s0, gO)
	a = m.M
	if ZT < s1 {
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
	gP = Fn8271(m, cm, sZ)
	a = m.M
	if gP == 0 {
		aZ = cm
		a0 = mn
		goto w
	}
	ZU = m.G1
	ZV = *(*int32)(unsafe.Add(a, uint32(ZU)+uint32(_consts[1])))
	ZW = m.Env.PyDict_SetItem(m, ZV, sZ, gP)
	a = m.M
	if !(0 <= ZW) {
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
	ZX = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ZX
	a2p = *(*int64)(unsafe.Add(a, uint32(mo)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = a2p
	ZY = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[80])))
	ZZ = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[81])))
	bA = Fn8270(m, ZY, b+48, 3, ZZ, 1)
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
	gR = Fn8271(m, bA, ta)
	a = m.M
	if gR == 0 {
		aZ = bA
		a0 = gQ
		goto w
	}
	tb = 0
	Z0 = m.G1
	Z1 = *(*int32)(unsafe.Add(a, uint32(Z0)+uint32(_consts[1])))
	Z2 = m.Env.PyDict_SetItem(m, Z1, ta, gR)
	a = m.M
	if Z2 < tb {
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
	gS = Fn8271(m, bA, s9)
	a = m.M
	if gS == 0 {
		aZ = bA
		a0 = gQ
		goto w
	}
	te = 0
	Z3 = m.G1
	Z4 = *(*int32)(unsafe.Add(a, uint32(Z3)+uint32(_consts[1])))
	Z5 = m.Env.PyDict_SetItem(m, Z4, s9, gS)
	a = m.M
	if Z5 < te {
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
	gT = Fn8271(m, bA, s8)
	a = m.M
	if gT == 0 {
		aZ = bA
		a0 = gQ
		goto w
	}
	Z6 = m.G1
	Z7 = *(*int32)(unsafe.Add(a, uint32(Z6)+uint32(_consts[1])))
	Z8 = m.Env.PyDict_SetItem(m, Z7, s8, gT)
	a = m.M
	if !(0 <= Z8) {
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
	Z9 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z9
	aaa = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[84])))
	tl = 1
	aab = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[85])))
	eS = Fn8270(m, aaa, b+48, tl, aab, tl)
	a = m.M
	if eS == 0 {
		x = 28
		t = b
		y = 1
		goto b
	}
	tm = 28
	aac = m.G1
	tn = *(*int32)(unsafe.Add(a, uint32(aac)+uint32(_consts[83])))
	gU = Fn8271(m, eS, tn)
	a = m.M
	if gU == 0 {
		aZ = eS
		a0 = tm
		goto w
	}
	aad = m.G1
	aae = *(*int32)(unsafe.Add(a, uint32(aad)+uint32(_consts[1])))
	aaf = m.Env.PyDict_SetItem(m, aae, tn, gU)
	a = m.M
	if !(0 <= aaf) {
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
	aag = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aag
	aah = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aah
	aai = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[88])))
	aaj = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[89])))
	cn = Fn8270(m, aai, b+48, 2, aaj, 1)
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
	gV = Fn8271(m, cn, tu)
	a = m.M
	if gV == 0 {
		aZ = cn
		a0 = mq
		goto w
	}
	tv = 0
	aak = m.G1
	aal = *(*int32)(unsafe.Add(a, uint32(aak)+uint32(_consts[1])))
	aam = m.Env.PyDict_SetItem(m, aal, tu, gV)
	a = m.M
	if aam < tv {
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
	gW = Fn8271(m, cn, tt)
	a = m.M
	if gW == 0 {
		aZ = cn
		a0 = mq
		goto w
	}
	aan = m.G1
	aao = *(*int32)(unsafe.Add(a, uint32(aan)+uint32(_consts[1])))
	aap = m.Env.PyDict_SetItem(m, aao, tt, gW)
	a = m.M
	if !(0 <= aap) {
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
	aaq = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aaq
	aar = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[91])))
	tC = 1
	aas = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[92])))
	eT = Fn8270(m, aar, b+48, tC, aas, tC)
	a = m.M
	if eT == 0 {
		x = 30
		t = b
		y = 1
		goto b
	}
	tD = 30
	aat = m.G1
	tE = *(*int32)(unsafe.Add(a, uint32(aat)+uint32(_consts[90])))
	gX = Fn8271(m, eT, tE)
	a = m.M
	if gX == 0 {
		aZ = eT
		a0 = tD
		goto w
	}
	aau = m.G1
	aav = *(*int32)(unsafe.Add(a, uint32(aau)+uint32(_consts[1])))
	aaw = m.Env.PyDict_SetItem(m, aav, tE, gX)
	a = m.M
	if !(0 <= aaw) {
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
	aax = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aax
	aay = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[42])))
	tJ = 1
	aaz = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[94])))
	eU = Fn8270(m, aay, b+48, tJ, aaz, tJ)
	a = m.M
	if eU == 0 {
		x = 31
		t = b
		y = 1
		goto b
	}
	tK = 31
	aaA = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(aaA)+uint32(_consts[93])))
	gY = Fn8271(m, eU, tL)
	a = m.M
	if gY == 0 {
		pF = eU
		pG = tK
		goto aE
	}
	aaB = m.G1
	aaC = *(*int32)(unsafe.Add(a, uint32(aaB)+uint32(_consts[1])))
	aaD = m.Env.PyDict_SetItem(m, aaC, tL, gY)
	a = m.M
	if !(0 <= aaD) {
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
	aaE = m.G1
	aaF = *(*int32)(unsafe.Add(a, uint32(aaE)+uint32(_consts[31])))
	co = Fn8272(m, aaF)
	a = m.M
	if co == 0 {
		x = 33
		t = b
		y = 1
		goto b
	}
	aaG = m.G18
	if co == aaG {
		goto cH
	}
	aaH = m.G17
	if co == aaH {
		goto cH
	}
	aaI = m.G5
	if co != aaI {
		goto hB
	}
cH:
	aaJ = m.G18
	tS = base.B2i32(co == aaJ)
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
	aaY = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[1])))
	aaZ = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[95])))
	aa0 = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[96])))
	aa1 = m.Env.PyDict_SetItem(m, aaY, aaZ, aa0)
	a = m.M
	if 0 <= aa1 {
		goto hC
	}
	x = 38
	t = b
	y = 1
	goto b
hA:
	tW = 34
	aaN = m.G1
	tX = *(*int32)(unsafe.Add(a, uint32(aaN)+uint32(_consts[75])))
	gZ = Fn8271(m, eV, tX)
	a = m.M
	if gZ == 0 {
		pF = eV
		pG = tW
		goto aE
	}
	aaO = m.G1
	aaP = *(*int32)(unsafe.Add(a, uint32(aaO)+uint32(_consts[1])))
	aaQ = m.Env.PyDict_SetItem(m, aaP, tX, gZ)
	a = m.M
	if !(0 <= aaQ) {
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
	aaR = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aaR
	aaS = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[98])))
	t2 = 1
	aaT = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[99])))
	eW = Fn8270(m, aaS, b+48, t2, aaT, t2)
	a = m.M
	if eW == 0 {
		x = 35
		t = b
		y = 1
		goto b
	}
	t3 = 35
	aaU = m.G1
	t4 = *(*int32)(unsafe.Add(a, uint32(aaU)+uint32(_consts[97])))
	g0 = Fn8271(m, eW, t4)
	a = m.M
	if g0 == 0 {
		pF = eW
		pG = t3
		goto aE
	}
	aaV = m.G1
	aaW = *(*int32)(unsafe.Add(a, uint32(aaV)+uint32(_consts[1])))
	aaX = m.Env.PyDict_SetItem(m, aaW, t4, g0)
	a = m.M
	if !(0 <= aaX) {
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
	aa2 = m.G1
	aa3 = *(*int32)(unsafe.Add(a, uint32(aa2)+uint32(_consts[46])))
	g1 = Fn8272(m, aa3)
	a = m.M
	if g1 == 0 {
		x = 41
		t = b
		y = 1
		goto b
	}
	n5 = 0
	t9 = m.G1
	aa4 = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[1])))
	aa5 = *(*int32)(unsafe.Add(a, uint32(t9)+uint32(_consts[100])))
	aa6 = m.Env.PyDict_SetItem(m, aa4, aa5, g1)
	a = m.M
	if !(n5 <= aa6) {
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
	aa7 = m.G1
	aa8 = *(*int32)(unsafe.Add(a, uint32(aa7)+uint32(_consts[20])))
	dG = Fn8272(m, aa8)
	a = m.M
	if dG == 0 {
		x = 43
		t = b
		y = 1
		goto b
	}
	aa9 = m.G1
	uc = *(*int32)(unsafe.Add(a, uint32(aa9)+uint32(_consts[101])))
	aba = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	ud = *(*int32)(unsafe.Add(a, uint32(aba)+72))
	if ud == 0 {
		goto hD
	}
	abb = m.T0[ud].(func(*base.Module, int32, int32) int32)(m, dG, uc)
	a = m.M
	eX = abb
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
	abc = m.Env.PyObject_GetAttr(m, dG, uc)
	a = m.M
	eX = abc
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
	abd = m.G1
	abe = *(*int32)(unsafe.Add(a, uint32(abd)+uint32(_consts[102])))
	abf = m.Env.PyObject_RichCompare(m, eX, abe, int32(5))
	a = m.M
	uh = Fn8273(m, abf)
	a = m.M
	if ug <= uh {
		goto hG
	}
	di = eX
	dj = 43
	dk = ug
P:
	UI = di
	UJ = dj
	UK = 0
	UL = dk
hH:
	UM = 0
	UN = UM
	UO = UI
	UP = UM
	UQ = UJ
	UR = UK
	US = UL
hI:
	UT = 0
	UU = UN
	UV = UO
	UW = UT
	UX = UP
	UY = UT
	UZ = UQ
	U0 = UR
	U1 = US
hJ:
	U2 = 0
	A = U2
	B = UU
	C = UV
	D = UW
	E = UX
	F = U2
	G = UY
	H = UZ
	I = U0
	J = U1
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
	abg = m.G1
	abh = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[42])))
	g3 = Fn8270(m, abh, g2, g2, g2, g2)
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
	abB = m.G1
	abC = *(*int32)(unsafe.Add(a, uint32(abB)+uint32(_consts[49])))
	g7 = Fn8272(m, abC)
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
	abw = m.G1
	abx = *(*int32)(unsafe.Add(a, uint32(abw)+uint32(_consts[52])))
	g6 = Fn8272(m, abx)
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
	abi = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[1])))
	abj = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[42])))
	abk = m.Env.PyDict_SetItem(m, abi, abj, g3)
	a = m.M
	if !(0 <= abk) {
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
	abl = m.G1
	abm = *(*int32)(unsafe.Add(a, uint32(abl)+uint32(_consts[42])))
	dH = Fn8272(m, abm)
	a = m.M
	if dH == 0 {
		x = 46
		t = b
		y = 1
		goto b
	}
	abn = m.G1
	un = *(*int32)(unsafe.Add(a, uint32(abn)+uint32(_consts[52])))
	abo = *(*int32)(unsafe.Add(a, uint32(dH)+4))
	uo = *(*int32)(unsafe.Add(a, uint32(abo)+72))
	if uo == 0 {
		goto hO
	}
	abp = m.T0[uo].(func(*base.Module, int32, int32) int32)(m, dH, un)
	a = m.M
	dI = abp
hP:
	if dI != 0 {
		goto hQ
	}
	di = dH
	dj = 46
	dk = g2
	goto P
hO:
	abq = m.Env.PyObject_GetAttr(m, dH, un)
	a = m.M
	dI = abq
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
	abr = m.G1
	abs = *(*int32)(unsafe.Add(a, uint32(abr)+uint32(_consts[52])))
	g4 = Fn8272(m, abs)
	a = m.M
	if g4 == 0 {
		ne = dI
		nf = ur
		ng = 46
		goto aD
	}
	g5 = Fn8274(m, dI, g4)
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
	abt = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[1])))
	abu = *(*int32)(unsafe.Add(a, uint32(ux)+uint32(_consts[103])))
	abv = m.Env.PyDict_SetItem(m, abt, abu, g5)
	a = m.M
	if !(uw <= abv) {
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
	aby = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[1])))
	abz = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[103])))
	abA = m.Env.PyDict_SetItem(m, aby, abz, g6)
	a = m.M
	if !(uA <= abA) {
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
	L = Fn8275(m, a7)
	a = m.M
	if L == 0 {
		UI = a7
		UJ = 51
		UK = 0
		UL = a7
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
		U9 = L
		Va = uK
		Vb = a7
		Vc = uK
		Vd = ai
		goto bX
	}
	abD = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(abD)+uint32(_consts[104])))
	abF = m.G17
	abG = m.Env.PyDict_SetItem(m, N, abE, abF)
	a = m.M
	if abG < 0 {
		goto cV
	}
	Q = Fn8276(m, L, N)
	a = m.M
	if Q == 0 {
		goto cV
	}
	n6 = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[105])))
	abH = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[106])))
	abI = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[107])))
	P = Fn8277(m, Q, L, uL, uL, N, abH, abI)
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
	abJ = m.G1
	abK = m.Env.PyDict_SetItemString(m, P, abJ+96495, a7)
	a = m.M
	if abK < 0 {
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
	abL = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[108])))
	abM = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[109])))
	abN = m.Env.PyDict_SetItem(m, w, abL, abM)
	a = m.M
	if abN < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uP = m.G1
	abO = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[110])))
	abP = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[111])))
	abQ = m.Env.PyDict_SetItem(m, w, abO, abP)
	a = m.M
	if abQ < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uQ = m.G1
	abR = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[112])))
	abS = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[113])))
	abT = m.Env.PyDict_SetItem(m, w, abR, abS)
	a = m.M
	if abT < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uR = m.G1
	abU = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[114])))
	abV = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[115])))
	abW = m.Env.PyDict_SetItem(m, w, abU, abV)
	a = m.M
	if abW < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uS = m.G1
	abX = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[116])))
	abY = *(*int32)(unsafe.Add(a, uint32(uS)+uint32(_consts[117])))
	abZ = m.Env.PyDict_SetItem(m, w, abX, abY)
	a = m.M
	if abZ < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uT = m.G1
	ab0 = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[118])))
	ab1 = *(*int32)(unsafe.Add(a, uint32(uT)+uint32(_consts[113])))
	ab2 = m.Env.PyDict_SetItem(m, w, ab0, ab1)
	a = m.M
	if ab2 < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uU = m.G1
	ab3 = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[119])))
	ab4 = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[113])))
	ab5 = m.Env.PyDict_SetItem(m, w, ab3, ab4)
	a = m.M
	if ab5 < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uV = m.G1
	ab6 = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[120])))
	ab7 = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[121])))
	ab8 = m.Env.PyDict_SetItem(m, w, ab6, ab7)
	a = m.M
	if ab8 < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uW = m.G1
	ab9 = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[122])))
	aca = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[113])))
	acb = m.Env.PyDict_SetItem(m, w, ab9, aca)
	a = m.M
	if acb < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uX = m.G1
	acc = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[123])))
	acd = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[124])))
	ace = m.Env.PyDict_SetItem(m, w, acc, acd)
	a = m.M
	if ace < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uY = m.G1
	acf = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[125])))
	acg = *(*int32)(unsafe.Add(a, uint32(uY)+uint32(_consts[126])))
	ach = m.Env.PyDict_SetItem(m, w, acf, acg)
	a = m.M
	if ach < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	uZ = m.G1
	aci = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[127])))
	acj = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[128])))
	ack = m.Env.PyDict_SetItem(m, w, aci, acj)
	a = m.M
	if ack < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u0 = m.G1
	acl = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[129])))
	acm = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[130])))
	acn = m.Env.PyDict_SetItem(m, w, acl, acm)
	a = m.M
	if acn < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u1 = m.G1
	aco = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[131])))
	acp = *(*int32)(unsafe.Add(a, uint32(u1)+uint32(_consts[132])))
	acq = m.Env.PyDict_SetItem(m, w, aco, acp)
	a = m.M
	if acq < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u2 = m.G1
	acr = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[133])))
	acs = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[134])))
	act = m.Env.PyDict_SetItem(m, w, acr, acs)
	a = m.M
	if act < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u3 = m.G1
	acu = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[135])))
	acv = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[136])))
	acw = m.Env.PyDict_SetItem(m, w, acu, acv)
	a = m.M
	if acw < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u4 = m.G1
	acx = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[137])))
	acy = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[138])))
	acz = m.Env.PyDict_SetItem(m, w, acx, acy)
	a = m.M
	if acz < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u5 = m.G1
	acA = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[139])))
	acB = *(*int32)(unsafe.Add(a, uint32(u5)+uint32(_consts[126])))
	acC = m.Env.PyDict_SetItem(m, w, acA, acB)
	a = m.M
	if acC < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u6 = m.G1
	acD = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[140])))
	acE = *(*int32)(unsafe.Add(a, uint32(u6)+uint32(_consts[115])))
	acF = m.Env.PyDict_SetItem(m, w, acD, acE)
	a = m.M
	if acF < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u7 = m.G1
	acG = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[141])))
	acH = *(*int32)(unsafe.Add(a, uint32(u7)+uint32(_consts[115])))
	acI = m.Env.PyDict_SetItem(m, w, acG, acH)
	a = m.M
	if acI < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u8 = m.G1
	acJ = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[142])))
	acK = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[143])))
	acL = m.Env.PyDict_SetItem(m, w, acJ, acK)
	a = m.M
	if acL < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	u9 = m.G1
	acM = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[144])))
	acN = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[126])))
	acO = m.Env.PyDict_SetItem(m, w, acM, acN)
	a = m.M
	if acO < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	va = m.G1
	acP = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[145])))
	acQ = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[115])))
	acR = m.Env.PyDict_SetItem(m, w, acP, acQ)
	a = m.M
	if acR < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vb = m.G1
	acS = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[146])))
	acT = *(*int32)(unsafe.Add(a, uint32(vb)+uint32(_consts[115])))
	acU = m.Env.PyDict_SetItem(m, w, acS, acT)
	a = m.M
	if acU < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vc = m.G1
	acV = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[147])))
	acW = *(*int32)(unsafe.Add(a, uint32(vc)+uint32(_consts[148])))
	acX = m.Env.PyDict_SetItem(m, w, acV, acW)
	a = m.M
	if acX < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vd = m.G1
	acY = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[149])))
	acZ = *(*int32)(unsafe.Add(a, uint32(vd)+uint32(_consts[150])))
	ac0 = m.Env.PyDict_SetItem(m, w, acY, acZ)
	a = m.M
	if ac0 < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	ve = m.G1
	ac1 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[52])))
	ac2 = *(*int32)(unsafe.Add(a, uint32(ve)+uint32(_consts[151])))
	ac3 = m.Env.PyDict_SetItem(m, w, ac1, ac2)
	a = m.M
	if ac3 < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vf = m.G1
	ac4 = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[152])))
	ac5 = *(*int32)(unsafe.Add(a, uint32(vf)+uint32(_consts[153])))
	ac6 = m.Env.PyDict_SetItem(m, w, ac4, ac5)
	a = m.M
	if ac6 < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vg = m.G1
	ac7 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[154])))
	ac8 = *(*int32)(unsafe.Add(a, uint32(vg)+uint32(_consts[126])))
	ac9 = m.Env.PyDict_SetItem(m, w, ac7, ac8)
	a = m.M
	if ac9 < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vh = m.G1
	ada = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[155])))
	adb = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[126])))
	adc = m.Env.PyDict_SetItem(m, w, ada, adb)
	a = m.M
	if adc < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vi = m.G1
	add = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[156])))
	ade = *(*int32)(unsafe.Add(a, uint32(vi)+uint32(_consts[157])))
	adf = m.Env.PyDict_SetItem(m, w, add, ade)
	a = m.M
	if adf < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vj = m.G1
	adg = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[158])))
	adh = *(*int32)(unsafe.Add(a, uint32(vj)+uint32(_consts[126])))
	adi = m.Env.PyDict_SetItem(m, w, adg, adh)
	a = m.M
	if adi < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vk = m.G1
	adj = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[159])))
	adk = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[126])))
	adl = m.Env.PyDict_SetItem(m, w, adj, adk)
	a = m.M
	if adl < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vl = m.G1
	adm = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[160])))
	adn = *(*int32)(unsafe.Add(a, uint32(vl)+uint32(_consts[126])))
	ado = m.Env.PyDict_SetItem(m, w, adm, adn)
	a = m.M
	if ado < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vm = m.G1
	adp = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[161])))
	adq = *(*int32)(unsafe.Add(a, uint32(vm)+uint32(_consts[126])))
	adr = m.Env.PyDict_SetItem(m, w, adp, adq)
	a = m.M
	if adr < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	vn = m.G1
	ads = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[162])))
	adt = *(*int32)(unsafe.Add(a, uint32(vn)+uint32(_consts[126])))
	adu = m.Env.PyDict_SetItem(m, w, ads, adt)
	a = m.M
	if adu < 0 {
		ao = L
		ap = w
		aq = P
		ar = ai
		as = Q
		at = N
		goto e
	}
	adv = *(*int32)(unsafe.Add(a, uint32(P)+4))
	adw = m.G16
	adx = m.G1
	vo = *(*int32)(unsafe.Add(a, uint32(adx)+uint32(_consts[163])))
	if adv != adw {
		goto hT
	}
	ady = m.Env.PyDict_SetItem(m, P, vo, w)
	a = m.M
	vp = ady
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
	adA = m.G1
	adB = *(*int32)(unsafe.Add(a, uint32(adA)+uint32(_consts[105])))
	eZ = Fn8278(m, Q, adB, L, P, N)
	a = m.M
	if eZ == 0 {
		goto cX
	}
	adC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eZ)
	a = m.M
	vs = m.G1
	adD = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[1])))
	adE = *(*int32)(unsafe.Add(a, uint32(vs)+uint32(_consts[105])))
	adF = m.Env.PyDict_SetItem(m, adD, adE, eZ)
	a = m.M
	if 0 <= adF {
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
	adz = m.Env.PyObject_SetItem(m, P, vo, w)
	a = m.M
	vp = adz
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
	adG = m.G1
	adH = *(*int32)(unsafe.Add(a, uint32(adG)+uint32(_consts[49])))
	g8 = Fn8272(m, adH)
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
	a9 = Fn8275(m, a3)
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
	adI = m.G1
	adJ = *(*int32)(unsafe.Add(a, uint32(adI)+uint32(_consts[164])))
	adK = m.G18
	adL = m.Env.PyDict_SetItem(m, bu, adJ, adK)
	a = m.M
	if adL < n7 {
		px = bu
		py = n7
		pz = dJ
		pA = a9
		pB = a3
		goto aG
	}
	bW = Fn8276(m, a9, bu)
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
	adM = *(*int32)(unsafe.Add(a, uint32(vJ)+uint32(_consts[106])))
	bx = Fn8277(m, bW, a9, vK, vK, bu, adM, 0)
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
	adN = m.G1
	adO = m.Env.PyDict_SetItemString(m, bx, adN+96495, a3)
	a = m.M
	if adO < 0 {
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
	Uu = bu
	Uv = bx
	Uw = bW
	Ux = 0
	Uy = dJ
	Uz = a9
hZ:
	pp = Uu
	pq = 0
	pr = Uv
	ps = Uw
	pt = Ux
	pu = Uy
	pv = Uz
c7:
	UA = pp
	UB = pq
	UC = pr
	UD = ps
	UE = pt
	UF = 0
	UG = pu
	UH = pv
h0:
	pw = 0
	f = UA
	i = UB
	j = pw
	k = UC
	l = pw
	n = UD
	o = UE
	p = UF
	q = UG
	r = UH
	s = pw
	goto a
hY:
	vN = m.G1
	adP = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[108])))
	adQ = *(*int32)(unsafe.Add(a, uint32(vN)+uint32(_consts[166])))
	adR = m.Env.PyDict_SetItem(m, cp, adP, adQ)
	a = m.M
	if adR < 0 {
		goto af
	}
	vO = m.G1
	adS = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[167])))
	adT = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[168])))
	adU = m.Env.PyDict_SetItem(m, cp, adS, adT)
	a = m.M
	if adU < 0 {
		goto af
	}
	vP = m.G1
	adV = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[169])))
	adW = *(*int32)(unsafe.Add(a, uint32(vP)+uint32(_consts[170])))
	adX = m.Env.PyDict_SetItem(m, cp, adV, adW)
	a = m.M
	if adX < 0 {
		goto af
	}
	adY = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	adZ = m.G16
	ad0 = m.G1
	vQ = *(*int32)(unsafe.Add(a, uint32(ad0)+uint32(_consts[163])))
	if adY != adZ {
		goto h1
	}
	ad1 = m.Env.PyDict_SetItem(m, bx, vQ, cp)
	a = m.M
	vR = ad1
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
	ad3 = m.G1
	ad4 = *(*int32)(unsafe.Add(a, uint32(ad3)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad4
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
	ad5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e1)
	a = m.M
	vV = m.G1
	ad6 = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[1])))
	ad7 = *(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[165])))
	ad8 = m.Env.PyDict_SetItem(m, ad6, ad7, e1)
	a = m.M
	if 0 <= ad8 {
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
	ad2 = m.Env.PyObject_SetItem(m, bx, vQ, cp)
	a = m.M
	vR = ad2
	goto h2
d:
	Ut = 0
	pp = U
	pq = Ut
	pr = V
	ps = W
	pt = Ut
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
	ad9 = m.G1
	aea = *(*int32)(unsafe.Add(a, uint32(ad9)+uint32(_consts[66])))
	dK = Fn8272(m, aea)
	a = m.M
	if dK == 0 {
		x = 99
		t = b
		y = 1
		goto b
	}
	aeb = m.G1
	v6 = *(*int32)(unsafe.Add(a, uint32(aeb)+uint32(_consts[171])))
	aec = *(*int32)(unsafe.Add(a, uint32(dK)+4))
	v7 = *(*int32)(unsafe.Add(a, uint32(aec)+72))
	if v7 == 0 {
		goto h4
	}
	aed = m.T0[v7].(func(*base.Module, int32, int32) int32)(m, dK, v6)
	a = m.M
	e2 = aed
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
	aee = m.Env.PyObject_GetAttr(m, dK, v6)
	a = m.M
	e2 = aee
	goto h5
h8:
	n8 = m.G1
	wm = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[172])))
	aef = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[106])))
	aeg = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[173])))
	c = Fn8277(m, e, d, wm, wm, 0, aef, aeg)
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
	d = Fn8275(m, ba)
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
	e = Fn8279(m, wh, d)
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
	aeh = m.G1
	aei = m.Env.PyDict_SetItemString(m, c, aeh+96495, ba)
	a = m.M
	if !(0 <= aei) {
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
	aej = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[108])))
	aek = *(*int32)(unsafe.Add(a, uint32(wp)+uint32(_consts[166])))
	ael = m.Env.PyDict_SetItem(m, aC, aej, aek)
	a = m.M
	if ael < 0 {
		goto r
	}
	wq = m.G1
	aem = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[174])))
	aen = *(*int32)(unsafe.Add(a, uint32(wq)+uint32(_consts[33])))
	aeo = m.Env.PyDict_SetItem(m, aC, aem, aen)
	a = m.M
	if aeo < 0 {
		goto r
	}
	wr = m.G1
	aep = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[110])))
	aeq = *(*int32)(unsafe.Add(a, uint32(wr)+uint32(_consts[111])))
	aer = m.Env.PyDict_SetItem(m, aC, aep, aeq)
	a = m.M
	if aer < 0 {
		goto r
	}
	ws = m.G1
	aes = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[112])))
	aet = *(*int32)(unsafe.Add(a, uint32(ws)+uint32(_consts[113])))
	aeu = m.Env.PyDict_SetItem(m, aC, aes, aet)
	a = m.M
	if aeu < 0 {
		goto r
	}
	wt = m.G1
	aev = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[114])))
	aew = *(*int32)(unsafe.Add(a, uint32(wt)+uint32(_consts[115])))
	aex = m.Env.PyDict_SetItem(m, aC, aev, aew)
	a = m.M
	if aex < 0 {
		goto r
	}
	wu = m.G1
	aey = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[116])))
	aez = *(*int32)(unsafe.Add(a, uint32(wu)+uint32(_consts[117])))
	aeA = m.Env.PyDict_SetItem(m, aC, aey, aez)
	a = m.M
	if aeA < 0 {
		goto r
	}
	wv = m.G1
	aeB = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[118])))
	aeC = *(*int32)(unsafe.Add(a, uint32(wv)+uint32(_consts[113])))
	aeD = m.Env.PyDict_SetItem(m, aC, aeB, aeC)
	a = m.M
	if aeD < 0 {
		goto r
	}
	ww = m.G1
	aeE = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[119])))
	aeF = *(*int32)(unsafe.Add(a, uint32(ww)+uint32(_consts[113])))
	aeG = m.Env.PyDict_SetItem(m, aC, aeE, aeF)
	a = m.M
	if aeG < 0 {
		goto r
	}
	wx = m.G1
	aeH = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[120])))
	aeI = *(*int32)(unsafe.Add(a, uint32(wx)+uint32(_consts[121])))
	aeJ = m.Env.PyDict_SetItem(m, aC, aeH, aeI)
	a = m.M
	if aeJ < 0 {
		goto r
	}
	wy = m.G1
	aeK = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[122])))
	aeL = *(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[113])))
	aeM = m.Env.PyDict_SetItem(m, aC, aeK, aeL)
	a = m.M
	if aeM < 0 {
		goto r
	}
	wz = m.G1
	aeN = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[123])))
	aeO = *(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[124])))
	aeP = m.Env.PyDict_SetItem(m, aC, aeN, aeO)
	a = m.M
	if aeP < 0 {
		goto r
	}
	wA = m.G1
	aeQ = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[125])))
	aeR = *(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[126])))
	aeS = m.Env.PyDict_SetItem(m, aC, aeQ, aeR)
	a = m.M
	if aeS < 0 {
		goto r
	}
	wB = m.G1
	aeT = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[127])))
	aeU = *(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[128])))
	aeV = m.Env.PyDict_SetItem(m, aC, aeT, aeU)
	a = m.M
	if aeV < 0 {
		goto r
	}
	wC = m.G1
	aeW = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[149])))
	aeX = *(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[150])))
	aeY = m.Env.PyDict_SetItem(m, aC, aeW, aeX)
	a = m.M
	if aeY < 0 {
		goto r
	}
	wD = m.G1
	aeZ = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[52])))
	ae0 = *(*int32)(unsafe.Add(a, uint32(wD)+uint32(_consts[151])))
	ae1 = m.Env.PyDict_SetItem(m, aC, aeZ, ae0)
	a = m.M
	if ae1 < 0 {
		goto r
	}
	wE = m.G1
	ae2 = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[152])))
	ae3 = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[153])))
	ae4 = m.Env.PyDict_SetItem(m, aC, ae2, ae3)
	a = m.M
	if ae4 < 0 {
		goto r
	}
	wF = m.G1
	ae5 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[154])))
	ae6 = *(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[126])))
	ae7 = m.Env.PyDict_SetItem(m, aC, ae5, ae6)
	a = m.M
	if ae7 < 0 {
		goto r
	}
	wG = m.G1
	ae8 = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[155])))
	ae9 = *(*int32)(unsafe.Add(a, uint32(wG)+uint32(_consts[126])))
	afa = m.Env.PyDict_SetItem(m, aC, ae8, ae9)
	a = m.M
	if afa < 0 {
		goto r
	}
	wH = m.G1
	afb = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[156])))
	afc = *(*int32)(unsafe.Add(a, uint32(wH)+uint32(_consts[157])))
	afd = m.Env.PyDict_SetItem(m, aC, afb, afc)
	a = m.M
	if afd < 0 {
		goto r
	}
	wI = m.G1
	afe = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[158])))
	aff = *(*int32)(unsafe.Add(a, uint32(wI)+uint32(_consts[126])))
	afg = m.Env.PyDict_SetItem(m, aC, afe, aff)
	a = m.M
	if afg < 0 {
		goto r
	}
	wJ = m.G1
	afh = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[159])))
	afi = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[126])))
	afj = m.Env.PyDict_SetItem(m, aC, afh, afi)
	a = m.M
	if afj < 0 {
		goto r
	}
	wK = m.G1
	afk = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[160])))
	afl = *(*int32)(unsafe.Add(a, uint32(wK)+uint32(_consts[126])))
	afm = m.Env.PyDict_SetItem(m, aC, afk, afl)
	a = m.M
	if afm < 0 {
		goto r
	}
	wL = m.G1
	afn = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[167])))
	afo = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[168])))
	afp = m.Env.PyDict_SetItem(m, aC, afn, afo)
	a = m.M
	if afp < 0 {
		goto r
	}
	wM = m.G1
	afq = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[175])))
	afr = *(*int32)(unsafe.Add(a, uint32(wM)+uint32(_consts[176])))
	afs = m.Env.PyDict_SetItem(m, aC, afq, afr)
	a = m.M
	if afs < 0 {
		goto r
	}
	aft = *(*int32)(unsafe.Add(a, uint32(c)+4))
	afu = m.G16
	afv = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(afv)+uint32(_consts[163])))
	if aft != afu {
		goto ic
	}
	afw = m.Env.PyDict_SetItem(m, c, wN, aC)
	a = m.M
	wO = afw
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
	afy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	afz = m.G16
	wR = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[177])))
	wT = *(*int32)(unsafe.Add(a, uint32(wR)+uint32(_consts[178])))
	if afy != afz {
		goto ie
	}
	afA = m.Env.PyDict_SetItem(m, c, wT, wS)
	a = m.M
	wU = afA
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
	afx = m.Env.PyObject_SetItem(m, c, wN, aC)
	a = m.M
	wO = afx
	goto id
ie:
	afB = m.Env.PyObject_SetItem(m, c, wT, wS)
	a = m.M
	wU = afB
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
	afC = m.G1
	afD = *(*int32)(unsafe.Add(a, uint32(afC)+uint32(_consts[30])))
	dL = Fn8272(m, afD)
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
	afE = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(afE)+uint32(_consts[179])))
	afF = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	wX = *(*int32)(unsafe.Add(a, uint32(afF)+72))
	if wX == 0 {
		goto ii
	}
	afG = m.T0[wX].(func(*base.Module, int32, int32) int32)(m, dL, wW)
	a = m.M
	e4 = afG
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
	afH = m.Env.PyObject_GetAttr(m, dL, wW)
	a = m.M
	e4 = afH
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
	afI = m.G1
	afJ = *(*int32)(unsafe.Add(a, uint32(afI)+uint32(_consts[139])))
	afK = m.Env.PyDict_SetItem(m, K, afJ, e4)
	a = m.M
	if !(0 <= afK) {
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
	afL = m.G1
	afM = *(*int32)(unsafe.Add(a, uint32(afL)+uint32(_consts[43])))
	dM = Fn8272(m, afM)
	a = m.M
	if dM == 0 {
		U = e
		V = c
		W = d
		X = 204
		Y = K
		goto d
	}
	afN = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(afN)+uint32(_consts[180])))
	afO = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	w3 = *(*int32)(unsafe.Add(a, uint32(afO)+72))
	if w3 == 0 {
		goto il
	}
	afP = m.T0[w3].(func(*base.Module, int32, int32) int32)(m, dM, w2)
	a = m.M
	e5 = afP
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
	afQ = m.Env.PyObject_GetAttr(m, dM, w2)
	a = m.M
	e5 = afQ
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
	afR = m.G1
	afS = *(*int32)(unsafe.Add(a, uint32(afR)+uint32(_consts[129])))
	afT = m.Env.PyDict_SetItem(m, K, afS, e5)
	a = m.M
	if !(0 <= afT) {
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
	afU = m.G1
	afV = *(*int32)(unsafe.Add(a, uint32(afU)+uint32(_consts[43])))
	dN = Fn8272(m, afV)
	a = m.M
	if dN == 0 {
		U = e
		V = c
		W = d
		X = 205
		Y = K
		goto d
	}
	afW = m.G1
	w8 = *(*int32)(unsafe.Add(a, uint32(afW)+uint32(_consts[181])))
	afX = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	w9 = *(*int32)(unsafe.Add(a, uint32(afX)+72))
	if w9 == 0 {
		goto io
	}
	afY = m.T0[w9].(func(*base.Module, int32, int32) int32)(m, dN, w8)
	a = m.M
	e6 = afY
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
	afZ = m.Env.PyObject_GetAttr(m, dN, w8)
	a = m.M
	e6 = afZ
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
	af0 = m.G1
	af1 = *(*int32)(unsafe.Add(a, uint32(af0)+uint32(_consts[131])))
	af2 = m.Env.PyDict_SetItem(m, K, af1, e6)
	a = m.M
	if !(0 <= af2) {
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
	af3 = m.G1
	af4 = *(*int32)(unsafe.Add(a, uint32(af3)+uint32(_consts[43])))
	dO = Fn8272(m, af4)
	a = m.M
	if dO == 0 {
		U = e
		V = c
		W = d
		X = 206
		Y = K
		goto d
	}
	af5 = m.G1
	xe = *(*int32)(unsafe.Add(a, uint32(af5)+uint32(_consts[182])))
	af6 = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	xf = *(*int32)(unsafe.Add(a, uint32(af6)+72))
	if xf == 0 {
		goto ir
	}
	af7 = m.T0[xf].(func(*base.Module, int32, int32) int32)(m, dO, xe)
	a = m.M
	e7 = af7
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
	af8 = m.Env.PyObject_GetAttr(m, dO, xe)
	a = m.M
	e7 = af8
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
	af9 = m.G1
	aga = *(*int32)(unsafe.Add(a, uint32(af9)+uint32(_consts[133])))
	agb = m.Env.PyDict_SetItem(m, K, aga, e7)
	a = m.M
	if !(0 <= agb) {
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
	agc = m.G1
	agd = *(*int32)(unsafe.Add(a, uint32(agc)+uint32(_consts[43])))
	dP = Fn8272(m, agd)
	a = m.M
	if dP == 0 {
		U = e
		V = c
		W = d
		X = 207
		Y = K
		goto d
	}
	age = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(age)+uint32(_consts[183])))
	agf = *(*int32)(unsafe.Add(a, uint32(dP)+4))
	xl = *(*int32)(unsafe.Add(a, uint32(agf)+72))
	if xl == 0 {
		goto iu
	}
	agg = m.T0[xl].(func(*base.Module, int32, int32) int32)(m, dP, xk)
	a = m.M
	e8 = agg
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
	agh = m.Env.PyObject_GetAttr(m, dP, xk)
	a = m.M
	e8 = agh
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
	agi = m.G1
	agj = *(*int32)(unsafe.Add(a, uint32(agi)+uint32(_consts[135])))
	agk = m.Env.PyDict_SetItem(m, K, agj, e8)
	a = m.M
	if !(0 <= agk) {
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
	agl = m.G1
	agm = *(*int32)(unsafe.Add(a, uint32(agl)+uint32(_consts[43])))
	dQ = Fn8272(m, agm)
	a = m.M
	if dQ == 0 {
		U = e
		V = c
		W = d
		X = 208
		Y = K
		goto d
	}
	agn = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(agn)+uint32(_consts[184])))
	ago = *(*int32)(unsafe.Add(a, uint32(dQ)+4))
	xr = *(*int32)(unsafe.Add(a, uint32(ago)+72))
	if xr == 0 {
		goto ix
	}
	agp = m.T0[xr].(func(*base.Module, int32, int32) int32)(m, dQ, xq)
	a = m.M
	e9 = agp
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
	agq = m.Env.PyObject_GetAttr(m, dQ, xq)
	a = m.M
	e9 = agq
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
	agr = m.G1
	ags = *(*int32)(unsafe.Add(a, uint32(agr)+uint32(_consts[137])))
	agt = m.Env.PyDict_SetItem(m, K, ags, e9)
	a = m.M
	if !(0 <= agt) {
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
	agu = m.G1
	agv = *(*int32)(unsafe.Add(a, uint32(agu)+uint32(_consts[43])))
	dR = Fn8272(m, agv)
	a = m.M
	if dR == 0 {
		U = e
		V = c
		W = d
		X = 209
		Y = K
		goto d
	}
	agw = m.G1
	xw = *(*int32)(unsafe.Add(a, uint32(agw)+uint32(_consts[185])))
	agx = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	xx = *(*int32)(unsafe.Add(a, uint32(agx)+72))
	if xx == 0 {
		goto iA
	}
	agy = m.T0[xx].(func(*base.Module, int32, int32) int32)(m, dR, xw)
	a = m.M
	fa = agy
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
	agz = m.Env.PyObject_GetAttr(m, dR, xw)
	a = m.M
	fa = agz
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
	agA = m.G1
	agB = *(*int32)(unsafe.Add(a, uint32(agA)+uint32(_consts[140])))
	agC = m.Env.PyDict_SetItem(m, K, agB, fa)
	a = m.M
	if !(0 <= agC) {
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
	agD = m.G1
	agE = *(*int32)(unsafe.Add(a, uint32(agD)+uint32(_consts[43])))
	dS = Fn8272(m, agE)
	a = m.M
	if dS == 0 {
		U = e
		V = c
		W = d
		X = 210
		Y = K
		goto d
	}
	agF = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(agF)+uint32(_consts[186])))
	agG = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	xD = *(*int32)(unsafe.Add(a, uint32(agG)+72))
	if xD == 0 {
		goto iD
	}
	agH = m.T0[xD].(func(*base.Module, int32, int32) int32)(m, dS, xC)
	a = m.M
	fb = agH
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
	agI = m.Env.PyObject_GetAttr(m, dS, xC)
	a = m.M
	fb = agI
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
	agJ = m.G1
	agK = *(*int32)(unsafe.Add(a, uint32(agJ)+uint32(_consts[141])))
	agL = m.Env.PyDict_SetItem(m, K, agK, fb)
	a = m.M
	if !(0 <= agL) {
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
	agM = m.G1
	agN = *(*int32)(unsafe.Add(a, uint32(agM)+uint32(_consts[142])))
	agO = m.G5
	agP = m.Env.PyDict_SetItem(m, K, agN, agO)
	a = m.M
	if agP < 0 {
		goto X
	}
	agQ = m.G1
	agR = *(*int32)(unsafe.Add(a, uint32(agQ)+uint32(_consts[30])))
	dT = Fn8272(m, agR)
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
	agS = m.G1
	xI = *(*int32)(unsafe.Add(a, uint32(agS)+uint32(_consts[187])))
	agT = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	xJ = *(*int32)(unsafe.Add(a, uint32(agT)+72))
	if xJ == 0 {
		goto iH
	}
	agU = m.T0[xJ].(func(*base.Module, int32, int32) int32)(m, dT, xI)
	a = m.M
	fc = agU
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
	agV = m.Env.PyObject_GetAttr(m, dT, xI)
	a = m.M
	fc = agV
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
	agW = m.G1
	agX = *(*int32)(unsafe.Add(a, uint32(agW)+uint32(_consts[144])))
	agY = m.Env.PyDict_SetItem(m, K, agX, fc)
	a = m.M
	if !(0 <= agY) {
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
	agZ = m.G1
	ag0 = *(*int32)(unsafe.Add(a, uint32(agZ)+uint32(_consts[145])))
	ag1 = m.G5
	ag2 = m.Env.PyDict_SetItem(m, K, ag0, ag1)
	a = m.M
	if ag2 < 0 {
		goto X
	}
	ag3 = m.G1
	ag4 = *(*int32)(unsafe.Add(a, uint32(ag3)+uint32(_consts[146])))
	ag5 = m.G5
	ag6 = m.Env.PyDict_SetItem(m, K, ag4, ag5)
	a = m.M
	if ag6 < 0 {
		goto X
	}
	ag7 = m.G1
	ag8 = *(*int32)(unsafe.Add(a, uint32(ag7)+uint32(_consts[147])))
	ag9 = m.G5
	aha = m.Env.PyDict_SetItem(m, K, ag8, ag9)
	a = m.M
	if aha < 0 {
		goto X
	}
	ahb = m.G1
	ahc = *(*int32)(unsafe.Add(a, uint32(ahb)+uint32(_consts[161])))
	ahd = m.G5
	ahe = m.Env.PyDict_SetItem(m, K, ahc, ahd)
	a = m.M
	if ahe < 0 {
		goto X
	}
	ahf = m.G1
	ahg = *(*int32)(unsafe.Add(a, uint32(ahf)+uint32(_consts[30])))
	dU = Fn8272(m, ahg)
	a = m.M
	if dU == 0 {
		U = e
		V = c
		W = d
		X = 217
		Y = K
		goto d
	}
	ahh = m.G1
	xO = *(*int32)(unsafe.Add(a, uint32(ahh)+uint32(_consts[188])))
	ahi = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	xP = *(*int32)(unsafe.Add(a, uint32(ahi)+72))
	if xP == 0 {
		goto iK
	}
	ahj = m.T0[xP].(func(*base.Module, int32, int32) int32)(m, dU, xO)
	a = m.M
	fd = ahj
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
	ahk = m.Env.PyObject_GetAttr(m, dU, xO)
	a = m.M
	fd = ahk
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
	ahl = m.G1
	ahm = *(*int32)(unsafe.Add(a, uint32(ahl)+uint32(_consts[162])))
	ahn = m.Env.PyDict_SetItem(m, K, ahm, fd)
	a = m.M
	if !(0 <= ahn) {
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
	aho = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ahp = m.G16
	ahq = m.G1
	xU = *(*int32)(unsafe.Add(a, uint32(ahq)+uint32(_consts[175])))
	if aho != ahp {
		goto iN
	}
	ahr = m.Env.PyDict_SetItem(m, c, xU, K)
	a = m.M
	xV = ahr
iO:
	xW = 0
	if xW <= xV {
		goto iP
	}
	Uu = e
	Uv = c
	Uw = d
	Ux = xW
	Uy = 202
	Uz = K
	goto hZ
iN:
	ahs = m.Env.PyObject_SetItem(m, c, xU, K)
	a = m.M
	xV = ahs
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
	aht = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[108])))
	ahu = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[166])))
	ahv = m.Env.PyDict_SetItem(m, u, aht, ahu)
	a = m.M
	if ahv < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x0 = m.G1
	ahw = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[174])))
	ahx = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[33])))
	ahy = m.Env.PyDict_SetItem(m, u, ahw, ahx)
	a = m.M
	if ahy < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x1 = m.G1
	ahz = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[110])))
	ahA = *(*int32)(unsafe.Add(a, uint32(x1)+uint32(_consts[111])))
	ahB = m.Env.PyDict_SetItem(m, u, ahz, ahA)
	a = m.M
	if ahB < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x2 = m.G1
	ahC = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[112])))
	ahD = *(*int32)(unsafe.Add(a, uint32(x2)+uint32(_consts[113])))
	ahE = m.Env.PyDict_SetItem(m, u, ahC, ahD)
	a = m.M
	if ahE < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x3 = m.G1
	ahF = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[114])))
	ahG = *(*int32)(unsafe.Add(a, uint32(x3)+uint32(_consts[115])))
	ahH = m.Env.PyDict_SetItem(m, u, ahF, ahG)
	a = m.M
	if ahH < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x4 = m.G1
	ahI = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[116])))
	ahJ = *(*int32)(unsafe.Add(a, uint32(x4)+uint32(_consts[117])))
	ahK = m.Env.PyDict_SetItem(m, u, ahI, ahJ)
	a = m.M
	if ahK < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x5 = m.G1
	ahL = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[118])))
	ahM = *(*int32)(unsafe.Add(a, uint32(x5)+uint32(_consts[113])))
	ahN = m.Env.PyDict_SetItem(m, u, ahL, ahM)
	a = m.M
	if ahN < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x6 = m.G1
	ahO = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[119])))
	ahP = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[113])))
	ahQ = m.Env.PyDict_SetItem(m, u, ahO, ahP)
	a = m.M
	if ahQ < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x7 = m.G1
	ahR = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[120])))
	ahS = *(*int32)(unsafe.Add(a, uint32(x7)+uint32(_consts[121])))
	ahT = m.Env.PyDict_SetItem(m, u, ahR, ahS)
	a = m.M
	if ahT < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x8 = m.G1
	ahU = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[122])))
	ahV = *(*int32)(unsafe.Add(a, uint32(x8)+uint32(_consts[113])))
	ahW = m.Env.PyDict_SetItem(m, u, ahU, ahV)
	a = m.M
	if ahW < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	x9 = m.G1
	ahX = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[123])))
	ahY = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[124])))
	ahZ = m.Env.PyDict_SetItem(m, u, ahX, ahY)
	a = m.M
	if ahZ < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	ya = m.G1
	ah0 = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[125])))
	ah1 = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[126])))
	ah2 = m.Env.PyDict_SetItem(m, u, ah0, ah1)
	a = m.M
	if ah2 < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yb = m.G1
	ah3 = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[127])))
	ah4 = *(*int32)(unsafe.Add(a, uint32(yb)+uint32(_consts[128])))
	ah5 = m.Env.PyDict_SetItem(m, u, ah3, ah4)
	a = m.M
	if ah5 < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yc = m.G1
	ah6 = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[149])))
	ah7 = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[150])))
	ah8 = m.Env.PyDict_SetItem(m, u, ah6, ah7)
	a = m.M
	if ah8 < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yd = m.G1
	ah9 = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[52])))
	aia = *(*int32)(unsafe.Add(a, uint32(yd)+uint32(_consts[151])))
	aib = m.Env.PyDict_SetItem(m, u, ah9, aia)
	a = m.M
	if aib < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	ye = m.G1
	aic = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[152])))
	aid = *(*int32)(unsafe.Add(a, uint32(ye)+uint32(_consts[153])))
	aie = m.Env.PyDict_SetItem(m, u, aic, aid)
	a = m.M
	if aie < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yf = m.G1
	aif = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[154])))
	aig = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[126])))
	aih = m.Env.PyDict_SetItem(m, u, aif, aig)
	a = m.M
	if aih < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yg = m.G1
	aii = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[155])))
	aij = *(*int32)(unsafe.Add(a, uint32(yg)+uint32(_consts[126])))
	aik = m.Env.PyDict_SetItem(m, u, aii, aij)
	a = m.M
	if aik < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yh = m.G1
	ail = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[156])))
	aim = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[157])))
	ain = m.Env.PyDict_SetItem(m, u, ail, aim)
	a = m.M
	if ain < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yi = m.G1
	aio = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[158])))
	aip = *(*int32)(unsafe.Add(a, uint32(yi)+uint32(_consts[126])))
	aiq = m.Env.PyDict_SetItem(m, u, aio, aip)
	a = m.M
	if aiq < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yj = m.G1
	air = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[159])))
	ais = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[126])))
	ait = m.Env.PyDict_SetItem(m, u, air, ais)
	a = m.M
	if ait < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yk = m.G1
	aiu = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[160])))
	aiv = *(*int32)(unsafe.Add(a, uint32(yk)+uint32(_consts[126])))
	aiw = m.Env.PyDict_SetItem(m, u, aiu, aiv)
	a = m.M
	if aiw < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yl = m.G1
	aix = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[142])))
	aiy = *(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[143])))
	aiz = m.Env.PyDict_SetItem(m, u, aix, aiy)
	a = m.M
	if aiz < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	ym = m.G1
	aiA = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[161])))
	aiB = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[126])))
	aiC = m.Env.PyDict_SetItem(m, u, aiA, aiB)
	a = m.M
	if aiC < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yn = m.G1
	aiD = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[139])))
	aiE = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[126])))
	aiF = m.Env.PyDict_SetItem(m, u, aiD, aiE)
	a = m.M
	if aiF < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yo = m.G1
	aiG = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[129])))
	aiH = *(*int32)(unsafe.Add(a, uint32(yo)+uint32(_consts[130])))
	aiI = m.Env.PyDict_SetItem(m, u, aiG, aiH)
	a = m.M
	if aiI < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yp = m.G1
	aiJ = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[131])))
	aiK = *(*int32)(unsafe.Add(a, uint32(yp)+uint32(_consts[132])))
	aiL = m.Env.PyDict_SetItem(m, u, aiJ, aiK)
	a = m.M
	if aiL < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yq = m.G1
	aiM = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[133])))
	aiN = *(*int32)(unsafe.Add(a, uint32(yq)+uint32(_consts[134])))
	aiO = m.Env.PyDict_SetItem(m, u, aiM, aiN)
	a = m.M
	if aiO < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yr = m.G1
	aiP = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[135])))
	aiQ = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[136])))
	aiR = m.Env.PyDict_SetItem(m, u, aiP, aiQ)
	a = m.M
	if aiR < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	ys = m.G1
	aiS = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[137])))
	aiT = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[138])))
	aiU = m.Env.PyDict_SetItem(m, u, aiS, aiT)
	a = m.M
	if aiU < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yt = m.G1
	aiV = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[140])))
	aiW = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[115])))
	aiX = m.Env.PyDict_SetItem(m, u, aiV, aiW)
	a = m.M
	if aiX < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yu = m.G1
	aiY = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[141])))
	aiZ = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[115])))
	ai0 = m.Env.PyDict_SetItem(m, u, aiY, aiZ)
	a = m.M
	if ai0 < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yv = m.G1
	ai1 = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[144])))
	ai2 = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[126])))
	ai3 = m.Env.PyDict_SetItem(m, u, ai1, ai2)
	a = m.M
	if ai3 < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yw = m.G1
	ai4 = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[145])))
	ai5 = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[115])))
	ai6 = m.Env.PyDict_SetItem(m, u, ai4, ai5)
	a = m.M
	if ai6 < 0 {
		U = e
		V = c
		W = d
		X = au
		Y = u
		goto d
	}
	yx = m.G1
	ai7 = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[146])))
	ai8 = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[115])))
	ai9 = m.Env.PyDict_SetItem(m, u, ai7, ai8)
	a = m.M
	if ai9 < 0 {
		goto U
	}
	yy = m.G1
	aja = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[147])))
	ajb = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[148])))
	ajc = m.Env.PyDict_SetItem(m, u, aja, ajb)
	a = m.M
	if ajc < 0 {
		goto U
	}
	yz = m.G1
	ajd = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[162])))
	aje = *(*int32)(unsafe.Add(a, uint32(yz)+uint32(_consts[126])))
	ajf = m.Env.PyDict_SetItem(m, u, ajd, aje)
	a = m.M
	if ajf < 0 {
		goto U
	}
	yA = m.G1
	ajg = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[189])))
	ajh = *(*int32)(unsafe.Add(a, uint32(yA)+uint32(_consts[33])))
	aji = m.Env.PyDict_SetItem(m, u, ajg, ajh)
	a = m.M
	if aji < 0 {
		goto U
	}
	yB = m.G1
	ajj = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[190])))
	ajk = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[191])))
	ajl = m.Env.PyDict_SetItem(m, u, ajj, ajk)
	a = m.M
	if ajl < 0 {
		goto U
	}
	jb = m.G1
	ob = 0
	ajm = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[192])))
	ajn = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[106])))
	ajo = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[1])))
	ajp = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[193])))
	O = Fn8280(m, jb+885520, ob, ajm, ob, ajn, ajo, ajp)
	a = m.M
	if O == ob {
		goto U
	}
	ajq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, O)
	a = m.M
	oc = 0
	ajr = m.G1
	ajs = *(*int32)(unsafe.Add(a, uint32(ajr)+uint32(_consts[194])))
	yC = m.Env.PyObject_CallObject(m, ajs, oc)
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
	ajt = m.G1
	aju = *(*int32)(unsafe.Add(a, uint32(ajt)+uint32(_consts[100])))
	yD = Fn8272(m, aju)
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
	ajv = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajv)+8)) = yD
	ajw = m.G1
	ajx = *(*int32)(unsafe.Add(a, uint32(ajw)+uint32(_consts[100])))
	yE = Fn8272(m, ajx)
	a = m.M
	if yE == 0 {
		aw = 224
		goto k
	}
	ajy = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajy)+12)) = yE
	ajz = m.G1
	ajA = *(*int32)(unsafe.Add(a, uint32(ajz)+uint32(_consts[100])))
	yF = Fn8272(m, ajA)
	a = m.M
	if yF == 0 {
		aw = 225
		goto k
	}
	ajB = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajB)+16)) = yF
	ajC = m.G1
	ajD = *(*int32)(unsafe.Add(a, uint32(ajC)+uint32(_consts[100])))
	yG = Fn8272(m, ajD)
	a = m.M
	if yG == 0 {
		aw = 226
		goto k
	}
	ajE = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajE)+20)) = yG
	ajF = m.G1
	ajG = *(*int32)(unsafe.Add(a, uint32(ajF)+uint32(_consts[100])))
	yH = Fn8272(m, ajG)
	a = m.M
	if yH == 0 {
		aw = 227
		goto k
	}
	ajH = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajH)+24)) = yH
	ajI = m.G1
	ajJ = *(*int32)(unsafe.Add(a, uint32(ajI)+uint32(_consts[100])))
	yI = Fn8272(m, ajJ)
	a = m.M
	if yI == 0 {
		aw = 228
		goto k
	}
	ajK = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajK)+28)) = yI
	ajL = m.G1
	ajM = *(*int32)(unsafe.Add(a, uint32(ajL)+uint32(_consts[100])))
	yJ = Fn8272(m, ajM)
	a = m.M
	if yJ == 0 {
		aw = 229
		goto k
	}
	ajN = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajN)+32)) = yJ
	ajO = m.G1
	ajP = *(*int32)(unsafe.Add(a, uint32(ajO)+uint32(_consts[100])))
	yK = Fn8272(m, ajP)
	a = m.M
	if yK == 0 {
		aw = 230
		goto k
	}
	ajQ = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajQ)+36)) = yK
	ajR = m.G1
	ajS = *(*int32)(unsafe.Add(a, uint32(ajR)+uint32(_consts[100])))
	yL = Fn8272(m, ajS)
	a = m.M
	if yL == 0 {
		aw = 231
		goto k
	}
	ajT = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajT)+40)) = yL
	ajU = m.G1
	ajV = *(*int32)(unsafe.Add(a, uint32(ajU)+uint32(_consts[100])))
	yM = Fn8272(m, ajV)
	a = m.M
	if yM == 0 {
		aw = 232
		goto k
	}
	ajW = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajW)+44)) = yM
	ajX = m.G1
	ajY = *(*int32)(unsafe.Add(a, uint32(ajX)+uint32(_consts[100])))
	yN = Fn8272(m, ajY)
	a = m.M
	if yN == 0 {
		aw = 233
		goto k
	}
	ajZ = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ajZ)+48)) = yN
	aj0 = m.G1
	aj1 = *(*int32)(unsafe.Add(a, uint32(aj0)+uint32(_consts[100])))
	yO = Fn8272(m, aj1)
	a = m.M
	if yO == 0 {
		aw = 234
		goto k
	}
	aj2 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(aj2)+52)) = yO
	aj3 = m.G1
	aj4 = *(*int32)(unsafe.Add(a, uint32(aj3)+uint32(_consts[100])))
	yP = Fn8272(m, aj4)
	a = m.M
	if yP == 0 {
		aw = 235
		goto k
	}
	aj5 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(aj5)+56)) = yP
	aj6 = m.G1
	aj7 = *(*int32)(unsafe.Add(a, uint32(aj6)+uint32(_consts[100])))
	yQ = Fn8272(m, aj7)
	a = m.M
	if yQ == 0 {
		aw = 236
		goto k
	}
	aj8 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(aj8)+60)) = yQ
	aj9 = m.G1
	aka = *(*int32)(unsafe.Add(a, uint32(aj9)+uint32(_consts[100])))
	yR = Fn8272(m, aka)
	a = m.M
	if yR == 0 {
		aw = 237
		goto k
	}
	akb = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akb)+64)) = yR
	akc = m.G1
	akd = *(*int32)(unsafe.Add(a, uint32(akc)+uint32(_consts[100])))
	yS = Fn8272(m, akd)
	a = m.M
	if yS == 0 {
		aw = 238
		goto k
	}
	ake = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ake)+68)) = yS
	akf = m.G1
	akg = *(*int32)(unsafe.Add(a, uint32(akf)+uint32(_consts[100])))
	yT = Fn8272(m, akg)
	a = m.M
	if yT == 0 {
		aw = 239
		goto k
	}
	akh = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akh)+72)) = yT
	aki = m.G1
	akj = *(*int32)(unsafe.Add(a, uint32(aki)+uint32(_consts[100])))
	yU = Fn8272(m, akj)
	a = m.M
	if yU == 0 {
		aw = 240
		goto k
	}
	akk = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akk)+76)) = yU
	akl = m.G1
	akm = *(*int32)(unsafe.Add(a, uint32(akl)+uint32(_consts[100])))
	yV = Fn8272(m, akm)
	a = m.M
	if yV == 0 {
		aw = 241
		goto k
	}
	akn = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akn)+80)) = yV
	ako = m.G1
	akp = *(*int32)(unsafe.Add(a, uint32(ako)+uint32(_consts[100])))
	yW = Fn8272(m, akp)
	a = m.M
	if yW == 0 {
		aw = 242
		goto k
	}
	akq = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akq)+84)) = yW
	akr = m.G1
	aks = *(*int32)(unsafe.Add(a, uint32(akr)+uint32(_consts[100])))
	yX = Fn8272(m, aks)
	a = m.M
	if yX == 0 {
		aw = 243
		goto k
	}
	akt = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akt)+88)) = yX
	aku = m.G1
	akv = *(*int32)(unsafe.Add(a, uint32(aku)+uint32(_consts[100])))
	yY = Fn8272(m, akv)
	a = m.M
	if yY == 0 {
		aw = 244
		goto k
	}
	akw = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akw)+92)) = yY
	akx = m.G1
	aky = *(*int32)(unsafe.Add(a, uint32(akx)+uint32(_consts[100])))
	yZ = Fn8272(m, aky)
	a = m.M
	if yZ == 0 {
		aw = 246
		goto k
	}
	akz = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akz)+96)) = yZ
	akA = m.G1
	akB = *(*int32)(unsafe.Add(a, uint32(akA)+uint32(_consts[100])))
	y0 = Fn8272(m, akB)
	a = m.M
	if y0 == 0 {
		aw = 247
		goto k
	}
	akC = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akC)+100)) = y0
	akD = m.G1
	akE = *(*int32)(unsafe.Add(a, uint32(akD)+uint32(_consts[100])))
	y1 = Fn8272(m, akE)
	a = m.M
	if y1 == 0 {
		aw = 248
		goto k
	}
	akF = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akF)+104)) = y1
	akG = m.G1
	akH = *(*int32)(unsafe.Add(a, uint32(akG)+uint32(_consts[100])))
	y2 = Fn8272(m, akH)
	a = m.M
	if y2 == 0 {
		aw = 249
		goto k
	}
	akI = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akI)+108)) = y2
	akJ = m.G1
	akK = *(*int32)(unsafe.Add(a, uint32(akJ)+uint32(_consts[100])))
	y3 = Fn8272(m, akK)
	a = m.M
	if y3 == 0 {
		aw = 250
		goto k
	}
	akL = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akL)+112)) = y3
	akM = m.G1
	akN = *(*int32)(unsafe.Add(a, uint32(akM)+uint32(_consts[100])))
	y4 = Fn8272(m, akN)
	a = m.M
	if y4 == 0 {
		aw = 251
		goto k
	}
	akO = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akO)+116)) = y4
	akP = m.G1
	akQ = *(*int32)(unsafe.Add(a, uint32(akP)+uint32(_consts[100])))
	y5 = Fn8272(m, akQ)
	a = m.M
	if y5 == 0 {
		aw = 252
		goto k
	}
	akR = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akR)+120)) = y5
	akS = m.G1
	akT = *(*int32)(unsafe.Add(a, uint32(akS)+uint32(_consts[100])))
	y6 = Fn8272(m, akT)
	a = m.M
	if y6 == 0 {
		aw = 253
		goto k
	}
	akU = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akU)+124)) = y6
	akV = m.G1
	akW = *(*int32)(unsafe.Add(a, uint32(akV)+uint32(_consts[100])))
	y7 = Fn8272(m, akW)
	a = m.M
	if y7 == 0 {
		aw = 254
		goto k
	}
	akX = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(akX)+128)) = y7
	akY = m.G1
	akZ = *(*int32)(unsafe.Add(a, uint32(akY)+uint32(_consts[100])))
	y8 = Fn8272(m, akZ)
	a = m.M
	if y8 == 0 {
		aw = 255
		goto k
	}
	ak0 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ak0)+132)) = y8
	ak1 = m.G1
	ak2 = *(*int32)(unsafe.Add(a, uint32(ak1)+uint32(_consts[100])))
	y9 = Fn8272(m, ak2)
	a = m.M
	if y9 == 0 {
		aw = 256
		goto k
	}
	ak3 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ak3)+136)) = y9
	ak4 = m.G1
	ak5 = *(*int32)(unsafe.Add(a, uint32(ak4)+uint32(_consts[100])))
	za = Fn8272(m, ak5)
	a = m.M
	if za == 0 {
		aw = 257
		goto k
	}
	ak6 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ak6)+140)) = za
	ak7 = m.G1
	ak8 = *(*int32)(unsafe.Add(a, uint32(ak7)+uint32(_consts[100])))
	zb = Fn8272(m, ak8)
	a = m.M
	if zb == 0 {
		aw = 258
		goto k
	}
	ak9 = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(ak9)+144)) = zb
	ala = m.G1
	alb = *(*int32)(unsafe.Add(a, uint32(ala)+uint32(_consts[100])))
	zc = Fn8272(m, alb)
	a = m.M
	if zc == 0 {
		aw = 259
		goto k
	}
	alc = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(alc)+148)) = zc
	ald = m.G1
	ale = *(*int32)(unsafe.Add(a, uint32(ald)+uint32(_consts[100])))
	zd = Fn8272(m, ale)
	a = m.M
	if zd == 0 {
		aw = 260
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(O)+76)) = u
	alf = *(*int32)(unsafe.Add(a, uint32(O)+56))
	*(*int32)(unsafe.Add(a, uint32(alf)+152)) = zd
	alg = m.G2
	*(*int32)(unsafe.Add(a, uint32(O)+72)) = alg + 4445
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
	alh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ali = m.G16
	alj = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(alj)+uint32(_consts[195])))
	if alh != ali {
		goto iS
	}
	alk = m.Env.PyDict_SetItem(m, c, ze, O)
	a = m.M
	zf = alk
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
	all = m.Env.PyObject_SetItem(m, c, ze, O)
	a = m.M
	zf = all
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
	alm = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[174])))
	aln = *(*int32)(unsafe.Add(a, uint32(zi)+uint32(_consts[33])))
	alo = m.Env.PyDict_SetItem(m, bw, alm, aln)
	a = m.M
	if alo < 0 {
		kX = bw
		kY = dV
		goto Y
	}
	zj = m.G1
	alp = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[189])))
	alq = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[196])))
	alr = m.Env.PyDict_SetItem(m, bw, alp, alq)
	a = m.M
	if alr < 0 {
		kX = bw
		kY = dV
		goto Y
	}
	zk = m.G1
	als = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[190])))
	alt = *(*int32)(unsafe.Add(a, uint32(zk)+uint32(_consts[172])))
	alu = m.Env.PyDict_SetItem(m, bw, als, alt)
	a = m.M
	if alu < 0 {
		kX = bw
		kY = dV
		goto Y
	}
	jd = m.G1
	alv = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[197])))
	zl = 0
	alw = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[106])))
	alx = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[1])))
	aly = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[198])))
	bX = Fn8280(m, jd+885536, 1, alv, zl, alw, alx, aly)
	a = m.M
	if bX == zl {
		kX = bw
		kY = dV
		goto Y
	}
	alz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	od = 0
	alA = m.G1
	alB = *(*int32)(unsafe.Add(a, uint32(alA)+uint32(_consts[199])))
	zm = m.Env.PyObject_CallObject(m, alB, od)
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
	alC = m.G1
	alD = *(*int32)(unsafe.Add(a, uint32(alC)+uint32(_consts[46])))
	zo = Fn8272(m, alD)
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
	alE = *(*int32)(unsafe.Add(a, uint32(bX)+56))
	*(*int32)(unsafe.Add(a, uint32(alE)+8)) = zo
	alF = m.G2
	*(*int32)(unsafe.Add(a, uint32(bX)+72)) = alF + 4446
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
	alG = m.G1
	alH = *(*int32)(unsafe.Add(a, uint32(alG)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bX
	fe = Fn8283(m, alH, b+52, -2147483647, zq)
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
	alI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	alJ = m.G16
	alK = m.G1
	zt = *(*int32)(unsafe.Add(a, uint32(alK)+uint32(_consts[201])))
	if alI != alJ {
		goto iW
	}
	alL = m.Env.PyDict_SetItem(m, c, zt, fe)
	a = m.M
	zu = alL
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
	Us = 0
	aL = bG
	aM = Us
	aN = bH
	aO = bI
	aP = Us
	aQ = bJ
	goto s
iW:
	alM = m.Env.PyObject_SetItem(m, c, zt, fe)
	a = m.M
	zu = alM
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
	alN = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[108])))
	alO = *(*int32)(unsafe.Add(a, uint32(zx)+uint32(_consts[202])))
	alP = m.Env.PyDict_SetItem(m, cq, alN, alO)
	a = m.M
	if alP < 0 {
		goto ag
	}
	zy = m.G1
	alQ = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[203])))
	alR = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[56])))
	alS = m.Env.PyDict_SetItem(m, cq, alQ, alR)
	a = m.M
	if alS < 0 {
		goto ag
	}
	zz = m.G1
	alT = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[190])))
	alU = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[172])))
	alV = m.Env.PyDict_SetItem(m, cq, alT, alU)
	a = m.M
	if alV < 0 {
		goto ag
	}
	jg = m.G1
	alW = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[204])))
	zA = 0
	alX = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[106])))
	alY = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[1])))
	alZ = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[205])))
	bY = Fn8280(m, jg+885552, 1, alW, zA, alX, alY, alZ)
	a = m.M
	if bY == zA {
		goto ag
	}
	al0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	al1 = m.G1
	al2 = *(*int32)(unsafe.Add(a, uint32(al1)+uint32(_consts[199])))
	zB = 0
	zC = m.Env.PyObject_CallObject(m, al2, zB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+56)) = zC
	if zC == zB {
		Ur = jf
		goto iZ
	}
	al3 = m.G1
	al4 = *(*int32)(unsafe.Add(a, uint32(al3)+uint32(_consts[56])))
	dW = Fn8272(m, al4)
	a = m.M
	if dW != 0 {
		goto i0
	}
	Ur = 491
iZ:
	nb = 0
	pi = nb
	pj = bY
	pk = nb
	pl = nb
	pm = nb
	pn = Ur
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
	al5 = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(al5)+uint32(_consts[206])))
	al6 = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	zE = *(*int32)(unsafe.Add(a, uint32(al6)+72))
	if zE == 0 {
		goto i1
	}
	al7 = m.T0[zE].(func(*base.Module, int32, int32) int32)(m, dW, zD)
	a = m.M
	oe = al7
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
	al8 = m.Env.PyObject_GetAttr(m, dW, zD)
	a = m.M
	oe = al8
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
	al9 = *(*int32)(unsafe.Add(a, uint32(bY)+56))
	*(*int32)(unsafe.Add(a, uint32(al9)+8)) = oe
	ama = m.G2
	*(*int32)(unsafe.Add(a, uint32(bY)+72)) = ama + 4447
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
	amb = m.G1
	amc = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bY
	ff = Fn8283(m, amc, b+52, -2147483647, zH)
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
	amd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ame = m.G16
	amf = m.G1
	zK = *(*int32)(unsafe.Add(a, uint32(amf)+uint32(_consts[207])))
	if amd != ame {
		goto i4
	}
	amg = m.Env.PyDict_SetItem(m, c, zK, ff)
	a = m.M
	zL = amg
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
	amh = m.Env.PyObject_SetItem(m, c, zK, ff)
	a = m.M
	zL = amh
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
	ami = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[108])))
	amj = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[202])))
	amk = m.Env.PyDict_SetItem(m, bB, ami, amj)
	a = m.M
	if amk < 0 {
		goto Z
	}
	zP = m.G1
	aml = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[174])))
	amm = *(*int32)(unsafe.Add(a, uint32(zP)+uint32(_consts[33])))
	amn = m.Env.PyDict_SetItem(m, bB, aml, amm)
	a = m.M
	if amn < 0 {
		goto Z
	}
	zQ = m.G1
	amo = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[203])))
	amp = *(*int32)(unsafe.Add(a, uint32(zQ)+uint32(_consts[56])))
	amq = m.Env.PyDict_SetItem(m, bB, amo, amp)
	a = m.M
	if amq < 0 {
		goto Z
	}
	zR = m.G1
	amr = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[190])))
	ams = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[172])))
	amt = m.Env.PyDict_SetItem(m, bB, amr, ams)
	a = m.M
	if amt < 0 {
		goto Z
	}
	jj = m.G1
	amu = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[208])))
	zS = 0
	amv = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[106])))
	amw = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[1])))
	amx = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[209])))
	bZ = Fn8280(m, jj+885568, 1, amu, zS, amv, amw, amx)
	a = m.M
	if bZ == zS {
		goto Z
	}
	amy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	amz = m.G1
	amA = *(*int32)(unsafe.Add(a, uint32(amz)+uint32(_consts[199])))
	zT = 0
	zU = m.Env.PyObject_CallObject(m, amA, zT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+56)) = zU
	if zU == zT {
		Uq = ji
		goto i7
	}
	amB = m.G1
	amC = *(*int32)(unsafe.Add(a, uint32(amB)+uint32(_consts[56])))
	dX = Fn8272(m, amC)
	a = m.M
	if dX != 0 {
		goto i8
	}
	Uq = 552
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
	q = Uq
	r = bZ
	s = kV
	goto a
Z:
	ph = 0
	Ve = e
	Vf = ph
	Vg = c
	Vh = bB
	Vi = d
	Vj = ph
	Vk = ph
	Vl = ji
	goto bJ
i8:
	amD = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(amD)+uint32(_consts[206])))
	amE = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	zW = *(*int32)(unsafe.Add(a, uint32(amE)+72))
	if zW == 0 {
		goto i9
	}
	amF = m.T0[zW].(func(*base.Module, int32, int32) int32)(m, dX, zV)
	a = m.M
	og = amF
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
	amG = m.Env.PyObject_GetAttr(m, dX, zV)
	a = m.M
	og = amG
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
	amH = *(*int32)(unsafe.Add(a, uint32(bZ)+56))
	*(*int32)(unsafe.Add(a, uint32(amH)+8)) = og
	amI = m.G2
	*(*int32)(unsafe.Add(a, uint32(bZ)+72)) = amI + 4448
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
	amJ = m.G1
	amK = *(*int32)(unsafe.Add(a, uint32(amJ)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bZ
	fg = Fn8283(m, amK, b+52, -2147483647, zZ)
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
	amL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	amM = m.G16
	amN = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(amN)+uint32(_consts[210])))
	if amL != amM {
		goto jc
	}
	amO = m.Env.PyDict_SetItem(m, c, z2, fg)
	a = m.M
	z3 = amO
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
	amP = m.Env.PyObject_SetItem(m, c, z2, fg)
	a = m.M
	z3 = amP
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
	amQ = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[167])))
	amR = *(*int32)(unsafe.Add(a, uint32(z6)+uint32(_consts[168])))
	amS = m.Env.PyDict_SetItem(m, cr, amQ, amR)
	a = m.M
	if amS < 0 {
		goto ah
	}
	z7 = m.G1
	amT = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[211])))
	amU = *(*int32)(unsafe.Add(a, uint32(z7)+uint32(_consts[33])))
	amV = m.Env.PyDict_SetItem(m, cr, amT, amU)
	a = m.M
	if amV < 0 {
		goto ah
	}
	z8 = m.G1
	amW = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[190])))
	amX = *(*int32)(unsafe.Add(a, uint32(z8)+uint32(_consts[48])))
	amY = m.Env.PyDict_SetItem(m, cr, amW, amX)
	a = m.M
	if amY < 0 {
		goto ah
	}
	jl = m.G1
	amZ = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[212])))
	z9 = 0
	am0 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[106])))
	am1 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[1])))
	am2 = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[213])))
	dY = Fn8280(m, jl+885584, 2, amZ, z9, am0, am1, am2)
	a = m.M
	if dY == z9 {
		goto ah
	}
	am3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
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
	fh = Fn8286(m, dY)
	a = m.M
	if fh != 0 {
		goto jf
	}
	oh = 0
	UA = e
	UB = oh
	UC = c
	UD = d
	UE = oh
	UF = oh
	UG = mv
	UH = dY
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
	am4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am5 = m.G16
	am6 = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(am6)+uint32(_consts[214])))
	if am4 != am5 {
		goto jg
	}
	am7 = m.Env.PyDict_SetItem(m, c, Ac, fh)
	a = m.M
	Ad = am7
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
	am8 = m.Env.PyObject_SetItem(m, c, Ac, fh)
	a = m.M
	Ad = am8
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
	am9 = m.G1
	ana = *(*int32)(unsafe.Add(a, uint32(am9)+uint32(_consts[44])))
	dZ = Fn8272(m, ana)
	a = m.M
	if dZ == 0 {
		bG = e
		bH = c
		bI = d
		bJ = jn
		goto G
	}
	anb = m.G1
	Ag = *(*int32)(unsafe.Add(a, uint32(anb)+uint32(_consts[52])))
	anc = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	Ah = *(*int32)(unsafe.Add(a, uint32(anc)+72))
	if Ah == 0 {
		goto jj
	}
	and = m.T0[Ah].(func(*base.Module, int32, int32) int32)(m, dZ, Ag)
	a = m.M
	fi = and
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
	ane = m.Env.PyObject_GetAttr(m, dZ, Ag)
	a = m.M
	fi = ane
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
	anf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = anf
	Al = m.G1
	ang = *(*int32)(unsafe.Add(a, uint32(Al)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ang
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
	anh = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[217])))
	ani = *(*int32)(unsafe.Add(a, uint32(As)+uint32(_consts[172])))
	anj = m.Env.PyDict_SetItem(m, cs, anh, ani)
	a = m.M
	if anj < 0 {
		goto ai
	}
	At = m.G1
	ank = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[218])))
	anl = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[33])))
	anm = m.Env.PyDict_SetItem(m, cs, ank, anl)
	a = m.M
	if anm < 0 {
		goto ai
	}
	Au = m.G1
	ann = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[190])))
	ano = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[172])))
	anp = m.Env.PyDict_SetItem(m, cs, ann, ano)
	a = m.M
	if anp < 0 {
		goto ai
	}
	jo = m.G1
	anq = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[219])))
	Av = 0
	anr = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[106])))
	ans = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[1])))
	ant = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[220])))
	fk = Fn8280(m, jo+885600, 1, anq, Av, anr, ans, ant)
	a = m.M
	if fk == Av {
		goto ai
	}
	anu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fk)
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
	anv = m.G1
	anw = *(*int32)(unsafe.Add(a, uint32(anv)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fk
	jq = Fn8283(m, anw, b+52, -2147483647, Aw)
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
	fl = Fn8283(m, d0, b+52, -2147483647, Az)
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
	anx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	anz = m.G16
	anA = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(anA)+uint32(_consts[221])))
	if anx != anz {
		goto jo
	}
	anB = m.Env.PyDict_SetItem(m, c, AE, fl)
	a = m.M
	AF = anB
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
	anC = m.Env.PyObject_SetItem(m, c, AE, fl)
	a = m.M
	AF = anC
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
	anD = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[222])))
	anE = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[223])))
	anF = m.Env.PyDict_SetItem(m, cP, anD, anE)
	a = m.M
	if anF < 0 {
		goto aN
	}
	AJ = m.G1
	anG = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[190])))
	anH = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[172])))
	anI = m.Env.PyDict_SetItem(m, cP, anG, anH)
	a = m.M
	if anI < 0 {
		goto aN
	}
	jr = m.G1
	anJ = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[224])))
	AK = 0
	anK = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[106])))
	anL = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[1])))
	anM = *(*int32)(unsafe.Add(a, uint32(jr)+uint32(_consts[225])))
	fm = Fn8280(m, jr+885616, 1, anJ, AK, anK, anL, anM)
	a = m.M
	if fm == AK {
		goto aN
	}
	anN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fm)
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
	anO = m.G1
	anP = *(*int32)(unsafe.Add(a, uint32(anO)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fm
	fn = Fn8283(m, anP, b+52, -2147483647, AL)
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
	anQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	anR = m.G16
	anS = m.G1
	AO = *(*int32)(unsafe.Add(a, uint32(anS)+uint32(_consts[226])))
	if anQ != anR {
		goto jr
	}
	anT = m.Env.PyDict_SetItem(m, c, AO, fn)
	a = m.M
	AP = anT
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
	anU = m.Env.PyObject_SetItem(m, c, AO, fn)
	a = m.M
	AP = anU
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
	anV = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[189])))
	anW = *(*int32)(unsafe.Add(a, uint32(AS)+uint32(_consts[170])))
	anX = m.Env.PyDict_SetItem(m, cQ, anV, anW)
	a = m.M
	if anX < 0 {
		goto aP
	}
	AT = m.G1
	anY = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[190])))
	anZ = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[168])))
	an0 = m.Env.PyDict_SetItem(m, cQ, anY, anZ)
	a = m.M
	if an0 < 0 {
		goto aP
	}
	jt = m.G1
	an1 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[227])))
	AU = 0
	an2 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[106])))
	an3 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[1])))
	an4 = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[228])))
	fo = Fn8280(m, jt+885632, 1, an1, AU, an2, an3, an4)
	a = m.M
	if fo == AU {
		goto aP
	}
	an5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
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
	an6 = m.G1
	an7 = *(*int32)(unsafe.Add(a, uint32(an6)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fo
	fp = Fn8283(m, an7, b+52, -2147483647, AV)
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
	an8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an9 = m.G16
	aoa = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(aoa)+uint32(_consts[229])))
	if an8 != an9 {
		goto ju
	}
	aob = m.Env.PyDict_SetItem(m, c, AY, fp)
	a = m.M
	AZ = aob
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
	aoc = m.Env.PyObject_SetItem(m, c, AY, fp)
	a = m.M
	AZ = aoc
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
	aod = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[190])))
	aoe = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[113])))
	aof = m.Env.PyDict_SetItem(m, d1, aod, aoe)
	a = m.M
	if aof < 0 {
		goto d1
	}
	jv = m.G1
	oj = 0
	aog = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[230])))
	aoh = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[106])))
	aoi = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	aoj = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[231])))
	fq = Fn8280(m, jv+885648, oj, aog, oj, aoh, aoi, aoj)
	a = m.M
	if fq == oj {
		goto d1
	}
	aok = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fq)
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
	aol = m.G1
	aom = *(*int32)(unsafe.Add(a, uint32(aol)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fq
	fr = Fn8283(m, aom, b+52, -2147483647, A3)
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
	aon = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aoo = m.G16
	aop = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(aop)+uint32(_consts[233])))
	if aon != aoo {
		goto jx
	}
	aoq = m.Env.PyDict_SetItem(m, c, A6, fr)
	a = m.M
	A7 = aoq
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
	aor = m.Env.PyObject_SetItem(m, c, A6, fr)
	a = m.M
	A7 = aor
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
	aos = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[190])))
	aot = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[126])))
	aou = m.Env.PyDict_SetItem(m, d2, aos, aot)
	a = m.M
	if aou < 0 {
		goto d4
	}
	jx = m.G1
	ok = 0
	aov = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[234])))
	aow = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[106])))
	aox = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[1])))
	aoy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[235])))
	fs = Fn8280(m, jx+885664, ok, aov, ok, aow, aox, aoy)
	a = m.M
	if fs == ok {
		goto d4
	}
	aoz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fs)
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
	aoA = m.G1
	aoB = *(*int32)(unsafe.Add(a, uint32(aoA)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fs
	ft = Fn8283(m, aoB, b+52, -2147483647, Bb)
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
	aoC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aoD = m.G16
	aoE = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(aoE)+uint32(_consts[236])))
	if aoC != aoD {
		goto jA
	}
	aoF = m.Env.PyDict_SetItem(m, c, Be, ft)
	a = m.M
	Bf = aoF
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
	aoG = m.Env.PyObject_SetItem(m, c, Be, ft)
	a = m.M
	Bf = aoG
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
	aoH = m.G1
	aoI = *(*int32)(unsafe.Add(a, uint32(aoH)+uint32(_consts[39])))
	hm = Fn8272(m, aoI)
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
	Un = Bi
	Uo = Bi
jE:
	Up = 0
	bc = e
	bd = Un
	be = hm
	bf = c
	bg = Up
	bh = d
	bi = Uo
	bj = Up
	bk = mB
	goto B
jD:
	aoJ = m.G1
	aoK = *(*int32)(unsafe.Add(a, uint32(aoJ)+uint32(_consts[237])))
	aoL = m.G5
	aoM = m.Env.PyDict_SetItem(m, cR, aoK, aoL)
	a = m.M
	if aoM < 0 {
		goto d7
	}
	b5 = m.Env.PyDict_New(m)
	a = m.M
	if b5 == 0 {
		goto d7
	}
	Bj = m.G1
	aoN = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[238])))
	aoO = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[239])))
	aoP = m.Env.PyDict_SetItem(m, b5, aoN, aoO)
	a = m.M
	if aoP < 0 {
		goto aj
	}
	Bk = m.G1
	aoQ = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[237])))
	aoR = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[240])))
	aoS = m.Env.PyDict_SetItem(m, b5, aoQ, aoR)
	a = m.M
	if aoS < 0 {
		goto aj
	}
	Bl = m.G1
	aoT = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[190])))
	aoU = *(*int32)(unsafe.Add(a, uint32(Bl)+uint32(_consts[33])))
	aoV = m.Env.PyDict_SetItem(m, b5, aoT, aoU)
	a = m.M
	if aoV < 0 {
		goto aj
	}
	jz = m.G1
	ol = 0
	aoW = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[241])))
	aoX = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[106])))
	aoY = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[1])))
	aoZ = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[242])))
	d3 = Fn8280(m, jz+885680, ol, aoW, ol, aoX, aoY, aoZ)
	a = m.M
	if d3 == ol {
		goto aj
	}
	ao0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d3)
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
	fu = Fn8283(m, hm, b+52, -2147483647, Bs)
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
	ao1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao2 = m.G16
	ao3 = m.G1
	Bx = *(*int32)(unsafe.Add(a, uint32(ao3)+uint32(_consts[243])))
	if ao1 != ao2 {
		goto jH
	}
	ao4 = m.Env.PyDict_SetItem(m, c, Bx, fu)
	a = m.M
	By = ao4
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
	Un = Um
	Uo = cR
	goto jE
d7:
	Um = 0
	goto ec
aj:
	Um = b5
	goto ec
jH:
	ao5 = m.Env.PyObject_SetItem(m, c, Bx, fu)
	a = m.M
	By = ao5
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
	ao6 = m.G1
	ao7 = *(*int32)(unsafe.Add(a, uint32(ao6)+uint32(_consts[39])))
	fv = Fn8272(m, ao7)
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
	ao8 = m.G1
	ao9 = *(*int32)(unsafe.Add(a, uint32(ao8)+uint32(_consts[238])))
	apa = m.G52
	apb = m.Env.PyDict_SetItem(m, cS, ao9, apa)
	a = m.M
	if apb < 0 {
		goto ee
	}
	ct = m.Env.PyDict_New(m)
	a = m.M
	if ct == 0 {
		goto ee
	}
	BC = m.G1
	apc = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[238])))
	apd = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[244])))
	ape = m.Env.PyDict_SetItem(m, ct, apc, apd)
	a = m.M
	if ape < 0 {
		goto aT
	}
	BD = m.G1
	apf = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[190])))
	apg = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[33])))
	aph = m.Env.PyDict_SetItem(m, ct, apf, apg)
	a = m.M
	if aph < 0 {
		goto aT
	}
	jB = m.G1
	om = 0
	api = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[241])))
	apj = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[106])))
	apk = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[1])))
	apl = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[245])))
	d4 = Fn8280(m, jB+885696, om, api, om, apj, apk, apl)
	a = m.M
	if d4 == om {
		goto aT
	}
	apm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d4)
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
	fw = Fn8283(m, fv, b+52, -2147483647, BK)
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
	apn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	apo = m.G16
	app = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(app)+uint32(_consts[243])))
	if apn != apo {
		goto jM
	}
	apq = m.Env.PyDict_SetItem(m, c, BP, fw)
	a = m.M
	BQ = apq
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
	i = Ul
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
	Ul = 0
	goto ej
aT:
	Ul = ct
	goto ej
jM:
	apr = m.Env.PyObject_SetItem(m, c, BP, fw)
	a = m.M
	BQ = apr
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
	aps = m.G1
	apt = *(*int32)(unsafe.Add(a, uint32(aps)+uint32(_consts[238])))
	apu = m.G17
	apv = m.Env.PyDict_SetItem(m, cu, apt, apu)
	a = m.M
	if apv < 0 {
		goto aU
	}
	apw = m.G1
	apx = *(*int32)(unsafe.Add(a, uint32(apw)+uint32(_consts[237])))
	apy = m.G5
	apz = m.Env.PyDict_SetItem(m, cu, apx, apy)
	a = m.M
	if apz < 0 {
		goto aU
	}
	b6 = m.Env.PyDict_New(m)
	a = m.M
	if b6 == 0 {
		goto aU
	}
	BT = m.G1
	apA = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[238])))
	apB = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[157])))
	apC = m.Env.PyDict_SetItem(m, b6, apA, apB)
	a = m.M
	if apC < 0 {
		goto ak
	}
	BU = m.G1
	apD = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[237])))
	apE = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[240])))
	apF = m.Env.PyDict_SetItem(m, b6, apD, apE)
	a = m.M
	if apF < 0 {
		goto ak
	}
	BV = m.G1
	apG = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[190])))
	apH = *(*int32)(unsafe.Add(a, uint32(BV)+uint32(_consts[33])))
	apI = m.Env.PyDict_SetItem(m, b6, apG, apH)
	a = m.M
	if apI < 0 {
		goto ak
	}
	jC = m.G1
	oo = 0
	apJ = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[241])))
	apK = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[106])))
	apL = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[1])))
	apM = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[246])))
	cv = Fn8280(m, jC+885712, oo, apJ, oo, apK, apL, apM)
	a = m.M
	if cv == oo {
		goto ak
	}
	apN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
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
	apO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	apP = m.G16
	apQ = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(apQ)+uint32(_consts[243])))
	if apO != apP {
		goto jR
	}
	apR = m.Env.PyDict_SetItem(m, c, B2, cv)
	a = m.M
	B3 = apR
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
	i = Ui
	j = pf
	k = c
	l = pf
	n = d
	o = Uj
	p = Uk
	q = on
	r = pf
	s = cu
	goto a
aU:
	pe = 0
	Ui = pe
	Uj = pe
	Uk = pe
	goto en
ak:
	Uh = 0
	Ui = Uh
	Uj = Uh
	Uk = b6
	goto en
jR:
	apS = m.Env.PyObject_SetItem(m, c, B2, cv)
	a = m.M
	B3 = apS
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
	apT = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[190])))
	apU = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[157])))
	apV = m.Env.PyDict_SetItem(m, d5, apT, apU)
	a = m.M
	if apV < 0 {
		goto ep
	}
	jD = m.G1
	oq = 0
	apW = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[247])))
	apX = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[106])))
	apY = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[1])))
	apZ = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[248])))
	cT = Fn8280(m, jD+885728, oq, apW, oq, apX, apY, apZ)
	a = m.M
	if cT == oq {
		goto ep
	}
	ap0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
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
	ap1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap2 = m.G16
	ap3 = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(ap3)+uint32(_consts[249])))
	if ap1 != ap2 {
		goto jU
	}
	ap4 = m.Env.PyDict_SetItem(m, c, B7, cT)
	a = m.M
	B8 = ap4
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
	ap5 = m.Env.PyObject_SetItem(m, c, B7, cT)
	a = m.M
	B8 = ap5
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
	ap6 = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[190])))
	ap7 = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[33])))
	ap8 = m.Env.PyDict_SetItem(m, d6, ap6, ap7)
	a = m.M
	if ap8 < 0 {
		goto er
	}
	jF = m.G1
	os = 0
	ap9 = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[250])))
	aqa = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[106])))
	aqb = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1])))
	aqc = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[251])))
	cU = Fn8280(m, jF+885744, os, ap9, os, aqa, aqb, aqc)
	a = m.M
	if cU == os {
		goto er
	}
	aqd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cU)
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
	aqe = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqf = m.G16
	aqg = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(aqg)+uint32(_consts[252])))
	if aqe != aqf {
		goto jX
	}
	aqh = m.Env.PyDict_SetItem(m, c, Cd, cU)
	a = m.M
	Ce = aqh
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
	Ug = 0
	aE = e
	aF = Ug
	aG = c
	aH = d
	aI = Ug
	aJ = d6
	aK = or
	goto q
jX:
	aqi = m.Env.PyObject_SetItem(m, c, Cd, cU)
	a = m.M
	Ce = aqi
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
	aqj = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[253])))
	aqk = *(*int32)(unsafe.Add(a, uint32(Ch)+uint32(_consts[254])))
	aql = m.Env.PyDict_SetItem(m, b7, aqj, aqk)
	a = m.M
	if aql < 0 {
		goto aa
	}
	Ci = m.G1
	aqm = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[255])))
	aqn = *(*int32)(unsafe.Add(a, uint32(Ci)+uint32(_consts[256])))
	aqo = m.Env.PyDict_SetItem(m, b7, aqm, aqn)
	a = m.M
	if aqo < 0 {
		goto aa
	}
	Cj = m.G1
	aqp = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[257])))
	aqq = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[258])))
	aqr = m.Env.PyDict_SetItem(m, b7, aqp, aqq)
	a = m.M
	if aqr < 0 {
		goto aa
	}
	Ck = m.G1
	aqs = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[190])))
	aqt = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[191])))
	aqu = m.Env.PyDict_SetItem(m, b7, aqs, aqt)
	a = m.M
	if aqu < 0 {
		goto aa
	}
	jH = m.G1
	ou = 0
	aqv = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[259])))
	aqw = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[106])))
	aqx = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[1])))
	aqy = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[260])))
	cw = Fn8280(m, jH+885760, ou, aqv, ou, aqw, aqx, aqy)
	a = m.M
	if cw == ou {
		goto aa
	}
	aqz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	aqA = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(aqA)+uint32(_consts[261])))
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
	aqB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqC = m.G16
	aqD = m.G1
	Cm = *(*int32)(unsafe.Add(a, uint32(aqD)+uint32(_consts[262])))
	if aqB != aqC {
		goto j1
	}
	aqE = m.Env.PyDict_SetItem(m, c, Cm, cw)
	a = m.M
	Cn = aqE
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
	aqF = m.Env.PyObject_SetItem(m, c, Cm, cw)
	a = m.M
	Cn = aqF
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
	aqG = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[190])))
	aqH = *(*int32)(unsafe.Add(a, uint32(Cr)+uint32(_consts[165])))
	aqI = m.Env.PyDict_SetItem(m, d7, aqG, aqH)
	a = m.M
	if aqI < 0 {
		goto eu
	}
	jJ = m.G1
	ox = 0
	aqJ = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[263])))
	aqK = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[106])))
	aqL = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[1])))
	aqM = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[264])))
	cV = Fn8280(m, jJ+885776, ox, aqJ, ox, aqK, aqL, aqM)
	a = m.M
	if cV == ox {
		goto eu
	}
	aqN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cV)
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
	aqO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aqP = m.G16
	aqQ = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(aqQ)+uint32(_consts[265])))
	if aqO != aqP {
		goto j4
	}
	aqR = m.Env.PyDict_SetItem(m, c, Cs, cV)
	a = m.M
	Ct = aqR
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
	Uf = 0
	aE = e
	aF = Uf
	aG = c
	aH = d
	aI = Uf
	aJ = d7
	aK = ow
	goto q
j4:
	aqS = m.Env.PyObject_SetItem(m, c, Cs, cV)
	a = m.M
	Ct = aqS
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
	aqT = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[190])))
	aqU = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[48])))
	aqV = m.Env.PyDict_SetItem(m, d8, aqT, aqU)
	a = m.M
	if aqV < 0 {
		goto ew
	}
	jL = m.G1
	oz = 0
	aqW = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[266])))
	aqX = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[106])))
	aqY = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	aqZ = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[267])))
	cW = Fn8280(m, jL+885792, oz, aqW, oz, aqX, aqY, aqZ)
	a = m.M
	if cW == oz {
		goto ew
	}
	aq0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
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
	aq1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq2 = m.G16
	aq3 = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(aq3)+uint32(_consts[268])))
	if aq1 != aq2 {
		goto j7
	}
	aq4 = m.Env.PyDict_SetItem(m, c, Cx, cW)
	a = m.M
	Cy = aq4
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
	aq5 = m.Env.PyObject_SetItem(m, c, Cx, cW)
	a = m.M
	Cy = aq5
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
	aq6 = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[190])))
	aq7 = *(*int32)(unsafe.Add(a, uint32(CC)+uint32(_consts[97])))
	aq8 = m.Env.PyDict_SetItem(m, d9, aq6, aq7)
	a = m.M
	if aq8 < 0 {
		goto ey
	}
	jN = m.G1
	oB = 0
	aq9 = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[269])))
	ara = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[106])))
	arb = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[1])))
	arc = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[270])))
	cX = Fn8280(m, jN+885808, oB, aq9, oB, ara, arb, arc)
	a = m.M
	if cX == oB {
		goto ey
	}
	ard = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cX)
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
	are = *(*int32)(unsafe.Add(a, uint32(c)+4))
	arf = m.G16
	arg = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(arg)+uint32(_consts[271])))
	if are != arf {
		goto ka
	}
	arh = m.Env.PyDict_SetItem(m, c, CD, cX)
	a = m.M
	CE = arh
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
	Ue = 0
	aE = e
	aF = Ue
	aG = c
	aH = d
	aI = Ue
	aJ = d9
	aK = oA
	goto q
ka:
	ari = m.Env.PyObject_SetItem(m, c, CD, cX)
	a = m.M
	CE = ari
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
	arj = m.G1
	ark = *(*int32)(unsafe.Add(a, uint32(arj)+uint32(_consts[172])))
	cY = Fn8278(m, e, ark, d, c, 0)
	a = m.M
	if cY == 0 {
		bG = e
		bH = c
		bI = d
		bJ = 99
		goto G
	}
	arl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	arm = m.G1
	arn = *(*int32)(unsafe.Add(a, uint32(arm)+uint32(_consts[38])))
	jP = Fn8272(m, arn)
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
	hp = Fn8283(m, jP, b+52, -2147483647, CH)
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
	aro = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[1])))
	arp = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[172])))
	arq = m.Env.PyDict_SetItem(m, aro, arp, hp)
	a = m.M
	if !(0 <= arq) {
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
	arr = m.G1
	ars = *(*int32)(unsafe.Add(a, uint32(arr)+uint32(_consts[49])))
	hq = Fn8272(m, ars)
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
	T9 = hq
	Ua = 0
	Ub = 1049
ke:
	Uc = 0
	m4 = Uc
	m5 = T9
	m6 = Uc
	m7 = Ua
	m8 = Ub
a1:
	Ud = 0
	f1 = b
	f2 = am
	f3 = m4
	f4 = Ud
	f5 = Ud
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
	bC = Fn8275(m, bb)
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
	cx = Fn8279(m, 0, bC)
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
	art = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[106])))
	aru = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[273])))
	cZ = Fn8277(m, cx, bC, C0, C0, C1, art, aru)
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
	arv = m.G1
	arw = m.Env.PyDict_SetItemString(m, cZ, arv+96495, bb)
	a = m.M
	if !(0 <= arw) {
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
	arx = m.G1
	ary = *(*int32)(unsafe.Add(a, uint32(arx)+uint32(_consts[272])))
	fx = Fn8278(m, cx, ary, bC, cZ, C4)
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
	arz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fx)
	a = m.M
	C5 = 0
	C6 = m.G1
	arA = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[1])))
	arB = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[272])))
	arC = m.Env.PyDict_SetItem(m, arA, arB, fx)
	a = m.M
	if !(C5 <= arC) {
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
	arD = m.G1
	arE = *(*int32)(unsafe.Add(a, uint32(arD)+uint32(_consts[174])))
	arF = m.G52
	arG = m.Env.PyDict_SetItem(m, aD, arE, arF)
	a = m.M
	if arG < 0 {
		goto u
	}
	arH = m.G1
	arI = *(*int32)(unsafe.Add(a, uint32(arH)+uint32(_consts[110])))
	arJ = m.G5
	arK = m.Env.PyDict_SetItem(m, aD, arI, arJ)
	a = m.M
	if arK < 0 {
		goto u
	}
	arL = m.G1
	arM = *(*int32)(unsafe.Add(a, uint32(arL)+uint32(_consts[112])))
	arN = m.G5
	arO = m.Env.PyDict_SetItem(m, aD, arM, arN)
	a = m.M
	if arO < 0 {
		goto u
	}
	arP = m.G1
	arQ = *(*int32)(unsafe.Add(a, uint32(arP)+uint32(_consts[114])))
	arR = m.G5
	arS = m.Env.PyDict_SetItem(m, aD, arQ, arR)
	a = m.M
	if arS < 0 {
		goto u
	}
	arT = m.G1
	arU = *(*int32)(unsafe.Add(a, uint32(arT)+uint32(_consts[116])))
	arV = m.G5
	arW = m.Env.PyDict_SetItem(m, aD, arU, arV)
	a = m.M
	if arW < 0 {
		goto u
	}
	arX = m.G1
	arY = *(*int32)(unsafe.Add(a, uint32(arX)+uint32(_consts[118])))
	arZ = m.G5
	ar0 = m.Env.PyDict_SetItem(m, aD, arY, arZ)
	a = m.M
	if ar0 < 0 {
		goto u
	}
	ar1 = m.G1
	ar2 = *(*int32)(unsafe.Add(a, uint32(ar1)+uint32(_consts[119])))
	ar3 = m.G5
	ar4 = m.Env.PyDict_SetItem(m, aD, ar2, ar3)
	a = m.M
	if ar4 < 0 {
		goto u
	}
	ar5 = m.G1
	ar6 = *(*int32)(unsafe.Add(a, uint32(ar5)+uint32(_consts[120])))
	ar7 = m.G5
	ar8 = m.Env.PyDict_SetItem(m, aD, ar6, ar7)
	a = m.M
	if ar8 < 0 {
		goto u
	}
	ar9 = m.G1
	asa = *(*int32)(unsafe.Add(a, uint32(ar9)+uint32(_consts[122])))
	asb = m.G5
	asc = m.Env.PyDict_SetItem(m, aD, asa, asb)
	a = m.M
	if asc < 0 {
		goto u
	}
	asd = m.G1
	ase = *(*int32)(unsafe.Add(a, uint32(asd)+uint32(_consts[123])))
	asf = m.G5
	asg = m.Env.PyDict_SetItem(m, aD, ase, asf)
	a = m.M
	if asg < 0 {
		goto u
	}
	ash = m.G1
	asi = *(*int32)(unsafe.Add(a, uint32(ash)+uint32(_consts[125])))
	asj = m.G5
	ask = m.Env.PyDict_SetItem(m, aD, asi, asj)
	a = m.M
	if ask < 0 {
		goto u
	}
	asl = m.G1
	asm = *(*int32)(unsafe.Add(a, uint32(asl)+uint32(_consts[127])))
	asn = m.G5
	aso = m.Env.PyDict_SetItem(m, aD, asm, asn)
	a = m.M
	if aso < 0 {
		goto u
	}
	asp = m.G1
	asq = *(*int32)(unsafe.Add(a, uint32(asp)+uint32(_consts[149])))
	asr = m.G5
	ass = m.Env.PyDict_SetItem(m, aD, asq, asr)
	a = m.M
	if ass < 0 {
		goto u
	}
	ast = m.G1
	asu = *(*int32)(unsafe.Add(a, uint32(ast)+uint32(_consts[52])))
	asv = m.G5
	asw = m.Env.PyDict_SetItem(m, aD, asu, asv)
	a = m.M
	if asw < 0 {
		goto u
	}
	asx = m.G1
	asy = *(*int32)(unsafe.Add(a, uint32(asx)+uint32(_consts[152])))
	asz = m.G5
	asA = m.Env.PyDict_SetItem(m, aD, asy, asz)
	a = m.M
	if asA < 0 {
		goto u
	}
	asB = m.G1
	asC = *(*int32)(unsafe.Add(a, uint32(asB)+uint32(_consts[154])))
	asD = m.G5
	asE = m.Env.PyDict_SetItem(m, aD, asC, asD)
	a = m.M
	if asE < 0 {
		goto u
	}
	asF = m.G1
	asG = *(*int32)(unsafe.Add(a, uint32(asF)+uint32(_consts[155])))
	asH = m.G5
	asI = m.Env.PyDict_SetItem(m, aD, asG, asH)
	a = m.M
	if asI < 0 {
		goto u
	}
	asJ = m.G1
	asK = *(*int32)(unsafe.Add(a, uint32(asJ)+uint32(_consts[156])))
	asL = m.G18
	asM = m.Env.PyDict_SetItem(m, aD, asK, asL)
	a = m.M
	if asM < 0 {
		goto u
	}
	asN = m.G1
	asO = *(*int32)(unsafe.Add(a, uint32(asN)+uint32(_consts[158])))
	asP = m.G5
	asQ = m.Env.PyDict_SetItem(m, aD, asO, asP)
	a = m.M
	if asQ < 0 {
		goto u
	}
	asR = m.G1
	asS = *(*int32)(unsafe.Add(a, uint32(asR)+uint32(_consts[159])))
	asT = m.G5
	asU = m.Env.PyDict_SetItem(m, aD, asS, asT)
	a = m.M
	if asU < 0 {
		goto u
	}
	asV = m.G1
	asW = *(*int32)(unsafe.Add(a, uint32(asV)+uint32(_consts[160])))
	asX = m.G5
	asY = m.Env.PyDict_SetItem(m, aD, asW, asX)
	a = m.M
	if asY < 0 {
		goto u
	}
	Df = 0
	Dg = m.G1
	asZ = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[1])))
	as0 = *(*int32)(unsafe.Add(a, uint32(Dg)+uint32(_consts[274])))
	as1 = m.Env.PyDict_SetItem(m, asZ, as0, aD)
	a = m.M
	if Df <= as1 {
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
	as2 = m.G1
	as3 = *(*int32)(unsafe.Add(a, uint32(as2)+uint32(_consts[37])))
	jR = Fn8272(m, as3)
	a = m.M
	if jR == 0 {
		x = Dj
		t = b
		y = 1
		goto b
	}
	Dk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Dk
	as4 = m.G1
	as5 = *(*int32)(unsafe.Add(a, uint32(as4)+uint32(_consts[275])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as5
	ht = Fn8283(m, jR, b+52, -2147483647, Dk)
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
	as6 = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[1])))
	as7 = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[275])))
	as8 = m.Env.PyDict_SetItem(m, as6, as7, ht)
	a = m.M
	if !(Dn <= as8) {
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
	as9 = m.G1
	ata = *(*int32)(unsafe.Add(a, uint32(as9)+uint32(_consts[39])))
	cy = Fn8272(m, ata)
	a = m.M
	if cy == 0 {
		goto eQ
	}
	R = m.Env.X_PyDict_NewPresized(m, int32(37))
	a = m.M
	if R != 0 {
		goto ki
	}
	T9 = cy
	Ua = 0
	Ub = 1082
	goto ke
eQ:
	x = 1082
	t = b
	y = 1
	goto b
ki:
	Dr = 0
	Ds = m.G1
	atb = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[174])))
	atc = *(*int32)(unsafe.Add(a, uint32(Ds)+uint32(_consts[29])))
	atd = m.Env.PyDict_SetItem(m, R, atb, atc)
	a = m.M
	if atd < Dr {
		aS = Dr
		goto t
	}
	Dt = 0
	Du = m.G1
	ate = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[112])))
	atf = *(*int32)(unsafe.Add(a, uint32(Du)+uint32(_consts[113])))
	atg = m.Env.PyDict_SetItem(m, R, ate, atf)
	a = m.M
	if atg < Dt {
		aS = Dt
		goto t
	}
	Dv = 0
	Dw = m.G1
	ath = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[114])))
	ati = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[115])))
	atj = m.Env.PyDict_SetItem(m, R, ath, ati)
	a = m.M
	if atj < Dv {
		aS = Dv
		goto t
	}
	Dx = 0
	Dy = m.G1
	atk = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[116])))
	atl = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[117])))
	atm = m.Env.PyDict_SetItem(m, R, atk, atl)
	a = m.M
	if atm < Dx {
		aS = Dx
		goto t
	}
	Dz = 0
	DA = m.G1
	atn = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[118])))
	ato = *(*int32)(unsafe.Add(a, uint32(DA)+uint32(_consts[113])))
	atp = m.Env.PyDict_SetItem(m, R, atn, ato)
	a = m.M
	if atp < Dz {
		aS = Dz
		goto t
	}
	DB = 0
	DC = m.G1
	atq = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[119])))
	atr = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[113])))
	ats = m.Env.PyDict_SetItem(m, R, atq, atr)
	a = m.M
	if ats < DB {
		aS = DB
		goto t
	}
	DD = 0
	DE = m.G1
	att = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[120])))
	atu = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[121])))
	atv = m.Env.PyDict_SetItem(m, R, att, atu)
	a = m.M
	if atv < DD {
		aS = DD
		goto t
	}
	DF = 0
	DG = m.G1
	atw = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[122])))
	atx = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[113])))
	aty = m.Env.PyDict_SetItem(m, R, atw, atx)
	a = m.M
	if aty < DF {
		aS = DF
		goto t
	}
	DH = 0
	DI = m.G1
	atz = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[123])))
	atA = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[124])))
	atB = m.Env.PyDict_SetItem(m, R, atz, atA)
	a = m.M
	if atB < DH {
		aS = DH
		goto t
	}
	DJ = 0
	DK = m.G1
	atC = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[125])))
	atD = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[126])))
	atE = m.Env.PyDict_SetItem(m, R, atC, atD)
	a = m.M
	if atE < DJ {
		aS = DJ
		goto t
	}
	DL = 0
	DM = m.G1
	atF = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[127])))
	atG = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[128])))
	atH = m.Env.PyDict_SetItem(m, R, atF, atG)
	a = m.M
	if atH < DL {
		aS = DL
		goto t
	}
	DN = 0
	DO = m.G1
	atI = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[149])))
	atJ = *(*int32)(unsafe.Add(a, uint32(DO)+uint32(_consts[150])))
	atK = m.Env.PyDict_SetItem(m, R, atI, atJ)
	a = m.M
	if atK < DN {
		aS = DN
		goto t
	}
	DP = 0
	DQ = m.G1
	atL = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[52])))
	atM = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[151])))
	atN = m.Env.PyDict_SetItem(m, R, atL, atM)
	a = m.M
	if atN < DP {
		aS = DP
		goto t
	}
	DR = 0
	DS = m.G1
	atO = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[152])))
	atP = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[153])))
	atQ = m.Env.PyDict_SetItem(m, R, atO, atP)
	a = m.M
	if atQ < DR {
		aS = DR
		goto t
	}
	DT = 0
	DU = m.G1
	atR = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[154])))
	atS = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[126])))
	atT = m.Env.PyDict_SetItem(m, R, atR, atS)
	a = m.M
	if atT < DT {
		aS = DT
		goto t
	}
	DV = 0
	DW = m.G1
	atU = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[155])))
	atV = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[126])))
	atW = m.Env.PyDict_SetItem(m, R, atU, atV)
	a = m.M
	if atW < DV {
		aS = DV
		goto t
	}
	DX = 0
	DY = m.G1
	atX = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[156])))
	atY = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[157])))
	atZ = m.Env.PyDict_SetItem(m, R, atX, atY)
	a = m.M
	if atZ < DX {
		aS = DX
		goto t
	}
	DZ = 0
	D0 = m.G1
	at0 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[158])))
	at1 = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[126])))
	at2 = m.Env.PyDict_SetItem(m, R, at0, at1)
	a = m.M
	if at2 < DZ {
		aS = DZ
		goto t
	}
	D1 = 0
	D2 = m.G1
	at3 = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[159])))
	at4 = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[126])))
	at5 = m.Env.PyDict_SetItem(m, R, at3, at4)
	a = m.M
	if at5 < D1 {
		aS = D1
		goto t
	}
	D3 = 0
	D4 = m.G1
	at6 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[160])))
	at7 = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[126])))
	at8 = m.Env.PyDict_SetItem(m, R, at6, at7)
	a = m.M
	if at8 < D3 {
		aS = D3
		goto t
	}
	D5 = 0
	D6 = m.G1
	at9 = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[142])))
	aua = *(*int32)(unsafe.Add(a, uint32(D6)+uint32(_consts[143])))
	aub = m.Env.PyDict_SetItem(m, R, at9, aua)
	a = m.M
	if aub < D5 {
		aS = D5
		goto t
	}
	D7 = 0
	D8 = m.G1
	auc = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[139])))
	aud = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[126])))
	aue = m.Env.PyDict_SetItem(m, R, auc, aud)
	a = m.M
	if aue < D7 {
		aS = D7
		goto t
	}
	D9 = m.G1
	auf = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[161])))
	aug = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[126])))
	auh = m.Env.PyDict_SetItem(m, R, auf, aug)
	a = m.M
	if auh < 0 {
		goto D
	}
	Ea = m.G1
	aui = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[129])))
	auj = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[130])))
	auk = m.Env.PyDict_SetItem(m, R, aui, auj)
	a = m.M
	if auk < 0 {
		goto D
	}
	Eb = m.G1
	aul = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[131])))
	aum = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[132])))
	aun = m.Env.PyDict_SetItem(m, R, aul, aum)
	a = m.M
	if aun < 0 {
		goto D
	}
	Ec = m.G1
	auo = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[133])))
	aup = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[134])))
	auq = m.Env.PyDict_SetItem(m, R, auo, aup)
	a = m.M
	if auq < 0 {
		goto D
	}
	Ed = m.G1
	aur = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[135])))
	aus = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[136])))
	aut = m.Env.PyDict_SetItem(m, R, aur, aus)
	a = m.M
	if aut < 0 {
		goto D
	}
	Ee = m.G1
	auu = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[137])))
	auv = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[138])))
	auw = m.Env.PyDict_SetItem(m, R, auu, auv)
	a = m.M
	if auw < 0 {
		goto D
	}
	Ef = m.G1
	aux = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[144])))
	auy = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[126])))
	auz = m.Env.PyDict_SetItem(m, R, aux, auy)
	a = m.M
	if auz < 0 {
		goto D
	}
	Eg = m.G1
	auA = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[145])))
	auB = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[115])))
	auC = m.Env.PyDict_SetItem(m, R, auA, auB)
	a = m.M
	if auC < 0 {
		goto D
	}
	Eh = m.G1
	auD = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[146])))
	auE = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[115])))
	auF = m.Env.PyDict_SetItem(m, R, auD, auE)
	a = m.M
	if auF < 0 {
		goto D
	}
	Ei = m.G1
	auG = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[140])))
	auH = *(*int32)(unsafe.Add(a, uint32(Ei)+uint32(_consts[115])))
	auI = m.Env.PyDict_SetItem(m, R, auG, auH)
	a = m.M
	if auI < 0 {
		goto D
	}
	Ej = m.G1
	auJ = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[141])))
	auK = *(*int32)(unsafe.Add(a, uint32(Ej)+uint32(_consts[115])))
	auL = m.Env.PyDict_SetItem(m, R, auJ, auK)
	a = m.M
	if auL < 0 {
		goto D
	}
	Ek = m.G1
	auM = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[147])))
	auN = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[276])))
	auO = m.Env.PyDict_SetItem(m, R, auM, auN)
	a = m.M
	if auO < 0 {
		goto D
	}
	El = m.G1
	auP = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[162])))
	auQ = *(*int32)(unsafe.Add(a, uint32(El)+uint32(_consts[126])))
	auR = m.Env.PyDict_SetItem(m, R, auP, auQ)
	a = m.M
	if auR < 0 {
		goto D
	}
	Em = m.G1
	auS = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[277])))
	auT = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[278])))
	auU = m.Env.PyDict_SetItem(m, R, auS, auT)
	a = m.M
	if auU < 0 {
		goto D
	}
	En = m.G1
	auV = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[190])))
	auW = *(*int32)(unsafe.Add(a, uint32(En)+uint32(_consts[33])))
	auX = m.Env.PyDict_SetItem(m, R, auV, auW)
	a = m.M
	if auX < 0 {
		goto D
	}
	jS = m.G1
	oD = 0
	auY = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[25])))
	auZ = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[106])))
	au0 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[1])))
	au1 = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[279])))
	Z = Fn8280(m, jS+885824, oD, auY, oD, auZ, au0, au1)
	a = m.M
	if Z == oD {
		goto D
	}
	au2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	oE = 0
	au3 = m.G1
	au4 = *(*int32)(unsafe.Add(a, uint32(au3)+uint32(_consts[280])))
	Eo = m.Env.PyObject_CallObject(m, au4, oE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+56)) = Eo
	if Eo != 0 {
		goto kj
	}
	Ep = 0
	T1 = R
	T2 = Ep
	T3 = oE
	T4 = cy
	T5 = Ep
	T6 = Z
	T7 = 1082
kk:
	T8 = 0
	bl = T1
	bm = T2
	bn = T8
	bo = T3
	bp = T4
	bq = T5
	br = T6
	bs = T7
	bt = T8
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
	au5 = m.G1
	au6 = *(*int32)(unsafe.Add(a, uint32(au5)+uint32(_consts[100])))
	Eq = Fn8272(m, au6)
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
	au7 = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(au7)+8)) = Eq
	au8 = m.G1
	au9 = *(*int32)(unsafe.Add(a, uint32(au8)+uint32(_consts[100])))
	Er = Fn8272(m, au9)
	a = m.M
	if Er == 0 {
		aA = 1087
		goto n
	}
	ava = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(ava)+12)) = Er
	avb = m.G1
	avc = *(*int32)(unsafe.Add(a, uint32(avb)+uint32(_consts[100])))
	Es = Fn8272(m, avc)
	a = m.M
	if Es == 0 {
		aA = 1088
		goto n
	}
	avd = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avd)+16)) = Es
	ave = m.G1
	avf = *(*int32)(unsafe.Add(a, uint32(ave)+uint32(_consts[100])))
	Et = Fn8272(m, avf)
	a = m.M
	if Et == 0 {
		aA = 1089
		goto n
	}
	avg = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avg)+20)) = Et
	avh = m.G1
	avi = *(*int32)(unsafe.Add(a, uint32(avh)+uint32(_consts[100])))
	Eu = Fn8272(m, avi)
	a = m.M
	if Eu == 0 {
		aA = 1090
		goto n
	}
	avj = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avj)+24)) = Eu
	avk = m.G1
	avl = *(*int32)(unsafe.Add(a, uint32(avk)+uint32(_consts[100])))
	Ev = Fn8272(m, avl)
	a = m.M
	if Ev == 0 {
		aA = 1091
		goto n
	}
	avm = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avm)+28)) = Ev
	avn = m.G1
	avo = *(*int32)(unsafe.Add(a, uint32(avn)+uint32(_consts[100])))
	Ew = Fn8272(m, avo)
	a = m.M
	if Ew == 0 {
		aA = 1092
		goto n
	}
	avp = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avp)+32)) = Ew
	avq = m.G1
	avr = *(*int32)(unsafe.Add(a, uint32(avq)+uint32(_consts[100])))
	Ex = Fn8272(m, avr)
	a = m.M
	if Ex == 0 {
		aA = 1093
		goto n
	}
	avs = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avs)+36)) = Ex
	avt = m.G1
	avu = *(*int32)(unsafe.Add(a, uint32(avt)+uint32(_consts[100])))
	Ey = Fn8272(m, avu)
	a = m.M
	if Ey == 0 {
		aA = 1094
		goto n
	}
	avv = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avv)+40)) = Ey
	avw = m.G1
	avx = *(*int32)(unsafe.Add(a, uint32(avw)+uint32(_consts[100])))
	Ez = Fn8272(m, avx)
	a = m.M
	if Ez == 0 {
		aA = 1095
		goto n
	}
	avy = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avy)+44)) = Ez
	avz = m.G1
	avA = *(*int32)(unsafe.Add(a, uint32(avz)+uint32(_consts[100])))
	EA = Fn8272(m, avA)
	a = m.M
	if EA == 0 {
		aA = 1096
		goto n
	}
	avB = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avB)+48)) = EA
	avC = m.G1
	avD = *(*int32)(unsafe.Add(a, uint32(avC)+uint32(_consts[100])))
	EB = Fn8272(m, avD)
	a = m.M
	if EB == 0 {
		aA = 1097
		goto n
	}
	avE = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avE)+52)) = EB
	avF = m.G1
	avG = *(*int32)(unsafe.Add(a, uint32(avF)+uint32(_consts[100])))
	EC = Fn8272(m, avG)
	a = m.M
	if EC == 0 {
		aA = 1098
		goto n
	}
	avH = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avH)+56)) = EC
	avI = m.G1
	avJ = *(*int32)(unsafe.Add(a, uint32(avI)+uint32(_consts[100])))
	ED = Fn8272(m, avJ)
	a = m.M
	if ED == 0 {
		aA = 1099
		goto n
	}
	avK = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avK)+60)) = ED
	avL = m.G1
	avM = *(*int32)(unsafe.Add(a, uint32(avL)+uint32(_consts[100])))
	EE = Fn8272(m, avM)
	a = m.M
	if EE == 0 {
		aA = 1100
		goto n
	}
	avN = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avN)+64)) = EE
	avO = m.G1
	avP = *(*int32)(unsafe.Add(a, uint32(avO)+uint32(_consts[100])))
	EF = Fn8272(m, avP)
	a = m.M
	if EF == 0 {
		aA = 1101
		goto n
	}
	avQ = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avQ)+68)) = EF
	avR = m.G1
	avS = *(*int32)(unsafe.Add(a, uint32(avR)+uint32(_consts[100])))
	EG = Fn8272(m, avS)
	a = m.M
	if EG == 0 {
		aA = 1102
		goto n
	}
	avT = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avT)+72)) = EG
	avU = m.G1
	avV = *(*int32)(unsafe.Add(a, uint32(avU)+uint32(_consts[100])))
	EH = Fn8272(m, avV)
	a = m.M
	if EH == 0 {
		aA = 1103
		goto n
	}
	avW = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avW)+76)) = EH
	avX = m.G1
	avY = *(*int32)(unsafe.Add(a, uint32(avX)+uint32(_consts[100])))
	EI = Fn8272(m, avY)
	a = m.M
	if EI == 0 {
		aA = 1104
		goto n
	}
	avZ = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(avZ)+80)) = EI
	av0 = m.G1
	av1 = *(*int32)(unsafe.Add(a, uint32(av0)+uint32(_consts[100])))
	EJ = Fn8272(m, av1)
	a = m.M
	if EJ == 0 {
		aA = 1105
		goto n
	}
	av2 = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(av2)+84)) = EJ
	av3 = m.G1
	av4 = *(*int32)(unsafe.Add(a, uint32(av3)+uint32(_consts[100])))
	EK = Fn8272(m, av4)
	a = m.M
	if EK == 0 {
		aA = 1106
		goto n
	}
	av5 = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(av5)+88)) = EK
	av6 = m.G1
	av7 = *(*int32)(unsafe.Add(a, uint32(av6)+uint32(_consts[100])))
	EL = Fn8272(m, av7)
	a = m.M
	if EL == 0 {
		aA = 1107
		goto n
	}
	av8 = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(av8)+92)) = EL
	av9 = m.G1
	awa = *(*int32)(unsafe.Add(a, uint32(av9)+uint32(_consts[100])))
	EM = Fn8272(m, awa)
	a = m.M
	if EM == 0 {
		aA = 1108
		goto n
	}
	awb = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awb)+96)) = EM
	awc = m.G1
	awd = *(*int32)(unsafe.Add(a, uint32(awc)+uint32(_consts[100])))
	EN = Fn8272(m, awd)
	a = m.M
	if EN == 0 {
		aA = 1109
		goto n
	}
	awe = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awe)+100)) = EN
	awf = m.G1
	awg = *(*int32)(unsafe.Add(a, uint32(awf)+uint32(_consts[100])))
	EO = Fn8272(m, awg)
	a = m.M
	if EO == 0 {
		aA = 1110
		goto n
	}
	awh = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awh)+104)) = EO
	awi = m.G1
	awj = *(*int32)(unsafe.Add(a, uint32(awi)+uint32(_consts[100])))
	EP = Fn8272(m, awj)
	a = m.M
	if EP == 0 {
		aA = 1111
		goto n
	}
	awk = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awk)+108)) = EP
	awl = m.G1
	awm = *(*int32)(unsafe.Add(a, uint32(awl)+uint32(_consts[100])))
	EQ = Fn8272(m, awm)
	a = m.M
	if EQ == 0 {
		aA = 1112
		goto n
	}
	awn = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awn)+112)) = EQ
	awo = m.G1
	awp = *(*int32)(unsafe.Add(a, uint32(awo)+uint32(_consts[100])))
	ER = Fn8272(m, awp)
	a = m.M
	if ER == 0 {
		aA = 1113
		goto n
	}
	awq = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awq)+116)) = ER
	awr = m.G1
	aws = *(*int32)(unsafe.Add(a, uint32(awr)+uint32(_consts[100])))
	ES = Fn8272(m, aws)
	a = m.M
	if ES == 0 {
		aA = 1114
		goto n
	}
	awt = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awt)+120)) = ES
	awu = m.G1
	awv = *(*int32)(unsafe.Add(a, uint32(awu)+uint32(_consts[100])))
	ET = Fn8272(m, awv)
	a = m.M
	if ET == 0 {
		aA = 1115
		goto n
	}
	aww = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(aww)+124)) = ET
	awx = m.G1
	awy = *(*int32)(unsafe.Add(a, uint32(awx)+uint32(_consts[100])))
	EU = Fn8272(m, awy)
	a = m.M
	if EU == 0 {
		aA = 1116
		goto n
	}
	awz = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awz)+128)) = EU
	awA = m.G1
	awB = *(*int32)(unsafe.Add(a, uint32(awA)+uint32(_consts[100])))
	EV = Fn8272(m, awB)
	a = m.M
	if EV == 0 {
		aA = 1117
		goto n
	}
	awC = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awC)+132)) = EV
	awD = m.G1
	awE = *(*int32)(unsafe.Add(a, uint32(awD)+uint32(_consts[100])))
	EW = Fn8272(m, awE)
	a = m.M
	if EW == 0 {
		aA = 1118
		goto n
	}
	awF = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awF)+136)) = EW
	awG = m.G1
	awH = *(*int32)(unsafe.Add(a, uint32(awG)+uint32(_consts[100])))
	EX = Fn8272(m, awH)
	a = m.M
	if EX == 0 {
		aA = 1119
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = R
	awI = *(*int32)(unsafe.Add(a, uint32(Z)+56))
	*(*int32)(unsafe.Add(a, uint32(awI)+140)) = EX
	awJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(Z)+72)) = awJ + 4449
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
	hu = Fn8283(m, cy, b+52, -2147483647, EY)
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
	awK = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[1])))
	awL = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[25])))
	awM = m.Env.PyDict_SetItem(m, awK, awL, hu)
	a = m.M
	if !(E3 <= awM) {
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
	awN = m.G1
	awO = *(*int32)(unsafe.Add(a, uint32(awN)+uint32(_consts[39])))
	c0 = Fn8272(m, awO)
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
	awP = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[174])))
	awQ = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[33])))
	awR = m.Env.PyDict_SetItem(m, S, awP, awQ)
	a = m.M
	if awR < 0 {
		goto g
	}
	Fa = m.G1
	awS = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[112])))
	awT = *(*int32)(unsafe.Add(a, uint32(Fa)+uint32(_consts[113])))
	awU = m.Env.PyDict_SetItem(m, S, awS, awT)
	a = m.M
	if awU < 0 {
		goto g
	}
	Fb = m.G1
	awV = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[114])))
	awW = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[115])))
	awX = m.Env.PyDict_SetItem(m, S, awV, awW)
	a = m.M
	if awX < 0 {
		goto g
	}
	Fc = m.G1
	awY = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[116])))
	awZ = *(*int32)(unsafe.Add(a, uint32(Fc)+uint32(_consts[117])))
	aw0 = m.Env.PyDict_SetItem(m, S, awY, awZ)
	a = m.M
	if aw0 < 0 {
		goto g
	}
	Fd = m.G1
	aw1 = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[118])))
	aw2 = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[113])))
	aw3 = m.Env.PyDict_SetItem(m, S, aw1, aw2)
	a = m.M
	if aw3 < 0 {
		goto g
	}
	Fe = m.G1
	aw4 = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[119])))
	aw5 = *(*int32)(unsafe.Add(a, uint32(Fe)+uint32(_consts[113])))
	aw6 = m.Env.PyDict_SetItem(m, S, aw4, aw5)
	a = m.M
	if aw6 < 0 {
		goto g
	}
	Ff = m.G1
	aw7 = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[120])))
	aw8 = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[121])))
	aw9 = m.Env.PyDict_SetItem(m, S, aw7, aw8)
	a = m.M
	if aw9 < 0 {
		goto g
	}
	Fg = m.G1
	axa = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[122])))
	axb = *(*int32)(unsafe.Add(a, uint32(Fg)+uint32(_consts[113])))
	axc = m.Env.PyDict_SetItem(m, S, axa, axb)
	a = m.M
	if axc < 0 {
		goto g
	}
	Fh = m.G1
	axd = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[123])))
	axe = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[124])))
	axf = m.Env.PyDict_SetItem(m, S, axd, axe)
	a = m.M
	if axf < 0 {
		goto g
	}
	Fi = m.G1
	axg = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[125])))
	axh = *(*int32)(unsafe.Add(a, uint32(Fi)+uint32(_consts[126])))
	axi = m.Env.PyDict_SetItem(m, S, axg, axh)
	a = m.M
	if axi < 0 {
		goto g
	}
	Fj = m.G1
	axj = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[127])))
	axk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[128])))
	axl = m.Env.PyDict_SetItem(m, S, axj, axk)
	a = m.M
	if axl < 0 {
		goto g
	}
	Fk = m.G1
	axm = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[149])))
	axn = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[150])))
	axo = m.Env.PyDict_SetItem(m, S, axm, axn)
	a = m.M
	if axo < 0 {
		goto g
	}
	Fl = m.G1
	axp = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[52])))
	axq = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[151])))
	axr = m.Env.PyDict_SetItem(m, S, axp, axq)
	a = m.M
	if axr < 0 {
		goto g
	}
	Fm = m.G1
	axs = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[152])))
	axt = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[153])))
	axu = m.Env.PyDict_SetItem(m, S, axs, axt)
	a = m.M
	if axu < 0 {
		goto g
	}
	Fn = m.G1
	axv = *(*int32)(unsafe.Add(a, uint32(Fn)+uint32(_consts[154])))
	axw = *(*int32)(unsafe.Add(a, uint32(Fn)+uint32(_consts[126])))
	axx = m.Env.PyDict_SetItem(m, S, axv, axw)
	a = m.M
	if axx < 0 {
		goto g
	}
	Fo = m.G1
	axy = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[155])))
	axz = *(*int32)(unsafe.Add(a, uint32(Fo)+uint32(_consts[239])))
	axA = m.Env.PyDict_SetItem(m, S, axy, axz)
	a = m.M
	if axA < 0 {
		goto g
	}
	Fp = m.G1
	axB = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[156])))
	axC = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[157])))
	axD = m.Env.PyDict_SetItem(m, S, axB, axC)
	a = m.M
	if axD < 0 {
		goto g
	}
	Fq = m.G1
	axE = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[158])))
	axF = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[126])))
	axG = m.Env.PyDict_SetItem(m, S, axE, axF)
	a = m.M
	if axG < 0 {
		goto g
	}
	Fr = m.G1
	axH = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[159])))
	axI = *(*int32)(unsafe.Add(a, uint32(Fr)+uint32(_consts[126])))
	axJ = m.Env.PyDict_SetItem(m, S, axH, axI)
	a = m.M
	if axJ < 0 {
		goto g
	}
	Fs = m.G1
	axK = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[160])))
	axL = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[126])))
	axM = m.Env.PyDict_SetItem(m, S, axK, axL)
	a = m.M
	if axM < 0 {
		goto g
	}
	Ft = m.G1
	axN = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[142])))
	axO = *(*int32)(unsafe.Add(a, uint32(Ft)+uint32(_consts[143])))
	axP = m.Env.PyDict_SetItem(m, S, axN, axO)
	a = m.M
	if axP < 0 {
		goto g
	}
	Fu = m.G1
	axQ = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[139])))
	axR = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[126])))
	axS = m.Env.PyDict_SetItem(m, S, axQ, axR)
	a = m.M
	if axS < 0 {
		goto g
	}
	Fv = m.G1
	axT = *(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[161])))
	axU = *(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[126])))
	axV = m.Env.PyDict_SetItem(m, S, axT, axU)
	a = m.M
	if axV < 0 {
		goto g
	}
	Fw = m.G1
	axW = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[129])))
	axX = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[130])))
	axY = m.Env.PyDict_SetItem(m, S, axW, axX)
	a = m.M
	if axY < 0 {
		goto g
	}
	Fx = m.G1
	axZ = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[131])))
	ax0 = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[132])))
	ax1 = m.Env.PyDict_SetItem(m, S, axZ, ax0)
	a = m.M
	if ax1 < 0 {
		goto g
	}
	Fy = m.G1
	ax2 = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[133])))
	ax3 = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[134])))
	ax4 = m.Env.PyDict_SetItem(m, S, ax2, ax3)
	a = m.M
	if ax4 < 0 {
		goto g
	}
	Fz = m.G1
	ax5 = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[135])))
	ax6 = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[136])))
	ax7 = m.Env.PyDict_SetItem(m, S, ax5, ax6)
	a = m.M
	if ax7 < 0 {
		goto g
	}
	FA = m.G1
	ax8 = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[137])))
	ax9 = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[138])))
	aya = m.Env.PyDict_SetItem(m, S, ax8, ax9)
	a = m.M
	if aya < 0 {
		goto g
	}
	FB = m.G1
	ayb = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[144])))
	ayc = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[126])))
	ayd = m.Env.PyDict_SetItem(m, S, ayb, ayc)
	a = m.M
	if ayd < 0 {
		goto g
	}
	FC = m.G1
	aye = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[145])))
	ayf = *(*int32)(unsafe.Add(a, uint32(FC)+uint32(_consts[115])))
	ayg = m.Env.PyDict_SetItem(m, S, aye, ayf)
	a = m.M
	if ayg < 0 {
		goto g
	}
	FD = m.G1
	ayh = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[146])))
	ayi = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[115])))
	ayj = m.Env.PyDict_SetItem(m, S, ayh, ayi)
	a = m.M
	if ayj < 0 {
		goto g
	}
	FE = m.G1
	ayk = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[140])))
	ayl = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[115])))
	aym = m.Env.PyDict_SetItem(m, S, ayk, ayl)
	a = m.M
	if aym < 0 {
		goto g
	}
	FF = m.G1
	ayn = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[141])))
	ayo = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[115])))
	ayp = m.Env.PyDict_SetItem(m, S, ayn, ayo)
	a = m.M
	if ayp < 0 {
		goto g
	}
	FG = m.G1
	ayq = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[147])))
	ayr = *(*int32)(unsafe.Add(a, uint32(FG)+uint32(_consts[276])))
	ays = m.Env.PyDict_SetItem(m, S, ayq, ayr)
	a = m.M
	if ays < 0 {
		goto g
	}
	FH = m.G1
	ayt = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[162])))
	ayu = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[126])))
	ayv = m.Env.PyDict_SetItem(m, S, ayt, ayu)
	a = m.M
	if ayv < 0 {
		goto g
	}
	FI = m.G1
	ayw = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[277])))
	ayx = *(*int32)(unsafe.Add(a, uint32(FI)+uint32(_consts[278])))
	ayy = m.Env.PyDict_SetItem(m, S, ayw, ayx)
	a = m.M
	if ayy < 0 {
		goto g
	}
	FJ = m.G1
	ayz = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[190])))
	ayA = *(*int32)(unsafe.Add(a, uint32(FJ)+uint32(_consts[33])))
	ayB = m.Env.PyDict_SetItem(m, S, ayz, ayA)
	a = m.M
	if ayB < 0 {
		goto g
	}
	jU = m.G1
	oF = 0
	ayC = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[25])))
	ayD = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[106])))
	ayE = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[1])))
	ayF = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[281])))
	ac = Fn8280(m, jU+885840, oF, ayC, oF, ayD, ayE, ayF)
	a = m.M
	if ac == oF {
		goto g
	}
	ayG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	oG = 0
	ayH = m.G1
	ayI = *(*int32)(unsafe.Add(a, uint32(ayH)+uint32(_consts[282])))
	FK = m.Env.PyObject_CallObject(m, ayI, oG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+56)) = FK
	if FK != 0 {
		goto kn
	}
	bF = 1122
J:
	TZ = 0
	Vn = ac
	Vo = TZ
	Vp = oG
	Vq = TZ
	Vr = S
	Vs = c0
	Vt = bF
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
	ayJ = m.G1
	ayK = *(*int32)(unsafe.Add(a, uint32(ayJ)+uint32(_consts[100])))
	FL = Fn8272(m, ayK)
	a = m.M
	if FL == 0 {
		bF = 1126
		goto J
	}
	ayL = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ayL)+8)) = FL
	ayM = m.G1
	ayN = *(*int32)(unsafe.Add(a, uint32(ayM)+uint32(_consts[100])))
	FM = Fn8272(m, ayN)
	a = m.M
	if FM == 0 {
		bF = 1127
		goto J
	}
	ayO = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ayO)+12)) = FM
	ayP = m.G1
	ayQ = *(*int32)(unsafe.Add(a, uint32(ayP)+uint32(_consts[100])))
	FN = Fn8272(m, ayQ)
	a = m.M
	if FN == 0 {
		bF = 1128
		goto J
	}
	ayR = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ayR)+16)) = FN
	ayS = m.G1
	ayT = *(*int32)(unsafe.Add(a, uint32(ayS)+uint32(_consts[100])))
	FO = Fn8272(m, ayT)
	a = m.M
	if FO == 0 {
		bF = 1129
		goto J
	}
	ayU = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ayU)+20)) = FO
	ayV = m.G1
	ayW = *(*int32)(unsafe.Add(a, uint32(ayV)+uint32(_consts[100])))
	FP = Fn8272(m, ayW)
	a = m.M
	if FP == 0 {
		bF = 1130
		goto J
	}
	ayX = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ayX)+24)) = FP
	ayY = m.G1
	ayZ = *(*int32)(unsafe.Add(a, uint32(ayY)+uint32(_consts[100])))
	FQ = Fn8272(m, ayZ)
	a = m.M
	if FQ == 0 {
		bF = 1131
		goto J
	}
	ay0 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ay0)+28)) = FQ
	ay1 = m.G1
	ay2 = *(*int32)(unsafe.Add(a, uint32(ay1)+uint32(_consts[100])))
	FR = Fn8272(m, ay2)
	a = m.M
	if FR == 0 {
		bF = 1132
		goto J
	}
	ay3 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ay3)+32)) = FR
	ay4 = m.G1
	ay5 = *(*int32)(unsafe.Add(a, uint32(ay4)+uint32(_consts[100])))
	FS = Fn8272(m, ay5)
	a = m.M
	if FS == 0 {
		bF = 1133
		goto J
	}
	ay6 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ay6)+36)) = FS
	ay7 = m.G1
	ay8 = *(*int32)(unsafe.Add(a, uint32(ay7)+uint32(_consts[100])))
	FT = Fn8272(m, ay8)
	a = m.M
	if FT == 0 {
		bF = 1134
		goto J
	}
	ay9 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(ay9)+40)) = FT
	aza = m.G1
	azb = *(*int32)(unsafe.Add(a, uint32(aza)+uint32(_consts[100])))
	FU = Fn8272(m, azb)
	a = m.M
	if FU == 0 {
		bF = 1135
		goto J
	}
	azc = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azc)+44)) = FU
	azd = m.G1
	aze = *(*int32)(unsafe.Add(a, uint32(azd)+uint32(_consts[100])))
	FV = Fn8272(m, aze)
	a = m.M
	if FV == 0 {
		bF = 1136
		goto J
	}
	azf = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azf)+48)) = FV
	azg = m.G1
	azh = *(*int32)(unsafe.Add(a, uint32(azg)+uint32(_consts[100])))
	FW = Fn8272(m, azh)
	a = m.M
	if FW == 0 {
		bF = 1137
		goto J
	}
	azi = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azi)+52)) = FW
	azj = m.G1
	azk = *(*int32)(unsafe.Add(a, uint32(azj)+uint32(_consts[100])))
	FX = Fn8272(m, azk)
	a = m.M
	if FX != 0 {
		goto ko
	}
	aW = 1138
x:
	TQ = 0
	TR = ac
	TS = TQ
	TT = oG
	TU = TQ
	TV = S
	TW = c0
	TX = aW
kp:
	TY = 0
	bl = TR
	bm = TS
	bn = TT
	bo = TU
	bp = TY
	bq = TV
	br = TW
	bs = TX
	bt = TY
	goto C
ko:
	azl = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azl)+56)) = FX
	azm = m.G1
	azn = *(*int32)(unsafe.Add(a, uint32(azm)+uint32(_consts[100])))
	FY = Fn8272(m, azn)
	a = m.M
	if FY == 0 {
		aW = 1139
		goto x
	}
	azo = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azo)+60)) = FY
	azp = m.G1
	azq = *(*int32)(unsafe.Add(a, uint32(azp)+uint32(_consts[100])))
	FZ = Fn8272(m, azq)
	a = m.M
	if FZ == 0 {
		aW = 1141
		goto x
	}
	azr = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azr)+64)) = FZ
	azs = m.G1
	azt = *(*int32)(unsafe.Add(a, uint32(azs)+uint32(_consts[100])))
	F0 = Fn8272(m, azt)
	a = m.M
	if F0 == 0 {
		aW = 1142
		goto x
	}
	azu = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azu)+68)) = F0
	azv = m.G1
	azw = *(*int32)(unsafe.Add(a, uint32(azv)+uint32(_consts[100])))
	F1 = Fn8272(m, azw)
	a = m.M
	if F1 == 0 {
		aW = 1143
		goto x
	}
	azx = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azx)+72)) = F1
	azy = m.G1
	azz = *(*int32)(unsafe.Add(a, uint32(azy)+uint32(_consts[100])))
	F2 = Fn8272(m, azz)
	a = m.M
	if F2 == 0 {
		aW = 1144
		goto x
	}
	azA = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azA)+76)) = F2
	azB = m.G1
	azC = *(*int32)(unsafe.Add(a, uint32(azB)+uint32(_consts[100])))
	F3 = Fn8272(m, azC)
	a = m.M
	if F3 == 0 {
		aW = 1145
		goto x
	}
	azD = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azD)+80)) = F3
	azE = m.G1
	azF = *(*int32)(unsafe.Add(a, uint32(azE)+uint32(_consts[100])))
	F4 = Fn8272(m, azF)
	a = m.M
	if F4 == 0 {
		aW = 1146
		goto x
	}
	azG = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azG)+84)) = F4
	azH = m.G1
	azI = *(*int32)(unsafe.Add(a, uint32(azH)+uint32(_consts[100])))
	F5 = Fn8272(m, azI)
	a = m.M
	if F5 == 0 {
		aW = 1147
		goto x
	}
	azJ = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azJ)+88)) = F5
	azK = m.G1
	azL = *(*int32)(unsafe.Add(a, uint32(azK)+uint32(_consts[100])))
	F6 = Fn8272(m, azL)
	a = m.M
	if F6 == 0 {
		aW = 1148
		goto x
	}
	azM = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azM)+92)) = F6
	azN = m.G1
	azO = *(*int32)(unsafe.Add(a, uint32(azN)+uint32(_consts[100])))
	F7 = Fn8272(m, azO)
	a = m.M
	if F7 == 0 {
		aW = 1149
		goto x
	}
	azP = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azP)+96)) = F7
	azQ = m.G1
	azR = *(*int32)(unsafe.Add(a, uint32(azQ)+uint32(_consts[100])))
	F8 = Fn8272(m, azR)
	a = m.M
	if F8 == 0 {
		aW = 1150
		goto x
	}
	azS = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azS)+100)) = F8
	azT = m.G1
	azU = *(*int32)(unsafe.Add(a, uint32(azT)+uint32(_consts[100])))
	F9 = Fn8272(m, azU)
	a = m.M
	if F9 == 0 {
		aW = 1151
		goto x
	}
	azV = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azV)+104)) = F9
	azW = m.G1
	azX = *(*int32)(unsafe.Add(a, uint32(azW)+uint32(_consts[100])))
	Ga = Fn8272(m, azX)
	a = m.M
	if Ga == 0 {
		aW = 1152
		goto x
	}
	azY = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(azY)+108)) = Ga
	azZ = m.G1
	az0 = *(*int32)(unsafe.Add(a, uint32(azZ)+uint32(_consts[100])))
	Gb = Fn8272(m, az0)
	a = m.M
	if Gb == 0 {
		aW = 1153
		goto x
	}
	az1 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(az1)+112)) = Gb
	az2 = m.G1
	az3 = *(*int32)(unsafe.Add(a, uint32(az2)+uint32(_consts[100])))
	Gc = Fn8272(m, az3)
	a = m.M
	if Gc == 0 {
		aW = 1154
		goto x
	}
	az4 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(az4)+116)) = Gc
	az5 = m.G1
	az6 = *(*int32)(unsafe.Add(a, uint32(az5)+uint32(_consts[100])))
	Gd = Fn8272(m, az6)
	a = m.M
	if Gd == 0 {
		aW = 1155
		goto x
	}
	az7 = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(az7)+120)) = Gd
	az8 = m.G1
	az9 = *(*int32)(unsafe.Add(a, uint32(az8)+uint32(_consts[100])))
	Ge = Fn8272(m, az9)
	a = m.M
	if Ge == 0 {
		aW = 1156
		goto x
	}
	aAa = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(aAa)+124)) = Ge
	aAb = m.G1
	aAc = *(*int32)(unsafe.Add(a, uint32(aAb)+uint32(_consts[100])))
	Gf = Fn8272(m, aAc)
	a = m.M
	if Gf == 0 {
		aW = 1157
		goto x
	}
	aAd = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(aAd)+128)) = Gf
	aAe = m.G1
	aAf = *(*int32)(unsafe.Add(a, uint32(aAe)+uint32(_consts[100])))
	Gg = Fn8272(m, aAf)
	a = m.M
	if Gg == 0 {
		aW = 1158
		goto x
	}
	aAg = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(aAg)+132)) = Gg
	aAh = m.G1
	aAi = *(*int32)(unsafe.Add(a, uint32(aAh)+uint32(_consts[100])))
	Gh = Fn8272(m, aAi)
	a = m.M
	if Gh == 0 {
		aW = 1159
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+76)) = S
	aAj = *(*int32)(unsafe.Add(a, uint32(ac)+56))
	*(*int32)(unsafe.Add(a, uint32(aAj)+136)) = Gh
	aAk = m.G2
	*(*int32)(unsafe.Add(a, uint32(ac)+72)) = aAk + 4450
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
	hv = Fn8283(m, c0, b+52, -2147483647, Gi)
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
	aAl = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[1])))
	aAm = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[25])))
	aAn = m.Env.PyDict_SetItem(m, aAl, aAm, hv)
	a = m.M
	if !(Gn <= aAn) {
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
	aAo = m.G1
	aAp = *(*int32)(unsafe.Add(a, uint32(aAo)+uint32(_consts[39])))
	T = Fn8272(m, aAp)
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
	TR = T
	TS = jW
	TT = jW
	TU = jW
	TV = jW
	TW = jW
	TX = an
	goto kp
eY:
	x = 1162
	t = b
	y = 1
	goto b
kq:
	Gr = m.G1
	aAq = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[174])))
	aAr = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[275])))
	aAs = m.Env.PyDict_SetItem(m, g, aAq, aAr)
	a = m.M
	if aAs < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	Gs = m.G1
	aAt = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[112])))
	aAu = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[113])))
	aAv = m.Env.PyDict_SetItem(m, g, aAt, aAu)
	a = m.M
	if aAv < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	Gt = m.G1
	aAw = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[114])))
	aAx = *(*int32)(unsafe.Add(a, uint32(Gt)+uint32(_consts[115])))
	aAy = m.Env.PyDict_SetItem(m, g, aAw, aAx)
	a = m.M
	if aAy < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	Gu = m.G1
	aAz = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[116])))
	aAA = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[117])))
	aAB = m.Env.PyDict_SetItem(m, g, aAz, aAA)
	a = m.M
	if aAB < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	Gv = m.G1
	aAC = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[118])))
	aAD = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[113])))
	aAE = m.Env.PyDict_SetItem(m, g, aAC, aAD)
	a = m.M
	if aAE < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	Gw = m.G1
	aAF = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[119])))
	aAG = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[113])))
	aAH = m.Env.PyDict_SetItem(m, g, aAF, aAG)
	a = m.M
	if aAH < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	Gx = m.G1
	aAI = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[120])))
	aAJ = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[121])))
	aAK = m.Env.PyDict_SetItem(m, g, aAI, aAJ)
	a = m.M
	if aAK < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	Gy = m.G1
	aAL = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[122])))
	aAM = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[113])))
	aAN = m.Env.PyDict_SetItem(m, g, aAL, aAM)
	a = m.M
	if aAN < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	Gz = m.G1
	aAO = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[123])))
	aAP = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[124])))
	aAQ = m.Env.PyDict_SetItem(m, g, aAO, aAP)
	a = m.M
	if aAQ < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GA = m.G1
	aAR = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[125])))
	aAS = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[126])))
	aAT = m.Env.PyDict_SetItem(m, g, aAR, aAS)
	a = m.M
	if aAT < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GB = m.G1
	aAU = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[127])))
	aAV = *(*int32)(unsafe.Add(a, uint32(GB)+uint32(_consts[128])))
	aAW = m.Env.PyDict_SetItem(m, g, aAU, aAV)
	a = m.M
	if aAW < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GC = m.G1
	aAX = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[149])))
	aAY = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[150])))
	aAZ = m.Env.PyDict_SetItem(m, g, aAX, aAY)
	a = m.M
	if aAZ < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GD = m.G1
	aA0 = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[52])))
	aA1 = *(*int32)(unsafe.Add(a, uint32(GD)+uint32(_consts[151])))
	aA2 = m.Env.PyDict_SetItem(m, g, aA0, aA1)
	a = m.M
	if aA2 < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GE = m.G1
	aA3 = *(*int32)(unsafe.Add(a, uint32(GE)+uint32(_consts[152])))
	aA4 = *(*int32)(unsafe.Add(a, uint32(GE)+uint32(_consts[153])))
	aA5 = m.Env.PyDict_SetItem(m, g, aA3, aA4)
	a = m.M
	if aA5 < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GF = m.G1
	aA6 = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[154])))
	aA7 = *(*int32)(unsafe.Add(a, uint32(GF)+uint32(_consts[126])))
	aA8 = m.Env.PyDict_SetItem(m, g, aA6, aA7)
	a = m.M
	if aA8 < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GG = m.G1
	aA9 = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[155])))
	aBa = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[244])))
	aBb = m.Env.PyDict_SetItem(m, g, aA9, aBa)
	a = m.M
	if aBb < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GH = m.G1
	aBc = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[156])))
	aBd = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[157])))
	aBe = m.Env.PyDict_SetItem(m, g, aBc, aBd)
	a = m.M
	if aBe < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GI = m.G1
	aBf = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[158])))
	aBg = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[126])))
	aBh = m.Env.PyDict_SetItem(m, g, aBf, aBg)
	a = m.M
	if aBh < 0 {
		a4 = T
		a5 = g
		a6 = an
		goto z
	}
	GJ = m.G1
	aBi = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[159])))
	aBj = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[126])))
	aBk = m.Env.PyDict_SetItem(m, g, aBi, aBj)
	a = m.M
	if aBk < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GK = m.G1
	aBl = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[160])))
	aBm = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[126])))
	aBn = m.Env.PyDict_SetItem(m, g, aBl, aBm)
	a = m.M
	if aBn < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GL = m.G1
	aBo = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[142])))
	aBp = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[143])))
	aBq = m.Env.PyDict_SetItem(m, g, aBo, aBp)
	a = m.M
	if aBq < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GM = m.G1
	aBr = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[139])))
	aBs = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[126])))
	aBt = m.Env.PyDict_SetItem(m, g, aBr, aBs)
	a = m.M
	if aBt < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GN = m.G1
	aBu = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[161])))
	aBv = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[126])))
	aBw = m.Env.PyDict_SetItem(m, g, aBu, aBv)
	a = m.M
	if aBw < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GO = m.G1
	aBx = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[129])))
	aBy = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[130])))
	aBz = m.Env.PyDict_SetItem(m, g, aBx, aBy)
	a = m.M
	if aBz < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GP = m.G1
	aBA = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[131])))
	aBB = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[132])))
	aBC = m.Env.PyDict_SetItem(m, g, aBA, aBB)
	a = m.M
	if aBC < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GQ = m.G1
	aBD = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[133])))
	aBE = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[134])))
	aBF = m.Env.PyDict_SetItem(m, g, aBD, aBE)
	a = m.M
	if aBF < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GR = m.G1
	aBG = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[135])))
	aBH = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[136])))
	aBI = m.Env.PyDict_SetItem(m, g, aBG, aBH)
	a = m.M
	if aBI < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GS = m.G1
	aBJ = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[137])))
	aBK = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[138])))
	aBL = m.Env.PyDict_SetItem(m, g, aBJ, aBK)
	a = m.M
	if aBL < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GT = m.G1
	aBM = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[144])))
	aBN = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[126])))
	aBO = m.Env.PyDict_SetItem(m, g, aBM, aBN)
	a = m.M
	if aBO < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GU = m.G1
	aBP = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[145])))
	aBQ = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[115])))
	aBR = m.Env.PyDict_SetItem(m, g, aBP, aBQ)
	a = m.M
	if aBR < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GV = m.G1
	aBS = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[146])))
	aBT = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[115])))
	aBU = m.Env.PyDict_SetItem(m, g, aBS, aBT)
	a = m.M
	if aBU < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GW = m.G1
	aBV = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[140])))
	aBW = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[115])))
	aBX = m.Env.PyDict_SetItem(m, g, aBV, aBW)
	a = m.M
	if aBX < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GX = m.G1
	aBY = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[141])))
	aBZ = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[115])))
	aB0 = m.Env.PyDict_SetItem(m, g, aBY, aBZ)
	a = m.M
	if aB0 < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GY = m.G1
	aB1 = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[147])))
	aB2 = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[276])))
	aB3 = m.Env.PyDict_SetItem(m, g, aB1, aB2)
	a = m.M
	if aB3 < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	GZ = m.G1
	aB4 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[162])))
	aB5 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[126])))
	aB6 = m.Env.PyDict_SetItem(m, g, aB4, aB5)
	a = m.M
	if aB6 < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	G4 = m.G1
	aB7 = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[277])))
	aB8 = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[278])))
	aB9 = m.Env.PyDict_SetItem(m, g, aB7, aB8)
	a = m.M
	if aB9 < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	G9 = m.G1
	aCa = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[190])))
	aCb = *(*int32)(unsafe.Add(a, uint32(G9)+uint32(_consts[275])))
	aCc = m.Env.PyDict_SetItem(m, g, aCa, aCb)
	a = m.M
	if aCc < 0 {
		aT = T
		aU = g
		aV = an
		goto v
	}
	jX = m.G1
	oH = 0
	aCd = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[25])))
	aCe = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[106])))
	aCf = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[1])))
	aCg = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[283])))
	ad = Fn8280(m, jX+885856, oH, aCd, oH, aCe, aCf, aCg)
	a = m.M
	if ad == oH {
		aT = T
		aU = g
		aV = an
		goto v
	}
	aCh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	oI = 0
	aCi = m.G1
	aCj = *(*int32)(unsafe.Add(a, uint32(aCi)+uint32(_consts[282])))
	Ha = m.Env.PyObject_CallObject(m, aCj, oI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+56)) = Ha
	if Ha != 0 {
		goto kr
	}
	Hb = 0
	T1 = T
	T2 = Hb
	T3 = Hb
	T4 = g
	T5 = ad
	T6 = oI
	T7 = an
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
	aCk = m.G1
	aCl = *(*int32)(unsafe.Add(a, uint32(aCk)+uint32(_consts[100])))
	Hc = Fn8272(m, aCl)
	a = m.M
	if Hc != 0 {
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
	aCm = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCm)+8)) = Hc
	aCn = m.G1
	aCo = *(*int32)(unsafe.Add(a, uint32(aCn)+uint32(_consts[100])))
	Hd = Fn8272(m, aCo)
	a = m.M
	if Hd == 0 {
		aB = 1167
		goto p
	}
	aCp = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCp)+12)) = Hd
	aCq = m.G1
	aCr = *(*int32)(unsafe.Add(a, uint32(aCq)+uint32(_consts[100])))
	He = Fn8272(m, aCr)
	a = m.M
	if He == 0 {
		aB = 1168
		goto p
	}
	aCs = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCs)+16)) = He
	aCt = m.G1
	aCu = *(*int32)(unsafe.Add(a, uint32(aCt)+uint32(_consts[100])))
	Hf = Fn8272(m, aCu)
	a = m.M
	if Hf == 0 {
		aB = 1169
		goto p
	}
	aCv = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCv)+20)) = Hf
	aCw = m.G1
	aCx = *(*int32)(unsafe.Add(a, uint32(aCw)+uint32(_consts[100])))
	Hg = Fn8272(m, aCx)
	a = m.M
	if Hg == 0 {
		aB = 1170
		goto p
	}
	aCy = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCy)+24)) = Hg
	aCz = m.G1
	aCA = *(*int32)(unsafe.Add(a, uint32(aCz)+uint32(_consts[100])))
	Hh = Fn8272(m, aCA)
	a = m.M
	if Hh == 0 {
		aB = 1171
		goto p
	}
	aCB = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCB)+28)) = Hh
	aCC = m.G1
	aCD = *(*int32)(unsafe.Add(a, uint32(aCC)+uint32(_consts[100])))
	Hi = Fn8272(m, aCD)
	a = m.M
	if Hi == 0 {
		aB = 1172
		goto p
	}
	aCE = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCE)+32)) = Hi
	aCF = m.G1
	aCG = *(*int32)(unsafe.Add(a, uint32(aCF)+uint32(_consts[100])))
	Hj = Fn8272(m, aCG)
	a = m.M
	if Hj == 0 {
		aB = 1173
		goto p
	}
	aCH = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCH)+36)) = Hj
	aCI = m.G1
	aCJ = *(*int32)(unsafe.Add(a, uint32(aCI)+uint32(_consts[100])))
	Hk = Fn8272(m, aCJ)
	a = m.M
	if Hk == 0 {
		aB = 1174
		goto p
	}
	aCK = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCK)+40)) = Hk
	aCL = m.G1
	aCM = *(*int32)(unsafe.Add(a, uint32(aCL)+uint32(_consts[100])))
	Hl = Fn8272(m, aCM)
	a = m.M
	if Hl == 0 {
		aB = 1178
		goto p
	}
	aCN = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCN)+44)) = Hl
	aCO = m.G1
	aCP = *(*int32)(unsafe.Add(a, uint32(aCO)+uint32(_consts[100])))
	Hm = Fn8272(m, aCP)
	a = m.M
	if Hm == 0 {
		aB = 1179
		goto p
	}
	aCQ = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCQ)+48)) = Hm
	aCR = m.G1
	aCS = *(*int32)(unsafe.Add(a, uint32(aCR)+uint32(_consts[100])))
	Hn = Fn8272(m, aCS)
	a = m.M
	if Hn == 0 {
		aB = 1180
		goto p
	}
	aCT = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCT)+52)) = Hn
	aCU = m.G1
	aCV = *(*int32)(unsafe.Add(a, uint32(aCU)+uint32(_consts[100])))
	Ho = Fn8272(m, aCV)
	a = m.M
	if Ho == 0 {
		aB = 1181
		goto p
	}
	aCW = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCW)+56)) = Ho
	aCX = m.G1
	aCY = *(*int32)(unsafe.Add(a, uint32(aCX)+uint32(_consts[100])))
	Hp = Fn8272(m, aCY)
	a = m.M
	if Hp == 0 {
		aB = 1182
		goto p
	}
	aCZ = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aCZ)+60)) = Hp
	aC0 = m.G1
	aC1 = *(*int32)(unsafe.Add(a, uint32(aC0)+uint32(_consts[100])))
	Hq = Fn8272(m, aC1)
	a = m.M
	if Hq == 0 {
		aB = 1184
		goto p
	}
	aC2 = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aC2)+64)) = Hq
	aC3 = m.G1
	aC4 = *(*int32)(unsafe.Add(a, uint32(aC3)+uint32(_consts[100])))
	Hr = Fn8272(m, aC4)
	a = m.M
	if Hr == 0 {
		aB = 1185
		goto p
	}
	aC5 = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aC5)+68)) = Hr
	aC6 = m.G1
	aC7 = *(*int32)(unsafe.Add(a, uint32(aC6)+uint32(_consts[100])))
	Hs = Fn8272(m, aC7)
	a = m.M
	if Hs == 0 {
		aB = 1186
		goto p
	}
	aC8 = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aC8)+72)) = Hs
	aC9 = m.G1
	aDa = *(*int32)(unsafe.Add(a, uint32(aC9)+uint32(_consts[100])))
	Ht = Fn8272(m, aDa)
	a = m.M
	if Ht == 0 {
		aB = 1187
		goto p
	}
	aDb = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDb)+76)) = Ht
	aDc = m.G1
	aDd = *(*int32)(unsafe.Add(a, uint32(aDc)+uint32(_consts[100])))
	Hu = Fn8272(m, aDd)
	a = m.M
	if Hu == 0 {
		aB = 1188
		goto p
	}
	aDe = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDe)+80)) = Hu
	aDf = m.G1
	aDg = *(*int32)(unsafe.Add(a, uint32(aDf)+uint32(_consts[100])))
	Hv = Fn8272(m, aDg)
	a = m.M
	if Hv == 0 {
		aB = 1189
		goto p
	}
	aDh = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDh)+84)) = Hv
	aDi = m.G1
	aDj = *(*int32)(unsafe.Add(a, uint32(aDi)+uint32(_consts[100])))
	Hw = Fn8272(m, aDj)
	a = m.M
	if Hw == 0 {
		aB = 1190
		goto p
	}
	aDk = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDk)+88)) = Hw
	aDl = m.G1
	aDm = *(*int32)(unsafe.Add(a, uint32(aDl)+uint32(_consts[100])))
	Hx = Fn8272(m, aDm)
	a = m.M
	if Hx == 0 {
		aB = 1191
		goto p
	}
	aDn = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDn)+92)) = Hx
	aDo = m.G1
	aDp = *(*int32)(unsafe.Add(a, uint32(aDo)+uint32(_consts[100])))
	Hy = Fn8272(m, aDp)
	a = m.M
	if Hy == 0 {
		aB = 1192
		goto p
	}
	aDq = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDq)+96)) = Hy
	aDr = m.G1
	aDs = *(*int32)(unsafe.Add(a, uint32(aDr)+uint32(_consts[100])))
	Hz = Fn8272(m, aDs)
	a = m.M
	if Hz == 0 {
		aB = 1193
		goto p
	}
	aDt = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDt)+100)) = Hz
	aDu = m.G1
	aDv = *(*int32)(unsafe.Add(a, uint32(aDu)+uint32(_consts[100])))
	HA = Fn8272(m, aDv)
	a = m.M
	if HA == 0 {
		aB = 1194
		goto p
	}
	aDw = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDw)+104)) = HA
	aDx = m.G1
	aDy = *(*int32)(unsafe.Add(a, uint32(aDx)+uint32(_consts[100])))
	HB = Fn8272(m, aDy)
	a = m.M
	if HB == 0 {
		aB = 1195
		goto p
	}
	aDz = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDz)+108)) = HB
	aDA = m.G1
	aDB = *(*int32)(unsafe.Add(a, uint32(aDA)+uint32(_consts[100])))
	HC = Fn8272(m, aDB)
	a = m.M
	if HC == 0 {
		aB = 1196
		goto p
	}
	aDC = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDC)+112)) = HC
	aDD = m.G1
	aDE = *(*int32)(unsafe.Add(a, uint32(aDD)+uint32(_consts[100])))
	HD = Fn8272(m, aDE)
	a = m.M
	if HD == 0 {
		aB = 1197
		goto p
	}
	aDF = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDF)+116)) = HD
	aDG = m.G1
	aDH = *(*int32)(unsafe.Add(a, uint32(aDG)+uint32(_consts[100])))
	HE = Fn8272(m, aDH)
	a = m.M
	if HE == 0 {
		aB = 1198
		goto p
	}
	aDI = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDI)+120)) = HE
	aDJ = m.G1
	aDK = *(*int32)(unsafe.Add(a, uint32(aDJ)+uint32(_consts[100])))
	HF = Fn8272(m, aDK)
	a = m.M
	if HF == 0 {
		aB = 1199
		goto p
	}
	aDL = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDL)+124)) = HF
	aDM = m.G1
	aDN = *(*int32)(unsafe.Add(a, uint32(aDM)+uint32(_consts[100])))
	HG = Fn8272(m, aDN)
	a = m.M
	if HG == 0 {
		aB = 1200
		goto p
	}
	aDO = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDO)+128)) = HG
	aDP = m.G1
	aDQ = *(*int32)(unsafe.Add(a, uint32(aDP)+uint32(_consts[100])))
	HH = Fn8272(m, aDQ)
	a = m.M
	if HH == 0 {
		aB = 1201
		goto p
	}
	aDR = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDR)+132)) = HH
	aDS = m.G1
	aDT = *(*int32)(unsafe.Add(a, uint32(aDS)+uint32(_consts[100])))
	HI = Fn8272(m, aDT)
	a = m.M
	if HI == 0 {
		aB = 1202
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = g
	aDU = *(*int32)(unsafe.Add(a, uint32(ad)+56))
	*(*int32)(unsafe.Add(a, uint32(aDU)+136)) = HI
	aDV = m.G2
	*(*int32)(unsafe.Add(a, uint32(ad)+72)) = aDV + 4451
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
	HJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = HJ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	hw = Fn8283(m, T, b+52, -2147483647, HJ)
	a = m.M
	HK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < HK {
		goto eZ
	}
	HL = HK + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = HL
	if HL != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
eZ:
	HM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < HM {
		goto e0
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = HN
	if HN != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
e0:
	if hw == 0 {
		goto eY
	}
	HO = 0
	HP = m.G1
	aDW = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[1])))
	aDX = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[25])))
	aDY = m.Env.PyDict_SetItem(m, aDW, aDX, hw)
	a = m.M
	if !(HO <= aDY) {
		di = hw
		dj = 1162
		dk = HO
		goto P
	}
	HQ = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < HQ {
		goto e1
	}
	HR = HQ + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = HR
	if HR != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
e1:
	aDZ = m.G1
	aD0 = *(*int32)(unsafe.Add(a, uint32(aDZ)+uint32(_consts[39])))
	ea = Fn8272(m, aD0)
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
	HS = m.G1
	aD1 = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[110])))
	aD2 = *(*int32)(unsafe.Add(a, uint32(HS)+uint32(_consts[284])))
	aD3 = m.Env.PyDict_SetItem(m, aa, aD1, aD2)
	a = m.M
	if aD3 < 0 {
		goto h
	}
	HT = m.G1
	aD4 = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[112])))
	aD5 = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[113])))
	aD6 = m.Env.PyDict_SetItem(m, aa, aD4, aD5)
	a = m.M
	if aD6 < 0 {
		goto h
	}
	HU = m.G1
	aD7 = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[114])))
	aD8 = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[115])))
	aD9 = m.Env.PyDict_SetItem(m, aa, aD7, aD8)
	a = m.M
	if aD9 < 0 {
		goto h
	}
	HV = m.G1
	aEa = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[116])))
	aEb = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[117])))
	aEc = m.Env.PyDict_SetItem(m, aa, aEa, aEb)
	a = m.M
	if aEc < 0 {
		goto h
	}
	HW = m.G1
	aEd = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[118])))
	aEe = *(*int32)(unsafe.Add(a, uint32(HW)+uint32(_consts[113])))
	aEf = m.Env.PyDict_SetItem(m, aa, aEd, aEe)
	a = m.M
	if aEf < 0 {
		goto h
	}
	HX = m.G1
	aEg = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[119])))
	aEh = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[113])))
	aEi = m.Env.PyDict_SetItem(m, aa, aEg, aEh)
	a = m.M
	if aEi < 0 {
		goto h
	}
	HY = m.G1
	aEj = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[120])))
	aEk = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[121])))
	aEl = m.Env.PyDict_SetItem(m, aa, aEj, aEk)
	a = m.M
	if aEl < 0 {
		goto h
	}
	HZ = m.G1
	aEm = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[122])))
	aEn = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[113])))
	aEo = m.Env.PyDict_SetItem(m, aa, aEm, aEn)
	a = m.M
	if aEo < 0 {
		goto h
	}
	H0 = m.G1
	aEp = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[123])))
	aEq = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[124])))
	aEr = m.Env.PyDict_SetItem(m, aa, aEp, aEq)
	a = m.M
	if aEr < 0 {
		goto h
	}
	H1 = m.G1
	aEs = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[125])))
	aEt = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[126])))
	aEu = m.Env.PyDict_SetItem(m, aa, aEs, aEt)
	a = m.M
	if aEu < 0 {
		goto h
	}
	H2 = m.G1
	aEv = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[127])))
	aEw = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[128])))
	aEx = m.Env.PyDict_SetItem(m, aa, aEv, aEw)
	a = m.M
	if aEx < 0 {
		goto h
	}
	H3 = m.G1
	aEy = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[149])))
	aEz = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[150])))
	aEA = m.Env.PyDict_SetItem(m, aa, aEy, aEz)
	a = m.M
	if aEA < 0 {
		goto h
	}
	H4 = m.G1
	aEB = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[52])))
	aEC = *(*int32)(unsafe.Add(a, uint32(H4)+uint32(_consts[151])))
	aED = m.Env.PyDict_SetItem(m, aa, aEB, aEC)
	a = m.M
	if aED < 0 {
		goto h
	}
	H5 = m.G1
	aEE = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[152])))
	aEF = *(*int32)(unsafe.Add(a, uint32(H5)+uint32(_consts[153])))
	aEG = m.Env.PyDict_SetItem(m, aa, aEE, aEF)
	a = m.M
	if aEG < 0 {
		goto h
	}
	H6 = m.G1
	aEH = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[154])))
	aEI = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[126])))
	aEJ = m.Env.PyDict_SetItem(m, aa, aEH, aEI)
	a = m.M
	if aEJ < 0 {
		goto h
	}
	H7 = m.G1
	aEK = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[155])))
	aEL = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[239])))
	aEM = m.Env.PyDict_SetItem(m, aa, aEK, aEL)
	a = m.M
	if aEM < 0 {
		goto h
	}
	H8 = m.G1
	aEN = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[156])))
	aEO = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[157])))
	aEP = m.Env.PyDict_SetItem(m, aa, aEN, aEO)
	a = m.M
	if aEP < 0 {
		goto h
	}
	H9 = m.G1
	aEQ = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[158])))
	aER = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[126])))
	aES = m.Env.PyDict_SetItem(m, aa, aEQ, aER)
	a = m.M
	if aES < 0 {
		goto h
	}
	Ia = m.G1
	aET = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[159])))
	aEU = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[126])))
	aEV = m.Env.PyDict_SetItem(m, aa, aET, aEU)
	a = m.M
	if aEV < 0 {
		goto h
	}
	Ib = m.G1
	aEW = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[160])))
	aEX = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[126])))
	aEY = m.Env.PyDict_SetItem(m, aa, aEW, aEX)
	a = m.M
	if aEY < 0 {
		goto h
	}
	Ic = m.G1
	aEZ = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[142])))
	aE0 = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[143])))
	aE1 = m.Env.PyDict_SetItem(m, aa, aEZ, aE0)
	a = m.M
	if aE1 < 0 {
		goto h
	}
	Id = m.G1
	aE2 = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[139])))
	aE3 = *(*int32)(unsafe.Add(a, uint32(Id)+uint32(_consts[126])))
	aE4 = m.Env.PyDict_SetItem(m, aa, aE2, aE3)
	a = m.M
	if aE4 < 0 {
		goto h
	}
	Ie = m.G1
	aE5 = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[161])))
	aE6 = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[126])))
	aE7 = m.Env.PyDict_SetItem(m, aa, aE5, aE6)
	a = m.M
	if aE7 < 0 {
		goto h
	}
	If = m.G1
	aE8 = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[129])))
	aE9 = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[130])))
	aFa = m.Env.PyDict_SetItem(m, aa, aE8, aE9)
	a = m.M
	if aFa < 0 {
		goto h
	}
	Ig = m.G1
	aFb = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[131])))
	aFc = *(*int32)(unsafe.Add(a, uint32(Ig)+uint32(_consts[132])))
	aFd = m.Env.PyDict_SetItem(m, aa, aFb, aFc)
	a = m.M
	if aFd < 0 {
		goto h
	}
	Ih = m.G1
	aFe = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[133])))
	aFf = *(*int32)(unsafe.Add(a, uint32(Ih)+uint32(_consts[134])))
	aFg = m.Env.PyDict_SetItem(m, aa, aFe, aFf)
	a = m.M
	if aFg < 0 {
		goto h
	}
	Ii = m.G1
	aFh = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[135])))
	aFi = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[136])))
	aFj = m.Env.PyDict_SetItem(m, aa, aFh, aFi)
	a = m.M
	if aFj < 0 {
		goto h
	}
	Ij = m.G1
	aFk = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[137])))
	aFl = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[138])))
	aFm = m.Env.PyDict_SetItem(m, aa, aFk, aFl)
	a = m.M
	if aFm < 0 {
		goto h
	}
	Ik = m.G1
	aFn = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[144])))
	aFo = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[126])))
	aFp = m.Env.PyDict_SetItem(m, aa, aFn, aFo)
	a = m.M
	if aFp < 0 {
		goto h
	}
	Il = m.G1
	aFq = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[145])))
	aFr = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[115])))
	aFs = m.Env.PyDict_SetItem(m, aa, aFq, aFr)
	a = m.M
	if aFs < 0 {
		goto h
	}
	Im = m.G1
	aFt = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[146])))
	aFu = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[115])))
	aFv = m.Env.PyDict_SetItem(m, aa, aFt, aFu)
	a = m.M
	if aFv < 0 {
		goto h
	}
	In = m.G1
	aFw = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[140])))
	aFx = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[115])))
	aFy = m.Env.PyDict_SetItem(m, aa, aFw, aFx)
	a = m.M
	if aFy < 0 {
		goto h
	}
	Io = m.G1
	aFz = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[141])))
	aFA = *(*int32)(unsafe.Add(a, uint32(Io)+uint32(_consts[115])))
	aFB = m.Env.PyDict_SetItem(m, aa, aFz, aFA)
	a = m.M
	if aFB < 0 {
		goto h
	}
	Ip = m.G1
	aFC = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[147])))
	aFD = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[276])))
	aFE = m.Env.PyDict_SetItem(m, aa, aFC, aFD)
	a = m.M
	if aFE < 0 {
		goto h
	}
	Iq = m.G1
	aFF = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[162])))
	aFG = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[126])))
	aFH = m.Env.PyDict_SetItem(m, aa, aFF, aFG)
	a = m.M
	if aFH < 0 {
		goto h
	}
	Ir = m.G1
	aFI = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[277])))
	aFJ = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[278])))
	aFK = m.Env.PyDict_SetItem(m, aa, aFI, aFJ)
	a = m.M
	if aFK < 0 {
		goto h
	}
	Is = m.G1
	aFL = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[190])))
	aFM = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[33])))
	aFN = m.Env.PyDict_SetItem(m, aa, aFL, aFM)
	a = m.M
	if aFN < 0 {
		goto h
	}
	jZ = m.G1
	oJ = 0
	aFO = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[25])))
	aFP = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[106])))
	aFQ = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[1])))
	aFR = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[285])))
	aj = Fn8280(m, jZ+885872, oJ, aFO, oJ, aFP, aFQ, aFR)
	a = m.M
	if aj == oJ {
		goto h
	}
	aFS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	aFT = m.G1
	aFU = *(*int32)(unsafe.Add(a, uint32(aFT)+uint32(_consts[282])))
	It = m.Env.PyObject_CallObject(m, aFU, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+56)) = It
	if It != 0 {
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
	aFV = m.G1
	aFW = *(*int32)(unsafe.Add(a, uint32(aFV)+uint32(_consts[100])))
	Iu = Fn8272(m, aFW)
	a = m.M
	if Iu == 0 {
		az = 1209
		goto o
	}
	aFX = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aFX)+8)) = Iu
	aFY = m.G1
	aFZ = *(*int32)(unsafe.Add(a, uint32(aFY)+uint32(_consts[100])))
	Iv = Fn8272(m, aFZ)
	a = m.M
	if Iv == 0 {
		az = 1210
		goto o
	}
	aF0 = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aF0)+12)) = Iv
	aF1 = m.G1
	aF2 = *(*int32)(unsafe.Add(a, uint32(aF1)+uint32(_consts[100])))
	Iw = Fn8272(m, aF2)
	a = m.M
	if Iw == 0 {
		az = 1211
		goto o
	}
	aF3 = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aF3)+16)) = Iw
	aF4 = m.G1
	aF5 = *(*int32)(unsafe.Add(a, uint32(aF4)+uint32(_consts[100])))
	Ix = Fn8272(m, aF5)
	a = m.M
	if Ix == 0 {
		az = 1212
		goto o
	}
	aF6 = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aF6)+20)) = Ix
	aF7 = m.G1
	aF8 = *(*int32)(unsafe.Add(a, uint32(aF7)+uint32(_consts[100])))
	Iy = Fn8272(m, aF8)
	a = m.M
	if Iy == 0 {
		az = 1213
		goto o
	}
	aF9 = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aF9)+24)) = Iy
	aGa = m.G1
	aGb = *(*int32)(unsafe.Add(a, uint32(aGa)+uint32(_consts[100])))
	Iz = Fn8272(m, aGb)
	a = m.M
	if Iz == 0 {
		az = 1214
		goto o
	}
	aGc = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGc)+28)) = Iz
	aGd = m.G1
	aGe = *(*int32)(unsafe.Add(a, uint32(aGd)+uint32(_consts[100])))
	IA = Fn8272(m, aGe)
	a = m.M
	if IA == 0 {
		az = 1215
		goto o
	}
	aGf = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGf)+32)) = IA
	aGg = m.G1
	aGh = *(*int32)(unsafe.Add(a, uint32(aGg)+uint32(_consts[100])))
	IB = Fn8272(m, aGh)
	a = m.M
	if IB == 0 {
		az = 1216
		goto o
	}
	aGi = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGi)+36)) = IB
	aGj = m.G1
	aGk = *(*int32)(unsafe.Add(a, uint32(aGj)+uint32(_consts[100])))
	IC = Fn8272(m, aGk)
	a = m.M
	if IC == 0 {
		az = 1217
		goto o
	}
	aGl = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGl)+40)) = IC
	aGm = m.G1
	aGn = *(*int32)(unsafe.Add(a, uint32(aGm)+uint32(_consts[100])))
	ID = Fn8272(m, aGn)
	a = m.M
	if ID == 0 {
		az = 1218
		goto o
	}
	aGo = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGo)+44)) = ID
	aGp = m.G1
	aGq = *(*int32)(unsafe.Add(a, uint32(aGp)+uint32(_consts[100])))
	IE = Fn8272(m, aGq)
	a = m.M
	if IE == 0 {
		az = 1219
		goto o
	}
	aGr = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGr)+48)) = IE
	aGs = m.G1
	aGt = *(*int32)(unsafe.Add(a, uint32(aGs)+uint32(_consts[100])))
	IF = Fn8272(m, aGt)
	a = m.M
	if IF == 0 {
		az = 1220
		goto o
	}
	aGu = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGu)+52)) = IF
	aGv = m.G1
	aGw = *(*int32)(unsafe.Add(a, uint32(aGv)+uint32(_consts[100])))
	IG = Fn8272(m, aGw)
	a = m.M
	if IG == 0 {
		az = 1221
		goto o
	}
	aGx = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGx)+56)) = IG
	aGy = m.G1
	aGz = *(*int32)(unsafe.Add(a, uint32(aGy)+uint32(_consts[100])))
	IH = Fn8272(m, aGz)
	a = m.M
	if IH == 0 {
		az = 1222
		goto o
	}
	aGA = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGA)+60)) = IH
	aGB = m.G1
	aGC = *(*int32)(unsafe.Add(a, uint32(aGB)+uint32(_consts[100])))
	II = Fn8272(m, aGC)
	a = m.M
	if II == 0 {
		az = 1224
		goto o
	}
	aGD = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGD)+64)) = II
	aGE = m.G1
	aGF = *(*int32)(unsafe.Add(a, uint32(aGE)+uint32(_consts[100])))
	IJ = Fn8272(m, aGF)
	a = m.M
	if IJ == 0 {
		az = 1225
		goto o
	}
	aGG = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGG)+68)) = IJ
	aGH = m.G1
	aGI = *(*int32)(unsafe.Add(a, uint32(aGH)+uint32(_consts[100])))
	IK = Fn8272(m, aGI)
	a = m.M
	if IK == 0 {
		az = 1226
		goto o
	}
	aGJ = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGJ)+72)) = IK
	aGK = m.G1
	aGL = *(*int32)(unsafe.Add(a, uint32(aGK)+uint32(_consts[100])))
	IL = Fn8272(m, aGL)
	a = m.M
	if IL == 0 {
		az = 1227
		goto o
	}
	aGM = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGM)+76)) = IL
	aGN = m.G1
	aGO = *(*int32)(unsafe.Add(a, uint32(aGN)+uint32(_consts[100])))
	IM = Fn8272(m, aGO)
	a = m.M
	if IM == 0 {
		az = 1228
		goto o
	}
	aGP = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGP)+80)) = IM
	aGQ = m.G1
	aGR = *(*int32)(unsafe.Add(a, uint32(aGQ)+uint32(_consts[100])))
	IN = Fn8272(m, aGR)
	a = m.M
	if IN == 0 {
		az = 1229
		goto o
	}
	aGS = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGS)+84)) = IN
	aGT = m.G1
	aGU = *(*int32)(unsafe.Add(a, uint32(aGT)+uint32(_consts[100])))
	IO = Fn8272(m, aGU)
	a = m.M
	if IO == 0 {
		az = 1230
		goto o
	}
	aGV = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGV)+88)) = IO
	aGW = m.G1
	aGX = *(*int32)(unsafe.Add(a, uint32(aGW)+uint32(_consts[100])))
	IP = Fn8272(m, aGX)
	a = m.M
	if IP == 0 {
		az = 1231
		goto o
	}
	aGY = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aGY)+92)) = IP
	aGZ = m.G1
	aG0 = *(*int32)(unsafe.Add(a, uint32(aGZ)+uint32(_consts[100])))
	IQ = Fn8272(m, aG0)
	a = m.M
	if IQ == 0 {
		az = 1232
		goto o
	}
	aG1 = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aG1)+96)) = IQ
	aG2 = m.G1
	aG3 = *(*int32)(unsafe.Add(a, uint32(aG2)+uint32(_consts[100])))
	IR = Fn8272(m, aG3)
	a = m.M
	if IR == 0 {
		az = 1233
		goto o
	}
	aG4 = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aG4)+100)) = IR
	aG5 = m.G1
	aG6 = *(*int32)(unsafe.Add(a, uint32(aG5)+uint32(_consts[100])))
	IS = Fn8272(m, aG6)
	a = m.M
	if IS == 0 {
		az = 1234
		goto o
	}
	aG7 = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aG7)+104)) = IS
	aG8 = m.G1
	aG9 = *(*int32)(unsafe.Add(a, uint32(aG8)+uint32(_consts[100])))
	IT = Fn8272(m, aG9)
	a = m.M
	if IT == 0 {
		az = 1235
		goto o
	}
	aHa = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aHa)+108)) = IT
	aHb = m.G1
	aHc = *(*int32)(unsafe.Add(a, uint32(aHb)+uint32(_consts[100])))
	IU = Fn8272(m, aHc)
	a = m.M
	if IU == 0 {
		az = 1236
		goto o
	}
	aHd = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aHd)+112)) = IU
	aHe = m.G1
	aHf = *(*int32)(unsafe.Add(a, uint32(aHe)+uint32(_consts[100])))
	IV = Fn8272(m, aHf)
	a = m.M
	if IV == 0 {
		az = 1237
		goto o
	}
	aHg = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aHg)+116)) = IV
	aHh = m.G1
	aHi = *(*int32)(unsafe.Add(a, uint32(aHh)+uint32(_consts[100])))
	IW = Fn8272(m, aHi)
	a = m.M
	if IW == 0 {
		az = 1238
		goto o
	}
	aHj = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aHj)+120)) = IW
	aHk = m.G1
	aHl = *(*int32)(unsafe.Add(a, uint32(aHk)+uint32(_consts[100])))
	IX = Fn8272(m, aHl)
	a = m.M
	if IX == 0 {
		az = 1239
		goto o
	}
	aHm = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aHm)+124)) = IX
	aHn = m.G1
	aHo = *(*int32)(unsafe.Add(a, uint32(aHn)+uint32(_consts[100])))
	IY = Fn8272(m, aHo)
	a = m.M
	if IY == 0 {
		az = 1240
		goto o
	}
	aHp = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aHp)+128)) = IY
	aHq = m.G1
	aHr = *(*int32)(unsafe.Add(a, uint32(aHq)+uint32(_consts[100])))
	IZ = Fn8272(m, aHr)
	a = m.M
	if IZ == 0 {
		az = 1241
		goto o
	}
	aHs = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aHs)+132)) = IZ
	aHt = m.G1
	aHu = *(*int32)(unsafe.Add(a, uint32(aHt)+uint32(_consts[100])))
	I0 = Fn8272(m, aHu)
	a = m.M
	if I0 == 0 {
		az = 1242
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = aa
	aHv = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aHv)+136)) = I0
	aHw = m.G2
	*(*int32)(unsafe.Add(a, uint32(aj)+72)) = aHw + 4452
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
	I1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	hx = Fn8283(m, ea, b+52, -2147483647, I1)
	a = m.M
	I2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < I2 {
		goto e3
	}
	I3 = I2 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = I3
	if I3 != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
e3:
	I4 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < I4 {
		goto e4
	}
	I5 = I4 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = I5
	if I5 != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
e4:
	if hx == 0 {
		goto e2
	}
	I6 = 0
	I7 = m.G1
	aHx = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[1])))
	aHy = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[25])))
	aHz = m.Env.PyDict_SetItem(m, aHx, aHy, hx)
	a = m.M
	if !(I6 <= aHz) {
		di = hx
		dj = 1205
		dk = I6
		goto P
	}
	I8 = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < I8 {
		goto e5
	}
	I9 = I8 + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = I9
	if I9 != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
e5:
	aHA = m.G1
	aHB = *(*int32)(unsafe.Add(a, uint32(aHA)+uint32(_consts[39])))
	eb = Fn8272(m, aHB)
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
	Ja = m.G1
	aHC = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[110])))
	aHD = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[286])))
	aHE = m.Env.PyDict_SetItem(m, ab, aHC, aHD)
	a = m.M
	if aHE < 0 {
		goto i
	}
	Jb = m.G1
	aHF = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[112])))
	aHG = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[113])))
	aHH = m.Env.PyDict_SetItem(m, ab, aHF, aHG)
	a = m.M
	if aHH < 0 {
		goto i
	}
	Jc = m.G1
	aHI = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[114])))
	aHJ = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[115])))
	aHK = m.Env.PyDict_SetItem(m, ab, aHI, aHJ)
	a = m.M
	if aHK < 0 {
		goto i
	}
	Jd = m.G1
	aHL = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[116])))
	aHM = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[117])))
	aHN = m.Env.PyDict_SetItem(m, ab, aHL, aHM)
	a = m.M
	if aHN < 0 {
		goto i
	}
	Je = m.G1
	aHO = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[118])))
	aHP = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[113])))
	aHQ = m.Env.PyDict_SetItem(m, ab, aHO, aHP)
	a = m.M
	if aHQ < 0 {
		goto i
	}
	Jf = m.G1
	aHR = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[119])))
	aHS = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[113])))
	aHT = m.Env.PyDict_SetItem(m, ab, aHR, aHS)
	a = m.M
	if aHT < 0 {
		goto i
	}
	Jg = m.G1
	aHU = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[120])))
	aHV = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[121])))
	aHW = m.Env.PyDict_SetItem(m, ab, aHU, aHV)
	a = m.M
	if aHW < 0 {
		goto i
	}
	Jh = m.G1
	aHX = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[122])))
	aHY = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[113])))
	aHZ = m.Env.PyDict_SetItem(m, ab, aHX, aHY)
	a = m.M
	if aHZ < 0 {
		goto i
	}
	Ji = m.G1
	aH0 = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[123])))
	aH1 = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[124])))
	aH2 = m.Env.PyDict_SetItem(m, ab, aH0, aH1)
	a = m.M
	if aH2 < 0 {
		goto i
	}
	Jj = m.G1
	aH3 = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[125])))
	aH4 = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[126])))
	aH5 = m.Env.PyDict_SetItem(m, ab, aH3, aH4)
	a = m.M
	if aH5 < 0 {
		goto i
	}
	Jk = m.G1
	aH6 = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[127])))
	aH7 = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[128])))
	aH8 = m.Env.PyDict_SetItem(m, ab, aH6, aH7)
	a = m.M
	if aH8 < 0 {
		goto i
	}
	Jl = m.G1
	aH9 = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[149])))
	aIa = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[150])))
	aIb = m.Env.PyDict_SetItem(m, ab, aH9, aIa)
	a = m.M
	if aIb < 0 {
		goto i
	}
	Jm = m.G1
	aIc = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[52])))
	aId = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[151])))
	aIe = m.Env.PyDict_SetItem(m, ab, aIc, aId)
	a = m.M
	if aIe < 0 {
		goto i
	}
	Jn = m.G1
	aIf = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[152])))
	aIg = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[153])))
	aIh = m.Env.PyDict_SetItem(m, ab, aIf, aIg)
	a = m.M
	if aIh < 0 {
		goto i
	}
	Jo = m.G1
	aIi = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[154])))
	aIj = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[126])))
	aIk = m.Env.PyDict_SetItem(m, ab, aIi, aIj)
	a = m.M
	if aIk < 0 {
		goto i
	}
	Jp = m.G1
	aIl = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[155])))
	aIm = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[287])))
	aIn = m.Env.PyDict_SetItem(m, ab, aIl, aIm)
	a = m.M
	if aIn < 0 {
		goto i
	}
	Jq = m.G1
	aIo = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[156])))
	aIp = *(*int32)(unsafe.Add(a, uint32(Jq)+uint32(_consts[157])))
	aIq = m.Env.PyDict_SetItem(m, ab, aIo, aIp)
	a = m.M
	if aIq < 0 {
		goto i
	}
	Jr = m.G1
	aIr = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[158])))
	aIs = *(*int32)(unsafe.Add(a, uint32(Jr)+uint32(_consts[126])))
	aIt = m.Env.PyDict_SetItem(m, ab, aIr, aIs)
	a = m.M
	if aIt < 0 {
		goto i
	}
	Js = m.G1
	aIu = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[159])))
	aIv = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[126])))
	aIw = m.Env.PyDict_SetItem(m, ab, aIu, aIv)
	a = m.M
	if aIw < 0 {
		goto i
	}
	Jt = m.G1
	aIx = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[160])))
	aIy = *(*int32)(unsafe.Add(a, uint32(Jt)+uint32(_consts[126])))
	aIz = m.Env.PyDict_SetItem(m, ab, aIx, aIy)
	a = m.M
	if aIz < 0 {
		goto i
	}
	Ju = m.G1
	aIA = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[142])))
	aIB = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[143])))
	aIC = m.Env.PyDict_SetItem(m, ab, aIA, aIB)
	a = m.M
	if aIC < 0 {
		goto i
	}
	Jv = m.G1
	aID = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[139])))
	aIE = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[126])))
	aIF = m.Env.PyDict_SetItem(m, ab, aID, aIE)
	a = m.M
	if aIF < 0 {
		goto i
	}
	Jw = m.G1
	aIG = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[161])))
	aIH = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[126])))
	aII = m.Env.PyDict_SetItem(m, ab, aIG, aIH)
	a = m.M
	if aII < 0 {
		goto i
	}
	Jx = m.G1
	aIJ = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[129])))
	aIK = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[130])))
	aIL = m.Env.PyDict_SetItem(m, ab, aIJ, aIK)
	a = m.M
	if aIL < 0 {
		goto i
	}
	Jy = m.G1
	aIM = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[131])))
	aIN = *(*int32)(unsafe.Add(a, uint32(Jy)+uint32(_consts[132])))
	aIO = m.Env.PyDict_SetItem(m, ab, aIM, aIN)
	a = m.M
	if aIO < 0 {
		goto i
	}
	Jz = m.G1
	aIP = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[133])))
	aIQ = *(*int32)(unsafe.Add(a, uint32(Jz)+uint32(_consts[134])))
	aIR = m.Env.PyDict_SetItem(m, ab, aIP, aIQ)
	a = m.M
	if aIR < 0 {
		goto i
	}
	JA = m.G1
	aIS = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[135])))
	aIT = *(*int32)(unsafe.Add(a, uint32(JA)+uint32(_consts[136])))
	aIU = m.Env.PyDict_SetItem(m, ab, aIS, aIT)
	a = m.M
	if aIU < 0 {
		goto i
	}
	JB = m.G1
	aIV = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[137])))
	aIW = *(*int32)(unsafe.Add(a, uint32(JB)+uint32(_consts[138])))
	aIX = m.Env.PyDict_SetItem(m, ab, aIV, aIW)
	a = m.M
	if aIX < 0 {
		goto i
	}
	JC = m.G1
	aIY = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[144])))
	aIZ = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[126])))
	aI0 = m.Env.PyDict_SetItem(m, ab, aIY, aIZ)
	a = m.M
	if aI0 < 0 {
		goto i
	}
	JD = m.G1
	aI1 = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[145])))
	aI2 = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[115])))
	aI3 = m.Env.PyDict_SetItem(m, ab, aI1, aI2)
	a = m.M
	if aI3 < 0 {
		goto i
	}
	JE = m.G1
	aI4 = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[146])))
	aI5 = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[115])))
	aI6 = m.Env.PyDict_SetItem(m, ab, aI4, aI5)
	a = m.M
	if aI6 < 0 {
		goto i
	}
	JF = m.G1
	aI7 = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[140])))
	aI8 = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[115])))
	aI9 = m.Env.PyDict_SetItem(m, ab, aI7, aI8)
	a = m.M
	if aI9 < 0 {
		goto i
	}
	JG = m.G1
	aJa = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[141])))
	aJb = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[115])))
	aJc = m.Env.PyDict_SetItem(m, ab, aJa, aJb)
	a = m.M
	if aJc < 0 {
		goto i
	}
	JH = m.G1
	aJd = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[147])))
	aJe = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[276])))
	aJf = m.Env.PyDict_SetItem(m, ab, aJd, aJe)
	a = m.M
	if aJf < 0 {
		goto i
	}
	JI = m.G1
	aJg = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[162])))
	aJh = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[126])))
	aJi = m.Env.PyDict_SetItem(m, ab, aJg, aJh)
	a = m.M
	if aJi < 0 {
		goto i
	}
	JJ = m.G1
	aJj = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[277])))
	aJk = *(*int32)(unsafe.Add(a, uint32(JJ)+uint32(_consts[278])))
	aJl = m.Env.PyDict_SetItem(m, ab, aJj, aJk)
	a = m.M
	if aJl < 0 {
		goto i
	}
	JK = m.G1
	aJm = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[190])))
	aJn = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[275])))
	aJo = m.Env.PyDict_SetItem(m, ab, aJm, aJn)
	a = m.M
	if aJo < 0 {
		goto i
	}
	j1 = m.G1
	oK = 0
	aJp = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[25])))
	aJq = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[106])))
	aJr = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[1])))
	aJs = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[288])))
	ae = Fn8280(m, j1+885888, oK, aJp, oK, aJq, aJr, aJs)
	a = m.M
	if ae == oK {
		goto i
	}
	aJt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	JL = 0
	aJu = m.G1
	aJv = *(*int32)(unsafe.Add(a, uint32(aJu)+uint32(_consts[280])))
	JM = m.Env.PyObject_CallObject(m, aJv, JL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+56)) = JM
	if JM != 0 {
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
	bt = JL
	goto C
i:
	aT = ab
	aU = eb
	aV = 1245
	goto v
kw:
	aJw = m.G1
	aJx = *(*int32)(unsafe.Add(a, uint32(aJw)+uint32(_consts[100])))
	JN = Fn8272(m, aJx)
	a = m.M
	if JN == 0 {
		ay = 1249
		goto l
	}
	aJy = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJy)+8)) = JN
	aJz = m.G1
	aJA = *(*int32)(unsafe.Add(a, uint32(aJz)+uint32(_consts[100])))
	JO = Fn8272(m, aJA)
	a = m.M
	if JO == 0 {
		ay = 1250
		goto l
	}
	aJB = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJB)+12)) = JO
	aJC = m.G1
	aJD = *(*int32)(unsafe.Add(a, uint32(aJC)+uint32(_consts[100])))
	JP = Fn8272(m, aJD)
	a = m.M
	if JP == 0 {
		ay = 1251
		goto l
	}
	aJE = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJE)+16)) = JP
	aJF = m.G1
	aJG = *(*int32)(unsafe.Add(a, uint32(aJF)+uint32(_consts[100])))
	JQ = Fn8272(m, aJG)
	a = m.M
	if JQ == 0 {
		ay = 1252
		goto l
	}
	aJH = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJH)+20)) = JQ
	aJI = m.G1
	aJJ = *(*int32)(unsafe.Add(a, uint32(aJI)+uint32(_consts[100])))
	JR = Fn8272(m, aJJ)
	a = m.M
	if JR == 0 {
		ay = 1253
		goto l
	}
	aJK = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJK)+24)) = JR
	aJL = m.G1
	aJM = *(*int32)(unsafe.Add(a, uint32(aJL)+uint32(_consts[100])))
	JS = Fn8272(m, aJM)
	a = m.M
	if JS == 0 {
		ay = 1254
		goto l
	}
	aJN = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJN)+28)) = JS
	aJO = m.G1
	aJP = *(*int32)(unsafe.Add(a, uint32(aJO)+uint32(_consts[100])))
	JT = Fn8272(m, aJP)
	a = m.M
	if JT == 0 {
		ay = 1255
		goto l
	}
	aJQ = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJQ)+32)) = JT
	aJR = m.G1
	aJS = *(*int32)(unsafe.Add(a, uint32(aJR)+uint32(_consts[100])))
	JU = Fn8272(m, aJS)
	a = m.M
	if JU == 0 {
		ay = 1256
		goto l
	}
	aJT = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJT)+36)) = JU
	aJU = m.G1
	aJV = *(*int32)(unsafe.Add(a, uint32(aJU)+uint32(_consts[100])))
	JV = Fn8272(m, aJV)
	a = m.M
	if JV == 0 {
		ay = 1257
		goto l
	}
	aJW = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJW)+40)) = JV
	aJX = m.G1
	aJY = *(*int32)(unsafe.Add(a, uint32(aJX)+uint32(_consts[100])))
	JW = Fn8272(m, aJY)
	a = m.M
	if JW == 0 {
		ay = 1261
		goto l
	}
	aJZ = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJZ)+44)) = JW
	aJ0 = m.G1
	aJ1 = *(*int32)(unsafe.Add(a, uint32(aJ0)+uint32(_consts[100])))
	JX = Fn8272(m, aJ1)
	a = m.M
	if JX == 0 {
		ay = 1262
		goto l
	}
	aJ2 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJ2)+48)) = JX
	aJ3 = m.G1
	aJ4 = *(*int32)(unsafe.Add(a, uint32(aJ3)+uint32(_consts[100])))
	JY = Fn8272(m, aJ4)
	a = m.M
	if JY == 0 {
		ay = 1263
		goto l
	}
	aJ5 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJ5)+52)) = JY
	aJ6 = m.G1
	aJ7 = *(*int32)(unsafe.Add(a, uint32(aJ6)+uint32(_consts[100])))
	JZ = Fn8272(m, aJ7)
	a = m.M
	if JZ == 0 {
		ay = 1264
		goto l
	}
	aJ8 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aJ8)+56)) = JZ
	aJ9 = m.G1
	aKa = *(*int32)(unsafe.Add(a, uint32(aJ9)+uint32(_consts[100])))
	J0 = Fn8272(m, aKa)
	a = m.M
	if J0 == 0 {
		ay = 1265
		goto l
	}
	aKb = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKb)+60)) = J0
	aKc = m.G1
	aKd = *(*int32)(unsafe.Add(a, uint32(aKc)+uint32(_consts[100])))
	J1 = Fn8272(m, aKd)
	a = m.M
	if J1 == 0 {
		ay = 1266
		goto l
	}
	aKe = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKe)+64)) = J1
	aKf = m.G1
	aKg = *(*int32)(unsafe.Add(a, uint32(aKf)+uint32(_consts[100])))
	J2 = Fn8272(m, aKg)
	a = m.M
	if J2 == 0 {
		ay = 1267
		goto l
	}
	aKh = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKh)+68)) = J2
	aKi = m.G1
	aKj = *(*int32)(unsafe.Add(a, uint32(aKi)+uint32(_consts[100])))
	J3 = Fn8272(m, aKj)
	a = m.M
	if J3 == 0 {
		ay = 1268
		goto l
	}
	aKk = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKk)+72)) = J3
	aKl = m.G1
	aKm = *(*int32)(unsafe.Add(a, uint32(aKl)+uint32(_consts[100])))
	J4 = Fn8272(m, aKm)
	a = m.M
	if J4 == 0 {
		ay = 1269
		goto l
	}
	aKn = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKn)+76)) = J4
	aKo = m.G1
	aKp = *(*int32)(unsafe.Add(a, uint32(aKo)+uint32(_consts[100])))
	J5 = Fn8272(m, aKp)
	a = m.M
	if J5 == 0 {
		ay = 1270
		goto l
	}
	aKq = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKq)+80)) = J5
	aKr = m.G1
	aKs = *(*int32)(unsafe.Add(a, uint32(aKr)+uint32(_consts[100])))
	J6 = Fn8272(m, aKs)
	a = m.M
	if J6 == 0 {
		ay = 1271
		goto l
	}
	aKt = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKt)+84)) = J6
	aKu = m.G1
	aKv = *(*int32)(unsafe.Add(a, uint32(aKu)+uint32(_consts[100])))
	J7 = Fn8272(m, aKv)
	a = m.M
	if J7 == 0 {
		ay = 1272
		goto l
	}
	aKw = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKw)+88)) = J7
	aKx = m.G1
	aKy = *(*int32)(unsafe.Add(a, uint32(aKx)+uint32(_consts[100])))
	J8 = Fn8272(m, aKy)
	a = m.M
	if J8 == 0 {
		ay = 1273
		goto l
	}
	aKz = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKz)+92)) = J8
	aKA = m.G1
	aKB = *(*int32)(unsafe.Add(a, uint32(aKA)+uint32(_consts[100])))
	J9 = Fn8272(m, aKB)
	a = m.M
	if J9 == 0 {
		ay = 1274
		goto l
	}
	aKC = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKC)+96)) = J9
	aKD = m.G1
	aKE = *(*int32)(unsafe.Add(a, uint32(aKD)+uint32(_consts[100])))
	Ka = Fn8272(m, aKE)
	a = m.M
	if Ka == 0 {
		ay = 1275
		goto l
	}
	aKF = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKF)+100)) = Ka
	aKG = m.G1
	aKH = *(*int32)(unsafe.Add(a, uint32(aKG)+uint32(_consts[100])))
	Kb = Fn8272(m, aKH)
	a = m.M
	if Kb == 0 {
		ay = 1276
		goto l
	}
	aKI = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKI)+104)) = Kb
	aKJ = m.G1
	aKK = *(*int32)(unsafe.Add(a, uint32(aKJ)+uint32(_consts[100])))
	Kc = Fn8272(m, aKK)
	a = m.M
	if Kc == 0 {
		ay = 1277
		goto l
	}
	aKL = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKL)+108)) = Kc
	aKM = m.G1
	aKN = *(*int32)(unsafe.Add(a, uint32(aKM)+uint32(_consts[100])))
	Kd = Fn8272(m, aKN)
	a = m.M
	if Kd == 0 {
		ay = 1278
		goto l
	}
	aKO = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKO)+112)) = Kd
	aKP = m.G1
	aKQ = *(*int32)(unsafe.Add(a, uint32(aKP)+uint32(_consts[100])))
	Ke = Fn8272(m, aKQ)
	a = m.M
	if Ke == 0 {
		ay = 1279
		goto l
	}
	aKR = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKR)+116)) = Ke
	aKS = m.G1
	aKT = *(*int32)(unsafe.Add(a, uint32(aKS)+uint32(_consts[100])))
	Kf = Fn8272(m, aKT)
	a = m.M
	if Kf == 0 {
		ay = 1280
		goto l
	}
	aKU = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKU)+120)) = Kf
	aKV = m.G1
	aKW = *(*int32)(unsafe.Add(a, uint32(aKV)+uint32(_consts[100])))
	Kg = Fn8272(m, aKW)
	a = m.M
	if Kg == 0 {
		ay = 1281
		goto l
	}
	aKX = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aKX)+124)) = Kg
	aKY = m.G1
	aKZ = *(*int32)(unsafe.Add(a, uint32(aKY)+uint32(_consts[100])))
	Kh = Fn8272(m, aKZ)
	a = m.M
	if Kh == 0 {
		ay = 1282
		goto l
	}
	aK0 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aK0)+128)) = Kh
	aK1 = m.G1
	aK2 = *(*int32)(unsafe.Add(a, uint32(aK1)+uint32(_consts[100])))
	Ki = Fn8272(m, aK2)
	a = m.M
	if Ki == 0 {
		ay = 1283
		goto l
	}
	aK3 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aK3)+132)) = Ki
	aK4 = m.G1
	aK5 = *(*int32)(unsafe.Add(a, uint32(aK4)+uint32(_consts[100])))
	Kj = Fn8272(m, aK5)
	a = m.M
	if Kj == 0 {
		ay = 1284
		goto l
	}
	aK6 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aK6)+136)) = Kj
	aK7 = m.G1
	aK8 = *(*int32)(unsafe.Add(a, uint32(aK7)+uint32(_consts[100])))
	Kk = Fn8272(m, aK8)
	a = m.M
	if Kk == 0 {
		ay = 1285
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = ab
	aK9 = *(*int32)(unsafe.Add(a, uint32(ae)+56))
	*(*int32)(unsafe.Add(a, uint32(aK9)+140)) = Kk
	aLa = m.G2
	*(*int32)(unsafe.Add(a, uint32(ae)+72)) = aLa + 4453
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
	Kl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Kl
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	hy = Fn8283(m, eb, b+52, -2147483647, Kl)
	a = m.M
	Km = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < Km {
		goto e7
	}
	Kn = Km + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = Kn
	if Kn != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
e7:
	Ko = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < Ko {
		goto e8
	}
	Kp = Ko + -1
	*(*int32)(unsafe.Add(a, uint32(eb))) = Kp
	if Kp != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
e8:
	if hy == 0 {
		goto e6
	}
	Kq = 0
	Kr = m.G1
	aLb = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[1])))
	aLc = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[25])))
	aLd = m.Env.PyDict_SetItem(m, aLb, aLc, hy)
	a = m.M
	if !(Kq <= aLd) {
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
		J = Kq
		goto c
	}
	Ks = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < Ks {
		goto e9
	}
	Kt = Ks + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = Kt
	if Kt != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
e9:
	aLe = m.G1
	aLf = *(*int32)(unsafe.Add(a, uint32(aLe)+uint32(_consts[39])))
	fz = Fn8272(m, aLf)
	a = m.M
	if fz == 0 {
		goto fa
	}
	af = m.Env.X_PyDict_NewPresized(m, int32(36))
	a = m.M
	if af != 0 {
		goto kx
	}
	TP = 0
ky:
	cH = b
	cI = am
	cJ = 0
	cK = TP
	cL = fz
	cM = 1288
	goto R
fa:
	x = 1288
	t = b
	y = 1
	goto b
kx:
	Ku = m.G1
	aLg = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[112])))
	aLh = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[113])))
	aLi = m.Env.PyDict_SetItem(m, af, aLg, aLh)
	a = m.M
	if aLi < 0 {
		goto j
	}
	Kv = m.G1
	aLj = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[114])))
	aLk = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[115])))
	aLl = m.Env.PyDict_SetItem(m, af, aLj, aLk)
	a = m.M
	if aLl < 0 {
		goto j
	}
	Kw = m.G1
	aLm = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[116])))
	aLn = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[117])))
	aLo = m.Env.PyDict_SetItem(m, af, aLm, aLn)
	a = m.M
	if aLo < 0 {
		goto j
	}
	Kx = m.G1
	aLp = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[118])))
	aLq = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[113])))
	aLr = m.Env.PyDict_SetItem(m, af, aLp, aLq)
	a = m.M
	if aLr < 0 {
		goto j
	}
	Ky = m.G1
	aLs = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[119])))
	aLt = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[113])))
	aLu = m.Env.PyDict_SetItem(m, af, aLs, aLt)
	a = m.M
	if aLu < 0 {
		goto j
	}
	Kz = m.G1
	aLv = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[120])))
	aLw = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[121])))
	aLx = m.Env.PyDict_SetItem(m, af, aLv, aLw)
	a = m.M
	if aLx < 0 {
		goto j
	}
	KA = m.G1
	aLy = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[122])))
	aLz = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[113])))
	aLA = m.Env.PyDict_SetItem(m, af, aLy, aLz)
	a = m.M
	if aLA < 0 {
		goto j
	}
	KB = m.G1
	aLB = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[123])))
	aLC = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[124])))
	aLD = m.Env.PyDict_SetItem(m, af, aLB, aLC)
	a = m.M
	if aLD < 0 {
		goto j
	}
	KC = m.G1
	aLE = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[125])))
	aLF = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[126])))
	aLG = m.Env.PyDict_SetItem(m, af, aLE, aLF)
	a = m.M
	if aLG < 0 {
		goto j
	}
	KD = m.G1
	aLH = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[127])))
	aLI = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[128])))
	aLJ = m.Env.PyDict_SetItem(m, af, aLH, aLI)
	a = m.M
	if aLJ < 0 {
		goto j
	}
	KE = m.G1
	aLK = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[149])))
	aLL = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[150])))
	aLM = m.Env.PyDict_SetItem(m, af, aLK, aLL)
	a = m.M
	if aLM < 0 {
		goto j
	}
	KF = m.G1
	aLN = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[52])))
	aLO = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[151])))
	aLP = m.Env.PyDict_SetItem(m, af, aLN, aLO)
	a = m.M
	if aLP < 0 {
		goto j
	}
	KG = m.G1
	aLQ = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[152])))
	aLR = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[153])))
	aLS = m.Env.PyDict_SetItem(m, af, aLQ, aLR)
	a = m.M
	if aLS < 0 {
		goto j
	}
	KH = m.G1
	aLT = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[154])))
	aLU = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[126])))
	aLV = m.Env.PyDict_SetItem(m, af, aLT, aLU)
	a = m.M
	if aLV < 0 {
		goto j
	}
	KI = m.G1
	aLW = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[155])))
	aLX = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[126])))
	aLY = m.Env.PyDict_SetItem(m, af, aLW, aLX)
	a = m.M
	if aLY < 0 {
		goto j
	}
	KJ = m.G1
	aLZ = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[156])))
	aL0 = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[157])))
	aL1 = m.Env.PyDict_SetItem(m, af, aLZ, aL0)
	a = m.M
	if aL1 < 0 {
		goto j
	}
	KK = m.G1
	aL2 = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[158])))
	aL3 = *(*int32)(unsafe.Add(a, uint32(KK)+uint32(_consts[126])))
	aL4 = m.Env.PyDict_SetItem(m, af, aL2, aL3)
	a = m.M
	if aL4 < 0 {
		goto j
	}
	KL = m.G1
	aL5 = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[159])))
	aL6 = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[126])))
	aL7 = m.Env.PyDict_SetItem(m, af, aL5, aL6)
	a = m.M
	if aL7 < 0 {
		goto j
	}
	KM = m.G1
	aL8 = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[160])))
	aL9 = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[126])))
	aMa = m.Env.PyDict_SetItem(m, af, aL8, aL9)
	a = m.M
	if aMa < 0 {
		goto j
	}
	KN = m.G1
	aMb = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[142])))
	aMc = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[143])))
	aMd = m.Env.PyDict_SetItem(m, af, aMb, aMc)
	a = m.M
	if aMd < 0 {
		goto j
	}
	KO = m.G1
	aMe = *(*int32)(unsafe.Add(a, uint32(KO)+uint32(_consts[139])))
	aMf = *(*int32)(unsafe.Add(a, uint32(KO)+uint32(_consts[126])))
	aMg = m.Env.PyDict_SetItem(m, af, aMe, aMf)
	a = m.M
	if aMg < 0 {
		goto j
	}
	KP = m.G1
	aMh = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[161])))
	aMi = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[126])))
	aMj = m.Env.PyDict_SetItem(m, af, aMh, aMi)
	a = m.M
	if aMj < 0 {
		goto j
	}
	KQ = m.G1
	aMk = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[129])))
	aMl = *(*int32)(unsafe.Add(a, uint32(KQ)+uint32(_consts[130])))
	aMm = m.Env.PyDict_SetItem(m, af, aMk, aMl)
	a = m.M
	if aMm < 0 {
		goto j
	}
	KR = m.G1
	aMn = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[131])))
	aMo = *(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[132])))
	aMp = m.Env.PyDict_SetItem(m, af, aMn, aMo)
	a = m.M
	if aMp < 0 {
		goto j
	}
	KS = m.G1
	aMq = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[133])))
	aMr = *(*int32)(unsafe.Add(a, uint32(KS)+uint32(_consts[134])))
	aMs = m.Env.PyDict_SetItem(m, af, aMq, aMr)
	a = m.M
	if aMs < 0 {
		goto j
	}
	KT = m.G1
	aMt = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[135])))
	aMu = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[136])))
	aMv = m.Env.PyDict_SetItem(m, af, aMt, aMu)
	a = m.M
	if aMv < 0 {
		goto j
	}
	KU = m.G1
	aMw = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[137])))
	aMx = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[138])))
	aMy = m.Env.PyDict_SetItem(m, af, aMw, aMx)
	a = m.M
	if aMy < 0 {
		goto j
	}
	KV = m.G1
	aMz = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[144])))
	aMA = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[126])))
	aMB = m.Env.PyDict_SetItem(m, af, aMz, aMA)
	a = m.M
	if aMB < 0 {
		goto j
	}
	KW = m.G1
	aMC = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[145])))
	aMD = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[115])))
	aME = m.Env.PyDict_SetItem(m, af, aMC, aMD)
	a = m.M
	if aME < 0 {
		goto j
	}
	KX = m.G1
	aMF = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[146])))
	aMG = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[115])))
	aMH = m.Env.PyDict_SetItem(m, af, aMF, aMG)
	a = m.M
	if aMH < 0 {
		goto j
	}
	KY = m.G1
	aMI = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[140])))
	aMJ = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[115])))
	aMK = m.Env.PyDict_SetItem(m, af, aMI, aMJ)
	a = m.M
	if aMK < 0 {
		goto j
	}
	KZ = m.G1
	aML = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[141])))
	aMM = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[115])))
	aMN = m.Env.PyDict_SetItem(m, af, aML, aMM)
	a = m.M
	if aMN < 0 {
		goto j
	}
	K0 = m.G1
	aMO = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[147])))
	aMP = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[276])))
	aMQ = m.Env.PyDict_SetItem(m, af, aMO, aMP)
	a = m.M
	if aMQ < 0 {
		goto j
	}
	K1 = m.G1
	aMR = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[162])))
	aMS = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[126])))
	aMT = m.Env.PyDict_SetItem(m, af, aMR, aMS)
	a = m.M
	if aMT < 0 {
		goto j
	}
	K2 = m.G1
	aMU = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[277])))
	aMV = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[278])))
	aMW = m.Env.PyDict_SetItem(m, af, aMU, aMV)
	a = m.M
	if aMW < 0 {
		goto j
	}
	K3 = m.G1
	aMX = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[190])))
	aMY = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[33])))
	aMZ = m.Env.PyDict_SetItem(m, af, aMX, aMY)
	a = m.M
	if aMZ < 0 {
		goto j
	}
	j3 = m.G1
	oL = 0
	aM0 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[25])))
	aM1 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[106])))
	aM2 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[1])))
	aM3 = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[289])))
	ag = Fn8280(m, j3+885904, oL, aM0, oL, aM1, aM2, aM3)
	a = m.M
	if ag == oL {
		goto j
	}
	aM4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	K4 = 0
	aM5 = m.G1
	aM6 = *(*int32)(unsafe.Add(a, uint32(aM5)+uint32(_consts[280])))
	K5 = m.Env.PyObject_CallObject(m, aM6, K4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = K5
	if K5 != 0 {
		goto kz
	}
	ax = 1288
m:
	pJ = ag
	pK = 0
	pL = K4
	pM = af
	pN = fz
	pO = ax
	goto aC
j:
	TP = af
	goto ky
kz:
	aM7 = m.G1
	aM8 = *(*int32)(unsafe.Add(a, uint32(aM7)+uint32(_consts[100])))
	K6 = Fn8272(m, aM8)
	a = m.M
	if K6 == 0 {
		ax = 1291
		goto m
	}
	aM9 = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aM9)+8)) = K6
	aNa = m.G1
	aNb = *(*int32)(unsafe.Add(a, uint32(aNa)+uint32(_consts[100])))
	K7 = Fn8272(m, aNb)
	a = m.M
	if K7 == 0 {
		ax = 1292
		goto m
	}
	aNc = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNc)+12)) = K7
	aNd = m.G1
	aNe = *(*int32)(unsafe.Add(a, uint32(aNd)+uint32(_consts[100])))
	K8 = Fn8272(m, aNe)
	a = m.M
	if K8 == 0 {
		ax = 1293
		goto m
	}
	aNf = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNf)+16)) = K8
	aNg = m.G1
	aNh = *(*int32)(unsafe.Add(a, uint32(aNg)+uint32(_consts[100])))
	K9 = Fn8272(m, aNh)
	a = m.M
	if K9 == 0 {
		ax = 1294
		goto m
	}
	aNi = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNi)+20)) = K9
	aNj = m.G1
	aNk = *(*int32)(unsafe.Add(a, uint32(aNj)+uint32(_consts[100])))
	La = Fn8272(m, aNk)
	a = m.M
	if La == 0 {
		ax = 1295
		goto m
	}
	aNl = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNl)+24)) = La
	aNm = m.G1
	aNn = *(*int32)(unsafe.Add(a, uint32(aNm)+uint32(_consts[100])))
	Lb = Fn8272(m, aNn)
	a = m.M
	if Lb == 0 {
		ax = 1296
		goto m
	}
	aNo = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNo)+28)) = Lb
	aNp = m.G1
	aNq = *(*int32)(unsafe.Add(a, uint32(aNp)+uint32(_consts[100])))
	Lc = Fn8272(m, aNq)
	a = m.M
	if Lc == 0 {
		ax = 1297
		goto m
	}
	aNr = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNr)+32)) = Lc
	aNs = m.G1
	aNt = *(*int32)(unsafe.Add(a, uint32(aNs)+uint32(_consts[100])))
	Ld = Fn8272(m, aNt)
	a = m.M
	if Ld == 0 {
		ax = 1298
		goto m
	}
	aNu = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNu)+36)) = Ld
	aNv = m.G1
	aNw = *(*int32)(unsafe.Add(a, uint32(aNv)+uint32(_consts[100])))
	Le = Fn8272(m, aNw)
	a = m.M
	if Le == 0 {
		ax = 1299
		goto m
	}
	aNx = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNx)+40)) = Le
	aNy = m.G1
	aNz = *(*int32)(unsafe.Add(a, uint32(aNy)+uint32(_consts[100])))
	Lf = Fn8272(m, aNz)
	a = m.M
	if Lf == 0 {
		ax = 1300
		goto m
	}
	aNA = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNA)+44)) = Lf
	aNB = m.G1
	aNC = *(*int32)(unsafe.Add(a, uint32(aNB)+uint32(_consts[100])))
	Lg = Fn8272(m, aNC)
	a = m.M
	if Lg == 0 {
		ax = 1301
		goto m
	}
	aND = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aND)+48)) = Lg
	aNE = m.G1
	aNF = *(*int32)(unsafe.Add(a, uint32(aNE)+uint32(_consts[100])))
	Lh = Fn8272(m, aNF)
	a = m.M
	if Lh == 0 {
		ax = 1302
		goto m
	}
	aNG = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNG)+52)) = Lh
	aNH = m.G1
	aNI = *(*int32)(unsafe.Add(a, uint32(aNH)+uint32(_consts[100])))
	Li = Fn8272(m, aNI)
	a = m.M
	if Li == 0 {
		ax = 1303
		goto m
	}
	aNJ = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNJ)+56)) = Li
	aNK = m.G1
	aNL = *(*int32)(unsafe.Add(a, uint32(aNK)+uint32(_consts[100])))
	Lj = Fn8272(m, aNL)
	a = m.M
	if Lj == 0 {
		ax = 1304
		goto m
	}
	aNM = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNM)+60)) = Lj
	aNN = m.G1
	aNO = *(*int32)(unsafe.Add(a, uint32(aNN)+uint32(_consts[100])))
	Lk = Fn8272(m, aNO)
	a = m.M
	if Lk == 0 {
		ax = 1305
		goto m
	}
	aNP = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNP)+64)) = Lk
	aNQ = m.G1
	aNR = *(*int32)(unsafe.Add(a, uint32(aNQ)+uint32(_consts[100])))
	Ll = Fn8272(m, aNR)
	a = m.M
	if Ll == 0 {
		ax = 1306
		goto m
	}
	aNS = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNS)+68)) = Ll
	aNT = m.G1
	aNU = *(*int32)(unsafe.Add(a, uint32(aNT)+uint32(_consts[100])))
	Lm = Fn8272(m, aNU)
	a = m.M
	if Lm == 0 {
		ax = 1307
		goto m
	}
	aNV = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNV)+72)) = Lm
	aNW = m.G1
	aNX = *(*int32)(unsafe.Add(a, uint32(aNW)+uint32(_consts[100])))
	Ln = Fn8272(m, aNX)
	a = m.M
	if Ln == 0 {
		ax = 1308
		goto m
	}
	aNY = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aNY)+76)) = Ln
	aNZ = m.G1
	aN0 = *(*int32)(unsafe.Add(a, uint32(aNZ)+uint32(_consts[100])))
	Lo = Fn8272(m, aN0)
	a = m.M
	if Lo == 0 {
		ax = 1309
		goto m
	}
	aN1 = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aN1)+80)) = Lo
	aN2 = m.G1
	aN3 = *(*int32)(unsafe.Add(a, uint32(aN2)+uint32(_consts[100])))
	Lp = Fn8272(m, aN3)
	a = m.M
	if Lp == 0 {
		ax = 1310
		goto m
	}
	aN4 = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aN4)+84)) = Lp
	aN5 = m.G1
	aN6 = *(*int32)(unsafe.Add(a, uint32(aN5)+uint32(_consts[100])))
	Lq = Fn8272(m, aN6)
	a = m.M
	if Lq == 0 {
		ax = 1311
		goto m
	}
	aN7 = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aN7)+88)) = Lq
	aN8 = m.G1
	aN9 = *(*int32)(unsafe.Add(a, uint32(aN8)+uint32(_consts[100])))
	Lr = Fn8272(m, aN9)
	a = m.M
	if Lr == 0 {
		ax = 1312
		goto m
	}
	aOa = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOa)+92)) = Lr
	aOb = m.G1
	aOc = *(*int32)(unsafe.Add(a, uint32(aOb)+uint32(_consts[100])))
	Ls = Fn8272(m, aOc)
	a = m.M
	if Ls == 0 {
		ax = 1313
		goto m
	}
	aOd = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOd)+96)) = Ls
	aOe = m.G1
	aOf = *(*int32)(unsafe.Add(a, uint32(aOe)+uint32(_consts[100])))
	Lt = Fn8272(m, aOf)
	a = m.M
	if Lt == 0 {
		ax = 1314
		goto m
	}
	aOg = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOg)+100)) = Lt
	aOh = m.G1
	aOi = *(*int32)(unsafe.Add(a, uint32(aOh)+uint32(_consts[100])))
	Lu = Fn8272(m, aOi)
	a = m.M
	if Lu == 0 {
		ax = 1315
		goto m
	}
	aOj = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOj)+104)) = Lu
	aOk = m.G1
	aOl = *(*int32)(unsafe.Add(a, uint32(aOk)+uint32(_consts[100])))
	Lv = Fn8272(m, aOl)
	a = m.M
	if Lv == 0 {
		ax = 1316
		goto m
	}
	aOm = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOm)+108)) = Lv
	aOn = m.G1
	aOo = *(*int32)(unsafe.Add(a, uint32(aOn)+uint32(_consts[100])))
	Lw = Fn8272(m, aOo)
	a = m.M
	if Lw == 0 {
		ax = 1317
		goto m
	}
	aOp = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOp)+112)) = Lw
	aOq = m.G1
	aOr = *(*int32)(unsafe.Add(a, uint32(aOq)+uint32(_consts[100])))
	Lx = Fn8272(m, aOr)
	a = m.M
	if Lx == 0 {
		ax = 1318
		goto m
	}
	aOs = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOs)+116)) = Lx
	aOt = m.G1
	aOu = *(*int32)(unsafe.Add(a, uint32(aOt)+uint32(_consts[100])))
	Ly = Fn8272(m, aOu)
	a = m.M
	if Ly == 0 {
		ax = 1319
		goto m
	}
	aOv = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOv)+120)) = Ly
	aOw = m.G1
	aOx = *(*int32)(unsafe.Add(a, uint32(aOw)+uint32(_consts[100])))
	Lz = Fn8272(m, aOx)
	a = m.M
	if Lz == 0 {
		ax = 1320
		goto m
	}
	aOy = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOy)+124)) = Lz
	aOz = m.G1
	aOA = *(*int32)(unsafe.Add(a, uint32(aOz)+uint32(_consts[100])))
	LA = Fn8272(m, aOA)
	a = m.M
	if LA == 0 {
		ax = 1321
		goto m
	}
	aOB = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOB)+128)) = LA
	aOC = m.G1
	aOD = *(*int32)(unsafe.Add(a, uint32(aOC)+uint32(_consts[100])))
	LB = Fn8272(m, aOD)
	a = m.M
	if LB == 0 {
		ax = 1322
		goto m
	}
	aOE = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOE)+132)) = LB
	aOF = m.G1
	aOG = *(*int32)(unsafe.Add(a, uint32(aOF)+uint32(_consts[100])))
	LC = Fn8272(m, aOG)
	a = m.M
	if LC == 0 {
		ax = 1323
		goto m
	}
	aOH = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOH)+136)) = LC
	aOI = m.G1
	aOJ = *(*int32)(unsafe.Add(a, uint32(aOI)+uint32(_consts[100])))
	LD = Fn8272(m, aOJ)
	a = m.M
	if LD == 0 {
		ax = 1324
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = af
	aOK = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(aOK)+140)) = LD
	aOL = m.G2
	*(*int32)(unsafe.Add(a, uint32(ag)+72)) = aOL + 4454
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
	LE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = LE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	hz = Fn8283(m, fz, b+52, -2147483647, LE)
	a = m.M
	LF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < LF {
		goto fb
	}
	LG = LF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = LG
	if LG != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
fb:
	LH = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < LH {
		goto fc
	}
	LI = LH + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = LI
	if LI != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
fc:
	if hz == 0 {
		goto fa
	}
	LJ = 0
	LK = m.G1
	aOM = *(*int32)(unsafe.Add(a, uint32(LK)+uint32(_consts[1])))
	aON = *(*int32)(unsafe.Add(a, uint32(LK)+uint32(_consts[25])))
	aOO = m.Env.PyDict_SetItem(m, aOM, aON, hz)
	a = m.M
	if !(LJ <= aOO) {
		fA = 0
		A = fA
		B = fA
		C = hz
		D = fA
		E = LJ
		F = fA
		G = fA
		H = 1288
		I = fA
		J = fA
		goto c
	}
	LL = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < LL {
		goto fd
	}
	LM = LL + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = LM
	if LM != 0 {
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
	LN = m.G1
	aOP = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[174])))
	aOQ = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[33])))
	aOR = m.Env.PyDict_SetItem(m, v, aOP, aOQ)
	a = m.M
	if aOR < 0 {
		goto f
	}
	LO = m.G1
	aOS = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[110])))
	aOT = *(*int32)(unsafe.Add(a, uint32(LO)+uint32(_consts[111])))
	aOU = m.Env.PyDict_SetItem(m, v, aOS, aOT)
	a = m.M
	if aOU < 0 {
		goto f
	}
	LP = m.G1
	aOV = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[112])))
	aOW = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[113])))
	aOX = m.Env.PyDict_SetItem(m, v, aOV, aOW)
	a = m.M
	if aOX < 0 {
		goto f
	}
	LQ = m.G1
	aOY = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[114])))
	aOZ = *(*int32)(unsafe.Add(a, uint32(LQ)+uint32(_consts[115])))
	aO0 = m.Env.PyDict_SetItem(m, v, aOY, aOZ)
	a = m.M
	if aO0 < 0 {
		goto f
	}
	LR = m.G1
	aO1 = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[116])))
	aO2 = *(*int32)(unsafe.Add(a, uint32(LR)+uint32(_consts[117])))
	aO3 = m.Env.PyDict_SetItem(m, v, aO1, aO2)
	a = m.M
	if aO3 < 0 {
		goto f
	}
	LS = m.G1
	aO4 = *(*int32)(unsafe.Add(a, uint32(LS)+uint32(_consts[118])))
	aO5 = *(*int32)(unsafe.Add(a, uint32(LS)+uint32(_consts[113])))
	aO6 = m.Env.PyDict_SetItem(m, v, aO4, aO5)
	a = m.M
	if aO6 < 0 {
		goto f
	}
	LT = m.G1
	aO7 = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[119])))
	aO8 = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[113])))
	aO9 = m.Env.PyDict_SetItem(m, v, aO7, aO8)
	a = m.M
	if aO9 < 0 {
		goto f
	}
	LU = m.G1
	aPa = *(*int32)(unsafe.Add(a, uint32(LU)+uint32(_consts[120])))
	aPb = *(*int32)(unsafe.Add(a, uint32(LU)+uint32(_consts[121])))
	aPc = m.Env.PyDict_SetItem(m, v, aPa, aPb)
	a = m.M
	if aPc < 0 {
		goto f
	}
	LV = m.G1
	aPd = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[122])))
	aPe = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[113])))
	aPf = m.Env.PyDict_SetItem(m, v, aPd, aPe)
	a = m.M
	if aPf < 0 {
		goto f
	}
	LW = m.G1
	aPg = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[123])))
	aPh = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[124])))
	aPi = m.Env.PyDict_SetItem(m, v, aPg, aPh)
	a = m.M
	if aPi < 0 {
		goto f
	}
	LX = m.G1
	aPj = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[125])))
	aPk = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[126])))
	aPl = m.Env.PyDict_SetItem(m, v, aPj, aPk)
	a = m.M
	if aPl < 0 {
		goto f
	}
	LY = m.G1
	aPm = *(*int32)(unsafe.Add(a, uint32(LY)+uint32(_consts[127])))
	aPn = *(*int32)(unsafe.Add(a, uint32(LY)+uint32(_consts[128])))
	aPo = m.Env.PyDict_SetItem(m, v, aPm, aPn)
	a = m.M
	if aPo < 0 {
		goto f
	}
	LZ = m.G1
	aPp = *(*int32)(unsafe.Add(a, uint32(LZ)+uint32(_consts[149])))
	aPq = *(*int32)(unsafe.Add(a, uint32(LZ)+uint32(_consts[150])))
	aPr = m.Env.PyDict_SetItem(m, v, aPp, aPq)
	a = m.M
	if aPr < 0 {
		goto f
	}
	L0 = m.G1
	aPs = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[52])))
	aPt = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[151])))
	aPu = m.Env.PyDict_SetItem(m, v, aPs, aPt)
	a = m.M
	if aPu < 0 {
		goto f
	}
	L3 = m.G1
	aPv = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[152])))
	aPw = *(*int32)(unsafe.Add(a, uint32(L3)+uint32(_consts[153])))
	aPx = m.Env.PyDict_SetItem(m, v, aPv, aPw)
	a = m.M
	if aPx < 0 {
		goto f
	}
	L5 = m.G1
	aPy = *(*int32)(unsafe.Add(a, uint32(L5)+uint32(_consts[154])))
	aPz = *(*int32)(unsafe.Add(a, uint32(L5)+uint32(_consts[126])))
	aPA = m.Env.PyDict_SetItem(m, v, aPy, aPz)
	a = m.M
	if aPA < 0 {
		goto f
	}
	L7 = m.G1
	aPB = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[155])))
	aPC = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[126])))
	aPD = m.Env.PyDict_SetItem(m, v, aPB, aPC)
	a = m.M
	if aPD < 0 {
		goto f
	}
	Ma = m.G1
	aPE = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[156])))
	aPF = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[157])))
	aPG = m.Env.PyDict_SetItem(m, v, aPE, aPF)
	a = m.M
	if aPG < 0 {
		goto f
	}
	Mb = m.G1
	aPH = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[158])))
	aPI = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[126])))
	aPJ = m.Env.PyDict_SetItem(m, v, aPH, aPI)
	a = m.M
	if aPJ < 0 {
		goto f
	}
	Mc = m.G1
	aPK = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[159])))
	aPL = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[126])))
	aPM = m.Env.PyDict_SetItem(m, v, aPK, aPL)
	a = m.M
	if aPM < 0 {
		goto f
	}
	Md = m.G1
	aPN = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[160])))
	aPO = *(*int32)(unsafe.Add(a, uint32(Md)+uint32(_consts[126])))
	aPP = m.Env.PyDict_SetItem(m, v, aPN, aPO)
	a = m.M
	if aPP < 0 {
		goto f
	}
	Me = m.G1
	aPQ = *(*int32)(unsafe.Add(a, uint32(Me)+uint32(_consts[142])))
	aPR = *(*int32)(unsafe.Add(a, uint32(Me)+uint32(_consts[143])))
	aPS = m.Env.PyDict_SetItem(m, v, aPQ, aPR)
	a = m.M
	if aPS < 0 {
		goto f
	}
	Mf = m.G1
	aPT = *(*int32)(unsafe.Add(a, uint32(Mf)+uint32(_consts[139])))
	aPU = *(*int32)(unsafe.Add(a, uint32(Mf)+uint32(_consts[126])))
	aPV = m.Env.PyDict_SetItem(m, v, aPT, aPU)
	a = m.M
	if aPV < 0 {
		goto f
	}
	Mg = m.G1
	aPW = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[161])))
	aPX = *(*int32)(unsafe.Add(a, uint32(Mg)+uint32(_consts[126])))
	aPY = m.Env.PyDict_SetItem(m, v, aPW, aPX)
	a = m.M
	if aPY < 0 {
		goto f
	}
	Mh = m.G1
	aPZ = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[129])))
	aP0 = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[130])))
	aP1 = m.Env.PyDict_SetItem(m, v, aPZ, aP0)
	a = m.M
	if aP1 < 0 {
		goto f
	}
	Mi = m.G1
	aP2 = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[131])))
	aP3 = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[132])))
	aP4 = m.Env.PyDict_SetItem(m, v, aP2, aP3)
	a = m.M
	if aP4 < 0 {
		goto f
	}
	Mj = m.G1
	aP5 = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[133])))
	aP6 = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[134])))
	aP7 = m.Env.PyDict_SetItem(m, v, aP5, aP6)
	a = m.M
	if aP7 < 0 {
		goto f
	}
	Mk = m.G1
	aP8 = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[135])))
	aP9 = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[136])))
	aQa = m.Env.PyDict_SetItem(m, v, aP8, aP9)
	a = m.M
	if aQa < 0 {
		goto f
	}
	Ml = m.G1
	aQb = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[137])))
	aQc = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[138])))
	aQd = m.Env.PyDict_SetItem(m, v, aQb, aQc)
	a = m.M
	if aQd < 0 {
		goto f
	}
	Mm = m.G1
	aQe = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[144])))
	aQf = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[126])))
	aQg = m.Env.PyDict_SetItem(m, v, aQe, aQf)
	a = m.M
	if aQg < 0 {
		goto f
	}
	Mn = m.G1
	aQh = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[145])))
	aQi = *(*int32)(unsafe.Add(a, uint32(Mn)+uint32(_consts[115])))
	aQj = m.Env.PyDict_SetItem(m, v, aQh, aQi)
	a = m.M
	if aQj < 0 {
		goto f
	}
	Mo = m.G1
	aQk = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[146])))
	aQl = *(*int32)(unsafe.Add(a, uint32(Mo)+uint32(_consts[115])))
	aQm = m.Env.PyDict_SetItem(m, v, aQk, aQl)
	a = m.M
	if aQm < 0 {
		goto f
	}
	Mp = m.G1
	aQn = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[140])))
	aQo = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[115])))
	aQp = m.Env.PyDict_SetItem(m, v, aQn, aQo)
	a = m.M
	if aQp < 0 {
		goto f
	}
	Mq = m.G1
	aQq = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[141])))
	aQr = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[115])))
	aQs = m.Env.PyDict_SetItem(m, v, aQq, aQr)
	a = m.M
	if aQs < 0 {
		goto f
	}
	Mr = m.G1
	aQt = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[147])))
	aQu = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[276])))
	aQv = m.Env.PyDict_SetItem(m, v, aQt, aQu)
	a = m.M
	if aQv < 0 {
		goto f
	}
	Ms = m.G1
	aQw = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[162])))
	aQx = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[126])))
	aQy = m.Env.PyDict_SetItem(m, v, aQw, aQx)
	a = m.M
	if aQy < 0 {
		goto f
	}
	Mt = m.G1
	aQz = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[277])))
	aQA = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[278])))
	aQB = m.Env.PyDict_SetItem(m, v, aQz, aQA)
	a = m.M
	if aQB < 0 {
		goto f
	}
	Mu = m.G1
	aQC = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[190])))
	aQD = *(*int32)(unsafe.Add(a, uint32(Mu)+uint32(_consts[33])))
	aQE = m.Env.PyDict_SetItem(m, v, aQC, aQD)
	a = m.M
	if aQE < 0 {
		goto f
	}
	j5 = m.G1
	oM = 0
	aQF = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[25])))
	aQG = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[106])))
	aQH = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[1])))
	aQI = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[290])))
	h = Fn8280(m, j5+885920, oM, aQF, oM, aQG, aQH, aQI)
	a = m.M
	if h == oM {
		goto f
	}
	aQJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h)
	a = m.M
	av = 0
	aQK = m.G1
	aQL = *(*int32)(unsafe.Add(a, uint32(aQK)+uint32(_consts[291])))
	Mv = m.Env.PyObject_CallObject(m, aQL, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = Mv
	if Mv != 0 {
		goto kA
	}
	mD = 0
	TI = mD
	TJ = mD
	TK = av
	TL = h
	TM = mD
	TN = mD
kB:
	TO = 0
	A = TO
	B = TI
	C = v
	D = TJ
	E = TK
	F = TO
	G = TL
	H = 1327
	I = TM
	J = TN
	goto c
f:
	iu = 0
	TI = iu
	TJ = iu
	TK = iu
	TL = iu
	TM = iu
	TN = iu
	goto kB
kA:
	aQM = m.G1
	aQN = *(*int32)(unsafe.Add(a, uint32(aQM)+uint32(_consts[46])))
	Mw = Fn8272(m, aQN)
	a = m.M
	if Mw == 0 {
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
	aQO = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aQO)+8)) = Mw
	aQP = m.G1
	aQQ = *(*int32)(unsafe.Add(a, uint32(aQP)+uint32(_consts[100])))
	Mx = Fn8272(m, aQQ)
	a = m.M
	if Mx == 0 {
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
	aQR = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aQR)+12)) = Mx
	aQS = m.G1
	aQT = *(*int32)(unsafe.Add(a, uint32(aQS)+uint32(_consts[100])))
	My = Fn8272(m, aQT)
	a = m.M
	if My == 0 {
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
	aQU = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aQU)+16)) = My
	aQV = m.G1
	aQW = *(*int32)(unsafe.Add(a, uint32(aQV)+uint32(_consts[100])))
	Mz = Fn8272(m, aQW)
	a = m.M
	if Mz == 0 {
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
	aQX = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aQX)+20)) = Mz
	aQY = m.G1
	aQZ = *(*int32)(unsafe.Add(a, uint32(aQY)+uint32(_consts[100])))
	MA = Fn8272(m, aQZ)
	a = m.M
	if MA == 0 {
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
	aQ0 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aQ0)+24)) = MA
	aQ1 = m.G1
	aQ2 = *(*int32)(unsafe.Add(a, uint32(aQ1)+uint32(_consts[100])))
	MB = Fn8272(m, aQ2)
	a = m.M
	if MB == 0 {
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
	aQ3 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aQ3)+28)) = MB
	aQ4 = m.G1
	aQ5 = *(*int32)(unsafe.Add(a, uint32(aQ4)+uint32(_consts[100])))
	MC = Fn8272(m, aQ5)
	a = m.M
	if MC == 0 {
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
	aQ6 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aQ6)+32)) = MC
	aQ7 = m.G1
	aQ8 = *(*int32)(unsafe.Add(a, uint32(aQ7)+uint32(_consts[100])))
	MD = Fn8272(m, aQ8)
	a = m.M
	if MD == 0 {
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
	aQ9 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aQ9)+36)) = MD
	aRa = m.G1
	aRb = *(*int32)(unsafe.Add(a, uint32(aRa)+uint32(_consts[100])))
	ME = Fn8272(m, aRb)
	a = m.M
	if ME == 0 {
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
	aRc = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRc)+40)) = ME
	aRd = m.G1
	aRe = *(*int32)(unsafe.Add(a, uint32(aRd)+uint32(_consts[100])))
	MF = Fn8272(m, aRe)
	a = m.M
	if MF == 0 {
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
	aRf = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRf)+44)) = MF
	aRg = m.G1
	aRh = *(*int32)(unsafe.Add(a, uint32(aRg)+uint32(_consts[100])))
	MG = Fn8272(m, aRh)
	a = m.M
	if MG == 0 {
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
	aRi = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRi)+48)) = MG
	aRj = m.G1
	aRk = *(*int32)(unsafe.Add(a, uint32(aRj)+uint32(_consts[100])))
	MH = Fn8272(m, aRk)
	a = m.M
	if MH == 0 {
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
	aRl = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRl)+52)) = MH
	aRm = m.G1
	aRn = *(*int32)(unsafe.Add(a, uint32(aRm)+uint32(_consts[100])))
	MI = Fn8272(m, aRn)
	a = m.M
	if MI == 0 {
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
	aRo = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRo)+56)) = MI
	aRp = m.G1
	aRq = *(*int32)(unsafe.Add(a, uint32(aRp)+uint32(_consts[100])))
	MJ = Fn8272(m, aRq)
	a = m.M
	if MJ == 0 {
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
	aRr = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRr)+60)) = MJ
	aRs = m.G1
	aRt = *(*int32)(unsafe.Add(a, uint32(aRs)+uint32(_consts[100])))
	MK = Fn8272(m, aRt)
	a = m.M
	if MK == 0 {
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
	aRu = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRu)+64)) = MK
	aRv = m.G1
	aRw = *(*int32)(unsafe.Add(a, uint32(aRv)+uint32(_consts[100])))
	ML = Fn8272(m, aRw)
	a = m.M
	if ML == 0 {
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
	aRx = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRx)+68)) = ML
	aRy = m.G1
	aRz = *(*int32)(unsafe.Add(a, uint32(aRy)+uint32(_consts[100])))
	MM = Fn8272(m, aRz)
	a = m.M
	if MM == 0 {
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
	aRA = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRA)+72)) = MM
	aRB = m.G1
	aRC = *(*int32)(unsafe.Add(a, uint32(aRB)+uint32(_consts[100])))
	MN = Fn8272(m, aRC)
	a = m.M
	if MN == 0 {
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
	aRD = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRD)+76)) = MN
	aRE = m.G1
	aRF = *(*int32)(unsafe.Add(a, uint32(aRE)+uint32(_consts[100])))
	MO = Fn8272(m, aRF)
	a = m.M
	if MO == 0 {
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
	aRG = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRG)+80)) = MO
	aRH = m.G1
	aRI = *(*int32)(unsafe.Add(a, uint32(aRH)+uint32(_consts[100])))
	MP = Fn8272(m, aRI)
	a = m.M
	if MP == 0 {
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
	aRJ = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRJ)+84)) = MP
	aRK = m.G1
	aRL = *(*int32)(unsafe.Add(a, uint32(aRK)+uint32(_consts[100])))
	MQ = Fn8272(m, aRL)
	a = m.M
	if MQ == 0 {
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
	aRM = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRM)+88)) = MQ
	aRN = m.G1
	aRO = *(*int32)(unsafe.Add(a, uint32(aRN)+uint32(_consts[100])))
	MR = Fn8272(m, aRO)
	a = m.M
	if MR == 0 {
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
	aRP = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRP)+92)) = MR
	aRQ = m.G1
	aRR = *(*int32)(unsafe.Add(a, uint32(aRQ)+uint32(_consts[100])))
	MS = Fn8272(m, aRR)
	a = m.M
	if MS == 0 {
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
	aRS = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRS)+96)) = MS
	aRT = m.G1
	aRU = *(*int32)(unsafe.Add(a, uint32(aRT)+uint32(_consts[100])))
	MT = Fn8272(m, aRU)
	a = m.M
	if MT == 0 {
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
	aRV = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRV)+100)) = MT
	aRW = m.G1
	aRX = *(*int32)(unsafe.Add(a, uint32(aRW)+uint32(_consts[100])))
	MU = Fn8272(m, aRX)
	a = m.M
	if MU == 0 {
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
	aRY = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aRY)+104)) = MU
	aRZ = m.G1
	aR0 = *(*int32)(unsafe.Add(a, uint32(aRZ)+uint32(_consts[100])))
	MV = Fn8272(m, aR0)
	a = m.M
	if MV == 0 {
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
	aR1 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aR1)+108)) = MV
	aR2 = m.G1
	aR3 = *(*int32)(unsafe.Add(a, uint32(aR2)+uint32(_consts[100])))
	MW = Fn8272(m, aR3)
	a = m.M
	if MW == 0 {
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
	aR4 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aR4)+112)) = MW
	aR5 = m.G1
	aR6 = *(*int32)(unsafe.Add(a, uint32(aR5)+uint32(_consts[100])))
	MX = Fn8272(m, aR6)
	a = m.M
	if MX == 0 {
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
	aR7 = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aR7)+116)) = MX
	aR8 = m.G1
	aR9 = *(*int32)(unsafe.Add(a, uint32(aR8)+uint32(_consts[100])))
	MY = Fn8272(m, aR9)
	a = m.M
	if MY == 0 {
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
	aSa = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aSa)+120)) = MY
	aSb = m.G1
	aSc = *(*int32)(unsafe.Add(a, uint32(aSb)+uint32(_consts[100])))
	MZ = Fn8272(m, aSc)
	a = m.M
	if MZ == 0 {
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
	aSd = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aSd)+124)) = MZ
	aSe = m.G1
	aSf = *(*int32)(unsafe.Add(a, uint32(aSe)+uint32(_consts[100])))
	M0 = Fn8272(m, aSf)
	a = m.M
	if M0 == 0 {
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
	aSg = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aSg)+128)) = M0
	aSh = m.G1
	aSi = *(*int32)(unsafe.Add(a, uint32(aSh)+uint32(_consts[100])))
	M1 = Fn8272(m, aSi)
	a = m.M
	if M1 == 0 {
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
	aSj = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aSj)+132)) = M1
	aSk = m.G1
	aSl = *(*int32)(unsafe.Add(a, uint32(aSk)+uint32(_consts[100])))
	M2 = Fn8272(m, aSl)
	a = m.M
	if M2 == 0 {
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
	aSm = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aSm)+136)) = M2
	aSn = m.G1
	aSo = *(*int32)(unsafe.Add(a, uint32(aSn)+uint32(_consts[100])))
	M3 = Fn8272(m, aSo)
	a = m.M
	if M3 == 0 {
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
	aSp = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aSp)+140)) = M3
	aSq = m.G1
	aSr = *(*int32)(unsafe.Add(a, uint32(aSq)+uint32(_consts[100])))
	M4 = Fn8272(m, aSr)
	a = m.M
	if M4 == 0 {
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
	aSs = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aSs)+144)) = M4
	aSt = m.G1
	aSu = *(*int32)(unsafe.Add(a, uint32(aSt)+uint32(_consts[100])))
	M5 = Fn8272(m, aSu)
	a = m.M
	if M5 == 0 {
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
	aSv = *(*int32)(unsafe.Add(a, uint32(h)+56))
	*(*int32)(unsafe.Add(a, uint32(aSv)+148)) = M5
	aSw = m.G2
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = aSw + 4455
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
	M6 = m.G1
	aSx = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[1])))
	aSy = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[25])))
	aSz = m.Env.PyDict_SetItem(m, aSx, aSy, h)
	a = m.M
	if !(0 <= aSz) {
		M7 = 0
		cH = b
		cI = am
		cJ = M7
		cK = M7
		cL = h
		cM = 1327
		goto R
	}
	M8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < M8 {
		goto fe
	}
	M9 = M8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = M9
	if M9 != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
fe:
	aSA = m.G1
	aSB = *(*int32)(unsafe.Add(a, uint32(aSA)+uint32(_consts[18])))
	ec = Fn8272(m, aSB)
	a = m.M
	if ec == 0 {
		goto ff
	}
	aSC = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(aSC)+uint32(_consts[292])))
	aSD = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	Nb = *(*int32)(unsafe.Add(a, uint32(aSD)+72))
	if Nb == 0 {
		goto kC
	}
	aSE = m.T0[Nb].(func(*base.Module, int32, int32) int32)(m, ec, Na)
	a = m.M
	fB = aSE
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
	aSF = m.Env.PyObject_GetAttr(m, ec, Na)
	a = m.M
	fB = aSF
	goto kD
kE:
	Nc = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < Nc {
		goto fg
	}
	Nd = Nc + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = Nd
	if Nd != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
fg:
	aSG = m.G1
	aSH = *(*int32)(unsafe.Add(a, uint32(aSG)+uint32(_consts[25])))
	j7 = Fn8272(m, aSH)
	a = m.M
	if j7 == 0 {
		TH = fB
		goto fh
	}
	Ne = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ne
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j7
	ed = Fn8283(m, fB, b+52, -2147483647, Ne)
	a = m.M
	Nf = *(*int32)(unsafe.Add(a, uint32(j7)))
	if 1073741823 < Nf {
		goto fi
	}
	Ng = Nf + -1
	*(*int32)(unsafe.Add(a, uint32(j7))) = Ng
	if Ng != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, j7)
	a = m.M
fi:
	Nh = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < Nh {
		goto fj
	}
	Ni = Nh + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = Ni
	if Ni != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
fj:
	if ed == 0 {
		goto ff
	}
	aSI = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(aSI)+uint32(_consts[293])))
	aSJ = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	Nk = *(*int32)(unsafe.Add(a, uint32(aSJ)+72))
	if Nk == 0 {
		goto kF
	}
	aSK = m.T0[Nk].(func(*base.Module, int32, int32) int32)(m, ed, Nj)
	a = m.M
	fC = aSK
kG:
	if fC != 0 {
		goto kH
	}
	TF = ed
kI:
	TG = 0
	cH = b
	cI = am
	cJ = TG
	cK = TG
	cL = TF
	cM = 1555
	goto R
fh:
	dg = TH
	dh = 1555
	goto Q
kF:
	aSL = m.Env.PyObject_GetAttr(m, ed, Nj)
	a = m.M
	fC = aSL
	goto kG
kH:
	Nl = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < Nl {
		goto fk
	}
	Nm = Nl + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = Nm
	if Nm != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
fk:
	ia = m.Env.PySet_New(m, fC)
	a = m.M
	if ia == 0 {
		TH = fC
		goto fh
	}
	Nn = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < Nn {
		goto fl
	}
	No = Nn + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = No
	if No != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
fl:
	Np = m.G1
	aSM = *(*int32)(unsafe.Add(a, uint32(Np)+uint32(_consts[1])))
	aSN = *(*int32)(unsafe.Add(a, uint32(Np)+uint32(_consts[294])))
	aSO = m.Env.PyDict_SetItem(m, aSM, aSN, ia)
	a = m.M
	if !(0 <= aSO) {
		TF = ia
		goto kI
	}
	Nq = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < Nq {
		goto fm
	}
	Nr = Nq + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = Nr
	if Nr != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
fm:
	aSP = m.G1
	aSQ = *(*int32)(unsafe.Add(a, uint32(aSP)+uint32(_consts[294])))
	ee = Fn8272(m, aSQ)
	a = m.M
	if ee == 0 {
		goto fn
	}
	aSR = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(aSR)+uint32(_consts[295])))
	aSS = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	Nt = *(*int32)(unsafe.Add(a, uint32(aSS)+72))
	if Nt == 0 {
		goto kJ
	}
	aST = m.T0[Nt].(func(*base.Module, int32, int32) int32)(m, ee, Ns)
	a = m.M
	ib = aST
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
	aSU = m.Env.PyObject_GetAttr(m, ee, Ns)
	a = m.M
	ib = aSU
	goto kK
kL:
	Nu = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < Nu {
		goto fo
	}
	Nv = Nu + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = Nv
	if Nv != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
fo:
	Nw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Nw
	aSV = m.G1
	aSW = *(*int32)(unsafe.Add(a, uint32(aSV)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aSW
	mE = Fn8283(m, ib, b+52, -2147483647, Nw)
	a = m.M
	Nx = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < Nx {
		goto fp
	}
	Ny = Nx + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = Ny
	if Ny != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
fp:
	if mE == 0 {
		goto fn
	}
	Nz = *(*int32)(unsafe.Add(a, uint32(mE)))
	if 1073741823 < Nz {
		goto fq
	}
	NA = Nz + -1
	*(*int32)(unsafe.Add(a, uint32(mE))) = NA
	if NA != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, mE)
	a = m.M
fq:
	aSX = m.G1
	aSY = *(*int32)(unsafe.Add(a, uint32(aSX)+uint32(_consts[66])))
	ef = Fn8272(m, aSY)
	a = m.M
	if ef == 0 {
		x = 1559
		t = b
		y = 1
		goto b
	}
	aSZ = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(aSZ)+uint32(_consts[171])))
	aS0 = *(*int32)(unsafe.Add(a, uint32(ef)+4))
	NC = *(*int32)(unsafe.Add(a, uint32(aS0)+72))
	if NC == 0 {
		goto kM
	}
	aS1 = m.T0[NC].(func(*base.Module, int32, int32) int32)(m, ef, NB)
	a = m.M
	fD = aS1
kN:
	if fD != 0 {
		goto kO
	}
	ND = 0
	cH = b
	cI = am
	cJ = ND
	cK = ND
	cL = ef
	cM = 1559
	goto R
kM:
	aS2 = m.Env.PyObject_GetAttr(m, ef, NB)
	a = m.M
	fD = aS2
	goto kN
kO:
	NE = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < NE {
		goto fr
	}
	NF = NE + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = NF
	if NF != 0 {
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
	NT = ic
	NU = fD
	NV = ic
	NW = ic
	NX = ic
	NY = ic
	NZ = ic
kQ:
	N0 = 0
	A = N0
	B = NT
	C = NU
	D = NV
	E = NW
	F = N0
	G = NX
	H = 1559
	I = NY
	J = NZ
	goto c
kR:
	if ah == bv {
		goto fs
	}
	aS5 = m.G1
	aS6 = m.Env.PyDict_SetItemString(m, z, aS5+96495, bv)
	a = m.M
	if 0 <= aS6 {
		goto fs
	}
	N1 = 0
	aE = z
	aF = N1
	aG = ak
	aH = ah
	aI = N1
	aJ = bv
	aK = 1559
	goto q
kP:
	NG = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < NG {
		goto ft
	}
	NH = NG + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = NH
	if NH != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
ft:
	NI = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < NI {
		goto kS
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = NI + 1
kS:
	ah = Fn8275(m, bv)
	a = m.M
	if ah != 0 {
		goto kT
	}
	oN = 0
	NO = bv
	NP = oN
	NQ = oN
	NR = oN
kU:
	NS = 0
	NT = NS
	NU = NO
	NV = NS
	NW = NP
	NX = bv
	NY = NQ
	NZ = NR
	goto kQ
kT:
	NJ = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < NJ {
		goto fu
	}
	NK = NJ + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = NK
	if NK != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
fu:
	ak = Fn8279(m, 0, ah)
	a = m.M
	if ak == 0 {
		NL = 0
		m4 = NL
		m5 = ah
		m6 = NL
		m7 = bv
		m8 = 1559
		goto a1
	}
	oO = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[296])))
	aS3 = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[106])))
	aS4 = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[297])))
	z = Fn8277(m, ak, ah, NM, NM, 0, aS3, aS4)
	a = m.M
	if z != 0 {
		goto kR
	}
	NN = 0
	NO = ak
	NP = ah
	NQ = NN
	NR = NN
	goto kU
fs:
	N2 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < N2 {
		goto fv
	}
	N3 = N2 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = N3
	if N3 != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
fv:
	aS7 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aS8 = m.G16
	N4 = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(N4)+uint32(_consts[298])))
	N6 = *(*int32)(unsafe.Add(a, uint32(N4)+uint32(_consts[178])))
	if aS7 != aS8 {
		goto kV
	}
	aS9 = m.Env.PyDict_SetItem(m, z, N6, N5)
	a = m.M
	N7 = aS9
kW:
	if 0 <= N7 {
		goto kX
	}
	bK = z
	bL = ak
	bM = ah
	bN = 1573
	goto F
kV:
	aTa = m.Env.PyObject_SetItem(m, z, N6, N5)
	a = m.M
	N7 = aTa
	goto kW
kX:
	b0 = m.Env.PyDict_New(m)
	a = m.M
	if b0 != 0 {
		goto kY
	}
	et = 1575
S:
	TE = 0
	aL = z
	aM = TE
	aN = ak
	aO = ah
	aP = TE
	aQ = et
	goto s
kY:
	N8 = m.G1
	aTb = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[174])))
	aTc = *(*int32)(unsafe.Add(a, uint32(N8)+uint32(_consts[33])))
	aTd = m.Env.PyDict_SetItem(m, b0, aTb, aTc)
	a = m.M
	if aTd < 0 {
		goto al
	}
	N9 = m.G1
	aTe = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[110])))
	aTf = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[111])))
	aTg = m.Env.PyDict_SetItem(m, b0, aTe, aTf)
	a = m.M
	if aTg < 0 {
		goto al
	}
	Oa = m.G1
	aTh = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[190])))
	aTi = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[191])))
	aTj = m.Env.PyDict_SetItem(m, b0, aTh, aTi)
	a = m.M
	if aTj < 0 {
		goto al
	}
	j8 = m.G1
	oP = 0
	aTk = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[299])))
	aTl = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[106])))
	aTm = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[1])))
	aTn = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[300])))
	by = Fn8280(m, j8+885936, oP, aTk, oP, aTl, aTm, aTn)
	a = m.M
	if by == oP {
		goto al
	}
	aTo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	aTp = m.G1
	aTq = *(*int32)(unsafe.Add(a, uint32(aTp)+uint32(_consts[199])))
	Ob = m.Env.PyObject_CallObject(m, aTq, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+56)) = Ob
	if Ob != 0 {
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
	TD = 0
	aE = z
	aF = TD
	aG = ak
	aH = ah
	aI = TD
	aJ = b0
	aK = 1575
	goto q
kZ:
	aTr = m.G1
	aTs = *(*int32)(unsafe.Add(a, uint32(aTr)+uint32(_consts[46])))
	Oc = Fn8272(m, aTs)
	a = m.M
	if Oc == 0 {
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
	aTt = *(*int32)(unsafe.Add(a, uint32(by)+56))
	*(*int32)(unsafe.Add(a, uint32(aTt)+8)) = Oc
	aTu = m.G2
	*(*int32)(unsafe.Add(a, uint32(by)+72)) = aTu + 4456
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
	aTv = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aTw = m.G16
	aTx = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(aTx)+uint32(_consts[195])))
	if aTv != aTw {
		goto k0
	}
	aTy = m.Env.PyDict_SetItem(m, z, Od, by)
	a = m.M
	Oe = aTy
k1:
	if 0 <= Oe {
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
	aTz = m.Env.PyObject_SetItem(m, z, Od, by)
	a = m.M
	Oe = aTz
	goto k1
k2:
	Of = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Of {
		goto fw
	}
	Og = Of + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = Og
	if Og != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
fw:
	aTA = m.G1
	aTB = *(*int32)(unsafe.Add(a, uint32(aTA)+uint32(_consts[31])))
	cz = Fn8272(m, aTB)
	a = m.M
	if cz == 0 {
		et = 1588
		goto S
	}
	aTC = m.G18
	if cz == aTC {
		goto fx
	}
	aTD = m.G17
	if cz == aTD {
		goto fx
	}
	aTE = m.G5
	if cz != aTE {
		goto k3
	}
fx:
	aTF = m.G18
	Oi = base.B2i32(cz == aTF)
k4:
	Oj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < Oj {
		goto fy
	}
	Ok = Oj + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = Ok
	if Ok != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
fy:
	if Oi != 0 {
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
	Oh = m.Env.PyObject_IsTrue(m, cz)
	a = m.M
	if 0 <= Oh {
		Oi = Oh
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
	Ol = m.G1
	aTG = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[301])))
	aTH = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[302])))
	aTI = m.Env.PyDict_SetItem(m, c1, aTG, aTH)
	a = m.M
	if aTI < 0 {
		goto ba
	}
	Om = m.G1
	aTJ = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[190])))
	aTK = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[33])))
	aTL = m.Env.PyDict_SetItem(m, c1, aTJ, aTK)
	a = m.M
	if aTL < 0 {
		goto ba
	}
	ka = m.G1
	oQ = 0
	aTM = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[303])))
	aTN = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[106])))
	aTO = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[1])))
	aTP = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[304])))
	c2 = Fn8280(m, ka+885952, oQ, aTM, oQ, aTN, aTO, aTP)
	a = m.M
	if c2 == oQ {
		goto ba
	}
	aTQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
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
	aTR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aTS = m.G16
	aTT = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(aTT)+uint32(_consts[305])))
	if aTR != aTS {
		goto k7
	}
	aTU = m.Env.PyDict_SetItem(m, z, On, c2)
	a = m.M
	Oo = aTU
k8:
	if 0 <= Oo {
		goto k9
	}
	Op = 0
	aE = z
	aF = Op
	aG = ak
	aH = ah
	aI = Op
	aJ = c2
	aK = 1591
	goto q
k7:
	aTV = m.Env.PyObject_SetItem(m, z, On, c2)
	a = m.M
	Oo = aTV
	goto k8
k9:
	Oq = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < Oq {
		goto am
	}
	Or = Oq + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = Or
	if Or != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
	goto am
k6:
	Os = m.G1
	aTW = *(*int32)(unsafe.Add(a, uint32(Os)+uint32(_consts[306])))
	aTX = *(*int32)(unsafe.Add(a, uint32(Os)+uint32(_consts[202])))
	aTY = m.Env.PyDict_SetItem(m, cA, aTW, aTX)
	a = m.M
	if aTY < 0 {
		goto an
	}
	Ot = m.G1
	aTZ = *(*int32)(unsafe.Add(a, uint32(Ot)+uint32(_consts[307])))
	aT0 = *(*int32)(unsafe.Add(a, uint32(Ot)+uint32(_consts[302])))
	aT1 = m.Env.PyDict_SetItem(m, cA, aTZ, aT0)
	a = m.M
	if aT1 < 0 {
		goto an
	}
	Ou = m.G1
	aT2 = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[190])))
	aT3 = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[191])))
	aT4 = m.Env.PyDict_SetItem(m, cA, aT2, aT3)
	a = m.M
	if aT4 < 0 {
		goto an
	}
	kc = m.G1
	oR = 0
	aT5 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[308])))
	aT6 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[106])))
	aT7 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[1])))
	aT8 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[309])))
	c3 = Fn8280(m, kc+885968, oR, aT5, oR, aT6, aT7, aT8)
	a = m.M
	if c3 == oR {
		goto an
	}
	aT9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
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
	aUa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aUb = m.G16
	aUc = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(aUc)+uint32(_consts[310])))
	if aUa != aUb {
		goto la
	}
	aUd = m.Env.PyDict_SetItem(m, z, Ov, c3)
	a = m.M
	Ow = aUd
lb:
	if 0 <= Ow {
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
	TC = 0
	aE = z
	aF = TC
	aG = ak
	aH = ah
	aI = TC
	aJ = cA
	aK = 1600
	goto q
la:
	aUe = m.Env.PyObject_SetItem(m, z, Ov, c3)
	a = m.M
	Ow = aUe
	goto lb
lc:
	Ox = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < Ox {
		goto fz
	}
	Oy = Ox + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = Oy
	if Oy != 0 {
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
	Oz = m.G1
	aUf = *(*int32)(unsafe.Add(a, uint32(Oz)+uint32(_consts[190])))
	aUg = *(*int32)(unsafe.Add(a, uint32(Oz)+uint32(_consts[126])))
	aUh = m.Env.PyDict_SetItem(m, eg, aUf, aUg)
	a = m.M
	if aUh < 0 {
		goto fA
	}
	ke = m.G1
	oS = 0
	aUi = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[311])))
	aUj = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[106])))
	aUk = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[1])))
	aUl = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[312])))
	fE = Fn8280(m, ke+885984, oS, aUi, oS, aUj, aUk, aUl)
	a = m.M
	if fE == oS {
		goto fA
	}
	aUm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fE)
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
	OA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = OA
	aUn = m.G1
	aUo = *(*int32)(unsafe.Add(a, uint32(aUn)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fE
	fF = Fn8283(m, aUo, b+52, -2147483647, OA)
	a = m.M
	OB = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < OB {
		goto fB
	}
	OC = OB + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = OC
	if OC != 0 {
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
	aUp = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aUq = m.G16
	aUr = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(aUr)+uint32(_consts[236])))
	if aUp != aUq {
		goto le
	}
	aUs = m.Env.PyDict_SetItem(m, z, OD, fF)
	a = m.M
	OE = aUs
lf:
	if 0 <= OE {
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
	aUt = m.Env.PyObject_SetItem(m, z, OD, fF)
	a = m.M
	OE = aUt
	goto lf
lg:
	OF = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < OF {
		goto fC
	}
	OG = OF + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = OG
	if OG != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
fC:
	aUu = m.G1
	aUv = *(*int32)(unsafe.Add(a, uint32(aUu)+uint32(_consts[39])))
	fG = Fn8272(m, aUv)
	a = m.M
	if fG == 0 {
		et = 1625
		goto S
	}
	c4 = m.Env.PyDict_New(m)
	a = m.M
	if c4 == 0 {
		OH = 0
		aE = z
		aF = OH
		aG = ak
		aH = ah
		aI = OH
		aJ = fG
		aK = 1625
		goto q
	}
	aUw = m.G1
	aUx = *(*int32)(unsafe.Add(a, uint32(aUw)+uint32(_consts[237])))
	aUy = m.G5
	aUz = m.Env.PyDict_SetItem(m, c4, aUx, aUy)
	a = m.M
	if aUz < 0 {
		goto fD
	}
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 == 0 {
		goto fD
	}
	OI = m.G1
	aUA = *(*int32)(unsafe.Add(a, uint32(OI)+uint32(_consts[238])))
	aUB = *(*int32)(unsafe.Add(a, uint32(OI)+uint32(_consts[239])))
	aUC = m.Env.PyDict_SetItem(m, b8, aUA, aUB)
	a = m.M
	if aUC < 0 {
		goto ao
	}
	OJ = m.G1
	aUD = *(*int32)(unsafe.Add(a, uint32(OJ)+uint32(_consts[237])))
	aUE = *(*int32)(unsafe.Add(a, uint32(OJ)+uint32(_consts[240])))
	aUF = m.Env.PyDict_SetItem(m, b8, aUD, aUE)
	a = m.M
	if aUF < 0 {
		goto ao
	}
	OK = m.G1
	aUG = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[190])))
	aUH = *(*int32)(unsafe.Add(a, uint32(OK)+uint32(_consts[33])))
	aUI = m.Env.PyDict_SetItem(m, b8, aUG, aUH)
	a = m.M
	if aUI < 0 {
		goto ao
	}
	kg = m.G1
	oT = 0
	aUJ = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[313])))
	aUK = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[106])))
	aUL = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[1])))
	aUM = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[314])))
	eh = Fn8280(m, kg+886000, oT, aUJ, oT, aUK, aUL, aUM)
	a = m.M
	if eh == oT {
		goto ao
	}
	aUN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+68)) = c4
	OL = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < OL {
		goto lh
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = OL + 1
lh:
	*(*int32)(unsafe.Add(a, uint32(eh)+76)) = b8
	OM = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < OM {
		goto li
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = OM + 1
li:
	ON = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < ON {
		goto fE
	}
	OO = ON + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = OO
	if OO != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
fE:
	OP = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < OP {
		goto fF
	}
	OQ = OP + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = OQ
	if OQ != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
fF:
	OR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = OR
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eh
	fH = Fn8283(m, fG, b+52, -2147483647, OR)
	a = m.M
	OS = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < OS {
		goto fG
	}
	OT = OS + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = OT
	if OT != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
fG:
	OU = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < OU {
		goto fH
	}
	OV = OU + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = OV
	if OV != 0 {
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
	TB = 0
	bc = z
	bd = Tz
	be = c4
	bf = ak
	bg = TB
	bh = ah
	bi = TB
	bj = fG
	bk = TA
	goto B
fD:
	Tz = 0
	TA = 1625
	goto fI
ao:
	Tz = b8
	TA = 1625
	goto fI
lj:
	aUO = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aUP = m.G16
	aUQ = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(aUQ)+uint32(_consts[243])))
	if aUO != aUP {
		goto lk
	}
	aUR = m.Env.PyDict_SetItem(m, z, OW, fH)
	a = m.M
	OX = aUR
ll:
	if 0 <= OX {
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
	aUS = m.Env.PyObject_SetItem(m, z, OW, fH)
	a = m.M
	OX = aUS
	goto ll
lm:
	OY = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < OY {
		goto fJ
	}
	OZ = OY + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = OZ
	if OZ != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
fJ:
	aUT = m.G1
	aUU = *(*int32)(unsafe.Add(a, uint32(aUT)+uint32(_consts[39])))
	fI = Fn8272(m, aUU)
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
	aUV = m.G1
	aUW = *(*int32)(unsafe.Add(a, uint32(aUV)+uint32(_consts[238])))
	aUX = m.G52
	aUY = m.Env.PyDict_SetItem(m, c5, aUW, aUX)
	a = m.M
	if aUY < 0 {
		goto fK
	}
	cB = m.Env.PyDict_New(m)
	a = m.M
	if cB == 0 {
		goto fK
	}
	O0 = m.G1
	aUZ = *(*int32)(unsafe.Add(a, uint32(O0)+uint32(_consts[238])))
	aU0 = *(*int32)(unsafe.Add(a, uint32(O0)+uint32(_consts[244])))
	aU1 = m.Env.PyDict_SetItem(m, cB, aUZ, aU0)
	a = m.M
	if aU1 < 0 {
		goto be
	}
	O1 = m.G1
	aU2 = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[190])))
	aU3 = *(*int32)(unsafe.Add(a, uint32(O1)+uint32(_consts[33])))
	aU4 = m.Env.PyDict_SetItem(m, cB, aU2, aU3)
	a = m.M
	if aU4 < 0 {
		goto be
	}
	kh = m.G1
	oU = 0
	aU5 = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[313])))
	aU6 = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[106])))
	aU7 = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[1])))
	aU8 = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[315])))
	ei = Fn8280(m, kh+886016, oU, aU5, oU, aU6, aU7, aU8)
	a = m.M
	if ei == oU {
		goto be
	}
	aU9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ei)+68)) = c5
	O2 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < O2 {
		goto ln
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = O2 + 1
ln:
	*(*int32)(unsafe.Add(a, uint32(ei)+76)) = cB
	O3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < O3 {
		goto lo
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = O3 + 1
lo:
	O4 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < O4 {
		goto fL
	}
	O5 = O4 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = O5
	if O5 != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
fL:
	O6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < O6 {
		goto fM
	}
	O7 = O6 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = O7
	if O7 != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
fM:
	O8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O8
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ei
	fJ = Fn8283(m, fI, b+52, -2147483647, O8)
	a = m.M
	O9 = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < O9 {
		goto fN
	}
	Pa = O9 + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = Pa
	if Pa != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
fN:
	Pb = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < Pb {
		goto fO
	}
	Pc = Pb + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = Pc
	if Pc != 0 {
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
	i = Tx
	j = m0
	k = ak
	l = m0
	n = ah
	o = m0
	p = m0
	q = Ty
	r = fI
	s = c5
	goto a
fK:
	Tx = 0
	Ty = 1630
	goto fP
be:
	Tx = cB
	Ty = 1630
	goto fP
lp:
	aVa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aVb = m.G16
	aVc = m.G1
	Pd = *(*int32)(unsafe.Add(a, uint32(aVc)+uint32(_consts[243])))
	if aVa != aVb {
		goto lq
	}
	aVd = m.Env.PyDict_SetItem(m, z, Pd, fJ)
	a = m.M
	Pe = aVd
lr:
	if 0 <= Pe {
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
	aVe = m.Env.PyObject_SetItem(m, z, Pd, fJ)
	a = m.M
	Pe = aVe
	goto lr
ls:
	Pf = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < Pf {
		goto fQ
	}
	Pg = Pf + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = Pg
	if Pg != 0 {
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
	aVf = m.G1
	aVg = *(*int32)(unsafe.Add(a, uint32(aVf)+uint32(_consts[238])))
	aVh = m.G17
	aVi = m.Env.PyDict_SetItem(m, b9, aVg, aVh)
	a = m.M
	if aVi < 0 {
		goto bf
	}
	aVj = m.G1
	aVk = *(*int32)(unsafe.Add(a, uint32(aVj)+uint32(_consts[237])))
	aVl = m.G5
	aVm = m.Env.PyDict_SetItem(m, b9, aVk, aVl)
	a = m.M
	if aVm < 0 {
		goto bf
	}
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		goto bf
	}
	Ph = m.G1
	aVn = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[238])))
	aVo = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[157])))
	aVp = m.Env.PyDict_SetItem(m, ca, aVn, aVo)
	a = m.M
	if aVp < 0 {
		goto ap
	}
	Pi = m.G1
	aVq = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[237])))
	aVr = *(*int32)(unsafe.Add(a, uint32(Pi)+uint32(_consts[240])))
	aVs = m.Env.PyDict_SetItem(m, ca, aVq, aVr)
	a = m.M
	if aVs < 0 {
		goto ap
	}
	Pj = m.G1
	aVt = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[190])))
	aVu = *(*int32)(unsafe.Add(a, uint32(Pj)+uint32(_consts[33])))
	aVv = m.Env.PyDict_SetItem(m, ca, aVt, aVu)
	a = m.M
	if aVv < 0 {
		goto ap
	}
	ki = m.G1
	oV = 0
	aVw = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[313])))
	aVx = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[106])))
	aVy = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[1])))
	aVz = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[316])))
	cC = Fn8280(m, ki+886032, oV, aVw, oV, aVx, aVy, aVz)
	a = m.M
	if cC == oV {
		goto ap
	}
	aVA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+68)) = b9
	Pk = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Pk {
		goto lt
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = Pk + 1
lt:
	*(*int32)(unsafe.Add(a, uint32(cC)+76)) = ca
	Pl = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < Pl {
		goto lu
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = Pl + 1
lu:
	Pm = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Pm {
		goto fR
	}
	Pn = Pm + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = Pn
	if Pn != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
fR:
	Po = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < Po {
		goto fS
	}
	Pp = Po + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = Pp
	if Pp != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
fS:
	aVB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aVC = m.G16
	aVD = m.G1
	Pq = *(*int32)(unsafe.Add(a, uint32(aVD)+uint32(_consts[243])))
	if aVB != aVC {
		goto lv
	}
	aVE = m.Env.PyDict_SetItem(m, z, Pq, cC)
	a = m.M
	Pr = aVE
lw:
	if 0 <= Pr {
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
	aVF = m.Env.PyObject_SetItem(m, z, Pq, cC)
	a = m.M
	Pr = aVF
	goto lw
lx:
	Ps = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < Ps {
		goto fT
	}
	Pt = Ps + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = Pt
	if Pt != 0 {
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
	Pu = m.G1
	aVG = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[317])))
	aVH = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[33])))
	aVI = m.Env.PyDict_SetItem(m, c6, aVG, aVH)
	a = m.M
	if aVI < 0 {
		goto bg
	}
	Pv = m.G1
	aVJ = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[190])))
	aVK = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[157])))
	aVL = m.Env.PyDict_SetItem(m, c6, aVJ, aVK)
	a = m.M
	if aVL < 0 {
		goto bg
	}
	kj = m.G1
	oW = 0
	aVM = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[318])))
	aVN = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[106])))
	aVO = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[1])))
	aVP = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[319])))
	c7 = Fn8280(m, kj+886048, oW, aVM, oW, aVN, aVO, aVP)
	a = m.M
	if c7 == oW {
		goto bg
	}
	aVQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c7)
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
	aVR = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aVS = m.G16
	aVT = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(aVT)+uint32(_consts[320])))
	if aVR != aVS {
		goto ly
	}
	aVU = m.Env.PyDict_SetItem(m, z, Pw, c7)
	a = m.M
	Px = aVU
lz:
	if 0 <= Px {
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
	aVV = m.Env.PyObject_SetItem(m, z, Pw, c7)
	a = m.M
	Px = aVV
	goto lz
lA:
	Py = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Py {
		goto fU
	}
	Pz = Py + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = Pz
	if Pz != 0 {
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
	PA = m.G1
	aVW = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[190])))
	aVX = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[97])))
	aVY = m.Env.PyDict_SetItem(m, ej, aVW, aVX)
	a = m.M
	if aVY < 0 {
		goto fV
	}
	kl = m.G1
	oX = 0
	aVZ = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[321])))
	aV0 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[106])))
	aV1 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[1])))
	aV2 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[322])))
	c8 = Fn8280(m, kl+886064, oX, aVZ, oX, aV0, aV1, aV2)
	a = m.M
	if c8 == oX {
		goto fV
	}
	aV3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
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
	aV4 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aV5 = m.G16
	aV6 = m.G1
	PB = *(*int32)(unsafe.Add(a, uint32(aV6)+uint32(_consts[271])))
	if aV4 != aV5 {
		goto lB
	}
	aV7 = m.Env.PyDict_SetItem(m, z, PB, c8)
	a = m.M
	PC = aV7
lC:
	if 0 <= PC {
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
	aV8 = m.Env.PyObject_SetItem(m, z, PB, c8)
	a = m.M
	PC = aV8
	goto lC
lD:
	PD = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < PD {
		goto fW
	}
	PE = PD + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = PE
	if PE != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
fW:
	aV9 = m.G1
	aWa = *(*int32)(unsafe.Add(a, uint32(aV9)+uint32(_consts[296])))
	fK = Fn8278(m, ak, aWa, ah, z, 0)
	a = m.M
	if fK == 0 {
		et = 1559
		goto S
	}
	aWb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	PF = m.G1
	aWc = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[1])))
	aWd = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[296])))
	aWe = m.Env.PyDict_SetItem(m, aWc, aWd, fK)
	a = m.M
	if !(0 <= aWe) {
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
	PG = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < PG {
		goto fX
	}
	PH = PG + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = PH
	if PH != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
fX:
	PI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < PI {
		goto fY
	}
	PJ = PI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = PJ
	if PJ != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
fY:
	PK = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < PK {
		goto fZ
	}
	PL = PK + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = PL
	if PL != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
fZ:
	PM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < PM {
		goto f0
	}
	PN = PM + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = PN
	if PN != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
f0:
	aWf = m.G1
	aWg = *(*int32)(unsafe.Add(a, uint32(aWf)+uint32(_consts[39])))
	cD = Fn8272(m, aWg)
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
	PO = 0
	aWh = m.G1
	aWi = *(*int32)(unsafe.Add(a, uint32(aWh)+uint32(_consts[158])))
	aWj = m.G17
	aWk = m.Env.PyDict_SetItem(m, b1, aWi, aWj)
	a = m.M
	if aWk < PO {
		goto f2
	}
	bD = m.Env.PyDict_New(m)
	a = m.M
	if bD == 0 {
		goto f2
	}
	PP = 0
	PQ = m.G1
	aWl = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[174])))
	aWm = *(*int32)(unsafe.Add(a, uint32(PQ)+uint32(_consts[275])))
	aWn = m.Env.PyDict_SetItem(m, bD, aWl, aWm)
	a = m.M
	if PP <= aWn {
		goto lF
	}
	mI = 0
	bl = cD
	bm = mI
	bn = b1
	bo = mI
	bp = PP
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
	bp = PO
	bq = kT
	br = kT
	bs = 1670
	bt = kT
	goto C
lF:
	PR = m.G1
	aWo = *(*int32)(unsafe.Add(a, uint32(PR)+uint32(_consts[158])))
	aWp = *(*int32)(unsafe.Add(a, uint32(PR)+uint32(_consts[244])))
	aWq = m.Env.PyDict_SetItem(m, bD, aWo, aWp)
	a = m.M
	if aWq < 0 {
		goto f3
	}
	PS = m.G1
	aWr = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[190])))
	aWs = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[275])))
	aWt = m.Env.PyDict_SetItem(m, bD, aWr, aWs)
	a = m.M
	if aWt < 0 {
		goto f3
	}
	kn = m.G1
	PT = 0
	aWu = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[323])))
	aWv = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[106])))
	aWw = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[1])))
	aWx = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[324])))
	ek = Fn8280(m, kn+886080, PT, aWu, PT, aWv, aWw, aWx)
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
	aWy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+68)) = b1
	PU = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < PU {
		goto lH
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = PU + 1
lH:
	*(*int32)(unsafe.Add(a, uint32(ek)+76)) = bD
	PV = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < PV {
		goto lI
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = PV + 1
lI:
	PW = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < PW {
		goto f4
	}
	PX = PW + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = PX
	if PX != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
f4:
	PY = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < PY {
		goto f5
	}
	PZ = PY + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = PZ
	if PZ != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
f5:
	P0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ek
	ig = Fn8283(m, cD, b+52, -2147483647, P0)
	a = m.M
	P1 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < P1 {
		goto f6
	}
	P2 = P1 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = P2
	if P2 != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
f6:
	P3 = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < P3 {
		goto f7
	}
	P4 = P3 + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = P4
	if P4 != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
f7:
	if ig == 0 {
		goto f1
	}
	P5 = m.G1
	aWz = *(*int32)(unsafe.Add(a, uint32(P5)+uint32(_consts[1])))
	aWA = *(*int32)(unsafe.Add(a, uint32(P5)+uint32(_consts[323])))
	aWB = m.Env.PyDict_SetItem(m, aWz, aWA, ig)
	a = m.M
	if !(0 <= aWB) {
		dg = ig
		dh = 1670
		goto Q
	}
	P6 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < P6 {
		goto f8
	}
	P7 = P6 + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = P7
	if P7 != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
f8:
	aWC = m.G1
	aWD = *(*int32)(unsafe.Add(a, uint32(aWC)+uint32(_consts[39])))
	fL = Fn8272(m, aWD)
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
	aWE = m.G1
	aWF = *(*int32)(unsafe.Add(a, uint32(aWE)+uint32(_consts[158])))
	aWG = m.G17
	aWH = m.Env.PyDict_SetItem(m, c9, aWF, aWG)
	a = m.M
	if aWH < 0 {
		goto ga
	}
	cb = m.Env.PyDict_New(m)
	a = m.M
	if cb == 0 {
		goto ga
	}
	P8 = m.G1
	aWI = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[110])))
	aWJ = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[286])))
	aWK = m.Env.PyDict_SetItem(m, cb, aWI, aWJ)
	a = m.M
	if aWK < 0 {
		goto aq
	}
	P9 = m.G1
	aWL = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[158])))
	aWM = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[244])))
	aWN = m.Env.PyDict_SetItem(m, cb, aWL, aWM)
	a = m.M
	if aWN < 0 {
		goto aq
	}
	Qa = m.G1
	aWO = *(*int32)(unsafe.Add(a, uint32(Qa)+uint32(_consts[190])))
	aWP = *(*int32)(unsafe.Add(a, uint32(Qa)+uint32(_consts[275])))
	aWQ = m.Env.PyDict_SetItem(m, cb, aWO, aWP)
	a = m.M
	if aWQ < 0 {
		goto aq
	}
	kp = m.G1
	oY = 0
	aWR = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[323])))
	aWS = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[106])))
	aWT = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[1])))
	aWU = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[325])))
	el = Fn8280(m, kp+886096, oY, aWR, oY, aWS, aWT, aWU)
	a = m.M
	if el == oY {
		goto aq
	}
	aWV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, el)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(el)+68)) = c9
	Qb = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < Qb {
		goto lK
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = Qb + 1
lK:
	*(*int32)(unsafe.Add(a, uint32(el)+76)) = cb
	Qc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Qc {
		goto lL
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = Qc + 1
lL:
	Qd = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < Qd {
		goto gb
	}
	Qe = Qd + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = Qe
	if Qe != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
gb:
	Qf = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < Qf {
		goto gc
	}
	Qg = Qf + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = Qg
	if Qg != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
gc:
	Qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Qh
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = el
	ih = Fn8283(m, fL, b+52, -2147483647, Qh)
	a = m.M
	Qi = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < Qi {
		goto gd
	}
	Qj = Qi + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = Qj
	if Qj != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
gd:
	Qk = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < Qk {
		goto ge
	}
	Ql = Qk + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = Ql
	if Ql != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
ge:
	if ih == 0 {
		goto f9
	}
	Qm = m.G1
	aWW = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[1])))
	aWX = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[323])))
	aWY = m.Env.PyDict_SetItem(m, aWW, aWX, ih)
	a = m.M
	if 0 <= aWY {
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
	I = Tv
	J = Tw
	goto c
ga:
	Tu = 0
	Tv = Tu
	Tw = Tu
	goto gf
aq:
	Tv = cb
	Tw = 0
	goto gf
lM:
	Qn = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < Qn {
		goto gg
	}
	Qo = Qn + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = Qo
	if Qo != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
gg:
	aWZ = m.G1
	aW0 = *(*int32)(unsafe.Add(a, uint32(aWZ)+uint32(_consts[39])))
	da = Fn8272(m, aW0)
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
	aW1 = m.G1
	aW2 = *(*int32)(unsafe.Add(a, uint32(aW1)+uint32(_consts[158])))
	aW3 = m.G17
	aW4 = m.Env.PyDict_SetItem(m, cc, aW2, aW3)
	a = m.M
	if aW4 < 0 {
		goto gi
	}
	cd = m.Env.PyDict_New(m)
	a = m.M
	if cd == 0 {
		goto gi
	}
	Qp = m.G1
	aW5 = *(*int32)(unsafe.Add(a, uint32(Qp)+uint32(_consts[158])))
	aW6 = *(*int32)(unsafe.Add(a, uint32(Qp)+uint32(_consts[244])))
	aW7 = m.Env.PyDict_SetItem(m, cd, aW5, aW6)
	a = m.M
	if aW7 < 0 {
		goto gj
	}
	Qq = m.G1
	aW8 = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[190])))
	aW9 = *(*int32)(unsafe.Add(a, uint32(Qq)+uint32(_consts[33])))
	aXa = m.Env.PyDict_SetItem(m, cd, aW8, aW9)
	a = m.M
	if aXa < 0 {
		goto gj
	}
	kq = m.G1
	Qr = 0
	aXb = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[323])))
	aXc = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[106])))
	aXd = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[1])))
	aXe = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[326])))
	em = Fn8280(m, kq+886112, Qr, aXb, Qr, aXc, aXd, aXe)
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
	aXf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em)+68)) = cc
	Qs = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Qs {
		goto lP
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = Qs + 1
lP:
	*(*int32)(unsafe.Add(a, uint32(em)+76)) = cd
	Qt = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Qt {
		goto lQ
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = Qt + 1
lQ:
	Qu = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Qu {
		goto gk
	}
	Qv = Qu + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Qv
	if Qv != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
gk:
	Qw = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Qw {
		goto gl
	}
	Qx = Qw + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Qx
	if Qx != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
gl:
	Qy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Qy
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = em
	ii = Fn8283(m, da, b+52, -2147483647, Qy)
	a = m.M
	Qz = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < Qz {
		goto gm
	}
	QA = Qz + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = QA
	if QA != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
gm:
	QB = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < QB {
		goto gn
	}
	QC = QB + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = QC
	if QC != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
gn:
	if ii == 0 {
		goto gh
	}
	QD = m.G1
	aXg = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[1])))
	aXh = *(*int32)(unsafe.Add(a, uint32(QD)+uint32(_consts[323])))
	aXi = m.Env.PyDict_SetItem(m, aXg, aXh, ii)
	a = m.M
	if !(0 <= aXi) {
		dg = ii
		dh = 1682
		goto Q
	}
	QE = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < QE {
		goto gp
	}
	QF = QE + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = QF
	if QF != 0 {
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
	QG = m.G1
	aXj = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[174])))
	aXk = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[33])))
	aXl = m.Env.PyDict_SetItem(m, b2, aXj, aXk)
	a = m.M
	if aXl < 0 {
		goto ab
	}
	QH = m.G1
	aXm = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[110])))
	aXn = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[111])))
	aXo = m.Env.PyDict_SetItem(m, b2, aXm, aXn)
	a = m.M
	if aXo < 0 {
		goto ab
	}
	QI = m.G1
	aXp = *(*int32)(unsafe.Add(a, uint32(QI)+uint32(_consts[158])))
	aXq = *(*int32)(unsafe.Add(a, uint32(QI)+uint32(_consts[244])))
	aXr = m.Env.PyDict_SetItem(m, b2, aXp, aXq)
	a = m.M
	if aXr < 0 {
		goto ab
	}
	QJ = m.G1
	aXs = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[190])))
	aXt = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[33])))
	aXu = m.Env.PyDict_SetItem(m, b2, aXs, aXt)
	a = m.M
	if aXu < 0 {
		goto ab
	}
	ks = m.G1
	oZ = 0
	aXv = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[323])))
	aXw = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[106])))
	aXx = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[1])))
	aXy = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[327])))
	b3 = Fn8280(m, ks+886128, oZ, aXv, oZ, aXw, aXx, aXy)
	a = m.M
	if b3 == oZ {
		goto ab
	}
	aXz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	aXA = m.G1
	aXB = *(*int32)(unsafe.Add(a, uint32(aXA)+uint32(_consts[199])))
	QK = m.Env.PyObject_CallObject(m, aXB, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+56)) = QK
	if QK != 0 {
		goto lR
	}
	QM = 1687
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
	f9 = QM
	goto ad
ab:
	dg = b2
	dh = 1687
	goto Q
lT:
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = b2
	aXE = *(*int32)(unsafe.Add(a, uint32(b3)+56))
	*(*int32)(unsafe.Add(a, uint32(aXE)+8)) = QL
	aXF = m.G2
	*(*int32)(unsafe.Add(a, uint32(b3)+72)) = aXF + 4457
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
	QN = m.G1
	aXG = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[1])))
	aXH = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[323])))
	aXI = m.Env.PyDict_SetItem(m, aXG, aXH, b3)
	a = m.M
	if 0 <= aXI {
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
	aXC = m.G1
	aXD = *(*int32)(unsafe.Add(a, uint32(aXC)+uint32(_consts[46])))
	QL = Fn8272(m, aXD)
	a = m.M
	if QL != 0 {
		goto lT
	}
	QM = 1688
	goto lS
lU:
	QO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < QO {
		goto gq
	}
	QP = QO + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = QP
	if QP != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
gq:
	QQ = 0
	mM = m.G1
	aXJ = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[4])))
	QR = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[328])))
	aXK = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[106])))
	aXL = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[329])))
	al = Fn8277(m, QQ, aXJ, QR, QR, QQ, aXK, aXL)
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
	QS = m.G1
	aXM = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[330])))
	aXN = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[331])))
	aXO = m.Env.PyDict_SetItem(m, aX, aXM, aXN)
	a = m.M
	if aXO < 0 {
		goto E
	}
	QT = m.G1
	aXP = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[332])))
	aXQ = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[333])))
	aXR = m.Env.PyDict_SetItem(m, aX, aXP, aXQ)
	a = m.M
	if aXR < 0 {
		goto E
	}
	QU = m.G1
	aXS = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[334])))
	aXT = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[33])))
	aXU = m.Env.PyDict_SetItem(m, aX, aXS, aXT)
	a = m.M
	if aXU < 0 {
		goto E
	}
	QV = m.G1
	aXV = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[112])))
	aXW = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[113])))
	aXX = m.Env.PyDict_SetItem(m, aX, aXV, aXW)
	a = m.M
	if aXX < 0 {
		goto E
	}
	QW = m.G1
	aXY = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[114])))
	aXZ = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[115])))
	aX0 = m.Env.PyDict_SetItem(m, aX, aXY, aXZ)
	a = m.M
	if aX0 < 0 {
		goto E
	}
	QX = m.G1
	aX1 = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[127])))
	aX2 = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[128])))
	aX3 = m.Env.PyDict_SetItem(m, aX, aX1, aX2)
	a = m.M
	if aX3 < 0 {
		goto E
	}
	QY = m.G1
	aX4 = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[119])))
	aX5 = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[113])))
	aX6 = m.Env.PyDict_SetItem(m, aX, aX4, aX5)
	a = m.M
	if aX6 < 0 {
		goto E
	}
	QZ = m.G1
	aX7 = *(*int32)(unsafe.Add(a, uint32(QZ)+uint32(_consts[120])))
	aX8 = *(*int32)(unsafe.Add(a, uint32(QZ)+uint32(_consts[335])))
	aX9 = m.Env.PyDict_SetItem(m, aX, aX7, aX8)
	a = m.M
	if aX9 < 0 {
		goto E
	}
	Q0 = m.G1
	aYa = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[122])))
	aYb = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[113])))
	aYc = m.Env.PyDict_SetItem(m, aX, aYa, aYb)
	a = m.M
	if aYc < 0 {
		goto E
	}
	Q1 = m.G1
	aYd = *(*int32)(unsafe.Add(a, uint32(Q1)+uint32(_consts[52])))
	aYe = *(*int32)(unsafe.Add(a, uint32(Q1)+uint32(_consts[151])))
	aYf = m.Env.PyDict_SetItem(m, aX, aYd, aYe)
	a = m.M
	if aYf < 0 {
		goto E
	}
	Q2 = m.G1
	aYg = *(*int32)(unsafe.Add(a, uint32(Q2)+uint32(_consts[123])))
	aYh = *(*int32)(unsafe.Add(a, uint32(Q2)+uint32(_consts[124])))
	aYi = m.Env.PyDict_SetItem(m, aX, aYg, aYh)
	a = m.M
	if aYi < 0 {
		goto E
	}
	Q3 = m.G1
	aYj = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[152])))
	aYk = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[153])))
	aYl = m.Env.PyDict_SetItem(m, aX, aYj, aYk)
	a = m.M
	if aYl < 0 {
		goto E
	}
	Q4 = m.G1
	aYm = *(*int32)(unsafe.Add(a, uint32(Q4)+uint32(_consts[156])))
	aYn = *(*int32)(unsafe.Add(a, uint32(Q4)+uint32(_consts[157])))
	aYo = m.Env.PyDict_SetItem(m, aX, aYm, aYn)
	a = m.M
	if aYo < 0 {
		goto E
	}
	aYp = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aYq = m.G16
	aYr = m.G1
	Q5 = *(*int32)(unsafe.Add(a, uint32(aYr)+uint32(_consts[163])))
	if aYp != aYq {
		goto lV
	}
	aYs = m.Env.PyDict_SetItem(m, al, Q5, aX)
	a = m.M
	Q6 = aYs
lW:
	if Q6 < 0 {
		goto E
	}
	Q7 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < Q7 {
		goto gs
	}
	Q8 = Q7 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = Q8
	if Q8 != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
gs:
	aYu = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aYv = m.G16
	Q9 = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(Q9)+uint32(_consts[336])))
	Rb = *(*int32)(unsafe.Add(a, uint32(Q9)+uint32(_consts[330])))
	if aYu != aYv {
		goto lX
	}
	aYw = m.Env.PyDict_SetItem(m, al, Rb, Ra)
	a = m.M
	Rc = aYw
lY:
	if 0 <= Rc {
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
	aYt = m.Env.PyObject_SetItem(m, al, Q5, aX)
	a = m.M
	Q6 = aYt
	goto lW
lX:
	aYx = m.Env.PyObject_SetItem(m, al, Rb, Ra)
	a = m.M
	Rc = aYx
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
	Rd = m.G1
	aYy = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[190])))
	aYz = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[48])))
	aYA = m.Env.PyDict_SetItem(m, en, aYy, aYz)
	a = m.M
	if aYA < 0 {
		goto gt
	}
	ku = m.G1
	o0 = 0
	aYB = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[337])))
	aYC = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[106])))
	aYD = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[1])))
	aYE = *(*int32)(unsafe.Add(a, uint32(ku)+uint32(_consts[338])))
	db = Fn8280(m, ku+886144, o0, aYB, o0, aYC, aYD, aYE)
	a = m.M
	if db == o0 {
		goto gt
	}
	aYF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, db)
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
	aYG = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aYH = m.G16
	aYI = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(aYI)+uint32(_consts[339])))
	if aYG != aYH {
		goto l0
	}
	aYJ = m.Env.PyDict_SetItem(m, al, Re, db)
	a = m.M
	Rf = aYJ
l1:
	Rg = 0
	if Rg <= Rf {
		goto l2
	}
	ij = 0
	A = ij
	B = al
	C = db
	D = ij
	E = Rg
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
	aYK = m.Env.PyObject_SetItem(m, al, Re, db)
	a = m.M
	Rf = aYK
	goto l1
l2:
	Rh = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < Rh {
		goto gu
	}
	Ri = Rh + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = Ri
	if Ri != 0 {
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
	Rj = m.G1
	aYL = *(*int32)(unsafe.Add(a, uint32(Rj)+uint32(_consts[190])))
	aYM = *(*int32)(unsafe.Add(a, uint32(Rj)+uint32(_consts[113])))
	aYN = m.Env.PyDict_SetItem(m, eo, aYL, aYM)
	a = m.M
	if aYN < 0 {
		goto gw
	}
	kw = m.G1
	o1 = 0
	aYO = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[340])))
	aYP = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[106])))
	aYQ = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[1])))
	aYR = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[341])))
	fM = Fn8280(m, kw+886160, o1, aYO, o1, aYP, aYQ, aYR)
	a = m.M
	if fM == o1 {
		goto gw
	}
	aYS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fM)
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
	Rk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Rk
	aYT = m.G1
	aYU = *(*int32)(unsafe.Add(a, uint32(aYT)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fM
	fN = Fn8283(m, aYU, b+52, -2147483647, Rk)
	a = m.M
	Rl = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < Rl {
		goto gx
	}
	Rm = Rl + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = Rm
	if Rm != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
gx:
	if fN == 0 {
		goto gv
	}
	aYV = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aYW = m.G16
	aYX = m.G1
	Rn = *(*int32)(unsafe.Add(a, uint32(aYX)+uint32(_consts[233])))
	if aYV != aYW {
		goto l3
	}
	aYY = m.Env.PyDict_SetItem(m, al, Rn, fN)
	a = m.M
	Ro = aYY
l4:
	Rp = 0
	if Rp <= Ro {
		goto l5
	}
	ik = 0
	A = ik
	B = al
	C = fN
	D = ik
	E = Rp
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
	bS = Tr
	bT = Ts
	bU = Tt
	bV = 1778
	goto M
gv:
	pc = 0
	Tr = pc
	Ts = pc
	Tt = pc
	goto gy
gw:
	Tq = 0
	Tr = Tq
	Ts = eo
	Tt = Tq
	goto gy
l3:
	aYZ = m.Env.PyObject_SetItem(m, al, Rn, fN)
	a = m.M
	Ro = aYZ
	goto l4
l5:
	Rq = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < Rq {
		goto gz
	}
	Rr = Rq + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = Rr
	if Rr != 0 {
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
	Rs = m.G1
	aY0 = *(*int32)(unsafe.Add(a, uint32(Rs)+uint32(_consts[342])))
	aY1 = *(*int32)(unsafe.Add(a, uint32(Rs)+uint32(_consts[75])))
	aY2 = m.Env.PyDict_SetItem(m, cE, aY0, aY1)
	a = m.M
	if aY2 < 0 {
		goto ar
	}
	Rt = m.G1
	aY3 = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[307])))
	aY4 = *(*int32)(unsafe.Add(a, uint32(Rt)+uint32(_consts[302])))
	aY5 = m.Env.PyDict_SetItem(m, cE, aY3, aY4)
	a = m.M
	if aY5 < 0 {
		goto ar
	}
	Ru = m.G1
	aY6 = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[190])))
	aY7 = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[191])))
	aY8 = m.Env.PyDict_SetItem(m, cE, aY6, aY7)
	a = m.M
	if aY8 < 0 {
		goto ar
	}
	ky = m.G1
	o2 = 0
	aY9 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[343])))
	aZa = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[106])))
	aZb = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[1])))
	aZc = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[344])))
	dc = Fn8280(m, ky+886176, o2, aY9, o2, aZa, aZb, aZc)
	a = m.M
	if dc == o2 {
		goto ar
	}
	aZd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dc)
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
	aZe = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aZf = m.G16
	aZg = m.G1
	Rv = *(*int32)(unsafe.Add(a, uint32(aZg)+uint32(_consts[345])))
	if aZe != aZf {
		goto l6
	}
	aZh = m.Env.PyDict_SetItem(m, al, Rv, dc)
	a = m.M
	Rw = aZh
l7:
	Rx = 0
	if Rx <= Rw {
		goto l8
	}
	mQ = 0
	eA = b
	eB = am
	eC = mQ
	eD = al
	eE = mQ
	eF = Rx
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
	aZi = m.Env.PyObject_SetItem(m, al, Rv, dc)
	a = m.M
	Rw = aZi
	goto l7
l8:
	Ry = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < Ry {
		goto gA
	}
	Rz = Ry + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = Rz
	if Rz != 0 {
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
	RA = m.G1
	aZj = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[346])))
	aZk = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[347])))
	aZl = m.Env.PyDict_SetItem(m, cF, aZj, aZk)
	a = m.M
	if aZl < 0 {
		goto as
	}
	RB = m.G1
	aZm = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[307])))
	aZn = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[302])))
	aZo = m.Env.PyDict_SetItem(m, cF, aZm, aZn)
	a = m.M
	if aZo < 0 {
		goto as
	}
	RC = m.G1
	aZp = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[190])))
	aZq = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[191])))
	aZr = m.Env.PyDict_SetItem(m, cF, aZp, aZq)
	a = m.M
	if aZr < 0 {
		goto as
	}
	kA = m.G1
	o3 = 0
	aZs = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[348])))
	aZt = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[106])))
	aZu = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[1])))
	aZv = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[349])))
	dd = Fn8280(m, kA+886192, o3, aZs, o3, aZt, aZu, aZv)
	a = m.M
	if dd == o3 {
		goto as
	}
	aZw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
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
	aZx = *(*int32)(unsafe.Add(a, uint32(al)+4))
	aZy = m.G16
	aZz = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(aZz)+uint32(_consts[350])))
	if aZx != aZy {
		goto l9
	}
	aZA = m.Env.PyDict_SetItem(m, al, RD, dd)
	a = m.M
	RE = aZA
ma:
	RF = 0
	if RF <= RE {
		goto mb
	}
	il = 0
	A = il
	B = al
	C = dd
	D = il
	E = RF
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
	aZB = m.Env.PyObject_SetItem(m, al, RD, dd)
	a = m.M
	RE = aZB
	goto ma
mb:
	RG = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < RG {
		goto gB
	}
	RH = RG + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = RH
	if RH != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
gB:
	RI = m.G1
	aZC = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[4])))
	aZD = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[328])))
	aZE = m.G8
	RJ = 0
	cG = Fn8278(m, aZE, aZD, aZC, al, RJ)
	a = m.M
	if cG == RJ {
		goto gr
	}
	aZF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	o4 = 1725
	aZG = m.G1
	aZH = *(*int32)(unsafe.Add(a, uint32(aZG)+uint32(_consts[17])))
	ep = Fn8272(m, aZH)
	a = m.M
	if ep == 0 {
		goto gC
	}
	aZI = m.G1
	RK = *(*int32)(unsafe.Add(a, uint32(aZI)+uint32(_consts[351])))
	aZJ = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	RL = *(*int32)(unsafe.Add(a, uint32(aZJ)+72))
	if RL == 0 {
		goto mc
	}
	aZK = m.T0[RL].(func(*base.Module, int32, int32) int32)(m, ep, RK)
	a = m.M
	fO = aZK
md:
	if fO != 0 {
		goto me
	}
	mS = 0
	UU = al
	UV = cG
	UW = mS
	UX = mS
	UY = ep
	UZ = o4
	U0 = mS
	U1 = mS
	goto hJ
gC:
	pb = 0
	UN = al
	UO = cG
	UP = pb
	UQ = o4
	UR = pb
	US = pb
	goto hI
mc:
	aZL = m.Env.PyObject_GetAttr(m, ep, RK)
	a = m.M
	fO = aZL
	goto md
me:
	RM = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < RM {
		goto gD
	}
	RN = RM + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = RN
	if RN != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
gD:
	aZM = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZM
	RO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = RO
	aZN = m.G1
	fP = *(*int32)(unsafe.Add(a, uint32(aZN)+uint32(_consts[352])))
	if fP != 0 {
		goto mf
	}
	RU = fO
mg:
	kD = 0
	A = RU
	B = al
	C = cG
	D = kD
	E = kD
	F = kD
	G = kD
	H = o4
	I = kD
	J = RO
	goto c
mh:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cG
	RV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = RV
	im = Fn8283(m, kC, b+52, -2147483647, RV)
	a = m.M
	RW = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < RW {
		goto gE
	}
	RX = RW + -1
	*(*int32)(unsafe.Add(a, uint32(kC))) = RX
	if RX != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, kC)
	a = m.M
gE:
	if im == 0 {
		goto gC
	}
	RY = 0
	RZ = m.G1
	aZO = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[1])))
	aZP = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[328])))
	aZQ = m.Env.PyDict_SetItem(m, aZO, aZP, im)
	a = m.M
	if RY <= aZQ {
		goto mi
	}
	kE = 0
	A = kE
	B = al
	C = cG
	D = kE
	E = RY
	F = kE
	G = kE
	H = 1726
	I = im
	J = kE
	goto c
mf:
	RP = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < RP {
		goto mj
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = RP + 1
mj:
	kC = m.Env.PyObject_Vectorcall(m, fO, b+52, int32(-2147483648), fP)
	a = m.M
	RQ = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < RQ {
		goto gF
	}
	RR = RQ + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = RR
	if RR != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
gF:
	RS = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < RS {
		goto gG
	}
	RT = RS + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = RT
	if RT != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
gG:
	if kC != 0 {
		goto mh
	}
	RU = 0
	goto mg
mi:
	R0 = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < R0 {
		goto gH
	}
	R1 = R0 + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = R1
	if R1 != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
gH:
	R2 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < R2 {
		goto gI
	}
	R3 = R2 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = R3
	if R3 != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
gI:
	R4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < R4 {
		goto gJ
	}
	R5 = R4 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = R5
	if R5 != 0 {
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
	R6 = m.G1
	aZR = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[353])))
	aZS = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[354])))
	aZT = m.Env.PyDict_SetItem(m, de, aZR, aZS)
	a = m.M
	if aZT < 0 {
		goto bo
	}
	R7 = m.G1
	aZU = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[190])))
	aZV = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[157])))
	aZW = m.Env.PyDict_SetItem(m, de, aZU, aZV)
	a = m.M
	if aZW < 0 {
		goto bo
	}
	kF = m.G1
	o5 = 0
	aZX = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[355])))
	aZY = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[106])))
	aZZ = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[1])))
	aZ0 = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[356])))
	eq = Fn8280(m, kF+886208, o5, aZX, o5, aZY, aZZ, aZ0)
	a = m.M
	if eq == o5 {
		goto bo
	}
	aZ1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eq)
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
	R8 = 0
	R9 = m.G1
	aZ2 = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[1])))
	aZ3 = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[355])))
	aZ4 = m.Env.PyDict_SetItem(m, aZ2, aZ3, eq)
	a = m.M
	if R8 <= aZ4 {
		goto mk
	}
	fQ = 0
	A = fQ
	B = fQ
	C = eq
	D = fQ
	E = R8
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
	Sa = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < Sa {
		goto gK
	}
	Sb = Sa + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = Sb
	if Sb != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
gK:
	Sc = 1841
	aZ5 = m.G1
	aZ6 = *(*int32)(unsafe.Add(a, uint32(aZ5)+uint32(_consts[37])))
	kH = Fn8272(m, aZ6)
	a = m.M
	if kH == 0 {
		x = Sc
		t = b
		y = 1
		goto b
	}
	Sd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Sd
	aZ7 = m.G1
	aZ8 = *(*int32)(unsafe.Add(a, uint32(aZ7)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ8
	in = Fn8283(m, kH, b+52, -2147483647, Sd)
	a = m.M
	Se = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < Se {
		goto gL
	}
	Sf = Se + -1
	*(*int32)(unsafe.Add(a, uint32(kH))) = Sf
	if Sf != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, kH)
	a = m.M
gL:
	if in == 0 {
		x = Sc
		t = b
		y = 1
		goto b
	}
	Sg = 0
	Sh = m.G1
	aZ9 = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[1])))
	a0a = *(*int32)(unsafe.Add(a, uint32(Sh)+uint32(_consts[357])))
	a0b = m.Env.PyDict_SetItem(m, aZ9, a0a, in)
	a = m.M
	if !(Sg <= a0b) {
		fR = 0
		A = fR
		B = fR
		C = in
		D = fR
		E = Sg
		F = fR
		G = fR
		H = 1841
		I = fR
		J = fR
		goto c
	}
	Si = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < Si {
		goto gM
	}
	Sj = Si + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = Sj
	if Sj != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
gM:
	a0c = m.G1
	a0d = *(*int32)(unsafe.Add(a, uint32(a0c)+uint32(_consts[39])))
	io = Fn8272(m, a0d)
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
	Tn = o6
	To = o6
	Tp = o6
mm:
	bO = b
	bP = am
	bQ = 0
	bR = io
	bS = Tn
	bT = To
	bU = Tp
	bV = 1844
	goto M
gN:
	x = 1844
	t = b
	y = 1
	goto b
ml:
	Sk = m.G1
	a0e = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[358])))
	a0f = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[357])))
	a0g = m.Env.PyDict_SetItem(m, df, a0e, a0f)
	a = m.M
	if a0g < 0 {
		goto bq
	}
	Sl = m.G1
	a0h = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[190])))
	a0i = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[357])))
	a0j = m.Env.PyDict_SetItem(m, df, a0h, a0i)
	a = m.M
	if a0j < 0 {
		goto bq
	}
	kI = m.G1
	o7 = 0
	a0k = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[359])))
	a0l = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[106])))
	a0m = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[1])))
	a0n = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[360])))
	fS = Fn8280(m, kI+886224, o7, a0k, o7, a0l, a0m, a0n)
	a = m.M
	if fS == o7 {
		goto bq
	}
	a0o = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fS)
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
	Sm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Sm
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fS
	ip = Fn8283(m, io, b+52, -2147483647, Sm)
	a = m.M
	Sn = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < Sn {
		goto gO
	}
	So = Sn + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = So
	if So != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
gO:
	Sp = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < Sp {
		goto gP
	}
	Sq = Sp + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = Sq
	if Sq != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
gP:
	if ip == 0 {
		goto gN
	}
	Sr = 0
	Ss = m.G1
	a0p = *(*int32)(unsafe.Add(a, uint32(Ss)+uint32(_consts[1])))
	a0q = *(*int32)(unsafe.Add(a, uint32(Ss)+uint32(_consts[359])))
	a0r = m.Env.PyDict_SetItem(m, a0p, a0q, ip)
	a = m.M
	if Sr <= a0r {
		goto mn
	}
	fT = 0
	A = fT
	B = fT
	C = ip
	D = fT
	E = Sr
	F = fT
	G = fT
	H = 1844
	I = fT
	J = fT
	goto c
bq:
	Tm = 0
	Tn = Tm
	To = df
	Tp = Tm
	goto mm
mn:
	St = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < St {
		goto gQ
	}
	Su = St + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = Su
	if Su != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
gQ:
	a0s = m.G1
	a0t = *(*int32)(unsafe.Add(a, uint32(a0s)+uint32(_consts[39])))
	er = Fn8272(m, a0t)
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
	Sv = m.G1
	a0u = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[112])))
	a0v = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[113])))
	a0w = m.Env.PyDict_SetItem(m, aY, a0u, a0v)
	a = m.M
	if a0w < 0 {
		goto H
	}
	Sw = m.G1
	a0x = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[114])))
	a0y = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[115])))
	a0z = m.Env.PyDict_SetItem(m, aY, a0x, a0y)
	a = m.M
	if a0z < 0 {
		goto H
	}
	Sx = m.G1
	a0A = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[127])))
	a0B = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[128])))
	a0C = m.Env.PyDict_SetItem(m, aY, a0A, a0B)
	a = m.M
	if a0C < 0 {
		goto H
	}
	Sy = m.G1
	a0D = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[119])))
	a0E = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[113])))
	a0F = m.Env.PyDict_SetItem(m, aY, a0D, a0E)
	a = m.M
	if a0F < 0 {
		goto H
	}
	Sz = m.G1
	a0G = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[120])))
	a0H = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[335])))
	a0I = m.Env.PyDict_SetItem(m, aY, a0G, a0H)
	a = m.M
	if a0I < 0 {
		goto H
	}
	SA = m.G1
	a0J = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[122])))
	a0K = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[113])))
	a0L = m.Env.PyDict_SetItem(m, aY, a0J, a0K)
	a = m.M
	if a0L < 0 {
		goto H
	}
	SB = m.G1
	a0M = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[52])))
	a0N = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[151])))
	a0O = m.Env.PyDict_SetItem(m, aY, a0M, a0N)
	a = m.M
	if a0O < 0 {
		goto H
	}
	SC = m.G1
	a0P = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[123])))
	a0Q = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[124])))
	a0R = m.Env.PyDict_SetItem(m, aY, a0P, a0Q)
	a = m.M
	if a0R < 0 {
		goto H
	}
	SD = m.G1
	a0S = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[152])))
	a0T = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[153])))
	a0U = m.Env.PyDict_SetItem(m, aY, a0S, a0T)
	a = m.M
	if a0U < 0 {
		goto H
	}
	SE = m.G1
	a0V = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[156])))
	a0W = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[157])))
	a0X = m.Env.PyDict_SetItem(m, aY, a0V, a0W)
	a = m.M
	if a0X < 0 {
		goto H
	}
	SF = m.G1
	a0Y = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[334])))
	a0Z = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[33])))
	a00 = m.Env.PyDict_SetItem(m, aY, a0Y, a0Z)
	a = m.M
	if a00 < 0 {
		goto H
	}
	SG = m.G1
	a01 = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[190])))
	a02 = *(*int32)(unsafe.Add(a, uint32(SG)+uint32(_consts[361])))
	a03 = m.Env.PyDict_SetItem(m, aY, a01, a02)
	a = m.M
	if a03 < 0 {
		goto H
	}
	kK = m.G1
	o8 = 0
	a04 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[359])))
	a05 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[106])))
	a06 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[1])))
	a07 = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[362])))
	b4 = Fn8280(m, kK+886240, o8, a04, o8, a05, a06, a07)
	a = m.M
	if b4 == o8 {
		goto H
	}
	a08 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	a09 = m.G1
	a1a = *(*int32)(unsafe.Add(a, uint32(a09)+uint32(_consts[199])))
	SH = m.Env.PyObject_CallObject(m, a1a, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+56)) = SH
	if SH != 0 {
		goto mp
	}
	o9 = 0
	Ti = o9
	Tj = o9
	Tk = b4
	Tl = o9
mq:
	eA = b
	eB = am
	eC = 0
	eD = Ti
	eE = Tj
	eF = er
	eG = Tk
	eH = Tl
	eI = 1848
	eJ = aY
	goto V
H:
	mU = 0
	Ti = mU
	Tj = mU
	Tk = mU
	Tl = mU
	goto mq
mp:
	a1b = m.G1
	a1c = *(*int32)(unsafe.Add(a, uint32(a1b)+uint32(_consts[46])))
	SI = Fn8272(m, a1c)
	a = m.M
	if SI == 0 {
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
	a1d = *(*int32)(unsafe.Add(a, uint32(b4)+56))
	*(*int32)(unsafe.Add(a, uint32(a1d)+8)) = SI
	a1e = m.G2
	*(*int32)(unsafe.Add(a, uint32(b4)+72)) = a1e + 4458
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
	SJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = SJ
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b4
	iq = Fn8283(m, er, b+52, -2147483647, SJ)
	a = m.M
	SK = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < SK {
		goto gS
	}
	SL = SK + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = SL
	if SL != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
gS:
	SM = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < SM {
		goto gT
	}
	SN = SM + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = SN
	if SN != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
gT:
	if iq == 0 {
		goto gR
	}
	SO = 0
	SP = m.G1
	a1f = *(*int32)(unsafe.Add(a, uint32(SP)+uint32(_consts[1])))
	a1g = *(*int32)(unsafe.Add(a, uint32(SP)+uint32(_consts[359])))
	a1h = m.Env.PyDict_SetItem(m, a1f, a1g, iq)
	a = m.M
	if !(SO <= a1h) {
		fU = 0
		A = fU
		B = fU
		C = iq
		D = fU
		E = SO
		F = fU
		G = fU
		H = 1848
		I = fU
		J = fU
		goto c
	}
	SQ = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < SQ {
		goto gU
	}
	SR = SQ + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = SR
	if SR != 0 {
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
	SS = m.G1
	a1i = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[358])))
	a1j = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[363])))
	a1k = m.Env.PyDict_SetItem(m, aR, a1i, a1j)
	a = m.M
	if a1k < 0 {
		goto I
	}
	ST = m.G1
	a1l = *(*int32)(unsafe.Add(a, uint32(ST)+uint32(_consts[112])))
	a1m = *(*int32)(unsafe.Add(a, uint32(ST)+uint32(_consts[113])))
	a1n = m.Env.PyDict_SetItem(m, aR, a1l, a1m)
	a = m.M
	if a1n < 0 {
		goto I
	}
	SU = m.G1
	a1o = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[114])))
	a1p = *(*int32)(unsafe.Add(a, uint32(SU)+uint32(_consts[115])))
	a1q = m.Env.PyDict_SetItem(m, aR, a1o, a1p)
	a = m.M
	if a1q < 0 {
		goto I
	}
	SV = m.G1
	a1r = *(*int32)(unsafe.Add(a, uint32(SV)+uint32(_consts[127])))
	a1s = *(*int32)(unsafe.Add(a, uint32(SV)+uint32(_consts[128])))
	a1t = m.Env.PyDict_SetItem(m, aR, a1r, a1s)
	a = m.M
	if a1t < 0 {
		goto I
	}
	SW = m.G1
	a1u = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[119])))
	a1v = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[113])))
	a1w = m.Env.PyDict_SetItem(m, aR, a1u, a1v)
	a = m.M
	if a1w < 0 {
		goto I
	}
	SX = m.G1
	a1x = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[120])))
	a1y = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[335])))
	a1z = m.Env.PyDict_SetItem(m, aR, a1x, a1y)
	a = m.M
	if a1z < 0 {
		goto I
	}
	SY = m.G1
	a1A = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[122])))
	a1B = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[113])))
	a1C = m.Env.PyDict_SetItem(m, aR, a1A, a1B)
	a = m.M
	if a1C < 0 {
		goto I
	}
	SZ = m.G1
	a1D = *(*int32)(unsafe.Add(a, uint32(SZ)+uint32(_consts[52])))
	a1E = *(*int32)(unsafe.Add(a, uint32(SZ)+uint32(_consts[151])))
	a1F = m.Env.PyDict_SetItem(m, aR, a1D, a1E)
	a = m.M
	if a1F < 0 {
		goto I
	}
	S0 = m.G1
	a1G = *(*int32)(unsafe.Add(a, uint32(S0)+uint32(_consts[123])))
	a1H = *(*int32)(unsafe.Add(a, uint32(S0)+uint32(_consts[124])))
	a1I = m.Env.PyDict_SetItem(m, aR, a1G, a1H)
	a = m.M
	if a1I < 0 {
		goto I
	}
	S1 = m.G1
	a1J = *(*int32)(unsafe.Add(a, uint32(S1)+uint32(_consts[152])))
	a1K = *(*int32)(unsafe.Add(a, uint32(S1)+uint32(_consts[153])))
	a1L = m.Env.PyDict_SetItem(m, aR, a1J, a1K)
	a = m.M
	if a1L < 0 {
		goto I
	}
	S2 = m.G1
	a1M = *(*int32)(unsafe.Add(a, uint32(S2)+uint32(_consts[156])))
	a1N = *(*int32)(unsafe.Add(a, uint32(S2)+uint32(_consts[126])))
	a1O = m.Env.PyDict_SetItem(m, aR, a1M, a1N)
	a = m.M
	if a1O < 0 {
		goto I
	}
	S3 = m.G1
	a1P = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[334])))
	a1Q = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[33])))
	a1R = m.Env.PyDict_SetItem(m, aR, a1P, a1Q)
	a = m.M
	if a1R < 0 {
		goto I
	}
	S4 = m.G1
	a1S = *(*int32)(unsafe.Add(a, uint32(S4)+uint32(_consts[190])))
	a1T = *(*int32)(unsafe.Add(a, uint32(S4)+uint32(_consts[364])))
	a1U = m.Env.PyDict_SetItem(m, aR, a1S, a1T)
	a = m.M
	if a1U < 0 {
		goto I
	}
	kM = m.G1
	S5 = 0
	a1V = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[359])))
	a1W = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[106])))
	a1X = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[1])))
	a1Y = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[365])))
	bE = Fn8280(m, kM+886256, S5, a1V, S5, a1W, a1X, a1Y)
	a = m.M
	if bE != 0 {
		goto mr
	}
	pa = 0
	S8 = pa
	S9 = pa
	Ta = pa
ms:
	kN = 0
	A = kN
	B = kN
	C = aR
	D = kN
	E = S8
	F = kN
	G = kN
	H = 1865
	I = S9
	J = Ta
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
	a12 = m.G1
	a13 = *(*int32)(unsafe.Add(a, uint32(a12)+uint32(_consts[46])))
	Tb = Fn8272(m, a13)
	a = m.M
	if Tb != 0 {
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
	a1Z = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	a10 = m.G1
	a11 = *(*int32)(unsafe.Add(a, uint32(a10)+uint32(_consts[199])))
	S6 = m.Env.PyObject_CallObject(m, a11, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+56)) = S6
	if S6 != 0 {
		goto mt
	}
	S7 = 0
	S8 = bE
	S9 = S7
	Ta = S7
	goto ms
mu:
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = aR
	a14 = *(*int32)(unsafe.Add(a, uint32(bE)+56))
	*(*int32)(unsafe.Add(a, uint32(a14)+8)) = Tb
	a15 = m.G2
	*(*int32)(unsafe.Add(a, uint32(bE)+72)) = a15 + 4459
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
	Tc = m.G1
	a16 = *(*int32)(unsafe.Add(a, uint32(Tc)+uint32(_consts[1])))
	a17 = *(*int32)(unsafe.Add(a, uint32(Tc)+uint32(_consts[359])))
	a18 = m.Env.PyDict_SetItem(m, a16, a17, bE)
	a = m.M
	if !(0 <= a18) {
		dg = bE
		dh = 1865
		goto Q
	}
	Td = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Td {
		goto gV
	}
	Te = Td + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = Te
	if Te != 0 {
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
	Tf = m.G1
	a19 = *(*int32)(unsafe.Add(a, uint32(Tf)+uint32(_consts[1])))
	a2a = *(*int32)(unsafe.Add(a, uint32(Tf)+uint32(_consts[366])))
	a2b = m.Env.PyDict_SetItem(m, a19, a2a, ir)
	a = m.M
	if !(0 <= a2b) {
		dg = ir
		dh = 1
		goto Q
	}
	Tg = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < Tg {
		dl = b
		goto N
	}
	Th = Tg + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = Th
	if Th != 0 {
		dl = b
		goto N
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
	dl = b
	goto N
g8:
	a2j = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2j != 0 {
		dl = t
		goto N
	}
	a2k = m.G1
	a2l = m.G3
	a2m = *(*int32)(unsafe.Add(a, uint32(a2l)))
	m.Env.PyErr_SetString(m, a2m, a2k+26880)
	a = m.M
	dl = t
	goto N
g6:
	VZ = 0
	goto g7
}
