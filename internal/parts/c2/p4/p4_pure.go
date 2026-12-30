//go:build !arm64 && !amd64

package p4

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p3"
	"unsafe"
)

func Fn4092(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, aoz, b, aoA, zw, aoB, aoC, aoD, zx, zy, fr, bF, zz, zA, zB, zC int32
	var zD, zE, hs, aoE, aoF, aoG, aoH, ht, zF, hu, zG, aoI, hv, aoJ, hw, hx int32
	var aoK, zH, hy, zI, zJ, hz, zK, zL, hA, L, cF, zM, zN, hB, aoL, aoM int32
	var bG, fs, aV, aoN, aoO, zO, zP, aoP, zQ, zR, hC, cG, aoQ, aoR, hD, ft int32
	var hE, hF, fu, fv, hG, hH, fw, hI, aoS, aoT, zS, zT, fx, aoU, fy, zU int32
	var zV, aoV, zW, zX, hJ, fz, zY, aoW, zZ, z0, hK, z1, z2, z3, z4, z5 int32
	var hL, aoX, aoY, aoZ, z6, z7, bH, fA, hM, hN, ao0, ao1, ao2, z8, z9, fB int32
	var ao3, Aa, ao4, cH, cI, Ab, Ac, Ad, Ae, Af, ao5, Ag, ao6, ao7, ao8, Ah int32
	var cJ, Ai, Aj, Ak, Al, ao9, apa, Am, apb, apc, hO, An, apd, Ao, ape, apf int32
	var apg, Ap, hP, aph, api, apj, apk, hQ, apl, apm, Aq, Ar, apn, apo, As, app int32
	var At, apq, Au, apr, Av, aps, fC, apt, Aw, apu, fD, apv, fE, hR, apw, Ax int32
	var hS, fF, apx, apy, apz, hT, Ay, Az, hU, AA, AB, AC, apA, P, apB, fG int32
	var hV, apC, AD, hW, apD, apE, apF, hX, AE, AF, hY, AG, AH, AI, fH, apG int32
	var apH, apI, apJ, fI, aW, hZ, AJ, AK, AL, h0, apK, apL, apM, h1, AM, AN int32
	var AO, apN, h2, apO, apP, apQ, h3, AP, AQ, AR, apR, h4, fJ, apS, apT, apU int32
	var h5, AS, AT, h6, AU, AV, AW, AX, apV, fK, apW, fL, h7, apX, AY, h8 int32
	var fM, apY, apZ, ap0, h9, AZ, A0, ia, A1, A2, A3, ap1, cK, ap2, fN, ib int32
	var ap3, A4, ic, ap4, ap5, ap6, id, A5, A6, ie, A7, A8, fO, ap7, ap8, fP int32
	var A9, fQ, Ba, ap9, aqa, aqb, ig, Bb, Bc, Bd, aqc, Z, aqd, fR, ih, aqe int32
	var Be, ii, aqf, aqg, aqh, ij, Bf, Bg, ik, Bh, Bi, il, aqi, aqj, aqk, fS int32
	var im, Bj, Bk, Bl, in, aql, aqm, aqn, io, Bm, Bn, Bo, aqo, ip, aqp, aqq int32
	var aqr, iq, Bp, Bq, ir, Br, Bs, fT, aqs, aqt, fU, Bt, aqu, aqv, aqw, is int32
	var Bu, Bv, fV, aqx, aqy, fW, Bw, aqz, aqA, aqB, it, Bx, By, fX, aqC, aqD int32
	var fY, Bz, fZ, BA, aqE, aqF, aqG, iu, BB, BC, BD, ah, aqH, aqI, aqJ, aqK int32
	var aqL, aqM, aqN, iv, BE, BF, aqO, aqP, aqQ, iw, BG, BH, BI, cL, BJ, aqR int32
	var ix, aqS, iy, aqT, BK, iz, aqU, aqV, aqW, iA, BL, BM, iB, BN, BO, BP int32
	var aqX, aqY, iC, BQ, aqZ, aq0, aq1, iD, BR, BS, BT, aq2, aq3, BU, aq4, aq5 int32
	var aX, aq6, BV, aq7, aq8, aq9, ara, f0, arb, arc, ard, are, BW, arf, arg, arh int32
	var ari, iE, arj, ark, arl, iF, arm, arn, aro, arp, arq, arr, iG, bI, BX, BY int32
	var ars, art, aru, iH, BZ, B0, f1, iI, arv, arw, arx, ary, f2, iJ, B1, arz int32
	var arA, arB, iK, B2, B3, iL, iM, arC, arD, arE, arF, iN, iO, arG, arH, arI int32
	var arJ, arK, arL, B4, bJ, B5, arM, B6, B7, iP, B8, B9, arN, iQ, iR, arO int32
	var Ca, arP, arQ, aY, arR, iS, arS, arT, arU, f3, Cb, Cc, Cd, arV, arW, arX int32
	var arY, iT, arZ, Ce, ar0, ar1, ar2, ar3, iU, Cf, Cg, Ch, Ci, iV, Cj, Ck int32
	var Cl, iW, Cm, Cn, ar4, ar5, iX, iY, Co, Cp, iZ, i0, Cq, Cr, f4, Cs int32
	var ar6, Ct, i1, N, i2, Cu, Cv, Cw, i3, i4, Cx, ar7, ar8, i5, cM, f5 int32
	var i6, ar9, asa, asb, f6, Cy, Cz, CA, asc, asd, ase, asf, i7, asg, CB, ash int32
	var asi, asj, ask, i8, CC, CD, i9, CE, CF, ja, CG, CH, CI, CJ, CK, asl int32
	var asm, bK, CL, CM, CN, CO, CP, aZ, CQ, CR, f7, f8, CS, CT, asn, Q int32
	var jb, aso, CU, asp, asq, jc, asr, jd, ass, ast, asu, f9, CV, CW, CX, asv int32
	var asw, asx, asy, je, asz, CY, CZ, asA, asB, asC, asD, jf, C0, C1, jg, C2 int32
	var C3, C4, C5, jh, C6, C7, ga, asE, asF, gb, aa, ji, C8, C9, Da, Db int32
	var Dc, jj, asG, R, Dd, De, asH, Df, asI, jk, asJ, jl, Dg, asK, asL, asM int32
	var gc, Dh, Di, Dj, cN, asN, asO, asP, asQ, jm, q, asR, jn, asS, asT, asU int32
	var Dk, Dl, asV, asW, Dm, jo, Dn, Do, Dp, asX, asY, asZ, as0, jp, as1, Dq int32
	var as2, as3, as4, as5, jq, Dr, Ds, jr, Dt, Du, Dv, Dw, js, Dx, Dy, jt int32
	var ju, as6, as7, as8, as9, Dz, jv, ata, atb, atc, atd, DA, jw, ate, atf, atg int32
	var ath, DB, jx, ati, atj, atk, atl, DC, jy, atm, atn, ato, atp, DD, jz, atq int32
	var atr, ats, att, DE, jA, atu, atv, atw, atx, DF, jB, aty, atz, atA, atB, DG int32
	var jC, atC, atD, atE, atF, DH, jD, atG, atH, atI, atJ, DI, jE, atK, atL, atM int32
	var atN, DJ, jF, atO, atP, atQ, atR, DK, jG, atS, atT, atU, atV, DL, jH, atW int32
	var atX, atY, atZ, DM, jI, at0, at1, at2, at3, DN, jJ, at4, at5, at6, at7, DO int32
	var jK, at8, at9, aua, aub, DP, jL, auc, aud, aue, auf, DQ, jM, aug, auh, aui int32
	var auj, DR, jN, auk, aul, aum, aun, DS, jO, auo, aup, auq, aur, DT, jP, aus int32
	var aut, auu, auv, DU, jQ, auw, aux, auy, auz, DV, jR, auA, auB, auC, auD, DW int32
	var jS, auE, auF, auG, auH, DX, jT, auI, auJ, auK, auL, DY, jU, auM, auN, auO int32
	var auP, DZ, jV, auQ, auR, auS, auT, D0, jW, auU, auV, auW, auX, D1, jX, auY int32
	var auZ, au0, au1, D2, jY, au2, au3, au4, au5, D3, jZ, au6, au7, au8, au9, D4 int32
	var j0, ava, avb, avc, avd, D5, j1, ave, avf, avg, avh, D6, j2, avi, avj, avk int32
	var avl, D7, j3, avm, avn, avo, avp, D8, j4, avq, avr, avs, avt, D9, j5, avu int32
	var avv, avw, avx, Ea, j6, avy, avz, avA, avB, Eb, j7, avC, avD, avE, avF, Ec int32
	var j8, avG, avH, avI, avJ, Ed, j9, avK, avL, avM, avN, Ee, ka, avO, avP, avQ int32
	var avR, Ef, kb, avS, avT, avU, avV, Eg, kc, avW, avX, avY, avZ, Eh, kd, av0 int32
	var av1, av2, av3, Ei, ke, av4, av5, av6, av7, Ej, kf, av8, av9, awa, awb, Ek int32
	var kg, awc, awd, awe, awf, El, kh, awg, awh, awi, awj, Em, ki, awk, awl, awm int32
	var awn, En, kj, awo, awp, awq, awr, Eo, kk, aws, awt, awu, awv, Ep, kl, aww int32
	var awx, awy, awz, gd, km, awA, awB, awC, awD, awE, awF, Eq, Er, kn, awG, awH int32
	var a0, awI, awJ, Es, awK, awL, ko, F, awM, awN, Et, kp, Eu, Ev, Ew, Ex int32
	var kq, Ey, Ez, kr, EA, EB, EC, ED, awO, awP, awQ, awR, ks, kt, EE, EF int32
	var ku, kv, awS, awT, awU, awV, EG, kw, awW, awX, awY, awZ, EH, kx, aw0, aw1 int32
	var aw2, aw3, EI, ky, aw4, aw5, aw6, aw7, EJ, kz, aw8, aw9, axa, axb, EK, kA int32
	var axc, axd, axe, axf, EL, kB, axg, axh, axi, axj, EM, kC, axk, axl, axm, axn int32
	var EN, kD, axo, axp, axq, axr, EO, kE, axs, axt, axu, axv, EP, kF, axw, axx int32
	var axy, axz, EQ, kG, axA, axB, axC, axD, ER, kH, axE, axF, axG, axH, ES, kI int32
	var axI, axJ, axK, axL, ET, kJ, axM, axN, axO, axP, EU, axQ, axR, cO, axS, EV int32
	var axT, EW, axU, axV, a1, kK, EX, EY, EZ, kL, axW, axX, axY, kM, E0, E1 int32
	var E2, E3, w, ge, E4, E5, kN, kO, axZ, ax0, ax1, ax2, E6, kP, ax3, E7 int32
	var ax4, cP, kQ, ax5, ax6, E8, E9, Fa, ax7, ax8, Fb, Fc, kR, ax9, aya, Fd int32
	var Fe, Ff, ayb, ayc, Fg, kS, cQ, ayd, aye, ayf, ayg, ai, Fh, ayh, kT, ayi int32
	var ayj, ayk, Fi, ayl, aym, Fj, Fk, Fl, Fm, Fn, cR, ayn, ayo, ayp, ayq, aj int32
	var ayr, kU, ays, ayt, ayu, Fo, ayv, ayw, Fp, Fq, Fr, Fs, cS, ayx, ayy, ayz int32
	var ayA, ak, ayB, kV, ayC, ayD, ayE, Ft, ayF, ayG, Fu, Fv, Fw, Fx, cT, ayH int32
	var ayI, ayJ, ayK, ab, ayL, ayM, kW, Fy, kX, ayN, ayO, ayP, Fz, ayQ, ayR, FA int32
	var FB, FC, FD, cU, ayS, ayT, ayU, ayV, al, ayW, kY, ayX, ayY, ayZ, FE, ay0 int32
	var ay1, FF, FG, FH, FI, cV, ay2, ay3, ay4, ay5, am, ay6, kZ, ay7, ay8, ay9 int32
	var FJ, aza, azb, FK, FL, FM, FN, azc, azd, aze, azf, a2, k0, azg, FO, azh int32
	var azi, azj, FP, FQ, FR, k1, FS, FT, k2, k3, azk, FU, azl, FV, cW, azm int32
	var azn, azo, azp, ac, k4, azq, azr, k5, FW, k6, azs, azt, azu, FX, azv, azw int32
	var FY, FZ, F0, F1, F2, cX, azx, azy, azz, azA, an, azB, k7, azC, azD, azE int32
	var F3, azF, azG, F4, F5, F6, F7, cY, azH, azI, azJ, azK, ao, azL, k8, azM int32
	var azN, azO, F8, azP, azQ, F9, Ga, Gb, Gc, cZ, azR, azS, azT, azU, ap, azV int32
	var k9, azW, azX, azY, Gd, azZ, az0, Ge, Gf, Gg, Gh, c0, az1, az2, az3, az4 int32
	var aq, az5, la, az6, az7, az8, Gi, az9, aAa, Gj, Gk, Gl, Gm, c1, aAb, aAc int32
	var aAd, aAe, ar, aAf, lb, aAg, aAh, aAi, Gn, aAj, aAk, Go, Gp, Gq, Gr, aAl int32
	var aAm, aAn, aAo, a3, lc, aAp, Gs, aAq, aAr, aAs, Gt, Gu, ld, Gv, Gw, Gx int32
	var c2, aAt, aAu, aAv, aAw, le, aAx, Gy, aAy, aAz, aAA, aAB, lf, Gz, GA, GB int32
	var c3, aAC, aAD, aAE, aAF, lg, aAG, GC, aAH, aAI, aAJ, aAK, lh, GD, GE, GF int32
	var c4, aAL, aAM, aAN, aAO, li, aAP, GG, aAQ, aAR, aAS, aAT, lj, GH, GI, GJ int32
	var c5, aAU, aAV, aAW, aAX, lk, aAY, GK, aAZ, aA0, aA1, aA2, ll, GL, GM, GN int32
	var c6, aA3, aA4, aA5, aA6, lm, aA7, GO, aA8, aA9, aBa, aBb, ln, GP, GQ, GR int32
	var aBc, aBd, lo, GS, aBe, aBf, aBg, lp, GT, GU, lq, lr, aBh, GV, aBi, GW int32
	var S, ls, aBj, aBk, aBl, aBm, aBn, aBo, aBp, aBq, c7, aBr, aBs, aBt, aBu, lt int32
	var aBv, aBw, GX, lu, GY, aBx, GZ, c8, lv, aBy, aBz, aBA, G2, G4, aBB, aBC int32
	var G9, Ha, lw, Hb, Hc, Hd, c9, aBD, aBE, aBF, aBG, lx, aBH, ly, aBI, aBJ int32
	var aBK, He, Hf, aBL, aBM, Hg, Hh, lz, Hi, Hj, Hk, da, aBN, aBO, aBP, aBQ int32
	var lA, aBR, lB, aBS, aBT, aBU, Hl, Hm, aBV, aBW, Hn, Ho, lC, Hp, Hq, Hr int32
	var db, aBX, aBY, aBZ, aB0, lD, aB1, lE, aB2, aB3, aB4, Hs, Ht, aB5, aB6, Hu int32
	var Hv, lF, Hw, Hx, Hy, dc, aB7, aB8, aB9, aCa, lG, aCb, lH, aCc, aCd, aCe int32
	var Hz, HA, aCf, aCg, HB, HC, lI, HD, HE, HF, dd, aCh, aCi, aCj, aCk, lJ int32
	var aCl, lK, aCm, aCn, aCo, HG, HH, aCp, aCq, HI, HJ, lL, HK, HL, HM, de int32
	var aCr, aCs, aCt, aCu, lM, aCv, aCw, aCx, lN, HN, lO, aCy, aCz, aCA, HO, HP int32
	var aCB, aCC, HQ, HR, lP, HS, HT, HU, df, aCD, aCE, aCF, aCG, lQ, aCH, lR int32
	var aCI, aCJ, aCK, HV, HW, aCL, aCM, HX, HY, lS, HZ, H0, H1, dg, aCN, aCO int32
	var aCP, aCQ, lT, aCR, lU, aCS, aCT, aCU, H2, H3, aCV, aCW, H4, H5, lV, H6 int32
	var H7, H8, lW, l, aCX, aCY, aCZ, aC0, dh, aC1, aC2, aC3, aC4, T, aC5, aC6 int32
	var lX, H9, lY, Ia, lZ, Ib, Ic, l1, aC7, aC8, aC9, Id, aDa, aDb, Ie, If int32
	var Ig, Ih, a4, l2, aDc, aDd, aDe, Ii, aDf, aDg, Ij, Ik, Il, Im, di, aDh int32
	var aDi, aDj, aDk, as, aDl, l3, aDm, aDn, aDo, In, aDp, aDq, Io, Ip, Iq, aDr int32
	var aDs, aDt, Ir, aDu, aDv, Is, a5, aDw, aDx, aDy, l4, aDz, aDA, l5, It, Iu int32
	var aDB, aDC, aDD, l6, Iv, Iw, Ix, Iy, dj, aDE, aDF, aDG, aDH, at, l7, aDI int32
	var l8, aDJ, aDK, aDL, Iz, aDM, aDN, IA, IB, IC, ID, aDO, aDP, aDQ, IE, aDR int32
	var aDS, IF, a6, aDT, aDU, aDV, l9, aDW, aDX, ma, IG, IH, aDY, aDZ, mb, II int32
	var IJ, IK, IL, dk, aD0, aD1, aD2, aD3, au, mc, aD4, md, aD5, aD6, aD7, IM int32
	var aD8, aD9, IN, IO, IP, IQ, aEa, aEb, aEc, IR, aEd, aEe, IS, a7, aEf, aEg int32
	var aEh, me, aEi, aEj, mf, IT, IU, aEk, aEl, mg, IV, IW, IX, IY, dl, aEm int32
	var aEn, aEo, aEp, av, mh, aEq, mi, aEr, aEs, aEt, IZ, aEu, aEv, I0, I1, I2 int32
	var I3, aEw, aEx, aEy, I4, aEz, aEA, I5, a8, aEB, aEC, aED, mj, aEE, aEF, mk int32
	var I6, I7, aEG, aEH, ml, I8, I9, Ja, Jb, dm, aEI, aEJ, aEK, aEL, aw, mm int32
	var aEM, mn, aEN, aEO, aEP, Jc, aEQ, aER, Jd, Je, Jf, Jg, Jh, dn, aES, aET int32
	var aEU, aEV, ax, aEW, mo, aEX, aEY, aEZ, Ji, aE0, aE1, Jj, Jk, Jl, aE2, aE3 int32
	var aE4, Jm, aE5, aE6, Jn, a9, aE7, aE8, aE9, mp, aFa, aFb, mq, Jo, Jp, aFc int32
	var aFd, mr, Jq, Jr, Js, Jt, do, aFe, aFf, aFg, aFh, ay, ms, aFi, mt, aFj int32
	var aFk, aFl, Ju, aFm, aFn, Jv, Jw, Jx, Jy, Jz, dp, aFo, aFp, aFq, aFr, az int32
	var aFs, mu, aFt, aFu, aFv, JA, aFw, aFx, JB, JC, JD, aFy, aFz, aFA, JE, aFB int32
	var aFC, JF, ba, aFD, aFE, aFF, mv, aFG, aFH, mw, JG, JH, aFI, aFJ, mx, JI int32
	var JJ, JK, JL, aFK, aFL, U, aFM, aFN, aFO, aFP, JM, JN, JO, JP, dq, aFQ int32
	var aFR, aFS, aFT, aA, aFU, my, aFV, aFW, aFX, JQ, aFY, aFZ, JR, JS, JT, aF0 int32
	var aF1, aF2, JU, aF3, aF4, JV, bb, aF5, aF6, aF7, JW, aF8, aF9, JX, aGa, aGb int32
	var mz, aGc, aGd, mA, JY, JZ, mB, J0, J1, J2, J3, dr, aGe, aGf, aGg, aGh int32
	var aB, mC, aGi, mD, aGj, aGk, aGl, J4, aGm, aGn, J5, mE, J6, J7, aGo, aGp int32
	var aGq, J8, aGr, aGs, J9, bL, aGt, aGu, aGv, mF, aGw, aGx, mG, Ka, Kb, aGy int32
	var aGz, mH, Kc, Kd, Ke, Kf, ds, aGA, aGB, aGC, aGD, aC, mI, aGE, mJ, aGF int32
	var aGG, aGH, Kg, aGI, aGJ, Kh, mK, Ki, Kj, aGK, aGL, aGM, Kk, aGN, aGO, Kl int32
	var bM, aGP, aGQ, aGR, mL, aGS, aGT, mM, Km, Kn, aGU, aGV, mN, Ko, Kp, Kq int32
	var Kr, dt, aGW, aGX, aGY, aGZ, aD, mO, aG0, mP, aG1, aG2, aG3, Ks, aG4, aG5 int32
	var Kt, mQ, Ku, Kv, aG6, aG7, aG8, Kw, aG9, aHa, Kx, bN, aHb, aHc, aHd, mR int32
	var aHe, aHf, mS, Ky, Kz, aHg, aHh, mT, KA, KB, KC, KD, mU, aHi, aHj, KE int32
	var KF, KG, aHk, aHl, KH, mV, du, aHm, aHn, aHo, aHp, aE, KI, aHq, mW, aHr int32
	var aHs, aHt, KJ, aHu, aHv, KK, KL, KM, KN, KO, dv, aHw, aHx, aHy, aHz, aF int32
	var aHA, mX, aHB, aHC, aHD, KP, aHE, aHF, KQ, mY, KR, KS, aHG, aHH, aHI, KT int32
	var aHJ, aHK, KU, bO, aHL, aHM, aHN, mZ, aHO, aHP, m0, KV, KW, aHQ, aHR, m1 int32
	var KX, KY, KZ, K0, dw, aHS, aHT, aHU, aHV, aG, m2, aHW, m3, aHX, aHY, aHZ int32
	var K1, aH0, aH1, K2, K3, K4, K5, K6, dx, aH2, aH3, aH4, aH5, aH, aH6, m4 int32
	var aH7, aH8, aH9, K7, aIa, aIb, K8, m5, K9, La, aIc, aId, aIe, Lb, aIf, aIg int32
	var Lc, bP, aIh, aIi, aIj, m6, aIk, aIl, m7, Ld, Le, aIm, aIn, m8, Lf, Lg int32
	var Lh, Li, dy, aIo, aIp, aIq, aIr, aI, m9, aIs, na, aIt, aIu, aIv, Lj, aIw int32
	var aIx, Lk, nb, Ll, Lm, aIy, aIz, aIA, Ln, aIB, aIC, Lo, bQ, aID, aIE, aIF int32
	var nc, aIG, aIH, nd, Lp, Lq, aII, aIJ, ne, Lr, Ls, Lt, Lu, dz, aIK, aIL int32
	var aIM, aIN, ad, nf, aIO, aIP, ng, Lv, nh, aIQ, aIR, aIS, Lw, aIT, aIU, Lx int32
	var Ly, Lz, LA, LB, dA, aIV, aIW, aIX, aIY, aJ, aIZ, ni, aI0, aI1, aI2, LC int32
	var aI3, aI4, LD, LE, LF, LG, dB, aI5, aI6, aI7, aI8, aK, aI9, nj, aJa, aJb int32
	var aJc, LH, aJd, aJe, LI, nk, LJ, LK, aJf, aJg, aJh, LL, aJi, aJj, LM, bc int32
	var aJk, aJl, aJm, LN, aJn, aJo, LO, aJp, aJq, nl, LP, aL, aJr, aJs, nm, LQ int32
	var LR, nn, LS, LT, LU, LV, aJt, aJu, aJv, LW, aJw, aJx, LX, bd, aJy, aJz int32
	var aJA, no, aJB, aJC, np, LY, LZ, aJD, aJE, nq, L0, L3, L4, L6, Ma, aJF int32
	var aJG, aJH, aJI, be, aJJ, Mb, aJK, aJL, aJM, Mc, Md, nr, Me, Mf, dC, ns int32
	var aJN, Mg, aJO, Mh, O, Mi, aJP, aJQ, aJR, aJS, Mj, aJT, aJU, aJV, Mk, aJW int32
	var aJX, aJY, aJZ, aJ0, aJ1, aJ2, dD, aJ3, aJ4, aJ5, aJ6, nt, aJ7, aJ8, dE, nu int32
	var aJ9, aKa, aKb, Ml, Mm, aKc, aKd, Mn, Mo, nv, Mp, Mq, Mr, dF, aKe, aKf int32
	var aKg, aKh, nw, aKi, nx, aKj, aKk, aKl, Ms, Mt, aKm, aKn, Mu, Mv, ny, Mw int32
	var Mx, My, dG, aKo, aKp, aKq, aKr, nz, aKs, nA, aKt, aKu, aKv, Mz, MA, aKw int32
	var aKx, MB, MC, nB, MD, ME, MF, dH, aKy, aKz, aKA, aKB, nC, aKC, nD, aKD int32
	var aKE, aKF, MG, MH, aKG, aKH, MI, MJ, nE, MK, ML, MM, gf, nF, aKI, aKJ int32
	var aKK, MN, aKL, aKM, MO, MP, nG, MQ, MR, MS, dI, aKN, aKO, aKP, aKQ, nH int32
	var aKR, nI, aKS, aKT, aKU, MT, MU, aKV, aKW, MV, MW, gg, nJ, MX, MY, MZ int32
	var aKX, aKY, aKZ, M0, aK0, aK1, M1, aK2, aK3, aK4, M2, aK5, aK6, M3, bf, aK7 int32
	var aK8, nK, M4, M5, nL, M6, nM, M7, M8, M9, aK9, aLa, aLb, Na, Nb, nN int32
	var Nc, Nd, Ne, nO, Nf, Ng, dJ, aLc, aLd, aLe, aLf, nP, aLg, nQ, aLh, aLi int32
	var aLj, Nh, Ni, aLk, aLl, Nj, Nk, dK, nR, Nl, Nm, Nn, aLm, aLn, aLo, No int32
	var aLp, aLq, Np, aLr, aLs, aLt, Nq, aLu, aLv, Nr, nS, aLw, aLx, bR, Ns, Nt int32
	var Nu, Nv, gh, aLy, aLz, aLA, aLB, nT, Nw, Nx, nU, Ny, Nz, nV, NA, NB int32
	var NC, dL, aLC, aLD, aLE, aLF, nW, aLG, nX, aLH, aLI, aLJ, ND, NE, aLK, aLL int32
	var NF, NG, dM, nY, NH, NI, NJ, aLM, aLN, aLO, NK, aLP, aLQ, NL, aLR, aLS int32
	var aLT, NM, aLU, aLV, NN, aLW, aLX, nZ, n0, n1, bS, n2, NO, NP, NQ, aLY int32
	var aLZ, aL0, n3, NR, NS, NT, NU, n4, NV, NW, NX, dN, aL1, aL2, aL3, aL4 int32
	var n5, aL5, n6, aL6, aL7, aL8, NY, NZ, aL9, aMa, N0, N1, gi, n7, N2, N3 int32
	var N4, aMb, aMc, aMd, N5, aMe, aMf, N6, aMg, aMh, aMi, N7, aMj, aMk, N8, bg int32
	var aMl, aMm, n8, N9, Oa, n9, Ob, oa, Oc, Od, Oe, aMn, aMo, aMp, Of, Og int32
	var ob, Oh, Oi, Oj, oc, Ok, Ol, dO, aMq, aMr, aMs, aMt, od, aMu, oe, aMv int32
	var aMw, aMx, Om, On, aMy, aMz, Oo, Op, dP, of, Oq, Or, Os, aMA, aMB, aMC int32
	var Ot, aMD, aME, Ou, aMF, aMG, aMH, Ov, aMI, aMJ, Ow, og, aMK, aML, bT, Ox int32
	var Oy, Oz, OA, gj, aMM, aMN, aMO, aMP, oh, OB, OC, oi, OD, OE, oj, OF int32
	var OG, OH, dQ, aMQ, aMR, aMS, aMT, ok, aMU, ol, aMV, aMW, aMX, OI, OJ, aMY int32
	var aMZ, OK, OL, dR, om, OM, ON, OO, aM0, aM1, aM2, OP, aM3, aM4, OQ, aM5 int32
	var aM6, aM7, OR, aM8, aM9, OS, aNa, aNb, on, oo, op, bU, oq, OT, OU, OV int32
	var aNc, aNd, aNe, or, OW, OX, OY, OZ, os, O0, O1, O2, dS, aNf, aNg, aNh int32
	var aNi, ot, aNj, ou, aNk, aNl, aNm, O3, O4, aNn, aNo, O5, O6, gk, ov, O7 int32
	var O8, O9, aNp, aNq, aNr, Pa, aNs, aNt, Pb, aNu, aNv, aNw, Pc, aNx, aNy, Pd int32
	var bh, aNz, aNA, ow, Pe, Pf, ox, Pg, oy, Ph, Pi, Pj, aNB, aNC, aND, Pk int32
	var Pl, oz, Pm, Pn, Po, oA, Pp, Pq, dT, aNE, aNF, aNG, aNH, oB, aNI, oC int32
	var aNJ, aNK, aNL, Pr, Ps, aNM, aNN, Pt, Pu, dU, oD, Pv, Pw, Px, aNO, aNP int32
	var aNQ, Py, aNR, aNS, Pz, aNT, aNU, aNV, PA, aNW, aNX, PB, oE, aNY, aNZ, bV int32
	var PC, PD, PE, PF, gl, aN0, aN1, aN2, aN3, oF, PG, PH, oG, PI, PJ, oH int32
	var PK, PL, PM, dV, aN4, aN5, aN6, aN7, oI, aN8, oJ, aN9, aOa, aOb, PN, PO int32
	var aOc, aOd, PP, PQ, dW, oK, PR, PS, PT, aOe, aOf, aOg, PU, aOh, aOi, PV int32
	var aOj, aOk, aOl, PW, aOm, aOn, PX, aOo, aOp, oL, oM, oN, bW, oO, PY, PZ int32
	var P0, aOq, aOr, aOs, oP, P1, P2, P3, P4, oQ, P5, P6, P7, dX, aOt, aOu int32
	var aOv, aOw, oR, aOx, oS, aOy, aOz, aOA, P8, P9, aOB, aOC, Qa, Qb, gm, oT int32
	var Qc, Qd, Qe, aOD, aOE, aOF, Qf, aOG, aOH, Qg, aOI, aOJ, aOK, Qh, aOL, aOM int32
	var Qi, bi, aON, aOO, oU, Qj, Qk, oV, Ql, oW, Qm, Qn, Qo, aOP, aOQ, aOR int32
	var Qp, Qq, oX, Qr, Qs, Qt, oY, Qu, Qv, dY, aOS, aOT, aOU, aOV, oZ, aOW int32
	var o0, aOX, aOY, aOZ, Qw, Qx, aO0, aO1, Qy, Qz, dZ, QA, o1, QB, QC, QD int32
	var aO2, aO3, aO4, QE, aO5, aO6, QF, aO7, aO8, aO9, QG, aPa, aPb, QH, o2, o3 int32
	var aPc, aPd, bX, QI, QJ, QK, QL, gn, aPe, aPf, aPg, aPh, o4, QM, QN, o5 int32
	var QO, QP, o6, QQ, QR, QS, d0, aPi, aPj, aPk, aPl, o7, aPm, o8, aPn, aPo int32
	var aPp, QT, QU, aPq, aPr, QV, QW, gp, QX, o9, QY, QZ, Q0, aPs, aPt, aPu int32
	var Q1, aPv, aPw, Q2, aPx, aPy, aPz, Q3, aPA, aPB, Q4, aPC, aPD, pa, Q5, bY int32
	var pb, pc, Q6, Q7, Q8, aPE, aPF, aPG, Q9, pd, Ra, Rb, Rc, Rd, pe, Re int32
	var Rf, Rg, d1, aPH, aPI, aPJ, aPK, pf, aPL, pg, aPM, aPN, aPO, Rh, Ri, aPP int32
	var aPQ, Rj, ph, pi, pj, Rk, Rl, Rm, aPR, aPS, aPT, Rn, aPU, aPV, Ro, aPW int32
	var aPX, aPY, Rp, aPZ, aP0, Rq, bj, aP1, aP2, pk, pl, Rr, pm, Rs, Rt, Ru int32
	var aP3, aP4, aP5, Rv, Rw, pn, Rx, Ry, Rz, po, RA, RB, d2, aP6, aP7, aP8 int32
	var aP9, pp, aQa, pq, aQb, aQc, aQd, RC, RD, aQe, aQf, RE, d3, pr, ps, RF int32
	var RG, RH, aQg, aQh, aQi, RI, aQj, aQk, RJ, aQl, aQm, aQn, RK, aQo, aQp, RL int32
	var pt, pu, aQq, aQr, bZ, RM, RN, RO, RP, gq, aQs, aQt, aQu, aQv, pv, RQ int32
	var RR, pw, RS, RT, px, RU, RV, RW, d4, aQw, aQx, aQy, aQz, py, aQA, pz int32
	var aQB, aQC, aQD, RX, RY, aQE, aQF, RZ, gr, pA, pB, R0, R1, R2, aQG, aQH int32
	var aQI, R3, aQJ, aQK, R4, aQL, aQM, aQN, R5, aQO, aQP, R6, aQQ, aQR, pC, R7 int32
	var b0, pD, pE, R8, R9, Sa, aQS, aQT, aQU, Sb, pF, Sc, Sd, Se, Sf, pG int32
	var Sg, Sh, Si, d5, aQV, aQW, aQX, aQY, pH, aQZ, pI, aQ0, aQ1, aQ2, Sj, Sk int32
	var aQ3, aQ4, Sl, pJ, pK, pL, Sm, Sn, So, aQ5, aQ6, aQ7, Sp, aQ8, aQ9, Sq int32
	var aRa, aRb, aRc, Sr, aRd, aRe, Ss, bk, aRf, aRg, pM, pN, St, pO, Su, Sv int32
	var Sw, aRh, aRi, aRj, Sx, Sy, pP, Sz, SA, SB, pQ, SC, SD, d6, aRk, aRl int32
	var aRm, aRn, pR, aRo, pS, aRp, aRq, aRr, SE, SF, aRs, aRt, SG, pT, pU, SH int32
	var SI, SJ, d7, aRu, aRv, aRw, aRx, pV, aRy, pW, aRz, aRA, aRB, SK, SL, aRC int32
	var aRD, SM, d8, pX, pY, SN, SO, SP, aRE, aRF, aRG, SQ, aRH, aRI, SR, aRJ int32
	var aRK, aRL, SS, aRM, aRN, ST, pZ, p0, aRO, aRP, b1, SU, SV, SW, SX, gs int32
	var aRQ, aRR, aRS, aRT, p1, SY, SZ, p2, S0, S1, p3, S2, S3, S4, d9, aRU int32
	var aRV, aRW, aRX, p4, aRY, p5, aRZ, aR0, aR1, S5, S6, aR2, aR3, S7, gt, p6 int32
	var p7, S8, S9, Ta, aR4, aR5, aR6, Tb, aR7, aR8, Tc, aR9, aSa, aSb, Td, aSc int32
	var aSd, Te, aSe, aSf, p8, Tf, b2, p9, qa, Tg, Th, Ti, aSg, aSh, aSi, Tj int32
	var qb, Tk, Tl, Tm, Tn, qc, To, Tp, Tq, ea, aSj, aSk, aSl, aSm, qd, aSn int32
	var qe, aSo, aSp, aSq, Tr, Ts, aSr, aSs, Tt, qf, qg, qh, Tu, Tv, Tw, aSt int32
	var aSu, aSv, Tx, aSw, aSx, Ty, aSy, aSz, aSA, Tz, aSB, aSC, TA, bl, aSD, aSE int32
	var qi, qj, TB, qk, TC, TD, TE, aSF, aSG, aSH, TF, TG, ql, TH, TI, TJ int32
	var qm, TK, TL, eb, aSI, aSJ, aSK, aSL, qn, aSM, qo, aSN, aSO, aSP, TM, TN int32
	var aSQ, aSR, TO, ec, qp, qq, TP, TQ, TR, aSS, aST, aSU, TS, aSV, aSW, TT int32
	var aSX, aSY, aSZ, TU, aS0, aS1, TV, qr, qs, aS2, aS3, b3, TW, TX, TY, TZ int32
	var gu, aS4, aS5, aS6, aS7, qt, T1, T2, qu, T3, T4, qv, T5, T6, T7, ed int32
	var aS8, aS9, aTa, aTb, qw, aTc, qx, aTd, aTe, aTf, T8, T9, aTg, aTh, Ua, gv int32
	var qy, qz, Ub, Uc, Ud, aTi, aTj, aTk, Ue, aTl, aTm, Uf, aTn, aTo, aTp, Ug int32
	var aTq, aTr, Uh, aTs, aTt, qA, Ui, b4, qB, qC, Uj, Uk, Ul, aTu, aTv, aTw int32
	var Um, qD, Un, Uo, Up, Uq, qE, Ur, Us, Ut, ee, aTx, aTy, aTz, aTA, qF int32
	var aTB, qG, aTC, aTD, aTE, Uu, Uv, aTF, aTG, Uw, qH, qI, qJ, Ux, Uy, Uz int32
	var aTH, aTI, aTJ, UA, aTK, aTL, UB, aTM, aTN, aTO, UC, aTP, aTQ, UD, bm, aTR int32
	var aTS, qK, qL, UE, qM, UF, UG, UH, aTT, aTU, aTV, UI, UJ, qN, UK, UL int32
	var UM, qO, UN, UO, ef, aTW, aTX, aTY, aTZ, qP, aT0, qQ, aT1, aT2, aT3, UP int32
	var UQ, aT4, aT5, UR, eg, qR, qS, US, UT, UU, aT6, aT7, aT8, UV, aT9, aUa int32
	var UW, aUb, aUc, aUd, UX, aUe, aUf, UY, qT, qU, aUg, aUh, b5, UZ, U0, U1 int32
	var U2, gw, aUi, aUj, aUk, aUl, qV, U3, U4, qW, U5, U6, qX, U7, U8, U9 int32
	var eh, aUm, aUn, aUo, aUp, qY, aUq, qZ, aUr, aUs, aUt, Va, Vb, aUu, aUv, Vc int32
	var gx, q0, q1, Vd, Ve, Vf, aUw, aUx, aUy, Vg, aUz, aUA, Vh, aUB, aUC, aUD int32
	var Vi, aUE, aUF, Vj, aUG, aUH, q2, Vk, b6, q3, q4, Vl, Vm, Vn, aUI, aUJ int32
	var aUK, Vo, q5, Vp, Vq, Vr, Vs, q6, Vt, Vu, Vv, ei, aUL, aUM, aUN, aUO int32
	var q7, aUP, q8, aUQ, aUR, aUS, Vw, Vx, aUT, aUU, Vy, q9, ra, rb, Vz, VA int32
	var VB, aUV, aUW, aUX, VC, aUY, aUZ, VD, aU0, aU1, aU2, VE, aU3, aU4, VF, bn int32
	var aU5, aU6, rc, rd, VG, re, VH, VI, VJ, aU7, aU8, aU9, VK, VL, rf, VM int32
	var VN, VO, rg, VP, VQ, ej, aVa, aVb, aVc, aVd, rh, aVe, ri, aVf, aVg, aVh int32
	var VR, VS, aVi, aVj, VT, ek, rj, rk, VU, VV, VW, aVk, aVl, aVm, VX, aVn int32
	var aVo, VY, aVp, aVq, aVr, VZ, aVs, aVt, V0, rl, rm, aVu, aVv, b7, V1, V2 int32
	var V3, V4, gy, aVw, aVx, aVy, aVz, rn, V5, V6, ro, V7, V8, rp, V9, Wa int32
	var Wb, el, aVA, aVB, aVC, aVD, rq, aVE, rr, aVF, aVG, aVH, Wc, Wd, aVI, aVJ int32
	var We, gz, rs, rt, Wf, Wg, Wh, aVK, aVL, aVM, Wi, aVN, aVO, Wj, aVP, aVQ int32
	var aVR, Wk, aVS, aVT, Wl, aVU, aVV, ru, Wm, b8, rv, rw, Wn, Wo, Wp, aVW int32
	var aVX, aVY, Wq, rx, Wr, Ws, Wt, Wu, ry, Wv, Ww, Wx, em, aVZ, aV0, aV1 int32
	var aV2, rz, aV3, rA, aV4, aV5, aV6, Wy, Wz, aV7, aV8, WA, rB, rC, rD, WB int32
	var WC, WD, aV9, aWa, aWb, WE, aWc, aWd, WF, aWe, aWf, aWg, WG, aWh, aWi, WH int32
	var bo, aWj, aWk, rE, rF, WI, rG, WJ, WK, WL, aWl, aWm, aWn, WM, WN, rH int32
	var WO, WP, WQ, rI, WR, WS, en, aWo, aWp, aWq, aWr, rJ, aWs, rK, aWt, aWu int32
	var aWv, WT, WU, aWw, aWx, WV, eo, rL, rM, WW, WX, WY, aWy, aWz, aWA, WZ int32
	var aWB, aWC, W0, aWD, aWE, aWF, W1, aWG, aWH, W2, rN, rO, aWI, aWJ, b9, W3 int32
	var W4, W5, W6, gA, aWK, aWL, aWM, aWN, rP, W7, W8, rQ, W9, Xa, rR, Xb int32
	var Xc, Xd, ep, aWO, aWP, aWQ, aWR, rS, aWS, rT, aWT, aWU, aWV, Xe, Xf, aWW int32
	var aWX, Xg, gB, rU, rV, Xh, Xi, Xj, aWY, aWZ, aW0, Xk, aW1, aW2, Xl, aW3 int32
	var aW4, aW5, Xm, aW6, aW7, Xn, aW8, aW9, rW, Xo, ca, rX, rY, Xp, Xq, Xr int32
	var aXa, aXb, aXc, Xs, rZ, Xt, Xu, Xv, Xw, r0, Xx, Xy, Xz, eq, aXd, aXe int32
	var aXf, aXg, r1, aXh, r2, aXi, aXj, aXk, XA, XB, aXl, aXm, XC, r3, r4, r5 int32
	var XD, XE, XF, aXn, aXo, aXp, XG, aXq, aXr, XH, aXs, aXt, aXu, XI, aXv, aXw int32
	var XJ, bp, aXx, aXy, r6, r7, XK, r8, XL, XM, XN, aXz, aXA, aXB, XO, XP int32
	var r9, XQ, XR, XS, sa, XT, XU, er, aXC, aXD, aXE, aXF, sb, aXG, sc, aXH int32
	var aXI, aXJ, XV, XW, aXK, aXL, XX, es, sd, se, XY, XZ, X0, aXM, aXN, aXO int32
	var X1, aXP, aXQ, X2, aXR, aXS, aXT, X3, aXU, aXV, X4, sf, sg, aXW, aXX, cb int32
	var X5, X6, X7, X8, gC, aXY, aXZ, aX0, aX1, sh, X9, Ya, si, Yb, Yc, sj int32
	var Yd, Ye, Yf, et, aX2, aX3, aX4, aX5, sk, aX6, sl, aX7, aX8, aX9, Yg, Yh int32
	var aYa, aYb, Yi, gD, sm, sn, Yj, Yk, Yl, aYc, aYd, aYe, Ym, aYf, aYg, Yn int32
	var aYh, aYi, aYj, Yo, aYk, aYl, Yp, aYm, aYn, so, Yq, cc, sp, sq, Yr, Ys int32
	var Yt, aYo, aYp, aYq, Yu, sr, Yv, Yw, Yx, Yy, ss, Yz, YA, YB, eu, aYr int32
	var aYs, aYt, aYu, st, aYv, su, aYw, aYx, aYy, YC, YD, aYz, aYA, YE, sv, sw int32
	var sx, YF, YG, YH, aYB, aYC, aYD, YI, aYE, aYF, YJ, aYG, aYH, aYI, YK, aYJ int32
	var aYK, YL, bq, aYL, aYM, sy, sz, YM, sA, YN, YO, YP, aYN, aYO, aYP, YQ int32
	var YR, sB, YS, YT, YU, sC, YV, YW, ev, aYQ, aYR, aYS, aYT, sD, aYU, sE int32
	var aYV, aYW, aYX, YX, YY, aYY, aYZ, YZ, ew, sF, sG, Y0, Y1, Y2, aY0, aY1 int32
	var aY2, Y3, aY3, aY4, Y4, aY5, aY6, aY7, Y5, aY8, aY9, Y6, sH, sI, aZa, aZb int32
	var cd, Y7, Y8, Y9, Za, gE, aZc, aZd, aZe, aZf, sJ, Zb, Zc, sK, Zd, Ze int32
	var sL, Zf, Zg, Zh, ex, aZg, aZh, aZi, aZj, sM, aZk, sN, aZl, aZm, aZn, Zi int32
	var Zj, aZo, aZp, Zk, gF, sO, sP, Zl, Zm, Zn, aZq, aZr, aZs, Zo, aZt, aZu int32
	var Zp, aZv, aZw, aZx, Zq, aZy, aZz, Zr, aZA, aZB, sQ, Zs, ce, sR, sS, Zt int32
	var Zu, Zv, aZC, aZD, aZE, Zw, sT, Zx, Zy, Zz, ZA, sU, ZB, ZC, ZD, ey int32
	var aZF, aZG, aZH, aZI, sV, aZJ, sW, aZK, aZL, aZM, ZE, ZF, aZN, aZO, ZG, sX int32
	var sY, sZ, ZH, ZI, ZJ, aZP, aZQ, aZR, ZK, aZS, aZT, ZL, aZU, aZV, aZW, ZM int32
	var aZX, aZY, ZN, br, aZZ, aZ0, s0, s1, ZO, s2, ZP, ZQ, ZR, aZ1, aZ2, aZ3 int32
	var ZS, ZT, s3, ZU, ZV, ZW, s4, ZX, ZY, ez, aZ4, aZ5, aZ6, aZ7, s5, aZ8 int32
	var s6, aZ9, a0a, a0b, ZZ, Z0, a0c, a0d, Z1, eA, s7, s8, Z2, Z3, Z4, a0e int32
	var a0f, a0g, Z5, a0h, a0i, Z6, a0j, a0k, a0l, Z7, a0m, a0n, Z8, s9, ta, a0o int32
	var a0p, cf, Z9, aaa, aab, aac, gG, a0q, a0r, a0s, a0t, tb, aad, aae, tc, aaf int32
	var aag, td, aah, aai, aaj, eB, a0u, a0v, a0w, a0x, te, a0y, tf, a0z, a0A, a0B int32
	var aak, aal, a0C, a0D, aam, gH, tg, th, aan, aao, aap, a0E, a0F, a0G, aaq, a0H int32
	var a0I, aar, a0J, a0K, a0L, aas, a0M, a0N, aat, a0O, a0P, ti, aau, cg, tj, tk int32
	var aav, aaw, aax, a0Q, a0R, a0S, aay, tl, aaz, aaA, aaB, aaC, tm, aaD, aaE, aaF int32
	var eC, a0T, a0U, a0V, a0W, tn, a0X, to, a0Y, a0Z, a00, aaG, aaH, a01, a02, aaI int32
	var tp, tq, tr, aaJ, aaK, aaL, a03, a04, a05, aaM, a06, a07, aaN, a08, a09, a1a int32
	var aaO, a1b, a1c, aaP, bs, a1d, a1e, ts, tt, aaQ, tu, aaR, aaS, aaT, a1f, a1g int32
	var a1h, aaU, aaV, tv, aaW, aaX, aaY, tw, aaZ, aa0, eD, a1i, a1j, a1k, a1l, tx int32
	var a1m, ty, a1n, a1o, a1p, aa1, aa2, a1q, a1r, aa3, tz, tA, aa4, aa5, aa6, eE int32
	var a1s, a1t, a1u, a1v, tB, a1w, tC, a1x, a1y, a1z, aa7, aa8, a1A, a1B, aa9, eF int32
	var tD, tE, aba, abb, abc, a1C, a1D, a1E, abd, a1F, a1G, abe, a1H, a1I, a1J, abf int32
	var a1K, a1L, abg, tF, tG, a1M, a1N, ch, abh, abi, abj, abk, gI, a1O, a1P, a1Q int32
	var a1R, tH, abl, abm, tI, abn, abo, tJ, abp, abq, abr, eG, a1S, a1T, a1U, a1V int32
	var tK, a1W, tL, a1X, a1Y, a1Z, abs, abt, a10, a11, abu, gJ, tM, tN, abv, abw int32
	var abx, a12, a13, a14, aby, a15, a16, abz, a17, a18, a19, abA, a2a, a2b, abB, a2c int32
	var a2d, tO, abC, ci, tP, tQ, abD, abE, abF, a2e, a2f, a2g, abG, tR, abH, abI int32
	var abJ, abK, tS, abL, abM, abN, eH, a2h, a2i, a2j, a2k, tT, a2l, tU, a2m, a2n int32
	var a2o, abO, abP, a2p, a2q, abQ, tV, tW, tX, abR, abS, abT, a2r, a2s, a2t, abU int32
	var a2u, a2v, abV, a2w, a2x, a2y, abW, a2z, a2A, abX, bt, a2B, a2C, tY, tZ, abY int32
	var t0, abZ, ab0, ab1, a2D, a2E, a2F, ab2, ab3, t1, ab4, ab5, ab6, t2, ab7, ab8 int32
	var eI, a2G, a2H, a2I, a2J, t3, a2K, t4, a2L, a2M, a2N, ab9, aca, a2O, a2P, acb int32
	var eJ, t5, t6, acc, acd, ace, a2Q, a2R, a2S, acf, a2T, a2U, acg, a2V, a2W, a2X int32
	var ach, a2Y, a2Z, aci, t7, t8, a20, a21, cj, acj, ack, acl, acm, gK, a22, a23 int32
	var a24, a25, t9, acn, aco, ua, acp, acq, ub, acr, acs, act, eK, a26, a27, a28 int32
	var a29, uc, a3a, ud, a3b, a3c, a3d, acu, acv, a3e, a3f, acw, gL, ue, uf, acx int32
	var acy, acz, a3g, a3h, a3i, acA, a3j, a3k, acB, a3l, a3m, a3n, acC, a3o, a3p, acD int32
	var a3q, a3r, ug, acE, ck, uh, ui, acF, acG, acH, a3s, a3t, a3u, acI, uj, acJ int32
	var acK, acL, acM, uk, acN, acO, acP, eL, a3v, a3w, a3x, a3y, ul, a3z, um, a3A int32
	var a3B, a3C, acQ, acR, a3D, a3E, acS, un, uo, up, acT, acU, acV, a3F, a3G, a3H int32
	var acW, a3I, a3J, acX, a3K, a3L, a3M, acY, a3N, a3O, acZ, bu, a3P, a3Q, uq, ur int32
	var ac0, us, ac1, ac2, ac3, a3R, a3S, a3T, ac4, ac5, ut, ac6, ac7, ac8, uu, ac9 int32
	var ada, eM, a3U, a3V, a3W, a3X, uv, a3Y, uw, a3Z, a30, a31, adb, adc, a32, a33 int32
	var add, eN, ux, uy, ade, adf, adg, a34, a35, a36, adh, a37, a38, adi, a39, a4a int32
	var a4b, adj, a4c, a4d, adk, uz, uA, a4e, a4f, cl, adl, adm, adn, ado, gM, a4g int32
	var a4h, a4i, a4j, uB, adp, adq, uC, adr, ads, uD, adt, adu, adv, eO, a4k, a4l int32
	var a4m, a4n, uE, a4o, uF, a4p, a4q, a4r, adw, adx, a4s, a4t, ady, gN, uG, uH int32
	var adz, adA, adB, a4u, a4v, a4w, adC, a4x, a4y, adD, a4z, a4A, a4B, adE, a4C, a4D int32
	var adF, a4E, a4F, uI, adG, cm, uJ, uK, adH, adI, adJ, a4G, a4H, a4I, adK, uL int32
	var adL, adM, adN, adO, uM, adP, adQ, adR, eP, a4J, a4K, a4L, a4M, uN, a4N, uO int32
	var a4O, a4P, a4Q, adS, adT, a4R, a4S, adU, uP, uQ, uR, adV, adW, adX, a4T, a4U int32
	var a4V, adY, a4W, a4X, adZ, a4Y, a4Z, a40, ad0, a41, a42, ad1, bv, a43, a44, uS int32
	var uT, ad2, uU, ad3, ad4, ad5, a45, a46, a47, ad6, ad7, uV, ad8, ad9, aea, uW int32
	var aeb, aec, eQ, a48, a49, a5a, a5b, uX, a5c, uY, a5d, a5e, a5f, aed, aee, a5g int32
	var a5h, aef, uZ, u0, aeg, aeh, aei, eR, a5i, a5j, a5k, a5l, u1, a5m, u2, a5n int32
	var a5o, a5p, aej, aek, a5q, a5r, ael, u3, u4, aem, aen, aeo, eS, a5s, a5t, a5u int32
	var a5v, u5, a5w, u6, a5x, a5y, a5z, aep, aeq, a5A, a5B, aer, eT, u7, u8, aes int32
	var aet, aeu, a5C, a5D, a5E, aev, a5F, a5G, aew, a5H, a5I, a5J, aex, a5K, a5L, aey int32
	var u9, va, a5M, a5N, cn, aez, aeA, aeB, aeC, gO, a5O, a5P, a5Q, a5R, vb, aeD int32
	var aeE, vc, aeF, aeG, vd, aeH, aeI, aeJ, eU, a5S, a5T, a5U, a5V, ve, a5W, vf int32
	var a5X, a5Y, a5Z, aeK, aeL, a50, a51, aeM, gP, vg, vh, aeN, aeO, aeP, a52, a53 int32
	var a54, aeQ, a55, a56, aeR, a57, a58, a59, aeS, a6a, a6b, aeT, a6c, a6d, vi, aeU int32
	var co, vj, vk, aeV, aeW, aeX, a6e, a6f, a6g, aeY, vl, aeZ, ae0, ae1, ae2, vm int32
	var ae3, ae4, ae5, eV, a6h, a6i, a6j, a6k, vn, a6l, vo, a6m, a6n, a6o, ae6, ae7 int32
	var a6p, a6q, ae8, vp, vq, vr, ae9, afa, afb, a6r, a6s, a6t, afc, a6u, a6v, afd int32
	var a6w, a6x, a6y, afe, a6z, a6A, aff, bw, a6B, a6C, vs, vt, afg, vu, afh, afi int32
	var afj, a6D, a6E, a6F, afk, afl, vv, afm, afn, afo, vw, afp, afq, eW, a6G, a6H int32
	var a6I, a6J, vx, a6K, vy, a6L, a6M, a6N, afr, afs, a6O, a6P, aft, eX, vz, vA int32
	var afu, afv, afw, a6Q, a6R, a6S, afx, a6T, a6U, afy, a6V, a6W, a6X, afz, a6Y, a6Z int32
	var afA, vB, vC, a60, a61, cp, afB, afC, afD, afE, gQ, a62, a63, a64, a65, vD int32
	var afF, afG, vE, afH, afI, vF, afJ, afK, afL, eY, a66, a67, a68, a69, vG, a7a int32
	var vH, a7b, a7c, a7d, afM, afN, a7e, a7f, afO, gR, vI, vJ, afP, afQ, afR, a7g int32
	var a7h, a7i, afS, a7j, a7k, afT, a7l, a7m, a7n, afU, a7o, a7p, afV, a7q, a7r, vK int32
	var afW, cq, vL, vM, afX, afY, afZ, a7s, a7t, a7u, af0, vN, af1, af2, af3, af4 int32
	var vO, af5, af6, af7, eZ, a7v, a7w, a7x, a7y, vP, a7z, vQ, a7A, a7B, a7C, af8 int32
	var af9, a7D, a7E, aga, vR, vS, vT, agb, agc, agd, a7F, a7G, a7H, age, a7I, a7J int32
	var agf, a7K, a7L, a7M, agg, a7N, a7O, agh, bx, a7P, a7Q, vU, vV, agi, vW, agj int32
	var agk, agl, a7R, a7S, a7T, agm, agn, vX, ago, agp, agq, vY, agr, ags, e0, a7U int32
	var a7V, a7W, a7X, vZ, a7Y, v0, a7Z, a70, a71, agt, agu, a72, a73, agv, e1, v1 int32
	var v2, agw, agx, agy, a74, a75, a76, agz, a77, a78, agA, a79, a8a, a8b, agB, a8c int32
	var a8d, agC, v3, v4, a8e, a8f, cr, agD, agE, agF, agG, gS, a8g, a8h, a8i, a8j int32
	var v5, agH, agI, v6, agJ, agK, v7, agL, agM, agN, e2, a8k, a8l, a8m, a8n, v8 int32
	var a8o, v9, a8p, a8q, a8r, agO, agP, a8s, a8t, agQ, gT, wa, wb, agR, agS, agT int32
	var a8u, a8v, a8w, agU, a8x, a8y, agV, a8z, a8A, a8B, agW, a8C, a8D, agX, a8E, a8F int32
	var wc, agY, cs, wd, we, agZ, ag0, ag1, a8G, a8H, a8I, ag2, wf, ag3, ag4, ag5 int32
	var ag6, wg, ag7, ag8, ag9, e3, a8J, a8K, a8L, a8M, wh, a8N, wi, a8O, a8P, a8Q int32
	var aha, ahb, a8R, a8S, ahc, wj, wk, wl, ahd, ahe, ahf, a8T, a8U, a8V, ahg, a8W int32
	var a8X, ahh, a8Y, a8Z, a80, ahi, a81, a82, ahj, by, a83, a84, wm, wn, ahk, wo int32
	var ahl, ahm, ahn, a85, a86, a87, aho, ahp, wp, ahq, ahr, ahs, wq, aht, ahu, e4 int32
	var a88, a89, a9a, a9b, wr, a9c, ws, a9d, a9e, a9f, ahv, ahw, a9g, a9h, ahx, e5 int32
	var wt, wu, ahy, ahz, ahA, a9i, a9j, a9k, ahB, a9l, a9m, ahC, a9n, a9o, a9p, ahD int32
	var a9q, a9r, ahE, wv, ww, a9s, a9t, ct, ahF, ahG, ahH, ahI, gU, a9u, a9v, a9w int32
	var a9x, wx, ahJ, ahK, wy, ahL, ahM, wz, ahN, ahO, ahP, e6, a9y, a9z, a9A, a9B int32
	var wA, a9C, wB, a9D, a9E, a9F, ahQ, ahR, a9G, a9H, ahS, gV, wC, wD, ahT, ahU int32
	var ahV, a9I, a9J, a9K, ahW, a9L, a9M, ahX, a9N, a9O, a9P, ahY, a9Q, a9R, ahZ, a9S int32
	var a9T, wE, ah0, cu, wF, wG, ah1, ah2, ah3, a9U, a9V, a9W, ah4, wH, ah5, ah6 int32
	var ah7, ah8, wI, ah9, aia, aib, e7, a9X, a9Y, a9Z, a90, wJ, a91, wK, a92, a93 int32
	var a94, aic, aid, a95, a96, aie, wL, wM, wN, aif, aig, aih, a97, a98, a99, aii int32
	var baa, bab, aij, bac, bad, bae, aik, baf, bag, ail, bz, bah, bai, wO, wP, aim int32
	var wQ, ain, aio, aip, baj, bak, bal, aiq, air, wR, ais, ait, aiu, wS, aiv, aiw int32
	var e8, bam, ban, bao, bap, wT, baq, wU, bar, bas, bat, aix, aiy, bau, bav, aiz int32
	var e9, wV, wW, aiA, aiB, aiC, baw, bax, bay, aiD, baz, baA, aiE, baB, baC, baD int32
	var aiF, baE, baF, aiG, wX, wY, baG, baH, cv, aiH, aiI, aiJ, aiK, gW, baI, baJ int32
	var baK, baL, wZ, aiL, aiM, w0, aiN, aiO, w1, aiP, aiQ, aiR, fa, baM, baN, baO int32
	var baP, w2, baQ, w3, baR, baS, baT, aiS, aiT, baU, baV, aiU, gX, w4, w5, aiV int32
	var aiW, aiX, baW, baX, baY, aiY, baZ, ba0, aiZ, ba1, ba2, ba3, ai0, ba4, ba5, ai1 int32
	var ba6, ba7, w6, ai2, cw, w7, w8, ai3, ai4, ai5, ba8, ba9, bba, ai6, w9, ai7 int32
	var ai8, ai9, aja, xa, ajb, ajc, ajd, fb, bbb, bbc, bbd, bbe, xb, bbf, xc, bbg int32
	var bbh, bbi, aje, ajf, bbj, bbk, ajg, xd, xe, xf, ajh, aji, ajj, bbl, bbm, bbn int32
	var ajk, bbo, bbp, ajl, bbq, bbr, bbs, ajm, bbt, bbu, ajn, aM, bbv, bbw, xg, ajo int32
	var ajp, ajq, xh, ajr, ajs, ajt, bbx, bby, bbz, aju, ajv, xi, ajw, ajx, ajy, xj int32
	var ajz, ajA, fc, bbA, bbB, bbC, bbD, xk, bbE, xl, bbF, bbG, bbH, ajB, ajC, bbI int32
	var bbJ, ajD, fd, xm, xn, ajE, ajF, ajG, bbK, bbL, bbM, ajH, bbN, bbO, ajI, bbP int32
	var bbQ, bbR, ajJ, bbS, bbT, ajK, xo, xp, bbU, bbV, cx, ajL, ajM, ajN, ajO, gY int32
	var bbW, bbX, bbY, bbZ, xq, ajP, ajQ, xr, ajR, ajS, xs, ajT, ajU, ajV, fe, bb0 int32
	var bb1, bb2, bb3, xt, bb4, xu, bb5, bb6, bb7, ajW, ajX, bb8, bb9, ajY, xv, xw int32
	var xx, ajZ, aj0, aj1, bca, bcb, bcc, aj2, bcd, bce, aj3, bcf, bcg, bch, aj4, bci int32
	var bcj, aj5, bck, bcl, xy, aj6, cy, xz, aj7, aj8, aj9, bcm, bcn, bco, xA, aka int32
	var akb, akc, akd, xB, ake, akf, akg, ff, bcp, bcq, bcr, bcs, xC, bct, xD, bcu int32
	var bcv, bcw, akh, aki, bcx, bcy, akj, akk, xE, xF, akl, akm, akn, bcz, bcA, bcB int32
	var ako, bcC, bcD, akp, bcE, bcF, bcG, akq, bcH, bcI, akr, bA, bcJ, bcK, xG, xH int32
	var aks, xI, akt, aku, akv, bcL, bcM, bcN, akw, akx, xJ, aky, akz, akA, xK, akB int32
	var akC, fg, bcO, bcP, bcQ, bcR, xL, bcS, xM, bcT, bcU, bcV, akD, akE, bcW, bcX int32
	var akF, fh, xN, xO, akG, akH, akI, bcY, bcZ, bc0, akJ, bc1, bc2, akK, bc3, bc4 int32
	var bc5, akL, bc6, bc7, akM, xP, xQ, bc8, bc9, cz, akN, akO, akP, akQ, gZ, bda int32
	var bdb, bdc, bdd, xR, akR, akS, xS, akT, akU, xT, akV, akW, akX, akY, bde, bdf int32
	var bdg, bdh, xU, bdi, g0, akZ, bdj, bdk, bdl, bdm, xV, xW, ak0, ak1, xX, ak2 int32
	var ak3, ak4, xY, xZ, bdn, bdo, bdp, bdq, bdr, g1, bds, bdt, bdu, bdv, fi, bdw int32
	var bdx, bdy, bdz, x0, bdA, bdB, ak5, x1, ak6, bdC, ak7, x2, ak8, x3, ak9, ala int32
	var alb, alc, bdD, bdE, bdF, bdG, x4, x5, ald, ale, alf, x6, cA, bdH, bdI, bdJ int32
	var bdK, bdL, bdM, bdN, bdO, bdP, fj, bdQ, bdR, bdS, bdT, x7, bdU, bdV, alg, x8 int32
	var alh, bdW, ali, x9, alj, ya, alk, all, alm, aln, bdX, bdY, bdZ, bd0, yb, alo int32
	var alp, alq, yc, fk, bd1, bd2, bd3, bd4, alr, bd5, bd6, bd7, bd8, als, bd9, bea int32
	var beb, bec, bed, g2, bee, bef, beg, beh, fl, bei, bej, bek, bel, yd, bem, ben int32
	var ye, alt, yf, alu, alv, alw, alx, beo, bep, beq, ber, yg, yh, aly, alz, alA int32
	var yi, bB, bes, bet, beu, bev, alB, bew, bex, bey, bez, alC, beA, beB, beC, beD int32
	var beE, beF, beG, beH, beI, fm, beJ, beK, beL, beM, yj, beN, beO, yk, alD, yl int32
	var alE, alF, alG, alH, beP, beQ, beR, beS, ym, alI, alJ, alK, fn, ae, beT, beU int32
	var beV, beW, beX, beY, beZ, be0, alL, aN, be1, be2, be3, be4, be5, be6, be7, yn int32
	var be8, alM, yo, be9, bfa, bfb, yp, alN, alO, alP, yq, alQ, alR, g3, bfc, bfd int32
	var bfe, bff, g4, bfg, bfh, bfi, bfj, bfk, bfl, yr, ys, bfm, alS, bfn, bfo, cB int32
	var alT, bfp, bfq, bfr, bfs, yt, alU, alV, alW, alX, bft, bfu, bfv, alY, alZ, bfw int32
	var bfx, aO, bfy, bfz, al0, bfA, bfB, bC, bfC, bfD, cC, al1, bfE, bfF, bfG, al2 int32
	var al3, al4, bfH, bfI, bfJ, bfK, yu, al5, al6, al7, al8, bfL, bfM, bfN, al9, ama int32
	var amb, bfO, bfP, bfQ, amc, amd, ame, bfR, yv, bfS, bfT, bfU, bfV, bfW, fo, bfX int32
	var bfY, bfZ, bf0, yw, yx, bf1, bf2, amf, yy, amg, bf3, amh, ami, bf4, bf5, bf6 int32
	var yz, yA, amj, amk, aml, bf7, bf8, yB, bf9, bga, amm, yC, amn, amo, amp, amq int32
	var bgb, bgc, yD, amr, yE, bgd, bge, bgf, yF, ams, amt, g5, g6, amu, amv, yG int32
	var amw, bgg, bgh, bgi, amx, bgj, bgk, bgl, bgm, amy, bgn, bgo, bgp, bgq, yH, amz int32
	var amA, amB, yI, yJ, amC, amD, amE, amF, amG, amH, amI, amJ, g7, g8, g9, ha int32
	var bgr, bgs, bgt, yK, yL, cD, cE, amK, yM, amL, amM, amN, yN, yO, amO, yP int32
	var amP, amQ, amR, yQ, amS, amT, amU, yR, amV, amW, amX, yS, amY, amZ, am0, yT int32
	var am1, am2, am3, yU, am4, am5, am6, yV, am7, am8, am9, yW, ana, anb, anc, yX int32
	var and, ane, anf, yY, ang, anh, ani, yZ, anj, ank, anl, y0, h, i, anm, ann int32
	var ano, anp, y1, anq, anr, ans, y2, ant, anu, anv, y3, anw, anx, anz, y4, anA int32
	var anB, anC, y5, fp, fq, y6, anD, anE, anF, y7, anG, anH, anI, anJ, anK, anL int32
	var anM, anN, anO, anP, anQ, anR, anS, anT, aP, aQ, aR, aS, u, v, C, D int32
	var E, anU, y8, anV, anW, y9, za, anX, zb, zc, zd, ze, zf, zg, anY, anZ int32
	var af, an0, n, o, p, an1, an2, an3, z, A, B, an4, hb, hc, hd, r int32
	var s, t, an5, zh, zi, zj, zk, G, H, I, zl, an6, an7, an8, j, k int32
	var an9, zm, zn, zo, zp, zq, J, K, zr, he, hf, hg, aoa, V, hh, hi int32
	var aob, bgu, bgv, bgw, zs, aoc, aod, aoe, x, y, hj, hk, hl, aof, aT, aU int32
	var zt, c, d, e, f, g, hm, aog, aoh, W, X, bD, Y, bE, hn, aoi int32
	var aoj, ho, aok, aol, aom, aon, hp, aoo, aop, aoq, aor, aos, aot, bgx, aou, bgy int32
	var bgz, zu, aov, hq, bgA, aow, aox, bgB, bgC, bgD, bgE, bgF, bgG, aoy, zv int32
	var bgH, bgI, bgJ, bgK, hr, bgL, bgM, bgN, bgO, bgP, bgQ, bgR, bgS int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aoI, arZ, asg, asz, asR, as1, ayh, ayr, ayB, ayL, ayW, ay6, azg, azq, azB, azL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = azV, az5, aAf, aAp, aAx, aAG, aAP, aAY, aA7, aBv, aBH, aBR, aB1, aCb, aCl, aCv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aCH, aCR, aC5, aDl, aDI, aD4, aEq, aEM, aEW, aFi, aFs, aFU, aGi, aGE, aG0, aHq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aHA, aHW, aH6, aIs, aIO, aIZ, aI9, aJJ, aJ7, aKi, aKs, aKC, aKR, aLg, aLG, aL5
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aMu, aMU, aNj, aNI, aN8, aOx, aOW, aPm, aPL, aQa, aQA, aQZ, aRo, aRy, aRY, aSn
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aSM, aTc, aTB, aT0, aUq, aUP, aVe, aVE, aV3, aWs, aWS, aXh, aXG, aX6, aYv, aYU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aZk, aZJ, aZ8, a0y, a0X, a1m, a1w, a1W, a2l, a2K, a3a, a3z, a3Y, a4o, a4N, a5c
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a5m, a5w, a5W, a6l, a6K, a7a, a7z, a7Y, a8o, a8N, a9c, a9C, a91, baq, baQ, bbf
	_, _, _, _, _, _, _, _, _, _ = bbE, bb4, bct, bcS, bdi, bdA, bdU, bem, beN, bf1
	ag = 0
	aoz = m.G0
	b = aoz - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	aoA = m.G1
	zw = *(*int32)(unsafe.Add(a, uint32(aoA)+uint32(_consts[0])))
	if zw == ag {
		goto kL
	}
	if zw == l0 {
		zv = ag
		goto ac
	}
	aoB = m.G1
	aoC = m.G6
	aoD = *(*int32)(unsafe.Add(a, uint32(aoC)))
	m.Env.PyErr_SetString(m, aoD, aoB+123100)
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
	zB = m.Env.PyImport_AddModuleRef(m, zA+19590)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zA)+uint32(_consts[2]))) = zB
	if zB == 0 {
		goto G
	}
	zC = m.G1
	zD = m.Env.PyImport_AddModuleRef(m, zC+63221)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[3]))) = zD
	if zD == 0 {
		goto G
	}
	zE = 0
	hs = m.G1
	aoE = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[0])))
	aoF = *(*int32)(unsafe.Add(a, uint32(hs)+uint32(_consts[2])))
	aoG = m.Env.PyObject_SetAttrString(m, aoE, hs+95542, aoF)
	a = m.M
	if aoG < zE {
		aT = zE
		aU = bF
		goto n
	}
	aoH = m.G7
	ht = *(*int32)(unsafe.Add(a, uint32(aoH)))
	if ht&-65536 == 51314688 {
		goto ad
	}
	zF = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(ht) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(ht)>>(uint(zF)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	hu = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = hu + 65088
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hu + 54148
	zG = b + 80
	aoI = m.Env.PyOS_snprintf(m, zG, int32(200), hu+72410, b+zF)
	a = m.M
	hv = 0
	aoJ = m.Env.PyErr_WarnEx(m, hv, zG, int32(1))
	a = m.M
	if hv <= aoJ {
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
	aog = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < aog {
		goto H
	}
	aoh = aog + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = aoh
	if aoh != 0 {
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
	aoi = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < aoi {
		goto I
	}
	aoj = aoi + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = aoj
	if aoj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
I:
	ho = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ho == 0 {
		goto J
	}
	aok = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < aok {
		goto J
	}
	aol = aok + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = aol
	if aol != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
J:
	if Y == 0 {
		goto K
	}
	aom = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aom {
		goto K
	}
	aon = aom + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aon
	if aon != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
K:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if hp == 0 {
		goto L
	}
	aoo = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < aoo {
		goto L
	}
	aop = aoo + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = aop
	if aop != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
L:
	if X == 0 {
		goto M
	}
	aoq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aoq {
		goto M
	}
	aor = aoq + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aor
	if aor != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
M:
	if W == 0 {
		goto N
	}
	aos = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aos {
		goto N
	}
	aot = aos + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aot
	if aot != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
N:
	bgx = m.G1
	aou = *(*int32)(unsafe.Add(a, uint32(bgx)+uint32(_consts[0])))
	if aou == 0 {
		goto kO
	}
	bgy = m.G1
	bgz = *(*int32)(unsafe.Add(a, uint32(bgy)+uint32(_consts[1])))
	if bD^1|base.B2i32(bgz == 0) != 0 {
		hq = aou
		goto kP
	}
	zu = m.G1
	Fn4106(m, zu+65083, bE, zu+3479)
	a = m.M
	aov = *(*int32)(unsafe.Add(a, uint32(zu)+uint32(_consts[0])))
	if aov == 0 {
		goto o
	}
	hq = aov
kP:
	bgA = m.G1
	*(*int32)(unsafe.Add(a, uint32(bgA)+uint32(_consts[0]))) = 0
	aow = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < aow {
		goto o
	}
	aox = aow + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = aox
	if aox != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
o:
	bgF = m.G1
	bgG = *(*int32)(unsafe.Add(a, uint32(bgF)+uint32(_consts[0])))
	if bgG != 0 {
		goto kQ
	}
	aoy = -1
kR:
	zv = aoy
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
	aoK = m.G1
	zH = m.Env.PyTuple_New(m, hx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aoK)+uint32(_consts[4]))) = zH
	if zH == hx {
		aT = hx
		aU = bF
		goto n
	}
	hy = 0
	zI = m.G1
	zJ = m.Env.PyBytes_FromStringAndSize(m, zI+124857, hy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[5]))) = zJ
	if zJ == hy {
		aT = hy
		aU = bF
		goto n
	}
	hz = 0
	zK = m.G1
	zL = m.Env.PyUnicode_FromStringAndSize(m, zK+124857, hz)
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
	aoL = m.G1
	aoM = int32(*(*uint8)(unsafe.Add(a, uint32(aoL+316448+hB))))
	bG = zN
	fs = aoM | 65280
	aV = hB + 1
kT:
	if fs&1 == 0 {
		goto kU
	}
	aoN = m.G1
	aoO = int32(*(*uint8)(unsafe.Add(a, uint32(aoN+316448+aV))))
	*(*uint8)(unsafe.Add(a, uint32(cF+bG))) = uint8(aoO)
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
	aoS = m.G1
	aoT = int32(*(*uint16)(unsafe.Add(a, uint32(aoS+312928+fw))))
	zS = aoT & 511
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
	aoU = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fy = aoU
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
	aoP = m.G1
	zQ = aoP + 316448 + aV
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
	aoQ = m.G1
	aoR = int32(*(*uint8)(unsafe.Add(a, uint32(aoQ+316448+aV+2))))
	hD = aV + 3
	ft = aoR
	hE = cG<<7&16256 + hC
	goto af
w:
	aof = 0
	c = hj
	d = hk
	e = aof
	f = aof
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
	aU = aoe
	goto n
kX:
	bgu = m.G1
	bgv = m.G6
	bgw = *(*int32)(unsafe.Add(a, uint32(bgv)))
	m.Env.PyErr_SetString(m, bgw, bgu+71391)
	a = m.M
	zs = 1
	aoc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aoc {
		x = zs
		y = 0
		goto g
	}
	aod = aoc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aod
	if aod != 0 {
		x = zs
		y = 0
		goto g
	}
	aoe = zs
	goto ag
k2:
	hJ = zW
	fz = -776
k3:
	zY = m.G1
	aoW = int32(*(*uint16)(unsafe.Add(a, uint32(zY+315664+fz+776))))
	zZ = aoW & 1023
	z0 = m.Env.PyBytes_FromStringAndSize(m, cF+hJ, zZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(zY+979108+fz)+uint32(_consts[7]))) = z0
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
	aoe = hK
	goto ag
kZ:
	aoV = m.G1
	*(*int32)(unsafe.Add(a, uint32(aoV+979108+fw+748))) = fy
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
	aoX = m.G1
	aoY = *(*int32)(unsafe.Add(a, uint32(aoX+979108+hL)))
	aoZ = m.Env.PyObject_Hash(m, aoY)
	a = m.M
	if aoZ == -1 {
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
	hM = z7 + 328058
	hN = z7 + 327968
k7:
	if 9 < uint32(bH) {
		goto k8
	}
	ao0 = m.G1
	bgH = int64(*(*int8)(unsafe.Add(a, uint32(ao0+328067+bH))))
	hr = bgH
O:
	ao2 = m.G1
	z8 = m.Env.PyLong_FromLongLong(m, hr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao2+979108+fA)+uint32(_consts[8]))) = z8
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
	ao3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao3 != 0 {
		V = fB
		goto l
	}
	Aa = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if Aa == 0 {
		goto x
	}
	ao4 = m.G1
	cH = m.Env.PyUnicode_FromStringAndSize(m, ao4+104752, int32(9))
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
	ao5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(ao5)+uint32(_consts[9]))) = Ad
k9:
	ao8 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = ao8
	Ah = 1
	cJ = m.Env.PyTuple_Pack(m, Ah, b)
	a = m.M
	if cJ == 0 {
		goto la
	}
	Ai = m.G1
	Aj = Fn4093(m, 0, Ai+827288, cJ)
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
	ao9 = m.G1
	apa = *(*int32)(unsafe.Add(a, uint32(ao9)+uint32(_consts[10])))
	Am = apa
lb:
	if Am != 0 {
		goto ld
	}
la:
	apb = m.Env.PyErr_Occurred(m)
	a = m.M
	if apb != 0 {
		hh = fB
		hi = Ah
		goto P
	}
ld:
	apc = m.Env.PyErr_Occurred(m)
	a = m.M
	if apc != 0 {
		V = fB
		goto l
	}
	hO = m.G1
	An = 0
	apd = *(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[10])))
	Ao = Fn4093(m, apd, hO+827368, An)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hO)+uint32(_consts[11]))) = Ao
	if Ao != 0 {
		goto le
	}
	ape = m.Env.PyErr_Occurred(m)
	a = m.M
	if ape != 0 {
		V = An
		goto l
	}
le:
	apf = m.G1
	apg = *(*int32)(unsafe.Add(a, uint32(apf)+uint32(_consts[12])))
	if apg == 0 {
		goto lf
	}
	Ap = 0
	hP = m.G1
	aph = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[0])))
	api = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[13])))
	apj = *(*int32)(unsafe.Add(a, uint32(hP)+uint32(_consts[14])))
	apk = m.Env.PyObject_SetAttr(m, aph, api, apj)
	a = m.M
	if apk < Ap {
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
	aob = 0
	c = hh
	d = hi
	e = aob
	f = aob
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
		bgI = int64(*(*int16)(unsafe.Add(a, uint32(hM))))
		hr = bgI
		goto O
	}
	if !(17 < uint32(bH)) {
		ao1 = m.G1
		bgJ = int64(*(*int32)(unsafe.Add(a, uint32(ao1+328096+fA+24))))
		hr = bgJ
		goto O
	}
	bgK = *(*int64)(unsafe.Add(a, uint32(hN)))
	hr = bgK
	goto O
l:
	hh = V
	hi = 1
	goto P
x:
	Ag = 1
	ao6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(ao6)+uint32(_consts[9]))) = Ag
	ao7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao7 != 0 {
		hh = fB
		hi = Ag
		goto P
	}
	goto k9
lg:
	apl = m.G1
	apm = m.Env.PyDict_GetItemString(m, hQ, apl+65088)
	a = m.M
	if apm != 0 {
		goto lh
	}
	Aq = 0
	Ar = m.G1
	apn = *(*int32)(unsafe.Add(a, uint32(Ar)+uint32(_consts[0])))
	apo = m.Env.PyDict_SetItemString(m, hQ, Ar+65088, apn)
	a = m.M
	if apo < Aq {
		V = Aq
		goto l
	}
lh:
	As = 0
	app = Fn4094(m)
	a = m.M
	if app < As {
		V = As
		goto l
	}
	At = 0
	apq = Fn4095(m)
	a = m.M
	if apq < At {
		V = At
		goto l
	}
	Au = 0
	apr = Fn4096(m)
	a = m.M
	if apr < Au {
		V = Au
		goto l
	}
	Av = 0
	aps = Fn4097(m)
	a = m.M
	if aps < Av {
		V = Av
		goto l
	}
	fC = 0
	apt = Fn4098(m)
	a = m.M
	if apt < fC {
		V = fC
		goto l
	}
	Aw = m.G1
	apu = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = apu
	fD = 1
	apv = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[16])))
	fE = Fn4099(m, apv, b+80, fD)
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
	apw = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(apw)+uint32(_consts[15])))
	hS = Fn4100(m, fE, Ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hS
	if hS == 0 {
		hj = fC
		hk = hR
		hl = fD
		goto w
	}
	fF = 0
	apx = m.G1
	apy = *(*int32)(unsafe.Add(a, uint32(apx)+uint32(_consts[1])))
	apz = m.Env.PyDict_SetItem(m, apy, Ax, hS)
	a = m.M
	if apz < fF {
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
	apA = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = apA
	P = 1
	apB = *(*int32)(unsafe.Add(a, uint32(AC)+uint32(_consts[18])))
	fG = Fn4099(m, apB, b+80, P)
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
	aoa = 0
	c = he
	d = hf
	e = aoa
	f = aoa
	g = hg
	goto a
li:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fG
	apC = m.G1
	AD = *(*int32)(unsafe.Add(a, uint32(apC)+uint32(_consts[17])))
	hW = Fn4100(m, fG, AD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hW
	if hW == 0 {
		goto am
	}
	apD = m.G1
	apE = *(*int32)(unsafe.Add(a, uint32(apD)+uint32(_consts[1])))
	apF = m.Env.PyDict_SetItem(m, apE, AD, hW)
	a = m.M
	if apF < 0 {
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
	apG = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = apG
	apH = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = apH
	apI = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = apI
	apJ = *(*int32)(unsafe.Add(a, uint32(fH)+uint32(_consts[18])))
	fI = Fn4099(m, apJ, b+80, 3)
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
	h0 = Fn4100(m, fI, AL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h0
	if h0 == 0 {
		x = aW
		y = P
		goto g
	}
	apK = m.G1
	apL = *(*int32)(unsafe.Add(a, uint32(apK)+uint32(_consts[1])))
	apM = m.Env.PyDict_SetItem(m, apL, AL, h0)
	a = m.M
	if apM < 0 {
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
	apN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h2 = Fn4100(m, apN, AJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h2
	if h2 == AO {
		x = aW
		y = P
		goto g
	}
	apO = m.G1
	apP = *(*int32)(unsafe.Add(a, uint32(apO)+uint32(_consts[1])))
	apQ = m.Env.PyDict_SetItem(m, apP, AJ, h2)
	a = m.M
	if apQ < 0 {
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
	apR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	h4 = Fn4100(m, apR, AK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h4
	if h4 == AR {
		x = aW
		y = P
		goto g
	}
	fJ = 0
	apS = m.G1
	apT = *(*int32)(unsafe.Add(a, uint32(apS)+uint32(_consts[1])))
	apU = m.Env.PyDict_SetItem(m, apT, AK, h4)
	a = m.M
	if apU < fJ {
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
	apV = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = apV
	fK = 1
	apW = *(*int32)(unsafe.Add(a, uint32(AX)+uint32(_consts[23])))
	fL = Fn4099(m, apW, b+80, fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fL
	h7 = 28
	if fL == AW {
		J = h7
		K = fK
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fL
	apX = m.G1
	AY = *(*int32)(unsafe.Add(a, uint32(apX)+uint32(_consts[22])))
	h8 = Fn4100(m, fL, AY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h8
	if h8 == 0 {
		x = h7
		y = fK
		goto g
	}
	fM = 0
	apY = m.G1
	apZ = *(*int32)(unsafe.Add(a, uint32(apY)+uint32(_consts[1])))
	ap0 = m.Env.PyDict_SetItem(m, apZ, AY, h8)
	a = m.M
	if ap0 < fM {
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
	ap1 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap1
	cK = 1
	ap2 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[25])))
	fN = Fn4099(m, ap2, b+80, cK)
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
	ap3 = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(ap3)+uint32(_consts[24])))
	ic = Fn4100(m, fN, A4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ic
	if ic == 0 {
		goto av
	}
	ap4 = m.G1
	ap5 = *(*int32)(unsafe.Add(a, uint32(ap4)+uint32(_consts[1])))
	ap6 = m.Env.PyDict_SetItem(m, ap5, A4, ic)
	a = m.M
	if ap6 < 0 {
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
	ap7 = m.G1
	ap8 = *(*int32)(unsafe.Add(a, uint32(ap7)+uint32(_consts[26])))
	fP = Fn4099(m, ap8, fO, fO)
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
	ap9 = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[1])))
	aqa = *(*int32)(unsafe.Add(a, uint32(Ba)+uint32(_consts[26])))
	aqb = m.Env.PyDict_SetItem(m, ap9, aqa, fP)
	a = m.M
	if aqb < fQ {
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
	aqc = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aqc
	Z = 1
	aqd = *(*int32)(unsafe.Add(a, uint32(Bd)+uint32(_consts[26])))
	fR = Fn4099(m, aqd, b+80, Z)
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
	aqe = m.G1
	Be = *(*int32)(unsafe.Add(a, uint32(aqe)+uint32(_consts[27])))
	ii = Fn4100(m, fR, Be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ii
	if ii == 0 {
		goto az
	}
	aqf = m.G1
	aqg = *(*int32)(unsafe.Add(a, uint32(aqf)+uint32(_consts[1])))
	aqh = m.Env.PyDict_SetItem(m, aqg, Be, ii)
	a = m.M
	if aqh < 0 {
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
	aqi = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aqi
	aqj = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aqj
	aqk = *(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[30])))
	fS = Fn4099(m, aqk, b+80, 2)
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
	in = Fn4100(m, fS, Bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = in
	if in == 0 {
		goto z
	}
	aql = m.G1
	aqm = *(*int32)(unsafe.Add(a, uint32(aql)+uint32(_consts[1])))
	aqn = m.Env.PyDict_SetItem(m, aqm, Bl, in)
	a = m.M
	if aqn < 0 {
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
	aqo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ip = Fn4100(m, aqo, Bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ip
	if ip == Bo {
		goto z
	}
	aqp = m.G1
	aqq = *(*int32)(unsafe.Add(a, uint32(aqp)+uint32(_consts[1])))
	aqr = m.Env.PyDict_SetItem(m, aqq, Bk, ip)
	a = m.M
	if aqr < 0 {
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
	aqs = m.G1
	aqt = *(*int32)(unsafe.Add(a, uint32(aqs)+uint32(_consts[31])))
	fU = Fn4099(m, aqt, fT, fT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fU
	if fU == fT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fU
	Bt = m.G1
	aqu = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[1])))
	aqv = *(*int32)(unsafe.Add(a, uint32(Bt)+uint32(_consts[31])))
	aqw = m.Env.PyDict_SetItem(m, aqu, aqv, fU)
	a = m.M
	if aqw < 0 {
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
	aqx = m.G1
	aqy = *(*int32)(unsafe.Add(a, uint32(aqx)+uint32(_consts[32])))
	fW = Fn4099(m, aqy, fV, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = fW
	if fW == fV {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fW
	Bw = m.G1
	aqz = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[1])))
	aqA = *(*int32)(unsafe.Add(a, uint32(Bw)+uint32(_consts[32])))
	aqB = m.Env.PyDict_SetItem(m, aqz, aqA, fW)
	a = m.M
	if aqB < 0 {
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
	aqC = m.G1
	aqD = *(*int32)(unsafe.Add(a, uint32(aqC)+uint32(_consts[33])))
	fY = Fn4099(m, aqD, fX, fX)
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
	aqE = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[1])))
	aqF = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[33])))
	aqG = m.Env.PyDict_SetItem(m, aqE, aqF, fY)
	a = m.M
	if aqG < fZ {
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
	aqH = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aqH
	aqI = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aqI
	aqJ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aqJ
	aqK = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aqK
	aqL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aqL
	bgL = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bgL
	aqM = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aqM
	aqN = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aqN
	iv = Fn4101(m, b+80, 9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iv
	if iv != 0 {
		goto lm
	}
	j = BD
	k = 37
c:
	an9 = 0
	W = j
	X = an9
	bD = 1
	Y = an9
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
	aqO = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[1])))
	aqP = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[42])))
	aqQ = m.Env.PyDict_SetItem(m, aqO, aqP, iv)
	a = m.M
	if BE <= aqQ {
		goto ln
	}
	z = BE
	A = 37
	B = 1
h:
	an4 = 0
	c = z
	d = A
	e = an4
	f = an4
	g = B
	goto a
aK:
	an8 = 0
	c = an7
	d = 53
	e = an8
	f = an8
	g = bI
	goto a
Q:
	an6 = 0
	c = zl
	d = 71
	e = an6
	f = an6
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
	an5 = 0
	c = r
	d = s
	e = an5
	f = an5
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
	Fn4102(m, cL, b+76, b+64, b+60)
	a = m.M
	BJ = m.G1
	aqR = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aqR
	ix = 41
	aqS = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[44])))
	iy = Fn4099(m, aqS, b+80, 1)
	a = m.M
	if iy == BI {
		aX = ix
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iy
	aqT = m.G1
	BK = *(*int32)(unsafe.Add(a, uint32(aqT)+uint32(_consts[43])))
	iz = Fn4100(m, iy, BK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iz
	if iz == 0 {
		aX = ix
		goto s
	}
	aqU = m.G1
	aqV = *(*int32)(unsafe.Add(a, uint32(aqU)+uint32(_consts[1])))
	aqW = m.Env.PyDict_SetItem(m, aqV, BK, iz)
	a = m.M
	if aqW < 0 {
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
	aqX = m.G1
	aqY = *(*int32)(unsafe.Add(a, uint32(aqX)+uint32(_consts[42])))
	iC = Fn4103(m, aqY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iC
	BQ = 42
	if iC == BP {
		aX = BQ
		goto s
	}
	aqZ = m.G1
	aq0 = *(*int32)(unsafe.Add(a, uint32(aqZ)+uint32(_consts[43])))
	aq1 = Fn4104(m, iC, aq0)
	a = m.M
	if aq1 == -1 {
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
	aq2 = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[1])))
	aq3 = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[45])))
	BU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = BU
	aq4 = m.G18
	aq5 = m.Env.PyDict_SetItem(m, aq2, aq3, aq4)
	a = m.M
	if BU <= aq5 {
		goto lo
	}
	aX = 43
s:
	aq6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4091(m, aq6)
	a = m.M
	BV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = BV
	aq7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4091(m, aq7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = BV
	aq8 = m.G3
	aq9 = *(*int32)(unsafe.Add(a, uint32(aq8)))
	ara = Fn4105(m, cL, aq9)
	a = m.M
	if ara != 0 {
		goto lp
	}
	BW = aX
lq:
	arf = *(*int32)(unsafe.Add(a, uint32(b)+76))
	arg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	arh = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4108(m, cL, arf, arg, arh)
	a = m.M
	z = 0
	A = BW
	B = 1
	goto h
aP:
	arr = m.G1
	bgM = *(*int64)(unsafe.Add(a, uint32(arr)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bgM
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
	arl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4091(m, arl)
	a = m.M
	iF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = iF
	arm = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4091(m, arm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iF
	arn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4091(m, arn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iF
	aro = *(*int32)(unsafe.Add(a, uint32(b)+76))
	arp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	arq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4108(m, cL, aro, arp, arq)
	a = m.M
	goto aP
lo:
	ari = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4091(m, ari)
	a = m.M
	iE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = iE
	arj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn4091(m, arj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iE
	ark = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4091(m, ark)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = iE
	goto aP
lp:
	f0 = m.G1
	Fn4106(m, f0+65088, aX, f0+3479)
	a = m.M
	Fn4107(m, cL, b+72, b+68, b+56)
	a = m.M
	arb = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[1])))
	arc = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[45])))
	ard = m.G17
	are = m.Env.PyDict_SetItem(m, arb, arc, ard)
	a = m.M
	if 0 <= are {
		goto ls
	}
	BW = 45
	goto lq
lr:
	BY = m.G1
	ars = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[1])))
	art = *(*int32)(unsafe.Add(a, uint32(BY)+uint32(_consts[47])))
	aru = m.Env.PyDict_SetItem(m, ars, art, iG)
	a = m.M
	if aru < 0 {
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
	arv = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[1])))
	arw = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[48])))
	arx = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[49])))
	ary = m.Env.PyDict_SetItem(m, arv, arw, arx)
	a = m.M
	if !(f1 <= ary) {
		z = f1
		A = 52
		B = bI
		goto h
	}
	f2 = m.G1
	bgN = *(*int64)(unsafe.Add(a, uint32(f2)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bgN
	bgO = *(*int64)(unsafe.Add(a, uint32(f2)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bgO
	bgP = *(*int64)(unsafe.Add(a, uint32(f2)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bgP
	bgQ = *(*int64)(unsafe.Add(a, uint32(f2)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bgQ
	iJ = Fn4101(m, b+80, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iJ
	if iJ == 0 {
		an7 = f1
		goto aK
	}
	B1 = m.G1
	arz = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[1])))
	arA = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[54])))
	arB = m.Env.PyDict_SetItem(m, arz, arA, iJ)
	a = m.M
	if !(0 <= arB) {
		an7 = 0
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
	arC = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[1])))
	arD = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[55])))
	arE = *(*int32)(unsafe.Add(a, uint32(iM)+uint32(_consts[56])))
	arF = m.Env.PyDict_SetItem(m, arC, arD, arE)
	a = m.M
	if !(iL <= arF) {
		z = iL
		A = 64
		B = bI
		goto h
	}
	iN = 0
	iO = m.G1
	arG = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[1])))
	arH = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[57])))
	arI = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[56])))
	arJ = m.Env.PyDict_SetItem(m, arG, arH, arI)
	a = m.M
	if !(iN <= arJ) {
		z = iN
		A = 69
		B = bI
		goto h
	}
	arK = m.G22
	arL = *(*int32)(unsafe.Add(a, uint32(arK)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = arL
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
	arM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	B6 = arM
lt:
	B7 = Fn4109(m, B6)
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
	arN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iQ = Fn4110(m, arN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iQ
	if iQ == 0 {
		zl = 0
		goto Q
	}
	iR = m.G1
	arO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ca = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[34])))
	arP = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[58])))
	arQ = *(*int32)(unsafe.Add(a, uint32(iR)+uint32(_consts[59])))
	aY = Fn4111(m, iQ, arO, Ca, Ca, arP, arQ)
	a = m.M
	if aY == 0 {
		zl = 0
		goto Q
	}
	arR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if arR == iS {
		f3 = iS
		goto lu
	}
	arS = m.G1
	arT = m.Env.PyDict_SetItemString(m, aY, arS+96495, iS)
	a = m.M
	if arT < 0 {
		goto R
	}
	arU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f3 = arU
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
	arV = m.G1
	arW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	arX = *(*int32)(unsafe.Add(a, uint32(arV)+uint32(_consts[34])))
	arY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	iT = Fn4112(m, arW, arX, arY, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = iT
	if iT == Cd {
		goto R
	}
	arZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iT)
	a = m.M
	Ce = m.G1
	ar0 = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[1])))
	ar1 = *(*int32)(unsafe.Add(a, uint32(Ce)+uint32(_consts[34])))
	ar2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ar3 = m.Env.PyDict_SetItem(m, ar0, ar1, ar2)
	a = m.M
	if ar3 < 0 {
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
	ar4 = m.G1
	ar5 = *(*int32)(unsafe.Add(a, uint32(ar4)+uint32(_consts[34])))
	iX = Fn4103(m, ar5)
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
	ar6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ct = ar6
lv:
	i1 = 0
	N = Fn4109(m, Ct)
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
	i3 = Fn4110(m, N)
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
	ar7 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[58])))
	ar8 = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[60])))
	i5 = Fn4111(m, i3, N, Cx, Cx, ar7, ar8)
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
	ar9 = m.G1
	asa = m.Env.PyDict_SetItemString(m, i5, ar9+96495, i6)
	a = m.M
	if 0 <= asa {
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
	asc = m.G1
	asd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ase = *(*int32)(unsafe.Add(a, uint32(asc)+uint32(_consts[35])))
	asf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i7 = Fn4112(m, asd, ase, N, asf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i7
	if i7 == CA {
		hb = f5
		hc = cM
		hd = N
		goto A
	}
	asg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i7)
	a = m.M
	CB = m.G1
	ash = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[1])))
	asi = *(*int32)(unsafe.Add(a, uint32(CB)+uint32(_consts[35])))
	asj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ask = m.Env.PyDict_SetItem(m, ash, asi, asj)
	a = m.M
	if ask < 0 {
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
	asl = m.G1
	asm = *(*int32)(unsafe.Add(a, uint32(asl)+uint32(_consts[34])))
	bK = Fn4103(m, asm)
	a = m.M
	if bK != 0 {
		goto lx
	}
	z = CI
	A = 82
	B = cM
	goto h
lw:
	asb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f6 = asb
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
	CR = Fn4109(m, aZ)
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
	asn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Q = Fn4110(m, asn)
	a = m.M
	if Q == 0 {
		r = 0
		s = f8
		t = f7
		goto e
	}
	jb = m.G1
	aso = *(*int32)(unsafe.Add(a, uint32(b)+56))
	CU = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[36])))
	asp = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[58])))
	asq = *(*int32)(unsafe.Add(a, uint32(jb)+uint32(_consts[61])))
	jc = Fn4111(m, Q, aso, CU, CU, asp, asq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jc
	if jc == 0 {
		hb = f8
		hc = f7
		hd = Q
		goto A
	}
	asr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	jd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if asr == jd {
		f9 = jd
		goto lz
	}
	ass = m.G1
	ast = m.Env.PyDict_SetItemString(m, jc, ass+96495, jd)
	a = m.M
	if ast < 0 {
		hb = f8
		hc = f7
		hd = Q
		goto A
	}
	asu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f9 = asu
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
	asv = m.G1
	asw = *(*int32)(unsafe.Add(a, uint32(asv)+uint32(_consts[36])))
	asx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	asy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	je = Fn4112(m, Q, asw, asx, asy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = je
	if je == 0 {
		G = CX
		H = Q
		I = 82
		goto k
	}
	asz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, je)
	a = m.M
	CY = 0
	CZ = m.G1
	asA = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[1])))
	asB = *(*int32)(unsafe.Add(a, uint32(CZ)+uint32(_consts[36])))
	asC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	asD = m.Env.PyDict_SetItem(m, asA, asB, asC)
	a = m.M
	if !(CY <= asD) {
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
	asE = m.G22
	asF = *(*int32)(unsafe.Add(a, uint32(asE)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = asF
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
	Da = Fn4109(m, aa)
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
	asG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	R = Fn4110(m, asG)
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
	asH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Df = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[62])))
	asI = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[58])))
	jk = Fn4111(m, R, asH, Df, Df, asI, De)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jk
	if jk == 0 {
		G = De
		H = R
		I = 95
		goto k
	}
	asJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	jl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if asJ == jl {
		gc = jl
		goto be
	}
	Dg = 0
	asK = m.G1
	asL = m.Env.PyDict_SetItemString(m, jk, asK+96495, jl)
	a = m.M
	if Dg <= asL {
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
	asN = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[63])))
	asO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[58])))
	asP = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[1])))
	asQ = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[64])))
	jm = Fn4113(m, cN+825224, asN, asO, asP, asQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jm
	q = 1
	if jm == Dj {
		goto bg
	}
	asR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jm)
	a = m.M
	jn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	asS = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	asT = m.G16
	asU = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(asU)+uint32(_consts[65])))
	Dl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if asS != asT {
		goto lC
	}
	asV = m.Env.PyDict_SetItem(m, jn, Dk, Dl)
	a = m.M
	Dm = asV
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
	asX = m.G1
	asY = *(*int32)(unsafe.Add(a, uint32(asX)+uint32(_consts[62])))
	asZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	as0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	jp = Fn4112(m, R, asY, asZ, as0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = jp
	if jp == Dp {
		goto bi
	}
	as1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jp)
	a = m.M
	Dq = m.G1
	as2 = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[1])))
	as3 = *(*int32)(unsafe.Add(a, uint32(Dq)+uint32(_consts[62])))
	as4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	as5 = m.Env.PyDict_SetItem(m, as2, as3, as4)
	a = m.M
	if as5 < 0 {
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
	as6 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[1])))
	as7 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[66])))
	as8 = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[67])))
	as9 = m.Env.PyDict_SetItem(m, as6, as7, as8)
	a = m.M
	if jt <= as9 {
		goto lE
	}
	z = jt
	A = 103
	B = q
	goto h
lB:
	asM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	gc = asM
	goto be
bg:
	an3 = 0
	c = R
	d = 96
	e = an3
	f = an3
	g = q
	goto a
lC:
	asW = m.Env.PyObject_SetItem(m, jn, Dk, Dl)
	a = m.M
	Dm = asW
	goto lD
bi:
	an2 = 0
	c = R
	d = 95
	e = an2
	f = an2
	g = q
	goto a
lE:
	Dz = 0
	jv = m.G1
	ata = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[1])))
	atb = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[68])))
	atc = *(*int32)(unsafe.Add(a, uint32(jv)+uint32(_consts[69])))
	atd = m.Env.PyDict_SetItem(m, ata, atb, atc)
	a = m.M
	if !(Dz <= atd) {
		z = Dz
		A = 104
		B = q
		goto h
	}
	DA = 0
	jw = m.G1
	ate = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[1])))
	atf = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[70])))
	atg = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[71])))
	ath = m.Env.PyDict_SetItem(m, ate, atf, atg)
	a = m.M
	if !(DA <= ath) {
		z = DA
		A = 105
		B = q
		goto h
	}
	DB = 0
	jx = m.G1
	ati = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[1])))
	atj = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[72])))
	atk = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[73])))
	atl = m.Env.PyDict_SetItem(m, ati, atj, atk)
	a = m.M
	if !(DB <= atl) {
		z = DB
		A = 106
		B = q
		goto h
	}
	DC = 0
	jy = m.G1
	atm = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[1])))
	atn = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[74])))
	ato = *(*int32)(unsafe.Add(a, uint32(jy)+uint32(_consts[75])))
	atp = m.Env.PyDict_SetItem(m, atm, atn, ato)
	a = m.M
	if !(DC <= atp) {
		z = DC
		A = 107
		B = q
		goto h
	}
	DD = 0
	jz = m.G1
	atq = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[1])))
	atr = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[76])))
	ats = *(*int32)(unsafe.Add(a, uint32(jz)+uint32(_consts[77])))
	att = m.Env.PyDict_SetItem(m, atq, atr, ats)
	a = m.M
	if !(DD <= att) {
		z = DD
		A = 108
		B = q
		goto h
	}
	DE = 0
	jA = m.G1
	atu = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[1])))
	atv = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[78])))
	atw = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[79])))
	atx = m.Env.PyDict_SetItem(m, atu, atv, atw)
	a = m.M
	if !(DE <= atx) {
		z = DE
		A = 109
		B = q
		goto h
	}
	DF = 0
	jB = m.G1
	aty = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[1])))
	atz = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[80])))
	atA = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[81])))
	atB = m.Env.PyDict_SetItem(m, aty, atz, atA)
	a = m.M
	if !(DF <= atB) {
		z = DF
		A = 110
		B = q
		goto h
	}
	DG = 0
	jC = m.G1
	atC = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[1])))
	atD = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[82])))
	atE = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[83])))
	atF = m.Env.PyDict_SetItem(m, atC, atD, atE)
	a = m.M
	if !(DG <= atF) {
		z = DG
		A = 111
		B = q
		goto h
	}
	DH = 0
	jD = m.G1
	atG = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[1])))
	atH = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[84])))
	atI = *(*int32)(unsafe.Add(a, uint32(jD)+uint32(_consts[85])))
	atJ = m.Env.PyDict_SetItem(m, atG, atH, atI)
	a = m.M
	if !(DH <= atJ) {
		z = DH
		A = 112
		B = q
		goto h
	}
	DI = 0
	jE = m.G1
	atK = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[1])))
	atL = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[86])))
	atM = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[87])))
	atN = m.Env.PyDict_SetItem(m, atK, atL, atM)
	a = m.M
	if !(DI <= atN) {
		z = DI
		A = 113
		B = q
		goto h
	}
	DJ = 0
	jF = m.G1
	atO = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[1])))
	atP = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[88])))
	atQ = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[89])))
	atR = m.Env.PyDict_SetItem(m, atO, atP, atQ)
	a = m.M
	if !(DJ <= atR) {
		z = DJ
		A = 114
		B = q
		goto h
	}
	DK = 0
	jG = m.G1
	atS = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[1])))
	atT = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[90])))
	atU = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[91])))
	atV = m.Env.PyDict_SetItem(m, atS, atT, atU)
	a = m.M
	if DK <= atV {
		goto lF
	}
	n = 115
	o = DK
	p = q
d:
	an1 = 0
	c = an1
	d = n
	e = o
	f = an1
	g = p
	goto a
lF:
	DL = 0
	jH = m.G1
	atW = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[1])))
	atX = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[92])))
	atY = *(*int32)(unsafe.Add(a, uint32(jH)+uint32(_consts[93])))
	atZ = m.Env.PyDict_SetItem(m, atW, atX, atY)
	a = m.M
	if !(DL <= atZ) {
		n = 116
		o = DL
		p = q
		goto d
	}
	DM = 0
	jI = m.G1
	at0 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[1])))
	at1 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[94])))
	at2 = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[95])))
	at3 = m.Env.PyDict_SetItem(m, at0, at1, at2)
	a = m.M
	if !(DM <= at3) {
		n = 117
		o = DM
		p = q
		goto d
	}
	DN = 0
	jJ = m.G1
	at4 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[1])))
	at5 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[96])))
	at6 = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[97])))
	at7 = m.Env.PyDict_SetItem(m, at4, at5, at6)
	a = m.M
	if !(DN <= at7) {
		n = 118
		o = DN
		p = q
		goto d
	}
	DO = 0
	jK = m.G1
	at8 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[1])))
	at9 = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[98])))
	aua = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[99])))
	aub = m.Env.PyDict_SetItem(m, at8, at9, aua)
	a = m.M
	if !(DO <= aub) {
		n = 119
		o = DO
		p = q
		goto d
	}
	DP = 0
	jL = m.G1
	auc = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[1])))
	aud = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[100])))
	aue = *(*int32)(unsafe.Add(a, uint32(jL)+uint32(_consts[101])))
	auf = m.Env.PyDict_SetItem(m, auc, aud, aue)
	a = m.M
	if !(DP <= auf) {
		n = 120
		o = DP
		p = q
		goto d
	}
	DQ = 0
	jM = m.G1
	aug = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[1])))
	auh = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[102])))
	aui = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[103])))
	auj = m.Env.PyDict_SetItem(m, aug, auh, aui)
	a = m.M
	if !(DQ <= auj) {
		n = 121
		o = DQ
		p = q
		goto d
	}
	DR = 0
	jN = m.G1
	auk = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[1])))
	aul = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[104])))
	aum = *(*int32)(unsafe.Add(a, uint32(jN)+uint32(_consts[105])))
	aun = m.Env.PyDict_SetItem(m, auk, aul, aum)
	a = m.M
	if !(DR <= aun) {
		n = 122
		o = DR
		p = q
		goto d
	}
	DS = 0
	jO = m.G1
	auo = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[1])))
	aup = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[106])))
	auq = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[107])))
	aur = m.Env.PyDict_SetItem(m, auo, aup, auq)
	a = m.M
	if !(DS <= aur) {
		n = 123
		o = DS
		p = q
		goto d
	}
	DT = 0
	jP = m.G1
	aus = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[1])))
	aut = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[108])))
	auu = *(*int32)(unsafe.Add(a, uint32(jP)+uint32(_consts[109])))
	auv = m.Env.PyDict_SetItem(m, aus, aut, auu)
	a = m.M
	if !(DT <= auv) {
		n = 124
		o = DT
		p = q
		goto d
	}
	DU = 0
	jQ = m.G1
	auw = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[1])))
	aux = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[110])))
	auy = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[111])))
	auz = m.Env.PyDict_SetItem(m, auw, aux, auy)
	a = m.M
	if !(DU <= auz) {
		n = 125
		o = DU
		p = q
		goto d
	}
	DV = 0
	jR = m.G1
	auA = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[1])))
	auB = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[112])))
	auC = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[113])))
	auD = m.Env.PyDict_SetItem(m, auA, auB, auC)
	a = m.M
	if !(DV <= auD) {
		n = 126
		o = DV
		p = q
		goto d
	}
	DW = 0
	jS = m.G1
	auE = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[1])))
	auF = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[114])))
	auG = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[115])))
	auH = m.Env.PyDict_SetItem(m, auE, auF, auG)
	a = m.M
	if !(DW <= auH) {
		n = 127
		o = DW
		p = q
		goto d
	}
	DX = 0
	jT = m.G1
	auI = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[1])))
	auJ = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[116])))
	auK = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[117])))
	auL = m.Env.PyDict_SetItem(m, auI, auJ, auK)
	a = m.M
	if !(DX <= auL) {
		n = 128
		o = DX
		p = q
		goto d
	}
	DY = 0
	jU = m.G1
	auM = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[1])))
	auN = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[118])))
	auO = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[119])))
	auP = m.Env.PyDict_SetItem(m, auM, auN, auO)
	a = m.M
	if !(DY <= auP) {
		n = 129
		o = DY
		p = q
		goto d
	}
	DZ = 0
	jV = m.G1
	auQ = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[1])))
	auR = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[120])))
	auS = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[121])))
	auT = m.Env.PyDict_SetItem(m, auQ, auR, auS)
	a = m.M
	if !(DZ <= auT) {
		n = 130
		o = DZ
		p = q
		goto d
	}
	D0 = 0
	jW = m.G1
	auU = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[1])))
	auV = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[122])))
	auW = *(*int32)(unsafe.Add(a, uint32(jW)+uint32(_consts[123])))
	auX = m.Env.PyDict_SetItem(m, auU, auV, auW)
	a = m.M
	if !(D0 <= auX) {
		n = 131
		o = D0
		p = q
		goto d
	}
	D1 = 0
	jX = m.G1
	auY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[1])))
	auZ = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[124])))
	au0 = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[125])))
	au1 = m.Env.PyDict_SetItem(m, auY, auZ, au0)
	a = m.M
	if !(D1 <= au1) {
		n = 132
		o = D1
		p = q
		goto d
	}
	D2 = 0
	jY = m.G1
	au2 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[1])))
	au3 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[126])))
	au4 = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[127])))
	au5 = m.Env.PyDict_SetItem(m, au2, au3, au4)
	a = m.M
	if !(D2 <= au5) {
		n = 133
		o = D2
		p = q
		goto d
	}
	D3 = 0
	jZ = m.G1
	au6 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[1])))
	au7 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[128])))
	au8 = *(*int32)(unsafe.Add(a, uint32(jZ)+uint32(_consts[129])))
	au9 = m.Env.PyDict_SetItem(m, au6, au7, au8)
	a = m.M
	if !(D3 <= au9) {
		n = 134
		o = D3
		p = q
		goto d
	}
	D4 = 0
	j0 = m.G1
	ava = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[1])))
	avb = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[130])))
	avc = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[131])))
	avd = m.Env.PyDict_SetItem(m, ava, avb, avc)
	a = m.M
	if !(D4 <= avd) {
		n = 135
		o = D4
		p = q
		goto d
	}
	D5 = 0
	j1 = m.G1
	ave = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[1])))
	avf = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[132])))
	avg = *(*int32)(unsafe.Add(a, uint32(j1)+uint32(_consts[133])))
	avh = m.Env.PyDict_SetItem(m, ave, avf, avg)
	a = m.M
	if !(D5 <= avh) {
		n = 136
		o = D5
		p = q
		goto d
	}
	D6 = 0
	j2 = m.G1
	avi = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[1])))
	avj = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[134])))
	avk = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[135])))
	avl = m.Env.PyDict_SetItem(m, avi, avj, avk)
	a = m.M
	if !(D6 <= avl) {
		n = 137
		o = D6
		p = q
		goto d
	}
	D7 = 0
	j3 = m.G1
	avm = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[1])))
	avn = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[136])))
	avo = *(*int32)(unsafe.Add(a, uint32(j3)+uint32(_consts[137])))
	avp = m.Env.PyDict_SetItem(m, avm, avn, avo)
	a = m.M
	if !(D7 <= avp) {
		n = 138
		o = D7
		p = q
		goto d
	}
	D8 = 0
	j4 = m.G1
	avq = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[1])))
	avr = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[138])))
	avs = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[139])))
	avt = m.Env.PyDict_SetItem(m, avq, avr, avs)
	a = m.M
	if !(D8 <= avt) {
		n = 139
		o = D8
		p = q
		goto d
	}
	D9 = 0
	j5 = m.G1
	avu = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[1])))
	avv = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[140])))
	avw = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[141])))
	avx = m.Env.PyDict_SetItem(m, avu, avv, avw)
	a = m.M
	if !(D9 <= avx) {
		n = 140
		o = D9
		p = q
		goto d
	}
	Ea = 0
	j6 = m.G1
	avy = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	avz = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[142])))
	avA = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[143])))
	avB = m.Env.PyDict_SetItem(m, avy, avz, avA)
	a = m.M
	if !(Ea <= avB) {
		n = 141
		o = Ea
		p = q
		goto d
	}
	Eb = 0
	j7 = m.G1
	avC = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[1])))
	avD = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[144])))
	avE = *(*int32)(unsafe.Add(a, uint32(j7)+uint32(_consts[145])))
	avF = m.Env.PyDict_SetItem(m, avC, avD, avE)
	a = m.M
	if !(Eb <= avF) {
		n = 142
		o = Eb
		p = q
		goto d
	}
	Ec = 0
	j8 = m.G1
	avG = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[1])))
	avH = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[146])))
	avI = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[147])))
	avJ = m.Env.PyDict_SetItem(m, avG, avH, avI)
	a = m.M
	if !(Ec <= avJ) {
		n = 143
		o = Ec
		p = q
		goto d
	}
	Ed = 0
	j9 = m.G1
	avK = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[1])))
	avL = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[148])))
	avM = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[149])))
	avN = m.Env.PyDict_SetItem(m, avK, avL, avM)
	a = m.M
	if !(Ed <= avN) {
		n = 145
		o = Ed
		p = q
		goto d
	}
	Ee = 0
	ka = m.G1
	avO = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[1])))
	avP = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[150])))
	avQ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[151])))
	avR = m.Env.PyDict_SetItem(m, avO, avP, avQ)
	a = m.M
	if !(Ee <= avR) {
		n = 146
		o = Ee
		p = q
		goto d
	}
	Ef = 0
	kb = m.G1
	avS = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[1])))
	avT = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[152])))
	avU = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[153])))
	avV = m.Env.PyDict_SetItem(m, avS, avT, avU)
	a = m.M
	if !(Ef <= avV) {
		n = 150
		o = Ef
		p = q
		goto d
	}
	Eg = 0
	kc = m.G1
	avW = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[1])))
	avX = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[154])))
	avY = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[155])))
	avZ = m.Env.PyDict_SetItem(m, avW, avX, avY)
	a = m.M
	if !(Eg <= avZ) {
		n = 151
		o = Eg
		p = q
		goto d
	}
	Eh = 0
	kd = m.G1
	av0 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[1])))
	av1 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[156])))
	av2 = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[157])))
	av3 = m.Env.PyDict_SetItem(m, av0, av1, av2)
	a = m.M
	if !(Eh <= av3) {
		n = 152
		o = Eh
		p = q
		goto d
	}
	Ei = 0
	ke = m.G1
	av4 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[1])))
	av5 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[158])))
	av6 = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[159])))
	av7 = m.Env.PyDict_SetItem(m, av4, av5, av6)
	a = m.M
	if !(Ei <= av7) {
		n = 153
		o = Ei
		p = q
		goto d
	}
	Ej = 0
	kf = m.G1
	av8 = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[1])))
	av9 = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[160])))
	awa = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[161])))
	awb = m.Env.PyDict_SetItem(m, av8, av9, awa)
	a = m.M
	if !(Ej <= awb) {
		n = 154
		o = Ej
		p = q
		goto d
	}
	Ek = 0
	kg = m.G1
	awc = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[1])))
	awd = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[162])))
	awe = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[163])))
	awf = m.Env.PyDict_SetItem(m, awc, awd, awe)
	a = m.M
	if !(Ek <= awf) {
		n = 155
		o = Ek
		p = q
		goto d
	}
	El = 0
	kh = m.G1
	awg = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[1])))
	awh = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[164])))
	awi = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[165])))
	awj = m.Env.PyDict_SetItem(m, awg, awh, awi)
	a = m.M
	if !(El <= awj) {
		n = 156
		o = El
		p = q
		goto d
	}
	Em = 0
	ki = m.G1
	awk = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[1])))
	awl = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[166])))
	awm = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[167])))
	awn = m.Env.PyDict_SetItem(m, awk, awl, awm)
	a = m.M
	if !(Em <= awn) {
		n = 157
		o = Em
		p = q
		goto d
	}
	En = 0
	kj = m.G1
	awo = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[1])))
	awp = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[168])))
	awq = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[169])))
	awr = m.Env.PyDict_SetItem(m, awo, awp, awq)
	a = m.M
	if !(En <= awr) {
		n = 158
		o = En
		p = q
		goto d
	}
	Eo = 0
	kk = m.G1
	aws = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[1])))
	awt = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[170])))
	awu = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[171])))
	awv = m.Env.PyDict_SetItem(m, aws, awt, awu)
	a = m.M
	if !(Eo <= awv) {
		n = 159
		o = Eo
		p = q
		goto d
	}
	Ep = 0
	kl = m.G1
	aww = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[1])))
	awx = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[172])))
	awy = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[173])))
	awz = m.Env.PyDict_SetItem(m, aww, awx, awy)
	a = m.M
	if !(Ep <= awz) {
		n = 160
		o = Ep
		p = q
		goto d
	}
	gd = 0
	km = m.G1
	awA = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[1])))
	awB = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[174])))
	awC = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[175])))
	awD = m.Env.PyDict_SetItem(m, awA, awB, awC)
	a = m.M
	if !(gd <= awD) {
		z = gd
		A = 161
		B = q
		goto h
	}
	awE = m.G1
	awF = *(*int32)(unsafe.Add(a, uint32(awE)+uint32(_consts[142])))
	Eq = Fn4103(m, awF)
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
	awG = m.G1
	awH = *(*int32)(unsafe.Add(a, uint32(awG)+uint32(_consts[162])))
	a0 = Fn4103(m, awH)
	a = m.M
	if a0 == kn {
		c = gd
		d = Er
		e = kn
		f = kn
		g = q
		goto a
	}
	awI = m.G1
	awJ = *(*int32)(unsafe.Add(a, uint32(awI)+uint32(_consts[164])))
	Es = Fn4103(m, awJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Es
	if Es == 0 {
		G = 0
		H = a0
		I = 163
		goto k
	}
	awK = m.G1
	awL = *(*int32)(unsafe.Add(a, uint32(awK)+uint32(_consts[166])))
	ko = Fn4103(m, awL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ko
	F = 1
	if ko == 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	awM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = awM
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ko
	awN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = awN
	Et = Fn4101(m, b+80, 4)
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
	awO = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[1])))
	awP = *(*int32)(unsafe.Add(a, uint32(ED)+uint32(_consts[176])))
	awQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	awR = m.Env.PyDict_SetItem(m, awO, awP, awQ)
	a = m.M
	if EC <= awR {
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
	an0 = 0
	c = a0
	d = 163
	e = an0
	f = an0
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
	awS = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[1])))
	awT = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[177])))
	awU = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[178])))
	awV = m.Env.PyDict_SetItem(m, awS, awT, awU)
	a = m.M
	if !(ku <= awV) {
		n = 167
		o = ku
		p = F
		goto d
	}
	EG = 0
	kw = m.G1
	awW = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[1])))
	awX = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[179])))
	awY = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[180])))
	awZ = m.Env.PyDict_SetItem(m, awW, awX, awY)
	a = m.M
	if !(EG <= awZ) {
		n = 168
		o = EG
		p = F
		goto d
	}
	EH = 0
	kx = m.G1
	aw0 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[1])))
	aw1 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[181])))
	aw2 = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[182])))
	aw3 = m.Env.PyDict_SetItem(m, aw0, aw1, aw2)
	a = m.M
	if !(EH <= aw3) {
		n = 172
		o = EH
		p = F
		goto d
	}
	EI = 0
	ky = m.G1
	aw4 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[1])))
	aw5 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[183])))
	aw6 = *(*int32)(unsafe.Add(a, uint32(ky)+uint32(_consts[184])))
	aw7 = m.Env.PyDict_SetItem(m, aw4, aw5, aw6)
	a = m.M
	if !(EI <= aw7) {
		n = 173
		o = EI
		p = F
		goto d
	}
	EJ = 0
	kz = m.G1
	aw8 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[1])))
	aw9 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[185])))
	axa = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[186])))
	axb = m.Env.PyDict_SetItem(m, aw8, aw9, axa)
	a = m.M
	if !(EJ <= axb) {
		n = 174
		o = EJ
		p = F
		goto d
	}
	EK = 0
	kA = m.G1
	axc = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[1])))
	axd = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[187])))
	axe = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[188])))
	axf = m.Env.PyDict_SetItem(m, axc, axd, axe)
	a = m.M
	if !(EK <= axf) {
		n = 175
		o = EK
		p = F
		goto d
	}
	EL = 0
	kB = m.G1
	axg = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[1])))
	axh = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[189])))
	axi = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[190])))
	axj = m.Env.PyDict_SetItem(m, axg, axh, axi)
	a = m.M
	if !(EL <= axj) {
		n = 176
		o = EL
		p = F
		goto d
	}
	EM = 0
	kC = m.G1
	axk = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[1])))
	axl = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[191])))
	axm = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[192])))
	axn = m.Env.PyDict_SetItem(m, axk, axl, axm)
	a = m.M
	if !(EM <= axn) {
		n = 177
		o = EM
		p = F
		goto d
	}
	EN = 0
	kD = m.G1
	axo = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[1])))
	axp = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[193])))
	axq = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[194])))
	axr = m.Env.PyDict_SetItem(m, axo, axp, axq)
	a = m.M
	if !(EN <= axr) {
		n = 178
		o = EN
		p = F
		goto d
	}
	EO = 0
	kE = m.G1
	axs = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[1])))
	axt = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[195])))
	axu = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[196])))
	axv = m.Env.PyDict_SetItem(m, axs, axt, axu)
	a = m.M
	if !(EO <= axv) {
		n = 179
		o = EO
		p = F
		goto d
	}
	EP = 0
	kF = m.G1
	axw = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[1])))
	axx = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[197])))
	axy = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[198])))
	axz = m.Env.PyDict_SetItem(m, axw, axx, axy)
	a = m.M
	if !(EP <= axz) {
		n = 180
		o = EP
		p = F
		goto d
	}
	EQ = 0
	kG = m.G1
	axA = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[1])))
	axB = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[199])))
	axC = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[200])))
	axD = m.Env.PyDict_SetItem(m, axA, axB, axC)
	a = m.M
	if !(EQ <= axD) {
		n = 181
		o = EQ
		p = F
		goto d
	}
	ER = 0
	kH = m.G1
	axE = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[1])))
	axF = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[201])))
	axG = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[202])))
	axH = m.Env.PyDict_SetItem(m, axE, axF, axG)
	a = m.M
	if !(ER <= axH) {
		n = 185
		o = ER
		p = F
		goto d
	}
	ES = 0
	kI = m.G1
	axI = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[1])))
	axJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[203])))
	axK = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[204])))
	axL = m.Env.PyDict_SetItem(m, axI, axJ, axK)
	a = m.M
	if !(ES <= axL) {
		n = 186
		o = ES
		p = F
		goto d
	}
	ET = 0
	kJ = m.G1
	axM = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[1])))
	axN = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[205])))
	axO = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[206])))
	axP = m.Env.PyDict_SetItem(m, axM, axN, axO)
	a = m.M
	if !(ET <= axP) {
		n = 187
		o = ET
		p = F
		goto d
	}
	EU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = EU
	axQ = m.G1
	axR = *(*int32)(unsafe.Add(a, uint32(axQ)+uint32(_consts[42])))
	cO = Fn4103(m, axR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cO
	if cO == 0 {
		j = EU
		k = 189
		goto c
	}
	axS = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(axS)+uint32(_consts[207])))
	axT = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	EW = *(*int32)(unsafe.Add(a, uint32(axT)+72))
	if EW == 0 {
		goto lH
	}
	axU = m.T0[EW].(func(*base.Module, int32, int32) int32)(m, cO, EV)
	a = m.M
	a1 = axU
lI:
	if a1 != 0 {
		goto lJ
	}
	n = 189
	o = 0
	p = 1
	goto d
lH:
	axV = m.Env.PyObject_GetAttr(m, cO, EV)
	a = m.M
	a1 = axV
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
	kL = Fn4114(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = kL
	if kL == 0 {
		G = EZ
		H = a1
		I = 189
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kL
	axW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = axW
	axX = Fn4115(m, a1, b+84, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = axX
	axY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4091(m, axY)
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
	axZ = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[1])))
	ax0 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[208])))
	ax1 = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[209])))
	ax2 = m.Env.PyDict_SetItem(m, axZ, ax0, ax1)
	a = m.M
	if !(kN <= ax2) {
		n = 194
		o = kN
		p = w
		goto d
	}
	E6 = 0
	kP = m.G1
	ax3 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[4])))
	E7 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[210])))
	ax4 = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[58])))
	cP = Fn4111(m, E6, ax3, E7, E7, ax4, E6)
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
	ax5 = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	ax6 = m.G16
	E8 = m.G1
	E9 = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[211])))
	Fa = *(*int32)(unsafe.Add(a, uint32(E8)+uint32(_consts[212])))
	if ax5 != ax6 {
		goto lK
	}
	ax7 = m.Env.PyDict_SetItem(m, cP, Fa, E9)
	a = m.M
	Fb = ax7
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
	ax8 = m.Env.PyObject_SetItem(m, cP, Fa, E9)
	a = m.M
	Fb = ax8
	goto lL
lM:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ax9 = *(*int32)(unsafe.Add(a, uint32(kR)+4))
	aya = m.G16
	Fd = m.G1
	Fe = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[213])))
	Ff = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[214])))
	if ax9 != aya {
		goto lN
	}
	ayb = m.Env.PyDict_SetItem(m, kR, Ff, Fe)
	a = m.M
	Fg = ayb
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
	ayc = m.Env.PyObject_SetItem(m, kR, Ff, Fe)
	a = m.M
	Fg = ayc
	goto lO
lP:
	cQ = m.G1
	ayd = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[215])))
	aye = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[58])))
	ayf = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[1])))
	ayg = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[216])))
	ai = Fn4113(m, cQ+825240, ayd, aye, ayf, ayg)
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
	ayh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	kT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ayi = *(*int32)(unsafe.Add(a, uint32(kT)+4))
	ayj = m.G16
	ayk = m.G1
	Fi = *(*int32)(unsafe.Add(a, uint32(ayk)+uint32(_consts[65])))
	if ayi != ayj {
		goto lQ
	}
	ayl = m.Env.PyDict_SetItem(m, kT, Fi, ai)
	a = m.M
	Fj = ayl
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
	aym = m.Env.PyObject_SetItem(m, kT, Fi, ai)
	a = m.M
	Fj = aym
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
	ayn = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[217])))
	ayo = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[58])))
	ayp = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[1])))
	ayq = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[218])))
	aj = Fn4113(m, cR+825256, ayn, ayo, ayp, ayq)
	a = m.M
	if aj == 0 {
		n = Fn
		o = 0
		p = w
		goto d
	}
	ayr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aj)
	a = m.M
	kU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ays = *(*int32)(unsafe.Add(a, uint32(kU)+4))
	ayt = m.G16
	ayu = m.G1
	Fo = *(*int32)(unsafe.Add(a, uint32(ayu)+uint32(_consts[219])))
	if ays != ayt {
		goto lT
	}
	ayv = m.Env.PyDict_SetItem(m, kU, Fo, aj)
	a = m.M
	Fp = ayv
lU:
	if 0 <= Fp {
		goto lV
	}
	r = aj
	s = Fn
	t = w
	goto e
lT:
	ayw = m.Env.PyObject_SetItem(m, kU, Fo, aj)
	a = m.M
	Fp = ayw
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
	ayx = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[220])))
	ayy = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[58])))
	ayz = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[1])))
	ayA = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[221])))
	ak = Fn4113(m, cS+825272, ayx, ayy, ayz, ayA)
	a = m.M
	if ak == 0 {
		af = Fs
		goto m
	}
	ayB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	kV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ayC = *(*int32)(unsafe.Add(a, uint32(kV)+4))
	ayD = m.G16
	ayE = m.G1
	Ft = *(*int32)(unsafe.Add(a, uint32(ayE)+uint32(_consts[222])))
	if ayC != ayD {
		goto lW
	}
	ayF = m.Env.PyDict_SetItem(m, kV, Ft, ak)
	a = m.M
	Fu = ayF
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
	ayG = m.Env.PyObject_SetItem(m, kV, Ft, ak)
	a = m.M
	Fu = ayG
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
	ayH = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[223])))
	ayI = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[58])))
	ayJ = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[1])))
	ayK = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[224])))
	ab = Fn4113(m, cT+825288, ayH, ayI, ayJ, ayK)
	a = m.M
	if ab == 0 {
		af = Fx
		goto m
	}
	ayL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	ayM = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(ayM)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(ab)+64)) = kW
	Fy = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < Fy {
		goto lZ
	}
	*(*int32)(unsafe.Add(a, uint32(kW))) = Fy + 1
lZ:
	kX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ayN = *(*int32)(unsafe.Add(a, uint32(kX)+4))
	ayO = m.G16
	ayP = m.G1
	Fz = *(*int32)(unsafe.Add(a, uint32(ayP)+uint32(_consts[226])))
	if ayN != ayO {
		goto l0
	}
	ayQ = m.Env.PyDict_SetItem(m, kX, Fz, ab)
	a = m.M
	FA = ayQ
l1:
	if 0 <= FA {
		goto l2
	}
	r = ab
	s = Fx
	t = w
	goto e
l0:
	ayR = m.Env.PyObject_SetItem(m, kX, Fz, ab)
	a = m.M
	FA = ayR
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
	ayS = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[227])))
	ayT = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[58])))
	ayU = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[1])))
	ayV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[228])))
	al = Fn4113(m, cU+825304, ayS, ayT, ayU, ayV)
	a = m.M
	if al == 0 {
		af = FD
		goto m
	}
	ayW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, al)
	a = m.M
	kY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ayX = *(*int32)(unsafe.Add(a, uint32(kY)+4))
	ayY = m.G16
	ayZ = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(ayZ)+uint32(_consts[229])))
	if ayX != ayY {
		goto l3
	}
	ay0 = m.Env.PyDict_SetItem(m, kY, FE, al)
	a = m.M
	FF = ay0
l4:
	if 0 <= FF {
		goto l5
	}
	r = al
	s = FD
	t = w
	goto e
l3:
	ay1 = m.Env.PyObject_SetItem(m, kY, FE, al)
	a = m.M
	FF = ay1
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
	ay2 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[230])))
	ay3 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[58])))
	ay4 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[1])))
	ay5 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[231])))
	am = Fn4113(m, cV+825320, ay2, ay3, ay4, ay5)
	a = m.M
	if am == 0 {
		af = FI
		goto m
	}
	ay6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, am)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ay7 = *(*int32)(unsafe.Add(a, uint32(kZ)+4))
	ay8 = m.G16
	ay9 = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(ay9)+uint32(_consts[232])))
	if ay7 != ay8 {
		goto l6
	}
	aza = m.Env.PyDict_SetItem(m, kZ, FJ, am)
	a = m.M
	FK = aza
l7:
	if 0 <= FK {
		goto l8
	}
	r = am
	s = FI
	t = w
	goto e
l6:
	azb = m.Env.PyObject_SetItem(m, kZ, FJ, am)
	a = m.M
	FK = azb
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
	azc = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[4])))
	azd = *(*int32)(unsafe.Add(a, uint32(FN)+uint32(_consts[210])))
	aze = *(*int32)(unsafe.Add(a, uint32(b)+52))
	azf = m.G8
	a2 = Fn4112(m, azf, azd, azc, aze)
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
	azg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a2)
	a = m.M
	FO = m.G1
	azh = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[1])))
	azi = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[210])))
	azj = m.Env.PyDict_SetItem(m, azh, azi, a2)
	a = m.M
	if !(0 <= azj) {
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
	azk = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[4])))
	FU = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[233])))
	azl = *(*int32)(unsafe.Add(a, uint32(k3)+uint32(_consts[58])))
	FV = Fn4111(m, k2, azk, FU, FU, azl, k2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = FV
	if FV != 0 {
		goto l9
	}
	anY = 0
ma:
	anZ = 0
	c = anY
	d = 260
	e = anZ
	f = anZ
	g = w
	goto a
l9:
	cW = m.G1
	azm = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[234])))
	azn = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[58])))
	azo = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[1])))
	azp = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[235])))
	ac = Fn4113(m, cW+825336, azm, azn, azo, azp)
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
	azq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ac)
	a = m.M
	azr = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(azr)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = k5
	FW = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < FW {
		goto mb
	}
	*(*int32)(unsafe.Add(a, uint32(k5))) = FW + 1
mb:
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	azs = *(*int32)(unsafe.Add(a, uint32(k6)+4))
	azt = m.G16
	azu = m.G1
	FX = *(*int32)(unsafe.Add(a, uint32(azu)+uint32(_consts[65])))
	if azs != azt {
		goto mc
	}
	azv = m.Env.PyDict_SetItem(m, k6, FX, ac)
	a = m.M
	FY = azv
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
	azw = m.Env.PyObject_SetItem(m, k6, FX, ac)
	a = m.M
	FY = azw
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
	azx = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[237])))
	azy = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[58])))
	azz = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[1])))
	azA = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[238])))
	an = Fn4113(m, cX+825352, azx, azy, azz, azA)
	a = m.M
	if an == 0 {
		af = F2
		goto m
	}
	azB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, an)
	a = m.M
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	azC = *(*int32)(unsafe.Add(a, uint32(k7)+4))
	azD = m.G16
	azE = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(azE)+uint32(_consts[239])))
	if azC != azD {
		goto mf
	}
	azF = m.Env.PyDict_SetItem(m, k7, F3, an)
	a = m.M
	F4 = azF
mg:
	if 0 <= F4 {
		goto mh
	}
	r = an
	s = F2
	t = w
	goto e
mf:
	azG = m.Env.PyObject_SetItem(m, k7, F3, an)
	a = m.M
	F4 = azG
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
	azH = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[240])))
	azI = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[58])))
	azJ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[1])))
	azK = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[241])))
	ao = Fn4113(m, cY+825368, azH, azI, azJ, azK)
	a = m.M
	if ao == 0 {
		af = F7
		goto m
	}
	azL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ao)
	a = m.M
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	azM = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	azN = m.G16
	azO = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(azO)+uint32(_consts[242])))
	if azM != azN {
		goto mi
	}
	azP = m.Env.PyDict_SetItem(m, k8, F8, ao)
	a = m.M
	F9 = azP
mj:
	if 0 <= F9 {
		goto mk
	}
	r = ao
	s = F7
	t = w
	goto e
mi:
	azQ = m.Env.PyObject_SetItem(m, k8, F8, ao)
	a = m.M
	F9 = azQ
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
	azR = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[243])))
	azS = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[58])))
	azT = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[1])))
	azU = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[244])))
	ap = Fn4113(m, cZ+825384, azR, azS, azT, azU)
	a = m.M
	if ap == 0 {
		af = Gc
		goto m
	}
	azV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ap)
	a = m.M
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	azW = *(*int32)(unsafe.Add(a, uint32(k9)+4))
	azX = m.G16
	azY = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(azY)+uint32(_consts[245])))
	if azW != azX {
		goto ml
	}
	azZ = m.Env.PyDict_SetItem(m, k9, Gd, ap)
	a = m.M
	Ge = azZ
mm:
	if 0 <= Ge {
		goto mn
	}
	r = ap
	s = Gc
	t = w
	goto e
ml:
	az0 = m.Env.PyObject_SetItem(m, k9, Gd, ap)
	a = m.M
	Ge = az0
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
	az1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[246])))
	az2 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[58])))
	az3 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[1])))
	az4 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[247])))
	aq = Fn4113(m, c0+825400, az1, az2, az3, az4)
	a = m.M
	if aq == 0 {
		af = Gh
		goto m
	}
	az5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aq)
	a = m.M
	la = *(*int32)(unsafe.Add(a, uint32(b)+52))
	az6 = *(*int32)(unsafe.Add(a, uint32(la)+4))
	az7 = m.G16
	az8 = m.G1
	Gi = *(*int32)(unsafe.Add(a, uint32(az8)+uint32(_consts[248])))
	if az6 != az7 {
		goto mo
	}
	az9 = m.Env.PyDict_SetItem(m, la, Gi, aq)
	a = m.M
	Gj = az9
mp:
	if 0 <= Gj {
		goto mq
	}
	r = aq
	s = Gh
	t = w
	goto e
mo:
	aAa = m.Env.PyObject_SetItem(m, la, Gi, aq)
	a = m.M
	Gj = aAa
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
	aAb = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[249])))
	aAc = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[58])))
	aAd = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[1])))
	aAe = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[250])))
	ar = Fn4113(m, c1+825416, aAb, aAc, aAd, aAe)
	a = m.M
	if ar == 0 {
		af = Gm
		goto m
	}
	aAf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ar)
	a = m.M
	lb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aAg = *(*int32)(unsafe.Add(a, uint32(lb)+4))
	aAh = m.G16
	aAi = m.G1
	Gn = *(*int32)(unsafe.Add(a, uint32(aAi)+uint32(_consts[251])))
	if aAg != aAh {
		goto mr
	}
	aAj = m.Env.PyDict_SetItem(m, lb, Gn, ar)
	a = m.M
	Go = aAj
ms:
	if 0 <= Go {
		goto mt
	}
	r = ar
	s = Gm
	t = w
	goto e
mr:
	aAk = m.Env.PyObject_SetItem(m, lb, Gn, ar)
	a = m.M
	Go = aAk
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
	aAl = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[4])))
	aAm = *(*int32)(unsafe.Add(a, uint32(Gr)+uint32(_consts[233])))
	aAn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aAo = m.G8
	a3 = Fn4112(m, aAo, aAm, aAl, aAn)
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
	aAp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a3)
	a = m.M
	Gs = m.G1
	aAq = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[1])))
	aAr = *(*int32)(unsafe.Add(a, uint32(Gs)+uint32(_consts[233])))
	aAs = m.Env.PyDict_SetItem(m, aAq, aAr, a3)
	a = m.M
	if !(0 <= aAs) {
		anY = a3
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
	aAt = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[252])))
	aAu = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[58])))
	aAv = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[1])))
	aAw = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[253])))
	le = Fn4113(m, c2+825432, aAt, aAu, aAv, aAw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = le
	if le == Gx {
		goto bN
	}
	aAx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, le)
	a = m.M
	Gy = m.G1
	aAy = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[1])))
	aAz = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[252])))
	aAA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aAB = m.Env.PyDict_SetItem(m, aAy, aAz, aAA)
	a = m.M
	if aAB < 0 {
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
	aAC = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[254])))
	aAD = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[58])))
	aAE = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[1])))
	aAF = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[255])))
	lg = Fn4113(m, c3+825448, aAC, aAD, aAE, aAF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lg
	if lg == GB {
		goto bP
	}
	aAG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lg)
	a = m.M
	GC = m.G1
	aAH = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[1])))
	aAI = *(*int32)(unsafe.Add(a, uint32(GC)+uint32(_consts[254])))
	aAJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aAK = m.Env.PyDict_SetItem(m, aAH, aAI, aAJ)
	a = m.M
	if aAK < 0 {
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
	aAL = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[256])))
	aAM = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[58])))
	aAN = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[1])))
	aAO = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[257])))
	li = Fn4113(m, c4+825464, aAL, aAM, aAN, aAO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = li
	if li == GF {
		goto bR
	}
	aAP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, li)
	a = m.M
	GG = m.G1
	aAQ = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[1])))
	aAR = *(*int32)(unsafe.Add(a, uint32(GG)+uint32(_consts[256])))
	aAS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aAT = m.Env.PyDict_SetItem(m, aAQ, aAR, aAS)
	a = m.M
	if aAT < 0 {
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
	aAU = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[258])))
	aAV = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[58])))
	aAW = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[1])))
	aAX = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[259])))
	lk = Fn4113(m, c5+825480, aAU, aAV, aAW, aAX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lk
	if lk == GJ {
		goto bT
	}
	aAY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lk)
	a = m.M
	GK = m.G1
	aAZ = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[1])))
	aA0 = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[258])))
	aA1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aA2 = m.Env.PyDict_SetItem(m, aAZ, aA0, aA1)
	a = m.M
	if aA2 < 0 {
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
	aA3 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[260])))
	aA4 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[58])))
	aA5 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[1])))
	aA6 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[261])))
	lm = Fn4113(m, c6+825496, aA3, aA4, aA5, aA6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lm
	if lm == GN {
		goto bV
	}
	aA7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lm)
	a = m.M
	GO = m.G1
	aA8 = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[1])))
	aA9 = *(*int32)(unsafe.Add(a, uint32(GO)+uint32(_consts[260])))
	aBa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aBb = m.Env.PyDict_SetItem(m, aA8, aA9, aBa)
	a = m.M
	if aBb < 0 {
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
	aBc = m.G1
	aBd = *(*int32)(unsafe.Add(a, uint32(aBc)+uint32(_consts[262])))
	lo = Fn4115(m, aBd, b+84, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lo
	if lo == GR {
		goto bX
	}
	GS = m.G1
	aBe = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[1])))
	aBf = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[263])))
	aBg = m.Env.PyDict_SetItem(m, aBe, aBf, lo)
	a = m.M
	if aBg < 0 {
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
	aBh = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[4])))
	GV = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[264])))
	aBi = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[58])))
	GW = Fn4111(m, lq, aBh, GV, GV, aBi, lq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = GW
	if GW != 0 {
		goto mu
	}
	y9 = 0
	za = w
bZ:
	anX = 0
	c = y9
	d = 434
	e = anX
	f = anX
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
	aBj = m.G1
	aBk = *(*int32)(unsafe.Add(a, uint32(aBj)+uint32(_consts[265])))
	aBl = m.G18
	aBm = m.Env.PyDict_SetItem(m, S, aBk, aBl)
	a = m.M
	if aBm < 0 {
		goto b0
	}
	aBn = m.G1
	aBo = *(*int32)(unsafe.Add(a, uint32(aBn)+uint32(_consts[266])))
	aBp = m.G5
	aBq = m.Env.PyDict_SetItem(m, S, aBo, aBp)
	a = m.M
	if aBq < 0 {
		goto b0
	}
	c7 = m.G1
	aBr = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[267])))
	aBs = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[58])))
	aBt = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[1])))
	aBu = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[268])))
	lt = Fn4113(m, c7+825512, aBr, aBs, aBt, aBu)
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
	anW = 0
	c = S
	d = 436
	e = anW
	f = anW
	g = w
	goto a
mv:
	aBv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lt)
	a = m.M
	aBw = m.G1
	GX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lu = *(*int32)(unsafe.Add(a, uint32(aBw)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(GX)+64)) = lu
	GY = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < GY {
		GZ = GX
		goto mw
	}
	*(*int32)(unsafe.Add(a, uint32(lu))) = GY + 1
	aBx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	GZ = aBx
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
	aBy = *(*int32)(unsafe.Add(a, uint32(lv)+4))
	aBz = m.G16
	aBA = m.G1
	G2 = *(*int32)(unsafe.Add(a, uint32(aBA)+uint32(_consts[65])))
	G4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aBy != aBz {
		goto mx
	}
	aBB = m.Env.PyDict_SetItem(m, lv, G2, G4)
	a = m.M
	G9 = aBB
my:
	Ha = 0
	if Ha <= G9 {
		goto mz
	}
	n = 436
	o = Ha
	p = 1
	goto d
mx:
	aBC = m.Env.PyObject_SetItem(m, lv, G2, G4)
	a = m.M
	G9 = aBC
	goto my
mz:
	lw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Hb = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < Hb {
		goto b1
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = Hc
	if Hc != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
b1:
	Hd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Hd
	c9 = m.G1
	aBD = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[269])))
	aBE = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[58])))
	aBF = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[1])))
	aBG = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[270])))
	lx = Fn4113(m, c9+825528, aBD, aBE, aBF, aBG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lx
	if lx == 0 {
		j = Hd
		k = 493
		goto c
	}
	aBH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lx)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aBI = *(*int32)(unsafe.Add(a, uint32(ly)+4))
	aBJ = m.G16
	aBK = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(aBK)+uint32(_consts[271])))
	Hf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aBI != aBJ {
		goto mA
	}
	aBL = m.Env.PyDict_SetItem(m, ly, He, Hf)
	a = m.M
	Hg = aBL
mB:
	Hh = 0
	if Hh <= Hg {
		goto mC
	}
	n = 493
	o = Hh
	p = 1
	goto d
mA:
	aBM = m.Env.PyObject_SetItem(m, ly, He, Hf)
	a = m.M
	Hg = aBM
	goto mB
mC:
	lz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Hi = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < Hi {
		goto b2
	}
	Hj = Hi + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = Hj
	if Hj != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
b2:
	Hk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Hk
	da = m.G1
	aBN = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[272])))
	aBO = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[58])))
	aBP = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[1])))
	aBQ = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[273])))
	lA = Fn4113(m, da+825544, aBN, aBO, aBP, aBQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lA
	if lA == 0 {
		j = Hk
		k = 503
		goto c
	}
	aBR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lA)
	a = m.M
	lB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aBS = *(*int32)(unsafe.Add(a, uint32(lB)+4))
	aBT = m.G16
	aBU = m.G1
	Hl = *(*int32)(unsafe.Add(a, uint32(aBU)+uint32(_consts[39])))
	Hm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aBS != aBT {
		goto mD
	}
	aBV = m.Env.PyDict_SetItem(m, lB, Hl, Hm)
	a = m.M
	Hn = aBV
mE:
	Ho = 0
	if Ho <= Hn {
		goto mF
	}
	n = 503
	o = Ho
	p = 1
	goto d
mD:
	aBW = m.Env.PyObject_SetItem(m, lB, Hl, Hm)
	a = m.M
	Hn = aBW
	goto mE
mF:
	lC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Hp = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < Hp {
		goto b3
	}
	Hq = Hp + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = Hq
	if Hq != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
b3:
	Hr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Hr
	db = m.G1
	aBX = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[274])))
	aBY = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[58])))
	aBZ = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[1])))
	aB0 = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[275])))
	lD = Fn4113(m, db+825560, aBX, aBY, aBZ, aB0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lD
	if lD == 0 {
		j = Hr
		k = 518
		goto c
	}
	aB1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lD)
	a = m.M
	lE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aB2 = *(*int32)(unsafe.Add(a, uint32(lE)+4))
	aB3 = m.G16
	aB4 = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(aB4)+uint32(_consts[276])))
	Ht = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aB2 != aB3 {
		goto mG
	}
	aB5 = m.Env.PyDict_SetItem(m, lE, Hs, Ht)
	a = m.M
	Hu = aB5
mH:
	Hv = 0
	if Hv <= Hu {
		goto mI
	}
	n = 518
	o = Hv
	p = 1
	goto d
mG:
	aB6 = m.Env.PyObject_SetItem(m, lE, Hs, Ht)
	a = m.M
	Hu = aB6
	goto mH
mI:
	lF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Hw = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < Hw {
		goto b4
	}
	Hx = Hw + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = Hx
	if Hx != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
b4:
	Hy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Hy
	dc = m.G1
	aB7 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[277])))
	aB8 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[58])))
	aB9 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[1])))
	aCa = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[278])))
	lG = Fn4113(m, dc+825576, aB7, aB8, aB9, aCa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lG
	if lG == 0 {
		j = Hy
		k = 541
		goto c
	}
	aCb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lG)
	a = m.M
	lH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aCc = *(*int32)(unsafe.Add(a, uint32(lH)+4))
	aCd = m.G16
	aCe = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(aCe)+uint32(_consts[279])))
	HA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aCc != aCd {
		goto mJ
	}
	aCf = m.Env.PyDict_SetItem(m, lH, Hz, HA)
	a = m.M
	HB = aCf
mK:
	HC = 0
	if HC <= HB {
		goto mL
	}
	n = 541
	o = HC
	p = 1
	goto d
mJ:
	aCg = m.Env.PyObject_SetItem(m, lH, Hz, HA)
	a = m.M
	HB = aCg
	goto mK
mL:
	lI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	HD = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < HD {
		goto b5
	}
	HE = HD + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = HE
	if HE != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
b5:
	HF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = HF
	dd = m.G1
	aCh = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[280])))
	aCi = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[58])))
	aCj = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[1])))
	aCk = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[281])))
	lJ = Fn4113(m, dd+825592, aCh, aCi, aCj, aCk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lJ
	if lJ == 0 {
		j = HF
		k = 553
		goto c
	}
	aCl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lJ)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aCm = *(*int32)(unsafe.Add(a, uint32(lK)+4))
	aCn = m.G16
	aCo = m.G1
	HG = *(*int32)(unsafe.Add(a, uint32(aCo)+uint32(_consts[282])))
	HH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aCm != aCn {
		goto mM
	}
	aCp = m.Env.PyDict_SetItem(m, lK, HG, HH)
	a = m.M
	HI = aCp
mN:
	HJ = 0
	if HJ <= HI {
		goto mO
	}
	n = 553
	o = HJ
	p = 1
	goto d
mM:
	aCq = m.Env.PyObject_SetItem(m, lK, HG, HH)
	a = m.M
	HI = aCq
	goto mN
mO:
	lL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	HK = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < HK {
		goto b6
	}
	HL = HK + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = HL
	if HL != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
b6:
	HM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = HM
	de = m.G1
	aCr = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[283])))
	aCs = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[58])))
	aCt = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[1])))
	aCu = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[284])))
	lM = Fn4113(m, de+825608, aCr, aCs, aCt, aCu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lM
	if lM == 0 {
		j = HM
		k = 562
		goto c
	}
	aCv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lM)
	a = m.M
	aCw = m.G1
	aCx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	lN = *(*int32)(unsafe.Add(a, uint32(aCw)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(aCx)+64)) = lN
	HN = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < HN {
		goto mP
	}
	*(*int32)(unsafe.Add(a, uint32(lN))) = HN + 1
mP:
	lO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aCy = *(*int32)(unsafe.Add(a, uint32(lO)+4))
	aCz = m.G16
	aCA = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(aCA)+uint32(_consts[286])))
	HP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aCy != aCz {
		goto mQ
	}
	aCB = m.Env.PyDict_SetItem(m, lO, HO, HP)
	a = m.M
	HQ = aCB
mR:
	HR = 0
	if HR <= HQ {
		goto mS
	}
	n = 562
	o = HR
	p = 1
	goto d
mQ:
	aCC = m.Env.PyObject_SetItem(m, lO, HO, HP)
	a = m.M
	HQ = aCC
	goto mR
mS:
	lP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	HS = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < HS {
		goto b7
	}
	HT = HS + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = HT
	if HT != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
b7:
	HU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = HU
	df = m.G1
	aCD = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[287])))
	aCE = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[58])))
	aCF = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[1])))
	aCG = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[288])))
	lQ = Fn4113(m, df+825624, aCD, aCE, aCF, aCG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lQ
	if lQ == 0 {
		j = HU
		k = 636
		goto c
	}
	aCH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lQ)
	a = m.M
	lR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aCI = *(*int32)(unsafe.Add(a, uint32(lR)+4))
	aCJ = m.G16
	aCK = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(aCK)+uint32(_consts[289])))
	HW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aCI != aCJ {
		goto mT
	}
	aCL = m.Env.PyDict_SetItem(m, lR, HV, HW)
	a = m.M
	HX = aCL
mU:
	HY = 0
	if HY <= HX {
		goto mV
	}
	n = 636
	o = HY
	p = 1
	goto d
mT:
	aCM = m.Env.PyObject_SetItem(m, lR, HV, HW)
	a = m.M
	HX = aCM
	goto mU
mV:
	lS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	HZ = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < HZ {
		goto b8
	}
	H0 = HZ + -1
	*(*int32)(unsafe.Add(a, uint32(lS))) = H0
	if H0 != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
b8:
	H1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H1
	dg = m.G1
	aCN = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[290])))
	aCO = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[58])))
	aCP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[1])))
	aCQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[291])))
	lT = Fn4113(m, dg+825640, aCN, aCO, aCP, aCQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lT
	if lT == 0 {
		j = H1
		k = 640
		goto c
	}
	aCR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lT)
	a = m.M
	lU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aCS = *(*int32)(unsafe.Add(a, uint32(lU)+4))
	aCT = m.G16
	aCU = m.G1
	H2 = *(*int32)(unsafe.Add(a, uint32(aCU)+uint32(_consts[292])))
	H3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aCS != aCT {
		goto mW
	}
	aCV = m.Env.PyDict_SetItem(m, lU, H2, H3)
	a = m.M
	H4 = aCV
mX:
	H5 = 0
	if H5 <= H4 {
		goto mY
	}
	C = 640
	D = H5
	E = 1
i:
	anU = 0
	c = anU
	d = C
	e = anU
	f = D
	g = E
	goto a
mW:
	aCW = m.Env.PyObject_SetItem(m, lU, H2, H3)
	a = m.M
	H4 = aCW
	goto mX
U:
	anV = 0
	c = y8
	d = 652
	e = anV
	f = anV
	g = l
	goto a
mY:
	lV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H6 = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < H6 {
		goto b9
	}
	H7 = H6 + -1
	*(*int32)(unsafe.Add(a, uint32(lV))) = H7
	if H7 != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, lV)
	a = m.M
b9:
	H8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H8
	lW = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = lW
	if lW == 0 {
		j = H8
		k = 652
		goto c
	}
	l = 1
	aCX = m.G1
	aCY = *(*int32)(unsafe.Add(a, uint32(aCX)+uint32(_consts[293])))
	aCZ = m.G5
	aC0 = m.Env.PyDict_SetItem(m, lW, aCY, aCZ)
	a = m.M
	if !(0 <= aC0) {
		y8 = 0
		goto U
	}
	dh = m.G1
	aC1 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[294])))
	aC2 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[58])))
	aC3 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[1])))
	aC4 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[295])))
	T = Fn4113(m, dh+825656, aC1, aC2, aC3, aC4)
	a = m.M
	if T == 0 {
		y8 = 0
		goto U
	}
	aC5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	aC6 = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(aC6)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = lX
	H9 = *(*int32)(unsafe.Add(a, uint32(lX)))
	if 1073741823 < H9 {
		goto mZ
	}
	*(*int32)(unsafe.Add(a, uint32(lX))) = H9 + 1
mZ:
	lY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(T)+68)) = lY
	Ia = *(*int32)(unsafe.Add(a, uint32(lY)))
	if 1073741823 < Ia {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(lY))) = Ia + 1
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ib = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < Ib {
		goto V
	}
	Ic = Ib + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = Ic
	if Ic != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	l1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aC7 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC8 = m.G16
	aC9 = m.G1
	Id = *(*int32)(unsafe.Add(a, uint32(aC9)+uint32(_consts[297])))
	if aC7 != aC8 {
		goto m0
	}
	aDa = m.Env.PyDict_SetItem(m, l1, Id, T)
	a = m.M
	Ie = aDa
m1:
	if 0 <= Ie {
		goto m2
	}
	y8 = T
	goto U
m0:
	aDb = m.Env.PyObject_SetItem(m, l1, Id, T)
	a = m.M
	Ie = aDb
	goto m1
m2:
	If = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < If {
		goto ca
	}
	Ig = If + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = Ig
	if Ig != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
ca:
	Ih = 809
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		u = Ih
		v = l
		goto f
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDc = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aDd = m.G16
	aDe = m.G1
	Ii = *(*int32)(unsafe.Add(a, uint32(aDe)+uint32(_consts[298])))
	if aDc != aDd {
		goto m3
	}
	aDf = m.Env.PyDict_SetItem(m, l2, Ii, a4)
	a = m.M
	Ij = aDf
m4:
	if 0 <= Ij {
		goto m5
	}
	r = a4
	s = Ih
	t = l
	goto e
f:
	C = u
	D = 0
	E = v
	goto i
m3:
	aDg = m.Env.PyObject_SetItem(m, l2, Ii, a4)
	a = m.M
	Ij = aDg
	goto m4
m5:
	Ik = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Ik {
		goto cb
	}
	Il = Ik + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = Il
	if Il != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
cb:
	Im = 811
	di = m.G1
	aDh = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[299])))
	aDi = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[58])))
	aDj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[1])))
	aDk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[300])))
	as = Fn4113(m, di+825672, aDh, aDi, aDj, aDk)
	a = m.M
	if as == 0 {
		u = Im
		v = l
		goto f
	}
	aDl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, as)
	a = m.M
	l3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDm = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	aDn = m.G16
	aDo = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(aDo)+uint32(_consts[301])))
	if aDm != aDn {
		goto m6
	}
	aDp = m.Env.PyDict_SetItem(m, l3, In, as)
	a = m.M
	Io = aDp
m7:
	if 0 <= Io {
		goto m8
	}
	r = as
	s = Im
	t = l
	goto e
m6:
	aDq = m.Env.PyObject_SetItem(m, l3, In, as)
	a = m.M
	Io = aDq
	goto m7
m8:
	Ip = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < Ip {
		goto cc
	}
	Iq = Ip + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = Iq
	if Iq != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
cc:
	aDr = m.G1
	aDs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDt = *(*int32)(unsafe.Add(a, uint32(aDr)+uint32(_consts[301])))
	Ir = m.Env.PyObject_GetItem(m, aDs, aDt)
	a = m.M
	if Ir != 0 {
		a5 = Ir
		goto cd
	}
	aDu = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aDv = *(*int32)(unsafe.Add(a, uint32(aDu)+uint32(_consts[301])))
	Is = Fn4103(m, aDv)
	a = m.M
	if Is != 0 {
		a5 = Is
		goto cd
	}
	u = 813
	v = l
	goto f
cd:
	aDw = m.G1
	aDx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDy = *(*int32)(unsafe.Add(a, uint32(aDw)+uint32(_consts[298])))
	l4 = m.Env.PyObject_GetItem(m, aDx, aDy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l4
	if l4 != 0 {
		It = l4
		goto ce
	}
	aDz = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aDA = *(*int32)(unsafe.Add(a, uint32(aDz)+uint32(_consts[298])))
	l5 = Fn4103(m, aDA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l5
	if l5 != 0 {
		It = l5
		goto ce
	}
	G = 0
	H = a5
	I = 813
	goto k
ce:
	Iu = 0
	aDB = m.G5
	aDC = *(*int32)(unsafe.Add(a, uint32(aDB)+4))
	aDD = m.Env.PyObject_SetItem(m, It, aDC, a5)
	a = m.M
	if Iu <= aDD {
		goto m9
	}
	aP = 813
	aQ = Iu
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
	Iv = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < Iv {
		goto cf
	}
	Iw = Iv + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = Iw
	if Iw != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, l6)
	a = m.M
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Ix = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Ix {
		goto cg
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = Iy
	if Iy != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
cg:
	dj = m.G1
	aDE = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[302])))
	aDF = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[58])))
	aDG = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[1])))
	aDH = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[303])))
	at = Fn4113(m, dj+825688, aDE, aDF, aDG, aDH)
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
	aDI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, at)
	a = m.M
	l8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDJ = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	aDK = m.G16
	aDL = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(aDL)+uint32(_consts[304])))
	if aDJ != aDK {
		goto na
	}
	aDM = m.Env.PyDict_SetItem(m, l8, Iz, at)
	a = m.M
	IA = aDM
nb:
	if 0 <= IA {
		goto nc
	}
	IB = 0
	c = at
	d = 815
	e = IB
	f = IB
	g = l
	goto a
na:
	aDN = m.Env.PyObject_SetItem(m, l8, Iz, at)
	a = m.M
	IA = aDN
	goto nb
nc:
	IC = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < IC {
		goto ch
	}
	ID = IC + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = ID
	if ID != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
ch:
	aDO = m.G1
	aDP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDQ = *(*int32)(unsafe.Add(a, uint32(aDO)+uint32(_consts[304])))
	IE = m.Env.PyObject_GetItem(m, aDP, aDQ)
	a = m.M
	if IE != 0 {
		a6 = IE
		goto ci
	}
	aDR = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aDS = *(*int32)(unsafe.Add(a, uint32(aDR)+uint32(_consts[304])))
	IF = Fn4103(m, aDS)
	a = m.M
	if IF != 0 {
		a6 = IF
		goto ci
	}
	u = 820
	v = l
	goto f
ci:
	aDT = m.G1
	aDU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aDV = *(*int32)(unsafe.Add(a, uint32(aDT)+uint32(_consts[298])))
	l9 = m.Env.PyObject_GetItem(m, aDU, aDV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l9
	if l9 != 0 {
		IG = l9
		goto cj
	}
	aDW = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aDX = *(*int32)(unsafe.Add(a, uint32(aDW)+uint32(_consts[298])))
	ma = Fn4103(m, aDX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ma
	if ma != 0 {
		IG = ma
		goto cj
	}
	G = 0
	H = a6
	I = 820
	goto k
cj:
	IH = 0
	aDY = m.G47
	aDZ = m.Env.PyObject_SetItem(m, IG, aDY, a6)
	a = m.M
	if !(IH <= aDZ) {
		aP = 820
		aQ = IH
		aR = l
		aS = a6
		goto p
	}
	mb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	II = *(*int32)(unsafe.Add(a, uint32(mb)))
	if 1073741823 < II {
		goto ck
	}
	IJ = II + -1
	*(*int32)(unsafe.Add(a, uint32(mb))) = IJ
	if IJ != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, mb)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	IK = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < IK {
		goto cl
	}
	IL = IK + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = IL
	if IL != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cl:
	dk = m.G1
	aD0 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[305])))
	aD1 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[58])))
	aD2 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[1])))
	aD3 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[306])))
	au = Fn4113(m, dk+825704, aD0, aD1, aD2, aD3)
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
	aD4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, au)
	a = m.M
	md = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aD5 = *(*int32)(unsafe.Add(a, uint32(md)+4))
	aD6 = m.G16
	aD7 = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(aD7)+uint32(_consts[307])))
	if aD5 != aD6 {
		goto nd
	}
	aD8 = m.Env.PyDict_SetItem(m, md, IM, au)
	a = m.M
	IN = aD8
ne:
	if 0 <= IN {
		goto nf
	}
	IO = 0
	c = au
	d = 822
	e = IO
	f = IO
	g = l
	goto a
nd:
	aD9 = m.Env.PyObject_SetItem(m, md, IM, au)
	a = m.M
	IN = aD9
	goto ne
nf:
	IP = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < IP {
		goto cm
	}
	IQ = IP + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = IQ
	if IQ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
cm:
	aEa = m.G1
	aEb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEc = *(*int32)(unsafe.Add(a, uint32(aEa)+uint32(_consts[307])))
	IR = m.Env.PyObject_GetItem(m, aEb, aEc)
	a = m.M
	if IR != 0 {
		a7 = IR
		goto cn
	}
	aEd = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aEe = *(*int32)(unsafe.Add(a, uint32(aEd)+uint32(_consts[307])))
	IS = Fn4103(m, aEe)
	a = m.M
	if IS != 0 {
		a7 = IS
		goto cn
	}
	u = 851
	v = l
	goto f
cn:
	aEf = m.G1
	aEg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEh = *(*int32)(unsafe.Add(a, uint32(aEf)+uint32(_consts[298])))
	me = m.Env.PyObject_GetItem(m, aEg, aEh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = me
	if me != 0 {
		IT = me
		goto co
	}
	aEi = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aEj = *(*int32)(unsafe.Add(a, uint32(aEi)+uint32(_consts[298])))
	mf = Fn4103(m, aEj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mf
	if mf != 0 {
		IT = mf
		goto co
	}
	G = 0
	H = a7
	I = 851
	goto k
co:
	IU = 0
	aEk = m.G26
	aEl = m.Env.PyObject_SetItem(m, IT, aEk, a7)
	a = m.M
	if !(IU <= aEl) {
		aP = 851
		aQ = IU
		aR = l
		aS = a7
		goto p
	}
	mg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	IV = *(*int32)(unsafe.Add(a, uint32(mg)))
	if 1073741823 < IV {
		goto cp
	}
	IW = IV + -1
	*(*int32)(unsafe.Add(a, uint32(mg))) = IW
	if IW != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, mg)
	a = m.M
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	IX = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < IX {
		goto cq
	}
	IY = IX + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = IY
	if IY != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cq:
	dl = m.G1
	aEm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[308])))
	aEn = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[58])))
	aEo = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[1])))
	aEp = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[309])))
	av = Fn4113(m, dl+825720, aEm, aEn, aEo, aEp)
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
	aEq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	mi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEr = *(*int32)(unsafe.Add(a, uint32(mi)+4))
	aEs = m.G16
	aEt = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(aEt)+uint32(_consts[310])))
	if aEr != aEs {
		goto ng
	}
	aEu = m.Env.PyDict_SetItem(m, mi, IZ, av)
	a = m.M
	I0 = aEu
nh:
	if 0 <= I0 {
		goto ni
	}
	I1 = 0
	c = av
	d = 853
	e = I1
	f = I1
	g = l
	goto a
ng:
	aEv = m.Env.PyObject_SetItem(m, mi, IZ, av)
	a = m.M
	I0 = aEv
	goto nh
ni:
	I2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < I2 {
		goto cr
	}
	I3 = I2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = I3
	if I3 != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
cr:
	aEw = m.G1
	aEx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEy = *(*int32)(unsafe.Add(a, uint32(aEw)+uint32(_consts[310])))
	I4 = m.Env.PyObject_GetItem(m, aEx, aEy)
	a = m.M
	if I4 != 0 {
		a8 = I4
		goto cs
	}
	aEz = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aEA = *(*int32)(unsafe.Add(a, uint32(aEz)+uint32(_consts[310])))
	I5 = Fn4103(m, aEA)
	a = m.M
	if I5 != 0 {
		a8 = I5
		goto cs
	}
	u = 858
	v = l
	goto f
cs:
	aEB = m.G1
	aEC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aED = *(*int32)(unsafe.Add(a, uint32(aEB)+uint32(_consts[298])))
	mj = m.Env.PyObject_GetItem(m, aEC, aED)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mj
	if mj != 0 {
		I6 = mj
		goto ct
	}
	aEE = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aEF = *(*int32)(unsafe.Add(a, uint32(aEE)+uint32(_consts[298])))
	mk = Fn4103(m, aEF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mk
	if mk != 0 {
		I6 = mk
		goto ct
	}
	G = 0
	H = a8
	I = 858
	goto k
ct:
	I7 = 0
	aEG = m.G10
	aEH = m.Env.PyObject_SetItem(m, I6, aEG, a8)
	a = m.M
	if !(I7 <= aEH) {
		aP = 858
		aQ = I7
		aR = l
		aS = a8
		goto p
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I8 = *(*int32)(unsafe.Add(a, uint32(ml)))
	if 1073741823 < I8 {
		goto cu
	}
	I9 = I8 + -1
	*(*int32)(unsafe.Add(a, uint32(ml))) = I9
	if I9 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, ml)
	a = m.M
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Ja = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Ja {
		goto cv
	}
	Jb = Ja + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = Jb
	if Jb != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
cv:
	dm = m.G1
	aEI = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[311])))
	aEJ = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[58])))
	aEK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[1])))
	aEL = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[312])))
	aw = Fn4113(m, dm+825736, aEI, aEJ, aEK, aEL)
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
	aEM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	mn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEN = *(*int32)(unsafe.Add(a, uint32(mn)+4))
	aEO = m.G16
	aEP = m.G1
	Jc = *(*int32)(unsafe.Add(a, uint32(aEP)+uint32(_consts[313])))
	if aEN != aEO {
		goto nj
	}
	aEQ = m.Env.PyDict_SetItem(m, mn, Jc, aw)
	a = m.M
	Jd = aEQ
nk:
	if 0 <= Jd {
		goto nl
	}
	Je = 0
	c = aw
	d = 860
	e = Je
	f = Je
	g = l
	goto a
nj:
	aER = m.Env.PyObject_SetItem(m, mn, Jc, aw)
	a = m.M
	Jd = aER
	goto nk
nl:
	Jf = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Jf {
		goto cw
	}
	Jg = Jf + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Jg
	if Jg != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
cw:
	Jh = 874
	dn = m.G1
	aES = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[314])))
	aET = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[58])))
	aEU = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[1])))
	aEV = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[315])))
	ax = Fn4113(m, dn+825752, aES, aET, aEU, aEV)
	a = m.M
	if ax == 0 {
		u = Jh
		v = l
		goto f
	}
	aEW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	mo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aEX = *(*int32)(unsafe.Add(a, uint32(mo)+4))
	aEY = m.G16
	aEZ = m.G1
	Ji = *(*int32)(unsafe.Add(a, uint32(aEZ)+uint32(_consts[316])))
	if aEX != aEY {
		goto nm
	}
	aE0 = m.Env.PyDict_SetItem(m, mo, Ji, ax)
	a = m.M
	Jj = aE0
nn:
	if 0 <= Jj {
		goto no
	}
	r = ax
	s = Jh
	t = l
	goto e
nm:
	aE1 = m.Env.PyObject_SetItem(m, mo, Ji, ax)
	a = m.M
	Jj = aE1
	goto nn
no:
	Jk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Jk {
		goto cx
	}
	Jl = Jk + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Jl
	if Jl != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
cx:
	aE2 = m.G1
	aE3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aE4 = *(*int32)(unsafe.Add(a, uint32(aE2)+uint32(_consts[316])))
	Jm = m.Env.PyObject_GetItem(m, aE3, aE4)
	a = m.M
	if Jm != 0 {
		a9 = Jm
		goto cy
	}
	aE5 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aE6 = *(*int32)(unsafe.Add(a, uint32(aE5)+uint32(_consts[316])))
	Jn = Fn4103(m, aE6)
	a = m.M
	if Jn != 0 {
		a9 = Jn
		goto cy
	}
	u = 884
	v = l
	goto f
cy:
	aE7 = m.G1
	aE8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aE9 = *(*int32)(unsafe.Add(a, uint32(aE7)+uint32(_consts[298])))
	mp = m.Env.PyObject_GetItem(m, aE8, aE9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mp
	if mp != 0 {
		Jo = mp
		goto cz
	}
	aFa = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aFb = *(*int32)(unsafe.Add(a, uint32(aFa)+uint32(_consts[298])))
	mq = Fn4103(m, aFb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mq
	if mq != 0 {
		Jo = mq
		goto cz
	}
	G = 0
	H = a9
	I = 884
	goto k
cz:
	Jp = 0
	aFc = m.G31
	aFd = m.Env.PyObject_SetItem(m, Jo, aFc, a9)
	a = m.M
	if !(Jp <= aFd) {
		aP = 884
		aQ = Jp
		aR = l
		aS = a9
		goto p
	}
	mr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Jq = *(*int32)(unsafe.Add(a, uint32(mr)))
	if 1073741823 < Jq {
		goto cA
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(mr))) = Jr
	if Jr != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, mr)
	a = m.M
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	Js = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < Js {
		goto cB
	}
	Jt = Js + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = Jt
	if Jt != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
cB:
	do = m.G1
	aFe = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[317])))
	aFf = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[58])))
	aFg = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[1])))
	aFh = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[318])))
	ay = Fn4113(m, do+825768, aFe, aFf, aFg, aFh)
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
	aFi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	mt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFj = *(*int32)(unsafe.Add(a, uint32(mt)+4))
	aFk = m.G16
	aFl = m.G1
	Ju = *(*int32)(unsafe.Add(a, uint32(aFl)+uint32(_consts[319])))
	if aFj != aFk {
		goto np
	}
	aFm = m.Env.PyDict_SetItem(m, mt, Ju, ay)
	a = m.M
	Jv = aFm
nq:
	if 0 <= Jv {
		goto nr
	}
	Jw = 0
	c = ay
	d = 886
	e = Jw
	f = Jw
	g = l
	goto a
np:
	aFn = m.Env.PyObject_SetItem(m, mt, Ju, ay)
	a = m.M
	Jv = aFn
	goto nq
nr:
	Jx = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < Jx {
		goto cC
	}
	Jy = Jx + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = Jy
	if Jy != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
cC:
	Jz = 896
	dp = m.G1
	aFo = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[320])))
	aFp = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[58])))
	aFq = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[1])))
	aFr = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[321])))
	az = Fn4113(m, dp+825784, aFo, aFp, aFq, aFr)
	a = m.M
	if az == 0 {
		u = Jz
		v = l
		goto f
	}
	aFs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, az)
	a = m.M
	mu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFt = *(*int32)(unsafe.Add(a, uint32(mu)+4))
	aFu = m.G16
	aFv = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(aFv)+uint32(_consts[322])))
	if aFt != aFu {
		goto ns
	}
	aFw = m.Env.PyDict_SetItem(m, mu, JA, az)
	a = m.M
	JB = aFw
nt:
	if 0 <= JB {
		goto nu
	}
	r = az
	s = Jz
	t = l
	goto e
ns:
	aFx = m.Env.PyObject_SetItem(m, mu, JA, az)
	a = m.M
	JB = aFx
	goto nt
nu:
	JC = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < JC {
		goto cD
	}
	JD = JC + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = JD
	if JD != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
cD:
	aFy = m.G1
	aFz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFA = *(*int32)(unsafe.Add(a, uint32(aFy)+uint32(_consts[322])))
	JE = m.Env.PyObject_GetItem(m, aFz, aFA)
	a = m.M
	if JE != 0 {
		ba = JE
		goto cE
	}
	aFB = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aFC = *(*int32)(unsafe.Add(a, uint32(aFB)+uint32(_consts[322])))
	JF = Fn4103(m, aFC)
	a = m.M
	if JF != 0 {
		ba = JF
		goto cE
	}
	u = 905
	v = l
	goto f
cE:
	aFD = m.G1
	aFE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFF = *(*int32)(unsafe.Add(a, uint32(aFD)+uint32(_consts[298])))
	mv = m.Env.PyObject_GetItem(m, aFE, aFF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mv
	if mv != 0 {
		JG = mv
		goto cF
	}
	aFG = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aFH = *(*int32)(unsafe.Add(a, uint32(aFG)+uint32(_consts[298])))
	mw = Fn4103(m, aFH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mw
	if mw != 0 {
		JG = mw
		goto cF
	}
	G = 0
	H = ba
	I = 905
	goto k
cF:
	JH = 0
	aFI = m.G32
	aFJ = m.Env.PyObject_SetItem(m, JG, aFI, ba)
	a = m.M
	if !(JH <= aFJ) {
		aP = 905
		aQ = JH
		aR = l
		aS = ba
		goto p
	}
	mx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	JI = *(*int32)(unsafe.Add(a, uint32(mx)))
	if 1073741823 < JI {
		goto cG
	}
	JJ = JI + -1
	*(*int32)(unsafe.Add(a, uint32(mx))) = JJ
	if JJ != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, mx)
	a = m.M
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	JK = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < JK {
		goto cH
	}
	JL = JK + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = JL
	if JL != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
cH:
	aFK = m.G1
	aFL = *(*int32)(unsafe.Add(a, uint32(aFK)+uint32(_consts[45])))
	U = Fn4103(m, aFL)
	a = m.M
	if U != 0 {
		goto nv
	}
	anS = 0
nw:
	anT = 0
	c = anS
	d = 907
	e = anT
	f = anT
	g = l
	goto a
nv:
	aFM = m.G18
	if U == aFM {
		goto cI
	}
	aFN = m.G17
	if U == aFN {
		goto cI
	}
	aFO = m.G5
	if U != aFO {
		goto nx
	}
cI:
	aFP = m.G18
	JN = base.B2i32(U == aFP)
ny:
	JO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < JO {
		goto cJ
	}
	JP = JO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = JP
	if JP != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
cJ:
	if JN == 0 {
		goto B
	}
	dq = m.G1
	aFQ = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[323])))
	aFR = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[58])))
	aFS = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[1])))
	aFT = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[324])))
	aA = Fn4113(m, dq+825800, aFQ, aFR, aFS, aFT)
	a = m.M
	if aA != 0 {
		goto nz
	}
	anQ = 0
nA:
	anR = 0
	c = anQ
	d = 908
	e = anR
	f = anR
	g = l
	goto a
nx:
	JM = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if 0 <= JM {
		JN = JM
		goto ny
	}
	anS = U
	goto nw
cK:
	anP = 0
	c = bb
	d = 934
	e = anP
	f = anP
	g = l
	goto a
B:
	dr = m.G1
	aGe = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[325])))
	aGf = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[58])))
	aGg = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[1])))
	aGh = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[326])))
	aB = Fn4113(m, dr+825816, aGe, aGf, aGg, aGh)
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
	aFU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aA)
	a = m.M
	my = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aFV = *(*int32)(unsafe.Add(a, uint32(my)+4))
	aFW = m.G16
	aFX = m.G1
	JQ = *(*int32)(unsafe.Add(a, uint32(aFX)+uint32(_consts[327])))
	if aFV != aFW {
		goto nC
	}
	aFY = m.Env.PyDict_SetItem(m, my, JQ, aA)
	a = m.M
	JR = aFY
nD:
	if 0 <= JR {
		goto nE
	}
	anQ = aA
	goto nA
nC:
	aFZ = m.Env.PyObject_SetItem(m, my, JQ, aA)
	a = m.M
	JR = aFZ
	goto nD
nE:
	JS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < JS {
		goto cL
	}
	JT = JS + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = JT
	if JT != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
cL:
	aF0 = m.G1
	aF1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aF2 = *(*int32)(unsafe.Add(a, uint32(aF0)+uint32(_consts[327])))
	JU = m.Env.PyObject_GetItem(m, aF1, aF2)
	a = m.M
	if JU != 0 {
		bb = JU
		goto cM
	}
	aF3 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aF4 = *(*int32)(unsafe.Add(a, uint32(aF3)+uint32(_consts[327])))
	JV = Fn4103(m, aF4)
	a = m.M
	if JV != 0 {
		bb = JV
		goto cM
	}
	u = 934
	v = l
	goto f
cM:
	aF5 = m.G1
	aF6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aF7 = *(*int32)(unsafe.Add(a, uint32(aF5)+uint32(_consts[298])))
	JW = m.Env.PyObject_GetItem(m, aF6, aF7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = JW
	if JW != 0 {
		goto nF
	}
	aF8 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aF9 = *(*int32)(unsafe.Add(a, uint32(aF8)+uint32(_consts[298])))
	JX = Fn4103(m, aF9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = JX
	if JX == 0 {
		G = 0
		H = bb
		I = 934
		goto k
	}
nF:
	aGa = m.G1
	aGb = *(*int32)(unsafe.Add(a, uint32(aGa)+uint32(_consts[43])))
	mz = Fn4103(m, aGb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mz
	if mz == 0 {
		goto cK
	}
	aGc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aGd = m.Env.PyObject_SetItem(m, aGc, mz, bb)
	a = m.M
	if aGd < 0 {
		goto cK
	}
	mA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	JY = *(*int32)(unsafe.Add(a, uint32(mA)))
	if 1073741823 < JY {
		goto cN
	}
	JZ = JY + -1
	*(*int32)(unsafe.Add(a, uint32(mA))) = JZ
	if JZ != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, mA)
	a = m.M
cN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	mB = *(*int32)(unsafe.Add(a, uint32(b)+56))
	J0 = *(*int32)(unsafe.Add(a, uint32(mB)))
	if 1073741823 < J0 {
		goto cO
	}
	J1 = J0 + -1
	*(*int32)(unsafe.Add(a, uint32(mB))) = J1
	if J1 != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, mB)
	a = m.M
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	J2 = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < J2 {
		goto B
	}
	J3 = J2 + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = J3
	if J3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
	goto B
nB:
	aGi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aB)
	a = m.M
	mD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aGj = *(*int32)(unsafe.Add(a, uint32(mD)+4))
	aGk = m.G16
	aGl = m.G1
	J4 = *(*int32)(unsafe.Add(a, uint32(aGl)+uint32(_consts[328])))
	if aGj != aGk {
		goto nG
	}
	aGm = m.Env.PyDict_SetItem(m, mD, J4, aB)
	a = m.M
	J5 = aGm
nH:
	mE = 0
	if mE <= J5 {
		goto nI
	}
	c = aB
	d = 936
	e = 0
	f = mE
	g = l
	goto a
nG:
	aGn = m.Env.PyObject_SetItem(m, mD, J4, aB)
	a = m.M
	J5 = aGn
	goto nH
nI:
	J6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < J6 {
		goto cP
	}
	J7 = J6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = J7
	if J7 != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
cP:
	aGo = m.G1
	aGp = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aGq = *(*int32)(unsafe.Add(a, uint32(aGo)+uint32(_consts[328])))
	J8 = m.Env.PyObject_GetItem(m, aGp, aGq)
	a = m.M
	if J8 != 0 {
		bL = J8
		goto cQ
	}
	aGr = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aGs = *(*int32)(unsafe.Add(a, uint32(aGr)+uint32(_consts[328])))
	J9 = Fn4103(m, aGs)
	a = m.M
	if J9 != 0 {
		bL = J9
		goto cQ
	}
	u = 957
	v = l
	goto f
cQ:
	aGt = m.G1
	aGu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aGv = *(*int32)(unsafe.Add(a, uint32(aGt)+uint32(_consts[298])))
	mF = m.Env.PyObject_GetItem(m, aGu, aGv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mF
	if mF != 0 {
		Ka = mF
		goto nJ
	}
	aGw = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aGx = *(*int32)(unsafe.Add(a, uint32(aGw)+uint32(_consts[298])))
	mG = Fn4103(m, aGx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mG
	if mG == 0 {
		anO = mE
		goto cR
	}
	Ka = mG
nJ:
	Kb = 0
	aGy = m.G27
	aGz = m.Env.PyObject_SetItem(m, Ka, aGy, bL)
	a = m.M
	if aGz < Kb {
		anO = Kb
		goto cR
	}
	mH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Kc = *(*int32)(unsafe.Add(a, uint32(mH)))
	if 1073741823 < Kc {
		goto cS
	}
	Kd = Kc + -1
	*(*int32)(unsafe.Add(a, uint32(mH))) = Kd
	if Kd != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, mH)
	a = m.M
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Ke = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < Ke {
		goto cT
	}
	Kf = Ke + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = Kf
	if Kf != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cT:
	ds = m.G1
	aGA = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[329])))
	aGB = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[58])))
	aGC = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[1])))
	aGD = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[330])))
	aC = Fn4113(m, ds+825832, aGA, aGB, aGC, aGD)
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
	f = anO
	g = l
	goto a
nK:
	aGE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aC)
	a = m.M
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aGF = *(*int32)(unsafe.Add(a, uint32(mJ)+4))
	aGG = m.G16
	aGH = m.G1
	Kg = *(*int32)(unsafe.Add(a, uint32(aGH)+uint32(_consts[331])))
	if aGF != aGG {
		goto nL
	}
	aGI = m.Env.PyDict_SetItem(m, mJ, Kg, aC)
	a = m.M
	Kh = aGI
nM:
	mK = 0
	if mK <= Kh {
		goto nN
	}
	c = aC
	d = 959
	e = 0
	f = mK
	g = l
	goto a
nL:
	aGJ = m.Env.PyObject_SetItem(m, mJ, Kg, aC)
	a = m.M
	Kh = aGJ
	goto nM
nN:
	Ki = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Ki {
		goto cU
	}
	Kj = Ki + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = Kj
	if Kj != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
cU:
	aGK = m.G1
	aGL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aGM = *(*int32)(unsafe.Add(a, uint32(aGK)+uint32(_consts[331])))
	Kk = m.Env.PyObject_GetItem(m, aGL, aGM)
	a = m.M
	if Kk != 0 {
		bM = Kk
		goto cV
	}
	aGN = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aGO = *(*int32)(unsafe.Add(a, uint32(aGN)+uint32(_consts[331])))
	Kl = Fn4103(m, aGO)
	a = m.M
	if Kl != 0 {
		bM = Kl
		goto cV
	}
	u = 1016
	v = l
	goto f
cV:
	aGP = m.G1
	aGQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aGR = *(*int32)(unsafe.Add(a, uint32(aGP)+uint32(_consts[298])))
	mL = m.Env.PyObject_GetItem(m, aGQ, aGR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mL
	if mL != 0 {
		Km = mL
		goto nO
	}
	aGS = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aGT = *(*int32)(unsafe.Add(a, uint32(aGS)+uint32(_consts[298])))
	mM = Fn4103(m, aGT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mM
	if mM == 0 {
		anN = mK
		goto cW
	}
	Km = mM
nO:
	Kn = 0
	aGU = m.G13
	aGV = m.Env.PyObject_SetItem(m, Km, aGU, bM)
	a = m.M
	if aGV < Kn {
		anN = Kn
		goto cW
	}
	mN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ko = *(*int32)(unsafe.Add(a, uint32(mN)))
	if 1073741823 < Ko {
		goto cX
	}
	Kp = Ko + -1
	*(*int32)(unsafe.Add(a, uint32(mN))) = Kp
	if Kp != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, mN)
	a = m.M
cX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Kq = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < Kq {
		goto cY
	}
	Kr = Kq + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = Kr
	if Kr != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cY:
	dt = m.G1
	aGW = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[332])))
	aGX = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[58])))
	aGY = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[1])))
	aGZ = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[333])))
	aD = Fn4113(m, dt+825848, aGW, aGX, aGY, aGZ)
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
	f = anN
	g = l
	goto a
nP:
	aG0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aD)
	a = m.M
	mP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG1 = *(*int32)(unsafe.Add(a, uint32(mP)+4))
	aG2 = m.G16
	aG3 = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(aG3)+uint32(_consts[334])))
	if aG1 != aG2 {
		goto nQ
	}
	aG4 = m.Env.PyDict_SetItem(m, mP, Ks, aD)
	a = m.M
	Kt = aG4
nR:
	mQ = 0
	if mQ <= Kt {
		goto nS
	}
	c = aD
	d = 1018
	e = 0
	f = mQ
	g = l
	goto a
nQ:
	aG5 = m.Env.PyObject_SetItem(m, mP, Ks, aD)
	a = m.M
	Kt = aG5
	goto nR
nS:
	Ku = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < Ku {
		goto cZ
	}
	Kv = Ku + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = Kv
	if Kv != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
cZ:
	aG6 = m.G1
	aG7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aG8 = *(*int32)(unsafe.Add(a, uint32(aG6)+uint32(_consts[334])))
	Kw = m.Env.PyObject_GetItem(m, aG7, aG8)
	a = m.M
	if Kw != 0 {
		bN = Kw
		goto c0
	}
	aG9 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aHa = *(*int32)(unsafe.Add(a, uint32(aG9)+uint32(_consts[334])))
	Kx = Fn4103(m, aHa)
	a = m.M
	if Kx != 0 {
		bN = Kx
		goto c0
	}
	u = 1027
	v = l
	goto f
c0:
	aHb = m.G1
	aHc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHd = *(*int32)(unsafe.Add(a, uint32(aHb)+uint32(_consts[298])))
	mR = m.Env.PyObject_GetItem(m, aHc, aHd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mR
	if mR != 0 {
		Ky = mR
		goto nT
	}
	aHe = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aHf = *(*int32)(unsafe.Add(a, uint32(aHe)+uint32(_consts[298])))
	mS = Fn4103(m, aHf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mS
	if mS == 0 {
		anM = mQ
		goto c1
	}
	Ky = mS
nT:
	Kz = 0
	aHg = m.G14
	aHh = m.Env.PyObject_SetItem(m, Ky, aHg, bN)
	a = m.M
	if aHh < Kz {
		anM = Kz
		goto c1
	}
	mT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	KA = *(*int32)(unsafe.Add(a, uint32(mT)))
	if 1073741823 < KA {
		goto c2
	}
	KB = KA + -1
	*(*int32)(unsafe.Add(a, uint32(mT))) = KB
	if KB != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, mT)
	a = m.M
c2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	KC = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < KC {
		goto c3
	}
	KD = KC + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = KD
	if KD != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
c3:
	mU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHi = *(*int32)(unsafe.Add(a, uint32(mU)+4))
	aHj = m.G16
	KE = m.G1
	KF = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[335])))
	KG = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[336])))
	if aHi != aHj {
		goto nU
	}
	aHk = m.Env.PyDict_SetItem(m, mU, KG, KF)
	a = m.M
	KH = aHk
nV:
	mV = 0
	if mV <= KH {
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
	f = anM
	g = l
	goto a
nU:
	aHl = m.Env.PyObject_SetItem(m, mU, KG, KF)
	a = m.M
	KH = aHl
	goto nV
nW:
	du = m.G1
	aHm = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[337])))
	aHn = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[58])))
	aHo = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[1])))
	aHp = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[338])))
	aE = Fn4113(m, du+825864, aHm, aHn, aHo, aHp)
	a = m.M
	if aE == 0 {
		KI = 0
		c = KI
		d = 1031
		e = KI
		f = mV
		g = l
		goto a
	}
	aHq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aE)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHr = *(*int32)(unsafe.Add(a, uint32(mW)+4))
	aHs = m.G16
	aHt = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(aHt)+uint32(_consts[339])))
	if aHr != aHs {
		goto nX
	}
	aHu = m.Env.PyDict_SetItem(m, mW, KJ, aE)
	a = m.M
	KK = aHu
nY:
	if 0 <= KK {
		goto nZ
	}
	KL = 0
	c = aE
	d = 1031
	e = KL
	f = KL
	g = l
	goto a
nX:
	aHv = m.Env.PyObject_SetItem(m, mW, KJ, aE)
	a = m.M
	KK = aHv
	goto nY
nZ:
	KM = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < KM {
		goto c4
	}
	KN = KM + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = KN
	if KN != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
c4:
	KO = 1067
	dv = m.G1
	aHw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[340])))
	aHx = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[58])))
	aHy = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[1])))
	aHz = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[341])))
	aF = Fn4113(m, dv+825880, aHw, aHx, aHy, aHz)
	a = m.M
	if aF == 0 {
		u = KO
		v = l
		goto f
	}
	aHA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	mX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHB = *(*int32)(unsafe.Add(a, uint32(mX)+4))
	aHC = m.G16
	aHD = m.G1
	KP = *(*int32)(unsafe.Add(a, uint32(aHD)+uint32(_consts[342])))
	if aHB != aHC {
		goto n0
	}
	aHE = m.Env.PyDict_SetItem(m, mX, KP, aF)
	a = m.M
	KQ = aHE
n1:
	mY = 0
	if mY <= KQ {
		goto n2
	}
	c = aF
	d = KO
	e = 0
	f = mY
	g = l
	goto a
n0:
	aHF = m.Env.PyObject_SetItem(m, mX, KP, aF)
	a = m.M
	KQ = aHF
	goto n1
n2:
	KR = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < KR {
		goto c5
	}
	KS = KR + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = KS
	if KS != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
c5:
	aHG = m.G1
	aHH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHI = *(*int32)(unsafe.Add(a, uint32(aHG)+uint32(_consts[342])))
	KT = m.Env.PyObject_GetItem(m, aHH, aHI)
	a = m.M
	if KT != 0 {
		bO = KT
		goto c6
	}
	aHJ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aHK = *(*int32)(unsafe.Add(a, uint32(aHJ)+uint32(_consts[342])))
	KU = Fn4103(m, aHK)
	a = m.M
	if KU != 0 {
		bO = KU
		goto c6
	}
	u = 1076
	v = l
	goto f
c6:
	aHL = m.G1
	aHM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHN = *(*int32)(unsafe.Add(a, uint32(aHL)+uint32(_consts[298])))
	mZ = m.Env.PyObject_GetItem(m, aHM, aHN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mZ
	if mZ != 0 {
		KV = mZ
		goto n3
	}
	aHO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aHP = *(*int32)(unsafe.Add(a, uint32(aHO)+uint32(_consts[298])))
	m0 = Fn4103(m, aHP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m0
	if m0 == 0 {
		anL = mY
		goto c7
	}
	KV = m0
n3:
	KW = 0
	aHQ = m.G16
	aHR = m.Env.PyObject_SetItem(m, KV, aHQ, bO)
	a = m.M
	if aHR < KW {
		anL = KW
		goto c7
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	KX = *(*int32)(unsafe.Add(a, uint32(m1)))
	if 1073741823 < KX {
		goto c8
	}
	KY = KX + -1
	*(*int32)(unsafe.Add(a, uint32(m1))) = KY
	if KY != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, m1)
	a = m.M
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	KZ = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < KZ {
		goto c9
	}
	K0 = KZ + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = K0
	if K0 != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
c9:
	dw = m.G1
	aHS = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[343])))
	aHT = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[58])))
	aHU = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[1])))
	aHV = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[344])))
	aG = Fn4113(m, dw+825896, aHS, aHT, aHU, aHV)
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
	f = anL
	g = l
	goto a
n4:
	aHW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aG)
	a = m.M
	m3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aHX = *(*int32)(unsafe.Add(a, uint32(m3)+4))
	aHY = m.G16
	aHZ = m.G1
	K1 = *(*int32)(unsafe.Add(a, uint32(aHZ)+uint32(_consts[345])))
	if aHX != aHY {
		goto n5
	}
	aH0 = m.Env.PyDict_SetItem(m, m3, K1, aG)
	a = m.M
	K2 = aH0
n6:
	if 0 <= K2 {
		goto n7
	}
	K3 = 0
	c = aG
	d = 1078
	e = K3
	f = K3
	g = l
	goto a
n5:
	aH1 = m.Env.PyObject_SetItem(m, m3, K1, aG)
	a = m.M
	K2 = aH1
	goto n6
n7:
	K4 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < K4 {
		goto da
	}
	K5 = K4 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = K5
	if K5 != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
da:
	K6 = 1115
	dx = m.G1
	aH2 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[346])))
	aH3 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[58])))
	aH4 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[1])))
	aH5 = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[347])))
	aH = Fn4113(m, dx+825912, aH2, aH3, aH4, aH5)
	a = m.M
	if aH == 0 {
		u = K6
		v = l
		goto f
	}
	aH6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aH)
	a = m.M
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aH7 = *(*int32)(unsafe.Add(a, uint32(m4)+4))
	aH8 = m.G16
	aH9 = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(aH9)+uint32(_consts[348])))
	if aH7 != aH8 {
		goto n8
	}
	aIa = m.Env.PyDict_SetItem(m, m4, K7, aH)
	a = m.M
	K8 = aIa
n9:
	m5 = 0
	if m5 <= K8 {
		goto oa
	}
	c = aH
	d = K6
	e = 0
	f = m5
	g = l
	goto a
n8:
	aIb = m.Env.PyObject_SetItem(m, m4, K7, aH)
	a = m.M
	K8 = aIb
	goto n9
oa:
	K9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < K9 {
		goto db
	}
	La = K9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = La
	if La != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
db:
	aIc = m.G1
	aId = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aIe = *(*int32)(unsafe.Add(a, uint32(aIc)+uint32(_consts[348])))
	Lb = m.Env.PyObject_GetItem(m, aId, aIe)
	a = m.M
	if Lb != 0 {
		bP = Lb
		goto dc
	}
	aIf = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aIg = *(*int32)(unsafe.Add(a, uint32(aIf)+uint32(_consts[348])))
	Lc = Fn4103(m, aIg)
	a = m.M
	if Lc != 0 {
		bP = Lc
		goto dc
	}
	u = 1135
	v = l
	goto f
dc:
	aIh = m.G1
	aIi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aIj = *(*int32)(unsafe.Add(a, uint32(aIh)+uint32(_consts[298])))
	m6 = m.Env.PyObject_GetItem(m, aIi, aIj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m6
	if m6 != 0 {
		Ld = m6
		goto ob
	}
	aIk = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aIl = *(*int32)(unsafe.Add(a, uint32(aIk)+uint32(_consts[298])))
	m7 = Fn4103(m, aIl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = m7
	if m7 == 0 {
		anK = m5
		goto dd
	}
	Ld = m7
ob:
	Le = 0
	aIm = m.G55
	aIn = m.Env.PyObject_SetItem(m, Ld, aIm, bP)
	a = m.M
	if aIn < Le {
		anK = Le
		goto dd
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Lf = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < Lf {
		goto de
	}
	Lg = Lf + -1
	*(*int32)(unsafe.Add(a, uint32(m8))) = Lg
	if Lg != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, m8)
	a = m.M
de:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Lh = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < Lh {
		goto df
	}
	Li = Lh + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = Li
	if Li != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
df:
	dy = m.G1
	aIo = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[349])))
	aIp = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[58])))
	aIq = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[1])))
	aIr = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[350])))
	aI = Fn4113(m, dy+825928, aIo, aIp, aIq, aIr)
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
	f = anK
	g = l
	goto a
oc:
	aIs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aI)
	a = m.M
	na = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aIt = *(*int32)(unsafe.Add(a, uint32(na)+4))
	aIu = m.G16
	aIv = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(aIv)+uint32(_consts[351])))
	if aIt != aIu {
		goto od
	}
	aIw = m.Env.PyDict_SetItem(m, na, Lj, aI)
	a = m.M
	Lk = aIw
oe:
	nb = 0
	if nb <= Lk {
		goto of
	}
	c = aI
	d = 1137
	e = 0
	f = nb
	g = l
	goto a
od:
	aIx = m.Env.PyObject_SetItem(m, na, Lj, aI)
	a = m.M
	Lk = aIx
	goto oe
of:
	Ll = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < Ll {
		goto dg
	}
	Lm = Ll + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = Lm
	if Lm != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
dg:
	aIy = m.G1
	aIz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aIA = *(*int32)(unsafe.Add(a, uint32(aIy)+uint32(_consts[351])))
	Ln = m.Env.PyObject_GetItem(m, aIz, aIA)
	a = m.M
	if Ln != 0 {
		bQ = Ln
		goto dh
	}
	aIB = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aIC = *(*int32)(unsafe.Add(a, uint32(aIB)+uint32(_consts[351])))
	Lo = Fn4103(m, aIC)
	a = m.M
	if Lo != 0 {
		bQ = Lo
		goto dh
	}
	u = 1162
	v = l
	goto f
dh:
	aID = m.G1
	aIE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aIF = *(*int32)(unsafe.Add(a, uint32(aID)+uint32(_consts[298])))
	nc = m.Env.PyObject_GetItem(m, aIE, aIF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nc
	if nc != 0 {
		Lp = nc
		goto og
	}
	aIG = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aIH = *(*int32)(unsafe.Add(a, uint32(aIG)+uint32(_consts[298])))
	nd = Fn4103(m, aIH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nd
	if nd == 0 {
		anJ = nb
		goto di
	}
	Lp = nd
og:
	Lq = 0
	aII = m.G48
	aIJ = m.Env.PyObject_SetItem(m, Lp, aII, bQ)
	a = m.M
	if aIJ < Lq {
		anJ = Lq
		goto di
	}
	ne = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Lr = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < Lr {
		goto dj
	}
	Ls = Lr + -1
	*(*int32)(unsafe.Add(a, uint32(ne))) = Ls
	if Ls != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, ne)
	a = m.M
dj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Lt = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < Lt {
		goto dk
	}
	Lu = Lt + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = Lu
	if Lu != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
dk:
	dz = m.G1
	aIK = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[352])))
	aIL = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[58])))
	aIM = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[1])))
	aIN = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[353])))
	ad = Fn4113(m, dz+825944, aIK, aIL, aIM, aIN)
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
	f = anJ
	g = l
	goto a
oh:
	aIO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	aIP = m.G1
	ng = *(*int32)(unsafe.Add(a, uint32(aIP)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = ng
	Lv = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < Lv {
		goto oi
	}
	*(*int32)(unsafe.Add(a, uint32(ng))) = Lv + 1
oi:
	nh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aIQ = *(*int32)(unsafe.Add(a, uint32(nh)+4))
	aIR = m.G16
	aIS = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(aIS)+uint32(_consts[354])))
	if aIQ != aIR {
		goto oj
	}
	aIT = m.Env.PyDict_SetItem(m, nh, Lw, ad)
	a = m.M
	Lx = aIT
ok:
	if 0 <= Lx {
		goto ol
	}
	Ly = 0
	c = ad
	d = 1164
	e = Ly
	f = Ly
	g = l
	goto a
oj:
	aIU = m.Env.PyObject_SetItem(m, nh, Lw, ad)
	a = m.M
	Lx = aIU
	goto ok
ol:
	Lz = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < Lz {
		goto dl
	}
	LA = Lz + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = LA
	if LA != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
dl:
	LB = 1229
	dA = m.G1
	aIV = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[355])))
	aIW = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[58])))
	aIX = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[1])))
	aIY = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[356])))
	aJ = Fn4113(m, dA+825960, aIV, aIW, aIX, aIY)
	a = m.M
	if aJ == 0 {
		u = LB
		v = l
		goto f
	}
	aIZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	ni = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aI0 = *(*int32)(unsafe.Add(a, uint32(ni)+4))
	aI1 = m.G16
	aI2 = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(aI2)+uint32(_consts[357])))
	if aI0 != aI1 {
		goto om
	}
	aI3 = m.Env.PyDict_SetItem(m, ni, LC, aJ)
	a = m.M
	LD = aI3
on:
	if 0 <= LD {
		goto oo
	}
	r = aJ
	s = LB
	t = l
	goto e
om:
	aI4 = m.Env.PyObject_SetItem(m, ni, LC, aJ)
	a = m.M
	LD = aI4
	goto on
oo:
	LE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < LE {
		goto dm
	}
	LF = LE + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = LF
	if LF != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
dm:
	LG = 1255
	dB = m.G1
	aI5 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[358])))
	aI6 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[58])))
	aI7 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[1])))
	aI8 = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[359])))
	aK = Fn4113(m, dB+825976, aI5, aI6, aI7, aI8)
	a = m.M
	if aK == 0 {
		u = LG
		v = l
		goto f
	}
	aI9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	nj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJa = *(*int32)(unsafe.Add(a, uint32(nj)+4))
	aJb = m.G16
	aJc = m.G1
	LH = *(*int32)(unsafe.Add(a, uint32(aJc)+uint32(_consts[360])))
	if aJa != aJb {
		goto op
	}
	aJd = m.Env.PyDict_SetItem(m, nj, LH, aK)
	a = m.M
	LI = aJd
oq:
	nk = 0
	if nk <= LI {
		goto or
	}
	c = aK
	d = LG
	e = 0
	f = nk
	g = l
	goto a
op:
	aJe = m.Env.PyObject_SetItem(m, nj, LH, aK)
	a = m.M
	LI = aJe
	goto oq
or:
	LJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < LJ {
		goto dn
	}
	LK = LJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = LK
	if LK != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
dn:
	aJf = m.G1
	aJg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJh = *(*int32)(unsafe.Add(a, uint32(aJf)+uint32(_consts[354])))
	LL = m.Env.PyObject_GetItem(m, aJg, aJh)
	a = m.M
	if LL != 0 {
		bc = LL
		goto do
	}
	aJi = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aJj = *(*int32)(unsafe.Add(a, uint32(aJi)+uint32(_consts[354])))
	LM = Fn4103(m, aJj)
	a = m.M
	if LM != 0 {
		bc = LM
		goto do
	}
	u = 1264
	v = l
	goto f
do:
	aJk = m.G1
	aJl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJm = *(*int32)(unsafe.Add(a, uint32(aJk)+uint32(_consts[298])))
	LN = m.Env.PyObject_GetItem(m, aJl, aJm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = LN
	if LN != 0 {
		goto os
	}
	aJn = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aJo = *(*int32)(unsafe.Add(a, uint32(aJn)+uint32(_consts[298])))
	LO = Fn4103(m, aJo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = LO
	if LO == 0 {
		anH = nk
		anI = l
		goto dp
	}
os:
	aJp = m.G1
	aJq = *(*int32)(unsafe.Add(a, uint32(aJp)+uint32(_consts[15])))
	nl = Fn4103(m, aJq)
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
	aQ = anH
	aR = anI
	aS = bc
	goto p
ot:
	LP = 0
	aL = 1
	aJr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aJs = m.Env.PyObject_SetItem(m, aJr, nl, bc)
	a = m.M
	if aJs < LP {
		anH = LP
		anI = aL
		goto dp
	}
	nm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	LQ = *(*int32)(unsafe.Add(a, uint32(nm)))
	if 1073741823 < LQ {
		goto dq
	}
	LR = LQ + -1
	*(*int32)(unsafe.Add(a, uint32(nm))) = LR
	if LR != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, nm)
	a = m.M
dq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	nn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	LS = *(*int32)(unsafe.Add(a, uint32(nn)))
	if 1073741823 < LS {
		goto dr
	}
	LT = LS + -1
	*(*int32)(unsafe.Add(a, uint32(nn))) = LT
	if LT != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, nn)
	a = m.M
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	LU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < LU {
		goto ds
	}
	LV = LU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = LV
	if LV != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
ds:
	aJt = m.G1
	aJu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJv = *(*int32)(unsafe.Add(a, uint32(aJt)+uint32(_consts[360])))
	LW = m.Env.PyObject_GetItem(m, aJu, aJv)
	a = m.M
	if LW != 0 {
		bd = LW
		goto dt
	}
	aJw = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aJx = *(*int32)(unsafe.Add(a, uint32(aJw)+uint32(_consts[360])))
	LX = Fn4103(m, aJx)
	a = m.M
	if LX != 0 {
		bd = LX
		goto dt
	}
	u = 1265
	v = aL
	goto f
dt:
	aJy = m.G1
	aJz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJA = *(*int32)(unsafe.Add(a, uint32(aJy)+uint32(_consts[298])))
	no = m.Env.PyObject_GetItem(m, aJz, aJA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = no
	if no != 0 {
		LY = no
		goto du
	}
	aJB = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aJC = *(*int32)(unsafe.Add(a, uint32(aJB)+uint32(_consts[298])))
	np = Fn4103(m, aJC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = np
	if np != 0 {
		LY = np
		goto du
	}
	G = 0
	H = bd
	I = 1265
	goto k
du:
	LZ = 0
	aJD = m.G8
	aJE = m.Env.PyObject_SetItem(m, LY, aJD, bd)
	a = m.M
	if !(LZ <= aJE) {
		aP = 1265
		aQ = LZ
		aR = aL
		aS = bd
		goto p
	}
	nq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	L0 = *(*int32)(unsafe.Add(a, uint32(nq)))
	if 1073741823 < L0 {
		goto dv
	}
	L3 = L0 + -1
	*(*int32)(unsafe.Add(a, uint32(nq))) = L3
	if L3 != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, nq)
	a = m.M
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	L4 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < L4 {
		goto dw
	}
	L6 = L4 + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = L6
	if L6 != 0 {
		goto dw
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
dw:
	Ma = m.G1
	aJF = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[4])))
	aJG = *(*int32)(unsafe.Add(a, uint32(Ma)+uint32(_consts[264])))
	aJH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aJI = m.G8
	be = Fn4112(m, aJI, aJG, aJF, aJH)
	a = m.M
	if be == 0 {
		y9 = 0
		za = aL
		goto bZ
	}
	aJJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, be)
	a = m.M
	Mb = m.G1
	aJK = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[1])))
	aJL = *(*int32)(unsafe.Add(a, uint32(Mb)+uint32(_consts[264])))
	aJM = m.Env.PyDict_SetItem(m, aJK, aJL, be)
	a = m.M
	if !(0 <= aJM) {
		y9 = be
		za = aL
		goto bZ
	}
	Mc = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Mc {
		goto dx
	}
	Md = Mc + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Md
	if Md != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
dx:
	nr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Me = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741823 < Me {
		goto dy
	}
	Mf = Me + -1
	*(*int32)(unsafe.Add(a, uint32(nr))) = Mf
	if Mf != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
dy:
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dC
	ns = m.G1
	aJN = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[4])))
	Mg = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[361])))
	aJO = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[58])))
	Mh = Fn4111(m, dC, aJN, Mg, Mg, aJO, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Mh
	if Mh == 0 {
		C = 1270
		D = dC
		E = aL
		goto i
	}
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		Mi = 0
		c = Mi
		d = 1272
		e = Mi
		f = dC
		g = aL
		goto a
	}
	aJP = m.G1
	aJQ = *(*int32)(unsafe.Add(a, uint32(aJP)+uint32(_consts[265])))
	aJR = m.G18
	aJS = m.Env.PyDict_SetItem(m, O, aJQ, aJR)
	a = m.M
	if aJS < 0 {
		goto C
	}
	Mj = m.G1
	aJT = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[362])))
	aJU = *(*int32)(unsafe.Add(a, uint32(Mj)+uint32(_consts[363])))
	aJV = m.Env.PyDict_SetItem(m, O, aJT, aJU)
	a = m.M
	if aJV < 0 {
		goto C
	}
	Mk = m.G1
	aJW = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[364])))
	aJX = *(*int32)(unsafe.Add(a, uint32(Mk)+uint32(_consts[365])))
	aJY = m.Env.PyDict_SetItem(m, O, aJW, aJX)
	a = m.M
	if aJY < 0 {
		goto C
	}
	aJZ = m.G1
	aJ0 = *(*int32)(unsafe.Add(a, uint32(aJZ)+uint32(_consts[366])))
	aJ1 = m.G5
	aJ2 = m.Env.PyDict_SetItem(m, O, aJ0, aJ1)
	a = m.M
	if aJ2 < 0 {
		goto C
	}
	dD = m.G1
	aJ3 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[367])))
	aJ4 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[58])))
	aJ5 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[1])))
	aJ6 = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[368])))
	nt = Fn4113(m, dD+825992, aJ3, aJ4, aJ5, aJ6)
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
	anG = 0
	c = O
	d = 1272
	e = anG
	f = anG
	g = aL
	goto a
ou:
	aJ7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nt)
	a = m.M
	aJ8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(aJ8)+68)) = O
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
	aJ9 = *(*int32)(unsafe.Add(a, uint32(nu)+4))
	aKa = m.G16
	aKb = m.G1
	Ml = *(*int32)(unsafe.Add(a, uint32(aKb)+uint32(_consts[65])))
	Mm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aJ9 != aKa {
		goto ov
	}
	aKc = m.Env.PyDict_SetItem(m, nu, Ml, Mm)
	a = m.M
	Mn = aKc
ow:
	Mo = 0
	if Mo <= Mn {
		goto ox
	}
	C = 1272
	D = Mo
	E = 1
	goto i
ov:
	aKd = m.Env.PyObject_SetItem(m, nu, Ml, Mm)
	a = m.M
	Mn = aKd
	goto ow
ox:
	nv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Mp = *(*int32)(unsafe.Add(a, uint32(nv)))
	if 1073741823 < Mp {
		goto dz
	}
	Mq = Mp + -1
	*(*int32)(unsafe.Add(a, uint32(nv))) = Mq
	if Mq != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, nv)
	a = m.M
dz:
	Mr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Mr
	dF = m.G1
	aKe = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[369])))
	aKf = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[58])))
	aKg = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[1])))
	aKh = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[370])))
	nw = Fn4113(m, dF+826008, aKe, aKf, aKg, aKh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nw
	if nw == 0 {
		j = Mr
		k = 1320
		goto c
	}
	aKi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nw)
	a = m.M
	nx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aKj = *(*int32)(unsafe.Add(a, uint32(nx)+4))
	aKk = m.G16
	aKl = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(aKl)+uint32(_consts[40])))
	Mt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aKj != aKk {
		goto oy
	}
	aKm = m.Env.PyDict_SetItem(m, nx, Ms, Mt)
	a = m.M
	Mu = aKm
oz:
	Mv = 0
	if Mv <= Mu {
		goto oA
	}
	C = 1320
	D = Mv
	E = 1
	goto i
oy:
	aKn = m.Env.PyObject_SetItem(m, nx, Ms, Mt)
	a = m.M
	Mu = aKn
	goto oz
oA:
	ny = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Mw = *(*int32)(unsafe.Add(a, uint32(ny)))
	if 1073741823 < Mw {
		goto dA
	}
	Mx = Mw + -1
	*(*int32)(unsafe.Add(a, uint32(ny))) = Mx
	if Mx != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, ny)
	a = m.M
dA:
	My = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = My
	dG = m.G1
	aKo = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[371])))
	aKp = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[58])))
	aKq = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[1])))
	aKr = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[372])))
	nz = Fn4113(m, dG+826024, aKo, aKp, aKq, aKr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nz
	if nz == 0 {
		j = My
		k = 1351
		goto c
	}
	aKs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nz)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aKt = *(*int32)(unsafe.Add(a, uint32(nA)+4))
	aKu = m.G16
	aKv = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(aKv)+uint32(_consts[373])))
	MA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aKt != aKu {
		goto oB
	}
	aKw = m.Env.PyDict_SetItem(m, nA, Mz, MA)
	a = m.M
	MB = aKw
oC:
	MC = 0
	if MC <= MB {
		goto oD
	}
	C = 1351
	D = MC
	E = 1
	goto i
oB:
	aKx = m.Env.PyObject_SetItem(m, nA, Mz, MA)
	a = m.M
	MB = aKx
	goto oC
oD:
	nB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	MD = *(*int32)(unsafe.Add(a, uint32(nB)))
	if 1073741823 < MD {
		goto dB
	}
	ME = MD + -1
	*(*int32)(unsafe.Add(a, uint32(nB))) = ME
	if ME != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, nB)
	a = m.M
dB:
	MF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = MF
	dH = m.G1
	aKy = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[374])))
	aKz = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[58])))
	aKA = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[1])))
	aKB = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[375])))
	nC = Fn4113(m, dH+826040, aKy, aKz, aKA, aKB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nC
	if nC == 0 {
		j = MF
		k = 1357
		goto c
	}
	aKC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nC)
	a = m.M
	nD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aKD = *(*int32)(unsafe.Add(a, uint32(nD)+4))
	aKE = m.G16
	aKF = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(aKF)+uint32(_consts[376])))
	MH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aKD != aKE {
		goto oE
	}
	aKG = m.Env.PyDict_SetItem(m, nD, MG, MH)
	a = m.M
	MI = aKG
oF:
	MJ = 0
	if MJ <= MI {
		goto oG
	}
	C = 1357
	D = MJ
	E = 1
	goto i
oE:
	aKH = m.Env.PyObject_SetItem(m, nD, MG, MH)
	a = m.M
	MI = aKH
	goto oF
oG:
	nE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	MK = *(*int32)(unsafe.Add(a, uint32(nE)))
	if 1073741823 < MK {
		goto dC
	}
	ML = MK + -1
	*(*int32)(unsafe.Add(a, uint32(nE))) = ML
	if ML != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, nE)
	a = m.M
dC:
	MM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = MM
	gf = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gf
	if gf == 0 {
		j = MM
		k = 1360
		goto c
	}
	nF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aKI = *(*int32)(unsafe.Add(a, uint32(nF)+4))
	aKJ = m.G16
	aKK = m.G1
	MN = *(*int32)(unsafe.Add(a, uint32(aKK)+uint32(_consts[298])))
	if aKI != aKJ {
		goto oH
	}
	aKL = m.Env.PyDict_SetItem(m, nF, MN, gf)
	a = m.M
	MO = aKL
oI:
	MP = 0
	if MP <= MO {
		goto oJ
	}
	C = 1360
	D = MP
	E = 1
	goto i
oH:
	aKM = m.Env.PyObject_SetItem(m, nF, MN, gf)
	a = m.M
	MO = aKM
	goto oI
oJ:
	nG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	MQ = *(*int32)(unsafe.Add(a, uint32(nG)))
	if 1073741823 < MQ {
		goto dD
	}
	MR = MQ + -1
	*(*int32)(unsafe.Add(a, uint32(nG))) = MR
	if MR != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, nG)
	a = m.M
dD:
	MS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = MS
	dI = m.G1
	aKN = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[377])))
	aKO = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[58])))
	aKP = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[1])))
	aKQ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[378])))
	nH = Fn4113(m, dI+826056, aKN, aKO, aKP, aKQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nH
	if nH == 0 {
		j = MS
		k = 1362
		goto c
	}
	aKR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nH)
	a = m.M
	nI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aKS = *(*int32)(unsafe.Add(a, uint32(nI)+4))
	aKT = m.G16
	aKU = m.G1
	MT = *(*int32)(unsafe.Add(a, uint32(aKU)+uint32(_consts[379])))
	MU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aKS != aKT {
		goto oK
	}
	aKV = m.Env.PyDict_SetItem(m, nI, MT, MU)
	a = m.M
	MV = aKV
oL:
	MW = 0
	gg = 1
	if MW <= MV {
		goto oM
	}
	C = 1362
	D = MW
	E = gg
	goto i
oK:
	aKW = m.Env.PyObject_SetItem(m, nI, MT, MU)
	a = m.M
	MV = aKW
	goto oL
oM:
	nJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	MX = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < MX {
		goto dE
	}
	MY = MX + -1
	*(*int32)(unsafe.Add(a, uint32(nJ))) = MY
	if MY != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, nJ)
	a = m.M
dE:
	MZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = MZ
	aKX = m.G1
	aKY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aKZ = *(*int32)(unsafe.Add(a, uint32(aKX)+uint32(_consts[379])))
	M0 = m.Env.PyObject_GetItem(m, aKY, aKZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = M0
	if M0 != 0 {
		goto oN
	}
	aK0 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aK1 = *(*int32)(unsafe.Add(a, uint32(aK0)+uint32(_consts[379])))
	M1 = Fn4103(m, aK1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = M1
	if M1 == 0 {
		j = MZ
		k = 1367
		goto c
	}
oN:
	aK2 = m.G1
	aK3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aK4 = *(*int32)(unsafe.Add(a, uint32(aK2)+uint32(_consts[298])))
	M2 = m.Env.PyObject_GetItem(m, aK3, aK4)
	a = m.M
	if M2 != 0 {
		bf = M2
		goto dF
	}
	aK5 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aK6 = *(*int32)(unsafe.Add(a, uint32(aK5)+uint32(_consts[298])))
	M3 = Fn4103(m, aK6)
	a = m.M
	if M3 != 0 {
		bf = M3
		goto dF
	}
	u = 1367
	v = gg
	goto f
dF:
	aK7 = m.G1
	aK8 = *(*int32)(unsafe.Add(a, uint32(aK7)+uint32(_consts[152])))
	nK = Fn4103(m, aK8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = nK
	M4 = 1367
	if nK == 0 {
		M5 = 0
		c = bf
		d = M4
		e = M5
		f = M5
		g = gg
		goto a
	}
	nL = 0
	M6 = Fn4116(m, nK, nL, nL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = M6
	if M6 == nL {
		goto dG
	}
	nM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	M7 = *(*int32)(unsafe.Add(a, uint32(nM)))
	if 1073741823 < M7 {
		goto dH
	}
	M8 = M7 + -1
	*(*int32)(unsafe.Add(a, uint32(nM))) = M8
	if M8 != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, nM)
	a = m.M
dH:
	M9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = M9
	aK9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aLa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aLb = m.Env.PyObject_SetItem(m, bf, aK9, aLa)
	a = m.M
	if aLb < M9 {
		goto dG
	}
	Na = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Na {
		goto dI
	}
	Nb = Na + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = Nb
	if Nb != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
dI:
	nN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Nc = *(*int32)(unsafe.Add(a, uint32(nN)))
	if 1073741823 < Nc {
		goto dJ
	}
	Nd = Nc + -1
	*(*int32)(unsafe.Add(a, uint32(nN))) = Nd
	if Nd != 0 {
		goto dJ
	}
	m.Env.X_Py_Dealloc(m, nN)
	a = m.M
dJ:
	Ne = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ne
	nO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Nf = *(*int32)(unsafe.Add(a, uint32(nO)))
	if 1073741823 < Nf {
		goto dK
	}
	Ng = Nf + -1
	*(*int32)(unsafe.Add(a, uint32(nO))) = Ng
	if Ng != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, nO)
	a = m.M
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dJ = m.G1
	aLc = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[380])))
	aLd = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[58])))
	aLe = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[1])))
	aLf = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[381])))
	nP = Fn4113(m, dJ+826072, aLc, aLd, aLe, aLf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nP
	if nP != 0 {
		goto oO
	}
	j = Ne
	k = 1369
	goto c
dG:
	r = bf
	s = M4
	t = gg
	goto e
oO:
	aLg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nP)
	a = m.M
	nQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLh = *(*int32)(unsafe.Add(a, uint32(nQ)+4))
	aLi = m.G16
	aLj = m.G1
	Nh = *(*int32)(unsafe.Add(a, uint32(aLj)+uint32(_consts[251])))
	Ni = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aLh != aLi {
		goto oP
	}
	aLk = m.Env.PyDict_SetItem(m, nQ, Nh, Ni)
	a = m.M
	Nj = aLk
oQ:
	Nk = 0
	dK = 1
	if Nk <= Nj {
		goto oR
	}
	C = 1369
	D = Nk
	E = dK
	goto i
oP:
	aLl = m.Env.PyObject_SetItem(m, nQ, Nh, Ni)
	a = m.M
	Nj = aLl
	goto oQ
oR:
	nR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Nl = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < Nl {
		goto dL
	}
	Nm = Nl + -1
	*(*int32)(unsafe.Add(a, uint32(nR))) = Nm
	if Nm != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, nR)
	a = m.M
dL:
	Nn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Nn
	aLm = m.G1
	aLn = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLo = *(*int32)(unsafe.Add(a, uint32(aLm)+uint32(_consts[251])))
	No = m.Env.PyObject_GetItem(m, aLn, aLo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = No
	if No != 0 {
		goto oS
	}
	aLp = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aLq = *(*int32)(unsafe.Add(a, uint32(aLp)+uint32(_consts[251])))
	Np = Fn4103(m, aLq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Np
	if Np == 0 {
		j = Nn
		k = 1374
		goto c
	}
oS:
	aLr = m.G1
	aLs = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLt = *(*int32)(unsafe.Add(a, uint32(aLr)+uint32(_consts[298])))
	Nq = m.Env.PyObject_GetItem(m, aLs, aLt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Nq
	if Nq != 0 {
		goto oT
	}
	aLu = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aLv = *(*int32)(unsafe.Add(a, uint32(aLu)+uint32(_consts[298])))
	Nr = Fn4103(m, aLv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Nr
	if Nr == 0 {
		u = 1374
		v = dK
		goto f
	}
oT:
	nS = 1374
	aLw = m.G1
	aLx = *(*int32)(unsafe.Add(a, uint32(aLw)+uint32(_consts[199])))
	bR = Fn4103(m, aLx)
	a = m.M
	if bR == 0 {
		u = nS
		v = dK
		goto f
	}
	Ns = 0
	Nt = Fn4116(m, bR, Ns, Ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Nt
	if Nt == 0 {
		r = bR
		s = nS
		t = dK
		goto e
	}
	Nu = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < Nu {
		goto dM
	}
	Nv = Nu + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = Nv
	if Nv != 0 {
		goto dM
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
dM:
	gh = 0
	aLy = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aLz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aLA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aLB = m.Env.PyObject_SetItem(m, aLy, aLz, aLA)
	a = m.M
	if aLB < gh {
		c = gh
		d = nS
		e = gh
		f = gh
		g = dK
		goto a
	}
	nT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Nw = *(*int32)(unsafe.Add(a, uint32(nT)))
	if 1073741823 < Nw {
		goto dN
	}
	Nx = Nw + -1
	*(*int32)(unsafe.Add(a, uint32(nT))) = Nx
	if Nx != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, nT)
	a = m.M
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	nU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ny = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < Ny {
		goto dO
	}
	Nz = Ny + -1
	*(*int32)(unsafe.Add(a, uint32(nU))) = Nz
	if Nz != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, nU)
	a = m.M
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	nV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	NA = *(*int32)(unsafe.Add(a, uint32(nV)))
	if 1073741823 < NA {
		goto dP
	}
	NB = NA + -1
	*(*int32)(unsafe.Add(a, uint32(nV))) = NB
	if NB != 0 {
		goto dP
	}
	m.Env.X_Py_Dealloc(m, nV)
	a = m.M
dP:
	NC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = NC
	dL = m.G1
	aLC = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[382])))
	aLD = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[58])))
	aLE = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[1])))
	aLF = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[383])))
	nW = Fn4113(m, dL+826088, aLC, aLD, aLE, aLF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = nW
	if nW == 0 {
		j = NC
		k = 1376
		goto c
	}
	aLG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, nW)
	a = m.M
	nX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLH = *(*int32)(unsafe.Add(a, uint32(nX)+4))
	aLI = m.G16
	aLJ = m.G1
	ND = *(*int32)(unsafe.Add(a, uint32(aLJ)+uint32(_consts[384])))
	NE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aLH != aLI {
		goto oU
	}
	aLK = m.Env.PyDict_SetItem(m, nX, ND, NE)
	a = m.M
	NF = aLK
oV:
	NG = 0
	dM = 1
	if NG <= NF {
		goto oW
	}
	C = 1376
	D = NG
	E = dM
	goto i
oU:
	aLL = m.Env.PyObject_SetItem(m, nX, ND, NE)
	a = m.M
	NF = aLL
	goto oV
oW:
	nY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	NH = *(*int32)(unsafe.Add(a, uint32(nY)))
	if 1073741823 < NH {
		goto dQ
	}
	NI = NH + -1
	*(*int32)(unsafe.Add(a, uint32(nY))) = NI
	if NI != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, nY)
	a = m.M
dQ:
	NJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = NJ
	aLM = m.G1
	aLN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLO = *(*int32)(unsafe.Add(a, uint32(aLM)+uint32(_consts[384])))
	NK = m.Env.PyObject_GetItem(m, aLN, aLO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = NK
	if NK != 0 {
		goto oX
	}
	aLP = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aLQ = *(*int32)(unsafe.Add(a, uint32(aLP)+uint32(_consts[384])))
	NL = Fn4103(m, aLQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = NL
	if NL == 0 {
		j = NJ
		k = 1383
		goto c
	}
oX:
	aLR = m.G1
	aLS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aLT = *(*int32)(unsafe.Add(a, uint32(aLR)+uint32(_consts[298])))
	NM = m.Env.PyObject_GetItem(m, aLS, aLT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = NM
	if NM != 0 {
		goto oY
	}
	aLU = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aLV = *(*int32)(unsafe.Add(a, uint32(aLU)+uint32(_consts[298])))
	NN = Fn4103(m, aLV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = NN
	if NN == 0 {
		u = 1383
		v = dM
		goto f
	}
oY:
	aLW = m.G1
	aLX = *(*int32)(unsafe.Add(a, uint32(aLW)+uint32(_consts[90])))
	nZ = Fn4103(m, aLX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nZ
	n0 = 1383
	if nZ == 0 {
		u = n0
		v = dM
		goto f
	}
	n1 = 0
	bS = Fn4116(m, nZ, n1, n1)
	a = m.M
	if bS == n1 {
		x = n0
		y = dM
		goto g
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	NO = *(*int32)(unsafe.Add(a, uint32(n2)))
	if 1073741823 < NO {
		goto dR
	}
	NP = NO + -1
	*(*int32)(unsafe.Add(a, uint32(n2))) = NP
	if NP != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, n2)
	a = m.M
dR:
	NQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = NQ
	aLY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aLZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aL0 = m.Env.PyObject_SetItem(m, aLY, bS, aLZ)
	a = m.M
	if !(NQ <= aL0) {
		r = bS
		s = n0
		t = dM
		goto e
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	NR = *(*int32)(unsafe.Add(a, uint32(n3)))
	if 1073741823 < NR {
		goto dS
	}
	NS = NR + -1
	*(*int32)(unsafe.Add(a, uint32(n3))) = NS
	if NS != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, n3)
	a = m.M
dS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	NT = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < NT {
		goto dT
	}
	NU = NT + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = NU
	if NU != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
dT:
	n4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	NV = *(*int32)(unsafe.Add(a, uint32(n4)))
	if 1073741823 < NV {
		goto dU
	}
	NW = NV + -1
	*(*int32)(unsafe.Add(a, uint32(n4))) = NW
	if NW != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, n4)
	a = m.M
dU:
	NX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = NX
	dN = m.G1
	aL1 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[385])))
	aL2 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[58])))
	aL3 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	aL4 = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[386])))
	n5 = Fn4113(m, dN+826104, aL1, aL2, aL3, aL4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n5
	if n5 == 0 {
		j = NX
		k = 1385
		goto c
	}
	aL5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n5)
	a = m.M
	n6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aL6 = *(*int32)(unsafe.Add(a, uint32(n6)+4))
	aL7 = m.G16
	aL8 = m.G1
	NY = *(*int32)(unsafe.Add(a, uint32(aL8)+uint32(_consts[387])))
	NZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aL6 != aL7 {
		goto oZ
	}
	aL9 = m.Env.PyDict_SetItem(m, n6, NY, NZ)
	a = m.M
	N0 = aL9
o0:
	N1 = 0
	gi = 1
	if N1 <= N0 {
		goto o1
	}
	C = 1385
	D = N1
	E = gi
	goto i
oZ:
	aMa = m.Env.PyObject_SetItem(m, n6, NY, NZ)
	a = m.M
	N0 = aMa
	goto o0
o1:
	n7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N2 = *(*int32)(unsafe.Add(a, uint32(n7)))
	if 1073741823 < N2 {
		goto dV
	}
	N3 = N2 + -1
	*(*int32)(unsafe.Add(a, uint32(n7))) = N3
	if N3 != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, n7)
	a = m.M
dV:
	N4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N4
	aMb = m.G1
	aMc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aMd = *(*int32)(unsafe.Add(a, uint32(aMb)+uint32(_consts[387])))
	N5 = m.Env.PyObject_GetItem(m, aMc, aMd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N5
	if N5 != 0 {
		goto o2
	}
	aMe = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aMf = *(*int32)(unsafe.Add(a, uint32(aMe)+uint32(_consts[387])))
	N6 = Fn4103(m, aMf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N6
	if N6 == 0 {
		j = N4
		k = 1388
		goto c
	}
o2:
	aMg = m.G1
	aMh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aMi = *(*int32)(unsafe.Add(a, uint32(aMg)+uint32(_consts[298])))
	N7 = m.Env.PyObject_GetItem(m, aMh, aMi)
	a = m.M
	if N7 != 0 {
		bg = N7
		goto dW
	}
	aMj = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aMk = *(*int32)(unsafe.Add(a, uint32(aMj)+uint32(_consts[298])))
	N8 = Fn4103(m, aMk)
	a = m.M
	if N8 != 0 {
		bg = N8
		goto dW
	}
	u = 1388
	v = gi
	goto f
dW:
	aMl = m.G1
	aMm = *(*int32)(unsafe.Add(a, uint32(aMl)+uint32(_consts[92])))
	n8 = Fn4103(m, aMm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n8
	N9 = 1388
	if n8 == 0 {
		Oa = 0
		c = bg
		d = N9
		e = Oa
		f = Oa
		g = gi
		goto a
	}
	n9 = 0
	Ob = Fn4116(m, n8, n9, n9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ob
	if Ob == n9 {
		goto dX
	}
	oa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Oc = *(*int32)(unsafe.Add(a, uint32(oa)))
	if 1073741823 < Oc {
		goto dY
	}
	Od = Oc + -1
	*(*int32)(unsafe.Add(a, uint32(oa))) = Od
	if Od != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, oa)
	a = m.M
dY:
	Oe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Oe
	aMn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aMo = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aMp = m.Env.PyObject_SetItem(m, bg, aMn, aMo)
	a = m.M
	if aMp < Oe {
		goto dX
	}
	Of = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Of {
		goto dZ
	}
	Og = Of + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Og
	if Og != 0 {
		goto dZ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
dZ:
	ob = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Oh = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1073741823 < Oh {
		goto d0
	}
	Oi = Oh + -1
	*(*int32)(unsafe.Add(a, uint32(ob))) = Oi
	if Oi != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, ob)
	a = m.M
d0:
	Oj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Oj
	oc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ok = *(*int32)(unsafe.Add(a, uint32(oc)))
	if 1073741823 < Ok {
		goto d1
	}
	Ol = Ok + -1
	*(*int32)(unsafe.Add(a, uint32(oc))) = Ol
	if Ol != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, oc)
	a = m.M
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dO = m.G1
	aMq = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[388])))
	aMr = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[58])))
	aMs = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[1])))
	aMt = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[389])))
	od = Fn4113(m, dO+826120, aMq, aMr, aMs, aMt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = od
	if od != 0 {
		goto o3
	}
	j = Oj
	k = 1390
	goto c
dX:
	r = bg
	s = N9
	t = gi
	goto e
o3:
	aMu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, od)
	a = m.M
	oe = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aMv = *(*int32)(unsafe.Add(a, uint32(oe)+4))
	aMw = m.G16
	aMx = m.G1
	Om = *(*int32)(unsafe.Add(a, uint32(aMx)+uint32(_consts[390])))
	On = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aMv != aMw {
		goto o4
	}
	aMy = m.Env.PyDict_SetItem(m, oe, Om, On)
	a = m.M
	Oo = aMy
o5:
	Op = 0
	dP = 1
	if Op <= Oo {
		goto o6
	}
	C = 1390
	D = Op
	E = dP
	goto i
o4:
	aMz = m.Env.PyObject_SetItem(m, oe, Om, On)
	a = m.M
	Oo = aMz
	goto o5
o6:
	of = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Oq = *(*int32)(unsafe.Add(a, uint32(of)))
	if 1073741823 < Oq {
		goto d2
	}
	Or = Oq + -1
	*(*int32)(unsafe.Add(a, uint32(of))) = Or
	if Or != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, of)
	a = m.M
d2:
	Os = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Os
	aMA = m.G1
	aMB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aMC = *(*int32)(unsafe.Add(a, uint32(aMA)+uint32(_consts[390])))
	Ot = m.Env.PyObject_GetItem(m, aMB, aMC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ot
	if Ot != 0 {
		goto o7
	}
	aMD = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aME = *(*int32)(unsafe.Add(a, uint32(aMD)+uint32(_consts[390])))
	Ou = Fn4103(m, aME)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ou
	if Ou == 0 {
		j = Os
		k = 1392
		goto c
	}
o7:
	aMF = m.G1
	aMG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aMH = *(*int32)(unsafe.Add(a, uint32(aMF)+uint32(_consts[298])))
	Ov = m.Env.PyObject_GetItem(m, aMG, aMH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ov
	if Ov != 0 {
		goto o8
	}
	aMI = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aMJ = *(*int32)(unsafe.Add(a, uint32(aMI)+uint32(_consts[298])))
	Ow = Fn4103(m, aMJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ow
	if Ow == 0 {
		u = 1392
		v = dP
		goto f
	}
o8:
	og = 1392
	aMK = m.G1
	aML = *(*int32)(unsafe.Add(a, uint32(aMK)+uint32(_consts[88])))
	bT = Fn4103(m, aML)
	a = m.M
	if bT == 0 {
		u = og
		v = dP
		goto f
	}
	Ox = 0
	Oy = Fn4116(m, bT, Ox, Ox)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Oy
	if Oy == 0 {
		r = bT
		s = og
		t = dP
		goto e
	}
	Oz = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < Oz {
		goto d3
	}
	OA = Oz + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = OA
	if OA != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
d3:
	gj = 0
	aMM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aMN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aMO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aMP = m.Env.PyObject_SetItem(m, aMM, aMN, aMO)
	a = m.M
	if aMP < gj {
		c = gj
		d = og
		e = gj
		f = gj
		g = dP
		goto a
	}
	oh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	OB = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < OB {
		goto d4
	}
	OC = OB + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = OC
	if OC != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
d4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	oi = *(*int32)(unsafe.Add(a, uint32(b)+56))
	OD = *(*int32)(unsafe.Add(a, uint32(oi)))
	if 1073741823 < OD {
		goto d5
	}
	OE = OD + -1
	*(*int32)(unsafe.Add(a, uint32(oi))) = OE
	if OE != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, oi)
	a = m.M
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	oj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	OF = *(*int32)(unsafe.Add(a, uint32(oj)))
	if 1073741823 < OF {
		goto d6
	}
	OG = OF + -1
	*(*int32)(unsafe.Add(a, uint32(oj))) = OG
	if OG != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, oj)
	a = m.M
d6:
	OH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = OH
	dQ = m.G1
	aMQ = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[391])))
	aMR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[58])))
	aMS = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[1])))
	aMT = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[392])))
	ok = Fn4113(m, dQ+826136, aMQ, aMR, aMS, aMT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ok
	if ok == 0 {
		j = OH
		k = 1394
		goto c
	}
	aMU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ok)
	a = m.M
	ol = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aMV = *(*int32)(unsafe.Add(a, uint32(ol)+4))
	aMW = m.G16
	aMX = m.G1
	OI = *(*int32)(unsafe.Add(a, uint32(aMX)+uint32(_consts[393])))
	OJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aMV != aMW {
		goto o9
	}
	aMY = m.Env.PyDict_SetItem(m, ol, OI, OJ)
	a = m.M
	OK = aMY
pa:
	OL = 0
	dR = 1
	if OL <= OK {
		goto pb
	}
	C = 1394
	D = OL
	E = dR
	goto i
o9:
	aMZ = m.Env.PyObject_SetItem(m, ol, OI, OJ)
	a = m.M
	OK = aMZ
	goto pa
pb:
	om = *(*int32)(unsafe.Add(a, uint32(b)+72))
	OM = *(*int32)(unsafe.Add(a, uint32(om)))
	if 1073741823 < OM {
		goto d7
	}
	ON = OM + -1
	*(*int32)(unsafe.Add(a, uint32(om))) = ON
	if ON != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, om)
	a = m.M
d7:
	OO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = OO
	aM0 = m.G1
	aM1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aM2 = *(*int32)(unsafe.Add(a, uint32(aM0)+uint32(_consts[393])))
	OP = m.Env.PyObject_GetItem(m, aM1, aM2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = OP
	if OP != 0 {
		goto pc
	}
	aM3 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aM4 = *(*int32)(unsafe.Add(a, uint32(aM3)+uint32(_consts[393])))
	OQ = Fn4103(m, aM4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = OQ
	if OQ == 0 {
		j = OO
		k = 1396
		goto c
	}
pc:
	aM5 = m.G1
	aM6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aM7 = *(*int32)(unsafe.Add(a, uint32(aM5)+uint32(_consts[298])))
	OR = m.Env.PyObject_GetItem(m, aM6, aM7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = OR
	if OR != 0 {
		goto pd
	}
	aM8 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aM9 = *(*int32)(unsafe.Add(a, uint32(aM8)+uint32(_consts[298])))
	OS = Fn4103(m, aM9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = OS
	if OS == 0 {
		u = 1396
		v = dR
		goto f
	}
pd:
	aNa = m.G1
	aNb = *(*int32)(unsafe.Add(a, uint32(aNa)+uint32(_consts[170])))
	on = Fn4103(m, aNb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = on
	oo = 1396
	if on == 0 {
		u = oo
		v = dR
		goto f
	}
	op = 0
	bU = Fn4116(m, on, op, op)
	a = m.M
	if bU == op {
		x = oo
		y = dR
		goto g
	}
	oq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	OT = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < OT {
		goto d8
	}
	OU = OT + -1
	*(*int32)(unsafe.Add(a, uint32(oq))) = OU
	if OU != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, oq)
	a = m.M
d8:
	OV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = OV
	aNc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aNd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aNe = m.Env.PyObject_SetItem(m, aNc, bU, aNd)
	a = m.M
	if !(OV <= aNe) {
		r = bU
		s = oo
		t = dR
		goto e
	}
	or = *(*int32)(unsafe.Add(a, uint32(b)+56))
	OW = *(*int32)(unsafe.Add(a, uint32(or)))
	if 1073741823 < OW {
		goto d9
	}
	OX = OW + -1
	*(*int32)(unsafe.Add(a, uint32(or))) = OX
	if OX != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, or)
	a = m.M
d9:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	OY = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < OY {
		goto ea
	}
	OZ = OY + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = OZ
	if OZ != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
ea:
	os = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O0 = *(*int32)(unsafe.Add(a, uint32(os)))
	if 1073741823 < O0 {
		goto eb
	}
	O1 = O0 + -1
	*(*int32)(unsafe.Add(a, uint32(os))) = O1
	if O1 != 0 {
		goto eb
	}
	m.Env.X_Py_Dealloc(m, os)
	a = m.M
eb:
	O2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O2
	dS = m.G1
	aNf = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[394])))
	aNg = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[58])))
	aNh = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[1])))
	aNi = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[395])))
	ot = Fn4113(m, dS+826152, aNf, aNg, aNh, aNi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ot
	if ot == 0 {
		j = O2
		k = 1398
		goto c
	}
	aNj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ot)
	a = m.M
	ou = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aNk = *(*int32)(unsafe.Add(a, uint32(ou)+4))
	aNl = m.G16
	aNm = m.G1
	O3 = *(*int32)(unsafe.Add(a, uint32(aNm)+uint32(_consts[396])))
	O4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aNk != aNl {
		goto pe
	}
	aNn = m.Env.PyDict_SetItem(m, ou, O3, O4)
	a = m.M
	O5 = aNn
pf:
	O6 = 0
	gk = 1
	if O6 <= O5 {
		goto pg
	}
	C = 1398
	D = O6
	E = gk
	goto i
pe:
	aNo = m.Env.PyObject_SetItem(m, ou, O3, O4)
	a = m.M
	O5 = aNo
	goto pf
pg:
	ov = *(*int32)(unsafe.Add(a, uint32(b)+72))
	O7 = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < O7 {
		goto ec
	}
	O8 = O7 + -1
	*(*int32)(unsafe.Add(a, uint32(ov))) = O8
	if O8 != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, ov)
	a = m.M
ec:
	O9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O9
	aNp = m.G1
	aNq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aNr = *(*int32)(unsafe.Add(a, uint32(aNp)+uint32(_consts[396])))
	Pa = m.Env.PyObject_GetItem(m, aNq, aNr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Pa
	if Pa != 0 {
		goto ph
	}
	aNs = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aNt = *(*int32)(unsafe.Add(a, uint32(aNs)+uint32(_consts[396])))
	Pb = Fn4103(m, aNt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Pb
	if Pb == 0 {
		j = O9
		k = 1400
		goto c
	}
ph:
	aNu = m.G1
	aNv = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aNw = *(*int32)(unsafe.Add(a, uint32(aNu)+uint32(_consts[298])))
	Pc = m.Env.PyObject_GetItem(m, aNv, aNw)
	a = m.M
	if Pc != 0 {
		bh = Pc
		goto ed
	}
	aNx = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aNy = *(*int32)(unsafe.Add(a, uint32(aNx)+uint32(_consts[298])))
	Pd = Fn4103(m, aNy)
	a = m.M
	if Pd != 0 {
		bh = Pd
		goto ed
	}
	u = 1400
	v = gk
	goto f
ed:
	aNz = m.G1
	aNA = *(*int32)(unsafe.Add(a, uint32(aNz)+uint32(_consts[168])))
	ow = Fn4103(m, aNA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ow
	Pe = 1400
	if ow == 0 {
		Pf = 0
		c = bh
		d = Pe
		e = Pf
		f = Pf
		g = gk
		goto a
	}
	ox = 0
	Pg = Fn4116(m, ow, ox, ox)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Pg
	if Pg == ox {
		goto ee
	}
	oy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ph = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < Ph {
		goto ef
	}
	Pi = Ph + -1
	*(*int32)(unsafe.Add(a, uint32(oy))) = Pi
	if Pi != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, oy)
	a = m.M
ef:
	Pj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Pj
	aNB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aNC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aND = m.Env.PyObject_SetItem(m, bh, aNB, aNC)
	a = m.M
	if aND < Pj {
		goto ee
	}
	Pk = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < Pk {
		goto eg
	}
	Pl = Pk + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = Pl
	if Pl != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
eg:
	oz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Pm = *(*int32)(unsafe.Add(a, uint32(oz)))
	if 1073741823 < Pm {
		goto eh
	}
	Pn = Pm + -1
	*(*int32)(unsafe.Add(a, uint32(oz))) = Pn
	if Pn != 0 {
		goto eh
	}
	m.Env.X_Py_Dealloc(m, oz)
	a = m.M
eh:
	Po = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Po
	oA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Pp = *(*int32)(unsafe.Add(a, uint32(oA)))
	if 1073741823 < Pp {
		goto ei
	}
	Pq = Pp + -1
	*(*int32)(unsafe.Add(a, uint32(oA))) = Pq
	if Pq != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, oA)
	a = m.M
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dT = m.G1
	aNE = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[397])))
	aNF = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[58])))
	aNG = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[1])))
	aNH = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[398])))
	oB = Fn4113(m, dT+826168, aNE, aNF, aNG, aNH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oB
	if oB != 0 {
		goto pi
	}
	j = Po
	k = 1402
	goto c
ee:
	r = bh
	s = Pe
	t = gk
	goto e
pi:
	aNI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oB)
	a = m.M
	oC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aNJ = *(*int32)(unsafe.Add(a, uint32(oC)+4))
	aNK = m.G16
	aNL = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(aNL)+uint32(_consts[399])))
	Ps = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aNJ != aNK {
		goto pj
	}
	aNM = m.Env.PyDict_SetItem(m, oC, Pr, Ps)
	a = m.M
	Pt = aNM
pk:
	Pu = 0
	dU = 1
	if Pu <= Pt {
		goto pl
	}
	C = 1402
	D = Pu
	E = dU
	goto i
pj:
	aNN = m.Env.PyObject_SetItem(m, oC, Pr, Ps)
	a = m.M
	Pt = aNN
	goto pk
pl:
	oD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Pv = *(*int32)(unsafe.Add(a, uint32(oD)))
	if 1073741823 < Pv {
		goto ej
	}
	Pw = Pv + -1
	*(*int32)(unsafe.Add(a, uint32(oD))) = Pw
	if Pw != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, oD)
	a = m.M
ej:
	Px = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Px
	aNO = m.G1
	aNP = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aNQ = *(*int32)(unsafe.Add(a, uint32(aNO)+uint32(_consts[399])))
	Py = m.Env.PyObject_GetItem(m, aNP, aNQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Py
	if Py != 0 {
		goto pm
	}
	aNR = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aNS = *(*int32)(unsafe.Add(a, uint32(aNR)+uint32(_consts[399])))
	Pz = Fn4103(m, aNS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Pz
	if Pz == 0 {
		j = Px
		k = 1411
		goto c
	}
pm:
	aNT = m.G1
	aNU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aNV = *(*int32)(unsafe.Add(a, uint32(aNT)+uint32(_consts[298])))
	PA = m.Env.PyObject_GetItem(m, aNU, aNV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = PA
	if PA != 0 {
		goto pn
	}
	aNW = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aNX = *(*int32)(unsafe.Add(a, uint32(aNW)+uint32(_consts[298])))
	PB = Fn4103(m, aNX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = PB
	if PB == 0 {
		u = 1411
		v = dU
		goto f
	}
pn:
	oE = 1411
	aNY = m.G1
	aNZ = *(*int32)(unsafe.Add(a, uint32(aNY)+uint32(_consts[78])))
	bV = Fn4103(m, aNZ)
	a = m.M
	if bV == 0 {
		u = oE
		v = dU
		goto f
	}
	PC = 0
	PD = Fn4116(m, bV, PC, PC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = PD
	if PD == 0 {
		r = bV
		s = oE
		t = dU
		goto e
	}
	PE = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < PE {
		goto ek
	}
	PF = PE + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = PF
	if PF != 0 {
		goto ek
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
ek:
	gl = 0
	aN0 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aN1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aN2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN3 = m.Env.PyObject_SetItem(m, aN0, aN1, aN2)
	a = m.M
	if aN3 < gl {
		c = gl
		d = oE
		e = gl
		f = gl
		g = dU
		goto a
	}
	oF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	PG = *(*int32)(unsafe.Add(a, uint32(oF)))
	if 1073741823 < PG {
		goto el
	}
	PH = PG + -1
	*(*int32)(unsafe.Add(a, uint32(oF))) = PH
	if PH != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, oF)
	a = m.M
el:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	oG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	PI = *(*int32)(unsafe.Add(a, uint32(oG)))
	if 1073741823 < PI {
		goto em
	}
	PJ = PI + -1
	*(*int32)(unsafe.Add(a, uint32(oG))) = PJ
	if PJ != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, oG)
	a = m.M
em:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	oH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	PK = *(*int32)(unsafe.Add(a, uint32(oH)))
	if 1073741823 < PK {
		goto en
	}
	PL = PK + -1
	*(*int32)(unsafe.Add(a, uint32(oH))) = PL
	if PL != 0 {
		goto en
	}
	m.Env.X_Py_Dealloc(m, oH)
	a = m.M
en:
	PM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = PM
	dV = m.G1
	aN4 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[400])))
	aN5 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[58])))
	aN6 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[1])))
	aN7 = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[401])))
	oI = Fn4113(m, dV+826184, aN4, aN5, aN6, aN7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oI
	if oI == 0 {
		j = PM
		k = 1413
		goto c
	}
	aN8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oI)
	a = m.M
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aN9 = *(*int32)(unsafe.Add(a, uint32(oJ)+4))
	aOa = m.G16
	aOb = m.G1
	PN = *(*int32)(unsafe.Add(a, uint32(aOb)+uint32(_consts[402])))
	PO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aN9 != aOa {
		goto po
	}
	aOc = m.Env.PyDict_SetItem(m, oJ, PN, PO)
	a = m.M
	PP = aOc
pp:
	PQ = 0
	dW = 1
	if PQ <= PP {
		goto pq
	}
	C = 1413
	D = PQ
	E = dW
	goto i
po:
	aOd = m.Env.PyObject_SetItem(m, oJ, PN, PO)
	a = m.M
	PP = aOd
	goto pp
pq:
	oK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	PR = *(*int32)(unsafe.Add(a, uint32(oK)))
	if 1073741823 < PR {
		goto eo
	}
	PS = PR + -1
	*(*int32)(unsafe.Add(a, uint32(oK))) = PS
	if PS != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, oK)
	a = m.M
eo:
	PT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = PT
	aOe = m.G1
	aOf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aOg = *(*int32)(unsafe.Add(a, uint32(aOe)+uint32(_consts[402])))
	PU = m.Env.PyObject_GetItem(m, aOf, aOg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = PU
	if PU != 0 {
		goto pr
	}
	aOh = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aOi = *(*int32)(unsafe.Add(a, uint32(aOh)+uint32(_consts[402])))
	PV = Fn4103(m, aOi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = PV
	if PV == 0 {
		j = PT
		k = 1415
		goto c
	}
pr:
	aOj = m.G1
	aOk = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aOl = *(*int32)(unsafe.Add(a, uint32(aOj)+uint32(_consts[298])))
	PW = m.Env.PyObject_GetItem(m, aOk, aOl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = PW
	if PW != 0 {
		goto ps
	}
	aOm = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aOn = *(*int32)(unsafe.Add(a, uint32(aOm)+uint32(_consts[298])))
	PX = Fn4103(m, aOn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = PX
	if PX == 0 {
		u = 1415
		v = dW
		goto f
	}
ps:
	aOo = m.G1
	aOp = *(*int32)(unsafe.Add(a, uint32(aOo)+uint32(_consts[80])))
	oL = Fn4103(m, aOp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = oL
	oM = 1415
	if oL == 0 {
		u = oM
		v = dW
		goto f
	}
	oN = 0
	bW = Fn4116(m, oL, oN, oN)
	a = m.M
	if bW == oN {
		x = oM
		y = dW
		goto g
	}
	oO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	PY = *(*int32)(unsafe.Add(a, uint32(oO)))
	if 1073741823 < PY {
		goto ep
	}
	PZ = PY + -1
	*(*int32)(unsafe.Add(a, uint32(oO))) = PZ
	if PZ != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, oO)
	a = m.M
ep:
	P0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P0
	aOq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aOr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aOs = m.Env.PyObject_SetItem(m, aOq, bW, aOr)
	a = m.M
	if !(P0 <= aOs) {
		r = bW
		s = oM
		t = dW
		goto e
	}
	oP = *(*int32)(unsafe.Add(a, uint32(b)+56))
	P1 = *(*int32)(unsafe.Add(a, uint32(oP)))
	if 1073741823 < P1 {
		goto eq
	}
	P2 = P1 + -1
	*(*int32)(unsafe.Add(a, uint32(oP))) = P2
	if P2 != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, oP)
	a = m.M
eq:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	P3 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < P3 {
		goto er
	}
	P4 = P3 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = P4
	if P4 != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
er:
	oQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P5 = *(*int32)(unsafe.Add(a, uint32(oQ)))
	if 1073741823 < P5 {
		goto es
	}
	P6 = P5 + -1
	*(*int32)(unsafe.Add(a, uint32(oQ))) = P6
	if P6 != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, oQ)
	a = m.M
es:
	P7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P7
	dX = m.G1
	aOt = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[403])))
	aOu = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[58])))
	aOv = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[1])))
	aOw = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[404])))
	oR = Fn4113(m, dX+826200, aOt, aOu, aOv, aOw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oR
	if oR == 0 {
		j = P7
		k = 1417
		goto c
	}
	aOx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oR)
	a = m.M
	oS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aOy = *(*int32)(unsafe.Add(a, uint32(oS)+4))
	aOz = m.G16
	aOA = m.G1
	P8 = *(*int32)(unsafe.Add(a, uint32(aOA)+uint32(_consts[405])))
	P9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aOy != aOz {
		goto pt
	}
	aOB = m.Env.PyDict_SetItem(m, oS, P8, P9)
	a = m.M
	Qa = aOB
pu:
	Qb = 0
	gm = 1
	if Qb <= Qa {
		goto pv
	}
	C = 1417
	D = Qb
	E = gm
	goto i
pt:
	aOC = m.Env.PyObject_SetItem(m, oS, P8, P9)
	a = m.M
	Qa = aOC
	goto pu
pv:
	oT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Qc = *(*int32)(unsafe.Add(a, uint32(oT)))
	if 1073741823 < Qc {
		goto et
	}
	Qd = Qc + -1
	*(*int32)(unsafe.Add(a, uint32(oT))) = Qd
	if Qd != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, oT)
	a = m.M
et:
	Qe = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Qe
	aOD = m.G1
	aOE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aOF = *(*int32)(unsafe.Add(a, uint32(aOD)+uint32(_consts[405])))
	Qf = m.Env.PyObject_GetItem(m, aOE, aOF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Qf
	if Qf != 0 {
		goto pw
	}
	aOG = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aOH = *(*int32)(unsafe.Add(a, uint32(aOG)+uint32(_consts[405])))
	Qg = Fn4103(m, aOH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Qg
	if Qg == 0 {
		j = Qe
		k = 1419
		goto c
	}
pw:
	aOI = m.G1
	aOJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aOK = *(*int32)(unsafe.Add(a, uint32(aOI)+uint32(_consts[298])))
	Qh = m.Env.PyObject_GetItem(m, aOJ, aOK)
	a = m.M
	if Qh != 0 {
		bi = Qh
		goto eu
	}
	aOL = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aOM = *(*int32)(unsafe.Add(a, uint32(aOL)+uint32(_consts[298])))
	Qi = Fn4103(m, aOM)
	a = m.M
	if Qi != 0 {
		bi = Qi
		goto eu
	}
	u = 1419
	v = gm
	goto f
eu:
	aON = m.G1
	aOO = *(*int32)(unsafe.Add(a, uint32(aON)+uint32(_consts[82])))
	oU = Fn4103(m, aOO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = oU
	Qj = 1419
	if oU == 0 {
		Qk = 0
		c = bi
		d = Qj
		e = Qk
		f = Qk
		g = gm
		goto a
	}
	oV = 0
	Ql = Fn4116(m, oU, oV, oV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ql
	if Ql == oV {
		goto ev
	}
	oW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Qm = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < Qm {
		goto ew
	}
	Qn = Qm + -1
	*(*int32)(unsafe.Add(a, uint32(oW))) = Qn
	if Qn != 0 {
		goto ew
	}
	m.Env.X_Py_Dealloc(m, oW)
	a = m.M
ew:
	Qo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Qo
	aOP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aOQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aOR = m.Env.PyObject_SetItem(m, bi, aOP, aOQ)
	a = m.M
	if aOR < Qo {
		goto ev
	}
	Qp = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < Qp {
		goto ex
	}
	Qq = Qp + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = Qq
	if Qq != 0 {
		goto ex
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ex:
	oX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Qr = *(*int32)(unsafe.Add(a, uint32(oX)))
	if 1073741823 < Qr {
		goto ey
	}
	Qs = Qr + -1
	*(*int32)(unsafe.Add(a, uint32(oX))) = Qs
	if Qs != 0 {
		goto ey
	}
	m.Env.X_Py_Dealloc(m, oX)
	a = m.M
ey:
	Qt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Qt
	oY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Qu = *(*int32)(unsafe.Add(a, uint32(oY)))
	if 1073741823 < Qu {
		goto ez
	}
	Qv = Qu + -1
	*(*int32)(unsafe.Add(a, uint32(oY))) = Qv
	if Qv != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, oY)
	a = m.M
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	dY = m.G1
	aOS = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[406])))
	aOT = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[58])))
	aOU = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[1])))
	aOV = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[407])))
	oZ = Fn4113(m, dY+826216, aOS, aOT, aOU, aOV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = oZ
	if oZ != 0 {
		goto px
	}
	j = Qt
	k = 1421
	goto c
ev:
	r = bi
	s = Qj
	t = gm
	goto e
px:
	aOW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, oZ)
	a = m.M
	o0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aOX = *(*int32)(unsafe.Add(a, uint32(o0)+4))
	aOY = m.G16
	aOZ = m.G1
	Qw = *(*int32)(unsafe.Add(a, uint32(aOZ)+uint32(_consts[408])))
	Qx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aOX != aOY {
		goto py
	}
	aO0 = m.Env.PyDict_SetItem(m, o0, Qw, Qx)
	a = m.M
	Qy = aO0
pz:
	Qz = 0
	dZ = 1
	if Qz <= Qy {
		goto pA
	}
	QA = 0
	c = QA
	d = 1421
	e = QA
	f = Qz
	g = dZ
	goto a
py:
	aO1 = m.Env.PyObject_SetItem(m, o0, Qw, Qx)
	a = m.M
	Qy = aO1
	goto pz
pA:
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	QB = *(*int32)(unsafe.Add(a, uint32(o1)))
	if 1073741823 < QB {
		goto eA
	}
	QC = QB + -1
	*(*int32)(unsafe.Add(a, uint32(o1))) = QC
	if QC != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, o1)
	a = m.M
eA:
	QD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = QD
	aO2 = m.G1
	aO3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aO4 = *(*int32)(unsafe.Add(a, uint32(aO2)+uint32(_consts[408])))
	QE = m.Env.PyObject_GetItem(m, aO3, aO4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = QE
	if QE != 0 {
		goto pB
	}
	aO5 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aO6 = *(*int32)(unsafe.Add(a, uint32(aO5)+uint32(_consts[408])))
	QF = Fn4103(m, aO6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = QF
	if QF == 0 {
		j = QD
		k = 1423
		goto c
	}
pB:
	aO7 = m.G1
	aO8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aO9 = *(*int32)(unsafe.Add(a, uint32(aO7)+uint32(_consts[298])))
	QG = m.Env.PyObject_GetItem(m, aO8, aO9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = QG
	if QG != 0 {
		goto pC
	}
	aPa = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aPb = *(*int32)(unsafe.Add(a, uint32(aPa)+uint32(_consts[298])))
	QH = Fn4103(m, aPb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = QH
	if QH == 0 {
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
	aPc = m.G1
	aPd = *(*int32)(unsafe.Add(a, uint32(aPc)+uint32(_consts[86])))
	bX = Fn4103(m, aPd)
	a = m.M
	if bX == 0 {
		u = o3
		v = dZ
		goto f
	}
	QI = 0
	QJ = Fn4116(m, bX, QI, QI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = QJ
	if QJ == 0 {
		r = bX
		s = o3
		t = dZ
		goto e
	}
	QK = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < QK {
		goto eB
	}
	QL = QK + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = QL
	if QL != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
eB:
	gn = 0
	aPe = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aPf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aPg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aPh = m.Env.PyObject_SetItem(m, aPe, aPf, aPg)
	a = m.M
	if aPh < gn {
		c = gn
		d = o3
		e = gn
		f = gn
		g = dZ
		goto a
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	QM = *(*int32)(unsafe.Add(a, uint32(o4)))
	if 1073741823 < QM {
		goto eC
	}
	QN = QM + -1
	*(*int32)(unsafe.Add(a, uint32(o4))) = QN
	if QN != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, o4)
	a = m.M
eC:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	o5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	QO = *(*int32)(unsafe.Add(a, uint32(o5)))
	if 1073741823 < QO {
		goto eD
	}
	QP = QO + -1
	*(*int32)(unsafe.Add(a, uint32(o5))) = QP
	if QP != 0 {
		goto eD
	}
	m.Env.X_Py_Dealloc(m, o5)
	a = m.M
eD:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	o6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	QQ = *(*int32)(unsafe.Add(a, uint32(o6)))
	if 1073741823 < QQ {
		goto eE
	}
	QR = QQ + -1
	*(*int32)(unsafe.Add(a, uint32(o6))) = QR
	if QR != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, o6)
	a = m.M
eE:
	QS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = QS
	d0 = m.G1
	aPi = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[409])))
	aPj = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[58])))
	aPk = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[1])))
	aPl = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[410])))
	o7 = Fn4113(m, d0+826232, aPi, aPj, aPk, aPl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o7
	if o7 == 0 {
		j = QS
		k = 1425
		goto c
	}
	aPm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o7)
	a = m.M
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aPn = *(*int32)(unsafe.Add(a, uint32(o8)+4))
	aPo = m.G16
	aPp = m.G1
	QT = *(*int32)(unsafe.Add(a, uint32(aPp)+uint32(_consts[411])))
	QU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aPn != aPo {
		goto pD
	}
	aPq = m.Env.PyDict_SetItem(m, o8, QT, QU)
	a = m.M
	QV = aPq
pE:
	QW = 0
	gp = 1
	if QW <= QV {
		goto pF
	}
	QX = 0
	c = QX
	d = 1425
	e = QX
	f = QW
	g = gp
	goto a
pD:
	aPr = m.Env.PyObject_SetItem(m, o8, QT, QU)
	a = m.M
	QV = aPr
	goto pE
pF:
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	QY = *(*int32)(unsafe.Add(a, uint32(o9)))
	if 1073741823 < QY {
		goto eF
	}
	QZ = QY + -1
	*(*int32)(unsafe.Add(a, uint32(o9))) = QZ
	if QZ != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, o9)
	a = m.M
eF:
	Q0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q0
	aPs = m.G1
	aPt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aPu = *(*int32)(unsafe.Add(a, uint32(aPs)+uint32(_consts[411])))
	Q1 = m.Env.PyObject_GetItem(m, aPt, aPu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q1
	if Q1 != 0 {
		goto pG
	}
	aPv = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aPw = *(*int32)(unsafe.Add(a, uint32(aPv)+uint32(_consts[411])))
	Q2 = Fn4103(m, aPw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q2
	if Q2 == 0 {
		j = Q0
		k = 1430
		goto c
	}
pG:
	aPx = m.G1
	aPy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aPz = *(*int32)(unsafe.Add(a, uint32(aPx)+uint32(_consts[298])))
	Q3 = m.Env.PyObject_GetItem(m, aPy, aPz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q3
	if Q3 != 0 {
		goto pH
	}
	aPA = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aPB = *(*int32)(unsafe.Add(a, uint32(aPA)+uint32(_consts[298])))
	Q4 = Fn4103(m, aPB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q4
	if Q4 == 0 {
		goto eG
	}
pH:
	aPC = m.G1
	aPD = *(*int32)(unsafe.Add(a, uint32(aPC)+uint32(_consts[84])))
	pa = Fn4103(m, aPD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pa
	if pa == 0 {
		goto eG
	}
	Q5 = 0
	bY = Fn4116(m, pa, Q5, Q5)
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
	Q6 = *(*int32)(unsafe.Add(a, uint32(pc)))
	if 1073741823 < Q6 {
		goto eH
	}
	Q7 = Q6 + -1
	*(*int32)(unsafe.Add(a, uint32(pc))) = Q7
	if Q7 != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, pc)
	a = m.M
eH:
	Q8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q8
	aPE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aPF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aPG = m.Env.PyObject_SetItem(m, aPE, bY, aPF)
	a = m.M
	if !(Q8 <= aPG) {
		Q9 = 0
		c = bY
		d = 1430
		e = Q9
		f = Q9
		g = gp
		goto a
	}
	pd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Ra = *(*int32)(unsafe.Add(a, uint32(pd)))
	if 1073741823 < Ra {
		goto eI
	}
	Rb = Ra + -1
	*(*int32)(unsafe.Add(a, uint32(pd))) = Rb
	if Rb != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, pd)
	a = m.M
eI:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Rc = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < Rc {
		goto eJ
	}
	Rd = Rc + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = Rd
	if Rd != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
eJ:
	pe = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Re = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < Re {
		goto eK
	}
	Rf = Re + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = Rf
	if Rf != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
eK:
	Rg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Rg
	d1 = m.G1
	aPH = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[412])))
	aPI = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[58])))
	aPJ = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[1])))
	aPK = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[413])))
	pf = Fn4113(m, d1+826248, aPH, aPI, aPJ, aPK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pf
	if pf == 0 {
		j = Rg
		k = 1432
		goto c
	}
	aPL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pf)
	a = m.M
	pg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aPM = *(*int32)(unsafe.Add(a, uint32(pg)+4))
	aPN = m.G16
	aPO = m.G1
	Rh = *(*int32)(unsafe.Add(a, uint32(aPO)+uint32(_consts[414])))
	Ri = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aPM != aPN {
		goto pJ
	}
	aPP = m.Env.PyDict_SetItem(m, pg, Rh, Ri)
	a = m.M
	Rj = aPP
pK:
	ph = 1
	if 0 <= Rj {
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
	aPQ = m.Env.PyObject_SetItem(m, pg, Rh, Ri)
	a = m.M
	Rj = aPQ
	goto pK
pL:
	pj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Rk = *(*int32)(unsafe.Add(a, uint32(pj)))
	if 1073741823 < Rk {
		goto eL
	}
	Rl = Rk + -1
	*(*int32)(unsafe.Add(a, uint32(pj))) = Rl
	if Rl != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, pj)
	a = m.M
eL:
	Rm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Rm
	aPR = m.G1
	aPS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aPT = *(*int32)(unsafe.Add(a, uint32(aPR)+uint32(_consts[414])))
	Rn = m.Env.PyObject_GetItem(m, aPS, aPT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Rn
	if Rn != 0 {
		goto pM
	}
	aPU = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aPV = *(*int32)(unsafe.Add(a, uint32(aPU)+uint32(_consts[414])))
	Ro = Fn4103(m, aPV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ro
	if Ro == 0 {
		j = Rm
		k = 1436
		goto c
	}
pM:
	aPW = m.G1
	aPX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aPY = *(*int32)(unsafe.Add(a, uint32(aPW)+uint32(_consts[298])))
	Rp = m.Env.PyObject_GetItem(m, aPX, aPY)
	a = m.M
	if Rp != 0 {
		bj = Rp
		goto eM
	}
	aPZ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aP0 = *(*int32)(unsafe.Add(a, uint32(aPZ)+uint32(_consts[298])))
	Rq = Fn4103(m, aP0)
	a = m.M
	if Rq != 0 {
		bj = Rq
		goto eM
	}
	anE = 0
pN:
	anF = 0
	c = anE
	d = 1436
	e = anF
	f = anF
	g = ph
	goto a
eM:
	aP1 = m.G1
	aP2 = *(*int32)(unsafe.Add(a, uint32(aP1)+uint32(_consts[172])))
	pk = Fn4103(m, aP2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pk
	if pk == 0 {
		anE = bj
		goto pN
	}
	pl = 0
	Rr = Fn4116(m, pk, pl, pl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Rr
	if Rr == pl {
		goto eN
	}
	pm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Rs = *(*int32)(unsafe.Add(a, uint32(pm)))
	if 1073741823 < Rs {
		goto eO
	}
	Rt = Rs + -1
	*(*int32)(unsafe.Add(a, uint32(pm))) = Rt
	if Rt != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, pm)
	a = m.M
eO:
	Ru = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ru
	aP3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aP4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aP5 = m.Env.PyObject_SetItem(m, bj, aP3, aP4)
	a = m.M
	if aP5 < Ru {
		goto eN
	}
	Rv = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < Rv {
		goto eP
	}
	Rw = Rv + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = Rw
	if Rw != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
eP:
	pn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Rx = *(*int32)(unsafe.Add(a, uint32(pn)))
	if 1073741823 < Rx {
		goto eQ
	}
	Ry = Rx + -1
	*(*int32)(unsafe.Add(a, uint32(pn))) = Ry
	if Ry != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, pn)
	a = m.M
eQ:
	Rz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Rz
	po = *(*int32)(unsafe.Add(a, uint32(b)+72))
	RA = *(*int32)(unsafe.Add(a, uint32(po)))
	if 1073741823 < RA {
		goto eR
	}
	RB = RA + -1
	*(*int32)(unsafe.Add(a, uint32(po))) = RB
	if RB != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, po)
	a = m.M
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	d2 = m.G1
	aP6 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[415])))
	aP7 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[58])))
	aP8 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[1])))
	aP9 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[416])))
	pp = Fn4113(m, d2+826264, aP6, aP7, aP8, aP9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pp
	if pp != 0 {
		goto pO
	}
	j = Rz
	k = 1438
	goto c
eN:
	anD = 0
	c = bj
	d = 1436
	e = anD
	f = anD
	g = ph
	goto a
pO:
	aQa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pp)
	a = m.M
	pq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQb = *(*int32)(unsafe.Add(a, uint32(pq)+4))
	aQc = m.G16
	aQd = m.G1
	RC = *(*int32)(unsafe.Add(a, uint32(aQd)+uint32(_consts[417])))
	RD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQb != aQc {
		goto pP
	}
	aQe = m.Env.PyDict_SetItem(m, pq, RC, RD)
	a = m.M
	RE = aQe
pQ:
	d3 = 1
	if 0 <= RE {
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
	aQf = m.Env.PyObject_SetItem(m, pq, RC, RD)
	a = m.M
	RE = aQf
	goto pQ
pR:
	ps = *(*int32)(unsafe.Add(a, uint32(b)+72))
	RF = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 1073741823 < RF {
		goto eS
	}
	RG = RF + -1
	*(*int32)(unsafe.Add(a, uint32(ps))) = RG
	if RG != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, ps)
	a = m.M
eS:
	RH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = RH
	aQg = m.G1
	aQh = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQi = *(*int32)(unsafe.Add(a, uint32(aQg)+uint32(_consts[417])))
	RI = m.Env.PyObject_GetItem(m, aQh, aQi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = RI
	if RI != 0 {
		goto pS
	}
	aQj = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aQk = *(*int32)(unsafe.Add(a, uint32(aQj)+uint32(_consts[417])))
	RJ = Fn4103(m, aQk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = RJ
	if RJ == 0 {
		j = RH
		k = 1445
		goto c
	}
pS:
	aQl = m.G1
	aQm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQn = *(*int32)(unsafe.Add(a, uint32(aQl)+uint32(_consts[298])))
	RK = m.Env.PyObject_GetItem(m, aQm, aQn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = RK
	if RK != 0 {
		goto pT
	}
	aQo = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aQp = *(*int32)(unsafe.Add(a, uint32(aQo)+uint32(_consts[298])))
	RL = Fn4103(m, aQp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = RL
	if RL == 0 {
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
	aQq = m.G1
	aQr = *(*int32)(unsafe.Add(a, uint32(aQq)+uint32(_consts[174])))
	bZ = Fn4103(m, aQr)
	a = m.M
	if bZ == 0 {
		fp = pu
		fq = d3
		goto t
	}
	RM = 0
	RN = Fn4116(m, bZ, RM, RM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = RN
	if RN != 0 {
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
	RO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < RO {
		goto eT
	}
	RP = RO + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = RP
	if RP != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
eT:
	gq = 0
	aQs = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aQt = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aQv = m.Env.PyObject_SetItem(m, aQs, aQt, aQu)
	a = m.M
	if aQv < gq {
		c = gq
		d = pu
		e = gq
		f = gq
		g = d3
		goto a
	}
	pv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	RQ = *(*int32)(unsafe.Add(a, uint32(pv)))
	if 1073741823 < RQ {
		goto eU
	}
	RR = RQ + -1
	*(*int32)(unsafe.Add(a, uint32(pv))) = RR
	if RR != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, pv)
	a = m.M
eU:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	pw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	RS = *(*int32)(unsafe.Add(a, uint32(pw)))
	if 1073741823 < RS {
		goto eV
	}
	RT = RS + -1
	*(*int32)(unsafe.Add(a, uint32(pw))) = RT
	if RT != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, pw)
	a = m.M
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	px = *(*int32)(unsafe.Add(a, uint32(b)+72))
	RU = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < RU {
		goto eW
	}
	RV = RU + -1
	*(*int32)(unsafe.Add(a, uint32(px))) = RV
	if RV != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, px)
	a = m.M
eW:
	RW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = RW
	d4 = m.G1
	aQw = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[418])))
	aQx = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[58])))
	aQy = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[1])))
	aQz = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[419])))
	py = Fn4113(m, d4+826280, aQw, aQx, aQy, aQz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = py
	if py == 0 {
		j = RW
		k = 1447
		goto c
	}
	aQA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, py)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQB = *(*int32)(unsafe.Add(a, uint32(pz)+4))
	aQC = m.G16
	aQD = m.G1
	RX = *(*int32)(unsafe.Add(a, uint32(aQD)+uint32(_consts[420])))
	RY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQB != aQC {
		goto pV
	}
	aQE = m.Env.PyDict_SetItem(m, pz, RX, RY)
	a = m.M
	RZ = aQE
pW:
	gr = 1
	if 0 <= RZ {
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
	aQF = m.Env.PyObject_SetItem(m, pz, RX, RY)
	a = m.M
	RZ = aQF
	goto pW
pX:
	pB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	R0 = *(*int32)(unsafe.Add(a, uint32(pB)))
	if 1073741823 < R0 {
		goto eX
	}
	R1 = R0 + -1
	*(*int32)(unsafe.Add(a, uint32(pB))) = R1
	if R1 != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, pB)
	a = m.M
eX:
	R2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R2
	aQG = m.G1
	aQH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQI = *(*int32)(unsafe.Add(a, uint32(aQG)+uint32(_consts[420])))
	R3 = m.Env.PyObject_GetItem(m, aQH, aQI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R3
	if R3 != 0 {
		goto pY
	}
	aQJ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aQK = *(*int32)(unsafe.Add(a, uint32(aQJ)+uint32(_consts[420])))
	R4 = Fn4103(m, aQK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R4
	if R4 == 0 {
		j = R2
		k = 1449
		goto c
	}
pY:
	aQL = m.G1
	aQM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQN = *(*int32)(unsafe.Add(a, uint32(aQL)+uint32(_consts[298])))
	R5 = m.Env.PyObject_GetItem(m, aQM, aQN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R5
	if R5 != 0 {
		goto pZ
	}
	aQO = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aQP = *(*int32)(unsafe.Add(a, uint32(aQO)+uint32(_consts[298])))
	R6 = Fn4103(m, aQP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R6
	if R6 == 0 {
		goto eY
	}
pZ:
	aQQ = m.G1
	aQR = *(*int32)(unsafe.Add(a, uint32(aQQ)+uint32(_consts[76])))
	pC = Fn4103(m, aQR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pC
	if pC == 0 {
		goto eY
	}
	R7 = 0
	b0 = Fn4116(m, pC, R7, R7)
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
	R8 = *(*int32)(unsafe.Add(a, uint32(pE)))
	if 1073741823 < R8 {
		goto eZ
	}
	R9 = R8 + -1
	*(*int32)(unsafe.Add(a, uint32(pE))) = R9
	if R9 != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, pE)
	a = m.M
eZ:
	Sa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Sa
	aQS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aQT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aQU = m.Env.PyObject_SetItem(m, aQS, b0, aQT)
	a = m.M
	if !(Sa <= aQU) {
		Sb = 0
		c = b0
		d = 1449
		e = Sb
		f = Sb
		g = gr
		goto a
	}
	pF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Sc = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 1073741823 < Sc {
		goto e0
	}
	Sd = Sc + -1
	*(*int32)(unsafe.Add(a, uint32(pF))) = Sd
	if Sd != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, pF)
	a = m.M
e0:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Se = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < Se {
		goto e1
	}
	Sf = Se + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = Sf
	if Sf != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
e1:
	pG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Sg = *(*int32)(unsafe.Add(a, uint32(pG)))
	if 1073741823 < Sg {
		goto e2
	}
	Sh = Sg + -1
	*(*int32)(unsafe.Add(a, uint32(pG))) = Sh
	if Sh != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, pG)
	a = m.M
e2:
	Si = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Si
	d5 = m.G1
	aQV = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[421])))
	aQW = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[58])))
	aQX = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[1])))
	aQY = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[422])))
	pH = Fn4113(m, d5+826296, aQV, aQW, aQX, aQY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pH
	if pH == 0 {
		j = Si
		k = 1451
		goto c
	}
	aQZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pH)
	a = m.M
	pI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQ0 = *(*int32)(unsafe.Add(a, uint32(pI)+4))
	aQ1 = m.G16
	aQ2 = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(aQ2)+uint32(_consts[423])))
	Sk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aQ0 != aQ1 {
		goto p1
	}
	aQ3 = m.Env.PyDict_SetItem(m, pI, Sj, Sk)
	a = m.M
	Sl = aQ3
p2:
	pJ = 1
	if 0 <= Sl {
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
	aQ4 = m.Env.PyObject_SetItem(m, pI, Sj, Sk)
	a = m.M
	Sl = aQ4
	goto p2
p3:
	pL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Sm = *(*int32)(unsafe.Add(a, uint32(pL)))
	if 1073741823 < Sm {
		goto e3
	}
	Sn = Sm + -1
	*(*int32)(unsafe.Add(a, uint32(pL))) = Sn
	if Sn != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, pL)
	a = m.M
e3:
	So = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = So
	aQ5 = m.G1
	aQ6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aQ7 = *(*int32)(unsafe.Add(a, uint32(aQ5)+uint32(_consts[423])))
	Sp = m.Env.PyObject_GetItem(m, aQ6, aQ7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Sp
	if Sp != 0 {
		goto p4
	}
	aQ8 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aQ9 = *(*int32)(unsafe.Add(a, uint32(aQ8)+uint32(_consts[423])))
	Sq = Fn4103(m, aQ9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Sq
	if Sq == 0 {
		j = So
		k = 1453
		goto c
	}
p4:
	aRa = m.G1
	aRb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aRc = *(*int32)(unsafe.Add(a, uint32(aRa)+uint32(_consts[298])))
	Sr = m.Env.PyObject_GetItem(m, aRb, aRc)
	a = m.M
	if Sr != 0 {
		bk = Sr
		goto e4
	}
	aRd = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aRe = *(*int32)(unsafe.Add(a, uint32(aRd)+uint32(_consts[298])))
	Ss = Fn4103(m, aRe)
	a = m.M
	if Ss != 0 {
		bk = Ss
		goto e4
	}
	anB = 0
p5:
	anC = 0
	c = anB
	d = 1453
	e = anC
	f = anC
	g = pJ
	goto a
e4:
	aRf = m.G1
	aRg = *(*int32)(unsafe.Add(a, uint32(aRf)+uint32(_consts[146])))
	pM = Fn4103(m, aRg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = pM
	if pM == 0 {
		anB = bk
		goto p5
	}
	pN = 0
	St = Fn4116(m, pM, pN, pN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = St
	if St == pN {
		goto e5
	}
	pO = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Su = *(*int32)(unsafe.Add(a, uint32(pO)))
	if 1073741823 < Su {
		goto e6
	}
	Sv = Su + -1
	*(*int32)(unsafe.Add(a, uint32(pO))) = Sv
	if Sv != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, pO)
	a = m.M
e6:
	Sw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Sw
	aRh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aRi = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aRj = m.Env.PyObject_SetItem(m, bk, aRh, aRi)
	a = m.M
	if aRj < Sw {
		goto e5
	}
	Sx = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Sx {
		goto e7
	}
	Sy = Sx + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Sy
	if Sy != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
e7:
	pP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Sz = *(*int32)(unsafe.Add(a, uint32(pP)))
	if 1073741823 < Sz {
		goto e8
	}
	SA = Sz + -1
	*(*int32)(unsafe.Add(a, uint32(pP))) = SA
	if SA != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, pP)
	a = m.M
e8:
	SB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = SB
	pQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	SC = *(*int32)(unsafe.Add(a, uint32(pQ)))
	if 1073741823 < SC {
		goto e9
	}
	SD = SC + -1
	*(*int32)(unsafe.Add(a, uint32(pQ))) = SD
	if SD != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, pQ)
	a = m.M
e9:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	d6 = m.G1
	aRk = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[424])))
	aRl = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[58])))
	aRm = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[1])))
	aRn = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[425])))
	pR = Fn4113(m, d6+826312, aRk, aRl, aRm, aRn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pR
	if pR != 0 {
		goto p6
	}
	j = SB
	k = 1455
	goto c
e5:
	anA = 0
	c = bk
	d = 1453
	e = anA
	f = anA
	g = pJ
	goto a
p6:
	aRo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pR)
	a = m.M
	pS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aRp = *(*int32)(unsafe.Add(a, uint32(pS)+4))
	aRq = m.G16
	aRr = m.G1
	SE = *(*int32)(unsafe.Add(a, uint32(aRr)+uint32(_consts[426])))
	SF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aRp != aRq {
		goto p7
	}
	aRs = m.Env.PyDict_SetItem(m, pS, SE, SF)
	a = m.M
	SG = aRs
p8:
	if 0 <= SG {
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
	aRt = m.Env.PyObject_SetItem(m, pS, SE, SF)
	a = m.M
	SG = aRt
	goto p8
p9:
	pU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	SH = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < SH {
		goto fa
	}
	SI = SH + -1
	*(*int32)(unsafe.Add(a, uint32(pU))) = SI
	if SI != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
fa:
	SJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = SJ
	d7 = m.G1
	aRu = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[427])))
	aRv = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[58])))
	aRw = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[1])))
	aRx = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[428])))
	pV = Fn4113(m, d7+826328, aRu, aRv, aRw, aRx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = pV
	if pV == 0 {
		j = SJ
		k = 1464
		goto c
	}
	aRy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pV)
	a = m.M
	pW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aRz = *(*int32)(unsafe.Add(a, uint32(pW)+4))
	aRA = m.G16
	aRB = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(aRB)+uint32(_consts[429])))
	SL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aRz != aRA {
		goto qa
	}
	aRC = m.Env.PyDict_SetItem(m, pW, SK, SL)
	a = m.M
	SM = aRC
qb:
	d8 = 1
	if 0 <= SM {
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
	aRD = m.Env.PyObject_SetItem(m, pW, SK, SL)
	a = m.M
	SM = aRD
	goto qb
qc:
	pY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	SN = *(*int32)(unsafe.Add(a, uint32(pY)))
	if 1073741823 < SN {
		goto fb
	}
	SO = SN + -1
	*(*int32)(unsafe.Add(a, uint32(pY))) = SO
	if SO != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, pY)
	a = m.M
fb:
	SP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = SP
	aRE = m.G1
	aRF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aRG = *(*int32)(unsafe.Add(a, uint32(aRE)+uint32(_consts[429])))
	SQ = m.Env.PyObject_GetItem(m, aRF, aRG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = SQ
	if SQ != 0 {
		goto qd
	}
	aRH = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aRI = *(*int32)(unsafe.Add(a, uint32(aRH)+uint32(_consts[429])))
	SR = Fn4103(m, aRI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = SR
	if SR == 0 {
		j = SP
		k = 1472
		goto c
	}
qd:
	aRJ = m.G1
	aRK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aRL = *(*int32)(unsafe.Add(a, uint32(aRJ)+uint32(_consts[298])))
	SS = m.Env.PyObject_GetItem(m, aRK, aRL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = SS
	if SS != 0 {
		goto qe
	}
	aRM = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aRN = *(*int32)(unsafe.Add(a, uint32(aRM)+uint32(_consts[298])))
	ST = Fn4103(m, aRN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ST
	if ST == 0 {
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
	aRO = m.G1
	aRP = *(*int32)(unsafe.Add(a, uint32(aRO)+uint32(_consts[96])))
	b1 = Fn4103(m, aRP)
	a = m.M
	if b1 == 0 {
		fp = p0
		fq = d8
		goto t
	}
	SU = 0
	SV = Fn4116(m, b1, SU, SU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = SV
	if SV == 0 {
		r = b1
		s = p0
		t = d8
		goto e
	}
	SW = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < SW {
		goto fc
	}
	SX = SW + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = SX
	if SX != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
fc:
	gs = 0
	aRQ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aRR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aRS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aRT = m.Env.PyObject_SetItem(m, aRQ, aRR, aRS)
	a = m.M
	if aRT < gs {
		c = gs
		d = p0
		e = gs
		f = gs
		g = d8
		goto a
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	SY = *(*int32)(unsafe.Add(a, uint32(p1)))
	if 1073741823 < SY {
		goto fd
	}
	SZ = SY + -1
	*(*int32)(unsafe.Add(a, uint32(p1))) = SZ
	if SZ != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, p1)
	a = m.M
fd:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S0 = *(*int32)(unsafe.Add(a, uint32(p2)))
	if 1073741823 < S0 {
		goto fe
	}
	S1 = S0 + -1
	*(*int32)(unsafe.Add(a, uint32(p2))) = S1
	if S1 != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, p2)
	a = m.M
fe:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	p3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S2 = *(*int32)(unsafe.Add(a, uint32(p3)))
	if 1073741823 < S2 {
		goto ff
	}
	S3 = S2 + -1
	*(*int32)(unsafe.Add(a, uint32(p3))) = S3
	if S3 != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, p3)
	a = m.M
ff:
	S4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S4
	d9 = m.G1
	aRU = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[430])))
	aRV = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[58])))
	aRW = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[1])))
	aRX = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[431])))
	p4 = Fn4113(m, d9+826344, aRU, aRV, aRW, aRX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p4
	if p4 == 0 {
		j = S4
		k = 1474
		goto c
	}
	aRY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p4)
	a = m.M
	p5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aRZ = *(*int32)(unsafe.Add(a, uint32(p5)+4))
	aR0 = m.G16
	aR1 = m.G1
	S5 = *(*int32)(unsafe.Add(a, uint32(aR1)+uint32(_consts[432])))
	S6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aRZ != aR0 {
		goto qf
	}
	aR2 = m.Env.PyDict_SetItem(m, p5, S5, S6)
	a = m.M
	S7 = aR2
qg:
	gt = 1
	if 0 <= S7 {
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
	aR3 = m.Env.PyObject_SetItem(m, p5, S5, S6)
	a = m.M
	S7 = aR3
	goto qg
qh:
	p7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	if 1073741823 < S8 {
		goto fg
	}
	S9 = S8 + -1
	*(*int32)(unsafe.Add(a, uint32(p7))) = S9
	if S9 != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, p7)
	a = m.M
fg:
	Ta = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ta
	aR4 = m.G1
	aR5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aR6 = *(*int32)(unsafe.Add(a, uint32(aR4)+uint32(_consts[432])))
	Tb = m.Env.PyObject_GetItem(m, aR5, aR6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Tb
	if Tb != 0 {
		goto qi
	}
	aR7 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aR8 = *(*int32)(unsafe.Add(a, uint32(aR7)+uint32(_consts[432])))
	Tc = Fn4103(m, aR8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Tc
	if Tc == 0 {
		j = Ta
		k = 1481
		goto c
	}
qi:
	aR9 = m.G1
	aSa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aSb = *(*int32)(unsafe.Add(a, uint32(aR9)+uint32(_consts[298])))
	Td = m.Env.PyObject_GetItem(m, aSa, aSb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Td
	if Td != 0 {
		goto qj
	}
	aSc = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aSd = *(*int32)(unsafe.Add(a, uint32(aSc)+uint32(_consts[298])))
	Te = Fn4103(m, aSd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Te
	if Te == 0 {
		goto fh
	}
qj:
	aSe = m.G1
	aSf = *(*int32)(unsafe.Add(a, uint32(aSe)+uint32(_consts[98])))
	p8 = Fn4103(m, aSf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p8
	if p8 == 0 {
		goto fh
	}
	Tf = 0
	b2 = Fn4116(m, p8, Tf, Tf)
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
	Tg = *(*int32)(unsafe.Add(a, uint32(qa)))
	if 1073741823 < Tg {
		goto fi
	}
	Th = Tg + -1
	*(*int32)(unsafe.Add(a, uint32(qa))) = Th
	if Th != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, qa)
	a = m.M
fi:
	Ti = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ti
	aSg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aSh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aSi = m.Env.PyObject_SetItem(m, aSg, b2, aSh)
	a = m.M
	if !(Ti <= aSi) {
		Tj = 0
		c = b2
		d = 1481
		e = Tj
		f = Tj
		g = gt
		goto a
	}
	qb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Tk = *(*int32)(unsafe.Add(a, uint32(qb)))
	if 1073741823 < Tk {
		goto fj
	}
	Tl = Tk + -1
	*(*int32)(unsafe.Add(a, uint32(qb))) = Tl
	if Tl != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, qb)
	a = m.M
fj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Tm = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < Tm {
		goto fk
	}
	Tn = Tm + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = Tn
	if Tn != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
fk:
	qc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	To = *(*int32)(unsafe.Add(a, uint32(qc)))
	if 1073741823 < To {
		goto fl
	}
	Tp = To + -1
	*(*int32)(unsafe.Add(a, uint32(qc))) = Tp
	if Tp != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, qc)
	a = m.M
fl:
	Tq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Tq
	ea = m.G1
	aSj = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[433])))
	aSk = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[58])))
	aSl = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[1])))
	aSm = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[434])))
	qd = Fn4113(m, ea+826360, aSj, aSk, aSl, aSm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qd
	if qd == 0 {
		j = Tq
		k = 1483
		goto c
	}
	aSn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qd)
	a = m.M
	qe = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aSo = *(*int32)(unsafe.Add(a, uint32(qe)+4))
	aSp = m.G16
	aSq = m.G1
	Tr = *(*int32)(unsafe.Add(a, uint32(aSq)+uint32(_consts[435])))
	Ts = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aSo != aSp {
		goto ql
	}
	aSr = m.Env.PyDict_SetItem(m, qe, Tr, Ts)
	a = m.M
	Tt = aSr
qm:
	qf = 1
	if 0 <= Tt {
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
	aSs = m.Env.PyObject_SetItem(m, qe, Tr, Ts)
	a = m.M
	Tt = aSs
	goto qm
qn:
	qh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Tu = *(*int32)(unsafe.Add(a, uint32(qh)))
	if 1073741823 < Tu {
		goto fm
	}
	Tv = Tu + -1
	*(*int32)(unsafe.Add(a, uint32(qh))) = Tv
	if Tv != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, qh)
	a = m.M
fm:
	Tw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Tw
	aSt = m.G1
	aSu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aSv = *(*int32)(unsafe.Add(a, uint32(aSt)+uint32(_consts[435])))
	Tx = m.Env.PyObject_GetItem(m, aSu, aSv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Tx
	if Tx != 0 {
		goto qo
	}
	aSw = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aSx = *(*int32)(unsafe.Add(a, uint32(aSw)+uint32(_consts[435])))
	Ty = Fn4103(m, aSx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ty
	if Ty == 0 {
		j = Tw
		k = 1489
		goto c
	}
qo:
	aSy = m.G1
	aSz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aSA = *(*int32)(unsafe.Add(a, uint32(aSy)+uint32(_consts[298])))
	Tz = m.Env.PyObject_GetItem(m, aSz, aSA)
	a = m.M
	if Tz != 0 {
		bl = Tz
		goto fn
	}
	aSB = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aSC = *(*int32)(unsafe.Add(a, uint32(aSB)+uint32(_consts[298])))
	TA = Fn4103(m, aSC)
	a = m.M
	if TA != 0 {
		bl = TA
		goto fn
	}
	anx = 0
qp:
	anz = 0
	c = anx
	d = 1489
	e = anz
	f = anz
	g = qf
	goto a
fn:
	aSD = m.G1
	aSE = *(*int32)(unsafe.Add(a, uint32(aSD)+uint32(_consts[177])))
	qi = Fn4103(m, aSE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qi
	if qi == 0 {
		anx = bl
		goto qp
	}
	qj = 0
	TB = Fn4116(m, qi, qj, qj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = TB
	if TB == qj {
		goto fo
	}
	qk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	TC = *(*int32)(unsafe.Add(a, uint32(qk)))
	if 1073741823 < TC {
		goto fp
	}
	TD = TC + -1
	*(*int32)(unsafe.Add(a, uint32(qk))) = TD
	if TD != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, qk)
	a = m.M
fp:
	TE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = TE
	aSF = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aSG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aSH = m.Env.PyObject_SetItem(m, bl, aSF, aSG)
	a = m.M
	if aSH < TE {
		goto fo
	}
	TF = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < TF {
		goto fq
	}
	TG = TF + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = TG
	if TG != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
fq:
	ql = *(*int32)(unsafe.Add(a, uint32(b)+68))
	TH = *(*int32)(unsafe.Add(a, uint32(ql)))
	if 1073741823 < TH {
		goto fr
	}
	TI = TH + -1
	*(*int32)(unsafe.Add(a, uint32(ql))) = TI
	if TI != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, ql)
	a = m.M
fr:
	TJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = TJ
	qm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	TK = *(*int32)(unsafe.Add(a, uint32(qm)))
	if 1073741823 < TK {
		goto fs
	}
	TL = TK + -1
	*(*int32)(unsafe.Add(a, uint32(qm))) = TL
	if TL != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, qm)
	a = m.M
fs:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eb = m.G1
	aSI = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[436])))
	aSJ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[58])))
	aSK = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[1])))
	aSL = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[437])))
	qn = Fn4113(m, eb+826376, aSI, aSJ, aSK, aSL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qn
	if qn != 0 {
		goto qq
	}
	j = TJ
	k = 1491
	goto c
fo:
	anw = 0
	c = bl
	d = 1489
	e = anw
	f = anw
	g = qf
	goto a
qq:
	aSM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qn)
	a = m.M
	qo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aSN = *(*int32)(unsafe.Add(a, uint32(qo)+4))
	aSO = m.G16
	aSP = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(aSP)+uint32(_consts[438])))
	TN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aSN != aSO {
		goto qr
	}
	aSQ = m.Env.PyDict_SetItem(m, qo, TM, TN)
	a = m.M
	TO = aSQ
qs:
	ec = 1
	if 0 <= TO {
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
	aSR = m.Env.PyObject_SetItem(m, qo, TM, TN)
	a = m.M
	TO = aSR
	goto qs
qt:
	qq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	TP = *(*int32)(unsafe.Add(a, uint32(qq)))
	if 1073741823 < TP {
		goto ft
	}
	TQ = TP + -1
	*(*int32)(unsafe.Add(a, uint32(qq))) = TQ
	if TQ != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, qq)
	a = m.M
ft:
	TR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = TR
	aSS = m.G1
	aST = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aSU = *(*int32)(unsafe.Add(a, uint32(aSS)+uint32(_consts[438])))
	TS = m.Env.PyObject_GetItem(m, aST, aSU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = TS
	if TS != 0 {
		goto qu
	}
	aSV = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aSW = *(*int32)(unsafe.Add(a, uint32(aSV)+uint32(_consts[438])))
	TT = Fn4103(m, aSW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = TT
	if TT == 0 {
		j = TR
		k = 1493
		goto c
	}
qu:
	aSX = m.G1
	aSY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aSZ = *(*int32)(unsafe.Add(a, uint32(aSX)+uint32(_consts[298])))
	TU = m.Env.PyObject_GetItem(m, aSY, aSZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = TU
	if TU != 0 {
		goto qv
	}
	aS0 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aS1 = *(*int32)(unsafe.Add(a, uint32(aS0)+uint32(_consts[298])))
	TV = Fn4103(m, aS1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = TV
	if TV == 0 {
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
	aS2 = m.G1
	aS3 = *(*int32)(unsafe.Add(a, uint32(aS2)+uint32(_consts[102])))
	b3 = Fn4103(m, aS3)
	a = m.M
	if b3 == 0 {
		fp = qs
		fq = ec
		goto t
	}
	TW = 0
	TX = Fn4116(m, b3, TW, TW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = TX
	if TX == 0 {
		r = b3
		s = qs
		t = ec
		goto e
	}
	TY = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < TY {
		goto fu
	}
	TZ = TY + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = TZ
	if TZ != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
fu:
	gu = 0
	aS4 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aS5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aS6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aS7 = m.Env.PyObject_SetItem(m, aS4, aS5, aS6)
	a = m.M
	if aS7 < gu {
		c = gu
		d = qs
		e = gu
		f = gu
		g = ec
		goto a
	}
	qt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	T1 = *(*int32)(unsafe.Add(a, uint32(qt)))
	if 1073741823 < T1 {
		goto fv
	}
	T2 = T1 + -1
	*(*int32)(unsafe.Add(a, uint32(qt))) = T2
	if T2 != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, qt)
	a = m.M
fv:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	qu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	T3 = *(*int32)(unsafe.Add(a, uint32(qu)))
	if 1073741823 < T3 {
		goto fw
	}
	T4 = T3 + -1
	*(*int32)(unsafe.Add(a, uint32(qu))) = T4
	if T4 != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, qu)
	a = m.M
fw:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	qv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T5 = *(*int32)(unsafe.Add(a, uint32(qv)))
	if 1073741823 < T5 {
		goto fx
	}
	T6 = T5 + -1
	*(*int32)(unsafe.Add(a, uint32(qv))) = T6
	if T6 != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, qv)
	a = m.M
fx:
	T7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T7
	ed = m.G1
	aS8 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[439])))
	aS9 = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[58])))
	aTa = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[1])))
	aTb = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[440])))
	qw = Fn4113(m, ed+826392, aS8, aS9, aTa, aTb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qw
	if qw == 0 {
		j = T7
		k = 1495
		goto c
	}
	aTc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qw)
	a = m.M
	qx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aTd = *(*int32)(unsafe.Add(a, uint32(qx)+4))
	aTe = m.G16
	aTf = m.G1
	T8 = *(*int32)(unsafe.Add(a, uint32(aTf)+uint32(_consts[441])))
	T9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aTd != aTe {
		goto qw
	}
	aTg = m.Env.PyDict_SetItem(m, qx, T8, T9)
	a = m.M
	Ua = aTg
qx:
	gv = 1
	if 0 <= Ua {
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
	aTh = m.Env.PyObject_SetItem(m, qx, T8, T9)
	a = m.M
	Ua = aTh
	goto qx
qy:
	qz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ub = *(*int32)(unsafe.Add(a, uint32(qz)))
	if 1073741823 < Ub {
		goto fy
	}
	Uc = Ub + -1
	*(*int32)(unsafe.Add(a, uint32(qz))) = Uc
	if Uc != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, qz)
	a = m.M
fy:
	Ud = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ud
	aTi = m.G1
	aTj = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aTk = *(*int32)(unsafe.Add(a, uint32(aTi)+uint32(_consts[441])))
	Ue = m.Env.PyObject_GetItem(m, aTj, aTk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ue
	if Ue != 0 {
		goto qz
	}
	aTl = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aTm = *(*int32)(unsafe.Add(a, uint32(aTl)+uint32(_consts[441])))
	Uf = Fn4103(m, aTm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Uf
	if Uf == 0 {
		j = Ud
		k = 1501
		goto c
	}
qz:
	aTn = m.G1
	aTo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aTp = *(*int32)(unsafe.Add(a, uint32(aTn)+uint32(_consts[298])))
	Ug = m.Env.PyObject_GetItem(m, aTo, aTp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Ug
	if Ug != 0 {
		goto qA
	}
	aTq = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aTr = *(*int32)(unsafe.Add(a, uint32(aTq)+uint32(_consts[298])))
	Uh = Fn4103(m, aTr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Uh
	if Uh == 0 {
		goto fz
	}
qA:
	aTs = m.G1
	aTt = *(*int32)(unsafe.Add(a, uint32(aTs)+uint32(_consts[104])))
	qA = Fn4103(m, aTt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = qA
	if qA == 0 {
		goto fz
	}
	Ui = 0
	b4 = Fn4116(m, qA, Ui, Ui)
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
	Uj = *(*int32)(unsafe.Add(a, uint32(qC)))
	if 1073741823 < Uj {
		goto fA
	}
	Uk = Uj + -1
	*(*int32)(unsafe.Add(a, uint32(qC))) = Uk
	if Uk != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, qC)
	a = m.M
fA:
	Ul = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ul
	aTu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aTv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aTw = m.Env.PyObject_SetItem(m, aTu, b4, aTv)
	a = m.M
	if !(Ul <= aTw) {
		Um = 0
		c = b4
		d = 1501
		e = Um
		f = Um
		g = gv
		goto a
	}
	qD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Un = *(*int32)(unsafe.Add(a, uint32(qD)))
	if 1073741823 < Un {
		goto fB
	}
	Uo = Un + -1
	*(*int32)(unsafe.Add(a, uint32(qD))) = Uo
	if Uo != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, qD)
	a = m.M
fB:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Up = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Up {
		goto fC
	}
	Uq = Up + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = Uq
	if Uq != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
fC:
	qE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ur = *(*int32)(unsafe.Add(a, uint32(qE)))
	if 1073741823 < Ur {
		goto fD
	}
	Us = Ur + -1
	*(*int32)(unsafe.Add(a, uint32(qE))) = Us
	if Us != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, qE)
	a = m.M
fD:
	Ut = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ut
	ee = m.G1
	aTx = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[442])))
	aTy = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[58])))
	aTz = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[1])))
	aTA = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[443])))
	qF = Fn4113(m, ee+826408, aTx, aTy, aTz, aTA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qF
	if qF == 0 {
		j = Ut
		k = 1503
		goto c
	}
	aTB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qF)
	a = m.M
	qG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aTC = *(*int32)(unsafe.Add(a, uint32(qG)+4))
	aTD = m.G16
	aTE = m.G1
	Uu = *(*int32)(unsafe.Add(a, uint32(aTE)+uint32(_consts[444])))
	Uv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aTC != aTD {
		goto qC
	}
	aTF = m.Env.PyDict_SetItem(m, qG, Uu, Uv)
	a = m.M
	Uw = aTF
qD:
	qH = 1
	if 0 <= Uw {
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
	aTG = m.Env.PyObject_SetItem(m, qG, Uu, Uv)
	a = m.M
	Uw = aTG
	goto qD
qE:
	qJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Ux = *(*int32)(unsafe.Add(a, uint32(qJ)))
	if 1073741823 < Ux {
		goto fE
	}
	Uy = Ux + -1
	*(*int32)(unsafe.Add(a, uint32(qJ))) = Uy
	if Uy != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, qJ)
	a = m.M
fE:
	Uz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Uz
	aTH = m.G1
	aTI = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aTJ = *(*int32)(unsafe.Add(a, uint32(aTH)+uint32(_consts[444])))
	UA = m.Env.PyObject_GetItem(m, aTI, aTJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UA
	if UA != 0 {
		goto qF
	}
	aTK = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aTL = *(*int32)(unsafe.Add(a, uint32(aTK)+uint32(_consts[444])))
	UB = Fn4103(m, aTL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UB
	if UB == 0 {
		j = Uz
		k = 1509
		goto c
	}
qF:
	aTM = m.G1
	aTN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aTO = *(*int32)(unsafe.Add(a, uint32(aTM)+uint32(_consts[298])))
	UC = m.Env.PyObject_GetItem(m, aTN, aTO)
	a = m.M
	if UC != 0 {
		bm = UC
		goto fF
	}
	aTP = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aTQ = *(*int32)(unsafe.Add(a, uint32(aTP)+uint32(_consts[298])))
	UD = Fn4103(m, aTQ)
	a = m.M
	if UD != 0 {
		bm = UD
		goto fF
	}
	anu = 0
qG:
	anv = 0
	c = anu
	d = 1509
	e = anv
	f = anv
	g = qH
	goto a
fF:
	aTR = m.G1
	aTS = *(*int32)(unsafe.Add(a, uint32(aTR)+uint32(_consts[183])))
	qK = Fn4103(m, aTS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = qK
	if qK == 0 {
		anu = bm
		goto qG
	}
	qL = 0
	UE = Fn4116(m, qK, qL, qL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = UE
	if UE == qL {
		goto fG
	}
	qM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	UF = *(*int32)(unsafe.Add(a, uint32(qM)))
	if 1073741823 < UF {
		goto fH
	}
	UG = UF + -1
	*(*int32)(unsafe.Add(a, uint32(qM))) = UG
	if UG != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, qM)
	a = m.M
fH:
	UH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = UH
	aTT = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aTU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aTV = m.Env.PyObject_SetItem(m, bm, aTT, aTU)
	a = m.M
	if aTV < UH {
		goto fG
	}
	UI = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < UI {
		goto fI
	}
	UJ = UI + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = UJ
	if UJ != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
fI:
	qN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	UK = *(*int32)(unsafe.Add(a, uint32(qN)))
	if 1073741823 < UK {
		goto fJ
	}
	UL = UK + -1
	*(*int32)(unsafe.Add(a, uint32(qN))) = UL
	if UL != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, qN)
	a = m.M
fJ:
	UM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = UM
	qO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	UN = *(*int32)(unsafe.Add(a, uint32(qO)))
	if 1073741823 < UN {
		goto fK
	}
	UO = UN + -1
	*(*int32)(unsafe.Add(a, uint32(qO))) = UO
	if UO != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, qO)
	a = m.M
fK:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ef = m.G1
	aTW = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[445])))
	aTX = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[58])))
	aTY = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[1])))
	aTZ = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[446])))
	qP = Fn4113(m, ef+826424, aTW, aTX, aTY, aTZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qP
	if qP != 0 {
		goto qH
	}
	j = UM
	k = 1511
	goto c
fG:
	ant = 0
	c = bm
	d = 1509
	e = ant
	f = ant
	g = qH
	goto a
qH:
	aT0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qP)
	a = m.M
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aT1 = *(*int32)(unsafe.Add(a, uint32(qQ)+4))
	aT2 = m.G16
	aT3 = m.G1
	UP = *(*int32)(unsafe.Add(a, uint32(aT3)+uint32(_consts[447])))
	UQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aT1 != aT2 {
		goto qI
	}
	aT4 = m.Env.PyDict_SetItem(m, qQ, UP, UQ)
	a = m.M
	UR = aT4
qJ:
	eg = 1
	if 0 <= UR {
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
	aT5 = m.Env.PyObject_SetItem(m, qQ, UP, UQ)
	a = m.M
	UR = aT5
	goto qJ
qK:
	qS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	US = *(*int32)(unsafe.Add(a, uint32(qS)))
	if 1073741823 < US {
		goto fL
	}
	UT = US + -1
	*(*int32)(unsafe.Add(a, uint32(qS))) = UT
	if UT != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, qS)
	a = m.M
fL:
	UU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UU
	aT6 = m.G1
	aT7 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aT8 = *(*int32)(unsafe.Add(a, uint32(aT6)+uint32(_consts[447])))
	UV = m.Env.PyObject_GetItem(m, aT7, aT8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UV
	if UV != 0 {
		goto qL
	}
	aT9 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aUa = *(*int32)(unsafe.Add(a, uint32(aT9)+uint32(_consts[447])))
	UW = Fn4103(m, aUa)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = UW
	if UW == 0 {
		j = UU
		k = 1517
		goto c
	}
qL:
	aUb = m.G1
	aUc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aUd = *(*int32)(unsafe.Add(a, uint32(aUb)+uint32(_consts[298])))
	UX = m.Env.PyObject_GetItem(m, aUc, aUd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = UX
	if UX != 0 {
		goto qM
	}
	aUe = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aUf = *(*int32)(unsafe.Add(a, uint32(aUe)+uint32(_consts[298])))
	UY = Fn4103(m, aUf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = UY
	if UY == 0 {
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
	aUg = m.G1
	aUh = *(*int32)(unsafe.Add(a, uint32(aUg)+uint32(_consts[185])))
	b5 = Fn4103(m, aUh)
	a = m.M
	if b5 == 0 {
		fp = qU
		fq = eg
		goto t
	}
	UZ = 0
	U0 = Fn4116(m, b5, UZ, UZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U0
	if U0 == 0 {
		r = b5
		s = qU
		t = eg
		goto e
	}
	U1 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < U1 {
		goto fM
	}
	U2 = U1 + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = U2
	if U2 != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
fM:
	gw = 0
	aUi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aUj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aUk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aUl = m.Env.PyObject_SetItem(m, aUi, aUj, aUk)
	a = m.M
	if aUl < gw {
		c = gw
		d = qU
		e = gw
		f = gw
		g = eg
		goto a
	}
	qV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	U3 = *(*int32)(unsafe.Add(a, uint32(qV)))
	if 1073741823 < U3 {
		goto fN
	}
	U4 = U3 + -1
	*(*int32)(unsafe.Add(a, uint32(qV))) = U4
	if U4 != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, qV)
	a = m.M
fN:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	qW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	U5 = *(*int32)(unsafe.Add(a, uint32(qW)))
	if 1073741823 < U5 {
		goto fO
	}
	U6 = U5 + -1
	*(*int32)(unsafe.Add(a, uint32(qW))) = U6
	if U6 != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, qW)
	a = m.M
fO:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	qX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U7 = *(*int32)(unsafe.Add(a, uint32(qX)))
	if 1073741823 < U7 {
		goto fP
	}
	U8 = U7 + -1
	*(*int32)(unsafe.Add(a, uint32(qX))) = U8
	if U8 != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, qX)
	a = m.M
fP:
	U9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U9
	eh = m.G1
	aUm = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[448])))
	aUn = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[58])))
	aUo = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[1])))
	aUp = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[449])))
	qY = Fn4113(m, eh+826440, aUm, aUn, aUo, aUp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = qY
	if qY == 0 {
		j = U9
		k = 1519
		goto c
	}
	aUq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qY)
	a = m.M
	qZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aUr = *(*int32)(unsafe.Add(a, uint32(qZ)+4))
	aUs = m.G16
	aUt = m.G1
	Va = *(*int32)(unsafe.Add(a, uint32(aUt)+uint32(_consts[450])))
	Vb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aUr != aUs {
		goto qN
	}
	aUu = m.Env.PyDict_SetItem(m, qZ, Va, Vb)
	a = m.M
	Vc = aUu
qO:
	gx = 1
	if 0 <= Vc {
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
	aUv = m.Env.PyObject_SetItem(m, qZ, Va, Vb)
	a = m.M
	Vc = aUv
	goto qO
qP:
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Vd = *(*int32)(unsafe.Add(a, uint32(q1)))
	if 1073741823 < Vd {
		goto fQ
	}
	Ve = Vd + -1
	*(*int32)(unsafe.Add(a, uint32(q1))) = Ve
	if Ve != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, q1)
	a = m.M
fQ:
	Vf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Vf
	aUw = m.G1
	aUx = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aUy = *(*int32)(unsafe.Add(a, uint32(aUw)+uint32(_consts[450])))
	Vg = m.Env.PyObject_GetItem(m, aUx, aUy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Vg
	if Vg != 0 {
		goto qQ
	}
	aUz = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aUA = *(*int32)(unsafe.Add(a, uint32(aUz)+uint32(_consts[450])))
	Vh = Fn4103(m, aUA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Vh
	if Vh == 0 {
		j = Vf
		k = 1532
		goto c
	}
qQ:
	aUB = m.G1
	aUC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aUD = *(*int32)(unsafe.Add(a, uint32(aUB)+uint32(_consts[298])))
	Vi = m.Env.PyObject_GetItem(m, aUC, aUD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Vi
	if Vi != 0 {
		goto qR
	}
	aUE = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aUF = *(*int32)(unsafe.Add(a, uint32(aUE)+uint32(_consts[298])))
	Vj = Fn4103(m, aUF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Vj
	if Vj == 0 {
		goto fR
	}
qR:
	aUG = m.G1
	aUH = *(*int32)(unsafe.Add(a, uint32(aUG)+uint32(_consts[201])))
	q2 = Fn4103(m, aUH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q2
	if q2 == 0 {
		goto fR
	}
	Vk = 0
	b6 = Fn4116(m, q2, Vk, Vk)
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
	Vl = *(*int32)(unsafe.Add(a, uint32(q4)))
	if 1073741823 < Vl {
		goto fS
	}
	Vm = Vl + -1
	*(*int32)(unsafe.Add(a, uint32(q4))) = Vm
	if Vm != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, q4)
	a = m.M
fS:
	Vn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Vn
	aUI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aUJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aUK = m.Env.PyObject_SetItem(m, aUI, b6, aUJ)
	a = m.M
	if !(Vn <= aUK) {
		Vo = 0
		c = b6
		d = 1532
		e = Vo
		f = Vo
		g = gx
		goto a
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Vp = *(*int32)(unsafe.Add(a, uint32(q5)))
	if 1073741823 < Vp {
		goto fT
	}
	Vq = Vp + -1
	*(*int32)(unsafe.Add(a, uint32(q5))) = Vq
	if Vq != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, q5)
	a = m.M
fT:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Vr = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Vr {
		goto fU
	}
	Vs = Vr + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = Vs
	if Vs != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
fU:
	q6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Vt = *(*int32)(unsafe.Add(a, uint32(q6)))
	if 1073741823 < Vt {
		goto fV
	}
	Vu = Vt + -1
	*(*int32)(unsafe.Add(a, uint32(q6))) = Vu
	if Vu != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, q6)
	a = m.M
fV:
	Vv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Vv
	ei = m.G1
	aUL = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[451])))
	aUM = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[58])))
	aUN = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[1])))
	aUO = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[452])))
	q7 = Fn4113(m, ei+826456, aUL, aUM, aUN, aUO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q7
	if q7 == 0 {
		j = Vv
		k = 1534
		goto c
	}
	aUP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q7)
	a = m.M
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aUQ = *(*int32)(unsafe.Add(a, uint32(q8)+4))
	aUR = m.G16
	aUS = m.G1
	Vw = *(*int32)(unsafe.Add(a, uint32(aUS)+uint32(_consts[453])))
	Vx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aUQ != aUR {
		goto qT
	}
	aUT = m.Env.PyDict_SetItem(m, q8, Vw, Vx)
	a = m.M
	Vy = aUT
qU:
	q9 = 1
	if 0 <= Vy {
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
	aUU = m.Env.PyObject_SetItem(m, q8, Vw, Vx)
	a = m.M
	Vy = aUU
	goto qU
qV:
	rb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Vz = *(*int32)(unsafe.Add(a, uint32(rb)))
	if 1073741823 < Vz {
		goto fW
	}
	VA = Vz + -1
	*(*int32)(unsafe.Add(a, uint32(rb))) = VA
	if VA != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, rb)
	a = m.M
fW:
	VB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = VB
	aUV = m.G1
	aUW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aUX = *(*int32)(unsafe.Add(a, uint32(aUV)+uint32(_consts[453])))
	VC = m.Env.PyObject_GetItem(m, aUW, aUX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = VC
	if VC != 0 {
		goto qW
	}
	aUY = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aUZ = *(*int32)(unsafe.Add(a, uint32(aUY)+uint32(_consts[453])))
	VD = Fn4103(m, aUZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = VD
	if VD == 0 {
		j = VB
		k = 1543
		goto c
	}
qW:
	aU0 = m.G1
	aU1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aU2 = *(*int32)(unsafe.Add(a, uint32(aU0)+uint32(_consts[298])))
	VE = m.Env.PyObject_GetItem(m, aU1, aU2)
	a = m.M
	if VE != 0 {
		bn = VE
		goto fX
	}
	aU3 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aU4 = *(*int32)(unsafe.Add(a, uint32(aU3)+uint32(_consts[298])))
	VF = Fn4103(m, aU4)
	a = m.M
	if VF != 0 {
		bn = VF
		goto fX
	}
	anr = 0
qX:
	ans = 0
	c = anr
	d = 1543
	e = ans
	f = ans
	g = q9
	goto a
fX:
	aU5 = m.G1
	aU6 = *(*int32)(unsafe.Add(a, uint32(aU5)+uint32(_consts[203])))
	rc = Fn4103(m, aU6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rc
	if rc == 0 {
		anr = bn
		goto qX
	}
	rd = 0
	VG = Fn4116(m, rc, rd, rd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = VG
	if VG == rd {
		goto fY
	}
	re = *(*int32)(unsafe.Add(a, uint32(b)+56))
	VH = *(*int32)(unsafe.Add(a, uint32(re)))
	if 1073741823 < VH {
		goto fZ
	}
	VI = VH + -1
	*(*int32)(unsafe.Add(a, uint32(re))) = VI
	if VI != 0 {
		goto fZ
	}
	m.Env.X_Py_Dealloc(m, re)
	a = m.M
fZ:
	VJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = VJ
	aU7 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aU8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aU9 = m.Env.PyObject_SetItem(m, bn, aU7, aU8)
	a = m.M
	if aU9 < VJ {
		goto fY
	}
	VK = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < VK {
		goto f0
	}
	VL = VK + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = VL
	if VL != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
f0:
	rf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	VM = *(*int32)(unsafe.Add(a, uint32(rf)))
	if 1073741823 < VM {
		goto f1
	}
	VN = VM + -1
	*(*int32)(unsafe.Add(a, uint32(rf))) = VN
	if VN != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, rf)
	a = m.M
f1:
	VO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = VO
	rg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	VP = *(*int32)(unsafe.Add(a, uint32(rg)))
	if 1073741823 < VP {
		goto f2
	}
	VQ = VP + -1
	*(*int32)(unsafe.Add(a, uint32(rg))) = VQ
	if VQ != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, rg)
	a = m.M
f2:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ej = m.G1
	aVa = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[454])))
	aVb = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[58])))
	aVc = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[1])))
	aVd = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[455])))
	rh = Fn4113(m, ej+826472, aVa, aVb, aVc, aVd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rh
	if rh != 0 {
		goto qY
	}
	j = VO
	k = 1545
	goto c
fY:
	anq = 0
	c = bn
	d = 1543
	e = anq
	f = anq
	g = q9
	goto a
qY:
	aVe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, rh)
	a = m.M
	ri = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aVf = *(*int32)(unsafe.Add(a, uint32(ri)+4))
	aVg = m.G16
	aVh = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(aVh)+uint32(_consts[456])))
	VS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aVf != aVg {
		goto qZ
	}
	aVi = m.Env.PyDict_SetItem(m, ri, VR, VS)
	a = m.M
	VT = aVi
q0:
	ek = 1
	if 0 <= VT {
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
	aVj = m.Env.PyObject_SetItem(m, ri, VR, VS)
	a = m.M
	VT = aVj
	goto q0
q1:
	rk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	VU = *(*int32)(unsafe.Add(a, uint32(rk)))
	if 1073741823 < VU {
		goto f3
	}
	VV = VU + -1
	*(*int32)(unsafe.Add(a, uint32(rk))) = VV
	if VV != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, rk)
	a = m.M
f3:
	VW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = VW
	aVk = m.G1
	aVl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aVm = *(*int32)(unsafe.Add(a, uint32(aVk)+uint32(_consts[456])))
	VX = m.Env.PyObject_GetItem(m, aVl, aVm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = VX
	if VX != 0 {
		goto q2
	}
	aVn = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aVo = *(*int32)(unsafe.Add(a, uint32(aVn)+uint32(_consts[456])))
	VY = Fn4103(m, aVo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = VY
	if VY == 0 {
		j = VW
		k = 1550
		goto c
	}
q2:
	aVp = m.G1
	aVq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aVr = *(*int32)(unsafe.Add(a, uint32(aVp)+uint32(_consts[298])))
	VZ = m.Env.PyObject_GetItem(m, aVq, aVr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = VZ
	if VZ != 0 {
		goto q3
	}
	aVs = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aVt = *(*int32)(unsafe.Add(a, uint32(aVs)+uint32(_consts[298])))
	V0 = Fn4103(m, aVt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V0
	if V0 == 0 {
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
	aVu = m.G1
	aVv = *(*int32)(unsafe.Add(a, uint32(aVu)+uint32(_consts[205])))
	b7 = Fn4103(m, aVv)
	a = m.M
	if b7 == 0 {
		fp = rm
		fq = ek
		goto t
	}
	V1 = 0
	V2 = Fn4116(m, b7, V1, V1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V2
	if V2 == 0 {
		r = b7
		s = rm
		t = ek
		goto e
	}
	V3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < V3 {
		goto f4
	}
	V4 = V3 + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = V4
	if V4 != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
f4:
	gy = 0
	aVw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aVx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aVz = m.Env.PyObject_SetItem(m, aVw, aVx, aVy)
	a = m.M
	if aVz < gy {
		c = gy
		d = rm
		e = gy
		f = gy
		g = ek
		goto a
	}
	rn = *(*int32)(unsafe.Add(a, uint32(b)+68))
	V5 = *(*int32)(unsafe.Add(a, uint32(rn)))
	if 1073741823 < V5 {
		goto f5
	}
	V6 = V5 + -1
	*(*int32)(unsafe.Add(a, uint32(rn))) = V6
	if V6 != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, rn)
	a = m.M
f5:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ro = *(*int32)(unsafe.Add(a, uint32(b)+56))
	V7 = *(*int32)(unsafe.Add(a, uint32(ro)))
	if 1073741823 < V7 {
		goto f6
	}
	V8 = V7 + -1
	*(*int32)(unsafe.Add(a, uint32(ro))) = V8
	if V8 != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, ro)
	a = m.M
f6:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	rp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	V9 = *(*int32)(unsafe.Add(a, uint32(rp)))
	if 1073741823 < V9 {
		goto f7
	}
	Wa = V9 + -1
	*(*int32)(unsafe.Add(a, uint32(rp))) = Wa
	if Wa != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, rp)
	a = m.M
f7:
	Wb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Wb
	el = m.G1
	aVA = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[457])))
	aVB = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[58])))
	aVC = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[1])))
	aVD = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[458])))
	rq = Fn4113(m, el+826488, aVA, aVB, aVC, aVD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rq
	if rq == 0 {
		j = Wb
		k = 1552
		goto c
	}
	aVE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, rq)
	a = m.M
	rr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aVF = *(*int32)(unsafe.Add(a, uint32(rr)+4))
	aVG = m.G16
	aVH = m.G1
	Wc = *(*int32)(unsafe.Add(a, uint32(aVH)+uint32(_consts[459])))
	Wd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aVF != aVG {
		goto q4
	}
	aVI = m.Env.PyDict_SetItem(m, rr, Wc, Wd)
	a = m.M
	We = aVI
q5:
	gz = 1
	if 0 <= We {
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
	aVJ = m.Env.PyObject_SetItem(m, rr, Wc, Wd)
	a = m.M
	We = aVJ
	goto q5
q6:
	rt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Wf = *(*int32)(unsafe.Add(a, uint32(rt)))
	if 1073741823 < Wf {
		goto f8
	}
	Wg = Wf + -1
	*(*int32)(unsafe.Add(a, uint32(rt))) = Wg
	if Wg != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, rt)
	a = m.M
f8:
	Wh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Wh
	aVK = m.G1
	aVL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aVM = *(*int32)(unsafe.Add(a, uint32(aVK)+uint32(_consts[459])))
	Wi = m.Env.PyObject_GetItem(m, aVL, aVM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Wi
	if Wi != 0 {
		goto q7
	}
	aVN = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aVO = *(*int32)(unsafe.Add(a, uint32(aVN)+uint32(_consts[459])))
	Wj = Fn4103(m, aVO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Wj
	if Wj == 0 {
		j = Wh
		k = 1556
		goto c
	}
q7:
	aVP = m.G1
	aVQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aVR = *(*int32)(unsafe.Add(a, uint32(aVP)+uint32(_consts[298])))
	Wk = m.Env.PyObject_GetItem(m, aVQ, aVR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Wk
	if Wk != 0 {
		goto q8
	}
	aVS = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aVT = *(*int32)(unsafe.Add(a, uint32(aVS)+uint32(_consts[298])))
	Wl = Fn4103(m, aVT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Wl
	if Wl == 0 {
		goto f9
	}
q8:
	aVU = m.G1
	aVV = *(*int32)(unsafe.Add(a, uint32(aVU)+uint32(_consts[100])))
	ru = Fn4103(m, aVV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ru
	if ru == 0 {
		goto f9
	}
	Wm = 0
	b8 = Fn4116(m, ru, Wm, Wm)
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
	Wn = *(*int32)(unsafe.Add(a, uint32(rw)))
	if 1073741823 < Wn {
		goto ga
	}
	Wo = Wn + -1
	*(*int32)(unsafe.Add(a, uint32(rw))) = Wo
	if Wo != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, rw)
	a = m.M
ga:
	Wp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Wp
	aVW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aVX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aVY = m.Env.PyObject_SetItem(m, aVW, b8, aVX)
	a = m.M
	if !(Wp <= aVY) {
		Wq = 0
		c = b8
		d = 1556
		e = Wq
		f = Wq
		g = gz
		goto a
	}
	rx = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Wr = *(*int32)(unsafe.Add(a, uint32(rx)))
	if 1073741823 < Wr {
		goto gb
	}
	Ws = Wr + -1
	*(*int32)(unsafe.Add(a, uint32(rx))) = Ws
	if Ws != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, rx)
	a = m.M
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Wt = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < Wt {
		goto gc
	}
	Wu = Wt + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = Wu
	if Wu != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
gc:
	ry = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Wv = *(*int32)(unsafe.Add(a, uint32(ry)))
	if 1073741823 < Wv {
		goto gd
	}
	Ww = Wv + -1
	*(*int32)(unsafe.Add(a, uint32(ry))) = Ww
	if Ww != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, ry)
	a = m.M
gd:
	Wx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Wx
	em = m.G1
	aVZ = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[460])))
	aV0 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[58])))
	aV1 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[1])))
	aV2 = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[461])))
	rz = Fn4113(m, em+826504, aVZ, aV0, aV1, aV2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rz
	if rz == 0 {
		j = Wx
		k = 1558
		goto c
	}
	aV3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, rz)
	a = m.M
	rA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aV4 = *(*int32)(unsafe.Add(a, uint32(rA)+4))
	aV5 = m.G16
	aV6 = m.G1
	Wy = *(*int32)(unsafe.Add(a, uint32(aV6)+uint32(_consts[462])))
	Wz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aV4 != aV5 {
		goto ra
	}
	aV7 = m.Env.PyDict_SetItem(m, rA, Wy, Wz)
	a = m.M
	WA = aV7
rb:
	rB = 1
	if 0 <= WA {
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
	aV8 = m.Env.PyObject_SetItem(m, rA, Wy, Wz)
	a = m.M
	WA = aV8
	goto rb
rc:
	rD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	WB = *(*int32)(unsafe.Add(a, uint32(rD)))
	if 1073741823 < WB {
		goto ge
	}
	WC = WB + -1
	*(*int32)(unsafe.Add(a, uint32(rD))) = WC
	if WC != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, rD)
	a = m.M
ge:
	WD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = WD
	aV9 = m.G1
	aWa = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aWb = *(*int32)(unsafe.Add(a, uint32(aV9)+uint32(_consts[462])))
	WE = m.Env.PyObject_GetItem(m, aWa, aWb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = WE
	if WE != 0 {
		goto rd
	}
	aWc = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aWd = *(*int32)(unsafe.Add(a, uint32(aWc)+uint32(_consts[462])))
	WF = Fn4103(m, aWd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = WF
	if WF == 0 {
		j = WD
		k = 1561
		goto c
	}
rd:
	aWe = m.G1
	aWf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aWg = *(*int32)(unsafe.Add(a, uint32(aWe)+uint32(_consts[298])))
	WG = m.Env.PyObject_GetItem(m, aWf, aWg)
	a = m.M
	if WG != 0 {
		bo = WG
		goto gf
	}
	aWh = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aWi = *(*int32)(unsafe.Add(a, uint32(aWh)+uint32(_consts[298])))
	WH = Fn4103(m, aWi)
	a = m.M
	if WH != 0 {
		bo = WH
		goto gf
	}
	ano = 0
re:
	anp = 0
	c = ano
	d = 1561
	e = anp
	f = anp
	g = rB
	goto a
gf:
	aWj = m.G1
	aWk = *(*int32)(unsafe.Add(a, uint32(aWj)+uint32(_consts[179])))
	rE = Fn4103(m, aWk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = rE
	if rE == 0 {
		ano = bo
		goto re
	}
	rF = 0
	WI = Fn4116(m, rE, rF, rF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = WI
	if WI == rF {
		goto gg
	}
	rG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	WJ = *(*int32)(unsafe.Add(a, uint32(rG)))
	if 1073741823 < WJ {
		goto gh
	}
	WK = WJ + -1
	*(*int32)(unsafe.Add(a, uint32(rG))) = WK
	if WK != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, rG)
	a = m.M
gh:
	WL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = WL
	aWl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aWm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aWn = m.Env.PyObject_SetItem(m, bo, aWl, aWm)
	a = m.M
	if aWn < WL {
		goto gg
	}
	WM = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < WM {
		goto gi
	}
	WN = WM + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = WN
	if WN != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
gi:
	rH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	WO = *(*int32)(unsafe.Add(a, uint32(rH)))
	if 1073741823 < WO {
		goto gj
	}
	WP = WO + -1
	*(*int32)(unsafe.Add(a, uint32(rH))) = WP
	if WP != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, rH)
	a = m.M
gj:
	WQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = WQ
	rI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	WR = *(*int32)(unsafe.Add(a, uint32(rI)))
	if 1073741823 < WR {
		goto gk
	}
	WS = WR + -1
	*(*int32)(unsafe.Add(a, uint32(rI))) = WS
	if WS != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, rI)
	a = m.M
gk:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	en = m.G1
	aWo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[463])))
	aWp = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[58])))
	aWq = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[1])))
	aWr = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[464])))
	rJ = Fn4113(m, en+826520, aWo, aWp, aWq, aWr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rJ
	if rJ != 0 {
		goto rf
	}
	h = WQ
	i = 1563
b:
	anm = 0
	W = anm
	X = h
	bD = 1
	Y = anm
	bE = i
	goto q
gg:
	ann = 0
	c = bo
	d = 1561
	e = ann
	f = ann
	g = rB
	goto a
rf:
	aWs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, rJ)
	a = m.M
	rK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aWt = *(*int32)(unsafe.Add(a, uint32(rK)+4))
	aWu = m.G16
	aWv = m.G1
	WT = *(*int32)(unsafe.Add(a, uint32(aWv)+uint32(_consts[465])))
	WU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aWt != aWu {
		goto rg
	}
	aWw = m.Env.PyDict_SetItem(m, rK, WT, WU)
	a = m.M
	WV = aWw
rh:
	eo = 1
	if 0 <= WV {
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
	aWx = m.Env.PyObject_SetItem(m, rK, WT, WU)
	a = m.M
	WV = aWx
	goto rh
ri:
	rM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	WW = *(*int32)(unsafe.Add(a, uint32(rM)))
	if 1073741823 < WW {
		goto gl
	}
	WX = WW + -1
	*(*int32)(unsafe.Add(a, uint32(rM))) = WX
	if WX != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, rM)
	a = m.M
gl:
	WY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = WY
	aWy = m.G1
	aWz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aWA = *(*int32)(unsafe.Add(a, uint32(aWy)+uint32(_consts[465])))
	WZ = m.Env.PyObject_GetItem(m, aWz, aWA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = WZ
	if WZ != 0 {
		goto rj
	}
	aWB = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aWC = *(*int32)(unsafe.Add(a, uint32(aWB)+uint32(_consts[465])))
	W0 = Fn4103(m, aWC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W0
	if W0 == 0 {
		h = WY
		i = 1566
		goto b
	}
rj:
	aWD = m.G1
	aWE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aWF = *(*int32)(unsafe.Add(a, uint32(aWD)+uint32(_consts[298])))
	W1 = m.Env.PyObject_GetItem(m, aWE, aWF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W1
	if W1 != 0 {
		goto rk
	}
	aWG = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aWH = *(*int32)(unsafe.Add(a, uint32(aWG)+uint32(_consts[298])))
	W2 = Fn4103(m, aWH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W2
	if W2 == 0 {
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
	aWI = m.G1
	aWJ = *(*int32)(unsafe.Add(a, uint32(aWI)+uint32(_consts[181])))
	b9 = Fn4103(m, aWJ)
	a = m.M
	if b9 == 0 {
		J = rO
		K = eo
		goto j
	}
	W3 = 0
	W4 = Fn4116(m, b9, W3, W3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W4
	if W4 == 0 {
		r = b9
		s = rO
		t = eo
		goto e
	}
	W5 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < W5 {
		goto gm
	}
	W6 = W5 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = W6
	if W6 != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
gm:
	gA = 0
	aWK = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aWL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aWM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aWN = m.Env.PyObject_SetItem(m, aWK, aWL, aWM)
	a = m.M
	if aWN < gA {
		c = gA
		d = rO
		e = gA
		f = gA
		g = eo
		goto a
	}
	rP = *(*int32)(unsafe.Add(a, uint32(b)+68))
	W7 = *(*int32)(unsafe.Add(a, uint32(rP)))
	if 1073741823 < W7 {
		goto gn
	}
	W8 = W7 + -1
	*(*int32)(unsafe.Add(a, uint32(rP))) = W8
	if W8 != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, rP)
	a = m.M
gn:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	W9 = *(*int32)(unsafe.Add(a, uint32(rQ)))
	if 1073741823 < W9 {
		goto gp
	}
	Xa = W9 + -1
	*(*int32)(unsafe.Add(a, uint32(rQ))) = Xa
	if Xa != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, rQ)
	a = m.M
gp:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	rR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Xb = *(*int32)(unsafe.Add(a, uint32(rR)))
	if 1073741823 < Xb {
		goto gq
	}
	Xc = Xb + -1
	*(*int32)(unsafe.Add(a, uint32(rR))) = Xc
	if Xc != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, rR)
	a = m.M
gq:
	Xd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Xd
	ep = m.G1
	aWO = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[466])))
	aWP = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[58])))
	aWQ = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[1])))
	aWR = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[467])))
	rS = Fn4113(m, ep+826536, aWO, aWP, aWQ, aWR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = rS
	if rS == 0 {
		h = Xd
		i = 1568
		goto b
	}
	aWS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, rS)
	a = m.M
	rT = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aWT = *(*int32)(unsafe.Add(a, uint32(rT)+4))
	aWU = m.G16
	aWV = m.G1
	Xe = *(*int32)(unsafe.Add(a, uint32(aWV)+uint32(_consts[468])))
	Xf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aWT != aWU {
		goto rl
	}
	aWW = m.Env.PyDict_SetItem(m, rT, Xe, Xf)
	a = m.M
	Xg = aWW
rm:
	gB = 1
	if 0 <= Xg {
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
	aWX = m.Env.PyObject_SetItem(m, rT, Xe, Xf)
	a = m.M
	Xg = aWX
	goto rm
rn:
	rV = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Xh = *(*int32)(unsafe.Add(a, uint32(rV)))
	if 1073741823 < Xh {
		goto gr
	}
	Xi = Xh + -1
	*(*int32)(unsafe.Add(a, uint32(rV))) = Xi
	if Xi != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, rV)
	a = m.M
gr:
	Xj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Xj
	aWY = m.G1
	aWZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aW0 = *(*int32)(unsafe.Add(a, uint32(aWY)+uint32(_consts[468])))
	Xk = m.Env.PyObject_GetItem(m, aWZ, aW0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Xk
	if Xk != 0 {
		goto ro
	}
	aW1 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aW2 = *(*int32)(unsafe.Add(a, uint32(aW1)+uint32(_consts[468])))
	Xl = Fn4103(m, aW2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Xl
	if Xl == 0 {
		h = Xj
		i = 1571
		goto b
	}
ro:
	aW3 = m.G1
	aW4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aW5 = *(*int32)(unsafe.Add(a, uint32(aW3)+uint32(_consts[298])))
	Xm = m.Env.PyObject_GetItem(m, aW4, aW5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Xm
	if Xm != 0 {
		goto rp
	}
	aW6 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aW7 = *(*int32)(unsafe.Add(a, uint32(aW6)+uint32(_consts[298])))
	Xn = Fn4103(m, aW7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Xn
	if Xn == 0 {
		goto gs
	}
rp:
	aW8 = m.G1
	aW9 = *(*int32)(unsafe.Add(a, uint32(aW8)+uint32(_consts[140])))
	rW = Fn4103(m, aW9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = rW
	if rW == 0 {
		goto gs
	}
	Xo = 0
	ca = Fn4116(m, rW, Xo, Xo)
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
	Xp = *(*int32)(unsafe.Add(a, uint32(rY)))
	if 1073741823 < Xp {
		goto gt
	}
	Xq = Xp + -1
	*(*int32)(unsafe.Add(a, uint32(rY))) = Xq
	if Xq != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, rY)
	a = m.M
gt:
	Xr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Xr
	aXa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aXb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aXc = m.Env.PyObject_SetItem(m, aXa, ca, aXb)
	a = m.M
	if !(Xr <= aXc) {
		Xs = 0
		c = ca
		d = 1571
		e = Xs
		f = Xs
		g = gB
		goto a
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Xt = *(*int32)(unsafe.Add(a, uint32(rZ)))
	if 1073741823 < Xt {
		goto gu
	}
	Xu = Xt + -1
	*(*int32)(unsafe.Add(a, uint32(rZ))) = Xu
	if Xu != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, rZ)
	a = m.M
gu:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Xv = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < Xv {
		goto gv
	}
	Xw = Xv + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = Xw
	if Xw != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
gv:
	r0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Xx = *(*int32)(unsafe.Add(a, uint32(r0)))
	if 1073741823 < Xx {
		goto gw
	}
	Xy = Xx + -1
	*(*int32)(unsafe.Add(a, uint32(r0))) = Xy
	if Xy != 0 {
		goto gw
	}
	m.Env.X_Py_Dealloc(m, r0)
	a = m.M
gw:
	Xz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Xz
	eq = m.G1
	aXd = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[469])))
	aXe = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[58])))
	aXf = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[1])))
	aXg = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[470])))
	r1 = Fn4113(m, eq+826552, aXd, aXe, aXf, aXg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r1
	if r1 == 0 {
		h = Xz
		i = 1573
		goto b
	}
	aXh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r1)
	a = m.M
	r2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aXi = *(*int32)(unsafe.Add(a, uint32(r2)+4))
	aXj = m.G16
	aXk = m.G1
	XA = *(*int32)(unsafe.Add(a, uint32(aXk)+uint32(_consts[471])))
	XB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aXi != aXj {
		goto rr
	}
	aXl = m.Env.PyDict_SetItem(m, r2, XA, XB)
	a = m.M
	XC = aXl
rs:
	r3 = 1
	if 0 <= XC {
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
	aXm = m.Env.PyObject_SetItem(m, r2, XA, XB)
	a = m.M
	XC = aXm
	goto rs
rt:
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	XD = *(*int32)(unsafe.Add(a, uint32(r5)))
	if 1073741823 < XD {
		goto gx
	}
	XE = XD + -1
	*(*int32)(unsafe.Add(a, uint32(r5))) = XE
	if XE != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, r5)
	a = m.M
gx:
	XF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = XF
	aXn = m.G1
	aXo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aXp = *(*int32)(unsafe.Add(a, uint32(aXn)+uint32(_consts[471])))
	XG = m.Env.PyObject_GetItem(m, aXo, aXp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = XG
	if XG != 0 {
		goto ru
	}
	aXq = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aXr = *(*int32)(unsafe.Add(a, uint32(aXq)+uint32(_consts[471])))
	XH = Fn4103(m, aXr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = XH
	if XH == 0 {
		h = XF
		i = 1575
		goto b
	}
ru:
	aXs = m.G1
	aXt = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aXu = *(*int32)(unsafe.Add(a, uint32(aXs)+uint32(_consts[298])))
	XI = m.Env.PyObject_GetItem(m, aXt, aXu)
	a = m.M
	if XI != 0 {
		bp = XI
		goto gy
	}
	aXv = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aXw = *(*int32)(unsafe.Add(a, uint32(aXv)+uint32(_consts[298])))
	XJ = Fn4103(m, aXw)
	a = m.M
	if XJ != 0 {
		bp = XJ
		goto gy
	}
	ank = 0
rv:
	anl = 0
	c = ank
	d = 1575
	e = anl
	f = anl
	g = r3
	goto a
gy:
	aXx = m.G1
	aXy = *(*int32)(unsafe.Add(a, uint32(aXx)+uint32(_consts[142])))
	r6 = Fn4103(m, aXy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r6
	if r6 == 0 {
		ank = bp
		goto rv
	}
	r7 = 0
	XK = Fn4116(m, r6, r7, r7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = XK
	if XK == r7 {
		goto gz
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	XL = *(*int32)(unsafe.Add(a, uint32(r8)))
	if 1073741823 < XL {
		goto gA
	}
	XM = XL + -1
	*(*int32)(unsafe.Add(a, uint32(r8))) = XM
	if XM != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, r8)
	a = m.M
gA:
	XN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = XN
	aXz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aXA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aXB = m.Env.PyObject_SetItem(m, bp, aXz, aXA)
	a = m.M
	if aXB < XN {
		goto gz
	}
	XO = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < XO {
		goto gB
	}
	XP = XO + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = XP
	if XP != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
gB:
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	XQ = *(*int32)(unsafe.Add(a, uint32(r9)))
	if 1073741823 < XQ {
		goto gC
	}
	XR = XQ + -1
	*(*int32)(unsafe.Add(a, uint32(r9))) = XR
	if XR != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, r9)
	a = m.M
gC:
	XS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = XS
	sa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	XT = *(*int32)(unsafe.Add(a, uint32(sa)))
	if 1073741823 < XT {
		goto gD
	}
	XU = XT + -1
	*(*int32)(unsafe.Add(a, uint32(sa))) = XU
	if XU != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, sa)
	a = m.M
gD:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	er = m.G1
	aXC = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[472])))
	aXD = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[58])))
	aXE = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[1])))
	aXF = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[473])))
	sb = Fn4113(m, er+826568, aXC, aXD, aXE, aXF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sb
	if sb != 0 {
		goto rw
	}
	h = XS
	i = 1577
	goto b
gz:
	anj = 0
	c = bp
	d = 1575
	e = anj
	f = anj
	g = r3
	goto a
rw:
	aXG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sb)
	a = m.M
	sc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aXH = *(*int32)(unsafe.Add(a, uint32(sc)+4))
	aXI = m.G16
	aXJ = m.G1
	XV = *(*int32)(unsafe.Add(a, uint32(aXJ)+uint32(_consts[474])))
	XW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aXH != aXI {
		goto rx
	}
	aXK = m.Env.PyDict_SetItem(m, sc, XV, XW)
	a = m.M
	XX = aXK
ry:
	es = 1
	if 0 <= XX {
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
	aXL = m.Env.PyObject_SetItem(m, sc, XV, XW)
	a = m.M
	XX = aXL
	goto ry
rz:
	se = *(*int32)(unsafe.Add(a, uint32(b)+72))
	XY = *(*int32)(unsafe.Add(a, uint32(se)))
	if 1073741823 < XY {
		goto gE
	}
	XZ = XY + -1
	*(*int32)(unsafe.Add(a, uint32(se))) = XZ
	if XZ != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, se)
	a = m.M
gE:
	X0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X0
	aXM = m.G1
	aXN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aXO = *(*int32)(unsafe.Add(a, uint32(aXM)+uint32(_consts[474])))
	X1 = m.Env.PyObject_GetItem(m, aXN, aXO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X1
	if X1 != 0 {
		goto rA
	}
	aXP = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aXQ = *(*int32)(unsafe.Add(a, uint32(aXP)+uint32(_consts[474])))
	X2 = Fn4103(m, aXQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X2
	if X2 == 0 {
		h = X0
		i = 1579
		goto b
	}
rA:
	aXR = m.G1
	aXS = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aXT = *(*int32)(unsafe.Add(a, uint32(aXR)+uint32(_consts[298])))
	X3 = m.Env.PyObject_GetItem(m, aXS, aXT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X3
	if X3 != 0 {
		goto rB
	}
	aXU = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aXV = *(*int32)(unsafe.Add(a, uint32(aXU)+uint32(_consts[298])))
	X4 = Fn4103(m, aXV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X4
	if X4 == 0 {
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
	aXW = m.G1
	aXX = *(*int32)(unsafe.Add(a, uint32(aXW)+uint32(_consts[162])))
	cb = Fn4103(m, aXX)
	a = m.M
	if cb == 0 {
		J = sg
		K = es
		goto j
	}
	X5 = 0
	X6 = Fn4116(m, cb, X5, X5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X6
	if X6 == 0 {
		r = cb
		s = sg
		t = es
		goto e
	}
	X7 = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < X7 {
		goto gF
	}
	X8 = X7 + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = X8
	if X8 != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
gF:
	gC = 0
	aXY = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aXZ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aX1 = m.Env.PyObject_SetItem(m, aXY, aXZ, aX0)
	a = m.M
	if aX1 < gC {
		c = gC
		d = sg
		e = gC
		f = gC
		g = es
		goto a
	}
	sh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	X9 = *(*int32)(unsafe.Add(a, uint32(sh)))
	if 1073741823 < X9 {
		goto gG
	}
	Ya = X9 + -1
	*(*int32)(unsafe.Add(a, uint32(sh))) = Ya
	if Ya != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, sh)
	a = m.M
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	si = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Yb = *(*int32)(unsafe.Add(a, uint32(si)))
	if 1073741823 < Yb {
		goto gH
	}
	Yc = Yb + -1
	*(*int32)(unsafe.Add(a, uint32(si))) = Yc
	if Yc != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, si)
	a = m.M
gH:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	sj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Yd = *(*int32)(unsafe.Add(a, uint32(sj)))
	if 1073741823 < Yd {
		goto gI
	}
	Ye = Yd + -1
	*(*int32)(unsafe.Add(a, uint32(sj))) = Ye
	if Ye != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, sj)
	a = m.M
gI:
	Yf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Yf
	et = m.G1
	aX2 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[475])))
	aX3 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[58])))
	aX4 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[1])))
	aX5 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[476])))
	sk = Fn4113(m, et+826584, aX2, aX3, aX4, aX5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sk
	if sk == 0 {
		h = Yf
		i = 1581
		goto b
	}
	aX6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sk)
	a = m.M
	sl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aX7 = *(*int32)(unsafe.Add(a, uint32(sl)+4))
	aX8 = m.G16
	aX9 = m.G1
	Yg = *(*int32)(unsafe.Add(a, uint32(aX9)+uint32(_consts[477])))
	Yh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aX7 != aX8 {
		goto rC
	}
	aYa = m.Env.PyDict_SetItem(m, sl, Yg, Yh)
	a = m.M
	Yi = aYa
rD:
	gD = 1
	if 0 <= Yi {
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
	aYb = m.Env.PyObject_SetItem(m, sl, Yg, Yh)
	a = m.M
	Yi = aYb
	goto rD
rE:
	sn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Yj = *(*int32)(unsafe.Add(a, uint32(sn)))
	if 1073741823 < Yj {
		goto gJ
	}
	Yk = Yj + -1
	*(*int32)(unsafe.Add(a, uint32(sn))) = Yk
	if Yk != 0 {
		goto gJ
	}
	m.Env.X_Py_Dealloc(m, sn)
	a = m.M
gJ:
	Yl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Yl
	aYc = m.G1
	aYd = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aYe = *(*int32)(unsafe.Add(a, uint32(aYc)+uint32(_consts[477])))
	Ym = m.Env.PyObject_GetItem(m, aYd, aYe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ym
	if Ym != 0 {
		goto rF
	}
	aYf = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aYg = *(*int32)(unsafe.Add(a, uint32(aYf)+uint32(_consts[477])))
	Yn = Fn4103(m, aYg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Yn
	if Yn == 0 {
		h = Yl
		i = 1583
		goto b
	}
rF:
	aYh = m.G1
	aYi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aYj = *(*int32)(unsafe.Add(a, uint32(aYh)+uint32(_consts[298])))
	Yo = m.Env.PyObject_GetItem(m, aYi, aYj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Yo
	if Yo != 0 {
		goto rG
	}
	aYk = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aYl = *(*int32)(unsafe.Add(a, uint32(aYk)+uint32(_consts[298])))
	Yp = Fn4103(m, aYl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Yp
	if Yp == 0 {
		goto gK
	}
rG:
	aYm = m.G1
	aYn = *(*int32)(unsafe.Add(a, uint32(aYm)+uint32(_consts[164])))
	so = Fn4103(m, aYn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = so
	if so == 0 {
		goto gK
	}
	Yq = 0
	cc = Fn4116(m, so, Yq, Yq)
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
	Yr = *(*int32)(unsafe.Add(a, uint32(sq)))
	if 1073741823 < Yr {
		goto gL
	}
	Ys = Yr + -1
	*(*int32)(unsafe.Add(a, uint32(sq))) = Ys
	if Ys != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, sq)
	a = m.M
gL:
	Yt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Yt
	aYo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aYp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aYq = m.Env.PyObject_SetItem(m, aYo, cc, aYp)
	a = m.M
	if !(Yt <= aYq) {
		Yu = 0
		c = cc
		d = 1583
		e = Yu
		f = Yu
		g = gD
		goto a
	}
	sr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Yv = *(*int32)(unsafe.Add(a, uint32(sr)))
	if 1073741823 < Yv {
		goto gM
	}
	Yw = Yv + -1
	*(*int32)(unsafe.Add(a, uint32(sr))) = Yw
	if Yw != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, sr)
	a = m.M
gM:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Yx = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < Yx {
		goto gN
	}
	Yy = Yx + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = Yy
	if Yy != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
gN:
	ss = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Yz = *(*int32)(unsafe.Add(a, uint32(ss)))
	if 1073741823 < Yz {
		goto gO
	}
	YA = Yz + -1
	*(*int32)(unsafe.Add(a, uint32(ss))) = YA
	if YA != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, ss)
	a = m.M
gO:
	YB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = YB
	eu = m.G1
	aYr = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[478])))
	aYs = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[58])))
	aYt = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[1])))
	aYu = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[479])))
	st = Fn4113(m, eu+826600, aYr, aYs, aYt, aYu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = st
	if st == 0 {
		h = YB
		i = 1585
		goto b
	}
	aYv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, st)
	a = m.M
	su = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aYw = *(*int32)(unsafe.Add(a, uint32(su)+4))
	aYx = m.G16
	aYy = m.G1
	YC = *(*int32)(unsafe.Add(a, uint32(aYy)+uint32(_consts[480])))
	YD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aYw != aYx {
		goto rI
	}
	aYz = m.Env.PyDict_SetItem(m, su, YC, YD)
	a = m.M
	YE = aYz
rJ:
	sv = 1
	if 0 <= YE {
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
	aYA = m.Env.PyObject_SetItem(m, su, YC, YD)
	a = m.M
	YE = aYA
	goto rJ
rK:
	sx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	YF = *(*int32)(unsafe.Add(a, uint32(sx)))
	if 1073741823 < YF {
		goto gP
	}
	YG = YF + -1
	*(*int32)(unsafe.Add(a, uint32(sx))) = YG
	if YG != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, sx)
	a = m.M
gP:
	YH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = YH
	aYB = m.G1
	aYC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aYD = *(*int32)(unsafe.Add(a, uint32(aYB)+uint32(_consts[480])))
	YI = m.Env.PyObject_GetItem(m, aYC, aYD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = YI
	if YI != 0 {
		goto rL
	}
	aYE = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aYF = *(*int32)(unsafe.Add(a, uint32(aYE)+uint32(_consts[480])))
	YJ = Fn4103(m, aYF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = YJ
	if YJ == 0 {
		h = YH
		i = 1587
		goto b
	}
rL:
	aYG = m.G1
	aYH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aYI = *(*int32)(unsafe.Add(a, uint32(aYG)+uint32(_consts[298])))
	YK = m.Env.PyObject_GetItem(m, aYH, aYI)
	a = m.M
	if YK != 0 {
		bq = YK
		goto gQ
	}
	aYJ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aYK = *(*int32)(unsafe.Add(a, uint32(aYJ)+uint32(_consts[298])))
	YL = Fn4103(m, aYK)
	a = m.M
	if YL != 0 {
		bq = YL
		goto gQ
	}
	anh = 0
rM:
	ani = 0
	c = anh
	d = 1587
	e = ani
	f = ani
	g = sv
	goto a
gQ:
	aYL = m.G1
	aYM = *(*int32)(unsafe.Add(a, uint32(aYL)+uint32(_consts[166])))
	sy = Fn4103(m, aYM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = sy
	if sy == 0 {
		anh = bq
		goto rM
	}
	sz = 0
	YM = Fn4116(m, sy, sz, sz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = YM
	if YM == sz {
		goto gR
	}
	sA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	YN = *(*int32)(unsafe.Add(a, uint32(sA)))
	if 1073741823 < YN {
		goto gS
	}
	YO = YN + -1
	*(*int32)(unsafe.Add(a, uint32(sA))) = YO
	if YO != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, sA)
	a = m.M
gS:
	YP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = YP
	aYN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aYO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aYP = m.Env.PyObject_SetItem(m, bq, aYN, aYO)
	a = m.M
	if aYP < YP {
		goto gR
	}
	YQ = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < YQ {
		goto gT
	}
	YR = YQ + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = YR
	if YR != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
gT:
	sB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	YS = *(*int32)(unsafe.Add(a, uint32(sB)))
	if 1073741823 < YS {
		goto gU
	}
	YT = YS + -1
	*(*int32)(unsafe.Add(a, uint32(sB))) = YT
	if YT != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, sB)
	a = m.M
gU:
	YU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = YU
	sC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	YV = *(*int32)(unsafe.Add(a, uint32(sC)))
	if 1073741823 < YV {
		goto gV
	}
	YW = YV + -1
	*(*int32)(unsafe.Add(a, uint32(sC))) = YW
	if YW != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, sC)
	a = m.M
gV:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ev = m.G1
	aYQ = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[481])))
	aYR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[58])))
	aYS = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[1])))
	aYT = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[482])))
	sD = Fn4113(m, ev+826616, aYQ, aYR, aYS, aYT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sD
	if sD != 0 {
		goto rN
	}
	h = YU
	i = 1589
	goto b
gR:
	ang = 0
	c = bq
	d = 1587
	e = ang
	f = ang
	g = sv
	goto a
rN:
	aYU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sD)
	a = m.M
	sE = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aYV = *(*int32)(unsafe.Add(a, uint32(sE)+4))
	aYW = m.G16
	aYX = m.G1
	YX = *(*int32)(unsafe.Add(a, uint32(aYX)+uint32(_consts[483])))
	YY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aYV != aYW {
		goto rO
	}
	aYY = m.Env.PyDict_SetItem(m, sE, YX, YY)
	a = m.M
	YZ = aYY
rP:
	ew = 1
	if 0 <= YZ {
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
	aYZ = m.Env.PyObject_SetItem(m, sE, YX, YY)
	a = m.M
	YZ = aYZ
	goto rP
rQ:
	sG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Y0 = *(*int32)(unsafe.Add(a, uint32(sG)))
	if 1073741823 < Y0 {
		goto gW
	}
	Y1 = Y0 + -1
	*(*int32)(unsafe.Add(a, uint32(sG))) = Y1
	if Y1 != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, sG)
	a = m.M
gW:
	Y2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y2
	aY0 = m.G1
	aY1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aY2 = *(*int32)(unsafe.Add(a, uint32(aY0)+uint32(_consts[483])))
	Y3 = m.Env.PyObject_GetItem(m, aY1, aY2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y3
	if Y3 != 0 {
		goto rR
	}
	aY3 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aY4 = *(*int32)(unsafe.Add(a, uint32(aY3)+uint32(_consts[483])))
	Y4 = Fn4103(m, aY4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y4
	if Y4 == 0 {
		h = Y2
		i = 1591
		goto b
	}
rR:
	aY5 = m.G1
	aY6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aY7 = *(*int32)(unsafe.Add(a, uint32(aY5)+uint32(_consts[298])))
	Y5 = m.Env.PyObject_GetItem(m, aY6, aY7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y5
	if Y5 != 0 {
		goto rS
	}
	aY8 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aY9 = *(*int32)(unsafe.Add(a, uint32(aY8)+uint32(_consts[298])))
	Y6 = Fn4103(m, aY9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y6
	if Y6 == 0 {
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
	aZa = m.G1
	aZb = *(*int32)(unsafe.Add(a, uint32(aZa)+uint32(_consts[128])))
	cd = Fn4103(m, aZb)
	a = m.M
	if cd == 0 {
		J = sI
		K = ew
		goto j
	}
	Y7 = 0
	Y8 = Fn4116(m, cd, Y7, Y7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y8
	if Y8 == 0 {
		r = cd
		s = sI
		t = ew
		goto e
	}
	Y9 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < Y9 {
		goto gX
	}
	Za = Y9 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Za
	if Za != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
gX:
	gE = 0
	aZc = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aZd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZe = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZf = m.Env.PyObject_SetItem(m, aZc, aZd, aZe)
	a = m.M
	if aZf < gE {
		c = gE
		d = sI
		e = gE
		f = gE
		g = ew
		goto a
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Zb = *(*int32)(unsafe.Add(a, uint32(sJ)))
	if 1073741823 < Zb {
		goto gY
	}
	Zc = Zb + -1
	*(*int32)(unsafe.Add(a, uint32(sJ))) = Zc
	if Zc != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, sJ)
	a = m.M
gY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	sK = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Zd = *(*int32)(unsafe.Add(a, uint32(sK)))
	if 1073741823 < Zd {
		goto gZ
	}
	Ze = Zd + -1
	*(*int32)(unsafe.Add(a, uint32(sK))) = Ze
	if Ze != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, sK)
	a = m.M
gZ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	sL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Zf = *(*int32)(unsafe.Add(a, uint32(sL)))
	if 1073741823 < Zf {
		goto g0
	}
	Zg = Zf + -1
	*(*int32)(unsafe.Add(a, uint32(sL))) = Zg
	if Zg != 0 {
		goto g0
	}
	m.Env.X_Py_Dealloc(m, sL)
	a = m.M
g0:
	Zh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Zh
	ex = m.G1
	aZg = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[484])))
	aZh = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[58])))
	aZi = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[1])))
	aZj = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[485])))
	sM = Fn4113(m, ex+826632, aZg, aZh, aZi, aZj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sM
	if sM == 0 {
		h = Zh
		i = 1593
		goto b
	}
	aZk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sM)
	a = m.M
	sN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZl = *(*int32)(unsafe.Add(a, uint32(sN)+4))
	aZm = m.G16
	aZn = m.G1
	Zi = *(*int32)(unsafe.Add(a, uint32(aZn)+uint32(_consts[486])))
	Zj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZl != aZm {
		goto rT
	}
	aZo = m.Env.PyDict_SetItem(m, sN, Zi, Zj)
	a = m.M
	Zk = aZo
rU:
	gF = 1
	if 0 <= Zk {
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
	aZp = m.Env.PyObject_SetItem(m, sN, Zi, Zj)
	a = m.M
	Zk = aZp
	goto rU
rV:
	sP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Zl = *(*int32)(unsafe.Add(a, uint32(sP)))
	if 1073741823 < Zl {
		goto g1
	}
	Zm = Zl + -1
	*(*int32)(unsafe.Add(a, uint32(sP))) = Zm
	if Zm != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, sP)
	a = m.M
g1:
	Zn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Zn
	aZq = m.G1
	aZr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZs = *(*int32)(unsafe.Add(a, uint32(aZq)+uint32(_consts[486])))
	Zo = m.Env.PyObject_GetItem(m, aZr, aZs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Zo
	if Zo != 0 {
		goto rW
	}
	aZt = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aZu = *(*int32)(unsafe.Add(a, uint32(aZt)+uint32(_consts[486])))
	Zp = Fn4103(m, aZu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Zp
	if Zp == 0 {
		h = Zn
		i = 1595
		goto b
	}
rW:
	aZv = m.G1
	aZw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZx = *(*int32)(unsafe.Add(a, uint32(aZv)+uint32(_consts[298])))
	Zq = m.Env.PyObject_GetItem(m, aZw, aZx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Zq
	if Zq != 0 {
		goto rX
	}
	aZy = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aZz = *(*int32)(unsafe.Add(a, uint32(aZy)+uint32(_consts[298])))
	Zr = Fn4103(m, aZz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Zr
	if Zr == 0 {
		goto g2
	}
rX:
	aZA = m.G1
	aZB = *(*int32)(unsafe.Add(a, uint32(aZA)+uint32(_consts[114])))
	sQ = Fn4103(m, aZB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = sQ
	if sQ == 0 {
		goto g2
	}
	Zs = 0
	ce = Fn4116(m, sQ, Zs, Zs)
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
	Zt = *(*int32)(unsafe.Add(a, uint32(sS)))
	if 1073741823 < Zt {
		goto g3
	}
	Zu = Zt + -1
	*(*int32)(unsafe.Add(a, uint32(sS))) = Zu
	if Zu != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, sS)
	a = m.M
g3:
	Zv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Zv
	aZC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aZD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZE = m.Env.PyObject_SetItem(m, aZC, ce, aZD)
	a = m.M
	if !(Zv <= aZE) {
		Zw = 0
		c = ce
		d = 1595
		e = Zw
		f = Zw
		g = gF
		goto a
	}
	sT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Zx = *(*int32)(unsafe.Add(a, uint32(sT)))
	if 1073741823 < Zx {
		goto g4
	}
	Zy = Zx + -1
	*(*int32)(unsafe.Add(a, uint32(sT))) = Zy
	if Zy != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, sT)
	a = m.M
g4:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	Zz = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < Zz {
		goto g5
	}
	ZA = Zz + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = ZA
	if ZA != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
g5:
	sU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ZB = *(*int32)(unsafe.Add(a, uint32(sU)))
	if 1073741823 < ZB {
		goto g6
	}
	ZC = ZB + -1
	*(*int32)(unsafe.Add(a, uint32(sU))) = ZC
	if ZC != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, sU)
	a = m.M
g6:
	ZD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ZD
	ey = m.G1
	aZF = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[487])))
	aZG = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[58])))
	aZH = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[1])))
	aZI = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[488])))
	sV = Fn4113(m, ey+826648, aZF, aZG, aZH, aZI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = sV
	if sV == 0 {
		h = ZD
		i = 1597
		goto b
	}
	aZJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sV)
	a = m.M
	sW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZK = *(*int32)(unsafe.Add(a, uint32(sW)+4))
	aZL = m.G16
	aZM = m.G1
	ZE = *(*int32)(unsafe.Add(a, uint32(aZM)+uint32(_consts[489])))
	ZF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZK != aZL {
		goto rZ
	}
	aZN = m.Env.PyDict_SetItem(m, sW, ZE, ZF)
	a = m.M
	ZG = aZN
r0:
	sX = 1
	if 0 <= ZG {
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
	aZO = m.Env.PyObject_SetItem(m, sW, ZE, ZF)
	a = m.M
	ZG = aZO
	goto r0
r1:
	sZ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ZH = *(*int32)(unsafe.Add(a, uint32(sZ)))
	if 1073741823 < ZH {
		goto g7
	}
	ZI = ZH + -1
	*(*int32)(unsafe.Add(a, uint32(sZ))) = ZI
	if ZI != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, sZ)
	a = m.M
g7:
	ZJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ZJ
	aZP = m.G1
	aZQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZR = *(*int32)(unsafe.Add(a, uint32(aZP)+uint32(_consts[489])))
	ZK = m.Env.PyObject_GetItem(m, aZQ, aZR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ZK
	if ZK != 0 {
		goto r2
	}
	aZS = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aZT = *(*int32)(unsafe.Add(a, uint32(aZS)+uint32(_consts[489])))
	ZL = Fn4103(m, aZT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ZL
	if ZL == 0 {
		h = ZJ
		i = 1599
		goto b
	}
r2:
	aZU = m.G1
	aZV = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZW = *(*int32)(unsafe.Add(a, uint32(aZU)+uint32(_consts[298])))
	ZM = m.Env.PyObject_GetItem(m, aZV, aZW)
	a = m.M
	if ZM != 0 {
		br = ZM
		goto g8
	}
	aZX = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	aZY = *(*int32)(unsafe.Add(a, uint32(aZX)+uint32(_consts[298])))
	ZN = Fn4103(m, aZY)
	a = m.M
	if ZN != 0 {
		br = ZN
		goto g8
	}
	ane = 0
r3:
	anf = 0
	c = ane
	d = 1599
	e = anf
	f = anf
	g = sX
	goto a
g8:
	aZZ = m.G1
	aZ0 = *(*int32)(unsafe.Add(a, uint32(aZZ)+uint32(_consts[187])))
	s0 = Fn4103(m, aZ0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s0
	if s0 == 0 {
		ane = br
		goto r3
	}
	s1 = 0
	ZO = Fn4116(m, s0, s1, s1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ZO
	if ZO == s1 {
		goto g9
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ZP = *(*int32)(unsafe.Add(a, uint32(s2)))
	if 1073741823 < ZP {
		goto ha
	}
	ZQ = ZP + -1
	*(*int32)(unsafe.Add(a, uint32(s2))) = ZQ
	if ZQ != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, s2)
	a = m.M
ha:
	ZR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ZR
	aZ1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aZ2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aZ3 = m.Env.PyObject_SetItem(m, br, aZ1, aZ2)
	a = m.M
	if aZ3 < ZR {
		goto g9
	}
	ZS = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ZS {
		goto hb
	}
	ZT = ZS + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = ZT
	if ZT != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
hb:
	s3 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ZU = *(*int32)(unsafe.Add(a, uint32(s3)))
	if 1073741823 < ZU {
		goto hc
	}
	ZV = ZU + -1
	*(*int32)(unsafe.Add(a, uint32(s3))) = ZV
	if ZV != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, s3)
	a = m.M
hc:
	ZW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ZW
	s4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ZX = *(*int32)(unsafe.Add(a, uint32(s4)))
	if 1073741823 < ZX {
		goto hd
	}
	ZY = ZX + -1
	*(*int32)(unsafe.Add(a, uint32(s4))) = ZY
	if ZY != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, s4)
	a = m.M
hd:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ez = m.G1
	aZ4 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[490])))
	aZ5 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[58])))
	aZ6 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[1])))
	aZ7 = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[491])))
	s5 = Fn4113(m, ez+826664, aZ4, aZ5, aZ6, aZ7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s5
	if s5 != 0 {
		goto r4
	}
	h = ZW
	i = 1601
	goto b
g9:
	and = 0
	c = br
	d = 1599
	e = and
	f = and
	g = sX
	goto a
r4:
	aZ8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s5)
	a = m.M
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aZ9 = *(*int32)(unsafe.Add(a, uint32(s6)+4))
	a0a = m.G16
	a0b = m.G1
	ZZ = *(*int32)(unsafe.Add(a, uint32(a0b)+uint32(_consts[492])))
	Z0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aZ9 != a0a {
		goto r5
	}
	a0c = m.Env.PyDict_SetItem(m, s6, ZZ, Z0)
	a = m.M
	Z1 = a0c
r6:
	eA = 1
	if 0 <= Z1 {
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
	a0d = m.Env.PyObject_SetItem(m, s6, ZZ, Z0)
	a = m.M
	Z1 = a0d
	goto r6
r7:
	s8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z2 = *(*int32)(unsafe.Add(a, uint32(s8)))
	if 1073741823 < Z2 {
		goto he
	}
	Z3 = Z2 + -1
	*(*int32)(unsafe.Add(a, uint32(s8))) = Z3
	if Z3 != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, s8)
	a = m.M
he:
	Z4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z4
	a0e = m.G1
	a0f = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0g = *(*int32)(unsafe.Add(a, uint32(a0e)+uint32(_consts[492])))
	Z5 = m.Env.PyObject_GetItem(m, a0f, a0g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z5
	if Z5 != 0 {
		goto r8
	}
	a0h = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a0i = *(*int32)(unsafe.Add(a, uint32(a0h)+uint32(_consts[492])))
	Z6 = Fn4103(m, a0i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z6
	if Z6 == 0 {
		h = Z4
		i = 1604
		goto b
	}
r8:
	a0j = m.G1
	a0k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0l = *(*int32)(unsafe.Add(a, uint32(a0j)+uint32(_consts[298])))
	Z7 = m.Env.PyObject_GetItem(m, a0k, a0l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z7
	if Z7 != 0 {
		goto r9
	}
	a0m = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a0n = *(*int32)(unsafe.Add(a, uint32(a0m)+uint32(_consts[298])))
	Z8 = Fn4103(m, a0n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z8
	if Z8 == 0 {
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
	a0o = m.G1
	a0p = *(*int32)(unsafe.Add(a, uint32(a0o)+uint32(_consts[191])))
	cf = Fn4103(m, a0p)
	a = m.M
	if cf == 0 {
		J = ta
		K = eA
		goto j
	}
	Z9 = 0
	aaa = Fn4116(m, cf, Z9, Z9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aaa
	if aaa == 0 {
		r = cf
		s = ta
		t = eA
		goto e
	}
	aab = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aab {
		goto hf
	}
	aac = aab + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = aac
	if aac != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
hf:
	gG = 0
	a0q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a0r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0t = m.Env.PyObject_SetItem(m, a0q, a0r, a0s)
	a = m.M
	if a0t < gG {
		c = gG
		d = ta
		e = gG
		f = gG
		g = eA
		goto a
	}
	tb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aad = *(*int32)(unsafe.Add(a, uint32(tb)))
	if 1073741823 < aad {
		goto hg
	}
	aae = aad + -1
	*(*int32)(unsafe.Add(a, uint32(tb))) = aae
	if aae != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, tb)
	a = m.M
hg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	tc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaf = *(*int32)(unsafe.Add(a, uint32(tc)))
	if 1073741823 < aaf {
		goto hh
	}
	aag = aaf + -1
	*(*int32)(unsafe.Add(a, uint32(tc))) = aag
	if aag != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, tc)
	a = m.M
hh:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	td = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aah = *(*int32)(unsafe.Add(a, uint32(td)))
	if 1073741823 < aah {
		goto hi
	}
	aai = aah + -1
	*(*int32)(unsafe.Add(a, uint32(td))) = aai
	if aai != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, td)
	a = m.M
hi:
	aaj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aaj
	eB = m.G1
	a0u = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[493])))
	a0v = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[58])))
	a0w = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[1])))
	a0x = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[494])))
	te = Fn4113(m, eB+826680, a0u, a0v, a0w, a0x)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = te
	if te == 0 {
		h = aaj
		i = 1606
		goto b
	}
	a0y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, te)
	a = m.M
	tf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0z = *(*int32)(unsafe.Add(a, uint32(tf)+4))
	a0A = m.G16
	a0B = m.G1
	aak = *(*int32)(unsafe.Add(a, uint32(a0B)+uint32(_consts[495])))
	aal = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0z != a0A {
		goto sa
	}
	a0C = m.Env.PyDict_SetItem(m, tf, aak, aal)
	a = m.M
	aam = a0C
sb:
	gH = 1
	if 0 <= aam {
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
	a0D = m.Env.PyObject_SetItem(m, tf, aak, aal)
	a = m.M
	aam = a0D
	goto sb
sc:
	th = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aan = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < aan {
		goto hj
	}
	aao = aan + -1
	*(*int32)(unsafe.Add(a, uint32(th))) = aao
	if aao != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, th)
	a = m.M
hj:
	aap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aap
	a0E = m.G1
	a0F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0G = *(*int32)(unsafe.Add(a, uint32(a0E)+uint32(_consts[495])))
	aaq = m.Env.PyObject_GetItem(m, a0F, a0G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aaq
	if aaq != 0 {
		goto sd
	}
	a0H = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a0I = *(*int32)(unsafe.Add(a, uint32(a0H)+uint32(_consts[495])))
	aar = Fn4103(m, a0I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aar
	if aar == 0 {
		h = aap
		i = 1609
		goto b
	}
sd:
	a0J = m.G1
	a0K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0L = *(*int32)(unsafe.Add(a, uint32(a0J)+uint32(_consts[298])))
	aas = m.Env.PyObject_GetItem(m, a0K, a0L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aas
	if aas != 0 {
		goto se
	}
	a0M = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a0N = *(*int32)(unsafe.Add(a, uint32(a0M)+uint32(_consts[298])))
	aat = Fn4103(m, a0N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aat
	if aat == 0 {
		goto hk
	}
se:
	a0O = m.G1
	a0P = *(*int32)(unsafe.Add(a, uint32(a0O)+uint32(_consts[126])))
	ti = Fn4103(m, a0P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ti
	if ti == 0 {
		goto hk
	}
	aau = 0
	cg = Fn4116(m, ti, aau, aau)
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
	aav = *(*int32)(unsafe.Add(a, uint32(tk)))
	if 1073741823 < aav {
		goto hl
	}
	aaw = aav + -1
	*(*int32)(unsafe.Add(a, uint32(tk))) = aaw
	if aaw != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, tk)
	a = m.M
hl:
	aax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aax
	a0Q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a0R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a0S = m.Env.PyObject_SetItem(m, a0Q, cg, a0R)
	a = m.M
	if !(aax <= a0S) {
		aay = 0
		c = cg
		d = 1609
		e = aay
		f = aay
		g = gH
		goto a
	}
	tl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaz = *(*int32)(unsafe.Add(a, uint32(tl)))
	if 1073741823 < aaz {
		goto hm
	}
	aaA = aaz + -1
	*(*int32)(unsafe.Add(a, uint32(tl))) = aaA
	if aaA != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, tl)
	a = m.M
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aaB = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aaB {
		goto hn
	}
	aaC = aaB + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = aaC
	if aaC != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
hn:
	tm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aaD = *(*int32)(unsafe.Add(a, uint32(tm)))
	if 1073741823 < aaD {
		goto ho
	}
	aaE = aaD + -1
	*(*int32)(unsafe.Add(a, uint32(tm))) = aaE
	if aaE != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, tm)
	a = m.M
ho:
	aaF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aaF
	eC = m.G1
	a0T = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[496])))
	a0U = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[58])))
	a0V = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[1])))
	a0W = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[497])))
	tn = Fn4113(m, eC+826696, a0T, a0U, a0V, a0W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tn
	if tn == 0 {
		h = aaF
		i = 1611
		goto b
	}
	a0X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, tn)
	a = m.M
	to = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a0Y = *(*int32)(unsafe.Add(a, uint32(to)+4))
	a0Z = m.G16
	a00 = m.G1
	aaG = *(*int32)(unsafe.Add(a, uint32(a00)+uint32(_consts[498])))
	aaH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a0Y != a0Z {
		goto sg
	}
	a01 = m.Env.PyDict_SetItem(m, to, aaG, aaH)
	a = m.M
	aaI = a01
sh:
	tp = 1
	if 0 <= aaI {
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
	a02 = m.Env.PyObject_SetItem(m, to, aaG, aaH)
	a = m.M
	aaI = a02
	goto sh
si:
	tr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aaJ = *(*int32)(unsafe.Add(a, uint32(tr)))
	if 1073741823 < aaJ {
		goto hp
	}
	aaK = aaJ + -1
	*(*int32)(unsafe.Add(a, uint32(tr))) = aaK
	if aaK != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, tr)
	a = m.M
hp:
	aaL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aaL
	a03 = m.G1
	a04 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a05 = *(*int32)(unsafe.Add(a, uint32(a03)+uint32(_consts[498])))
	aaM = m.Env.PyObject_GetItem(m, a04, a05)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aaM
	if aaM != 0 {
		goto sj
	}
	a06 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a07 = *(*int32)(unsafe.Add(a, uint32(a06)+uint32(_consts[498])))
	aaN = Fn4103(m, a07)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aaN
	if aaN == 0 {
		h = aaL
		i = 1616
		goto b
	}
sj:
	a08 = m.G1
	a09 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1a = *(*int32)(unsafe.Add(a, uint32(a08)+uint32(_consts[298])))
	aaO = m.Env.PyObject_GetItem(m, a09, a1a)
	a = m.M
	if aaO != 0 {
		bs = aaO
		goto hq
	}
	a1b = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a1c = *(*int32)(unsafe.Add(a, uint32(a1b)+uint32(_consts[298])))
	aaP = Fn4103(m, a1c)
	a = m.M
	if aaP != 0 {
		bs = aaP
		goto hq
	}
	anb = 0
sk:
	anc = 0
	c = anb
	d = 1616
	e = anc
	f = anc
	g = tp
	goto a
hq:
	a1d = m.G1
	a1e = *(*int32)(unsafe.Add(a, uint32(a1d)+uint32(_consts[112])))
	ts = Fn4103(m, a1e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ts
	if ts == 0 {
		anb = bs
		goto sk
	}
	tt = 0
	aaQ = Fn4116(m, ts, tt, tt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aaQ
	if aaQ == tt {
		goto hr
	}
	tu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aaR = *(*int32)(unsafe.Add(a, uint32(tu)))
	if 1073741823 < aaR {
		goto hs
	}
	aaS = aaR + -1
	*(*int32)(unsafe.Add(a, uint32(tu))) = aaS
	if aaS != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, tu)
	a = m.M
hs:
	aaT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aaT
	a1f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a1g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1h = m.Env.PyObject_SetItem(m, bs, a1f, a1g)
	a = m.M
	if a1h < aaT {
		goto hr
	}
	aaU = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < aaU {
		goto ht
	}
	aaV = aaU + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = aaV
	if aaV != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
ht:
	tv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aaW = *(*int32)(unsafe.Add(a, uint32(tv)))
	if 1073741823 < aaW {
		goto hu
	}
	aaX = aaW + -1
	*(*int32)(unsafe.Add(a, uint32(tv))) = aaX
	if aaX != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, tv)
	a = m.M
hu:
	aaY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aaY
	tw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aaZ = *(*int32)(unsafe.Add(a, uint32(tw)))
	if 1073741823 < aaZ {
		goto hv
	}
	aa0 = aaZ + -1
	*(*int32)(unsafe.Add(a, uint32(tw))) = aa0
	if aa0 != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, tw)
	a = m.M
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eD = m.G1
	a1i = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[499])))
	a1j = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[58])))
	a1k = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[1])))
	a1l = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[500])))
	tx = Fn4113(m, eD+826712, a1i, a1j, a1k, a1l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tx
	if tx != 0 {
		goto sl
	}
	h = aaY
	i = 1623
	goto b
hr:
	ana = 0
	c = bs
	d = 1616
	e = ana
	f = ana
	g = tp
	goto a
sl:
	a1m = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, tx)
	a = m.M
	ty = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1n = *(*int32)(unsafe.Add(a, uint32(ty)+4))
	a1o = m.G16
	a1p = m.G1
	aa1 = *(*int32)(unsafe.Add(a, uint32(a1p)+uint32(_consts[501])))
	aa2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a1n != a1o {
		goto sm
	}
	a1q = m.Env.PyDict_SetItem(m, ty, aa1, aa2)
	a = m.M
	aa3 = a1q
sn:
	if 0 <= aa3 {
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
	a1r = m.Env.PyObject_SetItem(m, ty, aa1, aa2)
	a = m.M
	aa3 = a1r
	goto sn
so:
	tA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa4 = *(*int32)(unsafe.Add(a, uint32(tA)))
	if 1073741823 < aa4 {
		goto hw
	}
	aa5 = aa4 + -1
	*(*int32)(unsafe.Add(a, uint32(tA))) = aa5
	if aa5 != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, tA)
	a = m.M
hw:
	aa6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa6
	eE = m.G1
	a1s = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[502])))
	a1t = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[58])))
	a1u = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[1])))
	a1v = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[503])))
	tB = Fn4113(m, eE+826728, a1s, a1t, a1u, a1v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tB
	if tB == 0 {
		h = aa6
		i = 1635
		goto b
	}
	a1w = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, tB)
	a = m.M
	tC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1x = *(*int32)(unsafe.Add(a, uint32(tC)+4))
	a1y = m.G16
	a1z = m.G1
	aa7 = *(*int32)(unsafe.Add(a, uint32(a1z)+uint32(_consts[504])))
	aa8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a1x != a1y {
		goto sp
	}
	a1A = m.Env.PyDict_SetItem(m, tC, aa7, aa8)
	a = m.M
	aa9 = a1A
sq:
	eF = 1
	if 0 <= aa9 {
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
	a1B = m.Env.PyObject_SetItem(m, tC, aa7, aa8)
	a = m.M
	aa9 = a1B
	goto sq
sr:
	tE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aba = *(*int32)(unsafe.Add(a, uint32(tE)))
	if 1073741823 < aba {
		goto hx
	}
	abb = aba + -1
	*(*int32)(unsafe.Add(a, uint32(tE))) = abb
	if abb != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, tE)
	a = m.M
hx:
	abc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abc
	a1C = m.G1
	a1D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1E = *(*int32)(unsafe.Add(a, uint32(a1C)+uint32(_consts[504])))
	abd = m.Env.PyObject_GetItem(m, a1D, a1E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abd
	if abd != 0 {
		goto ss
	}
	a1F = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a1G = *(*int32)(unsafe.Add(a, uint32(a1F)+uint32(_consts[504])))
	abe = Fn4103(m, a1G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abe
	if abe == 0 {
		h = abc
		i = 1640
		goto b
	}
ss:
	a1H = m.G1
	a1I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1J = *(*int32)(unsafe.Add(a, uint32(a1H)+uint32(_consts[298])))
	abf = m.Env.PyObject_GetItem(m, a1I, a1J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = abf
	if abf != 0 {
		goto st
	}
	a1K = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a1L = *(*int32)(unsafe.Add(a, uint32(a1K)+uint32(_consts[298])))
	abg = Fn4103(m, a1L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = abg
	if abg == 0 {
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
	a1M = m.G1
	a1N = *(*int32)(unsafe.Add(a, uint32(a1M)+uint32(_consts[122])))
	ch = Fn4103(m, a1N)
	a = m.M
	if ch == 0 {
		J = tG
		K = eF
		goto j
	}
	abh = 0
	abi = Fn4116(m, ch, abh, abh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = abi
	if abi == 0 {
		r = ch
		s = tG
		t = eF
		goto e
	}
	abj = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < abj {
		goto hy
	}
	abk = abj + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = abk
	if abk != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
hy:
	gI = 0
	a1O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a1P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a1Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a1R = m.Env.PyObject_SetItem(m, a1O, a1P, a1Q)
	a = m.M
	if a1R < gI {
		c = gI
		d = tG
		e = gI
		f = gI
		g = eF
		goto a
	}
	tH = *(*int32)(unsafe.Add(a, uint32(b)+68))
	abl = *(*int32)(unsafe.Add(a, uint32(tH)))
	if 1073741823 < abl {
		goto hz
	}
	abm = abl + -1
	*(*int32)(unsafe.Add(a, uint32(tH))) = abm
	if abm != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, tH)
	a = m.M
hz:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	tI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abn = *(*int32)(unsafe.Add(a, uint32(tI)))
	if 1073741823 < abn {
		goto hA
	}
	abo = abn + -1
	*(*int32)(unsafe.Add(a, uint32(tI))) = abo
	if abo != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, tI)
	a = m.M
hA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	tJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abp = *(*int32)(unsafe.Add(a, uint32(tJ)))
	if 1073741823 < abp {
		goto hB
	}
	abq = abp + -1
	*(*int32)(unsafe.Add(a, uint32(tJ))) = abq
	if abq != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, tJ)
	a = m.M
hB:
	abr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abr
	eG = m.G1
	a1S = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[505])))
	a1T = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[58])))
	a1U = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[1])))
	a1V = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[506])))
	tK = Fn4113(m, eG+826744, a1S, a1T, a1U, a1V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tK
	if tK == 0 {
		h = abr
		i = 1642
		goto b
	}
	a1W = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, tK)
	a = m.M
	tL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a1X = *(*int32)(unsafe.Add(a, uint32(tL)+4))
	a1Y = m.G16
	a1Z = m.G1
	abs = *(*int32)(unsafe.Add(a, uint32(a1Z)+uint32(_consts[507])))
	abt = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a1X != a1Y {
		goto su
	}
	a10 = m.Env.PyDict_SetItem(m, tL, abs, abt)
	a = m.M
	abu = a10
sv:
	gJ = 1
	if 0 <= abu {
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
	a11 = m.Env.PyObject_SetItem(m, tL, abs, abt)
	a = m.M
	abu = a11
	goto sv
sw:
	tN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abv = *(*int32)(unsafe.Add(a, uint32(tN)))
	if 1073741823 < abv {
		goto hC
	}
	abw = abv + -1
	*(*int32)(unsafe.Add(a, uint32(tN))) = abw
	if abw != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, tN)
	a = m.M
hC:
	abx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abx
	a12 = m.G1
	a13 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a14 = *(*int32)(unsafe.Add(a, uint32(a12)+uint32(_consts[507])))
	aby = m.Env.PyObject_GetItem(m, a13, a14)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aby
	if aby != 0 {
		goto sx
	}
	a15 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a16 = *(*int32)(unsafe.Add(a, uint32(a15)+uint32(_consts[507])))
	abz = Fn4103(m, a16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abz
	if abz == 0 {
		h = abx
		i = 1647
		goto b
	}
sx:
	a17 = m.G1
	a18 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a19 = *(*int32)(unsafe.Add(a, uint32(a17)+uint32(_consts[298])))
	abA = m.Env.PyObject_GetItem(m, a18, a19)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = abA
	if abA != 0 {
		goto sy
	}
	a2a = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a2b = *(*int32)(unsafe.Add(a, uint32(a2a)+uint32(_consts[298])))
	abB = Fn4103(m, a2b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = abB
	if abB == 0 {
		goto hD
	}
sy:
	a2c = m.G1
	a2d = *(*int32)(unsafe.Add(a, uint32(a2c)+uint32(_consts[130])))
	tO = Fn4103(m, a2d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = tO
	if tO == 0 {
		goto hD
	}
	abC = 0
	ci = Fn4116(m, tO, abC, abC)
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
	abD = *(*int32)(unsafe.Add(a, uint32(tQ)))
	if 1073741823 < abD {
		goto hE
	}
	abE = abD + -1
	*(*int32)(unsafe.Add(a, uint32(tQ))) = abE
	if abE != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, tQ)
	a = m.M
hE:
	abF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = abF
	a2e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a2f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a2g = m.Env.PyObject_SetItem(m, a2e, ci, a2f)
	a = m.M
	if !(abF <= a2g) {
		abG = 0
		c = ci
		d = 1647
		e = abG
		f = abG
		g = gJ
		goto a
	}
	tR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abH = *(*int32)(unsafe.Add(a, uint32(tR)))
	if 1073741823 < abH {
		goto hF
	}
	abI = abH + -1
	*(*int32)(unsafe.Add(a, uint32(tR))) = abI
	if abI != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, tR)
	a = m.M
hF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	abJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < abJ {
		goto hG
	}
	abK = abJ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = abK
	if abK != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
hG:
	tS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abL = *(*int32)(unsafe.Add(a, uint32(tS)))
	if 1073741823 < abL {
		goto hH
	}
	abM = abL + -1
	*(*int32)(unsafe.Add(a, uint32(tS))) = abM
	if abM != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, tS)
	a = m.M
hH:
	abN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abN
	eH = m.G1
	a2h = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[508])))
	a2i = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[58])))
	a2j = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[1])))
	a2k = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[509])))
	tT = Fn4113(m, eH+826760, a2h, a2i, a2j, a2k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = tT
	if tT == 0 {
		h = abN
		i = 1649
		goto b
	}
	a2l = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, tT)
	a = m.M
	tU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2m = *(*int32)(unsafe.Add(a, uint32(tU)+4))
	a2n = m.G16
	a2o = m.G1
	abO = *(*int32)(unsafe.Add(a, uint32(a2o)+uint32(_consts[510])))
	abP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a2m != a2n {
		goto sA
	}
	a2p = m.Env.PyDict_SetItem(m, tU, abO, abP)
	a = m.M
	abQ = a2p
sB:
	tV = 1
	if 0 <= abQ {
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
	a2q = m.Env.PyObject_SetItem(m, tU, abO, abP)
	a = m.M
	abQ = a2q
	goto sB
sC:
	tX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	abR = *(*int32)(unsafe.Add(a, uint32(tX)))
	if 1073741823 < abR {
		goto hI
	}
	abS = abR + -1
	*(*int32)(unsafe.Add(a, uint32(tX))) = abS
	if abS != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, tX)
	a = m.M
hI:
	abT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abT
	a2r = m.G1
	a2s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2t = *(*int32)(unsafe.Add(a, uint32(a2r)+uint32(_consts[510])))
	abU = m.Env.PyObject_GetItem(m, a2s, a2t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abU
	if abU != 0 {
		goto sD
	}
	a2u = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a2v = *(*int32)(unsafe.Add(a, uint32(a2u)+uint32(_consts[510])))
	abV = Fn4103(m, a2v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = abV
	if abV == 0 {
		h = abT
		i = 1654
		goto b
	}
sD:
	a2w = m.G1
	a2x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2y = *(*int32)(unsafe.Add(a, uint32(a2w)+uint32(_consts[298])))
	abW = m.Env.PyObject_GetItem(m, a2x, a2y)
	a = m.M
	if abW != 0 {
		bt = abW
		goto hJ
	}
	a2z = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a2A = *(*int32)(unsafe.Add(a, uint32(a2z)+uint32(_consts[298])))
	abX = Fn4103(m, a2A)
	a = m.M
	if abX != 0 {
		bt = abX
		goto hJ
	}
	am8 = 0
sE:
	am9 = 0
	c = am8
	d = 1654
	e = am9
	f = am9
	g = tV
	goto a
hJ:
	a2B = m.G1
	a2C = *(*int32)(unsafe.Add(a, uint32(a2B)+uint32(_consts[154])))
	tY = Fn4103(m, a2C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = tY
	if tY == 0 {
		am8 = bt
		goto sE
	}
	tZ = 0
	abY = Fn4116(m, tY, tZ, tZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = abY
	if abY == tZ {
		goto hK
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	abZ = *(*int32)(unsafe.Add(a, uint32(t0)))
	if 1073741823 < abZ {
		goto hL
	}
	ab0 = abZ + -1
	*(*int32)(unsafe.Add(a, uint32(t0))) = ab0
	if ab0 != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, t0)
	a = m.M
hL:
	ab1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab1
	a2D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a2E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a2F = m.Env.PyObject_SetItem(m, bt, a2D, a2E)
	a = m.M
	if a2F < ab1 {
		goto hK
	}
	ab2 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ab2 {
		goto hM
	}
	ab3 = ab2 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = ab3
	if ab3 != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
hM:
	t1 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ab4 = *(*int32)(unsafe.Add(a, uint32(t1)))
	if 1073741823 < ab4 {
		goto hN
	}
	ab5 = ab4 + -1
	*(*int32)(unsafe.Add(a, uint32(t1))) = ab5
	if ab5 != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, t1)
	a = m.M
hN:
	ab6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab6
	t2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ab7 = *(*int32)(unsafe.Add(a, uint32(t2)))
	if 1073741823 < ab7 {
		goto hO
	}
	ab8 = ab7 + -1
	*(*int32)(unsafe.Add(a, uint32(t2))) = ab8
	if ab8 != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, t2)
	a = m.M
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eI = m.G1
	a2G = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[511])))
	a2H = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[58])))
	a2I = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[1])))
	a2J = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[512])))
	t3 = Fn4113(m, eI+826776, a2G, a2H, a2I, a2J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t3
	if t3 != 0 {
		goto sF
	}
	h = ab6
	i = 1656
	goto b
hK:
	am7 = 0
	c = bt
	d = 1654
	e = am7
	f = am7
	g = tV
	goto a
sF:
	a2K = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t3)
	a = m.M
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2L = *(*int32)(unsafe.Add(a, uint32(t4)+4))
	a2M = m.G16
	a2N = m.G1
	ab9 = *(*int32)(unsafe.Add(a, uint32(a2N)+uint32(_consts[513])))
	aca = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a2L != a2M {
		goto sG
	}
	a2O = m.Env.PyDict_SetItem(m, t4, ab9, aca)
	a = m.M
	acb = a2O
sH:
	eJ = 1
	if 0 <= acb {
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
	a2P = m.Env.PyObject_SetItem(m, t4, ab9, aca)
	a = m.M
	acb = a2P
	goto sH
sI:
	t6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	acc = *(*int32)(unsafe.Add(a, uint32(t6)))
	if 1073741823 < acc {
		goto hP
	}
	acd = acc + -1
	*(*int32)(unsafe.Add(a, uint32(t6))) = acd
	if acd != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, t6)
	a = m.M
hP:
	ace = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ace
	a2Q = m.G1
	a2R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2S = *(*int32)(unsafe.Add(a, uint32(a2Q)+uint32(_consts[513])))
	acf = m.Env.PyObject_GetItem(m, a2R, a2S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acf
	if acf != 0 {
		goto sJ
	}
	a2T = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a2U = *(*int32)(unsafe.Add(a, uint32(a2T)+uint32(_consts[513])))
	acg = Fn4103(m, a2U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acg
	if acg == 0 {
		h = ace
		i = 1662
		goto b
	}
sJ:
	a2V = m.G1
	a2W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a2X = *(*int32)(unsafe.Add(a, uint32(a2V)+uint32(_consts[298])))
	ach = m.Env.PyObject_GetItem(m, a2W, a2X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ach
	if ach != 0 {
		goto sK
	}
	a2Y = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a2Z = *(*int32)(unsafe.Add(a, uint32(a2Y)+uint32(_consts[298])))
	aci = Fn4103(m, a2Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aci
	if aci == 0 {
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
	a20 = m.G1
	a21 = *(*int32)(unsafe.Add(a, uint32(a20)+uint32(_consts[193])))
	cj = Fn4103(m, a21)
	a = m.M
	if cj == 0 {
		J = t8
		K = eJ
		goto j
	}
	acj = 0
	ack = Fn4116(m, cj, acj, acj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ack
	if ack == 0 {
		r = cj
		s = t8
		t = eJ
		goto e
	}
	acl = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < acl {
		goto hQ
	}
	acm = acl + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = acm
	if acm != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
hQ:
	gK = 0
	a22 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a23 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a24 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a25 = m.Env.PyObject_SetItem(m, a22, a23, a24)
	a = m.M
	if a25 < gK {
		c = gK
		d = t8
		e = gK
		f = gK
		g = eJ
		goto a
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	acn = *(*int32)(unsafe.Add(a, uint32(t9)))
	if 1073741823 < acn {
		goto hR
	}
	aco = acn + -1
	*(*int32)(unsafe.Add(a, uint32(t9))) = aco
	if aco != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, t9)
	a = m.M
hR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	ua = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acp = *(*int32)(unsafe.Add(a, uint32(ua)))
	if 1073741823 < acp {
		goto hS
	}
	acq = acp + -1
	*(*int32)(unsafe.Add(a, uint32(ua))) = acq
	if acq != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, ua)
	a = m.M
hS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ub = *(*int32)(unsafe.Add(a, uint32(b)+72))
	acr = *(*int32)(unsafe.Add(a, uint32(ub)))
	if 1073741823 < acr {
		goto hT
	}
	acs = acr + -1
	*(*int32)(unsafe.Add(a, uint32(ub))) = acs
	if acs != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, ub)
	a = m.M
hT:
	act = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = act
	eK = m.G1
	a26 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[514])))
	a27 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[58])))
	a28 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[1])))
	a29 = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[515])))
	uc = Fn4113(m, eK+826792, a26, a27, a28, a29)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uc
	if uc == 0 {
		h = act
		i = 1664
		goto b
	}
	a3a = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uc)
	a = m.M
	ud = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a3b = *(*int32)(unsafe.Add(a, uint32(ud)+4))
	a3c = m.G16
	a3d = m.G1
	acu = *(*int32)(unsafe.Add(a, uint32(a3d)+uint32(_consts[516])))
	acv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3b != a3c {
		goto sL
	}
	a3e = m.Env.PyDict_SetItem(m, ud, acu, acv)
	a = m.M
	acw = a3e
sM:
	gL = 1
	if 0 <= acw {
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
	a3f = m.Env.PyObject_SetItem(m, ud, acu, acv)
	a = m.M
	acw = a3f
	goto sM
sN:
	uf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	acx = *(*int32)(unsafe.Add(a, uint32(uf)))
	if 1073741823 < acx {
		goto hU
	}
	acy = acx + -1
	*(*int32)(unsafe.Add(a, uint32(uf))) = acy
	if acy != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, uf)
	a = m.M
hU:
	acz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acz
	a3g = m.G1
	a3h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a3i = *(*int32)(unsafe.Add(a, uint32(a3g)+uint32(_consts[516])))
	acA = m.Env.PyObject_GetItem(m, a3h, a3i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acA
	if acA != 0 {
		goto sO
	}
	a3j = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a3k = *(*int32)(unsafe.Add(a, uint32(a3j)+uint32(_consts[516])))
	acB = Fn4103(m, a3k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acB
	if acB == 0 {
		h = acz
		i = 1669
		goto b
	}
sO:
	a3l = m.G1
	a3m = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a3n = *(*int32)(unsafe.Add(a, uint32(a3l)+uint32(_consts[298])))
	acC = m.Env.PyObject_GetItem(m, a3m, a3n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = acC
	if acC != 0 {
		goto sP
	}
	a3o = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a3p = *(*int32)(unsafe.Add(a, uint32(a3o)+uint32(_consts[298])))
	acD = Fn4103(m, a3p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = acD
	if acD == 0 {
		goto hV
	}
sP:
	a3q = m.G1
	a3r = *(*int32)(unsafe.Add(a, uint32(a3q)+uint32(_consts[110])))
	ug = Fn4103(m, a3r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ug
	if ug == 0 {
		goto hV
	}
	acE = 0
	ck = Fn4116(m, ug, acE, acE)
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
	acF = *(*int32)(unsafe.Add(a, uint32(ui)))
	if 1073741823 < acF {
		goto hW
	}
	acG = acF + -1
	*(*int32)(unsafe.Add(a, uint32(ui))) = acG
	if acG != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, ui)
	a = m.M
hW:
	acH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = acH
	a3s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a3t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3u = m.Env.PyObject_SetItem(m, a3s, ck, a3t)
	a = m.M
	if !(acH <= a3u) {
		acI = 0
		c = ck
		d = 1669
		e = acI
		f = acI
		g = gL
		goto a
	}
	uj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	acJ = *(*int32)(unsafe.Add(a, uint32(uj)))
	if 1073741823 < acJ {
		goto hX
	}
	acK = acJ + -1
	*(*int32)(unsafe.Add(a, uint32(uj))) = acK
	if acK != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, uj)
	a = m.M
hX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	acL = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < acL {
		goto hY
	}
	acM = acL + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = acM
	if acM != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
hY:
	uk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	acN = *(*int32)(unsafe.Add(a, uint32(uk)))
	if 1073741823 < acN {
		goto hZ
	}
	acO = acN + -1
	*(*int32)(unsafe.Add(a, uint32(uk))) = acO
	if acO != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, uk)
	a = m.M
hZ:
	acP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acP
	eL = m.G1
	a3v = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[517])))
	a3w = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[58])))
	a3x = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[1])))
	a3y = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[518])))
	ul = Fn4113(m, eL+826808, a3v, a3w, a3x, a3y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ul
	if ul == 0 {
		h = acP
		i = 1671
		goto b
	}
	a3z = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ul)
	a = m.M
	um = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a3A = *(*int32)(unsafe.Add(a, uint32(um)+4))
	a3B = m.G16
	a3C = m.G1
	acQ = *(*int32)(unsafe.Add(a, uint32(a3C)+uint32(_consts[519])))
	acR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3A != a3B {
		goto sR
	}
	a3D = m.Env.PyDict_SetItem(m, um, acQ, acR)
	a = m.M
	acS = a3D
sS:
	un = 1
	if 0 <= acS {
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
	a3E = m.Env.PyObject_SetItem(m, um, acQ, acR)
	a = m.M
	acS = a3E
	goto sS
sT:
	up = *(*int32)(unsafe.Add(a, uint32(b)+72))
	acT = *(*int32)(unsafe.Add(a, uint32(up)))
	if 1073741823 < acT {
		goto h0
	}
	acU = acT + -1
	*(*int32)(unsafe.Add(a, uint32(up))) = acU
	if acU != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, up)
	a = m.M
h0:
	acV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acV
	a3F = m.G1
	a3G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a3H = *(*int32)(unsafe.Add(a, uint32(a3F)+uint32(_consts[519])))
	acW = m.Env.PyObject_GetItem(m, a3G, a3H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acW
	if acW != 0 {
		goto sU
	}
	a3I = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a3J = *(*int32)(unsafe.Add(a, uint32(a3I)+uint32(_consts[519])))
	acX = Fn4103(m, a3J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = acX
	if acX == 0 {
		h = acV
		i = 1677
		goto b
	}
sU:
	a3K = m.G1
	a3L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a3M = *(*int32)(unsafe.Add(a, uint32(a3K)+uint32(_consts[298])))
	acY = m.Env.PyObject_GetItem(m, a3L, a3M)
	a = m.M
	if acY != 0 {
		bu = acY
		goto h1
	}
	a3N = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a3O = *(*int32)(unsafe.Add(a, uint32(a3N)+uint32(_consts[298])))
	acZ = Fn4103(m, a3O)
	a = m.M
	if acZ != 0 {
		bu = acZ
		goto h1
	}
	am5 = 0
sV:
	am6 = 0
	c = am5
	d = 1677
	e = am6
	f = am6
	g = un
	goto a
h1:
	a3P = m.G1
	a3Q = *(*int32)(unsafe.Add(a, uint32(a3P)+uint32(_consts[195])))
	uq = Fn4103(m, a3Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uq
	if uq == 0 {
		am5 = bu
		goto sV
	}
	ur = 0
	ac0 = Fn4116(m, uq, ur, ur)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac0
	if ac0 == ur {
		goto h2
	}
	us = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac1 = *(*int32)(unsafe.Add(a, uint32(us)))
	if 1073741823 < ac1 {
		goto h3
	}
	ac2 = ac1 + -1
	*(*int32)(unsafe.Add(a, uint32(us))) = ac2
	if ac2 != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, us)
	a = m.M
h3:
	ac3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac3
	a3R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a3S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a3T = m.Env.PyObject_SetItem(m, bu, a3R, a3S)
	a = m.M
	if a3T < ac3 {
		goto h2
	}
	ac4 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ac4 {
		goto h4
	}
	ac5 = ac4 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = ac5
	if ac5 != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
h4:
	ut = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ac6 = *(*int32)(unsafe.Add(a, uint32(ut)))
	if 1073741823 < ac6 {
		goto h5
	}
	ac7 = ac6 + -1
	*(*int32)(unsafe.Add(a, uint32(ut))) = ac7
	if ac7 != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, ut)
	a = m.M
h5:
	ac8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac8
	uu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ac9 = *(*int32)(unsafe.Add(a, uint32(uu)))
	if 1073741823 < ac9 {
		goto h6
	}
	ada = ac9 + -1
	*(*int32)(unsafe.Add(a, uint32(uu))) = ada
	if ada != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, uu)
	a = m.M
h6:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eM = m.G1
	a3U = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[520])))
	a3V = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[58])))
	a3W = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[1])))
	a3X = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[521])))
	uv = Fn4113(m, eM+826824, a3U, a3V, a3W, a3X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uv
	if uv != 0 {
		goto sW
	}
	h = ac8
	i = 1679
	goto b
h2:
	am4 = 0
	c = bu
	d = 1677
	e = am4
	f = am4
	g = un
	goto a
sW:
	a3Y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uv)
	a = m.M
	uw = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a3Z = *(*int32)(unsafe.Add(a, uint32(uw)+4))
	a30 = m.G16
	a31 = m.G1
	adb = *(*int32)(unsafe.Add(a, uint32(a31)+uint32(_consts[522])))
	adc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3Z != a30 {
		goto sX
	}
	a32 = m.Env.PyDict_SetItem(m, uw, adb, adc)
	a = m.M
	add = a32
sY:
	eN = 1
	if 0 <= add {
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
	a33 = m.Env.PyObject_SetItem(m, uw, adb, adc)
	a = m.M
	add = a33
	goto sY
sZ:
	uy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ade = *(*int32)(unsafe.Add(a, uint32(uy)))
	if 1073741823 < ade {
		goto h7
	}
	adf = ade + -1
	*(*int32)(unsafe.Add(a, uint32(uy))) = adf
	if adf != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, uy)
	a = m.M
h7:
	adg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adg
	a34 = m.G1
	a35 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a36 = *(*int32)(unsafe.Add(a, uint32(a34)+uint32(_consts[522])))
	adh = m.Env.PyObject_GetItem(m, a35, a36)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adh
	if adh != 0 {
		goto s0
	}
	a37 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a38 = *(*int32)(unsafe.Add(a, uint32(a37)+uint32(_consts[522])))
	adi = Fn4103(m, a38)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adi
	if adi == 0 {
		h = adg
		i = 1682
		goto b
	}
s0:
	a39 = m.G1
	a4a = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a4b = *(*int32)(unsafe.Add(a, uint32(a39)+uint32(_consts[298])))
	adj = m.Env.PyObject_GetItem(m, a4a, a4b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = adj
	if adj != 0 {
		goto s1
	}
	a4c = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a4d = *(*int32)(unsafe.Add(a, uint32(a4c)+uint32(_consts[298])))
	adk = Fn4103(m, a4d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = adk
	if adk == 0 {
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
	a4e = m.G1
	a4f = *(*int32)(unsafe.Add(a, uint32(a4e)+uint32(_consts[156])))
	cl = Fn4103(m, a4f)
	a = m.M
	if cl == 0 {
		J = uA
		K = eN
		goto j
	}
	adl = 0
	adm = Fn4116(m, cl, adl, adl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = adm
	if adm == 0 {
		r = cl
		s = uA
		t = eN
		goto e
	}
	adn = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < adn {
		goto h8
	}
	ado = adn + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = ado
	if ado != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
h8:
	gM = 0
	a4g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a4h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a4j = m.Env.PyObject_SetItem(m, a4g, a4h, a4i)
	a = m.M
	if a4j < gM {
		c = gM
		d = uA
		e = gM
		f = gM
		g = eN
		goto a
	}
	uB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	adp = *(*int32)(unsafe.Add(a, uint32(uB)))
	if 1073741823 < adp {
		goto h9
	}
	adq = adp + -1
	*(*int32)(unsafe.Add(a, uint32(uB))) = adq
	if adq != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, uB)
	a = m.M
h9:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	uC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adr = *(*int32)(unsafe.Add(a, uint32(uC)))
	if 1073741823 < adr {
		goto ia
	}
	ads = adr + -1
	*(*int32)(unsafe.Add(a, uint32(uC))) = ads
	if ads != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, uC)
	a = m.M
ia:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	uD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	adt = *(*int32)(unsafe.Add(a, uint32(uD)))
	if 1073741823 < adt {
		goto ib
	}
	adu = adt + -1
	*(*int32)(unsafe.Add(a, uint32(uD))) = adu
	if adu != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, uD)
	a = m.M
ib:
	adv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adv
	eO = m.G1
	a4k = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[523])))
	a4l = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[58])))
	a4m = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[1])))
	a4n = *(*int32)(unsafe.Add(a, uint32(eO)+uint32(_consts[524])))
	uE = Fn4113(m, eO+826840, a4k, a4l, a4m, a4n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uE
	if uE == 0 {
		h = adv
		i = 1684
		goto b
	}
	a4o = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uE)
	a = m.M
	uF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a4p = *(*int32)(unsafe.Add(a, uint32(uF)+4))
	a4q = m.G16
	a4r = m.G1
	adw = *(*int32)(unsafe.Add(a, uint32(a4r)+uint32(_consts[525])))
	adx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a4p != a4q {
		goto s2
	}
	a4s = m.Env.PyDict_SetItem(m, uF, adw, adx)
	a = m.M
	ady = a4s
s3:
	gN = 1
	if 0 <= ady {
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
	a4t = m.Env.PyObject_SetItem(m, uF, adw, adx)
	a = m.M
	ady = a4t
	goto s3
s4:
	uH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	adz = *(*int32)(unsafe.Add(a, uint32(uH)))
	if 1073741823 < adz {
		goto ic
	}
	adA = adz + -1
	*(*int32)(unsafe.Add(a, uint32(uH))) = adA
	if adA != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, uH)
	a = m.M
ic:
	adB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adB
	a4u = m.G1
	a4v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a4w = *(*int32)(unsafe.Add(a, uint32(a4u)+uint32(_consts[525])))
	adC = m.Env.PyObject_GetItem(m, a4v, a4w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adC
	if adC != 0 {
		goto s5
	}
	a4x = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a4y = *(*int32)(unsafe.Add(a, uint32(a4x)+uint32(_consts[525])))
	adD = Fn4103(m, a4y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adD
	if adD == 0 {
		h = adB
		i = 1687
		goto b
	}
s5:
	a4z = m.G1
	a4A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a4B = *(*int32)(unsafe.Add(a, uint32(a4z)+uint32(_consts[298])))
	adE = m.Env.PyObject_GetItem(m, a4A, a4B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = adE
	if adE != 0 {
		goto s6
	}
	a4C = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a4D = *(*int32)(unsafe.Add(a, uint32(a4C)+uint32(_consts[298])))
	adF = Fn4103(m, a4D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = adF
	if adF == 0 {
		goto id
	}
s6:
	a4E = m.G1
	a4F = *(*int32)(unsafe.Add(a, uint32(a4E)+uint32(_consts[158])))
	uI = Fn4103(m, a4F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = uI
	if uI == 0 {
		goto id
	}
	adG = 0
	cm = Fn4116(m, uI, adG, adG)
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
	adH = *(*int32)(unsafe.Add(a, uint32(uK)))
	if 1073741823 < adH {
		goto ie
	}
	adI = adH + -1
	*(*int32)(unsafe.Add(a, uint32(uK))) = adI
	if adI != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, uK)
	a = m.M
ie:
	adJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = adJ
	a4G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a4H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a4I = m.Env.PyObject_SetItem(m, a4G, cm, a4H)
	a = m.M
	if !(adJ <= a4I) {
		adK = 0
		c = cm
		d = 1687
		e = adK
		f = adK
		g = gN
		goto a
	}
	uL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	adL = *(*int32)(unsafe.Add(a, uint32(uL)))
	if 1073741823 < adL {
		goto ig
	}
	adM = adL + -1
	*(*int32)(unsafe.Add(a, uint32(uL))) = adM
	if adM != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, uL)
	a = m.M
ig:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	adN = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < adN {
		goto ih
	}
	adO = adN + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = adO
	if adO != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
ih:
	uM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	adP = *(*int32)(unsafe.Add(a, uint32(uM)))
	if 1073741823 < adP {
		goto ii
	}
	adQ = adP + -1
	*(*int32)(unsafe.Add(a, uint32(uM))) = adQ
	if adQ != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, uM)
	a = m.M
ii:
	adR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adR
	eP = m.G1
	a4J = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[526])))
	a4K = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[58])))
	a4L = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[1])))
	a4M = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[527])))
	uN = Fn4113(m, eP+826856, a4J, a4K, a4L, a4M)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uN
	if uN == 0 {
		h = adR
		i = 1689
		goto b
	}
	a4N = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uN)
	a = m.M
	uO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a4O = *(*int32)(unsafe.Add(a, uint32(uO)+4))
	a4P = m.G16
	a4Q = m.G1
	adS = *(*int32)(unsafe.Add(a, uint32(a4Q)+uint32(_consts[528])))
	adT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a4O != a4P {
		goto s8
	}
	a4R = m.Env.PyDict_SetItem(m, uO, adS, adT)
	a = m.M
	adU = a4R
s9:
	uP = 1
	if 0 <= adU {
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
	a4S = m.Env.PyObject_SetItem(m, uO, adS, adT)
	a = m.M
	adU = a4S
	goto s9
ta:
	uR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	adV = *(*int32)(unsafe.Add(a, uint32(uR)))
	if 1073741823 < adV {
		goto ij
	}
	adW = adV + -1
	*(*int32)(unsafe.Add(a, uint32(uR))) = adW
	if adW != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, uR)
	a = m.M
ij:
	adX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adX
	a4T = m.G1
	a4U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a4V = *(*int32)(unsafe.Add(a, uint32(a4T)+uint32(_consts[528])))
	adY = m.Env.PyObject_GetItem(m, a4U, a4V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adY
	if adY != 0 {
		goto tb
	}
	a4W = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a4X = *(*int32)(unsafe.Add(a, uint32(a4W)+uint32(_consts[528])))
	adZ = Fn4103(m, a4X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = adZ
	if adZ == 0 {
		h = adX
		i = 1692
		goto b
	}
tb:
	a4Y = m.G1
	a4Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a40 = *(*int32)(unsafe.Add(a, uint32(a4Y)+uint32(_consts[298])))
	ad0 = m.Env.PyObject_GetItem(m, a4Z, a40)
	a = m.M
	if ad0 != 0 {
		bv = ad0
		goto ik
	}
	a41 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a42 = *(*int32)(unsafe.Add(a, uint32(a41)+uint32(_consts[298])))
	ad1 = Fn4103(m, a42)
	a = m.M
	if ad1 != 0 {
		bv = ad1
		goto ik
	}
	am2 = 0
tc:
	am3 = 0
	c = am2
	d = 1692
	e = am3
	f = am3
	g = uP
	goto a
ik:
	a43 = m.G1
	a44 = *(*int32)(unsafe.Add(a, uint32(a43)+uint32(_consts[160])))
	uS = Fn4103(m, a44)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = uS
	if uS == 0 {
		am2 = bv
		goto tc
	}
	uT = 0
	ad2 = Fn4116(m, uS, uT, uT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad2
	if ad2 == uT {
		goto il
	}
	uU = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad3 = *(*int32)(unsafe.Add(a, uint32(uU)))
	if 1073741823 < ad3 {
		goto im
	}
	ad4 = ad3 + -1
	*(*int32)(unsafe.Add(a, uint32(uU))) = ad4
	if ad4 != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, uU)
	a = m.M
im:
	ad5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ad5
	a45 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a46 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a47 = m.Env.PyObject_SetItem(m, bv, a45, a46)
	a = m.M
	if a47 < ad5 {
		goto il
	}
	ad6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ad6 {
		goto in
	}
	ad7 = ad6 + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = ad7
	if ad7 != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
in:
	uV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ad8 = *(*int32)(unsafe.Add(a, uint32(uV)))
	if 1073741823 < ad8 {
		goto io
	}
	ad9 = ad8 + -1
	*(*int32)(unsafe.Add(a, uint32(uV))) = ad9
	if ad9 != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, uV)
	a = m.M
io:
	aea = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aea
	uW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aeb = *(*int32)(unsafe.Add(a, uint32(uW)))
	if 1073741823 < aeb {
		goto ip
	}
	aec = aeb + -1
	*(*int32)(unsafe.Add(a, uint32(uW))) = aec
	if aec != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, uW)
	a = m.M
ip:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eQ = m.G1
	a48 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[529])))
	a49 = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[58])))
	a5a = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[1])))
	a5b = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[530])))
	uX = Fn4113(m, eQ+826872, a48, a49, a5a, a5b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = uX
	if uX != 0 {
		goto td
	}
	h = aea
	i = 1694
	goto b
il:
	am1 = 0
	c = bv
	d = 1692
	e = am1
	f = am1
	g = uP
	goto a
td:
	a5c = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uX)
	a = m.M
	uY = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5d = *(*int32)(unsafe.Add(a, uint32(uY)+4))
	a5e = m.G16
	a5f = m.G1
	aed = *(*int32)(unsafe.Add(a, uint32(a5f)+uint32(_consts[531])))
	aee = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5d != a5e {
		goto te
	}
	a5g = m.Env.PyDict_SetItem(m, uY, aed, aee)
	a = m.M
	aef = a5g
tf:
	if 0 <= aef {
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
	a5h = m.Env.PyObject_SetItem(m, uY, aed, aee)
	a = m.M
	aef = a5h
	goto tf
tg:
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aeg = *(*int32)(unsafe.Add(a, uint32(u0)))
	if 1073741823 < aeg {
		goto iq
	}
	aeh = aeg + -1
	*(*int32)(unsafe.Add(a, uint32(u0))) = aeh
	if aeh != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, u0)
	a = m.M
iq:
	aei = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aei
	eR = m.G1
	a5i = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[532])))
	a5j = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[58])))
	a5k = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[1])))
	a5l = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[533])))
	u1 = Fn4113(m, eR+826888, a5i, a5j, a5k, a5l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u1
	if u1 == 0 {
		h = aei
		i = 1709
		goto b
	}
	a5m = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u1)
	a = m.M
	u2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5n = *(*int32)(unsafe.Add(a, uint32(u2)+4))
	a5o = m.G16
	a5p = m.G1
	aej = *(*int32)(unsafe.Add(a, uint32(a5p)+uint32(_consts[534])))
	aek = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5n != a5o {
		goto th
	}
	a5q = m.Env.PyDict_SetItem(m, u2, aej, aek)
	a = m.M
	ael = a5q
ti:
	if 0 <= ael {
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
	a5r = m.Env.PyObject_SetItem(m, u2, aej, aek)
	a = m.M
	ael = a5r
	goto ti
tj:
	u4 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aem = *(*int32)(unsafe.Add(a, uint32(u4)))
	if 1073741823 < aem {
		goto ir
	}
	aen = aem + -1
	*(*int32)(unsafe.Add(a, uint32(u4))) = aen
	if aen != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, u4)
	a = m.M
ir:
	aeo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aeo
	eS = m.G1
	a5s = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[535])))
	a5t = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[58])))
	a5u = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[1])))
	a5v = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[536])))
	u5 = Fn4113(m, eS+826904, a5s, a5t, a5u, a5v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u5
	if u5 == 0 {
		h = aeo
		i = 1728
		goto b
	}
	a5w = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u5)
	a = m.M
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5x = *(*int32)(unsafe.Add(a, uint32(u6)+4))
	a5y = m.G16
	a5z = m.G1
	aep = *(*int32)(unsafe.Add(a, uint32(a5z)+uint32(_consts[537])))
	aeq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5x != a5y {
		goto tk
	}
	a5A = m.Env.PyDict_SetItem(m, u6, aep, aeq)
	a = m.M
	aer = a5A
tl:
	eT = 1
	if 0 <= aer {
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
	a5B = m.Env.PyObject_SetItem(m, u6, aep, aeq)
	a = m.M
	aer = a5B
	goto tl
tm:
	u8 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aes = *(*int32)(unsafe.Add(a, uint32(u8)))
	if 1073741823 < aes {
		goto is
	}
	aet = aes + -1
	*(*int32)(unsafe.Add(a, uint32(u8))) = aet
	if aet != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, u8)
	a = m.M
is:
	aeu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aeu
	a5C = m.G1
	a5D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5E = *(*int32)(unsafe.Add(a, uint32(a5C)+uint32(_consts[537])))
	aev = m.Env.PyObject_GetItem(m, a5D, a5E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aev
	if aev != 0 {
		goto tn
	}
	a5F = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a5G = *(*int32)(unsafe.Add(a, uint32(a5F)+uint32(_consts[537])))
	aew = Fn4103(m, a5G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aew
	if aew == 0 {
		h = aeu
		i = 1733
		goto b
	}
tn:
	a5H = m.G1
	a5I = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5J = *(*int32)(unsafe.Add(a, uint32(a5H)+uint32(_consts[298])))
	aex = m.Env.PyObject_GetItem(m, a5I, a5J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aex
	if aex != 0 {
		goto to
	}
	a5K = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a5L = *(*int32)(unsafe.Add(a, uint32(a5K)+uint32(_consts[298])))
	aey = Fn4103(m, a5L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aey
	if aey == 0 {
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
	a5M = m.G1
	a5N = *(*int32)(unsafe.Add(a, uint32(a5M)+uint32(_consts[94])))
	cn = Fn4103(m, a5N)
	a = m.M
	if cn == 0 {
		J = va
		K = eT
		goto j
	}
	aez = 0
	aeA = Fn4116(m, cn, aez, aez)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aeA
	if aeA == 0 {
		r = cn
		s = va
		t = eT
		goto e
	}
	aeB = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aeB {
		goto it
	}
	aeC = aeB + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = aeC
	if aeC != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
it:
	gO = 0
	a5O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a5P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a5Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a5R = m.Env.PyObject_SetItem(m, a5O, a5P, a5Q)
	a = m.M
	if a5R < gO {
		c = gO
		d = va
		e = gO
		f = gO
		g = eT
		goto a
	}
	vb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aeD = *(*int32)(unsafe.Add(a, uint32(vb)))
	if 1073741823 < aeD {
		goto iu
	}
	aeE = aeD + -1
	*(*int32)(unsafe.Add(a, uint32(vb))) = aeE
	if aeE != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, vb)
	a = m.M
iu:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	vc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aeF = *(*int32)(unsafe.Add(a, uint32(vc)))
	if 1073741823 < aeF {
		goto iv
	}
	aeG = aeF + -1
	*(*int32)(unsafe.Add(a, uint32(vc))) = aeG
	if aeG != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, vc)
	a = m.M
iv:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	vd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aeH = *(*int32)(unsafe.Add(a, uint32(vd)))
	if 1073741823 < aeH {
		goto iw
	}
	aeI = aeH + -1
	*(*int32)(unsafe.Add(a, uint32(vd))) = aeI
	if aeI != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, vd)
	a = m.M
iw:
	aeJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aeJ
	eU = m.G1
	a5S = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[538])))
	a5T = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[58])))
	a5U = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[1])))
	a5V = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[539])))
	ve = Fn4113(m, eU+826920, a5S, a5T, a5U, a5V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ve
	if ve == 0 {
		h = aeJ
		i = 1735
		goto b
	}
	a5W = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ve)
	a = m.M
	vf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a5X = *(*int32)(unsafe.Add(a, uint32(vf)+4))
	a5Y = m.G16
	a5Z = m.G1
	aeK = *(*int32)(unsafe.Add(a, uint32(a5Z)+uint32(_consts[540])))
	aeL = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a5X != a5Y {
		goto tp
	}
	a50 = m.Env.PyDict_SetItem(m, vf, aeK, aeL)
	a = m.M
	aeM = a50
tq:
	gP = 1
	if 0 <= aeM {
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
	a51 = m.Env.PyObject_SetItem(m, vf, aeK, aeL)
	a = m.M
	aeM = a51
	goto tq
tr:
	vh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aeN = *(*int32)(unsafe.Add(a, uint32(vh)))
	if 1073741823 < aeN {
		goto ix
	}
	aeO = aeN + -1
	*(*int32)(unsafe.Add(a, uint32(vh))) = aeO
	if aeO != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, vh)
	a = m.M
ix:
	aeP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aeP
	a52 = m.G1
	a53 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a54 = *(*int32)(unsafe.Add(a, uint32(a52)+uint32(_consts[540])))
	aeQ = m.Env.PyObject_GetItem(m, a53, a54)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aeQ
	if aeQ != 0 {
		goto ts
	}
	a55 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a56 = *(*int32)(unsafe.Add(a, uint32(a55)+uint32(_consts[540])))
	aeR = Fn4103(m, a56)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aeR
	if aeR == 0 {
		h = aeP
		i = 1740
		goto b
	}
ts:
	a57 = m.G1
	a58 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a59 = *(*int32)(unsafe.Add(a, uint32(a57)+uint32(_consts[298])))
	aeS = m.Env.PyObject_GetItem(m, a58, a59)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aeS
	if aeS != 0 {
		goto tt
	}
	a6a = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a6b = *(*int32)(unsafe.Add(a, uint32(a6a)+uint32(_consts[298])))
	aeT = Fn4103(m, a6b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aeT
	if aeT == 0 {
		goto iy
	}
tt:
	a6c = m.G1
	a6d = *(*int32)(unsafe.Add(a, uint32(a6c)+uint32(_consts[70])))
	vi = Fn4103(m, a6d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vi
	if vi == 0 {
		goto iy
	}
	aeU = 0
	co = Fn4116(m, vi, aeU, aeU)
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
	aeV = *(*int32)(unsafe.Add(a, uint32(vk)))
	if 1073741823 < aeV {
		goto iz
	}
	aeW = aeV + -1
	*(*int32)(unsafe.Add(a, uint32(vk))) = aeW
	if aeW != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, vk)
	a = m.M
iz:
	aeX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aeX
	a6e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a6f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6g = m.Env.PyObject_SetItem(m, a6e, co, a6f)
	a = m.M
	if !(aeX <= a6g) {
		aeY = 0
		c = co
		d = 1740
		e = aeY
		f = aeY
		g = gP
		goto a
	}
	vl = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aeZ = *(*int32)(unsafe.Add(a, uint32(vl)))
	if 1073741823 < aeZ {
		goto iA
	}
	ae0 = aeZ + -1
	*(*int32)(unsafe.Add(a, uint32(vl))) = ae0
	if ae0 != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, vl)
	a = m.M
iA:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ae1 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < ae1 {
		goto iB
	}
	ae2 = ae1 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = ae2
	if ae2 != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
iB:
	vm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ae3 = *(*int32)(unsafe.Add(a, uint32(vm)))
	if 1073741823 < ae3 {
		goto iC
	}
	ae4 = ae3 + -1
	*(*int32)(unsafe.Add(a, uint32(vm))) = ae4
	if ae4 != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, vm)
	a = m.M
iC:
	ae5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae5
	eV = m.G1
	a6h = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[541])))
	a6i = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[58])))
	a6j = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[1])))
	a6k = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[542])))
	vn = Fn4113(m, eV+826936, a6h, a6i, a6j, a6k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vn
	if vn == 0 {
		h = ae5
		i = 1742
		goto b
	}
	a6l = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vn)
	a = m.M
	vo = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a6m = *(*int32)(unsafe.Add(a, uint32(vo)+4))
	a6n = m.G16
	a6o = m.G1
	ae6 = *(*int32)(unsafe.Add(a, uint32(a6o)+uint32(_consts[543])))
	ae7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6m != a6n {
		goto tv
	}
	a6p = m.Env.PyDict_SetItem(m, vo, ae6, ae7)
	a = m.M
	ae8 = a6p
tw:
	vp = 1
	if 0 <= ae8 {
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
	a6q = m.Env.PyObject_SetItem(m, vo, ae6, ae7)
	a = m.M
	ae8 = a6q
	goto tw
tx:
	vr = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ae9 = *(*int32)(unsafe.Add(a, uint32(vr)))
	if 1073741823 < ae9 {
		goto iD
	}
	afa = ae9 + -1
	*(*int32)(unsafe.Add(a, uint32(vr))) = afa
	if afa != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, vr)
	a = m.M
iD:
	afb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afb
	a6r = m.G1
	a6s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a6t = *(*int32)(unsafe.Add(a, uint32(a6r)+uint32(_consts[543])))
	afc = m.Env.PyObject_GetItem(m, a6s, a6t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afc
	if afc != 0 {
		goto ty
	}
	a6u = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a6v = *(*int32)(unsafe.Add(a, uint32(a6u)+uint32(_consts[543])))
	afd = Fn4103(m, a6v)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afd
	if afd == 0 {
		h = afb
		i = 1744
		goto b
	}
ty:
	a6w = m.G1
	a6x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a6y = *(*int32)(unsafe.Add(a, uint32(a6w)+uint32(_consts[298])))
	afe = m.Env.PyObject_GetItem(m, a6x, a6y)
	a = m.M
	if afe != 0 {
		bw = afe
		goto iE
	}
	a6z = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a6A = *(*int32)(unsafe.Add(a, uint32(a6z)+uint32(_consts[298])))
	aff = Fn4103(m, a6A)
	a = m.M
	if aff != 0 {
		bw = aff
		goto iE
	}
	amZ = 0
tz:
	am0 = 0
	c = amZ
	d = 1744
	e = am0
	f = am0
	g = vp
	goto a
iE:
	a6B = m.G1
	a6C = *(*int32)(unsafe.Add(a, uint32(a6B)+uint32(_consts[72])))
	vs = Fn4103(m, a6C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vs
	if vs == 0 {
		amZ = bw
		goto tz
	}
	vt = 0
	afg = Fn4116(m, vs, vt, vt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = afg
	if afg == vt {
		goto iF
	}
	vu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afh = *(*int32)(unsafe.Add(a, uint32(vu)))
	if 1073741823 < afh {
		goto iG
	}
	afi = afh + -1
	*(*int32)(unsafe.Add(a, uint32(vu))) = afi
	if afi != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, vu)
	a = m.M
iG:
	afj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = afj
	a6D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a6E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a6F = m.Env.PyObject_SetItem(m, bw, a6D, a6E)
	a = m.M
	if a6F < afj {
		goto iF
	}
	afk = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < afk {
		goto iH
	}
	afl = afk + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = afl
	if afl != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
iH:
	vv = *(*int32)(unsafe.Add(a, uint32(b)+68))
	afm = *(*int32)(unsafe.Add(a, uint32(vv)))
	if 1073741823 < afm {
		goto iI
	}
	afn = afm + -1
	*(*int32)(unsafe.Add(a, uint32(vv))) = afn
	if afn != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, vv)
	a = m.M
iI:
	afo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = afo
	vw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	afp = *(*int32)(unsafe.Add(a, uint32(vw)))
	if 1073741823 < afp {
		goto iJ
	}
	afq = afp + -1
	*(*int32)(unsafe.Add(a, uint32(vw))) = afq
	if afq != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, vw)
	a = m.M
iJ:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	eW = m.G1
	a6G = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[544])))
	a6H = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[58])))
	a6I = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[1])))
	a6J = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[545])))
	vx = Fn4113(m, eW+826952, a6G, a6H, a6I, a6J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vx
	if vx != 0 {
		goto tA
	}
	h = afo
	i = 1746
	goto b
iF:
	amY = 0
	c = bw
	d = 1744
	e = amY
	f = amY
	g = vp
	goto a
tA:
	a6K = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vx)
	a = m.M
	vy = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a6L = *(*int32)(unsafe.Add(a, uint32(vy)+4))
	a6M = m.G16
	a6N = m.G1
	afr = *(*int32)(unsafe.Add(a, uint32(a6N)+uint32(_consts[546])))
	afs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6L != a6M {
		goto tB
	}
	a6O = m.Env.PyDict_SetItem(m, vy, afr, afs)
	a = m.M
	aft = a6O
tC:
	eX = 1
	if 0 <= aft {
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
	a6P = m.Env.PyObject_SetItem(m, vy, afr, afs)
	a = m.M
	aft = a6P
	goto tC
tD:
	vA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	afu = *(*int32)(unsafe.Add(a, uint32(vA)))
	if 1073741823 < afu {
		goto iK
	}
	afv = afu + -1
	*(*int32)(unsafe.Add(a, uint32(vA))) = afv
	if afv != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, vA)
	a = m.M
iK:
	afw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afw
	a6Q = m.G1
	a6R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a6S = *(*int32)(unsafe.Add(a, uint32(a6Q)+uint32(_consts[546])))
	afx = m.Env.PyObject_GetItem(m, a6R, a6S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afx
	if afx != 0 {
		goto tE
	}
	a6T = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a6U = *(*int32)(unsafe.Add(a, uint32(a6T)+uint32(_consts[546])))
	afy = Fn4103(m, a6U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afy
	if afy == 0 {
		h = afw
		i = 1748
		goto b
	}
tE:
	a6V = m.G1
	a6W = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a6X = *(*int32)(unsafe.Add(a, uint32(a6V)+uint32(_consts[298])))
	afz = m.Env.PyObject_GetItem(m, a6W, a6X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = afz
	if afz != 0 {
		goto tF
	}
	a6Y = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a6Z = *(*int32)(unsafe.Add(a, uint32(a6Y)+uint32(_consts[298])))
	afA = Fn4103(m, a6Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = afA
	if afA == 0 {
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
	a60 = m.G1
	a61 = *(*int32)(unsafe.Add(a, uint32(a60)+uint32(_consts[74])))
	cp = Fn4103(m, a61)
	a = m.M
	if cp == 0 {
		J = vC
		K = eX
		goto j
	}
	afB = 0
	afC = Fn4116(m, cp, afB, afB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = afC
	if afC == 0 {
		r = cp
		s = vC
		t = eX
		goto e
	}
	afD = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < afD {
		goto iL
	}
	afE = afD + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = afE
	if afE != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
iL:
	gQ = 0
	a62 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a63 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a64 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a65 = m.Env.PyObject_SetItem(m, a62, a63, a64)
	a = m.M
	if a65 < gQ {
		c = gQ
		d = vC
		e = gQ
		f = gQ
		g = eX
		goto a
	}
	vD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	afF = *(*int32)(unsafe.Add(a, uint32(vD)))
	if 1073741823 < afF {
		goto iM
	}
	afG = afF + -1
	*(*int32)(unsafe.Add(a, uint32(vD))) = afG
	if afG != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, vD)
	a = m.M
iM:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	vE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	afH = *(*int32)(unsafe.Add(a, uint32(vE)))
	if 1073741823 < afH {
		goto iN
	}
	afI = afH + -1
	*(*int32)(unsafe.Add(a, uint32(vE))) = afI
	if afI != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, vE)
	a = m.M
iN:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	vF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	afJ = *(*int32)(unsafe.Add(a, uint32(vF)))
	if 1073741823 < afJ {
		goto iO
	}
	afK = afJ + -1
	*(*int32)(unsafe.Add(a, uint32(vF))) = afK
	if afK != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, vF)
	a = m.M
iO:
	afL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afL
	eY = m.G1
	a66 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[547])))
	a67 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[58])))
	a68 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[1])))
	a69 = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[548])))
	vG = Fn4113(m, eY+826968, a66, a67, a68, a69)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vG
	if vG == 0 {
		h = afL
		i = 1750
		goto b
	}
	a7a = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vG)
	a = m.M
	vH = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7b = *(*int32)(unsafe.Add(a, uint32(vH)+4))
	a7c = m.G16
	a7d = m.G1
	afM = *(*int32)(unsafe.Add(a, uint32(a7d)+uint32(_consts[549])))
	afN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a7b != a7c {
		goto tG
	}
	a7e = m.Env.PyDict_SetItem(m, vH, afM, afN)
	a = m.M
	afO = a7e
tH:
	gR = 1
	if 0 <= afO {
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
	a7f = m.Env.PyObject_SetItem(m, vH, afM, afN)
	a = m.M
	afO = a7f
	goto tH
tI:
	vJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	afP = *(*int32)(unsafe.Add(a, uint32(vJ)))
	if 1073741823 < afP {
		goto iP
	}
	afQ = afP + -1
	*(*int32)(unsafe.Add(a, uint32(vJ))) = afQ
	if afQ != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, vJ)
	a = m.M
iP:
	afR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afR
	a7g = m.G1
	a7h = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7i = *(*int32)(unsafe.Add(a, uint32(a7g)+uint32(_consts[549])))
	afS = m.Env.PyObject_GetItem(m, a7h, a7i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afS
	if afS != 0 {
		goto tJ
	}
	a7j = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a7k = *(*int32)(unsafe.Add(a, uint32(a7j)+uint32(_consts[549])))
	afT = Fn4103(m, a7k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = afT
	if afT == 0 {
		h = afR
		i = 1757
		goto b
	}
tJ:
	a7l = m.G1
	a7m = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7n = *(*int32)(unsafe.Add(a, uint32(a7l)+uint32(_consts[298])))
	afU = m.Env.PyObject_GetItem(m, a7m, a7n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = afU
	if afU != 0 {
		goto tK
	}
	a7o = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a7p = *(*int32)(unsafe.Add(a, uint32(a7o)+uint32(_consts[298])))
	afV = Fn4103(m, a7p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = afV
	if afV == 0 {
		goto iQ
	}
tK:
	a7q = m.G1
	a7r = *(*int32)(unsafe.Add(a, uint32(a7q)+uint32(_consts[118])))
	vK = Fn4103(m, a7r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = vK
	if vK == 0 {
		goto iQ
	}
	afW = 0
	cq = Fn4116(m, vK, afW, afW)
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
	afX = *(*int32)(unsafe.Add(a, uint32(vM)))
	if 1073741823 < afX {
		goto iR
	}
	afY = afX + -1
	*(*int32)(unsafe.Add(a, uint32(vM))) = afY
	if afY != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, vM)
	a = m.M
iR:
	afZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = afZ
	a7s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a7u = m.Env.PyObject_SetItem(m, a7s, cq, a7t)
	a = m.M
	if !(afZ <= a7u) {
		af0 = 0
		c = cq
		d = 1757
		e = af0
		f = af0
		g = gR
		goto a
	}
	vN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	af1 = *(*int32)(unsafe.Add(a, uint32(vN)))
	if 1073741823 < af1 {
		goto iS
	}
	af2 = af1 + -1
	*(*int32)(unsafe.Add(a, uint32(vN))) = af2
	if af2 != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, vN)
	a = m.M
iS:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	af3 = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < af3 {
		goto iT
	}
	af4 = af3 + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = af4
	if af4 != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
iT:
	vO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	af5 = *(*int32)(unsafe.Add(a, uint32(vO)))
	if 1073741823 < af5 {
		goto iU
	}
	af6 = af5 + -1
	*(*int32)(unsafe.Add(a, uint32(vO))) = af6
	if af6 != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, vO)
	a = m.M
iU:
	af7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af7
	eZ = m.G1
	a7v = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[550])))
	a7w = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[58])))
	a7x = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[1])))
	a7y = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[551])))
	vP = Fn4113(m, eZ+826984, a7v, a7w, a7x, a7y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vP
	if vP == 0 {
		h = af7
		i = 1759
		goto b
	}
	a7z = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vP)
	a = m.M
	vQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7A = *(*int32)(unsafe.Add(a, uint32(vQ)+4))
	a7B = m.G16
	a7C = m.G1
	af8 = *(*int32)(unsafe.Add(a, uint32(a7C)+uint32(_consts[552])))
	af9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a7A != a7B {
		goto tM
	}
	a7D = m.Env.PyDict_SetItem(m, vQ, af8, af9)
	a = m.M
	aga = a7D
tN:
	vR = 1
	if 0 <= aga {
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
	a7E = m.Env.PyObject_SetItem(m, vQ, af8, af9)
	a = m.M
	aga = a7E
	goto tN
tO:
	vT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	agb = *(*int32)(unsafe.Add(a, uint32(vT)))
	if 1073741823 < agb {
		goto iV
	}
	agc = agb + -1
	*(*int32)(unsafe.Add(a, uint32(vT))) = agc
	if agc != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, vT)
	a = m.M
iV:
	agd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agd
	a7F = m.G1
	a7G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7H = *(*int32)(unsafe.Add(a, uint32(a7F)+uint32(_consts[552])))
	age = m.Env.PyObject_GetItem(m, a7G, a7H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = age
	if age != 0 {
		goto tP
	}
	a7I = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a7J = *(*int32)(unsafe.Add(a, uint32(a7I)+uint32(_consts[552])))
	agf = Fn4103(m, a7J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agf
	if agf == 0 {
		h = agd
		i = 1766
		goto b
	}
tP:
	a7K = m.G1
	a7L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7M = *(*int32)(unsafe.Add(a, uint32(a7K)+uint32(_consts[298])))
	agg = m.Env.PyObject_GetItem(m, a7L, a7M)
	a = m.M
	if agg != 0 {
		bx = agg
		goto iW
	}
	a7N = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a7O = *(*int32)(unsafe.Add(a, uint32(a7N)+uint32(_consts[298])))
	agh = Fn4103(m, a7O)
	a = m.M
	if agh != 0 {
		bx = agh
		goto iW
	}
	amW = 0
tQ:
	amX = 0
	c = amW
	d = 1766
	e = amX
	f = amX
	g = vR
	goto a
iW:
	a7P = m.G1
	a7Q = *(*int32)(unsafe.Add(a, uint32(a7P)+uint32(_consts[120])))
	vU = Fn4103(m, a7Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = vU
	if vU == 0 {
		amW = bx
		goto tQ
	}
	vV = 0
	agi = Fn4116(m, vU, vV, vV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = agi
	if agi == vV {
		goto iX
	}
	vW = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agj = *(*int32)(unsafe.Add(a, uint32(vW)))
	if 1073741823 < agj {
		goto iY
	}
	agk = agj + -1
	*(*int32)(unsafe.Add(a, uint32(vW))) = agk
	if agk != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, vW)
	a = m.M
iY:
	agl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = agl
	a7R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a7S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a7T = m.Env.PyObject_SetItem(m, bx, a7R, a7S)
	a = m.M
	if a7T < agl {
		goto iX
	}
	agm = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < agm {
		goto iZ
	}
	agn = agm + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = agn
	if agn != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
iZ:
	vX = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ago = *(*int32)(unsafe.Add(a, uint32(vX)))
	if 1073741823 < ago {
		goto i0
	}
	agp = ago + -1
	*(*int32)(unsafe.Add(a, uint32(vX))) = agp
	if agp != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, vX)
	a = m.M
i0:
	agq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = agq
	vY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	agr = *(*int32)(unsafe.Add(a, uint32(vY)))
	if 1073741823 < agr {
		goto i1
	}
	ags = agr + -1
	*(*int32)(unsafe.Add(a, uint32(vY))) = ags
	if ags != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, vY)
	a = m.M
i1:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	e0 = m.G1
	a7U = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[553])))
	a7V = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[58])))
	a7W = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[1])))
	a7X = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[554])))
	vZ = Fn4113(m, e0+827000, a7U, a7V, a7W, a7X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = vZ
	if vZ != 0 {
		goto tR
	}
	h = agq
	i = 1768
	goto b
iX:
	amV = 0
	c = bx
	d = 1766
	e = amV
	f = amV
	g = vR
	goto a
tR:
	a7Y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vZ)
	a = m.M
	v0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a7Z = *(*int32)(unsafe.Add(a, uint32(v0)+4))
	a70 = m.G16
	a71 = m.G1
	agt = *(*int32)(unsafe.Add(a, uint32(a71)+uint32(_consts[555])))
	agu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a7Z != a70 {
		goto tS
	}
	a72 = m.Env.PyDict_SetItem(m, v0, agt, agu)
	a = m.M
	agv = a72
tT:
	e1 = 1
	if 0 <= agv {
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
	a73 = m.Env.PyObject_SetItem(m, v0, agt, agu)
	a = m.M
	agv = a73
	goto tT
tU:
	v2 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	agw = *(*int32)(unsafe.Add(a, uint32(v2)))
	if 1073741823 < agw {
		goto i2
	}
	agx = agw + -1
	*(*int32)(unsafe.Add(a, uint32(v2))) = agx
	if agx != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, v2)
	a = m.M
i2:
	agy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agy
	a74 = m.G1
	a75 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a76 = *(*int32)(unsafe.Add(a, uint32(a74)+uint32(_consts[555])))
	agz = m.Env.PyObject_GetItem(m, a75, a76)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agz
	if agz != 0 {
		goto tV
	}
	a77 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a78 = *(*int32)(unsafe.Add(a, uint32(a77)+uint32(_consts[555])))
	agA = Fn4103(m, a78)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agA
	if agA == 0 {
		h = agy
		i = 1775
		goto b
	}
tV:
	a79 = m.G1
	a8a = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8b = *(*int32)(unsafe.Add(a, uint32(a79)+uint32(_consts[298])))
	agB = m.Env.PyObject_GetItem(m, a8a, a8b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = agB
	if agB != 0 {
		goto tW
	}
	a8c = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a8d = *(*int32)(unsafe.Add(a, uint32(a8c)+uint32(_consts[298])))
	agC = Fn4103(m, a8d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = agC
	if agC == 0 {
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
	a8e = m.G1
	a8f = *(*int32)(unsafe.Add(a, uint32(a8e)+uint32(_consts[124])))
	cr = Fn4103(m, a8f)
	a = m.M
	if cr == 0 {
		J = v4
		K = e1
		goto j
	}
	agD = 0
	agE = Fn4116(m, cr, agD, agD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = agE
	if agE == 0 {
		r = cr
		s = v4
		t = e1
		goto e
	}
	agF = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < agF {
		goto i3
	}
	agG = agF + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = agG
	if agG != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
i3:
	gS = 0
	a8g = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a8h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a8j = m.Env.PyObject_SetItem(m, a8g, a8h, a8i)
	a = m.M
	if a8j < gS {
		c = gS
		d = v4
		e = gS
		f = gS
		g = e1
		goto a
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	agH = *(*int32)(unsafe.Add(a, uint32(v5)))
	if 1073741823 < agH {
		goto i4
	}
	agI = agH + -1
	*(*int32)(unsafe.Add(a, uint32(v5))) = agI
	if agI != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, v5)
	a = m.M
i4:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	v6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	agJ = *(*int32)(unsafe.Add(a, uint32(v6)))
	if 1073741823 < agJ {
		goto i5
	}
	agK = agJ + -1
	*(*int32)(unsafe.Add(a, uint32(v6))) = agK
	if agK != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, v6)
	a = m.M
i5:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	v7 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	agL = *(*int32)(unsafe.Add(a, uint32(v7)))
	if 1073741823 < agL {
		goto i6
	}
	agM = agL + -1
	*(*int32)(unsafe.Add(a, uint32(v7))) = agM
	if agM != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, v7)
	a = m.M
i6:
	agN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agN
	e2 = m.G1
	a8k = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[556])))
	a8l = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[58])))
	a8m = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[1])))
	a8n = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[557])))
	v8 = Fn4113(m, e2+827016, a8k, a8l, a8m, a8n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v8
	if v8 == 0 {
		h = agN
		i = 1777
		goto b
	}
	a8o = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v8)
	a = m.M
	v9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8p = *(*int32)(unsafe.Add(a, uint32(v9)+4))
	a8q = m.G16
	a8r = m.G1
	agO = *(*int32)(unsafe.Add(a, uint32(a8r)+uint32(_consts[558])))
	agP = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8p != a8q {
		goto tX
	}
	a8s = m.Env.PyDict_SetItem(m, v9, agO, agP)
	a = m.M
	agQ = a8s
tY:
	gT = 1
	if 0 <= agQ {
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
	a8t = m.Env.PyObject_SetItem(m, v9, agO, agP)
	a = m.M
	agQ = a8t
	goto tY
tZ:
	wb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	agR = *(*int32)(unsafe.Add(a, uint32(wb)))
	if 1073741823 < agR {
		goto i7
	}
	agS = agR + -1
	*(*int32)(unsafe.Add(a, uint32(wb))) = agS
	if agS != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, wb)
	a = m.M
i7:
	agT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agT
	a8u = m.G1
	a8v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8w = *(*int32)(unsafe.Add(a, uint32(a8u)+uint32(_consts[558])))
	agU = m.Env.PyObject_GetItem(m, a8v, a8w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agU
	if agU != 0 {
		goto t0
	}
	a8x = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a8y = *(*int32)(unsafe.Add(a, uint32(a8x)+uint32(_consts[558])))
	agV = Fn4103(m, a8y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = agV
	if agV == 0 {
		h = agT
		i = 1782
		goto b
	}
t0:
	a8z = m.G1
	a8A = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8B = *(*int32)(unsafe.Add(a, uint32(a8z)+uint32(_consts[298])))
	agW = m.Env.PyObject_GetItem(m, a8A, a8B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = agW
	if agW != 0 {
		goto t1
	}
	a8C = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a8D = *(*int32)(unsafe.Add(a, uint32(a8C)+uint32(_consts[298])))
	agX = Fn4103(m, a8D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = agX
	if agX == 0 {
		goto i8
	}
t1:
	a8E = m.G1
	a8F = *(*int32)(unsafe.Add(a, uint32(a8E)+uint32(_consts[132])))
	wc = Fn4103(m, a8F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wc
	if wc == 0 {
		goto i8
	}
	agY = 0
	cs = Fn4116(m, wc, agY, agY)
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
	agZ = *(*int32)(unsafe.Add(a, uint32(we)))
	if 1073741823 < agZ {
		goto i9
	}
	ag0 = agZ + -1
	*(*int32)(unsafe.Add(a, uint32(we))) = ag0
	if ag0 != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, we)
	a = m.M
i9:
	ag1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag1
	a8G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a8H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a8I = m.Env.PyObject_SetItem(m, a8G, cs, a8H)
	a = m.M
	if !(ag1 <= a8I) {
		ag2 = 0
		c = cs
		d = 1782
		e = ag2
		f = ag2
		g = gT
		goto a
	}
	wf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ag3 = *(*int32)(unsafe.Add(a, uint32(wf)))
	if 1073741823 < ag3 {
		goto ja
	}
	ag4 = ag3 + -1
	*(*int32)(unsafe.Add(a, uint32(wf))) = ag4
	if ag4 != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, wf)
	a = m.M
ja:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ag5 = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ag5 {
		goto jb
	}
	ag6 = ag5 + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ag6
	if ag6 != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
jb:
	wg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ag7 = *(*int32)(unsafe.Add(a, uint32(wg)))
	if 1073741823 < ag7 {
		goto jc
	}
	ag8 = ag7 + -1
	*(*int32)(unsafe.Add(a, uint32(wg))) = ag8
	if ag8 != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, wg)
	a = m.M
jc:
	ag9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag9
	e3 = m.G1
	a8J = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[559])))
	a8K = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[58])))
	a8L = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[1])))
	a8M = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[560])))
	wh = Fn4113(m, e3+827032, a8J, a8K, a8L, a8M)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wh
	if wh == 0 {
		h = ag9
		i = 1784
		goto b
	}
	a8N = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wh)
	a = m.M
	wi = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8O = *(*int32)(unsafe.Add(a, uint32(wi)+4))
	a8P = m.G16
	a8Q = m.G1
	aha = *(*int32)(unsafe.Add(a, uint32(a8Q)+uint32(_consts[561])))
	ahb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a8O != a8P {
		goto t3
	}
	a8R = m.Env.PyDict_SetItem(m, wi, aha, ahb)
	a = m.M
	ahc = a8R
t4:
	wj = 1
	if 0 <= ahc {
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
	a8S = m.Env.PyObject_SetItem(m, wi, aha, ahb)
	a = m.M
	ahc = a8S
	goto t4
t5:
	wl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ahd = *(*int32)(unsafe.Add(a, uint32(wl)))
	if 1073741823 < ahd {
		goto jd
	}
	ahe = ahd + -1
	*(*int32)(unsafe.Add(a, uint32(wl))) = ahe
	if ahe != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, wl)
	a = m.M
jd:
	ahf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahf
	a8T = m.G1
	a8U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a8V = *(*int32)(unsafe.Add(a, uint32(a8T)+uint32(_consts[561])))
	ahg = m.Env.PyObject_GetItem(m, a8U, a8V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahg
	if ahg != 0 {
		goto t6
	}
	a8W = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a8X = *(*int32)(unsafe.Add(a, uint32(a8W)+uint32(_consts[561])))
	ahh = Fn4103(m, a8X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahh
	if ahh == 0 {
		h = ahf
		i = 1789
		goto b
	}
t6:
	a8Y = m.G1
	a8Z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a80 = *(*int32)(unsafe.Add(a, uint32(a8Y)+uint32(_consts[298])))
	ahi = m.Env.PyObject_GetItem(m, a8Z, a80)
	a = m.M
	if ahi != 0 {
		by = ahi
		goto je
	}
	a81 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a82 = *(*int32)(unsafe.Add(a, uint32(a81)+uint32(_consts[298])))
	ahj = Fn4103(m, a82)
	a = m.M
	if ahj != 0 {
		by = ahj
		goto je
	}
	amT = 0
t7:
	amU = 0
	c = amT
	d = 1789
	e = amU
	f = amU
	g = wj
	goto a
je:
	a83 = m.G1
	a84 = *(*int32)(unsafe.Add(a, uint32(a83)+uint32(_consts[134])))
	wm = Fn4103(m, a84)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wm
	if wm == 0 {
		amT = by
		goto t7
	}
	wn = 0
	ahk = Fn4116(m, wm, wn, wn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ahk
	if ahk == wn {
		goto jf
	}
	wo = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahl = *(*int32)(unsafe.Add(a, uint32(wo)))
	if 1073741823 < ahl {
		goto jg
	}
	ahm = ahl + -1
	*(*int32)(unsafe.Add(a, uint32(wo))) = ahm
	if ahm != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, wo)
	a = m.M
jg:
	ahn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ahn
	a85 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a86 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a87 = m.Env.PyObject_SetItem(m, by, a85, a86)
	a = m.M
	if a87 < ahn {
		goto jf
	}
	aho = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < aho {
		goto jh
	}
	ahp = aho + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = ahp
	if ahp != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
jh:
	wp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ahq = *(*int32)(unsafe.Add(a, uint32(wp)))
	if 1073741823 < ahq {
		goto ji
	}
	ahr = ahq + -1
	*(*int32)(unsafe.Add(a, uint32(wp))) = ahr
	if ahr != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, wp)
	a = m.M
ji:
	ahs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ahs
	wq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aht = *(*int32)(unsafe.Add(a, uint32(wq)))
	if 1073741823 < aht {
		goto jj
	}
	ahu = aht + -1
	*(*int32)(unsafe.Add(a, uint32(wq))) = ahu
	if ahu != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, wq)
	a = m.M
jj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	e4 = m.G1
	a88 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[562])))
	a89 = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[58])))
	a9a = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[1])))
	a9b = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[563])))
	wr = Fn4113(m, e4+827048, a88, a89, a9a, a9b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wr
	if wr != 0 {
		goto t8
	}
	h = ahs
	i = 1791
	goto b
jf:
	amS = 0
	c = by
	d = 1789
	e = amS
	f = amS
	g = wj
	goto a
t8:
	a9c = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wr)
	a = m.M
	ws = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9d = *(*int32)(unsafe.Add(a, uint32(ws)+4))
	a9e = m.G16
	a9f = m.G1
	ahv = *(*int32)(unsafe.Add(a, uint32(a9f)+uint32(_consts[564])))
	ahw = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9d != a9e {
		goto t9
	}
	a9g = m.Env.PyDict_SetItem(m, ws, ahv, ahw)
	a = m.M
	ahx = a9g
ua:
	e5 = 1
	if 0 <= ahx {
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
	a9h = m.Env.PyObject_SetItem(m, ws, ahv, ahw)
	a = m.M
	ahx = a9h
	goto ua
ub:
	wu = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ahy = *(*int32)(unsafe.Add(a, uint32(wu)))
	if 1073741823 < ahy {
		goto jk
	}
	ahz = ahy + -1
	*(*int32)(unsafe.Add(a, uint32(wu))) = ahz
	if ahz != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, wu)
	a = m.M
jk:
	ahA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahA
	a9i = m.G1
	a9j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9k = *(*int32)(unsafe.Add(a, uint32(a9i)+uint32(_consts[564])))
	ahB = m.Env.PyObject_GetItem(m, a9j, a9k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahB
	if ahB != 0 {
		goto uc
	}
	a9l = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a9m = *(*int32)(unsafe.Add(a, uint32(a9l)+uint32(_consts[564])))
	ahC = Fn4103(m, a9m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahC
	if ahC == 0 {
		h = ahA
		i = 1796
		goto b
	}
uc:
	a9n = m.G1
	a9o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9p = *(*int32)(unsafe.Add(a, uint32(a9n)+uint32(_consts[298])))
	ahD = m.Env.PyObject_GetItem(m, a9o, a9p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ahD
	if ahD != 0 {
		goto ud
	}
	a9q = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a9r = *(*int32)(unsafe.Add(a, uint32(a9q)+uint32(_consts[298])))
	ahE = Fn4103(m, a9r)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ahE
	if ahE == 0 {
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
	a9s = m.G1
	a9t = *(*int32)(unsafe.Add(a, uint32(a9s)+uint32(_consts[136])))
	ct = Fn4103(m, a9t)
	a = m.M
	if ct == 0 {
		J = ww
		K = e5
		goto j
	}
	ahF = 0
	ahG = Fn4116(m, ct, ahF, ahF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ahG
	if ahG == 0 {
		r = ct
		s = ww
		t = e5
		goto e
	}
	ahH = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < ahH {
		goto jl
	}
	ahI = ahH + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = ahI
	if ahI != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
jl:
	gU = 0
	a9u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	a9v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a9x = m.Env.PyObject_SetItem(m, a9u, a9v, a9w)
	a = m.M
	if a9x < gU {
		c = gU
		d = ww
		e = gU
		f = gU
		g = e5
		goto a
	}
	wx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ahJ = *(*int32)(unsafe.Add(a, uint32(wx)))
	if 1073741823 < ahJ {
		goto jm
	}
	ahK = ahJ + -1
	*(*int32)(unsafe.Add(a, uint32(wx))) = ahK
	if ahK != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, wx)
	a = m.M
jm:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	wy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ahL = *(*int32)(unsafe.Add(a, uint32(wy)))
	if 1073741823 < ahL {
		goto jn
	}
	ahM = ahL + -1
	*(*int32)(unsafe.Add(a, uint32(wy))) = ahM
	if ahM != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, wy)
	a = m.M
jn:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	wz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ahN = *(*int32)(unsafe.Add(a, uint32(wz)))
	if 1073741823 < ahN {
		goto jo
	}
	ahO = ahN + -1
	*(*int32)(unsafe.Add(a, uint32(wz))) = ahO
	if ahO != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, wz)
	a = m.M
jo:
	ahP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahP
	e6 = m.G1
	a9y = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[565])))
	a9z = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[58])))
	a9A = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[1])))
	a9B = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[566])))
	wA = Fn4113(m, e6+827064, a9y, a9z, a9A, a9B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wA
	if wA == 0 {
		h = ahP
		i = 1798
		goto b
	}
	a9C = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wA)
	a = m.M
	wB = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9D = *(*int32)(unsafe.Add(a, uint32(wB)+4))
	a9E = m.G16
	a9F = m.G1
	ahQ = *(*int32)(unsafe.Add(a, uint32(a9F)+uint32(_consts[567])))
	ahR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a9D != a9E {
		goto ue
	}
	a9G = m.Env.PyDict_SetItem(m, wB, ahQ, ahR)
	a = m.M
	ahS = a9G
uf:
	gV = 1
	if 0 <= ahS {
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
	a9H = m.Env.PyObject_SetItem(m, wB, ahQ, ahR)
	a = m.M
	ahS = a9H
	goto uf
ug:
	wD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ahT = *(*int32)(unsafe.Add(a, uint32(wD)))
	if 1073741823 < ahT {
		goto jp
	}
	ahU = ahT + -1
	*(*int32)(unsafe.Add(a, uint32(wD))) = ahU
	if ahU != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, wD)
	a = m.M
jp:
	ahV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahV
	a9I = m.G1
	a9J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9K = *(*int32)(unsafe.Add(a, uint32(a9I)+uint32(_consts[567])))
	ahW = m.Env.PyObject_GetItem(m, a9J, a9K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahW
	if ahW != 0 {
		goto uh
	}
	a9L = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a9M = *(*int32)(unsafe.Add(a, uint32(a9L)+uint32(_consts[567])))
	ahX = Fn4103(m, a9M)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ahX
	if ahX == 0 {
		h = ahV
		i = 1801
		goto b
	}
uh:
	a9N = m.G1
	a9O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a9P = *(*int32)(unsafe.Add(a, uint32(a9N)+uint32(_consts[298])))
	ahY = m.Env.PyObject_GetItem(m, a9O, a9P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ahY
	if ahY != 0 {
		goto ui
	}
	a9Q = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	a9R = *(*int32)(unsafe.Add(a, uint32(a9Q)+uint32(_consts[298])))
	ahZ = Fn4103(m, a9R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ahZ
	if ahZ == 0 {
		goto jq
	}
ui:
	a9S = m.G1
	a9T = *(*int32)(unsafe.Add(a, uint32(a9S)+uint32(_consts[197])))
	wE = Fn4103(m, a9T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = wE
	if wE == 0 {
		goto jq
	}
	ah0 = 0
	cu = Fn4116(m, wE, ah0, ah0)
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
	ah1 = *(*int32)(unsafe.Add(a, uint32(wG)))
	if 1073741823 < ah1 {
		goto jr
	}
	ah2 = ah1 + -1
	*(*int32)(unsafe.Add(a, uint32(wG))) = ah2
	if ah2 != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, wG)
	a = m.M
jr:
	ah3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah3
	a9U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a9V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a9W = m.Env.PyObject_SetItem(m, a9U, cu, a9V)
	a = m.M
	if !(ah3 <= a9W) {
		ah4 = 0
		c = cu
		d = 1801
		e = ah4
		f = ah4
		g = gV
		goto a
	}
	wH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ah5 = *(*int32)(unsafe.Add(a, uint32(wH)))
	if 1073741823 < ah5 {
		goto js
	}
	ah6 = ah5 + -1
	*(*int32)(unsafe.Add(a, uint32(wH))) = ah6
	if ah6 != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, wH)
	a = m.M
js:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ah7 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ah7 {
		goto jt
	}
	ah8 = ah7 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = ah8
	if ah8 != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
jt:
	wI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ah9 = *(*int32)(unsafe.Add(a, uint32(wI)))
	if 1073741823 < ah9 {
		goto ju
	}
	aia = ah9 + -1
	*(*int32)(unsafe.Add(a, uint32(wI))) = aia
	if aia != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, wI)
	a = m.M
ju:
	aib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aib
	e7 = m.G1
	a9X = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[568])))
	a9Y = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[58])))
	a9Z = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[1])))
	a90 = *(*int32)(unsafe.Add(a, uint32(e7)+uint32(_consts[569])))
	wJ = Fn4113(m, e7+827080, a9X, a9Y, a9Z, a90)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wJ
	if wJ == 0 {
		h = aib
		i = 1803
		goto b
	}
	a91 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wJ)
	a = m.M
	wK = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a92 = *(*int32)(unsafe.Add(a, uint32(wK)+4))
	a93 = m.G16
	a94 = m.G1
	aic = *(*int32)(unsafe.Add(a, uint32(a94)+uint32(_consts[570])))
	aid = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a92 != a93 {
		goto uk
	}
	a95 = m.Env.PyDict_SetItem(m, wK, aic, aid)
	a = m.M
	aie = a95
ul:
	wL = 1
	if 0 <= aie {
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
	a96 = m.Env.PyObject_SetItem(m, wK, aic, aid)
	a = m.M
	aie = a96
	goto ul
um:
	wN = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aif = *(*int32)(unsafe.Add(a, uint32(wN)))
	if 1073741823 < aif {
		goto jv
	}
	aig = aif + -1
	*(*int32)(unsafe.Add(a, uint32(wN))) = aig
	if aig != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, wN)
	a = m.M
jv:
	aih = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aih
	a97 = m.G1
	a98 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	a99 = *(*int32)(unsafe.Add(a, uint32(a97)+uint32(_consts[570])))
	aii = m.Env.PyObject_GetItem(m, a98, a99)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aii
	if aii != 0 {
		goto un
	}
	baa = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bab = *(*int32)(unsafe.Add(a, uint32(baa)+uint32(_consts[570])))
	aij = Fn4103(m, bab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aij
	if aij == 0 {
		h = aih
		i = 1808
		goto b
	}
un:
	bac = m.G1
	bad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bae = *(*int32)(unsafe.Add(a, uint32(bac)+uint32(_consts[298])))
	aik = m.Env.PyObject_GetItem(m, bad, bae)
	a = m.M
	if aik != 0 {
		bz = aik
		goto jw
	}
	baf = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bag = *(*int32)(unsafe.Add(a, uint32(baf)+uint32(_consts[298])))
	ail = Fn4103(m, bag)
	a = m.M
	if ail != 0 {
		bz = ail
		goto jw
	}
	amQ = 0
uo:
	amR = 0
	c = amQ
	d = 1808
	e = amR
	f = amR
	g = wL
	goto a
jw:
	bah = m.G1
	bai = *(*int32)(unsafe.Add(a, uint32(bah)+uint32(_consts[106])))
	wO = Fn4103(m, bai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = wO
	if wO == 0 {
		amQ = bz
		goto uo
	}
	wP = 0
	aim = Fn4116(m, wO, wP, wP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aim
	if aim == wP {
		goto jx
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ain = *(*int32)(unsafe.Add(a, uint32(wQ)))
	if 1073741823 < ain {
		goto jy
	}
	aio = ain + -1
	*(*int32)(unsafe.Add(a, uint32(wQ))) = aio
	if aio != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, wQ)
	a = m.M
jy:
	aip = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aip
	baj = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bal = m.Env.PyObject_SetItem(m, bz, baj, bak)
	a = m.M
	if bal < aip {
		goto jx
	}
	aiq = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < aiq {
		goto jz
	}
	air = aiq + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = air
	if air != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
jz:
	wR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ais = *(*int32)(unsafe.Add(a, uint32(wR)))
	if 1073741823 < ais {
		goto jA
	}
	ait = ais + -1
	*(*int32)(unsafe.Add(a, uint32(wR))) = ait
	if ait != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, wR)
	a = m.M
jA:
	aiu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aiu
	wS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aiv = *(*int32)(unsafe.Add(a, uint32(wS)))
	if 1073741823 < aiv {
		goto jB
	}
	aiw = aiv + -1
	*(*int32)(unsafe.Add(a, uint32(wS))) = aiw
	if aiw != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, wS)
	a = m.M
jB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	e8 = m.G1
	bam = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[571])))
	ban = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[58])))
	bao = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[1])))
	bap = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[572])))
	wT = Fn4113(m, e8+827096, bam, ban, bao, bap)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = wT
	if wT != 0 {
		goto up
	}
	h = aiu
	i = 1810
	goto b
jx:
	amP = 0
	c = bz
	d = 1808
	e = amP
	f = amP
	g = wL
	goto a
up:
	baq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, wT)
	a = m.M
	wU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bar = *(*int32)(unsafe.Add(a, uint32(wU)+4))
	bas = m.G16
	bat = m.G1
	aix = *(*int32)(unsafe.Add(a, uint32(bat)+uint32(_consts[573])))
	aiy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bar != bas {
		goto uq
	}
	bau = m.Env.PyDict_SetItem(m, wU, aix, aiy)
	a = m.M
	aiz = bau
ur:
	e9 = 1
	if 0 <= aiz {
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
	bav = m.Env.PyObject_SetItem(m, wU, aix, aiy)
	a = m.M
	aiz = bav
	goto ur
us:
	wW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aiA = *(*int32)(unsafe.Add(a, uint32(wW)))
	if 1073741823 < aiA {
		goto jC
	}
	aiB = aiA + -1
	*(*int32)(unsafe.Add(a, uint32(wW))) = aiB
	if aiB != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, wW)
	a = m.M
jC:
	aiC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aiC
	baw = m.G1
	bax = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bay = *(*int32)(unsafe.Add(a, uint32(baw)+uint32(_consts[573])))
	aiD = m.Env.PyObject_GetItem(m, bax, bay)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aiD
	if aiD != 0 {
		goto ut
	}
	baz = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	baA = *(*int32)(unsafe.Add(a, uint32(baz)+uint32(_consts[573])))
	aiE = Fn4103(m, baA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aiE
	if aiE == 0 {
		h = aiC
		i = 1826
		goto b
	}
ut:
	baB = m.G1
	baC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	baD = *(*int32)(unsafe.Add(a, uint32(baB)+uint32(_consts[298])))
	aiF = m.Env.PyObject_GetItem(m, baC, baD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aiF
	if aiF != 0 {
		goto uu
	}
	baE = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	baF = *(*int32)(unsafe.Add(a, uint32(baE)+uint32(_consts[298])))
	aiG = Fn4103(m, baF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aiG
	if aiG == 0 {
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
	baG = m.G1
	baH = *(*int32)(unsafe.Add(a, uint32(baG)+uint32(_consts[116])))
	cv = Fn4103(m, baH)
	a = m.M
	if cv == 0 {
		J = wY
		K = e9
		goto j
	}
	aiH = 0
	aiI = Fn4116(m, cv, aiH, aiH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aiI
	if aiI == 0 {
		r = cv
		s = wY
		t = e9
		goto e
	}
	aiJ = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aiJ {
		goto jD
	}
	aiK = aiJ + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = aiK
	if aiK != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
jD:
	gW = 0
	baI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	baJ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	baK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	baL = m.Env.PyObject_SetItem(m, baI, baJ, baK)
	a = m.M
	if baL < gW {
		c = gW
		d = wY
		e = gW
		f = gW
		g = e9
		goto a
	}
	wZ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aiL = *(*int32)(unsafe.Add(a, uint32(wZ)))
	if 1073741823 < aiL {
		goto jE
	}
	aiM = aiL + -1
	*(*int32)(unsafe.Add(a, uint32(wZ))) = aiM
	if aiM != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, wZ)
	a = m.M
jE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	w0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aiN = *(*int32)(unsafe.Add(a, uint32(w0)))
	if 1073741823 < aiN {
		goto jF
	}
	aiO = aiN + -1
	*(*int32)(unsafe.Add(a, uint32(w0))) = aiO
	if aiO != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, w0)
	a = m.M
jF:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	w1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aiP = *(*int32)(unsafe.Add(a, uint32(w1)))
	if 1073741823 < aiP {
		goto jG
	}
	aiQ = aiP + -1
	*(*int32)(unsafe.Add(a, uint32(w1))) = aiQ
	if aiQ != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, w1)
	a = m.M
jG:
	aiR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aiR
	fa = m.G1
	baM = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[574])))
	baN = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[58])))
	baO = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[1])))
	baP = *(*int32)(unsafe.Add(a, uint32(fa)+uint32(_consts[575])))
	w2 = Fn4113(m, fa+827112, baM, baN, baO, baP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w2
	if w2 == 0 {
		h = aiR
		i = 1828
		goto b
	}
	baQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w2)
	a = m.M
	w3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	baR = *(*int32)(unsafe.Add(a, uint32(w3)+4))
	baS = m.G16
	baT = m.G1
	aiS = *(*int32)(unsafe.Add(a, uint32(baT)+uint32(_consts[576])))
	aiT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if baR != baS {
		goto uv
	}
	baU = m.Env.PyDict_SetItem(m, w3, aiS, aiT)
	a = m.M
	aiU = baU
uw:
	gX = 1
	if 0 <= aiU {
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
	baV = m.Env.PyObject_SetItem(m, w3, aiS, aiT)
	a = m.M
	aiU = baV
	goto uw
ux:
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aiV = *(*int32)(unsafe.Add(a, uint32(w5)))
	if 1073741823 < aiV {
		goto jH
	}
	aiW = aiV + -1
	*(*int32)(unsafe.Add(a, uint32(w5))) = aiW
	if aiW != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, w5)
	a = m.M
jH:
	aiX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aiX
	baW = m.G1
	baX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	baY = *(*int32)(unsafe.Add(a, uint32(baW)+uint32(_consts[576])))
	aiY = m.Env.PyObject_GetItem(m, baX, baY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aiY
	if aiY != 0 {
		goto uy
	}
	baZ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	ba0 = *(*int32)(unsafe.Add(a, uint32(baZ)+uint32(_consts[576])))
	aiZ = Fn4103(m, ba0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aiZ
	if aiZ == 0 {
		h = aiX
		i = 1834
		goto b
	}
uy:
	ba1 = m.G1
	ba2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ba3 = *(*int32)(unsafe.Add(a, uint32(ba1)+uint32(_consts[298])))
	ai0 = m.Env.PyObject_GetItem(m, ba2, ba3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai0
	if ai0 != 0 {
		goto uz
	}
	ba4 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	ba5 = *(*int32)(unsafe.Add(a, uint32(ba4)+uint32(_consts[298])))
	ai1 = Fn4103(m, ba5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai1
	if ai1 == 0 {
		goto jI
	}
uz:
	ba6 = m.G1
	ba7 = *(*int32)(unsafe.Add(a, uint32(ba6)+uint32(_consts[138])))
	w6 = Fn4103(m, ba7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w6
	if w6 == 0 {
		goto jI
	}
	ai2 = 0
	cw = Fn4116(m, w6, ai2, ai2)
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
	ai3 = *(*int32)(unsafe.Add(a, uint32(w8)))
	if 1073741823 < ai3 {
		goto jJ
	}
	ai4 = ai3 + -1
	*(*int32)(unsafe.Add(a, uint32(w8))) = ai4
	if ai4 != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, w8)
	a = m.M
jJ:
	ai5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai5
	ba8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ba9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bba = m.Env.PyObject_SetItem(m, ba8, cw, ba9)
	a = m.M
	if !(ai5 <= bba) {
		ai6 = 0
		c = cw
		d = 1834
		e = ai6
		f = ai6
		g = gX
		goto a
	}
	w9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai7 = *(*int32)(unsafe.Add(a, uint32(w9)))
	if 1073741823 < ai7 {
		goto jK
	}
	ai8 = ai7 + -1
	*(*int32)(unsafe.Add(a, uint32(w9))) = ai8
	if ai8 != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, w9)
	a = m.M
jK:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	ai9 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ai9 {
		goto jL
	}
	aja = ai9 + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = aja
	if aja != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
jL:
	xa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ajb = *(*int32)(unsafe.Add(a, uint32(xa)))
	if 1073741823 < ajb {
		goto jM
	}
	ajc = ajb + -1
	*(*int32)(unsafe.Add(a, uint32(xa))) = ajc
	if ajc != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, xa)
	a = m.M
jM:
	ajd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ajd
	fb = m.G1
	bbb = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[577])))
	bbc = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[58])))
	bbd = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[1])))
	bbe = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[578])))
	xb = Fn4113(m, fb+827128, bbb, bbc, bbd, bbe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = xb
	if xb == 0 {
		h = ajd
		i = 1836
		goto b
	}
	bbf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xb)
	a = m.M
	xc = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bbg = *(*int32)(unsafe.Add(a, uint32(xc)+4))
	bbh = m.G16
	bbi = m.G1
	aje = *(*int32)(unsafe.Add(a, uint32(bbi)+uint32(_consts[579])))
	ajf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bbg != bbh {
		goto uB
	}
	bbj = m.Env.PyDict_SetItem(m, xc, aje, ajf)
	a = m.M
	ajg = bbj
uC:
	xd = 1
	if 0 <= ajg {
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
	bbk = m.Env.PyObject_SetItem(m, xc, aje, ajf)
	a = m.M
	ajg = bbk
	goto uC
uD:
	xf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ajh = *(*int32)(unsafe.Add(a, uint32(xf)))
	if 1073741823 < ajh {
		goto jN
	}
	aji = ajh + -1
	*(*int32)(unsafe.Add(a, uint32(xf))) = aji
	if aji != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, xf)
	a = m.M
jN:
	ajj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ajj
	bbl = m.G1
	bbm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bbn = *(*int32)(unsafe.Add(a, uint32(bbl)+uint32(_consts[579])))
	ajk = m.Env.PyObject_GetItem(m, bbm, bbn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ajk
	if ajk != 0 {
		goto uE
	}
	bbo = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bbp = *(*int32)(unsafe.Add(a, uint32(bbo)+uint32(_consts[579])))
	ajl = Fn4103(m, bbp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ajl
	if ajl == 0 {
		h = ajj
		i = 1841
		goto b
	}
uE:
	bbq = m.G1
	bbr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bbs = *(*int32)(unsafe.Add(a, uint32(bbq)+uint32(_consts[298])))
	ajm = m.Env.PyObject_GetItem(m, bbr, bbs)
	a = m.M
	if ajm != 0 {
		aM = ajm
		goto jO
	}
	bbt = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bbu = *(*int32)(unsafe.Add(a, uint32(bbt)+uint32(_consts[298])))
	ajn = Fn4103(m, bbu)
	a = m.M
	if ajn != 0 {
		aM = ajn
		goto jO
	}
	yO = 0
jP:
	amO = 0
	c = yO
	d = 1841
	e = amO
	f = amO
	g = xd
	goto a
jO:
	bbv = m.G1
	bbw = *(*int32)(unsafe.Add(a, uint32(bbv)+uint32(_consts[144])))
	xg = Fn4103(m, bbw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xg
	if xg == 0 {
		yO = aM
		goto jP
	}
	ajo = 0
	ajp = Fn4116(m, xg, ajo, ajo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ajp
	if ajp == 0 {
		ajq = 0
		c = aM
		d = 1841
		e = ajq
		f = ajq
		g = xd
		goto a
	}
	xh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajr = *(*int32)(unsafe.Add(a, uint32(xh)))
	if 1073741823 < ajr {
		goto jQ
	}
	ajs = ajr + -1
	*(*int32)(unsafe.Add(a, uint32(xh))) = ajs
	if ajs != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, xh)
	a = m.M
jQ:
	ajt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ajt
	bbx = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bby = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bbz = m.Env.PyObject_SetItem(m, aM, bbx, bby)
	a = m.M
	if !(ajt <= bbz) {
		yO = aM
		goto jP
	}
	aju = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aju {
		goto jR
	}
	ajv = aju + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = ajv
	if ajv != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
jR:
	xi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ajw = *(*int32)(unsafe.Add(a, uint32(xi)))
	if 1073741823 < ajw {
		goto jS
	}
	ajx = ajw + -1
	*(*int32)(unsafe.Add(a, uint32(xi))) = ajx
	if ajx != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, xi)
	a = m.M
jS:
	ajy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ajy
	xj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ajz = *(*int32)(unsafe.Add(a, uint32(xj)))
	if 1073741823 < ajz {
		goto jT
	}
	ajA = ajz + -1
	*(*int32)(unsafe.Add(a, uint32(xj))) = ajA
	if ajA != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, xj)
	a = m.M
jT:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fc = m.G1
	bbA = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[580])))
	bbB = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[58])))
	bbC = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[1])))
	bbD = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[581])))
	xk = Fn4113(m, fc+827144, bbA, bbB, bbC, bbD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = xk
	if xk == 0 {
		h = ajy
		i = 1843
		goto b
	}
	bbE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xk)
	a = m.M
	xl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bbF = *(*int32)(unsafe.Add(a, uint32(xl)+4))
	bbG = m.G16
	bbH = m.G1
	ajB = *(*int32)(unsafe.Add(a, uint32(bbH)+uint32(_consts[582])))
	ajC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bbF != bbG {
		goto uF
	}
	bbI = m.Env.PyDict_SetItem(m, xl, ajB, ajC)
	a = m.M
	ajD = bbI
uG:
	fd = 1
	if 0 <= ajD {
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
	bbJ = m.Env.PyObject_SetItem(m, xl, ajB, ajC)
	a = m.M
	ajD = bbJ
	goto uG
uH:
	xn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ajE = *(*int32)(unsafe.Add(a, uint32(xn)))
	if 1073741823 < ajE {
		goto jU
	}
	ajF = ajE + -1
	*(*int32)(unsafe.Add(a, uint32(xn))) = ajF
	if ajF != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, xn)
	a = m.M
jU:
	ajG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ajG
	bbK = m.G1
	bbL = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bbM = *(*int32)(unsafe.Add(a, uint32(bbK)+uint32(_consts[582])))
	ajH = m.Env.PyObject_GetItem(m, bbL, bbM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ajH
	if ajH != 0 {
		goto uI
	}
	bbN = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bbO = *(*int32)(unsafe.Add(a, uint32(bbN)+uint32(_consts[582])))
	ajI = Fn4103(m, bbO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ajI
	if ajI == 0 {
		h = ajG
		i = 1852
		goto b
	}
uI:
	bbP = m.G1
	bbQ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bbR = *(*int32)(unsafe.Add(a, uint32(bbP)+uint32(_consts[298])))
	ajJ = m.Env.PyObject_GetItem(m, bbQ, bbR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ajJ
	if ajJ != 0 {
		goto uJ
	}
	bbS = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bbT = *(*int32)(unsafe.Add(a, uint32(bbS)+uint32(_consts[298])))
	ajK = Fn4103(m, bbT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ajK
	if ajK == 0 {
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
	bbU = m.G1
	bbV = *(*int32)(unsafe.Add(a, uint32(bbU)+uint32(_consts[189])))
	cx = Fn4103(m, bbV)
	a = m.M
	if cx == 0 {
		J = xp
		K = fd
		goto j
	}
	ajL = 0
	ajM = Fn4116(m, cx, ajL, ajL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ajM
	if ajM == 0 {
		hj = cx
		hk = xp
		hl = fd
		goto w
	}
	ajN = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ajN {
		goto jV
	}
	ajO = ajN + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = ajO
	if ajO != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
jV:
	gY = 0
	bbW = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bbX = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bbY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bbZ = m.Env.PyObject_SetItem(m, bbW, bbX, bbY)
	a = m.M
	if bbZ < gY {
		c = gY
		d = xp
		e = gY
		f = gY
		g = fd
		goto a
	}
	xq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ajP = *(*int32)(unsafe.Add(a, uint32(xq)))
	if 1073741823 < ajP {
		goto jW
	}
	ajQ = ajP + -1
	*(*int32)(unsafe.Add(a, uint32(xq))) = ajQ
	if ajQ != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, xq)
	a = m.M
jW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	xr = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ajR = *(*int32)(unsafe.Add(a, uint32(xr)))
	if 1073741823 < ajR {
		goto jX
	}
	ajS = ajR + -1
	*(*int32)(unsafe.Add(a, uint32(xr))) = ajS
	if ajS != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, xr)
	a = m.M
jX:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	xs = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ajT = *(*int32)(unsafe.Add(a, uint32(xs)))
	if 1073741823 < ajT {
		goto jY
	}
	ajU = ajT + -1
	*(*int32)(unsafe.Add(a, uint32(xs))) = ajU
	if ajU != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, xs)
	a = m.M
jY:
	ajV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ajV
	fe = m.G1
	bb0 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[583])))
	bb1 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[58])))
	bb2 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[1])))
	bb3 = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[584])))
	xt = Fn4113(m, fe+827160, bb0, bb1, bb2, bb3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = xt
	if xt == 0 {
		h = ajV
		i = 1854
		goto b
	}
	bb4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xt)
	a = m.M
	xu = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bb5 = *(*int32)(unsafe.Add(a, uint32(xu)+4))
	bb6 = m.G16
	bb7 = m.G1
	ajW = *(*int32)(unsafe.Add(a, uint32(bb7)+uint32(_consts[585])))
	ajX = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb5 != bb6 {
		goto uK
	}
	bb8 = m.Env.PyDict_SetItem(m, xu, ajW, ajX)
	a = m.M
	ajY = bb8
uL:
	xv = 1
	if 0 <= ajY {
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
	bb9 = m.Env.PyObject_SetItem(m, xu, ajW, ajX)
	a = m.M
	ajY = bb9
	goto uL
uM:
	xx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ajZ = *(*int32)(unsafe.Add(a, uint32(xx)))
	if 1073741823 < ajZ {
		goto jZ
	}
	aj0 = ajZ + -1
	*(*int32)(unsafe.Add(a, uint32(xx))) = aj0
	if aj0 != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, xx)
	a = m.M
jZ:
	aj1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj1
	bca = m.G1
	bcb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bcc = *(*int32)(unsafe.Add(a, uint32(bca)+uint32(_consts[585])))
	aj2 = m.Env.PyObject_GetItem(m, bcb, bcc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj2
	if aj2 != 0 {
		goto uN
	}
	bcd = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bce = *(*int32)(unsafe.Add(a, uint32(bcd)+uint32(_consts[585])))
	aj3 = Fn4103(m, bce)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj3
	if aj3 == 0 {
		h = aj1
		i = 1876
		goto b
	}
uN:
	bcf = m.G1
	bcg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bch = *(*int32)(unsafe.Add(a, uint32(bcf)+uint32(_consts[298])))
	aj4 = m.Env.PyObject_GetItem(m, bcg, bch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj4
	if aj4 != 0 {
		goto uO
	}
	bci = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bcj = *(*int32)(unsafe.Add(a, uint32(bci)+uint32(_consts[298])))
	aj5 = Fn4103(m, bcj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj5
	if aj5 == 0 {
		goto j0
	}
uO:
	bck = m.G1
	bcl = *(*int32)(unsafe.Add(a, uint32(bck)+uint32(_consts[108])))
	xy = Fn4103(m, bcl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xy
	if xy == 0 {
		goto j0
	}
	aj6 = 0
	cy = Fn4116(m, xy, aj6, aj6)
	a = m.M
	if cy != 0 {
		goto uP
	}
	amM = 0
uQ:
	amN = 0
	c = amM
	d = 1876
	e = amN
	f = amN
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
	aj7 = *(*int32)(unsafe.Add(a, uint32(xz)))
	if 1073741823 < aj7 {
		goto j1
	}
	aj8 = aj7 + -1
	*(*int32)(unsafe.Add(a, uint32(xz))) = aj8
	if aj8 != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, xz)
	a = m.M
j1:
	aj9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj9
	bcm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bcn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bco = m.Env.PyObject_SetItem(m, bcm, cy, bcn)
	a = m.M
	if !(aj9 <= bco) {
		amM = cy
		goto uQ
	}
	xA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aka = *(*int32)(unsafe.Add(a, uint32(xA)))
	if 1073741823 < aka {
		goto j2
	}
	akb = aka + -1
	*(*int32)(unsafe.Add(a, uint32(xA))) = akb
	if akb != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, xA)
	a = m.M
j2:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	akc = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < akc {
		goto j3
	}
	akd = akc + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = akd
	if akd != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
j3:
	xB = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ake = *(*int32)(unsafe.Add(a, uint32(xB)))
	if 1073741823 < ake {
		goto j4
	}
	akf = ake + -1
	*(*int32)(unsafe.Add(a, uint32(xB))) = akf
	if akf != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, xB)
	a = m.M
j4:
	akg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = akg
	ff = m.G1
	bcp = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[586])))
	bcq = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[58])))
	bcr = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[1])))
	bcs = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[587])))
	xC = Fn4113(m, ff+827176, bcp, bcq, bcr, bcs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = xC
	if xC == 0 {
		h = akg
		i = 1878
		goto b
	}
	bct = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xC)
	a = m.M
	xD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bcu = *(*int32)(unsafe.Add(a, uint32(xD)+4))
	bcv = m.G16
	bcw = m.G1
	akh = *(*int32)(unsafe.Add(a, uint32(bcw)+uint32(_consts[588])))
	aki = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bcu != bcv {
		goto uR
	}
	bcx = m.Env.PyDict_SetItem(m, xD, akh, aki)
	a = m.M
	akj = bcx
uS:
	akk = 1
	if 0 <= akj {
		goto uT
	}
	xE = 0
	c = xE
	d = 1878
	e = xE
	f = xE
	g = akk
	goto a
uR:
	bcy = m.Env.PyObject_SetItem(m, xD, akh, aki)
	a = m.M
	akj = bcy
	goto uS
uT:
	xF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	akl = *(*int32)(unsafe.Add(a, uint32(xF)))
	if 1073741823 < akl {
		goto j5
	}
	akm = akl + -1
	*(*int32)(unsafe.Add(a, uint32(xF))) = akm
	if akm != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, xF)
	a = m.M
j5:
	akn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = akn
	bcz = m.G1
	bcA = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bcB = *(*int32)(unsafe.Add(a, uint32(bcz)+uint32(_consts[588])))
	ako = m.Env.PyObject_GetItem(m, bcA, bcB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ako
	if ako != 0 {
		goto uU
	}
	bcC = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bcD = *(*int32)(unsafe.Add(a, uint32(bcC)+uint32(_consts[588])))
	akp = Fn4103(m, bcD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = akp
	if akp == 0 {
		h = akn
		i = 1882
		goto b
	}
uU:
	bcE = m.G1
	bcF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bcG = *(*int32)(unsafe.Add(a, uint32(bcE)+uint32(_consts[298])))
	akq = m.Env.PyObject_GetItem(m, bcF, bcG)
	a = m.M
	if akq != 0 {
		bA = akq
		goto j6
	}
	bcH = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bcI = *(*int32)(unsafe.Add(a, uint32(bcH)+uint32(_consts[298])))
	akr = Fn4103(m, bcI)
	a = m.M
	if akr != 0 {
		bA = akr
		goto j6
	}
	yM = 0
j7:
	amL = 0
	c = yM
	d = 1882
	e = amL
	f = amL
	g = akk
	goto a
j6:
	bcJ = m.G1
	bcK = *(*int32)(unsafe.Add(a, uint32(bcJ)+uint32(_consts[66])))
	xG = Fn4103(m, bcK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = xG
	if xG == 0 {
		yM = bA
		goto j7
	}
	xH = 0
	aks = Fn4116(m, xG, xH, xH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aks
	if aks == xH {
		goto j8
	}
	xI = *(*int32)(unsafe.Add(a, uint32(b)+56))
	akt = *(*int32)(unsafe.Add(a, uint32(xI)))
	if 1073741823 < akt {
		goto j9
	}
	aku = akt + -1
	*(*int32)(unsafe.Add(a, uint32(xI))) = aku
	if aku != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, xI)
	a = m.M
j9:
	akv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = akv
	bcL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bcM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bcN = m.Env.PyObject_SetItem(m, bA, bcL, bcM)
	a = m.M
	if bcN < akv {
		goto j8
	}
	akw = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < akw {
		goto ka
	}
	akx = akw + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = akx
	if akx != 0 {
		goto ka
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
ka:
	xJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aky = *(*int32)(unsafe.Add(a, uint32(xJ)))
	if 1073741823 < aky {
		goto kb
	}
	akz = aky + -1
	*(*int32)(unsafe.Add(a, uint32(xJ))) = akz
	if akz != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, xJ)
	a = m.M
kb:
	akA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = akA
	xK = *(*int32)(unsafe.Add(a, uint32(b)+72))
	akB = *(*int32)(unsafe.Add(a, uint32(xK)))
	if 1073741823 < akB {
		goto kc
	}
	akC = akB + -1
	*(*int32)(unsafe.Add(a, uint32(xK))) = akC
	if akC != 0 {
		goto kc
	}
	m.Env.X_Py_Dealloc(m, xK)
	a = m.M
kc:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	fg = m.G1
	bcO = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[589])))
	bcP = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[58])))
	bcQ = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[1])))
	bcR = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[590])))
	xL = Fn4113(m, fg+827192, bcO, bcP, bcQ, bcR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = xL
	if xL != 0 {
		goto uV
	}
	h = akA
	i = 1884
	goto b
j8:
	yM = bA
	goto j7
uV:
	bcS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xL)
	a = m.M
	xM = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bcT = *(*int32)(unsafe.Add(a, uint32(xM)+4))
	bcU = m.G16
	bcV = m.G1
	akD = *(*int32)(unsafe.Add(a, uint32(bcV)+uint32(_consts[591])))
	akE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bcT != bcU {
		goto uW
	}
	bcW = m.Env.PyDict_SetItem(m, xM, akD, akE)
	a = m.M
	akF = bcW
uX:
	fh = 1
	if 0 <= akF {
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
	bcX = m.Env.PyObject_SetItem(m, xM, akD, akE)
	a = m.M
	akF = bcX
	goto uX
uY:
	xO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	akG = *(*int32)(unsafe.Add(a, uint32(xO)))
	if 1073741823 < akG {
		goto kd
	}
	akH = akG + -1
	*(*int32)(unsafe.Add(a, uint32(xO))) = akH
	if akH != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, xO)
	a = m.M
kd:
	akI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = akI
	bcY = m.G1
	bcZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bc0 = *(*int32)(unsafe.Add(a, uint32(bcY)+uint32(_consts[591])))
	akJ = m.Env.PyObject_GetItem(m, bcZ, bc0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = akJ
	if akJ != 0 {
		goto ke
	}
	bc1 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bc2 = *(*int32)(unsafe.Add(a, uint32(bc1)+uint32(_consts[591])))
	akK = Fn4103(m, bc2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = akK
	if akK != 0 {
		goto ke
	}
	cD = akI
	cE = 1887
u:
	amK = 0
	W = amK
	X = amK
	bD = 1
	Y = cD
	bE = cE
	goto q
ke:
	bc3 = m.G1
	bc4 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bc5 = *(*int32)(unsafe.Add(a, uint32(bc3)+uint32(_consts[298])))
	akL = m.Env.PyObject_GetItem(m, bc4, bc5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = akL
	if akL != 0 {
		goto uZ
	}
	bc6 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	bc7 = *(*int32)(unsafe.Add(a, uint32(bc6)+uint32(_consts[298])))
	akM = Fn4103(m, bc7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = akM
	if akM == 0 {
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
	bc8 = m.G1
	bc9 = *(*int32)(unsafe.Add(a, uint32(bc8)+uint32(_consts[68])))
	cz = Fn4103(m, bc9)
	a = m.M
	if cz == 0 {
		J = xQ
		K = fh
		goto j
	}
	akN = 0
	akO = Fn4116(m, cz, akN, akN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = akO
	if akO == 0 {
		hj = cz
		hk = xQ
		hl = fh
		goto w
	}
	akP = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < akP {
		goto kf
	}
	akQ = akP + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = akQ
	if akQ != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
kf:
	gZ = 0
	bda = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bdb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bdc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bdd = m.Env.PyObject_SetItem(m, bda, bdb, bdc)
	a = m.M
	if bdd < gZ {
		c = gZ
		d = xQ
		e = gZ
		f = gZ
		g = fh
		goto a
	}
	xR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	akR = *(*int32)(unsafe.Add(a, uint32(xR)))
	if 1073741823 < akR {
		goto kg
	}
	akS = akR + -1
	*(*int32)(unsafe.Add(a, uint32(xR))) = akS
	if akS != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, xR)
	a = m.M
kg:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	xS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	akT = *(*int32)(unsafe.Add(a, uint32(xS)))
	if 1073741823 < akT {
		goto kh
	}
	akU = akT + -1
	*(*int32)(unsafe.Add(a, uint32(xS))) = akU
	if akU != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, xS)
	a = m.M
kh:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	xT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	akV = *(*int32)(unsafe.Add(a, uint32(xT)))
	if 1073741823 < akV {
		goto ki
	}
	akW = akV + -1
	*(*int32)(unsafe.Add(a, uint32(xT))) = akW
	if akW != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, xT)
	a = m.M
ki:
	akX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = akX
	akY = m.G1
	bde = *(*int32)(unsafe.Add(a, uint32(akY)+uint32(_consts[361])))
	bdf = *(*int32)(unsafe.Add(a, uint32(akY)+uint32(_consts[4])))
	bdg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bdh = m.G8
	xU = Fn4112(m, bdh, bde, bdf, bdg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = xU
	if xU == 0 {
		cD = akX
		cE = 1270
		goto u
	}
	bdi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, xU)
	a = m.M
	g0 = 1
	akZ = m.G1
	bdj = *(*int32)(unsafe.Add(a, uint32(akZ)+uint32(_consts[1])))
	bdk = *(*int32)(unsafe.Add(a, uint32(akZ)+uint32(_consts[361])))
	bdl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bdm = m.Env.PyDict_SetItem(m, bdj, bdk, bdl)
	a = m.M
	if !(0 <= bdm) {
		xV = 0
		c = xV
		d = 1270
		e = xV
		f = xV
		g = g0
		goto a
	}
	xW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ak0 = *(*int32)(unsafe.Add(a, uint32(xW)))
	if 1073741823 < ak0 {
		goto kj
	}
	ak1 = ak0 + -1
	*(*int32)(unsafe.Add(a, uint32(xW))) = ak1
	if ak1 != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, xW)
	a = m.M
kj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	xX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ak2 = *(*int32)(unsafe.Add(a, uint32(xX)))
	if 1073741823 < ak2 {
		goto kk
	}
	ak3 = ak2 + -1
	*(*int32)(unsafe.Add(a, uint32(xX))) = ak3
	if ak3 != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, xX)
	a = m.M
kk:
	ak4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak4
	xY = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = xY
	xZ = 1892
	if xY == ak4 {
		x = xZ
		y = g0
		goto g
	}
	bdn = m.G1
	bdo = *(*int32)(unsafe.Add(a, uint32(bdn)+uint32(_consts[265])))
	bdp = m.G18
	bdq = m.Env.PyDict_SetItem(m, xY, bdo, bdp)
	a = m.M
	if bdq < 0 {
		x = xZ
		y = g0
		goto g
	}
	bdr = m.G1
	g1 = 0
	bds = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bdt = *(*int32)(unsafe.Add(a, uint32(bdr)+uint32(_consts[266])))
	bdu = m.G5
	bdv = m.Env.PyDict_SetItem(m, bds, bdt, bdu)
	a = m.M
	if bdv < g1 {
		c = g1
		d = xZ
		e = g1
		f = g1
		g = g0
		goto a
	}
	fi = m.G1
	bdw = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[592])))
	bdx = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[58])))
	bdy = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[1])))
	bdz = *(*int32)(unsafe.Add(a, uint32(fi)+uint32(_consts[593])))
	x0 = Fn4113(m, fi+827208, bdw, bdx, bdy, bdz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x0
	if x0 == 0 {
		cD = 0
		cE = 1892
		goto u
	}
	bdA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x0)
	a = m.M
	bdB = m.G1
	ak5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	x1 = *(*int32)(unsafe.Add(a, uint32(bdB)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(ak5)+64)) = x1
	ak6 = *(*int32)(unsafe.Add(a, uint32(x1)))
	if 1073741823 < ak6 {
		ak7 = ak5
		goto u0
	}
	*(*int32)(unsafe.Add(a, uint32(x1))) = ak6 + 1
	bdC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ak7 = bdC
u0:
	x2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ak7)+68)) = x2
	ak8 = *(*int32)(unsafe.Add(a, uint32(x2)))
	if 1073741823 < ak8 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(x2))) = ak8 + 1
	x3 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ak9 = *(*int32)(unsafe.Add(a, uint32(x3)))
	if 1073741823 < ak9 {
		goto X
	}
	ala = ak9 + -1
	*(*int32)(unsafe.Add(a, uint32(x3))) = ala
	if ala != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, x3)
	a = m.M
X:
	alb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = alb
	alc = m.G1
	bdD = *(*int32)(unsafe.Add(a, uint32(alc)+uint32(_consts[1])))
	bdE = *(*int32)(unsafe.Add(a, uint32(alc)+uint32(_consts[592])))
	bdF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bdG = m.Env.PyDict_SetItem(m, bdD, bdE, bdF)
	a = m.M
	if !(alb <= bdG) {
		x4 = 0
		c = x4
		d = 1892
		e = x4
		f = x4
		g = 1
		goto a
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ald = *(*int32)(unsafe.Add(a, uint32(x5)))
	if 1073741823 < ald {
		goto kl
	}
	ale = ald + -1
	*(*int32)(unsafe.Add(a, uint32(x5))) = ale
	if ale != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, x5)
	a = m.M
kl:
	alf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = alf
	x6 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x6
	if x6 == 0 {
		cD = alf
		cE = 1896
		goto u
	}
	cA = 1
	bdH = m.G1
	bdI = *(*int32)(unsafe.Add(a, uint32(bdH)+uint32(_consts[265])))
	bdJ = m.G18
	bdK = m.Env.PyDict_SetItem(m, x6, bdI, bdJ)
	a = m.M
	if bdK < 0 {
		goto D
	}
	bdL = m.G1
	bdM = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bdN = *(*int32)(unsafe.Add(a, uint32(bdL)+uint32(_consts[266])))
	bdO = m.G5
	bdP = m.Env.PyDict_SetItem(m, bdM, bdN, bdO)
	a = m.M
	if bdP < 0 {
		goto D
	}
	fj = m.G1
	bdQ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[594])))
	bdR = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[58])))
	bdS = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[1])))
	bdT = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[595])))
	x7 = Fn4113(m, fj+827224, bdQ, bdR, bdS, bdT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x7
	if x7 == 0 {
		goto D
	}
	bdU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, x7)
	a = m.M
	bdV = m.G1
	alg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	x8 = *(*int32)(unsafe.Add(a, uint32(bdV)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(alg)+64)) = x8
	alh = *(*int32)(unsafe.Add(a, uint32(x8)))
	if 1073741823 < alh {
		ali = alg
		goto u1
	}
	*(*int32)(unsafe.Add(a, uint32(x8))) = alh + 1
	bdW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ali = bdW
u1:
	x9 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(ali)+68)) = x9
	alj = *(*int32)(unsafe.Add(a, uint32(x9)))
	if 1073741823 < alj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(x9))) = alj + 1
	ya = *(*int32)(unsafe.Add(a, uint32(b)+72))
	alk = *(*int32)(unsafe.Add(a, uint32(ya)))
	if 1073741823 < alk {
		goto Y
	}
	all = alk + -1
	*(*int32)(unsafe.Add(a, uint32(ya))) = all
	if all != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, ya)
	a = m.M
Y:
	alm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = alm
	aln = m.G1
	bdX = *(*int32)(unsafe.Add(a, uint32(aln)+uint32(_consts[1])))
	bdY = *(*int32)(unsafe.Add(a, uint32(aln)+uint32(_consts[594])))
	bdZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bd0 = m.Env.PyDict_SetItem(m, bdX, bdY, bdZ)
	a = m.M
	if bd0 < alm {
		goto D
	}
	yb = *(*int32)(unsafe.Add(a, uint32(b)+52))
	alo = *(*int32)(unsafe.Add(a, uint32(yb)))
	if 1073741823 < alo {
		goto km
	}
	alp = alo + -1
	*(*int32)(unsafe.Add(a, uint32(yb))) = alp
	if alp != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, yb)
	a = m.M
km:
	alq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = alq
	yc = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yc
	fk = 1904
	if yc == alq {
		x = fk
		y = cA
		goto g
	}
	bd1 = m.G1
	bd2 = *(*int32)(unsafe.Add(a, uint32(bd1)+uint32(_consts[265])))
	bd3 = m.G18
	bd4 = m.Env.PyDict_SetItem(m, yc, bd2, bd3)
	a = m.M
	if bd4 < 0 {
		x = fk
		y = cA
		goto g
	}
	alr = m.G1
	bd5 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bd6 = *(*int32)(unsafe.Add(a, uint32(alr)+uint32(_consts[362])))
	bd7 = *(*int32)(unsafe.Add(a, uint32(alr)+uint32(_consts[363])))
	bd8 = m.Env.PyDict_SetItem(m, bd5, bd6, bd7)
	a = m.M
	if bd8 < 0 {
		x = fk
		y = cA
		goto g
	}
	als = m.G1
	bd9 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bea = *(*int32)(unsafe.Add(a, uint32(als)+uint32(_consts[364])))
	beb = *(*int32)(unsafe.Add(a, uint32(als)+uint32(_consts[365])))
	bec = m.Env.PyDict_SetItem(m, bd9, bea, beb)
	a = m.M
	if bec < 0 {
		x = fk
		y = cA
		goto g
	}
	bed = m.G1
	g2 = 0
	bee = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bef = *(*int32)(unsafe.Add(a, uint32(bed)+uint32(_consts[366])))
	beg = m.G5
	beh = m.Env.PyDict_SetItem(m, bee, bef, beg)
	a = m.M
	if beh < g2 {
		c = g2
		d = fk
		e = g2
		f = g2
		g = cA
		goto a
	}
	fl = m.G1
	bei = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[596])))
	bej = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[58])))
	bek = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[1])))
	bel = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[597])))
	yd = Fn4113(m, fl+827240, bei, bej, bek, bel)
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
	bem = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, yd)
	a = m.M
	ben = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ye = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(ben)+68)) = ye
	alt = *(*int32)(unsafe.Add(a, uint32(ye)))
	if 1073741823 < alt {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ye))) = alt + 1
	yf = *(*int32)(unsafe.Add(a, uint32(b)+52))
	alu = *(*int32)(unsafe.Add(a, uint32(yf)))
	if 1073741823 < alu {
		goto Z
	}
	alv = alu + -1
	*(*int32)(unsafe.Add(a, uint32(yf))) = alv
	if alv != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, yf)
	a = m.M
Z:
	alw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = alw
	alx = m.G1
	beo = *(*int32)(unsafe.Add(a, uint32(alx)+uint32(_consts[1])))
	bep = *(*int32)(unsafe.Add(a, uint32(alx)+uint32(_consts[596])))
	beq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ber = m.Env.PyDict_SetItem(m, beo, bep, beq)
	a = m.M
	if !(alw <= ber) {
		yg = 0
		c = yg
		d = 1904
		e = yg
		f = yg
		g = 1
		goto a
	}
	yh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aly = *(*int32)(unsafe.Add(a, uint32(yh)))
	if 1073741823 < aly {
		goto kn
	}
	alz = aly + -1
	*(*int32)(unsafe.Add(a, uint32(yh))) = alz
	if alz != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, yh)
	a = m.M
kn:
	alA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = alA
	yi = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yi
	if yi == 0 {
		cD = alA
		cE = 1909
		goto u
	}
	bB = 1
	bes = m.G1
	bet = *(*int32)(unsafe.Add(a, uint32(bes)+uint32(_consts[265])))
	beu = m.G18
	bev = m.Env.PyDict_SetItem(m, yi, bet, beu)
	a = m.M
	if bev < 0 {
		goto r
	}
	alB = m.G1
	bew = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bex = *(*int32)(unsafe.Add(a, uint32(alB)+uint32(_consts[362])))
	bey = *(*int32)(unsafe.Add(a, uint32(alB)+uint32(_consts[363])))
	bez = m.Env.PyDict_SetItem(m, bew, bex, bey)
	a = m.M
	if bez < 0 {
		goto r
	}
	alC = m.G1
	beA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	beB = *(*int32)(unsafe.Add(a, uint32(alC)+uint32(_consts[364])))
	beC = *(*int32)(unsafe.Add(a, uint32(alC)+uint32(_consts[365])))
	beD = m.Env.PyDict_SetItem(m, beA, beB, beC)
	a = m.M
	if beD < 0 {
		goto r
	}
	beE = m.G1
	beF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	beG = *(*int32)(unsafe.Add(a, uint32(beE)+uint32(_consts[366])))
	beH = m.G5
	beI = m.Env.PyDict_SetItem(m, beF, beG, beH)
	a = m.M
	if beI < 0 {
		goto r
	}
	fm = m.G1
	beJ = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[598])))
	beK = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[58])))
	beL = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[1])))
	beM = *(*int32)(unsafe.Add(a, uint32(fm)+uint32(_consts[599])))
	yj = Fn4113(m, fm+827256, beJ, beK, beL, beM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yj
	if yj == 0 {
		goto r
	}
	beN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, yj)
	a = m.M
	beO = *(*int32)(unsafe.Add(a, uint32(b)+52))
	yk = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(beO)+68)) = yk
	alD = *(*int32)(unsafe.Add(a, uint32(yk)))
	if 1073741823 < alD {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(yk))) = alD + 1
	yl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	alE = *(*int32)(unsafe.Add(a, uint32(yl)))
	if 1073741823 < alE {
		goto aa
	}
	alF = alE + -1
	*(*int32)(unsafe.Add(a, uint32(yl))) = alF
	if alF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, yl)
	a = m.M
aa:
	alG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = alG
	alH = m.G1
	beP = *(*int32)(unsafe.Add(a, uint32(alH)+uint32(_consts[1])))
	beQ = *(*int32)(unsafe.Add(a, uint32(alH)+uint32(_consts[598])))
	beR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	beS = m.Env.PyDict_SetItem(m, beP, beQ, beR)
	a = m.M
	if beS < alG {
		goto r
	}
	ym = *(*int32)(unsafe.Add(a, uint32(b)+52))
	alI = *(*int32)(unsafe.Add(a, uint32(ym)))
	if 1073741823 < alI {
		goto ko
	}
	alJ = alI + -1
	*(*int32)(unsafe.Add(a, uint32(ym))) = alJ
	if alJ != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, ym)
	a = m.M
ko:
	alK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = alK
	fn = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4102(m, fn, b+60, b+64, b+76)
	a = m.M
	ae = m.G1
	beT = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = beT
	beU = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = beU
	beV = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = beV
	beW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = beW
	beX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = beX
	bgR = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bgR
	beY = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = beY
	beZ = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = beZ
	be0 = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[44])))
	alL = Fn4099(m, be0, b+80, 9)
	a = m.M
	if alL == alK {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = alL
	aN = m.G1
	be1 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = be1
	be2 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = be2
	be3 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = be3
	be4 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be4
	be5 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be5
	bgS = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = bgS
	be6 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be6
	be7 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be7
	yn = 0
u3:
	be8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	alM = *(*int32)(unsafe.Add(a, uint32(b+80+yn)))
	yo = Fn4100(m, be8, alM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yo
	if yo == 0 {
		goto ab
	}
	be9 = m.G1
	bfa = *(*int32)(unsafe.Add(a, uint32(be9)+uint32(_consts[1])))
	bfb = m.Env.PyDict_SetItem(m, bfa, alM, yo)
	a = m.M
	if bfb < 0 {
		goto ab
	}
	yp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	alN = *(*int32)(unsafe.Add(a, uint32(yp)))
	if 1073741823 < alN {
		goto kp
	}
	alO = alN + -1
	*(*int32)(unsafe.Add(a, uint32(yp))) = alO
	if alO != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, yp)
	a = m.M
kp:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	alP = yn + 4
	if alP != 36 {
		yn = alP
		goto u3
	}
	yq = *(*int32)(unsafe.Add(a, uint32(b)+52))
	alQ = *(*int32)(unsafe.Add(a, uint32(yq)))
	if 1073741823 < alQ {
		goto kq
	}
	alR = alQ + -1
	*(*int32)(unsafe.Add(a, uint32(yq))) = alR
	if alR != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, yq)
	a = m.M
kq:
	g3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g3
	bfc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn4091(m, bfc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g3
	bfd = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn4091(m, bfd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g3
	bfe = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4091(m, bfe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g3
u4:
	fo = m.G1
	bfX = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[600])))
	bfY = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[58])))
	bfZ = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[1])))
	bf0 = *(*int32)(unsafe.Add(a, uint32(fo)+uint32(_consts[601])))
	yw = Fn4113(m, fo+827272, bfX, bfY, bfZ, bf0)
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
	bgr = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bgs = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bgt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4108(m, fn, bgr, bgs, bgt)
	a = m.M
	c = g7
	d = g8
	e = g9
	f = ha
	g = bB
	goto a
kr:
	amJ = 0
	g7 = amI
	g8 = 1931
	g9 = amJ
	ha = amJ
	goto E
ks:
	amI = 0
	goto kr
kt:
	amI = cB
	goto kr
ku:
	g7 = amG
	g8 = 1932
	g9 = amH
	ha = 0
	goto E
kv:
	amG = amF
	amH = 0
	goto ku
kw:
	amF = aO
	goto kv
kx:
	g7 = amD
	g8 = 1932
	g9 = amE
	ha = cC
	goto E
ky:
	amD = amC
	amE = bC
	goto kx
kz:
	amC = 0
	goto ky
ab:
	bff = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4091(m, bff)
	a = m.M
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g4
	bfg = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4091(m, bfg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g4
	bfh = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4091(m, bfh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g4
	bfi = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn4091(m, bfi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g4
	bfj = m.G3
	bfk = *(*int32)(unsafe.Add(a, uint32(bfj)))
	bfl = Fn4105(m, fn, bfk)
	a = m.M
	if bfl == 0 {
		yr = 0
		g7 = yr
		g8 = 1919
		g9 = yr
		ha = yr
		goto E
	}
	ys = m.G1
	Fn4106(m, ys+65088, 1919, ys+3479)
	a = m.M
	Fn4107(m, fn, b+52, b+72, b+56)
	a = m.M
	bfm = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[264])))
	alS = Fn4103(m, bfm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = alS
	if alS == 0 {
		goto ks
	}
	bfn = m.G1
	bfo = *(*int32)(unsafe.Add(a, uint32(bfn)+uint32(_consts[361])))
	cB = Fn4103(m, bfo)
	a = m.M
	if cB == 0 {
		goto ks
	}
	alT = m.G1
	bfp = *(*int32)(unsafe.Add(a, uint32(alT)+uint32(_consts[1])))
	bfq = *(*int32)(unsafe.Add(a, uint32(alT)+uint32(_consts[37])))
	bfr = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bfs = m.Env.PyDict_SetItem(m, bfp, bfq, bfr)
	a = m.M
	if bfs < 0 {
		goto kt
	}
	yt = *(*int32)(unsafe.Add(a, uint32(b)+68))
	alU = *(*int32)(unsafe.Add(a, uint32(yt)))
	if 1073741823 < alU {
		goto kA
	}
	alV = alU + -1
	*(*int32)(unsafe.Add(a, uint32(yt))) = alV
	if alV != 0 {
		goto kA
	}
	m.Env.X_Py_Dealloc(m, yt)
	a = m.M
kA:
	alW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = alW
	alX = m.G1
	bft = *(*int32)(unsafe.Add(a, uint32(alX)+uint32(_consts[1])))
	bfu = *(*int32)(unsafe.Add(a, uint32(alX)+uint32(_consts[38])))
	bfv = m.Env.PyDict_SetItem(m, bft, bfu, cB)
	a = m.M
	if bfv < alW {
		goto kt
	}
	alY = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < alY {
		goto kB
	}
	alZ = alY + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = alZ
	if alZ != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
kB:
	bfw = m.G1
	bfx = *(*int32)(unsafe.Add(a, uint32(bfw)+uint32(_consts[592])))
	aO = Fn4103(m, bfx)
	a = m.M
	if aO == 0 {
		amF = 0
		goto kv
	}
	bfy = m.G1
	bfz = *(*int32)(unsafe.Add(a, uint32(bfy)+uint32(_consts[594])))
	al0 = Fn4103(m, bfz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al0
	if al0 == 0 {
		goto kw
	}
	bfA = m.G1
	bfB = *(*int32)(unsafe.Add(a, uint32(bfA)+uint32(_consts[596])))
	bC = Fn4103(m, bfB)
	a = m.M
	if bC == 0 {
		goto kw
	}
	bfC = m.G1
	bfD = *(*int32)(unsafe.Add(a, uint32(bfC)+uint32(_consts[598])))
	cC = Fn4103(m, bfD)
	a = m.M
	if cC == 0 {
		amG = aO
		amH = bC
		goto ku
	}
	al1 = m.G1
	bfE = *(*int32)(unsafe.Add(a, uint32(al1)+uint32(_consts[1])))
	bfF = *(*int32)(unsafe.Add(a, uint32(al1)+uint32(_consts[39])))
	bfG = m.Env.PyDict_SetItem(m, bfE, bfF, aO)
	a = m.M
	if !(0 <= bfG) {
		amC = aO
		goto ky
	}
	al2 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < al2 {
		goto kC
	}
	al3 = al2 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = al3
	if al3 != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
kC:
	al4 = m.G1
	bfH = *(*int32)(unsafe.Add(a, uint32(al4)+uint32(_consts[1])))
	bfI = *(*int32)(unsafe.Add(a, uint32(al4)+uint32(_consts[602])))
	bfJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bfK = m.Env.PyDict_SetItem(m, bfH, bfI, bfJ)
	a = m.M
	if bfK < 0 {
		goto kz
	}
	yu = *(*int32)(unsafe.Add(a, uint32(b)+68))
	al5 = *(*int32)(unsafe.Add(a, uint32(yu)))
	if 1073741823 < al5 {
		goto kD
	}
	al6 = al5 + -1
	*(*int32)(unsafe.Add(a, uint32(yu))) = al6
	if al6 != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, yu)
	a = m.M
kD:
	al7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al7
	al8 = m.G1
	bfL = *(*int32)(unsafe.Add(a, uint32(al8)+uint32(_consts[1])))
	bfM = *(*int32)(unsafe.Add(a, uint32(al8)+uint32(_consts[40])))
	bfN = m.Env.PyDict_SetItem(m, bfL, bfM, bC)
	a = m.M
	if bfN < al7 {
		goto kz
	}
	al9 = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < al9 {
		goto kE
	}
	ama = al9 + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = ama
	if ama != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
kE:
	amb = m.G1
	bfO = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[1])))
	bfP = *(*int32)(unsafe.Add(a, uint32(amb)+uint32(_consts[41])))
	bfQ = m.Env.PyDict_SetItem(m, bfO, bfP, cC)
	a = m.M
	if !(0 <= bfQ) {
		amc = 0
		amD = amc
		amE = amc
		goto kx
	}
	amd = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < amd {
		goto kF
	}
	ame = amd + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = ame
	if ame != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
kF:
	bfR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn4091(m, bfR)
	a = m.M
	yv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yv
	bfS = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4091(m, bfS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yv
	bfT = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn4091(m, bfT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yv
	bfU = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bfV = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bfW = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn4108(m, fn, bfU, bfV, bfW)
	a = m.M
	goto u4
u5:
	bf1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, yw)
	a = m.M
	bf2 = m.G1
	amf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	yy = *(*int32)(unsafe.Add(a, uint32(bf2)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(amf)+64)) = yy
	amg = *(*int32)(unsafe.Add(a, uint32(yy)))
	if 1073741823 < amg {
		amh = amf
		goto u6
	}
	*(*int32)(unsafe.Add(a, uint32(yy))) = amg + 1
	bf3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	amh = bf3
u6:
	ami = m.G1
	bf4 = *(*int32)(unsafe.Add(a, uint32(ami)+uint32(_consts[1])))
	bf5 = *(*int32)(unsafe.Add(a, uint32(ami)+uint32(_consts[600])))
	bf6 = m.Env.PyDict_SetItem(m, bf4, bf5, amh)
	a = m.M
	if !(0 <= bf6) {
		yz = 0
		c = yz
		d = 1935
		e = yz
		f = yz
		g = bB
		goto a
	}
	yA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	amj = *(*int32)(unsafe.Add(a, uint32(yA)))
	if 1073741823 < amj {
		goto kG
	}
	amk = amj + -1
	*(*int32)(unsafe.Add(a, uint32(yA))) = amk
	if amk != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, yA)
	a = m.M
kG:
	aml = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aml
	bf7 = m.G1
	bf8 = *(*int32)(unsafe.Add(a, uint32(bf7)+uint32(_consts[13])))
	yB = Fn4103(m, bf8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yB
	if yB == aml {
		goto kH
	}
	bf9 = m.G1
	bga = *(*int32)(unsafe.Add(a, uint32(bf9)+uint32(_consts[14])))
	amm = Fn4117(m, yB, bga)
	a = m.M
	if amm < 0 {
		goto kH
	}
	yC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	amn = *(*int32)(unsafe.Add(a, uint32(yC)))
	if 1073741823 < amn {
		goto kI
	}
	amo = amn + -1
	*(*int32)(unsafe.Add(a, uint32(yC))) = amo
	if amo != 0 {
		goto kI
	}
	m.Env.X_Py_Dealloc(m, yC)
	a = m.M
kI:
	amp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = amp
	if amm == amp {
		goto u7
	}
	amq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = amq
	bgb = m.G1
	bgc = *(*int32)(unsafe.Add(a, uint32(bgb)+uint32(_consts[600])))
	yD = Fn4103(m, bgc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yD
	amr = 1955
	if yD == amq {
		x = amr
		y = bB
		goto g
	}
	yE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = yE
	bgd = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bgd
	bge = Fn4115(m, yD, b+84, -2147483648)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bge
	bgf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn4091(m, bgf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yE
	yF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ams = *(*int32)(unsafe.Add(a, uint32(yF)))
	if 1073741823 < ams {
		goto kJ
	}
	amt = ams + -1
	*(*int32)(unsafe.Add(a, uint32(yF))) = amt
	if amt != 0 {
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
		d = amr
		e = g5
		f = g5
		g = bB
		goto a
	}
	amu = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < amu {
		goto kK
	}
	amv = amu + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = amv
	if amv != 0 {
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
	amw = m.G1
	bgg = *(*int32)(unsafe.Add(a, uint32(amw)+uint32(_consts[603])))
	bgh = *(*int32)(unsafe.Add(a, uint32(amw)+uint32(_consts[604])))
	bgi = m.Env.PyDict_SetItem(m, yG, bgg, bgh)
	a = m.M
	if bgi < 0 {
		goto F
	}
	amx = m.G1
	bgj = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bgk = *(*int32)(unsafe.Add(a, uint32(amx)+uint32(_consts[605])))
	bgl = *(*int32)(unsafe.Add(a, uint32(amx)+uint32(_consts[606])))
	bgm = m.Env.PyDict_SetItem(m, bgj, bgk, bgl)
	a = m.M
	if bgm < 0 {
		goto F
	}
	amy = m.G1
	bgn = *(*int32)(unsafe.Add(a, uint32(amy)+uint32(_consts[1])))
	bgo = *(*int32)(unsafe.Add(a, uint32(amy)+uint32(_consts[607])))
	bgp = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bgq = m.Env.PyDict_SetItem(m, bgn, bgo, bgp)
	a = m.M
	if bgq < 0 {
		goto F
	}
	yH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	amz = *(*int32)(unsafe.Add(a, uint32(yH)))
	if 1073741823 < amz {
		goto o
	}
	amA = amz + -1
	*(*int32)(unsafe.Add(a, uint32(yH))) = amA
	if amA != 0 {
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
	amB = 1
	yI = 0
	c = yI
	d = amB
	e = yI
	f = yI
	g = amB
	goto a
H:
	W = f
	X = e
	bD = g
	Y = c
	bE = d
	goto q
kO:
	bgB = m.Env.PyErr_Occurred(m)
	a = m.M
	if bgB != 0 {
		goto o
	}
	bgC = m.G1
	bgD = m.G3
	bgE = *(*int32)(unsafe.Add(a, uint32(bgD)))
	m.Env.PyErr_SetString(m, bgE, bgC+65083)
	a = m.M
	goto o
kQ:
	aoy = 0
	goto kR
}
