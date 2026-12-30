//go:build !arm64 && !amd64

package p4

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p3"
	"unsafe"
)

func Fn3356(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, aoA, b, aoB, zw, aoC, aoD, aoE, zx, zy, fr, bF, zz, zA, zB, zC int32
	var zD, zE, hs, aoF, aoG, aoH, aoI, ht, zF, hu, zG, aoJ, hv, aoK, hw, hx int32
	var aoL, zH, hy, zI, zJ, hz, zK, zL, hA, L, cF, zM, zN, hB, aoM, aoN int32
	var bG, fs, aV, aoO, aoP, zO, zP, aoQ, zQ, zR, hC, cG, aoR, aoS, hD, ft int32
	var hE, hF, fu, fv, hG, hH, fw, hI, aoT, aoU, zS, zT, fx, aoV, fy, zU int32
	var zV, aoW, zW, zX, hJ, fz, zY, aoX, zZ, z0, hK, z1, z2, z3, z4, z5 int32
	var hL, aoY, aoZ, ao0, z6, z7, bH, fA, hM, hN, ao1, ao2, ao3, z8, z9, fB int32
	var ao4, Aa, ao5, cH, cI, Ab, Ac, Ad, Ae, Af, ao6, Ag, ao7, ao8, ao9, Ah int32
	var cJ, Ai, Aj, Ak, Al, apa, apb, Am, apc, apd, hO, An, ape, Ao, apf, apg int32
	var aph, Ap, hP, api, apj, apk, apl, hQ, apm, apn, Aq, Ar, apo, app, As, apq int32
	var At, apr, Au, aps, Av, apt, fC, apu, Aw, apv, fD, apw, fE, hR, apx, Ax int32
	var hS, fF, apy, apz, apA, hT, Ay, Az, hU, AA, AB, AC, apB, P, apC, fG int32
	var hV, apD, AD, hW, apE, apF, apG, hX, AE, AF, hY, AG, AH, AI, fH, apH int32
	var apI, apJ, apK, fI, aW, hZ, AJ, AK, AL, h0, apL, apM, apN, h1, AM, AN int32
	var AO, apO, h2, apP, apQ, apR, h3, AP, AQ, AR, apS, h4, fJ, apT, apU, apV int32
	var h5, AS, AT, h6, AU, AV, AW, AX, apW, fK, apX, fL, h7, apY, AY, h8 int32
	var fM, apZ, ap0, ap1, h9, AZ, A0, ia, A1, A2, A3, ap2, cK, ap3, fN, ib int32
	var ap4, A4, ic, ap5, ap6, ap7, id, A5, A6, ie, A7, A8, fO, ap8, ap9, fP int32
	var A9, fQ, Ba, aqa, aqb, aqc, ig, Bb, Bc, Bd, aqd, Z, aqe, fR, ih, aqf int32
	var Be, ii, aqg, aqh, aqi, ij, Bf, Bg, ik, Bh, Bi, il, aqj, aqk, aql, fS int32
	var im, Bj, Bk, Bl, in, aqm, aqn, aqo, io, Bm, Bn, Bo, aqp, ip, aqq, aqr int32
	var aqs, iq, Bp, Bq, ir, Br, Bs, fT, aqt, aqu, fU, Bt, aqv, aqw, aqx, is int32
	var Bu, Bv, fV, aqy, aqz, fW, Bw, aqA, aqB, aqC, it, Bx, By, fX, aqD, aqE int32
	var fY, Bz, fZ, BA, aqF, aqG, aqH, iu, BB, BC, BD, ah, aqI, aqJ, aqK, aqL int32
	var aqM, aqN, aqO, iv, BE, BF, aqP, aqQ, aqR, iw, BG, BH, BI, cL, BJ, aqS int32
	var ix, aqT, iy, aqU, BK, iz, aqV, aqW, aqX, iA, BL, BM, iB, BN, BO, BP int32
	var aqY, aqZ, iC, BQ, aq0, aq1, aq2, iD, BR, BS, BT, aq3, aq4, BU, aq5, aq6 int32
	var aX, aq7, BV, aq8, aq9, ara, arb, f0, arc, ard, are, arf, BW, arg, arh, ari int32
	var arj, iE, ark, arl, arm, iF, arn, aro, arp, arq, arr, ars, iG, bI, BX, BY int32
	var art, aru, arv, iH, BZ, B0, f1, iI, arw, arx, ary, arz, f2, iJ, B1, arA int32
	var arB, arC, iK, B2, B3, iL, iM, arD, arE, arF, arG, iN, iO, arH, arI, arJ int32
	var arK, arL, arM, B4, bJ, B5, arN, B6, B7, iP, B8, B9, arO, iQ, iR, arP int32
	var Ca, arQ, arR, aY, arS, iS, arT, arU, arV, f3, Cb, Cc, Cd, arW, arX, arY int32
	var arZ, iT, ar0, Ce, ar1, ar2, ar3, ar4, iU, Cf, Cg, Ch, Ci, iV, Cj, Ck int32
	var Cl, iW, Cm, Cn, ar5, ar6, iX, iY, Co, Cp, iZ, i0, Cq, Cr, f4, Cs int32
	var ar7, Ct, i1, N, i2, Cu, Cv, Cw, i3, i4, Cx, ar8, ar9, i5, cM, f5 int32
	var i6, asa, asb, asc, f6, Cy, Cz, CA, asd, ase, asf, asg, i7, ash, CB, asi int32
	var asj, ask, asl, i8, CC, CD, i9, CE, CF, ja, CG, CH, CI, CJ, CK, asm int32
	var asn, bK, CL, CM, CN, CO, CP, aZ, CQ, CR, f7, f8, CS, CT, aso, Q int32
	var jb, asp, CU, asq, asr, jc, ass, jd, ast, asu, asv, f9, CV, CW, CX, asw int32
	var asx, asy, asz, je, asA, CY, CZ, asB, asC, asD, asE, jf, C0, C1, jg, C2 int32
	var C3, C4, C5, jh, C6, C7, ga, asF, asG, gb, aa, ji, C8, C9, Da, Db int32
	var Dc, jj, asH, R, Dd, De, asI, Df, asJ, jk, asK, jl, Dg, asL, asM, asN int32
	var gc, Dh, Di, Dj, cN, asO, asP, asQ, asR, jm, q, asS, jn, asT, asU, asV int32
	var Dk, Dl, asW, asX, Dm, jo, Dn, Do, Dp, asY, asZ, as0, as1, jp, as2, Dq int32
	var as3, as4, as5, as6, jq, Dr, Ds, jr, Dt, Du, Dv, Dw, js, Dx, Dy, jt int32
	var ju, as7, as8, as9, ata, Dz, jv, atb, atc, atd, ate, DA, jw, atf, atg, ath int32
	var ati, DB, jx, atj, atk, atl, atm, DC, jy, atn, ato, atp, atq, DD, jz, atr int32
	var ats, att, atu, DE, jA, atv, atw, atx, aty, DF, jB, atz, atA, atB, atC, DG int32
	var jC, atD, atE, atF, atG, DH, jD, atH, atI, atJ, atK, DI, jE, atL, atM, atN int32
	var atO, DJ, jF, atP, atQ, atR, atS, DK, jG, atT, atU, atV, atW, DL, jH, atX int32
	var atY, atZ, at0, DM, jI, at1, at2, at3, at4, DN, jJ, at5, at6, at7, at8, DO int32
	var jK, at9, aua, aub, auc, DP, jL, aud, aue, auf, aug, DQ, jM, auh, aui, auj int32
	var auk, DR, jN, aul, aum, aun, auo, DS, jO, aup, auq, aur, aus, DT, jP, aut int32
	var auu, auv, auw, DU, jQ, aux, auy, auz, auA, DV, jR, auB, auC, auD, auE, DW int32
	var jS, auF, auG, auH, auI, DX, jT, auJ, auK, auL, auM, DY, jU, auN, auO, auP int32
	var auQ, DZ, jV, auR, auS, auT, auU, D0, jW, auV, auW, auX, auY, D1, jX, auZ int32
	var au0, au1, au2, D2, jY, au3, au4, au5, au6, D3, jZ, au7, au8, au9, ava, D4 int32
	var j0, avb, avc, avd, ave, D5, j1, avf, avg, avh, avi, D6, j2, avj, avk, avl int32
	var avm, D7, j3, avn, avo, avp, avq, D8, j4, avr, avs, avt, avu, D9, j5, avv int32
	var avw, avx, avy, Ea, j6, avz, avA, avB, avC, Eb, j7, avD, avE, avF, avG, Ec int32
	var j8, avH, avI, avJ, avK, Ed, j9, avL, avM, avN, avO, Ee, ka, avP, avQ, avR int32
	var avS, Ef, kb, avT, avU, avV, avW, Eg, kc, avX, avY, avZ, av0, Eh, kd, av1 int32
	var av2, av3, av4, Ei, ke, av5, av6, av7, av8, Ej, kf, av9, awa, awb, awc, Ek int32
	var kg, awd, awe, awf, awg, El, kh, awh, awi, awj, awk, Em, ki, awl, awm, awn int32
	var awo, En, kj, awp, awq, awr, aws, Eo, kk, awt, awu, awv, aww, Ep, kl, awx int32
	var awy, awz, awA, gd, km, awB, awC, awD, awE, awF, awG, Eq, Er, kn, awH, awI int32
	var a0, awJ, awK, Es, awL, awM, ko, F, awN, awO, Et, kp, Eu, Ev, Ew, Ex int32
	var kq, Ey, Ez, kr, EA, EB, EC, ED, awP, awQ, awR, awS, ks, kt, EE, EF int32
	var ku, kv, awT, awU, awV, awW, EG, kw, awX, awY, awZ, aw0, EH, kx, aw1, aw2 int32
	var aw3, aw4, EI, ky, aw5, aw6, aw7, aw8, EJ, kz, aw9, axa, axb, axc, EK, kA int32
	var axd, axe, axf, axg, EL, kB, axh, axi, axj, axk, EM, kC, axl, axm, axn, axo int32
	var EN, kD, axp, axq, axr, axs, EO, kE, axt, axu, axv, axw, EP, kF, axx, axy int32
	var axz, axA, EQ, kG, axB, axC, axD, axE, ER, kH, axF, axG, axH, axI, ES, kI int32
	var axJ, axK, axL, axM, ET, kJ, axN, axO, axP, axQ, EU, axR, axS, cO, axT, EV int32
	var axU, EW, axV, axW, a1, kK, EX, EY, EZ, kL, axX, axY, axZ, kM, E0, E1 int32
	var E2, E3, w, ge, E4, E5, kN, kO, ax0, ax1, ax2, ax3, E6, kP, ax4, E7 int32
	var ax5, cP, kQ, ax6, ax7, E8, E9, Fa, ax8, ax9, Fb, Fc, kR, aya, ayb, Fd int32
	var Fe, Ff, ayc, ayd, Fg, kS, cQ, aye, ayf, ayg, ayh, ai, Fh, ayi, kT, ayj int32
	var ayk, ayl, Fi, aym, ayn, Fj, Fk, Fl, Fm, Fn, cR, ayo, ayp, ayq, ayr, aj int32
	var ays, kU, ayt, ayu, ayv, Fo, ayw, ayx, Fp, Fq, Fr, Fs, cS, ayy, ayz, ayA int32
	var ayB, ak, ayC, kV, ayD, ayE, ayF, Ft, ayG, ayH, Fu, Fv, Fw, Fx, cT, ayI int32
	var ayJ, ayK, ayL, ab, ayM, ayN, kW, Fy, kX, ayO, ayP, ayQ, Fz, ayR, ayS, FA int32
	var FB, FC, FD, cU, ayT, ayU, ayV, ayW, al, ayX, kY, ayY, ayZ, ay0, FE, ay1 int32
	var ay2, FF, FG, FH, FI, cV, ay3, ay4, ay5, ay6, am, ay7, kZ, ay8, ay9, aza int32
	var FJ, azb, azc, FK, FL, FM, FN, azd, aze, azf, azg, a2, k0, azh, FO, azi int32
	var azj, azk, FP, FQ, FR, k1, FS, FT, k2, k3, azl, FU, azm, FV, cW, azn int32
	var azo, azp, azq, ac, k4, azr, azs, k5, FW, k6, azt, azu, azv, FX, azw, azx int32
	var FY, FZ, F0, F1, F2, cX, azy, azz, azA, azB, an, azC, k7, azD, azE, azF int32
	var F3, azG, azH, F4, F5, F6, F7, cY, azI, azJ, azK, azL, ao, azM, k8, azN int32
	var azO, azP, F8, azQ, azR, F9, Ga, Gb, Gc, cZ, azS, azT, azU, azV, ap, azW int32
	var k9, azX, azY, azZ, Gd, az0, az1, Ge, Gf, Gg, Gh, c0, az2, az3, az4, az5 int32
	var aq, az6, la, az7, az8, az9, Gi, aAa, aAb, Gj, Gk, Gl, Gm, c1, aAc, aAd int32
	var aAe, aAf, ar, aAg, lb, aAh, aAi, aAj, Gn, aAk, aAl, Go, Gp, Gq, Gr, aAm int32
	var aAn, aAo, aAp, a3, lc, aAq, Gs, aAr, aAs, aAt, Gt, Gu, ld, Gv, Gw, Gx int32
	var c2, aAu, aAv, aAw, aAx, le, aAy, Gy, aAz, aAA, aAB, aAC, lf, Gz, GA, GB int32
	var c3, aAD, aAE, aAF, aAG, lg, aAH, GC, aAI, aAJ, aAK, aAL, lh, GD, GE, GF int32
	var c4, aAM, aAN, aAO, aAP, li, aAQ, GG, aAR, aAS, aAT, aAU, lj, GH, GI, GJ int32
	var c5, aAV, aAW, aAX, aAY, lk, aAZ, GK, aA0, aA1, aA2, aA3, ll, GL, GM, GN int32
	var c6, aA4, aA5, aA6, aA7, lm, aA8, GO, aA9, aBa, aBb, aBc, ln, GP, GQ, GR int32
	var aBd, aBe, lo, GS, aBf, aBg, aBh, lp, GT, GU, lq, lr, aBi, GV, aBj, GW int32
	var S, ls, aBk, aBl, aBm, aBn, aBo, aBp, aBq, aBr, c7, aBs, aBt, aBu, aBv, lt int32
	var aBw, aBx, GX, lu, GY, aBy, GZ, c8, lv, aBz, aBA, aBB, G2, G4, aBC, aBD int32
	var Ha, Hb, lw, Hc, Hd, He, c9, aBE, aBF, aBG, aBH, lx, aBI, ly, aBJ, aBK int32
	var aBL, Hf, Hg, aBM, aBN, Hh, Hi, lz, Hj, Hk, Hl, da, aBO, aBP, aBQ, aBR int32
	var lA, aBS, lB, aBT, aBU, aBV, Hm, Hn, aBW, aBX, Ho, Hp, lC, Hq, Hr, Hs int32
	var db, aBY, aBZ, aB0, aB1, lD, aB2, lE, aB3, aB4, aB5, Ht, Hu, aB6, aB7, Hv int32
	var Hw, lF, Hx, Hy, Hz, dc, aB8, aB9, aCa, aCb, lG, aCc, lH, aCd, aCe, aCf int32
	var HA, HB, aCg, aCh, HC, HD, lI, HE, HF, HG, dd, aCi, aCj, aCk, aCl, lJ int32
	var aCm, lK, aCn, aCo, aCp, HH, HI, aCq, aCr, HJ, HK, lL, HL, HM, HN, de int32
	var aCs, aCt, aCu, aCv, lM, aCw, aCx, aCy, lN, HO, lO, aCz, aCA, aCB, HP, HQ int32
	var aCC, aCD, HR, HS, lP, HT, HU, HV, df, aCE, aCF, aCG, aCH, lQ, aCI, lR int32
	var aCJ, aCK, aCL, HW, HX, aCM, aCN, HY, HZ, lS, H0, H1, H2, dg, aCO, aCP int32
	var aCQ, aCR, lT, aCS, lU, aCT, aCU, aCV, H3, H4, aCW, aCX, H5, H6, lV, H7 int32
	var H8, H9, lW, l, aCY, aCZ, aC0, aC1, dh, aC2, aC3, aC4, aC5, T, aC6, aC7 int32
	var lX, Ia, lY, Ib, lZ, Ic, Id, l1, aC8, aC9, aDa, Ie, aDb, aDc, If, Ig int32
	var Ih, Ii, a4, l2, aDd, aDe, aDf, Ij, aDg, aDh, Ik, Il, Im, In, di, aDi int32
	var aDj, aDk, aDl, as, aDm, l3, aDn, aDo, aDp, Io, aDq, aDr, Ip, Iq, Ir, aDs int32
	var aDt, aDu, Is, aDv, aDw, It, a5, aDx, aDy, aDz, l4, aDA, aDB, l5, Iu, Iv int32
	var aDC, aDD, aDE, l6, Iw, Ix, Iy, Iz, dj, aDF, aDG, aDH, aDI, at, l7, aDJ int32
	var l8, aDK, aDL, aDM, IA, aDN, aDO, IB, IC, ID, IE, aDP, aDQ, aDR, IF, aDS int32
	var aDT, IG, a6, aDU, aDV, aDW, l9, aDX, aDY, ma, IH, II, aDZ, aD0, mb, IJ int32
	var IK, IL, IM, dk, aD1, aD2, aD3, aD4, au, mc, aD5, md, aD6, aD7, aD8, IN int32
	var aD9, aEa, IO, IP, IQ, IR, aEb, aEc, aEd, IS, aEe, aEf, IT, a7, aEg, aEh int32
	var aEi, me, aEj, aEk, mf, IU, IV, aEl, aEm, mg, IW, IX, IY, IZ, dl, aEn int32
	var aEo, aEp, aEq, av, mh, aEr, mi, aEs, aEt, aEu, I0, aEv, aEw, I1, I2, I3 int32
	var I4, aEx, aEy, aEz, I5, aEA, aEB, I6, a8, aEC, aED, aEE, mj, aEF, aEG, mk int32
	var I7, I8, aEH, aEI, ml, I9, Ja, Jb, Jc, dm, aEJ, aEK, aEL, aEM, aw, mm int32
	var aEN, mn, aEO, aEP, aEQ, Jd, aER, aES, Je, Jf, Jg, Jh, Ji, dn, aET, aEU int32
	var aEV, aEW, ax, aEX, mo, aEY, aEZ, aE0, Jj, aE1, aE2, Jk, Jl, Jm, aE3, aE4 int32
	var aE5, Jn, aE6, aE7, Jo, a9, aE8, aE9, aFa, mp, aFb, aFc, mq, Jp, Jq, aFd int32
	var aFe, mr, Jr, Js, Jt, Ju, do, aFf, aFg, aFh, aFi, ay, ms, aFj, mt, aFk int32
	var aFl, aFm, Jv, aFn, aFo, Jw, Jx, Jy, Jz, JA, dp, aFp, aFq, aFr, aFs, az int32
	var aFt, mu, aFu, aFv, aFw, JB, aFx, aFy, JC, JD, JE, aFz, aFA, aFB, JF, aFC int32
	var aFD, JG, ba, aFE, aFF, aFG, mv, aFH, aFI, mw, JH, JI, aFJ, aFK, mx, JJ int32
	var JK, JL, JM, aFL, aFM, U, aFN, aFO, aFP, aFQ, JN, JO, JP, JQ, dq, aFR int32
	var aFS, aFT, aFU, aA, aFV, my, aFW, aFX, aFY, JR, aFZ, aF0, JS, JT, JU, aF1 int32
	var aF2, aF3, JV, aF4, aF5, JW, bb, aF6, aF7, aF8, JX, aF9, aGa, JY, aGb, aGc int32
	var mz, aGd, aGe, mA, JZ, J0, mB, J1, J2, J3, J4, dr, aGf, aGg, aGh, aGi int32
	var aB, mC, aGj, mD, aGk, aGl, aGm, J5, aGn, aGo, J6, mE, J7, J8, aGp, aGq int32
	var aGr, J9, aGs, aGt, Ka, bL, aGu, aGv, aGw, mF, aGx, aGy, mG, Kb, Kc, aGz int32
	var aGA, mH, Kd, Ke, Kf, Kg, ds, aGB, aGC, aGD, aGE, aC, mI, aGF, mJ, aGG int32
	var aGH, aGI, Kh, aGJ, aGK, Ki, mK, Kj, Kk, aGL, aGM, aGN, Kl, aGO, aGP, Km int32
	var bM, aGQ, aGR, aGS, mL, aGT, aGU, mM, Kn, Ko, aGV, aGW, mN, Kp, Kq, Kr int32
	var Ks, dt, aGX, aGY, aGZ, aG0, aD, mO, aG1, mP, aG2, aG3, aG4, Kt, aG5, aG6 int32
	var Ku, mQ, Kv, Kw, aG7, aG8, aG9, Kx, aHa, aHb, Ky, bN, aHc, aHd, aHe, mR int32
	var aHf, aHg, mS, Kz, KA, aHh, aHi, mT, KB, KC, KD, KE, mU, aHj, aHk, KF int32
	var KG, KH, aHl, aHm, KI, mV, du, aHn, aHo, aHp, aHq, aE, KJ, aHr, mW, aHs int32
	var aHt, aHu, KK, aHv, aHw, KL, KM, KN, KO, KP, dv, aHx, aHy, aHz, aHA, aF int32
	var aHB, mX, aHC, aHD, aHE, KQ, aHF, aHG, KR, mY, KS, KT, aHH, aHI, aHJ, KU int32
	var aHK, aHL, KV, bO, aHM, aHN, aHO, mZ, aHP, aHQ, m0, KW, KX, aHR, aHS, m1 int32
	var KY, KZ, K0, K1, dw, aHT, aHU, aHV, aHW, aG, m2, aHX, m3, aHY, aHZ, aH0 int32
	var K2, aH1, aH2, K3, K4, K5, K6, K7, dx, aH3, aH4, aH5, aH6, aH, aH7, m4 int32
	var aH8, aH9, aIa, K8, aIb, aIc, K9, m5, La, Lb, aId, aIe, aIf, Lc, aIg, aIh int32
	var Ld, bP, aIi, aIj, aIk, m6, aIl, aIm, m7, Le, Lf, aIn, aIo, m8, Lg, Lh int32
	var Li, Lj, dy, aIp, aIq, aIr, aIs, aI, m9, aIt, na, aIu, aIv, aIw, Lk, aIx int32
	var aIy, Ll, nb, Lm, Ln, aIz, aIA, aIB, Lo, aIC, aID, Lp, bQ, aIE, aIF, aIG int32
	var nc, aIH, aII, nd, Lq, Lr, aIJ, aIK, ne, Ls, Lt, Lu, Lv, dz, aIL, aIM int32
	var aIN, aIO, ad, nf, aIP, aIQ, ng, Lw, nh, aIR, aIS, aIT, Lx, aIU, aIV, Ly int32
	var Lz, LA, LB, LC, dA, aIW, aIX, aIY, aIZ, aJ, aI0, ni, aI1, aI2, aI3, LD int32
	var aI4, aI5, LE, LF, LG, LH, dB, aI6, aI7, aI8, aI9, aK, aJa, nj, aJb, aJc int32
	var aJd, LI, aJe, aJf, LJ, nk, LK, LL, aJg, aJh, aJi, LM, aJj, aJk, LN, bc int32
	var aJl, aJm, aJn, LO, aJo, aJp, LP, aJq, aJr, nl, LQ, aL, aJs, aJt, nm, LR int32
	var LS, nn, LT, LU, LV, LW, aJu, aJv, aJw, LX, aJx, aJy, LY, bd, aJz, aJA int32
	var aJB, no, aJC, aJD, np, LZ, L0, aJE, aJF, nq, L3, L4, L6, Ma, Mb, aJG int32
	var aJH, aJI, aJJ, be, aJK, Mc, aJL, aJM, aJN, Md, Me, nr, Mf, Mg, dC, ns int32
	var aJO, Mh, aJP, Mi, O, Mj, aJQ, aJR, aJS, aJT, Mk, aJU, aJV, aJW, Ml, aJX int32
	var aJY, aJZ, aJ0, aJ1, aJ2, aJ3, dD, aJ4, aJ5, aJ6, aJ7, nt, aJ8, aJ9, dE, nu int32
	var aKa, aKb, aKc, Mm, Mn, aKd, aKe, Mo, Mp, nv, Mq, Mr, Ms, dF, aKf, aKg int32
	var aKh, aKi, nw, aKj, nx, aKk, aKl, aKm, Mt, Mu, aKn, aKo, Mv, Mw, ny, Mx int32
	var My, Mz, dG, aKp, aKq, aKr, aKs, nz, aKt, nA, aKu, aKv, aKw, MA, MB, aKx int32
	var aKy, MC, MD, nB, ME, MF, MG, dH, aKz, aKA, aKB, aKC, nC, aKD, nD, aKE int32
	var aKF, aKG, MH, MI, aKH, aKI, MJ, MK, nE, ML, MM, MN, gf, nF, aKJ, aKK int32
	var aKL, MO, aKM, aKN, MP, MQ, nG, MR, MS, MT, dI, aKO, aKP, aKQ, aKR, nH int32
	var aKS, nI, aKT, aKU, aKV, MU, MV, aKW, aKX, MW, MX, gg, nJ, MY, MZ, M0 int32
	var aKY, aKZ, aK0, M1, aK1, aK2, M2, aK3, aK4, aK5, M3, aK6, aK7, M4, bf, aK8 int32
	var aK9, nK, M5, M6, nL, M7, nM, M8, M9, Na, aLa, aLb, aLc, Nb, Nc, nN int32
	var Nd, Ne, Nf, nO, Ng, Nh, dJ, aLd, aLe, aLf, aLg, nP, aLh, nQ, aLi, aLj int32
	var aLk, Ni, Nj, aLl, aLm, Nk, Nl, dK, nR, Nm, Nn, No, aLn, aLo, aLp, Np int32
	var aLq, aLr, Nq, aLs, aLt, aLu, Nr, aLv, aLw, Ns, nS, aLx, aLy, bR, Nt, Nu int32
	var Nv, Nw, gh, aLz, aLA, aLB, aLC, nT, Nx, Ny, nU, Nz, NA, nV, NB, NC int32
	var ND, dL, aLD, aLE, aLF, aLG, nW, aLH, nX, aLI, aLJ, aLK, NE, NF, aLL, aLM int32
	var NG, NH, dM, nY, NI, NJ, NK, aLN, aLO, aLP, NL, aLQ, aLR, NM, aLS, aLT int32
	var aLU, NN, aLV, aLW, NO, aLX, aLY, nZ, n0, n1, bS, n2, NP, NQ, NR, aLZ int32
	var aL0, aL1, n3, NS, NT, NU, NV, n4, NW, NX, NY, dN, aL2, aL3, aL4, aL5 int32
	var n5, aL6, n6, aL7, aL8, aL9, NZ, N0, aMa, aMb, N1, N2, gi, n7, N3, N4 int32
	var N5, aMc, aMd, aMe, N6, aMf, aMg, N7, aMh, aMi, aMj, N8, aMk, aMl, N9, bg int32
	var aMm, aMn, n8, Oa, Ob, n9, Oc, oa, Od, Oe, Of, aMo, aMp, aMq, Og, Oh int32
	var ob, Oi, Oj, Ok, oc, Ol, Om, dO, aMr, aMs, aMt, aMu, od, aMv, oe, aMw int32
	var aMx, aMy, On, Oo, aMz, aMA, Op, Oq, dP, of, Or, Os, Ot, aMB, aMC, aMD int32
	var Ou, aME, aMF, Ov, aMG, aMH, aMI, Ow, aMJ, aMK, Ox, og, aML, aMM, bT, Oy int32
	var Oz, OA, OB, gj, aMN, aMO, aMP, aMQ, oh, OC, OD, oi, OE, OF, oj, OG int32
	var OH, OI, dQ, aMR, aMS, aMT, aMU, ok, aMV, ol, aMW, aMX, aMY, OJ, OK, aMZ int32
	var aM0, OL, OM, dR, om, ON, OO, OP, aM1, aM2, aM3, OQ, aM4, aM5, OR, aM6 int32
	var aM7, aM8, OS, aM9, aNa, OT, aNb, aNc, on, oo, op, bU, oq, OU, OV, OW int32
	var aNd, aNe, aNf, or, OX, OY, OZ, O0, os, O1, O2, O3, dS, aNg, aNh, aNi int32
	var aNj, ot, aNk, ou, aNl, aNm, aNn, O4, O5, aNo, aNp, O6, O7, gk, ov, O8 int32
	var O9, Pa, aNq, aNr, aNs, Pb, aNt, aNu, Pc, aNv, aNw, aNx, Pd, aNy, aNz, Pe int32
	var bh, aNA, aNB, ow, Pf, Pg, ox, Ph, oy, Pi, Pj, Pk, aNC, aND, aNE, Pl int32
	var Pm, oz, Pn, Po, Pp, oA, Pq, Pr, dT, aNF, aNG, aNH, aNI, oB, aNJ, oC int32
	var aNK, aNL, aNM, Ps, Pt, aNN, aNO, Pu, Pv, dU, oD, Pw, Px, Py, aNP, aNQ int32
	var aNR, Pz, aNS, aNT, PA, aNU, aNV, aNW, PB, aNX, aNY, PC, oE, aNZ, aN0, bV int32
	var PD, PE, PF, PG, gl, aN1, aN2, aN3, aN4, oF, PH, PI, oG, PJ, PK, oH int32
	var PL, PM, PN, dV, aN5, aN6, aN7, aN8, oI, aN9, oJ, aOa, aOb, aOc, PO, PP int32
	var aOd, aOe, PQ, PR, dW, oK, PS, PT, PU, aOf, aOg, aOh, PV, aOi, aOj, PW int32
	var aOk, aOl, aOm, PX, aOn, aOo, PY, aOp, aOq, oL, oM, oN, bW, oO, PZ, P0 int32
	var P1, aOr, aOs, aOt, oP, P2, P3, P4, P5, oQ, P6, P7, P8, dX, aOu, aOv int32
	var aOw, aOx, oR, aOy, oS, aOz, aOA, aOB, P9, Qa, aOC, aOD, Qb, Qc, gm, oT int32
	var Qd, Qe, Qf, aOE, aOF, aOG, Qg, aOH, aOI, Qh, aOJ, aOK, aOL, Qi, aOM, aON int32
	var Qj, bi, aOO, aOP, oU, Qk, Ql, oV, Qm, oW, Qn, Qo, Qp, aOQ, aOR, aOS int32
	var Qq, Qr, oX, Qs, Qt, Qu, oY, Qv, Qw, dY, aOT, aOU, aOV, aOW, oZ, aOX int32
	var o0, aOY, aOZ, aO0, Qx, Qy, aO1, aO2, Qz, QA, dZ, QB, o1, QC, QD, QE int32
	var aO3, aO4, aO5, QF, aO6, aO7, QG, aO8, aO9, aPa, QH, aPb, aPc, QI, o2, o3 int32
	var aPd, aPe, bX, QJ, QK, QL, QM, gn, aPf, aPg, aPh, aPi, o4, QN, QO, o5 int32
	var QP, QQ, o6, QR, QS, QT, d0, aPj, aPk, aPl, aPm, o7, aPn, o8, aPo, aPp int32
	var aPq, QU, QV, aPr, aPs, QW, QX, gp, QY, o9, QZ, Q0, Q1, aPt, aPu, aPv int32
	var Q2, aPw, aPx, Q3, aPy, aPz, aPA, Q4, aPB, aPC, Q5, aPD, aPE, pa, Q6, bY int32
	var pb, pc, Q7, Q8, Q9, aPF, aPG, aPH, Ra, pd, Rb, Rc, Rd, Re, pe, Rf int32
	var Rg, Rh, d1, aPI, aPJ, aPK, aPL, pf, aPM, pg, aPN, aPO, aPP, Ri, Rj, aPQ int32
	var aPR, Rk, ph, pi, pj, Rl, Rm, Rn, aPS, aPT, aPU, Ro, aPV, aPW, Rp, aPX int32
	var aPY, aPZ, Rq, aP0, aP1, Rr, bj, aP2, aP3, pk, pl, Rs, pm, Rt, Ru, Rv int32
	var aP4, aP5, aP6, Rw, Rx, pn, Ry, Rz, RA, po, RB, RC, d2, aP7, aP8, aP9 int32
	var aQa, pp, aQb, pq, aQc, aQd, aQe, RD, RE, aQf, aQg, RF, d3, pr, ps, RG int32
	var RH, RI, aQh, aQi, aQj, RJ, aQk, aQl, RK, aQm, aQn, aQo, RL, aQp, aQq, RM int32
	var pt, pu, aQr, aQs, bZ, RN, RO, RP, RQ, gq, aQt, aQu, aQv, aQw, pv, RR int32
	var RS, pw, RT, RU, px, RV, RW, RX, d4, aQx, aQy, aQz, aQA, py, aQB, pz int32
	var aQC, aQD, aQE, RY, RZ, aQF, aQG, R0, gr, pA, pB, R1, R2, R3, aQH, aQI int32
	var aQJ, R4, aQK, aQL, R5, aQM, aQN, aQO, R6, aQP, aQQ, R7, aQR, aQS, pC, R8 int32
	var b0, pD, pE, R9, Sa, Sb, aQT, aQU, aQV, Sc, pF, Sd, Se, Sf, Sg, pG int32
	var Sh, Si, Sj, d5, aQW, aQX, aQY, aQZ, pH, aQ0, pI, aQ1, aQ2, aQ3, Sk, Sl int32
	var aQ4, aQ5, Sm, pJ, pK, pL, Sn, So, Sp, aQ6, aQ7, aQ8, Sq, aQ9, aRa, Sr int32
	var aRb, aRc, aRd, Ss, aRe, aRf, St, bk, aRg, aRh, pM, pN, Su, pO, Sv, Sw int32
	var Sx, aRi, aRj, aRk, Sy, Sz, pP, SA, SB, SC, pQ, SD, SE, d6, aRl, aRm int32
	var aRn, aRo, pR, aRp, pS, aRq, aRr, aRs, SF, SG, aRt, aRu, SH, pT, pU, SI int32
	var SJ, SK, d7, aRv, aRw, aRx, aRy, pV, aRz, pW, aRA, aRB, aRC, SL, SM, aRD int32
	var aRE, SN, d8, pX, pY, SO, SP, SQ, aRF, aRG, aRH, SR, aRI, aRJ, SS, aRK int32
	var aRL, aRM, ST, aRN, aRO, SU, pZ, p0, aRP, aRQ, b1, SV, SW, SX, SY, gs int32
	var aRR, aRS, aRT, aRU, p1, SZ, S0, p2, S1, S2, p3, S3, S4, S5, d9, aRV int32
	var aRW, aRX, aRY, p4, aRZ, p5, aR0, aR1, aR2, S6, S7, aR3, aR4, S8, gt, p6 int32
	var p7, S9, Ta, Tb, aR5, aR6, aR7, Tc, aR8, aR9, Td, aSa, aSb, aSc, Te, aSd int32
	var aSe, Tf, aSf, aSg, p8, Tg, b2, p9, qa, Th, Ti, Tj, aSh, aSi, aSj, Tk int32
	var qb, Tl, Tm, Tn, To, qc, Tp, Tq, Tr, ea, aSk, aSl, aSm, aSn, qd, aSo int32
	var qe, aSp, aSq, aSr, Ts, Tt, aSs, aSt, Tu, qf, qg, qh, Tv, Tw, Tx, aSu int32
	var aSv, aSw, Ty, aSx, aSy, Tz, aSz, aSA, aSB, TA, aSC, aSD, TB, bl, aSE, aSF int32
	var qi, qj, TC, qk, TD, TE, TF, aSG, aSH, aSI, TG, TH, ql, TI, TJ, TK int32
	var qm, TL, TM, eb, aSJ, aSK, aSL, aSM, qn, aSN, qo, aSO, aSP, aSQ, TN, TO int32
	var aSR, aSS, TP, ec, qp, qq, TQ, TR, TS, aST, aSU, aSV, TT, aSW, aSX, TU int32
	var aSY, aSZ, aS0, TV, aS1, aS2, TW, qr, qs, aS3, aS4, b3, TX, TY, TZ, T1 int32
	var gu, aS5, aS6, aS7, aS8, qt, T2, T3, qu, T4, T5, qv, T6, T7, T8, ed int32
	var aS9, aTa, aTb, aTc, qw, aTd, qx, aTe, aTf, aTg, T9, Ua, aTh, aTi, Ub, gv int32
	var qy, qz, Uc, Ud, Ue, aTj, aTk, aTl, Uf, aTm, aTn, Ug, aTo, aTp, aTq, Uh int32
	var aTr, aTs, Ui, aTt, aTu, qA, Uj, b4, qB, qC, Uk, Ul, Um, aTv, aTw, aTx int32
	var Un, qD, Uo, Up, Uq, Ur, qE, Us, Ut, Uu, ee, aTy, aTz, aTA, aTB, qF int32
	var aTC, qG, aTD, aTE, aTF, Uv, Uw, aTG, aTH, Ux, qH, qI, qJ, Uy, Uz, UA int32
	var aTI, aTJ, aTK, UB, aTL, aTM, UC, aTN, aTO, aTP, UD, aTQ, aTR, UE, bm, aTS int32
	var aTT, qK, qL, UF, qM, UG, UH, UI, aTU, aTV, aTW, UJ, UK, qN, UL, UM int32
	var UN, qO, UO, UP, ef, aTX, aTY, aTZ, aT0, qP, aT1, qQ, aT2, aT3, aT4, UQ int32
	var UR, aT5, aT6, US, eg, qR, qS, UT, UU, UV, aT7, aT8, aT9, UW, aUa, aUb int32
	var UX, aUc, aUd, aUe, UY, aUf, aUg, UZ, qT, qU, aUh, aUi, b5, U0, U1, U2 int32
	var U3, gw, aUj, aUk, aUl, aUm, qV, U4, U5, qW, U6, U7, qX, U8, U9, Va int32
	var eh, aUn, aUo, aUp, aUq, qY, aUr, qZ, aUs, aUt, aUu, Vb, Vc, aUv, aUw, Vd int32
	var gx, q0, q1, Ve, Vf, Vg, aUx, aUy, aUz, Vh, aUA, aUB, Vi, aUC, aUD, aUE int32
	var Vj, aUF, aUG, Vk, aUH, aUI, q2, Vl, b6, q3, q4, Vm, Vn, Vo, aUJ, aUK int32
	var aUL, Vp, q5, Vq, Vr, Vs, Vt, q6, Vu, Vv, Vw, ei, aUM, aUN, aUO, aUP int32
	var q7, aUQ, q8, aUR, aUS, aUT, Vx, Vy, aUU, aUV, Vz, q9, ra, rb, VA, VB int32
	var VC, aUW, aUX, aUY, VD, aUZ, aU0, VE, aU1, aU2, aU3, VF, aU4, aU5, VG, bn int32
	var aU6, aU7, rc, rd, VH, re, VI, VJ, VK, aU8, aU9, aVa, VL, VM, rf, VN int32
	var VO, VP, rg, VQ, VR, ej, aVb, aVc, aVd, aVe, rh, aVf, ri, aVg, aVh, aVi int32
	var VS, VT, aVj, aVk, VU, ek, rj, rk, VV, VW, VX, aVl, aVm, aVn, VY, aVo int32
	var aVp, VZ, aVq, aVr, aVs, V0, aVt, aVu, V1, rl, rm, aVv, aVw, b7, V2, V3 int32
	var V4, V5, gy, aVx, aVy, aVz, aVA, rn, V6, V7, ro, V8, V9, rp, Wa, Wb int32
	var Wc, el, aVB, aVC, aVD, aVE, rq, aVF, rr, aVG, aVH, aVI, Wd, We, aVJ, aVK int32
	var Wf, gz, rs, rt, Wg, Wh, Wi, aVL, aVM, aVN, Wj, aVO, aVP, Wk, aVQ, aVR int32
	var aVS, Wl, aVT, aVU, Wm, aVV, aVW, ru, Wn, b8, rv, rw, Wo, Wp, Wq, aVX int32
	var aVY, aVZ, Wr, rx, Ws, Wt, Wu, Wv, ry, Ww, Wx, Wy, em, aV0, aV1, aV2 int32
	var aV3, rz, aV4, rA, aV5, aV6, aV7, Wz, WA, aV8, aV9, WB, rB, rC, rD, WC int32
	var WD, WE, aWa, aWb, aWc, WF, aWd, aWe, WG, aWf, aWg, aWh, WH, aWi, aWj, WI int32
	var bo, aWk, aWl, rE, rF, WJ, rG, WK, WL, WM, aWm, aWn, aWo, WN, WO, rH int32
	var WP, WQ, WR, rI, WS, WT, en, aWp, aWq, aWr, aWs, rJ, aWt, rK, aWu, aWv int32
	var aWw, WU, WV, aWx, aWy, WW, eo, rL, rM, WX, WY, WZ, aWz, aWA, aWB, W0 int32
	var aWC, aWD, W1, aWE, aWF, aWG, W2, aWH, aWI, W3, rN, rO, aWJ, aWK, b9, W4 int32
	var W5, W6, W7, gA, aWL, aWM, aWN, aWO, rP, W8, W9, rQ, Xa, Xb, rR, Xc int32
	var Xd, Xe, ep, aWP, aWQ, aWR, aWS, rS, aWT, rT, aWU, aWV, aWW, Xf, Xg, aWX int32
	var aWY, Xh, gB, rU, rV, Xi, Xj, Xk, aWZ, aW0, aW1, Xl, aW2, aW3, Xm, aW4 int32
	var aW5, aW6, Xn, aW7, aW8, Xo, aW9, aXa, rW, Xp, ca, rX, rY, Xq, Xr, Xs int32
	var aXb, aXc, aXd, Xt, rZ, Xu, Xv, Xw, Xx, r0, Xy, Xz, XA, eq, aXe, aXf int32
	var aXg, aXh, r1, aXi, r2, aXj, aXk, aXl, XB, XC, aXm, aXn, XD, r3, r4, r5 int32
	var XE, XF, XG, aXo, aXp, aXq, XH, aXr, aXs, XI, aXt, aXu, aXv, XJ, aXw, aXx int32
	var XK, bp, aXy, aXz, r6, r7, XL, r8, XM, XN, XO, aXA, aXB, aXC, XP, XQ int32
	var r9, XR, XS, XT, sa, XU, XV, er, aXD, aXE, aXF, aXG, sb, aXH, sc, aXI int32
	var aXJ, aXK, XW, XX, aXL, aXM, XY, es, sd, se, XZ, X0, X1, aXN, aXO, aXP int32
	var X2, aXQ, aXR, X3, aXS, aXT, aXU, X4, aXV, aXW, X5, sf, sg, aXX, aXY, cb int32
	var X6, X7, X8, X9, gC, aXZ, aX0, aX1, aX2, sh, Ya, Yb, si, Yc, Yd, sj int32
	var Ye, Yf, Yg, et, aX3, aX4, aX5, aX6, sk, aX7, sl, aX8, aX9, aYa, Yh, Yi int32
	var aYb, aYc, Yj, gD, sm, sn, Yk, Yl, Ym, aYd, aYe, aYf, Yn, aYg, aYh, Yo int32
	var aYi, aYj, aYk, Yp, aYl, aYm, Yq, aYn, aYo, so, Yr, cc, sp, sq, Ys, Yt int32
	var Yu, aYp, aYq, aYr, Yv, sr, Yw, Yx, Yy, Yz, ss, YA, YB, YC, eu, aYs int32
	var aYt, aYu, aYv, st, aYw, su, aYx, aYy, aYz, YD, YE, aYA, aYB, YF, sv, sw int32
	var sx, YG, YH, YI, aYC, aYD, aYE, YJ, aYF, aYG, YK, aYH, aYI, aYJ, YL, aYK int32
	var aYL, YM, bq, aYM, aYN, sy, sz, YN, sA, YO, YP, YQ, aYO, aYP, aYQ, YR int32
	var YS, sB, YT, YU, YV, sC, YW, YX, ev, aYR, aYS, aYT, aYU, sD, aYV, sE int32
	var aYW, aYX, aYY, YY, YZ, aYZ, aY0, Y0, ew, sF, sG, Y1, Y2, Y3, aY1, aY2 int32
	var aY3, Y4, aY4, aY5, Y5, aY6, aY7, aY8, Y6, aY9, aZa, Y7, sH, sI, aZb, aZc int32
	var cd, Y8, Y9, Za, Zb, gE, aZd, aZe, aZf, aZg, sJ, Zc, Zd, sK, Ze, Zf int32
	var sL, Zg, Zh, Zi, ex, aZh, aZi, aZj, aZk, sM, aZl, sN, aZm, aZn, aZo, Zj int32
	var Zk, aZp, aZq, Zl, gF, sO, sP, Zm, Zn, Zo, aZr, aZs, aZt, Zp, aZu, aZv int32
	var Zq, aZw, aZx, aZy, Zr, aZz, aZA, Zs, aZB, aZC, sQ, Zt, ce, sR, sS, Zu int32
	var Zv, Zw, aZD, aZE, aZF, Zx, sT, Zy, Zz, ZA, ZB, sU, ZC, ZD, ZE, ey int32
	var aZG, aZH, aZI, aZJ, sV, aZK, sW, aZL, aZM, aZN, ZF, ZG, aZO, aZP, ZH, sX int32
	var sY, sZ, ZI, ZJ, ZK, aZQ, aZR, aZS, ZL, aZT, aZU, ZM, aZV, aZW, aZX, ZN int32
	var aZY, aZZ, ZO, br, aZ0, aZ1, s0, s1, ZP, s2, ZQ, ZR, ZS, aZ2, aZ3, aZ4 int32
	var ZT, ZU, s3, ZV, ZW, ZX, s4, ZY, ZZ, ez, aZ5, aZ6, aZ7, aZ8, s5, aZ9 int32
	var s6, a0a, a0b, a0c, Z0, Z1, a0d, a0e, Z2, eA, s7, s8, Z3, Z4, Z5, a0f int32
	var a0g, a0h, Z6, a0i, a0j, Z7, a0k, a0l, a0m, Z8, a0n, a0o, Z9, s9, ta, a0p int32
	var a0q, cf, aaa, aab, aac, aad, gG, a0r, a0s, a0t, a0u, tb, aae, aaf, tc, aag int32
	var aah, td, aai, aaj, aak, eB, a0v, a0w, a0x, a0y, te, a0z, tf, a0A, a0B, a0C int32
	var aal, aam, a0D, a0E, aan, gH, tg, th, aao, aap, aaq, a0F, a0G, a0H, aar, a0I int32
	var a0J, aas, a0K, a0L, a0M, aat, a0N, a0O, aau, a0P, a0Q, ti, aav, cg, tj, tk int32
	var aaw, aax, aay, a0R, a0S, a0T, aaz, tl, aaA, aaB, aaC, aaD, tm, aaE, aaF, aaG int32
	var eC, a0U, a0V, a0W, a0X, tn, a0Y, to, a0Z, a00, a01, aaH, aaI, a02, a03, aaJ int32
	var tp, tq, tr, aaK, aaL, aaM, a04, a05, a06, aaN, a07, a08, aaO, a09, a1a, a1b int32
	var aaP, a1c, a1d, aaQ, bs, a1e, a1f, ts, tt, aaR, tu, aaS, aaT, aaU, a1g, a1h int32
	var a1i, aaV, aaW, tv, aaX, aaY, aaZ, tw, aa0, aa1, eD, a1j, a1k, a1l, a1m, tx int32
	var a1n, ty, a1o, a1p, a1q, aa2, aa3, a1r, a1s, aa4, tz, tA, aa5, aa6, aa7, eE int32
	var a1t, a1u, a1v, a1w, tB, a1x, tC, a1y, a1z, a1A, aa8, aa9, a1B, a1C, aba, eF int32
	var tD, tE, abb, abc, abd, a1D, a1E, a1F, abe, a1G, a1H, abf, a1I, a1J, a1K, abg int32
	var a1L, a1M, abh, tF, tG, a1N, a1O, ch, abi, abj, abk, abl, gI, a1P, a1Q, a1R int32
	var a1S, tH, abm, abn, tI, abo, abp, tJ, abq, abr, abs, eG, a1T, a1U, a1V, a1W int32
	var tK, a1X, tL, a1Y, a1Z, a10, abt, abu, a11, a12, abv, gJ, tM, tN, abw, abx int32
	var aby, a13, a14, a15, abz, a16, a17, abA, a18, a19, a2a, abB, a2b, a2c, abC, a2d int32
	var a2e, tO, abD, ci, tP, tQ, abE, abF, abG, a2f, a2g, a2h, abH, tR, abI, abJ int32
	var abK, abL, tS, abM, abN, abO, eH, a2i, a2j, a2k, a2l, tT, a2m, tU, a2n, a2o int32
	var a2p, abP, abQ, a2q, a2r, abR, tV, tW, tX, abS, abT, abU, a2s, a2t, a2u, abV int32
	var a2v, a2w, abW, a2x, a2y, a2z, abX, a2A, a2B, abY, bt, a2C, a2D, tY, tZ, abZ int32
	var t0, ab0, ab1, ab2, a2E, a2F, a2G, ab3, ab4, t1, ab5, ab6, ab7, t2, ab8, ab9 int32
	var eI, a2H, a2I, a2J, a2K, t3, a2L, t4, a2M, a2N, a2O, aca, acb, a2P, a2Q, acc int32
	var eJ, t5, t6, acd, ace, acf, a2R, a2S, a2T, acg, a2U, a2V, ach, a2W, a2X, a2Y int32
	var aci, a2Z, a20, acj, t7, t8, a21, a22, cj, ack, acl, acm, acn, gK, a23, a24 int32
	var a25, a26, t9, aco, acp, ua, acq, acr, ub, acs, act, acu, eK, a27, a28, a29 int32
	var a3a, uc, a3b, ud, a3c, a3d, a3e, acv, acw, a3f, a3g, acx, gL, ue, uf, acy int32
	var acz, acA, a3h, a3i, a3j, acB, a3k, a3l, acC, a3m, a3n, a3o, acD, a3p, a3q, acE int32
	var a3r, a3s, ug, acF, ck, uh, ui, acG, acH, acI, a3t, a3u, a3v, acJ, uj, acK int32
	var acL, acM, acN, uk, acO, acP, acQ, eL, a3w, a3x, a3y, a3z, ul, a3A, um, a3B int32
	var a3C, a3D, acR, acS, a3E, a3F, acT, un, uo, up, acU, acV, acW, a3G, a3H, a3I int32
	var acX, a3J, a3K, acY, a3L, a3M, a3N, acZ, a3O, a3P, ac0, bu, a3Q, a3R, uq, ur int32
	var ac1, us, ac2, ac3, ac4, a3S, a3T, a3U, ac5, ac6, ut, ac7, ac8, ac9, uu, ada int32
	var adb, eM, a3V, a3W, a3X, a3Y, uv, a3Z, uw, a30, a31, a32, adc, add, a33, a34 int32
	var ade, eN, ux, uy, adf, adg, adh, a35, a36, a37, adi, a38, a39, adj, a4a, a4b int32
	var a4c, adk, a4d, a4e, adl, uz, uA, a4f, a4g, cl, adm, adn, ado, adp, gM, a4h int32
	var a4i, a4j, a4k, uB, adq, adr, uC, ads, adt, uD, adu, adv, adw, eO, a4l, a4m int32
	var a4n, a4o, uE, a4p, uF, a4q, a4r, a4s, adx, ady, a4t, a4u, adz, gN, uG, uH int32
	var adA, adB, adC, a4v, a4w, a4x, adD, a4y, a4z, adE, a4A, a4B, a4C, adF, a4D, a4E int32
	var adG, a4F, a4G, uI, adH, cm, uJ, uK, adI, adJ, adK, a4H, a4I, a4J, adL, uL int32
	var adM, adN, adO, adP, uM, adQ, adR, adS, eP, a4K, a4L, a4M, a4N, uN, a4O, uO int32
	var a4P, a4Q, a4R, adT, adU, a4S, a4T, adV, uP, uQ, uR, adW, adX, adY, a4U, a4V int32
	var a4W, adZ, a4X, a4Y, ad0, a4Z, a40, a41, ad1, a42, a43, ad2, bv, a44, a45, uS int32
	var uT, ad3, uU, ad4, ad5, ad6, a46, a47, a48, ad7, ad8, uV, ad9, aea, aeb, uW int32
	var aec, aed, eQ, a49, a5a, a5b, a5c, uX, a5d, uY, a5e, a5f, a5g, aee, aef, a5h int32
	var a5i, aeg, uZ, u0, aeh, aei, aej, eR, a5j, a5k, a5l, a5m, u1, a5n, u2, a5o int32
	var a5p, a5q, aek, ael, a5r, a5s, aem, u3, u4, aen, aeo, aep, eS, a5t, a5u, a5v int32
	var a5w, u5, a5x, u6, a5y, a5z, a5A, aeq, aer, a5B, a5C, aes, eT, u7, u8, aet int32
	var aeu, aev, a5D, a5E, a5F, aew, a5G, a5H, aex, a5I, a5J, a5K, aey, a5L, a5M, aez int32
	var u9, va, a5N, a5O, cn, aeA, aeB, aeC, aeD, gO, a5P, a5Q, a5R, a5S, vb, aeE int32
	var aeF, vc, aeG, aeH, vd, aeI, aeJ, aeK, eU, a5T, a5U, a5V, a5W, ve, a5X, vf int32
	var a5Y, a5Z, a50, aeL, aeM, a51, a52, aeN, gP, vg, vh, aeO, aeP, aeQ, a53, a54 int32
	var a55, aeR, a56, a57, aeS, a58, a59, a6a, aeT, a6b, a6c, aeU, a6d, a6e, vi, aeV int32
	var co, vj, vk, aeW, aeX, aeY, a6f, a6g, a6h, aeZ, vl, ae0, ae1, ae2, ae3, vm int32
	var ae4, ae5, ae6, eV, a6i, a6j, a6k, a6l, vn, a6m, vo, a6n, a6o, a6p, ae7, ae8 int32
	var a6q, a6r, ae9, vp, vq, vr, afa, afb, afc, a6s, a6t, a6u, afd, a6v, a6w, afe int32
	var a6x, a6y, a6z, aff, a6A, a6B, afg, bw, a6C, a6D, vs, vt, afh, vu, afi, afj int32
	var afk, a6E, a6F, a6G, afl, afm, vv, afn, afo, afp, vw, afq, afr, eW, a6H, a6I int32
	var a6J, a6K, vx, a6L, vy, a6M, a6N, a6O, afs, aft, a6P, a6Q, afu, eX, vz, vA int32
	var afv, afw, afx, a6R, a6S, a6T, afy, a6U, a6V, afz, a6W, a6X, a6Y, afA, a6Z, a60 int32
	var afB, vB, vC, a61, a62, cp, afC, afD, afE, afF, gQ, a63, a64, a65, a66, vD int32
	var afG, afH, vE, afI, afJ, vF, afK, afL, afM, eY, a67, a68, a69, a7a, vG, a7b int32
	var vH, a7c, a7d, a7e, afN, afO, a7f, a7g, afP, gR, vI, vJ, afQ, afR, afS, a7h int32
	var a7i, a7j, afT, a7k, a7l, afU, a7m, a7n, a7o, afV, a7p, a7q, afW, a7r, a7s, vK int32
	var afX, cq, vL, vM, afY, afZ, af0, a7t, a7u, a7v, af1, vN, af2, af3, af4, af5 int32
	var vO, af6, af7, af8, eZ, a7w, a7x, a7y, a7z, vP, a7A, vQ, a7B, a7C, a7D, af9 int32
	var aga, a7E, a7F, agb, vR, vS, vT, agc, agd, age, a7G, a7H, a7I, agf, a7J, a7K int32
	var agg, a7L, a7M, a7N, agh, a7O, a7P, agi, bx, a7Q, a7R, vU, vV, agj, vW, agk int32
	var agl, agm, a7S, a7T, a7U, agn, ago, vX, agp, agq, agr, vY, ags, agt, e0, a7V int32
	var a7W, a7X, a7Y, vZ, a7Z, v0, a70, a71, a72, agu, agv, a73, a74, agw, e1, v1 int32
	var v2, agx, agy, agz, a75, a76, a77, agA, a78, a79, agB, a8a, a8b, a8c, agC, a8d int32
	var a8e, agD, v3, v4, a8f, a8g, cr, agE, agF, agG, agH, gS, a8h, a8i, a8j, a8k int32
	var v5, agI, agJ, v6, agK, agL, v7, agM, agN, agO, e2, a8l, a8m, a8n, a8o, v8 int32
	var a8p, v9, a8q, a8r, a8s, agP, agQ, a8t, a8u, agR, gT, wa, wb, agS, agT, agU int32
	var a8v, a8w, a8x, agV, a8y, a8z, agW, a8A, a8B, a8C, agX, a8D, a8E, agY, a8F, a8G int32
	var wc, agZ, cs, wd, we, ag0, ag1, ag2, a8H, a8I, a8J, ag3, wf, ag4, ag5, ag6 int32
	var ag7, wg, ag8, ag9, aha, e3, a8K, a8L, a8M, a8N, wh, a8O, wi, a8P, a8Q, a8R int32
	var ahb, ahc, a8S, a8T, ahd, wj, wk, wl, ahe, ahf, ahg, a8U, a8V, a8W, ahh, a8X int32
	var a8Y, ahi, a8Z, a80, a81, ahj, a82, a83, ahk, by, a84, a85, wm, wn, ahl, wo int32
	var ahm, ahn, aho, a86, a87, a88, ahp, ahq, wp, ahr, ahs, aht, wq, ahu, ahv, e4 int32
	var a89, a9a, a9b, a9c, wr, a9d, ws, a9e, a9f, a9g, ahw, ahx, a9h, a9i, ahy, e5 int32
	var wt, wu, ahz, ahA, ahB, a9j, a9k, a9l, ahC, a9m, a9n, ahD, a9o, a9p, a9q, ahE int32
	var a9r, a9s, ahF, wv, ww, a9t, a9u, ct, ahG, ahH, ahI, ahJ, gU, a9v, a9w, a9x int32
	var a9y, wx, ahK, ahL, wy, ahM, ahN, wz, ahO, ahP, ahQ, e6, a9z, a9A, a9B, a9C int32
	var wA, a9D, wB, a9E, a9F, a9G, ahR, ahS, a9H, a9I, ahT, gV, wC, wD, ahU, ahV int32
	var ahW, a9J, a9K, a9L, ahX, a9M, a9N, ahY, a9O, a9P, a9Q, ahZ, a9R, a9S, ah0, a9T int32
	var a9U, wE, ah1, cu, wF, wG, ah2, ah3, ah4, a9V, a9W, a9X, ah5, wH, ah6, ah7 int32
	var ah8, ah9, wI, aia, aib, aic, e7, a9Y, a9Z, a90, a91, wJ, a92, wK, a93, a94 int32
	var a95, aid, aie, a96, a97, aif, wL, wM, wN, aig, aih, aii, a98, a99, baa, aij int32
	var bab, bac, aik, bad, bae, baf, ail, bag, bah, aim, bz, bai, baj, wO, wP, ain int32
	var wQ, aio, aip, aiq, bak, bal, bam, air, ais, wR, ait, aiu, aiv, wS, aiw, aix int32
	var e8, ban, bao, bap, baq, wT, bar, wU, bas, bat, bau, aiy, aiz, bav, baw, aiA int32
	var e9, wV, wW, aiB, aiC, aiD, bax, bay, baz, aiE, baA, baB, aiF, baC, baD, baE int32
	var aiG, baF, baG, aiH, wX, wY, baH, baI, cv, aiI, aiJ, aiK, aiL, gW, baJ, baK int32
	var baL, baM, wZ, aiM, aiN, w0, aiO, aiP, w1, aiQ, aiR, aiS, fa, baN, baO, baP int32
	var baQ, w2, baR, w3, baS, baT, baU, aiT, aiU, baV, baW, aiV, gX, w4, w5, aiW int32
	var aiX, aiY, baX, baY, baZ, aiZ, ba0, ba1, ai0, ba2, ba3, ba4, ai1, ba5, ba6, ai2 int32
	var ba7, ba8, w6, ai3, cw, w7, w8, ai4, ai5, ai6, ba9, bba, bbb, ai7, w9, ai8 int32
	var ai9, aja, ajb, xa, ajc, ajd, aje, fb, bbc, bbd, bbe, bbf, xb, bbg, xc, bbh int32
	var bbi, bbj, ajf, ajg, bbk, bbl, ajh, xd, xe, xf, aji, ajj, ajk, bbm, bbn, bbo int32
	var ajl, bbp, bbq, ajm, bbr, bbs, bbt, ajn, bbu, bbv, ajo, aM, bbw, bbx, xg, ajp int32
	var ajq, ajr, xh, ajs, ajt, aju, bby, bbz, bbA, ajv, ajw, xi, ajx, ajy, ajz, xj int32
	var ajA, ajB, fc, bbB, bbC, bbD, bbE, xk, bbF, xl, bbG, bbH, bbI, ajC, ajD, bbJ int32
	var bbK, ajE, fd, xm, xn, ajF, ajG, ajH, bbL, bbM, bbN, ajI, bbO, bbP, ajJ, bbQ int32
	var bbR, bbS, ajK, bbT, bbU, ajL, xo, xp, bbV, bbW, cx, ajM, ajN, ajO, ajP, gY int32
	var bbX, bbY, bbZ, bb0, xq, ajQ, ajR, xr, ajS, ajT, xs, ajU, ajV, ajW, fe, bb1 int32
	var bb2, bb3, bb4, xt, bb5, xu, bb6, bb7, bb8, ajX, ajY, bb9, bca, ajZ, xv, xw int32
	var xx, aj0, aj1, aj2, bcb, bcc, bcd, aj3, bce, bcf, aj4, bcg, bch, bci, aj5, bcj int32
	var bck, aj6, bcl, bcm, xy, aj7, cy, xz, aj8, aj9, aka, bcn, bco, bcp, xA, akb int32
	var akc, akd, ake, xB, akf, akg, akh, ff, bcq, bcr, bcs, bct, xC, bcu, xD, bcv int32
	var bcw, bcx, aki, akj, bcy, bcz, akk, akl, xE, xF, akm, akn, ako, bcA, bcB, bcC int32
	var akp, bcD, bcE, akq, bcF, bcG, bcH, akr, bcI, bcJ, aks, bA, bcK, bcL, xG, xH int32
	var akt, xI, aku, akv, akw, bcM, bcN, bcO, akx, aky, xJ, akz, akA, akB, xK, akC int32
	var akD, fg, bcP, bcQ, bcR, bcS, xL, bcT, xM, bcU, bcV, bcW, akE, akF, bcX, bcY int32
	var akG, fh, xN, xO, akH, akI, akJ, bcZ, bc0, bc1, akK, bc2, bc3, akL, bc4, bc5 int32
	var bc6, akM, bc7, bc8, akN, xP, xQ, bc9, bda, cz, akO, akP, akQ, akR, gZ, bdb int32
	var bdc, bdd, bde, xR, akS, akT, xS, akU, akV, xT, akW, akX, akY, akZ, bdf, bdg int32
	var bdh, bdi, xU, bdj, g0, ak0, bdk, bdl, bdm, bdn, xV, xW, ak1, ak2, xX, ak3 int32
	var ak4, ak5, xY, xZ, bdo, bdp, bdq, bdr, bds, g1, bdt, bdu, bdv, bdw, fi, bdx int32
	var bdy, bdz, bdA, x0, bdB, bdC, ak6, x1, ak7, bdD, ak8, x2, ak9, x3, ala, alb int32
	var alc, ald, bdE, bdF, bdG, bdH, x4, x5, ale, alf, alg, x6, cA, bdI, bdJ, bdK int32
	var bdL, bdM, bdN, bdO, bdP, bdQ, fj, bdR, bdS, bdT, bdU, x7, bdV, bdW, alh, x8 int32
	var ali, bdX, alj, x9, alk, ya, all, alm, aln, alo, bdY, bdZ, bd0, bd1, yb, alp int32
	var alq, alr, yc, fk, bd2, bd3, bd4, bd5, als, bd6, bd7, bd8, bd9, alt, bea, beb int32
	var bec, bed, bee, g2, bef, beg, beh, bei, fl, bej, bek, bel, bem, yd, ben, beo int32
	var ye, alu, yf, alv, alw, alx, aly, bep, beq, ber, bes, yg, yh, alz, alA, alB int32
	var yi, bB, bet, beu, bev, bew, alC, bex, bey, bez, beA, alD, beB, beC, beD, beE int32
	var beF, beG, beH, beI, beJ, fm, beK, beL, beM, beN, yj, beO, beP, yk, alE, yl int32
	var alF, alG, alH, alI, beQ, beR, beS, beT, ym, alJ, alK, alL, fn, ae, beU, beV int32
	var beW, beX, beY, beZ, be0, be1, alM, aN, be2, be3, be4, be5, be6, be7, be8, yn int32
	var be9, alN, yo, bfa, bfb, bfc, yp, alO, alP, alQ, yq, alR, alS, g3, bfd, bfe int32
	var bff, bfg, g4, bfh, bfi, bfj, bfk, bfl, bfm, yr, ys, bfn, alT, bfo, bfp, cB int32
	var alU, bfq, bfr, bfs, bft, yt, alV, alW, alX, alY, bfu, bfv, bfw, alZ, al0, bfx int32
	var bfy, aO, bfz, bfA, al1, bfB, bfC, bC, bfD, bfE, cC, al2, bfF, bfG, bfH, al3 int32
	var al4, al5, bfI, bfJ, bfK, bfL, yu, al6, al7, al8, al9, bfM, bfN, bfO, ama, amb int32
	var amc, bfP, bfQ, bfR, amd, ame, amf, bfS, yv, bfT, bfU, bfV, bfW, bfX, fo, bfY int32
	var bfZ, bf0, bf1, yw, yx, bf2, bf3, amg, yy, amh, bf4, ami, amj, bf5, bf6, bf7 int32
	var yz, yA, amk, aml, amm, bf8, bf9, yB, bga, bgb, amn, yC, amo, amp, amq, amr int32
	var bgc, bgd, yD, ams, yE, bge, bgf, bgg, yF, amt, amu, g5, g6, amv, amw, yG int32
	var amx, bgh, bgi, bgj, amy, bgk, bgl, bgm, bgn, amz, bgo, bgp, bgq, bgr, yH, amA int32
	var amB, amC, yI, yJ, amD, amE, amF, amG, amH, amI, amJ, amK, g7, g8, g9, ha int32
	var bgs, bgt, bgu, yK, yL, cD, cE, amL, yM, amM, amN, amO, yN, yO, amP, yP int32
	var amQ, amR, amS, yQ, amT, amU, amV, yR, amW, amX, amY, yS, amZ, am0, am1, yT int32
	var am2, am3, am4, yU, am5, am6, am7, yV, am8, am9, ana, yW, anb, anc, and, yX int32
	var ane, anf, ang, yY, anh, ani, anj, yZ, ank, anl, anm, y0, h, i, ann, ano int32
	var anp, anq, y1, anr, ans, ant, y2, anu, anv, anw, y3, anx, anz, anA, y4, anB int32
	var anC, anD, y5, fp, fq, y6, anE, anF, anG, y7, anH, anI, anJ, anK, anL, anM int32
	var anN, anO, anP, anQ, anR, anS, anT, anU, aP, aQ, aR, aS, u, v, C, D int32
	var E, anV, y8, anW, anX, y9, za, anY, zb, zc, zd, ze, zf, zg, anZ, an0 int32
	var af, an1, n, o, p, an2, an3, an4, z, A, B, an5, hb, hc, hd, r int32
	var s, t, an6, zh, zi, zj, zk, G, H, I, zl, an7, an8, an9, j, k int32
	var aoa, zm, zn, zo, zp, zq, J, K, zr, he, hf, hg, aob, V, hh, hi int32
	var aoc, bgv, bgw, bgx, zs, aod, aoe, aof, x, y, hj, hk, hl, aog, aT, aU int32
	var zt, c, d, e, f, g, hm, aoh, aoi, W, X, bD, Y, bE, hn, aoj int32
	var aok, ho, aol, aom, aon, aoo, hp, aop, aoq, aor, aos, aot, aou, bgy, aov, bgz int32
	var bgA, zu, aow, hq, bgB, aox, aoy, bgC, bgD, bgE, bgF, bgG, bgH, aoz, zv int32
	var bgI, bgJ, bgK, bgL, hr, bgM, bgN, bgO, bgP, bgQ, bgR, bgS, bgT int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aoJ, ar0, ash, asA, asS, as2, ayi, ays, ayC, ayM, ayX, ay7, azh, azr, azC, azM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = azW, az6, aAg, aAq, aAy, aAH, aAQ, aAZ, aA8, aBw, aBI, aBS, aB2, aCc, aCm, aCw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aCI, aCS, aC6, aDm, aDJ, aD5, aEr, aEN, aEX, aFj, aFt, aFV, aGj, aGF, aG1, aHr
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aHB, aHX, aH7, aIt, aIP, aI0, aJa, aJK, aJ8, aKj, aKt, aKD, aKS, aLh, aLH, aL6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aMv, aMV, aNk, aNJ, aN9, aOy, aOX, aPn, aPM, aQb, aQB, aQ0, aRp, aRz, aRZ, aSo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aSN, aTd, aTC, aT1, aUr, aUQ, aVf, aVF, aV4, aWt, aWT, aXi, aXH, aX7, aYw, aYV
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aZl, aZK, aZ9, a0z, a0Y, a1n, a1x, a1X, a2m, a2L, a3b, a3A, a3Z, a4p, a4O, a5d
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a5n, a5x, a5X, a6m, a6L, a7b, a7A, a7Z, a8p, a8O, a9d, a9D, a92, bar, baR, bbg
	_, _, _, _, _, _, _, _, _, _ = bbF, bb5, bcu, bcT, bdj, bdB, bdV, ben, beO, bf2
	ag = 0
	aoA = m.G0
	b = aoA - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	aoB = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(aoB)+uint32(_consts[0])))
	if zw == ag {
		goto kL
	}
	if zw == l0 {
		zv = ag
		goto ac
	}
	aoC = m.G1
	aoD = m.G6
	aoE = *(*int32)(unsafe.Add(a, uint32(aoD)))
	m.Env.PyErr_SetString(m, aoE, aoC+121185)
	a = m.M
	zv = -1
ac:
	m.G0 = b + 288
	return zv
kL:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0
	zx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < zx {
		goto kM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = zx + 1
kM:
	zy = m.G1
	*(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[0]))) = l0
	fr = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[1]))) = fr
	bF = 1
	if fr == 0 {
		goto G
	}
	zz = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < zz {
		goto kN
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = zz + 1
kN:
	zA = m.G1
	zB = m.Env.PyImport_AddModuleRef(m, zA+19450)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[2]))) = zB
	if zB == 0 {
		goto G
	}
	zC = m.G1
	zD = m.Env.PyImport_AddModuleRef(m, zC+62459)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[3]))) = zD
	if zD == 0 {
		goto G
	}
	zE = 0
	hs = m.G1
	aoF = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[0])))
	aoG = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[2])))
	aoH = m.Env.PyObject_SetAttrString(m, aoF, hs+93996, aoG)
	a = m.M
	if aoH < zE {
		aT = zE
		aU = bF
		goto n
	}
	aoI = m.G7
	ht = *(*int32)(unsafe.Add(a, uint32(aoI)))
	if ht&-65536 == 51314688 {
		goto ad
	}
	zF = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ht) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ht)>>(uint(zF)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	hu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hu + 64276
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hu + 53884
	zG = b + 80
	aoJ = m.Env.PyOS_snprintf(m, zG, int32(200), hu+71310, b+zF)
	a = m.M
	hv = 0
	aoK = m.Env.PyErr_WarnEx(m, hv, zG, int32(1))
	a = m.M
	if hv <= aoK {
		goto ad
	}
	hw = 0
	c = hv
	d = 1
	e = hw
	f = hw
	g = hw
a:
	hm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if hm == 0 {
		goto H
	}
	aoh = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < aoh {
		goto H
	}
	aoi = aoh + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = aoi
	if aoi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
	W = f
	X = e
	bD = g
	Y = c
	bE = d
q:
	hn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if hn == 0 {
		goto I
	}
	aoj = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < aoj {
		goto I
	}
	aok = aoj + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = aok
	if aok != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
I:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ho == 0 {
		goto J
	}
	aol = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < aol {
		goto J
	}
	aom = aol + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = aom
	if aom != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
J:
	if Y == 0 {
		goto K
	}
	aon = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aon {
		goto K
	}
	aoo = aon + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aoo
	if aoo != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if hp == 0 {
		goto L
	}
	aop = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < aop {
		goto L
	}
	aoq = aop + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = aoq
	if aoq != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
L:
	if X == 0 {
		goto M
	}
	aor = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aor {
		goto M
	}
	aos = aor + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aos
	if aos != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
M:
	if W == 0 {
		goto N
	}
	aot = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aot {
		goto N
	}
	aou = aot + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aou
	if aou != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	bgy = m.G1
	aov = *(*int32)(unsafe.Add(a, uint32(bgy)+uint32(_consts[0])))
	if aov == 0 {
		goto kO
	}
	bgz = m.G1
	bgA = *(*int32)(unsafe.Add(a, uint32(bgz)+uint32(_consts[1])))
	if bD^1|base.B2i32(bgA == 0) != 0 {
		hq = aov
		goto kP
	}
	zu = m.G1
	Fn3370(m, zu+64271, bE, zu+3301)
	a = m.M
	aow = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[0])))
	if aow == 0 {
		goto o
	}
	hq = aow
kP:
	bgB = m.G1
	*(*int32)(unsafe.Add(a, uint32(bgB)+uint32(_consts[0]))) = 0
	aox = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < aox {
		goto o
	}
	aoy = aox + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = aoy
	if aoy != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
o:
	bgG = m.G1
	bgH = *(*int32)(unsafe.Add(a, uint32(bgG)+uint32(_consts[0])))
	if bgH != 0 {
		goto kQ
	}
	aoz = -1
kR:
	zv = aoz
	goto ac
n:
	zt = 0
	c = aT
	d = aU
	e = zt
	f = zt
	g = zt
	goto a
G:
	aT = 0
	aU = bF
	goto n
ad:
	hx = 0
	aoL = m.G1
	zH = m.Env.PyTuple_New(m, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aoL)+uint32(_consts[4]))) = zH
	if zH == hx {
		aT = hx
		aU = bF
		goto n
	}
	hy = 0
	zI = m.G1
	zJ = m.Env.PyBytes_FromStringAndSize(m, zI+122704, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[5]))) = zJ
	if zJ == hy {
		aT = hy
		aU = bF
		goto n
	}
	hz = 0
	zK = m.G1
	zL = m.Env.PyUnicode_FromStringAndSize(m, zK+122704, hz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[6]))) = zL
	if zL == hz {
		aT = hz
		aU = bF
		goto n
	}
	hA = 0
	L = m.Env.PyBytes_FromStringAndSize(m, hA, int32(20591))
	a = m.M
	if L == hA {
		aT = hA
		aU = bF
		goto n
	}
	cF = L + 16
	zM = 0
	zN = zM
	hB = zM
kS:
	aoM = m.G1
	aoN = int32(*(*uint8)(unsafe.Add(a, uint32(aoM+263056+hB))))
	bG = zN
	fs = aoN | 65280
	aV = hB + 1
kT:
	if fs&1 == 0 {
		goto kU
	}
	aoO = m.G1
	aoP = int32(*(*uint8)(unsafe.Add(a, uint32(aoO+263056+aV))))
	*(*uint8)(unsafe.Add(a, uint32(cF+bG))) = uint8(aoP)
	zO = 1
	fu = bG + zO
	fv = aV + zO
kV:
	if 20591 <= uint32(fu) {
		goto kW
	}
	if fs&512 == 0 {
		zN = fu
		hB = fv
		goto kS
	}
	bG = fu
	fs = int32(uint32(fs) >> 1)
	aV = fv
	goto kT
kW:
	if fv != 11618 {
		goto kX
	}
	hG = 0
	hH = hG
	fw = hG
	hI = hG
kY:
	aoT = m.G1
	aoU = int32(*(*uint16)(unsafe.Add(a, uint32(aoT+259536+fw))))
	zS = aoU & 511
	zT = 0
	fx = m.Env.PyUnicode_DecodeUTF8(m, cF+hH, zS, zT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = fx
	if fx == zT {
		fy = fx
		goto ae
	}
	if uint32(hI) < 111 {
		fy = fx
		goto ae
	}
	m.Env.PyUnicode_InternInPlace(m, b+80)
	a = m.M
	aoV = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fy = aoV
ae:
	if fy != 0 {
		goto kZ
	}
	zU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < zU {
		goto v
	}
	zV = zU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = zV
	if zV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
v:
	aT = 0
	aU = 1
	goto n
kU:
	zP = aV + 2
	aoQ = m.G1
	zQ = aoQ + 263056 + aV
	zR = int32(*(*int8)(unsafe.Add(a, uint32(zQ))))
	hC = zR & 255
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(zQ+1))))
	if zR <= -1 {
		goto k0
	}
	hD = zP
	ft = cG
	hE = hC
af:
	hF = ft + 3
	if hF == 0 {
		goto k1
	}
	base.MemoryCopy(m, cF+bG, cF+(bG-(hE+ft))+-3, hF)
k1:
	fu = hF + bG
	fv = hD
	goto kV
k0:
	if !(base.I32_extend8_s(cG) < 0) {
		hD = zP
		ft = cG & 31
		hE = cG<<2&384 + hC
		goto af
	}
	aoR = m.G1
	aoS = int32(*(*uint8)(unsafe.Add(a, uint32(aoR+263056+aV+2))))
	hD = aV + 3
	ft = aoS
	hE = cG<<7&16256 + hC
	goto af
w:
	aog = 0
	c = hj
	d = hk
	e = aog
	f = aog
	g = hl
	goto a
g:
	hj = 0
	hk = x
	hl = y
	goto w
ag:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	aT = 0
	aU = aof
	goto n
kX:
	bgv = m.G1
	bgw = m.G6
	bgx = *(*int32)(unsafe.Add(a, uint32(bgw)))
	m.Env.PyErr_SetString(m, bgx, bgv+70322)
	a = m.M
	zs = 1
	aod = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aod {
		x = zs
		y = 0
		goto g
	}
	aoe = aod + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aoe
	if aoe != 0 {
		x = zs
		y = 0
		goto g
	}
	aof = zs
	goto ag
k2:
	hJ = zW
	fz = -776
k3:
	zY = m.G1
	aoX = int32(*(*uint16)(unsafe.Add(a, uint32(zY+262272+fz+776))))
	zZ = aoX & 1023
	z0 = m.Env.PyBytes_FromStringAndSize(m, cF+hJ, zZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zY+924004+fz)+uint32(_consts[7]))) = z0
	if z0 != 0 {
		goto k4
	}
	hK = 1
	z1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < z1 {
		x = hK
		y = 0
		goto g
	}
	z2 = z1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = z2
	if z2 != 0 {
		x = hK
		y = 0
		goto g
	}
	aof = hK
	goto ag
kZ:
	aoW = m.G1
	*(*int32)(unsafe.Add(a, uint32(aoW+924004+fw+748))) = fy
	zW = hH + zS
	zX = hI + 1
	if zX != 681 {
		hH = zW
		fw = fw + 4
		hI = zX
		goto kY
	}
	goto k2
k5:
	z4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < z4 {
		goto ah
	}
	z5 = z4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = z5
	if z5 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
ah:
	hL = 748
k6:
	aoY = m.G1
	aoZ = *(*int32)(unsafe.Add(a, uint32(aoY+924004+hL)))
	ao0 = m.Env.PyObject_Hash(m, aoZ)
	a = m.M
	if ao0 == -1 {
		goto v
	}
	z6 = hL + 4
	if z6 != 4248 {
		hL = z6
		goto k6
	}
	z7 = m.G1
	bH = 0
	fA = -80
	hM = z7 + 274666
	hN = z7 + 274576
k7:
	if 9 < uint32(bH) {
		goto k8
	}
	ao1 = m.G1
	bgI = int64(*(*int8)(unsafe.Add(a, uint32(ao1+274675+bH))))
	hr = bgI
O:
	ao3 = m.G1
	z8 = m.Env.PyLong_FromLongLong(m, hr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao3+924004+fA)+uint32(_consts[8]))) = z8
	if z8 == 0 {
		goto v
	}
	z9 = fA + 4
	if z9 != 0 {
		bH = bH + 1
		fA = z9
		hM = hM + 2
		hN = hN + 8
		goto k7
	}
	fB = 0
	ao4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao4 != 0 {
		V = fB
		goto l
	}
	Aa = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if Aa == 0 {
		goto x
	}
	ao5 = m.G1
	cH = m.Env.PyUnicode_FromStringAndSize(m, ao5+102922, int32(9))
	a = m.M
	if cH == 0 {
		goto x
	}
	cI = m.Env.PyObject_GetItem(m, Aa, cH)
	a = m.M
	Ab = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < Ab {
		goto ai
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = Ac
	if Ac != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
ai:
	if cI == 0 {
		goto x
	}
	Ad = m.Env.PyObject_IsTrue(m, cI)
	a = m.M
	Ae = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < Ae {
		goto aj
	}
	Af = Ae + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = Af
	if Af != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aj:
	if Ad == -1 {
		goto x
	}
	ao6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(ao6)+uint32(_consts[9]))) = Ad
k9:
	ao9 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = ao9
	Ah = 1
	cJ = m.Env.PyTuple_Pack(m, Ah, b)
	a = m.M
	if cJ == 0 {
		goto la
	}
	Ai = m.G1
	Aj = Fn3357(m, 0, Ai+781128, cJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Ai)+uint32(_consts[10]))) = Aj
	Ak = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < Ak {
		Am = Aj
		goto lb
	}
	Al = Ak + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = Al
	if Al != 0 {
		goto lc
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
lc:
	apa = m.G1
	apb = *(*int32)(unsafe.Add(a, uint32(apa)+uint32(_consts[10])))
	Am = apb
lb:
	if Am != 0 {
		goto ld
	}
la:
	apc = m.Env.PyErr_Occurred(m)
	a = m.M
	if apc != 0 {
		hh = fB
		hi = Ah
		goto P
	}
ld:
	apd = m.Env.PyErr_Occurred(m)
	a = m.M
	if apd != 0 {
		V = fB
		goto l
	}
	hO = m.G1
	An = 0
	ape = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[10])))
	Ao = Fn3357(m, ape, hO+781208, An)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[11]))) = Ao
	if Ao != 0 {
		goto le
	}
	apf = m.Env.PyErr_Occurred(m)
	a = m.M
	if apf != 0 {
		V = An
		goto l
	}
le:
	apg = m.G1
	aph = *(*int32)(unsafe.Add(a, uint32(apg)+uint32(_consts[12])))
	if aph == 0 {
		goto lf
	}
	Ap = 0
	hP = m.G1
	api = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[0])))
	apj = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[13])))
	apk = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[14])))
	apl = m.Env.PyObject_SetAttr(m, api, apj, apk)
	a = m.M
	if apl < Ap {
		V = Ap
		goto l
	}
lf:
	hQ = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if hQ != 0 {
		goto lg
	}
	hh = 0
	hi = 1
P:
	aoc = 0
	c = hh
	d = hi
	e = aoc
	f = aoc
	g = 1
	goto a
k4:
	z3 = fz + 4
	if z3 != 0 {
		hJ = hJ + zZ
		fz = z3
		goto k3
	}
	goto k5
k8:
	if !(13 < uint32(bH)) {
		bgJ = int64(*(*int16)(unsafe.Add(a, uint32(hM))))
		hr = bgJ
		goto O
	}
	if !(17 < uint32(bH)) {
		ao2 = m.G1
		bgK = int64(*(*int32)(unsafe.Add(a, uint32(ao2+274704+fA+24))))
		hr = bgK
		goto O
	}
	bgL = *(*int64)(unsafe.Add(a, uint32(hN)))
	hr = bgL
	goto O
l:
	hh = V
	hi = 1
	goto P
x:
	Ag = 1
	ao7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(ao7)+uint32(_consts[9]))) = Ag
	ao8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao8 != 0 {
		hh = fB
		hi = Ag
		goto P
	}
	goto k9
lg:
	apm = m.G1
	apn = m.Env.PyDict_GetItemString(m, hQ, apm+64276)
	a = m.M
	if apn != 0 {
		goto lh
	}
	Aq = 0
	Ar = m.G1
	apo = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[0])))
	app = m.Env.PyDict_SetItemString(m, hQ, Ar+64276, apo)
	a = m.M
	if app < Aq {
		V = Aq
		goto l
	}
lh:
	As = 0
	apq = Fn3358(m)
	a = m.M
	if apq < As {
		V = As
		goto l
	}
	At = 0
	apr = Fn3359(m)
	a = m.M
	if apr < At {
		V = At
		goto l
	}
	Au = 0
	aps = Fn3360(m)
	a = m.M
	if aps < Au {
		V = Au
		goto l
	}
	Av = 0
	apt = Fn3361(m)
	a = m.M
	if apt < Av {
		V = Av
		goto l
	}
	fC = 0
	apu = Fn3362(m)
	a = m.M
	if apu < fC {
		V = fC
		goto l
	}
	Aw = m.G1
	apv = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = apv
	fD = 1
	apw = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[16])))
	fE = Fn3363(m, apw, b+80, fD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fE
	hR = 25
	if fE == 0 {
		he = fC
		hf = hR
		hg = fD
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fE
	apx = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(apx)+uint32(_consts[15])))
	hS = Fn3364(m, fE, Ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hS
	if hS == 0 {
		hj = fC
		hk = hR
		hl = fD
		goto w
	}
	fF = 0
	apy = m.G1
	apz = *(*int32)(unsafe.Add(a, uint32(apy)+uint32(_consts[1])))
	apA = m.Env.PyDict_SetItem(m, apz, Ax, hS)
	a = m.M
	if apA < fF {
		c = fF
		d = hR
		e = fF
		f = fF
		g = fD
		goto a
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ay = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < Ay {
		goto ak
	}
	Az = Ay + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = Az
	if Az != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	hU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	AA = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < AA {
		goto al
	}
	AB = AA + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = AB
	if AB != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	AC = m.G1
	apB = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = apB
	P = 1
	apC = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[18])))
	fG = Fn3363(m, apC, b+80, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fG
	if fG != 0 {
		goto li
	}
	hV = 0
	c = hV
	d = 26
	e = hV
	f = hV
	g = P
	goto a
y:
	aob = 0
	c = he
	d = hf
	e = aob
	f = aob
	g = hg
	goto a
li:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	apD = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(apD)+uint32(_consts[17])))
	hW = Fn3364(m, fG, AD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hW
	if hW == 0 {
		goto am
	}
	apE = m.G1
	apF = *(*int32)(unsafe.Add(a, uint32(apE)+uint32(_consts[1])))
	apG = m.Env.PyDict_SetItem(m, apF, AD, hW)
	a = m.M
	if apG < 0 {
		goto am
	}
	hX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AE = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < AE {
		goto an
	}
	AF = AE + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = AF
	if AF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	hY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	AG = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < AG {
		goto ao
	}
	AH = AG + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = AH
	if AH != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
ao:
	AI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = AI
	fH = m.G1
	apH = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = apH
	apI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = apI
	apJ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = apJ
	apK = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[18])))
	fI = Fn3363(m, apK, b+80, 3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fI
	aW = 27
	if fI == AI {
		J = aW
		K = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fI
	hZ = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[20])))
	AK = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[21])))
	AL = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[19])))
	h0 = Fn3364(m, fI, AL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h0
	if h0 == 0 {
		x = aW
		y = P
		goto g
	}
	apL = m.G1
	apM = *(*int32)(unsafe.Add(a, uint32(apL)+uint32(_consts[1])))
	apN = m.Env.PyDict_SetItem(m, apM, AL, h0)
	a = m.M
	if apN < 0 {
		x = aW
		y = P
		goto g
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AM = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < AM {
		goto ap
	}
	AN = AM + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = AN
	if AN != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
ap:
	AO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = AO
	apO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h2 = Fn3364(m, apO, AJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h2
	if h2 == AO {
		x = aW
		y = P
		goto g
	}
	apP = m.G1
	apQ = *(*int32)(unsafe.Add(a, uint32(apP)+uint32(_consts[1])))
	apR = m.Env.PyDict_SetItem(m, apQ, AJ, h2)
	a = m.M
	if apR < 0 {
		x = aW
		y = P
		goto g
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AP = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < AP {
		goto aq
	}
	AQ = AP + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = AQ
	if AQ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
aq:
	AR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = AR
	apS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h4 = Fn3364(m, apS, AK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h4
	if h4 == AR {
		x = aW
		y = P
		goto g
	}
	fJ = 0
	apT = m.G1
	apU = *(*int32)(unsafe.Add(a, uint32(apT)+uint32(_consts[1])))
	apV = m.Env.PyDict_SetItem(m, apU, AK, h4)
	a = m.M
	if apV < fJ {
		c = fJ
		d = aW
		e = fJ
		f = fJ
		g = P
		goto a
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AS = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < AS {
		goto ar
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = AT
	if AT != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	AU = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < AU {
		goto as
	}
	AV = AU + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = AV
	if AV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
as:
	AW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = AW
	AX = m.G1
	apW = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = apW
	fK = 1
	apX = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[23])))
	fL = Fn3363(m, apX, b+80, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fL
	h7 = 28
	if fL == AW {
		J = h7
		K = fK
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fL
	apY = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(apY)+uint32(_consts[22])))
	h8 = Fn3364(m, fL, AY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h8
	if h8 == 0 {
		x = h7
		y = fK
		goto g
	}
	fM = 0
	apZ = m.G1
	ap0 = *(*int32)(unsafe.Add(a, uint32(apZ)+uint32(_consts[1])))
	ap1 = m.Env.PyDict_SetItem(m, ap0, AY, h8)
	a = m.M
	if ap1 < fM {
		c = fM
		d = h7
		e = fM
		f = fM
		g = fK
		goto a
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	AZ = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < AZ {
		goto at
	}
	A0 = AZ + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = A0
	if A0 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
at:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ia = *(*int32)(unsafe.Add(a, uint32(b)+72))
	A1 = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < A1 {
		goto au
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = A2
	if A2 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	A3 = m.G1
	ap2 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap2
	cK = 1
	ap3 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[25])))
	fN = Fn3363(m, ap3, b+80, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fN
	if fN != 0 {
		goto lj
	}
	ib = 0
	c = ib
	d = 29
	e = ib
	f = ib
	g = cK
	goto a
am:
	zr = 0
	c = zr
	d = 26
	e = zr
	f = zr
	g = P
	goto a
j:
	he = 0
	hf = J
	hg = K
	goto y
lj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fN
	ap4 = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(ap4)+uint32(_consts[24])))
	ic = Fn3364(m, fN, A4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ic
	if ic == 0 {
		goto av
	}
	ap5 = m.G1
	ap6 = *(*int32)(unsafe.Add(a, uint32(ap5)+uint32(_consts[1])))
	ap7 = m.Env.PyDict_SetItem(m, ap6, A4, ic)
	a = m.M
	if ap7 < 0 {
		goto av
	}
	id = *(*int32)(unsafe.Add(a, uint32(b)+68))
	A5 = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < A5 {
		goto aw
	}
	A6 = A5 + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = A6
	if A6 != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ie = *(*int32)(unsafe.Add(a, uint32(b)+72))
	A7 = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < A7 {
		goto ax
	}
	A8 = A7 + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = A8
	if A8 != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
ax:
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fO
	ap8 = m.G1
	ap9 = *(*int32)(unsafe.Add(a, uint32(ap8)+uint32(_consts[26])))
	fP = Fn3363(m, ap9, fO, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fP
	A9 = 30
	if fP == fO {
		x = A9
		y = cK
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fP
	fQ = 0
	Ba = m.G1
	aqa = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[1])))
	aqb = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[26])))
	aqc = m.Env.PyDict_SetItem(m, aqa, aqb, fP)
	a = m.M
	if aqc < fQ {
		c = fQ
		d = A9
		e = fQ
		f = fQ
		g = cK
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Bb = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < Bb {
		goto ay
	}
	Bc = Bb + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = Bc
	if Bc != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Bd = m.G1
	aqd = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aqd
	Z = 1
	aqe = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[26])))
	fR = Fn3363(m, aqe, b+80, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fR
	if fR != 0 {
		goto lk
	}
	ih = 0
	c = ih
	d = 31
	e = ih
	f = ih
	g = Z
	goto a
av:
	zq = 0
	c = zq
	d = 29
	e = zq
	f = zq
	g = cK
	goto a
lk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fR
	aqf = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(aqf)+uint32(_consts[27])))
	ii = Fn3364(m, fR, Be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ii
	if ii == 0 {
		goto az
	}
	aqg = m.G1
	aqh = *(*int32)(unsafe.Add(a, uint32(aqg)+uint32(_consts[1])))
	aqi = m.Env.PyDict_SetItem(m, aqh, Be, ii)
	a = m.M
	if aqi < 0 {
		goto az
	}
	ij = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Bf = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < Bf {
		goto aA
	}
	Bg = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = Bg
	if Bg != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ik = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Bh = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < Bh {
		goto aB
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = Bi
	if Bi != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	il = m.G1
	aqj = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aqj
	aqk = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aqk
	aql = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[30])))
	fS = Fn3363(m, aql, b+80, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fS
	if fS != 0 {
		goto ll
	}
	im = 0
	c = im
	d = 32
	e = im
	f = im
	g = Z
	goto a
az:
	zp = 0
	c = zp
	d = 31
	e = zp
	f = zp
	g = Z
	goto a
ll:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fS
	Bj = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[29])))
	Bl = *(*int32)(unsafe.Add(a, uint32(Bj)+uint32(_consts[28])))
	in = Fn3364(m, fS, Bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = in
	if in == 0 {
		goto z
	}
	aqm = m.G1
	aqn = *(*int32)(unsafe.Add(a, uint32(aqm)+uint32(_consts[1])))
	aqo = m.Env.PyDict_SetItem(m, aqn, Bl, in)
	a = m.M
	if aqo < 0 {
		goto z
	}
	io = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Bm = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < Bm {
		goto aC
	}
	Bn = Bm + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = Bn
	if Bn != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
aC:
	Bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Bo
	aqp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ip = Fn3364(m, aqp, Bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ip
	if ip == Bo {
		goto z
	}
	aqq = m.G1
	aqr = *(*int32)(unsafe.Add(a, uint32(aqq)+uint32(_consts[1])))
	aqs = m.Env.PyDict_SetItem(m, aqr, Bk, ip)
	a = m.M
	if aqs < 0 {
		goto z
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Bp = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < Bp {
		goto aD
	}
	Bq = Bp + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = Bq
	if Bq != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ir = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Br = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < Br {
		goto aE
	}
	Bs = Br + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = Bs
	if Bs != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
aE:
	fT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fT
	aqt = m.G1
	aqu = *(*int32)(unsafe.Add(a, uint32(aqt)+uint32(_consts[31])))
	fU = Fn3363(m, aqu, fT, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fU
	if fU == fT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fU
	Bt = m.G1
	aqv = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[1])))
	aqw = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[31])))
	aqx = m.Env.PyDict_SetItem(m, aqv, aqw, fU)
	a = m.M
	if aqx < 0 {
		goto aF
	}
	is = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Bu = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < Bu {
		goto aG
	}
	Bv = Bu + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = Bv
	if Bv != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
aG:
	fV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fV
	aqy = m.G1
	aqz = *(*int32)(unsafe.Add(a, uint32(aqy)+uint32(_consts[32])))
	fW = Fn3363(m, aqz, fV, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fW
	if fW == fV {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fW
	Bw = m.G1
	aqA = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[1])))
	aqB = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[32])))
	aqC = m.Env.PyDict_SetItem(m, aqA, aqB, fW)
	a = m.M
	if aqC < 0 {
		goto aH
	}
	it = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Bx = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < Bx {
		goto aI
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = By
	if By != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
aI:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fX
	aqD = m.G1
	aqE = *(*int32)(unsafe.Add(a, uint32(aqD)+uint32(_consts[33])))
	fY = Fn3363(m, aqE, fX, fX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fY
	Bz = 35
	if fY == fX {
		x = Bz
		y = Z
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fY
	fZ = 0
	BA = m.G1
	aqF = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[1])))
	aqG = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[33])))
	aqH = m.Env.PyDict_SetItem(m, aqF, aqG, fY)
	a = m.M
	if aqH < fZ {
		c = fZ
		d = Bz
		e = fZ
		f = fZ
		g = Z
		goto a
	}
	iu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	BB = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < BB {
		goto aJ
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = BC
	if BC != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
aJ:
	BD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = BD
	ah = m.G1
	aqI = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aqI
	aqJ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aqJ
	aqK = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aqK
	aqL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aqL
	aqM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aqM
	bgM = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bgM
	aqN = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aqN
	aqO = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aqO
	iv = Fn3365(m, b+80, 9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iv
	if iv != 0 {
		goto lm
	}
	j = BD
	k = 37
c:
	aoa = 0
	W = j
	X = aoa
	bD = 1
	Y = aoa
	bE = k
	goto q
z:
	zo = 0
	c = zo
	d = 32
	e = zo
	f = zo
	g = Z
	goto a
aF:
	zn = 0
	c = zn
	d = 33
	e = zn
	f = zn
	g = Z
	goto a
aH:
	zm = 0
	c = zm
	d = 34
	e = zm
	f = zm
	g = Z
	goto a
lm:
	BE = 0
	BF = m.G1
	aqP = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[1])))
	aqQ = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[42])))
	aqR = m.Env.PyDict_SetItem(m, aqP, aqQ, iv)
	a = m.M
	if BE <= aqR {
		goto ln
	}
	z = BE
	A = 37
	B = 1
h:
	an5 = 0
	c = z
	d = A
	e = an5
	f = an5
	g = B
	goto a
aK:
	an9 = 0
	c = an8
	d = 53
	e = an9
	f = an9
	g = bI
	goto a
Q:
	an7 = 0
	c = zl
	d = 71
	e = an7
	f = an7
	g = 1
	goto a
R:
	zl = aY
	goto Q
k:
	W = G
	X = 0
	bD = 1
	Y = H
	bE = I
	goto q
S:
	c = zk
	d = zh
	e = zi
	f = 0
	g = zj
	goto a
e:
	an6 = 0
	c = r
	d = s
	e = an6
	f = an6
	g = t
	goto a
A:
	r = hd
	s = hb
	t = hc
	goto e
ln:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	BG = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < BG {
		goto aL
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = BH
	if BH != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
aL:
	BI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = BI
	cL = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3366(m, cL, b+76, b+64, b+60)
	a = m.M
	BJ = m.G1
	aqS = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aqS
	ix = 41
	aqT = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[44])))
	iy = Fn3363(m, aqT, b+80, 1)
	a = m.M
	if iy == BI {
		aX = ix
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iy
	aqU = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(aqU)+uint32(_consts[43])))
	iz = Fn3364(m, iy, BK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iz
	if iz == 0 {
		aX = ix
		goto s
	}
	aqV = m.G1
	aqW = *(*int32)(unsafe.Add(a, uint32(aqV)+uint32(_consts[1])))
	aqX = m.Env.PyDict_SetItem(m, aqW, BK, iz)
	a = m.M
	if aqX < 0 {
		aX = ix
		goto s
	}
	iA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	BL = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < BL {
		goto aM
	}
	BM = BL + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = BM
	if BM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	iB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	BN = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < BN {
		goto aN
	}
	BO = BN + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = BO
	if BO != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
aN:
	BP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = BP
	aqY = m.G1
	aqZ = *(*int32)(unsafe.Add(a, uint32(aqY)+uint32(_consts[42])))
	iC = Fn3367(m, aqZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iC
	BQ = 42
	if iC == BP {
		aX = BQ
		goto s
	}
	aq0 = m.G1
	aq1 = *(*int32)(unsafe.Add(a, uint32(aq0)+uint32(_consts[43])))
	aq2 = Fn3368(m, iC, aq1)
	a = m.M
	if aq2 == -1 {
		aX = BQ
		goto s
	}
	iD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	BR = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < BR {
		goto aO
	}
	BS = BR + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = BS
	if BS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
aO:
	BT = m.G1
	aq3 = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[1])))
	aq4 = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[45])))
	BU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = BU
	aq5 = m.G22
	aq6 = m.Env.PyDict_SetItem(m, aq3, aq4, aq5)
	a = m.M
	if BU <= aq6 {
		goto lo
	}
	aX = 43
s:
	aq7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3355(m, aq7)
	a = m.M
	BV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = BV
	aq8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3355(m, aq8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = BV
	aq9 = m.G3
	ara = *(*int32)(unsafe.Add(a, uint32(aq9)))
	arb = Fn3369(m, cL, ara)
	a = m.M
	if arb != 0 {
		goto lp
	}
	BW = aX
lq:
	arg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	arh = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ari = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3372(m, cL, arg, arh, ari)
	a = m.M
	z = 0
	A = BW
	B = 1
	goto h
aP:
	ars = m.G1
	bgN = *(*int64)(unsafe.Add(a, uint32(ars)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bgN
	iG = m.Env.PyTuple_FromArray(m, b+80, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iG
	bI = 1
	BX = 49
	if iG != 0 {
		goto lr
	}
	z = 0
	A = BX
	B = bI
	goto h
ls:
	arm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3355(m, arm)
	a = m.M
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iF
	arn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3355(m, arn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iF
	aro = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3355(m, aro)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iF
	arp = *(*int32)(unsafe.Add(a, uint32(b)+76))
	arq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	arr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3372(m, cL, arp, arq, arr)
	a = m.M
	goto aP
lo:
	arj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3355(m, arj)
	a = m.M
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iE
	ark = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn3355(m, ark)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iE
	arl = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3355(m, arl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iE
	goto aP
lp:
	f0 = m.G1
	Fn3370(m, f0+64276, aX, f0+3301)
	a = m.M
	Fn3371(m, cL, b+72, b+68, b+56)
	a = m.M
	arc = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[1])))
	ard = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[45])))
	are = m.G21
	arf = m.Env.PyDict_SetItem(m, arc, ard, are)
	a = m.M
	if 0 <= arf {
		goto ls
	}
	BW = 45
	goto lq
lr:
	BY = m.G1
	art = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[1])))
	aru = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[47])))
	arv = m.Env.PyDict_SetItem(m, art, aru, iG)
	a = m.M
	if arv < 0 {
		x = BX
		y = bI
		goto g
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	BZ = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < BZ {
		goto aQ
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = B0
	if B0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
aQ:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f1
	iI = m.G1
	arw = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[1])))
	arx = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[48])))
	ary = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[49])))
	arz = m.Env.PyDict_SetItem(m, arw, arx, ary)
	a = m.M
	if !(f1 <= arz) {
		z = f1
		A = 52
		B = bI
		goto h
	}
	f2 = m.G1
	bgO = *(*int64)(unsafe.Add(a, uint32(f2)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bgO
	bgP = *(*int64)(unsafe.Add(a, uint32(f2)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bgP
	bgQ = *(*int64)(unsafe.Add(a, uint32(f2)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bgQ
	bgR = *(*int64)(unsafe.Add(a, uint32(f2)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bgR
	iJ = Fn3365(m, b+80, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iJ
	if iJ == 0 {
		an8 = f1
		goto aK
	}
	B1 = m.G1
	arA = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[1])))
	arB = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[54])))
	arC = m.Env.PyDict_SetItem(m, arA, arB, iJ)
	a = m.M
	if !(0 <= arC) {
		an8 = 0
		goto aK
	}
	iK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	B2 = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < B2 {
		goto aR
	}
	B3 = B2 + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = B3
	if B3 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
aR:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iL
	iM = m.G1
	arD = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[1])))
	arE = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[55])))
	arF = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[56])))
	arG = m.Env.PyDict_SetItem(m, arD, arE, arF)
	a = m.M
	if !(iL <= arG) {
		z = iL
		A = 64
		B = bI
		goto h
	}
	iN = 0
	iO = m.G1
	arH = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[1])))
	arI = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[57])))
	arJ = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[56])))
	arK = m.Env.PyDict_SetItem(m, arH, arI, arJ)
	a = m.M
	if !(iN <= arK) {
		z = iN
		A = 69
		B = bI
		goto h
	}
	arL = m.G13
	arM = *(*int32)(unsafe.Add(a, uint32(arL)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = arM
	B4 = 1
	bJ = m.Env.PyTuple_FromArray(m, b+80, B4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bJ
	if bJ == 0 {
		z = iN
		A = 71
		B = B4
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	B5 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < B5 {
		B6 = bJ
		goto lt
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = B5 + 1
	arN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	B6 = arN
lt:
	B7 = Fn3373(m, B6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B7
	if B7 == 0 {
		j = 0
		k = 71
		goto c
	}
	iP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	B8 = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < B8 {
		goto aS
	}
	B9 = B8 + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = B9
	if B9 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	arO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iQ = Fn3374(m, arO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iQ
	if iQ == 0 {
		zl = 0
		goto Q
	}
	iR = m.G1
	arP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ca = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[34])))
	arQ = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[58])))
	arR = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[59])))
	aY = Fn3375(m, iQ, arP, Ca, Ca, arQ, arR)
	a = m.M
	if aY == 0 {
		zl = 0
		goto Q
	}
	arS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if arS == iS {
		f3 = iS
		goto lu
	}
	arT = m.G1
	arU = m.Env.PyDict_SetItemString(m, aY, arT+95045, iS)
	a = m.M
	if arU < 0 {
		goto R
	}
	arV = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f3 = arV
lu:
	Cb = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < Cb {
		goto aT
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = Cc
	if Cc != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
aT:
	Cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Cd
	arW = m.G1
	arX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	arY = *(*int32)(unsafe.Add(a, uint32(arW)+uint32(_consts[34])))
	arZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iT = Fn3376(m, arX, arY, arZ, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iT
	if iT == Cd {
		goto R
	}
	ar0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iT)
	a = m.M
	Ce = m.G1
	ar1 = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[1])))
	ar2 = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[34])))
	ar3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar4 = m.Env.PyDict_SetItem(m, ar1, ar2, ar3)
	a = m.M
	if ar4 < 0 {
		goto R
	}
	iU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Cf = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < Cf {
		goto aU
	}
	Cg = Cf + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = Cg
	if Cg != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Ch = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Ch {
		goto aV
	}
	Ci = Ch + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = Ci
	if Ci != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aV:
	iV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Cj = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < Cj {
		goto aW
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = Ck
	if Ck != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
aW:
	Cl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Cl
	iW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Cm = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < Cm {
		goto aX
	}
	Cn = Cm + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = Cn
	if Cn != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ar5 = m.G1
	ar6 = *(*int32)(unsafe.Add(a, uint32(ar5)+uint32(_consts[34])))
	iX = Fn3367(m, ar6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iX
	if iX == 0 {
		j = Cl
		k = 75
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = iX
	iY = 1
	Co = m.Env.PyTuple_FromArray(m, b+80, iY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Co
	Cp = 75
	iZ = 0
	if Co == iZ {
		he = iZ
		hf = Cp
		hg = iY
		goto y
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Cq = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < Cq {
		goto aY
	}
	Cr = Cq + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = Cr
	if Cr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
aY:
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f4
	Cs = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < Cs {
		Ct = f4
		goto lv
	}
	*(*int32)(unsafe.Add(a, uint32(f4))) = Cs + 1
	ar7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ct = ar7
lv:
	i1 = 0
	N = Fn3373(m, Ct)
	a = m.M
	if N == i1 {
		c = iZ
		d = Cp
		e = i1
		f = i1
		g = iY
		goto a
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Cu = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < Cu {
		goto aZ
	}
	Cv = Cu + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = Cv
	if Cv != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
aZ:
	Cw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Cw
	i3 = Fn3374(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i3
	if i3 == 0 {
		G = Cw
		H = N
		I = 75
		goto k
	}
	i4 = m.G1
	Cx = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[35])))
	ar8 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[58])))
	ar9 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[60])))
	i5 = Fn3375(m, i3, N, Cx, Cx, ar8, ar9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i5
	cM = 1
	f5 = 75
	if i5 == 0 {
		zh = f5
		zi = 0
		zj = cM
		zk = N
		goto S
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == i6 {
		f6 = i6
		goto a0
	}
	asa = m.G1
	asb = m.Env.PyDict_SetItemString(m, i5, asa+95045, i6)
	a = m.M
	if 0 <= asb {
		goto lw
	}
	he = N
	hf = f5
	hg = cM
	goto y
a0:
	Cy = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < Cy {
		goto a1
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = Cz
	if Cz != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
a1:
	CA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = CA
	asd = m.G1
	ase = *(*int32)(unsafe.Add(a, uint32(b)+72))
	asf = *(*int32)(unsafe.Add(a, uint32(asd)+uint32(_consts[35])))
	asg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i7 = Fn3376(m, ase, asf, N, asg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i7
	if i7 == CA {
		hb = f5
		hc = cM
		hd = N
		goto A
	}
	ash = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i7)
	a = m.M
	CB = m.G1
	asi = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[1])))
	asj = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[35])))
	ask = *(*int32)(unsafe.Add(a, uint32(b)+68))
	asl = m.Env.PyDict_SetItem(m, asi, asj, ask)
	a = m.M
	if asl < 0 {
		hb = f5
		hc = cM
		hd = N
		goto A
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	CC = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < CC {
		goto a2
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = CD
	if CD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	i9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CE = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < CE {
		goto a3
	}
	CF = CE + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = CF
	if CF != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ja = *(*int32)(unsafe.Add(a, uint32(b)+72))
	CG = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < CG {
		goto a4
	}
	CH = CG + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = CH
	if CH != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
a4:
	CI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = CI
	CJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < CJ {
		goto a5
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = CK
	if CK != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
a5:
	asm = m.G1
	asn = *(*int32)(unsafe.Add(a, uint32(asm)+uint32(_consts[34])))
	bK = Fn3367(m, asn)
	a = m.M
	if bK != 0 {
		goto lx
	}
	z = CI
	A = 82
	B = cM
	goto h
lw:
	asc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f6 = asc
	goto a0
lx:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	CL = 1
	CM = m.Env.PyTuple_FromArray(m, b+80, CL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = CM
	if CM == 0 {
		CN = 0
		W = CN
		X = CN
		bD = CL
		Y = bK
		bE = 82
		goto q
	}
	CO = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < CO {
		goto a6
	}
	CP = CO + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = CP
	if CP != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
a6:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	CQ = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < CQ {
		goto ly
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = CQ + 1
ly:
	CR = Fn3373(m, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = CR
	f7 = 1
	f8 = 82
	if CR == 0 {
		z = aZ
		A = f8
		B = f7
		goto h
	}
	CS = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < CS {
		goto a7
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = CT
	if CT != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
a7:
	aso = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = Fn3374(m, aso)
	a = m.M
	if Q == 0 {
		r = 0
		s = f8
		t = f7
		goto e
	}
	jb = m.G1
	asp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CU = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[36])))
	asq = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[58])))
	asr = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[61])))
	jc = Fn3375(m, Q, asp, CU, CU, asq, asr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jc
	if jc == 0 {
		hb = f8
		hc = f7
		hd = Q
		goto A
	}
	ass = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ass == jd {
		f9 = jd
		goto lz
	}
	ast = m.G1
	asu = m.Env.PyDict_SetItemString(m, jc, ast+95045, jd)
	a = m.M
	if asu < 0 {
		hb = f8
		hc = f7
		hd = Q
		goto A
	}
	asv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f9 = asv
lz:
	CV = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < CV {
		goto a8
	}
	CW = CV + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = CW
	if CW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
a8:
	CX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = CX
	asw = m.G1
	asx = *(*int32)(unsafe.Add(a, uint32(asw)+uint32(_consts[36])))
	asy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	asz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	je = Fn3376(m, Q, asx, asy, asz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = je
	if je == 0 {
		G = CX
		H = Q
		I = 82
		goto k
	}
	asA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, je)
	a = m.M
	CY = 0
	CZ = m.G1
	asB = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[1])))
	asC = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[36])))
	asD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	asE = m.Env.PyDict_SetItem(m, asB, asC, asD)
	a = m.M
	if !(CY <= asE) {
		zh = 82
		zi = CY
		zj = 1
		zk = Q
		goto S
	}
	jf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	C0 = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < C0 {
		goto a9
	}
	C1 = C0 + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = C1
	if C1 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	jg = *(*int32)(unsafe.Add(a, uint32(b)+68))
	C2 = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < C2 {
		goto ba
	}
	C3 = C2 + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = C3
	if C3 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	C4 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < C4 {
		goto bb
	}
	C5 = C4 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = C5
	if C5 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bb:
	jh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	C6 = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < C6 {
		goto bc
	}
	C7 = C6 + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = C7
	if C7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
bc:
	ga = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ga
	asF = m.G13
	asG = *(*int32)(unsafe.Add(a, uint32(asF)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = asG
	gb = 1
	aa = m.Env.PyTuple_FromArray(m, b+80, gb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	ji = 95
	if aa == 0 {
		C8 = 0
		c = C8
		d = ji
		e = ga
		f = C8
		g = gb
		goto a
	}
	C9 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < C9 {
		goto lA
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = C9 + 1
lA:
	Da = Fn3373(m, aa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Da
	if Da == 0 {
		c = aa
		d = ji
		e = ga
		f = 0
		g = gb
		goto a
	}
	Db = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < Db {
		goto bd
	}
	Dc = Db + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = Dc
	if Dc != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
bd:
	jj = 0
	asH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = Fn3374(m, asH)
	a = m.M
	if R == jj {
		c = jj
		d = ji
		e = ga
		f = jj
		g = gb
		goto a
	}
	Dd = m.G1
	De = 0
	asI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Df = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[62])))
	asJ = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[58])))
	jk = Fn3375(m, R, asI, Df, Df, asJ, De)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jk
	if jk == 0 {
		G = De
		H = R
		I = 95
		goto k
	}
	asK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if asK == jl {
		gc = jl
		goto be
	}
	Dg = 0
	asL = m.G1
	asM = m.Env.PyDict_SetItemString(m, jk, asL+95045, jl)
	a = m.M
	if Dg <= asM {
		goto lB
	}
	zh = 95
	zi = Dg
	zj = 1
	zk = R
	goto S
be:
	Dh = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < Dh {
		goto bf
	}
	Di = Dh + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = Di
	if Di != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
bf:
	Dj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Dj
	cN = m.G1
	asO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[63])))
	asP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[58])))
	asQ = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[1])))
	asR = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[64])))
	jm = Fn3377(m, cN+779064, asO, asP, asQ, asR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jm
	q = 1
	if jm == Dj {
		goto bg
	}
	asS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jm)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	asT = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	asU = m.G9
	asV = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(asV)+uint32(_consts[65])))
	Dl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if asT != asU {
		goto lC
	}
	asW = m.Env.PyDict_SetItem(m, jn, Dk, Dl)
	a = m.M
	Dm = asW
lD:
	if Dm < 0 {
		goto bg
	}
	jo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Dn = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < Dn {
		goto bh
	}
	Do = Dn + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = Do
	if Do != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
bh:
	Dp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Dp
	asY = m.G1
	asZ = *(*int32)(unsafe.Add(a, uint32(asY)+uint32(_consts[62])))
	as0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	as1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jp = Fn3376(m, R, asZ, as0, as1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jp
	if jp == Dp {
		goto bi
	}
	as2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jp)
	a = m.M
	Dq = m.G1
	as3 = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[1])))
	as4 = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[62])))
	as5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	as6 = m.Env.PyDict_SetItem(m, as3, as4, as5)
	a = m.M
	if as6 < 0 {
		goto bi
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Dr = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < Dr {
		goto bj
	}
	Ds = Dr + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = Ds
	if Ds != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	jr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Dt = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < Dt {
		goto bk
	}
	Du = Dt + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = Du
	if Du != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
bk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Dv {
		goto bl
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = Dw
	if Dw != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bl:
	js = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Dx = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < Dx {
		goto bm
	}
	Dy = Dx + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = Dy
	if Dy != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
bm:
	jt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jt
	ju = m.G1
	as7 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[1])))
	as8 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[66])))
	as9 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[67])))
	ata = m.Env.PyDict_SetItem(m, as7, as8, as9)
	a = m.M
	if jt <= ata {
		goto lE
	}
	z = jt
	A = 103
	B = q
	goto h
lB:
	asN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gc = asN
	goto be
bg:
	an4 = 0
	c = R
	d = 96
	e = an4
	f = an4
	g = q
	goto a
lC:
	asX = m.Env.PyObject_SetItem(m, jn, Dk, Dl)
	a = m.M
	Dm = asX
	goto lD
bi:
	an3 = 0
	c = R
	d = 95
	e = an3
	f = an3
	g = q
	goto a
lE:
	Dz = 0
	jv = m.G1
	atb = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	atc = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[68])))
	atd = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[69])))
	ate = m.Env.PyDict_SetItem(m, atb, atc, atd)
	a = m.M
	if !(Dz <= ate) {
		z = Dz
		A = 104
		B = q
		goto h
	}
	DA = 0
	jw = m.G1
	atf = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[1])))
	atg = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[70])))
	ath = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[71])))
	ati = m.Env.PyDict_SetItem(m, atf, atg, ath)
	a = m.M
	if !(DA <= ati) {
		z = DA
		A = 105
		B = q
		goto h
	}
	DB = 0
	jx = m.G1
	atj = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[1])))
	atk = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[72])))
	atl = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[73])))
	atm = m.Env.PyDict_SetItem(m, atj, atk, atl)
	a = m.M
	if !(DB <= atm) {
		z = DB
		A = 106
		B = q
		goto h
	}
	DC = 0
	jy = m.G1
	atn = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[1])))
	ato = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[74])))
	atp = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[75])))
	atq = m.Env.PyDict_SetItem(m, atn, ato, atp)
	a = m.M
	if !(DC <= atq) {
		z = DC
		A = 107
		B = q
		goto h
	}
	DD = 0
	jz = m.G1
	atr = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[1])))
	ats = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[76])))
	att = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[77])))
	atu = m.Env.PyDict_SetItem(m, atr, ats, att)
	a = m.M
	if !(DD <= atu) {
		z = DD
		A = 108
		B = q
		goto h
	}
	DE = 0
	jA = m.G1
	atv = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[1])))
	atw = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[78])))
	atx = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[79])))
	aty = m.Env.PyDict_SetItem(m, atv, atw, atx)
	a = m.M
	if !(DE <= aty) {
		z = DE
		A = 109
		B = q
		goto h
	}
	DF = 0
	jB = m.G1
	atz = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[1])))
	atA = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[80])))
	atB = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[81])))
	atC = m.Env.PyDict_SetItem(m, atz, atA, atB)
	a = m.M
	if !(DF <= atC) {
		z = DF
		A = 110
		B = q
		goto h
	}
	DG = 0
	jC = m.G1
	atD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[1])))
	atE = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[82])))
	atF = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[83])))
	atG = m.Env.PyDict_SetItem(m, atD, atE, atF)
	a = m.M
	if !(DG <= atG) {
		z = DG
		A = 111
		B = q
		goto h
	}
	DH = 0
	jD = m.G1
	atH = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[1])))
	atI = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[84])))
	atJ = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[85])))
	atK = m.Env.PyDict_SetItem(m, atH, atI, atJ)
	a = m.M
	if !(DH <= atK) {
		z = DH
		A = 112
		B = q
		goto h
	}
	DI = 0
	jE = m.G1
	atL = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[1])))
	atM = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[86])))
	atN = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[87])))
	atO = m.Env.PyDict_SetItem(m, atL, atM, atN)
	a = m.M
	if !(DI <= atO) {
		z = DI
		A = 113
		B = q
		goto h
	}
	DJ = 0
	jF = m.G1
	atP = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1])))
	atQ = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[88])))
	atR = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[89])))
	atS = m.Env.PyDict_SetItem(m, atP, atQ, atR)
	a = m.M
	if !(DJ <= atS) {
		z = DJ
		A = 114
		B = q
		goto h
	}
	DK = 0
	jG = m.G1
	atT = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[1])))
	atU = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[90])))
	atV = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[91])))
	atW = m.Env.PyDict_SetItem(m, atT, atU, atV)
	a = m.M
	if DK <= atW {
		goto lF
	}
	n = 115
	o = DK
	p = q
d:
	an2 = 0
	c = an2
	d = n
	e = o
	f = an2
	g = p
	goto a
lF:
	DL = 0
	jH = m.G1
	atX = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[1])))
	atY = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[92])))
	atZ = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[93])))
	at0 = m.Env.PyDict_SetItem(m, atX, atY, atZ)
	a = m.M
	if !(DL <= at0) {
		n = 116
		o = DL
		p = q
		goto d
	}
	DM = 0
	jI = m.G1
	at1 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[1])))
	at2 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[94])))
	at3 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[95])))
	at4 = m.Env.PyDict_SetItem(m, at1, at2, at3)
	a = m.M
	if !(DM <= at4) {
		n = 117
		o = DM
		p = q
		goto d
	}
	DN = 0
	jJ = m.G1
	at5 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[1])))
	at6 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[96])))
	at7 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[97])))
	at8 = m.Env.PyDict_SetItem(m, at5, at6, at7)
	a = m.M
	if !(DN <= at8) {
		n = 118
		o = DN
		p = q
		goto d
	}
	DO = 0
	jK = m.G1
	at9 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[1])))
	aua = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[98])))
	aub = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[99])))
	auc = m.Env.PyDict_SetItem(m, at9, aua, aub)
	a = m.M
	if !(DO <= auc) {
		n = 119
		o = DO
		p = q
		goto d
	}
	DP = 0
	jL = m.G1
	aud = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	aue = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[100])))
	auf = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[101])))
	aug = m.Env.PyDict_SetItem(m, aud, aue, auf)
	a = m.M
	if !(DP <= aug) {
		n = 120
		o = DP
		p = q
		goto d
	}
	DQ = 0
	jM = m.G1
	auh = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[1])))
	aui = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[102])))
	auj = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[103])))
	auk = m.Env.PyDict_SetItem(m, auh, aui, auj)
	a = m.M
	if !(DQ <= auk) {
		n = 121
		o = DQ
		p = q
		goto d
	}
	DR = 0
	jN = m.G1
	aul = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[1])))
	aum = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[104])))
	aun = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[105])))
	auo = m.Env.PyDict_SetItem(m, aul, aum, aun)
	a = m.M
	if !(DR <= auo) {
		n = 122
		o = DR
		p = q
		goto d
	}
	DS = 0
	jO = m.G1
	aup = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[1])))
	auq = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[106])))
	aur = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[107])))
	aus = m.Env.PyDict_SetItem(m, aup, auq, aur)
	a = m.M
	if !(DS <= aus) {
		n = 123
		o = DS
		p = q
		goto d
	}
	DT = 0
	jP = m.G1
	aut = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[1])))
	auu = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[108])))
	auv = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[109])))
	auw = m.Env.PyDict_SetItem(m, aut, auu, auv)
	a = m.M
	if !(DT <= auw) {
		n = 124
		o = DT
		p = q
		goto d
	}
	DU = 0
	jQ = m.G1
	aux = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[1])))
	auy = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[110])))
	auz = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[111])))
	auA = m.Env.PyDict_SetItem(m, aux, auy, auz)
	a = m.M
	if !(DU <= auA) {
		n = 125
		o = DU
		p = q
		goto d
	}
	DV = 0
	jR = m.G1
	auB = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[1])))
	auC = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[112])))
	auD = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[113])))
	auE = m.Env.PyDict_SetItem(m, auB, auC, auD)
	a = m.M
	if !(DV <= auE) {
		n = 126
		o = DV
		p = q
		goto d
	}
	DW = 0
	jS = m.G1
	auF = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[1])))
	auG = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[114])))
	auH = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[115])))
	auI = m.Env.PyDict_SetItem(m, auF, auG, auH)
	a = m.M
	if !(DW <= auI) {
		n = 127
		o = DW
		p = q
		goto d
	}
	DX = 0
	jT = m.G1
	auJ = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[1])))
	auK = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[116])))
	auL = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[117])))
	auM = m.Env.PyDict_SetItem(m, auJ, auK, auL)
	a = m.M
	if !(DX <= auM) {
		n = 128
		o = DX
		p = q
		goto d
	}
	DY = 0
	jU = m.G1
	auN = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[1])))
	auO = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[118])))
	auP = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[119])))
	auQ = m.Env.PyDict_SetItem(m, auN, auO, auP)
	a = m.M
	if !(DY <= auQ) {
		n = 129
		o = DY
		p = q
		goto d
	}
	DZ = 0
	jV = m.G1
	auR = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[1])))
	auS = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[120])))
	auT = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[121])))
	auU = m.Env.PyDict_SetItem(m, auR, auS, auT)
	a = m.M
	if !(DZ <= auU) {
		n = 130
		o = DZ
		p = q
		goto d
	}
	D0 = 0
	jW = m.G1
	auV = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[1])))
	auW = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[122])))
	auX = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[123])))
	auY = m.Env.PyDict_SetItem(m, auV, auW, auX)
	a = m.M
	if !(D0 <= auY) {
		n = 131
		o = D0
		p = q
		goto d
	}
	D1 = 0
	jX = m.G1
	auZ = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[1])))
	au0 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[124])))
	au1 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[125])))
	au2 = m.Env.PyDict_SetItem(m, auZ, au0, au1)
	a = m.M
	if !(D1 <= au2) {
		n = 132
		o = D1
		p = q
		goto d
	}
	D2 = 0
	jY = m.G1
	au3 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[1])))
	au4 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[126])))
	au5 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[127])))
	au6 = m.Env.PyDict_SetItem(m, au3, au4, au5)
	a = m.M
	if !(D2 <= au6) {
		n = 133
		o = D2
		p = q
		goto d
	}
	D3 = 0
	jZ = m.G1
	au7 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[1])))
	au8 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[128])))
	au9 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[129])))
	ava = m.Env.PyDict_SetItem(m, au7, au8, au9)
	a = m.M
	if !(D3 <= ava) {
		n = 134
		o = D3
		p = q
		goto d
	}
	D4 = 0
	j0 = m.G1
	avb = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[1])))
	avc = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[130])))
	avd = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[131])))
	ave = m.Env.PyDict_SetItem(m, avb, avc, avd)
	a = m.M
	if !(D4 <= ave) {
		n = 135
		o = D4
		p = q
		goto d
	}
	D5 = 0
	j1 = m.G1
	avf = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[1])))
	avg = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[132])))
	avh = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[133])))
	avi = m.Env.PyDict_SetItem(m, avf, avg, avh)
	a = m.M
	if !(D5 <= avi) {
		n = 136
		o = D5
		p = q
		goto d
	}
	D6 = 0
	j2 = m.G1
	avj = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[1])))
	avk = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[134])))
	avl = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[135])))
	avm = m.Env.PyDict_SetItem(m, avj, avk, avl)
	a = m.M
	if !(D6 <= avm) {
		n = 137
		o = D6
		p = q
		goto d
	}
	D7 = 0
	j3 = m.G1
	avn = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[1])))
	avo = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[136])))
	avp = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[137])))
	avq = m.Env.PyDict_SetItem(m, avn, avo, avp)
	a = m.M
	if !(D7 <= avq) {
		n = 138
		o = D7
		p = q
		goto d
	}
	D8 = 0
	j4 = m.G1
	avr = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[1])))
	avs = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[138])))
	avt = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[139])))
	avu = m.Env.PyDict_SetItem(m, avr, avs, avt)
	a = m.M
	if !(D8 <= avu) {
		n = 139
		o = D8
		p = q
		goto d
	}
	D9 = 0
	j5 = m.G1
	avv = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[1])))
	avw = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[140])))
	avx = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[141])))
	avy = m.Env.PyDict_SetItem(m, avv, avw, avx)
	a = m.M
	if !(D9 <= avy) {
		n = 140
		o = D9
		p = q
		goto d
	}
	Ea = 0
	j6 = m.G1
	avz = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	avA = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[142])))
	avB = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[143])))
	avC = m.Env.PyDict_SetItem(m, avz, avA, avB)
	a = m.M
	if !(Ea <= avC) {
		n = 141
		o = Ea
		p = q
		goto d
	}
	Eb = 0
	j7 = m.G1
	avD = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[1])))
	avE = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[144])))
	avF = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[145])))
	avG = m.Env.PyDict_SetItem(m, avD, avE, avF)
	a = m.M
	if !(Eb <= avG) {
		n = 142
		o = Eb
		p = q
		goto d
	}
	Ec = 0
	j8 = m.G1
	avH = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[1])))
	avI = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[146])))
	avJ = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[147])))
	avK = m.Env.PyDict_SetItem(m, avH, avI, avJ)
	a = m.M
	if !(Ec <= avK) {
		n = 143
		o = Ec
		p = q
		goto d
	}
	Ed = 0
	j9 = m.G1
	avL = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[1])))
	avM = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[148])))
	avN = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[149])))
	avO = m.Env.PyDict_SetItem(m, avL, avM, avN)
	a = m.M
	if !(Ed <= avO) {
		n = 145
		o = Ed
		p = q
		goto d
	}
	Ee = 0
	ka = m.G1
	avP = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[1])))
	avQ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[150])))
	avR = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[151])))
	avS = m.Env.PyDict_SetItem(m, avP, avQ, avR)
	a = m.M
	if !(Ee <= avS) {
		n = 146
		o = Ee
		p = q
		goto d
	}
	Ef = 0
	kb = m.G1
	avT = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[1])))
	avU = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[152])))
	avV = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[153])))
	avW = m.Env.PyDict_SetItem(m, avT, avU, avV)
	a = m.M
	if !(Ef <= avW) {
		n = 150
		o = Ef
		p = q
		goto d
	}
	Eg = 0
	kc = m.G1
	avX = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[1])))
	avY = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[154])))
	avZ = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[155])))
	av0 = m.Env.PyDict_SetItem(m, avX, avY, avZ)
	a = m.M
	if !(Eg <= av0) {
		n = 151
		o = Eg
		p = q
		goto d
	}
	Eh = 0
	kd = m.G1
	av1 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[1])))
	av2 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[156])))
	av3 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[157])))
	av4 = m.Env.PyDict_SetItem(m, av1, av2, av3)
	a = m.M
	if !(Eh <= av4) {
		n = 152
		o = Eh
		p = q
		goto d
	}
	Ei = 0
	ke = m.G1
	av5 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[1])))
	av6 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[158])))
	av7 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[159])))
	av8 = m.Env.PyDict_SetItem(m, av5, av6, av7)
	a = m.M
	if !(Ei <= av8) {
		n = 153
		o = Ei
		p = q
		goto d
	}
	Ej = 0
	kf = m.G1
	av9 = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[1])))
	awa = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[160])))
	awb = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[161])))
	awc = m.Env.PyDict_SetItem(m, av9, awa, awb)
	a = m.M
	if !(Ej <= awc) {
		n = 154
		o = Ej
		p = q
		goto d
	}
	Ek = 0
	kg = m.G1
	awd = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[1])))
	awe = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[162])))
	awf = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[163])))
	awg = m.Env.PyDict_SetItem(m, awd, awe, awf)
	a = m.M
	if !(Ek <= awg) {
		n = 155
		o = Ek
		p = q
		goto d
	}
	El = 0
	kh = m.G1
	awh = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[1])))
	awi = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[164])))
	awj = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[165])))
	awk = m.Env.PyDict_SetItem(m, awh, awi, awj)
	a = m.M
	if !(El <= awk) {
		n = 156
		o = El
		p = q
		goto d
	}
	Em = 0
	ki = m.G1
	awl = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[1])))
	awm = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[166])))
	awn = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[167])))
	awo = m.Env.PyDict_SetItem(m, awl, awm, awn)
	a = m.M
	if !(Em <= awo) {
		n = 157
		o = Em
		p = q
		goto d
	}
	En = 0
	kj = m.G1
	awp = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[1])))
	awq = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[168])))
	awr = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[169])))
	aws = m.Env.PyDict_SetItem(m, awp, awq, awr)
	a = m.M
	if !(En <= aws) {
		n = 158
		o = En
		p = q
		goto d
	}
	Eo = 0
	kk = m.G1
	awt = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[1])))
	awu = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[170])))
	awv = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[171])))
	aww = m.Env.PyDict_SetItem(m, awt, awu, awv)
	a = m.M
	if !(Eo <= aww) {
		n = 159
		o = Eo
		p = q
		goto d
	}
	Ep = 0
	kl = m.G1
	awx = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[1])))
	awy = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[172])))
	awz = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[173])))
	awA = m.Env.PyDict_SetItem(m, awx, awy, awz)
	a = m.M
	if !(Ep <= awA) {
		n = 160
		o = Ep
		p = q
		goto d
	}
	gd = 0
	km = m.G1
	awB = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[1])))
	awC = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[174])))
	awD = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[175])))
	awE = m.Env.PyDict_SetItem(m, awB, awC, awD)
	a = m.M
	if !(gd <= awE) {
		z = gd
		A = 161
		B = q
		goto h
	}
	awF = m.G1
	awG = *(*int32)(unsafe.Add(a, uint32(awF)+uint32(_consts[142])))
	Eq = Fn3367(m, awG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Eq
	Er = 163
	if Eq == 0 {
		r = gd
		s = Er
		t = q
		goto e
	}
	kn = 0
	awH = m.G1
	awI = *(*int32)(unsafe.Add(a, uint32(awH)+uint32(_consts[162])))
	a0 = Fn3367(m, awI)
	a = m.M
	if a0 == kn {
		c = gd
		d = Er
		e = kn
		f = kn
		g = q
		goto a
	}
	awJ = m.G1
	awK = *(*int32)(unsafe.Add(a, uint32(awJ)+uint32(_consts[164])))
	Es = Fn3367(m, awK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Es
	if Es == 0 {
		G = 0
		H = a0
		I = 163
		goto k
	}
	awL = m.G1
	awM = *(*int32)(unsafe.Add(a, uint32(awL)+uint32(_consts[166])))
	ko = Fn3367(m, awM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ko
	F = 1
	if ko == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	awN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = awN
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ko
	awO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = awO
	Et = Fn3365(m, b+80, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Et
	if Et == 0 {
		goto bn
	}
	kp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Eu = *(*int32)(unsafe.Add(a, uint32(kp)))
	if 1073741823 < Eu {
		goto bo
	}
	Ev = Eu + -1
	*(*int32)(unsafe.Add(a, uint32(kp))) = Ev
	if Ev != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, kp)
	a = m.M
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	Ew = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < Ew {
		goto bp
	}
	Ex = Ew + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = Ex
	if Ex != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bp:
	kq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ey = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < Ey {
		goto bq
	}
	Ez = Ey + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = Ez
	if Ez != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	kr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	EA = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < EA {
		goto br
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = EB
	if EB != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, kr)
	a = m.M
br:
	EC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = EC
	ED = m.G1
	awP = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[1])))
	awQ = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[176])))
	awR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	awS = m.Env.PyDict_SetItem(m, awP, awQ, awR)
	a = m.M
	if EC <= awS {
		goto lG
	}
	ks = 0
	c = ks
	d = 163
	e = ks
	f = ks
	g = F
	goto a
bn:
	an1 = 0
	c = a0
	d = 163
	e = an1
	f = an1
	g = F
	goto a
lG:
	kt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	EE = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < EE {
		goto bs
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = EF
	if EF != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
bs:
	ku = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ku
	kv = m.G1
	awT = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[1])))
	awU = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[177])))
	awV = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[178])))
	awW = m.Env.PyDict_SetItem(m, awT, awU, awV)
	a = m.M
	if !(ku <= awW) {
		n = 167
		o = ku
		p = F
		goto d
	}
	EG = 0
	kw = m.G1
	awX = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[1])))
	awY = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[179])))
	awZ = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[180])))
	aw0 = m.Env.PyDict_SetItem(m, awX, awY, awZ)
	a = m.M
	if !(EG <= aw0) {
		n = 168
		o = EG
		p = F
		goto d
	}
	EH = 0
	kx = m.G1
	aw1 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[1])))
	aw2 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[181])))
	aw3 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[182])))
	aw4 = m.Env.PyDict_SetItem(m, aw1, aw2, aw3)
	a = m.M
	if !(EH <= aw4) {
		n = 172
		o = EH
		p = F
		goto d
	}
	EI = 0
	ky = m.G1
	aw5 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[1])))
	aw6 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[183])))
	aw7 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[184])))
	aw8 = m.Env.PyDict_SetItem(m, aw5, aw6, aw7)
	a = m.M
	if !(EI <= aw8) {
		n = 173
		o = EI
		p = F
		goto d
	}
	EJ = 0
	kz = m.G1
	aw9 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[1])))
	axa = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[185])))
	axb = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[186])))
	axc = m.Env.PyDict_SetItem(m, aw9, axa, axb)
	a = m.M
	if !(EJ <= axc) {
		n = 174
		o = EJ
		p = F
		goto d
	}
	EK = 0
	kA = m.G1
	axd = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[1])))
	axe = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[187])))
	axf = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[188])))
	axg = m.Env.PyDict_SetItem(m, axd, axe, axf)
	a = m.M
	if !(EK <= axg) {
		n = 175
		o = EK
		p = F
		goto d
	}
	EL = 0
	kB = m.G1
	axh = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[1])))
	axi = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[189])))
	axj = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[190])))
	axk = m.Env.PyDict_SetItem(m, axh, axi, axj)
	a = m.M
	if !(EL <= axk) {
		n = 176
		o = EL
		p = F
		goto d
	}
	EM = 0
	kC = m.G1
	axl = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[1])))
	axm = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[191])))
	axn = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[192])))
	axo = m.Env.PyDict_SetItem(m, axl, axm, axn)
	a = m.M
	if !(EM <= axo) {
		n = 177
		o = EM
		p = F
		goto d
	}
	EN = 0
	kD = m.G1
	axp = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[1])))
	axq = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[193])))
	axr = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[194])))
	axs = m.Env.PyDict_SetItem(m, axp, axq, axr)
	a = m.M
	if !(EN <= axs) {
		n = 178
		o = EN
		p = F
		goto d
	}
	EO = 0
	kE = m.G1
	axt = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[1])))
	axu = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[195])))
	axv = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[196])))
	axw = m.Env.PyDict_SetItem(m, axt, axu, axv)
	a = m.M
	if !(EO <= axw) {
		n = 179
		o = EO
		p = F
		goto d
	}
	EP = 0
	kF = m.G1
	axx = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[1])))
	axy = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[197])))
	axz = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[198])))
	axA = m.Env.PyDict_SetItem(m, axx, axy, axz)
	a = m.M
	if !(EP <= axA) {
		n = 180
		o = EP
		p = F
		goto d
	}
	EQ = 0
	kG = m.G1
	axB = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[1])))
	axC = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[199])))
	axD = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[200])))
	axE = m.Env.PyDict_SetItem(m, axB, axC, axD)
	a = m.M
	if !(EQ <= axE) {
		n = 181
		o = EQ
		p = F
		goto d
	}
	ER = 0
	kH = m.G1
	axF = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[1])))
	axG = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[201])))
	axH = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[202])))
	axI = m.Env.PyDict_SetItem(m, axF, axG, axH)
	a = m.M
	if !(ER <= axI) {
		n = 185
		o = ER
		p = F
		goto d
	}
	ES = 0
	kI = m.G1
	axJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[1])))
	axK = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[203])))
	axL = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[204])))
	axM = m.Env.PyDict_SetItem(m, axJ, axK, axL)
	a = m.M
	if !(ES <= axM) {
		n = 186
		o = ES
		p = F
		goto d
	}
	ET = 0
	kJ = m.G1
	axN = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[1])))
	axO = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[205])))
	axP = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[206])))
	axQ = m.Env.PyDict_SetItem(m, axN, axO, axP)
	a = m.M
	if !(ET <= axQ) {
		n = 187
		o = ET
		p = F
		goto d
	}
	EU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = EU
	axR = m.G1
	axS = *(*int32)(unsafe.Add(a, uint32(axR)+uint32(_consts[42])))
	cO = Fn3367(m, axS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	if cO == 0 {
		j = EU
		k = 189
		goto c
	}
	axT = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(axT)+uint32(_consts[207])))
	axU = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	EW = *(*int32)(unsafe.Add(a, uint32(axU)+72))
	if EW == 0 {
		goto lH
	}
	axV = m.T0[EW].(func(*base.Module, int32, int32) int32)(m, cO, EV)
	a = m.M
	a1 = axV
lI:
	if a1 != 0 {
		goto lJ
	}
	n = 189
	o = 0
	p = 1
	goto d
lH:
	axW = m.Env.PyObject_GetAttr(m, cO, EV)
	a = m.M
	a1 = axW
	goto lI
lJ:
	kK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	EX = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < EX {
		goto bt
	}
	EY = EX + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = EY
	if EY != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
bt:
	EZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = EZ
	kL = Fn3378(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kL
	if kL == 0 {
		G = EZ
		H = a1
		I = 189
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kL
	axX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = axX
	axY = Fn3379(m, a1, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = axY
	axZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3355(m, axZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	kM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	E0 = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < E0 {
		goto bu
	}
	E1 = E0 + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = E1
	if E1 != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	E2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < E2 {
		goto bv
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = E3
	if E3 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
bv:
	w = 1
	ge = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ge == 0 {
		n = 189
		o = 0
		p = w
		goto d
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < E4 {
		goto bw
	}
	E5 = E4 + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = E5
	if E5 != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
bw:
	kN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kN
	kO = m.G1
	ax0 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[1])))
	ax1 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[208])))
	ax2 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[209])))
	ax3 = m.Env.PyDict_SetItem(m, ax0, ax1, ax2)
	a = m.M
	if !(kN <= ax3) {
		n = 194
		o = kN
		p = w
		goto d
	}
	E6 = 0
	kP = m.G1
	ax4 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[4])))
	E7 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[210])))
	ax5 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[58])))
	cP = Fn3375(m, E6, ax4, E7, E7, ax5, E6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cP
	if cP == 0 {
		kQ = 0
		c = kQ
		d = 197
		e = kQ
		f = kQ
		g = w
		goto a
	}
	ax6 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	ax7 = m.G9
	E8 = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[211])))
	Fa = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[212])))
	if ax6 != ax7 {
		goto lK
	}
	ax8 = m.Env.PyDict_SetItem(m, cP, Fa, E9)
	a = m.M
	Fb = ax8
lL:
	Fc = 0
	if Fc <= Fb {
		goto lM
	}
	n = 199
	o = Fc
	p = w
	goto d
lK:
	ax9 = m.Env.PyObject_SetItem(m, cP, Fa, E9)
	a = m.M
	Fb = ax9
	goto lL
lM:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aya = *(*int32)(unsafe.Add(a, uint32(kR)+4))
	ayb = m.G9
	Fd = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[213])))
	Ff = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[214])))
	if aya != ayb {
		goto lN
	}
	ayc = m.Env.PyDict_SetItem(m, kR, Ff, Fe)
	a = m.M
	Fg = ayc
lO:
	kS = 0
	if kS <= Fg {
		goto lP
	}
	n = 200
	o = kS
	p = w
	goto d
lN:
	ayd = m.Env.PyObject_SetItem(m, kR, Ff, Fe)
	a = m.M
	Fg = ayd
	goto lO
lP:
	cQ = m.G1
	aye = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[215])))
	ayf = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[58])))
	ayg = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[1])))
	ayh = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[216])))
	ai = Fn3377(m, cQ+779080, aye, ayf, ayg, ayh)
	a = m.M
	if ai == 0 {
		Fh = 0
		c = Fh
		d = 202
		e = kS
		f = Fh
		g = w
		goto a
	}
	ayi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ayj = *(*int32)(unsafe.Add(a, uint32(kT)+4))
	ayk = m.G9
	ayl = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(ayl)+uint32(_consts[65])))
	if ayj != ayk {
		goto lQ
	}
	aym = m.Env.PyDict_SetItem(m, kT, Fi, ai)
	a = m.M
	Fj = aym
lR:
	if 0 <= Fj {
		goto lS
	}
	Fk = 0
	c = ai
	d = 202
	e = Fk
	f = Fk
	g = w
	goto a
lQ:
	ayn = m.Env.PyObject_SetItem(m, kT, Fi, ai)
	a = m.M
	Fj = ayn
	goto lR
lS:
	Fl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Fl {
		goto bx
	}
	Fm = Fl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Fm
	if Fm != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bx:
	Fn = 206
	cR = m.G1
	ayo = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[217])))
	ayp = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[58])))
	ayq = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1])))
	ayr = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[218])))
	aj = Fn3377(m, cR+779096, ayo, ayp, ayq, ayr)
	a = m.M
	if aj == 0 {
		n = Fn
		o = 0
		p = w
		goto d
	}
	ays = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ayt = *(*int32)(unsafe.Add(a, uint32(kU)+4))
	ayu = m.G9
	ayv = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(ayv)+uint32(_consts[219])))
	if ayt != ayu {
		goto lT
	}
	ayw = m.Env.PyDict_SetItem(m, kU, Fo, aj)
	a = m.M
	Fp = ayw
lU:
	if 0 <= Fp {
		goto lV
	}
	r = aj
	s = Fn
	t = w
	goto e
lT:
	ayx = m.Env.PyObject_SetItem(m, kU, Fo, aj)
	a = m.M
	Fp = ayx
	goto lU
lV:
	Fq = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < Fq {
		goto by
	}
	Fr = Fq + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = Fr
	if Fr != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
by:
	Fs = 209
	cS = m.G1
	ayy = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[220])))
	ayz = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[58])))
	ayA = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	ayB = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[221])))
	ak = Fn3377(m, cS+779112, ayy, ayz, ayA, ayB)
	a = m.M
	if ak == 0 {
		af = Fs
		goto m
	}
	ayC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ayD = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	ayE = m.G9
	ayF = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(ayF)+uint32(_consts[222])))
	if ayD != ayE {
		goto lW
	}
	ayG = m.Env.PyDict_SetItem(m, kV, Ft, ak)
	a = m.M
	Fu = ayG
lX:
	if 0 <= Fu {
		goto lY
	}
	r = ak
	s = Fs
	t = w
	goto e
m:
	n = af
	o = 0
	p = w
	goto d
lW:
	ayH = m.Env.PyObject_SetItem(m, kV, Ft, ak)
	a = m.M
	Fu = ayH
	goto lX
lY:
	Fv = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < Fv {
		goto bz
	}
	Fw = Fv + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = Fw
	if Fw != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bz:
	Fx = 214
	cT = m.G1
	ayI = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[223])))
	ayJ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[58])))
	ayK = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[1])))
	ayL = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[224])))
	ab = Fn3377(m, cT+779128, ayI, ayJ, ayK, ayL)
	a = m.M
	if ab == 0 {
		af = Fx
		goto m
	}
	ayM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	ayN = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(ayN)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = kW
	Fy = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < Fy {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(kW))) = Fy + 1
lZ:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ayO = *(*int32)(unsafe.Add(a, uint32(kX)+4))
	ayP = m.G9
	ayQ = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(ayQ)+uint32(_consts[226])))
	if ayO != ayP {
		goto l0
	}
	ayR = m.Env.PyDict_SetItem(m, kX, Fz, ab)
	a = m.M
	FA = ayR
l1:
	if 0 <= FA {
		goto l2
	}
	r = ab
	s = Fx
	t = w
	goto e
l0:
	ayS = m.Env.PyObject_SetItem(m, kX, Fz, ab)
	a = m.M
	FA = ayS
	goto l1
l2:
	FB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < FB {
		goto bA
	}
	FC = FB + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = FC
	if FC != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
bA:
	FD = 238
	cU = m.G1
	ayT = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[227])))
	ayU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[58])))
	ayV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[1])))
	ayW = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[228])))
	al = Fn3377(m, cU+779144, ayT, ayU, ayV, ayW)
	a = m.M
	if al == 0 {
		af = FD
		goto m
	}
	ayX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ayY = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	ayZ = m.G9
	ay0 = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(ay0)+uint32(_consts[229])))
	if ayY != ayZ {
		goto l3
	}
	ay1 = m.Env.PyDict_SetItem(m, kY, FE, al)
	a = m.M
	FF = ay1
l4:
	if 0 <= FF {
		goto l5
	}
	r = al
	s = FD
	t = w
	goto e
l3:
	ay2 = m.Env.PyObject_SetItem(m, kY, FE, al)
	a = m.M
	FF = ay2
	goto l4
l5:
	FG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < FG {
		goto bB
	}
	FH = FG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = FH
	if FH != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bB:
	FI = 244
	cV = m.G1
	ay3 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[230])))
	ay4 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[58])))
	ay5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[1])))
	ay6 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[231])))
	am = Fn3377(m, cV+779160, ay3, ay4, ay5, ay6)
	a = m.M
	if am == 0 {
		af = FI
		goto m
	}
	ay7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ay8 = *(*int32)(unsafe.Add(a, uint32(kZ)+4))
	ay9 = m.G9
	aza = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(aza)+uint32(_consts[232])))
	if ay8 != ay9 {
		goto l6
	}
	azb = m.Env.PyDict_SetItem(m, kZ, FJ, am)
	a = m.M
	FK = azb
l7:
	if 0 <= FK {
		goto l8
	}
	r = am
	s = FI
	t = w
	goto e
l6:
	azc = m.Env.PyObject_SetItem(m, kZ, FJ, am)
	a = m.M
	FK = azc
	goto l7
l8:
	FL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < FL {
		goto bC
	}
	FM = FL + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = FM
	if FM != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bC:
	FN = m.G1
	azd = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[4])))
	aze = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[210])))
	azf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	azg = m.G8
	a2 = Fn3376(m, azg, aze, azd, azf)
	a = m.M
	if a2 == 0 {
		k0 = 0
		c = k0
		d = 197
		e = k0
		f = k0
		g = w
		goto a
	}
	azh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	FO = m.G1
	azi = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[1])))
	azj = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[210])))
	azk = m.Env.PyDict_SetItem(m, azi, azj, a2)
	a = m.M
	if !(0 <= azk) {
		FP = 0
		c = a2
		d = 197
		e = FP
		f = FP
		g = w
		goto a
	}
	FQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < FQ {
		goto bD
	}
	FR = FQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = FR
	if FR != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bD:
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	FS = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < FS {
		goto bE
	}
	FT = FS + -1
	*(*int32)(unsafe.Add(a, uint32(k1))) = FT
	if FT != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, k1)
	a = m.M
bE:
	k2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k2
	k3 = m.G1
	azl = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[4])))
	FU = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[233])))
	azm = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[58])))
	FV = Fn3375(m, k2, azl, FU, FU, azm, k2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = FV
	if FV != 0 {
		goto l9
	}
	anZ = 0
ma:
	an0 = 0
	c = anZ
	d = 260
	e = an0
	f = an0
	g = w
	goto a
l9:
	cW = m.G1
	azn = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[234])))
	azo = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[58])))
	azp = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[1])))
	azq = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[235])))
	ac = Fn3377(m, cW+779176, azn, azo, azp, azq)
	a = m.M
	if ac == 0 {
		k4 = 0
		c = k4
		d = 262
		e = k4
		f = k4
		g = w
		goto a
	}
	azr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	azs = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(azs)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = k5
	FW = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < FW {
		goto mb
	}
	*(*int32)(unsafe.Add(a, uint32(k5))) = FW + 1
mb:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	azt = *(*int32)(unsafe.Add(a, uint32(k6)+4))
	azu = m.G9
	azv = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(azv)+uint32(_consts[65])))
	if azt != azu {
		goto mc
	}
	azw = m.Env.PyDict_SetItem(m, k6, FX, ac)
	a = m.M
	FY = azw
md:
	if 0 <= FY {
		goto me
	}
	FZ = 0
	c = ac
	d = 262
	e = FZ
	f = FZ
	g = w
	goto a
mc:
	azx = m.Env.PyObject_SetItem(m, k6, FX, ac)
	a = m.M
	FY = azx
	goto md
me:
	F0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < F0 {
		goto bF
	}
	F1 = F0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = F1
	if F1 != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bF:
	F2 = 267
	cX = m.G1
	azy = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[237])))
	azz = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[58])))
	azA = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[1])))
	azB = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[238])))
	an = Fn3377(m, cX+779192, azy, azz, azA, azB)
	a = m.M
	if an == 0 {
		af = F2
		goto m
	}
	azC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	azD = *(*int32)(unsafe.Add(a, uint32(k7)+4))
	azE = m.G9
	azF = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(azF)+uint32(_consts[239])))
	if azD != azE {
		goto mf
	}
	azG = m.Env.PyDict_SetItem(m, k7, F3, an)
	a = m.M
	F4 = azG
mg:
	if 0 <= F4 {
		goto mh
	}
	r = an
	s = F2
	t = w
	goto e
mf:
	azH = m.Env.PyObject_SetItem(m, k7, F3, an)
	a = m.M
	F4 = azH
	goto mg
mh:
	F5 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < F5 {
		goto bG
	}
	F6 = F5 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = F6
	if F6 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bG:
	F7 = 284
	cY = m.G1
	azI = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[240])))
	azJ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[58])))
	azK = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[1])))
	azL = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[241])))
	ao = Fn3377(m, cY+779208, azI, azJ, azK, azL)
	a = m.M
	if ao == 0 {
		af = F7
		goto m
	}
	azM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	azN = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	azO = m.G9
	azP = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(azP)+uint32(_consts[242])))
	if azN != azO {
		goto mi
	}
	azQ = m.Env.PyDict_SetItem(m, k8, F8, ao)
	a = m.M
	F9 = azQ
mj:
	if 0 <= F9 {
		goto mk
	}
	r = ao
	s = F7
	t = w
	goto e
mi:
	azR = m.Env.PyObject_SetItem(m, k8, F8, ao)
	a = m.M
	F9 = azR
	goto mj
mk:
	Ga = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < Ga {
		goto bH
	}
	Gb = Ga + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = Gb
	if Gb != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bH:
	Gc = 297
	cZ = m.G1
	azS = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[243])))
	azT = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[58])))
	azU = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[1])))
	azV = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[244])))
	ap = Fn3377(m, cZ+779224, azS, azT, azU, azV)
	a = m.M
	if ap == 0 {
		af = Gc
		goto m
	}
	azW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	azX = *(*int32)(unsafe.Add(a, uint32(k9)+4))
	azY = m.G9
	azZ = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(azZ)+uint32(_consts[245])))
	if azX != azY {
		goto ml
	}
	az0 = m.Env.PyDict_SetItem(m, k9, Gd, ap)
	a = m.M
	Ge = az0
mm:
	if 0 <= Ge {
		goto mn
	}
	r = ap
	s = Gc
	t = w
	goto e
ml:
	az1 = m.Env.PyObject_SetItem(m, k9, Gd, ap)
	a = m.M
	Ge = az1
	goto mm
mn:
	Gf = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < Gf {
		goto bI
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = Gg
	if Gg != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
bI:
	Gh = 310
	c0 = m.G1
	az2 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[246])))
	az3 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[58])))
	az4 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[1])))
	az5 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[247])))
	aq = Fn3377(m, c0+779240, az2, az3, az4, az5)
	a = m.M
	if aq == 0 {
		af = Gh
		goto m
	}
	az6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(b)+52))
	az7 = *(*int32)(unsafe.Add(a, uint32(la)+4))
	az8 = m.G9
	az9 = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(az9)+uint32(_consts[248])))
	if az7 != az8 {
		goto mo
	}
	aAa = m.Env.PyDict_SetItem(m, la, Gi, aq)
	a = m.M
	Gj = aAa
mp:
	if 0 <= Gj {
		goto mq
	}
	r = aq
	s = Gh
	t = w
	goto e
mo:
	aAb = m.Env.PyObject_SetItem(m, la, Gi, aq)
	a = m.M
	Gj = aAb
	goto mp
mq:
	Gk = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < Gk {
		goto bJ
	}
	Gl = Gk + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = Gl
	if Gl != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
bJ:
	Gm = 319
	c1 = m.G1
	aAc = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[249])))
	aAd = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[58])))
	aAe = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[1])))
	aAf = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[250])))
	ar = Fn3377(m, c1+779256, aAc, aAd, aAe, aAf)
	a = m.M
	if ar == 0 {
		af = Gm
		goto m
	}
	aAg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aAh = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	aAi = m.G9
	aAj = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(aAj)+uint32(_consts[251])))
	if aAh != aAi {
		goto mr
	}
	aAk = m.Env.PyDict_SetItem(m, lb, Gn, ar)
	a = m.M
	Go = aAk
ms:
	if 0 <= Go {
		goto mt
	}
	r = ar
	s = Gm
	t = w
	goto e
mr:
	aAl = m.Env.PyObject_SetItem(m, lb, Gn, ar)
	a = m.M
	Go = aAl
	goto ms
mt:
	Gp = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < Gp {
		goto bK
	}
	Gq = Gp + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = Gq
	if Gq != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bK:
	Gr = m.G1
	aAm = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[4])))
	aAn = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[233])))
	aAo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aAp = m.G8
	a3 = Fn3376(m, aAp, aAn, aAm, aAo)
	a = m.M
	if a3 == 0 {
		lc = 0
		c = lc
		d = 260
		e = lc
		f = lc
		g = w
		goto a
	}
	aAq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	Gs = m.G1
	aAr = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[1])))
	aAs = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[233])))
	aAt = m.Env.PyDict_SetItem(m, aAr, aAs, a3)
	a = m.M
	if !(0 <= aAt) {
		anZ = a3
		goto ma
	}
	Gt = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Gt {
		goto bL
	}
	Gu = Gt + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Gu
	if Gu != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bL:
	ld = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gv = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < Gv {
		goto bM
	}
	Gw = Gv + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = Gw
	if Gw != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
bM:
	Gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Gx
	c2 = m.G1
	aAu = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[252])))
	aAv = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[58])))
	aAw = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[1])))
	aAx = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[253])))
	le = Fn3377(m, c2+779272, aAu, aAv, aAw, aAx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = le
	if le == Gx {
		goto bN
	}
	aAy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, le)
	a = m.M
	Gy = m.G1
	aAz = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[1])))
	aAA = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[252])))
	aAB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aAC = m.Env.PyDict_SetItem(m, aAz, aAA, aAB)
	a = m.M
	if aAC < 0 {
		goto bN
	}
	lf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Gz = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < Gz {
		goto bO
	}
	GA = Gz + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = GA
	if GA != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
bO:
	GB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GB
	c3 = m.G1
	aAD = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[254])))
	aAE = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[58])))
	aAF = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1])))
	aAG = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[255])))
	lg = Fn3377(m, c3+779288, aAD, aAE, aAF, aAG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lg
	if lg == GB {
		goto bP
	}
	aAH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lg)
	a = m.M
	GC = m.G1
	aAI = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[1])))
	aAJ = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[254])))
	aAK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aAL = m.Env.PyDict_SetItem(m, aAI, aAJ, aAK)
	a = m.M
	if aAL < 0 {
		goto bP
	}
	lh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GD = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < GD {
		goto bQ
	}
	GE = GD + -1
	*(*int32)(unsafe.Add(a, uint32(lh))) = GE
	if GE != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
bQ:
	GF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GF
	c4 = m.G1
	aAM = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[256])))
	aAN = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[58])))
	aAO = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[1])))
	aAP = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[257])))
	li = Fn3377(m, c4+779304, aAM, aAN, aAO, aAP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = li
	if li == GF {
		goto bR
	}
	aAQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, li)
	a = m.M
	GG = m.G1
	aAR = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[1])))
	aAS = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[256])))
	aAT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aAU = m.Env.PyDict_SetItem(m, aAR, aAS, aAT)
	a = m.M
	if aAU < 0 {
		goto bR
	}
	lj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GH = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < GH {
		goto bS
	}
	GI = GH + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = GI
	if GI != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
bS:
	GJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GJ
	c5 = m.G1
	aAV = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[258])))
	aAW = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[58])))
	aAX = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[1])))
	aAY = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[259])))
	lk = Fn3377(m, c5+779320, aAV, aAW, aAX, aAY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lk
	if lk == GJ {
		goto bT
	}
	aAZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lk)
	a = m.M
	GK = m.G1
	aA0 = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[1])))
	aA1 = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[258])))
	aA2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aA3 = m.Env.PyDict_SetItem(m, aA0, aA1, aA2)
	a = m.M
	if aA3 < 0 {
		goto bT
	}
	ll = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GL = *(*int32)(unsafe.Add(a, uint32(ll)))
	if 1073741823 < GL {
		goto bU
	}
	GM = GL + -1
	*(*int32)(unsafe.Add(a, uint32(ll))) = GM
	if GM != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, ll)
	a = m.M
bU:
	GN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GN
	c6 = m.G1
	aA4 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[260])))
	aA5 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[58])))
	aA6 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[1])))
	aA7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[261])))
	lm = Fn3377(m, c6+779336, aA4, aA5, aA6, aA7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lm
	if lm == GN {
		goto bV
	}
	aA8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lm)
	a = m.M
	GO = m.G1
	aA9 = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[1])))
	aBa = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[260])))
	aBb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aBc = m.Env.PyDict_SetItem(m, aA9, aBa, aBb)
	a = m.M
	if aBc < 0 {
		goto bV
	}
	ln = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GP = *(*int32)(unsafe.Add(a, uint32(ln)))
	if 1073741823 < GP {
		goto bW
	}
	GQ = GP + -1
	*(*int32)(unsafe.Add(a, uint32(ln))) = GQ
	if GQ != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, ln)
	a = m.M
bW:
	GR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GR
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aBd = m.G1
	aBe = *(*int32)(unsafe.Add(a, uint32(aBd)+uint32(_consts[262])))
	lo = Fn3379(m, aBe, b+84, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lo
	if lo == GR {
		goto bX
	}
	GS = m.G1
	aBf = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[1])))
	aBg = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[263])))
	aBh = m.Env.PyDict_SetItem(m, aBf, aBg, lo)
	a = m.M
	if aBh < 0 {
		goto bX
	}
	lp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	GT = *(*int32)(unsafe.Add(a, uint32(lp)))
	if 1073741823 < GT {
		goto bY
	}
	GU = GT + -1
	*(*int32)(unsafe.Add(a, uint32(lp))) = GU
	if GU != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, lp)
	a = m.M
bY:
	lq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lq
	lr = m.G1
	aBi = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[4])))
	GV = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[264])))
	aBj = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[58])))
	GW = Fn3375(m, lq, aBi, GV, GV, aBj, lq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GW
	if GW != 0 {
		goto mu
	}
	y9 = 0
	za = w
bZ:
	anY = 0
	c = y9
	d = 434
	e = anY
	f = anY
	g = za
	goto a
bN:
	zg = 0
	c = zg
	d = 331
	e = zg
	f = zg
	g = w
	goto a
bP:
	zf = 0
	c = zf
	d = 336
	e = zf
	f = zf
	g = w
	goto a
bR:
	ze = 0
	c = ze
	d = 372
	e = ze
	f = ze
	g = w
	goto a
bT:
	zd = 0
	c = zd
	d = 402
	e = zd
	f = zd
	g = w
	goto a
bV:
	zc = 0
	c = zc
	d = 422
	e = zc
	f = zc
	g = w
	goto a
bX:
	zb = 0
	c = zb
	d = 430
	e = zb
	f = zb
	g = w
	goto a
mu:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		ls = 0
		c = ls
		d = 436
		e = ls
		f = ls
		g = w
		goto a
	}
	aBk = m.G1
	aBl = *(*int32)(unsafe.Add(a, uint32(aBk)+uint32(_consts[265])))
	aBm = m.G22
	aBn = m.Env.PyDict_SetItem(m, S, aBl, aBm)
	a = m.M
	if aBn < 0 {
		goto b0
	}
	aBo = m.G1
	aBp = *(*int32)(unsafe.Add(a, uint32(aBo)+uint32(_consts[266])))
	aBq = m.G5
	aBr = m.Env.PyDict_SetItem(m, S, aBp, aBq)
	a = m.M
	if aBr < 0 {
		goto b0
	}
	c7 = m.G1
	aBs = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[267])))
	aBt = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[58])))
	aBu = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[1])))
	aBv = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[268])))
	lt = Fn3377(m, c7+779352, aBs, aBt, aBu, aBv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lt
	if lt != 0 {
		goto mv
	}
	G = 0
	H = S
	I = 436
	goto k
b0:
	anX = 0
	c = S
	d = 436
	e = anX
	f = anX
	g = w
	goto a
mv:
	aBw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lt)
	a = m.M
	aBx = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lu = *(*int32)(unsafe.Add(a, uint32(aBx)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(GX)+64)) = lu
	GY = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < GY {
		GZ = GX
		goto mw
	}
	*(*int32)(unsafe.Add(a, uint32(lu))) = GY + 1
	aBy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	GZ = aBy
mw:
	*(*int32)(unsafe.Add(a, uint32(GZ)+68)) = S
	c8 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < c8 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c8 + 1
	if c8 == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = c8
	if c8 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
T:
	lv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aBz = *(*int32)(unsafe.Add(a, uint32(lv)+4))
	aBA = m.G9
	aBB = m.G1
	G2 = *(*int32)(unsafe.Add(a, uint32(aBB)+uint32(_consts[65])))
	G4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aBz != aBA {
		goto mx
	}
	aBC = m.Env.PyDict_SetItem(m, lv, G2, G4)
	a = m.M
	Ha = aBC
my:
	Hb = 0
	if Hb <= Ha {
		goto mz
	}
	n = 436
	o = Hb
	p = 1
	goto d
mx:
	aBD = m.Env.PyObject_SetItem(m, lv, G2, G4)
	a = m.M
	Ha = aBD
	goto my
mz:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Hc = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < Hc {
		goto b1
	}
	Hd = Hc + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = Hd
	if Hd != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
b1:
	He = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = He
	c9 = m.G1
	aBE = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[269])))
	aBF = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[58])))
	aBG = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	aBH = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[270])))
	lx = Fn3377(m, c9+779368, aBE, aBF, aBG, aBH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lx
	if lx == 0 {
		j = He
		k = 493
		goto c
	}
	aBI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lx)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aBJ = *(*int32)(unsafe.Add(a, uint32(ly)+4))
	aBK = m.G9
	aBL = m.G1
	Hf = *(*int32)(unsafe.Add(a, uint32(aBL)+uint32(_consts[271])))
	Hg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aBJ != aBK {
		goto mA
	}
	aBM = m.Env.PyDict_SetItem(m, ly, Hf, Hg)
	a = m.M
	Hh = aBM
mB:
	Hi = 0
	if Hi <= Hh {
		goto mC
	}
	n = 493
	o = Hi
	p = 1
	goto d
mA:
	aBN = m.Env.PyObject_SetItem(m, ly, Hf, Hg)
	a = m.M
	Hh = aBN
	goto mB
mC:
	lz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Hj = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < Hj {
		goto b2
	}
	Hk = Hj + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = Hk
	if Hk != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
b2:
	Hl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Hl
	da = m.G1
	aBO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[272])))
	aBP = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[58])))
	aBQ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	aBR = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[273])))
	lA = Fn3377(m, da+779384, aBO, aBP, aBQ, aBR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lA
	if lA == 0 {
		j = Hl
		k = 503
		goto c
	}
	aBS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lA)
	a = m.M
	lB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aBT = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	aBU = m.G9
	aBV = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(aBV)+uint32(_consts[39])))
	Hn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aBT != aBU {
		goto mD
	}
	aBW = m.Env.PyDict_SetItem(m, lB, Hm, Hn)
	a = m.M
	Ho = aBW
mE:
	Hp = 0
	if Hp <= Ho {
		goto mF
	}
	n = 503
	o = Hp
	p = 1
	goto d
mD:
	aBX = m.Env.PyObject_SetItem(m, lB, Hm, Hn)
	a = m.M
	Ho = aBX
	goto mE
mF:
	lC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Hq = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < Hq {
		goto b3
	}
	Hr = Hq + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = Hr
	if Hr != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
b3:
	Hs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Hs
	db = m.G1
	aBY = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[274])))
	aBZ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[58])))
	aB0 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[1])))
	aB1 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[275])))
	lD = Fn3377(m, db+779400, aBY, aBZ, aB0, aB1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lD
	if lD == 0 {
		j = Hs
		k = 518
		goto c
	}
	aB2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lD)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aB3 = *(*int32)(unsafe.Add(a, uint32(lE)+4))
	aB4 = m.G9
	aB5 = m.G1
	Ht = *(*int32)(unsafe.Add(a, uint32(aB5)+uint32(_consts[276])))
	Hu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB3 != aB4 {
		goto mG
	}
	aB6 = m.Env.PyDict_SetItem(m, lE, Ht, Hu)
	a = m.M
	Hv = aB6
mH:
	Hw = 0
	if Hw <= Hv {
		goto mI
	}
	n = 518
	o = Hw
	p = 1
	goto d
mG:
	aB7 = m.Env.PyObject_SetItem(m, lE, Ht, Hu)
	a = m.M
	Hv = aB7
	goto mH
mI:
	lF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Hx = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < Hx {
		goto b4
	}
	Hy = Hx + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = Hy
	if Hy != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
b4:
	Hz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Hz
	dc = m.G1
	aB8 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[277])))
	aB9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[58])))
	aCa = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1])))
	aCb = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[278])))
	lG = Fn3377(m, dc+779416, aB8, aB9, aCa, aCb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lG
	if lG == 0 {
		j = Hz
		k = 541
		goto c
	}
	aCc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lG)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aCd = *(*int32)(unsafe.Add(a, uint32(lH)+4))
	aCe = m.G9
	aCf = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(aCf)+uint32(_consts[279])))
	HB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aCd != aCe {
		goto mJ
	}
	aCg = m.Env.PyDict_SetItem(m, lH, HA, HB)
	a = m.M
	HC = aCg
mK:
	HD = 0
	if HD <= HC {
		goto mL
	}
	n = 541
	o = HD
	p = 1
	goto d
mJ:
	aCh = m.Env.PyObject_SetItem(m, lH, HA, HB)
	a = m.M
	HC = aCh
	goto mK
mL:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	HE = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < HE {
		goto b5
	}
	HF = HE + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = HF
	if HF != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
b5:
	HG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = HG
	dd = m.G1
	aCi = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[280])))
	aCj = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[58])))
	aCk = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	aCl = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[281])))
	lJ = Fn3377(m, dd+779432, aCi, aCj, aCk, aCl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lJ
	if lJ == 0 {
		j = HG
		k = 553
		goto c
	}
	aCm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lJ)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aCn = *(*int32)(unsafe.Add(a, uint32(lK)+4))
	aCo = m.G9
	aCp = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(aCp)+uint32(_consts[282])))
	HI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aCn != aCo {
		goto mM
	}
	aCq = m.Env.PyDict_SetItem(m, lK, HH, HI)
	a = m.M
	HJ = aCq
mN:
	HK = 0
	if HK <= HJ {
		goto mO
	}
	n = 553
	o = HK
	p = 1
	goto d
mM:
	aCr = m.Env.PyObject_SetItem(m, lK, HH, HI)
	a = m.M
	HJ = aCr
	goto mN
mO:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	HL = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < HL {
		goto b6
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = HM
	if HM != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
b6:
	HN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = HN
	de = m.G1
	aCs = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[283])))
	aCt = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[58])))
	aCu = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[1])))
	aCv = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[284])))
	lM = Fn3377(m, de+779448, aCs, aCt, aCu, aCv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lM
	if lM == 0 {
		j = HN
		k = 562
		goto c
	}
	aCw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lM)
	a = m.M
	aCx = m.G1
	aCy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lN = *(*int32)(unsafe.Add(a, uint32(aCx)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(aCy)+64)) = lN
	HO = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < HO {
		goto mP
	}
	*(*int32)(unsafe.Add(a, uint32(lN))) = HO + 1
mP:
	lO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aCz = *(*int32)(unsafe.Add(a, uint32(lO)+4))
	aCA = m.G9
	aCB = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(aCB)+uint32(_consts[286])))
	HQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aCz != aCA {
		goto mQ
	}
	aCC = m.Env.PyDict_SetItem(m, lO, HP, HQ)
	a = m.M
	HR = aCC
mR:
	HS = 0
	if HS <= HR {
		goto mS
	}
	n = 562
	o = HS
	p = 1
	goto d
mQ:
	aCD = m.Env.PyObject_SetItem(m, lO, HP, HQ)
	a = m.M
	HR = aCD
	goto mR
mS:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	HT = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < HT {
		goto b7
	}
	HU = HT + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = HU
	if HU != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
b7:
	HV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = HV
	df = m.G1
	aCE = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[287])))
	aCF = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[58])))
	aCG = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	aCH = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[288])))
	lQ = Fn3377(m, df+779464, aCE, aCF, aCG, aCH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lQ
	if lQ == 0 {
		j = HV
		k = 636
		goto c
	}
	aCI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lQ)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aCJ = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	aCK = m.G9
	aCL = m.G1
	HW = *(*int32)(unsafe.Add(a, uint32(aCL)+uint32(_consts[289])))
	HX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aCJ != aCK {
		goto mT
	}
	aCM = m.Env.PyDict_SetItem(m, lR, HW, HX)
	a = m.M
	HY = aCM
mU:
	HZ = 0
	if HZ <= HY {
		goto mV
	}
	n = 636
	o = HZ
	p = 1
	goto d
mT:
	aCN = m.Env.PyObject_SetItem(m, lR, HW, HX)
	a = m.M
	HY = aCN
	goto mU
mV:
	lS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H0 = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < H0 {
		goto b8
	}
	H1 = H0 + -1
	*(*int32)(unsafe.Add(a, uint32(lS))) = H1
	if H1 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
b8:
	H2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H2
	dg = m.G1
	aCO = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[290])))
	aCP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[58])))
	aCQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[1])))
	aCR = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[291])))
	lT = Fn3377(m, dg+779480, aCO, aCP, aCQ, aCR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lT
	if lT == 0 {
		j = H2
		k = 640
		goto c
	}
	aCS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lT)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aCT = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	aCU = m.G9
	aCV = m.G1
	H3 = *(*int32)(unsafe.Add(a, uint32(aCV)+uint32(_consts[292])))
	H4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aCT != aCU {
		goto mW
	}
	aCW = m.Env.PyDict_SetItem(m, lU, H3, H4)
	a = m.M
	H5 = aCW
mX:
	H6 = 0
	if H6 <= H5 {
		goto mY
	}
	C = 640
	D = H6
	E = 1
i:
	anV = 0
	c = anV
	d = C
	e = anV
	f = D
	g = E
	goto a
mW:
	aCX = m.Env.PyObject_SetItem(m, lU, H3, H4)
	a = m.M
	H5 = aCX
	goto mX
U:
	anW = 0
	c = y8
	d = 652
	e = anW
	f = anW
	g = l
	goto a
mY:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H7 = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < H7 {
		goto b9
	}
	H8 = H7 + -1
	*(*int32)(unsafe.Add(a, uint32(lV))) = H8
	if H8 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, lV)
	a = m.M
b9:
	H9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H9
	lW = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lW
	if lW == 0 {
		j = H9
		k = 652
		goto c
	}
	l = 1
	aCY = m.G1
	aCZ = *(*int32)(unsafe.Add(a, uint32(aCY)+uint32(_consts[293])))
	aC0 = m.G5
	aC1 = m.Env.PyDict_SetItem(m, lW, aCZ, aC0)
	a = m.M
	if !(0 <= aC1) {
		y8 = 0
		goto U
	}
	dh = m.G1
	aC2 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[294])))
	aC3 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[58])))
	aC4 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[1])))
	aC5 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[295])))
	T = Fn3377(m, dh+779496, aC2, aC3, aC4, aC5)
	a = m.M
	if T == 0 {
		y8 = 0
		goto U
	}
	aC6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	aC7 = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(aC7)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = lX
	Ia = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < Ia {
		goto mZ
	}
	*(*int32)(unsafe.Add(a, uint32(lX))) = Ia + 1
mZ:
	lY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = lY
	Ib = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < Ib {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(lY))) = Ib + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ic = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < Ic {
		goto V
	}
	Id = Ic + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = Id
	if Id != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	l1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aC8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC9 = m.G9
	aDa = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(aDa)+uint32(_consts[297])))
	if aC8 != aC9 {
		goto m0
	}
	aDb = m.Env.PyDict_SetItem(m, l1, Ie, T)
	a = m.M
	If = aDb
m1:
	if 0 <= If {
		goto m2
	}
	y8 = T
	goto U
m0:
	aDc = m.Env.PyObject_SetItem(m, l1, Ie, T)
	a = m.M
	If = aDc
	goto m1
m2:
	Ig = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < Ig {
		goto ca
	}
	Ih = Ig + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = Ih
	if Ih != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ca:
	Ii = 809
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		u = Ii
		v = l
		goto f
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDd = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aDe = m.G9
	aDf = m.G1
	Ij = *(*int32)(unsafe.Add(a, uint32(aDf)+uint32(_consts[298])))
	if aDd != aDe {
		goto m3
	}
	aDg = m.Env.PyDict_SetItem(m, l2, Ij, a4)
	a = m.M
	Ik = aDg
m4:
	if 0 <= Ik {
		goto m5
	}
	r = a4
	s = Ii
	t = l
	goto e
f:
	C = u
	D = 0
	E = v
	goto i
m3:
	aDh = m.Env.PyObject_SetItem(m, l2, Ij, a4)
	a = m.M
	Ik = aDh
	goto m4
m5:
	Il = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Il {
		goto cb
	}
	Im = Il + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Im
	if Im != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cb:
	In = 811
	di = m.G1
	aDi = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[299])))
	aDj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[58])))
	aDk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[1])))
	aDl = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[300])))
	as = Fn3377(m, di+779512, aDi, aDj, aDk, aDl)
	a = m.M
	if as == 0 {
		u = In
		v = l
		goto f
	}
	aDm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDn = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aDo = m.G9
	aDp = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(aDp)+uint32(_consts[301])))
	if aDn != aDo {
		goto m6
	}
	aDq = m.Env.PyDict_SetItem(m, l3, Io, as)
	a = m.M
	Ip = aDq
m7:
	if 0 <= Ip {
		goto m8
	}
	r = as
	s = In
	t = l
	goto e
m6:
	aDr = m.Env.PyObject_SetItem(m, l3, Io, as)
	a = m.M
	Ip = aDr
	goto m7
m8:
	Iq = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Iq {
		goto cc
	}
	Ir = Iq + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = Ir
	if Ir != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cc:
	aDs = m.G1
	aDt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDu = *(*int32)(unsafe.Add(a, uint32(aDs)+uint32(_consts[301])))
	Is = m.Env.PyObject_GetItem(m, aDt, aDu)
	a = m.M
	if Is != 0 {
		a5 = Is
		goto cd
	}
	aDv = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aDw = *(*int32)(unsafe.Add(a, uint32(aDv)+uint32(_consts[301])))
	It = Fn3367(m, aDw)
	a = m.M
	if It != 0 {
		a5 = It
		goto cd
	}
	u = 813
	v = l
	goto f
cd:
	aDx = m.G1
	aDy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDz = *(*int32)(unsafe.Add(a, uint32(aDx)+uint32(_consts[298])))
	l4 = m.Env.PyObject_GetItem(m, aDy, aDz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	if l4 != 0 {
		Iu = l4
		goto ce
	}
	aDA = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aDB = *(*int32)(unsafe.Add(a, uint32(aDA)+uint32(_consts[298])))
	l5 = Fn3367(m, aDB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	if l5 != 0 {
		Iu = l5
		goto ce
	}
	G = 0
	H = a5
	I = 813
	goto k
ce:
	Iv = 0
	aDC = m.G5
	aDD = *(*int32)(unsafe.Add(a, uint32(aDC)+4))
	aDE = m.Env.PyObject_SetItem(m, Iu, aDD, a5)
	a = m.M
	if Iv <= aDE {
		goto m9
	}
	aP = 813
	aQ = Iv
	aR = l
	aS = a5
p:
	c = aS
	d = aP
	e = 0
	f = aQ
	g = aR
	goto a
m9:
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Iw = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < Iw {
		goto cf
	}
	Ix = Iw + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = Ix
	if Ix != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Iy = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Iy {
		goto cg
	}
	Iz = Iy + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = Iz
	if Iz != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cg:
	dj = m.G1
	aDF = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[302])))
	aDG = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[58])))
	aDH = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	aDI = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[303])))
	at = Fn3377(m, dj+779528, aDF, aDG, aDH, aDI)
	a = m.M
	if at == 0 {
		l7 = 0
		c = l7
		d = 815
		e = l7
		f = l7
		g = l
		goto a
	}
	aDJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDK = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	aDL = m.G9
	aDM = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(aDM)+uint32(_consts[304])))
	if aDK != aDL {
		goto na
	}
	aDN = m.Env.PyDict_SetItem(m, l8, IA, at)
	a = m.M
	IB = aDN
nb:
	if 0 <= IB {
		goto nc
	}
	IC = 0
	c = at
	d = 815
	e = IC
	f = IC
	g = l
	goto a
na:
	aDO = m.Env.PyObject_SetItem(m, l8, IA, at)
	a = m.M
	IB = aDO
	goto nb
nc:
	ID = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ID {
		goto ch
	}
	IE = ID + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = IE
	if IE != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ch:
	aDP = m.G1
	aDQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDR = *(*int32)(unsafe.Add(a, uint32(aDP)+uint32(_consts[304])))
	IF = m.Env.PyObject_GetItem(m, aDQ, aDR)
	a = m.M
	if IF != 0 {
		a6 = IF
		goto ci
	}
	aDS = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aDT = *(*int32)(unsafe.Add(a, uint32(aDS)+uint32(_consts[304])))
	IG = Fn3367(m, aDT)
	a = m.M
	if IG != 0 {
		a6 = IG
		goto ci
	}
	u = 820
	v = l
	goto f
ci:
	aDU = m.G1
	aDV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDW = *(*int32)(unsafe.Add(a, uint32(aDU)+uint32(_consts[298])))
	l9 = m.Env.PyObject_GetItem(m, aDV, aDW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l9
	if l9 != 0 {
		IH = l9
		goto cj
	}
	aDX = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aDY = *(*int32)(unsafe.Add(a, uint32(aDX)+uint32(_consts[298])))
	ma = Fn3367(m, aDY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ma
	if ma != 0 {
		IH = ma
		goto cj
	}
	G = 0
	H = a6
	I = 820
	goto k
cj:
	II = 0
	aDZ = m.G42
	aD0 = m.Env.PyObject_SetItem(m, IH, aDZ, a6)
	a = m.M
	if !(II <= aD0) {
		aP = 820
		aQ = II
		aR = l
		aS = a6
		goto p
	}
	mb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	IJ = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 1073741823 < IJ {
		goto ck
	}
	IK = IJ + -1
	*(*int32)(unsafe.Add(a, uint32(mb))) = IK
	if IK != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, mb)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	IL = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < IL {
		goto cl
	}
	IM = IL + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = IM
	if IM != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cl:
	dk = m.G1
	aD1 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[305])))
	aD2 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[58])))
	aD3 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[1])))
	aD4 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[306])))
	au = Fn3377(m, dk+779544, aD1, aD2, aD3, aD4)
	a = m.M
	if au == 0 {
		mc = 0
		c = mc
		d = 822
		e = mc
		f = mc
		g = l
		goto a
	}
	aD5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aD6 = *(*int32)(unsafe.Add(a, uint32(md)+4))
	aD7 = m.G9
	aD8 = m.G1
	IN = *(*int32)(unsafe.Add(a, uint32(aD8)+uint32(_consts[307])))
	if aD6 != aD7 {
		goto nd
	}
	aD9 = m.Env.PyDict_SetItem(m, md, IN, au)
	a = m.M
	IO = aD9
ne:
	if 0 <= IO {
		goto nf
	}
	IP = 0
	c = au
	d = 822
	e = IP
	f = IP
	g = l
	goto a
nd:
	aEa = m.Env.PyObject_SetItem(m, md, IN, au)
	a = m.M
	IO = aEa
	goto ne
nf:
	IQ = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < IQ {
		goto cm
	}
	IR = IQ + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = IR
	if IR != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cm:
	aEb = m.G1
	aEc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEd = *(*int32)(unsafe.Add(a, uint32(aEb)+uint32(_consts[307])))
	IS = m.Env.PyObject_GetItem(m, aEc, aEd)
	a = m.M
	if IS != 0 {
		a7 = IS
		goto cn
	}
	aEe = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aEf = *(*int32)(unsafe.Add(a, uint32(aEe)+uint32(_consts[307])))
	IT = Fn3367(m, aEf)
	a = m.M
	if IT != 0 {
		a7 = IT
		goto cn
	}
	u = 851
	v = l
	goto f
cn:
	aEg = m.G1
	aEh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEi = *(*int32)(unsafe.Add(a, uint32(aEg)+uint32(_consts[298])))
	me = m.Env.PyObject_GetItem(m, aEh, aEi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = me
	if me != 0 {
		IU = me
		goto co
	}
	aEj = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aEk = *(*int32)(unsafe.Add(a, uint32(aEj)+uint32(_consts[298])))
	mf = Fn3367(m, aEk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mf
	if mf != 0 {
		IU = mf
		goto co
	}
	G = 0
	H = a7
	I = 851
	goto k
co:
	IV = 0
	aEl = m.G24
	aEm = m.Env.PyObject_SetItem(m, IU, aEl, a7)
	a = m.M
	if !(IV <= aEm) {
		aP = 851
		aQ = IV
		aR = l
		aS = a7
		goto p
	}
	mg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	IW = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < IW {
		goto cp
	}
	IX = IW + -1
	*(*int32)(unsafe.Add(a, uint32(mg))) = IX
	if IX != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, mg)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	IY = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < IY {
		goto cq
	}
	IZ = IY + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = IZ
	if IZ != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cq:
	dl = m.G1
	aEn = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[308])))
	aEo = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[58])))
	aEp = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	aEq = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[309])))
	av = Fn3377(m, dl+779560, aEn, aEo, aEp, aEq)
	a = m.M
	if av == 0 {
		mh = 0
		c = mh
		d = 853
		e = mh
		f = mh
		g = l
		goto a
	}
	aEr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEs = *(*int32)(unsafe.Add(a, uint32(mi)+4))
	aEt = m.G9
	aEu = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(aEu)+uint32(_consts[310])))
	if aEs != aEt {
		goto ng
	}
	aEv = m.Env.PyDict_SetItem(m, mi, I0, av)
	a = m.M
	I1 = aEv
nh:
	if 0 <= I1 {
		goto ni
	}
	I2 = 0
	c = av
	d = 853
	e = I2
	f = I2
	g = l
	goto a
ng:
	aEw = m.Env.PyObject_SetItem(m, mi, I0, av)
	a = m.M
	I1 = aEw
	goto nh
ni:
	I3 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < I3 {
		goto cr
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = I4
	if I4 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cr:
	aEx = m.G1
	aEy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEz = *(*int32)(unsafe.Add(a, uint32(aEx)+uint32(_consts[310])))
	I5 = m.Env.PyObject_GetItem(m, aEy, aEz)
	a = m.M
	if I5 != 0 {
		a8 = I5
		goto cs
	}
	aEA = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aEB = *(*int32)(unsafe.Add(a, uint32(aEA)+uint32(_consts[310])))
	I6 = Fn3367(m, aEB)
	a = m.M
	if I6 != 0 {
		a8 = I6
		goto cs
	}
	u = 858
	v = l
	goto f
cs:
	aEC = m.G1
	aED = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEE = *(*int32)(unsafe.Add(a, uint32(aEC)+uint32(_consts[298])))
	mj = m.Env.PyObject_GetItem(m, aED, aEE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mj
	if mj != 0 {
		I7 = mj
		goto ct
	}
	aEF = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aEG = *(*int32)(unsafe.Add(a, uint32(aEF)+uint32(_consts[298])))
	mk = Fn3367(m, aEG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mk
	if mk != 0 {
		I7 = mk
		goto ct
	}
	G = 0
	H = a8
	I = 858
	goto k
ct:
	I8 = 0
	aEH = m.G25
	aEI = m.Env.PyObject_SetItem(m, I7, aEH, a8)
	a = m.M
	if !(I8 <= aEI) {
		aP = 858
		aQ = I8
		aR = l
		aS = a8
		goto p
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I9 = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < I9 {
		goto cu
	}
	Ja = I9 + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = Ja
	if Ja != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, ml)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Jb = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Jb {
		goto cv
	}
	Jc = Jb + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Jc
	if Jc != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cv:
	dm = m.G1
	aEJ = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[311])))
	aEK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[58])))
	aEL = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[1])))
	aEM = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[312])))
	aw = Fn3377(m, dm+779576, aEJ, aEK, aEL, aEM)
	a = m.M
	if aw == 0 {
		mm = 0
		c = mm
		d = 860
		e = mm
		f = mm
		g = l
		goto a
	}
	aEN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEO = *(*int32)(unsafe.Add(a, uint32(mn)+4))
	aEP = m.G9
	aEQ = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(aEQ)+uint32(_consts[313])))
	if aEO != aEP {
		goto nj
	}
	aER = m.Env.PyDict_SetItem(m, mn, Jd, aw)
	a = m.M
	Je = aER
nk:
	if 0 <= Je {
		goto nl
	}
	Jf = 0
	c = aw
	d = 860
	e = Jf
	f = Jf
	g = l
	goto a
nj:
	aES = m.Env.PyObject_SetItem(m, mn, Jd, aw)
	a = m.M
	Je = aES
	goto nk
nl:
	Jg = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Jg {
		goto cw
	}
	Jh = Jg + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Jh
	if Jh != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cw:
	Ji = 874
	dn = m.G1
	aET = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[314])))
	aEU = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[58])))
	aEV = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[1])))
	aEW = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[315])))
	ax = Fn3377(m, dn+779592, aET, aEU, aEV, aEW)
	a = m.M
	if ax == 0 {
		u = Ji
		v = l
		goto f
	}
	aEX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEY = *(*int32)(unsafe.Add(a, uint32(mo)+4))
	aEZ = m.G9
	aE0 = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(aE0)+uint32(_consts[316])))
	if aEY != aEZ {
		goto nm
	}
	aE1 = m.Env.PyDict_SetItem(m, mo, Jj, ax)
	a = m.M
	Jk = aE1
nn:
	if 0 <= Jk {
		goto no
	}
	r = ax
	s = Ji
	t = l
	goto e
nm:
	aE2 = m.Env.PyObject_SetItem(m, mo, Jj, ax)
	a = m.M
	Jk = aE2
	goto nn
no:
	Jl = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Jl {
		goto cx
	}
	Jm = Jl + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Jm
	if Jm != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cx:
	aE3 = m.G1
	aE4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aE5 = *(*int32)(unsafe.Add(a, uint32(aE3)+uint32(_consts[316])))
	Jn = m.Env.PyObject_GetItem(m, aE4, aE5)
	a = m.M
	if Jn != 0 {
		a9 = Jn
		goto cy
	}
	aE6 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aE7 = *(*int32)(unsafe.Add(a, uint32(aE6)+uint32(_consts[316])))
	Jo = Fn3367(m, aE7)
	a = m.M
	if Jo != 0 {
		a9 = Jo
		goto cy
	}
	u = 884
	v = l
	goto f
cy:
	aE8 = m.G1
	aE9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFa = *(*int32)(unsafe.Add(a, uint32(aE8)+uint32(_consts[298])))
	mp = m.Env.PyObject_GetItem(m, aE9, aFa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mp
	if mp != 0 {
		Jp = mp
		goto cz
	}
	aFb = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aFc = *(*int32)(unsafe.Add(a, uint32(aFb)+uint32(_consts[298])))
	mq = Fn3367(m, aFc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mq
	if mq != 0 {
		Jp = mq
		goto cz
	}
	G = 0
	H = a9
	I = 884
	goto k
cz:
	Jq = 0
	aFd = m.G30
	aFe = m.Env.PyObject_SetItem(m, Jp, aFd, a9)
	a = m.M
	if !(Jq <= aFe) {
		aP = 884
		aQ = Jq
		aR = l
		aS = a9
		goto p
	}
	mr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Jr = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < Jr {
		goto cA
	}
	Js = Jr + -1
	*(*int32)(unsafe.Add(a, uint32(mr))) = Js
	if Js != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, mr)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Jt = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Jt {
		goto cB
	}
	Ju = Jt + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = Ju
	if Ju != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cB:
	do = m.G1
	aFf = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[317])))
	aFg = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[58])))
	aFh = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1])))
	aFi = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[318])))
	ay = Fn3377(m, do+779608, aFf, aFg, aFh, aFi)
	a = m.M
	if ay == 0 {
		ms = 0
		c = ms
		d = 886
		e = ms
		f = ms
		g = l
		goto a
	}
	aFj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	mt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFk = *(*int32)(unsafe.Add(a, uint32(mt)+4))
	aFl = m.G9
	aFm = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(aFm)+uint32(_consts[319])))
	if aFk != aFl {
		goto np
	}
	aFn = m.Env.PyDict_SetItem(m, mt, Jv, ay)
	a = m.M
	Jw = aFn
nq:
	if 0 <= Jw {
		goto nr
	}
	Jx = 0
	c = ay
	d = 886
	e = Jx
	f = Jx
	g = l
	goto a
np:
	aFo = m.Env.PyObject_SetItem(m, mt, Jv, ay)
	a = m.M
	Jw = aFo
	goto nq
nr:
	Jy = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Jy {
		goto cC
	}
	Jz = Jy + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = Jz
	if Jz != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cC:
	JA = 896
	dp = m.G1
	aFp = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[320])))
	aFq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[58])))
	aFr = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[1])))
	aFs = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[321])))
	az = Fn3377(m, dp+779624, aFp, aFq, aFr, aFs)
	a = m.M
	if az == 0 {
		u = JA
		v = l
		goto f
	}
	aFt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFu = *(*int32)(unsafe.Add(a, uint32(mu)+4))
	aFv = m.G9
	aFw = m.G1
	JB = *(*int32)(unsafe.Add(a, uint32(aFw)+uint32(_consts[322])))
	if aFu != aFv {
		goto ns
	}
	aFx = m.Env.PyDict_SetItem(m, mu, JB, az)
	a = m.M
	JC = aFx
nt:
	if 0 <= JC {
		goto nu
	}
	r = az
	s = JA
	t = l
	goto e
ns:
	aFy = m.Env.PyObject_SetItem(m, mu, JB, az)
	a = m.M
	JC = aFy
	goto nt
nu:
	JD = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < JD {
		goto cD
	}
	JE = JD + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = JE
	if JE != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cD:
	aFz = m.G1
	aFA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFB = *(*int32)(unsafe.Add(a, uint32(aFz)+uint32(_consts[322])))
	JF = m.Env.PyObject_GetItem(m, aFA, aFB)
	a = m.M
	if JF != 0 {
		ba = JF
		goto cE
	}
	aFC = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aFD = *(*int32)(unsafe.Add(a, uint32(aFC)+uint32(_consts[322])))
	JG = Fn3367(m, aFD)
	a = m.M
	if JG != 0 {
		ba = JG
		goto cE
	}
	u = 905
	v = l
	goto f
cE:
	aFE = m.G1
	aFF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFG = *(*int32)(unsafe.Add(a, uint32(aFE)+uint32(_consts[298])))
	mv = m.Env.PyObject_GetItem(m, aFF, aFG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mv
	if mv != 0 {
		JH = mv
		goto cF
	}
	aFH = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aFI = *(*int32)(unsafe.Add(a, uint32(aFH)+uint32(_consts[298])))
	mw = Fn3367(m, aFI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mw
	if mw != 0 {
		JH = mw
		goto cF
	}
	G = 0
	H = ba
	I = 905
	goto k
cF:
	JI = 0
	aFJ = m.G31
	aFK = m.Env.PyObject_SetItem(m, JH, aFJ, ba)
	a = m.M
	if !(JI <= aFK) {
		aP = 905
		aQ = JI
		aR = l
		aS = ba
		goto p
	}
	mx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	JJ = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < JJ {
		goto cG
	}
	JK = JJ + -1
	*(*int32)(unsafe.Add(a, uint32(mx))) = JK
	if JK != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, mx)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	JL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < JL {
		goto cH
	}
	JM = JL + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = JM
	if JM != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
cH:
	aFL = m.G1
	aFM = *(*int32)(unsafe.Add(a, uint32(aFL)+uint32(_consts[45])))
	U = Fn3367(m, aFM)
	a = m.M
	if U != 0 {
		goto nv
	}
	anT = 0
nw:
	anU = 0
	c = anT
	d = 907
	e = anU
	f = anU
	g = l
	goto a
nv:
	aFN = m.G22
	if U == aFN {
		goto cI
	}
	aFO = m.G21
	if U == aFO {
		goto cI
	}
	aFP = m.G5
	if U != aFP {
		goto nx
	}
cI:
	aFQ = m.G22
	JO = base.B2i32(U == aFQ)
ny:
	JP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < JP {
		goto cJ
	}
	JQ = JP + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = JQ
	if JQ != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cJ:
	if JO == 0 {
		goto B
	}
	dq = m.G1
	aFR = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[323])))
	aFS = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[58])))
	aFT = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[1])))
	aFU = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[324])))
	aA = Fn3377(m, dq+779640, aFR, aFS, aFT, aFU)
	a = m.M
	if aA != 0 {
		goto nz
	}
	anR = 0
nA:
	anS = 0
	c = anR
	d = 908
	e = anS
	f = anS
	g = l
	goto a
nx:
	JN = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if 0 <= JN {
		JO = JN
		goto ny
	}
	anT = U
	goto nw
cK:
	anQ = 0
	c = bb
	d = 934
	e = anQ
	f = anQ
	g = l
	goto a
B:
	dr = m.G1
	aGf = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[325])))
	aGg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[58])))
	aGh = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[1])))
	aGi = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[326])))
	aB = Fn3377(m, dr+779656, aGf, aGg, aGh, aGi)
	a = m.M
	if aB != 0 {
		goto nB
	}
	mC = 0
	c = mC
	d = 936
	e = mC
	f = mC
	g = l
	goto a
nz:
	aFV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFW = *(*int32)(unsafe.Add(a, uint32(my)+4))
	aFX = m.G9
	aFY = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(aFY)+uint32(_consts[327])))
	if aFW != aFX {
		goto nC
	}
	aFZ = m.Env.PyDict_SetItem(m, my, JR, aA)
	a = m.M
	JS = aFZ
nD:
	if 0 <= JS {
		goto nE
	}
	anR = aA
	goto nA
nC:
	aF0 = m.Env.PyObject_SetItem(m, my, JR, aA)
	a = m.M
	JS = aF0
	goto nD
nE:
	JT = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < JT {
		goto cL
	}
	JU = JT + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = JU
	if JU != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cL:
	aF1 = m.G1
	aF2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aF3 = *(*int32)(unsafe.Add(a, uint32(aF1)+uint32(_consts[327])))
	JV = m.Env.PyObject_GetItem(m, aF2, aF3)
	a = m.M
	if JV != 0 {
		bb = JV
		goto cM
	}
	aF4 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aF5 = *(*int32)(unsafe.Add(a, uint32(aF4)+uint32(_consts[327])))
	JW = Fn3367(m, aF5)
	a = m.M
	if JW != 0 {
		bb = JW
		goto cM
	}
	u = 934
	v = l
	goto f
cM:
	aF6 = m.G1
	aF7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aF8 = *(*int32)(unsafe.Add(a, uint32(aF6)+uint32(_consts[298])))
	JX = m.Env.PyObject_GetItem(m, aF7, aF8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = JX
	if JX != 0 {
		goto nF
	}
	aF9 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aGa = *(*int32)(unsafe.Add(a, uint32(aF9)+uint32(_consts[298])))
	JY = Fn3367(m, aGa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = JY
	if JY == 0 {
		G = 0
		H = bb
		I = 934
		goto k
	}
nF:
	aGb = m.G1
	aGc = *(*int32)(unsafe.Add(a, uint32(aGb)+uint32(_consts[43])))
	mz = Fn3367(m, aGc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mz
	if mz == 0 {
		goto cK
	}
	aGd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aGe = m.Env.PyObject_SetItem(m, aGd, mz, bb)
	a = m.M
	if aGe < 0 {
		goto cK
	}
	mA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	JZ = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < JZ {
		goto cN
	}
	J0 = JZ + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = J0
	if J0 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, mA)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	mB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J1 = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < J1 {
		goto cO
	}
	J2 = J1 + -1
	*(*int32)(unsafe.Add(a, uint32(mB))) = J2
	if J2 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, mB)
	a = m.M
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	J3 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < J3 {
		goto B
	}
	J4 = J3 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = J4
	if J4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto B
nB:
	aGj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aGk = *(*int32)(unsafe.Add(a, uint32(mD)+4))
	aGl = m.G9
	aGm = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(aGm)+uint32(_consts[328])))
	if aGk != aGl {
		goto nG
	}
	aGn = m.Env.PyDict_SetItem(m, mD, J5, aB)
	a = m.M
	J6 = aGn
nH:
	mE = 0
	if mE <= J6 {
		goto nI
	}
	c = aB
	d = 936
	e = 0
	f = mE
	g = l
	goto a
nG:
	aGo = m.Env.PyObject_SetItem(m, mD, J5, aB)
	a = m.M
	J6 = aGo
	goto nH
nI:
	J7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < J7 {
		goto cP
	}
	J8 = J7 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = J8
	if J8 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cP:
	aGp = m.G1
	aGq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aGr = *(*int32)(unsafe.Add(a, uint32(aGp)+uint32(_consts[328])))
	J9 = m.Env.PyObject_GetItem(m, aGq, aGr)
	a = m.M
	if J9 != 0 {
		bL = J9
		goto cQ
	}
	aGs = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aGt = *(*int32)(unsafe.Add(a, uint32(aGs)+uint32(_consts[328])))
	Ka = Fn3367(m, aGt)
	a = m.M
	if Ka != 0 {
		bL = Ka
		goto cQ
	}
	u = 957
	v = l
	goto f
cQ:
	aGu = m.G1
	aGv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aGw = *(*int32)(unsafe.Add(a, uint32(aGu)+uint32(_consts[298])))
	mF = m.Env.PyObject_GetItem(m, aGv, aGw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mF
	if mF != 0 {
		Kb = mF
		goto nJ
	}
	aGx = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aGy = *(*int32)(unsafe.Add(a, uint32(aGx)+uint32(_consts[298])))
	mG = Fn3367(m, aGy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mG
	if mG == 0 {
		anP = mE
		goto cR
	}
	Kb = mG
nJ:
	Kc = 0
	aGz = m.G26
	aGA = m.Env.PyObject_SetItem(m, Kb, aGz, bL)
	a = m.M
	if aGA < Kc {
		anP = Kc
		goto cR
	}
	mH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Kd = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < Kd {
		goto cS
	}
	Ke = Kd + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = Ke
	if Ke != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Kf = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Kf {
		goto cT
	}
	Kg = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = Kg
	if Kg != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cT:
	ds = m.G1
	aGB = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[329])))
	aGC = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[58])))
	aGD = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	aGE = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[330])))
	aC = Fn3377(m, ds+779672, aGB, aGC, aGD, aGE)
	a = m.M
	if aC != 0 {
		goto nK
	}
	mI = 0
	c = mI
	d = 959
	e = mI
	f = mI
	g = l
	goto a
cR:
	c = bL
	d = 957
	e = 0
	f = anP
	g = l
	goto a
nK:
	aGF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aGG = *(*int32)(unsafe.Add(a, uint32(mJ)+4))
	aGH = m.G9
	aGI = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(aGI)+uint32(_consts[331])))
	if aGG != aGH {
		goto nL
	}
	aGJ = m.Env.PyDict_SetItem(m, mJ, Kh, aC)
	a = m.M
	Ki = aGJ
nM:
	mK = 0
	if mK <= Ki {
		goto nN
	}
	c = aC
	d = 959
	e = 0
	f = mK
	g = l
	goto a
nL:
	aGK = m.Env.PyObject_SetItem(m, mJ, Kh, aC)
	a = m.M
	Ki = aGK
	goto nM
nN:
	Kj = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Kj {
		goto cU
	}
	Kk = Kj + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = Kk
	if Kk != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cU:
	aGL = m.G1
	aGM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aGN = *(*int32)(unsafe.Add(a, uint32(aGL)+uint32(_consts[331])))
	Kl = m.Env.PyObject_GetItem(m, aGM, aGN)
	a = m.M
	if Kl != 0 {
		bM = Kl
		goto cV
	}
	aGO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aGP = *(*int32)(unsafe.Add(a, uint32(aGO)+uint32(_consts[331])))
	Km = Fn3367(m, aGP)
	a = m.M
	if Km != 0 {
		bM = Km
		goto cV
	}
	u = 1016
	v = l
	goto f
cV:
	aGQ = m.G1
	aGR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aGS = *(*int32)(unsafe.Add(a, uint32(aGQ)+uint32(_consts[298])))
	mL = m.Env.PyObject_GetItem(m, aGR, aGS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mL
	if mL != 0 {
		Kn = mL
		goto nO
	}
	aGT = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aGU = *(*int32)(unsafe.Add(a, uint32(aGT)+uint32(_consts[298])))
	mM = Fn3367(m, aGU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mM
	if mM == 0 {
		anO = mK
		goto cW
	}
	Kn = mM
nO:
	Ko = 0
	aGV = m.G29
	aGW = m.Env.PyObject_SetItem(m, Kn, aGV, bM)
	a = m.M
	if aGW < Ko {
		anO = Ko
		goto cW
	}
	mN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Kp = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < Kp {
		goto cX
	}
	Kq = Kp + -1
	*(*int32)(unsafe.Add(a, uint32(mN))) = Kq
	if Kq != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Kr = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Kr {
		goto cY
	}
	Ks = Kr + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = Ks
	if Ks != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cY:
	dt = m.G1
	aGX = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[332])))
	aGY = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[58])))
	aGZ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[1])))
	aG0 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[333])))
	aD = Fn3377(m, dt+779688, aGX, aGY, aGZ, aG0)
	a = m.M
	if aD != 0 {
		goto nP
	}
	mO = 0
	c = mO
	d = 1018
	e = mO
	f = mO
	g = l
	goto a
cW:
	c = bM
	d = 1016
	e = 0
	f = anO
	g = l
	goto a
nP:
	aG1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG2 = *(*int32)(unsafe.Add(a, uint32(mP)+4))
	aG3 = m.G9
	aG4 = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(aG4)+uint32(_consts[334])))
	if aG2 != aG3 {
		goto nQ
	}
	aG5 = m.Env.PyDict_SetItem(m, mP, Kt, aD)
	a = m.M
	Ku = aG5
nR:
	mQ = 0
	if mQ <= Ku {
		goto nS
	}
	c = aD
	d = 1018
	e = 0
	f = mQ
	g = l
	goto a
nQ:
	aG6 = m.Env.PyObject_SetItem(m, mP, Kt, aD)
	a = m.M
	Ku = aG6
	goto nR
nS:
	Kv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Kv {
		goto cZ
	}
	Kw = Kv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = Kw
	if Kw != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cZ:
	aG7 = m.G1
	aG8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG9 = *(*int32)(unsafe.Add(a, uint32(aG7)+uint32(_consts[334])))
	Kx = m.Env.PyObject_GetItem(m, aG8, aG9)
	a = m.M
	if Kx != 0 {
		bN = Kx
		goto c0
	}
	aHa = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aHb = *(*int32)(unsafe.Add(a, uint32(aHa)+uint32(_consts[334])))
	Ky = Fn3367(m, aHb)
	a = m.M
	if Ky != 0 {
		bN = Ky
		goto c0
	}
	u = 1027
	v = l
	goto f
c0:
	aHc = m.G1
	aHd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHe = *(*int32)(unsafe.Add(a, uint32(aHc)+uint32(_consts[298])))
	mR = m.Env.PyObject_GetItem(m, aHd, aHe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mR
	if mR != 0 {
		Kz = mR
		goto nT
	}
	aHf = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aHg = *(*int32)(unsafe.Add(a, uint32(aHf)+uint32(_consts[298])))
	mS = Fn3367(m, aHg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mS
	if mS == 0 {
		anN = mQ
		goto c1
	}
	Kz = mS
nT:
	KA = 0
	aHh = m.G28
	aHi = m.Env.PyObject_SetItem(m, Kz, aHh, bN)
	a = m.M
	if aHi < KA {
		anN = KA
		goto c1
	}
	mT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	KB = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < KB {
		goto c2
	}
	KC = KB + -1
	*(*int32)(unsafe.Add(a, uint32(mT))) = KC
	if KC != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	KD = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < KD {
		goto c3
	}
	KE = KD + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = KE
	if KE != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
c3:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHj = *(*int32)(unsafe.Add(a, uint32(mU)+4))
	aHk = m.G9
	KF = m.G1
	KG = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[335])))
	KH = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[336])))
	if aHj != aHk {
		goto nU
	}
	aHl = m.Env.PyDict_SetItem(m, mU, KH, KG)
	a = m.M
	KI = aHl
nV:
	mV = 0
	if mV <= KI {
		goto nW
	}
	C = 1029
	D = mV
	E = l
	goto i
c1:
	c = bN
	d = 1027
	e = 0
	f = anN
	g = l
	goto a
nU:
	aHm = m.Env.PyObject_SetItem(m, mU, KH, KG)
	a = m.M
	KI = aHm
	goto nV
nW:
	du = m.G1
	aHn = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[337])))
	aHo = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[58])))
	aHp = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[1])))
	aHq = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[338])))
	aE = Fn3377(m, du+779704, aHn, aHo, aHp, aHq)
	a = m.M
	if aE == 0 {
		KJ = 0
		c = KJ
		d = 1031
		e = KJ
		f = mV
		g = l
		goto a
	}
	aHr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHs = *(*int32)(unsafe.Add(a, uint32(mW)+4))
	aHt = m.G9
	aHu = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(aHu)+uint32(_consts[339])))
	if aHs != aHt {
		goto nX
	}
	aHv = m.Env.PyDict_SetItem(m, mW, KK, aE)
	a = m.M
	KL = aHv
nY:
	if 0 <= KL {
		goto nZ
	}
	KM = 0
	c = aE
	d = 1031
	e = KM
	f = KM
	g = l
	goto a
nX:
	aHw = m.Env.PyObject_SetItem(m, mW, KK, aE)
	a = m.M
	KL = aHw
	goto nY
nZ:
	KN = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < KN {
		goto c4
	}
	KO = KN + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = KO
	if KO != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
c4:
	KP = 1067
	dv = m.G1
	aHx = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[340])))
	aHy = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[58])))
	aHz = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[1])))
	aHA = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[341])))
	aF = Fn3377(m, dv+779720, aHx, aHy, aHz, aHA)
	a = m.M
	if aF == 0 {
		u = KP
		v = l
		goto f
	}
	aHB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	mX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHC = *(*int32)(unsafe.Add(a, uint32(mX)+4))
	aHD = m.G9
	aHE = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(aHE)+uint32(_consts[342])))
	if aHC != aHD {
		goto n0
	}
	aHF = m.Env.PyDict_SetItem(m, mX, KQ, aF)
	a = m.M
	KR = aHF
n1:
	mY = 0
	if mY <= KR {
		goto n2
	}
	c = aF
	d = KP
	e = 0
	f = mY
	g = l
	goto a
n0:
	aHG = m.Env.PyObject_SetItem(m, mX, KQ, aF)
	a = m.M
	KR = aHG
	goto n1
n2:
	KS = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < KS {
		goto c5
	}
	KT = KS + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = KT
	if KT != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
c5:
	aHH = m.G1
	aHI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHJ = *(*int32)(unsafe.Add(a, uint32(aHH)+uint32(_consts[342])))
	KU = m.Env.PyObject_GetItem(m, aHI, aHJ)
	a = m.M
	if KU != 0 {
		bO = KU
		goto c6
	}
	aHK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aHL = *(*int32)(unsafe.Add(a, uint32(aHK)+uint32(_consts[342])))
	KV = Fn3367(m, aHL)
	a = m.M
	if KV != 0 {
		bO = KV
		goto c6
	}
	u = 1076
	v = l
	goto f
c6:
	aHM = m.G1
	aHN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHO = *(*int32)(unsafe.Add(a, uint32(aHM)+uint32(_consts[298])))
	mZ = m.Env.PyObject_GetItem(m, aHN, aHO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mZ
	if mZ != 0 {
		KW = mZ
		goto n3
	}
	aHP = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aHQ = *(*int32)(unsafe.Add(a, uint32(aHP)+uint32(_consts[298])))
	m0 = Fn3367(m, aHQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m0
	if m0 == 0 {
		anM = mY
		goto c7
	}
	KW = m0
n3:
	KX = 0
	aHR = m.G9
	aHS = m.Env.PyObject_SetItem(m, KW, aHR, bO)
	a = m.M
	if aHS < KX {
		anM = KX
		goto c7
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	KY = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < KY {
		goto c8
	}
	KZ = KY + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = KZ
	if KZ != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	K0 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < K0 {
		goto c9
	}
	K1 = K0 + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = K1
	if K1 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
c9:
	dw = m.G1
	aHT = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[343])))
	aHU = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[58])))
	aHV = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[1])))
	aHW = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[344])))
	aG = Fn3377(m, dw+779736, aHT, aHU, aHV, aHW)
	a = m.M
	if aG != 0 {
		goto n4
	}
	m2 = 0
	c = m2
	d = 1078
	e = m2
	f = m2
	g = l
	goto a
c7:
	c = bO
	d = 1076
	e = 0
	f = anM
	g = l
	goto a
n4:
	aHX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHY = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	aHZ = m.G9
	aH0 = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(aH0)+uint32(_consts[345])))
	if aHY != aHZ {
		goto n5
	}
	aH1 = m.Env.PyDict_SetItem(m, m3, K2, aG)
	a = m.M
	K3 = aH1
n6:
	if 0 <= K3 {
		goto n7
	}
	K4 = 0
	c = aG
	d = 1078
	e = K4
	f = K4
	g = l
	goto a
n5:
	aH2 = m.Env.PyObject_SetItem(m, m3, K2, aG)
	a = m.M
	K3 = aH2
	goto n6
n7:
	K5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < K5 {
		goto da
	}
	K6 = K5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = K6
	if K6 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
da:
	K7 = 1115
	dx = m.G1
	aH3 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[346])))
	aH4 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[58])))
	aH5 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[1])))
	aH6 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[347])))
	aH = Fn3377(m, dx+779752, aH3, aH4, aH5, aH6)
	a = m.M
	if aH == 0 {
		u = K7
		v = l
		goto f
	}
	aH7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aH8 = *(*int32)(unsafe.Add(a, uint32(m4)+4))
	aH9 = m.G9
	aIa = m.G1
	K8 = *(*int32)(unsafe.Add(a, uint32(aIa)+uint32(_consts[348])))
	if aH8 != aH9 {
		goto n8
	}
	aIb = m.Env.PyDict_SetItem(m, m4, K8, aH)
	a = m.M
	K9 = aIb
n9:
	m5 = 0
	if m5 <= K9 {
		goto oa
	}
	c = aH
	d = K7
	e = 0
	f = m5
	g = l
	goto a
n8:
	aIc = m.Env.PyObject_SetItem(m, m4, K8, aH)
	a = m.M
	K9 = aIc
	goto n9
oa:
	La = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < La {
		goto db
	}
	Lb = La + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = Lb
	if Lb != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
db:
	aId = m.G1
	aIe = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aIf = *(*int32)(unsafe.Add(a, uint32(aId)+uint32(_consts[348])))
	Lc = m.Env.PyObject_GetItem(m, aIe, aIf)
	a = m.M
	if Lc != 0 {
		bP = Lc
		goto dc
	}
	aIg = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aIh = *(*int32)(unsafe.Add(a, uint32(aIg)+uint32(_consts[348])))
	Ld = Fn3367(m, aIh)
	a = m.M
	if Ld != 0 {
		bP = Ld
		goto dc
	}
	u = 1135
	v = l
	goto f
dc:
	aIi = m.G1
	aIj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aIk = *(*int32)(unsafe.Add(a, uint32(aIi)+uint32(_consts[298])))
	m6 = m.Env.PyObject_GetItem(m, aIj, aIk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m6
	if m6 != 0 {
		Le = m6
		goto ob
	}
	aIl = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aIm = *(*int32)(unsafe.Add(a, uint32(aIl)+uint32(_consts[298])))
	m7 = Fn3367(m, aIm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m7
	if m7 == 0 {
		anL = m5
		goto dd
	}
	Le = m7
ob:
	Lf = 0
	aIn = m.G53
	aIo = m.Env.PyObject_SetItem(m, Le, aIn, bP)
	a = m.M
	if aIo < Lf {
		anL = Lf
		goto dd
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Lg = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < Lg {
		goto de
	}
	Lh = Lg + -1
	*(*int32)(unsafe.Add(a, uint32(m8))) = Lh
	if Lh != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, m8)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Li = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Li {
		goto df
	}
	Lj = Li + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = Lj
	if Lj != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
df:
	dy = m.G1
	aIp = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[349])))
	aIq = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[58])))
	aIr = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[1])))
	aIs = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[350])))
	aI = Fn3377(m, dy+779768, aIp, aIq, aIr, aIs)
	a = m.M
	if aI != 0 {
		goto oc
	}
	m9 = 0
	c = m9
	d = 1137
	e = m9
	f = m9
	g = l
	goto a
dd:
	c = bP
	d = 1135
	e = 0
	f = anL
	g = l
	goto a
oc:
	aIt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aIu = *(*int32)(unsafe.Add(a, uint32(na)+4))
	aIv = m.G9
	aIw = m.G1
	Lk = *(*int32)(unsafe.Add(a, uint32(aIw)+uint32(_consts[351])))
	if aIu != aIv {
		goto od
	}
	aIx = m.Env.PyDict_SetItem(m, na, Lk, aI)
	a = m.M
	Ll = aIx
oe:
	nb = 0
	if nb <= Ll {
		goto of
	}
	c = aI
	d = 1137
	e = 0
	f = nb
	g = l
	goto a
od:
	aIy = m.Env.PyObject_SetItem(m, na, Lk, aI)
	a = m.M
	Ll = aIy
	goto oe
of:
	Lm = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Lm {
		goto dg
	}
	Ln = Lm + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = Ln
	if Ln != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
dg:
	aIz = m.G1
	aIA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aIB = *(*int32)(unsafe.Add(a, uint32(aIz)+uint32(_consts[351])))
	Lo = m.Env.PyObject_GetItem(m, aIA, aIB)
	a = m.M
	if Lo != 0 {
		bQ = Lo
		goto dh
	}
	aIC = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aID = *(*int32)(unsafe.Add(a, uint32(aIC)+uint32(_consts[351])))
	Lp = Fn3367(m, aID)
	a = m.M
	if Lp != 0 {
		bQ = Lp
		goto dh
	}
	u = 1162
	v = l
	goto f
dh:
	aIE = m.G1
	aIF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aIG = *(*int32)(unsafe.Add(a, uint32(aIE)+uint32(_consts[298])))
	nc = m.Env.PyObject_GetItem(m, aIF, aIG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nc
	if nc != 0 {
		Lq = nc
		goto og
	}
	aIH = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aII = *(*int32)(unsafe.Add(a, uint32(aIH)+uint32(_consts[298])))
	nd = Fn3367(m, aII)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nd
	if nd == 0 {
		anK = nb
		goto di
	}
	Lq = nd
og:
	Lr = 0
	aIJ = m.G40
	aIK = m.Env.PyObject_SetItem(m, Lq, aIJ, bQ)
	a = m.M
	if aIK < Lr {
		anK = Lr
		goto di
	}
	ne = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ls = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < Ls {
		goto dj
	}
	Lt = Ls + -1
	*(*int32)(unsafe.Add(a, uint32(ne))) = Lt
	if Lt != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, ne)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Lu = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Lu {
		goto dk
	}
	Lv = Lu + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Lv
	if Lv != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
dk:
	dz = m.G1
	aIL = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[352])))
	aIM = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[58])))
	aIN = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[1])))
	aIO = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[353])))
	ad = Fn3377(m, dz+779784, aIL, aIM, aIN, aIO)
	a = m.M
	if ad != 0 {
		goto oh
	}
	nf = 0
	c = nf
	d = 1164
	e = nf
	f = nf
	g = l
	goto a
di:
	c = bQ
	d = 1162
	e = 0
	f = anK
	g = l
	goto a
oh:
	aIP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	aIQ = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(aIQ)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = ng
	Lw = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < Lw {
		goto oi
	}
	*(*int32)(unsafe.Add(a, uint32(ng))) = Lw + 1
oi:
	nh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aIR = *(*int32)(unsafe.Add(a, uint32(nh)+4))
	aIS = m.G9
	aIT = m.G1
	Lx = *(*int32)(unsafe.Add(a, uint32(aIT)+uint32(_consts[354])))
	if aIR != aIS {
		goto oj
	}
	aIU = m.Env.PyDict_SetItem(m, nh, Lx, ad)
	a = m.M
	Ly = aIU
ok:
	if 0 <= Ly {
		goto ol
	}
	Lz = 0
	c = ad
	d = 1164
	e = Lz
	f = Lz
	g = l
	goto a
oj:
	aIV = m.Env.PyObject_SetItem(m, nh, Lx, ad)
	a = m.M
	Ly = aIV
	goto ok
ol:
	LA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < LA {
		goto dl
	}
	LB = LA + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = LB
	if LB != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
dl:
	LC = 1229
	dA = m.G1
	aIW = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[355])))
	aIX = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[58])))
	aIY = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[1])))
	aIZ = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[356])))
	aJ = Fn3377(m, dA+779800, aIW, aIX, aIY, aIZ)
	a = m.M
	if aJ == 0 {
		u = LC
		v = l
		goto f
	}
	aI0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aI1 = *(*int32)(unsafe.Add(a, uint32(ni)+4))
	aI2 = m.G9
	aI3 = m.G1
	LD = *(*int32)(unsafe.Add(a, uint32(aI3)+uint32(_consts[357])))
	if aI1 != aI2 {
		goto om
	}
	aI4 = m.Env.PyDict_SetItem(m, ni, LD, aJ)
	a = m.M
	LE = aI4
on:
	if 0 <= LE {
		goto oo
	}
	r = aJ
	s = LC
	t = l
	goto e
om:
	aI5 = m.Env.PyObject_SetItem(m, ni, LD, aJ)
	a = m.M
	LE = aI5
	goto on
oo:
	LF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < LF {
		goto dm
	}
	LG = LF + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = LG
	if LG != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
dm:
	LH = 1255
	dB = m.G1
	aI6 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[358])))
	aI7 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[58])))
	aI8 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[1])))
	aI9 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[359])))
	aK = Fn3377(m, dB+779816, aI6, aI7, aI8, aI9)
	a = m.M
	if aK == 0 {
		u = LH
		v = l
		goto f
	}
	aJa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	nj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJb = *(*int32)(unsafe.Add(a, uint32(nj)+4))
	aJc = m.G9
	aJd = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(aJd)+uint32(_consts[360])))
	if aJb != aJc {
		goto op
	}
	aJe = m.Env.PyDict_SetItem(m, nj, LI, aK)
	a = m.M
	LJ = aJe
oq:
	nk = 0
	if nk <= LJ {
		goto or
	}
	c = aK
	d = LH
	e = 0
	f = nk
	g = l
	goto a
op:
	aJf = m.Env.PyObject_SetItem(m, nj, LI, aK)
	a = m.M
	LJ = aJf
	goto oq
or:
	LK = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < LK {
		goto dn
	}
	LL = LK + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = LL
	if LL != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
dn:
	aJg = m.G1
	aJh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJi = *(*int32)(unsafe.Add(a, uint32(aJg)+uint32(_consts[354])))
	LM = m.Env.PyObject_GetItem(m, aJh, aJi)
	a = m.M
	if LM != 0 {
		bc = LM
		goto do
	}
	aJj = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aJk = *(*int32)(unsafe.Add(a, uint32(aJj)+uint32(_consts[354])))
	LN = Fn3367(m, aJk)
	a = m.M
	if LN != 0 {
		bc = LN
		goto do
	}
	u = 1264
	v = l
	goto f
do:
	aJl = m.G1
	aJm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJn = *(*int32)(unsafe.Add(a, uint32(aJl)+uint32(_consts[298])))
	LO = m.Env.PyObject_GetItem(m, aJm, aJn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = LO
	if LO != 0 {
		goto os
	}
	aJo = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aJp = *(*int32)(unsafe.Add(a, uint32(aJo)+uint32(_consts[298])))
	LP = Fn3367(m, aJp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = LP
	if LP == 0 {
		anI = nk
		anJ = l
		goto dp
	}
os:
	aJq = m.G1
	aJr = *(*int32)(unsafe.Add(a, uint32(aJq)+uint32(_consts[15])))
	nl = Fn3367(m, aJr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nl
	if nl != 0 {
		goto ot
	}
	G = 0
	H = bc
	I = 1264
	goto k
dp:
	aP = 1264
	aQ = anI
	aR = anJ
	aS = bc
	goto p
ot:
	LQ = 0
	aL = 1
	aJs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJt = m.Env.PyObject_SetItem(m, aJs, nl, bc)
	a = m.M
	if aJt < LQ {
		anI = LQ
		anJ = aL
		goto dp
	}
	nm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	LR = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < LR {
		goto dq
	}
	LS = LR + -1
	*(*int32)(unsafe.Add(a, uint32(nm))) = LS
	if LS != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, nm)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	nn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	LT = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < LT {
		goto dr
	}
	LU = LT + -1
	*(*int32)(unsafe.Add(a, uint32(nn))) = LU
	if LU != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, nn)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	LV = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < LV {
		goto ds
	}
	LW = LV + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = LW
	if LW != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ds:
	aJu = m.G1
	aJv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJw = *(*int32)(unsafe.Add(a, uint32(aJu)+uint32(_consts[360])))
	LX = m.Env.PyObject_GetItem(m, aJv, aJw)
	a = m.M
	if LX != 0 {
		bd = LX
		goto dt
	}
	aJx = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aJy = *(*int32)(unsafe.Add(a, uint32(aJx)+uint32(_consts[360])))
	LY = Fn3367(m, aJy)
	a = m.M
	if LY != 0 {
		bd = LY
		goto dt
	}
	u = 1265
	v = aL
	goto f
dt:
	aJz = m.G1
	aJA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJB = *(*int32)(unsafe.Add(a, uint32(aJz)+uint32(_consts[298])))
	no = m.Env.PyObject_GetItem(m, aJA, aJB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = no
	if no != 0 {
		LZ = no
		goto du
	}
	aJC = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aJD = *(*int32)(unsafe.Add(a, uint32(aJC)+uint32(_consts[298])))
	np = Fn3367(m, aJD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = np
	if np != 0 {
		LZ = np
		goto du
	}
	G = 0
	H = bd
	I = 1265
	goto k
du:
	L0 = 0
	aJE = m.G8
	aJF = m.Env.PyObject_SetItem(m, LZ, aJE, bd)
	a = m.M
	if !(L0 <= aJF) {
		aP = 1265
		aQ = L0
		aR = aL
		aS = bd
		goto p
	}
	nq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L3 = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < L3 {
		goto dv
	}
	L4 = L3 + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = L4
	if L4 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, nq)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	L6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < L6 {
		goto dw
	}
	Ma = L6 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = Ma
	if Ma != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
dw:
	Mb = m.G1
	aJG = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[4])))
	aJH = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[264])))
	aJI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJJ = m.G8
	be = Fn3376(m, aJJ, aJH, aJG, aJI)
	a = m.M
	if be == 0 {
		y9 = 0
		za = aL
		goto bZ
	}
	aJK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	Mc = m.G1
	aJL = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[1])))
	aJM = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[264])))
	aJN = m.Env.PyDict_SetItem(m, aJL, aJM, be)
	a = m.M
	if !(0 <= aJN) {
		y9 = be
		za = aL
		goto bZ
	}
	Md = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Md {
		goto dx
	}
	Me = Md + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Me
	if Me != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
dx:
	nr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Mf = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741823 < Mf {
		goto dy
	}
	Mg = Mf + -1
	*(*int32)(unsafe.Add(a, uint32(nr))) = Mg
	if Mg != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
dy:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC
	ns = m.G1
	aJO = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[4])))
	Mh = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[361])))
	aJP = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[58])))
	Mi = Fn3375(m, dC, aJO, Mh, Mh, aJP, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Mi
	if Mi == 0 {
		C = 1270
		D = dC
		E = aL
		goto i
	}
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		Mj = 0
		c = Mj
		d = 1272
		e = Mj
		f = dC
		g = aL
		goto a
	}
	aJQ = m.G1
	aJR = *(*int32)(unsafe.Add(a, uint32(aJQ)+uint32(_consts[265])))
	aJS = m.G22
	aJT = m.Env.PyDict_SetItem(m, O, aJR, aJS)
	a = m.M
	if aJT < 0 {
		goto C
	}
	Mk = m.G1
	aJU = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[362])))
	aJV = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[363])))
	aJW = m.Env.PyDict_SetItem(m, O, aJU, aJV)
	a = m.M
	if aJW < 0 {
		goto C
	}
	Ml = m.G1
	aJX = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[364])))
	aJY = *(*int32)(unsafe.Add(a, uint32(Ml)+uint32(_consts[365])))
	aJZ = m.Env.PyDict_SetItem(m, O, aJX, aJY)
	a = m.M
	if aJZ < 0 {
		goto C
	}
	aJ0 = m.G1
	aJ1 = *(*int32)(unsafe.Add(a, uint32(aJ0)+uint32(_consts[366])))
	aJ2 = m.G5
	aJ3 = m.Env.PyDict_SetItem(m, O, aJ1, aJ2)
	a = m.M
	if aJ3 < 0 {
		goto C
	}
	dD = m.G1
	aJ4 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[367])))
	aJ5 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[58])))
	aJ6 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	aJ7 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[368])))
	nt = Fn3377(m, dD+779832, aJ4, aJ5, aJ6, aJ7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nt
	if nt != 0 {
		goto ou
	}
	G = 0
	H = O
	I = 1272
	goto k
C:
	anH = 0
	c = O
	d = 1272
	e = anH
	f = anH
	g = aL
	goto a
ou:
	aJ8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nt)
	a = m.M
	aJ9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aJ9)+68)) = O
	dE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < dE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dE + 1
	if dE == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = dE
	if dE != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
W:
	nu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aKa = *(*int32)(unsafe.Add(a, uint32(nu)+4))
	aKb = m.G9
	aKc = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(aKc)+uint32(_consts[65])))
	Mn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aKa != aKb {
		goto ov
	}
	aKd = m.Env.PyDict_SetItem(m, nu, Mm, Mn)
	a = m.M
	Mo = aKd
ow:
	Mp = 0
	if Mp <= Mo {
		goto ox
	}
	C = 1272
	D = Mp
	E = 1
	goto i
ov:
	aKe = m.Env.PyObject_SetItem(m, nu, Mm, Mn)
	a = m.M
	Mo = aKe
	goto ow
ox:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Mq = *(*int32)(unsafe.Add(a, uint32(nv)))
	if 1073741823 < Mq {
		goto dz
	}
	Mr = Mq + -1
	*(*int32)(unsafe.Add(a, uint32(nv))) = Mr
	if Mr != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, nv)
	a = m.M
dz:
	Ms = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ms
	dF = m.G1
	aKf = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[369])))
	aKg = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[58])))
	aKh = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[1])))
	aKi = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[370])))
	nw = Fn3377(m, dF+779848, aKf, aKg, aKh, aKi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nw
	if nw == 0 {
		j = Ms
		k = 1320
		goto c
	}
	aKj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nw)
	a = m.M
	nx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aKk = *(*int32)(unsafe.Add(a, uint32(nx)+4))
	aKl = m.G9
	aKm = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(aKm)+uint32(_consts[40])))
	Mu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aKk != aKl {
		goto oy
	}
	aKn = m.Env.PyDict_SetItem(m, nx, Mt, Mu)
	a = m.M
	Mv = aKn
oz:
	Mw = 0
	if Mw <= Mv {
		goto oA
	}
	C = 1320
	D = Mw
	E = 1
	goto i
oy:
	aKo = m.Env.PyObject_SetItem(m, nx, Mt, Mu)
	a = m.M
	Mv = aKo
	goto oz
oA:
	ny = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Mx = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < Mx {
		goto dA
	}
	My = Mx + -1
	*(*int32)(unsafe.Add(a, uint32(ny))) = My
	if My != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, ny)
	a = m.M
dA:
	Mz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Mz
	dG = m.G1
	aKp = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[371])))
	aKq = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[58])))
	aKr = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[1])))
	aKs = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[372])))
	nz = Fn3377(m, dG+779864, aKp, aKq, aKr, aKs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nz
	if nz == 0 {
		j = Mz
		k = 1351
		goto c
	}
	aKt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nz)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aKu = *(*int32)(unsafe.Add(a, uint32(nA)+4))
	aKv = m.G9
	aKw = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(aKw)+uint32(_consts[373])))
	MB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aKu != aKv {
		goto oB
	}
	aKx = m.Env.PyDict_SetItem(m, nA, MA, MB)
	a = m.M
	MC = aKx
oC:
	MD = 0
	if MD <= MC {
		goto oD
	}
	C = 1351
	D = MD
	E = 1
	goto i
oB:
	aKy = m.Env.PyObject_SetItem(m, nA, MA, MB)
	a = m.M
	MC = aKy
	goto oC
oD:
	nB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ME = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < ME {
		goto dB
	}
	MF = ME + -1
	*(*int32)(unsafe.Add(a, uint32(nB))) = MF
	if MF != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
dB:
	MG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = MG
	dH = m.G1
	aKz = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[374])))
	aKA = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[58])))
	aKB = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[1])))
	aKC = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[375])))
	nC = Fn3377(m, dH+779880, aKz, aKA, aKB, aKC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nC
	if nC == 0 {
		j = MG
		k = 1357
		goto c
	}
	aKD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nC)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aKE = *(*int32)(unsafe.Add(a, uint32(nD)+4))
	aKF = m.G9
	aKG = m.G1
	MH = *(*int32)(unsafe.Add(a, uint32(aKG)+uint32(_consts[376])))
	MI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aKE != aKF {
		goto oE
	}
	aKH = m.Env.PyDict_SetItem(m, nD, MH, MI)
	a = m.M
	MJ = aKH
oF:
	MK = 0
	if MK <= MJ {
		goto oG
	}
	C = 1357
	D = MK
	E = 1
	goto i
oE:
	aKI = m.Env.PyObject_SetItem(m, nD, MH, MI)
	a = m.M
	MJ = aKI
	goto oF
oG:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ML = *(*int32)(unsafe.Add(a, uint32(nE)))
	if 1073741823 < ML {
		goto dC
	}
	MM = ML + -1
	*(*int32)(unsafe.Add(a, uint32(nE))) = MM
	if MM != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, nE)
	a = m.M
dC:
	MN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = MN
	gf = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gf
	if gf == 0 {
		j = MN
		k = 1360
		goto c
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aKJ = *(*int32)(unsafe.Add(a, uint32(nF)+4))
	aKK = m.G9
	aKL = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(aKL)+uint32(_consts[298])))
	if aKJ != aKK {
		goto oH
	}
	aKM = m.Env.PyDict_SetItem(m, nF, MO, gf)
	a = m.M
	MP = aKM
oI:
	MQ = 0
	if MQ <= MP {
		goto oJ
	}
	C = 1360
	D = MQ
	E = 1
	goto i
oH:
	aKN = m.Env.PyObject_SetItem(m, nF, MO, gf)
	a = m.M
	MP = aKN
	goto oI
oJ:
	nG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	MR = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < MR {
		goto dD
	}
	MS = MR + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = MS
	if MS != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, nG)
	a = m.M
dD:
	MT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = MT
	dI = m.G1
	aKO = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[377])))
	aKP = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[58])))
	aKQ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[1])))
	aKR = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[378])))
	nH = Fn3377(m, dI+779896, aKO, aKP, aKQ, aKR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nH
	if nH == 0 {
		j = MT
		k = 1362
		goto c
	}
	aKS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nH)
	a = m.M
	nI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aKT = *(*int32)(unsafe.Add(a, uint32(nI)+4))
	aKU = m.G9
	aKV = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(aKV)+uint32(_consts[379])))
	MV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aKT != aKU {
		goto oK
	}
	aKW = m.Env.PyDict_SetItem(m, nI, MU, MV)
	a = m.M
	MW = aKW
oL:
	MX = 0
	gg = 1
	if MX <= MW {
		goto oM
	}
	C = 1362
	D = MX
	E = gg
	goto i
oK:
	aKX = m.Env.PyObject_SetItem(m, nI, MU, MV)
	a = m.M
	MW = aKX
	goto oL
oM:
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	MY = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < MY {
		goto dE
	}
	MZ = MY + -1
	*(*int32)(unsafe.Add(a, uint32(nJ))) = MZ
	if MZ != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, nJ)
	a = m.M
dE:
	M0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = M0
	aKY = m.G1
	aKZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aK0 = *(*int32)(unsafe.Add(a, uint32(aKY)+uint32(_consts[379])))
	M1 = m.Env.PyObject_GetItem(m, aKZ, aK0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = M1
	if M1 != 0 {
		goto oN
	}
	aK1 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aK2 = *(*int32)(unsafe.Add(a, uint32(aK1)+uint32(_consts[379])))
	M2 = Fn3367(m, aK2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = M2
	if M2 == 0 {
		j = M0
		k = 1367
		goto c
	}
oN:
	aK3 = m.G1
	aK4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aK5 = *(*int32)(unsafe.Add(a, uint32(aK3)+uint32(_consts[298])))
	M3 = m.Env.PyObject_GetItem(m, aK4, aK5)
	a = m.M
	if M3 != 0 {
		bf = M3
		goto dF
	}
	aK6 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aK7 = *(*int32)(unsafe.Add(a, uint32(aK6)+uint32(_consts[298])))
	M4 = Fn3367(m, aK7)
	a = m.M
	if M4 != 0 {
		bf = M4
		goto dF
	}
	u = 1367
	v = gg
	goto f
dF:
	aK8 = m.G1
	aK9 = *(*int32)(unsafe.Add(a, uint32(aK8)+uint32(_consts[152])))
	nK = Fn3367(m, aK9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nK
	M5 = 1367
	if nK == 0 {
		M6 = 0
		c = bf
		d = M5
		e = M6
		f = M6
		g = gg
		goto a
	}
	nL = 0
	M7 = Fn3380(m, nK, nL, nL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = M7
	if M7 == nL {
		goto dG
	}
	nM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	M8 = *(*int32)(unsafe.Add(a, uint32(nM)))
	if 1073741823 < M8 {
		goto dH
	}
	M9 = M8 + -1
	*(*int32)(unsafe.Add(a, uint32(nM))) = M9
	if M9 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, nM)
	a = m.M
dH:
	Na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Na
	aLa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aLb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aLc = m.Env.PyObject_SetItem(m, bf, aLa, aLb)
	a = m.M
	if aLc < Na {
		goto dG
	}
	Nb = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Nb {
		goto dI
	}
	Nc = Nb + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = Nc
	if Nc != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
dI:
	nN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Nd = *(*int32)(unsafe.Add(a, uint32(nN)))
	if 1073741823 < Nd {
		goto dJ
	}
	Ne = Nd + -1
	*(*int32)(unsafe.Add(a, uint32(nN))) = Ne
	if Ne != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, nN)
	a = m.M
dJ:
	Nf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Nf
	nO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ng = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < Ng {
		goto dK
	}
	Nh = Ng + -1
	*(*int32)(unsafe.Add(a, uint32(nO))) = Nh
	if Nh != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, nO)
	a = m.M
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dJ = m.G1
	aLd = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[380])))
	aLe = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[58])))
	aLf = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1])))
	aLg = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[381])))
	nP = Fn3377(m, dJ+779912, aLd, aLe, aLf, aLg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nP
	if nP != 0 {
		goto oO
	}
	j = Nf
	k = 1369
	goto c
dG:
	r = bf
	s = M5
	t = gg
	goto e
oO:
	aLh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nP)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLi = *(*int32)(unsafe.Add(a, uint32(nQ)+4))
	aLj = m.G9
	aLk = m.G1
	Ni = *(*int32)(unsafe.Add(a, uint32(aLk)+uint32(_consts[251])))
	Nj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aLi != aLj {
		goto oP
	}
	aLl = m.Env.PyDict_SetItem(m, nQ, Ni, Nj)
	a = m.M
	Nk = aLl
oQ:
	Nl = 0
	dK = 1
	if Nl <= Nk {
		goto oR
	}
	C = 1369
	D = Nl
	E = dK
	goto i
oP:
	aLm = m.Env.PyObject_SetItem(m, nQ, Ni, Nj)
	a = m.M
	Nk = aLm
	goto oQ
oR:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Nm = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < Nm {
		goto dL
	}
	Nn = Nm + -1
	*(*int32)(unsafe.Add(a, uint32(nR))) = Nn
	if Nn != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, nR)
	a = m.M
dL:
	No = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = No
	aLn = m.G1
	aLo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLp = *(*int32)(unsafe.Add(a, uint32(aLn)+uint32(_consts[251])))
	Np = m.Env.PyObject_GetItem(m, aLo, aLp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Np
	if Np != 0 {
		goto oS
	}
	aLq = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aLr = *(*int32)(unsafe.Add(a, uint32(aLq)+uint32(_consts[251])))
	Nq = Fn3367(m, aLr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Nq
	if Nq == 0 {
		j = No
		k = 1374
		goto c
	}
oS:
	aLs = m.G1
	aLt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLu = *(*int32)(unsafe.Add(a, uint32(aLs)+uint32(_consts[298])))
	Nr = m.Env.PyObject_GetItem(m, aLt, aLu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Nr
	if Nr != 0 {
		goto oT
	}
	aLv = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aLw = *(*int32)(unsafe.Add(a, uint32(aLv)+uint32(_consts[298])))
	Ns = Fn3367(m, aLw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ns
	if Ns == 0 {
		u = 1374
		v = dK
		goto f
	}
oT:
	nS = 1374
	aLx = m.G1
	aLy = *(*int32)(unsafe.Add(a, uint32(aLx)+uint32(_consts[199])))
	bR = Fn3367(m, aLy)
	a = m.M
	if bR == 0 {
		u = nS
		v = dK
		goto f
	}
	Nt = 0
	Nu = Fn3380(m, bR, Nt, Nt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nu
	if Nu == 0 {
		r = bR
		s = nS
		t = dK
		goto e
	}
	Nv = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Nv {
		goto dM
	}
	Nw = Nv + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Nw
	if Nw != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dM:
	gh = 0
	aLz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aLA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aLB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aLC = m.Env.PyObject_SetItem(m, aLz, aLA, aLB)
	a = m.M
	if aLC < gh {
		c = gh
		d = nS
		e = gh
		f = gh
		g = dK
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Nx = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < Nx {
		goto dN
	}
	Ny = Nx + -1
	*(*int32)(unsafe.Add(a, uint32(nT))) = Ny
	if Ny != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, nT)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	nU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Nz = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < Nz {
		goto dO
	}
	NA = Nz + -1
	*(*int32)(unsafe.Add(a, uint32(nU))) = NA
	if NA != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, nU)
	a = m.M
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	nV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	NB = *(*int32)(unsafe.Add(a, uint32(nV)))
	if 1073741823 < NB {
		goto dP
	}
	NC = NB + -1
	*(*int32)(unsafe.Add(a, uint32(nV))) = NC
	if NC != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, nV)
	a = m.M
dP:
	ND = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ND
	dL = m.G1
	aLD = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[382])))
	aLE = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[58])))
	aLF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[1])))
	aLG = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[383])))
	nW = Fn3377(m, dL+779928, aLD, aLE, aLF, aLG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nW
	if nW == 0 {
		j = ND
		k = 1376
		goto c
	}
	aLH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nW)
	a = m.M
	nX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLI = *(*int32)(unsafe.Add(a, uint32(nX)+4))
	aLJ = m.G9
	aLK = m.G1
	NE = *(*int32)(unsafe.Add(a, uint32(aLK)+uint32(_consts[384])))
	NF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aLI != aLJ {
		goto oU
	}
	aLL = m.Env.PyDict_SetItem(m, nX, NE, NF)
	a = m.M
	NG = aLL
oV:
	NH = 0
	dM = 1
	if NH <= NG {
		goto oW
	}
	C = 1376
	D = NH
	E = dM
	goto i
oU:
	aLM = m.Env.PyObject_SetItem(m, nX, NE, NF)
	a = m.M
	NG = aLM
	goto oV
oW:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	NI = *(*int32)(unsafe.Add(a, uint32(nY)))
	if 1073741823 < NI {
		goto dQ
	}
	NJ = NI + -1
	*(*int32)(unsafe.Add(a, uint32(nY))) = NJ
	if NJ != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, nY)
	a = m.M
dQ:
	NK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = NK
	aLN = m.G1
	aLO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLP = *(*int32)(unsafe.Add(a, uint32(aLN)+uint32(_consts[384])))
	NL = m.Env.PyObject_GetItem(m, aLO, aLP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = NL
	if NL != 0 {
		goto oX
	}
	aLQ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aLR = *(*int32)(unsafe.Add(a, uint32(aLQ)+uint32(_consts[384])))
	NM = Fn3367(m, aLR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = NM
	if NM == 0 {
		j = NK
		k = 1383
		goto c
	}
oX:
	aLS = m.G1
	aLT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLU = *(*int32)(unsafe.Add(a, uint32(aLS)+uint32(_consts[298])))
	NN = m.Env.PyObject_GetItem(m, aLT, aLU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = NN
	if NN != 0 {
		goto oY
	}
	aLV = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aLW = *(*int32)(unsafe.Add(a, uint32(aLV)+uint32(_consts[298])))
	NO = Fn3367(m, aLW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = NO
	if NO == 0 {
		u = 1383
		v = dM
		goto f
	}
oY:
	aLX = m.G1
	aLY = *(*int32)(unsafe.Add(a, uint32(aLX)+uint32(_consts[90])))
	nZ = Fn3367(m, aLY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nZ
	n0 = 1383
	if nZ == 0 {
		u = n0
		v = dM
		goto f
	}
	n1 = 0
	bS = Fn3380(m, nZ, n1, n1)
	a = m.M
	if bS == n1 {
		x = n0
		y = dM
		goto g
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	NP = *(*int32)(unsafe.Add(a, uint32(n2)))
	if 1073741823 < NP {
		goto dR
	}
	NQ = NP + -1
	*(*int32)(unsafe.Add(a, uint32(n2))) = NQ
	if NQ != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, n2)
	a = m.M
dR:
	NR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = NR
	aLZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aL0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aL1 = m.Env.PyObject_SetItem(m, aLZ, bS, aL0)
	a = m.M
	if !(NR <= aL1) {
		r = bS
		s = n0
		t = dM
		goto e
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	NS = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < NS {
		goto dS
	}
	NT = NS + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = NT
	if NT != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, n3)
	a = m.M
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	NU = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < NU {
		goto dT
	}
	NV = NU + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = NV
	if NV != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
dT:
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	NW = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < NW {
		goto dU
	}
	NX = NW + -1
	*(*int32)(unsafe.Add(a, uint32(n4))) = NX
	if NX != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
dU:
	NY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = NY
	dN = m.G1
	aL2 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[385])))
	aL3 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[58])))
	aL4 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	aL5 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[386])))
	n5 = Fn3377(m, dN+779944, aL2, aL3, aL4, aL5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n5
	if n5 == 0 {
		j = NY
		k = 1385
		goto c
	}
	aL6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n5)
	a = m.M
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aL7 = *(*int32)(unsafe.Add(a, uint32(n6)+4))
	aL8 = m.G9
	aL9 = m.G1
	NZ = *(*int32)(unsafe.Add(a, uint32(aL9)+uint32(_consts[387])))
	N0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL7 != aL8 {
		goto oZ
	}
	aMa = m.Env.PyDict_SetItem(m, n6, NZ, N0)
	a = m.M
	N1 = aMa
o0:
	N2 = 0
	gi = 1
	if N2 <= N1 {
		goto o1
	}
	C = 1385
	D = N2
	E = gi
	goto i
oZ:
	aMb = m.Env.PyObject_SetItem(m, n6, NZ, N0)
	a = m.M
	N1 = aMb
	goto o0
o1:
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N3 = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < N3 {
		goto dV
	}
	N4 = N3 + -1
	*(*int32)(unsafe.Add(a, uint32(n7))) = N4
	if N4 != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, n7)
	a = m.M
dV:
	N5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N5
	aMc = m.G1
	aMd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aMe = *(*int32)(unsafe.Add(a, uint32(aMc)+uint32(_consts[387])))
	N6 = m.Env.PyObject_GetItem(m, aMd, aMe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N6
	if N6 != 0 {
		goto o2
	}
	aMf = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aMg = *(*int32)(unsafe.Add(a, uint32(aMf)+uint32(_consts[387])))
	N7 = Fn3367(m, aMg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N7
	if N7 == 0 {
		j = N5
		k = 1388
		goto c
	}
o2:
	aMh = m.G1
	aMi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aMj = *(*int32)(unsafe.Add(a, uint32(aMh)+uint32(_consts[298])))
	N8 = m.Env.PyObject_GetItem(m, aMi, aMj)
	a = m.M
	if N8 != 0 {
		bg = N8
		goto dW
	}
	aMk = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aMl = *(*int32)(unsafe.Add(a, uint32(aMk)+uint32(_consts[298])))
	N9 = Fn3367(m, aMl)
	a = m.M
	if N9 != 0 {
		bg = N9
		goto dW
	}
	u = 1388
	v = gi
	goto f
dW:
	aMm = m.G1
	aMn = *(*int32)(unsafe.Add(a, uint32(aMm)+uint32(_consts[92])))
	n8 = Fn3367(m, aMn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n8
	Oa = 1388
	if n8 == 0 {
		Ob = 0
		c = bg
		d = Oa
		e = Ob
		f = Ob
		g = gi
		goto a
	}
	n9 = 0
	Oc = Fn3380(m, n8, n9, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Oc
	if Oc == n9 {
		goto dX
	}
	oa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Od = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < Od {
		goto dY
	}
	Oe = Od + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = Oe
	if Oe != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
dY:
	Of = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Of
	aMo = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aMp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aMq = m.Env.PyObject_SetItem(m, bg, aMo, aMp)
	a = m.M
	if aMq < Of {
		goto dX
	}
	Og = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Og {
		goto dZ
	}
	Oh = Og + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Oh
	if Oh != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dZ:
	ob = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Oi = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1073741823 < Oi {
		goto d0
	}
	Oj = Oi + -1
	*(*int32)(unsafe.Add(a, uint32(ob))) = Oj
	if Oj != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, ob)
	a = m.M
d0:
	Ok = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ok
	oc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ol = *(*int32)(unsafe.Add(a, uint32(oc)))
	if 1073741823 < Ol {
		goto d1
	}
	Om = Ol + -1
	*(*int32)(unsafe.Add(a, uint32(oc))) = Om
	if Om != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, oc)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dO = m.G1
	aMr = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[388])))
	aMs = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[58])))
	aMt = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[1])))
	aMu = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[389])))
	od = Fn3377(m, dO+779960, aMr, aMs, aMt, aMu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = od
	if od != 0 {
		goto o3
	}
	j = Ok
	k = 1390
	goto c
dX:
	r = bg
	s = Oa
	t = gi
	goto e
o3:
	aMv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, od)
	a = m.M
	oe = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aMw = *(*int32)(unsafe.Add(a, uint32(oe)+4))
	aMx = m.G9
	aMy = m.G1
	On = *(*int32)(unsafe.Add(a, uint32(aMy)+uint32(_consts[390])))
	Oo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aMw != aMx {
		goto o4
	}
	aMz = m.Env.PyDict_SetItem(m, oe, On, Oo)
	a = m.M
	Op = aMz
o5:
	Oq = 0
	dP = 1
	if Oq <= Op {
		goto o6
	}
	C = 1390
	D = Oq
	E = dP
	goto i
o4:
	aMA = m.Env.PyObject_SetItem(m, oe, On, Oo)
	a = m.M
	Op = aMA
	goto o5
o6:
	of = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Or = *(*int32)(unsafe.Add(a, uint32(of)))
	if 1073741823 < Or {
		goto d2
	}
	Os = Or + -1
	*(*int32)(unsafe.Add(a, uint32(of))) = Os
	if Os != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, of)
	a = m.M
d2:
	Ot = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ot
	aMB = m.G1
	aMC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aMD = *(*int32)(unsafe.Add(a, uint32(aMB)+uint32(_consts[390])))
	Ou = m.Env.PyObject_GetItem(m, aMC, aMD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ou
	if Ou != 0 {
		goto o7
	}
	aME = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aMF = *(*int32)(unsafe.Add(a, uint32(aME)+uint32(_consts[390])))
	Ov = Fn3367(m, aMF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ov
	if Ov == 0 {
		j = Ot
		k = 1392
		goto c
	}
o7:
	aMG = m.G1
	aMH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aMI = *(*int32)(unsafe.Add(a, uint32(aMG)+uint32(_consts[298])))
	Ow = m.Env.PyObject_GetItem(m, aMH, aMI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ow
	if Ow != 0 {
		goto o8
	}
	aMJ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aMK = *(*int32)(unsafe.Add(a, uint32(aMJ)+uint32(_consts[298])))
	Ox = Fn3367(m, aMK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ox
	if Ox == 0 {
		u = 1392
		v = dP
		goto f
	}
o8:
	og = 1392
	aML = m.G1
	aMM = *(*int32)(unsafe.Add(a, uint32(aML)+uint32(_consts[88])))
	bT = Fn3367(m, aMM)
	a = m.M
	if bT == 0 {
		u = og
		v = dP
		goto f
	}
	Oy = 0
	Oz = Fn3380(m, bT, Oy, Oy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Oz
	if Oz == 0 {
		r = bT
		s = og
		t = dP
		goto e
	}
	OA = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < OA {
		goto d3
	}
	OB = OA + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = OB
	if OB != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
d3:
	gj = 0
	aMN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aMO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aMP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aMQ = m.Env.PyObject_SetItem(m, aMN, aMO, aMP)
	a = m.M
	if aMQ < gj {
		c = gj
		d = og
		e = gj
		f = gj
		g = dP
		goto a
	}
	oh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	OC = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < OC {
		goto d4
	}
	OD = OC + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = OD
	if OD != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	OE = *(*int32)(unsafe.Add(a, uint32(oi)))
	if 1073741823 < OE {
		goto d5
	}
	OF = OE + -1
	*(*int32)(unsafe.Add(a, uint32(oi))) = OF
	if OF != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, oi)
	a = m.M
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	oj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	OG = *(*int32)(unsafe.Add(a, uint32(oj)))
	if 1073741823 < OG {
		goto d6
	}
	OH = OG + -1
	*(*int32)(unsafe.Add(a, uint32(oj))) = OH
	if OH != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, oj)
	a = m.M
d6:
	OI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = OI
	dQ = m.G1
	aMR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[391])))
	aMS = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[58])))
	aMT = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[1])))
	aMU = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[392])))
	ok = Fn3377(m, dQ+779976, aMR, aMS, aMT, aMU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ok
	if ok == 0 {
		j = OI
		k = 1394
		goto c
	}
	aMV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ok)
	a = m.M
	ol = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aMW = *(*int32)(unsafe.Add(a, uint32(ol)+4))
	aMX = m.G9
	aMY = m.G1
	OJ = *(*int32)(unsafe.Add(a, uint32(aMY)+uint32(_consts[393])))
	OK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aMW != aMX {
		goto o9
	}
	aMZ = m.Env.PyDict_SetItem(m, ol, OJ, OK)
	a = m.M
	OL = aMZ
pa:
	OM = 0
	dR = 1
	if OM <= OL {
		goto pb
	}
	C = 1394
	D = OM
	E = dR
	goto i
o9:
	aM0 = m.Env.PyObject_SetItem(m, ol, OJ, OK)
	a = m.M
	OL = aM0
	goto pa
pb:
	om = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ON = *(*int32)(unsafe.Add(a, uint32(om)))
	if 1073741823 < ON {
		goto d7
	}
	OO = ON + -1
	*(*int32)(unsafe.Add(a, uint32(om))) = OO
	if OO != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, om)
	a = m.M
d7:
	OP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = OP
	aM1 = m.G1
	aM2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aM3 = *(*int32)(unsafe.Add(a, uint32(aM1)+uint32(_consts[393])))
	OQ = m.Env.PyObject_GetItem(m, aM2, aM3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = OQ
	if OQ != 0 {
		goto pc
	}
	aM4 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aM5 = *(*int32)(unsafe.Add(a, uint32(aM4)+uint32(_consts[393])))
	OR = Fn3367(m, aM5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = OR
	if OR == 0 {
		j = OP
		k = 1396
		goto c
	}
pc:
	aM6 = m.G1
	aM7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aM8 = *(*int32)(unsafe.Add(a, uint32(aM6)+uint32(_consts[298])))
	OS = m.Env.PyObject_GetItem(m, aM7, aM8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = OS
	if OS != 0 {
		goto pd
	}
	aM9 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aNa = *(*int32)(unsafe.Add(a, uint32(aM9)+uint32(_consts[298])))
	OT = Fn3367(m, aNa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = OT
	if OT == 0 {
		u = 1396
		v = dR
		goto f
	}
pd:
	aNb = m.G1
	aNc = *(*int32)(unsafe.Add(a, uint32(aNb)+uint32(_consts[170])))
	on = Fn3367(m, aNc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = on
	oo = 1396
	if on == 0 {
		u = oo
		v = dR
		goto f
	}
	op = 0
	bU = Fn3380(m, on, op, op)
	a = m.M
	if bU == op {
		x = oo
		y = dR
		goto g
	}
	oq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	OU = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < OU {
		goto d8
	}
	OV = OU + -1
	*(*int32)(unsafe.Add(a, uint32(oq))) = OV
	if OV != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, oq)
	a = m.M
d8:
	OW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = OW
	aNd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aNe = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aNf = m.Env.PyObject_SetItem(m, aNd, bU, aNe)
	a = m.M
	if !(OW <= aNf) {
		r = bU
		s = oo
		t = dR
		goto e
	}
	or = *(*int32)(unsafe.Add(a, uint32(b)+56))
	OX = *(*int32)(unsafe.Add(a, uint32(or)))
	if 1073741823 < OX {
		goto d9
	}
	OY = OX + -1
	*(*int32)(unsafe.Add(a, uint32(or))) = OY
	if OY != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, or)
	a = m.M
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	OZ = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < OZ {
		goto ea
	}
	O0 = OZ + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = O0
	if O0 != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ea:
	os = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O1 = *(*int32)(unsafe.Add(a, uint32(os)))
	if 1073741823 < O1 {
		goto eb
	}
	O2 = O1 + -1
	*(*int32)(unsafe.Add(a, uint32(os))) = O2
	if O2 != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, os)
	a = m.M
eb:
	O3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O3
	dS = m.G1
	aNg = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[394])))
	aNh = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[58])))
	aNi = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[1])))
	aNj = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[395])))
	ot = Fn3377(m, dS+779992, aNg, aNh, aNi, aNj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ot
	if ot == 0 {
		j = O3
		k = 1398
		goto c
	}
	aNk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ot)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aNl = *(*int32)(unsafe.Add(a, uint32(ou)+4))
	aNm = m.G9
	aNn = m.G1
	O4 = *(*int32)(unsafe.Add(a, uint32(aNn)+uint32(_consts[396])))
	O5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aNl != aNm {
		goto pe
	}
	aNo = m.Env.PyDict_SetItem(m, ou, O4, O5)
	a = m.M
	O6 = aNo
pf:
	O7 = 0
	gk = 1
	if O7 <= O6 {
		goto pg
	}
	C = 1398
	D = O7
	E = gk
	goto i
pe:
	aNp = m.Env.PyObject_SetItem(m, ou, O4, O5)
	a = m.M
	O6 = aNp
	goto pf
pg:
	ov = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O8 = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < O8 {
		goto ec
	}
	O9 = O8 + -1
	*(*int32)(unsafe.Add(a, uint32(ov))) = O9
	if O9 != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, ov)
	a = m.M
ec:
	Pa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Pa
	aNq = m.G1
	aNr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aNs = *(*int32)(unsafe.Add(a, uint32(aNq)+uint32(_consts[396])))
	Pb = m.Env.PyObject_GetItem(m, aNr, aNs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Pb
	if Pb != 0 {
		goto ph
	}
	aNt = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aNu = *(*int32)(unsafe.Add(a, uint32(aNt)+uint32(_consts[396])))
	Pc = Fn3367(m, aNu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Pc
	if Pc == 0 {
		j = Pa
		k = 1400
		goto c
	}
ph:
	aNv = m.G1
	aNw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aNx = *(*int32)(unsafe.Add(a, uint32(aNv)+uint32(_consts[298])))
	Pd = m.Env.PyObject_GetItem(m, aNw, aNx)
	a = m.M
	if Pd != 0 {
		bh = Pd
		goto ed
	}
	aNy = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aNz = *(*int32)(unsafe.Add(a, uint32(aNy)+uint32(_consts[298])))
	Pe = Fn3367(m, aNz)
	a = m.M
	if Pe != 0 {
		bh = Pe
		goto ed
	}
	u = 1400
	v = gk
	goto f
ed:
	aNA = m.G1
	aNB = *(*int32)(unsafe.Add(a, uint32(aNA)+uint32(_consts[168])))
	ow = Fn3367(m, aNB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ow
	Pf = 1400
	if ow == 0 {
		Pg = 0
		c = bh
		d = Pf
		e = Pg
		f = Pg
		g = gk
		goto a
	}
	ox = 0
	Ph = Fn3380(m, ow, ox, ox)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ph
	if Ph == ox {
		goto ee
	}
	oy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Pi = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < Pi {
		goto ef
	}
	Pj = Pi + -1
	*(*int32)(unsafe.Add(a, uint32(oy))) = Pj
	if Pj != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, oy)
	a = m.M
ef:
	Pk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Pk
	aNC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aND = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aNE = m.Env.PyObject_SetItem(m, bh, aNC, aND)
	a = m.M
	if aNE < Pk {
		goto ee
	}
	Pl = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Pl {
		goto eg
	}
	Pm = Pl + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Pm
	if Pm != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
eg:
	oz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Pn = *(*int32)(unsafe.Add(a, uint32(oz)))
	if 1073741823 < Pn {
		goto eh
	}
	Po = Pn + -1
	*(*int32)(unsafe.Add(a, uint32(oz))) = Po
	if Po != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, oz)
	a = m.M
eh:
	Pp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Pp
	oA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Pq = *(*int32)(unsafe.Add(a, uint32(oA)))
	if 1073741823 < Pq {
		goto ei
	}
	Pr = Pq + -1
	*(*int32)(unsafe.Add(a, uint32(oA))) = Pr
	if Pr != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, oA)
	a = m.M
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dT = m.G1
	aNF = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[397])))
	aNG = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[58])))
	aNH = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	aNI = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[398])))
	oB = Fn3377(m, dT+780008, aNF, aNG, aNH, aNI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oB
	if oB != 0 {
		goto pi
	}
	j = Pp
	k = 1402
	goto c
ee:
	r = bh
	s = Pf
	t = gk
	goto e
pi:
	aNJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oB)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aNK = *(*int32)(unsafe.Add(a, uint32(oC)+4))
	aNL = m.G9
	aNM = m.G1
	Ps = *(*int32)(unsafe.Add(a, uint32(aNM)+uint32(_consts[399])))
	Pt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aNK != aNL {
		goto pj
	}
	aNN = m.Env.PyDict_SetItem(m, oC, Ps, Pt)
	a = m.M
	Pu = aNN
pk:
	Pv = 0
	dU = 1
	if Pv <= Pu {
		goto pl
	}
	C = 1402
	D = Pv
	E = dU
	goto i
pj:
	aNO = m.Env.PyObject_SetItem(m, oC, Ps, Pt)
	a = m.M
	Pu = aNO
	goto pk
pl:
	oD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Pw = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < Pw {
		goto ej
	}
	Px = Pw + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = Px
	if Px != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, oD)
	a = m.M
ej:
	Py = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Py
	aNP = m.G1
	aNQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aNR = *(*int32)(unsafe.Add(a, uint32(aNP)+uint32(_consts[399])))
	Pz = m.Env.PyObject_GetItem(m, aNQ, aNR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Pz
	if Pz != 0 {
		goto pm
	}
	aNS = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aNT = *(*int32)(unsafe.Add(a, uint32(aNS)+uint32(_consts[399])))
	PA = Fn3367(m, aNT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = PA
	if PA == 0 {
		j = Py
		k = 1411
		goto c
	}
pm:
	aNU = m.G1
	aNV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aNW = *(*int32)(unsafe.Add(a, uint32(aNU)+uint32(_consts[298])))
	PB = m.Env.PyObject_GetItem(m, aNV, aNW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = PB
	if PB != 0 {
		goto pn
	}
	aNX = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aNY = *(*int32)(unsafe.Add(a, uint32(aNX)+uint32(_consts[298])))
	PC = Fn3367(m, aNY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = PC
	if PC == 0 {
		u = 1411
		v = dU
		goto f
	}
pn:
	oE = 1411
	aNZ = m.G1
	aN0 = *(*int32)(unsafe.Add(a, uint32(aNZ)+uint32(_consts[78])))
	bV = Fn3367(m, aN0)
	a = m.M
	if bV == 0 {
		u = oE
		v = dU
		goto f
	}
	PD = 0
	PE = Fn3380(m, bV, PD, PD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = PE
	if PE == 0 {
		r = bV
		s = oE
		t = dU
		goto e
	}
	PF = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < PF {
		goto ek
	}
	PG = PF + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = PG
	if PG != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ek:
	gl = 0
	aN1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aN2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN4 = m.Env.PyObject_SetItem(m, aN1, aN2, aN3)
	a = m.M
	if aN4 < gl {
		c = gl
		d = oE
		e = gl
		f = gl
		g = dU
		goto a
	}
	oF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	PH = *(*int32)(unsafe.Add(a, uint32(oF)))
	if 1073741823 < PH {
		goto el
	}
	PI = PH + -1
	*(*int32)(unsafe.Add(a, uint32(oF))) = PI
	if PI != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, oF)
	a = m.M
el:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	oG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PJ = *(*int32)(unsafe.Add(a, uint32(oG)))
	if 1073741823 < PJ {
		goto em
	}
	PK = PJ + -1
	*(*int32)(unsafe.Add(a, uint32(oG))) = PK
	if PK != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, oG)
	a = m.M
em:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	oH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	PL = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < PL {
		goto en
	}
	PM = PL + -1
	*(*int32)(unsafe.Add(a, uint32(oH))) = PM
	if PM != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, oH)
	a = m.M
en:
	PN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = PN
	dV = m.G1
	aN5 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[400])))
	aN6 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[58])))
	aN7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	aN8 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[401])))
	oI = Fn3377(m, dV+780024, aN5, aN6, aN7, aN8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oI
	if oI == 0 {
		j = PN
		k = 1413
		goto c
	}
	aN9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oI)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aOa = *(*int32)(unsafe.Add(a, uint32(oJ)+4))
	aOb = m.G9
	aOc = m.G1
	PO = *(*int32)(unsafe.Add(a, uint32(aOc)+uint32(_consts[402])))
	PP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aOa != aOb {
		goto po
	}
	aOd = m.Env.PyDict_SetItem(m, oJ, PO, PP)
	a = m.M
	PQ = aOd
pp:
	PR = 0
	dW = 1
	if PR <= PQ {
		goto pq
	}
	C = 1413
	D = PR
	E = dW
	goto i
po:
	aOe = m.Env.PyObject_SetItem(m, oJ, PO, PP)
	a = m.M
	PQ = aOe
	goto pp
pq:
	oK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	PS = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < PS {
		goto eo
	}
	PT = PS + -1
	*(*int32)(unsafe.Add(a, uint32(oK))) = PT
	if PT != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, oK)
	a = m.M
eo:
	PU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = PU
	aOf = m.G1
	aOg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aOh = *(*int32)(unsafe.Add(a, uint32(aOf)+uint32(_consts[402])))
	PV = m.Env.PyObject_GetItem(m, aOg, aOh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = PV
	if PV != 0 {
		goto pr
	}
	aOi = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aOj = *(*int32)(unsafe.Add(a, uint32(aOi)+uint32(_consts[402])))
	PW = Fn3367(m, aOj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = PW
	if PW == 0 {
		j = PU
		k = 1415
		goto c
	}
pr:
	aOk = m.G1
	aOl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aOm = *(*int32)(unsafe.Add(a, uint32(aOk)+uint32(_consts[298])))
	PX = m.Env.PyObject_GetItem(m, aOl, aOm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = PX
	if PX != 0 {
		goto ps
	}
	aOn = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aOo = *(*int32)(unsafe.Add(a, uint32(aOn)+uint32(_consts[298])))
	PY = Fn3367(m, aOo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = PY
	if PY == 0 {
		u = 1415
		v = dW
		goto f
	}
ps:
	aOp = m.G1
	aOq = *(*int32)(unsafe.Add(a, uint32(aOp)+uint32(_consts[80])))
	oL = Fn3367(m, aOq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oL
	oM = 1415
	if oL == 0 {
		u = oM
		v = dW
		goto f
	}
	oN = 0
	bW = Fn3380(m, oL, oN, oN)
	a = m.M
	if bW == oN {
		x = oM
		y = dW
		goto g
	}
	oO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	PZ = *(*int32)(unsafe.Add(a, uint32(oO)))
	if 1073741823 < PZ {
		goto ep
	}
	P0 = PZ + -1
	*(*int32)(unsafe.Add(a, uint32(oO))) = P0
	if P0 != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, oO)
	a = m.M
ep:
	P1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P1
	aOr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aOs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aOt = m.Env.PyObject_SetItem(m, aOr, bW, aOs)
	a = m.M
	if !(P1 <= aOt) {
		r = bW
		s = oM
		t = dW
		goto e
	}
	oP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P2 = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < P2 {
		goto eq
	}
	P3 = P2 + -1
	*(*int32)(unsafe.Add(a, uint32(oP))) = P3
	if P3 != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, oP)
	a = m.M
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	P4 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < P4 {
		goto er
	}
	P5 = P4 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = P5
	if P5 != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
er:
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P6 = *(*int32)(unsafe.Add(a, uint32(oQ)))
	if 1073741823 < P6 {
		goto es
	}
	P7 = P6 + -1
	*(*int32)(unsafe.Add(a, uint32(oQ))) = P7
	if P7 != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, oQ)
	a = m.M
es:
	P8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P8
	dX = m.G1
	aOu = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[403])))
	aOv = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[58])))
	aOw = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[1])))
	aOx = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[404])))
	oR = Fn3377(m, dX+780040, aOu, aOv, aOw, aOx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oR
	if oR == 0 {
		j = P8
		k = 1417
		goto c
	}
	aOy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oR)
	a = m.M
	oS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aOz = *(*int32)(unsafe.Add(a, uint32(oS)+4))
	aOA = m.G9
	aOB = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(aOB)+uint32(_consts[405])))
	Qa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aOz != aOA {
		goto pt
	}
	aOC = m.Env.PyDict_SetItem(m, oS, P9, Qa)
	a = m.M
	Qb = aOC
pu:
	Qc = 0
	gm = 1
	if Qc <= Qb {
		goto pv
	}
	C = 1417
	D = Qc
	E = gm
	goto i
pt:
	aOD = m.Env.PyObject_SetItem(m, oS, P9, Qa)
	a = m.M
	Qb = aOD
	goto pu
pv:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Qd = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < Qd {
		goto et
	}
	Qe = Qd + -1
	*(*int32)(unsafe.Add(a, uint32(oT))) = Qe
	if Qe != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, oT)
	a = m.M
et:
	Qf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Qf
	aOE = m.G1
	aOF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aOG = *(*int32)(unsafe.Add(a, uint32(aOE)+uint32(_consts[405])))
	Qg = m.Env.PyObject_GetItem(m, aOF, aOG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Qg
	if Qg != 0 {
		goto pw
	}
	aOH = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aOI = *(*int32)(unsafe.Add(a, uint32(aOH)+uint32(_consts[405])))
	Qh = Fn3367(m, aOI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Qh
	if Qh == 0 {
		j = Qf
		k = 1419
		goto c
	}
pw:
	aOJ = m.G1
	aOK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aOL = *(*int32)(unsafe.Add(a, uint32(aOJ)+uint32(_consts[298])))
	Qi = m.Env.PyObject_GetItem(m, aOK, aOL)
	a = m.M
	if Qi != 0 {
		bi = Qi
		goto eu
	}
	aOM = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aON = *(*int32)(unsafe.Add(a, uint32(aOM)+uint32(_consts[298])))
	Qj = Fn3367(m, aON)
	a = m.M
	if Qj != 0 {
		bi = Qj
		goto eu
	}
	u = 1419
	v = gm
	goto f
eu:
	aOO = m.G1
	aOP = *(*int32)(unsafe.Add(a, uint32(aOO)+uint32(_consts[82])))
	oU = Fn3367(m, aOP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oU
	Qk = 1419
	if oU == 0 {
		Ql = 0
		c = bi
		d = Qk
		e = Ql
		f = Ql
		g = gm
		goto a
	}
	oV = 0
	Qm = Fn3380(m, oU, oV, oV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Qm
	if Qm == oV {
		goto ev
	}
	oW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Qn = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < Qn {
		goto ew
	}
	Qo = Qn + -1
	*(*int32)(unsafe.Add(a, uint32(oW))) = Qo
	if Qo != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, oW)
	a = m.M
ew:
	Qp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Qp
	aOQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aOR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aOS = m.Env.PyObject_SetItem(m, bi, aOQ, aOR)
	a = m.M
	if aOS < Qp {
		goto ev
	}
	Qq = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Qq {
		goto ex
	}
	Qr = Qq + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Qr
	if Qr != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ex:
	oX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Qs = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < Qs {
		goto ey
	}
	Qt = Qs + -1
	*(*int32)(unsafe.Add(a, uint32(oX))) = Qt
	if Qt != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, oX)
	a = m.M
ey:
	Qu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Qu
	oY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Qv = *(*int32)(unsafe.Add(a, uint32(oY)))
	if 1073741823 < Qv {
		goto ez
	}
	Qw = Qv + -1
	*(*int32)(unsafe.Add(a, uint32(oY))) = Qw
	if Qw != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, oY)
	a = m.M
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dY = m.G1
	aOT = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[406])))
	aOU = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[58])))
	aOV = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1])))
	aOW = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[407])))
	oZ = Fn3377(m, dY+780056, aOT, aOU, aOV, aOW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oZ
	if oZ != 0 {
		goto px
	}
	j = Qu
	k = 1421
	goto c
ev:
	r = bi
	s = Qk
	t = gm
	goto e
px:
	aOX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oZ)
	a = m.M
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aOY = *(*int32)(unsafe.Add(a, uint32(o0)+4))
	aOZ = m.G9
	aO0 = m.G1
	Qx = *(*int32)(unsafe.Add(a, uint32(aO0)+uint32(_consts[408])))
	Qy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aOY != aOZ {
		goto py
	}
	aO1 = m.Env.PyDict_SetItem(m, o0, Qx, Qy)
	a = m.M
	Qz = aO1
pz:
	QA = 0
	dZ = 1
	if QA <= Qz {
		goto pA
	}
	QB = 0
	c = QB
	d = 1421
	e = QB
	f = QA
	g = dZ
	goto a
py:
	aO2 = m.Env.PyObject_SetItem(m, o0, Qx, Qy)
	a = m.M
	Qz = aO2
	goto pz
pA:
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	QC = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < QC {
		goto eA
	}
	QD = QC + -1
	*(*int32)(unsafe.Add(a, uint32(o1))) = QD
	if QD != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, o1)
	a = m.M
eA:
	QE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = QE
	aO3 = m.G1
	aO4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aO5 = *(*int32)(unsafe.Add(a, uint32(aO3)+uint32(_consts[408])))
	QF = m.Env.PyObject_GetItem(m, aO4, aO5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = QF
	if QF != 0 {
		goto pB
	}
	aO6 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aO7 = *(*int32)(unsafe.Add(a, uint32(aO6)+uint32(_consts[408])))
	QG = Fn3367(m, aO7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = QG
	if QG == 0 {
		j = QE
		k = 1423
		goto c
	}
pB:
	aO8 = m.G1
	aO9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aPa = *(*int32)(unsafe.Add(a, uint32(aO8)+uint32(_consts[298])))
	QH = m.Env.PyObject_GetItem(m, aO9, aPa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = QH
	if QH != 0 {
		goto pC
	}
	aPb = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aPc = *(*int32)(unsafe.Add(a, uint32(aPb)+uint32(_consts[298])))
	QI = Fn3367(m, aPc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = QI
	if QI == 0 {
		o2 = 0
		c = o2
		d = 1423
		e = o2
		f = o2
		g = dZ
		goto a
	}
pC:
	o3 = 1423
	aPd = m.G1
	aPe = *(*int32)(unsafe.Add(a, uint32(aPd)+uint32(_consts[86])))
	bX = Fn3367(m, aPe)
	a = m.M
	if bX == 0 {
		u = o3
		v = dZ
		goto f
	}
	QJ = 0
	QK = Fn3380(m, bX, QJ, QJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = QK
	if QK == 0 {
		r = bX
		s = o3
		t = dZ
		goto e
	}
	QL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < QL {
		goto eB
	}
	QM = QL + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = QM
	if QM != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
eB:
	gn = 0
	aPf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aPg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aPh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aPi = m.Env.PyObject_SetItem(m, aPf, aPg, aPh)
	a = m.M
	if aPi < gn {
		c = gn
		d = o3
		e = gn
		f = gn
		g = dZ
		goto a
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	QN = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < QN {
		goto eC
	}
	QO = QN + -1
	*(*int32)(unsafe.Add(a, uint32(o4))) = QO
	if QO != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, o4)
	a = m.M
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QP = *(*int32)(unsafe.Add(a, uint32(o5)))
	if 1073741823 < QP {
		goto eD
	}
	QQ = QP + -1
	*(*int32)(unsafe.Add(a, uint32(o5))) = QQ
	if QQ != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, o5)
	a = m.M
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	QR = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < QR {
		goto eE
	}
	QS = QR + -1
	*(*int32)(unsafe.Add(a, uint32(o6))) = QS
	if QS != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
eE:
	QT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = QT
	d0 = m.G1
	aPj = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[409])))
	aPk = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[58])))
	aPl = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[1])))
	aPm = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[410])))
	o7 = Fn3377(m, d0+780072, aPj, aPk, aPl, aPm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o7
	if o7 == 0 {
		j = QT
		k = 1425
		goto c
	}
	aPn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o7)
	a = m.M
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aPo = *(*int32)(unsafe.Add(a, uint32(o8)+4))
	aPp = m.G9
	aPq = m.G1
	QU = *(*int32)(unsafe.Add(a, uint32(aPq)+uint32(_consts[411])))
	QV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aPo != aPp {
		goto pD
	}
	aPr = m.Env.PyDict_SetItem(m, o8, QU, QV)
	a = m.M
	QW = aPr
pE:
	QX = 0
	gp = 1
	if QX <= QW {
		goto pF
	}
	QY = 0
	c = QY
	d = 1425
	e = QY
	f = QX
	g = gp
	goto a
pD:
	aPs = m.Env.PyObject_SetItem(m, o8, QU, QV)
	a = m.M
	QW = aPs
	goto pE
pF:
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	QZ = *(*int32)(unsafe.Add(a, uint32(o9)))
	if 1073741823 < QZ {
		goto eF
	}
	Q0 = QZ + -1
	*(*int32)(unsafe.Add(a, uint32(o9))) = Q0
	if Q0 != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, o9)
	a = m.M
eF:
	Q1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q1
	aPt = m.G1
	aPu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aPv = *(*int32)(unsafe.Add(a, uint32(aPt)+uint32(_consts[411])))
	Q2 = m.Env.PyObject_GetItem(m, aPu, aPv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q2
	if Q2 != 0 {
		goto pG
	}
	aPw = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aPx = *(*int32)(unsafe.Add(a, uint32(aPw)+uint32(_consts[411])))
	Q3 = Fn3367(m, aPx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q3
	if Q3 == 0 {
		j = Q1
		k = 1430
		goto c
	}
pG:
	aPy = m.G1
	aPz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aPA = *(*int32)(unsafe.Add(a, uint32(aPy)+uint32(_consts[298])))
	Q4 = m.Env.PyObject_GetItem(m, aPz, aPA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q4
	if Q4 != 0 {
		goto pH
	}
	aPB = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aPC = *(*int32)(unsafe.Add(a, uint32(aPB)+uint32(_consts[298])))
	Q5 = Fn3367(m, aPC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q5
	if Q5 == 0 {
		goto eG
	}
pH:
	aPD = m.G1
	aPE = *(*int32)(unsafe.Add(a, uint32(aPD)+uint32(_consts[84])))
	pa = Fn3367(m, aPE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pa
	if pa == 0 {
		goto eG
	}
	Q6 = 0
	bY = Fn3380(m, pa, Q6, Q6)
	a = m.M
	if bY != 0 {
		goto pI
	}
	pb = 0
	c = pb
	d = 1430
	e = pb
	f = pb
	g = gp
	goto a
eG:
	y7 = 0
	c = y7
	d = 1430
	e = y7
	f = y7
	g = gp
	goto a
pI:
	pc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Q7 = *(*int32)(unsafe.Add(a, uint32(pc)))
	if 1073741823 < Q7 {
		goto eH
	}
	Q8 = Q7 + -1
	*(*int32)(unsafe.Add(a, uint32(pc))) = Q8
	if Q8 != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, pc)
	a = m.M
eH:
	Q9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q9
	aPF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aPG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aPH = m.Env.PyObject_SetItem(m, aPF, bY, aPG)
	a = m.M
	if !(Q9 <= aPH) {
		Ra = 0
		c = bY
		d = 1430
		e = Ra
		f = Ra
		g = gp
		goto a
	}
	pd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Rb = *(*int32)(unsafe.Add(a, uint32(pd)))
	if 1073741823 < Rb {
		goto eI
	}
	Rc = Rb + -1
	*(*int32)(unsafe.Add(a, uint32(pd))) = Rc
	if Rc != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, pd)
	a = m.M
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Rd = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Rd {
		goto eJ
	}
	Re = Rd + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Re
	if Re != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
eJ:
	pe = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Rf = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < Rf {
		goto eK
	}
	Rg = Rf + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = Rg
	if Rg != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
eK:
	Rh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Rh
	d1 = m.G1
	aPI = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[412])))
	aPJ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[58])))
	aPK = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[1])))
	aPL = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[413])))
	pf = Fn3377(m, d1+780088, aPI, aPJ, aPK, aPL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pf
	if pf == 0 {
		j = Rh
		k = 1432
		goto c
	}
	aPM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pf)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aPN = *(*int32)(unsafe.Add(a, uint32(pg)+4))
	aPO = m.G9
	aPP = m.G1
	Ri = *(*int32)(unsafe.Add(a, uint32(aPP)+uint32(_consts[414])))
	Rj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aPN != aPO {
		goto pJ
	}
	aPQ = m.Env.PyDict_SetItem(m, pg, Ri, Rj)
	a = m.M
	Rk = aPQ
pK:
	ph = 1
	if 0 <= Rk {
		goto pL
	}
	pi = 0
	c = pi
	d = 1432
	e = pi
	f = pi
	g = ph
	goto a
pJ:
	aPR = m.Env.PyObject_SetItem(m, pg, Ri, Rj)
	a = m.M
	Rk = aPR
	goto pK
pL:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Rl = *(*int32)(unsafe.Add(a, uint32(pj)))
	if 1073741823 < Rl {
		goto eL
	}
	Rm = Rl + -1
	*(*int32)(unsafe.Add(a, uint32(pj))) = Rm
	if Rm != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, pj)
	a = m.M
eL:
	Rn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Rn
	aPS = m.G1
	aPT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aPU = *(*int32)(unsafe.Add(a, uint32(aPS)+uint32(_consts[414])))
	Ro = m.Env.PyObject_GetItem(m, aPT, aPU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ro
	if Ro != 0 {
		goto pM
	}
	aPV = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aPW = *(*int32)(unsafe.Add(a, uint32(aPV)+uint32(_consts[414])))
	Rp = Fn3367(m, aPW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Rp
	if Rp == 0 {
		j = Rn
		k = 1436
		goto c
	}
pM:
	aPX = m.G1
	aPY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aPZ = *(*int32)(unsafe.Add(a, uint32(aPX)+uint32(_consts[298])))
	Rq = m.Env.PyObject_GetItem(m, aPY, aPZ)
	a = m.M
	if Rq != 0 {
		bj = Rq
		goto eM
	}
	aP0 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aP1 = *(*int32)(unsafe.Add(a, uint32(aP0)+uint32(_consts[298])))
	Rr = Fn3367(m, aP1)
	a = m.M
	if Rr != 0 {
		bj = Rr
		goto eM
	}
	anF = 0
pN:
	anG = 0
	c = anF
	d = 1436
	e = anG
	f = anG
	g = ph
	goto a
eM:
	aP2 = m.G1
	aP3 = *(*int32)(unsafe.Add(a, uint32(aP2)+uint32(_consts[172])))
	pk = Fn3367(m, aP3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pk
	if pk == 0 {
		anF = bj
		goto pN
	}
	pl = 0
	Rs = Fn3380(m, pk, pl, pl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Rs
	if Rs == pl {
		goto eN
	}
	pm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Rt = *(*int32)(unsafe.Add(a, uint32(pm)))
	if 1073741823 < Rt {
		goto eO
	}
	Ru = Rt + -1
	*(*int32)(unsafe.Add(a, uint32(pm))) = Ru
	if Ru != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, pm)
	a = m.M
eO:
	Rv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Rv
	aP4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aP5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP6 = m.Env.PyObject_SetItem(m, bj, aP4, aP5)
	a = m.M
	if aP6 < Rv {
		goto eN
	}
	Rw = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Rw {
		goto eP
	}
	Rx = Rw + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Rx
	if Rx != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
eP:
	pn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ry = *(*int32)(unsafe.Add(a, uint32(pn)))
	if 1073741823 < Ry {
		goto eQ
	}
	Rz = Ry + -1
	*(*int32)(unsafe.Add(a, uint32(pn))) = Rz
	if Rz != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, pn)
	a = m.M
eQ:
	RA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = RA
	po = *(*int32)(unsafe.Add(a, uint32(b)+72))
	RB = *(*int32)(unsafe.Add(a, uint32(po)))
	if 1073741823 < RB {
		goto eR
	}
	RC = RB + -1
	*(*int32)(unsafe.Add(a, uint32(po))) = RC
	if RC != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, po)
	a = m.M
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	d2 = m.G1
	aP7 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[415])))
	aP8 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[58])))
	aP9 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[1])))
	aQa = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[416])))
	pp = Fn3377(m, d2+780104, aP7, aP8, aP9, aQa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pp
	if pp != 0 {
		goto pO
	}
	j = RA
	k = 1438
	goto c
eN:
	anE = 0
	c = bj
	d = 1436
	e = anE
	f = anE
	g = ph
	goto a
pO:
	aQb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pp)
	a = m.M
	pq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQc = *(*int32)(unsafe.Add(a, uint32(pq)+4))
	aQd = m.G9
	aQe = m.G1
	RD = *(*int32)(unsafe.Add(a, uint32(aQe)+uint32(_consts[417])))
	RE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQc != aQd {
		goto pP
	}
	aQf = m.Env.PyDict_SetItem(m, pq, RD, RE)
	a = m.M
	RF = aQf
pQ:
	d3 = 1
	if 0 <= RF {
		goto pR
	}
	pr = 0
	c = pr
	d = 1438
	e = pr
	f = pr
	g = d3
	goto a
pP:
	aQg = m.Env.PyObject_SetItem(m, pq, RD, RE)
	a = m.M
	RF = aQg
	goto pQ
pR:
	ps = *(*int32)(unsafe.Add(a, uint32(b)+72))
	RG = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 1073741823 < RG {
		goto eS
	}
	RH = RG + -1
	*(*int32)(unsafe.Add(a, uint32(ps))) = RH
	if RH != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, ps)
	a = m.M
eS:
	RI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = RI
	aQh = m.G1
	aQi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQj = *(*int32)(unsafe.Add(a, uint32(aQh)+uint32(_consts[417])))
	RJ = m.Env.PyObject_GetItem(m, aQi, aQj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = RJ
	if RJ != 0 {
		goto pS
	}
	aQk = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aQl = *(*int32)(unsafe.Add(a, uint32(aQk)+uint32(_consts[417])))
	RK = Fn3367(m, aQl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = RK
	if RK == 0 {
		j = RI
		k = 1445
		goto c
	}
pS:
	aQm = m.G1
	aQn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQo = *(*int32)(unsafe.Add(a, uint32(aQm)+uint32(_consts[298])))
	RL = m.Env.PyObject_GetItem(m, aQn, aQo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = RL
	if RL != 0 {
		goto pT
	}
	aQp = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aQq = *(*int32)(unsafe.Add(a, uint32(aQp)+uint32(_consts[298])))
	RM = Fn3367(m, aQq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = RM
	if RM == 0 {
		pt = 0
		c = pt
		d = 1445
		e = pt
		f = pt
		g = d3
		goto a
	}
pT:
	pu = 1445
	aQr = m.G1
	aQs = *(*int32)(unsafe.Add(a, uint32(aQr)+uint32(_consts[174])))
	bZ = Fn3367(m, aQs)
	a = m.M
	if bZ == 0 {
		fp = pu
		fq = d3
		goto t
	}
	RN = 0
	RO = Fn3380(m, bZ, RN, RN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = RO
	if RO != 0 {
		goto pU
	}
	r = bZ
	s = pu
	t = d3
	goto e
t:
	y6 = 0
	c = y6
	d = fp
	e = y6
	f = y6
	g = fq
	goto a
pU:
	RP = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < RP {
		goto eT
	}
	RQ = RP + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = RQ
	if RQ != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
eT:
	gq = 0
	aQt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aQu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aQw = m.Env.PyObject_SetItem(m, aQt, aQu, aQv)
	a = m.M
	if aQw < gq {
		c = gq
		d = pu
		e = gq
		f = gq
		g = d3
		goto a
	}
	pv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	RR = *(*int32)(unsafe.Add(a, uint32(pv)))
	if 1073741823 < RR {
		goto eU
	}
	RS = RR + -1
	*(*int32)(unsafe.Add(a, uint32(pv))) = RS
	if RS != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, pv)
	a = m.M
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	pw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	RT = *(*int32)(unsafe.Add(a, uint32(pw)))
	if 1073741823 < RT {
		goto eV
	}
	RU = RT + -1
	*(*int32)(unsafe.Add(a, uint32(pw))) = RU
	if RU != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, pw)
	a = m.M
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	px = *(*int32)(unsafe.Add(a, uint32(b)+72))
	RV = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < RV {
		goto eW
	}
	RW = RV + -1
	*(*int32)(unsafe.Add(a, uint32(px))) = RW
	if RW != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, px)
	a = m.M
eW:
	RX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = RX
	d4 = m.G1
	aQx = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[418])))
	aQy = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[58])))
	aQz = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	aQA = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[419])))
	py = Fn3377(m, d4+780120, aQx, aQy, aQz, aQA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = py
	if py == 0 {
		j = RX
		k = 1447
		goto c
	}
	aQB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, py)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQC = *(*int32)(unsafe.Add(a, uint32(pz)+4))
	aQD = m.G9
	aQE = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(aQE)+uint32(_consts[420])))
	RZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQC != aQD {
		goto pV
	}
	aQF = m.Env.PyDict_SetItem(m, pz, RY, RZ)
	a = m.M
	R0 = aQF
pW:
	gr = 1
	if 0 <= R0 {
		goto pX
	}
	pA = 0
	c = pA
	d = 1447
	e = pA
	f = pA
	g = gr
	goto a
pV:
	aQG = m.Env.PyObject_SetItem(m, pz, RY, RZ)
	a = m.M
	R0 = aQG
	goto pW
pX:
	pB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R1 = *(*int32)(unsafe.Add(a, uint32(pB)))
	if 1073741823 < R1 {
		goto eX
	}
	R2 = R1 + -1
	*(*int32)(unsafe.Add(a, uint32(pB))) = R2
	if R2 != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, pB)
	a = m.M
eX:
	R3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R3
	aQH = m.G1
	aQI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQJ = *(*int32)(unsafe.Add(a, uint32(aQH)+uint32(_consts[420])))
	R4 = m.Env.PyObject_GetItem(m, aQI, aQJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R4
	if R4 != 0 {
		goto pY
	}
	aQK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aQL = *(*int32)(unsafe.Add(a, uint32(aQK)+uint32(_consts[420])))
	R5 = Fn3367(m, aQL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R5
	if R5 == 0 {
		j = R3
		k = 1449
		goto c
	}
pY:
	aQM = m.G1
	aQN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQO = *(*int32)(unsafe.Add(a, uint32(aQM)+uint32(_consts[298])))
	R6 = m.Env.PyObject_GetItem(m, aQN, aQO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R6
	if R6 != 0 {
		goto pZ
	}
	aQP = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aQQ = *(*int32)(unsafe.Add(a, uint32(aQP)+uint32(_consts[298])))
	R7 = Fn3367(m, aQQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R7
	if R7 == 0 {
		goto eY
	}
pZ:
	aQR = m.G1
	aQS = *(*int32)(unsafe.Add(a, uint32(aQR)+uint32(_consts[76])))
	pC = Fn3367(m, aQS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pC
	if pC == 0 {
		goto eY
	}
	R8 = 0
	b0 = Fn3380(m, pC, R8, R8)
	a = m.M
	if b0 != 0 {
		goto p0
	}
	pD = 0
	c = pD
	d = 1449
	e = pD
	f = pD
	g = gr
	goto a
eY:
	y5 = 0
	c = y5
	d = 1449
	e = y5
	f = y5
	g = gr
	goto a
p0:
	pE = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R9 = *(*int32)(unsafe.Add(a, uint32(pE)))
	if 1073741823 < R9 {
		goto eZ
	}
	Sa = R9 + -1
	*(*int32)(unsafe.Add(a, uint32(pE))) = Sa
	if Sa != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, pE)
	a = m.M
eZ:
	Sb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Sb
	aQT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aQV = m.Env.PyObject_SetItem(m, aQT, b0, aQU)
	a = m.M
	if !(Sb <= aQV) {
		Sc = 0
		c = b0
		d = 1449
		e = Sc
		f = Sc
		g = gr
		goto a
	}
	pF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Sd = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 1073741823 < Sd {
		goto e0
	}
	Se = Sd + -1
	*(*int32)(unsafe.Add(a, uint32(pF))) = Se
	if Se != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, pF)
	a = m.M
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Sf = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < Sf {
		goto e1
	}
	Sg = Sf + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = Sg
	if Sg != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
e1:
	pG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Sh = *(*int32)(unsafe.Add(a, uint32(pG)))
	if 1073741823 < Sh {
		goto e2
	}
	Si = Sh + -1
	*(*int32)(unsafe.Add(a, uint32(pG))) = Si
	if Si != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, pG)
	a = m.M
e2:
	Sj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Sj
	d5 = m.G1
	aQW = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[421])))
	aQX = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[58])))
	aQY = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[1])))
	aQZ = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[422])))
	pH = Fn3377(m, d5+780136, aQW, aQX, aQY, aQZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pH
	if pH == 0 {
		j = Sj
		k = 1451
		goto c
	}
	aQ0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pH)
	a = m.M
	pI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQ1 = *(*int32)(unsafe.Add(a, uint32(pI)+4))
	aQ2 = m.G9
	aQ3 = m.G1
	Sk = *(*int32)(unsafe.Add(a, uint32(aQ3)+uint32(_consts[423])))
	Sl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ1 != aQ2 {
		goto p1
	}
	aQ4 = m.Env.PyDict_SetItem(m, pI, Sk, Sl)
	a = m.M
	Sm = aQ4
p2:
	pJ = 1
	if 0 <= Sm {
		goto p3
	}
	pK = 0
	c = pK
	d = 1451
	e = pK
	f = pK
	g = pJ
	goto a
p1:
	aQ5 = m.Env.PyObject_SetItem(m, pI, Sk, Sl)
	a = m.M
	Sm = aQ5
	goto p2
p3:
	pL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Sn = *(*int32)(unsafe.Add(a, uint32(pL)))
	if 1073741823 < Sn {
		goto e3
	}
	So = Sn + -1
	*(*int32)(unsafe.Add(a, uint32(pL))) = So
	if So != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, pL)
	a = m.M
e3:
	Sp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Sp
	aQ6 = m.G1
	aQ7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQ8 = *(*int32)(unsafe.Add(a, uint32(aQ6)+uint32(_consts[423])))
	Sq = m.Env.PyObject_GetItem(m, aQ7, aQ8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Sq
	if Sq != 0 {
		goto p4
	}
	aQ9 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aRa = *(*int32)(unsafe.Add(a, uint32(aQ9)+uint32(_consts[423])))
	Sr = Fn3367(m, aRa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Sr
	if Sr == 0 {
		j = Sp
		k = 1453
		goto c
	}
p4:
	aRb = m.G1
	aRc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aRd = *(*int32)(unsafe.Add(a, uint32(aRb)+uint32(_consts[298])))
	Ss = m.Env.PyObject_GetItem(m, aRc, aRd)
	a = m.M
	if Ss != 0 {
		bk = Ss
		goto e4
	}
	aRe = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aRf = *(*int32)(unsafe.Add(a, uint32(aRe)+uint32(_consts[298])))
	St = Fn3367(m, aRf)
	a = m.M
	if St != 0 {
		bk = St
		goto e4
	}
	anC = 0
p5:
	anD = 0
	c = anC
	d = 1453
	e = anD
	f = anD
	g = pJ
	goto a
e4:
	aRg = m.G1
	aRh = *(*int32)(unsafe.Add(a, uint32(aRg)+uint32(_consts[146])))
	pM = Fn3367(m, aRh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pM
	if pM == 0 {
		anC = bk
		goto p5
	}
	pN = 0
	Su = Fn3380(m, pM, pN, pN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Su
	if Su == pN {
		goto e5
	}
	pO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Sv = *(*int32)(unsafe.Add(a, uint32(pO)))
	if 1073741823 < Sv {
		goto e6
	}
	Sw = Sv + -1
	*(*int32)(unsafe.Add(a, uint32(pO))) = Sw
	if Sw != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, pO)
	a = m.M
e6:
	Sx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Sx
	aRi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aRj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aRk = m.Env.PyObject_SetItem(m, bk, aRi, aRj)
	a = m.M
	if aRk < Sx {
		goto e5
	}
	Sy = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Sy {
		goto e7
	}
	Sz = Sy + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Sz
	if Sz != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
e7:
	pP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	SA = *(*int32)(unsafe.Add(a, uint32(pP)))
	if 1073741823 < SA {
		goto e8
	}
	SB = SA + -1
	*(*int32)(unsafe.Add(a, uint32(pP))) = SB
	if SB != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, pP)
	a = m.M
e8:
	SC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = SC
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	SD = *(*int32)(unsafe.Add(a, uint32(pQ)))
	if 1073741823 < SD {
		goto e9
	}
	SE = SD + -1
	*(*int32)(unsafe.Add(a, uint32(pQ))) = SE
	if SE != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, pQ)
	a = m.M
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	d6 = m.G1
	aRl = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[424])))
	aRm = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[58])))
	aRn = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	aRo = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[425])))
	pR = Fn3377(m, d6+780152, aRl, aRm, aRn, aRo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pR
	if pR != 0 {
		goto p6
	}
	j = SC
	k = 1455
	goto c
e5:
	anB = 0
	c = bk
	d = 1453
	e = anB
	f = anB
	g = pJ
	goto a
p6:
	aRp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pR)
	a = m.M
	pS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aRq = *(*int32)(unsafe.Add(a, uint32(pS)+4))
	aRr = m.G9
	aRs = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(aRs)+uint32(_consts[426])))
	SG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aRq != aRr {
		goto p7
	}
	aRt = m.Env.PyDict_SetItem(m, pS, SF, SG)
	a = m.M
	SH = aRt
p8:
	if 0 <= SH {
		goto p9
	}
	pT = 0
	c = pT
	d = 1455
	e = pT
	f = pT
	g = 1
	goto a
p7:
	aRu = m.Env.PyObject_SetItem(m, pS, SF, SG)
	a = m.M
	SH = aRu
	goto p8
p9:
	pU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	SI = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < SI {
		goto fa
	}
	SJ = SI + -1
	*(*int32)(unsafe.Add(a, uint32(pU))) = SJ
	if SJ != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
fa:
	SK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = SK
	d7 = m.G1
	aRv = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[427])))
	aRw = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[58])))
	aRx = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[1])))
	aRy = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[428])))
	pV = Fn3377(m, d7+780168, aRv, aRw, aRx, aRy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pV
	if pV == 0 {
		j = SK
		k = 1464
		goto c
	}
	aRz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pV)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aRA = *(*int32)(unsafe.Add(a, uint32(pW)+4))
	aRB = m.G9
	aRC = m.G1
	SL = *(*int32)(unsafe.Add(a, uint32(aRC)+uint32(_consts[429])))
	SM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aRA != aRB {
		goto qa
	}
	aRD = m.Env.PyDict_SetItem(m, pW, SL, SM)
	a = m.M
	SN = aRD
qb:
	d8 = 1
	if 0 <= SN {
		goto qc
	}
	pX = 0
	c = pX
	d = 1464
	e = pX
	f = pX
	g = d8
	goto a
qa:
	aRE = m.Env.PyObject_SetItem(m, pW, SL, SM)
	a = m.M
	SN = aRE
	goto qb
qc:
	pY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	SO = *(*int32)(unsafe.Add(a, uint32(pY)))
	if 1073741823 < SO {
		goto fb
	}
	SP = SO + -1
	*(*int32)(unsafe.Add(a, uint32(pY))) = SP
	if SP != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, pY)
	a = m.M
fb:
	SQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = SQ
	aRF = m.G1
	aRG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aRH = *(*int32)(unsafe.Add(a, uint32(aRF)+uint32(_consts[429])))
	SR = m.Env.PyObject_GetItem(m, aRG, aRH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = SR
	if SR != 0 {
		goto qd
	}
	aRI = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aRJ = *(*int32)(unsafe.Add(a, uint32(aRI)+uint32(_consts[429])))
	SS = Fn3367(m, aRJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = SS
	if SS == 0 {
		j = SQ
		k = 1472
		goto c
	}
qd:
	aRK = m.G1
	aRL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aRM = *(*int32)(unsafe.Add(a, uint32(aRK)+uint32(_consts[298])))
	ST = m.Env.PyObject_GetItem(m, aRL, aRM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ST
	if ST != 0 {
		goto qe
	}
	aRN = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aRO = *(*int32)(unsafe.Add(a, uint32(aRN)+uint32(_consts[298])))
	SU = Fn3367(m, aRO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = SU
	if SU == 0 {
		pZ = 0
		c = pZ
		d = 1472
		e = pZ
		f = pZ
		g = d8
		goto a
	}
qe:
	p0 = 1472
	aRP = m.G1
	aRQ = *(*int32)(unsafe.Add(a, uint32(aRP)+uint32(_consts[96])))
	b1 = Fn3367(m, aRQ)
	a = m.M
	if b1 == 0 {
		fp = p0
		fq = d8
		goto t
	}
	SV = 0
	SW = Fn3380(m, b1, SV, SV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = SW
	if SW == 0 {
		r = b1
		s = p0
		t = d8
		goto e
	}
	SX = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < SX {
		goto fc
	}
	SY = SX + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = SY
	if SY != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
fc:
	gs = 0
	aRR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aRS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aRT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aRU = m.Env.PyObject_SetItem(m, aRR, aRS, aRT)
	a = m.M
	if aRU < gs {
		c = gs
		d = p0
		e = gs
		f = gs
		g = d8
		goto a
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	SZ = *(*int32)(unsafe.Add(a, uint32(p1)))
	if 1073741823 < SZ {
		goto fd
	}
	S0 = SZ + -1
	*(*int32)(unsafe.Add(a, uint32(p1))) = S0
	if S0 != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, p1)
	a = m.M
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S1 = *(*int32)(unsafe.Add(a, uint32(p2)))
	if 1073741823 < S1 {
		goto fe
	}
	S2 = S1 + -1
	*(*int32)(unsafe.Add(a, uint32(p2))) = S2
	if S2 != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, p2)
	a = m.M
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S3 = *(*int32)(unsafe.Add(a, uint32(p3)))
	if 1073741823 < S3 {
		goto ff
	}
	S4 = S3 + -1
	*(*int32)(unsafe.Add(a, uint32(p3))) = S4
	if S4 != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, p3)
	a = m.M
ff:
	S5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S5
	d9 = m.G1
	aRV = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[430])))
	aRW = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[58])))
	aRX = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[1])))
	aRY = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[431])))
	p4 = Fn3377(m, d9+780184, aRV, aRW, aRX, aRY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p4
	if p4 == 0 {
		j = S5
		k = 1474
		goto c
	}
	aRZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p4)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aR0 = *(*int32)(unsafe.Add(a, uint32(p5)+4))
	aR1 = m.G9
	aR2 = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(aR2)+uint32(_consts[432])))
	S7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aR0 != aR1 {
		goto qf
	}
	aR3 = m.Env.PyDict_SetItem(m, p5, S6, S7)
	a = m.M
	S8 = aR3
qg:
	gt = 1
	if 0 <= S8 {
		goto qh
	}
	p6 = 0
	c = p6
	d = 1474
	e = p6
	f = p6
	g = gt
	goto a
qf:
	aR4 = m.Env.PyObject_SetItem(m, p5, S6, S7)
	a = m.M
	S8 = aR4
	goto qg
qh:
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S9 = *(*int32)(unsafe.Add(a, uint32(p7)))
	if 1073741823 < S9 {
		goto fg
	}
	Ta = S9 + -1
	*(*int32)(unsafe.Add(a, uint32(p7))) = Ta
	if Ta != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, p7)
	a = m.M
fg:
	Tb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Tb
	aR5 = m.G1
	aR6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aR7 = *(*int32)(unsafe.Add(a, uint32(aR5)+uint32(_consts[432])))
	Tc = m.Env.PyObject_GetItem(m, aR6, aR7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Tc
	if Tc != 0 {
		goto qi
	}
	aR8 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aR9 = *(*int32)(unsafe.Add(a, uint32(aR8)+uint32(_consts[432])))
	Td = Fn3367(m, aR9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Td
	if Td == 0 {
		j = Tb
		k = 1481
		goto c
	}
qi:
	aSa = m.G1
	aSb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aSc = *(*int32)(unsafe.Add(a, uint32(aSa)+uint32(_consts[298])))
	Te = m.Env.PyObject_GetItem(m, aSb, aSc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Te
	if Te != 0 {
		goto qj
	}
	aSd = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aSe = *(*int32)(unsafe.Add(a, uint32(aSd)+uint32(_consts[298])))
	Tf = Fn3367(m, aSe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Tf
	if Tf == 0 {
		goto fh
	}
qj:
	aSf = m.G1
	aSg = *(*int32)(unsafe.Add(a, uint32(aSf)+uint32(_consts[98])))
	p8 = Fn3367(m, aSg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p8
	if p8 == 0 {
		goto fh
	}
	Tg = 0
	b2 = Fn3380(m, p8, Tg, Tg)
	a = m.M
	if b2 != 0 {
		goto qk
	}
	p9 = 0
	c = p9
	d = 1481
	e = p9
	f = p9
	g = gt
	goto a
fh:
	y4 = 0
	c = y4
	d = 1481
	e = y4
	f = y4
	g = gt
	goto a
qk:
	qa = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Th = *(*int32)(unsafe.Add(a, uint32(qa)))
	if 1073741823 < Th {
		goto fi
	}
	Ti = Th + -1
	*(*int32)(unsafe.Add(a, uint32(qa))) = Ti
	if Ti != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, qa)
	a = m.M
fi:
	Tj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Tj
	aSh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aSi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aSj = m.Env.PyObject_SetItem(m, aSh, b2, aSi)
	a = m.M
	if !(Tj <= aSj) {
		Tk = 0
		c = b2
		d = 1481
		e = Tk
		f = Tk
		g = gt
		goto a
	}
	qb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Tl = *(*int32)(unsafe.Add(a, uint32(qb)))
	if 1073741823 < Tl {
		goto fj
	}
	Tm = Tl + -1
	*(*int32)(unsafe.Add(a, uint32(qb))) = Tm
	if Tm != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, qb)
	a = m.M
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Tn = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < Tn {
		goto fk
	}
	To = Tn + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = To
	if To != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
fk:
	qc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Tp = *(*int32)(unsafe.Add(a, uint32(qc)))
	if 1073741823 < Tp {
		goto fl
	}
	Tq = Tp + -1
	*(*int32)(unsafe.Add(a, uint32(qc))) = Tq
	if Tq != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, qc)
	a = m.M
fl:
	Tr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Tr
	ea = m.G1
	aSk = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[433])))
	aSl = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[58])))
	aSm = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[1])))
	aSn = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[434])))
	qd = Fn3377(m, ea+780200, aSk, aSl, aSm, aSn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qd
	if qd == 0 {
		j = Tr
		k = 1483
		goto c
	}
	aSo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qd)
	a = m.M
	qe = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aSp = *(*int32)(unsafe.Add(a, uint32(qe)+4))
	aSq = m.G9
	aSr = m.G1
	Ts = *(*int32)(unsafe.Add(a, uint32(aSr)+uint32(_consts[435])))
	Tt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aSp != aSq {
		goto ql
	}
	aSs = m.Env.PyDict_SetItem(m, qe, Ts, Tt)
	a = m.M
	Tu = aSs
qm:
	qf = 1
	if 0 <= Tu {
		goto qn
	}
	qg = 0
	c = qg
	d = 1483
	e = qg
	f = qg
	g = qf
	goto a
ql:
	aSt = m.Env.PyObject_SetItem(m, qe, Ts, Tt)
	a = m.M
	Tu = aSt
	goto qm
qn:
	qh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Tv = *(*int32)(unsafe.Add(a, uint32(qh)))
	if 1073741823 < Tv {
		goto fm
	}
	Tw = Tv + -1
	*(*int32)(unsafe.Add(a, uint32(qh))) = Tw
	if Tw != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, qh)
	a = m.M
fm:
	Tx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Tx
	aSu = m.G1
	aSv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aSw = *(*int32)(unsafe.Add(a, uint32(aSu)+uint32(_consts[435])))
	Ty = m.Env.PyObject_GetItem(m, aSv, aSw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ty
	if Ty != 0 {
		goto qo
	}
	aSx = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aSy = *(*int32)(unsafe.Add(a, uint32(aSx)+uint32(_consts[435])))
	Tz = Fn3367(m, aSy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Tz
	if Tz == 0 {
		j = Tx
		k = 1489
		goto c
	}
qo:
	aSz = m.G1
	aSA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aSB = *(*int32)(unsafe.Add(a, uint32(aSz)+uint32(_consts[298])))
	TA = m.Env.PyObject_GetItem(m, aSA, aSB)
	a = m.M
	if TA != 0 {
		bl = TA
		goto fn
	}
	aSC = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aSD = *(*int32)(unsafe.Add(a, uint32(aSC)+uint32(_consts[298])))
	TB = Fn3367(m, aSD)
	a = m.M
	if TB != 0 {
		bl = TB
		goto fn
	}
	anz = 0
qp:
	anA = 0
	c = anz
	d = 1489
	e = anA
	f = anA
	g = qf
	goto a
fn:
	aSE = m.G1
	aSF = *(*int32)(unsafe.Add(a, uint32(aSE)+uint32(_consts[177])))
	qi = Fn3367(m, aSF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qi
	if qi == 0 {
		anz = bl
		goto qp
	}
	qj = 0
	TC = Fn3380(m, qi, qj, qj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = TC
	if TC == qj {
		goto fo
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TD = *(*int32)(unsafe.Add(a, uint32(qk)))
	if 1073741823 < TD {
		goto fp
	}
	TE = TD + -1
	*(*int32)(unsafe.Add(a, uint32(qk))) = TE
	if TE != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, qk)
	a = m.M
fp:
	TF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = TF
	aSG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aSH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aSI = m.Env.PyObject_SetItem(m, bl, aSG, aSH)
	a = m.M
	if aSI < TF {
		goto fo
	}
	TG = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < TG {
		goto fq
	}
	TH = TG + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = TH
	if TH != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
fq:
	ql = *(*int32)(unsafe.Add(a, uint32(b)+68))
	TI = *(*int32)(unsafe.Add(a, uint32(ql)))
	if 1073741823 < TI {
		goto fr
	}
	TJ = TI + -1
	*(*int32)(unsafe.Add(a, uint32(ql))) = TJ
	if TJ != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, ql)
	a = m.M
fr:
	TK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = TK
	qm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	TL = *(*int32)(unsafe.Add(a, uint32(qm)))
	if 1073741823 < TL {
		goto fs
	}
	TM = TL + -1
	*(*int32)(unsafe.Add(a, uint32(qm))) = TM
	if TM != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, qm)
	a = m.M
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eb = m.G1
	aSJ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[436])))
	aSK = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[58])))
	aSL = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	aSM = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[437])))
	qn = Fn3377(m, eb+780216, aSJ, aSK, aSL, aSM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qn
	if qn != 0 {
		goto qq
	}
	j = TK
	k = 1491
	goto c
fo:
	anx = 0
	c = bl
	d = 1489
	e = anx
	f = anx
	g = qf
	goto a
qq:
	aSN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qn)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aSO = *(*int32)(unsafe.Add(a, uint32(qo)+4))
	aSP = m.G9
	aSQ = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(aSQ)+uint32(_consts[438])))
	TO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aSO != aSP {
		goto qr
	}
	aSR = m.Env.PyDict_SetItem(m, qo, TN, TO)
	a = m.M
	TP = aSR
qs:
	ec = 1
	if 0 <= TP {
		goto qt
	}
	qp = 0
	c = qp
	d = 1491
	e = qp
	f = qp
	g = ec
	goto a
qr:
	aSS = m.Env.PyObject_SetItem(m, qo, TN, TO)
	a = m.M
	TP = aSS
	goto qs
qt:
	qq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	TQ = *(*int32)(unsafe.Add(a, uint32(qq)))
	if 1073741823 < TQ {
		goto ft
	}
	TR = TQ + -1
	*(*int32)(unsafe.Add(a, uint32(qq))) = TR
	if TR != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, qq)
	a = m.M
ft:
	TS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = TS
	aST = m.G1
	aSU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aSV = *(*int32)(unsafe.Add(a, uint32(aST)+uint32(_consts[438])))
	TT = m.Env.PyObject_GetItem(m, aSU, aSV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = TT
	if TT != 0 {
		goto qu
	}
	aSW = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aSX = *(*int32)(unsafe.Add(a, uint32(aSW)+uint32(_consts[438])))
	TU = Fn3367(m, aSX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = TU
	if TU == 0 {
		j = TS
		k = 1493
		goto c
	}
qu:
	aSY = m.G1
	aSZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aS0 = *(*int32)(unsafe.Add(a, uint32(aSY)+uint32(_consts[298])))
	TV = m.Env.PyObject_GetItem(m, aSZ, aS0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = TV
	if TV != 0 {
		goto qv
	}
	aS1 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aS2 = *(*int32)(unsafe.Add(a, uint32(aS1)+uint32(_consts[298])))
	TW = Fn3367(m, aS2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = TW
	if TW == 0 {
		qr = 0
		c = qr
		d = 1493
		e = qr
		f = qr
		g = ec
		goto a
	}
qv:
	qs = 1493
	aS3 = m.G1
	aS4 = *(*int32)(unsafe.Add(a, uint32(aS3)+uint32(_consts[102])))
	b3 = Fn3367(m, aS4)
	a = m.M
	if b3 == 0 {
		fp = qs
		fq = ec
		goto t
	}
	TX = 0
	TY = Fn3380(m, b3, TX, TX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = TY
	if TY == 0 {
		r = b3
		s = qs
		t = ec
		goto e
	}
	TZ = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < TZ {
		goto fu
	}
	T1 = TZ + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = T1
	if T1 != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
fu:
	gu = 0
	aS5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aS6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aS7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS8 = m.Env.PyObject_SetItem(m, aS5, aS6, aS7)
	a = m.M
	if aS8 < gu {
		c = gu
		d = qs
		e = gu
		f = gu
		g = ec
		goto a
	}
	qt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	T2 = *(*int32)(unsafe.Add(a, uint32(qt)))
	if 1073741823 < T2 {
		goto fv
	}
	T3 = T2 + -1
	*(*int32)(unsafe.Add(a, uint32(qt))) = T3
	if T3 != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, qt)
	a = m.M
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	qu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T4 = *(*int32)(unsafe.Add(a, uint32(qu)))
	if 1073741823 < T4 {
		goto fw
	}
	T5 = T4 + -1
	*(*int32)(unsafe.Add(a, uint32(qu))) = T5
	if T5 != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, qu)
	a = m.M
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	qv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T6 = *(*int32)(unsafe.Add(a, uint32(qv)))
	if 1073741823 < T6 {
		goto fx
	}
	T7 = T6 + -1
	*(*int32)(unsafe.Add(a, uint32(qv))) = T7
	if T7 != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, qv)
	a = m.M
fx:
	T8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T8
	ed = m.G1
	aS9 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[439])))
	aTa = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[58])))
	aTb = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[1])))
	aTc = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[440])))
	qw = Fn3377(m, ed+780232, aS9, aTa, aTb, aTc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qw
	if qw == 0 {
		j = T8
		k = 1495
		goto c
	}
	aTd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qw)
	a = m.M
	qx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aTe = *(*int32)(unsafe.Add(a, uint32(qx)+4))
	aTf = m.G9
	aTg = m.G1
	T9 = *(*int32)(unsafe.Add(a, uint32(aTg)+uint32(_consts[441])))
	Ua = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aTe != aTf {
		goto qw
	}
	aTh = m.Env.PyDict_SetItem(m, qx, T9, Ua)
	a = m.M
	Ub = aTh
qx:
	gv = 1
	if 0 <= Ub {
		goto qy
	}
	qy = 0
	c = qy
	d = 1495
	e = qy
	f = qy
	g = gv
	goto a
qw:
	aTi = m.Env.PyObject_SetItem(m, qx, T9, Ua)
	a = m.M
	Ub = aTi
	goto qx
qy:
	qz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Uc = *(*int32)(unsafe.Add(a, uint32(qz)))
	if 1073741823 < Uc {
		goto fy
	}
	Ud = Uc + -1
	*(*int32)(unsafe.Add(a, uint32(qz))) = Ud
	if Ud != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, qz)
	a = m.M
fy:
	Ue = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ue
	aTj = m.G1
	aTk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aTl = *(*int32)(unsafe.Add(a, uint32(aTj)+uint32(_consts[441])))
	Uf = m.Env.PyObject_GetItem(m, aTk, aTl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Uf
	if Uf != 0 {
		goto qz
	}
	aTm = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aTn = *(*int32)(unsafe.Add(a, uint32(aTm)+uint32(_consts[441])))
	Ug = Fn3367(m, aTn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ug
	if Ug == 0 {
		j = Ue
		k = 1501
		goto c
	}
qz:
	aTo = m.G1
	aTp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aTq = *(*int32)(unsafe.Add(a, uint32(aTo)+uint32(_consts[298])))
	Uh = m.Env.PyObject_GetItem(m, aTp, aTq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Uh
	if Uh != 0 {
		goto qA
	}
	aTr = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aTs = *(*int32)(unsafe.Add(a, uint32(aTr)+uint32(_consts[298])))
	Ui = Fn3367(m, aTs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ui
	if Ui == 0 {
		goto fz
	}
qA:
	aTt = m.G1
	aTu = *(*int32)(unsafe.Add(a, uint32(aTt)+uint32(_consts[104])))
	qA = Fn3367(m, aTu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qA
	if qA == 0 {
		goto fz
	}
	Uj = 0
	b4 = Fn3380(m, qA, Uj, Uj)
	a = m.M
	if b4 != 0 {
		goto qB
	}
	qB = 0
	c = qB
	d = 1501
	e = qB
	f = qB
	g = gv
	goto a
fz:
	y3 = 0
	c = y3
	d = 1501
	e = y3
	f = y3
	g = gv
	goto a
qB:
	qC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Uk = *(*int32)(unsafe.Add(a, uint32(qC)))
	if 1073741823 < Uk {
		goto fA
	}
	Ul = Uk + -1
	*(*int32)(unsafe.Add(a, uint32(qC))) = Ul
	if Ul != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, qC)
	a = m.M
fA:
	Um = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Um
	aTv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aTw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aTx = m.Env.PyObject_SetItem(m, aTv, b4, aTw)
	a = m.M
	if !(Um <= aTx) {
		Un = 0
		c = b4
		d = 1501
		e = Un
		f = Un
		g = gv
		goto a
	}
	qD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Uo = *(*int32)(unsafe.Add(a, uint32(qD)))
	if 1073741823 < Uo {
		goto fB
	}
	Up = Uo + -1
	*(*int32)(unsafe.Add(a, uint32(qD))) = Up
	if Up != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, qD)
	a = m.M
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Uq = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Uq {
		goto fC
	}
	Ur = Uq + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = Ur
	if Ur != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
fC:
	qE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Us = *(*int32)(unsafe.Add(a, uint32(qE)))
	if 1073741823 < Us {
		goto fD
	}
	Ut = Us + -1
	*(*int32)(unsafe.Add(a, uint32(qE))) = Ut
	if Ut != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, qE)
	a = m.M
fD:
	Uu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Uu
	ee = m.G1
	aTy = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[442])))
	aTz = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[58])))
	aTA = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[1])))
	aTB = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[443])))
	qF = Fn3377(m, ee+780248, aTy, aTz, aTA, aTB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qF
	if qF == 0 {
		j = Uu
		k = 1503
		goto c
	}
	aTC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qF)
	a = m.M
	qG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aTD = *(*int32)(unsafe.Add(a, uint32(qG)+4))
	aTE = m.G9
	aTF = m.G1
	Uv = *(*int32)(unsafe.Add(a, uint32(aTF)+uint32(_consts[444])))
	Uw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aTD != aTE {
		goto qC
	}
	aTG = m.Env.PyDict_SetItem(m, qG, Uv, Uw)
	a = m.M
	Ux = aTG
qD:
	qH = 1
	if 0 <= Ux {
		goto qE
	}
	qI = 0
	c = qI
	d = 1503
	e = qI
	f = qI
	g = qH
	goto a
qC:
	aTH = m.Env.PyObject_SetItem(m, qG, Uv, Uw)
	a = m.M
	Ux = aTH
	goto qD
qE:
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Uy = *(*int32)(unsafe.Add(a, uint32(qJ)))
	if 1073741823 < Uy {
		goto fE
	}
	Uz = Uy + -1
	*(*int32)(unsafe.Add(a, uint32(qJ))) = Uz
	if Uz != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, qJ)
	a = m.M
fE:
	UA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UA
	aTI = m.G1
	aTJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aTK = *(*int32)(unsafe.Add(a, uint32(aTI)+uint32(_consts[444])))
	UB = m.Env.PyObject_GetItem(m, aTJ, aTK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UB
	if UB != 0 {
		goto qF
	}
	aTL = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aTM = *(*int32)(unsafe.Add(a, uint32(aTL)+uint32(_consts[444])))
	UC = Fn3367(m, aTM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UC
	if UC == 0 {
		j = UA
		k = 1509
		goto c
	}
qF:
	aTN = m.G1
	aTO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aTP = *(*int32)(unsafe.Add(a, uint32(aTN)+uint32(_consts[298])))
	UD = m.Env.PyObject_GetItem(m, aTO, aTP)
	a = m.M
	if UD != 0 {
		bm = UD
		goto fF
	}
	aTQ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aTR = *(*int32)(unsafe.Add(a, uint32(aTQ)+uint32(_consts[298])))
	UE = Fn3367(m, aTR)
	a = m.M
	if UE != 0 {
		bm = UE
		goto fF
	}
	anv = 0
qG:
	anw = 0
	c = anv
	d = 1509
	e = anw
	f = anw
	g = qH
	goto a
fF:
	aTS = m.G1
	aTT = *(*int32)(unsafe.Add(a, uint32(aTS)+uint32(_consts[183])))
	qK = Fn3367(m, aTT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qK
	if qK == 0 {
		anv = bm
		goto qG
	}
	qL = 0
	UF = Fn3380(m, qK, qL, qL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = UF
	if UF == qL {
		goto fG
	}
	qM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	UG = *(*int32)(unsafe.Add(a, uint32(qM)))
	if 1073741823 < UG {
		goto fH
	}
	UH = UG + -1
	*(*int32)(unsafe.Add(a, uint32(qM))) = UH
	if UH != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, qM)
	a = m.M
fH:
	UI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = UI
	aTU = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aTV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aTW = m.Env.PyObject_SetItem(m, bm, aTU, aTV)
	a = m.M
	if aTW < UI {
		goto fG
	}
	UJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < UJ {
		goto fI
	}
	UK = UJ + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = UK
	if UK != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
fI:
	qN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	UL = *(*int32)(unsafe.Add(a, uint32(qN)))
	if 1073741823 < UL {
		goto fJ
	}
	UM = UL + -1
	*(*int32)(unsafe.Add(a, uint32(qN))) = UM
	if UM != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, qN)
	a = m.M
fJ:
	UN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = UN
	qO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	UO = *(*int32)(unsafe.Add(a, uint32(qO)))
	if 1073741823 < UO {
		goto fK
	}
	UP = UO + -1
	*(*int32)(unsafe.Add(a, uint32(qO))) = UP
	if UP != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, qO)
	a = m.M
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ef = m.G1
	aTX = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[445])))
	aTY = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[58])))
	aTZ = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[1])))
	aT0 = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[446])))
	qP = Fn3377(m, ef+780264, aTX, aTY, aTZ, aT0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qP
	if qP != 0 {
		goto qH
	}
	j = UN
	k = 1511
	goto c
fG:
	anu = 0
	c = bm
	d = 1509
	e = anu
	f = anu
	g = qH
	goto a
qH:
	aT1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qP)
	a = m.M
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aT2 = *(*int32)(unsafe.Add(a, uint32(qQ)+4))
	aT3 = m.G9
	aT4 = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(aT4)+uint32(_consts[447])))
	UR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aT2 != aT3 {
		goto qI
	}
	aT5 = m.Env.PyDict_SetItem(m, qQ, UQ, UR)
	a = m.M
	US = aT5
qJ:
	eg = 1
	if 0 <= US {
		goto qK
	}
	qR = 0
	c = qR
	d = 1511
	e = qR
	f = qR
	g = eg
	goto a
qI:
	aT6 = m.Env.PyObject_SetItem(m, qQ, UQ, UR)
	a = m.M
	US = aT6
	goto qJ
qK:
	qS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	UT = *(*int32)(unsafe.Add(a, uint32(qS)))
	if 1073741823 < UT {
		goto fL
	}
	UU = UT + -1
	*(*int32)(unsafe.Add(a, uint32(qS))) = UU
	if UU != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, qS)
	a = m.M
fL:
	UV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UV
	aT7 = m.G1
	aT8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aT9 = *(*int32)(unsafe.Add(a, uint32(aT7)+uint32(_consts[447])))
	UW = m.Env.PyObject_GetItem(m, aT8, aT9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UW
	if UW != 0 {
		goto qL
	}
	aUa = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aUb = *(*int32)(unsafe.Add(a, uint32(aUa)+uint32(_consts[447])))
	UX = Fn3367(m, aUb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UX
	if UX == 0 {
		j = UV
		k = 1517
		goto c
	}
qL:
	aUc = m.G1
	aUd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aUe = *(*int32)(unsafe.Add(a, uint32(aUc)+uint32(_consts[298])))
	UY = m.Env.PyObject_GetItem(m, aUd, aUe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = UY
	if UY != 0 {
		goto qM
	}
	aUf = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aUg = *(*int32)(unsafe.Add(a, uint32(aUf)+uint32(_consts[298])))
	UZ = Fn3367(m, aUg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = UZ
	if UZ == 0 {
		qT = 0
		c = qT
		d = 1517
		e = qT
		f = qT
		g = eg
		goto a
	}
qM:
	qU = 1517
	aUh = m.G1
	aUi = *(*int32)(unsafe.Add(a, uint32(aUh)+uint32(_consts[185])))
	b5 = Fn3367(m, aUi)
	a = m.M
	if b5 == 0 {
		fp = qU
		fq = eg
		goto t
	}
	U0 = 0
	U1 = Fn3380(m, b5, U0, U0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U1
	if U1 == 0 {
		r = b5
		s = qU
		t = eg
		goto e
	}
	U2 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < U2 {
		goto fM
	}
	U3 = U2 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = U3
	if U3 != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
fM:
	gw = 0
	aUj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aUk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aUl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aUm = m.Env.PyObject_SetItem(m, aUj, aUk, aUl)
	a = m.M
	if aUm < gw {
		c = gw
		d = qU
		e = gw
		f = gw
		g = eg
		goto a
	}
	qV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	U4 = *(*int32)(unsafe.Add(a, uint32(qV)))
	if 1073741823 < U4 {
		goto fN
	}
	U5 = U4 + -1
	*(*int32)(unsafe.Add(a, uint32(qV))) = U5
	if U5 != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, qV)
	a = m.M
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	qW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U6 = *(*int32)(unsafe.Add(a, uint32(qW)))
	if 1073741823 < U6 {
		goto fO
	}
	U7 = U6 + -1
	*(*int32)(unsafe.Add(a, uint32(qW))) = U7
	if U7 != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, qW)
	a = m.M
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	qX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U8 = *(*int32)(unsafe.Add(a, uint32(qX)))
	if 1073741823 < U8 {
		goto fP
	}
	U9 = U8 + -1
	*(*int32)(unsafe.Add(a, uint32(qX))) = U9
	if U9 != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, qX)
	a = m.M
fP:
	Va = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Va
	eh = m.G1
	aUn = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[448])))
	aUo = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[58])))
	aUp = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	aUq = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[449])))
	qY = Fn3377(m, eh+780280, aUn, aUo, aUp, aUq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qY
	if qY == 0 {
		j = Va
		k = 1519
		goto c
	}
	aUr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qY)
	a = m.M
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aUs = *(*int32)(unsafe.Add(a, uint32(qZ)+4))
	aUt = m.G9
	aUu = m.G1
	Vb = *(*int32)(unsafe.Add(a, uint32(aUu)+uint32(_consts[450])))
	Vc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aUs != aUt {
		goto qN
	}
	aUv = m.Env.PyDict_SetItem(m, qZ, Vb, Vc)
	a = m.M
	Vd = aUv
qO:
	gx = 1
	if 0 <= Vd {
		goto qP
	}
	q0 = 0
	c = q0
	d = 1519
	e = q0
	f = q0
	g = gx
	goto a
qN:
	aUw = m.Env.PyObject_SetItem(m, qZ, Vb, Vc)
	a = m.M
	Vd = aUw
	goto qO
qP:
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ve = *(*int32)(unsafe.Add(a, uint32(q1)))
	if 1073741823 < Ve {
		goto fQ
	}
	Vf = Ve + -1
	*(*int32)(unsafe.Add(a, uint32(q1))) = Vf
	if Vf != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, q1)
	a = m.M
fQ:
	Vg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Vg
	aUx = m.G1
	aUy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aUz = *(*int32)(unsafe.Add(a, uint32(aUx)+uint32(_consts[450])))
	Vh = m.Env.PyObject_GetItem(m, aUy, aUz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Vh
	if Vh != 0 {
		goto qQ
	}
	aUA = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aUB = *(*int32)(unsafe.Add(a, uint32(aUA)+uint32(_consts[450])))
	Vi = Fn3367(m, aUB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Vi
	if Vi == 0 {
		j = Vg
		k = 1532
		goto c
	}
qQ:
	aUC = m.G1
	aUD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aUE = *(*int32)(unsafe.Add(a, uint32(aUC)+uint32(_consts[298])))
	Vj = m.Env.PyObject_GetItem(m, aUD, aUE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Vj
	if Vj != 0 {
		goto qR
	}
	aUF = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aUG = *(*int32)(unsafe.Add(a, uint32(aUF)+uint32(_consts[298])))
	Vk = Fn3367(m, aUG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Vk
	if Vk == 0 {
		goto fR
	}
qR:
	aUH = m.G1
	aUI = *(*int32)(unsafe.Add(a, uint32(aUH)+uint32(_consts[201])))
	q2 = Fn3367(m, aUI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q2
	if q2 == 0 {
		goto fR
	}
	Vl = 0
	b6 = Fn3380(m, q2, Vl, Vl)
	a = m.M
	if b6 != 0 {
		goto qS
	}
	q3 = 0
	c = q3
	d = 1532
	e = q3
	f = q3
	g = gx
	goto a
fR:
	y2 = 0
	c = y2
	d = 1532
	e = y2
	f = y2
	g = gx
	goto a
qS:
	q4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Vm = *(*int32)(unsafe.Add(a, uint32(q4)))
	if 1073741823 < Vm {
		goto fS
	}
	Vn = Vm + -1
	*(*int32)(unsafe.Add(a, uint32(q4))) = Vn
	if Vn != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, q4)
	a = m.M
fS:
	Vo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Vo
	aUJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aUK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aUL = m.Env.PyObject_SetItem(m, aUJ, b6, aUK)
	a = m.M
	if !(Vo <= aUL) {
		Vp = 0
		c = b6
		d = 1532
		e = Vp
		f = Vp
		g = gx
		goto a
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Vq = *(*int32)(unsafe.Add(a, uint32(q5)))
	if 1073741823 < Vq {
		goto fT
	}
	Vr = Vq + -1
	*(*int32)(unsafe.Add(a, uint32(q5))) = Vr
	if Vr != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, q5)
	a = m.M
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Vs = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Vs {
		goto fU
	}
	Vt = Vs + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Vt
	if Vt != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
fU:
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Vu = *(*int32)(unsafe.Add(a, uint32(q6)))
	if 1073741823 < Vu {
		goto fV
	}
	Vv = Vu + -1
	*(*int32)(unsafe.Add(a, uint32(q6))) = Vv
	if Vv != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, q6)
	a = m.M
fV:
	Vw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Vw
	ei = m.G1
	aUM = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[451])))
	aUN = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[58])))
	aUO = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[1])))
	aUP = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[452])))
	q7 = Fn3377(m, ei+780296, aUM, aUN, aUO, aUP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q7
	if q7 == 0 {
		j = Vw
		k = 1534
		goto c
	}
	aUQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q7)
	a = m.M
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aUR = *(*int32)(unsafe.Add(a, uint32(q8)+4))
	aUS = m.G9
	aUT = m.G1
	Vx = *(*int32)(unsafe.Add(a, uint32(aUT)+uint32(_consts[453])))
	Vy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aUR != aUS {
		goto qT
	}
	aUU = m.Env.PyDict_SetItem(m, q8, Vx, Vy)
	a = m.M
	Vz = aUU
qU:
	q9 = 1
	if 0 <= Vz {
		goto qV
	}
	ra = 0
	c = ra
	d = 1534
	e = ra
	f = ra
	g = q9
	goto a
qT:
	aUV = m.Env.PyObject_SetItem(m, q8, Vx, Vy)
	a = m.M
	Vz = aUV
	goto qU
qV:
	rb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	VA = *(*int32)(unsafe.Add(a, uint32(rb)))
	if 1073741823 < VA {
		goto fW
	}
	VB = VA + -1
	*(*int32)(unsafe.Add(a, uint32(rb))) = VB
	if VB != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, rb)
	a = m.M
fW:
	VC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = VC
	aUW = m.G1
	aUX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aUY = *(*int32)(unsafe.Add(a, uint32(aUW)+uint32(_consts[453])))
	VD = m.Env.PyObject_GetItem(m, aUX, aUY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = VD
	if VD != 0 {
		goto qW
	}
	aUZ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aU0 = *(*int32)(unsafe.Add(a, uint32(aUZ)+uint32(_consts[453])))
	VE = Fn3367(m, aU0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = VE
	if VE == 0 {
		j = VC
		k = 1543
		goto c
	}
qW:
	aU1 = m.G1
	aU2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aU3 = *(*int32)(unsafe.Add(a, uint32(aU1)+uint32(_consts[298])))
	VF = m.Env.PyObject_GetItem(m, aU2, aU3)
	a = m.M
	if VF != 0 {
		bn = VF
		goto fX
	}
	aU4 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aU5 = *(*int32)(unsafe.Add(a, uint32(aU4)+uint32(_consts[298])))
	VG = Fn3367(m, aU5)
	a = m.M
	if VG != 0 {
		bn = VG
		goto fX
	}
	ans = 0
qX:
	ant = 0
	c = ans
	d = 1543
	e = ant
	f = ant
	g = q9
	goto a
fX:
	aU6 = m.G1
	aU7 = *(*int32)(unsafe.Add(a, uint32(aU6)+uint32(_consts[203])))
	rc = Fn3367(m, aU7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rc
	if rc == 0 {
		ans = bn
		goto qX
	}
	rd = 0
	VH = Fn3380(m, rc, rd, rd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = VH
	if VH == rd {
		goto fY
	}
	re = *(*int32)(unsafe.Add(a, uint32(b)+56))
	VI = *(*int32)(unsafe.Add(a, uint32(re)))
	if 1073741823 < VI {
		goto fZ
	}
	VJ = VI + -1
	*(*int32)(unsafe.Add(a, uint32(re))) = VJ
	if VJ != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, re)
	a = m.M
fZ:
	VK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = VK
	aU8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aU9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aVa = m.Env.PyObject_SetItem(m, bn, aU8, aU9)
	a = m.M
	if aVa < VK {
		goto fY
	}
	VL = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < VL {
		goto f0
	}
	VM = VL + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = VM
	if VM != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
f0:
	rf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	VN = *(*int32)(unsafe.Add(a, uint32(rf)))
	if 1073741823 < VN {
		goto f1
	}
	VO = VN + -1
	*(*int32)(unsafe.Add(a, uint32(rf))) = VO
	if VO != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, rf)
	a = m.M
f1:
	VP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = VP
	rg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	VQ = *(*int32)(unsafe.Add(a, uint32(rg)))
	if 1073741823 < VQ {
		goto f2
	}
	VR = VQ + -1
	*(*int32)(unsafe.Add(a, uint32(rg))) = VR
	if VR != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, rg)
	a = m.M
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ej = m.G1
	aVb = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[454])))
	aVc = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[58])))
	aVd = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[1])))
	aVe = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[455])))
	rh = Fn3377(m, ej+780312, aVb, aVc, aVd, aVe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rh
	if rh != 0 {
		goto qY
	}
	j = VP
	k = 1545
	goto c
fY:
	anr = 0
	c = bn
	d = 1543
	e = anr
	f = anr
	g = q9
	goto a
qY:
	aVf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, rh)
	a = m.M
	ri = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aVg = *(*int32)(unsafe.Add(a, uint32(ri)+4))
	aVh = m.G9
	aVi = m.G1
	VS = *(*int32)(unsafe.Add(a, uint32(aVi)+uint32(_consts[456])))
	VT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aVg != aVh {
		goto qZ
	}
	aVj = m.Env.PyDict_SetItem(m, ri, VS, VT)
	a = m.M
	VU = aVj
q0:
	ek = 1
	if 0 <= VU {
		goto q1
	}
	rj = 0
	c = rj
	d = 1545
	e = rj
	f = rj
	g = ek
	goto a
qZ:
	aVk = m.Env.PyObject_SetItem(m, ri, VS, VT)
	a = m.M
	VU = aVk
	goto q0
q1:
	rk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	VV = *(*int32)(unsafe.Add(a, uint32(rk)))
	if 1073741823 < VV {
		goto f3
	}
	VW = VV + -1
	*(*int32)(unsafe.Add(a, uint32(rk))) = VW
	if VW != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, rk)
	a = m.M
f3:
	VX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = VX
	aVl = m.G1
	aVm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aVn = *(*int32)(unsafe.Add(a, uint32(aVl)+uint32(_consts[456])))
	VY = m.Env.PyObject_GetItem(m, aVm, aVn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = VY
	if VY != 0 {
		goto q2
	}
	aVo = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aVp = *(*int32)(unsafe.Add(a, uint32(aVo)+uint32(_consts[456])))
	VZ = Fn3367(m, aVp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = VZ
	if VZ == 0 {
		j = VX
		k = 1550
		goto c
	}
q2:
	aVq = m.G1
	aVr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aVs = *(*int32)(unsafe.Add(a, uint32(aVq)+uint32(_consts[298])))
	V0 = m.Env.PyObject_GetItem(m, aVr, aVs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V0
	if V0 != 0 {
		goto q3
	}
	aVt = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aVu = *(*int32)(unsafe.Add(a, uint32(aVt)+uint32(_consts[298])))
	V1 = Fn3367(m, aVu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V1
	if V1 == 0 {
		rl = 0
		c = rl
		d = 1550
		e = rl
		f = rl
		g = ek
		goto a
	}
q3:
	rm = 1550
	aVv = m.G1
	aVw = *(*int32)(unsafe.Add(a, uint32(aVv)+uint32(_consts[205])))
	b7 = Fn3367(m, aVw)
	a = m.M
	if b7 == 0 {
		fp = rm
		fq = ek
		goto t
	}
	V2 = 0
	V3 = Fn3380(m, b7, V2, V2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V3
	if V3 == 0 {
		r = b7
		s = rm
		t = ek
		goto e
	}
	V4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < V4 {
		goto f4
	}
	V5 = V4 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = V5
	if V5 != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
f4:
	gy = 0
	aVx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aVy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aVA = m.Env.PyObject_SetItem(m, aVx, aVy, aVz)
	a = m.M
	if aVA < gy {
		c = gy
		d = rm
		e = gy
		f = gy
		g = ek
		goto a
	}
	rn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	V6 = *(*int32)(unsafe.Add(a, uint32(rn)))
	if 1073741823 < V6 {
		goto f5
	}
	V7 = V6 + -1
	*(*int32)(unsafe.Add(a, uint32(rn))) = V7
	if V7 != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, rn)
	a = m.M
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ro = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V8 = *(*int32)(unsafe.Add(a, uint32(ro)))
	if 1073741823 < V8 {
		goto f6
	}
	V9 = V8 + -1
	*(*int32)(unsafe.Add(a, uint32(ro))) = V9
	if V9 != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, ro)
	a = m.M
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	rp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Wa = *(*int32)(unsafe.Add(a, uint32(rp)))
	if 1073741823 < Wa {
		goto f7
	}
	Wb = Wa + -1
	*(*int32)(unsafe.Add(a, uint32(rp))) = Wb
	if Wb != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, rp)
	a = m.M
f7:
	Wc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Wc
	el = m.G1
	aVB = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[457])))
	aVC = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[58])))
	aVD = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[1])))
	aVE = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[458])))
	rq = Fn3377(m, el+780328, aVB, aVC, aVD, aVE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rq
	if rq == 0 {
		j = Wc
		k = 1552
		goto c
	}
	aVF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, rq)
	a = m.M
	rr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aVG = *(*int32)(unsafe.Add(a, uint32(rr)+4))
	aVH = m.G9
	aVI = m.G1
	Wd = *(*int32)(unsafe.Add(a, uint32(aVI)+uint32(_consts[459])))
	We = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aVG != aVH {
		goto q4
	}
	aVJ = m.Env.PyDict_SetItem(m, rr, Wd, We)
	a = m.M
	Wf = aVJ
q5:
	gz = 1
	if 0 <= Wf {
		goto q6
	}
	rs = 0
	c = rs
	d = 1552
	e = rs
	f = rs
	g = gz
	goto a
q4:
	aVK = m.Env.PyObject_SetItem(m, rr, Wd, We)
	a = m.M
	Wf = aVK
	goto q5
q6:
	rt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Wg = *(*int32)(unsafe.Add(a, uint32(rt)))
	if 1073741823 < Wg {
		goto f8
	}
	Wh = Wg + -1
	*(*int32)(unsafe.Add(a, uint32(rt))) = Wh
	if Wh != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, rt)
	a = m.M
f8:
	Wi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Wi
	aVL = m.G1
	aVM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aVN = *(*int32)(unsafe.Add(a, uint32(aVL)+uint32(_consts[459])))
	Wj = m.Env.PyObject_GetItem(m, aVM, aVN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Wj
	if Wj != 0 {
		goto q7
	}
	aVO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aVP = *(*int32)(unsafe.Add(a, uint32(aVO)+uint32(_consts[459])))
	Wk = Fn3367(m, aVP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Wk
	if Wk == 0 {
		j = Wi
		k = 1556
		goto c
	}
q7:
	aVQ = m.G1
	aVR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aVS = *(*int32)(unsafe.Add(a, uint32(aVQ)+uint32(_consts[298])))
	Wl = m.Env.PyObject_GetItem(m, aVR, aVS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Wl
	if Wl != 0 {
		goto q8
	}
	aVT = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aVU = *(*int32)(unsafe.Add(a, uint32(aVT)+uint32(_consts[298])))
	Wm = Fn3367(m, aVU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Wm
	if Wm == 0 {
		goto f9
	}
q8:
	aVV = m.G1
	aVW = *(*int32)(unsafe.Add(a, uint32(aVV)+uint32(_consts[100])))
	ru = Fn3367(m, aVW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ru
	if ru == 0 {
		goto f9
	}
	Wn = 0
	b8 = Fn3380(m, ru, Wn, Wn)
	a = m.M
	if b8 != 0 {
		goto q9
	}
	rv = 0
	c = rv
	d = 1556
	e = rv
	f = rv
	g = gz
	goto a
f9:
	y1 = 0
	c = y1
	d = 1556
	e = y1
	f = y1
	g = gz
	goto a
q9:
	rw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Wo = *(*int32)(unsafe.Add(a, uint32(rw)))
	if 1073741823 < Wo {
		goto ga
	}
	Wp = Wo + -1
	*(*int32)(unsafe.Add(a, uint32(rw))) = Wp
	if Wp != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, rw)
	a = m.M
ga:
	Wq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Wq
	aVX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aVZ = m.Env.PyObject_SetItem(m, aVX, b8, aVY)
	a = m.M
	if !(Wq <= aVZ) {
		Wr = 0
		c = b8
		d = 1556
		e = Wr
		f = Wr
		g = gz
		goto a
	}
	rx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ws = *(*int32)(unsafe.Add(a, uint32(rx)))
	if 1073741823 < Ws {
		goto gb
	}
	Wt = Ws + -1
	*(*int32)(unsafe.Add(a, uint32(rx))) = Wt
	if Wt != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, rx)
	a = m.M
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Wu = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Wu {
		goto gc
	}
	Wv = Wu + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Wv
	if Wv != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
gc:
	ry = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ww = *(*int32)(unsafe.Add(a, uint32(ry)))
	if 1073741823 < Ww {
		goto gd
	}
	Wx = Ww + -1
	*(*int32)(unsafe.Add(a, uint32(ry))) = Wx
	if Wx != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, ry)
	a = m.M
gd:
	Wy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Wy
	em = m.G1
	aV0 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[460])))
	aV1 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[58])))
	aV2 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[1])))
	aV3 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[461])))
	rz = Fn3377(m, em+780344, aV0, aV1, aV2, aV3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rz
	if rz == 0 {
		j = Wy
		k = 1558
		goto c
	}
	aV4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, rz)
	a = m.M
	rA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aV5 = *(*int32)(unsafe.Add(a, uint32(rA)+4))
	aV6 = m.G9
	aV7 = m.G1
	Wz = *(*int32)(unsafe.Add(a, uint32(aV7)+uint32(_consts[462])))
	WA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aV5 != aV6 {
		goto ra
	}
	aV8 = m.Env.PyDict_SetItem(m, rA, Wz, WA)
	a = m.M
	WB = aV8
rb:
	rB = 1
	if 0 <= WB {
		goto rc
	}
	rC = 0
	c = rC
	d = 1558
	e = rC
	f = rC
	g = rB
	goto a
ra:
	aV9 = m.Env.PyObject_SetItem(m, rA, Wz, WA)
	a = m.M
	WB = aV9
	goto rb
rc:
	rD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	WC = *(*int32)(unsafe.Add(a, uint32(rD)))
	if 1073741823 < WC {
		goto ge
	}
	WD = WC + -1
	*(*int32)(unsafe.Add(a, uint32(rD))) = WD
	if WD != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, rD)
	a = m.M
ge:
	WE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = WE
	aWa = m.G1
	aWb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aWc = *(*int32)(unsafe.Add(a, uint32(aWa)+uint32(_consts[462])))
	WF = m.Env.PyObject_GetItem(m, aWb, aWc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = WF
	if WF != 0 {
		goto rd
	}
	aWd = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aWe = *(*int32)(unsafe.Add(a, uint32(aWd)+uint32(_consts[462])))
	WG = Fn3367(m, aWe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = WG
	if WG == 0 {
		j = WE
		k = 1561
		goto c
	}
rd:
	aWf = m.G1
	aWg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aWh = *(*int32)(unsafe.Add(a, uint32(aWf)+uint32(_consts[298])))
	WH = m.Env.PyObject_GetItem(m, aWg, aWh)
	a = m.M
	if WH != 0 {
		bo = WH
		goto gf
	}
	aWi = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aWj = *(*int32)(unsafe.Add(a, uint32(aWi)+uint32(_consts[298])))
	WI = Fn3367(m, aWj)
	a = m.M
	if WI != 0 {
		bo = WI
		goto gf
	}
	anp = 0
re:
	anq = 0
	c = anp
	d = 1561
	e = anq
	f = anq
	g = rB
	goto a
gf:
	aWk = m.G1
	aWl = *(*int32)(unsafe.Add(a, uint32(aWk)+uint32(_consts[179])))
	rE = Fn3367(m, aWl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rE
	if rE == 0 {
		anp = bo
		goto re
	}
	rF = 0
	WJ = Fn3380(m, rE, rF, rF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = WJ
	if WJ == rF {
		goto gg
	}
	rG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WK = *(*int32)(unsafe.Add(a, uint32(rG)))
	if 1073741823 < WK {
		goto gh
	}
	WL = WK + -1
	*(*int32)(unsafe.Add(a, uint32(rG))) = WL
	if WL != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, rG)
	a = m.M
gh:
	WM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = WM
	aWm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aWn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aWo = m.Env.PyObject_SetItem(m, bo, aWm, aWn)
	a = m.M
	if aWo < WM {
		goto gg
	}
	WN = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < WN {
		goto gi
	}
	WO = WN + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = WO
	if WO != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
gi:
	rH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	WP = *(*int32)(unsafe.Add(a, uint32(rH)))
	if 1073741823 < WP {
		goto gj
	}
	WQ = WP + -1
	*(*int32)(unsafe.Add(a, uint32(rH))) = WQ
	if WQ != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, rH)
	a = m.M
gj:
	WR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = WR
	rI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	WS = *(*int32)(unsafe.Add(a, uint32(rI)))
	if 1073741823 < WS {
		goto gk
	}
	WT = WS + -1
	*(*int32)(unsafe.Add(a, uint32(rI))) = WT
	if WT != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, rI)
	a = m.M
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	en = m.G1
	aWp = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[463])))
	aWq = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[58])))
	aWr = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[1])))
	aWs = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[464])))
	rJ = Fn3377(m, en+780360, aWp, aWq, aWr, aWs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rJ
	if rJ != 0 {
		goto rf
	}
	h = WR
	i = 1563
b:
	ann = 0
	W = ann
	X = h
	bD = 1
	Y = ann
	bE = i
	goto q
gg:
	ano = 0
	c = bo
	d = 1561
	e = ano
	f = ano
	g = rB
	goto a
rf:
	aWt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, rJ)
	a = m.M
	rK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aWu = *(*int32)(unsafe.Add(a, uint32(rK)+4))
	aWv = m.G9
	aWw = m.G1
	WU = *(*int32)(unsafe.Add(a, uint32(aWw)+uint32(_consts[465])))
	WV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aWu != aWv {
		goto rg
	}
	aWx = m.Env.PyDict_SetItem(m, rK, WU, WV)
	a = m.M
	WW = aWx
rh:
	eo = 1
	if 0 <= WW {
		goto ri
	}
	rL = 0
	c = rL
	d = 1563
	e = rL
	f = rL
	g = eo
	goto a
rg:
	aWy = m.Env.PyObject_SetItem(m, rK, WU, WV)
	a = m.M
	WW = aWy
	goto rh
ri:
	rM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	WX = *(*int32)(unsafe.Add(a, uint32(rM)))
	if 1073741823 < WX {
		goto gl
	}
	WY = WX + -1
	*(*int32)(unsafe.Add(a, uint32(rM))) = WY
	if WY != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, rM)
	a = m.M
gl:
	WZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = WZ
	aWz = m.G1
	aWA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aWB = *(*int32)(unsafe.Add(a, uint32(aWz)+uint32(_consts[465])))
	W0 = m.Env.PyObject_GetItem(m, aWA, aWB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W0
	if W0 != 0 {
		goto rj
	}
	aWC = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aWD = *(*int32)(unsafe.Add(a, uint32(aWC)+uint32(_consts[465])))
	W1 = Fn3367(m, aWD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W1
	if W1 == 0 {
		h = WZ
		i = 1566
		goto b
	}
rj:
	aWE = m.G1
	aWF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aWG = *(*int32)(unsafe.Add(a, uint32(aWE)+uint32(_consts[298])))
	W2 = m.Env.PyObject_GetItem(m, aWF, aWG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W2
	if W2 != 0 {
		goto rk
	}
	aWH = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aWI = *(*int32)(unsafe.Add(a, uint32(aWH)+uint32(_consts[298])))
	W3 = Fn3367(m, aWI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W3
	if W3 == 0 {
		rN = 0
		c = rN
		d = 1566
		e = rN
		f = rN
		g = eo
		goto a
	}
rk:
	rO = 1566
	aWJ = m.G1
	aWK = *(*int32)(unsafe.Add(a, uint32(aWJ)+uint32(_consts[181])))
	b9 = Fn3367(m, aWK)
	a = m.M
	if b9 == 0 {
		J = rO
		K = eo
		goto j
	}
	W4 = 0
	W5 = Fn3380(m, b9, W4, W4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W5
	if W5 == 0 {
		r = b9
		s = rO
		t = eo
		goto e
	}
	W6 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < W6 {
		goto gm
	}
	W7 = W6 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = W7
	if W7 != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
gm:
	gA = 0
	aWL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aWM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aWN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aWO = m.Env.PyObject_SetItem(m, aWL, aWM, aWN)
	a = m.M
	if aWO < gA {
		c = gA
		d = rO
		e = gA
		f = gA
		g = eo
		goto a
	}
	rP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	W8 = *(*int32)(unsafe.Add(a, uint32(rP)))
	if 1073741823 < W8 {
		goto gn
	}
	W9 = W8 + -1
	*(*int32)(unsafe.Add(a, uint32(rP))) = W9
	if W9 != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, rP)
	a = m.M
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Xa = *(*int32)(unsafe.Add(a, uint32(rQ)))
	if 1073741823 < Xa {
		goto gp
	}
	Xb = Xa + -1
	*(*int32)(unsafe.Add(a, uint32(rQ))) = Xb
	if Xb != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, rQ)
	a = m.M
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	rR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Xc = *(*int32)(unsafe.Add(a, uint32(rR)))
	if 1073741823 < Xc {
		goto gq
	}
	Xd = Xc + -1
	*(*int32)(unsafe.Add(a, uint32(rR))) = Xd
	if Xd != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, rR)
	a = m.M
gq:
	Xe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Xe
	ep = m.G1
	aWP = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[466])))
	aWQ = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[58])))
	aWR = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[1])))
	aWS = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[467])))
	rS = Fn3377(m, ep+780376, aWP, aWQ, aWR, aWS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rS
	if rS == 0 {
		h = Xe
		i = 1568
		goto b
	}
	aWT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, rS)
	a = m.M
	rT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aWU = *(*int32)(unsafe.Add(a, uint32(rT)+4))
	aWV = m.G9
	aWW = m.G1
	Xf = *(*int32)(unsafe.Add(a, uint32(aWW)+uint32(_consts[468])))
	Xg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aWU != aWV {
		goto rl
	}
	aWX = m.Env.PyDict_SetItem(m, rT, Xf, Xg)
	a = m.M
	Xh = aWX
rm:
	gB = 1
	if 0 <= Xh {
		goto rn
	}
	rU = 0
	c = rU
	d = 1568
	e = rU
	f = rU
	g = gB
	goto a
rl:
	aWY = m.Env.PyObject_SetItem(m, rT, Xf, Xg)
	a = m.M
	Xh = aWY
	goto rm
rn:
	rV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Xi = *(*int32)(unsafe.Add(a, uint32(rV)))
	if 1073741823 < Xi {
		goto gr
	}
	Xj = Xi + -1
	*(*int32)(unsafe.Add(a, uint32(rV))) = Xj
	if Xj != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, rV)
	a = m.M
gr:
	Xk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Xk
	aWZ = m.G1
	aW0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aW1 = *(*int32)(unsafe.Add(a, uint32(aWZ)+uint32(_consts[468])))
	Xl = m.Env.PyObject_GetItem(m, aW0, aW1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Xl
	if Xl != 0 {
		goto ro
	}
	aW2 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aW3 = *(*int32)(unsafe.Add(a, uint32(aW2)+uint32(_consts[468])))
	Xm = Fn3367(m, aW3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Xm
	if Xm == 0 {
		h = Xk
		i = 1571
		goto b
	}
ro:
	aW4 = m.G1
	aW5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aW6 = *(*int32)(unsafe.Add(a, uint32(aW4)+uint32(_consts[298])))
	Xn = m.Env.PyObject_GetItem(m, aW5, aW6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Xn
	if Xn != 0 {
		goto rp
	}
	aW7 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aW8 = *(*int32)(unsafe.Add(a, uint32(aW7)+uint32(_consts[298])))
	Xo = Fn3367(m, aW8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Xo
	if Xo == 0 {
		goto gs
	}
rp:
	aW9 = m.G1
	aXa = *(*int32)(unsafe.Add(a, uint32(aW9)+uint32(_consts[140])))
	rW = Fn3367(m, aXa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rW
	if rW == 0 {
		goto gs
	}
	Xp = 0
	ca = Fn3380(m, rW, Xp, Xp)
	a = m.M
	if ca != 0 {
		goto rq
	}
	rX = 0
	c = rX
	d = 1571
	e = rX
	f = rX
	g = gB
	goto a
gs:
	y0 = 0
	c = y0
	d = 1571
	e = y0
	f = y0
	g = gB
	goto a
rq:
	rY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Xq = *(*int32)(unsafe.Add(a, uint32(rY)))
	if 1073741823 < Xq {
		goto gt
	}
	Xr = Xq + -1
	*(*int32)(unsafe.Add(a, uint32(rY))) = Xr
	if Xr != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, rY)
	a = m.M
gt:
	Xs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Xs
	aXb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aXc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aXd = m.Env.PyObject_SetItem(m, aXb, ca, aXc)
	a = m.M
	if !(Xs <= aXd) {
		Xt = 0
		c = ca
		d = 1571
		e = Xt
		f = Xt
		g = gB
		goto a
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Xu = *(*int32)(unsafe.Add(a, uint32(rZ)))
	if 1073741823 < Xu {
		goto gu
	}
	Xv = Xu + -1
	*(*int32)(unsafe.Add(a, uint32(rZ))) = Xv
	if Xv != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, rZ)
	a = m.M
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Xw = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < Xw {
		goto gv
	}
	Xx = Xw + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = Xx
	if Xx != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
gv:
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Xy = *(*int32)(unsafe.Add(a, uint32(r0)))
	if 1073741823 < Xy {
		goto gw
	}
	Xz = Xy + -1
	*(*int32)(unsafe.Add(a, uint32(r0))) = Xz
	if Xz != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, r0)
	a = m.M
gw:
	XA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = XA
	eq = m.G1
	aXe = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[469])))
	aXf = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[58])))
	aXg = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[1])))
	aXh = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[470])))
	r1 = Fn3377(m, eq+780392, aXe, aXf, aXg, aXh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r1
	if r1 == 0 {
		h = XA
		i = 1573
		goto b
	}
	aXi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r1)
	a = m.M
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aXj = *(*int32)(unsafe.Add(a, uint32(r2)+4))
	aXk = m.G9
	aXl = m.G1
	XB = *(*int32)(unsafe.Add(a, uint32(aXl)+uint32(_consts[471])))
	XC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aXj != aXk {
		goto rr
	}
	aXm = m.Env.PyDict_SetItem(m, r2, XB, XC)
	a = m.M
	XD = aXm
rs:
	r3 = 1
	if 0 <= XD {
		goto rt
	}
	r4 = 0
	c = r4
	d = 1573
	e = r4
	f = r4
	g = r3
	goto a
rr:
	aXn = m.Env.PyObject_SetItem(m, r2, XB, XC)
	a = m.M
	XD = aXn
	goto rs
rt:
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	XE = *(*int32)(unsafe.Add(a, uint32(r5)))
	if 1073741823 < XE {
		goto gx
	}
	XF = XE + -1
	*(*int32)(unsafe.Add(a, uint32(r5))) = XF
	if XF != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, r5)
	a = m.M
gx:
	XG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = XG
	aXo = m.G1
	aXp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aXq = *(*int32)(unsafe.Add(a, uint32(aXo)+uint32(_consts[471])))
	XH = m.Env.PyObject_GetItem(m, aXp, aXq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = XH
	if XH != 0 {
		goto ru
	}
	aXr = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aXs = *(*int32)(unsafe.Add(a, uint32(aXr)+uint32(_consts[471])))
	XI = Fn3367(m, aXs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = XI
	if XI == 0 {
		h = XG
		i = 1575
		goto b
	}
ru:
	aXt = m.G1
	aXu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aXv = *(*int32)(unsafe.Add(a, uint32(aXt)+uint32(_consts[298])))
	XJ = m.Env.PyObject_GetItem(m, aXu, aXv)
	a = m.M
	if XJ != 0 {
		bp = XJ
		goto gy
	}
	aXw = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aXx = *(*int32)(unsafe.Add(a, uint32(aXw)+uint32(_consts[298])))
	XK = Fn3367(m, aXx)
	a = m.M
	if XK != 0 {
		bp = XK
		goto gy
	}
	anl = 0
rv:
	anm = 0
	c = anl
	d = 1575
	e = anm
	f = anm
	g = r3
	goto a
gy:
	aXy = m.G1
	aXz = *(*int32)(unsafe.Add(a, uint32(aXy)+uint32(_consts[142])))
	r6 = Fn3367(m, aXz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r6
	if r6 == 0 {
		anl = bp
		goto rv
	}
	r7 = 0
	XL = Fn3380(m, r6, r7, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = XL
	if XL == r7 {
		goto gz
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XM = *(*int32)(unsafe.Add(a, uint32(r8)))
	if 1073741823 < XM {
		goto gA
	}
	XN = XM + -1
	*(*int32)(unsafe.Add(a, uint32(r8))) = XN
	if XN != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, r8)
	a = m.M
gA:
	XO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = XO
	aXA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aXB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aXC = m.Env.PyObject_SetItem(m, bp, aXA, aXB)
	a = m.M
	if aXC < XO {
		goto gz
	}
	XP = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < XP {
		goto gB
	}
	XQ = XP + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = XQ
	if XQ != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
gB:
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	XR = *(*int32)(unsafe.Add(a, uint32(r9)))
	if 1073741823 < XR {
		goto gC
	}
	XS = XR + -1
	*(*int32)(unsafe.Add(a, uint32(r9))) = XS
	if XS != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, r9)
	a = m.M
gC:
	XT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = XT
	sa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	XU = *(*int32)(unsafe.Add(a, uint32(sa)))
	if 1073741823 < XU {
		goto gD
	}
	XV = XU + -1
	*(*int32)(unsafe.Add(a, uint32(sa))) = XV
	if XV != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, sa)
	a = m.M
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	er = m.G1
	aXD = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[472])))
	aXE = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[58])))
	aXF = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[1])))
	aXG = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[473])))
	sb = Fn3377(m, er+780408, aXD, aXE, aXF, aXG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sb
	if sb != 0 {
		goto rw
	}
	h = XT
	i = 1577
	goto b
gz:
	ank = 0
	c = bp
	d = 1575
	e = ank
	f = ank
	g = r3
	goto a
rw:
	aXH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sb)
	a = m.M
	sc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aXI = *(*int32)(unsafe.Add(a, uint32(sc)+4))
	aXJ = m.G9
	aXK = m.G1
	XW = *(*int32)(unsafe.Add(a, uint32(aXK)+uint32(_consts[474])))
	XX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aXI != aXJ {
		goto rx
	}
	aXL = m.Env.PyDict_SetItem(m, sc, XW, XX)
	a = m.M
	XY = aXL
ry:
	es = 1
	if 0 <= XY {
		goto rz
	}
	sd = 0
	c = sd
	d = 1577
	e = sd
	f = sd
	g = es
	goto a
rx:
	aXM = m.Env.PyObject_SetItem(m, sc, XW, XX)
	a = m.M
	XY = aXM
	goto ry
rz:
	se = *(*int32)(unsafe.Add(a, uint32(b)+72))
	XZ = *(*int32)(unsafe.Add(a, uint32(se)))
	if 1073741823 < XZ {
		goto gE
	}
	X0 = XZ + -1
	*(*int32)(unsafe.Add(a, uint32(se))) = X0
	if X0 != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, se)
	a = m.M
gE:
	X1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X1
	aXN = m.G1
	aXO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aXP = *(*int32)(unsafe.Add(a, uint32(aXN)+uint32(_consts[474])))
	X2 = m.Env.PyObject_GetItem(m, aXO, aXP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X2
	if X2 != 0 {
		goto rA
	}
	aXQ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aXR = *(*int32)(unsafe.Add(a, uint32(aXQ)+uint32(_consts[474])))
	X3 = Fn3367(m, aXR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X3
	if X3 == 0 {
		h = X1
		i = 1579
		goto b
	}
rA:
	aXS = m.G1
	aXT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aXU = *(*int32)(unsafe.Add(a, uint32(aXS)+uint32(_consts[298])))
	X4 = m.Env.PyObject_GetItem(m, aXT, aXU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X4
	if X4 != 0 {
		goto rB
	}
	aXV = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aXW = *(*int32)(unsafe.Add(a, uint32(aXV)+uint32(_consts[298])))
	X5 = Fn3367(m, aXW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X5
	if X5 == 0 {
		sf = 0
		c = sf
		d = 1579
		e = sf
		f = sf
		g = es
		goto a
	}
rB:
	sg = 1579
	aXX = m.G1
	aXY = *(*int32)(unsafe.Add(a, uint32(aXX)+uint32(_consts[162])))
	cb = Fn3367(m, aXY)
	a = m.M
	if cb == 0 {
		J = sg
		K = es
		goto j
	}
	X6 = 0
	X7 = Fn3380(m, cb, X6, X6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X7
	if X7 == 0 {
		r = cb
		s = sg
		t = es
		goto e
	}
	X8 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < X8 {
		goto gF
	}
	X9 = X8 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = X9
	if X9 != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
gF:
	gC = 0
	aXZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aX0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX2 = m.Env.PyObject_SetItem(m, aXZ, aX0, aX1)
	a = m.M
	if aX2 < gC {
		c = gC
		d = sg
		e = gC
		f = gC
		g = es
		goto a
	}
	sh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ya = *(*int32)(unsafe.Add(a, uint32(sh)))
	if 1073741823 < Ya {
		goto gG
	}
	Yb = Ya + -1
	*(*int32)(unsafe.Add(a, uint32(sh))) = Yb
	if Yb != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, sh)
	a = m.M
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	si = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Yc = *(*int32)(unsafe.Add(a, uint32(si)))
	if 1073741823 < Yc {
		goto gH
	}
	Yd = Yc + -1
	*(*int32)(unsafe.Add(a, uint32(si))) = Yd
	if Yd != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, si)
	a = m.M
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	sj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ye = *(*int32)(unsafe.Add(a, uint32(sj)))
	if 1073741823 < Ye {
		goto gI
	}
	Yf = Ye + -1
	*(*int32)(unsafe.Add(a, uint32(sj))) = Yf
	if Yf != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, sj)
	a = m.M
gI:
	Yg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Yg
	et = m.G1
	aX3 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[475])))
	aX4 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[58])))
	aX5 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[1])))
	aX6 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[476])))
	sk = Fn3377(m, et+780424, aX3, aX4, aX5, aX6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sk
	if sk == 0 {
		h = Yg
		i = 1581
		goto b
	}
	aX7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sk)
	a = m.M
	sl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aX8 = *(*int32)(unsafe.Add(a, uint32(sl)+4))
	aX9 = m.G9
	aYa = m.G1
	Yh = *(*int32)(unsafe.Add(a, uint32(aYa)+uint32(_consts[477])))
	Yi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX8 != aX9 {
		goto rC
	}
	aYb = m.Env.PyDict_SetItem(m, sl, Yh, Yi)
	a = m.M
	Yj = aYb
rD:
	gD = 1
	if 0 <= Yj {
		goto rE
	}
	sm = 0
	c = sm
	d = 1581
	e = sm
	f = sm
	g = gD
	goto a
rC:
	aYc = m.Env.PyObject_SetItem(m, sl, Yh, Yi)
	a = m.M
	Yj = aYc
	goto rD
rE:
	sn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Yk = *(*int32)(unsafe.Add(a, uint32(sn)))
	if 1073741823 < Yk {
		goto gJ
	}
	Yl = Yk + -1
	*(*int32)(unsafe.Add(a, uint32(sn))) = Yl
	if Yl != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, sn)
	a = m.M
gJ:
	Ym = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ym
	aYd = m.G1
	aYe = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aYf = *(*int32)(unsafe.Add(a, uint32(aYd)+uint32(_consts[477])))
	Yn = m.Env.PyObject_GetItem(m, aYe, aYf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Yn
	if Yn != 0 {
		goto rF
	}
	aYg = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aYh = *(*int32)(unsafe.Add(a, uint32(aYg)+uint32(_consts[477])))
	Yo = Fn3367(m, aYh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Yo
	if Yo == 0 {
		h = Ym
		i = 1583
		goto b
	}
rF:
	aYi = m.G1
	aYj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aYk = *(*int32)(unsafe.Add(a, uint32(aYi)+uint32(_consts[298])))
	Yp = m.Env.PyObject_GetItem(m, aYj, aYk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Yp
	if Yp != 0 {
		goto rG
	}
	aYl = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aYm = *(*int32)(unsafe.Add(a, uint32(aYl)+uint32(_consts[298])))
	Yq = Fn3367(m, aYm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Yq
	if Yq == 0 {
		goto gK
	}
rG:
	aYn = m.G1
	aYo = *(*int32)(unsafe.Add(a, uint32(aYn)+uint32(_consts[164])))
	so = Fn3367(m, aYo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = so
	if so == 0 {
		goto gK
	}
	Yr = 0
	cc = Fn3380(m, so, Yr, Yr)
	a = m.M
	if cc != 0 {
		goto rH
	}
	sp = 0
	c = sp
	d = 1583
	e = sp
	f = sp
	g = gD
	goto a
gK:
	yZ = 0
	c = yZ
	d = 1583
	e = yZ
	f = yZ
	g = gD
	goto a
rH:
	sq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Ys = *(*int32)(unsafe.Add(a, uint32(sq)))
	if 1073741823 < Ys {
		goto gL
	}
	Yt = Ys + -1
	*(*int32)(unsafe.Add(a, uint32(sq))) = Yt
	if Yt != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, sq)
	a = m.M
gL:
	Yu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Yu
	aYp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aYq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aYr = m.Env.PyObject_SetItem(m, aYp, cc, aYq)
	a = m.M
	if !(Yu <= aYr) {
		Yv = 0
		c = cc
		d = 1583
		e = Yv
		f = Yv
		g = gD
		goto a
	}
	sr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Yw = *(*int32)(unsafe.Add(a, uint32(sr)))
	if 1073741823 < Yw {
		goto gM
	}
	Yx = Yw + -1
	*(*int32)(unsafe.Add(a, uint32(sr))) = Yx
	if Yx != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, sr)
	a = m.M
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Yy = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Yy {
		goto gN
	}
	Yz = Yy + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Yz
	if Yz != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
gN:
	ss = *(*int32)(unsafe.Add(a, uint32(b)+72))
	YA = *(*int32)(unsafe.Add(a, uint32(ss)))
	if 1073741823 < YA {
		goto gO
	}
	YB = YA + -1
	*(*int32)(unsafe.Add(a, uint32(ss))) = YB
	if YB != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, ss)
	a = m.M
gO:
	YC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = YC
	eu = m.G1
	aYs = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[478])))
	aYt = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[58])))
	aYu = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[1])))
	aYv = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[479])))
	st = Fn3377(m, eu+780440, aYs, aYt, aYu, aYv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = st
	if st == 0 {
		h = YC
		i = 1585
		goto b
	}
	aYw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, st)
	a = m.M
	su = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aYx = *(*int32)(unsafe.Add(a, uint32(su)+4))
	aYy = m.G9
	aYz = m.G1
	YD = *(*int32)(unsafe.Add(a, uint32(aYz)+uint32(_consts[480])))
	YE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aYx != aYy {
		goto rI
	}
	aYA = m.Env.PyDict_SetItem(m, su, YD, YE)
	a = m.M
	YF = aYA
rJ:
	sv = 1
	if 0 <= YF {
		goto rK
	}
	sw = 0
	c = sw
	d = 1585
	e = sw
	f = sw
	g = sv
	goto a
rI:
	aYB = m.Env.PyObject_SetItem(m, su, YD, YE)
	a = m.M
	YF = aYB
	goto rJ
rK:
	sx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	YG = *(*int32)(unsafe.Add(a, uint32(sx)))
	if 1073741823 < YG {
		goto gP
	}
	YH = YG + -1
	*(*int32)(unsafe.Add(a, uint32(sx))) = YH
	if YH != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, sx)
	a = m.M
gP:
	YI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = YI
	aYC = m.G1
	aYD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aYE = *(*int32)(unsafe.Add(a, uint32(aYC)+uint32(_consts[480])))
	YJ = m.Env.PyObject_GetItem(m, aYD, aYE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = YJ
	if YJ != 0 {
		goto rL
	}
	aYF = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aYG = *(*int32)(unsafe.Add(a, uint32(aYF)+uint32(_consts[480])))
	YK = Fn3367(m, aYG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = YK
	if YK == 0 {
		h = YI
		i = 1587
		goto b
	}
rL:
	aYH = m.G1
	aYI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aYJ = *(*int32)(unsafe.Add(a, uint32(aYH)+uint32(_consts[298])))
	YL = m.Env.PyObject_GetItem(m, aYI, aYJ)
	a = m.M
	if YL != 0 {
		bq = YL
		goto gQ
	}
	aYK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aYL = *(*int32)(unsafe.Add(a, uint32(aYK)+uint32(_consts[298])))
	YM = Fn3367(m, aYL)
	a = m.M
	if YM != 0 {
		bq = YM
		goto gQ
	}
	ani = 0
rM:
	anj = 0
	c = ani
	d = 1587
	e = anj
	f = anj
	g = sv
	goto a
gQ:
	aYM = m.G1
	aYN = *(*int32)(unsafe.Add(a, uint32(aYM)+uint32(_consts[166])))
	sy = Fn3367(m, aYN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sy
	if sy == 0 {
		ani = bq
		goto rM
	}
	sz = 0
	YN = Fn3380(m, sy, sz, sz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = YN
	if YN == sz {
		goto gR
	}
	sA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YO = *(*int32)(unsafe.Add(a, uint32(sA)))
	if 1073741823 < YO {
		goto gS
	}
	YP = YO + -1
	*(*int32)(unsafe.Add(a, uint32(sA))) = YP
	if YP != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, sA)
	a = m.M
gS:
	YQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = YQ
	aYO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aYP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aYQ = m.Env.PyObject_SetItem(m, bq, aYO, aYP)
	a = m.M
	if aYQ < YQ {
		goto gR
	}
	YR = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < YR {
		goto gT
	}
	YS = YR + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = YS
	if YS != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
gT:
	sB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	YT = *(*int32)(unsafe.Add(a, uint32(sB)))
	if 1073741823 < YT {
		goto gU
	}
	YU = YT + -1
	*(*int32)(unsafe.Add(a, uint32(sB))) = YU
	if YU != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, sB)
	a = m.M
gU:
	YV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = YV
	sC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	YW = *(*int32)(unsafe.Add(a, uint32(sC)))
	if 1073741823 < YW {
		goto gV
	}
	YX = YW + -1
	*(*int32)(unsafe.Add(a, uint32(sC))) = YX
	if YX != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, sC)
	a = m.M
gV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ev = m.G1
	aYR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[481])))
	aYS = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[58])))
	aYT = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[1])))
	aYU = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[482])))
	sD = Fn3377(m, ev+780456, aYR, aYS, aYT, aYU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sD
	if sD != 0 {
		goto rN
	}
	h = YV
	i = 1589
	goto b
gR:
	anh = 0
	c = bq
	d = 1587
	e = anh
	f = anh
	g = sv
	goto a
rN:
	aYV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sD)
	a = m.M
	sE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aYW = *(*int32)(unsafe.Add(a, uint32(sE)+4))
	aYX = m.G9
	aYY = m.G1
	YY = *(*int32)(unsafe.Add(a, uint32(aYY)+uint32(_consts[483])))
	YZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aYW != aYX {
		goto rO
	}
	aYZ = m.Env.PyDict_SetItem(m, sE, YY, YZ)
	a = m.M
	Y0 = aYZ
rP:
	ew = 1
	if 0 <= Y0 {
		goto rQ
	}
	sF = 0
	c = sF
	d = 1589
	e = sF
	f = sF
	g = ew
	goto a
rO:
	aY0 = m.Env.PyObject_SetItem(m, sE, YY, YZ)
	a = m.M
	Y0 = aY0
	goto rP
rQ:
	sG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y1 = *(*int32)(unsafe.Add(a, uint32(sG)))
	if 1073741823 < Y1 {
		goto gW
	}
	Y2 = Y1 + -1
	*(*int32)(unsafe.Add(a, uint32(sG))) = Y2
	if Y2 != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, sG)
	a = m.M
gW:
	Y3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y3
	aY1 = m.G1
	aY2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aY3 = *(*int32)(unsafe.Add(a, uint32(aY1)+uint32(_consts[483])))
	Y4 = m.Env.PyObject_GetItem(m, aY2, aY3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y4
	if Y4 != 0 {
		goto rR
	}
	aY4 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aY5 = *(*int32)(unsafe.Add(a, uint32(aY4)+uint32(_consts[483])))
	Y5 = Fn3367(m, aY5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y5
	if Y5 == 0 {
		h = Y3
		i = 1591
		goto b
	}
rR:
	aY6 = m.G1
	aY7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aY8 = *(*int32)(unsafe.Add(a, uint32(aY6)+uint32(_consts[298])))
	Y6 = m.Env.PyObject_GetItem(m, aY7, aY8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y6
	if Y6 != 0 {
		goto rS
	}
	aY9 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aZa = *(*int32)(unsafe.Add(a, uint32(aY9)+uint32(_consts[298])))
	Y7 = Fn3367(m, aZa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y7
	if Y7 == 0 {
		sH = 0
		c = sH
		d = 1591
		e = sH
		f = sH
		g = ew
		goto a
	}
rS:
	sI = 1591
	aZb = m.G1
	aZc = *(*int32)(unsafe.Add(a, uint32(aZb)+uint32(_consts[128])))
	cd = Fn3367(m, aZc)
	a = m.M
	if cd == 0 {
		J = sI
		K = ew
		goto j
	}
	Y8 = 0
	Y9 = Fn3380(m, cd, Y8, Y8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y9
	if Y9 == 0 {
		r = cd
		s = sI
		t = ew
		goto e
	}
	Za = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Za {
		goto gX
	}
	Zb = Za + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Zb
	if Zb != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
gX:
	gE = 0
	aZd = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aZe = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZg = m.Env.PyObject_SetItem(m, aZd, aZe, aZf)
	a = m.M
	if aZg < gE {
		c = gE
		d = sI
		e = gE
		f = gE
		g = ew
		goto a
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Zc = *(*int32)(unsafe.Add(a, uint32(sJ)))
	if 1073741823 < Zc {
		goto gY
	}
	Zd = Zc + -1
	*(*int32)(unsafe.Add(a, uint32(sJ))) = Zd
	if Zd != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, sJ)
	a = m.M
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	sK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ze = *(*int32)(unsafe.Add(a, uint32(sK)))
	if 1073741823 < Ze {
		goto gZ
	}
	Zf = Ze + -1
	*(*int32)(unsafe.Add(a, uint32(sK))) = Zf
	if Zf != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, sK)
	a = m.M
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	sL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Zg = *(*int32)(unsafe.Add(a, uint32(sL)))
	if 1073741823 < Zg {
		goto g0
	}
	Zh = Zg + -1
	*(*int32)(unsafe.Add(a, uint32(sL))) = Zh
	if Zh != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, sL)
	a = m.M
g0:
	Zi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Zi
	ex = m.G1
	aZh = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[484])))
	aZi = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[58])))
	aZj = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[1])))
	aZk = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[485])))
	sM = Fn3377(m, ex+780472, aZh, aZi, aZj, aZk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sM
	if sM == 0 {
		h = Zi
		i = 1593
		goto b
	}
	aZl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sM)
	a = m.M
	sN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZm = *(*int32)(unsafe.Add(a, uint32(sN)+4))
	aZn = m.G9
	aZo = m.G1
	Zj = *(*int32)(unsafe.Add(a, uint32(aZo)+uint32(_consts[486])))
	Zk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZm != aZn {
		goto rT
	}
	aZp = m.Env.PyDict_SetItem(m, sN, Zj, Zk)
	a = m.M
	Zl = aZp
rU:
	gF = 1
	if 0 <= Zl {
		goto rV
	}
	sO = 0
	c = sO
	d = 1593
	e = sO
	f = sO
	g = gF
	goto a
rT:
	aZq = m.Env.PyObject_SetItem(m, sN, Zj, Zk)
	a = m.M
	Zl = aZq
	goto rU
rV:
	sP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Zm = *(*int32)(unsafe.Add(a, uint32(sP)))
	if 1073741823 < Zm {
		goto g1
	}
	Zn = Zm + -1
	*(*int32)(unsafe.Add(a, uint32(sP))) = Zn
	if Zn != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, sP)
	a = m.M
g1:
	Zo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Zo
	aZr = m.G1
	aZs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZt = *(*int32)(unsafe.Add(a, uint32(aZr)+uint32(_consts[486])))
	Zp = m.Env.PyObject_GetItem(m, aZs, aZt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Zp
	if Zp != 0 {
		goto rW
	}
	aZu = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aZv = *(*int32)(unsafe.Add(a, uint32(aZu)+uint32(_consts[486])))
	Zq = Fn3367(m, aZv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Zq
	if Zq == 0 {
		h = Zo
		i = 1595
		goto b
	}
rW:
	aZw = m.G1
	aZx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZy = *(*int32)(unsafe.Add(a, uint32(aZw)+uint32(_consts[298])))
	Zr = m.Env.PyObject_GetItem(m, aZx, aZy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Zr
	if Zr != 0 {
		goto rX
	}
	aZz = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aZA = *(*int32)(unsafe.Add(a, uint32(aZz)+uint32(_consts[298])))
	Zs = Fn3367(m, aZA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Zs
	if Zs == 0 {
		goto g2
	}
rX:
	aZB = m.G1
	aZC = *(*int32)(unsafe.Add(a, uint32(aZB)+uint32(_consts[114])))
	sQ = Fn3367(m, aZC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sQ
	if sQ == 0 {
		goto g2
	}
	Zt = 0
	ce = Fn3380(m, sQ, Zt, Zt)
	a = m.M
	if ce != 0 {
		goto rY
	}
	sR = 0
	c = sR
	d = 1595
	e = sR
	f = sR
	g = gF
	goto a
g2:
	yY = 0
	c = yY
	d = 1595
	e = yY
	f = yY
	g = gF
	goto a
rY:
	sS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Zu = *(*int32)(unsafe.Add(a, uint32(sS)))
	if 1073741823 < Zu {
		goto g3
	}
	Zv = Zu + -1
	*(*int32)(unsafe.Add(a, uint32(sS))) = Zv
	if Zv != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, sS)
	a = m.M
g3:
	Zw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Zw
	aZD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZF = m.Env.PyObject_SetItem(m, aZD, ce, aZE)
	a = m.M
	if !(Zw <= aZF) {
		Zx = 0
		c = ce
		d = 1595
		e = Zx
		f = Zx
		g = gF
		goto a
	}
	sT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Zy = *(*int32)(unsafe.Add(a, uint32(sT)))
	if 1073741823 < Zy {
		goto g4
	}
	Zz = Zy + -1
	*(*int32)(unsafe.Add(a, uint32(sT))) = Zz
	if Zz != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, sT)
	a = m.M
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ZA = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < ZA {
		goto g5
	}
	ZB = ZA + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ZB
	if ZB != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
g5:
	sU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ZC = *(*int32)(unsafe.Add(a, uint32(sU)))
	if 1073741823 < ZC {
		goto g6
	}
	ZD = ZC + -1
	*(*int32)(unsafe.Add(a, uint32(sU))) = ZD
	if ZD != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, sU)
	a = m.M
g6:
	ZE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ZE
	ey = m.G1
	aZG = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[487])))
	aZH = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[58])))
	aZI = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[1])))
	aZJ = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[488])))
	sV = Fn3377(m, ey+780488, aZG, aZH, aZI, aZJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sV
	if sV == 0 {
		h = ZE
		i = 1597
		goto b
	}
	aZK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sV)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZL = *(*int32)(unsafe.Add(a, uint32(sW)+4))
	aZM = m.G9
	aZN = m.G1
	ZF = *(*int32)(unsafe.Add(a, uint32(aZN)+uint32(_consts[489])))
	ZG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZL != aZM {
		goto rZ
	}
	aZO = m.Env.PyDict_SetItem(m, sW, ZF, ZG)
	a = m.M
	ZH = aZO
r0:
	sX = 1
	if 0 <= ZH {
		goto r1
	}
	sY = 0
	c = sY
	d = 1597
	e = sY
	f = sY
	g = sX
	goto a
rZ:
	aZP = m.Env.PyObject_SetItem(m, sW, ZF, ZG)
	a = m.M
	ZH = aZP
	goto r0
r1:
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ZI = *(*int32)(unsafe.Add(a, uint32(sZ)))
	if 1073741823 < ZI {
		goto g7
	}
	ZJ = ZI + -1
	*(*int32)(unsafe.Add(a, uint32(sZ))) = ZJ
	if ZJ != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, sZ)
	a = m.M
g7:
	ZK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ZK
	aZQ = m.G1
	aZR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZS = *(*int32)(unsafe.Add(a, uint32(aZQ)+uint32(_consts[489])))
	ZL = m.Env.PyObject_GetItem(m, aZR, aZS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ZL
	if ZL != 0 {
		goto r2
	}
	aZT = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aZU = *(*int32)(unsafe.Add(a, uint32(aZT)+uint32(_consts[489])))
	ZM = Fn3367(m, aZU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ZM
	if ZM == 0 {
		h = ZK
		i = 1599
		goto b
	}
r2:
	aZV = m.G1
	aZW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZX = *(*int32)(unsafe.Add(a, uint32(aZV)+uint32(_consts[298])))
	ZN = m.Env.PyObject_GetItem(m, aZW, aZX)
	a = m.M
	if ZN != 0 {
		br = ZN
		goto g8
	}
	aZY = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aZZ = *(*int32)(unsafe.Add(a, uint32(aZY)+uint32(_consts[298])))
	ZO = Fn3367(m, aZZ)
	a = m.M
	if ZO != 0 {
		br = ZO
		goto g8
	}
	anf = 0
r3:
	ang = 0
	c = anf
	d = 1599
	e = ang
	f = ang
	g = sX
	goto a
g8:
	aZ0 = m.G1
	aZ1 = *(*int32)(unsafe.Add(a, uint32(aZ0)+uint32(_consts[187])))
	s0 = Fn3367(m, aZ1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s0
	if s0 == 0 {
		anf = br
		goto r3
	}
	s1 = 0
	ZP = Fn3380(m, s0, s1, s1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ZP
	if ZP == s1 {
		goto g9
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZQ = *(*int32)(unsafe.Add(a, uint32(s2)))
	if 1073741823 < ZQ {
		goto ha
	}
	ZR = ZQ + -1
	*(*int32)(unsafe.Add(a, uint32(s2))) = ZR
	if ZR != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, s2)
	a = m.M
ha:
	ZS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ZS
	aZ2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aZ3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZ4 = m.Env.PyObject_SetItem(m, br, aZ2, aZ3)
	a = m.M
	if aZ4 < ZS {
		goto g9
	}
	ZT = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ZT {
		goto hb
	}
	ZU = ZT + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ZU
	if ZU != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
hb:
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ZV = *(*int32)(unsafe.Add(a, uint32(s3)))
	if 1073741823 < ZV {
		goto hc
	}
	ZW = ZV + -1
	*(*int32)(unsafe.Add(a, uint32(s3))) = ZW
	if ZW != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, s3)
	a = m.M
hc:
	ZX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ZX
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ZY = *(*int32)(unsafe.Add(a, uint32(s4)))
	if 1073741823 < ZY {
		goto hd
	}
	ZZ = ZY + -1
	*(*int32)(unsafe.Add(a, uint32(s4))) = ZZ
	if ZZ != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, s4)
	a = m.M
hd:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ez = m.G1
	aZ5 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[490])))
	aZ6 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[58])))
	aZ7 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[1])))
	aZ8 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[491])))
	s5 = Fn3377(m, ez+780504, aZ5, aZ6, aZ7, aZ8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s5
	if s5 != 0 {
		goto r4
	}
	h = ZX
	i = 1601
	goto b
g9:
	ane = 0
	c = br
	d = 1599
	e = ane
	f = ane
	g = sX
	goto a
r4:
	aZ9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s5)
	a = m.M
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0a = *(*int32)(unsafe.Add(a, uint32(s6)+4))
	a0b = m.G9
	a0c = m.G1
	Z0 = *(*int32)(unsafe.Add(a, uint32(a0c)+uint32(_consts[492])))
	Z1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0a != a0b {
		goto r5
	}
	a0d = m.Env.PyDict_SetItem(m, s6, Z0, Z1)
	a = m.M
	Z2 = a0d
r6:
	eA = 1
	if 0 <= Z2 {
		goto r7
	}
	s7 = 0
	c = s7
	d = 1601
	e = s7
	f = s7
	g = eA
	goto a
r5:
	a0e = m.Env.PyObject_SetItem(m, s6, Z0, Z1)
	a = m.M
	Z2 = a0e
	goto r6
r7:
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z3 = *(*int32)(unsafe.Add(a, uint32(s8)))
	if 1073741823 < Z3 {
		goto he
	}
	Z4 = Z3 + -1
	*(*int32)(unsafe.Add(a, uint32(s8))) = Z4
	if Z4 != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, s8)
	a = m.M
he:
	Z5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z5
	a0f = m.G1
	a0g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0h = *(*int32)(unsafe.Add(a, uint32(a0f)+uint32(_consts[492])))
	Z6 = m.Env.PyObject_GetItem(m, a0g, a0h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z6
	if Z6 != 0 {
		goto r8
	}
	a0i = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a0j = *(*int32)(unsafe.Add(a, uint32(a0i)+uint32(_consts[492])))
	Z7 = Fn3367(m, a0j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z7
	if Z7 == 0 {
		h = Z5
		i = 1604
		goto b
	}
r8:
	a0k = m.G1
	a0l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0m = *(*int32)(unsafe.Add(a, uint32(a0k)+uint32(_consts[298])))
	Z8 = m.Env.PyObject_GetItem(m, a0l, a0m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z8
	if Z8 != 0 {
		goto r9
	}
	a0n = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a0o = *(*int32)(unsafe.Add(a, uint32(a0n)+uint32(_consts[298])))
	Z9 = Fn3367(m, a0o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z9
	if Z9 == 0 {
		s9 = 0
		c = s9
		d = 1604
		e = s9
		f = s9
		g = eA
		goto a
	}
r9:
	ta = 1604
	a0p = m.G1
	a0q = *(*int32)(unsafe.Add(a, uint32(a0p)+uint32(_consts[191])))
	cf = Fn3367(m, a0q)
	a = m.M
	if cf == 0 {
		J = ta
		K = eA
		goto j
	}
	aaa = 0
	aab = Fn3380(m, cf, aaa, aaa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aab
	if aab == 0 {
		r = cf
		s = ta
		t = eA
		goto e
	}
	aac = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aac {
		goto hf
	}
	aad = aac + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = aad
	if aad != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
hf:
	gG = 0
	a0r = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a0s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0u = m.Env.PyObject_SetItem(m, a0r, a0s, a0t)
	a = m.M
	if a0u < gG {
		c = gG
		d = ta
		e = gG
		f = gG
		g = eA
		goto a
	}
	tb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aae = *(*int32)(unsafe.Add(a, uint32(tb)))
	if 1073741823 < aae {
		goto hg
	}
	aaf = aae + -1
	*(*int32)(unsafe.Add(a, uint32(tb))) = aaf
	if aaf != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, tb)
	a = m.M
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	tc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aag = *(*int32)(unsafe.Add(a, uint32(tc)))
	if 1073741823 < aag {
		goto hh
	}
	aah = aag + -1
	*(*int32)(unsafe.Add(a, uint32(tc))) = aah
	if aah != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, tc)
	a = m.M
hh:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	td = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aai = *(*int32)(unsafe.Add(a, uint32(td)))
	if 1073741823 < aai {
		goto hi
	}
	aaj = aai + -1
	*(*int32)(unsafe.Add(a, uint32(td))) = aaj
	if aaj != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, td)
	a = m.M
hi:
	aak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aak
	eB = m.G1
	a0v = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[493])))
	a0w = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[58])))
	a0x = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[1])))
	a0y = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[494])))
	te = Fn3377(m, eB+780520, a0v, a0w, a0x, a0y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = te
	if te == 0 {
		h = aak
		i = 1606
		goto b
	}
	a0z = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, te)
	a = m.M
	tf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0A = *(*int32)(unsafe.Add(a, uint32(tf)+4))
	a0B = m.G9
	a0C = m.G1
	aal = *(*int32)(unsafe.Add(a, uint32(a0C)+uint32(_consts[495])))
	aam = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0A != a0B {
		goto sa
	}
	a0D = m.Env.PyDict_SetItem(m, tf, aal, aam)
	a = m.M
	aan = a0D
sb:
	gH = 1
	if 0 <= aan {
		goto sc
	}
	tg = 0
	c = tg
	d = 1606
	e = tg
	f = tg
	g = gH
	goto a
sa:
	a0E = m.Env.PyObject_SetItem(m, tf, aal, aam)
	a = m.M
	aan = a0E
	goto sb
sc:
	th = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aao = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < aao {
		goto hj
	}
	aap = aao + -1
	*(*int32)(unsafe.Add(a, uint32(th))) = aap
	if aap != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, th)
	a = m.M
hj:
	aaq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aaq
	a0F = m.G1
	a0G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0H = *(*int32)(unsafe.Add(a, uint32(a0F)+uint32(_consts[495])))
	aar = m.Env.PyObject_GetItem(m, a0G, a0H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aar
	if aar != 0 {
		goto sd
	}
	a0I = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a0J = *(*int32)(unsafe.Add(a, uint32(a0I)+uint32(_consts[495])))
	aas = Fn3367(m, a0J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aas
	if aas == 0 {
		h = aaq
		i = 1609
		goto b
	}
sd:
	a0K = m.G1
	a0L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0M = *(*int32)(unsafe.Add(a, uint32(a0K)+uint32(_consts[298])))
	aat = m.Env.PyObject_GetItem(m, a0L, a0M)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aat
	if aat != 0 {
		goto se
	}
	a0N = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a0O = *(*int32)(unsafe.Add(a, uint32(a0N)+uint32(_consts[298])))
	aau = Fn3367(m, a0O)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aau
	if aau == 0 {
		goto hk
	}
se:
	a0P = m.G1
	a0Q = *(*int32)(unsafe.Add(a, uint32(a0P)+uint32(_consts[126])))
	ti = Fn3367(m, a0Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ti
	if ti == 0 {
		goto hk
	}
	aav = 0
	cg = Fn3380(m, ti, aav, aav)
	a = m.M
	if cg != 0 {
		goto sf
	}
	tj = 0
	c = tj
	d = 1609
	e = tj
	f = tj
	g = gH
	goto a
hk:
	yX = 0
	c = yX
	d = 1609
	e = yX
	f = yX
	g = gH
	goto a
sf:
	tk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aaw = *(*int32)(unsafe.Add(a, uint32(tk)))
	if 1073741823 < aaw {
		goto hl
	}
	aax = aaw + -1
	*(*int32)(unsafe.Add(a, uint32(tk))) = aax
	if aax != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, tk)
	a = m.M
hl:
	aay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aay
	a0R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0T = m.Env.PyObject_SetItem(m, a0R, cg, a0S)
	a = m.M
	if !(aay <= a0T) {
		aaz = 0
		c = cg
		d = 1609
		e = aaz
		f = aaz
		g = gH
		goto a
	}
	tl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaA = *(*int32)(unsafe.Add(a, uint32(tl)))
	if 1073741823 < aaA {
		goto hm
	}
	aaB = aaA + -1
	*(*int32)(unsafe.Add(a, uint32(tl))) = aaB
	if aaB != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, tl)
	a = m.M
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aaC = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aaC {
		goto hn
	}
	aaD = aaC + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = aaD
	if aaD != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
hn:
	tm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aaE = *(*int32)(unsafe.Add(a, uint32(tm)))
	if 1073741823 < aaE {
		goto ho
	}
	aaF = aaE + -1
	*(*int32)(unsafe.Add(a, uint32(tm))) = aaF
	if aaF != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, tm)
	a = m.M
ho:
	aaG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aaG
	eC = m.G1
	a0U = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[496])))
	a0V = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[58])))
	a0W = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[1])))
	a0X = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[497])))
	tn = Fn3377(m, eC+780536, a0U, a0V, a0W, a0X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tn
	if tn == 0 {
		h = aaG
		i = 1611
		goto b
	}
	a0Y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, tn)
	a = m.M
	to = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0Z = *(*int32)(unsafe.Add(a, uint32(to)+4))
	a00 = m.G9
	a01 = m.G1
	aaH = *(*int32)(unsafe.Add(a, uint32(a01)+uint32(_consts[498])))
	aaI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0Z != a00 {
		goto sg
	}
	a02 = m.Env.PyDict_SetItem(m, to, aaH, aaI)
	a = m.M
	aaJ = a02
sh:
	tp = 1
	if 0 <= aaJ {
		goto si
	}
	tq = 0
	c = tq
	d = 1611
	e = tq
	f = tq
	g = tp
	goto a
sg:
	a03 = m.Env.PyObject_SetItem(m, to, aaH, aaI)
	a = m.M
	aaJ = a03
	goto sh
si:
	tr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aaK = *(*int32)(unsafe.Add(a, uint32(tr)))
	if 1073741823 < aaK {
		goto hp
	}
	aaL = aaK + -1
	*(*int32)(unsafe.Add(a, uint32(tr))) = aaL
	if aaL != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, tr)
	a = m.M
hp:
	aaM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aaM
	a04 = m.G1
	a05 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a06 = *(*int32)(unsafe.Add(a, uint32(a04)+uint32(_consts[498])))
	aaN = m.Env.PyObject_GetItem(m, a05, a06)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aaN
	if aaN != 0 {
		goto sj
	}
	a07 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a08 = *(*int32)(unsafe.Add(a, uint32(a07)+uint32(_consts[498])))
	aaO = Fn3367(m, a08)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aaO
	if aaO == 0 {
		h = aaM
		i = 1616
		goto b
	}
sj:
	a09 = m.G1
	a1a = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1b = *(*int32)(unsafe.Add(a, uint32(a09)+uint32(_consts[298])))
	aaP = m.Env.PyObject_GetItem(m, a1a, a1b)
	a = m.M
	if aaP != 0 {
		bs = aaP
		goto hq
	}
	a1c = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a1d = *(*int32)(unsafe.Add(a, uint32(a1c)+uint32(_consts[298])))
	aaQ = Fn3367(m, a1d)
	a = m.M
	if aaQ != 0 {
		bs = aaQ
		goto hq
	}
	anc = 0
sk:
	and = 0
	c = anc
	d = 1616
	e = and
	f = and
	g = tp
	goto a
hq:
	a1e = m.G1
	a1f = *(*int32)(unsafe.Add(a, uint32(a1e)+uint32(_consts[112])))
	ts = Fn3367(m, a1f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ts
	if ts == 0 {
		anc = bs
		goto sk
	}
	tt = 0
	aaR = Fn3380(m, ts, tt, tt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aaR
	if aaR == tt {
		goto hr
	}
	tu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaS = *(*int32)(unsafe.Add(a, uint32(tu)))
	if 1073741823 < aaS {
		goto hs
	}
	aaT = aaS + -1
	*(*int32)(unsafe.Add(a, uint32(tu))) = aaT
	if aaT != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, tu)
	a = m.M
hs:
	aaU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aaU
	a1g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a1h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1i = m.Env.PyObject_SetItem(m, bs, a1g, a1h)
	a = m.M
	if a1i < aaU {
		goto hr
	}
	aaV = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aaV {
		goto ht
	}
	aaW = aaV + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = aaW
	if aaW != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ht:
	tv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aaX = *(*int32)(unsafe.Add(a, uint32(tv)))
	if 1073741823 < aaX {
		goto hu
	}
	aaY = aaX + -1
	*(*int32)(unsafe.Add(a, uint32(tv))) = aaY
	if aaY != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, tv)
	a = m.M
hu:
	aaZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aaZ
	tw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa0 = *(*int32)(unsafe.Add(a, uint32(tw)))
	if 1073741823 < aa0 {
		goto hv
	}
	aa1 = aa0 + -1
	*(*int32)(unsafe.Add(a, uint32(tw))) = aa1
	if aa1 != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, tw)
	a = m.M
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eD = m.G1
	a1j = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[499])))
	a1k = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[58])))
	a1l = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	a1m = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[500])))
	tx = Fn3377(m, eD+780552, a1j, a1k, a1l, a1m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tx
	if tx != 0 {
		goto sl
	}
	h = aaZ
	i = 1623
	goto b
hr:
	anb = 0
	c = bs
	d = 1616
	e = anb
	f = anb
	g = tp
	goto a
sl:
	a1n = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, tx)
	a = m.M
	ty = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1o = *(*int32)(unsafe.Add(a, uint32(ty)+4))
	a1p = m.G9
	a1q = m.G1
	aa2 = *(*int32)(unsafe.Add(a, uint32(a1q)+uint32(_consts[501])))
	aa3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a1o != a1p {
		goto sm
	}
	a1r = m.Env.PyDict_SetItem(m, ty, aa2, aa3)
	a = m.M
	aa4 = a1r
sn:
	if 0 <= aa4 {
		goto so
	}
	tz = 0
	c = tz
	d = 1623
	e = tz
	f = tz
	g = 1
	goto a
sm:
	a1s = m.Env.PyObject_SetItem(m, ty, aa2, aa3)
	a = m.M
	aa4 = a1s
	goto sn
so:
	tA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa5 = *(*int32)(unsafe.Add(a, uint32(tA)))
	if 1073741823 < aa5 {
		goto hw
	}
	aa6 = aa5 + -1
	*(*int32)(unsafe.Add(a, uint32(tA))) = aa6
	if aa6 != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, tA)
	a = m.M
hw:
	aa7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa7
	eE = m.G1
	a1t = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[502])))
	a1u = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[58])))
	a1v = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[1])))
	a1w = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[503])))
	tB = Fn3377(m, eE+780568, a1t, a1u, a1v, a1w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tB
	if tB == 0 {
		h = aa7
		i = 1635
		goto b
	}
	a1x = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, tB)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1y = *(*int32)(unsafe.Add(a, uint32(tC)+4))
	a1z = m.G9
	a1A = m.G1
	aa8 = *(*int32)(unsafe.Add(a, uint32(a1A)+uint32(_consts[504])))
	aa9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a1y != a1z {
		goto sp
	}
	a1B = m.Env.PyDict_SetItem(m, tC, aa8, aa9)
	a = m.M
	aba = a1B
sq:
	eF = 1
	if 0 <= aba {
		goto sr
	}
	tD = 0
	c = tD
	d = 1635
	e = tD
	f = tD
	g = eF
	goto a
sp:
	a1C = m.Env.PyObject_SetItem(m, tC, aa8, aa9)
	a = m.M
	aba = a1C
	goto sq
sr:
	tE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abb = *(*int32)(unsafe.Add(a, uint32(tE)))
	if 1073741823 < abb {
		goto hx
	}
	abc = abb + -1
	*(*int32)(unsafe.Add(a, uint32(tE))) = abc
	if abc != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, tE)
	a = m.M
hx:
	abd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abd
	a1D = m.G1
	a1E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1F = *(*int32)(unsafe.Add(a, uint32(a1D)+uint32(_consts[504])))
	abe = m.Env.PyObject_GetItem(m, a1E, a1F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abe
	if abe != 0 {
		goto ss
	}
	a1G = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a1H = *(*int32)(unsafe.Add(a, uint32(a1G)+uint32(_consts[504])))
	abf = Fn3367(m, a1H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abf
	if abf == 0 {
		h = abd
		i = 1640
		goto b
	}
ss:
	a1I = m.G1
	a1J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1K = *(*int32)(unsafe.Add(a, uint32(a1I)+uint32(_consts[298])))
	abg = m.Env.PyObject_GetItem(m, a1J, a1K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = abg
	if abg != 0 {
		goto st
	}
	a1L = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a1M = *(*int32)(unsafe.Add(a, uint32(a1L)+uint32(_consts[298])))
	abh = Fn3367(m, a1M)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = abh
	if abh == 0 {
		tF = 0
		c = tF
		d = 1640
		e = tF
		f = tF
		g = eF
		goto a
	}
st:
	tG = 1640
	a1N = m.G1
	a1O = *(*int32)(unsafe.Add(a, uint32(a1N)+uint32(_consts[122])))
	ch = Fn3367(m, a1O)
	a = m.M
	if ch == 0 {
		J = tG
		K = eF
		goto j
	}
	abi = 0
	abj = Fn3380(m, ch, abi, abi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = abj
	if abj == 0 {
		r = ch
		s = tG
		t = eF
		goto e
	}
	abk = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < abk {
		goto hy
	}
	abl = abk + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = abl
	if abl != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
hy:
	gI = 0
	a1P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a1Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a1R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1S = m.Env.PyObject_SetItem(m, a1P, a1Q, a1R)
	a = m.M
	if a1S < gI {
		c = gI
		d = tG
		e = gI
		f = gI
		g = eF
		goto a
	}
	tH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	abm = *(*int32)(unsafe.Add(a, uint32(tH)))
	if 1073741823 < abm {
		goto hz
	}
	abn = abm + -1
	*(*int32)(unsafe.Add(a, uint32(tH))) = abn
	if abn != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, tH)
	a = m.M
hz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	tI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abo = *(*int32)(unsafe.Add(a, uint32(tI)))
	if 1073741823 < abo {
		goto hA
	}
	abp = abo + -1
	*(*int32)(unsafe.Add(a, uint32(tI))) = abp
	if abp != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, tI)
	a = m.M
hA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abq = *(*int32)(unsafe.Add(a, uint32(tJ)))
	if 1073741823 < abq {
		goto hB
	}
	abr = abq + -1
	*(*int32)(unsafe.Add(a, uint32(tJ))) = abr
	if abr != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, tJ)
	a = m.M
hB:
	abs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abs
	eG = m.G1
	a1T = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[505])))
	a1U = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[58])))
	a1V = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[1])))
	a1W = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[506])))
	tK = Fn3377(m, eG+780584, a1T, a1U, a1V, a1W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tK
	if tK == 0 {
		h = abs
		i = 1642
		goto b
	}
	a1X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, tK)
	a = m.M
	tL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1Y = *(*int32)(unsafe.Add(a, uint32(tL)+4))
	a1Z = m.G9
	a10 = m.G1
	abt = *(*int32)(unsafe.Add(a, uint32(a10)+uint32(_consts[507])))
	abu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a1Y != a1Z {
		goto su
	}
	a11 = m.Env.PyDict_SetItem(m, tL, abt, abu)
	a = m.M
	abv = a11
sv:
	gJ = 1
	if 0 <= abv {
		goto sw
	}
	tM = 0
	c = tM
	d = 1642
	e = tM
	f = tM
	g = gJ
	goto a
su:
	a12 = m.Env.PyObject_SetItem(m, tL, abt, abu)
	a = m.M
	abv = a12
	goto sv
sw:
	tN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abw = *(*int32)(unsafe.Add(a, uint32(tN)))
	if 1073741823 < abw {
		goto hC
	}
	abx = abw + -1
	*(*int32)(unsafe.Add(a, uint32(tN))) = abx
	if abx != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, tN)
	a = m.M
hC:
	aby = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aby
	a13 = m.G1
	a14 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a15 = *(*int32)(unsafe.Add(a, uint32(a13)+uint32(_consts[507])))
	abz = m.Env.PyObject_GetItem(m, a14, a15)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abz
	if abz != 0 {
		goto sx
	}
	a16 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a17 = *(*int32)(unsafe.Add(a, uint32(a16)+uint32(_consts[507])))
	abA = Fn3367(m, a17)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abA
	if abA == 0 {
		h = aby
		i = 1647
		goto b
	}
sx:
	a18 = m.G1
	a19 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2a = *(*int32)(unsafe.Add(a, uint32(a18)+uint32(_consts[298])))
	abB = m.Env.PyObject_GetItem(m, a19, a2a)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = abB
	if abB != 0 {
		goto sy
	}
	a2b = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a2c = *(*int32)(unsafe.Add(a, uint32(a2b)+uint32(_consts[298])))
	abC = Fn3367(m, a2c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = abC
	if abC == 0 {
		goto hD
	}
sy:
	a2d = m.G1
	a2e = *(*int32)(unsafe.Add(a, uint32(a2d)+uint32(_consts[130])))
	tO = Fn3367(m, a2e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tO
	if tO == 0 {
		goto hD
	}
	abD = 0
	ci = Fn3380(m, tO, abD, abD)
	a = m.M
	if ci != 0 {
		goto sz
	}
	tP = 0
	c = tP
	d = 1647
	e = tP
	f = tP
	g = gJ
	goto a
hD:
	yW = 0
	c = yW
	d = 1647
	e = yW
	f = yW
	g = gJ
	goto a
sz:
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	abE = *(*int32)(unsafe.Add(a, uint32(tQ)))
	if 1073741823 < abE {
		goto hE
	}
	abF = abE + -1
	*(*int32)(unsafe.Add(a, uint32(tQ))) = abF
	if abF != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, tQ)
	a = m.M
hE:
	abG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = abG
	a2f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a2g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a2h = m.Env.PyObject_SetItem(m, a2f, ci, a2g)
	a = m.M
	if !(abG <= a2h) {
		abH = 0
		c = ci
		d = 1647
		e = abH
		f = abH
		g = gJ
		goto a
	}
	tR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abI = *(*int32)(unsafe.Add(a, uint32(tR)))
	if 1073741823 < abI {
		goto hF
	}
	abJ = abI + -1
	*(*int32)(unsafe.Add(a, uint32(tR))) = abJ
	if abJ != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, tR)
	a = m.M
hF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	abK = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < abK {
		goto hG
	}
	abL = abK + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = abL
	if abL != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
hG:
	tS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abM = *(*int32)(unsafe.Add(a, uint32(tS)))
	if 1073741823 < abM {
		goto hH
	}
	abN = abM + -1
	*(*int32)(unsafe.Add(a, uint32(tS))) = abN
	if abN != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, tS)
	a = m.M
hH:
	abO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abO
	eH = m.G1
	a2i = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[508])))
	a2j = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[58])))
	a2k = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[1])))
	a2l = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[509])))
	tT = Fn3377(m, eH+780600, a2i, a2j, a2k, a2l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tT
	if tT == 0 {
		h = abO
		i = 1649
		goto b
	}
	a2m = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, tT)
	a = m.M
	tU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2n = *(*int32)(unsafe.Add(a, uint32(tU)+4))
	a2o = m.G9
	a2p = m.G1
	abP = *(*int32)(unsafe.Add(a, uint32(a2p)+uint32(_consts[510])))
	abQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a2n != a2o {
		goto sA
	}
	a2q = m.Env.PyDict_SetItem(m, tU, abP, abQ)
	a = m.M
	abR = a2q
sB:
	tV = 1
	if 0 <= abR {
		goto sC
	}
	tW = 0
	c = tW
	d = 1649
	e = tW
	f = tW
	g = tV
	goto a
sA:
	a2r = m.Env.PyObject_SetItem(m, tU, abP, abQ)
	a = m.M
	abR = a2r
	goto sB
sC:
	tX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abS = *(*int32)(unsafe.Add(a, uint32(tX)))
	if 1073741823 < abS {
		goto hI
	}
	abT = abS + -1
	*(*int32)(unsafe.Add(a, uint32(tX))) = abT
	if abT != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, tX)
	a = m.M
hI:
	abU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abU
	a2s = m.G1
	a2t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2u = *(*int32)(unsafe.Add(a, uint32(a2s)+uint32(_consts[510])))
	abV = m.Env.PyObject_GetItem(m, a2t, a2u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abV
	if abV != 0 {
		goto sD
	}
	a2v = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a2w = *(*int32)(unsafe.Add(a, uint32(a2v)+uint32(_consts[510])))
	abW = Fn3367(m, a2w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abW
	if abW == 0 {
		h = abU
		i = 1654
		goto b
	}
sD:
	a2x = m.G1
	a2y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2z = *(*int32)(unsafe.Add(a, uint32(a2x)+uint32(_consts[298])))
	abX = m.Env.PyObject_GetItem(m, a2y, a2z)
	a = m.M
	if abX != 0 {
		bt = abX
		goto hJ
	}
	a2A = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a2B = *(*int32)(unsafe.Add(a, uint32(a2A)+uint32(_consts[298])))
	abY = Fn3367(m, a2B)
	a = m.M
	if abY != 0 {
		bt = abY
		goto hJ
	}
	am9 = 0
sE:
	ana = 0
	c = am9
	d = 1654
	e = ana
	f = ana
	g = tV
	goto a
hJ:
	a2C = m.G1
	a2D = *(*int32)(unsafe.Add(a, uint32(a2C)+uint32(_consts[154])))
	tY = Fn3367(m, a2D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tY
	if tY == 0 {
		am9 = bt
		goto sE
	}
	tZ = 0
	abZ = Fn3380(m, tY, tZ, tZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = abZ
	if abZ == tZ {
		goto hK
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab0 = *(*int32)(unsafe.Add(a, uint32(t0)))
	if 1073741823 < ab0 {
		goto hL
	}
	ab1 = ab0 + -1
	*(*int32)(unsafe.Add(a, uint32(t0))) = ab1
	if ab1 != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, t0)
	a = m.M
hL:
	ab2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab2
	a2E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a2F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a2G = m.Env.PyObject_SetItem(m, bt, a2E, a2F)
	a = m.M
	if a2G < ab2 {
		goto hK
	}
	ab3 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ab3 {
		goto hM
	}
	ab4 = ab3 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ab4
	if ab4 != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
hM:
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ab5 = *(*int32)(unsafe.Add(a, uint32(t1)))
	if 1073741823 < ab5 {
		goto hN
	}
	ab6 = ab5 + -1
	*(*int32)(unsafe.Add(a, uint32(t1))) = ab6
	if ab6 != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, t1)
	a = m.M
hN:
	ab7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab7
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ab8 = *(*int32)(unsafe.Add(a, uint32(t2)))
	if 1073741823 < ab8 {
		goto hO
	}
	ab9 = ab8 + -1
	*(*int32)(unsafe.Add(a, uint32(t2))) = ab9
	if ab9 != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, t2)
	a = m.M
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eI = m.G1
	a2H = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[511])))
	a2I = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[58])))
	a2J = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[1])))
	a2K = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[512])))
	t3 = Fn3377(m, eI+780616, a2H, a2I, a2J, a2K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t3
	if t3 != 0 {
		goto sF
	}
	h = ab7
	i = 1656
	goto b
hK:
	am8 = 0
	c = bt
	d = 1654
	e = am8
	f = am8
	g = tV
	goto a
sF:
	a2L = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t3)
	a = m.M
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2M = *(*int32)(unsafe.Add(a, uint32(t4)+4))
	a2N = m.G9
	a2O = m.G1
	aca = *(*int32)(unsafe.Add(a, uint32(a2O)+uint32(_consts[513])))
	acb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a2M != a2N {
		goto sG
	}
	a2P = m.Env.PyDict_SetItem(m, t4, aca, acb)
	a = m.M
	acc = a2P
sH:
	eJ = 1
	if 0 <= acc {
		goto sI
	}
	t5 = 0
	c = t5
	d = 1656
	e = t5
	f = t5
	g = eJ
	goto a
sG:
	a2Q = m.Env.PyObject_SetItem(m, t4, aca, acb)
	a = m.M
	acc = a2Q
	goto sH
sI:
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	acd = *(*int32)(unsafe.Add(a, uint32(t6)))
	if 1073741823 < acd {
		goto hP
	}
	ace = acd + -1
	*(*int32)(unsafe.Add(a, uint32(t6))) = ace
	if ace != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, t6)
	a = m.M
hP:
	acf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acf
	a2R = m.G1
	a2S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2T = *(*int32)(unsafe.Add(a, uint32(a2R)+uint32(_consts[513])))
	acg = m.Env.PyObject_GetItem(m, a2S, a2T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acg
	if acg != 0 {
		goto sJ
	}
	a2U = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a2V = *(*int32)(unsafe.Add(a, uint32(a2U)+uint32(_consts[513])))
	ach = Fn3367(m, a2V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ach
	if ach == 0 {
		h = acf
		i = 1662
		goto b
	}
sJ:
	a2W = m.G1
	a2X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2Y = *(*int32)(unsafe.Add(a, uint32(a2W)+uint32(_consts[298])))
	aci = m.Env.PyObject_GetItem(m, a2X, a2Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aci
	if aci != 0 {
		goto sK
	}
	a2Z = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a20 = *(*int32)(unsafe.Add(a, uint32(a2Z)+uint32(_consts[298])))
	acj = Fn3367(m, a20)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = acj
	if acj == 0 {
		t7 = 0
		c = t7
		d = 1662
		e = t7
		f = t7
		g = eJ
		goto a
	}
sK:
	t8 = 1662
	a21 = m.G1
	a22 = *(*int32)(unsafe.Add(a, uint32(a21)+uint32(_consts[193])))
	cj = Fn3367(m, a22)
	a = m.M
	if cj == 0 {
		J = t8
		K = eJ
		goto j
	}
	ack = 0
	acl = Fn3380(m, cj, ack, ack)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = acl
	if acl == 0 {
		r = cj
		s = t8
		t = eJ
		goto e
	}
	acm = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < acm {
		goto hQ
	}
	acn = acm + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = acn
	if acn != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
hQ:
	gK = 0
	a23 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a24 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a25 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a26 = m.Env.PyObject_SetItem(m, a23, a24, a25)
	a = m.M
	if a26 < gK {
		c = gK
		d = t8
		e = gK
		f = gK
		g = eJ
		goto a
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aco = *(*int32)(unsafe.Add(a, uint32(t9)))
	if 1073741823 < aco {
		goto hR
	}
	acp = aco + -1
	*(*int32)(unsafe.Add(a, uint32(t9))) = acp
	if acp != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, t9)
	a = m.M
hR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ua = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acq = *(*int32)(unsafe.Add(a, uint32(ua)))
	if 1073741823 < acq {
		goto hS
	}
	acr = acq + -1
	*(*int32)(unsafe.Add(a, uint32(ua))) = acr
	if acr != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, ua)
	a = m.M
hS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ub = *(*int32)(unsafe.Add(a, uint32(b)+72))
	acs = *(*int32)(unsafe.Add(a, uint32(ub)))
	if 1073741823 < acs {
		goto hT
	}
	act = acs + -1
	*(*int32)(unsafe.Add(a, uint32(ub))) = act
	if act != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, ub)
	a = m.M
hT:
	acu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acu
	eK = m.G1
	a27 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[514])))
	a28 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[58])))
	a29 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[1])))
	a3a = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[515])))
	uc = Fn3377(m, eK+780632, a27, a28, a29, a3a)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uc
	if uc == 0 {
		h = acu
		i = 1664
		goto b
	}
	a3b = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uc)
	a = m.M
	ud = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a3c = *(*int32)(unsafe.Add(a, uint32(ud)+4))
	a3d = m.G9
	a3e = m.G1
	acv = *(*int32)(unsafe.Add(a, uint32(a3e)+uint32(_consts[516])))
	acw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3c != a3d {
		goto sL
	}
	a3f = m.Env.PyDict_SetItem(m, ud, acv, acw)
	a = m.M
	acx = a3f
sM:
	gL = 1
	if 0 <= acx {
		goto sN
	}
	ue = 0
	c = ue
	d = 1664
	e = ue
	f = ue
	g = gL
	goto a
sL:
	a3g = m.Env.PyObject_SetItem(m, ud, acv, acw)
	a = m.M
	acx = a3g
	goto sM
sN:
	uf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	acy = *(*int32)(unsafe.Add(a, uint32(uf)))
	if 1073741823 < acy {
		goto hU
	}
	acz = acy + -1
	*(*int32)(unsafe.Add(a, uint32(uf))) = acz
	if acz != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, uf)
	a = m.M
hU:
	acA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acA
	a3h = m.G1
	a3i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a3j = *(*int32)(unsafe.Add(a, uint32(a3h)+uint32(_consts[516])))
	acB = m.Env.PyObject_GetItem(m, a3i, a3j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acB
	if acB != 0 {
		goto sO
	}
	a3k = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a3l = *(*int32)(unsafe.Add(a, uint32(a3k)+uint32(_consts[516])))
	acC = Fn3367(m, a3l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acC
	if acC == 0 {
		h = acA
		i = 1669
		goto b
	}
sO:
	a3m = m.G1
	a3n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a3o = *(*int32)(unsafe.Add(a, uint32(a3m)+uint32(_consts[298])))
	acD = m.Env.PyObject_GetItem(m, a3n, a3o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = acD
	if acD != 0 {
		goto sP
	}
	a3p = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a3q = *(*int32)(unsafe.Add(a, uint32(a3p)+uint32(_consts[298])))
	acE = Fn3367(m, a3q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = acE
	if acE == 0 {
		goto hV
	}
sP:
	a3r = m.G1
	a3s = *(*int32)(unsafe.Add(a, uint32(a3r)+uint32(_consts[110])))
	ug = Fn3367(m, a3s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ug
	if ug == 0 {
		goto hV
	}
	acF = 0
	ck = Fn3380(m, ug, acF, acF)
	a = m.M
	if ck != 0 {
		goto sQ
	}
	uh = 0
	c = uh
	d = 1669
	e = uh
	f = uh
	g = gL
	goto a
hV:
	yV = 0
	c = yV
	d = 1669
	e = yV
	f = yV
	g = gL
	goto a
sQ:
	ui = *(*int32)(unsafe.Add(a, uint32(b)+68))
	acG = *(*int32)(unsafe.Add(a, uint32(ui)))
	if 1073741823 < acG {
		goto hW
	}
	acH = acG + -1
	*(*int32)(unsafe.Add(a, uint32(ui))) = acH
	if acH != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, ui)
	a = m.M
hW:
	acI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = acI
	a3t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a3u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3v = m.Env.PyObject_SetItem(m, a3t, ck, a3u)
	a = m.M
	if !(acI <= a3v) {
		acJ = 0
		c = ck
		d = 1669
		e = acJ
		f = acJ
		g = gL
		goto a
	}
	uj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acK = *(*int32)(unsafe.Add(a, uint32(uj)))
	if 1073741823 < acK {
		goto hX
	}
	acL = acK + -1
	*(*int32)(unsafe.Add(a, uint32(uj))) = acL
	if acL != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, uj)
	a = m.M
hX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	acM = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < acM {
		goto hY
	}
	acN = acM + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = acN
	if acN != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
hY:
	uk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	acO = *(*int32)(unsafe.Add(a, uint32(uk)))
	if 1073741823 < acO {
		goto hZ
	}
	acP = acO + -1
	*(*int32)(unsafe.Add(a, uint32(uk))) = acP
	if acP != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, uk)
	a = m.M
hZ:
	acQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acQ
	eL = m.G1
	a3w = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[517])))
	a3x = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[58])))
	a3y = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[1])))
	a3z = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[518])))
	ul = Fn3377(m, eL+780648, a3w, a3x, a3y, a3z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ul
	if ul == 0 {
		h = acQ
		i = 1671
		goto b
	}
	a3A = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ul)
	a = m.M
	um = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a3B = *(*int32)(unsafe.Add(a, uint32(um)+4))
	a3C = m.G9
	a3D = m.G1
	acR = *(*int32)(unsafe.Add(a, uint32(a3D)+uint32(_consts[519])))
	acS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3B != a3C {
		goto sR
	}
	a3E = m.Env.PyDict_SetItem(m, um, acR, acS)
	a = m.M
	acT = a3E
sS:
	un = 1
	if 0 <= acT {
		goto sT
	}
	uo = 0
	c = uo
	d = 1671
	e = uo
	f = uo
	g = un
	goto a
sR:
	a3F = m.Env.PyObject_SetItem(m, um, acR, acS)
	a = m.M
	acT = a3F
	goto sS
sT:
	up = *(*int32)(unsafe.Add(a, uint32(b)+72))
	acU = *(*int32)(unsafe.Add(a, uint32(up)))
	if 1073741823 < acU {
		goto h0
	}
	acV = acU + -1
	*(*int32)(unsafe.Add(a, uint32(up))) = acV
	if acV != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, up)
	a = m.M
h0:
	acW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acW
	a3G = m.G1
	a3H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a3I = *(*int32)(unsafe.Add(a, uint32(a3G)+uint32(_consts[519])))
	acX = m.Env.PyObject_GetItem(m, a3H, a3I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acX
	if acX != 0 {
		goto sU
	}
	a3J = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a3K = *(*int32)(unsafe.Add(a, uint32(a3J)+uint32(_consts[519])))
	acY = Fn3367(m, a3K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acY
	if acY == 0 {
		h = acW
		i = 1677
		goto b
	}
sU:
	a3L = m.G1
	a3M = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a3N = *(*int32)(unsafe.Add(a, uint32(a3L)+uint32(_consts[298])))
	acZ = m.Env.PyObject_GetItem(m, a3M, a3N)
	a = m.M
	if acZ != 0 {
		bu = acZ
		goto h1
	}
	a3O = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a3P = *(*int32)(unsafe.Add(a, uint32(a3O)+uint32(_consts[298])))
	ac0 = Fn3367(m, a3P)
	a = m.M
	if ac0 != 0 {
		bu = ac0
		goto h1
	}
	am6 = 0
sV:
	am7 = 0
	c = am6
	d = 1677
	e = am7
	f = am7
	g = un
	goto a
h1:
	a3Q = m.G1
	a3R = *(*int32)(unsafe.Add(a, uint32(a3Q)+uint32(_consts[195])))
	uq = Fn3367(m, a3R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uq
	if uq == 0 {
		am6 = bu
		goto sV
	}
	ur = 0
	ac1 = Fn3380(m, uq, ur, ur)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac1
	if ac1 == ur {
		goto h2
	}
	us = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac2 = *(*int32)(unsafe.Add(a, uint32(us)))
	if 1073741823 < ac2 {
		goto h3
	}
	ac3 = ac2 + -1
	*(*int32)(unsafe.Add(a, uint32(us))) = ac3
	if ac3 != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, us)
	a = m.M
h3:
	ac4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac4
	a3S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a3T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3U = m.Env.PyObject_SetItem(m, bu, a3S, a3T)
	a = m.M
	if a3U < ac4 {
		goto h2
	}
	ac5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ac5 {
		goto h4
	}
	ac6 = ac5 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ac6
	if ac6 != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
h4:
	ut = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ac7 = *(*int32)(unsafe.Add(a, uint32(ut)))
	if 1073741823 < ac7 {
		goto h5
	}
	ac8 = ac7 + -1
	*(*int32)(unsafe.Add(a, uint32(ut))) = ac8
	if ac8 != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, ut)
	a = m.M
h5:
	ac9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac9
	uu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ada = *(*int32)(unsafe.Add(a, uint32(uu)))
	if 1073741823 < ada {
		goto h6
	}
	adb = ada + -1
	*(*int32)(unsafe.Add(a, uint32(uu))) = adb
	if adb != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, uu)
	a = m.M
h6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eM = m.G1
	a3V = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[520])))
	a3W = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[58])))
	a3X = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[1])))
	a3Y = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[521])))
	uv = Fn3377(m, eM+780664, a3V, a3W, a3X, a3Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uv
	if uv != 0 {
		goto sW
	}
	h = ac9
	i = 1679
	goto b
h2:
	am5 = 0
	c = bu
	d = 1677
	e = am5
	f = am5
	g = un
	goto a
sW:
	a3Z = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uv)
	a = m.M
	uw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a30 = *(*int32)(unsafe.Add(a, uint32(uw)+4))
	a31 = m.G9
	a32 = m.G1
	adc = *(*int32)(unsafe.Add(a, uint32(a32)+uint32(_consts[522])))
	add = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a30 != a31 {
		goto sX
	}
	a33 = m.Env.PyDict_SetItem(m, uw, adc, add)
	a = m.M
	ade = a33
sY:
	eN = 1
	if 0 <= ade {
		goto sZ
	}
	ux = 0
	c = ux
	d = 1679
	e = ux
	f = ux
	g = eN
	goto a
sX:
	a34 = m.Env.PyObject_SetItem(m, uw, adc, add)
	a = m.M
	ade = a34
	goto sY
sZ:
	uy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	adf = *(*int32)(unsafe.Add(a, uint32(uy)))
	if 1073741823 < adf {
		goto h7
	}
	adg = adf + -1
	*(*int32)(unsafe.Add(a, uint32(uy))) = adg
	if adg != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, uy)
	a = m.M
h7:
	adh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adh
	a35 = m.G1
	a36 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a37 = *(*int32)(unsafe.Add(a, uint32(a35)+uint32(_consts[522])))
	adi = m.Env.PyObject_GetItem(m, a36, a37)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adi
	if adi != 0 {
		goto s0
	}
	a38 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a39 = *(*int32)(unsafe.Add(a, uint32(a38)+uint32(_consts[522])))
	adj = Fn3367(m, a39)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adj
	if adj == 0 {
		h = adh
		i = 1682
		goto b
	}
s0:
	a4a = m.G1
	a4b = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a4c = *(*int32)(unsafe.Add(a, uint32(a4a)+uint32(_consts[298])))
	adk = m.Env.PyObject_GetItem(m, a4b, a4c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = adk
	if adk != 0 {
		goto s1
	}
	a4d = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a4e = *(*int32)(unsafe.Add(a, uint32(a4d)+uint32(_consts[298])))
	adl = Fn3367(m, a4e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = adl
	if adl == 0 {
		uz = 0
		c = uz
		d = 1682
		e = uz
		f = uz
		g = eN
		goto a
	}
s1:
	uA = 1682
	a4f = m.G1
	a4g = *(*int32)(unsafe.Add(a, uint32(a4f)+uint32(_consts[156])))
	cl = Fn3367(m, a4g)
	a = m.M
	if cl == 0 {
		J = uA
		K = eN
		goto j
	}
	adm = 0
	adn = Fn3380(m, cl, adm, adm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = adn
	if adn == 0 {
		r = cl
		s = uA
		t = eN
		goto e
	}
	ado = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ado {
		goto h8
	}
	adp = ado + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = adp
	if adp != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
h8:
	gM = 0
	a4h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a4i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a4k = m.Env.PyObject_SetItem(m, a4h, a4i, a4j)
	a = m.M
	if a4k < gM {
		c = gM
		d = uA
		e = gM
		f = gM
		g = eN
		goto a
	}
	uB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	adq = *(*int32)(unsafe.Add(a, uint32(uB)))
	if 1073741823 < adq {
		goto h9
	}
	adr = adq + -1
	*(*int32)(unsafe.Add(a, uint32(uB))) = adr
	if adr != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, uB)
	a = m.M
h9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	uC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ads = *(*int32)(unsafe.Add(a, uint32(uC)))
	if 1073741823 < ads {
		goto ia
	}
	adt = ads + -1
	*(*int32)(unsafe.Add(a, uint32(uC))) = adt
	if adt != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, uC)
	a = m.M
ia:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	uD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	adu = *(*int32)(unsafe.Add(a, uint32(uD)))
	if 1073741823 < adu {
		goto ib
	}
	adv = adu + -1
	*(*int32)(unsafe.Add(a, uint32(uD))) = adv
	if adv != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, uD)
	a = m.M
ib:
	adw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adw
	eO = m.G1
	a4l = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[523])))
	a4m = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[58])))
	a4n = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[1])))
	a4o = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[524])))
	uE = Fn3377(m, eO+780680, a4l, a4m, a4n, a4o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uE
	if uE == 0 {
		h = adw
		i = 1684
		goto b
	}
	a4p = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uE)
	a = m.M
	uF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a4q = *(*int32)(unsafe.Add(a, uint32(uF)+4))
	a4r = m.G9
	a4s = m.G1
	adx = *(*int32)(unsafe.Add(a, uint32(a4s)+uint32(_consts[525])))
	ady = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a4q != a4r {
		goto s2
	}
	a4t = m.Env.PyDict_SetItem(m, uF, adx, ady)
	a = m.M
	adz = a4t
s3:
	gN = 1
	if 0 <= adz {
		goto s4
	}
	uG = 0
	c = uG
	d = 1684
	e = uG
	f = uG
	g = gN
	goto a
s2:
	a4u = m.Env.PyObject_SetItem(m, uF, adx, ady)
	a = m.M
	adz = a4u
	goto s3
s4:
	uH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	adA = *(*int32)(unsafe.Add(a, uint32(uH)))
	if 1073741823 < adA {
		goto ic
	}
	adB = adA + -1
	*(*int32)(unsafe.Add(a, uint32(uH))) = adB
	if adB != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, uH)
	a = m.M
ic:
	adC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adC
	a4v = m.G1
	a4w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a4x = *(*int32)(unsafe.Add(a, uint32(a4v)+uint32(_consts[525])))
	adD = m.Env.PyObject_GetItem(m, a4w, a4x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adD
	if adD != 0 {
		goto s5
	}
	a4y = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a4z = *(*int32)(unsafe.Add(a, uint32(a4y)+uint32(_consts[525])))
	adE = Fn3367(m, a4z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adE
	if adE == 0 {
		h = adC
		i = 1687
		goto b
	}
s5:
	a4A = m.G1
	a4B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a4C = *(*int32)(unsafe.Add(a, uint32(a4A)+uint32(_consts[298])))
	adF = m.Env.PyObject_GetItem(m, a4B, a4C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = adF
	if adF != 0 {
		goto s6
	}
	a4D = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a4E = *(*int32)(unsafe.Add(a, uint32(a4D)+uint32(_consts[298])))
	adG = Fn3367(m, a4E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = adG
	if adG == 0 {
		goto id
	}
s6:
	a4F = m.G1
	a4G = *(*int32)(unsafe.Add(a, uint32(a4F)+uint32(_consts[158])))
	uI = Fn3367(m, a4G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = uI
	if uI == 0 {
		goto id
	}
	adH = 0
	cm = Fn3380(m, uI, adH, adH)
	a = m.M
	if cm != 0 {
		goto s7
	}
	uJ = 0
	c = uJ
	d = 1687
	e = uJ
	f = uJ
	g = gN
	goto a
id:
	yU = 0
	c = yU
	d = 1687
	e = yU
	f = yU
	g = gN
	goto a
s7:
	uK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	adI = *(*int32)(unsafe.Add(a, uint32(uK)))
	if 1073741823 < adI {
		goto ie
	}
	adJ = adI + -1
	*(*int32)(unsafe.Add(a, uint32(uK))) = adJ
	if adJ != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, uK)
	a = m.M
ie:
	adK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = adK
	a4H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a4J = m.Env.PyObject_SetItem(m, a4H, cm, a4I)
	a = m.M
	if !(adK <= a4J) {
		adL = 0
		c = cm
		d = 1687
		e = adL
		f = adL
		g = gN
		goto a
	}
	uL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adM = *(*int32)(unsafe.Add(a, uint32(uL)))
	if 1073741823 < adM {
		goto ig
	}
	adN = adM + -1
	*(*int32)(unsafe.Add(a, uint32(uL))) = adN
	if adN != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, uL)
	a = m.M
ig:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	adO = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < adO {
		goto ih
	}
	adP = adO + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = adP
	if adP != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ih:
	uM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	adQ = *(*int32)(unsafe.Add(a, uint32(uM)))
	if 1073741823 < adQ {
		goto ii
	}
	adR = adQ + -1
	*(*int32)(unsafe.Add(a, uint32(uM))) = adR
	if adR != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, uM)
	a = m.M
ii:
	adS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adS
	eP = m.G1
	a4K = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[526])))
	a4L = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[58])))
	a4M = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	a4N = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[527])))
	uN = Fn3377(m, eP+780696, a4K, a4L, a4M, a4N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uN
	if uN == 0 {
		h = adS
		i = 1689
		goto b
	}
	a4O = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uN)
	a = m.M
	uO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a4P = *(*int32)(unsafe.Add(a, uint32(uO)+4))
	a4Q = m.G9
	a4R = m.G1
	adT = *(*int32)(unsafe.Add(a, uint32(a4R)+uint32(_consts[528])))
	adU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a4P != a4Q {
		goto s8
	}
	a4S = m.Env.PyDict_SetItem(m, uO, adT, adU)
	a = m.M
	adV = a4S
s9:
	uP = 1
	if 0 <= adV {
		goto ta
	}
	uQ = 0
	c = uQ
	d = 1689
	e = uQ
	f = uQ
	g = uP
	goto a
s8:
	a4T = m.Env.PyObject_SetItem(m, uO, adT, adU)
	a = m.M
	adV = a4T
	goto s9
ta:
	uR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	adW = *(*int32)(unsafe.Add(a, uint32(uR)))
	if 1073741823 < adW {
		goto ij
	}
	adX = adW + -1
	*(*int32)(unsafe.Add(a, uint32(uR))) = adX
	if adX != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, uR)
	a = m.M
ij:
	adY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adY
	a4U = m.G1
	a4V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a4W = *(*int32)(unsafe.Add(a, uint32(a4U)+uint32(_consts[528])))
	adZ = m.Env.PyObject_GetItem(m, a4V, a4W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adZ
	if adZ != 0 {
		goto tb
	}
	a4X = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a4Y = *(*int32)(unsafe.Add(a, uint32(a4X)+uint32(_consts[528])))
	ad0 = Fn3367(m, a4Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad0
	if ad0 == 0 {
		h = adY
		i = 1692
		goto b
	}
tb:
	a4Z = m.G1
	a40 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a41 = *(*int32)(unsafe.Add(a, uint32(a4Z)+uint32(_consts[298])))
	ad1 = m.Env.PyObject_GetItem(m, a40, a41)
	a = m.M
	if ad1 != 0 {
		bv = ad1
		goto ik
	}
	a42 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a43 = *(*int32)(unsafe.Add(a, uint32(a42)+uint32(_consts[298])))
	ad2 = Fn3367(m, a43)
	a = m.M
	if ad2 != 0 {
		bv = ad2
		goto ik
	}
	am3 = 0
tc:
	am4 = 0
	c = am3
	d = 1692
	e = am4
	f = am4
	g = uP
	goto a
ik:
	a44 = m.G1
	a45 = *(*int32)(unsafe.Add(a, uint32(a44)+uint32(_consts[160])))
	uS = Fn3367(m, a45)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uS
	if uS == 0 {
		am3 = bv
		goto tc
	}
	uT = 0
	ad3 = Fn3380(m, uS, uT, uT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad3
	if ad3 == uT {
		goto il
	}
	uU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad4 = *(*int32)(unsafe.Add(a, uint32(uU)))
	if 1073741823 < ad4 {
		goto im
	}
	ad5 = ad4 + -1
	*(*int32)(unsafe.Add(a, uint32(uU))) = ad5
	if ad5 != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, uU)
	a = m.M
im:
	ad6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad6
	a46 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a47 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a48 = m.Env.PyObject_SetItem(m, bv, a46, a47)
	a = m.M
	if a48 < ad6 {
		goto il
	}
	ad7 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ad7 {
		goto in
	}
	ad8 = ad7 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ad8
	if ad8 != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
in:
	uV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ad9 = *(*int32)(unsafe.Add(a, uint32(uV)))
	if 1073741823 < ad9 {
		goto io
	}
	aea = ad9 + -1
	*(*int32)(unsafe.Add(a, uint32(uV))) = aea
	if aea != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, uV)
	a = m.M
io:
	aeb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aeb
	uW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aec = *(*int32)(unsafe.Add(a, uint32(uW)))
	if 1073741823 < aec {
		goto ip
	}
	aed = aec + -1
	*(*int32)(unsafe.Add(a, uint32(uW))) = aed
	if aed != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, uW)
	a = m.M
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eQ = m.G1
	a49 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[529])))
	a5a = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[58])))
	a5b = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[1])))
	a5c = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[530])))
	uX = Fn3377(m, eQ+780712, a49, a5a, a5b, a5c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uX
	if uX != 0 {
		goto td
	}
	h = aeb
	i = 1694
	goto b
il:
	am2 = 0
	c = bv
	d = 1692
	e = am2
	f = am2
	g = uP
	goto a
td:
	a5d = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uX)
	a = m.M
	uY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5e = *(*int32)(unsafe.Add(a, uint32(uY)+4))
	a5f = m.G9
	a5g = m.G1
	aee = *(*int32)(unsafe.Add(a, uint32(a5g)+uint32(_consts[531])))
	aef = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5e != a5f {
		goto te
	}
	a5h = m.Env.PyDict_SetItem(m, uY, aee, aef)
	a = m.M
	aeg = a5h
tf:
	if 0 <= aeg {
		goto tg
	}
	uZ = 0
	c = uZ
	d = 1694
	e = uZ
	f = uZ
	g = 1
	goto a
te:
	a5i = m.Env.PyObject_SetItem(m, uY, aee, aef)
	a = m.M
	aeg = a5i
	goto tf
tg:
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aeh = *(*int32)(unsafe.Add(a, uint32(u0)))
	if 1073741823 < aeh {
		goto iq
	}
	aei = aeh + -1
	*(*int32)(unsafe.Add(a, uint32(u0))) = aei
	if aei != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, u0)
	a = m.M
iq:
	aej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aej
	eR = m.G1
	a5j = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[532])))
	a5k = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[58])))
	a5l = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[1])))
	a5m = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[533])))
	u1 = Fn3377(m, eR+780728, a5j, a5k, a5l, a5m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u1
	if u1 == 0 {
		h = aej
		i = 1709
		goto b
	}
	a5n = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u1)
	a = m.M
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5o = *(*int32)(unsafe.Add(a, uint32(u2)+4))
	a5p = m.G9
	a5q = m.G1
	aek = *(*int32)(unsafe.Add(a, uint32(a5q)+uint32(_consts[534])))
	ael = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5o != a5p {
		goto th
	}
	a5r = m.Env.PyDict_SetItem(m, u2, aek, ael)
	a = m.M
	aem = a5r
ti:
	if 0 <= aem {
		goto tj
	}
	u3 = 0
	c = u3
	d = 1709
	e = u3
	f = u3
	g = 1
	goto a
th:
	a5s = m.Env.PyObject_SetItem(m, u2, aek, ael)
	a = m.M
	aem = a5s
	goto ti
tj:
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aen = *(*int32)(unsafe.Add(a, uint32(u4)))
	if 1073741823 < aen {
		goto ir
	}
	aeo = aen + -1
	*(*int32)(unsafe.Add(a, uint32(u4))) = aeo
	if aeo != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, u4)
	a = m.M
ir:
	aep = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aep
	eS = m.G1
	a5t = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[535])))
	a5u = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[58])))
	a5v = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[1])))
	a5w = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[536])))
	u5 = Fn3377(m, eS+780744, a5t, a5u, a5v, a5w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u5
	if u5 == 0 {
		h = aep
		i = 1728
		goto b
	}
	a5x = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u5)
	a = m.M
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5y = *(*int32)(unsafe.Add(a, uint32(u6)+4))
	a5z = m.G9
	a5A = m.G1
	aeq = *(*int32)(unsafe.Add(a, uint32(a5A)+uint32(_consts[537])))
	aer = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5y != a5z {
		goto tk
	}
	a5B = m.Env.PyDict_SetItem(m, u6, aeq, aer)
	a = m.M
	aes = a5B
tl:
	eT = 1
	if 0 <= aes {
		goto tm
	}
	u7 = 0
	c = u7
	d = 1728
	e = u7
	f = u7
	g = eT
	goto a
tk:
	a5C = m.Env.PyObject_SetItem(m, u6, aeq, aer)
	a = m.M
	aes = a5C
	goto tl
tm:
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aet = *(*int32)(unsafe.Add(a, uint32(u8)))
	if 1073741823 < aet {
		goto is
	}
	aeu = aet + -1
	*(*int32)(unsafe.Add(a, uint32(u8))) = aeu
	if aeu != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, u8)
	a = m.M
is:
	aev = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aev
	a5D = m.G1
	a5E = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5F = *(*int32)(unsafe.Add(a, uint32(a5D)+uint32(_consts[537])))
	aew = m.Env.PyObject_GetItem(m, a5E, a5F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aew
	if aew != 0 {
		goto tn
	}
	a5G = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a5H = *(*int32)(unsafe.Add(a, uint32(a5G)+uint32(_consts[537])))
	aex = Fn3367(m, a5H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aex
	if aex == 0 {
		h = aev
		i = 1733
		goto b
	}
tn:
	a5I = m.G1
	a5J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5K = *(*int32)(unsafe.Add(a, uint32(a5I)+uint32(_consts[298])))
	aey = m.Env.PyObject_GetItem(m, a5J, a5K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aey
	if aey != 0 {
		goto to
	}
	a5L = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a5M = *(*int32)(unsafe.Add(a, uint32(a5L)+uint32(_consts[298])))
	aez = Fn3367(m, a5M)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aez
	if aez == 0 {
		u9 = 0
		c = u9
		d = 1733
		e = u9
		f = u9
		g = eT
		goto a
	}
to:
	va = 1733
	a5N = m.G1
	a5O = *(*int32)(unsafe.Add(a, uint32(a5N)+uint32(_consts[94])))
	cn = Fn3367(m, a5O)
	a = m.M
	if cn == 0 {
		J = va
		K = eT
		goto j
	}
	aeA = 0
	aeB = Fn3380(m, cn, aeA, aeA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aeB
	if aeB == 0 {
		r = cn
		s = va
		t = eT
		goto e
	}
	aeC = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aeC {
		goto it
	}
	aeD = aeC + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = aeD
	if aeD != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
it:
	gO = 0
	a5P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a5Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a5R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a5S = m.Env.PyObject_SetItem(m, a5P, a5Q, a5R)
	a = m.M
	if a5S < gO {
		c = gO
		d = va
		e = gO
		f = gO
		g = eT
		goto a
	}
	vb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aeE = *(*int32)(unsafe.Add(a, uint32(vb)))
	if 1073741823 < aeE {
		goto iu
	}
	aeF = aeE + -1
	*(*int32)(unsafe.Add(a, uint32(vb))) = aeF
	if aeF != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, vb)
	a = m.M
iu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	vc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aeG = *(*int32)(unsafe.Add(a, uint32(vc)))
	if 1073741823 < aeG {
		goto iv
	}
	aeH = aeG + -1
	*(*int32)(unsafe.Add(a, uint32(vc))) = aeH
	if aeH != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, vc)
	a = m.M
iv:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	vd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aeI = *(*int32)(unsafe.Add(a, uint32(vd)))
	if 1073741823 < aeI {
		goto iw
	}
	aeJ = aeI + -1
	*(*int32)(unsafe.Add(a, uint32(vd))) = aeJ
	if aeJ != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, vd)
	a = m.M
iw:
	aeK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aeK
	eU = m.G1
	a5T = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[538])))
	a5U = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[58])))
	a5V = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[1])))
	a5W = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[539])))
	ve = Fn3377(m, eU+780760, a5T, a5U, a5V, a5W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ve
	if ve == 0 {
		h = aeK
		i = 1735
		goto b
	}
	a5X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ve)
	a = m.M
	vf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5Y = *(*int32)(unsafe.Add(a, uint32(vf)+4))
	a5Z = m.G9
	a50 = m.G1
	aeL = *(*int32)(unsafe.Add(a, uint32(a50)+uint32(_consts[540])))
	aeM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5Y != a5Z {
		goto tp
	}
	a51 = m.Env.PyDict_SetItem(m, vf, aeL, aeM)
	a = m.M
	aeN = a51
tq:
	gP = 1
	if 0 <= aeN {
		goto tr
	}
	vg = 0
	c = vg
	d = 1735
	e = vg
	f = vg
	g = gP
	goto a
tp:
	a52 = m.Env.PyObject_SetItem(m, vf, aeL, aeM)
	a = m.M
	aeN = a52
	goto tq
tr:
	vh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aeO = *(*int32)(unsafe.Add(a, uint32(vh)))
	if 1073741823 < aeO {
		goto ix
	}
	aeP = aeO + -1
	*(*int32)(unsafe.Add(a, uint32(vh))) = aeP
	if aeP != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, vh)
	a = m.M
ix:
	aeQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aeQ
	a53 = m.G1
	a54 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a55 = *(*int32)(unsafe.Add(a, uint32(a53)+uint32(_consts[540])))
	aeR = m.Env.PyObject_GetItem(m, a54, a55)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aeR
	if aeR != 0 {
		goto ts
	}
	a56 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a57 = *(*int32)(unsafe.Add(a, uint32(a56)+uint32(_consts[540])))
	aeS = Fn3367(m, a57)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aeS
	if aeS == 0 {
		h = aeQ
		i = 1740
		goto b
	}
ts:
	a58 = m.G1
	a59 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a6a = *(*int32)(unsafe.Add(a, uint32(a58)+uint32(_consts[298])))
	aeT = m.Env.PyObject_GetItem(m, a59, a6a)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aeT
	if aeT != 0 {
		goto tt
	}
	a6b = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a6c = *(*int32)(unsafe.Add(a, uint32(a6b)+uint32(_consts[298])))
	aeU = Fn3367(m, a6c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aeU
	if aeU == 0 {
		goto iy
	}
tt:
	a6d = m.G1
	a6e = *(*int32)(unsafe.Add(a, uint32(a6d)+uint32(_consts[70])))
	vi = Fn3367(m, a6e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vi
	if vi == 0 {
		goto iy
	}
	aeV = 0
	co = Fn3380(m, vi, aeV, aeV)
	a = m.M
	if co != 0 {
		goto tu
	}
	vj = 0
	c = vj
	d = 1740
	e = vj
	f = vj
	g = gP
	goto a
iy:
	yT = 0
	c = yT
	d = 1740
	e = yT
	f = yT
	g = gP
	goto a
tu:
	vk = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aeW = *(*int32)(unsafe.Add(a, uint32(vk)))
	if 1073741823 < aeW {
		goto iz
	}
	aeX = aeW + -1
	*(*int32)(unsafe.Add(a, uint32(vk))) = aeX
	if aeX != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, vk)
	a = m.M
iz:
	aeY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aeY
	a6f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a6g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6h = m.Env.PyObject_SetItem(m, a6f, co, a6g)
	a = m.M
	if !(aeY <= a6h) {
		aeZ = 0
		c = co
		d = 1740
		e = aeZ
		f = aeZ
		g = gP
		goto a
	}
	vl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae0 = *(*int32)(unsafe.Add(a, uint32(vl)))
	if 1073741823 < ae0 {
		goto iA
	}
	ae1 = ae0 + -1
	*(*int32)(unsafe.Add(a, uint32(vl))) = ae1
	if ae1 != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, vl)
	a = m.M
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ae2 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ae2 {
		goto iB
	}
	ae3 = ae2 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ae3
	if ae3 != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
iB:
	vm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ae4 = *(*int32)(unsafe.Add(a, uint32(vm)))
	if 1073741823 < ae4 {
		goto iC
	}
	ae5 = ae4 + -1
	*(*int32)(unsafe.Add(a, uint32(vm))) = ae5
	if ae5 != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, vm)
	a = m.M
iC:
	ae6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae6
	eV = m.G1
	a6i = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[541])))
	a6j = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[58])))
	a6k = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[1])))
	a6l = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[542])))
	vn = Fn3377(m, eV+780776, a6i, a6j, a6k, a6l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vn
	if vn == 0 {
		h = ae6
		i = 1742
		goto b
	}
	a6m = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vn)
	a = m.M
	vo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a6n = *(*int32)(unsafe.Add(a, uint32(vo)+4))
	a6o = m.G9
	a6p = m.G1
	ae7 = *(*int32)(unsafe.Add(a, uint32(a6p)+uint32(_consts[543])))
	ae8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6n != a6o {
		goto tv
	}
	a6q = m.Env.PyDict_SetItem(m, vo, ae7, ae8)
	a = m.M
	ae9 = a6q
tw:
	vp = 1
	if 0 <= ae9 {
		goto tx
	}
	vq = 0
	c = vq
	d = 1742
	e = vq
	f = vq
	g = vp
	goto a
tv:
	a6r = m.Env.PyObject_SetItem(m, vo, ae7, ae8)
	a = m.M
	ae9 = a6r
	goto tw
tx:
	vr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	afa = *(*int32)(unsafe.Add(a, uint32(vr)))
	if 1073741823 < afa {
		goto iD
	}
	afb = afa + -1
	*(*int32)(unsafe.Add(a, uint32(vr))) = afb
	if afb != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, vr)
	a = m.M
iD:
	afc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afc
	a6s = m.G1
	a6t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a6u = *(*int32)(unsafe.Add(a, uint32(a6s)+uint32(_consts[543])))
	afd = m.Env.PyObject_GetItem(m, a6t, a6u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afd
	if afd != 0 {
		goto ty
	}
	a6v = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a6w = *(*int32)(unsafe.Add(a, uint32(a6v)+uint32(_consts[543])))
	afe = Fn3367(m, a6w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afe
	if afe == 0 {
		h = afc
		i = 1744
		goto b
	}
ty:
	a6x = m.G1
	a6y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a6z = *(*int32)(unsafe.Add(a, uint32(a6x)+uint32(_consts[298])))
	aff = m.Env.PyObject_GetItem(m, a6y, a6z)
	a = m.M
	if aff != 0 {
		bw = aff
		goto iE
	}
	a6A = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a6B = *(*int32)(unsafe.Add(a, uint32(a6A)+uint32(_consts[298])))
	afg = Fn3367(m, a6B)
	a = m.M
	if afg != 0 {
		bw = afg
		goto iE
	}
	am0 = 0
tz:
	am1 = 0
	c = am0
	d = 1744
	e = am1
	f = am1
	g = vp
	goto a
iE:
	a6C = m.G1
	a6D = *(*int32)(unsafe.Add(a, uint32(a6C)+uint32(_consts[72])))
	vs = Fn3367(m, a6D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vs
	if vs == 0 {
		am0 = bw
		goto tz
	}
	vt = 0
	afh = Fn3380(m, vs, vt, vt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = afh
	if afh == vt {
		goto iF
	}
	vu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afi = *(*int32)(unsafe.Add(a, uint32(vu)))
	if 1073741823 < afi {
		goto iG
	}
	afj = afi + -1
	*(*int32)(unsafe.Add(a, uint32(vu))) = afj
	if afj != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, vu)
	a = m.M
iG:
	afk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = afk
	a6E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a6F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6G = m.Env.PyObject_SetItem(m, bw, a6E, a6F)
	a = m.M
	if a6G < afk {
		goto iF
	}
	afl = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < afl {
		goto iH
	}
	afm = afl + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = afm
	if afm != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
iH:
	vv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	afn = *(*int32)(unsafe.Add(a, uint32(vv)))
	if 1073741823 < afn {
		goto iI
	}
	afo = afn + -1
	*(*int32)(unsafe.Add(a, uint32(vv))) = afo
	if afo != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, vv)
	a = m.M
iI:
	afp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = afp
	vw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	afq = *(*int32)(unsafe.Add(a, uint32(vw)))
	if 1073741823 < afq {
		goto iJ
	}
	afr = afq + -1
	*(*int32)(unsafe.Add(a, uint32(vw))) = afr
	if afr != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, vw)
	a = m.M
iJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eW = m.G1
	a6H = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[544])))
	a6I = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[58])))
	a6J = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[1])))
	a6K = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[545])))
	vx = Fn3377(m, eW+780792, a6H, a6I, a6J, a6K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vx
	if vx != 0 {
		goto tA
	}
	h = afp
	i = 1746
	goto b
iF:
	amZ = 0
	c = bw
	d = 1744
	e = amZ
	f = amZ
	g = vp
	goto a
tA:
	a6L = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vx)
	a = m.M
	vy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a6M = *(*int32)(unsafe.Add(a, uint32(vy)+4))
	a6N = m.G9
	a6O = m.G1
	afs = *(*int32)(unsafe.Add(a, uint32(a6O)+uint32(_consts[546])))
	aft = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6M != a6N {
		goto tB
	}
	a6P = m.Env.PyDict_SetItem(m, vy, afs, aft)
	a = m.M
	afu = a6P
tC:
	eX = 1
	if 0 <= afu {
		goto tD
	}
	vz = 0
	c = vz
	d = 1746
	e = vz
	f = vz
	g = eX
	goto a
tB:
	a6Q = m.Env.PyObject_SetItem(m, vy, afs, aft)
	a = m.M
	afu = a6Q
	goto tC
tD:
	vA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	afv = *(*int32)(unsafe.Add(a, uint32(vA)))
	if 1073741823 < afv {
		goto iK
	}
	afw = afv + -1
	*(*int32)(unsafe.Add(a, uint32(vA))) = afw
	if afw != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, vA)
	a = m.M
iK:
	afx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afx
	a6R = m.G1
	a6S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a6T = *(*int32)(unsafe.Add(a, uint32(a6R)+uint32(_consts[546])))
	afy = m.Env.PyObject_GetItem(m, a6S, a6T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afy
	if afy != 0 {
		goto tE
	}
	a6U = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a6V = *(*int32)(unsafe.Add(a, uint32(a6U)+uint32(_consts[546])))
	afz = Fn3367(m, a6V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afz
	if afz == 0 {
		h = afx
		i = 1748
		goto b
	}
tE:
	a6W = m.G1
	a6X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a6Y = *(*int32)(unsafe.Add(a, uint32(a6W)+uint32(_consts[298])))
	afA = m.Env.PyObject_GetItem(m, a6X, a6Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = afA
	if afA != 0 {
		goto tF
	}
	a6Z = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a60 = *(*int32)(unsafe.Add(a, uint32(a6Z)+uint32(_consts[298])))
	afB = Fn3367(m, a60)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = afB
	if afB == 0 {
		vB = 0
		c = vB
		d = 1748
		e = vB
		f = vB
		g = eX
		goto a
	}
tF:
	vC = 1748
	a61 = m.G1
	a62 = *(*int32)(unsafe.Add(a, uint32(a61)+uint32(_consts[74])))
	cp = Fn3367(m, a62)
	a = m.M
	if cp == 0 {
		J = vC
		K = eX
		goto j
	}
	afC = 0
	afD = Fn3380(m, cp, afC, afC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = afD
	if afD == 0 {
		r = cp
		s = vC
		t = eX
		goto e
	}
	afE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < afE {
		goto iL
	}
	afF = afE + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = afF
	if afF != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
iL:
	gQ = 0
	a63 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a64 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a65 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a66 = m.Env.PyObject_SetItem(m, a63, a64, a65)
	a = m.M
	if a66 < gQ {
		c = gQ
		d = vC
		e = gQ
		f = gQ
		g = eX
		goto a
	}
	vD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	afG = *(*int32)(unsafe.Add(a, uint32(vD)))
	if 1073741823 < afG {
		goto iM
	}
	afH = afG + -1
	*(*int32)(unsafe.Add(a, uint32(vD))) = afH
	if afH != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, vD)
	a = m.M
iM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	vE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afI = *(*int32)(unsafe.Add(a, uint32(vE)))
	if 1073741823 < afI {
		goto iN
	}
	afJ = afI + -1
	*(*int32)(unsafe.Add(a, uint32(vE))) = afJ
	if afJ != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, vE)
	a = m.M
iN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	vF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	afK = *(*int32)(unsafe.Add(a, uint32(vF)))
	if 1073741823 < afK {
		goto iO
	}
	afL = afK + -1
	*(*int32)(unsafe.Add(a, uint32(vF))) = afL
	if afL != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, vF)
	a = m.M
iO:
	afM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afM
	eY = m.G1
	a67 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[547])))
	a68 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[58])))
	a69 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[1])))
	a7a = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[548])))
	vG = Fn3377(m, eY+780808, a67, a68, a69, a7a)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vG
	if vG == 0 {
		h = afM
		i = 1750
		goto b
	}
	a7b = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vG)
	a = m.M
	vH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7c = *(*int32)(unsafe.Add(a, uint32(vH)+4))
	a7d = m.G9
	a7e = m.G1
	afN = *(*int32)(unsafe.Add(a, uint32(a7e)+uint32(_consts[549])))
	afO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a7c != a7d {
		goto tG
	}
	a7f = m.Env.PyDict_SetItem(m, vH, afN, afO)
	a = m.M
	afP = a7f
tH:
	gR = 1
	if 0 <= afP {
		goto tI
	}
	vI = 0
	c = vI
	d = 1750
	e = vI
	f = vI
	g = gR
	goto a
tG:
	a7g = m.Env.PyObject_SetItem(m, vH, afN, afO)
	a = m.M
	afP = a7g
	goto tH
tI:
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	afQ = *(*int32)(unsafe.Add(a, uint32(vJ)))
	if 1073741823 < afQ {
		goto iP
	}
	afR = afQ + -1
	*(*int32)(unsafe.Add(a, uint32(vJ))) = afR
	if afR != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, vJ)
	a = m.M
iP:
	afS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afS
	a7h = m.G1
	a7i = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7j = *(*int32)(unsafe.Add(a, uint32(a7h)+uint32(_consts[549])))
	afT = m.Env.PyObject_GetItem(m, a7i, a7j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afT
	if afT != 0 {
		goto tJ
	}
	a7k = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a7l = *(*int32)(unsafe.Add(a, uint32(a7k)+uint32(_consts[549])))
	afU = Fn3367(m, a7l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afU
	if afU == 0 {
		h = afS
		i = 1757
		goto b
	}
tJ:
	a7m = m.G1
	a7n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7o = *(*int32)(unsafe.Add(a, uint32(a7m)+uint32(_consts[298])))
	afV = m.Env.PyObject_GetItem(m, a7n, a7o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = afV
	if afV != 0 {
		goto tK
	}
	a7p = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a7q = *(*int32)(unsafe.Add(a, uint32(a7p)+uint32(_consts[298])))
	afW = Fn3367(m, a7q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = afW
	if afW == 0 {
		goto iQ
	}
tK:
	a7r = m.G1
	a7s = *(*int32)(unsafe.Add(a, uint32(a7r)+uint32(_consts[118])))
	vK = Fn3367(m, a7s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vK
	if vK == 0 {
		goto iQ
	}
	afX = 0
	cq = Fn3380(m, vK, afX, afX)
	a = m.M
	if cq != 0 {
		goto tL
	}
	vL = 0
	c = vL
	d = 1757
	e = vL
	f = vL
	g = gR
	goto a
iQ:
	yS = 0
	c = yS
	d = 1757
	e = yS
	f = yS
	g = gR
	goto a
tL:
	vM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	afY = *(*int32)(unsafe.Add(a, uint32(vM)))
	if 1073741823 < afY {
		goto iR
	}
	afZ = afY + -1
	*(*int32)(unsafe.Add(a, uint32(vM))) = afZ
	if afZ != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, vM)
	a = m.M
iR:
	af0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af0
	a7t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a7v = m.Env.PyObject_SetItem(m, a7t, cq, a7u)
	a = m.M
	if !(af0 <= a7v) {
		af1 = 0
		c = cq
		d = 1757
		e = af1
		f = af1
		g = gR
		goto a
	}
	vN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	af2 = *(*int32)(unsafe.Add(a, uint32(vN)))
	if 1073741823 < af2 {
		goto iS
	}
	af3 = af2 + -1
	*(*int32)(unsafe.Add(a, uint32(vN))) = af3
	if af3 != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, vN)
	a = m.M
iS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	af4 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < af4 {
		goto iT
	}
	af5 = af4 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = af5
	if af5 != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
iT:
	vO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	af6 = *(*int32)(unsafe.Add(a, uint32(vO)))
	if 1073741823 < af6 {
		goto iU
	}
	af7 = af6 + -1
	*(*int32)(unsafe.Add(a, uint32(vO))) = af7
	if af7 != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, vO)
	a = m.M
iU:
	af8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af8
	eZ = m.G1
	a7w = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[550])))
	a7x = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[58])))
	a7y = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[1])))
	a7z = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[551])))
	vP = Fn3377(m, eZ+780824, a7w, a7x, a7y, a7z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vP
	if vP == 0 {
		h = af8
		i = 1759
		goto b
	}
	a7A = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vP)
	a = m.M
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7B = *(*int32)(unsafe.Add(a, uint32(vQ)+4))
	a7C = m.G9
	a7D = m.G1
	af9 = *(*int32)(unsafe.Add(a, uint32(a7D)+uint32(_consts[552])))
	aga = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a7B != a7C {
		goto tM
	}
	a7E = m.Env.PyDict_SetItem(m, vQ, af9, aga)
	a = m.M
	agb = a7E
tN:
	vR = 1
	if 0 <= agb {
		goto tO
	}
	vS = 0
	c = vS
	d = 1759
	e = vS
	f = vS
	g = vR
	goto a
tM:
	a7F = m.Env.PyObject_SetItem(m, vQ, af9, aga)
	a = m.M
	agb = a7F
	goto tN
tO:
	vT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	agc = *(*int32)(unsafe.Add(a, uint32(vT)))
	if 1073741823 < agc {
		goto iV
	}
	agd = agc + -1
	*(*int32)(unsafe.Add(a, uint32(vT))) = agd
	if agd != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, vT)
	a = m.M
iV:
	age = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = age
	a7G = m.G1
	a7H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7I = *(*int32)(unsafe.Add(a, uint32(a7G)+uint32(_consts[552])))
	agf = m.Env.PyObject_GetItem(m, a7H, a7I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agf
	if agf != 0 {
		goto tP
	}
	a7J = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a7K = *(*int32)(unsafe.Add(a, uint32(a7J)+uint32(_consts[552])))
	agg = Fn3367(m, a7K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agg
	if agg == 0 {
		h = age
		i = 1766
		goto b
	}
tP:
	a7L = m.G1
	a7M = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7N = *(*int32)(unsafe.Add(a, uint32(a7L)+uint32(_consts[298])))
	agh = m.Env.PyObject_GetItem(m, a7M, a7N)
	a = m.M
	if agh != 0 {
		bx = agh
		goto iW
	}
	a7O = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a7P = *(*int32)(unsafe.Add(a, uint32(a7O)+uint32(_consts[298])))
	agi = Fn3367(m, a7P)
	a = m.M
	if agi != 0 {
		bx = agi
		goto iW
	}
	amX = 0
tQ:
	amY = 0
	c = amX
	d = 1766
	e = amY
	f = amY
	g = vR
	goto a
iW:
	a7Q = m.G1
	a7R = *(*int32)(unsafe.Add(a, uint32(a7Q)+uint32(_consts[120])))
	vU = Fn3367(m, a7R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vU
	if vU == 0 {
		amX = bx
		goto tQ
	}
	vV = 0
	agj = Fn3380(m, vU, vV, vV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = agj
	if agj == vV {
		goto iX
	}
	vW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agk = *(*int32)(unsafe.Add(a, uint32(vW)))
	if 1073741823 < agk {
		goto iY
	}
	agl = agk + -1
	*(*int32)(unsafe.Add(a, uint32(vW))) = agl
	if agl != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, vW)
	a = m.M
iY:
	agm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = agm
	a7S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a7T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a7U = m.Env.PyObject_SetItem(m, bx, a7S, a7T)
	a = m.M
	if a7U < agm {
		goto iX
	}
	agn = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < agn {
		goto iZ
	}
	ago = agn + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = ago
	if ago != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
iZ:
	vX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	agp = *(*int32)(unsafe.Add(a, uint32(vX)))
	if 1073741823 < agp {
		goto i0
	}
	agq = agp + -1
	*(*int32)(unsafe.Add(a, uint32(vX))) = agq
	if agq != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, vX)
	a = m.M
i0:
	agr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = agr
	vY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ags = *(*int32)(unsafe.Add(a, uint32(vY)))
	if 1073741823 < ags {
		goto i1
	}
	agt = ags + -1
	*(*int32)(unsafe.Add(a, uint32(vY))) = agt
	if agt != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, vY)
	a = m.M
i1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	e0 = m.G1
	a7V = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[553])))
	a7W = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[58])))
	a7X = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[1])))
	a7Y = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[554])))
	vZ = Fn3377(m, e0+780840, a7V, a7W, a7X, a7Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vZ
	if vZ != 0 {
		goto tR
	}
	h = agr
	i = 1768
	goto b
iX:
	amW = 0
	c = bx
	d = 1766
	e = amW
	f = amW
	g = vR
	goto a
tR:
	a7Z = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vZ)
	a = m.M
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a70 = *(*int32)(unsafe.Add(a, uint32(v0)+4))
	a71 = m.G9
	a72 = m.G1
	agu = *(*int32)(unsafe.Add(a, uint32(a72)+uint32(_consts[555])))
	agv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a70 != a71 {
		goto tS
	}
	a73 = m.Env.PyDict_SetItem(m, v0, agu, agv)
	a = m.M
	agw = a73
tT:
	e1 = 1
	if 0 <= agw {
		goto tU
	}
	v1 = 0
	c = v1
	d = 1768
	e = v1
	f = v1
	g = e1
	goto a
tS:
	a74 = m.Env.PyObject_SetItem(m, v0, agu, agv)
	a = m.M
	agw = a74
	goto tT
tU:
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	agx = *(*int32)(unsafe.Add(a, uint32(v2)))
	if 1073741823 < agx {
		goto i2
	}
	agy = agx + -1
	*(*int32)(unsafe.Add(a, uint32(v2))) = agy
	if agy != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, v2)
	a = m.M
i2:
	agz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agz
	a75 = m.G1
	a76 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a77 = *(*int32)(unsafe.Add(a, uint32(a75)+uint32(_consts[555])))
	agA = m.Env.PyObject_GetItem(m, a76, a77)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agA
	if agA != 0 {
		goto tV
	}
	a78 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a79 = *(*int32)(unsafe.Add(a, uint32(a78)+uint32(_consts[555])))
	agB = Fn3367(m, a79)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agB
	if agB == 0 {
		h = agz
		i = 1775
		goto b
	}
tV:
	a8a = m.G1
	a8b = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8c = *(*int32)(unsafe.Add(a, uint32(a8a)+uint32(_consts[298])))
	agC = m.Env.PyObject_GetItem(m, a8b, a8c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = agC
	if agC != 0 {
		goto tW
	}
	a8d = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a8e = *(*int32)(unsafe.Add(a, uint32(a8d)+uint32(_consts[298])))
	agD = Fn3367(m, a8e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = agD
	if agD == 0 {
		v3 = 0
		c = v3
		d = 1775
		e = v3
		f = v3
		g = e1
		goto a
	}
tW:
	v4 = 1775
	a8f = m.G1
	a8g = *(*int32)(unsafe.Add(a, uint32(a8f)+uint32(_consts[124])))
	cr = Fn3367(m, a8g)
	a = m.M
	if cr == 0 {
		J = v4
		K = e1
		goto j
	}
	agE = 0
	agF = Fn3380(m, cr, agE, agE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = agF
	if agF == 0 {
		r = cr
		s = v4
		t = e1
		goto e
	}
	agG = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < agG {
		goto i3
	}
	agH = agG + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = agH
	if agH != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
i3:
	gS = 0
	a8h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a8i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a8k = m.Env.PyObject_SetItem(m, a8h, a8i, a8j)
	a = m.M
	if a8k < gS {
		c = gS
		d = v4
		e = gS
		f = gS
		g = e1
		goto a
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	agI = *(*int32)(unsafe.Add(a, uint32(v5)))
	if 1073741823 < agI {
		goto i4
	}
	agJ = agI + -1
	*(*int32)(unsafe.Add(a, uint32(v5))) = agJ
	if agJ != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, v5)
	a = m.M
i4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	v6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agK = *(*int32)(unsafe.Add(a, uint32(v6)))
	if 1073741823 < agK {
		goto i5
	}
	agL = agK + -1
	*(*int32)(unsafe.Add(a, uint32(v6))) = agL
	if agL != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, v6)
	a = m.M
i5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	agM = *(*int32)(unsafe.Add(a, uint32(v7)))
	if 1073741823 < agM {
		goto i6
	}
	agN = agM + -1
	*(*int32)(unsafe.Add(a, uint32(v7))) = agN
	if agN != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, v7)
	a = m.M
i6:
	agO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agO
	e2 = m.G1
	a8l = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[556])))
	a8m = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[58])))
	a8n = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[1])))
	a8o = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[557])))
	v8 = Fn3377(m, e2+780856, a8l, a8m, a8n, a8o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v8
	if v8 == 0 {
		h = agO
		i = 1777
		goto b
	}
	a8p = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v8)
	a = m.M
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8q = *(*int32)(unsafe.Add(a, uint32(v9)+4))
	a8r = m.G9
	a8s = m.G1
	agP = *(*int32)(unsafe.Add(a, uint32(a8s)+uint32(_consts[558])))
	agQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8q != a8r {
		goto tX
	}
	a8t = m.Env.PyDict_SetItem(m, v9, agP, agQ)
	a = m.M
	agR = a8t
tY:
	gT = 1
	if 0 <= agR {
		goto tZ
	}
	wa = 0
	c = wa
	d = 1777
	e = wa
	f = wa
	g = gT
	goto a
tX:
	a8u = m.Env.PyObject_SetItem(m, v9, agP, agQ)
	a = m.M
	agR = a8u
	goto tY
tZ:
	wb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	agS = *(*int32)(unsafe.Add(a, uint32(wb)))
	if 1073741823 < agS {
		goto i7
	}
	agT = agS + -1
	*(*int32)(unsafe.Add(a, uint32(wb))) = agT
	if agT != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, wb)
	a = m.M
i7:
	agU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agU
	a8v = m.G1
	a8w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8x = *(*int32)(unsafe.Add(a, uint32(a8v)+uint32(_consts[558])))
	agV = m.Env.PyObject_GetItem(m, a8w, a8x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agV
	if agV != 0 {
		goto t0
	}
	a8y = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a8z = *(*int32)(unsafe.Add(a, uint32(a8y)+uint32(_consts[558])))
	agW = Fn3367(m, a8z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agW
	if agW == 0 {
		h = agU
		i = 1782
		goto b
	}
t0:
	a8A = m.G1
	a8B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8C = *(*int32)(unsafe.Add(a, uint32(a8A)+uint32(_consts[298])))
	agX = m.Env.PyObject_GetItem(m, a8B, a8C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = agX
	if agX != 0 {
		goto t1
	}
	a8D = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a8E = *(*int32)(unsafe.Add(a, uint32(a8D)+uint32(_consts[298])))
	agY = Fn3367(m, a8E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = agY
	if agY == 0 {
		goto i8
	}
t1:
	a8F = m.G1
	a8G = *(*int32)(unsafe.Add(a, uint32(a8F)+uint32(_consts[132])))
	wc = Fn3367(m, a8G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wc
	if wc == 0 {
		goto i8
	}
	agZ = 0
	cs = Fn3380(m, wc, agZ, agZ)
	a = m.M
	if cs != 0 {
		goto t2
	}
	wd = 0
	c = wd
	d = 1782
	e = wd
	f = wd
	g = gT
	goto a
i8:
	yR = 0
	c = yR
	d = 1782
	e = yR
	f = yR
	g = gT
	goto a
t2:
	we = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ag0 = *(*int32)(unsafe.Add(a, uint32(we)))
	if 1073741823 < ag0 {
		goto i9
	}
	ag1 = ag0 + -1
	*(*int32)(unsafe.Add(a, uint32(we))) = ag1
	if ag1 != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, we)
	a = m.M
i9:
	ag2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag2
	a8H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a8J = m.Env.PyObject_SetItem(m, a8H, cs, a8I)
	a = m.M
	if !(ag2 <= a8J) {
		ag3 = 0
		c = cs
		d = 1782
		e = ag3
		f = ag3
		g = gT
		goto a
	}
	wf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ag4 = *(*int32)(unsafe.Add(a, uint32(wf)))
	if 1073741823 < ag4 {
		goto ja
	}
	ag5 = ag4 + -1
	*(*int32)(unsafe.Add(a, uint32(wf))) = ag5
	if ag5 != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, wf)
	a = m.M
ja:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ag6 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ag6 {
		goto jb
	}
	ag7 = ag6 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ag7
	if ag7 != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
jb:
	wg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag8 = *(*int32)(unsafe.Add(a, uint32(wg)))
	if 1073741823 < ag8 {
		goto jc
	}
	ag9 = ag8 + -1
	*(*int32)(unsafe.Add(a, uint32(wg))) = ag9
	if ag9 != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, wg)
	a = m.M
jc:
	aha = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aha
	e3 = m.G1
	a8K = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[559])))
	a8L = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[58])))
	a8M = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[1])))
	a8N = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[560])))
	wh = Fn3377(m, e3+780872, a8K, a8L, a8M, a8N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wh
	if wh == 0 {
		h = aha
		i = 1784
		goto b
	}
	a8O = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wh)
	a = m.M
	wi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8P = *(*int32)(unsafe.Add(a, uint32(wi)+4))
	a8Q = m.G9
	a8R = m.G1
	ahb = *(*int32)(unsafe.Add(a, uint32(a8R)+uint32(_consts[561])))
	ahc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8P != a8Q {
		goto t3
	}
	a8S = m.Env.PyDict_SetItem(m, wi, ahb, ahc)
	a = m.M
	ahd = a8S
t4:
	wj = 1
	if 0 <= ahd {
		goto t5
	}
	wk = 0
	c = wk
	d = 1784
	e = wk
	f = wk
	g = wj
	goto a
t3:
	a8T = m.Env.PyObject_SetItem(m, wi, ahb, ahc)
	a = m.M
	ahd = a8T
	goto t4
t5:
	wl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ahe = *(*int32)(unsafe.Add(a, uint32(wl)))
	if 1073741823 < ahe {
		goto jd
	}
	ahf = ahe + -1
	*(*int32)(unsafe.Add(a, uint32(wl))) = ahf
	if ahf != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, wl)
	a = m.M
jd:
	ahg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahg
	a8U = m.G1
	a8V = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8W = *(*int32)(unsafe.Add(a, uint32(a8U)+uint32(_consts[561])))
	ahh = m.Env.PyObject_GetItem(m, a8V, a8W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahh
	if ahh != 0 {
		goto t6
	}
	a8X = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a8Y = *(*int32)(unsafe.Add(a, uint32(a8X)+uint32(_consts[561])))
	ahi = Fn3367(m, a8Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahi
	if ahi == 0 {
		h = ahg
		i = 1789
		goto b
	}
t6:
	a8Z = m.G1
	a80 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a81 = *(*int32)(unsafe.Add(a, uint32(a8Z)+uint32(_consts[298])))
	ahj = m.Env.PyObject_GetItem(m, a80, a81)
	a = m.M
	if ahj != 0 {
		by = ahj
		goto je
	}
	a82 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a83 = *(*int32)(unsafe.Add(a, uint32(a82)+uint32(_consts[298])))
	ahk = Fn3367(m, a83)
	a = m.M
	if ahk != 0 {
		by = ahk
		goto je
	}
	amU = 0
t7:
	amV = 0
	c = amU
	d = 1789
	e = amV
	f = amV
	g = wj
	goto a
je:
	a84 = m.G1
	a85 = *(*int32)(unsafe.Add(a, uint32(a84)+uint32(_consts[134])))
	wm = Fn3367(m, a85)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wm
	if wm == 0 {
		amU = by
		goto t7
	}
	wn = 0
	ahl = Fn3380(m, wm, wn, wn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ahl
	if ahl == wn {
		goto jf
	}
	wo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahm = *(*int32)(unsafe.Add(a, uint32(wo)))
	if 1073741823 < ahm {
		goto jg
	}
	ahn = ahm + -1
	*(*int32)(unsafe.Add(a, uint32(wo))) = ahn
	if ahn != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, wo)
	a = m.M
jg:
	aho = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aho
	a86 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a87 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a88 = m.Env.PyObject_SetItem(m, by, a86, a87)
	a = m.M
	if a88 < aho {
		goto jf
	}
	ahp = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ahp {
		goto jh
	}
	ahq = ahp + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ahq
	if ahq != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
jh:
	wp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ahr = *(*int32)(unsafe.Add(a, uint32(wp)))
	if 1073741823 < ahr {
		goto ji
	}
	ahs = ahr + -1
	*(*int32)(unsafe.Add(a, uint32(wp))) = ahs
	if ahs != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, wp)
	a = m.M
ji:
	aht = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aht
	wq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ahu = *(*int32)(unsafe.Add(a, uint32(wq)))
	if 1073741823 < ahu {
		goto jj
	}
	ahv = ahu + -1
	*(*int32)(unsafe.Add(a, uint32(wq))) = ahv
	if ahv != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, wq)
	a = m.M
jj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	e4 = m.G1
	a89 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[562])))
	a9a = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[58])))
	a9b = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[1])))
	a9c = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[563])))
	wr = Fn3377(m, e4+780888, a89, a9a, a9b, a9c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wr
	if wr != 0 {
		goto t8
	}
	h = aht
	i = 1791
	goto b
jf:
	amT = 0
	c = by
	d = 1789
	e = amT
	f = amT
	g = wj
	goto a
t8:
	a9d = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wr)
	a = m.M
	ws = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9e = *(*int32)(unsafe.Add(a, uint32(ws)+4))
	a9f = m.G9
	a9g = m.G1
	ahw = *(*int32)(unsafe.Add(a, uint32(a9g)+uint32(_consts[564])))
	ahx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9e != a9f {
		goto t9
	}
	a9h = m.Env.PyDict_SetItem(m, ws, ahw, ahx)
	a = m.M
	ahy = a9h
ua:
	e5 = 1
	if 0 <= ahy {
		goto ub
	}
	wt = 0
	c = wt
	d = 1791
	e = wt
	f = wt
	g = e5
	goto a
t9:
	a9i = m.Env.PyObject_SetItem(m, ws, ahw, ahx)
	a = m.M
	ahy = a9i
	goto ua
ub:
	wu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ahz = *(*int32)(unsafe.Add(a, uint32(wu)))
	if 1073741823 < ahz {
		goto jk
	}
	ahA = ahz + -1
	*(*int32)(unsafe.Add(a, uint32(wu))) = ahA
	if ahA != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, wu)
	a = m.M
jk:
	ahB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahB
	a9j = m.G1
	a9k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9l = *(*int32)(unsafe.Add(a, uint32(a9j)+uint32(_consts[564])))
	ahC = m.Env.PyObject_GetItem(m, a9k, a9l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahC
	if ahC != 0 {
		goto uc
	}
	a9m = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a9n = *(*int32)(unsafe.Add(a, uint32(a9m)+uint32(_consts[564])))
	ahD = Fn3367(m, a9n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahD
	if ahD == 0 {
		h = ahB
		i = 1796
		goto b
	}
uc:
	a9o = m.G1
	a9p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9q = *(*int32)(unsafe.Add(a, uint32(a9o)+uint32(_consts[298])))
	ahE = m.Env.PyObject_GetItem(m, a9p, a9q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ahE
	if ahE != 0 {
		goto ud
	}
	a9r = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a9s = *(*int32)(unsafe.Add(a, uint32(a9r)+uint32(_consts[298])))
	ahF = Fn3367(m, a9s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ahF
	if ahF == 0 {
		wv = 0
		c = wv
		d = 1796
		e = wv
		f = wv
		g = e5
		goto a
	}
ud:
	ww = 1796
	a9t = m.G1
	a9u = *(*int32)(unsafe.Add(a, uint32(a9t)+uint32(_consts[136])))
	ct = Fn3367(m, a9u)
	a = m.M
	if ct == 0 {
		J = ww
		K = e5
		goto j
	}
	ahG = 0
	ahH = Fn3380(m, ct, ahG, ahG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ahH
	if ahH == 0 {
		r = ct
		s = ww
		t = e5
		goto e
	}
	ahI = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ahI {
		goto jl
	}
	ahJ = ahI + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ahJ
	if ahJ != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
jl:
	gU = 0
	a9v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a9w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a9y = m.Env.PyObject_SetItem(m, a9v, a9w, a9x)
	a = m.M
	if a9y < gU {
		c = gU
		d = ww
		e = gU
		f = gU
		g = e5
		goto a
	}
	wx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ahK = *(*int32)(unsafe.Add(a, uint32(wx)))
	if 1073741823 < ahK {
		goto jm
	}
	ahL = ahK + -1
	*(*int32)(unsafe.Add(a, uint32(wx))) = ahL
	if ahL != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, wx)
	a = m.M
jm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	wy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahM = *(*int32)(unsafe.Add(a, uint32(wy)))
	if 1073741823 < ahM {
		goto jn
	}
	ahN = ahM + -1
	*(*int32)(unsafe.Add(a, uint32(wy))) = ahN
	if ahN != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, wy)
	a = m.M
jn:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	wz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ahO = *(*int32)(unsafe.Add(a, uint32(wz)))
	if 1073741823 < ahO {
		goto jo
	}
	ahP = ahO + -1
	*(*int32)(unsafe.Add(a, uint32(wz))) = ahP
	if ahP != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, wz)
	a = m.M
jo:
	ahQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahQ
	e6 = m.G1
	a9z = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[565])))
	a9A = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[58])))
	a9B = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[1])))
	a9C = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[566])))
	wA = Fn3377(m, e6+780904, a9z, a9A, a9B, a9C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wA
	if wA == 0 {
		h = ahQ
		i = 1798
		goto b
	}
	a9D = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wA)
	a = m.M
	wB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9E = *(*int32)(unsafe.Add(a, uint32(wB)+4))
	a9F = m.G9
	a9G = m.G1
	ahR = *(*int32)(unsafe.Add(a, uint32(a9G)+uint32(_consts[567])))
	ahS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9E != a9F {
		goto ue
	}
	a9H = m.Env.PyDict_SetItem(m, wB, ahR, ahS)
	a = m.M
	ahT = a9H
uf:
	gV = 1
	if 0 <= ahT {
		goto ug
	}
	wC = 0
	c = wC
	d = 1798
	e = wC
	f = wC
	g = gV
	goto a
ue:
	a9I = m.Env.PyObject_SetItem(m, wB, ahR, ahS)
	a = m.M
	ahT = a9I
	goto uf
ug:
	wD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ahU = *(*int32)(unsafe.Add(a, uint32(wD)))
	if 1073741823 < ahU {
		goto jp
	}
	ahV = ahU + -1
	*(*int32)(unsafe.Add(a, uint32(wD))) = ahV
	if ahV != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, wD)
	a = m.M
jp:
	ahW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahW
	a9J = m.G1
	a9K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9L = *(*int32)(unsafe.Add(a, uint32(a9J)+uint32(_consts[567])))
	ahX = m.Env.PyObject_GetItem(m, a9K, a9L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahX
	if ahX != 0 {
		goto uh
	}
	a9M = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a9N = *(*int32)(unsafe.Add(a, uint32(a9M)+uint32(_consts[567])))
	ahY = Fn3367(m, a9N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahY
	if ahY == 0 {
		h = ahW
		i = 1801
		goto b
	}
uh:
	a9O = m.G1
	a9P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9Q = *(*int32)(unsafe.Add(a, uint32(a9O)+uint32(_consts[298])))
	ahZ = m.Env.PyObject_GetItem(m, a9P, a9Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ahZ
	if ahZ != 0 {
		goto ui
	}
	a9R = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a9S = *(*int32)(unsafe.Add(a, uint32(a9R)+uint32(_consts[298])))
	ah0 = Fn3367(m, a9S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah0
	if ah0 == 0 {
		goto jq
	}
ui:
	a9T = m.G1
	a9U = *(*int32)(unsafe.Add(a, uint32(a9T)+uint32(_consts[197])))
	wE = Fn3367(m, a9U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wE
	if wE == 0 {
		goto jq
	}
	ah1 = 0
	cu = Fn3380(m, wE, ah1, ah1)
	a = m.M
	if cu != 0 {
		goto uj
	}
	wF = 0
	c = wF
	d = 1801
	e = wF
	f = wF
	g = gV
	goto a
jq:
	yQ = 0
	c = yQ
	d = 1801
	e = yQ
	f = yQ
	g = gV
	goto a
uj:
	wG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ah2 = *(*int32)(unsafe.Add(a, uint32(wG)))
	if 1073741823 < ah2 {
		goto jr
	}
	ah3 = ah2 + -1
	*(*int32)(unsafe.Add(a, uint32(wG))) = ah3
	if ah3 != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, wG)
	a = m.M
jr:
	ah4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah4
	a9V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a9X = m.Env.PyObject_SetItem(m, a9V, cu, a9W)
	a = m.M
	if !(ah4 <= a9X) {
		ah5 = 0
		c = cu
		d = 1801
		e = ah5
		f = ah5
		g = gV
		goto a
	}
	wH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ah6 = *(*int32)(unsafe.Add(a, uint32(wH)))
	if 1073741823 < ah6 {
		goto js
	}
	ah7 = ah6 + -1
	*(*int32)(unsafe.Add(a, uint32(wH))) = ah7
	if ah7 != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, wH)
	a = m.M
js:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ah8 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ah8 {
		goto jt
	}
	ah9 = ah8 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ah9
	if ah9 != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
jt:
	wI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aia = *(*int32)(unsafe.Add(a, uint32(wI)))
	if 1073741823 < aia {
		goto ju
	}
	aib = aia + -1
	*(*int32)(unsafe.Add(a, uint32(wI))) = aib
	if aib != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, wI)
	a = m.M
ju:
	aic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aic
	e7 = m.G1
	a9Y = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[568])))
	a9Z = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[58])))
	a90 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[1])))
	a91 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[569])))
	wJ = Fn3377(m, e7+780920, a9Y, a9Z, a90, a91)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wJ
	if wJ == 0 {
		h = aic
		i = 1803
		goto b
	}
	a92 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wJ)
	a = m.M
	wK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a93 = *(*int32)(unsafe.Add(a, uint32(wK)+4))
	a94 = m.G9
	a95 = m.G1
	aid = *(*int32)(unsafe.Add(a, uint32(a95)+uint32(_consts[570])))
	aie = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a93 != a94 {
		goto uk
	}
	a96 = m.Env.PyDict_SetItem(m, wK, aid, aie)
	a = m.M
	aif = a96
ul:
	wL = 1
	if 0 <= aif {
		goto um
	}
	wM = 0
	c = wM
	d = 1803
	e = wM
	f = wM
	g = wL
	goto a
uk:
	a97 = m.Env.PyObject_SetItem(m, wK, aid, aie)
	a = m.M
	aif = a97
	goto ul
um:
	wN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aig = *(*int32)(unsafe.Add(a, uint32(wN)))
	if 1073741823 < aig {
		goto jv
	}
	aih = aig + -1
	*(*int32)(unsafe.Add(a, uint32(wN))) = aih
	if aih != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, wN)
	a = m.M
jv:
	aii = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aii
	a98 = m.G1
	a99 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	baa = *(*int32)(unsafe.Add(a, uint32(a98)+uint32(_consts[570])))
	aij = m.Env.PyObject_GetItem(m, a99, baa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aij
	if aij != 0 {
		goto un
	}
	bab = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bac = *(*int32)(unsafe.Add(a, uint32(bab)+uint32(_consts[570])))
	aik = Fn3367(m, bac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aik
	if aik == 0 {
		h = aii
		i = 1808
		goto b
	}
un:
	bad = m.G1
	bae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	baf = *(*int32)(unsafe.Add(a, uint32(bad)+uint32(_consts[298])))
	ail = m.Env.PyObject_GetItem(m, bae, baf)
	a = m.M
	if ail != 0 {
		bz = ail
		goto jw
	}
	bag = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bah = *(*int32)(unsafe.Add(a, uint32(bag)+uint32(_consts[298])))
	aim = Fn3367(m, bah)
	a = m.M
	if aim != 0 {
		bz = aim
		goto jw
	}
	amR = 0
uo:
	amS = 0
	c = amR
	d = 1808
	e = amS
	f = amS
	g = wL
	goto a
jw:
	bai = m.G1
	baj = *(*int32)(unsafe.Add(a, uint32(bai)+uint32(_consts[106])))
	wO = Fn3367(m, baj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wO
	if wO == 0 {
		amR = bz
		goto uo
	}
	wP = 0
	ain = Fn3380(m, wO, wP, wP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ain
	if ain == wP {
		goto jx
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aio = *(*int32)(unsafe.Add(a, uint32(wQ)))
	if 1073741823 < aio {
		goto jy
	}
	aip = aio + -1
	*(*int32)(unsafe.Add(a, uint32(wQ))) = aip
	if aip != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, wQ)
	a = m.M
jy:
	aiq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aiq
	bak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bal = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bam = m.Env.PyObject_SetItem(m, bz, bak, bal)
	a = m.M
	if bam < aiq {
		goto jx
	}
	air = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < air {
		goto jz
	}
	ais = air + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = ais
	if ais != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
jz:
	wR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ait = *(*int32)(unsafe.Add(a, uint32(wR)))
	if 1073741823 < ait {
		goto jA
	}
	aiu = ait + -1
	*(*int32)(unsafe.Add(a, uint32(wR))) = aiu
	if aiu != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, wR)
	a = m.M
jA:
	aiv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aiv
	wS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aiw = *(*int32)(unsafe.Add(a, uint32(wS)))
	if 1073741823 < aiw {
		goto jB
	}
	aix = aiw + -1
	*(*int32)(unsafe.Add(a, uint32(wS))) = aix
	if aix != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, wS)
	a = m.M
jB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	e8 = m.G1
	ban = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[571])))
	bao = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[58])))
	bap = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[1])))
	baq = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[572])))
	wT = Fn3377(m, e8+780936, ban, bao, bap, baq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wT
	if wT != 0 {
		goto up
	}
	h = aiv
	i = 1810
	goto b
jx:
	amQ = 0
	c = bz
	d = 1808
	e = amQ
	f = amQ
	g = wL
	goto a
up:
	bar = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wT)
	a = m.M
	wU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bas = *(*int32)(unsafe.Add(a, uint32(wU)+4))
	bat = m.G9
	bau = m.G1
	aiy = *(*int32)(unsafe.Add(a, uint32(bau)+uint32(_consts[573])))
	aiz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bas != bat {
		goto uq
	}
	bav = m.Env.PyDict_SetItem(m, wU, aiy, aiz)
	a = m.M
	aiA = bav
ur:
	e9 = 1
	if 0 <= aiA {
		goto us
	}
	wV = 0
	c = wV
	d = 1810
	e = wV
	f = wV
	g = e9
	goto a
uq:
	baw = m.Env.PyObject_SetItem(m, wU, aiy, aiz)
	a = m.M
	aiA = baw
	goto ur
us:
	wW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aiB = *(*int32)(unsafe.Add(a, uint32(wW)))
	if 1073741823 < aiB {
		goto jC
	}
	aiC = aiB + -1
	*(*int32)(unsafe.Add(a, uint32(wW))) = aiC
	if aiC != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, wW)
	a = m.M
jC:
	aiD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aiD
	bax = m.G1
	bay = *(*int32)(unsafe.Add(a, uint32(b)+52))
	baz = *(*int32)(unsafe.Add(a, uint32(bax)+uint32(_consts[573])))
	aiE = m.Env.PyObject_GetItem(m, bay, baz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aiE
	if aiE != 0 {
		goto ut
	}
	baA = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	baB = *(*int32)(unsafe.Add(a, uint32(baA)+uint32(_consts[573])))
	aiF = Fn3367(m, baB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aiF
	if aiF == 0 {
		h = aiD
		i = 1826
		goto b
	}
ut:
	baC = m.G1
	baD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	baE = *(*int32)(unsafe.Add(a, uint32(baC)+uint32(_consts[298])))
	aiG = m.Env.PyObject_GetItem(m, baD, baE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aiG
	if aiG != 0 {
		goto uu
	}
	baF = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	baG = *(*int32)(unsafe.Add(a, uint32(baF)+uint32(_consts[298])))
	aiH = Fn3367(m, baG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aiH
	if aiH == 0 {
		wX = 0
		c = wX
		d = 1826
		e = wX
		f = wX
		g = e9
		goto a
	}
uu:
	wY = 1826
	baH = m.G1
	baI = *(*int32)(unsafe.Add(a, uint32(baH)+uint32(_consts[116])))
	cv = Fn3367(m, baI)
	a = m.M
	if cv == 0 {
		J = wY
		K = e9
		goto j
	}
	aiI = 0
	aiJ = Fn3380(m, cv, aiI, aiI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aiJ
	if aiJ == 0 {
		r = cv
		s = wY
		t = e9
		goto e
	}
	aiK = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aiK {
		goto jD
	}
	aiL = aiK + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = aiL
	if aiL != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
jD:
	gW = 0
	baJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	baK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	baL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	baM = m.Env.PyObject_SetItem(m, baJ, baK, baL)
	a = m.M
	if baM < gW {
		c = gW
		d = wY
		e = gW
		f = gW
		g = e9
		goto a
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aiM = *(*int32)(unsafe.Add(a, uint32(wZ)))
	if 1073741823 < aiM {
		goto jE
	}
	aiN = aiM + -1
	*(*int32)(unsafe.Add(a, uint32(wZ))) = aiN
	if aiN != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, wZ)
	a = m.M
jE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aiO = *(*int32)(unsafe.Add(a, uint32(w0)))
	if 1073741823 < aiO {
		goto jF
	}
	aiP = aiO + -1
	*(*int32)(unsafe.Add(a, uint32(w0))) = aiP
	if aiP != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, w0)
	a = m.M
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aiQ = *(*int32)(unsafe.Add(a, uint32(w1)))
	if 1073741823 < aiQ {
		goto jG
	}
	aiR = aiQ + -1
	*(*int32)(unsafe.Add(a, uint32(w1))) = aiR
	if aiR != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, w1)
	a = m.M
jG:
	aiS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aiS
	fa = m.G1
	baN = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[574])))
	baO = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[58])))
	baP = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[1])))
	baQ = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[575])))
	w2 = Fn3377(m, fa+780952, baN, baO, baP, baQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w2
	if w2 == 0 {
		h = aiS
		i = 1828
		goto b
	}
	baR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w2)
	a = m.M
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	baS = *(*int32)(unsafe.Add(a, uint32(w3)+4))
	baT = m.G9
	baU = m.G1
	aiT = *(*int32)(unsafe.Add(a, uint32(baU)+uint32(_consts[576])))
	aiU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if baS != baT {
		goto uv
	}
	baV = m.Env.PyDict_SetItem(m, w3, aiT, aiU)
	a = m.M
	aiV = baV
uw:
	gX = 1
	if 0 <= aiV {
		goto ux
	}
	w4 = 0
	c = w4
	d = 1828
	e = w4
	f = w4
	g = gX
	goto a
uv:
	baW = m.Env.PyObject_SetItem(m, w3, aiT, aiU)
	a = m.M
	aiV = baW
	goto uw
ux:
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aiW = *(*int32)(unsafe.Add(a, uint32(w5)))
	if 1073741823 < aiW {
		goto jH
	}
	aiX = aiW + -1
	*(*int32)(unsafe.Add(a, uint32(w5))) = aiX
	if aiX != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, w5)
	a = m.M
jH:
	aiY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aiY
	baX = m.G1
	baY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	baZ = *(*int32)(unsafe.Add(a, uint32(baX)+uint32(_consts[576])))
	aiZ = m.Env.PyObject_GetItem(m, baY, baZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aiZ
	if aiZ != 0 {
		goto uy
	}
	ba0 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	ba1 = *(*int32)(unsafe.Add(a, uint32(ba0)+uint32(_consts[576])))
	ai0 = Fn3367(m, ba1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai0
	if ai0 == 0 {
		h = aiY
		i = 1834
		goto b
	}
uy:
	ba2 = m.G1
	ba3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ba4 = *(*int32)(unsafe.Add(a, uint32(ba2)+uint32(_consts[298])))
	ai1 = m.Env.PyObject_GetItem(m, ba3, ba4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai1
	if ai1 != 0 {
		goto uz
	}
	ba5 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	ba6 = *(*int32)(unsafe.Add(a, uint32(ba5)+uint32(_consts[298])))
	ai2 = Fn3367(m, ba6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai2
	if ai2 == 0 {
		goto jI
	}
uz:
	ba7 = m.G1
	ba8 = *(*int32)(unsafe.Add(a, uint32(ba7)+uint32(_consts[138])))
	w6 = Fn3367(m, ba8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w6
	if w6 == 0 {
		goto jI
	}
	ai3 = 0
	cw = Fn3380(m, w6, ai3, ai3)
	a = m.M
	if cw != 0 {
		goto uA
	}
	w7 = 0
	c = w7
	d = 1834
	e = w7
	f = w7
	g = gX
	goto a
jI:
	yP = 0
	c = yP
	d = 1834
	e = yP
	f = yP
	g = gX
	goto a
uA:
	w8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ai4 = *(*int32)(unsafe.Add(a, uint32(w8)))
	if 1073741823 < ai4 {
		goto jJ
	}
	ai5 = ai4 + -1
	*(*int32)(unsafe.Add(a, uint32(w8))) = ai5
	if ai5 != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, w8)
	a = m.M
jJ:
	ai6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai6
	ba9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bba = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bbb = m.Env.PyObject_SetItem(m, ba9, cw, bba)
	a = m.M
	if !(ai6 <= bbb) {
		ai7 = 0
		c = cw
		d = 1834
		e = ai7
		f = ai7
		g = gX
		goto a
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai8 = *(*int32)(unsafe.Add(a, uint32(w9)))
	if 1073741823 < ai8 {
		goto jK
	}
	ai9 = ai8 + -1
	*(*int32)(unsafe.Add(a, uint32(w9))) = ai9
	if ai9 != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, w9)
	a = m.M
jK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aja = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aja {
		goto jL
	}
	ajb = aja + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = ajb
	if ajb != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
jL:
	xa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ajc = *(*int32)(unsafe.Add(a, uint32(xa)))
	if 1073741823 < ajc {
		goto jM
	}
	ajd = ajc + -1
	*(*int32)(unsafe.Add(a, uint32(xa))) = ajd
	if ajd != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, xa)
	a = m.M
jM:
	aje = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aje
	fb = m.G1
	bbc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[577])))
	bbd = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[58])))
	bbe = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[1])))
	bbf = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[578])))
	xb = Fn3377(m, fb+780968, bbc, bbd, bbe, bbf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = xb
	if xb == 0 {
		h = aje
		i = 1836
		goto b
	}
	bbg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xb)
	a = m.M
	xc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bbh = *(*int32)(unsafe.Add(a, uint32(xc)+4))
	bbi = m.G9
	bbj = m.G1
	ajf = *(*int32)(unsafe.Add(a, uint32(bbj)+uint32(_consts[579])))
	ajg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bbh != bbi {
		goto uB
	}
	bbk = m.Env.PyDict_SetItem(m, xc, ajf, ajg)
	a = m.M
	ajh = bbk
uC:
	xd = 1
	if 0 <= ajh {
		goto uD
	}
	xe = 0
	c = xe
	d = 1836
	e = xe
	f = xe
	g = xd
	goto a
uB:
	bbl = m.Env.PyObject_SetItem(m, xc, ajf, ajg)
	a = m.M
	ajh = bbl
	goto uC
uD:
	xf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aji = *(*int32)(unsafe.Add(a, uint32(xf)))
	if 1073741823 < aji {
		goto jN
	}
	ajj = aji + -1
	*(*int32)(unsafe.Add(a, uint32(xf))) = ajj
	if ajj != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, xf)
	a = m.M
jN:
	ajk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ajk
	bbm = m.G1
	bbn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bbo = *(*int32)(unsafe.Add(a, uint32(bbm)+uint32(_consts[579])))
	ajl = m.Env.PyObject_GetItem(m, bbn, bbo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ajl
	if ajl != 0 {
		goto uE
	}
	bbp = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bbq = *(*int32)(unsafe.Add(a, uint32(bbp)+uint32(_consts[579])))
	ajm = Fn3367(m, bbq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ajm
	if ajm == 0 {
		h = ajk
		i = 1841
		goto b
	}
uE:
	bbr = m.G1
	bbs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bbt = *(*int32)(unsafe.Add(a, uint32(bbr)+uint32(_consts[298])))
	ajn = m.Env.PyObject_GetItem(m, bbs, bbt)
	a = m.M
	if ajn != 0 {
		aM = ajn
		goto jO
	}
	bbu = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bbv = *(*int32)(unsafe.Add(a, uint32(bbu)+uint32(_consts[298])))
	ajo = Fn3367(m, bbv)
	a = m.M
	if ajo != 0 {
		aM = ajo
		goto jO
	}
	yO = 0
jP:
	amP = 0
	c = yO
	d = 1841
	e = amP
	f = amP
	g = xd
	goto a
jO:
	bbw = m.G1
	bbx = *(*int32)(unsafe.Add(a, uint32(bbw)+uint32(_consts[144])))
	xg = Fn3367(m, bbx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xg
	if xg == 0 {
		yO = aM
		goto jP
	}
	ajp = 0
	ajq = Fn3380(m, xg, ajp, ajp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ajq
	if ajq == 0 {
		ajr = 0
		c = aM
		d = 1841
		e = ajr
		f = ajr
		g = xd
		goto a
	}
	xh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajs = *(*int32)(unsafe.Add(a, uint32(xh)))
	if 1073741823 < ajs {
		goto jQ
	}
	ajt = ajs + -1
	*(*int32)(unsafe.Add(a, uint32(xh))) = ajt
	if ajt != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, xh)
	a = m.M
jQ:
	aju = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aju
	bby = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bbz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bbA = m.Env.PyObject_SetItem(m, aM, bby, bbz)
	a = m.M
	if !(aju <= bbA) {
		yO = aM
		goto jP
	}
	ajv = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ajv {
		goto jR
	}
	ajw = ajv + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ajw
	if ajw != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
jR:
	xi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ajx = *(*int32)(unsafe.Add(a, uint32(xi)))
	if 1073741823 < ajx {
		goto jS
	}
	ajy = ajx + -1
	*(*int32)(unsafe.Add(a, uint32(xi))) = ajy
	if ajy != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, xi)
	a = m.M
jS:
	ajz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ajz
	xj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ajA = *(*int32)(unsafe.Add(a, uint32(xj)))
	if 1073741823 < ajA {
		goto jT
	}
	ajB = ajA + -1
	*(*int32)(unsafe.Add(a, uint32(xj))) = ajB
	if ajB != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, xj)
	a = m.M
jT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fc = m.G1
	bbB = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[580])))
	bbC = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[58])))
	bbD = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[1])))
	bbE = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[581])))
	xk = Fn3377(m, fc+780984, bbB, bbC, bbD, bbE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = xk
	if xk == 0 {
		h = ajz
		i = 1843
		goto b
	}
	bbF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xk)
	a = m.M
	xl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bbG = *(*int32)(unsafe.Add(a, uint32(xl)+4))
	bbH = m.G9
	bbI = m.G1
	ajC = *(*int32)(unsafe.Add(a, uint32(bbI)+uint32(_consts[582])))
	ajD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bbG != bbH {
		goto uF
	}
	bbJ = m.Env.PyDict_SetItem(m, xl, ajC, ajD)
	a = m.M
	ajE = bbJ
uG:
	fd = 1
	if 0 <= ajE {
		goto uH
	}
	xm = 0
	c = xm
	d = 1843
	e = xm
	f = xm
	g = fd
	goto a
uF:
	bbK = m.Env.PyObject_SetItem(m, xl, ajC, ajD)
	a = m.M
	ajE = bbK
	goto uG
uH:
	xn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ajF = *(*int32)(unsafe.Add(a, uint32(xn)))
	if 1073741823 < ajF {
		goto jU
	}
	ajG = ajF + -1
	*(*int32)(unsafe.Add(a, uint32(xn))) = ajG
	if ajG != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, xn)
	a = m.M
jU:
	ajH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ajH
	bbL = m.G1
	bbM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bbN = *(*int32)(unsafe.Add(a, uint32(bbL)+uint32(_consts[582])))
	ajI = m.Env.PyObject_GetItem(m, bbM, bbN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ajI
	if ajI != 0 {
		goto uI
	}
	bbO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bbP = *(*int32)(unsafe.Add(a, uint32(bbO)+uint32(_consts[582])))
	ajJ = Fn3367(m, bbP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ajJ
	if ajJ == 0 {
		h = ajH
		i = 1852
		goto b
	}
uI:
	bbQ = m.G1
	bbR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bbS = *(*int32)(unsafe.Add(a, uint32(bbQ)+uint32(_consts[298])))
	ajK = m.Env.PyObject_GetItem(m, bbR, bbS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ajK
	if ajK != 0 {
		goto uJ
	}
	bbT = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bbU = *(*int32)(unsafe.Add(a, uint32(bbT)+uint32(_consts[298])))
	ajL = Fn3367(m, bbU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ajL
	if ajL == 0 {
		xo = 0
		c = xo
		d = 1852
		e = xo
		f = xo
		g = fd
		goto a
	}
uJ:
	xp = 1852
	bbV = m.G1
	bbW = *(*int32)(unsafe.Add(a, uint32(bbV)+uint32(_consts[189])))
	cx = Fn3367(m, bbW)
	a = m.M
	if cx == 0 {
		J = xp
		K = fd
		goto j
	}
	ajM = 0
	ajN = Fn3380(m, cx, ajM, ajM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ajN
	if ajN == 0 {
		hj = cx
		hk = xp
		hl = fd
		goto w
	}
	ajO = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ajO {
		goto jV
	}
	ajP = ajO + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ajP
	if ajP != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
jV:
	gY = 0
	bbX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bbY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bbZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bb0 = m.Env.PyObject_SetItem(m, bbX, bbY, bbZ)
	a = m.M
	if bb0 < gY {
		c = gY
		d = xp
		e = gY
		f = gY
		g = fd
		goto a
	}
	xq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ajQ = *(*int32)(unsafe.Add(a, uint32(xq)))
	if 1073741823 < ajQ {
		goto jW
	}
	ajR = ajQ + -1
	*(*int32)(unsafe.Add(a, uint32(xq))) = ajR
	if ajR != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, xq)
	a = m.M
jW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	xr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajS = *(*int32)(unsafe.Add(a, uint32(xr)))
	if 1073741823 < ajS {
		goto jX
	}
	ajT = ajS + -1
	*(*int32)(unsafe.Add(a, uint32(xr))) = ajT
	if ajT != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, xr)
	a = m.M
jX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	xs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ajU = *(*int32)(unsafe.Add(a, uint32(xs)))
	if 1073741823 < ajU {
		goto jY
	}
	ajV = ajU + -1
	*(*int32)(unsafe.Add(a, uint32(xs))) = ajV
	if ajV != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, xs)
	a = m.M
jY:
	ajW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ajW
	fe = m.G1
	bb1 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[583])))
	bb2 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[58])))
	bb3 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[1])))
	bb4 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[584])))
	xt = Fn3377(m, fe+781000, bb1, bb2, bb3, bb4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = xt
	if xt == 0 {
		h = ajW
		i = 1854
		goto b
	}
	bb5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xt)
	a = m.M
	xu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bb6 = *(*int32)(unsafe.Add(a, uint32(xu)+4))
	bb7 = m.G9
	bb8 = m.G1
	ajX = *(*int32)(unsafe.Add(a, uint32(bb8)+uint32(_consts[585])))
	ajY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb6 != bb7 {
		goto uK
	}
	bb9 = m.Env.PyDict_SetItem(m, xu, ajX, ajY)
	a = m.M
	ajZ = bb9
uL:
	xv = 1
	if 0 <= ajZ {
		goto uM
	}
	xw = 0
	c = xw
	d = 1854
	e = xw
	f = xw
	g = xv
	goto a
uK:
	bca = m.Env.PyObject_SetItem(m, xu, ajX, ajY)
	a = m.M
	ajZ = bca
	goto uL
uM:
	xx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aj0 = *(*int32)(unsafe.Add(a, uint32(xx)))
	if 1073741823 < aj0 {
		goto jZ
	}
	aj1 = aj0 + -1
	*(*int32)(unsafe.Add(a, uint32(xx))) = aj1
	if aj1 != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, xx)
	a = m.M
jZ:
	aj2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj2
	bcb = m.G1
	bcc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bcd = *(*int32)(unsafe.Add(a, uint32(bcb)+uint32(_consts[585])))
	aj3 = m.Env.PyObject_GetItem(m, bcc, bcd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj3
	if aj3 != 0 {
		goto uN
	}
	bce = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bcf = *(*int32)(unsafe.Add(a, uint32(bce)+uint32(_consts[585])))
	aj4 = Fn3367(m, bcf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj4
	if aj4 == 0 {
		h = aj2
		i = 1876
		goto b
	}
uN:
	bcg = m.G1
	bch = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bci = *(*int32)(unsafe.Add(a, uint32(bcg)+uint32(_consts[298])))
	aj5 = m.Env.PyObject_GetItem(m, bch, bci)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj5
	if aj5 != 0 {
		goto uO
	}
	bcj = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bck = *(*int32)(unsafe.Add(a, uint32(bcj)+uint32(_consts[298])))
	aj6 = Fn3367(m, bck)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj6
	if aj6 == 0 {
		goto j0
	}
uO:
	bcl = m.G1
	bcm = *(*int32)(unsafe.Add(a, uint32(bcl)+uint32(_consts[108])))
	xy = Fn3367(m, bcm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xy
	if xy == 0 {
		goto j0
	}
	aj7 = 0
	cy = Fn3380(m, xy, aj7, aj7)
	a = m.M
	if cy != 0 {
		goto uP
	}
	amN = 0
uQ:
	amO = 0
	c = amN
	d = 1876
	e = amO
	f = amO
	g = xv
	goto a
j0:
	yN = 0
	c = yN
	d = 1876
	e = yN
	f = yN
	g = xv
	goto a
uP:
	xz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aj8 = *(*int32)(unsafe.Add(a, uint32(xz)))
	if 1073741823 < aj8 {
		goto j1
	}
	aj9 = aj8 + -1
	*(*int32)(unsafe.Add(a, uint32(xz))) = aj9
	if aj9 != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, xz)
	a = m.M
j1:
	aka = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aka
	bcn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bco = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bcp = m.Env.PyObject_SetItem(m, bcn, cy, bco)
	a = m.M
	if !(aka <= bcp) {
		amN = cy
		goto uQ
	}
	xA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	akb = *(*int32)(unsafe.Add(a, uint32(xA)))
	if 1073741823 < akb {
		goto j2
	}
	akc = akb + -1
	*(*int32)(unsafe.Add(a, uint32(xA))) = akc
	if akc != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, xA)
	a = m.M
j2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	akd = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < akd {
		goto j3
	}
	ake = akd + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ake
	if ake != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
j3:
	xB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	akf = *(*int32)(unsafe.Add(a, uint32(xB)))
	if 1073741823 < akf {
		goto j4
	}
	akg = akf + -1
	*(*int32)(unsafe.Add(a, uint32(xB))) = akg
	if akg != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, xB)
	a = m.M
j4:
	akh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = akh
	ff = m.G1
	bcq = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[586])))
	bcr = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[58])))
	bcs = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[1])))
	bct = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[587])))
	xC = Fn3377(m, ff+781016, bcq, bcr, bcs, bct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = xC
	if xC == 0 {
		h = akh
		i = 1878
		goto b
	}
	bcu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xC)
	a = m.M
	xD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bcv = *(*int32)(unsafe.Add(a, uint32(xD)+4))
	bcw = m.G9
	bcx = m.G1
	aki = *(*int32)(unsafe.Add(a, uint32(bcx)+uint32(_consts[588])))
	akj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bcv != bcw {
		goto uR
	}
	bcy = m.Env.PyDict_SetItem(m, xD, aki, akj)
	a = m.M
	akk = bcy
uS:
	akl = 1
	if 0 <= akk {
		goto uT
	}
	xE = 0
	c = xE
	d = 1878
	e = xE
	f = xE
	g = akl
	goto a
uR:
	bcz = m.Env.PyObject_SetItem(m, xD, aki, akj)
	a = m.M
	akk = bcz
	goto uS
uT:
	xF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	akm = *(*int32)(unsafe.Add(a, uint32(xF)))
	if 1073741823 < akm {
		goto j5
	}
	akn = akm + -1
	*(*int32)(unsafe.Add(a, uint32(xF))) = akn
	if akn != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, xF)
	a = m.M
j5:
	ako = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ako
	bcA = m.G1
	bcB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bcC = *(*int32)(unsafe.Add(a, uint32(bcA)+uint32(_consts[588])))
	akp = m.Env.PyObject_GetItem(m, bcB, bcC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = akp
	if akp != 0 {
		goto uU
	}
	bcD = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bcE = *(*int32)(unsafe.Add(a, uint32(bcD)+uint32(_consts[588])))
	akq = Fn3367(m, bcE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = akq
	if akq == 0 {
		h = ako
		i = 1882
		goto b
	}
uU:
	bcF = m.G1
	bcG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bcH = *(*int32)(unsafe.Add(a, uint32(bcF)+uint32(_consts[298])))
	akr = m.Env.PyObject_GetItem(m, bcG, bcH)
	a = m.M
	if akr != 0 {
		bA = akr
		goto j6
	}
	bcI = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bcJ = *(*int32)(unsafe.Add(a, uint32(bcI)+uint32(_consts[298])))
	aks = Fn3367(m, bcJ)
	a = m.M
	if aks != 0 {
		bA = aks
		goto j6
	}
	yM = 0
j7:
	amM = 0
	c = yM
	d = 1882
	e = amM
	f = amM
	g = akl
	goto a
j6:
	bcK = m.G1
	bcL = *(*int32)(unsafe.Add(a, uint32(bcK)+uint32(_consts[66])))
	xG = Fn3367(m, bcL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xG
	if xG == 0 {
		yM = bA
		goto j7
	}
	xH = 0
	akt = Fn3380(m, xG, xH, xH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = akt
	if akt == xH {
		goto j8
	}
	xI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aku = *(*int32)(unsafe.Add(a, uint32(xI)))
	if 1073741823 < aku {
		goto j9
	}
	akv = aku + -1
	*(*int32)(unsafe.Add(a, uint32(xI))) = akv
	if akv != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, xI)
	a = m.M
j9:
	akw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = akw
	bcM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bcN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bcO = m.Env.PyObject_SetItem(m, bA, bcM, bcN)
	a = m.M
	if bcO < akw {
		goto j8
	}
	akx = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < akx {
		goto ka
	}
	aky = akx + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = aky
	if aky != 0 {
		goto ka
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ka:
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	akz = *(*int32)(unsafe.Add(a, uint32(xJ)))
	if 1073741823 < akz {
		goto kb
	}
	akA = akz + -1
	*(*int32)(unsafe.Add(a, uint32(xJ))) = akA
	if akA != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, xJ)
	a = m.M
kb:
	akB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = akB
	xK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	akC = *(*int32)(unsafe.Add(a, uint32(xK)))
	if 1073741823 < akC {
		goto kc
	}
	akD = akC + -1
	*(*int32)(unsafe.Add(a, uint32(xK))) = akD
	if akD != 0 {
		goto kc
	}
	m.Env.X_Py_Dealloc(m, xK)
	a = m.M
kc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fg = m.G1
	bcP = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[589])))
	bcQ = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[58])))
	bcR = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[1])))
	bcS = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[590])))
	xL = Fn3377(m, fg+781032, bcP, bcQ, bcR, bcS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = xL
	if xL != 0 {
		goto uV
	}
	h = akB
	i = 1884
	goto b
j8:
	yM = bA
	goto j7
uV:
	bcT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xL)
	a = m.M
	xM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bcU = *(*int32)(unsafe.Add(a, uint32(xM)+4))
	bcV = m.G9
	bcW = m.G1
	akE = *(*int32)(unsafe.Add(a, uint32(bcW)+uint32(_consts[591])))
	akF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bcU != bcV {
		goto uW
	}
	bcX = m.Env.PyDict_SetItem(m, xM, akE, akF)
	a = m.M
	akG = bcX
uX:
	fh = 1
	if 0 <= akG {
		goto uY
	}
	xN = 0
	c = xN
	d = 1884
	e = xN
	f = xN
	g = fh
	goto a
uW:
	bcY = m.Env.PyObject_SetItem(m, xM, akE, akF)
	a = m.M
	akG = bcY
	goto uX
uY:
	xO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	akH = *(*int32)(unsafe.Add(a, uint32(xO)))
	if 1073741823 < akH {
		goto kd
	}
	akI = akH + -1
	*(*int32)(unsafe.Add(a, uint32(xO))) = akI
	if akI != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, xO)
	a = m.M
kd:
	akJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = akJ
	bcZ = m.G1
	bc0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bc1 = *(*int32)(unsafe.Add(a, uint32(bcZ)+uint32(_consts[591])))
	akK = m.Env.PyObject_GetItem(m, bc0, bc1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = akK
	if akK != 0 {
		goto ke
	}
	bc2 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bc3 = *(*int32)(unsafe.Add(a, uint32(bc2)+uint32(_consts[591])))
	akL = Fn3367(m, bc3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = akL
	if akL != 0 {
		goto ke
	}
	cD = akJ
	cE = 1887
u:
	amL = 0
	W = amL
	X = amL
	bD = 1
	Y = cD
	bE = cE
	goto q
ke:
	bc4 = m.G1
	bc5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bc6 = *(*int32)(unsafe.Add(a, uint32(bc4)+uint32(_consts[298])))
	akM = m.Env.PyObject_GetItem(m, bc5, bc6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = akM
	if akM != 0 {
		goto uZ
	}
	bc7 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bc8 = *(*int32)(unsafe.Add(a, uint32(bc7)+uint32(_consts[298])))
	akN = Fn3367(m, bc8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = akN
	if akN == 0 {
		xP = 0
		c = xP
		d = 1887
		e = xP
		f = xP
		g = fh
		goto a
	}
uZ:
	xQ = 1887
	bc9 = m.G1
	bda = *(*int32)(unsafe.Add(a, uint32(bc9)+uint32(_consts[68])))
	cz = Fn3367(m, bda)
	a = m.M
	if cz == 0 {
		J = xQ
		K = fh
		goto j
	}
	akO = 0
	akP = Fn3380(m, cz, akO, akO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = akP
	if akP == 0 {
		hj = cz
		hk = xQ
		hl = fh
		goto w
	}
	akQ = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < akQ {
		goto kf
	}
	akR = akQ + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = akR
	if akR != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
kf:
	gZ = 0
	bdb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bdc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bdd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bde = m.Env.PyObject_SetItem(m, bdb, bdc, bdd)
	a = m.M
	if bde < gZ {
		c = gZ
		d = xQ
		e = gZ
		f = gZ
		g = fh
		goto a
	}
	xR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	akS = *(*int32)(unsafe.Add(a, uint32(xR)))
	if 1073741823 < akS {
		goto kg
	}
	akT = akS + -1
	*(*int32)(unsafe.Add(a, uint32(xR))) = akT
	if akT != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, xR)
	a = m.M
kg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	xS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	akU = *(*int32)(unsafe.Add(a, uint32(xS)))
	if 1073741823 < akU {
		goto kh
	}
	akV = akU + -1
	*(*int32)(unsafe.Add(a, uint32(xS))) = akV
	if akV != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, xS)
	a = m.M
kh:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	xT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	akW = *(*int32)(unsafe.Add(a, uint32(xT)))
	if 1073741823 < akW {
		goto ki
	}
	akX = akW + -1
	*(*int32)(unsafe.Add(a, uint32(xT))) = akX
	if akX != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, xT)
	a = m.M
ki:
	akY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = akY
	akZ = m.G1
	bdf = *(*int32)(unsafe.Add(a, uint32(akZ)+uint32(_consts[361])))
	bdg = *(*int32)(unsafe.Add(a, uint32(akZ)+uint32(_consts[4])))
	bdh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bdi = m.G8
	xU = Fn3376(m, bdi, bdf, bdg, bdh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = xU
	if xU == 0 {
		cD = akY
		cE = 1270
		goto u
	}
	bdj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xU)
	a = m.M
	g0 = 1
	ak0 = m.G1
	bdk = *(*int32)(unsafe.Add(a, uint32(ak0)+uint32(_consts[1])))
	bdl = *(*int32)(unsafe.Add(a, uint32(ak0)+uint32(_consts[361])))
	bdm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bdn = m.Env.PyDict_SetItem(m, bdk, bdl, bdm)
	a = m.M
	if !(0 <= bdn) {
		xV = 0
		c = xV
		d = 1270
		e = xV
		f = xV
		g = g0
		goto a
	}
	xW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ak1 = *(*int32)(unsafe.Add(a, uint32(xW)))
	if 1073741823 < ak1 {
		goto kj
	}
	ak2 = ak1 + -1
	*(*int32)(unsafe.Add(a, uint32(xW))) = ak2
	if ak2 != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, xW)
	a = m.M
kj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	xX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ak3 = *(*int32)(unsafe.Add(a, uint32(xX)))
	if 1073741823 < ak3 {
		goto kk
	}
	ak4 = ak3 + -1
	*(*int32)(unsafe.Add(a, uint32(xX))) = ak4
	if ak4 != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, xX)
	a = m.M
kk:
	ak5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak5
	xY = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xY
	xZ = 1892
	if xY == ak5 {
		x = xZ
		y = g0
		goto g
	}
	bdo = m.G1
	bdp = *(*int32)(unsafe.Add(a, uint32(bdo)+uint32(_consts[265])))
	bdq = m.G22
	bdr = m.Env.PyDict_SetItem(m, xY, bdp, bdq)
	a = m.M
	if bdr < 0 {
		x = xZ
		y = g0
		goto g
	}
	bds = m.G1
	g1 = 0
	bdt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bdu = *(*int32)(unsafe.Add(a, uint32(bds)+uint32(_consts[266])))
	bdv = m.G5
	bdw = m.Env.PyDict_SetItem(m, bdt, bdu, bdv)
	a = m.M
	if bdw < g1 {
		c = g1
		d = xZ
		e = g1
		f = g1
		g = g0
		goto a
	}
	fi = m.G1
	bdx = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[592])))
	bdy = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[58])))
	bdz = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[1])))
	bdA = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[593])))
	x0 = Fn3377(m, fi+781048, bdx, bdy, bdz, bdA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x0
	if x0 == 0 {
		cD = 0
		cE = 1892
		goto u
	}
	bdB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x0)
	a = m.M
	bdC = m.G1
	ak6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	x1 = *(*int32)(unsafe.Add(a, uint32(bdC)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(ak6)+64)) = x1
	ak7 = *(*int32)(unsafe.Add(a, uint32(x1)))
	if 1073741823 < ak7 {
		ak8 = ak6
		goto u0
	}
	*(*int32)(unsafe.Add(a, uint32(x1))) = ak7 + 1
	bdD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ak8 = bdD
u0:
	x2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ak8)+68)) = x2
	ak9 = *(*int32)(unsafe.Add(a, uint32(x2)))
	if 1073741823 < ak9 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(x2))) = ak9 + 1
	x3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ala = *(*int32)(unsafe.Add(a, uint32(x3)))
	if 1073741823 < ala {
		goto X
	}
	alb = ala + -1
	*(*int32)(unsafe.Add(a, uint32(x3))) = alb
	if alb != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x3)
	a = m.M
X:
	alc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = alc
	ald = m.G1
	bdE = *(*int32)(unsafe.Add(a, uint32(ald)+uint32(_consts[1])))
	bdF = *(*int32)(unsafe.Add(a, uint32(ald)+uint32(_consts[592])))
	bdG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bdH = m.Env.PyDict_SetItem(m, bdE, bdF, bdG)
	a = m.M
	if !(alc <= bdH) {
		x4 = 0
		c = x4
		d = 1892
		e = x4
		f = x4
		g = 1
		goto a
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ale = *(*int32)(unsafe.Add(a, uint32(x5)))
	if 1073741823 < ale {
		goto kl
	}
	alf = ale + -1
	*(*int32)(unsafe.Add(a, uint32(x5))) = alf
	if alf != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, x5)
	a = m.M
kl:
	alg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = alg
	x6 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x6
	if x6 == 0 {
		cD = alg
		cE = 1896
		goto u
	}
	cA = 1
	bdI = m.G1
	bdJ = *(*int32)(unsafe.Add(a, uint32(bdI)+uint32(_consts[265])))
	bdK = m.G22
	bdL = m.Env.PyDict_SetItem(m, x6, bdJ, bdK)
	a = m.M
	if bdL < 0 {
		goto D
	}
	bdM = m.G1
	bdN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bdO = *(*int32)(unsafe.Add(a, uint32(bdM)+uint32(_consts[266])))
	bdP = m.G5
	bdQ = m.Env.PyDict_SetItem(m, bdN, bdO, bdP)
	a = m.M
	if bdQ < 0 {
		goto D
	}
	fj = m.G1
	bdR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[594])))
	bdS = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[58])))
	bdT = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[1])))
	bdU = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[595])))
	x7 = Fn3377(m, fj+781064, bdR, bdS, bdT, bdU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x7
	if x7 == 0 {
		goto D
	}
	bdV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x7)
	a = m.M
	bdW = m.G1
	alh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	x8 = *(*int32)(unsafe.Add(a, uint32(bdW)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(alh)+64)) = x8
	ali = *(*int32)(unsafe.Add(a, uint32(x8)))
	if 1073741823 < ali {
		alj = alh
		goto u1
	}
	*(*int32)(unsafe.Add(a, uint32(x8))) = ali + 1
	bdX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	alj = bdX
u1:
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(alj)+68)) = x9
	alk = *(*int32)(unsafe.Add(a, uint32(x9)))
	if 1073741823 < alk {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(x9))) = alk + 1
	ya = *(*int32)(unsafe.Add(a, uint32(b)+72))
	all = *(*int32)(unsafe.Add(a, uint32(ya)))
	if 1073741823 < all {
		goto Y
	}
	alm = all + -1
	*(*int32)(unsafe.Add(a, uint32(ya))) = alm
	if alm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ya)
	a = m.M
Y:
	aln = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aln
	alo = m.G1
	bdY = *(*int32)(unsafe.Add(a, uint32(alo)+uint32(_consts[1])))
	bdZ = *(*int32)(unsafe.Add(a, uint32(alo)+uint32(_consts[594])))
	bd0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bd1 = m.Env.PyDict_SetItem(m, bdY, bdZ, bd0)
	a = m.M
	if bd1 < aln {
		goto D
	}
	yb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	alp = *(*int32)(unsafe.Add(a, uint32(yb)))
	if 1073741823 < alp {
		goto km
	}
	alq = alp + -1
	*(*int32)(unsafe.Add(a, uint32(yb))) = alq
	if alq != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, yb)
	a = m.M
km:
	alr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = alr
	yc = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yc
	fk = 1904
	if yc == alr {
		x = fk
		y = cA
		goto g
	}
	bd2 = m.G1
	bd3 = *(*int32)(unsafe.Add(a, uint32(bd2)+uint32(_consts[265])))
	bd4 = m.G22
	bd5 = m.Env.PyDict_SetItem(m, yc, bd3, bd4)
	a = m.M
	if bd5 < 0 {
		x = fk
		y = cA
		goto g
	}
	als = m.G1
	bd6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bd7 = *(*int32)(unsafe.Add(a, uint32(als)+uint32(_consts[362])))
	bd8 = *(*int32)(unsafe.Add(a, uint32(als)+uint32(_consts[363])))
	bd9 = m.Env.PyDict_SetItem(m, bd6, bd7, bd8)
	a = m.M
	if bd9 < 0 {
		x = fk
		y = cA
		goto g
	}
	alt = m.G1
	bea = *(*int32)(unsafe.Add(a, uint32(b)+52))
	beb = *(*int32)(unsafe.Add(a, uint32(alt)+uint32(_consts[364])))
	bec = *(*int32)(unsafe.Add(a, uint32(alt)+uint32(_consts[365])))
	bed = m.Env.PyDict_SetItem(m, bea, beb, bec)
	a = m.M
	if bed < 0 {
		x = fk
		y = cA
		goto g
	}
	bee = m.G1
	g2 = 0
	bef = *(*int32)(unsafe.Add(a, uint32(b)+52))
	beg = *(*int32)(unsafe.Add(a, uint32(bee)+uint32(_consts[366])))
	beh = m.G5
	bei = m.Env.PyDict_SetItem(m, bef, beg, beh)
	a = m.M
	if bei < g2 {
		c = g2
		d = fk
		e = g2
		f = g2
		g = cA
		goto a
	}
	fl = m.G1
	bej = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[596])))
	bek = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[58])))
	bel = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[1])))
	bem = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[597])))
	yd = Fn3377(m, fl+781080, bej, bek, bel, bem)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yd
	if yd != 0 {
		goto u2
	}
	cD = 0
	cE = 1904
	goto u
D:
	yL = 0
	c = yL
	d = 1896
	e = yL
	f = yL
	g = cA
	goto a
u2:
	ben = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, yd)
	a = m.M
	beo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ye = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(beo)+68)) = ye
	alu = *(*int32)(unsafe.Add(a, uint32(ye)))
	if 1073741823 < alu {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ye))) = alu + 1
	yf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	alv = *(*int32)(unsafe.Add(a, uint32(yf)))
	if 1073741823 < alv {
		goto Z
	}
	alw = alv + -1
	*(*int32)(unsafe.Add(a, uint32(yf))) = alw
	if alw != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, yf)
	a = m.M
Z:
	alx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = alx
	aly = m.G1
	bep = *(*int32)(unsafe.Add(a, uint32(aly)+uint32(_consts[1])))
	beq = *(*int32)(unsafe.Add(a, uint32(aly)+uint32(_consts[596])))
	ber = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bes = m.Env.PyDict_SetItem(m, bep, beq, ber)
	a = m.M
	if !(alx <= bes) {
		yg = 0
		c = yg
		d = 1904
		e = yg
		f = yg
		g = 1
		goto a
	}
	yh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	alz = *(*int32)(unsafe.Add(a, uint32(yh)))
	if 1073741823 < alz {
		goto kn
	}
	alA = alz + -1
	*(*int32)(unsafe.Add(a, uint32(yh))) = alA
	if alA != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, yh)
	a = m.M
kn:
	alB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = alB
	yi = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yi
	if yi == 0 {
		cD = alB
		cE = 1909
		goto u
	}
	bB = 1
	bet = m.G1
	beu = *(*int32)(unsafe.Add(a, uint32(bet)+uint32(_consts[265])))
	bev = m.G22
	bew = m.Env.PyDict_SetItem(m, yi, beu, bev)
	a = m.M
	if bew < 0 {
		goto r
	}
	alC = m.G1
	bex = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bey = *(*int32)(unsafe.Add(a, uint32(alC)+uint32(_consts[362])))
	bez = *(*int32)(unsafe.Add(a, uint32(alC)+uint32(_consts[363])))
	beA = m.Env.PyDict_SetItem(m, bex, bey, bez)
	a = m.M
	if beA < 0 {
		goto r
	}
	alD = m.G1
	beB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	beC = *(*int32)(unsafe.Add(a, uint32(alD)+uint32(_consts[364])))
	beD = *(*int32)(unsafe.Add(a, uint32(alD)+uint32(_consts[365])))
	beE = m.Env.PyDict_SetItem(m, beB, beC, beD)
	a = m.M
	if beE < 0 {
		goto r
	}
	beF = m.G1
	beG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	beH = *(*int32)(unsafe.Add(a, uint32(beF)+uint32(_consts[366])))
	beI = m.G5
	beJ = m.Env.PyDict_SetItem(m, beG, beH, beI)
	a = m.M
	if beJ < 0 {
		goto r
	}
	fm = m.G1
	beK = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[598])))
	beL = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[58])))
	beM = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[1])))
	beN = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[599])))
	yj = Fn3377(m, fm+781096, beK, beL, beM, beN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yj
	if yj == 0 {
		goto r
	}
	beO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, yj)
	a = m.M
	beP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	yk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(beP)+68)) = yk
	alE = *(*int32)(unsafe.Add(a, uint32(yk)))
	if 1073741823 < alE {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(yk))) = alE + 1
	yl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	alF = *(*int32)(unsafe.Add(a, uint32(yl)))
	if 1073741823 < alF {
		goto aa
	}
	alG = alF + -1
	*(*int32)(unsafe.Add(a, uint32(yl))) = alG
	if alG != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, yl)
	a = m.M
aa:
	alH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = alH
	alI = m.G1
	beQ = *(*int32)(unsafe.Add(a, uint32(alI)+uint32(_consts[1])))
	beR = *(*int32)(unsafe.Add(a, uint32(alI)+uint32(_consts[598])))
	beS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	beT = m.Env.PyDict_SetItem(m, beQ, beR, beS)
	a = m.M
	if beT < alH {
		goto r
	}
	ym = *(*int32)(unsafe.Add(a, uint32(b)+52))
	alJ = *(*int32)(unsafe.Add(a, uint32(ym)))
	if 1073741823 < alJ {
		goto ko
	}
	alK = alJ + -1
	*(*int32)(unsafe.Add(a, uint32(ym))) = alK
	if alK != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, ym)
	a = m.M
ko:
	alL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = alL
	fn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn3366(m, fn, b+60, b+64, b+76)
	a = m.M
	ae = m.G1
	beU = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = beU
	beV = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = beV
	beW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = beW
	beX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = beX
	beY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = beY
	bgS = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bgS
	beZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = beZ
	be0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be0
	be1 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[44])))
	alM = Fn3363(m, be1, b+80, 9)
	a = m.M
	if alM == alL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = alM
	aN = m.G1
	be2 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be2
	be3 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be3
	be4 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be4
	be5 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be5
	be6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be6
	bgT = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bgT
	be7 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be7
	be8 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be8
	yn = 0
u3:
	be9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	alN = *(*int32)(unsafe.Add(a, uint32(b+80+yn)))
	yo = Fn3364(m, be9, alN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yo
	if yo == 0 {
		goto ab
	}
	bfa = m.G1
	bfb = *(*int32)(unsafe.Add(a, uint32(bfa)+uint32(_consts[1])))
	bfc = m.Env.PyDict_SetItem(m, bfb, alN, yo)
	a = m.M
	if bfc < 0 {
		goto ab
	}
	yp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	alO = *(*int32)(unsafe.Add(a, uint32(yp)))
	if 1073741823 < alO {
		goto kp
	}
	alP = alO + -1
	*(*int32)(unsafe.Add(a, uint32(yp))) = alP
	if alP != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, yp)
	a = m.M
kp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	alQ = yn + 4
	if alQ != 36 {
		yn = alQ
		goto u3
	}
	yq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	alR = *(*int32)(unsafe.Add(a, uint32(yq)))
	if 1073741823 < alR {
		goto kq
	}
	alS = alR + -1
	*(*int32)(unsafe.Add(a, uint32(yq))) = alS
	if alS != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, yq)
	a = m.M
kq:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g3
	bfd = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn3355(m, bfd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g3
	bfe = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn3355(m, bfe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g3
	bff = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3355(m, bff)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g3
u4:
	fo = m.G1
	bfY = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[600])))
	bfZ = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[58])))
	bf0 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[1])))
	bf1 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[601])))
	yw = Fn3377(m, fo+781112, bfY, bfZ, bf0, bf1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yw
	if yw != 0 {
		goto u5
	}
	yx = 0
	c = yx
	d = 1935
	e = yx
	f = yx
	g = bB
	goto a
r:
	yK = 0
	c = yK
	d = 1909
	e = yK
	f = yK
	g = bB
	goto a
E:
	bgs = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bgt = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bgu = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3372(m, fn, bgs, bgt, bgu)
	a = m.M
	c = g7
	d = g8
	e = g9
	f = ha
	g = bB
	goto a
kr:
	amK = 0
	g7 = amJ
	g8 = 1931
	g9 = amK
	ha = amK
	goto E
ks:
	amJ = 0
	goto kr
kt:
	amJ = cB
	goto kr
ku:
	g7 = amH
	g8 = 1932
	g9 = amI
	ha = 0
	goto E
kv:
	amH = amG
	amI = 0
	goto ku
kw:
	amG = aO
	goto kv
kx:
	g7 = amE
	g8 = 1932
	g9 = amF
	ha = cC
	goto E
ky:
	amE = amD
	amF = bC
	goto kx
kz:
	amD = 0
	goto ky
ab:
	bfg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3355(m, bfg)
	a = m.M
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g4
	bfh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3355(m, bfh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g4
	bfi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3355(m, bfi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g4
	bfj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn3355(m, bfj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g4
	bfk = m.G3
	bfl = *(*int32)(unsafe.Add(a, uint32(bfk)))
	bfm = Fn3369(m, fn, bfl)
	a = m.M
	if bfm == 0 {
		yr = 0
		g7 = yr
		g8 = 1919
		g9 = yr
		ha = yr
		goto E
	}
	ys = m.G1
	Fn3370(m, ys+64276, 1919, ys+3301)
	a = m.M
	Fn3371(m, fn, b+52, b+72, b+56)
	a = m.M
	bfn = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[264])))
	alT = Fn3367(m, bfn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = alT
	if alT == 0 {
		goto ks
	}
	bfo = m.G1
	bfp = *(*int32)(unsafe.Add(a, uint32(bfo)+uint32(_consts[361])))
	cB = Fn3367(m, bfp)
	a = m.M
	if cB == 0 {
		goto ks
	}
	alU = m.G1
	bfq = *(*int32)(unsafe.Add(a, uint32(alU)+uint32(_consts[1])))
	bfr = *(*int32)(unsafe.Add(a, uint32(alU)+uint32(_consts[37])))
	bfs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bft = m.Env.PyDict_SetItem(m, bfq, bfr, bfs)
	a = m.M
	if bft < 0 {
		goto kt
	}
	yt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	alV = *(*int32)(unsafe.Add(a, uint32(yt)))
	if 1073741823 < alV {
		goto kA
	}
	alW = alV + -1
	*(*int32)(unsafe.Add(a, uint32(yt))) = alW
	if alW != 0 {
		goto kA
	}
	m.Env.X_Py_Dealloc(m, yt)
	a = m.M
kA:
	alX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = alX
	alY = m.G1
	bfu = *(*int32)(unsafe.Add(a, uint32(alY)+uint32(_consts[1])))
	bfv = *(*int32)(unsafe.Add(a, uint32(alY)+uint32(_consts[38])))
	bfw = m.Env.PyDict_SetItem(m, bfu, bfv, cB)
	a = m.M
	if bfw < alX {
		goto kt
	}
	alZ = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < alZ {
		goto kB
	}
	al0 = alZ + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = al0
	if al0 != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
kB:
	bfx = m.G1
	bfy = *(*int32)(unsafe.Add(a, uint32(bfx)+uint32(_consts[592])))
	aO = Fn3367(m, bfy)
	a = m.M
	if aO == 0 {
		amG = 0
		goto kv
	}
	bfz = m.G1
	bfA = *(*int32)(unsafe.Add(a, uint32(bfz)+uint32(_consts[594])))
	al1 = Fn3367(m, bfA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al1
	if al1 == 0 {
		goto kw
	}
	bfB = m.G1
	bfC = *(*int32)(unsafe.Add(a, uint32(bfB)+uint32(_consts[596])))
	bC = Fn3367(m, bfC)
	a = m.M
	if bC == 0 {
		goto kw
	}
	bfD = m.G1
	bfE = *(*int32)(unsafe.Add(a, uint32(bfD)+uint32(_consts[598])))
	cC = Fn3367(m, bfE)
	a = m.M
	if cC == 0 {
		amH = aO
		amI = bC
		goto ku
	}
	al2 = m.G1
	bfF = *(*int32)(unsafe.Add(a, uint32(al2)+uint32(_consts[1])))
	bfG = *(*int32)(unsafe.Add(a, uint32(al2)+uint32(_consts[39])))
	bfH = m.Env.PyDict_SetItem(m, bfF, bfG, aO)
	a = m.M
	if !(0 <= bfH) {
		amD = aO
		goto ky
	}
	al3 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < al3 {
		goto kC
	}
	al4 = al3 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = al4
	if al4 != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
kC:
	al5 = m.G1
	bfI = *(*int32)(unsafe.Add(a, uint32(al5)+uint32(_consts[1])))
	bfJ = *(*int32)(unsafe.Add(a, uint32(al5)+uint32(_consts[602])))
	bfK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bfL = m.Env.PyDict_SetItem(m, bfI, bfJ, bfK)
	a = m.M
	if bfL < 0 {
		goto kz
	}
	yu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	al6 = *(*int32)(unsafe.Add(a, uint32(yu)))
	if 1073741823 < al6 {
		goto kD
	}
	al7 = al6 + -1
	*(*int32)(unsafe.Add(a, uint32(yu))) = al7
	if al7 != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, yu)
	a = m.M
kD:
	al8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al8
	al9 = m.G1
	bfM = *(*int32)(unsafe.Add(a, uint32(al9)+uint32(_consts[1])))
	bfN = *(*int32)(unsafe.Add(a, uint32(al9)+uint32(_consts[40])))
	bfO = m.Env.PyDict_SetItem(m, bfM, bfN, bC)
	a = m.M
	if bfO < al8 {
		goto kz
	}
	ama = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ama {
		goto kE
	}
	amb = ama + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = amb
	if amb != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
kE:
	amc = m.G1
	bfP = *(*int32)(unsafe.Add(a, uint32(amc)+uint32(_consts[1])))
	bfQ = *(*int32)(unsafe.Add(a, uint32(amc)+uint32(_consts[41])))
	bfR = m.Env.PyDict_SetItem(m, bfP, bfQ, cC)
	a = m.M
	if !(0 <= bfR) {
		amd = 0
		amE = amd
		amF = amd
		goto kx
	}
	ame = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ame {
		goto kF
	}
	amf = ame + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = amf
	if amf != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
kF:
	bfS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn3355(m, bfS)
	a = m.M
	yv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yv
	bfT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3355(m, bfT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yv
	bfU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn3355(m, bfU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yv
	bfV = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bfW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bfX = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3372(m, fn, bfV, bfW, bfX)
	a = m.M
	goto u4
u5:
	bf2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, yw)
	a = m.M
	bf3 = m.G1
	amg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yy = *(*int32)(unsafe.Add(a, uint32(bf3)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(amg)+64)) = yy
	amh = *(*int32)(unsafe.Add(a, uint32(yy)))
	if 1073741823 < amh {
		ami = amg
		goto u6
	}
	*(*int32)(unsafe.Add(a, uint32(yy))) = amh + 1
	bf4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ami = bf4
u6:
	amj = m.G1
	bf5 = *(*int32)(unsafe.Add(a, uint32(amj)+uint32(_consts[1])))
	bf6 = *(*int32)(unsafe.Add(a, uint32(amj)+uint32(_consts[600])))
	bf7 = m.Env.PyDict_SetItem(m, bf5, bf6, ami)
	a = m.M
	if !(0 <= bf7) {
		yz = 0
		c = yz
		d = 1935
		e = yz
		f = yz
		g = bB
		goto a
	}
	yA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	amk = *(*int32)(unsafe.Add(a, uint32(yA)))
	if 1073741823 < amk {
		goto kG
	}
	aml = amk + -1
	*(*int32)(unsafe.Add(a, uint32(yA))) = aml
	if aml != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, yA)
	a = m.M
kG:
	amm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = amm
	bf8 = m.G1
	bf9 = *(*int32)(unsafe.Add(a, uint32(bf8)+uint32(_consts[13])))
	yB = Fn3367(m, bf9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yB
	if yB == amm {
		goto kH
	}
	bga = m.G1
	bgb = *(*int32)(unsafe.Add(a, uint32(bga)+uint32(_consts[14])))
	amn = Fn3381(m, yB, bgb)
	a = m.M
	if amn < 0 {
		goto kH
	}
	yC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	amo = *(*int32)(unsafe.Add(a, uint32(yC)))
	if 1073741823 < amo {
		goto kI
	}
	amp = amo + -1
	*(*int32)(unsafe.Add(a, uint32(yC))) = amp
	if amp != 0 {
		goto kI
	}
	m.Env.X_Py_Dealloc(m, yC)
	a = m.M
kI:
	amq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = amq
	if amn == amq {
		goto u7
	}
	amr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = amr
	bgc = m.G1
	bgd = *(*int32)(unsafe.Add(a, uint32(bgc)+uint32(_consts[600])))
	yD = Fn3367(m, bgd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yD
	ams = 1955
	if yD == amr {
		x = ams
		y = bB
		goto g
	}
	yE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yE
	bge = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bge
	bgf = Fn3379(m, yD, b+84, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bgf
	bgg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn3355(m, bgg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yE
	yF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	amt = *(*int32)(unsafe.Add(a, uint32(yF)))
	if 1073741823 < amt {
		goto kJ
	}
	amu = amt + -1
	*(*int32)(unsafe.Add(a, uint32(yF))) = amu
	if amu != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, yF)
	a = m.M
kJ:
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if g6 == g5 {
		c = yE
		d = ams
		e = g5
		f = g5
		g = bB
		goto a
	}
	amv = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < amv {
		goto kK
	}
	amw = amv + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = amw
	if amw != 0 {
		goto kK
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
kK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
u7:
	yG = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yG
	if yG == 0 {
		goto F
	}
	amx = m.G1
	bgh = *(*int32)(unsafe.Add(a, uint32(amx)+uint32(_consts[603])))
	bgi = *(*int32)(unsafe.Add(a, uint32(amx)+uint32(_consts[604])))
	bgj = m.Env.PyDict_SetItem(m, yG, bgh, bgi)
	a = m.M
	if bgj < 0 {
		goto F
	}
	amy = m.G1
	bgk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bgl = *(*int32)(unsafe.Add(a, uint32(amy)+uint32(_consts[605])))
	bgm = *(*int32)(unsafe.Add(a, uint32(amy)+uint32(_consts[606])))
	bgn = m.Env.PyDict_SetItem(m, bgk, bgl, bgm)
	a = m.M
	if bgn < 0 {
		goto F
	}
	amz = m.G1
	bgo = *(*int32)(unsafe.Add(a, uint32(amz)+uint32(_consts[1])))
	bgp = *(*int32)(unsafe.Add(a, uint32(amz)+uint32(_consts[607])))
	bgq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bgr = m.Env.PyDict_SetItem(m, bgo, bgp, bgq)
	a = m.M
	if bgr < 0 {
		goto F
	}
	yH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	amA = *(*int32)(unsafe.Add(a, uint32(yH)))
	if 1073741823 < amA {
		goto o
	}
	amB = amA + -1
	*(*int32)(unsafe.Add(a, uint32(yH))) = amB
	if amB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, yH)
	a = m.M
	goto o
kH:
	yJ = 0
	c = yJ
	d = 1954
	e = yJ
	f = yJ
	g = bB
	goto a
F:
	amC = 1
	yI = 0
	c = yI
	d = amC
	e = yI
	f = yI
	g = amC
	goto a
H:
	W = f
	X = e
	bD = g
	Y = c
	bE = d
	goto q
kO:
	bgC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bgC != 0 {
		goto o
	}
	bgD = m.G1
	bgE = m.G3
	bgF = *(*int32)(unsafe.Add(a, uint32(bgE)))
	m.Env.PyErr_SetString(m, bgF, bgD+64271)
	a = m.M
	goto o
kQ:
	aoz = 0
	goto kR
}
