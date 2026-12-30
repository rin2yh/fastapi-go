//go:build !arm64 && !amd64

package p5

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p4"
	"unsafe"
)

func Fn8705(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa5, c, aa6, vR, aa7, aa8, aa9, vS, vT, pt, rd, vU, vV, vW, vX, vY int32
	var vZ, re, aba, abb, abc, abd, rf, v0, rg, v1, abe, v2, rh, abf, v3, abg int32
	var v4, v5, v6, v7, v8, v9, wa, ri, aB, iI, wb, wc, rj, abh, abi, gY int32
	var pu, f7, abj, abk, wd, we, abl, wf, wg, rk, iJ, abm, abn, rl, pv, rm int32
	var rn, pw, px, ro, rp, py, rq, abo, abp, wh, wi, pz, abq, pA, wj, wk int32
	var abr, wl, wm, rr, pB, wn, abs, wo, wp, rs, rt, wq, wr, ws, wt, wu int32
	var ru, wv, abt, abu, abv, ww, gZ, abw, wx, pC, abx, wy, aby, wz, abz, wA int32
	var abA, abB, wB, iK, wC, wD, wE, wF, abC, abD, wG, abE, abF, wH, abG, iL int32
	var iM, wI, wJ, wK, wL, wM, abH, wN, abI, abJ, rv, abK, wO, abL, abM, abN int32
	var rw, abO, abP, abQ, abR, rx, abS, abT, wP, abU, abV, abW, abX, abY, abZ, ab0 int32
	var ab1, ab2, ab3, ab4, ab5, ab6, ab7, ab8, ab9, d, iN, aca, acb, g0, wQ, acc int32
	var acd, ace, wR, wS, iO, acf, acg, g1, wT, ach, aci, acj, wU, wV, iP, ack int32
	var acl, g2, wW, acm, acn, aco, wX, wY, iQ, acp, acq, g3, wZ, acr, acs, act int32
	var w0, w1, iR, acu, acv, g4, w2, acw, acx, acy, w3, w4, iS, acz, acA, g5 int32
	var w5, acB, acC, acD, w6, w7, iT, acE, acF, g6, w8, acG, acH, acI, w9, xa int32
	var ry, acJ, acK, rz, acL, ba, xb, xc, pD, xd, g7, xe, acM, acN, acO, xf int32
	var xg, g8, xh, acP, acQ, acR, xi, xj, xk, xl, iU, acS, acT, acU, acV, rA int32
	var acW, ac, pE, xm, xn, xo, fq, xp, g9, xq, acX, acY, acZ, xr, xs, ha int32
	var xt, ac0, ac1, ac2, xu, xv, hb, xw, ac3, ac4, ac5, xx, xy, hc, xz, ac6 int32
	var ac7, ac8, xA, xB, xC, xD, xE, ac9, rB, ada, f8, adb, xF, hd, xG, adc int32
	var add, ade, xH, xI, xJ, xK, xL, adf, rC, adg, f9, adh, xM, he, xN, adi int32
	var adj, adk, xO, xP, xQ, xR, xS, adl, rD, adm, ga, adn, xT, hf, xU, ado int32
	var adp, adq, xV, xW, xX, xY, fr, adr, ads, adt, adu, adv, adw, xZ, hg, gb int32
	var adx, ady, adz, adA, adB, rE, x0, hh, adC, adD, adE, x1, x2, x3, x4, x5 int32
	var iV, adF, adG, hi, x6, adH, adI, adJ, x7, x8, hj, adK, adL, adM, adN, adO int32
	var rF, adP, X, iW, x9, ya, yb, yc, bb, yd, hk, ye, adQ, adR, adS, yf int32
	var yg, hl, yh, adT, adU, adV, yi, yj, hm, yk, adW, adX, adY, yl, ym, hn int32
	var yn, adZ, ad0, ad1, yo, yp, ho, yq, ad2, ad3, ad4, yr, ys, yt, yu, yv int32
	var ad5, rG, ad6, gc, ad7, yw, hp, yx, ad8, ad9, aea, yy, yz, yA, yB, pF int32
	var aeb, aec, aed, rH, aee, aC, rI, yC, yD, hq, yE, hr, yF, aef, aeg, aeh int32
	var yG, yH, hs, yI, aei, aej, aek, yJ, yK, ht, yL, ael, aem, aen, yM, yN int32
	var yO, yP, yQ, aeo, rJ, aep, gd, aeq, yR, hu, yS, aer, aes, aet, yT, yU int32
	var yV, yW, yX, rK, aeu, bc, yY, yZ, pG, y0, hv, y1, aev, aew, aex, y2 int32
	var y3, hw, y4, aey, aez, aeA, y5, y6, y7, y8, fs, aeB, aeC, aeD, aeE, aeF int32
	var aeG, aeH, hx, hy, aeI, aeJ, aeK, aeL, aeM, rL, y9, hz, aeN, aeO, aeP, za int32
	var zb, zc, zd, ze, rM, aeQ, aeR, zf, aeS, ge, zg, aeT, zh, hA, zi, aeU int32
	var aeV, aeW, zj, zk, zl, zm, pH, aeX, aeY, aeZ, ae0, bd, zn, zo, pI, zp int32
	var hB, zq, ae1, ae2, ae3, zr, zs, hC, zt, ae4, ae5, ae6, zu, zv, zw, zx int32
	var pJ, ae7, ae8, ae9, afa, be, zy, zz, pK, zA, hD, zB, afb, afc, afd, zC int32
	var zD, hE, zE, afe, aff, afg, zF, zG, zH, zI, afh, afi, bf, afj, afk, afl int32
	var afm, zJ, zK, zL, zM, zN, rN, afn, afo, zO, afp, gf, zP, afq, zQ, hF int32
	var zR, afr, afs, aft, zS, zT, zU, zV, pL, afu, afv, afw, afx, bg, zW, zX int32
	var pM, zY, hG, zZ, afy, afz, afA, z0, z1, hH, z2, afB, afC, afD, z3, z4 int32
	var z5, z6, rO, afE, afF, z7, afG, gg, z8, afH, z9, hI, Aa, afI, afJ, afK int32
	var Ab, Ac, Ad, Ae, rP, afL, afM, Af, afN, gh, Ag, afO, Ah, hJ, Ai, afP int32
	var afQ, afR, Aj, Ak, Al, Am, rQ, afS, afT, An, afU, gi, Ao, afV, Ap, hK int32
	var Aq, afW, afX, afY, Ar, As, At, Au, afZ, af0, aY, hL, af1, af2, ft, af3 int32
	var Av, af4, Aw, af5, af6, cg, Ax, Ay, af7, af8, fu, af9, Az, aga, AA, agb int32
	var agc, gj, AB, AC, hM, AD, AE, AF, AG, AH, hN, AI, AJ, AK, AL, rR int32
	var AM, agd, age, agf, AN, AO, agg, agh, hO, agi, hP, AP, AQ, agj, hQ, AR int32
	var AS, AT, rS, AU, agk, agl, agm, AV, AW, agn, ago, hR, agp, agq, hS, AX int32
	var AY, AZ, A0, agr, ags, agt, A1, A2, fv, A3, A4, agu, agv, agw, A5, A6 int32
	var agx, agy, agz, rT, A7, agA, agB, agC, A8, A9, agD, agE, hT, agF, agG, hU int32
	var Ba, Bb, Bc, Bd, agH, agI, agJ, Be, Bf, agK, agL, Z, Bg, aD, Bh, Bi int32
	var Bj, iX, bh, rU, Bk, agM, agN, ch, Bl, Bm, agO, agP, Bn, Bo, agQ, agR int32
	var gk, agS, Bp, agT, agU, agV, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, agW int32
	var agX, hV, Bz, BA, agY, agZ, ag0, BB, BC, rV, ag1, ag2, ag3, ag4, BD, ag5 int32
	var ag6, iY, ag7, ag8, ag9, hW, BE, BF, BG, BH, aha, ahb, ahc, BI, BJ, BK int32
	var ahd, ahe, iZ, ahf, ahg, ahh, hX, BL, BM, BN, BO, ahi, ahj, ahk, BP, BQ int32
	var BR, ahl, ahm, i0, ahn, aho, ahp, hY, BS, BT, pN, BU, ahq, ahr, ahs, BV int32
	var BW, aht, ahu, gl, ahv, ahw, hZ, h0, BX, BY, BZ, B0, ahx, h1, B1, B2 int32
	var B3, B4, B5, ahy, ahz, ahA, B6, B7, ahB, ahC, gm, ahD, ahE, h2, B8, ahF int32
	var gn, B9, h3, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, ahG, ahH int32
	var ahI, Cl, Cm, rW, ahJ, ahK, ahL, ahM, Cn, rX, ahN, Co, ahO, H, bi, Cp int32
	var Cq, ahP, ahQ, ahR, Cr, Cs, ahS, ahT, ahU, ahV, ahW, ahX, Ct, ahY, ahZ, Cu int32
	var Cv, Cw, Cx, rY, aZ, Cy, ah0, ah1, ah2, Cz, ah3, ah4, ah5, CA, ah6, ah7 int32
	var ah8, CB, ah9, aia, aib, i1, aic, CC, aid, aie, aif, gp, aig, i2, aih, aii int32
	var gq, CD, CE, aij, aik, ail, CF, aim, ain, CG, CH, CI, CJ, bj, CK, CL int32
	var aio, aip, aiq, CM, CN, air, ais, ait, rZ, i3, aiu, aiv, aiw, aix, ci, aiy int32
	var i4, aiz, aiA, aiB, CO, aiC, aiD, CP, CQ, CR, CS, cj, CT, CU, aiE, aiF int32
	var aiG, r0, CV, CW, aiH, aiI, aiJ, pO, i5, aiK, aiL, aiM, aiN, ck, aiO, i6 int32
	var aiP, aiQ, aiR, CX, aiS, aiT, CY, CZ, C0, C1, bk, C2, C3, C4, aiU, aiV int32
	var aiW, C5, C6, aiX, aiY, aiZ, r1, i7, ai0, ai1, ai2, ai3, cl, ai4, i8, ai5 int32
	var ai6, ai7, C7, ai8, ai9, C8, C9, Da, Db, Dc, aja, ajb, ajc, bl, Dd, ajd int32
	var r2, aje, ajf, fw, ajg, De, ajh, Df, aji, ajj, gr, Dg, Dh, ajk, Di, ajl int32
	var gs, Dj, i9, Dk, Dl, Dm, Dn, Do, r3, Dp, h4, Dq, Dr, Ds, Dt, ajm int32
	var ajn, ajo, Du, Dv, Dw, Dx, Dy, Dz, DA, DB, pP, ajp, DC, ajq, ajr, b int32
	var fx, DD, DE, ajs, ajt, aju, ajv, ajw, ajx, DF, ajy, ajz, DG, DH, e, DI int32
	var DJ, ajA, ajB, DK, DL, DM, ajC, ajD, DN, DO, DP, fy, DQ, ajE, ajF, ajG int32
	var ajH, ajI, ajJ, DR, ajK, ajL, DS, DT, DU, DV, aE, DW, DX, DY, ajM, ajN int32
	var ajO, DZ, D0, ajP, ajQ, ajR, D1, D2, ajS, ajT, ajU, D3, D4, ajV, ajW, ajX int32
	var pQ, ja, ajY, ajZ, aj0, aj1, ao, aj2, r4, aj3, aj4, D5, aj5, aj6, D6, r5 int32
	var r6, r7, r8, r9, D7, aj7, aj8, jb, aj9, aka, akb, D8, akc, akd, D9, Ea int32
	var Eb, Ec, sa, fz, Ed, ake, akf, akg, jc, sb, akh, aki, akj, akk, gt, akl int32
	var jd, akm, akn, gu, Ee, Ef, ako, akp, akq, Eg, akr, aks, Eh, Ei, Ej, Ek int32
	var fA, El, Em, akt, aku, akv, pR, je, akw, akx, aky, akz, gv, akA, jf, En int32
	var akB, akC, gw, Eo, Ep, Eq, akD, akE, akF, Er, akG, akH, Es, Et, Eu, Ev int32
	var cm, Ew, Ex, Ey, akI, akJ, akK, sc, jg, akL, akM, akN, akO, cn, akP, jh int32
	var akQ, akR, akS, Ez, akT, akU, EA, EB, EC, ED, sd, bm, EE, akV, akW, akX int32
	var EF, akY, akZ, ak0, ji, EG, ak1, ak2, ak3, ak4, co, jj, ak5, jk, ak6, ak7 int32
	var ak8, EH, ak9, ala, EI, EJ, EK, EL, a0, EM, EN, EO, alb, alc, ald, EP int32
	var EQ, ale, alf, alg, ER, ES, alh, ali, alj, se, jl, alk, all, alm, aln, bn int32
	var alo, alp, sf, ET, jm, alq, alr, als, EU, alt, alu, EV, EW, EX, EY, sg int32
	var bo, EZ, alv, alw, alx, E0, aly, alz, alA, jn, E1, alB, alC, alD, alE, cp int32
	var jo, alF, jp, alG, alH, alI, E2, alJ, alK, E3, E4, E5, E6, a1, E7, E8 int32
	var E9, alL, alM, alN, Fa, Fb, alO, alP, alQ, Fc, Fd, alR, alS, alT, sh, jq int32
	var alU, alV, alW, alX, bp, alY, alZ, si, Fe, jr, al0, al1, al2, Ff, al3, al4 int32
	var Fg, Fh, Fi, Fj, sj, a2, Fk, al5, al6, al7, Fl, al8, al9, ama, Fm, amb int32
	var amc, amd, js, Fn, ame, amf, amg, amh, bq, jt, ami, amj, sk, Fo, ju, amk int32
	var aml, amm, Fp, amn, amo, Fq, Fr, Fs, Ft, br, Fu, Fv, Fw, amp, amq, amr int32
	var Fx, Fy, ams, amt, amu, sl, jv, amv, amw, amx, amy, cq, amz, jw, amA, amB int32
	var amC, Fz, amD, amE, FA, FB, FC, FD, sm, bs, FE, amF, amG, amH, FF, amI int32
	var amJ, amK, jx, FG, amL, amM, amN, amO, cr, jy, amP, jz, amQ, amR, amS, FH int32
	var amT, amU, FI, FJ, FK, FL, bt, FM, FN, FO, amV, amW, amX, FP, FQ, amY int32
	var amZ, am0, sn, jA, am1, am2, am3, am4, cs, am5, jB, am6, am7, am8, FR, am9 int32
	var ana, FS, FT, FU, FV, so, bu, FW, anb, anc, and, FX, ane, anf, ang, jC int32
	var FY, anh, ani, anj, ank, ct, jD, anl, jE, anm, ann, ano, FZ, anp, anq, F0 int32
	var F1, F2, F3, bv, F4, F5, F6, anr, ans, ant, F7, F8, anu, anv, anw, sp int32
	var jF, anx, anz, anA, anB, cu, anC, jG, anD, anE, anF, F9, anG, anH, Ga, Gb int32
	var Gc, Gd, sq, bw, Ge, anI, anJ, anK, Gf, anL, anM, anN, jH, Gg, anO, anP int32
	var anQ, anR, cv, jI, anS, jJ, anT, anU, anV, Gh, anW, anX, Gi, Gj, Gk, Gl int32
	var bx, Gm, Gn, Go, anY, anZ, an0, Gp, Gq, an1, an2, an3, sr, jK, an4, an5 int32
	var an6, an7, cw, an8, jL, an9, aoa, aob, Gr, aoc, aod, Gs, Gt, Gu, Gv, ss int32
	var by, Gw, aoe, aof, aog, Gx, aoh, aoi, aoj, jM, Gy, aok, aol, aom, aon, cx int32
	var jN, aoo, jO, aop, aoq, aor, Gz, aos, aot, GA, GB, GC, GD, bz, GE, GF int32
	var GG, aou, aov, aow, GH, GI, aox, aoy, aoz, st, jP, aoA, aoB, aoC, aoD, cy int32
	var aoE, jQ, aoF, aoG, aoH, GJ, aoI, aoJ, GK, GL, GM, GN, su, bA, GO, aoK int32
	var aoL, aoM, GP, aoN, aoO, aoP, jR, GQ, aoQ, aoR, aoS, aoT, cz, jS, aoU, jT int32
	var aoV, aoW, aoX, GR, aoY, aoZ, GS, GT, GU, GV, bB, GW, GX, GY, ao0, ao1 int32
	var ao2, GZ, G4, ao3, ao4, ao5, sv, jU, ao6, ao7, ao8, ao9, cA, apa, jV, apb int32
	var apc, apd, G9, ape, apf, Ha, Hb, Hc, Hd, sw, bC, He, apg, aph, api, Hf int32
	var apj, apk, apl, jW, Hg, apm, apn, apo, app, cB, jX, apq, jY, apr, aps, apt int32
	var Hh, apu, apv, Hi, Hj, Hk, Hl, bD, Hm, Hn, Ho, apw, apx, apy, Hp, Hq int32
	var apz, apA, apB, sx, jZ, apC, apD, apE, apF, cC, apG, j0, apH, apI, apJ, Hr int32
	var apK, apL, Hs, Ht, Hu, Hv, sy, bE, Hw, apM, apN, apO, Hx, apP, apQ, apR int32
	var j1, Hy, apS, apT, apU, apV, cD, j2, apW, j3, apX, apY, apZ, Hz, ap0, ap1 int32
	var HA, HB, HC, HD, bF, HE, HF, HG, ap2, ap3, ap4, HH, HI, ap5, ap6, ap7 int32
	var sz, j4, ap8, ap9, aqa, aqb, cE, aqc, j5, aqd, aqe, aqf, HJ, aqg, aqh, HK int32
	var HL, HM, HN, sA, bG, HO, aqi, aqj, aqk, HP, aql, aqm, aqn, j6, HQ, aqo int32
	var aqp, aqq, aqr, cF, j7, aqs, j8, aqt, aqu, aqv, HR, aqw, aqx, HS, HT, HU int32
	var HV, a3, HW, HX, HY, aqy, aqz, aqA, HZ, H0, aqB, aqC, aqD, H1, H2, aqE int32
	var aqF, aqG, sB, j9, aqH, aqI, aqJ, aqK, cG, aqL, ka, aqM, aqN, aqO, H3, aqP int32
	var aqQ, H4, H5, H6, H7, sC, bH, H8, aqR, aqS, aqT, H9, aqU, aqV, aqW, kb int32
	var Ia, aqX, aqY, aqZ, aq0, cH, kc, aq1, kd, aq2, aq3, aq4, Ib, aq5, aq6, Ic int32
	var Id, Ie, If, cI, Ig, Ih, Ii, aq7, aq8, aq9, Ij, Ik, ara, arb, arc, pS int32
	var ke, ard, are, arf, arg, cJ, arh, kf, ari, arj, ark, Il, arl, arm, Im, In int32
	var Io, Ip, sD, bI, Iq, arn, aro, arp, Ir, arq, arr, ars, kg, Is, art, aru int32
	var arv, arw, cK, kh, arx, ki, ary, arz, arA, It, arB, arC, Iu, Iv, Iw, Ix int32
	var cL, Iy, Iz, arD, arE, arF, IA, IB, arG, arH, arI, pT, kj, arJ, arK, arL int32
	var arM, cM, arN, kk, arO, arP, arQ, IC, arR, arS, ID, IE, IF, IG, sE, bJ int32
	var IH, arT, arU, arV, II, arW, arX, arY, kl, IJ, arZ, ar0, ar1, ar2, cN, km int32
	var ar3, kn, ar4, ar5, ar6, IK, ar7, ar8, IL, IM, IN, IO, cO, IP, IQ, ar9 int32
	var asa, asb, IR, IS, asc, asd, ase, pU, ko, asf, asg, ash, asi, cP, asj, kp int32
	var ask, asl, asm, IT, asn, aso, IU, IV, IW, IX, sF, bK, IY, asp, asq, asr int32
	var IZ, ass, ast, asu, kq, I0, asv, asw, asx, asy, cQ, kr, asz, ks, asA, asB int32
	var asC, I1, asD, asE, I2, I3, I4, I5, cR, I6, I7, asF, asG, asH, I8, I9 int32
	var asI, asJ, asK, pV, kt, asL, asM, asN, asO, cS, asP, ku, asQ, asR, asS, Ja int32
	var asT, asU, Jb, Jc, Jd, Je, sG, bL, Jf, asV, asW, asX, Jg, asY, asZ, as0 int32
	var kv, Jh, as1, as2, as3, as4, cT, kw, as5, kx, as6, as7, as8, Ji, as9, ata int32
	var Jj, Jk, Jl, Jm, sH, atb, atc, h5, sI, atd, Jn, ate, gx, Jo, gy, Jp int32
	var Jq, Jr, Js, gz, gA, gB, atf, atg, h6, cU, sJ, Jt, Ju, ath, ati, atj int32
	var Jv, Jw, atk, atl, atm, pW, ky, atn, ato, atp, atq, gC, atr, kz, kA, Jx int32
	var Jy, Jz, JA, gD, JB, JC, JD, JE, ats, att, atu, JF, atv, atw, JG, JH int32
	var JI, JJ, sK, atx, aty, h7, sL, atz, JK, atA, gE, JL, fB, JM, JN, JO int32
	var JP, JQ, JR, atB, atC, h8, JS, cV, JT, JU, atD, atE, atF, JV, atG, atH int32
	var atI, kB, sM, atJ, atK, atL, atM, gF, atN, kC, kD, JW, JX, JY, JZ, J0 int32
	var gG, J1, J2, J3, J4, atO, atP, atQ, J5, atR, atS, J6, J7, J8, J9, cW int32
	var Ka, Kb, atT, atU, atV, Kc, Kd, atW, atX, atY, pX, kE, atZ, at0, at1, at2 int32
	var cX, at3, kF, at4, at5, at6, Ke, at7, at8, Kf, Kg, Kh, Ki, sN, bM, Kj int32
	var at9, aua, aub, Kk, auc, aud, aue, kG, Kl, auf, aug, auh, aui, cY, Km, auj int32
	var kH, auk, aul, aum, Kn, aun, auo, Ko, Kp, Kq, Kr, cZ, Ks, Kt, aup, auq int32
	var aur, Ku, Kv, aus, aut, auu, pY, kI, auv, auw, aux, auy, c0, auz, kJ, auA int32
	var auB, auC, Kw, auD, auE, Kx, Ky, Kz, KA, sO, bN, KB, auF, auG, auH, KC int32
	var auI, auJ, auK, kK, KD, auL, auM, auN, auO, c1, KE, auP, kL, auQ, auR, auS int32
	var KF, auT, auU, KG, KH, KI, KJ, c2, KK, KL, auV, auW, auX, KM, KN, auY int32
	var auZ, au0, pZ, kM, au1, au2, au3, au4, c3, au5, kN, au6, au7, au8, KO, au9 int32
	var ava, KP, KQ, KR, KS, sP, bO, KT, avb, avc, avd, KU, ave, avf, avg, kO int32
	var KV, avh, avi, avj, avk, c4, KW, avl, kP, avm, avn, avo, KX, avp, avq, KY int32
	var KZ, K0, K1, c5, K2, K3, avr, avs, avt, K4, K5, avu, avv, avw, p0, kQ int32
	var avx, avy, avz, avA, c6, avB, kR, avC, avD, avE, K6, avF, avG, K7, K8, K9 int32
	var La, sQ, bP, Lb, avH, avI, avJ, Lc, avK, avL, avM, kS, Ld, avN, avO, avP int32
	var avQ, c7, Le, avR, kT, avS, avT, avU, Lf, avV, avW, Lg, Lh, Li, Lj, c8 int32
	var Lk, Ll, avX, avY, avZ, Lm, Ln, av0, av1, av2, p1, kU, av3, av4, av5, av6 int32
	var c9, av7, kV, av8, av9, awa, Lo, awb, awc, Lp, Lq, Lr, Ls, sR, bQ, Lt int32
	var awd, awe, awf, Lu, awg, awh, awi, kW, Lv, awj, awk, awl, awm, da, Lw, awn int32
	var kX, awo, awp, awq, Lx, awr, aws, Ly, Lz, LA, LB, db, LC, LD, awt, awu int32
	var awv, LE, LF, aww, awx, awy, p2, kY, awz, awA, awB, awC, dc, awD, kZ, awE int32
	var awF, awG, LG, awH, awI, LH, LI, LJ, LK, sS, bR, LL, awJ, awK, awL, LM int32
	var awM, awN, awO, k0, LN, awP, awQ, awR, awS, dd, LO, awT, k1, awU, awV, awW int32
	var LP, awX, awY, LQ, LR, LS, LT, de, LU, LV, awZ, aw0, aw1, LW, LX, aw2 int32
	var aw3, aw4, p3, k2, aw5, aw6, aw7, aw8, df, aw9, k3, axa, axb, axc, LY, axd int32
	var axe, LZ, L0, L3, L5, sT, bS, L7, axf, axg, axh, Ma, axi, axj, axk, k4 int32
	var Mb, axl, axm, axn, axo, dg, Mc, axp, k5, axq, axr, axs, Md, axt, axu, Me int32
	var Mf, Mg, Mh, dh, Mi, Mj, axv, axw, axx, Mk, Ml, axy, axz, axA, p4, k6 int32
	var axB, axC, axD, axE, di, axF, k7, axG, axH, axI, Mm, axJ, axK, Mn, Mo, Mp int32
	var Mq, sU, bT, Mr, axL, axM, axN, Ms, axO, axP, axQ, k8, Mt, axR, axS, axT int32
	var axU, dj, Mu, axV, k9, axW, axX, axY, Mv, axZ, ax0, Mw, Mx, My, Mz, dk int32
	var MA, MB, ax1, ax2, ax3, MC, MD, ax4, ax5, ax6, p5, la, ax7, ax8, ax9, aya int32
	var dl, ayb, lb, ayc, ayd, aye, ME, ayf, ayg, MF, MG, MH, MI, sV, bU, MJ int32
	var ayh, ayi, ayj, MK, ayk, ayl, aym, lc, ML, ayn, ayo, ayp, ayq, dm, MM, ayr int32
	var ld, ays, ayt, ayu, MN, ayv, ayw, MO, MP, MQ, MR, dn, MS, MT, ayx, ayy int32
	var ayz, MU, MV, ayA, ayB, ayC, p6, le, ayD, ayE, ayF, ayG, do, ayH, lf, ayI int32
	var ayJ, ayK, MW, ayL, ayM, MX, MY, MZ, M0, sW, bV, M1, ayN, ayO, ayP, M2 int32
	var ayQ, ayR, ayS, lg, M3, ayT, ayU, ayV, ayW, dp, M4, ayX, lh, ayY, ayZ, ay0 int32
	var M5, ay1, ay2, M6, M7, M8, M9, bW, Na, Nb, ay3, ay4, ay5, Nc, Nd, ay6 int32
	var ay7, ay8, Ne, Nf, ay9, aza, azb, p7, li, azc, azd, aze, azf, dq, azg, lj int32
	var azh, azi, azj, Ng, azk, azl, Nh, Ni, Nj, Nk, Nl, sX, bX, Nm, azm, azn int32
	var azo, Nn, azp, azq, azr, lk, No, azs, azt, azu, azv, dr, Np, azw, ll, azx int32
	var azy, azz, Nq, azA, azB, Nr, Ns, Nt, Nu, ds, Nv, Nw, azC, azD, azE, Nx int32
	var Ny, azF, azG, azH, p8, lm, azI, azJ, azK, azL, dt, azM, ln, azN, azO, azP int32
	var Nz, azQ, azR, NA, NB, NC, ND, NE, sY, bY, NF, azS, azT, azU, NG, azV int32
	var azW, azX, lo, NH, azY, azZ, az0, az1, du, NI, az2, lp, az3, az4, az5, NJ int32
	var az6, az7, NK, NL, NM, NN, dv, NO, NP, az8, az9, aAa, NQ, NR, aAb, aAc int32
	var aAd, p9, lq, aAe, aAf, aAg, aAh, dw, aAi, lr, aAj, aAk, aAl, NS, aAm, aAn int32
	var NT, NU, NV, NW, NX, dx, NY, NZ, aAo, aAp, aAq, N0, N1, aAr, aAs, aAt int32
	var sZ, ls, aAu, aAv, aAw, aAx, gH, aAy, lt, aAz, aAA, gI, N2, N3, s0, aAB int32
	var aAC, aAD, N4, aAE, aAF, N5, N6, N7, N8, s1, dy, N9, aAG, aAH, aAI, Oa int32
	var aAJ, aAK, aAL, lu, s2, aAM, aAN, aAO, aAP, dz, aAQ, lv, aAR, aAS, aAT, Ob int32
	var aAU, aAV, Oc, lw, Od, Oe, s3, bZ, Of, aAW, aAX, aAY, Og, aAZ, aA0, aA1 int32
	var Oh, aA2, aA3, aA4, lx, s4, aA5, aA6, aA7, aA8, dA, aA9, ly, aBa, aBb, aBc int32
	var Oi, aBd, aBe, Oj, Ok, Ol, Om, s5, dB, On, aBf, aBg, aBh, Oo, aBi, aBj int32
	var aBk, lz, s6, aBl, aBm, aBn, aBo, dC, aBp, lA, aBq, aBr, aBs, Op, aBt, aBu int32
	var Oq, lB, Or, Os, s7, dD, Ot, aBv, aBw, aBx, Ou, aBy, aBz, aBA, lC, s8 int32
	var aBB, aBC, aBD, aBE, dE, aBF, lD, aBG, aBH, aBI, Ov, aBJ, aBK, Ow, Ox, Oy int32
	var Oz, s9, dF, OA, aBL, aBM, aBN, OB, aBO, aBP, aBQ, lE, ta, aBR, aBS, aBT int32
	var aBU, dG, aBV, lF, aBW, aBX, aBY, OC, aBZ, aB0, OD, lG, OE, OF, tb, dH int32
	var OG, aB1, aB2, aB3, OH, aB4, aB5, aB6, lH, tc, aB7, aB8, aB9, aCa, dI, aCb int32
	var lI, aCc, aCd, aCe, OI, aCf, aCg, OJ, OK, OL, OM, td, dJ, ON, aCh, aCi int32
	var aCj, OO, aCk, aCl, aCm, lJ, te, aCn, aCo, aCp, aCq, dK, aCr, lK, aCs, aCt int32
	var aCu, OP, aCv, aCw, OQ, lL, OR, OS, tf, a4, OT, aCx, aCy, aCz, OU, aCA int32
	var aCB, aCC, OV, aCD, aCE, aCF, OW, aCG, aCH, aCI, lM, tg, aCJ, aCK, aCL, aCM int32
	var dL, aCN, lN, aCO, aCP, aCQ, OX, aCR, aCS, OY, OZ, O0, O1, th, dM, O2 int32
	var aCT, aCU, aCV, O3, aCW, aCX, aCY, lO, ti, aCZ, aC0, aC1, aC2, dN, aC3, lP int32
	var aC4, aC5, aC6, O4, aC7, aC8, O5, lQ, O6, O7, tj, dO, O8, aC9, aDa, aDb int32
	var O9, aDc, aDd, aDe, lR, tk, aDf, aDg, aDh, aDi, dP, aDj, lS, aDk, aDl, aDm int32
	var Pa, aDn, aDo, Pb, Pc, Pd, Pe, tl, dQ, Pf, aDp, aDq, aDr, Pg, aDs, aDt int32
	var aDu, lT, tm, aDv, aDw, aDx, aDy, dR, aDz, lU, aDA, aDB, aDC, Ph, aDD, aDE int32
	var Pi, lV, Pj, Pk, tn, b0, Pl, aDF, aDG, aDH, Pm, aDI, aDJ, aDK, Pn, aDL int32
	var aDM, aDN, lW, to, aDO, aDP, aDQ, aDR, dS, aDS, lX, aDT, aDU, aDV, Po, aDW int32
	var aDX, Pp, Pq, Pr, Ps, tp, dT, Pt, aDY, aDZ, aD0, Pu, aD1, aD2, aD3, lY int32
	var tq, aD4, aD5, aD6, aD7, dU, aD8, lZ, aD9, aEa, aEb, Pv, aEc, aEd, Pw, l1 int32
	var Px, Py, tr, dV, Pz, aEe, aEf, aEg, PA, aEh, aEi, aEj, l2, ts, aEk, aEl int32
	var aEm, aEn, dW, aEo, l3, aEp, aEq, aEr, PB, aEs, aEt, PC, PD, PE, PF, tt int32
	var dX, PG, aEu, aEv, aEw, PH, aEx, aEy, aEz, l4, tu, aEA, aEB, aEC, aED, dY int32
	var aEE, l5, aEF, aEG, aEH, PI, aEI, aEJ, PJ, l6, PK, PL, tv, dZ, PM, aEK int32
	var aEL, aEM, PN, aEN, aEO, aEP, l7, tw, aEQ, aER, aES, aET, d0, aEU, l8, aEV int32
	var aEW, aEX, PO, aEY, aEZ, PP, PQ, PR, PS, tx, d1, PT, aE0, aE1, aE2, PU int32
	var aE3, aE4, aE5, l9, ty, aE6, aE7, aE8, aE9, d2, aFa, ma, aFb, aFc, aFd, PV int32
	var aFe, aFf, PW, mb, PX, PY, tz, b1, PZ, aFg, aFh, aFi, P0, aFj, aFk, aFl int32
	var P1, aFm, aFn, aFo, mc, tA, aFp, aFq, aFr, aFs, d3, aFt, md, aFu, aFv, aFw int32
	var P2, aFx, aFy, P3, P4, P5, P6, tB, b2, P7, aFz, aFA, aFB, P8, aFC, aFD int32
	var aFE, P9, aFF, aFG, aFH, me, tC, aFI, aFJ, aFK, aFL, d4, aFM, mf, aFN, aFO int32
	var aFP, Qa, aFQ, aFR, Qb, mg, Qc, Qd, tD, d5, Qe, aFS, aFT, aFU, Qf, aFV int32
	var aFW, aFX, mh, tE, aFY, aFZ, aF0, aF1, d6, aF2, mi, aF3, aF4, aF5, Qg, aF6 int32
	var aF7, Qh, Qi, Qj, Qk, tF, d7, Ql, aF8, aF9, aGa, Qm, aGb, aGc, aGd, mj int32
	var tG, aGe, aGf, aGg, aGh, d8, aGi, mk, aGj, aGk, aGl, Qn, aGm, aGn, Qo, ml int32
	var Qp, Qq, tH, d9, Qr, aGo, aGp, aGq, Qs, aGr, aGs, aGt, mm, tI, aGu, aGv int32
	var aGw, aGx, ea, aGy, mn, aGz, aGA, aGB, Qt, aGC, aGD, Qu, Qv, Qw, Qx, tJ int32
	var eb, Qy, aGE, aGF, aGG, Qz, aGH, aGI, aGJ, mo, tK, aGK, aGL, aGM, aGN, ec int32
	var aGO, mp, aGP, aGQ, aGR, QA, aGS, aGT, QB, mq, QC, QD, tL, ed, QE, aGU int32
	var aGV, aGW, QF, aGX, aGY, aGZ, mr, tM, aG0, aG1, aG2, aG3, ee, aG4, ms, aG5 int32
	var aG6, aG7, QG, aG8, aG9, QH, QI, QJ, QK, tN, ef, QL, aHa, aHb, aHc, QM int32
	var aHd, aHe, aHf, mt, tO, aHg, aHh, aHi, aHj, eg, aHk, mu, aHl, aHm, aHn, QN int32
	var aHo, aHp, QO, mv, QP, QQ, tP, eh, QR, aHq, aHr, aHs, QS, aHt, aHu, aHv int32
	var mw, tQ, aHw, aHx, aHy, aHz, ei, aHA, mx, aHB, aHC, aHD, QT, aHE, aHF, QU int32
	var QV, QW, QX, tR, ej, QY, aHG, aHH, aHI, QZ, aHJ, aHK, aHL, my, tS, aHM int32
	var aHN, aHO, aHP, ek, aHQ, mz, aHR, aHS, aHT, Q0, aHU, aHV, Q1, mA, Q2, Q3 int32
	var tT, el, Q4, aHW, aHX, aHY, Q5, aHZ, aH0, aH1, mB, tU, aH2, aH3, aH4, aH5 int32
	var em, aH6, mC, aH7, aH8, aH9, Q6, aIa, aIb, Q7, Q8, Q9, Ra, tV, en, Rb int32
	var aIc, aId, aIe, Rc, aIf, aIg, aIh, mD, tW, aIi, aIj, aIk, aIl, eo, aIm, mE int32
	var aIn, aIo, aIp, Rd, aIq, aIr, Re, mF, Rf, Rg, tX, ep, Rh, aIs, aIt, aIu int32
	var Ri, aIv, aIw, aIx, mG, tY, aIy, aIz, aIA, aIB, eq, aIC, mH, aID, aIE, aIF int32
	var Rj, aIG, aIH, Rk, Rl, Rm, Rn, tZ, er, Ro, aII, aIJ, aIK, Rp, aIL, aIM int32
	var aIN, mI, t0, aIO, aIP, aIQ, aIR, es, aIS, mJ, aIT, aIU, aIV, Rq, aIW, aIX int32
	var Rr, mK, Rs, Rt, t1, et, Ru, aIY, aIZ, aI0, Rv, aI1, aI2, aI3, mL, t2 int32
	var aI4, aI5, aI6, aI7, eu, aI8, mM, aI9, aJa, aJb, Rw, aJc, aJd, Rx, Ry, Rz int32
	var RA, t3, ev, RB, aJe, aJf, aJg, RC, aJh, aJi, aJj, mN, t4, aJk, aJl, aJm int32
	var aJn, ew, aJo, mO, aJp, aJq, aJr, RD, aJs, aJt, RE, mP, RF, RG, t5, ex int32
	var RH, aJu, aJv, aJw, RI, aJx, aJy, aJz, mQ, t6, aJA, aJB, aJC, aJD, ey, aJE int32
	var mR, aJF, aJG, aJH, RJ, aJI, aJJ, RK, RL, RM, RN, t7, ez, RO, aJK, aJL int32
	var aJM, RP, aJN, aJO, aJP, mS, t8, aJQ, aJR, aJS, aJT, eA, aJU, mT, aJV, aJW int32
	var aJX, RQ, aJY, aJZ, RR, mU, RS, RT, t9, eB, RU, aJ0, aJ1, aJ2, RV, aJ3 int32
	var aJ4, aJ5, mV, ua, aJ6, aJ7, aJ8, aJ9, eC, aKa, mW, aKb, aKc, aKd, RW, aKe int32
	var aKf, RX, RY, RZ, R0, ub, eD, uc, R1, aKg, aKh, aKi, R2, aKj, aKk, aKl int32
	var mX, ud, aKm, aKn, aKo, aKp, eE, aKq, mY, aKr, aKs, aKt, R3, aKu, aKv, R4 int32
	var mZ, R5, R6, ue, eF, R7, aKw, aKx, aKy, R8, aKz, aKA, aKB, m0, uf, aKC int32
	var aKD, aKE, aKF, eG, aKG, m1, aKH, aKI, aKJ, R9, aKK, aKL, Sa, Sb, Sc, Sd int32
	var ug, eH, Se, aKM, aKN, aKO, Sf, aKP, aKQ, aKR, m2, uh, aKS, aKT, aKU, aKV int32
	var eI, aKW, m3, aKX, aKY, aKZ, Sg, aK0, aK1, Sh, m4, Si, Sj, ui, a5, Sk int32
	var aK2, aK3, aK4, Sl, aK5, aK6, aK7, Sm, aK8, aK9, aLa, Sn, aLb, aLc, aLd, m5 int32
	var uj, aLe, aLf, aLg, aLh, eJ, aLi, m6, aLj, aLk, aLl, So, aLm, aLn, Sp, Sq int32
	var Sr, Ss, m7, aLo, aLp, aLq, aLr, aLs, Q, ap, St, Su, aLt, aLu, aLv, Sv int32
	var aLw, aLx, aLy, Sw, aLz, aLA, aLB, Sx, aLC, aLD, aLE, Sy, aLF, aLG, aLH, aLI int32
	var aLJ, aLK, Sz, aLL, aLM, SA, SB, SC, uk, a6, SD, aLN, aLO, aLP, SE, aLQ int32
	var aLR, aLS, aLT, aLU, aLV, SF, aLW, aLX, SG, SH, SI, qa, aF, SJ, aLY, aLZ int32
	var aL0, SK, aL1, aL2, aL3, aL4, SL, aL5, aL6, aL7, aL8, SM, aL9, aMa, SN, SO int32
	var SP, ul, a7, SQ, aMb, aMc, aMd, SR, aMe, aMf, aMg, aMh, aMi, aMj, SS, aMk int32
	var aMl, ST, SU, SV, um, a8, SW, aMm, aMn, aMo, SX, aMp, aMq, aMr, aMs, aMt int32
	var aMu, SY, aMv, aMw, SZ, S0, S1, S2, aMx, aMy, aMz, fC, aMA, aMB, aMC, aMD int32
	var S3, aME, aMF, S4, qb, S5, S6, S7, S8, un, eK, S9, aMG, aMH, aMI, Ta int32
	var aMJ, aMK, aML, m8, uo, aMM, aMN, aMO, aMP, eL, aMQ, m9, aMR, aMS, aMT, Tb int32
	var aMU, aMV, Tc, na, Td, Te, up, eM, Tf, aMW, aMX, aMY, Tg, aMZ, aM0, aM1 int32
	var nb, uq, aM2, aM3, aM4, aM5, eN, aM6, nc, aM7, aM8, aM9, Th, aNa, aNb, Ti int32
	var Tj, Tk, Tl, ur, b3, Tm, aNc, aNd, aNe, Tn, aNf, aNg, aNh, To, aNi, aNj int32
	var aNk, nd, us, aNl, aNm, aNn, aNo, eO, aNp, ne, aNq, aNr, aNs, Tp, aNt, aNu int32
	var Tq, nf, Tr, Ts, b4, Tt, aNv, aNw, aNx, Tu, aNy, aNz, aNA, Tv, aNB, aNC int32
	var aND, ng, ut, aNE, aNF, aNG, aNH, eP, aNI, nh, aNJ, aNK, aNL, Tw, aNM, aNN int32
	var Tx, Ty, Tz, TA, b5, TB, aNO, aNP, aNQ, TC, aNR, aNS, aNT, TD, aNU, aNV int32
	var aNW, ni, uu, aNX, aNY, aNZ, aN0, eQ, aN1, nj, aN2, aN3, aN4, TE, aN5, aN6 int32
	var TF, nk, TG, TH, fD, TI, aN7, aN8, aN9, nl, uv, aOa, aOb, aOc, aOd, eR int32
	var aOe, nm, aOf, aOg, aOh, TJ, aOi, aOj, TK, TL, TM, TN, eS, TO, aOk, aOl int32
	var aOm, TP, aOn, aOo, aOp, nn, uw, aOq, aOr, aOs, aOt, eT, aOu, no, aOv, aOw int32
	var aOx, TQ, aOy, aOz, TR, np, TS, TT, TU, aOA, aOB, aOC, gJ, aOD, TV, aOE int32
	var aOF, aOG, nq, TW, TX, TY, TZ, aa, T1, aOH, aOI, aOJ, T2, aOK, aOL, aOM int32
	var T3, aON, aOO, aOP, T4, aOQ, aOR, aOS, T5, aOT, aOU, aOV, T6, aOW, aOX, aOY int32
	var T7, aOZ, aO0, aO1, nr, ux, aO2, aO3, aO4, aO5, ai, aO6, aO7, aO8, T8, aO9 int32
	var aPa, T9, aPb, aPc, aPd, Ua, aPe, aPf, ns, Ub, aPg, aPh, aPi, Uc, Ud, Y int32
	var Ue, aPj, aPk, aPl, Uf, aPm, aPn, aPo, Ug, aPp, aPq, aPr, Uh, aPs, aPt, aPu int32
	var Ui, aPv, aPw, aPx, Uj, aPy, aPz, aPA, Uk, aPB, aPC, aPD, Ul, aPE, aPF, aPG int32
	var nt, uy, aPH, aPI, aPJ, aPK, aj, aPL, aPM, aPN, Um, uz, aPO, aPP, Un, aPQ int32
	var aPR, aPS, Uo, aPT, aPU, nu, Up, aPV, aPW, aPX, Uq, Ur, aP, Us, aPY, aPZ int32
	var aP0, Ut, aP1, aP2, aP3, Uu, aP4, aP5, aP6, Uv, aP7, aP8, aP9, nv, Uw, aQa int32
	var aQb, aQc, aQd, fE, aQe, nw, Ux, aQf, aQg, aQh, Uy, Uz, eU, UA, aQi, aQj int32
	var aQk, UB, aQl, aQm, aQn, nx, uA, aQo, aQp, aQq, aQr, fF, aQs, ny, UC, UD int32
	var aQt, aQu, aQv, UE, UF, aQ, UG, aQw, aQx, aQy, UH, aQz, aQA, aQB, UI, aQC int32
	var aQD, aQE, UJ, aQF, aQG, aQH, nz, UK, aQI, aQJ, aQK, aQL, fG, aQM, nA, UL int32
	var aQN, aQO, aQP, UM, UN, a9, UO, aQQ, aQR, aQS, UP, aQT, aQU, aQV, UQ, aQW int32
	var aQX, aQY, UR, aQZ, aQ0, aQ1, nB, uB, aQ2, aQ3, aQ4, aQ5, fH, aQ6, nC, US int32
	var UT, aQ7, aQ8, aQ9, UU, UV, b6, UW, aRa, aRb, aRc, UX, aRd, aRe, aRf, nD int32
	var UY, aRg, aRh, aRi, aRj, fI, aRk, nE, UZ, aRl, aRm, aRn, U0, U1, aRo, aRp int32
	var h9, aRq, ia, U2, U3, aRr, ib, U4, U5, aRs, gK, U6, U7, aRt, aRu, aRv int32
	var ic, fJ, nF, U8, U9, Va, Vb, aRw, aRx, aRy, id, aRz, ie, Vc, Vd, aRA int32
	var ig, Ve, Vf, aRB, ih, Vg, Vh, ii, Vi, Vj, Vk, Vl, Vm, aRC, aRD, aRE int32
	var Vn, Vo, eV, Vp, aRF, aRG, aRH, Vq, aRI, aRJ, aRK, nG, uC, aRL, aRM, aRN int32
	var aRO, fK, aRP, nH, Vr, Vs, aRQ, aRR, aRS, Vt, Vu, qc, aRT, Vv, aRU, aRV int32
	var O, eW, Vw, aRW, aRX, aRY, Vx, aRZ, aR0, aR1, aR2, aR3, aR4, Vy, aR5, aR6 int32
	var Vz, VA, VB, aR7, aR8, aR9, VC, aSa, aSb, aSc, aSd, VD, uD, b7, VE, aSe int32
	var aSf, aSg, VF, aSh, aSi, aSj, VG, aSk, aSl, aSm, nI, uE, aSn, aSo, aSp, aSq int32
	var eX, aSr, nJ, aSs, aSt, aSu, VH, aSv, aSw, VI, VJ, VK, VL, fL, VM, aSx int32
	var aSy, aSz, nK, uF, aSA, aSB, aSC, aSD, eY, aSE, nL, aSF, aSG, aSH, VN, aSI int32
	var aSJ, VO, nM, VP, VQ, VR, aSK, aSL, aSM, aR, aSN, nN, aSO, aSP, fM, aSQ int32
	var VS, aSR, VT, aSS, aST, gL, qd, VU, VV, aSU, uG, aSV, gM, VW, nO, VX int32
	var VY, VZ, V0, ij, V1, V2, V3, aSW, aSX, aSY, V4, V5, V6, V7, V8, V9 int32
	var Wa, Wb, qe, aSZ, Wc, aS0, aS1, I, aS2, aS3, gN, aS4, aS5, nP, uH, aS6 int32
	var aS7, ik, Wd, We, uI, b8, Wf, Wg, aS8, aS9, aTa, Wh, aTb, aTc, aTd, Wi int32
	var aTe, aTf, aTg, nQ, uJ, aTh, aTi, aTj, aTk, fN, aTl, aTm, uK, Wj, nR, nS int32
	var Wk, Wl, Wm, Wn, gO, Wo, Wp, Wq, Wr, aTn, aTo, aTp, Ws, aTq, aTr, Wt int32
	var nT, Wu, Wv, aTs, aTt, gP, b9, Ww, Wx, Wy, aTu, aTv, aTw, Wz, WA, aTx int32
	var aTy, aTz, WB, WC, aTA, aTB, aTC, qf, nU, aTD, aTE, aTF, aTG, fO, aTH, aTI int32
	var uL, WD, nV, gQ, WE, WF, WG, WH, aTJ, aTK, aTL, WI, aTM, aTN, WJ, nW int32
	var WK, WL, ca, WM, aTO, aTP, aTQ, WN, aTR, aTS, aTT, WO, aTU, aTV, aTW, nX int32
	var uM, aTX, aTY, aTZ, aT0, cb, aT1, aT2, uN, WP, nY, aT3, aT4, aT5, WQ, aT6 int32
	var aT7, WR, WS, WT, WU, cc, WV, WW, aT8, aT9, aUa, WX, WY, aUb, aUc, aUd int32
	var WZ, W0, aUe, aUf, aUg, qg, nZ, aUh, aUi, aUj, aUk, eZ, aUl, n0, aUm, aUn int32
	var aUo, W1, aUp, aUq, W2, W3, W4, fP, W5, aUr, aUs, aUt, n1, uO, aUu, aUv int32
	var aUw, aUx, e0, aUy, n2, aUz, aUA, aUB, W6, aUC, aUD, W7, W8, W9, Xa, Xb int32
	var aUE, aUF, aUG, gR, aUH, Xc, Xd, aUI, aUJ, aUK, Xe, Xf, Xg, Xh, e1, Xi int32
	var aUL, aUM, aUN, Xj, aUO, aUP, aUQ, n3, uP, aUR, aUS, aUT, aUU, fQ, aUV, n4 int32
	var Xk, Xl, aUW, aUX, aUY, Xm, Xn, Xo, aUZ, aU0, n5, aU1, aU2, il, Xp, Xq int32
	var n6, Xr, aU3, aU4, aU5, Xs, Xt, aU6, aU7, cd, aU8, aU9, aVa, aVb, Xu, Xv int32
	var Xw, Xx, aVc, aVd, fR, aVe, aVf, im, aVg, in, Xy, Xz, io, XA, XB, XC int32
	var XD, XE, aVh, aVi, aVj, XF, XG, qh, aVk, XH, aVl, aVm, P, e2, XI, aVn int32
	var aVo, aVp, XJ, aVq, aVr, aVs, n7, aVt, XK, aVu, aVv, aVw, fS, aVx, n8, gS int32
	var XL, XM, aVy, aVz, aVA, XN, aVB, aVC, XO, XP, XQ, ce, XR, aVD, aVE, aVF int32
	var XS, aVG, aVH, aVI, XT, aVJ, aVK, aVL, n9, uQ, aVM, aVN, aVO, aVP, e3, aVQ int32
	var oa, aVR, aVS, aVT, XU, aVU, aVV, XV, XW, XX, XY, e4, XZ, X0, aVW, aVX int32
	var aVY, uR, ob, aVZ, aV0, aV1, aV2, e5, aV3, oc, aV4, aV5, aV6, X1, aV7, aV8 int32
	var X2, X3, X4, X5, aV9, aWa, aWb, aS, aWc, od, aWd, aWe, fT, aWf, X6, aWg int32
	var X7, aWh, aWi, gT, qi, X8, X9, aWj, uS, aWk, gU, Ya, oe, Yb, Yc, Yd int32
	var Ye, ip, Yf, Yg, Yh, Yi, aWl, aWm, aWn, Yj, Yk, Yl, Ym, Yn, Yo, Yp int32
	var Yq, e6, Yr, aWo, aWp, aWq, Ys, aWr, aWs, aWt, of, uT, aWu, aWv, aWw, aWx int32
	var fU, aWy, og, Yt, Yu, aWz, aWA, aWB, Yv, Yw, e7, Yx, aWC, aWD, aWE, Yy int32
	var aWF, aWG, aWH, oh, uU, aWI, aWJ, aWK, aWL, fV, aWM, oi, Yz, aWN, aWO, aWP int32
	var YA, YB, e8, YC, aWQ, aWR, aWS, YD, aWT, aWU, aWV, oj, uV, aWW, aWX, aWY int32
	var aWZ, fW, aW0, ok, YE, YF, aW1, aW2, aW3, YG, YH, iq, YI, YJ, aW4, aW5 int32
	var aW6, YK, YL, qj, qk, uW, uX, uY, ol, ql, om, qm, YM, YN, YO, YP int32
	var qn, YQ, YR, YS, YT, YU, YV, YW, YX, qo, qp, qq, qr, qs, YY, on int32
	var oo, qt, YZ, uZ, Y0, Y1, qu, qv, aG, aH, Y2, Y3, Y4, Y5, Y6, Y7 int32
	var Y8, op, Y9, oq, Za, or, Zb, qw, aT, aU, Zc, ir, is, Zd, os, Ze int32
	var ot, it, K, L, N, u0, Zf, ou, Zg, ov, Zh, ow, Zi, ox, Zj, oy int32
	var Zk, oz, Zl, oA, Zm, oB, Zn, oC, Zo, oD, Zp, oE, Zq, oF, Zr, oG int32
	var Zs, oH, Zt, oI, Zu, oJ, Zv, oK, Zw, oL, Zx, u1, qx, u2, Zy, u3 int32
	var Zz, J, qy, qz, u4, qA, ZA, u5, ZB, u6, ZC, u7, ZD, u8, ZE, u9 int32
	var ZF, va, ZG, vb, ZH, vc, ZI, vd, ZJ, ve, ZK, ZL, ZM, vf, ZN, ZO int32
	var ZP, vg, fX, fY, fZ, f0, f1, f2, ZQ, oM, vh, oN, vi, oO, vj, oP int32
	var ab, ad, ae, ZR, qB, qC, qD, ZS, vk, oQ, vl, oR, ZT, oS, ZU, oT int32
	var ZV, oU, ZW, oV, ZX, oW, ZY, oX, ZZ, oY, Z0, oZ, vm, o0, vn, o1 int32
	var aV, aW, aX, Z1, Z2, Z3, Z4, Z5, Z6, Z7, Z8, qE, o2, aI, Z9, R int32
	var S, T, U, o3, qF, aaa, qG, aab, qH, aac, qI, aad, aae, vo, aaf, aag int32
	var aah, aai, f3, f4, f5, f6, qJ, aaj, vp, vq, vr, vs, af, ag, vt, r int32
	var s, t, u, v, o4, o5, o6, o7, o8, o9, aak, pa, aal, C, D, E int32
	var F, G, aam, qK, qL, qM, cf, e9, fa, fb, fc, vu, vv, pb, aan, aao int32
	var qN, qO, qP, qQ, qR, qS, qT, qU, y, z, A, B, aap, aaq, aar, aas int32
	var aat, aau, V, W, aq, ar, as, at, iu, iv, iw, ix, iy, aav, pc, pd int32
	var pe, ak, al, am, fd, fe, ff, fg, aaw, aax, aay, aaz, aaA, aaB, aJ, an int32
	var aK, aL, aM, aN, aO, aaC, aaD, vw, vx, vy, vz, vA, vB, pf, au, av int32
	var aw, ax, ay, az, aA, ah, aaE, aaF, vC, vD, vE, vF, vG, vH, vI, vJ int32
	var vK, vL, f, g, h, i, j, k, l, n, o, p, aaG, aaH, iz, iA int32
	var iB, iC, iD, iE, iF, iG, iH, qV, qW, qX, qY, qZ, q0, q1, q2, q3 int32
	var aaI, aaJ, pg, ph, pi, pj, pk, pl, pm, pn, fh, fi, fj, fk, fl, fm int32
	var fn, fo, aaK, aaL, po, pp, pq, pr, gV, gW, ps, aaM, aaN, aaO, aaP, q4 int32
	var q5, q6, q7, q8, aaQ, aaR, q9, ra, gX, rb, aaS, aaT, aaU, aW7, aW8, aW9 int32
	var vM, vN, aaV, aaW, aaX, aaY, aaZ, w, q, x, aXa, aa0, aXb, aXc, vO, aa1 int32
	var rc, aXd, aa2, aa3, aXe, aXf, aXg, aXh, fp, aXi, aXj, aa4, vP, vQ int32
	var aXk, aXl, aXm, aXn, aXo, aXp, aXq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = abe, agS, aig, aiy, aiO, ai4, ajd, aj2, akl, akA, akP, ak5, alo, alF, alY, ami
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = amz, amP, am5, anl, anC, anS, an8, aoo, aoE, aoU, apa, apq, apG, apW, aqc, aqs
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aqL, aq1, arh, arx, arN, ar3, asj, asz, asP, as5, atr, atN, at3, auj, auz, auP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = au5, avl, avB, avR, av7, awn, awD, awT, aw9, axp, axF, axV, ayb, ayr, ayH, ayX
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = azg, azw, azM, az2, aAi, aAy, aAQ, aA9, aBp, aBF, aBV, aCb, aCr, aCN, aC3, aDj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aDz, aDS, aD8, aEo, aEE, aEU, aFa, aFt, aFM, aF2, aGi, aGy, aGO, aG4, aHk, aHA
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aHQ, aH6, aIm, aIC, aIS, aI8, aJo, aJE, aJU, aKa, aKq, aKG, aKW, aLi, aMA, aMQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aM6, aNp, aNI, aN1, aOe, aOu, aOD, aO6, aPL, aQe, aQs, aQM, aQ6, aRk, aRP, aSr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aSE, aSN, aTl, aTH, aT1, aUl, aUy, aUH, aUV, aVx, aVQ, aV3, aWc, aWy, aWM, aW0
	aa5 = m.G0
	c = aa5 - 256
	m.G0 = c
	aa6 = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(aa6)+uint32(_consts[0])))
	if vR == 0 {
		goto j9
	}
	if vR != l0 {
		goto ka
	}
	vP = 0
	vQ = c
dR:
	m.G0 = vQ + 256
	return vP
j9:
	vS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < vS {
		goto kb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = vS + 1
kb:
	vT = m.G1
	*(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[0]))) = l0
	pt = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vT)+uint32(_consts[1]))) = pt
	rd = 0
	if pt != 0 {
		goto kc
	}
	w = rd
	q = c
	x = 1
c:
	aXa = m.G1
	aa0 = *(*int32)(unsafe.Add(a, uint32(aXa)+uint32(_consts[0])))
	if aa0 == 0 {
		goto kd
	}
	aXb = m.G1
	aXc = *(*int32)(unsafe.Add(a, uint32(aXb)+uint32(_consts[1])))
	if w^1|base.B2i32(aXc == 0) != 0 {
		rc = aa0
		goto ke
	}
	vO = m.G1
	Fn8736(m, vO+79567, x, vO+3760)
	a = m.M
	aa1 = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[0])))
	if aa1 == 0 {
		fp = q
		goto x
	}
	rc = aa1
ke:
	aXd = m.G1
	*(*int32)(unsafe.Add(a, uint32(aXd)+uint32(_consts[0]))) = 0
	aa2 = *(*int32)(unsafe.Add(a, uint32(rc)))
	if 1073741823 < aa2 {
		fp = q
		goto x
	}
	aa3 = aa2 + -1
	*(*int32)(unsafe.Add(a, uint32(rc))) = aa3
	if aa3 != 0 {
		fp = q
		goto x
	}
	m.Env.X_Py_Dealloc(m, rc)
	a = m.M
	fp = q
x:
	aXi = m.G1
	aXj = *(*int32)(unsafe.Add(a, uint32(aXi)+uint32(_consts[0])))
	if aXj != 0 {
		goto kf
	}
	aa4 = -1
kg:
	vP = aa4
	vQ = fp
	goto dR
ka:
	aa7 = m.G1
	aa8 = m.G6
	aa9 = *(*int32)(unsafe.Add(a, uint32(aa8)))
	m.Env.PyErr_SetString(m, aa9, aa7+124101)
	a = m.M
	vP = -1
	vQ = c
	goto dR
kc:
	vU = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < vU {
		goto kh
	}
	*(*int32)(unsafe.Add(a, uint32(pt))) = vU + 1
kh:
	vV = m.G1
	vW = m.Env.PyImport_AddModuleRef(m, vV+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[2]))) = vW
	if vW == 0 {
		w = rd
		q = c
		x = 1
		goto c
	}
	vX = m.G1
	vY = m.Env.PyImport_AddModuleRef(m, vX+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vX)+uint32(_consts[3]))) = vY
	if vY == 0 {
		w = rd
		q = c
		x = 1
		goto c
	}
	vZ = 0
	re = m.G1
	aba = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[0])))
	abb = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[2])))
	abc = m.Env.PyObject_SetAttrString(m, aba, re+95542, abb)
	a = m.M
	if !(vZ <= abc) {
		w = vZ
		q = c
		x = 1
		goto c
	}
	abd = m.G7
	rf = *(*int32)(unsafe.Add(a, uint32(abd)))
	if rf&-65536 == 51314688 {
		goto ki
	}
	v0 = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(rf) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(rf)>>(uint(v0)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	rg = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = rg + 79572
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = rg + 54148
	v1 = c + 48
	abe = m.Env.PyOS_snprintf(m, v1, int32(200), rg+72410, c+v0)
	a = m.M
	v2 = 1
	rh = 0
	abf = m.Env.PyErr_WarnEx(m, rh, v1, v2)
	a = m.M
	if abf < rh {
		w = rh
		q = c
		x = v2
		goto c
	}
ki:
	v3 = 0
	abg = m.G1
	v4 = m.Env.PyTuple_New(m, v3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[4]))) = v4
	if v4 == 0 {
		w = v3
		q = c
		x = 1
		goto c
	}
	v5 = 0
	v6 = m.G1
	v7 = m.Env.PyBytes_FromStringAndSize(m, v6+124857, v5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v6)+uint32(_consts[5]))) = v7
	if v7 == 0 {
		w = v5
		q = c
		x = 1
		goto c
	}
	v8 = 0
	v9 = m.G1
	wa = m.Env.PyUnicode_FromStringAndSize(m, v9+124857, v8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[6]))) = wa
	if wa == 0 {
		w = v8
		q = c
		x = 1
		goto c
	}
	ri = 0
	aB = m.Env.PyBytes_FromStringAndSize(m, ri, int32(42719))
	a = m.M
	if aB == ri {
		w = ri
		q = c
		x = 1
		goto c
	}
	iI = aB + 16
	wb = 0
	wc = wb
	rj = wb
kj:
	abh = m.G1
	abi = int32(*(*uint8)(unsafe.Add(a, uint32(abh+580432+rj))))
	gY = wc
	pu = abi | 65280
	f7 = rj + 1
kk:
	if pu&1 == 0 {
		goto kl
	}
	abj = m.G1
	abk = int32(*(*uint8)(unsafe.Add(a, uint32(abj+580432+f7))))
	*(*uint8)(unsafe.Add(a, uint32(iI+gY))) = uint8(abk)
	wd = 1
	pw = gY + wd
	px = f7 + wd
km:
	if 42719 <= uint32(pw) {
		goto kn
	}
	if pu&512 == 0 {
		wc = pw
		rj = px
		goto kj
	}
	gY = pw
	pu = int32(uint32(pu) >> 1)
	f7 = px
	goto kk
kn:
	if px != 21533 {
		goto ko
	}
	ro = 0
	rp = ro
	py = ro
	rq = ro
kp:
	abo = m.G1
	abp = int32(*(*uint16)(unsafe.Add(a, uint32(abo+575776+py))))
	wh = abp & 4095
	wi = 0
	pz = m.Env.PyUnicode_DecodeUTF8(m, iI+rp, wh, wi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = pz
	if pz == wi {
		pA = pz
		goto dS
	}
	if uint32(rq) < 240 {
		pA = pz
		goto dS
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	abq = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pA = abq
dS:
	if pA != 0 {
		goto kq
	}
	wj = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < wj {
		goto dT
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = wk
	if wk != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
dT:
	aaZ = 1
kr:
	w = 0
	q = c
	x = aaZ
	goto c
kl:
	we = f7 + 2
	abl = m.G1
	wf = abl + 580432 + f7
	wg = int32(*(*int8)(unsafe.Add(a, uint32(wf))))
	rk = wg & 255
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(wf+1))))
	if wg <= -1 {
		goto ks
	}
	rl = we
	pv = iJ
	rm = rk
dU:
	rn = pv + 3
	if rn == 0 {
		goto kt
	}
	base.MemoryCopy(m, iI+gY, iI+(gY-(rm+pv))+-3, rn)
kt:
	pw = rn + gY
	px = rl
	goto km
ks:
	if !(base.I32_extend8_s(iJ) < 0) {
		rl = we
		pv = iJ & 31
		rm = iJ<<2&384 + rk
		goto dU
	}
	abm = m.G1
	abn = int32(*(*uint8)(unsafe.Add(a, uint32(abm+580432+f7+2))))
	rl = f7 + 3
	pv = abn
	rm = iJ<<7&16256 + rk
	goto dU
dV:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	w = aaX
	q = c
	x = aaY
	goto c
ko:
	aW7 = m.G1
	aW8 = m.G6
	aW9 = *(*int32)(unsafe.Add(a, uint32(aW8)))
	m.Env.PyErr_SetString(m, aW9, aW7+71391)
	a = m.M
	vM = 1
	vN = 0
	aaV = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aaV {
		w = vN
		q = c
		x = vM
		goto c
	}
	aaW = aaV + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aaW
	if aaW != 0 {
		w = vN
		q = c
		x = vM
		goto c
	}
	aaX = vN
	aaY = vM
	goto dV
ku:
	rr = wl
	pB = -572
kv:
	wn = m.G1
	abs = int32(*(*uint16)(unsafe.Add(a, uint32(wn+579856+pB+572))))
	wo = abs & 1023
	wp = m.Env.PyBytes_FromStringAndSize(m, iI+rr, wo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wn+1028484+pB)+uint32(_consts[7]))) = wp
	if wp != 0 {
		goto kw
	}
	rs = 1
	rt = 0
	wq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < wq {
		w = rt
		q = c
		x = rs
		goto c
	}
	wr = wq + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = wr
	if wr == 0 {
		aaX = rt
		aaY = rs
		goto dV
	}
	w = rt
	q = c
	x = rs
	goto c
kq:
	abr = m.G1
	*(*int32)(unsafe.Add(a, uint32(abr+1028484+py+952))) = pA
	wl = rp + wh
	wm = rq + 1
	if wm != 1020 {
		rp = wl
		py = py + 4
		rq = wm
		goto kp
	}
	goto ku
kx:
	wt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < wt {
		goto dW
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = wu
	if wu != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
dW:
	ru = 952
ky:
	wv = 1
	abt = m.G1
	abu = *(*int32)(unsafe.Add(a, uint32(abt+1028484+ru)))
	abv = m.Env.PyObject_Hash(m, abu)
	a = m.M
	if abv == -1 {
		aaZ = wv
		goto kr
	}
	ww = ru + 4
	if ww != 5604 {
		ru = ww
		goto ky
	}
	gZ = 0
	abw = m.G1
	wx = m.Env.PyLong_FromLong(m, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abw)+uint32(_consts[8]))) = wx
	if wx == gZ {
		w = gZ
		q = c
		x = wv
		goto c
	}
	pC = 1
	abx = m.G1
	wy = m.Env.PyLong_FromLong(m, pC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abx)+uint32(_consts[9]))) = wy
	if wy == 0 {
		w = gZ
		q = c
		x = pC
		goto c
	}
	aby = m.G1
	wz = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aby)+uint32(_consts[10]))) = wz
	if wz == 0 {
		w = gZ
		q = c
		x = pC
		goto c
	}
	abz = m.G1
	wA = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abz)+uint32(_consts[11]))) = wA
	if wA == 0 {
		w = gZ
		q = c
		x = pC
		goto c
	}
	abA = m.Env.PyErr_Occurred(m)
	a = m.M
	if abA != 0 {
		goto j
	}
	abB = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = abB
	wB = 1
	iK = m.Env.PyTuple_Pack(m, wB, c)
	a = m.M
	if iK == 0 {
		goto kz
	}
	wC = m.G1
	wD = Fn8706(m, 0, wC+896080, iK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[12]))) = wD
	wE = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < wE {
		wG = wD
		goto kA
	}
	wF = wE + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = wF
	if wF != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
kB:
	abC = m.G1
	abD = *(*int32)(unsafe.Add(a, uint32(abC)+uint32(_consts[12])))
	wG = abD
kA:
	if wG != 0 {
		goto dX
	}
kz:
	abE = m.Env.PyErr_Occurred(m)
	a = m.M
	if abE == 0 {
		goto dX
	}
	w = wB
	q = c
	x = 1
	goto c
kw:
	ws = pB + 4
	if ws != 0 {
		rr = rr + wo
		pB = ws
		goto kv
	}
	goto kx
j:
	aaU = 1
	w = aaU
	q = c
	x = aaU
	goto c
dX:
	abF = m.Env.PyErr_Occurred(m)
	a = m.M
	if abF != 0 {
		goto j
	}
	wH = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if wH == 0 {
		goto P
	}
	abG = m.G1
	iL = m.Env.PyUnicode_FromStringAndSize(m, abG+104752, int32(9))
	a = m.M
	if iL == 0 {
		goto P
	}
	iM = m.Env.PyObject_GetItem(m, wH, iL)
	a = m.M
	wI = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < wI {
		goto dY
	}
	wJ = wI + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = wJ
	if wJ != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
dY:
	if iM == 0 {
		goto P
	}
	wK = m.Env.PyObject_IsTrue(m, iM)
	a = m.M
	wL = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < wL {
		goto dZ
	}
	wM = wL + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = wM
	if wM != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
dZ:
	if wK == -1 {
		goto P
	}
	abH = m.G1
	*(*int32)(unsafe.Add(a, uint32(abH)+uint32(_consts[13]))) = wK
kC:
	rv = m.G1
	abK = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[12])))
	wO = Fn8706(m, abK, rv+896168, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[14]))) = wO
	if wO != 0 {
		goto kD
	}
	abL = m.Env.PyErr_Occurred(m)
	a = m.M
	if abL != 0 {
		goto j
	}
kD:
	abM = m.G1
	abN = *(*int32)(unsafe.Add(a, uint32(abM)+uint32(_consts[15])))
	if abN == 0 {
		goto kE
	}
	rw = m.G1
	abO = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[0])))
	abP = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[16])))
	abQ = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[17])))
	abR = m.Env.PyObject_SetAttr(m, abO, abP, abQ)
	a = m.M
	if abR < 0 {
		goto j
	}
kE:
	rx = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if rx == 0 {
		goto j
	}
	abS = m.G1
	abT = m.Env.PyDict_GetItemString(m, rx, abS+79572)
	a = m.M
	if abT != 0 {
		goto kF
	}
	wP = m.G1
	abU = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[0])))
	abV = m.Env.PyDict_SetItemString(m, rx, wP+79572, abU)
	a = m.M
	if abV < 0 {
		goto j
	}
kF:
	abW = Fn8707(m)
	a = m.M
	if abW < 0 {
		goto j
	}
	abX = Fn8708(m)
	a = m.M
	if abX < 0 {
		goto j
	}
	abY = Fn8709(m)
	a = m.M
	if abY < 0 {
		goto j
	}
	abZ = Fn8710(m)
	a = m.M
	if abZ < 0 {
		goto j
	}
	ab0 = Fn8711(m)
	a = m.M
	if ab0 < 0 {
		goto j
	}
	ab1 = Fn8712(m)
	a = m.M
	if ab1 < 0 {
		goto j
	}
	ab2 = Fn8713(m)
	a = m.M
	if ab2 < 0 {
		goto j
	}
	ab3 = Fn8714(m)
	a = m.M
	if ab3 < 0 {
		goto j
	}
	ab4 = Fn8715(m)
	a = m.M
	if ab4 < 0 {
		goto j
	}
	ab5 = Fn8716(m)
	a = m.M
	if ab5 < 0 {
		goto j
	}
	ab6 = Fn8717(m)
	a = m.M
	if ab6 < 0 {
		goto j
	}
	ab7 = Fn8718(m)
	a = m.M
	if ab7 < 0 {
		goto j
	}
	ab8 = Fn8719(m)
	a = m.M
	if ab8 < 0 {
		goto j
	}
	ab9 = Fn8720(m)
	a = m.M
	if ab9 < 0 {
		goto j
	}
	d = 1
	iN = 0
	aca = m.G1
	acb = *(*int32)(unsafe.Add(a, uint32(aca)+uint32(_consts[18])))
	g0 = Fn8721(m, acb, iN, iN, iN, iN)
	a = m.M
	if g0 != 0 {
		goto kG
	}
	w = d
	q = c
	x = 14
	goto c
P:
	wN = 1
	abI = m.G1
	*(*int32)(unsafe.Add(a, uint32(abI)+uint32(_consts[13]))) = wN
	abJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if abJ == 0 {
		goto kC
	}
	w = wN
	q = c
	x = 1
	goto c
kG:
	wQ = m.G1
	acc = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[1])))
	acd = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[19])))
	ace = m.Env.PyDict_SetItem(m, acc, acd, g0)
	a = m.M
	if 0 <= ace {
		goto kH
	}
	ak = iN
	al = g0
	am = 14
n:
	fd = ak
	fe = al
	ff = am
	fg = 0
y:
	aaw = fd
	aax = fe
	aay = 0
	aaz = ff
	aaA = fg
kI:
	aaB = 0
	aJ = aaw
	an = aax
	aK = aaB
	aL = aay
	aM = aaz
	aN = aaA
	aO = aaB
s:
	aaC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aaC {
		goto d0
	}
	aaD = aaC + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = aaD
	if aaD != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
d0:
	vw = aJ
	vx = aK
	vy = aL
	vz = aN
	vA = aM
	vB = aO
kJ:
	pf = 0
	if vB == pf {
		vC = d
		vD = c
		vE = vw
		vF = pf
		vG = pf
		vH = vx
		vI = vy
		vJ = vz
		vK = vA
		goto kK
	}
	au = pf
	av = vw
	aw = pf
	ax = vx
	ay = vy
	az = vz
	aA = vA
	ah = vB
p:
	aaE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aaE {
		goto d1
	}
	aaF = aaE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = aaF
	if aaF != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
d1:
	vC = d
	vD = c
	vE = av
	vF = au
	vG = aw
	vH = ax
	vI = ay
	vJ = az
	vK = aA
kK:
	vL = 0
	if vH == vL {
		iz = vC
		iA = vD
		iB = vL
		iC = vE
		iD = vF
		iE = vG
		iF = vI
		iG = vJ
		iH = vK
		goto Q
	}
	f = vC
	g = vD
	h = vL
	i = vE
	j = vF
	k = vG
	l = vH
	n = vI
	o = vJ
	p = vK
a:
	aaG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aaG {
		iz = f
		iA = g
		iB = h
		iC = i
		iD = j
		iE = k
		iF = n
		iG = o
		iH = p
		goto Q
	}
	aaH = aaG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aaH
	if aaH != 0 {
		iz = f
		iA = g
		iB = h
		iC = i
		iD = j
		iE = k
		iF = n
		iG = o
		iH = p
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	iz = f
	iA = g
	iB = h
	iC = i
	iD = j
	iE = k
	iF = n
	iG = o
	iH = p
Q:
	if iF == 0 {
		pg = iz
		ph = iA
		pi = iB
		pj = iC
		pk = iD
		pl = iE
		pm = iG
		pn = iH
		goto ao
	}
	qV = iz
	qW = iA
	qX = iB
	qY = iC
	qZ = iD
	q0 = iE
	q1 = iF
	q2 = iG
	q3 = iH
kL:
	aaI = *(*int32)(unsafe.Add(a, uint32(q1)))
	if 1073741823 < aaI {
		pg = qV
		ph = qW
		pi = qX
		pj = qY
		pk = qZ
		pl = q0
		pm = q2
		pn = q3
		goto ao
	}
	aaJ = aaI + -1
	*(*int32)(unsafe.Add(a, uint32(q1))) = aaJ
	if aaJ != 0 {
		pg = qV
		ph = qW
		pi = qX
		pj = qY
		pk = qZ
		pl = q0
		pm = q2
		pn = q3
		goto ao
	}
	m.Env.X_Py_Dealloc(m, q1)
	a = m.M
	pg = qV
	ph = qW
	pi = qX
	pj = qY
	pk = qZ
	pl = q0
	pm = q2
	pn = q3
ao:
	if pm == 0 {
		po = pg
		pp = ph
		pq = pi
		pr = pj
		gV = pk
		gW = pl
		ps = pn
		goto ap
	}
	fh = pg
	fi = ph
	fj = pi
	fk = pj
	fl = pk
	fm = pl
	fn = pm
	fo = pn
D:
	aaK = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < aaK {
		po = fh
		pp = fi
		pq = fj
		pr = fk
		gV = fl
		gW = fm
		ps = fo
		goto ap
	}
	aaL = aaK + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = aaL
	if aaL != 0 {
		po = fh
		pp = fi
		pq = fj
		pr = fk
		gV = fl
		gW = fm
		ps = fo
		goto ap
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
	po = fh
	pp = fi
	pq = fj
	pr = fk
	gV = fl
	gW = fm
	ps = fo
ap:
	if gW == 0 {
		goto aq
	}
	aaM = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < aaM {
		goto aq
	}
	aaN = aaM + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = aaN
	if aaN != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
aq:
	if gV == 0 {
		goto ar
	}
	aaO = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < aaO {
		goto ar
	}
	aaP = aaO + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = aaP
	if aaP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
ar:
	if pr == 0 {
		q9 = po
		ra = pp
		gX = pq
		rb = ps
		goto as
	}
	q4 = po
	q5 = pp
	q6 = pq
	q7 = pr
	q8 = ps
kM:
	aaQ = *(*int32)(unsafe.Add(a, uint32(q7)))
	if 1073741823 < aaQ {
		q9 = q4
		ra = q5
		gX = q6
		rb = q8
		goto as
	}
	aaR = aaQ + -1
	*(*int32)(unsafe.Add(a, uint32(q7))) = aaR
	if aaR != 0 {
		q9 = q4
		ra = q5
		gX = q6
		rb = q8
		goto as
	}
	m.Env.X_Py_Dealloc(m, q7)
	a = m.M
	q9 = q4
	ra = q5
	gX = q6
	rb = q8
as:
	if gX == 0 {
		goto at
	}
	aaS = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < aaS {
		goto at
	}
	aaT = aaS + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = aaT
	if aaT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
at:
	w = q9
	q = ra
	x = rb
	goto c
kH:
	wR = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < wR {
		goto d2
	}
	wS = wR + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = wS
	if wS != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
d2:
	iO = 0
	acf = m.G1
	acg = *(*int32)(unsafe.Add(a, uint32(acf)+uint32(_consts[20])))
	g1 = Fn8721(m, acg, iO, iO, iO, iO)
	a = m.M
	if g1 == 0 {
		w = d
		q = c
		x = 15
		goto c
	}
	wT = m.G1
	ach = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[1])))
	aci = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[20])))
	acj = m.Env.PyDict_SetItem(m, ach, aci, g1)
	a = m.M
	if !(0 <= acj) {
		ak = iO
		al = g1
		am = 15
		goto n
	}
	wU = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < wU {
		goto d3
	}
	wV = wU + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = wV
	if wV != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
d3:
	iP = 0
	ack = m.G1
	acl = *(*int32)(unsafe.Add(a, uint32(ack)+uint32(_consts[21])))
	g2 = Fn8721(m, acl, iP, iP, iP, iP)
	a = m.M
	if g2 == 0 {
		w = d
		q = c
		x = 16
		goto c
	}
	wW = m.G1
	acm = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[1])))
	acn = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[21])))
	aco = m.Env.PyDict_SetItem(m, acm, acn, g2)
	a = m.M
	if !(0 <= aco) {
		ak = iP
		al = g2
		am = 16
		goto n
	}
	wX = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < wX {
		goto d4
	}
	wY = wX + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = wY
	if wY != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
d4:
	iQ = 0
	acp = m.G1
	acq = *(*int32)(unsafe.Add(a, uint32(acp)+uint32(_consts[22])))
	g3 = Fn8721(m, acq, iQ, iQ, iQ, iQ)
	a = m.M
	if g3 == 0 {
		w = d
		q = c
		x = 17
		goto c
	}
	wZ = m.G1
	acr = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[1])))
	acs = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[22])))
	act = m.Env.PyDict_SetItem(m, acr, acs, g3)
	a = m.M
	if !(0 <= act) {
		ak = iQ
		al = g3
		am = 17
		goto n
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < w0 {
		goto d5
	}
	w1 = w0 + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = w1
	if w1 != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
d5:
	iR = 0
	acu = m.G1
	acv = *(*int32)(unsafe.Add(a, uint32(acu)+uint32(_consts[23])))
	g4 = Fn8721(m, acv, iR, iR, iR, iR)
	a = m.M
	if g4 == 0 {
		w = d
		q = c
		x = 18
		goto c
	}
	w2 = m.G1
	acw = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[1])))
	acx = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[23])))
	acy = m.Env.PyDict_SetItem(m, acw, acx, g4)
	a = m.M
	if !(0 <= acy) {
		ak = iR
		al = g4
		am = 18
		goto n
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < w3 {
		goto d6
	}
	w4 = w3 + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = w4
	if w4 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
d6:
	iS = 0
	acz = m.G1
	acA = *(*int32)(unsafe.Add(a, uint32(acz)+uint32(_consts[24])))
	g5 = Fn8721(m, acA, iS, iS, iS, iS)
	a = m.M
	if g5 == 0 {
		w = d
		q = c
		x = 19
		goto c
	}
	w5 = m.G1
	acB = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[1])))
	acC = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[24])))
	acD = m.Env.PyDict_SetItem(m, acB, acC, g5)
	a = m.M
	if !(0 <= acD) {
		ak = iS
		al = g5
		am = 19
		goto n
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < w6 {
		goto d7
	}
	w7 = w6 + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = w7
	if w7 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
d7:
	iT = 0
	acE = m.G1
	acF = *(*int32)(unsafe.Add(a, uint32(acE)+uint32(_consts[25])))
	g6 = Fn8721(m, acF, iT, iT, iT, iT)
	a = m.M
	if g6 == 0 {
		w = d
		q = c
		x = 20
		goto c
	}
	w8 = m.G1
	acG = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[1])))
	acH = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[25])))
	acI = m.Env.PyDict_SetItem(m, acG, acH, g6)
	a = m.M
	if !(0 <= acI) {
		ak = iT
		al = g6
		am = 20
		goto n
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < w9 {
		goto d8
	}
	xa = w9 + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = xa
	if xa != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
d8:
	ry = m.G1
	acJ = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = acJ
	acK = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = acK
	rz = 0
	acL = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[19])))
	ba = Fn8721(m, acL, c+48, 2, rz, rz)
	a = m.M
	if ba == 0 {
		w = d
		q = c
		x = 21
		goto c
	}
	xb = m.G1
	xc = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[27])))
	pD = 21
	xd = *(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[26])))
	g7 = Fn8722(m, ba, xd)
	a = m.M
	if g7 == 0 {
		pc = ba
		pd = pD
		pe = rz
		goto H
	}
	xe = 0
	acM = m.G1
	acN = *(*int32)(unsafe.Add(a, uint32(acM)+uint32(_consts[1])))
	acO = m.Env.PyDict_SetItem(m, acN, xd, g7)
	a = m.M
	if acO < xe {
		aq = ba
		ar = pD
		as = xe
		at = g7
		goto o
	}
	xf = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < xf {
		goto d9
	}
	xg = xf + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = xg
	if xg != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
d9:
	g8 = Fn8722(m, ba, xc)
	a = m.M
	if g8 == 0 {
		V = ba
		W = pD
		goto i
	}
	xh = 0
	acP = m.G1
	acQ = *(*int32)(unsafe.Add(a, uint32(acP)+uint32(_consts[1])))
	acR = m.Env.PyDict_SetItem(m, acQ, xc, g8)
	a = m.M
	if acR < xh {
		y = ba
		z = xh
		A = pD
		B = g8
		goto d
	}
	xi = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < xi {
		goto ea
	}
	xj = xi + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = xj
	if xj != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
ea:
	xk = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < xk {
		goto eb
	}
	xl = xk + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = xl
	if xl != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
eb:
	iU = m.G1
	acS = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = acS
	acT = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = acT
	acU = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = acU
	acV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = acV
	rA = 0
	acW = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[18])))
	ac = Fn8721(m, acW, c+48, 4, rA, rA)
	a = m.M
	if ac != 0 {
		goto kN
	}
	w = d
	q = c
	x = 22
	goto c
H:
	fd = 0
	fe = pc
	ff = pd
	fg = pe
	goto y
E:
	aav = 0
	aJ = iu
	an = iv
	aK = aav
	aL = aav
	aM = iw
	aN = ix
	aO = iy
	goto s
o:
	iu = 0
	iv = aq
	iw = ar
	ix = as
	iy = at
	goto E
i:
	ak = 0
	al = V
	am = W
	goto n
ec:
	aau = 0
	aJ = aap
	an = aaq
	aK = aar
	aL = aau
	aM = aas
	aN = aau
	aO = aat
	goto s
d:
	aap = 0
	aaq = y
	aar = z
	aas = A
	aat = B
	goto ec
kN:
	pE = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[31])))
	xn = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[30])))
	xo = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[29])))
	fq = 22
	xp = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[28])))
	g9 = Fn8722(m, ac, xp)
	a = m.M
	if g9 == 0 {
		pc = ac
		pd = fq
		pe = rA
		goto H
	}
	xq = 0
	acX = m.G1
	acY = *(*int32)(unsafe.Add(a, uint32(acX)+uint32(_consts[1])))
	acZ = m.Env.PyDict_SetItem(m, acY, xp, g9)
	a = m.M
	if acZ < xq {
		aq = ac
		ar = fq
		as = xq
		at = g9
		goto o
	}
	xr = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < xr {
		goto ed
	}
	xs = xr + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = xs
	if xs != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
ed:
	ha = Fn8722(m, ac, xo)
	a = m.M
	if ha == 0 {
		V = ac
		W = fq
		goto i
	}
	xt = 0
	ac0 = m.G1
	ac1 = *(*int32)(unsafe.Add(a, uint32(ac0)+uint32(_consts[1])))
	ac2 = m.Env.PyDict_SetItem(m, ac1, xo, ha)
	a = m.M
	if ac2 < xt {
		aq = ac
		ar = fq
		as = xt
		at = ha
		goto o
	}
	xu = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < xu {
		goto ee
	}
	xv = xu + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = xv
	if xv != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
ee:
	hb = Fn8722(m, ac, xn)
	a = m.M
	if hb == 0 {
		V = ac
		W = fq
		goto i
	}
	xw = 0
	ac3 = m.G1
	ac4 = *(*int32)(unsafe.Add(a, uint32(ac3)+uint32(_consts[1])))
	ac5 = m.Env.PyDict_SetItem(m, ac4, xn, hb)
	a = m.M
	if ac5 < xw {
		aq = ac
		ar = fq
		as = xw
		at = hb
		goto o
	}
	xx = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < xx {
		goto ef
	}
	xy = xx + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = xy
	if xy != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
ef:
	hc = Fn8722(m, ac, xm)
	a = m.M
	if hc == 0 {
		V = ac
		W = fq
		goto i
	}
	xz = 0
	ac6 = m.G1
	ac7 = *(*int32)(unsafe.Add(a, uint32(ac6)+uint32(_consts[1])))
	ac8 = m.Env.PyDict_SetItem(m, ac7, xm, hc)
	a = m.M
	if ac8 < xz {
		y = ac
		z = xz
		A = fq
		B = hc
		goto d
	}
	xA = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < xA {
		goto eg
	}
	xB = xA + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = xB
	if xB != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
eg:
	xC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < xC {
		goto eh
	}
	xD = xC + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = xD
	if xD != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
eh:
	xE = m.G1
	ac9 = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ac9
	rB = 0
	ada = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[33])))
	f8 = Fn8721(m, ada, c+48, 1, rB, rB)
	a = m.M
	if f8 == 0 {
		w = 1
		q = c
		x = 23
		goto c
	}
	adb = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(adb)+uint32(_consts[32])))
	hd = Fn8722(m, f8, xF)
	a = m.M
	if hd == 0 {
		fd = 0
		fe = f8
		ff = 23
		fg = rB
		goto y
	}
	xG = 0
	adc = m.G1
	add = *(*int32)(unsafe.Add(a, uint32(adc)+uint32(_consts[1])))
	ade = m.Env.PyDict_SetItem(m, add, xF, hd)
	a = m.M
	if !(xG <= ade) {
		y = f8
		z = xG
		A = 23
		B = hd
		goto d
	}
	xH = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < xH {
		goto ei
	}
	xI = xH + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = xI
	if xI != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
ei:
	xJ = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < xJ {
		goto ej
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = xK
	if xK != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
ej:
	xL = m.G1
	adf = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = adf
	rC = 0
	adg = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[35])))
	f9 = Fn8721(m, adg, c+48, 1, rC, rC)
	a = m.M
	if f9 == 0 {
		w = 1
		q = c
		x = 24
		goto c
	}
	adh = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(adh)+uint32(_consts[34])))
	he = Fn8722(m, f9, xM)
	a = m.M
	if he == 0 {
		fd = 0
		fe = f9
		ff = 24
		fg = rC
		goto y
	}
	xN = 0
	adi = m.G1
	adj = *(*int32)(unsafe.Add(a, uint32(adi)+uint32(_consts[1])))
	adk = m.Env.PyDict_SetItem(m, adj, xM, he)
	a = m.M
	if !(xN <= adk) {
		y = f9
		z = xN
		A = 24
		B = he
		goto d
	}
	xO = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < xO {
		goto ek
	}
	xP = xO + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = xP
	if xP != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
ek:
	xQ = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < xQ {
		goto el
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = xR
	if xR != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
el:
	xS = m.G1
	adl = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = adl
	rD = 0
	adm = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[24])))
	ga = Fn8721(m, adm, c+48, 1, rD, rD)
	a = m.M
	if ga == 0 {
		w = 1
		q = c
		x = 25
		goto c
	}
	adn = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(adn)+uint32(_consts[36])))
	hf = Fn8722(m, ga, xT)
	a = m.M
	if hf == 0 {
		fd = 0
		fe = ga
		ff = 25
		fg = rD
		goto y
	}
	xU = 0
	ado = m.G1
	adp = *(*int32)(unsafe.Add(a, uint32(ado)+uint32(_consts[1])))
	adq = m.Env.PyDict_SetItem(m, adp, xT, hf)
	a = m.M
	if !(xU <= adq) {
		y = ga
		z = xU
		A = 25
		B = hf
		goto d
	}
	xV = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < xV {
		goto em
	}
	xW = xV + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = xW
	if xW != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
em:
	xX = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < xX {
		goto en
	}
	xY = xX + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = xY
	if xY != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
en:
	fr = m.G1
	adr = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = adr
	aXk = *(*int64)(unsafe.Add(a, uint32(fr)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aXk
	ads = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ads
	adt = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = adt
	aXl = *(*int64)(unsafe.Add(a, uint32(fr)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = aXl
	adu = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = adu
	adv = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = adv
	adw = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[44])))
	xZ = 0
	hg = Fn8721(m, adw, c+48, 9, xZ, xZ)
	a = m.M
	if hg == 0 {
		w = 1
		q = c
		x = 26
		goto c
	}
	gb = m.G1
	adx = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = adx
	aXm = *(*int64)(unsafe.Add(a, uint32(gb)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aXm
	ady = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ady
	adz = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = adz
	aXn = *(*int64)(unsafe.Add(a, uint32(gb)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = aXn
	adA = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = adA
	adB = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = adB
	rE = 0
kO:
	x0 = *(*int32)(unsafe.Add(a, uint32(c+48+rE)))
	hh = Fn8722(m, hg, x0)
	a = m.M
	if hh == 0 {
		goto eo
	}
	adC = m.G1
	adD = *(*int32)(unsafe.Add(a, uint32(adC)+uint32(_consts[1])))
	adE = m.Env.PyDict_SetItem(m, adD, x0, hh)
	a = m.M
	if adE < 0 {
		goto eo
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < x1 {
		goto ep
	}
	x2 = x1 + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = x2
	if x2 != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
ep:
	x3 = rE + 4
	if x3 != 36 {
		rE = x3
		goto kO
	}
	x4 = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < x4 {
		goto eq
	}
	x5 = x4 + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = x5
	if x5 != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
eq:
	iV = 0
	adF = m.G1
	adG = *(*int32)(unsafe.Add(a, uint32(adF)+uint32(_consts[45])))
	hi = Fn8721(m, adG, iV, iV, iV, iV)
	a = m.M
	if hi != 0 {
		goto kP
	}
	w = 1
	q = c
	x = 38
	goto c
R:
	iu = qR
	iv = qS
	iw = qT
	ix = 0
	iy = qU
	goto E
kP:
	x6 = m.G1
	adH = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[1])))
	adI = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[45])))
	adJ = m.Env.PyDict_SetItem(m, adH, adI, hi)
	a = m.M
	if 0 <= adJ {
		goto kQ
	}
	ak = iV
	al = hi
	am = 38
	goto n
eo:
	qR = 0
	qS = hg
	qT = 26
	qU = hh
	goto R
kQ:
	x7 = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < x7 {
		goto er
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = x8
	if x8 != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
er:
	hj = m.G1
	adK = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = adK
	adL = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = adL
	adM = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = adM
	adN = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = adN
	adO = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = adO
	rF = 0
	adP = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[45])))
	X = Fn8721(m, adP, c+48, 5, rF, rF)
	a = m.M
	if X == 0 {
		w = 1
		q = c
		x = 39
		goto c
	}
	iW = m.G1
	x9 = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[50])))
	ya = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[49])))
	yb = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[48])))
	yc = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[47])))
	bb = 39
	yd = *(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[46])))
	hk = Fn8722(m, X, yd)
	a = m.M
	if hk == 0 {
		pc = X
		pd = bb
		pe = rF
		goto H
	}
	ye = 0
	adQ = m.G1
	adR = *(*int32)(unsafe.Add(a, uint32(adQ)+uint32(_consts[1])))
	adS = m.Env.PyDict_SetItem(m, adR, yd, hk)
	a = m.M
	if adS < ye {
		aq = X
		ar = bb
		as = ye
		at = hk
		goto o
	}
	yf = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < yf {
		goto es
	}
	yg = yf + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = yg
	if yg != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
es:
	hl = Fn8722(m, X, yc)
	a = m.M
	if hl == 0 {
		V = X
		W = bb
		goto i
	}
	yh = 0
	adT = m.G1
	adU = *(*int32)(unsafe.Add(a, uint32(adT)+uint32(_consts[1])))
	adV = m.Env.PyDict_SetItem(m, adU, yc, hl)
	a = m.M
	if adV < yh {
		aq = X
		ar = bb
		as = yh
		at = hl
		goto o
	}
	yi = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < yi {
		goto et
	}
	yj = yi + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = yj
	if yj != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
et:
	hm = Fn8722(m, X, yb)
	a = m.M
	if hm == 0 {
		V = X
		W = bb
		goto i
	}
	yk = 0
	adW = m.G1
	adX = *(*int32)(unsafe.Add(a, uint32(adW)+uint32(_consts[1])))
	adY = m.Env.PyDict_SetItem(m, adX, yb, hm)
	a = m.M
	if adY < yk {
		aq = X
		ar = bb
		as = yk
		at = hm
		goto o
	}
	yl = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < yl {
		goto eu
	}
	ym = yl + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = ym
	if ym != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
eu:
	hn = Fn8722(m, X, ya)
	a = m.M
	if hn == 0 {
		V = X
		W = bb
		goto i
	}
	yn = 0
	adZ = m.G1
	ad0 = *(*int32)(unsafe.Add(a, uint32(adZ)+uint32(_consts[1])))
	ad1 = m.Env.PyDict_SetItem(m, ad0, ya, hn)
	a = m.M
	if ad1 < yn {
		aq = X
		ar = bb
		as = yn
		at = hn
		goto o
	}
	yo = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < yo {
		goto ev
	}
	yp = yo + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = yp
	if yp != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
ev:
	ho = Fn8722(m, X, x9)
	a = m.M
	if ho == 0 {
		V = X
		W = bb
		goto i
	}
	yq = 0
	ad2 = m.G1
	ad3 = *(*int32)(unsafe.Add(a, uint32(ad2)+uint32(_consts[1])))
	ad4 = m.Env.PyDict_SetItem(m, ad3, x9, ho)
	a = m.M
	if ad4 < yq {
		y = X
		z = yq
		A = bb
		B = ho
		goto d
	}
	yr = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < yr {
		goto ew
	}
	ys = yr + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = ys
	if ys != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
ew:
	yt = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < yt {
		goto ex
	}
	yu = yt + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = yu
	if yu != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
ex:
	yv = m.G1
	ad5 = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad5
	rG = 0
	ad6 = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[52])))
	gc = Fn8721(m, ad6, c+48, 1, rG, rG)
	a = m.M
	if gc == 0 {
		w = 1
		q = c
		x = 40
		goto c
	}
	ad7 = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(ad7)+uint32(_consts[51])))
	hp = Fn8722(m, gc, yw)
	a = m.M
	if hp == 0 {
		fd = 0
		fe = gc
		ff = 40
		fg = rG
		goto y
	}
	yx = 0
	ad8 = m.G1
	ad9 = *(*int32)(unsafe.Add(a, uint32(ad8)+uint32(_consts[1])))
	aea = m.Env.PyDict_SetItem(m, ad9, yw, hp)
	a = m.M
	if !(yx <= aea) {
		y = gc
		z = yx
		A = 40
		B = hp
		goto d
	}
	yy = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < yy {
		goto ey
	}
	yz = yy + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = yz
	if yz != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
ey:
	yA = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < yA {
		goto ez
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = yB
	if yB != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
ez:
	pF = m.G1
	aeb = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aeb
	aec = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aec
	aed = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aed
	rH = 0
	aee = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[56])))
	aC = Fn8721(m, aee, c+48, 3, rH, rH)
	a = m.M
	if aC == 0 {
		w = 1
		q = c
		x = 41
		goto c
	}
	rI = m.G1
	yC = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[55])))
	yD = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[54])))
	hq = 41
	yE = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[53])))
	hr = Fn8722(m, aC, yE)
	a = m.M
	if hr == 0 {
		pc = aC
		pd = hq
		pe = rH
		goto H
	}
	yF = 0
	aef = m.G1
	aeg = *(*int32)(unsafe.Add(a, uint32(aef)+uint32(_consts[1])))
	aeh = m.Env.PyDict_SetItem(m, aeg, yE, hr)
	a = m.M
	if aeh < yF {
		aq = aC
		ar = hq
		as = yF
		at = hr
		goto o
	}
	yG = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < yG {
		goto eA
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = yH
	if yH != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
eA:
	hs = Fn8722(m, aC, yD)
	a = m.M
	if hs == 0 {
		V = aC
		W = hq
		goto i
	}
	yI = 0
	aei = m.G1
	aej = *(*int32)(unsafe.Add(a, uint32(aei)+uint32(_consts[1])))
	aek = m.Env.PyDict_SetItem(m, aej, yD, hs)
	a = m.M
	if aek < yI {
		aq = aC
		ar = hq
		as = yI
		at = hs
		goto o
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < yJ {
		goto eB
	}
	yK = yJ + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = yK
	if yK != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
eB:
	ht = Fn8722(m, aC, yC)
	a = m.M
	if ht == 0 {
		V = aC
		W = hq
		goto i
	}
	yL = 0
	ael = m.G1
	aem = *(*int32)(unsafe.Add(a, uint32(ael)+uint32(_consts[1])))
	aen = m.Env.PyDict_SetItem(m, aem, yC, ht)
	a = m.M
	if aen < yL {
		y = aC
		z = yL
		A = hq
		B = ht
		goto d
	}
	yM = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < yM {
		goto eC
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = yN
	if yN != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
eC:
	yO = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < yO {
		goto eD
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = yP
	if yP != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
eD:
	yQ = m.G1
	aeo = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aeo
	rJ = 0
	aep = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[58])))
	gd = Fn8721(m, aep, c+48, 1, rJ, rJ)
	a = m.M
	if gd == 0 {
		w = 1
		q = c
		x = 42
		goto c
	}
	aeq = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(aeq)+uint32(_consts[57])))
	hu = Fn8722(m, gd, yR)
	a = m.M
	if hu == 0 {
		fd = 0
		fe = gd
		ff = 42
		fg = rJ
		goto y
	}
	yS = 0
	aer = m.G1
	aes = *(*int32)(unsafe.Add(a, uint32(aer)+uint32(_consts[1])))
	aet = m.Env.PyDict_SetItem(m, aes, yR, hu)
	a = m.M
	if !(yS <= aet) {
		y = gd
		z = yS
		A = 42
		B = hu
		goto d
	}
	yT = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < yT {
		goto eE
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = yU
	if yU != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
eE:
	yV = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < yV {
		goto eF
	}
	yW = yV + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = yW
	if yW != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
eF:
	yX = m.G1
	aXo = *(*int64)(unsafe.Add(a, uint32(yX)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aXo
	rK = 0
	aeu = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[60])))
	bc = Fn8721(m, aeu, c+48, 2, rK, rK)
	a = m.M
	if bc == 0 {
		w = 1
		q = c
		x = 44
		goto c
	}
	yY = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[61])))
	pG = 44
	y0 = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[59])))
	hv = Fn8722(m, bc, y0)
	a = m.M
	if hv == 0 {
		pc = bc
		pd = pG
		pe = rK
		goto H
	}
	y1 = 0
	aev = m.G1
	aew = *(*int32)(unsafe.Add(a, uint32(aev)+uint32(_consts[1])))
	aex = m.Env.PyDict_SetItem(m, aew, y0, hv)
	a = m.M
	if aex < y1 {
		aq = bc
		ar = pG
		as = y1
		at = hv
		goto o
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < y2 {
		goto eG
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = y3
	if y3 != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
eG:
	hw = Fn8722(m, bc, yZ)
	a = m.M
	if hw == 0 {
		V = bc
		W = pG
		goto i
	}
	y4 = 0
	aey = m.G1
	aez = *(*int32)(unsafe.Add(a, uint32(aey)+uint32(_consts[1])))
	aeA = m.Env.PyDict_SetItem(m, aez, yZ, hw)
	a = m.M
	if aeA < y4 {
		y = bc
		z = y4
		A = pG
		B = hw
		goto d
	}
	y5 = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < y5 {
		goto eH
	}
	y6 = y5 + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = y6
	if y6 != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
eH:
	y7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < y7 {
		goto eI
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = y8
	if y8 != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
eI:
	fs = m.G1
	aeB = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aeB
	aXp = *(*int64)(unsafe.Add(a, uint32(fs)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aXp
	aeC = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aeC
	aeD = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aeD
	aeE = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aeE
	aeF = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aeF
	aeG = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[68])))
	aeH = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[69])))
	hx = Fn8721(m, aeG, c+48, 7, aeH, 1)
	a = m.M
	if hx == 0 {
		w = 1
		q = c
		x = 46
		goto c
	}
	hy = m.G1
	aeI = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aeI
	aXq = *(*int64)(unsafe.Add(a, uint32(hy)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aXq
	aeJ = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aeJ
	aeK = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aeK
	aeL = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aeL
	aeM = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aeM
	rL = 0
kR:
	y9 = *(*int32)(unsafe.Add(a, uint32(c+48+rL)))
	hz = Fn8722(m, hx, y9)
	a = m.M
	if hz == 0 {
		goto eJ
	}
	aeN = m.G1
	aeO = *(*int32)(unsafe.Add(a, uint32(aeN)+uint32(_consts[1])))
	aeP = m.Env.PyDict_SetItem(m, aeO, y9, hz)
	a = m.M
	if aeP < 0 {
		goto eJ
	}
	za = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < za {
		goto eK
	}
	zb = za + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = zb
	if zb != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
eK:
	zc = rL + 4
	if zc != 28 {
		rL = zc
		goto kR
	}
	zd = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < zd {
		goto eL
	}
	ze = zd + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = ze
	if ze != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
eL:
	rM = m.G1
	aeQ = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aeQ
	aeR = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[71])))
	zf = 1
	aeS = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[72])))
	ge = Fn8721(m, aeR, c+48, zf, aeS, zf)
	a = m.M
	if ge != 0 {
		goto kS
	}
	w = 1
	q = c
	x = 55
	goto c
S:
	qQ = 0
	qV = d
	qW = c
	qX = qQ
	qY = qQ
	qZ = qQ
	q0 = qQ
	q1 = qN
	q2 = qO
	q3 = qP
	goto kL
eM:
	qN = aan
	qO = aao
	qP = 74
	goto S
au:
	pb = 0
	au = pb
	av = pb
	aw = pb
	ax = vv
	ay = pb
	az = pb
	aA = 89
	ah = fv
	goto p
v:
	vu = 0
	aJ = vu
	an = e9
	aK = fa
	aL = vu
	aM = fb
	aN = vu
	aO = fc
	goto s
av:
	cf = 0
	if qK == cf {
		iz = d
		iA = c
		iB = cf
		iC = cf
		iD = cf
		iE = cf
		iF = qL
		iG = cf
		iH = qM
		goto Q
	}
	aJ = cf
	an = qK
	aK = cf
	aL = qL
	aM = qM
	aN = cf
	aO = cf
	goto s
eN:
	zM = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < zM {
		goto eO
	}
	zN = zM + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = zN
	if zN != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
eO:
	if zL == 0 {
		goto T
	}
	rN = m.G1
	afn = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = afn
	afo = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[74])))
	zO = 1
	afp = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[75])))
	gf = Fn8721(m, afo, c+48, zO, afp, zO)
	a = m.M
	if gf != 0 {
		goto kT
	}
	w = 1
	q = c
	x = 60
	goto c
eJ:
	qR = 0
	qS = hx
	qT = 46
	qU = hz
	goto R
kS:
	zg = 55
	aeT = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(aeT)+uint32(_consts[70])))
	hA = Fn8722(m, ge, zh)
	a = m.M
	if hA == 0 {
		V = ge
		W = zg
		goto i
	}
	zi = 0
	aeU = m.G1
	aeV = *(*int32)(unsafe.Add(a, uint32(aeU)+uint32(_consts[1])))
	aeW = m.Env.PyDict_SetItem(m, aeV, zh, hA)
	a = m.M
	if aeW < zi {
		y = ge
		z = zi
		A = zg
		B = hA
		goto d
	}
	zj = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < zj {
		goto eP
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = zk
	if zk != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
eP:
	zl = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < zl {
		goto eQ
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = zm
	if zm != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
eQ:
	pH = m.G1
	aeX = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aeX
	aeY = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aeY
	aeZ = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[78])))
	ae0 = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[79])))
	bd = Fn8721(m, aeZ, c+48, 2, ae0, 1)
	a = m.M
	if bd == 0 {
		w = 1
		q = c
		x = 56
		goto c
	}
	zn = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[77])))
	pI = 56
	zp = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[76])))
	hB = Fn8722(m, bd, zp)
	a = m.M
	if hB == 0 {
		V = bd
		W = pI
		goto i
	}
	zq = 0
	ae1 = m.G1
	ae2 = *(*int32)(unsafe.Add(a, uint32(ae1)+uint32(_consts[1])))
	ae3 = m.Env.PyDict_SetItem(m, ae2, zp, hB)
	a = m.M
	if ae3 < zq {
		aq = bd
		ar = pI
		as = zq
		at = hB
		goto o
	}
	zr = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < zr {
		goto eR
	}
	zs = zr + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = zs
	if zs != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
eR:
	hC = Fn8722(m, bd, zo)
	a = m.M
	if hC == 0 {
		V = bd
		W = pI
		goto i
	}
	zt = 0
	ae4 = m.G1
	ae5 = *(*int32)(unsafe.Add(a, uint32(ae4)+uint32(_consts[1])))
	ae6 = m.Env.PyDict_SetItem(m, ae5, zo, hC)
	a = m.M
	if ae6 < zt {
		y = bd
		z = zt
		A = pI
		B = hC
		goto d
	}
	zu = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < zu {
		goto eS
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = zv
	if zv != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
eS:
	zw = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < zw {
		goto eT
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = zx
	if zx != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
eT:
	pJ = m.G1
	ae7 = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ae7
	ae8 = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae8
	ae9 = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[82])))
	afa = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[83])))
	be = Fn8721(m, ae9, c+48, 2, afa, 1)
	a = m.M
	if be == 0 {
		w = 1
		q = c
		x = 57
		goto c
	}
	zy = m.G1
	zz = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[81])))
	pK = 57
	zA = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[80])))
	hD = Fn8722(m, be, zA)
	a = m.M
	if hD == 0 {
		V = be
		W = pK
		goto i
	}
	zB = 0
	afb = m.G1
	afc = *(*int32)(unsafe.Add(a, uint32(afb)+uint32(_consts[1])))
	afd = m.Env.PyDict_SetItem(m, afc, zA, hD)
	a = m.M
	if afd < zB {
		aq = be
		ar = pK
		as = zB
		at = hD
		goto o
	}
	zC = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < zC {
		goto eU
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = zD
	if zD != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
eU:
	hE = Fn8722(m, be, zz)
	a = m.M
	if hE == 0 {
		V = be
		W = pK
		goto i
	}
	zE = 0
	afe = m.G1
	aff = *(*int32)(unsafe.Add(a, uint32(afe)+uint32(_consts[1])))
	afg = m.Env.PyDict_SetItem(m, aff, zz, hE)
	a = m.M
	if afg < zE {
		y = be
		z = zE
		A = pK
		B = hE
		goto d
	}
	zF = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < zF {
		goto eV
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = zG
	if zG != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
eV:
	zH = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < zH {
		goto eW
	}
	zI = zH + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = zI
	if zI != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
eW:
	afh = m.G1
	afi = *(*int32)(unsafe.Add(a, uint32(afh)+uint32(_consts[37])))
	bf = Fn8723(m, afi)
	a = m.M
	if bf == 0 {
		w = 1
		q = c
		x = 59
		goto c
	}
	afj = m.G18
	if bf == afj {
		goto eX
	}
	afk = m.G17
	if bf == afk {
		goto eX
	}
	afl = m.G5
	if bf != afl {
		goto kU
	}
eX:
	afm = m.G18
	zL = base.B2i32(bf == afm)
	goto eN
kU:
	zJ = 0
	zK = m.Env.PyObject_IsTrue(m, bf)
	a = m.M
	if zJ <= zK {
		zL = zK
		goto eN
	}
	qK = bf
	qL = zJ
	qM = 59
	goto av
T:
	afZ = m.G1
	af0 = *(*int32)(unsafe.Add(a, uint32(afZ)+uint32(_consts[39])))
	aY = Fn8723(m, af0)
	a = m.M
	if aY != 0 {
		goto kV
	}
	w = 1
	q = c
	x = 67
	goto c
kT:
	zP = 60
	afq = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[73])))
	hF = Fn8722(m, gf, zQ)
	a = m.M
	if hF == 0 {
		V = gf
		W = zP
		goto i
	}
	zR = 0
	afr = m.G1
	afs = *(*int32)(unsafe.Add(a, uint32(afr)+uint32(_consts[1])))
	aft = m.Env.PyDict_SetItem(m, afs, zQ, hF)
	a = m.M
	if aft < zR {
		y = gf
		z = zR
		A = zP
		B = hF
		goto d
	}
	zS = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < zS {
		goto eY
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = zT
	if zT != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
eY:
	zU = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < zU {
		goto eZ
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = zV
	if zV != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
eZ:
	pL = m.G1
	afu = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = afu
	afv = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = afv
	afw = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[86])))
	afx = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[87])))
	bg = Fn8721(m, afw, c+48, 2, afx, 1)
	a = m.M
	if bg == 0 {
		w = 1
		q = c
		x = 61
		goto c
	}
	zW = m.G1
	zX = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[85])))
	pM = 61
	zY = *(*int32)(unsafe.Add(a, uint32(zW)+uint32(_consts[84])))
	hG = Fn8722(m, bg, zY)
	a = m.M
	if hG == 0 {
		V = bg
		W = pM
		goto i
	}
	zZ = 0
	afy = m.G1
	afz = *(*int32)(unsafe.Add(a, uint32(afy)+uint32(_consts[1])))
	afA = m.Env.PyDict_SetItem(m, afz, zY, hG)
	a = m.M
	if afA < zZ {
		aq = bg
		ar = pM
		as = zZ
		at = hG
		goto o
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < z0 {
		goto e0
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = z1
	if z1 != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
e0:
	hH = Fn8722(m, bg, zX)
	a = m.M
	if hH == 0 {
		V = bg
		W = pM
		goto i
	}
	z2 = 0
	afB = m.G1
	afC = *(*int32)(unsafe.Add(a, uint32(afB)+uint32(_consts[1])))
	afD = m.Env.PyDict_SetItem(m, afC, zX, hH)
	a = m.M
	if afD < z2 {
		y = bg
		z = z2
		A = pM
		B = hH
		goto d
	}
	z3 = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < z3 {
		goto e1
	}
	z4 = z3 + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = z4
	if z4 != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
e1:
	z5 = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < z5 {
		goto e2
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = z6
	if z6 != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
e2:
	rO = m.G1
	afE = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = afE
	afF = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[89])))
	z7 = 1
	afG = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[90])))
	gg = Fn8721(m, afF, c+48, z7, afG, z7)
	a = m.M
	if gg == 0 {
		w = 1
		q = c
		x = 62
		goto c
	}
	z8 = 62
	afH = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(afH)+uint32(_consts[88])))
	hI = Fn8722(m, gg, z9)
	a = m.M
	if hI == 0 {
		V = gg
		W = z8
		goto i
	}
	Aa = 0
	afI = m.G1
	afJ = *(*int32)(unsafe.Add(a, uint32(afI)+uint32(_consts[1])))
	afK = m.Env.PyDict_SetItem(m, afJ, z9, hI)
	a = m.M
	if afK < Aa {
		y = gg
		z = Aa
		A = z8
		B = hI
		goto d
	}
	Ab = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < Ab {
		goto e3
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = Ac
	if Ac != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
e3:
	Ad = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < Ad {
		goto e4
	}
	Ae = Ad + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = Ae
	if Ae != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
e4:
	rP = m.G1
	afL = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = afL
	afM = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[92])))
	Af = 1
	afN = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[93])))
	gh = Fn8721(m, afM, c+48, Af, afN, Af)
	a = m.M
	if gh == 0 {
		w = 1
		q = c
		x = 63
		goto c
	}
	Ag = 63
	afO = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(afO)+uint32(_consts[91])))
	hJ = Fn8722(m, gh, Ah)
	a = m.M
	if hJ == 0 {
		V = gh
		W = Ag
		goto i
	}
	Ai = 0
	afP = m.G1
	afQ = *(*int32)(unsafe.Add(a, uint32(afP)+uint32(_consts[1])))
	afR = m.Env.PyDict_SetItem(m, afQ, Ah, hJ)
	a = m.M
	if afR < Ai {
		y = gh
		z = Ai
		A = Ag
		B = hJ
		goto d
	}
	Aj = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < Aj {
		goto e5
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = Ak
	if Ak != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
e5:
	Al = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < Al {
		goto e6
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = Am
	if Am != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
e6:
	rQ = m.G1
	afS = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = afS
	afT = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[95])))
	An = 1
	afU = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[96])))
	gi = Fn8721(m, afT, c+48, An, afU, An)
	a = m.M
	if gi == 0 {
		w = 1
		q = c
		x = 64
		goto c
	}
	Ao = 64
	afV = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(afV)+uint32(_consts[94])))
	hK = Fn8722(m, gi, Ap)
	a = m.M
	if hK == 0 {
		V = gi
		W = Ao
		goto i
	}
	Aq = 0
	afW = m.G1
	afX = *(*int32)(unsafe.Add(a, uint32(afW)+uint32(_consts[1])))
	afY = m.Env.PyDict_SetItem(m, afX, Ap, hK)
	a = m.M
	if afY < Aq {
		y = gi
		z = Aq
		A = Ao
		B = hK
		goto d
	}
	Ar = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < Ar {
		goto e7
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = As
	if As != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
e7:
	At = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < At {
		goto T
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = Au
	if Au != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
	goto T
kV:
	hL = 0
	af1 = m.G1
	af2 = *(*int32)(unsafe.Add(a, uint32(af1)+uint32(_consts[49])))
	ft = Fn8723(m, af2)
	a = m.M
	if ft == 0 {
		fd = 0
		fe = aY
		ff = 67
		fg = hL
		goto y
	}
	af3 = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(af3)+uint32(_consts[97])))
	af4 = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	Aw = *(*int32)(unsafe.Add(a, uint32(af4)+72))
	if Aw == 0 {
		goto kW
	}
	af5 = m.T0[Aw].(func(*base.Module, int32, int32) int32)(m, ft, Av)
	a = m.M
	cg = af5
kX:
	if cg != 0 {
		goto kY
	}
	iu = 0
	iv = aY
	iw = 67
	ix = hL
	iy = ft
	goto E
kW:
	af6 = m.Env.PyObject_GetAttr(m, ft, Av)
	a = m.M
	cg = af6
	goto kX
kY:
	Ax = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < Ax {
		goto e8
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = Ay
	if Ay != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
e8:
	af7 = m.G1
	af8 = *(*int32)(unsafe.Add(a, uint32(af7)+uint32(_consts[49])))
	fu = Fn8723(m, af8)
	a = m.M
	if fu != 0 {
		goto kZ
	}
	C = 0
	D = aY
	E = cg
	F = 67
	G = hL
e:
	aam = 0
	aJ = C
	an = D
	aK = E
	aL = aam
	aM = F
	aN = G
	aO = aam
	goto s
kZ:
	af9 = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(af9)+uint32(_consts[98])))
	aga = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	AA = *(*int32)(unsafe.Add(a, uint32(aga)+72))
	if AA == 0 {
		goto k0
	}
	agb = m.T0[AA].(func(*base.Module, int32, int32) int32)(m, fu, Az)
	a = m.M
	gj = agb
k1:
	if gj != 0 {
		goto k2
	}
	r5 = aY
	r6 = cg
	r7 = 67
	r8 = hL
	r9 = fu
e9:
	D7 = 0
	aJ = D7
	an = r5
	aK = r6
	aL = D7
	aM = r7
	aN = r8
	aO = r9
	goto s
k0:
	agc = m.Env.PyObject_GetAttr(m, fu, Az)
	a = m.M
	gj = agc
	goto k1
fa:
	C = 0
	D = bi
	E = H
	F = 138
	G = aal
	goto e
I:
	pa = 0
	f = d
	g = c
	h = pa
	i = pa
	j = pa
	k = pa
	l = H
	n = aZ
	o = pa
	p = rY
	goto a
J:
	aak = 0
	f = d
	g = c
	h = o4
	i = o5
	j = o6
	k = o7
	l = o8
	n = aak
	o = aak
	p = o9
	goto a
b:
	o4 = r
	o5 = s
	o6 = t
	o7 = 0
	o8 = u
	o9 = v
	goto J
l:
	vt = 0
	r = vt
	s = vt
	t = vt
	u = af
	v = ag
	goto b
aw:
	C = vp
	D = vq
	E = vr
	F = vs
	G = 0
	goto e
fb:
	C = 0
	D = bj
	E = H
	F = 194
	G = aaj
	goto e
z:
	qJ = 0
	au = qJ
	av = qJ
	aw = qJ
	ax = f3
	ay = f4
	az = qJ
	aA = f5
	ah = f6
	goto p
fc:
	au = aaf
	av = 0
	aw = aag
	ax = H
	ay = aah
	az = aai
	aA = 197
	ah = cj
	goto p
fd:
	vo = 0
	aaf = aae
	aag = vo
	aah = vo
	aai = vo
	goto fc
fe:
	C = 0
	D = bk
	E = H
	F = 200
	G = aad
	goto e
ff:
	qI = 0
	au = aac
	av = qI
	aw = qI
	ax = H
	ay = qI
	az = qI
	aA = r2
	ah = bl
	goto p
fg:
	qH = 0
	au = aab
	av = qH
	aw = qH
	ax = b
	ay = qH
	az = qH
	aA = 223
	ah = fx
	goto p
fh:
	qG = 0
	au = aaa
	av = qG
	aw = qG
	ax = b
	ay = qG
	az = qG
	aA = 271
	ah = fy
	goto p
K:
	qF = 0
	au = o3
	av = qF
	aw = qF
	ax = b
	ay = qF
	az = qF
	aA = 273
	ah = aE
	goto p
h:
	r = R
	s = S
	t = 0
	u = T
	v = U
	goto b
q:
	Z9 = 0
	R = Z9
	S = Z9
	T = b
	U = aI
	goto h
fi:
	o2 = 0
	f = d
	g = c
	h = o2
	i = o2
	j = o2
	k = o2
	l = b
	n = fz
	o = o2
	p = sa
	goto a
fj:
	qE = 0
	au = Z8
	av = qE
	aw = qE
	ax = b
	ay = qE
	az = qE
	aA = 321
	ah = fA
	goto p
fk:
	Z7 = 0
	f = d
	g = c
	h = Z2
	i = Z3
	j = Z4
	k = Z7
	l = b
	n = Z5
	o = Z7
	p = Z6
	goto a
t:
	Z1 = 0
	Z2 = Z1
	Z3 = aV
	Z4 = Z1
	Z5 = aW
	Z6 = aX
	goto fk
fl:
	o1 = 0
	f = d
	g = c
	h = o1
	i = o1
	j = o1
	k = o1
	l = b
	n = bm
	o = o1
	p = sd
	goto a
ax:
	C = 0
	D = a0
	E = b
	F = 403
	G = vn
	goto e
fm:
	o0 = 0
	f = d
	g = c
	h = o0
	i = o0
	j = o0
	k = o0
	l = b
	n = bo
	o = o0
	p = sg
	goto a
ay:
	C = 0
	D = a1
	E = b
	F = 593
	G = vm
	goto e
az:
	oZ = 0
	f = d
	g = c
	h = oZ
	i = oZ
	j = oZ
	k = oZ
	l = b
	n = a2
	o = oZ
	p = sj
	goto a
fn:
	C = 0
	D = br
	E = b
	F = 625
	G = Z0
	goto e
fo:
	oY = 0
	f = d
	g = c
	h = oY
	i = oY
	j = oY
	k = oY
	l = b
	n = bs
	o = oY
	p = sm
	goto a
fp:
	e9 = bt
	fa = b
	fb = 641
	fc = ZZ
	goto v
fq:
	oX = 0
	f = d
	g = c
	h = oX
	i = oX
	j = oX
	k = oX
	l = b
	n = bu
	o = oX
	p = so
	goto a
fr:
	e9 = bv
	fa = b
	fb = 663
	fc = ZY
	goto v
fs:
	oW = 0
	f = d
	g = c
	h = oW
	i = oW
	j = oW
	k = oW
	l = b
	n = bw
	o = oW
	p = sq
	goto a
ft:
	e9 = bx
	fa = b
	fb = 691
	fc = ZX
	goto v
fu:
	oV = 0
	f = d
	g = c
	h = oV
	i = oV
	j = oV
	k = oV
	l = b
	n = by
	o = oV
	p = ss
	goto a
fv:
	e9 = bz
	fa = b
	fb = 759
	fc = ZW
	goto v
fw:
	oU = 0
	f = d
	g = c
	h = oU
	i = oU
	j = oU
	k = oU
	l = b
	n = bA
	o = oU
	p = su
	goto a
fx:
	e9 = bB
	fa = b
	fb = 816
	fc = ZV
	goto v
fy:
	oT = 0
	f = d
	g = c
	h = oT
	i = oT
	j = oT
	k = oT
	l = b
	n = bC
	o = oT
	p = sw
	goto a
fz:
	e9 = bD
	fa = b
	fb = 849
	fc = ZU
	goto v
fA:
	oS = 0
	f = d
	g = c
	h = oS
	i = oS
	j = oS
	k = oS
	l = b
	n = bE
	o = oS
	p = sy
	goto a
fB:
	e9 = bF
	fa = b
	fb = 871
	fc = ZT
	goto v
fC:
	oR = 0
	f = d
	g = c
	h = oR
	i = oR
	j = oR
	k = oR
	l = b
	n = bG
	o = oR
	p = sA
	goto a
aA:
	e9 = a3
	fa = b
	fb = 899
	fc = vl
	goto v
fD:
	oQ = 0
	f = d
	g = c
	h = oQ
	i = oQ
	j = oQ
	k = oQ
	l = b
	n = bH
	o = oQ
	p = sC
	goto a
aB:
	y = cI
	z = b
	A = 939
	B = vk
	goto d
U:
	ZS = 0
	Z2 = ZS
	Z3 = ZS
	Z4 = qB
	Z5 = qC
	Z6 = qD
	goto fk
m:
	ZR = 0
	r = ZR
	s = ZR
	t = ad
	u = b
	v = ae
	goto b
k:
	ad = 0
	ae = ab
	goto m
fE:
	oP = 0
	f = d
	g = c
	h = oP
	i = oP
	j = oP
	k = oP
	l = b
	n = bI
	o = oP
	p = sD
	goto a
aC:
	y = cL
	z = b
	A = 966
	B = vj
	goto d
fF:
	oO = 0
	f = d
	g = c
	h = oO
	i = oO
	j = oO
	k = oO
	l = b
	n = bJ
	o = oO
	p = sE
	goto a
aD:
	y = cO
	z = b
	A = 1015
	B = vi
	goto d
fG:
	oN = 0
	f = d
	g = c
	h = oN
	i = oN
	j = oN
	k = oN
	l = b
	n = bK
	o = oN
	p = sF
	goto a
aE:
	y = cR
	z = b
	A = 1042
	B = vh
	goto d
fH:
	oM = 0
	f = d
	g = c
	h = oM
	i = oM
	j = oM
	k = oM
	l = b
	n = bL
	o = oM
	p = sG
	goto a
k3:
	atf = m.G1
	atg = *(*int32)(unsafe.Add(a, uint32(atf)+uint32(_consts[55])))
	h6 = Fn8723(m, atg)
	a = m.M
	if h6 == 0 {
		goto fI
	}
	cU = m.Env.PyDict_New(m)
	a = m.M
	if cU != 0 {
		goto k4
	}
	sJ = 0
	ZN = sJ
	ZO = sJ
	ZP = sJ
k5:
	au = ZN
	av = 0
	aw = ZO
	ax = b
	ay = ZP
	az = gy
	aA = 1070
	ah = h6
	goto p
C:
	R = gz
	S = 0
	T = gA
	U = gB
	goto h
k6:
	*(*int32)(unsafe.Add(a, uint32(ao)+76)) = aE
	aj7 = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	*(*int32)(unsafe.Add(a, uint32(aj7)+8)) = D6
	aj8 = m.G2
	*(*int32)(unsafe.Add(a, uint32(ao)+72)) = aj8 + 4728
	jb = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < jb {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = jb + 1
	if jb == 1073741823 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = jb
	if jb != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aF:
	aj9 = *(*int32)(unsafe.Add(a, uint32(e)))
	aka = m.G16
	akb = m.G1
	D8 = *(*int32)(unsafe.Add(a, uint32(akb)+uint32(_consts[99])))
	if aj9 != aka {
		goto k7
	}
	akc = m.Env.PyDict_SetItem(m, b, D8, ao)
	a = m.M
	D9 = akc
k8:
	Ea = 0
	if Ea <= D9 {
		goto k9
	}
	y = ao
	z = b
	A = 273
	B = Ea
	goto d
k2:
	AB = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < AB {
		goto fJ
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = AC
	if AC != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
fJ:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gj
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cg
	hM = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if hM == 0 {
		AD = 0
		aJ = AD
		an = aY
		aK = cg
		aL = gj
		aM = 67
		aN = hL
		aO = AD
		goto s
	}
	AE = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < AE {
		goto fK
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = AF
	if AF != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
fK:
	AG = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < AG {
		goto fL
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = AH
	if AH != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
fL:
	hN = Fn8724(m, aY, hM)
	a = m.M
	if hN == 0 {
		iu = 0
		iv = aY
		iw = 67
		ix = hL
		iy = hM
		goto E
	}
	AI = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < AI {
		goto fM
	}
	AJ = AI + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = AJ
	if AJ != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
fM:
	AK = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < AK {
		goto fN
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = AL
	if AL != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
fN:
	rR = 0
	AM = m.G1
	agd = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[1])))
	age = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[100])))
	agf = m.Env.PyDict_SetItem(m, agd, age, hN)
	a = m.M
	if !(rR <= agf) {
		qN = hN
		qO = rR
		qP = 67
		goto S
	}
	AN = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < AN {
		goto fO
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = AO
	if AO != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
fO:
	agg = m.G1
	agh = *(*int32)(unsafe.Add(a, uint32(agg)+uint32(_consts[101])))
	hO = Fn8723(m, agh)
	a = m.M
	if hO == 0 {
		w = 1
		q = c
		x = 74
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hO
	agi = m.G27
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = agi
	hP = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if hP == 0 {
		aan = hO
		aao = rR
		goto eM
	}
	AP = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < AP {
		goto fP
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = AQ
	if AQ != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
fP:
	agj = m.G16
	hQ = Fn8724(m, agj, hP)
	a = m.M
	if hQ == 0 {
		AR = 0
		f3 = AR
		f4 = AR
		f5 = 74
		f6 = hP
		goto z
	}
	AS = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < AS {
		goto fQ
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = AT
	if AT != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
fQ:
	rS = 0
	AU = m.G1
	agk = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[1])))
	agl = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[102])))
	agm = m.Env.PyDict_SetItem(m, agk, agl, hQ)
	a = m.M
	if agm < rS {
		aan = hQ
		aao = rS
		goto eM
	}
	AV = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < AV {
		goto fR
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = AW
	if AW != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
fR:
	agn = m.G1
	ago = *(*int32)(unsafe.Add(a, uint32(agn)+uint32(_consts[39])))
	hR = Fn8723(m, ago)
	a = m.M
	if hR == 0 {
		w = 1
		q = c
		x = 79
		goto c
	}
	agp = m.G1
	agq = *(*int32)(unsafe.Add(a, uint32(agp)+uint32(_consts[103])))
	hS = Fn8724(m, hR, agq)
	a = m.M
	if hS == 0 {
		qN = hR
		qO = rS
		qP = 79
		goto S
	}
	AX = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < AX {
		goto fS
	}
	AY = AX + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = AY
	if AY != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
fS:
	AZ = 0
	A0 = m.G1
	agr = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[1])))
	ags = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[104])))
	agt = m.Env.PyDict_SetItem(m, agr, ags, hS)
	a = m.M
	if !(AZ <= agt) {
		f3 = AZ
		f4 = 0
		f5 = 79
		f6 = hS
		goto z
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < A1 {
		goto fT
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = A2
	if A2 != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
fT:
	fv = m.Env.PyDict_New(m)
	a = m.M
	if fv == 0 {
		w = 1
		q = c
		x = 89
		goto c
	}
	A3 = 0
	A4 = m.G1
	agu = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[105])))
	agv = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[106])))
	agw = m.Env.PyDict_SetItem(m, fv, agu, agv)
	a = m.M
	if agw < A3 {
		vv = A3
		goto au
	}
	A5 = 0
	A6 = m.G1
	agx = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[107])))
	agy = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[108])))
	agz = m.Env.PyDict_SetItem(m, fv, agx, agy)
	a = m.M
	if agz < A5 {
		vv = A5
		goto au
	}
	rT = 0
	A7 = m.G1
	agA = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[1])))
	agB = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[109])))
	agC = m.Env.PyDict_SetItem(m, agA, agB, fv)
	a = m.M
	if agC < rT {
		vv = rT
		goto au
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < A8 {
		goto fU
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = A9
	if A9 != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
fU:
	agD = m.G1
	agE = *(*int32)(unsafe.Add(a, uint32(agD)+uint32(_consts[39])))
	hT = Fn8723(m, agE)
	a = m.M
	if hT == 0 {
		w = 1
		q = c
		x = 92
		goto c
	}
	agF = m.G1
	agG = *(*int32)(unsafe.Add(a, uint32(agF)+uint32(_consts[110])))
	hU = Fn8724(m, hT, agG)
	a = m.M
	if hU == 0 {
		f3 = rT
		f4 = 0
		f5 = 92
		f6 = hT
		goto z
	}
	Ba = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < Ba {
		goto fV
	}
	Bb = Ba + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = Bb
	if Bb != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
fV:
	Bc = 0
	Bd = m.G1
	agH = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[1])))
	agI = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[111])))
	agJ = m.Env.PyDict_SetItem(m, agH, agI, hU)
	a = m.M
	if !(Bc <= agJ) {
		qN = hU
		qO = Bc
		qP = 92
		goto S
	}
	Be = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < Be {
		goto fW
	}
	Bf = Be + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = Bf
	if Bf != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
fW:
	agK = m.G61
	agL = *(*int32)(unsafe.Add(a, uint32(agK)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = agL
	Z = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if Z == 0 {
		w = 1
		q = c
		x = 101
		goto c
	}
	Bg = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < Bg {
		goto la
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = Bg + 1
la:
	aD = Fn8725(m, Z)
	a = m.M
	if aD == 0 {
		f3 = 0
		f4 = Z
		f5 = 101
		f6 = Z
		goto z
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < Bh {
		goto fX
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = Bi
	if Bi != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
fX:
	Bj = 0
	iX = 101
	bh = Fn8726(m, aD)
	a = m.M
	if bh == 0 {
		aaw = 0
		aax = aD
		aay = Z
		aaz = iX
		aaA = Bj
		goto kI
	}
	rU = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[112])))
	agM = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[113])))
	agN = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[114])))
	ch = Fn8727(m, bh, aD, Bk, Bk, agM, agN)
	a = m.M
	if ch == 0 {
		Bl = 0
		aJ = Bl
		an = aD
		aK = Bl
		aL = Z
		aM = iX
		aN = Bj
		aO = bh
		goto s
	}
	if aD == Z {
		goto lb
	}
	Bm = 0
	agO = m.G1
	agP = m.Env.PyDict_SetItemString(m, ch, agO+96495, Z)
	a = m.M
	if !(Bm <= agP) {
		aJ = 0
		an = aD
		aK = ch
		aL = Z
		aM = iX
		aN = Bm
		aO = bh
		goto s
	}
lb:
	Bn = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < Bn {
		goto fY
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = Bo
	if Bo != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
fY:
	agQ = m.G1
	agR = *(*int32)(unsafe.Add(a, uint32(agQ)+uint32(_consts[112])))
	gk = Fn8728(m, bh, agR, aD, ch)
	a = m.M
	if gk == 0 {
		e9 = aD
		fa = ch
		fb = iX
		fc = bh
		goto v
	}
	agS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gk)
	a = m.M
	Bp = m.G1
	agT = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[1])))
	agU = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[112])))
	agV = m.Env.PyDict_SetItem(m, agT, agU, gk)
	a = m.M
	if !(0 <= agV) {
		Bq = 0
		aJ = Bq
		an = aD
		aK = ch
		aL = gk
		aM = iX
		aN = Bq
		aO = bh
		goto s
	}
	Br = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < Br {
		goto fZ
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = Bs
	if Bs != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
fZ:
	Bt = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < Bt {
		goto f0
	}
	Bu = Bt + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = Bu
	if Bu != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
f0:
	Bv = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Bv {
		goto f1
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Bw
	if Bw != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
f1:
	Bx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Bx {
		goto f2
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = By
	if By != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
f2:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 0
	agW = m.G1
	agX = *(*int32)(unsafe.Add(a, uint32(agW)+uint32(_consts[115])))
	hV = Fn8729(m, agX, c+52, -2147483648)
	a = m.M
	if hV == 0 {
		w = 1
		q = c
		x = 109
		goto c
	}
	Bz = 0
	BA = m.G1
	agY = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[1])))
	agZ = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[116])))
	ag0 = m.Env.PyDict_SetItem(m, agY, agZ, hV)
	a = m.M
	if !(Bz <= ag0) {
		ak = Bz
		al = hV
		am = 109
		goto n
	}
	BB = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < BB {
		goto f3
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = BC
	if BC != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
f3:
	rV = m.G1
	ag1 = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[1])))
	ag2 = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[117])))
	ag3 = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[118])))
	ag4 = m.Env.PyDict_SetItem(m, ag1, ag2, ag3)
	a = m.M
	if !(0 <= ag4) {
		w = 1
		q = c
		x = 116
		goto c
	}
	BD = 122
	ag5 = m.G1
	ag6 = *(*int32)(unsafe.Add(a, uint32(ag5)+uint32(_consts[40])))
	iY = Fn8723(m, ag6)
	a = m.M
	if iY == 0 {
		w = 1
		q = c
		x = BD
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	ag7 = m.G27
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ag7
	ag8 = m.G1
	ag9 = *(*int32)(unsafe.Add(a, uint32(ag8)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ag9
	hW = Fn8729(m, iY, c+52, -2147483646)
	a = m.M
	BE = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < BE {
		goto f4
	}
	BF = BE + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = BF
	if BF != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
f4:
	if hW == 0 {
		w = 1
		q = c
		x = BD
		goto c
	}
	BG = 0
	BH = m.G1
	aha = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[1])))
	ahb = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[119])))
	ahc = m.Env.PyDict_SetItem(m, aha, ahb, hW)
	a = m.M
	if !(BG <= ahc) {
		ak = BG
		al = hW
		am = 122
		goto n
	}
	BI = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < BI {
		goto f5
	}
	BJ = BI + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = BJ
	if BJ != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
f5:
	BK = 126
	ahd = m.G1
	ahe = *(*int32)(unsafe.Add(a, uint32(ahd)+uint32(_consts[40])))
	iZ = Fn8723(m, ahe)
	a = m.M
	if iZ == 0 {
		w = 1
		q = c
		x = BK
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	ahf = m.G27
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ahf
	ahg = m.G1
	ahh = *(*int32)(unsafe.Add(a, uint32(ahg)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ahh
	hX = Fn8729(m, iZ, c+52, -2147483646)
	a = m.M
	BL = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < BL {
		goto f6
	}
	BM = BL + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = BM
	if BM != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
f6:
	if hX == 0 {
		w = 1
		q = c
		x = BK
		goto c
	}
	BN = 0
	BO = m.G1
	ahi = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[1])))
	ahj = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[120])))
	ahk = m.Env.PyDict_SetItem(m, ahi, ahj, hX)
	a = m.M
	if !(BN <= ahk) {
		ak = BN
		al = hX
		am = 126
		goto n
	}
	BP = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < BP {
		goto f7
	}
	BQ = BP + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = BQ
	if BQ != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
f7:
	BR = 129
	ahl = m.G1
	ahm = *(*int32)(unsafe.Add(a, uint32(ahl)+uint32(_consts[40])))
	i0 = Fn8723(m, ahm)
	a = m.M
	if i0 == 0 {
		w = 1
		q = c
		x = BR
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	ahn = m.G27
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ahn
	aho = m.G1
	ahp = *(*int32)(unsafe.Add(a, uint32(aho)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ahp
	hY = Fn8729(m, i0, c+52, -2147483646)
	a = m.M
	BS = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < BS {
		goto f8
	}
	BT = BS + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = BT
	if BT != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
f8:
	if hY == 0 {
		w = 1
		q = c
		x = BR
		goto c
	}
	pN = 0
	BU = m.G1
	ahq = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[1])))
	ahr = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[121])))
	ahs = m.Env.PyDict_SetItem(m, ahq, ahr, hY)
	a = m.M
	if !(pN <= ahs) {
		ak = pN
		al = hY
		am = 129
		goto n
	}
	BV = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < BV {
		goto f9
	}
	BW = BV + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = BW
	if BW != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
f9:
	aht = m.G1
	ahu = *(*int32)(unsafe.Add(a, uint32(aht)+uint32(_consts[119])))
	gl = Fn8723(m, ahu)
	a = m.M
	if gl == 0 {
		w = 1
		q = c
		x = 131
		goto c
	}
	ahv = m.G1
	ahw = *(*int32)(unsafe.Add(a, uint32(ahv)+uint32(_consts[104])))
	hZ = Fn8723(m, ahw)
	a = m.M
	if hZ == 0 {
		ak = pN
		al = gl
		am = 131
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hZ
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gl
	h0 = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if h0 == 0 {
		vp = pN
		vq = gl
		vr = hZ
		vs = 131
		goto aw
	}
	BX = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < BX {
		goto ga
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = BY
	if BY != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
ga:
	BZ = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < BZ {
		goto gb
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = B0
	if B0 != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
gb:
	ahx = m.G13
	h1 = Fn8724(m, ahx, h0)
	a = m.M
	if h1 == 0 {
		B1 = 0
		f3 = B1
		f4 = B1
		f5 = 131
		f6 = h0
		goto z
	}
	B2 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < B2 {
		goto gc
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = B3
	if B3 != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
gc:
	B4 = 0
	B5 = m.G1
	ahy = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[1])))
	ahz = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[122])))
	ahA = m.Env.PyDict_SetItem(m, ahy, ahz, h1)
	a = m.M
	if !(B4 <= ahA) {
		gz = B4
		gA = h1
		gB = 131
		goto C
	}
	B6 = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < B6 {
		goto gd
	}
	B7 = B6 + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = B7
	if B7 != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
gd:
	ahB = m.G1
	ahC = *(*int32)(unsafe.Add(a, uint32(ahB)+uint32(_consts[123])))
	gm = Fn8723(m, ahC)
	a = m.M
	if gm == 0 {
		w = 1
		q = c
		x = 132
		goto c
	}
	ahD = m.G1
	ahE = *(*int32)(unsafe.Add(a, uint32(ahD)+uint32(_consts[29])))
	h2 = Fn8723(m, ahE)
	a = m.M
	if h2 == 0 {
		ak = 0
		al = gm
		am = 132
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = h2
	B8 = m.G1
	ahF = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ahF
	gn = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[125])))
	if gn != 0 {
		goto lc
	}
	Ch = gm
	Ci = h2
ld:
	qK = Ch
	qL = Ci
	qM = 132
	goto av
le:
	Cj = 0
	Ck = m.G1
	ahG = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[1])))
	ahH = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[124])))
	ahI = m.Env.PyDict_SetItem(m, ahG, ahH, h3)
	a = m.M
	if Cj <= ahI {
		goto lf
	}
	gz = Cj
	gA = h3
	gB = 132
	goto C
lc:
	B9 = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < B9 {
		goto lg
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = B9 + 1
lg:
	h3 = m.Env.PyObject_Vectorcall(m, gm, c+52, int32(-2147483647), gn)
	a = m.M
	Ca = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < Ca {
		goto ge
	}
	Cb = Ca + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = Cb
	if Cb != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
ge:
	Cc = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < Cc {
		goto gf
	}
	Cd = Cc + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = Cd
	if Cd != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
gf:
	Ce = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < Ce {
		goto gg
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = Cf
	if Cf != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
gg:
	if h3 != 0 {
		goto le
	}
	Cg = 0
	Ch = Cg
	Ci = Cg
	goto ld
lf:
	Cl = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < Cl {
		goto gh
	}
	Cm = Cl + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = Cm
	if Cm != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
gh:
	rW = m.G1
	ahJ = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[1])))
	ahK = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[126])))
	ahL = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[127])))
	ahM = m.Env.PyDict_SetItem(m, ahJ, ahK, ahL)
	a = m.M
	if !(0 <= ahM) {
		w = 1
		q = c
		x = 134
		goto c
	}
	Cn = 0
	rX = m.G1
	ahN = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[4])))
	Co = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[128])))
	ahO = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[113])))
	H = Fn8727(m, Cn, ahN, Co, Co, ahO, Cn)
	a = m.M
	if H == 0 {
		w = 1
		q = c
		x = 138
		goto c
	}
	bi = m.Env.PyDict_New(m)
	a = m.M
	if bi == 0 {
		gz = 0
		gA = H
		gB = 138
		goto C
	}
	Cp = 0
	Cq = m.G1
	ahP = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[129])))
	ahQ = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[130])))
	ahR = m.Env.PyDict_SetItem(m, bi, ahP, ahQ)
	a = m.M
	if ahR < Cp {
		aal = Cp
		goto fa
	}
	Cr = 0
	Cs = m.G1
	ahS = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[131])))
	ahT = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[132])))
	ahU = m.Env.PyDict_SetItem(m, bi, ahS, ahT)
	a = m.M
	if ahU < Cr {
		aal = Cr
		goto fa
	}
	ahV = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ahW = m.G16
	ahX = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(ahX)+uint32(_consts[133])))
	if ahV != ahW {
		goto lh
	}
	ahY = m.Env.PyDict_SetItem(m, H, Ct, bi)
	a = m.M
	Cu = ahY
li:
	Cv = 0
	if Cv <= Cu {
		goto lj
	}
	y = bi
	z = H
	A = 138
	B = Cv
	goto d
lh:
	ahZ = m.Env.PyObject_SetItem(m, H, Ct, bi)
	a = m.M
	Cu = ahZ
	goto li
lj:
	Cw = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Cw {
		goto gi
	}
	Cx = Cw + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Cx
	if Cx != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
gi:
	rY = 142
	aZ = m.Env.PyDict_New(m)
	a = m.M
	if aZ == 0 {
		gz = 0
		gA = H
		gB = rY
		goto C
	}
	Cy = m.G1
	ah0 = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[134])))
	ah1 = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[135])))
	ah2 = m.Env.PyDict_SetItem(m, aZ, ah0, ah1)
	a = m.M
	if ah2 < 0 {
		goto I
	}
	Cz = m.G1
	ah3 = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[136])))
	ah4 = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[137])))
	ah5 = m.Env.PyDict_SetItem(m, aZ, ah3, ah4)
	a = m.M
	if ah5 < 0 {
		goto I
	}
	CA = m.G1
	ah6 = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[138])))
	ah7 = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[139])))
	ah8 = m.Env.PyDict_SetItem(m, aZ, ah6, ah7)
	a = m.M
	if ah8 < 0 {
		goto I
	}
	CB = m.G1
	ah9 = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[140])))
	aia = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[128])))
	aib = m.Env.PyDict_SetItem(m, aZ, ah9, aia)
	a = m.M
	if aib < 0 {
		goto I
	}
	i1 = m.G1
	aic = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[141])))
	CC = 0
	aid = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[113])))
	aie = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[1])))
	aif = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[142])))
	gp = Fn8730(m, i1+893904, 1, aic, CC, aid, aie, aif)
	a = m.M
	if gp == CC {
		goto I
	}
	aig = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gp)+76)) = aZ
	i2 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < i2 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i2 + 1
	if i2 == 1073741823 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i2
	if i2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aG:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	aih = m.G1
	aii = *(*int32)(unsafe.Add(a, uint32(aih)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gp
	gq = Fn8729(m, aii, c+52, -2147483647)
	a = m.M
	CD = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < CD {
		goto gj
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = CE
	if CE != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
gj:
	if gq == 0 {
		af = H
		ag = rY
		goto l
	}
	aij = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aik = m.G16
	ail = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(ail)+uint32(_consts[144])))
	if aij != aik {
		goto lk
	}
	aim = m.Env.PyDict_SetItem(m, H, CF, gq)
	a = m.M
	CG = aim
ll:
	CH = 0
	if CH <= CG {
		goto lm
	}
	vp = CH
	vq = gq
	vr = H
	vs = 142
	goto aw
lk:
	ain = m.Env.PyObject_SetItem(m, H, CF, gq)
	a = m.M
	CG = ain
	goto ll
lm:
	CI = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < CI {
		goto gk
	}
	CJ = CI + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = CJ
	if CJ != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
gk:
	bj = m.Env.PyDict_New(m)
	a = m.M
	if bj == 0 {
		gz = 0
		gA = H
		gB = 194
		goto C
	}
	CK = 0
	CL = m.G1
	aio = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[145])))
	aip = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[120])))
	aiq = m.Env.PyDict_SetItem(m, bj, aio, aip)
	a = m.M
	if aiq < CK {
		aaj = CK
		goto fb
	}
	CM = 0
	CN = m.G1
	air = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[140])))
	ais = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[120])))
	ait = m.Env.PyDict_SetItem(m, bj, air, ais)
	a = m.M
	if ait < CM {
		aaj = CM
		goto fb
	}
	rZ = 0
	i3 = m.G1
	aiu = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[146])))
	aiv = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[113])))
	aiw = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[1])))
	aix = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[147])))
	ci = Fn8730(m, i3+893920, rZ, aiu, rZ, aiv, aiw, aix)
	a = m.M
	if ci == 0 {
		y = bj
		z = H
		A = 194
		B = rZ
		goto d
	}
	aiy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+76)) = bj
	i4 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < i4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = i4 + 1
	if i4 == 1073741823 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = i4
	if i4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
aH:
	aiz = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aiA = m.G16
	aiB = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(aiB)+uint32(_consts[148])))
	if aiz != aiA {
		goto ln
	}
	aiC = m.Env.PyDict_SetItem(m, H, CO, ci)
	a = m.M
	CP = aiC
lo:
	CQ = 0
	if CQ <= CP {
		goto lp
	}
	f3 = H
	f4 = CQ
	f5 = 194
	f6 = ci
	goto z
ln:
	aiD = m.Env.PyObject_SetItem(m, H, CO, ci)
	a = m.M
	CP = aiD
	goto lo
lp:
	CR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < CR {
		goto gl
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = CS
	if CS != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
gl:
	cj = m.Env.PyDict_New(m)
	a = m.M
	if cj == 0 {
		gz = 0
		gA = H
		gB = 197
		goto C
	}
	CT = 0
	CU = m.G1
	aiE = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[145])))
	aiF = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[121])))
	aiG = m.Env.PyDict_SetItem(m, cj, aiE, aiF)
	a = m.M
	if !(CT <= aiG) {
		r0 = 0
		aaf = r0
		aag = r0
		aah = r0
		aai = CT
		goto fc
	}
	CV = 0
	CW = m.G1
	aiH = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[140])))
	aiI = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[121])))
	aiJ = m.Env.PyDict_SetItem(m, cj, aiH, aiI)
	a = m.M
	if aiJ < CV {
		aae = CV
		goto fd
	}
	pO = 0
	i5 = m.G1
	aiK = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[149])))
	aiL = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[113])))
	aiM = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[1])))
	aiN = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[150])))
	ck = Fn8730(m, i5+893936, pO, aiK, pO, aiL, aiM, aiN)
	a = m.M
	if ck == pO {
		aae = pO
		goto fd
	}
	aiO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+76)) = cj
	i6 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < i6 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = i6 + 1
	if i6 == 1073741823 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(cj))) = i6
	if i6 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
aI:
	aiP = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aiQ = m.G16
	aiR = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(aiR)+uint32(_consts[151])))
	if aiP != aiQ {
		goto lq
	}
	aiS = m.Env.PyDict_SetItem(m, H, CX, ck)
	a = m.M
	CY = aiS
lr:
	CZ = 0
	if CZ <= CY {
		goto ls
	}
	vp = CZ
	vq = ck
	vr = H
	vs = 197
	goto aw
lq:
	aiT = m.Env.PyObject_SetItem(m, H, CX, ck)
	a = m.M
	CY = aiT
	goto lr
ls:
	C0 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < C0 {
		goto gm
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = C1
	if C1 != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
gm:
	bk = m.Env.PyDict_New(m)
	a = m.M
	if bk == 0 {
		C2 = 0
		R = C2
		S = C2
		T = H
		U = 200
		goto h
	}
	C3 = 0
	C4 = m.G1
	aiU = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[152])))
	aiV = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[101])))
	aiW = m.Env.PyDict_SetItem(m, bk, aiU, aiV)
	a = m.M
	if aiW < C3 {
		aad = C3
		goto fe
	}
	C5 = 0
	C6 = m.G1
	aiX = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[140])))
	aiY = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[101])))
	aiZ = m.Env.PyDict_SetItem(m, bk, aiX, aiY)
	a = m.M
	if aiZ < C5 {
		aad = C5
		goto fe
	}
	r1 = 0
	i7 = m.G1
	ai0 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[153])))
	ai1 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[113])))
	ai2 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[1])))
	ai3 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[154])))
	cl = Fn8730(m, i7+893952, r1, ai0, r1, ai1, ai2, ai3)
	a = m.M
	if cl == 0 {
		y = bk
		z = H
		A = 200
		B = r1
		goto d
	}
	ai4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cl)+76)) = bk
	i8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < i8 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = i8 + 1
	if i8 == 1073741823 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = i8
	if i8 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
aJ:
	ai5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ai6 = m.G16
	ai7 = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(ai7)+uint32(_consts[155])))
	if ai5 != ai6 {
		goto lt
	}
	ai8 = m.Env.PyDict_SetItem(m, H, C7, cl)
	a = m.M
	C8 = ai8
lu:
	C9 = 0
	if C9 <= C8 {
		goto lv
	}
	f3 = H
	f4 = C9
	f5 = 200
	f6 = cl
	goto z
lt:
	ai9 = m.Env.PyObject_SetItem(m, H, C7, cl)
	a = m.M
	C8 = ai9
	goto lu
lv:
	Da = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < Da {
		goto gn
	}
	Db = Da + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = Db
	if Db != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
gn:
	Dc = m.G1
	aja = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[4])))
	ajb = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[128])))
	ajc = m.G8
	bl = Fn8728(m, ajc, ajb, aja, H)
	a = m.M
	if bl == 0 {
		Dd = 0
		R = Dd
		S = Dd
		T = H
		U = 138
		goto h
	}
	ajd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	r2 = 137
	aje = m.G1
	ajf = *(*int32)(unsafe.Add(a, uint32(aje)+uint32(_consts[20])))
	fw = Fn8723(m, ajf)
	a = m.M
	if fw == 0 {
		f3 = H
		f4 = 0
		f5 = r2
		f6 = bl
		goto z
	}
	ajg = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(ajg)+uint32(_consts[156])))
	ajh = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	Df = *(*int32)(unsafe.Add(a, uint32(ajh)+72))
	if Df == 0 {
		goto lw
	}
	aji = m.T0[Df].(func(*base.Module, int32, int32) int32)(m, fw, De)
	a = m.M
	gr = aji
lx:
	if gr == 0 {
		aac = fw
		goto ff
	}
	Dg = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < Dg {
		goto gp
	}
	Dh = Dg + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = Dh
	if Dh != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
gp:
	ajk = m.G18
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ajk
	Di = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Di
	ajl = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(ajl)+uint32(_consts[157])))
	if gs != 0 {
		goto ly
	}
	Do = gr
lz:
	r3 = 0
	au = r3
	av = Do
	aw = r3
	ax = H
	ay = Di
	az = r3
	aA = r2
	ah = bl
	goto p
lw:
	ajj = m.Env.PyObject_GetAttr(m, fw, De)
	a = m.M
	gr = ajj
	goto lx
lA:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bl
	Dp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Dp
	h4 = Fn8729(m, i9, c+52, -2147483647)
	a = m.M
	Dq = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < Dq {
		goto gq
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = Dr
	if Dr != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
gq:
	if h4 == 0 {
		aac = Dp
		goto ff
	}
	Ds = 0
	Dt = m.G1
	ajm = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[1])))
	ajn = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[128])))
	ajo = m.Env.PyDict_SetItem(m, ajm, ajn, h4)
	a = m.M
	if Ds <= ajo {
		goto lB
	}
	Du = 0
	aJ = Du
	an = h4
	aK = H
	aL = Du
	aM = 138
	aN = Ds
	aO = bl
	goto s
ly:
	Dj = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < Dj {
		goto lC
	}
	*(*int32)(unsafe.Add(a, uint32(gs))) = Dj + 1
lC:
	i9 = m.Env.PyObject_Vectorcall(m, gr, c+52, int32(-2147483648), gs)
	a = m.M
	Dk = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < Dk {
		goto gr
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = Dl
	if Dl != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
gr:
	Dm = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < Dm {
		goto gs
	}
	Dn = Dm + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = Dn
	if Dn != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
gs:
	if i9 != 0 {
		goto lA
	}
	Do = 0
	goto lz
lB:
	Dv = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < Dv {
		goto gt
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = Dw
	if Dw != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
gt:
	Dx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Dx {
		goto gu
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Dy
	if Dy != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
gu:
	Dz = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Dz {
		goto gv
	}
	DA = Dz + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = DA
	if DA != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
gv:
	DB = 0
	pP = m.G1
	ajp = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[4])))
	DC = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[158])))
	ajq = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[113])))
	ajr = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[159])))
	b = Fn8727(m, DB, ajp, DC, DC, ajq, ajr)
	a = m.M
	if b == 0 {
		w = 1
		q = c
		x = 223
		goto c
	}
	fx = m.Env.PyDict_New(m)
	a = m.M
	if fx == 0 {
		R = 0
		S = DB
		T = b
		U = 223
		goto h
	}
	DD = 0
	DE = m.G1
	ajs = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[160])))
	ajt = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[161])))
	aju = m.Env.PyDict_SetItem(m, fx, ajs, ajt)
	a = m.M
	if aju < DD {
		aab = DD
		goto fg
	}
	ajv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ajw = m.G16
	ajx = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(ajx)+uint32(_consts[133])))
	if ajv != ajw {
		goto lD
	}
	ajy = m.Env.PyDict_SetItem(m, b, DF, fx)
	a = m.M
	DG = ajy
lE:
	DH = 0
	if DG < DH {
		aab = DH
		goto fg
	}
	e = b + 4
	DI = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < DI {
		goto gw
	}
	DJ = DI + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = DJ
	if DJ != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
gw:
	ajA = *(*int32)(unsafe.Add(a, uint32(e)))
	ajB = m.G16
	DK = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[162])))
	DM = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[163])))
	if ajA != ajB {
		goto lF
	}
	ajC = m.Env.PyDict_SetItem(m, b, DM, DL)
	a = m.M
	DN = ajC
lG:
	DO = 0
	if DO <= DN {
		goto lH
	}
	R = 0
	S = DO
	T = b
	U = 267
	goto h
lD:
	ajz = m.Env.PyObject_SetItem(m, b, DF, fx)
	a = m.M
	DG = ajz
	goto lE
lF:
	ajD = m.Env.PyObject_SetItem(m, b, DM, DL)
	a = m.M
	DN = ajD
	goto lG
lH:
	DP = 0
	fy = m.Env.PySet_New(m, DP)
	a = m.M
	if fy == 0 {
		R = 0
		S = DP
		T = b
		U = 271
		goto h
	}
	DQ = 0
	ajE = m.G1
	ajF = *(*int32)(unsafe.Add(a, uint32(ajE)+uint32(_consts[164])))
	ajG = m.Env.PySet_Add(m, fy, ajF)
	a = m.M
	if ajG < DQ {
		aaa = DQ
		goto fh
	}
	ajH = *(*int32)(unsafe.Add(a, uint32(e)))
	ajI = m.G16
	ajJ = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(ajJ)+uint32(_consts[160])))
	if ajH != ajI {
		goto lI
	}
	ajK = m.Env.PyDict_SetItem(m, b, DR, fy)
	a = m.M
	DS = ajK
lJ:
	DT = 0
	if DS < DT {
		aaa = DT
		goto fh
	}
	DU = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < DU {
		goto gx
	}
	DV = DU + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = DV
	if DV != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
gx:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE != 0 {
		goto lK
	}
	DW = 0
	R = DW
	S = DW
	T = b
	U = 273
	goto h
lI:
	ajL = m.Env.PyObject_SetItem(m, b, DR, fy)
	a = m.M
	DS = ajL
	goto lJ
lK:
	DX = 0
	DY = m.G1
	ajM = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[165])))
	ajN = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[166])))
	ajO = m.Env.PyDict_SetItem(m, aE, ajM, ajN)
	a = m.M
	if ajO < DX {
		o3 = DX
		goto K
	}
	DZ = 0
	D0 = m.G1
	ajP = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[167])))
	ajQ = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[168])))
	ajR = m.Env.PyDict_SetItem(m, aE, ajP, ajQ)
	a = m.M
	if ajR < DZ {
		o3 = DZ
		goto K
	}
	D1 = 0
	D2 = m.G1
	ajS = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[169])))
	ajT = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[170])))
	ajU = m.Env.PyDict_SetItem(m, aE, ajS, ajT)
	a = m.M
	if ajU < D1 {
		o3 = D1
		goto K
	}
	D3 = 0
	D4 = m.G1
	ajV = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[140])))
	ajW = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[171])))
	ajX = m.Env.PyDict_SetItem(m, aE, ajV, ajW)
	a = m.M
	if ajX < D3 {
		o3 = D3
		goto K
	}
	pQ = 0
	ja = m.G1
	ajY = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[172])))
	ajZ = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[113])))
	aj0 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[1])))
	aj1 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[173])))
	ao = Fn8730(m, ja+893968, pQ, ajY, pQ, ajZ, aj0, aj1)
	a = m.M
	if ao == pQ {
		o3 = pQ
		goto K
	}
	aj2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	r4 = 0
	aj3 = m.G1
	aj4 = *(*int32)(unsafe.Add(a, uint32(aj3)+uint32(_consts[174])))
	D5 = m.Env.PyObject_CallObject(m, aj4, r4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+56)) = D5
	if D5 == 0 {
		r5 = ao
		r6 = b
		r7 = 273
		r8 = r4
		r9 = aE
		goto e9
	}
	aj5 = m.G1
	aj6 = *(*int32)(unsafe.Add(a, uint32(aj5)+uint32(_consts[117])))
	D6 = Fn8723(m, aj6)
	a = m.M
	if D6 != 0 {
		goto k6
	}
	r5 = ao
	r6 = b
	r7 = 276
	r8 = r4
	r9 = aE
	goto e9
k7:
	akd = m.Env.PyObject_SetItem(m, b, D8, ao)
	a = m.M
	D9 = akd
	goto k8
k9:
	Eb = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < Eb {
		goto gy
	}
	Ec = Eb + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Ec
	if Ec != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
gy:
	sa = 317
	fz = m.Env.PyDict_New(m)
	a = m.M
	if fz == 0 {
		aI = sa
		goto q
	}
	Ed = m.G1
	ake = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[140])))
	akf = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[175])))
	akg = m.Env.PyDict_SetItem(m, fz, ake, akf)
	a = m.M
	if akg < 0 {
		goto fi
	}
	jc = m.G1
	sb = 0
	akh = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[176])))
	aki = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[113])))
	akj = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[1])))
	akk = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[177])))
	gt = Fn8730(m, jc+893984, sb, akh, sb, aki, akj, akk)
	a = m.M
	if gt == sb {
		goto fi
	}
	akl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gt)+76)) = fz
	jd = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < jd {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = jd + 1
	if jd == 1073741823 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = jd
	if jd != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	akm = m.G1
	akn = *(*int32)(unsafe.Add(a, uint32(akm)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gt
	gu = Fn8729(m, akn, c+52, -2147483647)
	a = m.M
	Ee = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < Ee {
		goto gz
	}
	Ef = Ee + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = Ef
	if Ef != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
gz:
	if gu == 0 {
		af = b
		ag = sa
		goto l
	}
	ako = *(*int32)(unsafe.Add(a, uint32(e)))
	akp = m.G16
	akq = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(akq)+uint32(_consts[62])))
	if ako != akp {
		goto lL
	}
	akr = m.Env.PyDict_SetItem(m, b, Eg, gu)
	a = m.M
	Eh = akr
lM:
	Ei = 0
	if Ei <= Eh {
		goto lN
	}
	C = 0
	D = gu
	E = b
	F = 317
	G = Ei
	goto e
lL:
	aks = m.Env.PyObject_SetItem(m, b, Eg, gu)
	a = m.M
	Eh = aks
	goto lM
lN:
	Ej = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < Ej {
		goto gA
	}
	Ek = Ej + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = Ek
	if Ek != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
gA:
	fA = m.Env.PyDict_New(m)
	a = m.M
	if fA != 0 {
		goto lO
	}
	Eq = 0
lP:
	R = 0
	S = Eq
	T = b
	U = 321
	goto h
lQ:
	akD = *(*int32)(unsafe.Add(a, uint32(e)))
	akE = m.G16
	akF = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(akF)+uint32(_consts[179])))
	if akD != akE {
		goto lR
	}
	akG = m.Env.PyDict_SetItem(m, b, Er, gw)
	a = m.M
	Es = akG
lS:
	Et = 0
	if Et <= Es {
		goto lT
	}
	C = 0
	D = gw
	E = b
	F = 321
	G = Et
	goto e
lO:
	El = 0
	Em = m.G1
	akt = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[140])))
	aku = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[104])))
	akv = m.Env.PyDict_SetItem(m, fA, akt, aku)
	a = m.M
	if akv < El {
		Z8 = El
		goto fj
	}
	pR = 0
	je = m.G1
	akw = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[180])))
	akx = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[113])))
	aky = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[1])))
	akz = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[181])))
	gv = Fn8730(m, je+894000, pR, akw, pR, akx, aky, akz)
	a = m.M
	if gv == pR {
		Z8 = pR
		goto fj
	}
	akA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gv)+76)) = fA
	jf = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < jf {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = jf + 1
	if jf == 1073741823 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = jf
	if jf != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
aL:
	En = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = En
	akB = m.G1
	akC = *(*int32)(unsafe.Add(a, uint32(akB)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gv
	gw = Fn8729(m, akC, c+52, -2147483647)
	a = m.M
	Eo = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < Eo {
		goto gB
	}
	Ep = Eo + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = Ep
	if Ep != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
gB:
	if gw != 0 {
		goto lQ
	}
	Eq = En
	goto lP
lR:
	akH = m.Env.PyObject_SetItem(m, b, Er, gw)
	a = m.M
	Es = akH
	goto lS
lT:
	Eu = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < Eu {
		goto gC
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = Ev
	if Ev != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
gC:
	cm = m.Env.PyDict_New(m)
	a = m.M
	if cm == 0 {
		Ew = 0
		R = Ew
		S = Ew
		T = b
		U = 328
		goto h
	}
	Ex = 0
	Ey = m.G1
	akI = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[140])))
	akJ = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[182])))
	akK = m.Env.PyDict_SetItem(m, cm, akI, akJ)
	a = m.M
	if !(Ex <= akK) {
		C = 0
		D = cm
		E = b
		F = 328
		G = Ex
		goto e
	}
	sc = 0
	jg = m.G1
	akL = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[183])))
	akM = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[113])))
	akN = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[1])))
	akO = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[184])))
	cn = Fn8730(m, jg+894016, sc, akL, sc, akM, akN, akO)
	a = m.M
	if cn == 0 {
		y = cm
		z = b
		A = 328
		B = sc
		goto d
	}
	akP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cn)+76)) = cm
	jh = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jh {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = jh + 1
	if jh == 1073741823 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = jh
	if jh != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
aM:
	akQ = *(*int32)(unsafe.Add(a, uint32(e)))
	akR = m.G16
	akS = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(akS)+uint32(_consts[185])))
	if akQ != akR {
		goto lU
	}
	akT = m.Env.PyDict_SetItem(m, b, Ez, cn)
	a = m.M
	EA = akT
lV:
	EB = 0
	if EB <= EA {
		goto lW
	}
	aV = EB
	aW = cn
	aX = 328
	goto t
lU:
	akU = m.Env.PyObject_SetItem(m, b, Ez, cn)
	a = m.M
	EA = akU
	goto lV
lW:
	EC = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < EC {
		goto gD
	}
	ED = EC + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = ED
	if ED != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
gD:
	sd = 354
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		aI = sd
		goto q
	}
	EE = m.G1
	akV = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[186])))
	akW = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[187])))
	akX = m.Env.PyDict_SetItem(m, bm, akV, akW)
	a = m.M
	if akX < 0 {
		goto fl
	}
	EF = m.G1
	akY = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[140])))
	akZ = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[188])))
	ak0 = m.Env.PyDict_SetItem(m, bm, akY, akZ)
	a = m.M
	if ak0 < 0 {
		goto fl
	}
	ji = m.G1
	EG = 0
	ak1 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[189])))
	ak2 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[113])))
	ak3 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[1])))
	ak4 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[190])))
	co = Fn8730(m, ji+894032, EG, ak1, EG, ak2, ak3, ak4)
	a = m.M
	if co == 0 {
		jj = 0
		f = d
		g = c
		h = jj
		i = jj
		j = jj
		k = jj
		l = b
		n = bm
		o = jj
		p = sd
		goto a
	}
	ak5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+76)) = bm
	jk = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jk {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = jk + 1
	if jk == 1073741823 {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = jk
	if jk != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
aN:
	ak6 = *(*int32)(unsafe.Add(a, uint32(e)))
	ak7 = m.G16
	ak8 = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(ak8)+uint32(_consts[191])))
	if ak6 != ak7 {
		goto lX
	}
	ak9 = m.Env.PyDict_SetItem(m, b, EH, co)
	a = m.M
	EI = ak9
lY:
	EJ = 0
	if EJ <= EI {
		goto lZ
	}
	C = 0
	D = co
	E = b
	F = 354
	G = EJ
	goto e
lX:
	ala = m.Env.PyObject_SetItem(m, b, EH, co)
	a = m.M
	EI = ala
	goto lY
lZ:
	EK = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < EK {
		goto gE
	}
	EL = EK + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = EL
	if EL != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
gE:
	a0 = m.Env.PyDict_New(m)
	a = m.M
	if a0 == 0 {
		EM = 0
		R = EM
		S = EM
		T = b
		U = 403
		goto h
	}
	EN = 0
	EO = m.G1
	alb = *(*int32)(unsafe.Add(a, uint32(EO)+uint32(_consts[152])))
	alc = *(*int32)(unsafe.Add(a, uint32(EO)+uint32(_consts[47])))
	ald = m.Env.PyDict_SetItem(m, a0, alb, alc)
	a = m.M
	if ald < EN {
		vn = EN
		goto ax
	}
	EP = 0
	EQ = m.G1
	ale = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[179])))
	alf = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[104])))
	alg = m.Env.PyDict_SetItem(m, a0, ale, alf)
	a = m.M
	if alg < EP {
		vn = EP
		goto ax
	}
	ER = 0
	ES = m.G1
	alh = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[140])))
	ali = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[102])))
	alj = m.Env.PyDict_SetItem(m, a0, alh, ali)
	a = m.M
	if alj < ER {
		vn = ER
		goto ax
	}
	se = 0
	jl = m.G1
	alk = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[192])))
	all = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[113])))
	alm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[1])))
	aln = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[193])))
	bn = Fn8730(m, jl+894048, se, alk, se, all, alm, aln)
	a = m.M
	if bn == 0 {
		y = a0
		z = b
		A = 403
		B = se
		goto d
	}
	alo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	alp = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(alp)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(bn)+64)) = sf
	ET = *(*int32)(unsafe.Add(a, uint32(sf)))
	if 1073741823 < ET {
		goto l0
	}
	*(*int32)(unsafe.Add(a, uint32(sf))) = ET + 1
l0:
	*(*int32)(unsafe.Add(a, uint32(bn)+76)) = a0
	jm = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < jm {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = jm + 1
	if jm == 1073741823 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = jm
	if jm != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
aO:
	alq = *(*int32)(unsafe.Add(a, uint32(e)))
	alr = m.G16
	als = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(als)+uint32(_consts[195])))
	if alq != alr {
		goto l1
	}
	alt = m.Env.PyDict_SetItem(m, b, EU, bn)
	a = m.M
	EV = alt
l2:
	EW = 0
	if EW <= EV {
		goto l3
	}
	aV = EW
	aW = bn
	aX = 403
	goto t
l1:
	alu = m.Env.PyObject_SetItem(m, b, EU, bn)
	a = m.M
	EV = alu
	goto l2
l3:
	EX = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < EX {
		goto gF
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = EY
	if EY != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
gF:
	sg = 452
	bo = m.Env.PyDict_New(m)
	a = m.M
	if bo == 0 {
		aI = sg
		goto q
	}
	EZ = m.G1
	alv = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[152])))
	alw = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[85])))
	alx = m.Env.PyDict_SetItem(m, bo, alv, alw)
	a = m.M
	if alx < 0 {
		goto fm
	}
	E0 = m.G1
	aly = *(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[140])))
	alz = *(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[102])))
	alA = m.Env.PyDict_SetItem(m, bo, aly, alz)
	a = m.M
	if alA < 0 {
		goto fm
	}
	jn = m.G1
	E1 = 0
	alB = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[196])))
	alC = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[113])))
	alD = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[1])))
	alE = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[197])))
	cp = Fn8730(m, jn+894064, E1, alB, E1, alC, alD, alE)
	a = m.M
	if cp == 0 {
		jo = 0
		f = d
		g = c
		h = jo
		i = jo
		j = jo
		k = jo
		l = b
		n = bo
		o = jo
		p = sg
		goto a
	}
	alF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+76)) = bo
	jp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jp {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = jp + 1
	if jp == 1073741823 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = jp
	if jp != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
aP:
	alG = *(*int32)(unsafe.Add(a, uint32(e)))
	alH = m.G16
	alI = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(alI)+uint32(_consts[198])))
	if alG != alH {
		goto l4
	}
	alJ = m.Env.PyDict_SetItem(m, b, E2, cp)
	a = m.M
	E3 = alJ
l5:
	E4 = 0
	if E4 <= E3 {
		goto l6
	}
	C = 0
	D = cp
	E = b
	F = 452
	G = E4
	goto e
l4:
	alK = m.Env.PyObject_SetItem(m, b, E2, cp)
	a = m.M
	E3 = alK
	goto l5
l6:
	E5 = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < E5 {
		goto gG
	}
	E6 = E5 + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = E6
	if E6 != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
gG:
	a1 = m.Env.PyDict_New(m)
	a = m.M
	if a1 == 0 {
		E7 = 0
		R = E7
		S = E7
		T = b
		U = 593
		goto h
	}
	E8 = 0
	E9 = m.G1
	alL = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[199])))
	alM = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[102])))
	alN = m.Env.PyDict_SetItem(m, a1, alL, alM)
	a = m.M
	if alN < E8 {
		vm = E8
		goto ay
	}
	Fa = 0
	Fb = m.G1
	alO = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[200])))
	alP = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[201])))
	alQ = m.Env.PyDict_SetItem(m, a1, alO, alP)
	a = m.M
	if alQ < Fa {
		vm = Fa
		goto ay
	}
	Fc = 0
	Fd = m.G1
	alR = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[140])))
	alS = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[102])))
	alT = m.Env.PyDict_SetItem(m, a1, alR, alS)
	a = m.M
	if alT < Fc {
		vm = Fc
		goto ay
	}
	sh = 0
	jq = m.G1
	alU = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[202])))
	alV = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[113])))
	alW = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[1])))
	alX = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[203])))
	bp = Fn8730(m, jq+894080, sh, alU, sh, alV, alW, alX)
	a = m.M
	if bp == 0 {
		y = a1
		z = b
		A = 593
		B = sh
		goto d
	}
	alY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	alZ = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(alZ)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(bp)+64)) = si
	Fe = *(*int32)(unsafe.Add(a, uint32(si)))
	if 1073741823 < Fe {
		goto l7
	}
	*(*int32)(unsafe.Add(a, uint32(si))) = Fe + 1
l7:
	*(*int32)(unsafe.Add(a, uint32(bp)+76)) = a1
	jr = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < jr {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = jr + 1
	if jr == 1073741823 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = jr
	if jr != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aQ:
	al0 = *(*int32)(unsafe.Add(a, uint32(e)))
	al1 = m.G16
	al2 = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(al2)+uint32(_consts[205])))
	if al0 != al1 {
		goto l8
	}
	al3 = m.Env.PyDict_SetItem(m, b, Ff, bp)
	a = m.M
	Fg = al3
l9:
	Fh = 0
	if Fh <= Fg {
		goto ma
	}
	aV = Fh
	aW = bp
	aX = 593
	goto t
l8:
	al4 = m.Env.PyObject_SetItem(m, b, Ff, bp)
	a = m.M
	Fg = al4
	goto l9
ma:
	Fi = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < Fi {
		goto gH
	}
	Fj = Fi + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = Fj
	if Fj != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
gH:
	sj = 607
	a2 = m.Env.PyDict_New(m)
	a = m.M
	if a2 == 0 {
		aI = sj
		goto q
	}
	Fk = m.G1
	al5 = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[199])))
	al6 = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[101])))
	al7 = m.Env.PyDict_SetItem(m, a2, al5, al6)
	a = m.M
	if al7 < 0 {
		goto az
	}
	Fl = m.G1
	al8 = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[200])))
	al9 = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[201])))
	ama = m.Env.PyDict_SetItem(m, a2, al8, al9)
	a = m.M
	if ama < 0 {
		goto az
	}
	Fm = m.G1
	amb = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[140])))
	amc = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[101])))
	amd = m.Env.PyDict_SetItem(m, a2, amb, amc)
	a = m.M
	if amd < 0 {
		goto az
	}
	js = m.G1
	Fn = 0
	ame = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[206])))
	amf = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[113])))
	amg = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[1])))
	amh = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[207])))
	bq = Fn8730(m, js+894096, Fn, ame, Fn, amf, amg, amh)
	a = m.M
	if bq == 0 {
		jt = 0
		f = d
		g = c
		h = jt
		i = jt
		j = jt
		k = jt
		l = b
		n = a2
		o = jt
		p = sj
		goto a
	}
	ami = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	amj = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(amj)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(bq)+64)) = sk
	Fo = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < Fo {
		goto mb
	}
	*(*int32)(unsafe.Add(a, uint32(sk))) = Fo + 1
mb:
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = a2
	ju = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ju {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ju + 1
	if ju == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = ju
	if ju != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aR:
	amk = *(*int32)(unsafe.Add(a, uint32(e)))
	aml = m.G16
	amm = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(amm)+uint32(_consts[208])))
	if amk != aml {
		goto mc
	}
	amn = m.Env.PyDict_SetItem(m, b, Fp, bq)
	a = m.M
	Fq = amn
md:
	Fr = 0
	if Fr <= Fq {
		goto me
	}
	C = 0
	D = bq
	E = b
	F = 607
	G = Fr
	goto e
mc:
	amo = m.Env.PyObject_SetItem(m, b, Fp, bq)
	a = m.M
	Fq = amo
	goto md
me:
	Fs = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < Fs {
		goto gI
	}
	Ft = Fs + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = Ft
	if Ft != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
gI:
	br = m.Env.PyDict_New(m)
	a = m.M
	if br == 0 {
		Fu = 0
		R = Fu
		S = Fu
		T = b
		U = 625
		goto h
	}
	Fv = 0
	Fw = m.G1
	amp = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[152])))
	amq = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[209])))
	amr = m.Env.PyDict_SetItem(m, br, amp, amq)
	a = m.M
	if amr < Fv {
		Z0 = Fv
		goto fn
	}
	Fx = 0
	Fy = m.G1
	ams = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[140])))
	amt = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[102])))
	amu = m.Env.PyDict_SetItem(m, br, ams, amt)
	a = m.M
	if amu < Fx {
		Z0 = Fx
		goto fn
	}
	sl = 0
	jv = m.G1
	amv = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[210])))
	amw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[113])))
	amx = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	amy = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[211])))
	cq = Fn8730(m, jv+894112, sl, amv, sl, amw, amx, amy)
	a = m.M
	if cq == 0 {
		y = br
		z = b
		A = 625
		B = sl
		goto d
	}
	amz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+76)) = br
	jw = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < jw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = jw + 1
	if jw == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = jw
	if jw != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
aS:
	amA = *(*int32)(unsafe.Add(a, uint32(e)))
	amB = m.G16
	amC = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(amC)+uint32(_consts[212])))
	if amA != amB {
		goto mf
	}
	amD = m.Env.PyDict_SetItem(m, b, Fz, cq)
	a = m.M
	FA = amD
mg:
	FB = 0
	if FB <= FA {
		goto mh
	}
	aV = FB
	aW = cq
	aX = 625
	goto t
mf:
	amE = m.Env.PyObject_SetItem(m, b, Fz, cq)
	a = m.M
	FA = amE
	goto mg
mh:
	FC = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < FC {
		goto gJ
	}
	FD = FC + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = FD
	if FD != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
gJ:
	sm = 630
	bs = m.Env.PyDict_New(m)
	a = m.M
	if bs == 0 {
		aI = sm
		goto q
	}
	FE = m.G1
	amF = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[152])))
	amG = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[213])))
	amH = m.Env.PyDict_SetItem(m, bs, amF, amG)
	a = m.M
	if amH < 0 {
		goto fo
	}
	FF = m.G1
	amI = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[140])))
	amJ = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[102])))
	amK = m.Env.PyDict_SetItem(m, bs, amI, amJ)
	a = m.M
	if amK < 0 {
		goto fo
	}
	jx = m.G1
	FG = 0
	amL = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[214])))
	amM = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[113])))
	amN = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[1])))
	amO = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[215])))
	cr = Fn8730(m, jx+894128, FG, amL, FG, amM, amN, amO)
	a = m.M
	if cr == 0 {
		jy = 0
		f = d
		g = c
		h = jy
		i = jy
		j = jy
		k = jy
		l = b
		n = bs
		o = jy
		p = sm
		goto a
	}
	amP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cr)+76)) = bs
	jz = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jz {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = jz + 1
	if jz == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bs))) = jz
	if jz != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aT:
	amQ = *(*int32)(unsafe.Add(a, uint32(e)))
	amR = m.G16
	amS = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(amS)+uint32(_consts[216])))
	if amQ != amR {
		goto mi
	}
	amT = m.Env.PyDict_SetItem(m, b, FH, cr)
	a = m.M
	FI = amT
mj:
	FJ = 0
	if FJ <= FI {
		goto mk
	}
	C = 0
	D = cr
	E = b
	F = 630
	G = FJ
	goto e
mi:
	amU = m.Env.PyObject_SetItem(m, b, FH, cr)
	a = m.M
	FI = amU
	goto mj
mk:
	FK = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < FK {
		goto gK
	}
	FL = FK + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = FL
	if FL != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
gK:
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == 0 {
		FM = 0
		R = FM
		S = FM
		T = b
		U = 641
		goto h
	}
	FN = 0
	FO = m.G1
	amV = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[152])))
	amW = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[217])))
	amX = m.Env.PyDict_SetItem(m, bt, amV, amW)
	a = m.M
	if amX < FN {
		ZZ = FN
		goto fp
	}
	FP = 0
	FQ = m.G1
	amY = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[140])))
	amZ = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[102])))
	am0 = m.Env.PyDict_SetItem(m, bt, amY, amZ)
	a = m.M
	if am0 < FP {
		ZZ = FP
		goto fp
	}
	sn = 0
	jA = m.G1
	am1 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[218])))
	am2 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[113])))
	am3 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[1])))
	am4 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[219])))
	cs = Fn8730(m, jA+894144, sn, am1, sn, am2, am3, am4)
	a = m.M
	if cs == 0 {
		y = bt
		z = b
		A = 641
		B = sn
		goto d
	}
	am5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+76)) = bt
	jB = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jB {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = jB + 1
	if jB == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = jB
	if jB != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aU:
	am6 = *(*int32)(unsafe.Add(a, uint32(e)))
	am7 = m.G16
	am8 = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(am8)+uint32(_consts[220])))
	if am6 != am7 {
		goto ml
	}
	am9 = m.Env.PyDict_SetItem(m, b, FR, cs)
	a = m.M
	FS = am9
mm:
	FT = 0
	if FT <= FS {
		goto mn
	}
	aV = FT
	aW = cs
	aX = 641
	goto t
ml:
	ana = m.Env.PyObject_SetItem(m, b, FR, cs)
	a = m.M
	FS = ana
	goto mm
mn:
	FU = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < FU {
		goto gL
	}
	FV = FU + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = FV
	if FV != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
gL:
	so = 652
	bu = m.Env.PyDict_New(m)
	a = m.M
	if bu == 0 {
		aI = so
		goto q
	}
	FW = m.G1
	anb = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[152])))
	anc = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[221])))
	and = m.Env.PyDict_SetItem(m, bu, anb, anc)
	a = m.M
	if and < 0 {
		goto fq
	}
	FX = m.G1
	ane = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[140])))
	anf = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[102])))
	ang = m.Env.PyDict_SetItem(m, bu, ane, anf)
	a = m.M
	if ang < 0 {
		goto fq
	}
	jC = m.G1
	FY = 0
	anh = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[222])))
	ani = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[113])))
	anj = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[1])))
	ank = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[223])))
	ct = Fn8730(m, jC+894160, FY, anh, FY, ani, anj, ank)
	a = m.M
	if ct == 0 {
		jD = 0
		f = d
		g = c
		h = jD
		i = jD
		j = jD
		k = jD
		l = b
		n = bu
		o = jD
		p = so
		goto a
	}
	anl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ct)+76)) = bu
	jE = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jE {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = jE + 1
	if jE == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = jE
	if jE != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
aV:
	anm = *(*int32)(unsafe.Add(a, uint32(e)))
	ann = m.G16
	ano = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(ano)+uint32(_consts[224])))
	if anm != ann {
		goto mo
	}
	anp = m.Env.PyDict_SetItem(m, b, FZ, ct)
	a = m.M
	F0 = anp
mp:
	F1 = 0
	if F1 <= F0 {
		goto mq
	}
	C = 0
	D = ct
	E = b
	F = 652
	G = F1
	goto e
mo:
	anq = m.Env.PyObject_SetItem(m, b, FZ, ct)
	a = m.M
	F0 = anq
	goto mp
mq:
	F2 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < F2 {
		goto gM
	}
	F3 = F2 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = F3
	if F3 != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
gM:
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv == 0 {
		F4 = 0
		R = F4
		S = F4
		T = b
		U = 663
		goto h
	}
	F5 = 0
	F6 = m.G1
	anr = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[152])))
	ans = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[225])))
	ant = m.Env.PyDict_SetItem(m, bv, anr, ans)
	a = m.M
	if ant < F5 {
		ZY = F5
		goto fr
	}
	F7 = 0
	F8 = m.G1
	anu = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[140])))
	anv = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[102])))
	anw = m.Env.PyDict_SetItem(m, bv, anu, anv)
	a = m.M
	if anw < F7 {
		ZY = F7
		goto fr
	}
	sp = 0
	jF = m.G1
	anx = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[226])))
	anz = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[113])))
	anA = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1])))
	anB = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[227])))
	cu = Fn8730(m, jF+894176, sp, anx, sp, anz, anA, anB)
	a = m.M
	if cu == 0 {
		y = bv
		z = b
		A = 663
		B = sp
		goto d
	}
	anC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cu)+76)) = bv
	jG = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < jG {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = jG + 1
	if jG == 1073741823 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = jG
	if jG != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
aW:
	anD = *(*int32)(unsafe.Add(a, uint32(e)))
	anE = m.G16
	anF = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(anF)+uint32(_consts[228])))
	if anD != anE {
		goto mr
	}
	anG = m.Env.PyDict_SetItem(m, b, F9, cu)
	a = m.M
	Ga = anG
ms:
	Gb = 0
	if Gb <= Ga {
		goto mt
	}
	aV = Gb
	aW = cu
	aX = 663
	goto t
mr:
	anH = m.Env.PyObject_SetItem(m, b, F9, cu)
	a = m.M
	Ga = anH
	goto ms
mt:
	Gc = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < Gc {
		goto gN
	}
	Gd = Gc + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = Gd
	if Gd != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
gN:
	sq = 677
	bw = m.Env.PyDict_New(m)
	a = m.M
	if bw == 0 {
		aI = sq
		goto q
	}
	Ge = m.G1
	anI = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[152])))
	anJ = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[229])))
	anK = m.Env.PyDict_SetItem(m, bw, anI, anJ)
	a = m.M
	if anK < 0 {
		goto fs
	}
	Gf = m.G1
	anL = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[140])))
	anM = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[102])))
	anN = m.Env.PyDict_SetItem(m, bw, anL, anM)
	a = m.M
	if anN < 0 {
		goto fs
	}
	jH = m.G1
	Gg = 0
	anO = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[230])))
	anP = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[113])))
	anQ = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[1])))
	anR = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[231])))
	cv = Fn8730(m, jH+894192, Gg, anO, Gg, anP, anQ, anR)
	a = m.M
	if cv == 0 {
		jI = 0
		f = d
		g = c
		h = jI
		i = jI
		j = jI
		k = jI
		l = b
		n = bw
		o = jI
		p = sq
		goto a
	}
	anS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+76)) = bw
	jJ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < jJ {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = jJ + 1
	if jJ == 1073741823 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = jJ
	if jJ != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
aX:
	anT = *(*int32)(unsafe.Add(a, uint32(e)))
	anU = m.G16
	anV = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(anV)+uint32(_consts[232])))
	if anT != anU {
		goto mu
	}
	anW = m.Env.PyDict_SetItem(m, b, Gh, cv)
	a = m.M
	Gi = anW
mv:
	Gj = 0
	if Gj <= Gi {
		goto mw
	}
	C = 0
	D = cv
	E = b
	F = 677
	G = Gj
	goto e
mu:
	anX = m.Env.PyObject_SetItem(m, b, Gh, cv)
	a = m.M
	Gi = anX
	goto mv
mw:
	Gk = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < Gk {
		goto gO
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = Gl
	if Gl != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
gO:
	bx = m.Env.PyDict_New(m)
	a = m.M
	if bx == 0 {
		Gm = 0
		R = Gm
		S = Gm
		T = b
		U = 691
		goto h
	}
	Gn = 0
	Go = m.G1
	anY = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[152])))
	anZ = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[233])))
	an0 = m.Env.PyDict_SetItem(m, bx, anY, anZ)
	a = m.M
	if an0 < Gn {
		ZX = Gn
		goto ft
	}
	Gp = 0
	Gq = m.G1
	an1 = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[140])))
	an2 = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[102])))
	an3 = m.Env.PyDict_SetItem(m, bx, an1, an2)
	a = m.M
	if an3 < Gp {
		ZX = Gp
		goto ft
	}
	sr = 0
	jK = m.G1
	an4 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[234])))
	an5 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[113])))
	an6 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[1])))
	an7 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[235])))
	cw = Fn8730(m, jK+894208, sr, an4, sr, an5, an6, an7)
	a = m.M
	if cw == 0 {
		y = bx
		z = b
		A = 691
		B = sr
		goto d
	}
	an8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cw)+76)) = bx
	jL = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < jL {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = jL + 1
	if jL == 1073741823 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = jL
	if jL != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
aY:
	an9 = *(*int32)(unsafe.Add(a, uint32(e)))
	aoa = m.G16
	aob = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(aob)+uint32(_consts[236])))
	if an9 != aoa {
		goto mx
	}
	aoc = m.Env.PyDict_SetItem(m, b, Gr, cw)
	a = m.M
	Gs = aoc
my:
	Gt = 0
	if Gt <= Gs {
		goto mz
	}
	aV = Gt
	aW = cw
	aX = 691
	goto t
mx:
	aod = m.Env.PyObject_SetItem(m, b, Gr, cw)
	a = m.M
	Gs = aod
	goto my
mz:
	Gu = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < Gu {
		goto gP
	}
	Gv = Gu + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = Gv
	if Gv != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
gP:
	ss = 722
	by = m.Env.PyDict_New(m)
	a = m.M
	if by == 0 {
		aI = ss
		goto q
	}
	Gw = m.G1
	aoe = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[152])))
	aof = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[237])))
	aog = m.Env.PyDict_SetItem(m, by, aoe, aof)
	a = m.M
	if aog < 0 {
		goto fu
	}
	Gx = m.G1
	aoh = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[140])))
	aoi = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[102])))
	aoj = m.Env.PyDict_SetItem(m, by, aoh, aoi)
	a = m.M
	if aoj < 0 {
		goto fu
	}
	jM = m.G1
	Gy = 0
	aok = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[238])))
	aol = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[113])))
	aom = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[1])))
	aon = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[239])))
	cx = Fn8730(m, jM+894224, Gy, aok, Gy, aol, aom, aon)
	a = m.M
	if cx == 0 {
		jN = 0
		f = d
		g = c
		h = jN
		i = jN
		j = jN
		k = jN
		l = b
		n = by
		o = jN
		p = ss
		goto a
	}
	aoo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cx)+76)) = by
	jO = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < jO {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = jO + 1
	if jO == 1073741823 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = jO
	if jO != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
aZ:
	aop = *(*int32)(unsafe.Add(a, uint32(e)))
	aoq = m.G16
	aor = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(aor)+uint32(_consts[240])))
	if aop != aoq {
		goto mA
	}
	aos = m.Env.PyDict_SetItem(m, b, Gz, cx)
	a = m.M
	GA = aos
mB:
	GB = 0
	if GB <= GA {
		goto mC
	}
	C = 0
	D = cx
	E = b
	F = 722
	G = GB
	goto e
mA:
	aot = m.Env.PyObject_SetItem(m, b, Gz, cx)
	a = m.M
	GA = aot
	goto mB
mC:
	GC = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < GC {
		goto gQ
	}
	GD = GC + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = GD
	if GD != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
gQ:
	bz = m.Env.PyDict_New(m)
	a = m.M
	if bz == 0 {
		GE = 0
		R = GE
		S = GE
		T = b
		U = 759
		goto h
	}
	GF = 0
	GG = m.G1
	aou = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[152])))
	aov = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[237])))
	aow = m.Env.PyDict_SetItem(m, bz, aou, aov)
	a = m.M
	if aow < GF {
		ZW = GF
		goto fv
	}
	GH = 0
	GI = m.G1
	aox = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[140])))
	aoy = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[201])))
	aoz = m.Env.PyDict_SetItem(m, bz, aox, aoy)
	a = m.M
	if aoz < GH {
		ZW = GH
		goto fv
	}
	st = 0
	jP = m.G1
	aoA = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[241])))
	aoB = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[113])))
	aoC = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[1])))
	aoD = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[242])))
	cy = Fn8730(m, jP+894240, st, aoA, st, aoB, aoC, aoD)
	a = m.M
	if cy == 0 {
		y = bz
		z = b
		A = 759
		B = st
		goto d
	}
	aoE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cy)+76)) = bz
	jQ = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < jQ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = jQ + 1
	if jQ == 1073741823 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = jQ
	if jQ != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
a0:
	aoF = *(*int32)(unsafe.Add(a, uint32(e)))
	aoG = m.G16
	aoH = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(aoH)+uint32(_consts[243])))
	if aoF != aoG {
		goto mD
	}
	aoI = m.Env.PyDict_SetItem(m, b, GJ, cy)
	a = m.M
	GK = aoI
mE:
	GL = 0
	if GL <= GK {
		goto mF
	}
	aV = GL
	aW = cy
	aX = 759
	goto t
mD:
	aoJ = m.Env.PyObject_SetItem(m, b, GJ, cy)
	a = m.M
	GK = aoJ
	goto mE
mF:
	GM = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < GM {
		goto gR
	}
	GN = GM + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = GN
	if GN != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
gR:
	su = 782
	bA = m.Env.PyDict_New(m)
	a = m.M
	if bA == 0 {
		aI = su
		goto q
	}
	GO = m.G1
	aoK = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[152])))
	aoL = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[237])))
	aoM = m.Env.PyDict_SetItem(m, bA, aoK, aoL)
	a = m.M
	if aoM < 0 {
		goto fw
	}
	GP = m.G1
	aoN = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[140])))
	aoO = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[168])))
	aoP = m.Env.PyDict_SetItem(m, bA, aoN, aoO)
	a = m.M
	if aoP < 0 {
		goto fw
	}
	jR = m.G1
	GQ = 0
	aoQ = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[244])))
	aoR = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[113])))
	aoS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[1])))
	aoT = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[245])))
	cz = Fn8730(m, jR+894256, GQ, aoQ, GQ, aoR, aoS, aoT)
	a = m.M
	if cz == 0 {
		jS = 0
		f = d
		g = c
		h = jS
		i = jS
		j = jS
		k = jS
		l = b
		n = bA
		o = jS
		p = su
		goto a
	}
	aoU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cz)+76)) = bA
	jT = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < jT {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = jT + 1
	if jT == 1073741823 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = jT
	if jT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
a1:
	aoV = *(*int32)(unsafe.Add(a, uint32(e)))
	aoW = m.G16
	aoX = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(aoX)+uint32(_consts[246])))
	if aoV != aoW {
		goto mG
	}
	aoY = m.Env.PyDict_SetItem(m, b, GR, cz)
	a = m.M
	GS = aoY
mH:
	GT = 0
	if GT <= GS {
		goto mI
	}
	C = 0
	D = cz
	E = b
	F = 782
	G = GT
	goto e
mG:
	aoZ = m.Env.PyObject_SetItem(m, b, GR, cz)
	a = m.M
	GS = aoZ
	goto mH
mI:
	GU = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < GU {
		goto gS
	}
	GV = GU + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = GV
	if GV != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
gS:
	bB = m.Env.PyDict_New(m)
	a = m.M
	if bB == 0 {
		GW = 0
		R = GW
		S = GW
		T = b
		U = 816
		goto h
	}
	GX = 0
	GY = m.G1
	ao0 = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[152])))
	ao1 = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[247])))
	ao2 = m.Env.PyDict_SetItem(m, bB, ao0, ao1)
	a = m.M
	if ao2 < GX {
		ZV = GX
		goto fx
	}
	GZ = 0
	G4 = m.G1
	ao3 = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[140])))
	ao4 = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[102])))
	ao5 = m.Env.PyDict_SetItem(m, bB, ao3, ao4)
	a = m.M
	if ao5 < GZ {
		ZV = GZ
		goto fx
	}
	sv = 0
	jU = m.G1
	ao6 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[248])))
	ao7 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[113])))
	ao8 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[1])))
	ao9 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[249])))
	cA = Fn8730(m, jU+894272, sv, ao6, sv, ao7, ao8, ao9)
	a = m.M
	if cA == 0 {
		y = bB
		z = b
		A = 816
		B = sv
		goto d
	}
	apa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+76)) = bB
	jV = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < jV {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = jV + 1
	if jV == 1073741823 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = jV
	if jV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
a2:
	apb = *(*int32)(unsafe.Add(a, uint32(e)))
	apc = m.G16
	apd = m.G1
	G9 = *(*int32)(unsafe.Add(a, uint32(apd)+uint32(_consts[250])))
	if apb != apc {
		goto mJ
	}
	ape = m.Env.PyDict_SetItem(m, b, G9, cA)
	a = m.M
	Ha = ape
mK:
	Hb = 0
	if Hb <= Ha {
		goto mL
	}
	aV = Hb
	aW = cA
	aX = 816
	goto t
mJ:
	apf = m.Env.PyObject_SetItem(m, b, G9, cA)
	a = m.M
	Ha = apf
	goto mK
mL:
	Hc = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < Hc {
		goto gT
	}
	Hd = Hc + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = Hd
	if Hd != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
gT:
	sw = 836
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		aI = sw
		goto q
	}
	He = m.G1
	apg = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[152])))
	aph = *(*int32)(unsafe.Add(a, uint32(He)+uint32(_consts[251])))
	api = m.Env.PyDict_SetItem(m, bC, apg, aph)
	a = m.M
	if api < 0 {
		goto fy
	}
	Hf = m.G1
	apj = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[140])))
	apk = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[102])))
	apl = m.Env.PyDict_SetItem(m, bC, apj, apk)
	a = m.M
	if apl < 0 {
		goto fy
	}
	jW = m.G1
	Hg = 0
	apm = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[252])))
	apn = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[113])))
	apo = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[1])))
	app = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[253])))
	cB = Fn8730(m, jW+894288, Hg, apm, Hg, apn, apo, app)
	a = m.M
	if cB == 0 {
		jX = 0
		f = d
		g = c
		h = jX
		i = jX
		j = jX
		k = jX
		l = b
		n = bC
		o = jX
		p = sw
		goto a
	}
	apq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cB)+76)) = bC
	jY = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < jY {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = jY + 1
	if jY == 1073741823 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = jY
	if jY != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
a3:
	apr = *(*int32)(unsafe.Add(a, uint32(e)))
	aps = m.G16
	apt = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(apt)+uint32(_consts[254])))
	if apr != aps {
		goto mM
	}
	apu = m.Env.PyDict_SetItem(m, b, Hh, cB)
	a = m.M
	Hi = apu
mN:
	Hj = 0
	if Hj <= Hi {
		goto mO
	}
	C = 0
	D = cB
	E = b
	F = 836
	G = Hj
	goto e
mM:
	apv = m.Env.PyObject_SetItem(m, b, Hh, cB)
	a = m.M
	Hi = apv
	goto mN
mO:
	Hk = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < Hk {
		goto gU
	}
	Hl = Hk + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = Hl
	if Hl != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
gU:
	bD = m.Env.PyDict_New(m)
	a = m.M
	if bD == 0 {
		Hm = 0
		R = Hm
		S = Hm
		T = b
		U = 849
		goto h
	}
	Hn = 0
	Ho = m.G1
	apw = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[152])))
	apx = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[255])))
	apy = m.Env.PyDict_SetItem(m, bD, apw, apx)
	a = m.M
	if apy < Hn {
		ZU = Hn
		goto fz
	}
	Hp = 0
	Hq = m.G1
	apz = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[140])))
	apA = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[102])))
	apB = m.Env.PyDict_SetItem(m, bD, apz, apA)
	a = m.M
	if apB < Hp {
		ZU = Hp
		goto fz
	}
	sx = 0
	jZ = m.G1
	apC = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[256])))
	apD = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[113])))
	apE = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[1])))
	apF = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[257])))
	cC = Fn8730(m, jZ+894304, sx, apC, sx, apD, apE, apF)
	a = m.M
	if cC == 0 {
		y = bD
		z = b
		A = 849
		B = sx
		goto d
	}
	apG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cC)+76)) = bD
	j0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < j0 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = j0 + 1
	if j0 == 1073741823 {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = j0
	if j0 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
a4:
	apH = *(*int32)(unsafe.Add(a, uint32(e)))
	apI = m.G16
	apJ = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(apJ)+uint32(_consts[258])))
	if apH != apI {
		goto mP
	}
	apK = m.Env.PyDict_SetItem(m, b, Hr, cC)
	a = m.M
	Hs = apK
mQ:
	Ht = 0
	if Ht <= Hs {
		goto mR
	}
	aV = Ht
	aW = cC
	aX = 849
	goto t
mP:
	apL = m.Env.PyObject_SetItem(m, b, Hr, cC)
	a = m.M
	Hs = apL
	goto mQ
mR:
	Hu = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < Hu {
		goto gV
	}
	Hv = Hu + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = Hv
	if Hv != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
gV:
	sy = 860
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		aI = sy
		goto q
	}
	Hw = m.G1
	apM = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[152])))
	apN = *(*int32)(unsafe.Add(a, uint32(Hw)+uint32(_consts[259])))
	apO = m.Env.PyDict_SetItem(m, bE, apM, apN)
	a = m.M
	if apO < 0 {
		goto fA
	}
	Hx = m.G1
	apP = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[140])))
	apQ = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[102])))
	apR = m.Env.PyDict_SetItem(m, bE, apP, apQ)
	a = m.M
	if apR < 0 {
		goto fA
	}
	j1 = m.G1
	Hy = 0
	apS = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[260])))
	apT = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[113])))
	apU = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[1])))
	apV = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[261])))
	cD = Fn8730(m, j1+894320, Hy, apS, Hy, apT, apU, apV)
	a = m.M
	if cD == 0 {
		j2 = 0
		f = d
		g = c
		h = j2
		i = j2
		j = j2
		k = j2
		l = b
		n = bE
		o = j2
		p = sy
		goto a
	}
	apW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+76)) = bE
	j3 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < j3 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = j3 + 1
	if j3 == 1073741823 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = j3
	if j3 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
a5:
	apX = *(*int32)(unsafe.Add(a, uint32(e)))
	apY = m.G16
	apZ = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(apZ)+uint32(_consts[262])))
	if apX != apY {
		goto mS
	}
	ap0 = m.Env.PyDict_SetItem(m, b, Hz, cD)
	a = m.M
	HA = ap0
mT:
	HB = 0
	if HB <= HA {
		goto mU
	}
	C = 0
	D = cD
	E = b
	F = 860
	G = HB
	goto e
mS:
	ap1 = m.Env.PyObject_SetItem(m, b, Hz, cD)
	a = m.M
	HA = ap1
	goto mT
mU:
	HC = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < HC {
		goto gW
	}
	HD = HC + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = HD
	if HD != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
gW:
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		HE = 0
		R = HE
		S = HE
		T = b
		U = 871
		goto h
	}
	HF = 0
	HG = m.G1
	ap2 = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[152])))
	ap3 = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[263])))
	ap4 = m.Env.PyDict_SetItem(m, bF, ap2, ap3)
	a = m.M
	if ap4 < HF {
		ZT = HF
		goto fB
	}
	HH = 0
	HI = m.G1
	ap5 = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[140])))
	ap6 = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[102])))
	ap7 = m.Env.PyDict_SetItem(m, bF, ap5, ap6)
	a = m.M
	if ap7 < HH {
		ZT = HH
		goto fB
	}
	sz = 0
	j4 = m.G1
	ap8 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[264])))
	ap9 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[113])))
	aqa = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[1])))
	aqb = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[265])))
	cE = Fn8730(m, j4+894336, sz, ap8, sz, ap9, aqa, aqb)
	a = m.M
	if cE == 0 {
		y = bF
		z = b
		A = 871
		B = sz
		goto d
	}
	aqc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cE)+76)) = bF
	j5 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < j5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = j5 + 1
	if j5 == 1073741823 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = j5
	if j5 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
a6:
	aqd = *(*int32)(unsafe.Add(a, uint32(e)))
	aqe = m.G16
	aqf = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(aqf)+uint32(_consts[266])))
	if aqd != aqe {
		goto mV
	}
	aqg = m.Env.PyDict_SetItem(m, b, HJ, cE)
	a = m.M
	HK = aqg
mW:
	HL = 0
	if HL <= HK {
		goto mX
	}
	aV = HL
	aW = cE
	aX = 871
	goto t
mV:
	aqh = m.Env.PyObject_SetItem(m, b, HJ, cE)
	a = m.M
	HK = aqh
	goto mW
mX:
	HM = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < HM {
		goto gX
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = HN
	if HN != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
gX:
	sA = 882
	bG = m.Env.PyDict_New(m)
	a = m.M
	if bG == 0 {
		aI = sA
		goto q
	}
	HO = m.G1
	aqi = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[152])))
	aqj = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[267])))
	aqk = m.Env.PyDict_SetItem(m, bG, aqi, aqj)
	a = m.M
	if aqk < 0 {
		goto fC
	}
	HP = m.G1
	aql = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[140])))
	aqm = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[102])))
	aqn = m.Env.PyDict_SetItem(m, bG, aql, aqm)
	a = m.M
	if aqn < 0 {
		goto fC
	}
	j6 = m.G1
	HQ = 0
	aqo = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[268])))
	aqp = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[113])))
	aqq = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	aqr = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[269])))
	cF = Fn8730(m, j6+894352, HQ, aqo, HQ, aqp, aqq, aqr)
	a = m.M
	if cF == 0 {
		j7 = 0
		f = d
		g = c
		h = j7
		i = j7
		j = j7
		k = j7
		l = b
		n = bG
		o = j7
		p = sA
		goto a
	}
	aqs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cF)+76)) = bG
	j8 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < j8 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = j8 + 1
	if j8 == 1073741823 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = j8
	if j8 != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
a7:
	aqt = *(*int32)(unsafe.Add(a, uint32(e)))
	aqu = m.G16
	aqv = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(aqv)+uint32(_consts[270])))
	if aqt != aqu {
		goto mY
	}
	aqw = m.Env.PyDict_SetItem(m, b, HR, cF)
	a = m.M
	HS = aqw
mZ:
	HT = 0
	if HT <= HS {
		goto m0
	}
	C = 0
	D = cF
	E = b
	F = 882
	G = HT
	goto e
mY:
	aqx = m.Env.PyObject_SetItem(m, b, HR, cF)
	a = m.M
	HS = aqx
	goto mZ
m0:
	HU = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < HU {
		goto gY
	}
	HV = HU + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = HV
	if HV != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
gY:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		HW = 0
		R = HW
		S = HW
		T = b
		U = 899
		goto h
	}
	HX = 0
	HY = m.G1
	aqy = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[271])))
	aqz = *(*int32)(unsafe.Add(a, uint32(HY)+uint32(_consts[168])))
	aqA = m.Env.PyDict_SetItem(m, a3, aqy, aqz)
	a = m.M
	if aqA < HX {
		vl = HX
		goto aA
	}
	HZ = 0
	H0 = m.G1
	aqB = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[272])))
	aqC = *(*int32)(unsafe.Add(a, uint32(H0)+uint32(_consts[273])))
	aqD = m.Env.PyDict_SetItem(m, a3, aqB, aqC)
	a = m.M
	if aqD < HZ {
		vl = HZ
		goto aA
	}
	H1 = 0
	H2 = m.G1
	aqE = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[140])))
	aqF = *(*int32)(unsafe.Add(a, uint32(H2)+uint32(_consts[102])))
	aqG = m.Env.PyDict_SetItem(m, a3, aqE, aqF)
	a = m.M
	if aqG < H1 {
		vl = H1
		goto aA
	}
	sB = 0
	j9 = m.G1
	aqH = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[274])))
	aqI = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[113])))
	aqJ = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[1])))
	aqK = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[275])))
	cG = Fn8730(m, j9+894368, sB, aqH, sB, aqI, aqJ, aqK)
	a = m.M
	if cG == 0 {
		y = a3
		z = b
		A = 899
		B = sB
		goto d
	}
	aqL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cG)+76)) = a3
	ka = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ka {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ka + 1
	if ka == 1073741823 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ka
	if ka != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
a8:
	aqM = *(*int32)(unsafe.Add(a, uint32(e)))
	aqN = m.G16
	aqO = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(aqO)+uint32(_consts[276])))
	if aqM != aqN {
		goto m1
	}
	aqP = m.Env.PyDict_SetItem(m, b, H3, cG)
	a = m.M
	H4 = aqP
m2:
	H5 = 0
	if H5 <= H4 {
		goto m3
	}
	aV = H5
	aW = cG
	aX = 899
	goto t
m1:
	aqQ = m.Env.PyObject_SetItem(m, b, H3, cG)
	a = m.M
	H4 = aqQ
	goto m2
m3:
	H6 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < H6 {
		goto gZ
	}
	H7 = H6 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = H7
	if H7 != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
gZ:
	sC = 907
	bH = m.Env.PyDict_New(m)
	a = m.M
	if bH == 0 {
		aI = sC
		goto q
	}
	H8 = m.G1
	aqR = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[152])))
	aqS = *(*int32)(unsafe.Add(a, uint32(H8)+uint32(_consts[277])))
	aqT = m.Env.PyDict_SetItem(m, bH, aqR, aqS)
	a = m.M
	if aqT < 0 {
		goto fD
	}
	H9 = m.G1
	aqU = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[140])))
	aqV = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[102])))
	aqW = m.Env.PyDict_SetItem(m, bH, aqU, aqV)
	a = m.M
	if aqW < 0 {
		goto fD
	}
	kb = m.G1
	Ia = 0
	aqX = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[278])))
	aqY = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[113])))
	aqZ = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[1])))
	aq0 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[279])))
	cH = Fn8730(m, kb+894384, Ia, aqX, Ia, aqY, aqZ, aq0)
	a = m.M
	if cH == 0 {
		kc = 0
		f = d
		g = c
		h = kc
		i = kc
		j = kc
		k = kc
		l = b
		n = bH
		o = kc
		p = sC
		goto a
	}
	aq1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cH)+76)) = bH
	kd = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < kd {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = kd + 1
	if kd == 1073741823 {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = kd
	if kd != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
a9:
	aq2 = *(*int32)(unsafe.Add(a, uint32(e)))
	aq3 = m.G16
	aq4 = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(aq4)+uint32(_consts[280])))
	if aq2 != aq3 {
		goto m4
	}
	aq5 = m.Env.PyDict_SetItem(m, b, Ib, cH)
	a = m.M
	Ic = aq5
m5:
	Id = 0
	if Id <= Ic {
		goto m6
	}
	C = 0
	D = cH
	E = b
	F = 907
	G = Id
	goto e
m4:
	aq6 = m.Env.PyObject_SetItem(m, b, Ib, cH)
	a = m.M
	Ic = aq6
	goto m5
m6:
	Ie = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < Ie {
		goto g0
	}
	If = Ie + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = If
	if If != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
g0:
	cI = m.Env.PyDict_New(m)
	a = m.M
	if cI == 0 {
		Ig = 0
		R = Ig
		S = Ig
		T = b
		U = 939
		goto h
	}
	Ih = 0
	Ii = m.G1
	aq7 = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[152])))
	aq8 = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[281])))
	aq9 = m.Env.PyDict_SetItem(m, cI, aq7, aq8)
	a = m.M
	if aq9 < Ih {
		vk = Ih
		goto aB
	}
	Ij = 0
	Ik = m.G1
	ara = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[140])))
	arb = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[102])))
	arc = m.Env.PyDict_SetItem(m, cI, ara, arb)
	a = m.M
	if arc < Ij {
		vk = Ij
		goto aB
	}
	pS = 0
	ke = m.G1
	ard = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[282])))
	are = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[113])))
	arf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[1])))
	arg = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[283])))
	cJ = Fn8730(m, ke+894400, pS, ard, pS, are, arf, arg)
	a = m.M
	if cJ == pS {
		vk = pS
		goto aB
	}
	arh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cJ)+76)) = cI
	kf = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < kf {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = kf + 1
	if kf == 1073741823 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = kf
	if kf != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
ba:
	ari = *(*int32)(unsafe.Add(a, uint32(e)))
	arj = m.G16
	ark = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(ark)+uint32(_consts[284])))
	if ari != arj {
		goto m7
	}
	arl = m.Env.PyDict_SetItem(m, b, Il, cJ)
	a = m.M
	Im = arl
m8:
	In = 0
	if In <= Im {
		goto m9
	}
	qB = In
	qC = cJ
	qD = 939
	goto U
m7:
	arm = m.Env.PyObject_SetItem(m, b, Il, cJ)
	a = m.M
	Im = arm
	goto m8
m9:
	Io = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < Io {
		goto g1
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = Ip
	if Ip != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
g1:
	sD = 953
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI == 0 {
		ab = sD
		goto k
	}
	Iq = m.G1
	arn = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[152])))
	aro = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[285])))
	arp = m.Env.PyDict_SetItem(m, bI, arn, aro)
	a = m.M
	if arp < 0 {
		goto fE
	}
	Ir = m.G1
	arq = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[140])))
	arr = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[102])))
	ars = m.Env.PyDict_SetItem(m, bI, arq, arr)
	a = m.M
	if ars < 0 {
		goto fE
	}
	kg = m.G1
	Is = 0
	art = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[286])))
	aru = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[113])))
	arv = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[1])))
	arw = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[287])))
	cK = Fn8730(m, kg+894416, Is, art, Is, aru, arv, arw)
	a = m.M
	if cK == 0 {
		kh = 0
		f = d
		g = c
		h = kh
		i = kh
		j = kh
		k = kh
		l = b
		n = bI
		o = kh
		p = sD
		goto a
	}
	arx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cK)+76)) = bI
	ki = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < ki {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ki + 1
	if ki == 1073741823 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = ki
	if ki != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
bb:
	ary = *(*int32)(unsafe.Add(a, uint32(e)))
	arz = m.G16
	arA = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(arA)+uint32(_consts[288])))
	if ary != arz {
		goto na
	}
	arB = m.Env.PyDict_SetItem(m, b, It, cK)
	a = m.M
	Iu = arB
nb:
	Iv = 0
	if Iv <= Iu {
		goto nc
	}
	C = 0
	D = cK
	E = b
	F = 953
	G = Iv
	goto e
na:
	arC = m.Env.PyObject_SetItem(m, b, It, cK)
	a = m.M
	Iu = arC
	goto nb
nc:
	Iw = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < Iw {
		goto g2
	}
	Ix = Iw + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = Ix
	if Ix != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
g2:
	cL = m.Env.PyDict_New(m)
	a = m.M
	if cL == 0 {
		ad = 0
		ae = 966
		goto m
	}
	Iy = 0
	Iz = m.G1
	arD = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[152])))
	arE = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[289])))
	arF = m.Env.PyDict_SetItem(m, cL, arD, arE)
	a = m.M
	if arF < Iy {
		vj = Iy
		goto aC
	}
	IA = 0
	IB = m.G1
	arG = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[140])))
	arH = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[102])))
	arI = m.Env.PyDict_SetItem(m, cL, arG, arH)
	a = m.M
	if arI < IA {
		vj = IA
		goto aC
	}
	pT = 0
	kj = m.G1
	arJ = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[290])))
	arK = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[113])))
	arL = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[1])))
	arM = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[291])))
	cM = Fn8730(m, kj+894432, pT, arJ, pT, arK, arL, arM)
	a = m.M
	if cM == pT {
		vj = pT
		goto aC
	}
	arN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cM)+76)) = cL
	kk = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < kk {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = kk + 1
	if kk == 1073741823 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = kk
	if kk != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
bc:
	arO = *(*int32)(unsafe.Add(a, uint32(e)))
	arP = m.G16
	arQ = m.G1
	IC = *(*int32)(unsafe.Add(a, uint32(arQ)+uint32(_consts[292])))
	if arO != arP {
		goto nd
	}
	arR = m.Env.PyDict_SetItem(m, b, IC, cM)
	a = m.M
	ID = arR
ne:
	IE = 0
	if IE <= ID {
		goto nf
	}
	qB = IE
	qC = cM
	qD = 966
	goto U
nd:
	arS = m.Env.PyObject_SetItem(m, b, IC, cM)
	a = m.M
	ID = arS
	goto ne
nf:
	IF = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < IF {
		goto g3
	}
	IG = IF + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = IG
	if IG != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
g3:
	sE = 1002
	bJ = m.Env.PyDict_New(m)
	a = m.M
	if bJ == 0 {
		ab = sE
		goto k
	}
	IH = m.G1
	arT = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[152])))
	arU = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[293])))
	arV = m.Env.PyDict_SetItem(m, bJ, arT, arU)
	a = m.M
	if arV < 0 {
		goto fF
	}
	II = m.G1
	arW = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[140])))
	arX = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[102])))
	arY = m.Env.PyDict_SetItem(m, bJ, arW, arX)
	a = m.M
	if arY < 0 {
		goto fF
	}
	kl = m.G1
	IJ = 0
	arZ = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[294])))
	ar0 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[113])))
	ar1 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[1])))
	ar2 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[295])))
	cN = Fn8730(m, kl+894448, IJ, arZ, IJ, ar0, ar1, ar2)
	a = m.M
	if cN == 0 {
		km = 0
		f = d
		g = c
		h = km
		i = km
		j = km
		k = km
		l = b
		n = bJ
		o = km
		p = sE
		goto a
	}
	ar3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cN)+76)) = bJ
	kn = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < kn {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kn + 1
	if kn == 1073741823 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = kn
	if kn != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
bd:
	ar4 = *(*int32)(unsafe.Add(a, uint32(e)))
	ar5 = m.G16
	ar6 = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(ar6)+uint32(_consts[296])))
	if ar4 != ar5 {
		goto ng
	}
	ar7 = m.Env.PyDict_SetItem(m, b, IK, cN)
	a = m.M
	IL = ar7
nh:
	IM = 0
	if IM <= IL {
		goto ni
	}
	C = 0
	D = cN
	E = b
	F = 1002
	G = IM
	goto e
ng:
	ar8 = m.Env.PyObject_SetItem(m, b, IK, cN)
	a = m.M
	IL = ar8
	goto nh
ni:
	IN = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < IN {
		goto g4
	}
	IO = IN + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = IO
	if IO != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
g4:
	cO = m.Env.PyDict_New(m)
	a = m.M
	if cO == 0 {
		ad = 0
		ae = 1015
		goto m
	}
	IP = 0
	IQ = m.G1
	ar9 = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[152])))
	asa = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[297])))
	asb = m.Env.PyDict_SetItem(m, cO, ar9, asa)
	a = m.M
	if asb < IP {
		vi = IP
		goto aD
	}
	IR = 0
	IS = m.G1
	asc = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[140])))
	asd = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[102])))
	ase = m.Env.PyDict_SetItem(m, cO, asc, asd)
	a = m.M
	if ase < IR {
		vi = IR
		goto aD
	}
	pU = 0
	ko = m.G1
	asf = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[298])))
	asg = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[113])))
	ash = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[1])))
	asi = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[299])))
	cP = Fn8730(m, ko+894464, pU, asf, pU, asg, ash, asi)
	a = m.M
	if cP == pU {
		vi = pU
		goto aD
	}
	asj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cP)+76)) = cO
	kp = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kp {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = kp + 1
	if kp == 1073741823 {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = kp
	if kp != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
be:
	ask = *(*int32)(unsafe.Add(a, uint32(e)))
	asl = m.G16
	asm = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(asm)+uint32(_consts[300])))
	if ask != asl {
		goto nj
	}
	asn = m.Env.PyDict_SetItem(m, b, IT, cP)
	a = m.M
	IU = asn
nk:
	IV = 0
	if IV <= IU {
		goto nl
	}
	qB = IV
	qC = cP
	qD = 1015
	goto U
nj:
	aso = m.Env.PyObject_SetItem(m, b, IT, cP)
	a = m.M
	IU = aso
	goto nk
nl:
	IW = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < IW {
		goto g5
	}
	IX = IW + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = IX
	if IX != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
g5:
	sF = 1029
	bK = m.Env.PyDict_New(m)
	a = m.M
	if bK == 0 {
		ab = sF
		goto k
	}
	IY = m.G1
	asp = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[152])))
	asq = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[301])))
	asr = m.Env.PyDict_SetItem(m, bK, asp, asq)
	a = m.M
	if asr < 0 {
		goto fG
	}
	IZ = m.G1
	ass = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[140])))
	ast = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[102])))
	asu = m.Env.PyDict_SetItem(m, bK, ass, ast)
	a = m.M
	if asu < 0 {
		goto fG
	}
	kq = m.G1
	I0 = 0
	asv = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[302])))
	asw = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[113])))
	asx = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[1])))
	asy = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[303])))
	cQ = Fn8730(m, kq+894480, I0, asv, I0, asw, asx, asy)
	a = m.M
	if cQ == 0 {
		kr = 0
		f = d
		g = c
		h = kr
		i = kr
		j = kr
		k = kr
		l = b
		n = bK
		o = kr
		p = sF
		goto a
	}
	asz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cQ)+76)) = bK
	ks = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ks {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ks + 1
	if ks == 1073741823 {
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = ks
	if ks != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
bf:
	asA = *(*int32)(unsafe.Add(a, uint32(e)))
	asB = m.G16
	asC = m.G1
	I1 = *(*int32)(unsafe.Add(a, uint32(asC)+uint32(_consts[304])))
	if asA != asB {
		goto nm
	}
	asD = m.Env.PyDict_SetItem(m, b, I1, cQ)
	a = m.M
	I2 = asD
nn:
	I3 = 0
	if I3 <= I2 {
		goto no
	}
	C = 0
	D = cQ
	E = b
	F = 1029
	G = I3
	goto e
nm:
	asE = m.Env.PyObject_SetItem(m, b, I1, cQ)
	a = m.M
	I2 = asE
	goto nn
no:
	I4 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < I4 {
		goto g6
	}
	I5 = I4 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = I5
	if I5 != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
g6:
	cR = m.Env.PyDict_New(m)
	a = m.M
	if cR == 0 {
		ad = 0
		ae = 1042
		goto m
	}
	I6 = 0
	I7 = m.G1
	asF = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[152])))
	asG = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[305])))
	asH = m.Env.PyDict_SetItem(m, cR, asF, asG)
	a = m.M
	if asH < I6 {
		vh = I6
		goto aE
	}
	I8 = 0
	I9 = m.G1
	asI = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[140])))
	asJ = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[102])))
	asK = m.Env.PyDict_SetItem(m, cR, asI, asJ)
	a = m.M
	if asK < I8 {
		vh = I8
		goto aE
	}
	pV = 0
	kt = m.G1
	asL = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[306])))
	asM = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[113])))
	asN = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[1])))
	asO = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[307])))
	cS = Fn8730(m, kt+894496, pV, asL, pV, asM, asN, asO)
	a = m.M
	if cS == pV {
		vh = pV
		goto aE
	}
	asP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cS)+76)) = cR
	ku = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ku {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ku + 1
	if ku == 1073741823 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ku
	if ku != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bg:
	asQ = *(*int32)(unsafe.Add(a, uint32(e)))
	asR = m.G16
	asS = m.G1
	Ja = *(*int32)(unsafe.Add(a, uint32(asS)+uint32(_consts[308])))
	if asQ != asR {
		goto np
	}
	asT = m.Env.PyDict_SetItem(m, b, Ja, cS)
	a = m.M
	Jb = asT
nq:
	Jc = 0
	if Jc <= Jb {
		goto nr
	}
	qB = Jc
	qC = cS
	qD = 1042
	goto U
np:
	asU = m.Env.PyObject_SetItem(m, b, Ja, cS)
	a = m.M
	Jb = asU
	goto nq
nr:
	Jd = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < Jd {
		goto g7
	}
	Je = Jd + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = Je
	if Je != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
g7:
	sG = 1056
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		ab = sG
		goto k
	}
	Jf = m.G1
	asV = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[152])))
	asW = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[309])))
	asX = m.Env.PyDict_SetItem(m, bL, asV, asW)
	a = m.M
	if asX < 0 {
		goto fH
	}
	Jg = m.G1
	asY = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[140])))
	asZ = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[102])))
	as0 = m.Env.PyDict_SetItem(m, bL, asY, asZ)
	a = m.M
	if as0 < 0 {
		goto fH
	}
	kv = m.G1
	Jh = 0
	as1 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[310])))
	as2 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[113])))
	as3 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[1])))
	as4 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[311])))
	cT = Fn8730(m, kv+894512, Jh, as1, Jh, as2, as3, as4)
	a = m.M
	if cT == 0 {
		kw = 0
		f = d
		g = c
		h = kw
		i = kw
		j = kw
		k = kw
		l = b
		n = bL
		o = kw
		p = sG
		goto a
	}
	as5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cT)+76)) = bL
	kx = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < kx {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = kx + 1
	if kx == 1073741823 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = kx
	if kx != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
bh:
	as6 = *(*int32)(unsafe.Add(a, uint32(e)))
	as7 = m.G16
	as8 = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(as8)+uint32(_consts[312])))
	if as6 != as7 {
		goto ns
	}
	as9 = m.Env.PyDict_SetItem(m, b, Ji, cT)
	a = m.M
	Jj = as9
nt:
	Jk = 0
	if Jk <= Jj {
		goto nu
	}
	C = 0
	D = cT
	E = b
	F = 1056
	G = Jk
	goto e
ns:
	ata = m.Env.PyObject_SetItem(m, b, Ji, cT)
	a = m.M
	Jj = ata
	goto nt
nu:
	Jl = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < Jl {
		goto g8
	}
	Jm = Jl + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = Jm
	if Jm != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
g8:
	sH = 1070
	atb = m.G1
	atc = *(*int32)(unsafe.Add(a, uint32(atb)+uint32(_consts[54])))
	h5 = Fn8723(m, atc)
	a = m.M
	if h5 == 0 {
		ab = sH
		goto k
	}
	sI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = sI
	atd = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = atd
	Jn = m.G1
	ate = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ate
	gx = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[314])))
	if gx == 0 {
		R = sI
		S = h5
		T = b
		U = sH
		goto h
	}
	Jo = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < Jo {
		goto nv
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = Jo + 1
nv:
	gy = m.Env.PyObject_Vectorcall(m, h5, c+52, int32(-2147483647), gx)
	a = m.M
	Jp = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < Jp {
		goto g9
	}
	Jq = Jp + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = Jq
	if Jq != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
g9:
	Jr = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < Jr {
		goto ha
	}
	Js = Jr + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = Js
	if Js != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
ha:
	if gy != 0 {
		goto k3
	}
	gz = sI
	gA = b
	gB = sH
	goto C
A:
	ZQ = 0
	f = d
	g = c
	h = fX
	i = fY
	j = fZ
	k = ZQ
	l = f0
	n = ZQ
	o = f1
	p = f2
	goto a
fI:
	vg = 0
	fX = vg
	fY = vg
	fZ = vg
	f0 = b
	f1 = gy
	f2 = 1071
	goto A
k4:
	Jt = 0
	Ju = m.G1
	ath = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[152])))
	ati = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[315])))
	atj = m.Env.PyDict_SetItem(m, cU, ath, ati)
	a = m.M
	if atj < Jt {
		vf = Jt
		goto bi
	}
	Jv = 0
	Jw = m.G1
	atk = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[140])))
	atl = *(*int32)(unsafe.Add(a, uint32(Jw)+uint32(_consts[102])))
	atm = m.Env.PyDict_SetItem(m, cU, atk, atl)
	a = m.M
	if atm < Jv {
		vf = Jv
		goto bi
	}
	pW = 0
	ky = m.G1
	atn = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[316])))
	ato = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[113])))
	atp = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[1])))
	atq = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[317])))
	gC = Fn8730(m, ky+894528, pW, atn, pW, ato, atp, atq)
	a = m.M
	if gC == pW {
		vf = pW
		goto bi
	}
	atr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gC)+76)) = cU
	kz = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < kz {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = kz + 1
	if kz == 1073741823 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = kz
	if kz != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gC
	kA = Fn8729(m, h6, c+52, -2147483647)
	a = m.M
	Jx = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < Jx {
		goto hb
	}
	Jy = Jx + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = Jy
	if Jy != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
hb:
	Jz = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < Jz {
		goto hc
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = JA
	if JA != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
hc:
	if kA == 0 {
		goto fI
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kA
	gD = Fn8729(m, gy, c+52, -2147483647)
	a = m.M
	JB = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < JB {
		goto hd
	}
	JC = JB + -1
	*(*int32)(unsafe.Add(a, uint32(kA))) = JC
	if JC != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, kA)
	a = m.M
hd:
	JD = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < JD {
		goto he
	}
	JE = JD + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = JE
	if JE != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
he:
	if gD != 0 {
		goto nw
	}
	ad = 0
	ae = 1070
	goto m
bi:
	ZN = vf
	ZO = cU
	ZP = 0
	goto k5
nw:
	ats = *(*int32)(unsafe.Add(a, uint32(e)))
	att = m.G16
	atu = m.G1
	JF = *(*int32)(unsafe.Add(a, uint32(atu)+uint32(_consts[318])))
	if ats != att {
		goto nx
	}
	atv = m.Env.PyDict_SetItem(m, b, JF, gD)
	a = m.M
	JG = atv
ny:
	JH = 0
	if JH <= JG {
		goto nz
	}
	C = 0
	D = gD
	E = b
	F = 1070
	G = JH
	goto e
nx:
	atw = m.Env.PyObject_SetItem(m, b, JF, gD)
	a = m.M
	JG = atw
	goto ny
nz:
	JI = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < JI {
		goto hf
	}
	JJ = JI + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = JJ
	if JJ != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
hf:
	sK = 1081
	atx = m.G1
	aty = *(*int32)(unsafe.Add(a, uint32(atx)+uint32(_consts[54])))
	h7 = Fn8723(m, aty)
	a = m.M
	if h7 == 0 {
		ab = sK
		goto k
	}
	sL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = sL
	atz = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = atz
	JK = m.G1
	atA = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = atA
	gE = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[314])))
	if gE == sL {
		JQ = h7
		goto nA
	}
	JL = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < JL {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = JL + 1
nB:
	fB = m.Env.PyObject_Vectorcall(m, h7, c+52, int32(-2147483647), gE)
	a = m.M
	JM = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < JM {
		goto hg
	}
	JN = JM + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = JN
	if JN != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
hg:
	JO = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < JO {
		goto hh
	}
	JP = JO + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = JP
	if JP != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
hh:
	if fB != 0 {
		goto nC
	}
	JQ = 0
nA:
	JR = 0
	vw = sL
	vx = b
	vy = JR
	vz = JR
	vA = 1081
	vB = JQ
	goto kJ
nC:
	atB = m.G1
	atC = *(*int32)(unsafe.Add(a, uint32(atB)+uint32(_consts[55])))
	h8 = Fn8723(m, atC)
	a = m.M
	if h8 == 0 {
		JS = 0
		r = JS
		s = fB
		t = JS
		u = b
		v = 1082
		goto b
	}
	cV = m.Env.PyDict_New(m)
	a = m.M
	if cV != 0 {
		goto nD
	}
	JT = 0
	ZK = JT
	ZL = JT
nE:
	ZM = 0
	f = d
	g = c
	h = ZK
	i = fB
	j = ZL
	k = ZM
	l = b
	n = h8
	o = ZM
	p = sK
	goto a
nD:
	JU = m.G1
	atD = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[152])))
	atE = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[315])))
	atF = m.Env.PyDict_SetItem(m, cV, atD, atE)
	a = m.M
	if atF < 0 {
		goto bk
	}
	JV = m.G1
	atG = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[140])))
	atH = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[102])))
	atI = m.Env.PyDict_SetItem(m, cV, atG, atH)
	a = m.M
	if atI < 0 {
		goto bk
	}
	kB = m.G1
	sM = 0
	atJ = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[320])))
	atK = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[113])))
	atL = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[1])))
	atM = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[321])))
	gF = Fn8730(m, kB+894544, sM, atJ, sM, atK, atL, atM)
	a = m.M
	if gF == sM {
		goto bk
	}
	atN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gF)+76)) = cV
	kC = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < kC {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = kC + 1
	if kC == 1073741823 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = kC
	if kC != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bl:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gF
	kD = Fn8729(m, h8, c+52, -2147483647)
	a = m.M
	JW = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < JW {
		goto hi
	}
	JX = JW + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = JX
	if JX != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
hi:
	JY = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < JY {
		goto hj
	}
	JZ = JY + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = JZ
	if JZ != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
hj:
	if kD != 0 {
		goto nF
	}
	J0 = 0
	r = J0
	s = fB
	t = J0
	u = b
	v = 1082
	goto b
bk:
	ZK = 0
	ZL = cV
	goto nE
nF:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kD
	gG = Fn8729(m, fB, c+52, -2147483647)
	a = m.M
	J1 = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < J1 {
		goto hk
	}
	J2 = J1 + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = J2
	if J2 != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
hk:
	J3 = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < J3 {
		goto hl
	}
	J4 = J3 + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = J4
	if J4 != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
hl:
	if gG == 0 {
		ab = sK
		goto k
	}
	atO = *(*int32)(unsafe.Add(a, uint32(e)))
	atP = m.G16
	atQ = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(atQ)+uint32(_consts[322])))
	if atO != atP {
		goto nG
	}
	atR = m.Env.PyDict_SetItem(m, b, J5, gG)
	a = m.M
	J6 = atR
nH:
	J7 = 0
	if J7 <= J6 {
		goto nI
	}
	C = 0
	D = gG
	E = b
	F = 1081
	G = J7
	goto e
nG:
	atS = m.Env.PyObject_SetItem(m, b, J5, gG)
	a = m.M
	J6 = atS
	goto nH
nI:
	J8 = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < J8 {
		goto hm
	}
	J9 = J8 + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = J9
	if J9 != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
hm:
	cW = m.Env.PyDict_New(m)
	a = m.M
	if cW == 0 {
		ad = 0
		ae = 1092
		goto m
	}
	Ka = 0
	Kb = m.G1
	atT = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[152])))
	atU = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[315])))
	atV = m.Env.PyDict_SetItem(m, cW, atT, atU)
	a = m.M
	if atV < Ka {
		ve = Ka
		goto bm
	}
	Kc = 0
	Kd = m.G1
	atW = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[140])))
	atX = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[102])))
	atY = m.Env.PyDict_SetItem(m, cW, atW, atX)
	a = m.M
	if atY < Kc {
		ve = Kc
		goto bm
	}
	pX = 0
	kE = m.G1
	atZ = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[323])))
	at0 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[113])))
	at1 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[1])))
	at2 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[324])))
	cX = Fn8730(m, kE+894560, pX, atZ, pX, at0, at1, at2)
	a = m.M
	if cX == pX {
		ve = pX
		goto bm
	}
	at3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cX)+76)) = cW
	kF = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < kF {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = kF + 1
	if kF == 1073741823 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = kF
	if kF != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bn:
	at4 = *(*int32)(unsafe.Add(a, uint32(e)))
	at5 = m.G16
	at6 = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(at6)+uint32(_consts[325])))
	if at4 != at5 {
		goto nJ
	}
	at7 = m.Env.PyDict_SetItem(m, b, Ke, cX)
	a = m.M
	Kf = at7
nK:
	Kg = 0
	if Kg <= Kf {
		goto nL
	}
	r = 0
	s = cX
	t = Kg
	u = b
	v = 1092
	goto b
bm:
	y = cW
	z = b
	A = 1092
	B = ve
	goto d
nJ:
	at8 = m.Env.PyObject_SetItem(m, b, Ke, cX)
	a = m.M
	Kf = at8
	goto nK
nL:
	Kh = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < Kh {
		goto hn
	}
	Ki = Kh + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = Ki
	if Ki != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
hn:
	sN = 1127
	bM = m.Env.PyDict_New(m)
	a = m.M
	if bM == 0 {
		ab = sN
		goto k
	}
	Kj = m.G1
	at9 = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[152])))
	aua = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[326])))
	aub = m.Env.PyDict_SetItem(m, bM, at9, aua)
	a = m.M
	if aub < 0 {
		goto ho
	}
	Kk = m.G1
	auc = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[140])))
	aud = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[102])))
	aue = m.Env.PyDict_SetItem(m, bM, auc, aud)
	a = m.M
	if aue < 0 {
		goto ho
	}
	kG = m.G1
	Kl = 0
	auf = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[327])))
	aug = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[113])))
	auh = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[1])))
	aui = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[328])))
	cY = Fn8730(m, kG+894576, Kl, auf, Kl, aug, auh, aui)
	a = m.M
	if cY != 0 {
		goto nM
	}
	Km = 0
	r = Km
	s = bM
	t = Km
	u = b
	v = sN
	goto b
ho:
	ZJ = 0
	r = ZJ
	s = bM
	t = ZJ
	u = b
	v = sN
	goto b
nM:
	auj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cY)+76)) = bM
	kH = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < kH {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = kH + 1
	if kH == 1073741823 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = kH
	if kH != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
bo:
	auk = *(*int32)(unsafe.Add(a, uint32(e)))
	aul = m.G16
	aum = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(aum)+uint32(_consts[329])))
	if auk != aul {
		goto nN
	}
	aun = m.Env.PyDict_SetItem(m, b, Kn, cY)
	a = m.M
	Ko = aun
nO:
	Kp = 0
	if Kp <= Ko {
		goto nP
	}
	C = 0
	D = cY
	E = b
	F = 1127
	G = Kp
	goto e
nN:
	auo = m.Env.PyObject_SetItem(m, b, Kn, cY)
	a = m.M
	Ko = auo
	goto nO
nP:
	Kq = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < Kq {
		goto hp
	}
	Kr = Kq + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = Kr
	if Kr != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
hp:
	cZ = m.Env.PyDict_New(m)
	a = m.M
	if cZ == 0 {
		ad = 0
		ae = 1138
		goto m
	}
	Ks = 0
	Kt = m.G1
	aup = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[152])))
	auq = *(*int32)(unsafe.Add(a, uint32(Kt)+uint32(_consts[330])))
	aur = m.Env.PyDict_SetItem(m, cZ, aup, auq)
	a = m.M
	if aur < Ks {
		vd = Ks
		goto bp
	}
	Ku = 0
	Kv = m.G1
	aus = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[140])))
	aut = *(*int32)(unsafe.Add(a, uint32(Kv)+uint32(_consts[102])))
	auu = m.Env.PyDict_SetItem(m, cZ, aus, aut)
	a = m.M
	if auu < Ku {
		vd = Ku
		goto bp
	}
	pY = 0
	kI = m.G1
	auv = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[331])))
	auw = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[113])))
	aux = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[1])))
	auy = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[332])))
	c0 = Fn8730(m, kI+894592, pY, auv, pY, auw, aux, auy)
	a = m.M
	if c0 == pY {
		vd = pY
		goto bp
	}
	auz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+76)) = cZ
	kJ = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < kJ {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kJ + 1
	if kJ == 1073741823 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = kJ
	if kJ != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bq:
	auA = *(*int32)(unsafe.Add(a, uint32(e)))
	auB = m.G16
	auC = m.G1
	Kw = *(*int32)(unsafe.Add(a, uint32(auC)+uint32(_consts[333])))
	if auA != auB {
		goto nQ
	}
	auD = m.Env.PyDict_SetItem(m, b, Kw, c0)
	a = m.M
	Kx = auD
nR:
	Ky = 0
	if Ky <= Kx {
		goto nS
	}
	r = 0
	s = c0
	t = Ky
	u = b
	v = 1138
	goto b
bp:
	y = cZ
	z = b
	A = 1138
	B = vd
	goto d
nQ:
	auE = m.Env.PyObject_SetItem(m, b, Kw, c0)
	a = m.M
	Kx = auE
	goto nR
nS:
	Kz = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < Kz {
		goto hq
	}
	KA = Kz + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = KA
	if KA != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
hq:
	sO = 1149
	bN = m.Env.PyDict_New(m)
	a = m.M
	if bN == 0 {
		ab = sO
		goto k
	}
	KB = m.G1
	auF = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[152])))
	auG = *(*int32)(unsafe.Add(a, uint32(KB)+uint32(_consts[334])))
	auH = m.Env.PyDict_SetItem(m, bN, auF, auG)
	a = m.M
	if auH < 0 {
		goto hr
	}
	KC = m.G1
	auI = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[140])))
	auJ = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[102])))
	auK = m.Env.PyDict_SetItem(m, bN, auI, auJ)
	a = m.M
	if auK < 0 {
		goto hr
	}
	kK = m.G1
	KD = 0
	auL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[335])))
	auM = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[113])))
	auN = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[1])))
	auO = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[336])))
	c1 = Fn8730(m, kK+894608, KD, auL, KD, auM, auN, auO)
	a = m.M
	if c1 != 0 {
		goto nT
	}
	KE = 0
	r = KE
	s = bN
	t = KE
	u = b
	v = sO
	goto b
hr:
	ZI = 0
	r = ZI
	s = bN
	t = ZI
	u = b
	v = sO
	goto b
nT:
	auP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+76)) = bN
	kL = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < kL {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = kL + 1
	if kL == 1073741823 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = kL
	if kL != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
br:
	auQ = *(*int32)(unsafe.Add(a, uint32(e)))
	auR = m.G16
	auS = m.G1
	KF = *(*int32)(unsafe.Add(a, uint32(auS)+uint32(_consts[337])))
	if auQ != auR {
		goto nU
	}
	auT = m.Env.PyDict_SetItem(m, b, KF, c1)
	a = m.M
	KG = auT
nV:
	KH = 0
	if KH <= KG {
		goto nW
	}
	C = 0
	D = c1
	E = b
	F = 1149
	G = KH
	goto e
nU:
	auU = m.Env.PyObject_SetItem(m, b, KF, c1)
	a = m.M
	KG = auU
	goto nV
nW:
	KI = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < KI {
		goto hs
	}
	KJ = KI + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = KJ
	if KJ != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
hs:
	c2 = m.Env.PyDict_New(m)
	a = m.M
	if c2 == 0 {
		ad = 0
		ae = 1155
		goto m
	}
	KK = 0
	KL = m.G1
	auV = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[152])))
	auW = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[338])))
	auX = m.Env.PyDict_SetItem(m, c2, auV, auW)
	a = m.M
	if auX < KK {
		vc = KK
		goto bs
	}
	KM = 0
	KN = m.G1
	auY = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[140])))
	auZ = *(*int32)(unsafe.Add(a, uint32(KN)+uint32(_consts[102])))
	au0 = m.Env.PyDict_SetItem(m, c2, auY, auZ)
	a = m.M
	if au0 < KM {
		vc = KM
		goto bs
	}
	pZ = 0
	kM = m.G1
	au1 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[339])))
	au2 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[113])))
	au3 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[1])))
	au4 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[340])))
	c3 = Fn8730(m, kM+894624, pZ, au1, pZ, au2, au3, au4)
	a = m.M
	if c3 == pZ {
		vc = pZ
		goto bs
	}
	au5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+76)) = c2
	kN = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < kN {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = kN + 1
	if kN == 1073741823 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = kN
	if kN != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bt:
	au6 = *(*int32)(unsafe.Add(a, uint32(e)))
	au7 = m.G16
	au8 = m.G1
	KO = *(*int32)(unsafe.Add(a, uint32(au8)+uint32(_consts[341])))
	if au6 != au7 {
		goto nX
	}
	au9 = m.Env.PyDict_SetItem(m, b, KO, c3)
	a = m.M
	KP = au9
nY:
	KQ = 0
	if KQ <= KP {
		goto nZ
	}
	r = 0
	s = c3
	t = KQ
	u = b
	v = 1155
	goto b
bs:
	y = c2
	z = b
	A = 1155
	B = vc
	goto d
nX:
	ava = m.Env.PyObject_SetItem(m, b, KO, c3)
	a = m.M
	KP = ava
	goto nY
nZ:
	KR = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < KR {
		goto ht
	}
	KS = KR + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = KS
	if KS != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
ht:
	sP = 1169
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO == 0 {
		ab = sP
		goto k
	}
	KT = m.G1
	avb = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[152])))
	avc = *(*int32)(unsafe.Add(a, uint32(KT)+uint32(_consts[342])))
	avd = m.Env.PyDict_SetItem(m, bO, avb, avc)
	a = m.M
	if avd < 0 {
		goto hu
	}
	KU = m.G1
	ave = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[140])))
	avf = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[102])))
	avg = m.Env.PyDict_SetItem(m, bO, ave, avf)
	a = m.M
	if avg < 0 {
		goto hu
	}
	kO = m.G1
	KV = 0
	avh = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[343])))
	avi = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[113])))
	avj = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[1])))
	avk = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[344])))
	c4 = Fn8730(m, kO+894640, KV, avh, KV, avi, avj, avk)
	a = m.M
	if c4 != 0 {
		goto n0
	}
	KW = 0
	r = KW
	s = bO
	t = KW
	u = b
	v = sP
	goto b
hu:
	ZH = 0
	r = ZH
	s = bO
	t = ZH
	u = b
	v = sP
	goto b
n0:
	avl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+76)) = bO
	kP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < kP {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = kP + 1
	if kP == 1073741823 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = kP
	if kP != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
bu:
	avm = *(*int32)(unsafe.Add(a, uint32(e)))
	avn = m.G16
	avo = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(avo)+uint32(_consts[345])))
	if avm != avn {
		goto n1
	}
	avp = m.Env.PyDict_SetItem(m, b, KX, c4)
	a = m.M
	KY = avp
n2:
	KZ = 0
	if KZ <= KY {
		goto n3
	}
	C = 0
	D = c4
	E = b
	F = 1169
	G = KZ
	goto e
n1:
	avq = m.Env.PyObject_SetItem(m, b, KX, c4)
	a = m.M
	KY = avq
	goto n2
n3:
	K0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < K0 {
		goto hv
	}
	K1 = K0 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = K1
	if K1 != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
hv:
	c5 = m.Env.PyDict_New(m)
	a = m.M
	if c5 == 0 {
		ad = 0
		ae = 1180
		goto m
	}
	K2 = 0
	K3 = m.G1
	avr = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[152])))
	avs = *(*int32)(unsafe.Add(a, uint32(K3)+uint32(_consts[346])))
	avt = m.Env.PyDict_SetItem(m, c5, avr, avs)
	a = m.M
	if avt < K2 {
		vb = K2
		goto bv
	}
	K4 = 0
	K5 = m.G1
	avu = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[140])))
	avv = *(*int32)(unsafe.Add(a, uint32(K5)+uint32(_consts[102])))
	avw = m.Env.PyDict_SetItem(m, c5, avu, avv)
	a = m.M
	if avw < K4 {
		vb = K4
		goto bv
	}
	p0 = 0
	kQ = m.G1
	avx = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[347])))
	avy = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[113])))
	avz = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[1])))
	avA = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[348])))
	c6 = Fn8730(m, kQ+894656, p0, avx, p0, avy, avz, avA)
	a = m.M
	if c6 == p0 {
		vb = p0
		goto bv
	}
	avB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+76)) = c5
	kR = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < kR {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = kR + 1
	if kR == 1073741823 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = kR
	if kR != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
bw:
	avC = *(*int32)(unsafe.Add(a, uint32(e)))
	avD = m.G16
	avE = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(avE)+uint32(_consts[349])))
	if avC != avD {
		goto n4
	}
	avF = m.Env.PyDict_SetItem(m, b, K6, c6)
	a = m.M
	K7 = avF
n5:
	K8 = 0
	if K8 <= K7 {
		goto n6
	}
	r = 0
	s = c6
	t = K8
	u = b
	v = 1180
	goto b
bv:
	y = c5
	z = b
	A = 1180
	B = vb
	goto d
n4:
	avG = m.Env.PyObject_SetItem(m, b, K6, c6)
	a = m.M
	K7 = avG
	goto n5
n6:
	K9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < K9 {
		goto hw
	}
	La = K9 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = La
	if La != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
hw:
	sQ = 1191
	bP = m.Env.PyDict_New(m)
	a = m.M
	if bP == 0 {
		ab = sQ
		goto k
	}
	Lb = m.G1
	avH = *(*int32)(unsafe.Add(a, uint32(Lb)+uint32(_consts[152])))
	avI = *(*int32)(unsafe.Add(a, uint32(Lb)+uint32(_consts[350])))
	avJ = m.Env.PyDict_SetItem(m, bP, avH, avI)
	a = m.M
	if avJ < 0 {
		goto hx
	}
	Lc = m.G1
	avK = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[140])))
	avL = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[102])))
	avM = m.Env.PyDict_SetItem(m, bP, avK, avL)
	a = m.M
	if avM < 0 {
		goto hx
	}
	kS = m.G1
	Ld = 0
	avN = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[351])))
	avO = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[113])))
	avP = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[1])))
	avQ = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[352])))
	c7 = Fn8730(m, kS+894672, Ld, avN, Ld, avO, avP, avQ)
	a = m.M
	if c7 != 0 {
		goto n7
	}
	Le = 0
	r = Le
	s = bP
	t = Le
	u = b
	v = sQ
	goto b
hx:
	ZG = 0
	r = ZG
	s = bP
	t = ZG
	u = b
	v = sQ
	goto b
n7:
	avR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+76)) = bP
	kT = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < kT {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = kT + 1
	if kT == 1073741823 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = kT
	if kT != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
bx:
	avS = *(*int32)(unsafe.Add(a, uint32(e)))
	avT = m.G16
	avU = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(avU)+uint32(_consts[353])))
	if avS != avT {
		goto n8
	}
	avV = m.Env.PyDict_SetItem(m, b, Lf, c7)
	a = m.M
	Lg = avV
n9:
	Lh = 0
	if Lh <= Lg {
		goto oa
	}
	C = 0
	D = c7
	E = b
	F = 1191
	G = Lh
	goto e
n8:
	avW = m.Env.PyObject_SetItem(m, b, Lf, c7)
	a = m.M
	Lg = avW
	goto n9
oa:
	Li = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Li {
		goto hy
	}
	Lj = Li + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = Lj
	if Lj != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
hy:
	c8 = m.Env.PyDict_New(m)
	a = m.M
	if c8 == 0 {
		ad = 0
		ae = 1202
		goto m
	}
	Lk = 0
	Ll = m.G1
	avX = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[152])))
	avY = *(*int32)(unsafe.Add(a, uint32(Ll)+uint32(_consts[354])))
	avZ = m.Env.PyDict_SetItem(m, c8, avX, avY)
	a = m.M
	if avZ < Lk {
		va = Lk
		goto by
	}
	Lm = 0
	Ln = m.G1
	av0 = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[140])))
	av1 = *(*int32)(unsafe.Add(a, uint32(Ln)+uint32(_consts[102])))
	av2 = m.Env.PyDict_SetItem(m, c8, av0, av1)
	a = m.M
	if av2 < Lm {
		va = Lm
		goto by
	}
	p1 = 0
	kU = m.G1
	av3 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[355])))
	av4 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[113])))
	av5 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[1])))
	av6 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[356])))
	c9 = Fn8730(m, kU+894688, p1, av3, p1, av4, av5, av6)
	a = m.M
	if c9 == p1 {
		va = p1
		goto by
	}
	av7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c9)+76)) = c8
	kV = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < kV {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = kV + 1
	if kV == 1073741823 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(c8))) = kV
	if kV != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bz:
	av8 = *(*int32)(unsafe.Add(a, uint32(e)))
	av9 = m.G16
	awa = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(awa)+uint32(_consts[357])))
	if av8 != av9 {
		goto ob
	}
	awb = m.Env.PyDict_SetItem(m, b, Lo, c9)
	a = m.M
	Lp = awb
oc:
	Lq = 0
	if Lq <= Lp {
		goto od
	}
	r = 0
	s = c9
	t = Lq
	u = b
	v = 1202
	goto b
by:
	y = c8
	z = b
	A = 1202
	B = va
	goto d
ob:
	awc = m.Env.PyObject_SetItem(m, b, Lo, c9)
	a = m.M
	Lp = awc
	goto oc
od:
	Lr = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < Lr {
		goto hz
	}
	Ls = Lr + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = Ls
	if Ls != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
hz:
	sR = 1213
	bQ = m.Env.PyDict_New(m)
	a = m.M
	if bQ == 0 {
		ab = sR
		goto k
	}
	Lt = m.G1
	awd = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[152])))
	awe = *(*int32)(unsafe.Add(a, uint32(Lt)+uint32(_consts[358])))
	awf = m.Env.PyDict_SetItem(m, bQ, awd, awe)
	a = m.M
	if awf < 0 {
		goto hA
	}
	Lu = m.G1
	awg = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[140])))
	awh = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[102])))
	awi = m.Env.PyDict_SetItem(m, bQ, awg, awh)
	a = m.M
	if awi < 0 {
		goto hA
	}
	kW = m.G1
	Lv = 0
	awj = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[359])))
	awk = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[113])))
	awl = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[1])))
	awm = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[360])))
	da = Fn8730(m, kW+894704, Lv, awj, Lv, awk, awl, awm)
	a = m.M
	if da != 0 {
		goto oe
	}
	Lw = 0
	r = Lw
	s = bQ
	t = Lw
	u = b
	v = sR
	goto b
hA:
	ZF = 0
	r = ZF
	s = bQ
	t = ZF
	u = b
	v = sR
	goto b
oe:
	awn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(da)+76)) = bQ
	kX = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < kX {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kX + 1
	if kX == 1073741823 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kX
	if kX != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
bA:
	awo = *(*int32)(unsafe.Add(a, uint32(e)))
	awp = m.G16
	awq = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(awq)+uint32(_consts[361])))
	if awo != awp {
		goto of
	}
	awr = m.Env.PyDict_SetItem(m, b, Lx, da)
	a = m.M
	Ly = awr
og:
	Lz = 0
	if Lz <= Ly {
		goto oh
	}
	C = 0
	D = da
	E = b
	F = 1213
	G = Lz
	goto e
of:
	aws = m.Env.PyObject_SetItem(m, b, Lx, da)
	a = m.M
	Ly = aws
	goto og
oh:
	LA = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < LA {
		goto hB
	}
	LB = LA + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = LB
	if LB != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
hB:
	db = m.Env.PyDict_New(m)
	a = m.M
	if db == 0 {
		ad = 0
		ae = 1259
		goto m
	}
	LC = 0
	LD = m.G1
	awt = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[152])))
	awu = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[362])))
	awv = m.Env.PyDict_SetItem(m, db, awt, awu)
	a = m.M
	if awv < LC {
		u9 = LC
		goto bB
	}
	LE = 0
	LF = m.G1
	aww = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[140])))
	awx = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[102])))
	awy = m.Env.PyDict_SetItem(m, db, aww, awx)
	a = m.M
	if awy < LE {
		u9 = LE
		goto bB
	}
	p2 = 0
	kY = m.G1
	awz = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[363])))
	awA = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[113])))
	awB = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[1])))
	awC = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[364])))
	dc = Fn8730(m, kY+894720, p2, awz, p2, awA, awB, awC)
	a = m.M
	if dc == p2 {
		u9 = p2
		goto bB
	}
	awD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dc)+76)) = db
	kZ = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < kZ {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = kZ + 1
	if kZ == 1073741823 {
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = kZ
	if kZ != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bC:
	awE = *(*int32)(unsafe.Add(a, uint32(e)))
	awF = m.G16
	awG = m.G1
	LG = *(*int32)(unsafe.Add(a, uint32(awG)+uint32(_consts[365])))
	if awE != awF {
		goto oi
	}
	awH = m.Env.PyDict_SetItem(m, b, LG, dc)
	a = m.M
	LH = awH
oj:
	LI = 0
	if LI <= LH {
		goto ok
	}
	r = 0
	s = dc
	t = LI
	u = b
	v = 1259
	goto b
bB:
	y = db
	z = b
	A = 1259
	B = u9
	goto d
oi:
	awI = m.Env.PyObject_SetItem(m, b, LG, dc)
	a = m.M
	LH = awI
	goto oj
ok:
	LJ = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < LJ {
		goto hC
	}
	LK = LJ + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = LK
	if LK != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
hC:
	sS = 1273
	bR = m.Env.PyDict_New(m)
	a = m.M
	if bR == 0 {
		ab = sS
		goto k
	}
	LL = m.G1
	awJ = *(*int32)(unsafe.Add(a, uint32(LL)+uint32(_consts[152])))
	awK = *(*int32)(unsafe.Add(a, uint32(LL)+uint32(_consts[366])))
	awL = m.Env.PyDict_SetItem(m, bR, awJ, awK)
	a = m.M
	if awL < 0 {
		goto hD
	}
	LM = m.G1
	awM = *(*int32)(unsafe.Add(a, uint32(LM)+uint32(_consts[140])))
	awN = *(*int32)(unsafe.Add(a, uint32(LM)+uint32(_consts[102])))
	awO = m.Env.PyDict_SetItem(m, bR, awM, awN)
	a = m.M
	if awO < 0 {
		goto hD
	}
	k0 = m.G1
	LN = 0
	awP = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[367])))
	awQ = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[113])))
	awR = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[1])))
	awS = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[368])))
	dd = Fn8730(m, k0+894736, LN, awP, LN, awQ, awR, awS)
	a = m.M
	if dd != 0 {
		goto ol
	}
	LO = 0
	r = LO
	s = bR
	t = LO
	u = b
	v = sS
	goto b
hD:
	ZE = 0
	r = ZE
	s = bR
	t = ZE
	u = b
	v = sS
	goto b
ol:
	awT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dd)+76)) = bR
	k1 = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < k1 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = k1 + 1
	if k1 == 1073741823 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = k1
	if k1 != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
bD:
	awU = *(*int32)(unsafe.Add(a, uint32(e)))
	awV = m.G16
	awW = m.G1
	LP = *(*int32)(unsafe.Add(a, uint32(awW)+uint32(_consts[369])))
	if awU != awV {
		goto om
	}
	awX = m.Env.PyDict_SetItem(m, b, LP, dd)
	a = m.M
	LQ = awX
on:
	LR = 0
	if LR <= LQ {
		goto oo
	}
	C = 0
	D = dd
	E = b
	F = 1273
	G = LR
	goto e
om:
	awY = m.Env.PyObject_SetItem(m, b, LP, dd)
	a = m.M
	LQ = awY
	goto on
oo:
	LS = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < LS {
		goto hE
	}
	LT = LS + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = LT
	if LT != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
hE:
	de = m.Env.PyDict_New(m)
	a = m.M
	if de == 0 {
		ad = 0
		ae = 1284
		goto m
	}
	LU = 0
	LV = m.G1
	awZ = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[152])))
	aw0 = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[370])))
	aw1 = m.Env.PyDict_SetItem(m, de, awZ, aw0)
	a = m.M
	if aw1 < LU {
		u8 = LU
		goto bE
	}
	LW = 0
	LX = m.G1
	aw2 = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[140])))
	aw3 = *(*int32)(unsafe.Add(a, uint32(LX)+uint32(_consts[102])))
	aw4 = m.Env.PyDict_SetItem(m, de, aw2, aw3)
	a = m.M
	if aw4 < LW {
		u8 = LW
		goto bE
	}
	p3 = 0
	k2 = m.G1
	aw5 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[371])))
	aw6 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[113])))
	aw7 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[1])))
	aw8 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[372])))
	df = Fn8730(m, k2+894752, p3, aw5, p3, aw6, aw7, aw8)
	a = m.M
	if df == p3 {
		u8 = p3
		goto bE
	}
	aw9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(df)+76)) = de
	k3 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < k3 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = k3 + 1
	if k3 == 1073741823 {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = k3
	if k3 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bF:
	axa = *(*int32)(unsafe.Add(a, uint32(e)))
	axb = m.G16
	axc = m.G1
	LY = *(*int32)(unsafe.Add(a, uint32(axc)+uint32(_consts[373])))
	if axa != axb {
		goto op
	}
	axd = m.Env.PyDict_SetItem(m, b, LY, df)
	a = m.M
	LZ = axd
oq:
	L0 = 0
	if L0 <= LZ {
		goto or
	}
	r = 0
	s = df
	t = L0
	u = b
	v = 1284
	goto b
bE:
	y = de
	z = b
	A = 1284
	B = u8
	goto d
op:
	axe = m.Env.PyObject_SetItem(m, b, LY, df)
	a = m.M
	LZ = axe
	goto oq
or:
	L3 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < L3 {
		goto hF
	}
	L5 = L3 + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = L5
	if L5 != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
hF:
	sT = 1300
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		ab = sT
		goto k
	}
	L7 = m.G1
	axf = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[152])))
	axg = *(*int32)(unsafe.Add(a, uint32(L7)+uint32(_consts[374])))
	axh = m.Env.PyDict_SetItem(m, bS, axf, axg)
	a = m.M
	if axh < 0 {
		goto hG
	}
	Ma = m.G1
	axi = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[140])))
	axj = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[102])))
	axk = m.Env.PyDict_SetItem(m, bS, axi, axj)
	a = m.M
	if axk < 0 {
		goto hG
	}
	k4 = m.G1
	Mb = 0
	axl = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[375])))
	axm = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[113])))
	axn = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[1])))
	axo = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[376])))
	dg = Fn8730(m, k4+894768, Mb, axl, Mb, axm, axn, axo)
	a = m.M
	if dg != 0 {
		goto os
	}
	Mc = 0
	r = Mc
	s = bS
	t = Mc
	u = b
	v = sT
	goto b
hG:
	ZD = 0
	r = ZD
	s = bS
	t = ZD
	u = b
	v = sT
	goto b
os:
	axp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dg)+76)) = bS
	k5 = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < k5 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = k5 + 1
	if k5 == 1073741823 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = k5
	if k5 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
bG:
	axq = *(*int32)(unsafe.Add(a, uint32(e)))
	axr = m.G16
	axs = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(axs)+uint32(_consts[377])))
	if axq != axr {
		goto ot
	}
	axt = m.Env.PyDict_SetItem(m, b, Md, dg)
	a = m.M
	Me = axt
ou:
	Mf = 0
	if Mf <= Me {
		goto ov
	}
	C = 0
	D = dg
	E = b
	F = 1300
	G = Mf
	goto e
ot:
	axu = m.Env.PyObject_SetItem(m, b, Md, dg)
	a = m.M
	Me = axu
	goto ou
ov:
	Mg = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < Mg {
		goto hH
	}
	Mh = Mg + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = Mh
	if Mh != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
hH:
	dh = m.Env.PyDict_New(m)
	a = m.M
	if dh == 0 {
		ad = 0
		ae = 1314
		goto m
	}
	Mi = 0
	Mj = m.G1
	axv = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[152])))
	axw = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[378])))
	axx = m.Env.PyDict_SetItem(m, dh, axv, axw)
	a = m.M
	if axx < Mi {
		u7 = Mi
		goto bH
	}
	Mk = 0
	Ml = m.G1
	axy = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[140])))
	axz = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[102])))
	axA = m.Env.PyDict_SetItem(m, dh, axy, axz)
	a = m.M
	if axA < Mk {
		u7 = Mk
		goto bH
	}
	p4 = 0
	k6 = m.G1
	axB = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[379])))
	axC = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[113])))
	axD = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[1])))
	axE = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[380])))
	di = Fn8730(m, k6+894784, p4, axB, p4, axC, axD, axE)
	a = m.M
	if di == p4 {
		u7 = p4
		goto bH
	}
	axF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, di)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(di)+76)) = dh
	k7 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < k7 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = k7 + 1
	if k7 == 1073741823 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = k7
	if k7 != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bI:
	axG = *(*int32)(unsafe.Add(a, uint32(e)))
	axH = m.G16
	axI = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(axI)+uint32(_consts[381])))
	if axG != axH {
		goto ow
	}
	axJ = m.Env.PyDict_SetItem(m, b, Mm, di)
	a = m.M
	Mn = axJ
ox:
	Mo = 0
	if Mo <= Mn {
		goto oy
	}
	r = 0
	s = di
	t = Mo
	u = b
	v = 1314
	goto b
bH:
	y = dh
	z = b
	A = 1314
	B = u7
	goto d
ow:
	axK = m.Env.PyObject_SetItem(m, b, Mm, di)
	a = m.M
	Mn = axK
	goto ox
oy:
	Mp = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < Mp {
		goto hI
	}
	Mq = Mp + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = Mq
	if Mq != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
hI:
	sU = 1377
	bT = m.Env.PyDict_New(m)
	a = m.M
	if bT == 0 {
		ab = sU
		goto k
	}
	Mr = m.G1
	axL = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[152])))
	axM = *(*int32)(unsafe.Add(a, uint32(Mr)+uint32(_consts[378])))
	axN = m.Env.PyDict_SetItem(m, bT, axL, axM)
	a = m.M
	if axN < 0 {
		goto hJ
	}
	Ms = m.G1
	axO = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[140])))
	axP = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[101])))
	axQ = m.Env.PyDict_SetItem(m, bT, axO, axP)
	a = m.M
	if axQ < 0 {
		goto hJ
	}
	k8 = m.G1
	Mt = 0
	axR = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[382])))
	axS = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[113])))
	axT = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[1])))
	axU = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[383])))
	dj = Fn8730(m, k8+894800, Mt, axR, Mt, axS, axT, axU)
	a = m.M
	if dj != 0 {
		goto oz
	}
	Mu = 0
	r = Mu
	s = bT
	t = Mu
	u = b
	v = sU
	goto b
hJ:
	ZC = 0
	r = ZC
	s = bT
	t = ZC
	u = b
	v = sU
	goto b
oz:
	axV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dj)+76)) = bT
	k9 = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < k9 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = k9 + 1
	if k9 == 1073741823 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = k9
	if k9 != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
bJ:
	axW = *(*int32)(unsafe.Add(a, uint32(e)))
	axX = m.G16
	axY = m.G1
	Mv = *(*int32)(unsafe.Add(a, uint32(axY)+uint32(_consts[384])))
	if axW != axX {
		goto oA
	}
	axZ = m.Env.PyDict_SetItem(m, b, Mv, dj)
	a = m.M
	Mw = axZ
oB:
	Mx = 0
	if Mx <= Mw {
		goto oC
	}
	C = 0
	D = dj
	E = b
	F = 1377
	G = Mx
	goto e
oA:
	ax0 = m.Env.PyObject_SetItem(m, b, Mv, dj)
	a = m.M
	Mw = ax0
	goto oB
oC:
	My = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < My {
		goto hK
	}
	Mz = My + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = Mz
	if Mz != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
hK:
	dk = m.Env.PyDict_New(m)
	a = m.M
	if dk == 0 {
		ad = 0
		ae = 1392
		goto m
	}
	MA = 0
	MB = m.G1
	ax1 = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[152])))
	ax2 = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[385])))
	ax3 = m.Env.PyDict_SetItem(m, dk, ax1, ax2)
	a = m.M
	if ax3 < MA {
		u6 = MA
		goto bK
	}
	MC = 0
	MD = m.G1
	ax4 = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[140])))
	ax5 = *(*int32)(unsafe.Add(a, uint32(MD)+uint32(_consts[102])))
	ax6 = m.Env.PyDict_SetItem(m, dk, ax4, ax5)
	a = m.M
	if ax6 < MC {
		u6 = MC
		goto bK
	}
	p5 = 0
	la = m.G1
	ax7 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[386])))
	ax8 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[113])))
	ax9 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[1])))
	aya = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[387])))
	dl = Fn8730(m, la+894816, p5, ax7, p5, ax8, ax9, aya)
	a = m.M
	if dl == p5 {
		u6 = p5
		goto bK
	}
	ayb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dl)+76)) = dk
	lb = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < lb {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = lb + 1
	if lb == 1073741823 {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = lb
	if lb != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bL:
	ayc = *(*int32)(unsafe.Add(a, uint32(e)))
	ayd = m.G16
	aye = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(aye)+uint32(_consts[388])))
	if ayc != ayd {
		goto oD
	}
	ayf = m.Env.PyDict_SetItem(m, b, ME, dl)
	a = m.M
	MF = ayf
oE:
	MG = 0
	if MG <= MF {
		goto oF
	}
	r = 0
	s = dl
	t = MG
	u = b
	v = 1392
	goto b
bK:
	y = dk
	z = b
	A = 1392
	B = u6
	goto d
oD:
	ayg = m.Env.PyObject_SetItem(m, b, ME, dl)
	a = m.M
	MF = ayg
	goto oE
oF:
	MH = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < MH {
		goto hL
	}
	MI = MH + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = MI
	if MI != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
hL:
	sV = 1409
	bU = m.Env.PyDict_New(m)
	a = m.M
	if bU == 0 {
		ab = sV
		goto k
	}
	MJ = m.G1
	ayh = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[152])))
	ayi = *(*int32)(unsafe.Add(a, uint32(MJ)+uint32(_consts[389])))
	ayj = m.Env.PyDict_SetItem(m, bU, ayh, ayi)
	a = m.M
	if ayj < 0 {
		goto hM
	}
	MK = m.G1
	ayk = *(*int32)(unsafe.Add(a, uint32(MK)+uint32(_consts[140])))
	ayl = *(*int32)(unsafe.Add(a, uint32(MK)+uint32(_consts[102])))
	aym = m.Env.PyDict_SetItem(m, bU, ayk, ayl)
	a = m.M
	if aym < 0 {
		goto hM
	}
	lc = m.G1
	ML = 0
	ayn = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[390])))
	ayo = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[113])))
	ayp = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[1])))
	ayq = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[391])))
	dm = Fn8730(m, lc+894832, ML, ayn, ML, ayo, ayp, ayq)
	a = m.M
	if dm != 0 {
		goto oG
	}
	MM = 0
	r = MM
	s = bU
	t = MM
	u = b
	v = sV
	goto b
hM:
	ZB = 0
	r = ZB
	s = bU
	t = ZB
	u = b
	v = sV
	goto b
oG:
	ayr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dm)+76)) = bU
	ld = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ld {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ld + 1
	if ld == 1073741823 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = ld
	if ld != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
bM:
	ays = *(*int32)(unsafe.Add(a, uint32(e)))
	ayt = m.G16
	ayu = m.G1
	MN = *(*int32)(unsafe.Add(a, uint32(ayu)+uint32(_consts[392])))
	if ays != ayt {
		goto oH
	}
	ayv = m.Env.PyDict_SetItem(m, b, MN, dm)
	a = m.M
	MO = ayv
oI:
	MP = 0
	if MP <= MO {
		goto oJ
	}
	C = 0
	D = dm
	E = b
	F = 1409
	G = MP
	goto e
oH:
	ayw = m.Env.PyObject_SetItem(m, b, MN, dm)
	a = m.M
	MO = ayw
	goto oI
oJ:
	MQ = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < MQ {
		goto hN
	}
	MR = MQ + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = MR
	if MR != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
hN:
	dn = m.Env.PyDict_New(m)
	a = m.M
	if dn == 0 {
		ad = 0
		ae = 1431
		goto m
	}
	MS = 0
	MT = m.G1
	ayx = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[393])))
	ayy = *(*int32)(unsafe.Add(a, uint32(MT)+uint32(_consts[394])))
	ayz = m.Env.PyDict_SetItem(m, dn, ayx, ayy)
	a = m.M
	if ayz < MS {
		u5 = MS
		goto bN
	}
	MU = 0
	MV = m.G1
	ayA = *(*int32)(unsafe.Add(a, uint32(MV)+uint32(_consts[140])))
	ayB = *(*int32)(unsafe.Add(a, uint32(MV)+uint32(_consts[102])))
	ayC = m.Env.PyDict_SetItem(m, dn, ayA, ayB)
	a = m.M
	if ayC < MU {
		u5 = MU
		goto bN
	}
	p6 = 0
	le = m.G1
	ayD = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[395])))
	ayE = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[113])))
	ayF = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[1])))
	ayG = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[396])))
	do = Fn8730(m, le+894848, p6, ayD, p6, ayE, ayF, ayG)
	a = m.M
	if do == p6 {
		u5 = p6
		goto bN
	}
	ayH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(do)+76)) = dn
	lf = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < lf {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = lf + 1
	if lf == 1073741823 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = lf
	if lf != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
bO:
	ayI = *(*int32)(unsafe.Add(a, uint32(e)))
	ayJ = m.G16
	ayK = m.G1
	MW = *(*int32)(unsafe.Add(a, uint32(ayK)+uint32(_consts[397])))
	if ayI != ayJ {
		goto oK
	}
	ayL = m.Env.PyDict_SetItem(m, b, MW, do)
	a = m.M
	MX = ayL
oL:
	MY = 0
	if MY <= MX {
		goto oM
	}
	r = 0
	s = do
	t = MY
	u = b
	v = 1431
	goto b
bN:
	y = dn
	z = b
	A = 1431
	B = u5
	goto d
oK:
	ayM = m.Env.PyObject_SetItem(m, b, MW, do)
	a = m.M
	MX = ayM
	goto oL
oM:
	MZ = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < MZ {
		goto hO
	}
	M0 = MZ + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = M0
	if M0 != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
hO:
	sW = 1467
	bV = m.Env.PyDict_New(m)
	a = m.M
	if bV == 0 {
		ab = sW
		goto k
	}
	M1 = m.G1
	ayN = *(*int32)(unsafe.Add(a, uint32(M1)+uint32(_consts[152])))
	ayO = *(*int32)(unsafe.Add(a, uint32(M1)+uint32(_consts[398])))
	ayP = m.Env.PyDict_SetItem(m, bV, ayN, ayO)
	a = m.M
	if ayP < 0 {
		goto hP
	}
	M2 = m.G1
	ayQ = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[140])))
	ayR = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[102])))
	ayS = m.Env.PyDict_SetItem(m, bV, ayQ, ayR)
	a = m.M
	if ayS < 0 {
		goto hP
	}
	lg = m.G1
	M3 = 0
	ayT = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[399])))
	ayU = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[113])))
	ayV = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[1])))
	ayW = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[400])))
	dp = Fn8730(m, lg+894864, M3, ayT, M3, ayU, ayV, ayW)
	a = m.M
	if dp != 0 {
		goto oN
	}
	M4 = 0
	r = M4
	s = bV
	t = M4
	u = b
	v = sW
	goto b
hP:
	ZA = 0
	r = ZA
	s = bV
	t = ZA
	u = b
	v = sW
	goto b
oN:
	ayX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dp)+76)) = bV
	lh = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < lh {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = lh + 1
	if lh == 1073741823 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = lh
	if lh != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
bP:
	ayY = *(*int32)(unsafe.Add(a, uint32(e)))
	ayZ = m.G16
	ay0 = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(ay0)+uint32(_consts[401])))
	if ayY != ayZ {
		goto oO
	}
	ay1 = m.Env.PyDict_SetItem(m, b, M5, dp)
	a = m.M
	M6 = ay1
oP:
	M7 = 0
	if M7 <= M6 {
		goto oQ
	}
	C = 0
	D = dp
	E = b
	F = 1467
	G = M7
	goto e
oO:
	ay2 = m.Env.PyObject_SetItem(m, b, M5, dp)
	a = m.M
	M6 = ay2
	goto oP
oQ:
	M8 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < M8 {
		goto hQ
	}
	M9 = M8 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = M9
	if M9 != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
hQ:
	bW = m.Env.PyDict_New(m)
	a = m.M
	if bW == 0 {
		ad = 0
		ae = 1510
		goto m
	}
	Na = 0
	Nb = m.G1
	ay3 = *(*int32)(unsafe.Add(a, uint32(Nb)+uint32(_consts[152])))
	ay4 = *(*int32)(unsafe.Add(a, uint32(Nb)+uint32(_consts[398])))
	ay5 = m.Env.PyDict_SetItem(m, bW, ay3, ay4)
	a = m.M
	if ay5 < Na {
		qA = Na
		goto V
	}
	Nc = 0
	Nd = m.G1
	ay6 = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[402])))
	ay7 = *(*int32)(unsafe.Add(a, uint32(Nd)+uint32(_consts[403])))
	ay8 = m.Env.PyDict_SetItem(m, bW, ay6, ay7)
	a = m.M
	if ay8 < Nc {
		qA = Nc
		goto V
	}
	Ne = 0
	Nf = m.G1
	ay9 = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[140])))
	aza = *(*int32)(unsafe.Add(a, uint32(Nf)+uint32(_consts[201])))
	azb = m.Env.PyDict_SetItem(m, bW, ay9, aza)
	a = m.M
	if azb < Ne {
		qA = Ne
		goto V
	}
	p7 = 0
	li = m.G1
	azc = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[404])))
	azd = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[113])))
	aze = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[1])))
	azf = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[405])))
	dq = Fn8730(m, li+894880, p7, azc, p7, azd, aze, azf)
	a = m.M
	if dq == p7 {
		qA = p7
		goto V
	}
	azg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dq)+76)) = bW
	lj = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < lj {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = lj + 1
	if lj == 1073741823 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = lj
	if lj != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
bQ:
	azh = *(*int32)(unsafe.Add(a, uint32(e)))
	azi = m.G16
	azj = m.G1
	Ng = *(*int32)(unsafe.Add(a, uint32(azj)+uint32(_consts[406])))
	if azh != azi {
		goto oR
	}
	azk = m.Env.PyDict_SetItem(m, b, Ng, dq)
	a = m.M
	Nh = azk
oS:
	Ni = 0
	if Ni <= Nh {
		goto oT
	}
	Nj = 0
	o4 = Nj
	o5 = dq
	o6 = Nj
	o7 = Ni
	o8 = b
	o9 = 1510
	goto J
V:
	y = bW
	z = b
	A = 1510
	B = qA
	goto d
oR:
	azl = m.Env.PyObject_SetItem(m, b, Ng, dq)
	a = m.M
	Nh = azl
	goto oS
oT:
	Nk = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < Nk {
		goto hR
	}
	Nl = Nk + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = Nl
	if Nl != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
hR:
	sX = 1555
	bX = m.Env.PyDict_New(m)
	a = m.M
	if bX == 0 {
		J = sX
		goto f
	}
	Nm = m.G1
	azm = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[152])))
	azn = *(*int32)(unsafe.Add(a, uint32(Nm)+uint32(_consts[407])))
	azo = m.Env.PyDict_SetItem(m, bX, azm, azn)
	a = m.M
	if azo < 0 {
		goto hS
	}
	Nn = m.G1
	azp = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[140])))
	azq = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[102])))
	azr = m.Env.PyDict_SetItem(m, bX, azp, azq)
	a = m.M
	if azr < 0 {
		goto hS
	}
	lk = m.G1
	No = 0
	azs = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[408])))
	azt = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[113])))
	azu = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[1])))
	azv = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[409])))
	dr = Fn8730(m, lk+894896, No, azs, No, azt, azu, azv)
	a = m.M
	if dr != 0 {
		goto oU
	}
	Np = 0
	r = Np
	s = bX
	t = Np
	u = b
	v = sX
	goto b
W:
	u4 = 0
	o4 = u4
	o5 = u4
	o6 = u4
	o7 = qy
	o8 = b
	o9 = qz
	goto J
f:
	qy = 0
	qz = J
	goto W
hS:
	Zz = 0
	r = Zz
	s = bX
	t = Zz
	u = b
	v = sX
	goto b
oU:
	azw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dr)+76)) = bX
	ll = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < ll {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ll + 1
	if ll == 1073741823 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = ll
	if ll != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
bR:
	azx = *(*int32)(unsafe.Add(a, uint32(e)))
	azy = m.G16
	azz = m.G1
	Nq = *(*int32)(unsafe.Add(a, uint32(azz)+uint32(_consts[410])))
	if azx != azy {
		goto oV
	}
	azA = m.Env.PyDict_SetItem(m, b, Nq, dr)
	a = m.M
	Nr = azA
oW:
	Ns = 0
	if Ns <= Nr {
		goto oX
	}
	C = 0
	D = dr
	E = b
	F = 1555
	G = Ns
	goto e
oV:
	azB = m.Env.PyObject_SetItem(m, b, Nq, dr)
	a = m.M
	Nr = azB
	goto oW
oX:
	Nt = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < Nt {
		goto hT
	}
	Nu = Nt + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = Nu
	if Nu != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
hT:
	ds = m.Env.PyDict_New(m)
	a = m.M
	if ds == 0 {
		qy = 0
		qz = 1570
		goto W
	}
	Nv = 0
	Nw = m.G1
	azC = *(*int32)(unsafe.Add(a, uint32(Nw)+uint32(_consts[152])))
	azD = *(*int32)(unsafe.Add(a, uint32(Nw)+uint32(_consts[411])))
	azE = m.Env.PyDict_SetItem(m, ds, azC, azD)
	a = m.M
	if azE < Nv {
		u3 = Nv
		goto bS
	}
	Nx = 0
	Ny = m.G1
	azF = *(*int32)(unsafe.Add(a, uint32(Ny)+uint32(_consts[140])))
	azG = *(*int32)(unsafe.Add(a, uint32(Ny)+uint32(_consts[102])))
	azH = m.Env.PyDict_SetItem(m, ds, azF, azG)
	a = m.M
	if azH < Nx {
		u3 = Nx
		goto bS
	}
	p8 = 0
	lm = m.G1
	azI = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[412])))
	azJ = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[113])))
	azK = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[1])))
	azL = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[413])))
	dt = Fn8730(m, lm+894912, p8, azI, p8, azJ, azK, azL)
	a = m.M
	if dt == p8 {
		u3 = p8
		goto bS
	}
	azM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dt)+76)) = ds
	ln = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ln {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ln + 1
	if ln == 1073741823 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ln
	if ln != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
bT:
	azN = *(*int32)(unsafe.Add(a, uint32(e)))
	azO = m.G16
	azP = m.G1
	Nz = *(*int32)(unsafe.Add(a, uint32(azP)+uint32(_consts[414])))
	if azN != azO {
		goto oY
	}
	azQ = m.Env.PyDict_SetItem(m, b, Nz, dt)
	a = m.M
	NA = azQ
oZ:
	NB = 0
	if NB <= NA {
		goto o0
	}
	NC = 0
	o4 = NC
	o5 = dt
	o6 = NC
	o7 = NB
	o8 = b
	o9 = 1570
	goto J
bS:
	y = ds
	z = b
	A = 1570
	B = u3
	goto d
oY:
	azR = m.Env.PyObject_SetItem(m, b, Nz, dt)
	a = m.M
	NA = azR
	goto oZ
o0:
	ND = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < ND {
		goto hU
	}
	NE = ND + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = NE
	if NE != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
hU:
	sY = 1589
	bY = m.Env.PyDict_New(m)
	a = m.M
	if bY == 0 {
		J = sY
		goto f
	}
	NF = m.G1
	azS = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[152])))
	azT = *(*int32)(unsafe.Add(a, uint32(NF)+uint32(_consts[415])))
	azU = m.Env.PyDict_SetItem(m, bY, azS, azT)
	a = m.M
	if azU < 0 {
		goto hV
	}
	NG = m.G1
	azV = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[140])))
	azW = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[102])))
	azX = m.Env.PyDict_SetItem(m, bY, azV, azW)
	a = m.M
	if azX < 0 {
		goto hV
	}
	lo = m.G1
	NH = 0
	azY = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[416])))
	azZ = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[113])))
	az0 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[1])))
	az1 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[417])))
	du = Fn8730(m, lo+894928, NH, azY, NH, azZ, az0, az1)
	a = m.M
	if du != 0 {
		goto o1
	}
	NI = 0
	r = NI
	s = bY
	t = NI
	u = b
	v = sY
	goto b
hV:
	Zy = 0
	r = Zy
	s = bY
	t = Zy
	u = b
	v = sY
	goto b
o1:
	az2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, du)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(du)+76)) = bY
	lp = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < lp {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = lp + 1
	if lp == 1073741823 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = lp
	if lp != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
bU:
	az3 = *(*int32)(unsafe.Add(a, uint32(e)))
	az4 = m.G16
	az5 = m.G1
	NJ = *(*int32)(unsafe.Add(a, uint32(az5)+uint32(_consts[418])))
	if az3 != az4 {
		goto o2
	}
	az6 = m.Env.PyDict_SetItem(m, b, NJ, du)
	a = m.M
	NK = az6
o3:
	NL = 0
	if NL <= NK {
		goto o4
	}
	C = 0
	D = du
	E = b
	F = 1589
	G = NL
	goto e
o2:
	az7 = m.Env.PyObject_SetItem(m, b, NJ, du)
	a = m.M
	NK = az7
	goto o3
o4:
	NM = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < NM {
		goto hW
	}
	NN = NM + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = NN
	if NN != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
hW:
	dv = m.Env.PyDict_New(m)
	a = m.M
	if dv == 0 {
		qy = 0
		qz = 1604
		goto W
	}
	NO = 0
	NP = m.G1
	az8 = *(*int32)(unsafe.Add(a, uint32(NP)+uint32(_consts[152])))
	az9 = *(*int32)(unsafe.Add(a, uint32(NP)+uint32(_consts[419])))
	aAa = m.Env.PyDict_SetItem(m, dv, az8, az9)
	a = m.M
	if aAa < NO {
		u2 = NO
		goto bV
	}
	NQ = 0
	NR = m.G1
	aAb = *(*int32)(unsafe.Add(a, uint32(NR)+uint32(_consts[140])))
	aAc = *(*int32)(unsafe.Add(a, uint32(NR)+uint32(_consts[102])))
	aAd = m.Env.PyDict_SetItem(m, dv, aAb, aAc)
	a = m.M
	if aAd < NQ {
		u2 = NQ
		goto bV
	}
	p9 = 0
	lq = m.G1
	aAe = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[420])))
	aAf = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[113])))
	aAg = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[1])))
	aAh = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[421])))
	dw = Fn8730(m, lq+894944, p9, aAe, p9, aAf, aAg, aAh)
	a = m.M
	if dw == p9 {
		u2 = p9
		goto bV
	}
	aAi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dw)+76)) = dv
	lr = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < lr {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = lr + 1
	if lr == 1073741823 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = lr
	if lr != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
bW:
	aAj = *(*int32)(unsafe.Add(a, uint32(e)))
	aAk = m.G16
	aAl = m.G1
	NS = *(*int32)(unsafe.Add(a, uint32(aAl)+uint32(_consts[422])))
	if aAj != aAk {
		goto o5
	}
	aAm = m.Env.PyDict_SetItem(m, b, NS, dw)
	a = m.M
	NT = aAm
o6:
	NU = 0
	if NU <= NT {
		goto o7
	}
	NV = 0
	o4 = NV
	o5 = dw
	o6 = NV
	o7 = NU
	o8 = b
	o9 = 1604
	goto J
bV:
	y = dv
	z = b
	A = 1604
	B = u2
	goto d
o5:
	aAn = m.Env.PyObject_SetItem(m, b, NS, dw)
	a = m.M
	NT = aAn
	goto o6
o7:
	NW = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < NW {
		goto hX
	}
	NX = NW + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = NX
	if NX != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
hX:
	dx = m.Env.PyDict_New(m)
	a = m.M
	if dx == 0 {
		qy = 0
		qz = 1655
		goto W
	}
	NY = 0
	NZ = m.G1
	aAo = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[423])))
	aAp = *(*int32)(unsafe.Add(a, uint32(NZ)+uint32(_consts[424])))
	aAq = m.Env.PyDict_SetItem(m, dx, aAo, aAp)
	a = m.M
	if aAq < NY {
		u1 = NY
		goto bX
	}
	N0 = 0
	N1 = m.G1
	aAr = *(*int32)(unsafe.Add(a, uint32(N1)+uint32(_consts[140])))
	aAs = *(*int32)(unsafe.Add(a, uint32(N1)+uint32(_consts[425])))
	aAt = m.Env.PyDict_SetItem(m, dx, aAr, aAs)
	a = m.M
	if aAt < N0 {
		u1 = N0
		goto bX
	}
	sZ = 0
	ls = m.G1
	aAu = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[426])))
	aAv = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[113])))
	aAw = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[1])))
	aAx = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[427])))
	gH = Fn8730(m, ls+894960, 1, aAu, sZ, aAv, aAw, aAx)
	a = m.M
	if gH == sZ {
		u1 = sZ
		goto bX
	}
	aAy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gH)+76)) = dx
	lt = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lt {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = lt + 1
	if lt == 1073741823 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = lt
	if lt != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bY:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	aAz = m.G1
	aAA = *(*int32)(unsafe.Add(a, uint32(aAz)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gH
	gI = Fn8729(m, aAA, c+52, -2147483647)
	a = m.M
	N2 = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < N2 {
		goto hY
	}
	N3 = N2 + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = N3
	if N3 != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
hY:
	if gI != 0 {
		goto o8
	}
	s0 = 0
	r = s0
	s = s0
	t = s0
	u = b
	v = 1655
	goto b
bX:
	qx = 0
	au = u1
	av = qx
	aw = qx
	ax = b
	ay = qx
	az = qx
	aA = 1655
	ah = dx
	goto p
o8:
	aAB = *(*int32)(unsafe.Add(a, uint32(e)))
	aAC = m.G16
	aAD = m.G1
	N4 = *(*int32)(unsafe.Add(a, uint32(aAD)+uint32(_consts[428])))
	if aAB != aAC {
		goto o9
	}
	aAE = m.Env.PyDict_SetItem(m, b, N4, gI)
	a = m.M
	N5 = aAE
pa:
	if 0 <= N5 {
		goto pb
	}
	N6 = 0
	r = N6
	s = gI
	t = N6
	u = b
	v = 1655
	goto b
o9:
	aAF = m.Env.PyObject_SetItem(m, b, N4, gI)
	a = m.M
	N5 = aAF
	goto pa
pb:
	N7 = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < N7 {
		goto hZ
	}
	N8 = N7 + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = N8
	if N8 != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
hZ:
	s1 = 1663
	dy = m.Env.PyDict_New(m)
	a = m.M
	if dy == 0 {
		J = s1
		goto f
	}
	N9 = m.G1
	aAG = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[429])))
	aAH = *(*int32)(unsafe.Add(a, uint32(N9)+uint32(_consts[430])))
	aAI = m.Env.PyDict_SetItem(m, dy, aAG, aAH)
	a = m.M
	if aAI < 0 {
		goto bZ
	}
	Oa = m.G1
	aAJ = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[140])))
	aAK = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[102])))
	aAL = m.Env.PyDict_SetItem(m, dy, aAJ, aAK)
	a = m.M
	if aAL < 0 {
		goto bZ
	}
	lu = m.G1
	s2 = 0
	aAM = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[431])))
	aAN = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[113])))
	aAO = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[1])))
	aAP = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[432])))
	dz = Fn8730(m, lu+894976, s2, aAM, s2, aAN, aAO, aAP)
	a = m.M
	if dz == s2 {
		goto bZ
	}
	aAQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dz)+76)) = dy
	lv = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < lv {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = lv + 1
	if lv == 1073741823 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = lv
	if lv != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
b0:
	aAR = *(*int32)(unsafe.Add(a, uint32(e)))
	aAS = m.G16
	aAT = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(aAT)+uint32(_consts[433])))
	if aAR != aAS {
		goto pc
	}
	aAU = m.Env.PyDict_SetItem(m, b, Ob, dz)
	a = m.M
	Oc = aAU
pd:
	if 0 <= Oc {
		goto pe
	}
	lw = 0
	f = d
	g = c
	h = lw
	i = lw
	j = lw
	k = lw
	l = b
	n = lw
	o = dz
	p = s1
	goto a
bZ:
	Zx = 0
	r = Zx
	s = dy
	t = Zx
	u = b
	v = s1
	goto b
pc:
	aAV = m.Env.PyObject_SetItem(m, b, Ob, dz)
	a = m.M
	Oc = aAV
	goto pd
pe:
	Od = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Od {
		goto h0
	}
	Oe = Od + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = Oe
	if Oe != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
h0:
	s3 = 1688
	bZ = m.Env.PyDict_New(m)
	a = m.M
	if bZ == 0 {
		J = s3
		goto f
	}
	Of = m.G1
	aAW = *(*int32)(unsafe.Add(a, uint32(Of)+uint32(_consts[434])))
	aAX = *(*int32)(unsafe.Add(a, uint32(Of)+uint32(_consts[84])))
	aAY = m.Env.PyDict_SetItem(m, bZ, aAW, aAX)
	a = m.M
	if aAY < 0 {
		goto X
	}
	Og = m.G1
	aAZ = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[435])))
	aA0 = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[168])))
	aA1 = m.Env.PyDict_SetItem(m, bZ, aAZ, aA0)
	a = m.M
	if aA1 < 0 {
		goto X
	}
	Oh = m.G1
	aA2 = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[140])))
	aA3 = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[168])))
	aA4 = m.Env.PyDict_SetItem(m, bZ, aA2, aA3)
	a = m.M
	if aA4 < 0 {
		goto X
	}
	lx = m.G1
	s4 = 0
	aA5 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[436])))
	aA6 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[113])))
	aA7 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[1])))
	aA8 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[437])))
	dA = Fn8730(m, lx+894992, s4, aA5, s4, aA6, aA7, aA8)
	a = m.M
	if dA == s4 {
		goto X
	}
	aA9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dA)+76)) = bZ
	ly = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ly {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ly + 1
	if ly == 1073741823 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ly
	if ly != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
b1:
	aBa = *(*int32)(unsafe.Add(a, uint32(e)))
	aBb = m.G16
	aBc = m.G1
	Oi = *(*int32)(unsafe.Add(a, uint32(aBc)+uint32(_consts[438])))
	if aBa != aBb {
		goto pf
	}
	aBd = m.Env.PyDict_SetItem(m, b, Oi, dA)
	a = m.M
	Oj = aBd
pg:
	if 0 <= Oj {
		goto ph
	}
	Ok = 0
	r = Ok
	s = dA
	t = Ok
	u = b
	v = s3
	goto b
X:
	oL = 0
	f = d
	g = c
	h = oL
	i = oL
	j = oL
	k = oL
	l = b
	n = oL
	o = bZ
	p = s3
	goto a
pf:
	aBe = m.Env.PyObject_SetItem(m, b, Oi, dA)
	a = m.M
	Oj = aBe
	goto pg
ph:
	Ol = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Ol {
		goto h1
	}
	Om = Ol + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = Om
	if Om != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
h1:
	s5 = 1710
	dB = m.Env.PyDict_New(m)
	a = m.M
	if dB == 0 {
		J = s5
		goto f
	}
	On = m.G1
	aBf = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[152])))
	aBg = *(*int32)(unsafe.Add(a, uint32(On)+uint32(_consts[439])))
	aBh = m.Env.PyDict_SetItem(m, dB, aBf, aBg)
	a = m.M
	if aBh < 0 {
		goto b2
	}
	Oo = m.G1
	aBi = *(*int32)(unsafe.Add(a, uint32(Oo)+uint32(_consts[140])))
	aBj = *(*int32)(unsafe.Add(a, uint32(Oo)+uint32(_consts[102])))
	aBk = m.Env.PyDict_SetItem(m, dB, aBi, aBj)
	a = m.M
	if aBk < 0 {
		goto b2
	}
	lz = m.G1
	s6 = 0
	aBl = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[440])))
	aBm = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[113])))
	aBn = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[1])))
	aBo = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[441])))
	dC = Fn8730(m, lz+895008, s6, aBl, s6, aBm, aBn, aBo)
	a = m.M
	if dC == s6 {
		goto b2
	}
	aBp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dC)+76)) = dB
	lA = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < lA {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = lA + 1
	if lA == 1073741823 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = lA
	if lA != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
b3:
	aBq = *(*int32)(unsafe.Add(a, uint32(e)))
	aBr = m.G16
	aBs = m.G1
	Op = *(*int32)(unsafe.Add(a, uint32(aBs)+uint32(_consts[442])))
	if aBq != aBr {
		goto pi
	}
	aBt = m.Env.PyDict_SetItem(m, b, Op, dC)
	a = m.M
	Oq = aBt
pj:
	if 0 <= Oq {
		goto pk
	}
	lB = 0
	f = d
	g = c
	h = lB
	i = lB
	j = lB
	k = lB
	l = b
	n = lB
	o = dC
	p = s5
	goto a
b2:
	Zw = 0
	r = Zw
	s = dB
	t = Zw
	u = b
	v = s5
	goto b
pi:
	aBu = m.Env.PyObject_SetItem(m, b, Op, dC)
	a = m.M
	Oq = aBu
	goto pj
pk:
	Or = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < Or {
		goto h2
	}
	Os = Or + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = Os
	if Os != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
h2:
	s7 = 1721
	dD = m.Env.PyDict_New(m)
	a = m.M
	if dD == 0 {
		J = s7
		goto f
	}
	Ot = m.G1
	aBv = *(*int32)(unsafe.Add(a, uint32(Ot)+uint32(_consts[152])))
	aBw = *(*int32)(unsafe.Add(a, uint32(Ot)+uint32(_consts[443])))
	aBx = m.Env.PyDict_SetItem(m, dD, aBv, aBw)
	a = m.M
	if aBx < 0 {
		goto b4
	}
	Ou = m.G1
	aBy = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[140])))
	aBz = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[102])))
	aBA = m.Env.PyDict_SetItem(m, dD, aBy, aBz)
	a = m.M
	if aBA < 0 {
		goto b4
	}
	lC = m.G1
	s8 = 0
	aBB = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[444])))
	aBC = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[113])))
	aBD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[1])))
	aBE = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[445])))
	dE = Fn8730(m, lC+895024, s8, aBB, s8, aBC, aBD, aBE)
	a = m.M
	if dE == s8 {
		goto b4
	}
	aBF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dE)+76)) = dD
	lD = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < lD {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = lD + 1
	if lD == 1073741823 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = lD
	if lD != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
b5:
	aBG = *(*int32)(unsafe.Add(a, uint32(e)))
	aBH = m.G16
	aBI = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(aBI)+uint32(_consts[446])))
	if aBG != aBH {
		goto pl
	}
	aBJ = m.Env.PyDict_SetItem(m, b, Ov, dE)
	a = m.M
	Ow = aBJ
pm:
	if 0 <= Ow {
		goto pn
	}
	Ox = 0
	r = Ox
	s = dE
	t = Ox
	u = b
	v = s7
	goto b
b4:
	oK = 0
	f = d
	g = c
	h = oK
	i = oK
	j = oK
	k = oK
	l = b
	n = oK
	o = dD
	p = s7
	goto a
pl:
	aBK = m.Env.PyObject_SetItem(m, b, Ov, dE)
	a = m.M
	Ow = aBK
	goto pm
pn:
	Oy = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < Oy {
		goto h3
	}
	Oz = Oy + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = Oz
	if Oz != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
h3:
	s9 = 1732
	dF = m.Env.PyDict_New(m)
	a = m.M
	if dF == 0 {
		J = s9
		goto f
	}
	OA = m.G1
	aBL = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[152])))
	aBM = *(*int32)(unsafe.Add(a, uint32(OA)+uint32(_consts[447])))
	aBN = m.Env.PyDict_SetItem(m, dF, aBL, aBM)
	a = m.M
	if aBN < 0 {
		goto b6
	}
	OB = m.G1
	aBO = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[140])))
	aBP = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[102])))
	aBQ = m.Env.PyDict_SetItem(m, dF, aBO, aBP)
	a = m.M
	if aBQ < 0 {
		goto b6
	}
	lE = m.G1
	ta = 0
	aBR = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[448])))
	aBS = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[113])))
	aBT = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[1])))
	aBU = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[449])))
	dG = Fn8730(m, lE+895040, ta, aBR, ta, aBS, aBT, aBU)
	a = m.M
	if dG == ta {
		goto b6
	}
	aBV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dG)+76)) = dF
	lF = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < lF {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = lF + 1
	if lF == 1073741823 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = lF
	if lF != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
b7:
	aBW = *(*int32)(unsafe.Add(a, uint32(e)))
	aBX = m.G16
	aBY = m.G1
	OC = *(*int32)(unsafe.Add(a, uint32(aBY)+uint32(_consts[450])))
	if aBW != aBX {
		goto po
	}
	aBZ = m.Env.PyDict_SetItem(m, b, OC, dG)
	a = m.M
	OD = aBZ
pp:
	if 0 <= OD {
		goto pq
	}
	lG = 0
	f = d
	g = c
	h = lG
	i = lG
	j = lG
	k = lG
	l = b
	n = lG
	o = dG
	p = s9
	goto a
b6:
	Zv = 0
	r = Zv
	s = dF
	t = Zv
	u = b
	v = s9
	goto b
po:
	aB0 = m.Env.PyObject_SetItem(m, b, OC, dG)
	a = m.M
	OD = aB0
	goto pp
pq:
	OE = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < OE {
		goto h4
	}
	OF = OE + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = OF
	if OF != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
h4:
	tb = 1743
	dH = m.Env.PyDict_New(m)
	a = m.M
	if dH == 0 {
		J = tb
		goto f
	}
	OG = m.G1
	aB1 = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[152])))
	aB2 = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[451])))
	aB3 = m.Env.PyDict_SetItem(m, dH, aB1, aB2)
	a = m.M
	if aB3 < 0 {
		goto b8
	}
	OH = m.G1
	aB4 = *(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[140])))
	aB5 = *(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[102])))
	aB6 = m.Env.PyDict_SetItem(m, dH, aB4, aB5)
	a = m.M
	if aB6 < 0 {
		goto b8
	}
	lH = m.G1
	tc = 0
	aB7 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[452])))
	aB8 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[113])))
	aB9 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[1])))
	aCa = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[453])))
	dI = Fn8730(m, lH+895056, tc, aB7, tc, aB8, aB9, aCa)
	a = m.M
	if dI == tc {
		goto b8
	}
	aCb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+76)) = dH
	lI = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < lI {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = lI + 1
	if lI == 1073741823 {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = lI
	if lI != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
b9:
	aCc = *(*int32)(unsafe.Add(a, uint32(e)))
	aCd = m.G16
	aCe = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(aCe)+uint32(_consts[454])))
	if aCc != aCd {
		goto pr
	}
	aCf = m.Env.PyDict_SetItem(m, b, OI, dI)
	a = m.M
	OJ = aCf
ps:
	if 0 <= OJ {
		goto pt
	}
	OK = 0
	r = OK
	s = dI
	t = OK
	u = b
	v = tb
	goto b
b8:
	oJ = 0
	f = d
	g = c
	h = oJ
	i = oJ
	j = oJ
	k = oJ
	l = b
	n = oJ
	o = dH
	p = tb
	goto a
pr:
	aCg = m.Env.PyObject_SetItem(m, b, OI, dI)
	a = m.M
	OJ = aCg
	goto ps
pt:
	OL = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < OL {
		goto h5
	}
	OM = OL + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = OM
	if OM != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
h5:
	td = 1754
	dJ = m.Env.PyDict_New(m)
	a = m.M
	if dJ == 0 {
		J = td
		goto f
	}
	ON = m.G1
	aCh = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[152])))
	aCi = *(*int32)(unsafe.Add(a, uint32(ON)+uint32(_consts[455])))
	aCj = m.Env.PyDict_SetItem(m, dJ, aCh, aCi)
	a = m.M
	if aCj < 0 {
		goto ca
	}
	OO = m.G1
	aCk = *(*int32)(unsafe.Add(a, uint32(OO)+uint32(_consts[140])))
	aCl = *(*int32)(unsafe.Add(a, uint32(OO)+uint32(_consts[102])))
	aCm = m.Env.PyDict_SetItem(m, dJ, aCk, aCl)
	a = m.M
	if aCm < 0 {
		goto ca
	}
	lJ = m.G1
	te = 0
	aCn = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[456])))
	aCo = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[113])))
	aCp = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[1])))
	aCq = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[457])))
	dK = Fn8730(m, lJ+895072, te, aCn, te, aCo, aCp, aCq)
	a = m.M
	if dK == te {
		goto ca
	}
	aCr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dK)+76)) = dJ
	lK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < lK {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = lK + 1
	if lK == 1073741823 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(dJ))) = lK
	if lK != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
cb:
	aCs = *(*int32)(unsafe.Add(a, uint32(e)))
	aCt = m.G16
	aCu = m.G1
	OP = *(*int32)(unsafe.Add(a, uint32(aCu)+uint32(_consts[458])))
	if aCs != aCt {
		goto pu
	}
	aCv = m.Env.PyDict_SetItem(m, b, OP, dK)
	a = m.M
	OQ = aCv
pv:
	if 0 <= OQ {
		goto pw
	}
	lL = 0
	f = d
	g = c
	h = lL
	i = lL
	j = lL
	k = lL
	l = b
	n = lL
	o = dK
	p = td
	goto a
ca:
	Zu = 0
	r = Zu
	s = dJ
	t = Zu
	u = b
	v = td
	goto b
pu:
	aCw = m.Env.PyObject_SetItem(m, b, OP, dK)
	a = m.M
	OQ = aCw
	goto pv
pw:
	OR = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < OR {
		goto h6
	}
	OS = OR + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = OS
	if OS != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
h6:
	tf = 1775
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		J = tf
		goto f
	}
	OT = m.G1
	aCx = *(*int32)(unsafe.Add(a, uint32(OT)+uint32(_consts[459])))
	aCy = *(*int32)(unsafe.Add(a, uint32(OT)+uint32(_consts[102])))
	aCz = m.Env.PyDict_SetItem(m, a4, aCx, aCy)
	a = m.M
	if aCz < 0 {
		goto L
	}
	OU = m.G1
	aCA = *(*int32)(unsafe.Add(a, uint32(OU)+uint32(_consts[460])))
	aCB = *(*int32)(unsafe.Add(a, uint32(OU)+uint32(_consts[461])))
	aCC = m.Env.PyDict_SetItem(m, a4, aCA, aCB)
	a = m.M
	if aCC < 0 {
		goto L
	}
	OV = m.G1
	aCD = *(*int32)(unsafe.Add(a, uint32(OV)+uint32(_consts[78])))
	aCE = *(*int32)(unsafe.Add(a, uint32(OV)+uint32(_consts[73])))
	aCF = m.Env.PyDict_SetItem(m, a4, aCD, aCE)
	a = m.M
	if aCF < 0 {
		goto L
	}
	OW = m.G1
	aCG = *(*int32)(unsafe.Add(a, uint32(OW)+uint32(_consts[140])))
	aCH = *(*int32)(unsafe.Add(a, uint32(OW)+uint32(_consts[171])))
	aCI = m.Env.PyDict_SetItem(m, a4, aCG, aCH)
	a = m.M
	if aCI < 0 {
		goto L
	}
	lM = m.G1
	tg = 0
	aCJ = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[462])))
	aCK = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[113])))
	aCL = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[1])))
	aCM = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[463])))
	dL = Fn8730(m, lM+895088, tg, aCJ, tg, aCK, aCL, aCM)
	a = m.M
	if dL == tg {
		goto L
	}
	aCN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dL)+76)) = a4
	lN = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < lN {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = lN + 1
	if lN == 1073741823 {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = lN
	if lN != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cc:
	aCO = *(*int32)(unsafe.Add(a, uint32(e)))
	aCP = m.G16
	aCQ = m.G1
	OX = *(*int32)(unsafe.Add(a, uint32(aCQ)+uint32(_consts[464])))
	if aCO != aCP {
		goto px
	}
	aCR = m.Env.PyDict_SetItem(m, b, OX, dL)
	a = m.M
	OY = aCR
py:
	if 0 <= OY {
		goto pz
	}
	OZ = 0
	r = OZ
	s = dL
	t = OZ
	u = b
	v = tf
	goto b
L:
	oI = 0
	f = d
	g = c
	h = oI
	i = oI
	j = oI
	k = oI
	l = b
	n = oI
	o = a4
	p = tf
	goto a
px:
	aCS = m.Env.PyObject_SetItem(m, b, OX, dL)
	a = m.M
	OY = aCS
	goto py
pz:
	O0 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < O0 {
		goto h7
	}
	O1 = O0 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = O1
	if O1 != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
h7:
	th = 1856
	dM = m.Env.PyDict_New(m)
	a = m.M
	if dM == 0 {
		J = th
		goto f
	}
	O2 = m.G1
	aCT = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[459])))
	aCU = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[102])))
	aCV = m.Env.PyDict_SetItem(m, dM, aCT, aCU)
	a = m.M
	if aCV < 0 {
		goto cd
	}
	O3 = m.G1
	aCW = *(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[140])))
	aCX = *(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[102])))
	aCY = m.Env.PyDict_SetItem(m, dM, aCW, aCX)
	a = m.M
	if aCY < 0 {
		goto cd
	}
	lO = m.G1
	ti = 0
	aCZ = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[465])))
	aC0 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[113])))
	aC1 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[1])))
	aC2 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[466])))
	dN = Fn8730(m, lO+895104, ti, aCZ, ti, aC0, aC1, aC2)
	a = m.M
	if dN == ti {
		goto cd
	}
	aC3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+76)) = dM
	lP = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < lP {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = lP + 1
	if lP == 1073741823 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = lP
	if lP != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
ce:
	aC4 = *(*int32)(unsafe.Add(a, uint32(e)))
	aC5 = m.G16
	aC6 = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(aC6)+uint32(_consts[467])))
	if aC4 != aC5 {
		goto pA
	}
	aC7 = m.Env.PyDict_SetItem(m, b, O4, dN)
	a = m.M
	O5 = aC7
pB:
	if 0 <= O5 {
		goto pC
	}
	lQ = 0
	f = d
	g = c
	h = lQ
	i = lQ
	j = lQ
	k = lQ
	l = b
	n = lQ
	o = dN
	p = th
	goto a
cd:
	Zt = 0
	r = Zt
	s = dM
	t = Zt
	u = b
	v = th
	goto b
pA:
	aC8 = m.Env.PyObject_SetItem(m, b, O4, dN)
	a = m.M
	O5 = aC8
	goto pB
pC:
	O6 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < O6 {
		goto h8
	}
	O7 = O6 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = O7
	if O7 != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
h8:
	tj = 1876
	dO = m.Env.PyDict_New(m)
	a = m.M
	if dO == 0 {
		J = tj
		goto f
	}
	O8 = m.G1
	aC9 = *(*int32)(unsafe.Add(a, uint32(O8)+uint32(_consts[152])))
	aDa = *(*int32)(unsafe.Add(a, uint32(O8)+uint32(_consts[468])))
	aDb = m.Env.PyDict_SetItem(m, dO, aC9, aDa)
	a = m.M
	if aDb < 0 {
		goto cf
	}
	O9 = m.G1
	aDc = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[140])))
	aDd = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[102])))
	aDe = m.Env.PyDict_SetItem(m, dO, aDc, aDd)
	a = m.M
	if aDe < 0 {
		goto cf
	}
	lR = m.G1
	tk = 0
	aDf = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[469])))
	aDg = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[113])))
	aDh = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[1])))
	aDi = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[470])))
	dP = Fn8730(m, lR+895120, tk, aDf, tk, aDg, aDh, aDi)
	a = m.M
	if dP == tk {
		goto cf
	}
	aDj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+76)) = dO
	lS = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < lS {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = lS + 1
	if lS == 1073741823 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = lS
	if lS != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
cg:
	aDk = *(*int32)(unsafe.Add(a, uint32(e)))
	aDl = m.G16
	aDm = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(aDm)+uint32(_consts[471])))
	if aDk != aDl {
		goto pD
	}
	aDn = m.Env.PyDict_SetItem(m, b, Pa, dP)
	a = m.M
	Pb = aDn
pE:
	if 0 <= Pb {
		goto pF
	}
	Pc = 0
	r = Pc
	s = dP
	t = Pc
	u = b
	v = tj
	goto b
cf:
	oH = 0
	f = d
	g = c
	h = oH
	i = oH
	j = oH
	k = oH
	l = b
	n = oH
	o = dO
	p = tj
	goto a
pD:
	aDo = m.Env.PyObject_SetItem(m, b, Pa, dP)
	a = m.M
	Pb = aDo
	goto pE
pF:
	Pd = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < Pd {
		goto h9
	}
	Pe = Pd + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = Pe
	if Pe != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
h9:
	tl = 1899
	dQ = m.Env.PyDict_New(m)
	a = m.M
	if dQ == 0 {
		J = tl
		goto f
	}
	Pf = m.G1
	aDp = *(*int32)(unsafe.Add(a, uint32(Pf)+uint32(_consts[434])))
	aDq = *(*int32)(unsafe.Add(a, uint32(Pf)+uint32(_consts[84])))
	aDr = m.Env.PyDict_SetItem(m, dQ, aDp, aDq)
	a = m.M
	if aDr < 0 {
		goto ch
	}
	Pg = m.G1
	aDs = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[140])))
	aDt = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[472])))
	aDu = m.Env.PyDict_SetItem(m, dQ, aDs, aDt)
	a = m.M
	if aDu < 0 {
		goto ch
	}
	lT = m.G1
	tm = 0
	aDv = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[473])))
	aDw = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[113])))
	aDx = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[1])))
	aDy = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[474])))
	dR = Fn8730(m, lT+895136, tm, aDv, tm, aDw, aDx, aDy)
	a = m.M
	if dR == tm {
		goto ch
	}
	aDz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+76)) = dQ
	lU = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < lU {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = lU + 1
	if lU == 1073741823 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = lU
	if lU != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
ci:
	aDA = *(*int32)(unsafe.Add(a, uint32(e)))
	aDB = m.G16
	aDC = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(aDC)+uint32(_consts[475])))
	if aDA != aDB {
		goto pG
	}
	aDD = m.Env.PyDict_SetItem(m, b, Ph, dR)
	a = m.M
	Pi = aDD
pH:
	if 0 <= Pi {
		goto pI
	}
	lV = 0
	f = d
	g = c
	h = lV
	i = lV
	j = lV
	k = lV
	l = b
	n = lV
	o = dR
	p = tl
	goto a
ch:
	Zs = 0
	r = Zs
	s = dQ
	t = Zs
	u = b
	v = tl
	goto b
pG:
	aDE = m.Env.PyObject_SetItem(m, b, Ph, dR)
	a = m.M
	Pi = aDE
	goto pH
pI:
	Pj = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < Pj {
		goto ia
	}
	Pk = Pj + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = Pk
	if Pk != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
ia:
	tn = 1917
	b0 = m.Env.PyDict_New(m)
	a = m.M
	if b0 == 0 {
		J = tn
		goto f
	}
	Pl = m.G1
	aDF = *(*int32)(unsafe.Add(a, uint32(Pl)+uint32(_consts[434])))
	aDG = *(*int32)(unsafe.Add(a, uint32(Pl)+uint32(_consts[476])))
	aDH = m.Env.PyDict_SetItem(m, b0, aDF, aDG)
	a = m.M
	if aDH < 0 {
		goto Y
	}
	Pm = m.G1
	aDI = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[477])))
	aDJ = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[472])))
	aDK = m.Env.PyDict_SetItem(m, b0, aDI, aDJ)
	a = m.M
	if aDK < 0 {
		goto Y
	}
	Pn = m.G1
	aDL = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[140])))
	aDM = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[472])))
	aDN = m.Env.PyDict_SetItem(m, b0, aDL, aDM)
	a = m.M
	if aDN < 0 {
		goto Y
	}
	lW = m.G1
	to = 0
	aDO = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[478])))
	aDP = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[113])))
	aDQ = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[1])))
	aDR = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[479])))
	dS = Fn8730(m, lW+895152, to, aDO, to, aDP, aDQ, aDR)
	a = m.M
	if dS == to {
		goto Y
	}
	aDS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dS)+76)) = b0
	lX = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < lX {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = lX + 1
	if lX == 1073741823 {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(b0))) = lX
	if lX != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
cj:
	aDT = *(*int32)(unsafe.Add(a, uint32(e)))
	aDU = m.G16
	aDV = m.G1
	Po = *(*int32)(unsafe.Add(a, uint32(aDV)+uint32(_consts[480])))
	if aDT != aDU {
		goto pJ
	}
	aDW = m.Env.PyDict_SetItem(m, b, Po, dS)
	a = m.M
	Pp = aDW
pK:
	if 0 <= Pp {
		goto pL
	}
	Pq = 0
	r = Pq
	s = dS
	t = Pq
	u = b
	v = tn
	goto b
Y:
	oG = 0
	f = d
	g = c
	h = oG
	i = oG
	j = oG
	k = oG
	l = b
	n = oG
	o = b0
	p = tn
	goto a
pJ:
	aDX = m.Env.PyObject_SetItem(m, b, Po, dS)
	a = m.M
	Pp = aDX
	goto pK
pL:
	Pr = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < Pr {
		goto ib
	}
	Ps = Pr + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = Ps
	if Ps != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
ib:
	tp = 1948
	dT = m.Env.PyDict_New(m)
	a = m.M
	if dT == 0 {
		J = tp
		goto f
	}
	Pt = m.G1
	aDY = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[152])))
	aDZ = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[481])))
	aD0 = m.Env.PyDict_SetItem(m, dT, aDY, aDZ)
	a = m.M
	if aD0 < 0 {
		goto ck
	}
	Pu = m.G1
	aD1 = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[140])))
	aD2 = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[102])))
	aD3 = m.Env.PyDict_SetItem(m, dT, aD1, aD2)
	a = m.M
	if aD3 < 0 {
		goto ck
	}
	lY = m.G1
	tq = 0
	aD4 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[482])))
	aD5 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[113])))
	aD6 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[1])))
	aD7 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[483])))
	dU = Fn8730(m, lY+895168, tq, aD4, tq, aD5, aD6, aD7)
	a = m.M
	if dU == tq {
		goto ck
	}
	aD8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dU)+76)) = dT
	lZ = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < lZ {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = lZ + 1
	if lZ == 1073741823 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = lZ
	if lZ != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
cl:
	aD9 = *(*int32)(unsafe.Add(a, uint32(e)))
	aEa = m.G16
	aEb = m.G1
	Pv = *(*int32)(unsafe.Add(a, uint32(aEb)+uint32(_consts[484])))
	if aD9 != aEa {
		goto pM
	}
	aEc = m.Env.PyDict_SetItem(m, b, Pv, dU)
	a = m.M
	Pw = aEc
pN:
	if 0 <= Pw {
		goto pO
	}
	l1 = 0
	f = d
	g = c
	h = l1
	i = l1
	j = l1
	k = l1
	l = b
	n = l1
	o = dU
	p = tp
	goto a
ck:
	Zr = 0
	r = Zr
	s = dT
	t = Zr
	u = b
	v = tp
	goto b
pM:
	aEd = m.Env.PyObject_SetItem(m, b, Pv, dU)
	a = m.M
	Pw = aEd
	goto pN
pO:
	Px = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < Px {
		goto ic
	}
	Py = Px + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = Py
	if Py != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
ic:
	tr = 1966
	dV = m.Env.PyDict_New(m)
	a = m.M
	if dV == 0 {
		J = tr
		goto f
	}
	Pz = m.G1
	aEe = *(*int32)(unsafe.Add(a, uint32(Pz)+uint32(_consts[152])))
	aEf = *(*int32)(unsafe.Add(a, uint32(Pz)+uint32(_consts[485])))
	aEg = m.Env.PyDict_SetItem(m, dV, aEe, aEf)
	a = m.M
	if aEg < 0 {
		goto cm
	}
	PA = m.G1
	aEh = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[140])))
	aEi = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[102])))
	aEj = m.Env.PyDict_SetItem(m, dV, aEh, aEi)
	a = m.M
	if aEj < 0 {
		goto cm
	}
	l2 = m.G1
	ts = 0
	aEk = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[486])))
	aEl = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[113])))
	aEm = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[1])))
	aEn = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[487])))
	dW = Fn8730(m, l2+895184, ts, aEk, ts, aEl, aEm, aEn)
	a = m.M
	if dW == ts {
		goto cm
	}
	aEo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dW)+76)) = dV
	l3 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < l3 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = l3 + 1
	if l3 == 1073741823 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = l3
	if l3 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
cn:
	aEp = *(*int32)(unsafe.Add(a, uint32(e)))
	aEq = m.G16
	aEr = m.G1
	PB = *(*int32)(unsafe.Add(a, uint32(aEr)+uint32(_consts[488])))
	if aEp != aEq {
		goto pP
	}
	aEs = m.Env.PyDict_SetItem(m, b, PB, dW)
	a = m.M
	PC = aEs
pQ:
	if 0 <= PC {
		goto pR
	}
	PD = 0
	r = PD
	s = dW
	t = PD
	u = b
	v = tr
	goto b
cm:
	oF = 0
	f = d
	g = c
	h = oF
	i = oF
	j = oF
	k = oF
	l = b
	n = oF
	o = dV
	p = tr
	goto a
pP:
	aEt = m.Env.PyObject_SetItem(m, b, PB, dW)
	a = m.M
	PC = aEt
	goto pQ
pR:
	PE = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < PE {
		goto id
	}
	PF = PE + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = PF
	if PF != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
id:
	tt = 1993
	dX = m.Env.PyDict_New(m)
	a = m.M
	if dX == 0 {
		J = tt
		goto f
	}
	PG = m.G1
	aEu = *(*int32)(unsafe.Add(a, uint32(PG)+uint32(_consts[152])))
	aEv = *(*int32)(unsafe.Add(a, uint32(PG)+uint32(_consts[489])))
	aEw = m.Env.PyDict_SetItem(m, dX, aEu, aEv)
	a = m.M
	if aEw < 0 {
		goto co
	}
	PH = m.G1
	aEx = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[140])))
	aEy = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[102])))
	aEz = m.Env.PyDict_SetItem(m, dX, aEx, aEy)
	a = m.M
	if aEz < 0 {
		goto co
	}
	l4 = m.G1
	tu = 0
	aEA = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[490])))
	aEB = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[113])))
	aEC = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[1])))
	aED = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[491])))
	dY = Fn8730(m, l4+895200, tu, aEA, tu, aEB, aEC, aED)
	a = m.M
	if dY == tu {
		goto co
	}
	aEE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dY)+76)) = dX
	l5 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < l5 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = l5 + 1
	if l5 == 1073741823 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = l5
	if l5 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
cp:
	aEF = *(*int32)(unsafe.Add(a, uint32(e)))
	aEG = m.G16
	aEH = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(aEH)+uint32(_consts[492])))
	if aEF != aEG {
		goto pS
	}
	aEI = m.Env.PyDict_SetItem(m, b, PI, dY)
	a = m.M
	PJ = aEI
pT:
	if 0 <= PJ {
		goto pU
	}
	l6 = 0
	f = d
	g = c
	h = l6
	i = l6
	j = l6
	k = l6
	l = b
	n = l6
	o = dY
	p = tt
	goto a
co:
	Zq = 0
	r = Zq
	s = dX
	t = Zq
	u = b
	v = tt
	goto b
pS:
	aEJ = m.Env.PyObject_SetItem(m, b, PI, dY)
	a = m.M
	PJ = aEJ
	goto pT
pU:
	PK = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < PK {
		goto ie
	}
	PL = PK + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = PL
	if PL != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
ie:
	tv = 2004
	dZ = m.Env.PyDict_New(m)
	a = m.M
	if dZ == 0 {
		J = tv
		goto f
	}
	PM = m.G1
	aEK = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[152])))
	aEL = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[493])))
	aEM = m.Env.PyDict_SetItem(m, dZ, aEK, aEL)
	a = m.M
	if aEM < 0 {
		goto cq
	}
	PN = m.G1
	aEN = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[140])))
	aEO = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[102])))
	aEP = m.Env.PyDict_SetItem(m, dZ, aEN, aEO)
	a = m.M
	if aEP < 0 {
		goto cq
	}
	l7 = m.G1
	tw = 0
	aEQ = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[494])))
	aER = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[113])))
	aES = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[1])))
	aET = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[495])))
	d0 = Fn8730(m, l7+895216, tw, aEQ, tw, aER, aES, aET)
	a = m.M
	if d0 == tw {
		goto cq
	}
	aEU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+76)) = dZ
	l8 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < l8 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = l8 + 1
	if l8 == 1073741823 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = l8
	if l8 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
cr:
	aEV = *(*int32)(unsafe.Add(a, uint32(e)))
	aEW = m.G16
	aEX = m.G1
	PO = *(*int32)(unsafe.Add(a, uint32(aEX)+uint32(_consts[496])))
	if aEV != aEW {
		goto pV
	}
	aEY = m.Env.PyDict_SetItem(m, b, PO, d0)
	a = m.M
	PP = aEY
pW:
	if 0 <= PP {
		goto pX
	}
	PQ = 0
	r = PQ
	s = d0
	t = PQ
	u = b
	v = tv
	goto b
cq:
	oE = 0
	f = d
	g = c
	h = oE
	i = oE
	j = oE
	k = oE
	l = b
	n = oE
	o = dZ
	p = tv
	goto a
pV:
	aEZ = m.Env.PyObject_SetItem(m, b, PO, d0)
	a = m.M
	PP = aEZ
	goto pW
pX:
	PR = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < PR {
		goto ig
	}
	PS = PR + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = PS
	if PS != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
ig:
	tx = 2042
	d1 = m.Env.PyDict_New(m)
	a = m.M
	if d1 == 0 {
		J = tx
		goto f
	}
	PT = m.G1
	aE0 = *(*int32)(unsafe.Add(a, uint32(PT)+uint32(_consts[152])))
	aE1 = *(*int32)(unsafe.Add(a, uint32(PT)+uint32(_consts[497])))
	aE2 = m.Env.PyDict_SetItem(m, d1, aE0, aE1)
	a = m.M
	if aE2 < 0 {
		goto cs
	}
	PU = m.G1
	aE3 = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[140])))
	aE4 = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[102])))
	aE5 = m.Env.PyDict_SetItem(m, d1, aE3, aE4)
	a = m.M
	if aE5 < 0 {
		goto cs
	}
	l9 = m.G1
	ty = 0
	aE6 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[498])))
	aE7 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[113])))
	aE8 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[1])))
	aE9 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[499])))
	d2 = Fn8730(m, l9+895232, ty, aE6, ty, aE7, aE8, aE9)
	a = m.M
	if d2 == ty {
		goto cs
	}
	aFa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d2)+76)) = d1
	ma = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < ma {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = ma + 1
	if ma == 1073741823 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = ma
	if ma != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
ct:
	aFb = *(*int32)(unsafe.Add(a, uint32(e)))
	aFc = m.G16
	aFd = m.G1
	PV = *(*int32)(unsafe.Add(a, uint32(aFd)+uint32(_consts[500])))
	if aFb != aFc {
		goto pY
	}
	aFe = m.Env.PyDict_SetItem(m, b, PV, d2)
	a = m.M
	PW = aFe
pZ:
	if 0 <= PW {
		goto p0
	}
	mb = 0
	f = d
	g = c
	h = mb
	i = mb
	j = mb
	k = mb
	l = b
	n = mb
	o = d2
	p = tx
	goto a
cs:
	Zp = 0
	r = Zp
	s = d1
	t = Zp
	u = b
	v = tx
	goto b
pY:
	aFf = m.Env.PyObject_SetItem(m, b, PV, d2)
	a = m.M
	PW = aFf
	goto pZ
p0:
	PX = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < PX {
		goto ih
	}
	PY = PX + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = PY
	if PY != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
ih:
	tz = 2078
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		J = tz
		goto f
	}
	PZ = m.G1
	aFg = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[501])))
	aFh = *(*int32)(unsafe.Add(a, uint32(PZ)+uint32(_consts[502])))
	aFi = m.Env.PyDict_SetItem(m, b1, aFg, aFh)
	a = m.M
	if aFi < 0 {
		goto Z
	}
	P0 = m.G1
	aFj = *(*int32)(unsafe.Add(a, uint32(P0)+uint32(_consts[503])))
	aFk = *(*int32)(unsafe.Add(a, uint32(P0)+uint32(_consts[504])))
	aFl = m.Env.PyDict_SetItem(m, b1, aFj, aFk)
	a = m.M
	if aFl < 0 {
		goto Z
	}
	P1 = m.G1
	aFm = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[140])))
	aFn = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[102])))
	aFo = m.Env.PyDict_SetItem(m, b1, aFm, aFn)
	a = m.M
	if aFo < 0 {
		goto Z
	}
	mc = m.G1
	tA = 0
	aFp = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[505])))
	aFq = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[113])))
	aFr = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[1])))
	aFs = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[506])))
	d3 = Fn8730(m, mc+895248, tA, aFp, tA, aFq, aFr, aFs)
	a = m.M
	if d3 == tA {
		goto Z
	}
	aFt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+76)) = b1
	md = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < md {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = md + 1
	if md == 1073741823 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = md
	if md != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
cu:
	aFu = *(*int32)(unsafe.Add(a, uint32(e)))
	aFv = m.G16
	aFw = m.G1
	P2 = *(*int32)(unsafe.Add(a, uint32(aFw)+uint32(_consts[507])))
	if aFu != aFv {
		goto p1
	}
	aFx = m.Env.PyDict_SetItem(m, b, P2, d3)
	a = m.M
	P3 = aFx
p2:
	if 0 <= P3 {
		goto p3
	}
	P4 = 0
	r = P4
	s = d3
	t = P4
	u = b
	v = tz
	goto b
Z:
	oD = 0
	f = d
	g = c
	h = oD
	i = oD
	j = oD
	k = oD
	l = b
	n = oD
	o = b1
	p = tz
	goto a
p1:
	aFy = m.Env.PyObject_SetItem(m, b, P2, d3)
	a = m.M
	P3 = aFy
	goto p2
p3:
	P5 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < P5 {
		goto ii
	}
	P6 = P5 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = P6
	if P6 != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
ii:
	tB = 2116
	b2 = m.Env.PyDict_New(m)
	a = m.M
	if b2 == 0 {
		J = tB
		goto f
	}
	P7 = m.G1
	aFz = *(*int32)(unsafe.Add(a, uint32(P7)+uint32(_consts[501])))
	aFA = *(*int32)(unsafe.Add(a, uint32(P7)+uint32(_consts[502])))
	aFB = m.Env.PyDict_SetItem(m, b2, aFz, aFA)
	a = m.M
	if aFB < 0 {
		goto aa
	}
	P8 = m.G1
	aFC = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[508])))
	aFD = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[504])))
	aFE = m.Env.PyDict_SetItem(m, b2, aFC, aFD)
	a = m.M
	if aFE < 0 {
		goto aa
	}
	P9 = m.G1
	aFF = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[140])))
	aFG = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[102])))
	aFH = m.Env.PyDict_SetItem(m, b2, aFF, aFG)
	a = m.M
	if aFH < 0 {
		goto aa
	}
	me = m.G1
	tC = 0
	aFI = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[509])))
	aFJ = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[113])))
	aFK = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[1])))
	aFL = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[510])))
	d4 = Fn8730(m, me+895264, tC, aFI, tC, aFJ, aFK, aFL)
	a = m.M
	if d4 == tC {
		goto aa
	}
	aFM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d4)+76)) = b2
	mf = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < mf {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = mf + 1
	if mf == 1073741823 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = mf
	if mf != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
cv:
	aFN = *(*int32)(unsafe.Add(a, uint32(e)))
	aFO = m.G16
	aFP = m.G1
	Qa = *(*int32)(unsafe.Add(a, uint32(aFP)+uint32(_consts[511])))
	if aFN != aFO {
		goto p4
	}
	aFQ = m.Env.PyDict_SetItem(m, b, Qa, d4)
	a = m.M
	Qb = aFQ
p5:
	if 0 <= Qb {
		goto p6
	}
	mg = 0
	f = d
	g = c
	h = mg
	i = mg
	j = mg
	k = mg
	l = b
	n = mg
	o = d4
	p = tB
	goto a
aa:
	Zo = 0
	r = Zo
	s = b2
	t = Zo
	u = b
	v = tB
	goto b
p4:
	aFR = m.Env.PyObject_SetItem(m, b, Qa, d4)
	a = m.M
	Qb = aFR
	goto p5
p6:
	Qc = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Qc {
		goto ij
	}
	Qd = Qc + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Qd
	if Qd != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
ij:
	tD = 2159
	d5 = m.Env.PyDict_New(m)
	a = m.M
	if d5 == 0 {
		J = tD
		goto f
	}
	Qe = m.G1
	aFS = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[512])))
	aFT = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[513])))
	aFU = m.Env.PyDict_SetItem(m, d5, aFS, aFT)
	a = m.M
	if aFU < 0 {
		goto cw
	}
	Qf = m.G1
	aFV = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[140])))
	aFW = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[168])))
	aFX = m.Env.PyDict_SetItem(m, d5, aFV, aFW)
	a = m.M
	if aFX < 0 {
		goto cw
	}
	mh = m.G1
	tE = 0
	aFY = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[514])))
	aFZ = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[113])))
	aF0 = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[1])))
	aF1 = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[515])))
	d6 = Fn8730(m, mh+895280, tE, aFY, tE, aFZ, aF0, aF1)
	a = m.M
	if d6 == tE {
		goto cw
	}
	aF2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d6)+76)) = d5
	mi = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < mi {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = mi + 1
	if mi == 1073741823 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = mi
	if mi != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
cx:
	aF3 = *(*int32)(unsafe.Add(a, uint32(e)))
	aF4 = m.G16
	aF5 = m.G1
	Qg = *(*int32)(unsafe.Add(a, uint32(aF5)+uint32(_consts[516])))
	if aF3 != aF4 {
		goto p7
	}
	aF6 = m.Env.PyDict_SetItem(m, b, Qg, d6)
	a = m.M
	Qh = aF6
p8:
	if 0 <= Qh {
		goto p9
	}
	Qi = 0
	r = Qi
	s = d6
	t = Qi
	u = b
	v = tD
	goto b
cw:
	oC = 0
	f = d
	g = c
	h = oC
	i = oC
	j = oC
	k = oC
	l = b
	n = oC
	o = d5
	p = tD
	goto a
p7:
	aF7 = m.Env.PyObject_SetItem(m, b, Qg, d6)
	a = m.M
	Qh = aF7
	goto p8
p9:
	Qj = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < Qj {
		goto ik
	}
	Qk = Qj + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = Qk
	if Qk != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
ik:
	tF = 2177
	d7 = m.Env.PyDict_New(m)
	a = m.M
	if d7 == 0 {
		J = tF
		goto f
	}
	Ql = m.G1
	aF8 = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[152])))
	aF9 = *(*int32)(unsafe.Add(a, uint32(Ql)+uint32(_consts[517])))
	aGa = m.Env.PyDict_SetItem(m, d7, aF8, aF9)
	a = m.M
	if aGa < 0 {
		goto cy
	}
	Qm = m.G1
	aGb = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[140])))
	aGc = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[102])))
	aGd = m.Env.PyDict_SetItem(m, d7, aGb, aGc)
	a = m.M
	if aGd < 0 {
		goto cy
	}
	mj = m.G1
	tG = 0
	aGe = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[518])))
	aGf = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[113])))
	aGg = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[1])))
	aGh = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[519])))
	d8 = Fn8730(m, mj+895296, tG, aGe, tG, aGf, aGg, aGh)
	a = m.M
	if d8 == tG {
		goto cy
	}
	aGi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d8)+76)) = d7
	mk = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < mk {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = mk + 1
	if mk == 1073741823 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = mk
	if mk != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
cz:
	aGj = *(*int32)(unsafe.Add(a, uint32(e)))
	aGk = m.G16
	aGl = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(aGl)+uint32(_consts[520])))
	if aGj != aGk {
		goto qa
	}
	aGm = m.Env.PyDict_SetItem(m, b, Qn, d8)
	a = m.M
	Qo = aGm
qb:
	if 0 <= Qo {
		goto qc
	}
	ml = 0
	f = d
	g = c
	h = ml
	i = ml
	j = ml
	k = ml
	l = b
	n = ml
	o = d8
	p = tF
	goto a
cy:
	Zn = 0
	r = Zn
	s = d7
	t = Zn
	u = b
	v = tF
	goto b
qa:
	aGn = m.Env.PyObject_SetItem(m, b, Qn, d8)
	a = m.M
	Qo = aGn
	goto qb
qc:
	Qp = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < Qp {
		goto il
	}
	Qq = Qp + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = Qq
	if Qq != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
il:
	tH = 2216
	d9 = m.Env.PyDict_New(m)
	a = m.M
	if d9 == 0 {
		J = tH
		goto f
	}
	Qr = m.G1
	aGo = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[152])))
	aGp = *(*int32)(unsafe.Add(a, uint32(Qr)+uint32(_consts[521])))
	aGq = m.Env.PyDict_SetItem(m, d9, aGo, aGp)
	a = m.M
	if aGq < 0 {
		goto cA
	}
	Qs = m.G1
	aGr = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[140])))
	aGs = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[102])))
	aGt = m.Env.PyDict_SetItem(m, d9, aGr, aGs)
	a = m.M
	if aGt < 0 {
		goto cA
	}
	mm = m.G1
	tI = 0
	aGu = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[522])))
	aGv = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[113])))
	aGw = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[1])))
	aGx = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[523])))
	ea = Fn8730(m, mm+895312, tI, aGu, tI, aGv, aGw, aGx)
	a = m.M
	if ea == tI {
		goto cA
	}
	aGy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ea)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ea)+76)) = d9
	mn = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < mn {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = mn + 1
	if mn == 1073741823 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = mn
	if mn != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
cB:
	aGz = *(*int32)(unsafe.Add(a, uint32(e)))
	aGA = m.G16
	aGB = m.G1
	Qt = *(*int32)(unsafe.Add(a, uint32(aGB)+uint32(_consts[524])))
	if aGz != aGA {
		goto qd
	}
	aGC = m.Env.PyDict_SetItem(m, b, Qt, ea)
	a = m.M
	Qu = aGC
qe:
	if 0 <= Qu {
		goto qf
	}
	Qv = 0
	r = Qv
	s = ea
	t = Qv
	u = b
	v = tH
	goto b
cA:
	oB = 0
	f = d
	g = c
	h = oB
	i = oB
	j = oB
	k = oB
	l = b
	n = oB
	o = d9
	p = tH
	goto a
qd:
	aGD = m.Env.PyObject_SetItem(m, b, Qt, ea)
	a = m.M
	Qu = aGD
	goto qe
qf:
	Qw = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < Qw {
		goto im
	}
	Qx = Qw + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = Qx
	if Qx != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
im:
	tJ = 2227
	eb = m.Env.PyDict_New(m)
	a = m.M
	if eb == 0 {
		J = tJ
		goto f
	}
	Qy = m.G1
	aGE = *(*int32)(unsafe.Add(a, uint32(Qy)+uint32(_consts[152])))
	aGF = *(*int32)(unsafe.Add(a, uint32(Qy)+uint32(_consts[525])))
	aGG = m.Env.PyDict_SetItem(m, eb, aGE, aGF)
	a = m.M
	if aGG < 0 {
		goto cC
	}
	Qz = m.G1
	aGH = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[140])))
	aGI = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[102])))
	aGJ = m.Env.PyDict_SetItem(m, eb, aGH, aGI)
	a = m.M
	if aGJ < 0 {
		goto cC
	}
	mo = m.G1
	tK = 0
	aGK = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[526])))
	aGL = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[113])))
	aGM = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[1])))
	aGN = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[527])))
	ec = Fn8730(m, mo+895328, tK, aGK, tK, aGL, aGM, aGN)
	a = m.M
	if ec == tK {
		goto cC
	}
	aGO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+76)) = eb
	mp = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < mp {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = mp + 1
	if mp == 1073741823 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = mp
	if mp != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
cD:
	aGP = *(*int32)(unsafe.Add(a, uint32(e)))
	aGQ = m.G16
	aGR = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(aGR)+uint32(_consts[528])))
	if aGP != aGQ {
		goto qg
	}
	aGS = m.Env.PyDict_SetItem(m, b, QA, ec)
	a = m.M
	QB = aGS
qh:
	if 0 <= QB {
		goto qi
	}
	mq = 0
	f = d
	g = c
	h = mq
	i = mq
	j = mq
	k = mq
	l = b
	n = mq
	o = ec
	p = tJ
	goto a
cC:
	Zm = 0
	r = Zm
	s = eb
	t = Zm
	u = b
	v = tJ
	goto b
qg:
	aGT = m.Env.PyObject_SetItem(m, b, QA, ec)
	a = m.M
	QB = aGT
	goto qh
qi:
	QC = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < QC {
		goto in
	}
	QD = QC + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = QD
	if QD != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
in:
	tL = 2238
	ed = m.Env.PyDict_New(m)
	a = m.M
	if ed == 0 {
		J = tL
		goto f
	}
	QE = m.G1
	aGU = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[152])))
	aGV = *(*int32)(unsafe.Add(a, uint32(QE)+uint32(_consts[529])))
	aGW = m.Env.PyDict_SetItem(m, ed, aGU, aGV)
	a = m.M
	if aGW < 0 {
		goto cE
	}
	QF = m.G1
	aGX = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[140])))
	aGY = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[102])))
	aGZ = m.Env.PyDict_SetItem(m, ed, aGX, aGY)
	a = m.M
	if aGZ < 0 {
		goto cE
	}
	mr = m.G1
	tM = 0
	aG0 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[530])))
	aG1 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[113])))
	aG2 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[1])))
	aG3 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[531])))
	ee = Fn8730(m, mr+895344, tM, aG0, tM, aG1, aG2, aG3)
	a = m.M
	if ee == tM {
		goto cE
	}
	aG4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ee)+76)) = ed
	ms = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < ms {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = ms + 1
	if ms == 1073741823 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = ms
	if ms != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
cF:
	aG5 = *(*int32)(unsafe.Add(a, uint32(e)))
	aG6 = m.G16
	aG7 = m.G1
	QG = *(*int32)(unsafe.Add(a, uint32(aG7)+uint32(_consts[459])))
	if aG5 != aG6 {
		goto qj
	}
	aG8 = m.Env.PyDict_SetItem(m, b, QG, ee)
	a = m.M
	QH = aG8
qk:
	if 0 <= QH {
		goto ql
	}
	QI = 0
	r = QI
	s = ee
	t = QI
	u = b
	v = tL
	goto b
cE:
	oA = 0
	f = d
	g = c
	h = oA
	i = oA
	j = oA
	k = oA
	l = b
	n = oA
	o = ed
	p = tL
	goto a
qj:
	aG9 = m.Env.PyObject_SetItem(m, b, QG, ee)
	a = m.M
	QH = aG9
	goto qk
ql:
	QJ = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < QJ {
		goto io
	}
	QK = QJ + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = QK
	if QK != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
io:
	tN = 2255
	ef = m.Env.PyDict_New(m)
	a = m.M
	if ef == 0 {
		J = tN
		goto f
	}
	QL = m.G1
	aHa = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[152])))
	aHb = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[532])))
	aHc = m.Env.PyDict_SetItem(m, ef, aHa, aHb)
	a = m.M
	if aHc < 0 {
		goto cG
	}
	QM = m.G1
	aHd = *(*int32)(unsafe.Add(a, uint32(QM)+uint32(_consts[140])))
	aHe = *(*int32)(unsafe.Add(a, uint32(QM)+uint32(_consts[102])))
	aHf = m.Env.PyDict_SetItem(m, ef, aHd, aHe)
	a = m.M
	if aHf < 0 {
		goto cG
	}
	mt = m.G1
	tO = 0
	aHg = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[533])))
	aHh = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[113])))
	aHi = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[1])))
	aHj = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[534])))
	eg = Fn8730(m, mt+895360, tO, aHg, tO, aHh, aHi, aHj)
	a = m.M
	if eg == tO {
		goto cG
	}
	aHk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+76)) = ef
	mu = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < mu {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = mu + 1
	if mu == 1073741823 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(ef))) = mu
	if mu != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
cH:
	aHl = *(*int32)(unsafe.Add(a, uint32(e)))
	aHm = m.G16
	aHn = m.G1
	QN = *(*int32)(unsafe.Add(a, uint32(aHn)+uint32(_consts[535])))
	if aHl != aHm {
		goto qm
	}
	aHo = m.Env.PyDict_SetItem(m, b, QN, eg)
	a = m.M
	QO = aHo
qn:
	if 0 <= QO {
		goto qo
	}
	mv = 0
	f = d
	g = c
	h = mv
	i = mv
	j = mv
	k = mv
	l = b
	n = mv
	o = eg
	p = tN
	goto a
cG:
	Zl = 0
	r = Zl
	s = ef
	t = Zl
	u = b
	v = tN
	goto b
qm:
	aHp = m.Env.PyObject_SetItem(m, b, QN, eg)
	a = m.M
	QO = aHp
	goto qn
qo:
	QP = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < QP {
		goto ip
	}
	QQ = QP + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = QQ
	if QQ != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
ip:
	tP = 2268
	eh = m.Env.PyDict_New(m)
	a = m.M
	if eh == 0 {
		J = tP
		goto f
	}
	QR = m.G1
	aHq = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[152])))
	aHr = *(*int32)(unsafe.Add(a, uint32(QR)+uint32(_consts[536])))
	aHs = m.Env.PyDict_SetItem(m, eh, aHq, aHr)
	a = m.M
	if aHs < 0 {
		goto cI
	}
	QS = m.G1
	aHt = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[140])))
	aHu = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[102])))
	aHv = m.Env.PyDict_SetItem(m, eh, aHt, aHu)
	a = m.M
	if aHv < 0 {
		goto cI
	}
	mw = m.G1
	tQ = 0
	aHw = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[537])))
	aHx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[113])))
	aHy = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[1])))
	aHz = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[538])))
	ei = Fn8730(m, mw+895376, tQ, aHw, tQ, aHx, aHy, aHz)
	a = m.M
	if ei == tQ {
		goto cI
	}
	aHA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ei)+76)) = eh
	mx = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < mx {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = mx + 1
	if mx == 1073741823 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = mx
	if mx != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
cJ:
	aHB = *(*int32)(unsafe.Add(a, uint32(e)))
	aHC = m.G16
	aHD = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(aHD)+uint32(_consts[539])))
	if aHB != aHC {
		goto qp
	}
	aHE = m.Env.PyDict_SetItem(m, b, QT, ei)
	a = m.M
	QU = aHE
qq:
	if 0 <= QU {
		goto qr
	}
	QV = 0
	r = QV
	s = ei
	t = QV
	u = b
	v = tP
	goto b
cI:
	oz = 0
	f = d
	g = c
	h = oz
	i = oz
	j = oz
	k = oz
	l = b
	n = oz
	o = eh
	p = tP
	goto a
qp:
	aHF = m.Env.PyObject_SetItem(m, b, QT, ei)
	a = m.M
	QU = aHF
	goto qq
qr:
	QW = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < QW {
		goto iq
	}
	QX = QW + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = QX
	if QX != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
iq:
	tR = 2282
	ej = m.Env.PyDict_New(m)
	a = m.M
	if ej == 0 {
		J = tR
		goto f
	}
	QY = m.G1
	aHG = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[152])))
	aHH = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[540])))
	aHI = m.Env.PyDict_SetItem(m, ej, aHG, aHH)
	a = m.M
	if aHI < 0 {
		goto cK
	}
	QZ = m.G1
	aHJ = *(*int32)(unsafe.Add(a, uint32(QZ)+uint32(_consts[140])))
	aHK = *(*int32)(unsafe.Add(a, uint32(QZ)+uint32(_consts[102])))
	aHL = m.Env.PyDict_SetItem(m, ej, aHJ, aHK)
	a = m.M
	if aHL < 0 {
		goto cK
	}
	my = m.G1
	tS = 0
	aHM = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[541])))
	aHN = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[113])))
	aHO = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[1])))
	aHP = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[542])))
	ek = Fn8730(m, my+895392, tS, aHM, tS, aHN, aHO, aHP)
	a = m.M
	if ek == tS {
		goto cK
	}
	aHQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ek)+76)) = ej
	mz = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < mz {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = mz + 1
	if mz == 1073741823 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = mz
	if mz != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
cL:
	aHR = *(*int32)(unsafe.Add(a, uint32(e)))
	aHS = m.G16
	aHT = m.G1
	Q0 = *(*int32)(unsafe.Add(a, uint32(aHT)+uint32(_consts[543])))
	if aHR != aHS {
		goto qs
	}
	aHU = m.Env.PyDict_SetItem(m, b, Q0, ek)
	a = m.M
	Q1 = aHU
qt:
	if 0 <= Q1 {
		goto qu
	}
	mA = 0
	f = d
	g = c
	h = mA
	i = mA
	j = mA
	k = mA
	l = b
	n = mA
	o = ek
	p = tR
	goto a
cK:
	Zk = 0
	r = Zk
	s = ej
	t = Zk
	u = b
	v = tR
	goto b
qs:
	aHV = m.Env.PyObject_SetItem(m, b, Q0, ek)
	a = m.M
	Q1 = aHV
	goto qt
qu:
	Q2 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < Q2 {
		goto ir
	}
	Q3 = Q2 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = Q3
	if Q3 != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
ir:
	tT = 2293
	el = m.Env.PyDict_New(m)
	a = m.M
	if el == 0 {
		J = tT
		goto f
	}
	Q4 = m.G1
	aHW = *(*int32)(unsafe.Add(a, uint32(Q4)+uint32(_consts[152])))
	aHX = *(*int32)(unsafe.Add(a, uint32(Q4)+uint32(_consts[544])))
	aHY = m.Env.PyDict_SetItem(m, el, aHW, aHX)
	a = m.M
	if aHY < 0 {
		goto cM
	}
	Q5 = m.G1
	aHZ = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[140])))
	aH0 = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[102])))
	aH1 = m.Env.PyDict_SetItem(m, el, aHZ, aH0)
	a = m.M
	if aH1 < 0 {
		goto cM
	}
	mB = m.G1
	tU = 0
	aH2 = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[545])))
	aH3 = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[113])))
	aH4 = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[1])))
	aH5 = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[546])))
	em = Fn8730(m, mB+895408, tU, aH2, tU, aH3, aH4, aH5)
	a = m.M
	if em == tU {
		goto cM
	}
	aH6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(em)+76)) = el
	mC = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < mC {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = mC + 1
	if mC == 1073741823 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = mC
	if mC != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
cN:
	aH7 = *(*int32)(unsafe.Add(a, uint32(e)))
	aH8 = m.G16
	aH9 = m.G1
	Q6 = *(*int32)(unsafe.Add(a, uint32(aH9)+uint32(_consts[547])))
	if aH7 != aH8 {
		goto qv
	}
	aIa = m.Env.PyDict_SetItem(m, b, Q6, em)
	a = m.M
	Q7 = aIa
qw:
	if 0 <= Q7 {
		goto qx
	}
	Q8 = 0
	r = Q8
	s = em
	t = Q8
	u = b
	v = tT
	goto b
cM:
	oy = 0
	f = d
	g = c
	h = oy
	i = oy
	j = oy
	k = oy
	l = b
	n = oy
	o = el
	p = tT
	goto a
qv:
	aIb = m.Env.PyObject_SetItem(m, b, Q6, em)
	a = m.M
	Q7 = aIb
	goto qw
qx:
	Q9 = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < Q9 {
		goto is
	}
	Ra = Q9 + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = Ra
	if Ra != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
is:
	tV = 2311
	en = m.Env.PyDict_New(m)
	a = m.M
	if en == 0 {
		J = tV
		goto f
	}
	Rb = m.G1
	aIc = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[152])))
	aId = *(*int32)(unsafe.Add(a, uint32(Rb)+uint32(_consts[548])))
	aIe = m.Env.PyDict_SetItem(m, en, aIc, aId)
	a = m.M
	if aIe < 0 {
		goto cO
	}
	Rc = m.G1
	aIf = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[140])))
	aIg = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[102])))
	aIh = m.Env.PyDict_SetItem(m, en, aIf, aIg)
	a = m.M
	if aIh < 0 {
		goto cO
	}
	mD = m.G1
	tW = 0
	aIi = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[549])))
	aIj = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[113])))
	aIk = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[1])))
	aIl = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[550])))
	eo = Fn8730(m, mD+895424, tW, aIi, tW, aIj, aIk, aIl)
	a = m.M
	if eo == tW {
		goto cO
	}
	aIm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eo)+76)) = en
	mE = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < mE {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = mE + 1
	if mE == 1073741823 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(en))) = mE
	if mE != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
cP:
	aIn = *(*int32)(unsafe.Add(a, uint32(e)))
	aIo = m.G16
	aIp = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(aIp)+uint32(_consts[551])))
	if aIn != aIo {
		goto qy
	}
	aIq = m.Env.PyDict_SetItem(m, b, Rd, eo)
	a = m.M
	Re = aIq
qz:
	if 0 <= Re {
		goto qA
	}
	mF = 0
	f = d
	g = c
	h = mF
	i = mF
	j = mF
	k = mF
	l = b
	n = mF
	o = eo
	p = tV
	goto a
cO:
	Zj = 0
	r = Zj
	s = en
	t = Zj
	u = b
	v = tV
	goto b
qy:
	aIr = m.Env.PyObject_SetItem(m, b, Rd, eo)
	a = m.M
	Re = aIr
	goto qz
qA:
	Rf = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < Rf {
		goto it
	}
	Rg = Rf + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = Rg
	if Rg != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
it:
	tX = 2324
	ep = m.Env.PyDict_New(m)
	a = m.M
	if ep == 0 {
		J = tX
		goto f
	}
	Rh = m.G1
	aIs = *(*int32)(unsafe.Add(a, uint32(Rh)+uint32(_consts[152])))
	aIt = *(*int32)(unsafe.Add(a, uint32(Rh)+uint32(_consts[552])))
	aIu = m.Env.PyDict_SetItem(m, ep, aIs, aIt)
	a = m.M
	if aIu < 0 {
		goto cQ
	}
	Ri = m.G1
	aIv = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[140])))
	aIw = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[553])))
	aIx = m.Env.PyDict_SetItem(m, ep, aIv, aIw)
	a = m.M
	if aIx < 0 {
		goto cQ
	}
	mG = m.G1
	tY = 0
	aIy = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[554])))
	aIz = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[113])))
	aIA = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[1])))
	aIB = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[555])))
	eq = Fn8730(m, mG+895440, tY, aIy, tY, aIz, aIA, aIB)
	a = m.M
	if eq == tY {
		goto cQ
	}
	aIC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eq)+76)) = ep
	mH = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < mH {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = mH + 1
	if mH == 1073741823 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = mH
	if mH != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cR:
	aID = *(*int32)(unsafe.Add(a, uint32(e)))
	aIE = m.G16
	aIF = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(aIF)+uint32(_consts[556])))
	if aID != aIE {
		goto qB
	}
	aIG = m.Env.PyDict_SetItem(m, b, Rj, eq)
	a = m.M
	Rk = aIG
qC:
	if 0 <= Rk {
		goto qD
	}
	Rl = 0
	r = Rl
	s = eq
	t = Rl
	u = b
	v = tX
	goto b
cQ:
	ox = 0
	f = d
	g = c
	h = ox
	i = ox
	j = ox
	k = ox
	l = b
	n = ox
	o = ep
	p = tX
	goto a
qB:
	aIH = m.Env.PyObject_SetItem(m, b, Rj, eq)
	a = m.M
	Rk = aIH
	goto qC
qD:
	Rm = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < Rm {
		goto iu
	}
	Rn = Rm + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = Rn
	if Rn != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
iu:
	tZ = 2349
	er = m.Env.PyDict_New(m)
	a = m.M
	if er == 0 {
		J = tZ
		goto f
	}
	Ro = m.G1
	aII = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[152])))
	aIJ = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[557])))
	aIK = m.Env.PyDict_SetItem(m, er, aII, aIJ)
	a = m.M
	if aIK < 0 {
		goto cS
	}
	Rp = m.G1
	aIL = *(*int32)(unsafe.Add(a, uint32(Rp)+uint32(_consts[140])))
	aIM = *(*int32)(unsafe.Add(a, uint32(Rp)+uint32(_consts[102])))
	aIN = m.Env.PyDict_SetItem(m, er, aIL, aIM)
	a = m.M
	if aIN < 0 {
		goto cS
	}
	mI = m.G1
	t0 = 0
	aIO = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[558])))
	aIP = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[113])))
	aIQ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[1])))
	aIR = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[559])))
	es = Fn8730(m, mI+895456, t0, aIO, t0, aIP, aIQ, aIR)
	a = m.M
	if es == t0 {
		goto cS
	}
	aIS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, es)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(es)+76)) = er
	mJ = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < mJ {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = mJ + 1
	if mJ == 1073741823 {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(er))) = mJ
	if mJ != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
cT:
	aIT = *(*int32)(unsafe.Add(a, uint32(e)))
	aIU = m.G16
	aIV = m.G1
	Rq = *(*int32)(unsafe.Add(a, uint32(aIV)+uint32(_consts[560])))
	if aIT != aIU {
		goto qE
	}
	aIW = m.Env.PyDict_SetItem(m, b, Rq, es)
	a = m.M
	Rr = aIW
qF:
	if 0 <= Rr {
		goto qG
	}
	mK = 0
	f = d
	g = c
	h = mK
	i = mK
	j = mK
	k = mK
	l = b
	n = mK
	o = es
	p = tZ
	goto a
cS:
	Zi = 0
	r = Zi
	s = er
	t = Zi
	u = b
	v = tZ
	goto b
qE:
	aIX = m.Env.PyObject_SetItem(m, b, Rq, es)
	a = m.M
	Rr = aIX
	goto qF
qG:
	Rs = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < Rs {
		goto iv
	}
	Rt = Rs + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = Rt
	if Rt != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
iv:
	t1 = 2367
	et = m.Env.PyDict_New(m)
	a = m.M
	if et == 0 {
		J = t1
		goto f
	}
	Ru = m.G1
	aIY = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[435])))
	aIZ = *(*int32)(unsafe.Add(a, uint32(Ru)+uint32(_consts[168])))
	aI0 = m.Env.PyDict_SetItem(m, et, aIY, aIZ)
	a = m.M
	if aI0 < 0 {
		goto cU
	}
	Rv = m.G1
	aI1 = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[140])))
	aI2 = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[168])))
	aI3 = m.Env.PyDict_SetItem(m, et, aI1, aI2)
	a = m.M
	if aI3 < 0 {
		goto cU
	}
	mL = m.G1
	t2 = 0
	aI4 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[561])))
	aI5 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[113])))
	aI6 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[1])))
	aI7 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[562])))
	eu = Fn8730(m, mL+895472, t2, aI4, t2, aI5, aI6, aI7)
	a = m.M
	if eu == t2 {
		goto cU
	}
	aI8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eu)+76)) = et
	mM = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < mM {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = mM + 1
	if mM == 1073741823 {
		goto cV
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = mM
	if mM != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
cV:
	aI9 = *(*int32)(unsafe.Add(a, uint32(e)))
	aJa = m.G16
	aJb = m.G1
	Rw = *(*int32)(unsafe.Add(a, uint32(aJb)+uint32(_consts[563])))
	if aI9 != aJa {
		goto qH
	}
	aJc = m.Env.PyDict_SetItem(m, b, Rw, eu)
	a = m.M
	Rx = aJc
qI:
	if 0 <= Rx {
		goto qJ
	}
	Ry = 0
	r = Ry
	s = eu
	t = Ry
	u = b
	v = t1
	goto b
cU:
	ow = 0
	f = d
	g = c
	h = ow
	i = ow
	j = ow
	k = ow
	l = b
	n = ow
	o = et
	p = t1
	goto a
qH:
	aJd = m.Env.PyObject_SetItem(m, b, Rw, eu)
	a = m.M
	Rx = aJd
	goto qI
qJ:
	Rz = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < Rz {
		goto iw
	}
	RA = Rz + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = RA
	if RA != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
iw:
	t3 = 2378
	ev = m.Env.PyDict_New(m)
	a = m.M
	if ev == 0 {
		J = t3
		goto f
	}
	RB = m.G1
	aJe = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[152])))
	aJf = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[85])))
	aJg = m.Env.PyDict_SetItem(m, ev, aJe, aJf)
	a = m.M
	if aJg < 0 {
		goto cW
	}
	RC = m.G1
	aJh = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[140])))
	aJi = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[472])))
	aJj = m.Env.PyDict_SetItem(m, ev, aJh, aJi)
	a = m.M
	if aJj < 0 {
		goto cW
	}
	mN = m.G1
	t4 = 0
	aJk = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[564])))
	aJl = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[113])))
	aJm = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[1])))
	aJn = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[565])))
	ew = Fn8730(m, mN+895488, t4, aJk, t4, aJl, aJm, aJn)
	a = m.M
	if ew == t4 {
		goto cW
	}
	aJo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ew)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ew)+76)) = ev
	mO = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < mO {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = mO + 1
	if mO == 1073741823 {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = mO
	if mO != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
cX:
	aJp = *(*int32)(unsafe.Add(a, uint32(e)))
	aJq = m.G16
	aJr = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(aJr)+uint32(_consts[566])))
	if aJp != aJq {
		goto qK
	}
	aJs = m.Env.PyDict_SetItem(m, b, RD, ew)
	a = m.M
	RE = aJs
qL:
	if 0 <= RE {
		goto qM
	}
	mP = 0
	f = d
	g = c
	h = mP
	i = mP
	j = mP
	k = mP
	l = b
	n = mP
	o = ew
	p = t3
	goto a
cW:
	Zh = 0
	r = Zh
	s = ev
	t = Zh
	u = b
	v = t3
	goto b
qK:
	aJt = m.Env.PyObject_SetItem(m, b, RD, ew)
	a = m.M
	RE = aJt
	goto qL
qM:
	RF = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < RF {
		goto ix
	}
	RG = RF + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = RG
	if RG != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, ew)
	a = m.M
ix:
	t5 = 2415
	ex = m.Env.PyDict_New(m)
	a = m.M
	if ex == 0 {
		J = t5
		goto f
	}
	RH = m.G1
	aJu = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[435])))
	aJv = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[168])))
	aJw = m.Env.PyDict_SetItem(m, ex, aJu, aJv)
	a = m.M
	if aJw < 0 {
		goto cY
	}
	RI = m.G1
	aJx = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[140])))
	aJy = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[168])))
	aJz = m.Env.PyDict_SetItem(m, ex, aJx, aJy)
	a = m.M
	if aJz < 0 {
		goto cY
	}
	mQ = m.G1
	t6 = 0
	aJA = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[567])))
	aJB = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[113])))
	aJC = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[1])))
	aJD = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[568])))
	ey = Fn8730(m, mQ+895504, t6, aJA, t6, aJB, aJC, aJD)
	a = m.M
	if ey == t6 {
		goto cY
	}
	aJE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ey)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ey)+76)) = ex
	mR = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < mR {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = mR + 1
	if mR == 1073741823 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = mR
	if mR != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, ex)
	a = m.M
cZ:
	aJF = *(*int32)(unsafe.Add(a, uint32(e)))
	aJG = m.G16
	aJH = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(aJH)+uint32(_consts[569])))
	if aJF != aJG {
		goto qN
	}
	aJI = m.Env.PyDict_SetItem(m, b, RJ, ey)
	a = m.M
	RK = aJI
qO:
	if 0 <= RK {
		goto qP
	}
	RL = 0
	r = RL
	s = ey
	t = RL
	u = b
	v = t5
	goto b
cY:
	ov = 0
	f = d
	g = c
	h = ov
	i = ov
	j = ov
	k = ov
	l = b
	n = ov
	o = ex
	p = t5
	goto a
qN:
	aJJ = m.Env.PyObject_SetItem(m, b, RJ, ey)
	a = m.M
	RK = aJJ
	goto qO
qP:
	RM = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < RM {
		goto iy
	}
	RN = RM + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = RN
	if RN != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, ey)
	a = m.M
iy:
	t7 = 2426
	ez = m.Env.PyDict_New(m)
	a = m.M
	if ez == 0 {
		J = t7
		goto f
	}
	RO = m.G1
	aJK = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[570])))
	aJL = *(*int32)(unsafe.Add(a, uint32(RO)+uint32(_consts[122])))
	aJM = m.Env.PyDict_SetItem(m, ez, aJK, aJL)
	a = m.M
	if aJM < 0 {
		goto c0
	}
	RP = m.G1
	aJN = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[140])))
	aJO = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[120])))
	aJP = m.Env.PyDict_SetItem(m, ez, aJN, aJO)
	a = m.M
	if aJP < 0 {
		goto c0
	}
	mS = m.G1
	t8 = 0
	aJQ = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[571])))
	aJR = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[113])))
	aJS = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[1])))
	aJT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[572])))
	eA = Fn8730(m, mS+895520, t8, aJQ, t8, aJR, aJS, aJT)
	a = m.M
	if eA == t8 {
		goto c0
	}
	aJU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eA)+76)) = ez
	mT = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < mT {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = mT + 1
	if mT == 1073741823 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = mT
	if mT != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, ez)
	a = m.M
c1:
	aJV = *(*int32)(unsafe.Add(a, uint32(e)))
	aJW = m.G16
	aJX = m.G1
	RQ = *(*int32)(unsafe.Add(a, uint32(aJX)+uint32(_consts[573])))
	if aJV != aJW {
		goto qQ
	}
	aJY = m.Env.PyDict_SetItem(m, b, RQ, eA)
	a = m.M
	RR = aJY
qR:
	if 0 <= RR {
		goto qS
	}
	mU = 0
	f = d
	g = c
	h = mU
	i = mU
	j = mU
	k = mU
	l = b
	n = mU
	o = eA
	p = t7
	goto a
c0:
	Zg = 0
	r = Zg
	s = ez
	t = Zg
	u = b
	v = t7
	goto b
qQ:
	aJZ = m.Env.PyObject_SetItem(m, b, RQ, eA)
	a = m.M
	RR = aJZ
	goto qR
qS:
	RS = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < RS {
		goto iz
	}
	RT = RS + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = RT
	if RT != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, eA)
	a = m.M
iz:
	t9 = 2474
	eB = m.Env.PyDict_New(m)
	a = m.M
	if eB == 0 {
		J = t9
		goto f
	}
	RU = m.G1
	aJ0 = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[574])))
	aJ1 = *(*int32)(unsafe.Add(a, uint32(RU)+uint32(_consts[119])))
	aJ2 = m.Env.PyDict_SetItem(m, eB, aJ0, aJ1)
	a = m.M
	if aJ2 < 0 {
		goto c2
	}
	RV = m.G1
	aJ3 = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[140])))
	aJ4 = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[575])))
	aJ5 = m.Env.PyDict_SetItem(m, eB, aJ3, aJ4)
	a = m.M
	if aJ5 < 0 {
		goto c2
	}
	mV = m.G1
	ua = 0
	aJ6 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[576])))
	aJ7 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[113])))
	aJ8 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[1])))
	aJ9 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[577])))
	eC = Fn8730(m, mV+895536, ua, aJ6, ua, aJ7, aJ8, aJ9)
	a = m.M
	if eC == ua {
		goto c2
	}
	aKa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eC)+76)) = eB
	mW = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < mW {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = mW + 1
	if mW == 1073741823 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = mW
	if mW != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, eB)
	a = m.M
c3:
	aKb = *(*int32)(unsafe.Add(a, uint32(e)))
	aKc = m.G16
	aKd = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(aKd)+uint32(_consts[578])))
	if aKb != aKc {
		goto qT
	}
	aKe = m.Env.PyDict_SetItem(m, b, RW, eC)
	a = m.M
	RX = aKe
qU:
	if 0 <= RX {
		goto qV
	}
	RY = 0
	r = RY
	s = eC
	t = RY
	u = b
	v = t9
	goto b
c2:
	ou = 0
	f = d
	g = c
	h = ou
	i = ou
	j = ou
	k = ou
	l = b
	n = ou
	o = eB
	p = t9
	goto a
qT:
	aKf = m.Env.PyObject_SetItem(m, b, RW, eC)
	a = m.M
	RX = aKf
	goto qU
qV:
	RZ = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < RZ {
		goto iA
	}
	R0 = RZ + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = R0
	if R0 != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
iA:
	ub = 2502
	eD = m.Env.PyDict_New(m)
	a = m.M
	if eD != 0 {
		goto qW
	}
	uc = 0
	qo = uc
	qp = uc
	qq = b
	qr = uc
	qs = ub
c4:
	fX = qo
	fY = qp
	fZ = 0
	f0 = qq
	f1 = qr
	f2 = qs
	goto A
c5:
	Zf = 0
	r = Zf
	s = eD
	t = Zf
	u = b
	v = ub
	goto b
g:
	u0 = 0
	fX = u0
	fY = u0
	fZ = u0
	f0 = K
	f1 = L
	f2 = N
	goto A
F:
	K = b
	L = 0
	N = it
	goto g
c6:
	ot = 0
	f = d
	g = c
	h = ot
	i = ot
	j = ot
	k = ot
	l = b
	n = ot
	o = eF
	p = ue
	goto a
c7:
	Ze = 0
	r = Ze
	s = eH
	t = Ze
	u = b
	v = ug
	goto b
M:
	os = 0
	f = d
	g = c
	h = os
	i = os
	j = os
	k = os
	l = b
	n = os
	o = a5
	p = ui
	goto a
G:
	Zd = 0
	fX = Zd
	fY = Q
	fZ = Zd
	f0 = b
	f1 = ir
	f2 = is
	goto A
ab:
	ir = ap
	is = 2593
	goto G
u:
	Zc = 0
	fX = Zc
	fY = Q
	fZ = Zc
	f0 = b
	f1 = aT
	f2 = aU
	goto A
ac:
	aT = 0
	aU = qw
	goto u
c8:
	Zb = 0
	r = Zb
	s = eK
	t = Zb
	u = b
	v = un
	goto b
c9:
	or = 0
	f = d
	g = c
	h = or
	i = or
	j = or
	k = or
	l = b
	n = or
	o = eM
	p = up
	goto a
ad:
	Za = 0
	r = Za
	s = b3
	t = Za
	u = b
	v = ur
	goto b
ae:
	oq = 0
	f = d
	g = c
	h = oq
	i = oq
	j = oq
	k = oq
	l = b
	n = oq
	o = b4
	p = 2668
	goto a
af:
	Y9 = 0
	r = Y9
	s = b5
	t = Y9
	u = b
	v = 2674
	goto b
iB:
	op = 0
	f = d
	g = c
	h = op
	i = op
	j = op
	k = op
	l = b
	n = op
	o = fD
	p = 2695
	goto a
da:
	Y8 = 0
	r = Y8
	s = eS
	t = Y8
	u = b
	v = 2706
	goto b
B:
	af = aa
	ag = 2727
	goto l
iC:
	Y7 = 0
	fh = d
	fi = c
	fj = Y3
	fk = Y4
	fl = Y7
	fm = Y7
	fn = Y5
	fo = Y6
	goto D
r:
	Y2 = 0
	Y3 = Y2
	Y4 = Y2
	Y5 = aG
	Y6 = aH
	goto iC
w:
	aG = Y
	aH = 2776
	goto r
ag:
	af = aP
	ag = 2846
	goto l
db:
	qv = 0
	fh = d
	fi = c
	fj = qv
	fk = qv
	fl = qv
	fm = qv
	fn = eU
	fo = 2857
	goto D
ah:
	af = aQ
	ag = 2872
	goto l
N:
	qu = 0
	fh = d
	fi = c
	fj = qu
	fk = qu
	fl = qu
	fm = qu
	fn = a9
	fo = 2912
	goto D
iD:
	af = b6
	ag = 2976
	goto l
iE:
	aG = Y1
	aH = 2981
	goto r
iF:
	Y3 = 0
	Y4 = fJ
	Y5 = Y0
	Y6 = 2981
	goto iC
iG:
	uZ = 0
	fX = uZ
	fY = fJ
	fZ = uZ
	f0 = YZ
	f1 = uZ
	f2 = 2981
	goto A
dc:
	qt = 0
	fh = d
	fi = c
	fj = qt
	fk = qt
	fl = qt
	fm = qt
	fn = eV
	fo = 2985
	goto D
dd:
	oo = 0
	f = d
	g = c
	h = oo
	i = oo
	j = oo
	k = oo
	l = O
	n = oo
	o = eW
	p = 2995
	goto a
ai:
	on = 0
	f = d
	g = c
	h = on
	i = on
	j = on
	k = on
	l = O
	n = on
	o = b7
	p = 3056
	goto a
iH:
	YY = 0
	r = YY
	s = fL
	t = YY
	u = O
	v = 3067
	goto b
qW:
	R1 = m.G1
	aKg = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[459])))
	aKh = *(*int32)(unsafe.Add(a, uint32(R1)+uint32(_consts[102])))
	aKi = m.Env.PyDict_SetItem(m, eD, aKg, aKh)
	a = m.M
	if aKi < 0 {
		goto c5
	}
	R2 = m.G1
	aKj = *(*int32)(unsafe.Add(a, uint32(R2)+uint32(_consts[140])))
	aKk = *(*int32)(unsafe.Add(a, uint32(R2)+uint32(_consts[102])))
	aKl = m.Env.PyDict_SetItem(m, eD, aKj, aKk)
	a = m.M
	if aKl < 0 {
		goto c5
	}
	mX = m.G1
	ud = 0
	aKm = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[579])))
	aKn = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[113])))
	aKo = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[1])))
	aKp = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[580])))
	eE = Fn8730(m, mX+895552, ud, aKm, ud, aKn, aKo, aKp)
	a = m.M
	if eE == ud {
		goto c5
	}
	aKq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eE)+76)) = eD
	mY = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < mY {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = mY + 1
	if mY == 1073741823 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(eD))) = mY
	if mY != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
de:
	aKr = *(*int32)(unsafe.Add(a, uint32(e)))
	aKs = m.G16
	aKt = m.G1
	R3 = *(*int32)(unsafe.Add(a, uint32(aKt)+uint32(_consts[581])))
	if aKr != aKs {
		goto qX
	}
	aKu = m.Env.PyDict_SetItem(m, b, R3, eE)
	a = m.M
	R4 = aKu
qY:
	if 0 <= R4 {
		goto qZ
	}
	mZ = 0
	f = d
	g = c
	h = mZ
	i = mZ
	j = mZ
	k = mZ
	l = b
	n = mZ
	o = eE
	p = ub
	goto a
qX:
	aKv = m.Env.PyObject_SetItem(m, b, R3, eE)
	a = m.M
	R4 = aKv
	goto qY
qZ:
	R5 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < R5 {
		goto iI
	}
	R6 = R5 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = R6
	if R6 != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
iI:
	ue = 2529
	eF = m.Env.PyDict_New(m)
	a = m.M
	if eF == 0 {
		it = ue
		goto F
	}
	R7 = m.G1
	aKw = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[582])))
	aKx = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[121])))
	aKy = m.Env.PyDict_SetItem(m, eF, aKw, aKx)
	a = m.M
	if aKy < 0 {
		goto c6
	}
	R8 = m.G1
	aKz = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[140])))
	aKA = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[553])))
	aKB = m.Env.PyDict_SetItem(m, eF, aKz, aKA)
	a = m.M
	if aKB < 0 {
		goto c6
	}
	m0 = m.G1
	uf = 0
	aKC = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[583])))
	aKD = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[113])))
	aKE = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[1])))
	aKF = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[584])))
	eG = Fn8730(m, m0+895568, uf, aKC, uf, aKD, aKE, aKF)
	a = m.M
	if eG == uf {
		goto c6
	}
	aKG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+76)) = eF
	m1 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < m1 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = m1 + 1
	if m1 == 1073741823 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = m1
	if m1 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
df:
	aKH = *(*int32)(unsafe.Add(a, uint32(e)))
	aKI = m.G16
	aKJ = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(aKJ)+uint32(_consts[585])))
	if aKH != aKI {
		goto q0
	}
	aKK = m.Env.PyDict_SetItem(m, b, R9, eG)
	a = m.M
	Sa = aKK
q1:
	if 0 <= Sa {
		goto q2
	}
	Sb = 0
	r = Sb
	s = eG
	t = Sb
	u = b
	v = ue
	goto b
q0:
	aKL = m.Env.PyObject_SetItem(m, b, R9, eG)
	a = m.M
	Sa = aKL
	goto q1
q2:
	Sc = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < Sc {
		goto iJ
	}
	Sd = Sc + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = Sd
	if Sd != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
iJ:
	ug = 2540
	eH = m.Env.PyDict_New(m)
	a = m.M
	if eH == 0 {
		it = ug
		goto F
	}
	Se = m.G1
	aKM = *(*int32)(unsafe.Add(a, uint32(Se)+uint32(_consts[586])))
	aKN = *(*int32)(unsafe.Add(a, uint32(Se)+uint32(_consts[101])))
	aKO = m.Env.PyDict_SetItem(m, eH, aKM, aKN)
	a = m.M
	if aKO < 0 {
		goto c7
	}
	Sf = m.G1
	aKP = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[140])))
	aKQ = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[101])))
	aKR = m.Env.PyDict_SetItem(m, eH, aKP, aKQ)
	a = m.M
	if aKR < 0 {
		goto c7
	}
	m2 = m.G1
	uh = 0
	aKS = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[587])))
	aKT = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[113])))
	aKU = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[1])))
	aKV = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[588])))
	eI = Fn8730(m, m2+895584, uh, aKS, uh, aKT, aKU, aKV)
	a = m.M
	if eI == uh {
		goto c7
	}
	aKW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eI)+76)) = eH
	m3 = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < m3 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = m3 + 1
	if m3 == 1073741823 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(eH))) = m3
	if m3 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
dg:
	aKX = *(*int32)(unsafe.Add(a, uint32(e)))
	aKY = m.G16
	aKZ = m.G1
	Sg = *(*int32)(unsafe.Add(a, uint32(aKZ)+uint32(_consts[589])))
	if aKX != aKY {
		goto q3
	}
	aK0 = m.Env.PyDict_SetItem(m, b, Sg, eI)
	a = m.M
	Sh = aK0
q4:
	if 0 <= Sh {
		goto q5
	}
	m4 = 0
	f = d
	g = c
	h = m4
	i = m4
	j = m4
	k = m4
	l = b
	n = m4
	o = eI
	p = ug
	goto a
q3:
	aK1 = m.Env.PyObject_SetItem(m, b, Sg, eI)
	a = m.M
	Sh = aK1
	goto q4
q5:
	Si = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < Si {
		goto iK
	}
	Sj = Si + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = Sj
	if Sj != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
iK:
	ui = 2570
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		it = ui
		goto F
	}
	Sk = m.G1
	aK2 = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[459])))
	aK3 = *(*int32)(unsafe.Add(a, uint32(Sk)+uint32(_consts[102])))
	aK4 = m.Env.PyDict_SetItem(m, a5, aK2, aK3)
	a = m.M
	if aK4 < 0 {
		goto M
	}
	Sl = m.G1
	aK5 = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[49])))
	aK6 = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[47])))
	aK7 = m.Env.PyDict_SetItem(m, a5, aK5, aK6)
	a = m.M
	if aK7 < 0 {
		goto M
	}
	Sm = m.G1
	aK8 = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[590])))
	aK9 = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[591])))
	aLa = m.Env.PyDict_SetItem(m, a5, aK8, aK9)
	a = m.M
	if aLa < 0 {
		goto M
	}
	Sn = m.G1
	aLb = *(*int32)(unsafe.Add(a, uint32(Sn)+uint32(_consts[140])))
	aLc = *(*int32)(unsafe.Add(a, uint32(Sn)+uint32(_consts[171])))
	aLd = m.Env.PyDict_SetItem(m, a5, aLb, aLc)
	a = m.M
	if aLd < 0 {
		goto M
	}
	m5 = m.G1
	uj = 0
	aLe = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[592])))
	aLf = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[113])))
	aLg = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[1])))
	aLh = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[593])))
	eJ = Fn8730(m, m5+895600, uj, aLe, uj, aLf, aLg, aLh)
	a = m.M
	if eJ == uj {
		goto M
	}
	aLi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+76)) = a5
	m6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < m6 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = m6 + 1
	if m6 == 1073741823 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = m6
	if m6 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
dh:
	aLj = *(*int32)(unsafe.Add(a, uint32(e)))
	aLk = m.G16
	aLl = m.G1
	So = *(*int32)(unsafe.Add(a, uint32(aLl)+uint32(_consts[594])))
	if aLj != aLk {
		goto q6
	}
	aLm = m.Env.PyDict_SetItem(m, b, So, eJ)
	a = m.M
	Sp = aLm
q7:
	if 0 <= Sp {
		goto q8
	}
	Sq = 0
	r = Sq
	s = eJ
	t = Sq
	u = b
	v = ui
	goto b
q6:
	aLn = m.Env.PyObject_SetItem(m, b, So, eJ)
	a = m.M
	Sp = aLn
	goto q7
q8:
	Sr = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < Sr {
		goto iL
	}
	Ss = Sr + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = Ss
	if Ss != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
iL:
	m7 = m.G1
	aLo = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[4])))
	aLp = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[595])))
	aLq = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[596])))
	aLr = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[113])))
	aLs = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[597])))
	Q = Fn8727(m, 0, aLo, aLp, aLq, aLr, aLs)
	a = m.M
	if Q == 0 {
		af = b
		ag = 2585
		goto l
	}
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		St = 0
		r = St
		s = Q
		t = St
		u = b
		v = 2593
		goto b
	}
	Su = m.G1
	aLt = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[598])))
	aLu = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[599])))
	aLv = m.Env.PyDict_SetItem(m, ap, aLt, aLu)
	a = m.M
	if aLv < 0 {
		goto ab
	}
	Sv = m.G1
	aLw = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[600])))
	aLx = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[601])))
	aLy = m.Env.PyDict_SetItem(m, ap, aLw, aLx)
	a = m.M
	if aLy < 0 {
		goto ab
	}
	Sw = m.G1
	aLz = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[602])))
	aLA = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[603])))
	aLB = m.Env.PyDict_SetItem(m, ap, aLz, aLA)
	a = m.M
	if aLB < 0 {
		goto ab
	}
	Sx = m.G1
	aLC = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[604])))
	aLD = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[605])))
	aLE = m.Env.PyDict_SetItem(m, ap, aLC, aLD)
	a = m.M
	if aLE < 0 {
		goto ab
	}
	Sy = m.G1
	aLF = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[606])))
	aLG = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[607])))
	aLH = m.Env.PyDict_SetItem(m, ap, aLF, aLG)
	a = m.M
	if !(0 <= aLH) {
		aT = ap
		aU = 2593
		goto u
	}
	aLI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aLJ = m.G16
	aLK = m.G1
	Sz = *(*int32)(unsafe.Add(a, uint32(aLK)+uint32(_consts[608])))
	if aLI != aLJ {
		goto q9
	}
	aLL = m.Env.PyDict_SetItem(m, Q, Sz, ap)
	a = m.M
	SA = aLL
ra:
	if 0 <= SA {
		goto rb
	}
	aT = ap
	aU = 2592
	goto u
q9:
	aLM = m.Env.PyObject_SetItem(m, Q, Sz, ap)
	a = m.M
	SA = aLM
	goto ra
rb:
	SB = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < SB {
		goto iM
	}
	SC = SB + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = SC
	if SC != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
iM:
	uk = 2600
	a6 = m.Env.PyDict_New(m)
	a = m.M
	if a6 == 0 {
		qw = uk
		goto ac
	}
	SD = m.G1
	aLN = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[609])))
	aLO = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[610])))
	aLP = m.Env.PyDict_SetItem(m, a6, aLN, aLO)
	a = m.M
	if aLP < 0 {
		ir = a6
		is = uk
		goto G
	}
	SE = m.G1
	aLQ = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[611])))
	aLR = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[612])))
	aLS = m.Env.PyDict_SetItem(m, a6, aLQ, aLR)
	a = m.M
	if aLS < 0 {
		aT = a6
		aU = uk
		goto u
	}
	aLT = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aLU = m.G16
	aLV = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(aLV)+uint32(_consts[613])))
	if aLT != aLU {
		goto rc
	}
	aLW = m.Env.PyDict_SetItem(m, Q, SF, a6)
	a = m.M
	SG = aLW
rd:
	if 0 <= SG {
		goto re
	}
	aT = a6
	aU = 2599
	goto u
rc:
	aLX = m.Env.PyObject_SetItem(m, Q, SF, a6)
	a = m.M
	SG = aLX
	goto rd
re:
	SH = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < SH {
		goto iN
	}
	SI = SH + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = SI
	if SI != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
iN:
	qa = 2604
	aF = m.Env.PyDict_New(m)
	a = m.M
	if aF == 0 {
		qw = qa
		goto ac
	}
	SJ = m.G1
	aLY = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[609])))
	aLZ = *(*int32)(unsafe.Add(a, uint32(SJ)+uint32(_consts[610])))
	aL0 = m.Env.PyDict_SetItem(m, aF, aLY, aLZ)
	a = m.M
	if aL0 < 0 {
		ir = aF
		is = qa
		goto G
	}
	SK = m.G1
	aL1 = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[611])))
	aL2 = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[612])))
	aL3 = m.Env.PyDict_SetItem(m, aF, aL1, aL2)
	a = m.M
	if aL3 < 0 {
		ir = aF
		is = qa
		goto G
	}
	aL4 = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(aL4)+uint32(_consts[614])))
	aL5 = m.Env.PyDict_SetItem(m, aF, SL, SL)
	a = m.M
	if aL5 < 0 {
		aT = aF
		aU = qa
		goto u
	}
	aL6 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aL7 = m.G16
	aL8 = m.G1
	SM = *(*int32)(unsafe.Add(a, uint32(aL8)+uint32(_consts[615])))
	if aL6 != aL7 {
		goto rf
	}
	aL9 = m.Env.PyDict_SetItem(m, Q, SM, aF)
	a = m.M
	SN = aL9
rg:
	if 0 <= SN {
		goto rh
	}
	aT = aF
	aU = 2603
	goto u
rf:
	aMa = m.Env.PyObject_SetItem(m, Q, SM, aF)
	a = m.M
	SN = aMa
	goto rg
rh:
	SO = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < SO {
		goto iO
	}
	SP = SO + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = SP
	if SP != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
iO:
	ul = 2609
	a7 = m.Env.PyDict_New(m)
	a = m.M
	if a7 == 0 {
		qw = ul
		goto ac
	}
	SQ = m.G1
	aMb = *(*int32)(unsafe.Add(a, uint32(SQ)+uint32(_consts[609])))
	aMc = *(*int32)(unsafe.Add(a, uint32(SQ)+uint32(_consts[616])))
	aMd = m.Env.PyDict_SetItem(m, a7, aMb, aMc)
	a = m.M
	if aMd < 0 {
		ir = a7
		is = ul
		goto G
	}
	SR = m.G1
	aMe = *(*int32)(unsafe.Add(a, uint32(SR)+uint32(_consts[611])))
	aMf = *(*int32)(unsafe.Add(a, uint32(SR)+uint32(_consts[617])))
	aMg = m.Env.PyDict_SetItem(m, a7, aMe, aMf)
	a = m.M
	if aMg < 0 {
		aT = a7
		aU = ul
		goto u
	}
	aMh = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aMi = m.G16
	aMj = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(aMj)+uint32(_consts[618])))
	if aMh != aMi {
		goto ri
	}
	aMk = m.Env.PyDict_SetItem(m, Q, SS, a7)
	a = m.M
	ST = aMk
rj:
	if 0 <= ST {
		goto rk
	}
	aT = a7
	aU = 2608
	goto u
ri:
	aMl = m.Env.PyObject_SetItem(m, Q, SS, a7)
	a = m.M
	ST = aMl
	goto rj
rk:
	SU = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < SU {
		goto iP
	}
	SV = SU + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = SV
	if SV != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
iP:
	um = 2613
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		qw = um
		goto ac
	}
	SW = m.G1
	aMm = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[609])))
	aMn = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[619])))
	aMo = m.Env.PyDict_SetItem(m, a8, aMm, aMn)
	a = m.M
	if aMo < 0 {
		ir = a8
		is = um
		goto G
	}
	SX = m.G1
	aMp = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[611])))
	aMq = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[620])))
	aMr = m.Env.PyDict_SetItem(m, a8, aMp, aMq)
	a = m.M
	if aMr < 0 {
		aT = a8
		aU = um
		goto u
	}
	aMs = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aMt = m.G16
	aMu = m.G1
	SY = *(*int32)(unsafe.Add(a, uint32(aMu)+uint32(_consts[621])))
	if aMs != aMt {
		goto rl
	}
	aMv = m.Env.PyDict_SetItem(m, Q, SY, a8)
	a = m.M
	SZ = aMv
rm:
	if 0 <= SZ {
		goto rn
	}
	aT = a8
	aU = 2612
	goto u
rl:
	aMw = m.Env.PyObject_SetItem(m, Q, SY, a8)
	a = m.M
	SZ = aMw
	goto rm
rn:
	S0 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < S0 {
		goto iQ
	}
	S1 = S0 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = S1
	if S1 != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
iQ:
	S2 = m.G1
	aMx = *(*int32)(unsafe.Add(a, uint32(S2)+uint32(_consts[4])))
	aMy = *(*int32)(unsafe.Add(a, uint32(S2)+uint32(_consts[595])))
	aMz = m.G8
	fC = Fn8728(m, aMz, aMy, aMx, Q)
	a = m.M
	if fC == 0 {
		aT = 0
		aU = 2585
		goto u
	}
	aMA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	aMB = *(*int32)(unsafe.Add(a, uint32(e)))
	aMC = m.G16
	aMD = m.G1
	S3 = *(*int32)(unsafe.Add(a, uint32(aMD)+uint32(_consts[595])))
	if aMB != aMC {
		goto ro
	}
	aME = m.Env.PyDict_SetItem(m, b, S3, fC)
	a = m.M
	S4 = aME
rp:
	if 0 <= S4 {
		goto rq
	}
	qb = 0
	f = d
	g = c
	h = qb
	i = Q
	j = qb
	k = qb
	l = b
	n = qb
	o = fC
	p = 2585
	goto a
ro:
	aMF = m.Env.PyObject_SetItem(m, b, S3, fC)
	a = m.M
	S4 = aMF
	goto rp
rq:
	S5 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < S5 {
		goto iR
	}
	S6 = S5 + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = S6
	if S6 != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
iR:
	S7 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < S7 {
		goto iS
	}
	S8 = S7 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = S8
	if S8 != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
iS:
	un = 2617
	eK = m.Env.PyDict_New(m)
	a = m.M
	if eK == 0 {
		it = un
		goto F
	}
	S9 = m.G1
	aMG = *(*int32)(unsafe.Add(a, uint32(S9)+uint32(_consts[393])))
	aMH = *(*int32)(unsafe.Add(a, uint32(S9)+uint32(_consts[394])))
	aMI = m.Env.PyDict_SetItem(m, eK, aMG, aMH)
	a = m.M
	if aMI < 0 {
		goto c8
	}
	Ta = m.G1
	aMJ = *(*int32)(unsafe.Add(a, uint32(Ta)+uint32(_consts[140])))
	aMK = *(*int32)(unsafe.Add(a, uint32(Ta)+uint32(_consts[102])))
	aML = m.Env.PyDict_SetItem(m, eK, aMJ, aMK)
	a = m.M
	if aML < 0 {
		goto c8
	}
	m8 = m.G1
	uo = 0
	aMM = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[622])))
	aMN = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[113])))
	aMO = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[1])))
	aMP = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[623])))
	eL = Fn8730(m, m8+895616, uo, aMM, uo, aMN, aMO, aMP)
	a = m.M
	if eL == uo {
		goto c8
	}
	aMQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eL)+76)) = eK
	m9 = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < m9 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = m9 + 1
	if m9 == 1073741823 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(eK))) = m9
	if m9 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
di:
	aMR = *(*int32)(unsafe.Add(a, uint32(e)))
	aMS = m.G16
	aMT = m.G1
	Tb = *(*int32)(unsafe.Add(a, uint32(aMT)+uint32(_consts[624])))
	if aMR != aMS {
		goto rr
	}
	aMU = m.Env.PyDict_SetItem(m, b, Tb, eL)
	a = m.M
	Tc = aMU
rs:
	if 0 <= Tc {
		goto rt
	}
	na = 0
	f = d
	g = c
	h = na
	i = na
	j = na
	k = na
	l = b
	n = na
	o = eL
	p = un
	goto a
rr:
	aMV = m.Env.PyObject_SetItem(m, b, Tb, eL)
	a = m.M
	Tc = aMV
	goto rs
rt:
	Td = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < Td {
		goto iT
	}
	Te = Td + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = Te
	if Te != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
iT:
	up = 2629
	eM = m.Env.PyDict_New(m)
	a = m.M
	if eM == 0 {
		it = up
		goto F
	}
	Tf = m.G1
	aMW = *(*int32)(unsafe.Add(a, uint32(Tf)+uint32(_consts[459])))
	aMX = *(*int32)(unsafe.Add(a, uint32(Tf)+uint32(_consts[102])))
	aMY = m.Env.PyDict_SetItem(m, eM, aMW, aMX)
	a = m.M
	if aMY < 0 {
		goto c9
	}
	Tg = m.G1
	aMZ = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[140])))
	aM0 = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[625])))
	aM1 = m.Env.PyDict_SetItem(m, eM, aMZ, aM0)
	a = m.M
	if aM1 < 0 {
		goto c9
	}
	nb = m.G1
	uq = 0
	aM2 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[626])))
	aM3 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[113])))
	aM4 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[1])))
	aM5 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[627])))
	eN = Fn8730(m, nb+895632, uq, aM2, uq, aM3, aM4, aM5)
	a = m.M
	if eN == uq {
		goto c9
	}
	aM6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eN)+76)) = eM
	nc = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < nc {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = nc + 1
	if nc == 1073741823 {
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(eM))) = nc
	if nc != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
dj:
	aM7 = *(*int32)(unsafe.Add(a, uint32(e)))
	aM8 = m.G16
	aM9 = m.G1
	Th = *(*int32)(unsafe.Add(a, uint32(aM9)+uint32(_consts[628])))
	if aM7 != aM8 {
		goto ru
	}
	aNa = m.Env.PyDict_SetItem(m, b, Th, eN)
	a = m.M
	Ti = aNa
rv:
	if 0 <= Ti {
		goto rw
	}
	Tj = 0
	r = Tj
	s = eN
	t = Tj
	u = b
	v = up
	goto b
ru:
	aNb = m.Env.PyObject_SetItem(m, b, Th, eN)
	a = m.M
	Ti = aNb
	goto rv
rw:
	Tk = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < Tk {
		goto iU
	}
	Tl = Tk + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = Tl
	if Tl != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
iU:
	ur = 2665
	b3 = m.Env.PyDict_New(m)
	a = m.M
	if b3 == 0 {
		it = ur
		goto F
	}
	Tm = m.G1
	aNc = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[152])))
	aNd = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[85])))
	aNe = m.Env.PyDict_SetItem(m, b3, aNc, aNd)
	a = m.M
	if aNe < 0 {
		goto ad
	}
	Tn = m.G1
	aNf = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[629])))
	aNg = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[168])))
	aNh = m.Env.PyDict_SetItem(m, b3, aNf, aNg)
	a = m.M
	if aNh < 0 {
		goto ad
	}
	To = m.G1
	aNi = *(*int32)(unsafe.Add(a, uint32(To)+uint32(_consts[140])))
	aNj = *(*int32)(unsafe.Add(a, uint32(To)+uint32(_consts[102])))
	aNk = m.Env.PyDict_SetItem(m, b3, aNi, aNj)
	a = m.M
	if aNk < 0 {
		goto ad
	}
	nd = m.G1
	us = 0
	aNl = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[630])))
	aNm = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[113])))
	aNn = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[1])))
	aNo = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[631])))
	eO = Fn8730(m, nd+895648, us, aNl, us, aNm, aNn, aNo)
	a = m.M
	if eO == us {
		goto ad
	}
	aNp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eO)+76)) = b3
	ne = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ne {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ne + 1
	if ne == 1073741823 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = ne
	if ne != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
dk:
	aNq = *(*int32)(unsafe.Add(a, uint32(e)))
	aNr = m.G16
	aNs = m.G1
	Tp = *(*int32)(unsafe.Add(a, uint32(aNs)+uint32(_consts[632])))
	if aNq != aNr {
		goto rx
	}
	aNt = m.Env.PyDict_SetItem(m, b, Tp, eO)
	a = m.M
	Tq = aNt
ry:
	if 0 <= Tq {
		goto rz
	}
	nf = 0
	f = d
	g = c
	h = nf
	i = nf
	j = nf
	k = nf
	l = b
	n = nf
	o = eO
	p = ur
	goto a
rx:
	aNu = m.Env.PyObject_SetItem(m, b, Tp, eO)
	a = m.M
	Tq = aNu
	goto ry
rz:
	Tr = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < Tr {
		goto iV
	}
	Ts = Tr + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = Ts
	if Ts != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
iV:
	b4 = m.Env.PyDict_New(m)
	a = m.M
	if b4 == 0 {
		K = b
		L = 0
		N = 2668
		goto g
	}
	Tt = m.G1
	aNv = *(*int32)(unsafe.Add(a, uint32(Tt)+uint32(_consts[633])))
	aNw = *(*int32)(unsafe.Add(a, uint32(Tt)+uint32(_consts[111])))
	aNx = m.Env.PyDict_SetItem(m, b4, aNv, aNw)
	a = m.M
	if aNx < 0 {
		goto ae
	}
	Tu = m.G1
	aNy = *(*int32)(unsafe.Add(a, uint32(Tu)+uint32(_consts[634])))
	aNz = *(*int32)(unsafe.Add(a, uint32(Tu)+uint32(_consts[168])))
	aNA = m.Env.PyDict_SetItem(m, b4, aNy, aNz)
	a = m.M
	if aNA < 0 {
		goto ae
	}
	Tv = m.G1
	aNB = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[140])))
	aNC = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[171])))
	aND = m.Env.PyDict_SetItem(m, b4, aNB, aNC)
	a = m.M
	if aND < 0 {
		goto ae
	}
	ng = m.G1
	ut = 0
	aNE = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[635])))
	aNF = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[113])))
	aNG = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[1])))
	aNH = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[636])))
	eP = Fn8730(m, ng+895664, ut, aNE, ut, aNF, aNG, aNH)
	a = m.M
	if eP == ut {
		goto ae
	}
	aNI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eP)+76)) = b4
	nh = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < nh {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = nh + 1
	if nh == 1073741823 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = nh
	if nh != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
dl:
	aNJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aNK = m.G16
	aNL = m.G1
	Tw = *(*int32)(unsafe.Add(a, uint32(aNL)+uint32(_consts[637])))
	if aNJ != aNK {
		goto rA
	}
	aNM = m.Env.PyDict_SetItem(m, b, Tw, eP)
	a = m.M
	Tx = aNM
rB:
	if 0 <= Tx {
		goto rC
	}
	Ty = 0
	r = Ty
	s = eP
	t = Ty
	u = b
	v = 2668
	goto b
rA:
	aNN = m.Env.PyObject_SetItem(m, b, Tw, eP)
	a = m.M
	Tx = aNN
	goto rB
rC:
	Tz = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < Tz {
		goto iW
	}
	TA = Tz + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = TA
	if TA != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
iW:
	b5 = m.Env.PyDict_New(m)
	a = m.M
	if b5 == 0 {
		K = b
		L = 0
		N = 2674
		goto g
	}
	TB = m.G1
	aNO = *(*int32)(unsafe.Add(a, uint32(TB)+uint32(_consts[633])))
	aNP = *(*int32)(unsafe.Add(a, uint32(TB)+uint32(_consts[111])))
	aNQ = m.Env.PyDict_SetItem(m, b5, aNO, aNP)
	a = m.M
	if aNQ < 0 {
		goto af
	}
	TC = m.G1
	aNR = *(*int32)(unsafe.Add(a, uint32(TC)+uint32(_consts[634])))
	aNS = *(*int32)(unsafe.Add(a, uint32(TC)+uint32(_consts[168])))
	aNT = m.Env.PyDict_SetItem(m, b5, aNR, aNS)
	a = m.M
	if aNT < 0 {
		goto af
	}
	TD = m.G1
	aNU = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[140])))
	aNV = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[201])))
	aNW = m.Env.PyDict_SetItem(m, b5, aNU, aNV)
	a = m.M
	if aNW < 0 {
		goto af
	}
	ni = m.G1
	uu = 0
	aNX = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[638])))
	aNY = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[113])))
	aNZ = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[1])))
	aN0 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[639])))
	eQ = Fn8730(m, ni+895680, uu, aNX, uu, aNY, aNZ, aN0)
	a = m.M
	if eQ == uu {
		goto af
	}
	aN1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eQ)+76)) = b5
	nj = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < nj {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = nj + 1
	if nj == 1073741823 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = nj
	if nj != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
dm:
	aN2 = *(*int32)(unsafe.Add(a, uint32(e)))
	aN3 = m.G16
	aN4 = m.G1
	TE = *(*int32)(unsafe.Add(a, uint32(aN4)+uint32(_consts[640])))
	if aN2 != aN3 {
		goto rD
	}
	aN5 = m.Env.PyDict_SetItem(m, b, TE, eQ)
	a = m.M
	TF = aN5
rE:
	if 0 <= TF {
		goto rF
	}
	nk = 0
	f = d
	g = c
	h = nk
	i = nk
	j = nk
	k = nk
	l = b
	n = nk
	o = eQ
	p = 2674
	goto a
rD:
	aN6 = m.Env.PyObject_SetItem(m, b, TE, eQ)
	a = m.M
	TF = aN6
	goto rE
rF:
	TG = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < TG {
		goto iX
	}
	TH = TG + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = TH
	if TH != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
iX:
	fD = m.Env.PyDict_New(m)
	a = m.M
	if fD == 0 {
		K = b
		L = 0
		N = 2695
		goto g
	}
	TI = m.G1
	aN7 = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[140])))
	aN8 = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[128])))
	aN9 = m.Env.PyDict_SetItem(m, fD, aN7, aN8)
	a = m.M
	if aN9 < 0 {
		goto iB
	}
	nl = m.G1
	uv = 0
	aOa = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[641])))
	aOb = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[113])))
	aOc = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[1])))
	aOd = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[642])))
	eR = Fn8730(m, nl+895696, uv, aOa, uv, aOb, aOc, aOd)
	a = m.M
	if eR == uv {
		goto iB
	}
	aOe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eR)+76)) = fD
	nm = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < nm {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = nm + 1
	if nm == 1073741823 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = nm
	if nm != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
dn:
	aOf = *(*int32)(unsafe.Add(a, uint32(e)))
	aOg = m.G16
	aOh = m.G1
	TJ = *(*int32)(unsafe.Add(a, uint32(aOh)+uint32(_consts[643])))
	if aOf != aOg {
		goto rG
	}
	aOi = m.Env.PyDict_SetItem(m, b, TJ, eR)
	a = m.M
	TK = aOi
rH:
	if 0 <= TK {
		goto rI
	}
	TL = 0
	r = TL
	s = eR
	t = TL
	u = b
	v = 2695
	goto b
rG:
	aOj = m.Env.PyObject_SetItem(m, b, TJ, eR)
	a = m.M
	TK = aOj
	goto rH
rI:
	TM = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < TM {
		goto iY
	}
	TN = TM + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = TN
	if TN != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
iY:
	eS = m.Env.PyDict_New(m)
	a = m.M
	if eS == 0 {
		K = b
		L = 0
		N = 2706
		goto g
	}
	TO = m.G1
	aOk = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[152])))
	aOl = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[102])))
	aOm = m.Env.PyDict_SetItem(m, eS, aOk, aOl)
	a = m.M
	if aOm < 0 {
		goto da
	}
	TP = m.G1
	aOn = *(*int32)(unsafe.Add(a, uint32(TP)+uint32(_consts[140])))
	aOo = *(*int32)(unsafe.Add(a, uint32(TP)+uint32(_consts[171])))
	aOp = m.Env.PyDict_SetItem(m, eS, aOn, aOo)
	a = m.M
	if aOp < 0 {
		goto da
	}
	nn = m.G1
	uw = 0
	aOq = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[644])))
	aOr = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[113])))
	aOs = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[1])))
	aOt = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[645])))
	eT = Fn8730(m, nn+895712, uw, aOq, uw, aOr, aOs, aOt)
	a = m.M
	if eT == uw {
		goto da
	}
	aOu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eT)+76)) = eS
	no = *(*int32)(unsafe.Add(a, uint32(eS)))
	if 1073741823 < no {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = no + 1
	if no == 1073741823 {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(eS))) = no
	if no != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, eS)
	a = m.M
do:
	aOv = *(*int32)(unsafe.Add(a, uint32(e)))
	aOw = m.G16
	aOx = m.G1
	TQ = *(*int32)(unsafe.Add(a, uint32(aOx)+uint32(_consts[646])))
	if aOv != aOw {
		goto rJ
	}
	aOy = m.Env.PyDict_SetItem(m, b, TQ, eT)
	a = m.M
	TR = aOy
rK:
	if 0 <= TR {
		goto rL
	}
	np = 0
	f = d
	g = c
	h = np
	i = np
	j = np
	k = np
	l = b
	n = np
	o = eT
	p = 2706
	goto a
rJ:
	aOz = m.Env.PyObject_SetItem(m, b, TQ, eT)
	a = m.M
	TR = aOz
	goto rK
rL:
	TS = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < TS {
		goto iZ
	}
	TT = TS + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = TT
	if TT != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
iZ:
	TU = m.G1
	aOA = *(*int32)(unsafe.Add(a, uint32(TU)+uint32(_consts[4])))
	aOB = *(*int32)(unsafe.Add(a, uint32(TU)+uint32(_consts[158])))
	aOC = m.G8
	gJ = Fn8728(m, aOC, aOB, aOA, b)
	a = m.M
	if gJ == 0 {
		K = b
		L = 0
		N = 223
		goto g
	}
	aOD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gJ)
	a = m.M
	TV = m.G1
	aOE = *(*int32)(unsafe.Add(a, uint32(TV)+uint32(_consts[1])))
	aOF = *(*int32)(unsafe.Add(a, uint32(TV)+uint32(_consts[158])))
	aOG = m.Env.PyDict_SetItem(m, aOE, aOF, gJ)
	a = m.M
	if !(0 <= aOG) {
		nq = 0
		f = d
		g = c
		h = nq
		i = nq
		j = nq
		k = nq
		l = b
		n = nq
		o = gJ
		p = 223
		goto a
	}
	TW = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < TW {
		goto i0
	}
	TX = TW + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = TX
	if TX != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
i0:
	TY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < TY {
		goto i1
	}
	TZ = TY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = TZ
	if TZ != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i1:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		w = 1
		q = c
		x = 2727
		goto c
	}
	T1 = m.G1
	aOH = *(*int32)(unsafe.Add(a, uint32(T1)+uint32(_consts[460])))
	aOI = *(*int32)(unsafe.Add(a, uint32(T1)+uint32(_consts[647])))
	aOJ = m.Env.PyDict_SetItem(m, aa, aOH, aOI)
	a = m.M
	if aOJ < 0 {
		goto B
	}
	T2 = m.G1
	aOK = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[165])))
	aOL = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[166])))
	aOM = m.Env.PyDict_SetItem(m, aa, aOK, aOL)
	a = m.M
	if aOM < 0 {
		goto B
	}
	T3 = m.G1
	aON = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[167])))
	aOO = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[168])))
	aOP = m.Env.PyDict_SetItem(m, aa, aON, aOO)
	a = m.M
	if aOP < 0 {
		goto B
	}
	T4 = m.G1
	aOQ = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[169])))
	aOR = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[170])))
	aOS = m.Env.PyDict_SetItem(m, aa, aOQ, aOR)
	a = m.M
	if aOS < 0 {
		goto B
	}
	T5 = m.G1
	aOT = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[648])))
	aOU = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[649])))
	aOV = m.Env.PyDict_SetItem(m, aa, aOT, aOU)
	a = m.M
	if aOV < 0 {
		goto B
	}
	T6 = m.G1
	aOW = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[179])))
	aOX = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[104])))
	aOY = m.Env.PyDict_SetItem(m, aa, aOW, aOX)
	a = m.M
	if aOY < 0 {
		goto B
	}
	T7 = m.G1
	aOZ = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[140])))
	aO0 = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[650])))
	aO1 = m.Env.PyDict_SetItem(m, aa, aOZ, aO0)
	a = m.M
	if aO1 < 0 {
		goto B
	}
	nr = m.G1
	ux = 0
	aO2 = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[651])))
	aO3 = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[113])))
	aO4 = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[1])))
	aO5 = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[652])))
	ai = Fn8730(m, nr+895728, ux, aO2, ux, aO3, aO4, aO5)
	a = m.M
	if ai == ux {
		goto B
	}
	aO6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	aO7 = m.G1
	aO8 = *(*int32)(unsafe.Add(a, uint32(aO7)+uint32(_consts[653])))
	T8 = m.Env.PyObject_CallObject(m, aO8, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+56)) = T8
	if T8 == 0 {
		K = aa
		L = ai
		N = 2727
		goto g
	}
	aO9 = m.G1
	aPa = *(*int32)(unsafe.Add(a, uint32(aO9)+uint32(_consts[117])))
	T9 = Fn8723(m, aPa)
	a = m.M
	if T9 == 0 {
		K = aa
		L = ai
		N = 2730
		goto g
	}
	aPb = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	*(*int32)(unsafe.Add(a, uint32(aPb)+8)) = T9
	aPc = m.G1
	aPd = *(*int32)(unsafe.Add(a, uint32(aPc)+uint32(_consts[158])))
	Ua = Fn8723(m, aPd)
	a = m.M
	if Ua == 0 {
		K = aa
		L = ai
		N = 2732
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = aa
	aPe = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	*(*int32)(unsafe.Add(a, uint32(aPe)+12)) = Ua
	aPf = m.G2
	*(*int32)(unsafe.Add(a, uint32(ai)+72)) = aPf + 4729
	ns = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ns {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ns + 1
	if ns == 1073741823 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ns
	if ns != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
dp:
	Ub = m.G1
	aPg = *(*int32)(unsafe.Add(a, uint32(Ub)+uint32(_consts[1])))
	aPh = *(*int32)(unsafe.Add(a, uint32(Ub)+uint32(_consts[651])))
	aPi = m.Env.PyDict_SetItem(m, aPg, aPh, ai)
	a = m.M
	if !(0 <= aPi) {
		aG = ai
		aH = 2727
		goto r
	}
	Uc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Uc {
		goto i2
	}
	Ud = Uc + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Ud
	if Ud != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
i2:
	Y = m.Env.PyDict_New(m)
	a = m.M
	if Y == 0 {
		w = 1
		q = c
		x = 2776
		goto c
	}
	Ue = m.G1
	aPj = *(*int32)(unsafe.Add(a, uint32(Ue)+uint32(_consts[654])))
	aPk = *(*int32)(unsafe.Add(a, uint32(Ue)+uint32(_consts[655])))
	aPl = m.Env.PyDict_SetItem(m, Y, aPj, aPk)
	a = m.M
	if aPl < 0 {
		goto w
	}
	Uf = m.G1
	aPm = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[165])))
	aPn = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[166])))
	aPo = m.Env.PyDict_SetItem(m, Y, aPm, aPn)
	a = m.M
	if aPo < 0 {
		goto w
	}
	Ug = m.G1
	aPp = *(*int32)(unsafe.Add(a, uint32(Ug)+uint32(_consts[656])))
	aPq = *(*int32)(unsafe.Add(a, uint32(Ug)+uint32(_consts[201])))
	aPr = m.Env.PyDict_SetItem(m, Y, aPp, aPq)
	a = m.M
	if aPr < 0 {
		goto w
	}
	Uh = m.G1
	aPs = *(*int32)(unsafe.Add(a, uint32(Uh)+uint32(_consts[657])))
	aPt = *(*int32)(unsafe.Add(a, uint32(Uh)+uint32(_consts[201])))
	aPu = m.Env.PyDict_SetItem(m, Y, aPs, aPt)
	a = m.M
	if aPu < 0 {
		goto w
	}
	Ui = m.G1
	aPv = *(*int32)(unsafe.Add(a, uint32(Ui)+uint32(_consts[167])))
	aPw = *(*int32)(unsafe.Add(a, uint32(Ui)+uint32(_consts[168])))
	aPx = m.Env.PyDict_SetItem(m, Y, aPv, aPw)
	a = m.M
	if aPx < 0 {
		goto w
	}
	Uj = m.G1
	aPy = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[169])))
	aPz = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[170])))
	aPA = m.Env.PyDict_SetItem(m, Y, aPy, aPz)
	a = m.M
	if aPA < 0 {
		goto w
	}
	Uk = m.G1
	aPB = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[648])))
	aPC = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[649])))
	aPD = m.Env.PyDict_SetItem(m, Y, aPB, aPC)
	a = m.M
	if aPD < 0 {
		goto w
	}
	Ul = m.G1
	aPE = *(*int32)(unsafe.Add(a, uint32(Ul)+uint32(_consts[140])))
	aPF = *(*int32)(unsafe.Add(a, uint32(Ul)+uint32(_consts[658])))
	aPG = m.Env.PyDict_SetItem(m, Y, aPE, aPF)
	a = m.M
	if aPG < 0 {
		goto w
	}
	nt = m.G1
	uy = 0
	aPH = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[659])))
	aPI = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[113])))
	aPJ = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[1])))
	aPK = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[660])))
	aj = Fn8730(m, nt+895744, uy, aPH, uy, aPI, aPJ, aPK)
	a = m.M
	if aj == uy {
		goto w
	}
	aPL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	aPM = m.G1
	aPN = *(*int32)(unsafe.Add(a, uint32(aPM)+uint32(_consts[653])))
	Um = m.Env.PyObject_CallObject(m, aPN, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+56)) = Um
	if Um == 0 {
		uz = 0
		fX = uz
		fY = uz
		fZ = uz
		f0 = aj
		f1 = Y
		f2 = 2776
		goto A
	}
	aPO = m.G1
	aPP = *(*int32)(unsafe.Add(a, uint32(aPO)+uint32(_consts[117])))
	Un = Fn8723(m, aPP)
	a = m.M
	if Un == 0 {
		K = aj
		L = Y
		N = 2782
		goto g
	}
	aPQ = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aPQ)+8)) = Un
	aPR = m.G1
	aPS = *(*int32)(unsafe.Add(a, uint32(aPR)+uint32(_consts[158])))
	Uo = Fn8723(m, aPS)
	a = m.M
	if Uo == 0 {
		K = aj
		L = Y
		N = 2784
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = Y
	aPT = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aPT)+12)) = Uo
	aPU = m.G2
	*(*int32)(unsafe.Add(a, uint32(aj)+72)) = aPU + 4730
	nu = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < nu {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = nu + 1
	if nu == 1073741823 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = nu
	if nu != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
dq:
	Up = m.G1
	aPV = *(*int32)(unsafe.Add(a, uint32(Up)+uint32(_consts[1])))
	aPW = *(*int32)(unsafe.Add(a, uint32(Up)+uint32(_consts[659])))
	aPX = m.Env.PyDict_SetItem(m, aPV, aPW, aj)
	a = m.M
	if !(0 <= aPX) {
		af = aj
		ag = 2776
		goto l
	}
	Uq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < Uq {
		goto i3
	}
	Ur = Uq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = Ur
	if Ur != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
i3:
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		w = 1
		q = c
		x = 2846
		goto c
	}
	Us = m.G1
	aPY = *(*int32)(unsafe.Add(a, uint32(Us)+uint32(_consts[661])))
	aPZ = *(*int32)(unsafe.Add(a, uint32(Us)+uint32(_consts[168])))
	aP0 = m.Env.PyDict_SetItem(m, aP, aPY, aPZ)
	a = m.M
	if aP0 < 0 {
		goto ag
	}
	Ut = m.G1
	aP1 = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[662])))
	aP2 = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[663])))
	aP3 = m.Env.PyDict_SetItem(m, aP, aP1, aP2)
	a = m.M
	if aP3 < 0 {
		goto ag
	}
	Uu = m.G1
	aP4 = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[664])))
	aP5 = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[663])))
	aP6 = m.Env.PyDict_SetItem(m, aP, aP4, aP5)
	a = m.M
	if aP6 < 0 {
		goto ag
	}
	Uv = m.G1
	aP7 = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[140])))
	aP8 = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[168])))
	aP9 = m.Env.PyDict_SetItem(m, aP, aP7, aP8)
	a = m.M
	if aP9 < 0 {
		goto ag
	}
	nv = m.G1
	Uw = 0
	aQa = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[665])))
	aQb = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[113])))
	aQc = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[1])))
	aQd = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[666])))
	fE = Fn8730(m, nv+895760, Uw, aQa, Uw, aQb, aQc, aQd)
	a = m.M
	if fE == 0 {
		af = aP
		ag = 2846
		goto l
	}
	aQe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fE)+76)) = aP
	nw = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < nw {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = nw + 1
	if nw == 1073741823 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = nw
	if nw != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
dr:
	Ux = m.G1
	aQf = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[1])))
	aQg = *(*int32)(unsafe.Add(a, uint32(Ux)+uint32(_consts[665])))
	aQh = m.Env.PyDict_SetItem(m, aQf, aQg, fE)
	a = m.M
	if !(0 <= aQh) {
		aG = fE
		aH = 2846
		goto r
	}
	Uy = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < Uy {
		goto i4
	}
	Uz = Uy + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = Uz
	if Uz != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
i4:
	eU = m.Env.PyDict_New(m)
	a = m.M
	if eU == 0 {
		w = 1
		q = c
		x = 2857
		goto c
	}
	UA = m.G1
	aQi = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[667])))
	aQj = *(*int32)(unsafe.Add(a, uint32(UA)+uint32(_consts[663])))
	aQk = m.Env.PyDict_SetItem(m, eU, aQi, aQj)
	a = m.M
	if aQk < 0 {
		goto db
	}
	UB = m.G1
	aQl = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[140])))
	aQm = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[168])))
	aQn = m.Env.PyDict_SetItem(m, eU, aQl, aQm)
	a = m.M
	if aQn < 0 {
		goto db
	}
	nx = m.G1
	uA = 0
	aQo = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[668])))
	aQp = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[113])))
	aQq = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[1])))
	aQr = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[669])))
	fF = Fn8730(m, nx+895776, uA, aQo, uA, aQp, aQq, aQr)
	a = m.M
	if fF == uA {
		goto db
	}
	aQs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fF)+76)) = eU
	ny = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < ny {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = ny + 1
	if ny == 1073741823 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = ny
	if ny != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
ds:
	UC = 0
	UD = m.G1
	aQt = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[1])))
	aQu = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[668])))
	aQv = m.Env.PyDict_SetItem(m, aQt, aQu, fF)
	a = m.M
	if !(UC <= aQv) {
		K = fF
		L = UC
		N = 2857
		goto g
	}
	UE = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < UE {
		goto i5
	}
	UF = UE + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = UF
	if UF != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
i5:
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		w = 1
		q = c
		x = 2872
		goto c
	}
	UG = m.G1
	aQw = *(*int32)(unsafe.Add(a, uint32(UG)+uint32(_consts[670])))
	aQx = *(*int32)(unsafe.Add(a, uint32(UG)+uint32(_consts[671])))
	aQy = m.Env.PyDict_SetItem(m, aQ, aQw, aQx)
	a = m.M
	if aQy < 0 {
		goto ah
	}
	UH = m.G1
	aQz = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[672])))
	aQA = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[671])))
	aQB = m.Env.PyDict_SetItem(m, aQ, aQz, aQA)
	a = m.M
	if aQB < 0 {
		goto ah
	}
	UI = m.G1
	aQC = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[673])))
	aQD = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[472])))
	aQE = m.Env.PyDict_SetItem(m, aQ, aQC, aQD)
	a = m.M
	if aQE < 0 {
		goto ah
	}
	UJ = m.G1
	aQF = *(*int32)(unsafe.Add(a, uint32(UJ)+uint32(_consts[140])))
	aQG = *(*int32)(unsafe.Add(a, uint32(UJ)+uint32(_consts[168])))
	aQH = m.Env.PyDict_SetItem(m, aQ, aQF, aQG)
	a = m.M
	if aQH < 0 {
		goto ah
	}
	nz = m.G1
	UK = 0
	aQI = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[674])))
	aQJ = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[113])))
	aQK = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[1])))
	aQL = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[675])))
	fG = Fn8730(m, nz+895792, UK, aQI, UK, aQJ, aQK, aQL)
	a = m.M
	if fG == 0 {
		af = aQ
		ag = 2872
		goto l
	}
	aQM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fG)+76)) = aQ
	nA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < nA {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = nA + 1
	if nA == 1073741823 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = nA
	if nA != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
dt:
	UL = m.G1
	aQN = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[1])))
	aQO = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[674])))
	aQP = m.Env.PyDict_SetItem(m, aQN, aQO, fG)
	a = m.M
	if !(0 <= aQP) {
		aG = fG
		aH = 2872
		goto r
	}
	UM = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < UM {
		goto i6
	}
	UN = UM + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = UN
	if UN != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
i6:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		w = 1
		q = c
		x = 2912
		goto c
	}
	UO = m.G1
	aQQ = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[670])))
	aQR = *(*int32)(unsafe.Add(a, uint32(UO)+uint32(_consts[671])))
	aQS = m.Env.PyDict_SetItem(m, a9, aQQ, aQR)
	a = m.M
	if aQS < 0 {
		goto N
	}
	UP = m.G1
	aQT = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[672])))
	aQU = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[671])))
	aQV = m.Env.PyDict_SetItem(m, a9, aQT, aQU)
	a = m.M
	if aQV < 0 {
		goto N
	}
	UQ = m.G1
	aQW = *(*int32)(unsafe.Add(a, uint32(UQ)+uint32(_consts[673])))
	aQX = *(*int32)(unsafe.Add(a, uint32(UQ)+uint32(_consts[472])))
	aQY = m.Env.PyDict_SetItem(m, a9, aQW, aQX)
	a = m.M
	if aQY < 0 {
		goto N
	}
	UR = m.G1
	aQZ = *(*int32)(unsafe.Add(a, uint32(UR)+uint32(_consts[140])))
	aQ0 = *(*int32)(unsafe.Add(a, uint32(UR)+uint32(_consts[168])))
	aQ1 = m.Env.PyDict_SetItem(m, a9, aQZ, aQ0)
	a = m.M
	if aQ1 < 0 {
		goto N
	}
	nB = m.G1
	uB = 0
	aQ2 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[676])))
	aQ3 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[113])))
	aQ4 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[1])))
	aQ5 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[677])))
	fH = Fn8730(m, nB+895808, uB, aQ2, uB, aQ3, aQ4, aQ5)
	a = m.M
	if fH == uB {
		goto N
	}
	aQ6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fH)+76)) = a9
	nC = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < nC {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = nC + 1
	if nC == 1073741823 {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = nC
	if nC != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
du:
	US = 0
	UT = m.G1
	aQ7 = *(*int32)(unsafe.Add(a, uint32(UT)+uint32(_consts[1])))
	aQ8 = *(*int32)(unsafe.Add(a, uint32(UT)+uint32(_consts[676])))
	aQ9 = m.Env.PyDict_SetItem(m, aQ7, aQ8, fH)
	a = m.M
	if !(US <= aQ9) {
		K = fH
		L = US
		N = 2912
		goto g
	}
	UU = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < UU {
		goto i7
	}
	UV = UU + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = UV
	if UV != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
i7:
	b6 = m.Env.PyDict_New(m)
	a = m.M
	if b6 == 0 {
		w = 1
		q = c
		x = 2976
		goto c
	}
	UW = m.G1
	aRa = *(*int32)(unsafe.Add(a, uint32(UW)+uint32(_consts[393])))
	aRb = *(*int32)(unsafe.Add(a, uint32(UW)+uint32(_consts[678])))
	aRc = m.Env.PyDict_SetItem(m, b6, aRa, aRb)
	a = m.M
	if aRc < 0 {
		goto iD
	}
	UX = m.G1
	aRd = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[140])))
	aRe = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[403])))
	aRf = m.Env.PyDict_SetItem(m, b6, aRd, aRe)
	a = m.M
	if aRf < 0 {
		goto iD
	}
	nD = m.G1
	UY = 0
	aRg = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[679])))
	aRh = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[113])))
	aRi = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[1])))
	aRj = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[680])))
	fI = Fn8730(m, nD+895824, UY, aRg, UY, aRh, aRi, aRj)
	a = m.M
	if fI == 0 {
		af = b6
		ag = 2976
		goto l
	}
	aRk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fI)+76)) = b6
	nE = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < nE {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = nE + 1
	if nE == 1073741823 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = nE
	if nE != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
dv:
	UZ = m.G1
	aRl = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[1])))
	aRm = *(*int32)(unsafe.Add(a, uint32(UZ)+uint32(_consts[679])))
	aRn = m.Env.PyDict_SetItem(m, aRl, aRm, fI)
	a = m.M
	if !(0 <= aRn) {
		aG = fI
		aH = 2976
		goto r
	}
	U0 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < U0 {
		goto i8
	}
	U1 = U0 + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = U1
	if U1 != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
i8:
	aRo = m.G10
	aRp = m.G26
	h9 = m.Env.PyNumber_Or(m, aRp, aRo)
	a = m.M
	if h9 == 0 {
		w = 1
		q = c
		x = 2981
		goto c
	}
	aRq = m.G27
	ia = m.Env.PyNumber_Or(m, h9, aRq)
	a = m.M
	if ia == 0 {
		Y1 = h9
		goto iE
	}
	U2 = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < U2 {
		goto i9
	}
	U3 = U2 + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = U3
	if U3 != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
i9:
	aRr = m.G47
	ib = m.Env.PyNumber_Or(m, ia, aRr)
	a = m.M
	if ib == 0 {
		K = ia
		L = 0
		N = 2981
		goto g
	}
	U4 = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < U4 {
		goto ja
	}
	U5 = U4 + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = U5
	if U5 != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
ja:
	aRs = m.G5
	gK = Fn8734(m, ib, aRs)
	a = m.M
	if gK == 0 {
		Y1 = ib
		goto iE
	}
	U6 = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < U6 {
		goto jb
	}
	U7 = U6 + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = U7
	if U7 != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
jb:
	aRt = m.G1
	aRu = *(*int32)(unsafe.Add(a, uint32(aRt)+uint32(_consts[681])))
	aRv = m.G13
	ic = Fn8724(m, aRv, aRu)
	a = m.M
	if ic == 0 {
		af = gK
		ag = 2981
		goto l
	}
	fJ = Fn8734(m, gK, ic)
	a = m.M
	if fJ == 0 {
		nF = 0
		f = d
		g = c
		h = nF
		i = nF
		j = nF
		k = nF
		l = gK
		n = nF
		o = ic
		p = 2981
		goto a
	}
	U8 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < U8 {
		goto jc
	}
	U9 = U8 + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = U9
	if U9 != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
jc:
	Va = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < Va {
		goto jd
	}
	Vb = Va + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = Vb
	if Vb != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
jd:
	aRw = m.G27
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aRw
	aRx = m.G1
	aRy = *(*int32)(unsafe.Add(a, uint32(aRx)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aRy
	id = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if id == 0 {
		q4 = d
		q5 = c
		q6 = 0
		q7 = fJ
		q8 = 2981
		goto kM
	}
	aRz = m.G13
	ie = Fn8724(m, aRz, id)
	a = m.M
	if ie == 0 {
		Y0 = id
		goto iF
	}
	Vc = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < Vc {
		goto je
	}
	Vd = Vc + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = Vd
	if Vd != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
je:
	aRA = m.G52
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aRA
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ie
	ig = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if ig == 0 {
		YZ = ie
		goto iG
	}
	Ve = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < Ve {
		goto jf
	}
	Vf = Ve + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = Vf
	if Vf != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
jf:
	aRB = m.G13
	ih = Fn8724(m, aRB, ig)
	a = m.M
	if ih == 0 {
		Y0 = ig
		goto iF
	}
	Vg = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < Vg {
		goto jg
	}
	Vh = Vg + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = Vh
	if Vh != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
jg:
	ii = Fn8734(m, fJ, ih)
	a = m.M
	if ii == 0 {
		YZ = ih
		goto iG
	}
	Vi = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < Vi {
		goto jh
	}
	Vj = Vi + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = Vj
	if Vj != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
jh:
	Vk = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < Vk {
		goto ji
	}
	Vl = Vk + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = Vl
	if Vl != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
ji:
	Vm = m.G1
	aRC = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[1])))
	aRD = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[682])))
	aRE = m.Env.PyDict_SetItem(m, aRC, aRD, ii)
	a = m.M
	if !(0 <= aRE) {
		aG = ii
		aH = 2980
		goto r
	}
	Vn = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < Vn {
		goto jj
	}
	Vo = Vn + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = Vo
	if Vo != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
jj:
	eV = m.Env.PyDict_New(m)
	a = m.M
	if eV == 0 {
		w = 1
		q = c
		x = 2985
		goto c
	}
	Vp = m.G1
	aRF = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[199])))
	aRG = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[77])))
	aRH = m.Env.PyDict_SetItem(m, eV, aRF, aRG)
	a = m.M
	if aRH < 0 {
		goto dc
	}
	Vq = m.G1
	aRI = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[140])))
	aRJ = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[682])))
	aRK = m.Env.PyDict_SetItem(m, eV, aRI, aRJ)
	a = m.M
	if aRK < 0 {
		goto dc
	}
	nG = m.G1
	uC = 0
	aRL = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[683])))
	aRM = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[113])))
	aRN = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[1])))
	aRO = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[684])))
	fK = Fn8730(m, nG+895840, uC, aRL, uC, aRM, aRN, aRO)
	a = m.M
	if fK == uC {
		goto dc
	}
	aRP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fK)+76)) = eV
	nH = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < nH {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = nH + 1
	if nH == 1073741823 {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(eV))) = nH
	if nH != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
dw:
	Vr = 0
	Vs = m.G1
	aRQ = *(*int32)(unsafe.Add(a, uint32(Vs)+uint32(_consts[1])))
	aRR = *(*int32)(unsafe.Add(a, uint32(Vs)+uint32(_consts[683])))
	aRS = m.Env.PyDict_SetItem(m, aRQ, aRR, fK)
	a = m.M
	if !(Vr <= aRS) {
		K = fK
		L = Vr
		N = 2985
		goto g
	}
	Vt = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < Vt {
		goto jk
	}
	Vu = Vt + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = Vu
	if Vu != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
jk:
	qc = m.G1
	aRT = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[4])))
	Vv = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[685])))
	aRU = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[113])))
	aRV = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[686])))
	O = Fn8727(m, 0, aRT, Vv, Vv, aRU, aRV)
	a = m.M
	if O == 0 {
		w = 1
		q = c
		x = 2995
		goto c
	}
	eW = m.Env.PyDict_New(m)
	a = m.M
	if eW == 0 {
		af = O
		ag = 2995
		goto l
	}
	Vw = m.G1
	aRW = *(*int32)(unsafe.Add(a, uint32(Vw)+uint32(_consts[459])))
	aRX = *(*int32)(unsafe.Add(a, uint32(Vw)+uint32(_consts[553])))
	aRY = m.Env.PyDict_SetItem(m, eW, aRW, aRX)
	a = m.M
	if aRY < 0 {
		goto dd
	}
	Vx = m.G1
	aRZ = *(*int32)(unsafe.Add(a, uint32(Vx)+uint32(_consts[179])))
	aR0 = *(*int32)(unsafe.Add(a, uint32(Vx)+uint32(_consts[687])))
	aR1 = m.Env.PyDict_SetItem(m, eW, aRZ, aR0)
	a = m.M
	if aR1 < 0 {
		goto dd
	}
	aR2 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aR3 = m.G16
	aR4 = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(aR4)+uint32(_consts[133])))
	if aR2 != aR3 {
		goto rM
	}
	aR5 = m.Env.PyDict_SetItem(m, O, Vy, eW)
	a = m.M
	Vz = aR5
rN:
	if Vz < 0 {
		goto dd
	}
	VA = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < VA {
		goto jl
	}
	VB = VA + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = VB
	if VB != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
jl:
	aR7 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aR8 = m.G16
	aR9 = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(aR9)+uint32(_consts[179])))
	if aR7 != aR8 {
		goto rO
	}
	aSa = m.G5
	aSb = m.Env.PyDict_SetItem(m, O, VC, aSa)
	a = m.M
	VD = aSb
rP:
	uD = 0
	if uD <= VD {
		goto rQ
	}
	K = O
	L = uD
	N = 3054
	goto g
rM:
	aR6 = m.Env.PyObject_SetItem(m, O, Vy, eW)
	a = m.M
	Vz = aR6
	goto rN
rO:
	aSc = m.G5
	aSd = m.Env.PyObject_SetItem(m, O, VC, aSc)
	a = m.M
	VD = aSd
	goto rP
rQ:
	b7 = m.Env.PyDict_New(m)
	a = m.M
	if b7 == 0 {
		K = O
		L = uD
		N = 3056
		goto g
	}
	VE = m.G1
	aSe = *(*int32)(unsafe.Add(a, uint32(VE)+uint32(_consts[49])))
	aSf = *(*int32)(unsafe.Add(a, uint32(VE)+uint32(_consts[688])))
	aSg = m.Env.PyDict_SetItem(m, b7, aSe, aSf)
	a = m.M
	if aSg < 0 {
		goto ai
	}
	VF = m.G1
	aSh = *(*int32)(unsafe.Add(a, uint32(VF)+uint32(_consts[689])))
	aSi = *(*int32)(unsafe.Add(a, uint32(VF)+uint32(_consts[70])))
	aSj = m.Env.PyDict_SetItem(m, b7, aSh, aSi)
	a = m.M
	if aSj < 0 {
		goto ai
	}
	VG = m.G1
	aSk = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[140])))
	aSl = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[102])))
	aSm = m.Env.PyDict_SetItem(m, b7, aSk, aSl)
	a = m.M
	if aSm < 0 {
		goto ai
	}
	nI = m.G1
	uE = 0
	aSn = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[690])))
	aSo = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[113])))
	aSp = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[1])))
	aSq = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[691])))
	eX = Fn8730(m, nI+895856, uE, aSn, uE, aSo, aSp, aSq)
	a = m.M
	if eX == uE {
		goto ai
	}
	aSr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eX)+76)) = b7
	nJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < nJ {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = nJ + 1
	if nJ == 1073741823 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(b7))) = nJ
	if nJ != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
dx:
	aSs = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aSt = m.G16
	aSu = m.G1
	VH = *(*int32)(unsafe.Add(a, uint32(aSu)+uint32(_consts[692])))
	if aSs != aSt {
		goto rR
	}
	aSv = m.Env.PyDict_SetItem(m, O, VH, eX)
	a = m.M
	VI = aSv
rS:
	if 0 <= VI {
		goto rT
	}
	VJ = 0
	r = VJ
	s = eX
	t = VJ
	u = O
	v = 3056
	goto b
rR:
	aSw = m.Env.PyObject_SetItem(m, O, VH, eX)
	a = m.M
	VI = aSw
	goto rS
rT:
	VK = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < VK {
		goto jm
	}
	VL = VK + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = VL
	if VL != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
jm:
	fL = m.Env.PyDict_New(m)
	a = m.M
	if fL == 0 {
		K = O
		L = 0
		N = 3067
		goto g
	}
	VM = m.G1
	aSx = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[140])))
	aSy = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[663])))
	aSz = m.Env.PyDict_SetItem(m, fL, aSx, aSy)
	a = m.M
	if aSz < 0 {
		goto iH
	}
	nK = m.G1
	uF = 0
	aSA = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[693])))
	aSB = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[113])))
	aSC = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[1])))
	aSD = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[694])))
	eY = Fn8730(m, nK+895872, uF, aSA, uF, aSB, aSC, aSD)
	a = m.M
	if eY == uF {
		goto iH
	}
	aSE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eY)+76)) = fL
	nL = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < nL {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = nL + 1
	if nL == 1073741823 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(fL))) = nL
	if nL != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
dy:
	aSF = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aSG = m.G16
	aSH = m.G1
	VN = *(*int32)(unsafe.Add(a, uint32(aSH)+uint32(_consts[695])))
	if aSF != aSG {
		goto rU
	}
	aSI = m.Env.PyDict_SetItem(m, O, VN, eY)
	a = m.M
	VO = aSI
rV:
	if 0 <= VO {
		goto rW
	}
	nM = 0
	f = d
	g = c
	h = nM
	i = nM
	j = nM
	k = nM
	l = O
	n = nM
	o = eY
	p = 3067
	goto a
rU:
	aSJ = m.Env.PyObject_SetItem(m, O, VN, eY)
	a = m.M
	VO = aSJ
	goto rV
rW:
	VP = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < VP {
		goto jn
	}
	VQ = VP + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = VQ
	if VQ != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
jn:
	VR = m.G1
	aSK = *(*int32)(unsafe.Add(a, uint32(VR)+uint32(_consts[4])))
	aSL = *(*int32)(unsafe.Add(a, uint32(VR)+uint32(_consts[685])))
	aSM = m.G8
	aR = Fn8728(m, aSM, aSL, aSK, O)
	a = m.M
	if aR == 0 {
		af = O
		ag = 2995
		goto l
	}
	aSN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	nN = 2994
	aSO = m.G1
	aSP = *(*int32)(unsafe.Add(a, uint32(aSO)+uint32(_consts[20])))
	fM = Fn8723(m, aSP)
	a = m.M
	if fM == 0 {
		K = O
		L = aR
		N = nN
		goto g
	}
	aSQ = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(aSQ)+uint32(_consts[156])))
	aSR = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	VT = *(*int32)(unsafe.Add(a, uint32(aSR)+72))
	if VT == 0 {
		goto rX
	}
	aSS = m.T0[VT].(func(*base.Module, int32, int32) int32)(m, fM, VS)
	a = m.M
	gL = aSS
rY:
	if gL != 0 {
		goto rZ
	}
	qd = 0
	f = d
	g = c
	h = qd
	i = qd
	j = qd
	k = fM
	l = O
	n = qd
	o = aR
	p = nN
	goto a
rX:
	aST = m.Env.PyObject_GetAttr(m, fM, VS)
	a = m.M
	gL = aST
	goto rY
rZ:
	VU = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < VU {
		goto jo
	}
	VV = VU + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = VV
	if VV != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
jo:
	aSU = m.G18
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aSU
	uG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = uG
	aSV = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(aSV)+uint32(_consts[157])))
	if gM == 0 {
		qo = gL
		qp = uG
		qq = O
		qr = aR
		qs = nN
		goto c4
	}
	VW = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < VW {
		goto r0
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = VW + 1
r0:
	nO = m.Env.PyObject_Vectorcall(m, gL, c+52, int32(-2147483648), gM)
	a = m.M
	VX = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < VX {
		goto jp
	}
	VY = VX + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = VY
	if VY != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
jp:
	VZ = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < VZ {
		goto jq
	}
	V0 = VZ + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = V0
	if V0 != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
jq:
	if nO == 0 {
		YU = uG
		YV = O
		YW = aR
		YX = nN
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	ij = Fn8729(m, nO, c+52, -2147483647)
	a = m.M
	V1 = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < V1 {
		goto js
	}
	V2 = V1 + -1
	*(*int32)(unsafe.Add(a, uint32(nO))) = V2
	if V2 != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, nO)
	a = m.M
js:
	if ij == 0 {
		K = O
		L = aR
		N = nN
		goto g
	}
	V3 = m.G1
	aSW = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[1])))
	aSX = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[685])))
	aSY = m.Env.PyDict_SetItem(m, aSW, aSX, ij)
	a = m.M
	if 0 <= aSY {
		goto r1
	}
	V4 = 0
	fX = V4
	fY = ij
	fZ = V4
	f0 = O
	f1 = aR
	f2 = 2995
	goto A
jr:
	qo = 0
	qp = YU
	qq = YV
	qr = YW
	qs = YX
	goto c4
r1:
	V5 = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < V5 {
		goto jt
	}
	V6 = V5 + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = V6
	if V6 != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
jt:
	V7 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < V7 {
		goto ju
	}
	V8 = V7 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = V8
	if V8 != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ju:
	V9 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < V9 {
		goto jv
	}
	Wa = V9 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = Wa
	if Wa != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
jv:
	Wb = 0
	qe = m.G1
	aSZ = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[4])))
	Wc = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[696])))
	aS0 = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[113])))
	aS1 = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[697])))
	I = Fn8727(m, Wb, aSZ, Wc, Wc, aS0, aS1)
	a = m.M
	if I == 0 {
		w = 1
		q = c
		x = 3071
		goto c
	}
	aS2 = m.G1
	aS3 = *(*int32)(unsafe.Add(a, uint32(aS2)+uint32(_consts[43])))
	gN = Fn8723(m, aS3)
	a = m.M
	if gN == 0 {
		K = I
		L = Wb
		N = 3081
		goto g
	}
	aS4 = m.G1
	aS5 = *(*int32)(unsafe.Add(a, uint32(aS4)+uint32(_consts[54])))
	nP = Fn8723(m, aS5)
	a = m.M
	if nP == 0 {
		goto jw
	}
	uH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = uH
	aS6 = m.G1
	aS7 = *(*int32)(unsafe.Add(a, uint32(aS6)+uint32(_consts[698])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aS7
	ik = Fn8729(m, nP, c+52, -2147483647)
	a = m.M
	Wd = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < Wd {
		goto jx
	}
	We = Wd + -1
	*(*int32)(unsafe.Add(a, uint32(nP))) = We
	if We != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, nP)
	a = m.M
jx:
	if ik != 0 {
		goto r2
	}
	uI = 0
	YQ = uH
	YR = uI
	YS = uI
	YT = uI
r3:
	au = YQ
	av = 0
	aw = YR
	ax = I
	ay = YS
	az = YT
	aA = 3082
	ah = gN
	goto p
jw:
	qn = 0
	YQ = qn
	YR = qn
	YS = qn
	YT = qn
	goto r3
r2:
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 != 0 {
		goto r4
	}
	Wf = 0
	YN = uH
	YO = Wf
	YP = Wf
r5:
	au = YN
	av = 0
	aw = ik
	ax = I
	ay = YO
	az = YP
	aA = 3081
	ah = gN
	goto p
r4:
	Wg = m.G1
	aS8 = *(*int32)(unsafe.Add(a, uint32(Wg)+uint32(_consts[699])))
	aS9 = *(*int32)(unsafe.Add(a, uint32(Wg)+uint32(_consts[650])))
	aTa = m.Env.PyDict_SetItem(m, b8, aS8, aS9)
	a = m.M
	if aTa < 0 {
		goto aj
	}
	Wh = m.G1
	aTb = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[179])))
	aTc = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[687])))
	aTd = m.Env.PyDict_SetItem(m, b8, aTb, aTc)
	a = m.M
	if aTd < 0 {
		goto aj
	}
	Wi = m.G1
	aTe = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[140])))
	aTf = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[171])))
	aTg = m.Env.PyDict_SetItem(m, b8, aTe, aTf)
	a = m.M
	if aTg < 0 {
		goto aj
	}
	nQ = m.G1
	uJ = 0
	aTh = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[700])))
	aTi = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[113])))
	aTj = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[1])))
	aTk = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[701])))
	fN = Fn8730(m, nQ+895888, uJ, aTh, uJ, aTi, aTj, aTk)
	a = m.M
	if fN == uJ {
		goto aj
	}
	aTl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fN)
	a = m.M
	aTm = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(aTm)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(fN)+64)) = uK
	Wj = *(*int32)(unsafe.Add(a, uint32(uK)))
	if 1073741823 < Wj {
		goto r6
	}
	*(*int32)(unsafe.Add(a, uint32(uK))) = Wj + 1
r6:
	*(*int32)(unsafe.Add(a, uint32(fN)+76)) = b8
	nR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < nR {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = nR + 1
	if nR == 1073741823 {
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(b8))) = nR
	if nR != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fN
	nS = Fn8729(m, ik, c+52, -2147483647)
	a = m.M
	Wk = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < Wk {
		goto jy
	}
	Wl = Wk + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = Wl
	if Wl != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
jy:
	Wm = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < Wm {
		goto jz
	}
	Wn = Wm + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = Wn
	if Wn != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
jz:
	if nS == 0 {
		goto jw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = nS
	gO = Fn8729(m, gN, c+52, -2147483647)
	a = m.M
	Wo = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < Wo {
		goto jA
	}
	Wp = Wo + -1
	*(*int32)(unsafe.Add(a, uint32(nS))) = Wp
	if Wp != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, nS)
	a = m.M
jA:
	Wq = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < Wq {
		goto jB
	}
	Wr = Wq + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = Wr
	if Wr != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
jB:
	if gO != 0 {
		goto r7
	}
	K = I
	L = 0
	N = 3081
	goto g
aj:
	YM = 0
	YN = b8
	YO = YM
	YP = YM
	goto r5
r7:
	aTn = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aTo = m.G16
	aTp = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(aTp)+uint32(_consts[99])))
	if aTn != aTo {
		goto r8
	}
	aTq = m.Env.PyDict_SetItem(m, I, Ws, gO)
	a = m.M
	Wt = aTq
r9:
	if 0 <= Wt {
		goto sa
	}
	nT = 0
	f = d
	g = c
	h = nT
	i = nT
	j = nT
	k = nT
	l = I
	n = nT
	o = gO
	p = 3081
	goto a
r8:
	aTr = m.Env.PyObject_SetItem(m, I, Ws, gO)
	a = m.M
	Wt = aTr
	goto r9
sa:
	Wu = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < Wu {
		goto jC
	}
	Wv = Wu + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = Wv
	if Wv != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
jC:
	aTs = m.G1
	aTt = *(*int32)(unsafe.Add(a, uint32(aTs)+uint32(_consts[43])))
	gP = Fn8723(m, aTt)
	a = m.M
	if gP == 0 {
		goto jD
	}
	b9 = m.Env.PyDict_New(m)
	a = m.M
	if b9 != 0 {
		goto sb
	}
	Ww = 0
	C = Ww
	D = gP
	E = I
	F = 3087
	G = Ww
	goto e
jD:
	K = I
	L = 0
	N = 3087
	goto g
sb:
	Wx = 0
	Wy = m.G1
	aTu = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[699])))
	aTv = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[702])))
	aTw = m.Env.PyDict_SetItem(m, b9, aTu, aTv)
	a = m.M
	if aTw < Wx {
		qm = Wx
		goto ak
	}
	Wz = 0
	WA = m.G1
	aTx = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[179])))
	aTy = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[687])))
	aTz = m.Env.PyDict_SetItem(m, b9, aTx, aTy)
	a = m.M
	if aTz < Wz {
		qm = Wz
		goto ak
	}
	WB = 0
	WC = m.G1
	aTA = *(*int32)(unsafe.Add(a, uint32(WC)+uint32(_consts[140])))
	aTB = *(*int32)(unsafe.Add(a, uint32(WC)+uint32(_consts[171])))
	aTC = m.Env.PyDict_SetItem(m, b9, aTA, aTB)
	a = m.M
	if aTC < WB {
		qm = WB
		goto ak
	}
	qf = 0
	nU = m.G1
	aTD = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[700])))
	aTE = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[113])))
	aTF = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[1])))
	aTG = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[703])))
	fO = Fn8730(m, nU+895904, qf, aTD, qf, aTE, aTF, aTG)
	a = m.M
	if fO == qf {
		qm = qf
		goto ak
	}
	aTH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fO)
	a = m.M
	aTI = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(aTI)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(fO)+64)) = uL
	WD = *(*int32)(unsafe.Add(a, uint32(uL)))
	if 1073741823 < WD {
		goto sc
	}
	*(*int32)(unsafe.Add(a, uint32(uL))) = WD + 1
sc:
	*(*int32)(unsafe.Add(a, uint32(fO)+76)) = b9
	nV = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < nV {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = nV + 1
	if nV == 1073741823 {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = nV
	if nV != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
dA:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fO
	gQ = Fn8729(m, gP, c+52, -2147483647)
	a = m.M
	WE = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < WE {
		goto jE
	}
	WF = WE + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = WF
	if WF != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
jE:
	WG = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < WG {
		goto jF
	}
	WH = WG + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = WH
	if WH != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
jF:
	if gQ == 0 {
		goto jD
	}
	aTJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aTK = m.G16
	aTL = m.G1
	WI = *(*int32)(unsafe.Add(a, uint32(aTL)+uint32(_consts[99])))
	if aTJ != aTK {
		goto sd
	}
	aTM = m.Env.PyDict_SetItem(m, I, WI, gQ)
	a = m.M
	WJ = aTM
se:
	if 0 <= WJ {
		goto sf
	}
	nW = 0
	f = d
	g = c
	h = nW
	i = nW
	j = nW
	k = nW
	l = I
	n = nW
	o = gQ
	p = 3087
	goto a
ak:
	aap = b9
	aaq = gP
	aar = I
	aas = 3087
	aat = qm
	goto ec
sd:
	aTN = m.Env.PyObject_SetItem(m, I, WI, gQ)
	a = m.M
	WJ = aTN
	goto se
sf:
	WK = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < WK {
		goto jG
	}
	WL = WK + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = WL
	if WL != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
jG:
	ca = m.Env.PyDict_New(m)
	a = m.M
	if ca == 0 {
		K = I
		L = 0
		N = 3090
		goto g
	}
	WM = m.G1
	aTO = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[699])))
	aTP = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[704])))
	aTQ = m.Env.PyDict_SetItem(m, ca, aTO, aTP)
	a = m.M
	if aTQ < 0 {
		goto al
	}
	WN = m.G1
	aTR = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[179])))
	aTS = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[687])))
	aTT = m.Env.PyDict_SetItem(m, ca, aTR, aTS)
	a = m.M
	if aTT < 0 {
		goto al
	}
	WO = m.G1
	aTU = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[140])))
	aTV = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[171])))
	aTW = m.Env.PyDict_SetItem(m, ca, aTU, aTV)
	a = m.M
	if aTW < 0 {
		goto al
	}
	nX = m.G1
	uM = 0
	aTX = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[700])))
	aTY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[113])))
	aTZ = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[1])))
	aT0 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[705])))
	cb = Fn8730(m, nX+895920, uM, aTX, uM, aTY, aTZ, aT0)
	a = m.M
	if cb == uM {
		goto al
	}
	aT1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	aT2 = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(aT2)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(cb)+64)) = uN
	WP = *(*int32)(unsafe.Add(a, uint32(uN)))
	if 1073741823 < WP {
		goto sg
	}
	*(*int32)(unsafe.Add(a, uint32(uN))) = WP + 1
sg:
	*(*int32)(unsafe.Add(a, uint32(cb)+76)) = ca
	nY = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < nY {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = nY + 1
	if nY == 1073741823 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = nY
	if nY != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
dB:
	aT3 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aT4 = m.G16
	aT5 = m.G1
	WQ = *(*int32)(unsafe.Add(a, uint32(aT5)+uint32(_consts[99])))
	if aT3 != aT4 {
		goto sh
	}
	aT6 = m.Env.PyDict_SetItem(m, I, WQ, cb)
	a = m.M
	WR = aT6
si:
	WS = 0
	if WS <= WR {
		goto sj
	}
	C = 0
	D = cb
	E = I
	F = 3090
	G = WS
	goto e
al:
	om = 0
	f = d
	g = c
	h = om
	i = om
	j = om
	k = om
	l = I
	n = om
	o = ca
	p = 3090
	goto a
sh:
	aT7 = m.Env.PyObject_SetItem(m, I, WQ, cb)
	a = m.M
	WR = aT7
	goto si
sj:
	WT = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < WT {
		goto jH
	}
	WU = WT + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = WU
	if WU != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
jH:
	cc = m.Env.PyDict_New(m)
	a = m.M
	if cc == 0 {
		K = I
		L = 0
		N = 3102
		goto g
	}
	WV = 0
	WW = m.G1
	aT8 = *(*int32)(unsafe.Add(a, uint32(WW)+uint32(_consts[49])))
	aT9 = *(*int32)(unsafe.Add(a, uint32(WW)+uint32(_consts[688])))
	aUa = m.Env.PyDict_SetItem(m, cc, aT8, aT9)
	a = m.M
	if aUa < WV {
		ql = WV
		goto am
	}
	WX = 0
	WY = m.G1
	aUb = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[689])))
	aUc = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[70])))
	aUd = m.Env.PyDict_SetItem(m, cc, aUb, aUc)
	a = m.M
	if aUd < WX {
		ql = WX
		goto am
	}
	WZ = 0
	W0 = m.G1
	aUe = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[140])))
	aUf = *(*int32)(unsafe.Add(a, uint32(W0)+uint32(_consts[102])))
	aUg = m.Env.PyDict_SetItem(m, cc, aUe, aUf)
	a = m.M
	if aUg < WZ {
		ql = WZ
		goto am
	}
	qg = 0
	nZ = m.G1
	aUh = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[706])))
	aUi = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[113])))
	aUj = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[1])))
	aUk = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[707])))
	eZ = Fn8730(m, nZ+895936, qg, aUh, qg, aUi, aUj, aUk)
	a = m.M
	if eZ == qg {
		ql = qg
		goto am
	}
	aUl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eZ)+76)) = cc
	n0 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < n0 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = n0 + 1
	if n0 == 1073741823 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = n0
	if n0 != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
dC:
	aUm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aUn = m.G16
	aUo = m.G1
	W1 = *(*int32)(unsafe.Add(a, uint32(aUo)+uint32(_consts[692])))
	if aUm != aUn {
		goto sk
	}
	aUp = m.Env.PyDict_SetItem(m, I, W1, eZ)
	a = m.M
	W2 = aUp
sl:
	if 0 <= W2 {
		goto sm
	}
	K = I
	L = eZ
	N = 3102
	goto g
am:
	y = cc
	z = I
	A = 3102
	B = ql
	goto d
sk:
	aUq = m.Env.PyObject_SetItem(m, I, W1, eZ)
	a = m.M
	W2 = aUq
	goto sl
sm:
	W3 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < W3 {
		goto jI
	}
	W4 = W3 + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = W4
	if W4 != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
jI:
	fP = m.Env.PyDict_New(m)
	a = m.M
	if fP == 0 {
		K = I
		L = 0
		N = 3141
		goto g
	}
	W5 = m.G1
	aUr = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[140])))
	aUs = *(*int32)(unsafe.Add(a, uint32(W5)+uint32(_consts[663])))
	aUt = m.Env.PyDict_SetItem(m, fP, aUr, aUs)
	a = m.M
	if aUt < 0 {
		goto jJ
	}
	n1 = m.G1
	uO = 0
	aUu = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[708])))
	aUv = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[113])))
	aUw = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[1])))
	aUx = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[709])))
	e0 = Fn8730(m, n1+895952, uO, aUu, uO, aUv, aUw, aUx)
	a = m.M
	if e0 == uO {
		goto jJ
	}
	aUy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e0)+76)) = fP
	n2 = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < n2 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = n2 + 1
	if n2 == 1073741823 {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(fP))) = n2
	if n2 != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
dD:
	aUz = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aUA = m.G16
	aUB = m.G1
	W6 = *(*int32)(unsafe.Add(a, uint32(aUB)+uint32(_consts[695])))
	if aUz != aUA {
		goto sn
	}
	aUC = m.Env.PyDict_SetItem(m, I, W6, e0)
	a = m.M
	W7 = aUC
so:
	W8 = 0
	if W8 <= W7 {
		goto sp
	}
	C = 0
	D = e0
	E = I
	F = 3141
	G = W8
	goto e
jJ:
	ol = 0
	f = d
	g = c
	h = ol
	i = ol
	j = ol
	k = ol
	l = I
	n = ol
	o = fP
	p = 3141
	goto a
sn:
	aUD = m.Env.PyObject_SetItem(m, I, W6, e0)
	a = m.M
	W7 = aUD
	goto so
sp:
	W9 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < W9 {
		goto jK
	}
	Xa = W9 + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = Xa
	if Xa != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
jK:
	Xb = m.G1
	aUE = *(*int32)(unsafe.Add(a, uint32(Xb)+uint32(_consts[4])))
	aUF = *(*int32)(unsafe.Add(a, uint32(Xb)+uint32(_consts[696])))
	aUG = m.G8
	gR = Fn8728(m, aUG, aUF, aUE, I)
	a = m.M
	if gR == 0 {
		K = I
		L = 0
		N = 3071
		goto g
	}
	aUH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gR)
	a = m.M
	Xc = 0
	Xd = m.G1
	aUI = *(*int32)(unsafe.Add(a, uint32(Xd)+uint32(_consts[1])))
	aUJ = *(*int32)(unsafe.Add(a, uint32(Xd)+uint32(_consts[696])))
	aUK = m.Env.PyDict_SetItem(m, aUI, aUJ, gR)
	a = m.M
	if !(Xc <= aUK) {
		C = 0
		D = gR
		E = I
		F = 3071
		G = Xc
		goto e
	}
	Xe = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < Xe {
		goto jL
	}
	Xf = Xe + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = Xf
	if Xf != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
jL:
	Xg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Xg {
		goto jM
	}
	Xh = Xg + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = Xh
	if Xh != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
jM:
	e1 = m.Env.PyDict_New(m)
	a = m.M
	if e1 == 0 {
		w = 1
		q = c
		x = 3145
		goto c
	}
	Xi = m.G1
	aUL = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[710])))
	aUM = *(*int32)(unsafe.Add(a, uint32(Xi)+uint32(_consts[101])))
	aUN = m.Env.PyDict_SetItem(m, e1, aUL, aUM)
	a = m.M
	if aUN < 0 {
		goto dE
	}
	Xj = m.G1
	aUO = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[140])))
	aUP = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[711])))
	aUQ = m.Env.PyDict_SetItem(m, e1, aUO, aUP)
	a = m.M
	if aUQ < 0 {
		goto dE
	}
	n3 = m.G1
	uP = 0
	aUR = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[712])))
	aUS = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[113])))
	aUT = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[1])))
	aUU = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[713])))
	fQ = Fn8730(m, n3+895968, uP, aUR, uP, aUS, aUT, aUU)
	a = m.M
	if fQ == uP {
		goto dE
	}
	aUV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fQ)+76)) = e1
	n4 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < n4 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = n4 + 1
	if n4 == 1073741823 {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = n4
	if n4 != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
dF:
	Xk = 0
	Xl = m.G1
	aUW = *(*int32)(unsafe.Add(a, uint32(Xl)+uint32(_consts[1])))
	aUX = *(*int32)(unsafe.Add(a, uint32(Xl)+uint32(_consts[712])))
	aUY = m.Env.PyDict_SetItem(m, aUW, aUX, fQ)
	a = m.M
	if Xk <= aUY {
		goto sq
	}
	fd = 0
	fe = fQ
	ff = 3145
	fg = Xk
	goto y
dE:
	af = e1
	ag = 3145
	goto l
sq:
	Xm = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < Xm {
		goto jN
	}
	Xn = Xm + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = Xn
	if Xn != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
jN:
	Xo = 3173
	aUZ = m.G1
	aU0 = *(*int32)(unsafe.Add(a, uint32(aUZ)+uint32(_consts[123])))
	n5 = Fn8723(m, aU0)
	a = m.M
	if n5 == 0 {
		w = 1
		q = c
		x = Xo
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	aU1 = m.G1
	aU2 = *(*int32)(unsafe.Add(a, uint32(aU1)+uint32(_consts[714])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aU2
	il = Fn8729(m, n5, c+52, -2147483647)
	a = m.M
	Xp = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < Xp {
		goto jO
	}
	Xq = Xp + -1
	*(*int32)(unsafe.Add(a, uint32(n5))) = Xq
	if Xq != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, n5)
	a = m.M
jO:
	if il == 0 {
		w = 1
		q = c
		x = Xo
		goto c
	}
	n6 = 0
	Xr = m.G1
	aU3 = *(*int32)(unsafe.Add(a, uint32(Xr)+uint32(_consts[1])))
	aU4 = *(*int32)(unsafe.Add(a, uint32(Xr)+uint32(_consts[714])))
	aU5 = m.Env.PyDict_SetItem(m, aU3, aU4, il)
	a = m.M
	if !(n6 <= aU5) {
		qR = 0
		qS = il
		qT = 3173
		qU = n6
		goto R
	}
	Xs = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < Xs {
		goto jP
	}
	Xt = Xs + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = Xt
	if Xt != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
jP:
	aU6 = m.G1
	aU7 = *(*int32)(unsafe.Add(a, uint32(aU6)+uint32(_consts[37])))
	cd = Fn8723(m, aU7)
	a = m.M
	if cd == 0 {
		w = 1
		q = c
		x = 3175
		goto c
	}
	aU8 = m.G18
	if cd == aU8 {
		goto jQ
	}
	aU9 = m.G17
	if cd == aU9 {
		goto jQ
	}
	aVa = m.G5
	if cd != aVa {
		goto sr
	}
jQ:
	aVb = m.G18
	Xv = base.B2i32(cd == aVb)
ss:
	Xw = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Xw {
		goto jR
	}
	Xx = Xw + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Xx
	if Xx != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
jR:
	if Xv == 0 {
		goto st
	}
	aVc = m.G1
	aVd = *(*int32)(unsafe.Add(a, uint32(aVc)+uint32(_consts[38])))
	fR = Fn8723(m, aVd)
	a = m.M
	if fR != 0 {
		goto su
	}
	w = 1
	q = c
	x = 3176
	goto c
sr:
	Xu = m.Env.PyObject_IsTrue(m, cd)
	a = m.M
	if 0 <= Xu {
		Xv = Xu
		goto ss
	}
	qK = cd
	qL = 0
	qM = 3175
	goto av
dG:
	K = e2
	L = P
	N = 3227
	goto g
an:
	K = ce
	L = P
	N = 3230
	goto g
dH:
	C = 0
	D = uW
	E = uX
	F = uY
	G = P
	goto e
O:
	e6 = m.Env.PyDict_New(m)
	a = m.M
	if e6 != 0 {
		goto sv
	}
	w = 1
	q = c
	x = 3239
	goto c
jS:
	m.Env.X_Py_Dealloc(m, Yq)
	a = m.M
	goto O
st:
	qh = m.G1
	aVk = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[4])))
	XH = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[715])))
	aVl = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[113])))
	aVm = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[716])))
	P = Fn8727(m, 0, aVk, XH, XH, aVl, aVm)
	a = m.M
	if P != 0 {
		goto sw
	}
	w = 1
	q = c
	x = 3180
	goto c
su:
	aVe = m.G1
	aVf = *(*int32)(unsafe.Add(a, uint32(aVe)+uint32(_consts[714])))
	im = Fn8723(m, aVf)
	a = m.M
	if im == 0 {
		qR = 0
		qS = fR
		qT = 3176
		qU = n6
		goto R
	}
	aVg = m.G52
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aVg
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = im
	in = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if in == 0 {
		iu = 0
		iv = fR
		iw = 3176
		ix = im
		iy = n6
		goto E
	}
	Xy = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < Xy {
		goto jT
	}
	Xz = Xy + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = Xz
	if Xz != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
jT:
	io = Fn8724(m, fR, in)
	a = m.M
	if io == 0 {
		y = fR
		z = in
		A = 3176
		B = n6
		goto d
	}
	XA = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < XA {
		goto jU
	}
	XB = XA + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = XB
	if XB != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
jU:
	XC = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < XC {
		goto jV
	}
	XD = XC + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = XD
	if XD != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
jV:
	XE = m.G1
	aVh = *(*int32)(unsafe.Add(a, uint32(XE)+uint32(_consts[1])))
	aVi = *(*int32)(unsafe.Add(a, uint32(XE)+uint32(_consts[715])))
	aVj = m.Env.PyDict_SetItem(m, aVh, aVi, io)
	a = m.M
	if !(0 <= aVj) {
		aG = io
		aH = 3176
		goto r
	}
	XF = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < XF {
		goto O
	}
	XG = XF + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = XG
	if XG == 0 {
		Yq = io
		goto jS
	}
	goto O
sw:
	e2 = m.Env.PyDict_New(m)
	a = m.M
	if e2 == 0 {
		aG = P
		aH = 3227
		goto r
	}
	XI = m.G1
	aVn = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[710])))
	aVo = *(*int32)(unsafe.Add(a, uint32(XI)+uint32(_consts[714])))
	aVp = m.Env.PyDict_SetItem(m, e2, aVn, aVo)
	a = m.M
	if aVp < 0 {
		goto dG
	}
	XJ = m.G1
	aVq = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[140])))
	aVr = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[714])))
	aVs = m.Env.PyDict_SetItem(m, e2, aVq, aVr)
	a = m.M
	if aVs < 0 {
		goto dG
	}
	n7 = m.G1
	aVt = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[717])))
	XK = 0
	aVu = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[113])))
	aVv = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[1])))
	aVw = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[718])))
	fS = Fn8730(m, n7+895984, 2, aVt, XK, aVu, aVv, aVw)
	a = m.M
	if fS == XK {
		goto dG
	}
	aVx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+76)) = e2
	n8 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < n8 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = n8 + 1
	if n8 == 1073741823 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(e2))) = n8
	if n8 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
dI:
	gS = Fn8735(m, fS)
	a = m.M
	if gS == 0 {
		uW = fS
		uX = 0
		uY = 3227
		goto dH
	}
	XL = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < XL {
		goto jW
	}
	XM = XL + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = XM
	if XM != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
jW:
	aVy = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aVz = m.G16
	aVA = m.G1
	XN = *(*int32)(unsafe.Add(a, uint32(aVA)+uint32(_consts[719])))
	if aVy != aVz {
		goto sx
	}
	aVB = m.Env.PyDict_SetItem(m, P, XN, gS)
	a = m.M
	XO = aVB
sy:
	if 0 <= XO {
		goto sz
	}
	K = gS
	L = P
	N = 3227
	goto g
sx:
	aVC = m.Env.PyObject_SetItem(m, P, XN, gS)
	a = m.M
	XO = aVC
	goto sy
sz:
	XP = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < XP {
		goto jX
	}
	XQ = XP + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = XQ
	if XQ != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
jX:
	ce = m.Env.PyDict_New(m)
	a = m.M
	if ce == 0 {
		aG = P
		aH = 3230
		goto r
	}
	XR = m.G1
	aVD = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[49])))
	aVE = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[47])))
	aVF = m.Env.PyDict_SetItem(m, ce, aVD, aVE)
	a = m.M
	if aVF < 0 {
		goto an
	}
	XS = m.G1
	aVG = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[689])))
	aVH = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[70])))
	aVI = m.Env.PyDict_SetItem(m, ce, aVG, aVH)
	a = m.M
	if aVI < 0 {
		goto an
	}
	XT = m.G1
	aVJ = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[140])))
	aVK = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[102])))
	aVL = m.Env.PyDict_SetItem(m, ce, aVJ, aVK)
	a = m.M
	if aVL < 0 {
		goto an
	}
	n9 = m.G1
	uQ = 0
	aVM = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[720])))
	aVN = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[113])))
	aVO = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[1])))
	aVP = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[721])))
	e3 = Fn8730(m, n9+896000, uQ, aVM, uQ, aVN, aVO, aVP)
	a = m.M
	if e3 == uQ {
		goto an
	}
	aVQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e3)+76)) = ce
	oa = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < oa {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = oa + 1
	if oa == 1073741823 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = oa
	if oa != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
dJ:
	aVR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aVS = m.G16
	aVT = m.G1
	XU = *(*int32)(unsafe.Add(a, uint32(aVT)+uint32(_consts[692])))
	if aVR != aVS {
		goto sA
	}
	aVU = m.Env.PyDict_SetItem(m, P, XU, e3)
	a = m.M
	XV = aVU
sB:
	XW = 0
	if XW <= XV {
		goto sC
	}
	uW = e3
	uX = XW
	uY = 3230
	goto dH
sA:
	aVV = m.Env.PyObject_SetItem(m, P, XU, e3)
	a = m.M
	XV = aVV
	goto sB
sC:
	XX = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < XX {
		goto jY
	}
	XY = XX + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = XY
	if XY != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
jY:
	e4 = m.Env.PyDict_New(m)
	a = m.M
	if e4 == 0 {
		aG = P
		aH = 3235
		goto r
	}
	XZ = 0
	X0 = m.G1
	aVW = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[140])))
	aVX = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[663])))
	aVY = m.Env.PyDict_SetItem(m, e4, aVW, aVX)
	a = m.M
	if !(XZ <= aVY) {
		uW = e4
		uX = XZ
		uY = 3235
		goto dH
	}
	uR = 0
	ob = m.G1
	aVZ = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[722])))
	aV0 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[113])))
	aV1 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[1])))
	aV2 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[723])))
	e5 = Fn8730(m, ob+896016, uR, aVZ, uR, aV0, aV1, aV2)
	a = m.M
	if e5 == 0 {
		iu = 0
		iv = e4
		iw = 3235
		ix = P
		iy = uR
		goto E
	}
	aV3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+76)) = e4
	oc = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < oc {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = oc + 1
	if oc == 1073741823 {
		goto dK
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = oc
	if oc != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
dK:
	aV4 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aV5 = m.G16
	aV6 = m.G1
	X1 = *(*int32)(unsafe.Add(a, uint32(aV6)+uint32(_consts[695])))
	if aV4 != aV5 {
		goto sD
	}
	aV7 = m.Env.PyDict_SetItem(m, P, X1, e5)
	a = m.M
	X2 = aV7
sE:
	if 0 <= X2 {
		goto sF
	}
	K = e5
	L = P
	N = 3235
	goto g
sD:
	aV8 = m.Env.PyObject_SetItem(m, P, X1, e5)
	a = m.M
	X2 = aV8
	goto sE
sF:
	X3 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < X3 {
		goto jZ
	}
	X4 = X3 + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = X4
	if X4 != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
jZ:
	X5 = m.G1
	aV9 = *(*int32)(unsafe.Add(a, uint32(X5)+uint32(_consts[4])))
	aWa = *(*int32)(unsafe.Add(a, uint32(X5)+uint32(_consts[715])))
	aWb = m.G8
	aS = Fn8728(m, aWb, aWa, aV9, P)
	a = m.M
	if aS == 0 {
		aG = P
		aH = 3180
		goto r
	}
	aWc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	od = 3179
	aWd = m.G1
	aWe = *(*int32)(unsafe.Add(a, uint32(aWd)+uint32(_consts[20])))
	fT = Fn8723(m, aWe)
	a = m.M
	if fT == 0 {
		K = aS
		L = P
		N = od
		goto g
	}
	aWf = m.G1
	X6 = *(*int32)(unsafe.Add(a, uint32(aWf)+uint32(_consts[156])))
	aWg = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	X7 = *(*int32)(unsafe.Add(a, uint32(aWg)+72))
	if X7 == 0 {
		goto sG
	}
	aWh = m.T0[X7].(func(*base.Module, int32, int32) int32)(m, fT, X6)
	a = m.M
	gT = aWh
sH:
	if gT != 0 {
		goto sI
	}
	qi = 0
	f = d
	g = c
	h = qi
	i = qi
	j = qi
	k = qi
	l = aS
	n = fT
	o = P
	p = od
	goto a
sG:
	aWi = m.Env.PyObject_GetAttr(m, fT, X6)
	a = m.M
	gT = aWi
	goto sH
sI:
	X8 = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < X8 {
		goto j0
	}
	X9 = X8 + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = X9
	if X9 != 0 {
		goto j0
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
j0:
	aWj = m.G18
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aWj
	uS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = uS
	aWk = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(aWk)+uint32(_consts[157])))
	if gU == 0 {
		qo = gT
		qp = uS
		qq = aS
		qr = P
		qs = od
		goto c4
	}
	Ya = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < Ya {
		goto sJ
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = Ya + 1
sJ:
	oe = m.Env.PyObject_Vectorcall(m, gT, c+52, int32(-2147483648), gU)
	a = m.M
	Yb = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < Yb {
		goto j1
	}
	Yc = Yb + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = Yc
	if Yc != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
j1:
	Yd = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < Yd {
		goto j2
	}
	Ye = Yd + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = Ye
	if Ye != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
j2:
	if oe == 0 {
		YU = uS
		YV = aS
		YW = P
		YX = od
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	ip = Fn8729(m, oe, c+52, -2147483647)
	a = m.M
	Yf = *(*int32)(unsafe.Add(a, uint32(oe)))
	if 1073741823 < Yf {
		goto j3
	}
	Yg = Yf + -1
	*(*int32)(unsafe.Add(a, uint32(oe))) = Yg
	if Yg != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, oe)
	a = m.M
j3:
	if ip == 0 {
		K = aS
		L = P
		N = od
		goto g
	}
	Yh = 0
	Yi = m.G1
	aWl = *(*int32)(unsafe.Add(a, uint32(Yi)+uint32(_consts[1])))
	aWm = *(*int32)(unsafe.Add(a, uint32(Yi)+uint32(_consts[715])))
	aWn = m.Env.PyDict_SetItem(m, aWl, aWm, ip)
	a = m.M
	if !(Yh <= aWn) {
		Yj = 0
		aJ = Yj
		an = ip
		aK = aS
		aL = Yj
		aM = 3180
		aN = P
		aO = Yh
		goto s
	}
	Yk = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < Yk {
		goto j4
	}
	Yl = Yk + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = Yl
	if Yl != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
j4:
	Ym = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Ym {
		goto j5
	}
	Yn = Ym + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = Yn
	if Yn != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
j5:
	Yo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Yo {
		goto O
	}
	Yp = Yo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Yp
	if Yp != 0 {
		goto O
	}
	Yq = P
	goto jS
sv:
	Yr = m.G1
	aWo = *(*int32)(unsafe.Add(a, uint32(Yr)+uint32(_consts[460])))
	aWp = *(*int32)(unsafe.Add(a, uint32(Yr)+uint32(_consts[724])))
	aWq = m.Env.PyDict_SetItem(m, e6, aWo, aWp)
	a = m.M
	if aWq < 0 {
		goto dL
	}
	Ys = m.G1
	aWr = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[140])))
	aWs = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[725])))
	aWt = m.Env.PyDict_SetItem(m, e6, aWr, aWs)
	a = m.M
	if aWt < 0 {
		goto dL
	}
	of = m.G1
	uT = 0
	aWu = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[726])))
	aWv = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[113])))
	aWw = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[1])))
	aWx = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[727])))
	fU = Fn8730(m, of+896032, uT, aWu, uT, aWv, aWw, aWx)
	a = m.M
	if fU == uT {
		goto dL
	}
	aWy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fU)+76)) = e6
	og = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < og {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = og + 1
	if og == 1073741823 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(e6))) = og
	if og != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
dM:
	Yt = 0
	Yu = m.G1
	aWz = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[1])))
	aWA = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[726])))
	aWB = m.Env.PyDict_SetItem(m, aWz, aWA, fU)
	a = m.M
	if Yt <= aWB {
		goto sK
	}
	K = fU
	L = Yt
	N = 3239
	goto g
dL:
	qk = 0
	fh = d
	fi = c
	fj = qk
	fk = qk
	fl = qk
	fm = qk
	fn = e6
	fo = 3239
	goto D
sK:
	Yv = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < Yv {
		goto j6
	}
	Yw = Yv + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = Yw
	if Yw != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
j6:
	e7 = m.Env.PyDict_New(m)
	a = m.M
	if e7 == 0 {
		w = 1
		q = c
		x = 3250
		goto c
	}
	Yx = m.G1
	aWC = *(*int32)(unsafe.Add(a, uint32(Yx)+uint32(_consts[152])))
	aWD = *(*int32)(unsafe.Add(a, uint32(Yx)+uint32(_consts[47])))
	aWE = m.Env.PyDict_SetItem(m, e7, aWC, aWD)
	a = m.M
	if aWE < 0 {
		goto dN
	}
	Yy = m.G1
	aWF = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[140])))
	aWG = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[728])))
	aWH = m.Env.PyDict_SetItem(m, e7, aWF, aWG)
	a = m.M
	if aWH < 0 {
		goto dN
	}
	oh = m.G1
	uU = 0
	aWI = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[729])))
	aWJ = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[113])))
	aWK = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[1])))
	aWL = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[730])))
	fV = Fn8730(m, oh+896048, uU, aWI, uU, aWJ, aWK, aWL)
	a = m.M
	if fV == uU {
		goto dN
	}
	aWM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fV)+76)) = e7
	oi = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < oi {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = oi + 1
	if oi == 1073741823 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(e7))) = oi
	if oi != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
dO:
	Yz = m.G1
	aWN = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[1])))
	aWO = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[729])))
	aWP = m.Env.PyDict_SetItem(m, aWN, aWO, fV)
	a = m.M
	if 0 <= aWP {
		goto sL
	}
	aG = fV
	aH = 3250
	goto r
dN:
	af = e7
	ag = 3250
	goto l
sL:
	YA = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < YA {
		goto j7
	}
	YB = YA + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = YB
	if YB != 0 {
		goto j7
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
j7:
	e8 = m.Env.PyDict_New(m)
	a = m.M
	if e8 == 0 {
		w = 1
		q = c
		x = 3265
		goto c
	}
	YC = m.G1
	aWQ = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[152])))
	aWR = *(*int32)(unsafe.Add(a, uint32(YC)+uint32(_consts[85])))
	aWS = m.Env.PyDict_SetItem(m, e8, aWQ, aWR)
	a = m.M
	if aWS < 0 {
		goto dP
	}
	YD = m.G1
	aWT = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[140])))
	aWU = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[472])))
	aWV = m.Env.PyDict_SetItem(m, e8, aWT, aWU)
	a = m.M
	if aWV < 0 {
		goto dP
	}
	oj = m.G1
	uV = 0
	aWW = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[731])))
	aWX = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[113])))
	aWY = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[1])))
	aWZ = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[732])))
	fW = Fn8730(m, oj+896064, uV, aWW, uV, aWX, aWY, aWZ)
	a = m.M
	if fW == uV {
		goto dP
	}
	aW0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fW)+76)) = e8
	ok = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < ok {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = ok + 1
	if ok == 1073741823 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(e8))) = ok
	if ok != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
dQ:
	YE = 0
	YF = m.G1
	aW1 = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[1])))
	aW2 = *(*int32)(unsafe.Add(a, uint32(YF)+uint32(_consts[731])))
	aW3 = m.Env.PyDict_SetItem(m, aW1, aW2, fW)
	a = m.M
	if YE <= aW3 {
		goto sM
	}
	K = fW
	L = YE
	N = 3265
	goto g
dP:
	qj = 0
	fh = d
	fi = c
	fj = qj
	fk = qj
	fl = qj
	fm = qj
	fn = e8
	fo = 3265
	goto D
sM:
	YG = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < YG {
		goto j8
	}
	YH = YG + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = YH
	if YH != 0 {
		goto j8
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
j8:
	iq = m.Env.PyDict_New(m)
	a = m.M
	if iq == 0 {
		goto j
	}
	YI = 0
	YJ = m.G1
	aW4 = *(*int32)(unsafe.Add(a, uint32(YJ)+uint32(_consts[1])))
	aW5 = *(*int32)(unsafe.Add(a, uint32(YJ)+uint32(_consts[733])))
	aW6 = m.Env.PyDict_SetItem(m, aW4, aW5, iq)
	a = m.M
	if !(YI <= aW6) {
		K = iq
		L = YI
		N = 1
		goto g
	}
	YK = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < YK {
		fp = c
		goto x
	}
	YL = YK + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = YL
	if YL != 0 {
		fp = c
		goto x
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
	fp = c
	goto x
kd:
	aXe = m.Env.PyErr_Occurred(m)
	a = m.M
	if aXe != 0 {
		fp = q
		goto x
	}
	aXf = m.G1
	aXg = m.G3
	aXh = *(*int32)(unsafe.Add(a, uint32(aXg)))
	m.Env.PyErr_SetString(m, aXh, aXf+79567)
	a = m.M
	fp = q
	goto x
kf:
	aa4 = 0
	goto kg
}
