//go:build !arm64 && !amd64

package p5

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p4"
	"unsafe"
)

func Fn7969(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa6, c, aa7, vR, aa8, aa9, aba, vS, vT, pt, rd, vU, vV, vW, vX, vY int32
	var vZ, re, abb, abc, abd, abe, rf, v0, rg, v1, abf, v2, rh, abg, v3, abh int32
	var v4, v5, v6, v7, v8, v9, wa, ri, aB, iI, wb, wc, rj, abi, abj, gY int32
	var pu, f7, abk, abl, wd, we, abm, wf, wg, rk, iJ, abn, abo, rl, pv, rm int32
	var rn, pw, px, ro, rp, py, rq, abp, abq, wh, wi, pz, abr, pA, wj, wk int32
	var abs, wl, wm, rr, pB, wn, abt, wo, wp, rs, rt, wq, wr, ws, wt, wu int32
	var ru, wv, abu, abv, abw, ww, gZ, abx, wx, pC, aby, wy, abz, wz, abA, wA int32
	var abB, abC, wB, iK, wC, wD, wE, wF, abD, abE, wG, abF, abG, wH, abH, iL int32
	var iM, wI, wJ, wK, wL, wM, abI, wN, abJ, abK, rv, abL, wO, abM, abN, abO int32
	var rw, abP, abQ, abR, abS, rx, abT, abU, wP, abV, abW, abX, abY, abZ, ab0, ab1 int32
	var ab2, ab3, ab4, ab5, ab6, ab7, ab8, ab9, aca, d, iN, acb, acc, g0, wQ, acd int32
	var ace, acf, wR, wS, iO, acg, ach, g1, wT, aci, acj, ack, wU, wV, iP, acl int32
	var acm, g2, wW, acn, aco, acp, wX, wY, iQ, acq, acr, g3, wZ, acs, act, acu int32
	var w0, w1, iR, acv, acw, g4, w2, acx, acy, acz, w3, w4, iS, acA, acB, g5 int32
	var w5, acC, acD, acE, w6, w7, iT, acF, acG, g6, w8, acH, acI, acJ, w9, xa int32
	var ry, acK, acL, rz, acM, ba, xb, xc, pD, xd, g7, xe, acN, acO, acP, xf int32
	var xg, g8, xh, acQ, acR, acS, xi, xj, xk, xl, iU, acT, acU, acV, acW, rA int32
	var acX, ac, pE, xm, xn, xo, fq, xp, g9, xq, acY, acZ, ac0, xr, xs, ha int32
	var xt, ac1, ac2, ac3, xu, xv, hb, xw, ac4, ac5, ac6, xx, xy, hc, xz, ac7 int32
	var ac8, ac9, xA, xB, xC, xD, xE, ada, rB, adb, f8, adc, xF, hd, xG, add int32
	var ade, adf, xH, xI, xJ, xK, xL, adg, rC, adh, f9, adi, xM, he, xN, adj int32
	var adk, adl, xO, xP, xQ, xR, xS, adm, rD, adn, ga, ado, xT, hf, xU, adp int32
	var adq, adr, xV, xW, xX, xY, fr, ads, adt, adu, adv, adw, adx, xZ, hg, gb int32
	var ady, adz, adA, adB, adC, rE, x0, hh, adD, adE, adF, x1, x2, x3, x4, x5 int32
	var iV, adG, adH, hi, x6, adI, adJ, adK, x7, x8, hj, adL, adM, adN, adO, adP int32
	var rF, adQ, X, iW, x9, ya, yb, yc, bb, yd, hk, ye, adR, adS, adT, yf int32
	var yg, hl, yh, adU, adV, adW, yi, yj, hm, yk, adX, adY, adZ, yl, ym, hn int32
	var yn, ad0, ad1, ad2, yo, yp, ho, yq, ad3, ad4, ad5, yr, ys, yt, yu, yv int32
	var ad6, rG, ad7, gc, ad8, yw, hp, yx, ad9, aea, aeb, yy, yz, yA, yB, pF int32
	var aec, aed, aee, rH, aef, aC, rI, yC, yD, hq, yE, hr, yF, aeg, aeh, aei int32
	var yG, yH, hs, yI, aej, aek, ael, yJ, yK, ht, yL, aem, aen, aeo, yM, yN int32
	var yO, yP, yQ, aep, rJ, aeq, gd, aer, yR, hu, yS, aes, aet, aeu, yT, yU int32
	var yV, yW, yX, rK, aev, bc, yY, yZ, pG, y0, hv, y1, aew, aex, aey, y2 int32
	var y3, hw, y4, aez, aeA, aeB, y5, y6, y7, y8, fs, aeC, aeD, aeE, aeF, aeG int32
	var aeH, aeI, hx, hy, aeJ, aeK, aeL, aeM, aeN, rL, y9, hz, aeO, aeP, aeQ, za int32
	var zb, zc, zd, ze, rM, aeR, aeS, zf, aeT, ge, zg, aeU, zh, hA, zi, aeV int32
	var aeW, aeX, zj, zk, zl, zm, pH, aeY, aeZ, ae0, ae1, bd, zn, zo, pI, zp int32
	var hB, zq, ae2, ae3, ae4, zr, zs, hC, zt, ae5, ae6, ae7, zu, zv, zw, zx int32
	var pJ, ae8, ae9, afa, afb, be, zy, zz, pK, zA, hD, zB, afc, afd, afe, zC int32
	var zD, hE, zE, aff, afg, afh, zF, zG, zH, zI, afi, afj, bf, afk, afl, afm int32
	var afn, zJ, zK, zL, zM, zN, rN, afo, afp, zO, afq, gf, zP, afr, zQ, hF int32
	var zR, afs, aft, afu, zS, zT, zU, zV, pL, afv, afw, afx, afy, bg, zW, zX int32
	var pM, zY, hG, zZ, afz, afA, afB, z0, z1, hH, z2, afC, afD, afE, z3, z4 int32
	var z5, z6, rO, afF, afG, z7, afH, gg, z8, afI, z9, hI, Aa, afJ, afK, afL int32
	var Ab, Ac, Ad, Ae, rP, afM, afN, Af, afO, gh, Ag, afP, Ah, hJ, Ai, afQ int32
	var afR, afS, Aj, Ak, Al, Am, rQ, afT, afU, An, afV, gi, Ao, afW, Ap, hK int32
	var Aq, afX, afY, afZ, Ar, As, At, Au, af0, af1, aY, hL, af2, af3, ft, af4 int32
	var Av, af5, Aw, af6, af7, cg, Ax, Ay, af8, af9, fu, aga, Az, agb, AA, agc int32
	var agd, gj, AB, AC, hM, AD, AE, AF, AG, AH, hN, AI, AJ, AK, AL, rR int32
	var AM, age, agf, agg, AN, AO, agh, agi, hO, agj, hP, AP, AQ, agk, hQ, AR int32
	var AS, AT, rS, AU, agl, agm, agn, AV, AW, ago, agp, hR, agq, agr, hS, AX int32
	var AY, AZ, A0, ags, agt, agu, A1, A2, fv, A3, A4, agv, agw, agx, A5, A6 int32
	var agy, agz, agA, rT, A7, agB, agC, agD, A8, A9, agE, agF, hT, agG, agH, hU int32
	var Ba, Bb, Bc, Bd, agI, agJ, agK, Be, Bf, agL, agM, Z, Bg, aD, Bh, Bi int32
	var Bj, iX, bh, rU, Bk, agN, agO, ch, Bl, Bm, agP, agQ, Bn, Bo, agR, agS int32
	var gk, agT, Bp, agU, agV, agW, Bq, Br, Bs, Bt, Bu, Bv, Bw, Bx, By, agX int32
	var agY, hV, Bz, BA, agZ, ag0, ag1, BB, BC, rV, ag2, ag3, ag4, ag5, BD, ag6 int32
	var ag7, iY, ag8, ag9, aha, hW, BE, BF, BG, BH, ahb, ahc, ahd, BI, BJ, BK int32
	var ahe, ahf, iZ, ahg, ahh, ahi, hX, BL, BM, BN, BO, ahj, ahk, ahl, BP, BQ int32
	var BR, ahm, ahn, i0, aho, ahp, ahq, hY, BS, BT, pN, BU, ahr, ahs, aht, BV int32
	var BW, ahu, ahv, gl, ahw, ahx, hZ, h0, BX, BY, BZ, B0, ahy, h1, B1, B2 int32
	var B3, B4, B5, ahz, ahA, ahB, B6, B7, ahC, ahD, gm, ahE, ahF, h2, B8, ahG int32
	var gn, B9, h3, Ca, Cb, Cc, Cd, Ce, Cf, Cg, Ch, Ci, Cj, Ck, ahH, ahI int32
	var ahJ, Cl, Cm, rW, ahK, ahL, ahM, ahN, Cn, rX, ahO, Co, ahP, H, bi, Cp int32
	var Cq, ahQ, ahR, ahS, Cr, Cs, ahT, ahU, ahV, ahW, ahX, ahY, Ct, ahZ, ah0, Cu int32
	var Cv, Cw, Cx, rY, aZ, Cy, ah1, ah2, ah3, Cz, ah4, ah5, ah6, CA, ah7, ah8 int32
	var ah9, CB, aia, aib, aic, i1, aid, CC, aie, aif, aig, gp, aih, i2, aii, aij int32
	var gq, CD, CE, aik, ail, aim, CF, ain, aio, CG, CH, CI, CJ, bj, CK, CL int32
	var aip, aiq, air, CM, CN, ais, ait, aiu, rZ, i3, aiv, aiw, aix, aiy, ci, aiz int32
	var i4, aiA, aiB, aiC, CO, aiD, aiE, CP, CQ, CR, CS, cj, CT, CU, aiF, aiG int32
	var aiH, r0, CV, CW, aiI, aiJ, aiK, pO, i5, aiL, aiM, aiN, aiO, ck, aiP, i6 int32
	var aiQ, aiR, aiS, CX, aiT, aiU, CY, CZ, C0, C1, bk, C2, C3, C4, aiV, aiW int32
	var aiX, C5, C6, aiY, aiZ, ai0, r1, i7, ai1, ai2, ai3, ai4, cl, ai5, i8, ai6 int32
	var ai7, ai8, C7, ai9, aja, C8, C9, Da, Db, Dc, ajb, ajc, ajd, bl, Dd, aje int32
	var r2, ajf, ajg, fw, ajh, De, aji, Df, ajj, ajk, gr, Dg, Dh, ajl, Di, ajm int32
	var gs, Dj, i9, Dk, Dl, Dm, Dn, Do, r3, Dp, h4, Dq, Dr, Ds, Dt, ajn int32
	var ajo, ajp, Du, Dv, Dw, Dx, Dy, Dz, DA, DB, pP, ajq, DC, ajr, ajs, b int32
	var fx, DD, DE, ajt, aju, ajv, ajw, ajx, ajy, DF, ajz, ajA, DG, DH, e, DI int32
	var DJ, ajB, ajC, DK, DL, DM, ajD, ajE, DN, DO, DP, fy, DQ, ajF, ajG, ajH int32
	var ajI, ajJ, ajK, DR, ajL, ajM, DS, DT, DU, DV, aE, DW, DX, DY, ajN, ajO int32
	var ajP, DZ, D0, ajQ, ajR, ajS, D1, D2, ajT, ajU, ajV, D3, D4, ajW, ajX, ajY int32
	var pQ, ja, ajZ, aj0, aj1, aj2, ao, aj3, r4, aj4, aj5, D5, aj6, aj7, D6, r5 int32
	var r6, r7, r8, r9, D7, aj8, aj9, jb, aka, akb, akc, D8, akd, ake, D9, Ea int32
	var Eb, Ec, sa, fz, Ed, akf, akg, akh, jc, sb, aki, akj, akk, akl, gt, akm int32
	var jd, akn, ako, gu, Ee, Ef, akp, akq, akr, Eg, aks, akt, Eh, Ei, Ej, Ek int32
	var fA, El, Em, aku, akv, akw, pR, je, akx, aky, akz, akA, gv, akB, jf, En int32
	var akC, akD, gw, Eo, Ep, Eq, akE, akF, akG, Er, akH, akI, Es, Et, Eu, Ev int32
	var cm, Ew, Ex, Ey, akJ, akK, akL, sc, jg, akM, akN, akO, akP, cn, akQ, jh int32
	var akR, akS, akT, Ez, akU, akV, EA, EB, EC, ED, sd, bm, EE, akW, akX, akY int32
	var EF, akZ, ak0, ak1, ji, EG, ak2, ak3, ak4, ak5, co, jj, ak6, jk, ak7, ak8 int32
	var ak9, EH, ala, alb, EI, EJ, EK, EL, a0, EM, EN, EO, alc, ald, ale, EP int32
	var EQ, alf, alg, alh, ER, ES, ali, alj, alk, se, jl, all, alm, aln, alo, bn int32
	var alp, alq, sf, ET, jm, alr, als, alt, EU, alu, alv, EV, EW, EX, EY, sg int32
	var bo, EZ, alw, alx, aly, E0, alz, alA, alB, jn, E1, alC, alD, alE, alF, cp int32
	var jo, alG, jp, alH, alI, alJ, E2, alK, alL, E3, E4, E5, E6, a1, E7, E8 int32
	var E9, alM, alN, alO, Fa, Fb, alP, alQ, alR, Fc, Fd, alS, alT, alU, sh, jq int32
	var alV, alW, alX, alY, bp, alZ, al0, si, Fe, jr, al1, al2, al3, Ff, al4, al5 int32
	var Fg, Fh, Fi, Fj, sj, a2, Fk, al6, al7, al8, Fl, al9, ama, amb, Fm, amc int32
	var amd, ame, js, Fn, amf, amg, amh, ami, bq, jt, amj, amk, sk, Fo, ju, aml int32
	var amm, amn, Fp, amo, amp, Fq, Fr, Fs, Ft, br, Fu, Fv, Fw, amq, amr, ams int32
	var Fx, Fy, amt, amu, amv, sl, jv, amw, amx, amy, amz, cq, amA, jw, amB, amC int32
	var amD, Fz, amE, amF, FA, FB, FC, FD, sm, bs, FE, amG, amH, amI, FF, amJ int32
	var amK, amL, jx, FG, amM, amN, amO, amP, cr, jy, amQ, jz, amR, amS, amT, FH int32
	var amU, amV, FI, FJ, FK, FL, bt, FM, FN, FO, amW, amX, amY, FP, FQ, amZ int32
	var am0, am1, sn, jA, am2, am3, am4, am5, cs, am6, jB, am7, am8, am9, FR, ana int32
	var anb, FS, FT, FU, FV, so, bu, FW, anc, and, ane, FX, anf, ang, anh, jC int32
	var FY, ani, anj, ank, anl, ct, jD, anm, jE, ann, ano, anp, FZ, anq, anr, F0 int32
	var F1, F2, F3, bv, F4, F5, F6, ans, ant, anu, F7, F8, anv, anw, anx, sp int32
	var jF, anz, anA, anB, anC, cu, anD, jG, anE, anF, anG, F9, anH, anI, Ga, Gb int32
	var Gc, Gd, sq, bw, Ge, anJ, anK, anL, Gf, anM, anN, anO, jH, Gg, anP, anQ int32
	var anR, anS, cv, jI, anT, jJ, anU, anV, anW, Gh, anX, anY, Gi, Gj, Gk, Gl int32
	var bx, Gm, Gn, Go, anZ, an0, an1, Gp, Gq, an2, an3, an4, sr, jK, an5, an6 int32
	var an7, an8, cw, an9, jL, aoa, aob, aoc, Gr, aod, aoe, Gs, Gt, Gu, Gv, ss int32
	var by, Gw, aof, aog, aoh, Gx, aoi, aoj, aok, jM, Gy, aol, aom, aon, aoo, cx int32
	var jN, aop, jO, aoq, aor, aos, Gz, aot, aou, GA, GB, GC, GD, bz, GE, GF int32
	var GG, aov, aow, aox, GH, GI, aoy, aoz, aoA, st, jP, aoB, aoC, aoD, aoE, cy int32
	var aoF, jQ, aoG, aoH, aoI, GJ, aoJ, aoK, GK, GL, GM, GN, su, bA, GO, aoL int32
	var aoM, aoN, GP, aoO, aoP, aoQ, jR, GQ, aoR, aoS, aoT, aoU, cz, jS, aoV, jT int32
	var aoW, aoX, aoY, GR, aoZ, ao0, GS, GT, GU, GV, bB, GW, GX, GY, ao1, ao2 int32
	var ao3, GZ, G4, ao4, ao5, ao6, sv, jU, ao7, ao8, ao9, apa, cA, apb, jV, apc int32
	var apd, ape, Ha, apf, apg, Hb, Hc, Hd, He, sw, bC, Hf, aph, api, apj, Hg int32
	var apk, apl, apm, jW, Hh, apn, apo, app, apq, cB, jX, apr, jY, aps, apt, apu int32
	var Hi, apv, apw, Hj, Hk, Hl, Hm, bD, Hn, Ho, Hp, apx, apy, apz, Hq, Hr int32
	var apA, apB, apC, sx, jZ, apD, apE, apF, apG, cC, apH, j0, apI, apJ, apK, Hs int32
	var apL, apM, Ht, Hu, Hv, Hw, sy, bE, Hx, apN, apO, apP, Hy, apQ, apR, apS int32
	var j1, Hz, apT, apU, apV, apW, cD, j2, apX, j3, apY, apZ, ap0, HA, ap1, ap2 int32
	var HB, HC, HD, HE, bF, HF, HG, HH, ap3, ap4, ap5, HI, HJ, ap6, ap7, ap8 int32
	var sz, j4, ap9, aqa, aqb, aqc, cE, aqd, j5, aqe, aqf, aqg, HK, aqh, aqi, HL int32
	var HM, HN, HO, sA, bG, HP, aqj, aqk, aql, HQ, aqm, aqn, aqo, j6, HR, aqp int32
	var aqq, aqr, aqs, cF, j7, aqt, j8, aqu, aqv, aqw, HS, aqx, aqy, HT, HU, HV int32
	var HW, a3, HX, HY, HZ, aqz, aqA, aqB, H0, H1, aqC, aqD, aqE, H2, H3, aqF int32
	var aqG, aqH, sB, j9, aqI, aqJ, aqK, aqL, cG, aqM, ka, aqN, aqO, aqP, H4, aqQ int32
	var aqR, H5, H6, H7, H8, sC, bH, H9, aqS, aqT, aqU, Ia, aqV, aqW, aqX, kb int32
	var Ib, aqY, aqZ, aq0, aq1, cH, kc, aq2, kd, aq3, aq4, aq5, Ic, aq6, aq7, Id int32
	var Ie, If, Ig, cI, Ih, Ii, Ij, aq8, aq9, ara, Ik, Il, arb, arc, ard, pS int32
	var ke, are, arf, arg, arh, cJ, ari, kf, arj, ark, arl, Im, arm, arn, In, Io int32
	var Ip, Iq, sD, bI, Ir, aro, arp, arq, Is, arr, ars, art, kg, It, aru, arv int32
	var arw, arx, cK, kh, ary, ki, arz, arA, arB, Iu, arC, arD, Iv, Iw, Ix, Iy int32
	var cL, Iz, IA, arE, arF, arG, IB, IC, arH, arI, arJ, pT, kj, arK, arL, arM int32
	var arN, cM, arO, kk, arP, arQ, arR, ID, arS, arT, IE, IF, IG, IH, sE, bJ int32
	var II, arU, arV, arW, IJ, arX, arY, arZ, kl, IK, ar0, ar1, ar2, ar3, cN, km int32
	var ar4, kn, ar5, ar6, ar7, IL, ar8, ar9, IM, IN, IO, IP, cO, IQ, IR, asa int32
	var asb, asc, IS, IT, asd, ase, asf, pU, ko, asg, ash, asi, asj, cP, ask, kp int32
	var asl, asm, asn, IU, aso, asp, IV, IW, IX, IY, sF, bK, IZ, asq, asr, ass int32
	var I0, ast, asu, asv, kq, I1, asw, asx, asy, asz, cQ, kr, asA, ks, asB, asC int32
	var asD, I2, asE, asF, I3, I4, I5, I6, cR, I7, I8, asG, asH, asI, I9, Ja int32
	var asJ, asK, asL, pV, kt, asM, asN, asO, asP, cS, asQ, ku, asR, asS, asT, Jb int32
	var asU, asV, Jc, Jd, Je, Jf, sG, bL, Jg, asW, asX, asY, Jh, asZ, as0, as1 int32
	var kv, Ji, as2, as3, as4, as5, cT, kw, as6, kx, as7, as8, as9, Jj, ata, atb int32
	var Jk, Jl, Jm, Jn, sH, atc, atd, h5, sI, ate, Jo, atf, gx, Jp, gy, Jq int32
	var Jr, Js, Jt, gz, gA, gB, atg, ath, h6, cU, sJ, Ju, Jv, ati, atj, atk int32
	var Jw, Jx, atl, atm, atn, pW, ky, ato, atp, atq, atr, gC, ats, kz, kA, Jy int32
	var Jz, JA, JB, gD, JC, JD, JE, JF, att, atu, atv, JG, atw, atx, JH, JI int32
	var JJ, JK, sK, aty, atz, h7, sL, atA, JL, atB, gE, JM, fB, JN, JO, JP int32
	var JQ, JR, JS, atC, atD, h8, JT, cV, JU, JV, atE, atF, atG, JW, atH, atI int32
	var atJ, kB, sM, atK, atL, atM, atN, gF, atO, kC, kD, JX, JY, JZ, J0, J1 int32
	var gG, J2, J3, J4, J5, atP, atQ, atR, J6, atS, atT, J7, J8, J9, Ka, cW int32
	var Kb, Kc, atU, atV, atW, Kd, Ke, atX, atY, atZ, pX, kE, at0, at1, at2, at3 int32
	var cX, at4, kF, at5, at6, at7, Kf, at8, at9, Kg, Kh, Ki, Kj, sN, bM, Kk int32
	var aua, aub, auc, Kl, aud, aue, auf, kG, Km, aug, auh, aui, auj, cY, Kn, auk int32
	var kH, aul, aum, aun, Ko, auo, aup, Kp, Kq, Kr, Ks, cZ, Kt, Ku, auq, aur int32
	var aus, Kv, Kw, aut, auu, auv, pY, kI, auw, aux, auy, auz, c0, auA, kJ, auB int32
	var auC, auD, Kx, auE, auF, Ky, Kz, KA, KB, sO, bN, KC, auG, auH, auI, KD int32
	var auJ, auK, auL, kK, KE, auM, auN, auO, auP, c1, KF, auQ, kL, auR, auS, auT int32
	var KG, auU, auV, KH, KI, KJ, KK, c2, KL, KM, auW, auX, auY, KN, KO, auZ int32
	var au0, au1, pZ, kM, au2, au3, au4, au5, c3, au6, kN, au7, au8, au9, KP, ava int32
	var avb, KQ, KR, KS, KT, sP, bO, KU, avc, avd, ave, KV, avf, avg, avh, kO int32
	var KW, avi, avj, avk, avl, c4, KX, avm, kP, avn, avo, avp, KY, avq, avr, KZ int32
	var K0, K1, K2, c5, K3, K4, avs, avt, avu, K5, K6, avv, avw, avx, p0, kQ int32
	var avy, avz, avA, avB, c6, avC, kR, avD, avE, avF, K7, avG, avH, K8, K9, La int32
	var Lb, sQ, bP, Lc, avI, avJ, avK, Ld, avL, avM, avN, kS, Le, avO, avP, avQ int32
	var avR, c7, Lf, avS, kT, avT, avU, avV, Lg, avW, avX, Lh, Li, Lj, Lk, c8 int32
	var Ll, Lm, avY, avZ, av0, Ln, Lo, av1, av2, av3, p1, kU, av4, av5, av6, av7 int32
	var c9, av8, kV, av9, awa, awb, Lp, awc, awd, Lq, Lr, Ls, Lt, sR, bQ, Lu int32
	var awe, awf, awg, Lv, awh, awi, awj, kW, Lw, awk, awl, awm, awn, da, Lx, awo int32
	var kX, awp, awq, awr, Ly, aws, awt, Lz, LA, LB, LC, db, LD, LE, awu, awv int32
	var aww, LF, LG, awx, awy, awz, p2, kY, awA, awB, awC, awD, dc, awE, kZ, awF int32
	var awG, awH, LH, awI, awJ, LI, LJ, LK, LL, sS, bR, LM, awK, awL, awM, LN int32
	var awN, awO, awP, k0, LO, awQ, awR, awS, awT, dd, LP, awU, k1, awV, awW, awX int32
	var LQ, awY, awZ, LR, LS, LT, LU, de, LV, LW, aw0, aw1, aw2, LX, LY, aw3 int32
	var aw4, aw5, p3, k2, aw6, aw7, aw8, aw9, df, axa, k3, axb, axc, axd, LZ, axe int32
	var axf, L0, L3, L5, L7, sT, bS, Ma, axg, axh, axi, Mb, axj, axk, axl, k4 int32
	var Mc, axm, axn, axo, axp, dg, Md, axq, k5, axr, axs, axt, Me, axu, axv, Mf int32
	var Mg, Mh, Mi, dh, Mj, Mk, axw, axx, axy, Ml, Mm, axz, axA, axB, p4, k6 int32
	var axC, axD, axE, axF, di, axG, k7, axH, axI, axJ, Mn, axK, axL, Mo, Mp, Mq int32
	var Mr, sU, bT, Ms, axM, axN, axO, Mt, axP, axQ, axR, k8, Mu, axS, axT, axU int32
	var axV, dj, Mv, axW, k9, axX, axY, axZ, Mw, ax0, ax1, Mx, My, Mz, MA, dk int32
	var MB, MC, ax2, ax3, ax4, MD, ME, ax5, ax6, ax7, p5, la, ax8, ax9, aya, ayb int32
	var dl, ayc, lb, ayd, aye, ayf, MF, ayg, ayh, MG, MH, MI, MJ, sV, bU, MK int32
	var ayi, ayj, ayk, ML, ayl, aym, ayn, lc, MM, ayo, ayp, ayq, ayr, dm, MN, ays int32
	var ld, ayt, ayu, ayv, MO, ayw, ayx, MP, MQ, MR, MS, dn, MT, MU, ayy, ayz int32
	var ayA, MV, MW, ayB, ayC, ayD, p6, le, ayE, ayF, ayG, ayH, do, ayI, lf, ayJ int32
	var ayK, ayL, MX, ayM, ayN, MY, MZ, M0, M1, sW, bV, M2, ayO, ayP, ayQ, M3 int32
	var ayR, ayS, ayT, lg, M4, ayU, ayV, ayW, ayX, dp, M5, ayY, lh, ayZ, ay0, ay1 int32
	var M6, ay2, ay3, M7, M8, M9, Na, bW, Nb, Nc, ay4, ay5, ay6, Nd, Ne, ay7 int32
	var ay8, ay9, Nf, Ng, aza, azb, azc, p7, li, azd, aze, azf, azg, dq, azh, lj int32
	var azi, azj, azk, Nh, azl, azm, Ni, Nj, Nk, Nl, Nm, sX, bX, Nn, azn, azo int32
	var azp, No, azq, azr, azs, lk, Np, azt, azu, azv, azw, dr, Nq, azx, ll, azy int32
	var azz, azA, Nr, azB, azC, Ns, Nt, Nu, Nv, ds, Nw, Nx, azD, azE, azF, Ny int32
	var Nz, azG, azH, azI, p8, lm, azJ, azK, azL, azM, dt, azN, ln, azO, azP, azQ int32
	var NA, azR, azS, NB, NC, ND, NE, NF, sY, bY, NG, azT, azU, azV, NH, azW int32
	var azX, azY, lo, NI, azZ, az0, az1, az2, du, NJ, az3, lp, az4, az5, az6, NK int32
	var az7, az8, NL, NM, NN, NO, dv, NP, NQ, az9, aAa, aAb, NR, NS, aAc, aAd int32
	var aAe, p9, lq, aAf, aAg, aAh, aAi, dw, aAj, lr, aAk, aAl, aAm, NT, aAn, aAo int32
	var NU, NV, NW, NX, NY, dx, NZ, N0, aAp, aAq, aAr, N1, N2, aAs, aAt, aAu int32
	var sZ, ls, aAv, aAw, aAx, aAy, gH, aAz, lt, aAA, aAB, gI, N3, N4, s0, aAC int32
	var aAD, aAE, N5, aAF, aAG, N6, N7, N8, N9, s1, dy, Oa, aAH, aAI, aAJ, Ob int32
	var aAK, aAL, aAM, lu, s2, aAN, aAO, aAP, aAQ, dz, aAR, lv, aAS, aAT, aAU, Oc int32
	var aAV, aAW, Od, lw, Oe, Of, s3, bZ, Og, aAX, aAY, aAZ, Oh, aA0, aA1, aA2 int32
	var Oi, aA3, aA4, aA5, lx, s4, aA6, aA7, aA8, aA9, dA, aBa, ly, aBb, aBc, aBd int32
	var Oj, aBe, aBf, Ok, Ol, Om, On, s5, dB, Oo, aBg, aBh, aBi, Op, aBj, aBk int32
	var aBl, lz, s6, aBm, aBn, aBo, aBp, dC, aBq, lA, aBr, aBs, aBt, Oq, aBu, aBv int32
	var Or, lB, Os, Ot, s7, dD, Ou, aBw, aBx, aBy, Ov, aBz, aBA, aBB, lC, s8 int32
	var aBC, aBD, aBE, aBF, dE, aBG, lD, aBH, aBI, aBJ, Ow, aBK, aBL, Ox, Oy, Oz int32
	var OA, s9, dF, OB, aBM, aBN, aBO, OC, aBP, aBQ, aBR, lE, ta, aBS, aBT, aBU int32
	var aBV, dG, aBW, lF, aBX, aBY, aBZ, OD, aB0, aB1, OE, lG, OF, OG, tb, dH int32
	var OH, aB2, aB3, aB4, OI, aB5, aB6, aB7, lH, tc, aB8, aB9, aCa, aCb, dI, aCc int32
	var lI, aCd, aCe, aCf, OJ, aCg, aCh, OK, OL, OM, ON, td, dJ, OO, aCi, aCj int32
	var aCk, OP, aCl, aCm, aCn, lJ, te, aCo, aCp, aCq, aCr, dK, aCs, lK, aCt, aCu int32
	var aCv, OQ, aCw, aCx, OR, lL, OS, OT, tf, a4, OU, aCy, aCz, aCA, OV, aCB int32
	var aCC, aCD, OW, aCE, aCF, aCG, OX, aCH, aCI, aCJ, lM, tg, aCK, aCL, aCM, aCN int32
	var dL, aCO, lN, aCP, aCQ, aCR, OY, aCS, aCT, OZ, O0, O1, O2, th, dM, O3 int32
	var aCU, aCV, aCW, O4, aCX, aCY, aCZ, lO, ti, aC0, aC1, aC2, aC3, dN, aC4, lP int32
	var aC5, aC6, aC7, O5, aC8, aC9, O6, lQ, O7, O8, tj, dO, O9, aDa, aDb, aDc int32
	var Pa, aDd, aDe, aDf, lR, tk, aDg, aDh, aDi, aDj, dP, aDk, lS, aDl, aDm, aDn int32
	var Pb, aDo, aDp, Pc, Pd, Pe, Pf, tl, dQ, Pg, aDq, aDr, aDs, Ph, aDt, aDu int32
	var aDv, lT, tm, aDw, aDx, aDy, aDz, dR, aDA, lU, aDB, aDC, aDD, Pi, aDE, aDF int32
	var Pj, lV, Pk, Pl, tn, b0, Pm, aDG, aDH, aDI, Pn, aDJ, aDK, aDL, Po, aDM int32
	var aDN, aDO, lW, to, aDP, aDQ, aDR, aDS, dS, aDT, lX, aDU, aDV, aDW, Pp, aDX int32
	var aDY, Pq, Pr, Ps, Pt, tp, dT, Pu, aDZ, aD0, aD1, Pv, aD2, aD3, aD4, lY int32
	var tq, aD5, aD6, aD7, aD8, dU, aD9, lZ, aEa, aEb, aEc, Pw, aEd, aEe, Px, l1 int32
	var Py, Pz, tr, dV, PA, aEf, aEg, aEh, PB, aEi, aEj, aEk, l2, ts, aEl, aEm int32
	var aEn, aEo, dW, aEp, l3, aEq, aEr, aEs, PC, aEt, aEu, PD, PE, PF, PG, tt int32
	var dX, PH, aEv, aEw, aEx, PI, aEy, aEz, aEA, l4, tu, aEB, aEC, aED, aEE, dY int32
	var aEF, l5, aEG, aEH, aEI, PJ, aEJ, aEK, PK, l6, PL, PM, tv, dZ, PN, aEL int32
	var aEM, aEN, PO, aEO, aEP, aEQ, l7, tw, aER, aES, aET, aEU, d0, aEV, l8, aEW int32
	var aEX, aEY, PP, aEZ, aE0, PQ, PR, PS, PT, tx, d1, PU, aE1, aE2, aE3, PV int32
	var aE4, aE5, aE6, l9, ty, aE7, aE8, aE9, aFa, d2, aFb, ma, aFc, aFd, aFe, PW int32
	var aFf, aFg, PX, mb, PY, PZ, tz, b1, P0, aFh, aFi, aFj, P1, aFk, aFl, aFm int32
	var P2, aFn, aFo, aFp, mc, tA, aFq, aFr, aFs, aFt, d3, aFu, md, aFv, aFw, aFx int32
	var P3, aFy, aFz, P4, P5, P6, P7, tB, b2, P8, aFA, aFB, aFC, P9, aFD, aFE int32
	var aFF, Qa, aFG, aFH, aFI, me, tC, aFJ, aFK, aFL, aFM, d4, aFN, mf, aFO, aFP int32
	var aFQ, Qb, aFR, aFS, Qc, mg, Qd, Qe, tD, d5, Qf, aFT, aFU, aFV, Qg, aFW int32
	var aFX, aFY, mh, tE, aFZ, aF0, aF1, aF2, d6, aF3, mi, aF4, aF5, aF6, Qh, aF7 int32
	var aF8, Qi, Qj, Qk, Ql, tF, d7, Qm, aF9, aGa, aGb, Qn, aGc, aGd, aGe, mj int32
	var tG, aGf, aGg, aGh, aGi, d8, aGj, mk, aGk, aGl, aGm, Qo, aGn, aGo, Qp, ml int32
	var Qq, Qr, tH, d9, Qs, aGp, aGq, aGr, Qt, aGs, aGt, aGu, mm, tI, aGv, aGw int32
	var aGx, aGy, ea, aGz, mn, aGA, aGB, aGC, Qu, aGD, aGE, Qv, Qw, Qx, Qy, tJ int32
	var eb, Qz, aGF, aGG, aGH, QA, aGI, aGJ, aGK, mo, tK, aGL, aGM, aGN, aGO, ec int32
	var aGP, mp, aGQ, aGR, aGS, QB, aGT, aGU, QC, mq, QD, QE, tL, ed, QF, aGV int32
	var aGW, aGX, QG, aGY, aGZ, aG0, mr, tM, aG1, aG2, aG3, aG4, ee, aG5, ms, aG6 int32
	var aG7, aG8, QH, aG9, aHa, QI, QJ, QK, QL, tN, ef, QM, aHb, aHc, aHd, QN int32
	var aHe, aHf, aHg, mt, tO, aHh, aHi, aHj, aHk, eg, aHl, mu, aHm, aHn, aHo, QO int32
	var aHp, aHq, QP, mv, QQ, QR, tP, eh, QS, aHr, aHs, aHt, QT, aHu, aHv, aHw int32
	var mw, tQ, aHx, aHy, aHz, aHA, ei, aHB, mx, aHC, aHD, aHE, QU, aHF, aHG, QV int32
	var QW, QX, QY, tR, ej, QZ, aHH, aHI, aHJ, Q0, aHK, aHL, aHM, my, tS, aHN int32
	var aHO, aHP, aHQ, ek, aHR, mz, aHS, aHT, aHU, Q1, aHV, aHW, Q2, mA, Q3, Q4 int32
	var tT, el, Q5, aHX, aHY, aHZ, Q6, aH0, aH1, aH2, mB, tU, aH3, aH4, aH5, aH6 int32
	var em, aH7, mC, aH8, aH9, aIa, Q7, aIb, aIc, Q8, Q9, Ra, Rb, tV, en, Rc int32
	var aId, aIe, aIf, Rd, aIg, aIh, aIi, mD, tW, aIj, aIk, aIl, aIm, eo, aIn, mE int32
	var aIo, aIp, aIq, Re, aIr, aIs, Rf, mF, Rg, Rh, tX, ep, Ri, aIt, aIu, aIv int32
	var Rj, aIw, aIx, aIy, mG, tY, aIz, aIA, aIB, aIC, eq, aID, mH, aIE, aIF, aIG int32
	var Rk, aIH, aII, Rl, Rm, Rn, Ro, tZ, er, Rp, aIJ, aIK, aIL, Rq, aIM, aIN int32
	var aIO, mI, t0, aIP, aIQ, aIR, aIS, es, aIT, mJ, aIU, aIV, aIW, Rr, aIX, aIY int32
	var Rs, mK, Rt, Ru, t1, et, Rv, aIZ, aI0, aI1, Rw, aI2, aI3, aI4, mL, t2 int32
	var aI5, aI6, aI7, aI8, eu, aI9, mM, aJa, aJb, aJc, Rx, aJd, aJe, Ry, Rz, RA int32
	var RB, t3, ev, RC, aJf, aJg, aJh, RD, aJi, aJj, aJk, mN, t4, aJl, aJm, aJn int32
	var aJo, ew, aJp, mO, aJq, aJr, aJs, RE, aJt, aJu, RF, mP, RG, RH, t5, ex int32
	var RI, aJv, aJw, aJx, RJ, aJy, aJz, aJA, mQ, t6, aJB, aJC, aJD, aJE, ey, aJF int32
	var mR, aJG, aJH, aJI, RK, aJJ, aJK, RL, RM, RN, RO, t7, ez, RP, aJL, aJM int32
	var aJN, RQ, aJO, aJP, aJQ, mS, t8, aJR, aJS, aJT, aJU, eA, aJV, mT, aJW, aJX int32
	var aJY, RR, aJZ, aJ0, RS, mU, RT, RU, t9, eB, RV, aJ1, aJ2, aJ3, RW, aJ4 int32
	var aJ5, aJ6, mV, ua, aJ7, aJ8, aJ9, aKa, eC, aKb, mW, aKc, aKd, aKe, RX, aKf int32
	var aKg, RY, RZ, R0, R1, ub, eD, uc, R2, aKh, aKi, aKj, R3, aKk, aKl, aKm int32
	var mX, ud, aKn, aKo, aKp, aKq, eE, aKr, mY, aKs, aKt, aKu, R4, aKv, aKw, R5 int32
	var mZ, R6, R7, ue, eF, R8, aKx, aKy, aKz, R9, aKA, aKB, aKC, m0, uf, aKD int32
	var aKE, aKF, aKG, eG, aKH, m1, aKI, aKJ, aKK, Sa, aKL, aKM, Sb, Sc, Sd, Se int32
	var ug, eH, Sf, aKN, aKO, aKP, Sg, aKQ, aKR, aKS, m2, uh, aKT, aKU, aKV, aKW int32
	var eI, aKX, m3, aKY, aKZ, aK0, Sh, aK1, aK2, Si, m4, Sj, Sk, ui, a5, Sl int32
	var aK3, aK4, aK5, Sm, aK6, aK7, aK8, Sn, aK9, aLa, aLb, So, aLc, aLd, aLe, m5 int32
	var uj, aLf, aLg, aLh, aLi, eJ, aLj, m6, aLk, aLl, aLm, Sp, aLn, aLo, Sq, Sr int32
	var Ss, St, m7, aLp, aLq, aLr, aLs, aLt, Q, ap, Su, Sv, aLu, aLv, aLw, Sw int32
	var aLx, aLy, aLz, Sx, aLA, aLB, aLC, Sy, aLD, aLE, aLF, Sz, aLG, aLH, aLI, aLJ int32
	var aLK, aLL, SA, aLM, aLN, SB, SC, SD, uk, a6, SE, aLO, aLP, aLQ, SF, aLR int32
	var aLS, aLT, aLU, aLV, aLW, SG, aLX, aLY, SH, SI, SJ, qa, aF, SK, aLZ, aL0 int32
	var aL1, SL, aL2, aL3, aL4, aL5, SM, aL6, aL7, aL8, aL9, SN, aMa, aMb, SO, SP int32
	var SQ, ul, a7, SR, aMc, aMd, aMe, SS, aMf, aMg, aMh, aMi, aMj, aMk, ST, aMl int32
	var aMm, SU, SV, SW, um, a8, SX, aMn, aMo, aMp, SY, aMq, aMr, aMs, aMt, aMu int32
	var aMv, SZ, aMw, aMx, S0, S1, S2, S3, aMy, aMz, aMA, fC, aMB, aMC, aMD, aME int32
	var S4, aMF, aMG, S5, qb, S6, S7, S8, S9, un, eK, Ta, aMH, aMI, aMJ, Tb int32
	var aMK, aML, aMM, m8, uo, aMN, aMO, aMP, aMQ, eL, aMR, m9, aMS, aMT, aMU, Tc int32
	var aMV, aMW, Td, na, Te, Tf, up, eM, Tg, aMX, aMY, aMZ, Th, aM0, aM1, aM2 int32
	var nb, uq, aM3, aM4, aM5, aM6, eN, aM7, nc, aM8, aM9, aNa, Ti, aNb, aNc, Tj int32
	var Tk, Tl, Tm, ur, b3, Tn, aNd, aNe, aNf, To, aNg, aNh, aNi, Tp, aNj, aNk int32
	var aNl, nd, us, aNm, aNn, aNo, aNp, eO, aNq, ne, aNr, aNs, aNt, Tq, aNu, aNv int32
	var Tr, nf, Ts, Tt, b4, Tu, aNw, aNx, aNy, Tv, aNz, aNA, aNB, Tw, aNC, aND int32
	var aNE, ng, ut, aNF, aNG, aNH, aNI, eP, aNJ, nh, aNK, aNL, aNM, Tx, aNN, aNO int32
	var Ty, Tz, TA, TB, b5, TC, aNP, aNQ, aNR, TD, aNS, aNT, aNU, TE, aNV, aNW int32
	var aNX, ni, uu, aNY, aNZ, aN0, aN1, eQ, aN2, nj, aN3, aN4, aN5, TF, aN6, aN7 int32
	var TG, nk, TH, TI, fD, TJ, aN8, aN9, aOa, nl, uv, aOb, aOc, aOd, aOe, eR int32
	var aOf, nm, aOg, aOh, aOi, TK, aOj, aOk, TL, TM, TN, TO, eS, TP, aOl, aOm int32
	var aOn, TQ, aOo, aOp, aOq, nn, uw, aOr, aOs, aOt, aOu, eT, aOv, no, aOw, aOx int32
	var aOy, TR, aOz, aOA, TS, np, TT, TU, TV, aOB, aOC, aOD, gJ, aOE, TW, aOF int32
	var aOG, aOH, nq, TX, TY, TZ, T1, aa, T2, aOI, aOJ, aOK, T3, aOL, aOM, aON int32
	var T4, aOO, aOP, aOQ, T5, aOR, aOS, aOT, T6, aOU, aOV, aOW, T7, aOX, aOY, aOZ int32
	var T8, aO0, aO1, aO2, nr, ux, aO3, aO4, aO5, aO6, ai, aO7, aO8, aO9, T9, aPa int32
	var aPb, Ua, aPc, aPd, aPe, Ub, aPf, aPg, ns, Uc, aPh, aPi, aPj, Ud, Ue, Y int32
	var Uf, aPk, aPl, aPm, Ug, aPn, aPo, aPp, Uh, aPq, aPr, aPs, Ui, aPt, aPu, aPv int32
	var Uj, aPw, aPx, aPy, Uk, aPz, aPA, aPB, Ul, aPC, aPD, aPE, Um, aPF, aPG, aPH int32
	var nt, uy, aPI, aPJ, aPK, aPL, aj, aPM, aPN, aPO, Un, uz, aPP, aPQ, Uo, aPR int32
	var aPS, aPT, Up, aPU, aPV, nu, Uq, aPW, aPX, aPY, Ur, Us, aP, Ut, aPZ, aP0 int32
	var aP1, Uu, aP2, aP3, aP4, Uv, aP5, aP6, aP7, Uw, aP8, aP9, aQa, nv, Ux, aQb int32
	var aQc, aQd, aQe, fE, aQf, nw, Uy, aQg, aQh, aQi, Uz, UA, eU, UB, aQj, aQk int32
	var aQl, UC, aQm, aQn, aQo, nx, uA, aQp, aQq, aQr, aQs, fF, aQt, ny, UD, UE int32
	var aQu, aQv, aQw, UF, UG, aQ, UH, aQx, aQy, aQz, UI, aQA, aQB, aQC, UJ, aQD int32
	var aQE, aQF, UK, aQG, aQH, aQI, nz, UL, aQJ, aQK, aQL, aQM, fG, aQN, nA, UM int32
	var aQO, aQP, aQQ, UN, UO, a9, UP, aQR, aQS, aQT, UQ, aQU, aQV, aQW, UR, aQX int32
	var aQY, aQZ, US, aQ0, aQ1, aQ2, nB, uB, aQ3, aQ4, aQ5, aQ6, fH, aQ7, nC, UT int32
	var UU, aQ8, aQ9, aRa, UV, UW, b6, UX, aRb, aRc, aRd, UY, aRe, aRf, aRg, nD int32
	var UZ, aRh, aRi, aRj, aRk, fI, aRl, nE, U0, aRm, aRn, aRo, U1, U2, aRp, aRq int32
	var h9, aRr, ia, U3, U4, aRs, ib, U5, U6, aRt, gK, U7, U8, aRu, aRv, aRw int32
	var ic, fJ, nF, U9, Va, Vb, Vc, aRx, aRy, aRz, id, aRA, ie, Vd, Ve, aRB int32
	var ig, Vf, Vg, aRC, ih, Vh, Vi, ii, Vj, Vk, Vl, Vm, Vn, aRD, aRE, aRF int32
	var Vo, Vp, eV, Vq, aRG, aRH, aRI, Vr, aRJ, aRK, aRL, nG, uC, aRM, aRN, aRO int32
	var aRP, fK, aRQ, nH, Vs, Vt, aRR, aRS, aRT, Vu, Vv, qc, aRU, Vw, aRV, aRW int32
	var O, eW, Vx, aRX, aRY, aRZ, Vy, aR0, aR1, aR2, aR3, aR4, aR5, Vz, aR6, aR7 int32
	var VA, VB, VC, aR8, aR9, aSa, VD, aSb, aSc, aSd, aSe, VE, uD, b7, VF, aSf int32
	var aSg, aSh, VG, aSi, aSj, aSk, VH, aSl, aSm, aSn, nI, uE, aSo, aSp, aSq, aSr int32
	var eX, aSs, nJ, aSt, aSu, aSv, VI, aSw, aSx, VJ, VK, VL, VM, fL, VN, aSy int32
	var aSz, aSA, nK, uF, aSB, aSC, aSD, aSE, eY, aSF, nL, aSG, aSH, aSI, VO, aSJ int32
	var aSK, VP, nM, VQ, VR, VS, aSL, aSM, aSN, aR, aSO, nN, aSP, aSQ, fM, aSR int32
	var VT, aSS, VU, aST, aSU, gL, qd, VV, VW, aSV, uG, aSW, gM, VX, nO, VY int32
	var VZ, V0, V1, ij, V2, V3, V4, aSX, aSY, aSZ, V5, V6, V7, V8, V9, Wa int32
	var Wb, Wc, qe, aS0, Wd, aS1, aS2, I, aS3, aS4, gN, aS5, aS6, nP, uH, aS7 int32
	var aS8, ik, We, Wf, uI, b8, Wg, Wh, aS9, aTa, aTb, Wi, aTc, aTd, aTe, Wj int32
	var aTf, aTg, aTh, nQ, uJ, aTi, aTj, aTk, aTl, fN, aTm, aTn, uK, Wk, nR, nS int32
	var Wl, Wm, Wn, Wo, gO, Wp, Wq, Wr, Ws, aTo, aTp, aTq, Wt, aTr, aTs, Wu int32
	var nT, Wv, Ww, aTt, aTu, gP, b9, Wx, Wy, Wz, aTv, aTw, aTx, WA, WB, aTy int32
	var aTz, aTA, WC, WD, aTB, aTC, aTD, qf, nU, aTE, aTF, aTG, aTH, fO, aTI, aTJ int32
	var uL, WE, nV, gQ, WF, WG, WH, WI, aTK, aTL, aTM, WJ, aTN, aTO, WK, nW int32
	var WL, WM, ca, WN, aTP, aTQ, aTR, WO, aTS, aTT, aTU, WP, aTV, aTW, aTX, nX int32
	var uM, aTY, aTZ, aT0, aT1, cb, aT2, aT3, uN, WQ, nY, aT4, aT5, aT6, WR, aT7 int32
	var aT8, WS, WT, WU, WV, cc, WW, WX, aT9, aUa, aUb, WY, WZ, aUc, aUd, aUe int32
	var W0, W1, aUf, aUg, aUh, qg, nZ, aUi, aUj, aUk, aUl, eZ, aUm, n0, aUn, aUo int32
	var aUp, W2, aUq, aUr, W3, W4, W5, fP, W6, aUs, aUt, aUu, n1, uO, aUv, aUw int32
	var aUx, aUy, e0, aUz, n2, aUA, aUB, aUC, W7, aUD, aUE, W8, W9, Xa, Xb, Xc int32
	var aUF, aUG, aUH, gR, aUI, Xd, Xe, aUJ, aUK, aUL, Xf, Xg, Xh, Xi, e1, Xj int32
	var aUM, aUN, aUO, Xk, aUP, aUQ, aUR, n3, uP, aUS, aUT, aUU, aUV, fQ, aUW, n4 int32
	var Xl, Xm, aUX, aUY, aUZ, Xn, Xo, Xp, aU0, aU1, n5, aU2, aU3, il, Xq, Xr int32
	var n6, Xs, aU4, aU5, aU6, Xt, Xu, aU7, aU8, cd, aU9, aVa, aVb, aVc, Xv, Xw int32
	var Xx, Xy, aVd, aVe, fR, aVf, aVg, im, aVh, in, Xz, XA, io, XB, XC, XD int32
	var XE, XF, aVi, aVj, aVk, XG, XH, qh, aVl, XI, aVm, aVn, P, e2, XJ, aVo int32
	var aVp, aVq, XK, aVr, aVs, aVt, n7, aVu, XL, aVv, aVw, aVx, fS, aVy, n8, gS int32
	var XM, XN, aVz, aVA, aVB, XO, aVC, aVD, XP, XQ, XR, ce, XS, aVE, aVF, aVG int32
	var XT, aVH, aVI, aVJ, XU, aVK, aVL, aVM, n9, uQ, aVN, aVO, aVP, aVQ, e3, aVR int32
	var oa, aVS, aVT, aVU, XV, aVV, aVW, XW, XX, XY, XZ, e4, X0, X1, aVX, aVY int32
	var aVZ, uR, ob, aV0, aV1, aV2, aV3, e5, aV4, oc, aV5, aV6, aV7, X2, aV8, aV9 int32
	var X3, X4, X5, X6, aWa, aWb, aWc, aS, aWd, od, aWe, aWf, fT, aWg, X7, aWh int32
	var X8, aWi, aWj, gT, qi, X9, Ya, aWk, uS, aWl, gU, Yb, oe, Yc, Yd, Ye int32
	var Yf, ip, Yg, Yh, Yi, Yj, aWm, aWn, aWo, Yk, Yl, Ym, Yn, Yo, Yp, Yq int32
	var Yr, e6, Ys, aWp, aWq, aWr, Yt, aWs, aWt, aWu, of, uT, aWv, aWw, aWx, aWy int32
	var fU, aWz, og, Yu, Yv, aWA, aWB, aWC, Yw, Yx, e7, Yy, aWD, aWE, aWF, Yz int32
	var aWG, aWH, aWI, oh, uU, aWJ, aWK, aWL, aWM, fV, aWN, oi, YA, aWO, aWP, aWQ int32
	var YB, YC, e8, YD, aWR, aWS, aWT, YE, aWU, aWV, aWW, oj, uV, aWX, aWY, aWZ int32
	var aW0, fW, aW1, ok, YF, YG, aW2, aW3, aW4, YH, YI, iq, YJ, YK, aW5, aW6 int32
	var aW7, YL, YM, qj, qk, uW, uX, uY, ol, ql, om, qm, YN, YO, YP, YQ int32
	var qn, YR, YS, YT, YU, YV, YW, YX, YY, qo, qp, qq, qr, qs, YZ, on int32
	var oo, qt, Y0, uZ, Y1, Y2, qu, qv, aG, aH, Y3, Y4, Y5, Y6, Y7, Y8 int32
	var Y9, op, Za, oq, Zb, or, Zc, qw, aT, aU, Zd, ir, is, Ze, os, Zf int32
	var ot, it, K, L, N, u0, Zg, ou, Zh, ov, Zi, ow, Zj, ox, Zk, oy int32
	var Zl, oz, Zm, oA, Zn, oB, Zo, oC, Zp, oD, Zq, oE, Zr, oF, Zs, oG int32
	var Zt, oH, Zu, oI, Zv, oJ, Zw, oK, Zx, oL, Zy, u1, qx, u2, Zz, u3 int32
	var ZA, J, qy, qz, u4, qA, ZB, u5, ZC, u6, ZD, u7, ZE, u8, ZF, u9 int32
	var ZG, va, ZH, vb, ZI, vc, ZJ, vd, ZK, ve, ZL, ZM, ZN, vf, ZO, ZP int32
	var ZQ, vg, fX, fY, fZ, f0, f1, f2, ZR, oM, vh, oN, vi, oO, vj, oP int32
	var ab, ad, ae, ZS, qB, qC, qD, ZT, vk, oQ, vl, oR, ZU, oS, ZV, oT int32
	var ZW, oU, ZX, oV, ZY, oW, ZZ, oX, Z0, oY, Z1, oZ, vm, o0, vn, o1 int32
	var aV, aW, aX, Z2, Z3, Z4, Z5, Z6, Z7, Z8, Z9, qE, o2, aI, aaa, R int32
	var S, T, U, o3, qF, aab, qG, aac, qH, aad, qI, aae, aaf, vo, aag, aah int32
	var aai, aaj, f3, f4, f5, f6, qJ, aak, vp, vq, vr, vs, af, ag, vt, r int32
	var s, t, u, v, o4, o5, o6, o7, o8, o9, aal, pa, aam, C, D, E int32
	var F, G, aan, qK, qL, qM, cf, e9, fa, fb, fc, vu, vv, pb, aao, aap int32
	var qN, qO, qP, qQ, qR, qS, qT, qU, y, z, A, B, aaq, aar, aas, aat int32
	var aau, aav, V, W, aq, ar, as, at, iu, iv, iw, ix, iy, aaw, pc, pd int32
	var pe, ak, al, am, fd, fe, ff, fg, aax, aay, aaz, aaA, aaB, aaC, aJ, an int32
	var aK, aL, aM, aN, aO, aaD, aaE, vw, vx, vy, vz, vA, vB, pf, au, av int32
	var aw, ax, ay, az, aA, ah, aaF, aaG, vC, vD, vE, vF, vG, vH, vI, vJ int32
	var vK, vL, f, g, h, i, j, k, l, n, o, p, aaH, aaI, iz, iA int32
	var iB, iC, iD, iE, iF, iG, iH, qV, qW, qX, qY, qZ, q0, q1, q2, q3 int32
	var aaJ, aaK, pg, ph, pi, pj, pk, pl, pm, pn, fh, fi, fj, fk, fl, fm int32
	var fn, fo, aaL, aaM, po, pp, pq, pr, gV, gW, ps, aaN, aaO, aaP, aaQ, q4 int32
	var q5, q6, q7, q8, aaR, aaS, q9, ra, gX, rb, aaT, aaU, aaV, aW8, aW9, aXa int32
	var vM, vN, aaW, aaX, aaY, aaZ, aa0, w, q, x, aXb, aa1, aXc, aXd, vO, aa2 int32
	var rc, aXe, aa3, aa4, aXf, aXg, aXh, aXi, fp, aXj, aXk, aa5, vP, vQ int32
	var aXl, aXm, aXn, aXo, aXp, aXq, aXr int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = abf, agT, aih, aiz, aiP, ai5, aje, aj3, akm, akB, akQ, ak6, alp, alG, alZ, amj
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = amA, amQ, am6, anm, anD, anT, an9, aop, aoF, aoV, apb, apr, apH, apX, aqd, aqt
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aqM, aq2, ari, ary, arO, ar4, ask, asA, asQ, as6, ats, atO, at4, auk, auA, auQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = au6, avm, avC, avS, av8, awo, awE, awU, axa, axq, axG, axW, ayc, ays, ayI, ayY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = azh, azx, azN, az3, aAj, aAz, aAR, aBa, aBq, aBG, aBW, aCc, aCs, aCO, aC4, aDk
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aDA, aDT, aD9, aEp, aEF, aEV, aFb, aFu, aFN, aF3, aGj, aGz, aGP, aG5, aHl, aHB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aHR, aH7, aIn, aID, aIT, aI9, aJp, aJF, aJV, aKb, aKr, aKH, aKX, aLj, aMB, aMR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aM7, aNq, aNJ, aN2, aOf, aOv, aOE, aO7, aPM, aQf, aQt, aQN, aQ7, aRl, aRQ, aSs
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aSF, aSO, aTm, aTI, aT2, aUm, aUz, aUI, aUW, aVy, aVR, aV4, aWd, aWz, aWN, aW1
	aa6 = m.G0
	c = aa6 - 256
	m.G0 = c
	aa7 = m.G1
	vR = *(*int32)(unsafe.Add(a, uint32(aa7)+uint32(_consts[0])))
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
	aXb = m.G1
	aa1 = *(*int32)(unsafe.Add(a, uint32(aXb)+uint32(_consts[0])))
	if aa1 == 0 {
		goto kd
	}
	aXc = m.G1
	aXd = *(*int32)(unsafe.Add(a, uint32(aXc)+uint32(_consts[1])))
	if w^1|base.B2i32(aXd == 0) != 0 {
		rc = aa1
		goto ke
	}
	vO = m.G1
	Fn8000(m, vO+78467, x, vO+3548)
	a = m.M
	aa2 = *(*int32)(unsafe.Add(a, uint32(vO)+uint32(_consts[0])))
	if aa2 == 0 {
		fp = q
		goto x
	}
	rc = aa2
ke:
	aXe = m.G1
	*(*int32)(unsafe.Add(a, uint32(aXe)+uint32(_consts[0]))) = 0
	aa3 = *(*int32)(unsafe.Add(a, uint32(rc)))
	if 1073741823 < aa3 {
		fp = q
		goto x
	}
	aa4 = aa3 + -1
	*(*int32)(unsafe.Add(a, uint32(rc))) = aa4
	if aa4 != 0 {
		fp = q
		goto x
	}
	m.Env.X_Py_Dealloc(m, rc)
	a = m.M
	fp = q
x:
	aXj = m.G1
	aXk = *(*int32)(unsafe.Add(a, uint32(aXj)+uint32(_consts[0])))
	if aXk != 0 {
		goto kf
	}
	aa5 = -1
kg:
	vP = aa5
	vQ = fp
	goto dR
ka:
	aa8 = m.G1
	aa9 = m.G6
	aba = *(*int32)(unsafe.Add(a, uint32(aa9)))
	m.Env.PyErr_SetString(m, aba, aa8+121948)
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
	vW = m.Env.PyImport_AddModuleRef(m, vV+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(vV)+uint32(_consts[2]))) = vW
	if vW == 0 {
		w = rd
		q = c
		x = 1
		goto c
	}
	vX = m.G1
	vY = m.Env.PyImport_AddModuleRef(m, vX+62459)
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
	abb = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[0])))
	abc = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[2])))
	abd = m.Env.PyObject_SetAttrString(m, abb, re+93996, abc)
	a = m.M
	if !(vZ <= abd) {
		w = vZ
		q = c
		x = 1
		goto c
	}
	abe = m.G7
	rf = *(*int32)(unsafe.Add(a, uint32(abe)))
	if rf&-65536 == 51314688 {
		goto ki
	}
	v0 = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(rf) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(rf)>>(uint(v0)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	rg = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = rg + 78472
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = rg + 53884
	v1 = c + 48
	abf = m.Env.PyOS_snprintf(m, v1, int32(200), rg+71310, c+v0)
	a = m.M
	v2 = 1
	rh = 0
	abg = m.Env.PyErr_WarnEx(m, rh, v1, v2)
	a = m.M
	if abg < rh {
		w = rh
		q = c
		x = v2
		goto c
	}
ki:
	v3 = 0
	abh = m.G1
	v4 = m.Env.PyTuple_New(m, v3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abh)+uint32(_consts[4]))) = v4
	if v4 == 0 {
		w = v3
		q = c
		x = 1
		goto c
	}
	v5 = 0
	v6 = m.G1
	v7 = m.Env.PyBytes_FromStringAndSize(m, v6+122704, v5)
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
	wa = m.Env.PyUnicode_FromStringAndSize(m, v9+122704, v8)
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
	abi = m.G1
	abj = int32(*(*uint8)(unsafe.Add(a, uint32(abi+527040+rj))))
	gY = wc
	pu = abj | 65280
	f7 = rj + 1
kk:
	if pu&1 == 0 {
		goto kl
	}
	abk = m.G1
	abl = int32(*(*uint8)(unsafe.Add(a, uint32(abk+527040+f7))))
	*(*uint8)(unsafe.Add(a, uint32(iI+gY))) = uint8(abl)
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
	abp = m.G1
	abq = int32(*(*uint16)(unsafe.Add(a, uint32(abp+522384+py))))
	wh = abq & 4095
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
	abr = *(*int32)(unsafe.Add(a, uint32(c)+48))
	pA = abr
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
	aa0 = 1
kr:
	w = 0
	q = c
	x = aa0
	goto c
kl:
	we = f7 + 2
	abm = m.G1
	wf = abm + 527040 + f7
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
	abn = m.G1
	abo = int32(*(*uint8)(unsafe.Add(a, uint32(abn+527040+f7+2))))
	rl = f7 + 3
	pv = abo
	rm = iJ<<7&16256 + rk
	goto dU
dV:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	w = aaY
	q = c
	x = aaZ
	goto c
ko:
	aW8 = m.G1
	aW9 = m.G6
	aXa = *(*int32)(unsafe.Add(a, uint32(aW9)))
	m.Env.PyErr_SetString(m, aXa, aW8+70322)
	a = m.M
	vM = 1
	vN = 0
	aaW = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aaW {
		w = vN
		q = c
		x = vM
		goto c
	}
	aaX = aaW + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = aaX
	if aaX != 0 {
		w = vN
		q = c
		x = vM
		goto c
	}
	aaY = vN
	aaZ = vM
	goto dV
ku:
	rr = wl
	pB = -572
kv:
	wn = m.G1
	abt = int32(*(*uint16)(unsafe.Add(a, uint32(wn+526464+pB+572))))
	wo = abt & 1023
	wp = m.Env.PyBytes_FromStringAndSize(m, iI+rr, wo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wn+973380+pB)+uint32(_consts[7]))) = wp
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
		aaY = rt
		aaZ = rs
		goto dV
	}
	w = rt
	q = c
	x = rs
	goto c
kq:
	abs = m.G1
	*(*int32)(unsafe.Add(a, uint32(abs+973380+py+952))) = pA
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
	abu = m.G1
	abv = *(*int32)(unsafe.Add(a, uint32(abu+973380+ru)))
	abw = m.Env.PyObject_Hash(m, abv)
	a = m.M
	if abw == -1 {
		aa0 = wv
		goto kr
	}
	ww = ru + 4
	if ww != 5604 {
		ru = ww
		goto ky
	}
	gZ = 0
	abx = m.G1
	wx = m.Env.PyLong_FromLong(m, gZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abx)+uint32(_consts[8]))) = wx
	if wx == gZ {
		w = gZ
		q = c
		x = wv
		goto c
	}
	pC = 1
	aby = m.G1
	wy = m.Env.PyLong_FromLong(m, pC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aby)+uint32(_consts[9]))) = wy
	if wy == 0 {
		w = gZ
		q = c
		x = pC
		goto c
	}
	abz = m.G1
	wz = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abz)+uint32(_consts[10]))) = wz
	if wz == 0 {
		w = gZ
		q = c
		x = pC
		goto c
	}
	abA = m.G1
	wA = m.Env.PyLong_FromLong(m, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(abA)+uint32(_consts[11]))) = wA
	if wA == 0 {
		w = gZ
		q = c
		x = pC
		goto c
	}
	abB = m.Env.PyErr_Occurred(m)
	a = m.M
	if abB != 0 {
		goto j
	}
	abC = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = abC
	wB = 1
	iK = m.Env.PyTuple_Pack(m, wB, c)
	a = m.M
	if iK == 0 {
		goto kz
	}
	wC = m.G1
	wD = Fn7970(m, 0, wC+849920, iK)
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
	abD = m.G1
	abE = *(*int32)(unsafe.Add(a, uint32(abD)+uint32(_consts[12])))
	wG = abE
kA:
	if wG != 0 {
		goto dX
	}
kz:
	abF = m.Env.PyErr_Occurred(m)
	a = m.M
	if abF == 0 {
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
	aaV = 1
	w = aaV
	q = c
	x = aaV
	goto c
dX:
	abG = m.Env.PyErr_Occurred(m)
	a = m.M
	if abG != 0 {
		goto j
	}
	wH = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if wH == 0 {
		goto P
	}
	abH = m.G1
	iL = m.Env.PyUnicode_FromStringAndSize(m, abH+102922, int32(9))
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
	abI = m.G1
	*(*int32)(unsafe.Add(a, uint32(abI)+uint32(_consts[13]))) = wK
kC:
	rv = m.G1
	abL = *(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[12])))
	wO = Fn7970(m, abL, rv+850008, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(rv)+uint32(_consts[14]))) = wO
	if wO != 0 {
		goto kD
	}
	abM = m.Env.PyErr_Occurred(m)
	a = m.M
	if abM != 0 {
		goto j
	}
kD:
	abN = m.G1
	abO = *(*int32)(unsafe.Add(a, uint32(abN)+uint32(_consts[15])))
	if abO == 0 {
		goto kE
	}
	rw = m.G1
	abP = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[0])))
	abQ = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[16])))
	abR = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[17])))
	abS = m.Env.PyObject_SetAttr(m, abP, abQ, abR)
	a = m.M
	if abS < 0 {
		goto j
	}
kE:
	rx = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if rx == 0 {
		goto j
	}
	abT = m.G1
	abU = m.Env.PyDict_GetItemString(m, rx, abT+78472)
	a = m.M
	if abU != 0 {
		goto kF
	}
	wP = m.G1
	abV = *(*int32)(unsafe.Add(a, uint32(wP)+uint32(_consts[0])))
	abW = m.Env.PyDict_SetItemString(m, rx, wP+78472, abV)
	a = m.M
	if abW < 0 {
		goto j
	}
kF:
	abX = Fn7971(m)
	a = m.M
	if abX < 0 {
		goto j
	}
	abY = Fn7972(m)
	a = m.M
	if abY < 0 {
		goto j
	}
	abZ = Fn7973(m)
	a = m.M
	if abZ < 0 {
		goto j
	}
	ab0 = Fn7974(m)
	a = m.M
	if ab0 < 0 {
		goto j
	}
	ab1 = Fn7975(m)
	a = m.M
	if ab1 < 0 {
		goto j
	}
	ab2 = Fn7976(m)
	a = m.M
	if ab2 < 0 {
		goto j
	}
	ab3 = Fn7977(m)
	a = m.M
	if ab3 < 0 {
		goto j
	}
	ab4 = Fn7978(m)
	a = m.M
	if ab4 < 0 {
		goto j
	}
	ab5 = Fn7979(m)
	a = m.M
	if ab5 < 0 {
		goto j
	}
	ab6 = Fn7980(m)
	a = m.M
	if ab6 < 0 {
		goto j
	}
	ab7 = Fn7981(m)
	a = m.M
	if ab7 < 0 {
		goto j
	}
	ab8 = Fn7982(m)
	a = m.M
	if ab8 < 0 {
		goto j
	}
	ab9 = Fn7983(m)
	a = m.M
	if ab9 < 0 {
		goto j
	}
	aca = Fn7984(m)
	a = m.M
	if aca < 0 {
		goto j
	}
	d = 1
	iN = 0
	acb = m.G1
	acc = *(*int32)(unsafe.Add(a, uint32(acb)+uint32(_consts[18])))
	g0 = Fn7985(m, acc, iN, iN, iN, iN)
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
	abJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(abJ)+uint32(_consts[13]))) = wN
	abK = m.Env.PyErr_Occurred(m)
	a = m.M
	if abK == 0 {
		goto kC
	}
	w = wN
	q = c
	x = 1
	goto c
kG:
	wQ = m.G1
	acd = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[1])))
	ace = *(*int32)(unsafe.Add(a, uint32(wQ)+uint32(_consts[19])))
	acf = m.Env.PyDict_SetItem(m, acd, ace, g0)
	a = m.M
	if 0 <= acf {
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
	aax = fd
	aay = fe
	aaz = 0
	aaA = ff
	aaB = fg
kI:
	aaC = 0
	aJ = aax
	an = aay
	aK = aaC
	aL = aaz
	aM = aaA
	aN = aaB
	aO = aaC
s:
	aaD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aaD {
		goto d0
	}
	aaE = aaD + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = aaE
	if aaE != 0 {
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
	aaF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aaF {
		goto d1
	}
	aaG = aaF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = aaG
	if aaG != 0 {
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
	aaH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aaH {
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
	aaI = aaH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aaI
	if aaI != 0 {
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
	aaJ = *(*int32)(unsafe.Add(a, uint32(q1)))
	if 1073741823 < aaJ {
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
	aaK = aaJ + -1
	*(*int32)(unsafe.Add(a, uint32(q1))) = aaK
	if aaK != 0 {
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
	aaL = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < aaL {
		po = fh
		pp = fi
		pq = fj
		pr = fk
		gV = fl
		gW = fm
		ps = fo
		goto ap
	}
	aaM = aaL + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = aaM
	if aaM != 0 {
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
	aaN = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < aaN {
		goto aq
	}
	aaO = aaN + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = aaO
	if aaO != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
aq:
	if gV == 0 {
		goto ar
	}
	aaP = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < aaP {
		goto ar
	}
	aaQ = aaP + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = aaQ
	if aaQ != 0 {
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
	aaR = *(*int32)(unsafe.Add(a, uint32(q7)))
	if 1073741823 < aaR {
		q9 = q4
		ra = q5
		gX = q6
		rb = q8
		goto as
	}
	aaS = aaR + -1
	*(*int32)(unsafe.Add(a, uint32(q7))) = aaS
	if aaS != 0 {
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
	aaT = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < aaT {
		goto at
	}
	aaU = aaT + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = aaU
	if aaU != 0 {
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
	acg = m.G1
	ach = *(*int32)(unsafe.Add(a, uint32(acg)+uint32(_consts[20])))
	g1 = Fn7985(m, ach, iO, iO, iO, iO)
	a = m.M
	if g1 == 0 {
		w = d
		q = c
		x = 15
		goto c
	}
	wT = m.G1
	aci = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[1])))
	acj = *(*int32)(unsafe.Add(a, uint32(wT)+uint32(_consts[20])))
	ack = m.Env.PyDict_SetItem(m, aci, acj, g1)
	a = m.M
	if !(0 <= ack) {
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
	acl = m.G1
	acm = *(*int32)(unsafe.Add(a, uint32(acl)+uint32(_consts[21])))
	g2 = Fn7985(m, acm, iP, iP, iP, iP)
	a = m.M
	if g2 == 0 {
		w = d
		q = c
		x = 16
		goto c
	}
	wW = m.G1
	acn = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[1])))
	aco = *(*int32)(unsafe.Add(a, uint32(wW)+uint32(_consts[21])))
	acp = m.Env.PyDict_SetItem(m, acn, aco, g2)
	a = m.M
	if !(0 <= acp) {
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
	acq = m.G1
	acr = *(*int32)(unsafe.Add(a, uint32(acq)+uint32(_consts[22])))
	g3 = Fn7985(m, acr, iQ, iQ, iQ, iQ)
	a = m.M
	if g3 == 0 {
		w = d
		q = c
		x = 17
		goto c
	}
	wZ = m.G1
	acs = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[1])))
	act = *(*int32)(unsafe.Add(a, uint32(wZ)+uint32(_consts[22])))
	acu = m.Env.PyDict_SetItem(m, acs, act, g3)
	a = m.M
	if !(0 <= acu) {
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
	acv = m.G1
	acw = *(*int32)(unsafe.Add(a, uint32(acv)+uint32(_consts[23])))
	g4 = Fn7985(m, acw, iR, iR, iR, iR)
	a = m.M
	if g4 == 0 {
		w = d
		q = c
		x = 18
		goto c
	}
	w2 = m.G1
	acx = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[1])))
	acy = *(*int32)(unsafe.Add(a, uint32(w2)+uint32(_consts[23])))
	acz = m.Env.PyDict_SetItem(m, acx, acy, g4)
	a = m.M
	if !(0 <= acz) {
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
	acA = m.G1
	acB = *(*int32)(unsafe.Add(a, uint32(acA)+uint32(_consts[24])))
	g5 = Fn7985(m, acB, iS, iS, iS, iS)
	a = m.M
	if g5 == 0 {
		w = d
		q = c
		x = 19
		goto c
	}
	w5 = m.G1
	acC = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[1])))
	acD = *(*int32)(unsafe.Add(a, uint32(w5)+uint32(_consts[24])))
	acE = m.Env.PyDict_SetItem(m, acC, acD, g5)
	a = m.M
	if !(0 <= acE) {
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
	acF = m.G1
	acG = *(*int32)(unsafe.Add(a, uint32(acF)+uint32(_consts[25])))
	g6 = Fn7985(m, acG, iT, iT, iT, iT)
	a = m.M
	if g6 == 0 {
		w = d
		q = c
		x = 20
		goto c
	}
	w8 = m.G1
	acH = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[1])))
	acI = *(*int32)(unsafe.Add(a, uint32(w8)+uint32(_consts[25])))
	acJ = m.Env.PyDict_SetItem(m, acH, acI, g6)
	a = m.M
	if !(0 <= acJ) {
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
	acK = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = acK
	acL = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = acL
	rz = 0
	acM = *(*int32)(unsafe.Add(a, uint32(ry)+uint32(_consts[19])))
	ba = Fn7985(m, acM, c+48, 2, rz, rz)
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
	g7 = Fn7986(m, ba, xd)
	a = m.M
	if g7 == 0 {
		pc = ba
		pd = pD
		pe = rz
		goto H
	}
	xe = 0
	acN = m.G1
	acO = *(*int32)(unsafe.Add(a, uint32(acN)+uint32(_consts[1])))
	acP = m.Env.PyDict_SetItem(m, acO, xd, g7)
	a = m.M
	if acP < xe {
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
	g8 = Fn7986(m, ba, xc)
	a = m.M
	if g8 == 0 {
		V = ba
		W = pD
		goto i
	}
	xh = 0
	acQ = m.G1
	acR = *(*int32)(unsafe.Add(a, uint32(acQ)+uint32(_consts[1])))
	acS = m.Env.PyDict_SetItem(m, acR, xc, g8)
	a = m.M
	if acS < xh {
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
	acT = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = acT
	acU = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = acU
	acV = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = acV
	acW = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = acW
	rA = 0
	acX = *(*int32)(unsafe.Add(a, uint32(iU)+uint32(_consts[18])))
	ac = Fn7985(m, acX, c+48, 4, rA, rA)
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
	aaw = 0
	aJ = iu
	an = iv
	aK = aaw
	aL = aaw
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
	aav = 0
	aJ = aaq
	an = aar
	aK = aas
	aL = aav
	aM = aat
	aN = aav
	aO = aau
	goto s
d:
	aaq = 0
	aar = y
	aas = z
	aat = A
	aau = B
	goto ec
kN:
	pE = m.G1
	xm = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[31])))
	xn = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[30])))
	xo = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[29])))
	fq = 22
	xp = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[28])))
	g9 = Fn7986(m, ac, xp)
	a = m.M
	if g9 == 0 {
		pc = ac
		pd = fq
		pe = rA
		goto H
	}
	xq = 0
	acY = m.G1
	acZ = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[1])))
	ac0 = m.Env.PyDict_SetItem(m, acZ, xp, g9)
	a = m.M
	if ac0 < xq {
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
	ha = Fn7986(m, ac, xo)
	a = m.M
	if ha == 0 {
		V = ac
		W = fq
		goto i
	}
	xt = 0
	ac1 = m.G1
	ac2 = *(*int32)(unsafe.Add(a, uint32(ac1)+uint32(_consts[1])))
	ac3 = m.Env.PyDict_SetItem(m, ac2, xo, ha)
	a = m.M
	if ac3 < xt {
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
	hb = Fn7986(m, ac, xn)
	a = m.M
	if hb == 0 {
		V = ac
		W = fq
		goto i
	}
	xw = 0
	ac4 = m.G1
	ac5 = *(*int32)(unsafe.Add(a, uint32(ac4)+uint32(_consts[1])))
	ac6 = m.Env.PyDict_SetItem(m, ac5, xn, hb)
	a = m.M
	if ac6 < xw {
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
	hc = Fn7986(m, ac, xm)
	a = m.M
	if hc == 0 {
		V = ac
		W = fq
		goto i
	}
	xz = 0
	ac7 = m.G1
	ac8 = *(*int32)(unsafe.Add(a, uint32(ac7)+uint32(_consts[1])))
	ac9 = m.Env.PyDict_SetItem(m, ac8, xm, hc)
	a = m.M
	if ac9 < xz {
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
	ada = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ada
	rB = 0
	adb = *(*int32)(unsafe.Add(a, uint32(xE)+uint32(_consts[33])))
	f8 = Fn7985(m, adb, c+48, 1, rB, rB)
	a = m.M
	if f8 == 0 {
		w = 1
		q = c
		x = 23
		goto c
	}
	adc = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(adc)+uint32(_consts[32])))
	hd = Fn7986(m, f8, xF)
	a = m.M
	if hd == 0 {
		fd = 0
		fe = f8
		ff = 23
		fg = rB
		goto y
	}
	xG = 0
	add = m.G1
	ade = *(*int32)(unsafe.Add(a, uint32(add)+uint32(_consts[1])))
	adf = m.Env.PyDict_SetItem(m, ade, xF, hd)
	a = m.M
	if !(xG <= adf) {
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
	adg = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = adg
	rC = 0
	adh = *(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[35])))
	f9 = Fn7985(m, adh, c+48, 1, rC, rC)
	a = m.M
	if f9 == 0 {
		w = 1
		q = c
		x = 24
		goto c
	}
	adi = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(adi)+uint32(_consts[34])))
	he = Fn7986(m, f9, xM)
	a = m.M
	if he == 0 {
		fd = 0
		fe = f9
		ff = 24
		fg = rC
		goto y
	}
	xN = 0
	adj = m.G1
	adk = *(*int32)(unsafe.Add(a, uint32(adj)+uint32(_consts[1])))
	adl = m.Env.PyDict_SetItem(m, adk, xM, he)
	a = m.M
	if !(xN <= adl) {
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
	adm = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = adm
	rD = 0
	adn = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[24])))
	ga = Fn7985(m, adn, c+48, 1, rD, rD)
	a = m.M
	if ga == 0 {
		w = 1
		q = c
		x = 25
		goto c
	}
	ado = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(ado)+uint32(_consts[36])))
	hf = Fn7986(m, ga, xT)
	a = m.M
	if hf == 0 {
		fd = 0
		fe = ga
		ff = 25
		fg = rD
		goto y
	}
	xU = 0
	adp = m.G1
	adq = *(*int32)(unsafe.Add(a, uint32(adp)+uint32(_consts[1])))
	adr = m.Env.PyDict_SetItem(m, adq, xT, hf)
	a = m.M
	if !(xU <= adr) {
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
	ads = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ads
	aXl = *(*int64)(unsafe.Add(a, uint32(fr)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aXl
	adt = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = adt
	adu = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = adu
	aXm = *(*int64)(unsafe.Add(a, uint32(fr)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = aXm
	adv = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = adv
	adw = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = adw
	adx = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[44])))
	xZ = 0
	hg = Fn7985(m, adx, c+48, 9, xZ, xZ)
	a = m.M
	if hg == 0 {
		w = 1
		q = c
		x = 26
		goto c
	}
	gb = m.G1
	ady = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ady
	aXn = *(*int64)(unsafe.Add(a, uint32(gb)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aXn
	adz = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = adz
	adA = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = adA
	aXo = *(*int64)(unsafe.Add(a, uint32(gb)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = aXo
	adB = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = adB
	adC = *(*int32)(unsafe.Add(a, uint32(gb)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = adC
	rE = 0
kO:
	x0 = *(*int32)(unsafe.Add(a, uint32(c+48+rE)))
	hh = Fn7986(m, hg, x0)
	a = m.M
	if hh == 0 {
		goto eo
	}
	adD = m.G1
	adE = *(*int32)(unsafe.Add(a, uint32(adD)+uint32(_consts[1])))
	adF = m.Env.PyDict_SetItem(m, adE, x0, hh)
	a = m.M
	if adF < 0 {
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
	adG = m.G1
	adH = *(*int32)(unsafe.Add(a, uint32(adG)+uint32(_consts[45])))
	hi = Fn7985(m, adH, iV, iV, iV, iV)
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
	adI = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[1])))
	adJ = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[45])))
	adK = m.Env.PyDict_SetItem(m, adI, adJ, hi)
	a = m.M
	if 0 <= adK {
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
	adL = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = adL
	adM = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = adM
	adN = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = adN
	adO = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = adO
	adP = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = adP
	rF = 0
	adQ = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[45])))
	X = Fn7985(m, adQ, c+48, 5, rF, rF)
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
	hk = Fn7986(m, X, yd)
	a = m.M
	if hk == 0 {
		pc = X
		pd = bb
		pe = rF
		goto H
	}
	ye = 0
	adR = m.G1
	adS = *(*int32)(unsafe.Add(a, uint32(adR)+uint32(_consts[1])))
	adT = m.Env.PyDict_SetItem(m, adS, yd, hk)
	a = m.M
	if adT < ye {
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
	hl = Fn7986(m, X, yc)
	a = m.M
	if hl == 0 {
		V = X
		W = bb
		goto i
	}
	yh = 0
	adU = m.G1
	adV = *(*int32)(unsafe.Add(a, uint32(adU)+uint32(_consts[1])))
	adW = m.Env.PyDict_SetItem(m, adV, yc, hl)
	a = m.M
	if adW < yh {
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
	hm = Fn7986(m, X, yb)
	a = m.M
	if hm == 0 {
		V = X
		W = bb
		goto i
	}
	yk = 0
	adX = m.G1
	adY = *(*int32)(unsafe.Add(a, uint32(adX)+uint32(_consts[1])))
	adZ = m.Env.PyDict_SetItem(m, adY, yb, hm)
	a = m.M
	if adZ < yk {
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
	hn = Fn7986(m, X, ya)
	a = m.M
	if hn == 0 {
		V = X
		W = bb
		goto i
	}
	yn = 0
	ad0 = m.G1
	ad1 = *(*int32)(unsafe.Add(a, uint32(ad0)+uint32(_consts[1])))
	ad2 = m.Env.PyDict_SetItem(m, ad1, ya, hn)
	a = m.M
	if ad2 < yn {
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
	ho = Fn7986(m, X, x9)
	a = m.M
	if ho == 0 {
		V = X
		W = bb
		goto i
	}
	yq = 0
	ad3 = m.G1
	ad4 = *(*int32)(unsafe.Add(a, uint32(ad3)+uint32(_consts[1])))
	ad5 = m.Env.PyDict_SetItem(m, ad4, x9, ho)
	a = m.M
	if ad5 < yq {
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
	ad6 = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ad6
	rG = 0
	ad7 = *(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[52])))
	gc = Fn7985(m, ad7, c+48, 1, rG, rG)
	a = m.M
	if gc == 0 {
		w = 1
		q = c
		x = 40
		goto c
	}
	ad8 = m.G1
	yw = *(*int32)(unsafe.Add(a, uint32(ad8)+uint32(_consts[51])))
	hp = Fn7986(m, gc, yw)
	a = m.M
	if hp == 0 {
		fd = 0
		fe = gc
		ff = 40
		fg = rG
		goto y
	}
	yx = 0
	ad9 = m.G1
	aea = *(*int32)(unsafe.Add(a, uint32(ad9)+uint32(_consts[1])))
	aeb = m.Env.PyDict_SetItem(m, aea, yw, hp)
	a = m.M
	if !(yx <= aeb) {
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
	aec = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aec
	aed = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aed
	aee = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aee
	rH = 0
	aef = *(*int32)(unsafe.Add(a, uint32(pF)+uint32(_consts[56])))
	aC = Fn7985(m, aef, c+48, 3, rH, rH)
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
	hr = Fn7986(m, aC, yE)
	a = m.M
	if hr == 0 {
		pc = aC
		pd = hq
		pe = rH
		goto H
	}
	yF = 0
	aeg = m.G1
	aeh = *(*int32)(unsafe.Add(a, uint32(aeg)+uint32(_consts[1])))
	aei = m.Env.PyDict_SetItem(m, aeh, yE, hr)
	a = m.M
	if aei < yF {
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
	hs = Fn7986(m, aC, yD)
	a = m.M
	if hs == 0 {
		V = aC
		W = hq
		goto i
	}
	yI = 0
	aej = m.G1
	aek = *(*int32)(unsafe.Add(a, uint32(aej)+uint32(_consts[1])))
	ael = m.Env.PyDict_SetItem(m, aek, yD, hs)
	a = m.M
	if ael < yI {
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
	ht = Fn7986(m, aC, yC)
	a = m.M
	if ht == 0 {
		V = aC
		W = hq
		goto i
	}
	yL = 0
	aem = m.G1
	aen = *(*int32)(unsafe.Add(a, uint32(aem)+uint32(_consts[1])))
	aeo = m.Env.PyDict_SetItem(m, aen, yC, ht)
	a = m.M
	if aeo < yL {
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
	aep = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aep
	rJ = 0
	aeq = *(*int32)(unsafe.Add(a, uint32(yQ)+uint32(_consts[58])))
	gd = Fn7985(m, aeq, c+48, 1, rJ, rJ)
	a = m.M
	if gd == 0 {
		w = 1
		q = c
		x = 42
		goto c
	}
	aer = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(aer)+uint32(_consts[57])))
	hu = Fn7986(m, gd, yR)
	a = m.M
	if hu == 0 {
		fd = 0
		fe = gd
		ff = 42
		fg = rJ
		goto y
	}
	yS = 0
	aes = m.G1
	aet = *(*int32)(unsafe.Add(a, uint32(aes)+uint32(_consts[1])))
	aeu = m.Env.PyDict_SetItem(m, aet, yR, hu)
	a = m.M
	if !(yS <= aeu) {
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
	aXp = *(*int64)(unsafe.Add(a, uint32(yX)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aXp
	rK = 0
	aev = *(*int32)(unsafe.Add(a, uint32(yX)+uint32(_consts[60])))
	bc = Fn7985(m, aev, c+48, 2, rK, rK)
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
	hv = Fn7986(m, bc, y0)
	a = m.M
	if hv == 0 {
		pc = bc
		pd = pG
		pe = rK
		goto H
	}
	y1 = 0
	aew = m.G1
	aex = *(*int32)(unsafe.Add(a, uint32(aew)+uint32(_consts[1])))
	aey = m.Env.PyDict_SetItem(m, aex, y0, hv)
	a = m.M
	if aey < y1 {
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
	hw = Fn7986(m, bc, yZ)
	a = m.M
	if hw == 0 {
		V = bc
		W = pG
		goto i
	}
	y4 = 0
	aez = m.G1
	aeA = *(*int32)(unsafe.Add(a, uint32(aez)+uint32(_consts[1])))
	aeB = m.Env.PyDict_SetItem(m, aeA, yZ, hw)
	a = m.M
	if aeB < y4 {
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
	aeC = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aeC
	aXq = *(*int64)(unsafe.Add(a, uint32(fs)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aXq
	aeD = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aeD
	aeE = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aeE
	aeF = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aeF
	aeG = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aeG
	aeH = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[68])))
	aeI = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[69])))
	hx = Fn7985(m, aeH, c+48, 7, aeI, 1)
	a = m.M
	if hx == 0 {
		w = 1
		q = c
		x = 46
		goto c
	}
	hy = m.G1
	aeJ = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aeJ
	aXr = *(*int64)(unsafe.Add(a, uint32(hy)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = aXr
	aeK = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aeK
	aeL = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aeL
	aeM = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aeM
	aeN = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aeN
	rL = 0
kR:
	y9 = *(*int32)(unsafe.Add(a, uint32(c+48+rL)))
	hz = Fn7986(m, hx, y9)
	a = m.M
	if hz == 0 {
		goto eJ
	}
	aeO = m.G1
	aeP = *(*int32)(unsafe.Add(a, uint32(aeO)+uint32(_consts[1])))
	aeQ = m.Env.PyDict_SetItem(m, aeP, y9, hz)
	a = m.M
	if aeQ < 0 {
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
	aeR = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aeR
	aeS = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[71])))
	zf = 1
	aeT = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[72])))
	ge = Fn7985(m, aeS, c+48, zf, aeT, zf)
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
	qN = aao
	qO = aap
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
	afo = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = afo
	afp = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[74])))
	zO = 1
	afq = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[75])))
	gf = Fn7985(m, afp, c+48, zO, afq, zO)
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
	aeU = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(aeU)+uint32(_consts[70])))
	hA = Fn7986(m, ge, zh)
	a = m.M
	if hA == 0 {
		V = ge
		W = zg
		goto i
	}
	zi = 0
	aeV = m.G1
	aeW = *(*int32)(unsafe.Add(a, uint32(aeV)+uint32(_consts[1])))
	aeX = m.Env.PyDict_SetItem(m, aeW, zh, hA)
	a = m.M
	if aeX < zi {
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
	aeY = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aeY
	aeZ = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aeZ
	ae0 = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[78])))
	ae1 = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[79])))
	bd = Fn7985(m, ae0, c+48, 2, ae1, 1)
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
	hB = Fn7986(m, bd, zp)
	a = m.M
	if hB == 0 {
		V = bd
		W = pI
		goto i
	}
	zq = 0
	ae2 = m.G1
	ae3 = *(*int32)(unsafe.Add(a, uint32(ae2)+uint32(_consts[1])))
	ae4 = m.Env.PyDict_SetItem(m, ae3, zp, hB)
	a = m.M
	if ae4 < zq {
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
	hC = Fn7986(m, bd, zo)
	a = m.M
	if hC == 0 {
		V = bd
		W = pI
		goto i
	}
	zt = 0
	ae5 = m.G1
	ae6 = *(*int32)(unsafe.Add(a, uint32(ae5)+uint32(_consts[1])))
	ae7 = m.Env.PyDict_SetItem(m, ae6, zo, hC)
	a = m.M
	if ae7 < zt {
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
	ae8 = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ae8
	ae9 = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ae9
	afa = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[82])))
	afb = *(*int32)(unsafe.Add(a, uint32(pJ)+uint32(_consts[83])))
	be = Fn7985(m, afa, c+48, 2, afb, 1)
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
	hD = Fn7986(m, be, zA)
	a = m.M
	if hD == 0 {
		V = be
		W = pK
		goto i
	}
	zB = 0
	afc = m.G1
	afd = *(*int32)(unsafe.Add(a, uint32(afc)+uint32(_consts[1])))
	afe = m.Env.PyDict_SetItem(m, afd, zA, hD)
	a = m.M
	if afe < zB {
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
	hE = Fn7986(m, be, zz)
	a = m.M
	if hE == 0 {
		V = be
		W = pK
		goto i
	}
	zE = 0
	aff = m.G1
	afg = *(*int32)(unsafe.Add(a, uint32(aff)+uint32(_consts[1])))
	afh = m.Env.PyDict_SetItem(m, afg, zz, hE)
	a = m.M
	if afh < zE {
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
	afi = m.G1
	afj = *(*int32)(unsafe.Add(a, uint32(afi)+uint32(_consts[37])))
	bf = Fn7987(m, afj)
	a = m.M
	if bf == 0 {
		w = 1
		q = c
		x = 59
		goto c
	}
	afk = m.G22
	if bf == afk {
		goto eX
	}
	afl = m.G21
	if bf == afl {
		goto eX
	}
	afm = m.G5
	if bf != afm {
		goto kU
	}
eX:
	afn = m.G22
	zL = base.B2i32(bf == afn)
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
	af0 = m.G1
	af1 = *(*int32)(unsafe.Add(a, uint32(af0)+uint32(_consts[39])))
	aY = Fn7987(m, af1)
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
	afr = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(afr)+uint32(_consts[73])))
	hF = Fn7986(m, gf, zQ)
	a = m.M
	if hF == 0 {
		V = gf
		W = zP
		goto i
	}
	zR = 0
	afs = m.G1
	aft = *(*int32)(unsafe.Add(a, uint32(afs)+uint32(_consts[1])))
	afu = m.Env.PyDict_SetItem(m, aft, zQ, hF)
	a = m.M
	if afu < zR {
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
	afv = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = afv
	afw = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = afw
	afx = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[86])))
	afy = *(*int32)(unsafe.Add(a, uint32(pL)+uint32(_consts[87])))
	bg = Fn7985(m, afx, c+48, 2, afy, 1)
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
	hG = Fn7986(m, bg, zY)
	a = m.M
	if hG == 0 {
		V = bg
		W = pM
		goto i
	}
	zZ = 0
	afz = m.G1
	afA = *(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[1])))
	afB = m.Env.PyDict_SetItem(m, afA, zY, hG)
	a = m.M
	if afB < zZ {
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
	hH = Fn7986(m, bg, zX)
	a = m.M
	if hH == 0 {
		V = bg
		W = pM
		goto i
	}
	z2 = 0
	afC = m.G1
	afD = *(*int32)(unsafe.Add(a, uint32(afC)+uint32(_consts[1])))
	afE = m.Env.PyDict_SetItem(m, afD, zX, hH)
	a = m.M
	if afE < z2 {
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
	afF = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = afF
	afG = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[89])))
	z7 = 1
	afH = *(*int32)(unsafe.Add(a, uint32(rO)+uint32(_consts[90])))
	gg = Fn7985(m, afG, c+48, z7, afH, z7)
	a = m.M
	if gg == 0 {
		w = 1
		q = c
		x = 62
		goto c
	}
	z8 = 62
	afI = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(afI)+uint32(_consts[88])))
	hI = Fn7986(m, gg, z9)
	a = m.M
	if hI == 0 {
		V = gg
		W = z8
		goto i
	}
	Aa = 0
	afJ = m.G1
	afK = *(*int32)(unsafe.Add(a, uint32(afJ)+uint32(_consts[1])))
	afL = m.Env.PyDict_SetItem(m, afK, z9, hI)
	a = m.M
	if afL < Aa {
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
	afM = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = afM
	afN = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[92])))
	Af = 1
	afO = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[93])))
	gh = Fn7985(m, afN, c+48, Af, afO, Af)
	a = m.M
	if gh == 0 {
		w = 1
		q = c
		x = 63
		goto c
	}
	Ag = 63
	afP = m.G1
	Ah = *(*int32)(unsafe.Add(a, uint32(afP)+uint32(_consts[91])))
	hJ = Fn7986(m, gh, Ah)
	a = m.M
	if hJ == 0 {
		V = gh
		W = Ag
		goto i
	}
	Ai = 0
	afQ = m.G1
	afR = *(*int32)(unsafe.Add(a, uint32(afQ)+uint32(_consts[1])))
	afS = m.Env.PyDict_SetItem(m, afR, Ah, hJ)
	a = m.M
	if afS < Ai {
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
	afT = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = afT
	afU = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[95])))
	An = 1
	afV = *(*int32)(unsafe.Add(a, uint32(rQ)+uint32(_consts[96])))
	gi = Fn7985(m, afU, c+48, An, afV, An)
	a = m.M
	if gi == 0 {
		w = 1
		q = c
		x = 64
		goto c
	}
	Ao = 64
	afW = m.G1
	Ap = *(*int32)(unsafe.Add(a, uint32(afW)+uint32(_consts[94])))
	hK = Fn7986(m, gi, Ap)
	a = m.M
	if hK == 0 {
		V = gi
		W = Ao
		goto i
	}
	Aq = 0
	afX = m.G1
	afY = *(*int32)(unsafe.Add(a, uint32(afX)+uint32(_consts[1])))
	afZ = m.Env.PyDict_SetItem(m, afY, Ap, hK)
	a = m.M
	if afZ < Aq {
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
	af2 = m.G1
	af3 = *(*int32)(unsafe.Add(a, uint32(af2)+uint32(_consts[49])))
	ft = Fn7987(m, af3)
	a = m.M
	if ft == 0 {
		fd = 0
		fe = aY
		ff = 67
		fg = hL
		goto y
	}
	af4 = m.G1
	Av = *(*int32)(unsafe.Add(a, uint32(af4)+uint32(_consts[97])))
	af5 = *(*int32)(unsafe.Add(a, uint32(ft)+4))
	Aw = *(*int32)(unsafe.Add(a, uint32(af5)+72))
	if Aw == 0 {
		goto kW
	}
	af6 = m.T0[Aw].(func(*base.Module, int32, int32) int32)(m, ft, Av)
	a = m.M
	cg = af6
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
	af7 = m.Env.PyObject_GetAttr(m, ft, Av)
	a = m.M
	cg = af7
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
	af8 = m.G1
	af9 = *(*int32)(unsafe.Add(a, uint32(af8)+uint32(_consts[49])))
	fu = Fn7987(m, af9)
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
	aan = 0
	aJ = C
	an = D
	aK = E
	aL = aan
	aM = F
	aN = G
	aO = aan
	goto s
kZ:
	aga = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(aga)+uint32(_consts[98])))
	agb = *(*int32)(unsafe.Add(a, uint32(fu)+4))
	AA = *(*int32)(unsafe.Add(a, uint32(agb)+72))
	if AA == 0 {
		goto k0
	}
	agc = m.T0[AA].(func(*base.Module, int32, int32) int32)(m, fu, Az)
	a = m.M
	gj = agc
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
	agd = m.Env.PyObject_GetAttr(m, fu, Az)
	a = m.M
	gj = agd
	goto k1
fa:
	C = 0
	D = bi
	E = H
	F = 138
	G = aam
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
	aal = 0
	f = d
	g = c
	h = o4
	i = o5
	j = o6
	k = o7
	l = o8
	n = aal
	o = aal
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
	G = aak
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
	au = aag
	av = 0
	aw = aah
	ax = H
	ay = aai
	az = aaj
	aA = 197
	ah = cj
	goto p
fd:
	vo = 0
	aag = aaf
	aah = vo
	aai = vo
	aaj = vo
	goto fc
fe:
	C = 0
	D = bk
	E = H
	F = 200
	G = aae
	goto e
ff:
	qI = 0
	au = aad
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
	au = aac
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
	au = aab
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
	aaa = 0
	R = aaa
	S = aaa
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
	au = Z9
	av = qE
	aw = qE
	ax = b
	ay = qE
	az = qE
	aA = 321
	ah = fA
	goto p
fk:
	Z8 = 0
	f = d
	g = c
	h = Z3
	i = Z4
	j = Z5
	k = Z8
	l = b
	n = Z6
	o = Z8
	p = Z7
	goto a
t:
	Z2 = 0
	Z3 = Z2
	Z4 = aV
	Z5 = Z2
	Z6 = aW
	Z7 = aX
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
	G = Z1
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
	fc = Z0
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
	fc = ZZ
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
	fc = ZY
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
	fc = ZX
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
	fc = ZW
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
	fc = ZV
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
	fc = ZU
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
	ZT = 0
	Z3 = ZT
	Z4 = ZT
	Z5 = qB
	Z6 = qC
	Z7 = qD
	goto fk
m:
	ZS = 0
	r = ZS
	s = ZS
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
	atg = m.G1
	ath = *(*int32)(unsafe.Add(a, uint32(atg)+uint32(_consts[55])))
	h6 = Fn7987(m, ath)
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
	ZO = sJ
	ZP = sJ
	ZQ = sJ
k5:
	au = ZO
	av = 0
	aw = ZP
	ax = b
	ay = ZQ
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
	aj8 = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	*(*int32)(unsafe.Add(a, uint32(aj8)+8)) = D6
	aj9 = m.G2
	*(*int32)(unsafe.Add(a, uint32(ao)+72)) = aj9 + 4337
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
	aka = *(*int32)(unsafe.Add(a, uint32(e)))
	akb = m.G9
	akc = m.G1
	D8 = *(*int32)(unsafe.Add(a, uint32(akc)+uint32(_consts[99])))
	if aka != akb {
		goto k7
	}
	akd = m.Env.PyDict_SetItem(m, b, D8, ao)
	a = m.M
	D9 = akd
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
	hN = Fn7988(m, aY, hM)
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
	age = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[1])))
	agf = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[100])))
	agg = m.Env.PyDict_SetItem(m, age, agf, hN)
	a = m.M
	if !(rR <= agg) {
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
	agh = m.G1
	agi = *(*int32)(unsafe.Add(a, uint32(agh)+uint32(_consts[101])))
	hO = Fn7987(m, agi)
	a = m.M
	if hO == 0 {
		w = 1
		q = c
		x = 74
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = hO
	agj = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = agj
	hP = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if hP == 0 {
		aao = hO
		aap = rR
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
	agk = m.G9
	hQ = Fn7988(m, agk, hP)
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
	agl = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[1])))
	agm = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[102])))
	agn = m.Env.PyDict_SetItem(m, agl, agm, hQ)
	a = m.M
	if agn < rS {
		aao = hQ
		aap = rS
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
	ago = m.G1
	agp = *(*int32)(unsafe.Add(a, uint32(ago)+uint32(_consts[39])))
	hR = Fn7987(m, agp)
	a = m.M
	if hR == 0 {
		w = 1
		q = c
		x = 79
		goto c
	}
	agq = m.G1
	agr = *(*int32)(unsafe.Add(a, uint32(agq)+uint32(_consts[103])))
	hS = Fn7988(m, hR, agr)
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
	ags = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[1])))
	agt = *(*int32)(unsafe.Add(a, uint32(A0)+uint32(_consts[104])))
	agu = m.Env.PyDict_SetItem(m, ags, agt, hS)
	a = m.M
	if !(AZ <= agu) {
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
	agv = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[105])))
	agw = *(*int32)(unsafe.Add(a, uint32(A4)+uint32(_consts[106])))
	agx = m.Env.PyDict_SetItem(m, fv, agv, agw)
	a = m.M
	if agx < A3 {
		vv = A3
		goto au
	}
	A5 = 0
	A6 = m.G1
	agy = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[107])))
	agz = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[108])))
	agA = m.Env.PyDict_SetItem(m, fv, agy, agz)
	a = m.M
	if agA < A5 {
		vv = A5
		goto au
	}
	rT = 0
	A7 = m.G1
	agB = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[1])))
	agC = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[109])))
	agD = m.Env.PyDict_SetItem(m, agB, agC, fv)
	a = m.M
	if agD < rT {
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
	agE = m.G1
	agF = *(*int32)(unsafe.Add(a, uint32(agE)+uint32(_consts[39])))
	hT = Fn7987(m, agF)
	a = m.M
	if hT == 0 {
		w = 1
		q = c
		x = 92
		goto c
	}
	agG = m.G1
	agH = *(*int32)(unsafe.Add(a, uint32(agG)+uint32(_consts[110])))
	hU = Fn7988(m, hT, agH)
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
	agI = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[1])))
	agJ = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[111])))
	agK = m.Env.PyDict_SetItem(m, agI, agJ, hU)
	a = m.M
	if !(Bc <= agK) {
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
	agL = m.G60
	agM = *(*int32)(unsafe.Add(a, uint32(agL)))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = agM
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
	aD = Fn7989(m, Z)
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
	bh = Fn7990(m, aD)
	a = m.M
	if bh == 0 {
		aax = 0
		aay = aD
		aaz = Z
		aaA = iX
		aaB = Bj
		goto kI
	}
	rU = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[112])))
	agN = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[113])))
	agO = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[114])))
	ch = Fn7991(m, bh, aD, Bk, Bk, agN, agO)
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
	agP = m.G1
	agQ = m.Env.PyDict_SetItemString(m, ch, agP+95045, Z)
	a = m.M
	if !(Bm <= agQ) {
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
	agR = m.G1
	agS = *(*int32)(unsafe.Add(a, uint32(agR)+uint32(_consts[112])))
	gk = Fn7992(m, bh, agS, aD, ch)
	a = m.M
	if gk == 0 {
		e9 = aD
		fa = ch
		fb = iX
		fc = bh
		goto v
	}
	agT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gk)
	a = m.M
	Bp = m.G1
	agU = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[1])))
	agV = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[112])))
	agW = m.Env.PyDict_SetItem(m, agU, agV, gk)
	a = m.M
	if !(0 <= agW) {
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
	agX = m.G1
	agY = *(*int32)(unsafe.Add(a, uint32(agX)+uint32(_consts[115])))
	hV = Fn7993(m, agY, c+52, -2147483648)
	a = m.M
	if hV == 0 {
		w = 1
		q = c
		x = 109
		goto c
	}
	Bz = 0
	BA = m.G1
	agZ = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[1])))
	ag0 = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[116])))
	ag1 = m.Env.PyDict_SetItem(m, agZ, ag0, hV)
	a = m.M
	if !(Bz <= ag1) {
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
	ag2 = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[1])))
	ag3 = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[117])))
	ag4 = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[118])))
	ag5 = m.Env.PyDict_SetItem(m, ag2, ag3, ag4)
	a = m.M
	if !(0 <= ag5) {
		w = 1
		q = c
		x = 116
		goto c
	}
	BD = 122
	ag6 = m.G1
	ag7 = *(*int32)(unsafe.Add(a, uint32(ag6)+uint32(_consts[40])))
	iY = Fn7987(m, ag7)
	a = m.M
	if iY == 0 {
		w = 1
		q = c
		x = BD
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	ag8 = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ag8
	ag9 = m.G1
	aha = *(*int32)(unsafe.Add(a, uint32(ag9)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aha
	hW = Fn7993(m, iY, c+52, -2147483646)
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
	ahb = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[1])))
	ahc = *(*int32)(unsafe.Add(a, uint32(BH)+uint32(_consts[119])))
	ahd = m.Env.PyDict_SetItem(m, ahb, ahc, hW)
	a = m.M
	if !(BG <= ahd) {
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
	ahe = m.G1
	ahf = *(*int32)(unsafe.Add(a, uint32(ahe)+uint32(_consts[40])))
	iZ = Fn7987(m, ahf)
	a = m.M
	if iZ == 0 {
		w = 1
		q = c
		x = BK
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	ahg = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ahg
	ahh = m.G1
	ahi = *(*int32)(unsafe.Add(a, uint32(ahh)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ahi
	hX = Fn7993(m, iZ, c+52, -2147483646)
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
	ahj = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[1])))
	ahk = *(*int32)(unsafe.Add(a, uint32(BO)+uint32(_consts[120])))
	ahl = m.Env.PyDict_SetItem(m, ahj, ahk, hX)
	a = m.M
	if !(BN <= ahl) {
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
	ahm = m.G1
	ahn = *(*int32)(unsafe.Add(a, uint32(ahm)+uint32(_consts[40])))
	i0 = Fn7987(m, ahn)
	a = m.M
	if i0 == 0 {
		w = 1
		q = c
		x = BR
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	aho = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aho
	ahp = m.G1
	ahq = *(*int32)(unsafe.Add(a, uint32(ahp)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ahq
	hY = Fn7993(m, i0, c+52, -2147483646)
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
	ahr = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[1])))
	ahs = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[121])))
	aht = m.Env.PyDict_SetItem(m, ahr, ahs, hY)
	a = m.M
	if !(pN <= aht) {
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
	ahu = m.G1
	ahv = *(*int32)(unsafe.Add(a, uint32(ahu)+uint32(_consts[119])))
	gl = Fn7987(m, ahv)
	a = m.M
	if gl == 0 {
		w = 1
		q = c
		x = 131
		goto c
	}
	ahw = m.G1
	ahx = *(*int32)(unsafe.Add(a, uint32(ahw)+uint32(_consts[104])))
	hZ = Fn7987(m, ahx)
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
	ahy = m.G29
	h1 = Fn7988(m, ahy, h0)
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
	ahz = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[1])))
	ahA = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[122])))
	ahB = m.Env.PyDict_SetItem(m, ahz, ahA, h1)
	a = m.M
	if !(B4 <= ahB) {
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
	ahC = m.G1
	ahD = *(*int32)(unsafe.Add(a, uint32(ahC)+uint32(_consts[123])))
	gm = Fn7987(m, ahD)
	a = m.M
	if gm == 0 {
		w = 1
		q = c
		x = 132
		goto c
	}
	ahE = m.G1
	ahF = *(*int32)(unsafe.Add(a, uint32(ahE)+uint32(_consts[29])))
	h2 = Fn7987(m, ahF)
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
	ahG = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ahG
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
	ahH = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[1])))
	ahI = *(*int32)(unsafe.Add(a, uint32(Ck)+uint32(_consts[124])))
	ahJ = m.Env.PyDict_SetItem(m, ahH, ahI, h3)
	a = m.M
	if Cj <= ahJ {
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
	ahK = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[1])))
	ahL = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[126])))
	ahM = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[127])))
	ahN = m.Env.PyDict_SetItem(m, ahK, ahL, ahM)
	a = m.M
	if !(0 <= ahN) {
		w = 1
		q = c
		x = 134
		goto c
	}
	Cn = 0
	rX = m.G1
	ahO = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[4])))
	Co = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[128])))
	ahP = *(*int32)(unsafe.Add(a, uint32(rX)+uint32(_consts[113])))
	H = Fn7991(m, Cn, ahO, Co, Co, ahP, Cn)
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
	ahQ = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[129])))
	ahR = *(*int32)(unsafe.Add(a, uint32(Cq)+uint32(_consts[130])))
	ahS = m.Env.PyDict_SetItem(m, bi, ahQ, ahR)
	a = m.M
	if ahS < Cp {
		aam = Cp
		goto fa
	}
	Cr = 0
	Cs = m.G1
	ahT = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[131])))
	ahU = *(*int32)(unsafe.Add(a, uint32(Cs)+uint32(_consts[132])))
	ahV = m.Env.PyDict_SetItem(m, bi, ahT, ahU)
	a = m.M
	if ahV < Cr {
		aam = Cr
		goto fa
	}
	ahW = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ahX = m.G9
	ahY = m.G1
	Ct = *(*int32)(unsafe.Add(a, uint32(ahY)+uint32(_consts[133])))
	if ahW != ahX {
		goto lh
	}
	ahZ = m.Env.PyDict_SetItem(m, H, Ct, bi)
	a = m.M
	Cu = ahZ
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
	ah0 = m.Env.PyObject_SetItem(m, H, Ct, bi)
	a = m.M
	Cu = ah0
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
	ah1 = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[134])))
	ah2 = *(*int32)(unsafe.Add(a, uint32(Cy)+uint32(_consts[135])))
	ah3 = m.Env.PyDict_SetItem(m, aZ, ah1, ah2)
	a = m.M
	if ah3 < 0 {
		goto I
	}
	Cz = m.G1
	ah4 = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[136])))
	ah5 = *(*int32)(unsafe.Add(a, uint32(Cz)+uint32(_consts[137])))
	ah6 = m.Env.PyDict_SetItem(m, aZ, ah4, ah5)
	a = m.M
	if ah6 < 0 {
		goto I
	}
	CA = m.G1
	ah7 = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[138])))
	ah8 = *(*int32)(unsafe.Add(a, uint32(CA)+uint32(_consts[139])))
	ah9 = m.Env.PyDict_SetItem(m, aZ, ah7, ah8)
	a = m.M
	if ah9 < 0 {
		goto I
	}
	CB = m.G1
	aia = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[140])))
	aib = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[128])))
	aic = m.Env.PyDict_SetItem(m, aZ, aia, aib)
	a = m.M
	if aic < 0 {
		goto I
	}
	i1 = m.G1
	aid = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[141])))
	CC = 0
	aie = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[113])))
	aif = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[1])))
	aig = *(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[142])))
	gp = Fn7994(m, i1+847744, 1, aid, CC, aie, aif, aig)
	a = m.M
	if gp == CC {
		goto I
	}
	aih = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gp)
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
	aii = m.G1
	aij = *(*int32)(unsafe.Add(a, uint32(aii)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gp
	gq = Fn7993(m, aij, c+52, -2147483647)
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
	aik = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ail = m.G9
	aim = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(aim)+uint32(_consts[144])))
	if aik != ail {
		goto lk
	}
	ain = m.Env.PyDict_SetItem(m, H, CF, gq)
	a = m.M
	CG = ain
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
	aio = m.Env.PyObject_SetItem(m, H, CF, gq)
	a = m.M
	CG = aio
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
	aip = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[145])))
	aiq = *(*int32)(unsafe.Add(a, uint32(CL)+uint32(_consts[120])))
	air = m.Env.PyDict_SetItem(m, bj, aip, aiq)
	a = m.M
	if air < CK {
		aak = CK
		goto fb
	}
	CM = 0
	CN = m.G1
	ais = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[140])))
	ait = *(*int32)(unsafe.Add(a, uint32(CN)+uint32(_consts[120])))
	aiu = m.Env.PyDict_SetItem(m, bj, ais, ait)
	a = m.M
	if aiu < CM {
		aak = CM
		goto fb
	}
	rZ = 0
	i3 = m.G1
	aiv = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[146])))
	aiw = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[113])))
	aix = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[1])))
	aiy = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[147])))
	ci = Fn7994(m, i3+847760, rZ, aiv, rZ, aiw, aix, aiy)
	a = m.M
	if ci == 0 {
		y = bj
		z = H
		A = 194
		B = rZ
		goto d
	}
	aiz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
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
	aiA = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aiB = m.G9
	aiC = m.G1
	CO = *(*int32)(unsafe.Add(a, uint32(aiC)+uint32(_consts[148])))
	if aiA != aiB {
		goto ln
	}
	aiD = m.Env.PyDict_SetItem(m, H, CO, ci)
	a = m.M
	CP = aiD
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
	aiE = m.Env.PyObject_SetItem(m, H, CO, ci)
	a = m.M
	CP = aiE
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
	aiF = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[145])))
	aiG = *(*int32)(unsafe.Add(a, uint32(CU)+uint32(_consts[121])))
	aiH = m.Env.PyDict_SetItem(m, cj, aiF, aiG)
	a = m.M
	if !(CT <= aiH) {
		r0 = 0
		aag = r0
		aah = r0
		aai = r0
		aaj = CT
		goto fc
	}
	CV = 0
	CW = m.G1
	aiI = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[140])))
	aiJ = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[121])))
	aiK = m.Env.PyDict_SetItem(m, cj, aiI, aiJ)
	a = m.M
	if aiK < CV {
		aaf = CV
		goto fd
	}
	pO = 0
	i5 = m.G1
	aiL = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[149])))
	aiM = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[113])))
	aiN = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[1])))
	aiO = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[150])))
	ck = Fn7994(m, i5+847776, pO, aiL, pO, aiM, aiN, aiO)
	a = m.M
	if ck == pO {
		aaf = pO
		goto fd
	}
	aiP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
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
	aiQ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aiR = m.G9
	aiS = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(aiS)+uint32(_consts[151])))
	if aiQ != aiR {
		goto lq
	}
	aiT = m.Env.PyDict_SetItem(m, H, CX, ck)
	a = m.M
	CY = aiT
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
	aiU = m.Env.PyObject_SetItem(m, H, CX, ck)
	a = m.M
	CY = aiU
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
	aiV = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[152])))
	aiW = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[101])))
	aiX = m.Env.PyDict_SetItem(m, bk, aiV, aiW)
	a = m.M
	if aiX < C3 {
		aae = C3
		goto fe
	}
	C5 = 0
	C6 = m.G1
	aiY = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[140])))
	aiZ = *(*int32)(unsafe.Add(a, uint32(C6)+uint32(_consts[101])))
	ai0 = m.Env.PyDict_SetItem(m, bk, aiY, aiZ)
	a = m.M
	if ai0 < C5 {
		aae = C5
		goto fe
	}
	r1 = 0
	i7 = m.G1
	ai1 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[153])))
	ai2 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[113])))
	ai3 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[1])))
	ai4 = *(*int32)(unsafe.Add(a, uint32(i7)+uint32(_consts[154])))
	cl = Fn7994(m, i7+847792, r1, ai1, r1, ai2, ai3, ai4)
	a = m.M
	if cl == 0 {
		y = bk
		z = H
		A = 200
		B = r1
		goto d
	}
	ai5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cl)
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
	ai6 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ai7 = m.G9
	ai8 = m.G1
	C7 = *(*int32)(unsafe.Add(a, uint32(ai8)+uint32(_consts[155])))
	if ai6 != ai7 {
		goto lt
	}
	ai9 = m.Env.PyDict_SetItem(m, H, C7, cl)
	a = m.M
	C8 = ai9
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
	aja = m.Env.PyObject_SetItem(m, H, C7, cl)
	a = m.M
	C8 = aja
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
	ajb = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[4])))
	ajc = *(*int32)(unsafe.Add(a, uint32(Dc)+uint32(_consts[128])))
	ajd = m.G8
	bl = Fn7992(m, ajd, ajc, ajb, H)
	a = m.M
	if bl == 0 {
		Dd = 0
		R = Dd
		S = Dd
		T = H
		U = 138
		goto h
	}
	aje = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bl)
	a = m.M
	r2 = 137
	ajf = m.G1
	ajg = *(*int32)(unsafe.Add(a, uint32(ajf)+uint32(_consts[20])))
	fw = Fn7987(m, ajg)
	a = m.M
	if fw == 0 {
		f3 = H
		f4 = 0
		f5 = r2
		f6 = bl
		goto z
	}
	ajh = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(ajh)+uint32(_consts[156])))
	aji = *(*int32)(unsafe.Add(a, uint32(fw)+4))
	Df = *(*int32)(unsafe.Add(a, uint32(aji)+72))
	if Df == 0 {
		goto lw
	}
	ajj = m.T0[Df].(func(*base.Module, int32, int32) int32)(m, fw, De)
	a = m.M
	gr = ajj
lx:
	if gr == 0 {
		aad = fw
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
	ajl = m.G22
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ajl
	Di = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Di
	ajm = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(ajm)+uint32(_consts[157])))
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
	ajk = m.Env.PyObject_GetAttr(m, fw, De)
	a = m.M
	gr = ajk
	goto lx
lA:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bl
	Dp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Dp
	h4 = Fn7993(m, i9, c+52, -2147483647)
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
		aad = Dp
		goto ff
	}
	Ds = 0
	Dt = m.G1
	ajn = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[1])))
	ajo = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[128])))
	ajp = m.Env.PyDict_SetItem(m, ajn, ajo, h4)
	a = m.M
	if Ds <= ajp {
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
	ajq = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[4])))
	DC = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[158])))
	ajr = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[113])))
	ajs = *(*int32)(unsafe.Add(a, uint32(pP)+uint32(_consts[159])))
	b = Fn7991(m, DB, ajq, DC, DC, ajr, ajs)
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
	ajt = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[160])))
	aju = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[161])))
	ajv = m.Env.PyDict_SetItem(m, fx, ajt, aju)
	a = m.M
	if ajv < DD {
		aac = DD
		goto fg
	}
	ajw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ajx = m.G9
	ajy = m.G1
	DF = *(*int32)(unsafe.Add(a, uint32(ajy)+uint32(_consts[133])))
	if ajw != ajx {
		goto lD
	}
	ajz = m.Env.PyDict_SetItem(m, b, DF, fx)
	a = m.M
	DG = ajz
lE:
	DH = 0
	if DG < DH {
		aac = DH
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
	ajB = *(*int32)(unsafe.Add(a, uint32(e)))
	ajC = m.G9
	DK = m.G1
	DL = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[162])))
	DM = *(*int32)(unsafe.Add(a, uint32(DK)+uint32(_consts[163])))
	if ajB != ajC {
		goto lF
	}
	ajD = m.Env.PyDict_SetItem(m, b, DM, DL)
	a = m.M
	DN = ajD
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
	ajA = m.Env.PyObject_SetItem(m, b, DF, fx)
	a = m.M
	DG = ajA
	goto lE
lF:
	ajE = m.Env.PyObject_SetItem(m, b, DM, DL)
	a = m.M
	DN = ajE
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
	ajF = m.G1
	ajG = *(*int32)(unsafe.Add(a, uint32(ajF)+uint32(_consts[164])))
	ajH = m.Env.PySet_Add(m, fy, ajG)
	a = m.M
	if ajH < DQ {
		aab = DQ
		goto fh
	}
	ajI = *(*int32)(unsafe.Add(a, uint32(e)))
	ajJ = m.G9
	ajK = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(ajK)+uint32(_consts[160])))
	if ajI != ajJ {
		goto lI
	}
	ajL = m.Env.PyDict_SetItem(m, b, DR, fy)
	a = m.M
	DS = ajL
lJ:
	DT = 0
	if DS < DT {
		aab = DT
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
	ajM = m.Env.PyObject_SetItem(m, b, DR, fy)
	a = m.M
	DS = ajM
	goto lJ
lK:
	DX = 0
	DY = m.G1
	ajN = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[165])))
	ajO = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[166])))
	ajP = m.Env.PyDict_SetItem(m, aE, ajN, ajO)
	a = m.M
	if ajP < DX {
		o3 = DX
		goto K
	}
	DZ = 0
	D0 = m.G1
	ajQ = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[167])))
	ajR = *(*int32)(unsafe.Add(a, uint32(D0)+uint32(_consts[168])))
	ajS = m.Env.PyDict_SetItem(m, aE, ajQ, ajR)
	a = m.M
	if ajS < DZ {
		o3 = DZ
		goto K
	}
	D1 = 0
	D2 = m.G1
	ajT = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[169])))
	ajU = *(*int32)(unsafe.Add(a, uint32(D2)+uint32(_consts[170])))
	ajV = m.Env.PyDict_SetItem(m, aE, ajT, ajU)
	a = m.M
	if ajV < D1 {
		o3 = D1
		goto K
	}
	D3 = 0
	D4 = m.G1
	ajW = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[140])))
	ajX = *(*int32)(unsafe.Add(a, uint32(D4)+uint32(_consts[171])))
	ajY = m.Env.PyDict_SetItem(m, aE, ajW, ajX)
	a = m.M
	if ajY < D3 {
		o3 = D3
		goto K
	}
	pQ = 0
	ja = m.G1
	ajZ = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[172])))
	aj0 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[113])))
	aj1 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[1])))
	aj2 = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[173])))
	ao = Fn7994(m, ja+847808, pQ, ajZ, pQ, aj0, aj1, aj2)
	a = m.M
	if ao == pQ {
		o3 = pQ
		goto K
	}
	aj3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	r4 = 0
	aj4 = m.G1
	aj5 = *(*int32)(unsafe.Add(a, uint32(aj4)+uint32(_consts[174])))
	D5 = m.Env.PyObject_CallObject(m, aj5, r4)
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
	aj6 = m.G1
	aj7 = *(*int32)(unsafe.Add(a, uint32(aj6)+uint32(_consts[117])))
	D6 = Fn7987(m, aj7)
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
	ake = m.Env.PyObject_SetItem(m, b, D8, ao)
	a = m.M
	D9 = ake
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
	akf = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[140])))
	akg = *(*int32)(unsafe.Add(a, uint32(Ed)+uint32(_consts[175])))
	akh = m.Env.PyDict_SetItem(m, fz, akf, akg)
	a = m.M
	if akh < 0 {
		goto fi
	}
	jc = m.G1
	sb = 0
	aki = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[176])))
	akj = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[113])))
	akk = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[1])))
	akl = *(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[177])))
	gt = Fn7994(m, jc+847824, sb, aki, sb, akj, akk, akl)
	a = m.M
	if gt == sb {
		goto fi
	}
	akm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gt)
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
	akn = m.G1
	ako = *(*int32)(unsafe.Add(a, uint32(akn)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gt
	gu = Fn7993(m, ako, c+52, -2147483647)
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
	akp = *(*int32)(unsafe.Add(a, uint32(e)))
	akq = m.G9
	akr = m.G1
	Eg = *(*int32)(unsafe.Add(a, uint32(akr)+uint32(_consts[62])))
	if akp != akq {
		goto lL
	}
	aks = m.Env.PyDict_SetItem(m, b, Eg, gu)
	a = m.M
	Eh = aks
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
	akt = m.Env.PyObject_SetItem(m, b, Eg, gu)
	a = m.M
	Eh = akt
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
	akE = *(*int32)(unsafe.Add(a, uint32(e)))
	akF = m.G9
	akG = m.G1
	Er = *(*int32)(unsafe.Add(a, uint32(akG)+uint32(_consts[179])))
	if akE != akF {
		goto lR
	}
	akH = m.Env.PyDict_SetItem(m, b, Er, gw)
	a = m.M
	Es = akH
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
	aku = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[140])))
	akv = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[104])))
	akw = m.Env.PyDict_SetItem(m, fA, aku, akv)
	a = m.M
	if akw < El {
		Z9 = El
		goto fj
	}
	pR = 0
	je = m.G1
	akx = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[180])))
	aky = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[113])))
	akz = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[1])))
	akA = *(*int32)(unsafe.Add(a, uint32(je)+uint32(_consts[181])))
	gv = Fn7994(m, je+847840, pR, akx, pR, aky, akz, akA)
	a = m.M
	if gv == pR {
		Z9 = pR
		goto fj
	}
	akB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gv)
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
	akC = m.G1
	akD = *(*int32)(unsafe.Add(a, uint32(akC)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gv
	gw = Fn7993(m, akD, c+52, -2147483647)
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
	akI = m.Env.PyObject_SetItem(m, b, Er, gw)
	a = m.M
	Es = akI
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
	akJ = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[140])))
	akK = *(*int32)(unsafe.Add(a, uint32(Ey)+uint32(_consts[182])))
	akL = m.Env.PyDict_SetItem(m, cm, akJ, akK)
	a = m.M
	if !(Ex <= akL) {
		C = 0
		D = cm
		E = b
		F = 328
		G = Ex
		goto e
	}
	sc = 0
	jg = m.G1
	akM = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[183])))
	akN = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[113])))
	akO = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[1])))
	akP = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[184])))
	cn = Fn7994(m, jg+847856, sc, akM, sc, akN, akO, akP)
	a = m.M
	if cn == 0 {
		y = cm
		z = b
		A = 328
		B = sc
		goto d
	}
	akQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cn)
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
	akR = *(*int32)(unsafe.Add(a, uint32(e)))
	akS = m.G9
	akT = m.G1
	Ez = *(*int32)(unsafe.Add(a, uint32(akT)+uint32(_consts[185])))
	if akR != akS {
		goto lU
	}
	akU = m.Env.PyDict_SetItem(m, b, Ez, cn)
	a = m.M
	EA = akU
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
	akV = m.Env.PyObject_SetItem(m, b, Ez, cn)
	a = m.M
	EA = akV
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
	akW = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[186])))
	akX = *(*int32)(unsafe.Add(a, uint32(EE)+uint32(_consts[187])))
	akY = m.Env.PyDict_SetItem(m, bm, akW, akX)
	a = m.M
	if akY < 0 {
		goto fl
	}
	EF = m.G1
	akZ = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[140])))
	ak0 = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[188])))
	ak1 = m.Env.PyDict_SetItem(m, bm, akZ, ak0)
	a = m.M
	if ak1 < 0 {
		goto fl
	}
	ji = m.G1
	EG = 0
	ak2 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[189])))
	ak3 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[113])))
	ak4 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[1])))
	ak5 = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[190])))
	co = Fn7994(m, ji+847872, EG, ak2, EG, ak3, ak4, ak5)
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
	ak6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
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
	ak7 = *(*int32)(unsafe.Add(a, uint32(e)))
	ak8 = m.G9
	ak9 = m.G1
	EH = *(*int32)(unsafe.Add(a, uint32(ak9)+uint32(_consts[191])))
	if ak7 != ak8 {
		goto lX
	}
	ala = m.Env.PyDict_SetItem(m, b, EH, co)
	a = m.M
	EI = ala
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
	alb = m.Env.PyObject_SetItem(m, b, EH, co)
	a = m.M
	EI = alb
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
	alc = *(*int32)(unsafe.Add(a, uint32(EO)+uint32(_consts[152])))
	ald = *(*int32)(unsafe.Add(a, uint32(EO)+uint32(_consts[47])))
	ale = m.Env.PyDict_SetItem(m, a0, alc, ald)
	a = m.M
	if ale < EN {
		vn = EN
		goto ax
	}
	EP = 0
	EQ = m.G1
	alf = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[179])))
	alg = *(*int32)(unsafe.Add(a, uint32(EQ)+uint32(_consts[104])))
	alh = m.Env.PyDict_SetItem(m, a0, alf, alg)
	a = m.M
	if alh < EP {
		vn = EP
		goto ax
	}
	ER = 0
	ES = m.G1
	ali = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[140])))
	alj = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[102])))
	alk = m.Env.PyDict_SetItem(m, a0, ali, alj)
	a = m.M
	if alk < ER {
		vn = ER
		goto ax
	}
	se = 0
	jl = m.G1
	all = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[192])))
	alm = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[113])))
	aln = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[1])))
	alo = *(*int32)(unsafe.Add(a, uint32(jl)+uint32(_consts[193])))
	bn = Fn7994(m, jl+847888, se, all, se, alm, aln, alo)
	a = m.M
	if bn == 0 {
		y = a0
		z = b
		A = 403
		B = se
		goto d
	}
	alp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	alq = m.G1
	sf = *(*int32)(unsafe.Add(a, uint32(alq)+uint32(_consts[194])))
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
	alr = *(*int32)(unsafe.Add(a, uint32(e)))
	als = m.G9
	alt = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(alt)+uint32(_consts[195])))
	if alr != als {
		goto l1
	}
	alu = m.Env.PyDict_SetItem(m, b, EU, bn)
	a = m.M
	EV = alu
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
	alv = m.Env.PyObject_SetItem(m, b, EU, bn)
	a = m.M
	EV = alv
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
	alw = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[152])))
	alx = *(*int32)(unsafe.Add(a, uint32(EZ)+uint32(_consts[85])))
	aly = m.Env.PyDict_SetItem(m, bo, alw, alx)
	a = m.M
	if aly < 0 {
		goto fm
	}
	E0 = m.G1
	alz = *(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[140])))
	alA = *(*int32)(unsafe.Add(a, uint32(E0)+uint32(_consts[102])))
	alB = m.Env.PyDict_SetItem(m, bo, alz, alA)
	a = m.M
	if alB < 0 {
		goto fm
	}
	jn = m.G1
	E1 = 0
	alC = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[196])))
	alD = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[113])))
	alE = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[1])))
	alF = *(*int32)(unsafe.Add(a, uint32(jn)+uint32(_consts[197])))
	cp = Fn7994(m, jn+847904, E1, alC, E1, alD, alE, alF)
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
	alG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cp)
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
	alH = *(*int32)(unsafe.Add(a, uint32(e)))
	alI = m.G9
	alJ = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(alJ)+uint32(_consts[198])))
	if alH != alI {
		goto l4
	}
	alK = m.Env.PyDict_SetItem(m, b, E2, cp)
	a = m.M
	E3 = alK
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
	alL = m.Env.PyObject_SetItem(m, b, E2, cp)
	a = m.M
	E3 = alL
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
	alM = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[199])))
	alN = *(*int32)(unsafe.Add(a, uint32(E9)+uint32(_consts[102])))
	alO = m.Env.PyDict_SetItem(m, a1, alM, alN)
	a = m.M
	if alO < E8 {
		vm = E8
		goto ay
	}
	Fa = 0
	Fb = m.G1
	alP = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[200])))
	alQ = *(*int32)(unsafe.Add(a, uint32(Fb)+uint32(_consts[201])))
	alR = m.Env.PyDict_SetItem(m, a1, alP, alQ)
	a = m.M
	if alR < Fa {
		vm = Fa
		goto ay
	}
	Fc = 0
	Fd = m.G1
	alS = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[140])))
	alT = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[102])))
	alU = m.Env.PyDict_SetItem(m, a1, alS, alT)
	a = m.M
	if alU < Fc {
		vm = Fc
		goto ay
	}
	sh = 0
	jq = m.G1
	alV = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[202])))
	alW = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[113])))
	alX = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[1])))
	alY = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[203])))
	bp = Fn7994(m, jq+847920, sh, alV, sh, alW, alX, alY)
	a = m.M
	if bp == 0 {
		y = a1
		z = b
		A = 593
		B = sh
		goto d
	}
	alZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	al0 = m.G1
	si = *(*int32)(unsafe.Add(a, uint32(al0)+uint32(_consts[204])))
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
	al1 = *(*int32)(unsafe.Add(a, uint32(e)))
	al2 = m.G9
	al3 = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(al3)+uint32(_consts[205])))
	if al1 != al2 {
		goto l8
	}
	al4 = m.Env.PyDict_SetItem(m, b, Ff, bp)
	a = m.M
	Fg = al4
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
	al5 = m.Env.PyObject_SetItem(m, b, Ff, bp)
	a = m.M
	Fg = al5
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
	al6 = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[199])))
	al7 = *(*int32)(unsafe.Add(a, uint32(Fk)+uint32(_consts[101])))
	al8 = m.Env.PyDict_SetItem(m, a2, al6, al7)
	a = m.M
	if al8 < 0 {
		goto az
	}
	Fl = m.G1
	al9 = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[200])))
	ama = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[201])))
	amb = m.Env.PyDict_SetItem(m, a2, al9, ama)
	a = m.M
	if amb < 0 {
		goto az
	}
	Fm = m.G1
	amc = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[140])))
	amd = *(*int32)(unsafe.Add(a, uint32(Fm)+uint32(_consts[101])))
	ame = m.Env.PyDict_SetItem(m, a2, amc, amd)
	a = m.M
	if ame < 0 {
		goto az
	}
	js = m.G1
	Fn = 0
	amf = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[206])))
	amg = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[113])))
	amh = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[1])))
	ami = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[207])))
	bq = Fn7994(m, js+847936, Fn, amf, Fn, amg, amh, ami)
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
	amj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	amk = m.G1
	sk = *(*int32)(unsafe.Add(a, uint32(amk)+uint32(_consts[204])))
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
	aml = *(*int32)(unsafe.Add(a, uint32(e)))
	amm = m.G9
	amn = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(amn)+uint32(_consts[208])))
	if aml != amm {
		goto mc
	}
	amo = m.Env.PyDict_SetItem(m, b, Fp, bq)
	a = m.M
	Fq = amo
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
	amp = m.Env.PyObject_SetItem(m, b, Fp, bq)
	a = m.M
	Fq = amp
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
	amq = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[152])))
	amr = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[209])))
	ams = m.Env.PyDict_SetItem(m, br, amq, amr)
	a = m.M
	if ams < Fv {
		Z1 = Fv
		goto fn
	}
	Fx = 0
	Fy = m.G1
	amt = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[140])))
	amu = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[102])))
	amv = m.Env.PyDict_SetItem(m, br, amt, amu)
	a = m.M
	if amv < Fx {
		Z1 = Fx
		goto fn
	}
	sl = 0
	jv = m.G1
	amw = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[210])))
	amx = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[113])))
	amy = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	amz = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[211])))
	cq = Fn7994(m, jv+847952, sl, amw, sl, amx, amy, amz)
	a = m.M
	if cq == 0 {
		y = br
		z = b
		A = 625
		B = sl
		goto d
	}
	amA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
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
	amB = *(*int32)(unsafe.Add(a, uint32(e)))
	amC = m.G9
	amD = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(amD)+uint32(_consts[212])))
	if amB != amC {
		goto mf
	}
	amE = m.Env.PyDict_SetItem(m, b, Fz, cq)
	a = m.M
	FA = amE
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
	amF = m.Env.PyObject_SetItem(m, b, Fz, cq)
	a = m.M
	FA = amF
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
	amG = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[152])))
	amH = *(*int32)(unsafe.Add(a, uint32(FE)+uint32(_consts[213])))
	amI = m.Env.PyDict_SetItem(m, bs, amG, amH)
	a = m.M
	if amI < 0 {
		goto fo
	}
	FF = m.G1
	amJ = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[140])))
	amK = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[102])))
	amL = m.Env.PyDict_SetItem(m, bs, amJ, amK)
	a = m.M
	if amL < 0 {
		goto fo
	}
	jx = m.G1
	FG = 0
	amM = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[214])))
	amN = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[113])))
	amO = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[1])))
	amP = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[215])))
	cr = Fn7994(m, jx+847968, FG, amM, FG, amN, amO, amP)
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
	amQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cr)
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
	amR = *(*int32)(unsafe.Add(a, uint32(e)))
	amS = m.G9
	amT = m.G1
	FH = *(*int32)(unsafe.Add(a, uint32(amT)+uint32(_consts[216])))
	if amR != amS {
		goto mi
	}
	amU = m.Env.PyDict_SetItem(m, b, FH, cr)
	a = m.M
	FI = amU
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
	amV = m.Env.PyObject_SetItem(m, b, FH, cr)
	a = m.M
	FI = amV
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
	amW = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[152])))
	amX = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[217])))
	amY = m.Env.PyDict_SetItem(m, bt, amW, amX)
	a = m.M
	if amY < FN {
		Z0 = FN
		goto fp
	}
	FP = 0
	FQ = m.G1
	amZ = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[140])))
	am0 = *(*int32)(unsafe.Add(a, uint32(FQ)+uint32(_consts[102])))
	am1 = m.Env.PyDict_SetItem(m, bt, amZ, am0)
	a = m.M
	if am1 < FP {
		Z0 = FP
		goto fp
	}
	sn = 0
	jA = m.G1
	am2 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[218])))
	am3 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[113])))
	am4 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[1])))
	am5 = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[219])))
	cs = Fn7994(m, jA+847984, sn, am2, sn, am3, am4, am5)
	a = m.M
	if cs == 0 {
		y = bt
		z = b
		A = 641
		B = sn
		goto d
	}
	am6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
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
	am7 = *(*int32)(unsafe.Add(a, uint32(e)))
	am8 = m.G9
	am9 = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(am9)+uint32(_consts[220])))
	if am7 != am8 {
		goto ml
	}
	ana = m.Env.PyDict_SetItem(m, b, FR, cs)
	a = m.M
	FS = ana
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
	anb = m.Env.PyObject_SetItem(m, b, FR, cs)
	a = m.M
	FS = anb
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
	anc = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[152])))
	and = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[221])))
	ane = m.Env.PyDict_SetItem(m, bu, anc, and)
	a = m.M
	if ane < 0 {
		goto fq
	}
	FX = m.G1
	anf = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[140])))
	ang = *(*int32)(unsafe.Add(a, uint32(FX)+uint32(_consts[102])))
	anh = m.Env.PyDict_SetItem(m, bu, anf, ang)
	a = m.M
	if anh < 0 {
		goto fq
	}
	jC = m.G1
	FY = 0
	ani = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[222])))
	anj = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[113])))
	ank = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[1])))
	anl = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[223])))
	ct = Fn7994(m, jC+848000, FY, ani, FY, anj, ank, anl)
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
	anm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ct)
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
	ann = *(*int32)(unsafe.Add(a, uint32(e)))
	ano = m.G9
	anp = m.G1
	FZ = *(*int32)(unsafe.Add(a, uint32(anp)+uint32(_consts[224])))
	if ann != ano {
		goto mo
	}
	anq = m.Env.PyDict_SetItem(m, b, FZ, ct)
	a = m.M
	F0 = anq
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
	anr = m.Env.PyObject_SetItem(m, b, FZ, ct)
	a = m.M
	F0 = anr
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
	ans = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[152])))
	ant = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[225])))
	anu = m.Env.PyDict_SetItem(m, bv, ans, ant)
	a = m.M
	if anu < F5 {
		ZZ = F5
		goto fr
	}
	F7 = 0
	F8 = m.G1
	anv = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[140])))
	anw = *(*int32)(unsafe.Add(a, uint32(F8)+uint32(_consts[102])))
	anx = m.Env.PyDict_SetItem(m, bv, anv, anw)
	a = m.M
	if anx < F7 {
		ZZ = F7
		goto fr
	}
	sp = 0
	jF = m.G1
	anz = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[226])))
	anA = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[113])))
	anB = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1])))
	anC = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[227])))
	cu = Fn7994(m, jF+848016, sp, anz, sp, anA, anB, anC)
	a = m.M
	if cu == 0 {
		y = bv
		z = b
		A = 663
		B = sp
		goto d
	}
	anD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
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
	anE = *(*int32)(unsafe.Add(a, uint32(e)))
	anF = m.G9
	anG = m.G1
	F9 = *(*int32)(unsafe.Add(a, uint32(anG)+uint32(_consts[228])))
	if anE != anF {
		goto mr
	}
	anH = m.Env.PyDict_SetItem(m, b, F9, cu)
	a = m.M
	Ga = anH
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
	anI = m.Env.PyObject_SetItem(m, b, F9, cu)
	a = m.M
	Ga = anI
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
	anJ = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[152])))
	anK = *(*int32)(unsafe.Add(a, uint32(Ge)+uint32(_consts[229])))
	anL = m.Env.PyDict_SetItem(m, bw, anJ, anK)
	a = m.M
	if anL < 0 {
		goto fs
	}
	Gf = m.G1
	anM = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[140])))
	anN = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[102])))
	anO = m.Env.PyDict_SetItem(m, bw, anM, anN)
	a = m.M
	if anO < 0 {
		goto fs
	}
	jH = m.G1
	Gg = 0
	anP = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[230])))
	anQ = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[113])))
	anR = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[1])))
	anS = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[231])))
	cv = Fn7994(m, jH+848032, Gg, anP, Gg, anQ, anR, anS)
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
	anT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cv)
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
	anU = *(*int32)(unsafe.Add(a, uint32(e)))
	anV = m.G9
	anW = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(anW)+uint32(_consts[232])))
	if anU != anV {
		goto mu
	}
	anX = m.Env.PyDict_SetItem(m, b, Gh, cv)
	a = m.M
	Gi = anX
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
	anY = m.Env.PyObject_SetItem(m, b, Gh, cv)
	a = m.M
	Gi = anY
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
	anZ = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[152])))
	an0 = *(*int32)(unsafe.Add(a, uint32(Go)+uint32(_consts[233])))
	an1 = m.Env.PyDict_SetItem(m, bx, anZ, an0)
	a = m.M
	if an1 < Gn {
		ZY = Gn
		goto ft
	}
	Gp = 0
	Gq = m.G1
	an2 = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[140])))
	an3 = *(*int32)(unsafe.Add(a, uint32(Gq)+uint32(_consts[102])))
	an4 = m.Env.PyDict_SetItem(m, bx, an2, an3)
	a = m.M
	if an4 < Gp {
		ZY = Gp
		goto ft
	}
	sr = 0
	jK = m.G1
	an5 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[234])))
	an6 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[113])))
	an7 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[1])))
	an8 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[235])))
	cw = Fn7994(m, jK+848048, sr, an5, sr, an6, an7, an8)
	a = m.M
	if cw == 0 {
		y = bx
		z = b
		A = 691
		B = sr
		goto d
	}
	an9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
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
	aoa = *(*int32)(unsafe.Add(a, uint32(e)))
	aob = m.G9
	aoc = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(aoc)+uint32(_consts[236])))
	if aoa != aob {
		goto mx
	}
	aod = m.Env.PyDict_SetItem(m, b, Gr, cw)
	a = m.M
	Gs = aod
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
	aoe = m.Env.PyObject_SetItem(m, b, Gr, cw)
	a = m.M
	Gs = aoe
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
	aof = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[152])))
	aog = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[237])))
	aoh = m.Env.PyDict_SetItem(m, by, aof, aog)
	a = m.M
	if aoh < 0 {
		goto fu
	}
	Gx = m.G1
	aoi = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[140])))
	aoj = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[102])))
	aok = m.Env.PyDict_SetItem(m, by, aoi, aoj)
	a = m.M
	if aok < 0 {
		goto fu
	}
	jM = m.G1
	Gy = 0
	aol = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[238])))
	aom = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[113])))
	aon = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[1])))
	aoo = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[239])))
	cx = Fn7994(m, jM+848064, Gy, aol, Gy, aom, aon, aoo)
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
	aop = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cx)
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
	aoq = *(*int32)(unsafe.Add(a, uint32(e)))
	aor = m.G9
	aos = m.G1
	Gz = *(*int32)(unsafe.Add(a, uint32(aos)+uint32(_consts[240])))
	if aoq != aor {
		goto mA
	}
	aot = m.Env.PyDict_SetItem(m, b, Gz, cx)
	a = m.M
	GA = aot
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
	aou = m.Env.PyObject_SetItem(m, b, Gz, cx)
	a = m.M
	GA = aou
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
	aov = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[152])))
	aow = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[237])))
	aox = m.Env.PyDict_SetItem(m, bz, aov, aow)
	a = m.M
	if aox < GF {
		ZX = GF
		goto fv
	}
	GH = 0
	GI = m.G1
	aoy = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[140])))
	aoz = *(*int32)(unsafe.Add(a, uint32(GI)+uint32(_consts[201])))
	aoA = m.Env.PyDict_SetItem(m, bz, aoy, aoz)
	a = m.M
	if aoA < GH {
		ZX = GH
		goto fv
	}
	st = 0
	jP = m.G1
	aoB = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[241])))
	aoC = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[113])))
	aoD = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[1])))
	aoE = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[242])))
	cy = Fn7994(m, jP+848080, st, aoB, st, aoC, aoD, aoE)
	a = m.M
	if cy == 0 {
		y = bz
		z = b
		A = 759
		B = st
		goto d
	}
	aoF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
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
	aoG = *(*int32)(unsafe.Add(a, uint32(e)))
	aoH = m.G9
	aoI = m.G1
	GJ = *(*int32)(unsafe.Add(a, uint32(aoI)+uint32(_consts[243])))
	if aoG != aoH {
		goto mD
	}
	aoJ = m.Env.PyDict_SetItem(m, b, GJ, cy)
	a = m.M
	GK = aoJ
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
	aoK = m.Env.PyObject_SetItem(m, b, GJ, cy)
	a = m.M
	GK = aoK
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
	aoL = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[152])))
	aoM = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[237])))
	aoN = m.Env.PyDict_SetItem(m, bA, aoL, aoM)
	a = m.M
	if aoN < 0 {
		goto fw
	}
	GP = m.G1
	aoO = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[140])))
	aoP = *(*int32)(unsafe.Add(a, uint32(GP)+uint32(_consts[168])))
	aoQ = m.Env.PyDict_SetItem(m, bA, aoO, aoP)
	a = m.M
	if aoQ < 0 {
		goto fw
	}
	jR = m.G1
	GQ = 0
	aoR = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[244])))
	aoS = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[113])))
	aoT = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[1])))
	aoU = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[245])))
	cz = Fn7994(m, jR+848096, GQ, aoR, GQ, aoS, aoT, aoU)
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
	aoV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cz)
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
	aoW = *(*int32)(unsafe.Add(a, uint32(e)))
	aoX = m.G9
	aoY = m.G1
	GR = *(*int32)(unsafe.Add(a, uint32(aoY)+uint32(_consts[246])))
	if aoW != aoX {
		goto mG
	}
	aoZ = m.Env.PyDict_SetItem(m, b, GR, cz)
	a = m.M
	GS = aoZ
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
	ao0 = m.Env.PyObject_SetItem(m, b, GR, cz)
	a = m.M
	GS = ao0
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
	ao1 = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[152])))
	ao2 = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[247])))
	ao3 = m.Env.PyDict_SetItem(m, bB, ao1, ao2)
	a = m.M
	if ao3 < GX {
		ZW = GX
		goto fx
	}
	GZ = 0
	G4 = m.G1
	ao4 = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[140])))
	ao5 = *(*int32)(unsafe.Add(a, uint32(G4)+uint32(_consts[102])))
	ao6 = m.Env.PyDict_SetItem(m, bB, ao4, ao5)
	a = m.M
	if ao6 < GZ {
		ZW = GZ
		goto fx
	}
	sv = 0
	jU = m.G1
	ao7 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[248])))
	ao8 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[113])))
	ao9 = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[1])))
	apa = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[249])))
	cA = Fn7994(m, jU+848112, sv, ao7, sv, ao8, ao9, apa)
	a = m.M
	if cA == 0 {
		y = bB
		z = b
		A = 816
		B = sv
		goto d
	}
	apb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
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
	apc = *(*int32)(unsafe.Add(a, uint32(e)))
	apd = m.G9
	ape = m.G1
	Ha = *(*int32)(unsafe.Add(a, uint32(ape)+uint32(_consts[250])))
	if apc != apd {
		goto mJ
	}
	apf = m.Env.PyDict_SetItem(m, b, Ha, cA)
	a = m.M
	Hb = apf
mK:
	Hc = 0
	if Hc <= Hb {
		goto mL
	}
	aV = Hc
	aW = cA
	aX = 816
	goto t
mJ:
	apg = m.Env.PyObject_SetItem(m, b, Ha, cA)
	a = m.M
	Hb = apg
	goto mK
mL:
	Hd = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < Hd {
		goto gT
	}
	He = Hd + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = He
	if He != 0 {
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
	Hf = m.G1
	aph = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[152])))
	api = *(*int32)(unsafe.Add(a, uint32(Hf)+uint32(_consts[251])))
	apj = m.Env.PyDict_SetItem(m, bC, aph, api)
	a = m.M
	if apj < 0 {
		goto fy
	}
	Hg = m.G1
	apk = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[140])))
	apl = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[102])))
	apm = m.Env.PyDict_SetItem(m, bC, apk, apl)
	a = m.M
	if apm < 0 {
		goto fy
	}
	jW = m.G1
	Hh = 0
	apn = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[252])))
	apo = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[113])))
	app = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[1])))
	apq = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[253])))
	cB = Fn7994(m, jW+848128, Hh, apn, Hh, apo, app, apq)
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
	apr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cB)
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
	aps = *(*int32)(unsafe.Add(a, uint32(e)))
	apt = m.G9
	apu = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(apu)+uint32(_consts[254])))
	if aps != apt {
		goto mM
	}
	apv = m.Env.PyDict_SetItem(m, b, Hi, cB)
	a = m.M
	Hj = apv
mN:
	Hk = 0
	if Hk <= Hj {
		goto mO
	}
	C = 0
	D = cB
	E = b
	F = 836
	G = Hk
	goto e
mM:
	apw = m.Env.PyObject_SetItem(m, b, Hi, cB)
	a = m.M
	Hj = apw
	goto mN
mO:
	Hl = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < Hl {
		goto gU
	}
	Hm = Hl + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = Hm
	if Hm != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
gU:
	bD = m.Env.PyDict_New(m)
	a = m.M
	if bD == 0 {
		Hn = 0
		R = Hn
		S = Hn
		T = b
		U = 849
		goto h
	}
	Ho = 0
	Hp = m.G1
	apx = *(*int32)(unsafe.Add(a, uint32(Hp)+uint32(_consts[152])))
	apy = *(*int32)(unsafe.Add(a, uint32(Hp)+uint32(_consts[255])))
	apz = m.Env.PyDict_SetItem(m, bD, apx, apy)
	a = m.M
	if apz < Ho {
		ZV = Ho
		goto fz
	}
	Hq = 0
	Hr = m.G1
	apA = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[140])))
	apB = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[102])))
	apC = m.Env.PyDict_SetItem(m, bD, apA, apB)
	a = m.M
	if apC < Hq {
		ZV = Hq
		goto fz
	}
	sx = 0
	jZ = m.G1
	apD = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[256])))
	apE = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[113])))
	apF = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[1])))
	apG = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[257])))
	cC = Fn7994(m, jZ+848144, sx, apD, sx, apE, apF, apG)
	a = m.M
	if cC == 0 {
		y = bD
		z = b
		A = 849
		B = sx
		goto d
	}
	apH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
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
	apI = *(*int32)(unsafe.Add(a, uint32(e)))
	apJ = m.G9
	apK = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(apK)+uint32(_consts[258])))
	if apI != apJ {
		goto mP
	}
	apL = m.Env.PyDict_SetItem(m, b, Hs, cC)
	a = m.M
	Ht = apL
mQ:
	Hu = 0
	if Hu <= Ht {
		goto mR
	}
	aV = Hu
	aW = cC
	aX = 849
	goto t
mP:
	apM = m.Env.PyObject_SetItem(m, b, Hs, cC)
	a = m.M
	Ht = apM
	goto mQ
mR:
	Hv = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < Hv {
		goto gV
	}
	Hw = Hv + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = Hw
	if Hw != 0 {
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
	Hx = m.G1
	apN = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[152])))
	apO = *(*int32)(unsafe.Add(a, uint32(Hx)+uint32(_consts[259])))
	apP = m.Env.PyDict_SetItem(m, bE, apN, apO)
	a = m.M
	if apP < 0 {
		goto fA
	}
	Hy = m.G1
	apQ = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[140])))
	apR = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[102])))
	apS = m.Env.PyDict_SetItem(m, bE, apQ, apR)
	a = m.M
	if apS < 0 {
		goto fA
	}
	j1 = m.G1
	Hz = 0
	apT = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[260])))
	apU = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[113])))
	apV = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[1])))
	apW = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[261])))
	cD = Fn7994(m, j1+848160, Hz, apT, Hz, apU, apV, apW)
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
	apX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cD)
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
	apY = *(*int32)(unsafe.Add(a, uint32(e)))
	apZ = m.G9
	ap0 = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(ap0)+uint32(_consts[262])))
	if apY != apZ {
		goto mS
	}
	ap1 = m.Env.PyDict_SetItem(m, b, HA, cD)
	a = m.M
	HB = ap1
mT:
	HC = 0
	if HC <= HB {
		goto mU
	}
	C = 0
	D = cD
	E = b
	F = 860
	G = HC
	goto e
mS:
	ap2 = m.Env.PyObject_SetItem(m, b, HA, cD)
	a = m.M
	HB = ap2
	goto mT
mU:
	HD = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < HD {
		goto gW
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = HE
	if HE != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
gW:
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		HF = 0
		R = HF
		S = HF
		T = b
		U = 871
		goto h
	}
	HG = 0
	HH = m.G1
	ap3 = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[152])))
	ap4 = *(*int32)(unsafe.Add(a, uint32(HH)+uint32(_consts[263])))
	ap5 = m.Env.PyDict_SetItem(m, bF, ap3, ap4)
	a = m.M
	if ap5 < HG {
		ZU = HG
		goto fB
	}
	HI = 0
	HJ = m.G1
	ap6 = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[140])))
	ap7 = *(*int32)(unsafe.Add(a, uint32(HJ)+uint32(_consts[102])))
	ap8 = m.Env.PyDict_SetItem(m, bF, ap6, ap7)
	a = m.M
	if ap8 < HI {
		ZU = HI
		goto fB
	}
	sz = 0
	j4 = m.G1
	ap9 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[264])))
	aqa = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[113])))
	aqb = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[1])))
	aqc = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[265])))
	cE = Fn7994(m, j4+848176, sz, ap9, sz, aqa, aqb, aqc)
	a = m.M
	if cE == 0 {
		y = bF
		z = b
		A = 871
		B = sz
		goto d
	}
	aqd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cE)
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
	aqe = *(*int32)(unsafe.Add(a, uint32(e)))
	aqf = m.G9
	aqg = m.G1
	HK = *(*int32)(unsafe.Add(a, uint32(aqg)+uint32(_consts[266])))
	if aqe != aqf {
		goto mV
	}
	aqh = m.Env.PyDict_SetItem(m, b, HK, cE)
	a = m.M
	HL = aqh
mW:
	HM = 0
	if HM <= HL {
		goto mX
	}
	aV = HM
	aW = cE
	aX = 871
	goto t
mV:
	aqi = m.Env.PyObject_SetItem(m, b, HK, cE)
	a = m.M
	HL = aqi
	goto mW
mX:
	HN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < HN {
		goto gX
	}
	HO = HN + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = HO
	if HO != 0 {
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
	HP = m.G1
	aqj = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[152])))
	aqk = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[267])))
	aql = m.Env.PyDict_SetItem(m, bG, aqj, aqk)
	a = m.M
	if aql < 0 {
		goto fC
	}
	HQ = m.G1
	aqm = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[140])))
	aqn = *(*int32)(unsafe.Add(a, uint32(HQ)+uint32(_consts[102])))
	aqo = m.Env.PyDict_SetItem(m, bG, aqm, aqn)
	a = m.M
	if aqo < 0 {
		goto fC
	}
	j6 = m.G1
	HR = 0
	aqp = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[268])))
	aqq = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[113])))
	aqr = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	aqs = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[269])))
	cF = Fn7994(m, j6+848192, HR, aqp, HR, aqq, aqr, aqs)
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
	aqt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cF)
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
	aqu = *(*int32)(unsafe.Add(a, uint32(e)))
	aqv = m.G9
	aqw = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(aqw)+uint32(_consts[270])))
	if aqu != aqv {
		goto mY
	}
	aqx = m.Env.PyDict_SetItem(m, b, HS, cF)
	a = m.M
	HT = aqx
mZ:
	HU = 0
	if HU <= HT {
		goto m0
	}
	C = 0
	D = cF
	E = b
	F = 882
	G = HU
	goto e
mY:
	aqy = m.Env.PyObject_SetItem(m, b, HS, cF)
	a = m.M
	HT = aqy
	goto mZ
m0:
	HV = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < HV {
		goto gY
	}
	HW = HV + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = HW
	if HW != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
gY:
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		HX = 0
		R = HX
		S = HX
		T = b
		U = 899
		goto h
	}
	HY = 0
	HZ = m.G1
	aqz = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[271])))
	aqA = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[168])))
	aqB = m.Env.PyDict_SetItem(m, a3, aqz, aqA)
	a = m.M
	if aqB < HY {
		vl = HY
		goto aA
	}
	H0 = 0
	H1 = m.G1
	aqC = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[272])))
	aqD = *(*int32)(unsafe.Add(a, uint32(H1)+uint32(_consts[273])))
	aqE = m.Env.PyDict_SetItem(m, a3, aqC, aqD)
	a = m.M
	if aqE < H0 {
		vl = H0
		goto aA
	}
	H2 = 0
	H3 = m.G1
	aqF = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[140])))
	aqG = *(*int32)(unsafe.Add(a, uint32(H3)+uint32(_consts[102])))
	aqH = m.Env.PyDict_SetItem(m, a3, aqF, aqG)
	a = m.M
	if aqH < H2 {
		vl = H2
		goto aA
	}
	sB = 0
	j9 = m.G1
	aqI = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[274])))
	aqJ = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[113])))
	aqK = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[1])))
	aqL = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[275])))
	cG = Fn7994(m, j9+848208, sB, aqI, sB, aqJ, aqK, aqL)
	a = m.M
	if cG == 0 {
		y = a3
		z = b
		A = 899
		B = sB
		goto d
	}
	aqM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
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
	aqN = *(*int32)(unsafe.Add(a, uint32(e)))
	aqO = m.G9
	aqP = m.G1
	H4 = *(*int32)(unsafe.Add(a, uint32(aqP)+uint32(_consts[276])))
	if aqN != aqO {
		goto m1
	}
	aqQ = m.Env.PyDict_SetItem(m, b, H4, cG)
	a = m.M
	H5 = aqQ
m2:
	H6 = 0
	if H6 <= H5 {
		goto m3
	}
	aV = H6
	aW = cG
	aX = 899
	goto t
m1:
	aqR = m.Env.PyObject_SetItem(m, b, H4, cG)
	a = m.M
	H5 = aqR
	goto m2
m3:
	H7 = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < H7 {
		goto gZ
	}
	H8 = H7 + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = H8
	if H8 != 0 {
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
	H9 = m.G1
	aqS = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[152])))
	aqT = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[277])))
	aqU = m.Env.PyDict_SetItem(m, bH, aqS, aqT)
	a = m.M
	if aqU < 0 {
		goto fD
	}
	Ia = m.G1
	aqV = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[140])))
	aqW = *(*int32)(unsafe.Add(a, uint32(Ia)+uint32(_consts[102])))
	aqX = m.Env.PyDict_SetItem(m, bH, aqV, aqW)
	a = m.M
	if aqX < 0 {
		goto fD
	}
	kb = m.G1
	Ib = 0
	aqY = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[278])))
	aqZ = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[113])))
	aq0 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[1])))
	aq1 = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[279])))
	cH = Fn7994(m, kb+848224, Ib, aqY, Ib, aqZ, aq0, aq1)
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
	aq2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cH)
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
	aq3 = *(*int32)(unsafe.Add(a, uint32(e)))
	aq4 = m.G9
	aq5 = m.G1
	Ic = *(*int32)(unsafe.Add(a, uint32(aq5)+uint32(_consts[280])))
	if aq3 != aq4 {
		goto m4
	}
	aq6 = m.Env.PyDict_SetItem(m, b, Ic, cH)
	a = m.M
	Id = aq6
m5:
	Ie = 0
	if Ie <= Id {
		goto m6
	}
	C = 0
	D = cH
	E = b
	F = 907
	G = Ie
	goto e
m4:
	aq7 = m.Env.PyObject_SetItem(m, b, Ic, cH)
	a = m.M
	Id = aq7
	goto m5
m6:
	If = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < If {
		goto g0
	}
	Ig = If + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = Ig
	if Ig != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
g0:
	cI = m.Env.PyDict_New(m)
	a = m.M
	if cI == 0 {
		Ih = 0
		R = Ih
		S = Ih
		T = b
		U = 939
		goto h
	}
	Ii = 0
	Ij = m.G1
	aq8 = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[152])))
	aq9 = *(*int32)(unsafe.Add(a, uint32(Ij)+uint32(_consts[281])))
	ara = m.Env.PyDict_SetItem(m, cI, aq8, aq9)
	a = m.M
	if ara < Ii {
		vk = Ii
		goto aB
	}
	Ik = 0
	Il = m.G1
	arb = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[140])))
	arc = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[102])))
	ard = m.Env.PyDict_SetItem(m, cI, arb, arc)
	a = m.M
	if ard < Ik {
		vk = Ik
		goto aB
	}
	pS = 0
	ke = m.G1
	are = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[282])))
	arf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[113])))
	arg = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[1])))
	arh = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[283])))
	cJ = Fn7994(m, ke+848240, pS, are, pS, arf, arg, arh)
	a = m.M
	if cJ == pS {
		vk = pS
		goto aB
	}
	ari = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cJ)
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
	arj = *(*int32)(unsafe.Add(a, uint32(e)))
	ark = m.G9
	arl = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(arl)+uint32(_consts[284])))
	if arj != ark {
		goto m7
	}
	arm = m.Env.PyDict_SetItem(m, b, Im, cJ)
	a = m.M
	In = arm
m8:
	Io = 0
	if Io <= In {
		goto m9
	}
	qB = Io
	qC = cJ
	qD = 939
	goto U
m7:
	arn = m.Env.PyObject_SetItem(m, b, Im, cJ)
	a = m.M
	In = arn
	goto m8
m9:
	Ip = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < Ip {
		goto g1
	}
	Iq = Ip + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = Iq
	if Iq != 0 {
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
	Ir = m.G1
	aro = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[152])))
	arp = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[285])))
	arq = m.Env.PyDict_SetItem(m, bI, aro, arp)
	a = m.M
	if arq < 0 {
		goto fE
	}
	Is = m.G1
	arr = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[140])))
	ars = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[102])))
	art = m.Env.PyDict_SetItem(m, bI, arr, ars)
	a = m.M
	if art < 0 {
		goto fE
	}
	kg = m.G1
	It = 0
	aru = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[286])))
	arv = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[113])))
	arw = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[1])))
	arx = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[287])))
	cK = Fn7994(m, kg+848256, It, aru, It, arv, arw, arx)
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
	ary = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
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
	arz = *(*int32)(unsafe.Add(a, uint32(e)))
	arA = m.G9
	arB = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(arB)+uint32(_consts[288])))
	if arz != arA {
		goto na
	}
	arC = m.Env.PyDict_SetItem(m, b, Iu, cK)
	a = m.M
	Iv = arC
nb:
	Iw = 0
	if Iw <= Iv {
		goto nc
	}
	C = 0
	D = cK
	E = b
	F = 953
	G = Iw
	goto e
na:
	arD = m.Env.PyObject_SetItem(m, b, Iu, cK)
	a = m.M
	Iv = arD
	goto nb
nc:
	Ix = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < Ix {
		goto g2
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = Iy
	if Iy != 0 {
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
	Iz = 0
	IA = m.G1
	arE = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[152])))
	arF = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[289])))
	arG = m.Env.PyDict_SetItem(m, cL, arE, arF)
	a = m.M
	if arG < Iz {
		vj = Iz
		goto aC
	}
	IB = 0
	IC = m.G1
	arH = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[140])))
	arI = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[102])))
	arJ = m.Env.PyDict_SetItem(m, cL, arH, arI)
	a = m.M
	if arJ < IB {
		vj = IB
		goto aC
	}
	pT = 0
	kj = m.G1
	arK = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[290])))
	arL = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[113])))
	arM = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[1])))
	arN = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[291])))
	cM = Fn7994(m, kj+848272, pT, arK, pT, arL, arM, arN)
	a = m.M
	if cM == pT {
		vj = pT
		goto aC
	}
	arO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cM)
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
	arP = *(*int32)(unsafe.Add(a, uint32(e)))
	arQ = m.G9
	arR = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(arR)+uint32(_consts[292])))
	if arP != arQ {
		goto nd
	}
	arS = m.Env.PyDict_SetItem(m, b, ID, cM)
	a = m.M
	IE = arS
ne:
	IF = 0
	if IF <= IE {
		goto nf
	}
	qB = IF
	qC = cM
	qD = 966
	goto U
nd:
	arT = m.Env.PyObject_SetItem(m, b, ID, cM)
	a = m.M
	IE = arT
	goto ne
nf:
	IG = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < IG {
		goto g3
	}
	IH = IG + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = IH
	if IH != 0 {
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
	II = m.G1
	arU = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[152])))
	arV = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[293])))
	arW = m.Env.PyDict_SetItem(m, bJ, arU, arV)
	a = m.M
	if arW < 0 {
		goto fF
	}
	IJ = m.G1
	arX = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[140])))
	arY = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[102])))
	arZ = m.Env.PyDict_SetItem(m, bJ, arX, arY)
	a = m.M
	if arZ < 0 {
		goto fF
	}
	kl = m.G1
	IK = 0
	ar0 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[294])))
	ar1 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[113])))
	ar2 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[1])))
	ar3 = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[295])))
	cN = Fn7994(m, kl+848288, IK, ar0, IK, ar1, ar2, ar3)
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
	ar4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cN)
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
	ar5 = *(*int32)(unsafe.Add(a, uint32(e)))
	ar6 = m.G9
	ar7 = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(ar7)+uint32(_consts[296])))
	if ar5 != ar6 {
		goto ng
	}
	ar8 = m.Env.PyDict_SetItem(m, b, IL, cN)
	a = m.M
	IM = ar8
nh:
	IN = 0
	if IN <= IM {
		goto ni
	}
	C = 0
	D = cN
	E = b
	F = 1002
	G = IN
	goto e
ng:
	ar9 = m.Env.PyObject_SetItem(m, b, IL, cN)
	a = m.M
	IM = ar9
	goto nh
ni:
	IO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < IO {
		goto g4
	}
	IP = IO + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = IP
	if IP != 0 {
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
	IQ = 0
	IR = m.G1
	asa = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[152])))
	asb = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[297])))
	asc = m.Env.PyDict_SetItem(m, cO, asa, asb)
	a = m.M
	if asc < IQ {
		vi = IQ
		goto aD
	}
	IS = 0
	IT = m.G1
	asd = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[140])))
	ase = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[102])))
	asf = m.Env.PyDict_SetItem(m, cO, asd, ase)
	a = m.M
	if asf < IS {
		vi = IS
		goto aD
	}
	pU = 0
	ko = m.G1
	asg = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[298])))
	ash = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[113])))
	asi = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[1])))
	asj = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[299])))
	cP = Fn7994(m, ko+848304, pU, asg, pU, ash, asi, asj)
	a = m.M
	if cP == pU {
		vi = pU
		goto aD
	}
	ask = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cP)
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
	asl = *(*int32)(unsafe.Add(a, uint32(e)))
	asm = m.G9
	asn = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(asn)+uint32(_consts[300])))
	if asl != asm {
		goto nj
	}
	aso = m.Env.PyDict_SetItem(m, b, IU, cP)
	a = m.M
	IV = aso
nk:
	IW = 0
	if IW <= IV {
		goto nl
	}
	qB = IW
	qC = cP
	qD = 1015
	goto U
nj:
	asp = m.Env.PyObject_SetItem(m, b, IU, cP)
	a = m.M
	IV = asp
	goto nk
nl:
	IX = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < IX {
		goto g5
	}
	IY = IX + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = IY
	if IY != 0 {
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
	IZ = m.G1
	asq = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[152])))
	asr = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[301])))
	ass = m.Env.PyDict_SetItem(m, bK, asq, asr)
	a = m.M
	if ass < 0 {
		goto fG
	}
	I0 = m.G1
	ast = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[140])))
	asu = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[102])))
	asv = m.Env.PyDict_SetItem(m, bK, ast, asu)
	a = m.M
	if asv < 0 {
		goto fG
	}
	kq = m.G1
	I1 = 0
	asw = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[302])))
	asx = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[113])))
	asy = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[1])))
	asz = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[303])))
	cQ = Fn7994(m, kq+848320, I1, asw, I1, asx, asy, asz)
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
	asA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cQ)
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
	asB = *(*int32)(unsafe.Add(a, uint32(e)))
	asC = m.G9
	asD = m.G1
	I2 = *(*int32)(unsafe.Add(a, uint32(asD)+uint32(_consts[304])))
	if asB != asC {
		goto nm
	}
	asE = m.Env.PyDict_SetItem(m, b, I2, cQ)
	a = m.M
	I3 = asE
nn:
	I4 = 0
	if I4 <= I3 {
		goto no
	}
	C = 0
	D = cQ
	E = b
	F = 1029
	G = I4
	goto e
nm:
	asF = m.Env.PyObject_SetItem(m, b, I2, cQ)
	a = m.M
	I3 = asF
	goto nn
no:
	I5 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < I5 {
		goto g6
	}
	I6 = I5 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = I6
	if I6 != 0 {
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
	I7 = 0
	I8 = m.G1
	asG = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[152])))
	asH = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[305])))
	asI = m.Env.PyDict_SetItem(m, cR, asG, asH)
	a = m.M
	if asI < I7 {
		vh = I7
		goto aE
	}
	I9 = 0
	Ja = m.G1
	asJ = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[140])))
	asK = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[102])))
	asL = m.Env.PyDict_SetItem(m, cR, asJ, asK)
	a = m.M
	if asL < I9 {
		vh = I9
		goto aE
	}
	pV = 0
	kt = m.G1
	asM = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[306])))
	asN = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[113])))
	asO = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[1])))
	asP = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[307])))
	cS = Fn7994(m, kt+848336, pV, asM, pV, asN, asO, asP)
	a = m.M
	if cS == pV {
		vh = pV
		goto aE
	}
	asQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cS)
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
	asR = *(*int32)(unsafe.Add(a, uint32(e)))
	asS = m.G9
	asT = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(asT)+uint32(_consts[308])))
	if asR != asS {
		goto np
	}
	asU = m.Env.PyDict_SetItem(m, b, Jb, cS)
	a = m.M
	Jc = asU
nq:
	Jd = 0
	if Jd <= Jc {
		goto nr
	}
	qB = Jd
	qC = cS
	qD = 1042
	goto U
np:
	asV = m.Env.PyObject_SetItem(m, b, Jb, cS)
	a = m.M
	Jc = asV
	goto nq
nr:
	Je = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < Je {
		goto g7
	}
	Jf = Je + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = Jf
	if Jf != 0 {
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
	Jg = m.G1
	asW = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[152])))
	asX = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[309])))
	asY = m.Env.PyDict_SetItem(m, bL, asW, asX)
	a = m.M
	if asY < 0 {
		goto fH
	}
	Jh = m.G1
	asZ = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[140])))
	as0 = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[102])))
	as1 = m.Env.PyDict_SetItem(m, bL, asZ, as0)
	a = m.M
	if as1 < 0 {
		goto fH
	}
	kv = m.G1
	Ji = 0
	as2 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[310])))
	as3 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[113])))
	as4 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[1])))
	as5 = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[311])))
	cT = Fn7994(m, kv+848352, Ji, as2, Ji, as3, as4, as5)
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
	as6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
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
	as7 = *(*int32)(unsafe.Add(a, uint32(e)))
	as8 = m.G9
	as9 = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(as9)+uint32(_consts[312])))
	if as7 != as8 {
		goto ns
	}
	ata = m.Env.PyDict_SetItem(m, b, Jj, cT)
	a = m.M
	Jk = ata
nt:
	Jl = 0
	if Jl <= Jk {
		goto nu
	}
	C = 0
	D = cT
	E = b
	F = 1056
	G = Jl
	goto e
ns:
	atb = m.Env.PyObject_SetItem(m, b, Jj, cT)
	a = m.M
	Jk = atb
	goto nt
nu:
	Jm = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < Jm {
		goto g8
	}
	Jn = Jm + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = Jn
	if Jn != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
g8:
	sH = 1070
	atc = m.G1
	atd = *(*int32)(unsafe.Add(a, uint32(atc)+uint32(_consts[54])))
	h5 = Fn7987(m, atd)
	a = m.M
	if h5 == 0 {
		ab = sH
		goto k
	}
	sI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = sI
	ate = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ate
	Jo = m.G1
	atf = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = atf
	gx = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[314])))
	if gx == 0 {
		R = sI
		S = h5
		T = b
		U = sH
		goto h
	}
	Jp = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < Jp {
		goto nv
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = Jp + 1
nv:
	gy = m.Env.PyObject_Vectorcall(m, h5, c+52, int32(-2147483647), gx)
	a = m.M
	Jq = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < Jq {
		goto g9
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = Jr
	if Jr != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
g9:
	Js = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < Js {
		goto ha
	}
	Jt = Js + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = Jt
	if Jt != 0 {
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
	ZR = 0
	f = d
	g = c
	h = fX
	i = fY
	j = fZ
	k = ZR
	l = f0
	n = ZR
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
	Ju = 0
	Jv = m.G1
	ati = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[152])))
	atj = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[315])))
	atk = m.Env.PyDict_SetItem(m, cU, ati, atj)
	a = m.M
	if atk < Ju {
		vf = Ju
		goto bi
	}
	Jw = 0
	Jx = m.G1
	atl = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[140])))
	atm = *(*int32)(unsafe.Add(a, uint32(Jx)+uint32(_consts[102])))
	atn = m.Env.PyDict_SetItem(m, cU, atl, atm)
	a = m.M
	if atn < Jw {
		vf = Jw
		goto bi
	}
	pW = 0
	ky = m.G1
	ato = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[316])))
	atp = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[113])))
	atq = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[1])))
	atr = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[317])))
	gC = Fn7994(m, ky+848368, pW, ato, pW, atp, atq, atr)
	a = m.M
	if gC == pW {
		vf = pW
		goto bi
	}
	ats = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gC)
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
	kA = Fn7993(m, h6, c+52, -2147483647)
	a = m.M
	Jy = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < Jy {
		goto hb
	}
	Jz = Jy + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = Jz
	if Jz != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
hb:
	JA = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < JA {
		goto hc
	}
	JB = JA + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = JB
	if JB != 0 {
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
	gD = Fn7993(m, gy, c+52, -2147483647)
	a = m.M
	JC = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < JC {
		goto hd
	}
	JD = JC + -1
	*(*int32)(unsafe.Add(a, uint32(kA))) = JD
	if JD != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, kA)
	a = m.M
hd:
	JE = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < JE {
		goto he
	}
	JF = JE + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = JF
	if JF != 0 {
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
	ZO = vf
	ZP = cU
	ZQ = 0
	goto k5
nw:
	att = *(*int32)(unsafe.Add(a, uint32(e)))
	atu = m.G9
	atv = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(atv)+uint32(_consts[318])))
	if att != atu {
		goto nx
	}
	atw = m.Env.PyDict_SetItem(m, b, JG, gD)
	a = m.M
	JH = atw
ny:
	JI = 0
	if JI <= JH {
		goto nz
	}
	C = 0
	D = gD
	E = b
	F = 1070
	G = JI
	goto e
nx:
	atx = m.Env.PyObject_SetItem(m, b, JG, gD)
	a = m.M
	JH = atx
	goto ny
nz:
	JJ = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < JJ {
		goto hf
	}
	JK = JJ + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = JK
	if JK != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
hf:
	sK = 1081
	aty = m.G1
	atz = *(*int32)(unsafe.Add(a, uint32(aty)+uint32(_consts[54])))
	h7 = Fn7987(m, atz)
	a = m.M
	if h7 == 0 {
		ab = sK
		goto k
	}
	sL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = sL
	atA = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = atA
	JL = m.G1
	atB = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = atB
	gE = *(*int32)(unsafe.Add(a, uint32(JL)+uint32(_consts[314])))
	if gE == sL {
		JR = h7
		goto nA
	}
	JM = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < JM {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(gE))) = JM + 1
nB:
	fB = m.Env.PyObject_Vectorcall(m, h7, c+52, int32(-2147483647), gE)
	a = m.M
	JN = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < JN {
		goto hg
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = JO
	if JO != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
hg:
	JP = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < JP {
		goto hh
	}
	JQ = JP + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = JQ
	if JQ != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
hh:
	if fB != 0 {
		goto nC
	}
	JR = 0
nA:
	JS = 0
	vw = sL
	vx = b
	vy = JS
	vz = JS
	vA = 1081
	vB = JR
	goto kJ
nC:
	atC = m.G1
	atD = *(*int32)(unsafe.Add(a, uint32(atC)+uint32(_consts[55])))
	h8 = Fn7987(m, atD)
	a = m.M
	if h8 == 0 {
		JT = 0
		r = JT
		s = fB
		t = JT
		u = b
		v = 1082
		goto b
	}
	cV = m.Env.PyDict_New(m)
	a = m.M
	if cV != 0 {
		goto nD
	}
	JU = 0
	ZL = JU
	ZM = JU
nE:
	ZN = 0
	f = d
	g = c
	h = ZL
	i = fB
	j = ZM
	k = ZN
	l = b
	n = h8
	o = ZN
	p = sK
	goto a
nD:
	JV = m.G1
	atE = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[152])))
	atF = *(*int32)(unsafe.Add(a, uint32(JV)+uint32(_consts[315])))
	atG = m.Env.PyDict_SetItem(m, cV, atE, atF)
	a = m.M
	if atG < 0 {
		goto bk
	}
	JW = m.G1
	atH = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[140])))
	atI = *(*int32)(unsafe.Add(a, uint32(JW)+uint32(_consts[102])))
	atJ = m.Env.PyDict_SetItem(m, cV, atH, atI)
	a = m.M
	if atJ < 0 {
		goto bk
	}
	kB = m.G1
	sM = 0
	atK = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[320])))
	atL = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[113])))
	atM = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[1])))
	atN = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[321])))
	gF = Fn7994(m, kB+848384, sM, atK, sM, atL, atM, atN)
	a = m.M
	if gF == sM {
		goto bk
	}
	atO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gF)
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
	kD = Fn7993(m, h8, c+52, -2147483647)
	a = m.M
	JX = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < JX {
		goto hi
	}
	JY = JX + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = JY
	if JY != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
hi:
	JZ = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < JZ {
		goto hj
	}
	J0 = JZ + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = J0
	if J0 != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
hj:
	if kD != 0 {
		goto nF
	}
	J1 = 0
	r = J1
	s = fB
	t = J1
	u = b
	v = 1082
	goto b
bk:
	ZL = 0
	ZM = cV
	goto nE
nF:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kD
	gG = Fn7993(m, fB, c+52, -2147483647)
	a = m.M
	J2 = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < J2 {
		goto hk
	}
	J3 = J2 + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = J3
	if J3 != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
hk:
	J4 = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < J4 {
		goto hl
	}
	J5 = J4 + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = J5
	if J5 != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
hl:
	if gG == 0 {
		ab = sK
		goto k
	}
	atP = *(*int32)(unsafe.Add(a, uint32(e)))
	atQ = m.G9
	atR = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(atR)+uint32(_consts[322])))
	if atP != atQ {
		goto nG
	}
	atS = m.Env.PyDict_SetItem(m, b, J6, gG)
	a = m.M
	J7 = atS
nH:
	J8 = 0
	if J8 <= J7 {
		goto nI
	}
	C = 0
	D = gG
	E = b
	F = 1081
	G = J8
	goto e
nG:
	atT = m.Env.PyObject_SetItem(m, b, J6, gG)
	a = m.M
	J7 = atT
	goto nH
nI:
	J9 = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < J9 {
		goto hm
	}
	Ka = J9 + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = Ka
	if Ka != 0 {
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
	Kb = 0
	Kc = m.G1
	atU = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[152])))
	atV = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[315])))
	atW = m.Env.PyDict_SetItem(m, cW, atU, atV)
	a = m.M
	if atW < Kb {
		ve = Kb
		goto bm
	}
	Kd = 0
	Ke = m.G1
	atX = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[140])))
	atY = *(*int32)(unsafe.Add(a, uint32(Ke)+uint32(_consts[102])))
	atZ = m.Env.PyDict_SetItem(m, cW, atX, atY)
	a = m.M
	if atZ < Kd {
		ve = Kd
		goto bm
	}
	pX = 0
	kE = m.G1
	at0 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[323])))
	at1 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[113])))
	at2 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[1])))
	at3 = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[324])))
	cX = Fn7994(m, kE+848400, pX, at0, pX, at1, at2, at3)
	a = m.M
	if cX == pX {
		ve = pX
		goto bm
	}
	at4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cX)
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
	at5 = *(*int32)(unsafe.Add(a, uint32(e)))
	at6 = m.G9
	at7 = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(at7)+uint32(_consts[325])))
	if at5 != at6 {
		goto nJ
	}
	at8 = m.Env.PyDict_SetItem(m, b, Kf, cX)
	a = m.M
	Kg = at8
nK:
	Kh = 0
	if Kh <= Kg {
		goto nL
	}
	r = 0
	s = cX
	t = Kh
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
	at9 = m.Env.PyObject_SetItem(m, b, Kf, cX)
	a = m.M
	Kg = at9
	goto nK
nL:
	Ki = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < Ki {
		goto hn
	}
	Kj = Ki + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = Kj
	if Kj != 0 {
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
	Kk = m.G1
	aua = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[152])))
	aub = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[326])))
	auc = m.Env.PyDict_SetItem(m, bM, aua, aub)
	a = m.M
	if auc < 0 {
		goto ho
	}
	Kl = m.G1
	aud = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[140])))
	aue = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[102])))
	auf = m.Env.PyDict_SetItem(m, bM, aud, aue)
	a = m.M
	if auf < 0 {
		goto ho
	}
	kG = m.G1
	Km = 0
	aug = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[327])))
	auh = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[113])))
	aui = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[1])))
	auj = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[328])))
	cY = Fn7994(m, kG+848416, Km, aug, Km, auh, aui, auj)
	a = m.M
	if cY != 0 {
		goto nM
	}
	Kn = 0
	r = Kn
	s = bM
	t = Kn
	u = b
	v = sN
	goto b
ho:
	ZK = 0
	r = ZK
	s = bM
	t = ZK
	u = b
	v = sN
	goto b
nM:
	auk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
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
	aul = *(*int32)(unsafe.Add(a, uint32(e)))
	aum = m.G9
	aun = m.G1
	Ko = *(*int32)(unsafe.Add(a, uint32(aun)+uint32(_consts[329])))
	if aul != aum {
		goto nN
	}
	auo = m.Env.PyDict_SetItem(m, b, Ko, cY)
	a = m.M
	Kp = auo
nO:
	Kq = 0
	if Kq <= Kp {
		goto nP
	}
	C = 0
	D = cY
	E = b
	F = 1127
	G = Kq
	goto e
nN:
	aup = m.Env.PyObject_SetItem(m, b, Ko, cY)
	a = m.M
	Kp = aup
	goto nO
nP:
	Kr = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < Kr {
		goto hp
	}
	Ks = Kr + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = Ks
	if Ks != 0 {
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
	Kt = 0
	Ku = m.G1
	auq = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[152])))
	aur = *(*int32)(unsafe.Add(a, uint32(Ku)+uint32(_consts[330])))
	aus = m.Env.PyDict_SetItem(m, cZ, auq, aur)
	a = m.M
	if aus < Kt {
		vd = Kt
		goto bp
	}
	Kv = 0
	Kw = m.G1
	aut = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[140])))
	auu = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[102])))
	auv = m.Env.PyDict_SetItem(m, cZ, aut, auu)
	a = m.M
	if auv < Kv {
		vd = Kv
		goto bp
	}
	pY = 0
	kI = m.G1
	auw = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[331])))
	aux = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[113])))
	auy = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[1])))
	auz = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[332])))
	c0 = Fn7994(m, kI+848432, pY, auw, pY, aux, auy, auz)
	a = m.M
	if c0 == pY {
		vd = pY
		goto bp
	}
	auA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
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
	auB = *(*int32)(unsafe.Add(a, uint32(e)))
	auC = m.G9
	auD = m.G1
	Kx = *(*int32)(unsafe.Add(a, uint32(auD)+uint32(_consts[333])))
	if auB != auC {
		goto nQ
	}
	auE = m.Env.PyDict_SetItem(m, b, Kx, c0)
	a = m.M
	Ky = auE
nR:
	Kz = 0
	if Kz <= Ky {
		goto nS
	}
	r = 0
	s = c0
	t = Kz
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
	auF = m.Env.PyObject_SetItem(m, b, Kx, c0)
	a = m.M
	Ky = auF
	goto nR
nS:
	KA = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < KA {
		goto hq
	}
	KB = KA + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = KB
	if KB != 0 {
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
	KC = m.G1
	auG = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[152])))
	auH = *(*int32)(unsafe.Add(a, uint32(KC)+uint32(_consts[334])))
	auI = m.Env.PyDict_SetItem(m, bN, auG, auH)
	a = m.M
	if auI < 0 {
		goto hr
	}
	KD = m.G1
	auJ = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[140])))
	auK = *(*int32)(unsafe.Add(a, uint32(KD)+uint32(_consts[102])))
	auL = m.Env.PyDict_SetItem(m, bN, auJ, auK)
	a = m.M
	if auL < 0 {
		goto hr
	}
	kK = m.G1
	KE = 0
	auM = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[335])))
	auN = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[113])))
	auO = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[1])))
	auP = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[336])))
	c1 = Fn7994(m, kK+848448, KE, auM, KE, auN, auO, auP)
	a = m.M
	if c1 != 0 {
		goto nT
	}
	KF = 0
	r = KF
	s = bN
	t = KF
	u = b
	v = sO
	goto b
hr:
	ZJ = 0
	r = ZJ
	s = bN
	t = ZJ
	u = b
	v = sO
	goto b
nT:
	auQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c1)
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
	auR = *(*int32)(unsafe.Add(a, uint32(e)))
	auS = m.G9
	auT = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(auT)+uint32(_consts[337])))
	if auR != auS {
		goto nU
	}
	auU = m.Env.PyDict_SetItem(m, b, KG, c1)
	a = m.M
	KH = auU
nV:
	KI = 0
	if KI <= KH {
		goto nW
	}
	C = 0
	D = c1
	E = b
	F = 1149
	G = KI
	goto e
nU:
	auV = m.Env.PyObject_SetItem(m, b, KG, c1)
	a = m.M
	KH = auV
	goto nV
nW:
	KJ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < KJ {
		goto hs
	}
	KK = KJ + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = KK
	if KK != 0 {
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
	KL = 0
	KM = m.G1
	auW = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[152])))
	auX = *(*int32)(unsafe.Add(a, uint32(KM)+uint32(_consts[338])))
	auY = m.Env.PyDict_SetItem(m, c2, auW, auX)
	a = m.M
	if auY < KL {
		vc = KL
		goto bs
	}
	KN = 0
	KO = m.G1
	auZ = *(*int32)(unsafe.Add(a, uint32(KO)+uint32(_consts[140])))
	au0 = *(*int32)(unsafe.Add(a, uint32(KO)+uint32(_consts[102])))
	au1 = m.Env.PyDict_SetItem(m, c2, auZ, au0)
	a = m.M
	if au1 < KN {
		vc = KN
		goto bs
	}
	pZ = 0
	kM = m.G1
	au2 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[339])))
	au3 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[113])))
	au4 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[1])))
	au5 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[340])))
	c3 = Fn7994(m, kM+848464, pZ, au2, pZ, au3, au4, au5)
	a = m.M
	if c3 == pZ {
		vc = pZ
		goto bs
	}
	au6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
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
	au7 = *(*int32)(unsafe.Add(a, uint32(e)))
	au8 = m.G9
	au9 = m.G1
	KP = *(*int32)(unsafe.Add(a, uint32(au9)+uint32(_consts[341])))
	if au7 != au8 {
		goto nX
	}
	ava = m.Env.PyDict_SetItem(m, b, KP, c3)
	a = m.M
	KQ = ava
nY:
	KR = 0
	if KR <= KQ {
		goto nZ
	}
	r = 0
	s = c3
	t = KR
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
	avb = m.Env.PyObject_SetItem(m, b, KP, c3)
	a = m.M
	KQ = avb
	goto nY
nZ:
	KS = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < KS {
		goto ht
	}
	KT = KS + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = KT
	if KT != 0 {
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
	KU = m.G1
	avc = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[152])))
	avd = *(*int32)(unsafe.Add(a, uint32(KU)+uint32(_consts[342])))
	ave = m.Env.PyDict_SetItem(m, bO, avc, avd)
	a = m.M
	if ave < 0 {
		goto hu
	}
	KV = m.G1
	avf = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[140])))
	avg = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[102])))
	avh = m.Env.PyDict_SetItem(m, bO, avf, avg)
	a = m.M
	if avh < 0 {
		goto hu
	}
	kO = m.G1
	KW = 0
	avi = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[343])))
	avj = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[113])))
	avk = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[1])))
	avl = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[344])))
	c4 = Fn7994(m, kO+848480, KW, avi, KW, avj, avk, avl)
	a = m.M
	if c4 != 0 {
		goto n0
	}
	KX = 0
	r = KX
	s = bO
	t = KX
	u = b
	v = sP
	goto b
hu:
	ZI = 0
	r = ZI
	s = bO
	t = ZI
	u = b
	v = sP
	goto b
n0:
	avm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c4)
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
	avn = *(*int32)(unsafe.Add(a, uint32(e)))
	avo = m.G9
	avp = m.G1
	KY = *(*int32)(unsafe.Add(a, uint32(avp)+uint32(_consts[345])))
	if avn != avo {
		goto n1
	}
	avq = m.Env.PyDict_SetItem(m, b, KY, c4)
	a = m.M
	KZ = avq
n2:
	K0 = 0
	if K0 <= KZ {
		goto n3
	}
	C = 0
	D = c4
	E = b
	F = 1169
	G = K0
	goto e
n1:
	avr = m.Env.PyObject_SetItem(m, b, KY, c4)
	a = m.M
	KZ = avr
	goto n2
n3:
	K1 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < K1 {
		goto hv
	}
	K2 = K1 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = K2
	if K2 != 0 {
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
	K3 = 0
	K4 = m.G1
	avs = *(*int32)(unsafe.Add(a, uint32(K4)+uint32(_consts[152])))
	avt = *(*int32)(unsafe.Add(a, uint32(K4)+uint32(_consts[346])))
	avu = m.Env.PyDict_SetItem(m, c5, avs, avt)
	a = m.M
	if avu < K3 {
		vb = K3
		goto bv
	}
	K5 = 0
	K6 = m.G1
	avv = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[140])))
	avw = *(*int32)(unsafe.Add(a, uint32(K6)+uint32(_consts[102])))
	avx = m.Env.PyDict_SetItem(m, c5, avv, avw)
	a = m.M
	if avx < K5 {
		vb = K5
		goto bv
	}
	p0 = 0
	kQ = m.G1
	avy = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[347])))
	avz = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[113])))
	avA = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[1])))
	avB = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[348])))
	c6 = Fn7994(m, kQ+848496, p0, avy, p0, avz, avA, avB)
	a = m.M
	if c6 == p0 {
		vb = p0
		goto bv
	}
	avC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c6)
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
	avD = *(*int32)(unsafe.Add(a, uint32(e)))
	avE = m.G9
	avF = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(avF)+uint32(_consts[349])))
	if avD != avE {
		goto n4
	}
	avG = m.Env.PyDict_SetItem(m, b, K7, c6)
	a = m.M
	K8 = avG
n5:
	K9 = 0
	if K9 <= K8 {
		goto n6
	}
	r = 0
	s = c6
	t = K9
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
	avH = m.Env.PyObject_SetItem(m, b, K7, c6)
	a = m.M
	K8 = avH
	goto n5
n6:
	La = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < La {
		goto hw
	}
	Lb = La + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = Lb
	if Lb != 0 {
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
	Lc = m.G1
	avI = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[152])))
	avJ = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[350])))
	avK = m.Env.PyDict_SetItem(m, bP, avI, avJ)
	a = m.M
	if avK < 0 {
		goto hx
	}
	Ld = m.G1
	avL = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[140])))
	avM = *(*int32)(unsafe.Add(a, uint32(Ld)+uint32(_consts[102])))
	avN = m.Env.PyDict_SetItem(m, bP, avL, avM)
	a = m.M
	if avN < 0 {
		goto hx
	}
	kS = m.G1
	Le = 0
	avO = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[351])))
	avP = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[113])))
	avQ = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[1])))
	avR = *(*int32)(unsafe.Add(a, uint32(kS)+uint32(_consts[352])))
	c7 = Fn7994(m, kS+848512, Le, avO, Le, avP, avQ, avR)
	a = m.M
	if c7 != 0 {
		goto n7
	}
	Lf = 0
	r = Lf
	s = bP
	t = Lf
	u = b
	v = sQ
	goto b
hx:
	ZH = 0
	r = ZH
	s = bP
	t = ZH
	u = b
	v = sQ
	goto b
n7:
	avS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c7)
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
	avT = *(*int32)(unsafe.Add(a, uint32(e)))
	avU = m.G9
	avV = m.G1
	Lg = *(*int32)(unsafe.Add(a, uint32(avV)+uint32(_consts[353])))
	if avT != avU {
		goto n8
	}
	avW = m.Env.PyDict_SetItem(m, b, Lg, c7)
	a = m.M
	Lh = avW
n9:
	Li = 0
	if Li <= Lh {
		goto oa
	}
	C = 0
	D = c7
	E = b
	F = 1191
	G = Li
	goto e
n8:
	avX = m.Env.PyObject_SetItem(m, b, Lg, c7)
	a = m.M
	Lh = avX
	goto n9
oa:
	Lj = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Lj {
		goto hy
	}
	Lk = Lj + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = Lk
	if Lk != 0 {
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
	Ll = 0
	Lm = m.G1
	avY = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[152])))
	avZ = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[354])))
	av0 = m.Env.PyDict_SetItem(m, c8, avY, avZ)
	a = m.M
	if av0 < Ll {
		va = Ll
		goto by
	}
	Ln = 0
	Lo = m.G1
	av1 = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[140])))
	av2 = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[102])))
	av3 = m.Env.PyDict_SetItem(m, c8, av1, av2)
	a = m.M
	if av3 < Ln {
		va = Ln
		goto by
	}
	p1 = 0
	kU = m.G1
	av4 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[355])))
	av5 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[113])))
	av6 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[1])))
	av7 = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[356])))
	c9 = Fn7994(m, kU+848528, p1, av4, p1, av5, av6, av7)
	a = m.M
	if c9 == p1 {
		va = p1
		goto by
	}
	av8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c9)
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
	av9 = *(*int32)(unsafe.Add(a, uint32(e)))
	awa = m.G9
	awb = m.G1
	Lp = *(*int32)(unsafe.Add(a, uint32(awb)+uint32(_consts[357])))
	if av9 != awa {
		goto ob
	}
	awc = m.Env.PyDict_SetItem(m, b, Lp, c9)
	a = m.M
	Lq = awc
oc:
	Lr = 0
	if Lr <= Lq {
		goto od
	}
	r = 0
	s = c9
	t = Lr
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
	awd = m.Env.PyObject_SetItem(m, b, Lp, c9)
	a = m.M
	Lq = awd
	goto oc
od:
	Ls = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < Ls {
		goto hz
	}
	Lt = Ls + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = Lt
	if Lt != 0 {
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
	Lu = m.G1
	awe = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[152])))
	awf = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[358])))
	awg = m.Env.PyDict_SetItem(m, bQ, awe, awf)
	a = m.M
	if awg < 0 {
		goto hA
	}
	Lv = m.G1
	awh = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[140])))
	awi = *(*int32)(unsafe.Add(a, uint32(Lv)+uint32(_consts[102])))
	awj = m.Env.PyDict_SetItem(m, bQ, awh, awi)
	a = m.M
	if awj < 0 {
		goto hA
	}
	kW = m.G1
	Lw = 0
	awk = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[359])))
	awl = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[113])))
	awm = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[1])))
	awn = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[360])))
	da = Fn7994(m, kW+848544, Lw, awk, Lw, awl, awm, awn)
	a = m.M
	if da != 0 {
		goto oe
	}
	Lx = 0
	r = Lx
	s = bQ
	t = Lx
	u = b
	v = sR
	goto b
hA:
	ZG = 0
	r = ZG
	s = bQ
	t = ZG
	u = b
	v = sR
	goto b
oe:
	awo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, da)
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
	awp = *(*int32)(unsafe.Add(a, uint32(e)))
	awq = m.G9
	awr = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(awr)+uint32(_consts[361])))
	if awp != awq {
		goto of
	}
	aws = m.Env.PyDict_SetItem(m, b, Ly, da)
	a = m.M
	Lz = aws
og:
	LA = 0
	if LA <= Lz {
		goto oh
	}
	C = 0
	D = da
	E = b
	F = 1213
	G = LA
	goto e
of:
	awt = m.Env.PyObject_SetItem(m, b, Ly, da)
	a = m.M
	Lz = awt
	goto og
oh:
	LB = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < LB {
		goto hB
	}
	LC = LB + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = LC
	if LC != 0 {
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
	LD = 0
	LE = m.G1
	awu = *(*int32)(unsafe.Add(a, uint32(LE)+uint32(_consts[152])))
	awv = *(*int32)(unsafe.Add(a, uint32(LE)+uint32(_consts[362])))
	aww = m.Env.PyDict_SetItem(m, db, awu, awv)
	a = m.M
	if aww < LD {
		u9 = LD
		goto bB
	}
	LF = 0
	LG = m.G1
	awx = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[140])))
	awy = *(*int32)(unsafe.Add(a, uint32(LG)+uint32(_consts[102])))
	awz = m.Env.PyDict_SetItem(m, db, awx, awy)
	a = m.M
	if awz < LF {
		u9 = LF
		goto bB
	}
	p2 = 0
	kY = m.G1
	awA = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[363])))
	awB = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[113])))
	awC = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[1])))
	awD = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[364])))
	dc = Fn7994(m, kY+848560, p2, awA, p2, awB, awC, awD)
	a = m.M
	if dc == p2 {
		u9 = p2
		goto bB
	}
	awE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dc)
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
	awF = *(*int32)(unsafe.Add(a, uint32(e)))
	awG = m.G9
	awH = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(awH)+uint32(_consts[365])))
	if awF != awG {
		goto oi
	}
	awI = m.Env.PyDict_SetItem(m, b, LH, dc)
	a = m.M
	LI = awI
oj:
	LJ = 0
	if LJ <= LI {
		goto ok
	}
	r = 0
	s = dc
	t = LJ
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
	awJ = m.Env.PyObject_SetItem(m, b, LH, dc)
	a = m.M
	LI = awJ
	goto oj
ok:
	LK = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < LK {
		goto hC
	}
	LL = LK + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = LL
	if LL != 0 {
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
	LM = m.G1
	awK = *(*int32)(unsafe.Add(a, uint32(LM)+uint32(_consts[152])))
	awL = *(*int32)(unsafe.Add(a, uint32(LM)+uint32(_consts[366])))
	awM = m.Env.PyDict_SetItem(m, bR, awK, awL)
	a = m.M
	if awM < 0 {
		goto hD
	}
	LN = m.G1
	awN = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[140])))
	awO = *(*int32)(unsafe.Add(a, uint32(LN)+uint32(_consts[102])))
	awP = m.Env.PyDict_SetItem(m, bR, awN, awO)
	a = m.M
	if awP < 0 {
		goto hD
	}
	k0 = m.G1
	LO = 0
	awQ = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[367])))
	awR = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[113])))
	awS = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[1])))
	awT = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[368])))
	dd = Fn7994(m, k0+848576, LO, awQ, LO, awR, awS, awT)
	a = m.M
	if dd != 0 {
		goto ol
	}
	LP = 0
	r = LP
	s = bR
	t = LP
	u = b
	v = sS
	goto b
hD:
	ZF = 0
	r = ZF
	s = bR
	t = ZF
	u = b
	v = sS
	goto b
ol:
	awU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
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
	awV = *(*int32)(unsafe.Add(a, uint32(e)))
	awW = m.G9
	awX = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(awX)+uint32(_consts[369])))
	if awV != awW {
		goto om
	}
	awY = m.Env.PyDict_SetItem(m, b, LQ, dd)
	a = m.M
	LR = awY
on:
	LS = 0
	if LS <= LR {
		goto oo
	}
	C = 0
	D = dd
	E = b
	F = 1273
	G = LS
	goto e
om:
	awZ = m.Env.PyObject_SetItem(m, b, LQ, dd)
	a = m.M
	LR = awZ
	goto on
oo:
	LT = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < LT {
		goto hE
	}
	LU = LT + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = LU
	if LU != 0 {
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
	LV = 0
	LW = m.G1
	aw0 = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[152])))
	aw1 = *(*int32)(unsafe.Add(a, uint32(LW)+uint32(_consts[370])))
	aw2 = m.Env.PyDict_SetItem(m, de, aw0, aw1)
	a = m.M
	if aw2 < LV {
		u8 = LV
		goto bE
	}
	LX = 0
	LY = m.G1
	aw3 = *(*int32)(unsafe.Add(a, uint32(LY)+uint32(_consts[140])))
	aw4 = *(*int32)(unsafe.Add(a, uint32(LY)+uint32(_consts[102])))
	aw5 = m.Env.PyDict_SetItem(m, de, aw3, aw4)
	a = m.M
	if aw5 < LX {
		u8 = LX
		goto bE
	}
	p3 = 0
	k2 = m.G1
	aw6 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[371])))
	aw7 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[113])))
	aw8 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[1])))
	aw9 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[372])))
	df = Fn7994(m, k2+848592, p3, aw6, p3, aw7, aw8, aw9)
	a = m.M
	if df == p3 {
		u8 = p3
		goto bE
	}
	axa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, df)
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
	axb = *(*int32)(unsafe.Add(a, uint32(e)))
	axc = m.G9
	axd = m.G1
	LZ = *(*int32)(unsafe.Add(a, uint32(axd)+uint32(_consts[373])))
	if axb != axc {
		goto op
	}
	axe = m.Env.PyDict_SetItem(m, b, LZ, df)
	a = m.M
	L0 = axe
oq:
	L3 = 0
	if L3 <= L0 {
		goto or
	}
	r = 0
	s = df
	t = L3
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
	axf = m.Env.PyObject_SetItem(m, b, LZ, df)
	a = m.M
	L0 = axf
	goto oq
or:
	L5 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < L5 {
		goto hF
	}
	L7 = L5 + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = L7
	if L7 != 0 {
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
	Ma = m.G1
	axg = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[152])))
	axh = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[374])))
	axi = m.Env.PyDict_SetItem(m, bS, axg, axh)
	a = m.M
	if axi < 0 {
		goto hG
	}
	Mb = m.G1
	axj = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[140])))
	axk = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[102])))
	axl = m.Env.PyDict_SetItem(m, bS, axj, axk)
	a = m.M
	if axl < 0 {
		goto hG
	}
	k4 = m.G1
	Mc = 0
	axm = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[375])))
	axn = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[113])))
	axo = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[1])))
	axp = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[376])))
	dg = Fn7994(m, k4+848608, Mc, axm, Mc, axn, axo, axp)
	a = m.M
	if dg != 0 {
		goto os
	}
	Md = 0
	r = Md
	s = bS
	t = Md
	u = b
	v = sT
	goto b
hG:
	ZE = 0
	r = ZE
	s = bS
	t = ZE
	u = b
	v = sT
	goto b
os:
	axq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dg)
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
	axr = *(*int32)(unsafe.Add(a, uint32(e)))
	axs = m.G9
	axt = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(axt)+uint32(_consts[377])))
	if axr != axs {
		goto ot
	}
	axu = m.Env.PyDict_SetItem(m, b, Me, dg)
	a = m.M
	Mf = axu
ou:
	Mg = 0
	if Mg <= Mf {
		goto ov
	}
	C = 0
	D = dg
	E = b
	F = 1300
	G = Mg
	goto e
ot:
	axv = m.Env.PyObject_SetItem(m, b, Me, dg)
	a = m.M
	Mf = axv
	goto ou
ov:
	Mh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < Mh {
		goto hH
	}
	Mi = Mh + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = Mi
	if Mi != 0 {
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
	Mj = 0
	Mk = m.G1
	axw = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[152])))
	axx = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[378])))
	axy = m.Env.PyDict_SetItem(m, dh, axw, axx)
	a = m.M
	if axy < Mj {
		u7 = Mj
		goto bH
	}
	Ml = 0
	Mm = m.G1
	axz = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[140])))
	axA = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[102])))
	axB = m.Env.PyDict_SetItem(m, dh, axz, axA)
	a = m.M
	if axB < Ml {
		u7 = Ml
		goto bH
	}
	p4 = 0
	k6 = m.G1
	axC = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[379])))
	axD = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[113])))
	axE = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[1])))
	axF = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[380])))
	di = Fn7994(m, k6+848624, p4, axC, p4, axD, axE, axF)
	a = m.M
	if di == p4 {
		u7 = p4
		goto bH
	}
	axG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, di)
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
	axH = *(*int32)(unsafe.Add(a, uint32(e)))
	axI = m.G9
	axJ = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(axJ)+uint32(_consts[381])))
	if axH != axI {
		goto ow
	}
	axK = m.Env.PyDict_SetItem(m, b, Mn, di)
	a = m.M
	Mo = axK
ox:
	Mp = 0
	if Mp <= Mo {
		goto oy
	}
	r = 0
	s = di
	t = Mp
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
	axL = m.Env.PyObject_SetItem(m, b, Mn, di)
	a = m.M
	Mo = axL
	goto ox
oy:
	Mq = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < Mq {
		goto hI
	}
	Mr = Mq + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = Mr
	if Mr != 0 {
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
	Ms = m.G1
	axM = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[152])))
	axN = *(*int32)(unsafe.Add(a, uint32(Ms)+uint32(_consts[378])))
	axO = m.Env.PyDict_SetItem(m, bT, axM, axN)
	a = m.M
	if axO < 0 {
		goto hJ
	}
	Mt = m.G1
	axP = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[140])))
	axQ = *(*int32)(unsafe.Add(a, uint32(Mt)+uint32(_consts[101])))
	axR = m.Env.PyDict_SetItem(m, bT, axP, axQ)
	a = m.M
	if axR < 0 {
		goto hJ
	}
	k8 = m.G1
	Mu = 0
	axS = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[382])))
	axT = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[113])))
	axU = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[1])))
	axV = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[383])))
	dj = Fn7994(m, k8+848640, Mu, axS, Mu, axT, axU, axV)
	a = m.M
	if dj != 0 {
		goto oz
	}
	Mv = 0
	r = Mv
	s = bT
	t = Mv
	u = b
	v = sU
	goto b
hJ:
	ZD = 0
	r = ZD
	s = bT
	t = ZD
	u = b
	v = sU
	goto b
oz:
	axW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dj)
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
	axX = *(*int32)(unsafe.Add(a, uint32(e)))
	axY = m.G9
	axZ = m.G1
	Mw = *(*int32)(unsafe.Add(a, uint32(axZ)+uint32(_consts[384])))
	if axX != axY {
		goto oA
	}
	ax0 = m.Env.PyDict_SetItem(m, b, Mw, dj)
	a = m.M
	Mx = ax0
oB:
	My = 0
	if My <= Mx {
		goto oC
	}
	C = 0
	D = dj
	E = b
	F = 1377
	G = My
	goto e
oA:
	ax1 = m.Env.PyObject_SetItem(m, b, Mw, dj)
	a = m.M
	Mx = ax1
	goto oB
oC:
	Mz = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < Mz {
		goto hK
	}
	MA = Mz + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = MA
	if MA != 0 {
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
	MB = 0
	MC = m.G1
	ax2 = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[152])))
	ax3 = *(*int32)(unsafe.Add(a, uint32(MC)+uint32(_consts[385])))
	ax4 = m.Env.PyDict_SetItem(m, dk, ax2, ax3)
	a = m.M
	if ax4 < MB {
		u6 = MB
		goto bK
	}
	MD = 0
	ME = m.G1
	ax5 = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[140])))
	ax6 = *(*int32)(unsafe.Add(a, uint32(ME)+uint32(_consts[102])))
	ax7 = m.Env.PyDict_SetItem(m, dk, ax5, ax6)
	a = m.M
	if ax7 < MD {
		u6 = MD
		goto bK
	}
	p5 = 0
	la = m.G1
	ax8 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[386])))
	ax9 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[113])))
	aya = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[1])))
	ayb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[387])))
	dl = Fn7994(m, la+848656, p5, ax8, p5, ax9, aya, ayb)
	a = m.M
	if dl == p5 {
		u6 = p5
		goto bK
	}
	ayc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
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
	ayd = *(*int32)(unsafe.Add(a, uint32(e)))
	aye = m.G9
	ayf = m.G1
	MF = *(*int32)(unsafe.Add(a, uint32(ayf)+uint32(_consts[388])))
	if ayd != aye {
		goto oD
	}
	ayg = m.Env.PyDict_SetItem(m, b, MF, dl)
	a = m.M
	MG = ayg
oE:
	MH = 0
	if MH <= MG {
		goto oF
	}
	r = 0
	s = dl
	t = MH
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
	ayh = m.Env.PyObject_SetItem(m, b, MF, dl)
	a = m.M
	MG = ayh
	goto oE
oF:
	MI = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < MI {
		goto hL
	}
	MJ = MI + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = MJ
	if MJ != 0 {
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
	MK = m.G1
	ayi = *(*int32)(unsafe.Add(a, uint32(MK)+uint32(_consts[152])))
	ayj = *(*int32)(unsafe.Add(a, uint32(MK)+uint32(_consts[389])))
	ayk = m.Env.PyDict_SetItem(m, bU, ayi, ayj)
	a = m.M
	if ayk < 0 {
		goto hM
	}
	ML = m.G1
	ayl = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[140])))
	aym = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[102])))
	ayn = m.Env.PyDict_SetItem(m, bU, ayl, aym)
	a = m.M
	if ayn < 0 {
		goto hM
	}
	lc = m.G1
	MM = 0
	ayo = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[390])))
	ayp = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[113])))
	ayq = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[1])))
	ayr = *(*int32)(unsafe.Add(a, uint32(lc)+uint32(_consts[391])))
	dm = Fn7994(m, lc+848672, MM, ayo, MM, ayp, ayq, ayr)
	a = m.M
	if dm != 0 {
		goto oG
	}
	MN = 0
	r = MN
	s = bU
	t = MN
	u = b
	v = sV
	goto b
hM:
	ZC = 0
	r = ZC
	s = bU
	t = ZC
	u = b
	v = sV
	goto b
oG:
	ays = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dm)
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
	ayt = *(*int32)(unsafe.Add(a, uint32(e)))
	ayu = m.G9
	ayv = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(ayv)+uint32(_consts[392])))
	if ayt != ayu {
		goto oH
	}
	ayw = m.Env.PyDict_SetItem(m, b, MO, dm)
	a = m.M
	MP = ayw
oI:
	MQ = 0
	if MQ <= MP {
		goto oJ
	}
	C = 0
	D = dm
	E = b
	F = 1409
	G = MQ
	goto e
oH:
	ayx = m.Env.PyObject_SetItem(m, b, MO, dm)
	a = m.M
	MP = ayx
	goto oI
oJ:
	MR = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < MR {
		goto hN
	}
	MS = MR + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = MS
	if MS != 0 {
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
	MT = 0
	MU = m.G1
	ayy = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[393])))
	ayz = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[394])))
	ayA = m.Env.PyDict_SetItem(m, dn, ayy, ayz)
	a = m.M
	if ayA < MT {
		u5 = MT
		goto bN
	}
	MV = 0
	MW = m.G1
	ayB = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[140])))
	ayC = *(*int32)(unsafe.Add(a, uint32(MW)+uint32(_consts[102])))
	ayD = m.Env.PyDict_SetItem(m, dn, ayB, ayC)
	a = m.M
	if ayD < MV {
		u5 = MV
		goto bN
	}
	p6 = 0
	le = m.G1
	ayE = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[395])))
	ayF = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[113])))
	ayG = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[1])))
	ayH = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[396])))
	do = Fn7994(m, le+848688, p6, ayE, p6, ayF, ayG, ayH)
	a = m.M
	if do == p6 {
		u5 = p6
		goto bN
	}
	ayI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, do)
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
	ayJ = *(*int32)(unsafe.Add(a, uint32(e)))
	ayK = m.G9
	ayL = m.G1
	MX = *(*int32)(unsafe.Add(a, uint32(ayL)+uint32(_consts[397])))
	if ayJ != ayK {
		goto oK
	}
	ayM = m.Env.PyDict_SetItem(m, b, MX, do)
	a = m.M
	MY = ayM
oL:
	MZ = 0
	if MZ <= MY {
		goto oM
	}
	r = 0
	s = do
	t = MZ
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
	ayN = m.Env.PyObject_SetItem(m, b, MX, do)
	a = m.M
	MY = ayN
	goto oL
oM:
	M0 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < M0 {
		goto hO
	}
	M1 = M0 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = M1
	if M1 != 0 {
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
	M2 = m.G1
	ayO = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[152])))
	ayP = *(*int32)(unsafe.Add(a, uint32(M2)+uint32(_consts[398])))
	ayQ = m.Env.PyDict_SetItem(m, bV, ayO, ayP)
	a = m.M
	if ayQ < 0 {
		goto hP
	}
	M3 = m.G1
	ayR = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[140])))
	ayS = *(*int32)(unsafe.Add(a, uint32(M3)+uint32(_consts[102])))
	ayT = m.Env.PyDict_SetItem(m, bV, ayR, ayS)
	a = m.M
	if ayT < 0 {
		goto hP
	}
	lg = m.G1
	M4 = 0
	ayU = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[399])))
	ayV = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[113])))
	ayW = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[1])))
	ayX = *(*int32)(unsafe.Add(a, uint32(lg)+uint32(_consts[400])))
	dp = Fn7994(m, lg+848704, M4, ayU, M4, ayV, ayW, ayX)
	a = m.M
	if dp != 0 {
		goto oN
	}
	M5 = 0
	r = M5
	s = bV
	t = M5
	u = b
	v = sW
	goto b
hP:
	ZB = 0
	r = ZB
	s = bV
	t = ZB
	u = b
	v = sW
	goto b
oN:
	ayY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dp)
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
	ayZ = *(*int32)(unsafe.Add(a, uint32(e)))
	ay0 = m.G9
	ay1 = m.G1
	M6 = *(*int32)(unsafe.Add(a, uint32(ay1)+uint32(_consts[401])))
	if ayZ != ay0 {
		goto oO
	}
	ay2 = m.Env.PyDict_SetItem(m, b, M6, dp)
	a = m.M
	M7 = ay2
oP:
	M8 = 0
	if M8 <= M7 {
		goto oQ
	}
	C = 0
	D = dp
	E = b
	F = 1467
	G = M8
	goto e
oO:
	ay3 = m.Env.PyObject_SetItem(m, b, M6, dp)
	a = m.M
	M7 = ay3
	goto oP
oQ:
	M9 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < M9 {
		goto hQ
	}
	Na = M9 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = Na
	if Na != 0 {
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
	Nb = 0
	Nc = m.G1
	ay4 = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[152])))
	ay5 = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[398])))
	ay6 = m.Env.PyDict_SetItem(m, bW, ay4, ay5)
	a = m.M
	if ay6 < Nb {
		qA = Nb
		goto V
	}
	Nd = 0
	Ne = m.G1
	ay7 = *(*int32)(unsafe.Add(a, uint32(Ne)+uint32(_consts[402])))
	ay8 = *(*int32)(unsafe.Add(a, uint32(Ne)+uint32(_consts[403])))
	ay9 = m.Env.PyDict_SetItem(m, bW, ay7, ay8)
	a = m.M
	if ay9 < Nd {
		qA = Nd
		goto V
	}
	Nf = 0
	Ng = m.G1
	aza = *(*int32)(unsafe.Add(a, uint32(Ng)+uint32(_consts[140])))
	azb = *(*int32)(unsafe.Add(a, uint32(Ng)+uint32(_consts[201])))
	azc = m.Env.PyDict_SetItem(m, bW, aza, azb)
	a = m.M
	if azc < Nf {
		qA = Nf
		goto V
	}
	p7 = 0
	li = m.G1
	azd = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[404])))
	aze = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[113])))
	azf = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[1])))
	azg = *(*int32)(unsafe.Add(a, uint32(li)+uint32(_consts[405])))
	dq = Fn7994(m, li+848720, p7, azd, p7, aze, azf, azg)
	a = m.M
	if dq == p7 {
		qA = p7
		goto V
	}
	azh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dq)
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
	azi = *(*int32)(unsafe.Add(a, uint32(e)))
	azj = m.G9
	azk = m.G1
	Nh = *(*int32)(unsafe.Add(a, uint32(azk)+uint32(_consts[406])))
	if azi != azj {
		goto oR
	}
	azl = m.Env.PyDict_SetItem(m, b, Nh, dq)
	a = m.M
	Ni = azl
oS:
	Nj = 0
	if Nj <= Ni {
		goto oT
	}
	Nk = 0
	o4 = Nk
	o5 = dq
	o6 = Nk
	o7 = Nj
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
	azm = m.Env.PyObject_SetItem(m, b, Nh, dq)
	a = m.M
	Ni = azm
	goto oS
oT:
	Nl = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < Nl {
		goto hR
	}
	Nm = Nl + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = Nm
	if Nm != 0 {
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
	Nn = m.G1
	azn = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[152])))
	azo = *(*int32)(unsafe.Add(a, uint32(Nn)+uint32(_consts[407])))
	azp = m.Env.PyDict_SetItem(m, bX, azn, azo)
	a = m.M
	if azp < 0 {
		goto hS
	}
	No = m.G1
	azq = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[140])))
	azr = *(*int32)(unsafe.Add(a, uint32(No)+uint32(_consts[102])))
	azs = m.Env.PyDict_SetItem(m, bX, azq, azr)
	a = m.M
	if azs < 0 {
		goto hS
	}
	lk = m.G1
	Np = 0
	azt = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[408])))
	azu = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[113])))
	azv = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[1])))
	azw = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[409])))
	dr = Fn7994(m, lk+848736, Np, azt, Np, azu, azv, azw)
	a = m.M
	if dr != 0 {
		goto oU
	}
	Nq = 0
	r = Nq
	s = bX
	t = Nq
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
	ZA = 0
	r = ZA
	s = bX
	t = ZA
	u = b
	v = sX
	goto b
oU:
	azx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dr)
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
	azy = *(*int32)(unsafe.Add(a, uint32(e)))
	azz = m.G9
	azA = m.G1
	Nr = *(*int32)(unsafe.Add(a, uint32(azA)+uint32(_consts[410])))
	if azy != azz {
		goto oV
	}
	azB = m.Env.PyDict_SetItem(m, b, Nr, dr)
	a = m.M
	Ns = azB
oW:
	Nt = 0
	if Nt <= Ns {
		goto oX
	}
	C = 0
	D = dr
	E = b
	F = 1555
	G = Nt
	goto e
oV:
	azC = m.Env.PyObject_SetItem(m, b, Nr, dr)
	a = m.M
	Ns = azC
	goto oW
oX:
	Nu = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < Nu {
		goto hT
	}
	Nv = Nu + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = Nv
	if Nv != 0 {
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
	Nw = 0
	Nx = m.G1
	azD = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[152])))
	azE = *(*int32)(unsafe.Add(a, uint32(Nx)+uint32(_consts[411])))
	azF = m.Env.PyDict_SetItem(m, ds, azD, azE)
	a = m.M
	if azF < Nw {
		u3 = Nw
		goto bS
	}
	Ny = 0
	Nz = m.G1
	azG = *(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[140])))
	azH = *(*int32)(unsafe.Add(a, uint32(Nz)+uint32(_consts[102])))
	azI = m.Env.PyDict_SetItem(m, ds, azG, azH)
	a = m.M
	if azI < Ny {
		u3 = Ny
		goto bS
	}
	p8 = 0
	lm = m.G1
	azJ = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[412])))
	azK = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[113])))
	azL = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[1])))
	azM = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[413])))
	dt = Fn7994(m, lm+848752, p8, azJ, p8, azK, azL, azM)
	a = m.M
	if dt == p8 {
		u3 = p8
		goto bS
	}
	azN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dt)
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
	azO = *(*int32)(unsafe.Add(a, uint32(e)))
	azP = m.G9
	azQ = m.G1
	NA = *(*int32)(unsafe.Add(a, uint32(azQ)+uint32(_consts[414])))
	if azO != azP {
		goto oY
	}
	azR = m.Env.PyDict_SetItem(m, b, NA, dt)
	a = m.M
	NB = azR
oZ:
	NC = 0
	if NC <= NB {
		goto o0
	}
	ND = 0
	o4 = ND
	o5 = dt
	o6 = ND
	o7 = NC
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
	azS = m.Env.PyObject_SetItem(m, b, NA, dt)
	a = m.M
	NB = azS
	goto oZ
o0:
	NE = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < NE {
		goto hU
	}
	NF = NE + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = NF
	if NF != 0 {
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
	NG = m.G1
	azT = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[152])))
	azU = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[415])))
	azV = m.Env.PyDict_SetItem(m, bY, azT, azU)
	a = m.M
	if azV < 0 {
		goto hV
	}
	NH = m.G1
	azW = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[140])))
	azX = *(*int32)(unsafe.Add(a, uint32(NH)+uint32(_consts[102])))
	azY = m.Env.PyDict_SetItem(m, bY, azW, azX)
	a = m.M
	if azY < 0 {
		goto hV
	}
	lo = m.G1
	NI = 0
	azZ = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[416])))
	az0 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[113])))
	az1 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[1])))
	az2 = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[417])))
	du = Fn7994(m, lo+848768, NI, azZ, NI, az0, az1, az2)
	a = m.M
	if du != 0 {
		goto o1
	}
	NJ = 0
	r = NJ
	s = bY
	t = NJ
	u = b
	v = sY
	goto b
hV:
	Zz = 0
	r = Zz
	s = bY
	t = Zz
	u = b
	v = sY
	goto b
o1:
	az3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, du)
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
	az4 = *(*int32)(unsafe.Add(a, uint32(e)))
	az5 = m.G9
	az6 = m.G1
	NK = *(*int32)(unsafe.Add(a, uint32(az6)+uint32(_consts[418])))
	if az4 != az5 {
		goto o2
	}
	az7 = m.Env.PyDict_SetItem(m, b, NK, du)
	a = m.M
	NL = az7
o3:
	NM = 0
	if NM <= NL {
		goto o4
	}
	C = 0
	D = du
	E = b
	F = 1589
	G = NM
	goto e
o2:
	az8 = m.Env.PyObject_SetItem(m, b, NK, du)
	a = m.M
	NL = az8
	goto o3
o4:
	NN = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < NN {
		goto hW
	}
	NO = NN + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = NO
	if NO != 0 {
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
	NP = 0
	NQ = m.G1
	az9 = *(*int32)(unsafe.Add(a, uint32(NQ)+uint32(_consts[152])))
	aAa = *(*int32)(unsafe.Add(a, uint32(NQ)+uint32(_consts[419])))
	aAb = m.Env.PyDict_SetItem(m, dv, az9, aAa)
	a = m.M
	if aAb < NP {
		u2 = NP
		goto bV
	}
	NR = 0
	NS = m.G1
	aAc = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[140])))
	aAd = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[102])))
	aAe = m.Env.PyDict_SetItem(m, dv, aAc, aAd)
	a = m.M
	if aAe < NR {
		u2 = NR
		goto bV
	}
	p9 = 0
	lq = m.G1
	aAf = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[420])))
	aAg = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[113])))
	aAh = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[1])))
	aAi = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[421])))
	dw = Fn7994(m, lq+848784, p9, aAf, p9, aAg, aAh, aAi)
	a = m.M
	if dw == p9 {
		u2 = p9
		goto bV
	}
	aAj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dw)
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
	aAk = *(*int32)(unsafe.Add(a, uint32(e)))
	aAl = m.G9
	aAm = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(aAm)+uint32(_consts[422])))
	if aAk != aAl {
		goto o5
	}
	aAn = m.Env.PyDict_SetItem(m, b, NT, dw)
	a = m.M
	NU = aAn
o6:
	NV = 0
	if NV <= NU {
		goto o7
	}
	NW = 0
	o4 = NW
	o5 = dw
	o6 = NW
	o7 = NV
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
	aAo = m.Env.PyObject_SetItem(m, b, NT, dw)
	a = m.M
	NU = aAo
	goto o6
o7:
	NX = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < NX {
		goto hX
	}
	NY = NX + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = NY
	if NY != 0 {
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
	NZ = 0
	N0 = m.G1
	aAp = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[423])))
	aAq = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[424])))
	aAr = m.Env.PyDict_SetItem(m, dx, aAp, aAq)
	a = m.M
	if aAr < NZ {
		u1 = NZ
		goto bX
	}
	N1 = 0
	N2 = m.G1
	aAs = *(*int32)(unsafe.Add(a, uint32(N2)+uint32(_consts[140])))
	aAt = *(*int32)(unsafe.Add(a, uint32(N2)+uint32(_consts[425])))
	aAu = m.Env.PyDict_SetItem(m, dx, aAs, aAt)
	a = m.M
	if aAu < N1 {
		u1 = N1
		goto bX
	}
	sZ = 0
	ls = m.G1
	aAv = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[426])))
	aAw = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[113])))
	aAx = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[1])))
	aAy = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[427])))
	gH = Fn7994(m, ls+848800, 1, aAv, sZ, aAw, aAx, aAy)
	a = m.M
	if gH == sZ {
		u1 = sZ
		goto bX
	}
	aAz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gH)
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
	aAA = m.G1
	aAB = *(*int32)(unsafe.Add(a, uint32(aAA)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = gH
	gI = Fn7993(m, aAB, c+52, -2147483647)
	a = m.M
	N3 = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < N3 {
		goto hY
	}
	N4 = N3 + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = N4
	if N4 != 0 {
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
	aAC = *(*int32)(unsafe.Add(a, uint32(e)))
	aAD = m.G9
	aAE = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(aAE)+uint32(_consts[428])))
	if aAC != aAD {
		goto o9
	}
	aAF = m.Env.PyDict_SetItem(m, b, N5, gI)
	a = m.M
	N6 = aAF
pa:
	if 0 <= N6 {
		goto pb
	}
	N7 = 0
	r = N7
	s = gI
	t = N7
	u = b
	v = 1655
	goto b
o9:
	aAG = m.Env.PyObject_SetItem(m, b, N5, gI)
	a = m.M
	N6 = aAG
	goto pa
pb:
	N8 = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < N8 {
		goto hZ
	}
	N9 = N8 + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = N9
	if N9 != 0 {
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
	Oa = m.G1
	aAH = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[429])))
	aAI = *(*int32)(unsafe.Add(a, uint32(Oa)+uint32(_consts[430])))
	aAJ = m.Env.PyDict_SetItem(m, dy, aAH, aAI)
	a = m.M
	if aAJ < 0 {
		goto bZ
	}
	Ob = m.G1
	aAK = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[140])))
	aAL = *(*int32)(unsafe.Add(a, uint32(Ob)+uint32(_consts[102])))
	aAM = m.Env.PyDict_SetItem(m, dy, aAK, aAL)
	a = m.M
	if aAM < 0 {
		goto bZ
	}
	lu = m.G1
	s2 = 0
	aAN = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[431])))
	aAO = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[113])))
	aAP = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[1])))
	aAQ = *(*int32)(unsafe.Add(a, uint32(lu)+uint32(_consts[432])))
	dz = Fn7994(m, lu+848816, s2, aAN, s2, aAO, aAP, aAQ)
	a = m.M
	if dz == s2 {
		goto bZ
	}
	aAR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dz)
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
	aAS = *(*int32)(unsafe.Add(a, uint32(e)))
	aAT = m.G9
	aAU = m.G1
	Oc = *(*int32)(unsafe.Add(a, uint32(aAU)+uint32(_consts[433])))
	if aAS != aAT {
		goto pc
	}
	aAV = m.Env.PyDict_SetItem(m, b, Oc, dz)
	a = m.M
	Od = aAV
pd:
	if 0 <= Od {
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
	Zy = 0
	r = Zy
	s = dy
	t = Zy
	u = b
	v = s1
	goto b
pc:
	aAW = m.Env.PyObject_SetItem(m, b, Oc, dz)
	a = m.M
	Od = aAW
	goto pd
pe:
	Oe = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < Oe {
		goto h0
	}
	Of = Oe + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = Of
	if Of != 0 {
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
	Og = m.G1
	aAX = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[434])))
	aAY = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[84])))
	aAZ = m.Env.PyDict_SetItem(m, bZ, aAX, aAY)
	a = m.M
	if aAZ < 0 {
		goto X
	}
	Oh = m.G1
	aA0 = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[435])))
	aA1 = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[168])))
	aA2 = m.Env.PyDict_SetItem(m, bZ, aA0, aA1)
	a = m.M
	if aA2 < 0 {
		goto X
	}
	Oi = m.G1
	aA3 = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[140])))
	aA4 = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[168])))
	aA5 = m.Env.PyDict_SetItem(m, bZ, aA3, aA4)
	a = m.M
	if aA5 < 0 {
		goto X
	}
	lx = m.G1
	s4 = 0
	aA6 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[436])))
	aA7 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[113])))
	aA8 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[1])))
	aA9 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[437])))
	dA = Fn7994(m, lx+848832, s4, aA6, s4, aA7, aA8, aA9)
	a = m.M
	if dA == s4 {
		goto X
	}
	aBa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dA)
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
	aBb = *(*int32)(unsafe.Add(a, uint32(e)))
	aBc = m.G9
	aBd = m.G1
	Oj = *(*int32)(unsafe.Add(a, uint32(aBd)+uint32(_consts[438])))
	if aBb != aBc {
		goto pf
	}
	aBe = m.Env.PyDict_SetItem(m, b, Oj, dA)
	a = m.M
	Ok = aBe
pg:
	if 0 <= Ok {
		goto ph
	}
	Ol = 0
	r = Ol
	s = dA
	t = Ol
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
	aBf = m.Env.PyObject_SetItem(m, b, Oj, dA)
	a = m.M
	Ok = aBf
	goto pg
ph:
	Om = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Om {
		goto h1
	}
	On = Om + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = On
	if On != 0 {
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
	Oo = m.G1
	aBg = *(*int32)(unsafe.Add(a, uint32(Oo)+uint32(_consts[152])))
	aBh = *(*int32)(unsafe.Add(a, uint32(Oo)+uint32(_consts[439])))
	aBi = m.Env.PyDict_SetItem(m, dB, aBg, aBh)
	a = m.M
	if aBi < 0 {
		goto b2
	}
	Op = m.G1
	aBj = *(*int32)(unsafe.Add(a, uint32(Op)+uint32(_consts[140])))
	aBk = *(*int32)(unsafe.Add(a, uint32(Op)+uint32(_consts[102])))
	aBl = m.Env.PyDict_SetItem(m, dB, aBj, aBk)
	a = m.M
	if aBl < 0 {
		goto b2
	}
	lz = m.G1
	s6 = 0
	aBm = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[440])))
	aBn = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[113])))
	aBo = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[1])))
	aBp = *(*int32)(unsafe.Add(a, uint32(lz)+uint32(_consts[441])))
	dC = Fn7994(m, lz+848848, s6, aBm, s6, aBn, aBo, aBp)
	a = m.M
	if dC == s6 {
		goto b2
	}
	aBq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dC)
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
	aBr = *(*int32)(unsafe.Add(a, uint32(e)))
	aBs = m.G9
	aBt = m.G1
	Oq = *(*int32)(unsafe.Add(a, uint32(aBt)+uint32(_consts[442])))
	if aBr != aBs {
		goto pi
	}
	aBu = m.Env.PyDict_SetItem(m, b, Oq, dC)
	a = m.M
	Or = aBu
pj:
	if 0 <= Or {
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
	Zx = 0
	r = Zx
	s = dB
	t = Zx
	u = b
	v = s5
	goto b
pi:
	aBv = m.Env.PyObject_SetItem(m, b, Oq, dC)
	a = m.M
	Or = aBv
	goto pj
pk:
	Os = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < Os {
		goto h2
	}
	Ot = Os + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = Ot
	if Ot != 0 {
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
	Ou = m.G1
	aBw = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[152])))
	aBx = *(*int32)(unsafe.Add(a, uint32(Ou)+uint32(_consts[443])))
	aBy = m.Env.PyDict_SetItem(m, dD, aBw, aBx)
	a = m.M
	if aBy < 0 {
		goto b4
	}
	Ov = m.G1
	aBz = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[140])))
	aBA = *(*int32)(unsafe.Add(a, uint32(Ov)+uint32(_consts[102])))
	aBB = m.Env.PyDict_SetItem(m, dD, aBz, aBA)
	a = m.M
	if aBB < 0 {
		goto b4
	}
	lC = m.G1
	s8 = 0
	aBC = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[444])))
	aBD = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[113])))
	aBE = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[1])))
	aBF = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[445])))
	dE = Fn7994(m, lC+848864, s8, aBC, s8, aBD, aBE, aBF)
	a = m.M
	if dE == s8 {
		goto b4
	}
	aBG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dE)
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
	aBH = *(*int32)(unsafe.Add(a, uint32(e)))
	aBI = m.G9
	aBJ = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(aBJ)+uint32(_consts[446])))
	if aBH != aBI {
		goto pl
	}
	aBK = m.Env.PyDict_SetItem(m, b, Ow, dE)
	a = m.M
	Ox = aBK
pm:
	if 0 <= Ox {
		goto pn
	}
	Oy = 0
	r = Oy
	s = dE
	t = Oy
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
	aBL = m.Env.PyObject_SetItem(m, b, Ow, dE)
	a = m.M
	Ox = aBL
	goto pm
pn:
	Oz = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < Oz {
		goto h3
	}
	OA = Oz + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = OA
	if OA != 0 {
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
	OB = m.G1
	aBM = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[152])))
	aBN = *(*int32)(unsafe.Add(a, uint32(OB)+uint32(_consts[447])))
	aBO = m.Env.PyDict_SetItem(m, dF, aBM, aBN)
	a = m.M
	if aBO < 0 {
		goto b6
	}
	OC = m.G1
	aBP = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[140])))
	aBQ = *(*int32)(unsafe.Add(a, uint32(OC)+uint32(_consts[102])))
	aBR = m.Env.PyDict_SetItem(m, dF, aBP, aBQ)
	a = m.M
	if aBR < 0 {
		goto b6
	}
	lE = m.G1
	ta = 0
	aBS = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[448])))
	aBT = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[113])))
	aBU = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[1])))
	aBV = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[449])))
	dG = Fn7994(m, lE+848880, ta, aBS, ta, aBT, aBU, aBV)
	a = m.M
	if dG == ta {
		goto b6
	}
	aBW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dG)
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
	aBX = *(*int32)(unsafe.Add(a, uint32(e)))
	aBY = m.G9
	aBZ = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(aBZ)+uint32(_consts[450])))
	if aBX != aBY {
		goto po
	}
	aB0 = m.Env.PyDict_SetItem(m, b, OD, dG)
	a = m.M
	OE = aB0
pp:
	if 0 <= OE {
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
	Zw = 0
	r = Zw
	s = dF
	t = Zw
	u = b
	v = s9
	goto b
po:
	aB1 = m.Env.PyObject_SetItem(m, b, OD, dG)
	a = m.M
	OE = aB1
	goto pp
pq:
	OF = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < OF {
		goto h4
	}
	OG = OF + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = OG
	if OG != 0 {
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
	OH = m.G1
	aB2 = *(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[152])))
	aB3 = *(*int32)(unsafe.Add(a, uint32(OH)+uint32(_consts[451])))
	aB4 = m.Env.PyDict_SetItem(m, dH, aB2, aB3)
	a = m.M
	if aB4 < 0 {
		goto b8
	}
	OI = m.G1
	aB5 = *(*int32)(unsafe.Add(a, uint32(OI)+uint32(_consts[140])))
	aB6 = *(*int32)(unsafe.Add(a, uint32(OI)+uint32(_consts[102])))
	aB7 = m.Env.PyDict_SetItem(m, dH, aB5, aB6)
	a = m.M
	if aB7 < 0 {
		goto b8
	}
	lH = m.G1
	tc = 0
	aB8 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[452])))
	aB9 = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[113])))
	aCa = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[1])))
	aCb = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[453])))
	dI = Fn7994(m, lH+848896, tc, aB8, tc, aB9, aCa, aCb)
	a = m.M
	if dI == tc {
		goto b8
	}
	aCc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dI)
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
	aCd = *(*int32)(unsafe.Add(a, uint32(e)))
	aCe = m.G9
	aCf = m.G1
	OJ = *(*int32)(unsafe.Add(a, uint32(aCf)+uint32(_consts[454])))
	if aCd != aCe {
		goto pr
	}
	aCg = m.Env.PyDict_SetItem(m, b, OJ, dI)
	a = m.M
	OK = aCg
ps:
	if 0 <= OK {
		goto pt
	}
	OL = 0
	r = OL
	s = dI
	t = OL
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
	aCh = m.Env.PyObject_SetItem(m, b, OJ, dI)
	a = m.M
	OK = aCh
	goto ps
pt:
	OM = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < OM {
		goto h5
	}
	ON = OM + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = ON
	if ON != 0 {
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
	OO = m.G1
	aCi = *(*int32)(unsafe.Add(a, uint32(OO)+uint32(_consts[152])))
	aCj = *(*int32)(unsafe.Add(a, uint32(OO)+uint32(_consts[455])))
	aCk = m.Env.PyDict_SetItem(m, dJ, aCi, aCj)
	a = m.M
	if aCk < 0 {
		goto ca
	}
	OP = m.G1
	aCl = *(*int32)(unsafe.Add(a, uint32(OP)+uint32(_consts[140])))
	aCm = *(*int32)(unsafe.Add(a, uint32(OP)+uint32(_consts[102])))
	aCn = m.Env.PyDict_SetItem(m, dJ, aCl, aCm)
	a = m.M
	if aCn < 0 {
		goto ca
	}
	lJ = m.G1
	te = 0
	aCo = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[456])))
	aCp = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[113])))
	aCq = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[1])))
	aCr = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[457])))
	dK = Fn7994(m, lJ+848912, te, aCo, te, aCp, aCq, aCr)
	a = m.M
	if dK == te {
		goto ca
	}
	aCs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dK)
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
	aCt = *(*int32)(unsafe.Add(a, uint32(e)))
	aCu = m.G9
	aCv = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(aCv)+uint32(_consts[458])))
	if aCt != aCu {
		goto pu
	}
	aCw = m.Env.PyDict_SetItem(m, b, OQ, dK)
	a = m.M
	OR = aCw
pv:
	if 0 <= OR {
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
	Zv = 0
	r = Zv
	s = dJ
	t = Zv
	u = b
	v = td
	goto b
pu:
	aCx = m.Env.PyObject_SetItem(m, b, OQ, dK)
	a = m.M
	OR = aCx
	goto pv
pw:
	OS = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < OS {
		goto h6
	}
	OT = OS + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = OT
	if OT != 0 {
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
	OU = m.G1
	aCy = *(*int32)(unsafe.Add(a, uint32(OU)+uint32(_consts[459])))
	aCz = *(*int32)(unsafe.Add(a, uint32(OU)+uint32(_consts[102])))
	aCA = m.Env.PyDict_SetItem(m, a4, aCy, aCz)
	a = m.M
	if aCA < 0 {
		goto L
	}
	OV = m.G1
	aCB = *(*int32)(unsafe.Add(a, uint32(OV)+uint32(_consts[460])))
	aCC = *(*int32)(unsafe.Add(a, uint32(OV)+uint32(_consts[461])))
	aCD = m.Env.PyDict_SetItem(m, a4, aCB, aCC)
	a = m.M
	if aCD < 0 {
		goto L
	}
	OW = m.G1
	aCE = *(*int32)(unsafe.Add(a, uint32(OW)+uint32(_consts[78])))
	aCF = *(*int32)(unsafe.Add(a, uint32(OW)+uint32(_consts[73])))
	aCG = m.Env.PyDict_SetItem(m, a4, aCE, aCF)
	a = m.M
	if aCG < 0 {
		goto L
	}
	OX = m.G1
	aCH = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[140])))
	aCI = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[171])))
	aCJ = m.Env.PyDict_SetItem(m, a4, aCH, aCI)
	a = m.M
	if aCJ < 0 {
		goto L
	}
	lM = m.G1
	tg = 0
	aCK = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[462])))
	aCL = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[113])))
	aCM = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[1])))
	aCN = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[463])))
	dL = Fn7994(m, lM+848928, tg, aCK, tg, aCL, aCM, aCN)
	a = m.M
	if dL == tg {
		goto L
	}
	aCO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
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
	aCP = *(*int32)(unsafe.Add(a, uint32(e)))
	aCQ = m.G9
	aCR = m.G1
	OY = *(*int32)(unsafe.Add(a, uint32(aCR)+uint32(_consts[464])))
	if aCP != aCQ {
		goto px
	}
	aCS = m.Env.PyDict_SetItem(m, b, OY, dL)
	a = m.M
	OZ = aCS
py:
	if 0 <= OZ {
		goto pz
	}
	O0 = 0
	r = O0
	s = dL
	t = O0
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
	aCT = m.Env.PyObject_SetItem(m, b, OY, dL)
	a = m.M
	OZ = aCT
	goto py
pz:
	O1 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < O1 {
		goto h7
	}
	O2 = O1 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = O2
	if O2 != 0 {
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
	O3 = m.G1
	aCU = *(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[459])))
	aCV = *(*int32)(unsafe.Add(a, uint32(O3)+uint32(_consts[102])))
	aCW = m.Env.PyDict_SetItem(m, dM, aCU, aCV)
	a = m.M
	if aCW < 0 {
		goto cd
	}
	O4 = m.G1
	aCX = *(*int32)(unsafe.Add(a, uint32(O4)+uint32(_consts[140])))
	aCY = *(*int32)(unsafe.Add(a, uint32(O4)+uint32(_consts[102])))
	aCZ = m.Env.PyDict_SetItem(m, dM, aCX, aCY)
	a = m.M
	if aCZ < 0 {
		goto cd
	}
	lO = m.G1
	ti = 0
	aC0 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[465])))
	aC1 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[113])))
	aC2 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[1])))
	aC3 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[466])))
	dN = Fn7994(m, lO+848944, ti, aC0, ti, aC1, aC2, aC3)
	a = m.M
	if dN == ti {
		goto cd
	}
	aC4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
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
	aC5 = *(*int32)(unsafe.Add(a, uint32(e)))
	aC6 = m.G9
	aC7 = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(aC7)+uint32(_consts[467])))
	if aC5 != aC6 {
		goto pA
	}
	aC8 = m.Env.PyDict_SetItem(m, b, O5, dN)
	a = m.M
	O6 = aC8
pB:
	if 0 <= O6 {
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
	Zu = 0
	r = Zu
	s = dM
	t = Zu
	u = b
	v = th
	goto b
pA:
	aC9 = m.Env.PyObject_SetItem(m, b, O5, dN)
	a = m.M
	O6 = aC9
	goto pB
pC:
	O7 = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < O7 {
		goto h8
	}
	O8 = O7 + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = O8
	if O8 != 0 {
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
	O9 = m.G1
	aDa = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[152])))
	aDb = *(*int32)(unsafe.Add(a, uint32(O9)+uint32(_consts[468])))
	aDc = m.Env.PyDict_SetItem(m, dO, aDa, aDb)
	a = m.M
	if aDc < 0 {
		goto cf
	}
	Pa = m.G1
	aDd = *(*int32)(unsafe.Add(a, uint32(Pa)+uint32(_consts[140])))
	aDe = *(*int32)(unsafe.Add(a, uint32(Pa)+uint32(_consts[102])))
	aDf = m.Env.PyDict_SetItem(m, dO, aDd, aDe)
	a = m.M
	if aDf < 0 {
		goto cf
	}
	lR = m.G1
	tk = 0
	aDg = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[469])))
	aDh = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[113])))
	aDi = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[1])))
	aDj = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[470])))
	dP = Fn7994(m, lR+848960, tk, aDg, tk, aDh, aDi, aDj)
	a = m.M
	if dP == tk {
		goto cf
	}
	aDk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dP)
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
	aDl = *(*int32)(unsafe.Add(a, uint32(e)))
	aDm = m.G9
	aDn = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(aDn)+uint32(_consts[471])))
	if aDl != aDm {
		goto pD
	}
	aDo = m.Env.PyDict_SetItem(m, b, Pb, dP)
	a = m.M
	Pc = aDo
pE:
	if 0 <= Pc {
		goto pF
	}
	Pd = 0
	r = Pd
	s = dP
	t = Pd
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
	aDp = m.Env.PyObject_SetItem(m, b, Pb, dP)
	a = m.M
	Pc = aDp
	goto pE
pF:
	Pe = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < Pe {
		goto h9
	}
	Pf = Pe + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = Pf
	if Pf != 0 {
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
	Pg = m.G1
	aDq = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[434])))
	aDr = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[84])))
	aDs = m.Env.PyDict_SetItem(m, dQ, aDq, aDr)
	a = m.M
	if aDs < 0 {
		goto ch
	}
	Ph = m.G1
	aDt = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[140])))
	aDu = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[472])))
	aDv = m.Env.PyDict_SetItem(m, dQ, aDt, aDu)
	a = m.M
	if aDv < 0 {
		goto ch
	}
	lT = m.G1
	tm = 0
	aDw = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[473])))
	aDx = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[113])))
	aDy = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[1])))
	aDz = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[474])))
	dR = Fn7994(m, lT+848976, tm, aDw, tm, aDx, aDy, aDz)
	a = m.M
	if dR == tm {
		goto ch
	}
	aDA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dR)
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
	aDB = *(*int32)(unsafe.Add(a, uint32(e)))
	aDC = m.G9
	aDD = m.G1
	Pi = *(*int32)(unsafe.Add(a, uint32(aDD)+uint32(_consts[475])))
	if aDB != aDC {
		goto pG
	}
	aDE = m.Env.PyDict_SetItem(m, b, Pi, dR)
	a = m.M
	Pj = aDE
pH:
	if 0 <= Pj {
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
	Zt = 0
	r = Zt
	s = dQ
	t = Zt
	u = b
	v = tl
	goto b
pG:
	aDF = m.Env.PyObject_SetItem(m, b, Pi, dR)
	a = m.M
	Pj = aDF
	goto pH
pI:
	Pk = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < Pk {
		goto ia
	}
	Pl = Pk + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = Pl
	if Pl != 0 {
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
	Pm = m.G1
	aDG = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[434])))
	aDH = *(*int32)(unsafe.Add(a, uint32(Pm)+uint32(_consts[476])))
	aDI = m.Env.PyDict_SetItem(m, b0, aDG, aDH)
	a = m.M
	if aDI < 0 {
		goto Y
	}
	Pn = m.G1
	aDJ = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[477])))
	aDK = *(*int32)(unsafe.Add(a, uint32(Pn)+uint32(_consts[472])))
	aDL = m.Env.PyDict_SetItem(m, b0, aDJ, aDK)
	a = m.M
	if aDL < 0 {
		goto Y
	}
	Po = m.G1
	aDM = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[140])))
	aDN = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[472])))
	aDO = m.Env.PyDict_SetItem(m, b0, aDM, aDN)
	a = m.M
	if aDO < 0 {
		goto Y
	}
	lW = m.G1
	to = 0
	aDP = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[478])))
	aDQ = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[113])))
	aDR = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[1])))
	aDS = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[479])))
	dS = Fn7994(m, lW+848992, to, aDP, to, aDQ, aDR, aDS)
	a = m.M
	if dS == to {
		goto Y
	}
	aDT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dS)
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
	aDU = *(*int32)(unsafe.Add(a, uint32(e)))
	aDV = m.G9
	aDW = m.G1
	Pp = *(*int32)(unsafe.Add(a, uint32(aDW)+uint32(_consts[480])))
	if aDU != aDV {
		goto pJ
	}
	aDX = m.Env.PyDict_SetItem(m, b, Pp, dS)
	a = m.M
	Pq = aDX
pK:
	if 0 <= Pq {
		goto pL
	}
	Pr = 0
	r = Pr
	s = dS
	t = Pr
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
	aDY = m.Env.PyObject_SetItem(m, b, Pp, dS)
	a = m.M
	Pq = aDY
	goto pK
pL:
	Ps = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < Ps {
		goto ib
	}
	Pt = Ps + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = Pt
	if Pt != 0 {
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
	Pu = m.G1
	aDZ = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[152])))
	aD0 = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[481])))
	aD1 = m.Env.PyDict_SetItem(m, dT, aDZ, aD0)
	a = m.M
	if aD1 < 0 {
		goto ck
	}
	Pv = m.G1
	aD2 = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[140])))
	aD3 = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[102])))
	aD4 = m.Env.PyDict_SetItem(m, dT, aD2, aD3)
	a = m.M
	if aD4 < 0 {
		goto ck
	}
	lY = m.G1
	tq = 0
	aD5 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[482])))
	aD6 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[113])))
	aD7 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[1])))
	aD8 = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[483])))
	dU = Fn7994(m, lY+849008, tq, aD5, tq, aD6, aD7, aD8)
	a = m.M
	if dU == tq {
		goto ck
	}
	aD9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dU)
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
	aEa = *(*int32)(unsafe.Add(a, uint32(e)))
	aEb = m.G9
	aEc = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(aEc)+uint32(_consts[484])))
	if aEa != aEb {
		goto pM
	}
	aEd = m.Env.PyDict_SetItem(m, b, Pw, dU)
	a = m.M
	Px = aEd
pN:
	if 0 <= Px {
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
	Zs = 0
	r = Zs
	s = dT
	t = Zs
	u = b
	v = tp
	goto b
pM:
	aEe = m.Env.PyObject_SetItem(m, b, Pw, dU)
	a = m.M
	Px = aEe
	goto pN
pO:
	Py = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < Py {
		goto ic
	}
	Pz = Py + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = Pz
	if Pz != 0 {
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
	PA = m.G1
	aEf = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[152])))
	aEg = *(*int32)(unsafe.Add(a, uint32(PA)+uint32(_consts[485])))
	aEh = m.Env.PyDict_SetItem(m, dV, aEf, aEg)
	a = m.M
	if aEh < 0 {
		goto cm
	}
	PB = m.G1
	aEi = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[140])))
	aEj = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[102])))
	aEk = m.Env.PyDict_SetItem(m, dV, aEi, aEj)
	a = m.M
	if aEk < 0 {
		goto cm
	}
	l2 = m.G1
	ts = 0
	aEl = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[486])))
	aEm = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[113])))
	aEn = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[1])))
	aEo = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[487])))
	dW = Fn7994(m, l2+849024, ts, aEl, ts, aEm, aEn, aEo)
	a = m.M
	if dW == ts {
		goto cm
	}
	aEp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dW)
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
	aEq = *(*int32)(unsafe.Add(a, uint32(e)))
	aEr = m.G9
	aEs = m.G1
	PC = *(*int32)(unsafe.Add(a, uint32(aEs)+uint32(_consts[488])))
	if aEq != aEr {
		goto pP
	}
	aEt = m.Env.PyDict_SetItem(m, b, PC, dW)
	a = m.M
	PD = aEt
pQ:
	if 0 <= PD {
		goto pR
	}
	PE = 0
	r = PE
	s = dW
	t = PE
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
	aEu = m.Env.PyObject_SetItem(m, b, PC, dW)
	a = m.M
	PD = aEu
	goto pQ
pR:
	PF = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < PF {
		goto id
	}
	PG = PF + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = PG
	if PG != 0 {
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
	PH = m.G1
	aEv = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[152])))
	aEw = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[489])))
	aEx = m.Env.PyDict_SetItem(m, dX, aEv, aEw)
	a = m.M
	if aEx < 0 {
		goto co
	}
	PI = m.G1
	aEy = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[140])))
	aEz = *(*int32)(unsafe.Add(a, uint32(PI)+uint32(_consts[102])))
	aEA = m.Env.PyDict_SetItem(m, dX, aEy, aEz)
	a = m.M
	if aEA < 0 {
		goto co
	}
	l4 = m.G1
	tu = 0
	aEB = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[490])))
	aEC = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[113])))
	aED = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[1])))
	aEE = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[491])))
	dY = Fn7994(m, l4+849040, tu, aEB, tu, aEC, aED, aEE)
	a = m.M
	if dY == tu {
		goto co
	}
	aEF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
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
	aEG = *(*int32)(unsafe.Add(a, uint32(e)))
	aEH = m.G9
	aEI = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(aEI)+uint32(_consts[492])))
	if aEG != aEH {
		goto pS
	}
	aEJ = m.Env.PyDict_SetItem(m, b, PJ, dY)
	a = m.M
	PK = aEJ
pT:
	if 0 <= PK {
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
	Zr = 0
	r = Zr
	s = dX
	t = Zr
	u = b
	v = tt
	goto b
pS:
	aEK = m.Env.PyObject_SetItem(m, b, PJ, dY)
	a = m.M
	PK = aEK
	goto pT
pU:
	PL = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < PL {
		goto ie
	}
	PM = PL + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = PM
	if PM != 0 {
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
	PN = m.G1
	aEL = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[152])))
	aEM = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[493])))
	aEN = m.Env.PyDict_SetItem(m, dZ, aEL, aEM)
	a = m.M
	if aEN < 0 {
		goto cq
	}
	PO = m.G1
	aEO = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[140])))
	aEP = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[102])))
	aEQ = m.Env.PyDict_SetItem(m, dZ, aEO, aEP)
	a = m.M
	if aEQ < 0 {
		goto cq
	}
	l7 = m.G1
	tw = 0
	aER = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[494])))
	aES = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[113])))
	aET = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[1])))
	aEU = *(*int32)(unsafe.Add(a, uint32(l7)+uint32(_consts[495])))
	d0 = Fn7994(m, l7+849056, tw, aER, tw, aES, aET, aEU)
	a = m.M
	if d0 == tw {
		goto cq
	}
	aEV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d0)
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
	aEW = *(*int32)(unsafe.Add(a, uint32(e)))
	aEX = m.G9
	aEY = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(aEY)+uint32(_consts[496])))
	if aEW != aEX {
		goto pV
	}
	aEZ = m.Env.PyDict_SetItem(m, b, PP, d0)
	a = m.M
	PQ = aEZ
pW:
	if 0 <= PQ {
		goto pX
	}
	PR = 0
	r = PR
	s = d0
	t = PR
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
	aE0 = m.Env.PyObject_SetItem(m, b, PP, d0)
	a = m.M
	PQ = aE0
	goto pW
pX:
	PS = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < PS {
		goto ig
	}
	PT = PS + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = PT
	if PT != 0 {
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
	PU = m.G1
	aE1 = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[152])))
	aE2 = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[497])))
	aE3 = m.Env.PyDict_SetItem(m, d1, aE1, aE2)
	a = m.M
	if aE3 < 0 {
		goto cs
	}
	PV = m.G1
	aE4 = *(*int32)(unsafe.Add(a, uint32(PV)+uint32(_consts[140])))
	aE5 = *(*int32)(unsafe.Add(a, uint32(PV)+uint32(_consts[102])))
	aE6 = m.Env.PyDict_SetItem(m, d1, aE4, aE5)
	a = m.M
	if aE6 < 0 {
		goto cs
	}
	l9 = m.G1
	ty = 0
	aE7 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[498])))
	aE8 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[113])))
	aE9 = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[1])))
	aFa = *(*int32)(unsafe.Add(a, uint32(l9)+uint32(_consts[499])))
	d2 = Fn7994(m, l9+849072, ty, aE7, ty, aE8, aE9, aFa)
	a = m.M
	if d2 == ty {
		goto cs
	}
	aFb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d2)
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
	aFc = *(*int32)(unsafe.Add(a, uint32(e)))
	aFd = m.G9
	aFe = m.G1
	PW = *(*int32)(unsafe.Add(a, uint32(aFe)+uint32(_consts[500])))
	if aFc != aFd {
		goto pY
	}
	aFf = m.Env.PyDict_SetItem(m, b, PW, d2)
	a = m.M
	PX = aFf
pZ:
	if 0 <= PX {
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
	Zq = 0
	r = Zq
	s = d1
	t = Zq
	u = b
	v = tx
	goto b
pY:
	aFg = m.Env.PyObject_SetItem(m, b, PW, d2)
	a = m.M
	PX = aFg
	goto pZ
p0:
	PY = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < PY {
		goto ih
	}
	PZ = PY + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = PZ
	if PZ != 0 {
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
	P0 = m.G1
	aFh = *(*int32)(unsafe.Add(a, uint32(P0)+uint32(_consts[501])))
	aFi = *(*int32)(unsafe.Add(a, uint32(P0)+uint32(_consts[502])))
	aFj = m.Env.PyDict_SetItem(m, b1, aFh, aFi)
	a = m.M
	if aFj < 0 {
		goto Z
	}
	P1 = m.G1
	aFk = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[503])))
	aFl = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[504])))
	aFm = m.Env.PyDict_SetItem(m, b1, aFk, aFl)
	a = m.M
	if aFm < 0 {
		goto Z
	}
	P2 = m.G1
	aFn = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[140])))
	aFo = *(*int32)(unsafe.Add(a, uint32(P2)+uint32(_consts[102])))
	aFp = m.Env.PyDict_SetItem(m, b1, aFn, aFo)
	a = m.M
	if aFp < 0 {
		goto Z
	}
	mc = m.G1
	tA = 0
	aFq = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[505])))
	aFr = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[113])))
	aFs = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[1])))
	aFt = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[506])))
	d3 = Fn7994(m, mc+849088, tA, aFq, tA, aFr, aFs, aFt)
	a = m.M
	if d3 == tA {
		goto Z
	}
	aFu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d3)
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
	aFv = *(*int32)(unsafe.Add(a, uint32(e)))
	aFw = m.G9
	aFx = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(aFx)+uint32(_consts[507])))
	if aFv != aFw {
		goto p1
	}
	aFy = m.Env.PyDict_SetItem(m, b, P3, d3)
	a = m.M
	P4 = aFy
p2:
	if 0 <= P4 {
		goto p3
	}
	P5 = 0
	r = P5
	s = d3
	t = P5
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
	aFz = m.Env.PyObject_SetItem(m, b, P3, d3)
	a = m.M
	P4 = aFz
	goto p2
p3:
	P6 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < P6 {
		goto ii
	}
	P7 = P6 + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = P7
	if P7 != 0 {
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
	P8 = m.G1
	aFA = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[501])))
	aFB = *(*int32)(unsafe.Add(a, uint32(P8)+uint32(_consts[502])))
	aFC = m.Env.PyDict_SetItem(m, b2, aFA, aFB)
	a = m.M
	if aFC < 0 {
		goto aa
	}
	P9 = m.G1
	aFD = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[508])))
	aFE = *(*int32)(unsafe.Add(a, uint32(P9)+uint32(_consts[504])))
	aFF = m.Env.PyDict_SetItem(m, b2, aFD, aFE)
	a = m.M
	if aFF < 0 {
		goto aa
	}
	Qa = m.G1
	aFG = *(*int32)(unsafe.Add(a, uint32(Qa)+uint32(_consts[140])))
	aFH = *(*int32)(unsafe.Add(a, uint32(Qa)+uint32(_consts[102])))
	aFI = m.Env.PyDict_SetItem(m, b2, aFG, aFH)
	a = m.M
	if aFI < 0 {
		goto aa
	}
	me = m.G1
	tC = 0
	aFJ = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[509])))
	aFK = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[113])))
	aFL = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[1])))
	aFM = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[510])))
	d4 = Fn7994(m, me+849104, tC, aFJ, tC, aFK, aFL, aFM)
	a = m.M
	if d4 == tC {
		goto aa
	}
	aFN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d4)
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
	aFO = *(*int32)(unsafe.Add(a, uint32(e)))
	aFP = m.G9
	aFQ = m.G1
	Qb = *(*int32)(unsafe.Add(a, uint32(aFQ)+uint32(_consts[511])))
	if aFO != aFP {
		goto p4
	}
	aFR = m.Env.PyDict_SetItem(m, b, Qb, d4)
	a = m.M
	Qc = aFR
p5:
	if 0 <= Qc {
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
	Zp = 0
	r = Zp
	s = b2
	t = Zp
	u = b
	v = tB
	goto b
p4:
	aFS = m.Env.PyObject_SetItem(m, b, Qb, d4)
	a = m.M
	Qc = aFS
	goto p5
p6:
	Qd = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < Qd {
		goto ij
	}
	Qe = Qd + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = Qe
	if Qe != 0 {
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
	Qf = m.G1
	aFT = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[512])))
	aFU = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[513])))
	aFV = m.Env.PyDict_SetItem(m, d5, aFT, aFU)
	a = m.M
	if aFV < 0 {
		goto cw
	}
	Qg = m.G1
	aFW = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[140])))
	aFX = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[168])))
	aFY = m.Env.PyDict_SetItem(m, d5, aFW, aFX)
	a = m.M
	if aFY < 0 {
		goto cw
	}
	mh = m.G1
	tE = 0
	aFZ = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[514])))
	aF0 = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[113])))
	aF1 = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[1])))
	aF2 = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[515])))
	d6 = Fn7994(m, mh+849120, tE, aFZ, tE, aF0, aF1, aF2)
	a = m.M
	if d6 == tE {
		goto cw
	}
	aF3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d6)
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
	aF4 = *(*int32)(unsafe.Add(a, uint32(e)))
	aF5 = m.G9
	aF6 = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(aF6)+uint32(_consts[516])))
	if aF4 != aF5 {
		goto p7
	}
	aF7 = m.Env.PyDict_SetItem(m, b, Qh, d6)
	a = m.M
	Qi = aF7
p8:
	if 0 <= Qi {
		goto p9
	}
	Qj = 0
	r = Qj
	s = d6
	t = Qj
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
	aF8 = m.Env.PyObject_SetItem(m, b, Qh, d6)
	a = m.M
	Qi = aF8
	goto p8
p9:
	Qk = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < Qk {
		goto ik
	}
	Ql = Qk + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = Ql
	if Ql != 0 {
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
	Qm = m.G1
	aF9 = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[152])))
	aGa = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[517])))
	aGb = m.Env.PyDict_SetItem(m, d7, aF9, aGa)
	a = m.M
	if aGb < 0 {
		goto cy
	}
	Qn = m.G1
	aGc = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[140])))
	aGd = *(*int32)(unsafe.Add(a, uint32(Qn)+uint32(_consts[102])))
	aGe = m.Env.PyDict_SetItem(m, d7, aGc, aGd)
	a = m.M
	if aGe < 0 {
		goto cy
	}
	mj = m.G1
	tG = 0
	aGf = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[518])))
	aGg = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[113])))
	aGh = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[1])))
	aGi = *(*int32)(unsafe.Add(a, uint32(mj)+uint32(_consts[519])))
	d8 = Fn7994(m, mj+849136, tG, aGf, tG, aGg, aGh, aGi)
	a = m.M
	if d8 == tG {
		goto cy
	}
	aGj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d8)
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
	aGk = *(*int32)(unsafe.Add(a, uint32(e)))
	aGl = m.G9
	aGm = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(aGm)+uint32(_consts[520])))
	if aGk != aGl {
		goto qa
	}
	aGn = m.Env.PyDict_SetItem(m, b, Qo, d8)
	a = m.M
	Qp = aGn
qb:
	if 0 <= Qp {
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
	Zo = 0
	r = Zo
	s = d7
	t = Zo
	u = b
	v = tF
	goto b
qa:
	aGo = m.Env.PyObject_SetItem(m, b, Qo, d8)
	a = m.M
	Qp = aGo
	goto qb
qc:
	Qq = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < Qq {
		goto il
	}
	Qr = Qq + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = Qr
	if Qr != 0 {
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
	Qs = m.G1
	aGp = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[152])))
	aGq = *(*int32)(unsafe.Add(a, uint32(Qs)+uint32(_consts[521])))
	aGr = m.Env.PyDict_SetItem(m, d9, aGp, aGq)
	a = m.M
	if aGr < 0 {
		goto cA
	}
	Qt = m.G1
	aGs = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[140])))
	aGt = *(*int32)(unsafe.Add(a, uint32(Qt)+uint32(_consts[102])))
	aGu = m.Env.PyDict_SetItem(m, d9, aGs, aGt)
	a = m.M
	if aGu < 0 {
		goto cA
	}
	mm = m.G1
	tI = 0
	aGv = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[522])))
	aGw = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[113])))
	aGx = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[1])))
	aGy = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[523])))
	ea = Fn7994(m, mm+849152, tI, aGv, tI, aGw, aGx, aGy)
	a = m.M
	if ea == tI {
		goto cA
	}
	aGz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ea)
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
	aGA = *(*int32)(unsafe.Add(a, uint32(e)))
	aGB = m.G9
	aGC = m.G1
	Qu = *(*int32)(unsafe.Add(a, uint32(aGC)+uint32(_consts[524])))
	if aGA != aGB {
		goto qd
	}
	aGD = m.Env.PyDict_SetItem(m, b, Qu, ea)
	a = m.M
	Qv = aGD
qe:
	if 0 <= Qv {
		goto qf
	}
	Qw = 0
	r = Qw
	s = ea
	t = Qw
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
	aGE = m.Env.PyObject_SetItem(m, b, Qu, ea)
	a = m.M
	Qv = aGE
	goto qe
qf:
	Qx = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < Qx {
		goto im
	}
	Qy = Qx + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = Qy
	if Qy != 0 {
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
	Qz = m.G1
	aGF = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[152])))
	aGG = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[525])))
	aGH = m.Env.PyDict_SetItem(m, eb, aGF, aGG)
	a = m.M
	if aGH < 0 {
		goto cC
	}
	QA = m.G1
	aGI = *(*int32)(unsafe.Add(a, uint32(QA)+uint32(_consts[140])))
	aGJ = *(*int32)(unsafe.Add(a, uint32(QA)+uint32(_consts[102])))
	aGK = m.Env.PyDict_SetItem(m, eb, aGI, aGJ)
	a = m.M
	if aGK < 0 {
		goto cC
	}
	mo = m.G1
	tK = 0
	aGL = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[526])))
	aGM = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[113])))
	aGN = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[1])))
	aGO = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[527])))
	ec = Fn7994(m, mo+849168, tK, aGL, tK, aGM, aGN, aGO)
	a = m.M
	if ec == tK {
		goto cC
	}
	aGP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ec)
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
	aGQ = *(*int32)(unsafe.Add(a, uint32(e)))
	aGR = m.G9
	aGS = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(aGS)+uint32(_consts[528])))
	if aGQ != aGR {
		goto qg
	}
	aGT = m.Env.PyDict_SetItem(m, b, QB, ec)
	a = m.M
	QC = aGT
qh:
	if 0 <= QC {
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
	Zn = 0
	r = Zn
	s = eb
	t = Zn
	u = b
	v = tJ
	goto b
qg:
	aGU = m.Env.PyObject_SetItem(m, b, QB, ec)
	a = m.M
	QC = aGU
	goto qh
qi:
	QD = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < QD {
		goto in
	}
	QE = QD + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = QE
	if QE != 0 {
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
	QF = m.G1
	aGV = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[152])))
	aGW = *(*int32)(unsafe.Add(a, uint32(QF)+uint32(_consts[529])))
	aGX = m.Env.PyDict_SetItem(m, ed, aGV, aGW)
	a = m.M
	if aGX < 0 {
		goto cE
	}
	QG = m.G1
	aGY = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[140])))
	aGZ = *(*int32)(unsafe.Add(a, uint32(QG)+uint32(_consts[102])))
	aG0 = m.Env.PyDict_SetItem(m, ed, aGY, aGZ)
	a = m.M
	if aG0 < 0 {
		goto cE
	}
	mr = m.G1
	tM = 0
	aG1 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[530])))
	aG2 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[113])))
	aG3 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[1])))
	aG4 = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[531])))
	ee = Fn7994(m, mr+849184, tM, aG1, tM, aG2, aG3, aG4)
	a = m.M
	if ee == tM {
		goto cE
	}
	aG5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ee)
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
	aG6 = *(*int32)(unsafe.Add(a, uint32(e)))
	aG7 = m.G9
	aG8 = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(aG8)+uint32(_consts[459])))
	if aG6 != aG7 {
		goto qj
	}
	aG9 = m.Env.PyDict_SetItem(m, b, QH, ee)
	a = m.M
	QI = aG9
qk:
	if 0 <= QI {
		goto ql
	}
	QJ = 0
	r = QJ
	s = ee
	t = QJ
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
	aHa = m.Env.PyObject_SetItem(m, b, QH, ee)
	a = m.M
	QI = aHa
	goto qk
ql:
	QK = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < QK {
		goto io
	}
	QL = QK + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = QL
	if QL != 0 {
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
	QM = m.G1
	aHb = *(*int32)(unsafe.Add(a, uint32(QM)+uint32(_consts[152])))
	aHc = *(*int32)(unsafe.Add(a, uint32(QM)+uint32(_consts[532])))
	aHd = m.Env.PyDict_SetItem(m, ef, aHb, aHc)
	a = m.M
	if aHd < 0 {
		goto cG
	}
	QN = m.G1
	aHe = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[140])))
	aHf = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[102])))
	aHg = m.Env.PyDict_SetItem(m, ef, aHe, aHf)
	a = m.M
	if aHg < 0 {
		goto cG
	}
	mt = m.G1
	tO = 0
	aHh = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[533])))
	aHi = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[113])))
	aHj = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[1])))
	aHk = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[534])))
	eg = Fn7994(m, mt+849200, tO, aHh, tO, aHi, aHj, aHk)
	a = m.M
	if eg == tO {
		goto cG
	}
	aHl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eg)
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
	aHm = *(*int32)(unsafe.Add(a, uint32(e)))
	aHn = m.G9
	aHo = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(aHo)+uint32(_consts[535])))
	if aHm != aHn {
		goto qm
	}
	aHp = m.Env.PyDict_SetItem(m, b, QO, eg)
	a = m.M
	QP = aHp
qn:
	if 0 <= QP {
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
	Zm = 0
	r = Zm
	s = ef
	t = Zm
	u = b
	v = tN
	goto b
qm:
	aHq = m.Env.PyObject_SetItem(m, b, QO, eg)
	a = m.M
	QP = aHq
	goto qn
qo:
	QQ = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < QQ {
		goto ip
	}
	QR = QQ + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = QR
	if QR != 0 {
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
	QS = m.G1
	aHr = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[152])))
	aHs = *(*int32)(unsafe.Add(a, uint32(QS)+uint32(_consts[536])))
	aHt = m.Env.PyDict_SetItem(m, eh, aHr, aHs)
	a = m.M
	if aHt < 0 {
		goto cI
	}
	QT = m.G1
	aHu = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[140])))
	aHv = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[102])))
	aHw = m.Env.PyDict_SetItem(m, eh, aHu, aHv)
	a = m.M
	if aHw < 0 {
		goto cI
	}
	mw = m.G1
	tQ = 0
	aHx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[537])))
	aHy = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[113])))
	aHz = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[1])))
	aHA = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[538])))
	ei = Fn7994(m, mw+849216, tQ, aHx, tQ, aHy, aHz, aHA)
	a = m.M
	if ei == tQ {
		goto cI
	}
	aHB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ei)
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
	aHC = *(*int32)(unsafe.Add(a, uint32(e)))
	aHD = m.G9
	aHE = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(aHE)+uint32(_consts[539])))
	if aHC != aHD {
		goto qp
	}
	aHF = m.Env.PyDict_SetItem(m, b, QU, ei)
	a = m.M
	QV = aHF
qq:
	if 0 <= QV {
		goto qr
	}
	QW = 0
	r = QW
	s = ei
	t = QW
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
	aHG = m.Env.PyObject_SetItem(m, b, QU, ei)
	a = m.M
	QV = aHG
	goto qq
qr:
	QX = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < QX {
		goto iq
	}
	QY = QX + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = QY
	if QY != 0 {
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
	QZ = m.G1
	aHH = *(*int32)(unsafe.Add(a, uint32(QZ)+uint32(_consts[152])))
	aHI = *(*int32)(unsafe.Add(a, uint32(QZ)+uint32(_consts[540])))
	aHJ = m.Env.PyDict_SetItem(m, ej, aHH, aHI)
	a = m.M
	if aHJ < 0 {
		goto cK
	}
	Q0 = m.G1
	aHK = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[140])))
	aHL = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[102])))
	aHM = m.Env.PyDict_SetItem(m, ej, aHK, aHL)
	a = m.M
	if aHM < 0 {
		goto cK
	}
	my = m.G1
	tS = 0
	aHN = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[541])))
	aHO = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[113])))
	aHP = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[1])))
	aHQ = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[542])))
	ek = Fn7994(m, my+849232, tS, aHN, tS, aHO, aHP, aHQ)
	a = m.M
	if ek == tS {
		goto cK
	}
	aHR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ek)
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
	aHS = *(*int32)(unsafe.Add(a, uint32(e)))
	aHT = m.G9
	aHU = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(aHU)+uint32(_consts[543])))
	if aHS != aHT {
		goto qs
	}
	aHV = m.Env.PyDict_SetItem(m, b, Q1, ek)
	a = m.M
	Q2 = aHV
qt:
	if 0 <= Q2 {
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
	Zl = 0
	r = Zl
	s = ej
	t = Zl
	u = b
	v = tR
	goto b
qs:
	aHW = m.Env.PyObject_SetItem(m, b, Q1, ek)
	a = m.M
	Q2 = aHW
	goto qt
qu:
	Q3 = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < Q3 {
		goto ir
	}
	Q4 = Q3 + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = Q4
	if Q4 != 0 {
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
	Q5 = m.G1
	aHX = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[152])))
	aHY = *(*int32)(unsafe.Add(a, uint32(Q5)+uint32(_consts[544])))
	aHZ = m.Env.PyDict_SetItem(m, el, aHX, aHY)
	a = m.M
	if aHZ < 0 {
		goto cM
	}
	Q6 = m.G1
	aH0 = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[140])))
	aH1 = *(*int32)(unsafe.Add(a, uint32(Q6)+uint32(_consts[102])))
	aH2 = m.Env.PyDict_SetItem(m, el, aH0, aH1)
	a = m.M
	if aH2 < 0 {
		goto cM
	}
	mB = m.G1
	tU = 0
	aH3 = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[545])))
	aH4 = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[113])))
	aH5 = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[1])))
	aH6 = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[546])))
	em = Fn7994(m, mB+849248, tU, aH3, tU, aH4, aH5, aH6)
	a = m.M
	if em == tU {
		goto cM
	}
	aH7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, em)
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
	aH8 = *(*int32)(unsafe.Add(a, uint32(e)))
	aH9 = m.G9
	aIa = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(aIa)+uint32(_consts[547])))
	if aH8 != aH9 {
		goto qv
	}
	aIb = m.Env.PyDict_SetItem(m, b, Q7, em)
	a = m.M
	Q8 = aIb
qw:
	if 0 <= Q8 {
		goto qx
	}
	Q9 = 0
	r = Q9
	s = em
	t = Q9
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
	aIc = m.Env.PyObject_SetItem(m, b, Q7, em)
	a = m.M
	Q8 = aIc
	goto qw
qx:
	Ra = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < Ra {
		goto is
	}
	Rb = Ra + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = Rb
	if Rb != 0 {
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
	Rc = m.G1
	aId = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[152])))
	aIe = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[548])))
	aIf = m.Env.PyDict_SetItem(m, en, aId, aIe)
	a = m.M
	if aIf < 0 {
		goto cO
	}
	Rd = m.G1
	aIg = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[140])))
	aIh = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[102])))
	aIi = m.Env.PyDict_SetItem(m, en, aIg, aIh)
	a = m.M
	if aIi < 0 {
		goto cO
	}
	mD = m.G1
	tW = 0
	aIj = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[549])))
	aIk = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[113])))
	aIl = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[1])))
	aIm = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[550])))
	eo = Fn7994(m, mD+849264, tW, aIj, tW, aIk, aIl, aIm)
	a = m.M
	if eo == tW {
		goto cO
	}
	aIn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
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
	aIo = *(*int32)(unsafe.Add(a, uint32(e)))
	aIp = m.G9
	aIq = m.G1
	Re = *(*int32)(unsafe.Add(a, uint32(aIq)+uint32(_consts[551])))
	if aIo != aIp {
		goto qy
	}
	aIr = m.Env.PyDict_SetItem(m, b, Re, eo)
	a = m.M
	Rf = aIr
qz:
	if 0 <= Rf {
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
	Zk = 0
	r = Zk
	s = en
	t = Zk
	u = b
	v = tV
	goto b
qy:
	aIs = m.Env.PyObject_SetItem(m, b, Re, eo)
	a = m.M
	Rf = aIs
	goto qz
qA:
	Rg = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < Rg {
		goto it
	}
	Rh = Rg + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = Rh
	if Rh != 0 {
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
	Ri = m.G1
	aIt = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[152])))
	aIu = *(*int32)(unsafe.Add(a, uint32(Ri)+uint32(_consts[552])))
	aIv = m.Env.PyDict_SetItem(m, ep, aIt, aIu)
	a = m.M
	if aIv < 0 {
		goto cQ
	}
	Rj = m.G1
	aIw = *(*int32)(unsafe.Add(a, uint32(Rj)+uint32(_consts[140])))
	aIx = *(*int32)(unsafe.Add(a, uint32(Rj)+uint32(_consts[553])))
	aIy = m.Env.PyDict_SetItem(m, ep, aIw, aIx)
	a = m.M
	if aIy < 0 {
		goto cQ
	}
	mG = m.G1
	tY = 0
	aIz = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[554])))
	aIA = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[113])))
	aIB = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[1])))
	aIC = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[555])))
	eq = Fn7994(m, mG+849280, tY, aIz, tY, aIA, aIB, aIC)
	a = m.M
	if eq == tY {
		goto cQ
	}
	aID = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eq)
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
	aIE = *(*int32)(unsafe.Add(a, uint32(e)))
	aIF = m.G9
	aIG = m.G1
	Rk = *(*int32)(unsafe.Add(a, uint32(aIG)+uint32(_consts[556])))
	if aIE != aIF {
		goto qB
	}
	aIH = m.Env.PyDict_SetItem(m, b, Rk, eq)
	a = m.M
	Rl = aIH
qC:
	if 0 <= Rl {
		goto qD
	}
	Rm = 0
	r = Rm
	s = eq
	t = Rm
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
	aII = m.Env.PyObject_SetItem(m, b, Rk, eq)
	a = m.M
	Rl = aII
	goto qC
qD:
	Rn = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < Rn {
		goto iu
	}
	Ro = Rn + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = Ro
	if Ro != 0 {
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
	Rp = m.G1
	aIJ = *(*int32)(unsafe.Add(a, uint32(Rp)+uint32(_consts[152])))
	aIK = *(*int32)(unsafe.Add(a, uint32(Rp)+uint32(_consts[557])))
	aIL = m.Env.PyDict_SetItem(m, er, aIJ, aIK)
	a = m.M
	if aIL < 0 {
		goto cS
	}
	Rq = m.G1
	aIM = *(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[140])))
	aIN = *(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[102])))
	aIO = m.Env.PyDict_SetItem(m, er, aIM, aIN)
	a = m.M
	if aIO < 0 {
		goto cS
	}
	mI = m.G1
	t0 = 0
	aIP = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[558])))
	aIQ = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[113])))
	aIR = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[1])))
	aIS = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[559])))
	es = Fn7994(m, mI+849296, t0, aIP, t0, aIQ, aIR, aIS)
	a = m.M
	if es == t0 {
		goto cS
	}
	aIT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, es)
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
	aIU = *(*int32)(unsafe.Add(a, uint32(e)))
	aIV = m.G9
	aIW = m.G1
	Rr = *(*int32)(unsafe.Add(a, uint32(aIW)+uint32(_consts[560])))
	if aIU != aIV {
		goto qE
	}
	aIX = m.Env.PyDict_SetItem(m, b, Rr, es)
	a = m.M
	Rs = aIX
qF:
	if 0 <= Rs {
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
	Zj = 0
	r = Zj
	s = er
	t = Zj
	u = b
	v = tZ
	goto b
qE:
	aIY = m.Env.PyObject_SetItem(m, b, Rr, es)
	a = m.M
	Rs = aIY
	goto qF
qG:
	Rt = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < Rt {
		goto iv
	}
	Ru = Rt + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = Ru
	if Ru != 0 {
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
	Rv = m.G1
	aIZ = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[435])))
	aI0 = *(*int32)(unsafe.Add(a, uint32(Rv)+uint32(_consts[168])))
	aI1 = m.Env.PyDict_SetItem(m, et, aIZ, aI0)
	a = m.M
	if aI1 < 0 {
		goto cU
	}
	Rw = m.G1
	aI2 = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[140])))
	aI3 = *(*int32)(unsafe.Add(a, uint32(Rw)+uint32(_consts[168])))
	aI4 = m.Env.PyDict_SetItem(m, et, aI2, aI3)
	a = m.M
	if aI4 < 0 {
		goto cU
	}
	mL = m.G1
	t2 = 0
	aI5 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[561])))
	aI6 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[113])))
	aI7 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[1])))
	aI8 = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[562])))
	eu = Fn7994(m, mL+849312, t2, aI5, t2, aI6, aI7, aI8)
	a = m.M
	if eu == t2 {
		goto cU
	}
	aI9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eu)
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
	aJa = *(*int32)(unsafe.Add(a, uint32(e)))
	aJb = m.G9
	aJc = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(aJc)+uint32(_consts[563])))
	if aJa != aJb {
		goto qH
	}
	aJd = m.Env.PyDict_SetItem(m, b, Rx, eu)
	a = m.M
	Ry = aJd
qI:
	if 0 <= Ry {
		goto qJ
	}
	Rz = 0
	r = Rz
	s = eu
	t = Rz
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
	aJe = m.Env.PyObject_SetItem(m, b, Rx, eu)
	a = m.M
	Ry = aJe
	goto qI
qJ:
	RA = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < RA {
		goto iw
	}
	RB = RA + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = RB
	if RB != 0 {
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
	RC = m.G1
	aJf = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[152])))
	aJg = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[85])))
	aJh = m.Env.PyDict_SetItem(m, ev, aJf, aJg)
	a = m.M
	if aJh < 0 {
		goto cW
	}
	RD = m.G1
	aJi = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[140])))
	aJj = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[472])))
	aJk = m.Env.PyDict_SetItem(m, ev, aJi, aJj)
	a = m.M
	if aJk < 0 {
		goto cW
	}
	mN = m.G1
	t4 = 0
	aJl = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[564])))
	aJm = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[113])))
	aJn = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[1])))
	aJo = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[565])))
	ew = Fn7994(m, mN+849328, t4, aJl, t4, aJm, aJn, aJo)
	a = m.M
	if ew == t4 {
		goto cW
	}
	aJp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ew)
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
	aJq = *(*int32)(unsafe.Add(a, uint32(e)))
	aJr = m.G9
	aJs = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(aJs)+uint32(_consts[566])))
	if aJq != aJr {
		goto qK
	}
	aJt = m.Env.PyDict_SetItem(m, b, RE, ew)
	a = m.M
	RF = aJt
qL:
	if 0 <= RF {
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
	Zi = 0
	r = Zi
	s = ev
	t = Zi
	u = b
	v = t3
	goto b
qK:
	aJu = m.Env.PyObject_SetItem(m, b, RE, ew)
	a = m.M
	RF = aJu
	goto qL
qM:
	RG = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < RG {
		goto ix
	}
	RH = RG + -1
	*(*int32)(unsafe.Add(a, uint32(ew))) = RH
	if RH != 0 {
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
	RI = m.G1
	aJv = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[435])))
	aJw = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[168])))
	aJx = m.Env.PyDict_SetItem(m, ex, aJv, aJw)
	a = m.M
	if aJx < 0 {
		goto cY
	}
	RJ = m.G1
	aJy = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[140])))
	aJz = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[168])))
	aJA = m.Env.PyDict_SetItem(m, ex, aJy, aJz)
	a = m.M
	if aJA < 0 {
		goto cY
	}
	mQ = m.G1
	t6 = 0
	aJB = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[567])))
	aJC = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[113])))
	aJD = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[1])))
	aJE = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[568])))
	ey = Fn7994(m, mQ+849344, t6, aJB, t6, aJC, aJD, aJE)
	a = m.M
	if ey == t6 {
		goto cY
	}
	aJF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ey)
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
	aJG = *(*int32)(unsafe.Add(a, uint32(e)))
	aJH = m.G9
	aJI = m.G1
	RK = *(*int32)(unsafe.Add(a, uint32(aJI)+uint32(_consts[569])))
	if aJG != aJH {
		goto qN
	}
	aJJ = m.Env.PyDict_SetItem(m, b, RK, ey)
	a = m.M
	RL = aJJ
qO:
	if 0 <= RL {
		goto qP
	}
	RM = 0
	r = RM
	s = ey
	t = RM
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
	aJK = m.Env.PyObject_SetItem(m, b, RK, ey)
	a = m.M
	RL = aJK
	goto qO
qP:
	RN = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < RN {
		goto iy
	}
	RO = RN + -1
	*(*int32)(unsafe.Add(a, uint32(ey))) = RO
	if RO != 0 {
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
	RP = m.G1
	aJL = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[570])))
	aJM = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[122])))
	aJN = m.Env.PyDict_SetItem(m, ez, aJL, aJM)
	a = m.M
	if aJN < 0 {
		goto c0
	}
	RQ = m.G1
	aJO = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[140])))
	aJP = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[120])))
	aJQ = m.Env.PyDict_SetItem(m, ez, aJO, aJP)
	a = m.M
	if aJQ < 0 {
		goto c0
	}
	mS = m.G1
	t8 = 0
	aJR = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[571])))
	aJS = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[113])))
	aJT = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[1])))
	aJU = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[572])))
	eA = Fn7994(m, mS+849360, t8, aJR, t8, aJS, aJT, aJU)
	a = m.M
	if eA == t8 {
		goto c0
	}
	aJV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eA)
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
	aJW = *(*int32)(unsafe.Add(a, uint32(e)))
	aJX = m.G9
	aJY = m.G1
	RR = *(*int32)(unsafe.Add(a, uint32(aJY)+uint32(_consts[573])))
	if aJW != aJX {
		goto qQ
	}
	aJZ = m.Env.PyDict_SetItem(m, b, RR, eA)
	a = m.M
	RS = aJZ
qR:
	if 0 <= RS {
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
	Zh = 0
	r = Zh
	s = ez
	t = Zh
	u = b
	v = t7
	goto b
qQ:
	aJ0 = m.Env.PyObject_SetItem(m, b, RR, eA)
	a = m.M
	RS = aJ0
	goto qR
qS:
	RT = *(*int32)(unsafe.Add(a, uint32(eA)))
	if 1073741823 < RT {
		goto iz
	}
	RU = RT + -1
	*(*int32)(unsafe.Add(a, uint32(eA))) = RU
	if RU != 0 {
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
	RV = m.G1
	aJ1 = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[574])))
	aJ2 = *(*int32)(unsafe.Add(a, uint32(RV)+uint32(_consts[119])))
	aJ3 = m.Env.PyDict_SetItem(m, eB, aJ1, aJ2)
	a = m.M
	if aJ3 < 0 {
		goto c2
	}
	RW = m.G1
	aJ4 = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[140])))
	aJ5 = *(*int32)(unsafe.Add(a, uint32(RW)+uint32(_consts[575])))
	aJ6 = m.Env.PyDict_SetItem(m, eB, aJ4, aJ5)
	a = m.M
	if aJ6 < 0 {
		goto c2
	}
	mV = m.G1
	ua = 0
	aJ7 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[576])))
	aJ8 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[113])))
	aJ9 = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[1])))
	aKa = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[577])))
	eC = Fn7994(m, mV+849376, ua, aJ7, ua, aJ8, aJ9, aKa)
	a = m.M
	if eC == ua {
		goto c2
	}
	aKb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eC)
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
	aKc = *(*int32)(unsafe.Add(a, uint32(e)))
	aKd = m.G9
	aKe = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(aKe)+uint32(_consts[578])))
	if aKc != aKd {
		goto qT
	}
	aKf = m.Env.PyDict_SetItem(m, b, RX, eC)
	a = m.M
	RY = aKf
qU:
	if 0 <= RY {
		goto qV
	}
	RZ = 0
	r = RZ
	s = eC
	t = RZ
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
	aKg = m.Env.PyObject_SetItem(m, b, RX, eC)
	a = m.M
	RY = aKg
	goto qU
qV:
	R0 = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < R0 {
		goto iA
	}
	R1 = R0 + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = R1
	if R1 != 0 {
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
	Zg = 0
	r = Zg
	s = eD
	t = Zg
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
	Zf = 0
	r = Zf
	s = eH
	t = Zf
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
	Ze = 0
	fX = Ze
	fY = Q
	fZ = Ze
	f0 = b
	f1 = ir
	f2 = is
	goto A
ab:
	ir = ap
	is = 2593
	goto G
u:
	Zd = 0
	fX = Zd
	fY = Q
	fZ = Zd
	f0 = b
	f1 = aT
	f2 = aU
	goto A
ac:
	aT = 0
	aU = qw
	goto u
c8:
	Zc = 0
	r = Zc
	s = eK
	t = Zc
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
	Zb = 0
	r = Zb
	s = b3
	t = Zb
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
	Za = 0
	r = Za
	s = b5
	t = Za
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
	Y9 = 0
	r = Y9
	s = eS
	t = Y9
	u = b
	v = 2706
	goto b
B:
	af = aa
	ag = 2727
	goto l
iC:
	Y8 = 0
	fh = d
	fi = c
	fj = Y4
	fk = Y5
	fl = Y8
	fm = Y8
	fn = Y6
	fo = Y7
	goto D
r:
	Y3 = 0
	Y4 = Y3
	Y5 = Y3
	Y6 = aG
	Y7 = aH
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
	aG = Y2
	aH = 2981
	goto r
iF:
	Y4 = 0
	Y5 = fJ
	Y6 = Y1
	Y7 = 2981
	goto iC
iG:
	uZ = 0
	fX = uZ
	fY = fJ
	fZ = uZ
	f0 = Y0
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
	YZ = 0
	r = YZ
	s = fL
	t = YZ
	u = O
	v = 3067
	goto b
qW:
	R2 = m.G1
	aKh = *(*int32)(unsafe.Add(a, uint32(R2)+uint32(_consts[459])))
	aKi = *(*int32)(unsafe.Add(a, uint32(R2)+uint32(_consts[102])))
	aKj = m.Env.PyDict_SetItem(m, eD, aKh, aKi)
	a = m.M
	if aKj < 0 {
		goto c5
	}
	R3 = m.G1
	aKk = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[140])))
	aKl = *(*int32)(unsafe.Add(a, uint32(R3)+uint32(_consts[102])))
	aKm = m.Env.PyDict_SetItem(m, eD, aKk, aKl)
	a = m.M
	if aKm < 0 {
		goto c5
	}
	mX = m.G1
	ud = 0
	aKn = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[579])))
	aKo = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[113])))
	aKp = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[1])))
	aKq = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[580])))
	eE = Fn7994(m, mX+849392, ud, aKn, ud, aKo, aKp, aKq)
	a = m.M
	if eE == ud {
		goto c5
	}
	aKr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eE)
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
	aKs = *(*int32)(unsafe.Add(a, uint32(e)))
	aKt = m.G9
	aKu = m.G1
	R4 = *(*int32)(unsafe.Add(a, uint32(aKu)+uint32(_consts[581])))
	if aKs != aKt {
		goto qX
	}
	aKv = m.Env.PyDict_SetItem(m, b, R4, eE)
	a = m.M
	R5 = aKv
qY:
	if 0 <= R5 {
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
	aKw = m.Env.PyObject_SetItem(m, b, R4, eE)
	a = m.M
	R5 = aKw
	goto qY
qZ:
	R6 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < R6 {
		goto iI
	}
	R7 = R6 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = R7
	if R7 != 0 {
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
	R8 = m.G1
	aKx = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[582])))
	aKy = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[121])))
	aKz = m.Env.PyDict_SetItem(m, eF, aKx, aKy)
	a = m.M
	if aKz < 0 {
		goto c6
	}
	R9 = m.G1
	aKA = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[140])))
	aKB = *(*int32)(unsafe.Add(a, uint32(R9)+uint32(_consts[553])))
	aKC = m.Env.PyDict_SetItem(m, eF, aKA, aKB)
	a = m.M
	if aKC < 0 {
		goto c6
	}
	m0 = m.G1
	uf = 0
	aKD = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[583])))
	aKE = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[113])))
	aKF = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[1])))
	aKG = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[584])))
	eG = Fn7994(m, m0+849408, uf, aKD, uf, aKE, aKF, aKG)
	a = m.M
	if eG == uf {
		goto c6
	}
	aKH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eG)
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
	aKI = *(*int32)(unsafe.Add(a, uint32(e)))
	aKJ = m.G9
	aKK = m.G1
	Sa = *(*int32)(unsafe.Add(a, uint32(aKK)+uint32(_consts[585])))
	if aKI != aKJ {
		goto q0
	}
	aKL = m.Env.PyDict_SetItem(m, b, Sa, eG)
	a = m.M
	Sb = aKL
q1:
	if 0 <= Sb {
		goto q2
	}
	Sc = 0
	r = Sc
	s = eG
	t = Sc
	u = b
	v = ue
	goto b
q0:
	aKM = m.Env.PyObject_SetItem(m, b, Sa, eG)
	a = m.M
	Sb = aKM
	goto q1
q2:
	Sd = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < Sd {
		goto iJ
	}
	Se = Sd + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = Se
	if Se != 0 {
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
	Sf = m.G1
	aKN = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[586])))
	aKO = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[101])))
	aKP = m.Env.PyDict_SetItem(m, eH, aKN, aKO)
	a = m.M
	if aKP < 0 {
		goto c7
	}
	Sg = m.G1
	aKQ = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[140])))
	aKR = *(*int32)(unsafe.Add(a, uint32(Sg)+uint32(_consts[101])))
	aKS = m.Env.PyDict_SetItem(m, eH, aKQ, aKR)
	a = m.M
	if aKS < 0 {
		goto c7
	}
	m2 = m.G1
	uh = 0
	aKT = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[587])))
	aKU = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[113])))
	aKV = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[1])))
	aKW = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[588])))
	eI = Fn7994(m, m2+849424, uh, aKT, uh, aKU, aKV, aKW)
	a = m.M
	if eI == uh {
		goto c7
	}
	aKX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eI)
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
	aKY = *(*int32)(unsafe.Add(a, uint32(e)))
	aKZ = m.G9
	aK0 = m.G1
	Sh = *(*int32)(unsafe.Add(a, uint32(aK0)+uint32(_consts[589])))
	if aKY != aKZ {
		goto q3
	}
	aK1 = m.Env.PyDict_SetItem(m, b, Sh, eI)
	a = m.M
	Si = aK1
q4:
	if 0 <= Si {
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
	aK2 = m.Env.PyObject_SetItem(m, b, Sh, eI)
	a = m.M
	Si = aK2
	goto q4
q5:
	Sj = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < Sj {
		goto iK
	}
	Sk = Sj + -1
	*(*int32)(unsafe.Add(a, uint32(eI))) = Sk
	if Sk != 0 {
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
	Sl = m.G1
	aK3 = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[459])))
	aK4 = *(*int32)(unsafe.Add(a, uint32(Sl)+uint32(_consts[102])))
	aK5 = m.Env.PyDict_SetItem(m, a5, aK3, aK4)
	a = m.M
	if aK5 < 0 {
		goto M
	}
	Sm = m.G1
	aK6 = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[49])))
	aK7 = *(*int32)(unsafe.Add(a, uint32(Sm)+uint32(_consts[47])))
	aK8 = m.Env.PyDict_SetItem(m, a5, aK6, aK7)
	a = m.M
	if aK8 < 0 {
		goto M
	}
	Sn = m.G1
	aK9 = *(*int32)(unsafe.Add(a, uint32(Sn)+uint32(_consts[590])))
	aLa = *(*int32)(unsafe.Add(a, uint32(Sn)+uint32(_consts[591])))
	aLb = m.Env.PyDict_SetItem(m, a5, aK9, aLa)
	a = m.M
	if aLb < 0 {
		goto M
	}
	So = m.G1
	aLc = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[140])))
	aLd = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[171])))
	aLe = m.Env.PyDict_SetItem(m, a5, aLc, aLd)
	a = m.M
	if aLe < 0 {
		goto M
	}
	m5 = m.G1
	uj = 0
	aLf = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[592])))
	aLg = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[113])))
	aLh = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[1])))
	aLi = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[593])))
	eJ = Fn7994(m, m5+849440, uj, aLf, uj, aLg, aLh, aLi)
	a = m.M
	if eJ == uj {
		goto M
	}
	aLj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eJ)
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
	aLk = *(*int32)(unsafe.Add(a, uint32(e)))
	aLl = m.G9
	aLm = m.G1
	Sp = *(*int32)(unsafe.Add(a, uint32(aLm)+uint32(_consts[594])))
	if aLk != aLl {
		goto q6
	}
	aLn = m.Env.PyDict_SetItem(m, b, Sp, eJ)
	a = m.M
	Sq = aLn
q7:
	if 0 <= Sq {
		goto q8
	}
	Sr = 0
	r = Sr
	s = eJ
	t = Sr
	u = b
	v = ui
	goto b
q6:
	aLo = m.Env.PyObject_SetItem(m, b, Sp, eJ)
	a = m.M
	Sq = aLo
	goto q7
q8:
	Ss = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < Ss {
		goto iL
	}
	St = Ss + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = St
	if St != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
iL:
	m7 = m.G1
	aLp = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[4])))
	aLq = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[595])))
	aLr = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[596])))
	aLs = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[113])))
	aLt = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[597])))
	Q = Fn7991(m, 0, aLp, aLq, aLr, aLs, aLt)
	a = m.M
	if Q == 0 {
		af = b
		ag = 2585
		goto l
	}
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		Su = 0
		r = Su
		s = Q
		t = Su
		u = b
		v = 2593
		goto b
	}
	Sv = m.G1
	aLu = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[598])))
	aLv = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[599])))
	aLw = m.Env.PyDict_SetItem(m, ap, aLu, aLv)
	a = m.M
	if aLw < 0 {
		goto ab
	}
	Sw = m.G1
	aLx = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[600])))
	aLy = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[601])))
	aLz = m.Env.PyDict_SetItem(m, ap, aLx, aLy)
	a = m.M
	if aLz < 0 {
		goto ab
	}
	Sx = m.G1
	aLA = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[602])))
	aLB = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[603])))
	aLC = m.Env.PyDict_SetItem(m, ap, aLA, aLB)
	a = m.M
	if aLC < 0 {
		goto ab
	}
	Sy = m.G1
	aLD = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[604])))
	aLE = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[605])))
	aLF = m.Env.PyDict_SetItem(m, ap, aLD, aLE)
	a = m.M
	if aLF < 0 {
		goto ab
	}
	Sz = m.G1
	aLG = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[606])))
	aLH = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[607])))
	aLI = m.Env.PyDict_SetItem(m, ap, aLG, aLH)
	a = m.M
	if !(0 <= aLI) {
		aT = ap
		aU = 2593
		goto u
	}
	aLJ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aLK = m.G9
	aLL = m.G1
	SA = *(*int32)(unsafe.Add(a, uint32(aLL)+uint32(_consts[608])))
	if aLJ != aLK {
		goto q9
	}
	aLM = m.Env.PyDict_SetItem(m, Q, SA, ap)
	a = m.M
	SB = aLM
ra:
	if 0 <= SB {
		goto rb
	}
	aT = ap
	aU = 2592
	goto u
q9:
	aLN = m.Env.PyObject_SetItem(m, Q, SA, ap)
	a = m.M
	SB = aLN
	goto ra
rb:
	SC = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < SC {
		goto iM
	}
	SD = SC + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = SD
	if SD != 0 {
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
	SE = m.G1
	aLO = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[609])))
	aLP = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[610])))
	aLQ = m.Env.PyDict_SetItem(m, a6, aLO, aLP)
	a = m.M
	if aLQ < 0 {
		ir = a6
		is = uk
		goto G
	}
	SF = m.G1
	aLR = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[611])))
	aLS = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[612])))
	aLT = m.Env.PyDict_SetItem(m, a6, aLR, aLS)
	a = m.M
	if aLT < 0 {
		aT = a6
		aU = uk
		goto u
	}
	aLU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aLV = m.G9
	aLW = m.G1
	SG = *(*int32)(unsafe.Add(a, uint32(aLW)+uint32(_consts[613])))
	if aLU != aLV {
		goto rc
	}
	aLX = m.Env.PyDict_SetItem(m, Q, SG, a6)
	a = m.M
	SH = aLX
rd:
	if 0 <= SH {
		goto re
	}
	aT = a6
	aU = 2599
	goto u
rc:
	aLY = m.Env.PyObject_SetItem(m, Q, SG, a6)
	a = m.M
	SH = aLY
	goto rd
re:
	SI = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < SI {
		goto iN
	}
	SJ = SI + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = SJ
	if SJ != 0 {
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
	SK = m.G1
	aLZ = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[609])))
	aL0 = *(*int32)(unsafe.Add(a, uint32(SK)+uint32(_consts[610])))
	aL1 = m.Env.PyDict_SetItem(m, aF, aLZ, aL0)
	a = m.M
	if aL1 < 0 {
		ir = aF
		is = qa
		goto G
	}
	SL = m.G1
	aL2 = *(*int32)(unsafe.Add(a, uint32(SL)+uint32(_consts[611])))
	aL3 = *(*int32)(unsafe.Add(a, uint32(SL)+uint32(_consts[612])))
	aL4 = m.Env.PyDict_SetItem(m, aF, aL2, aL3)
	a = m.M
	if aL4 < 0 {
		ir = aF
		is = qa
		goto G
	}
	aL5 = m.G1
	SM = *(*int32)(unsafe.Add(a, uint32(aL5)+uint32(_consts[614])))
	aL6 = m.Env.PyDict_SetItem(m, aF, SM, SM)
	a = m.M
	if aL6 < 0 {
		aT = aF
		aU = qa
		goto u
	}
	aL7 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aL8 = m.G9
	aL9 = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(aL9)+uint32(_consts[615])))
	if aL7 != aL8 {
		goto rf
	}
	aMa = m.Env.PyDict_SetItem(m, Q, SN, aF)
	a = m.M
	SO = aMa
rg:
	if 0 <= SO {
		goto rh
	}
	aT = aF
	aU = 2603
	goto u
rf:
	aMb = m.Env.PyObject_SetItem(m, Q, SN, aF)
	a = m.M
	SO = aMb
	goto rg
rh:
	SP = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < SP {
		goto iO
	}
	SQ = SP + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = SQ
	if SQ != 0 {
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
	SR = m.G1
	aMc = *(*int32)(unsafe.Add(a, uint32(SR)+uint32(_consts[609])))
	aMd = *(*int32)(unsafe.Add(a, uint32(SR)+uint32(_consts[616])))
	aMe = m.Env.PyDict_SetItem(m, a7, aMc, aMd)
	a = m.M
	if aMe < 0 {
		ir = a7
		is = ul
		goto G
	}
	SS = m.G1
	aMf = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[611])))
	aMg = *(*int32)(unsafe.Add(a, uint32(SS)+uint32(_consts[617])))
	aMh = m.Env.PyDict_SetItem(m, a7, aMf, aMg)
	a = m.M
	if aMh < 0 {
		aT = a7
		aU = ul
		goto u
	}
	aMi = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aMj = m.G9
	aMk = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(aMk)+uint32(_consts[618])))
	if aMi != aMj {
		goto ri
	}
	aMl = m.Env.PyDict_SetItem(m, Q, ST, a7)
	a = m.M
	SU = aMl
rj:
	if 0 <= SU {
		goto rk
	}
	aT = a7
	aU = 2608
	goto u
ri:
	aMm = m.Env.PyObject_SetItem(m, Q, ST, a7)
	a = m.M
	SU = aMm
	goto rj
rk:
	SV = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < SV {
		goto iP
	}
	SW = SV + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = SW
	if SW != 0 {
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
	SX = m.G1
	aMn = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[609])))
	aMo = *(*int32)(unsafe.Add(a, uint32(SX)+uint32(_consts[619])))
	aMp = m.Env.PyDict_SetItem(m, a8, aMn, aMo)
	a = m.M
	if aMp < 0 {
		ir = a8
		is = um
		goto G
	}
	SY = m.G1
	aMq = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[611])))
	aMr = *(*int32)(unsafe.Add(a, uint32(SY)+uint32(_consts[620])))
	aMs = m.Env.PyDict_SetItem(m, a8, aMq, aMr)
	a = m.M
	if aMs < 0 {
		aT = a8
		aU = um
		goto u
	}
	aMt = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aMu = m.G9
	aMv = m.G1
	SZ = *(*int32)(unsafe.Add(a, uint32(aMv)+uint32(_consts[621])))
	if aMt != aMu {
		goto rl
	}
	aMw = m.Env.PyDict_SetItem(m, Q, SZ, a8)
	a = m.M
	S0 = aMw
rm:
	if 0 <= S0 {
		goto rn
	}
	aT = a8
	aU = 2612
	goto u
rl:
	aMx = m.Env.PyObject_SetItem(m, Q, SZ, a8)
	a = m.M
	S0 = aMx
	goto rm
rn:
	S1 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < S1 {
		goto iQ
	}
	S2 = S1 + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = S2
	if S2 != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
iQ:
	S3 = m.G1
	aMy = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[4])))
	aMz = *(*int32)(unsafe.Add(a, uint32(S3)+uint32(_consts[595])))
	aMA = m.G8
	fC = Fn7992(m, aMA, aMz, aMy, Q)
	a = m.M
	if fC == 0 {
		aT = 0
		aU = 2585
		goto u
	}
	aMB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	aMC = *(*int32)(unsafe.Add(a, uint32(e)))
	aMD = m.G9
	aME = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(aME)+uint32(_consts[595])))
	if aMC != aMD {
		goto ro
	}
	aMF = m.Env.PyDict_SetItem(m, b, S4, fC)
	a = m.M
	S5 = aMF
rp:
	if 0 <= S5 {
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
	aMG = m.Env.PyObject_SetItem(m, b, S4, fC)
	a = m.M
	S5 = aMG
	goto rp
rq:
	S6 = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < S6 {
		goto iR
	}
	S7 = S6 + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = S7
	if S7 != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
iR:
	S8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < S8 {
		goto iS
	}
	S9 = S8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = S9
	if S9 != 0 {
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
	Ta = m.G1
	aMH = *(*int32)(unsafe.Add(a, uint32(Ta)+uint32(_consts[393])))
	aMI = *(*int32)(unsafe.Add(a, uint32(Ta)+uint32(_consts[394])))
	aMJ = m.Env.PyDict_SetItem(m, eK, aMH, aMI)
	a = m.M
	if aMJ < 0 {
		goto c8
	}
	Tb = m.G1
	aMK = *(*int32)(unsafe.Add(a, uint32(Tb)+uint32(_consts[140])))
	aML = *(*int32)(unsafe.Add(a, uint32(Tb)+uint32(_consts[102])))
	aMM = m.Env.PyDict_SetItem(m, eK, aMK, aML)
	a = m.M
	if aMM < 0 {
		goto c8
	}
	m8 = m.G1
	uo = 0
	aMN = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[622])))
	aMO = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[113])))
	aMP = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[1])))
	aMQ = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[623])))
	eL = Fn7994(m, m8+849456, uo, aMN, uo, aMO, aMP, aMQ)
	a = m.M
	if eL == uo {
		goto c8
	}
	aMR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eL)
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
	aMS = *(*int32)(unsafe.Add(a, uint32(e)))
	aMT = m.G9
	aMU = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(aMU)+uint32(_consts[624])))
	if aMS != aMT {
		goto rr
	}
	aMV = m.Env.PyDict_SetItem(m, b, Tc, eL)
	a = m.M
	Td = aMV
rs:
	if 0 <= Td {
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
	aMW = m.Env.PyObject_SetItem(m, b, Tc, eL)
	a = m.M
	Td = aMW
	goto rs
rt:
	Te = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < Te {
		goto iT
	}
	Tf = Te + -1
	*(*int32)(unsafe.Add(a, uint32(eL))) = Tf
	if Tf != 0 {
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
	Tg = m.G1
	aMX = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[459])))
	aMY = *(*int32)(unsafe.Add(a, uint32(Tg)+uint32(_consts[102])))
	aMZ = m.Env.PyDict_SetItem(m, eM, aMX, aMY)
	a = m.M
	if aMZ < 0 {
		goto c9
	}
	Th = m.G1
	aM0 = *(*int32)(unsafe.Add(a, uint32(Th)+uint32(_consts[140])))
	aM1 = *(*int32)(unsafe.Add(a, uint32(Th)+uint32(_consts[625])))
	aM2 = m.Env.PyDict_SetItem(m, eM, aM0, aM1)
	a = m.M
	if aM2 < 0 {
		goto c9
	}
	nb = m.G1
	uq = 0
	aM3 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[626])))
	aM4 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[113])))
	aM5 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[1])))
	aM6 = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[627])))
	eN = Fn7994(m, nb+849472, uq, aM3, uq, aM4, aM5, aM6)
	a = m.M
	if eN == uq {
		goto c9
	}
	aM7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eN)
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
	aM8 = *(*int32)(unsafe.Add(a, uint32(e)))
	aM9 = m.G9
	aNa = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(aNa)+uint32(_consts[628])))
	if aM8 != aM9 {
		goto ru
	}
	aNb = m.Env.PyDict_SetItem(m, b, Ti, eN)
	a = m.M
	Tj = aNb
rv:
	if 0 <= Tj {
		goto rw
	}
	Tk = 0
	r = Tk
	s = eN
	t = Tk
	u = b
	v = up
	goto b
ru:
	aNc = m.Env.PyObject_SetItem(m, b, Ti, eN)
	a = m.M
	Tj = aNc
	goto rv
rw:
	Tl = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < Tl {
		goto iU
	}
	Tm = Tl + -1
	*(*int32)(unsafe.Add(a, uint32(eN))) = Tm
	if Tm != 0 {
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
	Tn = m.G1
	aNd = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[152])))
	aNe = *(*int32)(unsafe.Add(a, uint32(Tn)+uint32(_consts[85])))
	aNf = m.Env.PyDict_SetItem(m, b3, aNd, aNe)
	a = m.M
	if aNf < 0 {
		goto ad
	}
	To = m.G1
	aNg = *(*int32)(unsafe.Add(a, uint32(To)+uint32(_consts[629])))
	aNh = *(*int32)(unsafe.Add(a, uint32(To)+uint32(_consts[168])))
	aNi = m.Env.PyDict_SetItem(m, b3, aNg, aNh)
	a = m.M
	if aNi < 0 {
		goto ad
	}
	Tp = m.G1
	aNj = *(*int32)(unsafe.Add(a, uint32(Tp)+uint32(_consts[140])))
	aNk = *(*int32)(unsafe.Add(a, uint32(Tp)+uint32(_consts[102])))
	aNl = m.Env.PyDict_SetItem(m, b3, aNj, aNk)
	a = m.M
	if aNl < 0 {
		goto ad
	}
	nd = m.G1
	us = 0
	aNm = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[630])))
	aNn = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[113])))
	aNo = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[1])))
	aNp = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[631])))
	eO = Fn7994(m, nd+849488, us, aNm, us, aNn, aNo, aNp)
	a = m.M
	if eO == us {
		goto ad
	}
	aNq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eO)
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
	aNr = *(*int32)(unsafe.Add(a, uint32(e)))
	aNs = m.G9
	aNt = m.G1
	Tq = *(*int32)(unsafe.Add(a, uint32(aNt)+uint32(_consts[632])))
	if aNr != aNs {
		goto rx
	}
	aNu = m.Env.PyDict_SetItem(m, b, Tq, eO)
	a = m.M
	Tr = aNu
ry:
	if 0 <= Tr {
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
	aNv = m.Env.PyObject_SetItem(m, b, Tq, eO)
	a = m.M
	Tr = aNv
	goto ry
rz:
	Ts = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < Ts {
		goto iV
	}
	Tt = Ts + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = Tt
	if Tt != 0 {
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
	Tu = m.G1
	aNw = *(*int32)(unsafe.Add(a, uint32(Tu)+uint32(_consts[633])))
	aNx = *(*int32)(unsafe.Add(a, uint32(Tu)+uint32(_consts[111])))
	aNy = m.Env.PyDict_SetItem(m, b4, aNw, aNx)
	a = m.M
	if aNy < 0 {
		goto ae
	}
	Tv = m.G1
	aNz = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[634])))
	aNA = *(*int32)(unsafe.Add(a, uint32(Tv)+uint32(_consts[168])))
	aNB = m.Env.PyDict_SetItem(m, b4, aNz, aNA)
	a = m.M
	if aNB < 0 {
		goto ae
	}
	Tw = m.G1
	aNC = *(*int32)(unsafe.Add(a, uint32(Tw)+uint32(_consts[140])))
	aND = *(*int32)(unsafe.Add(a, uint32(Tw)+uint32(_consts[171])))
	aNE = m.Env.PyDict_SetItem(m, b4, aNC, aND)
	a = m.M
	if aNE < 0 {
		goto ae
	}
	ng = m.G1
	ut = 0
	aNF = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[635])))
	aNG = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[113])))
	aNH = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[1])))
	aNI = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[636])))
	eP = Fn7994(m, ng+849504, ut, aNF, ut, aNG, aNH, aNI)
	a = m.M
	if eP == ut {
		goto ae
	}
	aNJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eP)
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
	aNK = *(*int32)(unsafe.Add(a, uint32(e)))
	aNL = m.G9
	aNM = m.G1
	Tx = *(*int32)(unsafe.Add(a, uint32(aNM)+uint32(_consts[637])))
	if aNK != aNL {
		goto rA
	}
	aNN = m.Env.PyDict_SetItem(m, b, Tx, eP)
	a = m.M
	Ty = aNN
rB:
	if 0 <= Ty {
		goto rC
	}
	Tz = 0
	r = Tz
	s = eP
	t = Tz
	u = b
	v = 2668
	goto b
rA:
	aNO = m.Env.PyObject_SetItem(m, b, Tx, eP)
	a = m.M
	Ty = aNO
	goto rB
rC:
	TA = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < TA {
		goto iW
	}
	TB = TA + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = TB
	if TB != 0 {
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
	TC = m.G1
	aNP = *(*int32)(unsafe.Add(a, uint32(TC)+uint32(_consts[633])))
	aNQ = *(*int32)(unsafe.Add(a, uint32(TC)+uint32(_consts[111])))
	aNR = m.Env.PyDict_SetItem(m, b5, aNP, aNQ)
	a = m.M
	if aNR < 0 {
		goto af
	}
	TD = m.G1
	aNS = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[634])))
	aNT = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[168])))
	aNU = m.Env.PyDict_SetItem(m, b5, aNS, aNT)
	a = m.M
	if aNU < 0 {
		goto af
	}
	TE = m.G1
	aNV = *(*int32)(unsafe.Add(a, uint32(TE)+uint32(_consts[140])))
	aNW = *(*int32)(unsafe.Add(a, uint32(TE)+uint32(_consts[201])))
	aNX = m.Env.PyDict_SetItem(m, b5, aNV, aNW)
	a = m.M
	if aNX < 0 {
		goto af
	}
	ni = m.G1
	uu = 0
	aNY = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[638])))
	aNZ = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[113])))
	aN0 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[1])))
	aN1 = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[639])))
	eQ = Fn7994(m, ni+849520, uu, aNY, uu, aNZ, aN0, aN1)
	a = m.M
	if eQ == uu {
		goto af
	}
	aN2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eQ)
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
	aN3 = *(*int32)(unsafe.Add(a, uint32(e)))
	aN4 = m.G9
	aN5 = m.G1
	TF = *(*int32)(unsafe.Add(a, uint32(aN5)+uint32(_consts[640])))
	if aN3 != aN4 {
		goto rD
	}
	aN6 = m.Env.PyDict_SetItem(m, b, TF, eQ)
	a = m.M
	TG = aN6
rE:
	if 0 <= TG {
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
	aN7 = m.Env.PyObject_SetItem(m, b, TF, eQ)
	a = m.M
	TG = aN7
	goto rE
rF:
	TH = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < TH {
		goto iX
	}
	TI = TH + -1
	*(*int32)(unsafe.Add(a, uint32(eQ))) = TI
	if TI != 0 {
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
	TJ = m.G1
	aN8 = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[140])))
	aN9 = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[128])))
	aOa = m.Env.PyDict_SetItem(m, fD, aN8, aN9)
	a = m.M
	if aOa < 0 {
		goto iB
	}
	nl = m.G1
	uv = 0
	aOb = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[641])))
	aOc = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[113])))
	aOd = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[1])))
	aOe = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[642])))
	eR = Fn7994(m, nl+849536, uv, aOb, uv, aOc, aOd, aOe)
	a = m.M
	if eR == uv {
		goto iB
	}
	aOf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eR)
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
	aOg = *(*int32)(unsafe.Add(a, uint32(e)))
	aOh = m.G9
	aOi = m.G1
	TK = *(*int32)(unsafe.Add(a, uint32(aOi)+uint32(_consts[643])))
	if aOg != aOh {
		goto rG
	}
	aOj = m.Env.PyDict_SetItem(m, b, TK, eR)
	a = m.M
	TL = aOj
rH:
	if 0 <= TL {
		goto rI
	}
	TM = 0
	r = TM
	s = eR
	t = TM
	u = b
	v = 2695
	goto b
rG:
	aOk = m.Env.PyObject_SetItem(m, b, TK, eR)
	a = m.M
	TL = aOk
	goto rH
rI:
	TN = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < TN {
		goto iY
	}
	TO = TN + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = TO
	if TO != 0 {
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
	TP = m.G1
	aOl = *(*int32)(unsafe.Add(a, uint32(TP)+uint32(_consts[152])))
	aOm = *(*int32)(unsafe.Add(a, uint32(TP)+uint32(_consts[102])))
	aOn = m.Env.PyDict_SetItem(m, eS, aOl, aOm)
	a = m.M
	if aOn < 0 {
		goto da
	}
	TQ = m.G1
	aOo = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[140])))
	aOp = *(*int32)(unsafe.Add(a, uint32(TQ)+uint32(_consts[171])))
	aOq = m.Env.PyDict_SetItem(m, eS, aOo, aOp)
	a = m.M
	if aOq < 0 {
		goto da
	}
	nn = m.G1
	uw = 0
	aOr = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[644])))
	aOs = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[113])))
	aOt = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[1])))
	aOu = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[645])))
	eT = Fn7994(m, nn+849552, uw, aOr, uw, aOs, aOt, aOu)
	a = m.M
	if eT == uw {
		goto da
	}
	aOv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eT)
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
	aOw = *(*int32)(unsafe.Add(a, uint32(e)))
	aOx = m.G9
	aOy = m.G1
	TR = *(*int32)(unsafe.Add(a, uint32(aOy)+uint32(_consts[646])))
	if aOw != aOx {
		goto rJ
	}
	aOz = m.Env.PyDict_SetItem(m, b, TR, eT)
	a = m.M
	TS = aOz
rK:
	if 0 <= TS {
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
	aOA = m.Env.PyObject_SetItem(m, b, TR, eT)
	a = m.M
	TS = aOA
	goto rK
rL:
	TT = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < TT {
		goto iZ
	}
	TU = TT + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = TU
	if TU != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
iZ:
	TV = m.G1
	aOB = *(*int32)(unsafe.Add(a, uint32(TV)+uint32(_consts[4])))
	aOC = *(*int32)(unsafe.Add(a, uint32(TV)+uint32(_consts[158])))
	aOD = m.G8
	gJ = Fn7992(m, aOD, aOC, aOB, b)
	a = m.M
	if gJ == 0 {
		K = b
		L = 0
		N = 223
		goto g
	}
	aOE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gJ)
	a = m.M
	TW = m.G1
	aOF = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[1])))
	aOG = *(*int32)(unsafe.Add(a, uint32(TW)+uint32(_consts[158])))
	aOH = m.Env.PyDict_SetItem(m, aOF, aOG, gJ)
	a = m.M
	if !(0 <= aOH) {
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
	TX = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < TX {
		goto i0
	}
	TY = TX + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = TY
	if TY != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
i0:
	TZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < TZ {
		goto i1
	}
	T1 = TZ + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T1
	if T1 != 0 {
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
	T2 = m.G1
	aOI = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[460])))
	aOJ = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[647])))
	aOK = m.Env.PyDict_SetItem(m, aa, aOI, aOJ)
	a = m.M
	if aOK < 0 {
		goto B
	}
	T3 = m.G1
	aOL = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[165])))
	aOM = *(*int32)(unsafe.Add(a, uint32(T3)+uint32(_consts[166])))
	aON = m.Env.PyDict_SetItem(m, aa, aOL, aOM)
	a = m.M
	if aON < 0 {
		goto B
	}
	T4 = m.G1
	aOO = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[167])))
	aOP = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[168])))
	aOQ = m.Env.PyDict_SetItem(m, aa, aOO, aOP)
	a = m.M
	if aOQ < 0 {
		goto B
	}
	T5 = m.G1
	aOR = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[169])))
	aOS = *(*int32)(unsafe.Add(a, uint32(T5)+uint32(_consts[170])))
	aOT = m.Env.PyDict_SetItem(m, aa, aOR, aOS)
	a = m.M
	if aOT < 0 {
		goto B
	}
	T6 = m.G1
	aOU = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[648])))
	aOV = *(*int32)(unsafe.Add(a, uint32(T6)+uint32(_consts[649])))
	aOW = m.Env.PyDict_SetItem(m, aa, aOU, aOV)
	a = m.M
	if aOW < 0 {
		goto B
	}
	T7 = m.G1
	aOX = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[179])))
	aOY = *(*int32)(unsafe.Add(a, uint32(T7)+uint32(_consts[104])))
	aOZ = m.Env.PyDict_SetItem(m, aa, aOX, aOY)
	a = m.M
	if aOZ < 0 {
		goto B
	}
	T8 = m.G1
	aO0 = *(*int32)(unsafe.Add(a, uint32(T8)+uint32(_consts[140])))
	aO1 = *(*int32)(unsafe.Add(a, uint32(T8)+uint32(_consts[650])))
	aO2 = m.Env.PyDict_SetItem(m, aa, aO0, aO1)
	a = m.M
	if aO2 < 0 {
		goto B
	}
	nr = m.G1
	ux = 0
	aO3 = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[651])))
	aO4 = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[113])))
	aO5 = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[1])))
	aO6 = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[652])))
	ai = Fn7994(m, nr+849568, ux, aO3, ux, aO4, aO5, aO6)
	a = m.M
	if ai == ux {
		goto B
	}
	aO7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	aO8 = m.G1
	aO9 = *(*int32)(unsafe.Add(a, uint32(aO8)+uint32(_consts[653])))
	T9 = m.Env.PyObject_CallObject(m, aO9, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+56)) = T9
	if T9 == 0 {
		K = aa
		L = ai
		N = 2727
		goto g
	}
	aPa = m.G1
	aPb = *(*int32)(unsafe.Add(a, uint32(aPa)+uint32(_consts[117])))
	Ua = Fn7987(m, aPb)
	a = m.M
	if Ua == 0 {
		K = aa
		L = ai
		N = 2730
		goto g
	}
	aPc = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	*(*int32)(unsafe.Add(a, uint32(aPc)+8)) = Ua
	aPd = m.G1
	aPe = *(*int32)(unsafe.Add(a, uint32(aPd)+uint32(_consts[158])))
	Ub = Fn7987(m, aPe)
	a = m.M
	if Ub == 0 {
		K = aa
		L = ai
		N = 2732
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = aa
	aPf = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	*(*int32)(unsafe.Add(a, uint32(aPf)+12)) = Ub
	aPg = m.G2
	*(*int32)(unsafe.Add(a, uint32(ai)+72)) = aPg + 4338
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
	Uc = m.G1
	aPh = *(*int32)(unsafe.Add(a, uint32(Uc)+uint32(_consts[1])))
	aPi = *(*int32)(unsafe.Add(a, uint32(Uc)+uint32(_consts[651])))
	aPj = m.Env.PyDict_SetItem(m, aPh, aPi, ai)
	a = m.M
	if !(0 <= aPj) {
		aG = ai
		aH = 2727
		goto r
	}
	Ud = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Ud {
		goto i2
	}
	Ue = Ud + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Ue
	if Ue != 0 {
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
	Uf = m.G1
	aPk = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[654])))
	aPl = *(*int32)(unsafe.Add(a, uint32(Uf)+uint32(_consts[655])))
	aPm = m.Env.PyDict_SetItem(m, Y, aPk, aPl)
	a = m.M
	if aPm < 0 {
		goto w
	}
	Ug = m.G1
	aPn = *(*int32)(unsafe.Add(a, uint32(Ug)+uint32(_consts[165])))
	aPo = *(*int32)(unsafe.Add(a, uint32(Ug)+uint32(_consts[166])))
	aPp = m.Env.PyDict_SetItem(m, Y, aPn, aPo)
	a = m.M
	if aPp < 0 {
		goto w
	}
	Uh = m.G1
	aPq = *(*int32)(unsafe.Add(a, uint32(Uh)+uint32(_consts[656])))
	aPr = *(*int32)(unsafe.Add(a, uint32(Uh)+uint32(_consts[201])))
	aPs = m.Env.PyDict_SetItem(m, Y, aPq, aPr)
	a = m.M
	if aPs < 0 {
		goto w
	}
	Ui = m.G1
	aPt = *(*int32)(unsafe.Add(a, uint32(Ui)+uint32(_consts[657])))
	aPu = *(*int32)(unsafe.Add(a, uint32(Ui)+uint32(_consts[201])))
	aPv = m.Env.PyDict_SetItem(m, Y, aPt, aPu)
	a = m.M
	if aPv < 0 {
		goto w
	}
	Uj = m.G1
	aPw = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[167])))
	aPx = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[168])))
	aPy = m.Env.PyDict_SetItem(m, Y, aPw, aPx)
	a = m.M
	if aPy < 0 {
		goto w
	}
	Uk = m.G1
	aPz = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[169])))
	aPA = *(*int32)(unsafe.Add(a, uint32(Uk)+uint32(_consts[170])))
	aPB = m.Env.PyDict_SetItem(m, Y, aPz, aPA)
	a = m.M
	if aPB < 0 {
		goto w
	}
	Ul = m.G1
	aPC = *(*int32)(unsafe.Add(a, uint32(Ul)+uint32(_consts[648])))
	aPD = *(*int32)(unsafe.Add(a, uint32(Ul)+uint32(_consts[649])))
	aPE = m.Env.PyDict_SetItem(m, Y, aPC, aPD)
	a = m.M
	if aPE < 0 {
		goto w
	}
	Um = m.G1
	aPF = *(*int32)(unsafe.Add(a, uint32(Um)+uint32(_consts[140])))
	aPG = *(*int32)(unsafe.Add(a, uint32(Um)+uint32(_consts[658])))
	aPH = m.Env.PyDict_SetItem(m, Y, aPF, aPG)
	a = m.M
	if aPH < 0 {
		goto w
	}
	nt = m.G1
	uy = 0
	aPI = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[659])))
	aPJ = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[113])))
	aPK = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[1])))
	aPL = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[660])))
	aj = Fn7994(m, nt+849584, uy, aPI, uy, aPJ, aPK, aPL)
	a = m.M
	if aj == uy {
		goto w
	}
	aPM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	aPN = m.G1
	aPO = *(*int32)(unsafe.Add(a, uint32(aPN)+uint32(_consts[653])))
	Un = m.Env.PyObject_CallObject(m, aPO, int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+56)) = Un
	if Un == 0 {
		uz = 0
		fX = uz
		fY = uz
		fZ = uz
		f0 = aj
		f1 = Y
		f2 = 2776
		goto A
	}
	aPP = m.G1
	aPQ = *(*int32)(unsafe.Add(a, uint32(aPP)+uint32(_consts[117])))
	Uo = Fn7987(m, aPQ)
	a = m.M
	if Uo == 0 {
		K = aj
		L = Y
		N = 2782
		goto g
	}
	aPR = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aPR)+8)) = Uo
	aPS = m.G1
	aPT = *(*int32)(unsafe.Add(a, uint32(aPS)+uint32(_consts[158])))
	Up = Fn7987(m, aPT)
	a = m.M
	if Up == 0 {
		K = aj
		L = Y
		N = 2784
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+76)) = Y
	aPU = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	*(*int32)(unsafe.Add(a, uint32(aPU)+12)) = Up
	aPV = m.G2
	*(*int32)(unsafe.Add(a, uint32(aj)+72)) = aPV + 4339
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
	Uq = m.G1
	aPW = *(*int32)(unsafe.Add(a, uint32(Uq)+uint32(_consts[1])))
	aPX = *(*int32)(unsafe.Add(a, uint32(Uq)+uint32(_consts[659])))
	aPY = m.Env.PyDict_SetItem(m, aPW, aPX, aj)
	a = m.M
	if !(0 <= aPY) {
		af = aj
		ag = 2776
		goto l
	}
	Ur = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < Ur {
		goto i3
	}
	Us = Ur + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = Us
	if Us != 0 {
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
	Ut = m.G1
	aPZ = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[661])))
	aP0 = *(*int32)(unsafe.Add(a, uint32(Ut)+uint32(_consts[168])))
	aP1 = m.Env.PyDict_SetItem(m, aP, aPZ, aP0)
	a = m.M
	if aP1 < 0 {
		goto ag
	}
	Uu = m.G1
	aP2 = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[662])))
	aP3 = *(*int32)(unsafe.Add(a, uint32(Uu)+uint32(_consts[663])))
	aP4 = m.Env.PyDict_SetItem(m, aP, aP2, aP3)
	a = m.M
	if aP4 < 0 {
		goto ag
	}
	Uv = m.G1
	aP5 = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[664])))
	aP6 = *(*int32)(unsafe.Add(a, uint32(Uv)+uint32(_consts[663])))
	aP7 = m.Env.PyDict_SetItem(m, aP, aP5, aP6)
	a = m.M
	if aP7 < 0 {
		goto ag
	}
	Uw = m.G1
	aP8 = *(*int32)(unsafe.Add(a, uint32(Uw)+uint32(_consts[140])))
	aP9 = *(*int32)(unsafe.Add(a, uint32(Uw)+uint32(_consts[168])))
	aQa = m.Env.PyDict_SetItem(m, aP, aP8, aP9)
	a = m.M
	if aQa < 0 {
		goto ag
	}
	nv = m.G1
	Ux = 0
	aQb = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[665])))
	aQc = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[113])))
	aQd = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[1])))
	aQe = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[666])))
	fE = Fn7994(m, nv+849600, Ux, aQb, Ux, aQc, aQd, aQe)
	a = m.M
	if fE == 0 {
		af = aP
		ag = 2846
		goto l
	}
	aQf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fE)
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
	Uy = m.G1
	aQg = *(*int32)(unsafe.Add(a, uint32(Uy)+uint32(_consts[1])))
	aQh = *(*int32)(unsafe.Add(a, uint32(Uy)+uint32(_consts[665])))
	aQi = m.Env.PyDict_SetItem(m, aQg, aQh, fE)
	a = m.M
	if !(0 <= aQi) {
		aG = fE
		aH = 2846
		goto r
	}
	Uz = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < Uz {
		goto i4
	}
	UA = Uz + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = UA
	if UA != 0 {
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
	UB = m.G1
	aQj = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[667])))
	aQk = *(*int32)(unsafe.Add(a, uint32(UB)+uint32(_consts[663])))
	aQl = m.Env.PyDict_SetItem(m, eU, aQj, aQk)
	a = m.M
	if aQl < 0 {
		goto db
	}
	UC = m.G1
	aQm = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[140])))
	aQn = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[168])))
	aQo = m.Env.PyDict_SetItem(m, eU, aQm, aQn)
	a = m.M
	if aQo < 0 {
		goto db
	}
	nx = m.G1
	uA = 0
	aQp = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[668])))
	aQq = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[113])))
	aQr = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[1])))
	aQs = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[669])))
	fF = Fn7994(m, nx+849616, uA, aQp, uA, aQq, aQr, aQs)
	a = m.M
	if fF == uA {
		goto db
	}
	aQt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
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
	UD = 0
	UE = m.G1
	aQu = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[1])))
	aQv = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[668])))
	aQw = m.Env.PyDict_SetItem(m, aQu, aQv, fF)
	a = m.M
	if !(UD <= aQw) {
		K = fF
		L = UD
		N = 2857
		goto g
	}
	UF = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < UF {
		goto i5
	}
	UG = UF + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = UG
	if UG != 0 {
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
	UH = m.G1
	aQx = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[670])))
	aQy = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[671])))
	aQz = m.Env.PyDict_SetItem(m, aQ, aQx, aQy)
	a = m.M
	if aQz < 0 {
		goto ah
	}
	UI = m.G1
	aQA = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[672])))
	aQB = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[671])))
	aQC = m.Env.PyDict_SetItem(m, aQ, aQA, aQB)
	a = m.M
	if aQC < 0 {
		goto ah
	}
	UJ = m.G1
	aQD = *(*int32)(unsafe.Add(a, uint32(UJ)+uint32(_consts[673])))
	aQE = *(*int32)(unsafe.Add(a, uint32(UJ)+uint32(_consts[472])))
	aQF = m.Env.PyDict_SetItem(m, aQ, aQD, aQE)
	a = m.M
	if aQF < 0 {
		goto ah
	}
	UK = m.G1
	aQG = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[140])))
	aQH = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[168])))
	aQI = m.Env.PyDict_SetItem(m, aQ, aQG, aQH)
	a = m.M
	if aQI < 0 {
		goto ah
	}
	nz = m.G1
	UL = 0
	aQJ = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[674])))
	aQK = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[113])))
	aQL = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[1])))
	aQM = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[675])))
	fG = Fn7994(m, nz+849632, UL, aQJ, UL, aQK, aQL, aQM)
	a = m.M
	if fG == 0 {
		af = aQ
		ag = 2872
		goto l
	}
	aQN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fG)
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
	UM = m.G1
	aQO = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[1])))
	aQP = *(*int32)(unsafe.Add(a, uint32(UM)+uint32(_consts[674])))
	aQQ = m.Env.PyDict_SetItem(m, aQO, aQP, fG)
	a = m.M
	if !(0 <= aQQ) {
		aG = fG
		aH = 2872
		goto r
	}
	UN = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < UN {
		goto i6
	}
	UO = UN + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = UO
	if UO != 0 {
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
	UP = m.G1
	aQR = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[670])))
	aQS = *(*int32)(unsafe.Add(a, uint32(UP)+uint32(_consts[671])))
	aQT = m.Env.PyDict_SetItem(m, a9, aQR, aQS)
	a = m.M
	if aQT < 0 {
		goto N
	}
	UQ = m.G1
	aQU = *(*int32)(unsafe.Add(a, uint32(UQ)+uint32(_consts[672])))
	aQV = *(*int32)(unsafe.Add(a, uint32(UQ)+uint32(_consts[671])))
	aQW = m.Env.PyDict_SetItem(m, a9, aQU, aQV)
	a = m.M
	if aQW < 0 {
		goto N
	}
	UR = m.G1
	aQX = *(*int32)(unsafe.Add(a, uint32(UR)+uint32(_consts[673])))
	aQY = *(*int32)(unsafe.Add(a, uint32(UR)+uint32(_consts[472])))
	aQZ = m.Env.PyDict_SetItem(m, a9, aQX, aQY)
	a = m.M
	if aQZ < 0 {
		goto N
	}
	US = m.G1
	aQ0 = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[140])))
	aQ1 = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[168])))
	aQ2 = m.Env.PyDict_SetItem(m, a9, aQ0, aQ1)
	a = m.M
	if aQ2 < 0 {
		goto N
	}
	nB = m.G1
	uB = 0
	aQ3 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[676])))
	aQ4 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[113])))
	aQ5 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[1])))
	aQ6 = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[677])))
	fH = Fn7994(m, nB+849648, uB, aQ3, uB, aQ4, aQ5, aQ6)
	a = m.M
	if fH == uB {
		goto N
	}
	aQ7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fH)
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
	UT = 0
	UU = m.G1
	aQ8 = *(*int32)(unsafe.Add(a, uint32(UU)+uint32(_consts[1])))
	aQ9 = *(*int32)(unsafe.Add(a, uint32(UU)+uint32(_consts[676])))
	aRa = m.Env.PyDict_SetItem(m, aQ8, aQ9, fH)
	a = m.M
	if !(UT <= aRa) {
		K = fH
		L = UT
		N = 2912
		goto g
	}
	UV = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < UV {
		goto i7
	}
	UW = UV + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = UW
	if UW != 0 {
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
	UX = m.G1
	aRb = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[393])))
	aRc = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[678])))
	aRd = m.Env.PyDict_SetItem(m, b6, aRb, aRc)
	a = m.M
	if aRd < 0 {
		goto iD
	}
	UY = m.G1
	aRe = *(*int32)(unsafe.Add(a, uint32(UY)+uint32(_consts[140])))
	aRf = *(*int32)(unsafe.Add(a, uint32(UY)+uint32(_consts[403])))
	aRg = m.Env.PyDict_SetItem(m, b6, aRe, aRf)
	a = m.M
	if aRg < 0 {
		goto iD
	}
	nD = m.G1
	UZ = 0
	aRh = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[679])))
	aRi = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[113])))
	aRj = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[1])))
	aRk = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[680])))
	fI = Fn7994(m, nD+849664, UZ, aRh, UZ, aRi, aRj, aRk)
	a = m.M
	if fI == 0 {
		af = b6
		ag = 2976
		goto l
	}
	aRl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fI)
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
	U0 = m.G1
	aRm = *(*int32)(unsafe.Add(a, uint32(U0)+uint32(_consts[1])))
	aRn = *(*int32)(unsafe.Add(a, uint32(U0)+uint32(_consts[679])))
	aRo = m.Env.PyDict_SetItem(m, aRm, aRn, fI)
	a = m.M
	if !(0 <= aRo) {
		aG = fI
		aH = 2976
		goto r
	}
	U1 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < U1 {
		goto i8
	}
	U2 = U1 + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = U2
	if U2 != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
i8:
	aRp = m.G25
	aRq = m.G24
	h9 = m.Env.PyNumber_Or(m, aRq, aRp)
	a = m.M
	if h9 == 0 {
		w = 1
		q = c
		x = 2981
		goto c
	}
	aRr = m.G26
	ia = m.Env.PyNumber_Or(m, h9, aRr)
	a = m.M
	if ia == 0 {
		Y2 = h9
		goto iE
	}
	U3 = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < U3 {
		goto i9
	}
	U4 = U3 + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = U4
	if U4 != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
i9:
	aRs = m.G42
	ib = m.Env.PyNumber_Or(m, ia, aRs)
	a = m.M
	if ib == 0 {
		K = ia
		L = 0
		N = 2981
		goto g
	}
	U5 = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < U5 {
		goto ja
	}
	U6 = U5 + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = U6
	if U6 != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
ja:
	aRt = m.G5
	gK = Fn7998(m, ib, aRt)
	a = m.M
	if gK == 0 {
		Y2 = ib
		goto iE
	}
	U7 = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < U7 {
		goto jb
	}
	U8 = U7 + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = U8
	if U8 != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
jb:
	aRu = m.G1
	aRv = *(*int32)(unsafe.Add(a, uint32(aRu)+uint32(_consts[681])))
	aRw = m.G29
	ic = Fn7988(m, aRw, aRv)
	a = m.M
	if ic == 0 {
		af = gK
		ag = 2981
		goto l
	}
	fJ = Fn7998(m, gK, ic)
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
	U9 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < U9 {
		goto jc
	}
	Va = U9 + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = Va
	if Va != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
jc:
	Vb = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < Vb {
		goto jd
	}
	Vc = Vb + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = Vc
	if Vc != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
jd:
	aRx = m.G26
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aRx
	aRy = m.G1
	aRz = *(*int32)(unsafe.Add(a, uint32(aRy)+uint32(_consts[682])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aRz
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
	aRA = m.G29
	ie = Fn7988(m, aRA, id)
	a = m.M
	if ie == 0 {
		Y1 = id
		goto iF
	}
	Vd = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < Vd {
		goto je
	}
	Ve = Vd + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = Ve
	if Ve != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
je:
	aRB = m.G47
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aRB
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ie
	ig = m.Env.PyTuple_FromArray(m, c+48, int32(2))
	a = m.M
	if ig == 0 {
		Y0 = ie
		goto iG
	}
	Vf = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < Vf {
		goto jf
	}
	Vg = Vf + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = Vg
	if Vg != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
jf:
	aRC = m.G29
	ih = Fn7988(m, aRC, ig)
	a = m.M
	if ih == 0 {
		Y1 = ig
		goto iF
	}
	Vh = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < Vh {
		goto jg
	}
	Vi = Vh + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = Vi
	if Vi != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
jg:
	ii = Fn7998(m, fJ, ih)
	a = m.M
	if ii == 0 {
		Y0 = ih
		goto iG
	}
	Vj = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < Vj {
		goto jh
	}
	Vk = Vj + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = Vk
	if Vk != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
jh:
	Vl = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < Vl {
		goto ji
	}
	Vm = Vl + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = Vm
	if Vm != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
ji:
	Vn = m.G1
	aRD = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[1])))
	aRE = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[682])))
	aRF = m.Env.PyDict_SetItem(m, aRD, aRE, ii)
	a = m.M
	if !(0 <= aRF) {
		aG = ii
		aH = 2980
		goto r
	}
	Vo = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < Vo {
		goto jj
	}
	Vp = Vo + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = Vp
	if Vp != 0 {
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
	Vq = m.G1
	aRG = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[199])))
	aRH = *(*int32)(unsafe.Add(a, uint32(Vq)+uint32(_consts[77])))
	aRI = m.Env.PyDict_SetItem(m, eV, aRG, aRH)
	a = m.M
	if aRI < 0 {
		goto dc
	}
	Vr = m.G1
	aRJ = *(*int32)(unsafe.Add(a, uint32(Vr)+uint32(_consts[140])))
	aRK = *(*int32)(unsafe.Add(a, uint32(Vr)+uint32(_consts[682])))
	aRL = m.Env.PyDict_SetItem(m, eV, aRJ, aRK)
	a = m.M
	if aRL < 0 {
		goto dc
	}
	nG = m.G1
	uC = 0
	aRM = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[683])))
	aRN = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[113])))
	aRO = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[1])))
	aRP = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[684])))
	fK = Fn7994(m, nG+849680, uC, aRM, uC, aRN, aRO, aRP)
	a = m.M
	if fK == uC {
		goto dc
	}
	aRQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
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
	Vs = 0
	Vt = m.G1
	aRR = *(*int32)(unsafe.Add(a, uint32(Vt)+uint32(_consts[1])))
	aRS = *(*int32)(unsafe.Add(a, uint32(Vt)+uint32(_consts[683])))
	aRT = m.Env.PyDict_SetItem(m, aRR, aRS, fK)
	a = m.M
	if !(Vs <= aRT) {
		K = fK
		L = Vs
		N = 2985
		goto g
	}
	Vu = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < Vu {
		goto jk
	}
	Vv = Vu + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = Vv
	if Vv != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
jk:
	qc = m.G1
	aRU = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[4])))
	Vw = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[685])))
	aRV = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[113])))
	aRW = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[686])))
	O = Fn7991(m, 0, aRU, Vw, Vw, aRV, aRW)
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
	Vx = m.G1
	aRX = *(*int32)(unsafe.Add(a, uint32(Vx)+uint32(_consts[459])))
	aRY = *(*int32)(unsafe.Add(a, uint32(Vx)+uint32(_consts[553])))
	aRZ = m.Env.PyDict_SetItem(m, eW, aRX, aRY)
	a = m.M
	if aRZ < 0 {
		goto dd
	}
	Vy = m.G1
	aR0 = *(*int32)(unsafe.Add(a, uint32(Vy)+uint32(_consts[179])))
	aR1 = *(*int32)(unsafe.Add(a, uint32(Vy)+uint32(_consts[687])))
	aR2 = m.Env.PyDict_SetItem(m, eW, aR0, aR1)
	a = m.M
	if aR2 < 0 {
		goto dd
	}
	aR3 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aR4 = m.G9
	aR5 = m.G1
	Vz = *(*int32)(unsafe.Add(a, uint32(aR5)+uint32(_consts[133])))
	if aR3 != aR4 {
		goto rM
	}
	aR6 = m.Env.PyDict_SetItem(m, O, Vz, eW)
	a = m.M
	VA = aR6
rN:
	if VA < 0 {
		goto dd
	}
	VB = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < VB {
		goto jl
	}
	VC = VB + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = VC
	if VC != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
jl:
	aR8 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aR9 = m.G9
	aSa = m.G1
	VD = *(*int32)(unsafe.Add(a, uint32(aSa)+uint32(_consts[179])))
	if aR8 != aR9 {
		goto rO
	}
	aSb = m.G5
	aSc = m.Env.PyDict_SetItem(m, O, VD, aSb)
	a = m.M
	VE = aSc
rP:
	uD = 0
	if uD <= VE {
		goto rQ
	}
	K = O
	L = uD
	N = 3054
	goto g
rM:
	aR7 = m.Env.PyObject_SetItem(m, O, Vz, eW)
	a = m.M
	VA = aR7
	goto rN
rO:
	aSd = m.G5
	aSe = m.Env.PyObject_SetItem(m, O, VD, aSd)
	a = m.M
	VE = aSe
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
	VF = m.G1
	aSf = *(*int32)(unsafe.Add(a, uint32(VF)+uint32(_consts[49])))
	aSg = *(*int32)(unsafe.Add(a, uint32(VF)+uint32(_consts[688])))
	aSh = m.Env.PyDict_SetItem(m, b7, aSf, aSg)
	a = m.M
	if aSh < 0 {
		goto ai
	}
	VG = m.G1
	aSi = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[689])))
	aSj = *(*int32)(unsafe.Add(a, uint32(VG)+uint32(_consts[70])))
	aSk = m.Env.PyDict_SetItem(m, b7, aSi, aSj)
	a = m.M
	if aSk < 0 {
		goto ai
	}
	VH = m.G1
	aSl = *(*int32)(unsafe.Add(a, uint32(VH)+uint32(_consts[140])))
	aSm = *(*int32)(unsafe.Add(a, uint32(VH)+uint32(_consts[102])))
	aSn = m.Env.PyDict_SetItem(m, b7, aSl, aSm)
	a = m.M
	if aSn < 0 {
		goto ai
	}
	nI = m.G1
	uE = 0
	aSo = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[690])))
	aSp = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[113])))
	aSq = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[1])))
	aSr = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[691])))
	eX = Fn7994(m, nI+849696, uE, aSo, uE, aSp, aSq, aSr)
	a = m.M
	if eX == uE {
		goto ai
	}
	aSs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eX)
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
	aSt = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aSu = m.G9
	aSv = m.G1
	VI = *(*int32)(unsafe.Add(a, uint32(aSv)+uint32(_consts[692])))
	if aSt != aSu {
		goto rR
	}
	aSw = m.Env.PyDict_SetItem(m, O, VI, eX)
	a = m.M
	VJ = aSw
rS:
	if 0 <= VJ {
		goto rT
	}
	VK = 0
	r = VK
	s = eX
	t = VK
	u = O
	v = 3056
	goto b
rR:
	aSx = m.Env.PyObject_SetItem(m, O, VI, eX)
	a = m.M
	VJ = aSx
	goto rS
rT:
	VL = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < VL {
		goto jm
	}
	VM = VL + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = VM
	if VM != 0 {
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
	VN = m.G1
	aSy = *(*int32)(unsafe.Add(a, uint32(VN)+uint32(_consts[140])))
	aSz = *(*int32)(unsafe.Add(a, uint32(VN)+uint32(_consts[663])))
	aSA = m.Env.PyDict_SetItem(m, fL, aSy, aSz)
	a = m.M
	if aSA < 0 {
		goto iH
	}
	nK = m.G1
	uF = 0
	aSB = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[693])))
	aSC = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[113])))
	aSD = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[1])))
	aSE = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[694])))
	eY = Fn7994(m, nK+849712, uF, aSB, uF, aSC, aSD, aSE)
	a = m.M
	if eY == uF {
		goto iH
	}
	aSF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eY)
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
	aSG = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aSH = m.G9
	aSI = m.G1
	VO = *(*int32)(unsafe.Add(a, uint32(aSI)+uint32(_consts[695])))
	if aSG != aSH {
		goto rU
	}
	aSJ = m.Env.PyDict_SetItem(m, O, VO, eY)
	a = m.M
	VP = aSJ
rV:
	if 0 <= VP {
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
	aSK = m.Env.PyObject_SetItem(m, O, VO, eY)
	a = m.M
	VP = aSK
	goto rV
rW:
	VQ = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < VQ {
		goto jn
	}
	VR = VQ + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = VR
	if VR != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
jn:
	VS = m.G1
	aSL = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[4])))
	aSM = *(*int32)(unsafe.Add(a, uint32(VS)+uint32(_consts[685])))
	aSN = m.G8
	aR = Fn7992(m, aSN, aSM, aSL, O)
	a = m.M
	if aR == 0 {
		af = O
		ag = 2995
		goto l
	}
	aSO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aR)
	a = m.M
	nN = 2994
	aSP = m.G1
	aSQ = *(*int32)(unsafe.Add(a, uint32(aSP)+uint32(_consts[20])))
	fM = Fn7987(m, aSQ)
	a = m.M
	if fM == 0 {
		K = O
		L = aR
		N = nN
		goto g
	}
	aSR = m.G1
	VT = *(*int32)(unsafe.Add(a, uint32(aSR)+uint32(_consts[156])))
	aSS = *(*int32)(unsafe.Add(a, uint32(fM)+4))
	VU = *(*int32)(unsafe.Add(a, uint32(aSS)+72))
	if VU == 0 {
		goto rX
	}
	aST = m.T0[VU].(func(*base.Module, int32, int32) int32)(m, fM, VT)
	a = m.M
	gL = aST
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
	aSU = m.Env.PyObject_GetAttr(m, fM, VT)
	a = m.M
	gL = aSU
	goto rY
rZ:
	VV = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < VV {
		goto jo
	}
	VW = VV + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = VW
	if VW != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
jo:
	aSV = m.G22
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aSV
	uG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = uG
	aSW = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(aSW)+uint32(_consts[157])))
	if gM == 0 {
		qo = gL
		qp = uG
		qq = O
		qr = aR
		qs = nN
		goto c4
	}
	VX = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < VX {
		goto r0
	}
	*(*int32)(unsafe.Add(a, uint32(gM))) = VX + 1
r0:
	nO = m.Env.PyObject_Vectorcall(m, gL, c+52, int32(-2147483648), gM)
	a = m.M
	VY = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < VY {
		goto jp
	}
	VZ = VY + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = VZ
	if VZ != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
jp:
	V0 = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < V0 {
		goto jq
	}
	V1 = V0 + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = V1
	if V1 != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
jq:
	if nO == 0 {
		YV = uG
		YW = O
		YX = aR
		YY = nN
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	ij = Fn7993(m, nO, c+52, -2147483647)
	a = m.M
	V2 = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < V2 {
		goto js
	}
	V3 = V2 + -1
	*(*int32)(unsafe.Add(a, uint32(nO))) = V3
	if V3 != 0 {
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
	V4 = m.G1
	aSX = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[1])))
	aSY = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[685])))
	aSZ = m.Env.PyDict_SetItem(m, aSX, aSY, ij)
	a = m.M
	if 0 <= aSZ {
		goto r1
	}
	V5 = 0
	fX = V5
	fY = ij
	fZ = V5
	f0 = O
	f1 = aR
	f2 = 2995
	goto A
jr:
	qo = 0
	qp = YV
	qq = YW
	qr = YX
	qs = YY
	goto c4
r1:
	V6 = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < V6 {
		goto jt
	}
	V7 = V6 + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = V7
	if V7 != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
jt:
	V8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < V8 {
		goto ju
	}
	V9 = V8 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = V9
	if V9 != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
ju:
	Wa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Wa {
		goto jv
	}
	Wb = Wa + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = Wb
	if Wb != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
jv:
	Wc = 0
	qe = m.G1
	aS0 = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[4])))
	Wd = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[696])))
	aS1 = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[113])))
	aS2 = *(*int32)(unsafe.Add(a, uint32(qe)+uint32(_consts[697])))
	I = Fn7991(m, Wc, aS0, Wd, Wd, aS1, aS2)
	a = m.M
	if I == 0 {
		w = 1
		q = c
		x = 3071
		goto c
	}
	aS3 = m.G1
	aS4 = *(*int32)(unsafe.Add(a, uint32(aS3)+uint32(_consts[43])))
	gN = Fn7987(m, aS4)
	a = m.M
	if gN == 0 {
		K = I
		L = Wc
		N = 3081
		goto g
	}
	aS5 = m.G1
	aS6 = *(*int32)(unsafe.Add(a, uint32(aS5)+uint32(_consts[54])))
	nP = Fn7987(m, aS6)
	a = m.M
	if nP == 0 {
		goto jw
	}
	uH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = uH
	aS7 = m.G1
	aS8 = *(*int32)(unsafe.Add(a, uint32(aS7)+uint32(_consts[698])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aS8
	ik = Fn7993(m, nP, c+52, -2147483647)
	a = m.M
	We = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < We {
		goto jx
	}
	Wf = We + -1
	*(*int32)(unsafe.Add(a, uint32(nP))) = Wf
	if Wf != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, nP)
	a = m.M
jx:
	if ik != 0 {
		goto r2
	}
	uI = 0
	YR = uH
	YS = uI
	YT = uI
	YU = uI
r3:
	au = YR
	av = 0
	aw = YS
	ax = I
	ay = YT
	az = YU
	aA = 3082
	ah = gN
	goto p
jw:
	qn = 0
	YR = qn
	YS = qn
	YT = qn
	YU = qn
	goto r3
r2:
	b8 = m.Env.PyDict_New(m)
	a = m.M
	if b8 != 0 {
		goto r4
	}
	Wg = 0
	YO = uH
	YP = Wg
	YQ = Wg
r5:
	au = YO
	av = 0
	aw = ik
	ax = I
	ay = YP
	az = YQ
	aA = 3081
	ah = gN
	goto p
r4:
	Wh = m.G1
	aS9 = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[699])))
	aTa = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[650])))
	aTb = m.Env.PyDict_SetItem(m, b8, aS9, aTa)
	a = m.M
	if aTb < 0 {
		goto aj
	}
	Wi = m.G1
	aTc = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[179])))
	aTd = *(*int32)(unsafe.Add(a, uint32(Wi)+uint32(_consts[687])))
	aTe = m.Env.PyDict_SetItem(m, b8, aTc, aTd)
	a = m.M
	if aTe < 0 {
		goto aj
	}
	Wj = m.G1
	aTf = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[140])))
	aTg = *(*int32)(unsafe.Add(a, uint32(Wj)+uint32(_consts[171])))
	aTh = m.Env.PyDict_SetItem(m, b8, aTf, aTg)
	a = m.M
	if aTh < 0 {
		goto aj
	}
	nQ = m.G1
	uJ = 0
	aTi = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[700])))
	aTj = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[113])))
	aTk = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[1])))
	aTl = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[701])))
	fN = Fn7994(m, nQ+849728, uJ, aTi, uJ, aTj, aTk, aTl)
	a = m.M
	if fN == uJ {
		goto aj
	}
	aTm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fN)
	a = m.M
	aTn = m.G1
	uK = *(*int32)(unsafe.Add(a, uint32(aTn)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(fN)+64)) = uK
	Wk = *(*int32)(unsafe.Add(a, uint32(uK)))
	if 1073741823 < Wk {
		goto r6
	}
	*(*int32)(unsafe.Add(a, uint32(uK))) = Wk + 1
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
	nS = Fn7993(m, ik, c+52, -2147483647)
	a = m.M
	Wl = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < Wl {
		goto jy
	}
	Wm = Wl + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = Wm
	if Wm != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
jy:
	Wn = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < Wn {
		goto jz
	}
	Wo = Wn + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = Wo
	if Wo != 0 {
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
	gO = Fn7993(m, gN, c+52, -2147483647)
	a = m.M
	Wp = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < Wp {
		goto jA
	}
	Wq = Wp + -1
	*(*int32)(unsafe.Add(a, uint32(nS))) = Wq
	if Wq != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, nS)
	a = m.M
jA:
	Wr = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < Wr {
		goto jB
	}
	Ws = Wr + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = Ws
	if Ws != 0 {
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
	YN = 0
	YO = b8
	YP = YN
	YQ = YN
	goto r5
r7:
	aTo = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aTp = m.G9
	aTq = m.G1
	Wt = *(*int32)(unsafe.Add(a, uint32(aTq)+uint32(_consts[99])))
	if aTo != aTp {
		goto r8
	}
	aTr = m.Env.PyDict_SetItem(m, I, Wt, gO)
	a = m.M
	Wu = aTr
r9:
	if 0 <= Wu {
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
	aTs = m.Env.PyObject_SetItem(m, I, Wt, gO)
	a = m.M
	Wu = aTs
	goto r9
sa:
	Wv = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < Wv {
		goto jC
	}
	Ww = Wv + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = Ww
	if Ww != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
jC:
	aTt = m.G1
	aTu = *(*int32)(unsafe.Add(a, uint32(aTt)+uint32(_consts[43])))
	gP = Fn7987(m, aTu)
	a = m.M
	if gP == 0 {
		goto jD
	}
	b9 = m.Env.PyDict_New(m)
	a = m.M
	if b9 != 0 {
		goto sb
	}
	Wx = 0
	C = Wx
	D = gP
	E = I
	F = 3087
	G = Wx
	goto e
jD:
	K = I
	L = 0
	N = 3087
	goto g
sb:
	Wy = 0
	Wz = m.G1
	aTv = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[699])))
	aTw = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[702])))
	aTx = m.Env.PyDict_SetItem(m, b9, aTv, aTw)
	a = m.M
	if aTx < Wy {
		qm = Wy
		goto ak
	}
	WA = 0
	WB = m.G1
	aTy = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[179])))
	aTz = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[687])))
	aTA = m.Env.PyDict_SetItem(m, b9, aTy, aTz)
	a = m.M
	if aTA < WA {
		qm = WA
		goto ak
	}
	WC = 0
	WD = m.G1
	aTB = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[140])))
	aTC = *(*int32)(unsafe.Add(a, uint32(WD)+uint32(_consts[171])))
	aTD = m.Env.PyDict_SetItem(m, b9, aTB, aTC)
	a = m.M
	if aTD < WC {
		qm = WC
		goto ak
	}
	qf = 0
	nU = m.G1
	aTE = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[700])))
	aTF = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[113])))
	aTG = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[1])))
	aTH = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[703])))
	fO = Fn7994(m, nU+849744, qf, aTE, qf, aTF, aTG, aTH)
	a = m.M
	if fO == qf {
		qm = qf
		goto ak
	}
	aTI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fO)
	a = m.M
	aTJ = m.G1
	uL = *(*int32)(unsafe.Add(a, uint32(aTJ)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(fO)+64)) = uL
	WE = *(*int32)(unsafe.Add(a, uint32(uL)))
	if 1073741823 < WE {
		goto sc
	}
	*(*int32)(unsafe.Add(a, uint32(uL))) = WE + 1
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
	gQ = Fn7993(m, gP, c+52, -2147483647)
	a = m.M
	WF = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < WF {
		goto jE
	}
	WG = WF + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = WG
	if WG != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
jE:
	WH = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < WH {
		goto jF
	}
	WI = WH + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = WI
	if WI != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
jF:
	if gQ == 0 {
		goto jD
	}
	aTK = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aTL = m.G9
	aTM = m.G1
	WJ = *(*int32)(unsafe.Add(a, uint32(aTM)+uint32(_consts[99])))
	if aTK != aTL {
		goto sd
	}
	aTN = m.Env.PyDict_SetItem(m, I, WJ, gQ)
	a = m.M
	WK = aTN
se:
	if 0 <= WK {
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
	aaq = b9
	aar = gP
	aas = I
	aat = 3087
	aau = qm
	goto ec
sd:
	aTO = m.Env.PyObject_SetItem(m, I, WJ, gQ)
	a = m.M
	WK = aTO
	goto se
sf:
	WL = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < WL {
		goto jG
	}
	WM = WL + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = WM
	if WM != 0 {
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
	WN = m.G1
	aTP = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[699])))
	aTQ = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[704])))
	aTR = m.Env.PyDict_SetItem(m, ca, aTP, aTQ)
	a = m.M
	if aTR < 0 {
		goto al
	}
	WO = m.G1
	aTS = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[179])))
	aTT = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[687])))
	aTU = m.Env.PyDict_SetItem(m, ca, aTS, aTT)
	a = m.M
	if aTU < 0 {
		goto al
	}
	WP = m.G1
	aTV = *(*int32)(unsafe.Add(a, uint32(WP)+uint32(_consts[140])))
	aTW = *(*int32)(unsafe.Add(a, uint32(WP)+uint32(_consts[171])))
	aTX = m.Env.PyDict_SetItem(m, ca, aTV, aTW)
	a = m.M
	if aTX < 0 {
		goto al
	}
	nX = m.G1
	uM = 0
	aTY = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[700])))
	aTZ = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[113])))
	aT0 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[1])))
	aT1 = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[705])))
	cb = Fn7994(m, nX+849760, uM, aTY, uM, aTZ, aT0, aT1)
	a = m.M
	if cb == uM {
		goto al
	}
	aT2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cb)
	a = m.M
	aT3 = m.G1
	uN = *(*int32)(unsafe.Add(a, uint32(aT3)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(cb)+64)) = uN
	WQ = *(*int32)(unsafe.Add(a, uint32(uN)))
	if 1073741823 < WQ {
		goto sg
	}
	*(*int32)(unsafe.Add(a, uint32(uN))) = WQ + 1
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
	aT4 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aT5 = m.G9
	aT6 = m.G1
	WR = *(*int32)(unsafe.Add(a, uint32(aT6)+uint32(_consts[99])))
	if aT4 != aT5 {
		goto sh
	}
	aT7 = m.Env.PyDict_SetItem(m, I, WR, cb)
	a = m.M
	WS = aT7
si:
	WT = 0
	if WT <= WS {
		goto sj
	}
	C = 0
	D = cb
	E = I
	F = 3090
	G = WT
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
	aT8 = m.Env.PyObject_SetItem(m, I, WR, cb)
	a = m.M
	WS = aT8
	goto si
sj:
	WU = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < WU {
		goto jH
	}
	WV = WU + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = WV
	if WV != 0 {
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
	WW = 0
	WX = m.G1
	aT9 = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[49])))
	aUa = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[688])))
	aUb = m.Env.PyDict_SetItem(m, cc, aT9, aUa)
	a = m.M
	if aUb < WW {
		ql = WW
		goto am
	}
	WY = 0
	WZ = m.G1
	aUc = *(*int32)(unsafe.Add(a, uint32(WZ)+uint32(_consts[689])))
	aUd = *(*int32)(unsafe.Add(a, uint32(WZ)+uint32(_consts[70])))
	aUe = m.Env.PyDict_SetItem(m, cc, aUc, aUd)
	a = m.M
	if aUe < WY {
		ql = WY
		goto am
	}
	W0 = 0
	W1 = m.G1
	aUf = *(*int32)(unsafe.Add(a, uint32(W1)+uint32(_consts[140])))
	aUg = *(*int32)(unsafe.Add(a, uint32(W1)+uint32(_consts[102])))
	aUh = m.Env.PyDict_SetItem(m, cc, aUf, aUg)
	a = m.M
	if aUh < W0 {
		ql = W0
		goto am
	}
	qg = 0
	nZ = m.G1
	aUi = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[706])))
	aUj = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[113])))
	aUk = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[1])))
	aUl = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[707])))
	eZ = Fn7994(m, nZ+849776, qg, aUi, qg, aUj, aUk, aUl)
	a = m.M
	if eZ == qg {
		ql = qg
		goto am
	}
	aUm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eZ)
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
	aUn = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aUo = m.G9
	aUp = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(aUp)+uint32(_consts[692])))
	if aUn != aUo {
		goto sk
	}
	aUq = m.Env.PyDict_SetItem(m, I, W2, eZ)
	a = m.M
	W3 = aUq
sl:
	if 0 <= W3 {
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
	aUr = m.Env.PyObject_SetItem(m, I, W2, eZ)
	a = m.M
	W3 = aUr
	goto sl
sm:
	W4 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < W4 {
		goto jI
	}
	W5 = W4 + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = W5
	if W5 != 0 {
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
	W6 = m.G1
	aUs = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[140])))
	aUt = *(*int32)(unsafe.Add(a, uint32(W6)+uint32(_consts[663])))
	aUu = m.Env.PyDict_SetItem(m, fP, aUs, aUt)
	a = m.M
	if aUu < 0 {
		goto jJ
	}
	n1 = m.G1
	uO = 0
	aUv = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[708])))
	aUw = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[113])))
	aUx = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[1])))
	aUy = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[709])))
	e0 = Fn7994(m, n1+849792, uO, aUv, uO, aUw, aUx, aUy)
	a = m.M
	if e0 == uO {
		goto jJ
	}
	aUz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e0)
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
	aUA = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aUB = m.G9
	aUC = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(aUC)+uint32(_consts[695])))
	if aUA != aUB {
		goto sn
	}
	aUD = m.Env.PyDict_SetItem(m, I, W7, e0)
	a = m.M
	W8 = aUD
so:
	W9 = 0
	if W9 <= W8 {
		goto sp
	}
	C = 0
	D = e0
	E = I
	F = 3141
	G = W9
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
	aUE = m.Env.PyObject_SetItem(m, I, W7, e0)
	a = m.M
	W8 = aUE
	goto so
sp:
	Xa = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < Xa {
		goto jK
	}
	Xb = Xa + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = Xb
	if Xb != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
jK:
	Xc = m.G1
	aUF = *(*int32)(unsafe.Add(a, uint32(Xc)+uint32(_consts[4])))
	aUG = *(*int32)(unsafe.Add(a, uint32(Xc)+uint32(_consts[696])))
	aUH = m.G8
	gR = Fn7992(m, aUH, aUG, aUF, I)
	a = m.M
	if gR == 0 {
		K = I
		L = 0
		N = 3071
		goto g
	}
	aUI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gR)
	a = m.M
	Xd = 0
	Xe = m.G1
	aUJ = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[1])))
	aUK = *(*int32)(unsafe.Add(a, uint32(Xe)+uint32(_consts[696])))
	aUL = m.Env.PyDict_SetItem(m, aUJ, aUK, gR)
	a = m.M
	if !(Xd <= aUL) {
		C = 0
		D = gR
		E = I
		F = 3071
		G = Xd
		goto e
	}
	Xf = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < Xf {
		goto jL
	}
	Xg = Xf + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = Xg
	if Xg != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
jL:
	Xh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Xh {
		goto jM
	}
	Xi = Xh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = Xi
	if Xi != 0 {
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
	Xj = m.G1
	aUM = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[710])))
	aUN = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[101])))
	aUO = m.Env.PyDict_SetItem(m, e1, aUM, aUN)
	a = m.M
	if aUO < 0 {
		goto dE
	}
	Xk = m.G1
	aUP = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[140])))
	aUQ = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[711])))
	aUR = m.Env.PyDict_SetItem(m, e1, aUP, aUQ)
	a = m.M
	if aUR < 0 {
		goto dE
	}
	n3 = m.G1
	uP = 0
	aUS = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[712])))
	aUT = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[113])))
	aUU = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[1])))
	aUV = *(*int32)(unsafe.Add(a, uint32(n3)+uint32(_consts[713])))
	fQ = Fn7994(m, n3+849808, uP, aUS, uP, aUT, aUU, aUV)
	a = m.M
	if fQ == uP {
		goto dE
	}
	aUW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fQ)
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
	Xl = 0
	Xm = m.G1
	aUX = *(*int32)(unsafe.Add(a, uint32(Xm)+uint32(_consts[1])))
	aUY = *(*int32)(unsafe.Add(a, uint32(Xm)+uint32(_consts[712])))
	aUZ = m.Env.PyDict_SetItem(m, aUX, aUY, fQ)
	a = m.M
	if Xl <= aUZ {
		goto sq
	}
	fd = 0
	fe = fQ
	ff = 3145
	fg = Xl
	goto y
dE:
	af = e1
	ag = 3145
	goto l
sq:
	Xn = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < Xn {
		goto jN
	}
	Xo = Xn + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = Xo
	if Xo != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
jN:
	Xp = 3173
	aU0 = m.G1
	aU1 = *(*int32)(unsafe.Add(a, uint32(aU0)+uint32(_consts[123])))
	n5 = Fn7987(m, aU1)
	a = m.M
	if n5 == 0 {
		w = 1
		q = c
		x = Xp
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	aU2 = m.G1
	aU3 = *(*int32)(unsafe.Add(a, uint32(aU2)+uint32(_consts[714])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aU3
	il = Fn7993(m, n5, c+52, -2147483647)
	a = m.M
	Xq = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < Xq {
		goto jO
	}
	Xr = Xq + -1
	*(*int32)(unsafe.Add(a, uint32(n5))) = Xr
	if Xr != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, n5)
	a = m.M
jO:
	if il == 0 {
		w = 1
		q = c
		x = Xp
		goto c
	}
	n6 = 0
	Xs = m.G1
	aU4 = *(*int32)(unsafe.Add(a, uint32(Xs)+uint32(_consts[1])))
	aU5 = *(*int32)(unsafe.Add(a, uint32(Xs)+uint32(_consts[714])))
	aU6 = m.Env.PyDict_SetItem(m, aU4, aU5, il)
	a = m.M
	if !(n6 <= aU6) {
		qR = 0
		qS = il
		qT = 3173
		qU = n6
		goto R
	}
	Xt = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < Xt {
		goto jP
	}
	Xu = Xt + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = Xu
	if Xu != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
jP:
	aU7 = m.G1
	aU8 = *(*int32)(unsafe.Add(a, uint32(aU7)+uint32(_consts[37])))
	cd = Fn7987(m, aU8)
	a = m.M
	if cd == 0 {
		w = 1
		q = c
		x = 3175
		goto c
	}
	aU9 = m.G22
	if cd == aU9 {
		goto jQ
	}
	aVa = m.G21
	if cd == aVa {
		goto jQ
	}
	aVb = m.G5
	if cd != aVb {
		goto sr
	}
jQ:
	aVc = m.G22
	Xw = base.B2i32(cd == aVc)
ss:
	Xx = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Xx {
		goto jR
	}
	Xy = Xx + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Xy
	if Xy != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
jR:
	if Xw == 0 {
		goto st
	}
	aVd = m.G1
	aVe = *(*int32)(unsafe.Add(a, uint32(aVd)+uint32(_consts[38])))
	fR = Fn7987(m, aVe)
	a = m.M
	if fR != 0 {
		goto su
	}
	w = 1
	q = c
	x = 3176
	goto c
sr:
	Xv = m.Env.PyObject_IsTrue(m, cd)
	a = m.M
	if 0 <= Xv {
		Xw = Xv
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
	m.Env.X_Py_Dealloc(m, Yr)
	a = m.M
	goto O
st:
	qh = m.G1
	aVl = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[4])))
	XI = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[715])))
	aVm = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[113])))
	aVn = *(*int32)(unsafe.Add(a, uint32(qh)+uint32(_consts[716])))
	P = Fn7991(m, 0, aVl, XI, XI, aVm, aVn)
	a = m.M
	if P != 0 {
		goto sw
	}
	w = 1
	q = c
	x = 3180
	goto c
su:
	aVf = m.G1
	aVg = *(*int32)(unsafe.Add(a, uint32(aVf)+uint32(_consts[714])))
	im = Fn7987(m, aVg)
	a = m.M
	if im == 0 {
		qR = 0
		qS = fR
		qT = 3176
		qU = n6
		goto R
	}
	aVh = m.G47
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aVh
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
	Xz = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < Xz {
		goto jT
	}
	XA = Xz + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = XA
	if XA != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
jT:
	io = Fn7988(m, fR, in)
	a = m.M
	if io == 0 {
		y = fR
		z = in
		A = 3176
		B = n6
		goto d
	}
	XB = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < XB {
		goto jU
	}
	XC = XB + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = XC
	if XC != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
jU:
	XD = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < XD {
		goto jV
	}
	XE = XD + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = XE
	if XE != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
jV:
	XF = m.G1
	aVi = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[1])))
	aVj = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[715])))
	aVk = m.Env.PyDict_SetItem(m, aVi, aVj, io)
	a = m.M
	if !(0 <= aVk) {
		aG = io
		aH = 3176
		goto r
	}
	XG = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < XG {
		goto O
	}
	XH = XG + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = XH
	if XH == 0 {
		Yr = io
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
	XJ = m.G1
	aVo = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[710])))
	aVp = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[714])))
	aVq = m.Env.PyDict_SetItem(m, e2, aVo, aVp)
	a = m.M
	if aVq < 0 {
		goto dG
	}
	XK = m.G1
	aVr = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[140])))
	aVs = *(*int32)(unsafe.Add(a, uint32(XK)+uint32(_consts[714])))
	aVt = m.Env.PyDict_SetItem(m, e2, aVr, aVs)
	a = m.M
	if aVt < 0 {
		goto dG
	}
	n7 = m.G1
	aVu = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[717])))
	XL = 0
	aVv = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[113])))
	aVw = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[1])))
	aVx = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[718])))
	fS = Fn7994(m, n7+849824, 2, aVu, XL, aVv, aVw, aVx)
	a = m.M
	if fS == XL {
		goto dG
	}
	aVy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fS)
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
	gS = Fn7999(m, fS)
	a = m.M
	if gS == 0 {
		uW = fS
		uX = 0
		uY = 3227
		goto dH
	}
	XM = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < XM {
		goto jW
	}
	XN = XM + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = XN
	if XN != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
jW:
	aVz = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aVA = m.G9
	aVB = m.G1
	XO = *(*int32)(unsafe.Add(a, uint32(aVB)+uint32(_consts[719])))
	if aVz != aVA {
		goto sx
	}
	aVC = m.Env.PyDict_SetItem(m, P, XO, gS)
	a = m.M
	XP = aVC
sy:
	if 0 <= XP {
		goto sz
	}
	K = gS
	L = P
	N = 3227
	goto g
sx:
	aVD = m.Env.PyObject_SetItem(m, P, XO, gS)
	a = m.M
	XP = aVD
	goto sy
sz:
	XQ = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < XQ {
		goto jX
	}
	XR = XQ + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = XR
	if XR != 0 {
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
	XS = m.G1
	aVE = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[49])))
	aVF = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[47])))
	aVG = m.Env.PyDict_SetItem(m, ce, aVE, aVF)
	a = m.M
	if aVG < 0 {
		goto an
	}
	XT = m.G1
	aVH = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[689])))
	aVI = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[70])))
	aVJ = m.Env.PyDict_SetItem(m, ce, aVH, aVI)
	a = m.M
	if aVJ < 0 {
		goto an
	}
	XU = m.G1
	aVK = *(*int32)(unsafe.Add(a, uint32(XU)+uint32(_consts[140])))
	aVL = *(*int32)(unsafe.Add(a, uint32(XU)+uint32(_consts[102])))
	aVM = m.Env.PyDict_SetItem(m, ce, aVK, aVL)
	a = m.M
	if aVM < 0 {
		goto an
	}
	n9 = m.G1
	uQ = 0
	aVN = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[720])))
	aVO = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[113])))
	aVP = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[1])))
	aVQ = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[721])))
	e3 = Fn7994(m, n9+849840, uQ, aVN, uQ, aVO, aVP, aVQ)
	a = m.M
	if e3 == uQ {
		goto an
	}
	aVR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e3)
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
	aVS = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aVT = m.G9
	aVU = m.G1
	XV = *(*int32)(unsafe.Add(a, uint32(aVU)+uint32(_consts[692])))
	if aVS != aVT {
		goto sA
	}
	aVV = m.Env.PyDict_SetItem(m, P, XV, e3)
	a = m.M
	XW = aVV
sB:
	XX = 0
	if XX <= XW {
		goto sC
	}
	uW = e3
	uX = XX
	uY = 3230
	goto dH
sA:
	aVW = m.Env.PyObject_SetItem(m, P, XV, e3)
	a = m.M
	XW = aVW
	goto sB
sC:
	XY = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < XY {
		goto jY
	}
	XZ = XY + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = XZ
	if XZ != 0 {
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
	X0 = 0
	X1 = m.G1
	aVX = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[140])))
	aVY = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[663])))
	aVZ = m.Env.PyDict_SetItem(m, e4, aVX, aVY)
	a = m.M
	if !(X0 <= aVZ) {
		uW = e4
		uX = X0
		uY = 3235
		goto dH
	}
	uR = 0
	ob = m.G1
	aV0 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[722])))
	aV1 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[113])))
	aV2 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[1])))
	aV3 = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[723])))
	e5 = Fn7994(m, ob+849856, uR, aV0, uR, aV1, aV2, aV3)
	a = m.M
	if e5 == 0 {
		iu = 0
		iv = e4
		iw = 3235
		ix = P
		iy = uR
		goto E
	}
	aV4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e5)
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
	aV5 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aV6 = m.G9
	aV7 = m.G1
	X2 = *(*int32)(unsafe.Add(a, uint32(aV7)+uint32(_consts[695])))
	if aV5 != aV6 {
		goto sD
	}
	aV8 = m.Env.PyDict_SetItem(m, P, X2, e5)
	a = m.M
	X3 = aV8
sE:
	if 0 <= X3 {
		goto sF
	}
	K = e5
	L = P
	N = 3235
	goto g
sD:
	aV9 = m.Env.PyObject_SetItem(m, P, X2, e5)
	a = m.M
	X3 = aV9
	goto sE
sF:
	X4 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < X4 {
		goto jZ
	}
	X5 = X4 + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = X5
	if X5 != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
jZ:
	X6 = m.G1
	aWa = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[4])))
	aWb = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[715])))
	aWc = m.G8
	aS = Fn7992(m, aWc, aWb, aWa, P)
	a = m.M
	if aS == 0 {
		aG = P
		aH = 3180
		goto r
	}
	aWd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	od = 3179
	aWe = m.G1
	aWf = *(*int32)(unsafe.Add(a, uint32(aWe)+uint32(_consts[20])))
	fT = Fn7987(m, aWf)
	a = m.M
	if fT == 0 {
		K = aS
		L = P
		N = od
		goto g
	}
	aWg = m.G1
	X7 = *(*int32)(unsafe.Add(a, uint32(aWg)+uint32(_consts[156])))
	aWh = *(*int32)(unsafe.Add(a, uint32(fT)+4))
	X8 = *(*int32)(unsafe.Add(a, uint32(aWh)+72))
	if X8 == 0 {
		goto sG
	}
	aWi = m.T0[X8].(func(*base.Module, int32, int32) int32)(m, fT, X7)
	a = m.M
	gT = aWi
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
	aWj = m.Env.PyObject_GetAttr(m, fT, X7)
	a = m.M
	gT = aWj
	goto sH
sI:
	X9 = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < X9 {
		goto j0
	}
	Ya = X9 + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = Ya
	if Ya != 0 {
		goto j0
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
j0:
	aWk = m.G22
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aWk
	uS = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = uS
	aWl = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(aWl)+uint32(_consts[157])))
	if gU == 0 {
		qo = gT
		qp = uS
		qq = aS
		qr = P
		qs = od
		goto c4
	}
	Yb = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < Yb {
		goto sJ
	}
	*(*int32)(unsafe.Add(a, uint32(gU))) = Yb + 1
sJ:
	oe = m.Env.PyObject_Vectorcall(m, gT, c+52, int32(-2147483648), gU)
	a = m.M
	Yc = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < Yc {
		goto j1
	}
	Yd = Yc + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = Yd
	if Yd != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
j1:
	Ye = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < Ye {
		goto j2
	}
	Yf = Ye + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = Yf
	if Yf != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
j2:
	if oe == 0 {
		YV = uS
		YW = aS
		YX = P
		YY = od
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	ip = Fn7993(m, oe, c+52, -2147483647)
	a = m.M
	Yg = *(*int32)(unsafe.Add(a, uint32(oe)))
	if 1073741823 < Yg {
		goto j3
	}
	Yh = Yg + -1
	*(*int32)(unsafe.Add(a, uint32(oe))) = Yh
	if Yh != 0 {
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
	Yi = 0
	Yj = m.G1
	aWm = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[1])))
	aWn = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[715])))
	aWo = m.Env.PyDict_SetItem(m, aWm, aWn, ip)
	a = m.M
	if !(Yi <= aWo) {
		Yk = 0
		aJ = Yk
		an = ip
		aK = aS
		aL = Yk
		aM = 3180
		aN = P
		aO = Yi
		goto s
	}
	Yl = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < Yl {
		goto j4
	}
	Ym = Yl + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = Ym
	if Ym != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
j4:
	Yn = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Yn {
		goto j5
	}
	Yo = Yn + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = Yo
	if Yo != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
j5:
	Yp = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Yp {
		goto O
	}
	Yq = Yp + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = Yq
	if Yq != 0 {
		goto O
	}
	Yr = P
	goto jS
sv:
	Ys = m.G1
	aWp = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[460])))
	aWq = *(*int32)(unsafe.Add(a, uint32(Ys)+uint32(_consts[724])))
	aWr = m.Env.PyDict_SetItem(m, e6, aWp, aWq)
	a = m.M
	if aWr < 0 {
		goto dL
	}
	Yt = m.G1
	aWs = *(*int32)(unsafe.Add(a, uint32(Yt)+uint32(_consts[140])))
	aWt = *(*int32)(unsafe.Add(a, uint32(Yt)+uint32(_consts[725])))
	aWu = m.Env.PyDict_SetItem(m, e6, aWs, aWt)
	a = m.M
	if aWu < 0 {
		goto dL
	}
	of = m.G1
	uT = 0
	aWv = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[726])))
	aWw = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[113])))
	aWx = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[1])))
	aWy = *(*int32)(unsafe.Add(a, uint32(of)+uint32(_consts[727])))
	fU = Fn7994(m, of+849872, uT, aWv, uT, aWw, aWx, aWy)
	a = m.M
	if fU == uT {
		goto dL
	}
	aWz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fU)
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
	Yu = 0
	Yv = m.G1
	aWA = *(*int32)(unsafe.Add(a, uint32(Yv)+uint32(_consts[1])))
	aWB = *(*int32)(unsafe.Add(a, uint32(Yv)+uint32(_consts[726])))
	aWC = m.Env.PyDict_SetItem(m, aWA, aWB, fU)
	a = m.M
	if Yu <= aWC {
		goto sK
	}
	K = fU
	L = Yu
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
	Yw = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < Yw {
		goto j6
	}
	Yx = Yw + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = Yx
	if Yx != 0 {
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
	Yy = m.G1
	aWD = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[152])))
	aWE = *(*int32)(unsafe.Add(a, uint32(Yy)+uint32(_consts[47])))
	aWF = m.Env.PyDict_SetItem(m, e7, aWD, aWE)
	a = m.M
	if aWF < 0 {
		goto dN
	}
	Yz = m.G1
	aWG = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[140])))
	aWH = *(*int32)(unsafe.Add(a, uint32(Yz)+uint32(_consts[728])))
	aWI = m.Env.PyDict_SetItem(m, e7, aWG, aWH)
	a = m.M
	if aWI < 0 {
		goto dN
	}
	oh = m.G1
	uU = 0
	aWJ = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[729])))
	aWK = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[113])))
	aWL = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[1])))
	aWM = *(*int32)(unsafe.Add(a, uint32(oh)+uint32(_consts[730])))
	fV = Fn7994(m, oh+849888, uU, aWJ, uU, aWK, aWL, aWM)
	a = m.M
	if fV == uU {
		goto dN
	}
	aWN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fV)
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
	YA = m.G1
	aWO = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[1])))
	aWP = *(*int32)(unsafe.Add(a, uint32(YA)+uint32(_consts[729])))
	aWQ = m.Env.PyDict_SetItem(m, aWO, aWP, fV)
	a = m.M
	if 0 <= aWQ {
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
	YB = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < YB {
		goto j7
	}
	YC = YB + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = YC
	if YC != 0 {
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
	YD = m.G1
	aWR = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[152])))
	aWS = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[85])))
	aWT = m.Env.PyDict_SetItem(m, e8, aWR, aWS)
	a = m.M
	if aWT < 0 {
		goto dP
	}
	YE = m.G1
	aWU = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[140])))
	aWV = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[472])))
	aWW = m.Env.PyDict_SetItem(m, e8, aWU, aWV)
	a = m.M
	if aWW < 0 {
		goto dP
	}
	oj = m.G1
	uV = 0
	aWX = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[731])))
	aWY = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[113])))
	aWZ = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[1])))
	aW0 = *(*int32)(unsafe.Add(a, uint32(oj)+uint32(_consts[732])))
	fW = Fn7994(m, oj+849904, uV, aWX, uV, aWY, aWZ, aW0)
	a = m.M
	if fW == uV {
		goto dP
	}
	aW1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fW)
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
	YF = 0
	YG = m.G1
	aW2 = *(*int32)(unsafe.Add(a, uint32(YG)+uint32(_consts[1])))
	aW3 = *(*int32)(unsafe.Add(a, uint32(YG)+uint32(_consts[731])))
	aW4 = m.Env.PyDict_SetItem(m, aW2, aW3, fW)
	a = m.M
	if YF <= aW4 {
		goto sM
	}
	K = fW
	L = YF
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
	YH = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < YH {
		goto j8
	}
	YI = YH + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = YI
	if YI != 0 {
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
	YJ = 0
	YK = m.G1
	aW5 = *(*int32)(unsafe.Add(a, uint32(YK)+uint32(_consts[1])))
	aW6 = *(*int32)(unsafe.Add(a, uint32(YK)+uint32(_consts[733])))
	aW7 = m.Env.PyDict_SetItem(m, aW5, aW6, iq)
	a = m.M
	if !(YJ <= aW7) {
		K = iq
		L = YJ
		N = 1
		goto g
	}
	YL = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < YL {
		fp = c
		goto x
	}
	YM = YL + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = YM
	if YM != 0 {
		fp = c
		goto x
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
	fp = c
	goto x
kd:
	aXf = m.Env.PyErr_Occurred(m)
	a = m.M
	if aXf != 0 {
		fp = q
		goto x
	}
	aXg = m.G1
	aXh = m.G3
	aXi = *(*int32)(unsafe.Add(a, uint32(aXh)))
	m.Env.PyErr_SetString(m, aXi, aXg+78467)
	a = m.M
	fp = q
	goto x
kf:
	aa5 = 0
	goto kg
}
