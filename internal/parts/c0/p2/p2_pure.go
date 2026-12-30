//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p1"
	"unsafe"
)

func Fn2288(m *base.Module, l0 int32) int32 {
	a := m.M
	var aaO, c, aaP, wH, aaQ, aaR, aaS, wI, wJ, pc, rn, wK, wL, wM, wN, wO int32
	var wP, ro, aaT, aaU, aaV, aaW, rp, wQ, rq, wR, aaX, wS, rr, aaY, wT, aaZ int32
	var wU, wV, wW, wX, wY, wZ, w0, rs, az, i7, w1, w2, rt, aa0, aa1, hJ int32
	var pd, fB, aa2, aa3, w3, w4, aa4, w5, w6, ru, i8, aa5, aa6, rv, pe, rw int32
	var rx, pf, pg, ry, rz, ph, rA, aa7, aa8, w7, w8, pi, aa9, pj, w9, xa int32
	var aba, xb, xc, rB, pk, xd, abb, xe, xf, rC, rD, xg, xh, xi, xj, xk int32
	var rE, bl, bm, abc, abd, abe, xl, abf, xm, abg, xn, abh, xo, abi, xp, abj int32
	var xq, abk, xr, abl, xs, abm, xt, abn, xu, abo, xv, i9, xw, xx, xy, xz int32
	var abp, abq, rF, abr, abs, abt, xA, xB, xC, xD, xE, xF, xG, abu, abv, abw int32
	var abx, rG, aby, xH, xI, xJ, rH, xK, xL, rI, xM, xN, xO, xP, abz, rJ int32
	var abA, xQ, abB, abC, abD, rK, abE, abF, abG, abH, rL, abI, abJ, xR, abK, abL int32
	var abM, abN, abO, abP, abQ, abR, abS, abT, abU, abV, abW, abX, abY, abZ, ab0, ab1 int32
	var ab2, ab3, ab4, ab5, ab6, ab7, ab8, ab9, aca, acb, acc, acd, ace, acf, acg, ach int32
	var aci, acj, ack, acl, acm, acn, aco, acp, acq, acr, acs, act, acu, acv, acw, acx int32
	var acy, acz, acA, acB, acC, acD, acE, acF, acG, acH, acI, acJ, acK, acL, acM, acN int32
	var acO, acP, acQ, acR, acS, acT, acU, acV, acW, acX, acY, acZ, ac0, ac1, ay, ac2 int32
	var ac3, ac4, pl, hK, xS, xT, ac5, ac6, ac7, xU, xV, ja, ac8, ac9, hL, xW int32
	var ada, adb, adc, xX, xY, jb, add, ade, hM, xZ, adf, adg, adh, x0, x1, jc int32
	var adi, adj, adk, rM, adl, ak, jd, x2, x3, x4, x5, cq, x6, hN, x7, adm int32
	var adn, ado, x8, x9, hO, ya, adp, adq, adr, yb, yc, hP, yd, ads, adt, adu int32
	var ye, yf, hQ, yg, adv, adw, adx, yh, yi, hR, ady, adz, adA, fC, yj, yk int32
	var yl, ym, yn, adB, rN, adC, fD, yo, adD, yp, hS, adE, adF, adG, fE, yq int32
	var yr, ys, yt, yu, adH, rO, adI, fF, yv, adJ, yw, hT, adK, adL, adM, fG int32
	var yx, yy, yz, yA, yB, adN, rP, adO, fH, yC, adP, yD, hU, adQ, adR, adS int32
	var fI, yE, yF, yG, yH, em, adT, adU, adV, adW, adX, adY, yI, hV, fJ, adZ int32
	var ad0, ad1, ad2, ad3, rQ, yJ, hW, ad4, ad5, ad6, yK, yL, yM, yN, yO, rR int32
	var ad7, ad8, ad9, fK, yP, aea, yQ, hX, aeb, aec, aed, fL, yR, yS, yT, yU int32
	var rS, aee, aef, aeg, fM, yV, aeh, yW, hY, aei, aej, aek, fN, yX, yY, yZ int32
	var y0, rT, ael, aem, y1, aen, fO, y2, aeo, y3, hZ, aep, aeq, aer, fP, y4 int32
	var y5, y6, y7, rU, aes, aet, y8, aeu, fQ, y9, aev, za, h0, aew, aex, aey int32
	var fR, zb, zc, zd, ze, aez, aeA, en, aeB, zf, aeC, zg, aeD, aeE, fS, zh int32
	var zi, zj, aeF, aeG, aeH, zk, zl, zm, zn, aeI, rV, aeJ, fT, aeK, zo, h1 int32
	var zp, aeL, aeM, aeN, zq, zr, zs, zt, zu, aeO, rW, aeP, fU, aeQ, zv, h2 int32
	var zw, aeR, aeS, aeT, zx, zy, zz, zA, zB, aeU, aeV, eo, aeW, zC, aeX, zD int32
	var aeY, aeZ, fV, zE, zF, zG, ae0, ae1, ae2, zH, zI, zJ, zK, ae3, rX, ae4 int32
	var fW, zL, ae5, zM, h3, ae6, ae7, ae8, fX, zN, zO, zP, zQ, ae9, afa, bn int32
	var afb, afc, afd, afe, zR, zS, zT, zU, zV, zW, aff, rY, afg, fY, zX, afh int32
	var zY, h4, afi, afj, afk, fZ, zZ, z0, z1, z2, pm, afl, afm, rZ, afn, aw int32
	var pn, z3, z4, z5, ep, z6, h5, z7, afo, afp, afq, z8, z9, h6, Aa, afr int32
	var afs, aft, Ab, Ac, h7, Ad, afu, afv, afw, Ae, Af, h8, afx, afy, afz, f0 int32
	var Ag, Ah, Ai, Aj, po, r0, afA, afB, afC, afD, r1, afE, afF, afG, afH, r2 int32
	var afI, afJ, afK, afL, r3, afM, afN, afO, afP, afQ, afR, h9, r4, r5, afS, afT int32
	var f1, Ak, ia, Al, Am, An, Ao, Ap, je, ib, Aq, afU, afV, afW, Ar, As int32
	var afX, afY, cr, pp, afZ, af0, f2, af1, af2, ic, id, At, Au, Av, Aw, aq int32
	var ie, Ax, Ay, Az, AA, AB, O, AC, AD, V, jf, r6, AE, af3, af4, e int32
	var ig, af5, af6, jg, AF, AG, jh, aT, af7, af8, af9, aga, aU, AH, agb, agc int32
	var agd, AI, age, agf, agg, AJ, agh, agi, agj, ji, r7, agk, agl, agm, agn, bo int32
	var ago, AK, AL, AM, AN, AO, AP, agp, agq, agr, AQ, ags, agt, AR, r8, AS int32
	var AT, r9, cs, AU, AV, agu, agv, agw, AW, AX, agx, agy, agz, pq, jj, agA int32
	var agB, agC, agD, ct, agE, jk, agF, agG, agH, AY, agI, agJ, AZ, pr, A0, A1 int32
	var jl, cu, A2, agK, agL, agM, jm, sa, agN, agO, agP, agQ, f3, agR, jn, A3 int32
	var agS, agT, f4, A4, A5, agU, agV, agW, A6, agX, agY, A7, ps, A8, A9, pt int32
	var eq, Ba, Bb, agZ, ag0, ag1, pu, jo, ag2, ag3, ag4, ag5, f5, ag6, jp, Bc int32
	var ag7, ag8, f6, Bd, Be, ag9, aha, ahb, Bf, ahc, ahd, Bg, pv, Bh, Bi, sb int32
	var er, Bj, Bk, ahe, ahf, ahg, sc, jq, ahh, ahi, ahj, ahk, cv, ahl, jr, ahm int32
	var ahn, aho, Bl, ahp, ahq, Bm, js, Bn, Bo, pw, cw, Bp, ahr, ahs, aht, jt int32
	var ahu, Bq, ahv, ahw, ahx, cx, ahy, ju, ahz, ahA, ahB, Br, ahC, ahD, Bs, px int32
	var Bt, Bu, sd, cy, Bv, Bw, ahE, ahF, ahG, Bx, By, ahH, ahI, ahJ, se, jv int32
	var ahK, ahL, ahM, ahN, bp, ahO, ahP, sf, Bz, jw, ahQ, ahR, ahS, BA, ahT, ahU int32
	var BB, jx, BC, BD, ih, aG, BE, ahV, ahW, ahX, BF, ahY, ahZ, ah0, BG, ah1 int32
	var ah2, ah3, jy, ah4, BH, ah5, ah6, ah7, bq, ah8, ah9, sg, BI, jz, aia, aib int32
	var aic, BJ, aid, aie, BK, py, BL, BM, sh, es, BN, BO, aif, aig, aih, si int32
	var jA, aii, aij, aik, ail, cz, aim, jB, ain, aio, aip, BP, aiq, air, BQ, jC int32
	var BR, BS, pz, cA, BT, ais, ait, aiu, jD, aiv, BU, aiw, aix, aiy, cB, aiz int32
	var jE, aiA, aiB, aiC, BV, aiD, aiE, BW, pA, BX, BY, sj, br, BZ, B0, aiF int32
	var aiG, aiH, B1, B2, aiI, aiJ, aiK, B3, B4, aiL, aiM, aiN, sk, jF, aiO, aiP int32
	var aiQ, aiR, cC, aiS, jG, aiT, aiU, aiV, B5, aiW, aiX, B6, jH, B7, B8, ii int32
	var aH, B9, aiY, aiZ, ai0, Ca, ai1, ai2, ai3, Cb, ai4, ai5, ai6, jI, ai7, Cc int32
	var ai8, ai9, aja, cD, ajb, jJ, ajc, ajd, aje, Cd, ajf, ajg, Ce, pB, Cf, Cg int32
	var sl, jK, ajh, aji, f7, bs, Ch, Ci, Cj, ajj, ajk, ajl, Ck, Cl, ajm, ajn int32
	var ajo, Cm, Cn, ajp, ajq, ajr, sm, jL, ajs, ajt, aju, ajv, f8, ajw, jM, f9 int32
	var Co, Cp, Cq, Cr, ajx, ajy, ajz, Cs, ajA, ajB, Ct, pC, Cu, Cv, sn, jN int32
	var ajC, ajD, ga, bt, Cw, ajE, ajF, ajG, Cx, ajH, ajI, ajJ, Cy, ajK, ajL, ajM int32
	var jO, ajN, Cz, ajO, ajP, ajQ, gb, ajR, jP, gc, CA, CB, CC, CD, ajS, ajT int32
	var ajU, CE, ajV, ajW, CF, pD, CG, CH, so, cE, CI, CJ, ajX, ajY, ajZ, CK int32
	var CL, aj0, aj1, aj2, sp, jQ, aj3, aj4, aj5, aj6, cF, aj7, jR, aj8, aj9, aka int32
	var CM, akb, akc, CN, CO, CP, sq, jS, akd, ake, gd, bu, sr, CQ, CR, akf int32
	var akg, akh, CS, CT, aki, akj, akk, CU, CV, akl, akm, akn, ss, jT, ako, akp int32
	var akq, akr, ge, aks, jU, gf, CW, CX, CY, CZ, akt, aku, akv, C0, akw, akx int32
	var C1, C2, C3, C4, pE, aky, akz, ij, bv, jV, C5, akA, akB, akC, C6, akD int32
	var akE, akF, C7, akG, akH, akI, jW, akJ, C8, akK, akL, akM, gg, akN, jX, gh int32
	var C9, Da, Db, Dc, akO, akP, akQ, Dd, akR, akS, De, Df, Dg, st, cG, Dh int32
	var akT, akU, akV, Di, akW, akX, akY, jY, akZ, Dj, ak0, ak1, ak2, cH, ak3, jZ int32
	var ak4, ak5, ak6, Dk, ak7, ak8, Dl, j0, Dm, Dn, su, cI, Do, ak9, ala, alb int32
	var Dp, alc, ald, ale, j1, alf, Dq, alg, alh, ali, bw, alj, alk, sv, Dr, j2 int32
	var all, alm, aln, Ds, alo, alp, Dt, Du, Dv, sw, aL, Dw, alq, alr, als, Dx int32
	var alt, alu, alv, Dy, alw, alx, aly, j3, alz, Dz, alA, alB, alC, aM, alD, alE int32
	var alF, DA, DB, alG, alH, et, alI, DC, alJ, DD, alK, alL, sx, DE, DF, alM int32
	var alN, j4, alO, alP, alQ, DG, alR, alS, DH, sy, DI, DJ, sz, eu, DK, alT int32
	var alU, alV, j5, alW, DL, alX, alY, alZ, cJ, al0, j6, al1, al2, al3, DM, al4 int32
	var al5, DN, DO, DP, sA, ev, DQ, al6, al7, al8, j7, al9, DR, ama, amb, amc int32
	var cK, amd, j8, ame, amf, amg, DS, amh, ami, DT, j9, DU, DV, amj, amk, gi int32
	var DW, aml, DX, amm, amn, amo, ka, DY, DZ, D0, D1, D2, D3, D4, D5, amp int32
	var amq, gj, D6, cL, ik, amr, ams, amt, amu, al, D7, amv, amw, amx, D8, amy int32
	var amz, amA, D9, amB, amC, amD, Ea, amE, amF, amG, Eb, amH, amI, amJ, Ec, amK int32
	var amL, amM, Ed, amN, amO, amP, Ee, amQ, amR, amS, Ef, amT, amU, amV, Eg, amW int32
	var amX, amY, kb, amZ, Eh, am0, am1, am2, cM, am3, am4, sB, Ei, Ej, Ek, El int32
	var Em, En, Eo, il, Ep, Eq, Er, Es, Et, Eu, am5, am6, am7, Ev, Ew, am8 int32
	var am9, ew, bx, Ex, ana, anb, anc, and, am, Ey, ane, anf, ang, Ez, anh, ani int32
	var anj, EA, ank, anl, anm, EB, ann, ano, anp, EC, anq, anr, ans, ED, ant, anu int32
	var anv, EE, anw, anx, anz, EF, anA, anB, anC, EG, anD, anE, anF, EH, anG, anH int32
	var anI, kc, anJ, EI, anK, anL, anM, cN, anN, anO, sC, EJ, EK, EL, EM, EN int32
	var EO, EP, im, EQ, ER, ES, ET, EU, EV, anP, anQ, anR, EW, EX, aN, sD int32
	var pF, anS, anT, anU, anV, ah, EY, EZ, anW, anX, anY, E0, E1, anZ, an0, an1 int32
	var E2, E3, an2, an3, an4, E4, E5, an5, an6, an7, E6, E7, an8, an9, aoa, E8 int32
	var E9, aob, aoc, aod, Fa, Fb, aoe, aof, aog, Fc, Fd, aoh, aoi, aoj, Fe, Ff int32
	var aok, aol, aom, Fg, Fh, aon, aoo, aop, kd, aoq, aor, aos, aot, by, sE, aou int32
	var aov, sF, Fi, Fj, Fk, Fl, Fm, Fn, Fo, Fp, Fq, aow, aox, aoy, Fr, Fs int32
	var bz, Ft, aoz, aoA, aoB, aoC, aV, Fu, aoD, aoE, aoF, Fv, aoG, aoH, aoI, Fw int32
	var aoJ, aoK, aoL, ke, sG, aoM, aoN, aoO, aoP, cO, aoQ, Fx, Fy, Fz, FA, FB int32
	var FC, pG, FD, aoR, aoS, aoT, FE, FF, aoU, aoV, gk, FG, aoW, aoX, in, io int32
	var FH, FI, FJ, FK, FL, FM, ar, FN, FO, FP, ai, FQ, FR, ax, sH, FS int32
	var FT, aoY, af, sI, aoZ, ao0, sJ, FU, FV, bA, FW, ao1, ao2, ao3, FX, ao4 int32
	var ao5, ao6, FY, ao7, ao8, ao9, apa, apb, apc, FZ, apd, ape, F0, F1, F2, sK int32
	var ex, F3, F4, F5, F6, apf, apg, aph, kf, api, F7, apj, apk, apl, cP, apm int32
	var kg, apn, apo, app, F8, apq, apr, F9, Ga, Gb, aps, apt, aW, apu, pH, apv int32
	var apw, ip, apx, sL, apy, gl, Gc, kh, Gd, Ge, Gf, Gg, sM, sN, sO, sP int32
	var sQ, iq, Gh, Gi, Gj, apz, apA, apB, Gk, Gl, Gm, Gn, Go, Gp, Gq, Gr int32
	var Gs, Gt, Gu, Gv, pI, apC, Gw, apD, apE, b, cQ, Gx, Gy, apF, apG, apH int32
	var Gz, GA, apI, apJ, apK, apL, apM, apN, GB, apO, apP, GC, GD, d, GE, GF int32
	var apQ, apR, GG, GH, GI, apS, apT, GJ, sR, pJ, bB, GK, apU, apV, apW, apX int32
	var aX, GL, apY, apZ, ap0, GM, ap1, ap2, ap3, GN, ap4, ap5, ap6, ki, sS, ap7 int32
	var ap8, ap9, aqa, bC, aqb, GO, GP, GQ, GR, GS, GT, aqc, aqd, aqe, GU, aqf int32
	var aqg, GV, GW, GX, sT, ey, GY, GZ, aqh, aqi, aqj, pK, kj, aqk, aql, aqm int32
	var aqn, cR, aqo, kk, aqp, aqq, aqr, G4, aqs, aqt, Ha, gm, Hb, Hc, sU, aqu int32
	var aqv, ez, aqw, Hd, aqx, He, aqy, aqz, gn, Hf, Hg, aqA, aqB, aqC, Hh, Hi int32
	var Hj, sV, eA, Hk, Hl, aqD, aqE, aqF, pL, kl, aqG, aqH, aqI, aqJ, cS, aqK int32
	var km, aqL, aqM, aqN, Hm, aqO, aqP, Hn, gp, Ho, Hp, pM, cT, Hq, aqQ, aqR int32
	var aqS, kn, sW, aqT, aqU, aqV, aqW, cU, aqX, ko, aqY, aqZ, aq0, Hr, aq1, aq2 int32
	var Hs, Ht, Hu, pN, cV, Hv, Hw, aq3, aq4, aq5, sX, kp, aq6, aq7, aq8, aq9 int32
	var cW, ara, kq, arb, arc, ard, Hx, are, arf, Hy, gq, Hz, HA, pO, cX, HB int32
	var arg, arh, ari, kr, sY, arj, ark, arl, arm, cY, arn, ks, aro, arp, arq, HC int32
	var arr, ars, HD, HE, HF, sZ, eB, HG, HH, art, aru, arv, pP, kt, arw, arx int32
	var ary, arz, cZ, arA, ku, arB, arC, arD, HI, arE, arF, HJ, gr, HK, HL, kv int32
	var aY, HM, arG, arH, arI, HN, arJ, arK, arL, kw, s0, arM, arN, arO, arP, c0 int32
	var arQ, kx, arR, arS, arT, HO, arU, arV, HP, HQ, HR, s1, c1, HS, HT, arW int32
	var arX, arY, HU, HV, arZ, ar0, ar1, pQ, ky, ar2, ar3, ar4, ar5, c2, ar6, kz int32
	var ar7, ar8, ar9, HW, asa, asb, HX, gs, HY, HZ, kA, aZ, H0, asc, asd, ase int32
	var H1, asf, asg, ash, kB, s2, asi, asj, ask, asl, c3, asm, kC, asn, aso, asp int32
	var H2, asq, asr, H3, H4, H5, s3, c4, H6, H7, ass, ast, asu, H8, H9, asv int32
	var asw, asx, pR, kD, asy, asz, asA, asB, c5, asC, kE, asD, asE, asF, Ia, asG int32
	var asH, Ib, gt, Ic, Id, kF, a0, Ie, asI, asJ, asK, If, asL, asM, asN, kG int32
	var s4, asO, asP, asQ, asR, c6, asS, kH, asT, asU, asV, Ig, asW, asX, Ih, Ii int32
	var Ij, s5, c7, Ik, Il, asY, asZ, as0, Im, In, as1, as2, as3, pS, kI, as4 int32
	var as5, as6, as7, c8, as8, kJ, as9, ata, atb, Io, atc, atd, Ip, gu, Iq, Ir int32
	var kK, a1, Is, ate, atf, atg, It, ath, ati, atj, kL, s6, atk, atl, atm, atn int32
	var c9, ato, kM, atp, atq, atr, Iu, ats, att, Iv, Iw, Ix, pT, eC, Iy, Iz int32
	var atu, atv, atw, pU, kN, atx, aty, atz, atA, gv, atB, kO, IA, atC, atD, gw int32
	var IB, IC, atE, atF, atG, ID, atH, atI, IE, IF, IG, kP, da, IH, atJ, atK int32
	var atL, kQ, s7, atM, atN, atO, atP, gx, atQ, kR, II, atR, atS, gy, IJ, IK int32
	var atT, atU, atV, IL, atW, atX, IM, IN, IO, pV, eD, IP, IQ, atY, atZ, at0 int32
	var pW, kS, at1, at2, at3, at4, gz, at5, kT, IR, at6, at7, gA, IS, IT, at8 int32
	var at9, aua, IU, aub, auc, IV, IW, IX, pX, eE, IY, IZ, aud, aue, auf, pY int32
	var kU, aug, auh, aui, auj, gB, auk, kV, I0, aul, aum, gC, I1, I2, aun, auo int32
	var aup, I3, auq, aur, I4, I5, I6, kW, db, I7, aus, aut, auu, kX, s8, auv int32
	var auw, aux, auy, gD, auz, kY, I8, auA, auB, gE, I9, Ja, auC, auD, auE, Jb int32
	var auF, auG, Jc, Jd, Je, pZ, eF, Jf, Jg, auH, auI, auJ, p0, kZ, auK, auL int32
	var auM, auN, gF, auO, k0, Jh, auP, auQ, gG, Ji, Jj, auR, auS, auT, Jk, auU int32
	var auV, Jl, Jm, Jn, p1, eG, Jo, Jp, auW, auX, auY, p2, k1, auZ, au0, au1 int32
	var au2, gH, au3, k2, Jq, au4, au5, gI, Jr, Js, au6, au7, au8, Jt, au9, ava int32
	var Ju, Jv, Jw, k3, dc, Jx, avb, avc, avd, k4, s9, ave, avf, avg, avh, gJ int32
	var avi, k5, Jy, avj, avk, gK, Jz, JA, avl, avm, avn, JB, avo, avp, JC, JD int32
	var JE, p3, eH, JF, JG, avq, avr, avs, p4, k6, avt, avu, avv, avw, gL, avx int32
	var k7, JH, avy, avz, gM, JI, JJ, avA, avB, avC, JK, avD, avE, JL, JM, JN int32
	var p5, eI, JO, JP, avF, avG, avH, p6, k8, avI, avJ, avK, avL, gN, avM, k9 int32
	var JQ, avN, avO, gO, JR, JS, avP, avQ, avR, JT, avS, avT, JU, JV, JW, la int32
	var dd, JX, avU, avV, avW, lb, ta, avX, avY, avZ, av0, gP, av1, lc, JY, av2 int32
	var av3, gQ, JZ, J0, av4, av5, av6, J1, av7, av8, J2, J3, J4, tb, eJ, J5 int32
	var J6, av9, awa, awb, tc, ld, awc, awd, awe, awf, de, awg, le, awh, awi, awj int32
	var J7, awk, awl, J8, lf, J9, Ka, td, eK, Kb, Kc, awm, awn, awo, p7, lg int32
	var awp, awq, awr, aws, df, awt, lh, awu, awv, aww, Kd, awx, awy, Ke, Kf, Kg int32
	var te, eL, Kh, Ki, awz, awA, awB, p8, li, awC, awD, awE, awF, dg, awG, lj int32
	var awH, awI, awJ, Kj, awK, awL, Kk, lk, Kl, Km, tf, tg, awM, awN, eM, awO int32
	var Kn, awP, Ko, awQ, awR, gR, ir, Kp, Kq, awS, awT, awU, Kr, Ks, Kt, p9 int32
	var qa, awV, awW, eN, awX, Ku, awY, Kv, awZ, aw0, dh, Kw, Kx, aw1, Ky, aw2 int32
	var Kz, aw3, aw4, eO, is, KA, KB, aw5, aw6, aw7, KC, aw8, aw9, KD, KE, KF int32
	var ll, bD, KG, axa, axb, axc, axd, a2, KH, axe, axf, axg, KI, axh, axi, axj int32
	var KJ, axk, axl, axm, lm, axn, KK, axo, axp, axq, di, axr, KL, KM, KN, KO int32
	var KP, KQ, gS, th, KR, KS, axs, axt, axu, KT, axv, axw, KU, ln, KV, KW int32
	var ti, dj, axx, axy, axz, axA, a3, KX, axB, axC, axD, KY, axE, axF, axG, KZ int32
	var axH, axI, axJ, lo, tj, axK, axL, axM, axN, bE, axO, K0, K1, K2, K3, K4 int32
	var K5, axP, axQ, axR, K6, axS, axT, K7, K8, K9, qb, bF, axU, axV, axW, axX int32
	var a4, La, axY, axZ, ax0, Lb, ax1, ax2, ax3, Lc, ax4, ax5, ax6, lp, tk, ax7 int32
	var ax8, ax9, aya, bG, ayb, Ld, Le, Lf, Lg, Lh, Li, ayc, ayd, aye, Lj, ayf int32
	var ayg, Lk, lq, Ll, Lm, tl, dk, Ln, ayh, ayi, ayj, Lo, ayk, ayl, aym, lr int32
	var tm, ayn, ayo, ayp, ayq, dl, ayr, ls, ays, ayt, ayu, Lp, ayv, ayw, Lq, tn int32
	var Lr, Ls, Lt, to, ayx, ayy, eP, ayz, Lu, ayA, Lv, ayB, ayC, gT, tp, Lw int32
	var Lx, ayD, ayE, ayF, Ly, lt, Lz, LA, qc, eQ, LB, ayG, ayH, ayI, lu, tq int32
	var ayJ, ayK, ayL, ayM, gU, ayN, lv, ayO, ayP, gV, LC, LD, ayQ, ayR, ayS, LE int32
	var ayT, ayU, LF, lw, LG, LH, qd, a5, ayV, ayW, ayX, ayY, ayZ, ay0, ay1, ay2 int32
	var aO, LI, ay3, ay4, ay5, LJ, ay6, ay7, ay8, LK, ay9, aza, azb, LL, azc, azd int32
	var aze, lx, azf, LM, azg, azh, azi, bH, azj, LN, LO, LP, LQ, LR, LS, azk int32
	var azl, azm, LT, azn, azo, LU, tr, LV, LW, qe, a6, azp, azq, azr, azs, azt int32
	var azu, azv, azw, aP, LX, azx, azy, azz, LY, azA, azB, azC, LZ, azD, azE, azF int32
	var L0, azG, azH, azI, ly, azJ, L3, azK, azL, azM, bI, azN, L5, L7, Ma, Mb int32
	var Mc, Md, azO, azP, azQ, Me, azR, azS, Mf, lz, Mg, Mh, ts, dm, Mi, azT int32
	var azU, azV, Mj, azW, azX, azY, lA, azZ, Mk, az0, az1, az2, dn, az3, lB, az4 int32
	var az5, az6, Ml, az7, az8, Mm, gW, Mn, Mo, tt, do, Mp, az9, aAa, aAb, Mq int32
	var aAc, aAd, aAe, lC, aAf, Mr, aAg, aAh, aAi, dp, aAj, lD, aAk, aAl, aAm, Ms int32
	var aAn, aAo, Mt, lE, Mu, Mv, tu, dq, Mw, aAp, aAq, aAr, Mx, aAs, aAt, aAu int32
	var lF, tv, aAv, aAw, aAx, aAy, dr, aAz, lG, aAA, aAB, aAC, My, aAD, aAE, Mz int32
	var gX, MA, MB, tw, ds, aAF, aAG, aAH, aAI, a7, MC, aAJ, aAK, aAL, MD, aAM int32
	var aAN, aAO, ME, aAP, aAQ, aAR, lH, aAS, MF, aAT, aAU, aAV, bJ, aAW, MG, MH int32
	var MI, MJ, MK, ML, aAX, aAY, aAZ, MM, aA0, aA1, MN, tx, MO, MP, lI, bK int32
	var aA2, aA3, aA4, aA5, bL, MQ, aA6, aA7, aA8, MR, aA9, aBa, aBb, lJ, aBc, MS int32
	var aBd, aBe, aBf, dt, aBg, MT, MU, MV, MW, MX, MY, gY, qf, MZ, M0, aBh int32
	var aBi, aBj, M1, aBk, aBl, M2, lK, M3, M4, ty, aBm, aBn, eR, aBo, M5, aBp int32
	var M6, aBq, aBr, gZ, lL, M7, M8, aBs, aBt, aBu, M9, g0, Na, Nb, as, tz int32
	var aBv, aBw, aBx, aBy, bM, Nc, aBz, aBA, aBB, Nd, aBC, aBD, aBE, lM, aBF, Ne int32
	var aBG, aBH, aBI, bN, aBJ, Nf, Ng, Nh, Ni, Nj, Nk, aBK, aBL, aBM, Nl, aBN int32
	var aBO, Nm, tA, Nn, No, tB, Np, aBP, aBQ, aBR, lN, aBS, Nq, aBT, aBU, aBV int32
	var du, aBW, lO, aBX, aBY, aBZ, Nr, aB0, aB1, Ns, lP, Nt, Nu, Nv, tC, eS int32
	var Nw, aB2, aB3, aB4, lQ, aB5, Nx, aB6, aB7, aB8, dv, aB9, lR, aCa, aCb, aCc int32
	var Ny, aCd, aCe, Nz, tD, NA, NB, tE, aCf, aCg, eT, aCh, NC, aCi, ND, aCj int32
	var aCk, g1, tF, NE, NF, aCl, aCm, NG, aCn, NH, lS, NI, NJ, tG, dw, NK int32
	var aCo, aCp, aCq, NL, aCr, aCs, aCt, lT, tH, aCu, aCv, aCw, aCx, dx, aCy, lU int32
	var aCz, aCA, aCB, NM, aCC, aCD, NN, tI, NO, NP, qg, aCE, aCF, eU, aCG, NQ int32
	var aCH, NR, aCI, aCJ, dy, tJ, NS, NT, aCK, aCL, aCM, NU, lV, aCN, aCO, NV int32
	var aCP, NW, lW, NX, NY, NZ, tK, dz, aCQ, aCR, aCS, aCT, a8, N0, aCU, aCV int32
	var aCW, N1, aCX, aCY, aCZ, N2, aC0, aC1, aC2, lX, tL, aC3, aC4, aC5, aC6, bO int32
	var aC7, N3, N4, N5, N6, N7, N8, aC8, aC9, aDa, N9, aDb, aDc, Oa, g2, Ob int32
	var Oc, tM, aDd, aDe, eV, aDf, Od, aDg, Oe, aDh, aDi, g3, g4, Of, Og, aDj int32
	var aDk, aDl, Oh, tN, Oi, Oj, qh, a9, aDm, aDn, aDo, aDp, aDq, aDr, aDs, aDt int32
	var aQ, Ok, aDu, aDv, aDw, Ol, aDx, aDy, aDz, Om, aDA, aDB, aDC, On, aDD, aDE int32
	var aDF, lY, tO, aDG, aDH, aDI, aDJ, bP, aDK, Oo, Op, Oq, Or, Os, Ot, aDL int32
	var aDM, aDN, Ou, aDO, aDP, Ov, lZ, Ow, Ox, tP, tQ, aDQ, aDR, eW, aDS, Oy int32
	var aDT, Oz, aDU, aDV, g5, l1, OA, OB, aDW, aDX, aDY, OC, g6, OD, OE, at int32
	var tR, aDZ, aD0, aD1, aD2, bQ, OF, aD3, aD4, aD5, OG, aD6, aD7, aD8, l2, aD9 int32
	var OH, aEa, aEb, aEc, bR, aEd, OI, OJ, OK, OL, OM, ON, aEe, aEf, aEg, OO int32
	var aEh, aEi, OP, tS, OQ, OR, tT, OS, aEj, aEk, aEl, l3, aEm, OT, aEn, aEo int32
	var aEp, dA, aEq, l4, aEr, aEs, aEt, OU, aEu, aEv, OV, l5, OW, OX, OY, tU int32
	var dB, OZ, aEw, aEx, aEy, O0, aEz, aEA, aEB, l6, aEC, O1, aED, aEE, aEF, dC int32
	var aEG, l7, aEH, aEI, aEJ, O2, aEK, aEL, O3, tV, O4, O5, l8, bS, aEM, aEN int32
	var aEO, aEP, bT, O6, aEQ, aER, aES, O7, aET, aEU, aEV, l9, aEW, O8, aEX, aEY int32
	var aEZ, dD, aE0, O9, Pa, Pb, Pc, Pd, Pe, g7, qi, Pf, Pg, aE1, aE2, aE3 int32
	var Ph, aE4, aE5, Pi, ma, Pj, Pk, tW, eX, Pl, aE6, aE7, aE8, mb, tX, aE9 int32
	var aFa, aFb, aFc, dE, aFd, mc, aFe, aFf, aFg, Pm, aFh, aFi, Pn, g8, Po, Pp int32
	var tY, eY, Pq, aFj, aFk, aFl, md, aFm, Pr, aFn, aFo, aFp, dF, aFq, me, aFr int32
	var aFs, aFt, Ps, aFu, aFv, Pt, mf, Pu, Pv, tZ, eZ, Pw, aFw, aFx, aFy, mg int32
	var aFz, Px, aFA, aFB, aFC, dG, aFD, mh, aFE, aFF, aFG, Py, aFH, aFI, Pz, g9 int32
	var PA, PB, t0, aFJ, aFK, e0, aFL, PC, aFM, PD, aFN, aFO, ha, hb, PE, PF int32
	var aFP, aFQ, aFR, PG, mi, PH, PI, an, qj, aFS, aFT, aFU, aFV, bU, PJ, aFW int32
	var aFX, aFY, PK, aFZ, aF0, aF1, mj, aF2, PL, aF3, aF4, aF5, bV, aF6, PM, PN int32
	var PO, PP, PQ, PR, aF7, aF8, aF9, PS, aGa, aGb, PT, t1, PU, PV, t2, PW int32
	var aGc, aGd, aGe, mk, aGf, PX, aGg, aGh, aGi, dH, aGj, ml, aGk, aGl, aGm, PY int32
	var aGn, aGo, PZ, hc, P0, P1, P2, t3, e1, P3, aGp, aGq, aGr, mm, aGs, P4 int32
	var aGt, aGu, aGv, dI, aGw, mn, aGx, aGy, aGz, P5, aGA, aGB, P6, t4, P7, P8 int32
	var t5, aGC, aGD, e2, aGE, P9, aGF, Qa, aGG, aGH, hd, t6, Qb, Qc, aGI, aGJ int32
	var aGK, Qd, he, Qe, Qf, au, t7, aGL, aGM, aGN, aGO, bW, Qg, aGP, aGQ, aGR int32
	var Qh, aGS, aGT, aGU, mo, aGV, Qi, aGW, aGX, aGY, bX, aGZ, Qj, Qk, Ql, Qm int32
	var Qn, Qo, aG0, aG1, aG2, Qp, aG3, aG4, Qq, mp, Qr, Qs, t8, Qt, aG5, aG6 int32
	var aG7, mq, aG8, Qu, aG9, aHa, aHb, dJ, aHc, mr, aHd, aHe, aHf, Qv, aHg, aHh int32
	var Qw, t9, Qx, Qy, Qz, ua, aHi, aHj, e3, aHk, QA, aHl, QB, aHm, aHn, hf int32
	var ub, QC, QD, aHo, aHp, aHq, QE, ms, QF, QG, uc, e4, QH, aHr, aHs, aHt int32
	var mt, aHu, QI, aHv, aHw, aHx, dK, aHy, mu, aHz, aHA, aHB, QJ, aHC, aHD, QK int32
	var ud, QL, QM, ue, e5, QN, aHE, aHF, aHG, mv, aHH, QO, aHI, aHJ, aHK, dL int32
	var aHL, mw, aHM, aHN, aHO, QP, aHP, aHQ, QQ, mx, QR, QS, uf, aHR, aHS, e6 int32
	var aHT, QT, aHU, QU, aHV, aHW, hg, my, QV, QW, aHX, aHY, QX, aHZ, QY, ug int32
	var QZ, Q0, uh, e7, Q1, aH0, aH1, aH2, mz, ui, aH3, aH4, aH5, aH6, dM, aH7 int32
	var mA, aH8, aH9, aIa, Q2, aIb, aIc, Q3, mB, Q4, Q5, uj, e8, Q6, aId, aIe int32
	var aIf, mC, aIg, Q7, aIh, aIi, aIj, dN, aIk, mD, aIl, aIm, aIn, Q8, aIo, aIp int32
	var Q9, uk, Ra, Rb, ul, e9, Rc, aIq, aIr, aIs, mE, aIt, Rd, aIu, aIv, aIw int32
	var dO, aIx, mF, aIy, aIz, aIA, Re, aIB, aIC, Rf, mG, Rg, Rh, um, fa, Ri int32
	var aID, aIE, aIF, mH, aIG, Rj, aIH, aII, aIJ, dP, aIK, mI, aIL, aIM, aIN, Rk int32
	var aIO, aIP, Rl, un, Rm, Rn, uo, dQ, Ro, aIQ, aIR, aIS, Rp, aIT, aIU, aIV int32
	var mJ, up, aIW, aIX, aIY, aIZ, dR, aI0, mK, aI1, aI2, aI3, Rq, aI4, aI5, Rr int32
	var mL, Rs, Rt, uq, dS, Ru, aI6, aI7, aI8, Rv, aI9, aJa, aJb, mM, aJc, Rw int32
	var aJd, aJe, aJf, dT, aJg, mN, aJh, aJi, aJj, Rx, aJk, aJl, Ry, ur, Rz, RA int32
	var us, fb, RB, aJm, aJn, aJo, mO, aJp, RC, aJq, aJr, aJs, dU, aJt, mP, aJu int32
	var aJv, aJw, RD, aJx, aJy, RE, mQ, RF, RG, ut, ba, RH, aJz, aJA, aJB, RI int32
	var aJC, aJD, aJE, RJ, aJF, aJG, aJH, RK, aJI, aJJ, aJK, mR, aJL, RL, aJM, aJN int32
	var aJO, bY, aJP, aJQ, uu, RM, mS, aJR, aJS, aJT, RN, aJU, aJV, RO, uv, RP int32
	var RQ, qk, aJW, aJX, it, aI, RR, RS, aJY, aJZ, aJ0, RT, aJ1, aJ2, aJ3, RU int32
	var aJ4, aJ5, aJ6, RV, aJ7, aJ8, aJ9, RW, aKa, aKb, aKc, RX, aKd, aKe, aKf, mT int32
	var aKg, RY, aKh, aKi, aKj, fc, aKk, aKl, uw, RZ, mU, hh, R0, R1, R2, R3 int32
	var aKm, aKn, aKo, R4, aKp, aKq, R5, ux, R6, R7, mV, aKr, aKs, hi, aJ, R8 int32
	var R9, aKt, aKu, aKv, Sa, aKw, aKx, aKy, Sb, aKz, aKA, aKB, Sc, aKC, aKD, aKE int32
	var Sd, aKF, aKG, aKH, Se, aKI, aKJ, aKK, mW, aKL, Sf, aKM, aKN, aKO, fd, aKP int32
	var aKQ, uy, Sg, mX, hj, Sh, Si, Sj, Sk, aKR, aKS, aKT, Sl, aKU, aKV, Sm int32
	var uz, Sn, So, uA, aK, Sp, aKW, aKX, aKY, Sq, aKZ, aK0, aK1, Sr, aK2, aK3 int32
	var aK4, Ss, aK5, aK6, aK7, St, aK8, aK9, aLa, Su, aLb, aLc, aLd, mY, aLe, Sv int32
	var aLf, aLg, aLh, bZ, aLi, aLj, uB, Sw, mZ, aLk, aLl, aLm, Sx, aLn, aLo, Sy int32
	var Sz, SA, SB, uC, aLp, aLq, fe, aLr, SC, aLs, SD, aLt, aLu, hk, SE, SF int32
	var SG, aLv, aLw, aLx, SH, uD, SI, SJ, ao, ql, aLy, aLz, aLA, aLB, b0, SK int32
	var aLC, aLD, aLE, SL, aLF, aLG, aLH, m0, aLI, SM, aLJ, aLK, aLL, b1, aLM, SN int32
	var SO, SP, SQ, SR, SS, aLN, aLO, aLP, ST, aLQ, aLR, SU, SV, SW, uE, SX int32
	var aLS, aLT, aLU, m1, aLV, SY, aLW, aLX, aLY, dV, aLZ, m2, aL0, aL1, aL2, SZ int32
	var aL3, aL4, S0, S1, S2, S3, S4, uF, ff, S5, aL5, aL6, aL7, m3, aL8, S6 int32
	var aL9, aMa, aMb, dW, aMc, m4, aMd, aMe, aMf, S7, aMg, aMh, S8, S9, Ta, uG int32
	var aMi, aMj, fg, aMk, Tb, aMl, Tc, aMm, aMn, hl, Td, Te, aMo, aMp, aMq, Tf int32
	var Tg, Th, Ti, ag, uH, Tj, aMr, aMs, aMt, Tk, aMu, aMv, aMw, Tl, aMx, aMy int32
	var aMz, Tm, aMA, aMB, aMC, m5, aMD, Tn, aME, aMF, aMG, b2, aMH, aMI, uI, To int32
	var m6, aMJ, aMK, aML, Tp, aMM, aMN, Tq, Tr, Ts, uJ, Tt, aMO, aMP, aMQ, Tu int32
	var aMR, aMS, aMT, Tv, aMU, aMV, aMW, m7, aMX, Tw, aMY, aMZ, aM0, b3, aM1, aM2 int32
	var uK, Tx, m8, aM3, aM4, aM5, Ty, aM6, aM7, Tz, TA, TB, TC, TD, uL, aM8 int32
	var aM9, fh, aNa, TE, aNb, TF, aNc, aNd, hm, TG, TH, TI, aNe, aNf, aNg, TJ int32
	var TK, TL, aj, qm, aNh, aNi, aNj, aNk, bb, TM, aNl, aNm, aNn, TN, aNo, aNp int32
	var aNq, TO, aNr, aNs, aNt, m9, uM, aNu, aNv, aNw, aNx, b4, aNy, TP, TQ, TR int32
	var TS, TT, TU, aNz, aNA, aNB, TV, aNC, aND, TW, uN, TX, TY, uO, TZ, aNE int32
	var aNF, aNG, T1, aNH, aNI, aNJ, na, uP, aNK, aNL, aNM, aNN, dX, aNO, nb, aNP int32
	var aNQ, aNR, T2, aNS, aNT, T3, T4, T5, T6, T7, uQ, fi, T8, aNU, aNV, aNW int32
	var nc, aNX, T9, aNY, aNZ, aN0, dY, aN1, nd, aN2, aN3, aN4, Ua, aN5, aN6, Ub int32
	var uR, Uc, Ud, qn, b5, Ue, aN7, aN8, aN9, uS, Uf, aOa, aOb, aOc, ne, aOd int32
	var Ug, aOe, aOf, aOg, dZ, aOh, nf, aOi, aOj, aOk, Uh, aOl, aOm, Ui, Uj, Uk int32
	var Ul, uT, d0, Um, aOn, aOo, aOp, Un, aOq, aOr, aOs, ng, aOt, Uo, aOu, aOv int32
	var aOw, d1, aOx, nh, aOy, aOz, aOA, Up, aOB, aOC, Uq, uU, Ur, Us, uV, d2 int32
	var Ut, aOD, aOE, aOF, Uu, aOG, aOH, aOI, ni, aOJ, Uv, aOK, aOL, aOM, b6, aON int32
	var aOO, uW, Uw, nj, aOP, aOQ, aOR, Ux, aOS, aOT, Uy, Uz, UA, UB, uX, aOU int32
	var aOV, fj, aOW, UC, aOX, UD, aOY, aOZ, hn, UE, UF, UG, aO0, aO1, UH, aO2 int32
	var UI, uY, UJ, UK, uZ, d3, UL, aO3, aO4, aO5, UM, aO6, aO7, aO8, nk, u0 int32
	var aO9, aPa, aPb, aPc, d4, aPd, nl, aPe, aPf, aPg, UN, aPh, aPi, UO, UP, UQ int32
	var UR, qo, aPj, aPk, fk, aPl, US, aPm, UT, aPn, aPo, d5, UU, UV, UW, aPp int32
	var aPq, aPr, UX, u1, aPs, aPt, UY, aPu, UZ, u2, U0, U1, U2, qp, b7, aPv int32
	var aPw, aPx, aPy, bc, U3, aPz, aPA, aPB, U4, aPC, aPD, aPE, U5, aPF, aPG, aPH int32
	var nm, u3, aPI, aPJ, aPK, aPL, b8, aPM, U6, U7, U8, U9, Va, Vb, aPN, aPO int32
	var aPP, Vc, aPQ, aPR, Vd, Ve, Vf, u4, aPS, aPT, fl, aPU, Vg, aPV, Vh, aPW int32
	var aPX, ho, Vi, Vj, aPY, aPZ, aP0, Vk, Vl, Vm, Vn, qq, bd, aP1, aP2, aP3 int32
	var aP4, aP5, aP6, aP7, aP8, aR, Vo, aP9, aQa, aQb, Vp, aQc, aQd, aQe, Vq, aQf int32
	var aQg, aQh, Vr, aQi, aQj, aQk, nn, u5, aQl, aQm, aQn, aQo, b9, aQp, Vs, Vt int32
	var Vu, Vv, Vw, Vx, aQq, aQr, aQs, Vy, aQt, aQu, Vz, u6, VA, VB, u7, u8 int32
	var fm, VC, aQv, aQw, aQx, no, aQy, VD, aQz, aQA, aQB, d6, aQC, np, aQD, aQE int32
	var aQF, VE, aQG, aQH, VF, VG, VH, u9, d7, VI, aQI, aQJ, aQK, VJ, aQL, aQM int32
	var aQN, nq, aQO, VK, aQP, aQQ, aQR, d8, aQS, nr, aQT, aQU, aQV, VL, aQW, aQX int32
	var VM, va, VN, VO, vb, d9, aQY, aQZ, aQ0, aQ1, ca, VP, aQ2, aQ3, aQ4, VQ int32
	var aQ5, aQ6, aQ7, ns, aQ8, VR, aQ9, aRa, aRb, cb, aRc, VS, VT, VU, VV, VW int32
	var VX, aRd, aRe, aRf, VY, aRg, aRh, VZ, V0, V1, V2, vc, cc, V3, aRi, aRj int32
	var aRk, V4, aRl, aRm, aRn, V5, aRo, aRp, aRq, nt, aRr, V6, aRs, aRt, aRu, cd int32
	var aRv, aRw, vd, V7, nu, aRx, aRy, aRz, V8, aRA, aRB, V9, Wa, Wb, ve, ce int32
	var Wc, aRC, aRD, aRE, Wd, aRF, aRG, aRH, We, aRI, aRJ, aRK, nv, aRL, Wf, aRM int32
	var aRN, aRO, cf, aRP, aRQ, vf, Wg, nw, aRR, aRS, aRT, Wh, aRU, aRV, Wi, Wj int32
	var Wk, Wl, vg, ea, Wm, aRW, aRX, aRY, Wn, aRZ, aR0, aR1, nx, aR2, Wo, aR3 int32
	var aR4, aR5, cg, aR6, aR7, vh, Wp, ny, aR8, aR9, aSa, Wq, aSb, aSc, Wr, Ws int32
	var Wt, vi, aSd, aSe, fn, aSf, Wu, aSg, Wv, aSh, aSi, hp, Ww, Wx, aSj, aSk int32
	var aSl, Wy, Wz, WA, WB, vj, be, WC, aSm, aSn, aSo, WD, aSp, aSq, aSr, WE int32
	var aSs, aSt, aSu, WF, aSv, aSw, aSx, nz, aSy, WG, aSz, aSA, aSB, ch, aSC, aSD int32
	var vk, WH, nA, aSE, aSF, aSG, WI, aSH, aSI, WJ, WK, WL, vl, eb, WM, aSJ int32
	var aSK, aSL, WN, aSM, aSN, aSO, nB, vm, aSP, aSQ, aSR, aSS, ec, aST, nC, aSU int32
	var aSV, aSW, WO, aSX, aSY, WP, WQ, WR, WS, vn, aSZ, aS0, fo, aS1, WT, aS2 int32
	var WU, aS3, aS4, hq, WV, WW, WX, aS5, aS6, WY, aS7, WZ, W0, W1, ap, vo int32
	var W2, aS8, aS9, aTa, W3, aTb, aTc, aTd, nD, vp, aTe, aTf, aTg, aTh, ed, aTi int32
	var nE, aTj, aTk, aTl, W4, aTm, aTn, W5, W6, W7, W8, vq, W9, aTo, aTp, aTq int32
	var Xa, aTr, aTs, aTt, nF, vr, aTu, aTv, aTw, aTx, ee, aTy, nG, aTz, aTA, aTB int32
	var Xb, aTC, aTD, Xc, Xd, Xe, Xf, vs, ef, Xg, aTE, aTF, aTG, Xh, aTH, aTI int32
	var aTJ, nH, vt, aTK, aTL, aTM, aTN, eg, aTO, nI, aTP, aTQ, aTR, Xi, aTS, aTT int32
	var Xj, Xk, Xl, Xm, vu, eh, Xn, aTU, aTV, aTW, Xo, aTX, aTY, aTZ, nJ, vv int32
	var aT0, aT1, aT2, aT3, ei, aT4, nK, aT5, aT6, aT7, Xp, aT8, aT9, Xq, Xr, Xs int32
	var vw, ej, Xt, aUa, aUb, aUc, Xu, aUd, aUe, aUf, nL, aUg, Xv, aUh, aUi, aUj int32
	var ek, aUk, nM, aUl, aUm, aUn, Xw, aUo, aUp, Xx, Xy, Xz, XA, vx, aS, XB int32
	var aUq, aUr, aUs, XC, aUt, aUu, aUv, XD, aUw, aUx, aUy, XE, aUz, aUA, aUB, XF int32
	var aUC, aUD, aUE, nN, aUF, XG, aUG, aUH, aUI, ci, aUJ, aUK, vy, XH, nO, aUL int32
	var aUM, aUN, XI, aUO, aUP, XJ, XK, XL, XM, aUQ, aUR, aUS, hr, aUT, XN, aUU int32
	var aUV, aUW, XO, XP, XQ, XR, aUX, aUY, fp, aUZ, XS, aU0, XT, aU1, aU2, hs int32
	var XU, XV, XW, aU3, aU4, nP, qr, XX, XY, XZ, X0, X1, X2, iu, X3, X4 int32
	var aU5, aU6, aU7, X5, X6, X7, X8, vz, X9, Ya, Yb, Yc, Yd, Ye, Yf, vA int32
	var Yg, Yh, vB, vC, nQ, Yi, vD, Yj, vE, Yk, vF, Yl, ac, iv, Ym, Yn int32
	var vG, vH, qs, Yo, Yp, nR, nS, vI, nT, vJ, nU, vK, nV, vL, vM, nW int32
	var nX, vN, qt, Yq, Yr, Ys, Yt, vO, ht, vP, iw, nY, nZ, hu, n0, qu int32
	var vQ, n1, vR, n2, ix, Yu, Yv, Yw, Yx, Yy, Yz, iy, vS, U, qv, bf int32
	var YA, vT, qw, YB, YC, YD, YE, n3, n4, vU, n5, iz, YF, YG, YH, YI int32
	var YJ, YK, qx, vV, n6, iA, YL, YM, YN, YO, YP, YQ, n7, hv, n8, iB int32
	var vW, iC, n9, oa, YR, ob, YS, fq, fr, fs, ft, fu, fv, fw, X, Y int32
	var Z, aa, ab, YT, vX, qy, YU, YV, YW, YX, qz, YY, YZ, iD, Y0, Y1 int32
	var iE, Y2, vY, Y3, iF, Y4, vZ, W, v0, Y5, iG, Y6, v1, Y7, iH, v2 int32
	var v3, v4, Y8, L, N, Y9, Za, Zb, av, Zc, iI, iJ, v5, iK, v6, v7 int32
	var Zd, Ze, Zf, v8, v9, wa, wb, wc, wd, we, wf, cj, wg, oc, od, oe int32
	var of, wh, Zg, Zh, wi, Zi, Zj, Zk, wj, og, Zl, wk, wl, wm, Zm, oh int32
	var qA, Zn, Zo, Zp, Zq, Zr, qB, Zs, wn, qC, fx, Zt, qD, qE, Zu, qF int32
	var qG, Zv, qH, wo, qI, Zw, qJ, Zx, wp, wq, wr, qK, ad, ae, Zy, Zz int32
	var ZA, ZB, ZC, ZD, ZE, ZF, ZG, ZH, iL, iM, iN, iO, iP, iQ, aA, ZI int32
	var bg, bh, bi, ZJ, ZK, ZL, ZM, ZN, ZO, ck, cl, cm, cn, co, cp, ZP int32
	var ZQ, ZR, ZS, ZT, qL, qM, qN, qO, qP, qQ, ZU, oi, oj, ok, ol, om int32
	var on, oo, op, ZV, ws, wt, wu, wv, aB, aC, aD, aE, aF, ZW, hw, hx int32
	var hy, hz, hA, hB, hC, ww, ZX, ZY, ZZ, Z0, Z1, Z2, Z3, qR, wx, wy int32
	var wz, wA, iR, Z4, Z5, qS, qT, qU, qV, Z6, Z7, Z8, Z9, aaa, aab, aac int32
	var wB, iS, iT, iU, qW, aad, aae, aaf, aag, aah, aai, aaj, oq, or, os, ot int32
	var iV, bj, bk, aak, aal, iW, qX, qY, qZ, ou, fy, fz, fA, B, C, D int32
	var E, P, Q, R, S, T, F, G, H, I, J, K, aam, t, u, v int32
	var w, x, y, z, A, aan, f, g, h, i, j, k, l, n, o, p int32
	var aao, aap, ov, ow, ox, oy, oz, oA, oB, oC, oD, oE, oF, aaq, aar, iX int32
	var iY, iZ, i0, i1, i2, i3, i4, i5, i6, oG, oH, oI, oJ, oK, oL, oM int32
	var oN, oO, oP, aas, aat, oQ, oR, oS, oT, oU, oV, oW, oX, oY, q0, q1 int32
	var q2, q3, q4, q5, q6, q7, q8, aau, aav, oZ, o0, o1, o2, o3, hD, o4 int32
	var o5, aaw, aax, q9, ra, rb, rc, rd, re, rf, aay, aaz, o6, o7, o8, o9 int32
	var pa, pb, rg, rh, ri, rj, rk, rl, aaA, aaB, hE, hF, hG, hH, hI, aaC int32
	var aaD, aaE, aaF, aaG, aU8, aU9, aVa, wC, wD, aaH, aaI, q, r, s, aVb, aaJ int32
	var aVc, aVd, wE, aaK, rm, aVe, aaL, aaM, aVf, aVg, aVh, aVi, el, aVj, aVk, aaN int32
	var wF, wG int32
	var aVl, aVm, aVn, aVo, aVp, aVq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aaX, ago, agE, agR, ag6, ahl, ahy, ahO, ah8, aim, aiz, aiS, ajb, ajw, ajR, aj7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aks, akN, ak3, alj, alD, al0, amd, aml, am3, anN, aou, aoQ, apm, apu, aqb, aqo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aqK, aqX, ara, arn, arA, arQ, ar6, asm, asC, asS, as8, ato, atB, atQ, at5, auk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = auz, auO, au3, avi, avx, avM, av1, awg, awt, awG, axr, axO, ayb, ayr, ayN, azj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = azN, az3, aAj, aAz, aAW, aBg, aBJ, aBW, aB9, aCy, aC7, aDK, aEd, aEq, aEG, aE0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aFd, aFq, aFD, aF6, aGj, aGw, aGZ, aHc, aHy, aHL, aH7, aIk, aIx, aIK, aI0, aJg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aJt, aJP, aKk, aKP, aLi, aLM, aLZ, aMc, aMH, aM1, aNy, aNO, aN1, aOh, aOx, aON
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aPd, aPM, aQp, aQC, aQS, aRc, aRv, aRP, aR6, aSC, aST, aTi, aTy, aTO, aT4, aUk
	_, _ = aUJ, aUT
	aaO = m.G0
	c = aaO - 256
	m.G0 = c
	aaP = m.G1
	wH = *(*int32)(unsafe.Add(a, uint32(aaP)+uint32(_consts[0])))
	if wH == 0 {
		goto jP
	}
	if wH != l0 {
		goto jQ
	}
	wF = 0
	wG = c
dg:
	m.G0 = wG + 256
	return wF
jP:
	wI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < wI {
		goto jR
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = wI + 1
jR:
	wJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[0]))) = l0
	pc = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[1]))) = pc
	rn = 0
	if pc != 0 {
		goto jS
	}
	q = c
	r = rn
	s = 1
c:
	aVb = m.G1
	aaJ = *(*int32)(unsafe.Add(a, uint32(aVb)+uint32(_consts[0])))
	if aaJ == 0 {
		goto jT
	}
	aVc = m.G1
	aVd = *(*int32)(unsafe.Add(a, uint32(aVc)+uint32(_consts[1])))
	if r^1|base.B2i32(aVd == 0) != 0 {
		rm = aaJ
		goto jU
	}
	wE = m.G1
	Fn2382(m, wE+47808, s, wE+2328)
	a = m.M
	aaK = *(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[0])))
	if aaK == 0 {
		el = q
		goto x
	}
	rm = aaK
jU:
	aVe = m.G1
	*(*int32)(unsafe.Add(a, uint32(aVe)+uint32(_consts[0]))) = 0
	aaL = *(*int32)(unsafe.Add(a, uint32(rm)))
	if 1073741823 < aaL {
		el = q
		goto x
	}
	aaM = aaL + -1
	*(*int32)(unsafe.Add(a, uint32(rm))) = aaM
	if aaM != 0 {
		el = q
		goto x
	}
	m.Env.X_Py_Dealloc(m, rm)
	a = m.M
	el = q
x:
	aVj = m.G1
	aVk = *(*int32)(unsafe.Add(a, uint32(aVj)+uint32(_consts[0])))
	if aVk != 0 {
		goto jV
	}
	aaN = -1
jW:
	wF = aaN
	wG = el
	goto dg
jQ:
	aaQ = m.G1
	aaR = m.G6
	aaS = *(*int32)(unsafe.Add(a, uint32(aaR)))
	m.Env.PyErr_SetString(m, aaS, aaQ+122811)
	a = m.M
	wF = -1
	wG = c
	goto dg
jS:
	wK = *(*int32)(unsafe.Add(a, uint32(pc)))
	if 1073741823 < wK {
		goto jX
	}
	*(*int32)(unsafe.Add(a, uint32(pc))) = wK + 1
jX:
	wL = m.G1
	wM = m.Env.PyImport_AddModuleRef(m, wL+25047)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[2]))) = wM
	if wM == 0 {
		q = c
		r = rn
		s = 1
		goto c
	}
	wN = m.G1
	wO = m.Env.PyImport_AddModuleRef(m, wN+79762)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wN)+uint32(_consts[3]))) = wO
	if wO == 0 {
		q = c
		r = rn
		s = 1
		goto c
	}
	wP = 0
	ro = m.G1
	aaT = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[0])))
	aaU = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[2])))
	aaV = m.Env.PyObject_SetAttrString(m, aaT, ro+106005, aaU)
	a = m.M
	if !(wP <= aaV) {
		q = c
		r = wP
		s = 1
		goto c
	}
	aaW = m.G7
	rp = *(*int32)(unsafe.Add(a, uint32(aaW)))
	if rp&-65536 == 51314688 {
		goto jY
	}
	wQ = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(rp) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(rp)>>(uint(wQ)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	rq = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = rq + 47813
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = rq + 61814
	wR = c + 48
	aaX = m.Env.PyOS_snprintf(m, wR, int32(200), rq+92658, c+wQ)
	a = m.M
	wS = 1
	rr = 0
	aaY = m.Env.PyErr_WarnEx(m, rr, wR, wS)
	a = m.M
	if aaY < rr {
		q = c
		r = rr
		s = wS
		goto c
	}
jY:
	wT = 0
	aaZ = m.G1
	wU = m.Env.PyTuple_New(m, wT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aaZ)+uint32(_consts[4]))) = wU
	if wU == 0 {
		q = c
		r = wT
		s = 1
		goto c
	}
	wV = 0
	wW = m.G1
	wX = m.Env.PyBytes_FromStringAndSize(m, wW+125401, wV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[5]))) = wX
	if wX == 0 {
		q = c
		r = wV
		s = 1
		goto c
	}
	wY = 0
	wZ = m.G1
	w0 = m.Env.PyUnicode_FromStringAndSize(m, wZ+125401, wY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[6]))) = w0
	if w0 == 0 {
		q = c
		r = wY
		s = 1
		goto c
	}
	rs = 0
	az = m.Env.PyBytes_FromStringAndSize(m, rs, int32(10257))
	a = m.M
	if az == rs {
		q = c
		r = rs
		s = 1
		goto c
	}
	i7 = az + 16
	w1 = 0
	w2 = w1
	rt = w1
jZ:
	aa0 = m.G1
	aa1 = int32(*(*uint8)(unsafe.Add(a, uint32(aa0+293328+rt))))
	hJ = w2
	pd = aa1 | 65280
	fB = rt + 1
j0:
	if pd&1 == 0 {
		goto j1
	}
	aa2 = m.G1
	aa3 = int32(*(*uint8)(unsafe.Add(a, uint32(aa2+293328+fB))))
	*(*uint8)(unsafe.Add(a, uint32(i7+hJ))) = uint8(aa3)
	w3 = 1
	pf = hJ + w3
	pg = fB + w3
j2:
	if 10257 <= uint32(pf) {
		goto j3
	}
	if pd&512 == 0 {
		w2 = pf
		rt = pg
		goto jZ
	}
	hJ = pf
	pd = int32(uint32(pd) >> 1)
	fB = pg
	goto j0
j3:
	if pg != 5265 {
		goto j4
	}
	ry = 0
	rz = ry
	ph = ry
	rA = ry
j5:
	aa7 = m.G1
	aa8 = int32(*(*uint16)(unsafe.Add(a, uint32(aa7+291264+ph))))
	w7 = aa8 & 4095
	w8 = 0
	pi = m.Env.PyUnicode_DecodeUTF8(m, i7+rz, w7, w8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pi
	if pi == w8 {
		pj = pi
		goto dh
	}
	if uint32(rA) < 50 {
		pj = pi
		goto dh
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	aa9 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pj = aa9
dh:
	if pj != 0 {
		goto j6
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < w9 {
		goto di
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = xa
	if xa != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
di:
	q = c
	r = 0
	s = 1
	goto c
j1:
	w4 = fB + 2
	aa4 = m.G1
	w5 = aa4 + 293328 + fB
	w6 = int32(*(*int8)(unsafe.Add(a, uint32(w5))))
	ru = w6 & 255
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(w5+1))))
	if w6 <= -1 {
		goto j7
	}
	rv = w4
	pe = i8
	rw = ru
dj:
	rx = pe + 3
	if rx == 0 {
		goto j8
	}
	base.MemoryCopy(m, i7+hJ, i7+(hJ-(rw+pe))+-3, rx)
j8:
	pf = rx + hJ
	pg = rv
	goto j2
j7:
	if !(base.I32_extend8_s(i8) < 0) {
		rv = w4
		pe = i8 & 31
		rw = i8<<2&384 + ru
		goto dj
	}
	aa5 = m.G1
	aa6 = int32(*(*uint8)(unsafe.Add(a, uint32(aa5+293328+fB+2))))
	rv = fB + 3
	pe = aa6
	rw = i8<<7&16256 + ru
	goto dj
j4:
	aU8 = m.G1
	aU9 = m.G6
	aVa = *(*int32)(unsafe.Add(a, uint32(aU9)))
	m.Env.PyErr_SetString(m, aVa, aU8+90949)
	a = m.M
	wC = 0
	wD = 1
	aaH = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aaH {
		q = c
		r = wC
		s = wD
		goto c
	}
	aaI = aaH + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = aaI
	if aaI != 0 {
		q = c
		r = wC
		s = wD
		goto c
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	q = c
	r = wC
	s = wD
	goto c
j9:
	rB = xb
	pk = -408
ka:
	xd = m.G1
	abb = int32(*(*uint8)(unsafe.Add(a, uint32(xd+292912+pk+408))))
	xe = abb & 127
	xf = m.Env.PyBytes_FromStringAndSize(m, i7+rB, xe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xd+933860+pk+3372))) = xf
	if xf != 0 {
		goto kb
	}
	rC = 0
	rD = 1
	xg = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < xg {
		q = c
		r = rC
		s = rD
		goto c
	}
	xh = xg + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = xh
	if xh != 0 {
		q = c
		r = rC
		s = rD
		goto c
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	q = c
	r = rC
	s = rD
	goto c
j6:
	aba = m.G1
	*(*int32)(unsafe.Add(a, uint32(aba+933860+ph+1316))) = pj
	xb = rz + w7
	xc = rA + 1
	if xc != 412 {
		rz = xb
		ph = ph + 4
		rA = xc
		goto j5
	}
	goto j9
kc:
	xj = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < xj {
		goto dk
	}
	xk = xj + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = xk
	if xk != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
dk:
	rE = 1316
kd:
	bl = 0
	bm = 1
	abc = m.G1
	abd = *(*int32)(unsafe.Add(a, uint32(abc+933860+rE)))
	abe = m.Env.PyObject_Hash(m, abd)
	a = m.M
	if abe == -1 {
		q = c
		r = bl
		s = bm
		goto c
	}
	xl = rE + 4
	if xl != 3372 {
		rE = xl
		goto kd
	}
	abf = m.G1
	xm = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abf)+uint32(_consts[7]))) = xm
	if xm == 0 {
		q = c
		r = bl
		s = bm
		goto c
	}
	abg = m.G1
	xn = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[8]))) = xn
	if xn == 0 {
		q = c
		r = bl
		s = bm
		goto c
	}
	abh = m.G1
	xo = m.Env.PyLong_FromLong(m, int32(11))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abh)+uint32(_consts[9]))) = xo
	if xo == 0 {
		q = c
		r = bl
		s = bm
		goto c
	}
	abi = m.G1
	xp = m.Env.PyLong_FromLong(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abi)+uint32(_consts[10]))) = xp
	if xp == 0 {
		q = c
		r = bl
		s = bm
		goto c
	}
	abj = m.G1
	xq = m.Env.PyLong_FromLong(m, int32(13))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abj)+uint32(_consts[11]))) = xq
	if xq == 0 {
		q = c
		r = bl
		s = bm
		goto c
	}
	abk = m.G1
	xr = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abk)+uint32(_consts[12]))) = xr
	if xr == 0 {
		q = c
		r = bl
		s = bm
		goto c
	}
	abl = m.G1
	xs = m.Env.PyLong_FromLong(m, int32(15))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abl)+uint32(_consts[13]))) = xs
	if xs == 0 {
		q = c
		r = bl
		s = bm
		goto c
	}
	abm = m.G1
	xt = m.Env.PyLong_FromLong(m, int32(438))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abm)+uint32(_consts[14]))) = xt
	if xt == 0 {
		q = c
		r = bl
		s = bm
		goto c
	}
	abn = m.G1
	xu = m.Env.PyLong_FromLong(m, int32(511))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abn)+uint32(_consts[15]))) = xu
	if xu == 0 {
		q = c
		r = bl
		s = bm
		goto c
	}
	abo = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = abo
	xv = 1
	i9 = m.Env.PyTuple_Pack(m, xv, c)
	a = m.M
	if i9 == 0 {
		goto ke
	}
	xw = m.G1
	xx = Fn2289(m, 0, xw+689696, i9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xw)+uint32(_consts[16]))) = xx
	xy = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < xy {
		rF = xx
		goto kf
	}
	xz = xy + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = xz
	if xz != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
kg:
	abp = m.G1
	abq = *(*int32)(unsafe.Add(a, uint32(abp)+uint32(_consts[16])))
	rF = abq
kf:
	if rF != 0 {
		xA = rF
		goto dl
	}
ke:
	abr = m.Env.PyErr_Occurred(m)
	a = m.M
	if abr == 0 {
		goto kh
	}
	q = c
	r = 1
	s = xv
	goto c
kb:
	xi = pk + 4
	if xi != 0 {
		rB = rB + xe
		pk = xi
		goto ka
	}
	goto kc
dl:
	xB = m.G1
	xC = 0
	xD = Fn2289(m, xA, xB+689784, xC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xB)+uint32(_consts[17]))) = xD
	if xD == xC {
		goto ki
	}
	xE = m.G1
	xF = 0
	xG = Fn2289(m, xF, xE+689804, xF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[18]))) = xG
	if xG != 0 {
		goto kj
	}
ki:
	abu = m.Env.PyErr_Occurred(m)
	a = m.M
	if abu != 0 {
		goto a
	}
kj:
	abv = m.Env.PyErr_Occurred(m)
	a = m.M
	if abv != 0 {
		goto a
	}
	abw = m.Env.PyErr_Occurred(m)
	a = m.M
	if abw != 0 {
		goto a
	}
	abx = m.Env.PyErr_Occurred(m)
	a = m.M
	if abx != 0 {
		goto a
	}
	rG = m.G1
	aby = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[16])))
	xH = 0
	xI = Fn2289(m, aby, rG+690384, xH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[19]))) = xI
	if xI == xH {
		goto aM
	}
	xJ = m.G1
	rH = 0
	xK = Fn2289(m, rH, xJ+690404, rH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[20]))) = xK
	if xK == rH {
		goto aM
	}
	xL = m.G1
	rI = 0
	xM = Fn2289(m, rI, xL+690424, rI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[21]))) = xM
	if xM == rI {
		goto aM
	}
	xN = m.G1
	xO = 0
	xP = Fn2289(m, xO, xN+690444, xO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xN)+uint32(_consts[22]))) = xP
	if xP != 0 {
		goto kk
	}
aM:
	abz = m.Env.PyErr_Occurred(m)
	a = m.M
	if abz != 0 {
		goto a
	}
kk:
	rJ = m.G1
	abA = *(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[16])))
	xQ = Fn2289(m, abA, rJ+691152, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rJ)+uint32(_consts[23]))) = xQ
	if xQ != 0 {
		goto kl
	}
	abB = m.Env.PyErr_Occurred(m)
	a = m.M
	if abB != 0 {
		goto a
	}
kl:
	abC = m.G1
	abD = *(*int32)(unsafe.Add(a, uint32(abC)+uint32(_consts[24])))
	if abD == 0 {
		goto km
	}
	rK = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[0])))
	abF = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[25])))
	abG = *(*int32)(unsafe.Add(a, uint32(rK)+uint32(_consts[26])))
	abH = m.Env.PyObject_SetAttr(m, abE, abF, abG)
	a = m.M
	if abH < 0 {
		goto a
	}
km:
	rL = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if rL == 0 {
		goto a
	}
	abI = m.G1
	abJ = m.Env.PyDict_GetItemString(m, rL, abI+47813)
	a = m.M
	if abJ != 0 {
		goto kn
	}
	xR = m.G1
	abK = *(*int32)(unsafe.Add(a, uint32(xR)+uint32(_consts[0])))
	abL = m.Env.PyDict_SetItemString(m, rL, xR+47813, abK)
	a = m.M
	if abL < 0 {
		goto a
	}
kn:
	abM = Fn2290(m)
	a = m.M
	if abM < 0 {
		goto a
	}
	abN = Fn2291(m)
	a = m.M
	if abN < 0 {
		goto a
	}
	abO = Fn2292(m)
	a = m.M
	if abO < 0 {
		goto a
	}
	abP = Fn2293(m)
	a = m.M
	if abP < 0 {
		goto a
	}
	abQ = Fn2294(m)
	a = m.M
	if abQ < 0 {
		goto a
	}
	abR = Fn2295(m)
	a = m.M
	if abR < 0 {
		goto a
	}
	abS = Fn2296(m)
	a = m.M
	if abS < 0 {
		goto a
	}
	abT = Fn2297(m)
	a = m.M
	if abT < 0 {
		goto a
	}
	abU = Fn2298(m)
	a = m.M
	if abU < 0 {
		goto a
	}
	abV = Fn2299(m)
	a = m.M
	if abV < 0 {
		goto a
	}
	abW = Fn2300(m)
	a = m.M
	if abW < 0 {
		goto a
	}
	abX = Fn2301(m)
	a = m.M
	if abX < 0 {
		goto a
	}
	abY = Fn2302(m)
	a = m.M
	if abY < 0 {
		goto a
	}
	abZ = Fn2303(m)
	a = m.M
	if abZ < 0 {
		goto a
	}
	ab0 = Fn2304(m)
	a = m.M
	if ab0 < 0 {
		goto a
	}
	ab1 = Fn2305(m)
	a = m.M
	if ab1 < 0 {
		goto a
	}
	ab2 = Fn2306(m)
	a = m.M
	if ab2 < 0 {
		goto a
	}
	ab3 = Fn2307(m)
	a = m.M
	if ab3 < 0 {
		goto a
	}
	ab4 = Fn2308(m)
	a = m.M
	if ab4 < 0 {
		goto a
	}
	ab5 = Fn2309(m)
	a = m.M
	if ab5 < 0 {
		goto a
	}
	ab6 = Fn2310(m)
	a = m.M
	if ab6 < 0 {
		goto a
	}
	ab7 = Fn2311(m)
	a = m.M
	if ab7 < 0 {
		goto a
	}
	ab8 = Fn2312(m)
	a = m.M
	if ab8 < 0 {
		goto a
	}
	ab9 = Fn2313(m)
	a = m.M
	if ab9 < 0 {
		goto a
	}
	aca = Fn2314(m)
	a = m.M
	if aca < 0 {
		goto a
	}
	acb = Fn2315(m)
	a = m.M
	if acb < 0 {
		goto a
	}
	acc = Fn2316(m)
	a = m.M
	if acc < 0 {
		goto a
	}
	acd = Fn2317(m)
	a = m.M
	if acd < 0 {
		goto a
	}
	ace = Fn2318(m)
	a = m.M
	if ace < 0 {
		goto a
	}
	acf = Fn2319(m)
	a = m.M
	if acf < 0 {
		goto a
	}
	acg = Fn2320(m)
	a = m.M
	if acg < 0 {
		goto a
	}
	ach = Fn2321(m)
	a = m.M
	if ach < 0 {
		goto a
	}
	aci = Fn2322(m)
	a = m.M
	if aci < 0 {
		goto a
	}
	acj = Fn2323(m)
	a = m.M
	if acj < 0 {
		goto a
	}
	ack = Fn2324(m)
	a = m.M
	if ack < 0 {
		goto a
	}
	acl = Fn2325(m)
	a = m.M
	if acl < 0 {
		goto a
	}
	acm = Fn2326(m)
	a = m.M
	if acm < 0 {
		goto a
	}
	acn = Fn2327(m)
	a = m.M
	if acn < 0 {
		goto a
	}
	aco = Fn2328(m)
	a = m.M
	if aco < 0 {
		goto a
	}
	acp = Fn2329(m)
	a = m.M
	if acp < 0 {
		goto a
	}
	acq = Fn2330(m)
	a = m.M
	if acq < 0 {
		goto a
	}
	acr = Fn2331(m)
	a = m.M
	if acr < 0 {
		goto a
	}
	acs = Fn2332(m)
	a = m.M
	if acs < 0 {
		goto a
	}
	act = Fn2333(m)
	a = m.M
	if act < 0 {
		goto a
	}
	acu = Fn2334(m)
	a = m.M
	if acu < 0 {
		goto a
	}
	acv = Fn2335(m)
	a = m.M
	if acv < 0 {
		goto a
	}
	acw = Fn2336(m)
	a = m.M
	if acw < 0 {
		goto a
	}
	acx = Fn2337(m)
	a = m.M
	if acx < 0 {
		goto a
	}
	acy = Fn2338(m)
	a = m.M
	if acy < 0 {
		goto a
	}
	acz = Fn2339(m)
	a = m.M
	if acz < 0 {
		goto a
	}
	acA = Fn2340(m)
	a = m.M
	if acA < 0 {
		goto a
	}
	acB = Fn2341(m)
	a = m.M
	if acB < 0 {
		goto a
	}
	acC = Fn2342(m)
	a = m.M
	if acC < 0 {
		goto a
	}
	acD = Fn2343(m)
	a = m.M
	if acD < 0 {
		goto a
	}
	acE = Fn2344(m)
	a = m.M
	if acE < 0 {
		goto a
	}
	acF = Fn2345(m)
	a = m.M
	if acF < 0 {
		goto a
	}
	acG = Fn2346(m)
	a = m.M
	if acG < 0 {
		goto a
	}
	acH = Fn2347(m)
	a = m.M
	if acH < 0 {
		goto a
	}
	acI = Fn2348(m)
	a = m.M
	if acI < 0 {
		goto a
	}
	acJ = Fn2349(m)
	a = m.M
	if acJ < 0 {
		goto a
	}
	acK = Fn2350(m)
	a = m.M
	if acK < 0 {
		goto a
	}
	acL = Fn2351(m)
	a = m.M
	if acL < 0 {
		goto a
	}
	acM = Fn2352(m)
	a = m.M
	if acM < 0 {
		goto a
	}
	acN = Fn2353(m)
	a = m.M
	if acN < 0 {
		goto a
	}
	acO = Fn2354(m)
	a = m.M
	if acO < 0 {
		goto a
	}
	acP = Fn2355(m)
	a = m.M
	if acP < 0 {
		goto a
	}
	acQ = Fn2356(m)
	a = m.M
	if acQ < 0 {
		goto a
	}
	acR = Fn2357(m)
	a = m.M
	if acR < 0 {
		goto a
	}
	acS = Fn2358(m)
	a = m.M
	if acS < 0 {
		goto a
	}
	acT = Fn2359(m)
	a = m.M
	if acT < 0 {
		goto a
	}
	acU = Fn2360(m)
	a = m.M
	if acU < 0 {
		goto a
	}
	acV = Fn2361(m)
	a = m.M
	if acV < 0 {
		goto a
	}
	acW = Fn2362(m)
	a = m.M
	if acW < 0 {
		goto a
	}
	acX = Fn2363(m)
	a = m.M
	if acX < 0 {
		goto a
	}
	acY = Fn2364(m)
	a = m.M
	if acY < 0 {
		goto a
	}
	acZ = Fn2365(m)
	a = m.M
	if acZ < 0 {
		goto a
	}
	ac0 = Fn2366(m)
	a = m.M
	if ac0 < 0 {
		goto a
	}
	ac1 = Fn2367(m)
	a = m.M
	if ac1 < 0 {
		goto a
	}
	ay = 1
	ac2 = Fn2368(m)
	a = m.M
	if 0 <= ac2 {
		goto ko
	}
	q = c
	r = ay
	s = 1
	goto c
kh:
	abs = m.G1
	abt = *(*int32)(unsafe.Add(a, uint32(abs)+uint32(_consts[16])))
	xA = abt
	goto dl
a:
	aaG = 1
	q = c
	r = aaG
	s = aaG
	goto c
ko:
	ac3 = m.G1
	ac4 = *(*int32)(unsafe.Add(a, uint32(ac3)+uint32(_consts[27])))
	pl = 0
	hK = Fn2369(m, ac4, pl, pl, pl, pl)
	a = m.M
	if hK == 0 {
		q = c
		r = ay
		s = 3
		goto c
	}
	xS = 0
	xT = m.G1
	ac5 = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[1])))
	ac6 = *(*int32)(unsafe.Add(a, uint32(xT)+uint32(_consts[27])))
	ac7 = m.Env.PyDict_SetItem(m, ac5, ac6, hK)
	a = m.M
	if xS <= ac7 {
		goto kp
	}
	fy = hK
	fz = 3
	fA = xS
D:
	B = fy
	C = fz
	D = 0
	E = fA
e:
	P = B
	Q = C
	R = D
	S = E
	T = 0
h:
	F = P
	G = Q
	H = R
	I = S
	J = T
	K = 0
f:
	aam = 0
	t = F
	u = G
	v = H
	w = I
	x = aam
	y = aam
	z = J
	A = K
d:
	aan = 0
	f = t
	g = u
	h = v
	i = w
	j = aan
	k = aan
	l = x
	n = y
	o = z
	p = A
b:
	aao = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aao {
		goto dm
	}
	aap = aao + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aap
	if aap != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
dm:
	if k == 0 {
		iX = c
		iY = ay
		iZ = g
		i0 = h
		i1 = i
		i2 = j
		i3 = l
		i4 = n
		i5 = o
		i6 = p
		goto ah
	}
	ov = c
	ow = ay
	ox = g
	oy = h
	oz = i
	oA = j
	oB = k
	oC = l
	oD = n
	oE = o
	oF = p
dn:
	aaq = *(*int32)(unsafe.Add(a, uint32(oB)))
	if 1073741823 < aaq {
		iX = ov
		iY = ow
		iZ = ox
		i0 = oy
		i1 = oz
		i2 = oA
		i3 = oC
		i4 = oD
		i5 = oE
		i6 = oF
		goto ah
	}
	aar = aaq + -1
	*(*int32)(unsafe.Add(a, uint32(oB))) = aar
	if aar != 0 {
		iX = ov
		iY = ow
		iZ = ox
		i0 = oy
		i1 = oz
		i2 = oA
		i3 = oC
		i4 = oD
		i5 = oE
		i6 = oF
		goto ah
	}
	m.Env.X_Py_Dealloc(m, oB)
	a = m.M
	iX = ov
	iY = ow
	iZ = ox
	i0 = oy
	i1 = oz
	i2 = oA
	i3 = oC
	i4 = oD
	i5 = oE
	i6 = oF
ah:
	if i2 == 0 {
		oQ = iX
		oR = iY
		oS = iZ
		oT = i0
		oU = i1
		oV = i3
		oW = i4
		oX = i5
		oY = i6
		goto aN
	}
	oG = iX
	oH = iY
	oI = iZ
	oJ = i0
	oK = i1
	oL = i2
	oM = i3
	oN = i4
	oO = i5
	oP = i6
do:
	aas = *(*int32)(unsafe.Add(a, uint32(oL)))
	if 1073741823 < aas {
		oQ = oG
		oR = oH
		oS = oI
		oT = oJ
		oU = oK
		oV = oM
		oW = oN
		oX = oO
		oY = oP
		goto aN
	}
	aat = aas + -1
	*(*int32)(unsafe.Add(a, uint32(oL))) = aat
	if aat != 0 {
		oQ = oG
		oR = oH
		oS = oI
		oT = oJ
		oU = oK
		oV = oM
		oW = oN
		oX = oO
		oY = oP
		goto aN
	}
	m.Env.X_Py_Dealloc(m, oL)
	a = m.M
	oQ = oG
	oR = oH
	oS = oI
	oT = oJ
	oU = oK
	oV = oM
	oW = oN
	oX = oO
	oY = oP
aN:
	if oW == 0 {
		oZ = oQ
		o0 = oR
		o1 = oS
		o2 = oT
		o3 = oU
		hD = oV
		o4 = oX
		o5 = oY
		goto aO
	}
	q0 = oQ
	q1 = oR
	q2 = oS
	q3 = oT
	q4 = oU
	q5 = oV
	q6 = oW
	q7 = oX
	q8 = oY
kq:
	aau = *(*int32)(unsafe.Add(a, uint32(q6)))
	if 1073741823 < aau {
		oZ = q0
		o0 = q1
		o1 = q2
		o2 = q3
		o3 = q4
		hD = q5
		o4 = q7
		o5 = q8
		goto aO
	}
	aav = aau + -1
	*(*int32)(unsafe.Add(a, uint32(q6))) = aav
	if aav != 0 {
		oZ = q0
		o0 = q1
		o1 = q2
		o2 = q3
		o3 = q4
		hD = q5
		o4 = q7
		o5 = q8
		goto aO
	}
	m.Env.X_Py_Dealloc(m, q6)
	a = m.M
	oZ = q0
	o0 = q1
	o1 = q2
	o2 = q3
	o3 = q4
	hD = q5
	o4 = q7
	o5 = q8
aO:
	if hD == 0 {
		goto aP
	}
	aaw = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < aaw {
		goto aP
	}
	aax = aaw + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = aax
	if aax != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
aP:
	if o5 == 0 {
		o6 = oZ
		o7 = o0
		o8 = o1
		o9 = o2
		pa = o3
		pb = o4
		goto aQ
	}
	q9 = oZ
	ra = o0
	rb = o1
	rc = o2
	rd = o3
	re = o4
	rf = o5
kr:
	aay = *(*int32)(unsafe.Add(a, uint32(rf)))
	if 1073741823 < aay {
		o6 = q9
		o7 = ra
		o8 = rb
		o9 = rc
		pa = rd
		pb = re
		goto aQ
	}
	aaz = aay + -1
	*(*int32)(unsafe.Add(a, uint32(rf))) = aaz
	if aaz != 0 {
		o6 = q9
		o7 = ra
		o8 = rb
		o9 = rc
		pa = rd
		pb = re
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, rf)
	a = m.M
	o6 = q9
	o7 = ra
	o8 = rb
	o9 = rc
	pa = rd
	pb = re
aQ:
	if pb == 0 {
		hE = o6
		hF = o7
		hG = o8
		hH = o9
		hI = pa
		goto aR
	}
	rg = o6
	rh = o7
	ri = o8
	rj = o9
	rk = pa
	rl = pb
ks:
	aaA = *(*int32)(unsafe.Add(a, uint32(rl)))
	if 1073741823 < aaA {
		hE = rg
		hF = rh
		hG = ri
		hH = rj
		hI = rk
		goto aR
	}
	aaB = aaA + -1
	*(*int32)(unsafe.Add(a, uint32(rl))) = aaB
	if aaB != 0 {
		hE = rg
		hF = rh
		hG = ri
		hH = rj
		hI = rk
		goto aR
	}
	m.Env.X_Py_Dealloc(m, rl)
	a = m.M
	hE = rg
	hF = rh
	hG = ri
	hH = rj
	hI = rk
aR:
	if hH == 0 {
		goto aS
	}
	aaC = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < aaC {
		goto aS
	}
	aaD = aaC + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = aaD
	if aaD != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
aS:
	if hI == 0 {
		q = hE
		r = hF
		s = hG
		goto c
	}
	aaE = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < aaE {
		q = hE
		r = hF
		s = hG
		goto c
	}
	aaF = aaE + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = aaF
	if aaF != 0 {
		q = hE
		r = hF
		s = hG
		goto c
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
	q = hE
	r = hF
	s = hG
	goto c
kp:
	xU = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < xU {
		goto dp
	}
	xV = xU + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = xV
	if xV != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
dp:
	ja = 0
	ac8 = m.G1
	ac9 = *(*int32)(unsafe.Add(a, uint32(ac8)+uint32(_consts[28])))
	hL = Fn2369(m, ac9, ja, ja, ja, ja)
	a = m.M
	if hL == 0 {
		q = c
		r = ay
		s = 4
		goto c
	}
	xW = m.G1
	ada = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[1])))
	adb = *(*int32)(unsafe.Add(a, uint32(xW)+uint32(_consts[28])))
	adc = m.Env.PyDict_SetItem(m, ada, adb, hL)
	a = m.M
	if !(0 <= adc) {
		fy = hL
		fz = 4
		fA = ja
		goto D
	}
	xX = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < xX {
		goto dq
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = xY
	if xY != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
dq:
	jb = 0
	add = m.G1
	ade = *(*int32)(unsafe.Add(a, uint32(add)+uint32(_consts[29])))
	hM = Fn2369(m, ade, jb, jb, jb, jb)
	a = m.M
	if hM == 0 {
		q = c
		r = ay
		s = 5
		goto c
	}
	xZ = m.G1
	adf = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[1])))
	adg = *(*int32)(unsafe.Add(a, uint32(xZ)+uint32(_consts[29])))
	adh = m.Env.PyDict_SetItem(m, adf, adg, hM)
	a = m.M
	if !(0 <= adh) {
		fy = hM
		fz = 5
		fA = jb
		goto D
	}
	x0 = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < x0 {
		goto dr
	}
	x1 = x0 + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = x1
	if x1 != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
dr:
	jc = m.G1
	adi = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = adi
	adj = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = adj
	aVl = *(*int64)(unsafe.Add(a, uint32(jc)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aVl
	adk = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = adk
	rM = 0
	adl = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[34])))
	ak = Fn2369(m, adl, c+48, 5, rM, rM)
	a = m.M
	if ak == 0 {
		q = c
		r = ay
		s = 6
		goto c
	}
	jd = m.G1
	x2 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[33])))
	x3 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[35])))
	x4 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[32])))
	x5 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[31])))
	cq = 6
	x6 = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[30])))
	hN = Fn2370(m, ak, x6)
	a = m.M
	if hN == 0 {
		qX = ak
		qY = cq
		qZ = rM
		goto ai
	}
	x7 = 0
	adm = m.G1
	adn = *(*int32)(unsafe.Add(a, uint32(adm)+uint32(_consts[1])))
	ado = m.Env.PyDict_SetItem(m, adn, x6, hN)
	a = m.M
	if ado < x7 {
		aak = hN
		aal = x7
		goto ds
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < x8 {
		goto dt
	}
	x9 = x8 + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = x9
	if x9 != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
dt:
	hO = Fn2370(m, ak, x5)
	a = m.M
	if hO == 0 {
		bj = ak
		bk = cq
		goto q
	}
	ya = 0
	adp = m.G1
	adq = *(*int32)(unsafe.Add(a, uint32(adp)+uint32(_consts[1])))
	adr = m.Env.PyDict_SetItem(m, adq, x5, hO)
	a = m.M
	if adr < ya {
		aak = hO
		aal = ya
		goto ds
	}
	yb = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < yb {
		goto du
	}
	yc = yb + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = yc
	if yc != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
du:
	hP = Fn2370(m, ak, x4)
	a = m.M
	if hP == 0 {
		bj = ak
		bk = cq
		goto q
	}
	yd = 0
	ads = m.G1
	adt = *(*int32)(unsafe.Add(a, uint32(ads)+uint32(_consts[1])))
	adu = m.Env.PyDict_SetItem(m, adt, x4, hP)
	a = m.M
	if adu < yd {
		oq = ak
		or = cq
		os = hP
		ot = yd
		goto L
	}
	ye = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < ye {
		goto dv
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = yf
	if yf != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
dv:
	hQ = Fn2370(m, ak, x3)
	a = m.M
	if hQ == 0 {
		bj = ak
		bk = cq
		goto q
	}
	yg = 0
	adv = m.G1
	adw = *(*int32)(unsafe.Add(a, uint32(adv)+uint32(_consts[1])))
	adx = m.Env.PyDict_SetItem(m, adw, x3, hQ)
	a = m.M
	if adx < yg {
		oq = ak
		or = cq
		os = hQ
		ot = yg
		goto L
	}
	yh = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < yh {
		goto dw
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = yi
	if yi != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
dw:
	hR = Fn2370(m, ak, x2)
	a = m.M
	if hR == 0 {
		bj = ak
		bk = cq
		goto q
	}
	ady = m.G1
	adz = *(*int32)(unsafe.Add(a, uint32(ady)+uint32(_consts[1])))
	adA = m.Env.PyDict_SetItem(m, adz, x2, hR)
	a = m.M
	if 0 <= adA {
		goto kt
	}
	fC = 0
	f = ak
	g = cq
	h = fC
	i = fC
	j = fC
	k = hR
	l = fC
	n = fC
	o = fC
	p = fC
	goto b
ai:
	ou = 0
	t = qX
	u = qY
	v = ou
	w = ou
	x = qZ
	y = ou
	z = ou
	A = ou
	goto d
ds:
	iW = 0
	f = ak
	g = cq
	h = iW
	i = iW
	j = iW
	k = aak
	l = aal
	n = iW
	o = iW
	p = iW
	goto b
q:
	fy = bj
	fz = bk
	fA = 0
	goto D
L:
	iV = 0
	f = oq
	g = or
	h = iV
	i = iV
	j = iV
	k = os
	l = iV
	n = ot
	o = iV
	p = iV
	goto b
kt:
	yj = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < yj {
		goto dx
	}
	yk = yj + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = yk
	if yk != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
dx:
	yl = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < yl {
		goto dy
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ym
	if ym != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
dy:
	yn = m.G1
	adB = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = adB
	rN = 0
	adC = *(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[37])))
	fD = Fn2369(m, adC, c+48, 1, rN, rN)
	a = m.M
	if fD == 0 {
		q = c
		r = 1
		s = 13
		goto c
	}
	yo = 13
	adD = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(adD)+uint32(_consts[36])))
	hS = Fn2370(m, fD, yp)
	a = m.M
	if hS == 0 {
		iS = fD
		iT = yo
		iU = rN
		goto I
	}
	adE = m.G1
	adF = *(*int32)(unsafe.Add(a, uint32(adE)+uint32(_consts[1])))
	adG = m.Env.PyDict_SetItem(m, adF, yp, hS)
	a = m.M
	if 0 <= adG {
		goto ku
	}
	fE = 0
	f = fD
	g = yo
	h = fE
	i = fE
	j = fE
	k = hS
	l = fE
	n = fE
	o = fE
	p = fE
	goto b
dz:
	t = aad
	u = aae
	v = aaf
	w = aag
	x = 0
	y = aah
	z = aai
	A = aaj
	goto d
I:
	qW = 0
	aad = iS
	aae = iT
	aaf = qW
	aag = qW
	aah = iU
	aai = qW
	aaj = qW
	goto dz
ku:
	yq = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < yq {
		goto dA
	}
	yr = yq + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = yr
	if yr != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
dA:
	ys = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < ys {
		goto dB
	}
	yt = ys + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = yt
	if yt != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
dB:
	yu = m.G1
	adH = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = adH
	rO = 0
	adI = *(*int32)(unsafe.Add(a, uint32(yu)+uint32(_consts[39])))
	fF = Fn2369(m, adI, c+48, 1, rO, rO)
	a = m.M
	if fF == 0 {
		q = c
		r = 1
		s = 14
		goto c
	}
	yv = 14
	adJ = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(adJ)+uint32(_consts[38])))
	hT = Fn2370(m, fF, yw)
	a = m.M
	if hT == 0 {
		iS = fF
		iT = yv
		iU = rO
		goto I
	}
	adK = m.G1
	adL = *(*int32)(unsafe.Add(a, uint32(adK)+uint32(_consts[1])))
	adM = m.Env.PyDict_SetItem(m, adL, yw, hT)
	a = m.M
	if !(0 <= adM) {
		fG = 0
		f = fF
		g = yv
		h = fG
		i = fG
		j = fG
		k = hT
		l = fG
		n = fG
		o = fG
		p = fG
		goto b
	}
	yx = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < yx {
		goto dC
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = yy
	if yy != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
dC:
	yz = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < yz {
		goto dD
	}
	yA = yz + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = yA
	if yA != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
dD:
	yB = m.G1
	adN = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = adN
	rP = 0
	adO = *(*int32)(unsafe.Add(a, uint32(yB)+uint32(_consts[27])))
	fH = Fn2369(m, adO, c+48, 1, rP, rP)
	a = m.M
	if fH == 0 {
		q = c
		r = 1
		s = 15
		goto c
	}
	yC = 15
	adP = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(adP)+uint32(_consts[40])))
	hU = Fn2370(m, fH, yD)
	a = m.M
	if hU == 0 {
		iS = fH
		iT = yC
		iU = rP
		goto I
	}
	adQ = m.G1
	adR = *(*int32)(unsafe.Add(a, uint32(adQ)+uint32(_consts[1])))
	adS = m.Env.PyDict_SetItem(m, adR, yD, hU)
	a = m.M
	if !(0 <= adS) {
		fI = 0
		f = fH
		g = yC
		h = fI
		i = fI
		j = fI
		k = hU
		l = fI
		n = fI
		o = fI
		p = fI
		goto b
	}
	yE = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < yE {
		goto dE
	}
	yF = yE + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = yF
	if yF != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
dE:
	yG = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < yG {
		goto dF
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = yH
	if yH != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
dF:
	em = m.G1
	adT = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = adT
	adU = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = adU
	aVm = *(*int64)(unsafe.Add(a, uint32(em)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aVm
	adV = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = adV
	aVn = *(*int64)(unsafe.Add(a, uint32(em)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = aVn
	adW = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = adW
	adX = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = adX
	adY = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[48])))
	yI = 0
	hV = Fn2369(m, adY, c+48, 9, yI, yI)
	a = m.M
	if hV == 0 {
		q = c
		r = 1
		s = 16
		goto c
	}
	fJ = m.G1
	adZ = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = adZ
	ad0 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ad0
	aVo = *(*int64)(unsafe.Add(a, uint32(fJ)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aVo
	ad1 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ad1
	aVp = *(*int64)(unsafe.Add(a, uint32(fJ)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = aVp
	ad2 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ad2
	ad3 = *(*int32)(unsafe.Add(a, uint32(fJ)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ad3
	rQ = 0
kv:
	yJ = *(*int32)(unsafe.Add(a, uint32(c+48+rQ)))
	hW = Fn2370(m, hV, yJ)
	a = m.M
	if hW == 0 {
		goto dG
	}
	ad4 = m.G1
	ad5 = *(*int32)(unsafe.Add(a, uint32(ad4)+uint32(_consts[1])))
	ad6 = m.Env.PyDict_SetItem(m, ad5, yJ, hW)
	a = m.M
	if ad6 < 0 {
		goto dG
	}
	yK = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < yK {
		goto dH
	}
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = yL
	if yL != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
dH:
	yM = rQ + 4
	if yM != 36 {
		rQ = yM
		goto kv
	}
	yN = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < yN {
		goto dI
	}
	yO = yN + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = yO
	if yO != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
dI:
	rR = m.G1
	ad7 = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad7
	ad8 = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[50])))
	ad9 = *(*int32)(unsafe.Add(a, uint32(rR)+uint32(_consts[51])))
	fK = Fn2369(m, ad8, c+48, 1, ad9, 2)
	a = m.M
	if fK != 0 {
		goto kw
	}
	q = c
	r = 1
	s = 28
	goto c
dJ:
	wB = 0
	ov = c
	ow = ay
	ox = Z7
	oy = wB
	oz = wB
	oA = Z8
	oB = Z9
	oC = aaa
	oD = aab
	oE = wB
	oF = aac
	goto dn
aj:
	Z6 = 0
	Z7 = qS
	Z8 = qT
	Z9 = qU
	aaa = Z6
	aab = qV
	aac = Z6
	goto dJ
dK:
	qS = Z4
	qT = zj
	qU = Z5
	qV = 0
	goto aj
aT:
	iR = 0
	f = wx
	g = wy
	h = iR
	i = wz
	j = iR
	k = wA
	l = iR
	n = iR
	o = iR
	p = iR
	goto b
dL:
	zU = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < zU {
		goto dM
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = zV
	if zV != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
dM:
	if zT == 0 {
		goto kx
	}
	zW = m.G1
	aff = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aff
	rY = 0
	afg = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[53])))
	fY = Fn2369(m, afg, c+48, 1, rY, rY)
	a = m.M
	if fY != 0 {
		goto ky
	}
	q = c
	r = 1
	s = 42
	goto c
dG:
	wx = hV
	wy = 16
	wz = 0
	wA = hW
	goto aT
kw:
	yP = 28
	aea = m.G1
	yQ = *(*int32)(unsafe.Add(a, uint32(aea)+uint32(_consts[49])))
	hX = Fn2370(m, fK, yQ)
	a = m.M
	if hX == 0 {
		bj = fK
		bk = yP
		goto q
	}
	aeb = m.G1
	aec = *(*int32)(unsafe.Add(a, uint32(aeb)+uint32(_consts[1])))
	aed = m.Env.PyDict_SetItem(m, aec, yQ, hX)
	a = m.M
	if !(0 <= aed) {
		fL = 0
		f = fK
		g = yP
		h = fL
		i = fL
		j = fL
		k = hX
		l = fL
		n = fL
		o = fL
		p = fL
		goto b
	}
	yR = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < yR {
		goto dN
	}
	yS = yR + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = yS
	if yS != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
dN:
	yT = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < yT {
		goto dO
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = yU
	if yU != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
dO:
	rS = m.G1
	aee = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aee
	aef = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[55])))
	aeg = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[56])))
	fM = Fn2369(m, aef, c+48, 1, aeg, 2)
	a = m.M
	if fM == 0 {
		q = c
		r = 1
		s = 29
		goto c
	}
	yV = 29
	aeh = m.G1
	yW = *(*int32)(unsafe.Add(a, uint32(aeh)+uint32(_consts[54])))
	hY = Fn2370(m, fM, yW)
	a = m.M
	if hY == 0 {
		bj = fM
		bk = yV
		goto q
	}
	aei = m.G1
	aej = *(*int32)(unsafe.Add(a, uint32(aei)+uint32(_consts[1])))
	aek = m.Env.PyDict_SetItem(m, aej, yW, hY)
	a = m.M
	if !(0 <= aek) {
		fN = 0
		f = fM
		g = yV
		h = fN
		i = fN
		j = fN
		k = hY
		l = fN
		n = fN
		o = fN
		p = fN
		goto b
	}
	yX = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < yX {
		goto dP
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = yY
	if yY != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
dP:
	yZ = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < yZ {
		goto dQ
	}
	y0 = yZ + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = y0
	if y0 != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
dQ:
	rT = m.G1
	ael = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ael
	aem = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[58])))
	y1 = 1
	aen = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[59])))
	fO = Fn2369(m, aem, c+48, y1, aen, y1)
	a = m.M
	if fO == 0 {
		q = c
		r = 1
		s = 30
		goto c
	}
	y2 = 30
	aeo = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(aeo)+uint32(_consts[57])))
	hZ = Fn2370(m, fO, y3)
	a = m.M
	if hZ == 0 {
		bj = fO
		bk = y2
		goto q
	}
	aep = m.G1
	aeq = *(*int32)(unsafe.Add(a, uint32(aep)+uint32(_consts[1])))
	aer = m.Env.PyDict_SetItem(m, aeq, y3, hZ)
	a = m.M
	if !(0 <= aer) {
		fP = 0
		f = fO
		g = y2
		h = fP
		i = fP
		j = fP
		k = hZ
		l = fP
		n = fP
		o = fP
		p = fP
		goto b
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < y4 {
		goto dR
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = y5
	if y5 != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
dR:
	y6 = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < y6 {
		goto dS
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = y7
	if y7 != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
dS:
	rU = m.G1
	aes = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aes
	aet = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[61])))
	y8 = 1
	aeu = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[62])))
	fQ = Fn2369(m, aet, c+48, y8, aeu, y8)
	a = m.M
	if fQ == 0 {
		q = c
		r = 1
		s = 31
		goto c
	}
	y9 = 31
	aev = m.G1
	za = *(*int32)(unsafe.Add(a, uint32(aev)+uint32(_consts[60])))
	h0 = Fn2370(m, fQ, za)
	a = m.M
	if h0 == 0 {
		bj = fQ
		bk = y9
		goto q
	}
	aew = m.G1
	aex = *(*int32)(unsafe.Add(a, uint32(aew)+uint32(_consts[1])))
	aey = m.Env.PyDict_SetItem(m, aex, za, h0)
	a = m.M
	if !(0 <= aey) {
		fR = 0
		f = fQ
		g = y9
		h = fR
		i = fR
		j = fR
		k = h0
		l = fR
		n = fR
		o = fR
		p = fR
		goto b
	}
	zb = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < zb {
		goto dT
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = zc
	if zc != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
dT:
	zd = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < zd {
		goto dU
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = ze
	if ze != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
dU:
	aez = m.G1
	aeA = *(*int32)(unsafe.Add(a, uint32(aez)+uint32(_consts[29])))
	en = Fn2371(m, aeA)
	a = m.M
	if en == 0 {
		q = c
		r = 1
		s = 33
		goto c
	}
	aeB = m.G1
	zf = *(*int32)(unsafe.Add(a, uint32(aeB)+uint32(_consts[63])))
	aeC = *(*int32)(unsafe.Add(a, uint32(en)+4))
	zg = *(*int32)(unsafe.Add(a, uint32(aeC)+72))
	if zg == 0 {
		goto kz
	}
	aeD = m.T0[zg].(func(*base.Module, int32, int32) int32)(m, en, zf)
	a = m.M
	fS = aeD
kA:
	if fS != 0 {
		goto kB
	}
	fy = en
	fz = 33
	fA = 0
	goto D
kz:
	aeE = m.Env.PyObject_GetAttr(m, en, zf)
	a = m.M
	fS = aeE
	goto kA
kB:
	zh = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < zh {
		goto dV
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = zi
	if zi != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
dV:
	zj = 0
	aeF = m.G1
	aeG = *(*int32)(unsafe.Add(a, uint32(aeF)+uint32(_consts[64])))
	aeH = m.Env.PyObject_RichCompare(m, fS, aeG, int32(5))
	a = m.M
	zk = Fn2372(m, aeH)
	a = m.M
	if !(zj <= zk) {
		Z4 = 33
		Z5 = fS
		goto dK
	}
	zl = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < zl {
		goto dW
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = zm
	if zm != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
dW:
	if zk == 0 {
		goto kC
	}
	zn = m.G1
	aeI = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aeI
	rV = 0
	aeJ = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[48])))
	fT = Fn2369(m, aeJ, c+48, 1, rV, rV)
	a = m.M
	if fT != 0 {
		goto kD
	}
	q = c
	r = 1
	s = 34
	goto c
M:
	aeU = m.G1
	aeV = *(*int32)(unsafe.Add(a, uint32(aeU)+uint32(_consts[29])))
	eo = Fn2371(m, aeV)
	a = m.M
	if eo != 0 {
		goto kE
	}
	q = c
	r = 1
	s = 38
	goto c
dX:
	m.Env.X_Py_Dealloc(m, zB)
	a = m.M
	goto M
kC:
	zu = m.G1
	aeO = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aeO
	rW = 0
	aeP = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[66])))
	fU = Fn2369(m, aeP, c+48, 1, rW, rW)
	a = m.M
	if fU != 0 {
		goto kF
	}
	q = c
	r = 1
	s = 36
	goto c
kD:
	aeK = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(aeK)+uint32(_consts[65])))
	h1 = Fn2370(m, fT, zo)
	a = m.M
	if h1 == 0 {
		qS = 34
		qT = 0
		qU = fT
		qV = rV
		goto aj
	}
	zp = 0
	aeL = m.G1
	aeM = *(*int32)(unsafe.Add(a, uint32(aeL)+uint32(_consts[1])))
	aeN = m.Env.PyDict_SetItem(m, aeM, zo, h1)
	a = m.M
	if !(zp <= aeN) {
		wx = h1
		wy = 34
		wz = zp
		wA = fT
		goto aT
	}
	zq = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < zq {
		goto dY
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = zr
	if zr != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
dY:
	zs = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < zs {
		goto M
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = zt
	if zt == 0 {
		zB = fT
		goto dX
	}
	goto M
kF:
	aeQ = m.G1
	zv = *(*int32)(unsafe.Add(a, uint32(aeQ)+uint32(_consts[65])))
	h2 = Fn2370(m, fU, zv)
	a = m.M
	if h2 == 0 {
		qS = 36
		qT = 0
		qU = fU
		qV = rW
		goto aj
	}
	zw = 0
	aeR = m.G1
	aeS = *(*int32)(unsafe.Add(a, uint32(aeR)+uint32(_consts[1])))
	aeT = m.Env.PyDict_SetItem(m, aeS, zv, h2)
	a = m.M
	if !(zw <= aeT) {
		wx = h2
		wy = 36
		wz = zw
		wA = fU
		goto aT
	}
	zx = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < zx {
		goto dZ
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = zy
	if zy != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
dZ:
	zz = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < zz {
		goto M
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = zA
	if zA != 0 {
		goto M
	}
	zB = fU
	goto dX
kE:
	aeW = m.G1
	zC = *(*int32)(unsafe.Add(a, uint32(aeW)+uint32(_consts[63])))
	aeX = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	zD = *(*int32)(unsafe.Add(a, uint32(aeX)+72))
	if zD == 0 {
		goto kG
	}
	aeY = m.T0[zD].(func(*base.Module, int32, int32) int32)(m, eo, zC)
	a = m.M
	fV = aeY
kH:
	if fV != 0 {
		goto kI
	}
	Z4 = 38
	Z5 = eo
	goto dK
kG:
	aeZ = m.Env.PyObject_GetAttr(m, eo, zC)
	a = m.M
	fV = aeZ
	goto kH
kI:
	zE = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < zE {
		goto d0
	}
	zF = zE + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = zF
	if zF != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
d0:
	zG = 0
	ae0 = m.G1
	ae1 = *(*int32)(unsafe.Add(a, uint32(ae0)+uint32(_consts[67])))
	ae2 = m.Env.PyObject_RichCompare(m, fV, ae1, int32(5))
	a = m.M
	zH = Fn2372(m, ae2)
	a = m.M
	if !(zG <= zH) {
		fy = fV
		fz = 38
		fA = zG
		goto D
	}
	zI = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < zI {
		goto d1
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = zJ
	if zJ != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
d1:
	if zH == 0 {
		goto ak
	}
	zK = m.G1
	ae3 = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ae3
	rX = 0
	ae4 = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[69])))
	fW = Fn2369(m, ae4, c+48, 1, rX, rX)
	a = m.M
	if fW != 0 {
		goto kJ
	}
	q = c
	r = 1
	s = 39
	goto c
ak:
	ae9 = m.G1
	afa = *(*int32)(unsafe.Add(a, uint32(ae9)+uint32(_consts[42])))
	bn = Fn2371(m, afa)
	a = m.M
	if bn != 0 {
		goto kK
	}
	q = c
	r = 1
	s = 41
	goto c
kJ:
	zL = 39
	ae5 = m.G1
	zM = *(*int32)(unsafe.Add(a, uint32(ae5)+uint32(_consts[68])))
	h3 = Fn2370(m, fW, zM)
	a = m.M
	if h3 == 0 {
		iS = fW
		iT = zL
		iU = rX
		goto I
	}
	ae6 = m.G1
	ae7 = *(*int32)(unsafe.Add(a, uint32(ae6)+uint32(_consts[1])))
	ae8 = m.Env.PyDict_SetItem(m, ae7, zM, h3)
	a = m.M
	if !(0 <= ae8) {
		fX = 0
		f = fW
		g = zL
		h = fX
		i = fX
		j = fX
		k = h3
		l = fX
		n = fX
		o = fX
		p = fX
		goto b
	}
	zN = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < zN {
		goto d2
	}
	zO = zN + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = zO
	if zO != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
d2:
	zP = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < zP {
		goto ak
	}
	zQ = zP + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = zQ
	if zQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
	goto ak
kK:
	afb = m.G31
	if bn == afb {
		goto d3
	}
	afc = m.G30
	if bn == afc {
		goto d3
	}
	afd = m.G5
	if bn != afd {
		goto kL
	}
d3:
	afe = m.G31
	zT = base.B2i32(bn == afe)
	goto dL
kL:
	zR = 0
	zS = m.Env.PyObject_IsTrue(m, bn)
	a = m.M
	if zR <= zS {
		zT = zS
		goto dL
	}
	fy = bn
	fz = 41
	fA = zR
	goto D
al:
	afQ = m.G1
	afR = *(*int32)(unsafe.Add(a, uint32(afQ)+uint32(_consts[46])))
	h9 = Fn2371(m, afR)
	a = m.M
	if h9 != 0 {
		goto kM
	}
	q = c
	r = 1
	s = 49
	goto c
kx:
	po = 46
	r0 = m.G1
	afA = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[1])))
	afB = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[70])))
	afC = *(*int32)(unsafe.Add(a, uint32(r0)+uint32(_consts[71])))
	afD = m.Env.PyDict_SetItem(m, afA, afB, afC)
	a = m.M
	if 0 <= afD {
		goto kN
	}
	q = c
	r = 1
	s = po
	goto c
ky:
	zX = 42
	afh = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(afh)+uint32(_consts[52])))
	h4 = Fn2370(m, fY, zY)
	a = m.M
	if h4 == 0 {
		iS = fY
		iT = zX
		iU = rY
		goto I
	}
	afi = m.G1
	afj = *(*int32)(unsafe.Add(a, uint32(afi)+uint32(_consts[1])))
	afk = m.Env.PyDict_SetItem(m, afj, zY, h4)
	a = m.M
	if !(0 <= afk) {
		fZ = 0
		f = fY
		g = zX
		h = fZ
		i = fZ
		j = fZ
		k = h4
		l = fZ
		n = fZ
		o = fZ
		p = fZ
		goto b
	}
	zZ = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < zZ {
		goto d4
	}
	z0 = zZ + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = z0
	if z0 != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
d4:
	z1 = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < z1 {
		goto d5
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = z2
	if z2 != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
d5:
	pm = m.G1
	aVq = *(*int64)(unsafe.Add(a, uint32(pm)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aVq
	afl = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = afl
	afm = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = afm
	rZ = 0
	afn = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[74])))
	aw = Fn2369(m, afn, c+48, 4, rZ, rZ)
	a = m.M
	if aw == 0 {
		q = c
		r = 1
		s = 44
		goto c
	}
	pn = m.G1
	z3 = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[73])))
	z4 = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[70])))
	z5 = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[75])))
	ep = 44
	z6 = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[72])))
	h5 = Fn2370(m, aw, z6)
	a = m.M
	if h5 == 0 {
		iS = aw
		iT = ep
		iU = rZ
		goto I
	}
	z7 = 0
	afo = m.G1
	afp = *(*int32)(unsafe.Add(a, uint32(afo)+uint32(_consts[1])))
	afq = m.Env.PyDict_SetItem(m, afp, z6, h5)
	a = m.M
	if afq < z7 {
		oq = aw
		or = ep
		os = h5
		ot = z7
		goto L
	}
	z8 = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < z8 {
		goto d6
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = z9
	if z9 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
d6:
	h6 = Fn2370(m, aw, z5)
	a = m.M
	if h6 == 0 {
		bj = aw
		bk = ep
		goto q
	}
	Aa = 0
	afr = m.G1
	afs = *(*int32)(unsafe.Add(a, uint32(afr)+uint32(_consts[1])))
	aft = m.Env.PyDict_SetItem(m, afs, z5, h6)
	a = m.M
	if aft < Aa {
		oq = aw
		or = ep
		os = h6
		ot = Aa
		goto L
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < Ab {
		goto d7
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = Ac
	if Ac != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
d7:
	h7 = Fn2370(m, aw, z4)
	a = m.M
	if h7 == 0 {
		bj = aw
		bk = ep
		goto q
	}
	Ad = 0
	afu = m.G1
	afv = *(*int32)(unsafe.Add(a, uint32(afu)+uint32(_consts[1])))
	afw = m.Env.PyDict_SetItem(m, afv, z4, h7)
	a = m.M
	if afw < Ad {
		oq = aw
		or = ep
		os = h7
		ot = Ad
		goto L
	}
	Ae = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < Ae {
		goto d8
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = Af
	if Af != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
d8:
	h8 = Fn2370(m, aw, z3)
	a = m.M
	if h8 == 0 {
		bj = aw
		bk = ep
		goto q
	}
	afx = m.G1
	afy = *(*int32)(unsafe.Add(a, uint32(afx)+uint32(_consts[1])))
	afz = m.Env.PyDict_SetItem(m, afy, z3, h8)
	a = m.M
	if !(0 <= afz) {
		f0 = 0
		f = aw
		g = ep
		h = f0
		i = f0
		j = f0
		k = h8
		l = f0
		n = f0
		o = f0
		p = f0
		goto b
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < Ag {
		goto d9
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = Ah
	if Ah != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
d9:
	Ai = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Ai {
		goto al
	}
	Aj = Ai + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Aj
	if Aj != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto al
kN:
	r1 = m.G1
	afE = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[1])))
	afF = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[72])))
	afG = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[71])))
	afH = m.Env.PyDict_SetItem(m, afE, afF, afG)
	a = m.M
	if !(0 <= afH) {
		q = c
		r = 1
		s = po
		goto c
	}
	r2 = m.G1
	afI = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[1])))
	afJ = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[75])))
	afK = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[71])))
	afL = m.Env.PyDict_SetItem(m, afI, afJ, afK)
	a = m.M
	if !(0 <= afL) {
		q = c
		r = 1
		s = po
		goto c
	}
	r3 = m.G1
	afM = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[1])))
	afN = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[73])))
	afO = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[71])))
	afP = m.Env.PyDict_SetItem(m, afM, afN, afO)
	a = m.M
	if 0 <= afP {
		goto al
	}
	q = c
	r = 1
	s = po
	goto c
kM:
	r4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = r4
	r5 = m.G1
	afS = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = afS
	afT = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = afT
	f1 = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[78])))
	if f1 == r4 {
		Ap = h9
		goto kO
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < Ak {
		goto kP
	}
	*(*int32)(unsafe.Add(a, uint32(f1))) = Ak + 1
kP:
	ia = m.Env.PyObject_Vectorcall(m, h9, c+52, int32(-2147483647), f1)
	a = m.M
	Al = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < Al {
		goto ea
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = Am
	if Am != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
ea:
	An = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < An {
		goto eb
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = Ao
	if Ao != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
eb:
	if ia != 0 {
		goto kQ
	}
	Ap = 0
kO:
	je = 0
	iX = c
	iY = ay
	iZ = 49
	i0 = je
	i1 = je
	i2 = Ap
	i3 = je
	i4 = r4
	i5 = je
	i6 = je
	goto ah
kQ:
	ib = 0
	Aq = m.G1
	afU = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[1])))
	afV = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[76])))
	afW = m.Env.PyDict_SetItem(m, afU, afV, ia)
	a = m.M
	if !(ib <= afW) {
		fy = ia
		fz = 49
		fA = ib
		goto D
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < Ar {
		goto ec
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = As
	if As != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
ec:
	afX = m.G1
	afY = *(*int32)(unsafe.Add(a, uint32(afX)+uint32(_consts[54])))
	cr = Fn2371(m, afY)
	a = m.M
	if cr == 0 {
		q = c
		r = 1
		s = 52
		goto c
	}
	pp = 52
	afZ = m.G1
	af0 = *(*int32)(unsafe.Add(a, uint32(afZ)+uint32(_consts[79])))
	f2 = Fn2371(m, af0)
	a = m.M
	if f2 == 0 {
		ZX = cr
		ZY = pp
		ZZ = ib
		goto ed
	}
	af1 = m.G1
	af2 = *(*int32)(unsafe.Add(a, uint32(af1)+uint32(_consts[80])))
	ic = Fn2371(m, af2)
	a = m.M
	if ic == 0 {
		ws = cr
		wt = pp
		wu = ib
		wv = f2
		goto aU
	}
	id = Fn2373(m, f2, ic)
	a = m.M
	if id == 0 {
		ZP = cr
		ZQ = pp
		ZR = ib
		ZS = f2
		ZT = ic
		goto ee
	}
	At = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < At {
		goto ef
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = Au
	if Au != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
ef:
	Av = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < Av {
		goto eg
	}
	Aw = Av + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = Aw
	if Aw != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
eg:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = id
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cr
	aq = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if aq != 0 {
		goto kR
	}
	ie = 0
	f = cr
	g = pp
	h = ie
	i = ib
	j = ie
	k = id
	l = ie
	n = ie
	o = ie
	p = ie
	goto b
eh:
	qR = 0
	t = Z0
	u = Z1
	v = Z2
	w = Z3
	x = qR
	y = qR
	z = qR
	A = qR
	goto d
ed:
	Z0 = ZX
	Z1 = ZY
	Z2 = 0
	Z3 = ZZ
	goto eh
E:
	ww = 0
	f = hw
	g = hx
	h = hy
	i = hz
	j = hA
	k = ww
	l = ww
	n = ww
	o = hB
	p = hC
	goto b
o:
	ZW = 0
	hw = aB
	hx = aC
	hy = aD
	hz = aE
	hA = aF
	hB = ZW
	hC = ZW
	goto E
aU:
	aB = ws
	aC = wt
	aD = 0
	aE = wu
	aF = wv
	goto o
N:
	ZV = 0
	f = oi
	g = oj
	h = ok
	i = ol
	j = om
	k = ZV
	l = ZV
	n = on
	o = oo
	p = op
	goto b
am:
	ZU = 0
	oi = qL
	oj = qM
	ok = qN
	ol = qO
	om = qP
	on = qQ
	oo = ZU
	op = ZU
	goto N
ee:
	qL = ZP
	qM = ZQ
	qN = 0
	qO = ZR
	qP = ZS
	qQ = ZT
	goto am
kR:
	Ax = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < Ax {
		goto ei
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = Ay
	if Ay != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
ei:
	Az = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < Az {
		goto ej
	}
	AA = Az + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = AA
	if AA != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
ej:
	AB = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < AB {
		goto kS
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = AB + 1
kS:
	O = Fn2374(m, aq)
	a = m.M
	if O == 0 {
		qS = 52
		qT = 0
		qU = aq
		qV = aq
		goto aj
	}
	AC = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < AC {
		goto ek
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = AD
	if AD != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
ek:
	V = Fn2375(m, O)
	a = m.M
	if V == 0 {
		jf = 0
		t = O
		u = 52
		v = jf
		w = jf
		x = jf
		y = aq
		z = jf
		A = jf
		goto d
	}
	r6 = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[81])))
	af3 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[82])))
	af4 = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[83])))
	e = Fn2376(m, V, O, AE, AE, af3, af4)
	a = m.M
	if e == 0 {
		ig = 0
		f = O
		g = 52
		h = ig
		i = ig
		j = ig
		k = V
		l = ig
		n = aq
		o = ig
		p = ig
		goto b
	}
	if O == aq {
		goto kT
	}
	af5 = m.G1
	af6 = m.Env.PyDict_SetItemString(m, e, af5+106098, aq)
	a = m.M
	if !(0 <= af6) {
		jg = 0
		f = O
		g = 52
		h = jg
		i = jg
		j = e
		k = V
		l = jg
		n = aq
		o = jg
		p = jg
		goto b
	}
kT:
	AF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < AF {
		goto el
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = AG
	if AG != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
el:
	jh = 84
	aT = m.Env.PyDict_New(m)
	a = m.M
	if aT == 0 {
		aA = jh
		goto p
	}
	af7 = m.G1
	af8 = *(*int32)(unsafe.Add(a, uint32(af7)+uint32(_consts[84])))
	af9 = m.G5
	aga = m.Env.PyDict_SetItem(m, aT, af8, af9)
	a = m.M
	if aga < 0 {
		ad = jh
		ae = aT
		goto l
	}
	aU = m.Env.PyDict_New(m)
	a = m.M
	if aU == 0 {
		ad = jh
		ae = aT
		goto l
	}
	AH = m.G1
	agb = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[85])))
	agc = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[86])))
	agd = m.Env.PyDict_SetItem(m, aU, agb, agc)
	a = m.M
	if agd < 0 {
		goto an
	}
	AI = m.G1
	age = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[84])))
	agf = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[87])))
	agg = m.Env.PyDict_SetItem(m, aU, age, agf)
	a = m.M
	if agg < 0 {
		goto an
	}
	AJ = m.G1
	agh = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[88])))
	agi = *(*int32)(unsafe.Add(a, uint32(AJ)+uint32(_consts[89])))
	agj = m.Env.PyDict_SetItem(m, aU, agh, agi)
	a = m.M
	if agj < 0 {
		goto an
	}
	ji = m.G1
	r7 = 0
	agk = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[90])))
	agl = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[82])))
	agm = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[1])))
	agn = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[91])))
	bo = Fn2377(m, ji+687680, r7, agk, r7, agl, agm, agn)
	a = m.M
	if bo == r7 {
		goto an
	}
	ago = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+68)) = aT
	AK = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < AK {
		goto kU
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = AK + 1
kU:
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = aU
	AL = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < AL {
		goto kV
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = AL + 1
kV:
	AM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < AM {
		goto em
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = AN
	if AN != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
em:
	AO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < AO {
		goto en
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = AP
	if AP != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
en:
	agp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	agq = m.G9
	agr = m.G1
	AQ = *(*int32)(unsafe.Add(a, uint32(agr)+uint32(_consts[92])))
	if agp != agq {
		goto kW
	}
	ags = m.Env.PyDict_SetItem(m, e, AQ, bo)
	a = m.M
	AR = ags
kX:
	if 0 <= AR {
		goto kY
	}
	r8 = 0
	ZK = jh
	ZL = r8
	ZM = r8
	ZN = r8
	ZO = bo
kZ:
	ck = ZK
	cl = ZL
	cm = ZM
	cn = 0
	co = ZN
	cp = ZO
w:
	f = O
	g = ck
	h = cl
	i = cm
	j = e
	k = V
	l = cn
	n = 0
	o = co
	p = cp
	goto b
r:
	ZJ = 0
	ZK = bg
	ZL = bh
	ZM = bi
	ZN = ZJ
	ZO = ZJ
	goto kZ
p:
	ZI = 0
	bg = aA
	bh = ZI
	bi = ZI
	goto r
J:
	f = O
	g = iL
	h = iM
	i = iN
	j = e
	k = V
	l = 0
	n = iO
	o = iP
	p = iQ
	goto b
eo:
	iL = ZD
	iM = ZE
	iN = ZF
	iO = ZG
	iP = ZH
	iQ = 0
	goto J
ep:
	ZD = Zz
	ZE = ZA
	ZF = ZB
	ZG = ZC
	ZH = 0
	goto eo
l:
	Zy = 0
	Zz = ad
	ZA = Zy
	ZB = Zy
	ZC = ae
	goto ep
an:
	qK = 0
	f = O
	g = jh
	h = qK
	i = qK
	j = e
	k = V
	l = aU
	n = aT
	o = qK
	p = qK
	goto b
kW:
	agt = m.Env.PyObject_SetItem(m, e, AQ, bo)
	a = m.M
	AR = agt
	goto kX
kY:
	AS = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < AS {
		goto eq
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = AT
	if AT != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
eq:
	r9 = 96
	cs = m.Env.PyDict_New(m)
	a = m.M
	if cs == 0 {
		aA = r9
		goto p
	}
	AU = 0
	AV = m.G1
	agu = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[93])))
	agv = *(*int32)(unsafe.Add(a, uint32(AV)+uint32(_consts[94])))
	agw = m.Env.PyDict_SetItem(m, cs, agu, agv)
	a = m.M
	if agw < AU {
		wq = AU
		goto aV
	}
	AW = 0
	AX = m.G1
	agx = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[88])))
	agy = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[95])))
	agz = m.Env.PyDict_SetItem(m, cs, agx, agy)
	a = m.M
	if agz < AW {
		wq = AW
		goto aV
	}
	pq = 0
	jj = m.G1
	agA = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[96])))
	agB = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[82])))
	agC = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[1])))
	agD = *(*int32)(unsafe.Add(a, uint32(jj)+uint32(_consts[97])))
	ct = Fn2377(m, jj+687696, pq, agA, pq, agB, agC, agD)
	a = m.M
	if ct == pq {
		wq = pq
		goto aV
	}
	agE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+76)) = cs
	jk = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jk {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = jk + 1
	if jk == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = jk
	if jk != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aW:
	agF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	agG = m.G9
	agH = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(agH)+uint32(_consts[98])))
	if agF != agG {
		goto k0
	}
	agI = m.Env.PyDict_SetItem(m, e, AY, ct)
	a = m.M
	AZ = agI
k1:
	if 0 <= AZ {
		goto k2
	}
	pr = 0
	ck = r9
	cl = pr
	cm = pr
	cn = ct
	co = pr
	cp = pr
	goto w
aV:
	wr = 0
	iL = r9
	iM = wr
	iN = wr
	iO = wq
	iP = wr
	iQ = cs
	goto J
k0:
	agJ = m.Env.PyObject_SetItem(m, e, AY, ct)
	a = m.M
	AZ = agJ
	goto k1
k2:
	A0 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < A0 {
		goto er
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = A1
	if A1 != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
er:
	jl = 99
	cu = m.Env.PyDict_New(m)
	a = m.M
	if cu == 0 {
		aA = jl
		goto p
	}
	A2 = m.G1
	agK = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[88])))
	agL = *(*int32)(unsafe.Add(a, uint32(A2)+uint32(_consts[87])))
	agM = m.Env.PyDict_SetItem(m, cu, agK, agL)
	a = m.M
	if agM < 0 {
		ad = jl
		ae = cu
		goto l
	}
	jm = m.G1
	sa = 0
	agN = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[99])))
	agO = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[82])))
	agP = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[1])))
	agQ = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[100])))
	f3 = Fn2377(m, jm+687712, sa, agN, sa, agO, agP, agQ)
	a = m.M
	if f3 == sa {
		ad = jl
		ae = cu
		goto l
	}
	agR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f3)+76)) = cu
	jn = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jn {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = jn + 1
	if jn == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = jn
	if jn != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aX:
	A3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A3
	agS = m.G1
	agT = *(*int32)(unsafe.Add(a, uint32(agS)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f3
	f4 = Fn2378(m, agT, c+52, -2147483647)
	a = m.M
	A4 = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < A4 {
		goto es
	}
	A5 = A4 + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = A5
	if A5 != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
es:
	if f4 == 0 {
		ad = jl
		ae = A3
		goto l
	}
	agU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	agV = m.G9
	agW = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(agW)+uint32(_consts[84])))
	if agU != agV {
		goto k3
	}
	agX = m.Env.PyDict_SetItem(m, e, A6, f4)
	a = m.M
	A7 = agX
k4:
	if 0 <= A7 {
		goto k5
	}
	ps = 0
	ck = jl
	cl = ps
	cm = ps
	cn = f4
	co = ps
	cp = ps
	goto w
k3:
	agY = m.Env.PyObject_SetItem(m, e, A6, f4)
	a = m.M
	A7 = agY
	goto k4
k5:
	A8 = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < A8 {
		goto et
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = A9
	if A9 != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
et:
	pt = 104
	eq = m.Env.PyDict_New(m)
	a = m.M
	if eq == 0 {
		aA = pt
		goto p
	}
	Ba = 0
	Bb = m.G1
	agZ = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[88])))
	ag0 = *(*int32)(unsafe.Add(a, uint32(Bb)+uint32(_consts[86])))
	ag1 = m.Env.PyDict_SetItem(m, eq, agZ, ag0)
	a = m.M
	if ag1 < Ba {
		Zx = Ba
		goto eu
	}
	pu = 0
	jo = m.G1
	ag2 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[102])))
	ag3 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[82])))
	ag4 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[1])))
	ag5 = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[103])))
	f5 = Fn2377(m, jo+687728, pu, ag2, pu, ag3, ag4, ag5)
	a = m.M
	if f5 == pu {
		Zx = pu
		goto eu
	}
	ag6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f5)+76)) = eq
	jp = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < jp {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = jp + 1
	if jp == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = jp
	if jp != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
aY:
	Bc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Bc
	ag7 = m.G1
	ag8 = *(*int32)(unsafe.Add(a, uint32(ag7)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f5
	f6 = Fn2378(m, ag8, c+52, -2147483647)
	a = m.M
	Bd = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < Bd {
		goto ev
	}
	Be = Bd + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = Be
	if Be != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
ev:
	if f6 == 0 {
		ad = pt
		ae = Bc
		goto l
	}
	ag9 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aha = m.G9
	ahb = m.G1
	Bf = *(*int32)(unsafe.Add(a, uint32(ahb)+uint32(_consts[104])))
	if ag9 != aha {
		goto k6
	}
	ahc = m.Env.PyDict_SetItem(m, e, Bf, f6)
	a = m.M
	Bg = ahc
k7:
	if 0 <= Bg {
		goto k8
	}
	pv = 0
	ck = pt
	cl = pv
	cm = pv
	cn = f6
	co = pv
	cp = pv
	goto w
eu:
	wp = 0
	iL = pt
	iM = wp
	iN = wp
	iO = Zx
	iP = wp
	iQ = eq
	goto J
k6:
	ahd = m.Env.PyObject_SetItem(m, e, Bf, f6)
	a = m.M
	Bg = ahd
	goto k7
k8:
	Bh = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < Bh {
		goto ew
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = Bi
	if Bi != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
ew:
	sb = 109
	er = m.Env.PyDict_New(m)
	a = m.M
	if er == 0 {
		aA = sb
		goto p
	}
	Bj = 0
	Bk = m.G1
	ahe = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[88])))
	ahf = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[105])))
	ahg = m.Env.PyDict_SetItem(m, er, ahe, ahf)
	a = m.M
	if ahg < Bj {
		Zw = Bj
		goto ex
	}
	sc = 0
	jq = m.G1
	ahh = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[106])))
	ahi = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[82])))
	ahj = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[1])))
	ahk = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[107])))
	cv = Fn2377(m, jq+687744, 8, ahh, sc, ahi, ahj, ahk)
	a = m.M
	if cv == sc {
		Zw = sc
		goto ex
	}
	ahl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+76)) = er
	jr = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < jr {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = jr + 1
	if jr == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = jr
	if jr != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
aZ:
	ahm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ahn = m.G9
	aho = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(aho)+uint32(_consts[108])))
	if ahm != ahn {
		goto k9
	}
	ahp = m.Env.PyDict_SetItem(m, e, Bl, cv)
	a = m.M
	Bm = ahp
la:
	if 0 <= Bm {
		goto lb
	}
	js = 0
	f = O
	g = sb
	h = js
	i = js
	j = e
	k = V
	l = js
	n = cv
	o = js
	p = js
	goto b
ex:
	qJ = 0
	f = O
	g = sb
	h = qJ
	i = qJ
	j = e
	k = V
	l = er
	n = Zw
	o = qJ
	p = qJ
	goto b
k9:
	ahq = m.Env.PyObject_SetItem(m, e, Bl, cv)
	a = m.M
	Bm = ahq
	goto la
lb:
	Bn = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < Bn {
		goto ey
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = Bo
	if Bo != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ey:
	pw = 117
	cw = m.Env.PyDict_New(m)
	a = m.M
	if cw == 0 {
		aA = pw
		goto p
	}
	Bp = m.G1
	ahr = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[88])))
	ahs = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[89])))
	aht = m.Env.PyDict_SetItem(m, cw, ahr, ahs)
	a = m.M
	if aht < 0 {
		ad = pw
		ae = cw
		goto l
	}
	jt = m.G1
	ahu = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[109])))
	Bq = 0
	ahv = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[82])))
	ahw = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[1])))
	ahx = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[110])))
	cx = Fn2377(m, jt+687760, 8, ahu, Bq, ahv, ahw, ahx)
	a = m.M
	if cx == Bq {
		ad = pw
		ae = cw
		goto l
	}
	ahy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+76)) = cw
	ju = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ju {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ju + 1
	if ju == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = ju
	if ju != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
a0:
	ahz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ahA = m.G9
	ahB = m.G1
	Br = *(*int32)(unsafe.Add(a, uint32(ahB)+uint32(_consts[111])))
	if ahz != ahA {
		goto lc
	}
	ahC = m.Env.PyDict_SetItem(m, e, Br, cx)
	a = m.M
	Bs = ahC
ld:
	if 0 <= Bs {
		goto le
	}
	px = 0
	ck = pw
	cl = px
	cm = px
	cn = cx
	co = px
	cp = px
	goto w
lc:
	ahD = m.Env.PyObject_SetItem(m, e, Br, cx)
	a = m.M
	Bs = ahD
	goto ld
le:
	Bt = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < Bt {
		goto ez
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = Bu
	if Bu != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ez:
	sd = 121
	cy = m.Env.PyDict_New(m)
	a = m.M
	if cy == 0 {
		aA = sd
		goto p
	}
	Bv = 0
	Bw = m.G1
	ahE = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[112])))
	ahF = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[113])))
	ahG = m.Env.PyDict_SetItem(m, cy, ahE, ahF)
	a = m.M
	if ahG < Bv {
		wo = Bv
		goto a1
	}
	Bx = 0
	By = m.G1
	ahH = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[88])))
	ahI = *(*int32)(unsafe.Add(a, uint32(By)+uint32(_consts[80])))
	ahJ = m.Env.PyDict_SetItem(m, cy, ahH, ahI)
	a = m.M
	if ahJ < Bx {
		wo = Bx
		goto a1
	}
	se = 0
	jv = m.G1
	ahK = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[114])))
	ahL = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[82])))
	ahM = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	ahN = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[115])))
	bp = Fn2377(m, jv+687776, 8, ahK, se, ahL, ahM, ahN)
	a = m.M
	if bp == se {
		wo = se
		goto a1
	}
	ahO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	ahP = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(ahP)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bp)+64)) = sf
	Bz = *(*int32)(unsafe.Add(a, uint32(sf)))
	if 1073741823 < Bz {
		goto lf
	}
	*(*int32)(unsafe.Add(a, uint32(sf))) = Bz + 1
lf:
	*(*int32)(unsafe.Add(a, uint32(bp)+76)) = cy
	jw = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jw {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = jw + 1
	if jw == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = jw
	if jw != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
a2:
	ahQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ahR = m.G9
	ahS = m.G1
	BA = *(*int32)(unsafe.Add(a, uint32(ahS)+uint32(_consts[117])))
	if ahQ != ahR {
		goto lg
	}
	ahT = m.Env.PyDict_SetItem(m, e, BA, bp)
	a = m.M
	BB = ahT
lh:
	if 0 <= BB {
		goto li
	}
	jx = 0
	f = O
	g = sd
	h = jx
	i = jx
	j = e
	k = V
	l = jx
	n = bp
	o = jx
	p = jx
	goto b
a1:
	qI = 0
	f = O
	g = sd
	h = qI
	i = qI
	j = e
	k = V
	l = cy
	n = wo
	o = qI
	p = qI
	goto b
lg:
	ahU = m.Env.PyObject_SetItem(m, e, BA, bp)
	a = m.M
	BB = ahU
	goto lh
li:
	BC = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < BC {
		goto eA
	}
	BD = BC + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = BD
	if BD != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
eA:
	ih = 124
	aG = m.Env.PyDict_New(m)
	a = m.M
	if aG == 0 {
		aA = ih
		goto p
	}
	BE = m.G1
	ahV = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[118])))
	ahW = *(*int32)(unsafe.Add(a, uint32(BE)+uint32(_consts[119])))
	ahX = m.Env.PyDict_SetItem(m, aG, ahV, ahW)
	a = m.M
	if ahX < 0 {
		ad = ih
		ae = aG
		goto l
	}
	BF = m.G1
	ahY = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[112])))
	ahZ = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[113])))
	ah0 = m.Env.PyDict_SetItem(m, aG, ahY, ahZ)
	a = m.M
	if ah0 < 0 {
		ad = ih
		ae = aG
		goto l
	}
	BG = m.G1
	ah1 = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[88])))
	ah2 = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[120])))
	ah3 = m.Env.PyDict_SetItem(m, aG, ah1, ah2)
	a = m.M
	if ah3 < 0 {
		ad = ih
		ae = aG
		goto l
	}
	jy = m.G1
	ah4 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[121])))
	BH = 0
	ah5 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[82])))
	ah6 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[1])))
	ah7 = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[122])))
	bq = Fn2377(m, jy+687792, 8, ah4, BH, ah5, ah6, ah7)
	a = m.M
	if bq == BH {
		ad = ih
		ae = aG
		goto l
	}
	ah8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	ah9 = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(ah9)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(bq)+64)) = sg
	BI = *(*int32)(unsafe.Add(a, uint32(sg)))
	if 1073741823 < BI {
		goto lj
	}
	*(*int32)(unsafe.Add(a, uint32(sg))) = BI + 1
lj:
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = aG
	jz = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < jz {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = jz + 1
	if jz == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = jz
	if jz != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
a3:
	aia = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aib = m.G9
	aic = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(aic)+uint32(_consts[123])))
	if aia != aib {
		goto lk
	}
	aid = m.Env.PyDict_SetItem(m, e, BJ, bq)
	a = m.M
	BK = aid
ll:
	if 0 <= BK {
		goto lm
	}
	py = 0
	ck = ih
	cl = py
	cm = py
	cn = bq
	co = py
	cp = py
	goto w
lk:
	aie = m.Env.PyObject_SetItem(m, e, BJ, bq)
	a = m.M
	BK = aie
	goto ll
lm:
	BL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < BL {
		goto eB
	}
	BM = BL + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = BM
	if BM != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
eB:
	sh = 127
	es = m.Env.PyDict_New(m)
	a = m.M
	if es == 0 {
		aA = sh
		goto p
	}
	BN = 0
	BO = m.G1
	aif = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[88])))
	aig = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[80])))
	aih = m.Env.PyDict_SetItem(m, es, aif, aig)
	a = m.M
	if aih < BN {
		Zv = BN
		goto eC
	}
	si = 0
	jA = m.G1
	aii = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[124])))
	aij = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[82])))
	aik = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[1])))
	ail = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[125])))
	cz = Fn2377(m, jA+687808, 8, aii, si, aij, aik, ail)
	a = m.M
	if cz == si {
		Zv = si
		goto eC
	}
	aim = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+76)) = es
	jB = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < jB {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = jB + 1
	if jB == 1073741823 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = jB
	if jB != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
a4:
	ain = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aio = m.G9
	aip = m.G1
	BP = *(*int32)(unsafe.Add(a, uint32(aip)+uint32(_consts[126])))
	if ain != aio {
		goto ln
	}
	aiq = m.Env.PyDict_SetItem(m, e, BP, cz)
	a = m.M
	BQ = aiq
lo:
	if 0 <= BQ {
		goto lp
	}
	jC = 0
	f = O
	g = sh
	h = jC
	i = jC
	j = e
	k = V
	l = jC
	n = cz
	o = jC
	p = jC
	goto b
eC:
	qH = 0
	f = O
	g = sh
	h = qH
	i = qH
	j = e
	k = V
	l = es
	n = Zv
	o = qH
	p = qH
	goto b
ln:
	air = m.Env.PyObject_SetItem(m, e, BP, cz)
	a = m.M
	BQ = air
	goto lo
lp:
	BR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < BR {
		goto eD
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = BS
	if BS != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
eD:
	pz = 130
	cA = m.Env.PyDict_New(m)
	a = m.M
	if cA == 0 {
		aA = pz
		goto p
	}
	BT = m.G1
	ais = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[88])))
	ait = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[127])))
	aiu = m.Env.PyDict_SetItem(m, cA, ais, ait)
	a = m.M
	if aiu < 0 {
		ad = pz
		ae = cA
		goto l
	}
	jD = m.G1
	aiv = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[128])))
	BU = 0
	aiw = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[82])))
	aix = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[1])))
	aiy = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[129])))
	cB = Fn2377(m, jD+687824, 8, aiv, BU, aiw, aix, aiy)
	a = m.M
	if cB == BU {
		ad = pz
		ae = cA
		goto l
	}
	aiz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+76)) = cA
	jE = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < jE {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = jE + 1
	if jE == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = jE
	if jE != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
a5:
	aiA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aiB = m.G9
	aiC = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(aiC)+uint32(_consts[130])))
	if aiA != aiB {
		goto lq
	}
	aiD = m.Env.PyDict_SetItem(m, e, BV, cB)
	a = m.M
	BW = aiD
lr:
	if 0 <= BW {
		goto ls
	}
	pA = 0
	ck = pz
	cl = pA
	cm = pA
	cn = cB
	co = pA
	cp = pA
	goto w
lq:
	aiE = m.Env.PyObject_SetItem(m, e, BV, cB)
	a = m.M
	BW = aiE
	goto lr
ls:
	BX = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < BX {
		goto eE
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = BY
	if BY != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
eE:
	sj = 133
	br = m.Env.PyDict_New(m)
	a = m.M
	if br == 0 {
		aA = sj
		goto p
	}
	BZ = 0
	B0 = m.G1
	aiF = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[118])))
	aiG = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[119])))
	aiH = m.Env.PyDict_SetItem(m, br, aiF, aiG)
	a = m.M
	if aiH < BZ {
		qF = BZ
		goto ao
	}
	B1 = 0
	B2 = m.G1
	aiI = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[131])))
	aiJ = *(*int32)(unsafe.Add(a, uint32(B2)+uint32(_consts[73])))
	aiK = m.Env.PyDict_SetItem(m, br, aiI, aiJ)
	a = m.M
	if aiK < B1 {
		qF = B1
		goto ao
	}
	B3 = 0
	B4 = m.G1
	aiL = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[88])))
	aiM = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[113])))
	aiN = m.Env.PyDict_SetItem(m, br, aiL, aiM)
	a = m.M
	if aiN < B3 {
		qF = B3
		goto ao
	}
	sk = 0
	jF = m.G1
	aiO = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[132])))
	aiP = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[82])))
	aiQ = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1])))
	aiR = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[133])))
	cC = Fn2377(m, jF+687840, 8, aiO, sk, aiP, aiQ, aiR)
	a = m.M
	if cC == sk {
		qF = sk
		goto ao
	}
	aiS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+76)) = br
	jG = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jG {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = jG + 1
	if jG == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = jG
	if jG != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
a6:
	aiT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aiU = m.G9
	aiV = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(aiV)+uint32(_consts[134])))
	if aiT != aiU {
		goto lt
	}
	aiW = m.Env.PyDict_SetItem(m, e, B5, cC)
	a = m.M
	B6 = aiW
lu:
	if 0 <= B6 {
		goto lv
	}
	jH = 0
	f = O
	g = sj
	h = jH
	i = jH
	j = e
	k = V
	l = jH
	n = cC
	o = jH
	p = jH
	goto b
ao:
	qG = 0
	f = O
	g = sj
	h = qG
	i = qG
	j = e
	k = V
	l = br
	n = qF
	o = qG
	p = qG
	goto b
lt:
	aiX = m.Env.PyObject_SetItem(m, e, B5, cC)
	a = m.M
	B6 = aiX
	goto lu
lv:
	B7 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < B7 {
		goto eF
	}
	B8 = B7 + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = B8
	if B8 != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
eF:
	ii = 136
	aH = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		aA = ii
		goto p
	}
	B9 = m.G1
	aiY = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[118])))
	aiZ = *(*int32)(unsafe.Add(a, uint32(B9)+uint32(_consts[119])))
	ai0 = m.Env.PyDict_SetItem(m, aH, aiY, aiZ)
	a = m.M
	if ai0 < 0 {
		ad = ii
		ae = aH
		goto l
	}
	Ca = m.G1
	ai1 = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[131])))
	ai2 = *(*int32)(unsafe.Add(a, uint32(Ca)+uint32(_consts[73])))
	ai3 = m.Env.PyDict_SetItem(m, aH, ai1, ai2)
	a = m.M
	if ai3 < 0 {
		ad = ii
		ae = aH
		goto l
	}
	Cb = m.G1
	ai4 = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[88])))
	ai5 = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[113])))
	ai6 = m.Env.PyDict_SetItem(m, aH, ai4, ai5)
	a = m.M
	if ai6 < 0 {
		ad = ii
		ae = aH
		goto l
	}
	jI = m.G1
	ai7 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[135])))
	Cc = 0
	ai8 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[82])))
	ai9 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[1])))
	aja = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[136])))
	cD = Fn2377(m, jI+687856, 8, ai7, Cc, ai8, ai9, aja)
	a = m.M
	if cD == Cc {
		ad = ii
		ae = aH
		goto l
	}
	ajb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+76)) = aH
	jJ = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = jJ + 1
	if jJ == 1073741823 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = jJ
	if jJ != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
a7:
	ajc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ajd = m.G9
	aje = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(aje)+uint32(_consts[137])))
	if ajc != ajd {
		goto lw
	}
	ajf = m.Env.PyDict_SetItem(m, e, Cd, cD)
	a = m.M
	Ce = ajf
lx:
	if 0 <= Ce {
		goto ly
	}
	pB = 0
	ck = ii
	cl = pB
	cm = pB
	cn = cD
	co = pB
	cp = pB
	goto w
lw:
	ajg = m.Env.PyObject_SetItem(m, e, Cd, cD)
	a = m.M
	Ce = ajg
	goto lx
ly:
	Cf = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < Cf {
		goto eG
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = Cg
	if Cg != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
eG:
	sl = 0
	jK = 139
	ajh = m.G1
	aji = *(*int32)(unsafe.Add(a, uint32(ajh)+uint32(_consts[47])))
	f7 = Fn2371(m, aji)
	a = m.M
	if f7 == sl {
		ad = jK
		ae = sl
		goto l
	}
	bs = m.Env.PyDict_New(m)
	a = m.M
	if bs == 0 {
		Ch = 0
		ZD = jK
		ZE = Ch
		ZF = Ch
		ZG = sl
		ZH = f7
		goto eo
	}
	Ci = 0
	Cj = m.G1
	ajj = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[118])))
	ajk = *(*int32)(unsafe.Add(a, uint32(Cj)+uint32(_consts[119])))
	ajl = m.Env.PyDict_SetItem(m, bs, ajj, ajk)
	a = m.M
	if ajl < Ci {
		qE = Ci
		goto ap
	}
	Ck = 0
	Cl = m.G1
	ajm = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[131])))
	ajn = *(*int32)(unsafe.Add(a, uint32(Cl)+uint32(_consts[70])))
	ajo = m.Env.PyDict_SetItem(m, bs, ajm, ajn)
	a = m.M
	if ajo < Ck {
		qE = Ck
		goto ap
	}
	Cm = 0
	Cn = m.G1
	ajp = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[88])))
	ajq = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[113])))
	ajr = m.Env.PyDict_SetItem(m, bs, ajp, ajq)
	a = m.M
	if ajr < Cm {
		qE = Cm
		goto ap
	}
	sm = 0
	jL = m.G1
	ajs = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[138])))
	ajt = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[82])))
	aju = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	ajv = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[139])))
	f8 = Fn2377(m, jL+687872, 8, ajs, sm, ajt, aju, ajv)
	a = m.M
	if f8 == sm {
		qE = sm
		goto ap
	}
	ajw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f8)+76)) = bs
	jM = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jM {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = jM + 1
	if jM == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = jM
	if jM != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f8
	f9 = Fn2378(m, f7, c+52, -2147483647)
	a = m.M
	Co = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < Co {
		goto eH
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = Cp
	if Cp != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
eH:
	Cq = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < Cq {
		goto eI
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = Cr
	if Cr != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
eI:
	if f9 == 0 {
		aA = jK
		goto p
	}
	ajx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ajy = m.G9
	ajz = m.G1
	Cs = *(*int32)(unsafe.Add(a, uint32(ajz)+uint32(_consts[140])))
	if ajx != ajy {
		goto lz
	}
	ajA = m.Env.PyDict_SetItem(m, e, Cs, f9)
	a = m.M
	Ct = ajA
lA:
	if 0 <= Ct {
		goto lB
	}
	pC = 0
	ck = jK
	cl = pC
	cm = pC
	cn = f9
	co = pC
	cp = pC
	goto w
ap:
	Zu = 0
	iL = jK
	iM = Zu
	iN = Zu
	iO = qE
	iP = f7
	iQ = bs
	goto J
lz:
	ajB = m.Env.PyObject_SetItem(m, e, Cs, f9)
	a = m.M
	Ct = ajB
	goto lA
lB:
	Cu = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < Cu {
		goto eJ
	}
	Cv = Cu + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = Cv
	if Cv != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
eJ:
	sn = 0
	jN = 142
	ajC = m.G1
	ajD = *(*int32)(unsafe.Add(a, uint32(ajC)+uint32(_consts[47])))
	ga = Fn2371(m, ajD)
	a = m.M
	if ga == sn {
		ad = jN
		ae = sn
		goto l
	}
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == 0 {
		Zz = jN
		ZA = ga
		ZB = 0
		ZC = sn
		goto ep
	}
	Cw = m.G1
	ajE = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[118])))
	ajF = *(*int32)(unsafe.Add(a, uint32(Cw)+uint32(_consts[141])))
	ajG = m.Env.PyDict_SetItem(m, bt, ajE, ajF)
	a = m.M
	if ajG < 0 {
		goto aq
	}
	Cx = m.G1
	ajH = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[131])))
	ajI = *(*int32)(unsafe.Add(a, uint32(Cx)+uint32(_consts[94])))
	ajJ = m.Env.PyDict_SetItem(m, bt, ajH, ajI)
	a = m.M
	if ajJ < 0 {
		goto aq
	}
	Cy = m.G1
	ajK = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[88])))
	ajL = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[113])))
	ajM = m.Env.PyDict_SetItem(m, bt, ajK, ajL)
	a = m.M
	if ajM < 0 {
		goto aq
	}
	jO = m.G1
	ajN = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[138])))
	Cz = 0
	ajO = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[82])))
	ajP = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[1])))
	ajQ = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[142])))
	gb = Fn2377(m, jO+687888, 8, ajN, Cz, ajO, ajP, ajQ)
	a = m.M
	if gb == Cz {
		goto aq
	}
	ajR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gb)+76)) = bt
	jP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jP {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = jP + 1
	if jP == 1073741823 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = jP
	if jP != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gb
	gc = Fn2378(m, ga, c+52, -2147483647)
	a = m.M
	CA = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < CA {
		goto eK
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = CB
	if CB != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
eK:
	CC = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < CC {
		goto eL
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = CD
	if CD != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
eL:
	if gc == 0 {
		aA = jN
		goto p
	}
	ajS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ajT = m.G9
	ajU = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(ajU)+uint32(_consts[140])))
	if ajS != ajT {
		goto lC
	}
	ajV = m.Env.PyDict_SetItem(m, e, CE, gc)
	a = m.M
	CF = ajV
lD:
	if 0 <= CF {
		goto lE
	}
	pD = 0
	ck = jN
	cl = pD
	cm = pD
	cn = gc
	co = pD
	cp = pD
	goto w
aq:
	qD = 0
	f = O
	g = jN
	h = ga
	i = qD
	j = e
	k = V
	l = qD
	n = bt
	o = qD
	p = qD
	goto b
lC:
	ajW = m.Env.PyObject_SetItem(m, e, CE, gc)
	a = m.M
	CF = ajW
	goto lD
lE:
	CG = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < CG {
		goto eM
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = CH
	if CH != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
eM:
	so = 145
	cE = m.Env.PyDict_New(m)
	a = m.M
	if cE == 0 {
		fx = so
		goto y
	}
	CI = 0
	CJ = m.G1
	ajX = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[131])))
	ajY = *(*int32)(unsafe.Add(a, uint32(CJ)+uint32(_consts[143])))
	ajZ = m.Env.PyDict_SetItem(m, cE, ajX, ajY)
	a = m.M
	if ajZ < CI {
		wn = CI
		goto ba
	}
	CK = 0
	CL = m.G1
	aj0 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[88])))
	aj1 = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[113])))
	aj2 = m.Env.PyDict_SetItem(m, cE, aj0, aj1)
	a = m.M
	if aj2 < CK {
		wn = CK
		goto ba
	}
	sp = 0
	jQ = m.G1
	aj3 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[138])))
	aj4 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[82])))
	aj5 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[1])))
	aj6 = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[144])))
	cF = Fn2377(m, jQ+687904, 8, aj3, sp, aj4, aj5, aj6)
	a = m.M
	if cF == sp {
		wn = sp
		goto ba
	}
	aj7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+76)) = cE
	jR = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < jR {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = jR + 1
	if jR == 1073741823 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = jR
	if jR != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
bb:
	aj8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj9 = m.G9
	aka = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(aka)+uint32(_consts[140])))
	if aj8 != aj9 {
		goto lF
	}
	akb = m.Env.PyDict_SetItem(m, e, CM, cF)
	a = m.M
	CN = akb
lG:
	if 0 <= CN {
		goto lH
	}
	bg = so
	bh = cF
	bi = 0
	goto r
y:
	Zt = 0
	bg = fx
	bh = Zt
	bi = Zt
	goto r
ba:
	qC = 0
	f = O
	g = so
	h = qC
	i = qC
	j = e
	k = V
	l = cE
	n = wn
	o = qC
	p = qC
	goto b
lF:
	akc = m.Env.PyObject_SetItem(m, e, CM, cF)
	a = m.M
	CN = akc
	goto lG
lH:
	CO = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < CO {
		goto eN
	}
	CP = CO + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = CP
	if CP != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
eN:
	sq = 0
	jS = 148
	akd = m.G1
	ake = *(*int32)(unsafe.Add(a, uint32(akd)+uint32(_consts[47])))
	gd = Fn2371(m, ake)
	a = m.M
	if gd == sq {
		ad = jS
		ae = sq
		goto l
	}
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		sr = 0
		iL = jS
		iM = sr
		iN = sr
		iO = sq
		iP = sr
		iQ = gd
		goto J
	}
	CQ = 0
	CR = m.G1
	akf = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[118])))
	akg = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[119])))
	akh = m.Env.PyDict_SetItem(m, bu, akf, akg)
	a = m.M
	if akh < CQ {
		qB = CQ
		goto ar
	}
	CS = 0
	CT = m.G1
	aki = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[145])))
	akj = *(*int32)(unsafe.Add(a, uint32(CT)+uint32(_consts[146])))
	akk = m.Env.PyDict_SetItem(m, bu, aki, akj)
	a = m.M
	if akk < CS {
		qB = CS
		goto ar
	}
	CU = 0
	CV = m.G1
	akl = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[88])))
	akm = *(*int32)(unsafe.Add(a, uint32(CV)+uint32(_consts[89])))
	akn = m.Env.PyDict_SetItem(m, bu, akl, akm)
	a = m.M
	if akn < CU {
		qB = CU
		goto ar
	}
	ss = 0
	jT = m.G1
	ako = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[147])))
	akp = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[82])))
	akq = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[1])))
	akr = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[148])))
	ge = Fn2377(m, jT+687920, 8, ako, ss, akp, akq, akr)
	a = m.M
	if ge == ss {
		qB = ss
		goto ar
	}
	aks = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ge)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ge)+76)) = bu
	jU = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jU {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = jU + 1
	if jU == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = jU
	if jU != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ge
	gf = Fn2378(m, gd, c+52, -2147483647)
	a = m.M
	CW = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < CW {
		goto eO
	}
	CX = CW + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = CX
	if CX != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
eO:
	CY = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < CY {
		goto eP
	}
	CZ = CY + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = CZ
	if CZ != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
eP:
	if gf == 0 {
		fx = jS
		goto y
	}
	akt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aku = m.G9
	akv = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(akv)+uint32(_consts[149])))
	if akt != aku {
		goto lI
	}
	akw = m.Env.PyDict_SetItem(m, e, C0, gf)
	a = m.M
	C1 = akw
lJ:
	if 0 <= C1 {
		goto lK
	}
	bg = jS
	bh = gf
	bi = 0
	goto r
ar:
	Zs = 0
	iL = jS
	iM = Zs
	iN = Zs
	iO = qB
	iP = bu
	iQ = gd
	goto J
lI:
	akx = m.Env.PyObject_SetItem(m, e, C0, gf)
	a = m.M
	C1 = akx
	goto lJ
lK:
	C2 = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < C2 {
		goto eQ
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = C3
	if C3 != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
eQ:
	C4 = 0
	pE = 153
	aky = m.G1
	akz = *(*int32)(unsafe.Add(a, uint32(aky)+uint32(_consts[47])))
	ij = Fn2371(m, akz)
	a = m.M
	if ij == C4 {
		ad = pE
		ae = C4
		goto l
	}
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv != 0 {
		goto lL
	}
	jV = 0
	Zn = jV
	Zo = jV
	Zp = jV
	Zq = jV
	Zr = jV
lM:
	f = O
	g = pE
	h = Zn
	i = Zo
	j = e
	k = V
	l = Zp
	n = ij
	o = Zq
	p = Zr
	goto b
lL:
	C5 = m.G1
	akA = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[118])))
	akB = *(*int32)(unsafe.Add(a, uint32(C5)+uint32(_consts[141])))
	akC = m.Env.PyDict_SetItem(m, bv, akA, akB)
	a = m.M
	if akC < 0 {
		goto as
	}
	C6 = m.G1
	akD = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[145])))
	akE = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[150])))
	akF = m.Env.PyDict_SetItem(m, bv, akD, akE)
	a = m.M
	if akF < 0 {
		goto as
	}
	C7 = m.G1
	akG = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[88])))
	akH = *(*int32)(unsafe.Add(a, uint32(C7)+uint32(_consts[89])))
	akI = m.Env.PyDict_SetItem(m, bv, akG, akH)
	a = m.M
	if akI < 0 {
		goto as
	}
	jW = m.G1
	akJ = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[147])))
	C8 = 0
	akK = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[82])))
	akL = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[1])))
	akM = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[151])))
	gg = Fn2377(m, jW+687936, 8, akJ, C8, akK, akL, akM)
	a = m.M
	if gg == C8 {
		goto as
	}
	akN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gg)+76)) = bv
	jX = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jX {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = jX + 1
	if jX == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = jX
	if jX != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gg
	gh = Fn2378(m, ij, c+52, -2147483647)
	a = m.M
	C9 = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < C9 {
		goto eR
	}
	Da = C9 + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = Da
	if Da != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
eR:
	Db = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < Db {
		goto eS
	}
	Dc = Db + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = Dc
	if Dc != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
eS:
	if gh == 0 {
		fx = pE
		goto y
	}
	akO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	akP = m.G9
	akQ = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(akQ)+uint32(_consts[149])))
	if akO != akP {
		goto lN
	}
	akR = m.Env.PyDict_SetItem(m, e, Dd, gh)
	a = m.M
	De = akR
lO:
	if 0 <= De {
		goto lP
	}
	bg = pE
	bh = gh
	bi = 0
	goto r
as:
	qA = 0
	Zn = qA
	Zo = qA
	Zp = bv
	Zq = qA
	Zr = qA
	goto lM
lN:
	akS = m.Env.PyObject_SetItem(m, e, Dd, gh)
	a = m.M
	De = akS
	goto lO
lP:
	Df = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < Df {
		goto eT
	}
	Dg = Df + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = Dg
	if Dg != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
eT:
	st = 156
	cG = m.Env.PyDict_New(m)
	a = m.M
	if cG == 0 {
		fx = st
		goto y
	}
	Dh = m.G1
	akT = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[145])))
	akU = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[152])))
	akV = m.Env.PyDict_SetItem(m, cG, akT, akU)
	a = m.M
	if akV < 0 {
		goto be
	}
	Di = m.G1
	akW = *(*int32)(unsafe.Add(a, uint32(Di)+uint32(_consts[88])))
	akX = *(*int32)(unsafe.Add(a, uint32(Di)+uint32(_consts[89])))
	akY = m.Env.PyDict_SetItem(m, cG, akW, akX)
	a = m.M
	if akY < 0 {
		goto be
	}
	jY = m.G1
	akZ = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[147])))
	Dj = 0
	ak0 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[82])))
	ak1 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[1])))
	ak2 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[153])))
	cH = Fn2377(m, jY+687952, 8, akZ, Dj, ak0, ak1, ak2)
	a = m.M
	if cH == Dj {
		goto be
	}
	ak3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+76)) = cG
	jZ = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < jZ {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = jZ + 1
	if jZ == 1073741823 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = jZ
	if jZ != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
bf:
	ak4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak5 = m.G9
	ak6 = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(ak6)+uint32(_consts[149])))
	if ak4 != ak5 {
		goto lQ
	}
	ak7 = m.Env.PyDict_SetItem(m, e, Dk, cH)
	a = m.M
	Dl = ak7
lR:
	if 0 <= Dl {
		goto lS
	}
	j0 = 0
	f = O
	g = st
	h = j0
	i = j0
	j = e
	k = V
	l = j0
	n = cH
	o = j0
	p = j0
	goto b
be:
	bg = st
	bh = cG
	bi = 0
	goto r
lQ:
	ak8 = m.Env.PyObject_SetItem(m, e, Dk, cH)
	a = m.M
	Dl = ak8
	goto lR
lS:
	Dm = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < Dm {
		goto eU
	}
	Dn = Dm + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = Dn
	if Dn != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
eU:
	su = 161
	cI = m.Env.PyDict_New(m)
	a = m.M
	if cI == 0 {
		fx = su
		goto y
	}
	Do = m.G1
	ak9 = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[112])))
	ala = *(*int32)(unsafe.Add(a, uint32(Do)+uint32(_consts[154])))
	alb = m.Env.PyDict_SetItem(m, cI, ak9, ala)
	a = m.M
	if alb < 0 {
		goto bg
	}
	Dp = m.G1
	alc = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[88])))
	ald = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[113])))
	ale = m.Env.PyDict_SetItem(m, cI, alc, ald)
	a = m.M
	if ale < 0 {
		goto bg
	}
	j1 = m.G1
	alf = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[155])))
	Dq = 0
	alg = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[82])))
	alh = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[1])))
	ali = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[156])))
	bw = Fn2377(m, j1+687968, 8, alf, Dq, alg, alh, ali)
	a = m.M
	if bw == Dq {
		goto bg
	}
	alj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	alk = m.G1
	sv = *(*int32)(unsafe.Add(a, uint32(alk)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(bw)+64)) = sv
	Dr = *(*int32)(unsafe.Add(a, uint32(sv)))
	if 1073741823 < Dr {
		goto lT
	}
	*(*int32)(unsafe.Add(a, uint32(sv))) = Dr + 1
lT:
	*(*int32)(unsafe.Add(a, uint32(bw)+76)) = cI
	j2 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < j2 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = j2 + 1
	if j2 == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = j2
	if j2 != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
bh:
	all = *(*int32)(unsafe.Add(a, uint32(e)+4))
	alm = m.G9
	aln = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(aln)+uint32(_consts[158])))
	if all != alm {
		goto lU
	}
	alo = m.Env.PyDict_SetItem(m, e, Ds, bw)
	a = m.M
	Dt = alo
lV:
	if 0 <= Dt {
		goto lW
	}
	bg = su
	bh = bw
	bi = 0
	goto r
bg:
	oh = 0
	f = O
	g = su
	h = oh
	i = oh
	j = e
	k = V
	l = oh
	n = cI
	o = oh
	p = oh
	goto b
lU:
	alp = m.Env.PyObject_SetItem(m, e, Ds, bw)
	a = m.M
	Dt = alp
	goto lV
lW:
	Du = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < Du {
		goto eV
	}
	Dv = Du + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = Dv
	if Dv != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
eV:
	sw = 164
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		fx = sw
		goto y
	}
	Dw = m.G1
	alq = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[159])))
	alr = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[113])))
	als = m.Env.PyDict_SetItem(m, aL, alq, alr)
	a = m.M
	if als < 0 {
		goto at
	}
	Dx = m.G1
	alt = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[160])))
	alu = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[154])))
	alv = m.Env.PyDict_SetItem(m, aL, alt, alu)
	a = m.M
	if alv < 0 {
		goto at
	}
	Dy = m.G1
	alw = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[88])))
	alx = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[113])))
	aly = m.Env.PyDict_SetItem(m, aL, alw, alx)
	a = m.M
	if aly < 0 {
		goto at
	}
	j3 = m.G1
	alz = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[161])))
	Dz = 0
	alA = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[82])))
	alB = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[1])))
	alC = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[162])))
	aM = Fn2377(m, j3+687984, 8, alz, Dz, alA, alB, alC)
	a = m.M
	if aM == Dz {
		goto at
	}
	alD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aM)
	a = m.M
	alE = m.G1
	alF = *(*int32)(unsafe.Add(a, uint32(alE)+uint32(_consts[163])))
	DA = 0
	DB = m.Env.PyObject_CallObject(m, alF, DA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+56)) = DB
	if DB == DA {
		goto eW
	}
	alG = m.G1
	alH = *(*int32)(unsafe.Add(a, uint32(alG)+uint32(_consts[27])))
	et = Fn2371(m, alH)
	a = m.M
	if et == 0 {
		goto eW
	}
	alI = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(alI)+uint32(_consts[164])))
	alJ = *(*int32)(unsafe.Add(a, uint32(et)+4))
	DD = *(*int32)(unsafe.Add(a, uint32(alJ)+72))
	if DD == 0 {
		goto lX
	}
	alK = m.T0[DD].(func(*base.Module, int32, int32) int32)(m, et, DC)
	a = m.M
	sx = alK
lY:
	if sx != 0 {
		goto lZ
	}
	wk = aL
	wl = 0
	wm = et
eX:
	Zm = 0
	f = O
	g = sw
	h = wk
	i = wl
	j = e
	k = V
	l = Zm
	n = aM
	o = wm
	p = Zm
	goto b
at:
	bg = sw
	bh = aL
	bi = 0
	goto r
eW:
	Zl = 0
	wk = aL
	wl = Zl
	wm = Zl
	goto eX
lX:
	alL = m.Env.PyObject_GetAttr(m, et, DC)
	a = m.M
	sx = alL
	goto lY
lZ:
	DE = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < DE {
		goto eY
	}
	DF = DE + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = DF
	if DF != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
eY:
	*(*int32)(unsafe.Add(a, uint32(aM)+76)) = aL
	alM = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	*(*int32)(unsafe.Add(a, uint32(alM)+8)) = sx
	alN = m.G2
	*(*int32)(unsafe.Add(a, uint32(aM)+72)) = alN + 1219
	j4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < j4 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = j4 + 1
	if j4 == 1073741823 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = j4
	if j4 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
bi:
	alO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	alP = m.G9
	alQ = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(alQ)+uint32(_consts[165])))
	if alO != alP {
		goto l0
	}
	alR = m.Env.PyDict_SetItem(m, e, DG, aM)
	a = m.M
	DH = alR
l1:
	if 0 <= DH {
		goto l2
	}
	sy = 0
	wk = sy
	wl = sy
	wm = sy
	goto eX
l0:
	alS = m.Env.PyObject_SetItem(m, e, DG, aM)
	a = m.M
	DH = alS
	goto l1
l2:
	DI = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < DI {
		goto eZ
	}
	DJ = DI + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = DJ
	if DJ != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
eZ:
	sz = 169
	eu = m.Env.PyDict_New(m)
	a = m.M
	if eu == 0 {
		fx = sz
		goto y
	}
	DK = m.G1
	alT = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[88])))
	alU = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[113])))
	alV = m.Env.PyDict_SetItem(m, eu, alT, alU)
	a = m.M
	if alV < 0 {
		goto e0
	}
	j5 = m.G1
	alW = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[166])))
	DL = 0
	alX = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[82])))
	alY = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[1])))
	alZ = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[167])))
	cJ = Fn2377(m, j5+688000, 8, alW, DL, alX, alY, alZ)
	a = m.M
	if cJ == DL {
		goto e0
	}
	al0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+76)) = eu
	j6 = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < j6 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = j6 + 1
	if j6 == 1073741823 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = j6
	if j6 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
bj:
	al1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al2 = m.G9
	al3 = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(al3)+uint32(_consts[168])))
	if al1 != al2 {
		goto l3
	}
	al4 = m.Env.PyDict_SetItem(m, e, DM, cJ)
	a = m.M
	DN = al4
l4:
	if 0 <= DN {
		goto l5
	}
	bg = sz
	bh = cJ
	bi = 0
	goto r
e0:
	og = 0
	f = O
	g = sz
	h = og
	i = og
	j = e
	k = V
	l = og
	n = eu
	o = og
	p = og
	goto b
l3:
	al5 = m.Env.PyObject_SetItem(m, e, DM, cJ)
	a = m.M
	DN = al5
	goto l4
l5:
	DO = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < DO {
		goto e1
	}
	DP = DO + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = DP
	if DP != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
e1:
	sA = 172
	ev = m.Env.PyDict_New(m)
	a = m.M
	if ev == 0 {
		fx = sA
		goto y
	}
	DQ = m.G1
	al6 = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[88])))
	al7 = *(*int32)(unsafe.Add(a, uint32(DQ)+uint32(_consts[89])))
	al8 = m.Env.PyDict_SetItem(m, ev, al6, al7)
	a = m.M
	if al8 < 0 {
		goto e2
	}
	j7 = m.G1
	al9 = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[169])))
	DR = 0
	ama = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[82])))
	amb = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[1])))
	amc = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[170])))
	cK = Fn2377(m, j7+688016, 8, al9, DR, ama, amb, amc)
	a = m.M
	if cK == DR {
		goto e2
	}
	amd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+76)) = ev
	j8 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < j8 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = j8 + 1
	if j8 == 1073741823 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = j8
	if j8 != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
bk:
	ame = *(*int32)(unsafe.Add(a, uint32(e)+4))
	amf = m.G9
	amg = m.G1
	DS = *(*int32)(unsafe.Add(a, uint32(amg)+uint32(_consts[171])))
	if ame != amf {
		goto l6
	}
	amh = m.Env.PyDict_SetItem(m, e, DS, cK)
	a = m.M
	DT = amh
l7:
	if 0 <= DT {
		goto l8
	}
	j9 = 0
	f = O
	g = sA
	h = j9
	i = j9
	j = e
	k = V
	l = j9
	n = cK
	o = j9
	p = j9
	goto b
e2:
	bg = sA
	bh = ev
	bi = 0
	goto r
l6:
	ami = m.Env.PyObject_SetItem(m, e, DS, cK)
	a = m.M
	DT = ami
	goto l7
l8:
	DU = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < DU {
		goto e3
	}
	DV = DU + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = DV
	if DV != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
e3:
	amj = m.G1
	amk = *(*int32)(unsafe.Add(a, uint32(amj)+uint32(_consts[81])))
	gi = Fn2380(m, V, amk, O, e)
	a = m.M
	if gi == 0 {
		DW = 0
		bg = 52
		bh = DW
		bi = DW
		goto r
	}
	aml = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gi)
	a = m.M
	DX = m.G1
	amm = *(*int32)(unsafe.Add(a, uint32(DX)+uint32(_consts[1])))
	amn = *(*int32)(unsafe.Add(a, uint32(DX)+uint32(_consts[81])))
	amo = m.Env.PyDict_SetItem(m, amm, amn, gi)
	a = m.M
	if !(0 <= amo) {
		ka = 0
		f = O
		g = 52
		h = ka
		i = ka
		j = e
		k = V
		l = ka
		n = gi
		o = ka
		p = ka
		goto b
	}
	DY = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < DY {
		goto e4
	}
	DZ = DY + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = DZ
	if DZ != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
e4:
	D0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D0 {
		goto e5
	}
	D1 = D0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D1
	if D1 != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e5:
	D2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < D2 {
		goto e6
	}
	D3 = D2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = D3
	if D3 != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
e6:
	D4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < D4 {
		goto e7
	}
	D5 = D4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = D5
	if D5 != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
e7:
	amp = m.G1
	amq = *(*int32)(unsafe.Add(a, uint32(amp)+uint32(_consts[47])))
	gj = Fn2371(m, amq)
	a = m.M
	if gj == 0 {
		goto e8
	}
	D6 = 176
	cL = m.Env.PyDict_New(m)
	a = m.M
	if cL != 0 {
		goto l9
	}
	ik = 0
	oG = c
	oH = ay
	oI = D6
	oJ = ik
	oK = ik
	oL = gj
	oM = ik
	oN = ik
	oO = ik
	oP = ik
	goto do
e8:
	q = c
	r = 1
	s = 176
	goto c
l9:
	amr = m.G1
	ams = *(*int32)(unsafe.Add(a, uint32(amr)+uint32(_consts[84])))
	amt = m.G61
	amu = m.Env.PyDict_SetItem(m, cL, ams, amt)
	a = m.M
	if amu < 0 {
		goto e9
	}
	al = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if al == 0 {
		goto e9
	}
	D7 = m.G1
	amv = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[172])))
	amw = *(*int32)(unsafe.Add(a, uint32(D7)+uint32(_consts[173])))
	amx = m.Env.PyDict_SetItem(m, al, amv, amw)
	a = m.M
	if amx < 0 {
		goto s
	}
	D8 = m.G1
	amy = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[174])))
	amz = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[72])))
	amA = m.Env.PyDict_SetItem(m, al, amy, amz)
	a = m.M
	if amA < 0 {
		goto s
	}
	D9 = m.G1
	amB = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[175])))
	amC = *(*int32)(unsafe.Add(a, uint32(D9)+uint32(_consts[113])))
	amD = m.Env.PyDict_SetItem(m, al, amB, amC)
	a = m.M
	if amD < 0 {
		goto s
	}
	Ea = m.G1
	amE = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[176])))
	amF = *(*int32)(unsafe.Add(a, uint32(Ea)+uint32(_consts[177])))
	amG = m.Env.PyDict_SetItem(m, al, amE, amF)
	a = m.M
	if amG < 0 {
		goto s
	}
	Eb = m.G1
	amH = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[178])))
	amI = *(*int32)(unsafe.Add(a, uint32(Eb)+uint32(_consts[177])))
	amJ = m.Env.PyDict_SetItem(m, al, amH, amI)
	a = m.M
	if amJ < 0 {
		goto s
	}
	Ec = m.G1
	amK = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[179])))
	amL = *(*int32)(unsafe.Add(a, uint32(Ec)+uint32(_consts[177])))
	amM = m.Env.PyDict_SetItem(m, al, amK, amL)
	a = m.M
	if amM < 0 {
		goto s
	}
	Ed = m.G1
	amN = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[180])))
	amO = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[181])))
	amP = m.Env.PyDict_SetItem(m, al, amN, amO)
	a = m.M
	if amP < 0 {
		goto s
	}
	Ee = m.G1
	amQ = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[182])))
	amR = *(*int32)(unsafe.Add(a, uint32(Ee)+uint32(_consts[183])))
	amS = m.Env.PyDict_SetItem(m, al, amQ, amR)
	a = m.M
	if amS < 0 {
		goto s
	}
	Ef = m.G1
	amT = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[84])))
	amU = *(*int32)(unsafe.Add(a, uint32(Ef)+uint32(_consts[87])))
	amV = m.Env.PyDict_SetItem(m, al, amT, amU)
	a = m.M
	if amV < 0 {
		goto s
	}
	Eg = m.G1
	amW = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[88])))
	amX = *(*int32)(unsafe.Add(a, uint32(Eg)+uint32(_consts[119])))
	amY = m.Env.PyDict_SetItem(m, al, amW, amX)
	a = m.M
	if amY < 0 {
		goto s
	}
	kb = m.G1
	amZ = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[184])))
	Eh = 0
	am0 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[82])))
	am1 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[1])))
	am2 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[185])))
	cM = Fn2377(m, kb+688032, 8, amZ, Eh, am0, am1, am2)
	a = m.M
	if cM == Eh {
		goto s
	}
	am3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cM)
	a = m.M
	am4 = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(am4)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(cM)+64)) = sB
	Ei = *(*int32)(unsafe.Add(a, uint32(sB)))
	if 1073741823 < Ei {
		goto ma
	}
	*(*int32)(unsafe.Add(a, uint32(sB))) = Ei + 1
ma:
	*(*int32)(unsafe.Add(a, uint32(cM)+68)) = cL
	Ej = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < Ej {
		goto mb
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = Ej + 1
mb:
	*(*int32)(unsafe.Add(a, uint32(cM)+76)) = al
	Ek = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < Ek {
		goto mc
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = Ek + 1
mc:
	El = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < El {
		goto fa
	}
	Em = El + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = Em
	if Em != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
fa:
	En = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < En {
		goto fb
	}
	Eo = En + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = Eo
	if Eo != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
fb:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cM
	il = Fn2378(m, gj, c+52, -2147483647)
	a = m.M
	Ep = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < Ep {
		goto fc
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = Eq
	if Eq != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
fc:
	Er = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < Er {
		goto fd
	}
	Es = Er + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = Es
	if Es != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
fd:
	if il == 0 {
		goto e8
	}
	Et = 0
	Eu = m.G1
	am5 = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[1])))
	am6 = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[184])))
	am7 = m.Env.PyDict_SetItem(m, am5, am6, il)
	a = m.M
	if Et <= am7 {
		goto md
	}
	B = il
	C = 176
	D = Et
	E = 0
	goto e
fe:
	wj = 0
	oG = c
	oH = ay
	oI = D6
	oJ = Zj
	oK = Zk
	oL = gj
	oM = wj
	oN = cL
	oO = wj
	oP = wj
	goto do
e9:
	Zi = 0
	Zj = Zi
	Zk = Zi
	goto fe
s:
	Zj = al
	Zk = 0
	goto fe
md:
	Ev = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < Ev {
		goto ff
	}
	Ew = Ev + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = Ew
	if Ew != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
ff:
	am8 = m.G1
	am9 = *(*int32)(unsafe.Add(a, uint32(am8)+uint32(_consts[47])))
	ew = Fn2371(m, am9)
	a = m.M
	if ew == 0 {
		goto fg
	}
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx != 0 {
		goto me
	}
	Zg = 191
	Zh = ew
mf:
	wi = 0
	q9 = c
	ra = ay
	rb = Zg
	rc = wi
	rd = wi
	re = wi
	rf = Zh
	goto kr
fg:
	q = c
	r = 1
	s = 191
	goto c
me:
	Ex = 191
	ana = m.G1
	anb = *(*int32)(unsafe.Add(a, uint32(ana)+uint32(_consts[84])))
	anc = m.G61
	and = m.Env.PyDict_SetItem(m, bx, anb, anc)
	a = m.M
	if and < 0 {
		goto fh
	}
	am = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if am == 0 {
		goto fh
	}
	Ey = m.G1
	ane = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[172])))
	anf = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[173])))
	ang = m.Env.PyDict_SetItem(m, am, ane, anf)
	a = m.M
	if ang < 0 {
		goto t
	}
	Ez = m.G1
	anh = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[174])))
	ani = *(*int32)(unsafe.Add(a, uint32(Ez)+uint32(_consts[75])))
	anj = m.Env.PyDict_SetItem(m, am, anh, ani)
	a = m.M
	if anj < 0 {
		goto t
	}
	EA = m.G1
	ank = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[175])))
	anl = *(*int32)(unsafe.Add(a, uint32(EA)+uint32(_consts[113])))
	anm = m.Env.PyDict_SetItem(m, am, ank, anl)
	a = m.M
	if anm < 0 {
		goto t
	}
	EB = m.G1
	ann = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[176])))
	ano = *(*int32)(unsafe.Add(a, uint32(EB)+uint32(_consts[177])))
	anp = m.Env.PyDict_SetItem(m, am, ann, ano)
	a = m.M
	if anp < 0 {
		goto t
	}
	EC = m.G1
	anq = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[178])))
	anr = *(*int32)(unsafe.Add(a, uint32(EC)+uint32(_consts[177])))
	ans = m.Env.PyDict_SetItem(m, am, anq, anr)
	a = m.M
	if ans < 0 {
		goto t
	}
	ED = m.G1
	ant = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[179])))
	anu = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[177])))
	anv = m.Env.PyDict_SetItem(m, am, ant, anu)
	a = m.M
	if anv < 0 {
		goto t
	}
	EE = m.G1
	anw = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[180])))
	anx = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[181])))
	anz = m.Env.PyDict_SetItem(m, am, anw, anx)
	a = m.M
	if anz < 0 {
		goto t
	}
	EF = m.G1
	anA = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[182])))
	anB = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[183])))
	anC = m.Env.PyDict_SetItem(m, am, anA, anB)
	a = m.M
	if anC < 0 {
		goto t
	}
	EG = m.G1
	anD = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[84])))
	anE = *(*int32)(unsafe.Add(a, uint32(EG)+uint32(_consts[87])))
	anF = m.Env.PyDict_SetItem(m, am, anD, anE)
	a = m.M
	if anF < 0 {
		goto t
	}
	EH = m.G1
	anG = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[88])))
	anH = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[141])))
	anI = m.Env.PyDict_SetItem(m, am, anG, anH)
	a = m.M
	if anI < 0 {
		goto t
	}
	kc = m.G1
	anJ = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[184])))
	EI = 0
	anK = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[82])))
	anL = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[1])))
	anM = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[187])))
	cN = Fn2377(m, kc+688048, 8, anJ, EI, anK, anL, anM)
	a = m.M
	if cN == EI {
		goto t
	}
	anN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cN)
	a = m.M
	anO = m.G1
	sC = *(*int32)(unsafe.Add(a, uint32(anO)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(cN)+64)) = sC
	EJ = *(*int32)(unsafe.Add(a, uint32(sC)))
	if 1073741823 < EJ {
		goto mg
	}
	*(*int32)(unsafe.Add(a, uint32(sC))) = EJ + 1
mg:
	*(*int32)(unsafe.Add(a, uint32(cN)+68)) = bx
	EK = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < EK {
		goto mh
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = EK + 1
mh:
	*(*int32)(unsafe.Add(a, uint32(cN)+76)) = am
	EL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < EL {
		goto mi
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = EL + 1
mi:
	EM = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < EM {
		goto fi
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = EN
	if EN != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
fi:
	EO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < EO {
		goto fj
	}
	EP = EO + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = EP
	if EP != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
fj:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cN
	im = Fn2378(m, ew, c+52, -2147483647)
	a = m.M
	EQ = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < EQ {
		goto fk
	}
	ER = EQ + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = ER
	if ER != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
fk:
	ES = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < ES {
		goto fl
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = ET
	if ET != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
fl:
	if im == 0 {
		goto fg
	}
	EU = 0
	EV = m.G1
	anP = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[1])))
	anQ = *(*int32)(unsafe.Add(a, uint32(EV)+uint32(_consts[184])))
	anR = m.Env.PyDict_SetItem(m, anP, anQ, im)
	a = m.M
	if EU <= anR {
		goto mj
	}
	B = im
	C = 191
	D = EU
	E = 0
	goto e
fh:
	wh = 0
	Z7 = Ex
	Z8 = wh
	Z9 = bx
	aaa = wh
	aab = wh
	aac = ew
	goto dJ
t:
	of = 0
	ov = c
	ow = ay
	ox = Ex
	oy = am
	oz = of
	oA = of
	oB = bx
	oC = of
	oD = of
	oE = of
	oF = ew
	goto dn
mj:
	EW = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < EW {
		goto fm
	}
	EX = EW + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = EX
	if EX != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
fm:
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		q = c
		r = 1
		s = 206
		goto c
	}
	sD = 0
	pF = 206
	anS = m.G1
	anT = *(*int32)(unsafe.Add(a, uint32(anS)+uint32(_consts[84])))
	anU = m.G5
	anV = m.Env.PyDict_SetItem(m, aN, anT, anU)
	a = m.M
	if anV < sD {
		oc = aN
		od = pF
		oe = sD
		goto O
	}
	ah = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if ah == 0 {
		oc = aN
		od = pF
		oe = sD
		goto O
	}
	EY = 0
	EZ = m.G1
	anW = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[172])))
	anX = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[173])))
	anY = m.Env.PyDict_SetItem(m, ah, anW, anX)
	a = m.M
	if anY < EY {
		cj = EY
		goto v
	}
	E0 = 0
	E1 = m.G1
	anZ = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[174])))
	an0 = *(*int32)(unsafe.Add(a, uint32(E1)+uint32(_consts[94])))
	an1 = m.Env.PyDict_SetItem(m, ah, anZ, an0)
	a = m.M
	if an1 < E0 {
		cj = E0
		goto v
	}
	E2 = 0
	E3 = m.G1
	an2 = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[175])))
	an3 = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[113])))
	an4 = m.Env.PyDict_SetItem(m, ah, an2, an3)
	a = m.M
	if an4 < E2 {
		cj = E2
		goto v
	}
	E4 = 0
	E5 = m.G1
	an5 = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[176])))
	an6 = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[177])))
	an7 = m.Env.PyDict_SetItem(m, ah, an5, an6)
	a = m.M
	if an7 < E4 {
		cj = E4
		goto v
	}
	E6 = 0
	E7 = m.G1
	an8 = *(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[178])))
	an9 = *(*int32)(unsafe.Add(a, uint32(E7)+uint32(_consts[177])))
	aoa = m.Env.PyDict_SetItem(m, ah, an8, an9)
	a = m.M
	if aoa < E6 {
		cj = E6
		goto v
	}
	E8 = 0
	E9 = m.G1
	aob = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[179])))
	aoc = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[177])))
	aod = m.Env.PyDict_SetItem(m, ah, aob, aoc)
	a = m.M
	if aod < E8 {
		cj = E8
		goto v
	}
	Fa = 0
	Fb = m.G1
	aoe = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[180])))
	aof = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[181])))
	aog = m.Env.PyDict_SetItem(m, ah, aoe, aof)
	a = m.M
	if aog < Fa {
		cj = Fa
		goto v
	}
	Fc = 0
	Fd = m.G1
	aoh = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[182])))
	aoi = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[183])))
	aoj = m.Env.PyDict_SetItem(m, ah, aoh, aoi)
	a = m.M
	if aoj < Fc {
		cj = Fc
		goto v
	}
	Fe = 0
	Ff = m.G1
	aok = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[84])))
	aol = *(*int32)(unsafe.Add(a, uint32(Ff)+uint32(_consts[87])))
	aom = m.Env.PyDict_SetItem(m, ah, aok, aol)
	a = m.M
	if aom < Fe {
		cj = Fe
		goto v
	}
	Fg = 0
	Fh = m.G1
	aon = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[88])))
	aoo = *(*int32)(unsafe.Add(a, uint32(Fh)+uint32(_consts[189])))
	aop = m.Env.PyDict_SetItem(m, ah, aon, aoo)
	a = m.M
	if aop < Fg {
		cj = Fg
		goto v
	}
	kd = m.G1
	aoq = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[184])))
	aor = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[82])))
	aos = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[1])))
	aot = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[190])))
	by = Fn2377(m, kd+688064, 8, aoq, 0, aor, aos, aot)
	a = m.M
	if by != 0 {
		goto mk
	}
	sE = 0
	F = aN
	G = pF
	H = sE
	I = sE
	J = sE
	K = ah
	goto f
O:
	ws = oc
	wt = od
	wu = 0
	wv = oe
	goto aU
v:
	wg = 0
	hw = aN
	hx = pF
	hy = wg
	hz = wg
	hA = cj
	hB = wg
	hC = ah
	goto E
mk:
	aou = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	aov = m.G1
	sF = *(*int32)(unsafe.Add(a, uint32(aov)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(by)+64)) = sF
	Fi = *(*int32)(unsafe.Add(a, uint32(sF)))
	if 1073741823 < Fi {
		goto ml
	}
	*(*int32)(unsafe.Add(a, uint32(sF))) = Fi + 1
ml:
	*(*int32)(unsafe.Add(a, uint32(by)+68)) = aN
	Fj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Fj {
		goto mm
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = Fj + 1
mm:
	*(*int32)(unsafe.Add(a, uint32(by)+76)) = ah
	Fk = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Fk {
		goto mn
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = Fk + 1
mn:
	Fl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < Fl {
		goto fn
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = Fm
	if Fm != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
fn:
	Fn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Fn {
		goto fo
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Fo
	if Fo != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
fo:
	Fp = 0
	Fq = m.G1
	aow = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[1])))
	aox = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[184])))
	aoy = m.Env.PyDict_SetItem(m, aow, aox, by)
	a = m.M
	if Fp <= aoy {
		goto mo
	}
	v8 = 206
	v9 = Fp
	wa = by
fp:
	wb = v8
	wc = v9
	wd = wa
	we = 0
fq:
	wf = 0
	q0 = c
	q1 = ay
	q2 = wb
	q3 = wf
	q4 = wf
	q5 = wc
	q6 = wd
	q7 = wf
	q8 = we
	goto kq
mo:
	Fr = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Fr {
		goto fr
	}
	Fs = Fr + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = Fs
	if Fs != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
fr:
	bz = m.Env.PyDict_New(m)
	a = m.M
	if bz == 0 {
		q = c
		r = 1
		s = 246
		goto c
	}
	Ft = 246
	aoz = m.G1
	aoA = *(*int32)(unsafe.Add(a, uint32(aoz)+uint32(_consts[84])))
	aoB = m.G5
	aoC = m.Env.PyDict_SetItem(m, bz, aoA, aoB)
	a = m.M
	if aoC < 0 {
		goto fs
	}
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		goto fs
	}
	Fu = m.G1
	aoD = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[172])))
	aoE = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[86])))
	aoF = m.Env.PyDict_SetItem(m, aV, aoD, aoE)
	a = m.M
	if aoF < 0 {
		goto au
	}
	Fv = m.G1
	aoG = *(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[84])))
	aoH = *(*int32)(unsafe.Add(a, uint32(Fv)+uint32(_consts[87])))
	aoI = m.Env.PyDict_SetItem(m, aV, aoG, aoH)
	a = m.M
	if aoI < 0 {
		goto au
	}
	Fw = m.G1
	aoJ = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[88])))
	aoK = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[192])))
	aoL = m.Env.PyDict_SetItem(m, aV, aoJ, aoK)
	a = m.M
	if aoL < 0 {
		goto au
	}
	ke = m.G1
	sG = 0
	aoM = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[193])))
	aoN = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[82])))
	aoO = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[1])))
	aoP = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[194])))
	cO = Fn2377(m, ke+688080, sG, aoM, sG, aoN, aoO, aoP)
	a = m.M
	if cO == sG {
		goto au
	}
	aoQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+68)) = bz
	Fx = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < Fx {
		goto mp
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = Fx + 1
mp:
	*(*int32)(unsafe.Add(a, uint32(cO)+76)) = aV
	Fy = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < Fy {
		goto mq
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = Fy + 1
mq:
	Fz = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < Fz {
		goto ft
	}
	FA = Fz + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = FA
	if FA != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
ft:
	FB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < FB {
		goto fu
	}
	FC = FB + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = FC
	if FC != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
fu:
	pG = 0
	FD = m.G1
	aoR = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[1])))
	aoS = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[193])))
	aoT = m.Env.PyDict_SetItem(m, aoR, aoS, cO)
	a = m.M
	if pG <= aoT {
		goto mr
	}
	B = cO
	C = 246
	D = pG
	E = 0
	goto e
fs:
	v8 = Ft
	v9 = 0
	wa = bz
	goto fp
au:
	wb = Ft
	wc = 0
	wd = bz
	we = aV
	goto fq
mr:
	FE = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < FE {
		goto fv
	}
	FF = FE + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = FF
	if FF != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
fv:
	aoU = m.G1
	aoV = *(*int32)(unsafe.Add(a, uint32(aoU)+uint32(_consts[30])))
	gk = Fn2371(m, aoV)
	a = m.M
	if gk == 0 {
		q = c
		r = 1
		s = 265
		goto c
	}
	FG = 265
	aoW = m.G1
	aoX = *(*int32)(unsafe.Add(a, uint32(aoW)+uint32(_consts[76])))
	in = Fn2371(m, aoX)
	a = m.M
	if in == 0 {
		Zd = gk
		Ze = FG
		Zf = pG
		goto fw
	}
	io = Fn2373(m, gk, in)
	a = m.M
	if io != 0 {
		goto ms
	}
	FH = 0
	F = gk
	G = FG
	H = pG
	I = FH
	J = FH
	K = in
	goto f
fw:
	Z0 = Zd
	Z1 = Ze
	Z2 = Zf
	Z3 = 0
	goto eh
ms:
	FI = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < FI {
		goto fx
	}
	FJ = FI + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = FJ
	if FJ != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
fx:
	FK = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < FK {
		goto fy
	}
	FL = FK + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = FL
	if FL != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
fy:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = io
	FM = 265
	ar = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if ar == 0 {
		v8 = FM
		v9 = 0
		wa = io
		goto fp
	}
	FN = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < FN {
		goto fz
	}
	FO = FN + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = FO
	if FO != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
fz:
	FP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < FP {
		goto mt
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = FP + 1
mt:
	ai = Fn2374(m, ar)
	a = m.M
	if ai == 0 {
		wb = FM
		wc = 0
		wd = ar
		we = ar
		goto fq
	}
	FQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < FQ {
		goto fA
	}
	FR = FQ + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = FR
	if FR != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
fA:
	ax = Fn2375(m, ai)
	a = m.M
	if ax == 0 {
		sH = 0
		F = ai
		G = 265
		H = sH
		I = sH
		J = sH
		K = ar
		goto f
	}
	FS = m.G1
	FT = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[195])))
	aoY = *(*int32)(unsafe.Add(a, uint32(FS)+uint32(_consts[82])))
	af = Fn2376(m, ax, ai, FT, FT, aoY, 0)
	a = m.M
	if af == 0 {
		sI = 0
		aad = ai
		aae = 265
		aaf = sI
		aag = sI
		aah = ax
		aai = sI
		aaj = ar
		goto dz
	}
	if ai == ar {
		goto mu
	}
	aoZ = m.G1
	ao0 = m.Env.PyDict_SetItemString(m, af, aoZ+106098, ar)
	a = m.M
	if !(0 <= ao0) {
		sJ = 0
		oi = ai
		oj = 265
		ok = sJ
		ol = sJ
		om = af
		on = ax
		oo = sJ
		op = ar
		goto N
	}
mu:
	FU = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < FU {
		goto fB
	}
	FV = FU + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = FV
	if FV != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
fB:
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA != 0 {
		goto mv
	}
	F3 = 265
	F4 = 0
mw:
	F5 = 0
	sM = F3
	sN = F4
	sO = F5
	sP = F5
fC:
	sQ = 0
	f = ai
	g = sM
	h = sN
	i = sO
	j = af
	k = sQ
	l = sQ
	n = ax
	o = sP
	p = sQ
	goto b
av:
	v7 = 0
	oi = ai
	oj = 265
	ok = v7
	ol = v7
	om = af
	on = ax
	oo = v7
	op = bA
	goto N
fD:
	v6 = 0
	oi = ai
	oj = sK
	ok = v6
	ol = v6
	om = af
	on = ax
	oo = v6
	op = ex
	goto N
mx:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	iq = Fn2378(m, kh, c+52, -2147483647)
	a = m.M
	Gh = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < Gh {
		goto fE
	}
	Gi = Gh + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = Gi
	if Gi != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
fE:
	if iq != 0 {
		goto my
	}
	qL = ai
	qM = pH
	qN = aW
	qO = 0
	qP = af
	qQ = ax
	goto am
mz:
	F6 = m.G1
	apf = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[88])))
	apg = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[76])))
	aph = m.Env.PyDict_SetItem(m, ex, apf, apg)
	a = m.M
	if aph < 0 {
		goto fD
	}
	kf = m.G1
	api = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[196])))
	F7 = 0
	apj = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[82])))
	apk = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[1])))
	apl = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[197])))
	cP = Fn2377(m, kf+688096, 8, api, F7, apj, apk, apl)
	a = m.M
	if cP == F7 {
		goto fD
	}
	apm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+76)) = ex
	kg = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kg {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = kg + 1
	if kg == 1073741823 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = kg
	if kg != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
bl:
	apn = *(*int32)(unsafe.Add(a, uint32(af)+4))
	apo = m.G9
	app = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(app)+uint32(_consts[198])))
	if apn != apo {
		goto mA
	}
	apq = m.Env.PyDict_SetItem(m, af, F8, cP)
	a = m.M
	F9 = apq
mB:
	if 0 <= F9 {
		goto mC
	}
	qL = ai
	qM = sK
	qN = cP
	qO = 0
	qP = af
	qQ = ax
	goto am
mv:
	FW = m.G1
	ao1 = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[199])))
	ao2 = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[200])))
	ao3 = m.Env.PyDict_SetItem(m, bA, ao1, ao2)
	a = m.M
	if ao3 < 0 {
		goto av
	}
	FX = m.G1
	ao4 = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[84])))
	ao5 = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[87])))
	ao6 = m.Env.PyDict_SetItem(m, bA, ao4, ao5)
	a = m.M
	if ao6 < 0 {
		goto av
	}
	FY = m.G1
	ao7 = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[201])))
	ao8 = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[202])))
	ao9 = m.Env.PyDict_SetItem(m, bA, ao7, ao8)
	a = m.M
	if ao9 < 0 {
		goto av
	}
	apa = *(*int32)(unsafe.Add(a, uint32(af)+4))
	apb = m.G9
	apc = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(apc)+uint32(_consts[203])))
	if apa != apb {
		goto mD
	}
	apd = m.Env.PyDict_SetItem(m, af, FZ, bA)
	a = m.M
	F0 = apd
mE:
	if F0 < 0 {
		goto av
	}
	F1 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < F1 {
		goto fF
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = F2
	if F2 != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
fF:
	sK = 272
	ex = m.Env.PyDict_New(m)
	a = m.M
	if ex != 0 {
		goto mz
	}
	F3 = sK
	F4 = 0
	goto mw
mD:
	ape = m.Env.PyObject_SetItem(m, af, FZ, bA)
	a = m.M
	F0 = ape
	goto mE
mA:
	apr = m.Env.PyObject_SetItem(m, af, F8, cP)
	a = m.M
	F9 = apr
	goto mB
mC:
	Ga = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < Ga {
		goto fG
	}
	Gb = Ga + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = Gb
	if Gb != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
fG:
	aps = m.G1
	apt = *(*int32)(unsafe.Add(a, uint32(aps)+uint32(_consts[195])))
	aW = Fn2380(m, ax, apt, ai, af)
	a = m.M
	if aW == 0 {
		ZP = ai
		ZQ = 265
		ZR = 0
		ZS = af
		ZT = ax
		goto ee
	}
	apu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aW)
	a = m.M
	pH = 264
	apv = m.G1
	apw = *(*int32)(unsafe.Add(a, uint32(apv)+uint32(_consts[36])))
	ip = Fn2371(m, apw)
	a = m.M
	if ip == 0 {
		qL = ai
		qM = pH
		qN = aW
		qO = 0
		qP = af
		qQ = ax
		goto am
	}
	apx = m.G30
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = apx
	sL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = sL
	apy = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(apy)+uint32(_consts[204])))
	if gl == 0 {
		sM = pH
		sN = aW
		sO = ip
		sP = sL
		goto fC
	}
	Gc = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < Gc {
		goto mF
	}
	*(*int32)(unsafe.Add(a, uint32(gl))) = Gc + 1
mF:
	kh = m.Env.PyObject_Vectorcall(m, ip, c+52, int32(-2147483648), gl)
	a = m.M
	Gd = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < Gd {
		goto fH
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = Ge
	if Ge != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
fH:
	Gf = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < Gf {
		goto fI
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = Gg
	if Gg != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
fI:
	if kh != 0 {
		goto mx
	}
	sM = pH
	sN = aW
	sO = 0
	sP = sL
	goto fC
my:
	Gj = m.G1
	apz = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[1])))
	apA = *(*int32)(unsafe.Add(a, uint32(Gj)+uint32(_consts[195])))
	apB = m.Env.PyDict_SetItem(m, apz, apA, iq)
	a = m.M
	if !(0 <= apB) {
		Gk = 0
		oi = ai
		oj = 265
		ok = aW
		ol = Gk
		om = af
		on = ax
		oo = Gk
		op = iq
		goto N
	}
	Gl = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < Gl {
		goto fJ
	}
	Gm = Gl + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = Gm
	if Gm != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
fJ:
	Gn = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Gn {
		goto fK
	}
	Go = Gn + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = Go
	if Go != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
fK:
	Gp = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Gp {
		goto fL
	}
	Gq = Gp + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = Gq
	if Gq != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
fL:
	Gr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Gr {
		goto fM
	}
	Gs = Gr + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Gs
	if Gs != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
fM:
	Gt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Gt {
		goto fN
	}
	Gu = Gt + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Gu
	if Gu != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
fN:
	Gv = 0
	pI = m.G1
	apC = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[4])))
	Gw = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[77])))
	apD = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[82])))
	apE = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[205])))
	b = Fn2376(m, Gv, apC, Gw, Gw, apD, apE)
	a = m.M
	if b == 0 {
		q = c
		r = 1
		s = 282
		goto c
	}
	cQ = m.Env.PyDict_New(m)
	a = m.M
	if cQ == 0 {
		ws = b
		wt = 282
		wu = 0
		wv = Gv
		goto aU
	}
	Gx = 0
	Gy = m.G1
	apF = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[206])))
	apG = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[43])))
	apH = m.Env.PyDict_SetItem(m, cQ, apF, apG)
	a = m.M
	if apH < Gx {
		v5 = Gx
		goto bm
	}
	Gz = 0
	GA = m.G1
	apI = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[207])))
	apJ = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[208])))
	apK = m.Env.PyDict_SetItem(m, cQ, apI, apJ)
	a = m.M
	if apK < Gz {
		v5 = Gz
		goto bm
	}
	apL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	apM = m.G9
	apN = m.G1
	GB = *(*int32)(unsafe.Add(a, uint32(apN)+uint32(_consts[203])))
	if apL != apM {
		goto mG
	}
	apO = m.Env.PyDict_SetItem(m, b, GB, cQ)
	a = m.M
	GC = apO
mH:
	GD = 0
	if GC < GD {
		v5 = GD
		goto bm
	}
	d = b + 4
	GE = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < GE {
		goto fO
	}
	GF = GE + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = GF
	if GF != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
fO:
	apQ = *(*int32)(unsafe.Add(a, uint32(d)))
	apR = m.G9
	GG = m.G1
	GH = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[209])))
	GI = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[210])))
	if apQ != apR {
		goto mI
	}
	apS = m.Env.PyDict_SetItem(m, b, GI, GH)
	a = m.M
	GJ = apS
mJ:
	sR = 0
	if sR <= GJ {
		goto mK
	}
	B = b
	C = 361
	D = sR
	E = 0
	goto e
bm:
	iK = 0
	f = b
	g = 282
	h = iK
	i = iK
	j = v5
	k = iK
	l = iK
	n = cQ
	o = iK
	p = iK
	goto b
mG:
	apP = m.Env.PyObject_SetItem(m, b, GB, cQ)
	a = m.M
	GC = apP
	goto mH
mI:
	apT = m.Env.PyObject_SetItem(m, b, GI, GH)
	a = m.M
	GJ = apT
	goto mJ
mK:
	pJ = 365
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		Zd = b
		Ze = pJ
		Zf = sR
		goto fw
	}
	GK = 0
	apU = m.G1
	apV = *(*int32)(unsafe.Add(a, uint32(apU)+uint32(_consts[84])))
	apW = m.G5
	apX = m.Env.PyDict_SetItem(m, bB, apV, apW)
	a = m.M
	if apX < GK {
		goto fP
	}
	aX = m.Env.PyDict_New(m)
	a = m.M
	if aX == 0 {
		goto fP
	}
	GL = m.G1
	apY = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[84])))
	apZ = *(*int32)(unsafe.Add(a, uint32(GL)+uint32(_consts[87])))
	ap0 = m.Env.PyDict_SetItem(m, aX, apY, apZ)
	a = m.M
	if ap0 < 0 {
		goto aw
	}
	GM = m.G1
	ap1 = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[211])))
	ap2 = *(*int32)(unsafe.Add(a, uint32(GM)+uint32(_consts[212])))
	ap3 = m.Env.PyDict_SetItem(m, aX, ap1, ap2)
	a = m.M
	if ap3 < 0 {
		goto aw
	}
	GN = m.G1
	ap4 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[88])))
	ap5 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[89])))
	ap6 = m.Env.PyDict_SetItem(m, aX, ap4, ap5)
	a = m.M
	if ap6 < 0 {
		goto aw
	}
	ki = m.G1
	sS = 0
	ap7 = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[213])))
	ap8 = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[82])))
	ap9 = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[1])))
	aqa = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[214])))
	bC = Fn2377(m, ki+688112, sS, ap7, sS, ap8, ap9, aqa)
	a = m.M
	if bC == sS {
		goto aw
	}
	aqb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+68)) = bB
	GO = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < GO {
		goto mL
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = GO + 1
mL:
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = aX
	GP = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < GP {
		goto mM
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = GP + 1
mM:
	GQ = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < GQ {
		goto fQ
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = GR
	if GR != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
fQ:
	GS = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < GS {
		goto fR
	}
	GT = GS + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = GT
	if GT != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
fR:
	aqc = *(*int32)(unsafe.Add(a, uint32(d)))
	aqd = m.G9
	aqe = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(aqe)+uint32(_consts[92])))
	if aqc != aqd {
		goto mN
	}
	aqf = m.Env.PyDict_SetItem(m, b, GU, bC)
	a = m.M
	GV = aqf
mO:
	if 0 <= GV {
		goto mP
	}
	B = b
	C = pJ
	D = bC
	E = 0
	goto e
fP:
	iJ = 0
	f = b
	g = pJ
	h = iJ
	i = iJ
	j = GK
	k = iJ
	l = iJ
	n = bB
	o = iJ
	p = iJ
	goto b
aw:
	iI = 0
	f = b
	g = pJ
	h = iI
	i = iI
	j = aX
	k = iI
	l = iI
	n = bB
	o = iI
	p = iI
	goto b
mN:
	aqg = m.Env.PyObject_SetItem(m, b, GU, bC)
	a = m.M
	GV = aqg
	goto mO
mP:
	GW = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < GW {
		goto fS
	}
	GX = GW + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = GX
	if GX != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
fS:
	sT = 377
	ey = m.Env.PyDict_New(m)
	a = m.M
	if ey == 0 {
		av = sT
		goto n
	}
	GY = 0
	GZ = m.G1
	aqh = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[88])))
	aqi = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[94])))
	aqj = m.Env.PyDict_SetItem(m, ey, aqh, aqi)
	a = m.M
	if aqj < GY {
		Zb = GY
		goto fT
	}
	pK = 0
	kj = m.G1
	aqk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[215])))
	aql = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[82])))
	aqm = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[1])))
	aqn = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[216])))
	cR = Fn2377(m, kj+688128, pK, aqk, pK, aql, aqm, aqn)
	a = m.M
	if cR == pK {
		Zb = pK
		goto fT
	}
	aqo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR)+76)) = ey
	kk = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < kk {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = kk + 1
	if kk == 1073741823 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = kk
	if kk != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
bn:
	aqp = *(*int32)(unsafe.Add(a, uint32(d)))
	aqq = m.G9
	aqr = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(aqr)+uint32(_consts[217])))
	if aqp != aqq {
		goto mQ
	}
	aqs = m.Env.PyDict_SetItem(m, b, G4, cR)
	a = m.M
	Ha = aqs
mR:
	if 0 <= Ha {
		goto mS
	}
	gm = 0
	f = b
	g = sT
	h = gm
	i = gm
	j = cR
	k = gm
	l = gm
	n = gm
	o = gm
	p = gm
	goto b
n:
	Zc = 0
	B = b
	C = av
	D = Zc
	E = Zc
	goto e
fT:
	aB = b
	aC = sT
	aD = ey
	aE = 0
	aF = Zb
	goto o
mQ:
	aqt = m.Env.PyObject_SetItem(m, b, G4, cR)
	a = m.M
	Ha = aqt
	goto mR
mS:
	Hb = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < Hb {
		goto fU
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = Hc
	if Hc != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
fU:
	sU = 380
	aqu = m.G1
	aqv = *(*int32)(unsafe.Add(a, uint32(aqu)+uint32(_consts[29])))
	ez = Fn2371(m, aqv)
	a = m.M
	if ez == 0 {
		ZX = b
		ZY = sU
		ZZ = 0
		goto ed
	}
	aqw = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(aqw)+uint32(_consts[63])))
	aqx = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	He = *(*int32)(unsafe.Add(a, uint32(aqx)+72))
	if He == 0 {
		goto mT
	}
	aqy = m.T0[He].(func(*base.Module, int32, int32) int32)(m, ez, Hd)
	a = m.M
	gn = aqy
mU:
	if gn == 0 {
		oc = b
		od = sU
		oe = ez
		goto O
	}
	Hf = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < Hf {
		goto fV
	}
	Hg = Hf + -1
	*(*int32)(unsafe.Add(a, uint32(ez))) = Hg
	if Hg != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
fV:
	aqA = m.G1
	aqB = *(*int32)(unsafe.Add(a, uint32(aqA)+uint32(_consts[218])))
	aqC = m.Env.PyObject_RichCompare(m, gn, aqB, int32(5))
	a = m.M
	Hh = Fn2372(m, aqC)
	a = m.M
	if 0 <= Hh {
		goto mV
	}
	B = b
	C = sU
	D = gn
	E = 0
	goto e
mT:
	aqz = m.Env.PyObject_GetAttr(m, ez, Hd)
	a = m.M
	gn = aqz
	goto mU
mV:
	Hi = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < Hi {
		goto fW
	}
	Hj = Hi + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = Hj
	if Hj != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
fW:
	if Hh == 0 {
		goto ax
	}
	sV = 382
	eA = m.Env.PyDict_New(m)
	a = m.M
	if eA == 0 {
		av = sV
		goto n
	}
	Hk = 0
	Hl = m.G1
	aqD = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[88])))
	aqE = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[94])))
	aqF = m.Env.PyDict_SetItem(m, eA, aqD, aqE)
	a = m.M
	if aqF < Hk {
		Za = Hk
		goto fX
	}
	pL = 0
	kl = m.G1
	aqG = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[219])))
	aqH = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[82])))
	aqI = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[1])))
	aqJ = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[220])))
	cS = Fn2377(m, kl+688144, pL, aqG, pL, aqH, aqI, aqJ)
	a = m.M
	if cS == pL {
		Za = pL
		goto fX
	}
	aqK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+76)) = eA
	km = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < km {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = km + 1
	if km == 1073741823 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(eA))) = km
	if km != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
bo:
	aqL = *(*int32)(unsafe.Add(a, uint32(d)))
	aqM = m.G9
	aqN = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(aqN)+uint32(_consts[221])))
	if aqL != aqM {
		goto mW
	}
	aqO = m.Env.PyDict_SetItem(m, b, Hm, cS)
	a = m.M
	Hn = aqO
mX:
	if 0 <= Hn {
		goto mY
	}
	gp = 0
	f = b
	g = sV
	h = gp
	i = gp
	j = cS
	k = gp
	l = gp
	n = gp
	o = gp
	p = gp
	goto b
fX:
	aB = b
	aC = sV
	aD = eA
	aE = 0
	aF = Za
	goto o
ax:
	pM = 385
	cT = m.Env.PyDict_New(m)
	a = m.M
	if cT == 0 {
		av = pM
		goto n
	}
	Hq = m.G1
	aqQ = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[88])))
	aqR = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[94])))
	aqS = m.Env.PyDict_SetItem(m, cT, aqQ, aqR)
	a = m.M
	if aqS < 0 {
		oc = b
		od = pM
		oe = cT
		goto O
	}
	kn = m.G1
	sW = 0
	aqT = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[222])))
	aqU = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[82])))
	aqV = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[1])))
	aqW = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[223])))
	cU = Fn2377(m, kn+688160, sW, aqT, sW, aqU, aqV, aqW)
	a = m.M
	if cU == sW {
		oc = b
		od = pM
		oe = cT
		goto O
	}
	aqX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cU)+76)) = cT
	ko = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ko {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ko + 1
	if ko == 1073741823 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ko
	if ko != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bp:
	aqY = *(*int32)(unsafe.Add(a, uint32(d)))
	aqZ = m.G9
	aq0 = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(aq0)+uint32(_consts[224])))
	if aqY != aqZ {
		goto mZ
	}
	aq1 = m.Env.PyDict_SetItem(m, b, Hr, cU)
	a = m.M
	Hs = aq1
m0:
	if 0 <= Hs {
		goto m1
	}
	B = b
	C = pM
	D = cU
	E = 0
	goto e
mW:
	aqP = m.Env.PyObject_SetItem(m, b, Hm, cS)
	a = m.M
	Hn = aqP
	goto mX
mY:
	Ho = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < Ho {
		goto ax
	}
	Hp = Ho + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = Hp
	if Hp != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
	goto ax
mZ:
	aq2 = m.Env.PyObject_SetItem(m, b, Hr, cU)
	a = m.M
	Hs = aq2
	goto m0
m1:
	Ht = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < Ht {
		goto fY
	}
	Hu = Ht + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = Hu
	if Hu != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
fY:
	pN = 388
	cV = m.Env.PyDict_New(m)
	a = m.M
	if cV == 0 {
		av = pN
		goto n
	}
	Hv = 0
	Hw = m.G1
	aq3 = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[88])))
	aq4 = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[94])))
	aq5 = m.Env.PyDict_SetItem(m, cV, aq3, aq4)
	a = m.M
	if !(Hv <= aq5) {
		aB = b
		aC = pN
		aD = cV
		aE = 0
		aF = Hv
		goto o
	}
	sX = 0
	kp = m.G1
	aq6 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[225])))
	aq7 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[82])))
	aq8 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[1])))
	aq9 = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[226])))
	cW = Fn2377(m, kp+688176, sX, aq6, sX, aq7, aq8, aq9)
	a = m.M
	if cW == 0 {
		aB = b
		aC = pN
		aD = cV
		aE = 0
		aF = sX
		goto o
	}
	ara = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cW)+76)) = cV
	kq = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kq {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = kq + 1
	if kq == 1073741823 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = kq
	if kq != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bq:
	arb = *(*int32)(unsafe.Add(a, uint32(d)))
	arc = m.G9
	ard = m.G1
	Hx = *(*int32)(unsafe.Add(a, uint32(ard)+uint32(_consts[227])))
	if arb != arc {
		goto m2
	}
	are = m.Env.PyDict_SetItem(m, b, Hx, cW)
	a = m.M
	Hy = are
m3:
	if 0 <= Hy {
		goto m4
	}
	gq = 0
	f = b
	g = pN
	h = gq
	i = gq
	j = cW
	k = gq
	l = gq
	n = gq
	o = gq
	p = gq
	goto b
m2:
	arf = m.Env.PyObject_SetItem(m, b, Hx, cW)
	a = m.M
	Hy = arf
	goto m3
m4:
	Hz = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < Hz {
		goto fZ
	}
	HA = Hz + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = HA
	if HA != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
fZ:
	pO = 391
	cX = m.Env.PyDict_New(m)
	a = m.M
	if cX == 0 {
		av = pO
		goto n
	}
	HB = m.G1
	arg = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[88])))
	arh = *(*int32)(unsafe.Add(a, uint32(HB)+uint32(_consts[120])))
	ari = m.Env.PyDict_SetItem(m, cX, arg, arh)
	a = m.M
	if ari < 0 {
		L = pO
		N = cX
		goto g
	}
	kr = m.G1
	sY = 0
	arj = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[228])))
	ark = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[82])))
	arl = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[1])))
	arm = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[229])))
	cY = Fn2377(m, kr+688192, sY, arj, sY, ark, arl, arm)
	a = m.M
	if cY == sY {
		L = pO
		N = cX
		goto g
	}
	arn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+76)) = cX
	ks = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < ks {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ks + 1
	if ks == 1073741823 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = ks
	if ks != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
br:
	aro = *(*int32)(unsafe.Add(a, uint32(d)))
	arp = m.G9
	arq = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(arq)+uint32(_consts[230])))
	if aro != arp {
		goto m5
	}
	arr = m.Env.PyDict_SetItem(m, b, HC, cY)
	a = m.M
	HD = arr
m6:
	if 0 <= HD {
		goto m7
	}
	B = b
	C = pO
	D = cY
	E = 0
	goto e
g:
	Y9 = 0
	aB = b
	aC = L
	aD = Y9
	aE = Y9
	aF = N
	goto o
m5:
	ars = m.Env.PyObject_SetItem(m, b, HC, cY)
	a = m.M
	HD = ars
	goto m6
m7:
	HE = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < HE {
		goto f0
	}
	HF = HE + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = HF
	if HF != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
f0:
	sZ = 394
	eB = m.Env.PyDict_New(m)
	a = m.M
	if eB == 0 {
		av = sZ
		goto n
	}
	HG = 0
	HH = m.G1
	art = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[88])))
	aru = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[113])))
	arv = m.Env.PyDict_SetItem(m, eB, art, aru)
	a = m.M
	if arv < HG {
		Y8 = HG
		goto f1
	}
	pP = 0
	kt = m.G1
	arw = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[231])))
	arx = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[82])))
	ary = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[1])))
	arz = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[232])))
	cZ = Fn2377(m, kt+688208, pP, arw, pP, arx, ary, arz)
	a = m.M
	if cZ == pP {
		Y8 = pP
		goto f1
	}
	arA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cZ)+76)) = eB
	ku = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < ku {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = ku + 1
	if ku == 1073741823 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = ku
	if ku != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
bs:
	arB = *(*int32)(unsafe.Add(a, uint32(d)))
	arC = m.G9
	arD = m.G1
	HI = *(*int32)(unsafe.Add(a, uint32(arD)+uint32(_consts[233])))
	if arB != arC {
		goto m8
	}
	arE = m.Env.PyDict_SetItem(m, b, HI, cZ)
	a = m.M
	HJ = arE
m9:
	if 0 <= HJ {
		goto na
	}
	gr = 0
	f = b
	g = sZ
	h = gr
	i = gr
	j = cZ
	k = gr
	l = gr
	n = gr
	o = gr
	p = gr
	goto b
f1:
	aB = b
	aC = sZ
	aD = eB
	aE = 0
	aF = Y8
	goto o
m8:
	arF = m.Env.PyObject_SetItem(m, b, HI, cZ)
	a = m.M
	HJ = arF
	goto m9
na:
	HK = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < HK {
		goto f2
	}
	HL = HK + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = HL
	if HL != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
f2:
	kv = 397
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		av = kv
		goto n
	}
	HM = m.G1
	arG = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[234])))
	arH = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[95])))
	arI = m.Env.PyDict_SetItem(m, aY, arG, arH)
	a = m.M
	if arI < 0 {
		L = kv
		N = aY
		goto g
	}
	HN = m.G1
	arJ = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[88])))
	arK = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[181])))
	arL = m.Env.PyDict_SetItem(m, aY, arJ, arK)
	a = m.M
	if arL < 0 {
		L = kv
		N = aY
		goto g
	}
	kw = m.G1
	s0 = 0
	arM = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[235])))
	arN = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[82])))
	arO = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[1])))
	arP = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[236])))
	c0 = Fn2377(m, kw+688224, s0, arM, s0, arN, arO, arP)
	a = m.M
	if c0 == s0 {
		L = kv
		N = aY
		goto g
	}
	arQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+76)) = aY
	kx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < kx {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = kx + 1
	if kx == 1073741823 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = kx
	if kx != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
bt:
	arR = *(*int32)(unsafe.Add(a, uint32(d)))
	arS = m.G9
	arT = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(arT)+uint32(_consts[237])))
	if arR != arS {
		goto nb
	}
	arU = m.Env.PyDict_SetItem(m, b, HO, c0)
	a = m.M
	HP = arU
nc:
	if 0 <= HP {
		goto nd
	}
	B = b
	C = kv
	D = c0
	E = 0
	goto e
nb:
	arV = m.Env.PyObject_SetItem(m, b, HO, c0)
	a = m.M
	HP = arV
	goto nc
nd:
	HQ = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < HQ {
		goto f3
	}
	HR = HQ + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = HR
	if HR != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
f3:
	s1 = 401
	c1 = m.Env.PyDict_New(m)
	a = m.M
	if c1 == 0 {
		av = s1
		goto n
	}
	HS = 0
	HT = m.G1
	arW = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[234])))
	arX = *(*int32)(unsafe.Add(a, uint32(HT)+uint32(_consts[238])))
	arY = m.Env.PyDict_SetItem(m, c1, arW, arX)
	a = m.M
	if arY < HS {
		v4 = HS
		goto bu
	}
	HU = 0
	HV = m.G1
	arZ = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[88])))
	ar0 = *(*int32)(unsafe.Add(a, uint32(HV)+uint32(_consts[181])))
	ar1 = m.Env.PyDict_SetItem(m, c1, arZ, ar0)
	a = m.M
	if ar1 < HU {
		v4 = HU
		goto bu
	}
	pQ = 0
	ky = m.G1
	ar2 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[239])))
	ar3 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[82])))
	ar4 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[1])))
	ar5 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[240])))
	c2 = Fn2377(m, ky+688240, pQ, ar2, pQ, ar3, ar4, ar5)
	a = m.M
	if c2 == pQ {
		v4 = pQ
		goto bu
	}
	ar6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+76)) = c1
	kz = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < kz {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = kz + 1
	if kz == 1073741823 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = kz
	if kz != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bv:
	ar7 = *(*int32)(unsafe.Add(a, uint32(d)))
	ar8 = m.G9
	ar9 = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(ar9)+uint32(_consts[241])))
	if ar7 != ar8 {
		goto ne
	}
	asa = m.Env.PyDict_SetItem(m, b, HW, c2)
	a = m.M
	HX = asa
nf:
	if 0 <= HX {
		goto ng
	}
	gs = 0
	f = b
	g = s1
	h = gs
	i = gs
	j = c2
	k = gs
	l = gs
	n = gs
	o = gs
	p = gs
	goto b
bu:
	aB = b
	aC = s1
	aD = c1
	aE = 0
	aF = v4
	goto o
ne:
	asb = m.Env.PyObject_SetItem(m, b, HW, c2)
	a = m.M
	HX = asb
	goto nf
ng:
	HY = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < HY {
		goto f4
	}
	HZ = HY + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = HZ
	if HZ != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
f4:
	kA = 405
	aZ = m.Env.PyDict_New(m)
	a = m.M
	if aZ == 0 {
		av = kA
		goto n
	}
	H0 = m.G1
	asc = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[234])))
	asd = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[238])))
	ase = m.Env.PyDict_SetItem(m, aZ, asc, asd)
	a = m.M
	if ase < 0 {
		L = kA
		N = aZ
		goto g
	}
	H1 = m.G1
	asf = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[88])))
	asg = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[181])))
	ash = m.Env.PyDict_SetItem(m, aZ, asf, asg)
	a = m.M
	if ash < 0 {
		L = kA
		N = aZ
		goto g
	}
	kB = m.G1
	s2 = 0
	asi = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[242])))
	asj = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[82])))
	ask = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[1])))
	asl = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[243])))
	c3 = Fn2377(m, kB+688256, s2, asi, s2, asj, ask, asl)
	a = m.M
	if c3 == s2 {
		L = kA
		N = aZ
		goto g
	}
	asm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+76)) = aZ
	kC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < kC {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kC + 1
	if kC == 1073741823 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = kC
	if kC != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bw:
	asn = *(*int32)(unsafe.Add(a, uint32(d)))
	aso = m.G9
	asp = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(asp)+uint32(_consts[244])))
	if asn != aso {
		goto nh
	}
	asq = m.Env.PyDict_SetItem(m, b, H2, c3)
	a = m.M
	H3 = asq
ni:
	if 0 <= H3 {
		goto nj
	}
	B = b
	C = kA
	D = c3
	E = 0
	goto e
nh:
	asr = m.Env.PyObject_SetItem(m, b, H2, c3)
	a = m.M
	H3 = asr
	goto ni
nj:
	H4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < H4 {
		goto f5
	}
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = H5
	if H5 != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
f5:
	s3 = 409
	c4 = m.Env.PyDict_New(m)
	a = m.M
	if c4 == 0 {
		av = s3
		goto n
	}
	H6 = 0
	H7 = m.G1
	ass = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[234])))
	ast = *(*int32)(unsafe.Add(a, uint32(H7)+uint32(_consts[238])))
	asu = m.Env.PyDict_SetItem(m, c4, ass, ast)
	a = m.M
	if asu < H6 {
		v3 = H6
		goto bx
	}
	H8 = 0
	H9 = m.G1
	asv = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[88])))
	asw = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[181])))
	asx = m.Env.PyDict_SetItem(m, c4, asv, asw)
	a = m.M
	if asx < H8 {
		v3 = H8
		goto bx
	}
	pR = 0
	kD = m.G1
	asy = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[245])))
	asz = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[82])))
	asA = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[1])))
	asB = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[246])))
	c5 = Fn2377(m, kD+688272, pR, asy, pR, asz, asA, asB)
	a = m.M
	if c5 == pR {
		v3 = pR
		goto bx
	}
	asC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+76)) = c4
	kE = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < kE {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = kE + 1
	if kE == 1073741823 {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = kE
	if kE != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
by:
	asD = *(*int32)(unsafe.Add(a, uint32(d)))
	asE = m.G9
	asF = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(asF)+uint32(_consts[247])))
	if asD != asE {
		goto nk
	}
	asG = m.Env.PyDict_SetItem(m, b, Ia, c5)
	a = m.M
	Ib = asG
nl:
	if 0 <= Ib {
		goto nm
	}
	gt = 0
	f = b
	g = s3
	h = gt
	i = gt
	j = c5
	k = gt
	l = gt
	n = gt
	o = gt
	p = gt
	goto b
bx:
	aB = b
	aC = s3
	aD = c4
	aE = 0
	aF = v3
	goto o
nk:
	asH = m.Env.PyObject_SetItem(m, b, Ia, c5)
	a = m.M
	Ib = asH
	goto nl
nm:
	Ic = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < Ic {
		goto f6
	}
	Id = Ic + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = Id
	if Id != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
f6:
	kF = 413
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		av = kF
		goto n
	}
	Ie = m.G1
	asI = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[234])))
	asJ = *(*int32)(unsafe.Add(a, uint32(Ie)+uint32(_consts[238])))
	asK = m.Env.PyDict_SetItem(m, a0, asI, asJ)
	a = m.M
	if asK < 0 {
		L = kF
		N = a0
		goto g
	}
	If = m.G1
	asL = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[88])))
	asM = *(*int32)(unsafe.Add(a, uint32(If)+uint32(_consts[181])))
	asN = m.Env.PyDict_SetItem(m, a0, asL, asM)
	a = m.M
	if asN < 0 {
		L = kF
		N = a0
		goto g
	}
	kG = m.G1
	s4 = 0
	asO = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[248])))
	asP = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[82])))
	asQ = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[1])))
	asR = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[249])))
	c6 = Fn2377(m, kG+688288, s4, asO, s4, asP, asQ, asR)
	a = m.M
	if c6 == s4 {
		L = kF
		N = a0
		goto g
	}
	asS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+76)) = a0
	kH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kH {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = kH + 1
	if kH == 1073741823 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = kH
	if kH != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bz:
	asT = *(*int32)(unsafe.Add(a, uint32(d)))
	asU = m.G9
	asV = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(asV)+uint32(_consts[250])))
	if asT != asU {
		goto nn
	}
	asW = m.Env.PyDict_SetItem(m, b, Ig, c6)
	a = m.M
	Ih = asW
no:
	if 0 <= Ih {
		goto np
	}
	B = b
	C = kF
	D = c6
	E = 0
	goto e
nn:
	asX = m.Env.PyObject_SetItem(m, b, Ig, c6)
	a = m.M
	Ih = asX
	goto no
np:
	Ii = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < Ii {
		goto f7
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = Ij
	if Ij != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
f7:
	s5 = 417
	c7 = m.Env.PyDict_New(m)
	a = m.M
	if c7 == 0 {
		av = s5
		goto n
	}
	Ik = 0
	Il = m.G1
	asY = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[234])))
	asZ = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[212])))
	as0 = m.Env.PyDict_SetItem(m, c7, asY, asZ)
	a = m.M
	if as0 < Ik {
		v2 = Ik
		goto bA
	}
	Im = 0
	In = m.G1
	as1 = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[88])))
	as2 = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[65])))
	as3 = m.Env.PyDict_SetItem(m, c7, as1, as2)
	a = m.M
	if as3 < Im {
		v2 = Im
		goto bA
	}
	pS = 0
	kI = m.G1
	as4 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[251])))
	as5 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[82])))
	as6 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[1])))
	as7 = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[252])))
	c8 = Fn2377(m, kI+688304, pS, as4, pS, as5, as6, as7)
	a = m.M
	if c8 == pS {
		v2 = pS
		goto bA
	}
	as8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+76)) = c7
	kJ = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < kJ {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = kJ + 1
	if kJ == 1073741823 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = kJ
	if kJ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bB:
	as9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ata = m.G9
	atb = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(atb)+uint32(_consts[253])))
	if as9 != ata {
		goto nq
	}
	atc = m.Env.PyDict_SetItem(m, b, Io, c8)
	a = m.M
	Ip = atc
nr:
	if 0 <= Ip {
		goto ns
	}
	gu = 0
	f = b
	g = s5
	h = gu
	i = gu
	j = c8
	k = gu
	l = gu
	n = gu
	o = gu
	p = gu
	goto b
bA:
	aB = b
	aC = s5
	aD = c7
	aE = 0
	aF = v2
	goto o
nq:
	atd = m.Env.PyObject_SetItem(m, b, Io, c8)
	a = m.M
	Ip = atd
	goto nr
ns:
	Iq = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < Iq {
		goto f8
	}
	Ir = Iq + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = Ir
	if Ir != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
f8:
	kK = 420
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		av = kK
		goto n
	}
	Is = m.G1
	ate = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[234])))
	atf = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[212])))
	atg = m.Env.PyDict_SetItem(m, a1, ate, atf)
	a = m.M
	if atg < 0 {
		L = kK
		N = a1
		goto g
	}
	It = m.G1
	ath = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[88])))
	ati = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[65])))
	atj = m.Env.PyDict_SetItem(m, a1, ath, ati)
	a = m.M
	if atj < 0 {
		L = kK
		N = a1
		goto g
	}
	kL = m.G1
	s6 = 0
	atk = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[254])))
	atl = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[82])))
	atm = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[1])))
	atn = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[255])))
	c9 = Fn2377(m, kL+688320, s6, atk, s6, atl, atm, atn)
	a = m.M
	if c9 == s6 {
		L = kK
		N = a1
		goto g
	}
	ato = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+76)) = a1
	kM = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < kM {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = kM + 1
	if kM == 1073741823 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = kM
	if kM != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bC:
	atp = *(*int32)(unsafe.Add(a, uint32(d)))
	atq = m.G9
	atr = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(atr)+uint32(_consts[256])))
	if atp != atq {
		goto nt
	}
	ats = m.Env.PyDict_SetItem(m, b, Iu, c9)
	a = m.M
	Iv = ats
nu:
	if 0 <= Iv {
		goto nv
	}
	B = b
	C = kK
	D = c9
	E = 0
	goto e
nt:
	att = m.Env.PyObject_SetItem(m, b, Iu, c9)
	a = m.M
	Iv = att
	goto nu
nv:
	Iw = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < Iw {
		goto f9
	}
	Ix = Iw + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = Ix
	if Ix != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
f9:
	pT = 423
	eC = m.Env.PyDict_New(m)
	a = m.M
	if eC == 0 {
		av = pT
		goto n
	}
	Iy = 0
	Iz = m.G1
	atu = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[88])))
	atv = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[87])))
	atw = m.Env.PyDict_SetItem(m, eC, atu, atv)
	a = m.M
	if atw < Iy {
		Y7 = Iy
		goto ga
	}
	pU = 0
	kN = m.G1
	atx = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[257])))
	aty = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[82])))
	atz = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[1])))
	atA = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[258])))
	gv = Fn2377(m, kN+688336, pU, atx, pU, aty, atz, atA)
	a = m.M
	if gv == pU {
		Y7 = pU
		goto ga
	}
	atB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gv)+76)) = eC
	kO = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < kO {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = kO + 1
	if kO == 1073741823 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = kO
	if kO != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
bD:
	IA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = IA
	atC = m.G1
	atD = *(*int32)(unsafe.Add(a, uint32(atC)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gv
	gw = Fn2378(m, atD, c+52, -2147483647)
	a = m.M
	IB = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < IB {
		goto gb
	}
	IC = IB + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = IC
	if IC != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
gb:
	if gw == 0 {
		L = pT
		N = IA
		goto g
	}
	atE = *(*int32)(unsafe.Add(a, uint32(d)))
	atF = m.G9
	atG = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(atG)+uint32(_consts[84])))
	if atE != atF {
		goto nw
	}
	atH = m.Env.PyDict_SetItem(m, b, ID, gw)
	a = m.M
	IE = atH
nx:
	if 0 <= IE {
		goto ny
	}
	B = b
	C = pT
	D = gw
	E = 0
	goto e
ga:
	iH = 0
	f = b
	g = pT
	h = iH
	i = iH
	j = Y7
	k = iH
	l = iH
	n = eC
	o = iH
	p = iH
	goto b
nw:
	atI = m.Env.PyObject_SetItem(m, b, ID, gw)
	a = m.M
	IE = atI
	goto nx
ny:
	IF = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < IF {
		goto gc
	}
	IG = IF + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = IG
	if IG != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
gc:
	kP = 428
	da = m.Env.PyDict_New(m)
	a = m.M
	if da == 0 {
		av = kP
		goto n
	}
	IH = m.G1
	atJ = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[88])))
	atK = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[259])))
	atL = m.Env.PyDict_SetItem(m, da, atJ, atK)
	a = m.M
	if atL < 0 {
		L = kP
		N = da
		goto g
	}
	kQ = m.G1
	s7 = 0
	atM = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[260])))
	atN = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[82])))
	atO = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[1])))
	atP = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[261])))
	gx = Fn2377(m, kQ+688352, s7, atM, s7, atN, atO, atP)
	a = m.M
	if gx == s7 {
		L = kP
		N = da
		goto g
	}
	atQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gx)+76)) = da
	kR = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < kR {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = kR + 1
	if kR == 1073741823 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = kR
	if kR != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bE:
	II = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = II
	atR = m.G1
	atS = *(*int32)(unsafe.Add(a, uint32(atR)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gx
	gy = Fn2378(m, atS, c+52, -2147483647)
	a = m.M
	IJ = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < IJ {
		goto gd
	}
	IK = IJ + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = IK
	if IK != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
gd:
	if gy == 0 {
		L = kP
		N = II
		goto g
	}
	atT = *(*int32)(unsafe.Add(a, uint32(d)))
	atU = m.G9
	atV = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(atV)+uint32(_consts[262])))
	if atT != atU {
		goto nz
	}
	atW = m.Env.PyDict_SetItem(m, b, IL, gy)
	a = m.M
	IM = atW
nA:
	if 0 <= IM {
		goto nB
	}
	B = b
	C = kP
	D = gy
	E = 0
	goto e
nz:
	atX = m.Env.PyObject_SetItem(m, b, IL, gy)
	a = m.M
	IM = atX
	goto nA
nB:
	IN = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < IN {
		goto ge
	}
	IO = IN + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = IO
	if IO != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
ge:
	pV = 432
	eD = m.Env.PyDict_New(m)
	a = m.M
	if eD == 0 {
		av = pV
		goto n
	}
	IP = 0
	IQ = m.G1
	atY = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[88])))
	atZ = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[94])))
	at0 = m.Env.PyDict_SetItem(m, eD, atY, atZ)
	a = m.M
	if at0 < IP {
		Y6 = IP
		goto gf
	}
	pW = 0
	kS = m.G1
	at1 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[263])))
	at2 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[82])))
	at3 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[1])))
	at4 = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[264])))
	gz = Fn2377(m, kS+688368, pW, at1, pW, at2, at3, at4)
	a = m.M
	if gz == pW {
		Y6 = pW
		goto gf
	}
	at5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gz)+76)) = eD
	kT = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < kT {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = kT + 1
	if kT == 1073741823 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = kT
	if kT != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
bF:
	IR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = IR
	at6 = m.G1
	at7 = *(*int32)(unsafe.Add(a, uint32(at6)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gz
	gA = Fn2378(m, at7, c+52, -2147483647)
	a = m.M
	IS = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < IS {
		goto gg
	}
	IT = IS + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = IT
	if IT != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
gg:
	if gA == 0 {
		L = pV
		N = IR
		goto g
	}
	at8 = *(*int32)(unsafe.Add(a, uint32(d)))
	at9 = m.G9
	aua = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(aua)+uint32(_consts[265])))
	if at8 != at9 {
		goto nC
	}
	aub = m.Env.PyDict_SetItem(m, b, IU, gA)
	a = m.M
	IV = aub
nD:
	if 0 <= IV {
		goto nE
	}
	B = b
	C = pV
	D = gA
	E = 0
	goto e
gf:
	v1 = 0
	hw = b
	hx = pV
	hy = v1
	hz = v1
	hA = Y6
	hB = v1
	hC = eD
	goto E
nC:
	auc = m.Env.PyObject_SetItem(m, b, IU, gA)
	a = m.M
	IV = auc
	goto nD
nE:
	IW = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < IW {
		goto gh
	}
	IX = IW + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = IX
	if IX != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
gh:
	pX = 436
	eE = m.Env.PyDict_New(m)
	a = m.M
	if eE == 0 {
		av = pX
		goto n
	}
	IY = 0
	IZ = m.G1
	aud = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[88])))
	aue = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[94])))
	auf = m.Env.PyDict_SetItem(m, eE, aud, aue)
	a = m.M
	if auf < IY {
		Y5 = IY
		goto gi
	}
	pY = 0
	kU = m.G1
	aug = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[266])))
	auh = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[82])))
	aui = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[1])))
	auj = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[267])))
	gB = Fn2377(m, kU+688384, pY, aug, pY, auh, aui, auj)
	a = m.M
	if gB == pY {
		Y5 = pY
		goto gi
	}
	auk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gB)+76)) = eE
	kV = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < kV {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = kV + 1
	if kV == 1073741823 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = kV
	if kV != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
bG:
	I0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I0
	aul = m.G1
	aum = *(*int32)(unsafe.Add(a, uint32(aul)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gB
	gC = Fn2378(m, aum, c+52, -2147483647)
	a = m.M
	I1 = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < I1 {
		goto gj
	}
	I2 = I1 + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = I2
	if I2 != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
gj:
	if gC == 0 {
		L = pX
		N = I0
		goto g
	}
	aun = *(*int32)(unsafe.Add(a, uint32(d)))
	auo = m.G9
	aup = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(aup)+uint32(_consts[268])))
	if aun != auo {
		goto nF
	}
	auq = m.Env.PyDict_SetItem(m, b, I3, gC)
	a = m.M
	I4 = auq
nG:
	if 0 <= I4 {
		goto nH
	}
	B = b
	C = pX
	D = gC
	E = 0
	goto e
gi:
	iG = 0
	f = b
	g = pX
	h = iG
	i = iG
	j = Y5
	k = iG
	l = iG
	n = eE
	o = iG
	p = iG
	goto b
nF:
	aur = m.Env.PyObject_SetItem(m, b, I3, gC)
	a = m.M
	I4 = aur
	goto nG
nH:
	I5 = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < I5 {
		goto gk
	}
	I6 = I5 + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = I6
	if I6 != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
gk:
	kW = 440
	db = m.Env.PyDict_New(m)
	a = m.M
	if db == 0 {
		W = kW
		goto j
	}
	I7 = m.G1
	aus = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[88])))
	aut = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[94])))
	auu = m.Env.PyDict_SetItem(m, db, aus, aut)
	a = m.M
	if auu < 0 {
		L = kW
		N = db
		goto g
	}
	kX = m.G1
	s8 = 0
	auv = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[269])))
	auw = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[82])))
	aux = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[1])))
	auy = *(*int32)(unsafe.Add(a, uint32(kX)+uint32(_consts[270])))
	gD = Fn2377(m, kX+688400, s8, auv, s8, auw, aux, auy)
	a = m.M
	if gD == s8 {
		L = kW
		N = db
		goto g
	}
	auz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gD)+76)) = db
	kY = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < kY {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = kY + 1
	if kY == 1073741823 {
		goto bH
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = kY
	if kY != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bH:
	I8 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = I8
	auA = m.G1
	auB = *(*int32)(unsafe.Add(a, uint32(auA)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gD
	gE = Fn2378(m, auB, c+52, -2147483647)
	a = m.M
	I9 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < I9 {
		goto gl
	}
	Ja = I9 + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = Ja
	if Ja != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
gl:
	if gE == 0 {
		L = kW
		N = I8
		goto g
	}
	auC = *(*int32)(unsafe.Add(a, uint32(d)))
	auD = m.G9
	auE = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(auE)+uint32(_consts[271])))
	if auC != auD {
		goto nI
	}
	auF = m.Env.PyDict_SetItem(m, b, Jb, gE)
	a = m.M
	Jc = auF
nJ:
	if 0 <= Jc {
		goto nK
	}
	B = b
	C = kW
	D = gE
	E = 0
	goto e
j:
	v0 = 0
	P = b
	Q = W
	R = v0
	S = v0
	T = v0
	goto h
nI:
	auG = m.Env.PyObject_SetItem(m, b, Jb, gE)
	a = m.M
	Jc = auG
	goto nJ
nK:
	Jd = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < Jd {
		goto gm
	}
	Je = Jd + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = Je
	if Je != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
gm:
	pZ = 444
	eF = m.Env.PyDict_New(m)
	a = m.M
	if eF == 0 {
		W = pZ
		goto j
	}
	Jf = 0
	Jg = m.G1
	auH = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[88])))
	auI = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[272])))
	auJ = m.Env.PyDict_SetItem(m, eF, auH, auI)
	a = m.M
	if auJ < Jf {
		Y4 = Jf
		goto gn
	}
	p0 = 0
	kZ = m.G1
	auK = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[273])))
	auL = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[82])))
	auM = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[1])))
	auN = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[274])))
	gF = Fn2377(m, kZ+688416, p0, auK, p0, auL, auM, auN)
	a = m.M
	if gF == p0 {
		Y4 = p0
		goto gn
	}
	auO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gF)+76)) = eF
	k0 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < k0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = k0 + 1
	if k0 == 1073741823 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = k0
	if k0 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
bI:
	Jh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Jh
	auP = m.G1
	auQ = *(*int32)(unsafe.Add(a, uint32(auP)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gF
	gG = Fn2378(m, auQ, c+52, -2147483647)
	a = m.M
	Ji = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < Ji {
		goto gp
	}
	Jj = Ji + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = Jj
	if Jj != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
gp:
	if gG == 0 {
		L = pZ
		N = Jh
		goto g
	}
	auR = *(*int32)(unsafe.Add(a, uint32(d)))
	auS = m.G9
	auT = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(auT)+uint32(_consts[275])))
	if auR != auS {
		goto nL
	}
	auU = m.Env.PyDict_SetItem(m, b, Jk, gG)
	a = m.M
	Jl = auU
nM:
	if 0 <= Jl {
		goto nN
	}
	B = b
	C = pZ
	D = gG
	E = 0
	goto e
gn:
	vZ = 0
	hw = b
	hx = pZ
	hy = vZ
	hz = vZ
	hA = Y4
	hB = vZ
	hC = eF
	goto E
nL:
	auV = m.Env.PyObject_SetItem(m, b, Jk, gG)
	a = m.M
	Jl = auV
	goto nM
nN:
	Jm = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < Jm {
		goto gq
	}
	Jn = Jm + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = Jn
	if Jn != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
gq:
	p1 = 448
	eG = m.Env.PyDict_New(m)
	a = m.M
	if eG == 0 {
		W = p1
		goto j
	}
	Jo = 0
	Jp = m.G1
	auW = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[88])))
	auX = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[65])))
	auY = m.Env.PyDict_SetItem(m, eG, auW, auX)
	a = m.M
	if auY < Jo {
		Y3 = Jo
		goto gr
	}
	p2 = 0
	k1 = m.G1
	auZ = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[276])))
	au0 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[82])))
	au1 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[1])))
	au2 = *(*int32)(unsafe.Add(a, uint32(k1)+uint32(_consts[277])))
	gH = Fn2377(m, k1+688432, p2, auZ, p2, au0, au1, au2)
	a = m.M
	if gH == p2 {
		Y3 = p2
		goto gr
	}
	au3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gH)+76)) = eG
	k2 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < k2 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = k2 + 1
	if k2 == 1073741823 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(eG))) = k2
	if k2 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
bJ:
	Jq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Jq
	au4 = m.G1
	au5 = *(*int32)(unsafe.Add(a, uint32(au4)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gH
	gI = Fn2378(m, au5, c+52, -2147483647)
	a = m.M
	Jr = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < Jr {
		goto gs
	}
	Js = Jr + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = Js
	if Js != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
gs:
	if gI == 0 {
		L = p1
		N = Jq
		goto g
	}
	au6 = *(*int32)(unsafe.Add(a, uint32(d)))
	au7 = m.G9
	au8 = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(au8)+uint32(_consts[278])))
	if au6 != au7 {
		goto nO
	}
	au9 = m.Env.PyDict_SetItem(m, b, Jt, gI)
	a = m.M
	Ju = au9
nP:
	if 0 <= Ju {
		goto nQ
	}
	B = b
	C = p1
	D = gI
	E = 0
	goto e
gr:
	iF = 0
	f = b
	g = p1
	h = iF
	i = iF
	j = Y3
	k = iF
	l = iF
	n = eG
	o = iF
	p = iF
	goto b
nO:
	ava = m.Env.PyObject_SetItem(m, b, Jt, gI)
	a = m.M
	Ju = ava
	goto nP
nQ:
	Jv = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < Jv {
		goto gt
	}
	Jw = Jv + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = Jw
	if Jw != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
gt:
	k3 = 452
	dc = m.Env.PyDict_New(m)
	a = m.M
	if dc == 0 {
		W = k3
		goto j
	}
	Jx = m.G1
	avb = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[88])))
	avc = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[94])))
	avd = m.Env.PyDict_SetItem(m, dc, avb, avc)
	a = m.M
	if avd < 0 {
		L = k3
		N = dc
		goto g
	}
	k4 = m.G1
	s9 = 0
	ave = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[279])))
	avf = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[82])))
	avg = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[1])))
	avh = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[280])))
	gJ = Fn2377(m, k4+688448, s9, ave, s9, avf, avg, avh)
	a = m.M
	if gJ == s9 {
		L = k3
		N = dc
		goto g
	}
	avi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gJ)+76)) = dc
	k5 = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < k5 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = k5 + 1
	if k5 == 1073741823 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = k5
	if k5 != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
bK:
	Jy = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Jy
	avj = m.G1
	avk = *(*int32)(unsafe.Add(a, uint32(avj)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gJ
	gK = Fn2378(m, avk, c+52, -2147483647)
	a = m.M
	Jz = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < Jz {
		goto gu
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = JA
	if JA != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
gu:
	if gK == 0 {
		L = k3
		N = Jy
		goto g
	}
	avl = *(*int32)(unsafe.Add(a, uint32(d)))
	avm = m.G9
	avn = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(avn)+uint32(_consts[93])))
	if avl != avm {
		goto nR
	}
	avo = m.Env.PyDict_SetItem(m, b, JB, gK)
	a = m.M
	JC = avo
nS:
	if 0 <= JC {
		goto nT
	}
	B = b
	C = k3
	D = gK
	E = 0
	goto e
nR:
	avp = m.Env.PyObject_SetItem(m, b, JB, gK)
	a = m.M
	JC = avp
	goto nS
nT:
	JD = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < JD {
		goto gv
	}
	JE = JD + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = JE
	if JE != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
gv:
	p3 = 456
	eH = m.Env.PyDict_New(m)
	a = m.M
	if eH == 0 {
		W = p3
		goto j
	}
	JF = 0
	JG = m.G1
	avq = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[88])))
	avr = *(*int32)(unsafe.Add(a, uint32(JG)+uint32(_consts[94])))
	avs = m.Env.PyDict_SetItem(m, eH, avq, avr)
	a = m.M
	if avs < JF {
		Y2 = JF
		goto gw
	}
	p4 = 0
	k6 = m.G1
	avt = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[281])))
	avu = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[82])))
	avv = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[1])))
	avw = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[282])))
	gL = Fn2377(m, k6+688464, p4, avt, p4, avu, avv, avw)
	a = m.M
	if gL == p4 {
		Y2 = p4
		goto gw
	}
	avx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gL)+76)) = eH
	k7 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < k7 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = k7 + 1
	if k7 == 1073741823 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = k7
	if k7 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
bL:
	JH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = JH
	avy = m.G1
	avz = *(*int32)(unsafe.Add(a, uint32(avy)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gL
	gM = Fn2378(m, avz, c+52, -2147483647)
	a = m.M
	JI = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < JI {
		goto gx
	}
	JJ = JI + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = JJ
	if JJ != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
gx:
	if gM == 0 {
		L = p3
		N = JH
		goto g
	}
	avA = *(*int32)(unsafe.Add(a, uint32(d)))
	avB = m.G9
	avC = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(avC)+uint32(_consts[283])))
	if avA != avB {
		goto nU
	}
	avD = m.Env.PyDict_SetItem(m, b, JK, gM)
	a = m.M
	JL = avD
nV:
	if 0 <= JL {
		goto nW
	}
	B = b
	C = p3
	D = gM
	E = 0
	goto e
gw:
	vY = 0
	hw = b
	hx = p3
	hy = vY
	hz = vY
	hA = Y2
	hB = vY
	hC = eH
	goto E
nU:
	avE = m.Env.PyObject_SetItem(m, b, JK, gM)
	a = m.M
	JL = avE
	goto nV
nW:
	JM = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < JM {
		goto gy
	}
	JN = JM + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = JN
	if JN != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
gy:
	p5 = 460
	eI = m.Env.PyDict_New(m)
	a = m.M
	if eI == 0 {
		W = p5
		goto j
	}
	JO = 0
	JP = m.G1
	avF = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[88])))
	avG = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[284])))
	avH = m.Env.PyDict_SetItem(m, eI, avF, avG)
	a = m.M
	if avH < JO {
		Y1 = JO
		goto gz
	}
	p6 = 0
	k8 = m.G1
	avI = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[285])))
	avJ = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[82])))
	avK = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[1])))
	avL = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[286])))
	gN = Fn2377(m, k8+688480, p6, avI, p6, avJ, avK, avL)
	a = m.M
	if gN == p6 {
		Y1 = p6
		goto gz
	}
	avM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gN)+76)) = eI
	k9 = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < k9 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = k9 + 1
	if k9 == 1073741823 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = k9
	if k9 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
bM:
	JQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = JQ
	avN = m.G1
	avO = *(*int32)(unsafe.Add(a, uint32(avN)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gN
	gO = Fn2378(m, avO, c+52, -2147483647)
	a = m.M
	JR = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < JR {
		goto gA
	}
	JS = JR + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = JS
	if JS != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
gA:
	if gO == 0 {
		L = p5
		N = JQ
		goto g
	}
	avP = *(*int32)(unsafe.Add(a, uint32(d)))
	avQ = m.G9
	avR = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(avR)+uint32(_consts[287])))
	if avP != avQ {
		goto nX
	}
	avS = m.Env.PyDict_SetItem(m, b, JT, gO)
	a = m.M
	JU = avS
nY:
	if 0 <= JU {
		goto nZ
	}
	B = b
	C = p5
	D = gO
	E = 0
	goto e
gz:
	iE = 0
	f = b
	g = p5
	h = iE
	i = iE
	j = Y1
	k = iE
	l = iE
	n = eI
	o = iE
	p = iE
	goto b
nX:
	avT = m.Env.PyObject_SetItem(m, b, JT, gO)
	a = m.M
	JU = avT
	goto nY
nZ:
	JV = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < JV {
		goto gB
	}
	JW = JV + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = JW
	if JW != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
gB:
	la = 464
	dd = m.Env.PyDict_New(m)
	a = m.M
	if dd == 0 {
		W = la
		goto j
	}
	JX = m.G1
	avU = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[88])))
	avV = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[94])))
	avW = m.Env.PyDict_SetItem(m, dd, avU, avV)
	a = m.M
	if avW < 0 {
		L = la
		N = dd
		goto g
	}
	lb = m.G1
	ta = 0
	avX = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[288])))
	avY = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[82])))
	avZ = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[1])))
	av0 = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[289])))
	gP = Fn2377(m, lb+688496, ta, avX, ta, avY, avZ, av0)
	a = m.M
	if gP == ta {
		L = la
		N = dd
		goto g
	}
	av1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gP)+76)) = dd
	lc = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < lc {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = lc + 1
	if lc == 1073741823 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = lc
	if lc != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bN:
	JY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = JY
	av2 = m.G1
	av3 = *(*int32)(unsafe.Add(a, uint32(av2)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gP
	gQ = Fn2378(m, av3, c+52, -2147483647)
	a = m.M
	JZ = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < JZ {
		goto gC
	}
	J0 = JZ + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = J0
	if J0 != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
gC:
	if gQ == 0 {
		L = la
		N = JY
		goto g
	}
	av4 = *(*int32)(unsafe.Add(a, uint32(d)))
	av5 = m.G9
	av6 = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(av6)+uint32(_consts[290])))
	if av4 != av5 {
		goto n0
	}
	av7 = m.Env.PyDict_SetItem(m, b, J1, gQ)
	a = m.M
	J2 = av7
n1:
	if 0 <= J2 {
		goto n2
	}
	B = b
	C = la
	D = gQ
	E = 0
	goto e
n0:
	av8 = m.Env.PyObject_SetItem(m, b, J1, gQ)
	a = m.M
	J2 = av8
	goto n1
n2:
	J3 = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < J3 {
		goto gD
	}
	J4 = J3 + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = J4
	if J4 != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
gD:
	tb = 468
	eJ = m.Env.PyDict_New(m)
	a = m.M
	if eJ == 0 {
		W = tb
		goto j
	}
	J5 = 0
	J6 = m.G1
	av9 = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[88])))
	awa = *(*int32)(unsafe.Add(a, uint32(J6)+uint32(_consts[65])))
	awb = m.Env.PyDict_SetItem(m, eJ, av9, awa)
	a = m.M
	if awb < J5 {
		Y0 = J5
		goto gE
	}
	tc = 0
	ld = m.G1
	awc = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[291])))
	awd = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[82])))
	awe = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[1])))
	awf = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[292])))
	de = Fn2377(m, ld+688512, 8, awc, tc, awd, awe, awf)
	a = m.M
	if de == tc {
		Y0 = tc
		goto gE
	}
	awg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(de)+76)) = eJ
	le = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < le {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = le + 1
	if le == 1073741823 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = le
	if le != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
bO:
	awh = *(*int32)(unsafe.Add(a, uint32(d)))
	awi = m.G9
	awj = m.G1
	J7 = *(*int32)(unsafe.Add(a, uint32(awj)+uint32(_consts[293])))
	if awh != awi {
		goto n3
	}
	awk = m.Env.PyDict_SetItem(m, b, J7, de)
	a = m.M
	J8 = awk
n4:
	if 0 <= J8 {
		goto n5
	}
	lf = 0
	t = b
	u = tb
	v = lf
	w = lf
	x = lf
	y = de
	z = lf
	A = lf
	goto d
gE:
	aB = b
	aC = tb
	aD = eJ
	aE = 0
	aF = Y0
	goto o
n3:
	awl = m.Env.PyObject_SetItem(m, b, J7, de)
	a = m.M
	J8 = awl
	goto n4
n5:
	J9 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < J9 {
		goto gF
	}
	Ka = J9 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = Ka
	if Ka != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
gF:
	td = 472
	eK = m.Env.PyDict_New(m)
	a = m.M
	if eK == 0 {
		W = td
		goto j
	}
	Kb = 0
	Kc = m.G1
	awm = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[88])))
	awn = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[94])))
	awo = m.Env.PyDict_SetItem(m, eK, awm, awn)
	a = m.M
	if awo < Kb {
		YZ = Kb
		goto gG
	}
	p7 = 0
	lg = m.G1
	awp = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[294])))
	awq = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[82])))
	awr = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[1])))
	aws = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[295])))
	df = Fn2377(m, lg+688528, p7, awp, p7, awq, awr, aws)
	a = m.M
	if df == p7 {
		YZ = p7
		goto gG
	}
	awt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+76)) = eK
	lh = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < lh {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = lh + 1
	if lh == 1073741823 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = lh
	if lh != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
bP:
	awu = *(*int32)(unsafe.Add(a, uint32(d)))
	awv = m.G9
	aww = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(aww)+uint32(_consts[296])))
	if awu != awv {
		goto n6
	}
	awx = m.Env.PyDict_SetItem(m, b, Kd, df)
	a = m.M
	Ke = awx
n7:
	if 0 <= Ke {
		goto n8
	}
	B = b
	C = td
	D = df
	E = 0
	goto e
gG:
	iD = 0
	f = b
	g = td
	h = iD
	i = iD
	j = YZ
	k = iD
	l = iD
	n = eK
	o = iD
	p = iD
	goto b
n6:
	awy = m.Env.PyObject_SetItem(m, b, Kd, df)
	a = m.M
	Ke = awy
	goto n7
n8:
	Kf = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < Kf {
		goto gH
	}
	Kg = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = Kg
	if Kg != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
gH:
	te = 475
	eL = m.Env.PyDict_New(m)
	a = m.M
	if eL == 0 {
		W = te
		goto j
	}
	Kh = 0
	Ki = m.G1
	awz = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[88])))
	awA = *(*int32)(unsafe.Add(a, uint32(Ki)+uint32(_consts[94])))
	awB = m.Env.PyDict_SetItem(m, eL, awz, awA)
	a = m.M
	if awB < Kh {
		YY = Kh
		goto gI
	}
	p8 = 0
	li = m.G1
	awC = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[297])))
	awD = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[82])))
	awE = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[1])))
	awF = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[298])))
	dg = Fn2377(m, li+688544, p8, awC, p8, awD, awE, awF)
	a = m.M
	if dg == p8 {
		YY = p8
		goto gI
	}
	awG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+76)) = eL
	lj = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < lj {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = lj + 1
	if lj == 1073741823 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = lj
	if lj != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bQ:
	awH = *(*int32)(unsafe.Add(a, uint32(d)))
	awI = m.G9
	awJ = m.G1
	Kj = *(*int32)(unsafe.Add(a, uint32(awJ)+uint32(_consts[299])))
	if awH != awI {
		goto n9
	}
	awK = m.Env.PyDict_SetItem(m, b, Kj, dg)
	a = m.M
	Kk = awK
oa:
	if 0 <= Kk {
		goto ob
	}
	lk = 0
	t = b
	u = te
	v = lk
	w = lk
	x = lk
	y = dg
	z = lk
	A = lk
	goto d
gI:
	aB = b
	aC = te
	aD = eL
	aE = 0
	aF = YY
	goto o
n9:
	awL = m.Env.PyObject_SetItem(m, b, Kj, dg)
	a = m.M
	Kk = awL
	goto oa
ob:
	Kl = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < Kl {
		goto gJ
	}
	Km = Kl + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = Km
	if Km != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
gJ:
	tf = 0
	tg = 478
	awM = m.G1
	awN = *(*int32)(unsafe.Add(a, uint32(awM)+uint32(_consts[29])))
	eM = Fn2371(m, awN)
	a = m.M
	if eM == tf {
		L = tg
		N = tf
		goto g
	}
	awO = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(awO)+uint32(_consts[63])))
	awP = *(*int32)(unsafe.Add(a, uint32(eM)+4))
	Ko = *(*int32)(unsafe.Add(a, uint32(awP)+72))
	if Ko == 0 {
		goto oc
	}
	awQ = m.T0[Ko].(func(*base.Module, int32, int32) int32)(m, eM, Kn)
	a = m.M
	gR = awQ
od:
	if gR != 0 {
		goto oe
	}
	ir = 0
	f = b
	g = tg
	h = ir
	i = ir
	j = tf
	k = ir
	l = ir
	n = eM
	o = ir
	p = ir
	goto b
oc:
	awR = m.Env.PyObject_GetAttr(m, eM, Kn)
	a = m.M
	gR = awR
	goto od
oe:
	Kp = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < Kp {
		goto gK
	}
	Kq = Kp + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = Kq
	if Kq != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
gK:
	awS = m.G1
	awT = *(*int32)(unsafe.Add(a, uint32(awS)+uint32(_consts[300])))
	awU = m.Env.PyObject_RichCompare(m, gR, awT, int32(5))
	a = m.M
	Kr = Fn2372(m, awU)
	a = m.M
	if !(0 <= Kr) {
		B = b
		C = tg
		D = gR
		E = 0
		goto e
	}
	Ks = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < Ks {
		goto gL
	}
	Kt = Ks + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = Kt
	if Kt != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
gL:
	if Kr == 0 {
		goto of
	}
	p9 = 0
	qa = 479
	awV = m.G1
	awW = *(*int32)(unsafe.Add(a, uint32(awV)+uint32(_consts[28])))
	eN = Fn2371(m, awW)
	a = m.M
	if eN == p9 {
		L = qa
		N = p9
		goto g
	}
	awX = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(awX)+uint32(_consts[77])))
	awY = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	Kv = *(*int32)(unsafe.Add(a, uint32(awY)+72))
	if Kv == 0 {
		goto og
	}
	awZ = m.T0[Kv].(func(*base.Module, int32, int32) int32)(m, eN, Ku)
	a = m.M
	dh = awZ
oh:
	if dh != 0 {
		goto oi
	}
	aB = b
	aC = qa
	aD = eN
	aE = 0
	aF = p9
	goto o
gM:
	aB = b
	aC = ll
	aD = bD
	aE = 0
	aF = KG
	goto o
ay:
	qz = 0
	t = b
	u = ll
	v = bD
	w = qz
	x = qz
	y = a2
	z = qz
	A = qz
	goto d
gN:
	t = b
	u = ti
	v = YU
	w = YV
	x = 0
	y = dj
	z = YW
	A = YX
	goto d
gO:
	qy = 0
	YU = qy
	YV = qy
	YW = qy
	YX = qy
	goto gN
az:
	vX = 0
	YU = vX
	YV = vX
	YW = vX
	YX = a3
	goto gN
k:
	YT = 0
	t = b
	u = X
	v = Y
	w = Z
	x = YT
	y = YT
	z = aa
	A = ab
	goto d
z:
	X = ft
	Y = fu
	Z = fv
	aa = fw
	ab = 0
	goto k
A:
	ft = fq
	fu = fr
	fv = fs
	fw = 0
	goto z
gP:
	fq = qb
	fr = bF
	fs = 0
	goto A
aA:
	YS = 0
	X = qb
	Y = bF
	Z = YS
	aa = YS
	ab = a4
	goto k
bR:
	ob = 0
	t = b
	u = tl
	v = ob
	w = ob
	x = ob
	y = dk
	z = ob
	A = ob
	goto d
P:
	to = 499
	ayx = m.G1
	ayy = *(*int32)(unsafe.Add(a, uint32(ayx)+uint32(_consts[29])))
	eP = Fn2371(m, ayy)
	a = m.M
	if eP == 0 {
		oa = to
		goto Q
	}
	ayz = m.G1
	Lu = *(*int32)(unsafe.Add(a, uint32(ayz)+uint32(_consts[63])))
	ayA = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	Lv = *(*int32)(unsafe.Add(a, uint32(ayA)+72))
	if Lv == 0 {
		goto oj
	}
	ayB = m.T0[Lv].(func(*base.Module, int32, int32) int32)(m, eP, Lu)
	a = m.M
	gT = ayB
ok:
	if gT != 0 {
		goto ol
	}
	tp = 0
	X = to
	Y = tp
	Z = tp
	aa = tp
	ab = eP
	goto k
gQ:
	m.Env.X_Py_Dealloc(m, Lt)
	a = m.M
	goto P
of:
	tl = 496
	dk = m.Env.PyDict_New(m)
	a = m.M
	if dk == 0 {
		W = tl
		goto j
	}
	Ln = m.G1
	ayh = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[301])))
	ayi = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[94])))
	ayj = m.Env.PyDict_SetItem(m, dk, ayh, ayi)
	a = m.M
	if ayj < 0 {
		goto bR
	}
	Lo = m.G1
	ayk = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[88])))
	ayl = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[181])))
	aym = m.Env.PyDict_SetItem(m, dk, ayk, ayl)
	a = m.M
	if aym < 0 {
		goto bR
	}
	lr = m.G1
	tm = 0
	ayn = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[302])))
	ayo = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[82])))
	ayp = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[1])))
	ayq = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[303])))
	dl = Fn2377(m, lr+688608, tm, ayn, tm, ayo, ayp, ayq)
	a = m.M
	if dl == tm {
		goto bR
	}
	ayr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+76)) = dk
	ls = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < ls {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = ls + 1
	if ls == 1073741823 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = ls
	if ls != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bS:
	ays = *(*int32)(unsafe.Add(a, uint32(d)))
	ayt = m.G9
	ayu = m.G1
	Lp = *(*int32)(unsafe.Add(a, uint32(ayu)+uint32(_consts[304])))
	if ays != ayt {
		goto om
	}
	ayv = m.Env.PyDict_SetItem(m, b, Lp, dl)
	a = m.M
	Lq = ayv
on:
	if 0 <= Lq {
		goto oo
	}
	tn = 0
	F = b
	G = tl
	H = tn
	I = tn
	J = tn
	K = dl
	goto f
og:
	aw0 = m.Env.PyObject_GetAttr(m, eN, Ku)
	a = m.M
	dh = aw0
	goto oh
oi:
	Kw = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < Kw {
		goto gR
	}
	Kx = Kw + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = Kx
	if Kx != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
gR:
	aw1 = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(aw1)+uint32(_consts[207])))
	aw2 = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	Kz = *(*int32)(unsafe.Add(a, uint32(aw2)+72))
	if Kz == 0 {
		goto op
	}
	aw3 = m.T0[Kz].(func(*base.Module, int32, int32) int32)(m, dh, Ky)
	a = m.M
	eO = aw3
oq:
	if eO != 0 {
		goto or
	}
	is = 0
	f = b
	g = qa
	h = is
	i = is
	j = p9
	k = is
	l = is
	n = dh
	o = is
	p = is
	goto b
op:
	aw4 = m.Env.PyObject_GetAttr(m, dh, Ky)
	a = m.M
	eO = aw4
	goto oq
or:
	KA = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < KA {
		goto gS
	}
	KB = KA + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = KB
	if KB != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
gS:
	aw5 = *(*int32)(unsafe.Add(a, uint32(d)))
	aw6 = m.G9
	aw7 = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(aw7)+uint32(_consts[207])))
	if aw5 != aw6 {
		goto os
	}
	aw8 = m.Env.PyDict_SetItem(m, b, KC, eO)
	a = m.M
	KD = aw8
ot:
	if 0 <= KD {
		goto ou
	}
	B = b
	C = qa
	D = eO
	E = 0
	goto e
os:
	aw9 = m.Env.PyObject_SetItem(m, b, KC, eO)
	a = m.M
	KD = aw9
	goto ot
ou:
	KE = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < KE {
		goto gT
	}
	KF = KE + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = KF
	if KF != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
gT:
	ll = 481
	bD = m.Env.PyDict_New(m)
	a = m.M
	if bD == 0 {
		W = ll
		goto j
	}
	KG = 0
	axa = m.G1
	axb = *(*int32)(unsafe.Add(a, uint32(axa)+uint32(_consts[84])))
	axc = m.G5
	axd = m.Env.PyDict_SetItem(m, bD, axb, axc)
	a = m.M
	if axd < KG {
		goto gM
	}
	a2 = m.Env.PyDict_New(m)
	a = m.M
	if a2 == 0 {
		goto gM
	}
	KH = m.G1
	axe = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[305])))
	axf = *(*int32)(unsafe.Add(a, uint32(KH)+uint32(_consts[94])))
	axg = m.Env.PyDict_SetItem(m, a2, axe, axf)
	a = m.M
	if axg < 0 {
		goto ay
	}
	KI = m.G1
	axh = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[84])))
	axi = *(*int32)(unsafe.Add(a, uint32(KI)+uint32(_consts[87])))
	axj = m.Env.PyDict_SetItem(m, a2, axh, axi)
	a = m.M
	if axj < 0 {
		goto ay
	}
	KJ = m.G1
	axk = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[88])))
	axl = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[65])))
	axm = m.Env.PyDict_SetItem(m, a2, axk, axl)
	a = m.M
	if axm < 0 {
		goto ay
	}
	lm = m.G1
	axn = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[306])))
	KK = 0
	axo = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[82])))
	axp = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[1])))
	axq = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[307])))
	di = Fn2377(m, lm+688560, 2, axn, KK, axo, axp, axq)
	a = m.M
	if di == KK {
		goto ay
	}
	axr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+68)) = bD
	KL = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < KL {
		goto ov
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = KL + 1
ov:
	*(*int32)(unsafe.Add(a, uint32(di)+76)) = a2
	KM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < KM {
		goto ow
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = KM + 1
ow:
	KN = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < KN {
		goto gU
	}
	KO = KN + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = KO
	if KO != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
gU:
	KP = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < KP {
		goto gV
	}
	KQ = KP + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = KQ
	if KQ != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
gV:
	gS = Fn2381(m, di)
	a = m.M
	if gS == 0 {
		th = 0
		F = b
		G = ll
		H = th
		I = th
		J = th
		K = di
		goto f
	}
	KR = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < KR {
		goto gW
	}
	KS = KR + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = KS
	if KS != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
gW:
	axs = *(*int32)(unsafe.Add(a, uint32(d)))
	axt = m.G9
	axu = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(axu)+uint32(_consts[308])))
	if axs != axt {
		goto ox
	}
	axv = m.Env.PyDict_SetItem(m, b, KT, gS)
	a = m.M
	KU = axv
oy:
	if 0 <= KU {
		goto oz
	}
	ln = 0
	t = b
	u = ll
	v = ln
	w = ln
	x = ln
	y = gS
	z = ln
	A = ln
	goto d
ox:
	axw = m.Env.PyObject_SetItem(m, b, KT, gS)
	a = m.M
	KU = axw
	goto oy
oz:
	KV = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < KV {
		goto gX
	}
	KW = KV + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = KW
	if KW != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
gX:
	ti = 485
	dj = m.Env.PyDict_New(m)
	a = m.M
	if dj == 0 {
		W = ti
		goto j
	}
	axx = m.G1
	axy = *(*int32)(unsafe.Add(a, uint32(axx)+uint32(_consts[309])))
	axz = m.G5
	axA = m.Env.PyDict_SetItem(m, dj, axy, axz)
	a = m.M
	if axA < 0 {
		goto gO
	}
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		goto gO
	}
	KX = m.G1
	axB = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[301])))
	axC = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[94])))
	axD = m.Env.PyDict_SetItem(m, a3, axB, axC)
	a = m.M
	if axD < 0 {
		goto az
	}
	KY = m.G1
	axE = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[309])))
	axF = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[310])))
	axG = m.Env.PyDict_SetItem(m, a3, axE, axF)
	a = m.M
	if axG < 0 {
		goto az
	}
	KZ = m.G1
	axH = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[88])))
	axI = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[181])))
	axJ = m.Env.PyDict_SetItem(m, a3, axH, axI)
	a = m.M
	if axJ < 0 {
		goto az
	}
	lo = m.G1
	tj = 0
	axK = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[311])))
	axL = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[82])))
	axM = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[1])))
	axN = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[312])))
	bE = Fn2377(m, lo+688576, tj, axK, tj, axL, axM, axN)
	a = m.M
	if bE == tj {
		goto az
	}
	axO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bE)+68)) = dj
	K0 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < K0 {
		goto oA
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = K0 + 1
oA:
	*(*int32)(unsafe.Add(a, uint32(bE)+76)) = a3
	K1 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < K1 {
		goto oB
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = K1 + 1
oB:
	K2 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < K2 {
		goto gY
	}
	K3 = K2 + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = K3
	if K3 != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
gY:
	K4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < K4 {
		goto gZ
	}
	K5 = K4 + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = K5
	if K5 != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
gZ:
	axP = *(*int32)(unsafe.Add(a, uint32(d)))
	axQ = m.G9
	axR = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(axR)+uint32(_consts[313])))
	if axP != axQ {
		goto oC
	}
	axS = m.Env.PyDict_SetItem(m, b, K6, bE)
	a = m.M
	K7 = axS
oD:
	if 0 <= K7 {
		goto oE
	}
	B = b
	C = ti
	D = bE
	E = 0
	goto e
oC:
	axT = m.Env.PyObject_SetItem(m, b, K6, bE)
	a = m.M
	K7 = axT
	goto oD
oE:
	K8 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < K8 {
		goto g0
	}
	K9 = K8 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = K9
	if K9 != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
g0:
	qb = 490
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		W = qb
		goto j
	}
	axU = m.G1
	axV = *(*int32)(unsafe.Add(a, uint32(axU)+uint32(_consts[309])))
	axW = m.G5
	axX = m.Env.PyDict_SetItem(m, bF, axV, axW)
	a = m.M
	if axX < 0 {
		goto gP
	}
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		goto gP
	}
	La = m.G1
	axY = *(*int32)(unsafe.Add(a, uint32(La)+uint32(_consts[301])))
	axZ = *(*int32)(unsafe.Add(a, uint32(La)+uint32(_consts[94])))
	ax0 = m.Env.PyDict_SetItem(m, a4, axY, axZ)
	a = m.M
	if ax0 < 0 {
		goto aA
	}
	Lb = m.G1
	ax1 = *(*int32)(unsafe.Add(a, uint32(Lb)+uint32(_consts[309])))
	ax2 = *(*int32)(unsafe.Add(a, uint32(Lb)+uint32(_consts[310])))
	ax3 = m.Env.PyDict_SetItem(m, a4, ax1, ax2)
	a = m.M
	if ax3 < 0 {
		goto aA
	}
	Lc = m.G1
	ax4 = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[88])))
	ax5 = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[181])))
	ax6 = m.Env.PyDict_SetItem(m, a4, ax4, ax5)
	a = m.M
	if ax6 < 0 {
		goto aA
	}
	lp = m.G1
	tk = 0
	ax7 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[302])))
	ax8 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[82])))
	ax9 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[1])))
	aya = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[314])))
	bG = Fn2377(m, lp+688592, tk, ax7, tk, ax8, ax9, aya)
	a = m.M
	if bG == tk {
		goto aA
	}
	ayb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+68)) = bF
	Ld = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < Ld {
		goto oF
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = Ld + 1
oF:
	*(*int32)(unsafe.Add(a, uint32(bG)+76)) = a4
	Le = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Le {
		goto oG
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = Le + 1
oG:
	Lf = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < Lf {
		goto g1
	}
	Lg = Lf + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = Lg
	if Lg != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
g1:
	Lh = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Lh {
		goto g2
	}
	Li = Lh + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Li
	if Li != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
g2:
	ayc = *(*int32)(unsafe.Add(a, uint32(d)))
	ayd = m.G9
	aye = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(aye)+uint32(_consts[304])))
	if ayc != ayd {
		goto oH
	}
	ayf = m.Env.PyDict_SetItem(m, b, Lj, bG)
	a = m.M
	Lk = ayf
oI:
	if 0 <= Lk {
		goto oJ
	}
	lq = 0
	t = b
	u = qb
	v = lq
	w = lq
	x = lq
	y = bG
	z = lq
	A = lq
	goto d
oH:
	ayg = m.Env.PyObject_SetItem(m, b, Lj, bG)
	a = m.M
	Lk = ayg
	goto oI
oJ:
	Ll = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < Ll {
		goto P
	}
	Lm = Ll + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = Lm
	if Lm == 0 {
		Lt = bG
		goto gQ
	}
	goto P
om:
	ayw = m.Env.PyObject_SetItem(m, b, Lp, dl)
	a = m.M
	Lq = ayw
	goto on
oo:
	Lr = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < Lr {
		goto P
	}
	Ls = Lr + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = Ls
	if Ls != 0 {
		goto P
	}
	Lt = dl
	goto gQ
Q:
	YR = 0
	fq = oa
	fr = YR
	fs = YR
	goto A
oj:
	ayC = m.Env.PyObject_GetAttr(m, eP, Lu)
	a = m.M
	gT = ayC
	goto ok
ol:
	Lw = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < Lw {
		goto g3
	}
	Lx = Lw + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = Lx
	if Lx != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
g3:
	ayD = m.G1
	ayE = *(*int32)(unsafe.Add(a, uint32(ayD)+uint32(_consts[67])))
	ayF = m.Env.PyObject_RichCompare(m, gT, ayE, int32(5))
	a = m.M
	Ly = Fn2372(m, ayF)
	a = m.M
	if !(0 <= Ly) {
		lt = 0
		t = b
		u = to
		v = lt
		w = lt
		x = lt
		y = gT
		z = lt
		A = lt
		goto d
	}
	Lz = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < Lz {
		goto g4
	}
	LA = Lz + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = LA
	if LA != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
g4:
	if Ly == 0 {
		goto aB
	}
	qc = 501
	eQ = m.Env.PyDict_New(m)
	a = m.M
	if eQ == 0 {
		W = qc
		goto j
	}
	LB = m.G1
	ayG = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[88])))
	ayH = *(*int32)(unsafe.Add(a, uint32(LB)+uint32(_consts[68])))
	ayI = m.Env.PyDict_SetItem(m, eQ, ayG, ayH)
	a = m.M
	if ayI < 0 {
		goto g5
	}
	lu = m.G1
	tq = 0
	ayJ = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[315])))
	ayK = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[82])))
	ayL = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[1])))
	ayM = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[316])))
	gU = Fn2377(m, lu+688624, tq, ayJ, tq, ayK, ayL, ayM)
	a = m.M
	if gU == tq {
		goto g5
	}
	ayN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gU)+76)) = eQ
	lv = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < lv {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = lv + 1
	if lv == 1073741823 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = lv
	if lv != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	ayO = m.G1
	ayP = *(*int32)(unsafe.Add(a, uint32(ayO)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gU
	gV = Fn2378(m, ayP, c+52, -2147483647)
	a = m.M
	LC = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < LC {
		goto g6
	}
	LD = LC + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = LD
	if LD != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
g6:
	if gV == 0 {
		oa = qc
		goto Q
	}
	ayQ = *(*int32)(unsafe.Add(a, uint32(d)))
	ayR = m.G9
	ayS = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(ayS)+uint32(_consts[317])))
	if ayQ != ayR {
		goto oK
	}
	ayT = m.Env.PyDict_SetItem(m, b, LE, gV)
	a = m.M
	LF = ayT
oL:
	if 0 <= LF {
		goto oM
	}
	lw = 0
	t = b
	u = qc
	v = lw
	w = lw
	x = lw
	y = gV
	z = lw
	A = lw
	goto d
g5:
	fq = qc
	fr = eQ
	fs = 0
	goto A
bU:
	n9 = 0
	t = b
	u = qd
	v = n9
	w = n9
	x = n9
	y = a5
	z = n9
	A = n9
	goto d
R:
	iC = 0
	f = b
	g = qd
	h = iC
	i = iC
	j = aO
	k = iC
	l = iC
	n = a5
	o = iC
	p = iC
	goto b
bV:
	vW = 0
	X = qe
	Y = vW
	Z = vW
	aa = vW
	ab = a6
	goto k
S:
	iB = 0
	f = b
	g = qe
	h = iB
	i = iB
	j = aP
	k = iB
	l = iB
	n = iB
	o = iB
	p = a6
	goto b
bW:
	n8 = 0
	t = b
	u = ts
	v = n8
	w = n8
	x = n8
	y = dm
	z = n8
	A = n8
	goto d
bX:
	hv = 0
	f = b
	g = tt
	h = hv
	i = hv
	j = do
	k = hv
	l = hv
	n = hv
	o = hv
	p = hv
	goto b
aB:
	tu = 564
	dq = m.Env.PyDict_New(m)
	a = m.M
	if dq == 0 {
		W = tu
		goto j
	}
	Mw = m.G1
	aAp = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[234])))
	aAq = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[212])))
	aAr = m.Env.PyDict_SetItem(m, dq, aAp, aAq)
	a = m.M
	if aAr < 0 {
		goto bY
	}
	Mx = m.G1
	aAs = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[88])))
	aAt = *(*int32)(unsafe.Add(a, uint32(Mx)+uint32(_consts[181])))
	aAu = m.Env.PyDict_SetItem(m, dq, aAs, aAt)
	a = m.M
	if aAu < 0 {
		goto bY
	}
	lF = m.G1
	tv = 0
	aAv = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[318])))
	aAw = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[82])))
	aAx = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[1])))
	aAy = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[319])))
	dr = Fn2377(m, lF+688704, tv, aAv, tv, aAw, aAx, aAy)
	a = m.M
	if dr == tv {
		goto bY
	}
	aAz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dr)+76)) = dq
	lG = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < lG {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = lG + 1
	if lG == 1073741823 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(dq))) = lG
	if lG != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bZ:
	aAA = *(*int32)(unsafe.Add(a, uint32(d)))
	aAB = m.G9
	aAC = m.G1
	My = *(*int32)(unsafe.Add(a, uint32(aAC)+uint32(_consts[320])))
	if aAA != aAB {
		goto oN
	}
	aAD = m.Env.PyDict_SetItem(m, b, My, dr)
	a = m.M
	Mz = aAD
oO:
	if 0 <= Mz {
		goto oP
	}
	gX = 0
	f = b
	g = tu
	h = gX
	i = gX
	j = dr
	k = gX
	l = gX
	n = gX
	o = gX
	p = gX
	goto b
oK:
	ayU = m.Env.PyObject_SetItem(m, b, LE, gV)
	a = m.M
	LF = ayU
	goto oL
oM:
	LG = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < LG {
		goto g7
	}
	LH = LG + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = LH
	if LH != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
g7:
	qd = 505
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		W = qd
		goto j
	}
	ayV = m.G1
	ayW = *(*int32)(unsafe.Add(a, uint32(ayV)+uint32(_consts[321])))
	ayX = m.G31
	ayY = m.Env.PyDict_SetItem(m, a5, ayW, ayX)
	a = m.M
	if ayY < 0 {
		goto bU
	}
	ayZ = m.G1
	ay0 = *(*int32)(unsafe.Add(a, uint32(ayZ)+uint32(_consts[322])))
	ay1 = m.G30
	ay2 = m.Env.PyDict_SetItem(m, a5, ay0, ay1)
	a = m.M
	if ay2 < 0 {
		goto bU
	}
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		goto bU
	}
	LI = m.G1
	ay3 = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[323])))
	ay4 = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[324])))
	ay5 = m.Env.PyDict_SetItem(m, aO, ay3, ay4)
	a = m.M
	if ay5 < 0 {
		goto R
	}
	LJ = m.G1
	ay6 = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[321])))
	ay7 = *(*int32)(unsafe.Add(a, uint32(LJ)+uint32(_consts[181])))
	ay8 = m.Env.PyDict_SetItem(m, aO, ay6, ay7)
	a = m.M
	if ay8 < 0 {
		goto R
	}
	LK = m.G1
	ay9 = *(*int32)(unsafe.Add(a, uint32(LK)+uint32(_consts[322])))
	aza = *(*int32)(unsafe.Add(a, uint32(LK)+uint32(_consts[181])))
	azb = m.Env.PyDict_SetItem(m, aO, ay9, aza)
	a = m.M
	if azb < 0 {
		goto R
	}
	LL = m.G1
	azc = *(*int32)(unsafe.Add(a, uint32(LL)+uint32(_consts[88])))
	azd = *(*int32)(unsafe.Add(a, uint32(LL)+uint32(_consts[65])))
	aze = m.Env.PyDict_SetItem(m, aO, azc, azd)
	a = m.M
	if aze < 0 {
		goto R
	}
	lx = m.G1
	azf = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[325])))
	LM = 0
	azg = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[82])))
	azh = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[1])))
	azi = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[326])))
	bH = Fn2377(m, lx+688640, 8, azf, LM, azg, azh, azi)
	a = m.M
	if bH == LM {
		goto R
	}
	azj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+68)) = a5
	LN = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < LN {
		goto oQ
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = LN + 1
oQ:
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = aO
	LO = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < LO {
		goto oR
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = LO + 1
oR:
	LP = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < LP {
		goto g8
	}
	LQ = LP + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = LQ
	if LQ != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
g8:
	LR = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < LR {
		goto g9
	}
	LS = LR + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = LS
	if LS != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
g9:
	azk = *(*int32)(unsafe.Add(a, uint32(d)))
	azl = m.G9
	azm = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(azm)+uint32(_consts[327])))
	if azk != azl {
		goto oS
	}
	azn = m.Env.PyDict_SetItem(m, b, LT, bH)
	a = m.M
	LU = azn
oT:
	if 0 <= LU {
		goto oU
	}
	tr = 0
	F = b
	G = qd
	H = tr
	I = tr
	J = tr
	K = bH
	goto f
oS:
	azo = m.Env.PyObject_SetItem(m, b, LT, bH)
	a = m.M
	LU = azo
	goto oT
oU:
	LV = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < LV {
		goto ha
	}
	LW = LV + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = LW
	if LW != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
ha:
	qe = 524
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		W = qe
		goto j
	}
	azp = m.G1
	azq = *(*int32)(unsafe.Add(a, uint32(azp)+uint32(_consts[321])))
	azr = m.G31
	azs = m.Env.PyDict_SetItem(m, a6, azq, azr)
	a = m.M
	if azs < 0 {
		goto bV
	}
	azt = m.G1
	azu = *(*int32)(unsafe.Add(a, uint32(azt)+uint32(_consts[322])))
	azv = m.G30
	azw = m.Env.PyDict_SetItem(m, a6, azu, azv)
	a = m.M
	if azw < 0 {
		goto bV
	}
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		goto bV
	}
	LX = m.G1
	azx = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[328])))
	azy = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[324])))
	azz = m.Env.PyDict_SetItem(m, aP, azx, azy)
	a = m.M
	if azz < 0 {
		goto S
	}
	LY = m.G1
	azA = *(*int32)(unsafe.Add(a, uint32(LY)+uint32(_consts[321])))
	azB = *(*int32)(unsafe.Add(a, uint32(LY)+uint32(_consts[181])))
	azC = m.Env.PyDict_SetItem(m, aP, azA, azB)
	a = m.M
	if azC < 0 {
		goto S
	}
	LZ = m.G1
	azD = *(*int32)(unsafe.Add(a, uint32(LZ)+uint32(_consts[322])))
	azE = *(*int32)(unsafe.Add(a, uint32(LZ)+uint32(_consts[181])))
	azF = m.Env.PyDict_SetItem(m, aP, azD, azE)
	a = m.M
	if azF < 0 {
		goto S
	}
	L0 = m.G1
	azG = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[88])))
	azH = *(*int32)(unsafe.Add(a, uint32(L0)+uint32(_consts[65])))
	azI = m.Env.PyDict_SetItem(m, aP, azG, azH)
	a = m.M
	if azI < 0 {
		goto S
	}
	ly = m.G1
	azJ = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[329])))
	L3 = 0
	azK = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[82])))
	azL = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[1])))
	azM = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[330])))
	bI = Fn2377(m, ly+688656, 8, azJ, L3, azK, azL, azM)
	a = m.M
	if bI == L3 {
		goto S
	}
	azN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+68)) = a6
	L5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < L5 {
		goto oV
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = L5 + 1
oV:
	*(*int32)(unsafe.Add(a, uint32(bI)+76)) = aP
	L7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < L7 {
		goto oW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = L7 + 1
oW:
	Ma = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < Ma {
		goto hb
	}
	Mb = Ma + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = Mb
	if Mb != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
hb:
	Mc = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < Mc {
		goto hc
	}
	Md = Mc + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = Md
	if Md != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
hc:
	azO = *(*int32)(unsafe.Add(a, uint32(d)))
	azP = m.G9
	azQ = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(azQ)+uint32(_consts[331])))
	if azO != azP {
		goto oX
	}
	azR = m.Env.PyDict_SetItem(m, b, Me, bI)
	a = m.M
	Mf = azR
oY:
	if 0 <= Mf {
		goto oZ
	}
	lz = 0
	t = b
	u = qe
	v = lz
	w = lz
	x = lz
	y = bI
	z = lz
	A = lz
	goto d
oX:
	azS = m.Env.PyObject_SetItem(m, b, Me, bI)
	a = m.M
	Mf = azS
	goto oY
oZ:
	Mg = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < Mg {
		goto hd
	}
	Mh = Mg + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = Mh
	if Mh != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
hd:
	ts = 543
	dm = m.Env.PyDict_New(m)
	a = m.M
	if dm == 0 {
		W = ts
		goto j
	}
	Mi = m.G1
	azT = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[323])))
	azU = *(*int32)(unsafe.Add(a, uint32(Mi)+uint32(_consts[324])))
	azV = m.Env.PyDict_SetItem(m, dm, azT, azU)
	a = m.M
	if azV < 0 {
		goto bW
	}
	Mj = m.G1
	azW = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[88])))
	azX = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[65])))
	azY = m.Env.PyDict_SetItem(m, dm, azW, azX)
	a = m.M
	if azY < 0 {
		goto bW
	}
	lA = m.G1
	azZ = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[332])))
	Mk = 0
	az0 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[82])))
	az1 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[1])))
	az2 = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[333])))
	dn = Fn2377(m, lA+688672, 8, azZ, Mk, az0, az1, az2)
	a = m.M
	if dn == Mk {
		goto bW
	}
	az3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dn)+76)) = dm
	lB = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < lB {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = lB + 1
	if lB == 1073741823 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dm))) = lB
	if lB != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
b0:
	az4 = *(*int32)(unsafe.Add(a, uint32(d)))
	az5 = m.G9
	az6 = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(az6)+uint32(_consts[334])))
	if az4 != az5 {
		goto o0
	}
	az7 = m.Env.PyDict_SetItem(m, b, Ml, dn)
	a = m.M
	Mm = az7
o1:
	if 0 <= Mm {
		goto o2
	}
	gW = 0
	f = b
	g = ts
	h = gW
	i = gW
	j = dn
	k = gW
	l = gW
	n = gW
	o = gW
	p = gW
	goto b
o0:
	az8 = m.Env.PyObject_SetItem(m, b, Ml, dn)
	a = m.M
	Mm = az8
	goto o1
o2:
	Mn = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < Mn {
		goto he
	}
	Mo = Mn + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = Mo
	if Mo != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
he:
	tt = 553
	do = m.Env.PyDict_New(m)
	a = m.M
	if do == 0 {
		W = tt
		goto j
	}
	Mp = m.G1
	az9 = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[328])))
	aAa = *(*int32)(unsafe.Add(a, uint32(Mp)+uint32(_consts[324])))
	aAb = m.Env.PyDict_SetItem(m, do, az9, aAa)
	a = m.M
	if aAb < 0 {
		goto bX
	}
	Mq = m.G1
	aAc = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[88])))
	aAd = *(*int32)(unsafe.Add(a, uint32(Mq)+uint32(_consts[65])))
	aAe = m.Env.PyDict_SetItem(m, do, aAc, aAd)
	a = m.M
	if aAe < 0 {
		goto bX
	}
	lC = m.G1
	aAf = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[335])))
	Mr = 0
	aAg = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[82])))
	aAh = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[1])))
	aAi = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[336])))
	dp = Fn2377(m, lC+688688, 8, aAf, Mr, aAg, aAh, aAi)
	a = m.M
	if dp == Mr {
		goto bX
	}
	aAj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+76)) = do
	lD = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lD {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = lD + 1
	if lD == 1073741823 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = lD
	if lD != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
b1:
	aAk = *(*int32)(unsafe.Add(a, uint32(d)))
	aAl = m.G9
	aAm = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(aAm)+uint32(_consts[337])))
	if aAk != aAl {
		goto o3
	}
	aAn = m.Env.PyDict_SetItem(m, b, Ms, dp)
	a = m.M
	Mt = aAn
o4:
	if 0 <= Mt {
		goto o5
	}
	lE = 0
	t = b
	u = tt
	v = lE
	w = lE
	x = lE
	y = dp
	z = lE
	A = lE
	goto d
o3:
	aAo = m.Env.PyObject_SetItem(m, b, Ms, dp)
	a = m.M
	Mt = aAo
	goto o4
o5:
	Mu = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < Mu {
		goto aB
	}
	Mv = Mu + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = Mv
	if Mv != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
	goto aB
bY:
	n7 = 0
	t = b
	u = tu
	v = n7
	w = n7
	x = n7
	y = dq
	z = n7
	A = n7
	goto d
oN:
	aAE = m.Env.PyObject_SetItem(m, b, My, dr)
	a = m.M
	Mz = aAE
	goto oO
oP:
	MA = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < MA {
		goto hf
	}
	MB = MA + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = MB
	if MB != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
hf:
	tw = 571
	ds = m.Env.PyDict_New(m)
	a = m.M
	if ds == 0 {
		W = tw
		goto j
	}
	aAF = m.G1
	aAG = *(*int32)(unsafe.Add(a, uint32(aAF)+uint32(_consts[321])))
	aAH = m.G31
	aAI = m.Env.PyDict_SetItem(m, ds, aAG, aAH)
	a = m.M
	if aAI < 0 {
		goto hg
	}
	a7 = m.Env.PyDict_New(m)
	a = m.M
	if a7 == 0 {
		goto hg
	}
	MC = m.G1
	aAJ = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[174])))
	aAK = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[113])))
	aAL = m.Env.PyDict_SetItem(m, a7, aAJ, aAK)
	a = m.M
	if aAL < 0 {
		goto aC
	}
	MD = m.G1
	aAM = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[321])))
	aAN = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[181])))
	aAO = m.Env.PyDict_SetItem(m, a7, aAM, aAN)
	a = m.M
	if aAO < 0 {
		goto aC
	}
	ME = m.G1
	aAP = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[88])))
	aAQ = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[89])))
	aAR = m.Env.PyDict_SetItem(m, a7, aAP, aAQ)
	a = m.M
	if aAR < 0 {
		goto aC
	}
	lH = m.G1
	aAS = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[338])))
	MF = 0
	aAT = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[82])))
	aAU = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[1])))
	aAV = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[339])))
	bJ = Fn2377(m, lH+688720, 8, aAS, MF, aAT, aAU, aAV)
	a = m.M
	if bJ == MF {
		goto aC
	}
	aAW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+68)) = ds
	MG = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < MG {
		goto o6
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = MG + 1
o6:
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = a7
	MH = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < MH {
		goto o7
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = MH + 1
o7:
	MI = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < MI {
		goto hh
	}
	MJ = MI + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = MJ
	if MJ != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
hh:
	MK = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < MK {
		goto hi
	}
	ML = MK + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ML
	if ML != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
hi:
	aAX = *(*int32)(unsafe.Add(a, uint32(d)))
	aAY = m.G9
	aAZ = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(aAZ)+uint32(_consts[340])))
	if aAX != aAY {
		goto o8
	}
	aA0 = m.Env.PyDict_SetItem(m, b, MM, bJ)
	a = m.M
	MN = aA0
o9:
	if 0 <= MN {
		goto pa
	}
	tx = 0
	F = b
	G = tw
	H = tx
	I = tx
	J = tx
	K = bJ
	goto f
hj:
	f = b
	g = tw
	h = YL
	i = YM
	j = ds
	k = 0
	l = YN
	n = YO
	o = YP
	p = YQ
	goto b
hg:
	iA = 0
	YL = iA
	YM = iA
	YN = iA
	YO = iA
	YP = iA
	YQ = iA
	goto hj
aC:
	n6 = 0
	YL = n6
	YM = n6
	YN = n6
	YO = a7
	YP = n6
	YQ = n6
	goto hj
o8:
	aA1 = m.Env.PyObject_SetItem(m, b, MM, bJ)
	a = m.M
	MN = aA1
	goto o9
pa:
	MO = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < MO {
		goto hk
	}
	MP = MO + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = MP
	if MP != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
hk:
	lI = 575
	bK = m.Env.PyDict_New(m)
	a = m.M
	if bK == 0 {
		W = lI
		goto j
	}
	aA2 = m.G1
	aA3 = *(*int32)(unsafe.Add(a, uint32(aA2)+uint32(_consts[84])))
	aA4 = m.G5
	aA5 = m.Env.PyDict_SetItem(m, bK, aA3, aA4)
	a = m.M
	if aA5 < 0 {
		goto hl
	}
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		goto hl
	}
	MQ = m.G1
	aA6 = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[84])))
	aA7 = *(*int32)(unsafe.Add(a, uint32(MQ)+uint32(_consts[87])))
	aA8 = m.Env.PyDict_SetItem(m, bL, aA6, aA7)
	a = m.M
	if aA8 < 0 {
		goto b2
	}
	MR = m.G1
	aA9 = *(*int32)(unsafe.Add(a, uint32(MR)+uint32(_consts[88])))
	aBa = *(*int32)(unsafe.Add(a, uint32(MR)+uint32(_consts[65])))
	aBb = m.Env.PyDict_SetItem(m, bL, aA9, aBa)
	a = m.M
	if aBb < 0 {
		goto b2
	}
	lJ = m.G1
	aBc = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[341])))
	MS = 0
	aBd = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[82])))
	aBe = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[1])))
	aBf = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[342])))
	dt = Fn2377(m, lJ+688736, 10, aBc, MS, aBd, aBe, aBf)
	a = m.M
	if dt == MS {
		goto b2
	}
	aBg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+68)) = bK
	MT = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < MT {
		goto pb
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = MT + 1
pb:
	*(*int32)(unsafe.Add(a, uint32(dt)+76)) = bL
	MU = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < MU {
		goto pc
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = MU + 1
pc:
	MV = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < MV {
		goto hm
	}
	MW = MV + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = MW
	if MW != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
hm:
	MX = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < MX {
		goto hn
	}
	MY = MX + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = MY
	if MY != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
hn:
	gY = Fn2381(m, dt)
	a = m.M
	if gY != 0 {
		goto pd
	}
	qf = 0
	hw = b
	hx = lI
	hy = qf
	hz = qf
	hA = dt
	hB = qf
	hC = qf
	goto E
hl:
	vV = 0
	X = lI
	Y = vV
	Z = vV
	aa = vV
	ab = bK
	goto k
b2:
	qx = 0
	t = b
	u = lI
	v = qx
	w = qx
	x = qx
	y = bL
	z = qx
	A = bK
	goto d
pd:
	MZ = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < MZ {
		goto ho
	}
	M0 = MZ + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = M0
	if M0 != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
ho:
	aBh = *(*int32)(unsafe.Add(a, uint32(d)))
	aBi = m.G9
	aBj = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(aBj)+uint32(_consts[343])))
	if aBh != aBi {
		goto pe
	}
	aBk = m.Env.PyDict_SetItem(m, b, M1, gY)
	a = m.M
	M2 = aBk
pf:
	if 0 <= M2 {
		goto pg
	}
	lK = 0
	t = b
	u = lI
	v = lK
	w = lK
	x = lK
	y = gY
	z = lK
	A = lK
	goto d
pe:
	aBl = m.Env.PyObject_SetItem(m, b, M1, gY)
	a = m.M
	M2 = aBl
	goto pf
pg:
	M3 = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < M3 {
		goto hp
	}
	M4 = M3 + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = M4
	if M4 != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
hp:
	ty = 580
	aBm = m.G1
	aBn = *(*int32)(unsafe.Add(a, uint32(aBm)+uint32(_consts[29])))
	eR = Fn2371(m, aBn)
	a = m.M
	if eR == 0 {
		oa = ty
		goto Q
	}
	aBo = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(aBo)+uint32(_consts[63])))
	aBp = *(*int32)(unsafe.Add(a, uint32(eR)+4))
	M6 = *(*int32)(unsafe.Add(a, uint32(aBp)+72))
	if M6 == 0 {
		goto ph
	}
	aBq = m.T0[M6].(func(*base.Module, int32, int32) int32)(m, eR, M5)
	a = m.M
	gZ = aBq
pi:
	if gZ != 0 {
		goto pj
	}
	lL = 0
	t = b
	u = ty
	v = lL
	w = lL
	x = lL
	y = eR
	z = lL
	A = lL
	goto d
ph:
	aBr = m.Env.PyObject_GetAttr(m, eR, M5)
	a = m.M
	gZ = aBr
	goto pi
pj:
	M7 = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < M7 {
		goto hq
	}
	M8 = M7 + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = M8
	if M8 != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
hq:
	aBs = m.G1
	aBt = *(*int32)(unsafe.Add(a, uint32(aBs)+uint32(_consts[344])))
	aBu = m.Env.PyObject_RichCompare(m, gZ, aBt, int32(5))
	a = m.M
	M9 = Fn2372(m, aBu)
	a = m.M
	if !(0 <= M9) {
		g0 = 0
		f = b
		g = ty
		h = g0
		i = g0
		j = gZ
		k = g0
		l = g0
		n = g0
		o = g0
		p = g0
		goto b
	}
	Na = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < Na {
		goto hr
	}
	Nb = Na + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = Nb
	if Nb != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
hr:
	as = m.Env.PyDict_New(m)
	a = m.M
	if M9 == 0 {
		goto pk
	}
	tz = 582
	if as == 0 {
		W = tz
		goto j
	}
	aBv = m.G1
	aBw = *(*int32)(unsafe.Add(a, uint32(aBv)+uint32(_consts[321])))
	aBx = m.G31
	aBy = m.Env.PyDict_SetItem(m, as, aBw, aBx)
	a = m.M
	if aBy < 0 {
		goto hs
	}
	bM = m.Env.PyDict_New(m)
	a = m.M
	if bM == 0 {
		goto hs
	}
	Nc = m.G1
	aBz = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[321])))
	aBA = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[181])))
	aBB = m.Env.PyDict_SetItem(m, bM, aBz, aBA)
	a = m.M
	if aBB < 0 {
		goto b3
	}
	Nd = m.G1
	aBC = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[88])))
	aBD = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[181])))
	aBE = m.Env.PyDict_SetItem(m, bM, aBC, aBD)
	a = m.M
	if aBE < 0 {
		goto b3
	}
	lM = m.G1
	aBF = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[345])))
	Ne = 0
	aBG = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[82])))
	aBH = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[1])))
	aBI = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[346])))
	bN = Fn2377(m, lM+688752, 8, aBF, Ne, aBG, aBH, aBI)
	a = m.M
	if bN == Ne {
		goto b3
	}
	aBJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+68)) = as
	Nf = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Nf {
		goto pl
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = Nf + 1
pl:
	*(*int32)(unsafe.Add(a, uint32(bN)+76)) = bM
	Ng = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Ng {
		goto pm
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = Ng + 1
pm:
	Nh = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Nh {
		goto ht
	}
	Ni = Nh + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = Ni
	if Ni != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ht:
	Nj = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Nj {
		goto hu
	}
	Nk = Nj + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = Nk
	if Nk != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
hu:
	aBK = *(*int32)(unsafe.Add(a, uint32(d)))
	aBL = m.G9
	aBM = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(aBM)+uint32(_consts[347])))
	if aBK != aBL {
		goto pn
	}
	aBN = m.Env.PyDict_SetItem(m, b, Nl, bN)
	a = m.M
	Nm = aBN
po:
	if 0 <= Nm {
		goto pp
	}
	tA = 0
	F = b
	G = tz
	H = tA
	I = tA
	J = tA
	K = bN
	goto f
hv:
	f = b
	g = tz
	h = YF
	i = YG
	j = as
	k = 0
	l = YH
	n = YI
	o = YJ
	p = YK
	goto b
hs:
	iz = 0
	YF = iz
	YG = iz
	YH = iz
	YI = iz
	YJ = iz
	YK = iz
	goto hv
b3:
	n5 = 0
	YF = n5
	YG = n5
	YH = n5
	YI = bM
	YJ = n5
	YK = n5
	goto hv
hw:
	vU = 0
	X = tB
	Y = vU
	Z = vU
	aa = vU
	ab = as
	goto k
T:
	tC = 596
	eS = m.Env.PyDict_New(m)
	a = m.M
	if eS == 0 {
		W = tC
		goto j
	}
	Nw = m.G1
	aB2 = *(*int32)(unsafe.Add(a, uint32(Nw)+uint32(_consts[88])))
	aB3 = *(*int32)(unsafe.Add(a, uint32(Nw)+uint32(_consts[65])))
	aB4 = m.Env.PyDict_SetItem(m, eS, aB2, aB3)
	a = m.M
	if aB4 < 0 {
		goto hx
	}
	lQ = m.G1
	aB5 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[348])))
	Nx = 0
	aB6 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[82])))
	aB7 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[1])))
	aB8 = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[349])))
	dv = Fn2377(m, lQ+688784, 8, aB5, Nx, aB6, aB7, aB8)
	a = m.M
	if dv == Nx {
		goto hx
	}
	aB9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dv)+76)) = eS
	lR = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < lR {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = lR + 1
	if lR == 1073741823 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = lR
	if lR != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
b4:
	aCa = *(*int32)(unsafe.Add(a, uint32(d)))
	aCb = m.G9
	aCc = m.G1
	Ny = *(*int32)(unsafe.Add(a, uint32(aCc)+uint32(_consts[350])))
	if aCa != aCb {
		goto pq
	}
	aCd = m.Env.PyDict_SetItem(m, b, Ny, dv)
	a = m.M
	Nz = aCd
pr:
	if 0 <= Nz {
		goto ps
	}
	tD = 0
	F = b
	G = tC
	H = tD
	I = tD
	J = tD
	K = dv
	goto f
hy:
	m.Env.X_Py_Dealloc(m, Nv)
	a = m.M
	goto T
pk:
	tB = 591
	if as == 0 {
		W = tB
		goto j
	}
	Np = m.G1
	aBP = *(*int32)(unsafe.Add(a, uint32(Np)+uint32(_consts[88])))
	aBQ = *(*int32)(unsafe.Add(a, uint32(Np)+uint32(_consts[181])))
	aBR = m.Env.PyDict_SetItem(m, as, aBP, aBQ)
	a = m.M
	if aBR < 0 {
		goto hw
	}
	lN = m.G1
	aBS = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[345])))
	Nq = 0
	aBT = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[82])))
	aBU = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[1])))
	aBV = *(*int32)(unsafe.Add(a, uint32(lN)+uint32(_consts[351])))
	du = Fn2377(m, lN+688768, 8, aBS, Nq, aBT, aBU, aBV)
	a = m.M
	if du == Nq {
		goto hw
	}
	aBW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+76)) = as
	lO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < lO {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = lO + 1
	if lO == 1073741823 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = lO
	if lO != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
b5:
	aBX = *(*int32)(unsafe.Add(a, uint32(d)))
	aBY = m.G9
	aBZ = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(aBZ)+uint32(_consts[347])))
	if aBX != aBY {
		goto pt
	}
	aB0 = m.Env.PyDict_SetItem(m, b, Nr, du)
	a = m.M
	Ns = aB0
pu:
	if 0 <= Ns {
		goto pv
	}
	lP = 0
	t = b
	u = tB
	v = lP
	w = lP
	x = lP
	y = du
	z = lP
	A = lP
	goto d
pn:
	aBO = m.Env.PyObject_SetItem(m, b, Nl, bN)
	a = m.M
	Nm = aBO
	goto po
pp:
	Nn = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < Nn {
		goto T
	}
	No = Nn + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = No
	if No == 0 {
		Nv = bN
		goto hy
	}
	goto T
pt:
	aB1 = m.Env.PyObject_SetItem(m, b, Nr, du)
	a = m.M
	Ns = aB1
	goto pu
pv:
	Nt = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < Nt {
		goto T
	}
	Nu = Nt + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = Nu
	if Nu != 0 {
		goto T
	}
	Nv = du
	goto hy
hx:
	n4 = 0
	t = b
	u = tC
	v = n4
	w = n4
	x = n4
	y = eS
	z = n4
	A = n4
	goto d
pq:
	aCe = m.Env.PyObject_SetItem(m, b, Ny, dv)
	a = m.M
	Nz = aCe
	goto pr
ps:
	NA = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < NA {
		goto hz
	}
	NB = NA + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = NB
	if NB != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
hz:
	tE = 604
	aCf = m.G1
	aCg = *(*int32)(unsafe.Add(a, uint32(aCf)+uint32(_consts[29])))
	eT = Fn2371(m, aCg)
	a = m.M
	if eT == 0 {
		oa = tE
		goto Q
	}
	aCh = m.G1
	NC = *(*int32)(unsafe.Add(a, uint32(aCh)+uint32(_consts[63])))
	aCi = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	ND = *(*int32)(unsafe.Add(a, uint32(aCi)+72))
	if ND == 0 {
		goto pw
	}
	aCj = m.T0[ND].(func(*base.Module, int32, int32) int32)(m, eT, NC)
	a = m.M
	g1 = aCj
px:
	if g1 != 0 {
		goto py
	}
	tF = 0
	X = tE
	Y = tF
	Z = tF
	aa = tF
	ab = eT
	goto k
pw:
	aCk = m.Env.PyObject_GetAttr(m, eT, NC)
	a = m.M
	g1 = aCk
	goto px
py:
	NE = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < NE {
		goto hA
	}
	NF = NE + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = NF
	if NF != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
hA:
	aCl = m.G1
	aCm = *(*int32)(unsafe.Add(a, uint32(aCl)+uint32(_consts[344])))
	NG = 0
	aCn = m.Env.PyObject_RichCompare(m, g1, aCm, NG)
	a = m.M
	NH = Fn2372(m, aCn)
	a = m.M
	if !(NG <= NH) {
		lS = 0
		t = b
		u = tE
		v = lS
		w = lS
		x = lS
		y = g1
		z = lS
		A = lS
		goto d
	}
	NI = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < NI {
		goto hB
	}
	NJ = NI + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = NJ
	if NJ != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
hB:
	if NH == 0 {
		goto pz
	}
	tG = 606
	dw = m.Env.PyDict_New(m)
	a = m.M
	if dw == 0 {
		W = tG
		goto j
	}
	NK = m.G1
	aCo = *(*int32)(unsafe.Add(a, uint32(NK)+uint32(_consts[352])))
	aCp = *(*int32)(unsafe.Add(a, uint32(NK)+uint32(_consts[94])))
	aCq = m.Env.PyDict_SetItem(m, dw, aCo, aCp)
	a = m.M
	if aCq < 0 {
		goto b6
	}
	NL = m.G1
	aCr = *(*int32)(unsafe.Add(a, uint32(NL)+uint32(_consts[88])))
	aCs = *(*int32)(unsafe.Add(a, uint32(NL)+uint32(_consts[353])))
	aCt = m.Env.PyDict_SetItem(m, dw, aCr, aCs)
	a = m.M
	if aCt < 0 {
		goto b6
	}
	lT = m.G1
	tH = 0
	aCu = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[354])))
	aCv = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[82])))
	aCw = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[1])))
	aCx = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[355])))
	dx = Fn2377(m, lT+688800, tH, aCu, tH, aCv, aCw, aCx)
	a = m.M
	if dx == tH {
		goto b6
	}
	aCy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dx)+76)) = dw
	lU = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < lU {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = lU + 1
	if lU == 1073741823 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dw))) = lU
	if lU != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
b7:
	aCz = *(*int32)(unsafe.Add(a, uint32(d)))
	aCA = m.G9
	aCB = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(aCB)+uint32(_consts[356])))
	if aCz != aCA {
		goto pA
	}
	aCC = m.Env.PyDict_SetItem(m, b, NM, dx)
	a = m.M
	NN = aCC
pB:
	if 0 <= NN {
		goto pC
	}
	tI = 0
	F = b
	G = tG
	H = tI
	I = tI
	J = tI
	K = dx
	goto f
b6:
	n3 = 0
	t = b
	u = tG
	v = n3
	w = n3
	x = n3
	y = dw
	z = n3
	A = n3
	goto d
hC:
	t = b
	u = tK
	v = YB
	w = YC
	x = 0
	y = dz
	z = YD
	A = YE
	goto d
hD:
	qw = 0
	YB = qw
	YC = qw
	YD = qw
	YE = qw
	goto hC
aD:
	vT = 0
	YB = vT
	YC = vT
	YD = vT
	YE = a8
	goto hC
u:
	YA = 0
	fq = bf
	fr = YA
	fs = YA
	goto A
i:
	qv = 0
	F = b
	G = U
	H = qv
	I = qv
	J = qv
	K = qv
	goto f
b8:
	vS = 0
	X = qh
	Y = vS
	Z = vS
	aa = vS
	ab = a9
	goto k
U:
	iy = 0
	f = b
	g = qh
	h = iy
	i = iy
	j = aQ
	k = iy
	l = iy
	n = iy
	o = iy
	p = a9
	goto b
B:
	tQ = 638
	aDQ = m.G1
	aDR = *(*int32)(unsafe.Add(a, uint32(aDQ)+uint32(_consts[29])))
	eW = Fn2371(m, aDR)
	a = m.M
	if eW == 0 {
		bf = tQ
		goto u
	}
	aDS = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(aDS)+uint32(_consts[63])))
	aDT = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	Oz = *(*int32)(unsafe.Add(a, uint32(aDT)+72))
	if Oz == 0 {
		goto pD
	}
	aDU = m.T0[Oz].(func(*base.Module, int32, int32) int32)(m, eW, Oy)
	a = m.M
	g5 = aDU
pE:
	if g5 != 0 {
		goto pF
	}
	l1 = 0
	t = b
	u = tQ
	v = l1
	w = l1
	x = l1
	y = eW
	z = l1
	A = l1
	goto d
b9:
	m.Env.X_Py_Dealloc(m, tP)
	a = m.M
	goto B
pz:
	qg = 609
	aCE = m.G1
	aCF = *(*int32)(unsafe.Add(a, uint32(aCE)+uint32(_consts[29])))
	eU = Fn2371(m, aCF)
	a = m.M
	if eU == 0 {
		oa = qg
		goto Q
	}
	aCG = m.G1
	NQ = *(*int32)(unsafe.Add(a, uint32(aCG)+uint32(_consts[63])))
	aCH = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	NR = *(*int32)(unsafe.Add(a, uint32(aCH)+72))
	if NR == 0 {
		goto pG
	}
	aCI = m.T0[NR].(func(*base.Module, int32, int32) int32)(m, eU, NQ)
	a = m.M
	dy = aCI
pH:
	if dy != 0 {
		goto pI
	}
	tJ = 0
	X = qg
	Y = tJ
	Z = tJ
	aa = tJ
	ab = eU
	goto k
pA:
	aCD = m.Env.PyObject_SetItem(m, b, NM, dx)
	a = m.M
	NN = aCD
	goto pB
pC:
	NO = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < NO {
		goto B
	}
	NP = NO + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = NP
	if NP == 0 {
		tP = dx
		goto b9
	}
	goto B
pG:
	aCJ = m.Env.PyObject_GetAttr(m, eU, NQ)
	a = m.M
	dy = aCJ
	goto pH
pI:
	NS = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < NS {
		goto hE
	}
	NT = NS + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = NT
	if NT != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
hE:
	aCK = m.G1
	aCL = *(*int32)(unsafe.Add(a, uint32(aCK)+uint32(_consts[344])))
	aCM = m.Env.PyObject_RichCompare(m, aCL, dy, int32(1))
	a = m.M
	NU = Fn2372(m, aCM)
	a = m.M
	if !(0 <= NU) {
		lV = 0
		t = b
		u = qg
		v = lV
		w = lV
		x = lV
		y = dy
		z = lV
		A = lV
		goto d
	}
	if NU != 0 {
		goto pJ
	}
	NX = 0
pK:
	NY = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < NY {
		goto hF
	}
	NZ = NY + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = NZ
	if NZ != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
hF:
	if NX == 0 {
		goto pL
	}
	tK = 612
	dz = m.Env.PyDict_New(m)
	a = m.M
	if dz == 0 {
		W = tK
		goto j
	}
	aCQ = m.G1
	aCR = *(*int32)(unsafe.Add(a, uint32(aCQ)+uint32(_consts[309])))
	aCS = m.G5
	aCT = m.Env.PyDict_SetItem(m, dz, aCR, aCS)
	a = m.M
	if aCT < 0 {
		goto hD
	}
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		goto hD
	}
	N0 = m.G1
	aCU = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[352])))
	aCV = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[94])))
	aCW = m.Env.PyDict_SetItem(m, a8, aCU, aCV)
	a = m.M
	if aCW < 0 {
		goto aD
	}
	N1 = m.G1
	aCX = *(*int32)(unsafe.Add(a, uint32(N1)+uint32(_consts[309])))
	aCY = *(*int32)(unsafe.Add(a, uint32(N1)+uint32(_consts[310])))
	aCZ = m.Env.PyDict_SetItem(m, a8, aCX, aCY)
	a = m.M
	if aCZ < 0 {
		goto aD
	}
	N2 = m.G1
	aC0 = *(*int32)(unsafe.Add(a, uint32(N2)+uint32(_consts[88])))
	aC1 = *(*int32)(unsafe.Add(a, uint32(N2)+uint32(_consts[353])))
	aC2 = m.Env.PyDict_SetItem(m, a8, aC0, aC1)
	a = m.M
	if aC2 < 0 {
		goto aD
	}
	lX = m.G1
	tL = 0
	aC3 = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[354])))
	aC4 = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[82])))
	aC5 = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[1])))
	aC6 = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[357])))
	bO = Fn2377(m, lX+688816, tL, aC3, tL, aC4, aC5, aC6)
	a = m.M
	if bO == tL {
		goto aD
	}
	aC7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+68)) = dz
	N3 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < N3 {
		goto pM
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = N3 + 1
pM:
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = a8
	N4 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < N4 {
		goto pN
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = N4 + 1
pN:
	N5 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < N5 {
		goto hG
	}
	N6 = N5 + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = N6
	if N6 != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
hG:
	N7 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < N7 {
		goto hH
	}
	N8 = N7 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = N8
	if N8 != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
hH:
	aC8 = *(*int32)(unsafe.Add(a, uint32(d)))
	aC9 = m.G9
	aDa = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(aDa)+uint32(_consts[356])))
	if aC8 != aC9 {
		goto pO
	}
	aDb = m.Env.PyDict_SetItem(m, b, N9, bO)
	a = m.M
	Oa = aDb
pP:
	if 0 <= Oa {
		goto pQ
	}
	g2 = 0
	f = b
	g = tK
	h = g2
	i = g2
	j = bO
	k = g2
	l = g2
	n = g2
	o = g2
	p = g2
	goto b
pJ:
	aCN = m.G1
	aCO = *(*int32)(unsafe.Add(a, uint32(aCN)+uint32(_consts[300])))
	NV = 0
	aCP = m.Env.PyObject_RichCompare(m, dy, aCO, NV)
	a = m.M
	NW = Fn2372(m, aCP)
	a = m.M
	if NV <= NW {
		NX = NW
		goto pK
	}
	lW = 0
	t = b
	u = qg
	v = lW
	w = lW
	x = lW
	y = dy
	z = lW
	A = lW
	goto d
pL:
	tM = 620
	aDd = m.G1
	aDe = *(*int32)(unsafe.Add(a, uint32(aDd)+uint32(_consts[29])))
	eV = Fn2371(m, aDe)
	a = m.M
	if eV == 0 {
		bf = tM
		goto u
	}
	aDf = m.G1
	Od = *(*int32)(unsafe.Add(a, uint32(aDf)+uint32(_consts[63])))
	aDg = *(*int32)(unsafe.Add(a, uint32(eV)+4))
	Oe = *(*int32)(unsafe.Add(a, uint32(aDg)+72))
	if Oe == 0 {
		goto pR
	}
	aDh = m.T0[Oe].(func(*base.Module, int32, int32) int32)(m, eV, Od)
	a = m.M
	g3 = aDh
pS:
	if g3 != 0 {
		goto pT
	}
	g4 = 0
	f = b
	g = tM
	h = g4
	i = g4
	j = eV
	k = g4
	l = g4
	n = g4
	o = g4
	p = g4
	goto b
pO:
	aDc = m.Env.PyObject_SetItem(m, b, N9, bO)
	a = m.M
	Oa = aDc
	goto pP
pQ:
	Ob = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < Ob {
		goto B
	}
	Oc = Ob + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = Oc
	if Oc == 0 {
		tP = bO
		goto b9
	}
	goto B
pR:
	aDi = m.Env.PyObject_GetAttr(m, eV, Od)
	a = m.M
	g3 = aDi
	goto pS
pT:
	Of = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < Of {
		goto hI
	}
	Og = Of + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = Og
	if Og != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
hI:
	aDj = m.G1
	aDk = *(*int32)(unsafe.Add(a, uint32(aDj)+uint32(_consts[300])))
	aDl = m.Env.PyObject_RichCompare(m, g3, aDk, int32(5))
	a = m.M
	Oh = Fn2372(m, aDl)
	a = m.M
	if !(0 <= Oh) {
		tN = 0
		F = b
		G = tM
		H = tN
		I = tN
		J = tN
		K = g3
		goto f
	}
	Oi = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < Oi {
		goto hJ
	}
	Oj = Oi + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = Oj
	if Oj != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
hJ:
	if Oh == 0 {
		goto B
	}
	qh = 624
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		U = qh
		goto i
	}
	aDm = m.G1
	aDn = *(*int32)(unsafe.Add(a, uint32(aDm)+uint32(_consts[309])))
	aDo = m.G5
	aDp = m.Env.PyDict_SetItem(m, a9, aDn, aDo)
	a = m.M
	if aDp < 0 {
		goto b8
	}
	aDq = m.G1
	aDr = *(*int32)(unsafe.Add(a, uint32(aDq)+uint32(_consts[358])))
	aDs = m.G30
	aDt = m.Env.PyDict_SetItem(m, a9, aDr, aDs)
	a = m.M
	if aDt < 0 {
		goto b8
	}
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		goto b8
	}
	Ok = m.G1
	aDu = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[352])))
	aDv = *(*int32)(unsafe.Add(a, uint32(Ok)+uint32(_consts[212])))
	aDw = m.Env.PyDict_SetItem(m, aQ, aDu, aDv)
	a = m.M
	if aDw < 0 {
		goto U
	}
	Ol = m.G1
	aDx = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[309])))
	aDy = *(*int32)(unsafe.Add(a, uint32(Ol)+uint32(_consts[310])))
	aDz = m.Env.PyDict_SetItem(m, aQ, aDx, aDy)
	a = m.M
	if aDz < 0 {
		goto U
	}
	Om = m.G1
	aDA = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[358])))
	aDB = *(*int32)(unsafe.Add(a, uint32(Om)+uint32(_consts[181])))
	aDC = m.Env.PyDict_SetItem(m, aQ, aDA, aDB)
	a = m.M
	if aDC < 0 {
		goto U
	}
	On = m.G1
	aDD = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[88])))
	aDE = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[353])))
	aDF = m.Env.PyDict_SetItem(m, aQ, aDD, aDE)
	a = m.M
	if aDF < 0 {
		goto U
	}
	lY = m.G1
	tO = 0
	aDG = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[354])))
	aDH = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[82])))
	aDI = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[1])))
	aDJ = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[359])))
	bP = Fn2377(m, lY+688832, tO, aDG, tO, aDH, aDI, aDJ)
	a = m.M
	if bP == tO {
		goto U
	}
	aDK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+68)) = a9
	Oo = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Oo {
		goto pU
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = Oo + 1
pU:
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = aQ
	Op = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Op {
		goto pV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Op + 1
pV:
	Oq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Oq {
		goto hK
	}
	Or = Oq + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = Or
	if Or != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
hK:
	Os = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < Os {
		goto hL
	}
	Ot = Os + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = Ot
	if Ot != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
hL:
	aDL = *(*int32)(unsafe.Add(a, uint32(d)))
	aDM = m.G9
	aDN = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(aDN)+uint32(_consts[356])))
	if aDL != aDM {
		goto pW
	}
	aDO = m.Env.PyDict_SetItem(m, b, Ou, bP)
	a = m.M
	Ov = aDO
pX:
	if 0 <= Ov {
		goto pY
	}
	lZ = 0
	t = b
	u = qh
	v = lZ
	w = lZ
	x = lZ
	y = bP
	z = lZ
	A = lZ
	goto d
pW:
	aDP = m.Env.PyObject_SetItem(m, b, Ou, bP)
	a = m.M
	Ov = aDP
	goto pX
pY:
	Ow = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Ow {
		goto B
	}
	Ox = Ow + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = Ox
	if Ox != 0 {
		goto B
	}
	tP = bP
	goto b9
pD:
	aDV = m.Env.PyObject_GetAttr(m, eW, Oy)
	a = m.M
	g5 = aDV
	goto pE
pF:
	OA = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < OA {
		goto hM
	}
	OB = OA + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = OB
	if OB != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
hM:
	aDW = m.G1
	aDX = *(*int32)(unsafe.Add(a, uint32(aDW)+uint32(_consts[300])))
	aDY = m.Env.PyObject_RichCompare(m, g5, aDX, int32(5))
	a = m.M
	OC = Fn2372(m, aDY)
	a = m.M
	if !(0 <= OC) {
		g6 = 0
		f = b
		g = tQ
		h = g6
		i = g6
		j = g5
		k = g6
		l = g6
		n = g6
		o = g6
		p = g6
		goto b
	}
	OD = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < OD {
		goto hN
	}
	OE = OD + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = OE
	if OE != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
hN:
	at = m.Env.PyDict_New(m)
	a = m.M
	if OC == 0 {
		goto pZ
	}
	tR = 640
	if at == 0 {
		U = tR
		goto i
	}
	aDZ = m.G1
	aD0 = *(*int32)(unsafe.Add(a, uint32(aDZ)+uint32(_consts[321])))
	aD1 = m.G31
	aD2 = m.Env.PyDict_SetItem(m, at, aD0, aD1)
	a = m.M
	if aD2 < 0 {
		goto hO
	}
	bQ = m.Env.PyDict_New(m)
	a = m.M
	if bQ == 0 {
		goto hO
	}
	OF = m.G1
	aD3 = *(*int32)(unsafe.Add(a, uint32(OF)+uint32(_consts[321])))
	aD4 = *(*int32)(unsafe.Add(a, uint32(OF)+uint32(_consts[181])))
	aD5 = m.Env.PyDict_SetItem(m, bQ, aD3, aD4)
	a = m.M
	if aD5 < 0 {
		goto ca
	}
	OG = m.G1
	aD6 = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[88])))
	aD7 = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[94])))
	aD8 = m.Env.PyDict_SetItem(m, bQ, aD6, aD7)
	a = m.M
	if aD8 < 0 {
		goto ca
	}
	l2 = m.G1
	aD9 = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[360])))
	OH = 0
	aEa = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[82])))
	aEb = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[1])))
	aEc = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[361])))
	bR = Fn2377(m, l2+688848, 8, aD9, OH, aEa, aEb, aEc)
	a = m.M
	if bR == OH {
		goto ca
	}
	aEd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+68)) = at
	OI = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < OI {
		goto p0
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = OI + 1
p0:
	*(*int32)(unsafe.Add(a, uint32(bR)+76)) = bQ
	OJ = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < OJ {
		goto p1
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = OJ + 1
p1:
	OK = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < OK {
		goto hP
	}
	OL = OK + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = OL
	if OL != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
hP:
	OM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < OM {
		goto hQ
	}
	ON = OM + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ON
	if ON != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
hQ:
	aEe = *(*int32)(unsafe.Add(a, uint32(d)))
	aEf = m.G9
	aEg = m.G1
	OO = *(*int32)(unsafe.Add(a, uint32(aEg)+uint32(_consts[362])))
	if aEe != aEf {
		goto p2
	}
	aEh = m.Env.PyDict_SetItem(m, b, OO, bR)
	a = m.M
	OP = aEh
p3:
	if 0 <= OP {
		goto p4
	}
	tS = 0
	F = b
	G = tR
	H = tS
	I = tS
	J = tS
	K = bR
	goto f
hR:
	f = b
	g = tR
	h = Yu
	i = Yv
	j = at
	k = 0
	l = Yw
	n = Yx
	o = Yy
	p = Yz
	goto b
hO:
	ix = 0
	Yu = ix
	Yv = ix
	Yw = ix
	Yx = ix
	Yy = ix
	Yz = ix
	goto hR
ca:
	n2 = 0
	Yu = n2
	Yv = n2
	Yw = n2
	Yx = bQ
	Yy = n2
	Yz = n2
	goto hR
hS:
	vR = 0
	X = tT
	Y = vR
	Z = vR
	aa = vR
	ab = at
	goto k
V:
	tU = 654
	dB = m.Env.PyDict_New(m)
	a = m.M
	if dB == 0 {
		U = tU
		goto i
	}
	OZ = m.G1
	aEw = *(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[323])))
	aEx = *(*int32)(unsafe.Add(a, uint32(OZ)+uint32(_consts[363])))
	aEy = m.Env.PyDict_SetItem(m, dB, aEw, aEx)
	a = m.M
	if aEy < 0 {
		goto cb
	}
	O0 = m.G1
	aEz = *(*int32)(unsafe.Add(a, uint32(O0)+uint32(_consts[88])))
	aEA = *(*int32)(unsafe.Add(a, uint32(O0)+uint32(_consts[89])))
	aEB = m.Env.PyDict_SetItem(m, dB, aEz, aEA)
	a = m.M
	if aEB < 0 {
		goto cb
	}
	l6 = m.G1
	aEC = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[364])))
	O1 = 0
	aED = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[82])))
	aEE = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[1])))
	aEF = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[365])))
	dC = Fn2377(m, l6+688880, 8, aEC, O1, aED, aEE, aEF)
	a = m.M
	if dC == O1 {
		goto cb
	}
	aEG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC)+76)) = dB
	l7 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < l7 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = l7 + 1
	if l7 == 1073741823 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = l7
	if l7 != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cc:
	aEH = *(*int32)(unsafe.Add(a, uint32(d)))
	aEI = m.G9
	aEJ = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(aEJ)+uint32(_consts[366])))
	if aEH != aEI {
		goto p5
	}
	aEK = m.Env.PyDict_SetItem(m, b, O2, dC)
	a = m.M
	O3 = aEK
p6:
	if 0 <= O3 {
		goto p7
	}
	tV = 0
	F = b
	G = tU
	H = tV
	I = tV
	J = tV
	K = dC
	goto f
hT:
	m.Env.X_Py_Dealloc(m, OY)
	a = m.M
	goto V
pZ:
	tT = 649
	if at == 0 {
		U = tT
		goto i
	}
	OS = m.G1
	aEj = *(*int32)(unsafe.Add(a, uint32(OS)+uint32(_consts[88])))
	aEk = *(*int32)(unsafe.Add(a, uint32(OS)+uint32(_consts[94])))
	aEl = m.Env.PyDict_SetItem(m, at, aEj, aEk)
	a = m.M
	if aEl < 0 {
		goto hS
	}
	l3 = m.G1
	aEm = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[360])))
	OT = 0
	aEn = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[82])))
	aEo = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[1])))
	aEp = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[367])))
	dA = Fn2377(m, l3+688864, 8, aEm, OT, aEn, aEo, aEp)
	a = m.M
	if dA == OT {
		goto hS
	}
	aEq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+76)) = at
	l4 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < l4 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = l4 + 1
	if l4 == 1073741823 {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = l4
	if l4 != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
cd:
	aEr = *(*int32)(unsafe.Add(a, uint32(d)))
	aEs = m.G9
	aEt = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(aEt)+uint32(_consts[362])))
	if aEr != aEs {
		goto p8
	}
	aEu = m.Env.PyDict_SetItem(m, b, OU, dA)
	a = m.M
	OV = aEu
p9:
	if 0 <= OV {
		goto qa
	}
	l5 = 0
	t = b
	u = tT
	v = l5
	w = l5
	x = l5
	y = dA
	z = l5
	A = l5
	goto d
p2:
	aEi = m.Env.PyObject_SetItem(m, b, OO, bR)
	a = m.M
	OP = aEi
	goto p3
p4:
	OQ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < OQ {
		goto V
	}
	OR = OQ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = OR
	if OR == 0 {
		OY = bR
		goto hT
	}
	goto V
p8:
	aEv = m.Env.PyObject_SetItem(m, b, OU, dA)
	a = m.M
	OV = aEv
	goto p9
qa:
	OW = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < OW {
		goto V
	}
	OX = OW + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = OX
	if OX != 0 {
		goto V
	}
	OY = dA
	goto hT
cb:
	n1 = 0
	t = b
	u = tU
	v = n1
	w = n1
	x = n1
	y = dB
	z = n1
	A = n1
	goto d
p5:
	aEL = m.Env.PyObject_SetItem(m, b, O2, dC)
	a = m.M
	O3 = aEL
	goto p6
p7:
	O4 = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < O4 {
		goto hU
	}
	O5 = O4 + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = O5
	if O5 != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
hU:
	l8 = 662
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		U = l8
		goto i
	}
	aEM = m.G1
	aEN = *(*int32)(unsafe.Add(a, uint32(aEM)+uint32(_consts[84])))
	aEO = m.G5
	aEP = m.Env.PyDict_SetItem(m, bS, aEN, aEO)
	a = m.M
	if aEP < 0 {
		goto hV
	}
	bT = m.Env.PyDict_New(m)
	a = m.M
	if bT == 0 {
		goto hV
	}
	O6 = m.G1
	aEQ = *(*int32)(unsafe.Add(a, uint32(O6)+uint32(_consts[84])))
	aER = *(*int32)(unsafe.Add(a, uint32(O6)+uint32(_consts[87])))
	aES = m.Env.PyDict_SetItem(m, bT, aEQ, aER)
	a = m.M
	if aES < 0 {
		goto ce
	}
	O7 = m.G1
	aET = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[88])))
	aEU = *(*int32)(unsafe.Add(a, uint32(O7)+uint32(_consts[65])))
	aEV = m.Env.PyDict_SetItem(m, bT, aET, aEU)
	a = m.M
	if aEV < 0 {
		goto ce
	}
	l9 = m.G1
	aEW = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[368])))
	O8 = 0
	aEX = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[82])))
	aEY = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[1])))
	aEZ = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[369])))
	dD = Fn2377(m, l9+688896, 10, aEW, O8, aEX, aEY, aEZ)
	a = m.M
	if dD == O8 {
		goto ce
	}
	aE0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dD)+68)) = bS
	O9 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < O9 {
		goto qb
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = O9 + 1
qb:
	*(*int32)(unsafe.Add(a, uint32(dD)+76)) = bT
	Pa = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Pa {
		goto qc
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = Pa + 1
qc:
	Pb = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < Pb {
		goto hW
	}
	Pc = Pb + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = Pc
	if Pc != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
hW:
	Pd = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Pd {
		goto hX
	}
	Pe = Pd + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = Pe
	if Pe != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
hX:
	g7 = Fn2381(m, dD)
	a = m.M
	if g7 != 0 {
		goto qd
	}
	qi = 0
	hw = b
	hx = l8
	hy = qi
	hz = qi
	hA = dD
	hB = qi
	hC = qi
	goto E
hV:
	vQ = 0
	X = l8
	Y = vQ
	Z = vQ
	aa = vQ
	ab = bS
	goto k
ce:
	qu = 0
	t = b
	u = l8
	v = qu
	w = qu
	x = qu
	y = bT
	z = qu
	A = bS
	goto d
qd:
	Pf = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < Pf {
		goto hY
	}
	Pg = Pf + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = Pg
	if Pg != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
hY:
	aE1 = *(*int32)(unsafe.Add(a, uint32(d)))
	aE2 = m.G9
	aE3 = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(aE3)+uint32(_consts[370])))
	if aE1 != aE2 {
		goto qe
	}
	aE4 = m.Env.PyDict_SetItem(m, b, Ph, g7)
	a = m.M
	Pi = aE4
qf:
	if 0 <= Pi {
		goto qg
	}
	ma = 0
	t = b
	u = l8
	v = ma
	w = ma
	x = ma
	y = g7
	z = ma
	A = ma
	goto d
qe:
	aE5 = m.Env.PyObject_SetItem(m, b, Ph, g7)
	a = m.M
	Pi = aE5
	goto qf
qg:
	Pj = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < Pj {
		goto hZ
	}
	Pk = Pj + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = Pk
	if Pk != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
hZ:
	tW = 667
	eX = m.Env.PyDict_New(m)
	a = m.M
	if eX == 0 {
		U = tW
		goto i
	}
	Pl = m.G1
	aE6 = *(*int32)(unsafe.Add(a, uint32(Pl)+uint32(_consts[88])))
	aE7 = *(*int32)(unsafe.Add(a, uint32(Pl)+uint32(_consts[181])))
	aE8 = m.Env.PyDict_SetItem(m, eX, aE6, aE7)
	a = m.M
	if aE8 < 0 {
		goto h0
	}
	mb = m.G1
	tX = 0
	aE9 = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[371])))
	aFa = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[82])))
	aFb = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[1])))
	aFc = *(*int32)(unsafe.Add(a, uint32(mb)+uint32(_consts[372])))
	dE = Fn2377(m, mb+688912, tX, aE9, tX, aFa, aFb, aFc)
	a = m.M
	if dE == tX {
		goto h0
	}
	aFd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dE)+76)) = eX
	mc = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < mc {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = mc + 1
	if mc == 1073741823 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = mc
	if mc != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
cf:
	aFe = *(*int32)(unsafe.Add(a, uint32(d)))
	aFf = m.G9
	aFg = m.G1
	Pm = *(*int32)(unsafe.Add(a, uint32(aFg)+uint32(_consts[373])))
	if aFe != aFf {
		goto qh
	}
	aFh = m.Env.PyDict_SetItem(m, b, Pm, dE)
	a = m.M
	Pn = aFh
qi:
	if 0 <= Pn {
		goto qj
	}
	g8 = 0
	f = b
	g = tW
	h = g8
	i = g8
	j = dE
	k = g8
	l = g8
	n = g8
	o = g8
	p = g8
	goto b
h0:
	n0 = 0
	t = b
	u = tW
	v = n0
	w = n0
	x = n0
	y = eX
	z = n0
	A = n0
	goto d
qh:
	aFi = m.Env.PyObject_SetItem(m, b, Pm, dE)
	a = m.M
	Pn = aFi
	goto qi
qj:
	Po = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < Po {
		goto h1
	}
	Pp = Po + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = Pp
	if Pp != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
h1:
	tY = 670
	eY = m.Env.PyDict_New(m)
	a = m.M
	if eY == 0 {
		U = tY
		goto i
	}
	Pq = m.G1
	aFj = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[88])))
	aFk = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[181])))
	aFl = m.Env.PyDict_SetItem(m, eY, aFj, aFk)
	a = m.M
	if aFl < 0 {
		goto h2
	}
	md = m.G1
	aFm = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[374])))
	Pr = 0
	aFn = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[82])))
	aFo = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[1])))
	aFp = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[375])))
	dF = Fn2377(m, md+688928, 8, aFm, Pr, aFn, aFo, aFp)
	a = m.M
	if dF == Pr {
		goto h2
	}
	aFq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dF)+76)) = eY
	me = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < me {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = me + 1
	if me == 1073741823 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = me
	if me != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
cg:
	aFr = *(*int32)(unsafe.Add(a, uint32(d)))
	aFs = m.G9
	aFt = m.G1
	Ps = *(*int32)(unsafe.Add(a, uint32(aFt)+uint32(_consts[376])))
	if aFr != aFs {
		goto qk
	}
	aFu = m.Env.PyDict_SetItem(m, b, Ps, dF)
	a = m.M
	Pt = aFu
ql:
	if 0 <= Pt {
		goto qm
	}
	mf = 0
	t = b
	u = tY
	v = mf
	w = mf
	x = mf
	y = dF
	z = mf
	A = mf
	goto d
h2:
	hu = 0
	f = b
	g = tY
	h = hu
	i = hu
	j = eY
	k = hu
	l = hu
	n = hu
	o = hu
	p = hu
	goto b
qk:
	aFv = m.Env.PyObject_SetItem(m, b, Ps, dF)
	a = m.M
	Pt = aFv
	goto ql
qm:
	Pu = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < Pu {
		goto h3
	}
	Pv = Pu + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = Pv
	if Pv != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
h3:
	tZ = 675
	eZ = m.Env.PyDict_New(m)
	a = m.M
	if eZ == 0 {
		U = tZ
		goto i
	}
	Pw = m.G1
	aFw = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[88])))
	aFx = *(*int32)(unsafe.Add(a, uint32(Pw)+uint32(_consts[181])))
	aFy = m.Env.PyDict_SetItem(m, eZ, aFw, aFx)
	a = m.M
	if aFy < 0 {
		goto h4
	}
	mg = m.G1
	aFz = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[377])))
	Px = 0
	aFA = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[82])))
	aFB = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[1])))
	aFC = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[378])))
	dG = Fn2377(m, mg+688944, 8, aFz, Px, aFA, aFB, aFC)
	a = m.M
	if dG == Px {
		goto h4
	}
	aFD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+76)) = eZ
	mh = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < mh {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = mh + 1
	if mh == 1073741823 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(eZ))) = mh
	if mh != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
ch:
	aFE = *(*int32)(unsafe.Add(a, uint32(d)))
	aFF = m.G9
	aFG = m.G1
	Py = *(*int32)(unsafe.Add(a, uint32(aFG)+uint32(_consts[379])))
	if aFE != aFF {
		goto qn
	}
	aFH = m.Env.PyDict_SetItem(m, b, Py, dG)
	a = m.M
	Pz = aFH
qo:
	if 0 <= Pz {
		goto qp
	}
	g9 = 0
	f = b
	g = tZ
	h = g9
	i = g9
	j = dG
	k = g9
	l = g9
	n = g9
	o = g9
	p = g9
	goto b
h4:
	nZ = 0
	t = b
	u = tZ
	v = nZ
	w = nZ
	x = nZ
	y = eZ
	z = nZ
	A = nZ
	goto d
qn:
	aFI = m.Env.PyObject_SetItem(m, b, Py, dG)
	a = m.M
	Pz = aFI
	goto qo
qp:
	PA = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < PA {
		goto h5
	}
	PB = PA + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = PB
	if PB != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
h5:
	t0 = 680
	aFJ = m.G1
	aFK = *(*int32)(unsafe.Add(a, uint32(aFJ)+uint32(_consts[29])))
	e0 = Fn2371(m, aFK)
	a = m.M
	if e0 == 0 {
		bf = t0
		goto u
	}
	aFL = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(aFL)+uint32(_consts[63])))
	aFM = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	PD = *(*int32)(unsafe.Add(a, uint32(aFM)+72))
	if PD == 0 {
		goto qq
	}
	aFN = m.T0[PD].(func(*base.Module, int32, int32) int32)(m, e0, PC)
	a = m.M
	ha = aFN
qr:
	if ha != 0 {
		goto qs
	}
	hb = 0
	f = b
	g = t0
	h = hb
	i = hb
	j = e0
	k = hb
	l = hb
	n = hb
	o = hb
	p = hb
	goto b
qq:
	aFO = m.Env.PyObject_GetAttr(m, e0, PC)
	a = m.M
	ha = aFO
	goto qr
qs:
	PE = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < PE {
		goto h6
	}
	PF = PE + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = PF
	if PF != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
h6:
	aFP = m.G1
	aFQ = *(*int32)(unsafe.Add(a, uint32(aFP)+uint32(_consts[300])))
	aFR = m.Env.PyObject_RichCompare(m, ha, aFQ, int32(5))
	a = m.M
	PG = Fn2372(m, aFR)
	a = m.M
	if !(0 <= PG) {
		mi = 0
		t = b
		u = t0
		v = mi
		w = mi
		x = mi
		y = ha
		z = mi
		A = mi
		goto d
	}
	PH = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < PH {
		goto h7
	}
	PI = PH + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = PI
	if PI != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
h7:
	an = m.Env.PyDict_New(m)
	a = m.M
	if PG == 0 {
		goto qt
	}
	qj = 682
	if an == 0 {
		U = qj
		goto i
	}
	aFS = m.G1
	aFT = *(*int32)(unsafe.Add(a, uint32(aFS)+uint32(_consts[321])))
	aFU = m.G31
	aFV = m.Env.PyDict_SetItem(m, an, aFT, aFU)
	a = m.M
	if aFV < 0 {
		goto h8
	}
	bU = m.Env.PyDict_New(m)
	a = m.M
	if bU == 0 {
		goto h8
	}
	PJ = m.G1
	aFW = *(*int32)(unsafe.Add(a, uint32(PJ)+uint32(_consts[321])))
	aFX = *(*int32)(unsafe.Add(a, uint32(PJ)+uint32(_consts[181])))
	aFY = m.Env.PyDict_SetItem(m, bU, aFW, aFX)
	a = m.M
	if aFY < 0 {
		goto ci
	}
	PK = m.G1
	aFZ = *(*int32)(unsafe.Add(a, uint32(PK)+uint32(_consts[88])))
	aF0 = *(*int32)(unsafe.Add(a, uint32(PK)+uint32(_consts[181])))
	aF1 = m.Env.PyDict_SetItem(m, bU, aFZ, aF0)
	a = m.M
	if aF1 < 0 {
		goto ci
	}
	mj = m.G1
	aF2 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[380])))
	PL = 0
	aF3 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[82])))
	aF4 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[1])))
	aF5 = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[381])))
	bV = Fn2377(m, mj+688960, 8, aF2, PL, aF3, aF4, aF5)
	a = m.M
	if bV == PL {
		goto ci
	}
	aF6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+68)) = an
	PM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < PM {
		goto qu
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = PM + 1
qu:
	*(*int32)(unsafe.Add(a, uint32(bV)+76)) = bU
	PN = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < PN {
		goto qv
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = PN + 1
qv:
	PO = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < PO {
		goto h9
	}
	PP = PO + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = PP
	if PP != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
h9:
	PQ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < PQ {
		goto ia
	}
	PR = PQ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = PR
	if PR != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ia:
	aF7 = *(*int32)(unsafe.Add(a, uint32(d)))
	aF8 = m.G9
	aF9 = m.G1
	PS = *(*int32)(unsafe.Add(a, uint32(aF9)+uint32(_consts[382])))
	if aF7 != aF8 {
		goto qw
	}
	aGa = m.Env.PyDict_SetItem(m, b, PS, bV)
	a = m.M
	PT = aGa
qx:
	if 0 <= PT {
		goto qy
	}
	t1 = 0
	F = b
	G = qj
	H = t1
	I = t1
	J = t1
	K = bV
	goto f
h8:
	nY = 0
	t = b
	u = qj
	v = nY
	w = nY
	x = nY
	y = an
	z = nY
	A = nY
	goto d
ci:
	iw = 0
	f = b
	g = qj
	h = iw
	i = iw
	j = bU
	k = iw
	l = iw
	n = an
	o = iw
	p = iw
	goto b
ib:
	vP = 0
	X = t2
	Y = vP
	Z = vP
	aa = vP
	ab = an
	goto k
W:
	t3 = 696
	e1 = m.Env.PyDict_New(m)
	a = m.M
	if e1 == 0 {
		U = t3
		goto i
	}
	P3 = m.G1
	aGp = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[88])))
	aGq = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[181])))
	aGr = m.Env.PyDict_SetItem(m, e1, aGp, aGq)
	a = m.M
	if aGr < 0 {
		goto ic
	}
	mm = m.G1
	aGs = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[383])))
	P4 = 0
	aGt = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[82])))
	aGu = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[1])))
	aGv = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[384])))
	dI = Fn2377(m, mm+688992, 8, aGs, P4, aGt, aGu, aGv)
	a = m.M
	if dI == P4 {
		goto ic
	}
	aGw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+76)) = e1
	mn = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < mn {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = mn + 1
	if mn == 1073741823 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = mn
	if mn != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
cj:
	aGx = *(*int32)(unsafe.Add(a, uint32(d)))
	aGy = m.G9
	aGz = m.G1
	P5 = *(*int32)(unsafe.Add(a, uint32(aGz)+uint32(_consts[385])))
	if aGx != aGy {
		goto qz
	}
	aGA = m.Env.PyDict_SetItem(m, b, P5, dI)
	a = m.M
	P6 = aGA
qA:
	if 0 <= P6 {
		goto qB
	}
	t4 = 0
	F = b
	G = t3
	H = t4
	I = t4
	J = t4
	K = dI
	goto f
id:
	m.Env.X_Py_Dealloc(m, P2)
	a = m.M
	goto W
qt:
	t2 = 691
	if an == 0 {
		U = t2
		goto i
	}
	PW = m.G1
	aGc = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[88])))
	aGd = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[181])))
	aGe = m.Env.PyDict_SetItem(m, an, aGc, aGd)
	a = m.M
	if aGe < 0 {
		goto ib
	}
	mk = m.G1
	aGf = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[380])))
	PX = 0
	aGg = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[82])))
	aGh = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[1])))
	aGi = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[386])))
	dH = Fn2377(m, mk+688976, 8, aGf, PX, aGg, aGh, aGi)
	a = m.M
	if dH == PX {
		goto ib
	}
	aGj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dH)+76)) = an
	ml = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ml {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ml + 1
	if ml == 1073741823 {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = ml
	if ml != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
ck:
	aGk = *(*int32)(unsafe.Add(a, uint32(d)))
	aGl = m.G9
	aGm = m.G1
	PY = *(*int32)(unsafe.Add(a, uint32(aGm)+uint32(_consts[382])))
	if aGk != aGl {
		goto qC
	}
	aGn = m.Env.PyDict_SetItem(m, b, PY, dH)
	a = m.M
	PZ = aGn
qD:
	if 0 <= PZ {
		goto qE
	}
	hc = 0
	f = b
	g = t2
	h = hc
	i = hc
	j = dH
	k = hc
	l = hc
	n = hc
	o = hc
	p = hc
	goto b
qw:
	aGb = m.Env.PyObject_SetItem(m, b, PS, bV)
	a = m.M
	PT = aGb
	goto qx
qy:
	PU = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < PU {
		goto W
	}
	PV = PU + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = PV
	if PV == 0 {
		P2 = bV
		goto id
	}
	goto W
qC:
	aGo = m.Env.PyObject_SetItem(m, b, PY, dH)
	a = m.M
	PZ = aGo
	goto qD
qE:
	P0 = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < P0 {
		goto W
	}
	P1 = P0 + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = P1
	if P1 != 0 {
		goto W
	}
	P2 = dH
	goto id
ic:
	ht = 0
	f = b
	g = t3
	h = ht
	i = ht
	j = e1
	k = ht
	l = ht
	n = ht
	o = ht
	p = ht
	goto b
qz:
	aGB = m.Env.PyObject_SetItem(m, b, P5, dI)
	a = m.M
	P6 = aGB
	goto qA
qB:
	P7 = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < P7 {
		goto ie
	}
	P8 = P7 + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = P8
	if P8 != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
ie:
	t5 = 701
	aGC = m.G1
	aGD = *(*int32)(unsafe.Add(a, uint32(aGC)+uint32(_consts[29])))
	e2 = Fn2371(m, aGD)
	a = m.M
	if e2 == 0 {
		bf = t5
		goto u
	}
	aGE = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(aGE)+uint32(_consts[63])))
	aGF = *(*int32)(unsafe.Add(a, uint32(e2)+4))
	Qa = *(*int32)(unsafe.Add(a, uint32(aGF)+72))
	if Qa == 0 {
		goto qF
	}
	aGG = m.T0[Qa].(func(*base.Module, int32, int32) int32)(m, e2, P9)
	a = m.M
	hd = aGG
qG:
	if hd != 0 {
		goto qH
	}
	t6 = 0
	X = t5
	Y = t6
	Z = t6
	aa = t6
	ab = e2
	goto k
qF:
	aGH = m.Env.PyObject_GetAttr(m, e2, P9)
	a = m.M
	hd = aGH
	goto qG
qH:
	Qb = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < Qb {
		goto ig
	}
	Qc = Qb + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = Qc
	if Qc != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
ig:
	aGI = m.G1
	aGJ = *(*int32)(unsafe.Add(a, uint32(aGI)+uint32(_consts[300])))
	aGK = m.Env.PyObject_RichCompare(m, hd, aGJ, int32(5))
	a = m.M
	Qd = Fn2372(m, aGK)
	a = m.M
	if !(0 <= Qd) {
		he = 0
		f = b
		g = t5
		h = he
		i = he
		j = hd
		k = he
		l = he
		n = he
		o = he
		p = he
		goto b
	}
	Qe = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < Qe {
		goto ih
	}
	Qf = Qe + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = Qf
	if Qf != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
ih:
	au = m.Env.PyDict_New(m)
	a = m.M
	if Qd == 0 {
		goto qI
	}
	t7 = 703
	if au == 0 {
		U = t7
		goto i
	}
	aGL = m.G1
	aGM = *(*int32)(unsafe.Add(a, uint32(aGL)+uint32(_consts[321])))
	aGN = m.G31
	aGO = m.Env.PyDict_SetItem(m, au, aGM, aGN)
	a = m.M
	if aGO < 0 {
		goto ii
	}
	bW = m.Env.PyDict_New(m)
	a = m.M
	if bW == 0 {
		goto ii
	}
	Qg = m.G1
	aGP = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[321])))
	aGQ = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[181])))
	aGR = m.Env.PyDict_SetItem(m, bW, aGP, aGQ)
	a = m.M
	if aGR < 0 {
		goto cl
	}
	Qh = m.G1
	aGS = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[88])))
	aGT = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[181])))
	aGU = m.Env.PyDict_SetItem(m, bW, aGS, aGT)
	a = m.M
	if aGU < 0 {
		goto cl
	}
	mo = m.G1
	aGV = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[387])))
	Qi = 0
	aGW = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[82])))
	aGX = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[1])))
	aGY = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[388])))
	bX = Fn2377(m, mo+689008, 8, aGV, Qi, aGW, aGX, aGY)
	a = m.M
	if bX == Qi {
		goto cl
	}
	aGZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+68)) = au
	Qj = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < Qj {
		goto qJ
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = Qj + 1
qJ:
	*(*int32)(unsafe.Add(a, uint32(bX)+76)) = bW
	Qk = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Qk {
		goto qK
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = Qk + 1
qK:
	Ql = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < Ql {
		goto ij
	}
	Qm = Ql + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = Qm
	if Qm != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ij:
	Qn = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Qn {
		goto ik
	}
	Qo = Qn + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = Qo
	if Qo != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
ik:
	aG0 = *(*int32)(unsafe.Add(a, uint32(d)))
	aG1 = m.G9
	aG2 = m.G1
	Qp = *(*int32)(unsafe.Add(a, uint32(aG2)+uint32(_consts[389])))
	if aG0 != aG1 {
		goto qL
	}
	aG3 = m.Env.PyDict_SetItem(m, b, Qp, bX)
	a = m.M
	Qq = aG3
qM:
	if 0 <= Qq {
		goto qN
	}
	mp = 0
	t = b
	u = t7
	v = mp
	w = mp
	x = mp
	y = bX
	z = mp
	A = mp
	goto d
il:
	vO = 0
	f = b
	g = t7
	h = Yq
	i = Yr
	j = au
	k = vO
	l = vO
	n = vO
	o = Ys
	p = Yt
	goto b
ii:
	qt = 0
	Yq = qt
	Yr = qt
	Ys = qt
	Yt = qt
	goto il
cl:
	vN = 0
	Yq = vN
	Yr = vN
	Ys = vN
	Yt = bW
	goto il
im:
	nX = 0
	t = b
	u = t8
	v = nX
	w = nX
	x = nX
	y = au
	z = nX
	A = nX
	goto d
X:
	ua = 717
	aHi = m.G1
	aHj = *(*int32)(unsafe.Add(a, uint32(aHi)+uint32(_consts[29])))
	e3 = Fn2371(m, aHj)
	a = m.M
	if e3 == 0 {
		bf = ua
		goto u
	}
	aHk = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(aHk)+uint32(_consts[63])))
	aHl = *(*int32)(unsafe.Add(a, uint32(e3)+4))
	QB = *(*int32)(unsafe.Add(a, uint32(aHl)+72))
	if QB == 0 {
		goto qO
	}
	aHm = m.T0[QB].(func(*base.Module, int32, int32) int32)(m, e3, QA)
	a = m.M
	hf = aHm
qP:
	if hf != 0 {
		goto qQ
	}
	ub = 0
	X = ua
	Y = ub
	Z = ub
	aa = ub
	ab = e3
	goto k
in:
	m.Env.X_Py_Dealloc(m, Qz)
	a = m.M
	goto X
qI:
	t8 = 712
	if au == 0 {
		U = t8
		goto i
	}
	Qt = m.G1
	aG5 = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[88])))
	aG6 = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[181])))
	aG7 = m.Env.PyDict_SetItem(m, au, aG5, aG6)
	a = m.M
	if aG7 < 0 {
		goto im
	}
	mq = m.G1
	aG8 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[387])))
	Qu = 0
	aG9 = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[82])))
	aHa = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[1])))
	aHb = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[390])))
	dJ = Fn2377(m, mq+689024, 8, aG8, Qu, aG9, aHa, aHb)
	a = m.M
	if dJ == Qu {
		goto im
	}
	aHc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dJ)+76)) = au
	mr = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < mr {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = mr + 1
	if mr == 1073741823 {
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = mr
	if mr != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cm:
	aHd = *(*int32)(unsafe.Add(a, uint32(d)))
	aHe = m.G9
	aHf = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(aHf)+uint32(_consts[389])))
	if aHd != aHe {
		goto qR
	}
	aHg = m.Env.PyDict_SetItem(m, b, Qv, dJ)
	a = m.M
	Qw = aHg
qS:
	if 0 <= Qw {
		goto qT
	}
	t9 = 0
	F = b
	G = t8
	H = t9
	I = t9
	J = t9
	K = dJ
	goto f
qL:
	aG4 = m.Env.PyObject_SetItem(m, b, Qp, bX)
	a = m.M
	Qq = aG4
	goto qM
qN:
	Qr = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Qr {
		goto X
	}
	Qs = Qr + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Qs
	if Qs == 0 {
		Qz = bX
		goto in
	}
	goto X
qR:
	aHh = m.Env.PyObject_SetItem(m, b, Qv, dJ)
	a = m.M
	Qw = aHh
	goto qS
qT:
	Qx = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < Qx {
		goto X
	}
	Qy = Qx + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = Qy
	if Qy != 0 {
		goto X
	}
	Qz = dJ
	goto in
qO:
	aHn = m.Env.PyObject_GetAttr(m, e3, QA)
	a = m.M
	hf = aHn
	goto qP
qQ:
	QC = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < QC {
		goto io
	}
	QD = QC + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = QD
	if QD != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
io:
	aHo = m.G1
	aHp = *(*int32)(unsafe.Add(a, uint32(aHo)+uint32(_consts[344])))
	aHq = m.Env.PyObject_RichCompare(m, hf, aHp, int32(5))
	a = m.M
	QE = Fn2372(m, aHq)
	a = m.M
	if !(0 <= QE) {
		ms = 0
		t = b
		u = ua
		v = ms
		w = ms
		x = ms
		y = hf
		z = ms
		A = ms
		goto d
	}
	QF = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < QF {
		goto ip
	}
	QG = QF + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = QG
	if QG != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
ip:
	if QE == 0 {
		goto aE
	}
	uc = 719
	e4 = m.Env.PyDict_New(m)
	a = m.M
	if e4 == 0 {
		U = uc
		goto i
	}
	QH = m.G1
	aHr = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[88])))
	aHs = *(*int32)(unsafe.Add(a, uint32(QH)+uint32(_consts[181])))
	aHt = m.Env.PyDict_SetItem(m, e4, aHr, aHs)
	a = m.M
	if aHt < 0 {
		goto iq
	}
	mt = m.G1
	aHu = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[391])))
	QI = 0
	aHv = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[82])))
	aHw = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[1])))
	aHx = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[392])))
	dK = Fn2377(m, mt+689040, 8, aHu, QI, aHv, aHw, aHx)
	a = m.M
	if dK == QI {
		goto iq
	}
	aHy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+76)) = e4
	mu = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < mu {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = mu + 1
	if mu == 1073741823 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = mu
	if mu != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
cn:
	aHz = *(*int32)(unsafe.Add(a, uint32(d)))
	aHA = m.G9
	aHB = m.G1
	QJ = *(*int32)(unsafe.Add(a, uint32(aHB)+uint32(_consts[393])))
	if aHz != aHA {
		goto qU
	}
	aHC = m.Env.PyDict_SetItem(m, b, QJ, dK)
	a = m.M
	QK = aHC
qV:
	if 0 <= QK {
		goto qW
	}
	ud = 0
	F = b
	G = uc
	H = ud
	I = ud
	J = ud
	K = dK
	goto f
iq:
	nW = 0
	t = b
	u = uc
	v = nW
	w = nW
	x = nW
	y = e4
	z = nW
	A = nW
	goto d
aE:
	ue = 724
	e5 = m.Env.PyDict_New(m)
	a = m.M
	if e5 == 0 {
		U = ue
		goto i
	}
	QN = m.G1
	aHE = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[88])))
	aHF = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[181])))
	aHG = m.Env.PyDict_SetItem(m, e5, aHE, aHF)
	a = m.M
	if aHG < 0 {
		goto ir
	}
	mv = m.G1
	aHH = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[394])))
	QO = 0
	aHI = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[82])))
	aHJ = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[1])))
	aHK = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[395])))
	dL = Fn2377(m, mv+689056, 8, aHH, QO, aHI, aHJ, aHK)
	a = m.M
	if dL == QO {
		goto ir
	}
	aHL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+76)) = e5
	mw = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < mw {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = mw + 1
	if mw == 1073741823 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(e5))) = mw
	if mw != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
co:
	aHM = *(*int32)(unsafe.Add(a, uint32(d)))
	aHN = m.G9
	aHO = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(aHO)+uint32(_consts[396])))
	if aHM != aHN {
		goto qX
	}
	aHP = m.Env.PyDict_SetItem(m, b, QP, dL)
	a = m.M
	QQ = aHP
qY:
	if 0 <= QQ {
		goto qZ
	}
	mx = 0
	t = b
	u = ue
	v = mx
	w = mx
	x = mx
	y = dL
	z = mx
	A = mx
	goto d
qU:
	aHD = m.Env.PyObject_SetItem(m, b, QJ, dK)
	a = m.M
	QK = aHD
	goto qV
qW:
	QL = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < QL {
		goto aE
	}
	QM = QL + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = QM
	if QM != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
	goto aE
ir:
	vM = 0
	X = ue
	Y = vM
	Z = vM
	aa = vM
	ab = e5
	goto k
qX:
	aHQ = m.Env.PyObject_SetItem(m, b, QP, dL)
	a = m.M
	QQ = aHQ
	goto qY
qZ:
	QR = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < QR {
		goto is
	}
	QS = QR + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = QS
	if QS != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
is:
	uf = 729
	aHR = m.G1
	aHS = *(*int32)(unsafe.Add(a, uint32(aHR)+uint32(_consts[29])))
	e6 = Fn2371(m, aHS)
	a = m.M
	if e6 == 0 {
		bf = uf
		goto u
	}
	aHT = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(aHT)+uint32(_consts[63])))
	aHU = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	QU = *(*int32)(unsafe.Add(a, uint32(aHU)+72))
	if QU == 0 {
		goto q0
	}
	aHV = m.T0[QU].(func(*base.Module, int32, int32) int32)(m, e6, QT)
	a = m.M
	hg = aHV
q1:
	if hg != 0 {
		goto q2
	}
	my = 0
	t = b
	u = uf
	v = my
	w = my
	x = my
	y = e6
	z = my
	A = my
	goto d
q0:
	aHW = m.Env.PyObject_GetAttr(m, e6, QT)
	a = m.M
	hg = aHW
	goto q1
q2:
	QV = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < QV {
		goto it
	}
	QW = QV + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = QW
	if QW != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
it:
	aHX = m.G1
	aHY = *(*int32)(unsafe.Add(a, uint32(aHX)+uint32(_consts[218])))
	QX = 0
	aHZ = m.Env.PyObject_RichCompare(m, hg, aHY, QX)
	a = m.M
	QY = Fn2372(m, aHZ)
	a = m.M
	if !(QX <= QY) {
		ug = 0
		F = b
		G = uf
		H = ug
		I = ug
		J = ug
		K = hg
		goto f
	}
	QZ = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < QZ {
		goto iu
	}
	Q0 = QZ + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = Q0
	if Q0 != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
iu:
	if QY == 0 {
		goto aF
	}
	uh = 731
	e7 = m.Env.PyDict_New(m)
	a = m.M
	if e7 == 0 {
		U = uh
		goto i
	}
	Q1 = m.G1
	aH0 = *(*int32)(unsafe.Add(a, uint32(Q1)+uint32(_consts[88])))
	aH1 = *(*int32)(unsafe.Add(a, uint32(Q1)+uint32(_consts[181])))
	aH2 = m.Env.PyDict_SetItem(m, e7, aH0, aH1)
	a = m.M
	if aH2 < 0 {
		goto iv
	}
	mz = m.G1
	ui = 0
	aH3 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[397])))
	aH4 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[82])))
	aH5 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[1])))
	aH6 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[398])))
	dM = Fn2377(m, mz+689072, ui, aH3, ui, aH4, aH5, aH6)
	a = m.M
	if dM == ui {
		goto iv
	}
	aH7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dM)+76)) = e7
	mA = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < mA {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = mA + 1
	if mA == 1073741823 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = mA
	if mA != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
cp:
	aH8 = *(*int32)(unsafe.Add(a, uint32(d)))
	aH9 = m.G9
	aIa = m.G1
	Q2 = *(*int32)(unsafe.Add(a, uint32(aIa)+uint32(_consts[399])))
	if aH8 != aH9 {
		goto q3
	}
	aIb = m.Env.PyDict_SetItem(m, b, Q2, dM)
	a = m.M
	Q3 = aIb
q4:
	if 0 <= Q3 {
		goto q5
	}
	mB = 0
	t = b
	u = uh
	v = mB
	w = mB
	x = mB
	y = dM
	z = mB
	A = mB
	goto d
iv:
	vL = 0
	X = uh
	Y = vL
	Z = vL
	aa = vL
	ab = e7
	goto k
aF:
	uj = 734
	e8 = m.Env.PyDict_New(m)
	a = m.M
	if e8 == 0 {
		U = uj
		goto i
	}
	Q6 = m.G1
	aId = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[88])))
	aIe = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[181])))
	aIf = m.Env.PyDict_SetItem(m, e8, aId, aIe)
	a = m.M
	if aIf < 0 {
		goto iw
	}
	mC = m.G1
	aIg = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[400])))
	Q7 = 0
	aIh = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[82])))
	aIi = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[1])))
	aIj = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[401])))
	dN = Fn2377(m, mC+689088, 8, aIg, Q7, aIh, aIi, aIj)
	a = m.M
	if dN == Q7 {
		goto iw
	}
	aIk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+76)) = e8
	mD = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < mD {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = mD + 1
	if mD == 1073741823 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = mD
	if mD != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
cq:
	aIl = *(*int32)(unsafe.Add(a, uint32(d)))
	aIm = m.G9
	aIn = m.G1
	Q8 = *(*int32)(unsafe.Add(a, uint32(aIn)+uint32(_consts[402])))
	if aIl != aIm {
		goto q6
	}
	aIo = m.Env.PyDict_SetItem(m, b, Q8, dN)
	a = m.M
	Q9 = aIo
q7:
	if 0 <= Q9 {
		goto q8
	}
	uk = 0
	F = b
	G = uj
	H = uk
	I = uk
	J = uk
	K = dN
	goto f
q3:
	aIc = m.Env.PyObject_SetItem(m, b, Q2, dM)
	a = m.M
	Q3 = aIc
	goto q4
q5:
	Q4 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < Q4 {
		goto aF
	}
	Q5 = Q4 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = Q5
	if Q5 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
	goto aF
iw:
	nV = 0
	t = b
	u = uj
	v = nV
	w = nV
	x = nV
	y = e8
	z = nV
	A = nV
	goto d
q6:
	aIp = m.Env.PyObject_SetItem(m, b, Q8, dN)
	a = m.M
	Q9 = aIp
	goto q7
q8:
	Ra = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < Ra {
		goto ix
	}
	Rb = Ra + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = Rb
	if Rb != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
ix:
	ul = 739
	e9 = m.Env.PyDict_New(m)
	a = m.M
	if e9 == 0 {
		U = ul
		goto i
	}
	Rc = m.G1
	aIq = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[88])))
	aIr = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[181])))
	aIs = m.Env.PyDict_SetItem(m, e9, aIq, aIr)
	a = m.M
	if aIs < 0 {
		goto iy
	}
	mE = m.G1
	aIt = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[403])))
	Rd = 0
	aIu = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[82])))
	aIv = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[1])))
	aIw = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[404])))
	dO = Fn2377(m, mE+689104, 8, aIt, Rd, aIu, aIv, aIw)
	a = m.M
	if dO == Rd {
		goto iy
	}
	aIx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dO)+76)) = e9
	mF = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < mF {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = mF + 1
	if mF == 1073741823 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = mF
	if mF != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
cr:
	aIy = *(*int32)(unsafe.Add(a, uint32(d)))
	aIz = m.G9
	aIA = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(aIA)+uint32(_consts[405])))
	if aIy != aIz {
		goto q9
	}
	aIB = m.Env.PyDict_SetItem(m, b, Re, dO)
	a = m.M
	Rf = aIB
ra:
	if 0 <= Rf {
		goto rb
	}
	mG = 0
	t = b
	u = ul
	v = mG
	w = mG
	x = mG
	y = dO
	z = mG
	A = mG
	goto d
iy:
	vK = 0
	X = ul
	Y = vK
	Z = vK
	aa = vK
	ab = e9
	goto k
q9:
	aIC = m.Env.PyObject_SetItem(m, b, Re, dO)
	a = m.M
	Rf = aIC
	goto ra
rb:
	Rg = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < Rg {
		goto iz
	}
	Rh = Rg + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = Rh
	if Rh != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
iz:
	um = 744
	fa = m.Env.PyDict_New(m)
	a = m.M
	if fa == 0 {
		U = um
		goto i
	}
	Ri = m.G1
	aID = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[88])))
	aIE = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[353])))
	aIF = m.Env.PyDict_SetItem(m, fa, aID, aIE)
	a = m.M
	if aIF < 0 {
		goto iA
	}
	mH = m.G1
	aIG = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[406])))
	Rj = 0
	aIH = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[82])))
	aII = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[1])))
	aIJ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[407])))
	dP = Fn2377(m, mH+689120, 8, aIG, Rj, aIH, aII, aIJ)
	a = m.M
	if dP == Rj {
		goto iA
	}
	aIK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+76)) = fa
	mI = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < mI {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = mI + 1
	if mI == 1073741823 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = mI
	if mI != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
cs:
	aIL = *(*int32)(unsafe.Add(a, uint32(d)))
	aIM = m.G9
	aIN = m.G1
	Rk = *(*int32)(unsafe.Add(a, uint32(aIN)+uint32(_consts[408])))
	if aIL != aIM {
		goto rc
	}
	aIO = m.Env.PyDict_SetItem(m, b, Rk, dP)
	a = m.M
	Rl = aIO
rd:
	if 0 <= Rl {
		goto re
	}
	un = 0
	F = b
	G = um
	H = un
	I = un
	J = un
	K = dP
	goto f
iA:
	nU = 0
	t = b
	u = um
	v = nU
	w = nU
	x = nU
	y = fa
	z = nU
	A = nU
	goto d
rc:
	aIP = m.Env.PyObject_SetItem(m, b, Rk, dP)
	a = m.M
	Rl = aIP
	goto rd
re:
	Rm = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < Rm {
		goto iB
	}
	Rn = Rm + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = Rn
	if Rn != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
iB:
	uo = 755
	dQ = m.Env.PyDict_New(m)
	a = m.M
	if dQ == 0 {
		U = uo
		goto i
	}
	Ro = m.G1
	aIQ = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[211])))
	aIR = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[212])))
	aIS = m.Env.PyDict_SetItem(m, dQ, aIQ, aIR)
	a = m.M
	if aIS < 0 {
		goto ct
	}
	Rp = m.G1
	aIT = *(*int32)(unsafe.Add(a, uint32(Rp)+uint32(_consts[88])))
	aIU = *(*int32)(unsafe.Add(a, uint32(Rp)+uint32(_consts[65])))
	aIV = m.Env.PyDict_SetItem(m, dQ, aIT, aIU)
	a = m.M
	if aIV < 0 {
		goto ct
	}
	mJ = m.G1
	up = 0
	aIW = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[409])))
	aIX = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[82])))
	aIY = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[1])))
	aIZ = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[410])))
	dR = Fn2377(m, mJ+689136, up, aIW, up, aIX, aIY, aIZ)
	a = m.M
	if dR == up {
		goto ct
	}
	aI0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+76)) = dQ
	mK = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < mK {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = mK + 1
	if mK == 1073741823 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = mK
	if mK != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
cu:
	aI1 = *(*int32)(unsafe.Add(a, uint32(d)))
	aI2 = m.G9
	aI3 = m.G1
	Rq = *(*int32)(unsafe.Add(a, uint32(aI3)+uint32(_consts[411])))
	if aI1 != aI2 {
		goto rf
	}
	aI4 = m.Env.PyDict_SetItem(m, b, Rq, dR)
	a = m.M
	Rr = aI4
rg:
	if 0 <= Rr {
		goto rh
	}
	mL = 0
	t = b
	u = uo
	v = mL
	w = mL
	x = mL
	y = dR
	z = mL
	A = mL
	goto d
ct:
	vJ = 0
	X = uo
	Y = vJ
	Z = vJ
	aa = vJ
	ab = dQ
	goto k
rf:
	aI5 = m.Env.PyObject_SetItem(m, b, Rq, dR)
	a = m.M
	Rr = aI5
	goto rg
rh:
	Rs = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < Rs {
		goto iC
	}
	Rt = Rs + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = Rt
	if Rt != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
iC:
	uq = 758
	dS = m.Env.PyDict_New(m)
	a = m.M
	if dS == 0 {
		U = uq
		goto i
	}
	Ru = m.G1
	aI6 = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[174])))
	aI7 = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[113])))
	aI8 = m.Env.PyDict_SetItem(m, dS, aI6, aI7)
	a = m.M
	if aI8 < 0 {
		goto cv
	}
	Rv = m.G1
	aI9 = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[88])))
	aJa = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[89])))
	aJb = m.Env.PyDict_SetItem(m, dS, aI9, aJa)
	a = m.M
	if aJb < 0 {
		goto cv
	}
	mM = m.G1
	aJc = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[412])))
	Rw = 0
	aJd = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[82])))
	aJe = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[1])))
	aJf = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[413])))
	dT = Fn2377(m, mM+689152, 8, aJc, Rw, aJd, aJe, aJf)
	a = m.M
	if dT == Rw {
		goto cv
	}
	aJg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dT)+76)) = dS
	mN = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < mN {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = mN + 1
	if mN == 1073741823 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = mN
	if mN != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
cw:
	aJh = *(*int32)(unsafe.Add(a, uint32(d)))
	aJi = m.G9
	aJj = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(aJj)+uint32(_consts[414])))
	if aJh != aJi {
		goto ri
	}
	aJk = m.Env.PyDict_SetItem(m, b, Rx, dT)
	a = m.M
	Ry = aJk
rj:
	if 0 <= Ry {
		goto rk
	}
	ur = 0
	F = b
	G = uq
	H = ur
	I = ur
	J = ur
	K = dT
	goto f
cv:
	nT = 0
	t = b
	u = uq
	v = nT
	w = nT
	x = nT
	y = dS
	z = nT
	A = nT
	goto d
ri:
	aJl = m.Env.PyObject_SetItem(m, b, Rx, dT)
	a = m.M
	Ry = aJl
	goto rj
rk:
	Rz = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < Rz {
		goto iD
	}
	RA = Rz + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = RA
	if RA != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
iD:
	us = 761
	fb = m.Env.PyDict_New(m)
	a = m.M
	if fb == 0 {
		U = us
		goto i
	}
	RB = m.G1
	aJm = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[88])))
	aJn = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[415])))
	aJo = m.Env.PyDict_SetItem(m, fb, aJm, aJn)
	a = m.M
	if aJo < 0 {
		goto iE
	}
	mO = m.G1
	aJp = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[416])))
	RC = 0
	aJq = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[82])))
	aJr = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[1])))
	aJs = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[417])))
	dU = Fn2377(m, mO+689168, 8, aJp, RC, aJq, aJr, aJs)
	a = m.M
	if dU == RC {
		goto iE
	}
	aJt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+76)) = fb
	mP = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < mP {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = mP + 1
	if mP == 1073741823 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(fb))) = mP
	if mP != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
cx:
	aJu = *(*int32)(unsafe.Add(a, uint32(d)))
	aJv = m.G9
	aJw = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(aJw)+uint32(_consts[418])))
	if aJu != aJv {
		goto rl
	}
	aJx = m.Env.PyDict_SetItem(m, b, RD, dU)
	a = m.M
	RE = aJx
rm:
	if 0 <= RE {
		goto rn
	}
	mQ = 0
	t = b
	u = us
	v = mQ
	w = mQ
	x = mQ
	y = dU
	z = mQ
	A = mQ
	goto d
iE:
	vI = 0
	X = us
	Y = vI
	Z = vI
	aa = vI
	ab = fb
	goto k
rl:
	aJy = m.Env.PyObject_SetItem(m, b, RD, dU)
	a = m.M
	RE = aJy
	goto rm
rn:
	RF = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < RF {
		goto iF
	}
	RG = RF + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = RG
	if RG != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
iF:
	ut = 766
	ba = m.Env.PyDict_New(m)
	a = m.M
	if ba == 0 {
		U = ut
		goto i
	}
	RH = m.G1
	aJz = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[174])))
	aJA = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[113])))
	aJB = m.Env.PyDict_SetItem(m, ba, aJz, aJA)
	a = m.M
	if aJB < 0 {
		goto Y
	}
	RI = m.G1
	aJC = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[275])))
	aJD = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[181])))
	aJE = m.Env.PyDict_SetItem(m, ba, aJC, aJD)
	a = m.M
	if aJE < 0 {
		goto Y
	}
	RJ = m.G1
	aJF = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[419])))
	aJG = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[181])))
	aJH = m.Env.PyDict_SetItem(m, ba, aJF, aJG)
	a = m.M
	if aJH < 0 {
		goto Y
	}
	RK = m.G1
	aJI = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[88])))
	aJJ = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[89])))
	aJK = m.Env.PyDict_SetItem(m, ba, aJI, aJJ)
	a = m.M
	if aJK < 0 {
		goto Y
	}
	mR = m.G1
	aJL = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[420])))
	RL = 0
	aJM = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[82])))
	aJN = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[1])))
	aJO = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[421])))
	bY = Fn2377(m, mR+689184, 8, aJL, RL, aJM, aJN, aJO)
	a = m.M
	if bY == RL {
		goto Y
	}
	aJP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	aJQ = m.G1
	uu = *(*int32)(unsafe.Add(a, uint32(aJQ)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(bY)+64)) = uu
	RM = *(*int32)(unsafe.Add(a, uint32(uu)))
	if 1073741823 < RM {
		goto ro
	}
	*(*int32)(unsafe.Add(a, uint32(uu))) = RM + 1
ro:
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = ba
	mS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < mS {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = mS + 1
	if mS == 1073741823 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = mS
	if mS != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
cy:
	aJR = *(*int32)(unsafe.Add(a, uint32(d)))
	aJS = m.G9
	aJT = m.G1
	RN = *(*int32)(unsafe.Add(a, uint32(aJT)+uint32(_consts[423])))
	if aJR != aJS {
		goto rp
	}
	aJU = m.Env.PyDict_SetItem(m, b, RN, bY)
	a = m.M
	RO = aJU
rq:
	if 0 <= RO {
		goto rr
	}
	uv = 0
	F = b
	G = ut
	H = uv
	I = uv
	J = uv
	K = bY
	goto f
Y:
	nS = 0
	t = b
	u = ut
	v = nS
	w = nS
	x = nS
	y = ba
	z = nS
	A = nS
	goto d
rp:
	aJV = m.Env.PyObject_SetItem(m, b, RN, bY)
	a = m.M
	RO = aJV
	goto rq
rr:
	RP = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < RP {
		goto iG
	}
	RQ = RP + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = RQ
	if RQ != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
iG:
	qk = 773
	aJW = m.G1
	aJX = *(*int32)(unsafe.Add(a, uint32(aJW)+uint32(_consts[47])))
	it = Fn2371(m, aJX)
	a = m.M
	if it == 0 {
		bf = qk
		goto u
	}
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI != 0 {
		goto rs
	}
	RR = 0
	Yo = RR
	Yp = RR
rt:
	nR = 0
	f = b
	g = qk
	h = Yo
	i = Yp
	j = it
	k = nR
	l = nR
	n = nR
	o = nR
	p = nR
	goto b
rs:
	RS = m.G1
	aJY = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[174])))
	aJZ = *(*int32)(unsafe.Add(a, uint32(RS)+uint32(_consts[72])))
	aJ0 = m.Env.PyDict_SetItem(m, aI, aJY, aJZ)
	a = m.M
	if aJ0 < 0 {
		goto F
	}
	RT = m.G1
	aJ1 = *(*int32)(unsafe.Add(a, uint32(RT)+uint32(_consts[175])))
	aJ2 = *(*int32)(unsafe.Add(a, uint32(RT)+uint32(_consts[113])))
	aJ3 = m.Env.PyDict_SetItem(m, aI, aJ1, aJ2)
	a = m.M
	if aJ3 < 0 {
		goto F
	}
	RU = m.G1
	aJ4 = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[176])))
	aJ5 = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[177])))
	aJ6 = m.Env.PyDict_SetItem(m, aI, aJ4, aJ5)
	a = m.M
	if aJ6 < 0 {
		goto F
	}
	RV = m.G1
	aJ7 = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[178])))
	aJ8 = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[177])))
	aJ9 = m.Env.PyDict_SetItem(m, aI, aJ7, aJ8)
	a = m.M
	if aJ9 < 0 {
		goto F
	}
	RW = m.G1
	aKa = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[179])))
	aKb = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[177])))
	aKc = m.Env.PyDict_SetItem(m, aI, aKa, aKb)
	a = m.M
	if aKc < 0 {
		goto F
	}
	RX = m.G1
	aKd = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[88])))
	aKe = *(*int32)(unsafe.Add(a, uint32(RX)+uint32(_consts[119])))
	aKf = m.Env.PyDict_SetItem(m, aI, aKd, aKe)
	a = m.M
	if aKf < 0 {
		goto F
	}
	mT = m.G1
	aKg = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[424])))
	RY = 0
	aKh = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[82])))
	aKi = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[1])))
	aKj = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[425])))
	fc = Fn2377(m, mT+689200, 8, aKg, RY, aKh, aKi, aKj)
	a = m.M
	if fc == RY {
		goto F
	}
	aKk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fc)
	a = m.M
	aKl = m.G1
	uw = *(*int32)(unsafe.Add(a, uint32(aKl)+uint32(_consts[426])))
	*(*int32)(unsafe.Add(a, uint32(fc)+64)) = uw
	RZ = *(*int32)(unsafe.Add(a, uint32(uw)))
	if 1073741823 < RZ {
		goto ru
	}
	*(*int32)(unsafe.Add(a, uint32(uw))) = RZ + 1
ru:
	*(*int32)(unsafe.Add(a, uint32(fc)+76)) = aI
	mU = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < mU {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = mU + 1
	if mU == 1073741823 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = mU
	if mU != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
cz:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fc
	hh = Fn2378(m, it, c+52, -2147483647)
	a = m.M
	R0 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < R0 {
		goto iH
	}
	R1 = R0 + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = R1
	if R1 != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
iH:
	R2 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < R2 {
		goto iI
	}
	R3 = R2 + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = R3
	if R3 != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
iI:
	if hh == 0 {
		U = qk
		goto i
	}
	aKm = *(*int32)(unsafe.Add(a, uint32(d)))
	aKn = m.G9
	aKo = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(aKo)+uint32(_consts[427])))
	if aKm != aKn {
		goto rv
	}
	aKp = m.Env.PyDict_SetItem(m, b, R4, hh)
	a = m.M
	R5 = aKp
rw:
	if 0 <= R5 {
		goto rx
	}
	ux = 0
	F = b
	G = qk
	H = ux
	I = ux
	J = ux
	K = hh
	goto f
F:
	Yo = aI
	Yp = 0
	goto rt
rv:
	aKq = m.Env.PyObject_SetItem(m, b, R4, hh)
	a = m.M
	R5 = aKq
	goto rw
rx:
	R6 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < R6 {
		goto iJ
	}
	R7 = R6 + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = R7
	if R7 != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
iJ:
	mV = 783
	aKr = m.G1
	aKs = *(*int32)(unsafe.Add(a, uint32(aKr)+uint32(_consts[47])))
	hi = Fn2371(m, aKs)
	a = m.M
	if hi == 0 {
		bf = mV
		goto u
	}
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		R8 = 0
		ft = mV
		fu = R8
		fv = R8
		fw = hi
		goto z
	}
	R9 = m.G1
	aKt = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[174])))
	aKu = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[75])))
	aKv = m.Env.PyDict_SetItem(m, aJ, aKt, aKu)
	a = m.M
	if aKv < 0 {
		goto G
	}
	Sa = m.G1
	aKw = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[175])))
	aKx = *(*int32)(unsafe.Add(a, uint32(Sa)+uint32(_consts[113])))
	aKy = m.Env.PyDict_SetItem(m, aJ, aKw, aKx)
	a = m.M
	if aKy < 0 {
		goto G
	}
	Sb = m.G1
	aKz = *(*int32)(unsafe.Add(a, uint32(Sb)+uint32(_consts[176])))
	aKA = *(*int32)(unsafe.Add(a, uint32(Sb)+uint32(_consts[177])))
	aKB = m.Env.PyDict_SetItem(m, aJ, aKz, aKA)
	a = m.M
	if aKB < 0 {
		goto G
	}
	Sc = m.G1
	aKC = *(*int32)(unsafe.Add(a, uint32(Sc)+uint32(_consts[178])))
	aKD = *(*int32)(unsafe.Add(a, uint32(Sc)+uint32(_consts[177])))
	aKE = m.Env.PyDict_SetItem(m, aJ, aKC, aKD)
	a = m.M
	if aKE < 0 {
		goto G
	}
	Sd = m.G1
	aKF = *(*int32)(unsafe.Add(a, uint32(Sd)+uint32(_consts[179])))
	aKG = *(*int32)(unsafe.Add(a, uint32(Sd)+uint32(_consts[177])))
	aKH = m.Env.PyDict_SetItem(m, aJ, aKF, aKG)
	a = m.M
	if aKH < 0 {
		goto G
	}
	Se = m.G1
	aKI = *(*int32)(unsafe.Add(a, uint32(Se)+uint32(_consts[88])))
	aKJ = *(*int32)(unsafe.Add(a, uint32(Se)+uint32(_consts[141])))
	aKK = m.Env.PyDict_SetItem(m, aJ, aKI, aKJ)
	a = m.M
	if aKK < 0 {
		goto G
	}
	mW = m.G1
	aKL = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[424])))
	Sf = 0
	aKM = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[82])))
	aKN = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[1])))
	aKO = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[428])))
	fd = Fn2377(m, mW+689216, 8, aKL, Sf, aKM, aKN, aKO)
	a = m.M
	if fd == Sf {
		goto G
	}
	aKP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fd)
	a = m.M
	aKQ = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(aKQ)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(fd)+64)) = uy
	Sg = *(*int32)(unsafe.Add(a, uint32(uy)))
	if 1073741823 < Sg {
		goto ry
	}
	*(*int32)(unsafe.Add(a, uint32(uy))) = Sg + 1
ry:
	*(*int32)(unsafe.Add(a, uint32(fd)+76)) = aJ
	mX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < mX {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mX + 1
	if mX == 1073741823 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = mX
	if mX != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fd
	hj = Fn2378(m, hi, c+52, -2147483647)
	a = m.M
	Sh = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < Sh {
		goto iK
	}
	Si = Sh + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = Si
	if Si != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
iK:
	Sj = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < Sj {
		goto iL
	}
	Sk = Sj + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = Sk
	if Sk != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
iL:
	if hj == 0 {
		U = mV
		goto i
	}
	aKR = *(*int32)(unsafe.Add(a, uint32(d)))
	aKS = m.G9
	aKT = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(aKT)+uint32(_consts[427])))
	if aKR != aKS {
		goto rz
	}
	aKU = m.Env.PyDict_SetItem(m, b, Sl, hj)
	a = m.M
	Sm = aKU
rA:
	if 0 <= Sm {
		goto rB
	}
	uz = 0
	F = b
	G = mV
	H = uz
	I = uz
	J = uz
	K = hj
	goto f
G:
	qs = 0
	t = b
	u = mV
	v = qs
	w = qs
	x = qs
	y = aJ
	z = hi
	A = qs
	goto d
rz:
	aKV = m.Env.PyObject_SetItem(m, b, Sl, hj)
	a = m.M
	Sm = aKV
	goto rA
rB:
	Sn = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < Sn {
		goto iM
	}
	So = Sn + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = So
	if So != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
iM:
	uA = 793
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		U = uA
		goto i
	}
	Sp = m.G1
	aKW = *(*int32)(unsafe.Add(a, uint32(Sp)+uint32(_consts[174])))
	aKX = *(*int32)(unsafe.Add(a, uint32(Sp)+uint32(_consts[94])))
	aKY = m.Env.PyDict_SetItem(m, aK, aKW, aKX)
	a = m.M
	if aKY < 0 {
		goto H
	}
	Sq = m.G1
	aKZ = *(*int32)(unsafe.Add(a, uint32(Sq)+uint32(_consts[175])))
	aK0 = *(*int32)(unsafe.Add(a, uint32(Sq)+uint32(_consts[113])))
	aK1 = m.Env.PyDict_SetItem(m, aK, aKZ, aK0)
	a = m.M
	if aK1 < 0 {
		goto H
	}
	Sr = m.G1
	aK2 = *(*int32)(unsafe.Add(a, uint32(Sr)+uint32(_consts[176])))
	aK3 = *(*int32)(unsafe.Add(a, uint32(Sr)+uint32(_consts[177])))
	aK4 = m.Env.PyDict_SetItem(m, aK, aK2, aK3)
	a = m.M
	if aK4 < 0 {
		goto H
	}
	Ss = m.G1
	aK5 = *(*int32)(unsafe.Add(a, uint32(Ss)+uint32(_consts[178])))
	aK6 = *(*int32)(unsafe.Add(a, uint32(Ss)+uint32(_consts[177])))
	aK7 = m.Env.PyDict_SetItem(m, aK, aK5, aK6)
	a = m.M
	if aK7 < 0 {
		goto H
	}
	St = m.G1
	aK8 = *(*int32)(unsafe.Add(a, uint32(St)+uint32(_consts[179])))
	aK9 = *(*int32)(unsafe.Add(a, uint32(St)+uint32(_consts[177])))
	aLa = m.Env.PyDict_SetItem(m, aK, aK8, aK9)
	a = m.M
	if aLa < 0 {
		goto H
	}
	Su = m.G1
	aLb = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[88])))
	aLc = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[189])))
	aLd = m.Env.PyDict_SetItem(m, aK, aLb, aLc)
	a = m.M
	if aLd < 0 {
		goto H
	}
	mY = m.G1
	aLe = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[424])))
	Sv = 0
	aLf = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[82])))
	aLg = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[1])))
	aLh = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[430])))
	bZ = Fn2377(m, mY+689232, 8, aLe, Sv, aLf, aLg, aLh)
	a = m.M
	if bZ == Sv {
		goto H
	}
	aLi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	aLj = m.G1
	uB = *(*int32)(unsafe.Add(a, uint32(aLj)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(bZ)+64)) = uB
	Sw = *(*int32)(unsafe.Add(a, uint32(uB)))
	if 1073741823 < Sw {
		goto rC
	}
	*(*int32)(unsafe.Add(a, uint32(uB))) = Sw + 1
rC:
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = aK
	mZ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < mZ {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = mZ + 1
	if mZ == 1073741823 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = mZ
	if mZ != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
cB:
	aLk = *(*int32)(unsafe.Add(a, uint32(d)))
	aLl = m.G9
	aLm = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(aLm)+uint32(_consts[427])))
	if aLk != aLl {
		goto rD
	}
	aLn = m.Env.PyDict_SetItem(m, b, Sx, bZ)
	a = m.M
	Sy = aLn
rE:
	if 0 <= Sy {
		goto rF
	}
	Sz = 0
	P = b
	Q = uA
	R = Sz
	S = Sz
	T = bZ
	goto h
H:
	vH = 0
	X = uA
	Y = vH
	Z = vH
	aa = vH
	ab = aK
	goto k
rD:
	aLo = m.Env.PyObject_SetItem(m, b, Sx, bZ)
	a = m.M
	Sy = aLo
	goto rE
rF:
	SA = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < SA {
		goto iN
	}
	SB = SA + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = SB
	if SB != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
iN:
	uC = 812
	aLp = m.G1
	aLq = *(*int32)(unsafe.Add(a, uint32(aLp)+uint32(_consts[29])))
	fe = Fn2371(m, aLq)
	a = m.M
	if fe == 0 {
		bf = uC
		goto u
	}
	aLr = m.G1
	SC = *(*int32)(unsafe.Add(a, uint32(aLr)+uint32(_consts[63])))
	aLs = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	SD = *(*int32)(unsafe.Add(a, uint32(aLs)+72))
	if SD == 0 {
		goto rG
	}
	aLt = m.T0[SD].(func(*base.Module, int32, int32) int32)(m, fe, SC)
	a = m.M
	hk = aLt
rH:
	if hk != 0 {
		goto rI
	}
	SE = 0
	ft = uC
	fu = SE
	fv = SE
	fw = fe
	goto z
rG:
	aLu = m.Env.PyObject_GetAttr(m, fe, SC)
	a = m.M
	hk = aLu
	goto rH
rI:
	SF = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < SF {
		goto iO
	}
	SG = SF + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = SG
	if SG != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
iO:
	aLv = m.G1
	aLw = *(*int32)(unsafe.Add(a, uint32(aLv)+uint32(_consts[300])))
	aLx = m.Env.PyObject_RichCompare(m, hk, aLw, int32(5))
	a = m.M
	SH = Fn2372(m, aLx)
	a = m.M
	if !(0 <= SH) {
		uD = 0
		F = b
		G = uC
		H = uD
		I = uD
		J = uD
		K = hk
		goto f
	}
	SI = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < SI {
		goto iP
	}
	SJ = SI + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = SJ
	if SJ != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
iP:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if SH == 0 {
		goto rJ
	}
	ql = 814
	if ao == 0 {
		U = ql
		goto i
	}
	aLy = m.G1
	aLz = *(*int32)(unsafe.Add(a, uint32(aLy)+uint32(_consts[321])))
	aLA = m.G31
	aLB = m.Env.PyDict_SetItem(m, ao, aLz, aLA)
	a = m.M
	if aLB < 0 {
		goto iQ
	}
	b0 = m.Env.PyDict_New(m)
	a = m.M
	if b0 == 0 {
		goto iQ
	}
	SK = m.G1
	aLC = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[321])))
	aLD = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[181])))
	aLE = m.Env.PyDict_SetItem(m, b0, aLC, aLD)
	a = m.M
	if aLE < 0 {
		goto cC
	}
	SL = m.G1
	aLF = *(*int32)(unsafe.Add(a, uint32(SL)+uint32(_consts[88])))
	aLG = *(*int32)(unsafe.Add(a, uint32(SL)+uint32(_consts[94])))
	aLH = m.Env.PyDict_SetItem(m, b0, aLF, aLG)
	a = m.M
	if aLH < 0 {
		goto cC
	}
	m0 = m.G1
	aLI = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[432])))
	SM = 0
	aLJ = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[82])))
	aLK = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[1])))
	aLL = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[433])))
	b1 = Fn2377(m, m0+689248, 8, aLI, SM, aLJ, aLK, aLL)
	a = m.M
	if b1 == SM {
		goto cC
	}
	aLM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+68)) = ao
	SN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < SN {
		goto rK
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = SN + 1
rK:
	*(*int32)(unsafe.Add(a, uint32(b1)+76)) = b0
	SO = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < SO {
		goto rL
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = SO + 1
rL:
	SP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < SP {
		goto iR
	}
	SQ = SP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = SQ
	if SQ != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
iR:
	SR = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < SR {
		goto iS
	}
	SS = SR + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = SS
	if SS != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
iS:
	aLN = *(*int32)(unsafe.Add(a, uint32(d)))
	aLO = m.G9
	aLP = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(aLP)+uint32(_consts[434])))
	if aLN != aLO {
		goto rM
	}
	aLQ = m.Env.PyDict_SetItem(m, b, ST, b1)
	a = m.M
	SU = aLQ
rN:
	if 0 <= SU {
		goto rO
	}
	B = b
	C = ql
	D = b1
	E = 0
	goto e
iQ:
	vG = 0
	X = ql
	Y = vG
	Z = vG
	aa = vG
	ab = ao
	goto k
cC:
	Yn = 0
	X = ql
	Y = Yn
	Z = Yn
	aa = b0
	ab = ao
	goto k
iT:
	fq = uE
	fr = ao
	fs = 0
	goto A
Z:
	uF = 828
	ff = m.Env.PyDict_New(m)
	a = m.M
	if ff == 0 {
		U = uF
		goto i
	}
	S5 = m.G1
	aL5 = *(*int32)(unsafe.Add(a, uint32(S5)+uint32(_consts[88])))
	aL6 = *(*int32)(unsafe.Add(a, uint32(S5)+uint32(_consts[120])))
	aL7 = m.Env.PyDict_SetItem(m, ff, aL5, aL6)
	a = m.M
	if aL7 < 0 {
		goto iU
	}
	m3 = m.G1
	aL8 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[435])))
	S6 = 0
	aL9 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[82])))
	aMa = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[1])))
	aMb = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[436])))
	dW = Fn2377(m, m3+689280, 8, aL8, S6, aL9, aMa, aMb)
	a = m.M
	if dW == S6 {
		goto iU
	}
	aMc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+76)) = ff
	m4 = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < m4 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = m4 + 1
	if m4 == 1073741823 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(ff))) = m4
	if m4 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
cD:
	aMd = *(*int32)(unsafe.Add(a, uint32(d)))
	aMe = m.G9
	aMf = m.G1
	S7 = *(*int32)(unsafe.Add(a, uint32(aMf)+uint32(_consts[437])))
	if aMd != aMe {
		goto rP
	}
	aMg = m.Env.PyDict_SetItem(m, b, S7, dW)
	a = m.M
	S8 = aMg
rQ:
	if 0 <= S8 {
		goto rR
	}
	B = b
	C = uF
	D = dW
	E = 0
	goto e
iV:
	m.Env.X_Py_Dealloc(m, S4)
	a = m.M
	goto Z
rJ:
	uE = 823
	if ao == 0 {
		U = uE
		goto i
	}
	SX = m.G1
	aLS = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[88])))
	aLT = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[94])))
	aLU = m.Env.PyDict_SetItem(m, ao, aLS, aLT)
	a = m.M
	if aLU < 0 {
		goto iT
	}
	m1 = m.G1
	aLV = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[432])))
	SY = 0
	aLW = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[82])))
	aLX = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[1])))
	aLY = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[438])))
	dV = Fn2377(m, m1+689264, 8, aLV, SY, aLW, aLX, aLY)
	a = m.M
	if dV == SY {
		goto iT
	}
	aLZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dV)+76)) = ao
	m2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < m2 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = m2 + 1
	if m2 == 1073741823 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = m2
	if m2 != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cE:
	aL0 = *(*int32)(unsafe.Add(a, uint32(d)))
	aL1 = m.G9
	aL2 = m.G1
	SZ = *(*int32)(unsafe.Add(a, uint32(aL2)+uint32(_consts[434])))
	if aL0 != aL1 {
		goto rS
	}
	aL3 = m.Env.PyDict_SetItem(m, b, SZ, dV)
	a = m.M
	S0 = aL3
rT:
	if 0 <= S0 {
		goto rU
	}
	S1 = 0
	P = b
	Q = uE
	R = S1
	S = S1
	T = dV
	goto h
rM:
	aLR = m.Env.PyObject_SetItem(m, b, ST, b1)
	a = m.M
	SU = aLR
	goto rN
rO:
	SV = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < SV {
		goto Z
	}
	SW = SV + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = SW
	if SW == 0 {
		S4 = b1
		goto iV
	}
	goto Z
rS:
	aL4 = m.Env.PyObject_SetItem(m, b, SZ, dV)
	a = m.M
	S0 = aL4
	goto rT
rU:
	S2 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < S2 {
		goto Z
	}
	S3 = S2 + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = S3
	if S3 != 0 {
		goto Z
	}
	S4 = dV
	goto iV
iU:
	Ym = 0
	ft = uF
	fu = Ym
	fv = Ym
	fw = ff
	goto z
rP:
	aMh = m.Env.PyObject_SetItem(m, b, S7, dW)
	a = m.M
	S8 = aMh
	goto rQ
rR:
	S9 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < S9 {
		goto iW
	}
	Ta = S9 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = Ta
	if Ta != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
iW:
	uG = 831
	aMi = m.G1
	aMj = *(*int32)(unsafe.Add(a, uint32(aMi)+uint32(_consts[29])))
	fg = Fn2371(m, aMj)
	a = m.M
	if fg == 0 {
		bf = uG
		goto u
	}
	aMk = m.G1
	Tb = *(*int32)(unsafe.Add(a, uint32(aMk)+uint32(_consts[63])))
	aMl = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	Tc = *(*int32)(unsafe.Add(a, uint32(aMl)+72))
	if Tc == 0 {
		goto rV
	}
	aMm = m.T0[Tc].(func(*base.Module, int32, int32) int32)(m, fg, Tb)
	a = m.M
	hl = aMm
rW:
	if hl != 0 {
		goto rX
	}
	fq = uG
	fr = fg
	fs = 0
	goto A
rV:
	aMn = m.Env.PyObject_GetAttr(m, fg, Tb)
	a = m.M
	hl = aMn
	goto rW
rX:
	Td = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < Td {
		goto iX
	}
	Te = Td + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = Te
	if Te != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
iX:
	aMo = m.G1
	aMp = *(*int32)(unsafe.Add(a, uint32(aMo)+uint32(_consts[300])))
	aMq = m.Env.PyObject_RichCompare(m, hl, aMp, int32(5))
	a = m.M
	Tf = Fn2372(m, aMq)
	a = m.M
	if !(0 <= Tf) {
		Tg = 0
		P = b
		Q = uG
		R = Tg
		S = Tg
		T = hl
		goto h
	}
	Th = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < Th {
		goto iY
	}
	Ti = Th + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = Ti
	if Ti != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
iY:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if Tf == 0 {
		goto rY
	}
	uH = 833
	if ag == 0 {
		ac = uH
		goto m
	}
	Tj = m.G1
	aMr = *(*int32)(unsafe.Add(a, uint32(Tj)+uint32(_consts[176])))
	aMs = *(*int32)(unsafe.Add(a, uint32(Tj)+uint32(_consts[177])))
	aMt = m.Env.PyDict_SetItem(m, ag, aMr, aMs)
	a = m.M
	if aMt < 0 {
		goto aa
	}
	Tk = m.G1
	aMu = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[178])))
	aMv = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[177])))
	aMw = m.Env.PyDict_SetItem(m, ag, aMu, aMv)
	a = m.M
	if aMw < 0 {
		goto aa
	}
	Tl = m.G1
	aMx = *(*int32)(unsafe.Add(a, uint32(Tl)+uint32(_consts[179])))
	aMy = *(*int32)(unsafe.Add(a, uint32(Tl)+uint32(_consts[177])))
	aMz = m.Env.PyDict_SetItem(m, ag, aMx, aMy)
	a = m.M
	if aMz < 0 {
		goto aa
	}
	Tm = m.G1
	aMA = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[88])))
	aMB = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[94])))
	aMC = m.Env.PyDict_SetItem(m, ag, aMA, aMB)
	a = m.M
	if aMC < 0 {
		goto aa
	}
	m5 = m.G1
	aMD = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[439])))
	Tn = 0
	aME = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[82])))
	aMF = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[1])))
	aMG = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[440])))
	b2 = Fn2377(m, m5+689296, 8, aMD, Tn, aME, aMF, aMG)
	a = m.M
	if b2 == Tn {
		goto aa
	}
	aMH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	aMI = m.G1
	uI = *(*int32)(unsafe.Add(a, uint32(aMI)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(b2)+64)) = uI
	To = *(*int32)(unsafe.Add(a, uint32(uI)))
	if 1073741823 < To {
		goto rZ
	}
	*(*int32)(unsafe.Add(a, uint32(uI))) = To + 1
rZ:
	*(*int32)(unsafe.Add(a, uint32(b2)+76)) = ag
	m6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < m6 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = m6 + 1
	if m6 == 1073741823 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = m6
	if m6 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cF:
	aMJ = *(*int32)(unsafe.Add(a, uint32(d)))
	aMK = m.G9
	aML = m.G1
	Tp = *(*int32)(unsafe.Add(a, uint32(aML)+uint32(_consts[442])))
	if aMJ != aMK {
		goto r0
	}
	aMM = m.Env.PyDict_SetItem(m, b, Tp, b2)
	a = m.M
	Tq = aMM
r1:
	if 0 <= Tq {
		goto r2
	}
	B = b
	C = uH
	D = b2
	E = 0
	goto e
m:
	iv = 0
	t = b
	u = ac
	v = iv
	w = iv
	x = iv
	y = iv
	z = iv
	A = iv
	goto d
aa:
	Yl = 0
	ft = uH
	fu = Yl
	fv = Yl
	fw = ag
	goto z
aG:
	fq = uJ
	fr = ag
	fs = 0
	goto A
ab:
	uL = 856
	aM8 = m.G1
	aM9 = *(*int32)(unsafe.Add(a, uint32(aM8)+uint32(_consts[29])))
	fh = Fn2371(m, aM9)
	a = m.M
	if fh == 0 {
		bf = uL
		goto u
	}
	aNa = m.G1
	TE = *(*int32)(unsafe.Add(a, uint32(aNa)+uint32(_consts[63])))
	aNb = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	TF = *(*int32)(unsafe.Add(a, uint32(aNb)+72))
	if TF == 0 {
		goto r3
	}
	aNc = m.T0[TF].(func(*base.Module, int32, int32) int32)(m, fh, TE)
	a = m.M
	hm = aNc
r4:
	if hm != 0 {
		goto r5
	}
	TG = 0
	ft = uL
	fu = TG
	fv = TG
	fw = fh
	goto z
iZ:
	m.Env.X_Py_Dealloc(m, TD)
	a = m.M
	goto ab
rY:
	uJ = 849
	if ag == 0 {
		ac = uJ
		goto m
	}
	Tt = m.G1
	aMO = *(*int32)(unsafe.Add(a, uint32(Tt)+uint32(_consts[176])))
	aMP = *(*int32)(unsafe.Add(a, uint32(Tt)+uint32(_consts[177])))
	aMQ = m.Env.PyDict_SetItem(m, ag, aMO, aMP)
	a = m.M
	if aMQ < 0 {
		goto aG
	}
	Tu = m.G1
	aMR = *(*int32)(unsafe.Add(a, uint32(Tu)+uint32(_consts[178])))
	aMS = *(*int32)(unsafe.Add(a, uint32(Tu)+uint32(_consts[177])))
	aMT = m.Env.PyDict_SetItem(m, ag, aMR, aMS)
	a = m.M
	if aMT < 0 {
		goto aG
	}
	Tv = m.G1
	aMU = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[88])))
	aMV = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[94])))
	aMW = m.Env.PyDict_SetItem(m, ag, aMU, aMV)
	a = m.M
	if aMW < 0 {
		goto aG
	}
	m7 = m.G1
	aMX = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[439])))
	Tw = 0
	aMY = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[82])))
	aMZ = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[1])))
	aM0 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[443])))
	b3 = Fn2377(m, m7+689312, 8, aMX, Tw, aMY, aMZ, aM0)
	a = m.M
	if b3 == Tw {
		goto aG
	}
	aM1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	aM2 = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(aM2)+uint32(_consts[444])))
	*(*int32)(unsafe.Add(a, uint32(b3)+64)) = uK
	Tx = *(*int32)(unsafe.Add(a, uint32(uK)))
	if 1073741823 < Tx {
		goto r6
	}
	*(*int32)(unsafe.Add(a, uint32(uK))) = Tx + 1
r6:
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = ag
	m8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < m8 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = m8 + 1
	if m8 == 1073741823 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = m8
	if m8 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cG:
	aM3 = *(*int32)(unsafe.Add(a, uint32(d)))
	aM4 = m.G9
	aM5 = m.G1
	Ty = *(*int32)(unsafe.Add(a, uint32(aM5)+uint32(_consts[442])))
	if aM3 != aM4 {
		goto r7
	}
	aM6 = m.Env.PyDict_SetItem(m, b, Ty, b3)
	a = m.M
	Tz = aM6
r8:
	if 0 <= Tz {
		goto r9
	}
	TA = 0
	P = b
	Q = uJ
	R = TA
	S = TA
	T = b3
	goto h
r0:
	aMN = m.Env.PyObject_SetItem(m, b, Tp, b2)
	a = m.M
	Tq = aMN
	goto r1
r2:
	Tr = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < Tr {
		goto ab
	}
	Ts = Tr + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = Ts
	if Ts == 0 {
		TD = b2
		goto iZ
	}
	goto ab
r7:
	aM7 = m.Env.PyObject_SetItem(m, b, Ty, b3)
	a = m.M
	Tz = aM7
	goto r8
r9:
	TB = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < TB {
		goto ab
	}
	TC = TB + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = TC
	if TC != 0 {
		goto ab
	}
	TD = b3
	goto iZ
r3:
	aNd = m.Env.PyObject_GetAttr(m, fh, TE)
	a = m.M
	hm = aNd
	goto r4
r5:
	TH = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < TH {
		goto i0
	}
	TI = TH + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = TI
	if TI != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
i0:
	aNe = m.G1
	aNf = *(*int32)(unsafe.Add(a, uint32(aNe)+uint32(_consts[344])))
	aNg = m.Env.PyObject_RichCompare(m, hm, aNf, int32(5))
	a = m.M
	TJ = Fn2372(m, aNg)
	a = m.M
	if !(0 <= TJ) {
		B = b
		C = uL
		D = hm
		E = 0
		goto e
	}
	TK = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < TK {
		goto i1
	}
	TL = TK + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = TL
	if TL != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
i1:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if TJ == 0 {
		goto sa
	}
	qm = 858
	if aj == 0 {
		ac = qm
		goto m
	}
	aNh = m.G1
	aNi = *(*int32)(unsafe.Add(a, uint32(aNh)+uint32(_consts[445])))
	aNj = m.G30
	aNk = m.Env.PyDict_SetItem(m, aj, aNi, aNj)
	a = m.M
	if aNk < 0 {
		goto i2
	}
	bb = m.Env.PyDict_New(m)
	a = m.M
	if bb == 0 {
		goto i2
	}
	TM = m.G1
	aNl = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[445])))
	aNm = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[181])))
	aNn = m.Env.PyDict_SetItem(m, bb, aNl, aNm)
	a = m.M
	if aNn < 0 {
		goto aH
	}
	TN = m.G1
	aNo = *(*int32)(unsafe.Add(a, uint32(TN)+uint32(_consts[234])))
	aNp = *(*int32)(unsafe.Add(a, uint32(TN)+uint32(_consts[212])))
	aNq = m.Env.PyDict_SetItem(m, bb, aNo, aNp)
	a = m.M
	if aNq < 0 {
		goto aH
	}
	TO = m.G1
	aNr = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[88])))
	aNs = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[65])))
	aNt = m.Env.PyDict_SetItem(m, bb, aNr, aNs)
	a = m.M
	if aNt < 0 {
		goto aH
	}
	m9 = m.G1
	uM = 0
	aNu = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[446])))
	aNv = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[82])))
	aNw = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[1])))
	aNx = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[447])))
	b4 = Fn2377(m, m9+689328, uM, aNu, uM, aNv, aNw, aNx)
	a = m.M
	if b4 == uM {
		goto aH
	}
	aNy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+68)) = aj
	TP = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < TP {
		goto sb
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = TP + 1
sb:
	*(*int32)(unsafe.Add(a, uint32(b4)+76)) = bb
	TQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < TQ {
		goto sc
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = TQ + 1
sc:
	TR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < TR {
		goto i3
	}
	TS = TR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = TS
	if TS != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i3:
	TT = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < TT {
		goto i4
	}
	TU = TT + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = TU
	if TU != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
i4:
	aNz = *(*int32)(unsafe.Add(a, uint32(d)))
	aNA = m.G9
	aNB = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(aNB)+uint32(_consts[448])))
	if aNz != aNA {
		goto sd
	}
	aNC = m.Env.PyDict_SetItem(m, b, TV, b4)
	a = m.M
	TW = aNC
se:
	if 0 <= TW {
		goto sf
	}
	uN = 0
	F = b
	G = qm
	H = uN
	I = uN
	J = uN
	K = b4
	goto f
i2:
	fq = qm
	fr = aj
	fs = 0
	goto A
aH:
	ft = qm
	fu = aj
	fv = 0
	fw = bb
	goto z
cH:
	vF = 0
	X = uO
	Y = vF
	Z = vF
	aa = vF
	ab = aj
	goto k
ac:
	uQ = 872
	fi = m.Env.PyDict_New(m)
	a = m.M
	if fi == 0 {
		ac = uQ
		goto m
	}
	T8 = m.G1
	aNU = *(*int32)(unsafe.Add(a, uint32(T8)+uint32(_consts[88])))
	aNV = *(*int32)(unsafe.Add(a, uint32(T8)+uint32(_consts[65])))
	aNW = m.Env.PyDict_SetItem(m, fi, aNU, aNV)
	a = m.M
	if aNW < 0 {
		goto i5
	}
	nc = m.G1
	aNX = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[449])))
	T9 = 0
	aNY = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[82])))
	aNZ = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[1])))
	aN0 = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[450])))
	dY = Fn2377(m, nc+689360, 8, aNX, T9, aNY, aNZ, aN0)
	a = m.M
	if dY == T9 {
		goto i5
	}
	aN1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+76)) = fi
	nd = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < nd {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = nd + 1
	if nd == 1073741823 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(fi))) = nd
	if nd != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
cI:
	aN2 = *(*int32)(unsafe.Add(a, uint32(d)))
	aN3 = m.G9
	aN4 = m.G1
	Ua = *(*int32)(unsafe.Add(a, uint32(aN4)+uint32(_consts[451])))
	if aN2 != aN3 {
		goto sg
	}
	aN5 = m.Env.PyDict_SetItem(m, b, Ua, dY)
	a = m.M
	Ub = aN5
sh:
	if 0 <= Ub {
		goto si
	}
	uR = 0
	F = b
	G = uQ
	H = uR
	I = uR
	J = uR
	K = dY
	goto f
i6:
	m.Env.X_Py_Dealloc(m, T7)
	a = m.M
	goto ac
sa:
	uO = 869
	if aj == 0 {
		ac = uO
		goto m
	}
	TZ = m.G1
	aNE = *(*int32)(unsafe.Add(a, uint32(TZ)+uint32(_consts[234])))
	aNF = *(*int32)(unsafe.Add(a, uint32(TZ)+uint32(_consts[212])))
	aNG = m.Env.PyDict_SetItem(m, aj, aNE, aNF)
	a = m.M
	if aNG < 0 {
		goto cH
	}
	T1 = m.G1
	aNH = *(*int32)(unsafe.Add(a, uint32(T1)+uint32(_consts[88])))
	aNI = *(*int32)(unsafe.Add(a, uint32(T1)+uint32(_consts[65])))
	aNJ = m.Env.PyDict_SetItem(m, aj, aNH, aNI)
	a = m.M
	if aNJ < 0 {
		goto cH
	}
	na = m.G1
	uP = 0
	aNK = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[446])))
	aNL = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[82])))
	aNM = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[1])))
	aNN = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[452])))
	dX = Fn2377(m, na+689344, uP, aNK, uP, aNL, aNM, aNN)
	a = m.M
	if dX == uP {
		goto cH
	}
	aNO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dX)+76)) = aj
	nb = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < nb {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = nb + 1
	if nb == 1073741823 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = nb
	if nb != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
cJ:
	aNP = *(*int32)(unsafe.Add(a, uint32(d)))
	aNQ = m.G9
	aNR = m.G1
	T2 = *(*int32)(unsafe.Add(a, uint32(aNR)+uint32(_consts[448])))
	if aNP != aNQ {
		goto sj
	}
	aNS = m.Env.PyDict_SetItem(m, b, T2, dX)
	a = m.M
	T3 = aNS
sk:
	if 0 <= T3 {
		goto sl
	}
	T4 = 0
	P = b
	Q = uO
	R = T4
	S = T4
	T = dX
	goto h
sd:
	aND = m.Env.PyObject_SetItem(m, b, TV, b4)
	a = m.M
	TW = aND
	goto se
sf:
	TX = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < TX {
		goto ac
	}
	TY = TX + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = TY
	if TY == 0 {
		T7 = b4
		goto i6
	}
	goto ac
sj:
	aNT = m.Env.PyObject_SetItem(m, b, T2, dX)
	a = m.M
	T3 = aNT
	goto sk
sl:
	T5 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < T5 {
		goto ac
	}
	T6 = T5 + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = T6
	if T6 != 0 {
		goto ac
	}
	T7 = dX
	goto i6
i5:
	Yk = 0
	ft = uQ
	fu = Yk
	fv = Yk
	fw = fi
	goto z
sg:
	aN6 = m.Env.PyObject_SetItem(m, b, Ua, dY)
	a = m.M
	Ub = aN6
	goto sh
si:
	Uc = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < Uc {
		goto i7
	}
	Ud = Uc + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = Ud
	if Ud != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
i7:
	qn = 878
	b5 = m.Env.PyDict_New(m)
	a = m.M
	if b5 == 0 {
		ac = qn
		goto m
	}
	Ue = m.G1
	aN7 = *(*int32)(unsafe.Add(a, uint32(Ue)+uint32(_consts[323])))
	aN8 = *(*int32)(unsafe.Add(a, uint32(Ue)+uint32(_consts[453])))
	aN9 = m.Env.PyDict_SetItem(m, b5, aN7, aN8)
	a = m.M
	if !(0 <= aN9) {
		uS = 0
		X = qn
		Y = uS
		Z = uS
		aa = uS
		ab = b5
		goto k
	}
	Uf = m.G1
	aOa = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[88])))
	aOb = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[65])))
	aOc = m.Env.PyDict_SetItem(m, b5, aOa, aOb)
	a = m.M
	if aOc < 0 {
		goto i8
	}
	ne = m.G1
	aOd = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[454])))
	Ug = 0
	aOe = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[82])))
	aOf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[1])))
	aOg = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[455])))
	dZ = Fn2377(m, ne+689376, 8, aOd, Ug, aOe, aOf, aOg)
	a = m.M
	if dZ == Ug {
		goto i8
	}
	aOh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dZ)+76)) = b5
	nf = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < nf {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = nf + 1
	if nf == 1073741823 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = nf
	if nf != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
cK:
	aOi = *(*int32)(unsafe.Add(a, uint32(d)))
	aOj = m.G9
	aOk = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(aOk)+uint32(_consts[456])))
	if aOi != aOj {
		goto sm
	}
	aOl = m.Env.PyDict_SetItem(m, b, Uh, dZ)
	a = m.M
	Ui = aOl
sn:
	if 0 <= Ui {
		goto so
	}
	Uj = 0
	P = b
	Q = qn
	R = Uj
	S = Uj
	T = dZ
	goto h
i8:
	vE = 0
	F = b
	G = qn
	H = vE
	I = vE
	J = vE
	K = b5
	goto f
sm:
	aOm = m.Env.PyObject_SetItem(m, b, Uh, dZ)
	a = m.M
	Ui = aOm
	goto sn
so:
	Uk = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < Uk {
		goto i9
	}
	Ul = Uk + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = Ul
	if Ul != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
i9:
	uT = 885
	d0 = m.Env.PyDict_New(m)
	a = m.M
	if d0 == 0 {
		ac = uT
		goto m
	}
	Um = m.G1
	aOn = *(*int32)(unsafe.Add(a, uint32(Um)+uint32(_consts[323])))
	aOo = *(*int32)(unsafe.Add(a, uint32(Um)+uint32(_consts[453])))
	aOp = m.Env.PyDict_SetItem(m, d0, aOn, aOo)
	a = m.M
	if aOp < 0 {
		goto cL
	}
	Un = m.G1
	aOq = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[88])))
	aOr = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[65])))
	aOs = m.Env.PyDict_SetItem(m, d0, aOq, aOr)
	a = m.M
	if aOs < 0 {
		goto cL
	}
	ng = m.G1
	aOt = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[457])))
	Uo = 0
	aOu = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[82])))
	aOv = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[1])))
	aOw = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[458])))
	d1 = Fn2377(m, ng+689392, 8, aOt, Uo, aOu, aOv, aOw)
	a = m.M
	if d1 == Uo {
		goto cL
	}
	aOx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+76)) = d0
	nh = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < nh {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = nh + 1
	if nh == 1073741823 {
		goto cM
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = nh
	if nh != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
cM:
	aOy = *(*int32)(unsafe.Add(a, uint32(d)))
	aOz = m.G9
	aOA = m.G1
	Up = *(*int32)(unsafe.Add(a, uint32(aOA)+uint32(_consts[459])))
	if aOy != aOz {
		goto sp
	}
	aOB = m.Env.PyDict_SetItem(m, b, Up, d1)
	a = m.M
	Uq = aOB
sq:
	if 0 <= Uq {
		goto sr
	}
	uU = 0
	F = b
	G = uT
	H = uU
	I = uU
	J = uU
	K = d1
	goto f
cL:
	Yj = 0
	P = b
	Q = uT
	R = Yj
	S = Yj
	T = d0
	goto h
sp:
	aOC = m.Env.PyObject_SetItem(m, b, Up, d1)
	a = m.M
	Uq = aOC
	goto sq
sr:
	Ur = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < Ur {
		goto ja
	}
	Us = Ur + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = Us
	if Us != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
ja:
	uV = 892
	d2 = m.Env.PyDict_New(m)
	a = m.M
	if d2 == 0 {
		ac = uV
		goto m
	}
	Ut = m.G1
	aOD = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[460])))
	aOE = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[181])))
	aOF = m.Env.PyDict_SetItem(m, d2, aOD, aOE)
	a = m.M
	if aOF < 0 {
		goto cN
	}
	Uu = m.G1
	aOG = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[88])))
	aOH = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[65])))
	aOI = m.Env.PyDict_SetItem(m, d2, aOG, aOH)
	a = m.M
	if aOI < 0 {
		goto cN
	}
	ni = m.G1
	aOJ = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[461])))
	Uv = 0
	aOK = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[82])))
	aOL = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[1])))
	aOM = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[462])))
	b6 = Fn2377(m, ni+689408, 8, aOJ, Uv, aOK, aOL, aOM)
	a = m.M
	if b6 == Uv {
		goto cN
	}
	aON = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b6)
	a = m.M
	aOO = m.G1
	uW = *(*int32)(unsafe.Add(a, uint32(aOO)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b6)+64)) = uW
	Uw = *(*int32)(unsafe.Add(a, uint32(uW)))
	if 1073741823 < Uw {
		goto ss
	}
	*(*int32)(unsafe.Add(a, uint32(uW))) = Uw + 1
ss:
	*(*int32)(unsafe.Add(a, uint32(b6)+76)) = d2
	nj = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < nj {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = nj + 1
	if nj == 1073741823 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = nj
	if nj != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
cO:
	aOP = *(*int32)(unsafe.Add(a, uint32(d)))
	aOQ = m.G9
	aOR = m.G1
	Ux = *(*int32)(unsafe.Add(a, uint32(aOR)+uint32(_consts[464])))
	if aOP != aOQ {
		goto st
	}
	aOS = m.Env.PyDict_SetItem(m, b, Ux, b6)
	a = m.M
	Uy = aOS
su:
	if 0 <= Uy {
		goto sv
	}
	Uz = 0
	P = b
	Q = uV
	R = Uz
	S = Uz
	T = b6
	goto h
cN:
	vD = 0
	F = b
	G = uV
	H = vD
	I = vD
	J = vD
	K = d2
	goto f
st:
	aOT = m.Env.PyObject_SetItem(m, b, Ux, b6)
	a = m.M
	Uy = aOT
	goto su
sv:
	UA = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < UA {
		goto jb
	}
	UB = UA + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = UB
	if UB != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
jb:
	uX = 901
	aOU = m.G1
	aOV = *(*int32)(unsafe.Add(a, uint32(aOU)+uint32(_consts[29])))
	fj = Fn2371(m, aOV)
	a = m.M
	if fj == 0 {
		nQ = uX
		goto ad
	}
	aOW = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(aOW)+uint32(_consts[63])))
	aOX = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	UD = *(*int32)(unsafe.Add(a, uint32(aOX)+72))
	if UD == 0 {
		goto sw
	}
	aOY = m.T0[UD].(func(*base.Module, int32, int32) int32)(m, fj, UC)
	a = m.M
	hn = aOY
sx:
	if hn != 0 {
		goto sy
	}
	UE = 0
	P = b
	Q = uX
	R = UE
	S = UE
	T = fj
	goto h
ad:
	Yi = 0
	B = b
	C = nQ
	D = Yi
	E = Yi
	goto e
sw:
	aOZ = m.Env.PyObject_GetAttr(m, fj, UC)
	a = m.M
	hn = aOZ
	goto sx
sy:
	UF = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < UF {
		goto jc
	}
	UG = UF + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = UG
	if UG != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
jc:
	aO0 = m.G1
	aO1 = *(*int32)(unsafe.Add(a, uint32(aO0)+uint32(_consts[344])))
	UH = 0
	aO2 = m.Env.PyObject_RichCompare(m, hn, aO1, UH)
	a = m.M
	UI = Fn2372(m, aO2)
	a = m.M
	if !(UH <= UI) {
		uY = 0
		F = b
		G = uX
		H = uY
		I = uY
		J = uY
		K = hn
		goto f
	}
	UJ = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < UJ {
		goto jd
	}
	UK = UJ + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = UK
	if UK != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
jd:
	if UI == 0 {
		goto sz
	}
	uZ = 903
	d3 = m.Env.PyDict_New(m)
	a = m.M
	if d3 == 0 {
		ac = uZ
		goto m
	}
	UL = m.G1
	aO3 = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[352])))
	aO4 = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[94])))
	aO5 = m.Env.PyDict_SetItem(m, d3, aO3, aO4)
	a = m.M
	if aO5 < 0 {
		goto cP
	}
	UM = m.G1
	aO6 = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[88])))
	aO7 = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[353])))
	aO8 = m.Env.PyDict_SetItem(m, d3, aO6, aO7)
	a = m.M
	if aO8 < 0 {
		goto cP
	}
	nk = m.G1
	u0 = 0
	aO9 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[465])))
	aPa = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[82])))
	aPb = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[1])))
	aPc = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[466])))
	d4 = Fn2377(m, nk+689424, u0, aO9, u0, aPa, aPb, aPc)
	a = m.M
	if d4 == u0 {
		goto cP
	}
	aPd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+76)) = d3
	nl = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < nl {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = nl + 1
	if nl == 1073741823 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = nl
	if nl != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
cQ:
	aPe = *(*int32)(unsafe.Add(a, uint32(d)))
	aPf = m.G9
	aPg = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(aPg)+uint32(_consts[467])))
	if aPe != aPf {
		goto sA
	}
	aPh = m.Env.PyDict_SetItem(m, b, UN, d4)
	a = m.M
	UO = aPh
sB:
	if 0 <= UO {
		goto sC
	}
	UP = 0
	P = b
	Q = uZ
	R = UP
	S = UP
	T = d4
	goto h
cP:
	vC = 0
	F = b
	G = uZ
	H = vC
	I = vC
	J = vC
	K = d3
	goto f
je:
	vB = 0
	F = b
	G = qp
	H = vB
	I = vB
	J = vB
	K = b7
	goto f
aI:
	Yh = 0
	F = b
	G = qp
	H = Yh
	I = Yh
	J = bc
	K = b7
	goto f
cR:
	Yg = 0
	P = b
	Q = qq
	R = Yg
	S = Yg
	T = bd
	goto h
ae:
	P = b
	Q = qq
	R = aR
	S = 0
	T = bd
	goto h
C:
	u8 = 932
	fm = m.Env.PyDict_New(m)
	a = m.M
	if fm == 0 {
		ac = u8
		goto m
	}
	VC = m.G1
	aQv = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[88])))
	aQw = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[89])))
	aQx = m.Env.PyDict_SetItem(m, fm, aQv, aQw)
	a = m.M
	if aQx < 0 {
		goto jf
	}
	no = m.G1
	aQy = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[468])))
	VD = 0
	aQz = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[82])))
	aQA = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[1])))
	aQB = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[469])))
	d6 = Fn2377(m, no+689472, 8, aQy, VD, aQz, aQA, aQB)
	a = m.M
	if d6 == VD {
		goto jf
	}
	aQC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+76)) = fm
	np = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < np {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = np + 1
	if np == 1073741823 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(fm))) = np
	if np != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
cS:
	aQD = *(*int32)(unsafe.Add(a, uint32(d)))
	aQE = m.G9
	aQF = m.G1
	VE = *(*int32)(unsafe.Add(a, uint32(aQF)+uint32(_consts[470])))
	if aQD != aQE {
		goto sD
	}
	aQG = m.Env.PyDict_SetItem(m, b, VE, d6)
	a = m.M
	VF = aQG
sE:
	if 0 <= VF {
		goto sF
	}
	B = b
	C = u8
	D = d6
	E = 0
	goto e
cT:
	m.Env.X_Py_Dealloc(m, u7)
	a = m.M
	goto C
sz:
	qo = 906
	aPj = m.G1
	aPk = *(*int32)(unsafe.Add(a, uint32(aPj)+uint32(_consts[29])))
	fk = Fn2371(m, aPk)
	a = m.M
	if fk == 0 {
		nQ = qo
		goto ad
	}
	aPl = m.G1
	US = *(*int32)(unsafe.Add(a, uint32(aPl)+uint32(_consts[63])))
	aPm = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	UT = *(*int32)(unsafe.Add(a, uint32(aPm)+72))
	if UT == 0 {
		goto sG
	}
	aPn = m.T0[UT].(func(*base.Module, int32, int32) int32)(m, fk, US)
	a = m.M
	d5 = aPn
sH:
	if d5 != 0 {
		goto sI
	}
	UU = 0
	P = b
	Q = qo
	R = UU
	S = UU
	T = fk
	goto h
sA:
	aPi = m.Env.PyObject_SetItem(m, b, UN, d4)
	a = m.M
	UO = aPi
	goto sB
sC:
	UQ = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < UQ {
		goto C
	}
	UR = UQ + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = UR
	if UR == 0 {
		u7 = d4
		goto cT
	}
	goto C
sG:
	aPo = m.Env.PyObject_GetAttr(m, fk, US)
	a = m.M
	d5 = aPo
	goto sH
sI:
	UV = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < UV {
		goto jg
	}
	UW = UV + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = UW
	if UW != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
jg:
	aPp = m.G1
	aPq = *(*int32)(unsafe.Add(a, uint32(aPp)+uint32(_consts[344])))
	aPr = m.Env.PyObject_RichCompare(m, aPq, d5, int32(1))
	a = m.M
	UX = Fn2372(m, aPr)
	a = m.M
	if !(0 <= UX) {
		u1 = 0
		F = b
		G = qo
		H = u1
		I = u1
		J = u1
		K = d5
		goto f
	}
	if UX != 0 {
		goto sJ
	}
	U0 = 0
sK:
	U1 = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < U1 {
		goto jh
	}
	U2 = U1 + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = U2
	if U2 != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
jh:
	if U0 == 0 {
		goto sL
	}
	qp = 909
	b7 = m.Env.PyDict_New(m)
	a = m.M
	if b7 == 0 {
		ac = qp
		goto m
	}
	aPv = m.G1
	aPw = *(*int32)(unsafe.Add(a, uint32(aPv)+uint32(_consts[309])))
	aPx = m.G5
	aPy = m.Env.PyDict_SetItem(m, b7, aPw, aPx)
	a = m.M
	if aPy < 0 {
		goto je
	}
	bc = m.Env.PyDict_New(m)
	a = m.M
	if bc == 0 {
		goto je
	}
	U3 = m.G1
	aPz = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[352])))
	aPA = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[94])))
	aPB = m.Env.PyDict_SetItem(m, bc, aPz, aPA)
	a = m.M
	if aPB < 0 {
		goto aI
	}
	U4 = m.G1
	aPC = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[309])))
	aPD = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[310])))
	aPE = m.Env.PyDict_SetItem(m, bc, aPC, aPD)
	a = m.M
	if aPE < 0 {
		goto aI
	}
	U5 = m.G1
	aPF = *(*int32)(unsafe.Add(a, uint32(U5)+uint32(_consts[88])))
	aPG = *(*int32)(unsafe.Add(a, uint32(U5)+uint32(_consts[353])))
	aPH = m.Env.PyDict_SetItem(m, bc, aPF, aPG)
	a = m.M
	if aPH < 0 {
		goto aI
	}
	nm = m.G1
	u3 = 0
	aPI = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[465])))
	aPJ = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[82])))
	aPK = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[1])))
	aPL = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[471])))
	b8 = Fn2377(m, nm+689440, u3, aPI, u3, aPJ, aPK, aPL)
	a = m.M
	if b8 == u3 {
		goto aI
	}
	aPM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b8)+68)) = b7
	U6 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < U6 {
		goto sM
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = U6 + 1
sM:
	*(*int32)(unsafe.Add(a, uint32(b8)+76)) = bc
	U7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < U7 {
		goto sN
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = U7 + 1
sN:
	U8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < U8 {
		goto ji
	}
	U9 = U8 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = U9
	if U9 != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
ji:
	Va = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < Va {
		goto jj
	}
	Vb = Va + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = Vb
	if Vb != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
jj:
	aPN = *(*int32)(unsafe.Add(a, uint32(d)))
	aPO = m.G9
	aPP = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(aPP)+uint32(_consts[467])))
	if aPN != aPO {
		goto sO
	}
	aPQ = m.Env.PyDict_SetItem(m, b, Vc, b8)
	a = m.M
	Vd = aPQ
sP:
	if 0 <= Vd {
		goto sQ
	}
	B = b
	C = qp
	D = b8
	E = 0
	goto e
sJ:
	aPs = m.G1
	aPt = *(*int32)(unsafe.Add(a, uint32(aPs)+uint32(_consts[300])))
	UY = 0
	aPu = m.Env.PyObject_RichCompare(m, d5, aPt, UY)
	a = m.M
	UZ = Fn2372(m, aPu)
	a = m.M
	if UY <= UZ {
		U0 = UZ
		goto sK
	}
	u2 = 0
	F = b
	G = qo
	H = u2
	I = u2
	J = u2
	K = d5
	goto f
sL:
	u4 = 914
	aPS = m.G1
	aPT = *(*int32)(unsafe.Add(a, uint32(aPS)+uint32(_consts[29])))
	fl = Fn2371(m, aPT)
	a = m.M
	if fl == 0 {
		nQ = u4
		goto ad
	}
	aPU = m.G1
	Vg = *(*int32)(unsafe.Add(a, uint32(aPU)+uint32(_consts[63])))
	aPV = *(*int32)(unsafe.Add(a, uint32(fl)+4))
	Vh = *(*int32)(unsafe.Add(a, uint32(aPV)+72))
	if Vh == 0 {
		goto sR
	}
	aPW = m.T0[Vh].(func(*base.Module, int32, int32) int32)(m, fl, Vg)
	a = m.M
	ho = aPW
sS:
	if ho != 0 {
		goto sT
	}
	B = b
	C = u4
	D = fl
	E = 0
	goto e
sO:
	aPR = m.Env.PyObject_SetItem(m, b, Vc, b8)
	a = m.M
	Vd = aPR
	goto sP
sQ:
	Ve = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Ve {
		goto C
	}
	Vf = Ve + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Vf
	if Vf == 0 {
		u7 = b8
		goto cT
	}
	goto C
sR:
	aPX = m.Env.PyObject_GetAttr(m, fl, Vg)
	a = m.M
	ho = aPX
	goto sS
sT:
	Vi = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < Vi {
		goto jk
	}
	Vj = Vi + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = Vj
	if Vj != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
jk:
	aPY = m.G1
	aPZ = *(*int32)(unsafe.Add(a, uint32(aPY)+uint32(_consts[300])))
	aP0 = m.Env.PyObject_RichCompare(m, ho, aPZ, int32(5))
	a = m.M
	Vk = Fn2372(m, aP0)
	a = m.M
	if !(0 <= Vk) {
		Vl = 0
		P = b
		Q = u4
		R = Vl
		S = Vl
		T = ho
		goto h
	}
	Vm = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < Vm {
		goto jl
	}
	Vn = Vm + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = Vn
	if Vn != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
jl:
	if Vk == 0 {
		goto C
	}
	qq = 918
	bd = m.Env.PyDict_New(m)
	a = m.M
	if bd == 0 {
		ac = qq
		goto m
	}
	aP1 = m.G1
	aP2 = *(*int32)(unsafe.Add(a, uint32(aP1)+uint32(_consts[309])))
	aP3 = m.G5
	aP4 = m.Env.PyDict_SetItem(m, bd, aP2, aP3)
	a = m.M
	if aP4 < 0 {
		goto cR
	}
	aP5 = m.G1
	aP6 = *(*int32)(unsafe.Add(a, uint32(aP5)+uint32(_consts[358])))
	aP7 = m.G30
	aP8 = m.Env.PyDict_SetItem(m, bd, aP6, aP7)
	a = m.M
	if aP8 < 0 {
		goto cR
	}
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		goto cR
	}
	Vo = m.G1
	aP9 = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[352])))
	aQa = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[212])))
	aQb = m.Env.PyDict_SetItem(m, aR, aP9, aQa)
	a = m.M
	if aQb < 0 {
		goto ae
	}
	Vp = m.G1
	aQc = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[309])))
	aQd = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[310])))
	aQe = m.Env.PyDict_SetItem(m, aR, aQc, aQd)
	a = m.M
	if aQe < 0 {
		goto ae
	}
	Vq = m.G1
	aQf = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[358])))
	aQg = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[181])))
	aQh = m.Env.PyDict_SetItem(m, aR, aQf, aQg)
	a = m.M
	if aQh < 0 {
		goto ae
	}
	Vr = m.G1
	aQi = *(*int32)(unsafe.Add(a, uint32(Vr)+uint32(_consts[88])))
	aQj = *(*int32)(unsafe.Add(a, uint32(Vr)+uint32(_consts[353])))
	aQk = m.Env.PyDict_SetItem(m, aR, aQi, aQj)
	a = m.M
	if aQk < 0 {
		goto ae
	}
	nn = m.G1
	u5 = 0
	aQl = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[465])))
	aQm = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[82])))
	aQn = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[1])))
	aQo = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[472])))
	b9 = Fn2377(m, nn+689456, u5, aQl, u5, aQm, aQn, aQo)
	a = m.M
	if b9 == u5 {
		goto ae
	}
	aQp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b9)+68)) = bd
	Vs = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < Vs {
		goto sU
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = Vs + 1
sU:
	*(*int32)(unsafe.Add(a, uint32(b9)+76)) = aR
	Vt = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < Vt {
		goto sV
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = Vt + 1
sV:
	Vu = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < Vu {
		goto jm
	}
	Vv = Vu + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = Vv
	if Vv != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
jm:
	Vw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < Vw {
		goto jn
	}
	Vx = Vw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = Vx
	if Vx != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
jn:
	aQq = *(*int32)(unsafe.Add(a, uint32(d)))
	aQr = m.G9
	aQs = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(aQs)+uint32(_consts[467])))
	if aQq != aQr {
		goto sW
	}
	aQt = m.Env.PyDict_SetItem(m, b, Vy, b9)
	a = m.M
	Vz = aQt
sX:
	if 0 <= Vz {
		goto sY
	}
	u6 = 0
	F = b
	G = qq
	H = u6
	I = u6
	J = u6
	K = b9
	goto f
sW:
	aQu = m.Env.PyObject_SetItem(m, b, Vy, b9)
	a = m.M
	Vz = aQu
	goto sX
sY:
	VA = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < VA {
		goto C
	}
	VB = VA + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = VB
	if VB != 0 {
		goto C
	}
	u7 = b9
	goto cT
jf:
	vA = 0
	F = b
	G = u8
	H = vA
	I = vA
	J = vA
	K = fm
	goto f
sD:
	aQH = m.Env.PyObject_SetItem(m, b, VE, d6)
	a = m.M
	VF = aQH
	goto sE
sF:
	VG = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < VG {
		goto jo
	}
	VH = VG + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = VH
	if VH != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
jo:
	u9 = 935
	d7 = m.Env.PyDict_New(m)
	a = m.M
	if d7 == 0 {
		ac = u9
		goto m
	}
	VI = m.G1
	aQI = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[473])))
	aQJ = *(*int32)(unsafe.Add(a, uint32(VI)+uint32(_consts[212])))
	aQK = m.Env.PyDict_SetItem(m, d7, aQI, aQJ)
	a = m.M
	if aQK < 0 {
		goto cU
	}
	VJ = m.G1
	aQL = *(*int32)(unsafe.Add(a, uint32(VJ)+uint32(_consts[88])))
	aQM = *(*int32)(unsafe.Add(a, uint32(VJ)+uint32(_consts[181])))
	aQN = m.Env.PyDict_SetItem(m, d7, aQL, aQM)
	a = m.M
	if aQN < 0 {
		goto cU
	}
	nq = m.G1
	aQO = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[474])))
	VK = 0
	aQP = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[82])))
	aQQ = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[1])))
	aQR = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[475])))
	d8 = Fn2377(m, nq+689488, 8, aQO, VK, aQP, aQQ, aQR)
	a = m.M
	if d8 == VK {
		goto cU
	}
	aQS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+76)) = d7
	nr = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < nr {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = nr + 1
	if nr == 1073741823 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = nr
	if nr != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
cV:
	aQT = *(*int32)(unsafe.Add(a, uint32(d)))
	aQU = m.G9
	aQV = m.G1
	VL = *(*int32)(unsafe.Add(a, uint32(aQV)+uint32(_consts[476])))
	if aQT != aQU {
		goto sZ
	}
	aQW = m.Env.PyDict_SetItem(m, b, VL, d8)
	a = m.M
	VM = aQW
s0:
	if 0 <= VM {
		goto s1
	}
	va = 0
	F = b
	G = u9
	H = va
	I = va
	J = va
	K = d8
	goto f
cU:
	B = b
	C = u9
	D = d7
	E = 0
	goto e
sZ:
	aQX = m.Env.PyObject_SetItem(m, b, VL, d8)
	a = m.M
	VM = aQX
	goto s0
s1:
	VN = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < VN {
		goto jp
	}
	VO = VN + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = VO
	if VO != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
jp:
	vb = 946
	d9 = m.Env.PyDict_New(m)
	a = m.M
	if d9 == 0 {
		ac = vb
		goto m
	}
	aQY = m.G1
	aQZ = *(*int32)(unsafe.Add(a, uint32(aQY)+uint32(_consts[321])))
	aQ0 = m.G31
	aQ1 = m.Env.PyDict_SetItem(m, d9, aQZ, aQ0)
	a = m.M
	if aQ1 < 0 {
		goto jq
	}
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		goto jq
	}
	VP = m.G1
	aQ2 = *(*int32)(unsafe.Add(a, uint32(VP)+uint32(_consts[321])))
	aQ3 = *(*int32)(unsafe.Add(a, uint32(VP)+uint32(_consts[181])))
	aQ4 = m.Env.PyDict_SetItem(m, ca, aQ2, aQ3)
	a = m.M
	if aQ4 < 0 {
		goto cW
	}
	VQ = m.G1
	aQ5 = *(*int32)(unsafe.Add(a, uint32(VQ)+uint32(_consts[88])))
	aQ6 = *(*int32)(unsafe.Add(a, uint32(VQ)+uint32(_consts[415])))
	aQ7 = m.Env.PyDict_SetItem(m, ca, aQ5, aQ6)
	a = m.M
	if aQ7 < 0 {
		goto cW
	}
	ns = m.G1
	aQ8 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[477])))
	VR = 0
	aQ9 = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[82])))
	aRa = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[1])))
	aRb = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[478])))
	cb = Fn2377(m, ns+689504, 8, aQ8, VR, aQ9, aRa, aRb)
	a = m.M
	if cb == VR {
		goto cW
	}
	aRc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cb)+68)) = d9
	VS = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < VS {
		goto s2
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = VS + 1
s2:
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = ca
	VT = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < VT {
		goto s3
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = VT + 1
s3:
	VU = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < VU {
		goto jr
	}
	VV = VU + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = VV
	if VV != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
jr:
	VW = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < VW {
		goto js
	}
	VX = VW + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = VX
	if VX != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
js:
	aRd = *(*int32)(unsafe.Add(a, uint32(d)))
	aRe = m.G9
	aRf = m.G1
	VY = *(*int32)(unsafe.Add(a, uint32(aRf)+uint32(_consts[479])))
	if aRd != aRe {
		goto s4
	}
	aRg = m.Env.PyDict_SetItem(m, b, VY, cb)
	a = m.M
	VZ = aRg
s5:
	if 0 <= VZ {
		goto s6
	}
	V0 = 0
	P = b
	Q = vb
	R = V0
	S = V0
	T = cb
	goto h
jt:
	F = b
	G = vb
	H = Ye
	I = Yf
	J = 0
	K = d9
	goto f
jq:
	Yd = 0
	Ye = Yd
	Yf = Yd
	goto jt
cW:
	Ye = ca
	Yf = 0
	goto jt
s4:
	aRh = m.Env.PyObject_SetItem(m, b, VY, cb)
	a = m.M
	VZ = aRh
	goto s5
s6:
	V1 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < V1 {
		goto ju
	}
	V2 = V1 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = V2
	if V2 != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
ju:
	vc = 952
	cc = m.Env.PyDict_New(m)
	a = m.M
	if cc == 0 {
		ac = vc
		goto m
	}
	V3 = m.G1
	aRi = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[323])))
	aRj = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[363])))
	aRk = m.Env.PyDict_SetItem(m, cc, aRi, aRj)
	a = m.M
	if aRk < 0 {
		goto aJ
	}
	V4 = m.G1
	aRl = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[480])))
	aRm = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[181])))
	aRn = m.Env.PyDict_SetItem(m, cc, aRl, aRm)
	a = m.M
	if aRn < 0 {
		goto aJ
	}
	V5 = m.G1
	aRo = *(*int32)(unsafe.Add(a, uint32(V5)+uint32(_consts[88])))
	aRp = *(*int32)(unsafe.Add(a, uint32(V5)+uint32(_consts[89])))
	aRq = m.Env.PyDict_SetItem(m, cc, aRo, aRp)
	a = m.M
	if aRq < 0 {
		goto aJ
	}
	nt = m.G1
	aRr = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[481])))
	V6 = 0
	aRs = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[82])))
	aRt = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[1])))
	aRu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[482])))
	cd = Fn2377(m, nt+689520, 8, aRr, V6, aRs, aRt, aRu)
	a = m.M
	if cd == V6 {
		goto aJ
	}
	aRv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cd)
	a = m.M
	aRw = m.G1
	vd = *(*int32)(unsafe.Add(a, uint32(aRw)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(cd)+64)) = vd
	V7 = *(*int32)(unsafe.Add(a, uint32(vd)))
	if 1073741823 < V7 {
		goto s7
	}
	*(*int32)(unsafe.Add(a, uint32(vd))) = V7 + 1
s7:
	*(*int32)(unsafe.Add(a, uint32(cd)+76)) = cc
	nu = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < nu {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = nu + 1
	if nu == 1073741823 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = nu
	if nu != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
cX:
	aRx = *(*int32)(unsafe.Add(a, uint32(d)))
	aRy = m.G9
	aRz = m.G1
	V8 = *(*int32)(unsafe.Add(a, uint32(aRz)+uint32(_consts[483])))
	if aRx != aRy {
		goto s8
	}
	aRA = m.Env.PyDict_SetItem(m, b, V8, cd)
	a = m.M
	V9 = aRA
s9:
	if 0 <= V9 {
		goto ta
	}
	B = b
	C = vc
	D = cd
	E = 0
	goto e
aJ:
	Yc = 0
	P = b
	Q = vc
	R = Yc
	S = Yc
	T = cc
	goto h
s8:
	aRB = m.Env.PyObject_SetItem(m, b, V8, cd)
	a = m.M
	V9 = aRB
	goto s9
ta:
	Wa = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Wa {
		goto jv
	}
	Wb = Wa + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Wb
	if Wb != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
jv:
	ve = 964
	ce = m.Env.PyDict_New(m)
	a = m.M
	if ce == 0 {
		ac = ve
		goto m
	}
	Wc = m.G1
	aRC = *(*int32)(unsafe.Add(a, uint32(Wc)+uint32(_consts[174])))
	aRD = *(*int32)(unsafe.Add(a, uint32(Wc)+uint32(_consts[113])))
	aRE = m.Env.PyDict_SetItem(m, ce, aRC, aRD)
	a = m.M
	if aRE < 0 {
		goto aK
	}
	Wd = m.G1
	aRF = *(*int32)(unsafe.Add(a, uint32(Wd)+uint32(_consts[419])))
	aRG = *(*int32)(unsafe.Add(a, uint32(Wd)+uint32(_consts[181])))
	aRH = m.Env.PyDict_SetItem(m, ce, aRF, aRG)
	a = m.M
	if aRH < 0 {
		goto aK
	}
	We = m.G1
	aRI = *(*int32)(unsafe.Add(a, uint32(We)+uint32(_consts[88])))
	aRJ = *(*int32)(unsafe.Add(a, uint32(We)+uint32(_consts[89])))
	aRK = m.Env.PyDict_SetItem(m, ce, aRI, aRJ)
	a = m.M
	if aRK < 0 {
		goto aK
	}
	nv = m.G1
	aRL = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[484])))
	Wf = 0
	aRM = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[82])))
	aRN = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[1])))
	aRO = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[485])))
	cf = Fn2377(m, nv+689536, 8, aRL, Wf, aRM, aRN, aRO)
	a = m.M
	if cf == Wf {
		goto aK
	}
	aRP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cf)
	a = m.M
	aRQ = m.G1
	vf = *(*int32)(unsafe.Add(a, uint32(aRQ)+uint32(_consts[486])))
	*(*int32)(unsafe.Add(a, uint32(cf)+64)) = vf
	Wg = *(*int32)(unsafe.Add(a, uint32(vf)))
	if 1073741823 < Wg {
		goto tb
	}
	*(*int32)(unsafe.Add(a, uint32(vf))) = Wg + 1
tb:
	*(*int32)(unsafe.Add(a, uint32(cf)+76)) = ce
	nw = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < nw {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = nw + 1
	if nw == 1073741823 {
		goto cY
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = nw
	if nw != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
cY:
	aRR = *(*int32)(unsafe.Add(a, uint32(d)))
	aRS = m.G9
	aRT = m.G1
	Wh = *(*int32)(unsafe.Add(a, uint32(aRT)+uint32(_consts[487])))
	if aRR != aRS {
		goto tc
	}
	aRU = m.Env.PyDict_SetItem(m, b, Wh, cf)
	a = m.M
	Wi = aRU
td:
	if 0 <= Wi {
		goto te
	}
	Wj = 0
	P = b
	Q = ve
	R = Wj
	S = Wj
	T = cf
	goto h
aK:
	B = b
	C = ve
	D = ce
	E = 0
	goto e
tc:
	aRV = m.Env.PyObject_SetItem(m, b, Wh, cf)
	a = m.M
	Wi = aRV
	goto td
te:
	Wk = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < Wk {
		goto jw
	}
	Wl = Wk + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = Wl
	if Wl != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
jw:
	vg = 969
	ea = m.Env.PyDict_New(m)
	a = m.M
	if ea == 0 {
		ac = vg
		goto m
	}
	Wm = m.G1
	aRW = *(*int32)(unsafe.Add(a, uint32(Wm)+uint32(_consts[488])))
	aRX = *(*int32)(unsafe.Add(a, uint32(Wm)+uint32(_consts[181])))
	aRY = m.Env.PyDict_SetItem(m, ea, aRW, aRX)
	a = m.M
	if aRY < 0 {
		goto cZ
	}
	Wn = m.G1
	aRZ = *(*int32)(unsafe.Add(a, uint32(Wn)+uint32(_consts[88])))
	aR0 = *(*int32)(unsafe.Add(a, uint32(Wn)+uint32(_consts[89])))
	aR1 = m.Env.PyDict_SetItem(m, ea, aRZ, aR0)
	a = m.M
	if aR1 < 0 {
		goto cZ
	}
	nx = m.G1
	aR2 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[489])))
	Wo = 0
	aR3 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[82])))
	aR4 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[1])))
	aR5 = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[490])))
	cg = Fn2377(m, nx+689552, 8, aR2, Wo, aR3, aR4, aR5)
	a = m.M
	if cg == Wo {
		goto cZ
	}
	aR6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	aR7 = m.G1
	vh = *(*int32)(unsafe.Add(a, uint32(aR7)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(cg)+64)) = vh
	Wp = *(*int32)(unsafe.Add(a, uint32(vh)))
	if 1073741823 < Wp {
		goto tf
	}
	*(*int32)(unsafe.Add(a, uint32(vh))) = Wp + 1
tf:
	*(*int32)(unsafe.Add(a, uint32(cg)+76)) = ea
	ny = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ny {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = ny + 1
	if ny == 1073741823 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = ny
	if ny != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
c0:
	aR8 = *(*int32)(unsafe.Add(a, uint32(d)))
	aR9 = m.G9
	aSa = m.G1
	Wq = *(*int32)(unsafe.Add(a, uint32(aSa)+uint32(_consts[491])))
	if aR8 != aR9 {
		goto tg
	}
	aSb = m.Env.PyDict_SetItem(m, b, Wq, cg)
	a = m.M
	Wr = aSb
th:
	if 0 <= Wr {
		goto ti
	}
	B = b
	C = vg
	D = cg
	E = 0
	goto e
cZ:
	Yb = 0
	P = b
	Q = vg
	R = Yb
	S = Yb
	T = ea
	goto h
tg:
	aSc = m.Env.PyObject_SetItem(m, b, Wq, cg)
	a = m.M
	Wr = aSc
	goto th
ti:
	Ws = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < Ws {
		goto jx
	}
	Wt = Ws + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = Wt
	if Wt != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
jx:
	vi = 976
	aSd = m.G1
	aSe = *(*int32)(unsafe.Add(a, uint32(aSd)+uint32(_consts[29])))
	fn = Fn2371(m, aSe)
	a = m.M
	if fn == 0 {
		nQ = vi
		goto ad
	}
	aSf = m.G1
	Wu = *(*int32)(unsafe.Add(a, uint32(aSf)+uint32(_consts[63])))
	aSg = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	Wv = *(*int32)(unsafe.Add(a, uint32(aSg)+72))
	if Wv == 0 {
		goto tj
	}
	aSh = m.T0[Wv].(func(*base.Module, int32, int32) int32)(m, fn, Wu)
	a = m.M
	hp = aSh
tk:
	if hp != 0 {
		goto tl
	}
	B = b
	C = vi
	D = fn
	E = 0
	goto e
tj:
	aSi = m.Env.PyObject_GetAttr(m, fn, Wu)
	a = m.M
	hp = aSi
	goto tk
tl:
	Ww = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < Ww {
		goto jy
	}
	Wx = Ww + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = Wx
	if Wx != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
jy:
	aSj = m.G1
	aSk = *(*int32)(unsafe.Add(a, uint32(aSj)+uint32(_consts[344])))
	aSl = m.Env.PyObject_RichCompare(m, hp, aSk, int32(5))
	a = m.M
	Wy = Fn2372(m, aSl)
	a = m.M
	if !(0 <= Wy) {
		Wz = 0
		P = b
		Q = vi
		R = Wz
		S = Wz
		T = hp
		goto h
	}
	WA = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < WA {
		goto jz
	}
	WB = WA + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = WB
	if WB != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
jz:
	if Wy == 0 {
		goto aL
	}
	vj = 978
	be = m.Env.PyDict_New(m)
	a = m.M
	if be == 0 {
		ac = vj
		goto m
	}
	WC = m.G1
	aSm = *(*int32)(unsafe.Add(a, uint32(WC)+uint32(_consts[492])))
	aSn = *(*int32)(unsafe.Add(a, uint32(WC)+uint32(_consts[181])))
	aSo = m.Env.PyDict_SetItem(m, be, aSm, aSn)
	a = m.M
	if aSo < 0 {
		goto af
	}
	WD = m.G1
	aSp = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[493])))
	aSq = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[494])))
	aSr = m.Env.PyDict_SetItem(m, be, aSp, aSq)
	a = m.M
	if aSr < 0 {
		goto af
	}
	WE = m.G1
	aSs = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[321])))
	aSt = *(*int32)(unsafe.Add(a, uint32(WE)+uint32(_consts[181])))
	aSu = m.Env.PyDict_SetItem(m, be, aSs, aSt)
	a = m.M
	if aSu < 0 {
		goto af
	}
	WF = m.G1
	aSv = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[88])))
	aSw = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[495])))
	aSx = m.Env.PyDict_SetItem(m, be, aSv, aSw)
	a = m.M
	if aSx < 0 {
		goto af
	}
	nz = m.G1
	aSy = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[496])))
	WG = 0
	aSz = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[82])))
	aSA = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[1])))
	aSB = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[497])))
	ch = Fn2377(m, nz+689568, 8, aSy, WG, aSz, aSA, aSB)
	a = m.M
	if ch == WG {
		goto af
	}
	aSC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ch)
	a = m.M
	aSD = m.G1
	vk = *(*int32)(unsafe.Add(a, uint32(aSD)+uint32(_consts[498])))
	*(*int32)(unsafe.Add(a, uint32(ch)+64)) = vk
	WH = *(*int32)(unsafe.Add(a, uint32(vk)))
	if 1073741823 < WH {
		goto tm
	}
	*(*int32)(unsafe.Add(a, uint32(vk))) = WH + 1
tm:
	*(*int32)(unsafe.Add(a, uint32(ch)+76)) = be
	nA = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < nA {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = nA + 1
	if nA == 1073741823 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = nA
	if nA != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
c1:
	aSE = *(*int32)(unsafe.Add(a, uint32(d)))
	aSF = m.G9
	aSG = m.G1
	WI = *(*int32)(unsafe.Add(a, uint32(aSG)+uint32(_consts[499])))
	if aSE != aSF {
		goto tn
	}
	aSH = m.Env.PyDict_SetItem(m, b, WI, ch)
	a = m.M
	WJ = aSH
to:
	if 0 <= WJ {
		goto tp
	}
	B = b
	C = vj
	D = ch
	E = 0
	goto e
af:
	Ya = 0
	P = b
	Q = vj
	R = Ya
	S = Ya
	T = be
	goto h
aL:
	vl = 999
	eb = m.Env.PyDict_New(m)
	a = m.M
	if eb == 0 {
		ac = vl
		goto m
	}
	WM = m.G1
	aSJ = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[93])))
	aSK = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[94])))
	aSL = m.Env.PyDict_SetItem(m, eb, aSJ, aSK)
	a = m.M
	if aSL < 0 {
		goto c2
	}
	WN = m.G1
	aSM = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[88])))
	aSN = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[65])))
	aSO = m.Env.PyDict_SetItem(m, eb, aSM, aSN)
	a = m.M
	if aSO < 0 {
		goto c2
	}
	nB = m.G1
	vm = 0
	aSP = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[500])))
	aSQ = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[82])))
	aSR = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[1])))
	aSS = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[501])))
	ec = Fn2377(m, nB+689584, vm, aSP, vm, aSQ, aSR, aSS)
	a = m.M
	if ec == vm {
		goto c2
	}
	aST = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+76)) = eb
	nC = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < nC {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = nC + 1
	if nC == 1073741823 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = nC
	if nC != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
c3:
	aSU = *(*int32)(unsafe.Add(a, uint32(d)))
	aSV = m.G9
	aSW = m.G1
	WO = *(*int32)(unsafe.Add(a, uint32(aSW)+uint32(_consts[502])))
	if aSU != aSV {
		goto tq
	}
	aSX = m.Env.PyDict_SetItem(m, b, WO, ec)
	a = m.M
	WP = aSX
tr:
	if 0 <= WP {
		goto ts
	}
	WQ = 0
	P = b
	Q = vl
	R = WQ
	S = WQ
	T = ec
	goto h
tn:
	aSI = m.Env.PyObject_SetItem(m, b, WI, ch)
	a = m.M
	WJ = aSI
	goto to
tp:
	WK = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < WK {
		goto aL
	}
	WL = WK + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = WL
	if WL != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	goto aL
c2:
	B = b
	C = vl
	D = eb
	E = 0
	goto e
tq:
	aSY = m.Env.PyObject_SetItem(m, b, WO, ec)
	a = m.M
	WP = aSY
	goto tr
ts:
	WR = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < WR {
		goto jA
	}
	WS = WR + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = WS
	if WS != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
jA:
	vn = 1002
	aSZ = m.G1
	aS0 = *(*int32)(unsafe.Add(a, uint32(aSZ)+uint32(_consts[29])))
	fo = Fn2371(m, aS0)
	a = m.M
	if fo == 0 {
		nQ = vn
		goto ad
	}
	aS1 = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(aS1)+uint32(_consts[63])))
	aS2 = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	WU = *(*int32)(unsafe.Add(a, uint32(aS2)+72))
	if WU == 0 {
		goto tt
	}
	aS3 = m.T0[WU].(func(*base.Module, int32, int32) int32)(m, fo, WT)
	a = m.M
	hq = aS3
tu:
	if hq != 0 {
		goto tv
	}
	WV = 0
	P = b
	Q = vn
	R = WV
	S = WV
	T = fo
	goto h
tt:
	aS4 = m.Env.PyObject_GetAttr(m, fo, WT)
	a = m.M
	hq = aS4
	goto tu
tv:
	WW = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < WW {
		goto jB
	}
	WX = WW + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = WX
	if WX != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
jB:
	aS5 = m.G1
	aS6 = *(*int32)(unsafe.Add(a, uint32(aS5)+uint32(_consts[300])))
	WY = 0
	aS7 = m.Env.PyObject_RichCompare(m, hq, aS6, WY)
	a = m.M
	WZ = Fn2372(m, aS7)
	a = m.M
	if !(WY <= WZ) {
		B = b
		C = vn
		D = hq
		E = 0
		goto e
	}
	W0 = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < W0 {
		goto jC
	}
	W1 = W0 + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = W1
	if W1 != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
jC:
	ap = m.Env.PyDict_New(m)
	a = m.M
	if WZ == 0 {
		goto tw
	}
	vo = 1005
	if ap == 0 {
		ac = vo
		goto m
	}
	W2 = m.G1
	aS8 = *(*int32)(unsafe.Add(a, uint32(W2)+uint32(_consts[290])))
	aS9 = *(*int32)(unsafe.Add(a, uint32(W2)+uint32(_consts[94])))
	aTa = m.Env.PyDict_SetItem(m, ap, aS8, aS9)
	a = m.M
	if aTa < 0 {
		goto c4
	}
	W3 = m.G1
	aTb = *(*int32)(unsafe.Add(a, uint32(W3)+uint32(_consts[88])))
	aTc = *(*int32)(unsafe.Add(a, uint32(W3)+uint32(_consts[65])))
	aTd = m.Env.PyDict_SetItem(m, ap, aTb, aTc)
	a = m.M
	if aTd < 0 {
		goto c4
	}
	nD = m.G1
	vp = 0
	aTe = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[503])))
	aTf = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[82])))
	aTg = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[1])))
	aTh = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[504])))
	ed = Fn2377(m, nD+689600, vp, aTe, vp, aTf, aTg, aTh)
	a = m.M
	if ed == vp {
		goto c4
	}
	aTi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+76)) = ap
	nE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < nE {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = nE + 1
	if nE == 1073741823 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = nE
	if nE != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c5:
	aTj = *(*int32)(unsafe.Add(a, uint32(d)))
	aTk = m.G9
	aTl = m.G1
	W4 = *(*int32)(unsafe.Add(a, uint32(aTl)+uint32(_consts[505])))
	if aTj != aTk {
		goto tx
	}
	aTm = m.Env.PyDict_SetItem(m, b, W4, ed)
	a = m.M
	W5 = aTm
ty:
	if 0 <= W5 {
		goto tz
	}
	W6 = 0
	P = b
	Q = vo
	R = W6
	S = W6
	T = ed
	goto h
c4:
	B = b
	C = vo
	D = ap
	E = 0
	goto e
c6:
	X9 = 0
	P = b
	Q = vq
	R = X9
	S = X9
	T = ap
	goto h
ag:
	vs = 1019
	ef = m.Env.PyDict_New(m)
	a = m.M
	if ef == 0 {
		ac = vs
		goto m
	}
	Xg = m.G1
	aTE = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[283])))
	aTF = *(*int32)(unsafe.Add(a, uint32(Xg)+uint32(_consts[94])))
	aTG = m.Env.PyDict_SetItem(m, ef, aTE, aTF)
	a = m.M
	if aTG < 0 {
		goto c7
	}
	Xh = m.G1
	aTH = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[88])))
	aTI = *(*int32)(unsafe.Add(a, uint32(Xh)+uint32(_consts[65])))
	aTJ = m.Env.PyDict_SetItem(m, ef, aTH, aTI)
	a = m.M
	if aTJ < 0 {
		goto c7
	}
	nH = m.G1
	vt = 0
	aTK = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[506])))
	aTL = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[82])))
	aTM = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[1])))
	aTN = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[507])))
	eg = Fn2377(m, nH+689632, vt, aTK, vt, aTL, aTM, aTN)
	a = m.M
	if eg == vt {
		goto c7
	}
	aTO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+76)) = ef
	nI = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < nI {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = nI + 1
	if nI == 1073741823 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = nI
	if nI != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
c8:
	aTP = *(*int32)(unsafe.Add(a, uint32(d)))
	aTQ = m.G9
	aTR = m.G1
	Xi = *(*int32)(unsafe.Add(a, uint32(aTR)+uint32(_consts[508])))
	if aTP != aTQ {
		goto tA
	}
	aTS = m.Env.PyDict_SetItem(m, b, Xi, eg)
	a = m.M
	Xj = aTS
tB:
	if 0 <= Xj {
		goto tC
	}
	Xk = 0
	P = b
	Q = vs
	R = Xk
	S = Xk
	T = eg
	goto h
jD:
	m.Env.X_Py_Dealloc(m, Xf)
	a = m.M
	goto ag
tw:
	vq = 1016
	if ap == 0 {
		ac = vq
		goto m
	}
	W9 = m.G1
	aTo = *(*int32)(unsafe.Add(a, uint32(W9)+uint32(_consts[290])))
	aTp = *(*int32)(unsafe.Add(a, uint32(W9)+uint32(_consts[94])))
	aTq = m.Env.PyDict_SetItem(m, ap, aTo, aTp)
	a = m.M
	if aTq < 0 {
		goto c6
	}
	Xa = m.G1
	aTr = *(*int32)(unsafe.Add(a, uint32(Xa)+uint32(_consts[88])))
	aTs = *(*int32)(unsafe.Add(a, uint32(Xa)+uint32(_consts[65])))
	aTt = m.Env.PyDict_SetItem(m, ap, aTr, aTs)
	a = m.M
	if aTt < 0 {
		goto c6
	}
	nF = m.G1
	vr = 0
	aTu = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[503])))
	aTv = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[82])))
	aTw = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[1])))
	aTx = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[509])))
	ee = Fn2377(m, nF+689616, vr, aTu, vr, aTv, aTw, aTx)
	a = m.M
	if ee == vr {
		goto c6
	}
	aTy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ee)+76)) = ap
	nG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < nG {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = nG + 1
	if nG == 1073741823 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = nG
	if nG != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
c9:
	aTz = *(*int32)(unsafe.Add(a, uint32(d)))
	aTA = m.G9
	aTB = m.G1
	Xb = *(*int32)(unsafe.Add(a, uint32(aTB)+uint32(_consts[505])))
	if aTz != aTA {
		goto tD
	}
	aTC = m.Env.PyDict_SetItem(m, b, Xb, ee)
	a = m.M
	Xc = aTC
tE:
	if 0 <= Xc {
		goto tF
	}
	B = b
	C = vq
	D = ee
	E = 0
	goto e
tx:
	aTn = m.Env.PyObject_SetItem(m, b, W4, ed)
	a = m.M
	W5 = aTn
	goto ty
tz:
	W7 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < W7 {
		goto ag
	}
	W8 = W7 + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = W8
	if W8 == 0 {
		Xf = ed
		goto jD
	}
	goto ag
tD:
	aTD = m.Env.PyObject_SetItem(m, b, Xb, ee)
	a = m.M
	Xc = aTD
	goto tE
tF:
	Xd = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < Xd {
		goto ag
	}
	Xe = Xd + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = Xe
	if Xe != 0 {
		goto ag
	}
	Xf = ee
	goto jD
c7:
	B = b
	C = vs
	D = ef
	E = 0
	goto e
tA:
	aTT = m.Env.PyObject_SetItem(m, b, Xi, eg)
	a = m.M
	Xj = aTT
	goto tB
tC:
	Xl = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < Xl {
		goto jE
	}
	Xm = Xl + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = Xm
	if Xm != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
jE:
	vu = 1022
	eh = m.Env.PyDict_New(m)
	a = m.M
	if eh == 0 {
		vz = vu
		goto da
	}
	Xn = m.G1
	aTU = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[510])))
	aTV = *(*int32)(unsafe.Add(a, uint32(Xn)+uint32(_consts[212])))
	aTW = m.Env.PyDict_SetItem(m, eh, aTU, aTV)
	a = m.M
	if aTW < 0 {
		goto db
	}
	Xo = m.G1
	aTX = *(*int32)(unsafe.Add(a, uint32(Xo)+uint32(_consts[88])))
	aTY = *(*int32)(unsafe.Add(a, uint32(Xo)+uint32(_consts[65])))
	aTZ = m.Env.PyDict_SetItem(m, eh, aTX, aTY)
	a = m.M
	if aTZ < 0 {
		goto db
	}
	nJ = m.G1
	vv = 0
	aT0 = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[511])))
	aT1 = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[82])))
	aT2 = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[1])))
	aT3 = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[512])))
	ei = Fn2377(m, nJ+689648, vv, aT0, vv, aT1, aT2, aT3)
	a = m.M
	if ei == vv {
		goto db
	}
	aT4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ei)+76)) = eh
	nK = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < nK {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = nK + 1
	if nK == 1073741823 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = nK
	if nK != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
dc:
	aT5 = *(*int32)(unsafe.Add(a, uint32(d)))
	aT6 = m.G9
	aT7 = m.G1
	Xp = *(*int32)(unsafe.Add(a, uint32(aT7)+uint32(_consts[513])))
	if aT5 != aT6 {
		goto tG
	}
	aT8 = m.Env.PyDict_SetItem(m, b, Xp, ei)
	a = m.M
	Xq = aT8
tH:
	if 0 <= Xq {
		goto tI
	}
	B = b
	C = vu
	D = ei
	E = 0
	goto e
da:
	qX = b
	qY = vz
	qZ = 0
	goto ai
db:
	X8 = 0
	P = b
	Q = vu
	R = X8
	S = X8
	T = eh
	goto h
tG:
	aT9 = m.Env.PyObject_SetItem(m, b, Xp, ei)
	a = m.M
	Xq = aT9
	goto tH
tI:
	Xr = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < Xr {
		goto jF
	}
	Xs = Xr + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = Xs
	if Xs != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
jF:
	vw = 1025
	ej = m.Env.PyDict_New(m)
	a = m.M
	if ej == 0 {
		vz = vw
		goto da
	}
	Xt = m.G1
	aUa = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[514])))
	aUb = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[70])))
	aUc = m.Env.PyDict_SetItem(m, ej, aUa, aUb)
	a = m.M
	if aUc < 0 {
		goto dd
	}
	Xu = m.G1
	aUd = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[88])))
	aUe = *(*int32)(unsafe.Add(a, uint32(Xu)+uint32(_consts[113])))
	aUf = m.Env.PyDict_SetItem(m, ej, aUd, aUe)
	a = m.M
	if aUf < 0 {
		goto dd
	}
	nL = m.G1
	aUg = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[515])))
	Xv = 0
	aUh = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[82])))
	aUi = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[1])))
	aUj = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[516])))
	ek = Fn2377(m, nL+689664, 8, aUg, Xv, aUh, aUi, aUj)
	a = m.M
	if ek == Xv {
		goto dd
	}
	aUk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+76)) = ej
	nM = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < nM {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = nM + 1
	if nM == 1073741823 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = nM
	if nM != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
de:
	aUl = *(*int32)(unsafe.Add(a, uint32(d)))
	aUm = m.G9
	aUn = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(aUn)+uint32(_consts[517])))
	if aUl != aUm {
		goto tJ
	}
	aUo = m.Env.PyDict_SetItem(m, b, Xw, ek)
	a = m.M
	Xx = aUo
tK:
	if 0 <= Xx {
		goto tL
	}
	Xy = 0
	P = b
	Q = vw
	R = Xy
	S = Xy
	T = ek
	goto h
dd:
	B = b
	C = vw
	D = ej
	E = 0
	goto e
tJ:
	aUp = m.Env.PyObject_SetItem(m, b, Xw, ek)
	a = m.M
	Xx = aUp
	goto tK
tL:
	Xz = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < Xz {
		goto jG
	}
	XA = Xz + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = XA
	if XA != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
jG:
	vx = 1030
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		vz = vx
		goto da
	}
	XB = m.G1
	aUq = *(*int32)(unsafe.Add(a, uint32(XB)+uint32(_consts[514])))
	aUr = *(*int32)(unsafe.Add(a, uint32(XB)+uint32(_consts[94])))
	aUs = m.Env.PyDict_SetItem(m, aS, aUq, aUr)
	a = m.M
	if aUs < 0 {
		goto K
	}
	XC = m.G1
	aUt = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[176])))
	aUu = *(*int32)(unsafe.Add(a, uint32(XC)+uint32(_consts[177])))
	aUv = m.Env.PyDict_SetItem(m, aS, aUt, aUu)
	a = m.M
	if aUv < 0 {
		goto K
	}
	XD = m.G1
	aUw = *(*int32)(unsafe.Add(a, uint32(XD)+uint32(_consts[178])))
	aUx = *(*int32)(unsafe.Add(a, uint32(XD)+uint32(_consts[177])))
	aUy = m.Env.PyDict_SetItem(m, aS, aUw, aUx)
	a = m.M
	if aUy < 0 {
		goto K
	}
	XE = m.G1
	aUz = *(*int32)(unsafe.Add(a, uint32(XE)+uint32(_consts[179])))
	aUA = *(*int32)(unsafe.Add(a, uint32(XE)+uint32(_consts[177])))
	aUB = m.Env.PyDict_SetItem(m, aS, aUz, aUA)
	a = m.M
	if aUB < 0 {
		goto K
	}
	XF = m.G1
	aUC = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[88])))
	aUD = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[113])))
	aUE = m.Env.PyDict_SetItem(m, aS, aUC, aUD)
	a = m.M
	if aUE < 0 {
		goto K
	}
	nN = m.G1
	aUF = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[518])))
	XG = 0
	aUG = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[82])))
	aUH = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[1])))
	aUI = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[519])))
	ci = Fn2377(m, nN+689680, 8, aUF, XG, aUG, aUH, aUI)
	a = m.M
	if ci == XG {
		goto K
	}
	aUJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	aUK = m.G1
	vy = *(*int32)(unsafe.Add(a, uint32(aUK)+uint32(_consts[441])))
	*(*int32)(unsafe.Add(a, uint32(ci)+64)) = vy
	XH = *(*int32)(unsafe.Add(a, uint32(vy)))
	if 1073741823 < XH {
		goto tM
	}
	*(*int32)(unsafe.Add(a, uint32(vy))) = XH + 1
tM:
	*(*int32)(unsafe.Add(a, uint32(ci)+76)) = aS
	nO = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < nO {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = nO + 1
	if nO == 1073741823 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = nO
	if nO != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
df:
	aUL = *(*int32)(unsafe.Add(a, uint32(d)))
	aUM = m.G9
	aUN = m.G1
	XI = *(*int32)(unsafe.Add(a, uint32(aUN)+uint32(_consts[520])))
	if aUL != aUM {
		goto tN
	}
	aUO = m.Env.PyDict_SetItem(m, b, XI, ci)
	a = m.M
	XJ = aUO
tO:
	if 0 <= XJ {
		goto tP
	}
	B = b
	C = vx
	D = ci
	E = 0
	goto e
K:
	X7 = 0
	P = b
	Q = vx
	R = X7
	S = X7
	T = aS
	goto h
tN:
	aUP = m.Env.PyObject_SetItem(m, b, XI, ci)
	a = m.M
	XJ = aUP
	goto tO
tP:
	XK = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < XK {
		goto jH
	}
	XL = XK + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = XL
	if XL != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
jH:
	XM = m.G1
	aUQ = *(*int32)(unsafe.Add(a, uint32(XM)+uint32(_consts[4])))
	aUR = *(*int32)(unsafe.Add(a, uint32(XM)+uint32(_consts[77])))
	aUS = m.G8
	hr = Fn2380(m, aUS, aUR, aUQ, b)
	a = m.M
	if hr == 0 {
		qX = b
		qY = 282
		qZ = 0
		goto ai
	}
	aUT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hr)
	a = m.M
	XN = m.G1
	aUU = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[1])))
	aUV = *(*int32)(unsafe.Add(a, uint32(XN)+uint32(_consts[77])))
	aUW = m.Env.PyDict_SetItem(m, aUU, aUV, hr)
	a = m.M
	if !(0 <= aUW) {
		B = b
		C = 282
		D = hr
		E = 0
		goto e
	}
	XO = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < XO {
		goto jI
	}
	XP = XO + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = XP
	if XP != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
jI:
	XQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < XQ {
		goto jJ
	}
	XR = XQ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = XR
	if XR != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
jJ:
	aUX = m.G1
	aUY = *(*int32)(unsafe.Add(a, uint32(aUX)+uint32(_consts[40])))
	fp = Fn2371(m, aUY)
	a = m.M
	if fp == 0 {
		goto jK
	}
	aUZ = m.G1
	XS = *(*int32)(unsafe.Add(a, uint32(aUZ)+uint32(_consts[521])))
	aU0 = *(*int32)(unsafe.Add(a, uint32(fp)+4))
	XT = *(*int32)(unsafe.Add(a, uint32(aU0)+72))
	if XT == 0 {
		goto tQ
	}
	aU1 = m.T0[XT].(func(*base.Module, int32, int32) int32)(m, fp, XS)
	a = m.M
	hs = aU1
tR:
	if hs != 0 {
		goto tS
	}
	XU = 0
	rg = c
	rh = ay
	ri = 1047
	rj = XU
	rk = XU
	rl = fp
	goto ks
jK:
	q = c
	r = 1
	s = 1047
	goto c
tQ:
	aU2 = m.Env.PyObject_GetAttr(m, fp, XS)
	a = m.M
	hs = aU2
	goto tR
tS:
	XV = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < XV {
		goto jL
	}
	XW = XV + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = XW
	if XW != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
jL:
	aU3 = m.G1
	aU4 = *(*int32)(unsafe.Add(a, uint32(aU3)+uint32(_consts[77])))
	nP = Fn2371(m, aU4)
	a = m.M
	if nP == 0 {
		Zg = 1047
		Zh = hs
		goto mf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = nP
	qr = Fn2378(m, hs, c+52, -2147483647)
	a = m.M
	XX = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < XX {
		goto jM
	}
	XY = XX + -1
	*(*int32)(unsafe.Add(a, uint32(nP))) = XY
	if XY != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, nP)
	a = m.M
jM:
	XZ = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < XZ {
		goto jN
	}
	X0 = XZ + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = X0
	if X0 != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
jN:
	if qr == 0 {
		goto jK
	}
	X1 = *(*int32)(unsafe.Add(a, uint32(qr)))
	if 1073741823 < X1 {
		goto jO
	}
	X2 = X1 + -1
	*(*int32)(unsafe.Add(a, uint32(qr))) = X2
	if X2 != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, qr)
	a = m.M
jO:
	iu = m.Env.PyDict_New(m)
	a = m.M
	if iu == 0 {
		goto a
	}
	X3 = 0
	X4 = m.G1
	aU5 = *(*int32)(unsafe.Add(a, uint32(X4)+uint32(_consts[1])))
	aU6 = *(*int32)(unsafe.Add(a, uint32(X4)+uint32(_consts[522])))
	aU7 = m.Env.PyDict_SetItem(m, aU5, aU6, iu)
	a = m.M
	if !(X3 <= aU7) {
		qX = iu
		qY = 1
		qZ = X3
		goto ai
	}
	X5 = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < X5 {
		el = c
		goto x
	}
	X6 = X5 + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = X6
	if X6 != 0 {
		el = c
		goto x
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
	el = c
	goto x
jT:
	aVf = m.Env.PyErr_Occurred(m)
	a = m.M
	if aVf != 0 {
		el = q
		goto x
	}
	aVg = m.G1
	aVh = m.G3
	aVi = *(*int32)(unsafe.Add(a, uint32(aVh)))
	m.Env.PyErr_SetString(m, aVi, aVg+47808)
	a = m.M
	el = q
	goto x
jV:
	aaN = 0
	goto jW
}
