//go:build !arm64 && !amd64

package p3

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p2"
	"unsafe"
)

func Fn5529(m *base.Module, l0 int32) int32 {
	a := m.M
	var cK, anI, b, anJ, yh, anK, anL, anM, yi, yj, hK, ce, yk, yl, ym, yn int32
	var yo, yp, ly, anN, anO, anP, anQ, lz, yq, lA, yr, anR, lB, anS, f7, lC int32
	var anT, ys, lD, yt, yu, lE, yv, yw, lF, aM, f8, yx, yy, lG, anU, anV int32
	var eN, hL, cL, anW, anX, yz, yA, anY, yB, yC, lH, f9, anZ, an0, lI, hM int32
	var lJ, lK, hN, hO, lL, hP, lM, lN, an1, yD, yE, hQ, an2, hR, yF, yG int32
	var an3, yH, yI, an4, ga, yJ, an5, yK, an6, yL, an7, yM, an8, yN, yO, yP int32
	var lO, yQ, an9, aoa, aob, yR, lP, aoc, yS, lQ, aod, aoe, yT, gb, yU, yV int32
	var yW, yX, aof, aog, yY, aoh, aoi, lR, yZ, aoj, y0, aok, aol, aom, y1, lS int32
	var aon, aoo, aop, aoq, lT, aor, aos, y2, y3, aot, aou, bR, lU, y4, aov, y5 int32
	var aow, y6, aox, hS, aoy, hT, aoz, aoA, aoB, aoC, hU, lV, y7, y8, y9, lW int32
	var za, aoD, aoE, aoF, lX, zb, zc, lY, aoG, lZ, zd, aoH, aoI, aoJ, l1, ze int32
	var zf, l2, aoK, l3, zg, aoL, aoM, aoN, l4, zh, zi, l5, l6, zj, zk, zl int32
	var aoO, ax, aoP, hV, hW, aoQ, zm, l7, hX, aoR, aoS, aoT, gc, l8, zn, zo int32
	var l9, ma, zp, zq, zr, gd, aoU, aoV, aoW, aoX, hY, be, ge, zs, zt, zu int32
	var zv, zw, mb, aoY, aoZ, ao0, mc, zx, zy, zz, ao1, md, ao2, ao3, ao4, me int32
	var zA, zB, zC, ao5, mf, ao6, ao7, ao8, mg, zD, zE, zF, ao9, mh, apa, apb int32
	var apc, mi, zG, zH, zI, apd, mj, eO, ape, apf, apg, mk, zJ, zK, ml, mm int32
	var zL, zM, zN, zO, aph, hZ, api, h0, mn, apj, zP, mo, eP, apk, apl, apm int32
	var mp, zQ, zR, mq, mr, zS, zT, zU, apn, a1, apo, h1, h2, app, zV, ms int32
	var mt, apq, apr, aps, h3, mu, zW, zX, mv, mw, zY, zZ, z0, mx, apt, h4 int32
	var bS, h5, z1, z2, z3, z4, my, apu, apv, apw, mz, z5, z6, z7, apx, mA int32
	var apy, apz, apA, mB, z8, z9, Aa, apB, mC, apC, apD, apE, mD, Ab, Ac, Ad int32
	var apF, mE, eQ, apG, apH, apI, mF, Ae, Af, mG, mH, Ag, Ah, Ai, Aj, apJ int32
	var h6, apK, h7, mI, apL, Ak, mJ, eR, apM, apN, apO, mK, Al, Am, mL, mM int32
	var An, Ao, Ap, apP, gf, apQ, h8, h9, apR, apS, mN, mO, Aq, apT, apU, apV int32
	var ia, mP, Ar, As, mQ, At, Au, ib, gg, Av, apW, apX, mR, Aw, apY, apZ int32
	var ap0, mS, Ax, Ay, Az, AA, ap1, mT, ap2, mU, ap3, AB, mV, ap4, ap5, ap6 int32
	var mW, AC, AD, mX, AE, AF, ic, ap7, ap8, ap9, eS, aqa, id, aqb, aqc, aqd int32
	var aqe, ie, AG, aqf, ak, AH, AI, J, AJ, AK, AL, V, AM, AN, aqg, B int32
	var aqh, aqi, AO, AP, ig, cf, AQ, aqj, aqk, aql, gh, aqm, aqn, aqo, aqp, cg int32
	var aqq, gi, cM, AR, AS, aqr, aqs, aqt, AT, aqu, aqv, AU, AV, AW, ih, bT int32
	var AX, aqw, aqx, aqy, AY, aqz, aqA, aqB, gj, aqC, aqD, aqE, aqF, ch, aqG, gk int32
	var cN, AZ, A0, aqH, aqI, aqJ, A1, aqK, aqL, A2, A3, A4, ii, bC, A5, aqM int32
	var aqN, aqO, A6, aqP, aqQ, aqR, A7, aqS, aqT, aqU, gl, aqV, aqW, aqX, aqY, ci int32
	var aqZ, gm, cO, A8, A9, aq0, aq1, aq2, Ba, aq3, aq4, Bb, Bc, Bd, ij, bD int32
	var Be, aq5, aq6, aq7, Bf, aq8, aq9, ara, Bg, arb, arc, ard, gn, are, arf, arg int32
	var arh, cj, ari, gp, cP, Bh, Bi, arj, ark, arl, Bj, arm, arn, Bk, Bl, Bm int32
	var ik, bE, Bn, aro, arp, arq, Bo, arr, ars, art, Bp, aru, arv, arw, gq, arx int32
	var ary, arz, arA, ck, arB, gr, cQ, Bq, Br, arC, arD, arE, Bs, arF, arG, Bt int32
	var Bu, Bv, arH, arI, cR, arJ, Bw, arK, arL, arM, Bx, By, Bz, BA, BB, BC int32
	var BD, BE, arN, mY, arO, arP, arQ, arR, arS, arT, arU, mZ, m0, eT, BF, m1 int32
	var BG, BH, il, BI, arV, BJ, BK, m2, m3, BL, BM, m4, arW, m5, BN, arX int32
	var BO, BP, arY, bf, arZ, m6, ar0, ar1, ar2, im, BQ, BR, BS, m7, BT, ar3 int32
	var ar4, ar5, ar6, ar7, ar8, BU, BV, ar9, asa, BW, m8, BX, BY, m9, asb, asc int32
	var asd, ase, na, asf, BZ, asg, ash, asi, asj, nb, B0, B1, B2, B3, nc, B4 int32
	var B5, nd, ne, B6, B7, B8, ask, asl, nf, cl, B9, ng, Ca, Cb, in, Cc int32
	var asm, Cd, a2, io, nh, Ce, Cf, ni, nj, Cg, Ch, Ci, asn, nk, nl, aso int32
	var asp, asq, ip, Cj, Ck, Cl, nm, Cm, asr, ass, ast, Cn, asu, asv, asw, asx int32
	var Co, asy, asz, asA, asB, nn, asC, asD, asE, Cp, Cq, asF, asG, Cr, no, Cs int32
	var Ct, np, asH, asI, asJ, Cu, asK, asL, asM, asN, Cv, Cw, nq, asO, asP, asQ int32
	var Cx, asR, asS, asT, asU, Cy, Cz, nr, asV, asW, asX, CA, asY, asZ, as0, as1 int32
	var CB, CC, as2, as3, as4, as5, CD, ns, as6, CE, as7, as8, as9, ata, nt, CF int32
	var CG, nu, CH, CI, nv, CJ, CK, iq, CL, CM, atb, atc, eU, nw, cm, CN int32
	var CO, CP, CQ, cS, CR, CS, CT, CU, CV, atd, bU, ir, CW, ate, CX, CY int32
	var atf, nx, atg, ny, ath, ati, atj, is, CZ, C0, C1, nz, C2, atk, atl, atm int32
	var C3, atn, ato, atp, atq, C4, atr, ats, att, atu, nA, atv, atw, atx, C5, C6 int32
	var aty, atz, C7, nB, C8, C9, nC, atA, atB, atC, Da, atD, atE, atF, atG, Db int32
	var Dc, nD, atH, atI, atJ, Dd, atK, atL, atM, atN, De, Df, atO, atP, atQ, atR int32
	var Dg, nE, atS, Dh, atT, atU, atV, atW, nF, Di, Dj, nG, Dk, Dl, Dm, Dn int32
	var nH, Do, Dp, gs, atX, atY, nI, cn, aD, a3, nJ, Dq, Dr, Ds, atZ, Dt int32
	var Du, nK, nL, Dv, Dw, nM, at0, nN, Dx, at1, Dy, Dz, at2, nO, at3, at4 int32
	var at5, DA, DB, aE, DC, at6, at7, at8, DD, at9, aua, aub, DE, auc, aud, aue int32
	var DF, auf, aug, auh, DG, aui, auj, auk, DH, aul, aum, aun, DI, auo, aup, auq int32
	var nP, aur, aus, aut, DJ, auu, auv, DK, DL, DM, nQ, auw, aux, auy, DN, auz int32
	var auA, auB, auC, DO, DP, nR, auD, auE, auF, DQ, auG, auH, auI, auJ, DR, DS int32
	var nS, auK, auL, auM, DT, auN, auO, auP, auQ, DU, DV, nT, auR, auS, auT, DW int32
	var auU, auV, auW, auX, DX, DY, nU, auY, auZ, au0, DZ, au1, au2, au3, au4, D0 int32
	var D1, au5, au6, au7, au8, au9, D2, cT, ava, D3, avb, avc, avd, D4, D5, D6 int32
	var nV, D7, D8, nW, D9, Ea, nX, Eb, Ec, Ed, ave, avf, nY, cU, Ee, nZ int32
	var Ef, Eg, it, Eh, avg, Ei, Ej, n0, Ek, El, n1, avh, n2, Em, avi, En int32
	var Eo, avj, ac, avk, n3, avl, avm, avn, iu, Ep, Eq, Er, n4, Es, avo, avp int32
	var avq, Et, avr, avs, avt, avu, Eu, avv, avw, avx, avy, avz, avA, avB, Ev, Ew int32
	var avC, avD, Ex, n5, Ey, Ez, avE, avF, avG, EA, avH, avI, avJ, avK, EB, EC int32
	var avL, avM, avN, ED, avO, avP, avQ, avR, EE, EF, avS, avT, avU, avV, EG, n6 int32
	var avW, EH, avX, avY, avZ, av0, n7, EI, EJ, EK, EL, n8, EM, EN, n9, EO int32
	var EP, EQ, av1, av2, oa, cV, ER, ob, ES, ET, iv, EU, av3, EV, bg, gt int32
	var oc, EW, EX, od, oe, EY, EZ, E0, av4, of, og, av5, av6, av7, iw, E1 int32
	var E2, E3, oh, E4, av8, av9, awa, E5, awb, awc, awd, awe, E6, awf, awg, awh int32
	var awi, oi, awj, awk, awl, E7, E8, awm, awn, E9, oj, Fa, Fb, ok, awo, awp int32
	var awq, Fc, awr, aws, awt, awu, Fd, Fe, ol, awv, aww, awx, Ff, awy, awz, awA int32
	var awB, Fg, Fh, awC, awD, awE, awF, Fi, om, awG, Fj, awH, awI, awJ, awK, on int32
	var Fk, Fl, oo, Fm, Fn, op, Fo, Fp, Fq, Fr, awL, awM, eV, oq, bF, Fs int32
	var Ft, Fu, Fv, cW, Fw, Fx, Fy, Fz, FA, awN, bh, or, FB, awO, FC, FD int32
	var awP, os, awQ, ot, awR, awS, awT, ix, FE, FF, FG, ou, FH, awU, awV, awW int32
	var ov, awX, awY, awZ, FI, FJ, aw0, aw1, FK, ow, FL, FM, FN, iy, aw2, aw3 int32
	var eW, iz, FO, aw4, cX, FP, aw5, FQ, FR, FS, FT, ox, oy, aw6, aw7, aw8 int32
	var FU, aw9, axa, FV, oz, FW, FX, oA, axb, axc, axd, axe, oB, axf, FY, axg int32
	var axh, axi, axj, oC, FZ, F0, oD, F1, F2, F3, F4, oE, F5, F6, F7, axk int32
	var axl, oF, eX, bV, bi, oG, F8, F9, Ga, axm, Gb, Gc, oH, Gd, Ge, oI int32
	var axn, oJ, Gf, axo, Gg, Gh, axp, oK, axq, axr, axs, Gi, Gj, bW, Gk, axt int32
	var axu, axv, Gl, axw, axx, axy, oL, axz, axA, axB, Gm, axC, axD, Gn, Go, Gp int32
	var oM, axE, axF, axG, Gq, axH, axI, axJ, axK, Gr, Gs, axL, axM, axN, axO, axP int32
	var Gt, cY, axQ, Gu, axR, axS, axT, Gv, Gw, Gx, oN, Gy, Gz, oO, GA, GB int32
	var oP, GC, GD, GE, axU, axV, oQ, bj, GF, oR, GG, GH, iA, GI, axW, GJ int32
	var GK, oS, GL, GM, oT, axX, oU, GN, axY, GO, GP, axZ, C, ax0, oV, ax1 int32
	var ax2, ax3, iB, GQ, GR, GS, oW, GT, ax4, ax5, ax6, GU, ax7, ax8, ax9, aya int32
	var GV, ayb, ayc, ayd, aye, GW, ayf, ayg, ayh, ayi, GX, ayj, ayk, ayl, aym, ayn int32
	var ayo, ayp, GY, GZ, ayq, ayr, G2, oX, G4, G8, ays, ayt, ayu, G9, ayv, ayw int32
	var ayx, ayy, Ha, Hb, ayz, ayA, ayB, Hc, ayC, ayD, ayE, ayF, Hd, He, ayG, ayH int32
	var ayI, Hf, ayJ, ayK, ayL, ayM, Hg, Hh, ayN, ayO, ayP, Hi, ayQ, ayR, ayS, ayT int32
	var Hj, Hk, ayU, ayV, ayW, Hl, ayX, ayY, ayZ, ay0, Hm, Hn, ay1, ay2, ay3, ay4 int32
	var Ho, oY, ay5, Hp, ay6, ay7, ay8, ay9, oZ, Hq, Hr, Hs, Ht, o0, Hu, Hv int32
	var o1, Hw, Hx, Hy, aza, azb, o2, bX, Hz, o3, HA, HB, iC, HC, azc, HD int32
	var bG, gu, o4, HE, HF, o5, o6, HG, HH, HI, azd, o7, o8, aze, azf, azg int32
	var iD, HJ, HK, HL, o9, HM, azh, azi, azj, HN, azk, azl, azm, azn, pa, azo int32
	var azp, azq, HO, HP, azr, azs, HQ, pb, HR, HS, pc, azt, azu, azv, HT, azw int32
	var azx, azy, azz, HU, HV, azA, azB, azC, azD, HW, pd, azE, HX, azF, azG, azH int32
	var azI, pe, HY, HZ, pf, H0, H1, pg, H2, H3, H4, H5, azJ, azK, eY, gv int32
	var azL, azM, H6, iE, H7, H8, H9, azN, azO, azP, azQ, gw, ph, Ia, Ib, Ic int32
	var azR, azS, pi, j, bk, pj, Id, Ie, If, azT, Ig, Ih, pk, Ii, Ij, pl int32
	var azU, pm, Ik, azV, Il, Im, azW, pn, azX, azY, azZ, In, Io, k, gx, Ip int32
	var az0, az1, az2, Iq, az3, az4, az5, Ir, az6, az7, az8, Is, az9, aAa, aAb, It int32
	var aAc, aAd, aAe, Iu, aAf, aAg, aAh, Iv, aAi, aAj, aAk, Iw, aAl, aAm, aAn, Ix int32
	var aAo, aAp, aAq, Iy, aAr, aAs, aAt, Iz, aAu, aAv, aAw, IA, aAx, aAy, aAz, IB int32
	var aAA, aAB, aAC, IC, aAD, aAE, aAF, ID, aAG, aAH, aAI, IE, aAJ, aAK, aAL, IF int32
	var aAM, aAN, aAO, IG, aAP, aAQ, aAR, IH, aAS, aAT, aAU, II, aAV, aAW, aAX, IJ int32
	var aAY, aAZ, aA0, IK, aA1, aA2, aA3, IL, aA4, aA5, aA6, IM, aA7, aA8, aA9, IN int32
	var aBa, aBb, aBc, IO, aBd, aBe, aBf, IP, aBg, aBh, aBi, IQ, aBj, aBk, aBl, IR int32
	var aBm, aBn, aBo, IS, aBp, aBq, aBr, IT, aBs, aBt, aBu, IU, aBv, aBw, aBx, IV int32
	var aBy, aBz, aBA, IW, aBB, aBC, aBD, IX, aBE, aBF, aBG, IY, aBH, aBI, aBJ, IZ int32
	var aBK, aBL, aBM, I0, aBN, aBO, aBP, I1, aBQ, aBR, aBS, I2, aBT, aBU, aBV, I3 int32
	var aBW, aBX, aBY, I4, aBZ, aB0, aB1, I5, aB2, aB3, aB4, I6, aB5, aB6, aB7, I7 int32
	var aB8, aB9, aCa, I8, aCb, aCc, aCd, I9, aCe, aCf, aCg, Ja, aCh, aCi, aCj, Jb int32
	var aCk, aCl, aCm, Jc, aCn, aCo, aCp, Jd, aCq, aCr, aCs, Je, aCt, aCu, aCv, Jf int32
	var aCw, aCx, aCy, Jg, aCz, aCA, aCB, Jh, aCC, aCD, aCE, Ji, aCF, aCG, aCH, Jj int32
	var aCI, aCJ, aCK, Jk, aCL, aCM, aCN, Jl, aCO, aCP, aCQ, Jm, aCR, aCS, aCT, Jn int32
	var aCU, aCV, aCW, po, aCX, aCY, aCZ, Jo, aC0, aC1, Jp, Jq, Jr, iF, aC2, aC3 int32
	var eZ, aC4, pp, Js, aC5, cZ, Jt, c0, Ju, Jv, Jw, Jx, pq, aC6, aC7, aC8 int32
	var Jy, aC9, aDa, Jz, JA, JB, JC, iG, aDb, aDc, e0, aDd, pr, JD, aDe, c1 int32
	var JE, c2, JF, JG, JH, JI, JJ, ps, aDf, aDg, aDh, JK, aDi, aDj, JL, JM int32
	var JN, JO, iH, aDk, aDl, e1, aDm, iI, JP, aDn, c3, JQ, c4, JR, JS, JT int32
	var JU, pt, aDo, aDp, aDq, JV, aDr, aDs, JW, JX, JY, JZ, iJ, aDt, aDu, e2 int32
	var aDv, pu, J0, aDw, c5, J1, c6, J2, J3, J4, J5, pv, aDx, aDy, aDz, J6 int32
	var aDA, aDB, J7, J8, J9, Ka, iK, aDC, aDD, e3, aDE, pw, Kb, aDF, c7, Kc int32
	var c8, Kd, Ke, Kf, Kg, Kh, px, aDG, aDH, aDI, Ki, aDJ, aDK, Kj, Kk, Kl int32
	var Km, iL, aDL, aDM, e4, aDN, iM, Kn, aDO, c9, Ko, da, Kp, Kq, Kr, Ks int32
	var py, aDP, aDQ, aDR, Kt, aDS, aDT, Ku, Kv, Kw, Kx, iN, aDU, aDV, e5, aDW int32
	var pz, Ky, aDX, db, Kz, dc, KA, KB, KC, KD, pA, aDY, aDZ, aD0, KE, aD1 int32
	var aD2, KF, KG, KH, KI, iO, aD3, aD4, e6, aD5, pB, KJ, aD6, dd, KK, de int32
	var KL, KM, KN, KO, KP, pC, aD7, aD8, aD9, KQ, aEa, aEb, KR, KS, KT, KU int32
	var iP, aEc, aEd, e7, aEe, iQ, KV, aEf, df, KW, dg, KX, KY, KZ, K0, pD int32
	var aEg, aEh, aEi, K1, aEj, aEk, K2, K3, K4, K5, pE, aEl, aEm, aEn, K6, aEo int32
	var aEp, aEq, aEr, K7, K8, pF, aEs, aEt, aEu, K9, aEv, aEw, aEx, aEy, La, Lb int32
	var pG, aEz, aEA, aEB, Lc, aEC, aED, aEE, aEF, Ld, pH, iR, aEG, aEH, e8, aEI int32
	var pI, Le, aEJ, dh, Lf, di, Lg, Lh, Li, Lj, pJ, aEK, aEL, aEM, Lk, aEN int32
	var aEO, Ll, Lm, Ln, Lo, iS, aEP, aEQ, e9, aER, pK, Lp, aES, dj, Lq, dk int32
	var Lr, Ls, Lt, Lu, Lv, pL, aET, aEU, aEV, Lw, aEW, aEX, Lx, Ly, Lz, LA int32
	var pM, aEY, aEZ, aE0, LB, aE1, aE2, aE3, aE4, LC, pN, iT, aE5, aE6, fa, aE7 int32
	var iU, LD, aE8, dl, LE, dm, LF, LG, LH, LI, pO, aE9, aFa, aFb, LJ, aFc int32
	var aFd, LK, LL, LM, LN, pP, aFe, aFf, aFg, LO, aFh, aFi, aFj, aFk, LP, LQ int32
	var pQ, aFl, aFm, aFn, LR, aFo, aFp, aFq, aFr, LS, LT, pR, aFs, aFt, aFu, LU int32
	var aFv, aFw, aFx, aFy, LV, LW, pS, aFz, aFA, aFB, LX, aFC, aFD, aFE, aFF, LY int32
	var LZ, pT, aFG, aFH, aFI, L0, aFJ, aFK, aFL, aFM, L3, L4, pU, aFN, aFO, aFP int32
	var L6, aFQ, aFR, aFS, aFT, Ma, Mb, pV, aFU, aFV, aFW, Mc, aFX, aFY, aFZ, aF0 int32
	var Md, Me, pW, aF1, aF2, aF3, Mf, aF4, aF5, aF6, aF7, Mg, Mh, pX, aF8, aF9 int32
	var aGa, Mi, aGb, aGc, aGd, aGe, Mj, Mk, pY, aGf, aGg, aGh, Ml, aGi, aGj, aGk int32
	var aGl, Mm, Mn, pZ, aGm, aGn, aGo, Mo, aGp, aGq, aGr, aGs, Mp, Mq, p0, aGt int32
	var aGu, aGv, Mr, aGw, aGx, aGy, aGz, Ms, Mt, p1, aGA, aGB, aGC, Mu, aGD, aGE int32
	var aGF, aGG, Mv, p2, iV, aGH, aGI, fb, aGJ, p3, Mw, aGK, dn, Mx, do, My int32
	var Mz, MA, MB, p4, aGL, aGM, aGN, MC, aGO, aGP, MD, ME, MF, MG, p5, aGQ int32
	var aGR, aGS, MH, aGT, aGU, aGV, aGW, MI, MJ, p6, aGX, aGY, aGZ, MK, aG0, aG1 int32
	var aG2, aG3, ML, MM, p7, aG4, aG5, aG6, MN, aG7, aG8, aG9, aHa, MO, MP, p8 int32
	var aHb, aHc, aHd, MQ, aHe, aHf, aHg, aHh, MR, p9, iW, aHi, aHj, fc, aHk, qa int32
	var MS, aHl, dp, MT, dq, MU, MV, MW, MX, MY, qb, aHm, aHn, aHo, MZ, aHp int32
	var aHq, M0, M1, M2, M3, iX, aHr, aHs, fd, aHt, iY, M4, aHu, dr, M5, ds int32
	var M6, M7, M8, M9, qc, aHv, aHw, aHx, Na, aHy, aHz, Nb, Nc, Nd, Ne, qd int32
	var aHA, aHB, aHC, Nf, aHD, aHE, aHF, aHG, Ng, qe, iZ, aHH, aHI, fe, aHJ, qf int32
	var Nh, aHK, dt, Ni, du, Nj, Nk, Nl, Nm, qg, aHL, aHM, aHN, Nn, aHO, aHP int32
	var No, Np, Nq, Nr, i0, aHQ, aHR, ff, aHS, qh, Ns, aHT, dv, Nt, dw, Nu int32
	var Nv, Nw, Nx, Ny, qi, aHU, aHV, aHW, Nz, aHX, aHY, NA, NB, NC, ND, qj int32
	var aHZ, aH0, aH1, NE, aH2, aH3, aH4, aH5, NF, qk, i1, aH6, aH7, fg, aH8, i2 int32
	var NG, aH9, dx, NH, dy, NI, NJ, NK, NL, ql, aIa, aIb, aIc, NM, aId, aIe int32
	var NN, NO, NP, NQ, i3, aIf, aIg, fh, aIh, qm, NR, aIi, dz, NS, dA, NT int32
	var NU, NV, NW, qn, aIj, aIk, aIl, NX, aIm, aIn, NY, NZ, N0, N1, i4, aIo int32
	var aIp, fi, aIq, qo, N2, aIr, dB, N3, dC, N4, N5, N6, N7, N8, qp, aIs int32
	var aIt, aIu, N9, aIv, aIw, Oa, Ob, Oc, Od, i5, aIx, aIy, fj, aIz, i6, Oe int32
	var aIA, dD, Of, dE, Og, Oh, Oi, Oj, qq, aIB, aIC, aID, Ok, aIE, aIF, Ol int32
	var Om, On, Oo, qr, aIG, aIH, aII, Op, aIJ, aIK, aIL, aIM, Oq, Or, qs, aIN int32
	var aIO, aIP, Os, aIQ, aIR, aIS, aIT, Ot, Ou, qt, aIU, aIV, aIW, Ov, aIX, aIY int32
	var aIZ, aI0, Ow, Ox, qu, aI1, aI2, aI3, Oy, aI4, aI5, aI6, aI7, Oz, OA, qv int32
	var aI8, aI9, aJa, OB, aJb, aJc, aJd, aJe, OC, OD, qw, aJf, aJg, aJh, OE, aJi int32
	var aJj, aJk, aJl, OF, OG, qx, aJm, aJn, aJo, OH, aJp, aJq, aJr, aJs, OI, OJ int32
	var qy, aJt, aJu, aJv, OK, aJw, aJx, aJy, aJz, OL, OM, qz, aJA, aJB, aJC, ON int32
	var aJD, aJE, aJF, aJG, OO, OP, qA, aJH, aJI, aJJ, OQ, aJK, aJL, aJM, aJN, OR int32
	var OS, qB, aJO, aJP, aJQ, OT, aJR, aJS, aJT, aJU, OU, OV, qC, aJV, aJW, aJX int32
	var OW, aJY, aJZ, aJ0, aJ1, OX, OY, qD, aJ2, aJ3, aJ4, OZ, aJ5, aJ6, aJ7, aJ8 int32
	var O0, O1, qE, aJ9, aKa, aKb, O2, aKc, aKd, aKe, aKf, O3, O4, qF, aKg, aKh int32
	var aKi, O5, aKj, aKk, aKl, aKm, O6, O7, qG, aKn, aKo, aKp, O8, aKq, aKr, aKs int32
	var aKt, O9, Pa, qH, aKu, aKv, aKw, Pb, aKx, aKy, aKz, aKA, Pc, Pd, aKB, aKC int32
	var aKD, aKE, aKF, dF, qI, aKG, Pe, aKH, aKI, aKJ, Pf, Pg, Ph, qJ, Pi, Pj int32
	var qK, Pk, Pl, qL, Pm, Pn, aKK, aKL, qM, gy, aKM, Po, qN, Pp, Pq, Pr int32
	var Ps, aKN, aKO, aKP, aKQ, qO, Pt, Pu, Pv, aKR, aKS, qP, dG, Pw, qQ, Px int32
	var Py, i7, Pz, aKT, PA, PB, qR, PC, PD, PE, qS, aKU, aKV, aKW, aKX, aKY int32
	var aKZ, bY, PF, aK0, PG, aK1, aK2, aF, qT, aK3, qU, aK4, aK5, aK6, i8, PH int32
	var PI, PJ, qV, PK, aK7, aK8, aK9, PL, aLa, aLb, aLc, aLd, PM, aLe, aLf, aLg int32
	var aLh, PN, aLi, aLj, aLk, aLl, aLm, aLn, aLo, PO, PP, aLp, aLq, PQ, qW, PR int32
	var PS, PT, qX, PU, aLr, aLs, aLt, aLu, aLv, aLw, PV, PW, aLx, aLy, PX, qY int32
	var PY, PZ, P0, aLz, aLA, aLB, aLC, qZ, aLD, P1, aLE, aLF, aLG, aLH, q0, P2 int32
	var P3, P4, P5, P6, P7, q1, P8, P9, q2, Qa, Qb, Qc, aLI, aLJ, q3, co int32
	var Qd, q4, Qe, Qf, i9, Qg, aLK, Qh, aG, ja, q5, Qi, Qj, q6, q7, Qk int32
	var Ql, Qm, aLL, Q, q8, aLM, aLN, aLO, jb, Qn, Qo, aLP, aLQ, aLR, jc, aLS int32
	var aLT, Qp, Qq, Qr, aLU, aLV, aLW, jd, aLX, aLY, Qs, Qt, aLZ, aL0, aL1, je int32
	var aL2, aL3, Qu, Qv, aL4, aL5, aL6, jf, aL7, aL8, Qw, Qx, aL9, aMa, aMb, Qy int32
	var q9, aMc, Qz, aMd, aMe, aMf, aMg, ra, QA, QB, QC, QD, rb, QE, QF, QG int32
	var QH, aMh, aMi, fk, jg, bl, QI, rc, QJ, QK, dH, QL, ay, rd, QM, QN int32
	var a4, jh, QO, QP, QQ, aMj, re, rf, aMk, aMl, aMm, ji, QR, QS, QT, rg int32
	var QU, aMn, aMo, aMp, QV, aMq, aMr, aMs, aMt, QW, aMu, aMv, aMw, aMx, QX, aMy int32
	var aMz, aMA, aMB, QY, aMC, aMD, aME, aMF, rh, aMG, aMH, aMI, QZ, Q0, aMJ, aMK int32
	var Q1, ri, Q2, Q3, rj, aML, aMM, aMN, Q4, aMO, aMP, aMQ, aMR, Q5, Q6, rk int32
	var aMS, aMT, aMU, Q7, aMV, aMW, aMX, aMY, Q8, Q9, rl, aMZ, aM0, aM1, Ra, aM2 int32
	var aM3, aM4, aM5, Rb, Rc, rm, aM6, aM7, aM8, Rd, aM9, aNa, aNb, aNc, Re, Rf int32
	var rn, aNd, aNe, aNf, Rg, aNg, aNh, aNi, aNj, Rh, Ri, aNk, aNl, aNm, Rj, ro int32
	var aNn, Rk, aNo, aNp, aNq, aNr, rp, Rl, Rm, rq, Rn, Ro, Rp, Rq, Rr, Rs int32
	var aNs, aNt, fl, jj, al, aq, rr, Rt, Ru, Rv, Rw, Rx, Ry, Rz, aNu, ad int32
	var rs, RA, aNv, RB, RC, aNw, rt, aNx, aNy, aNz, RD, RE, bm, ru, RF, aNA int32
	var aNB, aNC, RG, aND, aNE, aNF, RH, aNG, aNH, aNI, RI, aNJ, aNK, aNL, rv, aNM int32
	var aNN, aNO, RJ, aNP, aNQ, RK, RL, RM, jk, jl, aNR, aNS, fm, aNT, aNU, RN int32
	var aNV, dI, RO, dJ, aNW, RP, RQ, RR, RS, rw, aNX, aNY, aNZ, RT, aN0, aN1 int32
	var RU, rx, RV, RW, ry, aN2, aN3, aN4, RX, aN5, aN6, aN7, aN8, RY, RZ, rz int32
	var aN9, aOa, aOb, R0, aOc, aOd, aOe, aOf, R1, R2, rA, aOg, aOh, aOi, R3, aOj int32
	var aOk, aOl, aOm, R4, R5, aOn, aOo, aOp, aOq, dK, jm, aOr, R6, aOs, aOt, aOu int32
	var R7, R8, R9, rB, Sa, Sb, Sc, Sd, rC, Se, Sf, Sg, aOv, aOw, rD, R int32
	var a5, rE, Sh, Si, Sj, aOx, Sk, Sl, rF, Sm, Sn, rG, aOy, rH, So, aOz int32
	var Sp, Sq, aOA, l, aOB, aOC, aOD, Sr, Ss, St, ae, rI, Su, aOE, aOF, aOG int32
	var Sv, aOH, aOI, aOJ, Sw, aOK, aOL, aOM, Sx, aON, aOO, aOP, Sy, aOQ, aOR, aOS int32
	var Sz, aOT, aOU, aOV, SA, aOW, aOX, aOY, SB, aOZ, aO0, aO1, SC, aO2, aO3, aO4 int32
	var SD, aO5, aO6, aO7, aO8, aO9, aPa, SE, aPb, aPc, SF, SG, SH, aPd, aPe, aPf int32
	var SI, aPg, aPh, aPi, aPj, SJ, SK, aPk, aPl, aPm, SL, aPn, aPo, aPp, aPq, SM int32
	var SN, aPr, aPs, aPt, SO, aPu, aPv, aPw, aPx, SP, SQ, aPy, aPz, aPA, SR, aPB int32
	var aPC, aPD, aPE, SS, ST, aPF, aPG, aPH, SU, aPI, aPJ, aPK, aPL, SV, SW, aPM int32
	var aPN, aPO, SX, aPP, aPQ, aPR, aPS, SY, rJ, jn, aPT, aPU, fn, aPV, rK, SZ int32
	var aPW, gz, S0, aPX, S1, dL, rL, S2, S3, S4, S5, S6, aPY, aPZ, aP0, S7 int32
	var aP1, aP2, S8, rM, S9, Ta, aP3, aP4, aP5, Tb, aP6, aP7, aP8, aP9, Tc, Td int32
	var aQa, aQb, aQc, Te, aQd, aQe, aQf, aQg, Tf, Tg, aQh, aQi, aQj, Th, aQk, aQl int32
	var aQm, aQn, Ti, Tj, aQo, aQp, aQq, aQr, dM, rN, aQs, Tk, aQt, aQu, aQv, Tl int32
	var Tm, Tn, To, Tp, rO, Tq, Tr, rP, Ts, Tt, aQw, aQx, rQ, gA, cp, Tu int32
	var gB, rR, Tv, Tw, jo, Tx, aQy, Ty, aH, jp, rS, Tz, TA, rT, rU, TB int32
	var TC, TD, aQz, am, rV, aQA, aQB, aQC, jq, TE, TF, TG, rW, TH, aQD, aQE int32
	var aQF, TI, aQG, aQH, aQI, aQJ, aQK, aQL, aQM, TJ, TK, aQN, aQO, TL, rX, TM int32
	var TN, TO, aQP, aQQ, rY, jr, js, TP, aQR, dN, TQ, aQS, TR, aQT, TS, TT int32
	var rZ, TU, TV, TW, r0, aQU, aQV, aQW, TX, aQX, aQY, TY, r1, TZ, T1, r2 int32
	var aQZ, aQ0, aQ1, r3, aQ2, T2, aQ3, aQ4, aQ5, aQ6, r4, T3, T4, T5, T6, r5 int32
	var T7, T8, T9, Ua, aQ7, aQ8, fo, jt, fp, Ub, r6, Uc, Ud, dO, Ue, bH int32
	var r7, Uf, Ug, dP, ju, Uh, Ui, Uj, aQ9, r8, r9, aRa, aRb, aRc, jv, Uk int32
	var Ul, sa, aRd, aRe, aRf, sb, aRg, Um, aRh, aRi, aRj, aRk, sc, Un, Uo, sd int32
	var Up, Uq, Ur, Us, Ut, Uu, bZ, aRl, aRm, fq, a6, ar, jw, Uv, Uw, Ux int32
	var Uy, se, Uz, UA, aRn, aN, UB, UC, aRo, UD, UE, aRp, sf, aRq, aRr, aRs int32
	var UF, UG, bI, UH, aRt, aRu, aRv, UI, aRw, aRx, aRy, UJ, aRz, aRA, aRB, sg int32
	var aRC, aRD, aRE, UK, aRF, aRG, UL, UM, UN, sh, aRH, aRI, aRJ, UO, aRK, aRL int32
	var aRM, aRN, UP, UQ, si, aRO, aRP, aRQ, UR, aRR, aRS, aRT, aRU, US, UT, aRV int32
	var aRW, aRX, aRY, UU, dQ, aRZ, UV, aR0, aR1, aR2, sj, UW, UX, sk, UY, UZ int32
	var U0, U1, sl, U2, U3, U4, aR3, aR4, sm, cq, az, a7, sn, U5, U6, U7 int32
	var aR5, U8, U9, so, Va, Vb, sp, aR6, sq, Vc, aR7, Vd, Ve, aR8, x, aR9 int32
	var aSa, aSb, sr, Vf, Vg, aO, Vh, aSc, aSd, aSe, Vi, aSf, aSg, aSh, Vj, aSi int32
	var aSj, aSk, Vk, aSl, aSm, aSn, Vl, aSo, aSp, aSq, Vm, aSr, aSs, aSt, aSu, aSv int32
	var aSw, Vn, aSx, aSy, Vo, Vp, Vq, aSz, aSA, aSB, Vr, aSC, aSD, aSE, aSF, Vs int32
	var Vt, aSG, aSH, aSI, Vu, aSJ, aSK, aSL, aSM, Vv, Vw, aSN, aSO, aSP, Vx, aSQ int32
	var aSR, aSS, aST, Vy, Vz, aSU, aSV, aSW, VA, aSX, aSY, aSZ, aS0, VB, VC, aS1 int32
	var aS2, aS3, VD, aS4, aS5, aS6, aS7, VE, VF, aS8, aS9, aTa, VG, aTb, aTc, aTd int32
	var aTe, VH, VI, aTf, aTg, aTh, aTi, dR, VJ, aTj, VK, aTk, aTl, aTm, ss, VL int32
	var VM, VN, VO, st, VP, VQ, su, VR, VS, VT, aTn, aTo, sv, dS, VU, sw int32
	var VV, VW, jx, VX, aTp, VY, aP, jy, sx, VZ, V0, sy, sz, V1, V2, V3 int32
	var aTq, T, sA, aTr, aTs, aTt, jz, V4, V5, V6, sB, V7, aTu, aTv, aTw, V8 int32
	var aTx, aTy, aTz, aTA, V9, aTB, aTC, aTD, aTE, Wa, aTF, aTG, aTH, aTI, aTJ, aTK int32
	var aTL, Wb, Wc, aTM, aTN, Wd, sC, We, Wf, aTO, aTP, aTQ, Wg, aTR, aTS, aTT int32
	var aTU, Wh, Wi, aTV, aTW, aTX, Wj, aTY, aTZ, aT0, aT1, Wk, Wl, aT2, aT3, aT4 int32
	var Wm, aT5, aT6, aT7, aT8, Wn, Wo, aT9, aUa, aUb, Wp, sD, aUc, Wq, aUd, aUe int32
	var aUf, aUg, sE, Wr, Ws, Wt, Wu, sF, Wv, Ww, Wx, Wy, aUh, aUi, fr, jA int32
	var af, Wz, sG, WA, WB, dT, WC, U, sH, WD, WE, aa, jB, WF, WG, WH int32
	var aUj, sI, sJ, aUk, aUl, aUm, jC, WI, WJ, WK, sK, WL, aUn, aUo, aUp, WM int32
	var aUq, aUr, aUs, aUt, WN, aUu, aUv, aUw, aUx, WO, aUy, aUz, aUA, aUB, WP, aUC int32
	var aUD, aUE, aUF, WQ, aUG, aUH, aUI, aUJ, WR, aUK, aUL, aUM, aUN, WS, aUO, aUP int32
	var aUQ, aUR, WT, aUS, aUT, aUU, aUV, WU, aUW, aUX, aUY, aUZ, WV, aU0, aU1, aU2 int32
	var aU3, WW, aU4, aU5, aU6, aU7, sL, aU8, aU9, aVa, WX, WY, aVb, aVc, WZ, sM int32
	var W0, W1, sN, aVd, aVe, aVf, W2, aVg, aVh, aVi, aVj, W3, W4, sO, aVk, aVl int32
	var aVm, W5, aVn, aVo, aVp, aVq, W6, W7, sP, aVr, aVs, aVt, W8, aVu, aVv, aVw int32
	var aVx, W9, Xa, sQ, aVy, aVz, aVA, Xb, aVB, aVC, aVD, aVE, Xc, Xd, sR, aVF int32
	var aVG, aVH, Xe, aVI, aVJ, aVK, aVL, Xf, Xg, sS, aVM, aVN, aVO, Xh, aVP, aVQ int32
	var aVR, aVS, Xi, Xj, sT, aVT, aVU, aVV, Xk, aVW, aVX, aVY, aVZ, Xl, Xm, sU int32
	var aV0, aV1, aV2, Xn, aV3, aV4, aV5, aV6, Xo, Xp, sV, aV7, aV8, aV9, Xq, aWa int32
	var aWb, aWc, aWd, Xr, Xs, sW, aWe, aWf, aWg, Xt, aWh, aWi, aWj, aWk, Xu, Xv int32
	var sX, aWl, aWm, aWn, Xw, aWo, aWp, aWq, aWr, Xx, Xy, sY, aWs, aWt, aWu, Xz int32
	var aWv, aWw, aWx, aWy, XA, XB, aWz, aWA, aWB, XC, sZ, aWC, XD, aWD, aWE, aWF int32
	var aWG, s0, XE, XF, s1, XG, XH, XI, XJ, XK, XL, aWH, aWI, fs, jD, I int32
	var as, s2, XM, XN, XO, XP, XQ, XR, XS, aWJ, H, s3, XT, aWK, XU, XV int32
	var aWL, s4, aWM, aWN, aWO, XW, XX, X, jE, XY, aWP, aWQ, aWR, XZ, aWS, aWT int32
	var aWU, X0, aWV, aWW, aWX, X1, aWY, aWZ, aW0, X2, aW1, aW2, aW3, X3, aW4, aW5 int32
	var aW6, X4, aW7, aW8, aW9, X5, aXa, aXb, aXc, X6, aXd, aXe, aXf, X7, aXg, aXh int32
	var aXi, X8, aXj, aXk, aXl, X9, aXm, aXn, aXo, Ya, aXp, aXq, aXr, s5, aXs, aXt int32
	var aXu, Yb, aXv, aXw, Yc, Yd, Ye, gC, jF, aXx, aXy, ft, aXz, aXA, Yf, aXB int32
	var dU, Yg, dV, aXC, Yh, Yi, Yj, Yk, s6, aXD, aXE, aXF, Yl, aXG, aXH, Ym int32
	var s7, Yn, Yo, s8, aXI, aXJ, aXK, Yp, aXL, aXM, aXN, aXO, Yq, Yr, s9, aXP int32
	var aXQ, aXR, Ys, aXS, aXT, aXU, aXV, Yt, Yu, ta, aXW, aXX, aXY, Yv, aXZ, aX0 int32
	var aX1, aX2, Yw, Yx, tb, aX3, aX4, aX5, Yy, aX6, aX7, aX8, aX9, Yz, YA, tc int32
	var aYa, aYb, aYc, YB, aYd, aYe, aYf, aYg, YC, YD, td, aYh, aYi, aYj, YE, aYk int32
	var aYl, aYm, aYn, YF, YG, te, aYo, aYp, aYq, YH, aYr, aYs, aYt, aYu, YI, YJ int32
	var tf, aYv, aYw, aYx, YK, aYy, aYz, aYA, aYB, YL, YM, tg, aYC, aYD, aYE, YN int32
	var aYF, aYG, aYH, aYI, YO, YP, th, aYJ, aYK, aYL, YQ, aYM, aYN, aYO, aYP, YR int32
	var YS, ti, aYQ, aYR, aYS, YT, aYT, aYU, aYV, aYW, YU, YV, tj, aYX, aYY, aYZ int32
	var YW, aY0, aY1, aY2, aY3, YX, YY, aY4, aY5, aY6, aY7, dW, jG, aY8, YZ, aY9 int32
	var aZa, aZb, Y0, Y1, Y2, tk, Y3, Y4, Y5, Y6, tl, Y7, Y8, Y9, aZc, aZd int32
	var tm, fu, a8, tn, Za, Zb, Zc, aZe, Zd, Ze, to, Zf, Zg, tp, aZf, tq int32
	var Zh, aZg, Zi, Zj, aZh, Y, aZi, aZj, aZk, Zk, Zl, Zm, aZl, aZm, aZn, jH int32
	var aZo, aZp, Zn, Zo, aZq, aZr, aZs, jI, aZt, aZu, Zp, Zq, aZv, aZw, aZx, jJ int32
	var aZy, aZz, Zr, Zs, aZA, aZB, aZC, jK, aZD, aZE, Zt, Zu, aZF, aZG, aZH, aZI int32
	var dX, tr, aZJ, Zv, aZK, aZL, aZM, Zw, Zx, Zy, Zz, ZA, ts, ZB, ZC, tt int32
	var ZD, ZE, ZF, aZN, aZO, tu, b0, ZG, tv, ZH, ZI, jL, ZJ, aZP, ZK, aA int32
	var jM, tw, ZL, ZM, tx, ty, ZN, ZO, ZP, aZQ, W, tz, aZR, aZS, aZT, jN int32
	var ZQ, ZR, ZS, tA, ZT, aZU, aZV, aZW, ZU, aZX, aZY, aZZ, aZ0, aZ1, aZ2, aZ3 int32
	var ZV, ZW, aZ4, aZ5, ZX, tB, ZY, ZZ, Z0, jO, aZ6, aZ7, fv, tC, Z1, aZ8 int32
	var gD, Z2, aZ9, Z3, a0a, tD, Z4, Z5, Z6, Z7, Z8, tE, a0b, a0c, a0d, Z9 int32
	var a0e, a0f, aaa, tF, aab, aac, a0g, a0h, a0i, aad, a0j, a0k, a0l, a0m, aae, aaf int32
	var a0n, a0o, a0p, aag, tG, a0q, aah, a0r, a0s, a0t, a0u, tH, aai, aaj, aak, aal int32
	var tI, aam, aan, aao, aap, a0v, a0w, fw, jP, dY, aaq, tJ, aar, aas, dZ, aat int32
	var bn, tK, aau, aav, cr, jQ, aaw, aax, aay, a0x, tL, tM, a0y, a0z, a0A, jR int32
	var aaz, aaA, tN, a0B, a0C, a0D, jS, a0E, a0F, aaB, aaC, tO, a0G, a0H, a0I, jT int32
	var a0J, a0K, aaD, aaE, tP, a0L, a0M, a0N, jU, a0O, a0P, aaF, aaG, a0Q, a0R, a0S int32
	var aaH, tQ, a0T, aaI, a0U, a0V, a0W, a0X, tR, aaJ, aaK, tS, aaL, aaM, aaN, aaO int32
	var aaP, aaQ, a0Y, a0Z, fx, jV, ag, at, tT, aaR, aaS, aaT, aaU, aaV, aaW, aaX int32
	var a00, ab, tU, aaY, a01, aaZ, aa0, a02, tV, a03, a04, a05, aa1, aa2, bJ, jW int32
	var aa3, a06, a07, a08, aa4, a09, a1a, a1b, aa5, a1c, a1d, a1e, tW, a1f, a1g, a1h int32
	var aa6, a1i, a1j, aa7, aa8, aa9, a1k, a1l, aba, jX, a1m, a1n, cs, a1o, abb, a1p int32
	var abc, a1q, a1r, d0, abd, abe, abf, abg, a1s, d1, abh, a1t, d2, abi, abj, abk int32
	var abl, tX, abm, abn, abo, abp, abq, tY, a1u, a1v, a1w, abr, a1x, a1y, abs, tZ int32
	var abt, abu, gE, jY, a1z, a1A, fy, a1B, abv, a1C, d3, abw, d4, a1D, abx, aby int32
	var abz, abA, t0, a1E, a1F, a1G, abB, a1H, a1I, abC, t1, abD, abE, a1J, a1K, a1L int32
	var a1M, d5, jZ, a1N, abF, a1O, a1P, a1Q, abG, abH, abI, t2, abJ, abK, abL, abM int32
	var t3, abN, abO, abP, a1R, a1S, t4, a9, ba, t5, abQ, abR, abS, a1T, abT, abU int32
	var t6, abV, abW, t7, a1U, t8, abX, a1V, abY, abZ, a1W, Z, a1X, a1Y, a1Z, ab0 int32
	var ab1, ab2, b1, j0, ab3, a10, a11, a12, ab4, a13, a14, a15, a16, a17, a18, ab5 int32
	var a19, a2a, ab6, ab7, ab8, fz, a2b, a2c, ct, a2d, a2e, gF, t9, a2f, ab9, a2g int32
	var aca, a2h, a2i, d6, ua, ub, acb, acc, uc, acd, a2j, gG, ace, a2k, acf, d7 int32
	var acg, ach, ud, aci, acj, ack, acl, acm, a2l, a2m, a2n, acn, a2o, a2p, aco, ue int32
	var acp, acq, a2q, a2r, a2s, a2t, d8, uf, a2u, acr, a2v, a2w, a2x, acs, act, acu int32
	var acv, acw, ug, acx, acy, uh, acz, acA, acB, a2y, a2z, ui, gH, acC, uj, acD int32
	var acE, j1, acF, a2A, acG, bo, j2, uk, acH, acI, ul, um, acJ, acK, acL, a2B int32
	var an, un, a2C, a2D, a2E, j3, acM, acN, acO, uo, acP, a2F, a2G, a2H, acQ, a2I int32
	var a2J, a2K, a2L, a2M, a2N, a2O, acR, acS, a2P, a2Q, acT, up, acU, acV, a2R, a2S int32
	var acW, acX, acY, a2T, a2U, acZ, ac0, a2V, a2W, a2X, ac1, a2Y, a2Z, a20, a21, ac2 int32
	var ac3, a22, a23, a24, ac4, uq, a25, ac5, a26, a27, a28, a29, ur, ac6, ac7, ac8 int32
	var ac9, us, ada, adb, adc, add, a3a, a3b, fA, j4, bK, ade, ut, adf, adg, d9 int32
	var adh, aI, uu, adi, adj, bp, uv, adk, adl, adm, a3c, uw, ux, a3d, a3e, a3f int32
	var j5, adn, ado, adp, uy, adq, a3g, a3h, a3i, adr, a3j, a3k, a3l, a3m, uz, a3n int32
	var a3o, a3p, ads, adt, a3q, a3r, adu, uA, adv, adw, uB, a3s, a3t, a3u, adx, a3v int32
	var a3w, a3x, a3y, ady, uC, adz, j6, adA, uD, a3z, a3A, a3B, adB, a3C, a3D, adC int32
	var uE, uF, adD, adE, uG, a3E, a3F, a3G, uH, a3H, adF, a3I, a3J, a3K, a3L, adG int32
	var uI, adH, adI, uJ, adJ, adK, adL, adM, adN, adO, b2, a3M, a3N, fB, bL, au int32
	var j7, adP, adQ, adR, adS, uK, adT, adU, a3O, bq, adV, adW, a3P, adX, adY, a3Q int32
	var uL, a3R, a3S, a3T, adZ, ad0, cu, ad1, a3U, a3V, a3W, uM, a3X, a3Y, a3Z, ad2 int32
	var a30, a31, ad3, ad4, ad5, a32, a33, a34, a35, ad6, ea, a36, ad7, a37, a38, a39 int32
	var uN, ad8, ad9, uO, aea, aeb, aec, aed, uP, aee, aef, aeg, a4a, a4b, uQ, eb int32
	var cv, br, uR, aeh, aei, aej, a4c, aek, ael, uS, aem, aen, uT, a4d, uU, aeo int32
	var a4e, aep, aeq, a4f, aJ, a4g, a4h, a4i, aer, aes, aet, cw, j8, aeu, a4j, a4k int32
	var a4l, a4m, a4n, a4o, aev, a4p, a4q, aew, aex, aey, a4r, a4s, a4t, a4u, ec, aez int32
	var a4v, aeA, a4w, a4x, a4y, uV, aeB, aeC, aeD, aeE, uW, aeF, aeG, uX, aeH, aeI int32
	var aeJ, a4z, a4A, uY, j9, aeK, uZ, aeL, aeM, ka, aeN, a4B, aeO, bM, kb, u0 int32
	var aeP, aeQ, u1, u2, aeR, aeS, aeT, a4C, bN, u3, a4D, a4E, a4F, kc, aeU, aeV int32
	var aeW, u4, aeX, a4G, a4H, a4I, a4J, a4K, a4L, aeY, aeZ, a4M, a4N, ae0, u5, ae1 int32
	var ae2, u6, a4O, a4P, a4Q, u7, a4R, ae3, a4S, a4T, a4U, a4V, u8, ae4, ae5, ae6 int32
	var ae7, u9, ae8, ae9, afa, afb, a4W, a4X, fC, kd, gI, afc, va, afd, afe, ed int32
	var aff, b3, vb, afg, afh, ee, vc, afi, afj, afk, a4Y, vd, ve, a4Z, a40, a41 int32
	var ke, afl, afm, afn, vf, afo, a42, a43, a44, afp, a45, a46, a47, a48, vg, a49 int32
	var a5a, a5b, afq, afr, a5c, a5d, afs, vh, aft, afu, vi, a5e, a5f, a5g, vj, a5h int32
	var afv, a5i, a5j, a5k, a5l, vk, afw, afx, vl, afy, afz, afA, afB, afC, afD, b4 int32
	var a5m, a5n, fD, aK, av, kf, afE, afF, afG, afH, vm, afI, afJ, a5o, aB, afK int32
	var afL, a5p, afM, afN, a5q, vn, a5r, a5s, a5t, afO, afP, bs, afQ, a5u, a5v, a5w int32
	var afR, a5x, a5y, a5z, afS, a5A, a5B, a5C, afT, a5D, a5E, a5F, vo, a5G, a5H, a5I int32
	var afU, a5J, a5K, afV, afW, afX, vp, a5L, a5M, a5N, afY, a5O, a5P, a5Q, a5R, afZ int32
	var af0, vq, a5S, a5T, a5U, af1, a5V, a5W, a5X, a5Y, af2, af3, vr, a5Z, a50, a51 int32
	var af4, a52, a53, a54, a55, af5, af6, vs, a56, a57, a58, af7, a59, a6a, a6b, a6c int32
	var af8, af9, a6d, a6e, a6f, a6g, aga, ef, a6h, agb, a6i, a6j, a6k, vt, agc, agd int32
	var vu, age, agf, agg, agh, vv, agi, agj, agk, a6l, a6m, vw, bt, bu, vx, agl int32
	var agm, agn, a6n, ago, agp, vy, agq, agr, vz, a6o, vA, ags, a6p, agt, agu, a6q int32
	var S, a6r, a6s, a6t, agv, agw, agx, b5, kg, agy, a6u, a6v, a6w, agz, a6x, a6y int32
	var a6z, a6A, a6B, a6C, agA, a6D, a6E, agB, agC, agD, a6F, a6G, agE, fE, a6H, a6I int32
	var cx, a6J, agF, a6K, agG, a6L, a6M, eg, agH, agI, vB, agJ, a6N, eh, agK, a6O int32
	var ei, agL, agM, agN, agO, vC, agP, agQ, vD, a6P, a6Q, a6R, agR, a6S, a6T, agS int32
	var vE, agT, agU, a6U, a6V, a6W, a6X, ej, vF, a6Y, agV, a6Z, a60, a61, agW, agX int32
	var agY, agZ, ag0, vG, ag1, ag2, vH, ag3, ag4, ag5, a62, a63, vI, b6, ag6, vJ int32
	var ag7, ag8, kh, ag9, a64, aha, aL, ki, vK, ahb, ahc, vL, vM, ahd, ahe, ahf int32
	var a65, ao, vN, a66, a67, a68, kj, ahg, ahh, ahi, vO, ahj, a69, a7a, a7b, ahk int32
	var a7c, a7d, a7e, a7f, a7g, a7h, a7i, ahl, ahm, a7j, a7k, ahn, vP, aho, ahp, ahq int32
	var vQ, a7l, a7m, ek, vR, a7n, a7o, cy, a7p, ahr, a7q, ahs, a7r, a7s, el, aht int32
	var ahu, a7t, ahv, a7u, em, ahw, a7v, a7w, ahx, ahy, ahz, ahA, ahB, ahC, vS, ahD int32
	var ahE, ahF, a7x, a7y, a7z, ahG, a7A, a7B, ahH, vT, vU, ahI, ahJ, vV, a7C, a7D int32
	var a7E, vW, a7F, ahK, a7G, a7H, a7I, a7J, vX, ahL, ahM, ahN, ahO, vY, ahP, ahQ int32
	var ahR, ahS, a7K, a7L, en, vZ, a7M, a7N, v0, ahT, eo, ahU, ahV, ahW, v1, ahX int32
	var ahY, a7O, a7P, v2, v3, ep, v4, ahZ, ah0, v5, ah1, ah2, a7Q, a7R, v6, ah3 int32
	var eq, ah4, ah5, ah6, v7, ah7, ah8, a7S, a7T, v8, v9, fF, wa, ah9, aia, wb int32
	var aib, aic, aid, aie, a7U, a7V, a7W, aif, aig, aih, a7X, a7Y, fG, kk, er, aii int32
	var wc, aij, aik, es, ail, bv, wd, aim, ain, cz, we, aio, aip, aiq, a7Z, wf int32
	var wg, a70, a71, a72, kl, air, ais, ait, wh, aiu, a73, a74, a75, aiv, a76, a77 int32
	var a78, a79, aiw, a8a, a8b, a8c, a8d, aix, a8e, a8f, a8g, a8h, aiy, a8i, a8j, a8k int32
	var a8l, aiz, a8m, a8n, a8o, a8p, aiA, a8q, a8r, a8s, a8t, aiB, a8u, a8v, a8w, a8x int32
	var aiC, a8y, a8z, a8A, a8B, aiD, a8C, a8D, a8E, a8F, wi, a8G, a8H, a8I, aiE, aiF int32
	var a8J, a8K, aiG, wj, aiH, aiI, wk, a8L, a8M, a8N, aiJ, a8O, a8P, a8Q, a8R, aiK int32
	var aiL, wl, a8S, a8T, a8U, aiM, a8V, a8W, a8X, a8Y, aiN, aiO, wm, a8Z, a80, a81 int32
	var aiP, a82, a83, a84, a85, aiQ, aiR, wn, a86, a87, a88, aiS, a89, a9a, a9b, a9c int32
	var aiT, aiU, wo, a9d, a9e, a9f, aiV, a9g, a9h, a9i, a9j, aiW, aiX, wp, a9k, a9l int32
	var a9m, aiY, a9n, a9o, a9p, a9q, aiZ, ai0, wq, a9r, a9s, a9t, ai1, a9u, a9v, a9w int32
	var a9x, ai2, ai3, wr, a9y, a9z, a9A, ai4, a9B, a9C, a9D, a9E, ai5, ai6, ws, a9F int32
	var a9G, a9H, ai7, a9I, a9J, a9K, a9L, ai8, ai9, wt, a9M, a9N, a9O, aja, a9P, a9Q int32
	var a9R, a9S, ajb, ajc, a9T, a9U, a9V, ajd, wu, a9W, aje, a9X, a9Y, a9Z, a90, wv int32
	var ajf, ajg, ww, ajh, aji, ajj, ajk, ajl, ajm, b7, a91, a92, fH, bb, aw, km int32
	var ajn, ajo, ajp, ajq, wx, ajr, ajs, a93, aQ, ajt, aju, a94, ajv, ajw, a95, wy int32
	var a96, a97, a98, ajx, ajy, bO, ajz, a99, baa, bab, ajA, bac, bad, bae, ajB, baf int32
	var bag, bah, wz, bai, baj, bak, ajC, bal, bam, ajD, ajE, ajF, wA, ban, bao, bap int32
	var ajG, baq, bar, bas, bat, ajH, ajI, wB, bau, bav, baw, ajJ, bax, bay, baz, baA int32
	var ajK, ajL, baB, baC, baD, baE, ajM, et, baF, ajN, baG, baH, baI, wC, ajO, ajP int32
	var wD, ajQ, ajR, ajS, ajT, wE, ajU, ajV, ajW, baJ, baK, wF, eu, aC, bw, wG int32
	var ajX, ajY, ajZ, baL, aj0, aj1, wH, aj2, aj3, wI, baM, wJ, aj4, baN, aj5, aj6 int32
	var baO, y, baP, baQ, baR, aj7, aj8, aj9, ap, aka, baS, baT, baU, akb, baV, baW int32
	var baX, akc, baY, baZ, ba0, akd, ba1, ba2, ba3, ake, ba4, ba5, ba6, akf, ba7, ba8 int32
	var ba9, akg, bba, bbb, bbc, akh, bbd, bbe, bbf, aki, bbg, bbh, bbi, akj, bbj, bbk int32
	var bbl, bbm, bbn, bbo, akk, bbp, bbq, akl, akm, akn, bbr, bbs, bbt, ako, bbu, bbv int32
	var bbw, bbx, akp, akq, bby, bbz, bbA, akr, bbB, bbC, bbD, bbE, aks, akt, bbF, bbG int32
	var bbH, aku, bbI, bbJ, bbK, bbL, akv, akw, bbM, bbN, bbO, akx, bbP, bbQ, bbR, bbS int32
	var aky, akz, bbT, bbU, bbV, akA, bbW, bbX, bbY, bbZ, akB, akC, bb0, bb1, bb2, akD int32
	var bb3, bb4, bb5, bb6, akE, akF, bb7, bb8, bb9, akG, bca, bcb, bcc, bcd, akH, akI int32
	var bce, bcf, bcg, akJ, bch, bci, bcj, bck, akK, akL, bcl, bcm, bcn, bco, ev, akM int32
	var bcp, akN, bcq, bcr, bcs, wK, akO, akP, akQ, akR, wL, akS, akT, wM, akU, akV int32
	var akW, bct, bcu, cA, gJ, bcv, akX, bcw, akY, bcx, bcy, fI, kn, akZ, ak0, wN int32
	var bcz, bcA, bcB, ak1, ak2, ko, gK, ak3, ak4, bcC, bcD, gL, gM, bcE, ak5, bcF int32
	var ak6, bcG, bcH, fJ, wO, ak7, ak8, ak9, ala, alb, alc, bcI, gN, ald, ale, alf int32
	var wP, bcJ, bcK, cB, bcL, alg, bcM, alh, bcN, bcO, wQ, kp, ali, alj, alk, bcP int32
	var all, wR, alm, aln, bcQ, gO, fK, alo, alp, alq, wS, alr, kq, als, alt, bcR int32
	var bcS, bcT, alu, kr, wT, alv, alw, gP, wU, b8, b9, wV, wW, alx, aly, alz int32
	var wX, wY, bP, bQ, alA, alB, gQ, gR, gS, gT, gU, fL, fM, fN, gV, gW int32
	var gX, gY, alC, alD, wZ, w0, w1, w2, w3, alE, gZ, alF, w4, alG, alH, alI int32
	var ks, kt, ku, kv, alJ, g0, w5, w6, alK, alL, alM, alN, kw, kx, ky, kz int32
	var kA, alO, w7, w8, w9, xa, xb, alP, g1, xc, xd, alQ, alR, alS, xe, xf int32
	var xg, xh, xi, alT, fO, fP, fQ, fR, fS, alU, alV, alW, alX, xj, xk, xl int32
	var xm, xn, alY, g2, alZ, kB, kC, kD, kE, al0, g3, al1, al2, al3, ew, ex int32
	var ey, ez, eA, xo, xp, al4, al5, kF, kG, kH, kI, kJ, al6, xq, xr, xs int32
	var xt, xu, al7, g4, kK, kL, xv, xw, xx, xy, kM, al8, g5, aR, aS, aT int32
	var aU, xz, al9, ama, amb, amc, amd, ame, eB, eC, eD, eE, eF, amf, kN, kO int32
	var kP, kQ, kR, amg, xA, xB, xC, xD, xE, amh, g6, xF, kS, xG, xH, bx int32
	var by, xI, ami, kT, kU, kV, kW, kX, amj, xJ, xK, xL, xM, xN, g7, g8 int32
	var g9, ha, xO, amk, aml, kY, amm, kZ, eG, eH, eI, eJ, eK, D, E, F int32
	var G, xP, xQ, xR, xS, xT, amn, amo, cC, cD, cE, cF, cG, amp, k0, k1 int32
	var k2, k3, k4, K, L, N, O, P, amq, amr, xU, xV, xW, xX, xY, ams int32
	var hb, xZ, amt, k5, x0, x1, x2, x3, k6, hc, hd, he, k7, k8, amu, z int32
	var A, amv, amw, amx, amy, eL, eM, cH, cI, cJ, hf, hg, hh, hi, hj, amz int32
	var amA, amB, k9, la, lb, amC, amD, hk, lc, amE, hl, ld, le, hm, amF, hn int32
	var amG, amH, amI, ho, lf, lg, lh, li, lj, amJ, hp, hq, hr, amK, amL, hs int32
	var ht, hu, hv, amM, lk, amN, hw, ll, hx, amO, hy, amP, bc, bd, ah, ai int32
	var aj, amQ, n, o, p, q, r, amR, amS, x4, hz, hA, hB, hC, hD, lm int32
	var amT, ln, lo, lp, lq, amU, amV, amW, amX, amY, lr, hE, fT, fU, amZ, am0 int32
	var fV, fW, fX, fY, aV, aW, aX, aY, aZ, a0, bcU, bcV, bcW, am1, am2, am3 int32
	var am4, am5, am6, am7, am8, x5, x6, x7, am9, hF, hG, hH, ls, fZ, f0, f1 int32
	var ana, f2, f3, f4, f5, f6, anb, hI, bz, x8, x9, anc, and, ane, ya, yb int32
	var anf, ang, anh, bA, bB, yc, bcX, bcY, bcZ, yd, ani, anj, ank, ca, cb, ye int32
	var s, t, u, v, w, anl, lt, cc, cd, hJ, c, h, d, e, f, g int32
	var i, lu, anm, ann, lv, ano, anp, lw, anq, anr, ans, ant, anu, anv, anw, anx int32
	var anz, anA, anB, anC, bc0, anD, bc1, bc2, yf, anE, lx, bc3, anF, anG, bc4, bc5 int32
	var bc6, bc7, bc8, bc9, anH, yg int32
	var bda, bdb, bdc int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = anR, aqq, aqG, aqZ, ari, arB, arJ, asf, as6, atS, ava, avW, awG, axf, axQ, ay5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = azE, aKG, aLD, aMc, aNn, aOr, aQs, aQ2, aRg, aRZ, aTj, aUc, aWC, aY8, aZJ, a0q
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a0T, a1N, a2u, a25, a3H, a36, a4v, a4R, a5h, a6h, a6Y, a7F, a9W, baF, bcp
	cK = 0
	anI = m.G0
	b = anI - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cK
	anJ = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(anJ)+uint32(_consts[0])))
	if yh == cK {
		goto ko
	}
	if yh == l0 {
		yg = cK
		goto bp
	}
	anK = m.G1
	anL = m.G6
	anM = *(*int32)(unsafe.Add(a, uint32(anL)))
	m.Env.PyErr_SetString(m, anM, anK+93730)
	a = m.M
	yg = -1
bp:
	m.G0 = b + 272
	return yg
ko:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0
	yi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < yi {
		goto kp
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = yi + 1
kp:
	yj = m.G1
	*(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[0]))) = l0
	hK = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[1]))) = hK
	ce = 1
	if hK == 0 {
		lt = ce
		goto ap
	}
	yk = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < yk {
		goto kq
	}
	*(*int32)(unsafe.Add(a, uint32(hK))) = yk + 1
kq:
	yl = m.G1
	ym = m.Env.PyImport_AddModuleRef(m, yl+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[2]))) = ym
	if ym == 0 {
		lt = ce
		goto ap
	}
	yn = m.G1
	yo = m.Env.PyImport_AddModuleRef(m, yn+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[3]))) = yo
	if yo == 0 {
		lt = ce
		goto ap
	}
	yp = 0
	ly = m.G1
	anN = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[0])))
	anO = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[2])))
	anP = m.Env.PyObject_SetAttrString(m, anN, ly+79331, anO)
	a = m.M
	if anP < yp {
		cc = yp
		cd = ce
		goto v
	}
	anQ = m.G7
	lz = *(*int32)(unsafe.Add(a, uint32(anQ)))
	if lz&-65536 == 51314688 {
		goto bq
	}
	yq = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(lz) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(lz)>>(uint(yq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	lA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lA + 20262
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lA + 50919
	yr = b + 64
	anR = m.Env.PyOS_snprintf(m, yr, int32(200), lA+70480, b+yq)
	a = m.M
	lB = 0
	anS = m.Env.PyErr_WarnEx(m, lB, yr, int32(1))
	a = m.M
	if lB <= anS {
		goto bq
	}
	f7 = 0
	c = lB
	h = 1
	d = f7
	e = f7
	f = f7
	g = f7
	i = f7
a:
	lu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if lu == 0 {
		goto aH
	}
	anm = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < anm {
		goto aH
	}
	ann = anm + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = ann
	if ann != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
aH:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if lv == 0 {
		goto aI
	}
	ano = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < ano {
		goto aI
	}
	anp = ano + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = anp
	if anp != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
aI:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if lw == 0 {
		goto aJ
	}
	anq = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < anq {
		goto aJ
	}
	anr = anq + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = anr
	if anr != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
aJ:
	if c == 0 {
		goto aK
	}
	ans = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ans {
		goto aK
	}
	ant = ans + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ant
	if ant != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	if d == 0 {
		goto aL
	}
	anu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < anu {
		goto aL
	}
	anv = anu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = anv
	if anv != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	if e == 0 {
		goto aM
	}
	anw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < anw {
		goto aM
	}
	anx = anw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = anx
	if anx != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	if f == 0 {
		goto aN
	}
	anz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < anz {
		goto aN
	}
	anA = anz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = anA
	if anA != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aN:
	if g == 0 {
		goto aO
	}
	anB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < anB {
		goto aO
	}
	anC = anB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = anC
	if anC != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aO:
	bc0 = m.G1
	anD = *(*int32)(unsafe.Add(a, uint32(bc0)+uint32(_consts[0])))
	if anD == 0 {
		goto kr
	}
	bc1 = m.G1
	bc2 = *(*int32)(unsafe.Add(a, uint32(bc1)+uint32(_consts[1])))
	if i^1|base.B2i32(bc2 == 0) != 0 {
		lx = anD
		goto ks
	}
	yf = m.G1
	Fn5539(m, yf+20257, h, yf+2066)
	a = m.M
	anE = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[0])))
	if anE == 0 {
		goto C
	}
	lx = anE
ks:
	bc3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(bc3)+uint32(_consts[0]))) = 0
	anF = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < anF {
		goto C
	}
	anG = anF + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = anG
	if anG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
C:
	bc8 = m.G1
	bc9 = *(*int32)(unsafe.Add(a, uint32(bc8)+uint32(_consts[0])))
	if bc9 != 0 {
		goto kt
	}
	anH = -1
ku:
	yg = anH
	goto bp
v:
	hJ = 0
	c = cc
	h = cd
	d = hJ
	e = hJ
	f = hJ
	g = hJ
	i = hJ
	goto a
ap:
	cc = 0
	cd = lt
	goto v
bq:
	lC = 0
	anT = m.G1
	ys = m.Env.PyTuple_New(m, lC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(anT)+uint32(_consts[4]))) = ys
	if ys == lC {
		cc = lC
		cd = ce
		goto v
	}
	lD = 0
	yt = m.G1
	yu = m.Env.PyBytes_FromStringAndSize(m, yt+99017, lD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[5]))) = yu
	if yu == lD {
		cc = lD
		cd = ce
		goto v
	}
	lE = 0
	yv = m.G1
	yw = m.Env.PyUnicode_FromStringAndSize(m, yv+99017, lE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yv)+uint32(_consts[6]))) = yw
	if yw == lE {
		cc = lE
		cd = ce
		goto v
	}
	lF = 0
	aM = m.Env.PyBytes_FromStringAndSize(m, lF, int32(4698))
	a = m.M
	if aM == lF {
		cc = lF
		cd = ce
		goto v
	}
	f8 = aM + 16
	yx = 0
	yy = yx
	lG = yx
kv:
	anU = m.G1
	anV = int32(*(*uint8)(unsafe.Add(a, uint32(anU+328928+lG))))
	eN = yy
	hL = anV | 65280
	cL = lG + 1
kw:
	if hL&1 == 0 {
		goto kx
	}
	anW = m.G1
	anX = int32(*(*uint8)(unsafe.Add(a, uint32(anW+328928+cL))))
	*(*uint8)(unsafe.Add(a, uint32(f8+eN))) = uint8(anX)
	yz = 1
	hN = eN + yz
	hO = cL + yz
ky:
	if 4698 <= uint32(hN) {
		goto kz
	}
	if hL&512 == 0 {
		yy = hN
		lG = hO
		goto kv
	}
	eN = hN
	hL = int32(uint32(hL) >> 1)
	cL = hO
	goto kw
kz:
	if hO != 2687 {
		goto kA
	}
	lL = 0
	hP = lL
	lM = lL
	lN = lL
kB:
	an1 = m.G1
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(an1+327504+hP))))
	yE = 0
	hQ = m.Env.PyUnicode_DecodeUTF8(m, f8+lM, yD, yE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hQ
	if hQ == yE {
		hR = hQ
		goto br
	}
	if uint32(lN) < 80 {
		hR = hQ
		goto br
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	an2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hR = an2
br:
	if hR != 0 {
		goto kC
	}
	yF = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < yF {
		goto bs
	}
	yG = yF + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = yG
	if yG != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bs:
	cc = 0
	cd = 1
	goto v
kx:
	yA = cL + 2
	anY = m.G1
	yB = anY + 328928 + cL
	yC = int32(*(*int8)(unsafe.Add(a, uint32(yB))))
	lH = yC & 255
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(yB+1))))
	if yC <= -1 {
		goto kD
	}
	lI = yA
	hM = f9
	lJ = lH
bt:
	lK = hM + 3
	if lK == 0 {
		goto kE
	}
	base.MemoryCopy(m, f8+eN, f8+(eN-(lJ+hM))+-3, lK)
kE:
	hN = lK + eN
	hO = lI
	goto ky
kD:
	if !(base.I32_extend8_s(f9) < 0) {
		lI = yA
		hM = f9 & 31
		lJ = f9<<2&384 + lH
		goto bt
	}
	anZ = m.G1
	an0 = int32(*(*uint8)(unsafe.Add(a, uint32(anZ+328928+cL+2))))
	lI = cL + 3
	hM = an0
	lJ = f9<<7&16256 + lH
	goto bt
c:
	anl = 0
	c = s
	h = t
	d = u
	e = v
	f = anl
	g = anl
	i = w
	goto a
w:
	ye = 0
	s = ye
	t = ca
	u = ye
	v = ye
	w = cb
	goto c
bu:
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
	cc = 0
	cd = ank
	goto v
kA:
	bcX = m.G1
	bcY = m.G6
	bcZ = *(*int32)(unsafe.Add(a, uint32(bcY)))
	m.Env.PyErr_SetString(m, bcZ, bcX+69012)
	a = m.M
	yd = 1
	ani = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ani {
		ca = yd
		cb = 0
		goto w
	}
	anj = ani + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = anj
	if anj != 0 {
		ca = yd
		cb = 0
		goto w
	}
	ank = yd
	goto bu
kF:
	an4 = m.G1
	ga = f8 + yH
	yJ = m.Env.PyBytes_FromStringAndSize(m, ga, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an4)+uint32(_consts[7]))) = yJ
	if yJ == 0 {
		goto ab
	}
	an5 = m.G1
	yK = m.Env.PyBytes_FromStringAndSize(m, ga+28, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an5)+uint32(_consts[8]))) = yK
	if yK == 0 {
		goto ab
	}
	an6 = m.G1
	yL = m.Env.PyBytes_FromStringAndSize(m, ga+33, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an6)+uint32(_consts[9]))) = yL
	if yL == 0 {
		goto ab
	}
	an7 = m.G1
	yM = m.Env.PyBytes_FromStringAndSize(m, ga+63, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an7)+uint32(_consts[10]))) = yM
	if yM == 0 {
		goto ab
	}
	an8 = m.G1
	yN = m.Env.PyBytes_FromStringAndSize(m, ga+85, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an8)+uint32(_consts[11]))) = yN
	if yN == 0 {
		goto ab
	}
	yO = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < yO {
		goto bv
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = yP
	if yP != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bv:
	lO = 132
kG:
	yQ = 1
	an9 = m.G1
	aoa = *(*int32)(unsafe.Add(a, uint32(an9+923636+lO)))
	aob = m.Env.PyObject_Hash(m, aoa)
	a = m.M
	if aob == -1 {
		lt = yQ
		goto ap
	}
	yR = lO + 4
	if yR != 1568 {
		lO = yR
		goto kG
	}
	lP = 0
	aoc = m.G1
	yS = m.Env.PyLong_FromLong(m, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aoc)+uint32(_consts[12]))) = yS
	if yS == lP {
		cc = lP
		cd = yQ
		goto v
	}
	lQ = 0
	aod = m.Env.PyErr_Occurred(m)
	a = m.M
	if aod != 0 {
		bz = lQ
		goto o
	}
	aoe = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = aoe
	yT = 1
	gb = m.Env.PyTuple_Pack(m, yT, b)
	a = m.M
	if gb == 0 {
		goto kH
	}
	yU = m.G1
	yV = Fn5530(m, 0, yU+772944, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[13]))) = yV
	yW = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < yW {
		yY = yV
		goto kI
	}
	yX = yW + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = yX
	if yX != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
kJ:
	aof = m.G1
	aog = *(*int32)(unsafe.Add(a, uint32(aof)+uint32(_consts[13])))
	yY = aog
kI:
	if yY != 0 {
		goto kK
	}
kH:
	aoh = m.Env.PyErr_Occurred(m)
	a = m.M
	if aoh != 0 {
		x8 = lQ
		x9 = yT
		goto bw
	}
kK:
	aoi = m.Env.PyErr_Occurred(m)
	a = m.M
	if aoi != 0 {
		bz = lQ
		goto o
	}
	lR = m.G1
	yZ = 0
	aoj = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[13])))
	y0 = Fn5530(m, aoj, lR+773032, yZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[14]))) = y0
	if y0 != 0 {
		goto kL
	}
	aok = m.Env.PyErr_Occurred(m)
	a = m.M
	if aok != 0 {
		bz = yZ
		goto o
	}
kL:
	aol = m.G1
	aom = *(*int32)(unsafe.Add(a, uint32(aol)+uint32(_consts[15])))
	if aom == 0 {
		goto kM
	}
	y1 = 0
	lS = m.G1
	aon = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[0])))
	aoo = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[16])))
	aop = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[17])))
	aoq = m.Env.PyObject_SetAttr(m, aon, aoo, aop)
	a = m.M
	if aoq < y1 {
		bz = y1
		goto o
	}
kM:
	lT = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if lT != 0 {
		goto kN
	}
	x8 = 0
	x9 = 1
bw:
	anc = x8
	and = x9
	ane = 0
kO:
	ya = 0
	c = anc
	h = and
	d = ane
	e = ya
	f = ya
	g = ya
	i = 1
	goto a
kC:
	an3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(an3+923636+hP+132))) = hR
	yH = lM + yD
	yI = lN + 1
	if yI != 354 {
		hP = hP + 4
		lM = yH
		lN = yI
		goto kB
	}
	goto kF
p:
	yc = 0
	s = yc
	t = bA
	u = yc
	v = yc
	w = bB
	goto c
ab:
	yb = 1
	anf = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < anf {
		bA = yb
		bB = 0
		goto p
	}
	ang = anf + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ang
	anh = 0
	if ang == anh {
		ank = yb
		goto bu
	}
	bA = yb
	bB = anh
	goto p
o:
	x8 = bz
	x9 = 1
	goto bw
kN:
	aor = m.G1
	aos = m.Env.PyDict_GetItemString(m, lT, aor+20262)
	a = m.M
	if aos != 0 {
		goto kP
	}
	y2 = 0
	y3 = m.G1
	aot = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[0])))
	aou = m.Env.PyDict_SetItemString(m, lT, y3+20262, aot)
	a = m.M
	if aou < y2 {
		bz = y2
		goto o
	}
kP:
	bR = m.G1
	lU = m.G23
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[18]))) = lU
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[19]))) = lU
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[20]))) = lU
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[21]))) = bR + 925144
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[22]))) = bR + 924928
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[23]))) = bR + 924752
	y4 = 0
	aov = Fn5531(m)
	a = m.M
	if aov < y4 {
		bz = y4
		goto o
	}
	y5 = 0
	aow = Fn5532(m)
	a = m.M
	if aow < y5 {
		bz = y5
		goto o
	}
	y6 = 0
	aox = Fn5533(m)
	a = m.M
	if aox < y6 {
		bz = y6
		goto o
	}
	hS = 0
	aoy = Fn5534(m)
	a = m.M
	if aoy < hS {
		bz = hS
		goto o
	}
	hT = m.G1
	aoz = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aoz
	aoA = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aoA
	aoB = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aoB
	aoC = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[27])))
	hU = Fn5535(m, aoC, b+64, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hU
	if hU == 0 {
		bz = hS
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hU
	lV = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[25])))
	y8 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[26])))
	y9 = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[24])))
	lW = Fn5536(m, hU, y9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lW
	if lW == 0 {
		bz = hS
		goto o
	}
	za = 0
	aoD = m.G1
	aoE = *(*int32)(unsafe.Add(a, uint32(aoD)+uint32(_consts[1])))
	aoF = m.Env.PyDict_SetItem(m, aoE, y9, lW)
	a = m.M
	if aoF < za {
		hI = za
		goto ac
	}
	lX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	zb = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < zb {
		goto bx
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(lX))) = zc
	if zc != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, lX)
	a = m.M
bx:
	lY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lY
	aoG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lZ = Fn5536(m, aoG, y7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lZ
	if lZ == lY {
		hI = lY
		goto ac
	}
	zd = 0
	aoH = m.G1
	aoI = *(*int32)(unsafe.Add(a, uint32(aoH)+uint32(_consts[1])))
	aoJ = m.Env.PyDict_SetItem(m, aoI, y7, lZ)
	a = m.M
	if aoJ < zd {
		hI = zd
		goto ac
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ze = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ze {
		goto by
	}
	zf = ze + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = zf
	if zf != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
by:
	l2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	aoK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l3 = Fn5536(m, aoK, y8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	if l3 == l2 {
		hI = l2
		goto ac
	}
	zg = 0
	aoL = m.G1
	aoM = *(*int32)(unsafe.Add(a, uint32(aoL)+uint32(_consts[1])))
	aoN = m.Env.PyDict_SetItem(m, aoM, y8, l3)
	a = m.M
	if aoN < zg {
		hI = zg
		goto ac
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	zh = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < zh {
		goto bz
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = zi
	if zi != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, l4)
	a = m.M
bz:
	l5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l5
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zj = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < zj {
		goto bA
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = zk
	if zk != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	zl = m.G1
	aoO = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aoO
	ax = 1
	aoP = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[29])))
	hV = Fn5535(m, aoP, b+64, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hV
	if hV != 0 {
		goto kQ
	}
	hW = 0
	c = hW
	h = 2
	d = hW
	e = hW
	f = l5
	g = hW
	i = ax
	goto a
ac:
	anc = 0
	and = 1
	ane = hI
	goto kO
kQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hV
	aoQ = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(aoQ)+uint32(_consts[28])))
	l7 = Fn5536(m, hV, zm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l7
	if l7 == 0 {
		hX = 0
		c = hX
		h = 2
		d = hX
		e = hX
		f = l5
		g = hX
		i = ax
		goto a
	}
	aoR = m.G1
	aoS = *(*int32)(unsafe.Add(a, uint32(aoR)+uint32(_consts[1])))
	aoT = m.Env.PyDict_SetItem(m, aoS, zm, l7)
	a = m.M
	if !(0 <= aoT) {
		gc = 0
		c = gc
		h = 2
		d = gc
		e = gc
		f = gc
		g = gc
		i = ax
		goto a
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	zn = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 1073741823 < zn {
		goto bB
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(l8))) = zo
	if zo != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, l8)
	a = m.M
bB:
	l9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zp = *(*int32)(unsafe.Add(a, uint32(ma)))
	if 1073741823 < zp {
		goto bC
	}
	zq = zp + -1
	*(*int32)(unsafe.Add(a, uint32(ma))) = zq
	if zq != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, ma)
	a = m.M
bC:
	zr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zr
	gd = m.G1
	bda = *(*int64)(unsafe.Add(a, uint32(gd)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bda
	aoU = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aoU
	aoV = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aoV
	aoW = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aoW
	aoX = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[34])))
	hY = Fn5535(m, aoX, b+64, 5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = hY
	be = 3
	if hY == zr {
		fZ = be
		f0 = l9
		f1 = ax
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hY
	ge = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[35])))
	zt = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[31])))
	zu = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[32])))
	zv = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[33])))
	zw = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[30])))
	mb = Fn5536(m, hY, zw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mb
	if mb == 0 {
		hF = be
		hG = l9
		hH = ax
		goto ad
	}
	aoY = m.G1
	aoZ = *(*int32)(unsafe.Add(a, uint32(aoY)+uint32(_consts[1])))
	ao0 = m.Env.PyDict_SetItem(m, aoZ, zw, mb)
	a = m.M
	if ao0 < 0 {
		ca = be
		cb = ax
		goto w
	}
	mc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	zx = *(*int32)(unsafe.Add(a, uint32(mc)))
	if 1073741823 < zx {
		goto bD
	}
	zy = zx + -1
	*(*int32)(unsafe.Add(a, uint32(mc))) = zy
	if zy != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, mc)
	a = m.M
bD:
	zz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zz
	ao1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	md = Fn5536(m, ao1, zs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = md
	if md == zz {
		ca = be
		cb = ax
		goto w
	}
	ao2 = m.G1
	ao3 = *(*int32)(unsafe.Add(a, uint32(ao2)+uint32(_consts[1])))
	ao4 = m.Env.PyDict_SetItem(m, ao3, zs, md)
	a = m.M
	if ao4 < 0 {
		ca = be
		cb = ax
		goto w
	}
	me = *(*int32)(unsafe.Add(a, uint32(b)+52))
	zA = *(*int32)(unsafe.Add(a, uint32(me)))
	if 1073741823 < zA {
		goto bE
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(me))) = zB
	if zB != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, me)
	a = m.M
bE:
	zC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zC
	ao5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mf = Fn5536(m, ao5, zt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mf
	if mf == zC {
		ca = be
		cb = ax
		goto w
	}
	ao6 = m.G1
	ao7 = *(*int32)(unsafe.Add(a, uint32(ao6)+uint32(_consts[1])))
	ao8 = m.Env.PyDict_SetItem(m, ao7, zt, mf)
	a = m.M
	if ao8 < 0 {
		ca = be
		cb = ax
		goto w
	}
	mg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	zD = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < zD {
		goto bF
	}
	zE = zD + -1
	*(*int32)(unsafe.Add(a, uint32(mg))) = zE
	if zE != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, mg)
	a = m.M
bF:
	zF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zF
	ao9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mh = Fn5536(m, ao9, zu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mh
	if mh == zF {
		ca = be
		cb = ax
		goto w
	}
	apa = m.G1
	apb = *(*int32)(unsafe.Add(a, uint32(apa)+uint32(_consts[1])))
	apc = m.Env.PyDict_SetItem(m, apb, zu, mh)
	a = m.M
	if apc < 0 {
		ca = be
		cb = ax
		goto w
	}
	mi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	zG = *(*int32)(unsafe.Add(a, uint32(mi)))
	if 1073741823 < zG {
		goto bG
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(mi))) = zH
	if zH != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, mi)
	a = m.M
bG:
	zI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zI
	apd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mj = Fn5536(m, apd, zv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mj
	if mj == zI {
		bA = be
		bB = ax
		goto p
	}
	eO = 0
	ape = m.G1
	apf = *(*int32)(unsafe.Add(a, uint32(ape)+uint32(_consts[1])))
	apg = m.Env.PyDict_SetItem(m, apf, zv, mj)
	a = m.M
	if apg < eO {
		c = eO
		h = be
		d = eO
		e = eO
		f = eO
		g = eO
		i = ax
		goto a
	}
	mk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	zJ = *(*int32)(unsafe.Add(a, uint32(mk)))
	if 1073741823 < zJ {
		goto bH
	}
	zK = zJ + -1
	*(*int32)(unsafe.Add(a, uint32(mk))) = zK
	if zK != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, mk)
	a = m.M
bH:
	ml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ml
	mm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zL = *(*int32)(unsafe.Add(a, uint32(mm)))
	if 1073741823 < zL {
		goto bI
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(mm))) = zM
	if zM != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, mm)
	a = m.M
bI:
	zN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zN
	zO = m.G1
	aph = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aph
	hZ = 1
	api = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[37])))
	h0 = Fn5535(m, api, b+64, hZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h0
	mn = 5
	if h0 == zN {
		fZ = mn
		f0 = ml
		f1 = hZ
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h0
	apj = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(apj)+uint32(_consts[36])))
	mo = Fn5536(m, h0, zP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mo
	if mo == 0 {
		x5 = mn
		x6 = ml
		x7 = hZ
		goto aP
	}
	eP = 0
	apk = m.G1
	apl = *(*int32)(unsafe.Add(a, uint32(apk)+uint32(_consts[1])))
	apm = m.Env.PyDict_SetItem(m, apl, zP, mo)
	a = m.M
	if apm < eP {
		c = eP
		h = mn
		d = eP
		e = eP
		f = eP
		g = eP
		i = hZ
		goto a
	}
	mp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	zQ = *(*int32)(unsafe.Add(a, uint32(mp)))
	if 1073741823 < zQ {
		goto bJ
	}
	zR = zQ + -1
	*(*int32)(unsafe.Add(a, uint32(mp))) = zR
	if zR != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, mp)
	a = m.M
bJ:
	mq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zS = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < zS {
		goto bK
	}
	zT = zS + -1
	*(*int32)(unsafe.Add(a, uint32(mr))) = zT
	if zT != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, mr)
	a = m.M
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	zU = m.G1
	apn = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = apn
	a1 = 1
	apo = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[39])))
	h1 = Fn5535(m, apo, b+64, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h1
	if h1 != 0 {
		goto kR
	}
	h2 = 0
	c = h2
	h = 6
	d = h2
	e = h2
	f = mq
	g = h2
	i = a1
	goto a
U:
	anb = 0
	c = f2
	h = f3
	d = f4
	e = anb
	f = f5
	g = anb
	i = f6
	goto a
T:
	ana = 0
	f2 = ana
	f3 = fZ
	f4 = ana
	f5 = f0
	f6 = f1
	goto U
ad:
	ls = 0
	c = ls
	h = hF
	d = ls
	e = ls
	f = hG
	g = ls
	i = hH
	goto a
aP:
	am9 = 0
	f2 = am9
	f3 = x5
	f4 = am9
	f5 = x6
	f6 = x7
	goto U
kR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h1
	app = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(app)+uint32(_consts[38])))
	ms = Fn5536(m, h1, zV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ms
	if ms != 0 {
		goto kS
	}
	mt = 0
	am5 = mt
	am6 = mt
	am7 = mt
	am8 = mq
kT:
	c = am5
	h = 6
	d = am6
	e = am7
	f = am8
	g = 0
	i = a1
	goto a
kS:
	apq = m.G1
	apr = *(*int32)(unsafe.Add(a, uint32(apq)+uint32(_consts[1])))
	aps = m.Env.PyDict_SetItem(m, apr, zV, ms)
	a = m.M
	if !(0 <= aps) {
		h3 = 0
		am5 = h3
		am6 = h3
		am7 = h3
		am8 = h3
		goto kT
	}
	mu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	zW = *(*int32)(unsafe.Add(a, uint32(mu)))
	if 1073741823 < zW {
		goto bL
	}
	zX = zW + -1
	*(*int32)(unsafe.Add(a, uint32(mu))) = zX
	if zX != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, mu)
	a = m.M
bL:
	mv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	zY = *(*int32)(unsafe.Add(a, uint32(mw)))
	if 1073741823 < zY {
		goto bM
	}
	zZ = zY + -1
	*(*int32)(unsafe.Add(a, uint32(mw))) = zZ
	if zZ != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, mw)
	a = m.M
bM:
	z0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z0
	mx = m.G1
	bdb = *(*int64)(unsafe.Add(a, uint32(mx)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bdb
	bdc = *(*int64)(unsafe.Add(a, uint32(mx)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bdc
	apt = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[42])))
	h4 = Fn5535(m, apt, b+64, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h4
	bS = 7
	if h4 == z0 {
		fZ = bS
		f0 = mv
		f1 = a1
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h4
	h5 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[43])))
	z2 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[41])))
	z3 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[44])))
	z4 = *(*int32)(unsafe.Add(a, uint32(h5)+uint32(_consts[40])))
	my = Fn5536(m, h4, z4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = my
	if my == 0 {
		x5 = bS
		x6 = mv
		x7 = a1
		goto aP
	}
	apu = m.G1
	apv = *(*int32)(unsafe.Add(a, uint32(apu)+uint32(_consts[1])))
	apw = m.Env.PyDict_SetItem(m, apv, z4, my)
	a = m.M
	if apw < 0 {
		bA = bS
		bB = a1
		goto p
	}
	mz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	z5 = *(*int32)(unsafe.Add(a, uint32(mz)))
	if 1073741823 < z5 {
		goto bN
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(mz))) = z6
	if z6 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, mz)
	a = m.M
bN:
	z7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z7
	apx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mA = Fn5536(m, apx, z1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mA
	if mA == z7 {
		bA = bS
		bB = a1
		goto p
	}
	apy = m.G1
	apz = *(*int32)(unsafe.Add(a, uint32(apy)+uint32(_consts[1])))
	apA = m.Env.PyDict_SetItem(m, apz, z1, mA)
	a = m.M
	if apA < 0 {
		bA = bS
		bB = a1
		goto p
	}
	mB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	z8 = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < z8 {
		goto bO
	}
	z9 = z8 + -1
	*(*int32)(unsafe.Add(a, uint32(mB))) = z9
	if z9 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, mB)
	a = m.M
bO:
	Aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Aa
	apB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mC = Fn5536(m, apB, z2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mC
	if mC == Aa {
		bA = bS
		bB = a1
		goto p
	}
	apC = m.G1
	apD = *(*int32)(unsafe.Add(a, uint32(apC)+uint32(_consts[1])))
	apE = m.Env.PyDict_SetItem(m, apD, z2, mC)
	a = m.M
	if apE < 0 {
		bA = bS
		bB = a1
		goto p
	}
	mD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ab = *(*int32)(unsafe.Add(a, uint32(mD)))
	if 1073741823 < Ab {
		goto bP
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(mD))) = Ac
	if Ac != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, mD)
	a = m.M
bP:
	Ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ad
	apF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mE = Fn5536(m, apF, z3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mE
	if mE == Ad {
		bA = bS
		bB = a1
		goto p
	}
	eQ = 0
	apG = m.G1
	apH = *(*int32)(unsafe.Add(a, uint32(apG)+uint32(_consts[1])))
	apI = m.Env.PyDict_SetItem(m, apH, z3, mE)
	a = m.M
	if apI < eQ {
		c = eQ
		h = bS
		d = eQ
		e = eQ
		f = eQ
		g = eQ
		i = a1
		goto a
	}
	mF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ae = *(*int32)(unsafe.Add(a, uint32(mF)))
	if 1073741823 < Ae {
		goto bQ
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(mF))) = Af
	if Af != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, mF)
	a = m.M
bQ:
	mG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mG
	mH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ag = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < Ag {
		goto bR
	}
	Ah = Ag + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = Ah
	if Ah != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
bR:
	Ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ai
	Aj = m.G1
	apJ = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = apJ
	h6 = 1
	apK = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[46])))
	h7 = Fn5535(m, apK, b+64, h6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h7
	mI = 13
	if h7 == Ai {
		fZ = mI
		f0 = mG
		f1 = h6
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h7
	apL = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(apL)+uint32(_consts[45])))
	mJ = Fn5536(m, h7, Ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mJ
	if mJ == 0 {
		x5 = mI
		x6 = mG
		x7 = h6
		goto aP
	}
	eR = 0
	apM = m.G1
	apN = *(*int32)(unsafe.Add(a, uint32(apM)+uint32(_consts[1])))
	apO = m.Env.PyDict_SetItem(m, apN, Ak, mJ)
	a = m.M
	if apO < eR {
		c = eR
		h = mI
		d = eR
		e = eR
		f = eR
		g = eR
		i = h6
		goto a
	}
	mK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Al = *(*int32)(unsafe.Add(a, uint32(mK)))
	if 1073741823 < Al {
		goto bS
	}
	Am = Al + -1
	*(*int32)(unsafe.Add(a, uint32(mK))) = Am
	if Am != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, mK)
	a = m.M
bS:
	mL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	An = *(*int32)(unsafe.Add(a, uint32(mM)))
	if 1073741823 < An {
		goto bT
	}
	Ao = An + -1
	*(*int32)(unsafe.Add(a, uint32(mM))) = Ao
	if Ao != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, mM)
	a = m.M
bT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Ap = m.G1
	apP = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = apP
	gf = 1
	apQ = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[46])))
	h8 = Fn5535(m, apQ, b+64, gf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h8
	if h8 == 0 {
		h9 = 0
		c = h9
		h = 14
		d = h9
		e = h9
		f = mL
		g = h9
		i = gf
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h8
	apR = m.G1
	apS = *(*int32)(unsafe.Add(a, uint32(apR)+uint32(_consts[47])))
	mN = Fn5536(m, h8, apS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mN
	if mN != 0 {
		goto kU
	}
	mO = 0
	am1 = mO
	am2 = mO
	am3 = mO
	am4 = mL
kV:
	c = am1
	h = 14
	d = am2
	e = am3
	f = am4
	g = 0
	i = gf
	goto a
kU:
	Aq = m.G1
	apT = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[1])))
	apU = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[48])))
	apV = m.Env.PyDict_SetItem(m, apT, apU, mN)
	a = m.M
	if !(0 <= apV) {
		ia = 0
		am1 = ia
		am2 = ia
		am3 = ia
		am4 = ia
		goto kV
	}
	mP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ar = *(*int32)(unsafe.Add(a, uint32(mP)))
	if 1073741823 < Ar {
		goto bU
	}
	As = Ar + -1
	*(*int32)(unsafe.Add(a, uint32(mP))) = As
	if As != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, mP)
	a = m.M
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	At = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < At {
		goto bV
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(mQ))) = Au
	if Au != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, mQ)
	a = m.M
bV:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ib
	gg = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn5537(m, gg, b+60, b+48, b+44)
	a = m.M
	Av = 17
	apW = m.G1
	apX = *(*int32)(unsafe.Add(a, uint32(apW)+uint32(_consts[49])))
	mR = Fn5535(m, apX, ib, ib)
	a = m.M
	if mR == ib {
		eS = Av
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mR
	Aw = m.G1
	apY = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[1])))
	apZ = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[49])))
	ap0 = m.Env.PyDict_SetItem(m, apY, apZ, mR)
	a = m.M
	if ap0 < 0 {
		eS = Av
		goto ae
	}
	mS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ax = *(*int32)(unsafe.Add(a, uint32(mS)))
	if 1073741823 < Ax {
		goto bW
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(mS))) = Ay
	if Ay != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, mS)
	a = m.M
bW:
	Az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Az
	AA = m.G1
	ap1 = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap1
	mT = 18
	ap2 = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[42])))
	mU = Fn5535(m, ap2, b+64, 1)
	a = m.M
	if mU == Az {
		eS = mT
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mU
	ap3 = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(ap3)+uint32(_consts[50])))
	mV = Fn5536(m, mU, AB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mV
	if mV == 0 {
		eS = mT
		goto ae
	}
	ap4 = m.G1
	ap5 = *(*int32)(unsafe.Add(a, uint32(ap4)+uint32(_consts[1])))
	ap6 = m.Env.PyDict_SetItem(m, ap5, AB, mV)
	a = m.M
	if ap6 < 0 {
		eS = mT
		goto ae
	}
	mW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	AC = *(*int32)(unsafe.Add(a, uint32(mW)))
	if 1073741823 < AC {
		goto bX
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(mW))) = AD
	if AD != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, mW)
	a = m.M
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	mX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	AE = *(*int32)(unsafe.Add(a, uint32(mX)))
	if 1073741823 < AE {
		goto bY
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(mX))) = AF
	if AF != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, mX)
	a = m.M
bY:
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ic
	ap7 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5528(m, ap7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ic
	ap8 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5528(m, ap8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ic
	ap9 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5528(m, ap9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ic
kW:
	arT = m.G1
	arU = *(*int32)(unsafe.Add(a, uint32(arT)+uint32(_consts[43])))
	mZ = Fn5548(m, arU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mZ
	m0 = 0
	if mZ == m0 {
		amY = gf
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mZ
	eT = 1
	BF = m.Env.PyTuple_FromArray(m, b+64, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = BF
	if BF == 0 {
		amY = eT
		goto bZ
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	BG = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < BG {
		goto b0
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = BH
	if BH != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
b0:
	il = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = il
	BI = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < BI {
		BJ = il
		goto kX
	}
	*(*int32)(unsafe.Add(a, uint32(il))) = BI + 1
	arV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	BJ = arV
kX:
	BK = Fn5541(m, BJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = BK
	if BK != 0 {
		goto kY
	}
	m2 = 0
	amU = m2
	amV = m2
	amW = m2
	amX = m0
kZ:
	c = amU
	h = 55
	d = amV
	e = amW
	f = amX
	g = 0
	i = eT
	goto a
l:
	bcU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bcV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bcW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5547(m, gg, bcU, bcV, bcW)
	a = m.M
	c = aV
	h = aW
	d = aX
	e = aY
	f = aZ
	g = a0
	i = gf
	goto a
V:
	aV = fV
	aW = 21
	aX = fW
	aY = fX
	aZ = fY
	a0 = 0
	goto l
b1:
	fV = amZ
	fW = am0
	fX = 0
	fY = id
	goto V
W:
	aV = 0
	aW = fT
	aX = V
	aY = J
	aZ = B
	a0 = fU
	goto l
af:
	fT = hE
	fU = 0
	goto W
b2:
	aV = cf
	aW = ig
	aX = V
	aY = J
	aZ = B
	a0 = 0
	goto l
aQ:
	aV = bT
	aW = ih
	aX = V
	aY = J
	aZ = B
	a0 = 0
	goto l
aq:
	aV = bC
	aW = ii
	aX = V
	aY = J
	aZ = B
	a0 = 0
	goto l
ar:
	aV = bD
	aW = ij
	aX = V
	aY = J
	aZ = B
	a0 = 0
	goto l
as:
	aV = bE
	aW = ik
	aX = V
	aY = J
	aZ = B
	a0 = 0
	goto l
ae:
	aqa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5528(m, aqa)
	a = m.M
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = id
	aqb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5528(m, aqb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = id
	aqc = m.G3
	aqd = *(*int32)(unsafe.Add(a, uint32(aqc)))
	aqe = Fn5538(m, gg, aqd)
	a = m.M
	if aqe == 0 {
		ie = 0
		aV = ie
		aW = eS
		aX = ie
		aY = ie
		aZ = id
		a0 = ie
		goto l
	}
	AG = m.G1
	Fn5539(m, AG+20262, eS, AG+2066)
	a = m.M
	Fn5540(m, gg, b+56, b+52, b+40)
	a = m.M
	aqf = m.G15
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aqf
	ak = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if ak == 0 {
		AH = 0
		amZ = AH
		am0 = AH
		goto b1
	}
	AI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < AI {
		goto k0
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = AI + 1
k0:
	J = Fn5541(m, ak)
	a = m.M
	if J == 0 {
		amZ = ak
		am0 = ak
		goto b1
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < AJ {
		goto b3
	}
	AK = AJ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = AK
	if AK != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b3:
	AL = 0
	V = Fn5542(m, AL, J)
	a = m.M
	if V == 0 {
		fV = ak
		fW = 0
		fX = J
		fY = AL
		goto V
	}
	AM = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[50])))
	aqg = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[51])))
	B = Fn5543(m, V, J, AN, AN, 0, aqg)
	a = m.M
	if B == 0 {
		fV = ak
		fW = V
		fX = J
		fY = 0
		goto V
	}
	if J == ak {
		goto k1
	}
	aqh = m.G1
	aqi = m.Env.PyDict_SetItemString(m, B, aqh+79663, ak)
	a = m.M
	if !(0 <= aqi) {
		fV = ak
		fW = V
		fX = J
		fY = B
		goto V
	}
k1:
	AO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < AO {
		goto b4
	}
	AP = AO + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = AP
	if AP != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
b4:
	ig = 22
	cf = m.Env.PyDict_New(m)
	a = m.M
	if cf == 0 {
		hE = ig
		goto af
	}
	AQ = m.G1
	aqj = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[52])))
	aqk = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[53])))
	aql = m.Env.PyDict_SetItem(m, cf, aqj, aqk)
	a = m.M
	if aql < 0 {
		goto b2
	}
	gh = m.G1
	aqm = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[54])))
	aqn = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[51])))
	aqo = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[1])))
	aqp = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[55])))
	cg = Fn5544(m, gh+772864, aqm, aqn, aqo, aqp)
	a = m.M
	if cg == 0 {
		goto b2
	}
	aqq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cg)+76)) = cf
	gi = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < gi {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gi + 1
	if gi == 1073741823 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = gi
	if gi != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
aR:
	cM = Fn5545(m, cg)
	a = m.M
	if cM == 0 {
		fT = ig
		fU = cg
		goto W
	}
	AR = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < AR {
		goto b5
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = AS
	if AS != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
b5:
	aqr = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aqs = m.G23
	aqt = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(aqt)+uint32(_consts[56])))
	if aqr != aqs {
		goto k2
	}
	aqu = m.Env.PyDict_SetItem(m, B, AT, cM)
	a = m.M
	AU = aqu
k3:
	if 0 <= AU {
		goto k4
	}
	aV = cM
	aW = ig
	aX = V
	aY = J
	aZ = B
	a0 = 0
	goto l
k2:
	aqv = m.Env.PyObject_SetItem(m, B, AT, cM)
	a = m.M
	AU = aqv
	goto k3
k4:
	AV = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < AV {
		goto b6
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = AW
	if AW != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
b6:
	ih = 26
	bT = m.Env.PyDict_New(m)
	a = m.M
	if bT == 0 {
		hE = ih
		goto af
	}
	AX = m.G1
	aqw = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[57])))
	aqx = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[35])))
	aqy = m.Env.PyDict_SetItem(m, bT, aqw, aqx)
	a = m.M
	if aqy < 0 {
		goto aQ
	}
	AY = m.G1
	aqz = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[52])))
	aqA = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[58])))
	aqB = m.Env.PyDict_SetItem(m, bT, aqz, aqA)
	a = m.M
	if aqB < 0 {
		goto aQ
	}
	gj = m.G1
	aqC = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[59])))
	aqD = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[51])))
	aqE = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[1])))
	aqF = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[60])))
	ch = Fn5544(m, gj+772880, aqC, aqD, aqE, aqF)
	a = m.M
	if ch == 0 {
		goto aQ
	}
	aqG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ch)+76)) = bT
	gk = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < gk {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = gk + 1
	if gk == 1073741823 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = gk
	if gk != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
aS:
	cN = Fn5545(m, ch)
	a = m.M
	if cN == 0 {
		fT = ih
		fU = ch
		goto W
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < AZ {
		goto b7
	}
	A0 = AZ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = A0
	if A0 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
b7:
	aqH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aqI = m.G23
	aqJ = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(aqJ)+uint32(_consts[61])))
	if aqH != aqI {
		goto k5
	}
	aqK = m.Env.PyDict_SetItem(m, B, A1, cN)
	a = m.M
	A2 = aqK
k6:
	if 0 <= A2 {
		goto k7
	}
	aV = cN
	aW = ih
	aX = V
	aY = J
	aZ = B
	a0 = 0
	goto l
k5:
	aqL = m.Env.PyObject_SetItem(m, B, A1, cN)
	a = m.M
	A2 = aqL
	goto k6
k7:
	A3 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < A3 {
		goto b8
	}
	A4 = A3 + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = A4
	if A4 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
b8:
	ii = 34
	bC = m.Env.PyDict_New(m)
	a = m.M
	if bC == 0 {
		hE = ii
		goto af
	}
	A5 = m.G1
	aqM = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[62])))
	aqN = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[35])))
	aqO = m.Env.PyDict_SetItem(m, bC, aqM, aqN)
	a = m.M
	if aqO < 0 {
		goto aq
	}
	A6 = m.G1
	aqP = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[63])))
	aqQ = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[35])))
	aqR = m.Env.PyDict_SetItem(m, bC, aqP, aqQ)
	a = m.M
	if aqR < 0 {
		goto aq
	}
	A7 = m.G1
	aqS = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[52])))
	aqT = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[58])))
	aqU = m.Env.PyDict_SetItem(m, bC, aqS, aqT)
	a = m.M
	if aqU < 0 {
		goto aq
	}
	gl = m.G1
	aqV = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[64])))
	aqW = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[51])))
	aqX = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[1])))
	aqY = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[65])))
	ci = Fn5544(m, gl+772896, aqV, aqW, aqX, aqY)
	a = m.M
	if ci == 0 {
		goto aq
	}
	aqZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+76)) = bC
	gm = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < gm {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gm + 1
	if gm == 1073741823 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = gm
	if gm != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
aT:
	cO = Fn5545(m, ci)
	a = m.M
	if cO == 0 {
		fT = ii
		fU = ci
		goto W
	}
	A8 = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < A8 {
		goto b9
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = A9
	if A9 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
b9:
	aq0 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aq1 = m.G23
	aq2 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(aq2)+uint32(_consts[66])))
	if aq0 != aq1 {
		goto k8
	}
	aq3 = m.Env.PyDict_SetItem(m, B, Ba, cO)
	a = m.M
	Bb = aq3
k9:
	if 0 <= Bb {
		goto la
	}
	aV = cO
	aW = ii
	aX = V
	aY = J
	aZ = B
	a0 = 0
	goto l
k8:
	aq4 = m.Env.PyObject_SetItem(m, B, Ba, cO)
	a = m.M
	Bb = aq4
	goto k9
la:
	Bc = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < Bc {
		goto ca
	}
	Bd = Bc + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = Bd
	if Bd != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
ca:
	ij = 42
	bD = m.Env.PyDict_New(m)
	a = m.M
	if bD == 0 {
		hE = ij
		goto af
	}
	Be = m.G1
	aq5 = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[67])))
	aq6 = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[68])))
	aq7 = m.Env.PyDict_SetItem(m, bD, aq5, aq6)
	a = m.M
	if aq7 < 0 {
		goto ar
	}
	Bf = m.G1
	aq8 = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[69])))
	aq9 = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[44])))
	ara = m.Env.PyDict_SetItem(m, bD, aq8, aq9)
	a = m.M
	if ara < 0 {
		goto ar
	}
	Bg = m.G1
	arb = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[52])))
	arc = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[70])))
	ard = m.Env.PyDict_SetItem(m, bD, arb, arc)
	a = m.M
	if ard < 0 {
		goto ar
	}
	gn = m.G1
	are = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[71])))
	arf = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[51])))
	arg = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[1])))
	arh = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[72])))
	cj = Fn5544(m, gn+772912, are, arf, arg, arh)
	a = m.M
	if cj == 0 {
		goto ar
	}
	ari = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cj)+76)) = bD
	gp = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < gp {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = gp + 1
	if gp == 1073741823 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = gp
	if gp != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
aU:
	cP = Fn5545(m, cj)
	a = m.M
	if cP == 0 {
		fT = ij
		fU = cj
		goto W
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < Bh {
		goto cb
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = Bi
	if Bi != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
cb:
	arj = *(*int32)(unsafe.Add(a, uint32(B)+4))
	ark = m.G23
	arl = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(arl)+uint32(_consts[73])))
	if arj != ark {
		goto lb
	}
	arm = m.Env.PyDict_SetItem(m, B, Bj, cP)
	a = m.M
	Bk = arm
lc:
	if 0 <= Bk {
		goto ld
	}
	aV = cP
	aW = ij
	aX = V
	aY = J
	aZ = B
	a0 = 0
	goto l
lb:
	arn = m.Env.PyObject_SetItem(m, B, Bj, cP)
	a = m.M
	Bk = arn
	goto lc
ld:
	Bl = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < Bl {
		goto cc
	}
	Bm = Bl + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = Bm
	if Bm != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
cc:
	ik = 48
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		hE = ik
		goto af
	}
	Bn = m.G1
	aro = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[74])))
	arp = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[75])))
	arq = m.Env.PyDict_SetItem(m, bE, aro, arp)
	a = m.M
	if arq < 0 {
		goto as
	}
	Bo = m.G1
	arr = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[69])))
	ars = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[76])))
	art = m.Env.PyDict_SetItem(m, bE, arr, ars)
	a = m.M
	if art < 0 {
		goto as
	}
	Bp = m.G1
	aru = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[52])))
	arv = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[68])))
	arw = m.Env.PyDict_SetItem(m, bE, aru, arv)
	a = m.M
	if arw < 0 {
		goto as
	}
	gq = m.G1
	arx = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[77])))
	ary = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[51])))
	arz = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[1])))
	arA = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[78])))
	ck = Fn5544(m, gq+772928, arx, ary, arz, arA)
	a = m.M
	if ck == 0 {
		goto as
	}
	arB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ck)+76)) = bE
	gr = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < gr {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gr + 1
	if gr == 1073741823 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = gr
	if gr != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
aV:
	cQ = Fn5545(m, ck)
	a = m.M
	if cQ == 0 {
		fT = ik
		fU = ck
		goto W
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < Bq {
		goto cd
	}
	Br = Bq + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = Br
	if Br != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
cd:
	arC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	arD = m.G23
	arE = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(arE)+uint32(_consts[79])))
	if arC != arD {
		goto le
	}
	arF = m.Env.PyDict_SetItem(m, B, Bs, cQ)
	a = m.M
	Bt = arF
lf:
	if 0 <= Bt {
		goto lg
	}
	aV = cQ
	aW = ik
	aX = V
	aY = J
	aZ = B
	a0 = 0
	goto l
le:
	arG = m.Env.PyObject_SetItem(m, B, Bs, cQ)
	a = m.M
	Bt = arG
	goto lf
lg:
	Bu = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < Bu {
		goto ce
	}
	Bv = Bu + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = Bv
	if Bv != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ce:
	arH = m.G1
	arI = *(*int32)(unsafe.Add(a, uint32(arH)+uint32(_consts[50])))
	cR = Fn5546(m, V, arI, J, B, 0)
	a = m.M
	if cR == 0 {
		fV = 0
		fW = V
		fX = J
		fY = B
		goto V
	}
	arJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	Bw = m.G1
	arK = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[1])))
	arL = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[50])))
	arM = m.Env.PyDict_SetItem(m, arK, arL, cR)
	a = m.M
	if !(0 <= arM) {
		fV = cR
		fW = V
		fX = J
		fY = B
		goto V
	}
	Bx = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < Bx {
		goto cf
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = By
	if By != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
cf:
	Bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Bz {
		goto cg
	}
	BA = Bz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = BA
	if BA != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
cg:
	BB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < BB {
		goto ch
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = BC
	if BC != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ch:
	BD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < BD {
		goto ci
	}
	BE = BD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = BE
	if BE != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ci:
	arN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5528(m, arN)
	a = m.M
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mY
	arO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5528(m, arO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mY
	arP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5528(m, arP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mY
	arQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	arR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	arS = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5547(m, gg, arQ, arR, arS)
	a = m.M
	goto kW
bZ:
	lr = 0
	c = lr
	h = 55
	d = lr
	e = lr
	f = m0
	g = lr
	i = amY
	goto a
kY:
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	BL = *(*int32)(unsafe.Add(a, uint32(m3)))
	if 1073741823 < BL {
		goto cj
	}
	BM = BL + -1
	*(*int32)(unsafe.Add(a, uint32(m3))) = BM
	if BM != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, m3)
	a = m.M
cj:
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = m4
	arW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m5 = Fn5542(m, m4, arW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = m5
	if m5 == m4 {
		goto ck
	}
	BN = m.G1
	arX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[80])))
	BP = 0
	arY = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[51])))
	bf = Fn5543(m, m5, arX, BO, BO, BP, arY)
	a = m.M
	if bf == BP {
		goto ck
	}
	arZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if arZ == m6 {
		im = m6
		goto lh
	}
	ar0 = m.G1
	ar1 = m.Env.PyDict_SetItemString(m, bf, ar0+79663, m6)
	a = m.M
	if ar1 < 0 {
		goto aW
	}
	ar2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	im = ar2
lh:
	BQ = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < BQ {
		goto cl
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = BR
	if BR != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
cl:
	BS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = BS
	m7 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m7
	if m7 == BS {
		goto aX
	}
	BT = m.G1
	ar3 = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[81])))
	ar4 = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[82])))
	ar5 = m.Env.PyDict_SetItem(m, m7, ar3, ar4)
	a = m.M
	if ar5 < 0 {
		goto aX
	}
	ar6 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	ar7 = m.G23
	ar8 = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(ar8)+uint32(_consts[83])))
	BV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ar6 != ar7 {
		goto li
	}
	ar9 = m.Env.PyDict_SetItem(m, bf, BU, BV)
	a = m.M
	BW = ar9
lj:
	if BW < 0 {
		goto aX
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	BX = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < BX {
		goto cm
	}
	BY = BX + -1
	*(*int32)(unsafe.Add(a, uint32(m8))) = BY
	if BY != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, m8)
	a = m.M
cm:
	m9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = m9
	asb = m.G1
	asc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	asd = *(*int32)(unsafe.Add(a, uint32(asb)+uint32(_consts[80])))
	ase = *(*int32)(unsafe.Add(a, uint32(b)+56))
	na = Fn5546(m, asc, asd, ase, bf, m9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = na
	if na == m9 {
		goto aW
	}
	asf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, na)
	a = m.M
	BZ = m.G1
	asg = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[1])))
	ash = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[80])))
	asi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	asj = m.Env.PyDict_SetItem(m, asg, ash, asi)
	a = m.M
	if asj < 0 {
		goto aW
	}
	nb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	B0 = *(*int32)(unsafe.Add(a, uint32(nb)))
	if 1073741823 < B0 {
		goto cn
	}
	B1 = B0 + -1
	*(*int32)(unsafe.Add(a, uint32(nb))) = B1
	if B1 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, nb)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	B2 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < B2 {
		goto co
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = B3
	if B3 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
co:
	nc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B4 = *(*int32)(unsafe.Add(a, uint32(nc)))
	if 1073741823 < B4 {
		goto cp
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(nc))) = B5
	if B5 != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, nc)
	a = m.M
cp:
	nd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nd
	ne = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B6 = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < B6 {
		goto cq
	}
	B7 = B6 + -1
	*(*int32)(unsafe.Add(a, uint32(ne))) = B7
	if B7 != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, ne)
	a = m.M
cq:
	B8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B8
	ask = m.G1
	asl = *(*int32)(unsafe.Add(a, uint32(ask)+uint32(_consts[80])))
	nf = Fn5548(m, asl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nf
	if nf == B8 {
		amT = eT
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nf
	cl = 1
	B9 = m.Env.PyTuple_FromArray(m, b+64, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B9
	if B9 == 0 {
		amT = cl
		goto cr
	}
	ng = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ca = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < Ca {
		goto cs
	}
	Cb = Ca + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = Cb
	if Cb != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
cs:
	in = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = in
	Cc = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < Cc {
		Cd = in
		goto lk
	}
	*(*int32)(unsafe.Add(a, uint32(in))) = Cc + 1
	asm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Cd = asm
lk:
	a2 = Fn5541(m, Cd)
	a = m.M
	if a2 != 0 {
		goto ll
	}
	io = 0
	c = io
	h = 59
	d = io
	e = io
	f = nd
	g = io
	i = cl
	goto a
ck:
	lq = 0
	amU = lq
	amV = lq
	amW = lq
	amX = lq
	goto kZ
aW:
	lp = 0
	c = lp
	h = 55
	d = lp
	e = bf
	f = lp
	g = lp
	i = eT
	goto a
aX:
	lo = 0
	c = lo
	h = 56
	d = lo
	e = bf
	f = lo
	g = lo
	i = eT
	goto a
li:
	asa = m.Env.PyObject_SetItem(m, bf, BU, BV)
	a = m.M
	BW = asa
	goto lj
cr:
	ln = 0
	c = ln
	h = 59
	d = ln
	e = ln
	f = nd
	g = ln
	i = amT
	goto a
ll:
	nh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ce = *(*int32)(unsafe.Add(a, uint32(nh)))
	if 1073741823 < Ce {
		goto ct
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(nh))) = Cf
	if Cf != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, nh)
	a = m.M
ct:
	ni = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ni
	nj = Fn5542(m, ni, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nj
	if nj == ni {
		goto t
	}
	Cg = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[84])))
	Ci = 0
	asn = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[51])))
	nk = Fn5543(m, nj, a2, Ch, Ch, Ci, asn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nk
	if nk == Ci {
		goto t
	}
	nl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a2 == nl {
		ip = nl
		goto lm
	}
	aso = m.G1
	asp = m.Env.PyDict_SetItemString(m, nk, aso+79663, nl)
	a = m.M
	if asp < 0 {
		goto t
	}
	asq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ip = asq
lm:
	Cj = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < Cj {
		goto cu
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = Ck
	if Ck != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
cu:
	Cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Cl
	nm = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nm
	if nm == Cl {
		goto t
	}
	Cm = m.G1
	asr = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[85])))
	ass = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[86])))
	ast = m.Env.PyDict_SetItem(m, nm, asr, ass)
	a = m.M
	if ast < 0 {
		goto t
	}
	Cn = m.G1
	asu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	asv = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[87])))
	asw = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[88])))
	asx = m.Env.PyDict_SetItem(m, asu, asv, asw)
	a = m.M
	if asx < 0 {
		goto t
	}
	Co = m.G1
	asy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	asz = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[89])))
	asA = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[90])))
	asB = m.Env.PyDict_SetItem(m, asy, asz, asA)
	a = m.M
	if asB < 0 {
		goto t
	}
	nn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	asC = *(*int32)(unsafe.Add(a, uint32(nn)+4))
	asD = m.G23
	asE = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(asE)+uint32(_consts[91])))
	Cq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if asC != asD {
		goto ln
	}
	asF = m.Env.PyDict_SetItem(m, nn, Cp, Cq)
	a = m.M
	Cr = asF
lo:
	if Cr < 0 {
		goto t
	}
	no = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Cs = *(*int32)(unsafe.Add(a, uint32(no)))
	if 1073741823 < Cs {
		goto cv
	}
	Ct = Cs + -1
	*(*int32)(unsafe.Add(a, uint32(no))) = Ct
	if Ct != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, no)
	a = m.M
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	np = *(*int32)(unsafe.Add(a, uint32(b)+52))
	asH = *(*int32)(unsafe.Add(a, uint32(np)+4))
	asI = m.G23
	asJ = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(asJ)+uint32(_consts[85])))
	if asH != asI {
		goto lp
	}
	asK = m.G5
	asL = m.Env.PyDict_SetItem(m, np, Cu, asK)
	a = m.M
	Cv = asL
lq:
	Cw = 0
	if Cw <= Cv {
		goto lr
	}
	n = 0
	o = 60
	p = Cw
	q = a2
	r = cl
d:
	amR = 0
	c = n
	h = o
	d = p
	e = q
	f = amR
	g = amR
	i = r
	goto a
t:
	lm = 0
	c = lm
	h = 59
	d = lm
	e = a2
	f = lm
	g = lm
	i = cl
	goto a
ln:
	asG = m.Env.PyObject_SetItem(m, nn, Cp, Cq)
	a = m.M
	Cr = asG
	goto lo
lp:
	asM = m.G5
	asN = m.Env.PyObject_SetItem(m, np, Cu, asM)
	a = m.M
	Cv = asN
	goto lq
ag:
	c = hz
	h = 65
	d = hA
	e = hB
	f = hC
	g = 0
	i = hD
	goto a
x:
	x4 = 0
	hz = x4
	hA = x4
	hB = bU
	hC = x4
	hD = cm
	goto ag
aY:
	amS = 0
	s = amS
	t = cn
	u = amS
	v = a3
	w = aD
	goto c
lr:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	asO = *(*int32)(unsafe.Add(a, uint32(nq)+4))
	asP = m.G23
	asQ = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(asQ)+uint32(_consts[87])))
	if asO != asP {
		goto ls
	}
	asR = m.G5
	asS = m.Env.PyDict_SetItem(m, nq, Cx, asR)
	a = m.M
	Cy = asS
lt:
	Cz = 0
	if Cz <= Cy {
		goto lu
	}
	n = 0
	o = 61
	p = Cz
	q = a2
	r = cl
	goto d
ls:
	asT = m.G5
	asU = m.Env.PyObject_SetItem(m, nq, Cx, asT)
	a = m.M
	Cy = asU
	goto lt
lu:
	nr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	asV = *(*int32)(unsafe.Add(a, uint32(nr)+4))
	asW = m.G23
	asX = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(asX)+uint32(_consts[89])))
	if asV != asW {
		goto lv
	}
	asY = m.G5
	asZ = m.Env.PyDict_SetItem(m, nr, CA, asY)
	a = m.M
	CB = asZ
lw:
	CC = 0
	if CC <= CB {
		goto lx
	}
	n = 0
	o = 62
	p = CC
	q = a2
	r = cl
	goto d
lv:
	as0 = m.G5
	as1 = m.Env.PyObject_SetItem(m, nr, CA, as0)
	a = m.M
	CB = as1
	goto lw
lx:
	as2 = m.G1
	as3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	as4 = *(*int32)(unsafe.Add(a, uint32(as2)+uint32(_consts[84])))
	as5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CD = 0
	ns = Fn5546(m, as3, as4, a2, as5, CD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ns
	if ns == CD {
		goto t
	}
	as6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ns)
	a = m.M
	CE = m.G1
	as7 = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[1])))
	as8 = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[84])))
	as9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ata = m.Env.PyDict_SetItem(m, as7, as8, as9)
	a = m.M
	if ata < 0 {
		goto t
	}
	nt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	CF = *(*int32)(unsafe.Add(a, uint32(nt)))
	if 1073741823 < CF {
		goto cw
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(nt))) = CG
	if CG != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, nt)
	a = m.M
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	nu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CH = *(*int32)(unsafe.Add(a, uint32(nu)))
	if 1073741823 < CH {
		goto cx
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(nu))) = CI
	if CI != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, nu)
	a = m.M
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	nv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CJ = *(*int32)(unsafe.Add(a, uint32(nv)))
	if 1073741823 < CJ {
		goto cy
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(nv))) = CK
	if CK != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, nv)
	a = m.M
cy:
	iq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iq
	CL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < CL {
		goto cz
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = CM
	if CM != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
cz:
	atb = m.G1
	atc = *(*int32)(unsafe.Add(a, uint32(atb)+uint32(_consts[80])))
	eU = Fn5548(m, atc)
	a = m.M
	if eU == 0 {
		nw = 0
		hz = nw
		hA = nw
		hB = nw
		hC = iq
		hD = cl
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eU
	cm = 1
	CN = m.Env.PyTuple_FromArray(m, b+64, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = CN
	if CN == 0 {
		CO = 0
		hz = CO
		hA = CO
		hB = eU
		hC = iq
		hD = cm
		goto ag
	}
	CP = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < CP {
		goto cA
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(eU))) = CQ
	if CQ != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
cA:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CR = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < CR {
		goto ly
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = CR + 1
ly:
	CS = Fn5541(m, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = CS
	if CS == 0 {
		CT = 0
		hz = CT
		hA = CT
		hB = cS
		hC = iq
		hD = cm
		goto ag
	}
	CU = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < CU {
		goto cB
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = CV
	if CV != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
cB:
	atd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bU = Fn5542(m, 0, atd)
	a = m.M
	if bU == 0 {
		ir = 0
		hz = ir
		hA = ir
		hB = ir
		hC = ir
		hD = cm
		goto ag
	}
	CW = m.G1
	ate = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CX = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[92])))
	CY = 0
	atf = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[51])))
	nx = Fn5543(m, bU, ate, CX, CX, CY, atf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nx
	if nx == CY {
		goto x
	}
	atg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ny = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if atg == ny {
		is = ny
		goto lz
	}
	ath = m.G1
	ati = m.Env.PyDict_SetItemString(m, nx, ath+79663, ny)
	a = m.M
	if ati < 0 {
		goto x
	}
	atj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	is = atj
lz:
	CZ = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < CZ {
		goto cC
	}
	C0 = CZ + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = C0
	if C0 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
cC:
	C1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C1
	nz = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nz
	if nz == C1 {
		goto x
	}
	C2 = m.G1
	atk = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[85])))
	atl = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[58])))
	atm = m.Env.PyDict_SetItem(m, nz, atk, atl)
	a = m.M
	if atm < 0 {
		goto x
	}
	C3 = m.G1
	atn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ato = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[93])))
	atp = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[86])))
	atq = m.Env.PyDict_SetItem(m, atn, ato, atp)
	a = m.M
	if atq < 0 {
		goto x
	}
	C4 = m.G1
	atr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ats = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[87])))
	att = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[88])))
	atu = m.Env.PyDict_SetItem(m, atr, ats, att)
	a = m.M
	if atu < 0 {
		goto x
	}
	nA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	atv = *(*int32)(unsafe.Add(a, uint32(nA)+4))
	atw = m.G23
	atx = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(atx)+uint32(_consts[91])))
	C6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if atv != atw {
		goto lA
	}
	aty = m.Env.PyDict_SetItem(m, nA, C5, C6)
	a = m.M
	C7 = aty
lB:
	if C7 < 0 {
		goto x
	}
	nB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	C8 = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < C8 {
		goto cD
	}
	C9 = C8 + -1
	*(*int32)(unsafe.Add(a, uint32(nB))) = C9
	if C9 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	nC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	atA = *(*int32)(unsafe.Add(a, uint32(nC)+4))
	atB = m.G23
	atC = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(atC)+uint32(_consts[93])))
	if atA != atB {
		goto lC
	}
	atD = m.G5
	atE = m.Env.PyDict_SetItem(m, nC, Da, atD)
	a = m.M
	Db = atE
lD:
	Dc = 0
	if Dc <= Db {
		goto lE
	}
	n = 0
	o = 67
	p = Dc
	q = bU
	r = cm
	goto d
lA:
	atz = m.Env.PyObject_SetItem(m, nA, C5, C6)
	a = m.M
	C7 = atz
	goto lB
lC:
	atF = m.G5
	atG = m.Env.PyObject_SetItem(m, nC, Da, atF)
	a = m.M
	Db = atG
	goto lD
lE:
	nD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	atH = *(*int32)(unsafe.Add(a, uint32(nD)+4))
	atI = m.G23
	atJ = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(atJ)+uint32(_consts[87])))
	if atH != atI {
		goto lF
	}
	atK = m.G5
	atL = m.Env.PyDict_SetItem(m, nD, Dd, atK)
	a = m.M
	De = atL
lG:
	Df = 0
	if Df <= De {
		goto lH
	}
	n = 0
	o = 68
	p = Df
	q = bU
	r = cm
	goto d
lF:
	atM = m.G5
	atN = m.Env.PyObject_SetItem(m, nD, Dd, atM)
	a = m.M
	De = atN
	goto lG
lH:
	atO = m.G1
	atP = *(*int32)(unsafe.Add(a, uint32(atO)+uint32(_consts[92])))
	atQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	atR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Dg = 0
	nE = Fn5546(m, bU, atP, atQ, atR, Dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nE
	if nE == Dg {
		goto x
	}
	atS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nE)
	a = m.M
	Dh = m.G1
	atT = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[1])))
	atU = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[92])))
	atV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	atW = m.Env.PyDict_SetItem(m, atT, atU, atV)
	a = m.M
	if atW < 0 {
		goto x
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Di = *(*int32)(unsafe.Add(a, uint32(nF)))
	if 1073741823 < Di {
		goto cE
	}
	Dj = Di + -1
	*(*int32)(unsafe.Add(a, uint32(nF))) = Dj
	if Dj != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, nF)
	a = m.M
cE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	nG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Dk = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < Dk {
		goto cF
	}
	Dl = Dk + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = Dl
	if Dl != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, nG)
	a = m.M
cF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Dm = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < Dm {
		goto cG
	}
	Dn = Dm + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = Dn
	if Dn != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cG:
	nH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Do = *(*int32)(unsafe.Add(a, uint32(nH)))
	if 1073741823 < Do {
		goto cH
	}
	Dp = Do + -1
	*(*int32)(unsafe.Add(a, uint32(nH))) = Dp
	if Dp != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, nH)
	a = m.M
cH:
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gs
	atX = m.G1
	atY = *(*int32)(unsafe.Add(a, uint32(atX)+uint32(_consts[80])))
	nI = Fn5548(m, atY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nI
	cn = 71
	if nI == gs {
		fZ = cn
		f0 = gs
		f1 = cm
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nI
	aD = 1
	a3 = m.Env.PyTuple_FromArray(m, b+64, aD)
	a = m.M
	if a3 == 0 {
		fZ = cn
		f0 = gs
		f1 = aD
		goto T
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Dq = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < Dq {
		goto cI
	}
	Dr = Dq + -1
	*(*int32)(unsafe.Add(a, uint32(nJ))) = Dr
	if Dr != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, nJ)
	a = m.M
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3
	Ds = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Ds {
		Dt = a3
		goto lI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = Ds + 1
	atZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Dt = atZ
lI:
	Du = Fn5541(m, Dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Du
	if Du == 0 {
		nK = 0
		c = nK
		h = cn
		d = nK
		e = a3
		f = gs
		g = nK
		i = aD
		goto a
	}
	nL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Dv = *(*int32)(unsafe.Add(a, uint32(nL)))
	if 1073741823 < Dv {
		goto cJ
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(nL))) = Dw
	if Dw != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, nL)
	a = m.M
cJ:
	nM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nM
	at0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nN = Fn5542(m, nM, at0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nN
	if nN == nM {
		goto aY
	}
	Dx = m.G1
	at1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[94])))
	Dz = 0
	at2 = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[51])))
	nO = Fn5543(m, nN, at1, Dy, Dy, Dz, at2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nO
	if nO == Dz {
		goto aY
	}
	at3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if at3 == a3 {
		goto lJ
	}
	at4 = m.G1
	at5 = m.Env.PyDict_SetItemString(m, nO, at4+79663, a3)
	a = m.M
	if at5 < 0 {
		goto aY
	}
lJ:
	DA = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < DA {
		goto cK
	}
	DB = DA + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = DB
	if DB != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cK:
	aE = m.Env.PyDict_New(m)
	a = m.M
	if aE == 0 {
		bc = cn
		bd = aD
		goto m
	}
	DC = m.G1
	at6 = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[95])))
	at7 = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[58])))
	at8 = m.Env.PyDict_SetItem(m, aE, at6, at7)
	a = m.M
	if at8 < 0 {
		goto D
	}
	DD = m.G1
	at9 = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[96])))
	aua = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[86])))
	aub = m.Env.PyDict_SetItem(m, aE, at9, aua)
	a = m.M
	if aub < 0 {
		goto D
	}
	DE = m.G1
	auc = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[97])))
	aud = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[86])))
	aue = m.Env.PyDict_SetItem(m, aE, auc, aud)
	a = m.M
	if aue < 0 {
		goto D
	}
	DF = m.G1
	auf = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[98])))
	aug = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[86])))
	auh = m.Env.PyDict_SetItem(m, aE, auf, aug)
	a = m.M
	if auh < 0 {
		goto D
	}
	DG = m.G1
	aui = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[99])))
	auj = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[100])))
	auk = m.Env.PyDict_SetItem(m, aE, aui, auj)
	a = m.M
	if auk < 0 {
		goto D
	}
	DH = m.G1
	aul = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[101])))
	aum = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[102])))
	aun = m.Env.PyDict_SetItem(m, aE, aul, aum)
	a = m.M
	if aun < 0 {
		goto D
	}
	DI = m.G1
	auo = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[103])))
	aup = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[58])))
	auq = m.Env.PyDict_SetItem(m, aE, auo, aup)
	a = m.M
	if auq < 0 {
		goto D
	}
	nP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aur = *(*int32)(unsafe.Add(a, uint32(nP)+4))
	aus = m.G23
	aut = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(aut)+uint32(_consts[91])))
	if aur != aus {
		goto lK
	}
	auu = m.Env.PyDict_SetItem(m, nP, DJ, aE)
	a = m.M
	DK = auu
lL:
	if DK < 0 {
		goto D
	}
	DL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < DL {
		goto cL
	}
	DM = DL + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = DM
	if DM != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
cL:
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	auw = *(*int32)(unsafe.Add(a, uint32(nQ)+4))
	aux = m.G23
	auy = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(auy)+uint32(_consts[96])))
	if auw != aux {
		goto lM
	}
	auz = m.G5
	auA = m.Env.PyDict_SetItem(m, nQ, DN, auz)
	a = m.M
	DO = auA
lN:
	DP = 0
	if DP <= DO {
		goto lO
	}
	ah = 73
	ai = DP
	aj = aD
i:
	amQ = 0
	n = amQ
	o = ah
	p = ai
	q = amQ
	r = aj
	goto d
m:
	ah = bc
	ai = 0
	aj = bd
	goto i
D:
	amP = 0
	s = amP
	t = cn
	u = amP
	v = aE
	w = aD
	goto c
lK:
	auv = m.Env.PyObject_SetItem(m, nP, DJ, aE)
	a = m.M
	DK = auv
	goto lL
lM:
	auB = m.G5
	auC = m.Env.PyObject_SetItem(m, nQ, DN, auB)
	a = m.M
	DO = auC
	goto lN
lO:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	auD = *(*int32)(unsafe.Add(a, uint32(nR)+4))
	auE = m.G23
	auF = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(auF)+uint32(_consts[97])))
	if auD != auE {
		goto lP
	}
	auG = m.G5
	auH = m.Env.PyDict_SetItem(m, nR, DQ, auG)
	a = m.M
	DR = auH
lQ:
	DS = 0
	if DS <= DR {
		goto lR
	}
	ah = 74
	ai = DS
	aj = aD
	goto i
lP:
	auI = m.G5
	auJ = m.Env.PyObject_SetItem(m, nR, DQ, auI)
	a = m.M
	DR = auJ
	goto lQ
lR:
	nS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	auK = *(*int32)(unsafe.Add(a, uint32(nS)+4))
	auL = m.G23
	auM = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(auM)+uint32(_consts[98])))
	if auK != auL {
		goto lS
	}
	auN = m.G5
	auO = m.Env.PyDict_SetItem(m, nS, DT, auN)
	a = m.M
	DU = auO
lT:
	DV = 0
	if DV <= DU {
		goto lU
	}
	ah = 75
	ai = DV
	aj = aD
	goto i
lS:
	auP = m.G5
	auQ = m.Env.PyObject_SetItem(m, nS, DT, auP)
	a = m.M
	DU = auQ
	goto lT
lU:
	nT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	auR = *(*int32)(unsafe.Add(a, uint32(nT)+4))
	auS = m.G23
	auT = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(auT)+uint32(_consts[99])))
	if auR != auS {
		goto lV
	}
	auU = m.G5
	auV = m.Env.PyDict_SetItem(m, nT, DW, auU)
	a = m.M
	DX = auV
lW:
	DY = 0
	if DY <= DX {
		goto lX
	}
	ah = 76
	ai = DY
	aj = aD
	goto i
lV:
	auW = m.G5
	auX = m.Env.PyObject_SetItem(m, nT, DW, auW)
	a = m.M
	DX = auX
	goto lW
lX:
	nU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	auY = *(*int32)(unsafe.Add(a, uint32(nU)+4))
	auZ = m.G23
	au0 = m.G1
	DZ = *(*int32)(unsafe.Add(a, uint32(au0)+uint32(_consts[101])))
	if auY != auZ {
		goto lY
	}
	au1 = m.G5
	au2 = m.Env.PyDict_SetItem(m, nU, DZ, au1)
	a = m.M
	D0 = au2
lZ:
	D1 = 0
	if D1 <= D0 {
		goto l0
	}
	ah = 77
	ai = D1
	aj = aD
	goto i
lY:
	au3 = m.G5
	au4 = m.Env.PyObject_SetItem(m, nU, DZ, au3)
	a = m.M
	D0 = au4
	goto lZ
l0:
	au5 = m.G1
	au6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	au7 = *(*int32)(unsafe.Add(a, uint32(au5)+uint32(_consts[94])))
	au8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	au9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	D2 = 0
	cT = Fn5546(m, au6, au7, au8, au9, D2)
	a = m.M
	if cT == D2 {
		bA = cn
		bB = aD
		goto p
	}
	ava = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	D3 = m.G1
	avb = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[1])))
	avc = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[94])))
	avd = m.Env.PyDict_SetItem(m, avb, avc, cT)
	a = m.M
	if !(0 <= avd) {
		D4 = 0
		s = D4
		t = cn
		u = D4
		v = cT
		w = aD
		goto c
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < D5 {
		goto cM
	}
	D6 = D5 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = D6
	if D6 != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
cM:
	nV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	D7 = *(*int32)(unsafe.Add(a, uint32(nV)))
	if 1073741823 < D7 {
		goto cN
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(nV))) = D8
	if D8 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, nV)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	nW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	D9 = *(*int32)(unsafe.Add(a, uint32(nW)))
	if 1073741823 < D9 {
		goto cO
	}
	Ea = D9 + -1
	*(*int32)(unsafe.Add(a, uint32(nW))) = Ea
	if Ea != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, nW)
	a = m.M
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	nX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Eb = *(*int32)(unsafe.Add(a, uint32(nX)))
	if 1073741823 < Eb {
		goto cP
	}
	Ec = Eb + -1
	*(*int32)(unsafe.Add(a, uint32(nX))) = Ec
	if Ec != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, nX)
	a = m.M
cP:
	Ed = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Ed
	ave = m.G1
	avf = *(*int32)(unsafe.Add(a, uint32(ave)+uint32(_consts[80])))
	nY = Fn5548(m, avf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nY
	if nY == Ed {
		amO = aD
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nY
	cU = 1
	Ee = m.Env.PyTuple_FromArray(m, b+64, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ee
	if Ee == 0 {
		amO = cU
		goto cQ
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ef = *(*int32)(unsafe.Add(a, uint32(nZ)))
	if 1073741823 < Ef {
		goto cR
	}
	Eg = Ef + -1
	*(*int32)(unsafe.Add(a, uint32(nZ))) = Eg
	if Eg != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, nZ)
	a = m.M
cR:
	it = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = it
	Eh = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < Eh {
		Ei = it
		goto l1
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = Eh + 1
	avg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ei = avg
l1:
	Ej = Fn5541(m, Ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ej
	if Ej == 0 {
		goto aZ
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ek = *(*int32)(unsafe.Add(a, uint32(n0)))
	if 1073741823 < Ek {
		goto cS
	}
	El = Ek + -1
	*(*int32)(unsafe.Add(a, uint32(n0))) = El
	if El != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, n0)
	a = m.M
cS:
	n1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n1
	avh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n2 = Fn5542(m, n1, avh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n2
	if n2 == n1 {
		goto aZ
	}
	Em = m.G1
	avi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	En = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[104])))
	Eo = 0
	avj = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[51])))
	ac = Fn5543(m, n2, avi, En, En, Eo, avj)
	a = m.M
	if ac == Eo {
		goto aZ
	}
	avk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if avk == n3 {
		iu = n3
		goto l2
	}
	avl = m.G1
	avm = m.Env.PyDict_SetItemString(m, ac, avl+79663, n3)
	a = m.M
	if avm < 0 {
		goto E
	}
	avn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iu = avn
l2:
	Ep = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < Ep {
		goto cT
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = Eq
	if Eq != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
cT:
	Er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Er
	n4 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n4
	if n4 == Er {
		goto E
	}
	Es = m.G1
	avo = *(*int32)(unsafe.Add(a, uint32(Es)+uint32(_consts[29])))
	avp = *(*int32)(unsafe.Add(a, uint32(Es)+uint32(_consts[105])))
	avq = m.Env.PyDict_SetItem(m, n4, avo, avp)
	a = m.M
	if avq < 0 {
		goto E
	}
	Et = m.G1
	avr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	avs = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[106])))
	avt = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[58])))
	avu = m.Env.PyDict_SetItem(m, avr, avs, avt)
	a = m.M
	if avu < 0 {
		goto E
	}
	Eu = m.G1
	avv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	avw = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[97])))
	avx = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[86])))
	avy = m.Env.PyDict_SetItem(m, avv, avw, avx)
	a = m.M
	if avy < 0 {
		goto E
	}
	avz = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	avA = m.G23
	avB = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(avB)+uint32(_consts[91])))
	Ew = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if avz != avA {
		goto l3
	}
	avC = m.Env.PyDict_SetItem(m, ac, Ev, Ew)
	a = m.M
	Ex = avC
l4:
	if Ex < 0 {
		goto E
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Ey = *(*int32)(unsafe.Add(a, uint32(n5)))
	if 1073741823 < Ey {
		goto cU
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(n5))) = Ez
	if Ez != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, n5)
	a = m.M
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	avE = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	avF = m.G23
	avG = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(avG)+uint32(_consts[29])))
	if avE != avF {
		goto l5
	}
	avH = m.G5
	avI = m.Env.PyDict_SetItem(m, ac, EA, avH)
	a = m.M
	EB = avI
l6:
	EC = 0
	if EC <= EB {
		goto l7
	}
	n = 0
	o = 82
	p = EC
	q = ac
	r = cU
	goto d
cQ:
	hy = 0
	c = hy
	h = 81
	d = hy
	e = hy
	f = hy
	g = hy
	i = amO
	goto a
aZ:
	hx = 0
	c = hx
	h = 81
	d = hx
	e = hx
	f = hx
	g = hx
	i = cU
	goto a
E:
	ll = 0
	c = ll
	h = 81
	d = ll
	e = ac
	f = ll
	g = ll
	i = cU
	goto a
l3:
	avD = m.Env.PyObject_SetItem(m, ac, Ev, Ew)
	a = m.M
	Ex = avD
	goto l4
l5:
	avJ = m.G5
	avK = m.Env.PyObject_SetItem(m, ac, EA, avJ)
	a = m.M
	EB = avK
	goto l6
l7:
	avL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	avM = m.G23
	avN = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(avN)+uint32(_consts[97])))
	if avL != avM {
		goto l8
	}
	avO = m.G5
	avP = m.Env.PyDict_SetItem(m, ac, ED, avO)
	a = m.M
	EE = avP
l9:
	EF = 0
	if EF <= EE {
		goto ma
	}
	n = 0
	o = 84
	p = EF
	q = ac
	r = cU
	goto d
l8:
	avQ = m.G5
	avR = m.Env.PyObject_SetItem(m, ac, ED, avQ)
	a = m.M
	EE = avR
	goto l9
ma:
	avS = m.G1
	avT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	avU = *(*int32)(unsafe.Add(a, uint32(avS)+uint32(_consts[104])))
	avV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	EG = 0
	n6 = Fn5546(m, avT, avU, avV, ac, EG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n6
	if n6 == EG {
		goto E
	}
	avW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n6)
	a = m.M
	EH = m.G1
	avX = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[1])))
	avY = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[104])))
	avZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	av0 = m.Env.PyDict_SetItem(m, avX, avY, avZ)
	a = m.M
	if av0 < 0 {
		goto E
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	EI = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < EI {
		goto cV
	}
	EJ = EI + -1
	*(*int32)(unsafe.Add(a, uint32(n7))) = EJ
	if EJ != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, n7)
	a = m.M
cV:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	EK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < EK {
		goto cW
	}
	EL = EK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = EL
	if EL != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
cW:
	n8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	EM = *(*int32)(unsafe.Add(a, uint32(n8)))
	if 1073741823 < EM {
		goto cX
	}
	EN = EM + -1
	*(*int32)(unsafe.Add(a, uint32(n8))) = EN
	if EN != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, n8)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	n9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	EO = *(*int32)(unsafe.Add(a, uint32(n9)))
	if 1073741823 < EO {
		goto cY
	}
	EP = EO + -1
	*(*int32)(unsafe.Add(a, uint32(n9))) = EP
	if EP != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, n9)
	a = m.M
cY:
	EQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = EQ
	av1 = m.G1
	av2 = *(*int32)(unsafe.Add(a, uint32(av1)+uint32(_consts[80])))
	oa = Fn5548(m, av2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oa
	if oa == EQ {
		amN = cU
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oa
	cV = 1
	ER = m.Env.PyTuple_FromArray(m, b+64, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ER
	if ER == 0 {
		amN = cV
		goto cZ
	}
	ob = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ES = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1073741823 < ES {
		goto c0
	}
	ET = ES + -1
	*(*int32)(unsafe.Add(a, uint32(ob))) = ET
	if ET != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, ob)
	a = m.M
c0:
	iv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iv
	EU = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < EU {
		EV = iv
		goto mb
	}
	*(*int32)(unsafe.Add(a, uint32(iv))) = EU + 1
	av3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	EV = av3
mb:
	bg = Fn5541(m, EV)
	a = m.M
	if bg != 0 {
		goto mc
	}
	gt = 0
	c = gt
	h = 87
	d = gt
	e = gt
	f = gt
	g = gt
	i = cV
	goto a
cZ:
	hw = 0
	c = hw
	h = 87
	d = hw
	e = hw
	f = hw
	g = hw
	i = amN
	goto a
mc:
	oc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	EW = *(*int32)(unsafe.Add(a, uint32(oc)))
	if 1073741823 < EW {
		goto c1
	}
	EX = EW + -1
	*(*int32)(unsafe.Add(a, uint32(oc))) = EX
	if EX != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, oc)
	a = m.M
c1:
	od = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = od
	oe = Fn5542(m, od, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oe
	if oe == od {
		goto u
	}
	EY = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[107])))
	E0 = 0
	av4 = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[51])))
	of = Fn5543(m, oe, bg, EZ, EZ, E0, av4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = of
	if of == E0 {
		goto u
	}
	og = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bg == og {
		iw = og
		goto md
	}
	av5 = m.G1
	av6 = m.Env.PyDict_SetItemString(m, of, av5+79663, og)
	a = m.M
	if av6 < 0 {
		goto u
	}
	av7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iw = av7
md:
	E1 = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < E1 {
		goto c2
	}
	E2 = E1 + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = E2
	if E2 != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
c2:
	E3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E3
	oh = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oh
	if oh == E3 {
		goto u
	}
	E4 = m.G1
	av8 = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[87])))
	av9 = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[108])))
	awa = m.Env.PyDict_SetItem(m, oh, av8, av9)
	a = m.M
	if awa < 0 {
		goto u
	}
	E5 = m.G1
	awb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	awc = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[97])))
	awd = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[86])))
	awe = m.Env.PyDict_SetItem(m, awb, awc, awd)
	a = m.M
	if awe < 0 {
		goto u
	}
	E6 = m.G1
	awf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	awg = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[109])))
	awh = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[110])))
	awi = m.Env.PyDict_SetItem(m, awf, awg, awh)
	a = m.M
	if awi < 0 {
		goto u
	}
	oi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	awj = *(*int32)(unsafe.Add(a, uint32(oi)+4))
	awk = m.G23
	awl = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(awl)+uint32(_consts[91])))
	E8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if awj != awk {
		goto me
	}
	awm = m.Env.PyDict_SetItem(m, oi, E7, E8)
	a = m.M
	E9 = awm
mf:
	if E9 < 0 {
		goto u
	}
	oj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fa = *(*int32)(unsafe.Add(a, uint32(oj)))
	if 1073741823 < Fa {
		goto c3
	}
	Fb = Fa + -1
	*(*int32)(unsafe.Add(a, uint32(oj))) = Fb
	if Fb != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, oj)
	a = m.M
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ok = *(*int32)(unsafe.Add(a, uint32(b)+52))
	awo = *(*int32)(unsafe.Add(a, uint32(ok)+4))
	awp = m.G23
	awq = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(awq)+uint32(_consts[97])))
	if awo != awp {
		goto mg
	}
	awr = m.G5
	aws = m.Env.PyDict_SetItem(m, ok, Fc, awr)
	a = m.M
	Fd = aws
mh:
	Fe = 0
	if Fe <= Fd {
		goto mi
	}
	n = 0
	o = 89
	p = Fe
	q = bg
	r = cV
	goto d
u:
	lk = 0
	c = lk
	h = 87
	d = lk
	e = bg
	f = lk
	g = lk
	i = cV
	goto a
me:
	awn = m.Env.PyObject_SetItem(m, oi, E7, E8)
	a = m.M
	E9 = awn
	goto mf
mg:
	awt = m.G5
	awu = m.Env.PyObject_SetItem(m, ok, Fc, awt)
	a = m.M
	Fd = awu
	goto mh
mi:
	ol = *(*int32)(unsafe.Add(a, uint32(b)+52))
	awv = *(*int32)(unsafe.Add(a, uint32(ol)+4))
	aww = m.G23
	awx = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(awx)+uint32(_consts[109])))
	if awv != aww {
		goto mj
	}
	awy = m.G5
	awz = m.Env.PyDict_SetItem(m, ol, Ff, awy)
	a = m.M
	Fg = awz
mk:
	Fh = 0
	if Fh <= Fg {
		goto ml
	}
	n = 0
	o = 90
	p = Fh
	q = bg
	r = cV
	goto d
mj:
	awA = m.G5
	awB = m.Env.PyObject_SetItem(m, ol, Ff, awA)
	a = m.M
	Fg = awB
	goto mk
ml:
	awC = m.G1
	awD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	awE = *(*int32)(unsafe.Add(a, uint32(awC)+uint32(_consts[107])))
	awF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fi = 0
	om = Fn5546(m, awD, awE, bg, awF, Fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = om
	if om == Fi {
		goto u
	}
	awG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, om)
	a = m.M
	Fj = m.G1
	awH = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[1])))
	awI = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[107])))
	awJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	awK = m.Env.PyDict_SetItem(m, awH, awI, awJ)
	a = m.M
	if awK < 0 {
		goto u
	}
	on = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fk = *(*int32)(unsafe.Add(a, uint32(on)))
	if 1073741823 < Fk {
		goto c4
	}
	Fl = Fk + -1
	*(*int32)(unsafe.Add(a, uint32(on))) = Fl
	if Fl != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, on)
	a = m.M
c4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	oo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fm = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < Fm {
		goto c5
	}
	Fn = Fm + -1
	*(*int32)(unsafe.Add(a, uint32(oo))) = Fn
	if Fn != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, oo)
	a = m.M
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	op = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fo = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < Fo {
		goto c6
	}
	Fp = Fo + -1
	*(*int32)(unsafe.Add(a, uint32(op))) = Fp
	if Fp != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, op)
	a = m.M
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Fq = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Fq {
		goto c7
	}
	Fr = Fq + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Fr
	if Fr != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
c7:
	awL = m.G1
	awM = *(*int32)(unsafe.Add(a, uint32(awL)+uint32(_consts[43])))
	eV = Fn5548(m, awM)
	a = m.M
	if eV != 0 {
		goto mm
	}
	oq = 0
	hs = oq
	ht = oq
	hu = oq
	hv = cV
at:
	amM = 0
	c = hs
	h = 93
	d = ht
	e = hu
	f = amM
	g = amM
	i = hv
	goto a
mm:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = eV
	bF = 1
	Fs = m.Env.PyTuple_FromArray(m, b+64, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Fs
	if Fs == 0 {
		Ft = 0
		hs = Ft
		ht = Ft
		hu = eV
		hv = bF
		goto at
	}
	Fu = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < Fu {
		goto c8
	}
	Fv = Fu + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = Fv
	if Fv != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
c8:
	cW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fw = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < Fw {
		goto mn
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = Fw + 1
mn:
	Fx = Fn5541(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Fx
	if Fx == 0 {
		Fy = 0
		hs = Fy
		ht = Fy
		hu = cW
		hv = bF
		goto at
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < Fz {
		goto c9
	}
	FA = Fz + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = FA
	if FA != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
c9:
	awN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bh = Fn5542(m, 0, awN)
	a = m.M
	if bh == 0 {
		or = 0
		hs = or
		ht = or
		hu = or
		hv = bF
		goto at
	}
	FB = m.G1
	awO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	FC = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[111])))
	FD = 0
	awP = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[51])))
	os = Fn5543(m, bh, awO, FC, FC, FD, awP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = os
	if os == FD {
		goto I
	}
	awQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ot = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if awQ == ot {
		ix = ot
		goto mo
	}
	awR = m.G1
	awS = m.Env.PyDict_SetItemString(m, os, awR+79663, ot)
	a = m.M
	if awS < 0 {
		goto I
	}
	awT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ix = awT
mo:
	FE = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < FE {
		goto da
	}
	FF = FE + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = FF
	if FF != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
da:
	FG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = FG
	ou = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ou
	if ou == FG {
		goto I
	}
	FH = m.G1
	awU = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[112])))
	awV = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[58])))
	awW = m.Env.PyDict_SetItem(m, ou, awU, awV)
	a = m.M
	if awW < 0 {
		goto I
	}
	ov = *(*int32)(unsafe.Add(a, uint32(b)+40))
	awX = *(*int32)(unsafe.Add(a, uint32(ov)+4))
	awY = m.G23
	awZ = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(awZ)+uint32(_consts[91])))
	FJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if awX != awY {
		goto mp
	}
	aw0 = m.Env.PyDict_SetItem(m, ov, FI, FJ)
	a = m.M
	FK = aw0
mq:
	if FK < 0 {
		goto I
	}
	ow = *(*int32)(unsafe.Add(a, uint32(b)+56))
	FL = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < FL {
		goto db
	}
	FM = FL + -1
	*(*int32)(unsafe.Add(a, uint32(ow))) = FM
	if FM != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, ow)
	a = m.M
db:
	FN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = FN
	iy = 94
	aw2 = m.G1
	aw3 = *(*int32)(unsafe.Add(a, uint32(aw2)+uint32(_consts[41])))
	eW = Fn5548(m, aw3)
	a = m.M
	if eW == FN {
		hp = iy
		hq = bh
		hr = bF
		goto ah
	}
	iz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iz
	FO = m.G1
	aw4 = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw4
	cX = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[114])))
	if cX == iz {
		lf = iz
		lg = iy
		lh = bh
		li = eW
		lj = bF
		goto a0
	}
	FP = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < FP {
		goto mr
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = FP + 1
mr:
	aw5 = m.Env.PyObject_Vectorcall(m, eW, b+68, int32(-2147483648), cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw5
	FQ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < FQ {
		goto dc
	}
	FR = FQ + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = FR
	if FR != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
dc:
	FS = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < FS {
		goto dd
	}
	FT = FS + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = FT
	if FT != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
dd:
	ox = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ox != 0 {
		goto ms
	}
	lf = iz
	lg = iy
	lh = bh
	li = 0
	lj = bF
a0:
	amJ = 0
	c = lf
	h = lg
	d = amJ
	e = lh
	f = li
	g = amJ
	i = lj
	goto a
I:
	amL = 0
	hs = amL
	ht = amL
	hu = bh
	hv = bF
	goto at
mp:
	aw1 = m.Env.PyObject_SetItem(m, ov, FI, FJ)
	a = m.M
	FK = aw1
	goto mq
ah:
	amK = 0
	s = amK
	t = hp
	u = amK
	v = hq
	w = hr
	goto c
ms:
	oy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aw6 = *(*int32)(unsafe.Add(a, uint32(oy)+4))
	aw7 = m.G23
	aw8 = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(aw8)+uint32(_consts[112])))
	if aw6 != aw7 {
		goto mt
	}
	aw9 = m.Env.PyDict_SetItem(m, oy, FU, ox)
	a = m.M
	FV = aw9
mu:
	if FV < 0 {
		hp = iy
		hq = bh
		hr = bF
		goto ah
	}
	oz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	FW = *(*int32)(unsafe.Add(a, uint32(oz)))
	if 1073741823 < FW {
		goto de
	}
	FX = FW + -1
	*(*int32)(unsafe.Add(a, uint32(oz))) = FX
	if FX != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, oz)
	a = m.M
de:
	oA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oA
	axb = m.G1
	axc = *(*int32)(unsafe.Add(a, uint32(axb)+uint32(_consts[111])))
	axd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	axe = *(*int32)(unsafe.Add(a, uint32(b)+40))
	oB = Fn5546(m, bh, axc, axd, axe, oA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oB
	if oB == oA {
		goto I
	}
	axf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oB)
	a = m.M
	FY = m.G1
	axg = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[1])))
	axh = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[111])))
	axi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	axj = m.Env.PyDict_SetItem(m, axg, axh, axi)
	a = m.M
	if axj < 0 {
		goto I
	}
	oC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	FZ = *(*int32)(unsafe.Add(a, uint32(oC)))
	if 1073741823 < FZ {
		goto df
	}
	F0 = FZ + -1
	*(*int32)(unsafe.Add(a, uint32(oC))) = F0
	if F0 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, oC)
	a = m.M
df:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	oD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F1 = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < F1 {
		goto dg
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = F2
	if F2 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, oD)
	a = m.M
dg:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	F3 = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < F3 {
		goto dh
	}
	F4 = F3 + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = F4
	if F4 != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
dh:
	oE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F5 = *(*int32)(unsafe.Add(a, uint32(oE)))
	if 1073741823 < F5 {
		goto di
	}
	F6 = F5 + -1
	*(*int32)(unsafe.Add(a, uint32(oE))) = F6
	if F6 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, oE)
	a = m.M
di:
	F7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F7
	axk = m.G1
	axl = *(*int32)(unsafe.Add(a, uint32(axk)+uint32(_consts[43])))
	oF = Fn5548(m, axl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oF
	eX = 97
	if oF == F7 {
		amI = bF
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oF
	bV = 1
	bi = m.Env.PyTuple_FromArray(m, b+64, bV)
	a = m.M
	if bi == 0 {
		amI = bV
		goto dj
	}
	oG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	F8 = *(*int32)(unsafe.Add(a, uint32(oG)))
	if 1073741823 < F8 {
		goto dk
	}
	F9 = F8 + -1
	*(*int32)(unsafe.Add(a, uint32(oG))) = F9
	if F9 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, oG)
	a = m.M
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	Ga = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Ga {
		Gb = bi
		goto mv
	}
	*(*int32)(unsafe.Add(a, uint32(bi))) = Ga + 1
	axm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gb = axm
mv:
	Gc = Fn5541(m, Gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Gc
	if Gc == 0 {
		goto au
	}
	oH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gd = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < Gd {
		goto dl
	}
	Ge = Gd + -1
	*(*int32)(unsafe.Add(a, uint32(oH))) = Ge
	if Ge != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, oH)
	a = m.M
dl:
	oI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oI
	axn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	oJ = Fn5542(m, oI, axn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oJ
	if oJ == oI {
		goto au
	}
	Gf = m.G1
	axo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[115])))
	Gh = 0
	axp = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[51])))
	oK = Fn5543(m, oJ, axo, Gg, Gg, Gh, axp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oK
	if oK == Gh {
		goto au
	}
	axq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if axq == bi {
		goto mw
	}
	axr = m.G1
	axs = m.Env.PyDict_SetItemString(m, oK, axr+79663, bi)
	a = m.M
	if axs < 0 {
		goto au
	}
mw:
	Gi = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Gi {
		goto dm
	}
	Gj = Gi + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Gj
	if Gj != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
dm:
	bW = m.Env.PyDict_New(m)
	a = m.M
	if bW == 0 {
		bc = eX
		bd = bV
		goto m
	}
	Gk = m.G1
	axt = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[116])))
	axu = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[58])))
	axv = m.Env.PyDict_SetItem(m, bW, axt, axu)
	a = m.M
	if axv < 0 {
		goto a1
	}
	Gl = m.G1
	axw = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[117])))
	axx = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[118])))
	axy = m.Env.PyDict_SetItem(m, bW, axw, axx)
	a = m.M
	if axy < 0 {
		goto a1
	}
	oL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	axz = *(*int32)(unsafe.Add(a, uint32(oL)+4))
	axA = m.G23
	axB = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(axB)+uint32(_consts[91])))
	if axz != axA {
		goto mx
	}
	axC = m.Env.PyDict_SetItem(m, oL, Gm, bW)
	a = m.M
	Gn = axC
my:
	if Gn < 0 {
		goto a1
	}
	Go = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < Go {
		goto dn
	}
	Gp = Go + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = Gp
	if Gp != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dn:
	oM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	axE = *(*int32)(unsafe.Add(a, uint32(oM)+4))
	axF = m.G23
	axG = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(axG)+uint32(_consts[117])))
	if axE != axF {
		goto mz
	}
	axH = m.G5
	axI = m.Env.PyDict_SetItem(m, oM, Gq, axH)
	a = m.M
	Gr = axI
mA:
	Gs = 0
	if Gs <= Gr {
		goto mB
	}
	ah = 99
	ai = Gs
	aj = bV
	goto i
mt:
	axa = m.Env.PyObject_SetItem(m, oy, FU, ox)
	a = m.M
	FV = axa
	goto mu
dj:
	ho = 0
	c = ho
	h = eX
	d = ho
	e = ho
	f = ho
	g = ho
	i = amI
	goto a
au:
	amH = 0
	s = amH
	t = eX
	u = amH
	v = bi
	w = bV
	goto c
a1:
	amG = 0
	s = amG
	t = eX
	u = amG
	v = bW
	w = bV
	goto c
mx:
	axD = m.Env.PyObject_SetItem(m, oL, Gm, bW)
	a = m.M
	Gn = axD
	goto my
mz:
	axJ = m.G5
	axK = m.Env.PyObject_SetItem(m, oM, Gq, axJ)
	a = m.M
	Gr = axK
	goto mA
mB:
	axL = m.G1
	axM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	axN = *(*int32)(unsafe.Add(a, uint32(axL)+uint32(_consts[115])))
	axO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	axP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Gt = 0
	cY = Fn5546(m, axM, axN, axO, axP, Gt)
	a = m.M
	if cY == Gt {
		bA = eX
		bB = bV
		goto p
	}
	axQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	Gu = m.G1
	axR = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[1])))
	axS = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[115])))
	axT = m.Env.PyDict_SetItem(m, axR, axS, cY)
	a = m.M
	if !(0 <= axT) {
		Gv = 0
		s = Gv
		t = eX
		u = Gv
		v = cY
		w = bV
		goto c
	}
	Gw = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < Gw {
		goto do
	}
	Gx = Gw + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = Gx
	if Gx != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
do:
	oN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Gy = *(*int32)(unsafe.Add(a, uint32(oN)))
	if 1073741823 < Gy {
		goto dp
	}
	Gz = Gy + -1
	*(*int32)(unsafe.Add(a, uint32(oN))) = Gz
	if Gz != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, oN)
	a = m.M
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	oO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GA = *(*int32)(unsafe.Add(a, uint32(oO)))
	if 1073741823 < GA {
		goto dq
	}
	GB = GA + -1
	*(*int32)(unsafe.Add(a, uint32(oO))) = GB
	if GB != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, oO)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	oP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	GC = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < GC {
		goto dr
	}
	GD = GC + -1
	*(*int32)(unsafe.Add(a, uint32(oP))) = GD
	if GD != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, oP)
	a = m.M
dr:
	GE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = GE
	axU = m.G1
	axV = *(*int32)(unsafe.Add(a, uint32(axU)+uint32(_consts[80])))
	oQ = Fn5548(m, axV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oQ
	if oQ == GE {
		amF = bV
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oQ
	bj = 1
	GF = m.Env.PyTuple_FromArray(m, b+64, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GF
	if GF == 0 {
		amF = bj
		goto ds
	}
	oR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	GG = *(*int32)(unsafe.Add(a, uint32(oR)))
	if 1073741823 < GG {
		goto dt
	}
	GH = GG + -1
	*(*int32)(unsafe.Add(a, uint32(oR))) = GH
	if GH != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, oR)
	a = m.M
dt:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = iA
	GI = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < GI {
		GJ = iA
		goto mC
	}
	*(*int32)(unsafe.Add(a, uint32(iA))) = GI + 1
	axW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	GJ = axW
mC:
	GK = Fn5541(m, GJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = GK
	if GK == 0 {
		goto a2
	}
	oS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	GL = *(*int32)(unsafe.Add(a, uint32(oS)))
	if 1073741823 < GL {
		goto du
	}
	GM = GL + -1
	*(*int32)(unsafe.Add(a, uint32(oS))) = GM
	if GM != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, oS)
	a = m.M
du:
	oT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oT
	axX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oU = Fn5542(m, oT, axX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oU
	if oU == oT {
		goto a2
	}
	GN = m.G1
	axY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	GO = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[119])))
	GP = 0
	axZ = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[51])))
	C = Fn5543(m, oU, axY, GO, GO, GP, axZ)
	a = m.M
	if C == GP {
		goto a2
	}
	ax0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ax0 == oV {
		iB = oV
		goto mD
	}
	ax1 = m.G1
	ax2 = m.Env.PyDict_SetItemString(m, C, ax1+79663, oV)
	a = m.M
	if ax2 < 0 {
		goto J
	}
	ax3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iB = ax3
mD:
	GQ = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < GQ {
		goto dv
	}
	GR = GQ + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = GR
	if GR != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
dv:
	GS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GS
	oW = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oW
	if oW == GS {
		goto J
	}
	GT = m.G1
	ax4 = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[85])))
	ax5 = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[86])))
	ax6 = m.Env.PyDict_SetItem(m, oW, ax4, ax5)
	a = m.M
	if ax6 < 0 {
		goto J
	}
	GU = m.G1
	ax7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ax8 = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[120])))
	ax9 = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[86])))
	aya = m.Env.PyDict_SetItem(m, ax7, ax8, ax9)
	a = m.M
	if aya < 0 {
		goto J
	}
	GV = m.G1
	ayb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ayc = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[121])))
	ayd = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[86])))
	aye = m.Env.PyDict_SetItem(m, ayb, ayc, ayd)
	a = m.M
	if aye < 0 {
		goto J
	}
	GW = m.G1
	ayf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ayg = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[122])))
	ayh = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[123])))
	ayi = m.Env.PyDict_SetItem(m, ayf, ayg, ayh)
	a = m.M
	if ayi < 0 {
		goto J
	}
	GX = m.G1
	ayj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ayk = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[124])))
	ayl = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[123])))
	aym = m.Env.PyDict_SetItem(m, ayj, ayk, ayl)
	a = m.M
	if aym < 0 {
		goto J
	}
	ayn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ayo = m.G23
	ayp = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(ayp)+uint32(_consts[91])))
	GZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ayn != ayo {
		goto mE
	}
	ayq = m.Env.PyDict_SetItem(m, C, GY, GZ)
	a = m.M
	G2 = ayq
mF:
	if G2 < 0 {
		goto a3
	}
	oX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	G4 = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < G4 {
		goto dw
	}
	G8 = G4 + -1
	*(*int32)(unsafe.Add(a, uint32(oX))) = G8
	if G8 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, oX)
	a = m.M
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ays = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ayt = m.G23
	ayu = m.G1
	G9 = *(*int32)(unsafe.Add(a, uint32(ayu)+uint32(_consts[85])))
	if ays != ayt {
		goto mG
	}
	ayv = m.G5
	ayw = m.Env.PyDict_SetItem(m, C, G9, ayv)
	a = m.M
	Ha = ayw
mH:
	Hb = 0
	if Hb <= Ha {
		goto mI
	}
	n = 0
	o = 103
	p = Hb
	q = C
	r = bj
	goto d
ds:
	hn = 0
	c = hn
	h = 102
	d = hn
	e = hn
	f = hn
	g = hn
	i = amF
	goto a
a2:
	hm = 0
	c = hm
	h = 102
	d = hm
	e = hm
	f = hm
	g = hm
	i = bj
	goto a
J:
	le = 0
	c = le
	h = 102
	d = le
	e = C
	f = le
	g = le
	i = bj
	goto a
mE:
	ayr = m.Env.PyObject_SetItem(m, C, GY, GZ)
	a = m.M
	G2 = ayr
	goto mF
a3:
	ld = 0
	c = ld
	h = 102
	d = ld
	e = C
	f = ld
	g = ld
	i = bj
	goto a
mG:
	ayx = m.G5
	ayy = m.Env.PyObject_SetItem(m, C, G9, ayx)
	a = m.M
	Ha = ayy
	goto mH
mI:
	ayz = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ayA = m.G23
	ayB = m.G1
	Hc = *(*int32)(unsafe.Add(a, uint32(ayB)+uint32(_consts[120])))
	if ayz != ayA {
		goto mJ
	}
	ayC = m.G5
	ayD = m.Env.PyDict_SetItem(m, C, Hc, ayC)
	a = m.M
	Hd = ayD
mK:
	He = 0
	if He <= Hd {
		goto mL
	}
	n = 0
	o = 104
	p = He
	q = C
	r = bj
	goto d
mJ:
	ayE = m.G5
	ayF = m.Env.PyObject_SetItem(m, C, Hc, ayE)
	a = m.M
	Hd = ayF
	goto mK
mL:
	ayG = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ayH = m.G23
	ayI = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(ayI)+uint32(_consts[121])))
	if ayG != ayH {
		goto mM
	}
	ayJ = m.G5
	ayK = m.Env.PyDict_SetItem(m, C, Hf, ayJ)
	a = m.M
	Hg = ayK
mN:
	Hh = 0
	if Hh <= Hg {
		goto mO
	}
	n = 0
	o = 105
	p = Hh
	q = C
	r = bj
	goto d
mM:
	ayL = m.G5
	ayM = m.Env.PyObject_SetItem(m, C, Hf, ayL)
	a = m.M
	Hg = ayM
	goto mN
mO:
	ayN = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ayO = m.G23
	ayP = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(ayP)+uint32(_consts[122])))
	if ayN != ayO {
		goto mP
	}
	ayQ = m.G5
	ayR = m.Env.PyDict_SetItem(m, C, Hi, ayQ)
	a = m.M
	Hj = ayR
mQ:
	Hk = 0
	if Hk <= Hj {
		goto mR
	}
	n = 0
	o = 106
	p = Hk
	q = C
	r = bj
	goto d
mP:
	ayS = m.G5
	ayT = m.Env.PyObject_SetItem(m, C, Hi, ayS)
	a = m.M
	Hj = ayT
	goto mQ
mR:
	ayU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ayV = m.G23
	ayW = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(ayW)+uint32(_consts[124])))
	if ayU != ayV {
		goto mS
	}
	ayX = m.G5
	ayY = m.Env.PyDict_SetItem(m, C, Hl, ayX)
	a = m.M
	Hm = ayY
mT:
	Hn = 0
	if Hn <= Hm {
		goto mU
	}
	n = 0
	o = 107
	p = Hn
	q = C
	r = bj
	goto d
mS:
	ayZ = m.G5
	ay0 = m.Env.PyObject_SetItem(m, C, Hl, ayZ)
	a = m.M
	Hm = ay0
	goto mT
mU:
	ay1 = m.G1
	ay2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ay3 = *(*int32)(unsafe.Add(a, uint32(ay1)+uint32(_consts[119])))
	ay4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ho = 0
	oY = Fn5546(m, ay2, ay3, ay4, C, Ho)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oY
	if oY == Ho {
		goto a3
	}
	ay5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oY)
	a = m.M
	Hp = m.G1
	ay6 = *(*int32)(unsafe.Add(a, uint32(Hp)+uint32(_consts[1])))
	ay7 = *(*int32)(unsafe.Add(a, uint32(Hp)+uint32(_consts[119])))
	ay8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ay9 = m.Env.PyDict_SetItem(m, ay6, ay7, ay8)
	a = m.M
	if ay9 < 0 {
		goto a3
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hq = *(*int32)(unsafe.Add(a, uint32(oZ)))
	if 1073741823 < Hq {
		goto dx
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(oZ))) = Hr
	if Hr != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, oZ)
	a = m.M
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Hs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Hs {
		goto dy
	}
	Ht = Hs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = Ht
	if Ht != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
dy:
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Hu = *(*int32)(unsafe.Add(a, uint32(o0)))
	if 1073741823 < Hu {
		goto dz
	}
	Hv = Hu + -1
	*(*int32)(unsafe.Add(a, uint32(o0))) = Hv
	if Hv != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, o0)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Hw = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < Hw {
		goto dA
	}
	Hx = Hw + -1
	*(*int32)(unsafe.Add(a, uint32(o1))) = Hx
	if Hx != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, o1)
	a = m.M
dA:
	Hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Hy
	aza = m.G1
	azb = *(*int32)(unsafe.Add(a, uint32(aza)+uint32(_consts[80])))
	o2 = Fn5548(m, azb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o2
	if o2 == Hy {
		amE = bj
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o2
	bX = 1
	Hz = m.Env.PyTuple_FromArray(m, b+64, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Hz
	if Hz == 0 {
		amE = bX
		goto dB
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HA = *(*int32)(unsafe.Add(a, uint32(o3)))
	if 1073741823 < HA {
		goto dC
	}
	HB = HA + -1
	*(*int32)(unsafe.Add(a, uint32(o3))) = HB
	if HB != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, o3)
	a = m.M
dC:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iC
	HC = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < HC {
		HD = iC
		goto mV
	}
	*(*int32)(unsafe.Add(a, uint32(iC))) = HC + 1
	azc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HD = azc
mV:
	bG = Fn5541(m, HD)
	a = m.M
	if bG != 0 {
		goto mW
	}
	gu = 0
	c = gu
	h = 110
	d = gu
	e = gu
	f = gu
	g = gu
	i = bX
	goto a
dB:
	hl = 0
	c = hl
	h = 110
	d = hl
	e = hl
	f = hl
	g = hl
	i = amE
	goto a
mW:
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HE = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < HE {
		goto dD
	}
	HF = HE + -1
	*(*int32)(unsafe.Add(a, uint32(o4))) = HF
	if HF != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, o4)
	a = m.M
dD:
	o5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o5
	o6 = Fn5542(m, o5, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o6
	if o6 == o5 {
		goto y
	}
	HG = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[125])))
	HI = 0
	azd = *(*int32)(unsafe.Add(a, uint32(HG)+uint32(_consts[51])))
	o7 = Fn5543(m, o6, bG, HH, HH, HI, azd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o7
	if o7 == HI {
		goto y
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bG == o8 {
		iD = o8
		goto mX
	}
	aze = m.G1
	azf = m.Env.PyDict_SetItemString(m, o7, aze+79663, o8)
	a = m.M
	if azf < 0 {
		goto y
	}
	azg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iD = azg
mX:
	HJ = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < HJ {
		goto dE
	}
	HK = HJ + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = HK
	if HK != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
dE:
	HL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = HL
	o9 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o9
	if o9 == HL {
		goto y
	}
	HM = m.G1
	azh = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[97])))
	azi = *(*int32)(unsafe.Add(a, uint32(HM)+uint32(_consts[86])))
	azj = m.Env.PyDict_SetItem(m, o9, azh, azi)
	a = m.M
	if azj < 0 {
		goto y
	}
	HN = m.G1
	azk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	azl = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[87])))
	azm = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[40])))
	azn = m.Env.PyDict_SetItem(m, azk, azl, azm)
	a = m.M
	if azn < 0 {
		goto y
	}
	pa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	azo = *(*int32)(unsafe.Add(a, uint32(pa)+4))
	azp = m.G23
	azq = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(azq)+uint32(_consts[91])))
	HP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if azo != azp {
		goto mY
	}
	azr = m.Env.PyDict_SetItem(m, pa, HO, HP)
	a = m.M
	HQ = azr
mZ:
	if HQ < 0 {
		goto y
	}
	pb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	HR = *(*int32)(unsafe.Add(a, uint32(pb)))
	if 1073741823 < HR {
		goto dF
	}
	HS = HR + -1
	*(*int32)(unsafe.Add(a, uint32(pb))) = HS
	if HS != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, pb)
	a = m.M
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	pc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	azt = *(*int32)(unsafe.Add(a, uint32(pc)+4))
	azu = m.G23
	azv = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(azv)+uint32(_consts[97])))
	if azt != azu {
		goto m0
	}
	azw = m.G5
	azx = m.Env.PyDict_SetItem(m, pc, HT, azw)
	a = m.M
	HU = azx
m1:
	HV = 0
	if HV <= HU {
		goto m2
	}
	n = 0
	o = 111
	p = HV
	q = bG
	r = bX
	goto d
y:
	lc = 0
	c = lc
	h = 110
	d = lc
	e = bG
	f = lc
	g = lc
	i = bX
	goto a
mY:
	azs = m.Env.PyObject_SetItem(m, pa, HO, HP)
	a = m.M
	HQ = azs
	goto mZ
m0:
	azy = m.G5
	azz = m.Env.PyObject_SetItem(m, pc, HT, azy)
	a = m.M
	HU = azz
	goto m1
m2:
	azA = m.G1
	azB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	azC = *(*int32)(unsafe.Add(a, uint32(azA)+uint32(_consts[125])))
	azD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HW = 0
	pd = Fn5546(m, azB, azC, bG, azD, HW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pd
	if pd == HW {
		goto y
	}
	azE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pd)
	a = m.M
	HX = m.G1
	azF = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[1])))
	azG = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[125])))
	azH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	azI = m.Env.PyDict_SetItem(m, azF, azG, azH)
	a = m.M
	if azI < 0 {
		goto y
	}
	pe = *(*int32)(unsafe.Add(a, uint32(b)+40))
	HY = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < HY {
		goto dG
	}
	HZ = HY + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = HZ
	if HZ != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	pf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H0 = *(*int32)(unsafe.Add(a, uint32(pf)))
	if 1073741823 < H0 {
		goto dH
	}
	H1 = H0 + -1
	*(*int32)(unsafe.Add(a, uint32(pf))) = H1
	if H1 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, pf)
	a = m.M
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	pg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H2 = *(*int32)(unsafe.Add(a, uint32(pg)))
	if 1073741823 < H2 {
		goto dI
	}
	H3 = H2 + -1
	*(*int32)(unsafe.Add(a, uint32(pg))) = H3
	if H3 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, pg)
	a = m.M
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	H4 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < H4 {
		goto dJ
	}
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = H5
	if H5 != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
dJ:
	azJ = m.G1
	azK = *(*int32)(unsafe.Add(a, uint32(azJ)+uint32(_consts[31])))
	eY = Fn5548(m, azK)
	a = m.M
	if eY == 0 {
		gv = 0
		c = gv
		h = 116
		d = gv
		e = gv
		f = gv
		g = gv
		i = bX
		goto a
	}
	azL = m.G1
	azM = *(*int32)(unsafe.Add(a, uint32(azL)+uint32(_consts[126])))
	H6 = Fn5549(m, eY, azM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H6
	if H6 == 0 {
		iE = 0
		c = iE
		h = 116
		d = iE
		e = eY
		f = iE
		g = iE
		i = bX
		goto a
	}
	H7 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < H7 {
		goto dK
	}
	H8 = H7 + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = H8
	if H8 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
dK:
	H9 = m.G1
	azN = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[1])))
	azO = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[127])))
	azP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	azQ = m.Env.PyDict_SetItem(m, azN, azO, azP)
	a = m.M
	if !(0 <= azQ) {
		gw = 0
		c = gw
		h = 116
		d = gw
		e = gw
		f = gw
		g = gw
		i = bX
		goto a
	}
	ph = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ia = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < Ia {
		goto dL
	}
	Ib = Ia + -1
	*(*int32)(unsafe.Add(a, uint32(ph))) = Ib
	if Ib != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, ph)
	a = m.M
dL:
	Ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ic
	azR = m.G1
	azS = *(*int32)(unsafe.Add(a, uint32(azR)+uint32(_consts[80])))
	pi = Fn5548(m, azS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pi
	if pi == Ic {
		amD = bX
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pi
	j = 1
	bk = m.Env.PyTuple_FromArray(m, b+64, j)
	a = m.M
	if bk == 0 {
		amD = j
		goto dM
	}
	pj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Id = *(*int32)(unsafe.Add(a, uint32(pj)))
	if 1073741823 < Id {
		goto dN
	}
	Ie = Id + -1
	*(*int32)(unsafe.Add(a, uint32(pj))) = Ie
	if Ie != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, pj)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	If = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < If {
		Ig = bk
		goto m3
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = If + 1
	azT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ig = azT
m3:
	Ih = Fn5541(m, Ig)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ih
	if Ih == 0 {
		goto av
	}
	pk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ii = *(*int32)(unsafe.Add(a, uint32(pk)))
	if 1073741823 < Ii {
		goto dO
	}
	Ij = Ii + -1
	*(*int32)(unsafe.Add(a, uint32(pk))) = Ij
	if Ij != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, pk)
	a = m.M
dO:
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pl
	azU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pm = Fn5542(m, pl, azU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pm
	if pm == pl {
		goto av
	}
	Ik = m.G1
	azV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Il = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[128])))
	Im = 0
	azW = *(*int32)(unsafe.Add(a, uint32(Ik)+uint32(_consts[51])))
	pn = Fn5543(m, pm, azV, Il, Il, Im, azW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pn
	if pn == Im {
		goto av
	}
	azX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if azX == bk {
		goto m4
	}
	azY = m.G1
	azZ = m.Env.PyDict_SetItemString(m, pn, azY+79663, bk)
	a = m.M
	if azZ < 0 {
		goto av
	}
m4:
	In = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < In {
		goto dP
	}
	Io = In + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Io
	if Io != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
dP:
	k = m.Env.X_PyDict_NewPresized(m, int32(61))
	a = m.M
	if k != 0 {
		goto m5
	}
	gx = 0
	c = gx
	h = 121
	d = gx
	e = gx
	f = gx
	g = gx
	i = j
	goto a
dM:
	hk = 0
	c = hk
	h = 121
	d = hk
	e = hk
	f = hk
	g = hk
	i = amD
	goto a
aw:
	amC = 0
	c = k9
	h = 121
	d = la
	e = lb
	f = amC
	g = amC
	i = j
	goto a
av:
	amB = 0
	k9 = amB
	la = amB
	lb = bk
	goto aw
m5:
	Ip = m.G1
	az0 = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[129])))
	az1 = *(*int32)(unsafe.Add(a, uint32(Ip)+uint32(_consts[86])))
	az2 = m.Env.PyDict_SetItem(m, k, az0, az1)
	a = m.M
	if az2 < 0 {
		goto b
	}
	Iq = m.G1
	az3 = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[130])))
	az4 = *(*int32)(unsafe.Add(a, uint32(Iq)+uint32(_consts[86])))
	az5 = m.Env.PyDict_SetItem(m, k, az3, az4)
	a = m.M
	if az5 < 0 {
		goto b
	}
	Ir = m.G1
	az6 = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[131])))
	az7 = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[86])))
	az8 = m.Env.PyDict_SetItem(m, k, az6, az7)
	a = m.M
	if az8 < 0 {
		goto b
	}
	Is = m.G1
	az9 = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[132])))
	aAa = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[86])))
	aAb = m.Env.PyDict_SetItem(m, k, az9, aAa)
	a = m.M
	if aAb < 0 {
		goto b
	}
	It = m.G1
	aAc = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[133])))
	aAd = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[86])))
	aAe = m.Env.PyDict_SetItem(m, k, aAc, aAd)
	a = m.M
	if aAe < 0 {
		goto b
	}
	Iu = m.G1
	aAf = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[112])))
	aAg = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[86])))
	aAh = m.Env.PyDict_SetItem(m, k, aAf, aAg)
	a = m.M
	if aAh < 0 {
		goto b
	}
	Iv = m.G1
	aAi = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[134])))
	aAj = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[86])))
	aAk = m.Env.PyDict_SetItem(m, k, aAi, aAj)
	a = m.M
	if aAk < 0 {
		goto b
	}
	Iw = m.G1
	aAl = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[135])))
	aAm = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[136])))
	aAn = m.Env.PyDict_SetItem(m, k, aAl, aAm)
	a = m.M
	if aAn < 0 {
		goto b
	}
	Ix = m.G1
	aAo = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[137])))
	aAp = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[86])))
	aAq = m.Env.PyDict_SetItem(m, k, aAo, aAp)
	a = m.M
	if aAq < 0 {
		goto b
	}
	Iy = m.G1
	aAr = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[138])))
	aAs = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[139])))
	aAt = m.Env.PyDict_SetItem(m, k, aAr, aAs)
	a = m.M
	if aAt < 0 {
		goto b
	}
	Iz = m.G1
	aAu = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[140])))
	aAv = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[139])))
	aAw = m.Env.PyDict_SetItem(m, k, aAu, aAv)
	a = m.M
	if aAw < 0 {
		goto b
	}
	IA = m.G1
	aAx = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[141])))
	aAy = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[139])))
	aAz = m.Env.PyDict_SetItem(m, k, aAx, aAy)
	a = m.M
	if aAz < 0 {
		goto b
	}
	IB = m.G1
	aAA = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[142])))
	aAB = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[143])))
	aAC = m.Env.PyDict_SetItem(m, k, aAA, aAB)
	a = m.M
	if aAC < 0 {
		goto b
	}
	IC = m.G1
	aAD = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[144])))
	aAE = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[143])))
	aAF = m.Env.PyDict_SetItem(m, k, aAD, aAE)
	a = m.M
	if aAF < 0 {
		goto b
	}
	ID = m.G1
	aAG = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[145])))
	aAH = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[143])))
	aAI = m.Env.PyDict_SetItem(m, k, aAG, aAH)
	a = m.M
	if aAI < 0 {
		goto b
	}
	IE = m.G1
	aAJ = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[146])))
	aAK = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[143])))
	aAL = m.Env.PyDict_SetItem(m, k, aAJ, aAK)
	a = m.M
	if aAL < 0 {
		goto b
	}
	IF = m.G1
	aAM = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[147])))
	aAN = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[136])))
	aAO = m.Env.PyDict_SetItem(m, k, aAM, aAN)
	a = m.M
	if aAO < 0 {
		goto b
	}
	IG = m.G1
	aAP = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[148])))
	aAQ = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[139])))
	aAR = m.Env.PyDict_SetItem(m, k, aAP, aAQ)
	a = m.M
	if aAR < 0 {
		goto b
	}
	IH = m.G1
	aAS = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[149])))
	aAT = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[143])))
	aAU = m.Env.PyDict_SetItem(m, k, aAS, aAT)
	a = m.M
	if aAU < 0 {
		goto b
	}
	II = m.G1
	aAV = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[150])))
	aAW = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[143])))
	aAX = m.Env.PyDict_SetItem(m, k, aAV, aAW)
	a = m.M
	if aAX < 0 {
		goto b
	}
	IJ = m.G1
	aAY = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[151])))
	aAZ = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[136])))
	aA0 = m.Env.PyDict_SetItem(m, k, aAY, aAZ)
	a = m.M
	if aA0 < 0 {
		goto b
	}
	IK = m.G1
	aA1 = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[152])))
	aA2 = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[136])))
	aA3 = m.Env.PyDict_SetItem(m, k, aA1, aA2)
	a = m.M
	if aA3 < 0 {
		goto b
	}
	IL = m.G1
	aA4 = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[153])))
	aA5 = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[143])))
	aA6 = m.Env.PyDict_SetItem(m, k, aA4, aA5)
	a = m.M
	if aA6 < 0 {
		goto b
	}
	IM = m.G1
	aA7 = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[154])))
	aA8 = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[143])))
	aA9 = m.Env.PyDict_SetItem(m, k, aA7, aA8)
	a = m.M
	if aA9 < 0 {
		goto b
	}
	IN = m.G1
	aBa = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[155])))
	aBb = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[143])))
	aBc = m.Env.PyDict_SetItem(m, k, aBa, aBb)
	a = m.M
	if aBc < 0 {
		goto b
	}
	IO = m.G1
	aBd = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[156])))
	aBe = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[143])))
	aBf = m.Env.PyDict_SetItem(m, k, aBd, aBe)
	a = m.M
	if aBf < 0 {
		goto b
	}
	IP = m.G1
	aBg = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[157])))
	aBh = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[158])))
	aBi = m.Env.PyDict_SetItem(m, k, aBg, aBh)
	a = m.M
	if aBi < 0 {
		goto b
	}
	IQ = m.G1
	aBj = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[29])))
	aBk = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[159])))
	aBl = m.Env.PyDict_SetItem(m, k, aBj, aBk)
	a = m.M
	if aBl < 0 {
		goto b
	}
	IR = m.G1
	aBm = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[160])))
	aBn = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[161])))
	aBo = m.Env.PyDict_SetItem(m, k, aBm, aBn)
	a = m.M
	if aBo < 0 {
		goto b
	}
	IS = m.G1
	aBp = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[162])))
	aBq = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[163])))
	aBr = m.Env.PyDict_SetItem(m, k, aBp, aBq)
	a = m.M
	if aBr < 0 {
		goto b
	}
	IT = m.G1
	aBs = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[164])))
	aBt = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[163])))
	aBu = m.Env.PyDict_SetItem(m, k, aBs, aBt)
	a = m.M
	if aBu < 0 {
		goto b
	}
	IU = m.G1
	aBv = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[165])))
	aBw = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[163])))
	aBx = m.Env.PyDict_SetItem(m, k, aBv, aBw)
	a = m.M
	if aBx < 0 {
		goto b
	}
	IV = m.G1
	aBy = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[166])))
	aBz = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[163])))
	aBA = m.Env.PyDict_SetItem(m, k, aBy, aBz)
	a = m.M
	if aBA < 0 {
		goto b
	}
	IW = m.G1
	aBB = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[167])))
	aBC = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[163])))
	aBD = m.Env.PyDict_SetItem(m, k, aBB, aBC)
	a = m.M
	if aBD < 0 {
		goto b
	}
	IX = m.G1
	aBE = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[168])))
	aBF = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[169])))
	aBG = m.Env.PyDict_SetItem(m, k, aBE, aBF)
	a = m.M
	if aBG < 0 {
		goto b
	}
	IY = m.G1
	aBH = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[170])))
	aBI = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[169])))
	aBJ = m.Env.PyDict_SetItem(m, k, aBH, aBI)
	a = m.M
	if aBJ < 0 {
		goto b
	}
	IZ = m.G1
	aBK = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[171])))
	aBL = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[86])))
	aBM = m.Env.PyDict_SetItem(m, k, aBK, aBL)
	a = m.M
	if aBM < 0 {
		goto b
	}
	I0 = m.G1
	aBN = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[172])))
	aBO = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[169])))
	aBP = m.Env.PyDict_SetItem(m, k, aBN, aBO)
	a = m.M
	if aBP < 0 {
		goto b
	}
	I1 = m.G1
	aBQ = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[173])))
	aBR = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[169])))
	aBS = m.Env.PyDict_SetItem(m, k, aBQ, aBR)
	a = m.M
	if aBS < 0 {
		goto b
	}
	I2 = m.G1
	aBT = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[174])))
	aBU = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[123])))
	aBV = m.Env.PyDict_SetItem(m, k, aBT, aBU)
	a = m.M
	if aBV < 0 {
		goto b
	}
	I3 = m.G1
	aBW = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[175])))
	aBX = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[169])))
	aBY = m.Env.PyDict_SetItem(m, k, aBW, aBX)
	a = m.M
	if aBY < 0 {
		goto b
	}
	I4 = m.G1
	aBZ = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[176])))
	aB0 = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[169])))
	aB1 = m.Env.PyDict_SetItem(m, k, aBZ, aB0)
	a = m.M
	if aB1 < 0 {
		goto b
	}
	I5 = m.G1
	aB2 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[177])))
	aB3 = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[169])))
	aB4 = m.Env.PyDict_SetItem(m, k, aB2, aB3)
	a = m.M
	if aB4 < 0 {
		goto b
	}
	I6 = m.G1
	aB5 = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[178])))
	aB6 = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[169])))
	aB7 = m.Env.PyDict_SetItem(m, k, aB5, aB6)
	a = m.M
	if aB7 < 0 {
		goto b
	}
	I7 = m.G1
	aB8 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[179])))
	aB9 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[180])))
	aCa = m.Env.PyDict_SetItem(m, k, aB8, aB9)
	a = m.M
	if aCa < 0 {
		goto b
	}
	I8 = m.G1
	aCb = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[181])))
	aCc = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[182])))
	aCd = m.Env.PyDict_SetItem(m, k, aCb, aCc)
	a = m.M
	if aCd < 0 {
		goto b
	}
	I9 = m.G1
	aCe = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[183])))
	aCf = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[86])))
	aCg = m.Env.PyDict_SetItem(m, k, aCe, aCf)
	a = m.M
	if aCg < 0 {
		goto b
	}
	Ja = m.G1
	aCh = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[184])))
	aCi = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[86])))
	aCj = m.Env.PyDict_SetItem(m, k, aCh, aCi)
	a = m.M
	if aCj < 0 {
		goto b
	}
	Jb = m.G1
	aCk = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[185])))
	aCl = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[86])))
	aCm = m.Env.PyDict_SetItem(m, k, aCk, aCl)
	a = m.M
	if aCm < 0 {
		goto b
	}
	Jc = m.G1
	aCn = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[186])))
	aCo = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[143])))
	aCp = m.Env.PyDict_SetItem(m, k, aCn, aCo)
	a = m.M
	if aCp < 0 {
		goto b
	}
	Jd = m.G1
	aCq = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[95])))
	aCr = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[86])))
	aCs = m.Env.PyDict_SetItem(m, k, aCq, aCr)
	a = m.M
	if aCs < 0 {
		goto b
	}
	Je = m.G1
	aCt = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[97])))
	aCu = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[86])))
	aCv = m.Env.PyDict_SetItem(m, k, aCt, aCu)
	a = m.M
	if aCv < 0 {
		goto b
	}
	Jf = m.G1
	aCw = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[106])))
	aCx = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[161])))
	aCy = m.Env.PyDict_SetItem(m, k, aCw, aCx)
	a = m.M
	if aCy < 0 {
		goto b
	}
	Jg = m.G1
	aCz = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[47])))
	aCA = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[123])))
	aCB = m.Env.PyDict_SetItem(m, k, aCz, aCA)
	a = m.M
	if aCB < 0 {
		goto b
	}
	Jh = m.G1
	aCC = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[187])))
	aCD = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[123])))
	aCE = m.Env.PyDict_SetItem(m, k, aCC, aCD)
	a = m.M
	if aCE < 0 {
		goto b
	}
	Ji = m.G1
	aCF = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[188])))
	aCG = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[123])))
	aCH = m.Env.PyDict_SetItem(m, k, aCF, aCG)
	a = m.M
	if aCH < 0 {
		goto b
	}
	Jj = m.G1
	aCI = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[189])))
	aCJ = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[159])))
	aCK = m.Env.PyDict_SetItem(m, k, aCI, aCJ)
	a = m.M
	if aCK < 0 {
		goto b
	}
	Jk = m.G1
	aCL = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[190])))
	aCM = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[191])))
	aCN = m.Env.PyDict_SetItem(m, k, aCL, aCM)
	a = m.M
	if aCN < 0 {
		goto b
	}
	Jl = m.G1
	aCO = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[192])))
	aCP = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[193])))
	aCQ = m.Env.PyDict_SetItem(m, k, aCO, aCP)
	a = m.M
	if aCQ < 0 {
		goto b
	}
	Jm = m.G1
	aCR = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[194])))
	aCS = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[195])))
	aCT = m.Env.PyDict_SetItem(m, k, aCR, aCS)
	a = m.M
	if aCT < 0 {
		goto b
	}
	Jn = m.G1
	aCU = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[196])))
	aCV = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[197])))
	aCW = m.Env.PyDict_SetItem(m, k, aCU, aCV)
	a = m.M
	if aCW < 0 {
		goto b
	}
	po = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aCX = *(*int32)(unsafe.Add(a, uint32(po)+4))
	aCY = m.G23
	aCZ = m.G1
	Jo = *(*int32)(unsafe.Add(a, uint32(aCZ)+uint32(_consts[91])))
	if aCX != aCY {
		goto m6
	}
	aC0 = m.Env.PyDict_SetItem(m, po, Jo, k)
	a = m.M
	Jp = aC0
m7:
	if Jp < 0 {
		goto b
	}
	Jq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Jq {
		goto dQ
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Jr
	if Jr != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
dQ:
	iF = 124
	aC2 = m.G1
	aC3 = *(*int32)(unsafe.Add(a, uint32(aC2)+uint32(_consts[41])))
	eZ = Fn5548(m, aC3)
	a = m.M
	if eZ == 0 {
		bc = iF
		bd = j
		goto m
	}
	aC4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC4
	pp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pp
	Js = m.G1
	aC5 = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC5
	cZ = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[199])))
	if cZ != 0 {
		goto m8
	}
	n = eZ
	o = iF
	p = pp
	q = 0
	r = j
	goto d
b:
	amA = 0
	k9 = amA
	la = amA
	lb = k
	goto aw
m6:
	aC1 = m.Env.PyObject_SetItem(m, po, Jo, k)
	a = m.M
	Jp = aC1
	goto m7
m8:
	Jt = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < Jt {
		goto m9
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = Jt + 1
m9:
	c0 = m.Env.PyObject_Vectorcall(m, eZ, b+68, int32(-2147483648), cZ)
	a = m.M
	Ju = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < Ju {
		goto dR
	}
	Jv = Ju + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = Jv
	if Jv != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dR:
	Jw = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < Jw {
		goto dS
	}
	Jx = Jw + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = Jx
	if Jx != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
dS:
	if c0 == 0 {
		ah = iF
		ai = pp
		aj = j
		goto i
	}
	pq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aC6 = *(*int32)(unsafe.Add(a, uint32(pq)+4))
	aC7 = m.G23
	aC8 = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(aC8)+uint32(_consts[129])))
	if aC6 != aC7 {
		goto na
	}
	aC9 = m.Env.PyDict_SetItem(m, pq, Jy, c0)
	a = m.M
	Jz = aC9
nb:
	if 0 <= Jz {
		goto nc
	}
	JA = 0
	s = JA
	t = iF
	u = JA
	v = c0
	w = j
	goto c
na:
	aDa = m.Env.PyObject_SetItem(m, pq, Jy, c0)
	a = m.M
	Jz = aDa
	goto nb
nc:
	JB = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < JB {
		goto dT
	}
	JC = JB + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = JC
	if JC != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
dT:
	iG = 125
	aDb = m.G1
	aDc = *(*int32)(unsafe.Add(a, uint32(aDb)+uint32(_consts[41])))
	e0 = Fn5548(m, aDc)
	a = m.M
	if e0 == 0 {
		bc = iG
		bd = j
		goto m
	}
	aDd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aDd
	pr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pr
	JD = m.G1
	aDe = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aDe
	c1 = *(*int32)(unsafe.Add(a, uint32(JD)+uint32(_consts[199])))
	if c1 == 0 {
		n = pr
		o = iG
		p = e0
		q = 0
		r = j
		goto d
	}
	JE = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < JE {
		goto nd
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = JE + 1
nd:
	c2 = m.Env.PyObject_Vectorcall(m, e0, b+68, int32(-2147483648), c1)
	a = m.M
	JF = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < JF {
		goto dU
	}
	JG = JF + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = JG
	if JG != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
dU:
	JH = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < JH {
		goto dV
	}
	JI = JH + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = JI
	if JI != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
dV:
	if c2 == 0 {
		JJ = 0
		n = pr
		o = iG
		p = JJ
		q = JJ
		r = j
		goto d
	}
	ps = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aDf = *(*int32)(unsafe.Add(a, uint32(ps)+4))
	aDg = m.G23
	aDh = m.G1
	JK = *(*int32)(unsafe.Add(a, uint32(aDh)+uint32(_consts[130])))
	if aDf != aDg {
		goto ne
	}
	aDi = m.Env.PyDict_SetItem(m, ps, JK, c2)
	a = m.M
	JL = aDi
nf:
	if 0 <= JL {
		goto ng
	}
	JM = 0
	s = JM
	t = iG
	u = JM
	v = c2
	w = j
	goto c
ne:
	aDj = m.Env.PyObject_SetItem(m, ps, JK, c2)
	a = m.M
	JL = aDj
	goto nf
ng:
	JN = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < JN {
		goto dW
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = JO
	if JO != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
dW:
	iH = 126
	aDk = m.G1
	aDl = *(*int32)(unsafe.Add(a, uint32(aDk)+uint32(_consts[41])))
	e1 = Fn5548(m, aDl)
	a = m.M
	if e1 == 0 {
		bc = iH
		bd = j
		goto m
	}
	aDm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aDm
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iI
	JP = m.G1
	aDn = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aDn
	c3 = *(*int32)(unsafe.Add(a, uint32(JP)+uint32(_consts[199])))
	if c3 == iI {
		cH = iI
		cI = iH
		cJ = e1
		goto F
	}
	JQ = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < JQ {
		goto nh
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = JQ + 1
nh:
	c4 = m.Env.PyObject_Vectorcall(m, e1, b+68, int32(-2147483648), c3)
	a = m.M
	JR = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < JR {
		goto dX
	}
	JS = JR + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = JS
	if JS != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
dX:
	JT = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < JT {
		goto dY
	}
	JU = JT + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = JU
	if JU != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
dY:
	if c4 == 0 {
		eL = iI
		eM = iH
		goto K
	}
	pt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aDo = *(*int32)(unsafe.Add(a, uint32(pt)+4))
	aDp = m.G23
	aDq = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(aDq)+uint32(_consts[131])))
	if aDo != aDp {
		goto ni
	}
	aDr = m.Env.PyDict_SetItem(m, pt, JV, c4)
	a = m.M
	JW = aDr
nj:
	if 0 <= JW {
		goto nk
	}
	JX = 0
	s = JX
	t = iH
	u = JX
	v = c4
	w = j
	goto c
ai:
	amz = 0
	c = hf
	h = hg
	d = hh
	e = amz
	f = hi
	g = amz
	i = hj
	goto a
F:
	hf = cH
	hg = cI
	hh = 0
	hi = cJ
	hj = j
	goto ai
K:
	cH = eL
	cI = eM
	cJ = 0
	goto F
ni:
	aDs = m.Env.PyObject_SetItem(m, pt, JV, c4)
	a = m.M
	JW = aDs
	goto nj
nk:
	JY = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < JY {
		goto dZ
	}
	JZ = JY + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = JZ
	if JZ != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
dZ:
	iJ = 127
	aDt = m.G1
	aDu = *(*int32)(unsafe.Add(a, uint32(aDt)+uint32(_consts[41])))
	e2 = Fn5548(m, aDu)
	a = m.M
	if e2 == 0 {
		bc = iJ
		bd = j
		goto m
	}
	aDv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aDv
	pu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pu
	J0 = m.G1
	aDw = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aDw
	c5 = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[199])))
	if c5 == 0 {
		n = e2
		o = iJ
		p = pu
		q = 0
		r = j
		goto d
	}
	J1 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < J1 {
		goto nl
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = J1 + 1
nl:
	c6 = m.Env.PyObject_Vectorcall(m, e2, b+68, int32(-2147483648), c5)
	a = m.M
	J2 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < J2 {
		goto d0
	}
	J3 = J2 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = J3
	if J3 != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
d0:
	J4 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < J4 {
		goto d1
	}
	J5 = J4 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = J5
	if J5 != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
d1:
	if c6 == 0 {
		ah = iJ
		ai = pu
		aj = j
		goto i
	}
	pv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aDx = *(*int32)(unsafe.Add(a, uint32(pv)+4))
	aDy = m.G23
	aDz = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(aDz)+uint32(_consts[132])))
	if aDx != aDy {
		goto nm
	}
	aDA = m.Env.PyDict_SetItem(m, pv, J6, c6)
	a = m.M
	J7 = aDA
nn:
	if 0 <= J7 {
		goto no
	}
	J8 = 0
	s = J8
	t = iJ
	u = J8
	v = c6
	w = j
	goto c
nm:
	aDB = m.Env.PyObject_SetItem(m, pv, J6, c6)
	a = m.M
	J7 = aDB
	goto nn
no:
	J9 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < J9 {
		goto d2
	}
	Ka = J9 + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = Ka
	if Ka != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
d2:
	iK = 128
	aDC = m.G1
	aDD = *(*int32)(unsafe.Add(a, uint32(aDC)+uint32(_consts[41])))
	e3 = Fn5548(m, aDD)
	a = m.M
	if e3 == 0 {
		bc = iK
		bd = j
		goto m
	}
	aDE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aDE
	pw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pw
	Kb = m.G1
	aDF = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aDF
	c7 = *(*int32)(unsafe.Add(a, uint32(Kb)+uint32(_consts[199])))
	if c7 == 0 {
		n = pw
		o = iK
		p = e3
		q = 0
		r = j
		goto d
	}
	Kc = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Kc {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = Kc + 1
np:
	c8 = m.Env.PyObject_Vectorcall(m, e3, b+68, int32(-2147483648), c7)
	a = m.M
	Kd = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Kd {
		goto d3
	}
	Ke = Kd + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = Ke
	if Ke != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
d3:
	Kf = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < Kf {
		goto d4
	}
	Kg = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = Kg
	if Kg != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
d4:
	if c8 == 0 {
		Kh = 0
		n = pw
		o = iK
		p = Kh
		q = Kh
		r = j
		goto d
	}
	px = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aDG = *(*int32)(unsafe.Add(a, uint32(px)+4))
	aDH = m.G23
	aDI = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(aDI)+uint32(_consts[133])))
	if aDG != aDH {
		goto nq
	}
	aDJ = m.Env.PyDict_SetItem(m, px, Ki, c8)
	a = m.M
	Kj = aDJ
nr:
	if 0 <= Kj {
		goto ns
	}
	Kk = 0
	s = Kk
	t = iK
	u = Kk
	v = c8
	w = j
	goto c
nq:
	aDK = m.Env.PyObject_SetItem(m, px, Ki, c8)
	a = m.M
	Kj = aDK
	goto nr
ns:
	Kl = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < Kl {
		goto d5
	}
	Km = Kl + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = Km
	if Km != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
d5:
	iL = 129
	aDL = m.G1
	aDM = *(*int32)(unsafe.Add(a, uint32(aDL)+uint32(_consts[41])))
	e4 = Fn5548(m, aDM)
	a = m.M
	if e4 == 0 {
		bc = iL
		bd = j
		goto m
	}
	aDN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aDN
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iM
	Kn = m.G1
	aDO = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aDO
	c9 = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[199])))
	if c9 == iM {
		cH = iM
		cI = iL
		cJ = e4
		goto F
	}
	Ko = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < Ko {
		goto nt
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = Ko + 1
nt:
	da = m.Env.PyObject_Vectorcall(m, e4, b+68, int32(-2147483648), c9)
	a = m.M
	Kp = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < Kp {
		goto d6
	}
	Kq = Kp + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = Kq
	if Kq != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
d6:
	Kr = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < Kr {
		goto d7
	}
	Ks = Kr + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = Ks
	if Ks != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
d7:
	if da == 0 {
		eL = iM
		eM = iL
		goto K
	}
	py = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aDP = *(*int32)(unsafe.Add(a, uint32(py)+4))
	aDQ = m.G23
	aDR = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(aDR)+uint32(_consts[112])))
	if aDP != aDQ {
		goto nu
	}
	aDS = m.Env.PyDict_SetItem(m, py, Kt, da)
	a = m.M
	Ku = aDS
nv:
	if 0 <= Ku {
		goto nw
	}
	Kv = 0
	s = Kv
	t = iL
	u = Kv
	v = da
	w = j
	goto c
nu:
	aDT = m.Env.PyObject_SetItem(m, py, Kt, da)
	a = m.M
	Ku = aDT
	goto nv
nw:
	Kw = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < Kw {
		goto d8
	}
	Kx = Kw + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = Kx
	if Kx != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
d8:
	iN = 130
	aDU = m.G1
	aDV = *(*int32)(unsafe.Add(a, uint32(aDU)+uint32(_consts[41])))
	e5 = Fn5548(m, aDV)
	a = m.M
	if e5 == 0 {
		bc = iN
		bd = j
		goto m
	}
	aDW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aDW
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pz
	Ky = m.G1
	aDX = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aDX
	db = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[199])))
	if db == 0 {
		n = e5
		o = iN
		p = pz
		q = 0
		r = j
		goto d
	}
	Kz = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < Kz {
		goto nx
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = Kz + 1
nx:
	dc = m.Env.PyObject_Vectorcall(m, e5, b+68, int32(-2147483648), db)
	a = m.M
	KA = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < KA {
		goto d9
	}
	KB = KA + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = KB
	if KB != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
d9:
	KC = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < KC {
		goto ea
	}
	KD = KC + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = KD
	if KD != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
ea:
	if dc == 0 {
		ah = iN
		ai = pz
		aj = j
		goto i
	}
	pA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aDY = *(*int32)(unsafe.Add(a, uint32(pA)+4))
	aDZ = m.G23
	aD0 = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(aD0)+uint32(_consts[134])))
	if aDY != aDZ {
		goto ny
	}
	aD1 = m.Env.PyDict_SetItem(m, pA, KE, dc)
	a = m.M
	KF = aD1
nz:
	if 0 <= KF {
		goto nA
	}
	KG = 0
	s = KG
	t = iN
	u = KG
	v = dc
	w = j
	goto c
ny:
	aD2 = m.Env.PyObject_SetItem(m, pA, KE, dc)
	a = m.M
	KF = aD2
	goto nz
nA:
	KH = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < KH {
		goto eb
	}
	KI = KH + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = KI
	if KI != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
eb:
	iO = 131
	aD3 = m.G1
	aD4 = *(*int32)(unsafe.Add(a, uint32(aD3)+uint32(_consts[41])))
	e6 = Fn5548(m, aD4)
	a = m.M
	if e6 == 0 {
		bc = iO
		bd = j
		goto m
	}
	aD5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD5
	pB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pB
	KJ = m.G1
	aD6 = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD6
	dd = *(*int32)(unsafe.Add(a, uint32(KJ)+uint32(_consts[199])))
	if dd == 0 {
		n = pB
		o = iO
		p = e6
		q = 0
		r = j
		goto d
	}
	KK = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < KK {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = KK + 1
nB:
	de = m.Env.PyObject_Vectorcall(m, e6, b+68, int32(-2147483648), dd)
	a = m.M
	KL = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < KL {
		goto ec
	}
	KM = KL + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = KM
	if KM != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ec:
	KN = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < KN {
		goto ed
	}
	KO = KN + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = KO
	if KO != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
ed:
	if de == 0 {
		KP = 0
		n = pB
		o = iO
		p = KP
		q = KP
		r = j
		goto d
	}
	pC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aD7 = *(*int32)(unsafe.Add(a, uint32(pC)+4))
	aD8 = m.G23
	aD9 = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(aD9)+uint32(_consts[135])))
	if aD7 != aD8 {
		goto nC
	}
	aEa = m.Env.PyDict_SetItem(m, pC, KQ, de)
	a = m.M
	KR = aEa
nD:
	if 0 <= KR {
		goto nE
	}
	KS = 0
	s = KS
	t = iO
	u = KS
	v = de
	w = j
	goto c
nC:
	aEb = m.Env.PyObject_SetItem(m, pC, KQ, de)
	a = m.M
	KR = aEb
	goto nD
nE:
	KT = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < KT {
		goto ee
	}
	KU = KT + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = KU
	if KU != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ee:
	iP = 132
	aEc = m.G1
	aEd = *(*int32)(unsafe.Add(a, uint32(aEc)+uint32(_consts[41])))
	e7 = Fn5548(m, aEd)
	a = m.M
	if e7 == 0 {
		bc = iP
		bd = j
		goto m
	}
	aEe = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aEe
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iQ
	KV = m.G1
	aEf = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aEf
	df = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[199])))
	if df == iQ {
		cH = iQ
		cI = iP
		cJ = e7
		goto F
	}
	KW = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < KW {
		goto nF
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = KW + 1
nF:
	dg = m.Env.PyObject_Vectorcall(m, e7, b+68, int32(-2147483648), df)
	a = m.M
	KX = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < KX {
		goto ef
	}
	KY = KX + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = KY
	if KY != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
ef:
	KZ = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < KZ {
		goto eg
	}
	K0 = KZ + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = K0
	if K0 != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
eg:
	if dg == 0 {
		eL = iQ
		eM = iP
		goto K
	}
	pD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aEg = *(*int32)(unsafe.Add(a, uint32(pD)+4))
	aEh = m.G23
	aEi = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(aEi)+uint32(_consts[137])))
	if aEg != aEh {
		goto nG
	}
	aEj = m.Env.PyDict_SetItem(m, pD, K1, dg)
	a = m.M
	K2 = aEj
nH:
	if 0 <= K2 {
		goto nI
	}
	K3 = 0
	s = K3
	t = iP
	u = K3
	v = dg
	w = j
	goto c
nG:
	aEk = m.Env.PyObject_SetItem(m, pD, K1, dg)
	a = m.M
	K2 = aEk
	goto nH
nI:
	K4 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < K4 {
		goto eh
	}
	K5 = K4 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = K5
	if K5 != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
eh:
	pE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aEl = *(*int32)(unsafe.Add(a, uint32(pE)+4))
	aEm = m.G23
	aEn = m.G1
	K6 = *(*int32)(unsafe.Add(a, uint32(aEn)+uint32(_consts[138])))
	if aEl != aEm {
		goto nJ
	}
	aEo = m.G5
	aEp = m.Env.PyDict_SetItem(m, pE, K6, aEo)
	a = m.M
	K7 = aEp
nK:
	K8 = 0
	if K8 <= K7 {
		goto nL
	}
	ah = 135
	ai = K8
	aj = j
	goto i
nJ:
	aEq = m.G5
	aEr = m.Env.PyObject_SetItem(m, pE, K6, aEq)
	a = m.M
	K7 = aEr
	goto nK
nL:
	pF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aEs = *(*int32)(unsafe.Add(a, uint32(pF)+4))
	aEt = m.G23
	aEu = m.G1
	K9 = *(*int32)(unsafe.Add(a, uint32(aEu)+uint32(_consts[140])))
	if aEs != aEt {
		goto nM
	}
	aEv = m.G5
	aEw = m.Env.PyDict_SetItem(m, pF, K9, aEv)
	a = m.M
	La = aEw
nN:
	Lb = 0
	if Lb <= La {
		goto nO
	}
	ah = 136
	ai = Lb
	aj = j
	goto i
nM:
	aEx = m.G5
	aEy = m.Env.PyObject_SetItem(m, pF, K9, aEx)
	a = m.M
	La = aEy
	goto nN
nO:
	pG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aEz = *(*int32)(unsafe.Add(a, uint32(pG)+4))
	aEA = m.G23
	aEB = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(aEB)+uint32(_consts[141])))
	if aEz != aEA {
		goto nP
	}
	aEC = m.G5
	aED = m.Env.PyDict_SetItem(m, pG, Lc, aEC)
	a = m.M
	Ld = aED
nQ:
	pH = 0
	if pH <= Ld {
		goto nR
	}
	ah = 137
	ai = pH
	aj = j
	goto i
nP:
	aEE = m.G5
	aEF = m.Env.PyObject_SetItem(m, pG, Lc, aEE)
	a = m.M
	Ld = aEF
	goto nQ
nR:
	iR = 138
	aEG = m.G1
	aEH = *(*int32)(unsafe.Add(a, uint32(aEG)+uint32(_consts[41])))
	e8 = Fn5548(m, aEH)
	a = m.M
	if e8 == 0 {
		amw = iR
		amx = pH
		goto ei
	}
	aEI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aEI
	pI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pI
	Le = m.G1
	aEJ = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aEJ
	dh = *(*int32)(unsafe.Add(a, uint32(Le)+uint32(_consts[199])))
	if dh != 0 {
		goto nS
	}
	n = e8
	o = iR
	p = pI
	q = 0
	r = j
	goto d
ei:
	amy = 0
	s = amy
	t = amw
	u = amx
	v = amy
	w = j
	goto c
nS:
	Lf = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < Lf {
		goto nT
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = Lf + 1
nT:
	di = m.Env.PyObject_Vectorcall(m, e8, b+68, int32(-2147483648), dh)
	a = m.M
	Lg = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < Lg {
		goto ej
	}
	Lh = Lg + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = Lh
	if Lh != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
ej:
	Li = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < Li {
		goto ek
	}
	Lj = Li + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = Lj
	if Lj != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
ek:
	if di == 0 {
		ah = iR
		ai = pI
		aj = j
		goto i
	}
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aEK = *(*int32)(unsafe.Add(a, uint32(pJ)+4))
	aEL = m.G23
	aEM = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(aEM)+uint32(_consts[142])))
	if aEK != aEL {
		goto nU
	}
	aEN = m.Env.PyDict_SetItem(m, pJ, Lk, di)
	a = m.M
	Ll = aEN
nV:
	if 0 <= Ll {
		goto nW
	}
	Lm = 0
	s = Lm
	t = iR
	u = Lm
	v = di
	w = j
	goto c
nU:
	aEO = m.Env.PyObject_SetItem(m, pJ, Lk, di)
	a = m.M
	Ll = aEO
	goto nV
nW:
	Ln = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < Ln {
		goto el
	}
	Lo = Ln + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = Lo
	if Lo != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
el:
	iS = 139
	aEP = m.G1
	aEQ = *(*int32)(unsafe.Add(a, uint32(aEP)+uint32(_consts[41])))
	e9 = Fn5548(m, aEQ)
	a = m.M
	if e9 == 0 {
		bc = iS
		bd = j
		goto m
	}
	aER = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aER
	pK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pK
	Lp = m.G1
	aES = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aES
	dj = *(*int32)(unsafe.Add(a, uint32(Lp)+uint32(_consts[199])))
	if dj == 0 {
		n = pK
		o = iS
		p = e9
		q = 0
		r = j
		goto d
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < Lq {
		goto nX
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = Lq + 1
nX:
	dk = m.Env.PyObject_Vectorcall(m, e9, b+68, int32(-2147483648), dj)
	a = m.M
	Lr = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < Lr {
		goto em
	}
	Ls = Lr + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = Ls
	if Ls != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
em:
	Lt = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < Lt {
		goto en
	}
	Lu = Lt + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = Lu
	if Lu != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
en:
	if dk == 0 {
		Lv = 0
		n = pK
		o = iS
		p = Lv
		q = Lv
		r = j
		goto d
	}
	pL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aET = *(*int32)(unsafe.Add(a, uint32(pL)+4))
	aEU = m.G23
	aEV = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(aEV)+uint32(_consts[144])))
	if aET != aEU {
		goto nY
	}
	aEW = m.Env.PyDict_SetItem(m, pL, Lw, dk)
	a = m.M
	Lx = aEW
nZ:
	if 0 <= Lx {
		goto n0
	}
	Ly = 0
	s = Ly
	t = iS
	u = Ly
	v = dk
	w = j
	goto c
nY:
	aEX = m.Env.PyObject_SetItem(m, pL, Lw, dk)
	a = m.M
	Lx = aEX
	goto nZ
n0:
	Lz = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < Lz {
		goto eo
	}
	LA = Lz + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = LA
	if LA != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
eo:
	pM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aEY = *(*int32)(unsafe.Add(a, uint32(pM)+4))
	aEZ = m.G23
	aE0 = m.G1
	LB = *(*int32)(unsafe.Add(a, uint32(aE0)+uint32(_consts[145])))
	if aEY != aEZ {
		goto n1
	}
	aE1 = m.G5
	aE2 = m.Env.PyDict_SetItem(m, pM, LB, aE1)
	a = m.M
	LC = aE2
n2:
	pN = 0
	if pN <= LC {
		goto n3
	}
	ah = 140
	ai = pN
	aj = j
	goto i
n1:
	aE3 = m.G5
	aE4 = m.Env.PyObject_SetItem(m, pM, LB, aE3)
	a = m.M
	LC = aE4
	goto n2
n3:
	iT = 141
	aE5 = m.G1
	aE6 = *(*int32)(unsafe.Add(a, uint32(aE5)+uint32(_consts[41])))
	fa = Fn5548(m, aE6)
	a = m.M
	if fa == 0 {
		amw = iT
		amx = pN
		goto ei
	}
	aE7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE7
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iU
	LD = m.G1
	aE8 = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aE8
	dl = *(*int32)(unsafe.Add(a, uint32(LD)+uint32(_consts[199])))
	if dl == iU {
		cH = iU
		cI = iT
		cJ = fa
		goto F
	}
	LE = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < LE {
		goto n4
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = LE + 1
n4:
	dm = m.Env.PyObject_Vectorcall(m, fa, b+68, int32(-2147483648), dl)
	a = m.M
	LF = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < LF {
		goto ep
	}
	LG = LF + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = LG
	if LG != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ep:
	LH = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < LH {
		goto eq
	}
	LI = LH + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = LI
	if LI != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
eq:
	if dm == 0 {
		eL = iU
		eM = iT
		goto K
	}
	pO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aE9 = *(*int32)(unsafe.Add(a, uint32(pO)+4))
	aFa = m.G23
	aFb = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(aFb)+uint32(_consts[146])))
	if aE9 != aFa {
		goto n5
	}
	aFc = m.Env.PyDict_SetItem(m, pO, LJ, dm)
	a = m.M
	LK = aFc
n6:
	if 0 <= LK {
		goto n7
	}
	LL = 0
	s = LL
	t = iT
	u = LL
	v = dm
	w = j
	goto c
n5:
	aFd = m.Env.PyObject_SetItem(m, pO, LJ, dm)
	a = m.M
	LK = aFd
	goto n6
n7:
	LM = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < LM {
		goto er
	}
	LN = LM + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = LN
	if LN != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
er:
	pP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFe = *(*int32)(unsafe.Add(a, uint32(pP)+4))
	aFf = m.G23
	aFg = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(aFg)+uint32(_consts[147])))
	if aFe != aFf {
		goto n8
	}
	aFh = m.G5
	aFi = m.Env.PyDict_SetItem(m, pP, LO, aFh)
	a = m.M
	LP = aFi
n9:
	LQ = 0
	if LQ <= LP {
		goto oa
	}
	z = 142
	A = LQ
e:
	amv = 0
	n = amv
	o = z
	p = amv
	q = A
	r = j
	goto d
n8:
	aFj = m.G5
	aFk = m.Env.PyObject_SetItem(m, pP, LO, aFj)
	a = m.M
	LP = aFk
	goto n9
oa:
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFl = *(*int32)(unsafe.Add(a, uint32(pQ)+4))
	aFm = m.G23
	aFn = m.G1
	LR = *(*int32)(unsafe.Add(a, uint32(aFn)+uint32(_consts[148])))
	if aFl != aFm {
		goto ob
	}
	aFo = m.G5
	aFp = m.Env.PyDict_SetItem(m, pQ, LR, aFo)
	a = m.M
	LS = aFp
oc:
	LT = 0
	if LT <= LS {
		goto od
	}
	z = 143
	A = LT
	goto e
ob:
	aFq = m.G5
	aFr = m.Env.PyObject_SetItem(m, pQ, LR, aFq)
	a = m.M
	LS = aFr
	goto oc
od:
	pR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFs = *(*int32)(unsafe.Add(a, uint32(pR)+4))
	aFt = m.G23
	aFu = m.G1
	LU = *(*int32)(unsafe.Add(a, uint32(aFu)+uint32(_consts[149])))
	if aFs != aFt {
		goto oe
	}
	aFv = m.G5
	aFw = m.Env.PyDict_SetItem(m, pR, LU, aFv)
	a = m.M
	LV = aFw
of:
	LW = 0
	if LW <= LV {
		goto og
	}
	z = 144
	A = LW
	goto e
oe:
	aFx = m.G5
	aFy = m.Env.PyObject_SetItem(m, pR, LU, aFx)
	a = m.M
	LV = aFy
	goto of
og:
	pS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFz = *(*int32)(unsafe.Add(a, uint32(pS)+4))
	aFA = m.G23
	aFB = m.G1
	LX = *(*int32)(unsafe.Add(a, uint32(aFB)+uint32(_consts[150])))
	if aFz != aFA {
		goto oh
	}
	aFC = m.G5
	aFD = m.Env.PyDict_SetItem(m, pS, LX, aFC)
	a = m.M
	LY = aFD
oi:
	LZ = 0
	if LZ <= LY {
		goto oj
	}
	z = 145
	A = LZ
	goto e
oh:
	aFE = m.G5
	aFF = m.Env.PyObject_SetItem(m, pS, LX, aFE)
	a = m.M
	LY = aFF
	goto oi
oj:
	pT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFG = *(*int32)(unsafe.Add(a, uint32(pT)+4))
	aFH = m.G23
	aFI = m.G1
	L0 = *(*int32)(unsafe.Add(a, uint32(aFI)+uint32(_consts[151])))
	if aFG != aFH {
		goto ok
	}
	aFJ = m.G5
	aFK = m.Env.PyDict_SetItem(m, pT, L0, aFJ)
	a = m.M
	L3 = aFK
ol:
	L4 = 0
	if L4 <= L3 {
		goto om
	}
	z = 146
	A = L4
	goto e
ok:
	aFL = m.G5
	aFM = m.Env.PyObject_SetItem(m, pT, L0, aFL)
	a = m.M
	L3 = aFM
	goto ol
om:
	pU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFN = *(*int32)(unsafe.Add(a, uint32(pU)+4))
	aFO = m.G23
	aFP = m.G1
	L6 = *(*int32)(unsafe.Add(a, uint32(aFP)+uint32(_consts[152])))
	if aFN != aFO {
		goto on
	}
	aFQ = m.G5
	aFR = m.Env.PyDict_SetItem(m, pU, L6, aFQ)
	a = m.M
	Ma = aFR
oo:
	Mb = 0
	if Mb <= Ma {
		goto op
	}
	z = 147
	A = Mb
	goto e
on:
	aFS = m.G5
	aFT = m.Env.PyObject_SetItem(m, pU, L6, aFS)
	a = m.M
	Ma = aFT
	goto oo
op:
	pV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFU = *(*int32)(unsafe.Add(a, uint32(pV)+4))
	aFV = m.G23
	aFW = m.G1
	Mc = *(*int32)(unsafe.Add(a, uint32(aFW)+uint32(_consts[153])))
	if aFU != aFV {
		goto oq
	}
	aFX = m.G5
	aFY = m.Env.PyDict_SetItem(m, pV, Mc, aFX)
	a = m.M
	Md = aFY
or:
	Me = 0
	if Me <= Md {
		goto os
	}
	z = 148
	A = Me
	goto e
oq:
	aFZ = m.G5
	aF0 = m.Env.PyObject_SetItem(m, pV, Mc, aFZ)
	a = m.M
	Md = aF0
	goto or
os:
	pW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aF1 = *(*int32)(unsafe.Add(a, uint32(pW)+4))
	aF2 = m.G23
	aF3 = m.G1
	Mf = *(*int32)(unsafe.Add(a, uint32(aF3)+uint32(_consts[154])))
	if aF1 != aF2 {
		goto ot
	}
	aF4 = m.G5
	aF5 = m.Env.PyDict_SetItem(m, pW, Mf, aF4)
	a = m.M
	Mg = aF5
ou:
	Mh = 0
	if Mh <= Mg {
		goto ov
	}
	z = 149
	A = Mh
	goto e
ot:
	aF6 = m.G5
	aF7 = m.Env.PyObject_SetItem(m, pW, Mf, aF6)
	a = m.M
	Mg = aF7
	goto ou
ov:
	pX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aF8 = *(*int32)(unsafe.Add(a, uint32(pX)+4))
	aF9 = m.G23
	aGa = m.G1
	Mi = *(*int32)(unsafe.Add(a, uint32(aGa)+uint32(_consts[155])))
	if aF8 != aF9 {
		goto ow
	}
	aGb = m.G5
	aGc = m.Env.PyDict_SetItem(m, pX, Mi, aGb)
	a = m.M
	Mj = aGc
ox:
	Mk = 0
	if Mk <= Mj {
		goto oy
	}
	z = 150
	A = Mk
	goto e
ow:
	aGd = m.G5
	aGe = m.Env.PyObject_SetItem(m, pX, Mi, aGd)
	a = m.M
	Mj = aGe
	goto ox
oy:
	pY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aGf = *(*int32)(unsafe.Add(a, uint32(pY)+4))
	aGg = m.G23
	aGh = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(aGh)+uint32(_consts[156])))
	if aGf != aGg {
		goto oz
	}
	aGi = m.G5
	aGj = m.Env.PyDict_SetItem(m, pY, Ml, aGi)
	a = m.M
	Mm = aGj
oA:
	Mn = 0
	if Mn <= Mm {
		goto oB
	}
	z = 151
	A = Mn
	goto e
oz:
	aGk = m.G5
	aGl = m.Env.PyObject_SetItem(m, pY, Ml, aGk)
	a = m.M
	Mm = aGl
	goto oA
oB:
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aGm = *(*int32)(unsafe.Add(a, uint32(pZ)+4))
	aGn = m.G23
	aGo = m.G1
	Mo = *(*int32)(unsafe.Add(a, uint32(aGo)+uint32(_consts[157])))
	if aGm != aGn {
		goto oC
	}
	aGp = m.G5
	aGq = m.Env.PyDict_SetItem(m, pZ, Mo, aGp)
	a = m.M
	Mp = aGq
oD:
	Mq = 0
	if Mq <= Mp {
		goto oE
	}
	z = 154
	A = Mq
	goto e
oC:
	aGr = m.G5
	aGs = m.Env.PyObject_SetItem(m, pZ, Mo, aGr)
	a = m.M
	Mp = aGs
	goto oD
oE:
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aGt = *(*int32)(unsafe.Add(a, uint32(p0)+4))
	aGu = m.G23
	aGv = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(aGv)+uint32(_consts[29])))
	if aGt != aGu {
		goto oF
	}
	aGw = m.G5
	aGx = m.Env.PyDict_SetItem(m, p0, Mr, aGw)
	a = m.M
	Ms = aGx
oG:
	Mt = 0
	if Mt <= Ms {
		goto oH
	}
	z = 155
	A = Mt
	goto e
oF:
	aGy = m.G5
	aGz = m.Env.PyObject_SetItem(m, p0, Mr, aGy)
	a = m.M
	Ms = aGz
	goto oG
oH:
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aGA = *(*int32)(unsafe.Add(a, uint32(p1)+4))
	aGB = m.G23
	aGC = m.G1
	Mu = *(*int32)(unsafe.Add(a, uint32(aGC)+uint32(_consts[160])))
	if aGA != aGB {
		goto oI
	}
	aGD = m.G5
	aGE = m.Env.PyDict_SetItem(m, p1, Mu, aGD)
	a = m.M
	Mv = aGE
oJ:
	p2 = 0
	if p2 <= Mv {
		goto oK
	}
	z = 156
	A = p2
	goto e
oI:
	aGF = m.G5
	aGG = m.Env.PyObject_SetItem(m, p1, Mu, aGF)
	a = m.M
	Mv = aGG
	goto oJ
oK:
	iV = 157
	aGH = m.G1
	aGI = *(*int32)(unsafe.Add(a, uint32(aGH)+uint32(_consts[41])))
	fb = Fn5548(m, aGI)
	a = m.M
	if fb == 0 {
		k7 = iV
		k8 = p2
		goto ax
	}
	aGJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aGJ
	p3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p3
	Mw = m.G1
	aGK = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aGK
	dn = *(*int32)(unsafe.Add(a, uint32(Mw)+uint32(_consts[210])))
	if dn != 0 {
		goto oL
	}
	n = fb
	o = iV
	p = p3
	q = 0
	r = j
	goto d
ax:
	amu = 0
	s = amu
	t = k7
	u = amu
	v = k8
	w = j
	goto c
oL:
	Mx = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < Mx {
		goto oM
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = Mx + 1
oM:
	do = m.Env.PyObject_Vectorcall(m, fb, b+68, int32(-2147483648), dn)
	a = m.M
	My = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < My {
		goto es
	}
	Mz = My + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = Mz
	if Mz != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
es:
	MA = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < MA {
		goto et
	}
	MB = MA + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = MB
	if MB != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
et:
	if do == 0 {
		ah = iV
		ai = p3
		aj = j
		goto i
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aGL = *(*int32)(unsafe.Add(a, uint32(p4)+4))
	aGM = m.G23
	aGN = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(aGN)+uint32(_consts[162])))
	if aGL != aGM {
		goto oN
	}
	aGO = m.Env.PyDict_SetItem(m, p4, MC, do)
	a = m.M
	MD = aGO
oO:
	if 0 <= MD {
		goto oP
	}
	ME = 0
	s = ME
	t = iV
	u = ME
	v = do
	w = j
	goto c
oN:
	aGP = m.Env.PyObject_SetItem(m, p4, MC, do)
	a = m.M
	MD = aGP
	goto oO
oP:
	MF = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < MF {
		goto eu
	}
	MG = MF + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = MG
	if MG != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
eu:
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aGQ = *(*int32)(unsafe.Add(a, uint32(p5)+4))
	aGR = m.G23
	aGS = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(aGS)+uint32(_consts[164])))
	if aGQ != aGR {
		goto oQ
	}
	aGT = m.G5
	aGU = m.Env.PyDict_SetItem(m, p5, MH, aGT)
	a = m.M
	MI = aGU
oR:
	MJ = 0
	if MJ <= MI {
		goto oS
	}
	z = 158
	A = MJ
	goto e
oQ:
	aGV = m.G5
	aGW = m.Env.PyObject_SetItem(m, p5, MH, aGV)
	a = m.M
	MI = aGW
	goto oR
oS:
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aGX = *(*int32)(unsafe.Add(a, uint32(p6)+4))
	aGY = m.G23
	aGZ = m.G1
	MK = *(*int32)(unsafe.Add(a, uint32(aGZ)+uint32(_consts[165])))
	if aGX != aGY {
		goto oT
	}
	aG0 = m.G5
	aG1 = m.Env.PyDict_SetItem(m, p6, MK, aG0)
	a = m.M
	ML = aG1
oU:
	MM = 0
	if MM <= ML {
		goto oV
	}
	z = 159
	A = MM
	goto e
oT:
	aG2 = m.G5
	aG3 = m.Env.PyObject_SetItem(m, p6, MK, aG2)
	a = m.M
	ML = aG3
	goto oU
oV:
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aG4 = *(*int32)(unsafe.Add(a, uint32(p7)+4))
	aG5 = m.G23
	aG6 = m.G1
	MN = *(*int32)(unsafe.Add(a, uint32(aG6)+uint32(_consts[166])))
	if aG4 != aG5 {
		goto oW
	}
	aG7 = m.G5
	aG8 = m.Env.PyDict_SetItem(m, p7, MN, aG7)
	a = m.M
	MO = aG8
oX:
	MP = 0
	if MP <= MO {
		goto oY
	}
	z = 160
	A = MP
	goto e
oW:
	aG9 = m.G5
	aHa = m.Env.PyObject_SetItem(m, p7, MN, aG9)
	a = m.M
	MO = aHa
	goto oX
oY:
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aHb = *(*int32)(unsafe.Add(a, uint32(p8)+4))
	aHc = m.G23
	aHd = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(aHd)+uint32(_consts[167])))
	if aHb != aHc {
		goto oZ
	}
	aHe = m.G5
	aHf = m.Env.PyDict_SetItem(m, p8, MQ, aHe)
	a = m.M
	MR = aHf
o0:
	p9 = 0
	if p9 <= MR {
		goto o1
	}
	z = 161
	A = p9
	goto e
oZ:
	aHg = m.G5
	aHh = m.Env.PyObject_SetItem(m, p8, MQ, aHg)
	a = m.M
	MR = aHh
	goto o0
o1:
	iW = 162
	aHi = m.G1
	aHj = *(*int32)(unsafe.Add(a, uint32(aHi)+uint32(_consts[41])))
	fc = Fn5548(m, aHj)
	a = m.M
	if fc == 0 {
		k7 = iW
		k8 = p9
		goto ax
	}
	aHk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aHk
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qa
	MS = m.G1
	aHl = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aHl
	dp = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[211])))
	if dp == 0 {
		n = qa
		o = iW
		p = fc
		q = 0
		r = j
		goto d
	}
	MT = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < MT {
		goto o2
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = MT + 1
o2:
	dq = m.Env.PyObject_Vectorcall(m, fc, b+68, int32(-2147483648), dp)
	a = m.M
	MU = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < MU {
		goto ev
	}
	MV = MU + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = MV
	if MV != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
ev:
	MW = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < MW {
		goto ew
	}
	MX = MW + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = MX
	if MX != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
ew:
	if dq == 0 {
		MY = 0
		n = qa
		o = iW
		p = MY
		q = MY
		r = j
		goto d
	}
	qb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aHm = *(*int32)(unsafe.Add(a, uint32(qb)+4))
	aHn = m.G23
	aHo = m.G1
	MZ = *(*int32)(unsafe.Add(a, uint32(aHo)+uint32(_consts[168])))
	if aHm != aHn {
		goto o3
	}
	aHp = m.Env.PyDict_SetItem(m, qb, MZ, dq)
	a = m.M
	M0 = aHp
o4:
	if 0 <= M0 {
		goto o5
	}
	M1 = 0
	s = M1
	t = iW
	u = M1
	v = dq
	w = j
	goto c
o3:
	aHq = m.Env.PyObject_SetItem(m, qb, MZ, dq)
	a = m.M
	M0 = aHq
	goto o4
o5:
	M2 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < M2 {
		goto ex
	}
	M3 = M2 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = M3
	if M3 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
ex:
	iX = 163
	aHr = m.G1
	aHs = *(*int32)(unsafe.Add(a, uint32(aHr)+uint32(_consts[41])))
	fd = Fn5548(m, aHs)
	a = m.M
	if fd == 0 {
		he = iX
		goto aj
	}
	aHt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aHt
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iY
	M4 = m.G1
	aHu = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aHu
	dr = *(*int32)(unsafe.Add(a, uint32(M4)+uint32(_consts[211])))
	if dr == iY {
		cH = iY
		cI = iX
		cJ = fd
		goto F
	}
	M5 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < M5 {
		goto o6
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = M5 + 1
o6:
	ds = m.Env.PyObject_Vectorcall(m, fd, b+68, int32(-2147483648), dr)
	a = m.M
	M6 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < M6 {
		goto ey
	}
	M7 = M6 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = M7
	if M7 != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
ey:
	M8 = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < M8 {
		goto ez
	}
	M9 = M8 + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = M9
	if M9 != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
ez:
	if ds == 0 {
		eL = iY
		eM = iX
		goto K
	}
	qc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aHv = *(*int32)(unsafe.Add(a, uint32(qc)+4))
	aHw = m.G23
	aHx = m.G1
	Na = *(*int32)(unsafe.Add(a, uint32(aHx)+uint32(_consts[170])))
	if aHv != aHw {
		goto o7
	}
	aHy = m.Env.PyDict_SetItem(m, qc, Na, ds)
	a = m.M
	Nb = aHy
o8:
	if 0 <= Nb {
		goto o9
	}
	Nc = 0
	s = Nc
	t = iX
	u = Nc
	v = ds
	w = j
	goto c
aj:
	z = he
	A = 0
	goto e
o7:
	aHz = m.Env.PyObject_SetItem(m, qc, Na, ds)
	a = m.M
	Nb = aHz
	goto o8
o9:
	Nd = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < Nd {
		goto eA
	}
	Ne = Nd + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = Ne
	if Ne != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
eA:
	qd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aHA = *(*int32)(unsafe.Add(a, uint32(qd)+4))
	aHB = m.G23
	aHC = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(aHC)+uint32(_consts[171])))
	if aHA != aHB {
		goto pa
	}
	aHD = m.G5
	aHE = m.Env.PyDict_SetItem(m, qd, Nf, aHD)
	a = m.M
	Ng = aHE
pb:
	qe = 0
	if qe <= Ng {
		goto pc
	}
	z = 164
	A = qe
	goto e
pa:
	aHF = m.G5
	aHG = m.Env.PyObject_SetItem(m, qd, Nf, aHF)
	a = m.M
	Ng = aHG
	goto pb
pc:
	iZ = 165
	aHH = m.G1
	aHI = *(*int32)(unsafe.Add(a, uint32(aHH)+uint32(_consts[41])))
	fe = Fn5548(m, aHI)
	a = m.M
	if fe == 0 {
		k7 = iZ
		k8 = qe
		goto ax
	}
	aHJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aHJ
	qf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qf
	Nh = m.G1
	aHK = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aHK
	dt = *(*int32)(unsafe.Add(a, uint32(Nh)+uint32(_consts[211])))
	if dt == 0 {
		n = fe
		o = iZ
		p = qf
		q = 0
		r = j
		goto d
	}
	Ni = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < Ni {
		goto pd
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = Ni + 1
pd:
	du = m.Env.PyObject_Vectorcall(m, fe, b+68, int32(-2147483648), dt)
	a = m.M
	Nj = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < Nj {
		goto eB
	}
	Nk = Nj + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = Nk
	if Nk != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
eB:
	Nl = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < Nl {
		goto eC
	}
	Nm = Nl + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = Nm
	if Nm != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
eC:
	if du == 0 {
		ah = iZ
		ai = qf
		aj = j
		goto i
	}
	qg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aHL = *(*int32)(unsafe.Add(a, uint32(qg)+4))
	aHM = m.G23
	aHN = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(aHN)+uint32(_consts[172])))
	if aHL != aHM {
		goto pe
	}
	aHO = m.Env.PyDict_SetItem(m, qg, Nn, du)
	a = m.M
	No = aHO
pf:
	if 0 <= No {
		goto pg
	}
	Np = 0
	s = Np
	t = iZ
	u = Np
	v = du
	w = j
	goto c
pe:
	aHP = m.Env.PyObject_SetItem(m, qg, Nn, du)
	a = m.M
	No = aHP
	goto pf
pg:
	Nq = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < Nq {
		goto eD
	}
	Nr = Nq + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = Nr
	if Nr != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
eD:
	i0 = 166
	aHQ = m.G1
	aHR = *(*int32)(unsafe.Add(a, uint32(aHQ)+uint32(_consts[41])))
	ff = Fn5548(m, aHR)
	a = m.M
	if ff == 0 {
		he = i0
		goto aj
	}
	aHS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aHS
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qh
	Ns = m.G1
	aHT = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aHT
	dv = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[211])))
	if dv == 0 {
		n = qh
		o = i0
		p = ff
		q = 0
		r = j
		goto d
	}
	Nt = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < Nt {
		goto ph
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = Nt + 1
ph:
	dw = m.Env.PyObject_Vectorcall(m, ff, b+68, int32(-2147483648), dv)
	a = m.M
	Nu = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < Nu {
		goto eE
	}
	Nv = Nu + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = Nv
	if Nv != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
eE:
	Nw = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < Nw {
		goto eF
	}
	Nx = Nw + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = Nx
	if Nx != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
eF:
	if dw == 0 {
		Ny = 0
		n = qh
		o = i0
		p = Ny
		q = Ny
		r = j
		goto d
	}
	qi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aHU = *(*int32)(unsafe.Add(a, uint32(qi)+4))
	aHV = m.G23
	aHW = m.G1
	Nz = *(*int32)(unsafe.Add(a, uint32(aHW)+uint32(_consts[173])))
	if aHU != aHV {
		goto pi
	}
	aHX = m.Env.PyDict_SetItem(m, qi, Nz, dw)
	a = m.M
	NA = aHX
pj:
	if 0 <= NA {
		goto pk
	}
	NB = 0
	s = NB
	t = i0
	u = NB
	v = dw
	w = j
	goto c
pi:
	aHY = m.Env.PyObject_SetItem(m, qi, Nz, dw)
	a = m.M
	NA = aHY
	goto pj
pk:
	NC = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < NC {
		goto eG
	}
	ND = NC + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = ND
	if ND != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
eG:
	qj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aHZ = *(*int32)(unsafe.Add(a, uint32(qj)+4))
	aH0 = m.G23
	aH1 = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(aH1)+uint32(_consts[174])))
	if aHZ != aH0 {
		goto pl
	}
	aH2 = m.G5
	aH3 = m.Env.PyDict_SetItem(m, qj, NE, aH2)
	a = m.M
	NF = aH3
pm:
	qk = 0
	if qk <= NF {
		goto pn
	}
	z = 167
	A = qk
	goto e
pl:
	aH4 = m.G5
	aH5 = m.Env.PyObject_SetItem(m, qj, NE, aH4)
	a = m.M
	NF = aH5
	goto pm
pn:
	i1 = 168
	aH6 = m.G1
	aH7 = *(*int32)(unsafe.Add(a, uint32(aH6)+uint32(_consts[41])))
	fg = Fn5548(m, aH7)
	a = m.M
	if fg == 0 {
		k7 = i1
		k8 = qk
		goto ax
	}
	aH8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aH8
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i2
	NG = m.G1
	aH9 = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH9
	dx = *(*int32)(unsafe.Add(a, uint32(NG)+uint32(_consts[211])))
	if dx == i2 {
		cH = i2
		cI = i1
		cJ = fg
		goto F
	}
	NH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < NH {
		goto po
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = NH + 1
po:
	dy = m.Env.PyObject_Vectorcall(m, fg, b+68, int32(-2147483648), dx)
	a = m.M
	NI = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < NI {
		goto eH
	}
	NJ = NI + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = NJ
	if NJ != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
eH:
	NK = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < NK {
		goto eI
	}
	NL = NK + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = NL
	if NL != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
eI:
	if dy == 0 {
		eL = i2
		eM = i1
		goto K
	}
	ql = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aIa = *(*int32)(unsafe.Add(a, uint32(ql)+4))
	aIb = m.G23
	aIc = m.G1
	NM = *(*int32)(unsafe.Add(a, uint32(aIc)+uint32(_consts[175])))
	if aIa != aIb {
		goto pp
	}
	aId = m.Env.PyDict_SetItem(m, ql, NM, dy)
	a = m.M
	NN = aId
pq:
	if 0 <= NN {
		goto pr
	}
	NO = 0
	s = NO
	t = i1
	u = NO
	v = dy
	w = j
	goto c
pp:
	aIe = m.Env.PyObject_SetItem(m, ql, NM, dy)
	a = m.M
	NN = aIe
	goto pq
pr:
	NP = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < NP {
		goto eJ
	}
	NQ = NP + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = NQ
	if NQ != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
eJ:
	i3 = 169
	aIf = m.G1
	aIg = *(*int32)(unsafe.Add(a, uint32(aIf)+uint32(_consts[41])))
	fh = Fn5548(m, aIg)
	a = m.M
	if fh == 0 {
		he = i3
		goto aj
	}
	aIh = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aIh
	qm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qm
	NR = m.G1
	aIi = *(*int32)(unsafe.Add(a, uint32(NR)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aIi
	dz = *(*int32)(unsafe.Add(a, uint32(NR)+uint32(_consts[211])))
	if dz == 0 {
		n = fh
		o = i3
		p = qm
		q = 0
		r = j
		goto d
	}
	NS = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < NS {
		goto ps
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = NS + 1
ps:
	dA = m.Env.PyObject_Vectorcall(m, fh, b+68, int32(-2147483648), dz)
	a = m.M
	NT = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < NT {
		goto eK
	}
	NU = NT + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = NU
	if NU != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
eK:
	NV = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < NV {
		goto eL
	}
	NW = NV + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = NW
	if NW != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
eL:
	if dA == 0 {
		ah = i3
		ai = qm
		aj = j
		goto i
	}
	qn = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aIj = *(*int32)(unsafe.Add(a, uint32(qn)+4))
	aIk = m.G23
	aIl = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(aIl)+uint32(_consts[176])))
	if aIj != aIk {
		goto pt
	}
	aIm = m.Env.PyDict_SetItem(m, qn, NX, dA)
	a = m.M
	NY = aIm
pu:
	if 0 <= NY {
		goto pv
	}
	NZ = 0
	s = NZ
	t = i3
	u = NZ
	v = dA
	w = j
	goto c
pt:
	aIn = m.Env.PyObject_SetItem(m, qn, NX, dA)
	a = m.M
	NY = aIn
	goto pu
pv:
	N0 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < N0 {
		goto eM
	}
	N1 = N0 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = N1
	if N1 != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
eM:
	i4 = 170
	aIo = m.G1
	aIp = *(*int32)(unsafe.Add(a, uint32(aIo)+uint32(_consts[41])))
	fi = Fn5548(m, aIp)
	a = m.M
	if fi == 0 {
		he = i4
		goto aj
	}
	aIq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aIq
	qo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qo
	N2 = m.G1
	aIr = *(*int32)(unsafe.Add(a, uint32(N2)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aIr
	dB = *(*int32)(unsafe.Add(a, uint32(N2)+uint32(_consts[211])))
	if dB == 0 {
		n = qo
		o = i4
		p = fi
		q = 0
		r = j
		goto d
	}
	N3 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < N3 {
		goto pw
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = N3 + 1
pw:
	dC = m.Env.PyObject_Vectorcall(m, fi, b+68, int32(-2147483648), dB)
	a = m.M
	N4 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < N4 {
		goto eN
	}
	N5 = N4 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = N5
	if N5 != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
eN:
	N6 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < N6 {
		goto eO
	}
	N7 = N6 + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = N7
	if N7 != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
eO:
	if dC == 0 {
		N8 = 0
		n = qo
		o = i4
		p = N8
		q = N8
		r = j
		goto d
	}
	qp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aIs = *(*int32)(unsafe.Add(a, uint32(qp)+4))
	aIt = m.G23
	aIu = m.G1
	N9 = *(*int32)(unsafe.Add(a, uint32(aIu)+uint32(_consts[177])))
	if aIs != aIt {
		goto px
	}
	aIv = m.Env.PyDict_SetItem(m, qp, N9, dC)
	a = m.M
	Oa = aIv
py:
	if 0 <= Oa {
		goto pz
	}
	Ob = 0
	s = Ob
	t = i4
	u = Ob
	v = dC
	w = j
	goto c
px:
	aIw = m.Env.PyObject_SetItem(m, qp, N9, dC)
	a = m.M
	Oa = aIw
	goto py
pz:
	Oc = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < Oc {
		goto eP
	}
	Od = Oc + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = Od
	if Od != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
eP:
	i5 = 171
	aIx = m.G1
	aIy = *(*int32)(unsafe.Add(a, uint32(aIx)+uint32(_consts[41])))
	fj = Fn5548(m, aIy)
	a = m.M
	if fj == 0 {
		he = i5
		goto aj
	}
	aIz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aIz
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i6
	Oe = m.G1
	aIA = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aIA
	dD = *(*int32)(unsafe.Add(a, uint32(Oe)+uint32(_consts[211])))
	if dD == i6 {
		cH = i6
		cI = i5
		cJ = fj
		goto F
	}
	Of = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < Of {
		goto pA
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = Of + 1
pA:
	dE = m.Env.PyObject_Vectorcall(m, fj, b+68, int32(-2147483648), dD)
	a = m.M
	Og = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < Og {
		goto eQ
	}
	Oh = Og + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = Oh
	if Oh != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
eQ:
	Oi = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < Oi {
		goto eR
	}
	Oj = Oi + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = Oj
	if Oj != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
eR:
	if dE == 0 {
		eL = i6
		eM = i5
		goto K
	}
	qq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aIB = *(*int32)(unsafe.Add(a, uint32(qq)+4))
	aIC = m.G23
	aID = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(aID)+uint32(_consts[178])))
	if aIB != aIC {
		goto pB
	}
	aIE = m.Env.PyDict_SetItem(m, qq, Ok, dE)
	a = m.M
	Ol = aIE
pC:
	if 0 <= Ol {
		goto pD
	}
	Om = 0
	s = Om
	t = i5
	u = Om
	v = dE
	w = j
	goto c
pB:
	aIF = m.Env.PyObject_SetItem(m, qq, Ok, dE)
	a = m.M
	Ol = aIF
	goto pC
pD:
	On = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < On {
		goto eS
	}
	Oo = On + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = Oo
	if Oo != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
eS:
	qr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aIG = *(*int32)(unsafe.Add(a, uint32(qr)+4))
	aIH = m.G23
	aII = m.G1
	Op = *(*int32)(unsafe.Add(a, uint32(aII)+uint32(_consts[179])))
	if aIG != aIH {
		goto pE
	}
	aIJ = m.G5
	aIK = m.Env.PyDict_SetItem(m, qr, Op, aIJ)
	a = m.M
	Oq = aIK
pF:
	Or = 0
	if Or <= Oq {
		goto pG
	}
	z = 172
	A = Or
	goto e
pE:
	aIL = m.G5
	aIM = m.Env.PyObject_SetItem(m, qr, Op, aIL)
	a = m.M
	Oq = aIM
	goto pF
pG:
	qs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aIN = *(*int32)(unsafe.Add(a, uint32(qs)+4))
	aIO = m.G23
	aIP = m.G1
	Os = *(*int32)(unsafe.Add(a, uint32(aIP)+uint32(_consts[181])))
	if aIN != aIO {
		goto pH
	}
	aIQ = m.G5
	aIR = m.Env.PyDict_SetItem(m, qs, Os, aIQ)
	a = m.M
	Ot = aIR
pI:
	Ou = 0
	if Ou <= Ot {
		goto pJ
	}
	z = 173
	A = Ou
	goto e
pH:
	aIS = m.G5
	aIT = m.Env.PyObject_SetItem(m, qs, Os, aIS)
	a = m.M
	Ot = aIT
	goto pI
pJ:
	qt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aIU = *(*int32)(unsafe.Add(a, uint32(qt)+4))
	aIV = m.G23
	aIW = m.G1
	Ov = *(*int32)(unsafe.Add(a, uint32(aIW)+uint32(_consts[183])))
	if aIU != aIV {
		goto pK
	}
	aIX = m.G5
	aIY = m.Env.PyDict_SetItem(m, qt, Ov, aIX)
	a = m.M
	Ow = aIY
pL:
	Ox = 0
	if Ox <= Ow {
		goto pM
	}
	z = 176
	A = Ox
	goto e
pK:
	aIZ = m.G5
	aI0 = m.Env.PyObject_SetItem(m, qt, Ov, aIZ)
	a = m.M
	Ow = aI0
	goto pL
pM:
	qu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aI1 = *(*int32)(unsafe.Add(a, uint32(qu)+4))
	aI2 = m.G23
	aI3 = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(aI3)+uint32(_consts[184])))
	if aI1 != aI2 {
		goto pN
	}
	aI4 = m.G5
	aI5 = m.Env.PyDict_SetItem(m, qu, Oy, aI4)
	a = m.M
	Oz = aI5
pO:
	OA = 0
	if OA <= Oz {
		goto pP
	}
	z = 179
	A = OA
	goto e
pN:
	aI6 = m.G5
	aI7 = m.Env.PyObject_SetItem(m, qu, Oy, aI6)
	a = m.M
	Oz = aI7
	goto pO
pP:
	qv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aI8 = *(*int32)(unsafe.Add(a, uint32(qv)+4))
	aI9 = m.G23
	aJa = m.G1
	OB = *(*int32)(unsafe.Add(a, uint32(aJa)+uint32(_consts[185])))
	if aI8 != aI9 {
		goto pQ
	}
	aJb = m.G5
	aJc = m.Env.PyDict_SetItem(m, qv, OB, aJb)
	a = m.M
	OC = aJc
pR:
	OD = 0
	if OD <= OC {
		goto pS
	}
	z = 180
	A = OD
	goto e
pQ:
	aJd = m.G5
	aJe = m.Env.PyObject_SetItem(m, qv, OB, aJd)
	a = m.M
	OC = aJe
	goto pR
pS:
	qw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJf = *(*int32)(unsafe.Add(a, uint32(qw)+4))
	aJg = m.G23
	aJh = m.G1
	OE = *(*int32)(unsafe.Add(a, uint32(aJh)+uint32(_consts[186])))
	if aJf != aJg {
		goto pT
	}
	aJi = m.G5
	aJj = m.Env.PyDict_SetItem(m, qw, OE, aJi)
	a = m.M
	OF = aJj
pU:
	OG = 0
	if OG <= OF {
		goto pV
	}
	z = 181
	A = OG
	goto e
pT:
	aJk = m.G5
	aJl = m.Env.PyObject_SetItem(m, qw, OE, aJk)
	a = m.M
	OF = aJl
	goto pU
pV:
	qx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJm = *(*int32)(unsafe.Add(a, uint32(qx)+4))
	aJn = m.G23
	aJo = m.G1
	OH = *(*int32)(unsafe.Add(a, uint32(aJo)+uint32(_consts[95])))
	if aJm != aJn {
		goto pW
	}
	aJp = m.G5
	aJq = m.Env.PyDict_SetItem(m, qx, OH, aJp)
	a = m.M
	OI = aJq
pX:
	OJ = 0
	if OJ <= OI {
		goto pY
	}
	z = 184
	A = OJ
	goto e
pW:
	aJr = m.G5
	aJs = m.Env.PyObject_SetItem(m, qx, OH, aJr)
	a = m.M
	OI = aJs
	goto pX
pY:
	qy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJt = *(*int32)(unsafe.Add(a, uint32(qy)+4))
	aJu = m.G23
	aJv = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(aJv)+uint32(_consts[97])))
	if aJt != aJu {
		goto pZ
	}
	aJw = m.G5
	aJx = m.Env.PyDict_SetItem(m, qy, OK, aJw)
	a = m.M
	OL = aJx
p0:
	OM = 0
	if OM <= OL {
		goto p1
	}
	z = 185
	A = OM
	goto e
pZ:
	aJy = m.G5
	aJz = m.Env.PyObject_SetItem(m, qy, OK, aJy)
	a = m.M
	OL = aJz
	goto p0
p1:
	qz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJA = *(*int32)(unsafe.Add(a, uint32(qz)+4))
	aJB = m.G23
	aJC = m.G1
	ON = *(*int32)(unsafe.Add(a, uint32(aJC)+uint32(_consts[106])))
	if aJA != aJB {
		goto p2
	}
	aJD = m.G5
	aJE = m.Env.PyDict_SetItem(m, qz, ON, aJD)
	a = m.M
	OO = aJE
p3:
	OP = 0
	if OP <= OO {
		goto p4
	}
	z = 186
	A = OP
	goto e
p2:
	aJF = m.G5
	aJG = m.Env.PyObject_SetItem(m, qz, ON, aJF)
	a = m.M
	OO = aJG
	goto p3
p4:
	qA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJH = *(*int32)(unsafe.Add(a, uint32(qA)+4))
	aJI = m.G23
	aJJ = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(aJJ)+uint32(_consts[47])))
	if aJH != aJI {
		goto p5
	}
	aJK = m.G5
	aJL = m.Env.PyDict_SetItem(m, qA, OQ, aJK)
	a = m.M
	OR = aJL
p6:
	OS = 0
	if OS <= OR {
		goto p7
	}
	z = 187
	A = OS
	goto e
p5:
	aJM = m.G5
	aJN = m.Env.PyObject_SetItem(m, qA, OQ, aJM)
	a = m.M
	OR = aJN
	goto p6
p7:
	qB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJO = *(*int32)(unsafe.Add(a, uint32(qB)+4))
	aJP = m.G23
	aJQ = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(aJQ)+uint32(_consts[187])))
	if aJO != aJP {
		goto p8
	}
	aJR = m.G5
	aJS = m.Env.PyDict_SetItem(m, qB, OT, aJR)
	a = m.M
	OU = aJS
p9:
	OV = 0
	if OV <= OU {
		goto qa
	}
	z = 188
	A = OV
	goto e
p8:
	aJT = m.G5
	aJU = m.Env.PyObject_SetItem(m, qB, OT, aJT)
	a = m.M
	OU = aJU
	goto p9
qa:
	qC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJV = *(*int32)(unsafe.Add(a, uint32(qC)+4))
	aJW = m.G23
	aJX = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(aJX)+uint32(_consts[188])))
	if aJV != aJW {
		goto qb
	}
	aJY = m.G5
	aJZ = m.Env.PyDict_SetItem(m, qC, OW, aJY)
	a = m.M
	OX = aJZ
qc:
	OY = 0
	if OY <= OX {
		goto qd
	}
	z = 189
	A = OY
	goto e
qb:
	aJ0 = m.G5
	aJ1 = m.Env.PyObject_SetItem(m, qC, OW, aJ0)
	a = m.M
	OX = aJ1
	goto qc
qd:
	qD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJ2 = *(*int32)(unsafe.Add(a, uint32(qD)+4))
	aJ3 = m.G23
	aJ4 = m.G1
	OZ = *(*int32)(unsafe.Add(a, uint32(aJ4)+uint32(_consts[189])))
	if aJ2 != aJ3 {
		goto qe
	}
	aJ5 = m.G5
	aJ6 = m.Env.PyDict_SetItem(m, qD, OZ, aJ5)
	a = m.M
	O0 = aJ6
qf:
	O1 = 0
	if O1 <= O0 {
		goto qg
	}
	z = 190
	A = O1
	goto e
qe:
	aJ7 = m.G5
	aJ8 = m.Env.PyObject_SetItem(m, qD, OZ, aJ7)
	a = m.M
	O0 = aJ8
	goto qf
qg:
	qE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJ9 = *(*int32)(unsafe.Add(a, uint32(qE)+4))
	aKa = m.G23
	aKb = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(aKb)+uint32(_consts[190])))
	if aJ9 != aKa {
		goto qh
	}
	aKc = m.G5
	aKd = m.Env.PyDict_SetItem(m, qE, O2, aKc)
	a = m.M
	O3 = aKd
qi:
	O4 = 0
	if O4 <= O3 {
		goto qj
	}
	z = 193
	A = O4
	goto e
qh:
	aKe = m.G5
	aKf = m.Env.PyObject_SetItem(m, qE, O2, aKe)
	a = m.M
	O3 = aKf
	goto qi
qj:
	qF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aKg = *(*int32)(unsafe.Add(a, uint32(qF)+4))
	aKh = m.G23
	aKi = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(aKi)+uint32(_consts[192])))
	if aKg != aKh {
		goto qk
	}
	aKj = m.G5
	aKk = m.Env.PyDict_SetItem(m, qF, O5, aKj)
	a = m.M
	O6 = aKk
ql:
	O7 = 0
	if O7 <= O6 {
		goto qm
	}
	z = 194
	A = O7
	goto e
qk:
	aKl = m.G5
	aKm = m.Env.PyObject_SetItem(m, qF, O5, aKl)
	a = m.M
	O6 = aKm
	goto ql
qm:
	qG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aKn = *(*int32)(unsafe.Add(a, uint32(qG)+4))
	aKo = m.G23
	aKp = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(aKp)+uint32(_consts[194])))
	if aKn != aKo {
		goto qn
	}
	aKq = m.G5
	aKr = m.Env.PyDict_SetItem(m, qG, O8, aKq)
	a = m.M
	O9 = aKr
qo:
	Pa = 0
	if Pa <= O9 {
		goto qp
	}
	z = 195
	A = Pa
	goto e
qn:
	aKs = m.G5
	aKt = m.Env.PyObject_SetItem(m, qG, O8, aKs)
	a = m.M
	O9 = aKt
	goto qo
qp:
	qH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aKu = *(*int32)(unsafe.Add(a, uint32(qH)+4))
	aKv = m.G23
	aKw = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(aKw)+uint32(_consts[196])))
	if aKu != aKv {
		goto qq
	}
	aKx = m.G5
	aKy = m.Env.PyDict_SetItem(m, qH, Pb, aKx)
	a = m.M
	Pc = aKy
qr:
	Pd = 0
	if Pd <= Pc {
		goto qs
	}
	z = 196
	A = Pd
	goto e
qq:
	aKz = m.G5
	aKA = m.Env.PyObject_SetItem(m, qH, Pb, aKz)
	a = m.M
	Pc = aKA
	goto qr
qs:
	aKB = m.G1
	aKC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aKD = *(*int32)(unsafe.Add(a, uint32(aKB)+uint32(_consts[128])))
	aKE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aKF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dF = Fn5546(m, aKC, aKD, aKE, aKF, 0)
	a = m.M
	if dF == 0 {
		qI = 0
		k9 = qI
		la = qI
		lb = qI
		goto aw
	}
	aKG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	Pe = m.G1
	aKH = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[1])))
	aKI = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[128])))
	aKJ = m.Env.PyDict_SetItem(m, aKH, aKI, dF)
	a = m.M
	if !(0 <= aKJ) {
		Pf = 0
		k9 = Pf
		la = Pf
		lb = dF
		goto aw
	}
	Pg = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < Pg {
		goto eT
	}
	Ph = Pg + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = Ph
	if Ph != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
eT:
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Pi = *(*int32)(unsafe.Add(a, uint32(qJ)))
	if 1073741823 < Pi {
		goto eU
	}
	Pj = Pi + -1
	*(*int32)(unsafe.Add(a, uint32(qJ))) = Pj
	if Pj != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, qJ)
	a = m.M
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	qK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Pk = *(*int32)(unsafe.Add(a, uint32(qK)))
	if 1073741823 < Pk {
		goto eV
	}
	Pl = Pk + -1
	*(*int32)(unsafe.Add(a, uint32(qK))) = Pl
	if Pl != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, qK)
	a = m.M
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	qL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Pm = *(*int32)(unsafe.Add(a, uint32(qL)))
	if 1073741823 < Pm {
		goto eW
	}
	Pn = Pm + -1
	*(*int32)(unsafe.Add(a, uint32(qL))) = Pn
	if Pn != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, qL)
	a = m.M
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aKK = m.G1
	aKL = *(*int32)(unsafe.Add(a, uint32(aKK)+uint32(_consts[128])))
	qM = Fn5548(m, aKL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qM
	if qM == 0 {
		gy = 0
		c = gy
		h = 207
		d = gy
		e = gy
		f = gy
		g = gy
		i = j
		goto a
	}
	aKM = m.G13
	Po = m.Env.PyNumber_Or(m, qM, aKM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Po
	if Po == 0 {
		goto eX
	}
	qN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Pp = *(*int32)(unsafe.Add(a, uint32(qN)))
	if 1073741823 < Pp {
		goto eY
	}
	Pq = Pp + -1
	*(*int32)(unsafe.Add(a, uint32(qN))) = Pq
	if Pq != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, qN)
	a = m.M
eY:
	Pr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Pr
	Ps = m.G1
	aKN = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[1])))
	aKO = *(*int32)(unsafe.Add(a, uint32(Ps)+uint32(_consts[212])))
	aKP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aKQ = m.Env.PyDict_SetItem(m, aKN, aKO, aKP)
	a = m.M
	if aKQ < Pr {
		goto eX
	}
	qO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Pt = *(*int32)(unsafe.Add(a, uint32(qO)))
	if 1073741823 < Pt {
		goto eZ
	}
	Pu = Pt + -1
	*(*int32)(unsafe.Add(a, uint32(qO))) = Pu
	if Pu != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, qO)
	a = m.M
eZ:
	Pv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Pv
	aKR = m.G1
	aKS = *(*int32)(unsafe.Add(a, uint32(aKR)+uint32(_consts[45])))
	qP = Fn5548(m, aKS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qP
	if qP == Pv {
		k6 = j
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qP
	dG = 1
	Pw = m.Env.PyTuple_FromArray(m, b+64, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Pw
	if Pw == 0 {
		k6 = dG
		goto ay
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Px = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < Px {
		goto e0
	}
	Py = Px + -1
	*(*int32)(unsafe.Add(a, uint32(qQ))) = Py
	if Py != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, qQ)
	a = m.M
e0:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i7
	Pz = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < Pz {
		PA = i7
		goto qt
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = Pz + 1
	aKT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PA = aKT
qt:
	PB = Fn5541(m, PA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = PB
	if PB == 0 {
		goto e1
	}
	qR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PC = *(*int32)(unsafe.Add(a, uint32(qR)))
	if 1073741823 < PC {
		goto e2
	}
	PD = PC + -1
	*(*int32)(unsafe.Add(a, uint32(qR))) = PD
	if PD != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, qR)
	a = m.M
e2:
	PE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = PE
	qS = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qS
	if qS == PE {
		goto e1
	}
	aKU = m.G1
	aKV = *(*int32)(unsafe.Add(a, uint32(aKU)+uint32(_consts[213])))
	aKW = m.G34
	aKX = m.Env.PyDict_SetItem(m, qS, aKV, aKW)
	a = m.M
	if aKX < 0 {
		k6 = dG
		goto ay
	}
	aKY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aKZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bY = Fn5550(m, aKY, aKZ)
	a = m.M
	if bY == 0 {
		k6 = dG
		goto ay
	}
	PF = m.G1
	aK0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	PG = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[214])))
	aK1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aK2 = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[51])))
	aF = Fn5543(m, bY, aK0, PG, PG, aK1, aK2)
	a = m.M
	if aF != 0 {
		goto qu
	}
	qT = 0
	x0 = qT
	x1 = qT
	x2 = bY
	x3 = qT
e3:
	c = x0
	h = 210
	d = x1
	e = x2
	f = x3
	g = 0
	i = dG
	goto a
eX:
	hd = 0
	c = hd
	h = 207
	d = hd
	e = hd
	f = hd
	g = hd
	i = j
	goto a
ay:
	hc = 0
	c = hc
	h = 210
	d = hc
	e = hc
	f = hc
	g = hc
	i = k6
	goto a
e1:
	k5 = 0
	x0 = k5
	x1 = k5
	x2 = k5
	x3 = k5
	goto e3
qu:
	aK3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK3 == qU {
		i8 = qU
		goto qv
	}
	aK4 = m.G1
	aK5 = m.Env.PyDict_SetItemString(m, aF, aK4+79663, qU)
	a = m.M
	if aK5 < 0 {
		goto z
	}
	aK6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i8 = aK6
qv:
	PH = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < PH {
		goto e4
	}
	PI = PH + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = PI
	if PI != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
e4:
	PJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = PJ
	qV = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qV
	if qV == PJ {
		goto z
	}
	PK = m.G1
	aK7 = *(*int32)(unsafe.Add(a, uint32(PK)+uint32(_consts[96])))
	aK8 = *(*int32)(unsafe.Add(a, uint32(PK)+uint32(_consts[86])))
	aK9 = m.Env.PyDict_SetItem(m, qV, aK7, aK8)
	a = m.M
	if aK9 < 0 {
		goto z
	}
	PL = m.G1
	aLa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLb = *(*int32)(unsafe.Add(a, uint32(PL)+uint32(_consts[97])))
	aLc = *(*int32)(unsafe.Add(a, uint32(PL)+uint32(_consts[86])))
	aLd = m.Env.PyDict_SetItem(m, aLa, aLb, aLc)
	a = m.M
	if aLd < 0 {
		goto z
	}
	PM = m.G1
	aLe = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLf = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[215])))
	aLg = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[161])))
	aLh = m.Env.PyDict_SetItem(m, aLe, aLf, aLg)
	a = m.M
	if aLh < 0 {
		goto z
	}
	PN = m.G1
	aLi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLj = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[216])))
	aLk = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[88])))
	aLl = m.Env.PyDict_SetItem(m, aLi, aLj, aLk)
	a = m.M
	if aLl < 0 {
		goto z
	}
	aLm = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aLn = m.G23
	aLo = m.G1
	PO = *(*int32)(unsafe.Add(a, uint32(aLo)+uint32(_consts[91])))
	PP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aLm != aLn {
		goto qw
	}
	aLp = m.Env.PyDict_SetItem(m, aF, PO, PP)
	a = m.M
	PQ = aLp
qx:
	if PQ < 0 {
		goto z
	}
	qW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	PR = *(*int32)(unsafe.Add(a, uint32(qW)))
	if 1073741823 < PR {
		goto e5
	}
	PS = PR + -1
	*(*int32)(unsafe.Add(a, uint32(qW))) = PS
	if PS != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, qW)
	a = m.M
e5:
	PT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = PT
	qX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qX
	if qX == PT {
		goto a4
	}
	PU = m.G1
	aLr = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[81])))
	aLs = *(*int32)(unsafe.Add(a, uint32(PU)+uint32(_consts[82])))
	aLt = m.Env.PyDict_SetItem(m, qX, aLr, aLs)
	a = m.M
	if aLt < 0 {
		goto a4
	}
	aLu = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aLv = m.G23
	aLw = m.G1
	PV = *(*int32)(unsafe.Add(a, uint32(aLw)+uint32(_consts[217])))
	PW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aLu != aLv {
		goto qy
	}
	aLx = m.Env.PyDict_SetItem(m, aF, PV, PW)
	a = m.M
	PX = aLx
qz:
	if PX < 0 {
		goto a4
	}
	qY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	PY = *(*int32)(unsafe.Add(a, uint32(qY)))
	if 1073741823 < PY {
		goto e6
	}
	PZ = PY + -1
	*(*int32)(unsafe.Add(a, uint32(qY))) = PZ
	if PZ != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, qY)
	a = m.M
e6:
	P0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P0
	aLz = m.G1
	aLA = *(*int32)(unsafe.Add(a, uint32(aLz)+uint32(_consts[214])))
	aLB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aLC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qZ = Fn5546(m, bY, aLA, aLB, aF, aLC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qZ
	if qZ == P0 {
		goto z
	}
	aLD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qZ)
	a = m.M
	P1 = m.G1
	aLE = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[1])))
	aLF = *(*int32)(unsafe.Add(a, uint32(P1)+uint32(_consts[214])))
	aLG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLH = m.Env.PyDict_SetItem(m, aLE, aLF, aLG)
	a = m.M
	if aLH < 0 {
		goto z
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	P2 = *(*int32)(unsafe.Add(a, uint32(q0)))
	if 1073741823 < P2 {
		goto e7
	}
	P3 = P2 + -1
	*(*int32)(unsafe.Add(a, uint32(q0))) = P3
	if P3 != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, q0)
	a = m.M
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	P4 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < P4 {
		goto e8
	}
	P5 = P4 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = P5
	if P5 != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
e8:
	P6 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < P6 {
		goto e9
	}
	P7 = P6 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = P7
	if P7 != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
e9:
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P8 = *(*int32)(unsafe.Add(a, uint32(q1)))
	if 1073741823 < P8 {
		goto fa
	}
	P9 = P8 + -1
	*(*int32)(unsafe.Add(a, uint32(q1))) = P9
	if P9 != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, q1)
	a = m.M
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	q2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qa = *(*int32)(unsafe.Add(a, uint32(q2)))
	if 1073741823 < Qa {
		goto fb
	}
	Qb = Qa + -1
	*(*int32)(unsafe.Add(a, uint32(q2))) = Qb
	if Qb != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, q2)
	a = m.M
fb:
	Qc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Qc
	aLI = m.G1
	aLJ = *(*int32)(unsafe.Add(a, uint32(aLI)+uint32(_consts[28])))
	q3 = Fn5548(m, aLJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q3
	if q3 == Qc {
		ams = dG
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q3
	co = 1
	Qd = m.Env.PyTuple_FromArray(m, b+64, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Qd
	if Qd == 0 {
		ams = co
		goto fc
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qe = *(*int32)(unsafe.Add(a, uint32(q4)))
	if 1073741823 < Qe {
		goto fd
	}
	Qf = Qe + -1
	*(*int32)(unsafe.Add(a, uint32(q4))) = Qf
	if Qf != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, q4)
	a = m.M
fd:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i9
	Qg = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < Qg {
		Qh = i9
		goto qA
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = Qg + 1
	aLK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qh = aLK
qA:
	aG = Fn5541(m, Qh)
	a = m.M
	if aG != 0 {
		goto qB
	}
	ja = 0
	xV = ja
	xW = ja
	xX = ja
	xY = ja
fe:
	c = xV
	h = 219
	d = xW
	e = xX
	f = xY
	g = 0
	i = co
	goto a
z:
	amt = 0
	x0 = amt
	x1 = amt
	x2 = bY
	x3 = aF
	goto e3
qw:
	aLq = m.Env.PyObject_SetItem(m, aF, PO, PP)
	a = m.M
	PQ = aLq
	goto qx
a4:
	xZ = 0
	c = xZ
	h = 216
	d = xZ
	e = bY
	f = aF
	g = xZ
	i = dG
	goto a
qy:
	aLy = m.Env.PyObject_SetItem(m, aF, PV, PW)
	a = m.M
	PX = aLy
	goto qz
fc:
	hb = 0
	c = hb
	h = 219
	d = hb
	e = hb
	f = hb
	g = hb
	i = ams
	goto a
qB:
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qi = *(*int32)(unsafe.Add(a, uint32(q5)))
	if 1073741823 < Qi {
		goto ff
	}
	Qj = Qi + -1
	*(*int32)(unsafe.Add(a, uint32(q5))) = Qj
	if Qj != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, q5)
	a = m.M
ff:
	q6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q6
	q7 = Fn5542(m, q6, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q7
	if q7 == q6 {
		goto fg
	}
	Qk = m.G1
	Ql = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[218])))
	Qm = 0
	aLL = *(*int32)(unsafe.Add(a, uint32(Qk)+uint32(_consts[51])))
	Q = Fn5543(m, q7, aG, Ql, Ql, Qm, aLL)
	a = m.M
	if Q == Qm {
		goto fg
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG == q8 {
		jb = q8
		goto qC
	}
	aLM = m.G1
	aLN = m.Env.PyDict_SetItemString(m, Q, aLM+79663, q8)
	a = m.M
	if aLN < 0 {
		goto a5
	}
	aLO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jb = aLO
qC:
	Qn = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < Qn {
		goto fh
	}
	Qo = Qn + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = Qo
	if Qo != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aLP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aLQ = m.G23
	aLR = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(aLR)+uint32(_consts[219])))
	if aLP != aLQ {
		goto qD
	}
	aLS = m.Env.PyDict_SetItem(m, Q, jc, jc)
	a = m.M
	Qp = aLS
qE:
	Qq = 0
	if Qq <= Qp {
		goto qF
	}
	Qr = 0
	c = Qr
	h = 220
	d = Qr
	e = aG
	f = Q
	g = Qq
	i = co
	goto a
fg:
	xU = 0
	xV = xU
	xW = xU
	xX = aG
	xY = xU
	goto fe
a5:
	amr = 0
	xV = amr
	xW = amr
	xX = aG
	xY = Q
	goto fe
qD:
	aLT = m.Env.PyObject_SetItem(m, Q, jc, jc)
	a = m.M
	Qp = aLT
	goto qE
qF:
	aLU = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aLV = m.G23
	aLW = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(aLW)+uint32(_consts[220])))
	if aLU != aLV {
		goto qG
	}
	aLX = m.Env.PyDict_SetItem(m, Q, jd, jd)
	a = m.M
	Qs = aLX
qH:
	Qt = 0
	if Qt <= Qs {
		goto qI
	}
	K = 221
	L = aG
	N = Q
	O = Qt
	P = co
g:
	amq = 0
	c = amq
	h = K
	d = amq
	e = L
	f = N
	g = O
	i = P
	goto a
qG:
	aLY = m.Env.PyObject_SetItem(m, Q, jd, jd)
	a = m.M
	Qs = aLY
	goto qH
qI:
	aLZ = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aL0 = m.G23
	aL1 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(aL1)+uint32(_consts[221])))
	if aLZ != aL0 {
		goto qJ
	}
	aL2 = m.Env.PyDict_SetItem(m, Q, je, je)
	a = m.M
	Qu = aL2
qK:
	Qv = 0
	if Qv <= Qu {
		goto qL
	}
	K = 222
	L = aG
	N = Q
	O = Qv
	P = co
	goto g
qJ:
	aL3 = m.Env.PyObject_SetItem(m, Q, je, je)
	a = m.M
	Qu = aL3
	goto qK
qL:
	aL4 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aL5 = m.G23
	aL6 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(aL6)+uint32(_consts[222])))
	if aL4 != aL5 {
		goto qM
	}
	aL7 = m.Env.PyDict_SetItem(m, Q, jf, jf)
	a = m.M
	Qw = aL7
qN:
	Qx = 0
	if Qx <= Qw {
		goto qO
	}
	K = 223
	L = aG
	N = Q
	O = Qx
	P = co
	goto g
qM:
	aL8 = m.Env.PyObject_SetItem(m, Q, jf, jf)
	a = m.M
	Qw = aL8
	goto qN
qO:
	aL9 = m.G1
	aMa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aMb = *(*int32)(unsafe.Add(a, uint32(aL9)+uint32(_consts[218])))
	Qy = 0
	q9 = Fn5546(m, aMa, aMb, aG, Q, Qy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q9
	if q9 == Qy {
		goto a5
	}
	aMc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q9)
	a = m.M
	Qz = m.G1
	aMd = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[1])))
	aMe = *(*int32)(unsafe.Add(a, uint32(Qz)+uint32(_consts[218])))
	aMf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aMg = m.Env.PyDict_SetItem(m, aMd, aMe, aMf)
	a = m.M
	if aMg < 0 {
		goto a5
	}
	ra = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QA = *(*int32)(unsafe.Add(a, uint32(ra)))
	if 1073741823 < QA {
		goto fi
	}
	QB = QA + -1
	*(*int32)(unsafe.Add(a, uint32(ra))) = QB
	if QB != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, ra)
	a = m.M
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	QC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < QC {
		goto fj
	}
	QD = QC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = QD
	if QD != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
fj:
	rb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	QE = *(*int32)(unsafe.Add(a, uint32(rb)))
	if 1073741823 < QE {
		goto fk
	}
	QF = QE + -1
	*(*int32)(unsafe.Add(a, uint32(rb))) = QF
	if QF != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, rb)
	a = m.M
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	QG = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < QG {
		goto fl
	}
	QH = QG + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = QH
	if QH != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
fl:
	aMh = m.G1
	aMi = *(*int32)(unsafe.Add(a, uint32(aMh)+uint32(_consts[80])))
	fk = Fn5548(m, aMi)
	a = m.M
	if fk != 0 {
		goto qP
	}
	jg = 0
	k0 = jg
	k1 = jg
	k2 = jg
	k3 = jg
	k4 = co
a6:
	c = k0
	h = 226
	d = k1
	e = k2
	f = k3
	g = 0
	i = k4
	goto a
qP:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fk
	bl = 1
	QI = m.Env.PyTuple_FromArray(m, b+64, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = QI
	if QI == 0 {
		rc = 0
		k0 = rc
		k1 = rc
		k2 = fk
		k3 = rc
		k4 = bl
		goto a6
	}
	QJ = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < QJ {
		goto fm
	}
	QK = QJ + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = QK
	if QK != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
fm:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	QL = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < QL {
		goto qQ
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = QL + 1
qQ:
	ay = Fn5541(m, dH)
	a = m.M
	if ay == 0 {
		rd = 0
		k0 = rd
		k1 = rd
		k2 = dH
		k3 = rd
		k4 = bl
		goto a6
	}
	QM = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < QM {
		goto fn
	}
	QN = QM + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = QN
	if QN != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
fn:
	a4 = Fn5542(m, 0, ay)
	a = m.M
	if a4 == 0 {
		jh = 0
		c = jh
		h = 226
		d = jh
		e = jh
		f = ay
		g = jh
		i = bl
		goto a
	}
	QO = m.G1
	QP = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[223])))
	QQ = 0
	aMj = *(*int32)(unsafe.Add(a, uint32(QO)+uint32(_consts[51])))
	re = Fn5543(m, a4, ay, QP, QP, QQ, aMj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = re
	if re == QQ {
		goto q
	}
	rf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ay == rf {
		ji = rf
		goto qR
	}
	aMk = m.G1
	aMl = m.Env.PyDict_SetItemString(m, re, aMk+79663, rf)
	a = m.M
	if aMl < 0 {
		goto q
	}
	aMm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ji = aMm
qR:
	QR = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < QR {
		goto fo
	}
	QS = QR + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = QS
	if QS != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
fo:
	QT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = QT
	rg = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rg
	if rg == QT {
		goto q
	}
	QU = m.G1
	aMn = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[224])))
	aMo = *(*int32)(unsafe.Add(a, uint32(QU)+uint32(_consts[86])))
	aMp = m.Env.PyDict_SetItem(m, rg, aMn, aMo)
	a = m.M
	if aMp < 0 {
		goto q
	}
	QV = m.G1
	aMq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aMr = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[225])))
	aMs = *(*int32)(unsafe.Add(a, uint32(QV)+uint32(_consts[226])))
	aMt = m.Env.PyDict_SetItem(m, aMq, aMr, aMs)
	a = m.M
	if aMt < 0 {
		goto q
	}
	QW = m.G1
	aMu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aMv = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[227])))
	aMw = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[86])))
	aMx = m.Env.PyDict_SetItem(m, aMu, aMv, aMw)
	a = m.M
	if aMx < 0 {
		goto q
	}
	QX = m.G1
	aMy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aMz = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[228])))
	aMA = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[123])))
	aMB = m.Env.PyDict_SetItem(m, aMy, aMz, aMA)
	a = m.M
	if aMB < 0 {
		goto q
	}
	QY = m.G1
	aMC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aMD = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[229])))
	aME = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[123])))
	aMF = m.Env.PyDict_SetItem(m, aMC, aMD, aME)
	a = m.M
	if aMF < 0 {
		goto q
	}
	rh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aMG = *(*int32)(unsafe.Add(a, uint32(rh)+4))
	aMH = m.G23
	aMI = m.G1
	QZ = *(*int32)(unsafe.Add(a, uint32(aMI)+uint32(_consts[91])))
	Q0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aMG != aMH {
		goto qS
	}
	aMJ = m.Env.PyDict_SetItem(m, rh, QZ, Q0)
	a = m.M
	Q1 = aMJ
qT:
	if Q1 < 0 {
		goto q
	}
	ri = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Q2 = *(*int32)(unsafe.Add(a, uint32(ri)))
	if 1073741823 < Q2 {
		goto fp
	}
	Q3 = Q2 + -1
	*(*int32)(unsafe.Add(a, uint32(ri))) = Q3
	if Q3 != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, ri)
	a = m.M
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	rj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aML = *(*int32)(unsafe.Add(a, uint32(rj)+4))
	aMM = m.G23
	aMN = m.G1
	Q4 = *(*int32)(unsafe.Add(a, uint32(aMN)+uint32(_consts[224])))
	if aML != aMM {
		goto qU
	}
	aMO = m.G5
	aMP = m.Env.PyDict_SetItem(m, rj, Q4, aMO)
	a = m.M
	Q5 = aMP
qV:
	Q6 = 0
	if Q6 <= Q5 {
		goto qW
	}
	K = 227
	L = a4
	N = ay
	O = Q6
	P = bl
	goto g
q:
	amp = 0
	k0 = amp
	k1 = amp
	k2 = a4
	k3 = ay
	k4 = bl
	goto a6
qS:
	aMK = m.Env.PyObject_SetItem(m, rh, QZ, Q0)
	a = m.M
	Q1 = aMK
	goto qT
qU:
	aMQ = m.G5
	aMR = m.Env.PyObject_SetItem(m, rj, Q4, aMQ)
	a = m.M
	Q5 = aMR
	goto qV
qW:
	rk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aMS = *(*int32)(unsafe.Add(a, uint32(rk)+4))
	aMT = m.G23
	aMU = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(aMU)+uint32(_consts[225])))
	if aMS != aMT {
		goto qX
	}
	aMV = m.G5
	aMW = m.Env.PyDict_SetItem(m, rk, Q7, aMV)
	a = m.M
	Q8 = aMW
qY:
	Q9 = 0
	if Q9 <= Q8 {
		goto qZ
	}
	K = 228
	L = a4
	N = ay
	O = Q9
	P = bl
	goto g
qX:
	aMX = m.G5
	aMY = m.Env.PyObject_SetItem(m, rk, Q7, aMX)
	a = m.M
	Q8 = aMY
	goto qY
qZ:
	rl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aMZ = *(*int32)(unsafe.Add(a, uint32(rl)+4))
	aM0 = m.G23
	aM1 = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(aM1)+uint32(_consts[227])))
	if aMZ != aM0 {
		goto q0
	}
	aM2 = m.G5
	aM3 = m.Env.PyDict_SetItem(m, rl, Ra, aM2)
	a = m.M
	Rb = aM3
q1:
	Rc = 0
	if Rc <= Rb {
		goto q2
	}
	K = 229
	L = a4
	N = ay
	O = Rc
	P = bl
	goto g
q0:
	aM4 = m.G5
	aM5 = m.Env.PyObject_SetItem(m, rl, Ra, aM4)
	a = m.M
	Rb = aM5
	goto q1
q2:
	rm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aM6 = *(*int32)(unsafe.Add(a, uint32(rm)+4))
	aM7 = m.G23
	aM8 = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(aM8)+uint32(_consts[228])))
	if aM6 != aM7 {
		goto q3
	}
	aM9 = m.G5
	aNa = m.Env.PyDict_SetItem(m, rm, Rd, aM9)
	a = m.M
	Re = aNa
q4:
	Rf = 0
	if Rf <= Re {
		goto q5
	}
	K = 230
	L = a4
	N = ay
	O = Rf
	P = bl
	goto g
q3:
	aNb = m.G5
	aNc = m.Env.PyObject_SetItem(m, rm, Rd, aNb)
	a = m.M
	Re = aNc
	goto q4
q5:
	rn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aNd = *(*int32)(unsafe.Add(a, uint32(rn)+4))
	aNe = m.G23
	aNf = m.G1
	Rg = *(*int32)(unsafe.Add(a, uint32(aNf)+uint32(_consts[229])))
	if aNd != aNe {
		goto q6
	}
	aNg = m.G5
	aNh = m.Env.PyDict_SetItem(m, rn, Rg, aNg)
	a = m.M
	Rh = aNh
q7:
	Ri = 0
	if Ri <= Rh {
		goto q8
	}
	K = 231
	L = a4
	N = ay
	O = Ri
	P = bl
	goto g
q6:
	aNi = m.G5
	aNj = m.Env.PyObject_SetItem(m, rn, Rg, aNi)
	a = m.M
	Rh = aNj
	goto q7
q8:
	aNk = m.G1
	aNl = *(*int32)(unsafe.Add(a, uint32(aNk)+uint32(_consts[223])))
	aNm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Rj = 0
	ro = Fn5546(m, a4, aNl, ay, aNm, Rj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ro
	if ro == Rj {
		goto q
	}
	aNn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ro)
	a = m.M
	Rk = m.G1
	aNo = *(*int32)(unsafe.Add(a, uint32(Rk)+uint32(_consts[1])))
	aNp = *(*int32)(unsafe.Add(a, uint32(Rk)+uint32(_consts[223])))
	aNq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aNr = m.Env.PyDict_SetItem(m, aNo, aNp, aNq)
	a = m.M
	if aNr < 0 {
		goto q
	}
	rp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Rl = *(*int32)(unsafe.Add(a, uint32(rp)))
	if 1073741823 < Rl {
		goto fq
	}
	Rm = Rl + -1
	*(*int32)(unsafe.Add(a, uint32(rp))) = Rm
	if Rm != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, rp)
	a = m.M
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	rq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Rn = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 1073741823 < Rn {
		goto fr
	}
	Ro = Rn + -1
	*(*int32)(unsafe.Add(a, uint32(rq))) = Ro
	if Ro != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, rq)
	a = m.M
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Rp = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Rp {
		goto fs
	}
	Rq = Rp + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Rq
	if Rq != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
fs:
	Rr = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Rr {
		goto ft
	}
	Rs = Rr + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = Rs
	if Rs != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ft:
	aNs = m.G1
	aNt = *(*int32)(unsafe.Add(a, uint32(aNs)+uint32(_consts[80])))
	fl = Fn5548(m, aNt)
	a = m.M
	if fl != 0 {
		goto q9
	}
	jj = 0
	cC = jj
	cD = jj
	cE = jj
	cF = jj
	cG = bl
L:
	c = cC
	h = 234
	d = cD
	e = cE
	f = cF
	g = 0
	i = cG
	goto a
q9:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fl
	al = 1
	aq = m.Env.PyTuple_FromArray(m, b+64, al)
	a = m.M
	if aq == 0 {
		rr = 0
		cC = rr
		cD = rr
		cE = rr
		cF = fl
		cG = al
		goto L
	}
	Rt = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < Rt {
		goto fu
	}
	Ru = Rt + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = Ru
	if Ru != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
fu:
	Rv = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < Rv {
		goto ra
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = Rv + 1
ra:
	Rw = Fn5541(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Rw
	if Rw == 0 {
		Rx = 0
		cC = Rx
		cD = Rx
		cE = aq
		cF = aq
		cG = al
		goto L
	}
	Ry = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < Ry {
		goto fv
	}
	Rz = Ry + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = Rz
	if Rz != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
fv:
	aNu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = Fn5542(m, 0, aNu)
	a = m.M
	if ad == 0 {
		rs = 0
		cC = rs
		cD = rs
		cE = aq
		cF = rs
		cG = al
		goto L
	}
	RA = m.G1
	aNv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	RB = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[230])))
	RC = 0
	aNw = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[51])))
	rt = Fn5543(m, ad, aNv, RB, RB, RC, aNw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rt
	if rt == RC {
		goto fw
	}
	aNx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aNx == aq {
		goto rb
	}
	aNy = m.G1
	aNz = m.Env.PyDict_SetItemString(m, rt, aNy+79663, aq)
	a = m.M
	if aNz < 0 {
		goto fw
	}
rb:
	RD = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < RD {
		goto fx
	}
	RE = RD + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = RE
	if RE != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
fx:
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm != 0 {
		goto rc
	}
	ru = 0
	cC = ru
	cD = ru
	cE = ru
	cF = ad
	cG = al
	goto L
fw:
	amo = 0
	cC = amo
	cD = amo
	cE = aq
	cF = ad
	cG = al
	goto L
rc:
	RF = m.G1
	aNA = *(*int32)(unsafe.Add(a, uint32(RF)+uint32(_consts[129])))
	aNB = *(*int32)(unsafe.Add(a, uint32(RF)+uint32(_consts[231])))
	aNC = m.Env.PyDict_SetItem(m, bm, aNA, aNB)
	a = m.M
	if aNC < 0 {
		goto ak
	}
	RG = m.G1
	aND = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[196])))
	aNE = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[161])))
	aNF = m.Env.PyDict_SetItem(m, bm, aND, aNE)
	a = m.M
	if aNF < 0 {
		goto ak
	}
	RH = m.G1
	aNG = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[189])))
	aNH = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[232])))
	aNI = m.Env.PyDict_SetItem(m, bm, aNG, aNH)
	a = m.M
	if aNI < 0 {
		goto ak
	}
	RI = m.G1
	aNJ = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[233])))
	aNK = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[234])))
	aNL = m.Env.PyDict_SetItem(m, bm, aNJ, aNK)
	a = m.M
	if aNL < 0 {
		goto ak
	}
	rv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aNM = *(*int32)(unsafe.Add(a, uint32(rv)+4))
	aNN = m.G23
	aNO = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(aNO)+uint32(_consts[91])))
	if aNM != aNN {
		goto rd
	}
	aNP = m.Env.PyDict_SetItem(m, rv, RJ, bm)
	a = m.M
	RK = aNP
re:
	if RK < 0 {
		goto ak
	}
	RL = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < RL {
		goto fy
	}
	RM = RL + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = RM
	if RM != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
fy:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jk
	jl = 235
	aNR = m.G1
	aNS = *(*int32)(unsafe.Add(a, uint32(aNR)+uint32(_consts[41])))
	fm = Fn5548(m, aNS)
	a = m.M
	if fm != 0 {
		goto rf
	}
	f2 = 0
	f3 = jl
	f4 = jk
	f5 = ad
	f6 = al
	goto U
ak:
	amn = 0
	cC = amn
	cD = amn
	cE = bm
	cF = ad
	cG = al
	goto L
rd:
	aNQ = m.Env.PyObject_SetItem(m, rv, RJ, bm)
	a = m.M
	RK = aNQ
	goto re
rf:
	aNT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aNT
	aNU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aNU
	RN = m.G1
	aNV = *(*int32)(unsafe.Add(a, uint32(RN)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aNV
	dI = *(*int32)(unsafe.Add(a, uint32(RN)+uint32(_consts[199])))
	if dI == 0 {
		hf = fm
		hg = jl
		hh = jk
		hi = ad
		hj = al
		goto ai
	}
	RO = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < RO {
		goto rg
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = RO + 1
rg:
	dJ = m.Env.PyObject_Vectorcall(m, fm, b+68, int32(-2147483648), dI)
	a = m.M
	aNW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5528(m, aNW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	RP = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < RP {
		goto fz
	}
	RQ = RP + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = RQ
	if RQ != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
fz:
	RR = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < RR {
		goto fA
	}
	RS = RR + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = RS
	if RS != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
fA:
	if dJ == 0 {
		xQ = jl
		xR = jk
		xS = ad
		xT = al
		goto a7
	}
	rw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aNX = *(*int32)(unsafe.Add(a, uint32(rw)+4))
	aNY = m.G23
	aNZ = m.G1
	RT = *(*int32)(unsafe.Add(a, uint32(aNZ)+uint32(_consts[129])))
	if aNX != aNY {
		goto rh
	}
	aN0 = m.Env.PyDict_SetItem(m, rw, RT, dJ)
	a = m.M
	RU = aN0
ri:
	if 0 <= RU {
		goto rj
	}
	rx = 0
	c = rx
	h = jl
	d = rx
	e = dJ
	f = ad
	g = rx
	i = al
	goto a
a7:
	hf = 0
	hg = xQ
	hh = xR
	hi = xS
	hj = xT
	goto ai
rh:
	aN1 = m.Env.PyObject_SetItem(m, rw, RT, dJ)
	a = m.M
	RU = aN1
	goto ri
rj:
	RV = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < RV {
		goto fB
	}
	RW = RV + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = RW
	if RW != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
fB:
	ry = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aN2 = *(*int32)(unsafe.Add(a, uint32(ry)+4))
	aN3 = m.G23
	aN4 = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(aN4)+uint32(_consts[196])))
	if aN2 != aN3 {
		goto rk
	}
	aN5 = m.G5
	aN6 = m.Env.PyDict_SetItem(m, ry, RX, aN5)
	a = m.M
	RY = aN6
rl:
	RZ = 0
	if RZ <= RY {
		goto rm
	}
	D = 236
	E = RZ
	F = ad
	G = al
f:
	xP = 0
	c = xP
	h = D
	d = xP
	e = E
	f = F
	g = xP
	i = G
	goto a
rk:
	aN7 = m.G5
	aN8 = m.Env.PyObject_SetItem(m, ry, RX, aN7)
	a = m.M
	RY = aN8
	goto rl
rm:
	rz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aN9 = *(*int32)(unsafe.Add(a, uint32(rz)+4))
	aOa = m.G23
	aOb = m.G1
	R0 = *(*int32)(unsafe.Add(a, uint32(aOb)+uint32(_consts[189])))
	if aN9 != aOa {
		goto rn
	}
	aOc = m.G5
	aOd = m.Env.PyDict_SetItem(m, rz, R0, aOc)
	a = m.M
	R1 = aOd
ro:
	R2 = 0
	if R2 <= R1 {
		goto rp
	}
	D = 237
	E = R2
	F = ad
	G = al
	goto f
rn:
	aOe = m.G5
	aOf = m.Env.PyObject_SetItem(m, rz, R0, aOe)
	a = m.M
	R1 = aOf
	goto ro
rp:
	rA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aOg = *(*int32)(unsafe.Add(a, uint32(rA)+4))
	aOh = m.G23
	aOi = m.G1
	R3 = *(*int32)(unsafe.Add(a, uint32(aOi)+uint32(_consts[233])))
	if aOg != aOh {
		goto rq
	}
	aOj = m.G5
	aOk = m.Env.PyDict_SetItem(m, rA, R3, aOj)
	a = m.M
	R4 = aOk
rr:
	R5 = 0
	if R5 <= R4 {
		goto rs
	}
	D = 238
	E = R5
	F = ad
	G = al
	goto f
rq:
	aOl = m.G5
	aOm = m.Env.PyObject_SetItem(m, rA, R3, aOl)
	a = m.M
	R4 = aOm
	goto rr
rs:
	aOn = m.G1
	aOo = *(*int32)(unsafe.Add(a, uint32(aOn)+uint32(_consts[230])))
	aOp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aOq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dK = Fn5546(m, ad, aOo, aOp, aOq, 0)
	a = m.M
	if dK == 0 {
		jm = 0
		c = jm
		h = 234
		d = jm
		e = jm
		f = ad
		g = jm
		i = al
		goto a
	}
	aOr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dK)
	a = m.M
	R6 = m.G1
	aOs = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[1])))
	aOt = *(*int32)(unsafe.Add(a, uint32(R6)+uint32(_consts[230])))
	aOu = m.Env.PyDict_SetItem(m, aOs, aOt, dK)
	a = m.M
	if !(0 <= aOu) {
		R7 = 0
		cC = R7
		cD = R7
		cE = dK
		cF = ad
		cG = al
		goto L
	}
	R8 = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < R8 {
		goto fC
	}
	R9 = R8 + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = R9
	if R9 != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
fC:
	rB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Sa = *(*int32)(unsafe.Add(a, uint32(rB)))
	if 1073741823 < Sa {
		goto fD
	}
	Sb = Sa + -1
	*(*int32)(unsafe.Add(a, uint32(rB))) = Sb
	if Sb != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, rB)
	a = m.M
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Sc = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Sc {
		goto fE
	}
	Sd = Sc + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Sd
	if Sd != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
fE:
	rC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Se = *(*int32)(unsafe.Add(a, uint32(rC)))
	if 1073741823 < Se {
		goto fF
	}
	Sf = Se + -1
	*(*int32)(unsafe.Add(a, uint32(rC))) = Sf
	if Sf != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, rC)
	a = m.M
fF:
	Sg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Sg
	aOv = m.G1
	aOw = *(*int32)(unsafe.Add(a, uint32(aOv)+uint32(_consts[80])))
	rD = Fn5548(m, aOw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rD
	if rD == Sg {
		amm = al
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rD
	R = 1
	a5 = m.Env.PyTuple_FromArray(m, b+64, R)
	a = m.M
	if a5 == 0 {
		amm = R
		goto fG
	}
	rE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Sh = *(*int32)(unsafe.Add(a, uint32(rE)))
	if 1073741823 < Sh {
		goto fH
	}
	Si = Sh + -1
	*(*int32)(unsafe.Add(a, uint32(rE))) = Si
	if Si != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, rE)
	a = m.M
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	Sj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Sj {
		Sk = a5
		goto rt
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = Sj + 1
	aOx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Sk = aOx
rt:
	Sl = Fn5541(m, Sk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Sl
	if Sl == 0 {
		goto a8
	}
	rF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Sm = *(*int32)(unsafe.Add(a, uint32(rF)))
	if 1073741823 < Sm {
		goto fI
	}
	Sn = Sm + -1
	*(*int32)(unsafe.Add(a, uint32(rF))) = Sn
	if Sn != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, rF)
	a = m.M
fI:
	rG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rG
	aOy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rH = Fn5542(m, rG, aOy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rH
	if rH == rG {
		goto a8
	}
	So = m.G1
	aOz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Sp = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[236])))
	Sq = 0
	aOA = *(*int32)(unsafe.Add(a, uint32(So)+uint32(_consts[51])))
	l = Fn5543(m, rH, aOz, Sp, Sp, Sq, aOA)
	a = m.M
	if l == Sq {
		goto a8
	}
	aOB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aOB == a5 {
		goto fJ
	}
	aOC = m.G1
	aOD = m.Env.PyDict_SetItemString(m, l, aOC+79663, a5)
	a = m.M
	if 0 <= aOD {
		goto fJ
	}
	Sr = 0
	eG = Sr
	eH = Sr
	eI = l
	eJ = a5
	eK = R
X:
	c = eG
	h = 241
	d = eH
	e = eI
	f = eJ
	g = 0
	i = eK
	goto a
fG:
	kZ = 0
	eG = kZ
	eH = kZ
	eI = kZ
	eJ = kZ
	eK = amm
	goto X
a8:
	kY = 0
	c = kY
	h = 241
	d = kY
	e = kY
	f = a5
	g = kY
	i = R
	goto a
fJ:
	Ss = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Ss {
		goto fK
	}
	St = Ss + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = St
	if St != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
fK:
	ae = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if ae == 0 {
		rI = 0
		eG = rI
		eH = rI
		eI = l
		eJ = rI
		eK = R
		goto X
	}
	Su = m.G1
	aOE = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[97])))
	aOF = *(*int32)(unsafe.Add(a, uint32(Su)+uint32(_consts[86])))
	aOG = m.Env.PyDict_SetItem(m, ae, aOE, aOF)
	a = m.M
	if aOG < 0 {
		goto M
	}
	Sv = m.G1
	aOH = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[179])))
	aOI = *(*int32)(unsafe.Add(a, uint32(Sv)+uint32(_consts[123])))
	aOJ = m.Env.PyDict_SetItem(m, ae, aOH, aOI)
	a = m.M
	if aOJ < 0 {
		goto M
	}
	Sw = m.G1
	aOK = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[47])))
	aOL = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[123])))
	aOM = m.Env.PyDict_SetItem(m, ae, aOK, aOL)
	a = m.M
	if aOM < 0 {
		goto M
	}
	Sx = m.G1
	aON = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[227])))
	aOO = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[86])))
	aOP = m.Env.PyDict_SetItem(m, ae, aON, aOO)
	a = m.M
	if aOP < 0 {
		goto M
	}
	Sy = m.G1
	aOQ = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[228])))
	aOR = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[123])))
	aOS = m.Env.PyDict_SetItem(m, ae, aOQ, aOR)
	a = m.M
	if aOS < 0 {
		goto M
	}
	Sz = m.G1
	aOT = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[229])))
	aOU = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[123])))
	aOV = m.Env.PyDict_SetItem(m, ae, aOT, aOU)
	a = m.M
	if aOV < 0 {
		goto M
	}
	SA = m.G1
	aOW = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[129])))
	aOX = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[231])))
	aOY = m.Env.PyDict_SetItem(m, ae, aOW, aOX)
	a = m.M
	if aOY < 0 {
		goto M
	}
	SB = m.G1
	aOZ = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[196])))
	aO0 = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[161])))
	aO1 = m.Env.PyDict_SetItem(m, ae, aOZ, aO0)
	a = m.M
	if aO1 < 0 {
		goto az
	}
	SC = m.G1
	aO2 = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[189])))
	aO3 = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[232])))
	aO4 = m.Env.PyDict_SetItem(m, ae, aO2, aO3)
	a = m.M
	if aO4 < 0 {
		goto az
	}
	SD = m.G1
	aO5 = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[237])))
	aO6 = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[238])))
	aO7 = m.Env.PyDict_SetItem(m, ae, aO5, aO6)
	a = m.M
	if aO7 < 0 {
		goto az
	}
	aO8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aO9 = m.G23
	aPa = m.G1
	SE = *(*int32)(unsafe.Add(a, uint32(aPa)+uint32(_consts[91])))
	if aO8 != aO9 {
		goto ru
	}
	aPb = m.Env.PyDict_SetItem(m, l, SE, ae)
	a = m.M
	SF = aPb
rv:
	if SF < 0 {
		goto az
	}
	SG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < SG {
		goto fL
	}
	SH = SG + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = SH
	if SH != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
fL:
	aPd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aPe = m.G23
	aPf = m.G1
	SI = *(*int32)(unsafe.Add(a, uint32(aPf)+uint32(_consts[97])))
	if aPd != aPe {
		goto rw
	}
	aPg = m.G5
	aPh = m.Env.PyDict_SetItem(m, l, SI, aPg)
	a = m.M
	SJ = aPh
rx:
	SK = 0
	if SK <= SJ {
		goto ry
	}
	D = 242
	E = l
	F = SK
	G = R
	goto f
M:
	aml = 0
	eG = aml
	eH = aml
	eI = l
	eJ = ae
	eK = R
	goto X
az:
	amk = 0
	eG = amk
	eH = amk
	eI = l
	eJ = ae
	eK = R
	goto X
ru:
	aPc = m.Env.PyObject_SetItem(m, l, SE, ae)
	a = m.M
	SF = aPc
	goto rv
rw:
	aPi = m.G5
	aPj = m.Env.PyObject_SetItem(m, l, SI, aPi)
	a = m.M
	SJ = aPj
	goto rx
ry:
	aPk = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aPl = m.G23
	aPm = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(aPm)+uint32(_consts[179])))
	if aPk != aPl {
		goto rz
	}
	aPn = m.G5
	aPo = m.Env.PyDict_SetItem(m, l, SL, aPn)
	a = m.M
	SM = aPo
rA:
	SN = 0
	if SN <= SM {
		goto rB
	}
	D = 243
	E = l
	F = SN
	G = R
	goto f
rz:
	aPp = m.G5
	aPq = m.Env.PyObject_SetItem(m, l, SL, aPp)
	a = m.M
	SM = aPq
	goto rA
rB:
	aPr = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aPs = m.G23
	aPt = m.G1
	SO = *(*int32)(unsafe.Add(a, uint32(aPt)+uint32(_consts[47])))
	if aPr != aPs {
		goto rC
	}
	aPu = m.G5
	aPv = m.Env.PyDict_SetItem(m, l, SO, aPu)
	a = m.M
	SP = aPv
rD:
	SQ = 0
	if SQ <= SP {
		goto rE
	}
	D = 244
	E = l
	F = SQ
	G = R
	goto f
rC:
	aPw = m.G5
	aPx = m.Env.PyObject_SetItem(m, l, SO, aPw)
	a = m.M
	SP = aPx
	goto rD
rE:
	aPy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aPz = m.G23
	aPA = m.G1
	SR = *(*int32)(unsafe.Add(a, uint32(aPA)+uint32(_consts[227])))
	if aPy != aPz {
		goto rF
	}
	aPB = m.G5
	aPC = m.Env.PyDict_SetItem(m, l, SR, aPB)
	a = m.M
	SS = aPC
rG:
	ST = 0
	if ST <= SS {
		goto rH
	}
	D = 246
	E = l
	F = ST
	G = R
	goto f
rF:
	aPD = m.G5
	aPE = m.Env.PyObject_SetItem(m, l, SR, aPD)
	a = m.M
	SS = aPE
	goto rG
rH:
	aPF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aPG = m.G23
	aPH = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(aPH)+uint32(_consts[228])))
	if aPF != aPG {
		goto rI
	}
	aPI = m.G5
	aPJ = m.Env.PyDict_SetItem(m, l, SU, aPI)
	a = m.M
	SV = aPJ
rJ:
	SW = 0
	if SW <= SV {
		goto rK
	}
	D = 247
	E = l
	F = SW
	G = R
	goto f
rI:
	aPK = m.G5
	aPL = m.Env.PyObject_SetItem(m, l, SU, aPK)
	a = m.M
	SV = aPL
	goto rJ
rK:
	aPM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aPN = m.G23
	aPO = m.G1
	SX = *(*int32)(unsafe.Add(a, uint32(aPO)+uint32(_consts[229])))
	if aPM != aPN {
		goto rL
	}
	aPP = m.G5
	aPQ = m.Env.PyDict_SetItem(m, l, SX, aPP)
	a = m.M
	SY = aPQ
rM:
	rJ = 0
	if rJ <= SY {
		goto rN
	}
	D = 248
	E = l
	F = rJ
	G = R
	goto f
rL:
	aPR = m.G5
	aPS = m.Env.PyObject_SetItem(m, l, SX, aPR)
	a = m.M
	SY = aPS
	goto rM
rN:
	jn = 249
	aPT = m.G1
	aPU = *(*int32)(unsafe.Add(a, uint32(aPT)+uint32(_consts[41])))
	fn = Fn5548(m, aPU)
	a = m.M
	if fn == 0 {
		g7 = jn
		g8 = l
		g9 = rJ
		ha = R
		goto al
	}
	aPV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aPV
	rK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rK
	SZ = m.G1
	aPW = *(*int32)(unsafe.Add(a, uint32(SZ)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aPW
	gz = *(*int32)(unsafe.Add(a, uint32(SZ)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gz
	if gz != 0 {
		goto rO
	}
	n = rK
	o = jn
	p = fn
	q = l
	r = R
	goto d
al:
	xO = 0
	c = xO
	h = g7
	d = xO
	e = g8
	f = g9
	g = xO
	i = ha
	goto a
rO:
	S0 = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < S0 {
		S1 = gz
		goto rP
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = S0 + 1
	aPX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S1 = aPX
rP:
	dL = m.Env.PyObject_Vectorcall(m, fn, b+68, int32(-2147483648), S1)
	a = m.M
	rL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S2 = *(*int32)(unsafe.Add(a, uint32(rL)))
	if 1073741823 < S2 {
		goto fM
	}
	S3 = S2 + -1
	*(*int32)(unsafe.Add(a, uint32(rL))) = S3
	if S3 != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, rL)
	a = m.M
fM:
	S4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S4
	S5 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < S5 {
		goto fN
	}
	S6 = S5 + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = S6
	if S6 != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
fN:
	if dL == 0 {
		n = rK
		o = jn
		p = S4
		q = l
		r = R
		goto d
	}
	aPY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aPZ = m.G23
	aP0 = m.G1
	S7 = *(*int32)(unsafe.Add(a, uint32(aP0)+uint32(_consts[129])))
	if aPY != aPZ {
		goto rQ
	}
	aP1 = m.Env.PyDict_SetItem(m, l, S7, dL)
	a = m.M
	S8 = aP1
rR:
	if 0 <= S8 {
		goto rS
	}
	rM = 0
	c = rM
	h = jn
	d = rM
	e = l
	f = dL
	g = rM
	i = R
	goto a
rQ:
	aP2 = m.Env.PyObject_SetItem(m, l, S7, dL)
	a = m.M
	S8 = aP2
	goto rR
rS:
	S9 = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < S9 {
		goto fO
	}
	Ta = S9 + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = Ta
	if Ta != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
fO:
	aP3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP4 = m.G23
	aP5 = m.G1
	Tb = *(*int32)(unsafe.Add(a, uint32(aP5)+uint32(_consts[196])))
	if aP3 != aP4 {
		goto rT
	}
	aP6 = m.G5
	aP7 = m.Env.PyDict_SetItem(m, l, Tb, aP6)
	a = m.M
	Tc = aP7
rU:
	Td = 0
	if Td <= Tc {
		goto rV
	}
	D = 250
	E = l
	F = Td
	G = R
	goto f
rT:
	aP8 = m.G5
	aP9 = m.Env.PyObject_SetItem(m, l, Tb, aP8)
	a = m.M
	Tc = aP9
	goto rU
rV:
	aQa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQb = m.G23
	aQc = m.G1
	Te = *(*int32)(unsafe.Add(a, uint32(aQc)+uint32(_consts[189])))
	if aQa != aQb {
		goto rW
	}
	aQd = m.G5
	aQe = m.Env.PyDict_SetItem(m, l, Te, aQd)
	a = m.M
	Tf = aQe
rX:
	Tg = 0
	if Tg <= Tf {
		goto rY
	}
	D = 251
	E = l
	F = Tg
	G = R
	goto f
rW:
	aQf = m.G5
	aQg = m.Env.PyObject_SetItem(m, l, Te, aQf)
	a = m.M
	Tf = aQg
	goto rX
rY:
	aQh = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQi = m.G23
	aQj = m.G1
	Th = *(*int32)(unsafe.Add(a, uint32(aQj)+uint32(_consts[237])))
	if aQh != aQi {
		goto rZ
	}
	aQk = m.G5
	aQl = m.Env.PyDict_SetItem(m, l, Th, aQk)
	a = m.M
	Ti = aQl
r0:
	Tj = 0
	if Tj <= Ti {
		goto r1
	}
	D = 253
	E = l
	F = Tj
	G = R
	goto f
rZ:
	aQm = m.G5
	aQn = m.Env.PyObject_SetItem(m, l, Th, aQm)
	a = m.M
	Ti = aQn
	goto r0
r1:
	aQo = m.G1
	aQp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQq = *(*int32)(unsafe.Add(a, uint32(aQo)+uint32(_consts[236])))
	aQr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dM = Fn5546(m, aQp, aQq, aQr, l, 0)
	a = m.M
	if dM == 0 {
		rN = 0
		eG = rN
		eH = rN
		eI = l
		eJ = rN
		eK = R
		goto X
	}
	aQs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dM)
	a = m.M
	Tk = m.G1
	aQt = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[1])))
	aQu = *(*int32)(unsafe.Add(a, uint32(Tk)+uint32(_consts[236])))
	aQv = m.Env.PyDict_SetItem(m, aQt, aQu, dM)
	a = m.M
	if !(0 <= aQv) {
		Tl = 0
		eG = Tl
		eH = Tl
		eI = l
		eJ = dM
		eK = R
		goto X
	}
	Tm = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < Tm {
		goto fP
	}
	Tn = Tm + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = Tn
	if Tn != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
fP:
	To = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < To {
		goto fQ
	}
	Tp = To + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Tp
	if Tp != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
fQ:
	rO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Tq = *(*int32)(unsafe.Add(a, uint32(rO)))
	if 1073741823 < Tq {
		goto fR
	}
	Tr = Tq + -1
	*(*int32)(unsafe.Add(a, uint32(rO))) = Tr
	if Tr != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, rO)
	a = m.M
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	rP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ts = *(*int32)(unsafe.Add(a, uint32(rP)))
	if 1073741823 < Ts {
		goto fS
	}
	Tt = Ts + -1
	*(*int32)(unsafe.Add(a, uint32(rP))) = Tt
	if Tt != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, rP)
	a = m.M
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aQw = m.G1
	aQx = *(*int32)(unsafe.Add(a, uint32(aQw)+uint32(_consts[236])))
	rQ = Fn5548(m, aQx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rQ
	if rQ == 0 {
		gA = 0
		c = gA
		h = 256
		d = gA
		e = gA
		f = gA
		g = gA
		i = R
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rQ
	cp = 1
	Tu = m.Env.PyTuple_FromArray(m, b+64, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Tu
	if Tu == 0 {
		gB = 0
		c = gB
		h = 256
		d = gB
		e = gB
		f = gB
		g = gB
		i = cp
		goto a
	}
	rR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Tv = *(*int32)(unsafe.Add(a, uint32(rR)))
	if 1073741823 < Tv {
		goto fT
	}
	Tw = Tv + -1
	*(*int32)(unsafe.Add(a, uint32(rR))) = Tw
	if Tw != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, rR)
	a = m.M
fT:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jo
	Tx = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < Tx {
		Ty = jo
		goto r2
	}
	*(*int32)(unsafe.Add(a, uint32(jo))) = Tx + 1
	aQy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ty = aQy
r2:
	aH = Fn5541(m, Ty)
	a = m.M
	if aH != 0 {
		goto r3
	}
	jp = 0
	xK = jp
	xL = jp
	xM = jp
	xN = jp
fU:
	c = xK
	h = 256
	d = xL
	e = xM
	f = xN
	g = 0
	i = cp
	goto a
r3:
	rS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Tz = *(*int32)(unsafe.Add(a, uint32(rS)))
	if 1073741823 < Tz {
		goto fV
	}
	TA = Tz + -1
	*(*int32)(unsafe.Add(a, uint32(rS))) = TA
	if TA != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, rS)
	a = m.M
fV:
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rT
	rU = Fn5542(m, rT, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rU
	if rU == rT {
		goto fW
	}
	TB = m.G1
	TC = *(*int32)(unsafe.Add(a, uint32(TB)+uint32(_consts[239])))
	TD = 0
	aQz = *(*int32)(unsafe.Add(a, uint32(TB)+uint32(_consts[51])))
	am = Fn5543(m, rU, aH, TC, TC, TD, aQz)
	a = m.M
	if am == TD {
		goto fW
	}
	rV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aH == rV {
		jq = rV
		goto r4
	}
	aQA = m.G1
	aQB = m.Env.PyDict_SetItemString(m, am, aQA+79663, rV)
	a = m.M
	if aQB < 0 {
		goto N
	}
	aQC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jq = aQC
r4:
	TE = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < TE {
		goto fX
	}
	TF = TE + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = TF
	if TF != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
fX:
	TG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = TG
	rW = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rW
	if rW == TG {
		goto N
	}
	TH = m.G1
	aQD = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[85])))
	aQE = *(*int32)(unsafe.Add(a, uint32(TH)+uint32(_consts[58])))
	aQF = m.Env.PyDict_SetItem(m, rW, aQD, aQE)
	a = m.M
	if aQF < 0 {
		goto N
	}
	TI = m.G1
	aQG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQH = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[240])))
	aQI = *(*int32)(unsafe.Add(a, uint32(TI)+uint32(_consts[218])))
	aQJ = m.Env.PyDict_SetItem(m, aQG, aQH, aQI)
	a = m.M
	if aQJ < 0 {
		goto N
	}
	aQK = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aQL = m.G23
	aQM = m.G1
	TJ = *(*int32)(unsafe.Add(a, uint32(aQM)+uint32(_consts[91])))
	TK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQK != aQL {
		goto r5
	}
	aQN = m.Env.PyDict_SetItem(m, am, TJ, TK)
	a = m.M
	TL = aQN
r6:
	if TL < 0 {
		goto N
	}
	rX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TM = *(*int32)(unsafe.Add(a, uint32(rX)))
	if 1073741823 < TM {
		goto fY
	}
	TN = TM + -1
	*(*int32)(unsafe.Add(a, uint32(rX))) = TN
	if TN != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, rX)
	a = m.M
fY:
	TO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = TO
	aQP = m.G1
	aQQ = *(*int32)(unsafe.Add(a, uint32(aQP)+uint32(_consts[41])))
	rY = Fn5548(m, aQQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rY
	jr = 258
	if rY == TO {
		g7 = jr
		g8 = aH
		g9 = am
		ha = cp
		goto al
	}
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = js
	TP = m.G1
	aQR = *(*int32)(unsafe.Add(a, uint32(TP)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQR
	dN = *(*int32)(unsafe.Add(a, uint32(TP)+uint32(_consts[114])))
	if dN == js {
		lf = js
		lg = jr
		lh = aH
		li = am
		lj = cp
		goto a0
	}
	TQ = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < TQ {
		TR = rY
		goto r7
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = TQ + 1
	aQS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	TR = aQS
r7:
	aQT = m.Env.PyObject_Vectorcall(m, TR, b+68, int32(-2147483648), dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQT
	TS = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < TS {
		goto fZ
	}
	TT = TS + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = TT
	if TT != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
fZ:
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	TU = *(*int32)(unsafe.Add(a, uint32(rZ)))
	if 1073741823 < TU {
		goto f0
	}
	TV = TU + -1
	*(*int32)(unsafe.Add(a, uint32(rZ))) = TV
	if TV != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, rZ)
	a = m.M
f0:
	TW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = TW
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r0 == TW {
		lf = js
		lg = jr
		lh = aH
		li = am
		lj = cp
		goto a0
	}
	aQU = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aQV = m.G23
	aQW = m.G1
	TX = *(*int32)(unsafe.Add(a, uint32(aQW)+uint32(_consts[240])))
	if aQU != aQV {
		goto r8
	}
	aQX = m.Env.PyDict_SetItem(m, am, TX, r0)
	a = m.M
	TY = aQX
r9:
	if TY < 0 {
		g7 = jr
		g8 = aH
		g9 = am
		ha = cp
		goto al
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TZ = *(*int32)(unsafe.Add(a, uint32(r1)))
	if 1073741823 < TZ {
		goto f1
	}
	T1 = TZ + -1
	*(*int32)(unsafe.Add(a, uint32(r1))) = T1
	if T1 != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, r1)
	a = m.M
f1:
	r2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r2
	aQZ = m.G1
	aQ0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQ1 = *(*int32)(unsafe.Add(a, uint32(aQZ)+uint32(_consts[239])))
	r3 = Fn5546(m, aQ0, aQ1, aH, am, r2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r3
	if r3 == r2 {
		goto N
	}
	aQ2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r3)
	a = m.M
	T2 = m.G1
	aQ3 = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[1])))
	aQ4 = *(*int32)(unsafe.Add(a, uint32(T2)+uint32(_consts[239])))
	aQ5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQ6 = m.Env.PyDict_SetItem(m, aQ3, aQ4, aQ5)
	a = m.M
	if aQ6 < 0 {
		goto N
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T3 = *(*int32)(unsafe.Add(a, uint32(r4)))
	if 1073741823 < T3 {
		goto f2
	}
	T4 = T3 + -1
	*(*int32)(unsafe.Add(a, uint32(r4))) = T4
	if T4 != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, r4)
	a = m.M
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	T5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < T5 {
		goto f3
	}
	T6 = T5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = T6
	if T6 != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
f3:
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T7 = *(*int32)(unsafe.Add(a, uint32(r5)))
	if 1073741823 < T7 {
		goto f4
	}
	T8 = T7 + -1
	*(*int32)(unsafe.Add(a, uint32(r5))) = T8
	if T8 != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, r5)
	a = m.M
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	T9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < T9 {
		goto f5
	}
	Ua = T9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = Ua
	if Ua != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
f5:
	aQ7 = m.G1
	aQ8 = *(*int32)(unsafe.Add(a, uint32(aQ7)+uint32(_consts[236])))
	fo = Fn5548(m, aQ8)
	a = m.M
	if fo != 0 {
		goto sa
	}
	jt = 0
	kT = jt
	kU = jt
	kV = jt
	kW = jt
	kX = cp
a9:
	c = kT
	h = 261
	d = kU
	e = kV
	f = kW
	g = 0
	i = kX
	goto a
fW:
	xJ = 0
	xK = xJ
	xL = xJ
	xM = aH
	xN = xJ
	goto fU
N:
	amj = 0
	xK = amj
	xL = amj
	xM = aH
	xN = am
	goto fU
r5:
	aQO = m.Env.PyObject_SetItem(m, am, TJ, TK)
	a = m.M
	TL = aQO
	goto r6
r8:
	aQY = m.Env.PyObject_SetItem(m, am, TX, r0)
	a = m.M
	TY = aQY
	goto r9
sa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fo
	fp = 1
	Ub = m.Env.PyTuple_FromArray(m, b+64, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Ub
	if Ub == 0 {
		r6 = 0
		kT = r6
		kU = r6
		kV = fo
		kW = r6
		kX = fp
		goto a9
	}
	Uc = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < Uc {
		goto f6
	}
	Ud = Uc + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = Ud
	if Ud != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
f6:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ue = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < Ue {
		goto sb
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = Ue + 1
sb:
	bH = Fn5541(m, dO)
	a = m.M
	if bH == 0 {
		r7 = 0
		kT = r7
		kU = r7
		kV = dO
		kW = r7
		kX = fp
		goto a9
	}
	Uf = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < Uf {
		goto f7
	}
	Ug = Uf + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = Ug
	if Ug != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
f7:
	dP = Fn5542(m, 0, bH)
	a = m.M
	if dP == 0 {
		ju = 0
		c = ju
		h = 261
		d = ju
		e = ju
		f = bH
		g = ju
		i = fp
		goto a
	}
	Uh = m.G1
	Ui = *(*int32)(unsafe.Add(a, uint32(Uh)+uint32(_consts[242])))
	Uj = 0
	aQ9 = *(*int32)(unsafe.Add(a, uint32(Uh)+uint32(_consts[51])))
	r8 = Fn5543(m, dP, bH, Ui, Ui, Uj, aQ9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r8
	if r8 == Uj {
		goto aA
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bH == r9 {
		jv = r9
		goto sc
	}
	aRa = m.G1
	aRb = m.Env.PyDict_SetItemString(m, r8, aRa+79663, r9)
	a = m.M
	if aRb < 0 {
		goto aA
	}
	aRc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jv = aRc
sc:
	Uk = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < Uk {
		goto f8
	}
	Ul = Uk + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = Ul
	if Ul != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
f8:
	sa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sa
	aRd = m.G1
	aRe = *(*int32)(unsafe.Add(a, uint32(aRd)+uint32(_consts[242])))
	aRf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sb = Fn5546(m, dP, aRe, bH, aRf, sa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sb
	if sb == sa {
		goto aA
	}
	aRg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sb)
	a = m.M
	Um = m.G1
	aRh = *(*int32)(unsafe.Add(a, uint32(Um)+uint32(_consts[1])))
	aRi = *(*int32)(unsafe.Add(a, uint32(Um)+uint32(_consts[242])))
	aRj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aRk = m.Env.PyDict_SetItem(m, aRh, aRi, aRj)
	a = m.M
	if aRk < 0 {
		goto aA
	}
	sc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Un = *(*int32)(unsafe.Add(a, uint32(sc)))
	if 1073741823 < Un {
		goto f9
	}
	Uo = Un + -1
	*(*int32)(unsafe.Add(a, uint32(sc))) = Uo
	if Uo != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, sc)
	a = m.M
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	sd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Up = *(*int32)(unsafe.Add(a, uint32(sd)))
	if 1073741823 < Up {
		goto ga
	}
	Uq = Up + -1
	*(*int32)(unsafe.Add(a, uint32(sd))) = Uq
	if Uq != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, sd)
	a = m.M
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Ur = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < Ur {
		goto gb
	}
	Us = Ur + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = Us
	if Us != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
gb:
	Ut = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < Ut {
		goto gc
	}
	Uu = Ut + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = Uu
	if Uu != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
gc:
	bZ = 265
	aRl = m.G1
	aRm = *(*int32)(unsafe.Add(a, uint32(aRl)+uint32(_consts[80])))
	fq = Fn5548(m, aRm)
	a = m.M
	if fq == 0 {
		bx = bZ
		by = fp
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fq
	a6 = 1
	ar = m.Env.PyTuple_FromArray(m, b+64, a6)
	a = m.M
	if ar != 0 {
		goto sd
	}
	jw = 0
	c = jw
	h = bZ
	d = jw
	e = jw
	f = fq
	g = jw
	i = a6
	goto a
aA:
	ami = 0
	kT = ami
	kU = ami
	kV = dP
	kW = bH
	kX = fp
	goto a9
r:
	xI = 0
	s = xI
	t = bx
	u = xI
	v = xI
	w = by
	goto c
sd:
	Uv = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < Uv {
		goto gd
	}
	Uw = Uv + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = Uw
	if Uw != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
gd:
	Ux = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Ux {
		goto se
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = Ux + 1
se:
	Uy = Fn5541(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Uy
	if Uy == 0 {
		se = 0
		c = se
		h = bZ
		d = se
		e = ar
		f = ar
		g = se
		i = a6
		goto a
	}
	Uz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Uz {
		goto ge
	}
	UA = Uz + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = UA
	if UA != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ge:
	aRn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN = Fn5542(m, 0, aRn)
	a = m.M
	if aN == 0 {
		UB = 0
		s = UB
		t = bZ
		u = UB
		v = ar
		w = a6
		goto c
	}
	UC = m.G1
	aRo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	UD = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[243])))
	UE = 0
	aRp = *(*int32)(unsafe.Add(a, uint32(UC)+uint32(_consts[51])))
	sf = Fn5543(m, aN, aRo, UD, UD, UE, aRp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sf
	if sf == UE {
		goto gf
	}
	aRq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aRq == ar {
		goto sf
	}
	aRr = m.G1
	aRs = m.Env.PyDict_SetItemString(m, sf, aRr+79663, ar)
	a = m.M
	if aRs < 0 {
		goto gf
	}
sf:
	UF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < UF {
		goto gg
	}
	UG = UF + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = UG
	if UG != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
gg:
	bI = m.Env.PyDict_New(m)
	a = m.M
	if bI != 0 {
		goto sg
	}
	D = bZ
	E = 0
	F = aN
	G = a6
	goto f
gf:
	xH = 0
	c = xH
	h = bZ
	d = xH
	e = ar
	f = aN
	g = xH
	i = a6
	goto a
sg:
	UH = m.G1
	aRt = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[97])))
	aRu = *(*int32)(unsafe.Add(a, uint32(UH)+uint32(_consts[86])))
	aRv = m.Env.PyDict_SetItem(m, bI, aRt, aRu)
	a = m.M
	if aRv < 0 {
		goto aB
	}
	UI = m.G1
	aRw = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[237])))
	aRx = *(*int32)(unsafe.Add(a, uint32(UI)+uint32(_consts[244])))
	aRy = m.Env.PyDict_SetItem(m, bI, aRw, aRx)
	a = m.M
	if aRy < 0 {
		goto aB
	}
	UJ = m.G1
	aRz = *(*int32)(unsafe.Add(a, uint32(UJ)+uint32(_consts[179])))
	aRA = *(*int32)(unsafe.Add(a, uint32(UJ)+uint32(_consts[123])))
	aRB = m.Env.PyDict_SetItem(m, bI, aRz, aRA)
	a = m.M
	if aRB < 0 {
		goto aB
	}
	sg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aRC = *(*int32)(unsafe.Add(a, uint32(sg)+4))
	aRD = m.G23
	aRE = m.G1
	UK = *(*int32)(unsafe.Add(a, uint32(aRE)+uint32(_consts[91])))
	if aRC != aRD {
		goto sh
	}
	aRF = m.Env.PyDict_SetItem(m, sg, UK, bI)
	a = m.M
	UL = aRF
si:
	if UL < 0 {
		goto aB
	}
	UM = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < UM {
		goto gh
	}
	UN = UM + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = UN
	if UN != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
gh:
	sh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aRH = *(*int32)(unsafe.Add(a, uint32(sh)+4))
	aRI = m.G23
	aRJ = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(aRJ)+uint32(_consts[97])))
	if aRH != aRI {
		goto sj
	}
	aRK = m.G5
	aRL = m.Env.PyDict_SetItem(m, sh, UO, aRK)
	a = m.M
	UP = aRL
sk:
	UQ = 0
	if UQ <= UP {
		goto sl
	}
	D = 266
	E = UQ
	F = aN
	G = a6
	goto f
aB:
	xG = 0
	c = xG
	h = bZ
	d = xG
	e = bI
	f = aN
	g = xG
	i = a6
	goto a
sh:
	aRG = m.Env.PyObject_SetItem(m, sg, UK, bI)
	a = m.M
	UL = aRG
	goto si
sj:
	aRM = m.G5
	aRN = m.Env.PyObject_SetItem(m, sh, UO, aRM)
	a = m.M
	UP = aRN
	goto sk
sl:
	si = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aRO = *(*int32)(unsafe.Add(a, uint32(si)+4))
	aRP = m.G23
	aRQ = m.G1
	UR = *(*int32)(unsafe.Add(a, uint32(aRQ)+uint32(_consts[179])))
	if aRO != aRP {
		goto sm
	}
	aRR = m.G5
	aRS = m.Env.PyDict_SetItem(m, si, UR, aRR)
	a = m.M
	US = aRS
sn:
	UT = 0
	if UT <= US {
		goto so
	}
	D = 268
	E = UT
	F = aN
	G = a6
	goto f
sm:
	aRT = m.G5
	aRU = m.Env.PyObject_SetItem(m, si, UR, aRT)
	a = m.M
	US = aRU
	goto sn
so:
	aRV = m.G1
	aRW = *(*int32)(unsafe.Add(a, uint32(aRV)+uint32(_consts[243])))
	aRX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aRY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	UU = 0
	dQ = Fn5546(m, aN, aRW, aRX, aRY, UU)
	a = m.M
	if dQ == UU {
		hF = bZ
		hG = aN
		hH = a6
		goto ad
	}
	aRZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dQ)
	a = m.M
	UV = m.G1
	aR0 = *(*int32)(unsafe.Add(a, uint32(UV)+uint32(_consts[1])))
	aR1 = *(*int32)(unsafe.Add(a, uint32(UV)+uint32(_consts[243])))
	aR2 = m.Env.PyDict_SetItem(m, aR0, aR1, dQ)
	a = m.M
	if !(0 <= aR2) {
		sj = 0
		c = sj
		h = bZ
		d = sj
		e = dQ
		f = aN
		g = sj
		i = a6
		goto a
	}
	UW = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < UW {
		goto gi
	}
	UX = UW + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = UX
	if UX != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
gi:
	sk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	UY = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < UY {
		goto gj
	}
	UZ = UY + -1
	*(*int32)(unsafe.Add(a, uint32(sk))) = UZ
	if UZ != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, sk)
	a = m.M
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	U0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < U0 {
		goto gk
	}
	U1 = U0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = U1
	if U1 != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
gk:
	sl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U2 = *(*int32)(unsafe.Add(a, uint32(sl)))
	if 1073741823 < U2 {
		goto gl
	}
	U3 = U2 + -1
	*(*int32)(unsafe.Add(a, uint32(sl))) = U3
	if U3 != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, sl)
	a = m.M
gl:
	U4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U4
	aR3 = m.G1
	aR4 = *(*int32)(unsafe.Add(a, uint32(aR3)+uint32(_consts[80])))
	sm = Fn5548(m, aR4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sm
	cq = 271
	if sm == U4 {
		bx = cq
		by = a6
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sm
	az = 1
	a7 = m.Env.PyTuple_FromArray(m, b+64, az)
	a = m.M
	if a7 == 0 {
		bx = cq
		by = az
		goto r
	}
	sn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U5 = *(*int32)(unsafe.Add(a, uint32(sn)))
	if 1073741823 < U5 {
		goto gm
	}
	U6 = U5 + -1
	*(*int32)(unsafe.Add(a, uint32(sn))) = U6
	if U6 != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, sn)
	a = m.M
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	U7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < U7 {
		U8 = a7
		goto sp
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = U7 + 1
	aR5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U8 = aR5
sp:
	U9 = Fn5541(m, U8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = U9
	if U9 == 0 {
		goto ba
	}
	so = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Va = *(*int32)(unsafe.Add(a, uint32(so)))
	if 1073741823 < Va {
		goto gn
	}
	Vb = Va + -1
	*(*int32)(unsafe.Add(a, uint32(so))) = Vb
	if Vb != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, so)
	a = m.M
gn:
	sp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sp
	aR6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sq = Fn5542(m, sp, aR6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sq
	if sq == sp {
		goto ba
	}
	Vc = m.G1
	aR7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Vd = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[245])))
	Ve = 0
	aR8 = *(*int32)(unsafe.Add(a, uint32(Vc)+uint32(_consts[51])))
	x = Fn5543(m, sq, aR7, Vd, Vd, Ve, aR8)
	a = m.M
	if x == Ve {
		goto ba
	}
	aR9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aR9 == a7 {
		goto gp
	}
	aSa = m.G1
	aSb = m.Env.PyDict_SetItemString(m, x, aSa+79663, a7)
	a = m.M
	if 0 <= aSb {
		goto gp
	}
	sr = 0
	c = sr
	h = cq
	d = sr
	e = x
	f = a7
	g = sr
	i = az
	goto a
ba:
	kS = 0
	c = kS
	h = cq
	d = kS
	e = kS
	f = a7
	g = kS
	i = az
	goto a
gp:
	Vf = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Vf {
		goto gq
	}
	Vg = Vf + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = Vg
	if Vg != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
gq:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		D = cq
		E = x
		F = 0
		G = az
		goto f
	}
	Vh = m.G1
	aSc = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[246])))
	aSd = *(*int32)(unsafe.Add(a, uint32(Vh)+uint32(_consts[86])))
	aSe = m.Env.PyDict_SetItem(m, aO, aSc, aSd)
	a = m.M
	if aSe < 0 {
		goto O
	}
	Vi = m.G1
	aSf = *(*int32)(unsafe.Add(a, uint32(Vi)+uint32(_consts[247])))
	aSg = *(*int32)(unsafe.Add(a, uint32(Vi)+uint32(_consts[86])))
	aSh = m.Env.PyDict_SetItem(m, aO, aSf, aSg)
	a = m.M
	if aSh < 0 {
		goto O
	}
	Vj = m.G1
	aSi = *(*int32)(unsafe.Add(a, uint32(Vj)+uint32(_consts[248])))
	aSj = *(*int32)(unsafe.Add(a, uint32(Vj)+uint32(_consts[249])))
	aSk = m.Env.PyDict_SetItem(m, aO, aSi, aSj)
	a = m.M
	if aSk < 0 {
		goto O
	}
	Vk = m.G1
	aSl = *(*int32)(unsafe.Add(a, uint32(Vk)+uint32(_consts[250])))
	aSm = *(*int32)(unsafe.Add(a, uint32(Vk)+uint32(_consts[251])))
	aSn = m.Env.PyDict_SetItem(m, aO, aSl, aSm)
	a = m.M
	if aSn < 0 {
		goto O
	}
	Vl = m.G1
	aSo = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[97])))
	aSp = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[86])))
	aSq = m.Env.PyDict_SetItem(m, aO, aSo, aSp)
	a = m.M
	if aSq < 0 {
		goto O
	}
	Vm = m.G1
	aSr = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[252])))
	aSs = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[253])))
	aSt = m.Env.PyDict_SetItem(m, aO, aSr, aSs)
	a = m.M
	if aSt < 0 {
		goto O
	}
	aSu = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aSv = m.G23
	aSw = m.G1
	Vn = *(*int32)(unsafe.Add(a, uint32(aSw)+uint32(_consts[91])))
	if aSu != aSv {
		goto sq
	}
	aSx = m.Env.PyDict_SetItem(m, x, Vn, aO)
	a = m.M
	Vo = aSx
sr:
	if Vo < 0 {
		goto O
	}
	Vp = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Vp {
		goto gr
	}
	Vq = Vp + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = Vq
	if Vq != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
gr:
	aSz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aSA = m.G23
	aSB = m.G1
	Vr = *(*int32)(unsafe.Add(a, uint32(aSB)+uint32(_consts[246])))
	if aSz != aSA {
		goto ss
	}
	aSC = m.G5
	aSD = m.Env.PyDict_SetItem(m, x, Vr, aSC)
	a = m.M
	Vs = aSD
st:
	Vt = 0
	if Vt <= Vs {
		goto su
	}
	D = 272
	E = x
	F = Vt
	G = az
	goto f
O:
	xF = 0
	c = xF
	h = cq
	d = xF
	e = x
	f = aO
	g = xF
	i = az
	goto a
sq:
	aSy = m.Env.PyObject_SetItem(m, x, Vn, aO)
	a = m.M
	Vo = aSy
	goto sr
ss:
	aSE = m.G5
	aSF = m.Env.PyObject_SetItem(m, x, Vr, aSE)
	a = m.M
	Vs = aSF
	goto st
su:
	aSG = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aSH = m.G23
	aSI = m.G1
	Vu = *(*int32)(unsafe.Add(a, uint32(aSI)+uint32(_consts[247])))
	if aSG != aSH {
		goto sv
	}
	aSJ = m.G5
	aSK = m.Env.PyDict_SetItem(m, x, Vu, aSJ)
	a = m.M
	Vv = aSK
sw:
	Vw = 0
	if Vw <= Vv {
		goto sx
	}
	D = 273
	E = x
	F = Vw
	G = az
	goto f
sv:
	aSL = m.G5
	aSM = m.Env.PyObject_SetItem(m, x, Vu, aSL)
	a = m.M
	Vv = aSM
	goto sw
sx:
	aSN = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aSO = m.G23
	aSP = m.G1
	Vx = *(*int32)(unsafe.Add(a, uint32(aSP)+uint32(_consts[248])))
	if aSN != aSO {
		goto sy
	}
	aSQ = m.G5
	aSR = m.Env.PyDict_SetItem(m, x, Vx, aSQ)
	a = m.M
	Vy = aSR
sz:
	Vz = 0
	if Vz <= Vy {
		goto sA
	}
	D = 274
	E = x
	F = Vz
	G = az
	goto f
sy:
	aSS = m.G5
	aST = m.Env.PyObject_SetItem(m, x, Vx, aSS)
	a = m.M
	Vy = aST
	goto sz
sA:
	aSU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aSV = m.G23
	aSW = m.G1
	VA = *(*int32)(unsafe.Add(a, uint32(aSW)+uint32(_consts[250])))
	if aSU != aSV {
		goto sB
	}
	aSX = m.G5
	aSY = m.Env.PyDict_SetItem(m, x, VA, aSX)
	a = m.M
	VB = aSY
sC:
	VC = 0
	if VC <= VB {
		goto sD
	}
	D = 275
	E = x
	F = VC
	G = az
	goto f
sB:
	aSZ = m.G5
	aS0 = m.Env.PyObject_SetItem(m, x, VA, aSZ)
	a = m.M
	VB = aS0
	goto sC
sD:
	aS1 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aS2 = m.G23
	aS3 = m.G1
	VD = *(*int32)(unsafe.Add(a, uint32(aS3)+uint32(_consts[97])))
	if aS1 != aS2 {
		goto sE
	}
	aS4 = m.G5
	aS5 = m.Env.PyDict_SetItem(m, x, VD, aS4)
	a = m.M
	VE = aS5
sF:
	VF = 0
	if VF <= VE {
		goto sG
	}
	D = 276
	E = x
	F = VF
	G = az
	goto f
sE:
	aS6 = m.G5
	aS7 = m.Env.PyObject_SetItem(m, x, VD, aS6)
	a = m.M
	VE = aS7
	goto sF
sG:
	aS8 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aS9 = m.G23
	aTa = m.G1
	VG = *(*int32)(unsafe.Add(a, uint32(aTa)+uint32(_consts[252])))
	if aS8 != aS9 {
		goto sH
	}
	aTb = m.G5
	aTc = m.Env.PyDict_SetItem(m, x, VG, aTb)
	a = m.M
	VH = aTc
sI:
	VI = 0
	if VI <= VH {
		goto sJ
	}
	D = 277
	E = x
	F = VI
	G = az
	goto f
sH:
	aTd = m.G5
	aTe = m.Env.PyObject_SetItem(m, x, VG, aTd)
	a = m.M
	VH = aTe
	goto sI
sJ:
	aTf = m.G1
	aTg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aTh = *(*int32)(unsafe.Add(a, uint32(aTf)+uint32(_consts[245])))
	aTi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dR = Fn5546(m, aTg, aTh, aTi, x, 0)
	a = m.M
	if dR == 0 {
		VJ = 0
		s = VJ
		t = cq
		u = VJ
		v = x
		w = az
		goto c
	}
	aTj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dR)
	a = m.M
	VK = m.G1
	aTk = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[1])))
	aTl = *(*int32)(unsafe.Add(a, uint32(VK)+uint32(_consts[245])))
	aTm = m.Env.PyDict_SetItem(m, aTk, aTl, dR)
	a = m.M
	if !(0 <= aTm) {
		ss = 0
		c = ss
		h = cq
		d = ss
		e = x
		f = dR
		g = ss
		i = az
		goto a
	}
	VL = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < VL {
		goto gs
	}
	VM = VL + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = VM
	if VM != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
gs:
	VN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < VN {
		goto gt
	}
	VO = VN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = VO
	if VO != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
gt:
	st = *(*int32)(unsafe.Add(a, uint32(b)+56))
	VP = *(*int32)(unsafe.Add(a, uint32(st)))
	if 1073741823 < VP {
		goto gu
	}
	VQ = VP + -1
	*(*int32)(unsafe.Add(a, uint32(st))) = VQ
	if VQ != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, st)
	a = m.M
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	su = *(*int32)(unsafe.Add(a, uint32(b)+40))
	VR = *(*int32)(unsafe.Add(a, uint32(su)))
	if 1073741823 < VR {
		goto gv
	}
	VS = VR + -1
	*(*int32)(unsafe.Add(a, uint32(su))) = VS
	if VS != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, su)
	a = m.M
gv:
	VT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = VT
	aTn = m.G1
	aTo = *(*int32)(unsafe.Add(a, uint32(aTn)+uint32(_consts[80])))
	sv = Fn5548(m, aTo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sv
	if sv == VT {
		amh = az
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sv
	dS = 1
	VU = m.Env.PyTuple_FromArray(m, b+64, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = VU
	if VU == 0 {
		amh = dS
		goto gw
	}
	sw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	VV = *(*int32)(unsafe.Add(a, uint32(sw)))
	if 1073741823 < VV {
		goto gx
	}
	VW = VV + -1
	*(*int32)(unsafe.Add(a, uint32(sw))) = VW
	if VW != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, sw)
	a = m.M
gx:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jx
	VX = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < VX {
		VY = jx
		goto sK
	}
	*(*int32)(unsafe.Add(a, uint32(jx))) = VX + 1
	aTp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	VY = aTp
sK:
	aP = Fn5541(m, VY)
	a = m.M
	if aP != 0 {
		goto sL
	}
	jy = 0
	xB = jy
	xC = jy
	xD = jy
	xE = jy
gy:
	c = xB
	h = 280
	d = xC
	e = xD
	f = xE
	g = 0
	i = dS
	goto a
gw:
	g6 = 0
	c = g6
	h = 280
	d = g6
	e = g6
	f = g6
	g = g6
	i = amh
	goto a
sL:
	sx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	VZ = *(*int32)(unsafe.Add(a, uint32(sx)))
	if 1073741823 < VZ {
		goto gz
	}
	V0 = VZ + -1
	*(*int32)(unsafe.Add(a, uint32(sx))) = V0
	if V0 != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, sx)
	a = m.M
gz:
	sy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sy
	sz = Fn5542(m, sy, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sz
	if sz == sy {
		goto gA
	}
	V1 = m.G1
	V2 = *(*int32)(unsafe.Add(a, uint32(V1)+uint32(_consts[254])))
	V3 = 0
	aTq = *(*int32)(unsafe.Add(a, uint32(V1)+uint32(_consts[51])))
	T = Fn5543(m, sz, aP, V2, V2, V3, aTq)
	a = m.M
	if T == V3 {
		goto gA
	}
	sA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aP == sA {
		jz = sA
		goto sM
	}
	aTr = m.G1
	aTs = m.Env.PyDict_SetItemString(m, T, aTr+79663, sA)
	a = m.M
	if aTs < 0 {
		goto A
	}
	aTt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jz = aTt
sM:
	V4 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < V4 {
		goto gB
	}
	V5 = V4 + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = V5
	if V5 != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
gB:
	V6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V6
	sB = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sB
	if sB == V6 {
		goto A
	}
	V7 = m.G1
	aTu = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[97])))
	aTv = *(*int32)(unsafe.Add(a, uint32(V7)+uint32(_consts[58])))
	aTw = m.Env.PyDict_SetItem(m, sB, aTu, aTv)
	a = m.M
	if aTw < 0 {
		goto A
	}
	V8 = m.G1
	aTx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aTy = *(*int32)(unsafe.Add(a, uint32(V8)+uint32(_consts[225])))
	aTz = *(*int32)(unsafe.Add(a, uint32(V8)+uint32(_consts[255])))
	aTA = m.Env.PyDict_SetItem(m, aTx, aTy, aTz)
	a = m.M
	if aTA < 0 {
		goto A
	}
	V9 = m.G1
	aTB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aTC = *(*int32)(unsafe.Add(a, uint32(V9)+uint32(_consts[237])))
	aTD = *(*int32)(unsafe.Add(a, uint32(V9)+uint32(_consts[238])))
	aTE = m.Env.PyDict_SetItem(m, aTB, aTC, aTD)
	a = m.M
	if aTE < 0 {
		goto A
	}
	Wa = m.G1
	aTF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aTG = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[256])))
	aTH = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[257])))
	aTI = m.Env.PyDict_SetItem(m, aTF, aTG, aTH)
	a = m.M
	if aTI < 0 {
		goto A
	}
	aTJ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aTK = m.G23
	aTL = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(aTL)+uint32(_consts[91])))
	Wc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aTJ != aTK {
		goto sN
	}
	aTM = m.Env.PyDict_SetItem(m, T, Wb, Wc)
	a = m.M
	Wd = aTM
sO:
	if Wd < 0 {
		goto A
	}
	sC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	We = *(*int32)(unsafe.Add(a, uint32(sC)))
	if 1073741823 < We {
		goto gC
	}
	Wf = We + -1
	*(*int32)(unsafe.Add(a, uint32(sC))) = Wf
	if Wf != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, sC)
	a = m.M
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aTO = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aTP = m.G23
	aTQ = m.G1
	Wg = *(*int32)(unsafe.Add(a, uint32(aTQ)+uint32(_consts[225])))
	if aTO != aTP {
		goto sP
	}
	aTR = m.G5
	aTS = m.Env.PyDict_SetItem(m, T, Wg, aTR)
	a = m.M
	Wh = aTS
sQ:
	Wi = 0
	if Wi <= Wh {
		goto sR
	}
	K = 282
	L = aP
	N = T
	O = Wi
	P = dS
	goto g
gA:
	xA = 0
	xB = xA
	xC = xA
	xD = aP
	xE = xA
	goto gy
A:
	amg = 0
	xB = amg
	xC = amg
	xD = aP
	xE = T
	goto gy
sN:
	aTN = m.Env.PyObject_SetItem(m, T, Wb, Wc)
	a = m.M
	Wd = aTN
	goto sO
sP:
	aTT = m.G5
	aTU = m.Env.PyObject_SetItem(m, T, Wg, aTT)
	a = m.M
	Wh = aTU
	goto sQ
sR:
	aTV = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aTW = m.G23
	aTX = m.G1
	Wj = *(*int32)(unsafe.Add(a, uint32(aTX)+uint32(_consts[237])))
	if aTV != aTW {
		goto sS
	}
	aTY = m.G5
	aTZ = m.Env.PyDict_SetItem(m, T, Wj, aTY)
	a = m.M
	Wk = aTZ
sT:
	Wl = 0
	if Wl <= Wk {
		goto sU
	}
	K = 283
	L = aP
	N = T
	O = Wl
	P = dS
	goto g
sS:
	aT0 = m.G5
	aT1 = m.Env.PyObject_SetItem(m, T, Wj, aT0)
	a = m.M
	Wk = aT1
	goto sT
sU:
	aT2 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aT3 = m.G23
	aT4 = m.G1
	Wm = *(*int32)(unsafe.Add(a, uint32(aT4)+uint32(_consts[256])))
	if aT2 != aT3 {
		goto sV
	}
	aT5 = m.G5
	aT6 = m.Env.PyDict_SetItem(m, T, Wm, aT5)
	a = m.M
	Wn = aT6
sW:
	Wo = 0
	if Wo <= Wn {
		goto sX
	}
	K = 284
	L = aP
	N = T
	O = Wo
	P = dS
	goto g
sV:
	aT7 = m.G5
	aT8 = m.Env.PyObject_SetItem(m, T, Wm, aT7)
	a = m.M
	Wn = aT8
	goto sW
sX:
	aT9 = m.G1
	aUa = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUb = *(*int32)(unsafe.Add(a, uint32(aT9)+uint32(_consts[254])))
	Wp = 0
	sD = Fn5546(m, aUa, aUb, aP, T, Wp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sD
	if sD == Wp {
		goto A
	}
	aUc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sD)
	a = m.M
	Wq = m.G1
	aUd = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[1])))
	aUe = *(*int32)(unsafe.Add(a, uint32(Wq)+uint32(_consts[254])))
	aUf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aUg = m.Env.PyDict_SetItem(m, aUd, aUe, aUf)
	a = m.M
	if aUg < 0 {
		goto A
	}
	sE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Wr = *(*int32)(unsafe.Add(a, uint32(sE)))
	if 1073741823 < Wr {
		goto gD
	}
	Ws = Wr + -1
	*(*int32)(unsafe.Add(a, uint32(sE))) = Ws
	if Ws != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, sE)
	a = m.M
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Wt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < Wt {
		goto gE
	}
	Wu = Wt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = Wu
	if Wu != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
gE:
	sF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Wv = *(*int32)(unsafe.Add(a, uint32(sF)))
	if 1073741823 < Wv {
		goto gF
	}
	Ww = Wv + -1
	*(*int32)(unsafe.Add(a, uint32(sF))) = Ww
	if Ww != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, sF)
	a = m.M
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Wx = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < Wx {
		goto gG
	}
	Wy = Wx + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = Wy
	if Wy != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
gG:
	aUh = m.G1
	aUi = *(*int32)(unsafe.Add(a, uint32(aUh)+uint32(_consts[80])))
	fr = Fn5548(m, aUi)
	a = m.M
	if fr != 0 {
		goto sY
	}
	jA = 0
	kN = jA
	kO = jA
	kP = jA
	kQ = jA
	kR = dS
bb:
	c = kN
	h = 287
	d = kO
	e = kP
	f = kQ
	g = 0
	i = kR
	goto a
sY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fr
	af = 1
	Wz = m.Env.PyTuple_FromArray(m, b+64, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Wz
	if Wz == 0 {
		sG = 0
		kN = sG
		kO = sG
		kP = fr
		kQ = sG
		kR = af
		goto bb
	}
	WA = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < WA {
		goto gH
	}
	WB = WA + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = WB
	if WB != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
gH:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	WC = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < WC {
		goto sZ
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = WC + 1
sZ:
	U = Fn5541(m, dT)
	a = m.M
	if U == 0 {
		sH = 0
		kN = sH
		kO = sH
		kP = dT
		kQ = sH
		kR = af
		goto bb
	}
	WD = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < WD {
		goto gI
	}
	WE = WD + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = WE
	if WE != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
gI:
	aa = Fn5542(m, 0, U)
	a = m.M
	if aa == 0 {
		jB = 0
		c = jB
		h = 287
		d = jB
		e = jB
		f = U
		g = jB
		i = af
		goto a
	}
	WF = m.G1
	WG = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[258])))
	WH = 0
	aUj = *(*int32)(unsafe.Add(a, uint32(WF)+uint32(_consts[51])))
	sI = Fn5543(m, aa, U, WG, WG, WH, aUj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sI
	if sI == WH {
		goto h
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U == sJ {
		jC = sJ
		goto s0
	}
	aUk = m.G1
	aUl = m.Env.PyDict_SetItemString(m, sI, aUk+79663, sJ)
	a = m.M
	if aUl < 0 {
		goto h
	}
	aUm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jC = aUm
s0:
	WI = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < WI {
		goto gJ
	}
	WJ = WI + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = WJ
	if WJ != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
gJ:
	WK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = WK
	sK = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sK
	if sK == WK {
		goto h
	}
	WL = m.G1
	aUn = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[259])))
	aUo = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[180])))
	aUp = m.Env.PyDict_SetItem(m, sK, aUn, aUo)
	a = m.M
	if aUp < 0 {
		goto h
	}
	WM = m.G1
	aUq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUr = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[96])))
	aUs = *(*int32)(unsafe.Add(a, uint32(WM)+uint32(_consts[86])))
	aUt = m.Env.PyDict_SetItem(m, aUq, aUr, aUs)
	a = m.M
	if aUt < 0 {
		goto h
	}
	WN = m.G1
	aUu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUv = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[97])))
	aUw = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[86])))
	aUx = m.Env.PyDict_SetItem(m, aUu, aUv, aUw)
	a = m.M
	if aUx < 0 {
		goto h
	}
	WO = m.G1
	aUy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUz = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[194])))
	aUA = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[195])))
	aUB = m.Env.PyDict_SetItem(m, aUy, aUz, aUA)
	a = m.M
	if aUB < 0 {
		goto h
	}
	WP = m.G1
	aUC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUD = *(*int32)(unsafe.Add(a, uint32(WP)+uint32(_consts[247])))
	aUE = *(*int32)(unsafe.Add(a, uint32(WP)+uint32(_consts[86])))
	aUF = m.Env.PyDict_SetItem(m, aUC, aUD, aUE)
	a = m.M
	if aUF < 0 {
		goto h
	}
	WQ = m.G1
	aUG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUH = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[248])))
	aUI = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[260])))
	aUJ = m.Env.PyDict_SetItem(m, aUG, aUH, aUI)
	a = m.M
	if aUJ < 0 {
		goto h
	}
	WR = m.G1
	aUK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUL = *(*int32)(unsafe.Add(a, uint32(WR)+uint32(_consts[250])))
	aUM = *(*int32)(unsafe.Add(a, uint32(WR)+uint32(_consts[261])))
	aUN = m.Env.PyDict_SetItem(m, aUK, aUL, aUM)
	a = m.M
	if aUN < 0 {
		goto h
	}
	WS = m.G1
	aUO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUP = *(*int32)(unsafe.Add(a, uint32(WS)+uint32(_consts[262])))
	aUQ = *(*int32)(unsafe.Add(a, uint32(WS)+uint32(_consts[263])))
	aUR = m.Env.PyDict_SetItem(m, aUO, aUP, aUQ)
	a = m.M
	if aUR < 0 {
		goto h
	}
	WT = m.G1
	aUS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUT = *(*int32)(unsafe.Add(a, uint32(WT)+uint32(_consts[264])))
	aUU = *(*int32)(unsafe.Add(a, uint32(WT)+uint32(_consts[265])))
	aUV = m.Env.PyDict_SetItem(m, aUS, aUT, aUU)
	a = m.M
	if aUV < 0 {
		goto h
	}
	WU = m.G1
	aUW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUX = *(*int32)(unsafe.Add(a, uint32(WU)+uint32(_consts[47])))
	aUY = *(*int32)(unsafe.Add(a, uint32(WU)+uint32(_consts[123])))
	aUZ = m.Env.PyDict_SetItem(m, aUW, aUX, aUY)
	a = m.M
	if aUZ < 0 {
		goto h
	}
	WV = m.G1
	aU0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aU1 = *(*int32)(unsafe.Add(a, uint32(WV)+uint32(_consts[266])))
	aU2 = *(*int32)(unsafe.Add(a, uint32(WV)+uint32(_consts[267])))
	aU3 = m.Env.PyDict_SetItem(m, aU0, aU1, aU2)
	a = m.M
	if aU3 < 0 {
		goto h
	}
	WW = m.G1
	aU4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aU5 = *(*int32)(unsafe.Add(a, uint32(WW)+uint32(_consts[268])))
	aU6 = *(*int32)(unsafe.Add(a, uint32(WW)+uint32(_consts[269])))
	aU7 = m.Env.PyDict_SetItem(m, aU4, aU5, aU6)
	a = m.M
	if aU7 < 0 {
		goto h
	}
	sL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aU8 = *(*int32)(unsafe.Add(a, uint32(sL)+4))
	aU9 = m.G23
	aVa = m.G1
	WX = *(*int32)(unsafe.Add(a, uint32(aVa)+uint32(_consts[91])))
	WY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aU8 != aU9 {
		goto s1
	}
	aVb = m.Env.PyDict_SetItem(m, sL, WX, WY)
	a = m.M
	WZ = aVb
s2:
	if WZ < 0 {
		goto h
	}
	sM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	W0 = *(*int32)(unsafe.Add(a, uint32(sM)))
	if 1073741823 < W0 {
		goto gK
	}
	W1 = W0 + -1
	*(*int32)(unsafe.Add(a, uint32(sM))) = W1
	if W1 != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, sM)
	a = m.M
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	sN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVd = *(*int32)(unsafe.Add(a, uint32(sN)+4))
	aVe = m.G23
	aVf = m.G1
	W2 = *(*int32)(unsafe.Add(a, uint32(aVf)+uint32(_consts[259])))
	if aVd != aVe {
		goto s3
	}
	aVg = m.G5
	aVh = m.Env.PyDict_SetItem(m, sN, W2, aVg)
	a = m.M
	W3 = aVh
s4:
	W4 = 0
	if W4 <= W3 {
		goto s5
	}
	K = 288
	L = aa
	N = U
	O = W4
	P = af
	goto g
h:
	amf = 0
	kN = amf
	kO = amf
	kP = aa
	kQ = U
	kR = af
	goto bb
s1:
	aVc = m.Env.PyObject_SetItem(m, sL, WX, WY)
	a = m.M
	WZ = aVc
	goto s2
s3:
	aVi = m.G5
	aVj = m.Env.PyObject_SetItem(m, sN, W2, aVi)
	a = m.M
	W3 = aVj
	goto s4
s5:
	sO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVk = *(*int32)(unsafe.Add(a, uint32(sO)+4))
	aVl = m.G23
	aVm = m.G1
	W5 = *(*int32)(unsafe.Add(a, uint32(aVm)+uint32(_consts[96])))
	if aVk != aVl {
		goto s6
	}
	aVn = m.G5
	aVo = m.Env.PyDict_SetItem(m, sO, W5, aVn)
	a = m.M
	W6 = aVo
s7:
	W7 = 0
	if W7 <= W6 {
		goto s8
	}
	K = 289
	L = aa
	N = U
	O = W7
	P = af
	goto g
s6:
	aVp = m.G5
	aVq = m.Env.PyObject_SetItem(m, sO, W5, aVp)
	a = m.M
	W6 = aVq
	goto s7
s8:
	sP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVr = *(*int32)(unsafe.Add(a, uint32(sP)+4))
	aVs = m.G23
	aVt = m.G1
	W8 = *(*int32)(unsafe.Add(a, uint32(aVt)+uint32(_consts[97])))
	if aVr != aVs {
		goto s9
	}
	aVu = m.G5
	aVv = m.Env.PyDict_SetItem(m, sP, W8, aVu)
	a = m.M
	W9 = aVv
ta:
	Xa = 0
	if Xa <= W9 {
		goto tb
	}
	K = 290
	L = aa
	N = U
	O = Xa
	P = af
	goto g
s9:
	aVw = m.G5
	aVx = m.Env.PyObject_SetItem(m, sP, W8, aVw)
	a = m.M
	W9 = aVx
	goto ta
tb:
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVy = *(*int32)(unsafe.Add(a, uint32(sQ)+4))
	aVz = m.G23
	aVA = m.G1
	Xb = *(*int32)(unsafe.Add(a, uint32(aVA)+uint32(_consts[194])))
	if aVy != aVz {
		goto tc
	}
	aVB = m.G5
	aVC = m.Env.PyDict_SetItem(m, sQ, Xb, aVB)
	a = m.M
	Xc = aVC
td:
	Xd = 0
	if Xd <= Xc {
		goto te
	}
	K = 291
	L = aa
	N = U
	O = Xd
	P = af
	goto g
tc:
	aVD = m.G5
	aVE = m.Env.PyObject_SetItem(m, sQ, Xb, aVD)
	a = m.M
	Xc = aVE
	goto td
te:
	sR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVF = *(*int32)(unsafe.Add(a, uint32(sR)+4))
	aVG = m.G23
	aVH = m.G1
	Xe = *(*int32)(unsafe.Add(a, uint32(aVH)+uint32(_consts[247])))
	if aVF != aVG {
		goto tf
	}
	aVI = m.G5
	aVJ = m.Env.PyDict_SetItem(m, sR, Xe, aVI)
	a = m.M
	Xf = aVJ
tg:
	Xg = 0
	if Xg <= Xf {
		goto th
	}
	K = 292
	L = aa
	N = U
	O = Xg
	P = af
	goto g
tf:
	aVK = m.G5
	aVL = m.Env.PyObject_SetItem(m, sR, Xe, aVK)
	a = m.M
	Xf = aVL
	goto tg
th:
	sS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVM = *(*int32)(unsafe.Add(a, uint32(sS)+4))
	aVN = m.G23
	aVO = m.G1
	Xh = *(*int32)(unsafe.Add(a, uint32(aVO)+uint32(_consts[248])))
	if aVM != aVN {
		goto ti
	}
	aVP = m.G5
	aVQ = m.Env.PyDict_SetItem(m, sS, Xh, aVP)
	a = m.M
	Xi = aVQ
tj:
	Xj = 0
	if Xj <= Xi {
		goto tk
	}
	K = 293
	L = aa
	N = U
	O = Xj
	P = af
	goto g
ti:
	aVR = m.G5
	aVS = m.Env.PyObject_SetItem(m, sS, Xh, aVR)
	a = m.M
	Xi = aVS
	goto tj
tk:
	sT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVT = *(*int32)(unsafe.Add(a, uint32(sT)+4))
	aVU = m.G23
	aVV = m.G1
	Xk = *(*int32)(unsafe.Add(a, uint32(aVV)+uint32(_consts[250])))
	if aVT != aVU {
		goto tl
	}
	aVW = m.G5
	aVX = m.Env.PyDict_SetItem(m, sT, Xk, aVW)
	a = m.M
	Xl = aVX
tm:
	Xm = 0
	if Xm <= Xl {
		goto tn
	}
	K = 294
	L = aa
	N = U
	O = Xm
	P = af
	goto g
tl:
	aVY = m.G5
	aVZ = m.Env.PyObject_SetItem(m, sT, Xk, aVY)
	a = m.M
	Xl = aVZ
	goto tm
tn:
	sU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aV0 = *(*int32)(unsafe.Add(a, uint32(sU)+4))
	aV1 = m.G23
	aV2 = m.G1
	Xn = *(*int32)(unsafe.Add(a, uint32(aV2)+uint32(_consts[262])))
	if aV0 != aV1 {
		goto to
	}
	aV3 = m.G5
	aV4 = m.Env.PyDict_SetItem(m, sU, Xn, aV3)
	a = m.M
	Xo = aV4
tp:
	Xp = 0
	if Xp <= Xo {
		goto tq
	}
	K = 296
	L = aa
	N = U
	O = Xp
	P = af
	goto g
to:
	aV5 = m.G5
	aV6 = m.Env.PyObject_SetItem(m, sU, Xn, aV5)
	a = m.M
	Xo = aV6
	goto tp
tq:
	sV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aV7 = *(*int32)(unsafe.Add(a, uint32(sV)+4))
	aV8 = m.G23
	aV9 = m.G1
	Xq = *(*int32)(unsafe.Add(a, uint32(aV9)+uint32(_consts[264])))
	if aV7 != aV8 {
		goto tr
	}
	aWa = m.G5
	aWb = m.Env.PyDict_SetItem(m, sV, Xq, aWa)
	a = m.M
	Xr = aWb
ts:
	Xs = 0
	if Xs <= Xr {
		goto tt
	}
	K = 297
	L = aa
	N = U
	O = Xs
	P = af
	goto g
tr:
	aWc = m.G5
	aWd = m.Env.PyObject_SetItem(m, sV, Xq, aWc)
	a = m.M
	Xr = aWd
	goto ts
tt:
	sW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aWe = *(*int32)(unsafe.Add(a, uint32(sW)+4))
	aWf = m.G23
	aWg = m.G1
	Xt = *(*int32)(unsafe.Add(a, uint32(aWg)+uint32(_consts[47])))
	if aWe != aWf {
		goto tu
	}
	aWh = m.G5
	aWi = m.Env.PyDict_SetItem(m, sW, Xt, aWh)
	a = m.M
	Xu = aWi
tv:
	Xv = 0
	if Xv <= Xu {
		goto tw
	}
	K = 298
	L = aa
	N = U
	O = Xv
	P = af
	goto g
tu:
	aWj = m.G5
	aWk = m.Env.PyObject_SetItem(m, sW, Xt, aWj)
	a = m.M
	Xu = aWk
	goto tv
tw:
	sX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aWl = *(*int32)(unsafe.Add(a, uint32(sX)+4))
	aWm = m.G23
	aWn = m.G1
	Xw = *(*int32)(unsafe.Add(a, uint32(aWn)+uint32(_consts[266])))
	if aWl != aWm {
		goto tx
	}
	aWo = m.G5
	aWp = m.Env.PyDict_SetItem(m, sX, Xw, aWo)
	a = m.M
	Xx = aWp
ty:
	Xy = 0
	if Xy <= Xx {
		goto tz
	}
	K = 299
	L = aa
	N = U
	O = Xy
	P = af
	goto g
tx:
	aWq = m.G5
	aWr = m.Env.PyObject_SetItem(m, sX, Xw, aWq)
	a = m.M
	Xx = aWr
	goto ty
tz:
	sY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aWs = *(*int32)(unsafe.Add(a, uint32(sY)+4))
	aWt = m.G23
	aWu = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(aWu)+uint32(_consts[268])))
	if aWs != aWt {
		goto tA
	}
	aWv = m.G5
	aWw = m.Env.PyDict_SetItem(m, sY, Xz, aWv)
	a = m.M
	XA = aWw
tB:
	XB = 0
	if XB <= XA {
		goto tC
	}
	K = 300
	L = aa
	N = U
	O = XB
	P = af
	goto g
tA:
	aWx = m.G5
	aWy = m.Env.PyObject_SetItem(m, sY, Xz, aWx)
	a = m.M
	XA = aWy
	goto tB
tC:
	aWz = m.G1
	aWA = *(*int32)(unsafe.Add(a, uint32(aWz)+uint32(_consts[258])))
	aWB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XC = 0
	sZ = Fn5546(m, aa, aWA, U, aWB, XC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sZ
	if sZ == XC {
		goto h
	}
	aWC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sZ)
	a = m.M
	XD = m.G1
	aWD = *(*int32)(unsafe.Add(a, uint32(XD)+uint32(_consts[1])))
	aWE = *(*int32)(unsafe.Add(a, uint32(XD)+uint32(_consts[258])))
	aWF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aWG = m.Env.PyDict_SetItem(m, aWD, aWE, aWF)
	a = m.M
	if aWG < 0 {
		goto h
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	XE = *(*int32)(unsafe.Add(a, uint32(s0)))
	if 1073741823 < XE {
		goto gL
	}
	XF = XE + -1
	*(*int32)(unsafe.Add(a, uint32(s0))) = XF
	if XF != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, s0)
	a = m.M
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XG = *(*int32)(unsafe.Add(a, uint32(s1)))
	if 1073741823 < XG {
		goto gM
	}
	XH = XG + -1
	*(*int32)(unsafe.Add(a, uint32(s1))) = XH
	if XH != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, s1)
	a = m.M
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	XI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < XI {
		goto gN
	}
	XJ = XI + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = XJ
	if XJ != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
gN:
	XK = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < XK {
		goto gO
	}
	XL = XK + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = XL
	if XL != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
gO:
	aWH = m.G1
	aWI = *(*int32)(unsafe.Add(a, uint32(aWH)+uint32(_consts[80])))
	fs = Fn5548(m, aWI)
	a = m.M
	if fs != 0 {
		goto tD
	}
	jD = 0
	eB = jD
	eC = jD
	eD = jD
	eE = jD
	eF = af
Y:
	c = eB
	h = 303
	d = eC
	e = eD
	f = eE
	g = 0
	i = eF
	goto a
tD:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fs
	I = 1
	as = m.Env.PyTuple_FromArray(m, b+64, I)
	a = m.M
	if as == 0 {
		s2 = 0
		eB = s2
		eC = s2
		eD = s2
		eE = fs
		eF = I
		goto Y
	}
	XM = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < XM {
		goto gP
	}
	XN = XM + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = XN
	if XN != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
gP:
	XO = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < XO {
		goto tE
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = XO + 1
tE:
	XP = Fn5541(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = XP
	if XP == 0 {
		XQ = 0
		eB = XQ
		eC = XQ
		eD = as
		eE = as
		eF = I
		goto Y
	}
	XR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < XR {
		goto gQ
	}
	XS = XR + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = XS
	if XS != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
gQ:
	aWJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = Fn5542(m, 0, aWJ)
	a = m.M
	if H == 0 {
		s3 = 0
		eB = s3
		eC = s3
		eD = as
		eE = s3
		eF = I
		goto Y
	}
	XT = m.G1
	aWK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XU = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[270])))
	XV = 0
	aWL = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[51])))
	s4 = Fn5543(m, H, aWK, XU, XU, XV, aWL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s4
	if s4 == XV {
		goto gR
	}
	aWM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aWM == as {
		goto tF
	}
	aWN = m.G1
	aWO = m.Env.PyDict_SetItemString(m, s4, aWN+79663, as)
	a = m.M
	if aWO < 0 {
		goto gR
	}
tF:
	XW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < XW {
		goto gS
	}
	XX = XW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = XX
	if XX != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
gS:
	X = m.Env.X_PyDict_NewPresized(m, int32(13))
	a = m.M
	if X != 0 {
		goto tG
	}
	jE = 0
	c = jE
	h = 303
	d = jE
	e = jE
	f = H
	g = jE
	i = I
	goto a
gR:
	ame = 0
	eB = ame
	eC = ame
	eD = as
	eE = H
	eF = I
	goto Y
tG:
	XY = m.G1
	aWP = *(*int32)(unsafe.Add(a, uint32(XY)+uint32(_consts[112])))
	aWQ = *(*int32)(unsafe.Add(a, uint32(XY)+uint32(_consts[86])))
	aWR = m.Env.PyDict_SetItem(m, X, aWP, aWQ)
	a = m.M
	if aWR < 0 {
		goto k
	}
	XZ = m.G1
	aWS = *(*int32)(unsafe.Add(a, uint32(XZ)+uint32(_consts[96])))
	aWT = *(*int32)(unsafe.Add(a, uint32(XZ)+uint32(_consts[86])))
	aWU = m.Env.PyDict_SetItem(m, X, aWS, aWT)
	a = m.M
	if aWU < 0 {
		goto k
	}
	X0 = m.G1
	aWV = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[97])))
	aWW = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[86])))
	aWX = m.Env.PyDict_SetItem(m, X, aWV, aWW)
	a = m.M
	if aWX < 0 {
		goto k
	}
	X1 = m.G1
	aWY = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[271])))
	aWZ = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[272])))
	aW0 = m.Env.PyDict_SetItem(m, X, aWY, aWZ)
	a = m.M
	if aW0 < 0 {
		goto k
	}
	X2 = m.G1
	aW1 = *(*int32)(unsafe.Add(a, uint32(X2)+uint32(_consts[273])))
	aW2 = *(*int32)(unsafe.Add(a, uint32(X2)+uint32(_consts[272])))
	aW3 = m.Env.PyDict_SetItem(m, X, aW1, aW2)
	a = m.M
	if aW3 < 0 {
		goto k
	}
	X3 = m.G1
	aW4 = *(*int32)(unsafe.Add(a, uint32(X3)+uint32(_consts[274])))
	aW5 = *(*int32)(unsafe.Add(a, uint32(X3)+uint32(_consts[272])))
	aW6 = m.Env.PyDict_SetItem(m, X, aW4, aW5)
	a = m.M
	if aW6 < 0 {
		goto k
	}
	X4 = m.G1
	aW7 = *(*int32)(unsafe.Add(a, uint32(X4)+uint32(_consts[275])))
	aW8 = *(*int32)(unsafe.Add(a, uint32(X4)+uint32(_consts[272])))
	aW9 = m.Env.PyDict_SetItem(m, X, aW7, aW8)
	a = m.M
	if aW9 < 0 {
		goto k
	}
	X5 = m.G1
	aXa = *(*int32)(unsafe.Add(a, uint32(X5)+uint32(_consts[276])))
	aXb = *(*int32)(unsafe.Add(a, uint32(X5)+uint32(_consts[272])))
	aXc = m.Env.PyDict_SetItem(m, X, aXa, aXb)
	a = m.M
	if aXc < 0 {
		goto k
	}
	X6 = m.G1
	aXd = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[277])))
	aXe = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[272])))
	aXf = m.Env.PyDict_SetItem(m, X, aXd, aXe)
	a = m.M
	if aXf < 0 {
		goto k
	}
	X7 = m.G1
	aXg = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[278])))
	aXh = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[272])))
	aXi = m.Env.PyDict_SetItem(m, X, aXg, aXh)
	a = m.M
	if aXi < 0 {
		goto k
	}
	X8 = m.G1
	aXj = *(*int32)(unsafe.Add(a, uint32(X8)+uint32(_consts[279])))
	aXk = *(*int32)(unsafe.Add(a, uint32(X8)+uint32(_consts[272])))
	aXl = m.Env.PyDict_SetItem(m, X, aXj, aXk)
	a = m.M
	if aXl < 0 {
		goto k
	}
	X9 = m.G1
	aXm = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[268])))
	aXn = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[269])))
	aXo = m.Env.PyDict_SetItem(m, X, aXm, aXn)
	a = m.M
	if aXo < 0 {
		goto k
	}
	Ya = m.G1
	aXp = *(*int32)(unsafe.Add(a, uint32(Ya)+uint32(_consts[248])))
	aXq = *(*int32)(unsafe.Add(a, uint32(Ya)+uint32(_consts[260])))
	aXr = m.Env.PyDict_SetItem(m, X, aXp, aXq)
	a = m.M
	if aXr < 0 {
		goto k
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aXs = *(*int32)(unsafe.Add(a, uint32(s5)+4))
	aXt = m.G23
	aXu = m.G1
	Yb = *(*int32)(unsafe.Add(a, uint32(aXu)+uint32(_consts[91])))
	if aXs != aXt {
		goto tH
	}
	aXv = m.Env.PyDict_SetItem(m, s5, Yb, X)
	a = m.M
	Yc = aXv
tI:
	if Yc < 0 {
		goto k
	}
	Yd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Yd {
		goto gT
	}
	Ye = Yd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = Ye
	if Ye != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
gT:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gC
	jF = 304
	aXx = m.G1
	aXy = *(*int32)(unsafe.Add(a, uint32(aXx)+uint32(_consts[41])))
	ft = Fn5548(m, aXy)
	a = m.M
	if ft == gC {
		al9 = jF
		ama = gC
		amb = H
		amc = I
		goto gU
	}
	aXz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aXz
	aXA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aXA
	Yf = m.G1
	aXB = *(*int32)(unsafe.Add(a, uint32(Yf)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aXB
	dU = *(*int32)(unsafe.Add(a, uint32(Yf)+uint32(_consts[199])))
	if dU != 0 {
		goto tJ
	}
	hf = ft
	hg = jF
	hh = gC
	hi = H
	hj = I
	goto ai
k:
	amd = 0
	eB = amd
	eC = amd
	eD = X
	eE = H
	eF = I
	goto Y
tH:
	aXw = m.Env.PyObject_SetItem(m, s5, Yb, X)
	a = m.M
	Yc = aXw
	goto tI
gU:
	f2 = 0
	f3 = al9
	f4 = ama
	f5 = amb
	f6 = amc
	goto U
tJ:
	Yg = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < Yg {
		goto tK
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = Yg + 1
tK:
	dV = m.Env.PyObject_Vectorcall(m, ft, b+68, int32(-2147483648), dU)
	a = m.M
	aXC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5528(m, aXC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Yh = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < Yh {
		goto gV
	}
	Yi = Yh + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = Yi
	if Yi != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
gV:
	Yj = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < Yj {
		goto gW
	}
	Yk = Yj + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = Yk
	if Yk != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
gW:
	if dV == 0 {
		xQ = jF
		xR = gC
		xS = H
		xT = I
		goto a7
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aXD = *(*int32)(unsafe.Add(a, uint32(s6)+4))
	aXE = m.G23
	aXF = m.G1
	Yl = *(*int32)(unsafe.Add(a, uint32(aXF)+uint32(_consts[112])))
	if aXD != aXE {
		goto tL
	}
	aXG = m.Env.PyDict_SetItem(m, s6, Yl, dV)
	a = m.M
	Ym = aXG
tM:
	if 0 <= Ym {
		goto tN
	}
	s7 = 0
	c = s7
	h = jF
	d = s7
	e = dV
	f = H
	g = s7
	i = I
	goto a
tL:
	aXH = m.Env.PyObject_SetItem(m, s6, Yl, dV)
	a = m.M
	Ym = aXH
	goto tM
tN:
	Yn = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < Yn {
		goto gX
	}
	Yo = Yn + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = Yo
	if Yo != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
gX:
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aXI = *(*int32)(unsafe.Add(a, uint32(s8)+4))
	aXJ = m.G23
	aXK = m.G1
	Yp = *(*int32)(unsafe.Add(a, uint32(aXK)+uint32(_consts[96])))
	if aXI != aXJ {
		goto tO
	}
	aXL = m.G5
	aXM = m.Env.PyDict_SetItem(m, s8, Yp, aXL)
	a = m.M
	Yq = aXM
tP:
	Yr = 0
	if Yr <= Yq {
		goto tQ
	}
	D = 305
	E = Yr
	F = H
	G = I
	goto f
tO:
	aXN = m.G5
	aXO = m.Env.PyObject_SetItem(m, s8, Yp, aXN)
	a = m.M
	Yq = aXO
	goto tP
tQ:
	s9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aXP = *(*int32)(unsafe.Add(a, uint32(s9)+4))
	aXQ = m.G23
	aXR = m.G1
	Ys = *(*int32)(unsafe.Add(a, uint32(aXR)+uint32(_consts[97])))
	if aXP != aXQ {
		goto tR
	}
	aXS = m.G5
	aXT = m.Env.PyDict_SetItem(m, s9, Ys, aXS)
	a = m.M
	Yt = aXT
tS:
	Yu = 0
	if Yu <= Yt {
		goto tT
	}
	D = 306
	E = Yu
	F = H
	G = I
	goto f
tR:
	aXU = m.G5
	aXV = m.Env.PyObject_SetItem(m, s9, Ys, aXU)
	a = m.M
	Yt = aXV
	goto tS
tT:
	ta = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aXW = *(*int32)(unsafe.Add(a, uint32(ta)+4))
	aXX = m.G23
	aXY = m.G1
	Yv = *(*int32)(unsafe.Add(a, uint32(aXY)+uint32(_consts[271])))
	if aXW != aXX {
		goto tU
	}
	aXZ = m.G5
	aX0 = m.Env.PyDict_SetItem(m, ta, Yv, aXZ)
	a = m.M
	Yw = aX0
tV:
	Yx = 0
	if Yx <= Yw {
		goto tW
	}
	D = 307
	E = Yx
	F = H
	G = I
	goto f
tU:
	aX1 = m.G5
	aX2 = m.Env.PyObject_SetItem(m, ta, Yv, aX1)
	a = m.M
	Yw = aX2
	goto tV
tW:
	tb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aX3 = *(*int32)(unsafe.Add(a, uint32(tb)+4))
	aX4 = m.G23
	aX5 = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(aX5)+uint32(_consts[273])))
	if aX3 != aX4 {
		goto tX
	}
	aX6 = m.G5
	aX7 = m.Env.PyDict_SetItem(m, tb, Yy, aX6)
	a = m.M
	Yz = aX7
tY:
	YA = 0
	if YA <= Yz {
		goto tZ
	}
	D = 308
	E = YA
	F = H
	G = I
	goto f
tX:
	aX8 = m.G5
	aX9 = m.Env.PyObject_SetItem(m, tb, Yy, aX8)
	a = m.M
	Yz = aX9
	goto tY
tZ:
	tc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYa = *(*int32)(unsafe.Add(a, uint32(tc)+4))
	aYb = m.G23
	aYc = m.G1
	YB = *(*int32)(unsafe.Add(a, uint32(aYc)+uint32(_consts[274])))
	if aYa != aYb {
		goto t0
	}
	aYd = m.G5
	aYe = m.Env.PyDict_SetItem(m, tc, YB, aYd)
	a = m.M
	YC = aYe
t1:
	YD = 0
	if YD <= YC {
		goto t2
	}
	D = 309
	E = YD
	F = H
	G = I
	goto f
t0:
	aYf = m.G5
	aYg = m.Env.PyObject_SetItem(m, tc, YB, aYf)
	a = m.M
	YC = aYg
	goto t1
t2:
	td = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYh = *(*int32)(unsafe.Add(a, uint32(td)+4))
	aYi = m.G23
	aYj = m.G1
	YE = *(*int32)(unsafe.Add(a, uint32(aYj)+uint32(_consts[275])))
	if aYh != aYi {
		goto t3
	}
	aYk = m.G5
	aYl = m.Env.PyDict_SetItem(m, td, YE, aYk)
	a = m.M
	YF = aYl
t4:
	YG = 0
	if YG <= YF {
		goto t5
	}
	D = 310
	E = YG
	F = H
	G = I
	goto f
t3:
	aYm = m.G5
	aYn = m.Env.PyObject_SetItem(m, td, YE, aYm)
	a = m.M
	YF = aYn
	goto t4
t5:
	te = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYo = *(*int32)(unsafe.Add(a, uint32(te)+4))
	aYp = m.G23
	aYq = m.G1
	YH = *(*int32)(unsafe.Add(a, uint32(aYq)+uint32(_consts[276])))
	if aYo != aYp {
		goto t6
	}
	aYr = m.G5
	aYs = m.Env.PyDict_SetItem(m, te, YH, aYr)
	a = m.M
	YI = aYs
t7:
	YJ = 0
	if YJ <= YI {
		goto t8
	}
	aR = 311
	aS = H
	aT = YJ
	aU = I
n:
	xz = 0
	c = xz
	h = aR
	d = xz
	e = xz
	f = aS
	g = aT
	i = aU
	goto a
t6:
	aYt = m.G5
	aYu = m.Env.PyObject_SetItem(m, te, YH, aYt)
	a = m.M
	YI = aYu
	goto t7
t8:
	tf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYv = *(*int32)(unsafe.Add(a, uint32(tf)+4))
	aYw = m.G23
	aYx = m.G1
	YK = *(*int32)(unsafe.Add(a, uint32(aYx)+uint32(_consts[277])))
	if aYv != aYw {
		goto t9
	}
	aYy = m.G5
	aYz = m.Env.PyDict_SetItem(m, tf, YK, aYy)
	a = m.M
	YL = aYz
ua:
	YM = 0
	if YM <= YL {
		goto ub
	}
	aR = 312
	aS = H
	aT = YM
	aU = I
	goto n
t9:
	aYA = m.G5
	aYB = m.Env.PyObject_SetItem(m, tf, YK, aYA)
	a = m.M
	YL = aYB
	goto ua
ub:
	tg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYC = *(*int32)(unsafe.Add(a, uint32(tg)+4))
	aYD = m.G23
	aYE = m.G1
	YN = *(*int32)(unsafe.Add(a, uint32(aYE)+uint32(_consts[278])))
	if aYC != aYD {
		goto uc
	}
	aYF = m.G5
	aYG = m.Env.PyDict_SetItem(m, tg, YN, aYF)
	a = m.M
	YO = aYG
ud:
	YP = 0
	if YP <= YO {
		goto ue
	}
	aR = 313
	aS = H
	aT = YP
	aU = I
	goto n
uc:
	aYH = m.G5
	aYI = m.Env.PyObject_SetItem(m, tg, YN, aYH)
	a = m.M
	YO = aYI
	goto ud
ue:
	th = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYJ = *(*int32)(unsafe.Add(a, uint32(th)+4))
	aYK = m.G23
	aYL = m.G1
	YQ = *(*int32)(unsafe.Add(a, uint32(aYL)+uint32(_consts[279])))
	if aYJ != aYK {
		goto uf
	}
	aYM = m.G5
	aYN = m.Env.PyDict_SetItem(m, th, YQ, aYM)
	a = m.M
	YR = aYN
ug:
	YS = 0
	if YS <= YR {
		goto uh
	}
	aR = 314
	aS = H
	aT = YS
	aU = I
	goto n
uf:
	aYO = m.G5
	aYP = m.Env.PyObject_SetItem(m, th, YQ, aYO)
	a = m.M
	YR = aYP
	goto ug
uh:
	ti = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYQ = *(*int32)(unsafe.Add(a, uint32(ti)+4))
	aYR = m.G23
	aYS = m.G1
	YT = *(*int32)(unsafe.Add(a, uint32(aYS)+uint32(_consts[268])))
	if aYQ != aYR {
		goto ui
	}
	aYT = m.G5
	aYU = m.Env.PyDict_SetItem(m, ti, YT, aYT)
	a = m.M
	YU = aYU
uj:
	YV = 0
	if YV <= YU {
		goto uk
	}
	aR = 315
	aS = H
	aT = YV
	aU = I
	goto n
ui:
	aYV = m.G5
	aYW = m.Env.PyObject_SetItem(m, ti, YT, aYV)
	a = m.M
	YU = aYW
	goto uj
uk:
	tj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYX = *(*int32)(unsafe.Add(a, uint32(tj)+4))
	aYY = m.G23
	aYZ = m.G1
	YW = *(*int32)(unsafe.Add(a, uint32(aYZ)+uint32(_consts[248])))
	if aYX != aYY {
		goto ul
	}
	aY0 = m.G5
	aY1 = m.Env.PyDict_SetItem(m, tj, YW, aY0)
	a = m.M
	YX = aY1
um:
	YY = 0
	if YY <= YX {
		goto un
	}
	aR = 316
	aS = H
	aT = YY
	aU = I
	goto n
ul:
	aY2 = m.G5
	aY3 = m.Env.PyObject_SetItem(m, tj, YW, aY2)
	a = m.M
	YX = aY3
	goto um
un:
	aY4 = m.G1
	aY5 = *(*int32)(unsafe.Add(a, uint32(aY4)+uint32(_consts[270])))
	aY6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dW = Fn5546(m, H, aY5, aY6, aY7, 0)
	a = m.M
	if dW == 0 {
		jG = 0
		c = jG
		h = 303
		d = jG
		e = jG
		f = H
		g = jG
		i = I
		goto a
	}
	aY8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dW)
	a = m.M
	YZ = m.G1
	aY9 = *(*int32)(unsafe.Add(a, uint32(YZ)+uint32(_consts[1])))
	aZa = *(*int32)(unsafe.Add(a, uint32(YZ)+uint32(_consts[270])))
	aZb = m.Env.PyDict_SetItem(m, aY9, aZa, dW)
	a = m.M
	if !(0 <= aZb) {
		Y0 = 0
		eB = Y0
		eC = Y0
		eD = dW
		eE = H
		eF = I
		goto Y
	}
	Y1 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < Y1 {
		goto gY
	}
	Y2 = Y1 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = Y2
	if Y2 != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
gY:
	tk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y3 = *(*int32)(unsafe.Add(a, uint32(tk)))
	if 1073741823 < Y3 {
		goto gZ
	}
	Y4 = Y3 + -1
	*(*int32)(unsafe.Add(a, uint32(tk))) = Y4
	if Y4 != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, tk)
	a = m.M
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Y5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y5 {
		goto g0
	}
	Y6 = Y5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = Y6
	if Y6 != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g0:
	tl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y7 = *(*int32)(unsafe.Add(a, uint32(tl)))
	if 1073741823 < Y7 {
		goto g1
	}
	Y8 = Y7 + -1
	*(*int32)(unsafe.Add(a, uint32(tl))) = Y8
	if Y8 != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, tl)
	a = m.M
g1:
	Y9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y9
	aZc = m.G1
	aZd = *(*int32)(unsafe.Add(a, uint32(aZc)+uint32(_consts[28])))
	tm = Fn5548(m, aZd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tm
	if tm == Y9 {
		al8 = I
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tm
	fu = 1
	a8 = m.Env.PyTuple_FromArray(m, b+64, fu)
	a = m.M
	if a8 == 0 {
		al8 = fu
		goto g2
	}
	tn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Za = *(*int32)(unsafe.Add(a, uint32(tn)))
	if 1073741823 < Za {
		goto g3
	}
	Zb = Za + -1
	*(*int32)(unsafe.Add(a, uint32(tn))) = Zb
	if Zb != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, tn)
	a = m.M
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a8
	Zc = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Zc {
		Zd = a8
		goto uo
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = Zc + 1
	aZe = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Zd = aZe
uo:
	Ze = Fn5541(m, Zd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Ze
	if Ze == 0 {
		goto bc
	}
	to = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Zf = *(*int32)(unsafe.Add(a, uint32(to)))
	if 1073741823 < Zf {
		goto g4
	}
	Zg = Zf + -1
	*(*int32)(unsafe.Add(a, uint32(to))) = Zg
	if Zg != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, to)
	a = m.M
g4:
	tp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tp
	aZf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tq = Fn5542(m, tp, aZf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tq
	if tq == tp {
		goto bc
	}
	Zh = m.G1
	aZg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Zi = *(*int32)(unsafe.Add(a, uint32(Zh)+uint32(_consts[280])))
	Zj = 0
	aZh = *(*int32)(unsafe.Add(a, uint32(Zh)+uint32(_consts[51])))
	Y = Fn5543(m, tq, aZg, Zi, Zi, Zj, aZh)
	a = m.M
	if Y == Zj {
		goto bc
	}
	aZi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aZi == a8 {
		goto g5
	}
	aZj = m.G1
	aZk = m.Env.PyDict_SetItemString(m, Y, aZj+79663, a8)
	a = m.M
	if 0 <= aZk {
		goto g5
	}
	Zk = 0
	xw = Zk
	xx = Zk
	xy = a8
g6:
	c = xw
	h = 319
	d = xx
	e = Y
	f = xy
	g = 0
	i = fu
	goto a
g2:
	g5 = 0
	c = g5
	h = 319
	d = g5
	e = g5
	f = g5
	g = g5
	i = al8
	goto a
bc:
	kM = 0
	c = kM
	h = 319
	d = kM
	e = kM
	f = a8
	g = kM
	i = fu
	goto a
g5:
	Zl = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Zl {
		goto g7
	}
	Zm = Zl + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Zm
	if Zm != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
g7:
	aZl = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aZm = m.G23
	aZn = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(aZn)+uint32(_consts[281])))
	if aZl != aZm {
		goto up
	}
	aZo = m.Env.PyDict_SetItem(m, Y, jH, jH)
	a = m.M
	Zn = aZo
uq:
	Zo = 0
	if Zo <= Zn {
		goto ur
	}
	kK = 320
	kL = Zo
bd:
	xv = 0
	c = xv
	h = kK
	d = xv
	e = Y
	f = kL
	g = xv
	i = fu
	goto a
up:
	aZp = m.Env.PyObject_SetItem(m, Y, jH, jH)
	a = m.M
	Zn = aZp
	goto uq
ur:
	aZq = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aZr = m.G23
	aZs = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(aZs)+uint32(_consts[282])))
	if aZq != aZr {
		goto us
	}
	aZt = m.Env.PyDict_SetItem(m, Y, jI, jI)
	a = m.M
	Zp = aZt
ut:
	Zq = 0
	if Zq <= Zp {
		goto uu
	}
	kK = 321
	kL = Zq
	goto bd
us:
	aZu = m.Env.PyObject_SetItem(m, Y, jI, jI)
	a = m.M
	Zp = aZu
	goto ut
uu:
	aZv = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aZw = m.G23
	aZx = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(aZx)+uint32(_consts[283])))
	if aZv != aZw {
		goto uv
	}
	aZy = m.Env.PyDict_SetItem(m, Y, jJ, jJ)
	a = m.M
	Zr = aZy
uw:
	Zs = 0
	if Zs <= Zr {
		goto ux
	}
	kK = 322
	kL = Zs
	goto bd
uv:
	aZz = m.Env.PyObject_SetItem(m, Y, jJ, jJ)
	a = m.M
	Zr = aZz
	goto uw
ux:
	aZA = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aZB = m.G23
	aZC = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(aZC)+uint32(_consts[284])))
	if aZA != aZB {
		goto uy
	}
	aZD = m.Env.PyDict_SetItem(m, Y, jK, jK)
	a = m.M
	Zt = aZD
uz:
	Zu = 0
	if Zu <= Zt {
		goto uA
	}
	kK = 323
	kL = Zu
	goto bd
uy:
	aZE = m.Env.PyObject_SetItem(m, Y, jK, jK)
	a = m.M
	Zt = aZE
	goto uz
uA:
	aZF = m.G1
	aZG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZH = *(*int32)(unsafe.Add(a, uint32(aZF)+uint32(_consts[280])))
	aZI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dX = Fn5546(m, aZG, aZH, aZI, Y, 0)
	a = m.M
	if dX == 0 {
		tr = 0
		xw = tr
		xx = tr
		xy = tr
		goto g6
	}
	aZJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dX)
	a = m.M
	Zv = m.G1
	aZK = *(*int32)(unsafe.Add(a, uint32(Zv)+uint32(_consts[1])))
	aZL = *(*int32)(unsafe.Add(a, uint32(Zv)+uint32(_consts[280])))
	aZM = m.Env.PyDict_SetItem(m, aZK, aZL, dX)
	a = m.M
	if !(0 <= aZM) {
		Zw = 0
		xw = Zw
		xx = Zw
		xy = dX
		goto g6
	}
	Zx = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < Zx {
		goto g8
	}
	Zy = Zx + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = Zy
	if Zy != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
g8:
	Zz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Zz {
		goto g9
	}
	ZA = Zz + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ZA
	if ZA != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
g9:
	ts = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZB = *(*int32)(unsafe.Add(a, uint32(ts)))
	if 1073741823 < ZB {
		goto ha
	}
	ZC = ZB + -1
	*(*int32)(unsafe.Add(a, uint32(ts))) = ZC
	if ZC != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, ts)
	a = m.M
ha:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	tt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ZD = *(*int32)(unsafe.Add(a, uint32(tt)))
	if 1073741823 < ZD {
		goto hb
	}
	ZE = ZD + -1
	*(*int32)(unsafe.Add(a, uint32(tt))) = ZE
	if ZE != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, tt)
	a = m.M
hb:
	ZF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ZF
	aZN = m.G1
	aZO = *(*int32)(unsafe.Add(a, uint32(aZN)+uint32(_consts[80])))
	tu = Fn5548(m, aZO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tu
	if tu == ZF {
		al7 = fu
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tu
	b0 = 1
	ZG = m.Env.PyTuple_FromArray(m, b+64, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ZG
	if ZG == 0 {
		al7 = b0
		goto hc
	}
	tv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ZH = *(*int32)(unsafe.Add(a, uint32(tv)))
	if 1073741823 < ZH {
		goto hd
	}
	ZI = ZH + -1
	*(*int32)(unsafe.Add(a, uint32(tv))) = ZI
	if ZI != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, tv)
	a = m.M
hd:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jL
	ZJ = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < ZJ {
		ZK = jL
		goto uB
	}
	*(*int32)(unsafe.Add(a, uint32(jL))) = ZJ + 1
	aZP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ZK = aZP
uB:
	aA = Fn5541(m, ZK)
	a = m.M
	if aA != 0 {
		goto uC
	}
	jM = 0
	xr = jM
	xs = jM
	xt = jM
	xu = jM
he:
	c = xr
	h = 326
	d = xs
	e = xt
	f = xu
	g = 0
	i = b0
	goto a
hc:
	g4 = 0
	c = g4
	h = 326
	d = g4
	e = g4
	f = g4
	g = g4
	i = al7
	goto a
uC:
	tw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ZL = *(*int32)(unsafe.Add(a, uint32(tw)))
	if 1073741823 < ZL {
		goto hf
	}
	ZM = ZL + -1
	*(*int32)(unsafe.Add(a, uint32(tw))) = ZM
	if ZM != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, tw)
	a = m.M
hf:
	tx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tx
	ty = Fn5542(m, tx, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ty
	if ty == tx {
		goto hg
	}
	ZN = m.G1
	ZO = *(*int32)(unsafe.Add(a, uint32(ZN)+uint32(_consts[285])))
	ZP = 0
	aZQ = *(*int32)(unsafe.Add(a, uint32(ZN)+uint32(_consts[51])))
	W = Fn5543(m, ty, aA, ZO, ZO, ZP, aZQ)
	a = m.M
	if W == ZP {
		goto hg
	}
	tz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA == tz {
		jN = tz
		goto uD
	}
	aZR = m.G1
	aZS = m.Env.PyDict_SetItemString(m, W, aZR+79663, tz)
	a = m.M
	if aZS < 0 {
		goto P
	}
	aZT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jN = aZT
uD:
	ZQ = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < ZQ {
		goto hh
	}
	ZR = ZQ + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = ZR
	if ZR != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
hh:
	ZS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ZS
	tA = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tA
	if tA == ZS {
		goto P
	}
	ZT = m.G1
	aZU = *(*int32)(unsafe.Add(a, uint32(ZT)+uint32(_consts[286])))
	aZV = *(*int32)(unsafe.Add(a, uint32(ZT)+uint32(_consts[280])))
	aZW = m.Env.PyDict_SetItem(m, tA, aZU, aZV)
	a = m.M
	if aZW < 0 {
		goto P
	}
	ZU = m.G1
	aZX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZY = *(*int32)(unsafe.Add(a, uint32(ZU)+uint32(_consts[97])))
	aZZ = *(*int32)(unsafe.Add(a, uint32(ZU)+uint32(_consts[86])))
	aZ0 = m.Env.PyDict_SetItem(m, aZX, aZY, aZZ)
	a = m.M
	if aZ0 < 0 {
		goto P
	}
	aZ1 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aZ2 = m.G23
	aZ3 = m.G1
	ZV = *(*int32)(unsafe.Add(a, uint32(aZ3)+uint32(_consts[91])))
	ZW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aZ1 != aZ2 {
		goto uE
	}
	aZ4 = m.Env.PyDict_SetItem(m, W, ZV, ZW)
	a = m.M
	ZX = aZ4
uF:
	if ZX < 0 {
		goto P
	}
	tB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZY = *(*int32)(unsafe.Add(a, uint32(tB)))
	if 1073741823 < ZY {
		goto hi
	}
	ZZ = ZY + -1
	*(*int32)(unsafe.Add(a, uint32(tB))) = ZZ
	if ZZ != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, tB)
	a = m.M
hi:
	Z0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z0
	jO = 327
	aZ6 = m.G1
	aZ7 = *(*int32)(unsafe.Add(a, uint32(aZ6)+uint32(_consts[41])))
	fv = Fn5548(m, aZ7)
	a = m.M
	if fv == Z0 {
		g7 = jO
		g8 = aA
		g9 = W
		ha = b0
		goto al
	}
	tC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tC
	Z1 = m.G1
	aZ8 = *(*int32)(unsafe.Add(a, uint32(Z1)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aZ8
	gD = *(*int32)(unsafe.Add(a, uint32(Z1)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gD
	if gD != 0 {
		goto uG
	}
	c = tC
	h = jO
	d = fv
	e = aA
	f = W
	g = 0
	i = b0
	goto a
hg:
	xq = 0
	xr = xq
	xs = xq
	xt = aA
	xu = xq
	goto he
P:
	al6 = 0
	xr = al6
	xs = al6
	xt = aA
	xu = W
	goto he
uE:
	aZ5 = m.Env.PyObject_SetItem(m, W, ZV, ZW)
	a = m.M
	ZX = aZ5
	goto uF
uG:
	Z2 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < Z2 {
		Z3 = gD
		goto uH
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = Z2 + 1
	aZ9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Z3 = aZ9
uH:
	a0a = m.Env.PyObject_Vectorcall(m, fv, b+68, int32(-2147483648), Z3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0a
	tD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Z4 = *(*int32)(unsafe.Add(a, uint32(tD)))
	if 1073741823 < Z4 {
		goto hj
	}
	Z5 = Z4 + -1
	*(*int32)(unsafe.Add(a, uint32(tD))) = Z5
	if Z5 != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, tD)
	a = m.M
hj:
	Z6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z6
	Z7 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < Z7 {
		goto hk
	}
	Z8 = Z7 + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = Z8
	if Z8 != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
hk:
	tE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if tE == 0 {
		c = tC
		h = jO
		d = Z6
		e = aA
		f = W
		g = 0
		i = b0
		goto a
	}
	a0b = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a0c = m.G23
	a0d = m.G1
	Z9 = *(*int32)(unsafe.Add(a, uint32(a0d)+uint32(_consts[286])))
	if a0b != a0c {
		goto uI
	}
	a0e = m.Env.PyDict_SetItem(m, W, Z9, tE)
	a = m.M
	aaa = a0e
uJ:
	if aaa < 0 {
		g7 = jO
		g8 = aA
		g9 = W
		ha = b0
		goto al
	}
	tF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aab = *(*int32)(unsafe.Add(a, uint32(tF)))
	if 1073741823 < aab {
		goto hl
	}
	aac = aab + -1
	*(*int32)(unsafe.Add(a, uint32(tF))) = aac
	if aac != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, tF)
	a = m.M
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	a0g = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a0h = m.G23
	a0i = m.G1
	aad = *(*int32)(unsafe.Add(a, uint32(a0i)+uint32(_consts[97])))
	if a0g != a0h {
		goto uK
	}
	a0j = m.G5
	a0k = m.Env.PyDict_SetItem(m, W, aad, a0j)
	a = m.M
	aae = a0k
uL:
	aaf = 0
	if aaf <= aae {
		goto uM
	}
	K = 328
	L = aA
	N = W
	O = aaf
	P = b0
	goto g
uI:
	a0f = m.Env.PyObject_SetItem(m, W, Z9, tE)
	a = m.M
	aaa = a0f
	goto uJ
uK:
	a0l = m.G5
	a0m = m.Env.PyObject_SetItem(m, W, aad, a0l)
	a = m.M
	aae = a0m
	goto uL
uM:
	a0n = m.G1
	a0o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0p = *(*int32)(unsafe.Add(a, uint32(a0n)+uint32(_consts[285])))
	aag = 0
	tG = Fn5546(m, a0o, a0p, aA, W, aag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tG
	if tG == aag {
		goto P
	}
	a0q = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, tG)
	a = m.M
	aah = m.G1
	a0r = *(*int32)(unsafe.Add(a, uint32(aah)+uint32(_consts[1])))
	a0s = *(*int32)(unsafe.Add(a, uint32(aah)+uint32(_consts[285])))
	a0t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0u = m.Env.PyDict_SetItem(m, a0r, a0s, a0t)
	a = m.M
	if a0u < 0 {
		goto P
	}
	tH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aai = *(*int32)(unsafe.Add(a, uint32(tH)))
	if 1073741823 < aai {
		goto hm
	}
	aaj = aai + -1
	*(*int32)(unsafe.Add(a, uint32(tH))) = aaj
	if aaj != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, tH)
	a = m.M
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aak {
		goto hn
	}
	aal = aak + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aal
	if aal != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
hn:
	tI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aam = *(*int32)(unsafe.Add(a, uint32(tI)))
	if 1073741823 < aam {
		goto ho
	}
	aan = aam + -1
	*(*int32)(unsafe.Add(a, uint32(tI))) = aan
	if aan != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, tI)
	a = m.M
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aao = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aao {
		goto hp
	}
	aap = aao + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aap
	if aap != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
hp:
	a0v = m.G1
	a0w = *(*int32)(unsafe.Add(a, uint32(a0v)+uint32(_consts[28])))
	fw = Fn5548(m, a0w)
	a = m.M
	if fw != 0 {
		goto uN
	}
	jP = 0
	kF = jP
	kG = jP
	kH = jP
	kI = jP
	kJ = b0
be:
	c = kF
	h = 331
	d = kG
	e = kH
	f = kI
	g = 0
	i = kJ
	goto a
uN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fw
	dY = 1
	aaq = m.Env.PyTuple_FromArray(m, b+64, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aaq
	if aaq == 0 {
		tJ = 0
		kF = tJ
		kG = tJ
		kH = fw
		kI = tJ
		kJ = dY
		goto be
	}
	aar = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < aar {
		goto hq
	}
	aas = aar + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = aas
	if aas != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
hq:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aat = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < aat {
		goto uO
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aat + 1
uO:
	bn = Fn5541(m, dZ)
	a = m.M
	if bn == 0 {
		tK = 0
		kF = tK
		kG = tK
		kH = dZ
		kI = tK
		kJ = dY
		goto be
	}
	aau = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < aau {
		goto hr
	}
	aav = aau + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aav
	if aav != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
hr:
	cr = Fn5542(m, 0, bn)
	a = m.M
	if cr == 0 {
		jQ = 0
		c = jQ
		h = 331
		d = jQ
		e = jQ
		f = bn
		g = jQ
		i = dY
		goto a
	}
	aaw = m.G1
	aax = *(*int32)(unsafe.Add(a, uint32(aaw)+uint32(_consts[287])))
	aay = 0
	a0x = *(*int32)(unsafe.Add(a, uint32(aaw)+uint32(_consts[51])))
	tL = Fn5543(m, cr, bn, aax, aax, aay, a0x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tL
	if tL == aay {
		goto aC
	}
	tM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bn == tM {
		jR = tM
		goto uP
	}
	a0y = m.G1
	a0z = m.Env.PyDict_SetItemString(m, tL, a0y+79663, tM)
	a = m.M
	if a0z < 0 {
		goto aC
	}
	a0A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jR = a0A
uP:
	aaz = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < aaz {
		goto hs
	}
	aaA = aaz + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = aaA
	if aaA != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	tN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0B = *(*int32)(unsafe.Add(a, uint32(tN)+4))
	a0C = m.G23
	a0D = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(a0D)+uint32(_consts[219])))
	if a0B != a0C {
		goto uQ
	}
	a0E = m.Env.PyDict_SetItem(m, tN, jS, jS)
	a = m.M
	aaB = a0E
uR:
	aaC = 0
	if aaC <= aaB {
		goto uS
	}
	xo = 332
	xp = aaC
ht:
	al4 = 0
	c = al4
	h = xo
	d = al4
	e = cr
	f = bn
	g = xp
	i = dY
	goto a
aC:
	al5 = 0
	kF = al5
	kG = al5
	kH = cr
	kI = bn
	kJ = dY
	goto be
uQ:
	a0F = m.Env.PyObject_SetItem(m, tN, jS, jS)
	a = m.M
	aaB = a0F
	goto uR
uS:
	tO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0G = *(*int32)(unsafe.Add(a, uint32(tO)+4))
	a0H = m.G23
	a0I = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(a0I)+uint32(_consts[220])))
	if a0G != a0H {
		goto uT
	}
	a0J = m.Env.PyDict_SetItem(m, tO, jT, jT)
	a = m.M
	aaD = a0J
uU:
	aaE = 0
	if aaE <= aaD {
		goto uV
	}
	xo = 333
	xp = aaE
	goto ht
uT:
	a0K = m.Env.PyObject_SetItem(m, tO, jT, jT)
	a = m.M
	aaD = a0K
	goto uU
uV:
	tP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0L = *(*int32)(unsafe.Add(a, uint32(tP)+4))
	a0M = m.G23
	a0N = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(a0N)+uint32(_consts[222])))
	if a0L != a0M {
		goto uW
	}
	a0O = m.Env.PyDict_SetItem(m, tP, jU, jU)
	a = m.M
	aaF = a0O
uX:
	aaG = 0
	if aaG <= aaF {
		goto uY
	}
	xo = 334
	xp = aaG
	goto ht
uW:
	a0P = m.Env.PyObject_SetItem(m, tP, jU, jU)
	a = m.M
	aaF = a0P
	goto uX
uY:
	a0Q = m.G1
	a0R = *(*int32)(unsafe.Add(a, uint32(a0Q)+uint32(_consts[287])))
	a0S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaH = 0
	tQ = Fn5546(m, cr, a0R, bn, a0S, aaH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tQ
	if tQ == aaH {
		goto aC
	}
	a0T = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, tQ)
	a = m.M
	aaI = m.G1
	a0U = *(*int32)(unsafe.Add(a, uint32(aaI)+uint32(_consts[1])))
	a0V = *(*int32)(unsafe.Add(a, uint32(aaI)+uint32(_consts[287])))
	a0W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0X = m.Env.PyDict_SetItem(m, a0U, a0V, a0W)
	a = m.M
	if a0X < 0 {
		goto aC
	}
	tR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aaJ = *(*int32)(unsafe.Add(a, uint32(tR)))
	if 1073741823 < aaJ {
		goto hu
	}
	aaK = aaJ + -1
	*(*int32)(unsafe.Add(a, uint32(tR))) = aaK
	if aaK != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, tR)
	a = m.M
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	tS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaL = *(*int32)(unsafe.Add(a, uint32(tS)))
	if 1073741823 < aaL {
		goto hv
	}
	aaM = aaL + -1
	*(*int32)(unsafe.Add(a, uint32(tS))) = aaM
	if aaM != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, tS)
	a = m.M
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aaN = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aaN {
		goto hw
	}
	aaO = aaN + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = aaO
	if aaO != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
hw:
	aaP = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < aaP {
		goto hx
	}
	aaQ = aaP + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = aaQ
	if aaQ != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
hx:
	a0Y = m.G1
	a0Z = *(*int32)(unsafe.Add(a, uint32(a0Y)+uint32(_consts[285])))
	fx = Fn5548(m, a0Z)
	a = m.M
	if fx != 0 {
		goto uZ
	}
	jV = 0
	ew = jV
	ex = jV
	ey = jV
	ez = jV
	eA = dY
Z:
	c = ew
	h = 337
	d = ex
	e = ey
	f = ez
	g = 0
	i = eA
	goto a
uZ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fx
	ag = 1
	at = m.Env.PyTuple_FromArray(m, b+64, ag)
	a = m.M
	if at == 0 {
		tT = 0
		ew = tT
		ex = tT
		ey = tT
		ez = fx
		eA = ag
		goto Z
	}
	aaR = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < aaR {
		goto hy
	}
	aaS = aaR + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = aaS
	if aaS != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
hy:
	aaT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aaT {
		goto u0
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aaT + 1
u0:
	aaU = Fn5541(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aaU
	if aaU == 0 {
		aaV = 0
		ew = aaV
		ex = aaV
		ey = at
		ez = at
		eA = ag
		goto Z
	}
	aaW = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aaW {
		goto hz
	}
	aaX = aaW + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = aaX
	if aaX != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
hz:
	a00 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = Fn5542(m, 0, a00)
	a = m.M
	if ab == 0 {
		tU = 0
		ew = tU
		ex = tU
		ey = at
		ez = tU
		eA = ag
		goto Z
	}
	aaY = m.G1
	a01 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaZ = *(*int32)(unsafe.Add(a, uint32(aaY)+uint32(_consts[288])))
	aa0 = 0
	a02 = *(*int32)(unsafe.Add(a, uint32(aaY)+uint32(_consts[51])))
	tV = Fn5543(m, ab, a01, aaZ, aaZ, aa0, a02)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tV
	if tV == aa0 {
		goto hA
	}
	a03 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a03 == at {
		goto u1
	}
	a04 = m.G1
	a05 = m.Env.PyDict_SetItemString(m, tV, a04+79663, at)
	a = m.M
	if a05 < 0 {
		goto hA
	}
u1:
	aa1 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aa1 {
		goto hB
	}
	aa2 = aa1 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = aa2
	if aa2 != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
hB:
	bJ = m.Env.PyDict_New(m)
	a = m.M
	if bJ != 0 {
		goto u2
	}
	jW = 0
	c = jW
	h = 337
	d = jW
	e = jW
	f = ab
	g = jW
	i = ag
	goto a
hA:
	al3 = 0
	ew = al3
	ex = al3
	ey = at
	ez = ab
	eA = ag
	goto Z
u2:
	aa3 = m.G1
	a06 = *(*int32)(unsafe.Add(a, uint32(aa3)+uint32(_consts[286])))
	a07 = *(*int32)(unsafe.Add(a, uint32(aa3)+uint32(_consts[280])))
	a08 = m.Env.PyDict_SetItem(m, bJ, a06, a07)
	a = m.M
	if a08 < 0 {
		goto aD
	}
	aa4 = m.G1
	a09 = *(*int32)(unsafe.Add(a, uint32(aa4)+uint32(_consts[240])))
	a1a = *(*int32)(unsafe.Add(a, uint32(aa4)+uint32(_consts[287])))
	a1b = m.Env.PyDict_SetItem(m, bJ, a09, a1a)
	a = m.M
	if a1b < 0 {
		goto aD
	}
	aa5 = m.G1
	a1c = *(*int32)(unsafe.Add(a, uint32(aa5)+uint32(_consts[85])))
	a1d = *(*int32)(unsafe.Add(a, uint32(aa5)+uint32(_consts[58])))
	a1e = m.Env.PyDict_SetItem(m, bJ, a1c, a1d)
	a = m.M
	if a1e < 0 {
		goto aD
	}
	tW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a1f = *(*int32)(unsafe.Add(a, uint32(tW)+4))
	a1g = m.G23
	a1h = m.G1
	aa6 = *(*int32)(unsafe.Add(a, uint32(a1h)+uint32(_consts[91])))
	if a1f != a1g {
		goto u3
	}
	a1i = m.Env.PyDict_SetItem(m, tW, aa6, bJ)
	a = m.M
	aa7 = a1i
u4:
	if aa7 < 0 {
		goto aD
	}
	aa8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aa8 {
		goto hC
	}
	aa9 = aa8 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = aa9
	if aa9 != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
hC:
	a1k = m.G1
	a1l = *(*int32)(unsafe.Add(a, uint32(a1k)+uint32(_consts[41])))
	aba = Fn5548(m, a1l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aba
	jX = 338
	if aba == 0 {
		goto hD
	}
	a1m = m.G1
	a1n = *(*int32)(unsafe.Add(a, uint32(a1m)+uint32(_consts[280])))
	cs = Fn5548(m, a1n)
	a = m.M
	if cs == 0 {
		goto hD
	}
	a1o = m.G1
	abb = *(*int32)(unsafe.Add(a, uint32(a1o)+uint32(_consts[281])))
	a1p = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	abc = *(*int32)(unsafe.Add(a, uint32(a1p)+72))
	if abc == 0 {
		goto u5
	}
	a1q = m.T0[abc].(func(*base.Module, int32, int32) int32)(m, cs, abb)
	a = m.M
	d0 = a1q
u6:
	if d0 != 0 {
		goto u7
	}
	f2 = cs
	f3 = jX
	f4 = 0
	f5 = ab
	f6 = ag
	goto U
aD:
	al2 = 0
	ew = al2
	ex = al2
	ey = bJ
	ez = ab
	eA = ag
	goto Z
u3:
	a1j = m.Env.PyObject_SetItem(m, tW, aa6, bJ)
	a = m.M
	aa7 = a1j
	goto u4
hD:
	al1 = 0
	f2 = al1
	f3 = jX
	f4 = al1
	f5 = ab
	f6 = ag
	goto U
u5:
	a1r = m.Env.PyObject_GetAttr(m, cs, abb)
	a = m.M
	d0 = a1r
	goto u6
u7:
	abd = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < abd {
		goto hE
	}
	abe = abd + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = abe
	if abe != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0
	abf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = abf
	abg = m.G1
	a1s = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1s
	d1 = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[199])))
	if d1 != 0 {
		goto u8
	}
	abp = d0
u9:
	abq = 0
	c = abf
	h = jX
	d = abq
	e = abq
	f = ab
	g = abp
	i = ag
	goto a
va:
	tY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a1u = *(*int32)(unsafe.Add(a, uint32(tY)+4))
	a1v = m.G23
	a1w = m.G1
	abr = *(*int32)(unsafe.Add(a, uint32(a1w)+uint32(_consts[286])))
	if a1u != a1v {
		goto vb
	}
	a1x = m.Env.PyDict_SetItem(m, tY, abr, d2)
	a = m.M
	abs = a1x
vc:
	if 0 <= abs {
		goto vd
	}
	tZ = 0
	c = tZ
	h = jX
	d = tZ
	e = d2
	f = ab
	g = tZ
	i = ag
	goto a
u8:
	abh = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < abh {
		goto ve
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = abh + 1
ve:
	a1t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d2 = m.Env.PyObject_Vectorcall(m, a1t, b+68, int32(-2147483648), d1)
	a = m.M
	abi = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < abi {
		goto hF
	}
	abj = abi + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = abj
	if abj != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
hF:
	abk = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < abk {
		goto hG
	}
	abl = abk + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = abl
	if abl != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
hG:
	tX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	abm = *(*int32)(unsafe.Add(a, uint32(tX)))
	if 1073741823 < abm {
		goto hH
	}
	abn = abm + -1
	*(*int32)(unsafe.Add(a, uint32(tX))) = abn
	if abn != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, tX)
	a = m.M
hH:
	abo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = abo
	if d2 != 0 {
		goto va
	}
	abp = abo
	goto u9
vb:
	a1y = m.Env.PyObject_SetItem(m, tY, abr, d2)
	a = m.M
	abs = a1y
	goto vc
vd:
	abt = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < abt {
		goto hI
	}
	abu = abt + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = abu
	if abu != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
hI:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gE
	jY = 339
	a1z = m.G1
	a1A = *(*int32)(unsafe.Add(a, uint32(a1z)+uint32(_consts[41])))
	fy = Fn5548(m, a1A)
	a = m.M
	if fy == gE {
		al9 = jY
		ama = gE
		amb = ab
		amc = ag
		goto gU
	}
	a1B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1B
	abv = m.G1
	a1C = *(*int32)(unsafe.Add(a, uint32(abv)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1C
	d3 = *(*int32)(unsafe.Add(a, uint32(abv)+uint32(_consts[114])))
	if d3 == 0 {
		hf = fy
		hg = jY
		hh = gE
		hi = ab
		hj = ag
		goto ai
	}
	abw = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < abw {
		goto vf
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = abw + 1
vf:
	d4 = m.Env.PyObject_Vectorcall(m, fy, b+68, int32(-2147483648), d3)
	a = m.M
	a1D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5528(m, a1D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	abx = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < abx {
		goto hJ
	}
	aby = abx + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = aby
	if aby != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
hJ:
	abz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < abz {
		goto hK
	}
	abA = abz + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = abA
	if abA != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
hK:
	if d4 == 0 {
		xQ = jY
		xR = gE
		xS = ab
		xT = ag
		goto a7
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a1E = *(*int32)(unsafe.Add(a, uint32(t0)+4))
	a1F = m.G23
	a1G = m.G1
	abB = *(*int32)(unsafe.Add(a, uint32(a1G)+uint32(_consts[240])))
	if a1E != a1F {
		goto vg
	}
	a1H = m.Env.PyDict_SetItem(m, t0, abB, d4)
	a = m.M
	abC = a1H
vh:
	if 0 <= abC {
		goto vi
	}
	t1 = 0
	c = t1
	h = jY
	d = t1
	e = d4
	f = ab
	g = t1
	i = ag
	goto a
vg:
	a1I = m.Env.PyObject_SetItem(m, t0, abB, d4)
	a = m.M
	abC = a1I
	goto vh
vi:
	abD = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < abD {
		goto hL
	}
	abE = abD + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = abE
	if abE != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
hL:
	a1J = m.G1
	a1K = *(*int32)(unsafe.Add(a, uint32(a1J)+uint32(_consts[288])))
	a1L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a1M = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d5 = Fn5546(m, ab, a1K, a1L, a1M, 0)
	a = m.M
	if d5 == 0 {
		jZ = 0
		c = jZ
		h = 337
		d = jZ
		e = jZ
		f = ab
		g = jZ
		i = ag
		goto a
	}
	a1N = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d5)
	a = m.M
	abF = m.G1
	a1O = *(*int32)(unsafe.Add(a, uint32(abF)+uint32(_consts[1])))
	a1P = *(*int32)(unsafe.Add(a, uint32(abF)+uint32(_consts[288])))
	a1Q = m.Env.PyDict_SetItem(m, a1O, a1P, d5)
	a = m.M
	if !(0 <= a1Q) {
		abG = 0
		ew = abG
		ex = abG
		ey = d5
		ez = ab
		eA = ag
		goto Z
	}
	abH = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < abH {
		goto hM
	}
	abI = abH + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = abI
	if abI != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
hM:
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	abJ = *(*int32)(unsafe.Add(a, uint32(t2)))
	if 1073741823 < abJ {
		goto hN
	}
	abK = abJ + -1
	*(*int32)(unsafe.Add(a, uint32(t2))) = abK
	if abK != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, t2)
	a = m.M
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	abL = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < abL {
		goto hO
	}
	abM = abL + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = abM
	if abM != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
hO:
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abN = *(*int32)(unsafe.Add(a, uint32(t3)))
	if 1073741823 < abN {
		goto hP
	}
	abO = abN + -1
	*(*int32)(unsafe.Add(a, uint32(t3))) = abO
	if abO != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, t3)
	a = m.M
hP:
	abP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = abP
	a1R = m.G1
	a1S = *(*int32)(unsafe.Add(a, uint32(a1R)+uint32(_consts[285])))
	t4 = Fn5548(m, a1S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t4
	if t4 == abP {
		al0 = ag
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t4
	a9 = 1
	ba = m.Env.PyTuple_FromArray(m, b+64, a9)
	a = m.M
	if ba == 0 {
		al0 = a9
		goto hQ
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abQ = *(*int32)(unsafe.Add(a, uint32(t5)))
	if 1073741823 < abQ {
		goto hR
	}
	abR = abQ + -1
	*(*int32)(unsafe.Add(a, uint32(t5))) = abR
	if abR != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, t5)
	a = m.M
hR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	abS = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < abS {
		abT = ba
		goto vj
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = abS + 1
	a1T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abT = a1T
vj:
	abU = Fn5541(m, abT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = abU
	if abU == 0 {
		goto bf
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abV = *(*int32)(unsafe.Add(a, uint32(t6)))
	if 1073741823 < abV {
		goto hS
	}
	abW = abV + -1
	*(*int32)(unsafe.Add(a, uint32(t6))) = abW
	if abW != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, t6)
	a = m.M
hS:
	t7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t7
	a1U = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t8 = Fn5542(m, t7, a1U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t8
	if t8 == t7 {
		goto bf
	}
	abX = m.G1
	a1V = *(*int32)(unsafe.Add(a, uint32(b)+40))
	abY = *(*int32)(unsafe.Add(a, uint32(abX)+uint32(_consts[289])))
	abZ = 0
	a1W = *(*int32)(unsafe.Add(a, uint32(abX)+uint32(_consts[51])))
	Z = Fn5543(m, t8, a1V, abY, abY, abZ, a1W)
	a = m.M
	if Z == abZ {
		goto bf
	}
	a1X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a1X == ba {
		goto hT
	}
	a1Y = m.G1
	a1Z = m.Env.PyDict_SetItemString(m, Z, a1Y+79663, ba)
	a = m.M
	if 0 <= a1Z {
		goto hT
	}
	ab0 = 0
	kB = ab0
	kC = ab0
	kD = ba
bg:
	c = kB
	h = 343
	d = kC
	e = Z
	f = kD
	g = 0
	i = a9
	goto a
hQ:
	g3 = 0
	c = g3
	h = 343
	d = g3
	e = g3
	f = g3
	g = g3
	i = al0
	goto a
bf:
	kE = 0
	c = kE
	h = 343
	d = kE
	e = kE
	f = ba
	g = kE
	i = a9
	goto a
hT:
	ab1 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ab1 {
		goto hU
	}
	ab2 = ab1 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ab2
	if ab2 != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
hU:
	b1 = m.Env.PyDict_New(m)
	a = m.M
	if b1 == 0 {
		j0 = 0
		c = j0
		h = 343
		d = j0
		e = Z
		f = j0
		g = j0
		i = a9
		goto a
	}
	ab3 = m.G1
	a10 = *(*int32)(unsafe.Add(a, uint32(ab3)+uint32(_consts[286])))
	a11 = *(*int32)(unsafe.Add(a, uint32(ab3)+uint32(_consts[280])))
	a12 = m.Env.PyDict_SetItem(m, b1, a10, a11)
	a = m.M
	if a12 < 0 {
		goto bh
	}
	ab4 = m.G1
	a13 = *(*int32)(unsafe.Add(a, uint32(ab4)+uint32(_consts[290])))
	a14 = *(*int32)(unsafe.Add(a, uint32(ab4)+uint32(_consts[58])))
	a15 = m.Env.PyDict_SetItem(m, b1, a13, a14)
	a = m.M
	if a15 < 0 {
		goto bh
	}
	a16 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a17 = m.G23
	a18 = m.G1
	ab5 = *(*int32)(unsafe.Add(a, uint32(a18)+uint32(_consts[91])))
	if a16 != a17 {
		goto vk
	}
	a19 = m.Env.PyDict_SetItem(m, Z, ab5, b1)
	a = m.M
	ab6 = a19
vl:
	if ab6 < 0 {
		goto bh
	}
	ab7 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ab7 {
		goto hV
	}
	ab8 = ab7 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = ab8
	if ab8 != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
hV:
	fz = 344
	a2b = m.G1
	a2c = *(*int32)(unsafe.Add(a, uint32(a2b)+uint32(_consts[41])))
	ct = Fn5548(m, a2c)
	a = m.M
	if ct == 0 {
		hp = fz
		hq = Z
		hr = a9
		goto ah
	}
	a2d = m.G1
	a2e = *(*int32)(unsafe.Add(a, uint32(a2d)+uint32(_consts[280])))
	gF = Fn5548(m, a2e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gF
	if gF != 0 {
		goto vm
	}
	t9 = 0
	c = t9
	h = fz
	d = t9
	e = Z
	f = t9
	g = ct
	i = a9
	goto a
bh:
	alZ = 0
	kB = alZ
	kC = alZ
	kD = b1
	goto bg
vk:
	a2a = m.Env.PyObject_SetItem(m, Z, ab5, b1)
	a = m.M
	ab6 = a2a
	goto vl
vm:
	a2f = m.G1
	ab9 = *(*int32)(unsafe.Add(a, uint32(a2f)+uint32(_consts[282])))
	a2g = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	aca = *(*int32)(unsafe.Add(a, uint32(a2g)+72))
	if aca == 0 {
		goto vn
	}
	a2h = m.T0[aca].(func(*base.Module, int32, int32) int32)(m, gF, ab9)
	a = m.M
	d6 = a2h
vo:
	if d6 != 0 {
		goto vp
	}
	ua = 0
	c = ua
	h = fz
	d = ua
	e = Z
	f = ua
	g = ct
	i = a9
	goto a
vn:
	a2i = m.Env.PyObject_GetAttr(m, gF, ab9)
	a = m.M
	d6 = a2i
	goto vo
vp:
	ub = *(*int32)(unsafe.Add(a, uint32(b)+52))
	acb = *(*int32)(unsafe.Add(a, uint32(ub)))
	if 1073741823 < acb {
		goto hW
	}
	acc = acb + -1
	*(*int32)(unsafe.Add(a, uint32(ub))) = acc
	if acc != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, ub)
	a = m.M
hW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d6
	uc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uc
	acd = m.G1
	a2j = *(*int32)(unsafe.Add(a, uint32(acd)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2j
	gG = *(*int32)(unsafe.Add(a, uint32(acd)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gG
	if gG == 0 {
		c = uc
		h = fz
		d = d6
		e = Z
		f = 0
		g = ct
		i = a9
		goto a
	}
	ace = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < ace {
		acf = gG
		goto vq
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = ace + 1
	a2k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	acf = a2k
vq:
	d7 = m.Env.PyObject_Vectorcall(m, ct, b+68, int32(-2147483648), acf)
	a = m.M
	acg = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < acg {
		goto hX
	}
	ach = acg + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = ach
	if ach != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
hX:
	ud = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aci = *(*int32)(unsafe.Add(a, uint32(ud)))
	if 1073741823 < aci {
		goto hY
	}
	acj = aci + -1
	*(*int32)(unsafe.Add(a, uint32(ud))) = acj
	if acj != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, ud)
	a = m.M
hY:
	ack = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ack
	acl = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < acl {
		goto hZ
	}
	acm = acl + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = acm
	if acm != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
hZ:
	if d7 == 0 {
		c = uc
		h = fz
		d = ack
		e = Z
		f = 0
		g = 0
		i = a9
		goto a
	}
	a2l = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a2m = m.G23
	a2n = m.G1
	acn = *(*int32)(unsafe.Add(a, uint32(a2n)+uint32(_consts[286])))
	if a2l != a2m {
		goto vr
	}
	a2o = m.Env.PyDict_SetItem(m, Z, acn, d7)
	a = m.M
	aco = a2o
vs:
	if 0 <= aco {
		goto vt
	}
	ue = 0
	c = ue
	h = fz
	d = ue
	e = Z
	f = d7
	g = ue
	i = a9
	goto a
vr:
	a2p = m.Env.PyObject_SetItem(m, Z, acn, d7)
	a = m.M
	aco = a2p
	goto vs
vt:
	acp = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < acp {
		goto h0
	}
	acq = acp + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = acq
	if acq != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
h0:
	a2q = m.G1
	a2r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a2s = *(*int32)(unsafe.Add(a, uint32(a2q)+uint32(_consts[289])))
	a2t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d8 = Fn5546(m, a2r, a2s, a2t, Z, 0)
	a = m.M
	if d8 == 0 {
		uf = 0
		kB = uf
		kC = uf
		kD = uf
		goto bg
	}
	a2u = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d8)
	a = m.M
	acr = m.G1
	a2v = *(*int32)(unsafe.Add(a, uint32(acr)+uint32(_consts[1])))
	a2w = *(*int32)(unsafe.Add(a, uint32(acr)+uint32(_consts[289])))
	a2x = m.Env.PyDict_SetItem(m, a2v, a2w, d8)
	a = m.M
	if !(0 <= a2x) {
		acs = 0
		kB = acs
		kC = acs
		kD = d8
		goto bg
	}
	act = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < act {
		goto h1
	}
	acu = act + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = acu
	if acu != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
h1:
	acv = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < acv {
		goto h2
	}
	acw = acv + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = acw
	if acw != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h2:
	ug = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acx = *(*int32)(unsafe.Add(a, uint32(ug)))
	if 1073741823 < acx {
		goto h3
	}
	acy = acx + -1
	*(*int32)(unsafe.Add(a, uint32(ug))) = acy
	if acy != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, ug)
	a = m.M
h3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	uh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	acz = *(*int32)(unsafe.Add(a, uint32(uh)))
	if 1073741823 < acz {
		goto h4
	}
	acA = acz + -1
	*(*int32)(unsafe.Add(a, uint32(uh))) = acA
	if acA != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, uh)
	a = m.M
h4:
	acB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = acB
	a2y = m.G1
	a2z = *(*int32)(unsafe.Add(a, uint32(a2y)+uint32(_consts[289])))
	ui = Fn5548(m, a2z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ui
	if ui == acB {
		alY = a9
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ui
	gH = 1
	acC = m.Env.PyTuple_FromArray(m, b+64, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = acC
	if acC == 0 {
		alY = gH
		goto h5
	}
	uj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	acD = *(*int32)(unsafe.Add(a, uint32(uj)))
	if 1073741823 < acD {
		goto h6
	}
	acE = acD + -1
	*(*int32)(unsafe.Add(a, uint32(uj))) = acE
	if acE != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, uj)
	a = m.M
h6:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j1
	acF = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < acF {
		acG = j1
		goto vu
	}
	*(*int32)(unsafe.Add(a, uint32(j1))) = acF + 1
	a2A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	acG = a2A
vu:
	bo = Fn5541(m, acG)
	a = m.M
	if bo != 0 {
		goto vv
	}
	j2 = 0
	xk = j2
	xl = j2
	xm = j2
	xn = j2
h7:
	c = xk
	h = 348
	d = xl
	e = xm
	f = xn
	g = 0
	i = gH
	goto a
h5:
	g2 = 0
	c = g2
	h = 348
	d = g2
	e = g2
	f = g2
	g = g2
	i = alY
	goto a
vv:
	uk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	acH = *(*int32)(unsafe.Add(a, uint32(uk)))
	if 1073741823 < acH {
		goto h8
	}
	acI = acH + -1
	*(*int32)(unsafe.Add(a, uint32(uk))) = acI
	if acI != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, uk)
	a = m.M
h8:
	ul = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ul
	um = Fn5542(m, ul, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = um
	if um == ul {
		goto h9
	}
	acJ = m.G1
	acK = *(*int32)(unsafe.Add(a, uint32(acJ)+uint32(_consts[291])))
	acL = 0
	a2B = *(*int32)(unsafe.Add(a, uint32(acJ)+uint32(_consts[51])))
	an = Fn5543(m, um, bo, acK, acK, acL, a2B)
	a = m.M
	if an == acL {
		goto h9
	}
	un = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bo == un {
		j3 = un
		goto vw
	}
	a2C = m.G1
	a2D = m.Env.PyDict_SetItemString(m, an, a2C+79663, un)
	a = m.M
	if a2D < 0 {
		goto Q
	}
	a2E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j3 = a2E
vw:
	acM = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < acM {
		goto ia
	}
	acN = acM + -1
	*(*int32)(unsafe.Add(a, uint32(j3))) = acN
	if acN != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, j3)
	a = m.M
ia:
	acO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = acO
	uo = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uo
	if uo == acO {
		goto Q
	}
	acP = m.G1
	a2F = *(*int32)(unsafe.Add(a, uint32(acP)+uint32(_consts[290])))
	a2G = *(*int32)(unsafe.Add(a, uint32(acP)+uint32(_consts[292])))
	a2H = m.Env.PyDict_SetItem(m, uo, a2F, a2G)
	a = m.M
	if a2H < 0 {
		goto Q
	}
	acQ = m.G1
	a2I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a2J = *(*int32)(unsafe.Add(a, uint32(acQ)+uint32(_consts[293])))
	a2K = *(*int32)(unsafe.Add(a, uint32(acQ)+uint32(_consts[86])))
	a2L = m.Env.PyDict_SetItem(m, a2I, a2J, a2K)
	a = m.M
	if a2L < 0 {
		goto Q
	}
	a2M = *(*int32)(unsafe.Add(a, uint32(an)+4))
	a2N = m.G23
	a2O = m.G1
	acR = *(*int32)(unsafe.Add(a, uint32(a2O)+uint32(_consts[91])))
	acS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a2M != a2N {
		goto vx
	}
	a2P = m.Env.PyDict_SetItem(m, an, acR, acS)
	a = m.M
	acT = a2P
vy:
	if acT < 0 {
		goto Q
	}
	up = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acU = *(*int32)(unsafe.Add(a, uint32(up)))
	if 1073741823 < acU {
		goto ib
	}
	acV = acU + -1
	*(*int32)(unsafe.Add(a, uint32(up))) = acV
	if acV != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, up)
	a = m.M
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	a2R = *(*int32)(unsafe.Add(a, uint32(an)+4))
	a2S = m.G23
	acW = m.G1
	acX = *(*int32)(unsafe.Add(a, uint32(acW)+uint32(_consts[294])))
	acY = *(*int32)(unsafe.Add(a, uint32(acW)+uint32(_consts[290])))
	if a2R != a2S {
		goto vz
	}
	a2T = m.Env.PyDict_SetItem(m, an, acY, acX)
	a = m.M
	acZ = a2T
vA:
	ac0 = 0
	if ac0 <= acZ {
		goto vB
	}
	alU = 349
	alV = ac0
vC:
	alW = 0
	c = alW
	h = alU
	d = alW
	e = bo
	f = an
	g = alV
	i = gH
	goto a
h9:
	xj = 0
	xk = xj
	xl = xj
	xm = bo
	xn = xj
	goto h7
Q:
	alX = 0
	xk = alX
	xl = alX
	xm = bo
	xn = an
	goto h7
vx:
	a2Q = m.Env.PyObject_SetItem(m, an, acR, acS)
	a = m.M
	acT = a2Q
	goto vy
vz:
	a2U = m.Env.PyObject_SetItem(m, an, acY, acX)
	a = m.M
	acZ = a2U
	goto vA
vB:
	a2V = *(*int32)(unsafe.Add(a, uint32(an)+4))
	a2W = m.G23
	a2X = m.G1
	ac1 = *(*int32)(unsafe.Add(a, uint32(a2X)+uint32(_consts[293])))
	if a2V != a2W {
		goto vD
	}
	a2Y = m.G5
	a2Z = m.Env.PyDict_SetItem(m, an, ac1, a2Y)
	a = m.M
	ac2 = a2Z
vE:
	ac3 = 0
	if ac3 <= ac2 {
		goto vF
	}
	alU = 350
	alV = ac3
	goto vC
vD:
	a20 = m.G5
	a21 = m.Env.PyObject_SetItem(m, an, ac1, a20)
	a = m.M
	ac2 = a21
	goto vE
vF:
	a22 = m.G1
	a23 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a24 = *(*int32)(unsafe.Add(a, uint32(a22)+uint32(_consts[291])))
	ac4 = 0
	uq = Fn5546(m, a23, a24, bo, an, ac4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uq
	if uq == ac4 {
		goto Q
	}
	a25 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uq)
	a = m.M
	ac5 = m.G1
	a26 = *(*int32)(unsafe.Add(a, uint32(ac5)+uint32(_consts[1])))
	a27 = *(*int32)(unsafe.Add(a, uint32(ac5)+uint32(_consts[291])))
	a28 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a29 = m.Env.PyDict_SetItem(m, a26, a27, a28)
	a = m.M
	if a29 < 0 {
		goto Q
	}
	ur = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac6 = *(*int32)(unsafe.Add(a, uint32(ur)))
	if 1073741823 < ac6 {
		goto ic
	}
	ac7 = ac6 + -1
	*(*int32)(unsafe.Add(a, uint32(ur))) = ac7
	if ac7 != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, ur)
	a = m.M
ic:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ac8 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ac8 {
		goto id
	}
	ac9 = ac8 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ac9
	if ac9 != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
id:
	us = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ada = *(*int32)(unsafe.Add(a, uint32(us)))
	if 1073741823 < ada {
		goto ie
	}
	adb = ada + -1
	*(*int32)(unsafe.Add(a, uint32(us))) = adb
	if adb != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, us)
	a = m.M
ie:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	adc = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < adc {
		goto ig
	}
	add = adc + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = add
	if add != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ig:
	a3a = m.G1
	a3b = *(*int32)(unsafe.Add(a, uint32(a3a)+uint32(_consts[80])))
	fA = Fn5548(m, a3b)
	a = m.M
	if fA != 0 {
		goto vG
	}
	j4 = 0
	fO = j4
	fP = j4
	fQ = j4
	fR = j4
	fS = gH
am:
	c = fO
	h = 353
	d = fP
	e = fQ
	f = fR
	g = 0
	i = fS
	goto a
vG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fA
	bK = 1
	ade = m.Env.PyTuple_FromArray(m, b+64, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ade
	if ade == 0 {
		ut = 0
		fO = ut
		fP = ut
		fQ = fA
		fR = ut
		fS = bK
		goto am
	}
	adf = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < adf {
		goto ih
	}
	adg = adf + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = adg
	if adg != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
ih:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	adh = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < adh {
		goto vH
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = adh + 1
vH:
	aI = Fn5541(m, d9)
	a = m.M
	if aI == 0 {
		uu = 0
		fO = uu
		fP = uu
		fQ = d9
		fR = uu
		fS = bK
		goto am
	}
	adi = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < adi {
		goto ii
	}
	adj = adi + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = adj
	if adj != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
ii:
	bp = Fn5542(m, 0, aI)
	a = m.M
	if bp == 0 {
		uv = 0
		fO = uv
		fP = uv
		fQ = uv
		fR = aI
		fS = bK
		goto am
	}
	adk = m.G1
	adl = *(*int32)(unsafe.Add(a, uint32(adk)+uint32(_consts[295])))
	adm = 0
	a3c = *(*int32)(unsafe.Add(a, uint32(adk)+uint32(_consts[51])))
	uw = Fn5543(m, bp, aI, adl, adl, adm, a3c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uw
	if uw == adm {
		goto R
	}
	ux = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aI == ux {
		j5 = ux
		goto vI
	}
	a3d = m.G1
	a3e = m.Env.PyDict_SetItemString(m, uw, a3d+79663, ux)
	a = m.M
	if a3e < 0 {
		goto R
	}
	a3f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j5 = a3f
vI:
	adn = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < adn {
		goto ij
	}
	ado = adn + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = ado
	if ado != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
ij:
	adp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = adp
	uy = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uy
	if uy == adp {
		goto R
	}
	adq = m.G1
	a3g = *(*int32)(unsafe.Add(a, uint32(adq)+uint32(_consts[296])))
	a3h = *(*int32)(unsafe.Add(a, uint32(adq)+uint32(_consts[86])))
	a3i = m.Env.PyDict_SetItem(m, uy, a3g, a3h)
	a = m.M
	if a3i < 0 {
		goto R
	}
	adr = m.G1
	a3j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a3k = *(*int32)(unsafe.Add(a, uint32(adr)+uint32(_consts[297])))
	a3l = *(*int32)(unsafe.Add(a, uint32(adr)+uint32(_consts[298])))
	a3m = m.Env.PyDict_SetItem(m, a3j, a3k, a3l)
	a = m.M
	if a3m < 0 {
		goto R
	}
	uz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a3n = *(*int32)(unsafe.Add(a, uint32(uz)+4))
	a3o = m.G23
	a3p = m.G1
	ads = *(*int32)(unsafe.Add(a, uint32(a3p)+uint32(_consts[91])))
	adt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a3n != a3o {
		goto vJ
	}
	a3q = m.Env.PyDict_SetItem(m, uz, ads, adt)
	a = m.M
	adu = a3q
vK:
	if adu < 0 {
		goto R
	}
	uA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	adv = *(*int32)(unsafe.Add(a, uint32(uA)))
	if 1073741823 < adv {
		goto ik
	}
	adw = adv + -1
	*(*int32)(unsafe.Add(a, uint32(uA))) = adw
	if adw != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, uA)
	a = m.M
ik:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	uB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a3s = *(*int32)(unsafe.Add(a, uint32(uB)+4))
	a3t = m.G23
	a3u = m.G1
	adx = *(*int32)(unsafe.Add(a, uint32(a3u)+uint32(_consts[296])))
	if a3s != a3t {
		goto vL
	}
	a3v = m.G5
	a3w = m.Env.PyDict_SetItem(m, uB, adx, a3v)
	a = m.M
	ady = a3w
vM:
	uC = 0
	if uC <= ady {
		goto vN
	}
	adz = 0
	c = adz
	h = 354
	d = adz
	e = bp
	f = aI
	g = uC
	i = bK
	goto a
R:
	alT = 0
	fO = alT
	fP = alT
	fQ = bp
	fR = aI
	fS = bK
	goto am
vJ:
	a3r = m.Env.PyObject_SetItem(m, uz, ads, adt)
	a = m.M
	adu = a3r
	goto vK
vL:
	a3x = m.G5
	a3y = m.Env.PyObject_SetItem(m, uB, adx, a3x)
	a = m.M
	ady = a3y
	goto vM
vN:
	j6 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j6
	if j6 == 0 {
		adA = 0
		c = adA
		h = 355
		d = adA
		e = bp
		f = aI
		g = uC
		i = bK
		goto a
	}
	uD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a3z = *(*int32)(unsafe.Add(a, uint32(uD)+4))
	a3A = m.G23
	a3B = m.G1
	adB = *(*int32)(unsafe.Add(a, uint32(a3B)+uint32(_consts[297])))
	if a3z != a3A {
		goto vO
	}
	a3C = m.Env.PyDict_SetItem(m, uD, adB, j6)
	a = m.M
	adC = a3C
vP:
	if 0 <= adC {
		goto vQ
	}
	uE = 0
	c = uE
	h = 355
	d = uE
	e = bp
	f = aI
	g = uE
	i = bK
	goto a
vO:
	a3D = m.Env.PyObject_SetItem(m, uD, adB, j6)
	a = m.M
	adC = a3D
	goto vP
vQ:
	uF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	adD = *(*int32)(unsafe.Add(a, uint32(uF)))
	if 1073741823 < adD {
		goto il
	}
	adE = adD + -1
	*(*int32)(unsafe.Add(a, uint32(uF))) = adE
	if adE != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, uF)
	a = m.M
il:
	uG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uG
	a3E = m.G1
	a3F = *(*int32)(unsafe.Add(a, uint32(a3E)+uint32(_consts[295])))
	a3G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uH = Fn5546(m, bp, a3F, aI, a3G, uG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uH
	if uH == uG {
		goto R
	}
	a3H = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uH)
	a = m.M
	adF = m.G1
	a3I = *(*int32)(unsafe.Add(a, uint32(adF)+uint32(_consts[1])))
	a3J = *(*int32)(unsafe.Add(a, uint32(adF)+uint32(_consts[295])))
	a3K = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a3L = m.Env.PyDict_SetItem(m, a3I, a3J, a3K)
	a = m.M
	if !(0 <= a3L) {
		adG = 0
		fO = adG
		fP = adG
		fQ = bp
		fR = aI
		fS = bK
		goto am
	}
	uI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	adH = *(*int32)(unsafe.Add(a, uint32(uI)))
	if 1073741823 < adH {
		goto im
	}
	adI = adH + -1
	*(*int32)(unsafe.Add(a, uint32(uI))) = adI
	if adI != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, uI)
	a = m.M
im:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adJ = *(*int32)(unsafe.Add(a, uint32(uJ)))
	if 1073741823 < adJ {
		goto in
	}
	adK = adJ + -1
	*(*int32)(unsafe.Add(a, uint32(uJ))) = adK
	if adK != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, uJ)
	a = m.M
in:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	adL = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < adL {
		goto io
	}
	adM = adL + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = adM
	if adM != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
io:
	adN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < adN {
		goto ip
	}
	adO = adN + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = adO
	if adO != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ip:
	b2 = 358
	a3M = m.G1
	a3N = *(*int32)(unsafe.Add(a, uint32(a3M)+uint32(_consts[295])))
	fB = Fn5548(m, a3N)
	a = m.M
	if fB == 0 {
		bx = b2
		by = bK
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fB
	bL = 1
	au = m.Env.PyTuple_FromArray(m, b+64, bL)
	a = m.M
	if au == 0 {
		j7 = 0
		c = j7
		h = b2
		d = j7
		e = j7
		f = fB
		g = j7
		i = bL
		goto a
	}
	adP = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < adP {
		goto iq
	}
	adQ = adP + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = adQ
	if adQ != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
iq:
	adR = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < adR {
		goto vR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = adR + 1
vR:
	adS = Fn5541(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = adS
	if adS == 0 {
		uK = 0
		c = uK
		h = b2
		d = uK
		e = au
		f = au
		g = uK
		i = bL
		goto a
	}
	adT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < adT {
		goto ir
	}
	adU = adT + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = adU
	if adU != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ir:
	a3O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bq = Fn5542(m, 0, a3O)
	a = m.M
	if bq == 0 {
		adV = 0
		s = adV
		t = b2
		u = adV
		v = au
		w = bL
		goto c
	}
	adW = m.G1
	a3P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adX = *(*int32)(unsafe.Add(a, uint32(adW)+uint32(_consts[299])))
	adY = 0
	a3Q = *(*int32)(unsafe.Add(a, uint32(adW)+uint32(_consts[51])))
	uL = Fn5543(m, bq, a3P, adX, adX, adY, a3Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uL
	if uL == adY {
		goto is
	}
	a3R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a3R == au {
		goto vS
	}
	a3S = m.G1
	a3T = m.Env.PyDict_SetItemString(m, uL, a3S+79663, au)
	a = m.M
	if a3T < 0 {
		goto is
	}
vS:
	adZ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < adZ {
		goto it
	}
	ad0 = adZ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ad0
	if ad0 != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
it:
	cu = m.Env.PyDict_New(m)
	a = m.M
	if cu == 0 {
		xf = b2
		xg = bq
		xh = bL
		goto bi
	}
	ad1 = m.G1
	a3U = *(*int32)(unsafe.Add(a, uint32(ad1)+uint32(_consts[300])))
	a3V = *(*int32)(unsafe.Add(a, uint32(ad1)+uint32(_consts[58])))
	a3W = m.Env.PyDict_SetItem(m, cu, a3U, a3V)
	a = m.M
	if a3W < 0 {
		goto iu
	}
	uM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a3X = *(*int32)(unsafe.Add(a, uint32(uM)+4))
	a3Y = m.G23
	a3Z = m.G1
	ad2 = *(*int32)(unsafe.Add(a, uint32(a3Z)+uint32(_consts[91])))
	if a3X != a3Y {
		goto vT
	}
	a30 = m.Env.PyDict_SetItem(m, uM, ad2, cu)
	a = m.M
	ad3 = a30
vU:
	if ad3 < 0 {
		goto iu
	}
	ad4 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ad4 {
		goto iv
	}
	ad5 = ad4 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ad5
	if ad5 != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
iv:
	a32 = m.G1
	a33 = *(*int32)(unsafe.Add(a, uint32(a32)+uint32(_consts[299])))
	a34 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a35 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ad6 = 0
	ea = Fn5546(m, bq, a33, a34, a35, ad6)
	a = m.M
	if ea == ad6 {
		hF = b2
		hG = bq
		hH = bL
		goto ad
	}
	a36 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ea)
	a = m.M
	ad7 = m.G1
	a37 = *(*int32)(unsafe.Add(a, uint32(ad7)+uint32(_consts[1])))
	a38 = *(*int32)(unsafe.Add(a, uint32(ad7)+uint32(_consts[299])))
	a39 = m.Env.PyDict_SetItem(m, a37, a38, ea)
	a = m.M
	if 0 <= a39 {
		goto vV
	}
	uN = 0
	c = uN
	h = b2
	d = uN
	e = ea
	f = bq
	g = uN
	i = bL
	goto a
is:
	xi = 0
	c = xi
	h = b2
	d = xi
	e = au
	f = bq
	g = xi
	i = bL
	goto a
bi:
	aR = xf
	aS = xg
	aT = 0
	aU = xh
	goto n
iu:
	xe = 0
	c = xe
	h = b2
	d = xe
	e = cu
	f = bq
	g = xe
	i = bL
	goto a
vT:
	a31 = m.Env.PyObject_SetItem(m, uM, ad2, cu)
	a = m.M
	ad3 = a31
	goto vU
vV:
	ad8 = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < ad8 {
		goto iw
	}
	ad9 = ad8 + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = ad9
	if ad9 != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
iw:
	uO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aea = *(*int32)(unsafe.Add(a, uint32(uO)))
	if 1073741823 < aea {
		goto ix
	}
	aeb = aea + -1
	*(*int32)(unsafe.Add(a, uint32(uO))) = aeb
	if aeb != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, uO)
	a = m.M
ix:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aec = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < aec {
		goto iy
	}
	aed = aec + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = aed
	if aed != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
iy:
	uP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aee = *(*int32)(unsafe.Add(a, uint32(uP)))
	if 1073741823 < aee {
		goto iz
	}
	aef = aee + -1
	*(*int32)(unsafe.Add(a, uint32(uP))) = aef
	if aef != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, uP)
	a = m.M
iz:
	aeg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aeg
	a4a = m.G1
	a4b = *(*int32)(unsafe.Add(a, uint32(a4a)+uint32(_consts[295])))
	uQ = Fn5548(m, a4b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uQ
	eb = 362
	if uQ == aeg {
		bx = eb
		by = bL
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uQ
	cv = 1
	br = m.Env.PyTuple_FromArray(m, b+64, cv)
	a = m.M
	if br == 0 {
		bx = eb
		by = cv
		goto r
	}
	uR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aeh = *(*int32)(unsafe.Add(a, uint32(uR)))
	if 1073741823 < aeh {
		goto iA
	}
	aei = aeh + -1
	*(*int32)(unsafe.Add(a, uint32(uR))) = aei
	if aei != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, uR)
	a = m.M
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	aej = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < aej {
		aek = br
		goto vW
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = aej + 1
	a4c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aek = a4c
vW:
	ael = Fn5541(m, aek)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ael
	if ael == 0 {
		goto bj
	}
	uS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aem = *(*int32)(unsafe.Add(a, uint32(uS)))
	if 1073741823 < aem {
		goto iB
	}
	aen = aem + -1
	*(*int32)(unsafe.Add(a, uint32(uS))) = aen
	if aen != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, uS)
	a = m.M
iB:
	uT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uT
	a4d = *(*int32)(unsafe.Add(a, uint32(b)+40))
	uU = Fn5542(m, uT, a4d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uU
	if uU == uT {
		goto bj
	}
	aeo = m.G1
	a4e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aep = *(*int32)(unsafe.Add(a, uint32(aeo)+uint32(_consts[301])))
	aeq = 0
	a4f = *(*int32)(unsafe.Add(a, uint32(aeo)+uint32(_consts[51])))
	aJ = Fn5543(m, uU, a4e, aep, aep, aeq, a4f)
	a = m.M
	if aJ == aeq {
		goto bj
	}
	a4g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a4g == br {
		goto iC
	}
	a4h = m.G1
	a4i = m.Env.PyDict_SetItemString(m, aJ, a4h+79663, br)
	a = m.M
	if 0 <= a4i {
		goto iC
	}
	aer = 0
	alQ = aer
	alR = aer
	alS = aJ
vX:
	c = alQ
	h = eb
	d = alR
	e = alS
	f = br
	g = 0
	i = cv
	goto a
bj:
	xd = 0
	alQ = xd
	alR = xd
	alS = xd
	goto vX
iC:
	aes = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < aes {
		goto iD
	}
	aet = aes + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = aet
	if aet != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
iD:
	cw = m.Env.PyDict_New(m)
	a = m.M
	if cw == 0 {
		j8 = 0
		c = j8
		h = eb
		d = j8
		e = aJ
		f = j8
		g = j8
		i = cv
		goto a
	}
	aeu = m.G1
	a4j = *(*int32)(unsafe.Add(a, uint32(aeu)+uint32(_consts[302])))
	a4k = *(*int32)(unsafe.Add(a, uint32(aeu)+uint32(_consts[58])))
	a4l = m.Env.PyDict_SetItem(m, cw, a4j, a4k)
	a = m.M
	if a4l < 0 {
		goto iE
	}
	a4m = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	a4n = m.G23
	a4o = m.G1
	aev = *(*int32)(unsafe.Add(a, uint32(a4o)+uint32(_consts[91])))
	if a4m != a4n {
		goto vY
	}
	a4p = m.Env.PyDict_SetItem(m, aJ, aev, cw)
	a = m.M
	aew = a4p
vZ:
	if aew < 0 {
		goto iE
	}
	aex = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aex {
		goto iF
	}
	aey = aex + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = aey
	if aey != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
iF:
	a4r = m.G1
	a4s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4t = *(*int32)(unsafe.Add(a, uint32(a4r)+uint32(_consts[301])))
	a4u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ec = Fn5546(m, a4s, a4t, a4u, aJ, 0)
	a = m.M
	if ec != 0 {
		goto v0
	}
	aez = 0
	s = aez
	t = eb
	u = aez
	v = aJ
	w = cv
	goto c
iE:
	xc = 0
	c = xc
	h = eb
	d = xc
	e = aJ
	f = cw
	g = xc
	i = cv
	goto a
vY:
	a4q = m.Env.PyObject_SetItem(m, aJ, aev, cw)
	a = m.M
	aew = a4q
	goto vZ
v0:
	a4v = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ec)
	a = m.M
	aeA = m.G1
	a4w = *(*int32)(unsafe.Add(a, uint32(aeA)+uint32(_consts[1])))
	a4x = *(*int32)(unsafe.Add(a, uint32(aeA)+uint32(_consts[301])))
	a4y = m.Env.PyDict_SetItem(m, a4w, a4x, ec)
	a = m.M
	if !(0 <= a4y) {
		uV = 0
		c = uV
		h = eb
		d = uV
		e = aJ
		f = ec
		g = uV
		i = cv
		goto a
	}
	aeB = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < aeB {
		goto iG
	}
	aeC = aeB + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = aeC
	if aeC != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
iG:
	aeD = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aeD {
		goto iH
	}
	aeE = aeD + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aeE
	if aeE != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
iH:
	uW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aeF = *(*int32)(unsafe.Add(a, uint32(uW)))
	if 1073741823 < aeF {
		goto iI
	}
	aeG = aeF + -1
	*(*int32)(unsafe.Add(a, uint32(uW))) = aeG
	if aeG != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, uW)
	a = m.M
iI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	uX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aeH = *(*int32)(unsafe.Add(a, uint32(uX)))
	if 1073741823 < aeH {
		goto iJ
	}
	aeI = aeH + -1
	*(*int32)(unsafe.Add(a, uint32(uX))) = aeI
	if aeI != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, uX)
	a = m.M
iJ:
	aeJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aeJ
	a4z = m.G1
	a4A = *(*int32)(unsafe.Add(a, uint32(a4z)+uint32(_consts[295])))
	uY = Fn5548(m, a4A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uY
	if uY == aeJ {
		alP = cv
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uY
	j9 = 1
	aeK = m.Env.PyTuple_FromArray(m, b+64, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aeK
	if aeK == 0 {
		alP = j9
		goto iK
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aeL = *(*int32)(unsafe.Add(a, uint32(uZ)))
	if 1073741823 < aeL {
		goto iL
	}
	aeM = aeL + -1
	*(*int32)(unsafe.Add(a, uint32(uZ))) = aeM
	if aeM != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, uZ)
	a = m.M
iL:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ka
	aeN = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < aeN {
		aeO = ka
		goto v1
	}
	*(*int32)(unsafe.Add(a, uint32(ka))) = aeN + 1
	a4B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aeO = a4B
v1:
	bM = Fn5541(m, aeO)
	a = m.M
	if bM != 0 {
		goto v2
	}
	kb = 0
	w8 = kb
	w9 = kb
	xa = kb
	xb = kb
iM:
	c = w8
	h = 366
	d = w9
	e = xa
	f = xb
	g = 0
	i = j9
	goto a
iK:
	g1 = 0
	c = g1
	h = 366
	d = g1
	e = g1
	f = g1
	g = g1
	i = alP
	goto a
v2:
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aeP = *(*int32)(unsafe.Add(a, uint32(u0)))
	if 1073741823 < aeP {
		goto iN
	}
	aeQ = aeP + -1
	*(*int32)(unsafe.Add(a, uint32(u0))) = aeQ
	if aeQ != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, u0)
	a = m.M
iN:
	u1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u1
	u2 = Fn5542(m, u1, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u2
	if u2 == u1 {
		goto iO
	}
	aeR = m.G1
	aeS = *(*int32)(unsafe.Add(a, uint32(aeR)+uint32(_consts[303])))
	aeT = 0
	a4C = *(*int32)(unsafe.Add(a, uint32(aeR)+uint32(_consts[51])))
	bN = Fn5543(m, u2, bM, aeS, aeS, aeT, a4C)
	a = m.M
	if bN == aeT {
		goto iO
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bM == u3 {
		kc = u3
		goto v3
	}
	a4D = m.G1
	a4E = m.Env.PyDict_SetItemString(m, bN, a4D+79663, u3)
	a = m.M
	if a4E < 0 {
		goto aa
	}
	a4F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kc = a4F
v3:
	aeU = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < aeU {
		goto iP
	}
	aeV = aeU + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = aeV
	if aeV != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, kc)
	a = m.M
iP:
	aeW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aeW
	u4 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u4
	if u4 == aeW {
		goto aa
	}
	aeX = m.G1
	a4G = *(*int32)(unsafe.Add(a, uint32(aeX)+uint32(_consts[302])))
	a4H = *(*int32)(unsafe.Add(a, uint32(aeX)+uint32(_consts[58])))
	a4I = m.Env.PyDict_SetItem(m, u4, a4G, a4H)
	a = m.M
	if a4I < 0 {
		goto aa
	}
	a4J = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	a4K = m.G23
	a4L = m.G1
	aeY = *(*int32)(unsafe.Add(a, uint32(a4L)+uint32(_consts[91])))
	aeZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a4J != a4K {
		goto v4
	}
	a4M = m.Env.PyDict_SetItem(m, bN, aeY, aeZ)
	a = m.M
	ae0 = a4M
v5:
	if ae0 < 0 {
		goto aa
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae1 = *(*int32)(unsafe.Add(a, uint32(u5)))
	if 1073741823 < ae1 {
		goto iQ
	}
	ae2 = ae1 + -1
	*(*int32)(unsafe.Add(a, uint32(u5))) = ae2
	if ae2 != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, u5)
	a = m.M
iQ:
	u6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u6
	a4O = m.G1
	a4P = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a4Q = *(*int32)(unsafe.Add(a, uint32(a4O)+uint32(_consts[303])))
	u7 = Fn5546(m, a4P, a4Q, bM, bN, u6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u7
	if u7 == u6 {
		goto aa
	}
	a4R = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u7)
	a = m.M
	ae3 = m.G1
	a4S = *(*int32)(unsafe.Add(a, uint32(ae3)+uint32(_consts[1])))
	a4T = *(*int32)(unsafe.Add(a, uint32(ae3)+uint32(_consts[303])))
	a4U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4V = m.Env.PyDict_SetItem(m, a4S, a4T, a4U)
	a = m.M
	if a4V < 0 {
		goto aa
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae4 = *(*int32)(unsafe.Add(a, uint32(u8)))
	if 1073741823 < ae4 {
		goto iR
	}
	ae5 = ae4 + -1
	*(*int32)(unsafe.Add(a, uint32(u8))) = ae5
	if ae5 != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, u8)
	a = m.M
iR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ae6 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ae6 {
		goto iS
	}
	ae7 = ae6 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ae7
	if ae7 != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
iS:
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ae8 = *(*int32)(unsafe.Add(a, uint32(u9)))
	if 1073741823 < ae8 {
		goto iT
	}
	ae9 = ae8 + -1
	*(*int32)(unsafe.Add(a, uint32(u9))) = ae9
	if ae9 != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, u9)
	a = m.M
iT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	afa = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < afa {
		goto iU
	}
	afb = afa + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = afb
	if afb != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
iU:
	a4W = m.G1
	a4X = *(*int32)(unsafe.Add(a, uint32(a4W)+uint32(_consts[295])))
	fC = Fn5548(m, a4X)
	a = m.M
	if fC != 0 {
		goto v6
	}
	kd = 0
	kw = kd
	kx = kd
	ky = kd
	kz = kd
	kA = j9
bk:
	c = kw
	h = 370
	d = kx
	e = ky
	f = kz
	g = 0
	i = kA
	goto a
iO:
	w7 = 0
	w8 = w7
	w9 = w7
	xa = bM
	xb = w7
	goto iM
aa:
	alO = 0
	w8 = alO
	w9 = alO
	xa = bM
	xb = bN
	goto iM
v4:
	a4N = m.Env.PyObject_SetItem(m, bN, aeY, aeZ)
	a = m.M
	ae0 = a4N
	goto v5
v6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fC
	gI = 1
	afc = m.Env.PyTuple_FromArray(m, b+64, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = afc
	if afc == 0 {
		va = 0
		kw = va
		kx = va
		ky = fC
		kz = va
		kA = gI
		goto bk
	}
	afd = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < afd {
		goto iV
	}
	afe = afd + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = afe
	if afe != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
iV:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aff = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < aff {
		goto v7
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = aff + 1
v7:
	b3 = Fn5541(m, ed)
	a = m.M
	if b3 == 0 {
		vb = 0
		kw = vb
		kx = vb
		ky = ed
		kz = vb
		kA = gI
		goto bk
	}
	afg = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < afg {
		goto iW
	}
	afh = afg + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = afh
	if afh != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
iW:
	ee = Fn5542(m, 0, b3)
	a = m.M
	if ee != 0 {
		goto v8
	}
	vc = 0
	alL = vc
	alM = vc
	alN = vc
v9:
	kw = alL
	kx = alM
	ky = alN
	kz = b3
	kA = gI
	goto bk
v8:
	afi = m.G1
	afj = *(*int32)(unsafe.Add(a, uint32(afi)+uint32(_consts[304])))
	afk = 0
	a4Y = *(*int32)(unsafe.Add(a, uint32(afi)+uint32(_consts[51])))
	vd = Fn5543(m, ee, b3, afj, afj, afk, a4Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vd
	if vd == afk {
		goto G
	}
	ve = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b3 == ve {
		ke = ve
		goto wa
	}
	a4Z = m.G1
	a40 = m.Env.PyDict_SetItemString(m, vd, a4Z+79663, ve)
	a = m.M
	if a40 < 0 {
		goto G
	}
	a41 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ke = a41
wa:
	afl = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < afl {
		goto iX
	}
	afm = afl + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = afm
	if afm != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
iX:
	afn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = afn
	vf = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vf
	if vf == afn {
		goto G
	}
	afo = m.G1
	a42 = *(*int32)(unsafe.Add(a, uint32(afo)+uint32(_consts[300])))
	a43 = *(*int32)(unsafe.Add(a, uint32(afo)+uint32(_consts[58])))
	a44 = m.Env.PyDict_SetItem(m, vf, a42, a43)
	a = m.M
	if a44 < 0 {
		goto G
	}
	afp = m.G1
	a45 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a46 = *(*int32)(unsafe.Add(a, uint32(afp)+uint32(_consts[302])))
	a47 = *(*int32)(unsafe.Add(a, uint32(afp)+uint32(_consts[58])))
	a48 = m.Env.PyDict_SetItem(m, a45, a46, a47)
	a = m.M
	if a48 < 0 {
		goto G
	}
	vg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a49 = *(*int32)(unsafe.Add(a, uint32(vg)+4))
	a5a = m.G23
	a5b = m.G1
	afq = *(*int32)(unsafe.Add(a, uint32(a5b)+uint32(_consts[91])))
	afr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a49 != a5a {
		goto wb
	}
	a5c = m.Env.PyDict_SetItem(m, vg, afq, afr)
	a = m.M
	afs = a5c
wc:
	if afs < 0 {
		goto G
	}
	vh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aft = *(*int32)(unsafe.Add(a, uint32(vh)))
	if 1073741823 < aft {
		goto iY
	}
	afu = aft + -1
	*(*int32)(unsafe.Add(a, uint32(vh))) = afu
	if afu != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, vh)
	a = m.M
iY:
	vi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vi
	a5e = m.G1
	a5f = *(*int32)(unsafe.Add(a, uint32(a5e)+uint32(_consts[304])))
	a5g = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vj = Fn5546(m, ee, a5f, b3, a5g, vi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vj
	if vj == vi {
		goto G
	}
	a5h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vj)
	a = m.M
	afv = m.G1
	a5i = *(*int32)(unsafe.Add(a, uint32(afv)+uint32(_consts[1])))
	a5j = *(*int32)(unsafe.Add(a, uint32(afv)+uint32(_consts[304])))
	a5k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5l = m.Env.PyDict_SetItem(m, a5i, a5j, a5k)
	a = m.M
	if a5l < 0 {
		goto G
	}
	vk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	afw = *(*int32)(unsafe.Add(a, uint32(vk)))
	if 1073741823 < afw {
		goto iZ
	}
	afx = afw + -1
	*(*int32)(unsafe.Add(a, uint32(vk))) = afx
	if afx != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, vk)
	a = m.M
iZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	vl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afy = *(*int32)(unsafe.Add(a, uint32(vl)))
	if 1073741823 < afy {
		goto i0
	}
	afz = afy + -1
	*(*int32)(unsafe.Add(a, uint32(vl))) = afz
	if afz != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, vl)
	a = m.M
i0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	afA = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < afA {
		goto i1
	}
	afB = afA + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = afB
	if afB != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
i1:
	afC = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < afC {
		goto i2
	}
	afD = afC + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = afD
	if afD != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
i2:
	b4 = 375
	a5m = m.G1
	a5n = *(*int32)(unsafe.Add(a, uint32(a5m)+uint32(_consts[80])))
	fD = Fn5548(m, a5n)
	a = m.M
	if fD == 0 {
		bx = b4
		by = gI
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fD
	aK = 1
	av = m.Env.PyTuple_FromArray(m, b+64, aK)
	a = m.M
	if av != 0 {
		goto wd
	}
	kf = 0
	c = kf
	h = b4
	d = kf
	e = kf
	f = fD
	g = kf
	i = aK
	goto a
G:
	alK = 0
	alL = alK
	alM = alK
	alN = ee
	goto v9
wb:
	a5d = m.Env.PyObject_SetItem(m, vg, afq, afr)
	a = m.M
	afs = a5d
	goto wc
wd:
	afE = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < afE {
		goto i3
	}
	afF = afE + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = afF
	if afF != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
i3:
	afG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < afG {
		goto we
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = afG + 1
we:
	afH = Fn5541(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = afH
	if afH == 0 {
		vm = 0
		c = vm
		h = b4
		d = vm
		e = av
		f = av
		g = vm
		i = aK
		goto a
	}
	afI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < afI {
		goto i4
	}
	afJ = afI + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = afJ
	if afJ != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
i4:
	a5o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aB = Fn5542(m, 0, a5o)
	a = m.M
	if aB == 0 {
		afK = 0
		s = afK
		t = b4
		u = afK
		v = av
		w = aK
		goto c
	}
	afL = m.G1
	a5p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afM = *(*int32)(unsafe.Add(a, uint32(afL)+uint32(_consts[305])))
	afN = 0
	a5q = *(*int32)(unsafe.Add(a, uint32(afL)+uint32(_consts[51])))
	vn = Fn5543(m, aB, a5p, afM, afM, afN, a5q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vn
	if vn == afN {
		goto i5
	}
	a5r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a5r == av {
		goto wf
	}
	a5s = m.G1
	a5t = m.Env.PyDict_SetItemString(m, vn, a5s+79663, av)
	a = m.M
	if a5t < 0 {
		goto i5
	}
wf:
	afO = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < afO {
		goto i6
	}
	afP = afO + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = afP
	if afP != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
i6:
	bs = m.Env.PyDict_New(m)
	a = m.M
	if bs == 0 {
		xf = b4
		xg = aB
		xh = aK
		goto bi
	}
	afQ = m.G1
	a5u = *(*int32)(unsafe.Add(a, uint32(afQ)+uint32(_consts[306])))
	a5v = *(*int32)(unsafe.Add(a, uint32(afQ)+uint32(_consts[307])))
	a5w = m.Env.PyDict_SetItem(m, bs, a5u, a5v)
	a = m.M
	if a5w < 0 {
		goto an
	}
	afR = m.G1
	a5x = *(*int32)(unsafe.Add(a, uint32(afR)+uint32(_consts[308])))
	a5y = *(*int32)(unsafe.Add(a, uint32(afR)+uint32(_consts[309])))
	a5z = m.Env.PyDict_SetItem(m, bs, a5x, a5y)
	a = m.M
	if a5z < 0 {
		goto an
	}
	afS = m.G1
	a5A = *(*int32)(unsafe.Add(a, uint32(afS)+uint32(_consts[310])))
	a5B = *(*int32)(unsafe.Add(a, uint32(afS)+uint32(_consts[311])))
	a5C = m.Env.PyDict_SetItem(m, bs, a5A, a5B)
	a = m.M
	if a5C < 0 {
		goto an
	}
	afT = m.G1
	a5D = *(*int32)(unsafe.Add(a, uint32(afT)+uint32(_consts[312])))
	a5E = *(*int32)(unsafe.Add(a, uint32(afT)+uint32(_consts[313])))
	a5F = m.Env.PyDict_SetItem(m, bs, a5D, a5E)
	a = m.M
	if a5F < 0 {
		goto an
	}
	vo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5G = *(*int32)(unsafe.Add(a, uint32(vo)+4))
	a5H = m.G23
	a5I = m.G1
	afU = *(*int32)(unsafe.Add(a, uint32(a5I)+uint32(_consts[91])))
	if a5G != a5H {
		goto wg
	}
	a5J = m.Env.PyDict_SetItem(m, vo, afU, bs)
	a = m.M
	afV = a5J
wh:
	if afV < 0 {
		goto an
	}
	afW = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < afW {
		goto i7
	}
	afX = afW + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = afX
	if afX != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
i7:
	vp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5L = *(*int32)(unsafe.Add(a, uint32(vp)+4))
	a5M = m.G23
	a5N = m.G1
	afY = *(*int32)(unsafe.Add(a, uint32(a5N)+uint32(_consts[306])))
	if a5L != a5M {
		goto wi
	}
	a5O = m.G5
	a5P = m.Env.PyDict_SetItem(m, vp, afY, a5O)
	a = m.M
	afZ = a5P
wj:
	af0 = 0
	if af0 <= afZ {
		goto wk
	}
	aR = 376
	aS = aB
	aT = af0
	aU = aK
	goto n
i5:
	w6 = 0
	c = w6
	h = b4
	d = w6
	e = av
	f = aB
	g = w6
	i = aK
	goto a
an:
	w5 = 0
	c = w5
	h = b4
	d = w5
	e = bs
	f = aB
	g = w5
	i = aK
	goto a
wg:
	a5K = m.Env.PyObject_SetItem(m, vo, afU, bs)
	a = m.M
	afV = a5K
	goto wh
wi:
	a5Q = m.G5
	a5R = m.Env.PyObject_SetItem(m, vp, afY, a5Q)
	a = m.M
	afZ = a5R
	goto wj
wk:
	vq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5S = *(*int32)(unsafe.Add(a, uint32(vq)+4))
	a5T = m.G23
	a5U = m.G1
	af1 = *(*int32)(unsafe.Add(a, uint32(a5U)+uint32(_consts[308])))
	if a5S != a5T {
		goto wl
	}
	a5V = m.G5
	a5W = m.Env.PyDict_SetItem(m, vq, af1, a5V)
	a = m.M
	af2 = a5W
wm:
	af3 = 0
	if af3 <= af2 {
		goto wn
	}
	aR = 377
	aS = aB
	aT = af3
	aU = aK
	goto n
wl:
	a5X = m.G5
	a5Y = m.Env.PyObject_SetItem(m, vq, af1, a5X)
	a = m.M
	af2 = a5Y
	goto wm
wn:
	vr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5Z = *(*int32)(unsafe.Add(a, uint32(vr)+4))
	a50 = m.G23
	a51 = m.G1
	af4 = *(*int32)(unsafe.Add(a, uint32(a51)+uint32(_consts[310])))
	if a5Z != a50 {
		goto wo
	}
	a52 = m.G5
	a53 = m.Env.PyDict_SetItem(m, vr, af4, a52)
	a = m.M
	af5 = a53
wp:
	af6 = 0
	if af6 <= af5 {
		goto wq
	}
	aR = 378
	aS = aB
	aT = af6
	aU = aK
	goto n
wo:
	a54 = m.G5
	a55 = m.Env.PyObject_SetItem(m, vr, af4, a54)
	a = m.M
	af5 = a55
	goto wp
wq:
	vs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a56 = *(*int32)(unsafe.Add(a, uint32(vs)+4))
	a57 = m.G23
	a58 = m.G1
	af7 = *(*int32)(unsafe.Add(a, uint32(a58)+uint32(_consts[312])))
	if a56 != a57 {
		goto wr
	}
	a59 = m.G5
	a6a = m.Env.PyDict_SetItem(m, vs, af7, a59)
	a = m.M
	af8 = a6a
ws:
	af9 = 0
	if af9 <= af8 {
		goto wt
	}
	aR = 379
	aS = aB
	aT = af9
	aU = aK
	goto n
wr:
	a6b = m.G5
	a6c = m.Env.PyObject_SetItem(m, vs, af7, a6b)
	a = m.M
	af8 = a6c
	goto ws
wt:
	a6d = m.G1
	a6e = *(*int32)(unsafe.Add(a, uint32(a6d)+uint32(_consts[305])))
	a6f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a6g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aga = 0
	ef = Fn5546(m, aB, a6e, a6f, a6g, aga)
	a = m.M
	if ef == aga {
		hF = b4
		hG = aB
		hH = aK
		goto ad
	}
	a6h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ef)
	a = m.M
	agb = m.G1
	a6i = *(*int32)(unsafe.Add(a, uint32(agb)+uint32(_consts[1])))
	a6j = *(*int32)(unsafe.Add(a, uint32(agb)+uint32(_consts[305])))
	a6k = m.Env.PyDict_SetItem(m, a6i, a6j, ef)
	a = m.M
	if !(0 <= a6k) {
		vt = 0
		c = vt
		h = b4
		d = vt
		e = ef
		f = aB
		g = vt
		i = aK
		goto a
	}
	agc = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < agc {
		goto i8
	}
	agd = agc + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = agd
	if agd != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
i8:
	vu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	age = *(*int32)(unsafe.Add(a, uint32(vu)))
	if 1073741823 < age {
		goto i9
	}
	agf = age + -1
	*(*int32)(unsafe.Add(a, uint32(vu))) = agf
	if agf != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, vu)
	a = m.M
i9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	agg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < agg {
		goto ja
	}
	agh = agg + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = agh
	if agh != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ja:
	vv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agi = *(*int32)(unsafe.Add(a, uint32(vv)))
	if 1073741823 < agi {
		goto jb
	}
	agj = agi + -1
	*(*int32)(unsafe.Add(a, uint32(vv))) = agj
	if agj != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, vv)
	a = m.M
jb:
	agk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = agk
	a6l = m.G1
	a6m = *(*int32)(unsafe.Add(a, uint32(a6l)+uint32(_consts[285])))
	vw = Fn5548(m, a6m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vw
	if vw == agk {
		alJ = aK
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vw
	bt = 1
	bu = m.Env.PyTuple_FromArray(m, b+64, bt)
	a = m.M
	if bu == 0 {
		alJ = bt
		goto jc
	}
	vx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agl = *(*int32)(unsafe.Add(a, uint32(vx)))
	if 1073741823 < agl {
		goto jd
	}
	agm = agl + -1
	*(*int32)(unsafe.Add(a, uint32(vx))) = agm
	if agm != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, vx)
	a = m.M
jd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bu
	agn = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < agn {
		ago = bu
		goto wu
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = agn + 1
	a6n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ago = a6n
wu:
	agp = Fn5541(m, ago)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = agp
	if agp == 0 {
		goto bl
	}
	vy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agq = *(*int32)(unsafe.Add(a, uint32(vy)))
	if 1073741823 < agq {
		goto je
	}
	agr = agq + -1
	*(*int32)(unsafe.Add(a, uint32(vy))) = agr
	if agr != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, vy)
	a = m.M
je:
	vz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vz
	a6o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vA = Fn5542(m, vz, a6o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vA
	if vA == vz {
		goto bl
	}
	ags = m.G1
	a6p = *(*int32)(unsafe.Add(a, uint32(b)+40))
	agt = *(*int32)(unsafe.Add(a, uint32(ags)+uint32(_consts[314])))
	agu = 0
	a6q = *(*int32)(unsafe.Add(a, uint32(ags)+uint32(_consts[51])))
	S = Fn5543(m, vA, a6p, agt, agt, agu, a6q)
	a = m.M
	if S == agu {
		goto bl
	}
	a6r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a6r == bu {
		goto jf
	}
	a6s = m.G1
	a6t = m.Env.PyDict_SetItemString(m, S, a6s+79663, bu)
	a = m.M
	if 0 <= a6t {
		goto jf
	}
	agv = 0
	alG = agv
	alH = agv
	alI = S
wv:
	ks = alG
	kt = alH
	ku = alI
	kv = bu
bm:
	c = ks
	h = 382
	d = kt
	e = ku
	f = kv
	g = 0
	i = bt
	goto a
jc:
	g0 = 0
	c = g0
	h = 382
	d = g0
	e = g0
	f = g0
	g = g0
	i = alJ
	goto a
bl:
	w4 = 0
	alG = w4
	alH = w4
	alI = w4
	goto wv
jf:
	agw = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < agw {
		goto jg
	}
	agx = agw + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = agx
	if agx != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
jg:
	b5 = m.Env.PyDict_New(m)
	a = m.M
	if b5 == 0 {
		kg = 0
		c = kg
		h = 382
		d = kg
		e = S
		f = kg
		g = kg
		i = bt
		goto a
	}
	agy = m.G1
	a6u = *(*int32)(unsafe.Add(a, uint32(agy)+uint32(_consts[286])))
	a6v = *(*int32)(unsafe.Add(a, uint32(agy)+uint32(_consts[280])))
	a6w = m.Env.PyDict_SetItem(m, b5, a6u, a6v)
	a = m.M
	if a6w < 0 {
		goto bn
	}
	agz = m.G1
	a6x = *(*int32)(unsafe.Add(a, uint32(agz)+uint32(_consts[315])))
	a6y = *(*int32)(unsafe.Add(a, uint32(agz)+uint32(_consts[305])))
	a6z = m.Env.PyDict_SetItem(m, b5, a6x, a6y)
	a = m.M
	if a6z < 0 {
		goto bn
	}
	a6A = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a6B = m.G23
	a6C = m.G1
	agA = *(*int32)(unsafe.Add(a, uint32(a6C)+uint32(_consts[91])))
	if a6A != a6B {
		goto ww
	}
	a6D = m.Env.PyDict_SetItem(m, S, agA, b5)
	a = m.M
	agB = a6D
wx:
	if agB < 0 {
		goto bn
	}
	agC = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < agC {
		goto jh
	}
	agD = agC + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = agD
	if agD != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
jh:
	a6F = m.G1
	a6G = *(*int32)(unsafe.Add(a, uint32(a6F)+uint32(_consts[41])))
	agE = Fn5548(m, a6G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = agE
	fE = 383
	if agE == 0 {
		hp = fE
		hq = S
		hr = bt
		goto ah
	}
	a6H = m.G1
	a6I = *(*int32)(unsafe.Add(a, uint32(a6H)+uint32(_consts[280])))
	cx = Fn5548(m, a6I)
	a = m.M
	if cx == 0 {
		hp = fE
		hq = S
		hr = bt
		goto ah
	}
	a6J = m.G1
	agF = *(*int32)(unsafe.Add(a, uint32(a6J)+uint32(_consts[283])))
	a6K = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	agG = *(*int32)(unsafe.Add(a, uint32(a6K)+72))
	if agG == 0 {
		goto wy
	}
	a6L = m.T0[agG].(func(*base.Module, int32, int32) int32)(m, cx, agF)
	a = m.M
	eg = a6L
wz:
	if eg != 0 {
		goto wA
	}
	s = 0
	t = fE
	u = cx
	v = S
	w = bt
	goto c
bn:
	alF = 0
	ks = alF
	kt = alF
	ku = S
	kv = b5
	goto bm
ww:
	a6E = m.Env.PyObject_SetItem(m, S, agA, b5)
	a = m.M
	agB = a6E
	goto wx
wy:
	a6M = m.Env.PyObject_GetAttr(m, cx, agF)
	a = m.M
	eg = a6M
	goto wz
wA:
	agH = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < agH {
		goto ji
	}
	agI = agH + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = agI
	if agI != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ji:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	vB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vB
	agJ = m.G1
	a6N = *(*int32)(unsafe.Add(a, uint32(agJ)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6N
	eh = *(*int32)(unsafe.Add(a, uint32(agJ)+uint32(_consts[199])))
	if eh == 0 {
		n = eg
		o = fE
		p = vB
		q = S
		r = bt
		goto d
	}
	agK = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < agK {
		goto wB
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = agK + 1
wB:
	a6O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ei = m.Env.PyObject_Vectorcall(m, a6O, b+68, int32(-2147483648), eh)
	a = m.M
	agL = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < agL {
		goto jj
	}
	agM = agL + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = agM
	if agM != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
jj:
	agN = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < agN {
		goto jk
	}
	agO = agN + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = agO
	if agO != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
jk:
	vC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	agP = *(*int32)(unsafe.Add(a, uint32(vC)))
	if 1073741823 < agP {
		goto jl
	}
	agQ = agP + -1
	*(*int32)(unsafe.Add(a, uint32(vC))) = agQ
	if agQ != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, vC)
	a = m.M
jl:
	vD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = vD
	if ei == vD {
		n = vD
		o = fE
		p = vB
		q = S
		r = bt
		goto d
	}
	a6P = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a6Q = m.G23
	a6R = m.G1
	agR = *(*int32)(unsafe.Add(a, uint32(a6R)+uint32(_consts[286])))
	if a6P != a6Q {
		goto wC
	}
	a6S = m.Env.PyDict_SetItem(m, S, agR, ei)
	a = m.M
	agS = a6S
wD:
	if 0 <= agS {
		goto wE
	}
	vE = 0
	c = vE
	h = fE
	d = vE
	e = S
	f = ei
	g = vE
	i = bt
	goto a
wC:
	a6T = m.Env.PyObject_SetItem(m, S, agR, ei)
	a = m.M
	agS = a6T
	goto wD
wE:
	agT = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < agT {
		goto jm
	}
	agU = agT + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = agU
	if agU != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
jm:
	a6U = m.G1
	a6V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a6W = *(*int32)(unsafe.Add(a, uint32(a6U)+uint32(_consts[314])))
	a6X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ej = Fn5546(m, a6V, a6W, a6X, S, 0)
	a = m.M
	if ej == 0 {
		vF = 0
		ks = vF
		kt = vF
		ku = S
		kv = vF
		goto bm
	}
	a6Y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ej)
	a = m.M
	agV = m.G1
	a6Z = *(*int32)(unsafe.Add(a, uint32(agV)+uint32(_consts[1])))
	a60 = *(*int32)(unsafe.Add(a, uint32(agV)+uint32(_consts[314])))
	a61 = m.Env.PyDict_SetItem(m, a6Z, a60, ej)
	a = m.M
	if !(0 <= a61) {
		agW = 0
		ks = agW
		kt = agW
		ku = S
		kv = ej
		goto bm
	}
	agX = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < agX {
		goto jn
	}
	agY = agX + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = agY
	if agY != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
jn:
	agZ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < agZ {
		goto jo
	}
	ag0 = agZ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ag0
	if ag0 != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
jo:
	vG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ag1 = *(*int32)(unsafe.Add(a, uint32(vG)))
	if 1073741823 < ag1 {
		goto jp
	}
	ag2 = ag1 + -1
	*(*int32)(unsafe.Add(a, uint32(vG))) = ag2
	if ag2 != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, vG)
	a = m.M
jp:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	vH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ag3 = *(*int32)(unsafe.Add(a, uint32(vH)))
	if 1073741823 < ag3 {
		goto jq
	}
	ag4 = ag3 + -1
	*(*int32)(unsafe.Add(a, uint32(vH))) = ag4
	if ag4 != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, vH)
	a = m.M
jq:
	ag5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag5
	a62 = m.G1
	a63 = *(*int32)(unsafe.Add(a, uint32(a62)+uint32(_consts[285])))
	vI = Fn5548(m, a63)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vI
	if vI == ag5 {
		alE = bt
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vI
	b6 = 1
	ag6 = m.Env.PyTuple_FromArray(m, b+64, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag6
	if ag6 == 0 {
		alE = b6
		goto jr
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ag7 = *(*int32)(unsafe.Add(a, uint32(vJ)))
	if 1073741823 < ag7 {
		goto js
	}
	ag8 = ag7 + -1
	*(*int32)(unsafe.Add(a, uint32(vJ))) = ag8
	if ag8 != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, vJ)
	a = m.M
js:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kh
	ag9 = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < ag9 {
		aha = kh
		goto wF
	}
	*(*int32)(unsafe.Add(a, uint32(kh))) = ag9 + 1
	a64 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aha = a64
wF:
	aL = Fn5541(m, aha)
	a = m.M
	if aL != 0 {
		goto wG
	}
	ki = 0
	w0 = ki
	w1 = ki
	w2 = ki
	w3 = ki
jt:
	c = w0
	h = 387
	d = w1
	e = w2
	f = w3
	g = 0
	i = b6
	goto a
jr:
	gZ = 0
	c = gZ
	h = 387
	d = gZ
	e = gZ
	f = gZ
	g = gZ
	i = alE
	goto a
wG:
	vK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ahb = *(*int32)(unsafe.Add(a, uint32(vK)))
	if 1073741823 < ahb {
		goto ju
	}
	ahc = ahb + -1
	*(*int32)(unsafe.Add(a, uint32(vK))) = ahc
	if ahc != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, vK)
	a = m.M
ju:
	vL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vL
	vM = Fn5542(m, vL, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vM
	if vM == vL {
		goto jv
	}
	ahd = m.G1
	ahe = *(*int32)(unsafe.Add(a, uint32(ahd)+uint32(_consts[316])))
	ahf = 0
	a65 = *(*int32)(unsafe.Add(a, uint32(ahd)+uint32(_consts[51])))
	ao = Fn5543(m, vM, aL, ahe, ahe, ahf, a65)
	a = m.M
	if ao == ahf {
		goto jv
	}
	vN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aL == vN {
		kj = vN
		goto wH
	}
	a66 = m.G1
	a67 = m.Env.PyDict_SetItemString(m, ao, a66+79663, vN)
	a = m.M
	if a67 < 0 {
		goto S
	}
	a68 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kj = a68
wH:
	ahg = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < ahg {
		goto jw
	}
	ahh = ahg + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = ahh
	if ahh != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
jw:
	ahi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ahi
	vO = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vO
	if vO == ahi {
		goto S
	}
	ahj = m.G1
	a69 = *(*int32)(unsafe.Add(a, uint32(ahj)+uint32(_consts[286])))
	a7a = *(*int32)(unsafe.Add(a, uint32(ahj)+uint32(_consts[280])))
	a7b = m.Env.PyDict_SetItem(m, vO, a69, a7a)
	a = m.M
	if a7b < 0 {
		goto S
	}
	ahk = m.G1
	a7c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7d = *(*int32)(unsafe.Add(a, uint32(ahk)+uint32(_consts[317])))
	a7e = *(*int32)(unsafe.Add(a, uint32(ahk)+uint32(_consts[58])))
	a7f = m.Env.PyDict_SetItem(m, a7c, a7d, a7e)
	a = m.M
	if a7f < 0 {
		goto S
	}
	a7g = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a7h = m.G23
	a7i = m.G1
	ahl = *(*int32)(unsafe.Add(a, uint32(a7i)+uint32(_consts[91])))
	ahm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a7g != a7h {
		goto wI
	}
	a7j = m.Env.PyDict_SetItem(m, ao, ahl, ahm)
	a = m.M
	ahn = a7j
wJ:
	if ahn < 0 {
		goto S
	}
	vP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aho = *(*int32)(unsafe.Add(a, uint32(vP)))
	if 1073741823 < aho {
		goto jx
	}
	ahp = aho + -1
	*(*int32)(unsafe.Add(a, uint32(vP))) = ahp
	if ahp != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, vP)
	a = m.M
jx:
	ahq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ahq
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ahq
	vQ = 388
	a7l = m.G1
	a7m = *(*int32)(unsafe.Add(a, uint32(a7l)+uint32(_consts[41])))
	ek = Fn5548(m, a7m)
	a = m.M
	if ek != 0 {
		goto wK
	}
	vR = 0
	c = vR
	h = vQ
	d = vR
	e = aL
	f = ao
	g = vR
	i = b6
	goto a
jv:
	wZ = 0
	w0 = wZ
	w1 = wZ
	w2 = aL
	w3 = wZ
	goto jt
S:
	alD = 0
	w0 = alD
	w1 = alD
	w2 = aL
	w3 = ao
	goto jt
wI:
	a7k = m.Env.PyObject_SetItem(m, ao, ahl, ahm)
	a = m.M
	ahn = a7k
	goto wJ
wK:
	a7n = m.G1
	a7o = *(*int32)(unsafe.Add(a, uint32(a7n)+uint32(_consts[280])))
	cy = Fn5548(m, a7o)
	a = m.M
	if cy != 0 {
		goto wL
	}
	alC = 0
wM:
	c = alC
	h = 389
	d = ek
	e = aL
	f = ao
	g = 0
	i = b6
	goto a
wL:
	a7p = m.G1
	ahr = *(*int32)(unsafe.Add(a, uint32(a7p)+uint32(_consts[284])))
	a7q = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	ahs = *(*int32)(unsafe.Add(a, uint32(a7q)+72))
	if ahs == 0 {
		goto wN
	}
	a7r = m.T0[ahs].(func(*base.Module, int32, int32) int32)(m, cy, ahr)
	a = m.M
	el = a7r
wO:
	if el != 0 {
		goto wP
	}
	alC = cy
	goto wM
wN:
	a7s = m.Env.PyObject_GetAttr(m, cy, ahr)
	a = m.M
	el = a7s
	goto wO
wP:
	aht = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aht {
		goto jy
	}
	ahu = aht + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ahu
	if ahu != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
jy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = el
	a7t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7t
	ahv = m.G1
	a7u = *(*int32)(unsafe.Add(a, uint32(ahv)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7u
	em = *(*int32)(unsafe.Add(a, uint32(ahv)+uint32(_consts[199])))
	if em != 0 {
		goto wQ
	}
	ahE = ek
	ahF = el
wR:
	c = 0
	h = vQ
	d = ahE
	e = aL
	f = ao
	g = ahF
	i = b6
	goto a
wS:
	a7x = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a7y = m.G23
	a7z = m.G1
	ahG = *(*int32)(unsafe.Add(a, uint32(a7z)+uint32(_consts[286])))
	if a7x != a7y {
		goto wT
	}
	a7A = m.Env.PyDict_SetItem(m, ao, ahG, vS)
	a = m.M
	ahH = a7A
wU:
	if 0 <= ahH {
		goto wV
	}
	vT = 0
	c = vT
	h = vQ
	d = vT
	e = aL
	f = ao
	g = vT
	i = b6
	goto a
wQ:
	ahw = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < ahw {
		goto wW
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = ahw + 1
wW:
	a7v = m.Env.PyObject_Vectorcall(m, ek, b+68, int32(-2147483648), em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7v
	a7w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5528(m, a7w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ahx = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < ahx {
		goto jz
	}
	ahy = ahx + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = ahy
	if ahy != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
jz:
	ahz = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < ahz {
		goto jA
	}
	ahA = ahz + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = ahA
	if ahA != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
jA:
	ahB = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < ahB {
		goto jB
	}
	ahC = ahB + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = ahC
	if ahC != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
jB:
	vS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if vS != 0 {
		goto wS
	}
	ahD = 0
	ahE = ahD
	ahF = ahD
	goto wR
wT:
	a7B = m.Env.PyObject_SetItem(m, ao, ahG, vS)
	a = m.M
	ahH = a7B
	goto wU
wV:
	vU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahI = *(*int32)(unsafe.Add(a, uint32(vU)))
	if 1073741823 < ahI {
		goto jC
	}
	ahJ = ahI + -1
	*(*int32)(unsafe.Add(a, uint32(vU))) = ahJ
	if ahJ != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, vU)
	a = m.M
jC:
	vV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vV
	a7C = m.G1
	a7D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a7E = *(*int32)(unsafe.Add(a, uint32(a7C)+uint32(_consts[316])))
	vW = Fn5546(m, a7D, a7E, aL, ao, vV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vW
	if vW == vV {
		goto S
	}
	a7F = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vW)
	a = m.M
	ahK = m.G1
	a7G = *(*int32)(unsafe.Add(a, uint32(ahK)+uint32(_consts[1])))
	a7H = *(*int32)(unsafe.Add(a, uint32(ahK)+uint32(_consts[316])))
	a7I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7J = m.Env.PyDict_SetItem(m, a7G, a7H, a7I)
	a = m.M
	if a7J < 0 {
		goto S
	}
	vX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahL = *(*int32)(unsafe.Add(a, uint32(vX)))
	if 1073741823 < ahL {
		goto jD
	}
	ahM = ahL + -1
	*(*int32)(unsafe.Add(a, uint32(vX))) = ahM
	if ahM != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, vX)
	a = m.M
jD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ahN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ahN {
		goto jE
	}
	ahO = ahN + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ahO
	if ahO != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
jE:
	vY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ahP = *(*int32)(unsafe.Add(a, uint32(vY)))
	if 1073741823 < ahP {
		goto jF
	}
	ahQ = ahP + -1
	*(*int32)(unsafe.Add(a, uint32(vY))) = ahQ
	if ahQ != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, vY)
	a = m.M
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ahR = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ahR {
		goto jG
	}
	ahS = ahR + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ahS
	if ahS != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
jG:
	a7K = m.G1
	a7L = *(*int32)(unsafe.Add(a, uint32(a7K)+uint32(_consts[288])))
	en = Fn5548(m, a7L)
	a = m.M
	if en != 0 {
		goto wX
	}
	vZ = 0
	fL = vZ
	fM = vZ
	fN = vZ
ao:
	gV = fL
	gW = fM
	gX = fN
	gY = 0
aE:
	c = gV
	h = 394
	d = gW
	e = gX
	f = gY
	g = 0
	i = b6
	goto a
wX:
	a7M = m.G1
	a7N = *(*int32)(unsafe.Add(a, uint32(a7M)+uint32(_consts[289])))
	v0 = Fn5548(m, a7N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v0
	if v0 == 0 {
		ahT = 0
		fL = ahT
		fM = ahT
		fN = en
		goto ao
	}
	eo = Fn5551(m, en, v0)
	a = m.M
	if eo == 0 {
		ahU = 0
		fL = ahU
		fM = ahU
		fN = en
		goto ao
	}
	ahV = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < ahV {
		goto jH
	}
	ahW = ahV + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = ahW
	if ahW != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
jH:
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ahX = *(*int32)(unsafe.Add(a, uint32(v1)))
	if 1073741823 < ahX {
		goto jI
	}
	ahY = ahX + -1
	*(*int32)(unsafe.Add(a, uint32(v1))) = ahY
	if ahY != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, v1)
	a = m.M
jI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	a7O = m.G1
	a7P = *(*int32)(unsafe.Add(a, uint32(a7O)+uint32(_consts[314])))
	v2 = Fn5548(m, a7P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v2
	if v2 == 0 {
		v3 = 0
		gV = v3
		gW = v3
		gX = v3
		gY = eo
		goto aE
	}
	ep = Fn5551(m, eo, v2)
	a = m.M
	if ep == 0 {
		v4 = 0
		gV = v4
		gW = v4
		gX = v4
		gY = eo
		goto aE
	}
	ahZ = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < ahZ {
		goto jJ
	}
	ah0 = ahZ + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = ah0
	if ah0 != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
jJ:
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah1 = *(*int32)(unsafe.Add(a, uint32(v5)))
	if 1073741823 < ah1 {
		goto jK
	}
	ah2 = ah1 + -1
	*(*int32)(unsafe.Add(a, uint32(v5))) = ah2
	if ah2 != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, v5)
	a = m.M
jK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	a7Q = m.G1
	a7R = *(*int32)(unsafe.Add(a, uint32(a7Q)+uint32(_consts[316])))
	v6 = Fn5548(m, a7R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v6
	if v6 == 0 {
		ah3 = 0
		fL = ah3
		fM = ah3
		fN = ep
		goto ao
	}
	eq = Fn5551(m, ep, v6)
	a = m.M
	if eq == 0 {
		ah4 = 0
		fL = ah4
		fM = ah4
		fN = ep
		goto ao
	}
	ah5 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ah5 {
		goto jL
	}
	ah6 = ah5 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = ah6
	if ah6 != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
jL:
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah7 = *(*int32)(unsafe.Add(a, uint32(v7)))
	if 1073741823 < ah7 {
		goto jM
	}
	ah8 = ah7 + -1
	*(*int32)(unsafe.Add(a, uint32(v7))) = ah8
	if ah8 != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, v7)
	a = m.M
jM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	a7S = m.G1
	a7T = *(*int32)(unsafe.Add(a, uint32(a7S)+uint32(_consts[291])))
	v8 = Fn5548(m, a7T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v8
	if v8 == 0 {
		v9 = 0
		gV = v9
		gW = v9
		gX = v9
		gY = eq
		goto aE
	}
	fF = Fn5551(m, eq, v8)
	a = m.M
	if fF == 0 {
		wa = 0
		gV = wa
		gW = wa
		gX = wa
		gY = eq
		goto aE
	}
	ah9 = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < ah9 {
		goto jN
	}
	aia = ah9 + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = aia
	if aia != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
jN:
	wb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aib = *(*int32)(unsafe.Add(a, uint32(wb)))
	if 1073741823 < aib {
		goto jO
	}
	aic = aib + -1
	*(*int32)(unsafe.Add(a, uint32(wb))) = aic
	if aic != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, wb)
	a = m.M
jO:
	aid = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aid
	aie = m.G1
	a7U = *(*int32)(unsafe.Add(a, uint32(aie)+uint32(_consts[1])))
	a7V = *(*int32)(unsafe.Add(a, uint32(aie)+uint32(_consts[318])))
	a7W = m.Env.PyDict_SetItem(m, a7U, a7V, fF)
	a = m.M
	if !(aid <= a7W) {
		aif = 0
		fL = aif
		fM = aif
		fN = fF
		goto ao
	}
	aig = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < aig {
		goto jP
	}
	aih = aig + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = aih
	if aih != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
jP:
	a7X = m.G1
	a7Y = *(*int32)(unsafe.Add(a, uint32(a7X)+uint32(_consts[80])))
	fG = Fn5548(m, a7Y)
	a = m.M
	if fG != 0 {
		goto wY
	}
	kk = 0
	gQ = kk
	gR = kk
	gS = kk
	gT = kk
	gU = b6
aF:
	c = gQ
	h = 397
	d = gR
	e = gS
	f = gT
	g = 0
	i = gU
	goto a
wY:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fG
	er = 1
	aii = m.Env.PyTuple_FromArray(m, b+64, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aii
	if aii == 0 {
		wc = 0
		gQ = wc
		gR = wc
		gS = fG
		gT = wc
		gU = er
		goto aF
	}
	aij = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < aij {
		goto jQ
	}
	aik = aij + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = aik
	if aik != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
jQ:
	es = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ail = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < ail {
		goto wZ
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = ail + 1
wZ:
	bv = Fn5541(m, es)
	a = m.M
	if bv == 0 {
		wd = 0
		gQ = wd
		gR = wd
		gS = es
		gT = wd
		gU = er
		goto aF
	}
	aim = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < aim {
		goto jR
	}
	ain = aim + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = ain
	if ain != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
jR:
	cz = Fn5542(m, 0, bv)
	a = m.M
	if cz == 0 {
		we = 0
		gQ = we
		gR = we
		gS = we
		gT = bv
		gU = er
		goto aF
	}
	aio = m.G1
	aip = *(*int32)(unsafe.Add(a, uint32(aio)+uint32(_consts[319])))
	aiq = 0
	a7Z = *(*int32)(unsafe.Add(a, uint32(aio)+uint32(_consts[51])))
	wf = Fn5543(m, cz, bv, aip, aip, aiq, a7Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wf
	if wf == aiq {
		goto j
	}
	wg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bv == wg {
		kl = wg
		goto w0
	}
	a70 = m.G1
	a71 = m.Env.PyDict_SetItemString(m, wf, a70+79663, wg)
	a = m.M
	if a71 < 0 {
		goto j
	}
	a72 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kl = a72
w0:
	air = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < air {
		goto jS
	}
	ais = air + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = ais
	if ais != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
jS:
	ait = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ait
	wh = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = wh
	if wh == ait {
		goto j
	}
	aiu = m.G1
	a73 = *(*int32)(unsafe.Add(a, uint32(aiu)+uint32(_consts[320])))
	a74 = *(*int32)(unsafe.Add(a, uint32(aiu)+uint32(_consts[321])))
	a75 = m.Env.PyDict_SetItem(m, wh, a73, a74)
	a = m.M
	if a75 < 0 {
		goto j
	}
	aiv = m.G1
	a76 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a77 = *(*int32)(unsafe.Add(a, uint32(aiv)+uint32(_consts[262])))
	a78 = *(*int32)(unsafe.Add(a, uint32(aiv)+uint32(_consts[322])))
	a79 = m.Env.PyDict_SetItem(m, a76, a77, a78)
	a = m.M
	if a79 < 0 {
		goto j
	}
	aiw = m.G1
	a8a = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8b = *(*int32)(unsafe.Add(a, uint32(aiw)+uint32(_consts[248])))
	a8c = *(*int32)(unsafe.Add(a, uint32(aiw)+uint32(_consts[323])))
	a8d = m.Env.PyDict_SetItem(m, a8a, a8b, a8c)
	a = m.M
	if a8d < 0 {
		goto j
	}
	aix = m.G1
	a8e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8f = *(*int32)(unsafe.Add(a, uint32(aix)+uint32(_consts[189])))
	a8g = *(*int32)(unsafe.Add(a, uint32(aix)+uint32(_consts[232])))
	a8h = m.Env.PyDict_SetItem(m, a8e, a8f, a8g)
	a = m.M
	if a8h < 0 {
		goto j
	}
	aiy = m.G1
	a8i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8j = *(*int32)(unsafe.Add(a, uint32(aiy)+uint32(_consts[324])))
	a8k = *(*int32)(unsafe.Add(a, uint32(aiy)+uint32(_consts[325])))
	a8l = m.Env.PyDict_SetItem(m, a8i, a8j, a8k)
	a = m.M
	if a8l < 0 {
		goto j
	}
	aiz = m.G1
	a8m = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8n = *(*int32)(unsafe.Add(a, uint32(aiz)+uint32(_consts[225])))
	a8o = *(*int32)(unsafe.Add(a, uint32(aiz)+uint32(_consts[255])))
	a8p = m.Env.PyDict_SetItem(m, a8m, a8n, a8o)
	a = m.M
	if a8p < 0 {
		goto j
	}
	aiA = m.G1
	a8q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8r = *(*int32)(unsafe.Add(a, uint32(aiA)+uint32(_consts[326])))
	a8s = *(*int32)(unsafe.Add(a, uint32(aiA)+uint32(_consts[327])))
	a8t = m.Env.PyDict_SetItem(m, a8q, a8r, a8s)
	a = m.M
	if a8t < 0 {
		goto j
	}
	aiB = m.G1
	a8u = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8v = *(*int32)(unsafe.Add(a, uint32(aiB)+uint32(_consts[256])))
	a8w = *(*int32)(unsafe.Add(a, uint32(aiB)+uint32(_consts[257])))
	a8x = m.Env.PyDict_SetItem(m, a8u, a8v, a8w)
	a = m.M
	if a8x < 0 {
		goto j
	}
	aiC = m.G1
	a8y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8z = *(*int32)(unsafe.Add(a, uint32(aiC)+uint32(_consts[264])))
	a8A = *(*int32)(unsafe.Add(a, uint32(aiC)+uint32(_consts[328])))
	a8B = m.Env.PyDict_SetItem(m, a8y, a8z, a8A)
	a = m.M
	if a8B < 0 {
		goto j
	}
	aiD = m.G1
	a8C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8D = *(*int32)(unsafe.Add(a, uint32(aiD)+uint32(_consts[329])))
	a8E = *(*int32)(unsafe.Add(a, uint32(aiD)+uint32(_consts[330])))
	a8F = m.Env.PyDict_SetItem(m, a8C, a8D, a8E)
	a = m.M
	if a8F < 0 {
		goto j
	}
	wi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8G = *(*int32)(unsafe.Add(a, uint32(wi)+4))
	a8H = m.G23
	a8I = m.G1
	aiE = *(*int32)(unsafe.Add(a, uint32(a8I)+uint32(_consts[91])))
	aiF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a8G != a8H {
		goto w1
	}
	a8J = m.Env.PyDict_SetItem(m, wi, aiE, aiF)
	a = m.M
	aiG = a8J
w2:
	if aiG < 0 {
		goto j
	}
	wj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aiH = *(*int32)(unsafe.Add(a, uint32(wj)))
	if 1073741823 < aiH {
		goto jT
	}
	aiI = aiH + -1
	*(*int32)(unsafe.Add(a, uint32(wj))) = aiI
	if aiI != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, wj)
	a = m.M
jT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	wk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8L = *(*int32)(unsafe.Add(a, uint32(wk)+4))
	a8M = m.G23
	a8N = m.G1
	aiJ = *(*int32)(unsafe.Add(a, uint32(a8N)+uint32(_consts[320])))
	if a8L != a8M {
		goto w3
	}
	a8O = m.G5
	a8P = m.Env.PyDict_SetItem(m, wk, aiJ, a8O)
	a = m.M
	aiK = a8P
w4:
	aiL = 0
	if aiL <= aiK {
		goto w5
	}
	bP = 398
	bQ = aiL
B:
	alA = 0
	c = alA
	h = bP
	d = alA
	e = cz
	f = bv
	g = bQ
	i = er
	goto a
j:
	alB = 0
	gQ = alB
	gR = alB
	gS = cz
	gT = bv
	gU = er
	goto aF
w1:
	a8K = m.Env.PyObject_SetItem(m, wi, aiE, aiF)
	a = m.M
	aiG = a8K
	goto w2
w3:
	a8Q = m.G5
	a8R = m.Env.PyObject_SetItem(m, wk, aiJ, a8Q)
	a = m.M
	aiK = a8R
	goto w4
w5:
	wl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8S = *(*int32)(unsafe.Add(a, uint32(wl)+4))
	a8T = m.G23
	a8U = m.G1
	aiM = *(*int32)(unsafe.Add(a, uint32(a8U)+uint32(_consts[262])))
	if a8S != a8T {
		goto w6
	}
	a8V = m.G5
	a8W = m.Env.PyDict_SetItem(m, wl, aiM, a8V)
	a = m.M
	aiN = a8W
w7:
	aiO = 0
	if aiO <= aiN {
		goto w8
	}
	bP = 399
	bQ = aiO
	goto B
w6:
	a8X = m.G5
	a8Y = m.Env.PyObject_SetItem(m, wl, aiM, a8X)
	a = m.M
	aiN = a8Y
	goto w7
w8:
	wm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8Z = *(*int32)(unsafe.Add(a, uint32(wm)+4))
	a80 = m.G23
	a81 = m.G1
	aiP = *(*int32)(unsafe.Add(a, uint32(a81)+uint32(_consts[248])))
	if a8Z != a80 {
		goto w9
	}
	a82 = m.G5
	a83 = m.Env.PyDict_SetItem(m, wm, aiP, a82)
	a = m.M
	aiQ = a83
xa:
	aiR = 0
	if aiR <= aiQ {
		goto xb
	}
	bP = 400
	bQ = aiR
	goto B
w9:
	a84 = m.G5
	a85 = m.Env.PyObject_SetItem(m, wm, aiP, a84)
	a = m.M
	aiQ = a85
	goto xa
xb:
	wn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a86 = *(*int32)(unsafe.Add(a, uint32(wn)+4))
	a87 = m.G23
	a88 = m.G1
	aiS = *(*int32)(unsafe.Add(a, uint32(a88)+uint32(_consts[189])))
	if a86 != a87 {
		goto xc
	}
	a89 = m.G5
	a9a = m.Env.PyDict_SetItem(m, wn, aiS, a89)
	a = m.M
	aiT = a9a
xd:
	aiU = 0
	if aiU <= aiT {
		goto xe
	}
	bP = 401
	bQ = aiU
	goto B
xc:
	a9b = m.G5
	a9c = m.Env.PyObject_SetItem(m, wn, aiS, a9b)
	a = m.M
	aiT = a9c
	goto xd
xe:
	wo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9d = *(*int32)(unsafe.Add(a, uint32(wo)+4))
	a9e = m.G23
	a9f = m.G1
	aiV = *(*int32)(unsafe.Add(a, uint32(a9f)+uint32(_consts[324])))
	if a9d != a9e {
		goto xf
	}
	a9g = m.G5
	a9h = m.Env.PyDict_SetItem(m, wo, aiV, a9g)
	a = m.M
	aiW = a9h
xg:
	aiX = 0
	if aiX <= aiW {
		goto xh
	}
	bP = 402
	bQ = aiX
	goto B
xf:
	a9i = m.G5
	a9j = m.Env.PyObject_SetItem(m, wo, aiV, a9i)
	a = m.M
	aiW = a9j
	goto xg
xh:
	wp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9k = *(*int32)(unsafe.Add(a, uint32(wp)+4))
	a9l = m.G23
	a9m = m.G1
	aiY = *(*int32)(unsafe.Add(a, uint32(a9m)+uint32(_consts[225])))
	if a9k != a9l {
		goto xi
	}
	a9n = m.G5
	a9o = m.Env.PyDict_SetItem(m, wp, aiY, a9n)
	a = m.M
	aiZ = a9o
xj:
	ai0 = 0
	if ai0 <= aiZ {
		goto xk
	}
	bP = 403
	bQ = ai0
	goto B
xi:
	a9p = m.G5
	a9q = m.Env.PyObject_SetItem(m, wp, aiY, a9p)
	a = m.M
	aiZ = a9q
	goto xj
xk:
	wq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9r = *(*int32)(unsafe.Add(a, uint32(wq)+4))
	a9s = m.G23
	a9t = m.G1
	ai1 = *(*int32)(unsafe.Add(a, uint32(a9t)+uint32(_consts[326])))
	if a9r != a9s {
		goto xl
	}
	a9u = m.G5
	a9v = m.Env.PyDict_SetItem(m, wq, ai1, a9u)
	a = m.M
	ai2 = a9v
xm:
	ai3 = 0
	if ai3 <= ai2 {
		goto xn
	}
	bP = 404
	bQ = ai3
	goto B
xl:
	a9w = m.G5
	a9x = m.Env.PyObject_SetItem(m, wq, ai1, a9w)
	a = m.M
	ai2 = a9x
	goto xm
xn:
	wr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9y = *(*int32)(unsafe.Add(a, uint32(wr)+4))
	a9z = m.G23
	a9A = m.G1
	ai4 = *(*int32)(unsafe.Add(a, uint32(a9A)+uint32(_consts[256])))
	if a9y != a9z {
		goto xo
	}
	a9B = m.G5
	a9C = m.Env.PyDict_SetItem(m, wr, ai4, a9B)
	a = m.M
	ai5 = a9C
xp:
	ai6 = 0
	if ai6 <= ai5 {
		goto xq
	}
	bP = 405
	bQ = ai6
	goto B
xo:
	a9D = m.G5
	a9E = m.Env.PyObject_SetItem(m, wr, ai4, a9D)
	a = m.M
	ai5 = a9E
	goto xp
xq:
	ws = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9F = *(*int32)(unsafe.Add(a, uint32(ws)+4))
	a9G = m.G23
	a9H = m.G1
	ai7 = *(*int32)(unsafe.Add(a, uint32(a9H)+uint32(_consts[264])))
	if a9F != a9G {
		goto xr
	}
	a9I = m.G5
	a9J = m.Env.PyDict_SetItem(m, ws, ai7, a9I)
	a = m.M
	ai8 = a9J
xs:
	ai9 = 0
	if ai9 <= ai8 {
		goto xt
	}
	bP = 407
	bQ = ai9
	goto B
xr:
	a9K = m.G5
	a9L = m.Env.PyObject_SetItem(m, ws, ai7, a9K)
	a = m.M
	ai8 = a9L
	goto xs
xt:
	wt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9M = *(*int32)(unsafe.Add(a, uint32(wt)+4))
	a9N = m.G23
	a9O = m.G1
	aja = *(*int32)(unsafe.Add(a, uint32(a9O)+uint32(_consts[329])))
	if a9M != a9N {
		goto xu
	}
	a9P = m.G5
	a9Q = m.Env.PyDict_SetItem(m, wt, aja, a9P)
	a = m.M
	ajb = a9Q
xv:
	ajc = 0
	if ajc <= ajb {
		goto xw
	}
	bP = 408
	bQ = ajc
	goto B
xu:
	a9R = m.G5
	a9S = m.Env.PyObject_SetItem(m, wt, aja, a9R)
	a = m.M
	ajb = a9S
	goto xv
xw:
	a9T = m.G1
	a9U = *(*int32)(unsafe.Add(a, uint32(a9T)+uint32(_consts[319])))
	a9V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajd = 0
	wu = Fn5546(m, cz, a9U, bv, a9V, ajd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = wu
	if wu == ajd {
		goto j
	}
	a9W = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wu)
	a = m.M
	aje = m.G1
	a9X = *(*int32)(unsafe.Add(a, uint32(aje)+uint32(_consts[1])))
	a9Y = *(*int32)(unsafe.Add(a, uint32(aje)+uint32(_consts[319])))
	a9Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a90 = m.Env.PyDict_SetItem(m, a9X, a9Y, a9Z)
	a = m.M
	if a90 < 0 {
		goto j
	}
	wv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ajf = *(*int32)(unsafe.Add(a, uint32(wv)))
	if 1073741823 < ajf {
		goto jU
	}
	ajg = ajf + -1
	*(*int32)(unsafe.Add(a, uint32(wv))) = ajg
	if ajg != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, wv)
	a = m.M
jU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ww = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajh = *(*int32)(unsafe.Add(a, uint32(ww)))
	if 1073741823 < ajh {
		goto jV
	}
	aji = ajh + -1
	*(*int32)(unsafe.Add(a, uint32(ww))) = aji
	if aji != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, ww)
	a = m.M
jV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ajj = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ajj {
		goto jW
	}
	ajk = ajj + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = ajk
	if ajk != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
jW:
	ajl = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ajl {
		goto jX
	}
	ajm = ajl + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ajm
	if ajm != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
jX:
	b7 = 411
	a91 = m.G1
	a92 = *(*int32)(unsafe.Add(a, uint32(a91)+uint32(_consts[80])))
	fH = Fn5548(m, a92)
	a = m.M
	if fH == 0 {
		bx = b7
		by = er
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fH
	bb = 1
	aw = m.Env.PyTuple_FromArray(m, b+64, bb)
	a = m.M
	if aw == 0 {
		km = 0
		c = km
		h = b7
		d = km
		e = km
		f = fH
		g = km
		i = bb
		goto a
	}
	ajn = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < ajn {
		goto jY
	}
	ajo = ajn + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = ajo
	if ajo != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
jY:
	ajp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ajp {
		goto xx
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ajp + 1
xx:
	ajq = Fn5541(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ajq
	if ajq == 0 {
		wx = 0
		c = wx
		h = b7
		d = wx
		e = aw
		f = aw
		g = wx
		i = bb
		goto a
	}
	ajr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ajr {
		goto jZ
	}
	ajs = ajr + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ajs
	if ajs != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
jZ:
	a93 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQ = Fn5542(m, 0, a93)
	a = m.M
	if aQ == 0 {
		ajt = 0
		s = ajt
		t = b7
		u = ajt
		v = aw
		w = bb
		goto c
	}
	aju = m.G1
	a94 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajv = *(*int32)(unsafe.Add(a, uint32(aju)+uint32(_consts[331])))
	ajw = 0
	a95 = *(*int32)(unsafe.Add(a, uint32(aju)+uint32(_consts[51])))
	wy = Fn5543(m, aQ, a94, ajv, ajv, ajw, a95)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = wy
	if wy == ajw {
		goto j0
	}
	a96 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a96 == aw {
		goto xy
	}
	a97 = m.G1
	a98 = m.Env.PyDict_SetItemString(m, wy, a97+79663, aw)
	a = m.M
	if a98 < 0 {
		goto j0
	}
xy:
	ajx = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ajx {
		goto j1
	}
	ajy = ajx + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ajy
	if ajy != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
j1:
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO == 0 {
		xf = b7
		xg = aQ
		xh = bb
		goto bi
	}
	ajz = m.G1
	a99 = *(*int32)(unsafe.Add(a, uint32(ajz)+uint32(_consts[85])))
	baa = *(*int32)(unsafe.Add(a, uint32(ajz)+uint32(_consts[58])))
	bab = m.Env.PyDict_SetItem(m, bO, a99, baa)
	a = m.M
	if bab < 0 {
		goto aG
	}
	ajA = m.G1
	bac = *(*int32)(unsafe.Add(a, uint32(ajA)+uint32(_consts[97])))
	bad = *(*int32)(unsafe.Add(a, uint32(ajA)+uint32(_consts[86])))
	bae = m.Env.PyDict_SetItem(m, bO, bac, bad)
	a = m.M
	if bae < 0 {
		goto aG
	}
	ajB = m.G1
	baf = *(*int32)(unsafe.Add(a, uint32(ajB)+uint32(_consts[194])))
	bag = *(*int32)(unsafe.Add(a, uint32(ajB)+uint32(_consts[195])))
	bah = m.Env.PyDict_SetItem(m, bO, baf, bag)
	a = m.M
	if bah < 0 {
		goto aG
	}
	wz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bai = *(*int32)(unsafe.Add(a, uint32(wz)+4))
	baj = m.G23
	bak = m.G1
	ajC = *(*int32)(unsafe.Add(a, uint32(bak)+uint32(_consts[91])))
	if bai != baj {
		goto xz
	}
	bal = m.Env.PyDict_SetItem(m, wz, ajC, bO)
	a = m.M
	ajD = bal
xA:
	if ajD < 0 {
		goto aG
	}
	ajE = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ajE {
		goto j2
	}
	ajF = ajE + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ajF
	if ajF != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
j2:
	wA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ban = *(*int32)(unsafe.Add(a, uint32(wA)+4))
	bao = m.G23
	bap = m.G1
	ajG = *(*int32)(unsafe.Add(a, uint32(bap)+uint32(_consts[97])))
	if ban != bao {
		goto xB
	}
	baq = m.G5
	bar = m.Env.PyDict_SetItem(m, wA, ajG, baq)
	a = m.M
	ajH = bar
xC:
	ajI = 0
	if ajI <= ajH {
		goto xD
	}
	aR = 413
	aS = aQ
	aT = ajI
	aU = bb
	goto n
j0:
	wY = 0
	c = wY
	h = b7
	d = wY
	e = aw
	f = aQ
	g = wY
	i = bb
	goto a
aG:
	wX = 0
	c = wX
	h = b7
	d = wX
	e = bO
	f = aQ
	g = wX
	i = bb
	goto a
xz:
	bam = m.Env.PyObject_SetItem(m, wz, ajC, bO)
	a = m.M
	ajD = bam
	goto xA
xB:
	bas = m.G5
	bat = m.Env.PyObject_SetItem(m, wA, ajG, bas)
	a = m.M
	ajH = bat
	goto xC
xD:
	wB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bau = *(*int32)(unsafe.Add(a, uint32(wB)+4))
	bav = m.G23
	baw = m.G1
	ajJ = *(*int32)(unsafe.Add(a, uint32(baw)+uint32(_consts[194])))
	if bau != bav {
		goto xE
	}
	bax = m.G5
	bay = m.Env.PyDict_SetItem(m, wB, ajJ, bax)
	a = m.M
	ajK = bay
xF:
	ajL = 0
	if ajL <= ajK {
		goto xG
	}
	aR = 414
	aS = aQ
	aT = ajL
	aU = bb
	goto n
xE:
	baz = m.G5
	baA = m.Env.PyObject_SetItem(m, wB, ajJ, baz)
	a = m.M
	ajK = baA
	goto xF
xG:
	baB = m.G1
	baC = *(*int32)(unsafe.Add(a, uint32(baB)+uint32(_consts[331])))
	baD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	baE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ajM = 0
	et = Fn5546(m, aQ, baC, baD, baE, ajM)
	a = m.M
	if et == ajM {
		hF = b7
		hG = aQ
		hH = bb
		goto ad
	}
	baF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, et)
	a = m.M
	ajN = m.G1
	baG = *(*int32)(unsafe.Add(a, uint32(ajN)+uint32(_consts[1])))
	baH = *(*int32)(unsafe.Add(a, uint32(ajN)+uint32(_consts[331])))
	baI = m.Env.PyDict_SetItem(m, baG, baH, et)
	a = m.M
	if !(0 <= baI) {
		wC = 0
		c = wC
		h = b7
		d = wC
		e = et
		f = aQ
		g = wC
		i = bb
		goto a
	}
	ajO = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ajO {
		goto j3
	}
	ajP = ajO + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ajP
	if ajP != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
j3:
	wD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ajQ = *(*int32)(unsafe.Add(a, uint32(wD)))
	if 1073741823 < ajQ {
		goto j4
	}
	ajR = ajQ + -1
	*(*int32)(unsafe.Add(a, uint32(wD))) = ajR
	if ajR != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, wD)
	a = m.M
j4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ajS = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ajS {
		goto j5
	}
	ajT = ajS + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ajT
	if ajT != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j5:
	wE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajU = *(*int32)(unsafe.Add(a, uint32(wE)))
	if 1073741823 < ajU {
		goto j6
	}
	ajV = ajU + -1
	*(*int32)(unsafe.Add(a, uint32(wE))) = ajV
	if ajV != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, wE)
	a = m.M
j6:
	ajW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ajW
	baJ = m.G1
	baK = *(*int32)(unsafe.Add(a, uint32(baJ)+uint32(_consts[80])))
	wF = Fn5548(m, baK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wF
	eu = 417
	if wF == ajW {
		bx = eu
		by = bb
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = wF
	aC = 1
	bw = m.Env.PyTuple_FromArray(m, b+64, aC)
	a = m.M
	if bw == 0 {
		bx = eu
		by = aC
		goto r
	}
	wG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajX = *(*int32)(unsafe.Add(a, uint32(wG)))
	if 1073741823 < ajX {
		goto j7
	}
	ajY = ajX + -1
	*(*int32)(unsafe.Add(a, uint32(wG))) = ajY
	if ajY != 0 {
		goto j7
	}
	m.Env.X_Py_Dealloc(m, wG)
	a = m.M
j7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bw
	ajZ = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ajZ {
		aj0 = bw
		goto xH
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = ajZ + 1
	baL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aj0 = baL
xH:
	aj1 = Fn5541(m, aj0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj1
	if aj1 == 0 {
		goto bo
	}
	wH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aj2 = *(*int32)(unsafe.Add(a, uint32(wH)))
	if 1073741823 < aj2 {
		goto j8
	}
	aj3 = aj2 + -1
	*(*int32)(unsafe.Add(a, uint32(wH))) = aj3
	if aj3 != 0 {
		goto j8
	}
	m.Env.X_Py_Dealloc(m, wH)
	a = m.M
j8:
	wI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wI
	baM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	wJ = Fn5542(m, wI, baM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wJ
	if wJ == wI {
		goto bo
	}
	aj4 = m.G1
	baN = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj5 = *(*int32)(unsafe.Add(a, uint32(aj4)+uint32(_consts[332])))
	aj6 = 0
	baO = *(*int32)(unsafe.Add(a, uint32(aj4)+uint32(_consts[51])))
	y = Fn5543(m, wJ, baN, aj5, aj5, aj6, baO)
	a = m.M
	if y == aj6 {
		goto bo
	}
	baP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if baP == bw {
		goto j9
	}
	baQ = m.G1
	baR = m.Env.PyDict_SetItemString(m, y, baQ+79663, bw)
	a = m.M
	if 0 <= baR {
		goto j9
	}
	aj7 = 0
	alx = aj7
	aly = aj7
	alz = y
xI:
	c = alx
	h = eu
	d = aly
	e = alz
	f = bw
	g = 0
	i = aC
	goto a
bo:
	wW = 0
	alx = wW
	aly = wW
	alz = wW
	goto xI
j9:
	aj8 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < aj8 {
		goto ka
	}
	aj9 = aj8 + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = aj9
	if aj9 != 0 {
		goto ka
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
ka:
	ap = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	if ap != 0 {
		goto xJ
	}
	b8 = eu
	b9 = 0
H:
	wV = 0
	c = wV
	h = b8
	d = wV
	e = y
	f = b9
	g = wV
	i = aC
	goto a
xJ:
	aka = m.G1
	baS = *(*int32)(unsafe.Add(a, uint32(aka)+uint32(_consts[333])))
	baT = *(*int32)(unsafe.Add(a, uint32(aka)+uint32(_consts[58])))
	baU = m.Env.PyDict_SetItem(m, ap, baS, baT)
	a = m.M
	if baU < 0 {
		goto s
	}
	akb = m.G1
	baV = *(*int32)(unsafe.Add(a, uint32(akb)+uint32(_consts[334])))
	baW = *(*int32)(unsafe.Add(a, uint32(akb)+uint32(_consts[94])))
	baX = m.Env.PyDict_SetItem(m, ap, baV, baW)
	a = m.M
	if baX < 0 {
		goto s
	}
	akc = m.G1
	baY = *(*int32)(unsafe.Add(a, uint32(akc)+uint32(_consts[335])))
	baZ = *(*int32)(unsafe.Add(a, uint32(akc)+uint32(_consts[86])))
	ba0 = m.Env.PyDict_SetItem(m, ap, baY, baZ)
	a = m.M
	if ba0 < 0 {
		goto s
	}
	akd = m.G1
	ba1 = *(*int32)(unsafe.Add(a, uint32(akd)+uint32(_consts[268])))
	ba2 = *(*int32)(unsafe.Add(a, uint32(akd)+uint32(_consts[269])))
	ba3 = m.Env.PyDict_SetItem(m, ap, ba1, ba2)
	a = m.M
	if ba3 < 0 {
		goto s
	}
	ake = m.G1
	ba4 = *(*int32)(unsafe.Add(a, uint32(ake)+uint32(_consts[336])))
	ba5 = *(*int32)(unsafe.Add(a, uint32(ake)+uint32(_consts[337])))
	ba6 = m.Env.PyDict_SetItem(m, ap, ba4, ba5)
	a = m.M
	if ba6 < 0 {
		goto s
	}
	akf = m.G1
	ba7 = *(*int32)(unsafe.Add(a, uint32(akf)+uint32(_consts[338])))
	ba8 = *(*int32)(unsafe.Add(a, uint32(akf)+uint32(_consts[330])))
	ba9 = m.Env.PyDict_SetItem(m, ap, ba7, ba8)
	a = m.M
	if ba9 < 0 {
		goto s
	}
	akg = m.G1
	bba = *(*int32)(unsafe.Add(a, uint32(akg)+uint32(_consts[339])))
	bbb = *(*int32)(unsafe.Add(a, uint32(akg)+uint32(_consts[340])))
	bbc = m.Env.PyDict_SetItem(m, ap, bba, bbb)
	a = m.M
	if bbc < 0 {
		goto s
	}
	akh = m.G1
	bbd = *(*int32)(unsafe.Add(a, uint32(akh)+uint32(_consts[266])))
	bbe = *(*int32)(unsafe.Add(a, uint32(akh)+uint32(_consts[267])))
	bbf = m.Env.PyDict_SetItem(m, ap, bbd, bbe)
	a = m.M
	if bbf < 0 {
		goto s
	}
	aki = m.G1
	bbg = *(*int32)(unsafe.Add(a, uint32(aki)+uint32(_consts[259])))
	bbh = *(*int32)(unsafe.Add(a, uint32(aki)+uint32(_consts[341])))
	bbi = m.Env.PyDict_SetItem(m, ap, bbg, bbh)
	a = m.M
	if bbi < 0 {
		goto s
	}
	akj = m.G1
	bbj = *(*int32)(unsafe.Add(a, uint32(akj)+uint32(_consts[194])))
	bbk = *(*int32)(unsafe.Add(a, uint32(akj)+uint32(_consts[195])))
	bbl = m.Env.PyDict_SetItem(m, ap, bbj, bbk)
	a = m.M
	if bbl < 0 {
		goto s
	}
	bbm = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bbn = m.G23
	bbo = m.G1
	akk = *(*int32)(unsafe.Add(a, uint32(bbo)+uint32(_consts[91])))
	if bbm != bbn {
		goto xK
	}
	bbp = m.Env.PyDict_SetItem(m, y, akk, ap)
	a = m.M
	akl = bbp
xL:
	if akl < 0 {
		goto s
	}
	akm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < akm {
		goto kb
	}
	akn = akm + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = akn
	if akn != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
kb:
	bbr = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bbs = m.G23
	bbt = m.G1
	ako = *(*int32)(unsafe.Add(a, uint32(bbt)+uint32(_consts[335])))
	if bbr != bbs {
		goto xM
	}
	bbu = m.G5
	bbv = m.Env.PyDict_SetItem(m, y, ako, bbu)
	a = m.M
	akp = bbv
xN:
	akq = 0
	if akq <= akp {
		goto xO
	}
	b8 = 420
	b9 = akq
	goto H
s:
	wU = 0
	c = wU
	h = eu
	d = wU
	e = y
	f = ap
	g = wU
	i = aC
	goto a
xK:
	bbq = m.Env.PyObject_SetItem(m, y, akk, ap)
	a = m.M
	akl = bbq
	goto xL
xM:
	bbw = m.G5
	bbx = m.Env.PyObject_SetItem(m, y, ako, bbw)
	a = m.M
	akp = bbx
	goto xN
xO:
	bby = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bbz = m.G23
	bbA = m.G1
	akr = *(*int32)(unsafe.Add(a, uint32(bbA)+uint32(_consts[268])))
	if bby != bbz {
		goto xP
	}
	bbB = m.G5
	bbC = m.Env.PyDict_SetItem(m, y, akr, bbB)
	a = m.M
	aks = bbC
xQ:
	akt = 0
	if akt <= aks {
		goto xR
	}
	b8 = 421
	b9 = akt
	goto H
xP:
	bbD = m.G5
	bbE = m.Env.PyObject_SetItem(m, y, akr, bbD)
	a = m.M
	aks = bbE
	goto xQ
xR:
	bbF = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bbG = m.G23
	bbH = m.G1
	aku = *(*int32)(unsafe.Add(a, uint32(bbH)+uint32(_consts[336])))
	if bbF != bbG {
		goto xS
	}
	bbI = m.G5
	bbJ = m.Env.PyDict_SetItem(m, y, aku, bbI)
	a = m.M
	akv = bbJ
xT:
	akw = 0
	if akw <= akv {
		goto xU
	}
	b8 = 423
	b9 = akw
	goto H
xS:
	bbK = m.G5
	bbL = m.Env.PyObject_SetItem(m, y, aku, bbK)
	a = m.M
	akv = bbL
	goto xT
xU:
	bbM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bbN = m.G23
	bbO = m.G1
	akx = *(*int32)(unsafe.Add(a, uint32(bbO)+uint32(_consts[338])))
	if bbM != bbN {
		goto xV
	}
	bbP = m.G5
	bbQ = m.Env.PyDict_SetItem(m, y, akx, bbP)
	a = m.M
	aky = bbQ
xW:
	akz = 0
	if akz <= aky {
		goto xX
	}
	b8 = 424
	b9 = akz
	goto H
xV:
	bbR = m.G5
	bbS = m.Env.PyObject_SetItem(m, y, akx, bbR)
	a = m.M
	aky = bbS
	goto xW
xX:
	bbT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bbU = m.G23
	bbV = m.G1
	akA = *(*int32)(unsafe.Add(a, uint32(bbV)+uint32(_consts[339])))
	if bbT != bbU {
		goto xY
	}
	bbW = m.G5
	bbX = m.Env.PyDict_SetItem(m, y, akA, bbW)
	a = m.M
	akB = bbX
xZ:
	akC = 0
	if akC <= akB {
		goto x0
	}
	b8 = 425
	b9 = akC
	goto H
xY:
	bbY = m.G5
	bbZ = m.Env.PyObject_SetItem(m, y, akA, bbY)
	a = m.M
	akB = bbZ
	goto xZ
x0:
	bb0 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bb1 = m.G23
	bb2 = m.G1
	akD = *(*int32)(unsafe.Add(a, uint32(bb2)+uint32(_consts[266])))
	if bb0 != bb1 {
		goto x1
	}
	bb3 = m.G5
	bb4 = m.Env.PyDict_SetItem(m, y, akD, bb3)
	a = m.M
	akE = bb4
x2:
	akF = 0
	if akF <= akE {
		goto x3
	}
	b8 = 426
	b9 = akF
	goto H
x1:
	bb5 = m.G5
	bb6 = m.Env.PyObject_SetItem(m, y, akD, bb5)
	a = m.M
	akE = bb6
	goto x2
x3:
	bb7 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bb8 = m.G23
	bb9 = m.G1
	akG = *(*int32)(unsafe.Add(a, uint32(bb9)+uint32(_consts[259])))
	if bb7 != bb8 {
		goto x4
	}
	bca = m.G5
	bcb = m.Env.PyDict_SetItem(m, y, akG, bca)
	a = m.M
	akH = bcb
x5:
	akI = 0
	if akI <= akH {
		goto x6
	}
	b8 = 427
	b9 = akI
	goto H
x4:
	bcc = m.G5
	bcd = m.Env.PyObject_SetItem(m, y, akG, bcc)
	a = m.M
	akH = bcd
	goto x5
x6:
	bce = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bcf = m.G23
	bcg = m.G1
	akJ = *(*int32)(unsafe.Add(a, uint32(bcg)+uint32(_consts[194])))
	if bce != bcf {
		goto x7
	}
	bch = m.G5
	bci = m.Env.PyDict_SetItem(m, y, akJ, bch)
	a = m.M
	akK = bci
x8:
	akL = 0
	if akL <= akK {
		goto x9
	}
	b8 = 428
	b9 = akL
	goto H
x7:
	bcj = m.G5
	bck = m.Env.PyObject_SetItem(m, y, akJ, bcj)
	a = m.M
	akK = bck
	goto x8
x9:
	bcl = m.G1
	bcm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bcn = *(*int32)(unsafe.Add(a, uint32(bcl)+uint32(_consts[332])))
	bco = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ev = Fn5546(m, bcm, bcn, bco, y, 0)
	a = m.M
	if ev == 0 {
		akM = 0
		s = akM
		t = eu
		u = akM
		v = y
		w = aC
		goto c
	}
	bcp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ev)
	a = m.M
	akN = m.G1
	bcq = *(*int32)(unsafe.Add(a, uint32(akN)+uint32(_consts[1])))
	bcr = *(*int32)(unsafe.Add(a, uint32(akN)+uint32(_consts[332])))
	bcs = m.Env.PyDict_SetItem(m, bcq, bcr, ev)
	a = m.M
	if !(0 <= bcs) {
		wK = 0
		c = wK
		h = eu
		d = wK
		e = y
		f = ev
		g = wK
		i = aC
		goto a
	}
	akO = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < akO {
		goto kc
	}
	akP = akO + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = akP
	if akP != 0 {
		goto kc
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
kc:
	akQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < akQ {
		goto kd
	}
	akR = akQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = akR
	if akR != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
kd:
	wL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	akS = *(*int32)(unsafe.Add(a, uint32(wL)))
	if 1073741823 < akS {
		goto ke
	}
	akT = akS + -1
	*(*int32)(unsafe.Add(a, uint32(wL))) = akT
	if akT != 0 {
		goto ke
	}
	m.Env.X_Py_Dealloc(m, wL)
	a = m.M
ke:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	wM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	akU = *(*int32)(unsafe.Add(a, uint32(wM)))
	if 1073741823 < akU {
		goto kf
	}
	akV = akU + -1
	*(*int32)(unsafe.Add(a, uint32(wM))) = akV
	if akV != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, wM)
	a = m.M
kf:
	akW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = akW
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = akW
	bct = m.G1
	bcu = *(*int32)(unsafe.Add(a, uint32(bct)+uint32(_consts[128])))
	cA = Fn5548(m, bcu)
	a = m.M
	if cA == 0 {
		gJ = 0
		c = gJ
		h = 431
		d = gJ
		e = gJ
		f = gJ
		g = gJ
		i = aC
		goto a
	}
	bcv = m.G1
	akX = *(*int32)(unsafe.Add(a, uint32(bcv)+uint32(_consts[342])))
	bcw = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	akY = *(*int32)(unsafe.Add(a, uint32(bcw)+72))
	if akY == 0 {
		goto ya
	}
	bcx = m.T0[akY].(func(*base.Module, int32, int32) int32)(m, cA, akX)
	a = m.M
	fI = bcx
yb:
	if fI != 0 {
		goto yc
	}
	kn = 0
	c = kn
	h = 431
	d = kn
	e = cA
	f = kn
	g = kn
	i = aC
	goto a
ya:
	bcy = m.Env.PyObject_GetAttr(m, cA, akX)
	a = m.M
	fI = bcy
	goto yb
yc:
	akZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < akZ {
		goto kg
	}
	ak0 = akZ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak0
	if ak0 != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
kg:
	wN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wN
	bcz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bcz
	bcA = Fn5552(m, fI, b+68, -2147483648, wN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bcA
	bcB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5528(m, bcB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wN
	ak1 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < ak1 {
		goto kh
	}
	ak2 = ak1 + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = ak2
	if ak2 != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
kh:
	ko = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ko == 0 {
		gK = 0
		c = gK
		h = 431
		d = gK
		e = gK
		f = gK
		g = gK
		i = aC
		goto a
	}
	ak3 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < ak3 {
		goto ki
	}
	ak4 = ak3 + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = ak4
	if ak4 != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
ki:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bcC = m.G1
	bcD = *(*int32)(unsafe.Add(a, uint32(bcC)+uint32(_consts[258])))
	gL = Fn5548(m, bcD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = gL
	if gL == 0 {
		gM = 0
		c = gM
		h = 432
		d = gM
		e = gM
		f = gM
		g = gM
		i = aC
		goto a
	}
	bcE = m.G1
	ak5 = *(*int32)(unsafe.Add(a, uint32(bcE)+uint32(_consts[342])))
	bcF = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	ak6 = *(*int32)(unsafe.Add(a, uint32(bcF)+72))
	if ak6 == 0 {
		goto yd
	}
	bcG = m.T0[ak6].(func(*base.Module, int32, int32) int32)(m, gL, ak5)
	a = m.M
	fJ = bcG
ye:
	if fJ == 0 {
		goto kj
	}
	wO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak7 = *(*int32)(unsafe.Add(a, uint32(wO)))
	if 1073741823 < ak7 {
		goto kk
	}
	ak8 = ak7 + -1
	*(*int32)(unsafe.Add(a, uint32(wO))) = ak8
	if ak8 != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, wO)
	a = m.M
kk:
	ak9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak9
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ala = Fn5552(m, fJ, b+68, -2147483648, ak9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ala
	alb = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < alb {
		gN = ala
		goto yf
	}
	alc = alb + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = alc
	if alc != 0 {
		goto yg
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
yg:
	bcI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gN = bcI
yf:
	if gN == 0 {
		goto kj
	}
	ald = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < ald {
		goto kl
	}
	ale = ald + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = ale
	if ale != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
kl:
	alf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = alf
	wP = 433
	bcJ = m.G1
	bcK = *(*int32)(unsafe.Add(a, uint32(bcJ)+uint32(_consts[223])))
	cB = Fn5548(m, bcK)
	a = m.M
	if cB == alf {
		bx = wP
		by = aC
		goto r
	}
	bcL = m.G1
	alg = *(*int32)(unsafe.Add(a, uint32(bcL)+uint32(_consts[342])))
	bcM = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	alh = *(*int32)(unsafe.Add(a, uint32(bcM)+72))
	if alh == 0 {
		goto yh
	}
	bcN = m.T0[alh].(func(*base.Module, int32, int32) int32)(m, cB, alg)
	a = m.M
	wQ = bcN
yi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wQ
	if wQ != 0 {
		goto yj
	}
	kp = 0
	c = kp
	h = wP
	d = kp
	e = kp
	f = cB
	g = kp
	i = aC
	goto a
yd:
	bcH = m.Env.PyObject_GetAttr(m, gL, ak5)
	a = m.M
	fJ = bcH
	goto ye
kj:
	gP = 0
	c = gP
	h = 432
	d = gP
	e = gP
	f = gP
	g = gP
	i = aC
	goto a
yh:
	bcO = m.Env.PyObject_GetAttr(m, cB, alg)
	a = m.M
	wQ = bcO
	goto yi
yj:
	ali = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ali {
		goto km
	}
	alj = ali + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = alj
	if alj != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
km:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	alk = 0
	bcP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	all = Fn5552(m, bcP, b+68, -2147483648, alk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = all
	wR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	alm = *(*int32)(unsafe.Add(a, uint32(wR)))
	if 1073741823 < alm {
		gO = all
		goto yk
	}
	aln = alm + -1
	*(*int32)(unsafe.Add(a, uint32(wR))) = aln
	if aln != 0 {
		goto yl
	}
	m.Env.X_Py_Dealloc(m, wR)
	a = m.M
yl:
	bcQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gO = bcQ
yk:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fK
	if gO == fK {
		c = alk
		h = wP
		d = fK
		e = fK
		f = fK
		g = fK
		i = aC
		goto a
	}
	alo = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < alo {
		goto kn
	}
	alp = alo + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = alp
	if alp != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
kn:
	alq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = alq
	wS = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = wS
	if wS == 0 {
		alr = 1
		kq = 0
		c = kq
		h = alr
		d = kq
		e = kq
		f = alq
		g = kq
		i = alr
		goto a
	}
	als = 0
	alt = m.G1
	bcR = *(*int32)(unsafe.Add(a, uint32(alt)+uint32(_consts[1])))
	bcS = *(*int32)(unsafe.Add(a, uint32(alt)+uint32(_consts[343])))
	bcT = m.Env.PyDict_SetItem(m, bcR, bcS, wS)
	a = m.M
	if !(als <= bcT) {
		alu = 1
		kr = 0
		c = kr
		h = alu
		d = kr
		e = kr
		f = als
		g = kr
		i = alu
		goto a
	}
	wT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	alv = *(*int32)(unsafe.Add(a, uint32(wT)))
	if 1073741823 < alv {
		goto C
	}
	alw = alv + -1
	*(*int32)(unsafe.Add(a, uint32(wT))) = alw
	if alw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, wT)
	a = m.M
	goto C
kr:
	bc4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc4 != 0 {
		goto C
	}
	bc5 = m.G1
	bc6 = m.G3
	bc7 = *(*int32)(unsafe.Add(a, uint32(bc6)))
	m.Env.PyErr_SetString(m, bc7, bc5+20257)
	a = m.M
	goto C
kt:
	anH = 0
	goto ku
}
