//go:build !arm64 && !amd64

package p4

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p3"
	"unsafe"
)

func Fn5562(m *base.Module, l0 int32) int32 {
	a := m.M
	var cK, anK, b, anL, yh, anM, anN, anO, yi, yj, hK, ce, yk, yl, ym, yn int32
	var yo, yp, ly, anP, anQ, anR, anS, lz, yq, lA, yr, anT, lB, anU, f7, lC int32
	var anV, ys, lD, yt, yu, lE, yv, yw, lF, aM, f8, yx, yy, lG, anW, anX int32
	var eN, hL, cL, anY, anZ, yz, yA, an0, yB, yC, lH, f9, an1, an2, lI, hM int32
	var lJ, lK, hN, hO, lL, hP, lM, lN, an3, yD, yE, hQ, an4, hR, yF, yG int32
	var an5, yH, yI, an6, ga, yJ, an7, yK, an8, yL, an9, yM, aoa, yN, yO, yP int32
	var lO, yQ, aob, aoc, aod, yR, lP, aoe, yS, lQ, aof, aog, yT, gb, yU, yV int32
	var yW, yX, aoh, aoi, yY, aoj, aok, lR, yZ, aol, y0, aom, aon, aoo, y1, lS int32
	var aop, aoq, aor, aos, lT, aot, aou, y2, y3, aov, aow, bR, lU, y4, aox, y5 int32
	var aoy, y6, aoz, hS, aoA, hT, aoB, aoC, aoD, aoE, hU, lV, y7, y8, y9, lW int32
	var za, aoF, aoG, aoH, lX, zb, zc, lY, aoI, lZ, zd, aoJ, aoK, aoL, l1, ze int32
	var zf, l2, aoM, l3, zg, aoN, aoO, aoP, l4, zh, zi, l5, l6, zj, zk, zl int32
	var aoQ, ax, aoR, hV, hW, aoS, zm, l7, hX, aoT, aoU, aoV, gc, l8, zn, zo int32
	var l9, ma, zp, zq, zr, gd, aoW, aoX, aoY, aoZ, hY, be, ge, zs, zt, zu int32
	var zv, zw, mb, ao0, ao1, ao2, mc, zx, zy, zz, ao3, md, ao4, ao5, ao6, me int32
	var zA, zB, zC, ao7, mf, ao8, ao9, apa, mg, zD, zE, zF, apb, mh, apc, apd int32
	var ape, mi, zG, zH, zI, apf, mj, eO, apg, aph, api, mk, zJ, zK, ml, mm int32
	var zL, zM, zN, zO, apj, hZ, apk, h0, mn, apl, zP, mo, eP, apm, apn, apo int32
	var mp, zQ, zR, mq, mr, zS, zT, zU, app, a1, apq, h1, h2, apr, zV, ms int32
	var mt, aps, apt, apu, h3, mu, zW, zX, mv, mw, zY, zZ, z0, mx, apv, h4 int32
	var bS, h5, z1, z2, z3, z4, my, apw, apx, apy, mz, z5, z6, z7, apz, mA int32
	var apA, apB, apC, mB, z8, z9, Aa, apD, mC, apE, apF, apG, mD, Ab, Ac, Ad int32
	var apH, mE, eQ, apI, apJ, apK, mF, Ae, Af, mG, mH, Ag, Ah, Ai, Aj, apL int32
	var h6, apM, h7, mI, apN, Ak, mJ, eR, apO, apP, apQ, mK, Al, Am, mL, mM int32
	var An, Ao, Ap, apR, gf, apS, h8, h9, apT, apU, mN, mO, Aq, apV, apW, apX int32
	var ia, mP, Ar, As, mQ, At, Au, ib, gg, Av, apY, apZ, mR, Aw, ap0, ap1 int32
	var ap2, mS, Ax, Ay, Az, AA, ap3, mT, ap4, mU, ap5, AB, mV, ap6, ap7, ap8 int32
	var mW, AC, AD, mX, AE, AF, ic, ap9, aqa, aqb, eS, aqc, id, aqd, aqe, aqf int32
	var aqg, ie, AG, aqh, ak, AH, AI, J, AJ, AK, AL, V, AM, AN, aqi, B int32
	var aqj, aqk, AO, AP, ig, cf, AQ, aql, aqm, aqn, gh, aqo, aqp, aqq, aqr, cg int32
	var aqs, gi, cM, AR, AS, aqt, aqu, aqv, AT, aqw, aqx, AU, AV, AW, ih, bT int32
	var AX, aqy, aqz, aqA, AY, aqB, aqC, aqD, gj, aqE, aqF, aqG, aqH, ch, aqI, gk int32
	var cN, AZ, A0, aqJ, aqK, aqL, A1, aqM, aqN, A2, A3, A4, ii, bC, A5, aqO int32
	var aqP, aqQ, A6, aqR, aqS, aqT, A7, aqU, aqV, aqW, gl, aqX, aqY, aqZ, aq0, ci int32
	var aq1, gm, cO, A8, A9, aq2, aq3, aq4, Ba, aq5, aq6, Bb, Bc, Bd, ij, bD int32
	var Be, aq7, aq8, aq9, Bf, ara, arb, arc, Bg, ard, are, arf, gn, arg, arh, ari int32
	var arj, cj, ark, gp, cP, Bh, Bi, arl, arm, arn, Bj, aro, arp, Bk, Bl, Bm int32
	var ik, bE, Bn, arq, arr, ars, Bo, art, aru, arv, Bp, arw, arx, ary, gq, arz int32
	var arA, arB, arC, ck, arD, gr, cQ, Bq, Br, arE, arF, arG, Bs, arH, arI, Bt int32
	var Bu, Bv, arJ, arK, cR, arL, Bw, arM, arN, arO, Bx, By, Bz, BA, BB, BC int32
	var BD, BE, arP, mY, arQ, arR, arS, arT, arU, arV, arW, mZ, m0, eT, BF, m1 int32
	var BG, BH, il, BI, arX, BJ, BK, m2, m3, BL, BM, m4, arY, m5, BN, arZ int32
	var BO, BP, ar0, bf, ar1, m6, ar2, ar3, ar4, im, BQ, BR, BS, m7, BT, ar5 int32
	var ar6, ar7, ar8, ar9, asa, BU, BV, asb, asc, BW, m8, BX, BY, m9, asd, ase int32
	var asf, asg, na, ash, BZ, asi, asj, ask, asl, nb, B0, B1, B2, B3, nc, B4 int32
	var B5, nd, ne, B6, B7, B8, asm, asn, nf, cl, B9, ng, Ca, Cb, in, Cc int32
	var aso, Cd, a2, io, nh, Ce, Cf, ni, nj, Cg, Ch, Ci, asp, nk, nl, asq int32
	var asr, ass, ip, Cj, Ck, Cl, nm, Cm, ast, asu, asv, Cn, asw, asx, asy, asz int32
	var Co, asA, asB, asC, asD, nn, asE, asF, asG, Cp, Cq, asH, asI, Cr, no, Cs int32
	var Ct, np, asJ, asK, asL, Cu, asM, asN, asO, asP, Cv, Cw, nq, asQ, asR, asS int32
	var Cx, asT, asU, asV, asW, Cy, Cz, nr, asX, asY, asZ, CA, as0, as1, as2, as3 int32
	var CB, CC, as4, as5, as6, as7, CD, ns, as8, CE, as9, ata, atb, atc, nt, CF int32
	var CG, nu, CH, CI, nv, CJ, CK, iq, CL, CM, atd, ate, eU, nw, cm, CN int32
	var CO, CP, CQ, cS, CR, CS, CT, CU, CV, atf, bU, ir, CW, atg, CX, CY int32
	var ath, nx, ati, ny, atj, atk, atl, is, CZ, C0, C1, nz, C2, atm, atn, ato int32
	var C3, atp, atq, atr, ats, C4, att, atu, atv, atw, nA, atx, aty, atz, C5, C6 int32
	var atA, atB, C7, nB, C8, C9, nC, atC, atD, atE, Da, atF, atG, atH, atI, Db int32
	var Dc, nD, atJ, atK, atL, Dd, atM, atN, atO, atP, De, Df, atQ, atR, atS, atT int32
	var Dg, nE, atU, Dh, atV, atW, atX, atY, nF, Di, Dj, nG, Dk, Dl, Dm, Dn int32
	var nH, Do, Dp, gs, atZ, at0, nI, cn, aD, a3, nJ, Dq, Dr, Ds, at1, Dt int32
	var Du, nK, nL, Dv, Dw, nM, at2, nN, Dx, at3, Dy, Dz, at4, nO, at5, at6 int32
	var at7, DA, DB, aE, DC, at8, at9, aua, DD, aub, auc, aud, DE, aue, auf, aug int32
	var DF, auh, aui, auj, DG, auk, aul, aum, DH, aun, auo, aup, DI, auq, aur, aus int32
	var nP, aut, auu, auv, DJ, auw, aux, DK, DL, DM, nQ, auy, auz, auA, DN, auB int32
	var auC, auD, auE, DO, DP, nR, auF, auG, auH, DQ, auI, auJ, auK, auL, DR, DS int32
	var nS, auM, auN, auO, DT, auP, auQ, auR, auS, DU, DV, nT, auT, auU, auV, DW int32
	var auW, auX, auY, auZ, DX, DY, nU, au0, au1, au2, DZ, au3, au4, au5, au6, D0 int32
	var D1, au7, au8, au9, ava, avb, D2, cT, avc, D3, avd, ave, avf, D4, D5, D6 int32
	var nV, D7, D8, nW, D9, Ea, nX, Eb, Ec, Ed, avg, avh, nY, cU, Ee, nZ int32
	var Ef, Eg, it, Eh, avi, Ei, Ej, n0, Ek, El, n1, avj, n2, Em, avk, En int32
	var Eo, avl, ac, avm, n3, avn, avo, avp, iu, Ep, Eq, Er, n4, Es, avq, avr int32
	var avs, Et, avt, avu, avv, avw, Eu, avx, avy, avz, avA, avB, avC, avD, Ev, Ew int32
	var avE, avF, Ex, n5, Ey, Ez, avG, avH, avI, EA, avJ, avK, avL, avM, EB, EC int32
	var avN, avO, avP, ED, avQ, avR, avS, avT, EE, EF, avU, avV, avW, avX, EG, n6 int32
	var avY, EH, avZ, av0, av1, av2, n7, EI, EJ, EK, EL, n8, EM, EN, n9, EO int32
	var EP, EQ, av3, av4, oa, cV, ER, ob, ES, ET, iv, EU, av5, EV, bg, gt int32
	var oc, EW, EX, od, oe, EY, EZ, E0, av6, of, og, av7, av8, av9, iw, E1 int32
	var E2, E3, oh, E4, awa, awb, awc, E5, awd, awe, awf, awg, E6, awh, awi, awj int32
	var awk, oi, awl, awm, awn, E7, E8, awo, awp, E9, oj, Fa, Fb, ok, awq, awr int32
	var aws, Fc, awt, awu, awv, aww, Fd, Fe, ol, awx, awy, awz, Ff, awA, awB, awC int32
	var awD, Fg, Fh, awE, awF, awG, awH, Fi, om, awI, Fj, awJ, awK, awL, awM, on int32
	var Fk, Fl, oo, Fm, Fn, op, Fo, Fp, Fq, Fr, awN, awO, eV, oq, bF, Fs int32
	var Ft, Fu, Fv, cW, Fw, Fx, Fy, Fz, FA, awP, bh, or, FB, awQ, FC, FD int32
	var awR, os, awS, ot, awT, awU, awV, ix, FE, FF, FG, ou, FH, awW, awX, awY int32
	var ov, awZ, aw0, aw1, FI, FJ, aw2, aw3, FK, ow, FL, FM, FN, iy, aw4, aw5 int32
	var eW, iz, FO, aw6, cX, FP, aw7, FQ, FR, FS, FT, ox, oy, aw8, aw9, axa int32
	var FU, axb, axc, FV, oz, FW, FX, oA, axd, axe, axf, axg, oB, axh, FY, axi int32
	var axj, axk, axl, oC, FZ, F0, oD, F1, F2, F3, F4, oE, F5, F6, F7, axm int32
	var axn, oF, eX, bV, bi, oG, F8, F9, Ga, axo, Gb, Gc, oH, Gd, Ge, oI int32
	var axp, oJ, Gf, axq, Gg, Gh, axr, oK, axs, axt, axu, Gi, Gj, bW, Gk, axv int32
	var axw, axx, Gl, axy, axz, axA, oL, axB, axC, axD, Gm, axE, axF, Gn, Go, Gp int32
	var oM, axG, axH, axI, Gq, axJ, axK, axL, axM, Gr, Gs, axN, axO, axP, axQ, axR int32
	var Gt, cY, axS, Gu, axT, axU, axV, Gv, Gw, Gx, oN, Gy, Gz, oO, GA, GB int32
	var oP, GC, GD, GE, axW, axX, oQ, bj, GF, oR, GG, GH, iA, GI, axY, GJ int32
	var GK, oS, GL, GM, oT, axZ, oU, GN, ax0, GO, GP, ax1, C, ax2, oV, ax3 int32
	var ax4, ax5, iB, GQ, GR, GS, oW, GT, ax6, ax7, ax8, GU, ax9, aya, ayb, ayc int32
	var GV, ayd, aye, ayf, ayg, GW, ayh, ayi, ayj, ayk, GX, ayl, aym, ayn, ayo, ayp int32
	var ayq, ayr, GY, GZ, ays, ayt, G2, oX, G4, Ha, ayu, ayv, ayw, Hb, ayx, ayy int32
	var ayz, ayA, Hc, Hd, ayB, ayC, ayD, He, ayE, ayF, ayG, ayH, Hf, Hg, ayI, ayJ int32
	var ayK, Hh, ayL, ayM, ayN, ayO, Hi, Hj, ayP, ayQ, ayR, Hk, ayS, ayT, ayU, ayV int32
	var Hl, Hm, ayW, ayX, ayY, Hn, ayZ, ay0, ay1, ay2, Ho, Hp, ay3, ay4, ay5, ay6 int32
	var Hq, oY, ay7, Hr, ay8, ay9, aza, azb, oZ, Hs, Ht, Hu, Hv, o0, Hw, Hx int32
	var o1, Hy, Hz, HA, azc, azd, o2, bX, HB, o3, HC, HD, iC, HE, aze, HF int32
	var bG, gu, o4, HG, HH, o5, o6, HI, HJ, HK, azf, o7, o8, azg, azh, azi int32
	var iD, HL, HM, HN, o9, HO, azj, azk, azl, HP, azm, azn, azo, azp, pa, azq int32
	var azr, azs, HQ, HR, azt, azu, HS, pb, HT, HU, pc, azv, azw, azx, HV, azy int32
	var azz, azA, azB, HW, HX, azC, azD, azE, azF, HY, pd, azG, HZ, azH, azI, azJ int32
	var azK, pe, H0, H1, pf, H2, H3, pg, H4, H5, H6, H7, azL, azM, eY, gv int32
	var azN, azO, H8, iE, H9, Ia, Ib, azP, azQ, azR, azS, gw, ph, Ic, Id, Ie int32
	var azT, azU, pi, j, bk, pj, If, Ig, Ih, azV, Ii, Ij, pk, Ik, Il, pl int32
	var azW, pm, Im, azX, In, Io, azY, pn, azZ, az0, az1, Ip, Iq, k, gx, Ir int32
	var az2, az3, az4, Is, az5, az6, az7, It, az8, az9, aAa, Iu, aAb, aAc, aAd, Iv int32
	var aAe, aAf, aAg, Iw, aAh, aAi, aAj, Ix, aAk, aAl, aAm, Iy, aAn, aAo, aAp, Iz int32
	var aAq, aAr, aAs, IA, aAt, aAu, aAv, IB, aAw, aAx, aAy, IC, aAz, aAA, aAB, ID int32
	var aAC, aAD, aAE, IE, aAF, aAG, aAH, IF, aAI, aAJ, aAK, IG, aAL, aAM, aAN, IH int32
	var aAO, aAP, aAQ, II, aAR, aAS, aAT, IJ, aAU, aAV, aAW, IK, aAX, aAY, aAZ, IL int32
	var aA0, aA1, aA2, IM, aA3, aA4, aA5, IN, aA6, aA7, aA8, IO, aA9, aBa, aBb, IP int32
	var aBc, aBd, aBe, IQ, aBf, aBg, aBh, IR, aBi, aBj, aBk, IS, aBl, aBm, aBn, IT int32
	var aBo, aBp, aBq, IU, aBr, aBs, aBt, IV, aBu, aBv, aBw, IW, aBx, aBy, aBz, IX int32
	var aBA, aBB, aBC, IY, aBD, aBE, aBF, IZ, aBG, aBH, aBI, I0, aBJ, aBK, aBL, I1 int32
	var aBM, aBN, aBO, I2, aBP, aBQ, aBR, I3, aBS, aBT, aBU, I4, aBV, aBW, aBX, I5 int32
	var aBY, aBZ, aB0, I6, aB1, aB2, aB3, I7, aB4, aB5, aB6, I8, aB7, aB8, aB9, I9 int32
	var aCa, aCb, aCc, Ja, aCd, aCe, aCf, Jb, aCg, aCh, aCi, Jc, aCj, aCk, aCl, Jd int32
	var aCm, aCn, aCo, Je, aCp, aCq, aCr, Jf, aCs, aCt, aCu, Jg, aCv, aCw, aCx, Jh int32
	var aCy, aCz, aCA, Ji, aCB, aCC, aCD, Jj, aCE, aCF, aCG, Jk, aCH, aCI, aCJ, Jl int32
	var aCK, aCL, aCM, Jm, aCN, aCO, aCP, Jn, aCQ, aCR, aCS, Jo, aCT, aCU, aCV, Jp int32
	var aCW, aCX, aCY, po, aCZ, aC0, aC1, Jq, aC2, aC3, Jr, Js, Jt, iF, aC4, aC5 int32
	var eZ, aC6, pp, Ju, aC7, cZ, Jv, c0, Jw, Jx, Jy, Jz, pq, aC8, aC9, aDa int32
	var JA, aDb, aDc, JB, JC, JD, JE, iG, aDd, aDe, e0, aDf, pr, JF, aDg, c1 int32
	var JG, c2, JH, JI, JJ, JK, JL, ps, aDh, aDi, aDj, JM, aDk, aDl, JN, JO int32
	var JP, JQ, iH, aDm, aDn, e1, aDo, iI, JR, aDp, c3, JS, c4, JT, JU, JV int32
	var JW, pt, aDq, aDr, aDs, JX, aDt, aDu, JY, JZ, J0, J1, iJ, aDv, aDw, e2 int32
	var aDx, pu, J2, aDy, c5, J3, c6, J4, J5, J6, J7, pv, aDz, aDA, aDB, J8 int32
	var aDC, aDD, J9, Ka, Kb, Kc, iK, aDE, aDF, e3, aDG, pw, Kd, aDH, c7, Ke int32
	var c8, Kf, Kg, Kh, Ki, Kj, px, aDI, aDJ, aDK, Kk, aDL, aDM, Kl, Km, Kn int32
	var Ko, iL, aDN, aDO, e4, aDP, iM, Kp, aDQ, c9, Kq, da, Kr, Ks, Kt, Ku int32
	var py, aDR, aDS, aDT, Kv, aDU, aDV, Kw, Kx, Ky, Kz, iN, aDW, aDX, e5, aDY int32
	var pz, KA, aDZ, db, KB, dc, KC, KD, KE, KF, pA, aD0, aD1, aD2, KG, aD3 int32
	var aD4, KH, KI, KJ, KK, iO, aD5, aD6, e6, aD7, pB, KL, aD8, dd, KM, de int32
	var KN, KO, KP, KQ, KR, pC, aD9, aEa, aEb, KS, aEc, aEd, KT, KU, KV, KW int32
	var iP, aEe, aEf, e7, aEg, iQ, KX, aEh, df, KY, dg, KZ, K0, K1, K2, pD int32
	var aEi, aEj, aEk, K3, aEl, aEm, K4, K5, K6, K7, pE, aEn, aEo, aEp, K8, aEq int32
	var aEr, aEs, aEt, K9, La, pF, aEu, aEv, aEw, Lb, aEx, aEy, aEz, aEA, Lc, Ld int32
	var pG, aEB, aEC, aED, Le, aEE, aEF, aEG, aEH, Lf, pH, iR, aEI, aEJ, e8, aEK int32
	var pI, Lg, aEL, dh, Lh, di, Li, Lj, Lk, Ll, pJ, aEM, aEN, aEO, Lm, aEP int32
	var aEQ, Ln, Lo, Lp, Lq, iS, aER, aES, e9, aET, pK, Lr, aEU, dj, Ls, dk int32
	var Lt, Lu, Lv, Lw, Lx, pL, aEV, aEW, aEX, Ly, aEY, aEZ, Lz, LA, LB, LC int32
	var pM, aE0, aE1, aE2, LD, aE3, aE4, aE5, aE6, LE, pN, iT, aE7, aE8, fa, aE9 int32
	var iU, LF, aFa, dl, LG, dm, LH, LI, LJ, LK, pO, aFb, aFc, aFd, LL, aFe int32
	var aFf, LM, LN, LO, LP, pP, aFg, aFh, aFi, LQ, aFj, aFk, aFl, aFm, LR, LS int32
	var pQ, aFn, aFo, aFp, LT, aFq, aFr, aFs, aFt, LU, LV, pR, aFu, aFv, aFw, LW int32
	var aFx, aFy, aFz, aFA, LX, LY, pS, aFB, aFC, aFD, LZ, aFE, aFF, aFG, aFH, L0 int32
	var L3, pT, aFI, aFJ, aFK, L4, aFL, aFM, aFN, aFO, L6, Ma, pU, aFP, aFQ, aFR int32
	var Mb, aFS, aFT, aFU, aFV, Mc, Md, pV, aFW, aFX, aFY, Me, aFZ, aF0, aF1, aF2 int32
	var Mf, Mg, pW, aF3, aF4, aF5, Mh, aF6, aF7, aF8, aF9, Mi, Mj, pX, aGa, aGb int32
	var aGc, Mk, aGd, aGe, aGf, aGg, Ml, Mm, pY, aGh, aGi, aGj, Mn, aGk, aGl, aGm int32
	var aGn, Mo, Mp, pZ, aGo, aGp, aGq, Mq, aGr, aGs, aGt, aGu, Mr, Ms, p0, aGv int32
	var aGw, aGx, Mt, aGy, aGz, aGA, aGB, Mu, Mv, p1, aGC, aGD, aGE, Mw, aGF, aGG int32
	var aGH, aGI, Mx, p2, iV, aGJ, aGK, fb, aGL, p3, My, aGM, dn, Mz, do, MA int32
	var MB, MC, MD, p4, aGN, aGO, aGP, ME, aGQ, aGR, MF, MG, MH, MI, p5, aGS int32
	var aGT, aGU, MJ, aGV, aGW, aGX, aGY, MK, ML, p6, aGZ, aG0, aG1, MM, aG2, aG3 int32
	var aG4, aG5, MN, MO, p7, aG6, aG7, aG8, MP, aG9, aHa, aHb, aHc, MQ, MR, p8 int32
	var aHd, aHe, aHf, MS, aHg, aHh, aHi, aHj, MT, p9, iW, aHk, aHl, fc, aHm, qa int32
	var MU, aHn, dp, MV, dq, MW, MX, MY, MZ, M0, qb, aHo, aHp, aHq, M1, aHr int32
	var aHs, M2, M3, M4, M5, iX, aHt, aHu, fd, aHv, iY, M6, aHw, dr, M7, ds int32
	var M8, M9, Na, Nb, qc, aHx, aHy, aHz, Nc, aHA, aHB, Nd, Ne, Nf, Ng, qd int32
	var aHC, aHD, aHE, Nh, aHF, aHG, aHH, aHI, Ni, qe, iZ, aHJ, aHK, fe, aHL, qf int32
	var Nj, aHM, dt, Nk, du, Nl, Nm, Nn, No, qg, aHN, aHO, aHP, Np, aHQ, aHR int32
	var Nq, Nr, Ns, Nt, i0, aHS, aHT, ff, aHU, qh, Nu, aHV, dv, Nv, dw, Nw int32
	var Nx, Ny, Nz, NA, qi, aHW, aHX, aHY, NB, aHZ, aH0, NC, ND, NE, NF, qj int32
	var aH1, aH2, aH3, NG, aH4, aH5, aH6, aH7, NH, qk, i1, aH8, aH9, fg, aIa, i2 int32
	var NI, aIb, dx, NJ, dy, NK, NL, NM, NN, ql, aIc, aId, aIe, NO, aIf, aIg int32
	var NP, NQ, NR, NS, i3, aIh, aIi, fh, aIj, qm, NT, aIk, dz, NU, dA, NV int32
	var NW, NX, NY, qn, aIl, aIm, aIn, NZ, aIo, aIp, N0, N1, N2, N3, i4, aIq int32
	var aIr, fi, aIs, qo, N4, aIt, dB, N5, dC, N6, N7, N8, N9, Oa, qp, aIu int32
	var aIv, aIw, Ob, aIx, aIy, Oc, Od, Oe, Of, i5, aIz, aIA, fj, aIB, i6, Og int32
	var aIC, dD, Oh, dE, Oi, Oj, Ok, Ol, qq, aID, aIE, aIF, Om, aIG, aIH, On int32
	var Oo, Op, Oq, qr, aII, aIJ, aIK, Or, aIL, aIM, aIN, aIO, Os, Ot, qs, aIP int32
	var aIQ, aIR, Ou, aIS, aIT, aIU, aIV, Ov, Ow, qt, aIW, aIX, aIY, Ox, aIZ, aI0 int32
	var aI1, aI2, Oy, Oz, qu, aI3, aI4, aI5, OA, aI6, aI7, aI8, aI9, OB, OC, qv int32
	var aJa, aJb, aJc, OD, aJd, aJe, aJf, aJg, OE, OF, qw, aJh, aJi, aJj, OG, aJk int32
	var aJl, aJm, aJn, OH, OI, qx, aJo, aJp, aJq, OJ, aJr, aJs, aJt, aJu, OK, OL int32
	var qy, aJv, aJw, aJx, OM, aJy, aJz, aJA, aJB, ON, OO, qz, aJC, aJD, aJE, OP int32
	var aJF, aJG, aJH, aJI, OQ, OR, qA, aJJ, aJK, aJL, OS, aJM, aJN, aJO, aJP, OT int32
	var OU, qB, aJQ, aJR, aJS, OV, aJT, aJU, aJV, aJW, OW, OX, qC, aJX, aJY, aJZ int32
	var OY, aJ0, aJ1, aJ2, aJ3, OZ, O0, qD, aJ4, aJ5, aJ6, O1, aJ7, aJ8, aJ9, aKa int32
	var O2, O3, qE, aKb, aKc, aKd, O4, aKe, aKf, aKg, aKh, O5, O6, qF, aKi, aKj int32
	var aKk, O7, aKl, aKm, aKn, aKo, O8, O9, qG, aKp, aKq, aKr, Pa, aKs, aKt, aKu int32
	var aKv, Pb, Pc, qH, aKw, aKx, aKy, Pd, aKz, aKA, aKB, aKC, Pe, Pf, aKD, aKE int32
	var aKF, aKG, aKH, dF, qI, aKI, Pg, aKJ, aKK, aKL, Ph, Pi, Pj, qJ, Pk, Pl int32
	var qK, Pm, Pn, qL, Po, Pp, aKM, aKN, qM, gy, aKO, Pq, qN, Pr, Ps, Pt int32
	var Pu, aKP, aKQ, aKR, aKS, qO, Pv, Pw, Px, aKT, aKU, qP, dG, Py, qQ, Pz int32
	var PA, i7, PB, aKV, PC, PD, qR, PE, PF, PG, qS, aKW, aKX, aKY, aKZ, aK0 int32
	var aK1, bY, PH, aK2, PI, aK3, aK4, aF, qT, aK5, qU, aK6, aK7, aK8, i8, PJ int32
	var PK, PL, qV, PM, aK9, aLa, aLb, PN, aLc, aLd, aLe, aLf, PO, aLg, aLh, aLi int32
	var aLj, PP, aLk, aLl, aLm, aLn, aLo, aLp, aLq, PQ, PR, aLr, aLs, PS, qW, PT int32
	var PU, PV, qX, PW, aLt, aLu, aLv, aLw, aLx, aLy, PX, PY, aLz, aLA, PZ, qY int32
	var P0, P1, P2, aLB, aLC, aLD, aLE, qZ, aLF, P3, aLG, aLH, aLI, aLJ, q0, P4 int32
	var P5, P6, P7, P8, P9, q1, Qa, Qb, q2, Qc, Qd, Qe, aLK, aLL, q3, co int32
	var Qf, q4, Qg, Qh, i9, Qi, aLM, Qj, aG, ja, q5, Qk, Ql, q6, q7, Qm int32
	var Qn, Qo, aLN, Q, q8, aLO, aLP, aLQ, jb, Qp, Qq, aLR, aLS, aLT, jc, aLU int32
	var aLV, Qr, Qs, Qt, aLW, aLX, aLY, jd, aLZ, aL0, Qu, Qv, aL1, aL2, aL3, je int32
	var aL4, aL5, Qw, Qx, aL6, aL7, aL8, jf, aL9, aMa, Qy, Qz, aMb, aMc, aMd, QA int32
	var q9, aMe, QB, aMf, aMg, aMh, aMi, ra, QC, QD, QE, QF, rb, QG, QH, QI int32
	var QJ, aMj, aMk, fk, jg, bl, QK, rc, QL, QM, dH, QN, ay, rd, QO, QP int32
	var a4, jh, QQ, QR, QS, aMl, re, rf, aMm, aMn, aMo, ji, QT, QU, QV, rg int32
	var QW, aMp, aMq, aMr, QX, aMs, aMt, aMu, aMv, QY, aMw, aMx, aMy, aMz, QZ, aMA int32
	var aMB, aMC, aMD, Q0, aME, aMF, aMG, aMH, rh, aMI, aMJ, aMK, Q1, Q2, aML, aMM int32
	var Q3, ri, Q4, Q5, rj, aMN, aMO, aMP, Q6, aMQ, aMR, aMS, aMT, Q7, Q8, rk int32
	var aMU, aMV, aMW, Q9, aMX, aMY, aMZ, aM0, Ra, Rb, rl, aM1, aM2, aM3, Rc, aM4 int32
	var aM5, aM6, aM7, Rd, Re, rm, aM8, aM9, aNa, Rf, aNb, aNc, aNd, aNe, Rg, Rh int32
	var rn, aNf, aNg, aNh, Ri, aNi, aNj, aNk, aNl, Rj, Rk, aNm, aNn, aNo, Rl, ro int32
	var aNp, Rm, aNq, aNr, aNs, aNt, rp, Rn, Ro, rq, Rp, Rq, Rr, Rs, Rt, Ru int32
	var aNu, aNv, fl, jj, al, aq, rr, Rv, Rw, Rx, Ry, Rz, RA, RB, aNw, ad int32
	var rs, RC, aNx, RD, RE, aNy, rt, aNz, aNA, aNB, RF, RG, bm, ru, RH, aNC int32
	var aND, aNE, RI, aNF, aNG, aNH, RJ, aNI, aNJ, aNK, RK, aNL, aNM, aNN, rv, aNO int32
	var aNP, aNQ, RL, aNR, aNS, RM, RN, RO, jk, jl, aNT, aNU, fm, aNV, aNW, RP int32
	var aNX, dI, RQ, dJ, aNY, RR, RS, RT, RU, rw, aNZ, aN0, aN1, RV, aN2, aN3 int32
	var RW, rx, RX, RY, ry, aN4, aN5, aN6, RZ, aN7, aN8, aN9, aOa, R0, R1, rz int32
	var aOb, aOc, aOd, R2, aOe, aOf, aOg, aOh, R3, R4, rA, aOi, aOj, aOk, R5, aOl int32
	var aOm, aOn, aOo, R6, R7, aOp, aOq, aOr, aOs, dK, jm, aOt, R8, aOu, aOv, aOw int32
	var R9, Sa, Sb, rB, Sc, Sd, Se, Sf, rC, Sg, Sh, Si, aOx, aOy, rD, R int32
	var a5, rE, Sj, Sk, Sl, aOz, Sm, Sn, rF, So, Sp, rG, aOA, rH, Sq, aOB int32
	var Sr, Ss, aOC, l, aOD, aOE, aOF, St, Su, Sv, ae, rI, Sw, aOG, aOH, aOI int32
	var Sx, aOJ, aOK, aOL, Sy, aOM, aON, aOO, Sz, aOP, aOQ, aOR, SA, aOS, aOT, aOU int32
	var SB, aOV, aOW, aOX, SC, aOY, aOZ, aO0, SD, aO1, aO2, aO3, SE, aO4, aO5, aO6 int32
	var SF, aO7, aO8, aO9, aPa, aPb, aPc, SG, aPd, aPe, SH, SI, SJ, aPf, aPg, aPh int32
	var SK, aPi, aPj, aPk, aPl, SL, SM, aPm, aPn, aPo, SN, aPp, aPq, aPr, aPs, SO int32
	var SP, aPt, aPu, aPv, SQ, aPw, aPx, aPy, aPz, SR, SS, aPA, aPB, aPC, ST, aPD int32
	var aPE, aPF, aPG, SU, SV, aPH, aPI, aPJ, SW, aPK, aPL, aPM, aPN, SX, SY, aPO int32
	var aPP, aPQ, SZ, aPR, aPS, aPT, aPU, S0, rJ, jn, aPV, aPW, fn, aPX, rK, S1 int32
	var aPY, gz, S2, aPZ, S3, dL, rL, S4, S5, S6, S7, S8, aP0, aP1, aP2, S9 int32
	var aP3, aP4, Ta, rM, Tb, Tc, aP5, aP6, aP7, Td, aP8, aP9, aQa, aQb, Te, Tf int32
	var aQc, aQd, aQe, Tg, aQf, aQg, aQh, aQi, Th, Ti, aQj, aQk, aQl, Tj, aQm, aQn int32
	var aQo, aQp, Tk, Tl, aQq, aQr, aQs, aQt, dM, rN, aQu, Tm, aQv, aQw, aQx, Tn int32
	var To, Tp, Tq, Tr, rO, Ts, Tt, rP, Tu, Tv, aQy, aQz, rQ, gA, cp, Tw int32
	var gB, rR, Tx, Ty, jo, Tz, aQA, TA, aH, jp, rS, TB, TC, rT, rU, TD int32
	var TE, TF, aQB, am, rV, aQC, aQD, aQE, jq, TG, TH, TI, rW, TJ, aQF, aQG int32
	var aQH, TK, aQI, aQJ, aQK, aQL, aQM, aQN, aQO, TL, TM, aQP, aQQ, TN, rX, TO int32
	var TP, TQ, aQR, aQS, rY, jr, js, TR, aQT, dN, TS, aQU, TT, aQV, TU, TV int32
	var rZ, TW, TX, TY, r0, aQW, aQX, aQY, TZ, aQZ, aQ0, T1, r1, T2, T3, r2 int32
	var aQ1, aQ2, aQ3, r3, aQ4, T4, aQ5, aQ6, aQ7, aQ8, r4, T5, T6, T7, T8, r5 int32
	var T9, Ua, Ub, Uc, aQ9, aRa, fo, jt, fp, Ud, r6, Ue, Uf, dO, Ug, bH int32
	var r7, Uh, Ui, dP, ju, Uj, Uk, Ul, aRb, r8, r9, aRc, aRd, aRe, jv, Um int32
	var Un, sa, aRf, aRg, aRh, sb, aRi, Uo, aRj, aRk, aRl, aRm, sc, Up, Uq, sd int32
	var Ur, Us, Ut, Uu, Uv, Uw, bZ, aRn, aRo, fq, a6, ar, jw, Ux, Uy, Uz int32
	var UA, se, UB, UC, aRp, aN, UD, UE, aRq, UF, UG, aRr, sf, aRs, aRt, aRu int32
	var UH, UI, bI, UJ, aRv, aRw, aRx, UK, aRy, aRz, aRA, UL, aRB, aRC, aRD, sg int32
	var aRE, aRF, aRG, UM, aRH, aRI, UN, UO, UP, sh, aRJ, aRK, aRL, UQ, aRM, aRN int32
	var aRO, aRP, UR, US, si, aRQ, aRR, aRS, UT, aRT, aRU, aRV, aRW, UU, UV, aRX int32
	var aRY, aRZ, aR0, UW, dQ, aR1, UX, aR2, aR3, aR4, sj, UY, UZ, sk, U0, U1 int32
	var U2, U3, sl, U4, U5, U6, aR5, aR6, sm, cq, az, a7, sn, U7, U8, U9 int32
	var aR7, Va, Vb, so, Vc, Vd, sp, aR8, sq, Ve, aR9, Vf, Vg, aSa, x, aSb int32
	var aSc, aSd, sr, Vh, Vi, aO, Vj, aSe, aSf, aSg, Vk, aSh, aSi, aSj, Vl, aSk int32
	var aSl, aSm, Vm, aSn, aSo, aSp, Vn, aSq, aSr, aSs, Vo, aSt, aSu, aSv, aSw, aSx int32
	var aSy, Vp, aSz, aSA, Vq, Vr, Vs, aSB, aSC, aSD, Vt, aSE, aSF, aSG, aSH, Vu int32
	var Vv, aSI, aSJ, aSK, Vw, aSL, aSM, aSN, aSO, Vx, Vy, aSP, aSQ, aSR, Vz, aSS int32
	var aST, aSU, aSV, VA, VB, aSW, aSX, aSY, VC, aSZ, aS0, aS1, aS2, VD, VE, aS3 int32
	var aS4, aS5, VF, aS6, aS7, aS8, aS9, VG, VH, aTa, aTb, aTc, VI, aTd, aTe, aTf int32
	var aTg, VJ, VK, aTh, aTi, aTj, aTk, dR, VL, aTl, VM, aTm, aTn, aTo, ss, VN int32
	var VO, VP, VQ, st, VR, VS, su, VT, VU, VV, aTp, aTq, sv, dS, VW, sw int32
	var VX, VY, jx, VZ, aTr, V0, aP, jy, sx, V1, V2, sy, sz, V3, V4, V5 int32
	var aTs, T, sA, aTt, aTu, aTv, jz, V6, V7, V8, sB, V9, aTw, aTx, aTy, Wa int32
	var aTz, aTA, aTB, aTC, Wb, aTD, aTE, aTF, aTG, Wc, aTH, aTI, aTJ, aTK, aTL, aTM int32
	var aTN, Wd, We, aTO, aTP, Wf, sC, Wg, Wh, aTQ, aTR, aTS, Wi, aTT, aTU, aTV int32
	var aTW, Wj, Wk, aTX, aTY, aTZ, Wl, aT0, aT1, aT2, aT3, Wm, Wn, aT4, aT5, aT6 int32
	var Wo, aT7, aT8, aT9, aUa, Wp, Wq, aUb, aUc, aUd, Wr, sD, aUe, Ws, aUf, aUg int32
	var aUh, aUi, sE, Wt, Wu, Wv, Ww, sF, Wx, Wy, Wz, WA, aUj, aUk, fr, jA int32
	var af, WB, sG, WC, WD, dT, WE, U, sH, WF, WG, aa, jB, WH, WI, WJ int32
	var aUl, sI, sJ, aUm, aUn, aUo, jC, WK, WL, WM, sK, WN, aUp, aUq, aUr, WO int32
	var aUs, aUt, aUu, aUv, WP, aUw, aUx, aUy, aUz, WQ, aUA, aUB, aUC, aUD, WR, aUE int32
	var aUF, aUG, aUH, WS, aUI, aUJ, aUK, aUL, WT, aUM, aUN, aUO, aUP, WU, aUQ, aUR int32
	var aUS, aUT, WV, aUU, aUV, aUW, aUX, WW, aUY, aUZ, aU0, aU1, WX, aU2, aU3, aU4 int32
	var aU5, WY, aU6, aU7, aU8, aU9, sL, aVa, aVb, aVc, WZ, W0, aVd, aVe, W1, sM int32
	var W2, W3, sN, aVf, aVg, aVh, W4, aVi, aVj, aVk, aVl, W5, W6, sO, aVm, aVn int32
	var aVo, W7, aVp, aVq, aVr, aVs, W8, W9, sP, aVt, aVu, aVv, Xa, aVw, aVx, aVy int32
	var aVz, Xb, Xc, sQ, aVA, aVB, aVC, Xd, aVD, aVE, aVF, aVG, Xe, Xf, sR, aVH int32
	var aVI, aVJ, Xg, aVK, aVL, aVM, aVN, Xh, Xi, sS, aVO, aVP, aVQ, Xj, aVR, aVS int32
	var aVT, aVU, Xk, Xl, sT, aVV, aVW, aVX, Xm, aVY, aVZ, aV0, aV1, Xn, Xo, sU int32
	var aV2, aV3, aV4, Xp, aV5, aV6, aV7, aV8, Xq, Xr, sV, aV9, aWa, aWb, Xs, aWc int32
	var aWd, aWe, aWf, Xt, Xu, sW, aWg, aWh, aWi, Xv, aWj, aWk, aWl, aWm, Xw, Xx int32
	var sX, aWn, aWo, aWp, Xy, aWq, aWr, aWs, aWt, Xz, XA, sY, aWu, aWv, aWw, XB int32
	var aWx, aWy, aWz, aWA, XC, XD, aWB, aWC, aWD, XE, sZ, aWE, XF, aWF, aWG, aWH int32
	var aWI, s0, XG, XH, s1, XI, XJ, XK, XL, XM, XN, aWJ, aWK, fs, jD, I int32
	var as, s2, XO, XP, XQ, XR, XS, XT, XU, aWL, H, s3, XV, aWM, XW, XX int32
	var aWN, s4, aWO, aWP, aWQ, XY, XZ, X, jE, X0, aWR, aWS, aWT, X1, aWU, aWV int32
	var aWW, X2, aWX, aWY, aWZ, X3, aW0, aW1, aW2, X4, aW3, aW4, aW5, X5, aW6, aW7 int32
	var aW8, X6, aW9, aXa, aXb, X7, aXc, aXd, aXe, X8, aXf, aXg, aXh, X9, aXi, aXj int32
	var aXk, Ya, aXl, aXm, aXn, Yb, aXo, aXp, aXq, Yc, aXr, aXs, aXt, s5, aXu, aXv int32
	var aXw, Yd, aXx, aXy, Ye, Yf, Yg, gC, jF, aXz, aXA, ft, aXB, aXC, Yh, aXD int32
	var dU, Yi, dV, aXE, Yj, Yk, Yl, Ym, s6, aXF, aXG, aXH, Yn, aXI, aXJ, Yo int32
	var s7, Yp, Yq, s8, aXK, aXL, aXM, Yr, aXN, aXO, aXP, aXQ, Ys, Yt, s9, aXR int32
	var aXS, aXT, Yu, aXU, aXV, aXW, aXX, Yv, Yw, ta, aXY, aXZ, aX0, Yx, aX1, aX2 int32
	var aX3, aX4, Yy, Yz, tb, aX5, aX6, aX7, YA, aX8, aX9, aYa, aYb, YB, YC, tc int32
	var aYc, aYd, aYe, YD, aYf, aYg, aYh, aYi, YE, YF, td, aYj, aYk, aYl, YG, aYm int32
	var aYn, aYo, aYp, YH, YI, te, aYq, aYr, aYs, YJ, aYt, aYu, aYv, aYw, YK, YL int32
	var tf, aYx, aYy, aYz, YM, aYA, aYB, aYC, aYD, YN, YO, tg, aYE, aYF, aYG, YP int32
	var aYH, aYI, aYJ, aYK, YQ, YR, th, aYL, aYM, aYN, YS, aYO, aYP, aYQ, aYR, YT int32
	var YU, ti, aYS, aYT, aYU, YV, aYV, aYW, aYX, aYY, YW, YX, tj, aYZ, aY0, aY1 int32
	var YY, aY2, aY3, aY4, aY5, YZ, Y0, aY6, aY7, aY8, aY9, dW, jG, aZa, Y1, aZb int32
	var aZc, aZd, Y2, Y3, Y4, tk, Y5, Y6, Y7, Y8, tl, Y9, Za, Zb, aZe, aZf int32
	var tm, fu, a8, tn, Zc, Zd, Ze, aZg, Zf, Zg, to, Zh, Zi, tp, aZh, tq int32
	var Zj, aZi, Zk, Zl, aZj, Y, aZk, aZl, aZm, Zm, Zn, Zo, aZn, aZo, aZp, jH int32
	var aZq, aZr, Zp, Zq, aZs, aZt, aZu, jI, aZv, aZw, Zr, Zs, aZx, aZy, aZz, jJ int32
	var aZA, aZB, Zt, Zu, aZC, aZD, aZE, jK, aZF, aZG, Zv, Zw, aZH, aZI, aZJ, aZK int32
	var dX, tr, aZL, Zx, aZM, aZN, aZO, Zy, Zz, ZA, ZB, ZC, ts, ZD, ZE, tt int32
	var ZF, ZG, ZH, aZP, aZQ, tu, b0, ZI, tv, ZJ, ZK, jL, ZL, aZR, ZM, aA int32
	var jM, tw, ZN, ZO, tx, ty, ZP, ZQ, ZR, aZS, W, tz, aZT, aZU, aZV, jN int32
	var ZS, ZT, ZU, tA, ZV, aZW, aZX, aZY, ZW, aZZ, aZ0, aZ1, aZ2, aZ3, aZ4, aZ5 int32
	var ZX, ZY, aZ6, aZ7, ZZ, tB, Z0, Z1, Z2, jO, aZ8, aZ9, fv, tC, Z3, a0a int32
	var gD, Z4, a0b, Z5, a0c, tD, Z6, Z7, Z8, Z9, aaa, tE, a0d, a0e, a0f, aab int32
	var a0g, a0h, aac, tF, aad, aae, a0i, a0j, a0k, aaf, a0l, a0m, a0n, a0o, aag, aah int32
	var a0p, a0q, a0r, aai, tG, a0s, aaj, a0t, a0u, a0v, a0w, tH, aak, aal, aam, aan int32
	var tI, aao, aap, aaq, aar, a0x, a0y, fw, jP, dY, aas, tJ, aat, aau, dZ, aav int32
	var bn, tK, aaw, aax, cr, jQ, aay, aaz, aaA, a0z, tL, tM, a0A, a0B, a0C, jR int32
	var aaB, aaC, tN, a0D, a0E, a0F, jS, a0G, a0H, aaD, aaE, tO, a0I, a0J, a0K, jT int32
	var a0L, a0M, aaF, aaG, tP, a0N, a0O, a0P, jU, a0Q, a0R, aaH, aaI, a0S, a0T, a0U int32
	var aaJ, tQ, a0V, aaK, a0W, a0X, a0Y, a0Z, tR, aaL, aaM, tS, aaN, aaO, aaP, aaQ int32
	var aaR, aaS, a00, a01, fx, jV, ag, at, tT, aaT, aaU, aaV, aaW, aaX, aaY, aaZ int32
	var a02, ab, tU, aa0, a03, aa1, aa2, a04, tV, a05, a06, a07, aa3, aa4, bJ, jW int32
	var aa5, a08, a09, a1a, aa6, a1b, a1c, a1d, aa7, a1e, a1f, a1g, tW, a1h, a1i, a1j int32
	var aa8, a1k, a1l, aa9, aba, abb, a1m, a1n, abc, jX, a1o, a1p, cs, a1q, abd, a1r int32
	var abe, a1s, a1t, d0, abf, abg, abh, abi, a1u, d1, abj, a1v, d2, abk, abl, abm int32
	var abn, tX, abo, abp, abq, abr, abs, tY, a1w, a1x, a1y, abt, a1z, a1A, abu, tZ int32
	var abv, abw, gE, jY, a1B, a1C, fy, a1D, abx, a1E, d3, aby, d4, a1F, abz, abA int32
	var abB, abC, t0, a1G, a1H, a1I, abD, a1J, a1K, abE, t1, abF, abG, a1L, a1M, a1N int32
	var a1O, d5, jZ, a1P, abH, a1Q, a1R, a1S, abI, abJ, abK, t2, abL, abM, abN, abO int32
	var t3, abP, abQ, abR, a1T, a1U, t4, a9, ba, t5, abS, abT, abU, a1V, abV, abW int32
	var t6, abX, abY, t7, a1W, t8, abZ, a1X, ab0, ab1, a1Y, Z, a1Z, a10, a11, ab2 int32
	var ab3, ab4, b1, j0, ab5, a12, a13, a14, ab6, a15, a16, a17, a18, a19, a2a, ab7 int32
	var a2b, a2c, ab8, ab9, aca, fz, a2d, a2e, ct, a2f, a2g, gF, t9, a2h, acb, a2i int32
	var acc, a2j, a2k, d6, ua, ub, acd, ace, uc, acf, a2l, gG, acg, a2m, ach, d7 int32
	var aci, acj, ud, ack, acl, acm, acn, aco, a2n, a2o, a2p, acp, a2q, a2r, acq, ue int32
	var acr, acs, a2s, a2t, a2u, a2v, d8, uf, a2w, act, a2x, a2y, a2z, acu, acv, acw int32
	var acx, acy, ug, acz, acA, uh, acB, acC, acD, a2A, a2B, ui, gH, acE, uj, acF int32
	var acG, j1, acH, a2C, acI, bo, j2, uk, acJ, acK, ul, um, acL, acM, acN, a2D int32
	var an, un, a2E, a2F, a2G, j3, acO, acP, acQ, uo, acR, a2H, a2I, a2J, acS, a2K int32
	var a2L, a2M, a2N, a2O, a2P, a2Q, acT, acU, a2R, a2S, acV, up, acW, acX, a2T, a2U int32
	var acY, acZ, ac0, a2V, a2W, ac1, ac2, a2X, a2Y, a2Z, ac3, a20, a21, a22, a23, ac4 int32
	var ac5, a24, a25, a26, ac6, uq, a27, ac7, a28, a29, a3a, a3b, ur, ac8, ac9, ada int32
	var adb, us, adc, add, ade, adf, a3c, a3d, fA, j4, bK, adg, ut, adh, adi, d9 int32
	var adj, aI, uu, adk, adl, bp, uv, adm, adn, ado, a3e, uw, ux, a3f, a3g, a3h int32
	var j5, adp, adq, adr, uy, ads, a3i, a3j, a3k, adt, a3l, a3m, a3n, a3o, uz, a3p int32
	var a3q, a3r, adu, adv, a3s, a3t, adw, uA, adx, ady, uB, a3u, a3v, a3w, adz, a3x int32
	var a3y, a3z, a3A, adA, uC, adB, j6, adC, uD, a3B, a3C, a3D, adD, a3E, a3F, adE int32
	var uE, uF, adF, adG, uG, a3G, a3H, a3I, uH, a3J, adH, a3K, a3L, a3M, a3N, adI int32
	var uI, adJ, adK, uJ, adL, adM, adN, adO, adP, adQ, b2, a3O, a3P, fB, bL, au int32
	var j7, adR, adS, adT, adU, uK, adV, adW, a3Q, bq, adX, adY, a3R, adZ, ad0, a3S int32
	var uL, a3T, a3U, a3V, ad1, ad2, cu, ad3, a3W, a3X, a3Y, uM, a3Z, a30, a31, ad4 int32
	var a32, a33, ad5, ad6, ad7, a34, a35, a36, a37, ad8, ea, a38, ad9, a39, a4a, a4b int32
	var uN, aea, aeb, uO, aec, aed, aee, aef, uP, aeg, aeh, aei, a4c, a4d, uQ, eb int32
	var cv, br, uR, aej, aek, ael, a4e, aem, aen, uS, aeo, aep, uT, a4f, uU, aeq int32
	var a4g, aer, aes, a4h, aJ, a4i, a4j, a4k, aet, aeu, aev, cw, j8, aew, a4l, a4m int32
	var a4n, a4o, a4p, a4q, aex, a4r, a4s, aey, aez, aeA, a4t, a4u, a4v, a4w, ec, aeB int32
	var a4x, aeC, a4y, a4z, a4A, uV, aeD, aeE, aeF, aeG, uW, aeH, aeI, uX, aeJ, aeK int32
	var aeL, a4B, a4C, uY, j9, aeM, uZ, aeN, aeO, ka, aeP, a4D, aeQ, bM, kb, u0 int32
	var aeR, aeS, u1, u2, aeT, aeU, aeV, a4E, bN, u3, a4F, a4G, a4H, kc, aeW, aeX int32
	var aeY, u4, aeZ, a4I, a4J, a4K, a4L, a4M, a4N, ae0, ae1, a4O, a4P, ae2, u5, ae3 int32
	var ae4, u6, a4Q, a4R, a4S, u7, a4T, ae5, a4U, a4V, a4W, a4X, u8, ae6, ae7, ae8 int32
	var ae9, u9, afa, afb, afc, afd, a4Y, a4Z, fC, kd, gI, afe, va, aff, afg, ed int32
	var afh, b3, vb, afi, afj, ee, vc, afk, afl, afm, a40, vd, ve, a41, a42, a43 int32
	var ke, afn, afo, afp, vf, afq, a44, a45, a46, afr, a47, a48, a49, a5a, vg, a5b int32
	var a5c, a5d, afs, aft, a5e, a5f, afu, vh, afv, afw, vi, a5g, a5h, a5i, vj, a5j int32
	var afx, a5k, a5l, a5m, a5n, vk, afy, afz, vl, afA, afB, afC, afD, afE, afF, b4 int32
	var a5o, a5p, fD, aK, av, kf, afG, afH, afI, afJ, vm, afK, afL, a5q, aB, afM int32
	var afN, a5r, afO, afP, a5s, vn, a5t, a5u, a5v, afQ, afR, bs, afS, a5w, a5x, a5y int32
	var afT, a5z, a5A, a5B, afU, a5C, a5D, a5E, afV, a5F, a5G, a5H, vo, a5I, a5J, a5K int32
	var afW, a5L, a5M, afX, afY, afZ, vp, a5N, a5O, a5P, af0, a5Q, a5R, a5S, a5T, af1 int32
	var af2, vq, a5U, a5V, a5W, af3, a5X, a5Y, a5Z, a50, af4, af5, vr, a51, a52, a53 int32
	var af6, a54, a55, a56, a57, af7, af8, vs, a58, a59, a6a, af9, a6b, a6c, a6d, a6e int32
	var aga, agb, a6f, a6g, a6h, a6i, agc, ef, a6j, agd, a6k, a6l, a6m, vt, age, agf int32
	var vu, agg, agh, agi, agj, vv, agk, agl, agm, a6n, a6o, vw, bt, bu, vx, agn int32
	var ago, agp, a6p, agq, agr, vy, ags, agt, vz, a6q, vA, agu, a6r, agv, agw, a6s int32
	var S, a6t, a6u, a6v, agx, agy, agz, b5, kg, agA, a6w, a6x, a6y, agB, a6z, a6A int32
	var a6B, a6C, a6D, a6E, agC, a6F, a6G, agD, agE, agF, a6H, a6I, agG, fE, a6J, a6K int32
	var cx, a6L, agH, a6M, agI, a6N, a6O, eg, agJ, agK, vB, agL, a6P, eh, agM, a6Q int32
	var ei, agN, agO, agP, agQ, vC, agR, agS, vD, a6R, a6S, a6T, agT, a6U, a6V, agU int32
	var vE, agV, agW, a6W, a6X, a6Y, a6Z, ej, vF, a60, agX, a61, a62, a63, agY, agZ int32
	var ag0, ag1, ag2, vG, ag3, ag4, vH, ag5, ag6, ag7, a64, a65, vI, b6, ag8, vJ int32
	var ag9, aha, kh, ahb, a66, ahc, aL, ki, vK, ahd, ahe, vL, vM, ahf, ahg, ahh int32
	var a67, ao, vN, a68, a69, a7a, kj, ahi, ahj, ahk, vO, ahl, a7b, a7c, a7d, ahm int32
	var a7e, a7f, a7g, a7h, a7i, a7j, a7k, ahn, aho, a7l, a7m, ahp, vP, ahq, ahr, ahs int32
	var vQ, a7n, a7o, ek, vR, a7p, a7q, cy, a7r, aht, a7s, ahu, a7t, a7u, el, ahv int32
	var ahw, a7v, ahx, a7w, em, ahy, a7x, a7y, ahz, ahA, ahB, ahC, ahD, ahE, vS, ahF int32
	var ahG, ahH, a7z, a7A, a7B, ahI, a7C, a7D, ahJ, vT, vU, ahK, ahL, vV, a7E, a7F int32
	var a7G, vW, a7H, ahM, a7I, a7J, a7K, a7L, vX, ahN, ahO, ahP, ahQ, vY, ahR, ahS int32
	var ahT, ahU, a7M, a7N, en, vZ, a7O, a7P, v0, ahV, eo, ahW, ahX, ahY, v1, ahZ int32
	var ah0, a7Q, a7R, v2, v3, ep, v4, ah1, ah2, v5, ah3, ah4, a7S, a7T, v6, ah5 int32
	var eq, ah6, ah7, ah8, v7, ah9, aia, a7U, a7V, v8, v9, fF, wa, aib, aic, wb int32
	var aid, aie, aif, aig, a7W, a7X, a7Y, aih, aii, aij, a7Z, a70, fG, kk, er, aik int32
	var wc, ail, aim, es, ain, bv, wd, aio, aip, cz, we, aiq, air, ais, a71, wf int32
	var wg, a72, a73, a74, kl, ait, aiu, aiv, wh, aiw, a75, a76, a77, aix, a78, a79 int32
	var a8a, a8b, aiy, a8c, a8d, a8e, a8f, aiz, a8g, a8h, a8i, a8j, aiA, a8k, a8l, a8m int32
	var a8n, aiB, a8o, a8p, a8q, a8r, aiC, a8s, a8t, a8u, a8v, aiD, a8w, a8x, a8y, a8z int32
	var aiE, a8A, a8B, a8C, a8D, aiF, a8E, a8F, a8G, a8H, wi, a8I, a8J, a8K, aiG, aiH int32
	var a8L, a8M, aiI, wj, aiJ, aiK, wk, a8N, a8O, a8P, aiL, a8Q, a8R, a8S, a8T, aiM int32
	var aiN, wl, a8U, a8V, a8W, aiO, a8X, a8Y, a8Z, a80, aiP, aiQ, wm, a81, a82, a83 int32
	var aiR, a84, a85, a86, a87, aiS, aiT, wn, a88, a89, a9a, aiU, a9b, a9c, a9d, a9e int32
	var aiV, aiW, wo, a9f, a9g, a9h, aiX, a9i, a9j, a9k, a9l, aiY, aiZ, wp, a9m, a9n int32
	var a9o, ai0, a9p, a9q, a9r, a9s, ai1, ai2, wq, a9t, a9u, a9v, ai3, a9w, a9x, a9y int32
	var a9z, ai4, ai5, wr, a9A, a9B, a9C, ai6, a9D, a9E, a9F, a9G, ai7, ai8, ws, a9H int32
	var a9I, a9J, ai9, a9K, a9L, a9M, a9N, aja, ajb, wt, a9O, a9P, a9Q, ajc, a9R, a9S int32
	var a9T, a9U, ajd, aje, a9V, a9W, a9X, ajf, wu, a9Y, ajg, a9Z, a90, a91, a92, wv int32
	var ajh, aji, ww, ajj, ajk, ajl, ajm, ajn, ajo, b7, a93, a94, fH, bb, aw, km int32
	var ajp, ajq, ajr, ajs, wx, ajt, aju, a95, aQ, ajv, ajw, a96, ajx, ajy, a97, wy int32
	var a98, a99, baa, ajz, ajA, bO, ajB, bab, bac, bad, ajC, bae, baf, bag, ajD, bah int32
	var bai, baj, wz, bak, bal, bam, ajE, ban, bao, ajF, ajG, ajH, wA, bap, baq, bar int32
	var ajI, bas, bat, bau, bav, ajJ, ajK, wB, baw, bax, bay, ajL, baz, baA, baB, baC int32
	var ajM, ajN, baD, baE, baF, baG, ajO, et, baH, ajP, baI, baJ, baK, wC, ajQ, ajR int32
	var wD, ajS, ajT, ajU, ajV, wE, ajW, ajX, ajY, baL, baM, wF, eu, aC, bw, wG int32
	var ajZ, aj0, aj1, baN, aj2, aj3, wH, aj4, aj5, wI, baO, wJ, aj6, baP, aj7, aj8 int32
	var baQ, y, baR, baS, baT, aj9, aka, akb, ap, akc, baU, baV, baW, akd, baX, baY int32
	var baZ, ake, ba0, ba1, ba2, akf, ba3, ba4, ba5, akg, ba6, ba7, ba8, akh, ba9, bba int32
	var bbb, aki, bbc, bbd, bbe, akj, bbf, bbg, bbh, akk, bbi, bbj, bbk, akl, bbl, bbm int32
	var bbn, bbo, bbp, bbq, akm, bbr, bbs, akn, ako, akp, bbt, bbu, bbv, akq, bbw, bbx int32
	var bby, bbz, akr, aks, bbA, bbB, bbC, akt, bbD, bbE, bbF, bbG, aku, akv, bbH, bbI int32
	var bbJ, akw, bbK, bbL, bbM, bbN, akx, aky, bbO, bbP, bbQ, akz, bbR, bbS, bbT, bbU int32
	var akA, akB, bbV, bbW, bbX, akC, bbY, bbZ, bb0, bb1, akD, akE, bb2, bb3, bb4, akF int32
	var bb5, bb6, bb7, bb8, akG, akH, bb9, bca, bcb, akI, bcc, bcd, bce, bcf, akJ, akK int32
	var bcg, bch, bci, akL, bcj, bck, bcl, bcm, akM, akN, bcn, bco, bcp, bcq, ev, akO int32
	var bcr, akP, bcs, bct, bcu, wK, akQ, akR, akS, akT, wL, akU, akV, wM, akW, akX int32
	var akY, bcv, bcw, cA, gJ, bcx, akZ, bcy, ak0, bcz, bcA, fI, kn, ak1, ak2, wN int32
	var bcB, bcC, bcD, ak3, ak4, ko, gK, ak5, ak6, bcE, bcF, gL, gM, bcG, ak7, bcH int32
	var ak8, bcI, bcJ, fJ, wO, ak9, ala, alb, alc, ald, ale, bcK, gN, alf, alg, alh int32
	var wP, bcL, bcM, cB, bcN, ali, bcO, alj, bcP, bcQ, wQ, kp, alk, all, alm, bcR int32
	var aln, wR, alo, alp, bcS, gO, fK, alq, alr, als, wS, alt, kq, alu, alv, bcT int32
	var bcU, bcV, alw, kr, wT, alx, aly, gP, wU, b8, b9, wV, wW, alz, alA, alB int32
	var wX, wY, bP, bQ, alC, alD, gQ, gR, gS, gT, gU, fL, fM, fN, gV, gW int32
	var gX, gY, alE, alF, wZ, w0, w1, w2, w3, alG, gZ, alH, w4, alI, alJ, alK int32
	var ks, kt, ku, kv, alL, g0, w5, w6, alM, alN, alO, alP, kw, kx, ky, kz int32
	var kA, alQ, w7, w8, w9, xa, xb, alR, g1, xc, xd, alS, alT, alU, xe, xf int32
	var xg, xh, xi, alV, fO, fP, fQ, fR, fS, alW, alX, alY, alZ, xj, xk, xl int32
	var xm, xn, al0, g2, al1, kB, kC, kD, kE, al2, g3, al3, al4, al5, ew, ex int32
	var ey, ez, eA, xo, xp, al6, al7, kF, kG, kH, kI, kJ, al8, xq, xr, xs int32
	var xt, xu, al9, g4, kK, kL, xv, xw, xx, xy, kM, ama, g5, aR, aS, aT int32
	var aU, xz, amb, amc, amd, ame, amf, amg, eB, eC, eD, eE, eF, amh, kN, kO int32
	var kP, kQ, kR, ami, xA, xB, xC, xD, xE, amj, g6, xF, kS, xG, xH, bx int32
	var by, xI, amk, kT, kU, kV, kW, kX, aml, xJ, xK, xL, xM, xN, g7, g8 int32
	var g9, ha, xO, amm, amn, kY, amo, kZ, eG, eH, eI, eJ, eK, D, E, F int32
	var G, xP, xQ, xR, xS, xT, amp, amq, cC, cD, cE, cF, cG, amr, k0, k1 int32
	var k2, k3, k4, K, L, N, O, P, ams, amt, xU, xV, xW, xX, xY, amu int32
	var hb, xZ, amv, k5, x0, x1, x2, x3, k6, hc, hd, he, k7, k8, amw, z int32
	var A, amx, amy, amz, amA, eL, eM, cH, cI, cJ, hf, hg, hh, hi, hj, amB int32
	var amC, amD, k9, la, lb, amE, amF, hk, lc, amG, hl, ld, le, hm, amH, hn int32
	var amI, amJ, amK, ho, lf, lg, lh, li, lj, amL, hp, hq, hr, amM, amN, hs int32
	var ht, hu, hv, amO, lk, amP, hw, ll, hx, amQ, hy, amR, bc, bd, ah, ai int32
	var aj, amS, n, o, p, q, r, amT, amU, x4, hz, hA, hB, hC, hD, lm int32
	var amV, ln, lo, lp, lq, amW, amX, amY, amZ, am0, lr, hE, fT, fU, am1, am2 int32
	var fV, fW, fX, fY, aV, aW, aX, aY, aZ, a0, bcW, bcX, bcY, am3, am4, am5 int32
	var am6, am7, am8, am9, ana, x5, x6, x7, anb, hF, hG, hH, ls, fZ, f0, f1 int32
	var anc, f2, f3, f4, f5, f6, and, hI, bz, x8, x9, ane, anf, ang, ya, yb int32
	var anh, ani, anj, bA, bB, yc, bcZ, bc0, bc1, yd, ank, anl, anm, ca, cb, ye int32
	var s, t, u, v, w, ann, lt, cc, cd, hJ, c, h, d, e, f, g int32
	var i, lu, ano, anp, lv, anq, anr, lw, ans, ant, anu, anv, anw, anx, anz, anA int32
	var anB, anC, anD, anE, bc2, anF, bc3, bc4, yf, anG, lx, bc5, anH, anI, bc6, bc7 int32
	var bc8, bc9, bda, bdb, anJ, yg int32
	var bdc, bdd, bde int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = anT, aqs, aqI, aq1, ark, arD, arL, ash, as8, atU, avc, avY, awI, axh, axS, ay7
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = azG, aKI, aLF, aMe, aNp, aOt, aQu, aQ4, aRi, aR1, aTl, aUe, aWE, aZa, aZL, a0s
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a0V, a1P, a2w, a27, a3J, a38, a4x, a4T, a5j, a6j, a60, a7H, a9Y, baH, bcr
	cK = 0
	anK = m.G0
	b = anK - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cK
	anL = m.G1
	yh = *(*int32)(unsafe.Add(a, uint32(anL)+uint32(_consts[0])))
	if yh == cK {
		goto ko
	}
	if yh == l0 {
		yg = cK
		goto bp
	}
	anM = m.G1
	anN = m.G6
	anO = *(*int32)(unsafe.Add(a, uint32(anN)))
	m.Env.PyErr_SetString(m, anO, anM+101785)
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
	ym = m.Env.PyImport_AddModuleRef(m, yl+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yl)+uint32(_consts[2]))) = ym
	if ym == 0 {
		lt = ce
		goto ap
	}
	yn = m.G1
	yo = m.Env.PyImport_AddModuleRef(m, yn+68172)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[3]))) = yo
	if yo == 0 {
		lt = ce
		goto ap
	}
	yp = 0
	ly = m.G1
	anP = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[0])))
	anQ = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[2])))
	anR = m.Env.PyObject_SetAttrString(m, anP, ly+87779, anQ)
	a = m.M
	if anR < yp {
		cc = yp
		cd = ce
		goto v
	}
	anS = m.G7
	lz = *(*int32)(unsafe.Add(a, uint32(anS)))
	if lz&-65536 == 51314688 {
		goto bq
	}
	yq = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(lz) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(lz)>>(uint(yq)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	lA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = lA + 22195
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = lA + 57446
	yr = b + 64
	anT = m.Env.PyOS_snprintf(m, yr, int32(200), lA+78798, b+yq)
	a = m.M
	lB = 0
	anU = m.Env.PyErr_WarnEx(m, lB, yr, int32(1))
	a = m.M
	if lB <= anU {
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
	ano = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < ano {
		goto aH
	}
	anp = ano + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = anp
	if anp != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
aH:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if lv == 0 {
		goto aI
	}
	anq = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < anq {
		goto aI
	}
	anr = anq + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = anr
	if anr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
aI:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if lw == 0 {
		goto aJ
	}
	ans = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < ans {
		goto aJ
	}
	ant = ans + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = ant
	if ant != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
aJ:
	if c == 0 {
		goto aK
	}
	anu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < anu {
		goto aK
	}
	anv = anu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = anv
	if anv != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aK:
	if d == 0 {
		goto aL
	}
	anw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < anw {
		goto aL
	}
	anx = anw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = anx
	if anx != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	if e == 0 {
		goto aM
	}
	anz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < anz {
		goto aM
	}
	anA = anz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = anA
	if anA != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aM:
	if f == 0 {
		goto aN
	}
	anB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < anB {
		goto aN
	}
	anC = anB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = anC
	if anC != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aN:
	if g == 0 {
		goto aO
	}
	anD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < anD {
		goto aO
	}
	anE = anD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = anE
	if anE != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aO:
	bc2 = m.G1
	anF = *(*int32)(unsafe.Add(a, uint32(bc2)+uint32(_consts[0])))
	if anF == 0 {
		goto kr
	}
	bc3 = m.G1
	bc4 = *(*int32)(unsafe.Add(a, uint32(bc3)+uint32(_consts[1])))
	if i^1|base.B2i32(bc4 == 0) != 0 {
		lx = anF
		goto ks
	}
	yf = m.G1
	Fn5572(m, yf+22190, h, yf+1976)
	a = m.M
	anG = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[0])))
	if anG == 0 {
		goto C
	}
	lx = anG
ks:
	bc5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(bc5)+uint32(_consts[0]))) = 0
	anH = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < anH {
		goto C
	}
	anI = anH + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = anI
	if anI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
C:
	bda = m.G1
	bdb = *(*int32)(unsafe.Add(a, uint32(bda)+uint32(_consts[0])))
	if bdb != 0 {
		goto kt
	}
	anJ = -1
ku:
	yg = anJ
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
	anV = m.G1
	ys = m.Env.PyTuple_New(m, lC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(anV)+uint32(_consts[4]))) = ys
	if ys == lC {
		cc = lC
		cd = ce
		goto v
	}
	lD = 0
	yt = m.G1
	yu = m.Env.PyBytes_FromStringAndSize(m, yt+106588, lD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[5]))) = yu
	if yu == lD {
		cc = lD
		cd = ce
		goto v
	}
	lE = 0
	yv = m.G1
	yw = m.Env.PyUnicode_FromStringAndSize(m, yv+106588, lE)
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
	anW = m.G1
	anX = int32(*(*uint8)(unsafe.Add(a, uint32(anW+354272+lG))))
	eN = yy
	hL = anX | 65280
	cL = lG + 1
kw:
	if hL&1 == 0 {
		goto kx
	}
	anY = m.G1
	anZ = int32(*(*uint8)(unsafe.Add(a, uint32(anY+354272+cL))))
	*(*uint8)(unsafe.Add(a, uint32(f8+eN))) = uint8(anZ)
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
	an3 = m.G1
	yD = int32(*(*uint8)(unsafe.Add(a, uint32(an3+352848+hP))))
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
	an4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hR = an4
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
	an0 = m.G1
	yB = an0 + 354272 + cL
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
	an1 = m.G1
	an2 = int32(*(*uint8)(unsafe.Add(a, uint32(an1+354272+cL+2))))
	lI = cL + 3
	hM = an2
	lJ = f9<<7&16256 + lH
	goto bt
c:
	ann = 0
	c = s
	h = t
	d = u
	e = v
	f = ann
	g = ann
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
	cd = anm
	goto v
kA:
	bcZ = m.G1
	bc0 = m.G6
	bc1 = *(*int32)(unsafe.Add(a, uint32(bc0)))
	m.Env.PyErr_SetString(m, bc1, bcZ+77302)
	a = m.M
	yd = 1
	ank = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ank {
		ca = yd
		cb = 0
		goto w
	}
	anl = ank + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = anl
	if anl != 0 {
		ca = yd
		cb = 0
		goto w
	}
	anm = yd
	goto bu
kF:
	an6 = m.G1
	ga = f8 + yH
	yJ = m.Env.PyBytes_FromStringAndSize(m, ga, int32(28))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an6)+uint32(_consts[7]))) = yJ
	if yJ == 0 {
		goto ab
	}
	an7 = m.G1
	yK = m.Env.PyBytes_FromStringAndSize(m, ga+28, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an7)+uint32(_consts[8]))) = yK
	if yK == 0 {
		goto ab
	}
	an8 = m.G1
	yL = m.Env.PyBytes_FromStringAndSize(m, ga+33, int32(30))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an8)+uint32(_consts[9]))) = yL
	if yL == 0 {
		goto ab
	}
	an9 = m.G1
	yM = m.Env.PyBytes_FromStringAndSize(m, ga+63, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an9)+uint32(_consts[10]))) = yM
	if yM == 0 {
		goto ab
	}
	aoa = m.G1
	yN = m.Env.PyBytes_FromStringAndSize(m, ga+85, int32(21))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aoa)+uint32(_consts[11]))) = yN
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
	aob = m.G1
	aoc = *(*int32)(unsafe.Add(a, uint32(aob+949988+lO)))
	aod = m.Env.PyObject_Hash(m, aoc)
	a = m.M
	if aod == -1 {
		lt = yQ
		goto ap
	}
	yR = lO + 4
	if yR != 1568 {
		lO = yR
		goto kG
	}
	lP = 0
	aoe = m.G1
	yS = m.Env.PyLong_FromLong(m, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aoe)+uint32(_consts[12]))) = yS
	if yS == lP {
		cc = lP
		cd = yQ
		goto v
	}
	lQ = 0
	aof = m.Env.PyErr_Occurred(m)
	a = m.M
	if aof != 0 {
		bz = lQ
		goto o
	}
	aog = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = aog
	yT = 1
	gb = m.Env.PyTuple_Pack(m, yT, b)
	a = m.M
	if gb == 0 {
		goto kH
	}
	yU = m.G1
	yV = Fn5563(m, 0, yU+788240, gb)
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
	aoh = m.G1
	aoi = *(*int32)(unsafe.Add(a, uint32(aoh)+uint32(_consts[13])))
	yY = aoi
kI:
	if yY != 0 {
		goto kK
	}
kH:
	aoj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aoj != 0 {
		x8 = lQ
		x9 = yT
		goto bw
	}
kK:
	aok = m.Env.PyErr_Occurred(m)
	a = m.M
	if aok != 0 {
		bz = lQ
		goto o
	}
	lR = m.G1
	yZ = 0
	aol = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[13])))
	y0 = Fn5563(m, aol, lR+788328, yZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[14]))) = y0
	if y0 != 0 {
		goto kL
	}
	aom = m.Env.PyErr_Occurred(m)
	a = m.M
	if aom != 0 {
		bz = yZ
		goto o
	}
kL:
	aon = m.G1
	aoo = *(*int32)(unsafe.Add(a, uint32(aon)+uint32(_consts[15])))
	if aoo == 0 {
		goto kM
	}
	y1 = 0
	lS = m.G1
	aop = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[0])))
	aoq = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[16])))
	aor = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[17])))
	aos = m.Env.PyObject_SetAttr(m, aop, aoq, aor)
	a = m.M
	if aos < y1 {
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
	ane = x8
	anf = x9
	ang = 0
kO:
	ya = 0
	c = ane
	h = anf
	d = ang
	e = ya
	f = ya
	g = ya
	i = 1
	goto a
kC:
	an5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(an5+949988+hP+132))) = hR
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
	anh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < anh {
		bA = yb
		bB = 0
		goto p
	}
	ani = anh + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ani
	anj = 0
	if ani == anj {
		anm = yb
		goto bu
	}
	bA = yb
	bB = anj
	goto p
o:
	x8 = bz
	x9 = 1
	goto bw
kN:
	aot = m.G1
	aou = m.Env.PyDict_GetItemString(m, lT, aot+22195)
	a = m.M
	if aou != 0 {
		goto kP
	}
	y2 = 0
	y3 = m.G1
	aov = *(*int32)(unsafe.Add(a, uint32(y3)+uint32(_consts[0])))
	aow = m.Env.PyDict_SetItemString(m, lT, y3+22195, aov)
	a = m.M
	if aow < y2 {
		bz = y2
		goto o
	}
kP:
	bR = m.G1
	lU = m.G9
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[18]))) = lU
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[19]))) = lU
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[20]))) = lU
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[21]))) = bR + 951496
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[22]))) = bR + 951280
	*(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[23]))) = bR + 951104
	y4 = 0
	aox = Fn5564(m)
	a = m.M
	if aox < y4 {
		bz = y4
		goto o
	}
	y5 = 0
	aoy = Fn5565(m)
	a = m.M
	if aoy < y5 {
		bz = y5
		goto o
	}
	y6 = 0
	aoz = Fn5566(m)
	a = m.M
	if aoz < y6 {
		bz = y6
		goto o
	}
	hS = 0
	aoA = Fn5567(m)
	a = m.M
	if aoA < hS {
		bz = hS
		goto o
	}
	hT = m.G1
	aoB = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aoB
	aoC = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aoC
	aoD = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aoD
	aoE = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[27])))
	hU = Fn5568(m, aoE, b+64, 3)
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
	lW = Fn5569(m, hU, y9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lW
	if lW == 0 {
		bz = hS
		goto o
	}
	za = 0
	aoF = m.G1
	aoG = *(*int32)(unsafe.Add(a, uint32(aoF)+uint32(_consts[1])))
	aoH = m.Env.PyDict_SetItem(m, aoG, y9, lW)
	a = m.M
	if aoH < za {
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
	aoI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	lZ = Fn5569(m, aoI, y7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lZ
	if lZ == lY {
		hI = lY
		goto ac
	}
	zd = 0
	aoJ = m.G1
	aoK = *(*int32)(unsafe.Add(a, uint32(aoJ)+uint32(_consts[1])))
	aoL = m.Env.PyDict_SetItem(m, aoK, y7, lZ)
	a = m.M
	if aoL < zd {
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
	aoM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l3 = Fn5569(m, aoM, y8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	if l3 == l2 {
		hI = l2
		goto ac
	}
	zg = 0
	aoN = m.G1
	aoO = *(*int32)(unsafe.Add(a, uint32(aoN)+uint32(_consts[1])))
	aoP = m.Env.PyDict_SetItem(m, aoO, y8, l3)
	a = m.M
	if aoP < zg {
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
	aoQ = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aoQ
	ax = 1
	aoR = *(*int32)(unsafe.Add(a, uint32(zl)+uint32(_consts[29])))
	hV = Fn5568(m, aoR, b+64, ax)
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
	ane = 0
	anf = 1
	ang = hI
	goto kO
kQ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hV
	aoS = m.G1
	zm = *(*int32)(unsafe.Add(a, uint32(aoS)+uint32(_consts[28])))
	l7 = Fn5569(m, hV, zm)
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
	aoT = m.G1
	aoU = *(*int32)(unsafe.Add(a, uint32(aoT)+uint32(_consts[1])))
	aoV = m.Env.PyDict_SetItem(m, aoU, zm, l7)
	a = m.M
	if !(0 <= aoV) {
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
	bdc = *(*int64)(unsafe.Add(a, uint32(gd)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bdc
	aoW = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aoW
	aoX = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aoX
	aoY = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aoY
	aoZ = *(*int32)(unsafe.Add(a, uint32(gd)+uint32(_consts[34])))
	hY = Fn5568(m, aoZ, b+64, 5)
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
	mb = Fn5569(m, hY, zw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mb
	if mb == 0 {
		hF = be
		hG = l9
		hH = ax
		goto ad
	}
	ao0 = m.G1
	ao1 = *(*int32)(unsafe.Add(a, uint32(ao0)+uint32(_consts[1])))
	ao2 = m.Env.PyDict_SetItem(m, ao1, zw, mb)
	a = m.M
	if ao2 < 0 {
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
	ao3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	md = Fn5569(m, ao3, zs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = md
	if md == zz {
		ca = be
		cb = ax
		goto w
	}
	ao4 = m.G1
	ao5 = *(*int32)(unsafe.Add(a, uint32(ao4)+uint32(_consts[1])))
	ao6 = m.Env.PyDict_SetItem(m, ao5, zs, md)
	a = m.M
	if ao6 < 0 {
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
	ao7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mf = Fn5569(m, ao7, zt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mf
	if mf == zC {
		ca = be
		cb = ax
		goto w
	}
	ao8 = m.G1
	ao9 = *(*int32)(unsafe.Add(a, uint32(ao8)+uint32(_consts[1])))
	apa = m.Env.PyDict_SetItem(m, ao9, zt, mf)
	a = m.M
	if apa < 0 {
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
	apb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mh = Fn5569(m, apb, zu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mh
	if mh == zF {
		ca = be
		cb = ax
		goto w
	}
	apc = m.G1
	apd = *(*int32)(unsafe.Add(a, uint32(apc)+uint32(_consts[1])))
	ape = m.Env.PyDict_SetItem(m, apd, zu, mh)
	a = m.M
	if ape < 0 {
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
	apf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mj = Fn5569(m, apf, zv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mj
	if mj == zI {
		bA = be
		bB = ax
		goto p
	}
	eO = 0
	apg = m.G1
	aph = *(*int32)(unsafe.Add(a, uint32(apg)+uint32(_consts[1])))
	api = m.Env.PyDict_SetItem(m, aph, zv, mj)
	a = m.M
	if api < eO {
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
	apj = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = apj
	hZ = 1
	apk = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[37])))
	h0 = Fn5568(m, apk, b+64, hZ)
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
	apl = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(apl)+uint32(_consts[36])))
	mo = Fn5569(m, h0, zP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mo
	if mo == 0 {
		x5 = mn
		x6 = ml
		x7 = hZ
		goto aP
	}
	eP = 0
	apm = m.G1
	apn = *(*int32)(unsafe.Add(a, uint32(apm)+uint32(_consts[1])))
	apo = m.Env.PyDict_SetItem(m, apn, zP, mo)
	a = m.M
	if apo < eP {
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
	app = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = app
	a1 = 1
	apq = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[39])))
	h1 = Fn5568(m, apq, b+64, a1)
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
	and = 0
	c = f2
	h = f3
	d = f4
	e = and
	f = f5
	g = and
	i = f6
	goto a
T:
	anc = 0
	f2 = anc
	f3 = fZ
	f4 = anc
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
	anb = 0
	f2 = anb
	f3 = x5
	f4 = anb
	f5 = x6
	f6 = x7
	goto U
kR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h1
	apr = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(apr)+uint32(_consts[38])))
	ms = Fn5569(m, h1, zV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ms
	if ms != 0 {
		goto kS
	}
	mt = 0
	am7 = mt
	am8 = mt
	am9 = mt
	ana = mq
kT:
	c = am7
	h = 6
	d = am8
	e = am9
	f = ana
	g = 0
	i = a1
	goto a
kS:
	aps = m.G1
	apt = *(*int32)(unsafe.Add(a, uint32(aps)+uint32(_consts[1])))
	apu = m.Env.PyDict_SetItem(m, apt, zV, ms)
	a = m.M
	if !(0 <= apu) {
		h3 = 0
		am7 = h3
		am8 = h3
		am9 = h3
		ana = h3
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
	bdd = *(*int64)(unsafe.Add(a, uint32(mx)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bdd
	bde = *(*int64)(unsafe.Add(a, uint32(mx)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bde
	apv = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[42])))
	h4 = Fn5568(m, apv, b+64, 4)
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
	my = Fn5569(m, h4, z4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = my
	if my == 0 {
		x5 = bS
		x6 = mv
		x7 = a1
		goto aP
	}
	apw = m.G1
	apx = *(*int32)(unsafe.Add(a, uint32(apw)+uint32(_consts[1])))
	apy = m.Env.PyDict_SetItem(m, apx, z4, my)
	a = m.M
	if apy < 0 {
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
	apz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mA = Fn5569(m, apz, z1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mA
	if mA == z7 {
		bA = bS
		bB = a1
		goto p
	}
	apA = m.G1
	apB = *(*int32)(unsafe.Add(a, uint32(apA)+uint32(_consts[1])))
	apC = m.Env.PyDict_SetItem(m, apB, z1, mA)
	a = m.M
	if apC < 0 {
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
	apD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mC = Fn5569(m, apD, z2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mC
	if mC == Aa {
		bA = bS
		bB = a1
		goto p
	}
	apE = m.G1
	apF = *(*int32)(unsafe.Add(a, uint32(apE)+uint32(_consts[1])))
	apG = m.Env.PyDict_SetItem(m, apF, z2, mC)
	a = m.M
	if apG < 0 {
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
	apH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mE = Fn5569(m, apH, z3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mE
	if mE == Ad {
		bA = bS
		bB = a1
		goto p
	}
	eQ = 0
	apI = m.G1
	apJ = *(*int32)(unsafe.Add(a, uint32(apI)+uint32(_consts[1])))
	apK = m.Env.PyDict_SetItem(m, apJ, z3, mE)
	a = m.M
	if apK < eQ {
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
	apL = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = apL
	h6 = 1
	apM = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[46])))
	h7 = Fn5568(m, apM, b+64, h6)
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
	apN = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(apN)+uint32(_consts[45])))
	mJ = Fn5569(m, h7, Ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mJ
	if mJ == 0 {
		x5 = mI
		x6 = mG
		x7 = h6
		goto aP
	}
	eR = 0
	apO = m.G1
	apP = *(*int32)(unsafe.Add(a, uint32(apO)+uint32(_consts[1])))
	apQ = m.Env.PyDict_SetItem(m, apP, Ak, mJ)
	a = m.M
	if apQ < eR {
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
	apR = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = apR
	gf = 1
	apS = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[46])))
	h8 = Fn5568(m, apS, b+64, gf)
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
	apT = m.G1
	apU = *(*int32)(unsafe.Add(a, uint32(apT)+uint32(_consts[47])))
	mN = Fn5569(m, h8, apU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mN
	if mN != 0 {
		goto kU
	}
	mO = 0
	am3 = mO
	am4 = mO
	am5 = mO
	am6 = mL
kV:
	c = am3
	h = 14
	d = am4
	e = am5
	f = am6
	g = 0
	i = gf
	goto a
kU:
	Aq = m.G1
	apV = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[1])))
	apW = *(*int32)(unsafe.Add(a, uint32(Aq)+uint32(_consts[48])))
	apX = m.Env.PyDict_SetItem(m, apV, apW, mN)
	a = m.M
	if !(0 <= apX) {
		ia = 0
		am3 = ia
		am4 = ia
		am5 = ia
		am6 = ia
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
	Fn5570(m, gg, b+60, b+48, b+44)
	a = m.M
	Av = 17
	apY = m.G1
	apZ = *(*int32)(unsafe.Add(a, uint32(apY)+uint32(_consts[49])))
	mR = Fn5568(m, apZ, ib, ib)
	a = m.M
	if mR == ib {
		eS = Av
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mR
	Aw = m.G1
	ap0 = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[1])))
	ap1 = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[49])))
	ap2 = m.Env.PyDict_SetItem(m, ap0, ap1, mR)
	a = m.M
	if ap2 < 0 {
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
	ap3 = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap3
	mT = 18
	ap4 = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[42])))
	mU = Fn5568(m, ap4, b+64, 1)
	a = m.M
	if mU == Az {
		eS = mT
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mU
	ap5 = m.G1
	AB = *(*int32)(unsafe.Add(a, uint32(ap5)+uint32(_consts[50])))
	mV = Fn5569(m, mU, AB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mV
	if mV == 0 {
		eS = mT
		goto ae
	}
	ap6 = m.G1
	ap7 = *(*int32)(unsafe.Add(a, uint32(ap6)+uint32(_consts[1])))
	ap8 = m.Env.PyDict_SetItem(m, ap7, AB, mV)
	a = m.M
	if ap8 < 0 {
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
	ap9 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn5561(m, ap9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ic
	aqa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn5561(m, aqa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ic
	aqb = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5561(m, aqb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ic
kW:
	arV = m.G1
	arW = *(*int32)(unsafe.Add(a, uint32(arV)+uint32(_consts[43])))
	mZ = Fn5581(m, arW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mZ
	m0 = 0
	if mZ == m0 {
		am0 = gf
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mZ
	eT = 1
	BF = m.Env.PyTuple_FromArray(m, b+64, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = BF
	if BF == 0 {
		am0 = eT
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
	arX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	BJ = arX
kX:
	BK = Fn5574(m, BJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = BK
	if BK != 0 {
		goto kY
	}
	m2 = 0
	amW = m2
	amX = m2
	amY = m2
	amZ = m0
kZ:
	c = amW
	h = 55
	d = amX
	e = amY
	f = amZ
	g = 0
	i = eT
	goto a
l:
	bcW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bcX = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bcY = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5580(m, gg, bcW, bcX, bcY)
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
	fV = am1
	fW = am2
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
	aqc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5561(m, aqc)
	a = m.M
	id = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = id
	aqd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5561(m, aqd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = id
	aqe = m.G3
	aqf = *(*int32)(unsafe.Add(a, uint32(aqe)))
	aqg = Fn5571(m, gg, aqf)
	a = m.M
	if aqg == 0 {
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
	Fn5572(m, AG+22195, eS, AG+1976)
	a = m.M
	Fn5573(m, gg, b+56, b+52, b+40)
	a = m.M
	aqh = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aqh
	ak = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if ak == 0 {
		AH = 0
		am1 = AH
		am2 = AH
		goto b1
	}
	AI = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < AI {
		goto k0
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = AI + 1
k0:
	J = Fn5574(m, ak)
	a = m.M
	if J == 0 {
		am1 = ak
		am2 = ak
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
	V = Fn5575(m, AL, J)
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
	aqi = *(*int32)(unsafe.Add(a, uint32(AM)+uint32(_consts[51])))
	B = Fn5576(m, V, J, AN, AN, 0, aqi)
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
	aqj = m.G1
	aqk = m.Env.PyDict_SetItemString(m, B, aqj+88111, ak)
	a = m.M
	if !(0 <= aqk) {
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
	aql = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[52])))
	aqm = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[53])))
	aqn = m.Env.PyDict_SetItem(m, cf, aql, aqm)
	a = m.M
	if aqn < 0 {
		goto b2
	}
	gh = m.G1
	aqo = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[54])))
	aqp = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[51])))
	aqq = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[1])))
	aqr = *(*int32)(unsafe.Add(a, uint32(gh)+uint32(_consts[55])))
	cg = Fn5577(m, gh+788160, aqo, aqp, aqq, aqr)
	a = m.M
	if cg == 0 {
		goto b2
	}
	aqs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cg)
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
	cM = Fn5578(m, cg)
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
	aqt = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aqu = m.G9
	aqv = m.G1
	AT = *(*int32)(unsafe.Add(a, uint32(aqv)+uint32(_consts[56])))
	if aqt != aqu {
		goto k2
	}
	aqw = m.Env.PyDict_SetItem(m, B, AT, cM)
	a = m.M
	AU = aqw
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
	aqx = m.Env.PyObject_SetItem(m, B, AT, cM)
	a = m.M
	AU = aqx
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
	aqy = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[57])))
	aqz = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[35])))
	aqA = m.Env.PyDict_SetItem(m, bT, aqy, aqz)
	a = m.M
	if aqA < 0 {
		goto aQ
	}
	AY = m.G1
	aqB = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[52])))
	aqC = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[58])))
	aqD = m.Env.PyDict_SetItem(m, bT, aqB, aqC)
	a = m.M
	if aqD < 0 {
		goto aQ
	}
	gj = m.G1
	aqE = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[59])))
	aqF = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[51])))
	aqG = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[1])))
	aqH = *(*int32)(unsafe.Add(a, uint32(gj)+uint32(_consts[60])))
	ch = Fn5577(m, gj+788176, aqE, aqF, aqG, aqH)
	a = m.M
	if ch == 0 {
		goto aQ
	}
	aqI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ch)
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
	cN = Fn5578(m, ch)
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
	aqJ = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aqK = m.G9
	aqL = m.G1
	A1 = *(*int32)(unsafe.Add(a, uint32(aqL)+uint32(_consts[61])))
	if aqJ != aqK {
		goto k5
	}
	aqM = m.Env.PyDict_SetItem(m, B, A1, cN)
	a = m.M
	A2 = aqM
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
	aqN = m.Env.PyObject_SetItem(m, B, A1, cN)
	a = m.M
	A2 = aqN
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
	aqO = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[62])))
	aqP = *(*int32)(unsafe.Add(a, uint32(A5)+uint32(_consts[35])))
	aqQ = m.Env.PyDict_SetItem(m, bC, aqO, aqP)
	a = m.M
	if aqQ < 0 {
		goto aq
	}
	A6 = m.G1
	aqR = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[63])))
	aqS = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[35])))
	aqT = m.Env.PyDict_SetItem(m, bC, aqR, aqS)
	a = m.M
	if aqT < 0 {
		goto aq
	}
	A7 = m.G1
	aqU = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[52])))
	aqV = *(*int32)(unsafe.Add(a, uint32(A7)+uint32(_consts[58])))
	aqW = m.Env.PyDict_SetItem(m, bC, aqU, aqV)
	a = m.M
	if aqW < 0 {
		goto aq
	}
	gl = m.G1
	aqX = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[64])))
	aqY = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[51])))
	aqZ = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[1])))
	aq0 = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[65])))
	ci = Fn5577(m, gl+788192, aqX, aqY, aqZ, aq0)
	a = m.M
	if ci == 0 {
		goto aq
	}
	aq1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ci)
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
	cO = Fn5578(m, ci)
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
	aq2 = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aq3 = m.G9
	aq4 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(aq4)+uint32(_consts[66])))
	if aq2 != aq3 {
		goto k8
	}
	aq5 = m.Env.PyDict_SetItem(m, B, Ba, cO)
	a = m.M
	Bb = aq5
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
	aq6 = m.Env.PyObject_SetItem(m, B, Ba, cO)
	a = m.M
	Bb = aq6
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
	aq7 = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[67])))
	aq8 = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[68])))
	aq9 = m.Env.PyDict_SetItem(m, bD, aq7, aq8)
	a = m.M
	if aq9 < 0 {
		goto ar
	}
	Bf = m.G1
	ara = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[69])))
	arb = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[44])))
	arc = m.Env.PyDict_SetItem(m, bD, ara, arb)
	a = m.M
	if arc < 0 {
		goto ar
	}
	Bg = m.G1
	ard = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[52])))
	are = *(*int32)(unsafe.Add(a, uint32(Bg)+uint32(_consts[70])))
	arf = m.Env.PyDict_SetItem(m, bD, ard, are)
	a = m.M
	if arf < 0 {
		goto ar
	}
	gn = m.G1
	arg = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[71])))
	arh = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[51])))
	ari = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[1])))
	arj = *(*int32)(unsafe.Add(a, uint32(gn)+uint32(_consts[72])))
	cj = Fn5577(m, gn+788208, arg, arh, ari, arj)
	a = m.M
	if cj == 0 {
		goto ar
	}
	ark = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cj)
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
	cP = Fn5578(m, cj)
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
	arl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	arm = m.G9
	arn = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(arn)+uint32(_consts[73])))
	if arl != arm {
		goto lb
	}
	aro = m.Env.PyDict_SetItem(m, B, Bj, cP)
	a = m.M
	Bk = aro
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
	arp = m.Env.PyObject_SetItem(m, B, Bj, cP)
	a = m.M
	Bk = arp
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
	arq = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[74])))
	arr = *(*int32)(unsafe.Add(a, uint32(Bn)+uint32(_consts[75])))
	ars = m.Env.PyDict_SetItem(m, bE, arq, arr)
	a = m.M
	if ars < 0 {
		goto as
	}
	Bo = m.G1
	art = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[69])))
	aru = *(*int32)(unsafe.Add(a, uint32(Bo)+uint32(_consts[76])))
	arv = m.Env.PyDict_SetItem(m, bE, art, aru)
	a = m.M
	if arv < 0 {
		goto as
	}
	Bp = m.G1
	arw = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[52])))
	arx = *(*int32)(unsafe.Add(a, uint32(Bp)+uint32(_consts[68])))
	ary = m.Env.PyDict_SetItem(m, bE, arw, arx)
	a = m.M
	if ary < 0 {
		goto as
	}
	gq = m.G1
	arz = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[77])))
	arA = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[51])))
	arB = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[1])))
	arC = *(*int32)(unsafe.Add(a, uint32(gq)+uint32(_consts[78])))
	ck = Fn5577(m, gq+788224, arz, arA, arB, arC)
	a = m.M
	if ck == 0 {
		goto as
	}
	arD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ck)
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
	cQ = Fn5578(m, ck)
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
	arE = *(*int32)(unsafe.Add(a, uint32(B)+4))
	arF = m.G9
	arG = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(arG)+uint32(_consts[79])))
	if arE != arF {
		goto le
	}
	arH = m.Env.PyDict_SetItem(m, B, Bs, cQ)
	a = m.M
	Bt = arH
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
	arI = m.Env.PyObject_SetItem(m, B, Bs, cQ)
	a = m.M
	Bt = arI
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
	arJ = m.G1
	arK = *(*int32)(unsafe.Add(a, uint32(arJ)+uint32(_consts[50])))
	cR = Fn5579(m, V, arK, J, B, 0)
	a = m.M
	if cR == 0 {
		fV = 0
		fW = V
		fX = J
		fY = B
		goto V
	}
	arL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cR)
	a = m.M
	Bw = m.G1
	arM = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[1])))
	arN = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[50])))
	arO = m.Env.PyDict_SetItem(m, arM, arN, cR)
	a = m.M
	if !(0 <= arO) {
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
	arP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5561(m, arP)
	a = m.M
	mY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mY
	arQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5561(m, arQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mY
	arR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn5561(m, arR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = mY
	arS = *(*int32)(unsafe.Add(a, uint32(b)+60))
	arT = *(*int32)(unsafe.Add(a, uint32(b)+48))
	arU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn5580(m, gg, arS, arT, arU)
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
	i = am0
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
	arY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m5 = Fn5575(m, m4, arY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = m5
	if m5 == m4 {
		goto ck
	}
	BN = m.G1
	arZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BO = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[80])))
	BP = 0
	ar0 = *(*int32)(unsafe.Add(a, uint32(BN)+uint32(_consts[51])))
	bf = Fn5576(m, m5, arZ, BO, BO, BP, ar0)
	a = m.M
	if bf == BP {
		goto ck
	}
	ar1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ar1 == m6 {
		im = m6
		goto lh
	}
	ar2 = m.G1
	ar3 = m.Env.PyDict_SetItemString(m, bf, ar2+88111, m6)
	a = m.M
	if ar3 < 0 {
		goto aW
	}
	ar4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	im = ar4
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
	ar5 = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[81])))
	ar6 = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[82])))
	ar7 = m.Env.PyDict_SetItem(m, m7, ar5, ar6)
	a = m.M
	if ar7 < 0 {
		goto aX
	}
	ar8 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	ar9 = m.G9
	asa = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(asa)+uint32(_consts[83])))
	BV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ar8 != ar9 {
		goto li
	}
	asb = m.Env.PyDict_SetItem(m, bf, BU, BV)
	a = m.M
	BW = asb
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
	asd = m.G1
	ase = *(*int32)(unsafe.Add(a, uint32(b)+40))
	asf = *(*int32)(unsafe.Add(a, uint32(asd)+uint32(_consts[80])))
	asg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	na = Fn5579(m, ase, asf, asg, bf, m9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = na
	if na == m9 {
		goto aW
	}
	ash = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, na)
	a = m.M
	BZ = m.G1
	asi = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[1])))
	asj = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[80])))
	ask = *(*int32)(unsafe.Add(a, uint32(b)+52))
	asl = m.Env.PyDict_SetItem(m, asi, asj, ask)
	a = m.M
	if asl < 0 {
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
	asm = m.G1
	asn = *(*int32)(unsafe.Add(a, uint32(asm)+uint32(_consts[80])))
	nf = Fn5581(m, asn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nf
	if nf == B8 {
		amV = eT
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nf
	cl = 1
	B9 = m.Env.PyTuple_FromArray(m, b+64, cl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = B9
	if B9 == 0 {
		amV = cl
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
	aso = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Cd = aso
lk:
	a2 = Fn5574(m, Cd)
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
	amW = lq
	amX = lq
	amY = lq
	amZ = lq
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
	asc = m.Env.PyObject_SetItem(m, bf, BU, BV)
	a = m.M
	BW = asc
	goto lj
cr:
	ln = 0
	c = ln
	h = 59
	d = ln
	e = ln
	f = nd
	g = ln
	i = amV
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
	nj = Fn5575(m, ni, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nj
	if nj == ni {
		goto t
	}
	Cg = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[84])))
	Ci = 0
	asp = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[51])))
	nk = Fn5576(m, nj, a2, Ch, Ch, Ci, asp)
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
	asq = m.G1
	asr = m.Env.PyDict_SetItemString(m, nk, asq+88111, nl)
	a = m.M
	if asr < 0 {
		goto t
	}
	ass = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ip = ass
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
	ast = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[85])))
	asu = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[86])))
	asv = m.Env.PyDict_SetItem(m, nm, ast, asu)
	a = m.M
	if asv < 0 {
		goto t
	}
	Cn = m.G1
	asw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	asx = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[87])))
	asy = *(*int32)(unsafe.Add(a, uint32(Cn)+uint32(_consts[88])))
	asz = m.Env.PyDict_SetItem(m, asw, asx, asy)
	a = m.M
	if asz < 0 {
		goto t
	}
	Co = m.G1
	asA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	asB = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[89])))
	asC = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[90])))
	asD = m.Env.PyDict_SetItem(m, asA, asB, asC)
	a = m.M
	if asD < 0 {
		goto t
	}
	nn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	asE = *(*int32)(unsafe.Add(a, uint32(nn)+4))
	asF = m.G9
	asG = m.G1
	Cp = *(*int32)(unsafe.Add(a, uint32(asG)+uint32(_consts[91])))
	Cq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if asE != asF {
		goto ln
	}
	asH = m.Env.PyDict_SetItem(m, nn, Cp, Cq)
	a = m.M
	Cr = asH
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
	asJ = *(*int32)(unsafe.Add(a, uint32(np)+4))
	asK = m.G9
	asL = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(asL)+uint32(_consts[85])))
	if asJ != asK {
		goto lp
	}
	asM = m.G5
	asN = m.Env.PyDict_SetItem(m, np, Cu, asM)
	a = m.M
	Cv = asN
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
	amT = 0
	c = n
	h = o
	d = p
	e = q
	f = amT
	g = amT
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
	asI = m.Env.PyObject_SetItem(m, nn, Cp, Cq)
	a = m.M
	Cr = asI
	goto lo
lp:
	asO = m.G5
	asP = m.Env.PyObject_SetItem(m, np, Cu, asO)
	a = m.M
	Cv = asP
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
	amU = 0
	s = amU
	t = cn
	u = amU
	v = a3
	w = aD
	goto c
lr:
	nq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	asQ = *(*int32)(unsafe.Add(a, uint32(nq)+4))
	asR = m.G9
	asS = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(asS)+uint32(_consts[87])))
	if asQ != asR {
		goto ls
	}
	asT = m.G5
	asU = m.Env.PyDict_SetItem(m, nq, Cx, asT)
	a = m.M
	Cy = asU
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
	asV = m.G5
	asW = m.Env.PyObject_SetItem(m, nq, Cx, asV)
	a = m.M
	Cy = asW
	goto lt
lu:
	nr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	asX = *(*int32)(unsafe.Add(a, uint32(nr)+4))
	asY = m.G9
	asZ = m.G1
	CA = *(*int32)(unsafe.Add(a, uint32(asZ)+uint32(_consts[89])))
	if asX != asY {
		goto lv
	}
	as0 = m.G5
	as1 = m.Env.PyDict_SetItem(m, nr, CA, as0)
	a = m.M
	CB = as1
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
	as2 = m.G5
	as3 = m.Env.PyObject_SetItem(m, nr, CA, as2)
	a = m.M
	CB = as3
	goto lw
lx:
	as4 = m.G1
	as5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	as6 = *(*int32)(unsafe.Add(a, uint32(as4)+uint32(_consts[84])))
	as7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CD = 0
	ns = Fn5579(m, as5, as6, a2, as7, CD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ns
	if ns == CD {
		goto t
	}
	as8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ns)
	a = m.M
	CE = m.G1
	as9 = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[1])))
	ata = *(*int32)(unsafe.Add(a, uint32(CE)+uint32(_consts[84])))
	atb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	atc = m.Env.PyDict_SetItem(m, as9, ata, atb)
	a = m.M
	if atc < 0 {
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
	atd = m.G1
	ate = *(*int32)(unsafe.Add(a, uint32(atd)+uint32(_consts[80])))
	eU = Fn5581(m, ate)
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
	CS = Fn5574(m, cS)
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
	atf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bU = Fn5575(m, 0, atf)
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
	atg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	CX = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[92])))
	CY = 0
	ath = *(*int32)(unsafe.Add(a, uint32(CW)+uint32(_consts[51])))
	nx = Fn5576(m, bU, atg, CX, CX, CY, ath)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nx
	if nx == CY {
		goto x
	}
	ati = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ny = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ati == ny {
		is = ny
		goto lz
	}
	atj = m.G1
	atk = m.Env.PyDict_SetItemString(m, nx, atj+88111, ny)
	a = m.M
	if atk < 0 {
		goto x
	}
	atl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	is = atl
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
	atm = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[85])))
	atn = *(*int32)(unsafe.Add(a, uint32(C2)+uint32(_consts[58])))
	ato = m.Env.PyDict_SetItem(m, nz, atm, atn)
	a = m.M
	if ato < 0 {
		goto x
	}
	C3 = m.G1
	atp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	atq = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[93])))
	atr = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[86])))
	ats = m.Env.PyDict_SetItem(m, atp, atq, atr)
	a = m.M
	if ats < 0 {
		goto x
	}
	C4 = m.G1
	att = *(*int32)(unsafe.Add(a, uint32(b)+56))
	atu = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[87])))
	atv = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[88])))
	atw = m.Env.PyDict_SetItem(m, att, atu, atv)
	a = m.M
	if atw < 0 {
		goto x
	}
	nA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	atx = *(*int32)(unsafe.Add(a, uint32(nA)+4))
	aty = m.G9
	atz = m.G1
	C5 = *(*int32)(unsafe.Add(a, uint32(atz)+uint32(_consts[91])))
	C6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if atx != aty {
		goto lA
	}
	atA = m.Env.PyDict_SetItem(m, nA, C5, C6)
	a = m.M
	C7 = atA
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
	atC = *(*int32)(unsafe.Add(a, uint32(nC)+4))
	atD = m.G9
	atE = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(atE)+uint32(_consts[93])))
	if atC != atD {
		goto lC
	}
	atF = m.G5
	atG = m.Env.PyDict_SetItem(m, nC, Da, atF)
	a = m.M
	Db = atG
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
	atB = m.Env.PyObject_SetItem(m, nA, C5, C6)
	a = m.M
	C7 = atB
	goto lB
lC:
	atH = m.G5
	atI = m.Env.PyObject_SetItem(m, nC, Da, atH)
	a = m.M
	Db = atI
	goto lD
lE:
	nD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	atJ = *(*int32)(unsafe.Add(a, uint32(nD)+4))
	atK = m.G9
	atL = m.G1
	Dd = *(*int32)(unsafe.Add(a, uint32(atL)+uint32(_consts[87])))
	if atJ != atK {
		goto lF
	}
	atM = m.G5
	atN = m.Env.PyDict_SetItem(m, nD, Dd, atM)
	a = m.M
	De = atN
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
	atO = m.G5
	atP = m.Env.PyObject_SetItem(m, nD, Dd, atO)
	a = m.M
	De = atP
	goto lG
lH:
	atQ = m.G1
	atR = *(*int32)(unsafe.Add(a, uint32(atQ)+uint32(_consts[92])))
	atS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	atT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Dg = 0
	nE = Fn5579(m, bU, atR, atS, atT, Dg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nE
	if nE == Dg {
		goto x
	}
	atU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nE)
	a = m.M
	Dh = m.G1
	atV = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[1])))
	atW = *(*int32)(unsafe.Add(a, uint32(Dh)+uint32(_consts[92])))
	atX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	atY = m.Env.PyDict_SetItem(m, atV, atW, atX)
	a = m.M
	if atY < 0 {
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
	atZ = m.G1
	at0 = *(*int32)(unsafe.Add(a, uint32(atZ)+uint32(_consts[80])))
	nI = Fn5581(m, at0)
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
	at1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Dt = at1
lI:
	Du = Fn5574(m, Dt)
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
	at2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	nN = Fn5575(m, nM, at2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nN
	if nN == nM {
		goto aY
	}
	Dx = m.G1
	at3 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Dy = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[94])))
	Dz = 0
	at4 = *(*int32)(unsafe.Add(a, uint32(Dx)+uint32(_consts[51])))
	nO = Fn5576(m, nN, at3, Dy, Dy, Dz, at4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nO
	if nO == Dz {
		goto aY
	}
	at5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if at5 == a3 {
		goto lJ
	}
	at6 = m.G1
	at7 = m.Env.PyDict_SetItemString(m, nO, at6+88111, a3)
	a = m.M
	if at7 < 0 {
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
	at8 = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[95])))
	at9 = *(*int32)(unsafe.Add(a, uint32(DC)+uint32(_consts[58])))
	aua = m.Env.PyDict_SetItem(m, aE, at8, at9)
	a = m.M
	if aua < 0 {
		goto D
	}
	DD = m.G1
	aub = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[96])))
	auc = *(*int32)(unsafe.Add(a, uint32(DD)+uint32(_consts[86])))
	aud = m.Env.PyDict_SetItem(m, aE, aub, auc)
	a = m.M
	if aud < 0 {
		goto D
	}
	DE = m.G1
	aue = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[97])))
	auf = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[86])))
	aug = m.Env.PyDict_SetItem(m, aE, aue, auf)
	a = m.M
	if aug < 0 {
		goto D
	}
	DF = m.G1
	auh = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[98])))
	aui = *(*int32)(unsafe.Add(a, uint32(DF)+uint32(_consts[86])))
	auj = m.Env.PyDict_SetItem(m, aE, auh, aui)
	a = m.M
	if auj < 0 {
		goto D
	}
	DG = m.G1
	auk = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[99])))
	aul = *(*int32)(unsafe.Add(a, uint32(DG)+uint32(_consts[100])))
	aum = m.Env.PyDict_SetItem(m, aE, auk, aul)
	a = m.M
	if aum < 0 {
		goto D
	}
	DH = m.G1
	aun = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[101])))
	auo = *(*int32)(unsafe.Add(a, uint32(DH)+uint32(_consts[102])))
	aup = m.Env.PyDict_SetItem(m, aE, aun, auo)
	a = m.M
	if aup < 0 {
		goto D
	}
	DI = m.G1
	auq = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[103])))
	aur = *(*int32)(unsafe.Add(a, uint32(DI)+uint32(_consts[58])))
	aus = m.Env.PyDict_SetItem(m, aE, auq, aur)
	a = m.M
	if aus < 0 {
		goto D
	}
	nP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aut = *(*int32)(unsafe.Add(a, uint32(nP)+4))
	auu = m.G9
	auv = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(auv)+uint32(_consts[91])))
	if aut != auu {
		goto lK
	}
	auw = m.Env.PyDict_SetItem(m, nP, DJ, aE)
	a = m.M
	DK = auw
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
	auy = *(*int32)(unsafe.Add(a, uint32(nQ)+4))
	auz = m.G9
	auA = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(auA)+uint32(_consts[96])))
	if auy != auz {
		goto lM
	}
	auB = m.G5
	auC = m.Env.PyDict_SetItem(m, nQ, DN, auB)
	a = m.M
	DO = auC
lN:
	DP = 0
	if DP <= DO {
		goto lO
	}
	ah = 73
	ai = DP
	aj = aD
i:
	amS = 0
	n = amS
	o = ah
	p = ai
	q = amS
	r = aj
	goto d
m:
	ah = bc
	ai = 0
	aj = bd
	goto i
D:
	amR = 0
	s = amR
	t = cn
	u = amR
	v = aE
	w = aD
	goto c
lK:
	aux = m.Env.PyObject_SetItem(m, nP, DJ, aE)
	a = m.M
	DK = aux
	goto lL
lM:
	auD = m.G5
	auE = m.Env.PyObject_SetItem(m, nQ, DN, auD)
	a = m.M
	DO = auE
	goto lN
lO:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	auF = *(*int32)(unsafe.Add(a, uint32(nR)+4))
	auG = m.G9
	auH = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(auH)+uint32(_consts[97])))
	if auF != auG {
		goto lP
	}
	auI = m.G5
	auJ = m.Env.PyDict_SetItem(m, nR, DQ, auI)
	a = m.M
	DR = auJ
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
	auK = m.G5
	auL = m.Env.PyObject_SetItem(m, nR, DQ, auK)
	a = m.M
	DR = auL
	goto lQ
lR:
	nS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	auM = *(*int32)(unsafe.Add(a, uint32(nS)+4))
	auN = m.G9
	auO = m.G1
	DT = *(*int32)(unsafe.Add(a, uint32(auO)+uint32(_consts[98])))
	if auM != auN {
		goto lS
	}
	auP = m.G5
	auQ = m.Env.PyDict_SetItem(m, nS, DT, auP)
	a = m.M
	DU = auQ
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
	auR = m.G5
	auS = m.Env.PyObject_SetItem(m, nS, DT, auR)
	a = m.M
	DU = auS
	goto lT
lU:
	nT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	auT = *(*int32)(unsafe.Add(a, uint32(nT)+4))
	auU = m.G9
	auV = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(auV)+uint32(_consts[99])))
	if auT != auU {
		goto lV
	}
	auW = m.G5
	auX = m.Env.PyDict_SetItem(m, nT, DW, auW)
	a = m.M
	DX = auX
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
	auY = m.G5
	auZ = m.Env.PyObject_SetItem(m, nT, DW, auY)
	a = m.M
	DX = auZ
	goto lW
lX:
	nU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	au0 = *(*int32)(unsafe.Add(a, uint32(nU)+4))
	au1 = m.G9
	au2 = m.G1
	DZ = *(*int32)(unsafe.Add(a, uint32(au2)+uint32(_consts[101])))
	if au0 != au1 {
		goto lY
	}
	au3 = m.G5
	au4 = m.Env.PyDict_SetItem(m, nU, DZ, au3)
	a = m.M
	D0 = au4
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
	au5 = m.G5
	au6 = m.Env.PyObject_SetItem(m, nU, DZ, au5)
	a = m.M
	D0 = au6
	goto lZ
l0:
	au7 = m.G1
	au8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	au9 = *(*int32)(unsafe.Add(a, uint32(au7)+uint32(_consts[94])))
	ava = *(*int32)(unsafe.Add(a, uint32(b)+40))
	avb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	D2 = 0
	cT = Fn5579(m, au8, au9, ava, avb, D2)
	a = m.M
	if cT == D2 {
		bA = cn
		bB = aD
		goto p
	}
	avc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cT)
	a = m.M
	D3 = m.G1
	avd = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[1])))
	ave = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[94])))
	avf = m.Env.PyDict_SetItem(m, avd, ave, cT)
	a = m.M
	if !(0 <= avf) {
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
	avg = m.G1
	avh = *(*int32)(unsafe.Add(a, uint32(avg)+uint32(_consts[80])))
	nY = Fn5581(m, avh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = nY
	if nY == Ed {
		amQ = aD
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nY
	cU = 1
	Ee = m.Env.PyTuple_FromArray(m, b+64, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ee
	if Ee == 0 {
		amQ = cU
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
	avi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ei = avi
l1:
	Ej = Fn5574(m, Ei)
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
	avj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n2 = Fn5575(m, n1, avj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n2
	if n2 == n1 {
		goto aZ
	}
	Em = m.G1
	avk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	En = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[104])))
	Eo = 0
	avl = *(*int32)(unsafe.Add(a, uint32(Em)+uint32(_consts[51])))
	ac = Fn5576(m, n2, avk, En, En, Eo, avl)
	a = m.M
	if ac == Eo {
		goto aZ
	}
	avm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if avm == n3 {
		iu = n3
		goto l2
	}
	avn = m.G1
	avo = m.Env.PyDict_SetItemString(m, ac, avn+88111, n3)
	a = m.M
	if avo < 0 {
		goto E
	}
	avp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iu = avp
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
	avq = *(*int32)(unsafe.Add(a, uint32(Es)+uint32(_consts[29])))
	avr = *(*int32)(unsafe.Add(a, uint32(Es)+uint32(_consts[105])))
	avs = m.Env.PyDict_SetItem(m, n4, avq, avr)
	a = m.M
	if avs < 0 {
		goto E
	}
	Et = m.G1
	avt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	avu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[106])))
	avv = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[58])))
	avw = m.Env.PyDict_SetItem(m, avt, avu, avv)
	a = m.M
	if avw < 0 {
		goto E
	}
	Eu = m.G1
	avx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	avy = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[97])))
	avz = *(*int32)(unsafe.Add(a, uint32(Eu)+uint32(_consts[86])))
	avA = m.Env.PyDict_SetItem(m, avx, avy, avz)
	a = m.M
	if avA < 0 {
		goto E
	}
	avB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	avC = m.G9
	avD = m.G1
	Ev = *(*int32)(unsafe.Add(a, uint32(avD)+uint32(_consts[91])))
	Ew = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if avB != avC {
		goto l3
	}
	avE = m.Env.PyDict_SetItem(m, ac, Ev, Ew)
	a = m.M
	Ex = avE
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
	avG = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	avH = m.G9
	avI = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(avI)+uint32(_consts[29])))
	if avG != avH {
		goto l5
	}
	avJ = m.G5
	avK = m.Env.PyDict_SetItem(m, ac, EA, avJ)
	a = m.M
	EB = avK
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
	i = amQ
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
	avF = m.Env.PyObject_SetItem(m, ac, Ev, Ew)
	a = m.M
	Ex = avF
	goto l4
l5:
	avL = m.G5
	avM = m.Env.PyObject_SetItem(m, ac, EA, avL)
	a = m.M
	EB = avM
	goto l6
l7:
	avN = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	avO = m.G9
	avP = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(avP)+uint32(_consts[97])))
	if avN != avO {
		goto l8
	}
	avQ = m.G5
	avR = m.Env.PyDict_SetItem(m, ac, ED, avQ)
	a = m.M
	EE = avR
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
	avS = m.G5
	avT = m.Env.PyObject_SetItem(m, ac, ED, avS)
	a = m.M
	EE = avT
	goto l9
ma:
	avU = m.G1
	avV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	avW = *(*int32)(unsafe.Add(a, uint32(avU)+uint32(_consts[104])))
	avX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	EG = 0
	n6 = Fn5579(m, avV, avW, avX, ac, EG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n6
	if n6 == EG {
		goto E
	}
	avY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n6)
	a = m.M
	EH = m.G1
	avZ = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[1])))
	av0 = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[104])))
	av1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	av2 = m.Env.PyDict_SetItem(m, avZ, av0, av1)
	a = m.M
	if av2 < 0 {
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
	av3 = m.G1
	av4 = *(*int32)(unsafe.Add(a, uint32(av3)+uint32(_consts[80])))
	oa = Fn5581(m, av4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oa
	if oa == EQ {
		amP = cU
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oa
	cV = 1
	ER = m.Env.PyTuple_FromArray(m, b+64, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ER
	if ER == 0 {
		amP = cV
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
	av5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	EV = av5
mb:
	bg = Fn5574(m, EV)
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
	i = amP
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
	oe = Fn5575(m, od, bg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oe
	if oe == od {
		goto u
	}
	EY = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[107])))
	E0 = 0
	av6 = *(*int32)(unsafe.Add(a, uint32(EY)+uint32(_consts[51])))
	of = Fn5576(m, oe, bg, EZ, EZ, E0, av6)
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
	av7 = m.G1
	av8 = m.Env.PyDict_SetItemString(m, of, av7+88111, og)
	a = m.M
	if av8 < 0 {
		goto u
	}
	av9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iw = av9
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
	awa = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[87])))
	awb = *(*int32)(unsafe.Add(a, uint32(E4)+uint32(_consts[108])))
	awc = m.Env.PyDict_SetItem(m, oh, awa, awb)
	a = m.M
	if awc < 0 {
		goto u
	}
	E5 = m.G1
	awd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	awe = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[97])))
	awf = *(*int32)(unsafe.Add(a, uint32(E5)+uint32(_consts[86])))
	awg = m.Env.PyDict_SetItem(m, awd, awe, awf)
	a = m.M
	if awg < 0 {
		goto u
	}
	E6 = m.G1
	awh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	awi = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[109])))
	awj = *(*int32)(unsafe.Add(a, uint32(E6)+uint32(_consts[110])))
	awk = m.Env.PyDict_SetItem(m, awh, awi, awj)
	a = m.M
	if awk < 0 {
		goto u
	}
	oi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	awl = *(*int32)(unsafe.Add(a, uint32(oi)+4))
	awm = m.G9
	awn = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(awn)+uint32(_consts[91])))
	E8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if awl != awm {
		goto me
	}
	awo = m.Env.PyDict_SetItem(m, oi, E7, E8)
	a = m.M
	E9 = awo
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
	awq = *(*int32)(unsafe.Add(a, uint32(ok)+4))
	awr = m.G9
	aws = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(aws)+uint32(_consts[97])))
	if awq != awr {
		goto mg
	}
	awt = m.G5
	awu = m.Env.PyDict_SetItem(m, ok, Fc, awt)
	a = m.M
	Fd = awu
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
	awp = m.Env.PyObject_SetItem(m, oi, E7, E8)
	a = m.M
	E9 = awp
	goto mf
mg:
	awv = m.G5
	aww = m.Env.PyObject_SetItem(m, ok, Fc, awv)
	a = m.M
	Fd = aww
	goto mh
mi:
	ol = *(*int32)(unsafe.Add(a, uint32(b)+52))
	awx = *(*int32)(unsafe.Add(a, uint32(ol)+4))
	awy = m.G9
	awz = m.G1
	Ff = *(*int32)(unsafe.Add(a, uint32(awz)+uint32(_consts[109])))
	if awx != awy {
		goto mj
	}
	awA = m.G5
	awB = m.Env.PyDict_SetItem(m, ol, Ff, awA)
	a = m.M
	Fg = awB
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
	awC = m.G5
	awD = m.Env.PyObject_SetItem(m, ol, Ff, awC)
	a = m.M
	Fg = awD
	goto mk
ml:
	awE = m.G1
	awF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	awG = *(*int32)(unsafe.Add(a, uint32(awE)+uint32(_consts[107])))
	awH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fi = 0
	om = Fn5579(m, awF, awG, bg, awH, Fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = om
	if om == Fi {
		goto u
	}
	awI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, om)
	a = m.M
	Fj = m.G1
	awJ = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[1])))
	awK = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[107])))
	awL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	awM = m.Env.PyDict_SetItem(m, awJ, awK, awL)
	a = m.M
	if awM < 0 {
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
	awN = m.G1
	awO = *(*int32)(unsafe.Add(a, uint32(awN)+uint32(_consts[43])))
	eV = Fn5581(m, awO)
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
	amO = 0
	c = hs
	h = 93
	d = ht
	e = hu
	f = amO
	g = amO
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
	Fx = Fn5574(m, cW)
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
	awP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bh = Fn5575(m, 0, awP)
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
	awQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	FC = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[111])))
	FD = 0
	awR = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[51])))
	os = Fn5576(m, bh, awQ, FC, FC, FD, awR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = os
	if os == FD {
		goto I
	}
	awS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ot = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if awS == ot {
		ix = ot
		goto mo
	}
	awT = m.G1
	awU = m.Env.PyDict_SetItemString(m, os, awT+88111, ot)
	a = m.M
	if awU < 0 {
		goto I
	}
	awV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ix = awV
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
	awW = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[112])))
	awX = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[58])))
	awY = m.Env.PyDict_SetItem(m, ou, awW, awX)
	a = m.M
	if awY < 0 {
		goto I
	}
	ov = *(*int32)(unsafe.Add(a, uint32(b)+40))
	awZ = *(*int32)(unsafe.Add(a, uint32(ov)+4))
	aw0 = m.G9
	aw1 = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(aw1)+uint32(_consts[91])))
	FJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if awZ != aw0 {
		goto mp
	}
	aw2 = m.Env.PyDict_SetItem(m, ov, FI, FJ)
	a = m.M
	FK = aw2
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
	aw4 = m.G1
	aw5 = *(*int32)(unsafe.Add(a, uint32(aw4)+uint32(_consts[41])))
	eW = Fn5581(m, aw5)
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
	aw6 = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aw6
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
	aw7 = m.Env.PyObject_Vectorcall(m, eW, b+68, int32(-2147483648), cX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aw7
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
	amL = 0
	c = lf
	h = lg
	d = amL
	e = lh
	f = li
	g = amL
	i = lj
	goto a
I:
	amN = 0
	hs = amN
	ht = amN
	hu = bh
	hv = bF
	goto at
mp:
	aw3 = m.Env.PyObject_SetItem(m, ov, FI, FJ)
	a = m.M
	FK = aw3
	goto mq
ah:
	amM = 0
	s = amM
	t = hp
	u = amM
	v = hq
	w = hr
	goto c
ms:
	oy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aw8 = *(*int32)(unsafe.Add(a, uint32(oy)+4))
	aw9 = m.G9
	axa = m.G1
	FU = *(*int32)(unsafe.Add(a, uint32(axa)+uint32(_consts[112])))
	if aw8 != aw9 {
		goto mt
	}
	axb = m.Env.PyDict_SetItem(m, oy, FU, ox)
	a = m.M
	FV = axb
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
	axd = m.G1
	axe = *(*int32)(unsafe.Add(a, uint32(axd)+uint32(_consts[111])))
	axf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	axg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	oB = Fn5579(m, bh, axe, axf, axg, oA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oB
	if oB == oA {
		goto I
	}
	axh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oB)
	a = m.M
	FY = m.G1
	axi = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[1])))
	axj = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[111])))
	axk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	axl = m.Env.PyDict_SetItem(m, axi, axj, axk)
	a = m.M
	if axl < 0 {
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
	axm = m.G1
	axn = *(*int32)(unsafe.Add(a, uint32(axm)+uint32(_consts[43])))
	oF = Fn5581(m, axn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oF
	eX = 97
	if oF == F7 {
		amK = bF
		goto dj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oF
	bV = 1
	bi = m.Env.PyTuple_FromArray(m, b+64, bV)
	a = m.M
	if bi == 0 {
		amK = bV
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
	axo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gb = axo
mv:
	Gc = Fn5574(m, Gb)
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
	axp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	oJ = Fn5575(m, oI, axp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oJ
	if oJ == oI {
		goto au
	}
	Gf = m.G1
	axq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Gg = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[115])))
	Gh = 0
	axr = *(*int32)(unsafe.Add(a, uint32(Gf)+uint32(_consts[51])))
	oK = Fn5576(m, oJ, axq, Gg, Gg, Gh, axr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oK
	if oK == Gh {
		goto au
	}
	axs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if axs == bi {
		goto mw
	}
	axt = m.G1
	axu = m.Env.PyDict_SetItemString(m, oK, axt+88111, bi)
	a = m.M
	if axu < 0 {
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
	axv = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[116])))
	axw = *(*int32)(unsafe.Add(a, uint32(Gk)+uint32(_consts[58])))
	axx = m.Env.PyDict_SetItem(m, bW, axv, axw)
	a = m.M
	if axx < 0 {
		goto a1
	}
	Gl = m.G1
	axy = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[117])))
	axz = *(*int32)(unsafe.Add(a, uint32(Gl)+uint32(_consts[118])))
	axA = m.Env.PyDict_SetItem(m, bW, axy, axz)
	a = m.M
	if axA < 0 {
		goto a1
	}
	oL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	axB = *(*int32)(unsafe.Add(a, uint32(oL)+4))
	axC = m.G9
	axD = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(axD)+uint32(_consts[91])))
	if axB != axC {
		goto mx
	}
	axE = m.Env.PyDict_SetItem(m, oL, Gm, bW)
	a = m.M
	Gn = axE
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
	axG = *(*int32)(unsafe.Add(a, uint32(oM)+4))
	axH = m.G9
	axI = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(axI)+uint32(_consts[117])))
	if axG != axH {
		goto mz
	}
	axJ = m.G5
	axK = m.Env.PyDict_SetItem(m, oM, Gq, axJ)
	a = m.M
	Gr = axK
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
	axc = m.Env.PyObject_SetItem(m, oy, FU, ox)
	a = m.M
	FV = axc
	goto mu
dj:
	ho = 0
	c = ho
	h = eX
	d = ho
	e = ho
	f = ho
	g = ho
	i = amK
	goto a
au:
	amJ = 0
	s = amJ
	t = eX
	u = amJ
	v = bi
	w = bV
	goto c
a1:
	amI = 0
	s = amI
	t = eX
	u = amI
	v = bW
	w = bV
	goto c
mx:
	axF = m.Env.PyObject_SetItem(m, oL, Gm, bW)
	a = m.M
	Gn = axF
	goto my
mz:
	axL = m.G5
	axM = m.Env.PyObject_SetItem(m, oM, Gq, axL)
	a = m.M
	Gr = axM
	goto mA
mB:
	axN = m.G1
	axO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	axP = *(*int32)(unsafe.Add(a, uint32(axN)+uint32(_consts[115])))
	axQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	axR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Gt = 0
	cY = Fn5579(m, axO, axP, axQ, axR, Gt)
	a = m.M
	if cY == Gt {
		bA = eX
		bB = bV
		goto p
	}
	axS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	Gu = m.G1
	axT = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[1])))
	axU = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[115])))
	axV = m.Env.PyDict_SetItem(m, axT, axU, cY)
	a = m.M
	if !(0 <= axV) {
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
	axW = m.G1
	axX = *(*int32)(unsafe.Add(a, uint32(axW)+uint32(_consts[80])))
	oQ = Fn5581(m, axX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oQ
	if oQ == GE {
		amH = bV
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oQ
	bj = 1
	GF = m.Env.PyTuple_FromArray(m, b+64, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GF
	if GF == 0 {
		amH = bj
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
	axY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	GJ = axY
mC:
	GK = Fn5574(m, GJ)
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
	axZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oU = Fn5575(m, oT, axZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oU
	if oU == oT {
		goto a2
	}
	GN = m.G1
	ax0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	GO = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[119])))
	GP = 0
	ax1 = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[51])))
	C = Fn5576(m, oU, ax0, GO, GO, GP, ax1)
	a = m.M
	if C == GP {
		goto a2
	}
	ax2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	oV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ax2 == oV {
		iB = oV
		goto mD
	}
	ax3 = m.G1
	ax4 = m.Env.PyDict_SetItemString(m, C, ax3+88111, oV)
	a = m.M
	if ax4 < 0 {
		goto J
	}
	ax5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	iB = ax5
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
	ax6 = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[85])))
	ax7 = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[86])))
	ax8 = m.Env.PyDict_SetItem(m, oW, ax6, ax7)
	a = m.M
	if ax8 < 0 {
		goto J
	}
	GU = m.G1
	ax9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aya = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[120])))
	ayb = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[86])))
	ayc = m.Env.PyDict_SetItem(m, ax9, aya, ayb)
	a = m.M
	if ayc < 0 {
		goto J
	}
	GV = m.G1
	ayd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aye = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[121])))
	ayf = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[86])))
	ayg = m.Env.PyDict_SetItem(m, ayd, aye, ayf)
	a = m.M
	if ayg < 0 {
		goto J
	}
	GW = m.G1
	ayh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ayi = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[122])))
	ayj = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[123])))
	ayk = m.Env.PyDict_SetItem(m, ayh, ayi, ayj)
	a = m.M
	if ayk < 0 {
		goto J
	}
	GX = m.G1
	ayl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aym = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[124])))
	ayn = *(*int32)(unsafe.Add(a, uint32(GX)+uint32(_consts[123])))
	ayo = m.Env.PyDict_SetItem(m, ayl, aym, ayn)
	a = m.M
	if ayo < 0 {
		goto J
	}
	ayp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ayq = m.G9
	ayr = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(ayr)+uint32(_consts[91])))
	GZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ayp != ayq {
		goto mE
	}
	ays = m.Env.PyDict_SetItem(m, C, GY, GZ)
	a = m.M
	G2 = ays
mF:
	if G2 < 0 {
		goto a3
	}
	oX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	G4 = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < G4 {
		goto dw
	}
	Ha = G4 + -1
	*(*int32)(unsafe.Add(a, uint32(oX))) = Ha
	if Ha != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, oX)
	a = m.M
dw:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ayu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ayv = m.G9
	ayw = m.G1
	Hb = *(*int32)(unsafe.Add(a, uint32(ayw)+uint32(_consts[85])))
	if ayu != ayv {
		goto mG
	}
	ayx = m.G5
	ayy = m.Env.PyDict_SetItem(m, C, Hb, ayx)
	a = m.M
	Hc = ayy
mH:
	Hd = 0
	if Hd <= Hc {
		goto mI
	}
	n = 0
	o = 103
	p = Hd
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
	i = amH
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
	ayt = m.Env.PyObject_SetItem(m, C, GY, GZ)
	a = m.M
	G2 = ayt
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
	ayz = m.G5
	ayA = m.Env.PyObject_SetItem(m, C, Hb, ayz)
	a = m.M
	Hc = ayA
	goto mH
mI:
	ayB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ayC = m.G9
	ayD = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(ayD)+uint32(_consts[120])))
	if ayB != ayC {
		goto mJ
	}
	ayE = m.G5
	ayF = m.Env.PyDict_SetItem(m, C, He, ayE)
	a = m.M
	Hf = ayF
mK:
	Hg = 0
	if Hg <= Hf {
		goto mL
	}
	n = 0
	o = 104
	p = Hg
	q = C
	r = bj
	goto d
mJ:
	ayG = m.G5
	ayH = m.Env.PyObject_SetItem(m, C, He, ayG)
	a = m.M
	Hf = ayH
	goto mK
mL:
	ayI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ayJ = m.G9
	ayK = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(ayK)+uint32(_consts[121])))
	if ayI != ayJ {
		goto mM
	}
	ayL = m.G5
	ayM = m.Env.PyDict_SetItem(m, C, Hh, ayL)
	a = m.M
	Hi = ayM
mN:
	Hj = 0
	if Hj <= Hi {
		goto mO
	}
	n = 0
	o = 105
	p = Hj
	q = C
	r = bj
	goto d
mM:
	ayN = m.G5
	ayO = m.Env.PyObject_SetItem(m, C, Hh, ayN)
	a = m.M
	Hi = ayO
	goto mN
mO:
	ayP = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ayQ = m.G9
	ayR = m.G1
	Hk = *(*int32)(unsafe.Add(a, uint32(ayR)+uint32(_consts[122])))
	if ayP != ayQ {
		goto mP
	}
	ayS = m.G5
	ayT = m.Env.PyDict_SetItem(m, C, Hk, ayS)
	a = m.M
	Hl = ayT
mQ:
	Hm = 0
	if Hm <= Hl {
		goto mR
	}
	n = 0
	o = 106
	p = Hm
	q = C
	r = bj
	goto d
mP:
	ayU = m.G5
	ayV = m.Env.PyObject_SetItem(m, C, Hk, ayU)
	a = m.M
	Hl = ayV
	goto mQ
mR:
	ayW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ayX = m.G9
	ayY = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(ayY)+uint32(_consts[124])))
	if ayW != ayX {
		goto mS
	}
	ayZ = m.G5
	ay0 = m.Env.PyDict_SetItem(m, C, Hn, ayZ)
	a = m.M
	Ho = ay0
mT:
	Hp = 0
	if Hp <= Ho {
		goto mU
	}
	n = 0
	o = 107
	p = Hp
	q = C
	r = bj
	goto d
mS:
	ay1 = m.G5
	ay2 = m.Env.PyObject_SetItem(m, C, Hn, ay1)
	a = m.M
	Ho = ay2
	goto mT
mU:
	ay3 = m.G1
	ay4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ay5 = *(*int32)(unsafe.Add(a, uint32(ay3)+uint32(_consts[119])))
	ay6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Hq = 0
	oY = Fn5579(m, ay4, ay5, ay6, C, Hq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oY
	if oY == Hq {
		goto a3
	}
	ay7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oY)
	a = m.M
	Hr = m.G1
	ay8 = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[1])))
	ay9 = *(*int32)(unsafe.Add(a, uint32(Hr)+uint32(_consts[119])))
	aza = *(*int32)(unsafe.Add(a, uint32(b)+52))
	azb = m.Env.PyDict_SetItem(m, ay8, ay9, aza)
	a = m.M
	if azb < 0 {
		goto a3
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Hs = *(*int32)(unsafe.Add(a, uint32(oZ)))
	if 1073741823 < Hs {
		goto dx
	}
	Ht = Hs + -1
	*(*int32)(unsafe.Add(a, uint32(oZ))) = Ht
	if Ht != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, oZ)
	a = m.M
dx:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Hu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Hu {
		goto dy
	}
	Hv = Hu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = Hv
	if Hv != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
dy:
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Hw = *(*int32)(unsafe.Add(a, uint32(o0)))
	if 1073741823 < Hw {
		goto dz
	}
	Hx = Hw + -1
	*(*int32)(unsafe.Add(a, uint32(o0))) = Hx
	if Hx != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, o0)
	a = m.M
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Hy = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < Hy {
		goto dA
	}
	Hz = Hy + -1
	*(*int32)(unsafe.Add(a, uint32(o1))) = Hz
	if Hz != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, o1)
	a = m.M
dA:
	HA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = HA
	azc = m.G1
	azd = *(*int32)(unsafe.Add(a, uint32(azc)+uint32(_consts[80])))
	o2 = Fn5581(m, azd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o2
	if o2 == HA {
		amG = bj
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o2
	bX = 1
	HB = m.Env.PyTuple_FromArray(m, b+64, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = HB
	if HB == 0 {
		amG = bX
		goto dB
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HC = *(*int32)(unsafe.Add(a, uint32(o3)))
	if 1073741823 < HC {
		goto dC
	}
	HD = HC + -1
	*(*int32)(unsafe.Add(a, uint32(o3))) = HD
	if HD != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, o3)
	a = m.M
dC:
	iC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iC
	HE = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < HE {
		HF = iC
		goto mV
	}
	*(*int32)(unsafe.Add(a, uint32(iC))) = HE + 1
	aze = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HF = aze
mV:
	bG = Fn5574(m, HF)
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
	i = amG
	goto a
mW:
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	HG = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < HG {
		goto dD
	}
	HH = HG + -1
	*(*int32)(unsafe.Add(a, uint32(o4))) = HH
	if HH != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, o4)
	a = m.M
dD:
	o5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o5
	o6 = Fn5575(m, o5, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o6
	if o6 == o5 {
		goto y
	}
	HI = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[125])))
	HK = 0
	azf = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[51])))
	o7 = Fn5576(m, o6, bG, HJ, HJ, HK, azf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o7
	if o7 == HK {
		goto y
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bG == o8 {
		iD = o8
		goto mX
	}
	azg = m.G1
	azh = m.Env.PyDict_SetItemString(m, o7, azg+88111, o8)
	a = m.M
	if azh < 0 {
		goto y
	}
	azi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	iD = azi
mX:
	HL = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < HL {
		goto dE
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = HM
	if HM != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
dE:
	HN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = HN
	o9 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o9
	if o9 == HN {
		goto y
	}
	HO = m.G1
	azj = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[97])))
	azk = *(*int32)(unsafe.Add(a, uint32(HO)+uint32(_consts[86])))
	azl = m.Env.PyDict_SetItem(m, o9, azj, azk)
	a = m.M
	if azl < 0 {
		goto y
	}
	HP = m.G1
	azm = *(*int32)(unsafe.Add(a, uint32(b)+40))
	azn = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[87])))
	azo = *(*int32)(unsafe.Add(a, uint32(HP)+uint32(_consts[40])))
	azp = m.Env.PyDict_SetItem(m, azm, azn, azo)
	a = m.M
	if azp < 0 {
		goto y
	}
	pa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	azq = *(*int32)(unsafe.Add(a, uint32(pa)+4))
	azr = m.G9
	azs = m.G1
	HQ = *(*int32)(unsafe.Add(a, uint32(azs)+uint32(_consts[91])))
	HR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if azq != azr {
		goto mY
	}
	azt = m.Env.PyDict_SetItem(m, pa, HQ, HR)
	a = m.M
	HS = azt
mZ:
	if HS < 0 {
		goto y
	}
	pb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	HT = *(*int32)(unsafe.Add(a, uint32(pb)))
	if 1073741823 < HT {
		goto dF
	}
	HU = HT + -1
	*(*int32)(unsafe.Add(a, uint32(pb))) = HU
	if HU != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, pb)
	a = m.M
dF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	pc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	azv = *(*int32)(unsafe.Add(a, uint32(pc)+4))
	azw = m.G9
	azx = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(azx)+uint32(_consts[97])))
	if azv != azw {
		goto m0
	}
	azy = m.G5
	azz = m.Env.PyDict_SetItem(m, pc, HV, azy)
	a = m.M
	HW = azz
m1:
	HX = 0
	if HX <= HW {
		goto m2
	}
	n = 0
	o = 111
	p = HX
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
	azu = m.Env.PyObject_SetItem(m, pa, HQ, HR)
	a = m.M
	HS = azu
	goto mZ
m0:
	azA = m.G5
	azB = m.Env.PyObject_SetItem(m, pc, HV, azA)
	a = m.M
	HW = azB
	goto m1
m2:
	azC = m.G1
	azD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	azE = *(*int32)(unsafe.Add(a, uint32(azC)+uint32(_consts[125])))
	azF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	HY = 0
	pd = Fn5579(m, azD, azE, bG, azF, HY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pd
	if pd == HY {
		goto y
	}
	azG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pd)
	a = m.M
	HZ = m.G1
	azH = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[1])))
	azI = *(*int32)(unsafe.Add(a, uint32(HZ)+uint32(_consts[125])))
	azJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	azK = m.Env.PyDict_SetItem(m, azH, azI, azJ)
	a = m.M
	if azK < 0 {
		goto y
	}
	pe = *(*int32)(unsafe.Add(a, uint32(b)+40))
	H0 = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < H0 {
		goto dG
	}
	H1 = H0 + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = H1
	if H1 != 0 {
		goto dG
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
dG:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	pf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	H2 = *(*int32)(unsafe.Add(a, uint32(pf)))
	if 1073741823 < H2 {
		goto dH
	}
	H3 = H2 + -1
	*(*int32)(unsafe.Add(a, uint32(pf))) = H3
	if H3 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, pf)
	a = m.M
dH:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	pg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H4 = *(*int32)(unsafe.Add(a, uint32(pg)))
	if 1073741823 < H4 {
		goto dI
	}
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(pg))) = H5
	if H5 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, pg)
	a = m.M
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	H6 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < H6 {
		goto dJ
	}
	H7 = H6 + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = H7
	if H7 != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
dJ:
	azL = m.G1
	azM = *(*int32)(unsafe.Add(a, uint32(azL)+uint32(_consts[31])))
	eY = Fn5581(m, azM)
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
	azN = m.G1
	azO = *(*int32)(unsafe.Add(a, uint32(azN)+uint32(_consts[126])))
	H8 = Fn5582(m, eY, azO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H8
	if H8 == 0 {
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
	H9 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < H9 {
		goto dK
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = Ia
	if Ia != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
dK:
	Ib = m.G1
	azP = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[1])))
	azQ = *(*int32)(unsafe.Add(a, uint32(Ib)+uint32(_consts[127])))
	azR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	azS = m.Env.PyDict_SetItem(m, azP, azQ, azR)
	a = m.M
	if !(0 <= azS) {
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
	Ic = *(*int32)(unsafe.Add(a, uint32(ph)))
	if 1073741823 < Ic {
		goto dL
	}
	Id = Ic + -1
	*(*int32)(unsafe.Add(a, uint32(ph))) = Id
	if Id != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, ph)
	a = m.M
dL:
	Ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ie
	azT = m.G1
	azU = *(*int32)(unsafe.Add(a, uint32(azT)+uint32(_consts[80])))
	pi = Fn5581(m, azU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pi
	if pi == Ie {
		amF = bX
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pi
	j = 1
	bk = m.Env.PyTuple_FromArray(m, b+64, j)
	a = m.M
	if bk == 0 {
		amF = j
		goto dM
	}
	pj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	If = *(*int32)(unsafe.Add(a, uint32(pj)))
	if 1073741823 < If {
		goto dN
	}
	Ig = If + -1
	*(*int32)(unsafe.Add(a, uint32(pj))) = Ig
	if Ig != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, pj)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bk
	Ih = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Ih {
		Ii = bk
		goto m3
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = Ih + 1
	azV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ii = azV
m3:
	Ij = Fn5574(m, Ii)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Ij
	if Ij == 0 {
		goto av
	}
	pk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ik = *(*int32)(unsafe.Add(a, uint32(pk)))
	if 1073741823 < Ik {
		goto dO
	}
	Il = Ik + -1
	*(*int32)(unsafe.Add(a, uint32(pk))) = Il
	if Il != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, pk)
	a = m.M
dO:
	pl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pl
	azW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	pm = Fn5575(m, pl, azW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pm
	if pm == pl {
		goto av
	}
	Im = m.G1
	azX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	In = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[128])))
	Io = 0
	azY = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[51])))
	pn = Fn5576(m, pm, azX, In, In, Io, azY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = pn
	if pn == Io {
		goto av
	}
	azZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if azZ == bk {
		goto m4
	}
	az0 = m.G1
	az1 = m.Env.PyDict_SetItemString(m, pn, az0+88111, bk)
	a = m.M
	if az1 < 0 {
		goto av
	}
m4:
	Ip = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Ip {
		goto dP
	}
	Iq = Ip + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Iq
	if Iq != 0 {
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
	i = amF
	goto a
aw:
	amE = 0
	c = k9
	h = 121
	d = la
	e = lb
	f = amE
	g = amE
	i = j
	goto a
av:
	amD = 0
	k9 = amD
	la = amD
	lb = bk
	goto aw
m5:
	Ir = m.G1
	az2 = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[129])))
	az3 = *(*int32)(unsafe.Add(a, uint32(Ir)+uint32(_consts[86])))
	az4 = m.Env.PyDict_SetItem(m, k, az2, az3)
	a = m.M
	if az4 < 0 {
		goto b
	}
	Is = m.G1
	az5 = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[130])))
	az6 = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[86])))
	az7 = m.Env.PyDict_SetItem(m, k, az5, az6)
	a = m.M
	if az7 < 0 {
		goto b
	}
	It = m.G1
	az8 = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[131])))
	az9 = *(*int32)(unsafe.Add(a, uint32(It)+uint32(_consts[86])))
	aAa = m.Env.PyDict_SetItem(m, k, az8, az9)
	a = m.M
	if aAa < 0 {
		goto b
	}
	Iu = m.G1
	aAb = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[132])))
	aAc = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[86])))
	aAd = m.Env.PyDict_SetItem(m, k, aAb, aAc)
	a = m.M
	if aAd < 0 {
		goto b
	}
	Iv = m.G1
	aAe = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[133])))
	aAf = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[86])))
	aAg = m.Env.PyDict_SetItem(m, k, aAe, aAf)
	a = m.M
	if aAg < 0 {
		goto b
	}
	Iw = m.G1
	aAh = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[112])))
	aAi = *(*int32)(unsafe.Add(a, uint32(Iw)+uint32(_consts[86])))
	aAj = m.Env.PyDict_SetItem(m, k, aAh, aAi)
	a = m.M
	if aAj < 0 {
		goto b
	}
	Ix = m.G1
	aAk = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[134])))
	aAl = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[86])))
	aAm = m.Env.PyDict_SetItem(m, k, aAk, aAl)
	a = m.M
	if aAm < 0 {
		goto b
	}
	Iy = m.G1
	aAn = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[135])))
	aAo = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[136])))
	aAp = m.Env.PyDict_SetItem(m, k, aAn, aAo)
	a = m.M
	if aAp < 0 {
		goto b
	}
	Iz = m.G1
	aAq = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[137])))
	aAr = *(*int32)(unsafe.Add(a, uint32(Iz)+uint32(_consts[86])))
	aAs = m.Env.PyDict_SetItem(m, k, aAq, aAr)
	a = m.M
	if aAs < 0 {
		goto b
	}
	IA = m.G1
	aAt = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[138])))
	aAu = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[139])))
	aAv = m.Env.PyDict_SetItem(m, k, aAt, aAu)
	a = m.M
	if aAv < 0 {
		goto b
	}
	IB = m.G1
	aAw = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[140])))
	aAx = *(*int32)(unsafe.Add(a, uint32(IB)+uint32(_consts[139])))
	aAy = m.Env.PyDict_SetItem(m, k, aAw, aAx)
	a = m.M
	if aAy < 0 {
		goto b
	}
	IC = m.G1
	aAz = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[141])))
	aAA = *(*int32)(unsafe.Add(a, uint32(IC)+uint32(_consts[139])))
	aAB = m.Env.PyDict_SetItem(m, k, aAz, aAA)
	a = m.M
	if aAB < 0 {
		goto b
	}
	ID = m.G1
	aAC = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[142])))
	aAD = *(*int32)(unsafe.Add(a, uint32(ID)+uint32(_consts[143])))
	aAE = m.Env.PyDict_SetItem(m, k, aAC, aAD)
	a = m.M
	if aAE < 0 {
		goto b
	}
	IE = m.G1
	aAF = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[144])))
	aAG = *(*int32)(unsafe.Add(a, uint32(IE)+uint32(_consts[143])))
	aAH = m.Env.PyDict_SetItem(m, k, aAF, aAG)
	a = m.M
	if aAH < 0 {
		goto b
	}
	IF = m.G1
	aAI = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[145])))
	aAJ = *(*int32)(unsafe.Add(a, uint32(IF)+uint32(_consts[143])))
	aAK = m.Env.PyDict_SetItem(m, k, aAI, aAJ)
	a = m.M
	if aAK < 0 {
		goto b
	}
	IG = m.G1
	aAL = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[146])))
	aAM = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[143])))
	aAN = m.Env.PyDict_SetItem(m, k, aAL, aAM)
	a = m.M
	if aAN < 0 {
		goto b
	}
	IH = m.G1
	aAO = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[147])))
	aAP = *(*int32)(unsafe.Add(a, uint32(IH)+uint32(_consts[136])))
	aAQ = m.Env.PyDict_SetItem(m, k, aAO, aAP)
	a = m.M
	if aAQ < 0 {
		goto b
	}
	II = m.G1
	aAR = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[148])))
	aAS = *(*int32)(unsafe.Add(a, uint32(II)+uint32(_consts[139])))
	aAT = m.Env.PyDict_SetItem(m, k, aAR, aAS)
	a = m.M
	if aAT < 0 {
		goto b
	}
	IJ = m.G1
	aAU = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[149])))
	aAV = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[143])))
	aAW = m.Env.PyDict_SetItem(m, k, aAU, aAV)
	a = m.M
	if aAW < 0 {
		goto b
	}
	IK = m.G1
	aAX = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[150])))
	aAY = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[143])))
	aAZ = m.Env.PyDict_SetItem(m, k, aAX, aAY)
	a = m.M
	if aAZ < 0 {
		goto b
	}
	IL = m.G1
	aA0 = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[151])))
	aA1 = *(*int32)(unsafe.Add(a, uint32(IL)+uint32(_consts[136])))
	aA2 = m.Env.PyDict_SetItem(m, k, aA0, aA1)
	a = m.M
	if aA2 < 0 {
		goto b
	}
	IM = m.G1
	aA3 = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[152])))
	aA4 = *(*int32)(unsafe.Add(a, uint32(IM)+uint32(_consts[136])))
	aA5 = m.Env.PyDict_SetItem(m, k, aA3, aA4)
	a = m.M
	if aA5 < 0 {
		goto b
	}
	IN = m.G1
	aA6 = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[153])))
	aA7 = *(*int32)(unsafe.Add(a, uint32(IN)+uint32(_consts[143])))
	aA8 = m.Env.PyDict_SetItem(m, k, aA6, aA7)
	a = m.M
	if aA8 < 0 {
		goto b
	}
	IO = m.G1
	aA9 = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[154])))
	aBa = *(*int32)(unsafe.Add(a, uint32(IO)+uint32(_consts[143])))
	aBb = m.Env.PyDict_SetItem(m, k, aA9, aBa)
	a = m.M
	if aBb < 0 {
		goto b
	}
	IP = m.G1
	aBc = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[155])))
	aBd = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[143])))
	aBe = m.Env.PyDict_SetItem(m, k, aBc, aBd)
	a = m.M
	if aBe < 0 {
		goto b
	}
	IQ = m.G1
	aBf = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[156])))
	aBg = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[143])))
	aBh = m.Env.PyDict_SetItem(m, k, aBf, aBg)
	a = m.M
	if aBh < 0 {
		goto b
	}
	IR = m.G1
	aBi = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[157])))
	aBj = *(*int32)(unsafe.Add(a, uint32(IR)+uint32(_consts[158])))
	aBk = m.Env.PyDict_SetItem(m, k, aBi, aBj)
	a = m.M
	if aBk < 0 {
		goto b
	}
	IS = m.G1
	aBl = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[29])))
	aBm = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[159])))
	aBn = m.Env.PyDict_SetItem(m, k, aBl, aBm)
	a = m.M
	if aBn < 0 {
		goto b
	}
	IT = m.G1
	aBo = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[160])))
	aBp = *(*int32)(unsafe.Add(a, uint32(IT)+uint32(_consts[161])))
	aBq = m.Env.PyDict_SetItem(m, k, aBo, aBp)
	a = m.M
	if aBq < 0 {
		goto b
	}
	IU = m.G1
	aBr = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[162])))
	aBs = *(*int32)(unsafe.Add(a, uint32(IU)+uint32(_consts[163])))
	aBt = m.Env.PyDict_SetItem(m, k, aBr, aBs)
	a = m.M
	if aBt < 0 {
		goto b
	}
	IV = m.G1
	aBu = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[164])))
	aBv = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[163])))
	aBw = m.Env.PyDict_SetItem(m, k, aBu, aBv)
	a = m.M
	if aBw < 0 {
		goto b
	}
	IW = m.G1
	aBx = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[165])))
	aBy = *(*int32)(unsafe.Add(a, uint32(IW)+uint32(_consts[163])))
	aBz = m.Env.PyDict_SetItem(m, k, aBx, aBy)
	a = m.M
	if aBz < 0 {
		goto b
	}
	IX = m.G1
	aBA = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[166])))
	aBB = *(*int32)(unsafe.Add(a, uint32(IX)+uint32(_consts[163])))
	aBC = m.Env.PyDict_SetItem(m, k, aBA, aBB)
	a = m.M
	if aBC < 0 {
		goto b
	}
	IY = m.G1
	aBD = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[167])))
	aBE = *(*int32)(unsafe.Add(a, uint32(IY)+uint32(_consts[163])))
	aBF = m.Env.PyDict_SetItem(m, k, aBD, aBE)
	a = m.M
	if aBF < 0 {
		goto b
	}
	IZ = m.G1
	aBG = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[168])))
	aBH = *(*int32)(unsafe.Add(a, uint32(IZ)+uint32(_consts[169])))
	aBI = m.Env.PyDict_SetItem(m, k, aBG, aBH)
	a = m.M
	if aBI < 0 {
		goto b
	}
	I0 = m.G1
	aBJ = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[170])))
	aBK = *(*int32)(unsafe.Add(a, uint32(I0)+uint32(_consts[169])))
	aBL = m.Env.PyDict_SetItem(m, k, aBJ, aBK)
	a = m.M
	if aBL < 0 {
		goto b
	}
	I1 = m.G1
	aBM = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[171])))
	aBN = *(*int32)(unsafe.Add(a, uint32(I1)+uint32(_consts[86])))
	aBO = m.Env.PyDict_SetItem(m, k, aBM, aBN)
	a = m.M
	if aBO < 0 {
		goto b
	}
	I2 = m.G1
	aBP = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[172])))
	aBQ = *(*int32)(unsafe.Add(a, uint32(I2)+uint32(_consts[169])))
	aBR = m.Env.PyDict_SetItem(m, k, aBP, aBQ)
	a = m.M
	if aBR < 0 {
		goto b
	}
	I3 = m.G1
	aBS = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[173])))
	aBT = *(*int32)(unsafe.Add(a, uint32(I3)+uint32(_consts[169])))
	aBU = m.Env.PyDict_SetItem(m, k, aBS, aBT)
	a = m.M
	if aBU < 0 {
		goto b
	}
	I4 = m.G1
	aBV = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[174])))
	aBW = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[123])))
	aBX = m.Env.PyDict_SetItem(m, k, aBV, aBW)
	a = m.M
	if aBX < 0 {
		goto b
	}
	I5 = m.G1
	aBY = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[175])))
	aBZ = *(*int32)(unsafe.Add(a, uint32(I5)+uint32(_consts[169])))
	aB0 = m.Env.PyDict_SetItem(m, k, aBY, aBZ)
	a = m.M
	if aB0 < 0 {
		goto b
	}
	I6 = m.G1
	aB1 = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[176])))
	aB2 = *(*int32)(unsafe.Add(a, uint32(I6)+uint32(_consts[169])))
	aB3 = m.Env.PyDict_SetItem(m, k, aB1, aB2)
	a = m.M
	if aB3 < 0 {
		goto b
	}
	I7 = m.G1
	aB4 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[177])))
	aB5 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[169])))
	aB6 = m.Env.PyDict_SetItem(m, k, aB4, aB5)
	a = m.M
	if aB6 < 0 {
		goto b
	}
	I8 = m.G1
	aB7 = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[178])))
	aB8 = *(*int32)(unsafe.Add(a, uint32(I8)+uint32(_consts[169])))
	aB9 = m.Env.PyDict_SetItem(m, k, aB7, aB8)
	a = m.M
	if aB9 < 0 {
		goto b
	}
	I9 = m.G1
	aCa = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[179])))
	aCb = *(*int32)(unsafe.Add(a, uint32(I9)+uint32(_consts[180])))
	aCc = m.Env.PyDict_SetItem(m, k, aCa, aCb)
	a = m.M
	if aCc < 0 {
		goto b
	}
	Ja = m.G1
	aCd = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[181])))
	aCe = *(*int32)(unsafe.Add(a, uint32(Ja)+uint32(_consts[182])))
	aCf = m.Env.PyDict_SetItem(m, k, aCd, aCe)
	a = m.M
	if aCf < 0 {
		goto b
	}
	Jb = m.G1
	aCg = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[183])))
	aCh = *(*int32)(unsafe.Add(a, uint32(Jb)+uint32(_consts[86])))
	aCi = m.Env.PyDict_SetItem(m, k, aCg, aCh)
	a = m.M
	if aCi < 0 {
		goto b
	}
	Jc = m.G1
	aCj = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[184])))
	aCk = *(*int32)(unsafe.Add(a, uint32(Jc)+uint32(_consts[86])))
	aCl = m.Env.PyDict_SetItem(m, k, aCj, aCk)
	a = m.M
	if aCl < 0 {
		goto b
	}
	Jd = m.G1
	aCm = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[185])))
	aCn = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[86])))
	aCo = m.Env.PyDict_SetItem(m, k, aCm, aCn)
	a = m.M
	if aCo < 0 {
		goto b
	}
	Je = m.G1
	aCp = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[186])))
	aCq = *(*int32)(unsafe.Add(a, uint32(Je)+uint32(_consts[143])))
	aCr = m.Env.PyDict_SetItem(m, k, aCp, aCq)
	a = m.M
	if aCr < 0 {
		goto b
	}
	Jf = m.G1
	aCs = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[95])))
	aCt = *(*int32)(unsafe.Add(a, uint32(Jf)+uint32(_consts[86])))
	aCu = m.Env.PyDict_SetItem(m, k, aCs, aCt)
	a = m.M
	if aCu < 0 {
		goto b
	}
	Jg = m.G1
	aCv = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[97])))
	aCw = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[86])))
	aCx = m.Env.PyDict_SetItem(m, k, aCv, aCw)
	a = m.M
	if aCx < 0 {
		goto b
	}
	Jh = m.G1
	aCy = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[106])))
	aCz = *(*int32)(unsafe.Add(a, uint32(Jh)+uint32(_consts[161])))
	aCA = m.Env.PyDict_SetItem(m, k, aCy, aCz)
	a = m.M
	if aCA < 0 {
		goto b
	}
	Ji = m.G1
	aCB = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[47])))
	aCC = *(*int32)(unsafe.Add(a, uint32(Ji)+uint32(_consts[123])))
	aCD = m.Env.PyDict_SetItem(m, k, aCB, aCC)
	a = m.M
	if aCD < 0 {
		goto b
	}
	Jj = m.G1
	aCE = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[187])))
	aCF = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[123])))
	aCG = m.Env.PyDict_SetItem(m, k, aCE, aCF)
	a = m.M
	if aCG < 0 {
		goto b
	}
	Jk = m.G1
	aCH = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[188])))
	aCI = *(*int32)(unsafe.Add(a, uint32(Jk)+uint32(_consts[123])))
	aCJ = m.Env.PyDict_SetItem(m, k, aCH, aCI)
	a = m.M
	if aCJ < 0 {
		goto b
	}
	Jl = m.G1
	aCK = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[189])))
	aCL = *(*int32)(unsafe.Add(a, uint32(Jl)+uint32(_consts[159])))
	aCM = m.Env.PyDict_SetItem(m, k, aCK, aCL)
	a = m.M
	if aCM < 0 {
		goto b
	}
	Jm = m.G1
	aCN = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[190])))
	aCO = *(*int32)(unsafe.Add(a, uint32(Jm)+uint32(_consts[191])))
	aCP = m.Env.PyDict_SetItem(m, k, aCN, aCO)
	a = m.M
	if aCP < 0 {
		goto b
	}
	Jn = m.G1
	aCQ = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[192])))
	aCR = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[193])))
	aCS = m.Env.PyDict_SetItem(m, k, aCQ, aCR)
	a = m.M
	if aCS < 0 {
		goto b
	}
	Jo = m.G1
	aCT = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[194])))
	aCU = *(*int32)(unsafe.Add(a, uint32(Jo)+uint32(_consts[195])))
	aCV = m.Env.PyDict_SetItem(m, k, aCT, aCU)
	a = m.M
	if aCV < 0 {
		goto b
	}
	Jp = m.G1
	aCW = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[196])))
	aCX = *(*int32)(unsafe.Add(a, uint32(Jp)+uint32(_consts[197])))
	aCY = m.Env.PyDict_SetItem(m, k, aCW, aCX)
	a = m.M
	if aCY < 0 {
		goto b
	}
	po = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aCZ = *(*int32)(unsafe.Add(a, uint32(po)+4))
	aC0 = m.G9
	aC1 = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(aC1)+uint32(_consts[91])))
	if aCZ != aC0 {
		goto m6
	}
	aC2 = m.Env.PyDict_SetItem(m, po, Jq, k)
	a = m.M
	Jr = aC2
m7:
	if Jr < 0 {
		goto b
	}
	Js = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Js {
		goto dQ
	}
	Jt = Js + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Jt
	if Jt != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
dQ:
	iF = 124
	aC4 = m.G1
	aC5 = *(*int32)(unsafe.Add(a, uint32(aC4)+uint32(_consts[41])))
	eZ = Fn5581(m, aC5)
	a = m.M
	if eZ == 0 {
		bc = iF
		bd = j
		goto m
	}
	aC6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aC6
	pp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pp
	Ju = m.G1
	aC7 = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC7
	cZ = *(*int32)(unsafe.Add(a, uint32(Ju)+uint32(_consts[199])))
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
	amC = 0
	k9 = amC
	la = amC
	lb = k
	goto aw
m6:
	aC3 = m.Env.PyObject_SetItem(m, po, Jq, k)
	a = m.M
	Jr = aC3
	goto m7
m8:
	Jv = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < Jv {
		goto m9
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = Jv + 1
m9:
	c0 = m.Env.PyObject_Vectorcall(m, eZ, b+68, int32(-2147483648), cZ)
	a = m.M
	Jw = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < Jw {
		goto dR
	}
	Jx = Jw + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = Jx
	if Jx != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
dR:
	Jy = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < Jy {
		goto dS
	}
	Jz = Jy + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = Jz
	if Jz != 0 {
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
	aC8 = *(*int32)(unsafe.Add(a, uint32(pq)+4))
	aC9 = m.G9
	aDa = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(aDa)+uint32(_consts[129])))
	if aC8 != aC9 {
		goto na
	}
	aDb = m.Env.PyDict_SetItem(m, pq, JA, c0)
	a = m.M
	JB = aDb
nb:
	if 0 <= JB {
		goto nc
	}
	JC = 0
	s = JC
	t = iF
	u = JC
	v = c0
	w = j
	goto c
na:
	aDc = m.Env.PyObject_SetItem(m, pq, JA, c0)
	a = m.M
	JB = aDc
	goto nb
nc:
	JD = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < JD {
		goto dT
	}
	JE = JD + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = JE
	if JE != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
dT:
	iG = 125
	aDd = m.G1
	aDe = *(*int32)(unsafe.Add(a, uint32(aDd)+uint32(_consts[41])))
	e0 = Fn5581(m, aDe)
	a = m.M
	if e0 == 0 {
		bc = iG
		bd = j
		goto m
	}
	aDf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aDf
	pr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pr
	JF = m.G1
	aDg = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aDg
	c1 = *(*int32)(unsafe.Add(a, uint32(JF)+uint32(_consts[199])))
	if c1 == 0 {
		n = pr
		o = iG
		p = e0
		q = 0
		r = j
		goto d
	}
	JG = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < JG {
		goto nd
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = JG + 1
nd:
	c2 = m.Env.PyObject_Vectorcall(m, e0, b+68, int32(-2147483648), c1)
	a = m.M
	JH = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < JH {
		goto dU
	}
	JI = JH + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = JI
	if JI != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
dU:
	JJ = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < JJ {
		goto dV
	}
	JK = JJ + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = JK
	if JK != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
dV:
	if c2 == 0 {
		JL = 0
		n = pr
		o = iG
		p = JL
		q = JL
		r = j
		goto d
	}
	ps = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aDh = *(*int32)(unsafe.Add(a, uint32(ps)+4))
	aDi = m.G9
	aDj = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(aDj)+uint32(_consts[130])))
	if aDh != aDi {
		goto ne
	}
	aDk = m.Env.PyDict_SetItem(m, ps, JM, c2)
	a = m.M
	JN = aDk
nf:
	if 0 <= JN {
		goto ng
	}
	JO = 0
	s = JO
	t = iG
	u = JO
	v = c2
	w = j
	goto c
ne:
	aDl = m.Env.PyObject_SetItem(m, ps, JM, c2)
	a = m.M
	JN = aDl
	goto nf
ng:
	JP = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < JP {
		goto dW
	}
	JQ = JP + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = JQ
	if JQ != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
dW:
	iH = 126
	aDm = m.G1
	aDn = *(*int32)(unsafe.Add(a, uint32(aDm)+uint32(_consts[41])))
	e1 = Fn5581(m, aDn)
	a = m.M
	if e1 == 0 {
		bc = iH
		bd = j
		goto m
	}
	aDo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aDo
	iI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iI
	JR = m.G1
	aDp = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aDp
	c3 = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[199])))
	if c3 == iI {
		cH = iI
		cI = iH
		cJ = e1
		goto F
	}
	JS = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < JS {
		goto nh
	}
	*(*int32)(unsafe.Add(a, uint32(c3))) = JS + 1
nh:
	c4 = m.Env.PyObject_Vectorcall(m, e1, b+68, int32(-2147483648), c3)
	a = m.M
	JT = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < JT {
		goto dX
	}
	JU = JT + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = JU
	if JU != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
dX:
	JV = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < JV {
		goto dY
	}
	JW = JV + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = JW
	if JW != 0 {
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
	aDq = *(*int32)(unsafe.Add(a, uint32(pt)+4))
	aDr = m.G9
	aDs = m.G1
	JX = *(*int32)(unsafe.Add(a, uint32(aDs)+uint32(_consts[131])))
	if aDq != aDr {
		goto ni
	}
	aDt = m.Env.PyDict_SetItem(m, pt, JX, c4)
	a = m.M
	JY = aDt
nj:
	if 0 <= JY {
		goto nk
	}
	JZ = 0
	s = JZ
	t = iH
	u = JZ
	v = c4
	w = j
	goto c
ai:
	amB = 0
	c = hf
	h = hg
	d = hh
	e = amB
	f = hi
	g = amB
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
	aDu = m.Env.PyObject_SetItem(m, pt, JX, c4)
	a = m.M
	JY = aDu
	goto nj
nk:
	J0 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < J0 {
		goto dZ
	}
	J1 = J0 + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = J1
	if J1 != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
dZ:
	iJ = 127
	aDv = m.G1
	aDw = *(*int32)(unsafe.Add(a, uint32(aDv)+uint32(_consts[41])))
	e2 = Fn5581(m, aDw)
	a = m.M
	if e2 == 0 {
		bc = iJ
		bd = j
		goto m
	}
	aDx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aDx
	pu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pu
	J2 = m.G1
	aDy = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aDy
	c5 = *(*int32)(unsafe.Add(a, uint32(J2)+uint32(_consts[199])))
	if c5 == 0 {
		n = e2
		o = iJ
		p = pu
		q = 0
		r = j
		goto d
	}
	J3 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < J3 {
		goto nl
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = J3 + 1
nl:
	c6 = m.Env.PyObject_Vectorcall(m, e2, b+68, int32(-2147483648), c5)
	a = m.M
	J4 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < J4 {
		goto d0
	}
	J5 = J4 + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = J5
	if J5 != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
d0:
	J6 = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < J6 {
		goto d1
	}
	J7 = J6 + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = J7
	if J7 != 0 {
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
	aDz = *(*int32)(unsafe.Add(a, uint32(pv)+4))
	aDA = m.G9
	aDB = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(aDB)+uint32(_consts[132])))
	if aDz != aDA {
		goto nm
	}
	aDC = m.Env.PyDict_SetItem(m, pv, J8, c6)
	a = m.M
	J9 = aDC
nn:
	if 0 <= J9 {
		goto no
	}
	Ka = 0
	s = Ka
	t = iJ
	u = Ka
	v = c6
	w = j
	goto c
nm:
	aDD = m.Env.PyObject_SetItem(m, pv, J8, c6)
	a = m.M
	J9 = aDD
	goto nn
no:
	Kb = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < Kb {
		goto d2
	}
	Kc = Kb + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = Kc
	if Kc != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
d2:
	iK = 128
	aDE = m.G1
	aDF = *(*int32)(unsafe.Add(a, uint32(aDE)+uint32(_consts[41])))
	e3 = Fn5581(m, aDF)
	a = m.M
	if e3 == 0 {
		bc = iK
		bd = j
		goto m
	}
	aDG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aDG
	pw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pw
	Kd = m.G1
	aDH = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aDH
	c7 = *(*int32)(unsafe.Add(a, uint32(Kd)+uint32(_consts[199])))
	if c7 == 0 {
		n = pw
		o = iK
		p = e3
		q = 0
		r = j
		goto d
	}
	Ke = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Ke {
		goto np
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = Ke + 1
np:
	c8 = m.Env.PyObject_Vectorcall(m, e3, b+68, int32(-2147483648), c7)
	a = m.M
	Kf = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < Kf {
		goto d3
	}
	Kg = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = Kg
	if Kg != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
d3:
	Kh = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < Kh {
		goto d4
	}
	Ki = Kh + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = Ki
	if Ki != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
d4:
	if c8 == 0 {
		Kj = 0
		n = pw
		o = iK
		p = Kj
		q = Kj
		r = j
		goto d
	}
	px = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aDI = *(*int32)(unsafe.Add(a, uint32(px)+4))
	aDJ = m.G9
	aDK = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(aDK)+uint32(_consts[133])))
	if aDI != aDJ {
		goto nq
	}
	aDL = m.Env.PyDict_SetItem(m, px, Kk, c8)
	a = m.M
	Kl = aDL
nr:
	if 0 <= Kl {
		goto ns
	}
	Km = 0
	s = Km
	t = iK
	u = Km
	v = c8
	w = j
	goto c
nq:
	aDM = m.Env.PyObject_SetItem(m, px, Kk, c8)
	a = m.M
	Kl = aDM
	goto nr
ns:
	Kn = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < Kn {
		goto d5
	}
	Ko = Kn + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = Ko
	if Ko != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
d5:
	iL = 129
	aDN = m.G1
	aDO = *(*int32)(unsafe.Add(a, uint32(aDN)+uint32(_consts[41])))
	e4 = Fn5581(m, aDO)
	a = m.M
	if e4 == 0 {
		bc = iL
		bd = j
		goto m
	}
	aDP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aDP
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iM
	Kp = m.G1
	aDQ = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aDQ
	c9 = *(*int32)(unsafe.Add(a, uint32(Kp)+uint32(_consts[199])))
	if c9 == iM {
		cH = iM
		cI = iL
		cJ = e4
		goto F
	}
	Kq = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < Kq {
		goto nt
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = Kq + 1
nt:
	da = m.Env.PyObject_Vectorcall(m, e4, b+68, int32(-2147483648), c9)
	a = m.M
	Kr = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < Kr {
		goto d6
	}
	Ks = Kr + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = Ks
	if Ks != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
d6:
	Kt = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < Kt {
		goto d7
	}
	Ku = Kt + -1
	*(*int32)(unsafe.Add(a, uint32(e4))) = Ku
	if Ku != 0 {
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
	aDR = *(*int32)(unsafe.Add(a, uint32(py)+4))
	aDS = m.G9
	aDT = m.G1
	Kv = *(*int32)(unsafe.Add(a, uint32(aDT)+uint32(_consts[112])))
	if aDR != aDS {
		goto nu
	}
	aDU = m.Env.PyDict_SetItem(m, py, Kv, da)
	a = m.M
	Kw = aDU
nv:
	if 0 <= Kw {
		goto nw
	}
	Kx = 0
	s = Kx
	t = iL
	u = Kx
	v = da
	w = j
	goto c
nu:
	aDV = m.Env.PyObject_SetItem(m, py, Kv, da)
	a = m.M
	Kw = aDV
	goto nv
nw:
	Ky = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < Ky {
		goto d8
	}
	Kz = Ky + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = Kz
	if Kz != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
d8:
	iN = 130
	aDW = m.G1
	aDX = *(*int32)(unsafe.Add(a, uint32(aDW)+uint32(_consts[41])))
	e5 = Fn5581(m, aDX)
	a = m.M
	if e5 == 0 {
		bc = iN
		bd = j
		goto m
	}
	aDY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aDY
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pz
	KA = m.G1
	aDZ = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aDZ
	db = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[199])))
	if db == 0 {
		n = e5
		o = iN
		p = pz
		q = 0
		r = j
		goto d
	}
	KB = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < KB {
		goto nx
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = KB + 1
nx:
	dc = m.Env.PyObject_Vectorcall(m, e5, b+68, int32(-2147483648), db)
	a = m.M
	KC = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < KC {
		goto d9
	}
	KD = KC + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = KD
	if KD != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
d9:
	KE = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < KE {
		goto ea
	}
	KF = KE + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = KF
	if KF != 0 {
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
	aD0 = *(*int32)(unsafe.Add(a, uint32(pA)+4))
	aD1 = m.G9
	aD2 = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(aD2)+uint32(_consts[134])))
	if aD0 != aD1 {
		goto ny
	}
	aD3 = m.Env.PyDict_SetItem(m, pA, KG, dc)
	a = m.M
	KH = aD3
nz:
	if 0 <= KH {
		goto nA
	}
	KI = 0
	s = KI
	t = iN
	u = KI
	v = dc
	w = j
	goto c
ny:
	aD4 = m.Env.PyObject_SetItem(m, pA, KG, dc)
	a = m.M
	KH = aD4
	goto nz
nA:
	KJ = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < KJ {
		goto eb
	}
	KK = KJ + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = KK
	if KK != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
eb:
	iO = 131
	aD5 = m.G1
	aD6 = *(*int32)(unsafe.Add(a, uint32(aD5)+uint32(_consts[41])))
	e6 = Fn5581(m, aD6)
	a = m.M
	if e6 == 0 {
		bc = iO
		bd = j
		goto m
	}
	aD7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD7
	pB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pB
	KL = m.G1
	aD8 = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD8
	dd = *(*int32)(unsafe.Add(a, uint32(KL)+uint32(_consts[199])))
	if dd == 0 {
		n = pB
		o = iO
		p = e6
		q = 0
		r = j
		goto d
	}
	KM = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < KM {
		goto nB
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = KM + 1
nB:
	de = m.Env.PyObject_Vectorcall(m, e6, b+68, int32(-2147483648), dd)
	a = m.M
	KN = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < KN {
		goto ec
	}
	KO = KN + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = KO
	if KO != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
ec:
	KP = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < KP {
		goto ed
	}
	KQ = KP + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = KQ
	if KQ != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
ed:
	if de == 0 {
		KR = 0
		n = pB
		o = iO
		p = KR
		q = KR
		r = j
		goto d
	}
	pC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aD9 = *(*int32)(unsafe.Add(a, uint32(pC)+4))
	aEa = m.G9
	aEb = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(aEb)+uint32(_consts[135])))
	if aD9 != aEa {
		goto nC
	}
	aEc = m.Env.PyDict_SetItem(m, pC, KS, de)
	a = m.M
	KT = aEc
nD:
	if 0 <= KT {
		goto nE
	}
	KU = 0
	s = KU
	t = iO
	u = KU
	v = de
	w = j
	goto c
nC:
	aEd = m.Env.PyObject_SetItem(m, pC, KS, de)
	a = m.M
	KT = aEd
	goto nD
nE:
	KV = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < KV {
		goto ee
	}
	KW = KV + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = KW
	if KW != 0 {
		goto ee
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
ee:
	iP = 132
	aEe = m.G1
	aEf = *(*int32)(unsafe.Add(a, uint32(aEe)+uint32(_consts[41])))
	e7 = Fn5581(m, aEf)
	a = m.M
	if e7 == 0 {
		bc = iP
		bd = j
		goto m
	}
	aEg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aEg
	iQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iQ
	KX = m.G1
	aEh = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aEh
	df = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[199])))
	if df == iQ {
		cH = iQ
		cI = iP
		cJ = e7
		goto F
	}
	KY = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < KY {
		goto nF
	}
	*(*int32)(unsafe.Add(a, uint32(df))) = KY + 1
nF:
	dg = m.Env.PyObject_Vectorcall(m, e7, b+68, int32(-2147483648), df)
	a = m.M
	KZ = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < KZ {
		goto ef
	}
	K0 = KZ + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = K0
	if K0 != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
ef:
	K1 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < K1 {
		goto eg
	}
	K2 = K1 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = K2
	if K2 != 0 {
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
	aEi = *(*int32)(unsafe.Add(a, uint32(pD)+4))
	aEj = m.G9
	aEk = m.G1
	K3 = *(*int32)(unsafe.Add(a, uint32(aEk)+uint32(_consts[137])))
	if aEi != aEj {
		goto nG
	}
	aEl = m.Env.PyDict_SetItem(m, pD, K3, dg)
	a = m.M
	K4 = aEl
nH:
	if 0 <= K4 {
		goto nI
	}
	K5 = 0
	s = K5
	t = iP
	u = K5
	v = dg
	w = j
	goto c
nG:
	aEm = m.Env.PyObject_SetItem(m, pD, K3, dg)
	a = m.M
	K4 = aEm
	goto nH
nI:
	K6 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < K6 {
		goto eh
	}
	K7 = K6 + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = K7
	if K7 != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
eh:
	pE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aEn = *(*int32)(unsafe.Add(a, uint32(pE)+4))
	aEo = m.G9
	aEp = m.G1
	K8 = *(*int32)(unsafe.Add(a, uint32(aEp)+uint32(_consts[138])))
	if aEn != aEo {
		goto nJ
	}
	aEq = m.G5
	aEr = m.Env.PyDict_SetItem(m, pE, K8, aEq)
	a = m.M
	K9 = aEr
nK:
	La = 0
	if La <= K9 {
		goto nL
	}
	ah = 135
	ai = La
	aj = j
	goto i
nJ:
	aEs = m.G5
	aEt = m.Env.PyObject_SetItem(m, pE, K8, aEs)
	a = m.M
	K9 = aEt
	goto nK
nL:
	pF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aEu = *(*int32)(unsafe.Add(a, uint32(pF)+4))
	aEv = m.G9
	aEw = m.G1
	Lb = *(*int32)(unsafe.Add(a, uint32(aEw)+uint32(_consts[140])))
	if aEu != aEv {
		goto nM
	}
	aEx = m.G5
	aEy = m.Env.PyDict_SetItem(m, pF, Lb, aEx)
	a = m.M
	Lc = aEy
nN:
	Ld = 0
	if Ld <= Lc {
		goto nO
	}
	ah = 136
	ai = Ld
	aj = j
	goto i
nM:
	aEz = m.G5
	aEA = m.Env.PyObject_SetItem(m, pF, Lb, aEz)
	a = m.M
	Lc = aEA
	goto nN
nO:
	pG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aEB = *(*int32)(unsafe.Add(a, uint32(pG)+4))
	aEC = m.G9
	aED = m.G1
	Le = *(*int32)(unsafe.Add(a, uint32(aED)+uint32(_consts[141])))
	if aEB != aEC {
		goto nP
	}
	aEE = m.G5
	aEF = m.Env.PyDict_SetItem(m, pG, Le, aEE)
	a = m.M
	Lf = aEF
nQ:
	pH = 0
	if pH <= Lf {
		goto nR
	}
	ah = 137
	ai = pH
	aj = j
	goto i
nP:
	aEG = m.G5
	aEH = m.Env.PyObject_SetItem(m, pG, Le, aEG)
	a = m.M
	Lf = aEH
	goto nQ
nR:
	iR = 138
	aEI = m.G1
	aEJ = *(*int32)(unsafe.Add(a, uint32(aEI)+uint32(_consts[41])))
	e8 = Fn5581(m, aEJ)
	a = m.M
	if e8 == 0 {
		amy = iR
		amz = pH
		goto ei
	}
	aEK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aEK
	pI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pI
	Lg = m.G1
	aEL = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aEL
	dh = *(*int32)(unsafe.Add(a, uint32(Lg)+uint32(_consts[199])))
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
	amA = 0
	s = amA
	t = amy
	u = amz
	v = amA
	w = j
	goto c
nS:
	Lh = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < Lh {
		goto nT
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = Lh + 1
nT:
	di = m.Env.PyObject_Vectorcall(m, e8, b+68, int32(-2147483648), dh)
	a = m.M
	Li = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < Li {
		goto ej
	}
	Lj = Li + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = Lj
	if Lj != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
ej:
	Lk = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < Lk {
		goto ek
	}
	Ll = Lk + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = Ll
	if Ll != 0 {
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
	aEM = *(*int32)(unsafe.Add(a, uint32(pJ)+4))
	aEN = m.G9
	aEO = m.G1
	Lm = *(*int32)(unsafe.Add(a, uint32(aEO)+uint32(_consts[142])))
	if aEM != aEN {
		goto nU
	}
	aEP = m.Env.PyDict_SetItem(m, pJ, Lm, di)
	a = m.M
	Ln = aEP
nV:
	if 0 <= Ln {
		goto nW
	}
	Lo = 0
	s = Lo
	t = iR
	u = Lo
	v = di
	w = j
	goto c
nU:
	aEQ = m.Env.PyObject_SetItem(m, pJ, Lm, di)
	a = m.M
	Ln = aEQ
	goto nV
nW:
	Lp = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < Lp {
		goto el
	}
	Lq = Lp + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = Lq
	if Lq != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
el:
	iS = 139
	aER = m.G1
	aES = *(*int32)(unsafe.Add(a, uint32(aER)+uint32(_consts[41])))
	e9 = Fn5581(m, aES)
	a = m.M
	if e9 == 0 {
		bc = iS
		bd = j
		goto m
	}
	aET = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aET
	pK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pK
	Lr = m.G1
	aEU = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aEU
	dj = *(*int32)(unsafe.Add(a, uint32(Lr)+uint32(_consts[199])))
	if dj == 0 {
		n = pK
		o = iS
		p = e9
		q = 0
		r = j
		goto d
	}
	Ls = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < Ls {
		goto nX
	}
	*(*int32)(unsafe.Add(a, uint32(dj))) = Ls + 1
nX:
	dk = m.Env.PyObject_Vectorcall(m, e9, b+68, int32(-2147483648), dj)
	a = m.M
	Lt = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < Lt {
		goto em
	}
	Lu = Lt + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = Lu
	if Lu != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
em:
	Lv = *(*int32)(unsafe.Add(a, uint32(e9)))
	if 1073741823 < Lv {
		goto en
	}
	Lw = Lv + -1
	*(*int32)(unsafe.Add(a, uint32(e9))) = Lw
	if Lw != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
en:
	if dk == 0 {
		Lx = 0
		n = pK
		o = iS
		p = Lx
		q = Lx
		r = j
		goto d
	}
	pL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aEV = *(*int32)(unsafe.Add(a, uint32(pL)+4))
	aEW = m.G9
	aEX = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(aEX)+uint32(_consts[144])))
	if aEV != aEW {
		goto nY
	}
	aEY = m.Env.PyDict_SetItem(m, pL, Ly, dk)
	a = m.M
	Lz = aEY
nZ:
	if 0 <= Lz {
		goto n0
	}
	LA = 0
	s = LA
	t = iS
	u = LA
	v = dk
	w = j
	goto c
nY:
	aEZ = m.Env.PyObject_SetItem(m, pL, Ly, dk)
	a = m.M
	Lz = aEZ
	goto nZ
n0:
	LB = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < LB {
		goto eo
	}
	LC = LB + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = LC
	if LC != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
eo:
	pM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aE0 = *(*int32)(unsafe.Add(a, uint32(pM)+4))
	aE1 = m.G9
	aE2 = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(aE2)+uint32(_consts[145])))
	if aE0 != aE1 {
		goto n1
	}
	aE3 = m.G5
	aE4 = m.Env.PyDict_SetItem(m, pM, LD, aE3)
	a = m.M
	LE = aE4
n2:
	pN = 0
	if pN <= LE {
		goto n3
	}
	ah = 140
	ai = pN
	aj = j
	goto i
n1:
	aE5 = m.G5
	aE6 = m.Env.PyObject_SetItem(m, pM, LD, aE5)
	a = m.M
	LE = aE6
	goto n2
n3:
	iT = 141
	aE7 = m.G1
	aE8 = *(*int32)(unsafe.Add(a, uint32(aE7)+uint32(_consts[41])))
	fa = Fn5581(m, aE8)
	a = m.M
	if fa == 0 {
		amy = iT
		amz = pN
		goto ei
	}
	aE9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aE9
	iU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iU
	LF = m.G1
	aFa = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aFa
	dl = *(*int32)(unsafe.Add(a, uint32(LF)+uint32(_consts[199])))
	if dl == iU {
		cH = iU
		cI = iT
		cJ = fa
		goto F
	}
	LG = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < LG {
		goto n4
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = LG + 1
n4:
	dm = m.Env.PyObject_Vectorcall(m, fa, b+68, int32(-2147483648), dl)
	a = m.M
	LH = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < LH {
		goto ep
	}
	LI = LH + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = LI
	if LI != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
ep:
	LJ = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < LJ {
		goto eq
	}
	LK = LJ + -1
	*(*int32)(unsafe.Add(a, uint32(fa))) = LK
	if LK != 0 {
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
	aFb = *(*int32)(unsafe.Add(a, uint32(pO)+4))
	aFc = m.G9
	aFd = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(aFd)+uint32(_consts[146])))
	if aFb != aFc {
		goto n5
	}
	aFe = m.Env.PyDict_SetItem(m, pO, LL, dm)
	a = m.M
	LM = aFe
n6:
	if 0 <= LM {
		goto n7
	}
	LN = 0
	s = LN
	t = iT
	u = LN
	v = dm
	w = j
	goto c
n5:
	aFf = m.Env.PyObject_SetItem(m, pO, LL, dm)
	a = m.M
	LM = aFf
	goto n6
n7:
	LO = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < LO {
		goto er
	}
	LP = LO + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = LP
	if LP != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
er:
	pP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFg = *(*int32)(unsafe.Add(a, uint32(pP)+4))
	aFh = m.G9
	aFi = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(aFi)+uint32(_consts[147])))
	if aFg != aFh {
		goto n8
	}
	aFj = m.G5
	aFk = m.Env.PyDict_SetItem(m, pP, LQ, aFj)
	a = m.M
	LR = aFk
n9:
	LS = 0
	if LS <= LR {
		goto oa
	}
	z = 142
	A = LS
e:
	amx = 0
	n = amx
	o = z
	p = amx
	q = A
	r = j
	goto d
n8:
	aFl = m.G5
	aFm = m.Env.PyObject_SetItem(m, pP, LQ, aFl)
	a = m.M
	LR = aFm
	goto n9
oa:
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFn = *(*int32)(unsafe.Add(a, uint32(pQ)+4))
	aFo = m.G9
	aFp = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(aFp)+uint32(_consts[148])))
	if aFn != aFo {
		goto ob
	}
	aFq = m.G5
	aFr = m.Env.PyDict_SetItem(m, pQ, LT, aFq)
	a = m.M
	LU = aFr
oc:
	LV = 0
	if LV <= LU {
		goto od
	}
	z = 143
	A = LV
	goto e
ob:
	aFs = m.G5
	aFt = m.Env.PyObject_SetItem(m, pQ, LT, aFs)
	a = m.M
	LU = aFt
	goto oc
od:
	pR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFu = *(*int32)(unsafe.Add(a, uint32(pR)+4))
	aFv = m.G9
	aFw = m.G1
	LW = *(*int32)(unsafe.Add(a, uint32(aFw)+uint32(_consts[149])))
	if aFu != aFv {
		goto oe
	}
	aFx = m.G5
	aFy = m.Env.PyDict_SetItem(m, pR, LW, aFx)
	a = m.M
	LX = aFy
of:
	LY = 0
	if LY <= LX {
		goto og
	}
	z = 144
	A = LY
	goto e
oe:
	aFz = m.G5
	aFA = m.Env.PyObject_SetItem(m, pR, LW, aFz)
	a = m.M
	LX = aFA
	goto of
og:
	pS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFB = *(*int32)(unsafe.Add(a, uint32(pS)+4))
	aFC = m.G9
	aFD = m.G1
	LZ = *(*int32)(unsafe.Add(a, uint32(aFD)+uint32(_consts[150])))
	if aFB != aFC {
		goto oh
	}
	aFE = m.G5
	aFF = m.Env.PyDict_SetItem(m, pS, LZ, aFE)
	a = m.M
	L0 = aFF
oi:
	L3 = 0
	if L3 <= L0 {
		goto oj
	}
	z = 145
	A = L3
	goto e
oh:
	aFG = m.G5
	aFH = m.Env.PyObject_SetItem(m, pS, LZ, aFG)
	a = m.M
	L0 = aFH
	goto oi
oj:
	pT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFI = *(*int32)(unsafe.Add(a, uint32(pT)+4))
	aFJ = m.G9
	aFK = m.G1
	L4 = *(*int32)(unsafe.Add(a, uint32(aFK)+uint32(_consts[151])))
	if aFI != aFJ {
		goto ok
	}
	aFL = m.G5
	aFM = m.Env.PyDict_SetItem(m, pT, L4, aFL)
	a = m.M
	L6 = aFM
ol:
	Ma = 0
	if Ma <= L6 {
		goto om
	}
	z = 146
	A = Ma
	goto e
ok:
	aFN = m.G5
	aFO = m.Env.PyObject_SetItem(m, pT, L4, aFN)
	a = m.M
	L6 = aFO
	goto ol
om:
	pU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFP = *(*int32)(unsafe.Add(a, uint32(pU)+4))
	aFQ = m.G9
	aFR = m.G1
	Mb = *(*int32)(unsafe.Add(a, uint32(aFR)+uint32(_consts[152])))
	if aFP != aFQ {
		goto on
	}
	aFS = m.G5
	aFT = m.Env.PyDict_SetItem(m, pU, Mb, aFS)
	a = m.M
	Mc = aFT
oo:
	Md = 0
	if Md <= Mc {
		goto op
	}
	z = 147
	A = Md
	goto e
on:
	aFU = m.G5
	aFV = m.Env.PyObject_SetItem(m, pU, Mb, aFU)
	a = m.M
	Mc = aFV
	goto oo
op:
	pV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aFW = *(*int32)(unsafe.Add(a, uint32(pV)+4))
	aFX = m.G9
	aFY = m.G1
	Me = *(*int32)(unsafe.Add(a, uint32(aFY)+uint32(_consts[153])))
	if aFW != aFX {
		goto oq
	}
	aFZ = m.G5
	aF0 = m.Env.PyDict_SetItem(m, pV, Me, aFZ)
	a = m.M
	Mf = aF0
or:
	Mg = 0
	if Mg <= Mf {
		goto os
	}
	z = 148
	A = Mg
	goto e
oq:
	aF1 = m.G5
	aF2 = m.Env.PyObject_SetItem(m, pV, Me, aF1)
	a = m.M
	Mf = aF2
	goto or
os:
	pW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aF3 = *(*int32)(unsafe.Add(a, uint32(pW)+4))
	aF4 = m.G9
	aF5 = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(aF5)+uint32(_consts[154])))
	if aF3 != aF4 {
		goto ot
	}
	aF6 = m.G5
	aF7 = m.Env.PyDict_SetItem(m, pW, Mh, aF6)
	a = m.M
	Mi = aF7
ou:
	Mj = 0
	if Mj <= Mi {
		goto ov
	}
	z = 149
	A = Mj
	goto e
ot:
	aF8 = m.G5
	aF9 = m.Env.PyObject_SetItem(m, pW, Mh, aF8)
	a = m.M
	Mi = aF9
	goto ou
ov:
	pX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aGa = *(*int32)(unsafe.Add(a, uint32(pX)+4))
	aGb = m.G9
	aGc = m.G1
	Mk = *(*int32)(unsafe.Add(a, uint32(aGc)+uint32(_consts[155])))
	if aGa != aGb {
		goto ow
	}
	aGd = m.G5
	aGe = m.Env.PyDict_SetItem(m, pX, Mk, aGd)
	a = m.M
	Ml = aGe
ox:
	Mm = 0
	if Mm <= Ml {
		goto oy
	}
	z = 150
	A = Mm
	goto e
ow:
	aGf = m.G5
	aGg = m.Env.PyObject_SetItem(m, pX, Mk, aGf)
	a = m.M
	Ml = aGg
	goto ox
oy:
	pY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aGh = *(*int32)(unsafe.Add(a, uint32(pY)+4))
	aGi = m.G9
	aGj = m.G1
	Mn = *(*int32)(unsafe.Add(a, uint32(aGj)+uint32(_consts[156])))
	if aGh != aGi {
		goto oz
	}
	aGk = m.G5
	aGl = m.Env.PyDict_SetItem(m, pY, Mn, aGk)
	a = m.M
	Mo = aGl
oA:
	Mp = 0
	if Mp <= Mo {
		goto oB
	}
	z = 151
	A = Mp
	goto e
oz:
	aGm = m.G5
	aGn = m.Env.PyObject_SetItem(m, pY, Mn, aGm)
	a = m.M
	Mo = aGn
	goto oA
oB:
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aGo = *(*int32)(unsafe.Add(a, uint32(pZ)+4))
	aGp = m.G9
	aGq = m.G1
	Mq = *(*int32)(unsafe.Add(a, uint32(aGq)+uint32(_consts[157])))
	if aGo != aGp {
		goto oC
	}
	aGr = m.G5
	aGs = m.Env.PyDict_SetItem(m, pZ, Mq, aGr)
	a = m.M
	Mr = aGs
oD:
	Ms = 0
	if Ms <= Mr {
		goto oE
	}
	z = 154
	A = Ms
	goto e
oC:
	aGt = m.G5
	aGu = m.Env.PyObject_SetItem(m, pZ, Mq, aGt)
	a = m.M
	Mr = aGu
	goto oD
oE:
	p0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aGv = *(*int32)(unsafe.Add(a, uint32(p0)+4))
	aGw = m.G9
	aGx = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(aGx)+uint32(_consts[29])))
	if aGv != aGw {
		goto oF
	}
	aGy = m.G5
	aGz = m.Env.PyDict_SetItem(m, p0, Mt, aGy)
	a = m.M
	Mu = aGz
oG:
	Mv = 0
	if Mv <= Mu {
		goto oH
	}
	z = 155
	A = Mv
	goto e
oF:
	aGA = m.G5
	aGB = m.Env.PyObject_SetItem(m, p0, Mt, aGA)
	a = m.M
	Mu = aGB
	goto oG
oH:
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aGC = *(*int32)(unsafe.Add(a, uint32(p1)+4))
	aGD = m.G9
	aGE = m.G1
	Mw = *(*int32)(unsafe.Add(a, uint32(aGE)+uint32(_consts[160])))
	if aGC != aGD {
		goto oI
	}
	aGF = m.G5
	aGG = m.Env.PyDict_SetItem(m, p1, Mw, aGF)
	a = m.M
	Mx = aGG
oJ:
	p2 = 0
	if p2 <= Mx {
		goto oK
	}
	z = 156
	A = p2
	goto e
oI:
	aGH = m.G5
	aGI = m.Env.PyObject_SetItem(m, p1, Mw, aGH)
	a = m.M
	Mx = aGI
	goto oJ
oK:
	iV = 157
	aGJ = m.G1
	aGK = *(*int32)(unsafe.Add(a, uint32(aGJ)+uint32(_consts[41])))
	fb = Fn5581(m, aGK)
	a = m.M
	if fb == 0 {
		k7 = iV
		k8 = p2
		goto ax
	}
	aGL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aGL
	p3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p3
	My = m.G1
	aGM = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aGM
	dn = *(*int32)(unsafe.Add(a, uint32(My)+uint32(_consts[210])))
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
	amw = 0
	s = amw
	t = k7
	u = amw
	v = k8
	w = j
	goto c
oL:
	Mz = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < Mz {
		goto oM
	}
	*(*int32)(unsafe.Add(a, uint32(dn))) = Mz + 1
oM:
	do = m.Env.PyObject_Vectorcall(m, fb, b+68, int32(-2147483648), dn)
	a = m.M
	MA = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < MA {
		goto es
	}
	MB = MA + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = MB
	if MB != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
es:
	MC = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < MC {
		goto et
	}
	MD = MC + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = MD
	if MD != 0 {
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
	aGN = *(*int32)(unsafe.Add(a, uint32(p4)+4))
	aGO = m.G9
	aGP = m.G1
	ME = *(*int32)(unsafe.Add(a, uint32(aGP)+uint32(_consts[162])))
	if aGN != aGO {
		goto oN
	}
	aGQ = m.Env.PyDict_SetItem(m, p4, ME, do)
	a = m.M
	MF = aGQ
oO:
	if 0 <= MF {
		goto oP
	}
	MG = 0
	s = MG
	t = iV
	u = MG
	v = do
	w = j
	goto c
oN:
	aGR = m.Env.PyObject_SetItem(m, p4, ME, do)
	a = m.M
	MF = aGR
	goto oO
oP:
	MH = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < MH {
		goto eu
	}
	MI = MH + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = MI
	if MI != 0 {
		goto eu
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
eu:
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aGS = *(*int32)(unsafe.Add(a, uint32(p5)+4))
	aGT = m.G9
	aGU = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(aGU)+uint32(_consts[164])))
	if aGS != aGT {
		goto oQ
	}
	aGV = m.G5
	aGW = m.Env.PyDict_SetItem(m, p5, MJ, aGV)
	a = m.M
	MK = aGW
oR:
	ML = 0
	if ML <= MK {
		goto oS
	}
	z = 158
	A = ML
	goto e
oQ:
	aGX = m.G5
	aGY = m.Env.PyObject_SetItem(m, p5, MJ, aGX)
	a = m.M
	MK = aGY
	goto oR
oS:
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aGZ = *(*int32)(unsafe.Add(a, uint32(p6)+4))
	aG0 = m.G9
	aG1 = m.G1
	MM = *(*int32)(unsafe.Add(a, uint32(aG1)+uint32(_consts[165])))
	if aGZ != aG0 {
		goto oT
	}
	aG2 = m.G5
	aG3 = m.Env.PyDict_SetItem(m, p6, MM, aG2)
	a = m.M
	MN = aG3
oU:
	MO = 0
	if MO <= MN {
		goto oV
	}
	z = 159
	A = MO
	goto e
oT:
	aG4 = m.G5
	aG5 = m.Env.PyObject_SetItem(m, p6, MM, aG4)
	a = m.M
	MN = aG5
	goto oU
oV:
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aG6 = *(*int32)(unsafe.Add(a, uint32(p7)+4))
	aG7 = m.G9
	aG8 = m.G1
	MP = *(*int32)(unsafe.Add(a, uint32(aG8)+uint32(_consts[166])))
	if aG6 != aG7 {
		goto oW
	}
	aG9 = m.G5
	aHa = m.Env.PyDict_SetItem(m, p7, MP, aG9)
	a = m.M
	MQ = aHa
oX:
	MR = 0
	if MR <= MQ {
		goto oY
	}
	z = 160
	A = MR
	goto e
oW:
	aHb = m.G5
	aHc = m.Env.PyObject_SetItem(m, p7, MP, aHb)
	a = m.M
	MQ = aHc
	goto oX
oY:
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aHd = *(*int32)(unsafe.Add(a, uint32(p8)+4))
	aHe = m.G9
	aHf = m.G1
	MS = *(*int32)(unsafe.Add(a, uint32(aHf)+uint32(_consts[167])))
	if aHd != aHe {
		goto oZ
	}
	aHg = m.G5
	aHh = m.Env.PyDict_SetItem(m, p8, MS, aHg)
	a = m.M
	MT = aHh
o0:
	p9 = 0
	if p9 <= MT {
		goto o1
	}
	z = 161
	A = p9
	goto e
oZ:
	aHi = m.G5
	aHj = m.Env.PyObject_SetItem(m, p8, MS, aHi)
	a = m.M
	MT = aHj
	goto o0
o1:
	iW = 162
	aHk = m.G1
	aHl = *(*int32)(unsafe.Add(a, uint32(aHk)+uint32(_consts[41])))
	fc = Fn5581(m, aHl)
	a = m.M
	if fc == 0 {
		k7 = iW
		k8 = p9
		goto ax
	}
	aHm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aHm
	qa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qa
	MU = m.G1
	aHn = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aHn
	dp = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[211])))
	if dp == 0 {
		n = qa
		o = iW
		p = fc
		q = 0
		r = j
		goto d
	}
	MV = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < MV {
		goto o2
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = MV + 1
o2:
	dq = m.Env.PyObject_Vectorcall(m, fc, b+68, int32(-2147483648), dp)
	a = m.M
	MW = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < MW {
		goto ev
	}
	MX = MW + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = MX
	if MX != 0 {
		goto ev
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
ev:
	MY = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < MY {
		goto ew
	}
	MZ = MY + -1
	*(*int32)(unsafe.Add(a, uint32(fc))) = MZ
	if MZ != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
ew:
	if dq == 0 {
		M0 = 0
		n = qa
		o = iW
		p = M0
		q = M0
		r = j
		goto d
	}
	qb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aHo = *(*int32)(unsafe.Add(a, uint32(qb)+4))
	aHp = m.G9
	aHq = m.G1
	M1 = *(*int32)(unsafe.Add(a, uint32(aHq)+uint32(_consts[168])))
	if aHo != aHp {
		goto o3
	}
	aHr = m.Env.PyDict_SetItem(m, qb, M1, dq)
	a = m.M
	M2 = aHr
o4:
	if 0 <= M2 {
		goto o5
	}
	M3 = 0
	s = M3
	t = iW
	u = M3
	v = dq
	w = j
	goto c
o3:
	aHs = m.Env.PyObject_SetItem(m, qb, M1, dq)
	a = m.M
	M2 = aHs
	goto o4
o5:
	M4 = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < M4 {
		goto ex
	}
	M5 = M4 + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = M5
	if M5 != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
ex:
	iX = 163
	aHt = m.G1
	aHu = *(*int32)(unsafe.Add(a, uint32(aHt)+uint32(_consts[41])))
	fd = Fn5581(m, aHu)
	a = m.M
	if fd == 0 {
		he = iX
		goto aj
	}
	aHv = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aHv
	iY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iY
	M6 = m.G1
	aHw = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aHw
	dr = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[211])))
	if dr == iY {
		cH = iY
		cI = iX
		cJ = fd
		goto F
	}
	M7 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < M7 {
		goto o6
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = M7 + 1
o6:
	ds = m.Env.PyObject_Vectorcall(m, fd, b+68, int32(-2147483648), dr)
	a = m.M
	M8 = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < M8 {
		goto ey
	}
	M9 = M8 + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = M9
	if M9 != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
ey:
	Na = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < Na {
		goto ez
	}
	Nb = Na + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = Nb
	if Nb != 0 {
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
	aHx = *(*int32)(unsafe.Add(a, uint32(qc)+4))
	aHy = m.G9
	aHz = m.G1
	Nc = *(*int32)(unsafe.Add(a, uint32(aHz)+uint32(_consts[170])))
	if aHx != aHy {
		goto o7
	}
	aHA = m.Env.PyDict_SetItem(m, qc, Nc, ds)
	a = m.M
	Nd = aHA
o8:
	if 0 <= Nd {
		goto o9
	}
	Ne = 0
	s = Ne
	t = iX
	u = Ne
	v = ds
	w = j
	goto c
aj:
	z = he
	A = 0
	goto e
o7:
	aHB = m.Env.PyObject_SetItem(m, qc, Nc, ds)
	a = m.M
	Nd = aHB
	goto o8
o9:
	Nf = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < Nf {
		goto eA
	}
	Ng = Nf + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = Ng
	if Ng != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
eA:
	qd = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aHC = *(*int32)(unsafe.Add(a, uint32(qd)+4))
	aHD = m.G9
	aHE = m.G1
	Nh = *(*int32)(unsafe.Add(a, uint32(aHE)+uint32(_consts[171])))
	if aHC != aHD {
		goto pa
	}
	aHF = m.G5
	aHG = m.Env.PyDict_SetItem(m, qd, Nh, aHF)
	a = m.M
	Ni = aHG
pb:
	qe = 0
	if qe <= Ni {
		goto pc
	}
	z = 164
	A = qe
	goto e
pa:
	aHH = m.G5
	aHI = m.Env.PyObject_SetItem(m, qd, Nh, aHH)
	a = m.M
	Ni = aHI
	goto pb
pc:
	iZ = 165
	aHJ = m.G1
	aHK = *(*int32)(unsafe.Add(a, uint32(aHJ)+uint32(_consts[41])))
	fe = Fn5581(m, aHK)
	a = m.M
	if fe == 0 {
		k7 = iZ
		k8 = qe
		goto ax
	}
	aHL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aHL
	qf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qf
	Nj = m.G1
	aHM = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aHM
	dt = *(*int32)(unsafe.Add(a, uint32(Nj)+uint32(_consts[211])))
	if dt == 0 {
		n = fe
		o = iZ
		p = qf
		q = 0
		r = j
		goto d
	}
	Nk = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < Nk {
		goto pd
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = Nk + 1
pd:
	du = m.Env.PyObject_Vectorcall(m, fe, b+68, int32(-2147483648), dt)
	a = m.M
	Nl = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < Nl {
		goto eB
	}
	Nm = Nl + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = Nm
	if Nm != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
eB:
	Nn = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < Nn {
		goto eC
	}
	No = Nn + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = No
	if No != 0 {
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
	aHN = *(*int32)(unsafe.Add(a, uint32(qg)+4))
	aHO = m.G9
	aHP = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(aHP)+uint32(_consts[172])))
	if aHN != aHO {
		goto pe
	}
	aHQ = m.Env.PyDict_SetItem(m, qg, Np, du)
	a = m.M
	Nq = aHQ
pf:
	if 0 <= Nq {
		goto pg
	}
	Nr = 0
	s = Nr
	t = iZ
	u = Nr
	v = du
	w = j
	goto c
pe:
	aHR = m.Env.PyObject_SetItem(m, qg, Np, du)
	a = m.M
	Nq = aHR
	goto pf
pg:
	Ns = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < Ns {
		goto eD
	}
	Nt = Ns + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = Nt
	if Nt != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
eD:
	i0 = 166
	aHS = m.G1
	aHT = *(*int32)(unsafe.Add(a, uint32(aHS)+uint32(_consts[41])))
	ff = Fn5581(m, aHT)
	a = m.M
	if ff == 0 {
		he = i0
		goto aj
	}
	aHU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aHU
	qh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qh
	Nu = m.G1
	aHV = *(*int32)(unsafe.Add(a, uint32(Nu)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aHV
	dv = *(*int32)(unsafe.Add(a, uint32(Nu)+uint32(_consts[211])))
	if dv == 0 {
		n = qh
		o = i0
		p = ff
		q = 0
		r = j
		goto d
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < Nv {
		goto ph
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = Nv + 1
ph:
	dw = m.Env.PyObject_Vectorcall(m, ff, b+68, int32(-2147483648), dv)
	a = m.M
	Nw = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < Nw {
		goto eE
	}
	Nx = Nw + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = Nx
	if Nx != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
eE:
	Ny = *(*int32)(unsafe.Add(a, uint32(ff)))
	if 1073741823 < Ny {
		goto eF
	}
	Nz = Ny + -1
	*(*int32)(unsafe.Add(a, uint32(ff))) = Nz
	if Nz != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, ff)
	a = m.M
eF:
	if dw == 0 {
		NA = 0
		n = qh
		o = i0
		p = NA
		q = NA
		r = j
		goto d
	}
	qi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aHW = *(*int32)(unsafe.Add(a, uint32(qi)+4))
	aHX = m.G9
	aHY = m.G1
	NB = *(*int32)(unsafe.Add(a, uint32(aHY)+uint32(_consts[173])))
	if aHW != aHX {
		goto pi
	}
	aHZ = m.Env.PyDict_SetItem(m, qi, NB, dw)
	a = m.M
	NC = aHZ
pj:
	if 0 <= NC {
		goto pk
	}
	ND = 0
	s = ND
	t = i0
	u = ND
	v = dw
	w = j
	goto c
pi:
	aH0 = m.Env.PyObject_SetItem(m, qi, NB, dw)
	a = m.M
	NC = aH0
	goto pj
pk:
	NE = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < NE {
		goto eG
	}
	NF = NE + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = NF
	if NF != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
eG:
	qj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aH1 = *(*int32)(unsafe.Add(a, uint32(qj)+4))
	aH2 = m.G9
	aH3 = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(aH3)+uint32(_consts[174])))
	if aH1 != aH2 {
		goto pl
	}
	aH4 = m.G5
	aH5 = m.Env.PyDict_SetItem(m, qj, NG, aH4)
	a = m.M
	NH = aH5
pm:
	qk = 0
	if qk <= NH {
		goto pn
	}
	z = 167
	A = qk
	goto e
pl:
	aH6 = m.G5
	aH7 = m.Env.PyObject_SetItem(m, qj, NG, aH6)
	a = m.M
	NH = aH7
	goto pm
pn:
	i1 = 168
	aH8 = m.G1
	aH9 = *(*int32)(unsafe.Add(a, uint32(aH8)+uint32(_consts[41])))
	fg = Fn5581(m, aH9)
	a = m.M
	if fg == 0 {
		k7 = i1
		k8 = qk
		goto ax
	}
	aIa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aIa
	i2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i2
	NI = m.G1
	aIb = *(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aIb
	dx = *(*int32)(unsafe.Add(a, uint32(NI)+uint32(_consts[211])))
	if dx == i2 {
		cH = i2
		cI = i1
		cJ = fg
		goto F
	}
	NJ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < NJ {
		goto po
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = NJ + 1
po:
	dy = m.Env.PyObject_Vectorcall(m, fg, b+68, int32(-2147483648), dx)
	a = m.M
	NK = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < NK {
		goto eH
	}
	NL = NK + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = NL
	if NL != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
eH:
	NM = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < NM {
		goto eI
	}
	NN = NM + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = NN
	if NN != 0 {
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
	aIc = *(*int32)(unsafe.Add(a, uint32(ql)+4))
	aId = m.G9
	aIe = m.G1
	NO = *(*int32)(unsafe.Add(a, uint32(aIe)+uint32(_consts[175])))
	if aIc != aId {
		goto pp
	}
	aIf = m.Env.PyDict_SetItem(m, ql, NO, dy)
	a = m.M
	NP = aIf
pq:
	if 0 <= NP {
		goto pr
	}
	NQ = 0
	s = NQ
	t = i1
	u = NQ
	v = dy
	w = j
	goto c
pp:
	aIg = m.Env.PyObject_SetItem(m, ql, NO, dy)
	a = m.M
	NP = aIg
	goto pq
pr:
	NR = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < NR {
		goto eJ
	}
	NS = NR + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = NS
	if NS != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
eJ:
	i3 = 169
	aIh = m.G1
	aIi = *(*int32)(unsafe.Add(a, uint32(aIh)+uint32(_consts[41])))
	fh = Fn5581(m, aIi)
	a = m.M
	if fh == 0 {
		he = i3
		goto aj
	}
	aIj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aIj
	qm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qm
	NT = m.G1
	aIk = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aIk
	dz = *(*int32)(unsafe.Add(a, uint32(NT)+uint32(_consts[211])))
	if dz == 0 {
		n = fh
		o = i3
		p = qm
		q = 0
		r = j
		goto d
	}
	NU = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < NU {
		goto ps
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = NU + 1
ps:
	dA = m.Env.PyObject_Vectorcall(m, fh, b+68, int32(-2147483648), dz)
	a = m.M
	NV = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < NV {
		goto eK
	}
	NW = NV + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = NW
	if NW != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
eK:
	NX = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < NX {
		goto eL
	}
	NY = NX + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = NY
	if NY != 0 {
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
	aIl = *(*int32)(unsafe.Add(a, uint32(qn)+4))
	aIm = m.G9
	aIn = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(aIn)+uint32(_consts[176])))
	if aIl != aIm {
		goto pt
	}
	aIo = m.Env.PyDict_SetItem(m, qn, NZ, dA)
	a = m.M
	N0 = aIo
pu:
	if 0 <= N0 {
		goto pv
	}
	N1 = 0
	s = N1
	t = i3
	u = N1
	v = dA
	w = j
	goto c
pt:
	aIp = m.Env.PyObject_SetItem(m, qn, NZ, dA)
	a = m.M
	N0 = aIp
	goto pu
pv:
	N2 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < N2 {
		goto eM
	}
	N3 = N2 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = N3
	if N3 != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
eM:
	i4 = 170
	aIq = m.G1
	aIr = *(*int32)(unsafe.Add(a, uint32(aIq)+uint32(_consts[41])))
	fi = Fn5581(m, aIr)
	a = m.M
	if fi == 0 {
		he = i4
		goto aj
	}
	aIs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aIs
	qo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qo
	N4 = m.G1
	aIt = *(*int32)(unsafe.Add(a, uint32(N4)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aIt
	dB = *(*int32)(unsafe.Add(a, uint32(N4)+uint32(_consts[211])))
	if dB == 0 {
		n = qo
		o = i4
		p = fi
		q = 0
		r = j
		goto d
	}
	N5 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < N5 {
		goto pw
	}
	*(*int32)(unsafe.Add(a, uint32(dB))) = N5 + 1
pw:
	dC = m.Env.PyObject_Vectorcall(m, fi, b+68, int32(-2147483648), dB)
	a = m.M
	N6 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < N6 {
		goto eN
	}
	N7 = N6 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = N7
	if N7 != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
eN:
	N8 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < N8 {
		goto eO
	}
	N9 = N8 + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = N9
	if N9 != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
eO:
	if dC == 0 {
		Oa = 0
		n = qo
		o = i4
		p = Oa
		q = Oa
		r = j
		goto d
	}
	qp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aIu = *(*int32)(unsafe.Add(a, uint32(qp)+4))
	aIv = m.G9
	aIw = m.G1
	Ob = *(*int32)(unsafe.Add(a, uint32(aIw)+uint32(_consts[177])))
	if aIu != aIv {
		goto px
	}
	aIx = m.Env.PyDict_SetItem(m, qp, Ob, dC)
	a = m.M
	Oc = aIx
py:
	if 0 <= Oc {
		goto pz
	}
	Od = 0
	s = Od
	t = i4
	u = Od
	v = dC
	w = j
	goto c
px:
	aIy = m.Env.PyObject_SetItem(m, qp, Ob, dC)
	a = m.M
	Oc = aIy
	goto py
pz:
	Oe = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < Oe {
		goto eP
	}
	Of = Oe + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = Of
	if Of != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
eP:
	i5 = 171
	aIz = m.G1
	aIA = *(*int32)(unsafe.Add(a, uint32(aIz)+uint32(_consts[41])))
	fj = Fn5581(m, aIA)
	a = m.M
	if fj == 0 {
		he = i5
		goto aj
	}
	aIB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aIB
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i6
	Og = m.G1
	aIC = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aIC
	dD = *(*int32)(unsafe.Add(a, uint32(Og)+uint32(_consts[211])))
	if dD == i6 {
		cH = i6
		cI = i5
		cJ = fj
		goto F
	}
	Oh = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < Oh {
		goto pA
	}
	*(*int32)(unsafe.Add(a, uint32(dD))) = Oh + 1
pA:
	dE = m.Env.PyObject_Vectorcall(m, fj, b+68, int32(-2147483648), dD)
	a = m.M
	Oi = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < Oi {
		goto eQ
	}
	Oj = Oi + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = Oj
	if Oj != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
eQ:
	Ok = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < Ok {
		goto eR
	}
	Ol = Ok + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = Ol
	if Ol != 0 {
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
	aID = *(*int32)(unsafe.Add(a, uint32(qq)+4))
	aIE = m.G9
	aIF = m.G1
	Om = *(*int32)(unsafe.Add(a, uint32(aIF)+uint32(_consts[178])))
	if aID != aIE {
		goto pB
	}
	aIG = m.Env.PyDict_SetItem(m, qq, Om, dE)
	a = m.M
	On = aIG
pC:
	if 0 <= On {
		goto pD
	}
	Oo = 0
	s = Oo
	t = i5
	u = Oo
	v = dE
	w = j
	goto c
pB:
	aIH = m.Env.PyObject_SetItem(m, qq, Om, dE)
	a = m.M
	On = aIH
	goto pC
pD:
	Op = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < Op {
		goto eS
	}
	Oq = Op + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = Oq
	if Oq != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
eS:
	qr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aII = *(*int32)(unsafe.Add(a, uint32(qr)+4))
	aIJ = m.G9
	aIK = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(aIK)+uint32(_consts[179])))
	if aII != aIJ {
		goto pE
	}
	aIL = m.G5
	aIM = m.Env.PyDict_SetItem(m, qr, Or, aIL)
	a = m.M
	Os = aIM
pF:
	Ot = 0
	if Ot <= Os {
		goto pG
	}
	z = 172
	A = Ot
	goto e
pE:
	aIN = m.G5
	aIO = m.Env.PyObject_SetItem(m, qr, Or, aIN)
	a = m.M
	Os = aIO
	goto pF
pG:
	qs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aIP = *(*int32)(unsafe.Add(a, uint32(qs)+4))
	aIQ = m.G9
	aIR = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(aIR)+uint32(_consts[181])))
	if aIP != aIQ {
		goto pH
	}
	aIS = m.G5
	aIT = m.Env.PyDict_SetItem(m, qs, Ou, aIS)
	a = m.M
	Ov = aIT
pI:
	Ow = 0
	if Ow <= Ov {
		goto pJ
	}
	z = 173
	A = Ow
	goto e
pH:
	aIU = m.G5
	aIV = m.Env.PyObject_SetItem(m, qs, Ou, aIU)
	a = m.M
	Ov = aIV
	goto pI
pJ:
	qt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aIW = *(*int32)(unsafe.Add(a, uint32(qt)+4))
	aIX = m.G9
	aIY = m.G1
	Ox = *(*int32)(unsafe.Add(a, uint32(aIY)+uint32(_consts[183])))
	if aIW != aIX {
		goto pK
	}
	aIZ = m.G5
	aI0 = m.Env.PyDict_SetItem(m, qt, Ox, aIZ)
	a = m.M
	Oy = aI0
pL:
	Oz = 0
	if Oz <= Oy {
		goto pM
	}
	z = 176
	A = Oz
	goto e
pK:
	aI1 = m.G5
	aI2 = m.Env.PyObject_SetItem(m, qt, Ox, aI1)
	a = m.M
	Oy = aI2
	goto pL
pM:
	qu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aI3 = *(*int32)(unsafe.Add(a, uint32(qu)+4))
	aI4 = m.G9
	aI5 = m.G1
	OA = *(*int32)(unsafe.Add(a, uint32(aI5)+uint32(_consts[184])))
	if aI3 != aI4 {
		goto pN
	}
	aI6 = m.G5
	aI7 = m.Env.PyDict_SetItem(m, qu, OA, aI6)
	a = m.M
	OB = aI7
pO:
	OC = 0
	if OC <= OB {
		goto pP
	}
	z = 179
	A = OC
	goto e
pN:
	aI8 = m.G5
	aI9 = m.Env.PyObject_SetItem(m, qu, OA, aI8)
	a = m.M
	OB = aI9
	goto pO
pP:
	qv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJa = *(*int32)(unsafe.Add(a, uint32(qv)+4))
	aJb = m.G9
	aJc = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(aJc)+uint32(_consts[185])))
	if aJa != aJb {
		goto pQ
	}
	aJd = m.G5
	aJe = m.Env.PyDict_SetItem(m, qv, OD, aJd)
	a = m.M
	OE = aJe
pR:
	OF = 0
	if OF <= OE {
		goto pS
	}
	z = 180
	A = OF
	goto e
pQ:
	aJf = m.G5
	aJg = m.Env.PyObject_SetItem(m, qv, OD, aJf)
	a = m.M
	OE = aJg
	goto pR
pS:
	qw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJh = *(*int32)(unsafe.Add(a, uint32(qw)+4))
	aJi = m.G9
	aJj = m.G1
	OG = *(*int32)(unsafe.Add(a, uint32(aJj)+uint32(_consts[186])))
	if aJh != aJi {
		goto pT
	}
	aJk = m.G5
	aJl = m.Env.PyDict_SetItem(m, qw, OG, aJk)
	a = m.M
	OH = aJl
pU:
	OI = 0
	if OI <= OH {
		goto pV
	}
	z = 181
	A = OI
	goto e
pT:
	aJm = m.G5
	aJn = m.Env.PyObject_SetItem(m, qw, OG, aJm)
	a = m.M
	OH = aJn
	goto pU
pV:
	qx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJo = *(*int32)(unsafe.Add(a, uint32(qx)+4))
	aJp = m.G9
	aJq = m.G1
	OJ = *(*int32)(unsafe.Add(a, uint32(aJq)+uint32(_consts[95])))
	if aJo != aJp {
		goto pW
	}
	aJr = m.G5
	aJs = m.Env.PyDict_SetItem(m, qx, OJ, aJr)
	a = m.M
	OK = aJs
pX:
	OL = 0
	if OL <= OK {
		goto pY
	}
	z = 184
	A = OL
	goto e
pW:
	aJt = m.G5
	aJu = m.Env.PyObject_SetItem(m, qx, OJ, aJt)
	a = m.M
	OK = aJu
	goto pX
pY:
	qy = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJv = *(*int32)(unsafe.Add(a, uint32(qy)+4))
	aJw = m.G9
	aJx = m.G1
	OM = *(*int32)(unsafe.Add(a, uint32(aJx)+uint32(_consts[97])))
	if aJv != aJw {
		goto pZ
	}
	aJy = m.G5
	aJz = m.Env.PyDict_SetItem(m, qy, OM, aJy)
	a = m.M
	ON = aJz
p0:
	OO = 0
	if OO <= ON {
		goto p1
	}
	z = 185
	A = OO
	goto e
pZ:
	aJA = m.G5
	aJB = m.Env.PyObject_SetItem(m, qy, OM, aJA)
	a = m.M
	ON = aJB
	goto p0
p1:
	qz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJC = *(*int32)(unsafe.Add(a, uint32(qz)+4))
	aJD = m.G9
	aJE = m.G1
	OP = *(*int32)(unsafe.Add(a, uint32(aJE)+uint32(_consts[106])))
	if aJC != aJD {
		goto p2
	}
	aJF = m.G5
	aJG = m.Env.PyDict_SetItem(m, qz, OP, aJF)
	a = m.M
	OQ = aJG
p3:
	OR = 0
	if OR <= OQ {
		goto p4
	}
	z = 186
	A = OR
	goto e
p2:
	aJH = m.G5
	aJI = m.Env.PyObject_SetItem(m, qz, OP, aJH)
	a = m.M
	OQ = aJI
	goto p3
p4:
	qA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJJ = *(*int32)(unsafe.Add(a, uint32(qA)+4))
	aJK = m.G9
	aJL = m.G1
	OS = *(*int32)(unsafe.Add(a, uint32(aJL)+uint32(_consts[47])))
	if aJJ != aJK {
		goto p5
	}
	aJM = m.G5
	aJN = m.Env.PyDict_SetItem(m, qA, OS, aJM)
	a = m.M
	OT = aJN
p6:
	OU = 0
	if OU <= OT {
		goto p7
	}
	z = 187
	A = OU
	goto e
p5:
	aJO = m.G5
	aJP = m.Env.PyObject_SetItem(m, qA, OS, aJO)
	a = m.M
	OT = aJP
	goto p6
p7:
	qB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJQ = *(*int32)(unsafe.Add(a, uint32(qB)+4))
	aJR = m.G9
	aJS = m.G1
	OV = *(*int32)(unsafe.Add(a, uint32(aJS)+uint32(_consts[187])))
	if aJQ != aJR {
		goto p8
	}
	aJT = m.G5
	aJU = m.Env.PyDict_SetItem(m, qB, OV, aJT)
	a = m.M
	OW = aJU
p9:
	OX = 0
	if OX <= OW {
		goto qa
	}
	z = 188
	A = OX
	goto e
p8:
	aJV = m.G5
	aJW = m.Env.PyObject_SetItem(m, qB, OV, aJV)
	a = m.M
	OW = aJW
	goto p9
qa:
	qC = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJX = *(*int32)(unsafe.Add(a, uint32(qC)+4))
	aJY = m.G9
	aJZ = m.G1
	OY = *(*int32)(unsafe.Add(a, uint32(aJZ)+uint32(_consts[188])))
	if aJX != aJY {
		goto qb
	}
	aJ0 = m.G5
	aJ1 = m.Env.PyDict_SetItem(m, qC, OY, aJ0)
	a = m.M
	OZ = aJ1
qc:
	O0 = 0
	if O0 <= OZ {
		goto qd
	}
	z = 189
	A = O0
	goto e
qb:
	aJ2 = m.G5
	aJ3 = m.Env.PyObject_SetItem(m, qC, OY, aJ2)
	a = m.M
	OZ = aJ3
	goto qc
qd:
	qD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aJ4 = *(*int32)(unsafe.Add(a, uint32(qD)+4))
	aJ5 = m.G9
	aJ6 = m.G1
	O1 = *(*int32)(unsafe.Add(a, uint32(aJ6)+uint32(_consts[189])))
	if aJ4 != aJ5 {
		goto qe
	}
	aJ7 = m.G5
	aJ8 = m.Env.PyDict_SetItem(m, qD, O1, aJ7)
	a = m.M
	O2 = aJ8
qf:
	O3 = 0
	if O3 <= O2 {
		goto qg
	}
	z = 190
	A = O3
	goto e
qe:
	aJ9 = m.G5
	aKa = m.Env.PyObject_SetItem(m, qD, O1, aJ9)
	a = m.M
	O2 = aKa
	goto qf
qg:
	qE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aKb = *(*int32)(unsafe.Add(a, uint32(qE)+4))
	aKc = m.G9
	aKd = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(aKd)+uint32(_consts[190])))
	if aKb != aKc {
		goto qh
	}
	aKe = m.G5
	aKf = m.Env.PyDict_SetItem(m, qE, O4, aKe)
	a = m.M
	O5 = aKf
qi:
	O6 = 0
	if O6 <= O5 {
		goto qj
	}
	z = 193
	A = O6
	goto e
qh:
	aKg = m.G5
	aKh = m.Env.PyObject_SetItem(m, qE, O4, aKg)
	a = m.M
	O5 = aKh
	goto qi
qj:
	qF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aKi = *(*int32)(unsafe.Add(a, uint32(qF)+4))
	aKj = m.G9
	aKk = m.G1
	O7 = *(*int32)(unsafe.Add(a, uint32(aKk)+uint32(_consts[192])))
	if aKi != aKj {
		goto qk
	}
	aKl = m.G5
	aKm = m.Env.PyDict_SetItem(m, qF, O7, aKl)
	a = m.M
	O8 = aKm
ql:
	O9 = 0
	if O9 <= O8 {
		goto qm
	}
	z = 194
	A = O9
	goto e
qk:
	aKn = m.G5
	aKo = m.Env.PyObject_SetItem(m, qF, O7, aKn)
	a = m.M
	O8 = aKo
	goto ql
qm:
	qG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aKp = *(*int32)(unsafe.Add(a, uint32(qG)+4))
	aKq = m.G9
	aKr = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(aKr)+uint32(_consts[194])))
	if aKp != aKq {
		goto qn
	}
	aKs = m.G5
	aKt = m.Env.PyDict_SetItem(m, qG, Pa, aKs)
	a = m.M
	Pb = aKt
qo:
	Pc = 0
	if Pc <= Pb {
		goto qp
	}
	z = 195
	A = Pc
	goto e
qn:
	aKu = m.G5
	aKv = m.Env.PyObject_SetItem(m, qG, Pa, aKu)
	a = m.M
	Pb = aKv
	goto qo
qp:
	qH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aKw = *(*int32)(unsafe.Add(a, uint32(qH)+4))
	aKx = m.G9
	aKy = m.G1
	Pd = *(*int32)(unsafe.Add(a, uint32(aKy)+uint32(_consts[196])))
	if aKw != aKx {
		goto qq
	}
	aKz = m.G5
	aKA = m.Env.PyDict_SetItem(m, qH, Pd, aKz)
	a = m.M
	Pe = aKA
qr:
	Pf = 0
	if Pf <= Pe {
		goto qs
	}
	z = 196
	A = Pf
	goto e
qq:
	aKB = m.G5
	aKC = m.Env.PyObject_SetItem(m, qH, Pd, aKB)
	a = m.M
	Pe = aKC
	goto qr
qs:
	aKD = m.G1
	aKE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aKF = *(*int32)(unsafe.Add(a, uint32(aKD)+uint32(_consts[128])))
	aKG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aKH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dF = Fn5579(m, aKE, aKF, aKG, aKH, 0)
	a = m.M
	if dF == 0 {
		qI = 0
		k9 = qI
		la = qI
		lb = qI
		goto aw
	}
	aKI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	Pg = m.G1
	aKJ = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[1])))
	aKK = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[128])))
	aKL = m.Env.PyDict_SetItem(m, aKJ, aKK, dF)
	a = m.M
	if !(0 <= aKL) {
		Ph = 0
		k9 = Ph
		la = Ph
		lb = dF
		goto aw
	}
	Pi = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < Pi {
		goto eT
	}
	Pj = Pi + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = Pj
	if Pj != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
eT:
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Pk = *(*int32)(unsafe.Add(a, uint32(qJ)))
	if 1073741823 < Pk {
		goto eU
	}
	Pl = Pk + -1
	*(*int32)(unsafe.Add(a, uint32(qJ))) = Pl
	if Pl != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, qJ)
	a = m.M
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	qK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Pm = *(*int32)(unsafe.Add(a, uint32(qK)))
	if 1073741823 < Pm {
		goto eV
	}
	Pn = Pm + -1
	*(*int32)(unsafe.Add(a, uint32(qK))) = Pn
	if Pn != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, qK)
	a = m.M
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	qL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Po = *(*int32)(unsafe.Add(a, uint32(qL)))
	if 1073741823 < Po {
		goto eW
	}
	Pp = Po + -1
	*(*int32)(unsafe.Add(a, uint32(qL))) = Pp
	if Pp != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, qL)
	a = m.M
eW:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aKM = m.G1
	aKN = *(*int32)(unsafe.Add(a, uint32(aKM)+uint32(_consts[128])))
	qM = Fn5581(m, aKN)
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
	aKO = m.G58
	Pq = m.Env.PyNumber_Or(m, qM, aKO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Pq
	if Pq == 0 {
		goto eX
	}
	qN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Pr = *(*int32)(unsafe.Add(a, uint32(qN)))
	if 1073741823 < Pr {
		goto eY
	}
	Ps = Pr + -1
	*(*int32)(unsafe.Add(a, uint32(qN))) = Ps
	if Ps != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, qN)
	a = m.M
eY:
	Pt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Pt
	Pu = m.G1
	aKP = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[1])))
	aKQ = *(*int32)(unsafe.Add(a, uint32(Pu)+uint32(_consts[212])))
	aKR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aKS = m.Env.PyDict_SetItem(m, aKP, aKQ, aKR)
	a = m.M
	if aKS < Pt {
		goto eX
	}
	qO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Pv = *(*int32)(unsafe.Add(a, uint32(qO)))
	if 1073741823 < Pv {
		goto eZ
	}
	Pw = Pv + -1
	*(*int32)(unsafe.Add(a, uint32(qO))) = Pw
	if Pw != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, qO)
	a = m.M
eZ:
	Px = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Px
	aKT = m.G1
	aKU = *(*int32)(unsafe.Add(a, uint32(aKT)+uint32(_consts[45])))
	qP = Fn5581(m, aKU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qP
	if qP == Px {
		k6 = j
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qP
	dG = 1
	Py = m.Env.PyTuple_FromArray(m, b+64, dG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Py
	if Py == 0 {
		k6 = dG
		goto ay
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Pz = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < Pz {
		goto e0
	}
	PA = Pz + -1
	*(*int32)(unsafe.Add(a, uint32(qQ))) = PA
	if PA != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, qQ)
	a = m.M
e0:
	i7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i7
	PB = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < PB {
		PC = i7
		goto qt
	}
	*(*int32)(unsafe.Add(a, uint32(i7))) = PB + 1
	aKV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PC = aKV
qt:
	PD = Fn5574(m, PC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = PD
	if PD == 0 {
		goto e1
	}
	qR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PE = *(*int32)(unsafe.Add(a, uint32(qR)))
	if 1073741823 < PE {
		goto e2
	}
	PF = PE + -1
	*(*int32)(unsafe.Add(a, uint32(qR))) = PF
	if PF != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, qR)
	a = m.M
e2:
	PG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = PG
	qS = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qS
	if qS == PG {
		goto e1
	}
	aKW = m.G1
	aKX = *(*int32)(unsafe.Add(a, uint32(aKW)+uint32(_consts[213])))
	aKY = m.G14
	aKZ = m.Env.PyDict_SetItem(m, qS, aKX, aKY)
	a = m.M
	if aKZ < 0 {
		k6 = dG
		goto ay
	}
	aK0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aK1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bY = Fn5583(m, aK0, aK1)
	a = m.M
	if bY == 0 {
		k6 = dG
		goto ay
	}
	PH = m.G1
	aK2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	PI = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[214])))
	aK3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aK4 = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[51])))
	aF = Fn5576(m, bY, aK2, PI, PI, aK3, aK4)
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
	aK5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	qU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aK5 == qU {
		i8 = qU
		goto qv
	}
	aK6 = m.G1
	aK7 = m.Env.PyDict_SetItemString(m, aF, aK6+88111, qU)
	a = m.M
	if aK7 < 0 {
		goto z
	}
	aK8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	i8 = aK8
qv:
	PJ = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < PJ {
		goto e4
	}
	PK = PJ + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = PK
	if PK != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
e4:
	PL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = PL
	qV = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qV
	if qV == PL {
		goto z
	}
	PM = m.G1
	aK9 = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[96])))
	aLa = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[86])))
	aLb = m.Env.PyDict_SetItem(m, qV, aK9, aLa)
	a = m.M
	if aLb < 0 {
		goto z
	}
	PN = m.G1
	aLc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLd = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[97])))
	aLe = *(*int32)(unsafe.Add(a, uint32(PN)+uint32(_consts[86])))
	aLf = m.Env.PyDict_SetItem(m, aLc, aLd, aLe)
	a = m.M
	if aLf < 0 {
		goto z
	}
	PO = m.G1
	aLg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLh = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[215])))
	aLi = *(*int32)(unsafe.Add(a, uint32(PO)+uint32(_consts[161])))
	aLj = m.Env.PyDict_SetItem(m, aLg, aLh, aLi)
	a = m.M
	if aLj < 0 {
		goto z
	}
	PP = m.G1
	aLk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLl = *(*int32)(unsafe.Add(a, uint32(PP)+uint32(_consts[216])))
	aLm = *(*int32)(unsafe.Add(a, uint32(PP)+uint32(_consts[88])))
	aLn = m.Env.PyDict_SetItem(m, aLk, aLl, aLm)
	a = m.M
	if aLn < 0 {
		goto z
	}
	aLo = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aLp = m.G9
	aLq = m.G1
	PQ = *(*int32)(unsafe.Add(a, uint32(aLq)+uint32(_consts[91])))
	PR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aLo != aLp {
		goto qw
	}
	aLr = m.Env.PyDict_SetItem(m, aF, PQ, PR)
	a = m.M
	PS = aLr
qx:
	if PS < 0 {
		goto z
	}
	qW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	PT = *(*int32)(unsafe.Add(a, uint32(qW)))
	if 1073741823 < PT {
		goto e5
	}
	PU = PT + -1
	*(*int32)(unsafe.Add(a, uint32(qW))) = PU
	if PU != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, qW)
	a = m.M
e5:
	PV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = PV
	qX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qX
	if qX == PV {
		goto a4
	}
	PW = m.G1
	aLt = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[81])))
	aLu = *(*int32)(unsafe.Add(a, uint32(PW)+uint32(_consts[82])))
	aLv = m.Env.PyDict_SetItem(m, qX, aLt, aLu)
	a = m.M
	if aLv < 0 {
		goto a4
	}
	aLw = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	aLx = m.G9
	aLy = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(aLy)+uint32(_consts[217])))
	PY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aLw != aLx {
		goto qy
	}
	aLz = m.Env.PyDict_SetItem(m, aF, PX, PY)
	a = m.M
	PZ = aLz
qz:
	if PZ < 0 {
		goto a4
	}
	qY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	P0 = *(*int32)(unsafe.Add(a, uint32(qY)))
	if 1073741823 < P0 {
		goto e6
	}
	P1 = P0 + -1
	*(*int32)(unsafe.Add(a, uint32(qY))) = P1
	if P1 != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, qY)
	a = m.M
e6:
	P2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P2
	aLB = m.G1
	aLC = *(*int32)(unsafe.Add(a, uint32(aLB)+uint32(_consts[214])))
	aLD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aLE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	qZ = Fn5579(m, bY, aLC, aLD, aF, aLE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = qZ
	if qZ == P2 {
		goto z
	}
	aLF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qZ)
	a = m.M
	P3 = m.G1
	aLG = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[1])))
	aLH = *(*int32)(unsafe.Add(a, uint32(P3)+uint32(_consts[214])))
	aLI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLJ = m.Env.PyDict_SetItem(m, aLG, aLH, aLI)
	a = m.M
	if aLJ < 0 {
		goto z
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	P4 = *(*int32)(unsafe.Add(a, uint32(q0)))
	if 1073741823 < P4 {
		goto e7
	}
	P5 = P4 + -1
	*(*int32)(unsafe.Add(a, uint32(q0))) = P5
	if P5 != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, q0)
	a = m.M
e7:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	P6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < P6 {
		goto e8
	}
	P7 = P6 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = P7
	if P7 != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
e8:
	P8 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < P8 {
		goto e9
	}
	P9 = P8 + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = P9
	if P9 != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
e9:
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Qa = *(*int32)(unsafe.Add(a, uint32(q1)))
	if 1073741823 < Qa {
		goto fa
	}
	Qb = Qa + -1
	*(*int32)(unsafe.Add(a, uint32(q1))) = Qb
	if Qb != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, q1)
	a = m.M
fa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	q2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qc = *(*int32)(unsafe.Add(a, uint32(q2)))
	if 1073741823 < Qc {
		goto fb
	}
	Qd = Qc + -1
	*(*int32)(unsafe.Add(a, uint32(q2))) = Qd
	if Qd != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, q2)
	a = m.M
fb:
	Qe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Qe
	aLK = m.G1
	aLL = *(*int32)(unsafe.Add(a, uint32(aLK)+uint32(_consts[28])))
	q3 = Fn5581(m, aLL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q3
	if q3 == Qe {
		amu = dG
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q3
	co = 1
	Qf = m.Env.PyTuple_FromArray(m, b+64, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Qf
	if Qf == 0 {
		amu = co
		goto fc
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qg = *(*int32)(unsafe.Add(a, uint32(q4)))
	if 1073741823 < Qg {
		goto fd
	}
	Qh = Qg + -1
	*(*int32)(unsafe.Add(a, uint32(q4))) = Qh
	if Qh != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, q4)
	a = m.M
fd:
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i9
	Qi = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < Qi {
		Qj = i9
		goto qA
	}
	*(*int32)(unsafe.Add(a, uint32(i9))) = Qi + 1
	aLM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qj = aLM
qA:
	aG = Fn5574(m, Qj)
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
	amv = 0
	x0 = amv
	x1 = amv
	x2 = bY
	x3 = aF
	goto e3
qw:
	aLs = m.Env.PyObject_SetItem(m, aF, PQ, PR)
	a = m.M
	PS = aLs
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
	aLA = m.Env.PyObject_SetItem(m, aF, PX, PY)
	a = m.M
	PZ = aLA
	goto qz
fc:
	hb = 0
	c = hb
	h = 219
	d = hb
	e = hb
	f = hb
	g = hb
	i = amu
	goto a
qB:
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Qk = *(*int32)(unsafe.Add(a, uint32(q5)))
	if 1073741823 < Qk {
		goto ff
	}
	Ql = Qk + -1
	*(*int32)(unsafe.Add(a, uint32(q5))) = Ql
	if Ql != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, q5)
	a = m.M
ff:
	q6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q6
	q7 = Fn5575(m, q6, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q7
	if q7 == q6 {
		goto fg
	}
	Qm = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[218])))
	Qo = 0
	aLN = *(*int32)(unsafe.Add(a, uint32(Qm)+uint32(_consts[51])))
	Q = Fn5576(m, q7, aG, Qn, Qn, Qo, aLN)
	a = m.M
	if Q == Qo {
		goto fg
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aG == q8 {
		jb = q8
		goto qC
	}
	aLO = m.G1
	aLP = m.Env.PyDict_SetItemString(m, Q, aLO+88111, q8)
	a = m.M
	if aLP < 0 {
		goto a5
	}
	aLQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jb = aLQ
qC:
	Qp = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < Qp {
		goto fh
	}
	Qq = Qp + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = Qq
	if Qq != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aLR = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aLS = m.G9
	aLT = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(aLT)+uint32(_consts[219])))
	if aLR != aLS {
		goto qD
	}
	aLU = m.Env.PyDict_SetItem(m, Q, jc, jc)
	a = m.M
	Qr = aLU
qE:
	Qs = 0
	if Qs <= Qr {
		goto qF
	}
	Qt = 0
	c = Qt
	h = 220
	d = Qt
	e = aG
	f = Q
	g = Qs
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
	amt = 0
	xV = amt
	xW = amt
	xX = aG
	xY = Q
	goto fe
qD:
	aLV = m.Env.PyObject_SetItem(m, Q, jc, jc)
	a = m.M
	Qr = aLV
	goto qE
qF:
	aLW = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aLX = m.G9
	aLY = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(aLY)+uint32(_consts[220])))
	if aLW != aLX {
		goto qG
	}
	aLZ = m.Env.PyDict_SetItem(m, Q, jd, jd)
	a = m.M
	Qu = aLZ
qH:
	Qv = 0
	if Qv <= Qu {
		goto qI
	}
	K = 221
	L = aG
	N = Q
	O = Qv
	P = co
g:
	ams = 0
	c = ams
	h = K
	d = ams
	e = L
	f = N
	g = O
	i = P
	goto a
qG:
	aL0 = m.Env.PyObject_SetItem(m, Q, jd, jd)
	a = m.M
	Qu = aL0
	goto qH
qI:
	aL1 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aL2 = m.G9
	aL3 = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(aL3)+uint32(_consts[221])))
	if aL1 != aL2 {
		goto qJ
	}
	aL4 = m.Env.PyDict_SetItem(m, Q, je, je)
	a = m.M
	Qw = aL4
qK:
	Qx = 0
	if Qx <= Qw {
		goto qL
	}
	K = 222
	L = aG
	N = Q
	O = Qx
	P = co
	goto g
qJ:
	aL5 = m.Env.PyObject_SetItem(m, Q, je, je)
	a = m.M
	Qw = aL5
	goto qK
qL:
	aL6 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aL7 = m.G9
	aL8 = m.G1
	jf = *(*int32)(unsafe.Add(a, uint32(aL8)+uint32(_consts[222])))
	if aL6 != aL7 {
		goto qM
	}
	aL9 = m.Env.PyDict_SetItem(m, Q, jf, jf)
	a = m.M
	Qy = aL9
qN:
	Qz = 0
	if Qz <= Qy {
		goto qO
	}
	K = 223
	L = aG
	N = Q
	O = Qz
	P = co
	goto g
qM:
	aMa = m.Env.PyObject_SetItem(m, Q, jf, jf)
	a = m.M
	Qy = aMa
	goto qN
qO:
	aMb = m.G1
	aMc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aMd = *(*int32)(unsafe.Add(a, uint32(aMb)+uint32(_consts[218])))
	QA = 0
	q9 = Fn5579(m, aMc, aMd, aG, Q, QA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q9
	if q9 == QA {
		goto a5
	}
	aMe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q9)
	a = m.M
	QB = m.G1
	aMf = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[1])))
	aMg = *(*int32)(unsafe.Add(a, uint32(QB)+uint32(_consts[218])))
	aMh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aMi = m.Env.PyDict_SetItem(m, aMf, aMg, aMh)
	a = m.M
	if aMi < 0 {
		goto a5
	}
	ra = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QC = *(*int32)(unsafe.Add(a, uint32(ra)))
	if 1073741823 < QC {
		goto fi
	}
	QD = QC + -1
	*(*int32)(unsafe.Add(a, uint32(ra))) = QD
	if QD != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, ra)
	a = m.M
fi:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	QE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < QE {
		goto fj
	}
	QF = QE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = QF
	if QF != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
fj:
	rb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	QG = *(*int32)(unsafe.Add(a, uint32(rb)))
	if 1073741823 < QG {
		goto fk
	}
	QH = QG + -1
	*(*int32)(unsafe.Add(a, uint32(rb))) = QH
	if QH != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, rb)
	a = m.M
fk:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	QI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < QI {
		goto fl
	}
	QJ = QI + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = QJ
	if QJ != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
fl:
	aMj = m.G1
	aMk = *(*int32)(unsafe.Add(a, uint32(aMj)+uint32(_consts[80])))
	fk = Fn5581(m, aMk)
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
	QK = m.Env.PyTuple_FromArray(m, b+64, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = QK
	if QK == 0 {
		rc = 0
		k0 = rc
		k1 = rc
		k2 = fk
		k3 = rc
		k4 = bl
		goto a6
	}
	QL = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < QL {
		goto fm
	}
	QM = QL + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = QM
	if QM != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
fm:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	QN = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < QN {
		goto qQ
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = QN + 1
qQ:
	ay = Fn5574(m, dH)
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
	QO = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < QO {
		goto fn
	}
	QP = QO + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = QP
	if QP != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
fn:
	a4 = Fn5575(m, 0, ay)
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
	QQ = m.G1
	QR = *(*int32)(unsafe.Add(a, uint32(QQ)+uint32(_consts[223])))
	QS = 0
	aMl = *(*int32)(unsafe.Add(a, uint32(QQ)+uint32(_consts[51])))
	re = Fn5576(m, a4, ay, QR, QR, QS, aMl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = re
	if re == QS {
		goto q
	}
	rf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ay == rf {
		ji = rf
		goto qR
	}
	aMm = m.G1
	aMn = m.Env.PyDict_SetItemString(m, re, aMm+88111, rf)
	a = m.M
	if aMn < 0 {
		goto q
	}
	aMo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ji = aMo
qR:
	QT = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < QT {
		goto fo
	}
	QU = QT + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = QU
	if QU != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
fo:
	QV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = QV
	rg = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rg
	if rg == QV {
		goto q
	}
	QW = m.G1
	aMp = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[224])))
	aMq = *(*int32)(unsafe.Add(a, uint32(QW)+uint32(_consts[86])))
	aMr = m.Env.PyDict_SetItem(m, rg, aMp, aMq)
	a = m.M
	if aMr < 0 {
		goto q
	}
	QX = m.G1
	aMs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aMt = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[225])))
	aMu = *(*int32)(unsafe.Add(a, uint32(QX)+uint32(_consts[226])))
	aMv = m.Env.PyDict_SetItem(m, aMs, aMt, aMu)
	a = m.M
	if aMv < 0 {
		goto q
	}
	QY = m.G1
	aMw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aMx = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[227])))
	aMy = *(*int32)(unsafe.Add(a, uint32(QY)+uint32(_consts[86])))
	aMz = m.Env.PyDict_SetItem(m, aMw, aMx, aMy)
	a = m.M
	if aMz < 0 {
		goto q
	}
	QZ = m.G1
	aMA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aMB = *(*int32)(unsafe.Add(a, uint32(QZ)+uint32(_consts[228])))
	aMC = *(*int32)(unsafe.Add(a, uint32(QZ)+uint32(_consts[123])))
	aMD = m.Env.PyDict_SetItem(m, aMA, aMB, aMC)
	a = m.M
	if aMD < 0 {
		goto q
	}
	Q0 = m.G1
	aME = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aMF = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[229])))
	aMG = *(*int32)(unsafe.Add(a, uint32(Q0)+uint32(_consts[123])))
	aMH = m.Env.PyDict_SetItem(m, aME, aMF, aMG)
	a = m.M
	if aMH < 0 {
		goto q
	}
	rh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aMI = *(*int32)(unsafe.Add(a, uint32(rh)+4))
	aMJ = m.G9
	aMK = m.G1
	Q1 = *(*int32)(unsafe.Add(a, uint32(aMK)+uint32(_consts[91])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aMI != aMJ {
		goto qS
	}
	aML = m.Env.PyDict_SetItem(m, rh, Q1, Q2)
	a = m.M
	Q3 = aML
qT:
	if Q3 < 0 {
		goto q
	}
	ri = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Q4 = *(*int32)(unsafe.Add(a, uint32(ri)))
	if 1073741823 < Q4 {
		goto fp
	}
	Q5 = Q4 + -1
	*(*int32)(unsafe.Add(a, uint32(ri))) = Q5
	if Q5 != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, ri)
	a = m.M
fp:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	rj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aMN = *(*int32)(unsafe.Add(a, uint32(rj)+4))
	aMO = m.G9
	aMP = m.G1
	Q6 = *(*int32)(unsafe.Add(a, uint32(aMP)+uint32(_consts[224])))
	if aMN != aMO {
		goto qU
	}
	aMQ = m.G5
	aMR = m.Env.PyDict_SetItem(m, rj, Q6, aMQ)
	a = m.M
	Q7 = aMR
qV:
	Q8 = 0
	if Q8 <= Q7 {
		goto qW
	}
	K = 227
	L = a4
	N = ay
	O = Q8
	P = bl
	goto g
q:
	amr = 0
	k0 = amr
	k1 = amr
	k2 = a4
	k3 = ay
	k4 = bl
	goto a6
qS:
	aMM = m.Env.PyObject_SetItem(m, rh, Q1, Q2)
	a = m.M
	Q3 = aMM
	goto qT
qU:
	aMS = m.G5
	aMT = m.Env.PyObject_SetItem(m, rj, Q6, aMS)
	a = m.M
	Q7 = aMT
	goto qV
qW:
	rk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aMU = *(*int32)(unsafe.Add(a, uint32(rk)+4))
	aMV = m.G9
	aMW = m.G1
	Q9 = *(*int32)(unsafe.Add(a, uint32(aMW)+uint32(_consts[225])))
	if aMU != aMV {
		goto qX
	}
	aMX = m.G5
	aMY = m.Env.PyDict_SetItem(m, rk, Q9, aMX)
	a = m.M
	Ra = aMY
qY:
	Rb = 0
	if Rb <= Ra {
		goto qZ
	}
	K = 228
	L = a4
	N = ay
	O = Rb
	P = bl
	goto g
qX:
	aMZ = m.G5
	aM0 = m.Env.PyObject_SetItem(m, rk, Q9, aMZ)
	a = m.M
	Ra = aM0
	goto qY
qZ:
	rl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aM1 = *(*int32)(unsafe.Add(a, uint32(rl)+4))
	aM2 = m.G9
	aM3 = m.G1
	Rc = *(*int32)(unsafe.Add(a, uint32(aM3)+uint32(_consts[227])))
	if aM1 != aM2 {
		goto q0
	}
	aM4 = m.G5
	aM5 = m.Env.PyDict_SetItem(m, rl, Rc, aM4)
	a = m.M
	Rd = aM5
q1:
	Re = 0
	if Re <= Rd {
		goto q2
	}
	K = 229
	L = a4
	N = ay
	O = Re
	P = bl
	goto g
q0:
	aM6 = m.G5
	aM7 = m.Env.PyObject_SetItem(m, rl, Rc, aM6)
	a = m.M
	Rd = aM7
	goto q1
q2:
	rm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aM8 = *(*int32)(unsafe.Add(a, uint32(rm)+4))
	aM9 = m.G9
	aNa = m.G1
	Rf = *(*int32)(unsafe.Add(a, uint32(aNa)+uint32(_consts[228])))
	if aM8 != aM9 {
		goto q3
	}
	aNb = m.G5
	aNc = m.Env.PyDict_SetItem(m, rm, Rf, aNb)
	a = m.M
	Rg = aNc
q4:
	Rh = 0
	if Rh <= Rg {
		goto q5
	}
	K = 230
	L = a4
	N = ay
	O = Rh
	P = bl
	goto g
q3:
	aNd = m.G5
	aNe = m.Env.PyObject_SetItem(m, rm, Rf, aNd)
	a = m.M
	Rg = aNe
	goto q4
q5:
	rn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aNf = *(*int32)(unsafe.Add(a, uint32(rn)+4))
	aNg = m.G9
	aNh = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(aNh)+uint32(_consts[229])))
	if aNf != aNg {
		goto q6
	}
	aNi = m.G5
	aNj = m.Env.PyDict_SetItem(m, rn, Ri, aNi)
	a = m.M
	Rj = aNj
q7:
	Rk = 0
	if Rk <= Rj {
		goto q8
	}
	K = 231
	L = a4
	N = ay
	O = Rk
	P = bl
	goto g
q6:
	aNk = m.G5
	aNl = m.Env.PyObject_SetItem(m, rn, Ri, aNk)
	a = m.M
	Rj = aNl
	goto q7
q8:
	aNm = m.G1
	aNn = *(*int32)(unsafe.Add(a, uint32(aNm)+uint32(_consts[223])))
	aNo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Rl = 0
	ro = Fn5579(m, a4, aNn, ay, aNo, Rl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ro
	if ro == Rl {
		goto q
	}
	aNp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ro)
	a = m.M
	Rm = m.G1
	aNq = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[1])))
	aNr = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[223])))
	aNs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aNt = m.Env.PyDict_SetItem(m, aNq, aNr, aNs)
	a = m.M
	if aNt < 0 {
		goto q
	}
	rp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Rn = *(*int32)(unsafe.Add(a, uint32(rp)))
	if 1073741823 < Rn {
		goto fq
	}
	Ro = Rn + -1
	*(*int32)(unsafe.Add(a, uint32(rp))) = Ro
	if Ro != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, rp)
	a = m.M
fq:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	rq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Rp = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 1073741823 < Rp {
		goto fr
	}
	Rq = Rp + -1
	*(*int32)(unsafe.Add(a, uint32(rq))) = Rq
	if Rq != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, rq)
	a = m.M
fr:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Rr = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Rr {
		goto fs
	}
	Rs = Rr + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Rs
	if Rs != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
fs:
	Rt = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Rt {
		goto ft
	}
	Ru = Rt + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = Ru
	if Ru != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ft:
	aNu = m.G1
	aNv = *(*int32)(unsafe.Add(a, uint32(aNu)+uint32(_consts[80])))
	fl = Fn5581(m, aNv)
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
	Rv = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < Rv {
		goto fu
	}
	Rw = Rv + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = Rw
	if Rw != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
fu:
	Rx = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < Rx {
		goto ra
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = Rx + 1
ra:
	Ry = Fn5574(m, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ry
	if Ry == 0 {
		Rz = 0
		cC = Rz
		cD = Rz
		cE = aq
		cF = aq
		cG = al
		goto L
	}
	RA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < RA {
		goto fv
	}
	RB = RA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = RB
	if RB != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
fv:
	aNw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = Fn5575(m, 0, aNw)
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
	RC = m.G1
	aNx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	RD = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[230])))
	RE = 0
	aNy = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[51])))
	rt = Fn5576(m, ad, aNx, RD, RD, RE, aNy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rt
	if rt == RE {
		goto fw
	}
	aNz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aNz == aq {
		goto rb
	}
	aNA = m.G1
	aNB = m.Env.PyDict_SetItemString(m, rt, aNA+88111, aq)
	a = m.M
	if aNB < 0 {
		goto fw
	}
rb:
	RF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < RF {
		goto fx
	}
	RG = RF + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = RG
	if RG != 0 {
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
	amq = 0
	cC = amq
	cD = amq
	cE = aq
	cF = ad
	cG = al
	goto L
rc:
	RH = m.G1
	aNC = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[129])))
	aND = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[231])))
	aNE = m.Env.PyDict_SetItem(m, bm, aNC, aND)
	a = m.M
	if aNE < 0 {
		goto ak
	}
	RI = m.G1
	aNF = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[196])))
	aNG = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[161])))
	aNH = m.Env.PyDict_SetItem(m, bm, aNF, aNG)
	a = m.M
	if aNH < 0 {
		goto ak
	}
	RJ = m.G1
	aNI = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[189])))
	aNJ = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[232])))
	aNK = m.Env.PyDict_SetItem(m, bm, aNI, aNJ)
	a = m.M
	if aNK < 0 {
		goto ak
	}
	RK = m.G1
	aNL = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[233])))
	aNM = *(*int32)(unsafe.Add(a, uint32(RK)+uint32(_consts[234])))
	aNN = m.Env.PyDict_SetItem(m, bm, aNL, aNM)
	a = m.M
	if aNN < 0 {
		goto ak
	}
	rv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aNO = *(*int32)(unsafe.Add(a, uint32(rv)+4))
	aNP = m.G9
	aNQ = m.G1
	RL = *(*int32)(unsafe.Add(a, uint32(aNQ)+uint32(_consts[91])))
	if aNO != aNP {
		goto rd
	}
	aNR = m.Env.PyDict_SetItem(m, rv, RL, bm)
	a = m.M
	RM = aNR
re:
	if RM < 0 {
		goto ak
	}
	RN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < RN {
		goto fy
	}
	RO = RN + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = RO
	if RO != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
fy:
	jk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jk
	jl = 235
	aNT = m.G1
	aNU = *(*int32)(unsafe.Add(a, uint32(aNT)+uint32(_consts[41])))
	fm = Fn5581(m, aNU)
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
	amp = 0
	cC = amp
	cD = amp
	cE = bm
	cF = ad
	cG = al
	goto L
rd:
	aNS = m.Env.PyObject_SetItem(m, rv, RL, bm)
	a = m.M
	RM = aNS
	goto re
rf:
	aNV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aNV
	aNW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aNW
	RP = m.G1
	aNX = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aNX
	dI = *(*int32)(unsafe.Add(a, uint32(RP)+uint32(_consts[199])))
	if dI == 0 {
		hf = fm
		hg = jl
		hh = jk
		hi = ad
		hj = al
		goto ai
	}
	RQ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < RQ {
		goto rg
	}
	*(*int32)(unsafe.Add(a, uint32(dI))) = RQ + 1
rg:
	dJ = m.Env.PyObject_Vectorcall(m, fm, b+68, int32(-2147483648), dI)
	a = m.M
	aNY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5561(m, aNY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	RR = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < RR {
		goto fz
	}
	RS = RR + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = RS
	if RS != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
fz:
	RT = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < RT {
		goto fA
	}
	RU = RT + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = RU
	if RU != 0 {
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
	aNZ = *(*int32)(unsafe.Add(a, uint32(rw)+4))
	aN0 = m.G9
	aN1 = m.G1
	RV = *(*int32)(unsafe.Add(a, uint32(aN1)+uint32(_consts[129])))
	if aNZ != aN0 {
		goto rh
	}
	aN2 = m.Env.PyDict_SetItem(m, rw, RV, dJ)
	a = m.M
	RW = aN2
ri:
	if 0 <= RW {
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
	aN3 = m.Env.PyObject_SetItem(m, rw, RV, dJ)
	a = m.M
	RW = aN3
	goto ri
rj:
	RX = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < RX {
		goto fB
	}
	RY = RX + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = RY
	if RY != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
fB:
	ry = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aN4 = *(*int32)(unsafe.Add(a, uint32(ry)+4))
	aN5 = m.G9
	aN6 = m.G1
	RZ = *(*int32)(unsafe.Add(a, uint32(aN6)+uint32(_consts[196])))
	if aN4 != aN5 {
		goto rk
	}
	aN7 = m.G5
	aN8 = m.Env.PyDict_SetItem(m, ry, RZ, aN7)
	a = m.M
	R0 = aN8
rl:
	R1 = 0
	if R1 <= R0 {
		goto rm
	}
	D = 236
	E = R1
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
	aN9 = m.G5
	aOa = m.Env.PyObject_SetItem(m, ry, RZ, aN9)
	a = m.M
	R0 = aOa
	goto rl
rm:
	rz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aOb = *(*int32)(unsafe.Add(a, uint32(rz)+4))
	aOc = m.G9
	aOd = m.G1
	R2 = *(*int32)(unsafe.Add(a, uint32(aOd)+uint32(_consts[189])))
	if aOb != aOc {
		goto rn
	}
	aOe = m.G5
	aOf = m.Env.PyDict_SetItem(m, rz, R2, aOe)
	a = m.M
	R3 = aOf
ro:
	R4 = 0
	if R4 <= R3 {
		goto rp
	}
	D = 237
	E = R4
	F = ad
	G = al
	goto f
rn:
	aOg = m.G5
	aOh = m.Env.PyObject_SetItem(m, rz, R2, aOg)
	a = m.M
	R3 = aOh
	goto ro
rp:
	rA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aOi = *(*int32)(unsafe.Add(a, uint32(rA)+4))
	aOj = m.G9
	aOk = m.G1
	R5 = *(*int32)(unsafe.Add(a, uint32(aOk)+uint32(_consts[233])))
	if aOi != aOj {
		goto rq
	}
	aOl = m.G5
	aOm = m.Env.PyDict_SetItem(m, rA, R5, aOl)
	a = m.M
	R6 = aOm
rr:
	R7 = 0
	if R7 <= R6 {
		goto rs
	}
	D = 238
	E = R7
	F = ad
	G = al
	goto f
rq:
	aOn = m.G5
	aOo = m.Env.PyObject_SetItem(m, rA, R5, aOn)
	a = m.M
	R6 = aOo
	goto rr
rs:
	aOp = m.G1
	aOq = *(*int32)(unsafe.Add(a, uint32(aOp)+uint32(_consts[230])))
	aOr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aOs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dK = Fn5579(m, ad, aOq, aOr, aOs, 0)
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
	aOt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dK)
	a = m.M
	R8 = m.G1
	aOu = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[1])))
	aOv = *(*int32)(unsafe.Add(a, uint32(R8)+uint32(_consts[230])))
	aOw = m.Env.PyDict_SetItem(m, aOu, aOv, dK)
	a = m.M
	if !(0 <= aOw) {
		R9 = 0
		cC = R9
		cD = R9
		cE = dK
		cF = ad
		cG = al
		goto L
	}
	Sa = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < Sa {
		goto fC
	}
	Sb = Sa + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = Sb
	if Sb != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
fC:
	rB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Sc = *(*int32)(unsafe.Add(a, uint32(rB)))
	if 1073741823 < Sc {
		goto fD
	}
	Sd = Sc + -1
	*(*int32)(unsafe.Add(a, uint32(rB))) = Sd
	if Sd != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, rB)
	a = m.M
fD:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Se = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Se {
		goto fE
	}
	Sf = Se + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = Sf
	if Sf != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
fE:
	rC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Sg = *(*int32)(unsafe.Add(a, uint32(rC)))
	if 1073741823 < Sg {
		goto fF
	}
	Sh = Sg + -1
	*(*int32)(unsafe.Add(a, uint32(rC))) = Sh
	if Sh != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, rC)
	a = m.M
fF:
	Si = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Si
	aOx = m.G1
	aOy = *(*int32)(unsafe.Add(a, uint32(aOx)+uint32(_consts[80])))
	rD = Fn5581(m, aOy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rD
	if rD == Si {
		amo = al
		goto fG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rD
	R = 1
	a5 = m.Env.PyTuple_FromArray(m, b+64, R)
	a = m.M
	if a5 == 0 {
		amo = R
		goto fG
	}
	rE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Sj = *(*int32)(unsafe.Add(a, uint32(rE)))
	if 1073741823 < Sj {
		goto fH
	}
	Sk = Sj + -1
	*(*int32)(unsafe.Add(a, uint32(rE))) = Sk
	if Sk != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, rE)
	a = m.M
fH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a5
	Sl = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Sl {
		Sm = a5
		goto rt
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = Sl + 1
	aOz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Sm = aOz
rt:
	Sn = Fn5574(m, Sm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Sn
	if Sn == 0 {
		goto a8
	}
	rF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	So = *(*int32)(unsafe.Add(a, uint32(rF)))
	if 1073741823 < So {
		goto fI
	}
	Sp = So + -1
	*(*int32)(unsafe.Add(a, uint32(rF))) = Sp
	if Sp != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, rF)
	a = m.M
fI:
	rG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rG
	aOA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	rH = Fn5575(m, rG, aOA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rH
	if rH == rG {
		goto a8
	}
	Sq = m.G1
	aOB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Sr = *(*int32)(unsafe.Add(a, uint32(Sq)+uint32(_consts[236])))
	Ss = 0
	aOC = *(*int32)(unsafe.Add(a, uint32(Sq)+uint32(_consts[51])))
	l = Fn5576(m, rH, aOB, Sr, Sr, Ss, aOC)
	a = m.M
	if l == Ss {
		goto a8
	}
	aOD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aOD == a5 {
		goto fJ
	}
	aOE = m.G1
	aOF = m.Env.PyDict_SetItemString(m, l, aOE+88111, a5)
	a = m.M
	if 0 <= aOF {
		goto fJ
	}
	St = 0
	eG = St
	eH = St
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
	eK = amo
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
	Su = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Su {
		goto fK
	}
	Sv = Su + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = Sv
	if Sv != 0 {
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
	Sw = m.G1
	aOG = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[97])))
	aOH = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[86])))
	aOI = m.Env.PyDict_SetItem(m, ae, aOG, aOH)
	a = m.M
	if aOI < 0 {
		goto M
	}
	Sx = m.G1
	aOJ = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[179])))
	aOK = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[123])))
	aOL = m.Env.PyDict_SetItem(m, ae, aOJ, aOK)
	a = m.M
	if aOL < 0 {
		goto M
	}
	Sy = m.G1
	aOM = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[47])))
	aON = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[123])))
	aOO = m.Env.PyDict_SetItem(m, ae, aOM, aON)
	a = m.M
	if aOO < 0 {
		goto M
	}
	Sz = m.G1
	aOP = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[227])))
	aOQ = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[86])))
	aOR = m.Env.PyDict_SetItem(m, ae, aOP, aOQ)
	a = m.M
	if aOR < 0 {
		goto M
	}
	SA = m.G1
	aOS = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[228])))
	aOT = *(*int32)(unsafe.Add(a, uint32(SA)+uint32(_consts[123])))
	aOU = m.Env.PyDict_SetItem(m, ae, aOS, aOT)
	a = m.M
	if aOU < 0 {
		goto M
	}
	SB = m.G1
	aOV = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[229])))
	aOW = *(*int32)(unsafe.Add(a, uint32(SB)+uint32(_consts[123])))
	aOX = m.Env.PyDict_SetItem(m, ae, aOV, aOW)
	a = m.M
	if aOX < 0 {
		goto M
	}
	SC = m.G1
	aOY = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[129])))
	aOZ = *(*int32)(unsafe.Add(a, uint32(SC)+uint32(_consts[231])))
	aO0 = m.Env.PyDict_SetItem(m, ae, aOY, aOZ)
	a = m.M
	if aO0 < 0 {
		goto M
	}
	SD = m.G1
	aO1 = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[196])))
	aO2 = *(*int32)(unsafe.Add(a, uint32(SD)+uint32(_consts[161])))
	aO3 = m.Env.PyDict_SetItem(m, ae, aO1, aO2)
	a = m.M
	if aO3 < 0 {
		goto az
	}
	SE = m.G1
	aO4 = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[189])))
	aO5 = *(*int32)(unsafe.Add(a, uint32(SE)+uint32(_consts[232])))
	aO6 = m.Env.PyDict_SetItem(m, ae, aO4, aO5)
	a = m.M
	if aO6 < 0 {
		goto az
	}
	SF = m.G1
	aO7 = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[237])))
	aO8 = *(*int32)(unsafe.Add(a, uint32(SF)+uint32(_consts[238])))
	aO9 = m.Env.PyDict_SetItem(m, ae, aO7, aO8)
	a = m.M
	if aO9 < 0 {
		goto az
	}
	aPa = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aPb = m.G9
	aPc = m.G1
	SG = *(*int32)(unsafe.Add(a, uint32(aPc)+uint32(_consts[91])))
	if aPa != aPb {
		goto ru
	}
	aPd = m.Env.PyDict_SetItem(m, l, SG, ae)
	a = m.M
	SH = aPd
rv:
	if SH < 0 {
		goto az
	}
	SI = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < SI {
		goto fL
	}
	SJ = SI + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = SJ
	if SJ != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
fL:
	aPf = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aPg = m.G9
	aPh = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(aPh)+uint32(_consts[97])))
	if aPf != aPg {
		goto rw
	}
	aPi = m.G5
	aPj = m.Env.PyDict_SetItem(m, l, SK, aPi)
	a = m.M
	SL = aPj
rx:
	SM = 0
	if SM <= SL {
		goto ry
	}
	D = 242
	E = l
	F = SM
	G = R
	goto f
M:
	amn = 0
	eG = amn
	eH = amn
	eI = l
	eJ = ae
	eK = R
	goto X
az:
	amm = 0
	eG = amm
	eH = amm
	eI = l
	eJ = ae
	eK = R
	goto X
ru:
	aPe = m.Env.PyObject_SetItem(m, l, SG, ae)
	a = m.M
	SH = aPe
	goto rv
rw:
	aPk = m.G5
	aPl = m.Env.PyObject_SetItem(m, l, SK, aPk)
	a = m.M
	SL = aPl
	goto rx
ry:
	aPm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aPn = m.G9
	aPo = m.G1
	SN = *(*int32)(unsafe.Add(a, uint32(aPo)+uint32(_consts[179])))
	if aPm != aPn {
		goto rz
	}
	aPp = m.G5
	aPq = m.Env.PyDict_SetItem(m, l, SN, aPp)
	a = m.M
	SO = aPq
rA:
	SP = 0
	if SP <= SO {
		goto rB
	}
	D = 243
	E = l
	F = SP
	G = R
	goto f
rz:
	aPr = m.G5
	aPs = m.Env.PyObject_SetItem(m, l, SN, aPr)
	a = m.M
	SO = aPs
	goto rA
rB:
	aPt = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aPu = m.G9
	aPv = m.G1
	SQ = *(*int32)(unsafe.Add(a, uint32(aPv)+uint32(_consts[47])))
	if aPt != aPu {
		goto rC
	}
	aPw = m.G5
	aPx = m.Env.PyDict_SetItem(m, l, SQ, aPw)
	a = m.M
	SR = aPx
rD:
	SS = 0
	if SS <= SR {
		goto rE
	}
	D = 244
	E = l
	F = SS
	G = R
	goto f
rC:
	aPy = m.G5
	aPz = m.Env.PyObject_SetItem(m, l, SQ, aPy)
	a = m.M
	SR = aPz
	goto rD
rE:
	aPA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aPB = m.G9
	aPC = m.G1
	ST = *(*int32)(unsafe.Add(a, uint32(aPC)+uint32(_consts[227])))
	if aPA != aPB {
		goto rF
	}
	aPD = m.G5
	aPE = m.Env.PyDict_SetItem(m, l, ST, aPD)
	a = m.M
	SU = aPE
rG:
	SV = 0
	if SV <= SU {
		goto rH
	}
	D = 246
	E = l
	F = SV
	G = R
	goto f
rF:
	aPF = m.G5
	aPG = m.Env.PyObject_SetItem(m, l, ST, aPF)
	a = m.M
	SU = aPG
	goto rG
rH:
	aPH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aPI = m.G9
	aPJ = m.G1
	SW = *(*int32)(unsafe.Add(a, uint32(aPJ)+uint32(_consts[228])))
	if aPH != aPI {
		goto rI
	}
	aPK = m.G5
	aPL = m.Env.PyDict_SetItem(m, l, SW, aPK)
	a = m.M
	SX = aPL
rJ:
	SY = 0
	if SY <= SX {
		goto rK
	}
	D = 247
	E = l
	F = SY
	G = R
	goto f
rI:
	aPM = m.G5
	aPN = m.Env.PyObject_SetItem(m, l, SW, aPM)
	a = m.M
	SX = aPN
	goto rJ
rK:
	aPO = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aPP = m.G9
	aPQ = m.G1
	SZ = *(*int32)(unsafe.Add(a, uint32(aPQ)+uint32(_consts[229])))
	if aPO != aPP {
		goto rL
	}
	aPR = m.G5
	aPS = m.Env.PyDict_SetItem(m, l, SZ, aPR)
	a = m.M
	S0 = aPS
rM:
	rJ = 0
	if rJ <= S0 {
		goto rN
	}
	D = 248
	E = l
	F = rJ
	G = R
	goto f
rL:
	aPT = m.G5
	aPU = m.Env.PyObject_SetItem(m, l, SZ, aPT)
	a = m.M
	S0 = aPU
	goto rM
rN:
	jn = 249
	aPV = m.G1
	aPW = *(*int32)(unsafe.Add(a, uint32(aPV)+uint32(_consts[41])))
	fn = Fn5581(m, aPW)
	a = m.M
	if fn == 0 {
		g7 = jn
		g8 = l
		g9 = rJ
		ha = R
		goto al
	}
	aPX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aPX
	rK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rK
	S1 = m.G1
	aPY = *(*int32)(unsafe.Add(a, uint32(S1)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aPY
	gz = *(*int32)(unsafe.Add(a, uint32(S1)+uint32(_consts[199])))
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
	S2 = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < S2 {
		S3 = gz
		goto rP
	}
	*(*int32)(unsafe.Add(a, uint32(gz))) = S2 + 1
	aPZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S3 = aPZ
rP:
	dL = m.Env.PyObject_Vectorcall(m, fn, b+68, int32(-2147483648), S3)
	a = m.M
	rL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	S4 = *(*int32)(unsafe.Add(a, uint32(rL)))
	if 1073741823 < S4 {
		goto fM
	}
	S5 = S4 + -1
	*(*int32)(unsafe.Add(a, uint32(rL))) = S5
	if S5 != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, rL)
	a = m.M
fM:
	S6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S6
	S7 = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < S7 {
		goto fN
	}
	S8 = S7 + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = S8
	if S8 != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
fN:
	if dL == 0 {
		n = rK
		o = jn
		p = S6
		q = l
		r = R
		goto d
	}
	aP0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP1 = m.G9
	aP2 = m.G1
	S9 = *(*int32)(unsafe.Add(a, uint32(aP2)+uint32(_consts[129])))
	if aP0 != aP1 {
		goto rQ
	}
	aP3 = m.Env.PyDict_SetItem(m, l, S9, dL)
	a = m.M
	Ta = aP3
rR:
	if 0 <= Ta {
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
	aP4 = m.Env.PyObject_SetItem(m, l, S9, dL)
	a = m.M
	Ta = aP4
	goto rR
rS:
	Tb = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < Tb {
		goto fO
	}
	Tc = Tb + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = Tc
	if Tc != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
fO:
	aP5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aP6 = m.G9
	aP7 = m.G1
	Td = *(*int32)(unsafe.Add(a, uint32(aP7)+uint32(_consts[196])))
	if aP5 != aP6 {
		goto rT
	}
	aP8 = m.G5
	aP9 = m.Env.PyDict_SetItem(m, l, Td, aP8)
	a = m.M
	Te = aP9
rU:
	Tf = 0
	if Tf <= Te {
		goto rV
	}
	D = 250
	E = l
	F = Tf
	G = R
	goto f
rT:
	aQa = m.G5
	aQb = m.Env.PyObject_SetItem(m, l, Td, aQa)
	a = m.M
	Te = aQb
	goto rU
rV:
	aQc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQd = m.G9
	aQe = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(aQe)+uint32(_consts[189])))
	if aQc != aQd {
		goto rW
	}
	aQf = m.G5
	aQg = m.Env.PyDict_SetItem(m, l, Tg, aQf)
	a = m.M
	Th = aQg
rX:
	Ti = 0
	if Ti <= Th {
		goto rY
	}
	D = 251
	E = l
	F = Ti
	G = R
	goto f
rW:
	aQh = m.G5
	aQi = m.Env.PyObject_SetItem(m, l, Tg, aQh)
	a = m.M
	Th = aQi
	goto rX
rY:
	aQj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQk = m.G9
	aQl = m.G1
	Tj = *(*int32)(unsafe.Add(a, uint32(aQl)+uint32(_consts[237])))
	if aQj != aQk {
		goto rZ
	}
	aQm = m.G5
	aQn = m.Env.PyDict_SetItem(m, l, Tj, aQm)
	a = m.M
	Tk = aQn
r0:
	Tl = 0
	if Tl <= Tk {
		goto r1
	}
	D = 253
	E = l
	F = Tl
	G = R
	goto f
rZ:
	aQo = m.G5
	aQp = m.Env.PyObject_SetItem(m, l, Tj, aQo)
	a = m.M
	Tk = aQp
	goto r0
r1:
	aQq = m.G1
	aQr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQs = *(*int32)(unsafe.Add(a, uint32(aQq)+uint32(_consts[236])))
	aQt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dM = Fn5579(m, aQr, aQs, aQt, l, 0)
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
	aQu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dM)
	a = m.M
	Tm = m.G1
	aQv = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[1])))
	aQw = *(*int32)(unsafe.Add(a, uint32(Tm)+uint32(_consts[236])))
	aQx = m.Env.PyDict_SetItem(m, aQv, aQw, dM)
	a = m.M
	if !(0 <= aQx) {
		Tn = 0
		eG = Tn
		eH = Tn
		eI = l
		eJ = dM
		eK = R
		goto X
	}
	To = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < To {
		goto fP
	}
	Tp = To + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = Tp
	if Tp != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
fP:
	Tq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Tq {
		goto fQ
	}
	Tr = Tq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Tr
	if Tr != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
fQ:
	rO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ts = *(*int32)(unsafe.Add(a, uint32(rO)))
	if 1073741823 < Ts {
		goto fR
	}
	Tt = Ts + -1
	*(*int32)(unsafe.Add(a, uint32(rO))) = Tt
	if Tt != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, rO)
	a = m.M
fR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	rP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Tu = *(*int32)(unsafe.Add(a, uint32(rP)))
	if 1073741823 < Tu {
		goto fS
	}
	Tv = Tu + -1
	*(*int32)(unsafe.Add(a, uint32(rP))) = Tv
	if Tv != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, rP)
	a = m.M
fS:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aQy = m.G1
	aQz = *(*int32)(unsafe.Add(a, uint32(aQy)+uint32(_consts[236])))
	rQ = Fn5581(m, aQz)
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
	Tw = m.Env.PyTuple_FromArray(m, b+64, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Tw
	if Tw == 0 {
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
	Tx = *(*int32)(unsafe.Add(a, uint32(rR)))
	if 1073741823 < Tx {
		goto fT
	}
	Ty = Tx + -1
	*(*int32)(unsafe.Add(a, uint32(rR))) = Ty
	if Ty != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, rR)
	a = m.M
fT:
	jo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jo
	Tz = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < Tz {
		TA = jo
		goto r2
	}
	*(*int32)(unsafe.Add(a, uint32(jo))) = Tz + 1
	aQA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	TA = aQA
r2:
	aH = Fn5574(m, TA)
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
	TB = *(*int32)(unsafe.Add(a, uint32(rS)))
	if 1073741823 < TB {
		goto fV
	}
	TC = TB + -1
	*(*int32)(unsafe.Add(a, uint32(rS))) = TC
	if TC != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, rS)
	a = m.M
fV:
	rT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rT
	rU = Fn5575(m, rT, aH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = rU
	if rU == rT {
		goto fW
	}
	TD = m.G1
	TE = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[239])))
	TF = 0
	aQB = *(*int32)(unsafe.Add(a, uint32(TD)+uint32(_consts[51])))
	am = Fn5576(m, rU, aH, TE, TE, TF, aQB)
	a = m.M
	if am == TF {
		goto fW
	}
	rV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aH == rV {
		jq = rV
		goto r4
	}
	aQC = m.G1
	aQD = m.Env.PyDict_SetItemString(m, am, aQC+88111, rV)
	a = m.M
	if aQD < 0 {
		goto N
	}
	aQE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jq = aQE
r4:
	TG = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < TG {
		goto fX
	}
	TH = TG + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = TH
	if TH != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
fX:
	TI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = TI
	rW = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rW
	if rW == TI {
		goto N
	}
	TJ = m.G1
	aQF = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[85])))
	aQG = *(*int32)(unsafe.Add(a, uint32(TJ)+uint32(_consts[58])))
	aQH = m.Env.PyDict_SetItem(m, rW, aQF, aQG)
	a = m.M
	if aQH < 0 {
		goto N
	}
	TK = m.G1
	aQI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQJ = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[240])))
	aQK = *(*int32)(unsafe.Add(a, uint32(TK)+uint32(_consts[218])))
	aQL = m.Env.PyDict_SetItem(m, aQI, aQJ, aQK)
	a = m.M
	if aQL < 0 {
		goto N
	}
	aQM = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aQN = m.G9
	aQO = m.G1
	TL = *(*int32)(unsafe.Add(a, uint32(aQO)+uint32(_consts[91])))
	TM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQM != aQN {
		goto r5
	}
	aQP = m.Env.PyDict_SetItem(m, am, TL, TM)
	a = m.M
	TN = aQP
r6:
	if TN < 0 {
		goto N
	}
	rX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TO = *(*int32)(unsafe.Add(a, uint32(rX)))
	if 1073741823 < TO {
		goto fY
	}
	TP = TO + -1
	*(*int32)(unsafe.Add(a, uint32(rX))) = TP
	if TP != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, rX)
	a = m.M
fY:
	TQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = TQ
	aQR = m.G1
	aQS = *(*int32)(unsafe.Add(a, uint32(aQR)+uint32(_consts[41])))
	rY = Fn5581(m, aQS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = rY
	jr = 258
	if rY == TQ {
		g7 = jr
		g8 = aH
		g9 = am
		ha = cp
		goto al
	}
	js = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = js
	TR = m.G1
	aQT = *(*int32)(unsafe.Add(a, uint32(TR)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQT
	dN = *(*int32)(unsafe.Add(a, uint32(TR)+uint32(_consts[114])))
	if dN == js {
		lf = js
		lg = jr
		lh = aH
		li = am
		lj = cp
		goto a0
	}
	TS = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < TS {
		TT = rY
		goto r7
	}
	*(*int32)(unsafe.Add(a, uint32(dN))) = TS + 1
	aQU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	TT = aQU
r7:
	aQV = m.Env.PyObject_Vectorcall(m, TT, b+68, int32(-2147483648), dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aQV
	TU = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < TU {
		goto fZ
	}
	TV = TU + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = TV
	if TV != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
fZ:
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	TW = *(*int32)(unsafe.Add(a, uint32(rZ)))
	if 1073741823 < TW {
		goto f0
	}
	TX = TW + -1
	*(*int32)(unsafe.Add(a, uint32(rZ))) = TX
	if TX != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, rZ)
	a = m.M
f0:
	TY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = TY
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if r0 == TY {
		lf = js
		lg = jr
		lh = aH
		li = am
		lj = cp
		goto a0
	}
	aQW = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aQX = m.G9
	aQY = m.G1
	TZ = *(*int32)(unsafe.Add(a, uint32(aQY)+uint32(_consts[240])))
	if aQW != aQX {
		goto r8
	}
	aQZ = m.Env.PyDict_SetItem(m, am, TZ, r0)
	a = m.M
	T1 = aQZ
r9:
	if T1 < 0 {
		g7 = jr
		g8 = aH
		g9 = am
		ha = cp
		goto al
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T2 = *(*int32)(unsafe.Add(a, uint32(r1)))
	if 1073741823 < T2 {
		goto f1
	}
	T3 = T2 + -1
	*(*int32)(unsafe.Add(a, uint32(r1))) = T3
	if T3 != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, r1)
	a = m.M
f1:
	r2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r2
	aQ1 = m.G1
	aQ2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aQ3 = *(*int32)(unsafe.Add(a, uint32(aQ1)+uint32(_consts[239])))
	r3 = Fn5579(m, aQ2, aQ3, aH, am, r2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r3
	if r3 == r2 {
		goto N
	}
	aQ4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r3)
	a = m.M
	T4 = m.G1
	aQ5 = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[1])))
	aQ6 = *(*int32)(unsafe.Add(a, uint32(T4)+uint32(_consts[239])))
	aQ7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQ8 = m.Env.PyDict_SetItem(m, aQ5, aQ6, aQ7)
	a = m.M
	if aQ8 < 0 {
		goto N
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T5 = *(*int32)(unsafe.Add(a, uint32(r4)))
	if 1073741823 < T5 {
		goto f2
	}
	T6 = T5 + -1
	*(*int32)(unsafe.Add(a, uint32(r4))) = T6
	if T6 != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, r4)
	a = m.M
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	T7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < T7 {
		goto f3
	}
	T8 = T7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = T8
	if T8 != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
f3:
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T9 = *(*int32)(unsafe.Add(a, uint32(r5)))
	if 1073741823 < T9 {
		goto f4
	}
	Ua = T9 + -1
	*(*int32)(unsafe.Add(a, uint32(r5))) = Ua
	if Ua != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, r5)
	a = m.M
f4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Ub = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < Ub {
		goto f5
	}
	Uc = Ub + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = Uc
	if Uc != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
f5:
	aQ9 = m.G1
	aRa = *(*int32)(unsafe.Add(a, uint32(aQ9)+uint32(_consts[236])))
	fo = Fn5581(m, aRa)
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
	aml = 0
	xK = aml
	xL = aml
	xM = aH
	xN = am
	goto fU
r5:
	aQQ = m.Env.PyObject_SetItem(m, am, TL, TM)
	a = m.M
	TN = aQQ
	goto r6
r8:
	aQ0 = m.Env.PyObject_SetItem(m, am, TZ, r0)
	a = m.M
	T1 = aQ0
	goto r9
sa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fo
	fp = 1
	Ud = m.Env.PyTuple_FromArray(m, b+64, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Ud
	if Ud == 0 {
		r6 = 0
		kT = r6
		kU = r6
		kV = fo
		kW = r6
		kX = fp
		goto a9
	}
	Ue = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < Ue {
		goto f6
	}
	Uf = Ue + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = Uf
	if Uf != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
f6:
	dO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Ug = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < Ug {
		goto sb
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = Ug + 1
sb:
	bH = Fn5574(m, dO)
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
	Uh = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < Uh {
		goto f7
	}
	Ui = Uh + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = Ui
	if Ui != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
f7:
	dP = Fn5575(m, 0, bH)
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
	Uj = m.G1
	Uk = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[242])))
	Ul = 0
	aRb = *(*int32)(unsafe.Add(a, uint32(Uj)+uint32(_consts[51])))
	r8 = Fn5576(m, dP, bH, Uk, Uk, Ul, aRb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r8
	if r8 == Ul {
		goto aA
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bH == r9 {
		jv = r9
		goto sc
	}
	aRc = m.G1
	aRd = m.Env.PyDict_SetItemString(m, r8, aRc+88111, r9)
	a = m.M
	if aRd < 0 {
		goto aA
	}
	aRe = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jv = aRe
sc:
	Um = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < Um {
		goto f8
	}
	Un = Um + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = Un
	if Un != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
f8:
	sa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sa
	aRf = m.G1
	aRg = *(*int32)(unsafe.Add(a, uint32(aRf)+uint32(_consts[242])))
	aRh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	sb = Fn5579(m, dP, aRg, bH, aRh, sa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sb
	if sb == sa {
		goto aA
	}
	aRi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sb)
	a = m.M
	Uo = m.G1
	aRj = *(*int32)(unsafe.Add(a, uint32(Uo)+uint32(_consts[1])))
	aRk = *(*int32)(unsafe.Add(a, uint32(Uo)+uint32(_consts[242])))
	aRl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aRm = m.Env.PyDict_SetItem(m, aRj, aRk, aRl)
	a = m.M
	if aRm < 0 {
		goto aA
	}
	sc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Up = *(*int32)(unsafe.Add(a, uint32(sc)))
	if 1073741823 < Up {
		goto f9
	}
	Uq = Up + -1
	*(*int32)(unsafe.Add(a, uint32(sc))) = Uq
	if Uq != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, sc)
	a = m.M
f9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	sd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ur = *(*int32)(unsafe.Add(a, uint32(sd)))
	if 1073741823 < Ur {
		goto ga
	}
	Us = Ur + -1
	*(*int32)(unsafe.Add(a, uint32(sd))) = Us
	if Us != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, sd)
	a = m.M
ga:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Ut = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < Ut {
		goto gb
	}
	Uu = Ut + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = Uu
	if Uu != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
gb:
	Uv = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < Uv {
		goto gc
	}
	Uw = Uv + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = Uw
	if Uw != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
gc:
	bZ = 265
	aRn = m.G1
	aRo = *(*int32)(unsafe.Add(a, uint32(aRn)+uint32(_consts[80])))
	fq = Fn5581(m, aRo)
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
	amk = 0
	kT = amk
	kU = amk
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
	Ux = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < Ux {
		goto gd
	}
	Uy = Ux + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = Uy
	if Uy != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
gd:
	Uz = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Uz {
		goto se
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = Uz + 1
se:
	UA = Fn5574(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = UA
	if UA == 0 {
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
	UB = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < UB {
		goto ge
	}
	UC = UB + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = UC
	if UC != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ge:
	aRp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN = Fn5575(m, 0, aRp)
	a = m.M
	if aN == 0 {
		UD = 0
		s = UD
		t = bZ
		u = UD
		v = ar
		w = a6
		goto c
	}
	UE = m.G1
	aRq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	UF = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[243])))
	UG = 0
	aRr = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[51])))
	sf = Fn5576(m, aN, aRq, UF, UF, UG, aRr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sf
	if sf == UG {
		goto gf
	}
	aRs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aRs == ar {
		goto sf
	}
	aRt = m.G1
	aRu = m.Env.PyDict_SetItemString(m, sf, aRt+88111, ar)
	a = m.M
	if aRu < 0 {
		goto gf
	}
sf:
	UH = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < UH {
		goto gg
	}
	UI = UH + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = UI
	if UI != 0 {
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
	UJ = m.G1
	aRv = *(*int32)(unsafe.Add(a, uint32(UJ)+uint32(_consts[97])))
	aRw = *(*int32)(unsafe.Add(a, uint32(UJ)+uint32(_consts[86])))
	aRx = m.Env.PyDict_SetItem(m, bI, aRv, aRw)
	a = m.M
	if aRx < 0 {
		goto aB
	}
	UK = m.G1
	aRy = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[237])))
	aRz = *(*int32)(unsafe.Add(a, uint32(UK)+uint32(_consts[244])))
	aRA = m.Env.PyDict_SetItem(m, bI, aRy, aRz)
	a = m.M
	if aRA < 0 {
		goto aB
	}
	UL = m.G1
	aRB = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[179])))
	aRC = *(*int32)(unsafe.Add(a, uint32(UL)+uint32(_consts[123])))
	aRD = m.Env.PyDict_SetItem(m, bI, aRB, aRC)
	a = m.M
	if aRD < 0 {
		goto aB
	}
	sg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aRE = *(*int32)(unsafe.Add(a, uint32(sg)+4))
	aRF = m.G9
	aRG = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(aRG)+uint32(_consts[91])))
	if aRE != aRF {
		goto sh
	}
	aRH = m.Env.PyDict_SetItem(m, sg, UM, bI)
	a = m.M
	UN = aRH
si:
	if UN < 0 {
		goto aB
	}
	UO = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < UO {
		goto gh
	}
	UP = UO + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = UP
	if UP != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
gh:
	sh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aRJ = *(*int32)(unsafe.Add(a, uint32(sh)+4))
	aRK = m.G9
	aRL = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(aRL)+uint32(_consts[97])))
	if aRJ != aRK {
		goto sj
	}
	aRM = m.G5
	aRN = m.Env.PyDict_SetItem(m, sh, UQ, aRM)
	a = m.M
	UR = aRN
sk:
	US = 0
	if US <= UR {
		goto sl
	}
	D = 266
	E = US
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
	aRI = m.Env.PyObject_SetItem(m, sg, UM, bI)
	a = m.M
	UN = aRI
	goto si
sj:
	aRO = m.G5
	aRP = m.Env.PyObject_SetItem(m, sh, UQ, aRO)
	a = m.M
	UR = aRP
	goto sk
sl:
	si = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aRQ = *(*int32)(unsafe.Add(a, uint32(si)+4))
	aRR = m.G9
	aRS = m.G1
	UT = *(*int32)(unsafe.Add(a, uint32(aRS)+uint32(_consts[179])))
	if aRQ != aRR {
		goto sm
	}
	aRT = m.G5
	aRU = m.Env.PyDict_SetItem(m, si, UT, aRT)
	a = m.M
	UU = aRU
sn:
	UV = 0
	if UV <= UU {
		goto so
	}
	D = 268
	E = UV
	F = aN
	G = a6
	goto f
sm:
	aRV = m.G5
	aRW = m.Env.PyObject_SetItem(m, si, UT, aRV)
	a = m.M
	UU = aRW
	goto sn
so:
	aRX = m.G1
	aRY = *(*int32)(unsafe.Add(a, uint32(aRX)+uint32(_consts[243])))
	aRZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aR0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	UW = 0
	dQ = Fn5579(m, aN, aRY, aRZ, aR0, UW)
	a = m.M
	if dQ == UW {
		hF = bZ
		hG = aN
		hH = a6
		goto ad
	}
	aR1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dQ)
	a = m.M
	UX = m.G1
	aR2 = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[1])))
	aR3 = *(*int32)(unsafe.Add(a, uint32(UX)+uint32(_consts[243])))
	aR4 = m.Env.PyDict_SetItem(m, aR2, aR3, dQ)
	a = m.M
	if !(0 <= aR4) {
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
	UY = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < UY {
		goto gi
	}
	UZ = UY + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = UZ
	if UZ != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
gi:
	sk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	U0 = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < U0 {
		goto gj
	}
	U1 = U0 + -1
	*(*int32)(unsafe.Add(a, uint32(sk))) = U1
	if U1 != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, sk)
	a = m.M
gj:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	U2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < U2 {
		goto gk
	}
	U3 = U2 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = U3
	if U3 != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
gk:
	sl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U4 = *(*int32)(unsafe.Add(a, uint32(sl)))
	if 1073741823 < U4 {
		goto gl
	}
	U5 = U4 + -1
	*(*int32)(unsafe.Add(a, uint32(sl))) = U5
	if U5 != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, sl)
	a = m.M
gl:
	U6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U6
	aR5 = m.G1
	aR6 = *(*int32)(unsafe.Add(a, uint32(aR5)+uint32(_consts[80])))
	sm = Fn5581(m, aR6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sm
	cq = 271
	if sm == U6 {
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
	U7 = *(*int32)(unsafe.Add(a, uint32(sn)))
	if 1073741823 < U7 {
		goto gm
	}
	U8 = U7 + -1
	*(*int32)(unsafe.Add(a, uint32(sn))) = U8
	if U8 != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, sn)
	a = m.M
gm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7
	U9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < U9 {
		Va = a7
		goto sp
	}
	*(*int32)(unsafe.Add(a, uint32(a7))) = U9 + 1
	aR7 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Va = aR7
sp:
	Vb = Fn5574(m, Va)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Vb
	if Vb == 0 {
		goto ba
	}
	so = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Vc = *(*int32)(unsafe.Add(a, uint32(so)))
	if 1073741823 < Vc {
		goto gn
	}
	Vd = Vc + -1
	*(*int32)(unsafe.Add(a, uint32(so))) = Vd
	if Vd != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, so)
	a = m.M
gn:
	sp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sp
	aR8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	sq = Fn5575(m, sp, aR8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sq
	if sq == sp {
		goto ba
	}
	Ve = m.G1
	aR9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Vf = *(*int32)(unsafe.Add(a, uint32(Ve)+uint32(_consts[245])))
	Vg = 0
	aSa = *(*int32)(unsafe.Add(a, uint32(Ve)+uint32(_consts[51])))
	x = Fn5576(m, sq, aR9, Vf, Vf, Vg, aSa)
	a = m.M
	if x == Vg {
		goto ba
	}
	aSb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aSb == a7 {
		goto gp
	}
	aSc = m.G1
	aSd = m.Env.PyDict_SetItemString(m, x, aSc+88111, a7)
	a = m.M
	if 0 <= aSd {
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
	Vh = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < Vh {
		goto gq
	}
	Vi = Vh + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = Vi
	if Vi != 0 {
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
	Vj = m.G1
	aSe = *(*int32)(unsafe.Add(a, uint32(Vj)+uint32(_consts[246])))
	aSf = *(*int32)(unsafe.Add(a, uint32(Vj)+uint32(_consts[86])))
	aSg = m.Env.PyDict_SetItem(m, aO, aSe, aSf)
	a = m.M
	if aSg < 0 {
		goto O
	}
	Vk = m.G1
	aSh = *(*int32)(unsafe.Add(a, uint32(Vk)+uint32(_consts[247])))
	aSi = *(*int32)(unsafe.Add(a, uint32(Vk)+uint32(_consts[86])))
	aSj = m.Env.PyDict_SetItem(m, aO, aSh, aSi)
	a = m.M
	if aSj < 0 {
		goto O
	}
	Vl = m.G1
	aSk = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[248])))
	aSl = *(*int32)(unsafe.Add(a, uint32(Vl)+uint32(_consts[249])))
	aSm = m.Env.PyDict_SetItem(m, aO, aSk, aSl)
	a = m.M
	if aSm < 0 {
		goto O
	}
	Vm = m.G1
	aSn = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[250])))
	aSo = *(*int32)(unsafe.Add(a, uint32(Vm)+uint32(_consts[251])))
	aSp = m.Env.PyDict_SetItem(m, aO, aSn, aSo)
	a = m.M
	if aSp < 0 {
		goto O
	}
	Vn = m.G1
	aSq = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[97])))
	aSr = *(*int32)(unsafe.Add(a, uint32(Vn)+uint32(_consts[86])))
	aSs = m.Env.PyDict_SetItem(m, aO, aSq, aSr)
	a = m.M
	if aSs < 0 {
		goto O
	}
	Vo = m.G1
	aSt = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[252])))
	aSu = *(*int32)(unsafe.Add(a, uint32(Vo)+uint32(_consts[253])))
	aSv = m.Env.PyDict_SetItem(m, aO, aSt, aSu)
	a = m.M
	if aSv < 0 {
		goto O
	}
	aSw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aSx = m.G9
	aSy = m.G1
	Vp = *(*int32)(unsafe.Add(a, uint32(aSy)+uint32(_consts[91])))
	if aSw != aSx {
		goto sq
	}
	aSz = m.Env.PyDict_SetItem(m, x, Vp, aO)
	a = m.M
	Vq = aSz
sr:
	if Vq < 0 {
		goto O
	}
	Vr = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < Vr {
		goto gr
	}
	Vs = Vr + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = Vs
	if Vs != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
gr:
	aSB = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aSC = m.G9
	aSD = m.G1
	Vt = *(*int32)(unsafe.Add(a, uint32(aSD)+uint32(_consts[246])))
	if aSB != aSC {
		goto ss
	}
	aSE = m.G5
	aSF = m.Env.PyDict_SetItem(m, x, Vt, aSE)
	a = m.M
	Vu = aSF
st:
	Vv = 0
	if Vv <= Vu {
		goto su
	}
	D = 272
	E = x
	F = Vv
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
	aSA = m.Env.PyObject_SetItem(m, x, Vp, aO)
	a = m.M
	Vq = aSA
	goto sr
ss:
	aSG = m.G5
	aSH = m.Env.PyObject_SetItem(m, x, Vt, aSG)
	a = m.M
	Vu = aSH
	goto st
su:
	aSI = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aSJ = m.G9
	aSK = m.G1
	Vw = *(*int32)(unsafe.Add(a, uint32(aSK)+uint32(_consts[247])))
	if aSI != aSJ {
		goto sv
	}
	aSL = m.G5
	aSM = m.Env.PyDict_SetItem(m, x, Vw, aSL)
	a = m.M
	Vx = aSM
sw:
	Vy = 0
	if Vy <= Vx {
		goto sx
	}
	D = 273
	E = x
	F = Vy
	G = az
	goto f
sv:
	aSN = m.G5
	aSO = m.Env.PyObject_SetItem(m, x, Vw, aSN)
	a = m.M
	Vx = aSO
	goto sw
sx:
	aSP = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aSQ = m.G9
	aSR = m.G1
	Vz = *(*int32)(unsafe.Add(a, uint32(aSR)+uint32(_consts[248])))
	if aSP != aSQ {
		goto sy
	}
	aSS = m.G5
	aST = m.Env.PyDict_SetItem(m, x, Vz, aSS)
	a = m.M
	VA = aST
sz:
	VB = 0
	if VB <= VA {
		goto sA
	}
	D = 274
	E = x
	F = VB
	G = az
	goto f
sy:
	aSU = m.G5
	aSV = m.Env.PyObject_SetItem(m, x, Vz, aSU)
	a = m.M
	VA = aSV
	goto sz
sA:
	aSW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aSX = m.G9
	aSY = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(aSY)+uint32(_consts[250])))
	if aSW != aSX {
		goto sB
	}
	aSZ = m.G5
	aS0 = m.Env.PyDict_SetItem(m, x, VC, aSZ)
	a = m.M
	VD = aS0
sC:
	VE = 0
	if VE <= VD {
		goto sD
	}
	D = 275
	E = x
	F = VE
	G = az
	goto f
sB:
	aS1 = m.G5
	aS2 = m.Env.PyObject_SetItem(m, x, VC, aS1)
	a = m.M
	VD = aS2
	goto sC
sD:
	aS3 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aS4 = m.G9
	aS5 = m.G1
	VF = *(*int32)(unsafe.Add(a, uint32(aS5)+uint32(_consts[97])))
	if aS3 != aS4 {
		goto sE
	}
	aS6 = m.G5
	aS7 = m.Env.PyDict_SetItem(m, x, VF, aS6)
	a = m.M
	VG = aS7
sF:
	VH = 0
	if VH <= VG {
		goto sG
	}
	D = 276
	E = x
	F = VH
	G = az
	goto f
sE:
	aS8 = m.G5
	aS9 = m.Env.PyObject_SetItem(m, x, VF, aS8)
	a = m.M
	VG = aS9
	goto sF
sG:
	aTa = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aTb = m.G9
	aTc = m.G1
	VI = *(*int32)(unsafe.Add(a, uint32(aTc)+uint32(_consts[252])))
	if aTa != aTb {
		goto sH
	}
	aTd = m.G5
	aTe = m.Env.PyDict_SetItem(m, x, VI, aTd)
	a = m.M
	VJ = aTe
sI:
	VK = 0
	if VK <= VJ {
		goto sJ
	}
	D = 277
	E = x
	F = VK
	G = az
	goto f
sH:
	aTf = m.G5
	aTg = m.Env.PyObject_SetItem(m, x, VI, aTf)
	a = m.M
	VJ = aTg
	goto sI
sJ:
	aTh = m.G1
	aTi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aTj = *(*int32)(unsafe.Add(a, uint32(aTh)+uint32(_consts[245])))
	aTk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dR = Fn5579(m, aTi, aTj, aTk, x, 0)
	a = m.M
	if dR == 0 {
		VL = 0
		s = VL
		t = cq
		u = VL
		v = x
		w = az
		goto c
	}
	aTl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dR)
	a = m.M
	VM = m.G1
	aTm = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[1])))
	aTn = *(*int32)(unsafe.Add(a, uint32(VM)+uint32(_consts[245])))
	aTo = m.Env.PyDict_SetItem(m, aTm, aTn, dR)
	a = m.M
	if !(0 <= aTo) {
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
	VN = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < VN {
		goto gs
	}
	VO = VN + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = VO
	if VO != 0 {
		goto gs
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
gs:
	VP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < VP {
		goto gt
	}
	VQ = VP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = VQ
	if VQ != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
gt:
	st = *(*int32)(unsafe.Add(a, uint32(b)+56))
	VR = *(*int32)(unsafe.Add(a, uint32(st)))
	if 1073741823 < VR {
		goto gu
	}
	VS = VR + -1
	*(*int32)(unsafe.Add(a, uint32(st))) = VS
	if VS != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, st)
	a = m.M
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	su = *(*int32)(unsafe.Add(a, uint32(b)+40))
	VT = *(*int32)(unsafe.Add(a, uint32(su)))
	if 1073741823 < VT {
		goto gv
	}
	VU = VT + -1
	*(*int32)(unsafe.Add(a, uint32(su))) = VU
	if VU != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, su)
	a = m.M
gv:
	VV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = VV
	aTp = m.G1
	aTq = *(*int32)(unsafe.Add(a, uint32(aTp)+uint32(_consts[80])))
	sv = Fn5581(m, aTq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sv
	if sv == VV {
		amj = az
		goto gw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sv
	dS = 1
	VW = m.Env.PyTuple_FromArray(m, b+64, dS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = VW
	if VW == 0 {
		amj = dS
		goto gw
	}
	sw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	VX = *(*int32)(unsafe.Add(a, uint32(sw)))
	if 1073741823 < VX {
		goto gx
	}
	VY = VX + -1
	*(*int32)(unsafe.Add(a, uint32(sw))) = VY
	if VY != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, sw)
	a = m.M
gx:
	jx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jx
	VZ = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < VZ {
		V0 = jx
		goto sK
	}
	*(*int32)(unsafe.Add(a, uint32(jx))) = VZ + 1
	aTr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	V0 = aTr
sK:
	aP = Fn5574(m, V0)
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
	i = amj
	goto a
sL:
	sx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	V1 = *(*int32)(unsafe.Add(a, uint32(sx)))
	if 1073741823 < V1 {
		goto gz
	}
	V2 = V1 + -1
	*(*int32)(unsafe.Add(a, uint32(sx))) = V2
	if V2 != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, sx)
	a = m.M
gz:
	sy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sy
	sz = Fn5575(m, sy, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sz
	if sz == sy {
		goto gA
	}
	V3 = m.G1
	V4 = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[254])))
	V5 = 0
	aTs = *(*int32)(unsafe.Add(a, uint32(V3)+uint32(_consts[51])))
	T = Fn5576(m, sz, aP, V4, V4, V5, aTs)
	a = m.M
	if T == V5 {
		goto gA
	}
	sA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aP == sA {
		jz = sA
		goto sM
	}
	aTt = m.G1
	aTu = m.Env.PyDict_SetItemString(m, T, aTt+88111, sA)
	a = m.M
	if aTu < 0 {
		goto A
	}
	aTv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jz = aTv
sM:
	V6 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < V6 {
		goto gB
	}
	V7 = V6 + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = V7
	if V7 != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
gB:
	V8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V8
	sB = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sB
	if sB == V8 {
		goto A
	}
	V9 = m.G1
	aTw = *(*int32)(unsafe.Add(a, uint32(V9)+uint32(_consts[97])))
	aTx = *(*int32)(unsafe.Add(a, uint32(V9)+uint32(_consts[58])))
	aTy = m.Env.PyDict_SetItem(m, sB, aTw, aTx)
	a = m.M
	if aTy < 0 {
		goto A
	}
	Wa = m.G1
	aTz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aTA = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[225])))
	aTB = *(*int32)(unsafe.Add(a, uint32(Wa)+uint32(_consts[255])))
	aTC = m.Env.PyDict_SetItem(m, aTz, aTA, aTB)
	a = m.M
	if aTC < 0 {
		goto A
	}
	Wb = m.G1
	aTD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aTE = *(*int32)(unsafe.Add(a, uint32(Wb)+uint32(_consts[237])))
	aTF = *(*int32)(unsafe.Add(a, uint32(Wb)+uint32(_consts[238])))
	aTG = m.Env.PyDict_SetItem(m, aTD, aTE, aTF)
	a = m.M
	if aTG < 0 {
		goto A
	}
	Wc = m.G1
	aTH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aTI = *(*int32)(unsafe.Add(a, uint32(Wc)+uint32(_consts[256])))
	aTJ = *(*int32)(unsafe.Add(a, uint32(Wc)+uint32(_consts[257])))
	aTK = m.Env.PyDict_SetItem(m, aTH, aTI, aTJ)
	a = m.M
	if aTK < 0 {
		goto A
	}
	aTL = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aTM = m.G9
	aTN = m.G1
	Wd = *(*int32)(unsafe.Add(a, uint32(aTN)+uint32(_consts[91])))
	We = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aTL != aTM {
		goto sN
	}
	aTO = m.Env.PyDict_SetItem(m, T, Wd, We)
	a = m.M
	Wf = aTO
sO:
	if Wf < 0 {
		goto A
	}
	sC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Wg = *(*int32)(unsafe.Add(a, uint32(sC)))
	if 1073741823 < Wg {
		goto gC
	}
	Wh = Wg + -1
	*(*int32)(unsafe.Add(a, uint32(sC))) = Wh
	if Wh != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, sC)
	a = m.M
gC:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aTQ = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aTR = m.G9
	aTS = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(aTS)+uint32(_consts[225])))
	if aTQ != aTR {
		goto sP
	}
	aTT = m.G5
	aTU = m.Env.PyDict_SetItem(m, T, Wi, aTT)
	a = m.M
	Wj = aTU
sQ:
	Wk = 0
	if Wk <= Wj {
		goto sR
	}
	K = 282
	L = aP
	N = T
	O = Wk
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
	ami = 0
	xB = ami
	xC = ami
	xD = aP
	xE = T
	goto gy
sN:
	aTP = m.Env.PyObject_SetItem(m, T, Wd, We)
	a = m.M
	Wf = aTP
	goto sO
sP:
	aTV = m.G5
	aTW = m.Env.PyObject_SetItem(m, T, Wi, aTV)
	a = m.M
	Wj = aTW
	goto sQ
sR:
	aTX = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aTY = m.G9
	aTZ = m.G1
	Wl = *(*int32)(unsafe.Add(a, uint32(aTZ)+uint32(_consts[237])))
	if aTX != aTY {
		goto sS
	}
	aT0 = m.G5
	aT1 = m.Env.PyDict_SetItem(m, T, Wl, aT0)
	a = m.M
	Wm = aT1
sT:
	Wn = 0
	if Wn <= Wm {
		goto sU
	}
	K = 283
	L = aP
	N = T
	O = Wn
	P = dS
	goto g
sS:
	aT2 = m.G5
	aT3 = m.Env.PyObject_SetItem(m, T, Wl, aT2)
	a = m.M
	Wm = aT3
	goto sT
sU:
	aT4 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aT5 = m.G9
	aT6 = m.G1
	Wo = *(*int32)(unsafe.Add(a, uint32(aT6)+uint32(_consts[256])))
	if aT4 != aT5 {
		goto sV
	}
	aT7 = m.G5
	aT8 = m.Env.PyDict_SetItem(m, T, Wo, aT7)
	a = m.M
	Wp = aT8
sW:
	Wq = 0
	if Wq <= Wp {
		goto sX
	}
	K = 284
	L = aP
	N = T
	O = Wq
	P = dS
	goto g
sV:
	aT9 = m.G5
	aUa = m.Env.PyObject_SetItem(m, T, Wo, aT9)
	a = m.M
	Wp = aUa
	goto sW
sX:
	aUb = m.G1
	aUc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUd = *(*int32)(unsafe.Add(a, uint32(aUb)+uint32(_consts[254])))
	Wr = 0
	sD = Fn5579(m, aUc, aUd, aP, T, Wr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sD
	if sD == Wr {
		goto A
	}
	aUe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sD)
	a = m.M
	Ws = m.G1
	aUf = *(*int32)(unsafe.Add(a, uint32(Ws)+uint32(_consts[1])))
	aUg = *(*int32)(unsafe.Add(a, uint32(Ws)+uint32(_consts[254])))
	aUh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aUi = m.Env.PyDict_SetItem(m, aUf, aUg, aUh)
	a = m.M
	if aUi < 0 {
		goto A
	}
	sE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Wt = *(*int32)(unsafe.Add(a, uint32(sE)))
	if 1073741823 < Wt {
		goto gD
	}
	Wu = Wt + -1
	*(*int32)(unsafe.Add(a, uint32(sE))) = Wu
	if Wu != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, sE)
	a = m.M
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Wv = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < Wv {
		goto gE
	}
	Ww = Wv + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = Ww
	if Ww != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
gE:
	sF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Wx = *(*int32)(unsafe.Add(a, uint32(sF)))
	if 1073741823 < Wx {
		goto gF
	}
	Wy = Wx + -1
	*(*int32)(unsafe.Add(a, uint32(sF))) = Wy
	if Wy != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, sF)
	a = m.M
gF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Wz = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < Wz {
		goto gG
	}
	WA = Wz + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = WA
	if WA != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
gG:
	aUj = m.G1
	aUk = *(*int32)(unsafe.Add(a, uint32(aUj)+uint32(_consts[80])))
	fr = Fn5581(m, aUk)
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
	WB = m.Env.PyTuple_FromArray(m, b+64, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = WB
	if WB == 0 {
		sG = 0
		kN = sG
		kO = sG
		kP = fr
		kQ = sG
		kR = af
		goto bb
	}
	WC = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < WC {
		goto gH
	}
	WD = WC + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = WD
	if WD != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
gH:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	WE = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < WE {
		goto sZ
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = WE + 1
sZ:
	U = Fn5574(m, dT)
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
	WF = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < WF {
		goto gI
	}
	WG = WF + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = WG
	if WG != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
gI:
	aa = Fn5575(m, 0, U)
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
	WH = m.G1
	WI = *(*int32)(unsafe.Add(a, uint32(WH)+uint32(_consts[258])))
	WJ = 0
	aUl = *(*int32)(unsafe.Add(a, uint32(WH)+uint32(_consts[51])))
	sI = Fn5576(m, aa, U, WI, WI, WJ, aUl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sI
	if sI == WJ {
		goto h
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if U == sJ {
		jC = sJ
		goto s0
	}
	aUm = m.G1
	aUn = m.Env.PyDict_SetItemString(m, sI, aUm+88111, sJ)
	a = m.M
	if aUn < 0 {
		goto h
	}
	aUo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jC = aUo
s0:
	WK = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < WK {
		goto gJ
	}
	WL = WK + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = WL
	if WL != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
gJ:
	WM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = WM
	sK = m.Env.X_PyDict_NewPresized(m, int32(12))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sK
	if sK == WM {
		goto h
	}
	WN = m.G1
	aUp = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[259])))
	aUq = *(*int32)(unsafe.Add(a, uint32(WN)+uint32(_consts[180])))
	aUr = m.Env.PyDict_SetItem(m, sK, aUp, aUq)
	a = m.M
	if aUr < 0 {
		goto h
	}
	WO = m.G1
	aUs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUt = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[96])))
	aUu = *(*int32)(unsafe.Add(a, uint32(WO)+uint32(_consts[86])))
	aUv = m.Env.PyDict_SetItem(m, aUs, aUt, aUu)
	a = m.M
	if aUv < 0 {
		goto h
	}
	WP = m.G1
	aUw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUx = *(*int32)(unsafe.Add(a, uint32(WP)+uint32(_consts[97])))
	aUy = *(*int32)(unsafe.Add(a, uint32(WP)+uint32(_consts[86])))
	aUz = m.Env.PyDict_SetItem(m, aUw, aUx, aUy)
	a = m.M
	if aUz < 0 {
		goto h
	}
	WQ = m.G1
	aUA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUB = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[194])))
	aUC = *(*int32)(unsafe.Add(a, uint32(WQ)+uint32(_consts[195])))
	aUD = m.Env.PyDict_SetItem(m, aUA, aUB, aUC)
	a = m.M
	if aUD < 0 {
		goto h
	}
	WR = m.G1
	aUE = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUF = *(*int32)(unsafe.Add(a, uint32(WR)+uint32(_consts[247])))
	aUG = *(*int32)(unsafe.Add(a, uint32(WR)+uint32(_consts[86])))
	aUH = m.Env.PyDict_SetItem(m, aUE, aUF, aUG)
	a = m.M
	if aUH < 0 {
		goto h
	}
	WS = m.G1
	aUI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUJ = *(*int32)(unsafe.Add(a, uint32(WS)+uint32(_consts[248])))
	aUK = *(*int32)(unsafe.Add(a, uint32(WS)+uint32(_consts[260])))
	aUL = m.Env.PyDict_SetItem(m, aUI, aUJ, aUK)
	a = m.M
	if aUL < 0 {
		goto h
	}
	WT = m.G1
	aUM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUN = *(*int32)(unsafe.Add(a, uint32(WT)+uint32(_consts[250])))
	aUO = *(*int32)(unsafe.Add(a, uint32(WT)+uint32(_consts[261])))
	aUP = m.Env.PyDict_SetItem(m, aUM, aUN, aUO)
	a = m.M
	if aUP < 0 {
		goto h
	}
	WU = m.G1
	aUQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUR = *(*int32)(unsafe.Add(a, uint32(WU)+uint32(_consts[262])))
	aUS = *(*int32)(unsafe.Add(a, uint32(WU)+uint32(_consts[263])))
	aUT = m.Env.PyDict_SetItem(m, aUQ, aUR, aUS)
	a = m.M
	if aUT < 0 {
		goto h
	}
	WV = m.G1
	aUU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUV = *(*int32)(unsafe.Add(a, uint32(WV)+uint32(_consts[264])))
	aUW = *(*int32)(unsafe.Add(a, uint32(WV)+uint32(_consts[265])))
	aUX = m.Env.PyDict_SetItem(m, aUU, aUV, aUW)
	a = m.M
	if aUX < 0 {
		goto h
	}
	WW = m.G1
	aUY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aUZ = *(*int32)(unsafe.Add(a, uint32(WW)+uint32(_consts[47])))
	aU0 = *(*int32)(unsafe.Add(a, uint32(WW)+uint32(_consts[123])))
	aU1 = m.Env.PyDict_SetItem(m, aUY, aUZ, aU0)
	a = m.M
	if aU1 < 0 {
		goto h
	}
	WX = m.G1
	aU2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aU3 = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[266])))
	aU4 = *(*int32)(unsafe.Add(a, uint32(WX)+uint32(_consts[267])))
	aU5 = m.Env.PyDict_SetItem(m, aU2, aU3, aU4)
	a = m.M
	if aU5 < 0 {
		goto h
	}
	WY = m.G1
	aU6 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aU7 = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[268])))
	aU8 = *(*int32)(unsafe.Add(a, uint32(WY)+uint32(_consts[269])))
	aU9 = m.Env.PyDict_SetItem(m, aU6, aU7, aU8)
	a = m.M
	if aU9 < 0 {
		goto h
	}
	sL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVa = *(*int32)(unsafe.Add(a, uint32(sL)+4))
	aVb = m.G9
	aVc = m.G1
	WZ = *(*int32)(unsafe.Add(a, uint32(aVc)+uint32(_consts[91])))
	W0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aVa != aVb {
		goto s1
	}
	aVd = m.Env.PyDict_SetItem(m, sL, WZ, W0)
	a = m.M
	W1 = aVd
s2:
	if W1 < 0 {
		goto h
	}
	sM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	W2 = *(*int32)(unsafe.Add(a, uint32(sM)))
	if 1073741823 < W2 {
		goto gK
	}
	W3 = W2 + -1
	*(*int32)(unsafe.Add(a, uint32(sM))) = W3
	if W3 != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, sM)
	a = m.M
gK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	sN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVf = *(*int32)(unsafe.Add(a, uint32(sN)+4))
	aVg = m.G9
	aVh = m.G1
	W4 = *(*int32)(unsafe.Add(a, uint32(aVh)+uint32(_consts[259])))
	if aVf != aVg {
		goto s3
	}
	aVi = m.G5
	aVj = m.Env.PyDict_SetItem(m, sN, W4, aVi)
	a = m.M
	W5 = aVj
s4:
	W6 = 0
	if W6 <= W5 {
		goto s5
	}
	K = 288
	L = aa
	N = U
	O = W6
	P = af
	goto g
h:
	amh = 0
	kN = amh
	kO = amh
	kP = aa
	kQ = U
	kR = af
	goto bb
s1:
	aVe = m.Env.PyObject_SetItem(m, sL, WZ, W0)
	a = m.M
	W1 = aVe
	goto s2
s3:
	aVk = m.G5
	aVl = m.Env.PyObject_SetItem(m, sN, W4, aVk)
	a = m.M
	W5 = aVl
	goto s4
s5:
	sO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVm = *(*int32)(unsafe.Add(a, uint32(sO)+4))
	aVn = m.G9
	aVo = m.G1
	W7 = *(*int32)(unsafe.Add(a, uint32(aVo)+uint32(_consts[96])))
	if aVm != aVn {
		goto s6
	}
	aVp = m.G5
	aVq = m.Env.PyDict_SetItem(m, sO, W7, aVp)
	a = m.M
	W8 = aVq
s7:
	W9 = 0
	if W9 <= W8 {
		goto s8
	}
	K = 289
	L = aa
	N = U
	O = W9
	P = af
	goto g
s6:
	aVr = m.G5
	aVs = m.Env.PyObject_SetItem(m, sO, W7, aVr)
	a = m.M
	W8 = aVs
	goto s7
s8:
	sP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVt = *(*int32)(unsafe.Add(a, uint32(sP)+4))
	aVu = m.G9
	aVv = m.G1
	Xa = *(*int32)(unsafe.Add(a, uint32(aVv)+uint32(_consts[97])))
	if aVt != aVu {
		goto s9
	}
	aVw = m.G5
	aVx = m.Env.PyDict_SetItem(m, sP, Xa, aVw)
	a = m.M
	Xb = aVx
ta:
	Xc = 0
	if Xc <= Xb {
		goto tb
	}
	K = 290
	L = aa
	N = U
	O = Xc
	P = af
	goto g
s9:
	aVy = m.G5
	aVz = m.Env.PyObject_SetItem(m, sP, Xa, aVy)
	a = m.M
	Xb = aVz
	goto ta
tb:
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVA = *(*int32)(unsafe.Add(a, uint32(sQ)+4))
	aVB = m.G9
	aVC = m.G1
	Xd = *(*int32)(unsafe.Add(a, uint32(aVC)+uint32(_consts[194])))
	if aVA != aVB {
		goto tc
	}
	aVD = m.G5
	aVE = m.Env.PyDict_SetItem(m, sQ, Xd, aVD)
	a = m.M
	Xe = aVE
td:
	Xf = 0
	if Xf <= Xe {
		goto te
	}
	K = 291
	L = aa
	N = U
	O = Xf
	P = af
	goto g
tc:
	aVF = m.G5
	aVG = m.Env.PyObject_SetItem(m, sQ, Xd, aVF)
	a = m.M
	Xe = aVG
	goto td
te:
	sR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVH = *(*int32)(unsafe.Add(a, uint32(sR)+4))
	aVI = m.G9
	aVJ = m.G1
	Xg = *(*int32)(unsafe.Add(a, uint32(aVJ)+uint32(_consts[247])))
	if aVH != aVI {
		goto tf
	}
	aVK = m.G5
	aVL = m.Env.PyDict_SetItem(m, sR, Xg, aVK)
	a = m.M
	Xh = aVL
tg:
	Xi = 0
	if Xi <= Xh {
		goto th
	}
	K = 292
	L = aa
	N = U
	O = Xi
	P = af
	goto g
tf:
	aVM = m.G5
	aVN = m.Env.PyObject_SetItem(m, sR, Xg, aVM)
	a = m.M
	Xh = aVN
	goto tg
th:
	sS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVO = *(*int32)(unsafe.Add(a, uint32(sS)+4))
	aVP = m.G9
	aVQ = m.G1
	Xj = *(*int32)(unsafe.Add(a, uint32(aVQ)+uint32(_consts[248])))
	if aVO != aVP {
		goto ti
	}
	aVR = m.G5
	aVS = m.Env.PyDict_SetItem(m, sS, Xj, aVR)
	a = m.M
	Xk = aVS
tj:
	Xl = 0
	if Xl <= Xk {
		goto tk
	}
	K = 293
	L = aa
	N = U
	O = Xl
	P = af
	goto g
ti:
	aVT = m.G5
	aVU = m.Env.PyObject_SetItem(m, sS, Xj, aVT)
	a = m.M
	Xk = aVU
	goto tj
tk:
	sT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVV = *(*int32)(unsafe.Add(a, uint32(sT)+4))
	aVW = m.G9
	aVX = m.G1
	Xm = *(*int32)(unsafe.Add(a, uint32(aVX)+uint32(_consts[250])))
	if aVV != aVW {
		goto tl
	}
	aVY = m.G5
	aVZ = m.Env.PyDict_SetItem(m, sT, Xm, aVY)
	a = m.M
	Xn = aVZ
tm:
	Xo = 0
	if Xo <= Xn {
		goto tn
	}
	K = 294
	L = aa
	N = U
	O = Xo
	P = af
	goto g
tl:
	aV0 = m.G5
	aV1 = m.Env.PyObject_SetItem(m, sT, Xm, aV0)
	a = m.M
	Xn = aV1
	goto tm
tn:
	sU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aV2 = *(*int32)(unsafe.Add(a, uint32(sU)+4))
	aV3 = m.G9
	aV4 = m.G1
	Xp = *(*int32)(unsafe.Add(a, uint32(aV4)+uint32(_consts[262])))
	if aV2 != aV3 {
		goto to
	}
	aV5 = m.G5
	aV6 = m.Env.PyDict_SetItem(m, sU, Xp, aV5)
	a = m.M
	Xq = aV6
tp:
	Xr = 0
	if Xr <= Xq {
		goto tq
	}
	K = 296
	L = aa
	N = U
	O = Xr
	P = af
	goto g
to:
	aV7 = m.G5
	aV8 = m.Env.PyObject_SetItem(m, sU, Xp, aV7)
	a = m.M
	Xq = aV8
	goto tp
tq:
	sV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aV9 = *(*int32)(unsafe.Add(a, uint32(sV)+4))
	aWa = m.G9
	aWb = m.G1
	Xs = *(*int32)(unsafe.Add(a, uint32(aWb)+uint32(_consts[264])))
	if aV9 != aWa {
		goto tr
	}
	aWc = m.G5
	aWd = m.Env.PyDict_SetItem(m, sV, Xs, aWc)
	a = m.M
	Xt = aWd
ts:
	Xu = 0
	if Xu <= Xt {
		goto tt
	}
	K = 297
	L = aa
	N = U
	O = Xu
	P = af
	goto g
tr:
	aWe = m.G5
	aWf = m.Env.PyObject_SetItem(m, sV, Xs, aWe)
	a = m.M
	Xt = aWf
	goto ts
tt:
	sW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aWg = *(*int32)(unsafe.Add(a, uint32(sW)+4))
	aWh = m.G9
	aWi = m.G1
	Xv = *(*int32)(unsafe.Add(a, uint32(aWi)+uint32(_consts[47])))
	if aWg != aWh {
		goto tu
	}
	aWj = m.G5
	aWk = m.Env.PyDict_SetItem(m, sW, Xv, aWj)
	a = m.M
	Xw = aWk
tv:
	Xx = 0
	if Xx <= Xw {
		goto tw
	}
	K = 298
	L = aa
	N = U
	O = Xx
	P = af
	goto g
tu:
	aWl = m.G5
	aWm = m.Env.PyObject_SetItem(m, sW, Xv, aWl)
	a = m.M
	Xw = aWm
	goto tv
tw:
	sX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aWn = *(*int32)(unsafe.Add(a, uint32(sX)+4))
	aWo = m.G9
	aWp = m.G1
	Xy = *(*int32)(unsafe.Add(a, uint32(aWp)+uint32(_consts[266])))
	if aWn != aWo {
		goto tx
	}
	aWq = m.G5
	aWr = m.Env.PyDict_SetItem(m, sX, Xy, aWq)
	a = m.M
	Xz = aWr
ty:
	XA = 0
	if XA <= Xz {
		goto tz
	}
	K = 299
	L = aa
	N = U
	O = XA
	P = af
	goto g
tx:
	aWs = m.G5
	aWt = m.Env.PyObject_SetItem(m, sX, Xy, aWs)
	a = m.M
	Xz = aWt
	goto ty
tz:
	sY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aWu = *(*int32)(unsafe.Add(a, uint32(sY)+4))
	aWv = m.G9
	aWw = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(aWw)+uint32(_consts[268])))
	if aWu != aWv {
		goto tA
	}
	aWx = m.G5
	aWy = m.Env.PyDict_SetItem(m, sY, XB, aWx)
	a = m.M
	XC = aWy
tB:
	XD = 0
	if XD <= XC {
		goto tC
	}
	K = 300
	L = aa
	N = U
	O = XD
	P = af
	goto g
tA:
	aWz = m.G5
	aWA = m.Env.PyObject_SetItem(m, sY, XB, aWz)
	a = m.M
	XC = aWA
	goto tB
tC:
	aWB = m.G1
	aWC = *(*int32)(unsafe.Add(a, uint32(aWB)+uint32(_consts[258])))
	aWD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XE = 0
	sZ = Fn5579(m, aa, aWC, U, aWD, XE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = sZ
	if sZ == XE {
		goto h
	}
	aWE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sZ)
	a = m.M
	XF = m.G1
	aWF = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[1])))
	aWG = *(*int32)(unsafe.Add(a, uint32(XF)+uint32(_consts[258])))
	aWH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aWI = m.Env.PyDict_SetItem(m, aWF, aWG, aWH)
	a = m.M
	if aWI < 0 {
		goto h
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	XG = *(*int32)(unsafe.Add(a, uint32(s0)))
	if 1073741823 < XG {
		goto gL
	}
	XH = XG + -1
	*(*int32)(unsafe.Add(a, uint32(s0))) = XH
	if XH != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, s0)
	a = m.M
gL:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XI = *(*int32)(unsafe.Add(a, uint32(s1)))
	if 1073741823 < XI {
		goto gM
	}
	XJ = XI + -1
	*(*int32)(unsafe.Add(a, uint32(s1))) = XJ
	if XJ != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, s1)
	a = m.M
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	XK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < XK {
		goto gN
	}
	XL = XK + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = XL
	if XL != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
gN:
	XM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < XM {
		goto gO
	}
	XN = XM + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = XN
	if XN != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
gO:
	aWJ = m.G1
	aWK = *(*int32)(unsafe.Add(a, uint32(aWJ)+uint32(_consts[80])))
	fs = Fn5581(m, aWK)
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
	XO = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < XO {
		goto gP
	}
	XP = XO + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = XP
	if XP != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
gP:
	XQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < XQ {
		goto tE
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = XQ + 1
tE:
	XR = Fn5574(m, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = XR
	if XR == 0 {
		XS = 0
		eB = XS
		eC = XS
		eD = as
		eE = as
		eF = I
		goto Y
	}
	XT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < XT {
		goto gQ
	}
	XU = XT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = XU
	if XU != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
gQ:
	aWL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	H = Fn5575(m, 0, aWL)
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
	XV = m.G1
	aWM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XW = *(*int32)(unsafe.Add(a, uint32(XV)+uint32(_consts[270])))
	XX = 0
	aWN = *(*int32)(unsafe.Add(a, uint32(XV)+uint32(_consts[51])))
	s4 = Fn5576(m, H, aWM, XW, XW, XX, aWN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s4
	if s4 == XX {
		goto gR
	}
	aWO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aWO == as {
		goto tF
	}
	aWP = m.G1
	aWQ = m.Env.PyDict_SetItemString(m, s4, aWP+88111, as)
	a = m.M
	if aWQ < 0 {
		goto gR
	}
tF:
	XY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < XY {
		goto gS
	}
	XZ = XY + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = XZ
	if XZ != 0 {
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
	amg = 0
	eB = amg
	eC = amg
	eD = as
	eE = H
	eF = I
	goto Y
tG:
	X0 = m.G1
	aWR = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[112])))
	aWS = *(*int32)(unsafe.Add(a, uint32(X0)+uint32(_consts[86])))
	aWT = m.Env.PyDict_SetItem(m, X, aWR, aWS)
	a = m.M
	if aWT < 0 {
		goto k
	}
	X1 = m.G1
	aWU = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[96])))
	aWV = *(*int32)(unsafe.Add(a, uint32(X1)+uint32(_consts[86])))
	aWW = m.Env.PyDict_SetItem(m, X, aWU, aWV)
	a = m.M
	if aWW < 0 {
		goto k
	}
	X2 = m.G1
	aWX = *(*int32)(unsafe.Add(a, uint32(X2)+uint32(_consts[97])))
	aWY = *(*int32)(unsafe.Add(a, uint32(X2)+uint32(_consts[86])))
	aWZ = m.Env.PyDict_SetItem(m, X, aWX, aWY)
	a = m.M
	if aWZ < 0 {
		goto k
	}
	X3 = m.G1
	aW0 = *(*int32)(unsafe.Add(a, uint32(X3)+uint32(_consts[271])))
	aW1 = *(*int32)(unsafe.Add(a, uint32(X3)+uint32(_consts[272])))
	aW2 = m.Env.PyDict_SetItem(m, X, aW0, aW1)
	a = m.M
	if aW2 < 0 {
		goto k
	}
	X4 = m.G1
	aW3 = *(*int32)(unsafe.Add(a, uint32(X4)+uint32(_consts[273])))
	aW4 = *(*int32)(unsafe.Add(a, uint32(X4)+uint32(_consts[272])))
	aW5 = m.Env.PyDict_SetItem(m, X, aW3, aW4)
	a = m.M
	if aW5 < 0 {
		goto k
	}
	X5 = m.G1
	aW6 = *(*int32)(unsafe.Add(a, uint32(X5)+uint32(_consts[274])))
	aW7 = *(*int32)(unsafe.Add(a, uint32(X5)+uint32(_consts[272])))
	aW8 = m.Env.PyDict_SetItem(m, X, aW6, aW7)
	a = m.M
	if aW8 < 0 {
		goto k
	}
	X6 = m.G1
	aW9 = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[275])))
	aXa = *(*int32)(unsafe.Add(a, uint32(X6)+uint32(_consts[272])))
	aXb = m.Env.PyDict_SetItem(m, X, aW9, aXa)
	a = m.M
	if aXb < 0 {
		goto k
	}
	X7 = m.G1
	aXc = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[276])))
	aXd = *(*int32)(unsafe.Add(a, uint32(X7)+uint32(_consts[272])))
	aXe = m.Env.PyDict_SetItem(m, X, aXc, aXd)
	a = m.M
	if aXe < 0 {
		goto k
	}
	X8 = m.G1
	aXf = *(*int32)(unsafe.Add(a, uint32(X8)+uint32(_consts[277])))
	aXg = *(*int32)(unsafe.Add(a, uint32(X8)+uint32(_consts[272])))
	aXh = m.Env.PyDict_SetItem(m, X, aXf, aXg)
	a = m.M
	if aXh < 0 {
		goto k
	}
	X9 = m.G1
	aXi = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[278])))
	aXj = *(*int32)(unsafe.Add(a, uint32(X9)+uint32(_consts[272])))
	aXk = m.Env.PyDict_SetItem(m, X, aXi, aXj)
	a = m.M
	if aXk < 0 {
		goto k
	}
	Ya = m.G1
	aXl = *(*int32)(unsafe.Add(a, uint32(Ya)+uint32(_consts[279])))
	aXm = *(*int32)(unsafe.Add(a, uint32(Ya)+uint32(_consts[272])))
	aXn = m.Env.PyDict_SetItem(m, X, aXl, aXm)
	a = m.M
	if aXn < 0 {
		goto k
	}
	Yb = m.G1
	aXo = *(*int32)(unsafe.Add(a, uint32(Yb)+uint32(_consts[268])))
	aXp = *(*int32)(unsafe.Add(a, uint32(Yb)+uint32(_consts[269])))
	aXq = m.Env.PyDict_SetItem(m, X, aXo, aXp)
	a = m.M
	if aXq < 0 {
		goto k
	}
	Yc = m.G1
	aXr = *(*int32)(unsafe.Add(a, uint32(Yc)+uint32(_consts[248])))
	aXs = *(*int32)(unsafe.Add(a, uint32(Yc)+uint32(_consts[260])))
	aXt = m.Env.PyDict_SetItem(m, X, aXr, aXs)
	a = m.M
	if aXt < 0 {
		goto k
	}
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aXu = *(*int32)(unsafe.Add(a, uint32(s5)+4))
	aXv = m.G9
	aXw = m.G1
	Yd = *(*int32)(unsafe.Add(a, uint32(aXw)+uint32(_consts[91])))
	if aXu != aXv {
		goto tH
	}
	aXx = m.Env.PyDict_SetItem(m, s5, Yd, X)
	a = m.M
	Ye = aXx
tI:
	if Ye < 0 {
		goto k
	}
	Yf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Yf {
		goto gT
	}
	Yg = Yf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = Yg
	if Yg != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
gT:
	gC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gC
	jF = 304
	aXz = m.G1
	aXA = *(*int32)(unsafe.Add(a, uint32(aXz)+uint32(_consts[41])))
	ft = Fn5581(m, aXA)
	a = m.M
	if ft == gC {
		amb = jF
		amc = gC
		amd = H
		ame = I
		goto gU
	}
	aXB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aXB
	aXC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aXC
	Yh = m.G1
	aXD = *(*int32)(unsafe.Add(a, uint32(Yh)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aXD
	dU = *(*int32)(unsafe.Add(a, uint32(Yh)+uint32(_consts[199])))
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
	amf = 0
	eB = amf
	eC = amf
	eD = X
	eE = H
	eF = I
	goto Y
tH:
	aXy = m.Env.PyObject_SetItem(m, s5, Yd, X)
	a = m.M
	Ye = aXy
	goto tI
gU:
	f2 = 0
	f3 = amb
	f4 = amc
	f5 = amd
	f6 = ame
	goto U
tJ:
	Yi = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < Yi {
		goto tK
	}
	*(*int32)(unsafe.Add(a, uint32(dU))) = Yi + 1
tK:
	dV = m.Env.PyObject_Vectorcall(m, ft, b+68, int32(-2147483648), dU)
	a = m.M
	aXE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5561(m, aXE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	Yj = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < Yj {
		goto gV
	}
	Yk = Yj + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = Yk
	if Yk != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
gV:
	Yl = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < Yl {
		goto gW
	}
	Ym = Yl + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = Ym
	if Ym != 0 {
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
	aXF = *(*int32)(unsafe.Add(a, uint32(s6)+4))
	aXG = m.G9
	aXH = m.G1
	Yn = *(*int32)(unsafe.Add(a, uint32(aXH)+uint32(_consts[112])))
	if aXF != aXG {
		goto tL
	}
	aXI = m.Env.PyDict_SetItem(m, s6, Yn, dV)
	a = m.M
	Yo = aXI
tM:
	if 0 <= Yo {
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
	aXJ = m.Env.PyObject_SetItem(m, s6, Yn, dV)
	a = m.M
	Yo = aXJ
	goto tM
tN:
	Yp = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < Yp {
		goto gX
	}
	Yq = Yp + -1
	*(*int32)(unsafe.Add(a, uint32(dV))) = Yq
	if Yq != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
gX:
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aXK = *(*int32)(unsafe.Add(a, uint32(s8)+4))
	aXL = m.G9
	aXM = m.G1
	Yr = *(*int32)(unsafe.Add(a, uint32(aXM)+uint32(_consts[96])))
	if aXK != aXL {
		goto tO
	}
	aXN = m.G5
	aXO = m.Env.PyDict_SetItem(m, s8, Yr, aXN)
	a = m.M
	Ys = aXO
tP:
	Yt = 0
	if Yt <= Ys {
		goto tQ
	}
	D = 305
	E = Yt
	F = H
	G = I
	goto f
tO:
	aXP = m.G5
	aXQ = m.Env.PyObject_SetItem(m, s8, Yr, aXP)
	a = m.M
	Ys = aXQ
	goto tP
tQ:
	s9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aXR = *(*int32)(unsafe.Add(a, uint32(s9)+4))
	aXS = m.G9
	aXT = m.G1
	Yu = *(*int32)(unsafe.Add(a, uint32(aXT)+uint32(_consts[97])))
	if aXR != aXS {
		goto tR
	}
	aXU = m.G5
	aXV = m.Env.PyDict_SetItem(m, s9, Yu, aXU)
	a = m.M
	Yv = aXV
tS:
	Yw = 0
	if Yw <= Yv {
		goto tT
	}
	D = 306
	E = Yw
	F = H
	G = I
	goto f
tR:
	aXW = m.G5
	aXX = m.Env.PyObject_SetItem(m, s9, Yu, aXW)
	a = m.M
	Yv = aXX
	goto tS
tT:
	ta = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aXY = *(*int32)(unsafe.Add(a, uint32(ta)+4))
	aXZ = m.G9
	aX0 = m.G1
	Yx = *(*int32)(unsafe.Add(a, uint32(aX0)+uint32(_consts[271])))
	if aXY != aXZ {
		goto tU
	}
	aX1 = m.G5
	aX2 = m.Env.PyDict_SetItem(m, ta, Yx, aX1)
	a = m.M
	Yy = aX2
tV:
	Yz = 0
	if Yz <= Yy {
		goto tW
	}
	D = 307
	E = Yz
	F = H
	G = I
	goto f
tU:
	aX3 = m.G5
	aX4 = m.Env.PyObject_SetItem(m, ta, Yx, aX3)
	a = m.M
	Yy = aX4
	goto tV
tW:
	tb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aX5 = *(*int32)(unsafe.Add(a, uint32(tb)+4))
	aX6 = m.G9
	aX7 = m.G1
	YA = *(*int32)(unsafe.Add(a, uint32(aX7)+uint32(_consts[273])))
	if aX5 != aX6 {
		goto tX
	}
	aX8 = m.G5
	aX9 = m.Env.PyDict_SetItem(m, tb, YA, aX8)
	a = m.M
	YB = aX9
tY:
	YC = 0
	if YC <= YB {
		goto tZ
	}
	D = 308
	E = YC
	F = H
	G = I
	goto f
tX:
	aYa = m.G5
	aYb = m.Env.PyObject_SetItem(m, tb, YA, aYa)
	a = m.M
	YB = aYb
	goto tY
tZ:
	tc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYc = *(*int32)(unsafe.Add(a, uint32(tc)+4))
	aYd = m.G9
	aYe = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(aYe)+uint32(_consts[274])))
	if aYc != aYd {
		goto t0
	}
	aYf = m.G5
	aYg = m.Env.PyDict_SetItem(m, tc, YD, aYf)
	a = m.M
	YE = aYg
t1:
	YF = 0
	if YF <= YE {
		goto t2
	}
	D = 309
	E = YF
	F = H
	G = I
	goto f
t0:
	aYh = m.G5
	aYi = m.Env.PyObject_SetItem(m, tc, YD, aYh)
	a = m.M
	YE = aYi
	goto t1
t2:
	td = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYj = *(*int32)(unsafe.Add(a, uint32(td)+4))
	aYk = m.G9
	aYl = m.G1
	YG = *(*int32)(unsafe.Add(a, uint32(aYl)+uint32(_consts[275])))
	if aYj != aYk {
		goto t3
	}
	aYm = m.G5
	aYn = m.Env.PyDict_SetItem(m, td, YG, aYm)
	a = m.M
	YH = aYn
t4:
	YI = 0
	if YI <= YH {
		goto t5
	}
	D = 310
	E = YI
	F = H
	G = I
	goto f
t3:
	aYo = m.G5
	aYp = m.Env.PyObject_SetItem(m, td, YG, aYo)
	a = m.M
	YH = aYp
	goto t4
t5:
	te = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYq = *(*int32)(unsafe.Add(a, uint32(te)+4))
	aYr = m.G9
	aYs = m.G1
	YJ = *(*int32)(unsafe.Add(a, uint32(aYs)+uint32(_consts[276])))
	if aYq != aYr {
		goto t6
	}
	aYt = m.G5
	aYu = m.Env.PyDict_SetItem(m, te, YJ, aYt)
	a = m.M
	YK = aYu
t7:
	YL = 0
	if YL <= YK {
		goto t8
	}
	aR = 311
	aS = H
	aT = YL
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
	aYv = m.G5
	aYw = m.Env.PyObject_SetItem(m, te, YJ, aYv)
	a = m.M
	YK = aYw
	goto t7
t8:
	tf = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYx = *(*int32)(unsafe.Add(a, uint32(tf)+4))
	aYy = m.G9
	aYz = m.G1
	YM = *(*int32)(unsafe.Add(a, uint32(aYz)+uint32(_consts[277])))
	if aYx != aYy {
		goto t9
	}
	aYA = m.G5
	aYB = m.Env.PyDict_SetItem(m, tf, YM, aYA)
	a = m.M
	YN = aYB
ua:
	YO = 0
	if YO <= YN {
		goto ub
	}
	aR = 312
	aS = H
	aT = YO
	aU = I
	goto n
t9:
	aYC = m.G5
	aYD = m.Env.PyObject_SetItem(m, tf, YM, aYC)
	a = m.M
	YN = aYD
	goto ua
ub:
	tg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYE = *(*int32)(unsafe.Add(a, uint32(tg)+4))
	aYF = m.G9
	aYG = m.G1
	YP = *(*int32)(unsafe.Add(a, uint32(aYG)+uint32(_consts[278])))
	if aYE != aYF {
		goto uc
	}
	aYH = m.G5
	aYI = m.Env.PyDict_SetItem(m, tg, YP, aYH)
	a = m.M
	YQ = aYI
ud:
	YR = 0
	if YR <= YQ {
		goto ue
	}
	aR = 313
	aS = H
	aT = YR
	aU = I
	goto n
uc:
	aYJ = m.G5
	aYK = m.Env.PyObject_SetItem(m, tg, YP, aYJ)
	a = m.M
	YQ = aYK
	goto ud
ue:
	th = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYL = *(*int32)(unsafe.Add(a, uint32(th)+4))
	aYM = m.G9
	aYN = m.G1
	YS = *(*int32)(unsafe.Add(a, uint32(aYN)+uint32(_consts[279])))
	if aYL != aYM {
		goto uf
	}
	aYO = m.G5
	aYP = m.Env.PyDict_SetItem(m, th, YS, aYO)
	a = m.M
	YT = aYP
ug:
	YU = 0
	if YU <= YT {
		goto uh
	}
	aR = 314
	aS = H
	aT = YU
	aU = I
	goto n
uf:
	aYQ = m.G5
	aYR = m.Env.PyObject_SetItem(m, th, YS, aYQ)
	a = m.M
	YT = aYR
	goto ug
uh:
	ti = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYS = *(*int32)(unsafe.Add(a, uint32(ti)+4))
	aYT = m.G9
	aYU = m.G1
	YV = *(*int32)(unsafe.Add(a, uint32(aYU)+uint32(_consts[268])))
	if aYS != aYT {
		goto ui
	}
	aYV = m.G5
	aYW = m.Env.PyDict_SetItem(m, ti, YV, aYV)
	a = m.M
	YW = aYW
uj:
	YX = 0
	if YX <= YW {
		goto uk
	}
	aR = 315
	aS = H
	aT = YX
	aU = I
	goto n
ui:
	aYX = m.G5
	aYY = m.Env.PyObject_SetItem(m, ti, YV, aYX)
	a = m.M
	YW = aYY
	goto uj
uk:
	tj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aYZ = *(*int32)(unsafe.Add(a, uint32(tj)+4))
	aY0 = m.G9
	aY1 = m.G1
	YY = *(*int32)(unsafe.Add(a, uint32(aY1)+uint32(_consts[248])))
	if aYZ != aY0 {
		goto ul
	}
	aY2 = m.G5
	aY3 = m.Env.PyDict_SetItem(m, tj, YY, aY2)
	a = m.M
	YZ = aY3
um:
	Y0 = 0
	if Y0 <= YZ {
		goto un
	}
	aR = 316
	aS = H
	aT = Y0
	aU = I
	goto n
ul:
	aY4 = m.G5
	aY5 = m.Env.PyObject_SetItem(m, tj, YY, aY4)
	a = m.M
	YZ = aY5
	goto um
un:
	aY6 = m.G1
	aY7 = *(*int32)(unsafe.Add(a, uint32(aY6)+uint32(_consts[270])))
	aY8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aY9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dW = Fn5579(m, H, aY7, aY8, aY9, 0)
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
	aZa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dW)
	a = m.M
	Y1 = m.G1
	aZb = *(*int32)(unsafe.Add(a, uint32(Y1)+uint32(_consts[1])))
	aZc = *(*int32)(unsafe.Add(a, uint32(Y1)+uint32(_consts[270])))
	aZd = m.Env.PyDict_SetItem(m, aZb, aZc, dW)
	a = m.M
	if !(0 <= aZd) {
		Y2 = 0
		eB = Y2
		eC = Y2
		eD = dW
		eE = H
		eF = I
		goto Y
	}
	Y3 = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < Y3 {
		goto gY
	}
	Y4 = Y3 + -1
	*(*int32)(unsafe.Add(a, uint32(dW))) = Y4
	if Y4 != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
gY:
	tk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Y5 = *(*int32)(unsafe.Add(a, uint32(tk)))
	if 1073741823 < Y5 {
		goto gZ
	}
	Y6 = Y5 + -1
	*(*int32)(unsafe.Add(a, uint32(tk))) = Y6
	if Y6 != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, tk)
	a = m.M
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Y7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y7 {
		goto g0
	}
	Y8 = Y7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = Y8
	if Y8 != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g0:
	tl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Y9 = *(*int32)(unsafe.Add(a, uint32(tl)))
	if 1073741823 < Y9 {
		goto g1
	}
	Za = Y9 + -1
	*(*int32)(unsafe.Add(a, uint32(tl))) = Za
	if Za != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, tl)
	a = m.M
g1:
	Zb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Zb
	aZe = m.G1
	aZf = *(*int32)(unsafe.Add(a, uint32(aZe)+uint32(_consts[28])))
	tm = Fn5581(m, aZf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tm
	if tm == Zb {
		ama = I
		goto g2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tm
	fu = 1
	a8 = m.Env.PyTuple_FromArray(m, b+64, fu)
	a = m.M
	if a8 == 0 {
		ama = fu
		goto g2
	}
	tn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Zc = *(*int32)(unsafe.Add(a, uint32(tn)))
	if 1073741823 < Zc {
		goto g3
	}
	Zd = Zc + -1
	*(*int32)(unsafe.Add(a, uint32(tn))) = Zd
	if Zd != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, tn)
	a = m.M
g3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a8
	Ze = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Ze {
		Zf = a8
		goto uo
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = Ze + 1
	aZg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Zf = aZg
uo:
	Zg = Fn5574(m, Zf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Zg
	if Zg == 0 {
		goto bc
	}
	to = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Zh = *(*int32)(unsafe.Add(a, uint32(to)))
	if 1073741823 < Zh {
		goto g4
	}
	Zi = Zh + -1
	*(*int32)(unsafe.Add(a, uint32(to))) = Zi
	if Zi != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, to)
	a = m.M
g4:
	tp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tp
	aZh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	tq = Fn5575(m, tp, aZh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tq
	if tq == tp {
		goto bc
	}
	Zj = m.G1
	aZi = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Zk = *(*int32)(unsafe.Add(a, uint32(Zj)+uint32(_consts[280])))
	Zl = 0
	aZj = *(*int32)(unsafe.Add(a, uint32(Zj)+uint32(_consts[51])))
	Y = Fn5576(m, tq, aZi, Zk, Zk, Zl, aZj)
	a = m.M
	if Y == Zl {
		goto bc
	}
	aZk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aZk == a8 {
		goto g5
	}
	aZl = m.G1
	aZm = m.Env.PyDict_SetItemString(m, Y, aZl+88111, a8)
	a = m.M
	if 0 <= aZm {
		goto g5
	}
	Zm = 0
	xw = Zm
	xx = Zm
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
	i = ama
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
	Zn = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Zn {
		goto g7
	}
	Zo = Zn + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Zo
	if Zo != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
g7:
	aZn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aZo = m.G9
	aZp = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(aZp)+uint32(_consts[281])))
	if aZn != aZo {
		goto up
	}
	aZq = m.Env.PyDict_SetItem(m, Y, jH, jH)
	a = m.M
	Zp = aZq
uq:
	Zq = 0
	if Zq <= Zp {
		goto ur
	}
	kK = 320
	kL = Zq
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
	aZr = m.Env.PyObject_SetItem(m, Y, jH, jH)
	a = m.M
	Zp = aZr
	goto uq
ur:
	aZs = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aZt = m.G9
	aZu = m.G1
	jI = *(*int32)(unsafe.Add(a, uint32(aZu)+uint32(_consts[282])))
	if aZs != aZt {
		goto us
	}
	aZv = m.Env.PyDict_SetItem(m, Y, jI, jI)
	a = m.M
	Zr = aZv
ut:
	Zs = 0
	if Zs <= Zr {
		goto uu
	}
	kK = 321
	kL = Zs
	goto bd
us:
	aZw = m.Env.PyObject_SetItem(m, Y, jI, jI)
	a = m.M
	Zr = aZw
	goto ut
uu:
	aZx = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aZy = m.G9
	aZz = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(aZz)+uint32(_consts[283])))
	if aZx != aZy {
		goto uv
	}
	aZA = m.Env.PyDict_SetItem(m, Y, jJ, jJ)
	a = m.M
	Zt = aZA
uw:
	Zu = 0
	if Zu <= Zt {
		goto ux
	}
	kK = 322
	kL = Zu
	goto bd
uv:
	aZB = m.Env.PyObject_SetItem(m, Y, jJ, jJ)
	a = m.M
	Zt = aZB
	goto uw
ux:
	aZC = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aZD = m.G9
	aZE = m.G1
	jK = *(*int32)(unsafe.Add(a, uint32(aZE)+uint32(_consts[284])))
	if aZC != aZD {
		goto uy
	}
	aZF = m.Env.PyDict_SetItem(m, Y, jK, jK)
	a = m.M
	Zv = aZF
uz:
	Zw = 0
	if Zw <= Zv {
		goto uA
	}
	kK = 323
	kL = Zw
	goto bd
uy:
	aZG = m.Env.PyObject_SetItem(m, Y, jK, jK)
	a = m.M
	Zv = aZG
	goto uz
uA:
	aZH = m.G1
	aZI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZJ = *(*int32)(unsafe.Add(a, uint32(aZH)+uint32(_consts[280])))
	aZK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dX = Fn5579(m, aZI, aZJ, aZK, Y, 0)
	a = m.M
	if dX == 0 {
		tr = 0
		xw = tr
		xx = tr
		xy = tr
		goto g6
	}
	aZL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dX)
	a = m.M
	Zx = m.G1
	aZM = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[1])))
	aZN = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[280])))
	aZO = m.Env.PyDict_SetItem(m, aZM, aZN, dX)
	a = m.M
	if !(0 <= aZO) {
		Zy = 0
		xw = Zy
		xx = Zy
		xy = dX
		goto g6
	}
	Zz = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < Zz {
		goto g8
	}
	ZA = Zz + -1
	*(*int32)(unsafe.Add(a, uint32(dX))) = ZA
	if ZA != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
g8:
	ZB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ZB {
		goto g9
	}
	ZC = ZB + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ZC
	if ZC != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
g9:
	ts = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZD = *(*int32)(unsafe.Add(a, uint32(ts)))
	if 1073741823 < ZD {
		goto ha
	}
	ZE = ZD + -1
	*(*int32)(unsafe.Add(a, uint32(ts))) = ZE
	if ZE != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, ts)
	a = m.M
ha:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	tt = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ZF = *(*int32)(unsafe.Add(a, uint32(tt)))
	if 1073741823 < ZF {
		goto hb
	}
	ZG = ZF + -1
	*(*int32)(unsafe.Add(a, uint32(tt))) = ZG
	if ZG != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, tt)
	a = m.M
hb:
	ZH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ZH
	aZP = m.G1
	aZQ = *(*int32)(unsafe.Add(a, uint32(aZP)+uint32(_consts[80])))
	tu = Fn5581(m, aZQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tu
	if tu == ZH {
		al9 = fu
		goto hc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tu
	b0 = 1
	ZI = m.Env.PyTuple_FromArray(m, b+64, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ZI
	if ZI == 0 {
		al9 = b0
		goto hc
	}
	tv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ZJ = *(*int32)(unsafe.Add(a, uint32(tv)))
	if 1073741823 < ZJ {
		goto hd
	}
	ZK = ZJ + -1
	*(*int32)(unsafe.Add(a, uint32(tv))) = ZK
	if ZK != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, tv)
	a = m.M
hd:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jL
	ZL = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < ZL {
		ZM = jL
		goto uB
	}
	*(*int32)(unsafe.Add(a, uint32(jL))) = ZL + 1
	aZR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ZM = aZR
uB:
	aA = Fn5574(m, ZM)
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
	i = al9
	goto a
uC:
	tw = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ZN = *(*int32)(unsafe.Add(a, uint32(tw)))
	if 1073741823 < ZN {
		goto hf
	}
	ZO = ZN + -1
	*(*int32)(unsafe.Add(a, uint32(tw))) = ZO
	if ZO != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, tw)
	a = m.M
hf:
	tx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tx
	ty = Fn5575(m, tx, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ty
	if ty == tx {
		goto hg
	}
	ZP = m.G1
	ZQ = *(*int32)(unsafe.Add(a, uint32(ZP)+uint32(_consts[285])))
	ZR = 0
	aZS = *(*int32)(unsafe.Add(a, uint32(ZP)+uint32(_consts[51])))
	W = Fn5576(m, ty, aA, ZQ, ZQ, ZR, aZS)
	a = m.M
	if W == ZR {
		goto hg
	}
	tz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aA == tz {
		jN = tz
		goto uD
	}
	aZT = m.G1
	aZU = m.Env.PyDict_SetItemString(m, W, aZT+88111, tz)
	a = m.M
	if aZU < 0 {
		goto P
	}
	aZV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jN = aZV
uD:
	ZS = *(*int32)(unsafe.Add(a, uint32(jN)))
	if 1073741823 < ZS {
		goto hh
	}
	ZT = ZS + -1
	*(*int32)(unsafe.Add(a, uint32(jN))) = ZT
	if ZT != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, jN)
	a = m.M
hh:
	ZU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ZU
	tA = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tA
	if tA == ZU {
		goto P
	}
	ZV = m.G1
	aZW = *(*int32)(unsafe.Add(a, uint32(ZV)+uint32(_consts[286])))
	aZX = *(*int32)(unsafe.Add(a, uint32(ZV)+uint32(_consts[280])))
	aZY = m.Env.PyDict_SetItem(m, tA, aZW, aZX)
	a = m.M
	if aZY < 0 {
		goto P
	}
	ZW = m.G1
	aZZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZ0 = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[97])))
	aZ1 = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[86])))
	aZ2 = m.Env.PyDict_SetItem(m, aZZ, aZ0, aZ1)
	a = m.M
	if aZ2 < 0 {
		goto P
	}
	aZ3 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aZ4 = m.G9
	aZ5 = m.G1
	ZX = *(*int32)(unsafe.Add(a, uint32(aZ5)+uint32(_consts[91])))
	ZY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aZ3 != aZ4 {
		goto uE
	}
	aZ6 = m.Env.PyDict_SetItem(m, W, ZX, ZY)
	a = m.M
	ZZ = aZ6
uF:
	if ZZ < 0 {
		goto P
	}
	tB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Z0 = *(*int32)(unsafe.Add(a, uint32(tB)))
	if 1073741823 < Z0 {
		goto hi
	}
	Z1 = Z0 + -1
	*(*int32)(unsafe.Add(a, uint32(tB))) = Z1
	if Z1 != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, tB)
	a = m.M
hi:
	Z2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z2
	jO = 327
	aZ8 = m.G1
	aZ9 = *(*int32)(unsafe.Add(a, uint32(aZ8)+uint32(_consts[41])))
	fv = Fn5581(m, aZ9)
	a = m.M
	if fv == Z2 {
		g7 = jO
		g8 = aA
		g9 = W
		ha = b0
		goto al
	}
	tC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tC
	Z3 = m.G1
	a0a = *(*int32)(unsafe.Add(a, uint32(Z3)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0a
	gD = *(*int32)(unsafe.Add(a, uint32(Z3)+uint32(_consts[114])))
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
	al8 = 0
	xr = al8
	xs = al8
	xt = aA
	xu = W
	goto he
uE:
	aZ7 = m.Env.PyObject_SetItem(m, W, ZX, ZY)
	a = m.M
	ZZ = aZ7
	goto uF
uG:
	Z4 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < Z4 {
		Z5 = gD
		goto uH
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = Z4 + 1
	a0b = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Z5 = a0b
uH:
	a0c = m.Env.PyObject_Vectorcall(m, fv, b+68, int32(-2147483648), Z5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0c
	tD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Z6 = *(*int32)(unsafe.Add(a, uint32(tD)))
	if 1073741823 < Z6 {
		goto hj
	}
	Z7 = Z6 + -1
	*(*int32)(unsafe.Add(a, uint32(tD))) = Z7
	if Z7 != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, tD)
	a = m.M
hj:
	Z8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z8
	Z9 = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < Z9 {
		goto hk
	}
	aaa = Z9 + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = aaa
	if aaa != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
hk:
	tE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if tE == 0 {
		c = tC
		h = jO
		d = Z8
		e = aA
		f = W
		g = 0
		i = b0
		goto a
	}
	a0d = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a0e = m.G9
	a0f = m.G1
	aab = *(*int32)(unsafe.Add(a, uint32(a0f)+uint32(_consts[286])))
	if a0d != a0e {
		goto uI
	}
	a0g = m.Env.PyDict_SetItem(m, W, aab, tE)
	a = m.M
	aac = a0g
uJ:
	if aac < 0 {
		g7 = jO
		g8 = aA
		g9 = W
		ha = b0
		goto al
	}
	tF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aad = *(*int32)(unsafe.Add(a, uint32(tF)))
	if 1073741823 < aad {
		goto hl
	}
	aae = aad + -1
	*(*int32)(unsafe.Add(a, uint32(tF))) = aae
	if aae != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, tF)
	a = m.M
hl:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	a0i = *(*int32)(unsafe.Add(a, uint32(W)+4))
	a0j = m.G9
	a0k = m.G1
	aaf = *(*int32)(unsafe.Add(a, uint32(a0k)+uint32(_consts[97])))
	if a0i != a0j {
		goto uK
	}
	a0l = m.G5
	a0m = m.Env.PyDict_SetItem(m, W, aaf, a0l)
	a = m.M
	aag = a0m
uL:
	aah = 0
	if aah <= aag {
		goto uM
	}
	K = 328
	L = aA
	N = W
	O = aah
	P = b0
	goto g
uI:
	a0h = m.Env.PyObject_SetItem(m, W, aab, tE)
	a = m.M
	aac = a0h
	goto uJ
uK:
	a0n = m.G5
	a0o = m.Env.PyObject_SetItem(m, W, aaf, a0n)
	a = m.M
	aag = a0o
	goto uL
uM:
	a0p = m.G1
	a0q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0r = *(*int32)(unsafe.Add(a, uint32(a0p)+uint32(_consts[285])))
	aai = 0
	tG = Fn5579(m, a0q, a0r, aA, W, aai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tG
	if tG == aai {
		goto P
	}
	a0s = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, tG)
	a = m.M
	aaj = m.G1
	a0t = *(*int32)(unsafe.Add(a, uint32(aaj)+uint32(_consts[1])))
	a0u = *(*int32)(unsafe.Add(a, uint32(aaj)+uint32(_consts[285])))
	a0v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0w = m.Env.PyDict_SetItem(m, a0t, a0u, a0v)
	a = m.M
	if a0w < 0 {
		goto P
	}
	tH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aak = *(*int32)(unsafe.Add(a, uint32(tH)))
	if 1073741823 < aak {
		goto hm
	}
	aal = aak + -1
	*(*int32)(unsafe.Add(a, uint32(tH))) = aal
	if aal != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, tH)
	a = m.M
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aam = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aam {
		goto hn
	}
	aan = aam + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aan
	if aan != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
hn:
	tI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aao = *(*int32)(unsafe.Add(a, uint32(tI)))
	if 1073741823 < aao {
		goto ho
	}
	aap = aao + -1
	*(*int32)(unsafe.Add(a, uint32(tI))) = aap
	if aap != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, tI)
	a = m.M
ho:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aaq = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aaq {
		goto hp
	}
	aar = aaq + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aar
	if aar != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
hp:
	a0x = m.G1
	a0y = *(*int32)(unsafe.Add(a, uint32(a0x)+uint32(_consts[28])))
	fw = Fn5581(m, a0y)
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
	aas = m.Env.PyTuple_FromArray(m, b+64, dY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aas
	if aas == 0 {
		tJ = 0
		kF = tJ
		kG = tJ
		kH = fw
		kI = tJ
		kJ = dY
		goto be
	}
	aat = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < aat {
		goto hq
	}
	aau = aat + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = aau
	if aau != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
hq:
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aav = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < aav {
		goto uO
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aav + 1
uO:
	bn = Fn5574(m, dZ)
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
	aaw = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < aaw {
		goto hr
	}
	aax = aaw + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = aax
	if aax != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
hr:
	cr = Fn5575(m, 0, bn)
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
	aay = m.G1
	aaz = *(*int32)(unsafe.Add(a, uint32(aay)+uint32(_consts[287])))
	aaA = 0
	a0z = *(*int32)(unsafe.Add(a, uint32(aay)+uint32(_consts[51])))
	tL = Fn5576(m, cr, bn, aaz, aaz, aaA, a0z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tL
	if tL == aaA {
		goto aC
	}
	tM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bn == tM {
		jR = tM
		goto uP
	}
	a0A = m.G1
	a0B = m.Env.PyDict_SetItemString(m, tL, a0A+88111, tM)
	a = m.M
	if a0B < 0 {
		goto aC
	}
	a0C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jR = a0C
uP:
	aaB = *(*int32)(unsafe.Add(a, uint32(jR)))
	if 1073741823 < aaB {
		goto hs
	}
	aaC = aaB + -1
	*(*int32)(unsafe.Add(a, uint32(jR))) = aaC
	if aaC != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, jR)
	a = m.M
hs:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	tN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0D = *(*int32)(unsafe.Add(a, uint32(tN)+4))
	a0E = m.G9
	a0F = m.G1
	jS = *(*int32)(unsafe.Add(a, uint32(a0F)+uint32(_consts[219])))
	if a0D != a0E {
		goto uQ
	}
	a0G = m.Env.PyDict_SetItem(m, tN, jS, jS)
	a = m.M
	aaD = a0G
uR:
	aaE = 0
	if aaE <= aaD {
		goto uS
	}
	xo = 332
	xp = aaE
ht:
	al6 = 0
	c = al6
	h = xo
	d = al6
	e = cr
	f = bn
	g = xp
	i = dY
	goto a
aC:
	al7 = 0
	kF = al7
	kG = al7
	kH = cr
	kI = bn
	kJ = dY
	goto be
uQ:
	a0H = m.Env.PyObject_SetItem(m, tN, jS, jS)
	a = m.M
	aaD = a0H
	goto uR
uS:
	tO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0I = *(*int32)(unsafe.Add(a, uint32(tO)+4))
	a0J = m.G9
	a0K = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(a0K)+uint32(_consts[220])))
	if a0I != a0J {
		goto uT
	}
	a0L = m.Env.PyDict_SetItem(m, tO, jT, jT)
	a = m.M
	aaF = a0L
uU:
	aaG = 0
	if aaG <= aaF {
		goto uV
	}
	xo = 333
	xp = aaG
	goto ht
uT:
	a0M = m.Env.PyObject_SetItem(m, tO, jT, jT)
	a = m.M
	aaF = a0M
	goto uU
uV:
	tP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0N = *(*int32)(unsafe.Add(a, uint32(tP)+4))
	a0O = m.G9
	a0P = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(a0P)+uint32(_consts[222])))
	if a0N != a0O {
		goto uW
	}
	a0Q = m.Env.PyDict_SetItem(m, tP, jU, jU)
	a = m.M
	aaH = a0Q
uX:
	aaI = 0
	if aaI <= aaH {
		goto uY
	}
	xo = 334
	xp = aaI
	goto ht
uW:
	a0R = m.Env.PyObject_SetItem(m, tP, jU, jU)
	a = m.M
	aaH = a0R
	goto uX
uY:
	a0S = m.G1
	a0T = *(*int32)(unsafe.Add(a, uint32(a0S)+uint32(_consts[287])))
	a0U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaJ = 0
	tQ = Fn5579(m, cr, a0T, bn, a0U, aaJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tQ
	if tQ == aaJ {
		goto aC
	}
	a0V = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, tQ)
	a = m.M
	aaK = m.G1
	a0W = *(*int32)(unsafe.Add(a, uint32(aaK)+uint32(_consts[1])))
	a0X = *(*int32)(unsafe.Add(a, uint32(aaK)+uint32(_consts[287])))
	a0Y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a0Z = m.Env.PyDict_SetItem(m, a0W, a0X, a0Y)
	a = m.M
	if a0Z < 0 {
		goto aC
	}
	tR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aaL = *(*int32)(unsafe.Add(a, uint32(tR)))
	if 1073741823 < aaL {
		goto hu
	}
	aaM = aaL + -1
	*(*int32)(unsafe.Add(a, uint32(tR))) = aaM
	if aaM != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, tR)
	a = m.M
hu:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	tS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaN = *(*int32)(unsafe.Add(a, uint32(tS)))
	if 1073741823 < aaN {
		goto hv
	}
	aaO = aaN + -1
	*(*int32)(unsafe.Add(a, uint32(tS))) = aaO
	if aaO != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, tS)
	a = m.M
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aaP = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < aaP {
		goto hw
	}
	aaQ = aaP + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = aaQ
	if aaQ != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
hw:
	aaR = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < aaR {
		goto hx
	}
	aaS = aaR + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = aaS
	if aaS != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
hx:
	a00 = m.G1
	a01 = *(*int32)(unsafe.Add(a, uint32(a00)+uint32(_consts[285])))
	fx = Fn5581(m, a01)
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
	aaT = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < aaT {
		goto hy
	}
	aaU = aaT + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = aaU
	if aaU != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
hy:
	aaV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aaV {
		goto u0
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aaV + 1
u0:
	aaW = Fn5574(m, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aaW
	if aaW == 0 {
		aaX = 0
		ew = aaX
		ex = aaX
		ey = at
		ez = at
		eA = ag
		goto Z
	}
	aaY = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aaY {
		goto hz
	}
	aaZ = aaY + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = aaZ
	if aaZ != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
hz:
	a02 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = Fn5575(m, 0, a02)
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
	aa0 = m.G1
	a03 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa1 = *(*int32)(unsafe.Add(a, uint32(aa0)+uint32(_consts[288])))
	aa2 = 0
	a04 = *(*int32)(unsafe.Add(a, uint32(aa0)+uint32(_consts[51])))
	tV = Fn5576(m, ab, a03, aa1, aa1, aa2, a04)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = tV
	if tV == aa2 {
		goto hA
	}
	a05 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a05 == at {
		goto u1
	}
	a06 = m.G1
	a07 = m.Env.PyDict_SetItemString(m, tV, a06+88111, at)
	a = m.M
	if a07 < 0 {
		goto hA
	}
u1:
	aa3 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aa3 {
		goto hB
	}
	aa4 = aa3 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = aa4
	if aa4 != 0 {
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
	al5 = 0
	ew = al5
	ex = al5
	ey = at
	ez = ab
	eA = ag
	goto Z
u2:
	aa5 = m.G1
	a08 = *(*int32)(unsafe.Add(a, uint32(aa5)+uint32(_consts[286])))
	a09 = *(*int32)(unsafe.Add(a, uint32(aa5)+uint32(_consts[280])))
	a1a = m.Env.PyDict_SetItem(m, bJ, a08, a09)
	a = m.M
	if a1a < 0 {
		goto aD
	}
	aa6 = m.G1
	a1b = *(*int32)(unsafe.Add(a, uint32(aa6)+uint32(_consts[240])))
	a1c = *(*int32)(unsafe.Add(a, uint32(aa6)+uint32(_consts[287])))
	a1d = m.Env.PyDict_SetItem(m, bJ, a1b, a1c)
	a = m.M
	if a1d < 0 {
		goto aD
	}
	aa7 = m.G1
	a1e = *(*int32)(unsafe.Add(a, uint32(aa7)+uint32(_consts[85])))
	a1f = *(*int32)(unsafe.Add(a, uint32(aa7)+uint32(_consts[58])))
	a1g = m.Env.PyDict_SetItem(m, bJ, a1e, a1f)
	a = m.M
	if a1g < 0 {
		goto aD
	}
	tW = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a1h = *(*int32)(unsafe.Add(a, uint32(tW)+4))
	a1i = m.G9
	a1j = m.G1
	aa8 = *(*int32)(unsafe.Add(a, uint32(a1j)+uint32(_consts[91])))
	if a1h != a1i {
		goto u3
	}
	a1k = m.Env.PyDict_SetItem(m, tW, aa8, bJ)
	a = m.M
	aa9 = a1k
u4:
	if aa9 < 0 {
		goto aD
	}
	aba = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aba {
		goto hC
	}
	abb = aba + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = abb
	if abb != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
hC:
	a1m = m.G1
	a1n = *(*int32)(unsafe.Add(a, uint32(a1m)+uint32(_consts[41])))
	abc = Fn5581(m, a1n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = abc
	jX = 338
	if abc == 0 {
		goto hD
	}
	a1o = m.G1
	a1p = *(*int32)(unsafe.Add(a, uint32(a1o)+uint32(_consts[280])))
	cs = Fn5581(m, a1p)
	a = m.M
	if cs == 0 {
		goto hD
	}
	a1q = m.G1
	abd = *(*int32)(unsafe.Add(a, uint32(a1q)+uint32(_consts[281])))
	a1r = *(*int32)(unsafe.Add(a, uint32(cs)+4))
	abe = *(*int32)(unsafe.Add(a, uint32(a1r)+72))
	if abe == 0 {
		goto u5
	}
	a1s = m.T0[abe].(func(*base.Module, int32, int32) int32)(m, cs, abd)
	a = m.M
	d0 = a1s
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
	al4 = 0
	ew = al4
	ex = al4
	ey = bJ
	ez = ab
	eA = ag
	goto Z
u3:
	a1l = m.Env.PyObject_SetItem(m, tW, aa8, bJ)
	a = m.M
	aa9 = a1l
	goto u4
hD:
	al3 = 0
	f2 = al3
	f3 = jX
	f4 = al3
	f5 = ab
	f6 = ag
	goto U
u5:
	a1t = m.Env.PyObject_GetAttr(m, cs, abd)
	a = m.M
	d0 = a1t
	goto u6
u7:
	abf = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < abf {
		goto hE
	}
	abg = abf + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = abg
	if abg != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d0
	abh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = abh
	abi = m.G1
	a1u = *(*int32)(unsafe.Add(a, uint32(abi)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1u
	d1 = *(*int32)(unsafe.Add(a, uint32(abi)+uint32(_consts[199])))
	if d1 != 0 {
		goto u8
	}
	abr = d0
u9:
	abs = 0
	c = abh
	h = jX
	d = abs
	e = abs
	f = ab
	g = abr
	i = ag
	goto a
va:
	tY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a1w = *(*int32)(unsafe.Add(a, uint32(tY)+4))
	a1x = m.G9
	a1y = m.G1
	abt = *(*int32)(unsafe.Add(a, uint32(a1y)+uint32(_consts[286])))
	if a1w != a1x {
		goto vb
	}
	a1z = m.Env.PyDict_SetItem(m, tY, abt, d2)
	a = m.M
	abu = a1z
vc:
	if 0 <= abu {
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
	abj = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < abj {
		goto ve
	}
	*(*int32)(unsafe.Add(a, uint32(d1))) = abj + 1
ve:
	a1v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d2 = m.Env.PyObject_Vectorcall(m, a1v, b+68, int32(-2147483648), d1)
	a = m.M
	abk = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < abk {
		goto hF
	}
	abl = abk + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = abl
	if abl != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
hF:
	abm = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < abm {
		goto hG
	}
	abn = abm + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = abn
	if abn != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
hG:
	tX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	abo = *(*int32)(unsafe.Add(a, uint32(tX)))
	if 1073741823 < abo {
		goto hH
	}
	abp = abo + -1
	*(*int32)(unsafe.Add(a, uint32(tX))) = abp
	if abp != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, tX)
	a = m.M
hH:
	abq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = abq
	if d2 != 0 {
		goto va
	}
	abr = abq
	goto u9
vb:
	a1A = m.Env.PyObject_SetItem(m, tY, abt, d2)
	a = m.M
	abu = a1A
	goto vc
vd:
	abv = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < abv {
		goto hI
	}
	abw = abv + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = abw
	if abw != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
hI:
	gE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = gE
	jY = 339
	a1B = m.G1
	a1C = *(*int32)(unsafe.Add(a, uint32(a1B)+uint32(_consts[41])))
	fy = Fn5581(m, a1C)
	a = m.M
	if fy == gE {
		amb = jY
		amc = gE
		amd = ab
		ame = ag
		goto gU
	}
	a1D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1D
	abx = m.G1
	a1E = *(*int32)(unsafe.Add(a, uint32(abx)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a1E
	d3 = *(*int32)(unsafe.Add(a, uint32(abx)+uint32(_consts[114])))
	if d3 == 0 {
		hf = fy
		hg = jY
		hh = gE
		hi = ab
		hj = ag
		goto ai
	}
	aby = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < aby {
		goto vf
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = aby + 1
vf:
	d4 = m.Env.PyObject_Vectorcall(m, fy, b+68, int32(-2147483648), d3)
	a = m.M
	a1F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5561(m, a1F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	abz = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < abz {
		goto hJ
	}
	abA = abz + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = abA
	if abA != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
hJ:
	abB = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < abB {
		goto hK
	}
	abC = abB + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = abC
	if abC != 0 {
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
	a1G = *(*int32)(unsafe.Add(a, uint32(t0)+4))
	a1H = m.G9
	a1I = m.G1
	abD = *(*int32)(unsafe.Add(a, uint32(a1I)+uint32(_consts[240])))
	if a1G != a1H {
		goto vg
	}
	a1J = m.Env.PyDict_SetItem(m, t0, abD, d4)
	a = m.M
	abE = a1J
vh:
	if 0 <= abE {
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
	a1K = m.Env.PyObject_SetItem(m, t0, abD, d4)
	a = m.M
	abE = a1K
	goto vh
vi:
	abF = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < abF {
		goto hL
	}
	abG = abF + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = abG
	if abG != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
hL:
	a1L = m.G1
	a1M = *(*int32)(unsafe.Add(a, uint32(a1L)+uint32(_consts[288])))
	a1N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a1O = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d5 = Fn5579(m, ab, a1M, a1N, a1O, 0)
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
	a1P = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d5)
	a = m.M
	abH = m.G1
	a1Q = *(*int32)(unsafe.Add(a, uint32(abH)+uint32(_consts[1])))
	a1R = *(*int32)(unsafe.Add(a, uint32(abH)+uint32(_consts[288])))
	a1S = m.Env.PyDict_SetItem(m, a1Q, a1R, d5)
	a = m.M
	if !(0 <= a1S) {
		abI = 0
		ew = abI
		ex = abI
		ey = d5
		ez = ab
		eA = ag
		goto Z
	}
	abJ = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < abJ {
		goto hM
	}
	abK = abJ + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = abK
	if abK != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
hM:
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	abL = *(*int32)(unsafe.Add(a, uint32(t2)))
	if 1073741823 < abL {
		goto hN
	}
	abM = abL + -1
	*(*int32)(unsafe.Add(a, uint32(t2))) = abM
	if abM != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, t2)
	a = m.M
hN:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	abN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < abN {
		goto hO
	}
	abO = abN + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = abO
	if abO != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
hO:
	t3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abP = *(*int32)(unsafe.Add(a, uint32(t3)))
	if 1073741823 < abP {
		goto hP
	}
	abQ = abP + -1
	*(*int32)(unsafe.Add(a, uint32(t3))) = abQ
	if abQ != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, t3)
	a = m.M
hP:
	abR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = abR
	a1T = m.G1
	a1U = *(*int32)(unsafe.Add(a, uint32(a1T)+uint32(_consts[285])))
	t4 = Fn5581(m, a1U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t4
	if t4 == abR {
		al2 = ag
		goto hQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t4
	a9 = 1
	ba = m.Env.PyTuple_FromArray(m, b+64, a9)
	a = m.M
	if ba == 0 {
		al2 = a9
		goto hQ
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abS = *(*int32)(unsafe.Add(a, uint32(t5)))
	if 1073741823 < abS {
		goto hR
	}
	abT = abS + -1
	*(*int32)(unsafe.Add(a, uint32(t5))) = abT
	if abT != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, t5)
	a = m.M
hR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ba
	abU = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < abU {
		abV = ba
		goto vj
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = abU + 1
	a1V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abV = a1V
vj:
	abW = Fn5574(m, abV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = abW
	if abW == 0 {
		goto bf
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abX = *(*int32)(unsafe.Add(a, uint32(t6)))
	if 1073741823 < abX {
		goto hS
	}
	abY = abX + -1
	*(*int32)(unsafe.Add(a, uint32(t6))) = abY
	if abY != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, t6)
	a = m.M
hS:
	t7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t7
	a1W = *(*int32)(unsafe.Add(a, uint32(b)+40))
	t8 = Fn5575(m, t7, a1W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t8
	if t8 == t7 {
		goto bf
	}
	abZ = m.G1
	a1X = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ab0 = *(*int32)(unsafe.Add(a, uint32(abZ)+uint32(_consts[289])))
	ab1 = 0
	a1Y = *(*int32)(unsafe.Add(a, uint32(abZ)+uint32(_consts[51])))
	Z = Fn5576(m, t8, a1X, ab0, ab0, ab1, a1Y)
	a = m.M
	if Z == ab1 {
		goto bf
	}
	a1Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a1Z == ba {
		goto hT
	}
	a10 = m.G1
	a11 = m.Env.PyDict_SetItemString(m, Z, a10+88111, ba)
	a = m.M
	if 0 <= a11 {
		goto hT
	}
	ab2 = 0
	kB = ab2
	kC = ab2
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
	i = al2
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
	ab3 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ab3 {
		goto hU
	}
	ab4 = ab3 + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = ab4
	if ab4 != 0 {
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
	ab5 = m.G1
	a12 = *(*int32)(unsafe.Add(a, uint32(ab5)+uint32(_consts[286])))
	a13 = *(*int32)(unsafe.Add(a, uint32(ab5)+uint32(_consts[280])))
	a14 = m.Env.PyDict_SetItem(m, b1, a12, a13)
	a = m.M
	if a14 < 0 {
		goto bh
	}
	ab6 = m.G1
	a15 = *(*int32)(unsafe.Add(a, uint32(ab6)+uint32(_consts[290])))
	a16 = *(*int32)(unsafe.Add(a, uint32(ab6)+uint32(_consts[58])))
	a17 = m.Env.PyDict_SetItem(m, b1, a15, a16)
	a = m.M
	if a17 < 0 {
		goto bh
	}
	a18 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a19 = m.G9
	a2a = m.G1
	ab7 = *(*int32)(unsafe.Add(a, uint32(a2a)+uint32(_consts[91])))
	if a18 != a19 {
		goto vk
	}
	a2b = m.Env.PyDict_SetItem(m, Z, ab7, b1)
	a = m.M
	ab8 = a2b
vl:
	if ab8 < 0 {
		goto bh
	}
	ab9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ab9 {
		goto hV
	}
	aca = ab9 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = aca
	if aca != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
hV:
	fz = 344
	a2d = m.G1
	a2e = *(*int32)(unsafe.Add(a, uint32(a2d)+uint32(_consts[41])))
	ct = Fn5581(m, a2e)
	a = m.M
	if ct == 0 {
		hp = fz
		hq = Z
		hr = a9
		goto ah
	}
	a2f = m.G1
	a2g = *(*int32)(unsafe.Add(a, uint32(a2f)+uint32(_consts[280])))
	gF = Fn5581(m, a2g)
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
	al1 = 0
	kB = al1
	kC = al1
	kD = b1
	goto bg
vk:
	a2c = m.Env.PyObject_SetItem(m, Z, ab7, b1)
	a = m.M
	ab8 = a2c
	goto vl
vm:
	a2h = m.G1
	acb = *(*int32)(unsafe.Add(a, uint32(a2h)+uint32(_consts[282])))
	a2i = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	acc = *(*int32)(unsafe.Add(a, uint32(a2i)+72))
	if acc == 0 {
		goto vn
	}
	a2j = m.T0[acc].(func(*base.Module, int32, int32) int32)(m, gF, acb)
	a = m.M
	d6 = a2j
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
	a2k = m.Env.PyObject_GetAttr(m, gF, acb)
	a = m.M
	d6 = a2k
	goto vo
vp:
	ub = *(*int32)(unsafe.Add(a, uint32(b)+52))
	acd = *(*int32)(unsafe.Add(a, uint32(ub)))
	if 1073741823 < acd {
		goto hW
	}
	ace = acd + -1
	*(*int32)(unsafe.Add(a, uint32(ub))) = ace
	if ace != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, ub)
	a = m.M
hW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d6
	uc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uc
	acf = m.G1
	a2l = *(*int32)(unsafe.Add(a, uint32(acf)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2l
	gG = *(*int32)(unsafe.Add(a, uint32(acf)+uint32(_consts[199])))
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
	acg = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < acg {
		ach = gG
		goto vq
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = acg + 1
	a2m = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ach = a2m
vq:
	d7 = m.Env.PyObject_Vectorcall(m, ct, b+68, int32(-2147483648), ach)
	a = m.M
	aci = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < aci {
		goto hX
	}
	acj = aci + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = acj
	if acj != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
hX:
	ud = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ack = *(*int32)(unsafe.Add(a, uint32(ud)))
	if 1073741823 < ack {
		goto hY
	}
	acl = ack + -1
	*(*int32)(unsafe.Add(a, uint32(ud))) = acl
	if acl != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, ud)
	a = m.M
hY:
	acm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = acm
	acn = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < acn {
		goto hZ
	}
	aco = acn + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = aco
	if aco != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
hZ:
	if d7 == 0 {
		c = uc
		h = fz
		d = acm
		e = Z
		f = 0
		g = 0
		i = a9
		goto a
	}
	a2n = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a2o = m.G9
	a2p = m.G1
	acp = *(*int32)(unsafe.Add(a, uint32(a2p)+uint32(_consts[286])))
	if a2n != a2o {
		goto vr
	}
	a2q = m.Env.PyDict_SetItem(m, Z, acp, d7)
	a = m.M
	acq = a2q
vs:
	if 0 <= acq {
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
	a2r = m.Env.PyObject_SetItem(m, Z, acp, d7)
	a = m.M
	acq = a2r
	goto vs
vt:
	acr = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < acr {
		goto h0
	}
	acs = acr + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = acs
	if acs != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
h0:
	a2s = m.G1
	a2t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a2u = *(*int32)(unsafe.Add(a, uint32(a2s)+uint32(_consts[289])))
	a2v = *(*int32)(unsafe.Add(a, uint32(b)+40))
	d8 = Fn5579(m, a2t, a2u, a2v, Z, 0)
	a = m.M
	if d8 == 0 {
		uf = 0
		kB = uf
		kC = uf
		kD = uf
		goto bg
	}
	a2w = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d8)
	a = m.M
	act = m.G1
	a2x = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[1])))
	a2y = *(*int32)(unsafe.Add(a, uint32(act)+uint32(_consts[289])))
	a2z = m.Env.PyDict_SetItem(m, a2x, a2y, d8)
	a = m.M
	if !(0 <= a2z) {
		acu = 0
		kB = acu
		kC = acu
		kD = d8
		goto bg
	}
	acv = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < acv {
		goto h1
	}
	acw = acv + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = acw
	if acw != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
h1:
	acx = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < acx {
		goto h2
	}
	acy = acx + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = acy
	if acy != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h2:
	ug = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acz = *(*int32)(unsafe.Add(a, uint32(ug)))
	if 1073741823 < acz {
		goto h3
	}
	acA = acz + -1
	*(*int32)(unsafe.Add(a, uint32(ug))) = acA
	if acA != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, ug)
	a = m.M
h3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	uh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	acB = *(*int32)(unsafe.Add(a, uint32(uh)))
	if 1073741823 < acB {
		goto h4
	}
	acC = acB + -1
	*(*int32)(unsafe.Add(a, uint32(uh))) = acC
	if acC != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, uh)
	a = m.M
h4:
	acD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = acD
	a2A = m.G1
	a2B = *(*int32)(unsafe.Add(a, uint32(a2A)+uint32(_consts[289])))
	ui = Fn5581(m, a2B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ui
	if ui == acD {
		al0 = a9
		goto h5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ui
	gH = 1
	acE = m.Env.PyTuple_FromArray(m, b+64, gH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = acE
	if acE == 0 {
		al0 = gH
		goto h5
	}
	uj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	acF = *(*int32)(unsafe.Add(a, uint32(uj)))
	if 1073741823 < acF {
		goto h6
	}
	acG = acF + -1
	*(*int32)(unsafe.Add(a, uint32(uj))) = acG
	if acG != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, uj)
	a = m.M
h6:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j1
	acH = *(*int32)(unsafe.Add(a, uint32(j1)))
	if 1073741823 < acH {
		acI = j1
		goto vu
	}
	*(*int32)(unsafe.Add(a, uint32(j1))) = acH + 1
	a2C = *(*int32)(unsafe.Add(a, uint32(b)+40))
	acI = a2C
vu:
	bo = Fn5574(m, acI)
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
	i = al0
	goto a
vv:
	uk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	acJ = *(*int32)(unsafe.Add(a, uint32(uk)))
	if 1073741823 < acJ {
		goto h8
	}
	acK = acJ + -1
	*(*int32)(unsafe.Add(a, uint32(uk))) = acK
	if acK != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, uk)
	a = m.M
h8:
	ul = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ul
	um = Fn5575(m, ul, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = um
	if um == ul {
		goto h9
	}
	acL = m.G1
	acM = *(*int32)(unsafe.Add(a, uint32(acL)+uint32(_consts[291])))
	acN = 0
	a2D = *(*int32)(unsafe.Add(a, uint32(acL)+uint32(_consts[51])))
	an = Fn5576(m, um, bo, acM, acM, acN, a2D)
	a = m.M
	if an == acN {
		goto h9
	}
	un = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bo == un {
		j3 = un
		goto vw
	}
	a2E = m.G1
	a2F = m.Env.PyDict_SetItemString(m, an, a2E+88111, un)
	a = m.M
	if a2F < 0 {
		goto Q
	}
	a2G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	j3 = a2G
vw:
	acO = *(*int32)(unsafe.Add(a, uint32(j3)))
	if 1073741823 < acO {
		goto ia
	}
	acP = acO + -1
	*(*int32)(unsafe.Add(a, uint32(j3))) = acP
	if acP != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, j3)
	a = m.M
ia:
	acQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = acQ
	uo = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uo
	if uo == acQ {
		goto Q
	}
	acR = m.G1
	a2H = *(*int32)(unsafe.Add(a, uint32(acR)+uint32(_consts[290])))
	a2I = *(*int32)(unsafe.Add(a, uint32(acR)+uint32(_consts[292])))
	a2J = m.Env.PyDict_SetItem(m, uo, a2H, a2I)
	a = m.M
	if a2J < 0 {
		goto Q
	}
	acS = m.G1
	a2K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a2L = *(*int32)(unsafe.Add(a, uint32(acS)+uint32(_consts[293])))
	a2M = *(*int32)(unsafe.Add(a, uint32(acS)+uint32(_consts[86])))
	a2N = m.Env.PyDict_SetItem(m, a2K, a2L, a2M)
	a = m.M
	if a2N < 0 {
		goto Q
	}
	a2O = *(*int32)(unsafe.Add(a, uint32(an)+4))
	a2P = m.G9
	a2Q = m.G1
	acT = *(*int32)(unsafe.Add(a, uint32(a2Q)+uint32(_consts[91])))
	acU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a2O != a2P {
		goto vx
	}
	a2R = m.Env.PyDict_SetItem(m, an, acT, acU)
	a = m.M
	acV = a2R
vy:
	if acV < 0 {
		goto Q
	}
	up = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acW = *(*int32)(unsafe.Add(a, uint32(up)))
	if 1073741823 < acW {
		goto ib
	}
	acX = acW + -1
	*(*int32)(unsafe.Add(a, uint32(up))) = acX
	if acX != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, up)
	a = m.M
ib:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	a2T = *(*int32)(unsafe.Add(a, uint32(an)+4))
	a2U = m.G9
	acY = m.G1
	acZ = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[294])))
	ac0 = *(*int32)(unsafe.Add(a, uint32(acY)+uint32(_consts[290])))
	if a2T != a2U {
		goto vz
	}
	a2V = m.Env.PyDict_SetItem(m, an, ac0, acZ)
	a = m.M
	ac1 = a2V
vA:
	ac2 = 0
	if ac2 <= ac1 {
		goto vB
	}
	alW = 349
	alX = ac2
vC:
	alY = 0
	c = alY
	h = alW
	d = alY
	e = bo
	f = an
	g = alX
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
	alZ = 0
	xk = alZ
	xl = alZ
	xm = bo
	xn = an
	goto h7
vx:
	a2S = m.Env.PyObject_SetItem(m, an, acT, acU)
	a = m.M
	acV = a2S
	goto vy
vz:
	a2W = m.Env.PyObject_SetItem(m, an, ac0, acZ)
	a = m.M
	ac1 = a2W
	goto vA
vB:
	a2X = *(*int32)(unsafe.Add(a, uint32(an)+4))
	a2Y = m.G9
	a2Z = m.G1
	ac3 = *(*int32)(unsafe.Add(a, uint32(a2Z)+uint32(_consts[293])))
	if a2X != a2Y {
		goto vD
	}
	a20 = m.G5
	a21 = m.Env.PyDict_SetItem(m, an, ac3, a20)
	a = m.M
	ac4 = a21
vE:
	ac5 = 0
	if ac5 <= ac4 {
		goto vF
	}
	alW = 350
	alX = ac5
	goto vC
vD:
	a22 = m.G5
	a23 = m.Env.PyObject_SetItem(m, an, ac3, a22)
	a = m.M
	ac4 = a23
	goto vE
vF:
	a24 = m.G1
	a25 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a26 = *(*int32)(unsafe.Add(a, uint32(a24)+uint32(_consts[291])))
	ac6 = 0
	uq = Fn5579(m, a25, a26, bo, an, ac6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uq
	if uq == ac6 {
		goto Q
	}
	a27 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uq)
	a = m.M
	ac7 = m.G1
	a28 = *(*int32)(unsafe.Add(a, uint32(ac7)+uint32(_consts[1])))
	a29 = *(*int32)(unsafe.Add(a, uint32(ac7)+uint32(_consts[291])))
	a3a = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a3b = m.Env.PyDict_SetItem(m, a28, a29, a3a)
	a = m.M
	if a3b < 0 {
		goto Q
	}
	ur = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac8 = *(*int32)(unsafe.Add(a, uint32(ur)))
	if 1073741823 < ac8 {
		goto ic
	}
	ac9 = ac8 + -1
	*(*int32)(unsafe.Add(a, uint32(ur))) = ac9
	if ac9 != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, ur)
	a = m.M
ic:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ada = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < ada {
		goto id
	}
	adb = ada + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = adb
	if adb != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
id:
	us = *(*int32)(unsafe.Add(a, uint32(b)+40))
	adc = *(*int32)(unsafe.Add(a, uint32(us)))
	if 1073741823 < adc {
		goto ie
	}
	add = adc + -1
	*(*int32)(unsafe.Add(a, uint32(us))) = add
	if add != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, us)
	a = m.M
ie:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ade = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ade {
		goto ig
	}
	adf = ade + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = adf
	if adf != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
ig:
	a3c = m.G1
	a3d = *(*int32)(unsafe.Add(a, uint32(a3c)+uint32(_consts[80])))
	fA = Fn5581(m, a3d)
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
	adg = m.Env.PyTuple_FromArray(m, b+64, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = adg
	if adg == 0 {
		ut = 0
		fO = ut
		fP = ut
		fQ = fA
		fR = ut
		fS = bK
		goto am
	}
	adh = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < adh {
		goto ih
	}
	adi = adh + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = adi
	if adi != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
ih:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	adj = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < adj {
		goto vH
	}
	*(*int32)(unsafe.Add(a, uint32(d9))) = adj + 1
vH:
	aI = Fn5574(m, d9)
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
	adk = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < adk {
		goto ii
	}
	adl = adk + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = adl
	if adl != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
ii:
	bp = Fn5575(m, 0, aI)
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
	adm = m.G1
	adn = *(*int32)(unsafe.Add(a, uint32(adm)+uint32(_consts[295])))
	ado = 0
	a3e = *(*int32)(unsafe.Add(a, uint32(adm)+uint32(_consts[51])))
	uw = Fn5576(m, bp, aI, adn, adn, ado, a3e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uw
	if uw == ado {
		goto R
	}
	ux = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if aI == ux {
		j5 = ux
		goto vI
	}
	a3f = m.G1
	a3g = m.Env.PyDict_SetItemString(m, uw, a3f+88111, ux)
	a = m.M
	if a3g < 0 {
		goto R
	}
	a3h = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j5 = a3h
vI:
	adp = *(*int32)(unsafe.Add(a, uint32(j5)))
	if 1073741823 < adp {
		goto ij
	}
	adq = adp + -1
	*(*int32)(unsafe.Add(a, uint32(j5))) = adq
	if adq != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, j5)
	a = m.M
ij:
	adr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = adr
	uy = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uy
	if uy == adr {
		goto R
	}
	ads = m.G1
	a3i = *(*int32)(unsafe.Add(a, uint32(ads)+uint32(_consts[296])))
	a3j = *(*int32)(unsafe.Add(a, uint32(ads)+uint32(_consts[86])))
	a3k = m.Env.PyDict_SetItem(m, uy, a3i, a3j)
	a = m.M
	if a3k < 0 {
		goto R
	}
	adt = m.G1
	a3l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a3m = *(*int32)(unsafe.Add(a, uint32(adt)+uint32(_consts[297])))
	a3n = *(*int32)(unsafe.Add(a, uint32(adt)+uint32(_consts[298])))
	a3o = m.Env.PyDict_SetItem(m, a3l, a3m, a3n)
	a = m.M
	if a3o < 0 {
		goto R
	}
	uz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a3p = *(*int32)(unsafe.Add(a, uint32(uz)+4))
	a3q = m.G9
	a3r = m.G1
	adu = *(*int32)(unsafe.Add(a, uint32(a3r)+uint32(_consts[91])))
	adv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a3p != a3q {
		goto vJ
	}
	a3s = m.Env.PyDict_SetItem(m, uz, adu, adv)
	a = m.M
	adw = a3s
vK:
	if adw < 0 {
		goto R
	}
	uA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	adx = *(*int32)(unsafe.Add(a, uint32(uA)))
	if 1073741823 < adx {
		goto ik
	}
	ady = adx + -1
	*(*int32)(unsafe.Add(a, uint32(uA))) = ady
	if ady != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, uA)
	a = m.M
ik:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	uB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a3u = *(*int32)(unsafe.Add(a, uint32(uB)+4))
	a3v = m.G9
	a3w = m.G1
	adz = *(*int32)(unsafe.Add(a, uint32(a3w)+uint32(_consts[296])))
	if a3u != a3v {
		goto vL
	}
	a3x = m.G5
	a3y = m.Env.PyDict_SetItem(m, uB, adz, a3x)
	a = m.M
	adA = a3y
vM:
	uC = 0
	if uC <= adA {
		goto vN
	}
	adB = 0
	c = adB
	h = 354
	d = adB
	e = bp
	f = aI
	g = uC
	i = bK
	goto a
R:
	alV = 0
	fO = alV
	fP = alV
	fQ = bp
	fR = aI
	fS = bK
	goto am
vJ:
	a3t = m.Env.PyObject_SetItem(m, uz, adu, adv)
	a = m.M
	adw = a3t
	goto vK
vL:
	a3z = m.G5
	a3A = m.Env.PyObject_SetItem(m, uB, adz, a3z)
	a = m.M
	adA = a3A
	goto vM
vN:
	j6 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j6
	if j6 == 0 {
		adC = 0
		c = adC
		h = 355
		d = adC
		e = bp
		f = aI
		g = uC
		i = bK
		goto a
	}
	uD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a3B = *(*int32)(unsafe.Add(a, uint32(uD)+4))
	a3C = m.G9
	a3D = m.G1
	adD = *(*int32)(unsafe.Add(a, uint32(a3D)+uint32(_consts[297])))
	if a3B != a3C {
		goto vO
	}
	a3E = m.Env.PyDict_SetItem(m, uD, adD, j6)
	a = m.M
	adE = a3E
vP:
	if 0 <= adE {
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
	a3F = m.Env.PyObject_SetItem(m, uD, adD, j6)
	a = m.M
	adE = a3F
	goto vP
vQ:
	uF = *(*int32)(unsafe.Add(a, uint32(b)+40))
	adF = *(*int32)(unsafe.Add(a, uint32(uF)))
	if 1073741823 < adF {
		goto il
	}
	adG = adF + -1
	*(*int32)(unsafe.Add(a, uint32(uF))) = adG
	if adG != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, uF)
	a = m.M
il:
	uG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uG
	a3G = m.G1
	a3H = *(*int32)(unsafe.Add(a, uint32(a3G)+uint32(_consts[295])))
	a3I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	uH = Fn5579(m, bp, a3H, aI, a3I, uG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uH
	if uH == uG {
		goto R
	}
	a3J = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uH)
	a = m.M
	adH = m.G1
	a3K = *(*int32)(unsafe.Add(a, uint32(adH)+uint32(_consts[1])))
	a3L = *(*int32)(unsafe.Add(a, uint32(adH)+uint32(_consts[295])))
	a3M = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a3N = m.Env.PyDict_SetItem(m, a3K, a3L, a3M)
	a = m.M
	if !(0 <= a3N) {
		adI = 0
		fO = adI
		fP = adI
		fQ = bp
		fR = aI
		fS = bK
		goto am
	}
	uI = *(*int32)(unsafe.Add(a, uint32(b)+40))
	adJ = *(*int32)(unsafe.Add(a, uint32(uI)))
	if 1073741823 < adJ {
		goto im
	}
	adK = adJ + -1
	*(*int32)(unsafe.Add(a, uint32(uI))) = adK
	if adK != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, uI)
	a = m.M
im:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adL = *(*int32)(unsafe.Add(a, uint32(uJ)))
	if 1073741823 < adL {
		goto in
	}
	adM = adL + -1
	*(*int32)(unsafe.Add(a, uint32(uJ))) = adM
	if adM != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, uJ)
	a = m.M
in:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	adN = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < adN {
		goto io
	}
	adO = adN + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = adO
	if adO != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
io:
	adP = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < adP {
		goto ip
	}
	adQ = adP + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = adQ
	if adQ != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ip:
	b2 = 358
	a3O = m.G1
	a3P = *(*int32)(unsafe.Add(a, uint32(a3O)+uint32(_consts[295])))
	fB = Fn5581(m, a3P)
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
	adR = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < adR {
		goto iq
	}
	adS = adR + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = adS
	if adS != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
iq:
	adT = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < adT {
		goto vR
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = adT + 1
vR:
	adU = Fn5574(m, au)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = adU
	if adU == 0 {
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
	adV = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < adV {
		goto ir
	}
	adW = adV + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = adW
	if adW != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ir:
	a3Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bq = Fn5575(m, 0, a3Q)
	a = m.M
	if bq == 0 {
		adX = 0
		s = adX
		t = b2
		u = adX
		v = au
		w = bL
		goto c
	}
	adY = m.G1
	a3R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adZ = *(*int32)(unsafe.Add(a, uint32(adY)+uint32(_consts[299])))
	ad0 = 0
	a3S = *(*int32)(unsafe.Add(a, uint32(adY)+uint32(_consts[51])))
	uL = Fn5576(m, bq, a3R, adZ, adZ, ad0, a3S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uL
	if uL == ad0 {
		goto is
	}
	a3T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a3T == au {
		goto vS
	}
	a3U = m.G1
	a3V = m.Env.PyDict_SetItemString(m, uL, a3U+88111, au)
	a = m.M
	if a3V < 0 {
		goto is
	}
vS:
	ad1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < ad1 {
		goto it
	}
	ad2 = ad1 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = ad2
	if ad2 != 0 {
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
	ad3 = m.G1
	a3W = *(*int32)(unsafe.Add(a, uint32(ad3)+uint32(_consts[300])))
	a3X = *(*int32)(unsafe.Add(a, uint32(ad3)+uint32(_consts[58])))
	a3Y = m.Env.PyDict_SetItem(m, cu, a3W, a3X)
	a = m.M
	if a3Y < 0 {
		goto iu
	}
	uM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a3Z = *(*int32)(unsafe.Add(a, uint32(uM)+4))
	a30 = m.G9
	a31 = m.G1
	ad4 = *(*int32)(unsafe.Add(a, uint32(a31)+uint32(_consts[91])))
	if a3Z != a30 {
		goto vT
	}
	a32 = m.Env.PyDict_SetItem(m, uM, ad4, cu)
	a = m.M
	ad5 = a32
vU:
	if ad5 < 0 {
		goto iu
	}
	ad6 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ad6 {
		goto iv
	}
	ad7 = ad6 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ad7
	if ad7 != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
iv:
	a34 = m.G1
	a35 = *(*int32)(unsafe.Add(a, uint32(a34)+uint32(_consts[299])))
	a36 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a37 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ad8 = 0
	ea = Fn5579(m, bq, a35, a36, a37, ad8)
	a = m.M
	if ea == ad8 {
		hF = b2
		hG = bq
		hH = bL
		goto ad
	}
	a38 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ea)
	a = m.M
	ad9 = m.G1
	a39 = *(*int32)(unsafe.Add(a, uint32(ad9)+uint32(_consts[1])))
	a4a = *(*int32)(unsafe.Add(a, uint32(ad9)+uint32(_consts[299])))
	a4b = m.Env.PyDict_SetItem(m, a39, a4a, ea)
	a = m.M
	if 0 <= a4b {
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
	a33 = m.Env.PyObject_SetItem(m, uM, ad4, cu)
	a = m.M
	ad5 = a33
	goto vU
vV:
	aea = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < aea {
		goto iw
	}
	aeb = aea + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = aeb
	if aeb != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
iw:
	uO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aec = *(*int32)(unsafe.Add(a, uint32(uO)))
	if 1073741823 < aec {
		goto ix
	}
	aed = aec + -1
	*(*int32)(unsafe.Add(a, uint32(uO))) = aed
	if aed != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, uO)
	a = m.M
ix:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	aee = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < aee {
		goto iy
	}
	aef = aee + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = aef
	if aef != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
iy:
	uP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aeg = *(*int32)(unsafe.Add(a, uint32(uP)))
	if 1073741823 < aeg {
		goto iz
	}
	aeh = aeg + -1
	*(*int32)(unsafe.Add(a, uint32(uP))) = aeh
	if aeh != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, uP)
	a = m.M
iz:
	aei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aei
	a4c = m.G1
	a4d = *(*int32)(unsafe.Add(a, uint32(a4c)+uint32(_consts[295])))
	uQ = Fn5581(m, a4d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uQ
	eb = 362
	if uQ == aei {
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
	aej = *(*int32)(unsafe.Add(a, uint32(uR)))
	if 1073741823 < aej {
		goto iA
	}
	aek = aej + -1
	*(*int32)(unsafe.Add(a, uint32(uR))) = aek
	if aek != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, uR)
	a = m.M
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = br
	ael = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ael {
		aem = br
		goto vW
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ael + 1
	a4e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aem = a4e
vW:
	aen = Fn5574(m, aem)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aen
	if aen == 0 {
		goto bj
	}
	uS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aeo = *(*int32)(unsafe.Add(a, uint32(uS)))
	if 1073741823 < aeo {
		goto iB
	}
	aep = aeo + -1
	*(*int32)(unsafe.Add(a, uint32(uS))) = aep
	if aep != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, uS)
	a = m.M
iB:
	uT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uT
	a4f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	uU = Fn5575(m, uT, a4f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uU
	if uU == uT {
		goto bj
	}
	aeq = m.G1
	a4g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aer = *(*int32)(unsafe.Add(a, uint32(aeq)+uint32(_consts[301])))
	aes = 0
	a4h = *(*int32)(unsafe.Add(a, uint32(aeq)+uint32(_consts[51])))
	aJ = Fn5576(m, uU, a4g, aer, aer, aes, a4h)
	a = m.M
	if aJ == aes {
		goto bj
	}
	a4i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a4i == br {
		goto iC
	}
	a4j = m.G1
	a4k = m.Env.PyDict_SetItemString(m, aJ, a4j+88111, br)
	a = m.M
	if 0 <= a4k {
		goto iC
	}
	aet = 0
	alS = aet
	alT = aet
	alU = aJ
vX:
	c = alS
	h = eb
	d = alT
	e = alU
	f = br
	g = 0
	i = cv
	goto a
bj:
	xd = 0
	alS = xd
	alT = xd
	alU = xd
	goto vX
iC:
	aeu = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < aeu {
		goto iD
	}
	aev = aeu + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = aev
	if aev != 0 {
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
	aew = m.G1
	a4l = *(*int32)(unsafe.Add(a, uint32(aew)+uint32(_consts[302])))
	a4m = *(*int32)(unsafe.Add(a, uint32(aew)+uint32(_consts[58])))
	a4n = m.Env.PyDict_SetItem(m, cw, a4l, a4m)
	a = m.M
	if a4n < 0 {
		goto iE
	}
	a4o = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	a4p = m.G9
	a4q = m.G1
	aex = *(*int32)(unsafe.Add(a, uint32(a4q)+uint32(_consts[91])))
	if a4o != a4p {
		goto vY
	}
	a4r = m.Env.PyDict_SetItem(m, aJ, aex, cw)
	a = m.M
	aey = a4r
vZ:
	if aey < 0 {
		goto iE
	}
	aez = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aez {
		goto iF
	}
	aeA = aez + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = aeA
	if aeA != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
iF:
	a4t = m.G1
	a4u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4v = *(*int32)(unsafe.Add(a, uint32(a4t)+uint32(_consts[301])))
	a4w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ec = Fn5579(m, a4u, a4v, a4w, aJ, 0)
	a = m.M
	if ec != 0 {
		goto v0
	}
	aeB = 0
	s = aeB
	t = eb
	u = aeB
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
	a4s = m.Env.PyObject_SetItem(m, aJ, aex, cw)
	a = m.M
	aey = a4s
	goto vZ
v0:
	a4x = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ec)
	a = m.M
	aeC = m.G1
	a4y = *(*int32)(unsafe.Add(a, uint32(aeC)+uint32(_consts[1])))
	a4z = *(*int32)(unsafe.Add(a, uint32(aeC)+uint32(_consts[301])))
	a4A = m.Env.PyDict_SetItem(m, a4y, a4z, ec)
	a = m.M
	if !(0 <= a4A) {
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
	aeD = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < aeD {
		goto iG
	}
	aeE = aeD + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = aeE
	if aeE != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
iG:
	aeF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aeF {
		goto iH
	}
	aeG = aeF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aeG
	if aeG != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
iH:
	uW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aeH = *(*int32)(unsafe.Add(a, uint32(uW)))
	if 1073741823 < aeH {
		goto iI
	}
	aeI = aeH + -1
	*(*int32)(unsafe.Add(a, uint32(uW))) = aeI
	if aeI != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, uW)
	a = m.M
iI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	uX = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aeJ = *(*int32)(unsafe.Add(a, uint32(uX)))
	if 1073741823 < aeJ {
		goto iJ
	}
	aeK = aeJ + -1
	*(*int32)(unsafe.Add(a, uint32(uX))) = aeK
	if aeK != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, uX)
	a = m.M
iJ:
	aeL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aeL
	a4B = m.G1
	a4C = *(*int32)(unsafe.Add(a, uint32(a4B)+uint32(_consts[295])))
	uY = Fn5581(m, a4C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = uY
	if uY == aeL {
		alR = cv
		goto iK
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uY
	j9 = 1
	aeM = m.Env.PyTuple_FromArray(m, b+64, j9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aeM
	if aeM == 0 {
		alR = j9
		goto iK
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aeN = *(*int32)(unsafe.Add(a, uint32(uZ)))
	if 1073741823 < aeN {
		goto iL
	}
	aeO = aeN + -1
	*(*int32)(unsafe.Add(a, uint32(uZ))) = aeO
	if aeO != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, uZ)
	a = m.M
iL:
	ka = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ka
	aeP = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < aeP {
		aeQ = ka
		goto v1
	}
	*(*int32)(unsafe.Add(a, uint32(ka))) = aeP + 1
	a4D = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aeQ = a4D
v1:
	bM = Fn5574(m, aeQ)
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
	i = alR
	goto a
v2:
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aeR = *(*int32)(unsafe.Add(a, uint32(u0)))
	if 1073741823 < aeR {
		goto iN
	}
	aeS = aeR + -1
	*(*int32)(unsafe.Add(a, uint32(u0))) = aeS
	if aeS != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, u0)
	a = m.M
iN:
	u1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u1
	u2 = Fn5575(m, u1, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = u2
	if u2 == u1 {
		goto iO
	}
	aeT = m.G1
	aeU = *(*int32)(unsafe.Add(a, uint32(aeT)+uint32(_consts[303])))
	aeV = 0
	a4E = *(*int32)(unsafe.Add(a, uint32(aeT)+uint32(_consts[51])))
	bN = Fn5576(m, u2, bM, aeU, aeU, aeV, a4E)
	a = m.M
	if bN == aeV {
		goto iO
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bM == u3 {
		kc = u3
		goto v3
	}
	a4F = m.G1
	a4G = m.Env.PyDict_SetItemString(m, bN, a4F+88111, u3)
	a = m.M
	if a4G < 0 {
		goto aa
	}
	a4H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kc = a4H
v3:
	aeW = *(*int32)(unsafe.Add(a, uint32(kc)))
	if 1073741823 < aeW {
		goto iP
	}
	aeX = aeW + -1
	*(*int32)(unsafe.Add(a, uint32(kc))) = aeX
	if aeX != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, kc)
	a = m.M
iP:
	aeY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aeY
	u4 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u4
	if u4 == aeY {
		goto aa
	}
	aeZ = m.G1
	a4I = *(*int32)(unsafe.Add(a, uint32(aeZ)+uint32(_consts[302])))
	a4J = *(*int32)(unsafe.Add(a, uint32(aeZ)+uint32(_consts[58])))
	a4K = m.Env.PyDict_SetItem(m, u4, a4I, a4J)
	a = m.M
	if a4K < 0 {
		goto aa
	}
	a4L = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	a4M = m.G9
	a4N = m.G1
	ae0 = *(*int32)(unsafe.Add(a, uint32(a4N)+uint32(_consts[91])))
	ae1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a4L != a4M {
		goto v4
	}
	a4O = m.Env.PyDict_SetItem(m, bN, ae0, ae1)
	a = m.M
	ae2 = a4O
v5:
	if ae2 < 0 {
		goto aa
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae3 = *(*int32)(unsafe.Add(a, uint32(u5)))
	if 1073741823 < ae3 {
		goto iQ
	}
	ae4 = ae3 + -1
	*(*int32)(unsafe.Add(a, uint32(u5))) = ae4
	if ae4 != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, u5)
	a = m.M
iQ:
	u6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u6
	a4Q = m.G1
	a4R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a4S = *(*int32)(unsafe.Add(a, uint32(a4Q)+uint32(_consts[303])))
	u7 = Fn5579(m, a4R, a4S, bM, bN, u6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u7
	if u7 == u6 {
		goto aa
	}
	a4T = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u7)
	a = m.M
	ae5 = m.G1
	a4U = *(*int32)(unsafe.Add(a, uint32(ae5)+uint32(_consts[1])))
	a4V = *(*int32)(unsafe.Add(a, uint32(ae5)+uint32(_consts[303])))
	a4W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4X = m.Env.PyDict_SetItem(m, a4U, a4V, a4W)
	a = m.M
	if a4X < 0 {
		goto aa
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae6 = *(*int32)(unsafe.Add(a, uint32(u8)))
	if 1073741823 < ae6 {
		goto iR
	}
	ae7 = ae6 + -1
	*(*int32)(unsafe.Add(a, uint32(u8))) = ae7
	if ae7 != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, u8)
	a = m.M
iR:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ae8 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ae8 {
		goto iS
	}
	ae9 = ae8 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = ae9
	if ae9 != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
iS:
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	afa = *(*int32)(unsafe.Add(a, uint32(u9)))
	if 1073741823 < afa {
		goto iT
	}
	afb = afa + -1
	*(*int32)(unsafe.Add(a, uint32(u9))) = afb
	if afb != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, u9)
	a = m.M
iT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	afc = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < afc {
		goto iU
	}
	afd = afc + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = afd
	if afd != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
iU:
	a4Y = m.G1
	a4Z = *(*int32)(unsafe.Add(a, uint32(a4Y)+uint32(_consts[295])))
	fC = Fn5581(m, a4Z)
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
	alQ = 0
	w8 = alQ
	w9 = alQ
	xa = bM
	xb = bN
	goto iM
v4:
	a4P = m.Env.PyObject_SetItem(m, bN, ae0, ae1)
	a = m.M
	ae2 = a4P
	goto v5
v6:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fC
	gI = 1
	afe = m.Env.PyTuple_FromArray(m, b+64, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = afe
	if afe == 0 {
		va = 0
		kw = va
		kx = va
		ky = fC
		kz = va
		kA = gI
		goto bk
	}
	aff = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < aff {
		goto iV
	}
	afg = aff + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = afg
	if afg != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
iV:
	ed = *(*int32)(unsafe.Add(a, uint32(b)+40))
	afh = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < afh {
		goto v7
	}
	*(*int32)(unsafe.Add(a, uint32(ed))) = afh + 1
v7:
	b3 = Fn5574(m, ed)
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
	afi = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < afi {
		goto iW
	}
	afj = afi + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = afj
	if afj != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
iW:
	ee = Fn5575(m, 0, b3)
	a = m.M
	if ee != 0 {
		goto v8
	}
	vc = 0
	alN = vc
	alO = vc
	alP = vc
v9:
	kw = alN
	kx = alO
	ky = alP
	kz = b3
	kA = gI
	goto bk
v8:
	afk = m.G1
	afl = *(*int32)(unsafe.Add(a, uint32(afk)+uint32(_consts[304])))
	afm = 0
	a40 = *(*int32)(unsafe.Add(a, uint32(afk)+uint32(_consts[51])))
	vd = Fn5576(m, ee, b3, afl, afl, afm, a40)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vd
	if vd == afm {
		goto G
	}
	ve = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if b3 == ve {
		ke = ve
		goto wa
	}
	a41 = m.G1
	a42 = m.Env.PyDict_SetItemString(m, vd, a41+88111, ve)
	a = m.M
	if a42 < 0 {
		goto G
	}
	a43 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ke = a43
wa:
	afn = *(*int32)(unsafe.Add(a, uint32(ke)))
	if 1073741823 < afn {
		goto iX
	}
	afo = afn + -1
	*(*int32)(unsafe.Add(a, uint32(ke))) = afo
	if afo != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, ke)
	a = m.M
iX:
	afp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = afp
	vf = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vf
	if vf == afp {
		goto G
	}
	afq = m.G1
	a44 = *(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[300])))
	a45 = *(*int32)(unsafe.Add(a, uint32(afq)+uint32(_consts[58])))
	a46 = m.Env.PyDict_SetItem(m, vf, a44, a45)
	a = m.M
	if a46 < 0 {
		goto G
	}
	afr = m.G1
	a47 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a48 = *(*int32)(unsafe.Add(a, uint32(afr)+uint32(_consts[302])))
	a49 = *(*int32)(unsafe.Add(a, uint32(afr)+uint32(_consts[58])))
	a5a = m.Env.PyDict_SetItem(m, a47, a48, a49)
	a = m.M
	if a5a < 0 {
		goto G
	}
	vg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a5b = *(*int32)(unsafe.Add(a, uint32(vg)+4))
	a5c = m.G9
	a5d = m.G1
	afs = *(*int32)(unsafe.Add(a, uint32(a5d)+uint32(_consts[91])))
	aft = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a5b != a5c {
		goto wb
	}
	a5e = m.Env.PyDict_SetItem(m, vg, afs, aft)
	a = m.M
	afu = a5e
wc:
	if afu < 0 {
		goto G
	}
	vh = *(*int32)(unsafe.Add(a, uint32(b)+40))
	afv = *(*int32)(unsafe.Add(a, uint32(vh)))
	if 1073741823 < afv {
		goto iY
	}
	afw = afv + -1
	*(*int32)(unsafe.Add(a, uint32(vh))) = afw
	if afw != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, vh)
	a = m.M
iY:
	vi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vi
	a5g = m.G1
	a5h = *(*int32)(unsafe.Add(a, uint32(a5g)+uint32(_consts[304])))
	a5i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	vj = Fn5579(m, ee, a5h, b3, a5i, vi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vj
	if vj == vi {
		goto G
	}
	a5j = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vj)
	a = m.M
	afx = m.G1
	a5k = *(*int32)(unsafe.Add(a, uint32(afx)+uint32(_consts[1])))
	a5l = *(*int32)(unsafe.Add(a, uint32(afx)+uint32(_consts[304])))
	a5m = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5n = m.Env.PyDict_SetItem(m, a5k, a5l, a5m)
	a = m.M
	if a5n < 0 {
		goto G
	}
	vk = *(*int32)(unsafe.Add(a, uint32(b)+40))
	afy = *(*int32)(unsafe.Add(a, uint32(vk)))
	if 1073741823 < afy {
		goto iZ
	}
	afz = afy + -1
	*(*int32)(unsafe.Add(a, uint32(vk))) = afz
	if afz != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, vk)
	a = m.M
iZ:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	vl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afA = *(*int32)(unsafe.Add(a, uint32(vl)))
	if 1073741823 < afA {
		goto i0
	}
	afB = afA + -1
	*(*int32)(unsafe.Add(a, uint32(vl))) = afB
	if afB != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, vl)
	a = m.M
i0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	afC = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < afC {
		goto i1
	}
	afD = afC + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = afD
	if afD != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
i1:
	afE = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < afE {
		goto i2
	}
	afF = afE + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = afF
	if afF != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
i2:
	b4 = 375
	a5o = m.G1
	a5p = *(*int32)(unsafe.Add(a, uint32(a5o)+uint32(_consts[80])))
	fD = Fn5581(m, a5p)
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
	alM = 0
	alN = alM
	alO = alM
	alP = ee
	goto v9
wb:
	a5f = m.Env.PyObject_SetItem(m, vg, afs, aft)
	a = m.M
	afu = a5f
	goto wc
wd:
	afG = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < afG {
		goto i3
	}
	afH = afG + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = afH
	if afH != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
i3:
	afI = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < afI {
		goto we
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = afI + 1
we:
	afJ = Fn5574(m, av)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = afJ
	if afJ == 0 {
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
	afK = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < afK {
		goto i4
	}
	afL = afK + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = afL
	if afL != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
i4:
	a5q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aB = Fn5575(m, 0, a5q)
	a = m.M
	if aB == 0 {
		afM = 0
		s = afM
		t = b4
		u = afM
		v = av
		w = aK
		goto c
	}
	afN = m.G1
	a5r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afO = *(*int32)(unsafe.Add(a, uint32(afN)+uint32(_consts[305])))
	afP = 0
	a5s = *(*int32)(unsafe.Add(a, uint32(afN)+uint32(_consts[51])))
	vn = Fn5576(m, aB, a5r, afO, afO, afP, a5s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vn
	if vn == afP {
		goto i5
	}
	a5t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a5t == av {
		goto wf
	}
	a5u = m.G1
	a5v = m.Env.PyDict_SetItemString(m, vn, a5u+88111, av)
	a = m.M
	if a5v < 0 {
		goto i5
	}
wf:
	afQ = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < afQ {
		goto i6
	}
	afR = afQ + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = afR
	if afR != 0 {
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
	afS = m.G1
	a5w = *(*int32)(unsafe.Add(a, uint32(afS)+uint32(_consts[306])))
	a5x = *(*int32)(unsafe.Add(a, uint32(afS)+uint32(_consts[307])))
	a5y = m.Env.PyDict_SetItem(m, bs, a5w, a5x)
	a = m.M
	if a5y < 0 {
		goto an
	}
	afT = m.G1
	a5z = *(*int32)(unsafe.Add(a, uint32(afT)+uint32(_consts[308])))
	a5A = *(*int32)(unsafe.Add(a, uint32(afT)+uint32(_consts[309])))
	a5B = m.Env.PyDict_SetItem(m, bs, a5z, a5A)
	a = m.M
	if a5B < 0 {
		goto an
	}
	afU = m.G1
	a5C = *(*int32)(unsafe.Add(a, uint32(afU)+uint32(_consts[310])))
	a5D = *(*int32)(unsafe.Add(a, uint32(afU)+uint32(_consts[311])))
	a5E = m.Env.PyDict_SetItem(m, bs, a5C, a5D)
	a = m.M
	if a5E < 0 {
		goto an
	}
	afV = m.G1
	a5F = *(*int32)(unsafe.Add(a, uint32(afV)+uint32(_consts[312])))
	a5G = *(*int32)(unsafe.Add(a, uint32(afV)+uint32(_consts[313])))
	a5H = m.Env.PyDict_SetItem(m, bs, a5F, a5G)
	a = m.M
	if a5H < 0 {
		goto an
	}
	vo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5I = *(*int32)(unsafe.Add(a, uint32(vo)+4))
	a5J = m.G9
	a5K = m.G1
	afW = *(*int32)(unsafe.Add(a, uint32(a5K)+uint32(_consts[91])))
	if a5I != a5J {
		goto wg
	}
	a5L = m.Env.PyDict_SetItem(m, vo, afW, bs)
	a = m.M
	afX = a5L
wh:
	if afX < 0 {
		goto an
	}
	afY = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < afY {
		goto i7
	}
	afZ = afY + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = afZ
	if afZ != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
i7:
	vp = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5N = *(*int32)(unsafe.Add(a, uint32(vp)+4))
	a5O = m.G9
	a5P = m.G1
	af0 = *(*int32)(unsafe.Add(a, uint32(a5P)+uint32(_consts[306])))
	if a5N != a5O {
		goto wi
	}
	a5Q = m.G5
	a5R = m.Env.PyDict_SetItem(m, vp, af0, a5Q)
	a = m.M
	af1 = a5R
wj:
	af2 = 0
	if af2 <= af1 {
		goto wk
	}
	aR = 376
	aS = aB
	aT = af2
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
	a5M = m.Env.PyObject_SetItem(m, vo, afW, bs)
	a = m.M
	afX = a5M
	goto wh
wi:
	a5S = m.G5
	a5T = m.Env.PyObject_SetItem(m, vp, af0, a5S)
	a = m.M
	af1 = a5T
	goto wj
wk:
	vq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a5U = *(*int32)(unsafe.Add(a, uint32(vq)+4))
	a5V = m.G9
	a5W = m.G1
	af3 = *(*int32)(unsafe.Add(a, uint32(a5W)+uint32(_consts[308])))
	if a5U != a5V {
		goto wl
	}
	a5X = m.G5
	a5Y = m.Env.PyDict_SetItem(m, vq, af3, a5X)
	a = m.M
	af4 = a5Y
wm:
	af5 = 0
	if af5 <= af4 {
		goto wn
	}
	aR = 377
	aS = aB
	aT = af5
	aU = aK
	goto n
wl:
	a5Z = m.G5
	a50 = m.Env.PyObject_SetItem(m, vq, af3, a5Z)
	a = m.M
	af4 = a50
	goto wm
wn:
	vr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a51 = *(*int32)(unsafe.Add(a, uint32(vr)+4))
	a52 = m.G9
	a53 = m.G1
	af6 = *(*int32)(unsafe.Add(a, uint32(a53)+uint32(_consts[310])))
	if a51 != a52 {
		goto wo
	}
	a54 = m.G5
	a55 = m.Env.PyDict_SetItem(m, vr, af6, a54)
	a = m.M
	af7 = a55
wp:
	af8 = 0
	if af8 <= af7 {
		goto wq
	}
	aR = 378
	aS = aB
	aT = af8
	aU = aK
	goto n
wo:
	a56 = m.G5
	a57 = m.Env.PyObject_SetItem(m, vr, af6, a56)
	a = m.M
	af7 = a57
	goto wp
wq:
	vs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a58 = *(*int32)(unsafe.Add(a, uint32(vs)+4))
	a59 = m.G9
	a6a = m.G1
	af9 = *(*int32)(unsafe.Add(a, uint32(a6a)+uint32(_consts[312])))
	if a58 != a59 {
		goto wr
	}
	a6b = m.G5
	a6c = m.Env.PyDict_SetItem(m, vs, af9, a6b)
	a = m.M
	aga = a6c
ws:
	agb = 0
	if agb <= aga {
		goto wt
	}
	aR = 379
	aS = aB
	aT = agb
	aU = aK
	goto n
wr:
	a6d = m.G5
	a6e = m.Env.PyObject_SetItem(m, vs, af9, a6d)
	a = m.M
	aga = a6e
	goto ws
wt:
	a6f = m.G1
	a6g = *(*int32)(unsafe.Add(a, uint32(a6f)+uint32(_consts[305])))
	a6h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a6i = *(*int32)(unsafe.Add(a, uint32(b)+40))
	agc = 0
	ef = Fn5579(m, aB, a6g, a6h, a6i, agc)
	a = m.M
	if ef == agc {
		hF = b4
		hG = aB
		hH = aK
		goto ad
	}
	a6j = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ef)
	a = m.M
	agd = m.G1
	a6k = *(*int32)(unsafe.Add(a, uint32(agd)+uint32(_consts[1])))
	a6l = *(*int32)(unsafe.Add(a, uint32(agd)+uint32(_consts[305])))
	a6m = m.Env.PyDict_SetItem(m, a6k, a6l, ef)
	a = m.M
	if !(0 <= a6m) {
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
	age = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < age {
		goto i8
	}
	agf = age + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = agf
	if agf != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
i8:
	vu = *(*int32)(unsafe.Add(a, uint32(b)+40))
	agg = *(*int32)(unsafe.Add(a, uint32(vu)))
	if 1073741823 < agg {
		goto i9
	}
	agh = agg + -1
	*(*int32)(unsafe.Add(a, uint32(vu))) = agh
	if agh != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, vu)
	a = m.M
i9:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	agi = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < agi {
		goto ja
	}
	agj = agi + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = agj
	if agj != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
ja:
	vv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agk = *(*int32)(unsafe.Add(a, uint32(vv)))
	if 1073741823 < agk {
		goto jb
	}
	agl = agk + -1
	*(*int32)(unsafe.Add(a, uint32(vv))) = agl
	if agl != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, vv)
	a = m.M
jb:
	agm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = agm
	a6n = m.G1
	a6o = *(*int32)(unsafe.Add(a, uint32(a6n)+uint32(_consts[285])))
	vw = Fn5581(m, a6o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vw
	if vw == agm {
		alL = aK
		goto jc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vw
	bt = 1
	bu = m.Env.PyTuple_FromArray(m, b+64, bt)
	a = m.M
	if bu == 0 {
		alL = bt
		goto jc
	}
	vx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agn = *(*int32)(unsafe.Add(a, uint32(vx)))
	if 1073741823 < agn {
		goto jd
	}
	ago = agn + -1
	*(*int32)(unsafe.Add(a, uint32(vx))) = ago
	if ago != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, vx)
	a = m.M
jd:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bu
	agp = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < agp {
		agq = bu
		goto wu
	}
	*(*int32)(unsafe.Add(a, uint32(bu))) = agp + 1
	a6p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agq = a6p
wu:
	agr = Fn5574(m, agq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = agr
	if agr == 0 {
		goto bl
	}
	vy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ags = *(*int32)(unsafe.Add(a, uint32(vy)))
	if 1073741823 < ags {
		goto je
	}
	agt = ags + -1
	*(*int32)(unsafe.Add(a, uint32(vy))) = agt
	if agt != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, vy)
	a = m.M
je:
	vz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vz
	a6q = *(*int32)(unsafe.Add(a, uint32(b)+40))
	vA = Fn5575(m, vz, a6q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vA
	if vA == vz {
		goto bl
	}
	agu = m.G1
	a6r = *(*int32)(unsafe.Add(a, uint32(b)+40))
	agv = *(*int32)(unsafe.Add(a, uint32(agu)+uint32(_consts[314])))
	agw = 0
	a6s = *(*int32)(unsafe.Add(a, uint32(agu)+uint32(_consts[51])))
	S = Fn5576(m, vA, a6r, agv, agv, agw, a6s)
	a = m.M
	if S == agw {
		goto bl
	}
	a6t = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a6t == bu {
		goto jf
	}
	a6u = m.G1
	a6v = m.Env.PyDict_SetItemString(m, S, a6u+88111, bu)
	a = m.M
	if 0 <= a6v {
		goto jf
	}
	agx = 0
	alI = agx
	alJ = agx
	alK = S
wv:
	ks = alI
	kt = alJ
	ku = alK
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
	i = alL
	goto a
bl:
	w4 = 0
	alI = w4
	alJ = w4
	alK = w4
	goto wv
jf:
	agy = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < agy {
		goto jg
	}
	agz = agy + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = agz
	if agz != 0 {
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
	agA = m.G1
	a6w = *(*int32)(unsafe.Add(a, uint32(agA)+uint32(_consts[286])))
	a6x = *(*int32)(unsafe.Add(a, uint32(agA)+uint32(_consts[280])))
	a6y = m.Env.PyDict_SetItem(m, b5, a6w, a6x)
	a = m.M
	if a6y < 0 {
		goto bn
	}
	agB = m.G1
	a6z = *(*int32)(unsafe.Add(a, uint32(agB)+uint32(_consts[315])))
	a6A = *(*int32)(unsafe.Add(a, uint32(agB)+uint32(_consts[305])))
	a6B = m.Env.PyDict_SetItem(m, b5, a6z, a6A)
	a = m.M
	if a6B < 0 {
		goto bn
	}
	a6C = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a6D = m.G9
	a6E = m.G1
	agC = *(*int32)(unsafe.Add(a, uint32(a6E)+uint32(_consts[91])))
	if a6C != a6D {
		goto ww
	}
	a6F = m.Env.PyDict_SetItem(m, S, agC, b5)
	a = m.M
	agD = a6F
wx:
	if agD < 0 {
		goto bn
	}
	agE = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < agE {
		goto jh
	}
	agF = agE + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = agF
	if agF != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
jh:
	a6H = m.G1
	a6I = *(*int32)(unsafe.Add(a, uint32(a6H)+uint32(_consts[41])))
	agG = Fn5581(m, a6I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = agG
	fE = 383
	if agG == 0 {
		hp = fE
		hq = S
		hr = bt
		goto ah
	}
	a6J = m.G1
	a6K = *(*int32)(unsafe.Add(a, uint32(a6J)+uint32(_consts[280])))
	cx = Fn5581(m, a6K)
	a = m.M
	if cx == 0 {
		hp = fE
		hq = S
		hr = bt
		goto ah
	}
	a6L = m.G1
	agH = *(*int32)(unsafe.Add(a, uint32(a6L)+uint32(_consts[283])))
	a6M = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	agI = *(*int32)(unsafe.Add(a, uint32(a6M)+72))
	if agI == 0 {
		goto wy
	}
	a6N = m.T0[agI].(func(*base.Module, int32, int32) int32)(m, cx, agH)
	a = m.M
	eg = a6N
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
	alH = 0
	ks = alH
	kt = alH
	ku = S
	kv = b5
	goto bm
ww:
	a6G = m.Env.PyObject_SetItem(m, S, agC, b5)
	a = m.M
	agD = a6G
	goto wx
wy:
	a6O = m.Env.PyObject_GetAttr(m, cx, agH)
	a = m.M
	eg = a6O
	goto wz
wA:
	agJ = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < agJ {
		goto ji
	}
	agK = agJ + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = agK
	if agK != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
ji:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	vB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vB
	agL = m.G1
	a6P = *(*int32)(unsafe.Add(a, uint32(agL)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6P
	eh = *(*int32)(unsafe.Add(a, uint32(agL)+uint32(_consts[199])))
	if eh == 0 {
		n = eg
		o = fE
		p = vB
		q = S
		r = bt
		goto d
	}
	agM = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < agM {
		goto wB
	}
	*(*int32)(unsafe.Add(a, uint32(eh))) = agM + 1
wB:
	a6Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ei = m.Env.PyObject_Vectorcall(m, a6Q, b+68, int32(-2147483648), eh)
	a = m.M
	agN = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < agN {
		goto jj
	}
	agO = agN + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = agO
	if agO != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
jj:
	agP = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < agP {
		goto jk
	}
	agQ = agP + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = agQ
	if agQ != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
jk:
	vC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	agR = *(*int32)(unsafe.Add(a, uint32(vC)))
	if 1073741823 < agR {
		goto jl
	}
	agS = agR + -1
	*(*int32)(unsafe.Add(a, uint32(vC))) = agS
	if agS != 0 {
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
	a6R = *(*int32)(unsafe.Add(a, uint32(S)+4))
	a6S = m.G9
	a6T = m.G1
	agT = *(*int32)(unsafe.Add(a, uint32(a6T)+uint32(_consts[286])))
	if a6R != a6S {
		goto wC
	}
	a6U = m.Env.PyDict_SetItem(m, S, agT, ei)
	a = m.M
	agU = a6U
wD:
	if 0 <= agU {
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
	a6V = m.Env.PyObject_SetItem(m, S, agT, ei)
	a = m.M
	agU = a6V
	goto wD
wE:
	agV = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < agV {
		goto jm
	}
	agW = agV + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = agW
	if agW != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
jm:
	a6W = m.G1
	a6X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a6Y = *(*int32)(unsafe.Add(a, uint32(a6W)+uint32(_consts[314])))
	a6Z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ej = Fn5579(m, a6X, a6Y, a6Z, S, 0)
	a = m.M
	if ej == 0 {
		vF = 0
		ks = vF
		kt = vF
		ku = S
		kv = vF
		goto bm
	}
	a60 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ej)
	a = m.M
	agX = m.G1
	a61 = *(*int32)(unsafe.Add(a, uint32(agX)+uint32(_consts[1])))
	a62 = *(*int32)(unsafe.Add(a, uint32(agX)+uint32(_consts[314])))
	a63 = m.Env.PyDict_SetItem(m, a61, a62, ej)
	a = m.M
	if !(0 <= a63) {
		agY = 0
		ks = agY
		kt = agY
		ku = S
		kv = ej
		goto bm
	}
	agZ = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < agZ {
		goto jn
	}
	ag0 = agZ + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = ag0
	if ag0 != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
jn:
	ag1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag1 {
		goto jo
	}
	ag2 = ag1 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ag2
	if ag2 != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
jo:
	vG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ag3 = *(*int32)(unsafe.Add(a, uint32(vG)))
	if 1073741823 < ag3 {
		goto jp
	}
	ag4 = ag3 + -1
	*(*int32)(unsafe.Add(a, uint32(vG))) = ag4
	if ag4 != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, vG)
	a = m.M
jp:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	vH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ag5 = *(*int32)(unsafe.Add(a, uint32(vH)))
	if 1073741823 < ag5 {
		goto jq
	}
	ag6 = ag5 + -1
	*(*int32)(unsafe.Add(a, uint32(vH))) = ag6
	if ag6 != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, vH)
	a = m.M
jq:
	ag7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ag7
	a64 = m.G1
	a65 = *(*int32)(unsafe.Add(a, uint32(a64)+uint32(_consts[285])))
	vI = Fn5581(m, a65)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vI
	if vI == ag7 {
		alG = bt
		goto jr
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = vI
	b6 = 1
	ag8 = m.Env.PyTuple_FromArray(m, b+64, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag8
	if ag8 == 0 {
		alG = b6
		goto jr
	}
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ag9 = *(*int32)(unsafe.Add(a, uint32(vJ)))
	if 1073741823 < ag9 {
		goto js
	}
	aha = ag9 + -1
	*(*int32)(unsafe.Add(a, uint32(vJ))) = aha
	if aha != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, vJ)
	a = m.M
js:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = kh
	ahb = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < ahb {
		ahc = kh
		goto wF
	}
	*(*int32)(unsafe.Add(a, uint32(kh))) = ahb + 1
	a66 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ahc = a66
wF:
	aL = Fn5574(m, ahc)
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
	i = alG
	goto a
wG:
	vK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ahd = *(*int32)(unsafe.Add(a, uint32(vK)))
	if 1073741823 < ahd {
		goto ju
	}
	ahe = ahd + -1
	*(*int32)(unsafe.Add(a, uint32(vK))) = ahe
	if ahe != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, vK)
	a = m.M
ju:
	vL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vL
	vM = Fn5575(m, vL, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = vM
	if vM == vL {
		goto jv
	}
	ahf = m.G1
	ahg = *(*int32)(unsafe.Add(a, uint32(ahf)+uint32(_consts[316])))
	ahh = 0
	a67 = *(*int32)(unsafe.Add(a, uint32(ahf)+uint32(_consts[51])))
	ao = Fn5576(m, vM, aL, ahg, ahg, ahh, a67)
	a = m.M
	if ao == ahh {
		goto jv
	}
	vN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aL == vN {
		kj = vN
		goto wH
	}
	a68 = m.G1
	a69 = m.Env.PyDict_SetItemString(m, ao, a68+88111, vN)
	a = m.M
	if a69 < 0 {
		goto S
	}
	a7a = *(*int32)(unsafe.Add(a, uint32(b)+56))
	kj = a7a
wH:
	ahi = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < ahi {
		goto jw
	}
	ahj = ahi + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = ahj
	if ahj != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
jw:
	ahk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ahk
	vO = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vO
	if vO == ahk {
		goto S
	}
	ahl = m.G1
	a7b = *(*int32)(unsafe.Add(a, uint32(ahl)+uint32(_consts[286])))
	a7c = *(*int32)(unsafe.Add(a, uint32(ahl)+uint32(_consts[280])))
	a7d = m.Env.PyDict_SetItem(m, vO, a7b, a7c)
	a = m.M
	if a7d < 0 {
		goto S
	}
	ahm = m.G1
	a7e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7f = *(*int32)(unsafe.Add(a, uint32(ahm)+uint32(_consts[317])))
	a7g = *(*int32)(unsafe.Add(a, uint32(ahm)+uint32(_consts[58])))
	a7h = m.Env.PyDict_SetItem(m, a7e, a7f, a7g)
	a = m.M
	if a7h < 0 {
		goto S
	}
	a7i = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a7j = m.G9
	a7k = m.G1
	ahn = *(*int32)(unsafe.Add(a, uint32(a7k)+uint32(_consts[91])))
	aho = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a7i != a7j {
		goto wI
	}
	a7l = m.Env.PyDict_SetItem(m, ao, ahn, aho)
	a = m.M
	ahp = a7l
wJ:
	if ahp < 0 {
		goto S
	}
	vP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahq = *(*int32)(unsafe.Add(a, uint32(vP)))
	if 1073741823 < ahq {
		goto jx
	}
	ahr = ahq + -1
	*(*int32)(unsafe.Add(a, uint32(vP))) = ahr
	if ahr != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, vP)
	a = m.M
jx:
	ahs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ahs
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ahs
	vQ = 388
	a7n = m.G1
	a7o = *(*int32)(unsafe.Add(a, uint32(a7n)+uint32(_consts[41])))
	ek = Fn5581(m, a7o)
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
	alF = 0
	w0 = alF
	w1 = alF
	w2 = aL
	w3 = ao
	goto jt
wI:
	a7m = m.Env.PyObject_SetItem(m, ao, ahn, aho)
	a = m.M
	ahp = a7m
	goto wJ
wK:
	a7p = m.G1
	a7q = *(*int32)(unsafe.Add(a, uint32(a7p)+uint32(_consts[280])))
	cy = Fn5581(m, a7q)
	a = m.M
	if cy != 0 {
		goto wL
	}
	alE = 0
wM:
	c = alE
	h = 389
	d = ek
	e = aL
	f = ao
	g = 0
	i = b6
	goto a
wL:
	a7r = m.G1
	aht = *(*int32)(unsafe.Add(a, uint32(a7r)+uint32(_consts[284])))
	a7s = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	ahu = *(*int32)(unsafe.Add(a, uint32(a7s)+72))
	if ahu == 0 {
		goto wN
	}
	a7t = m.T0[ahu].(func(*base.Module, int32, int32) int32)(m, cy, aht)
	a = m.M
	el = a7t
wO:
	if el != 0 {
		goto wP
	}
	alE = cy
	goto wM
wN:
	a7u = m.Env.PyObject_GetAttr(m, cy, aht)
	a = m.M
	el = a7u
	goto wO
wP:
	ahv = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ahv {
		goto jy
	}
	ahw = ahv + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ahw
	if ahw != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
jy:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = el
	a7v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a7v
	ahx = m.G1
	a7w = *(*int32)(unsafe.Add(a, uint32(ahx)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a7w
	em = *(*int32)(unsafe.Add(a, uint32(ahx)+uint32(_consts[199])))
	if em != 0 {
		goto wQ
	}
	ahG = ek
	ahH = el
wR:
	c = 0
	h = vQ
	d = ahG
	e = aL
	f = ao
	g = ahH
	i = b6
	goto a
wS:
	a7z = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	a7A = m.G9
	a7B = m.G1
	ahI = *(*int32)(unsafe.Add(a, uint32(a7B)+uint32(_consts[286])))
	if a7z != a7A {
		goto wT
	}
	a7C = m.Env.PyDict_SetItem(m, ao, ahI, vS)
	a = m.M
	ahJ = a7C
wU:
	if 0 <= ahJ {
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
	ahy = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < ahy {
		goto wW
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = ahy + 1
wW:
	a7x = m.Env.PyObject_Vectorcall(m, ek, b+68, int32(-2147483648), em)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a7x
	a7y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn5561(m, a7y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ahz = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < ahz {
		goto jz
	}
	ahA = ahz + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = ahA
	if ahA != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
jz:
	ahB = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < ahB {
		goto jA
	}
	ahC = ahB + -1
	*(*int32)(unsafe.Add(a, uint32(em))) = ahC
	if ahC != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
jA:
	ahD = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < ahD {
		goto jB
	}
	ahE = ahD + -1
	*(*int32)(unsafe.Add(a, uint32(ek))) = ahE
	if ahE != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
jB:
	vS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if vS != 0 {
		goto wS
	}
	ahF = 0
	ahG = ahF
	ahH = ahF
	goto wR
wT:
	a7D = m.Env.PyObject_SetItem(m, ao, ahI, vS)
	a = m.M
	ahJ = a7D
	goto wU
wV:
	vU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahK = *(*int32)(unsafe.Add(a, uint32(vU)))
	if 1073741823 < ahK {
		goto jC
	}
	ahL = ahK + -1
	*(*int32)(unsafe.Add(a, uint32(vU))) = ahL
	if ahL != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, vU)
	a = m.M
jC:
	vV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vV
	a7E = m.G1
	a7F = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a7G = *(*int32)(unsafe.Add(a, uint32(a7E)+uint32(_consts[316])))
	vW = Fn5579(m, a7F, a7G, aL, ao, vV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vW
	if vW == vV {
		goto S
	}
	a7H = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vW)
	a = m.M
	ahM = m.G1
	a7I = *(*int32)(unsafe.Add(a, uint32(ahM)+uint32(_consts[1])))
	a7J = *(*int32)(unsafe.Add(a, uint32(ahM)+uint32(_consts[316])))
	a7K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7L = m.Env.PyDict_SetItem(m, a7I, a7J, a7K)
	a = m.M
	if a7L < 0 {
		goto S
	}
	vX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahN = *(*int32)(unsafe.Add(a, uint32(vX)))
	if 1073741823 < ahN {
		goto jD
	}
	ahO = ahN + -1
	*(*int32)(unsafe.Add(a, uint32(vX))) = ahO
	if ahO != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, vX)
	a = m.M
jD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ahP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < ahP {
		goto jE
	}
	ahQ = ahP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = ahQ
	if ahQ != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
jE:
	vY = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ahR = *(*int32)(unsafe.Add(a, uint32(vY)))
	if 1073741823 < ahR {
		goto jF
	}
	ahS = ahR + -1
	*(*int32)(unsafe.Add(a, uint32(vY))) = ahS
	if ahS != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, vY)
	a = m.M
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ahT = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < ahT {
		goto jG
	}
	ahU = ahT + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = ahU
	if ahU != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
jG:
	a7M = m.G1
	a7N = *(*int32)(unsafe.Add(a, uint32(a7M)+uint32(_consts[288])))
	en = Fn5581(m, a7N)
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
	a7O = m.G1
	a7P = *(*int32)(unsafe.Add(a, uint32(a7O)+uint32(_consts[289])))
	v0 = Fn5581(m, a7P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v0
	if v0 == 0 {
		ahV = 0
		fL = ahV
		fM = ahV
		fN = en
		goto ao
	}
	eo = Fn5584(m, en, v0)
	a = m.M
	if eo == 0 {
		ahW = 0
		fL = ahW
		fM = ahW
		fN = en
		goto ao
	}
	ahX = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < ahX {
		goto jH
	}
	ahY = ahX + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = ahY
	if ahY != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
jH:
	v1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ahZ = *(*int32)(unsafe.Add(a, uint32(v1)))
	if 1073741823 < ahZ {
		goto jI
	}
	ah0 = ahZ + -1
	*(*int32)(unsafe.Add(a, uint32(v1))) = ah0
	if ah0 != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, v1)
	a = m.M
jI:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	a7Q = m.G1
	a7R = *(*int32)(unsafe.Add(a, uint32(a7Q)+uint32(_consts[314])))
	v2 = Fn5581(m, a7R)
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
	ep = Fn5584(m, eo, v2)
	a = m.M
	if ep == 0 {
		v4 = 0
		gV = v4
		gW = v4
		gX = v4
		gY = eo
		goto aE
	}
	ah1 = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < ah1 {
		goto jJ
	}
	ah2 = ah1 + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = ah2
	if ah2 != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
jJ:
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah3 = *(*int32)(unsafe.Add(a, uint32(v5)))
	if 1073741823 < ah3 {
		goto jK
	}
	ah4 = ah3 + -1
	*(*int32)(unsafe.Add(a, uint32(v5))) = ah4
	if ah4 != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, v5)
	a = m.M
jK:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	a7S = m.G1
	a7T = *(*int32)(unsafe.Add(a, uint32(a7S)+uint32(_consts[316])))
	v6 = Fn5581(m, a7T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = v6
	if v6 == 0 {
		ah5 = 0
		fL = ah5
		fM = ah5
		fN = ep
		goto ao
	}
	eq = Fn5584(m, ep, v6)
	a = m.M
	if eq == 0 {
		ah6 = 0
		fL = ah6
		fM = ah6
		fN = ep
		goto ao
	}
	ah7 = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < ah7 {
		goto jL
	}
	ah8 = ah7 + -1
	*(*int32)(unsafe.Add(a, uint32(ep))) = ah8
	if ah8 != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
jL:
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ah9 = *(*int32)(unsafe.Add(a, uint32(v7)))
	if 1073741823 < ah9 {
		goto jM
	}
	aia = ah9 + -1
	*(*int32)(unsafe.Add(a, uint32(v7))) = aia
	if aia != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, v7)
	a = m.M
jM:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	a7U = m.G1
	a7V = *(*int32)(unsafe.Add(a, uint32(a7U)+uint32(_consts[291])))
	v8 = Fn5581(m, a7V)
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
	fF = Fn5584(m, eq, v8)
	a = m.M
	if fF == 0 {
		wa = 0
		gV = wa
		gW = wa
		gX = wa
		gY = eq
		goto aE
	}
	aib = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < aib {
		goto jN
	}
	aic = aib + -1
	*(*int32)(unsafe.Add(a, uint32(eq))) = aic
	if aic != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
jN:
	wb = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aid = *(*int32)(unsafe.Add(a, uint32(wb)))
	if 1073741823 < aid {
		goto jO
	}
	aie = aid + -1
	*(*int32)(unsafe.Add(a, uint32(wb))) = aie
	if aie != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, wb)
	a = m.M
jO:
	aif = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aif
	aig = m.G1
	a7W = *(*int32)(unsafe.Add(a, uint32(aig)+uint32(_consts[1])))
	a7X = *(*int32)(unsafe.Add(a, uint32(aig)+uint32(_consts[318])))
	a7Y = m.Env.PyDict_SetItem(m, a7W, a7X, fF)
	a = m.M
	if !(aif <= a7Y) {
		aih = 0
		fL = aih
		fM = aih
		fN = fF
		goto ao
	}
	aii = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < aii {
		goto jP
	}
	aij = aii + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = aij
	if aij != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
jP:
	a7Z = m.G1
	a70 = *(*int32)(unsafe.Add(a, uint32(a7Z)+uint32(_consts[80])))
	fG = Fn5581(m, a70)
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
	aik = m.Env.PyTuple_FromArray(m, b+64, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aik
	if aik == 0 {
		wc = 0
		gQ = wc
		gR = wc
		gS = fG
		gT = wc
		gU = er
		goto aF
	}
	ail = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < ail {
		goto jQ
	}
	aim = ail + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = aim
	if aim != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
jQ:
	es = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ain = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < ain {
		goto wZ
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = ain + 1
wZ:
	bv = Fn5574(m, es)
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
	aio = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < aio {
		goto jR
	}
	aip = aio + -1
	*(*int32)(unsafe.Add(a, uint32(es))) = aip
	if aip != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
jR:
	cz = Fn5575(m, 0, bv)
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
	aiq = m.G1
	air = *(*int32)(unsafe.Add(a, uint32(aiq)+uint32(_consts[319])))
	ais = 0
	a71 = *(*int32)(unsafe.Add(a, uint32(aiq)+uint32(_consts[51])))
	wf = Fn5576(m, cz, bv, air, air, ais, a71)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wf
	if wf == ais {
		goto j
	}
	wg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if bv == wg {
		kl = wg
		goto w0
	}
	a72 = m.G1
	a73 = m.Env.PyDict_SetItemString(m, wf, a72+88111, wg)
	a = m.M
	if a73 < 0 {
		goto j
	}
	a74 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	kl = a74
w0:
	ait = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < ait {
		goto jS
	}
	aiu = ait + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = aiu
	if aiu != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
jS:
	aiv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aiv
	wh = m.Env.X_PyDict_NewPresized(m, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = wh
	if wh == aiv {
		goto j
	}
	aiw = m.G1
	a75 = *(*int32)(unsafe.Add(a, uint32(aiw)+uint32(_consts[320])))
	a76 = *(*int32)(unsafe.Add(a, uint32(aiw)+uint32(_consts[321])))
	a77 = m.Env.PyDict_SetItem(m, wh, a75, a76)
	a = m.M
	if a77 < 0 {
		goto j
	}
	aix = m.G1
	a78 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a79 = *(*int32)(unsafe.Add(a, uint32(aix)+uint32(_consts[262])))
	a8a = *(*int32)(unsafe.Add(a, uint32(aix)+uint32(_consts[322])))
	a8b = m.Env.PyDict_SetItem(m, a78, a79, a8a)
	a = m.M
	if a8b < 0 {
		goto j
	}
	aiy = m.G1
	a8c = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8d = *(*int32)(unsafe.Add(a, uint32(aiy)+uint32(_consts[248])))
	a8e = *(*int32)(unsafe.Add(a, uint32(aiy)+uint32(_consts[323])))
	a8f = m.Env.PyDict_SetItem(m, a8c, a8d, a8e)
	a = m.M
	if a8f < 0 {
		goto j
	}
	aiz = m.G1
	a8g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8h = *(*int32)(unsafe.Add(a, uint32(aiz)+uint32(_consts[189])))
	a8i = *(*int32)(unsafe.Add(a, uint32(aiz)+uint32(_consts[232])))
	a8j = m.Env.PyDict_SetItem(m, a8g, a8h, a8i)
	a = m.M
	if a8j < 0 {
		goto j
	}
	aiA = m.G1
	a8k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8l = *(*int32)(unsafe.Add(a, uint32(aiA)+uint32(_consts[324])))
	a8m = *(*int32)(unsafe.Add(a, uint32(aiA)+uint32(_consts[325])))
	a8n = m.Env.PyDict_SetItem(m, a8k, a8l, a8m)
	a = m.M
	if a8n < 0 {
		goto j
	}
	aiB = m.G1
	a8o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8p = *(*int32)(unsafe.Add(a, uint32(aiB)+uint32(_consts[225])))
	a8q = *(*int32)(unsafe.Add(a, uint32(aiB)+uint32(_consts[255])))
	a8r = m.Env.PyDict_SetItem(m, a8o, a8p, a8q)
	a = m.M
	if a8r < 0 {
		goto j
	}
	aiC = m.G1
	a8s = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8t = *(*int32)(unsafe.Add(a, uint32(aiC)+uint32(_consts[326])))
	a8u = *(*int32)(unsafe.Add(a, uint32(aiC)+uint32(_consts[327])))
	a8v = m.Env.PyDict_SetItem(m, a8s, a8t, a8u)
	a = m.M
	if a8v < 0 {
		goto j
	}
	aiD = m.G1
	a8w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8x = *(*int32)(unsafe.Add(a, uint32(aiD)+uint32(_consts[256])))
	a8y = *(*int32)(unsafe.Add(a, uint32(aiD)+uint32(_consts[257])))
	a8z = m.Env.PyDict_SetItem(m, a8w, a8x, a8y)
	a = m.M
	if a8z < 0 {
		goto j
	}
	aiE = m.G1
	a8A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8B = *(*int32)(unsafe.Add(a, uint32(aiE)+uint32(_consts[264])))
	a8C = *(*int32)(unsafe.Add(a, uint32(aiE)+uint32(_consts[328])))
	a8D = m.Env.PyDict_SetItem(m, a8A, a8B, a8C)
	a = m.M
	if a8D < 0 {
		goto j
	}
	aiF = m.G1
	a8E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a8F = *(*int32)(unsafe.Add(a, uint32(aiF)+uint32(_consts[329])))
	a8G = *(*int32)(unsafe.Add(a, uint32(aiF)+uint32(_consts[330])))
	a8H = m.Env.PyDict_SetItem(m, a8E, a8F, a8G)
	a = m.M
	if a8H < 0 {
		goto j
	}
	wi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8I = *(*int32)(unsafe.Add(a, uint32(wi)+4))
	a8J = m.G9
	a8K = m.G1
	aiG = *(*int32)(unsafe.Add(a, uint32(a8K)+uint32(_consts[91])))
	aiH = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if a8I != a8J {
		goto w1
	}
	a8L = m.Env.PyDict_SetItem(m, wi, aiG, aiH)
	a = m.M
	aiI = a8L
w2:
	if aiI < 0 {
		goto j
	}
	wj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aiJ = *(*int32)(unsafe.Add(a, uint32(wj)))
	if 1073741823 < aiJ {
		goto jT
	}
	aiK = aiJ + -1
	*(*int32)(unsafe.Add(a, uint32(wj))) = aiK
	if aiK != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, wj)
	a = m.M
jT:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	wk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8N = *(*int32)(unsafe.Add(a, uint32(wk)+4))
	a8O = m.G9
	a8P = m.G1
	aiL = *(*int32)(unsafe.Add(a, uint32(a8P)+uint32(_consts[320])))
	if a8N != a8O {
		goto w3
	}
	a8Q = m.G5
	a8R = m.Env.PyDict_SetItem(m, wk, aiL, a8Q)
	a = m.M
	aiM = a8R
w4:
	aiN = 0
	if aiN <= aiM {
		goto w5
	}
	bP = 398
	bQ = aiN
B:
	alC = 0
	c = alC
	h = bP
	d = alC
	e = cz
	f = bv
	g = bQ
	i = er
	goto a
j:
	alD = 0
	gQ = alD
	gR = alD
	gS = cz
	gT = bv
	gU = er
	goto aF
w1:
	a8M = m.Env.PyObject_SetItem(m, wi, aiG, aiH)
	a = m.M
	aiI = a8M
	goto w2
w3:
	a8S = m.G5
	a8T = m.Env.PyObject_SetItem(m, wk, aiL, a8S)
	a = m.M
	aiM = a8T
	goto w4
w5:
	wl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8U = *(*int32)(unsafe.Add(a, uint32(wl)+4))
	a8V = m.G9
	a8W = m.G1
	aiO = *(*int32)(unsafe.Add(a, uint32(a8W)+uint32(_consts[262])))
	if a8U != a8V {
		goto w6
	}
	a8X = m.G5
	a8Y = m.Env.PyDict_SetItem(m, wl, aiO, a8X)
	a = m.M
	aiP = a8Y
w7:
	aiQ = 0
	if aiQ <= aiP {
		goto w8
	}
	bP = 399
	bQ = aiQ
	goto B
w6:
	a8Z = m.G5
	a80 = m.Env.PyObject_SetItem(m, wl, aiO, a8Z)
	a = m.M
	aiP = a80
	goto w7
w8:
	wm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a81 = *(*int32)(unsafe.Add(a, uint32(wm)+4))
	a82 = m.G9
	a83 = m.G1
	aiR = *(*int32)(unsafe.Add(a, uint32(a83)+uint32(_consts[248])))
	if a81 != a82 {
		goto w9
	}
	a84 = m.G5
	a85 = m.Env.PyDict_SetItem(m, wm, aiR, a84)
	a = m.M
	aiS = a85
xa:
	aiT = 0
	if aiT <= aiS {
		goto xb
	}
	bP = 400
	bQ = aiT
	goto B
w9:
	a86 = m.G5
	a87 = m.Env.PyObject_SetItem(m, wm, aiR, a86)
	a = m.M
	aiS = a87
	goto xa
xb:
	wn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a88 = *(*int32)(unsafe.Add(a, uint32(wn)+4))
	a89 = m.G9
	a9a = m.G1
	aiU = *(*int32)(unsafe.Add(a, uint32(a9a)+uint32(_consts[189])))
	if a88 != a89 {
		goto xc
	}
	a9b = m.G5
	a9c = m.Env.PyDict_SetItem(m, wn, aiU, a9b)
	a = m.M
	aiV = a9c
xd:
	aiW = 0
	if aiW <= aiV {
		goto xe
	}
	bP = 401
	bQ = aiW
	goto B
xc:
	a9d = m.G5
	a9e = m.Env.PyObject_SetItem(m, wn, aiU, a9d)
	a = m.M
	aiV = a9e
	goto xd
xe:
	wo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9f = *(*int32)(unsafe.Add(a, uint32(wo)+4))
	a9g = m.G9
	a9h = m.G1
	aiX = *(*int32)(unsafe.Add(a, uint32(a9h)+uint32(_consts[324])))
	if a9f != a9g {
		goto xf
	}
	a9i = m.G5
	a9j = m.Env.PyDict_SetItem(m, wo, aiX, a9i)
	a = m.M
	aiY = a9j
xg:
	aiZ = 0
	if aiZ <= aiY {
		goto xh
	}
	bP = 402
	bQ = aiZ
	goto B
xf:
	a9k = m.G5
	a9l = m.Env.PyObject_SetItem(m, wo, aiX, a9k)
	a = m.M
	aiY = a9l
	goto xg
xh:
	wp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9m = *(*int32)(unsafe.Add(a, uint32(wp)+4))
	a9n = m.G9
	a9o = m.G1
	ai0 = *(*int32)(unsafe.Add(a, uint32(a9o)+uint32(_consts[225])))
	if a9m != a9n {
		goto xi
	}
	a9p = m.G5
	a9q = m.Env.PyDict_SetItem(m, wp, ai0, a9p)
	a = m.M
	ai1 = a9q
xj:
	ai2 = 0
	if ai2 <= ai1 {
		goto xk
	}
	bP = 403
	bQ = ai2
	goto B
xi:
	a9r = m.G5
	a9s = m.Env.PyObject_SetItem(m, wp, ai0, a9r)
	a = m.M
	ai1 = a9s
	goto xj
xk:
	wq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9t = *(*int32)(unsafe.Add(a, uint32(wq)+4))
	a9u = m.G9
	a9v = m.G1
	ai3 = *(*int32)(unsafe.Add(a, uint32(a9v)+uint32(_consts[326])))
	if a9t != a9u {
		goto xl
	}
	a9w = m.G5
	a9x = m.Env.PyDict_SetItem(m, wq, ai3, a9w)
	a = m.M
	ai4 = a9x
xm:
	ai5 = 0
	if ai5 <= ai4 {
		goto xn
	}
	bP = 404
	bQ = ai5
	goto B
xl:
	a9y = m.G5
	a9z = m.Env.PyObject_SetItem(m, wq, ai3, a9y)
	a = m.M
	ai4 = a9z
	goto xm
xn:
	wr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9A = *(*int32)(unsafe.Add(a, uint32(wr)+4))
	a9B = m.G9
	a9C = m.G1
	ai6 = *(*int32)(unsafe.Add(a, uint32(a9C)+uint32(_consts[256])))
	if a9A != a9B {
		goto xo
	}
	a9D = m.G5
	a9E = m.Env.PyDict_SetItem(m, wr, ai6, a9D)
	a = m.M
	ai7 = a9E
xp:
	ai8 = 0
	if ai8 <= ai7 {
		goto xq
	}
	bP = 405
	bQ = ai8
	goto B
xo:
	a9F = m.G5
	a9G = m.Env.PyObject_SetItem(m, wr, ai6, a9F)
	a = m.M
	ai7 = a9G
	goto xp
xq:
	ws = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9H = *(*int32)(unsafe.Add(a, uint32(ws)+4))
	a9I = m.G9
	a9J = m.G1
	ai9 = *(*int32)(unsafe.Add(a, uint32(a9J)+uint32(_consts[264])))
	if a9H != a9I {
		goto xr
	}
	a9K = m.G5
	a9L = m.Env.PyDict_SetItem(m, ws, ai9, a9K)
	a = m.M
	aja = a9L
xs:
	ajb = 0
	if ajb <= aja {
		goto xt
	}
	bP = 407
	bQ = ajb
	goto B
xr:
	a9M = m.G5
	a9N = m.Env.PyObject_SetItem(m, ws, ai9, a9M)
	a = m.M
	aja = a9N
	goto xs
xt:
	wt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9O = *(*int32)(unsafe.Add(a, uint32(wt)+4))
	a9P = m.G9
	a9Q = m.G1
	ajc = *(*int32)(unsafe.Add(a, uint32(a9Q)+uint32(_consts[329])))
	if a9O != a9P {
		goto xu
	}
	a9R = m.G5
	a9S = m.Env.PyDict_SetItem(m, wt, ajc, a9R)
	a = m.M
	ajd = a9S
xv:
	aje = 0
	if aje <= ajd {
		goto xw
	}
	bP = 408
	bQ = aje
	goto B
xu:
	a9T = m.G5
	a9U = m.Env.PyObject_SetItem(m, wt, ajc, a9T)
	a = m.M
	ajd = a9U
	goto xv
xw:
	a9V = m.G1
	a9W = *(*int32)(unsafe.Add(a, uint32(a9V)+uint32(_consts[319])))
	a9X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajf = 0
	wu = Fn5579(m, cz, a9W, bv, a9X, ajf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = wu
	if wu == ajf {
		goto j
	}
	a9Y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wu)
	a = m.M
	ajg = m.G1
	a9Z = *(*int32)(unsafe.Add(a, uint32(ajg)+uint32(_consts[1])))
	a90 = *(*int32)(unsafe.Add(a, uint32(ajg)+uint32(_consts[319])))
	a91 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a92 = m.Env.PyDict_SetItem(m, a9Z, a90, a91)
	a = m.M
	if a92 < 0 {
		goto j
	}
	wv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ajh = *(*int32)(unsafe.Add(a, uint32(wv)))
	if 1073741823 < ajh {
		goto jU
	}
	aji = ajh + -1
	*(*int32)(unsafe.Add(a, uint32(wv))) = aji
	if aji != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, wv)
	a = m.M
jU:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ww = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajj = *(*int32)(unsafe.Add(a, uint32(ww)))
	if 1073741823 < ajj {
		goto jV
	}
	ajk = ajj + -1
	*(*int32)(unsafe.Add(a, uint32(ww))) = ajk
	if ajk != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, ww)
	a = m.M
jV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ajl = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < ajl {
		goto jW
	}
	ajm = ajl + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = ajm
	if ajm != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
jW:
	ajn = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ajn {
		goto jX
	}
	ajo = ajn + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ajo
	if ajo != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
jX:
	b7 = 411
	a93 = m.G1
	a94 = *(*int32)(unsafe.Add(a, uint32(a93)+uint32(_consts[80])))
	fH = Fn5581(m, a94)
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
	ajp = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < ajp {
		goto jY
	}
	ajq = ajp + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = ajq
	if ajq != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
jY:
	ajr = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ajr {
		goto xx
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = ajr + 1
xx:
	ajs = Fn5574(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ajs
	if ajs == 0 {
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
	ajt = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ajt {
		goto jZ
	}
	aju = ajt + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = aju
	if aju != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
jZ:
	a95 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQ = Fn5575(m, 0, a95)
	a = m.M
	if aQ == 0 {
		ajv = 0
		s = ajv
		t = b7
		u = ajv
		v = aw
		w = bb
		goto c
	}
	ajw = m.G1
	a96 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajx = *(*int32)(unsafe.Add(a, uint32(ajw)+uint32(_consts[331])))
	ajy = 0
	a97 = *(*int32)(unsafe.Add(a, uint32(ajw)+uint32(_consts[51])))
	wy = Fn5576(m, aQ, a96, ajx, ajx, ajy, a97)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = wy
	if wy == ajy {
		goto j0
	}
	a98 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a98 == aw {
		goto xy
	}
	a99 = m.G1
	baa = m.Env.PyDict_SetItemString(m, wy, a99+88111, aw)
	a = m.M
	if baa < 0 {
		goto j0
	}
xy:
	ajz = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ajz {
		goto j1
	}
	ajA = ajz + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = ajA
	if ajA != 0 {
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
	ajB = m.G1
	bab = *(*int32)(unsafe.Add(a, uint32(ajB)+uint32(_consts[85])))
	bac = *(*int32)(unsafe.Add(a, uint32(ajB)+uint32(_consts[58])))
	bad = m.Env.PyDict_SetItem(m, bO, bab, bac)
	a = m.M
	if bad < 0 {
		goto aG
	}
	ajC = m.G1
	bae = *(*int32)(unsafe.Add(a, uint32(ajC)+uint32(_consts[97])))
	baf = *(*int32)(unsafe.Add(a, uint32(ajC)+uint32(_consts[86])))
	bag = m.Env.PyDict_SetItem(m, bO, bae, baf)
	a = m.M
	if bag < 0 {
		goto aG
	}
	ajD = m.G1
	bah = *(*int32)(unsafe.Add(a, uint32(ajD)+uint32(_consts[194])))
	bai = *(*int32)(unsafe.Add(a, uint32(ajD)+uint32(_consts[195])))
	baj = m.Env.PyDict_SetItem(m, bO, bah, bai)
	a = m.M
	if baj < 0 {
		goto aG
	}
	wz = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bak = *(*int32)(unsafe.Add(a, uint32(wz)+4))
	bal = m.G9
	bam = m.G1
	ajE = *(*int32)(unsafe.Add(a, uint32(bam)+uint32(_consts[91])))
	if bak != bal {
		goto xz
	}
	ban = m.Env.PyDict_SetItem(m, wz, ajE, bO)
	a = m.M
	ajF = ban
xA:
	if ajF < 0 {
		goto aG
	}
	ajG = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ajG {
		goto j2
	}
	ajH = ajG + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = ajH
	if ajH != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
j2:
	wA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bap = *(*int32)(unsafe.Add(a, uint32(wA)+4))
	baq = m.G9
	bar = m.G1
	ajI = *(*int32)(unsafe.Add(a, uint32(bar)+uint32(_consts[97])))
	if bap != baq {
		goto xB
	}
	bas = m.G5
	bat = m.Env.PyDict_SetItem(m, wA, ajI, bas)
	a = m.M
	ajJ = bat
xC:
	ajK = 0
	if ajK <= ajJ {
		goto xD
	}
	aR = 413
	aS = aQ
	aT = ajK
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
	bao = m.Env.PyObject_SetItem(m, wz, ajE, bO)
	a = m.M
	ajF = bao
	goto xA
xB:
	bau = m.G5
	bav = m.Env.PyObject_SetItem(m, wA, ajI, bau)
	a = m.M
	ajJ = bav
	goto xC
xD:
	wB = *(*int32)(unsafe.Add(a, uint32(b)+40))
	baw = *(*int32)(unsafe.Add(a, uint32(wB)+4))
	bax = m.G9
	bay = m.G1
	ajL = *(*int32)(unsafe.Add(a, uint32(bay)+uint32(_consts[194])))
	if baw != bax {
		goto xE
	}
	baz = m.G5
	baA = m.Env.PyDict_SetItem(m, wB, ajL, baz)
	a = m.M
	ajM = baA
xF:
	ajN = 0
	if ajN <= ajM {
		goto xG
	}
	aR = 414
	aS = aQ
	aT = ajN
	aU = bb
	goto n
xE:
	baB = m.G5
	baC = m.Env.PyObject_SetItem(m, wB, ajL, baB)
	a = m.M
	ajM = baC
	goto xF
xG:
	baD = m.G1
	baE = *(*int32)(unsafe.Add(a, uint32(baD)+uint32(_consts[331])))
	baF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	baG = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ajO = 0
	et = Fn5579(m, aQ, baE, baF, baG, ajO)
	a = m.M
	if et == ajO {
		hF = b7
		hG = aQ
		hH = bb
		goto ad
	}
	baH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, et)
	a = m.M
	ajP = m.G1
	baI = *(*int32)(unsafe.Add(a, uint32(ajP)+uint32(_consts[1])))
	baJ = *(*int32)(unsafe.Add(a, uint32(ajP)+uint32(_consts[331])))
	baK = m.Env.PyDict_SetItem(m, baI, baJ, et)
	a = m.M
	if !(0 <= baK) {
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
	ajQ = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < ajQ {
		goto j3
	}
	ajR = ajQ + -1
	*(*int32)(unsafe.Add(a, uint32(et))) = ajR
	if ajR != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
j3:
	wD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ajS = *(*int32)(unsafe.Add(a, uint32(wD)))
	if 1073741823 < ajS {
		goto j4
	}
	ajT = ajS + -1
	*(*int32)(unsafe.Add(a, uint32(wD))) = ajT
	if ajT != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, wD)
	a = m.M
j4:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	ajU = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ajU {
		goto j5
	}
	ajV = ajU + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ajV
	if ajV != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
j5:
	wE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajW = *(*int32)(unsafe.Add(a, uint32(wE)))
	if 1073741823 < ajW {
		goto j6
	}
	ajX = ajW + -1
	*(*int32)(unsafe.Add(a, uint32(wE))) = ajX
	if ajX != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, wE)
	a = m.M
j6:
	ajY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ajY
	baL = m.G1
	baM = *(*int32)(unsafe.Add(a, uint32(baL)+uint32(_consts[80])))
	wF = Fn5581(m, baM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wF
	eu = 417
	if wF == ajY {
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
	ajZ = *(*int32)(unsafe.Add(a, uint32(wG)))
	if 1073741823 < ajZ {
		goto j7
	}
	aj0 = ajZ + -1
	*(*int32)(unsafe.Add(a, uint32(wG))) = aj0
	if aj0 != 0 {
		goto j7
	}
	m.Env.X_Py_Dealloc(m, wG)
	a = m.M
j7:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bw
	aj1 = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < aj1 {
		aj2 = bw
		goto xH
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = aj1 + 1
	baN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aj2 = baN
xH:
	aj3 = Fn5574(m, aj2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj3
	if aj3 == 0 {
		goto bo
	}
	wH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aj4 = *(*int32)(unsafe.Add(a, uint32(wH)))
	if 1073741823 < aj4 {
		goto j8
	}
	aj5 = aj4 + -1
	*(*int32)(unsafe.Add(a, uint32(wH))) = aj5
	if aj5 != 0 {
		goto j8
	}
	m.Env.X_Py_Dealloc(m, wH)
	a = m.M
j8:
	wI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wI
	baO = *(*int32)(unsafe.Add(a, uint32(b)+40))
	wJ = Fn5575(m, wI, baO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wJ
	if wJ == wI {
		goto bo
	}
	aj6 = m.G1
	baP = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj7 = *(*int32)(unsafe.Add(a, uint32(aj6)+uint32(_consts[332])))
	aj8 = 0
	baQ = *(*int32)(unsafe.Add(a, uint32(aj6)+uint32(_consts[51])))
	y = Fn5576(m, wJ, baP, aj7, aj7, aj8, baQ)
	a = m.M
	if y == aj8 {
		goto bo
	}
	baR = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if baR == bw {
		goto j9
	}
	baS = m.G1
	baT = m.Env.PyDict_SetItemString(m, y, baS+88111, bw)
	a = m.M
	if 0 <= baT {
		goto j9
	}
	aj9 = 0
	alz = aj9
	alA = aj9
	alB = y
xI:
	c = alz
	h = eu
	d = alA
	e = alB
	f = bw
	g = 0
	i = aC
	goto a
bo:
	wW = 0
	alz = wW
	alA = wW
	alB = wW
	goto xI
j9:
	aka = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < aka {
		goto ka
	}
	akb = aka + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = akb
	if akb != 0 {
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
	akc = m.G1
	baU = *(*int32)(unsafe.Add(a, uint32(akc)+uint32(_consts[333])))
	baV = *(*int32)(unsafe.Add(a, uint32(akc)+uint32(_consts[58])))
	baW = m.Env.PyDict_SetItem(m, ap, baU, baV)
	a = m.M
	if baW < 0 {
		goto s
	}
	akd = m.G1
	baX = *(*int32)(unsafe.Add(a, uint32(akd)+uint32(_consts[334])))
	baY = *(*int32)(unsafe.Add(a, uint32(akd)+uint32(_consts[94])))
	baZ = m.Env.PyDict_SetItem(m, ap, baX, baY)
	a = m.M
	if baZ < 0 {
		goto s
	}
	ake = m.G1
	ba0 = *(*int32)(unsafe.Add(a, uint32(ake)+uint32(_consts[335])))
	ba1 = *(*int32)(unsafe.Add(a, uint32(ake)+uint32(_consts[86])))
	ba2 = m.Env.PyDict_SetItem(m, ap, ba0, ba1)
	a = m.M
	if ba2 < 0 {
		goto s
	}
	akf = m.G1
	ba3 = *(*int32)(unsafe.Add(a, uint32(akf)+uint32(_consts[268])))
	ba4 = *(*int32)(unsafe.Add(a, uint32(akf)+uint32(_consts[269])))
	ba5 = m.Env.PyDict_SetItem(m, ap, ba3, ba4)
	a = m.M
	if ba5 < 0 {
		goto s
	}
	akg = m.G1
	ba6 = *(*int32)(unsafe.Add(a, uint32(akg)+uint32(_consts[336])))
	ba7 = *(*int32)(unsafe.Add(a, uint32(akg)+uint32(_consts[337])))
	ba8 = m.Env.PyDict_SetItem(m, ap, ba6, ba7)
	a = m.M
	if ba8 < 0 {
		goto s
	}
	akh = m.G1
	ba9 = *(*int32)(unsafe.Add(a, uint32(akh)+uint32(_consts[338])))
	bba = *(*int32)(unsafe.Add(a, uint32(akh)+uint32(_consts[330])))
	bbb = m.Env.PyDict_SetItem(m, ap, ba9, bba)
	a = m.M
	if bbb < 0 {
		goto s
	}
	aki = m.G1
	bbc = *(*int32)(unsafe.Add(a, uint32(aki)+uint32(_consts[339])))
	bbd = *(*int32)(unsafe.Add(a, uint32(aki)+uint32(_consts[340])))
	bbe = m.Env.PyDict_SetItem(m, ap, bbc, bbd)
	a = m.M
	if bbe < 0 {
		goto s
	}
	akj = m.G1
	bbf = *(*int32)(unsafe.Add(a, uint32(akj)+uint32(_consts[266])))
	bbg = *(*int32)(unsafe.Add(a, uint32(akj)+uint32(_consts[267])))
	bbh = m.Env.PyDict_SetItem(m, ap, bbf, bbg)
	a = m.M
	if bbh < 0 {
		goto s
	}
	akk = m.G1
	bbi = *(*int32)(unsafe.Add(a, uint32(akk)+uint32(_consts[259])))
	bbj = *(*int32)(unsafe.Add(a, uint32(akk)+uint32(_consts[341])))
	bbk = m.Env.PyDict_SetItem(m, ap, bbi, bbj)
	a = m.M
	if bbk < 0 {
		goto s
	}
	akl = m.G1
	bbl = *(*int32)(unsafe.Add(a, uint32(akl)+uint32(_consts[194])))
	bbm = *(*int32)(unsafe.Add(a, uint32(akl)+uint32(_consts[195])))
	bbn = m.Env.PyDict_SetItem(m, ap, bbl, bbm)
	a = m.M
	if bbn < 0 {
		goto s
	}
	bbo = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bbp = m.G9
	bbq = m.G1
	akm = *(*int32)(unsafe.Add(a, uint32(bbq)+uint32(_consts[91])))
	if bbo != bbp {
		goto xK
	}
	bbr = m.Env.PyDict_SetItem(m, y, akm, ap)
	a = m.M
	akn = bbr
xL:
	if akn < 0 {
		goto s
	}
	ako = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ako {
		goto kb
	}
	akp = ako + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = akp
	if akp != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
kb:
	bbt = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bbu = m.G9
	bbv = m.G1
	akq = *(*int32)(unsafe.Add(a, uint32(bbv)+uint32(_consts[335])))
	if bbt != bbu {
		goto xM
	}
	bbw = m.G5
	bbx = m.Env.PyDict_SetItem(m, y, akq, bbw)
	a = m.M
	akr = bbx
xN:
	aks = 0
	if aks <= akr {
		goto xO
	}
	b8 = 420
	b9 = aks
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
	bbs = m.Env.PyObject_SetItem(m, y, akm, ap)
	a = m.M
	akn = bbs
	goto xL
xM:
	bby = m.G5
	bbz = m.Env.PyObject_SetItem(m, y, akq, bby)
	a = m.M
	akr = bbz
	goto xN
xO:
	bbA = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bbB = m.G9
	bbC = m.G1
	akt = *(*int32)(unsafe.Add(a, uint32(bbC)+uint32(_consts[268])))
	if bbA != bbB {
		goto xP
	}
	bbD = m.G5
	bbE = m.Env.PyDict_SetItem(m, y, akt, bbD)
	a = m.M
	aku = bbE
xQ:
	akv = 0
	if akv <= aku {
		goto xR
	}
	b8 = 421
	b9 = akv
	goto H
xP:
	bbF = m.G5
	bbG = m.Env.PyObject_SetItem(m, y, akt, bbF)
	a = m.M
	aku = bbG
	goto xQ
xR:
	bbH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bbI = m.G9
	bbJ = m.G1
	akw = *(*int32)(unsafe.Add(a, uint32(bbJ)+uint32(_consts[336])))
	if bbH != bbI {
		goto xS
	}
	bbK = m.G5
	bbL = m.Env.PyDict_SetItem(m, y, akw, bbK)
	a = m.M
	akx = bbL
xT:
	aky = 0
	if aky <= akx {
		goto xU
	}
	b8 = 423
	b9 = aky
	goto H
xS:
	bbM = m.G5
	bbN = m.Env.PyObject_SetItem(m, y, akw, bbM)
	a = m.M
	akx = bbN
	goto xT
xU:
	bbO = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bbP = m.G9
	bbQ = m.G1
	akz = *(*int32)(unsafe.Add(a, uint32(bbQ)+uint32(_consts[338])))
	if bbO != bbP {
		goto xV
	}
	bbR = m.G5
	bbS = m.Env.PyDict_SetItem(m, y, akz, bbR)
	a = m.M
	akA = bbS
xW:
	akB = 0
	if akB <= akA {
		goto xX
	}
	b8 = 424
	b9 = akB
	goto H
xV:
	bbT = m.G5
	bbU = m.Env.PyObject_SetItem(m, y, akz, bbT)
	a = m.M
	akA = bbU
	goto xW
xX:
	bbV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bbW = m.G9
	bbX = m.G1
	akC = *(*int32)(unsafe.Add(a, uint32(bbX)+uint32(_consts[339])))
	if bbV != bbW {
		goto xY
	}
	bbY = m.G5
	bbZ = m.Env.PyDict_SetItem(m, y, akC, bbY)
	a = m.M
	akD = bbZ
xZ:
	akE = 0
	if akE <= akD {
		goto x0
	}
	b8 = 425
	b9 = akE
	goto H
xY:
	bb0 = m.G5
	bb1 = m.Env.PyObject_SetItem(m, y, akC, bb0)
	a = m.M
	akD = bb1
	goto xZ
x0:
	bb2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bb3 = m.G9
	bb4 = m.G1
	akF = *(*int32)(unsafe.Add(a, uint32(bb4)+uint32(_consts[266])))
	if bb2 != bb3 {
		goto x1
	}
	bb5 = m.G5
	bb6 = m.Env.PyDict_SetItem(m, y, akF, bb5)
	a = m.M
	akG = bb6
x2:
	akH = 0
	if akH <= akG {
		goto x3
	}
	b8 = 426
	b9 = akH
	goto H
x1:
	bb7 = m.G5
	bb8 = m.Env.PyObject_SetItem(m, y, akF, bb7)
	a = m.M
	akG = bb8
	goto x2
x3:
	bb9 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bca = m.G9
	bcb = m.G1
	akI = *(*int32)(unsafe.Add(a, uint32(bcb)+uint32(_consts[259])))
	if bb9 != bca {
		goto x4
	}
	bcc = m.G5
	bcd = m.Env.PyDict_SetItem(m, y, akI, bcc)
	a = m.M
	akJ = bcd
x5:
	akK = 0
	if akK <= akJ {
		goto x6
	}
	b8 = 427
	b9 = akK
	goto H
x4:
	bce = m.G5
	bcf = m.Env.PyObject_SetItem(m, y, akI, bce)
	a = m.M
	akJ = bcf
	goto x5
x6:
	bcg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bch = m.G9
	bci = m.G1
	akL = *(*int32)(unsafe.Add(a, uint32(bci)+uint32(_consts[194])))
	if bcg != bch {
		goto x7
	}
	bcj = m.G5
	bck = m.Env.PyDict_SetItem(m, y, akL, bcj)
	a = m.M
	akM = bck
x8:
	akN = 0
	if akN <= akM {
		goto x9
	}
	b8 = 428
	b9 = akN
	goto H
x7:
	bcl = m.G5
	bcm = m.Env.PyObject_SetItem(m, y, akL, bcl)
	a = m.M
	akM = bcm
	goto x8
x9:
	bcn = m.G1
	bco = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bcp = *(*int32)(unsafe.Add(a, uint32(bcn)+uint32(_consts[332])))
	bcq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ev = Fn5579(m, bco, bcp, bcq, y, 0)
	a = m.M
	if ev == 0 {
		akO = 0
		s = akO
		t = eu
		u = akO
		v = y
		w = aC
		goto c
	}
	bcr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ev)
	a = m.M
	akP = m.G1
	bcs = *(*int32)(unsafe.Add(a, uint32(akP)+uint32(_consts[1])))
	bct = *(*int32)(unsafe.Add(a, uint32(akP)+uint32(_consts[332])))
	bcu = m.Env.PyDict_SetItem(m, bcs, bct, ev)
	a = m.M
	if !(0 <= bcu) {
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
	akQ = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < akQ {
		goto kc
	}
	akR = akQ + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = akR
	if akR != 0 {
		goto kc
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
kc:
	akS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < akS {
		goto kd
	}
	akT = akS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = akT
	if akT != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
kd:
	wL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	akU = *(*int32)(unsafe.Add(a, uint32(wL)))
	if 1073741823 < akU {
		goto ke
	}
	akV = akU + -1
	*(*int32)(unsafe.Add(a, uint32(wL))) = akV
	if akV != 0 {
		goto ke
	}
	m.Env.X_Py_Dealloc(m, wL)
	a = m.M
ke:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	wM = *(*int32)(unsafe.Add(a, uint32(b)+40))
	akW = *(*int32)(unsafe.Add(a, uint32(wM)))
	if 1073741823 < akW {
		goto kf
	}
	akX = akW + -1
	*(*int32)(unsafe.Add(a, uint32(wM))) = akX
	if akX != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, wM)
	a = m.M
kf:
	akY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = akY
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = akY
	bcv = m.G1
	bcw = *(*int32)(unsafe.Add(a, uint32(bcv)+uint32(_consts[128])))
	cA = Fn5581(m, bcw)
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
	bcx = m.G1
	akZ = *(*int32)(unsafe.Add(a, uint32(bcx)+uint32(_consts[342])))
	bcy = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	ak0 = *(*int32)(unsafe.Add(a, uint32(bcy)+72))
	if ak0 == 0 {
		goto ya
	}
	bcz = m.T0[ak0].(func(*base.Module, int32, int32) int32)(m, cA, akZ)
	a = m.M
	fI = bcz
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
	bcA = m.Env.PyObject_GetAttr(m, cA, akZ)
	a = m.M
	fI = bcA
	goto yb
yc:
	ak1 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < ak1 {
		goto kg
	}
	ak2 = ak1 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = ak2
	if ak2 != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
kg:
	wN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wN
	bcB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bcB
	bcC = Fn5585(m, fI, b+68, -2147483648, wN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bcC
	bcD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn5561(m, bcD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wN
	ak3 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < ak3 {
		goto kh
	}
	ak4 = ak3 + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = ak4
	if ak4 != 0 {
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
	ak5 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if 1073741823 < ak5 {
		goto ki
	}
	ak6 = ak5 + -1
	*(*int32)(unsafe.Add(a, uint32(ko))) = ak6
	if ak6 != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, ko)
	a = m.M
ki:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	bcE = m.G1
	bcF = *(*int32)(unsafe.Add(a, uint32(bcE)+uint32(_consts[258])))
	gL = Fn5581(m, bcF)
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
	bcG = m.G1
	ak7 = *(*int32)(unsafe.Add(a, uint32(bcG)+uint32(_consts[342])))
	bcH = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	ak8 = *(*int32)(unsafe.Add(a, uint32(bcH)+72))
	if ak8 == 0 {
		goto yd
	}
	bcI = m.T0[ak8].(func(*base.Module, int32, int32) int32)(m, gL, ak7)
	a = m.M
	fJ = bcI
ye:
	if fJ == 0 {
		goto kj
	}
	wO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak9 = *(*int32)(unsafe.Add(a, uint32(wO)))
	if 1073741823 < ak9 {
		goto kk
	}
	ala = ak9 + -1
	*(*int32)(unsafe.Add(a, uint32(wO))) = ala
	if ala != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, wO)
	a = m.M
kk:
	alb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = alb
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	alc = Fn5585(m, fJ, b+68, -2147483648, alb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = alc
	ald = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < ald {
		gN = alc
		goto yf
	}
	ale = ald + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = ale
	if ale != 0 {
		goto yg
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
yg:
	bcK = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gN = bcK
yf:
	if gN == 0 {
		goto kj
	}
	alf = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < alf {
		goto kl
	}
	alg = alf + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = alg
	if alg != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
kl:
	alh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = alh
	wP = 433
	bcL = m.G1
	bcM = *(*int32)(unsafe.Add(a, uint32(bcL)+uint32(_consts[223])))
	cB = Fn5581(m, bcM)
	a = m.M
	if cB == alh {
		bx = wP
		by = aC
		goto r
	}
	bcN = m.G1
	ali = *(*int32)(unsafe.Add(a, uint32(bcN)+uint32(_consts[342])))
	bcO = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	alj = *(*int32)(unsafe.Add(a, uint32(bcO)+72))
	if alj == 0 {
		goto yh
	}
	bcP = m.T0[alj].(func(*base.Module, int32, int32) int32)(m, cB, ali)
	a = m.M
	wQ = bcP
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
	bcJ = m.Env.PyObject_GetAttr(m, gL, ak7)
	a = m.M
	fJ = bcJ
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
	bcQ = m.Env.PyObject_GetAttr(m, cB, ali)
	a = m.M
	wQ = bcQ
	goto yi
yj:
	alk = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < alk {
		goto km
	}
	all = alk + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = all
	if all != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
km:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	alm = 0
	bcR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aln = Fn5585(m, bcR, b+68, -2147483648, alm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aln
	wR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	alo = *(*int32)(unsafe.Add(a, uint32(wR)))
	if 1073741823 < alo {
		gO = aln
		goto yk
	}
	alp = alo + -1
	*(*int32)(unsafe.Add(a, uint32(wR))) = alp
	if alp != 0 {
		goto yl
	}
	m.Env.X_Py_Dealloc(m, wR)
	a = m.M
yl:
	bcS = *(*int32)(unsafe.Add(a, uint32(b)+40))
	gO = bcS
yk:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = fK
	if gO == fK {
		c = alm
		h = wP
		d = fK
		e = fK
		f = fK
		g = fK
		i = aC
		goto a
	}
	alq = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < alq {
		goto kn
	}
	alr = alq + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = alr
	if alr != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
kn:
	als = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = als
	wS = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = wS
	if wS == 0 {
		alt = 1
		kq = 0
		c = kq
		h = alt
		d = kq
		e = kq
		f = als
		g = kq
		i = alt
		goto a
	}
	alu = 0
	alv = m.G1
	bcT = *(*int32)(unsafe.Add(a, uint32(alv)+uint32(_consts[1])))
	bcU = *(*int32)(unsafe.Add(a, uint32(alv)+uint32(_consts[343])))
	bcV = m.Env.PyDict_SetItem(m, bcT, bcU, wS)
	a = m.M
	if !(alu <= bcV) {
		alw = 1
		kr = 0
		c = kr
		h = alw
		d = kr
		e = kr
		f = alu
		g = kr
		i = alw
		goto a
	}
	wT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	alx = *(*int32)(unsafe.Add(a, uint32(wT)))
	if 1073741823 < alx {
		goto C
	}
	aly = alx + -1
	*(*int32)(unsafe.Add(a, uint32(wT))) = aly
	if aly != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, wT)
	a = m.M
	goto C
kr:
	bc6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc6 != 0 {
		goto C
	}
	bc7 = m.G1
	bc8 = m.G3
	bc9 = *(*int32)(unsafe.Add(a, uint32(bc8)))
	m.Env.PyErr_SetString(m, bc9, bc7+22190)
	a = m.M
	goto C
kt:
	anJ = 0
	goto ku
}
