//go:build !arm64 && !amd64

package p4

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p3"
	"unsafe"
)

func Fn10824(m *base.Module, l0 int32) int32 {
	a := m.M
	var anP, b, anQ, xF, anR, anS, anT, xG, xH, rK, tk, xI, xJ, xK, xL, xM int32
	var xN, tl, anU, anV, anW, anX, tm, xO, tn, xP, anY, xQ, to, anZ, xR, an0 int32
	var xS, xT, xU, xV, xW, xX, xY, tp, br, mt, xZ, x0, tq, an1, an2, ko int32
	var rL, hd, an3, an4, x1, x2, an5, x3, x4, tr, mu, an6, an7, ts, rM, tt int32
	var tu, rN, rO, tv, tw, rP, tx, an8, an9, x5, x6, rQ, aoa, rR, x7, x8 int32
	var aob, x9, ya, ty, rS, yb, aoc, yc, yd, tz, tA, ye, yf, yg, yh, yi int32
	var tB, aod, aoe, aof, yj, aog, kp, rT, tC, aoh, aoi, aoj, yk, yl, aok, aol int32
	var ym, mv, yn, yo, yp, yq, aom, aon, yr, aoo, aop, tD, aoq, ys, aor, aos int32
	var aot, tE, aou, aov, aow, aox, tF, aoy, aoz, yt, aoA, aoB, aoC, aoD, aoE, aoF int32
	var aoG, aoH, aoI, aoJ, aoK, aoL, aoM, aoN, aoO, aoP, aoQ, aoR, aoS, aoT, aoU, aoV int32
	var aoW, aoX, aoY, aoZ, fi, ao0, ao1, ao2, yu, kq, yv, yw, ao3, ao4, ao5, yx int32
	var yy, tG, ao6, ao7, ao8, ao9, tH, apa, apb, apc, apd, ape, apf, aU, yz, rU int32
	var bs, yA, yB, yC, cR, yD, tI, yE, apg, aph, dQ, yF, api, apj, yG, yH int32
	var apk, apl, he, apm, yI, yJ, apn, apo, app, yK, yL, yM, yN, yO, yP, yQ int32
	var yR, apq, apr, aV, yS, bt, yT, yU, cS, tJ, yV, aps, apt, dR, yW, apu int32
	var apv, yX, yY, yZ, apw, apx, hf, apy, y0, y1, apz, apA, apB, y2, y3, y4 int32
	var y5, y6, y7, y8, y9, tK, mw, apC, apD, apE, apF, hg, apG, za, apH, apI int32
	var apJ, zb, zc, mx, zd, apK, apL, apM, apN, fj, apO, apP, tL, ze, zf, zg int32
	var apQ, apR, apS, zh, zi, tM, my, apT, apU, apV, apW, hh, apX, zj, apY, apZ int32
	var ap0, zk, zl, tN, mz, ap1, ap2, ap3, ap4, hi, ap5, zm, ap6, ap7, ap8, zn int32
	var zo, tO, mA, ap9, aqa, aqb, aqc, hj, aqd, zp, aqe, aqf, aqg, zq, zr, tP int32
	var mB, aqh, aqi, aqj, aqk, hk, aql, zs, aqm, aqn, aqo, zt, zu, tQ, mC, aqp int32
	var aqq, aqr, aqs, hl, aqt, zv, aqu, aqv, aqw, zw, zx, tR, mD, aqx, aqy, aqz int32
	var aqA, hm, aqB, zy, aqC, aqD, aqE, zz, zA, tS, mE, aqF, aqG, aqH, aqI, hn int32
	var aqJ, zB, aqK, aqL, aqM, zC, zD, tT, mF, aqN, aqO, aqP, aqQ, ho, aqR, zE int32
	var aqS, aqT, aqU, zF, zG, tU, mG, aqV, aqW, aqX, aqY, hp, aqZ, zH, aq0, aq1 int32
	var aq2, zI, zJ, tV, mH, aq3, aq4, aq5, aq6, hq, aq7, zK, aq8, aq9, ara, zL int32
	var zM, rV, arb, zN, arc, ard, u, are, arf, zO, zP, zQ, arg, arh, zR, zS int32
	var mI, tW, ari, arj, ark, arl, kr, arm, arn, aro, hr, zT, zU, arp, arq, arr int32
	var zV, ars, art, zW, zX, zY, zZ, mJ, tX, aru, arv, arw, arx, ks, ary, arz int32
	var arA, hs, z0, z1, arB, arC, arD, z2, arE, arF, z3, z4, z5, z6, mK, tY int32
	var arG, arH, arI, arJ, kt, arK, arL, arM, ht, z7, z8, arN, arO, arP, z9, arQ int32
	var arR, Aa, Ab, Ac, Ad, tZ, mL, arS, arT, arU, arV, fk, arW, arX, arY, arZ int32
	var Ae, ar0, ar1, Af, Ag, Ah, Ai, t0, mM, ar2, ar3, ar4, ar5, fl, ar6, ar7 int32
	var ar8, ar9, Aj, asa, asb, Ak, Al, Am, An, Ao, mN, asc, asd, ase, asf, hu int32
	var asg, hv, Ap, Aq, ash, asi, asj, Ar, ask, asl, As, At, Au, Av, Aw, mO int32
	var asm, asn, aso, asp, hw, asq, hx, Ax, Ay, asr, ass, ast, Az, asu, asv, AA int32
	var AB, AC, AD, AE, mP, asw, asx, asy, asz, hy, asA, hz, AF, AG, asB, asC int32
	var asD, AH, asE, asF, AI, AJ, AK, AL, AM, mQ, asG, asH, asI, asJ, hA, asK int32
	var hB, AN, AO, asL, asM, asN, AP, asO, asP, AQ, AR, AS, AT, AU, mR, asQ int32
	var asR, asS, asT, hC, asU, hD, AV, AW, asV, asW, asX, AX, asY, asZ, AY, AZ int32
	var A0, A1, A2, mS, as0, as1, as2, as3, hE, as4, hF, A3, A4, as5, as6, as7 int32
	var A5, as8, as9, A6, A7, A8, A9, t1, mT, ata, atb, atc, atd, fm, ate, atf int32
	var atg, ath, Ba, ati, atj, Bb, Bc, Bd, Be, Bf, atk, atl, atm, hG, atn, Bg int32
	var Bh, ato, atp, atq, Bi, Bj, Bk, Bl, Bm, atr, ats, att, atu, atv, atw, ku int32
	var aW, Bn, Bo, Bp, t2, ay, Bq, Br, aB, t3, Bs, atx, aty, C, aM, aN int32
	var aO, aP, hH, Bt, atz, atA, Bu, Bv, t4, Bw, aK, atB, atC, Bx, By, Bz int32
	var atD, atE, BA, BB, t5, mU, atF, atG, atH, atI, fn, atJ, atK, atL, atM, BC int32
	var atN, atO, BD, BE, BF, BG, t6, mV, atP, atQ, atR, atS, fo, atT, atU, atV int32
	var atW, BH, atX, atY, BI, BJ, BK, BL, t7, mW, atZ, at0, at1, at2, fp, at3 int32
	var at4, at5, at6, BM, at7, at8, BN, BO, BP, BQ, t8, mX, at9, aua, aub, auc int32
	var fq, aud, aue, auf, aug, BR, auh, aui, BS, BT, BU, BV, t9, mY, auj, auk int32
	var aul, aum, fr, aun, auo, aup, auq, BW, aur, aus, BX, BY, BZ, B0, ua, mZ int32
	var aut, auu, auv, auw, fs, aux, auy, auz, auA, B1, auB, auC, B2, B3, B4, B5 int32
	var ub, m0, auD, auE, auF, auG, ft, auH, auI, auJ, auK, B6, auL, auM, B7, B8 int32
	var B9, Ca, uc, m1, auN, auO, auP, auQ, fu, auR, auS, auT, auU, Cb, auV, auW int32
	var Cc, Cd, Ce, Cf, ud, m2, auX, auY, auZ, au0, fv, au1, au2, au3, au4, Cg int32
	var au5, au6, Ch, Ci, Cj, Ck, ue, m3, au7, au8, au9, ava, fw, avb, avc, avd int32
	var ave, Cl, avf, avg, Cm, Cn, Co, Cp, uf, m4, avh, avi, avj, avk, dS, avl int32
	var avm, avn, avo, avp, Cq, avq, avr, Cr, Cs, Ct, Cu, ug, avs, avt, dT, avu int32
	var avv, avw, fx, avx, Cv, avy, Cw, avz, avA, kv, Cx, Cy, Cz, CA, kw, CB int32
	var CC, CD, CE, CF, CG, avB, avC, avD, CH, CI, CJ, CK, CL, CM, CN, CO int32
	var CP, CQ, avE, avF, kx, bc, bi, CR, CS, CT, Y, bu, CU, CV, Z, CW int32
	var uh, CX, avG, avH, c, CY, CZ, C0, avI, avJ, C1, C2, C3, rW, m5, avK int32
	var avL, avM, avN, fy, avO, avP, avQ, avR, C4, avS, avT, C5, C6, C7, C8, C9 int32
	var rX, m6, avU, avV, avW, avX, fz, avY, avZ, av0, av1, Da, av2, av3, Db, Dc int32
	var Dd, De, Df, rY, m7, av4, av5, av6, av7, fA, av8, av9, awa, awb, Dg, awc int32
	var awd, Dh, Di, Dj, Dk, Dl, rZ, m8, awe, awf, awg, awh, fB, awi, awj, awk int32
	var awl, Dm, awm, awn, Dn, Do, Dp, Dq, Dr, r0, m9, awo, awp, awq, awr, fC int32
	var aws, awt, awu, awv, Ds, aww, awx, Dt, Du, Dv, Dw, Dx, r1, na, awy, awz int32
	var awA, awB, fD, awC, awD, awE, awF, Dy, awG, awH, Dz, DA, DB, DC, DD, r2 int32
	var nb, awI, awJ, awK, awL, fE, awM, awN, awO, awP, DE, awQ, awR, DF, DG, DH int32
	var DI, DJ, r3, nc, awS, awT, awU, awV, fF, awW, awX, awY, awZ, DK, aw0, aw1 int32
	var DL, DM, DN, DO, DP, r4, nd, aw2, aw3, aw4, aw5, fG, aw6, aw7, aw8, aw9 int32
	var DQ, axa, axb, DR, DS, DT, DU, DV, r5, ne, axc, axd, axe, axf, fH, axg int32
	var axh, axi, axj, DW, axk, axl, DX, DY, DZ, D0, nf, ui, axm, axn, fI, axo int32
	var D1, axp, D2, axq, axr, hI, D3, D4, uj, ng, axs, axt, axu, axv, ky, r6 int32
	var axw, hJ, D5, D6, D7, D8, axx, axy, axz, D9, axA, axB, Ea, Eb, dU, dV int32
	var dW, dX, kz, Ec, Ed, nh, uk, axC, axD, fJ, axE, Ee, axF, Ef, axG, axH int32
	var hK, Eg, Eh, ul, ni, axI, axJ, axK, axL, kA, axM, hL, Ei, Ej, Ek, El int32
	var axN, axO, axP, Em, axQ, axR, En, Eo, Ep, Eq, um, r7, nj, axS, axT, axU int32
	var axV, kB, axW, Er, axX, axY, hM, Es, Et, axZ, ax0, ax1, Eu, ax2, ax3, Ev int32
	var Ew, Ex, Ey, un, r8, nk, ax4, ax5, ax6, ax7, kC, ax8, Ez, ax9, aya, hN int32
	var EA, EB, ayb, ayc, ayd, EC, aye, ayf, ED, EE, EF, EG, uo, r9, nl, ayg int32
	var ayh, ayi, ayj, kD, ayk, EH, ayl, aym, hO, EI, EJ, ayn, ayo, ayp, EK, ayq int32
	var ayr, EL, EM, EN, EO, up, sa, nm, ays, ayt, ayu, ayv, kE, ayw, EP, ayx int32
	var ayy, hP, EQ, ER, ayz, ayA, ayB, ES, ayC, ayD, ET, EU, EV, EW, uq, sb int32
	var nn, ayE, ayF, ayG, ayH, kF, ayI, EX, ayJ, ayK, hQ, EY, EZ, ayL, ayM, ayN int32
	var E0, ayO, ayP, E1, E2, E3, ur, sc, no, ayQ, ayR, ayS, ayT, kG, ayU, E4 int32
	var ayV, ayW, hR, E5, E6, ayX, ayY, ayZ, E7, ay0, ay1, E8, E9, Fa, Fb, sd int32
	var np, ay2, ay3, ay4, ay5, fK, ay6, ay7, ay8, ay9, Fc, aza, azb, Fd, Fe, Ff int32
	var Fg, se, nq, azc, azd, aze, azf, fL, azg, azh, azi, azj, Fh, azk, azl, Fi int32
	var Fj, Fk, Fl, sf, nr, azm, azn, azo, azp, fM, azq, azr, azs, azt, Fm, azu int32
	var azv, Fn, Fo, Fp, Fq, sg, ns, azw, azx, azy, azz, dY, azA, azB, us, Fr int32
	var azC, azD, azE, Fs, azF, azG, Ft, Fu, Fv, Fw, sh, nt, azH, azI, azJ, azK int32
	var dZ, azL, azM, ut, Fx, azN, azO, azP, Fy, azQ, azR, Fz, FA, FB, uu, si int32
	var nu, azS, azT, azU, azV, kH, azW, FC, azX, azY, hS, FD, FE, azZ, az0, az1 int32
	var FF, az2, az3, FG, FH, FI, uv, uw, nv, az4, az5, az6, az7, kI, az8, FJ int32
	var az9, aAa, hT, FK, FL, aAb, aAc, aAd, FM, aAe, aAf, FN, FO, FP, FQ, sj int32
	var nw, aAg, aAh, aAi, aAj, fN, aAk, aAl, aAm, aAn, FR, aAo, aAp, FS, FT, FU int32
	var FV, sk, nx, aAq, aAr, aAs, aAt, fO, aAu, aAv, aAw, aAx, FW, aAy, aAz, FX int32
	var FY, FZ, sl, ny, aAA, aAB, aAC, aAD, kJ, aAE, F0, aAF, aAG, hU, F1, F2 int32
	var aAH, aAI, aAJ, F3, aAK, aAL, F4, F5, F6, ux, nz, aAM, aAN, aAO, aAP, kK int32
	var bv, aAQ, F7, aAR, aAS, hV, F8, F9, aAT, aAU, aAV, Ga, aAW, aAX, Gb, Gc int32
	var Gd, sm, nA, aAY, aAZ, aA0, aA1, kL, aA2, Ge, aA3, aA4, hW, Gf, Gg, aA5 int32
	var aA6, aA7, Gh, aA8, aA9, Gi, Gj, Gk, uy, nB, aBa, aBb, aBc, aBd, kM, aBe int32
	var aBf, aBg, hX, Gl, Gm, Gn, aBh, aBi, aBj, Go, aBk, aBl, Gp, Gq, Gr, nC int32
	var uz, aBm, aBn, aBo, aBp, kN, aBq, aBr, aBs, hY, Gs, Gt, aBt, aBu, aBv, Gu int32
	var aBw, aBx, Gv, Gw, Gx, nD, uA, aBy, aBz, aBA, aBB, kO, aBC, aBD, aBE, hZ int32
	var Gy, Gz, aBF, aBG, aBH, GA, aBI, aBJ, GB, GC, GD, aBK, aBL, fP, uB, aBM int32
	var aBN, aBO, fQ, aBP, GE, aBQ, GF, aBR, aBS, kP, sn, GG, GH, kQ, GI, GJ int32
	var GK, aBT, aBU, aBV, GL, GM, GN, GO, GP, GQ, GR, GS, GT, GU, GV, uC int32
	var aBW, GW, aBX, cl, h0, GX, aBY, aBZ, aB0, GY, aB1, aB2, GZ, G2, G4, G8 int32
	var aB3, aB4, G9, aB5, h1, aB6, Ha, aB7, aB8, aB9, Hb, Hc, Hd, He, aCa, aCb int32
	var fR, Hf, aCc, aCd, fS, aCe, Hg, aCf, Hh, aCg, aCh, Hi, Hj, Hk, Hl, Hm int32
	var so, aCi, Hn, aCj, aCk, D, aCl, aCm, Ho, Hp, Hq, aCn, aCo, Hr, Hs, aCp int32
	var aCq, Ht, Hu, Hv, aCr, aCs, Hw, uD, aCt, aCu, kR, aCv, aCw, kS, Hx, Hy int32
	var Hz, aCx, aCy, h2, bO, HA, HB, aCz, aCA, aCB, HC, aCC, aCD, HD, HE, HF int32
	var HG, aCE, aCF, h3, aCG, aCH, aCI, HH, aCJ, aCK, HI, HJ, HK, HL, h4, aCL int32
	var aCM, aCN, HM, aCO, aCP, HN, HO, HP, HQ, uE, nE, aCQ, aCR, aCS, aCT, fT int32
	var aCU, aCV, aCW, aCX, HR, aCY, aCZ, HS, HT, HU, HV, HW, nF, aC0, aC1, aC2 int32
	var aC3, h5, aC4, h6, HX, HY, aC5, aC6, aC7, HZ, aC8, aC9, H0, H1, bP, H2 int32
	var H3, nG, aDa, aDb, aDc, aDd, h7, aDe, h8, bw, H4, H5, aDf, aDg, aDh, H6 int32
	var aDi, aDj, H7, H8, H9, Ia, Ib, nH, aDk, aDl, aDm, aDn, h9, aDo, ia, Ic int32
	var Id, aDp, aDq, aDr, Ie, aDs, aDt, If, Ig, bQ, Ih, Ii, nI, aDu, aDv, aDw int32
	var aDx, ib, aDy, ic, bx, Ij, Ik, aDz, aDA, aDB, Il, aDC, aDD, Im, In, Io int32
	var Ip, uF, nJ, aDE, aDF, aDG, aDH, fU, aDI, aDJ, aDK, aDL, Iq, aDM, aDN, Ir int32
	var Is, It, Iu, Iv, aDO, aDP, aDQ, id, Iw, aDR, Ix, Iy, aDS, aDT, aDU, Iz int32
	var IA, IB, IC, aDV, aDW, ie, aDX, aDY, kT, ID, IE, aX, IF, IG, IH, II int32
	var IJ, az, uG, IK, IL, aC, by, sp, uH, IM, aDZ, aD0, W, IN, aD1, aD2 int32
	var IO, IP, aD3, aD4, IQ, IR, IS, aD5, aD6, IT, IU, nK, IV, aD7, aD8, aD9 int32
	var aEa, fV, IW, aEb, aEc, aEd, aEe, IX, aEf, aEg, IY, IZ, I0, nL, uI, aEh int32
	var aEi, aEj, aEk, kU, aEl, aEm, aEn, ig, I1, I2, aEo, aEp, aEq, I3, aEr, aEs int32
	var I4, I5, I6, nM, uJ, aEt, aEu, aEv, aEw, kV, aEx, aEy, aEz, ih, I7, I8 int32
	var aEA, aEB, aEC, I9, aED, aEE, Ja, Jb, Jc, aEF, aEG, fW, aEH, Jd, aEI, Je int32
	var aEJ, aEK, kW, kX, Jf, Jg, kY, Jh, Ji, nN, Jj, aEL, aEM, aEN, aEO, kZ int32
	var nO, aEP, nP, Jk, Jl, Jm, Jn, bj, aEQ, aER, ii, Jo, Jp, Jq, aES, aET int32
	var aEU, Jr, aEV, aEW, Js, Jt, Ju, aEX, aEY, fX, aEZ, Jv, aE0, Jw, aE1, aE2 int32
	var k0, sq, Jx, Jy, k1, Jz, JA, nQ, JB, aE3, aE4, aE5, aE6, k2, ij, aE7 int32
	var nR, JC, JD, JE, JF, bk, aE8, aE9, ik, JG, JH, JI, aFa, aFb, aFc, JJ int32
	var aFd, aFe, JK, JL, JM, nS, uK, aFf, aFg, aFh, aFi, k3, aFj, aFk, aFl, il int32
	var JN, JO, aFm, aFn, aFo, JP, aFp, aFq, JQ, JR, JS, nT, uL, aFr, aFs, aFt int32
	var aFu, k4, aFv, aFw, aFx, im, JT, JU, aFy, aFz, aFA, JV, aFB, aFC, JW, JX int32
	var JY, nU, uM, aFD, aFE, aFF, aFG, k5, aFH, aFI, aFJ, in, JZ, J0, aFK, aFL int32
	var aFM, J1, aFN, aFO, J2, J3, J4, nV, uN, aFP, aFQ, aFR, aFS, k6, aFT, aFU int32
	var aFV, io, J5, J6, aFW, aFX, aFY, J7, aFZ, aF0, J8, J9, Ka, nW, uO, aF1 int32
	var aF2, aF3, aF4, k7, aF5, aF6, aF7, ip, Kb, Kc, aF8, aF9, aGa, Kd, aGb, aGc int32
	var Ke, Kf, Kg, aGd, aGe, iq, aGf, Kh, aGg, aGh, aGi, Ki, Kj, Kk, Kl, Km int32
	var Kn, Ko, Kp, aGj, aGk, k8, aY, Kq, Kr, Ks, Kt, sr, bz, Ku, Kv, Kw int32
	var cT, Kx, Ky, Kz, aGl, X, aGm, aGn, KA, KB, uP, nX, aGo, aGp, aGq, aGr int32
	var fY, aGs, aGt, aGu, aGv, KC, aGw, aGx, KD, KE, KF, KG, ss, aGy, aGz, fZ int32
	var aGA, KH, aGB, KI, aGC, aGD, ir, cm, KJ, KK, nY, KL, aGE, aGF, aGG, aGH int32
	var k9, la, aGI, is, KM, KN, KO, KP, aGJ, aGK, aGL, KQ, aGM, aGN, KR, KS int32
	var KT, KU, uQ, nZ, aGO, aGP, aGQ, aGR, f0, aGS, aGT, aGU, aGV, KV, aGW, aGX int32
	var KW, KX, KY, KZ, uR, n0, aGY, aGZ, aG0, aG1, f1, aG2, aG3, aG4, aG5, K0 int32
	var aG6, aG7, K1, K2, K3, K4, uS, n1, aG8, aG9, aHa, aHb, f2, aHc, aHd, aHe int32
	var aHf, K5, aHg, aHh, K6, K7, K8, K9, uT, n2, aHi, aHj, aHk, aHl, f3, aHm int32
	var aHn, aHo, aHp, La, aHq, aHr, Lb, Lc, Ld, Le, aHs, aHt, f4, aHu, Lf, aHv int32
	var Lg, aHw, aHx, f5, Lh, Li, aHy, aHz, aHA, Lj, aHB, aHC, Lk, Ll, n3, Lm int32
	var Ln, n4, uU, aHD, aHE, aHF, aHG, lb, aHH, aHI, aHJ, it, Lo, Lp, aHK, aHL int32
	var aHM, Lq, aHN, aHO, Lr, lc, Ls, Lt, n5, uV, aHP, aHQ, aHR, aHS, ld, aHT int32
	var aHU, aHV, iu, Lu, Lv, aHW, aHX, aHY, Lw, aHZ, aH0, Lx, le, Ly, Lz, n6 int32
	var uW, aH1, aH2, aH3, aH4, lf, aH5, aH6, aH7, iv, LA, LB, aH8, aH9, aIa, LC int32
	var aIb, aIc, LD, lg, LE, LF, n7, uX, aId, aIe, aIf, aIg, lh, aIh, aIi, aIj int32
	var iw, LG, LH, aIk, aIl, aIm, LI, aIn, aIo, LJ, li, LK, LL, n8, uY, aIp int32
	var aIq, aIr, aIs, lj, aIt, aIu, aIv, ix, LM, LN, aIw, aIx, aIy, LO, aIz, aIA int32
	var LP, lk, LQ, LR, LS, aIB, aIC, iy, aID, LT, aIE, aIF, aIG, ll, LU, LV int32
	var LW, LX, LY, LZ, L0, L3, aIH, aII, iz, aIJ, aIK, lm, L5, aZ, bA, L7 int32
	var Ma, Mb, Mc, Md, a0, bB, Me, Mf, bC, Mg, uZ, u0, Mh, aIL, aIM, aJ int32
	var iA, aIN, aIO, ln, Mi, Mj, Mk, Ml, Mm, Mn, Mo, n9, Mp, Mq, aIP, aIQ int32
	var iB, aIR, aIS, aIT, Mr, aIU, aIV, Ms, cn, Mt, Mu, oa, Mv, aIW, aIX, aIY int32
	var aIZ, d0, aI0, aI1, u1, Mw, aI2, aI3, aI4, Mx, aI5, aI6, My, co, Mz, MA int32
	var aI7, aI8, f6, aI9, MB, aJa, MC, aJb, aJc, lo, lp, MD, ME, lq, MF, MG int32
	var ob, MH, aJd, aJe, aJf, aJg, lr, ls, aJh, oc, MI, MJ, MK, ML, aJi, aJj int32
	var iC, MM, MN, aJk, aJl, aJm, MO, aJn, aJo, MP, cp, MQ, MR, aJp, aJq, iD int32
	var st, aJr, MS, aJs, aJt, aJu, cq, MT, MU, MV, MW, MX, MY, MZ, M0, M1 int32
	var u2, aJv, M2, aJw, y, aJx, aJy, od, aJz, aJA, iE, M3, M4, aJB, aJC, aJD int32
	var M5, aJE, aJF, M6, M7, bR, M8, M9, Na, aJG, aJH, oe, aJI, aJJ, iF, Nb int32
	var Nc, aJK, aJL, aJM, Nd, aJN, aJO, Ne, Nf, bS, Ng, Nh, Ni, aJP, aJQ, of int32
	var aJR, aJS, iG, Nj, Nk, aJT, aJU, aJV, Nl, aJW, aJX, Nm, Nn, bT, No, Np int32
	var Nq, aJY, aJZ, og, aJ0, aJ1, iH, Nr, Ns, aJ2, aJ3, aJ4, Nt, aJ5, aJ6, Nu int32
	var Nv, bU, Nw, Nx, Ny, aJ7, aJ8, oh, aJ9, aKa, aL, Nz, NA, aKb, aKc, oi int32
	var su, aKd, aKe, aQ, NB, NC, sv, aKf, aKg, oj, aKh, aKi, aR, ND, NE, NF int32
	var aKj, aKk, ok, u3, aKl, aKm, a1, NG, NH, aKn, aKo, ol, aKp, aKq, bd, NI int32
	var NJ, aKr, aKs, om, aKt, aKu, bl, NK, NL, aKv, aKw, on, aKx, aKy, bD, NM int32
	var NN, aKz, aKA, oo, aKB, aKC, bV, NO, NP, aKD, aKE, op, aKF, aKG, cr, NQ int32
	var NR, aKH, aKI, oq, aKJ, aKK, cU, NS, NT, aKL, aKM, or, aKN, aKO, d1, NU int32
	var NV, aKP, aKQ, os, aKR, aKS, f7, NW, NX, aKT, aKU, ot, aKV, aKW, iI, NY int32
	var NZ, aKX, aKY, ou, u4, aKZ, aK0, lt, N0, N1, N2, N3, iJ, N4, N5, N6 int32
	var N7, N8, N9, Oa, Ob, Oc, Od, Oe, Of, Og, Oh, Oi, Oj, Ok, Ol, Om int32
	var On, Oo, Op, Oq, Or, Os, Ot, Ou, Ov, aK1, aK2, aK3, Ow, aK4, aK5, Ox int32
	var Oy, cs, Oz, OA, OB, aK6, aK7, ov, aK8, aK9, iK, OC, OD, aLa, aLb, ow int32
	var aLc, aLd, lu, OE, OF, iL, ct, OG, OH, OI, OJ, aLe, aLf, aLg, OK, aLh int32
	var aLi, OL, bW, OM, ON, u5, aLj, aLk, ox, aLl, aLm, iM, OO, OP, aLn, aLo int32
	var aLp, OQ, aLq, aLr, OR, d2, OS, OT, u6, aLs, aLt, oy, aLu, aLv, iN, OU int32
	var OV, aLw, aLx, aLy, OW, aLz, aLA, OX, d3, OY, OZ, O0, aLB, aLC, O1, aLD int32
	var iO, aLE, O2, aLF, aLG, aLH, d4, O3, O4, O5, O6, aLI, aLJ, f8, O7, aLK int32
	var aLL, f9, aLM, O8, aLN, O9, aLO, aLP, Pa, d5, Pb, Pc, Pd, Pe, aLQ, aLR int32
	var ga, aLS, aLT, gb, aLU, Pf, aLV, Pg, aLW, aLX, Ph, Pi, Pj, Pk, Pl, Pm int32
	var sw, aLY, Pn, aLZ, aL0, w, aL1, aL2, Po, Pp, Pq, aL3, aL4, Pr, Ps, aL5 int32
	var aL6, Pt, Pu, Pv, aL7, aL8, Pw, sx, aL9, aMa, lv, d6, aMb, aMc, lw, gc int32
	var Px, Py, aMd, aMe, iP, cV, Pz, PA, aMf, aMg, aMh, PB, aMi, aMj, PC, d7 int32
	var PD, PE, aMk, aMl, PF, PG, PH, aMm, aMn, PI, PJ, aMo, aMp, PK, PL, PM int32
	var aMq, aMr, PN, u7, aMs, aMt, iQ, d8, aMu, aMv, aMw, PO, aMx, aMy, PP, d9 int32
	var PQ, PR, PS, iR, aMz, aMA, aMB, PT, aMC, aMD, PU, ea, PV, PW, oz, aME int32
	var aMF, aMG, aMH, iS, cW, aMI, iT, eb, PX, PY, aMJ, aMK, aML, PZ, aMM, aMN int32
	var P0, cX, P1, P2, oA, aMO, aMP, aMQ, aMR, iU, cY, aMS, iV, cZ, P3, P4 int32
	var aMT, aMU, aMV, P5, aMW, aMX, P6, ec, P7, P8, oB, aMY, aMZ, aM0, aM1, iW int32
	var c0, aM2, iX, ed, P9, Qa, aM3, aM4, aM5, Qb, aM6, aM7, Qc, c1, Qd, Qe int32
	var oC, aM8, aM9, aNa, aNb, iY, c2, aNc, iZ, c3, Qf, Qg, aNd, aNe, aNf, Qh int32
	var aNg, aNh, Qi, ee, Qj, Qk, oD, aNi, aNj, aNk, aNl, gd, c4, aNm, aNn, u8 int32
	var Ql, i0, ef, Qm, Qn, aNo, aNp, aNq, Qo, aNr, aNs, Qp, c5, Qq, Qr, oE int32
	var Qs, aNt, aNu, aNv, aNw, ge, cu, aNx, aNy, aNz, aNA, Qt, aNB, aNC, Qu, c6 int32
	var Qv, Qw, oF, Qx, aND, aNE, aNF, aNG, gf, cv, aNH, aNI, aNJ, aNK, Qy, aNL int32
	var aNM, Qz, c7, QA, QB, oG, aNN, QC, aNO, aNP, aNQ, lx, aNR, aNS, aNT, i1 int32
	var QD, QE, aNU, aNV, aNW, QF, aNX, aNY, QG, c8, QH, QI, QJ, aNZ, aN0, QK int32
	var aN1, i2, aN2, QL, aN3, aN4, aN5, c9, QM, QN, QO, QP, aN6, aN7, i3, aN8 int32
	var aN9, ly, cw, be, da, QQ, QR, QS, QT, QU, ac, QV, QW, QX, ae, cx int32
	var u9, QY, aOa, aOb, d, db, aOc, aOd, eg, QZ, Q0, Q1, Q2, Q3, Q4, Q5 int32
	var Q6, Q7, Q8, Q9, Ra, Rb, Rc, Rd, Re, Rf, Rg, Rh, Ri, Rj, Rk, Rl int32
	var af, eh, va, vb, vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, aOe, aOf int32
	var Rm, Rn, Ro, aOg, aOh, Rp, Rq, oH, Rr, aOi, aOj, aOk, aOl, gg, dc, aOm int32
	var aOn, aOo, aOp, Rs, aOq, aOr, Rt, ei, Ru, Rv, oI, Rw, aOs, aOt, aOu, aOv int32
	var ej, dd, aOw, aOx, aOy, aOz, aOA, Rx, aOB, aOC, Ry, ek, Rz, RA, oJ, RB int32
	var aOD, aOE, aOF, aOG, el, de, aOH, aOI, aOJ, aOK, aOL, RC, aOM, aON, RD, em int32
	var RE, RF, oK, RG, aOO, aOP, aOQ, aOR, gh, df, aOS, aOT, aOU, aOV, RH, aOW int32
	var aOX, RI, en, RJ, RK, oL, RL, aOY, aOZ, aO0, aO1, eo, dg, aO2, aO3, aO4 int32
	var aO5, aO6, RM, aO7, aO8, RN, ep, RO, RP, oM, RQ, aO9, aPa, aPb, aPc, gi int32
	var dh, aPd, aPe, aPf, aPg, RR, aPh, aPi, RS, eq, RT, RU, oN, RV, aPj, aPk int32
	var aPl, aPm, er, di, aPn, aPo, aPp, aPq, aPr, RW, aPs, aPt, RX, es, RY, RZ int32
	var oO, R0, aPu, aPv, aPw, aPx, gj, dj, aPy, aPz, aPA, aPB, R1, aPC, aPD, R2 int32
	var et, R3, R4, oP, vm, aPE, aPF, aPG, aPH, lz, aPI, aPJ, aPK, i4, R5, R6 int32
	var aPL, aPM, aPN, R7, aPO, aPP, R8, eu, R9, Sa, oQ, vn, aPQ, aPR, aPS, aPT int32
	var lA, aPU, aPV, aPW, i5, Sb, Sc, aPX, aPY, aPZ, Sd, aP0, aP1, Se, ev, Sf int32
	var Sg, oR, vo, aP2, aP3, aP4, aP5, lB, aP6, aP7, aP8, i6, Sh, Si, aP9, aQa int32
	var aQb, Sj, aQc, aQd, Sk, ew, Sl, Sm, oS, vp, aQe, aQf, aQg, aQh, lC, aQi int32
	var aQj, aQk, i7, Sn, So, aQl, aQm, aQn, Sp, aQo, aQp, Sq, ex, Sr, Ss, oT int32
	var vq, aQq, aQr, aQs, aQt, lD, aQu, aQv, aQw, i8, St, Su, aQx, aQy, aQz, Sv int32
	var aQA, aQB, Sw, ey, Sx, Sy, oU, vr, aQC, aQD, aQE, aQF, lE, aQG, aQH, aQI int32
	var i9, Sz, SA, aQJ, aQK, aQL, SB, aQM, aQN, SC, ez, SD, SE, vs, aQO, aQP int32
	var gk, aQQ, SF, aQR, SG, aQS, aQT, lF, vt, SH, SI, lG, SJ, SK, oV, SL int32
	var aQU, aQV, aQW, aQX, lH, sy, aQY, oW, SM, SN, SO, SP, aQZ, aQ0, ja, SQ int32
	var SR, oX, aQ1, aQ2, aQ3, SS, aQ4, aQ5, ST, eA, SU, SV, oY, vu, aQ6, aQ7 int32
	var aQ8, aQ9, lI, aRa, aRb, aRc, jb, SW, SX, aRd, aRe, aRf, SY, aRg, aRh, SZ int32
	var eB, S0, S1, oZ, vv, aRi, aRj, aRk, aRl, lJ, aRm, aRn, aRo, jc, S2, S3 int32
	var aRp, aRq, aRr, S4, aRs, aRt, S5, eC, S6, S7, o0, vw, aRu, aRv, aRw, aRx int32
	var lK, aRy, aRz, aRA, jd, S8, S9, aRB, aRC, aRD, Ta, aRE, aRF, Tb, eD, Tc int32
	var Td, o1, vx, aRG, aRH, aRI, aRJ, lL, aRK, aRL, aRM, je, Te, Tf, aRN, aRO int32
	var aRP, Tg, aRQ, aRR, Th, eE, Ti, Tj, o2, vy, aRS, aRT, aRU, aRV, lM, aRW int32
	var aRX, aRY, jf, Tk, Tl, aRZ, aR0, aR1, Tm, aR2, aR3, Tn, eF, To, Tp, o3 int32
	var vz, aR4, aR5, aR6, aR7, lN, aR8, aR9, aSa, jg, Tq, Tr, aSb, aSc, aSd, Ts int32
	var aSe, aSf, Tt, eG, Tu, Tv, aSg, aSh, gl, dk, aSi, Tw, Tx, Ty, aSj, aSk int32
	var aSl, eH, Tz, TA, TB, TC, TD, TE, TF, TG, aSm, aSn, lO, a2, cy, TH int32
	var TI, TJ, ad, dl, TK, TL, ag, TM, TN, aSo, v, eI, TO, TP, TQ, TR int32
	var TS, TT, TU, TV, TW, TX, TY, TZ, T1, T2, T3, T4, T5, T6, T7, T8 int32
	var T9, Ua, Ub, aSp, aSq, eJ, Uc, Ud, ah, o4, o5, Ue, aSr, aSs, aSt, aSu int32
	var gm, dm, aSv, aSw, aSx, aSy, Uf, aSz, aSA, Ug, eK, Uh, Ui, vA, aSB, aSC int32
	var gn, o6, aSD, Uj, aSE, Uk, aSF, aSG, jh, gp, Ul, Um, o7, Un, aSH, aSI int32
	var aSJ, aSK, lP, sz, aSL, ji, Uo, Up, Uq, Ur, dn, aSM, aSN, aSO, Us, aSP int32
	var aSQ, Ut, eL, Uu, Uv, o8, Uw, aSR, aSS, aST, aSU, eM, do, aSV, aSW, aSX int32
	var aSY, aSZ, Ux, aS0, aS1, Uy, eN, Uz, UA, o9, UB, aS2, aS3, aS4, aS5, gq int32
	var dp, aS6, aS7, aS8, aS9, UC, aTa, aTb, UD, eO, UE, UF, pa, UG, aTc, aTd int32
	var aTe, aTf, gr, dq, aTg, aTh, aTi, aTj, UH, aTk, aTl, UI, eP, UJ, UK, pb int32
	var UL, aTm, aTn, aTo, aTp, gs, dr, aTq, aTr, aTs, aTt, UM, aTu, aTv, UN, eQ int32
	var UO, UP, aTw, aTx, gt, pc, aTy, UQ, aTz, UR, aTA, aTB, gu, eR, US, UT int32
	var aTC, aTD, aTE, UU, aTF, aTG, UV, sA, UW, UX, pd, vB, aTH, aTI, aTJ, aTK int32
	var lQ, aTL, aTM, aTN, jj, UY, UZ, aTO, aTP, aTQ, U0, aTR, aTS, U1, sB, U2 int32
	var U3, pe, vC, aTT, aTU, aTV, aTW, lR, aTX, aTY, aTZ, jk, U4, U5, aT0, aT1 int32
	var aT2, U6, aT3, aT4, U7, sC, U8, U9, pf, vD, aT5, aT6, aT7, aT8, lS, aT9 int32
	var aUa, aUb, jl, Va, Vb, aUc, aUd, aUe, Vc, aUf, aUg, Vd, sD, Ve, Vf, pg int32
	var vE, aUh, aUi, aUj, aUk, lT, aUl, aUm, aUn, jm, Vg, Vh, aUo, aUp, aUq, Vi int32
	var aUr, aUs, Vj, sE, Vk, Vl, ph, vF, aUt, aUu, aUv, aUw, lU, aUx, aUy, aUz int32
	var jn, Vm, Vn, aUA, aUB, aUC, Vo, aUD, aUE, Vp, sF, Vq, Vr, pi, vG, aUF int32
	var aUG, aUH, aUI, jo, aUJ, aUK, aUL, aUM, jp, Vs, Vt, aUN, aUO, aUP, Vu, aUQ int32
	var aUR, Vv, sG, Vw, Vx, aUS, aUT, gv, ds, aUU, Vy, Vz, VA, aUV, aUW, aUX int32
	var sH, VB, VC, VD, VE, VF, VG, VH, VI, aUY, aUZ, jq, aU0, aU1, lV, VJ int32
	var bf, VK, VL, VM, VN, VO, aS, dt, VP, VQ, bg, vH, sI, vI, VR, aU2 int32
	var aU3, aA, eS, aU4, aU5, gw, VS, VT, aU6, aU7, jr, cz, aU8, aU9, aVa, VU int32
	var aVb, aVc, VV, du, VW, VX, pj, VY, aVd, aVe, aVf, aVg, eT, dv, aVh, aVi int32
	var vJ, VZ, aVj, aVk, aVl, V0, aVm, aVn, V1, eU, V2, V3, pk, V4, aVo, aVp int32
	var aVq, aVr, gx, dw, aVs, aVt, aVu, aVv, V5, aVw, aVx, V6, eV, V7, V8, pl int32
	var vK, aVy, aVz, aVA, aVB, lW, aVC, aVD, aVE, js, V9, Wa, aVF, aVG, aVH, Wb int32
	var aVI, aVJ, Wc, eW, Wd, We, aVK, aVL, jt, pm, aVM, Wf, aVN, aVO, aVP, dx int32
	var Wg, Wh, Wi, Wj, Wk, Wl, Wm, Wn, vL, vM, aVQ, Wo, aVR, x, aVS, aVT int32
	var pn, Wp, aVU, aVV, ju, Wq, Wr, aVW, aVX, aVY, Ws, aVZ, aV0, Wt, Wu, Wv int32
	var Ww, Wx, aV1, aV2, po, Wy, aV3, aV4, jv, Wz, WA, aV5, aV6, aV7, WB, aV8 int32
	var aV9, WC, WD, WE, WF, WG, aWa, aWb, pp, WH, aWc, aWd, a3, WI, WJ, WK int32
	var aWe, aWf, pq, aWg, aWh, bm, WL, WM, sJ, aWi, aWj, pr, aWk, aWl, bE, WN int32
	var WO, aWm, aWn, ps, aWo, aWp, bX, WP, WQ, aWq, aWr, pt, aWs, aWt, cA, WR int32
	var WS, aWu, aWv, pu, aWw, aWx, dy, WT, WU, aWy, aWz, pv, aWA, aWB, eX, WV int32
	var WW, aWC, aWD, pw, aWE, aWF, gy, WX, WY, WZ, aWG, aWH, px, lX, aWI, aWJ int32
	var gz, W0, W1, lY, aWK, aWL, py, aWM, aWN, jw, W2, W3, aWO, aWP, pz, sK int32
	var vN, aWQ, aWR, lZ, W4, W5, vO, W6, W7, W8, W9, jx, Xa, Xb, Xc, Xd int32
	var Xe, Xf, Xg, Xh, Xi, Xj, Xk, Xl, Xm, Xn, Xo, Xp, Xq, Xr, Xs, Xt int32
	var Xu, Xv, Xw, aWS, aWT, aWU, Xx, aWV, aWW, Xy, Xz, XA, XB, XC, aWX, aWY int32
	var pA, XD, aWZ, aW0, bY, XE, XF, XG, aW1, aW2, pB, aW3, aW4, dz, XH, XI int32
	var bZ, aW5, aW6, pC, aW7, aW8, eY, XJ, XK, aW9, aXa, pD, aXb, aXc, gA, XL int32
	var XM, aXd, aXe, pE, aXf, aXg, jy, XN, XO, aXh, aXi, pF, XP, vP, aXj, aXk int32
	var l1, XQ, XR, XS, XT, eZ, jz, l2, XU, XV, XW, XX, XY, XZ, X0, X1 int32
	var X2, X3, X4, X5, aXl, aXm, aXn, X6, aXo, aXp, X7, X8, X9, Ya, aXq, aXr int32
	var pG, Yb, aXs, aXt, aT, Yc, Yd, Ye, aXu, aXv, pH, aXw, aXx, a4, Yf, Yg int32
	var aXy, aXz, pI, aXA, aXB, bh, Yh, Yi, aXC, aXD, pJ, Yj, aXE, aXF, bn, Yk int32
	var Yl, Ym, aXG, aXH, pK, aXI, aXJ, bo, Yn, Yo, aXK, aXL, pL, aXM, aXN, bF int32
	var Yp, Yq, Yr, aXO, aXP, pM, jA, aXQ, aXR, b0, Ys, Yt, sL, aXS, aXT, pN int32
	var aXU, aXV, cB, Yu, Yv, aXW, aXX, pO, aXY, aXZ, dA, Yw, Yx, aX0, aX1, pP int32
	var aX2, aX3, e0, Yy, Yz, aX4, aX5, pQ, aX6, aX7, e1, YA, YB, aX8, aX9, pR int32
	var aYa, aYb, gB, YC, YD, aYc, aYd, pS, aYe, aYf, gC, YE, YF, aYg, aYh, pT int32
	var aYi, aYj, jB, YG, YH, aYk, aYl, pU, YI, vQ, aYm, aYn, l3, YJ, YK, YL int32
	var YM, jC, YN, YO, YP, YQ, YR, YS, YT, YU, YV, YW, YX, YY, YZ, Y0 int32
	var Y1, Y2, Y3, Y4, Y5, Y6, Y7, Y8, Y9, Za, Zb, Zc, Zd, Ze, Zf, Zg int32
	var aYo, aYp, aYq, Zh, aYr, aYs, Zi, Zj, Zk, vR, aYt, aYu, pV, Zl, aYv, aYw int32
	var jD, Zm, Zn, aYx, aYy, aYz, Zo, aYA, aYB, Zp, vS, Zq, Zr, Zs, aYC, aYD int32
	var Zt, aYE, jE, aYF, Zu, aYG, aYH, aYI, Zv, Zw, Zx, Zy, aYJ, aYK, gD, Zz int32
	var aYL, aYM, gE, aYN, ZA, aYO, ZB, aYP, aYQ, ZC, ZD, ZE, ZF, ZG, aYR, aYS int32
	var gF, aYT, aYU, gG, aYV, ZH, aYW, ZI, aYX, aYY, ZJ, ZK, ZL, ZM, ZN, vT int32
	var pW, aYZ, aY0, aY1, aY2, jF, aY3, ZO, aY4, aY5, aY6, ZP, ZQ, gH, ZR, ZS int32
	var aY7, aY8, aY9, ZT, ZU, aZa, aZb, aZc, ZV, ZW, aZd, aZe, aZf, ZX, ZY, vU int32
	var vV, ZZ, Z0, Z1, Z2, Z3, Z4, Z5, sM, jG, gI, vW, Z6, Z7, Z8, Z9 int32
	var vX, sN, pX, aaa, aab, aac, aad, aae, l4, aaf, aag, jH, pY, vY, vZ, v0 int32
	var b1, bG, bp, aah, aai, aaj, cC, l5, v1, v2, v3, v4, v5, v6, v7, l6 int32
	var jI, gJ, e2, dB, cD, jJ, jK, bH, bI, bJ, aak, aal, aam, aan, aao, v8 int32
	var v9, wa, sO, aap, wb, dC, aaq, aar, aas, aat, aau, aav, aaw, aax, aay, aaz int32
	var aaA, aaB, aaC, aaD, aaE, aaF, aaG, aaH, aaI, aaJ, aaK, aaL, aaM, aaN, aaO, aaP int32
	var aaQ, aaR, aaS, aaT, wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, wn int32
	var aaU, pZ, aaV, aaW, aaX, aaY, aaZ, p0, p1, aa0, aa1, aa2, aa3, aa4, p2, p3 int32
	var aa5, aa6, aa7, aa8, aa9, p4, p5, aba, abb, abc, abd, abe, p6, p7, abf, abg int32
	var abh, abi, abj, p8, p9, abk, abl, abm, abn, abo, qa, abp, abq, abr, abs, abt int32
	var qb, abu, abv, abw, abx, aby, sP, abz, abA, abB, abC, abD, abE, abF, abG, abH int32
	var abI, abJ, abK, abL, abM, qc, wo, wp, wq, wr, ws, wt, wu, wv, ww, wx int32
	var wy, wz, wA, dD, abN, abO, abP, abQ, abR, abS, abT, abU, abV, abW, dE, abX int32
	var abY, abZ, ab0, ab1, ab2, ab3, ab4, ab5, ab6, dF, ab7, ab8, ab9, aca, acb, acc int32
	var acd, ace, acf, acg, dG, ach, aci, acj, ack, acl, acm, acn, aco, acp, acq, dH int32
	var acr, acs, act, acu, acv, acw, acx, acy, acz, acA, dI, acB, acC, acD, acE, acF int32
	var acG, acH, acI, acJ, acK, acL, acM, acN, acO, acP, qd, acQ, acR, acS, acT, acU int32
	var acV, acW, acX, acY, acZ, sQ, dJ, ac0, ac1, ac2, ac3, ac4, ac5, ac6, ac7, ac8 int32
	var ac9, dK, ada, adb, adc, add, ade, adf, adg, adh, adi, adj, dL, adk, adl, adm int32
	var adn, ado, adp, adq, adr, ads, adt, dM, adu, adv, adw, adx, ady, adz, adA, adB int32
	var adC, adD, dN, adE, adF, adG, adH, adI, adJ, adK, adL, adM, adN, dO, adO, adP int32
	var adQ, adR, adS, adT, adU, adV, adW, adX, adY, adZ, ad0, ad1, ad2, ad3, ad4, ad5 int32
	var ad6, ad7, ad8, ad9, aea, aeb, aec, aed, aee, aef, aeg, aeh, aei, aej, aek, ael int32
	var aem, aen, aeo, aep, aeq, aer, aes, aet, aeu, aev, aew, aex, aey, aez, aeA, aeB int32
	var aeC, aeD, aeE, aeF, aeG, aeH, aeI, aeJ, aeK, aeL, aeM, aeN, aeO, aeP, aeQ, aeR int32
	var aeS, aeT, aeU, aeV, aeW, aeX, aeY, aeZ, ae0, ae1, ae2, ae3, ae4, ae5, ae6, ae7 int32
	var ae8, ae9, afa, afb, afc, afd, afe, aff, afg, afh, wB, wC, wD, wE, wF, wG int32
	var l7, afi, afj, afk, afl, afm, afn, afo, afp, afq, afr, afs, aft, afu, cE, afv int32
	var afw, afx, afy, afz, afA, afB, afC, afD, afE, afF, afG, afH, afI, afJ, afK, afL int32
	var afM, afN, afO, afP, afQ, afR, afS, afT, afU, afV, afW, afX, afY, afZ, af0, af1 int32
	var af2, af3, af4, af5, af6, af7, af8, af9, aga, agb, agc, agd, age, agf, agg, agh int32
	var agi, agj, agk, agl, agm, agn, ago, agp, agq, agr, ags, agt, agu, agv, agw, agx int32
	var agy, agz, agA, agB, agC, agD, agE, agF, agG, agH, agI, agJ, agK, agL, agM, agN int32
	var agO, agP, agQ, agR, agS, agT, agU, agV, agW, agX, agY, agZ, ag0, ag1, ag2, ag3 int32
	var ag4, ag5, ag6, ag7, ag8, ag9, aha, ahb, ahc, ahd, ahe, ahf, ahg, ahh, ahi, ahj int32
	var ahk, ahl, ahm, ahn, aho, ahp, ahq, ahr, ahs, aht, ahu, ahv, ahw, ahx, ahy, ahz int32
	var ahA, ahB, ahC, ahD, ahE, ahF, ahG, ahH, ahI, ahJ, ahK, ahL, ahM, ahN, ahO, ahP int32
	var ahQ, ahR, ahS, ahT, ahU, ahV, ahW, ahX, ahY, ahZ, ah0, wH, wI, wJ, wK, wL int32
	var wM, wN, wO, wP, wQ, wR, ah1, ah2, ah3, ah4, ah5, ah6, ah7, ah8, ah9, aia int32
	var aib, aic, aid, aie, aif, aig, wS, aih, aii, aij, aik, ail, aim, ain, aio, aip int32
	var aiq, air, ais, ait, aiu, aiv, aiw, aix, aiy, aiz, aiA, aiB, aiC, aiD, aiE, wT int32
	var b2, jL, jM, qe, qf, qg, wU, sR, qh, l8, jN, gK, e3, dP, cF, b3 int32
	var b4, aiF, aiG, aiH, aiI, e4, jO, qi, qj, wV, bK, aiJ, wW, aiK, aiL, aiM int32
	var aiN, aiO, aiP, aiQ, aiR, aiS, aiT, aiU, aiV, wX, aiW, aiX, aiY, aiZ, ai0, ai1 int32
	var ai2, ai3, qk, ql, qm, ai4, l9, ai5, jP, jQ, jR, ai6, wY, wZ, ai7, ai8 int32
	var ai9, aja, ajb, ajc, ajd, sS, e5, e6, e7, e8, e9, fa, fb, fc, qn, aje int32
	var ajf, ajg, ajh, aji, ajj, ajk, ajl, ajm, ajn, ajo, ajp, ajq, ajr, ajs, ajt, b5 int32
	var aju, ajv, ajw, b6, ajx, ajy, ajz, b7, ajA, ajB, ajC, b8, ajD, ajE, ajF, b9 int32
	var ajG, ajH, ma, ajI, ajJ, ajK, ajL, ajM, ajN, ajO, ajP, mb, qo, ajQ, ajR, ajS int32
	var ajT, ajU, fd, ajV, ajW, sT, ajX, ajY, ajZ, aj0, aj1, aj2, gL, jS, aj3, aj4 int32
	var aj5, aj6, aj7, aj8, aj9, jT, aka, akb, akc, ca, akd, ake, akf, cb, akg, akh int32
	var cc, aki, akj, akk, gM, gN, jU, jV, jW, jX, cd, akl, akm, akn, ako, bq int32
	var qp, akp, akq, akr, aks, akt, gO, aku, akv, akw, qq, akx, aky, akz, ce, akA int32
	var akB, akC, cf, w0, w1, cg, akD, akE, akF, ch, akG, akH, ci, akI, akJ, akK int32
	var cj, qr, qs, qt, qu, jY, akL, akM, aa, ab, akN, akO, akP, akQ, qv, akR int32
	var akS, akT, akU, akV, akW, akX, akY, akZ, ak0, mc, ak1, w2, ak2, ak3, ak4, ak5 int32
	var gP, w3, w4, w5, w6, w7, w8, w9, ak6, ak7, ak8, ak9, ala, alb, alc, ald int32
	var sU, ale, alf, cG, alg, alh, cH, ali, alj, cI, alk, all, cJ, alm, aln, cK int32
	var alo, alp, cL, alq, alr, cM, als, alt, cN, alu, alv, cO, alw, alx, cP, aly int32
	var alz, cQ, alA, alB, alC, alD, alE, alF, alG, alH, alI, alJ, alK, xa, alL, alM int32
	var alN, alO, alP, alQ, alR, alS, alT, alU, alV, alW, alX, alY, xb, alZ, al0, al1 int32
	var jZ, j0, j1, j2, ck, bL, bM, bN, a5, a6, a7, fe, ff, fg, fh, xc int32
	var xd, xe, xf, xg, al2, al3, al4, al5, al6, al7, md, j3, j4, j5, j6, j7 int32
	var j8, j9, ka, kb, kc, kd, ke, al8, al9, ama, amb, amc, amd, ame, amf, amg int32
	var amh, ami, amj, amk, aml, qw, qx, qy, qz, qA, qB, sV, amm, amn, amo, a8 int32
	var a9, ba, bb, qC, qD, qE, qF, qG, aD, aE, aF, aG, aH, aI, qH, qI int32
	var qJ, qK, qL, qM, qN, xh, xi, xj, xk, xl, xm, xn, xo, amp, xp, xq int32
	var xr, xs, xt, xu, xv, xw, xx, xy, amq, amr, ams, amt, amu, amv, amw, amx int32
	var amy, amz, amA, amB, amC, amD, amE, amF, amG, amH, amI, amJ, amK, amL, amM, amN int32
	var amO, amP, amQ, amR, amS, amT, amU, amV, amW, amX, amY, amZ, am0, am1, am2, am3 int32
	var me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, xz int32
	var E, z, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, am4, am5, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, am6, am7, qO, qP, qQ, qR, qS, qT, qU, qV, qW int32
	var qX, qY, qZ, q0, q1, q2, q3, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, am8, am9, q4, q5, q6, q7, q8, q9, ra int32
	var rb, rc, rd, re, rf, rg, rh, ri, e, f, g, h, i, j, k, l int32
	var n, o, p, q, r, s, t, ana, anb, rj, kf, kg, kh, rk, ki, kj int32
	var rl, rm, rn, ro, rp, rq, rr, anc, and, ane, anf, ang, anh, ani, anj, ank int32
	var anl, sW, sX, sY, sZ, s0, s1, s2, s3, s4, anm, ann, rs, rt, kk, ru int32
	var rv, rw, rx, kl, ano, anp, anq, anr, s5, s6, s7, s8, s9, ta, ans, ant int32
	var ry, rz, rA, rB, rC, xA, g7, g8, g9, ha, hb, hc, anu, anv, rD, rE int32
	var rF, rG, rH, tb, tc, td, te, tf, anw, anx, rI, rJ, km, kn, anz, anA int32
	var anB, anC, tg, th, anD, anE, anF, aZg, aZh, aZi, xB, xC, anG, anH, anI, anJ int32
	var A, B, aZj, anK, aZk, aZl, xD, anL, ti, aZm, anM, anN, aZn, aZo, aZp, aZq int32
	var aZr, aZs, anO, xE int32
	var aZt, aZu, aZv, tj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = anY, apm, apy, apG, apO, apX, ap5, aqd, aql, aqt, aqB, aqJ, aqR, aqZ, aq7, arm
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ary, arK, arW, ar6, asg, asq, asA, asK, asU, as4, ate, atn, atJ, atT, at3, aud
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aun, aux, auH, auR, au1, avb, avl, avm, avu, avO, avY, av8, awi, aws, awC, awM
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = awW, aw6, axg, axw, axM, axW, ax8, ayk, ayw, ayI, ayU, ay6, azg, azq, azA, azL
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = azW, az8, aAk, aAu, aAE, aAQ, aA2, aBe, aBq, aBC, aBM, aB6, aCU, aC4, aDe, aDo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aDy, aDI, aDR, aEb, aEl, aEx, aEP, aE7, aFj, aFv, aFH, aFT, aF5, aGf, aGs, aGI
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aGS, aG2, aHc, aHm, aHH, aHT, aH5, aIh, aIt, aID, aI0, aJh, aJr, aLE, aMI, aMS
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aM2, aNc, aNm, aNx, aNH, aNR, aN2, aOm, aOw, aOx, aOH, aOI, aOS, aO2, aO3, aPd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aPn, aPo, aPy, aPI, aPU, aP6, aQi, aQu, aQG, aQY, aRa, aRm, aRy, aRK, aRW, aR8
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aSi, aSv, aSL, aSV, aSW, aS6, aTg, aTq, aTL, aTX, aT9, aUl, aUx, aUJ, aUK, aUU
	_, _, _, _, _, _ = aVh, aVs, aVC, aVM, aYF, aY3
	anP = m.G0
	b = anP - 256
	m.G0 = b
	anQ = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(anQ)+uint32(_consts[0])))
	if xF == 0 {
		goto kI
	}
	if xF != l0 {
		goto kJ
	}
	xE = 0
ai:
	m.G0 = b + 256
	return xE
kI:
	xG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < xG {
		goto kK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = xG + 1
kK:
	xH = m.G1
	*(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[0]))) = l0
	rK = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xH)+uint32(_consts[1]))) = rK
	tk = 0
	if rK != 0 {
		goto kL
	}
	A = tk
	B = 1
b:
	aZj = m.G1
	anK = *(*int32)(unsafe.Add(a, uint32(aZj)+uint32(_consts[0])))
	if anK == 0 {
		goto kM
	}
	aZk = m.G1
	aZl = *(*int32)(unsafe.Add(a, uint32(aZk)+uint32(_consts[1])))
	if A^1|base.B2i32(aZl == 0) != 0 {
		ti = anK
		goto kN
	}
	xD = m.G1
	Fn10864(m, xD+16246, B, xD+1359)
	a = m.M
	anL = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[0])))
	if anL == 0 {
		goto m
	}
	ti = anL
kN:
	aZm = m.G1
	*(*int32)(unsafe.Add(a, uint32(aZm)+uint32(_consts[0]))) = 0
	anM = *(*int32)(unsafe.Add(a, uint32(ti)))
	if 1073741823 < anM {
		goto m
	}
	anN = anM + -1
	*(*int32)(unsafe.Add(a, uint32(ti))) = anN
	if anN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ti)
	a = m.M
m:
	aZr = m.G1
	aZs = *(*int32)(unsafe.Add(a, uint32(aZr)+uint32(_consts[0])))
	if aZs != 0 {
		goto kO
	}
	anO = -1
kP:
	xE = anO
	goto ai
kJ:
	anR = m.G1
	anS = m.G6
	anT = *(*int32)(unsafe.Add(a, uint32(anS)))
	m.Env.PyErr_SetString(m, anT, anR+92249)
	a = m.M
	xE = -1
	goto ai
kL:
	xI = *(*int32)(unsafe.Add(a, uint32(rK)))
	if 1073741823 < xI {
		goto kQ
	}
	*(*int32)(unsafe.Add(a, uint32(rK))) = xI + 1
kQ:
	xJ = m.G1
	xK = m.Env.PyImport_AddModuleRef(m, xJ+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[2]))) = xK
	if xK == 0 {
		A = tk
		B = 1
		goto b
	}
	xL = m.G1
	xM = m.Env.PyImport_AddModuleRef(m, xL+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[3]))) = xM
	if xM == 0 {
		A = tk
		B = 1
		goto b
	}
	xN = 0
	tl = m.G1
	anU = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[0])))
	anV = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[2])))
	anW = m.Env.PyObject_SetAttrString(m, anU, tl+79331, anV)
	a = m.M
	if !(xN <= anW) {
		A = xN
		B = 1
		goto b
	}
	anX = m.G7
	tm = *(*int32)(unsafe.Add(a, uint32(anX)))
	if tm&-65536 == 51314688 {
		goto kR
	}
	xO = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(tm) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(tm)>>(uint(xO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	tn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = tn + 16251
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = tn + 50919
	xP = b + 48
	anY = m.Env.PyOS_snprintf(m, xP, int32(200), tn+70480, b+xO)
	a = m.M
	xQ = 1
	to = 0
	anZ = m.Env.PyErr_WarnEx(m, to, xP, xQ)
	a = m.M
	if anZ < to {
		A = to
		B = xQ
		goto b
	}
kR:
	xR = 0
	an0 = m.G1
	xS = m.Env.PyTuple_New(m, xR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an0)+uint32(_consts[4]))) = xS
	if xS == 0 {
		A = xR
		B = 1
		goto b
	}
	xT = 0
	xU = m.G1
	xV = m.Env.PyBytes_FromStringAndSize(m, xU+99017, xT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[5]))) = xV
	if xV == 0 {
		A = xT
		B = 1
		goto b
	}
	xW = 0
	xX = m.G1
	xY = m.Env.PyUnicode_FromStringAndSize(m, xX+99017, xW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xX)+uint32(_consts[6]))) = xY
	if xY == 0 {
		A = xW
		B = 1
		goto b
	}
	tp = 0
	br = m.Env.PyBytes_FromStringAndSize(m, tp, int32(18356))
	a = m.M
	if br == tp {
		A = tp
		B = 1
		goto b
	}
	mt = br + 16
	xZ = 0
	x0 = xZ
	tq = xZ
kS:
	an1 = m.G1
	an2 = int32(*(*uint8)(unsafe.Add(a, uint32(an1+580352+tq))))
	ko = x0
	rL = an2 | 65280
	hd = tq + 1
kT:
	if rL&1 == 0 {
		goto kU
	}
	an3 = m.G1
	an4 = int32(*(*uint8)(unsafe.Add(a, uint32(an3+580352+hd))))
	*(*uint8)(unsafe.Add(a, uint32(mt+ko))) = uint8(an4)
	x1 = 1
	rN = ko + x1
	rO = hd + x1
kV:
	if 18356 <= uint32(rN) {
		goto kW
	}
	if rL&512 == 0 {
		x0 = rN
		tq = rO
		goto kS
	}
	ko = rN
	rL = int32(uint32(rL) >> 1)
	hd = rO
	goto kT
kW:
	if rO != 9563 {
		goto kX
	}
	tv = 0
	tw = tv
	rP = tv
	tx = tv
kY:
	an8 = m.G1
	an9 = int32(*(*uint16)(unsafe.Add(a, uint32(an8+577584+rP))))
	x5 = an9 & 1023
	x6 = 0
	rQ = m.Env.PyUnicode_DecodeUTF8(m, mt+tw, x5, x6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rQ
	if rQ == x6 {
		rR = rQ
		goto aj
	}
	if uint32(tx) < 154 {
		rR = rQ
		goto aj
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	aoa = *(*int32)(unsafe.Add(a, uint32(b)+48))
	rR = aoa
aj:
	if rR != 0 {
		goto kZ
	}
	x7 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < x7 {
		goto C
	}
	x8 = x7 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = x8
	if x8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
C:
	A = 0
	B = 1
	goto b
kU:
	x2 = hd + 2
	an5 = m.G1
	x3 = an5 + 580352 + hd
	x4 = int32(*(*int8)(unsafe.Add(a, uint32(x3))))
	tr = x4 & 255
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(x3+1))))
	if x4 <= -1 {
		goto k0
	}
	ts = x2
	rM = mu
	tt = tr
ak:
	tu = rM + 3
	if tu == 0 {
		goto k1
	}
	base.MemoryCopy(m, mt+ko, mt+(ko-(tt+rM))+-3, tu)
k1:
	rN = tu + ko
	rO = ts
	goto kV
k0:
	if !(base.I32_extend8_s(mu) < 0) {
		ts = x2
		rM = mu & 31
		tt = mu<<2&384 + tr
		goto ak
	}
	an6 = m.G1
	an7 = int32(*(*uint8)(unsafe.Add(a, uint32(an6+580352+hd+2))))
	ts = hd + 3
	rM = an7
	tt = mu<<7&16256 + tr
	goto ak
al:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	A = anI
	B = anJ
	goto b
kX:
	aZg = m.G1
	aZh = m.G6
	aZi = *(*int32)(unsafe.Add(a, uint32(aZh)))
	m.Env.PyErr_SetString(m, aZi, aZg+69012)
	a = m.M
	xB = 0
	xC = 1
	anG = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < anG {
		A = xB
		B = xC
		goto b
	}
	anH = anG + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = anH
	if anH != 0 {
		A = xB
		B = xC
		goto b
	}
	anI = xB
	anJ = xC
	goto al
k2:
	ty = x9
	rS = -480
k3:
	yb = m.G1
	aoc = int32(*(*uint16)(unsafe.Add(a, uint32(yb+579872+rS+480))))
	yc = aoc & 1023
	yd = m.Env.PyBytes_FromStringAndSize(m, mt+ty, yc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yb+985892+rS+3716))) = yd
	if yd != 0 {
		goto k4
	}
	tz = 0
	tA = 1
	ye = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ye {
		A = tz
		B = tA
		goto b
	}
	yf = ye + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = yf
	if yf == 0 {
		anI = tz
		anJ = tA
		goto al
	}
	A = tz
	B = tA
	goto b
kZ:
	aob = m.G1
	*(*int32)(unsafe.Add(a, uint32(aob+985892+rP+956))) = rR
	x9 = tw + x5
	ya = tx + 1
	if ya != 570 {
		tw = x9
		rP = rP + 4
		tx = ya
		goto kY
	}
	goto k2
k5:
	yh = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < yh {
		goto am
	}
	yi = yh + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = yi
	if yi != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
am:
	tB = 956
k6:
	aod = m.G1
	aoe = *(*int32)(unsafe.Add(a, uint32(aod+985892+tB)))
	aof = m.Env.PyObject_Hash(m, aoe)
	a = m.M
	if aof == -1 {
		goto C
	}
	yj = tB + 4
	if yj != 3716 {
		tB = yj
		goto k6
	}
	aog = m.G1
	kp = 0
	rT = -96
	tC = aog + 589902
k7:
	if 17 < uint32(kp) {
		goto k8
	}
	aoh = m.G1
	aZt = int64(*(*int8)(unsafe.Add(a, uint32(aoh+589920+kp))))
	tj = aZt
J:
	aoj = m.G1
	yk = m.Env.PyLong_FromLongLong(m, tj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aoj+985892+rT+3812))) = yk
	if yk == 0 {
		goto C
	}
	yl = kp + 1
	if yl != 24 {
		kp = yl
		rT = rT + 4
		tC = tC + 2
		goto k7
	}
	aok = m.Env.PyErr_Occurred(m)
	a = m.M
	if aok != 0 {
		goto e
	}
	aol = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = aol
	ym = 1
	mv = m.Env.PyTuple_Pack(m, ym, b)
	a = m.M
	if mv == 0 {
		goto k9
	}
	yn = m.G1
	yo = Fn10825(m, 0, yn+857520, mv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yn)+uint32(_consts[7]))) = yo
	yp = *(*int32)(unsafe.Add(a, uint32(mv)))
	if 1073741823 < yp {
		yr = yo
		goto la
	}
	yq = yp + -1
	*(*int32)(unsafe.Add(a, uint32(mv))) = yq
	if yq != 0 {
		goto lb
	}
	m.Env.X_Py_Dealloc(m, mv)
	a = m.M
lb:
	aom = m.G1
	aon = *(*int32)(unsafe.Add(a, uint32(aom)+uint32(_consts[7])))
	yr = aon
la:
	if yr != 0 {
		goto an
	}
k9:
	aoo = m.Env.PyErr_Occurred(m)
	a = m.M
	if aoo == 0 {
		goto an
	}
	A = 1
	B = ym
	goto b
k4:
	yg = rS + 4
	if yg != 0 {
		ty = ty + yc
		rS = yg
		goto k3
	}
	goto k5
k8:
	if !(20 < uint32(kp)) {
		aZu = int64(*(*int16)(unsafe.Add(a, uint32(tC))))
		tj = aZu
		goto J
	}
	if kp == 23 {
		tj = 4294967295
		goto J
	}
	aoi = m.G1
	aZv = int64(*(*int32)(unsafe.Add(a, uint32(aoi+589944+rT+12))))
	tj = aZv
	goto J
e:
	anF = 1
	A = anF
	B = anF
	goto b
an:
	aop = m.Env.PyErr_Occurred(m)
	a = m.M
	if aop != 0 {
		goto e
	}
	tD = m.G1
	aoq = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[7])))
	ys = Fn10825(m, aoq, tD+857608, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[8]))) = ys
	if ys != 0 {
		goto lc
	}
	aor = m.Env.PyErr_Occurred(m)
	a = m.M
	if aor != 0 {
		goto e
	}
lc:
	aos = m.G1
	aot = *(*int32)(unsafe.Add(a, uint32(aos)+uint32(_consts[9])))
	if aot == 0 {
		goto ld
	}
	tE = m.G1
	aou = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[0])))
	aov = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[10])))
	aow = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[11])))
	aox = m.Env.PyObject_SetAttr(m, aou, aov, aow)
	a = m.M
	if aox < 0 {
		goto e
	}
ld:
	tF = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if tF == 0 {
		goto e
	}
	aoy = m.G1
	aoz = m.Env.PyDict_GetItemString(m, tF, aoy+16251)
	a = m.M
	if aoz != 0 {
		goto le
	}
	yt = m.G1
	aoA = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[0])))
	aoB = m.Env.PyDict_SetItemString(m, tF, yt+16251, aoA)
	a = m.M
	if aoB < 0 {
		goto e
	}
le:
	aoC = Fn10826(m)
	a = m.M
	if aoC < 0 {
		goto e
	}
	aoD = Fn10827(m)
	a = m.M
	if aoD < 0 {
		goto e
	}
	aoE = Fn10828(m)
	a = m.M
	if aoE < 0 {
		goto e
	}
	aoF = Fn10829(m)
	a = m.M
	if aoF < 0 {
		goto e
	}
	aoG = Fn10830(m)
	a = m.M
	if aoG < 0 {
		goto e
	}
	aoH = Fn10831(m)
	a = m.M
	if aoH < 0 {
		goto e
	}
	aoI = Fn10832(m)
	a = m.M
	if aoI < 0 {
		goto e
	}
	aoJ = Fn10833(m)
	a = m.M
	if aoJ < 0 {
		goto e
	}
	aoK = Fn10834(m)
	a = m.M
	if aoK < 0 {
		goto e
	}
	aoL = Fn10835(m)
	a = m.M
	if aoL < 0 {
		goto e
	}
	aoM = Fn10836(m)
	a = m.M
	if aoM < 0 {
		goto e
	}
	aoN = Fn10837(m)
	a = m.M
	if aoN < 0 {
		goto e
	}
	aoO = Fn10838(m)
	a = m.M
	if aoO < 0 {
		goto e
	}
	aoP = Fn10839(m)
	a = m.M
	if aoP < 0 {
		goto e
	}
	aoQ = Fn10840(m)
	a = m.M
	if aoQ < 0 {
		goto e
	}
	aoR = Fn10841(m)
	a = m.M
	if aoR < 0 {
		goto e
	}
	aoS = Fn10842(m)
	a = m.M
	if aoS < 0 {
		goto e
	}
	aoT = Fn10843(m)
	a = m.M
	if aoT < 0 {
		goto e
	}
	aoU = Fn10844(m)
	a = m.M
	if aoU < 0 {
		goto e
	}
	aoV = Fn10845(m)
	a = m.M
	if aoV < 0 {
		goto e
	}
	aoW = Fn10846(m)
	a = m.M
	if aoW < 0 {
		goto e
	}
	aoX = Fn10847(m)
	a = m.M
	if aoX < 0 {
		goto e
	}
	aoY = Fn10848(m)
	a = m.M
	if aoY < 0 {
		goto e
	}
	aoZ = Fn10849(m)
	a = m.M
	if aoZ < 0 {
		goto e
	}
	fi = 1
	ao0 = Fn10850(m)
	a = m.M
	if !(0 <= ao0) {
		A = fi
		B = 1
		goto b
	}
	ao1 = m.G1
	ao2 = *(*int32)(unsafe.Add(a, uint32(ao1)+uint32(_consts[12])))
	yu = 0
	kq = Fn10851(m, ao2, yu, yu)
	a = m.M
	if kq == 0 {
		A = fi
		B = 11
		goto b
	}
	yv = 0
	yw = m.G1
	ao3 = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[1])))
	ao4 = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[12])))
	ao5 = m.Env.PyDict_SetItem(m, ao3, ao4, kq)
	a = m.M
	if yv <= ao5 {
		goto lf
	}
	amm = 11
	amn = kq
	amo = yv
lg:
	a8 = amm
	a9 = amn
	ba = 0
	bb = amo
j:
	qC = a8
	qD = a9
	qE = ba
	qF = bb
	qG = 0
D:
	aD = qC
	aE = qD
	aF = qE
	aG = 0
	aH = qF
	aI = qG
g:
	qH = aD
	qI = aE
	qJ = 0
	qK = aF
	qL = aG
	qM = aH
	qN = aI
E:
	xh = qH
	xi = qI
	xj = qJ
	xk = qK
	xl = qL
	xm = qM
	xn = qN
	xo = 0
ao:
	amp = 0
	xp = xh
	xq = xi
	xr = xj
	xs = xk
	xt = xl
	xu = xm
	xv = xn
	xw = amp
	xx = xo
	xy = amp
ap:
	amq = 0
	amr = xp
	ams = xq
	amt = xr
	amu = xs
	amv = xt
	amw = xu
	amx = xv
	amy = xw
	amz = xx
	amA = xy
	amB = amq
	amC = amq
lh:
	amD = amr
	amE = ams
	amF = amt
	amG = amu
	amH = amv
	amI = amw
	amJ = amx
	amK = amy
	amL = amz
	amM = amA
	amN = amB
	amO = amC
	amP = 0
li:
	amQ = amD
	amR = amE
	amS = amF
	amT = amG
	amU = amH
	amV = amI
	amW = amJ
	amX = amK
	amY = amL
	amZ = amM
	am0 = amN
	am1 = amO
	am2 = 0
	am3 = amP
lj:
	me = amQ
	mf = amR
	mg = amS
	mh = amT
	mi = amU
	mj = amV
	mk = amW
	ml = amX
	mm = amY
	mn = amZ
	mo = am0
	mp = am1
	mq = 0
	mr = am2
	ms = am3
y:
	xz = 0
	E = me
	z = mf
	F = mg
	G = mh
	H = mi
	I = mj
	J = mk
	K = ml
	L = xz
	N = mm
	O = mn
	P = mo
	Q = mp
	R = xz
	S = xz
	T = mq
	U = mr
	V = ms
c:
	am4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am4 {
		goto aq
	}
	am5 = am4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = am5
	if am5 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aq:
	if I == 0 {
		qO = E
		qP = F
		qQ = G
		qR = H
		qS = J
		qT = K
		qU = L
		qV = N
		qW = O
		qX = P
		qY = Q
		qZ = R
		q0 = S
		q1 = T
		q2 = U
		q3 = V
		goto K
	}
	gQ = E
	gR = F
	gS = G
	gT = H
	gU = I
	gV = J
	gW = K
	gX = L
	gY = N
	gZ = O
	g0 = P
	g1 = Q
	g2 = R
	g3 = S
	g4 = T
	g5 = U
	g6 = V
z:
	am6 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < am6 {
		qO = gQ
		qP = gR
		qQ = gS
		qR = gT
		qS = gV
		qT = gW
		qU = gX
		qV = gY
		qW = gZ
		qX = g0
		qY = g1
		qZ = g2
		q0 = g3
		q1 = g4
		q2 = g5
		q3 = g6
		goto K
	}
	am7 = am6 + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = am7
	if am7 != 0 {
		qO = gQ
		qP = gR
		qQ = gS
		qR = gT
		qS = gV
		qT = gW
		qU = gX
		qV = gY
		qW = gZ
		qX = g0
		qY = g1
		qZ = g2
		q0 = g3
		q1 = g4
		q2 = g5
		q3 = g6
		goto K
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
	qO = gQ
	qP = gR
	qQ = gS
	qR = gT
	qS = gV
	qT = gW
	qU = gX
	qV = gY
	qW = gZ
	qX = g0
	qY = g1
	qZ = g2
	q0 = g3
	q1 = g4
	q2 = g5
	q3 = g6
K:
	if qQ == 0 {
		q4 = qO
		q5 = qP
		q6 = qR
		q7 = qS
		q8 = qT
		q9 = qU
		ra = qV
		rb = qW
		rc = qX
		rd = qY
		re = qZ
		rf = q0
		rg = q1
		rh = q2
		ri = q3
		goto L
	}
	ai = qO
	aj = qP
	ak = qQ
	al = qR
	am = qS
	an = qT
	ao = qU
	ap = qV
	aq = qW
	ar = qX
	as = qY
	at = qZ
	au = q0
	av = q1
	aw = q2
	ax = q3
f:
	am8 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < am8 {
		q4 = ai
		q5 = aj
		q6 = al
		q7 = am
		q8 = an
		q9 = ao
		ra = ap
		rb = aq
		rc = ar
		rd = as
		re = at
		rf = au
		rg = av
		rh = aw
		ri = ax
		goto L
	}
	am9 = am8 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = am9
	if am9 != 0 {
		q4 = ai
		q5 = aj
		q6 = al
		q7 = am
		q8 = an
		q9 = ao
		ra = ap
		rb = aq
		rc = ar
		rd = as
		re = at
		rf = au
		rg = av
		rh = aw
		ri = ax
		goto L
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	q4 = ai
	q5 = aj
	q6 = al
	q7 = am
	q8 = an
	q9 = ao
	ra = ap
	rb = aq
	rc = ar
	rd = as
	re = at
	rf = au
	rg = av
	rh = aw
	ri = ax
L:
	if q7 == 0 {
		rj = q4
		kf = q5
		kg = q6
		kh = q8
		rk = q9
		ki = ra
		kj = rb
		rl = rc
		rm = rd
		rn = re
		ro = rf
		rp = rg
		rq = rh
		rr = ri
		goto M
	}
	e = q4
	f = q5
	g = q6
	h = q7
	i = q8
	j = q9
	k = ra
	l = rb
	n = rc
	o = rd
	p = re
	q = rf
	r = rg
	s = rh
	t = ri
a:
	ana = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ana {
		rj = e
		kf = f
		kg = g
		kh = i
		rk = j
		ki = k
		kj = l
		rl = n
		rm = o
		rn = p
		ro = q
		rp = r
		rq = s
		rr = t
		goto M
	}
	anb = ana + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = anb
	if anb != 0 {
		rj = e
		kf = f
		kg = g
		kh = i
		rk = j
		ki = k
		kj = l
		rl = n
		rm = o
		rn = p
		ro = q
		rp = r
		rq = s
		rr = t
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	rj = e
	kf = f
	kg = g
	kh = i
	rk = j
	ki = k
	kj = l
	rl = n
	rm = o
	rn = p
	ro = q
	rp = r
	rq = s
	rr = t
M:
	if kg == 0 {
		goto N
	}
	anc = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < anc {
		goto N
	}
	and = anc + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = and
	if and != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
N:
	if kf == 0 {
		goto O
	}
	ane = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < ane {
		goto O
	}
	anf = ane + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = anf
	if anf != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
O:
	if ki == 0 {
		goto P
	}
	ang = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < ang {
		goto P
	}
	anh = ang + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = anh
	if anh != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
P:
	if kj == 0 {
		goto Q
	}
	ani = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < ani {
		goto Q
	}
	anj = ani + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = anj
	if anj != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
Q:
	if kh == 0 {
		goto R
	}
	ank = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < ank {
		goto R
	}
	anl = ank + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = anl
	if anl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, kh)
	a = m.M
R:
	if rl == 0 {
		rs = rj
		rt = rk
		kk = rm
		ru = rn
		rv = ro
		rw = rp
		rx = rq
		kl = rr
		goto S
	}
	sW = rj
	sX = rk
	sY = rl
	sZ = rm
	s0 = rn
	s1 = ro
	s2 = rp
	s3 = rq
	s4 = rr
lk:
	anm = *(*int32)(unsafe.Add(a, uint32(sY)))
	if 1073741823 < anm {
		rs = sW
		rt = sX
		kk = sZ
		ru = s0
		rv = s1
		rw = s2
		rx = s3
		kl = s4
		goto S
	}
	ann = anm + -1
	*(*int32)(unsafe.Add(a, uint32(sY))) = ann
	if ann != 0 {
		rs = sW
		rt = sX
		kk = sZ
		ru = s0
		rv = s1
		rw = s2
		rx = s3
		kl = s4
		goto S
	}
	m.Env.X_Py_Dealloc(m, sY)
	a = m.M
	rs = sW
	rt = sX
	kk = sZ
	ru = s0
	rv = s1
	rw = s2
	rx = s3
	kl = s4
S:
	if kk == 0 {
		goto T
	}
	ano = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < ano {
		goto T
	}
	anp = ano + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = anp
	if anp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
T:
	if kl == 0 {
		goto U
	}
	anq = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < anq {
		goto U
	}
	anr = anq + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = anr
	if anr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, kl)
	a = m.M
U:
	if rx == 0 {
		ry = rs
		rz = rt
		rA = ru
		rB = rv
		rC = rw
		goto V
	}
	s5 = rs
	s6 = rt
	s7 = ru
	s8 = rv
	s9 = rw
	ta = rx
ll:
	ans = *(*int32)(unsafe.Add(a, uint32(ta)))
	if 1073741823 < ans {
		ry = s5
		rz = s6
		rA = s7
		rB = s8
		rC = s9
		goto V
	}
	ant = ans + -1
	*(*int32)(unsafe.Add(a, uint32(ta))) = ant
	if ant != 0 {
		ry = s5
		rz = s6
		rA = s7
		rB = s8
		rC = s9
		goto V
	}
	m.Env.X_Py_Dealloc(m, ta)
	a = m.M
	ry = s5
	rz = s6
	rA = s7
	rB = s8
	rC = s9
V:
	xA = 0
	if rC == xA {
		rD = ry
		rE = xA
		rF = rz
		rG = rA
		rH = rB
		goto W
	}
	g7 = ry
	g8 = xA
	g9 = rz
	ha = rA
	hb = rB
	hc = rC
A:
	anu = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < anu {
		rD = g7
		rE = g8
		rF = g9
		rG = ha
		rH = hb
		goto W
	}
	anv = anu + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = anv
	if anv != 0 {
		rD = g7
		rE = g8
		rF = g9
		rG = ha
		rH = hb
		goto W
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
	rD = g7
	rE = g8
	rF = g9
	rG = ha
	rH = hb
W:
	if rH == 0 {
		rI = rD
		rJ = rE
		km = rF
		kn = rG
		goto X
	}
	tb = rD
	tc = rE
	td = rF
	te = rG
	tf = rH
lm:
	anw = *(*int32)(unsafe.Add(a, uint32(tf)))
	if 1073741823 < anw {
		rI = tb
		rJ = tc
		km = td
		kn = te
		goto X
	}
	anx = anw + -1
	*(*int32)(unsafe.Add(a, uint32(tf))) = anx
	if anx != 0 {
		rI = tb
		rJ = tc
		km = td
		kn = te
		goto X
	}
	m.Env.X_Py_Dealloc(m, tf)
	a = m.M
	rI = tb
	rJ = tc
	km = td
	kn = te
X:
	if kn == 0 {
		goto Y
	}
	anz = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < anz {
		goto Y
	}
	anA = anz + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = anA
	if anA != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
Y:
	if km == 0 {
		goto Z
	}
	anB = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < anB {
		goto Z
	}
	anC = anB + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = anC
	if anC != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, km)
	a = m.M
Z:
	if rJ == 0 {
		A = fi
		B = rI
		goto b
	}
	tg = rI
	th = rJ
ln:
	anD = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < anD {
		A = fi
		B = tg
		goto b
	}
	anE = anD + -1
	*(*int32)(unsafe.Add(a, uint32(th))) = anE
	if anE != 0 {
		A = fi
		B = tg
		goto b
	}
	m.Env.X_Py_Dealloc(m, th)
	a = m.M
	A = fi
	B = tg
	goto b
lf:
	yx = *(*int32)(unsafe.Add(a, uint32(kq)))
	if 1073741823 < yx {
		goto ar
	}
	yy = yx + -1
	*(*int32)(unsafe.Add(a, uint32(kq))) = yy
	if yy != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, kq)
	a = m.M
ar:
	tG = m.G1
	ao6 = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[1])))
	ao7 = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[13])))
	ao8 = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[14])))
	ao9 = m.Env.PyDict_SetItem(m, ao6, ao7, ao8)
	a = m.M
	if !(0 <= ao9) {
		A = fi
		B = 13
		goto b
	}
	tH = m.G1
	apa = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[1])))
	apb = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[15])))
	apc = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[16])))
	apd = m.Env.PyDict_SetItem(m, apa, apb, apc)
	a = m.M
	if !(0 <= apd) {
		A = fi
		B = 14
		goto b
	}
	ape = m.G39
	apf = *(*int32)(unsafe.Add(a, uint32(ape)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = apf
	aU = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aU == 0 {
		A = 1
		B = 17
		goto b
	}
	yz = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < yz {
		goto lo
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = yz + 1
lo:
	rU = 17
	bs = Fn10852(m, aU)
	a = m.M
	if bs == 0 {
		a8 = rU
		a9 = aU
		ba = 0
		bb = aU
		goto j
	}
	yA = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < yA {
		goto as
	}
	yB = yA + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = yB
	if yB != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
as:
	yC = 0
	cR = Fn10853(m, bs)
	a = m.M
	if cR != 0 {
		goto lp
	}
	yD = 0
	qw = rU
	qx = aU
	qy = bs
	qz = yD
	qA = yD
	qB = yC
F:
	sV = 0
	xp = qw
	xq = qx
	xr = sV
	xs = qy
	xt = sV
	xu = qz
	xv = qA
	xw = qB
	xx = sV
	xy = sV
	goto ap
lp:
	tI = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[17])))
	apg = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[18])))
	aph = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[19])))
	dQ = Fn10854(m, cR, bs, yE, yE, apg, aph)
	a = m.M
	if dQ == 0 {
		qw = rU
		qx = aU
		qy = bs
		qz = cR
		qA = 0
		qB = yC
		goto F
	}
	if bs == aU {
		goto lq
	}
	yF = 0
	api = m.G1
	apj = m.Env.PyDict_SetItemString(m, dQ, api+79663, aU)
	a = m.M
	if apj < yF {
		qw = rU
		qx = aU
		qy = bs
		qz = cR
		qA = dQ
		qB = yF
		goto F
	}
lq:
	yG = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < yG {
		goto at
	}
	yH = yG + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = yH
	if yH != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
at:
	apk = m.G1
	apl = *(*int32)(unsafe.Add(a, uint32(apk)+uint32(_consts[17])))
	he = Fn10855(m, cR, apl, bs, dQ)
	a = m.M
	if he != 0 {
		goto lr
	}
	aM = 17
	aN = bs
	aO = cR
	aP = dQ
h:
	hH = 0
	alA = aM
	alB = hH
	alC = aN
	alD = hH
	alE = aO
	alF = aP
	alG = hH
	alH = hH
	alI = hH
	alJ = hH
	alK = hH
ls:
	xa = 0
	alL = alA
	alM = alB
	alN = alC
	alO = alD
	alP = alE
	alQ = alF
	alR = alG
	alS = alH
	alT = alI
	alU = alJ
	alV = alK
	alW = xa
	alX = xa
	alY = xa
lt:
	xb = 0
	gQ = alL
	gR = alM
	gS = alN
	gT = alO
	gU = alP
	gV = alQ
	gW = alR
	gX = xb
	gY = alS
	gZ = alT
	g0 = alU
	g1 = alV
	g2 = xb
	g3 = xb
	g4 = alW
	g5 = alX
	g6 = alY
	goto z
au:
	aml = 0
	e = al8
	f = al9
	g = ama
	h = amb
	i = amc
	j = aml
	k = amd
	l = ame
	n = amf
	o = amg
	p = aml
	q = amh
	r = ami
	s = amj
	t = amk
	goto a
p:
	al8 = j3
	al9 = j4
	ama = j5
	amb = j6
	amc = j7
	amd = j8
	ame = j9
	amf = ka
	amg = kb
	amh = 0
	ami = kc
	amj = kd
	amk = ke
	goto au
av:
	md = 0
	j3 = al2
	j4 = al3
	j5 = al4
	j6 = al5
	j7 = md
	j8 = al6
	j9 = al7
	ka = md
	kb = md
	kc = md
	kd = md
	ke = md
	goto p
aa:
	al2 = xc
	al3 = xd
	al4 = xe
	al5 = xf
	al6 = xg
	al7 = 0
	goto av
l:
	xc = fe
	xd = ff
	xe = fg
	xf = fh
	xg = 0
	goto aa
i:
	fe = a5
	ff = 0
	fg = a6
	fh = a7
	goto l
aw:
	bN = 0
	e = 386
	f = bN
	g = bN
	h = u
	i = bN
	j = bN
	k = bN
	l = bN
	n = bN
	o = bN
	p = bN
	q = bN
	r = bN
	s = bN
	t = bN
	goto a
ax:
	bM = 0
	e = 391
	f = bM
	g = bM
	h = u
	i = bM
	j = bM
	k = bM
	l = bM
	n = bM
	o = bM
	p = bM
	q = bM
	r = bM
	s = bM
	t = bM
	goto a
ay:
	bL = 0
	e = 396
	f = bL
	g = bL
	h = u
	i = bL
	j = bL
	k = bL
	l = bL
	n = bL
	o = bL
	p = bL
	q = bL
	r = bL
	s = bL
	t = bL
	goto a
q:
	ck = 0
	ai = jZ
	aj = ck
	ak = j0
	al = ck
	am = j1
	an = ck
	ao = j2
	ap = ck
	aq = ck
	ar = ck
	as = ck
	at = ck
	au = ck
	av = ck
	aw = ck
	ax = ck
	goto f
az:
	al1 = 0
	fe = alZ
	ff = al1
	fg = al1
	fh = al0
	goto l
lu:
	if ay == aW {
		goto aA
	}
	Bt = 0
	atz = m.G1
	atA = m.Env.PyDict_SetItemString(m, C, atz+79663, aW)
	a = m.M
	if Bt <= atA {
		goto aA
	}
	qH = 556
	qI = C
	qJ = Bt
	qK = ay
	qL = 0
	qM = aW
	qN = aB
	goto E
lr:
	apm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, he)
	a = m.M
	yI = 0
	yJ = m.G1
	apn = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[1])))
	apo = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[17])))
	app = m.Env.PyDict_SetItem(m, apn, apo, he)
	a = m.M
	if !(yI <= app) {
		aD = 17
		aE = he
		aF = bs
		aG = yI
		aH = cR
		aI = dQ
		goto g
	}
	yK = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < yK {
		goto aB
	}
	yL = yK + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = yL
	if yL != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
aB:
	yM = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < yM {
		goto aC
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(dQ))) = yN
	if yN != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
aC:
	yO = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < yO {
		goto aD
	}
	yP = yO + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = yP
	if yP != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
aD:
	yQ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < yQ {
		goto aE
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = yR
	if yR != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
aE:
	apq = m.G39
	apr = *(*int32)(unsafe.Add(a, uint32(apq)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = apr
	aV = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aV == 0 {
		A = 1
		B = 21
		goto b
	}
	yS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < yS {
		goto lv
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = yS + 1
lv:
	bt = Fn10852(m, aV)
	a = m.M
	if bt == 0 {
		aM = 21
		aN = aV
		aO = aV
		aP = 0
		goto h
	}
	yT = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < yT {
		goto aF
	}
	yU = yT + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = yU
	if yU != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aF:
	cS = Fn10853(m, bt)
	a = m.M
	if cS == 0 {
		jZ = 21
		j0 = aV
		j1 = bt
		j2 = 0
		goto q
	}
	tJ = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[20])))
	aps = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[18])))
	apt = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[21])))
	dR = Fn10854(m, cS, bt, yV, yV, aps, apt)
	a = m.M
	if dR == 0 {
		aM = 21
		aN = aV
		aO = cS
		aP = bt
		goto h
	}
	if bt == aV {
		goto lw
	}
	yW = 0
	apu = m.G1
	apv = m.Env.PyDict_SetItemString(m, dR, apu+79663, aV)
	a = m.M
	if !(yW <= apv) {
		aD = 21
		aE = dR
		aF = aV
		aG = yW
		aH = cS
		aI = bt
		goto g
	}
lw:
	yX = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < yX {
		goto aG
	}
	yY = yX + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = yY
	if yY != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
aG:
	yZ = 21
	apw = m.G1
	apx = *(*int32)(unsafe.Add(a, uint32(apw)+uint32(_consts[20])))
	hf = Fn10855(m, cS, apx, bt, dR)
	a = m.M
	if hf == 0 {
		qC = yZ
		qD = dR
		qE = 0
		qF = cS
		qG = bt
		goto D
	}
	apy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hf)
	a = m.M
	y0 = 0
	y1 = m.G1
	apz = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[1])))
	apA = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[20])))
	apB = m.Env.PyDict_SetItem(m, apz, apA, hf)
	a = m.M
	if !(y0 <= apB) {
		qw = yZ
		qx = dR
		qy = hf
		qz = cS
		qA = bt
		qB = y0
		goto F
	}
	y2 = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < y2 {
		goto aH
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = y3
	if y3 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
aH:
	y4 = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < y4 {
		goto aI
	}
	y5 = y4 + -1
	*(*int32)(unsafe.Add(a, uint32(dR))) = y5
	if y5 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
aI:
	y6 = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < y6 {
		goto aJ
	}
	y7 = y6 + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = y7
	if y7 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
aJ:
	y8 = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < y8 {
		goto aK
	}
	y9 = y8 + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = y9
	if y9 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
aK:
	tK = 0
	mw = m.G1
	apC = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[22])))
	apD = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[18])))
	apE = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[1])))
	apF = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[23])))
	hg = Fn10856(m, mw+855248, tK, apC, tK, apD, apE, apF)
	a = m.M
	if hg == 0 {
		A = 1
		B = 25
		goto b
	}
	apG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hg)
	a = m.M
	za = m.G1
	apH = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[1])))
	apI = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[22])))
	apJ = m.Env.PyDict_SetItem(m, apH, apI, hg)
	a = m.M
	if !(0 <= apJ) {
		a5 = 25
		a6 = tK
		a7 = hg
		goto i
	}
	zb = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < zb {
		goto aL
	}
	zc = zb + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = zc
	if zc != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
aL:
	mx = m.G1
	zd = 0
	apK = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[24])))
	apL = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[18])))
	apM = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[1])))
	apN = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[25])))
	fj = Fn10856(m, mx+855264, zd, apK, zd, apL, apM, apN)
	a = m.M
	if fj == 0 {
		A = 1
		B = 54
		goto b
	}
	apO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fj)
	a = m.M
	apP = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(apP)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(fj)+64)) = tL
	ze = *(*int32)(unsafe.Add(a, uint32(tL)))
	if 1073741823 < ze {
		goto lx
	}
	*(*int32)(unsafe.Add(a, uint32(tL))) = ze + 1
lx:
	zf = 0
	zg = m.G1
	apQ = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[1])))
	apR = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[24])))
	apS = m.Env.PyDict_SetItem(m, apQ, apR, fj)
	a = m.M
	if !(zf <= apS) {
		a5 = 54
		a6 = zf
		a7 = fj
		goto i
	}
	zh = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < zh {
		goto aM
	}
	zi = zh + -1
	*(*int32)(unsafe.Add(a, uint32(fj))) = zi
	if zi != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
aM:
	tM = 0
	my = m.G1
	apT = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[27])))
	apU = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[18])))
	apV = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[1])))
	apW = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[28])))
	hh = Fn10856(m, my+855280, tM, apT, tM, apU, apV, apW)
	a = m.M
	if hh == 0 {
		A = 1
		B = 83
		goto b
	}
	apX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hh)
	a = m.M
	zj = m.G1
	apY = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[1])))
	apZ = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[27])))
	ap0 = m.Env.PyDict_SetItem(m, apY, apZ, hh)
	a = m.M
	if !(0 <= ap0) {
		a5 = 83
		a6 = tM
		a7 = hh
		goto i
	}
	zk = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < zk {
		goto aN
	}
	zl = zk + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = zl
	if zl != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
aN:
	tN = 0
	mz = m.G1
	ap1 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[29])))
	ap2 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[18])))
	ap3 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[1])))
	ap4 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[30])))
	hi = Fn10856(m, mz+855296, tN, ap1, tN, ap2, ap3, ap4)
	a = m.M
	if hi == 0 {
		A = 1
		B = 117
		goto b
	}
	ap5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hi)
	a = m.M
	zm = m.G1
	ap6 = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[1])))
	ap7 = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[29])))
	ap8 = m.Env.PyDict_SetItem(m, ap6, ap7, hi)
	a = m.M
	if !(0 <= ap8) {
		a5 = 117
		a6 = tN
		a7 = hi
		goto i
	}
	zn = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < zn {
		goto aO
	}
	zo = zn + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = zo
	if zo != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
aO:
	tO = 0
	mA = m.G1
	ap9 = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[31])))
	aqa = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[18])))
	aqb = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[1])))
	aqc = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[32])))
	hj = Fn10856(m, mA+855312, tO, ap9, tO, aqa, aqb, aqc)
	a = m.M
	if hj == 0 {
		A = 1
		B = 137
		goto b
	}
	aqd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hj)
	a = m.M
	zp = m.G1
	aqe = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[1])))
	aqf = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[31])))
	aqg = m.Env.PyDict_SetItem(m, aqe, aqf, hj)
	a = m.M
	if !(0 <= aqg) {
		a5 = 137
		a6 = tO
		a7 = hj
		goto i
	}
	zq = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < zq {
		goto aP
	}
	zr = zq + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = zr
	if zr != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
aP:
	tP = 0
	mB = m.G1
	aqh = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[33])))
	aqi = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[18])))
	aqj = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[1])))
	aqk = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[34])))
	hk = Fn10856(m, mB+855328, tP, aqh, tP, aqi, aqj, aqk)
	a = m.M
	if hk == 0 {
		A = 1
		B = 153
		goto b
	}
	aql = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hk)
	a = m.M
	zs = m.G1
	aqm = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[1])))
	aqn = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[33])))
	aqo = m.Env.PyDict_SetItem(m, aqm, aqn, hk)
	a = m.M
	if !(0 <= aqo) {
		a5 = 153
		a6 = tP
		a7 = hk
		goto i
	}
	zt = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < zt {
		goto aQ
	}
	zu = zt + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = zu
	if zu != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
aQ:
	tQ = 0
	mC = m.G1
	aqp = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[35])))
	aqq = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[18])))
	aqr = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[1])))
	aqs = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[36])))
	hl = Fn10856(m, mC+855344, tQ, aqp, tQ, aqq, aqr, aqs)
	a = m.M
	if hl == 0 {
		A = 1
		B = 161
		goto b
	}
	aqt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hl)
	a = m.M
	zv = m.G1
	aqu = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[1])))
	aqv = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[35])))
	aqw = m.Env.PyDict_SetItem(m, aqu, aqv, hl)
	a = m.M
	if !(0 <= aqw) {
		a5 = 161
		a6 = tQ
		a7 = hl
		goto i
	}
	zw = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < zw {
		goto aR
	}
	zx = zw + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = zx
	if zx != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
aR:
	tR = 0
	mD = m.G1
	aqx = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[37])))
	aqy = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[18])))
	aqz = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[1])))
	aqA = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[38])))
	hm = Fn10856(m, mD+855360, tR, aqx, tR, aqy, aqz, aqA)
	a = m.M
	if hm == 0 {
		A = 1
		B = 181
		goto b
	}
	aqB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hm)
	a = m.M
	zy = m.G1
	aqC = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[1])))
	aqD = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[37])))
	aqE = m.Env.PyDict_SetItem(m, aqC, aqD, hm)
	a = m.M
	if !(0 <= aqE) {
		a5 = 181
		a6 = tR
		a7 = hm
		goto i
	}
	zz = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < zz {
		goto aS
	}
	zA = zz + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = zA
	if zA != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
aS:
	tS = 0
	mE = m.G1
	aqF = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[39])))
	aqG = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[18])))
	aqH = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[1])))
	aqI = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[40])))
	hn = Fn10856(m, mE+855376, tS, aqF, tS, aqG, aqH, aqI)
	a = m.M
	if hn == 0 {
		A = 1
		B = 197
		goto b
	}
	aqJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hn)
	a = m.M
	zB = m.G1
	aqK = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[1])))
	aqL = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[39])))
	aqM = m.Env.PyDict_SetItem(m, aqK, aqL, hn)
	a = m.M
	if !(0 <= aqM) {
		a5 = 197
		a6 = tS
		a7 = hn
		goto i
	}
	zC = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < zC {
		goto aT
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = zD
	if zD != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
aT:
	tT = 0
	mF = m.G1
	aqN = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[41])))
	aqO = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[18])))
	aqP = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[1])))
	aqQ = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[42])))
	ho = Fn10856(m, mF+855392, tT, aqN, tT, aqO, aqP, aqQ)
	a = m.M
	if ho == 0 {
		A = 1
		B = 252
		goto b
	}
	aqR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ho)
	a = m.M
	zE = m.G1
	aqS = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[1])))
	aqT = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[41])))
	aqU = m.Env.PyDict_SetItem(m, aqS, aqT, ho)
	a = m.M
	if !(0 <= aqU) {
		a5 = 252
		a6 = tT
		a7 = ho
		goto i
	}
	zF = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < zF {
		goto aU
	}
	zG = zF + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = zG
	if zG != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
aU:
	tU = 0
	mG = m.G1
	aqV = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[43])))
	aqW = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[18])))
	aqX = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[1])))
	aqY = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[44])))
	hp = Fn10856(m, mG+855408, tU, aqV, tU, aqW, aqX, aqY)
	a = m.M
	if hp == 0 {
		A = 1
		B = 301
		goto b
	}
	aqZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hp)
	a = m.M
	zH = m.G1
	aq0 = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[1])))
	aq1 = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[43])))
	aq2 = m.Env.PyDict_SetItem(m, aq0, aq1, hp)
	a = m.M
	if !(0 <= aq2) {
		a5 = 301
		a6 = tU
		a7 = hp
		goto i
	}
	zI = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < zI {
		goto aV
	}
	zJ = zI + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = zJ
	if zJ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
aV:
	tV = 0
	mH = m.G1
	aq3 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[45])))
	aq4 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[18])))
	aq5 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[1])))
	aq6 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[46])))
	hq = Fn10856(m, mH+855424, tV, aq3, tV, aq4, aq5, aq6)
	a = m.M
	if hq == 0 {
		A = 1
		B = 355
		goto b
	}
	aq7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hq)
	a = m.M
	zK = m.G1
	aq8 = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[1])))
	aq9 = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[45])))
	ara = m.Env.PyDict_SetItem(m, aq8, aq9, hq)
	a = m.M
	if !(0 <= ara) {
		a5 = 355
		a6 = tV
		a7 = hq
		goto i
	}
	zL = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < zL {
		goto aW
	}
	zM = zL + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = zM
	if zM != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
aW:
	rV = m.G1
	arb = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[4])))
	zN = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[47])))
	arc = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[18])))
	ard = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[48])))
	u = Fn10854(m, 0, arb, zN, zN, arc, ard)
	a = m.M
	if u == 0 {
		A = 1
		B = 380
		goto b
	}
	are = *(*int32)(unsafe.Add(a, uint32(u)+4))
	arf = m.G23
	zO = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[4])))
	zQ = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[49])))
	if are != arf {
		goto ly
	}
	arg = m.Env.PyDict_SetItem(m, u, zQ, zP)
	a = m.M
	zR = arg
lz:
	zS = 0
	if zS <= zR {
		goto lA
	}
	a5 = 384
	a6 = zS
	a7 = u
	goto i
ly:
	arh = m.Env.PyObject_SetItem(m, u, zQ, zP)
	a = m.M
	zR = arh
	goto lz
lA:
	mI = m.G1
	tW = 0
	ari = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[50])))
	arj = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[18])))
	ark = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[1])))
	arl = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[51])))
	kr = Fn10856(m, mI+855440, tW, ari, tW, arj, ark, arl)
	a = m.M
	if kr == tW {
		goto aw
	}
	arm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kr
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	arn = m.G1
	aro = *(*int32)(unsafe.Add(a, uint32(arn)+uint32(_consts[52])))
	hr = Fn10857(m, aro, b+52, -2147483647)
	a = m.M
	zT = *(*int32)(unsafe.Add(a, uint32(kr)))
	if 1073741823 < zT {
		goto aX
	}
	zU = zT + -1
	*(*int32)(unsafe.Add(a, uint32(kr))) = zU
	if zU != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, kr)
	a = m.M
aX:
	if hr == 0 {
		goto aw
	}
	arp = *(*int32)(unsafe.Add(a, uint32(u)+4))
	arq = m.G23
	arr = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(arr)+uint32(_consts[53])))
	if arp != arq {
		goto lB
	}
	ars = m.Env.PyDict_SetItem(m, u, zV, hr)
	a = m.M
	zW = ars
lC:
	zX = 0
	if zX <= zW {
		goto lD
	}
	aM = 386
	aN = zX
	aO = hr
	aP = u
	goto h
lB:
	art = m.Env.PyObject_SetItem(m, u, zV, hr)
	a = m.M
	zW = art
	goto lC
lD:
	zY = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < zY {
		goto aY
	}
	zZ = zY + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = zZ
	if zZ != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
aY:
	mJ = m.G1
	tX = 0
	aru = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[54])))
	arv = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[18])))
	arw = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[1])))
	arx = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[55])))
	ks = Fn10856(m, mJ+855456, tX, aru, tX, arv, arw, arx)
	a = m.M
	if ks == tX {
		goto ax
	}
	ary = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ks)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ks
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	arz = m.G1
	arA = *(*int32)(unsafe.Add(a, uint32(arz)+uint32(_consts[52])))
	hs = Fn10857(m, arA, b+52, -2147483647)
	a = m.M
	z0 = *(*int32)(unsafe.Add(a, uint32(ks)))
	if 1073741823 < z0 {
		goto aZ
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(ks))) = z1
	if z1 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
aZ:
	if hs == 0 {
		goto ax
	}
	arB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	arC = m.G23
	arD = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(arD)+uint32(_consts[56])))
	if arB != arC {
		goto lE
	}
	arE = m.Env.PyDict_SetItem(m, u, z2, hs)
	a = m.M
	z3 = arE
lF:
	z4 = 0
	if z4 <= z3 {
		goto lG
	}
	aM = 391
	aN = z4
	aO = hs
	aP = u
	goto h
lE:
	arF = m.Env.PyObject_SetItem(m, u, z2, hs)
	a = m.M
	z3 = arF
	goto lF
lG:
	z5 = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < z5 {
		goto a0
	}
	z6 = z5 + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = z6
	if z6 != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
a0:
	mK = m.G1
	tY = 0
	arG = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[57])))
	arH = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[18])))
	arI = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[1])))
	arJ = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[58])))
	kt = Fn10856(m, mK+855472, tY, arG, tY, arH, arI, arJ)
	a = m.M
	if kt == tY {
		goto ay
	}
	arK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kt
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	arL = m.G1
	arM = *(*int32)(unsafe.Add(a, uint32(arL)+uint32(_consts[52])))
	ht = Fn10857(m, arM, b+52, -2147483647)
	a = m.M
	z7 = *(*int32)(unsafe.Add(a, uint32(kt)))
	if 1073741823 < z7 {
		goto a1
	}
	z8 = z7 + -1
	*(*int32)(unsafe.Add(a, uint32(kt))) = z8
	if z8 != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, kt)
	a = m.M
a1:
	if ht == 0 {
		goto ay
	}
	arN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	arO = m.G23
	arP = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(arP)+uint32(_consts[59])))
	if arN != arO {
		goto lH
	}
	arQ = m.Env.PyDict_SetItem(m, u, z9, ht)
	a = m.M
	Aa = arQ
lI:
	Ab = 0
	if Ab <= Aa {
		goto lJ
	}
	aM = 396
	aN = Ab
	aO = ht
	aP = u
	goto h
lH:
	arR = m.Env.PyObject_SetItem(m, u, z9, ht)
	a = m.M
	Aa = arR
	goto lI
lJ:
	Ac = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < Ac {
		goto a2
	}
	Ad = Ac + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = Ad
	if Ad != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
a2:
	tZ = 0
	mL = m.G1
	arS = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[60])))
	arT = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[18])))
	arU = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[1])))
	arV = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[61])))
	fk = Fn10856(m, mL+855488, tZ, arS, tZ, arT, arU, arV)
	a = m.M
	if fk == 0 {
		a5 = 407
		a6 = tZ
		a7 = u
		goto i
	}
	arW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fk)
	a = m.M
	arX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	arY = m.G23
	arZ = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(arZ)+uint32(_consts[62])))
	if arX != arY {
		goto lK
	}
	ar0 = m.Env.PyDict_SetItem(m, u, Ae, fk)
	a = m.M
	Af = ar0
lL:
	Ag = 0
	if Ag <= Af {
		goto lM
	}
	aM = 407
	aN = Ag
	aO = fk
	aP = u
	goto h
lK:
	ar1 = m.Env.PyObject_SetItem(m, u, Ae, fk)
	a = m.M
	Af = ar1
	goto lL
lM:
	Ah = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < Ah {
		goto a3
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = Ai
	if Ai != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
a3:
	t0 = 0
	mM = m.G1
	ar2 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[63])))
	ar3 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[18])))
	ar4 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[1])))
	ar5 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[64])))
	fl = Fn10856(m, mM+855504, t0, ar2, t0, ar3, ar4, ar5)
	a = m.M
	if fl == 0 {
		a5 = 416
		a6 = t0
		a7 = u
		goto i
	}
	ar6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fl)
	a = m.M
	ar7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ar8 = m.G23
	ar9 = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(ar9)+uint32(_consts[65])))
	if ar7 != ar8 {
		goto lN
	}
	asa = m.Env.PyDict_SetItem(m, u, Aj, fl)
	a = m.M
	Ak = asa
lO:
	Al = 0
	if Al <= Ak {
		goto lP
	}
	aM = 416
	aN = Al
	aO = fl
	aP = u
	goto h
lN:
	asb = m.Env.PyObject_SetItem(m, u, Aj, fl)
	a = m.M
	Ak = asb
	goto lO
lP:
	Am = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < Am {
		goto a4
	}
	An = Am + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = An
	if An != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
a4:
	Ao = 0
	mN = m.G1
	asc = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[66])))
	asd = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[18])))
	ase = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[1])))
	asf = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[67])))
	hu = Fn10856(m, mN+855520, 2, asc, Ao, asd, ase, asf)
	a = m.M
	if hu == 0 {
		fe = 423
		ff = Ao
		fg = 0
		fh = u
		goto l
	}
	asg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hu)
	a = m.M
	hv = Fn10858(m, hu)
	a = m.M
	if hv == 0 {
		aM = 423
		aN = 0
		aO = hu
		aP = u
		goto h
	}
	Ap = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < Ap {
		goto a5
	}
	Aq = Ap + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = Aq
	if Aq != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
a5:
	ash = *(*int32)(unsafe.Add(a, uint32(u)+4))
	asi = m.G23
	asj = m.G1
	Ar = *(*int32)(unsafe.Add(a, uint32(asj)+uint32(_consts[68])))
	if ash != asi {
		goto lQ
	}
	ask = m.Env.PyDict_SetItem(m, u, Ar, hv)
	a = m.M
	As = ask
lR:
	At = 0
	if At <= As {
		goto lS
	}
	jZ = 423
	j0 = hv
	j1 = u
	j2 = At
	goto q
lQ:
	asl = m.Env.PyObject_SetItem(m, u, Ar, hv)
	a = m.M
	As = asl
	goto lR
lS:
	Au = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < Au {
		goto a6
	}
	Av = Au + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = Av
	if Av != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
a6:
	Aw = 0
	mO = m.G1
	asm = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[69])))
	asn = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[18])))
	aso = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[1])))
	asp = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[70])))
	hw = Fn10856(m, mO+855536, 2, asm, Aw, asn, aso, asp)
	a = m.M
	if hw == 0 {
		fe = 436
		ff = Aw
		fg = 0
		fh = u
		goto l
	}
	asq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hw)
	a = m.M
	hx = Fn10858(m, hw)
	a = m.M
	if hx == 0 {
		jZ = 436
		j0 = hw
		j1 = u
		j2 = 0
		goto q
	}
	Ax = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < Ax {
		goto a7
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = Ay
	if Ay != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
a7:
	asr = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ass = m.G23
	ast = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(ast)+uint32(_consts[71])))
	if asr != ass {
		goto lT
	}
	asu = m.Env.PyDict_SetItem(m, u, Az, hx)
	a = m.M
	AA = asu
lU:
	AB = 0
	if AB <= AA {
		goto lV
	}
	aM = 436
	aN = AB
	aO = hx
	aP = u
	goto h
lT:
	asv = m.Env.PyObject_SetItem(m, u, Az, hx)
	a = m.M
	AA = asv
	goto lU
lV:
	AC = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < AC {
		goto a8
	}
	AD = AC + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = AD
	if AD != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
a8:
	AE = 0
	mP = m.G1
	asw = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[72])))
	asx = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[18])))
	asy = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[1])))
	asz = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[73])))
	hy = Fn10856(m, mP+855552, 2, asw, AE, asx, asy, asz)
	a = m.M
	if hy == 0 {
		fe = 461
		ff = AE
		fg = 0
		fh = u
		goto l
	}
	asA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hy)
	a = m.M
	hz = Fn10858(m, hy)
	a = m.M
	if hz == 0 {
		aM = 461
		aN = 0
		aO = hy
		aP = u
		goto h
	}
	AF = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < AF {
		goto a9
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = AG
	if AG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
a9:
	asB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	asC = m.G23
	asD = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(asD)+uint32(_consts[74])))
	if asB != asC {
		goto lW
	}
	asE = m.Env.PyDict_SetItem(m, u, AH, hz)
	a = m.M
	AI = asE
lX:
	AJ = 0
	if AJ <= AI {
		goto lY
	}
	jZ = 461
	j0 = hz
	j1 = u
	j2 = AJ
	goto q
lW:
	asF = m.Env.PyObject_SetItem(m, u, AH, hz)
	a = m.M
	AI = asF
	goto lX
lY:
	AK = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < AK {
		goto ba
	}
	AL = AK + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = AL
	if AL != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
ba:
	AM = 0
	mQ = m.G1
	asG = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[75])))
	asH = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[18])))
	asI = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[1])))
	asJ = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[76])))
	hA = Fn10856(m, mQ+855568, 2, asG, AM, asH, asI, asJ)
	a = m.M
	if hA == 0 {
		fe = 466
		ff = AM
		fg = 0
		fh = u
		goto l
	}
	asK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hA)
	a = m.M
	hB = Fn10858(m, hA)
	a = m.M
	if hB == 0 {
		jZ = 466
		j0 = hA
		j1 = u
		j2 = 0
		goto q
	}
	AN = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < AN {
		goto bb
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = AO
	if AO != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
bb:
	asL = *(*int32)(unsafe.Add(a, uint32(u)+4))
	asM = m.G23
	asN = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(asN)+uint32(_consts[77])))
	if asL != asM {
		goto lZ
	}
	asO = m.Env.PyDict_SetItem(m, u, AP, hB)
	a = m.M
	AQ = asO
l0:
	AR = 0
	if AR <= AQ {
		goto l1
	}
	aM = 466
	aN = AR
	aO = hB
	aP = u
	goto h
lZ:
	asP = m.Env.PyObject_SetItem(m, u, AP, hB)
	a = m.M
	AQ = asP
	goto l0
l1:
	AS = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < AS {
		goto bc
	}
	AT = AS + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = AT
	if AT != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
bc:
	AU = 0
	mR = m.G1
	asQ = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[78])))
	asR = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[18])))
	asS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[1])))
	asT = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[79])))
	hC = Fn10856(m, mR+855584, 2, asQ, AU, asR, asS, asT)
	a = m.M
	if hC == 0 {
		fe = 491
		ff = AU
		fg = 0
		fh = u
		goto l
	}
	asU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hC)
	a = m.M
	hD = Fn10858(m, hC)
	a = m.M
	if hD == 0 {
		aM = 491
		aN = 0
		aO = hC
		aP = u
		goto h
	}
	AV = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < AV {
		goto bd
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = AW
	if AW != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
bd:
	asV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	asW = m.G23
	asX = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(asX)+uint32(_consts[80])))
	if asV != asW {
		goto l2
	}
	asY = m.Env.PyDict_SetItem(m, u, AX, hD)
	a = m.M
	AY = asY
l3:
	AZ = 0
	if AZ <= AY {
		goto l4
	}
	jZ = 491
	j0 = hD
	j1 = u
	j2 = AZ
	goto q
l2:
	asZ = m.Env.PyObject_SetItem(m, u, AX, hD)
	a = m.M
	AY = asZ
	goto l3
l4:
	A0 = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < A0 {
		goto be
	}
	A1 = A0 + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = A1
	if A1 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
be:
	A2 = 0
	mS = m.G1
	as0 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[81])))
	as1 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[18])))
	as2 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[1])))
	as3 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[82])))
	hE = Fn10856(m, mS+855600, 2, as0, A2, as1, as2, as3)
	a = m.M
	if hE == 0 {
		fe = 525
		ff = A2
		fg = 0
		fh = u
		goto l
	}
	as4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hE)
	a = m.M
	hF = Fn10858(m, hE)
	a = m.M
	if hF == 0 {
		jZ = 525
		j0 = hE
		j1 = u
		j2 = 0
		goto q
	}
	A3 = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < A3 {
		goto bf
	}
	A4 = A3 + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = A4
	if A4 != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
bf:
	as5 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	as6 = m.G23
	as7 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(as7)+uint32(_consts[83])))
	if as5 != as6 {
		goto l5
	}
	as8 = m.Env.PyDict_SetItem(m, u, A5, hF)
	a = m.M
	A6 = as8
l6:
	A7 = 0
	if A7 <= A6 {
		goto l7
	}
	aM = 525
	aN = A7
	aO = hF
	aP = u
	goto h
l5:
	as9 = m.Env.PyObject_SetItem(m, u, A5, hF)
	a = m.M
	A6 = as9
	goto l6
l7:
	A8 = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < A8 {
		goto bg
	}
	A9 = A8 + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = A9
	if A9 != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
bg:
	t1 = 0
	mT = m.G1
	ata = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[84])))
	atb = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[18])))
	atc = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[1])))
	atd = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[85])))
	fm = Fn10856(m, mT+855616, t1, ata, t1, atb, atc, atd)
	a = m.M
	if fm == 0 {
		fe = 549
		ff = t1
		fg = 0
		fh = u
		goto l
	}
	ate = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fm)
	a = m.M
	atf = *(*int32)(unsafe.Add(a, uint32(u)+4))
	atg = m.G23
	ath = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(ath)+uint32(_consts[86])))
	if atf != atg {
		goto l8
	}
	ati = m.Env.PyDict_SetItem(m, u, Ba, fm)
	a = m.M
	Bb = ati
l9:
	Bc = 0
	if Bc <= Bb {
		goto ma
	}
	aM = 549
	aN = Bc
	aO = fm
	aP = u
	goto h
l8:
	atj = m.Env.PyObject_SetItem(m, u, Ba, fm)
	a = m.M
	Bb = atj
	goto l9
ma:
	Bd = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < Bd {
		goto bh
	}
	Be = Bd + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = Be
	if Be != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
bh:
	Bf = m.G1
	atk = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[4])))
	atl = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[47])))
	atm = m.G10
	hG = Fn10855(m, atm, atl, atk, u)
	a = m.M
	if hG == 0 {
		alZ = 380
		al0 = u
		goto az
	}
	atn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hG)
	a = m.M
	Bg = 0
	Bh = m.G1
	ato = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[1])))
	atp = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[47])))
	atq = m.Env.PyDict_SetItem(m, ato, atp, hG)
	a = m.M
	if !(Bg <= atq) {
		aM = 380
		aN = Bg
		aO = hG
		aP = u
		goto h
	}
	Bi = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < Bi {
		goto bi
	}
	Bj = Bi + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = Bj
	if Bj != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
bi:
	Bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Bk {
		goto bj
	}
	Bl = Bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = Bl
	if Bl != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
bj:
	Bm = m.G1
	atr = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[1])))
	ats = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[87])))
	att = m.G5
	atu = m.Env.PyDict_SetItem(m, atr, ats, att)
	a = m.M
	if !(0 <= atu) {
		A = 1
		B = 553
		goto b
	}
	atv = m.G1
	atw = *(*int32)(unsafe.Add(a, uint32(atv)+uint32(_consts[47])))
	ku = Fn10859(m, atw)
	a = m.M
	if ku == 0 {
		A = 1
		B = 556
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ku
	aW = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aW == 0 {
		alZ = 556
		al0 = ku
		goto az
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(ku)))
	if 1073741823 < Bn {
		goto bk
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(ku))) = Bo
	if Bo != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, ku)
	a = m.M
bk:
	Bp = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Bp {
		goto mb
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = Bp + 1
mb:
	t2 = 556
	ay = Fn10852(m, aW)
	a = m.M
	if ay == 0 {
		aM = t2
		aN = 0
		aO = aW
		aP = aW
		goto h
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Bq {
		goto bl
	}
	Br = Bq + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = Br
	if Br != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bl:
	aB = Fn10853(m, ay)
	a = m.M
	if aB == 0 {
		aM = t2
		aN = ay
		aO = aW
		aP = 0
		goto h
	}
	t3 = m.G1
	Bs = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[88])))
	atx = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[18])))
	aty = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[89])))
	C = Fn10854(m, aB, ay, Bs, Bs, atx, aty)
	a = m.M
	if C != 0 {
		goto lu
	}
	aM = t2
	aN = ay
	aO = aW
	aP = aB
	goto h
aA:
	Bu = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Bu {
		goto bm
	}
	Bv = Bu + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = Bv
	if Bv != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
bm:
	t4 = 556
	Bw = 0
	aK = m.Env.PyList_New(m, Bw)
	a = m.M
	if aK == 0 {
		qw = t4
		qx = C
		qy = ay
		qz = 0
		qA = aB
		qB = Bw
		goto F
	}
	atB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	atC = m.G23
	Bx = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[4])))
	Bz = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[49])))
	if atB != atC {
		goto mc
	}
	atD = m.Env.PyDict_SetItem(m, C, Bz, By)
	a = m.M
	BA = atD
md:
	BB = 0
	if BB <= BA {
		goto me
	}
	qH = 564
	qI = C
	qJ = BB
	qK = ay
	qL = 0
	qM = aK
	qN = aB
	goto E
mc:
	atE = m.Env.PyObject_SetItem(m, C, Bz, By)
	a = m.M
	BA = atE
	goto md
me:
	t5 = 0
	mU = m.G1
	atF = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[90])))
	atG = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[18])))
	atH = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[1])))
	atI = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[91])))
	fn = Fn10856(m, mU+855632, t5, atF, t5, atG, atH, atI)
	a = m.M
	if fn != 0 {
		goto mf
	}
	aly = 0
	alz = t5
mg:
	cQ = 0
	E = 566
	z = C
	F = cQ
	G = ay
	H = aly
	I = aK
	J = aB
	K = alz
	L = cQ
	N = cQ
	O = cQ
	P = cQ
	Q = cQ
	R = cQ
	S = cQ
	T = cQ
	U = cQ
	V = cQ
	goto c
mf:
	atJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fn)
	a = m.M
	atK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	atL = m.G23
	atM = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(atM)+uint32(_consts[92])))
	if atK != atL {
		goto mh
	}
	atN = m.Env.PyDict_SetItem(m, C, BC, fn)
	a = m.M
	BD = atN
mi:
	BE = 0
	if BE <= BD {
		goto mj
	}
	aly = fn
	alz = BE
	goto mg
mh:
	atO = m.Env.PyObject_SetItem(m, C, BC, fn)
	a = m.M
	BD = atO
	goto mi
mj:
	BF = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < BF {
		goto bn
	}
	BG = BF + -1
	*(*int32)(unsafe.Add(a, uint32(fn))) = BG
	if BG != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
bn:
	t6 = 0
	mV = m.G1
	atP = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[93])))
	atQ = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[18])))
	atR = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[1])))
	atS = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[94])))
	fo = Fn10856(m, mV+855648, t6, atP, t6, atQ, atR, atS)
	a = m.M
	if fo != 0 {
		goto mk
	}
	alw = 0
	alx = t6
ml:
	cP = 0
	E = 569
	z = C
	F = cP
	G = ay
	H = alw
	I = aK
	J = aB
	K = alx
	L = cP
	N = cP
	O = cP
	P = cP
	Q = cP
	R = cP
	S = cP
	T = cP
	U = cP
	V = cP
	goto c
mk:
	atT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	atU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	atV = m.G23
	atW = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(atW)+uint32(_consts[95])))
	if atU != atV {
		goto mm
	}
	atX = m.Env.PyDict_SetItem(m, C, BH, fo)
	a = m.M
	BI = atX
mn:
	BJ = 0
	if BJ <= BI {
		goto mo
	}
	alw = fo
	alx = BJ
	goto ml
mm:
	atY = m.Env.PyObject_SetItem(m, C, BH, fo)
	a = m.M
	BI = atY
	goto mn
mo:
	BK = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < BK {
		goto bo
	}
	BL = BK + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = BL
	if BL != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
bo:
	t7 = 0
	mW = m.G1
	atZ = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[96])))
	at0 = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[18])))
	at1 = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[1])))
	at2 = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[97])))
	fp = Fn10856(m, mW+855664, t7, atZ, t7, at0, at1, at2)
	a = m.M
	if fp != 0 {
		goto mp
	}
	alu = 0
	alv = t7
mq:
	cO = 0
	E = 576
	z = C
	F = cO
	G = ay
	H = alu
	I = aK
	J = aB
	K = alv
	L = cO
	N = cO
	O = cO
	P = cO
	Q = cO
	R = cO
	S = cO
	T = cO
	U = cO
	V = cO
	goto c
mp:
	at3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fp)
	a = m.M
	at4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	at5 = m.G23
	at6 = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(at6)+uint32(_consts[98])))
	if at4 != at5 {
		goto mr
	}
	at7 = m.Env.PyDict_SetItem(m, C, BM, fp)
	a = m.M
	BN = at7
ms:
	BO = 0
	if BO <= BN {
		goto mt
	}
	alu = fp
	alv = BO
	goto mq
mr:
	at8 = m.Env.PyObject_SetItem(m, C, BM, fp)
	a = m.M
	BN = at8
	goto ms
mt:
	BP = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < BP {
		goto bp
	}
	BQ = BP + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = BQ
	if BQ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
bp:
	t8 = 0
	mX = m.G1
	at9 = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[99])))
	aua = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[18])))
	aub = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[1])))
	auc = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[100])))
	fq = Fn10856(m, mX+855680, t8, at9, t8, aua, aub, auc)
	a = m.M
	if fq != 0 {
		goto mu
	}
	als = 0
	alt = t8
mv:
	cN = 0
	E = 588
	z = C
	F = cN
	G = ay
	H = als
	I = aK
	J = aB
	K = cN
	L = cN
	N = cN
	O = cN
	P = alt
	Q = cN
	R = cN
	S = cN
	T = cN
	U = cN
	V = cN
	goto c
mu:
	aud = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fq)
	a = m.M
	aue = *(*int32)(unsafe.Add(a, uint32(C)+4))
	auf = m.G23
	aug = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(aug)+uint32(_consts[101])))
	if aue != auf {
		goto mw
	}
	auh = m.Env.PyDict_SetItem(m, C, BR, fq)
	a = m.M
	BS = auh
mx:
	BT = 0
	if BT <= BS {
		goto my
	}
	als = fq
	alt = BT
	goto mv
mw:
	aui = m.Env.PyObject_SetItem(m, C, BR, fq)
	a = m.M
	BS = aui
	goto mx
my:
	BU = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < BU {
		goto bq
	}
	BV = BU + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = BV
	if BV != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
bq:
	t9 = 0
	mY = m.G1
	auj = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[102])))
	auk = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[18])))
	aul = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[1])))
	aum = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[103])))
	fr = Fn10856(m, mY+855696, t9, auj, t9, auk, aul, aum)
	a = m.M
	if fr != 0 {
		goto mz
	}
	alq = 0
	alr = t9
mA:
	cM = 0
	E = 593
	z = C
	F = cM
	G = ay
	H = alq
	I = aK
	J = aB
	K = cM
	L = cM
	N = cM
	O = cM
	P = alr
	Q = cM
	R = cM
	S = cM
	T = cM
	U = cM
	V = cM
	goto c
mz:
	aun = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fr)
	a = m.M
	auo = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aup = m.G23
	auq = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(auq)+uint32(_consts[104])))
	if auo != aup {
		goto mB
	}
	aur = m.Env.PyDict_SetItem(m, C, BW, fr)
	a = m.M
	BX = aur
mC:
	BY = 0
	if BY <= BX {
		goto mD
	}
	alq = fr
	alr = BY
	goto mA
mB:
	aus = m.Env.PyObject_SetItem(m, C, BW, fr)
	a = m.M
	BX = aus
	goto mC
mD:
	BZ = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < BZ {
		goto br
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(fr))) = B0
	if B0 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
br:
	ua = 0
	mZ = m.G1
	aut = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[105])))
	auu = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[18])))
	auv = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[1])))
	auw = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[106])))
	fs = Fn10856(m, mZ+855712, ua, aut, ua, auu, auv, auw)
	a = m.M
	if fs != 0 {
		goto mE
	}
	alo = 0
	alp = ua
mF:
	cL = 0
	E = 598
	z = C
	F = cL
	G = ay
	H = alo
	I = aK
	J = aB
	K = cL
	L = cL
	N = cL
	O = cL
	P = alp
	Q = cL
	R = cL
	S = cL
	T = cL
	U = cL
	V = cL
	goto c
mE:
	aux = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fs)
	a = m.M
	auy = *(*int32)(unsafe.Add(a, uint32(C)+4))
	auz = m.G23
	auA = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(auA)+uint32(_consts[107])))
	if auy != auz {
		goto mG
	}
	auB = m.Env.PyDict_SetItem(m, C, B1, fs)
	a = m.M
	B2 = auB
mH:
	B3 = 0
	if B3 <= B2 {
		goto mI
	}
	alo = fs
	alp = B3
	goto mF
mG:
	auC = m.Env.PyObject_SetItem(m, C, B1, fs)
	a = m.M
	B2 = auC
	goto mH
mI:
	B4 = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < B4 {
		goto bs
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = B5
	if B5 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
bs:
	ub = 0
	m0 = m.G1
	auD = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[108])))
	auE = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[18])))
	auF = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[1])))
	auG = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[109])))
	ft = Fn10856(m, m0+855728, ub, auD, ub, auE, auF, auG)
	a = m.M
	if ft != 0 {
		goto mJ
	}
	alm = 0
	aln = ub
mK:
	cK = 0
	E = 601
	z = C
	F = cK
	G = ay
	H = alm
	I = aK
	J = aB
	K = cK
	L = cK
	N = cK
	O = cK
	P = aln
	Q = cK
	R = cK
	S = cK
	T = cK
	U = cK
	V = cK
	goto c
mJ:
	auH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ft)
	a = m.M
	auI = *(*int32)(unsafe.Add(a, uint32(C)+4))
	auJ = m.G23
	auK = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(auK)+uint32(_consts[110])))
	if auI != auJ {
		goto mL
	}
	auL = m.Env.PyDict_SetItem(m, C, B6, ft)
	a = m.M
	B7 = auL
mM:
	B8 = 0
	if B8 <= B7 {
		goto mN
	}
	alm = ft
	aln = B8
	goto mK
mL:
	auM = m.Env.PyObject_SetItem(m, C, B6, ft)
	a = m.M
	B7 = auM
	goto mM
mN:
	B9 = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < B9 {
		goto bt
	}
	Ca = B9 + -1
	*(*int32)(unsafe.Add(a, uint32(ft))) = Ca
	if Ca != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
bt:
	uc = 0
	m1 = m.G1
	auN = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[111])))
	auO = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[18])))
	auP = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[1])))
	auQ = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[112])))
	fu = Fn10856(m, m1+855744, uc, auN, uc, auO, auP, auQ)
	a = m.M
	if fu != 0 {
		goto mO
	}
	alk = 0
	all = uc
mP:
	cJ = 0
	E = 604
	z = C
	F = cJ
	G = ay
	H = alk
	I = aK
	J = aB
	K = cJ
	L = cJ
	N = cJ
	O = cJ
	P = all
	Q = cJ
	R = cJ
	S = cJ
	T = cJ
	U = cJ
	V = cJ
	goto c
mO:
	auR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
	a = m.M
	auS = *(*int32)(unsafe.Add(a, uint32(C)+4))
	auT = m.G23
	auU = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(auU)+uint32(_consts[113])))
	if auS != auT {
		goto mQ
	}
	auV = m.Env.PyDict_SetItem(m, C, Cb, fu)
	a = m.M
	Cc = auV
mR:
	Cd = 0
	if Cd <= Cc {
		goto mS
	}
	alk = fu
	all = Cd
	goto mP
mQ:
	auW = m.Env.PyObject_SetItem(m, C, Cb, fu)
	a = m.M
	Cc = auW
	goto mR
mS:
	Ce = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < Ce {
		goto bu
	}
	Cf = Ce + -1
	*(*int32)(unsafe.Add(a, uint32(fu))) = Cf
	if Cf != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
bu:
	ud = 0
	m2 = m.G1
	auX = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[114])))
	auY = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[18])))
	auZ = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[1])))
	au0 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[115])))
	fv = Fn10856(m, m2+855760, ud, auX, ud, auY, auZ, au0)
	a = m.M
	if fv != 0 {
		goto mT
	}
	ali = 0
	alj = ud
mU:
	cI = 0
	E = 607
	z = C
	F = cI
	G = ay
	H = ali
	I = aK
	J = aB
	K = cI
	L = cI
	N = cI
	O = cI
	P = alj
	Q = cI
	R = cI
	S = cI
	T = cI
	U = cI
	V = cI
	goto c
mT:
	au1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fv)
	a = m.M
	au2 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	au3 = m.G23
	au4 = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(au4)+uint32(_consts[116])))
	if au2 != au3 {
		goto mV
	}
	au5 = m.Env.PyDict_SetItem(m, C, Cg, fv)
	a = m.M
	Ch = au5
mW:
	Ci = 0
	if Ci <= Ch {
		goto mX
	}
	ali = fv
	alj = Ci
	goto mU
mV:
	au6 = m.Env.PyObject_SetItem(m, C, Cg, fv)
	a = m.M
	Ch = au6
	goto mW
mX:
	Cj = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < Cj {
		goto bv
	}
	Ck = Cj + -1
	*(*int32)(unsafe.Add(a, uint32(fv))) = Ck
	if Ck != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
bv:
	ue = 0
	m3 = m.G1
	au7 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[117])))
	au8 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[18])))
	au9 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[1])))
	ava = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[118])))
	fw = Fn10856(m, m3+855776, ue, au7, ue, au8, au9, ava)
	a = m.M
	if fw != 0 {
		goto mY
	}
	alg = 0
	alh = ue
mZ:
	cH = 0
	E = 610
	z = C
	F = cH
	G = ay
	H = alg
	I = aK
	J = aB
	K = cH
	L = cH
	N = cH
	O = cH
	P = alh
	Q = cH
	R = cH
	S = cH
	T = cH
	U = cH
	V = cH
	goto c
mY:
	avb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fw)
	a = m.M
	avc = *(*int32)(unsafe.Add(a, uint32(C)+4))
	avd = m.G23
	ave = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(ave)+uint32(_consts[86])))
	if avc != avd {
		goto m0
	}
	avf = m.Env.PyDict_SetItem(m, C, Cl, fw)
	a = m.M
	Cm = avf
m1:
	Cn = 0
	if Cn <= Cm {
		goto m2
	}
	alg = fw
	alh = Cn
	goto mZ
m0:
	avg = m.Env.PyObject_SetItem(m, C, Cl, fw)
	a = m.M
	Cm = avg
	goto m1
m2:
	Co = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < Co {
		goto bw
	}
	Cp = Co + -1
	*(*int32)(unsafe.Add(a, uint32(fw))) = Cp
	if Cp != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
bw:
	uf = 0
	m4 = m.G1
	avh = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[119])))
	avi = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[18])))
	avj = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[1])))
	avk = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[120])))
	dS = Fn10856(m, m4+855792, uf, avh, uf, avi, avj, avk)
	a = m.M
	if dS != 0 {
		goto m3
	}
	ale = 0
	alf = uf
m4:
	cG = 0
	E = 613
	z = C
	F = cG
	G = ay
	H = ale
	I = aK
	J = aB
	K = cG
	L = cG
	N = cG
	O = cG
	P = cG
	Q = alf
	R = cG
	S = cG
	T = cG
	U = cG
	V = cG
	goto c
m3:
	avl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dS)
	a = m.M
	avm = m.Env.PyList_Append(m, aK, dS)
	a = m.M
	avn = *(*int32)(unsafe.Add(a, uint32(C)+4))
	avo = m.G23
	avp = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(avp)+uint32(_consts[121])))
	if avn != avo {
		goto m5
	}
	avq = m.Env.PyDict_SetItem(m, C, Cq, dS)
	a = m.M
	Cr = avq
m6:
	Cs = 0
	if Cs <= Cr {
		goto m7
	}
	ale = dS
	alf = Cs
	goto m4
m5:
	avr = m.Env.PyObject_SetItem(m, C, Cq, dS)
	a = m.M
	Cr = avr
	goto m6
m7:
	Ct = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < Ct {
		goto bx
	}
	Cu = Ct + -1
	*(*int32)(unsafe.Add(a, uint32(dS))) = Cu
	if Cu != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bx:
	ug = 0
	avs = m.G1
	avt = *(*int32)(unsafe.Add(a, uint32(avs)+uint32(_consts[88])))
	dT = Fn10855(m, aB, avt, ay, C)
	a = m.M
	if dT != 0 {
		goto m8
	}
	w3 = t4
	w4 = C
	w5 = ay
	w6 = 0
	w7 = aK
	w8 = aB
	w9 = ug
by:
	ak6 = w3
	ak7 = w4
	ak8 = 0
	ak9 = w5
	ala = w6
	alb = w7
	alc = w8
	ald = w9
m9:
	sU = 0
	amr = ak6
	ams = ak7
	amt = ak8
	amu = ak9
	amv = ala
	amw = alb
	amx = alc
	amy = sU
	amz = sU
	amA = sU
	amB = sU
	amC = ald
	goto lh
m8:
	avu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dT)
	a = m.M
	avv = m.G1
	avw = *(*int32)(unsafe.Add(a, uint32(avv)+uint32(_consts[12])))
	fx = Fn10859(m, avw)
	a = m.M
	if fx == 0 {
		ak1 = ug
		goto bz
	}
	avx = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(avx)+uint32(_consts[122])))
	avy = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	Cw = *(*int32)(unsafe.Add(a, uint32(avy)+72))
	if Cw == 0 {
		goto na
	}
	avz = m.T0[Cw].(func(*base.Module, int32, int32) int32)(m, fx, Cv)
	a = m.M
	kv = avz
nb:
	if kv != 0 {
		goto nc
	}
	Cx = 0
	ak2 = Cx
	ak3 = Cx
	ak4 = fx
	ak5 = ug
nd:
	gP = 0
	E = 555
	z = C
	F = ak2
	G = ay
	H = dT
	I = aK
	J = aB
	K = gP
	L = gP
	N = ak3
	O = ak4
	P = gP
	Q = ak5
	R = gP
	S = gP
	T = gP
	U = gP
	V = gP
	goto c
bz:
	w2 = 0
	ak2 = w2
	ak3 = w2
	ak4 = w2
	ak5 = ak1
	goto nd
na:
	avA = m.Env.PyObject_GetAttr(m, fx, Cv)
	a = m.M
	kv = avA
	goto nb
nc:
	Cy = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < Cy {
		goto bA
	}
	Cz = Cy + -1
	*(*int32)(unsafe.Add(a, uint32(fx))) = Cz
	if Cz != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
bA:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dT
	CA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = CA
	kw = Fn10857(m, kv, b+52, -2147483647)
	a = m.M
	CB = *(*int32)(unsafe.Add(a, uint32(kv)))
	if 1073741823 < CB {
		goto bB
	}
	CC = CB + -1
	*(*int32)(unsafe.Add(a, uint32(kv))) = CC
	if CC != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, kv)
	a = m.M
bB:
	if kw == 0 {
		ak1 = CA
		goto bz
	}
	Fn10860(m, aK, dT)
	a = m.M
	CD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < CD {
		goto bC
	}
	CE = CD + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = CE
	if CE != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bC:
	CF = 0
	CG = m.G1
	avB = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[1])))
	avC = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[88])))
	avD = m.Env.PyDict_SetItem(m, avB, avC, kw)
	a = m.M
	if !(CF <= avD) {
		ak6 = t4
		ak7 = C
		ak8 = kw
		ak9 = ay
		ala = dT
		alb = 0
		alc = aB
		ald = CF
		goto m9
	}
	CH = *(*int32)(unsafe.Add(a, uint32(kw)))
	if 1073741823 < CH {
		goto bD
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(kw))) = CI
	if CI != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, kw)
	a = m.M
bD:
	CJ = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < CJ {
		goto bE
	}
	CK = CJ + -1
	*(*int32)(unsafe.Add(a, uint32(dT))) = CK
	if CK != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bE:
	CL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < CL {
		goto bF
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = CM
	if CM != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bF:
	CN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < CN {
		goto bG
	}
	CO = CN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = CO
	if CO != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bG:
	CP = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < CP {
		goto bH
	}
	CQ = CP + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = CQ
	if CQ != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
bH:
	avE = m.G1
	avF = *(*int32)(unsafe.Add(a, uint32(avE)+uint32(_consts[47])))
	kx = Fn10859(m, avF)
	a = m.M
	if kx == 0 {
		A = 1
		B = 664
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kx
	bc = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if bc == 0 {
		bi = 0
		ai = 664
		aj = bi
		ak = kx
		al = bi
		am = bi
		an = bi
		ao = bi
		ap = bi
		aq = bi
		ar = bi
		as = bi
		at = bi
		au = bi
		av = bi
		aw = bi
		ax = bi
		goto f
	}
	CR = *(*int32)(unsafe.Add(a, uint32(kx)))
	if 1073741823 < CR {
		goto bI
	}
	CS = CR + -1
	*(*int32)(unsafe.Add(a, uint32(kx))) = CS
	if CS != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, kx)
	a = m.M
bI:
	CT = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < CT {
		goto ne
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = CT + 1
ne:
	Y = Fn10852(m, bc)
	a = m.M
	if Y == 0 {
		bu = 0
		ai = 664
		aj = bu
		ak = bc
		al = bu
		am = bc
		an = bu
		ao = bu
		ap = bu
		aq = bu
		ar = bu
		as = bu
		at = bu
		au = bu
		av = bu
		aw = bu
		ax = bu
		goto f
	}
	CU = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < CU {
		goto bJ
	}
	CV = CU + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = CV
	if CV != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bJ:
	Z = Fn10853(m, Y)
	a = m.M
	if Z != 0 {
		goto nf
	}
	CW = 0
	CY = CW
	CZ = CW
ng:
	akN = CY
	akO = 0
	akP = CZ
	akQ = 0
nh:
	qv = 0
	akR = qv
	akS = akN
	akT = akO
	akU = akP
	akV = bc
	akW = qv
	akX = qv
	akY = qv
	akZ = qv
	ak0 = akQ
ni:
	mc = 0
	E = 664
	z = Y
	F = akR
	G = akS
	H = akT
	I = akU
	J = akV
	K = akW
	L = mc
	N = akX
	O = akY
	P = akZ
	Q = ak0
	R = mc
	S = mc
	T = mc
	U = mc
	V = mc
	goto c
nj:
	if Y == bc {
		goto bK
	}
	C0 = 0
	avI = m.G1
	avJ = m.Env.PyDict_SetItemString(m, c, avI+79663, bc)
	a = m.M
	if C0 <= avJ {
		goto bK
	}
	akN = Z
	akO = c
	akP = 0
	akQ = C0
	goto nh
nf:
	uh = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[123])))
	avG = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[18])))
	avH = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[124])))
	c = Fn10854(m, Z, Y, CX, CX, avG, avH)
	a = m.M
	if c != 0 {
		goto nj
	}
	CY = Z
	CZ = 0
	goto ng
bK:
	C1 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < C1 {
		goto bL
	}
	C2 = C1 + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = C2
	if C2 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bL:
	C3 = 671
	rW = 0
	m5 = m.G1
	avK = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[125])))
	avL = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[18])))
	avM = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[1])))
	avN = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[126])))
	fy = Fn10856(m, m5+855808, rW, avK, rW, avL, avM, avN)
	a = m.M
	if fy == rW {
		aa = C3
		ab = rW
		goto d
	}
	avO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fy)
	a = m.M
	avP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	avQ = m.G23
	avR = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(avR)+uint32(_consts[107])))
	if avP != avQ {
		goto nk
	}
	avS = m.Env.PyDict_SetItem(m, c, C4, fy)
	a = m.M
	C5 = avS
nl:
	C6 = 0
	if C6 <= C5 {
		goto nm
	}
	w3 = C3
	w4 = Y
	w5 = Z
	w6 = c
	w7 = 0
	w8 = fy
	w9 = C6
	goto by
d:
	aD = aa
	aE = Y
	aF = Z
	aG = c
	aH = 0
	aI = ab
	goto g
nk:
	avT = m.Env.PyObject_SetItem(m, c, C4, fy)
	a = m.M
	C5 = avT
	goto nl
nm:
	C7 = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < C7 {
		goto bM
	}
	C8 = C7 + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = C8
	if C8 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
bM:
	C9 = 674
	rX = 0
	m6 = m.G1
	avU = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[127])))
	avV = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[18])))
	avW = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[1])))
	avX = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[128])))
	fz = Fn10856(m, m6+855824, rX, avU, rX, avV, avW, avX)
	a = m.M
	if fz == rX {
		aa = C9
		ab = rX
		goto d
	}
	avY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fz)
	a = m.M
	avZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av0 = m.G23
	av1 = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(av1)+uint32(_consts[110])))
	if avZ != av0 {
		goto nn
	}
	av2 = m.Env.PyDict_SetItem(m, c, Da, fz)
	a = m.M
	Db = av2
no:
	Dc = 0
	if Dc <= Db {
		goto np
	}
	w3 = C9
	w4 = Y
	w5 = Z
	w6 = c
	w7 = 0
	w8 = fz
	w9 = Dc
	goto by
nn:
	av3 = m.Env.PyObject_SetItem(m, c, Da, fz)
	a = m.M
	Db = av3
	goto no
np:
	Dd = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < Dd {
		goto bN
	}
	De = Dd + -1
	*(*int32)(unsafe.Add(a, uint32(fz))) = De
	if De != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
bN:
	Df = 677
	rY = 0
	m7 = m.G1
	av4 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[129])))
	av5 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[18])))
	av6 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[1])))
	av7 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[130])))
	fA = Fn10856(m, m7+855840, rY, av4, rY, av5, av6, av7)
	a = m.M
	if fA == rY {
		aa = Df
		ab = rY
		goto d
	}
	av8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fA)
	a = m.M
	av9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	awa = m.G23
	awb = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(awb)+uint32(_consts[131])))
	if av9 != awa {
		goto nq
	}
	awc = m.Env.PyDict_SetItem(m, c, Dg, fA)
	a = m.M
	Dh = awc
nr:
	Di = 0
	if Di <= Dh {
		goto ns
	}
	dU = Df
	dV = 0
	dW = fA
	dX = Di
n:
	kz = 0
	amD = dU
	amE = Y
	amF = kz
	amG = Z
	amH = c
	amI = dV
	amJ = dW
	amK = kz
	amL = kz
	amM = kz
	amN = kz
	amO = kz
	amP = dX
	goto li
nq:
	awd = m.Env.PyObject_SetItem(m, c, Dg, fA)
	a = m.M
	Dh = awd
	goto nr
bO:
	akM = 0
	aD = akL
	aE = Y
	aF = Z
	aG = c
	aH = akM
	aI = akM
	goto g
nt:
	Ec = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < Ec {
		goto bP
	}
	Ed = Ec + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = Ed
	if Ed != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
bP:
	nh = 755
	uk = 0
	axC = m.G1
	axD = *(*int32)(unsafe.Add(a, uint32(axC)+uint32(_consts[12])))
	fJ = Fn10859(m, axD)
	a = m.M
	if fJ == uk {
		aa = nh
		ab = uk
		goto d
	}
	axE = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(axE)+uint32(_consts[132])))
	axF = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	Ef = *(*int32)(unsafe.Add(a, uint32(axF)+72))
	if Ef == 0 {
		goto nu
	}
	axG = m.T0[Ef].(func(*base.Module, int32, int32) int32)(m, fJ, Ee)
	a = m.M
	hK = axG
nv:
	if hK != 0 {
		goto nw
	}
	aD = nh
	aE = Y
	aF = Z
	aG = c
	aH = fJ
	aI = uk
	goto g
ns:
	Dj = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < Dj {
		goto bQ
	}
	Dk = Dj + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = Dk
	if Dk != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
bQ:
	Dl = 689
	rZ = 0
	m8 = m.G1
	awe = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[133])))
	awf = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[18])))
	awg = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[1])))
	awh = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[134])))
	fB = Fn10856(m, m8+855856, rZ, awe, rZ, awf, awg, awh)
	a = m.M
	if fB == rZ {
		aa = Dl
		ab = rZ
		goto d
	}
	awi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fB)
	a = m.M
	awj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	awk = m.G23
	awl = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(awl)+uint32(_consts[135])))
	if awj != awk {
		goto nx
	}
	awm = m.Env.PyDict_SetItem(m, c, Dm, fB)
	a = m.M
	Dn = awm
ny:
	Do = 0
	if Do <= Dn {
		goto nz
	}
	dU = Dl
	dV = 0
	dW = fB
	dX = Do
	goto n
nx:
	awn = m.Env.PyObject_SetItem(m, c, Dm, fB)
	a = m.M
	Dn = awn
	goto ny
nz:
	Dp = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < Dp {
		goto bR
	}
	Dq = Dp + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = Dq
	if Dq != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
bR:
	Dr = 695
	r0 = 0
	m9 = m.G1
	awo = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[136])))
	awp = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[18])))
	awq = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[1])))
	awr = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[137])))
	fC = Fn10856(m, m9+855872, r0, awo, r0, awp, awq, awr)
	a = m.M
	if fC == r0 {
		aa = Dr
		ab = r0
		goto d
	}
	aws = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	awt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	awu = m.G23
	awv = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(awv)+uint32(_consts[138])))
	if awt != awu {
		goto nA
	}
	aww = m.Env.PyDict_SetItem(m, c, Ds, fC)
	a = m.M
	Dt = aww
nB:
	Du = 0
	if Du <= Dt {
		goto nC
	}
	dU = Dr
	dV = 0
	dW = fC
	dX = Du
	goto n
nA:
	awx = m.Env.PyObject_SetItem(m, c, Ds, fC)
	a = m.M
	Dt = awx
	goto nB
nC:
	Dv = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < Dv {
		goto bS
	}
	Dw = Dv + -1
	*(*int32)(unsafe.Add(a, uint32(fC))) = Dw
	if Dw != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
bS:
	Dx = 708
	r1 = 0
	na = m.G1
	awy = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[139])))
	awz = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[18])))
	awA = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[1])))
	awB = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[140])))
	fD = Fn10856(m, na+855888, r1, awy, r1, awz, awA, awB)
	a = m.M
	if fD == r1 {
		aa = Dx
		ab = r1
		goto d
	}
	awC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fD)
	a = m.M
	awD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	awE = m.G23
	awF = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(awF)+uint32(_consts[98])))
	if awD != awE {
		goto nD
	}
	awG = m.Env.PyDict_SetItem(m, c, Dy, fD)
	a = m.M
	Dz = awG
nE:
	DA = 0
	if DA <= Dz {
		goto nF
	}
	dU = Dx
	dV = 0
	dW = fD
	dX = DA
	goto n
nD:
	awH = m.Env.PyObject_SetItem(m, c, Dy, fD)
	a = m.M
	Dz = awH
	goto nE
nF:
	DB = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < DB {
		goto bT
	}
	DC = DB + -1
	*(*int32)(unsafe.Add(a, uint32(fD))) = DC
	if DC != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
bT:
	DD = 720
	r2 = 0
	nb = m.G1
	awI = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[141])))
	awJ = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[18])))
	awK = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[1])))
	awL = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[142])))
	fE = Fn10856(m, nb+855904, r2, awI, r2, awJ, awK, awL)
	a = m.M
	if fE == r2 {
		aa = DD
		ab = r2
		goto d
	}
	awM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fE)
	a = m.M
	awN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	awO = m.G23
	awP = m.G1
	DE = *(*int32)(unsafe.Add(a, uint32(awP)+uint32(_consts[95])))
	if awN != awO {
		goto nG
	}
	awQ = m.Env.PyDict_SetItem(m, c, DE, fE)
	a = m.M
	DF = awQ
nH:
	DG = 0
	if DG <= DF {
		goto nI
	}
	dU = DD
	dV = 0
	dW = fE
	dX = DG
	goto n
nG:
	awR = m.Env.PyObject_SetItem(m, c, DE, fE)
	a = m.M
	DF = awR
	goto nH
nI:
	DH = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < DH {
		goto bU
	}
	DI = DH + -1
	*(*int32)(unsafe.Add(a, uint32(fE))) = DI
	if DI != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
bU:
	DJ = 728
	r3 = 0
	nc = m.G1
	awS = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[143])))
	awT = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[18])))
	awU = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[1])))
	awV = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[144])))
	fF = Fn10856(m, nc+855920, r3, awS, r3, awT, awU, awV)
	a = m.M
	if fF == r3 {
		aa = DJ
		ab = r3
		goto d
	}
	awW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
	a = m.M
	awX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	awY = m.G23
	awZ = m.G1
	DK = *(*int32)(unsafe.Add(a, uint32(awZ)+uint32(_consts[113])))
	if awX != awY {
		goto nJ
	}
	aw0 = m.Env.PyDict_SetItem(m, c, DK, fF)
	a = m.M
	DL = aw0
nK:
	DM = 0
	if DM <= DL {
		goto nL
	}
	dU = DJ
	dV = 0
	dW = fF
	dX = DM
	goto n
nJ:
	aw1 = m.Env.PyObject_SetItem(m, c, DK, fF)
	a = m.M
	DL = aw1
	goto nK
nL:
	DN = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < DN {
		goto bV
	}
	DO = DN + -1
	*(*int32)(unsafe.Add(a, uint32(fF))) = DO
	if DO != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
bV:
	DP = 731
	r4 = 0
	nd = m.G1
	aw2 = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[145])))
	aw3 = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[18])))
	aw4 = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[1])))
	aw5 = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[146])))
	fG = Fn10856(m, nd+855936, r4, aw2, r4, aw3, aw4, aw5)
	a = m.M
	if fG == r4 {
		aa = DP
		ab = r4
		goto d
	}
	aw6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fG)
	a = m.M
	aw7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw8 = m.G23
	aw9 = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(aw9)+uint32(_consts[147])))
	if aw7 != aw8 {
		goto nM
	}
	axa = m.Env.PyDict_SetItem(m, c, DQ, fG)
	a = m.M
	DR = axa
nN:
	DS = 0
	if DS <= DR {
		goto nO
	}
	dU = DP
	dV = 0
	dW = fG
	dX = DS
	goto n
nM:
	axb = m.Env.PyObject_SetItem(m, c, DQ, fG)
	a = m.M
	DR = axb
	goto nN
nO:
	DT = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < DT {
		goto bW
	}
	DU = DT + -1
	*(*int32)(unsafe.Add(a, uint32(fG))) = DU
	if DU != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
bW:
	DV = 743
	r5 = 0
	ne = m.G1
	axc = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[148])))
	axd = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[18])))
	axe = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[1])))
	axf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[149])))
	fH = Fn10856(m, ne+855952, r5, axc, r5, axd, axe, axf)
	a = m.M
	if fH == r5 {
		aa = DV
		ab = r5
		goto d
	}
	axg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fH)
	a = m.M
	axh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	axi = m.G23
	axj = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(axj)+uint32(_consts[150])))
	if axh != axi {
		goto nP
	}
	axk = m.Env.PyDict_SetItem(m, c, DW, fH)
	a = m.M
	DX = axk
nQ:
	DY = 0
	if DY <= DX {
		goto nR
	}
	dU = DV
	dV = 0
	dW = fH
	dX = DY
	goto n
nP:
	axl = m.Env.PyObject_SetItem(m, c, DW, fH)
	a = m.M
	DX = axl
	goto nQ
nR:
	DZ = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < DZ {
		goto bX
	}
	D0 = DZ + -1
	*(*int32)(unsafe.Add(a, uint32(fH))) = D0
	if D0 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
bX:
	nf = 750
	ui = 0
	axm = m.G1
	axn = *(*int32)(unsafe.Add(a, uint32(axm)+uint32(_consts[12])))
	fI = Fn10859(m, axn)
	a = m.M
	if fI == ui {
		aa = nf
		ab = ui
		goto d
	}
	axo = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(axo)+uint32(_consts[132])))
	axp = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	D2 = *(*int32)(unsafe.Add(a, uint32(axp)+72))
	if D2 == 0 {
		goto nS
	}
	axq = m.T0[D2].(func(*base.Module, int32, int32) int32)(m, fI, D1)
	a = m.M
	hI = axq
nT:
	if hI != 0 {
		goto nU
	}
	aD = nf
	aE = Y
	aF = Z
	aG = c
	aH = fI
	aI = ui
	goto g
nS:
	axr = m.Env.PyObject_GetAttr(m, fI, D1)
	a = m.M
	hI = axr
	goto nT
nU:
	D3 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < D3 {
		goto bY
	}
	D4 = D3 + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = D4
	if D4 != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
bY:
	uj = 0
	ng = m.G1
	axs = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[151])))
	axt = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[18])))
	axu = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[1])))
	axv = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[152])))
	ky = Fn10856(m, ng+855968, uj, axs, uj, axt, axu, axv)
	a = m.M
	if ky == 0 {
		r6 = 0
		xp = nf
		xq = Y
		xr = r6
		xs = Z
		xt = c
		xu = r6
		xv = uj
		xw = hI
		xx = r6
		xy = r6
		goto ap
	}
	axw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ky
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hJ = Fn10857(m, hI, b+52, -2147483647)
	a = m.M
	D5 = *(*int32)(unsafe.Add(a, uint32(ky)))
	if 1073741823 < D5 {
		goto bZ
	}
	D6 = D5 + -1
	*(*int32)(unsafe.Add(a, uint32(ky))) = D6
	if D6 != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, ky)
	a = m.M
bZ:
	D7 = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < D7 {
		goto b0
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = D8
	if D8 != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
b0:
	if hJ == 0 {
		akL = nf
		goto bO
	}
	axx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	axy = m.G23
	axz = m.G1
	D9 = *(*int32)(unsafe.Add(a, uint32(axz)+uint32(_consts[153])))
	if axx != axy {
		goto nV
	}
	axA = m.Env.PyDict_SetItem(m, c, D9, hJ)
	a = m.M
	Ea = axA
nW:
	Eb = 0
	if Eb <= Ea {
		goto nt
	}
	dU = nf
	dV = 0
	dW = hJ
	dX = Eb
	goto n
nV:
	axB = m.Env.PyObject_SetItem(m, c, D9, hJ)
	a = m.M
	Ea = axB
	goto nW
nu:
	axH = m.Env.PyObject_GetAttr(m, fJ, Ee)
	a = m.M
	hK = axH
	goto nv
nw:
	Eg = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < Eg {
		goto b1
	}
	Eh = Eg + -1
	*(*int32)(unsafe.Add(a, uint32(fJ))) = Eh
	if Eh != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
b1:
	ul = 0
	ni = m.G1
	axI = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[154])))
	axJ = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[18])))
	axK = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[1])))
	axL = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[155])))
	kA = Fn10856(m, ni+855984, ul, axI, ul, axJ, axK, axL)
	a = m.M
	if kA == 0 {
		qH = nh
		qI = Y
		qJ = hK
		qK = Z
		qL = c
		qM = 0
		qN = ul
		goto E
	}
	axM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hL = Fn10857(m, hK, b+52, -2147483647)
	a = m.M
	Ei = *(*int32)(unsafe.Add(a, uint32(kA)))
	if 1073741823 < Ei {
		goto b2
	}
	Ej = Ei + -1
	*(*int32)(unsafe.Add(a, uint32(kA))) = Ej
	if Ej != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, kA)
	a = m.M
b2:
	Ek = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < Ek {
		goto b3
	}
	El = Ek + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = El
	if El != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
b3:
	if hL == 0 {
		akL = nh
		goto bO
	}
	axN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	axO = m.G23
	axP = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(axP)+uint32(_consts[156])))
	if axN != axO {
		goto nX
	}
	axQ = m.Env.PyDict_SetItem(m, c, Em, hL)
	a = m.M
	En = axQ
nY:
	Eo = 0
	if Eo <= En {
		goto nZ
	}
	qr = nh
	qs = 0
	qt = hL
	qu = Eo
G:
	jY = 0
	amQ = qr
	amR = Y
	amS = jY
	amT = Z
	amU = c
	amV = qs
	amW = qt
	amX = jY
	amY = jY
	amZ = jY
	am0 = jY
	am1 = jY
	am2 = qu
	am3 = jY
	goto lj
nX:
	axR = m.Env.PyObject_SetItem(m, c, Em, hL)
	a = m.M
	En = axR
	goto nY
nZ:
	Ep = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < Ep {
		goto b4
	}
	Eq = Ep + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = Eq
	if Eq != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
b4:
	um = 759
	r7 = 0
	nj = m.G1
	axS = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[157])))
	axT = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[18])))
	axU = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[1])))
	axV = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[158])))
	kB = Fn10856(m, nj+856000, r7, axS, r7, axT, axU, axV)
	a = m.M
	if kB == r7 {
		aa = um
		ab = r7
		goto d
	}
	axW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kB
	Er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Er
	axX = m.G1
	axY = *(*int32)(unsafe.Add(a, uint32(axX)+uint32(_consts[52])))
	hM = Fn10857(m, axY, b+52, -2147483647)
	a = m.M
	Es = *(*int32)(unsafe.Add(a, uint32(kB)))
	if 1073741823 < Es {
		goto b5
	}
	Et = Es + -1
	*(*int32)(unsafe.Add(a, uint32(kB))) = Et
	if Et != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, kB)
	a = m.M
b5:
	if hM == 0 {
		aa = um
		ab = Er
		goto d
	}
	axZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax0 = m.G23
	ax1 = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(ax1)+uint32(_consts[159])))
	if axZ != ax0 {
		goto n0
	}
	ax2 = m.Env.PyDict_SetItem(m, c, Eu, hM)
	a = m.M
	Ev = ax2
n1:
	Ew = 0
	if Ew <= Ev {
		goto n2
	}
	qr = um
	qs = 0
	qt = hM
	qu = Ew
	goto G
n0:
	ax3 = m.Env.PyObject_SetItem(m, c, Eu, hM)
	a = m.M
	Ev = ax3
	goto n1
n2:
	Ex = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < Ex {
		goto b6
	}
	Ey = Ex + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = Ey
	if Ey != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
b6:
	un = 763
	r8 = 0
	nk = m.G1
	ax4 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[160])))
	ax5 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[18])))
	ax6 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[1])))
	ax7 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[161])))
	kC = Fn10856(m, nk+856016, r8, ax4, r8, ax5, ax6, ax7)
	a = m.M
	if kC == r8 {
		aa = un
		ab = r8
		goto d
	}
	ax8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kC
	Ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ez
	ax9 = m.G1
	aya = *(*int32)(unsafe.Add(a, uint32(ax9)+uint32(_consts[52])))
	hN = Fn10857(m, aya, b+52, -2147483647)
	a = m.M
	EA = *(*int32)(unsafe.Add(a, uint32(kC)))
	if 1073741823 < EA {
		goto b7
	}
	EB = EA + -1
	*(*int32)(unsafe.Add(a, uint32(kC))) = EB
	if EB != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, kC)
	a = m.M
b7:
	if hN == 0 {
		aa = un
		ab = Ez
		goto d
	}
	ayb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ayc = m.G23
	ayd = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(ayd)+uint32(_consts[162])))
	if ayb != ayc {
		goto n3
	}
	aye = m.Env.PyDict_SetItem(m, c, EC, hN)
	a = m.M
	ED = aye
n4:
	EE = 0
	if EE <= ED {
		goto n5
	}
	qr = un
	qs = 0
	qt = hN
	qu = EE
	goto G
n3:
	ayf = m.Env.PyObject_SetItem(m, c, EC, hN)
	a = m.M
	ED = ayf
	goto n4
n5:
	EF = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < EF {
		goto b8
	}
	EG = EF + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = EG
	if EG != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
b8:
	uo = 767
	r9 = 0
	nl = m.G1
	ayg = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[163])))
	ayh = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[18])))
	ayi = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[1])))
	ayj = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[164])))
	kD = Fn10856(m, nl+856032, r9, ayg, r9, ayh, ayi, ayj)
	a = m.M
	if kD == r9 {
		aa = uo
		ab = r9
		goto d
	}
	ayk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kD
	EH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EH
	ayl = m.G1
	aym = *(*int32)(unsafe.Add(a, uint32(ayl)+uint32(_consts[52])))
	hO = Fn10857(m, aym, b+52, -2147483647)
	a = m.M
	EI = *(*int32)(unsafe.Add(a, uint32(kD)))
	if 1073741823 < EI {
		goto b9
	}
	EJ = EI + -1
	*(*int32)(unsafe.Add(a, uint32(kD))) = EJ
	if EJ != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, kD)
	a = m.M
b9:
	if hO == 0 {
		aa = uo
		ab = EH
		goto d
	}
	ayn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ayo = m.G23
	ayp = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(ayp)+uint32(_consts[165])))
	if ayn != ayo {
		goto n6
	}
	ayq = m.Env.PyDict_SetItem(m, c, EK, hO)
	a = m.M
	EL = ayq
n7:
	EM = 0
	if EM <= EL {
		goto n8
	}
	qr = uo
	qs = 0
	qt = hO
	qu = EM
	goto G
n6:
	ayr = m.Env.PyObject_SetItem(m, c, EK, hO)
	a = m.M
	EL = ayr
	goto n7
n8:
	EN = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < EN {
		goto ca
	}
	EO = EN + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = EO
	if EO != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
ca:
	up = 771
	sa = 0
	nm = m.G1
	ays = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[166])))
	ayt = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[18])))
	ayu = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[1])))
	ayv = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[167])))
	kE = Fn10856(m, nm+856048, sa, ays, sa, ayt, ayu, ayv)
	a = m.M
	if kE == sa {
		aa = up
		ab = sa
		goto d
	}
	ayw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kE
	EP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EP
	ayx = m.G1
	ayy = *(*int32)(unsafe.Add(a, uint32(ayx)+uint32(_consts[52])))
	hP = Fn10857(m, ayy, b+52, -2147483647)
	a = m.M
	EQ = *(*int32)(unsafe.Add(a, uint32(kE)))
	if 1073741823 < EQ {
		goto cb
	}
	ER = EQ + -1
	*(*int32)(unsafe.Add(a, uint32(kE))) = ER
	if ER != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, kE)
	a = m.M
cb:
	if hP == 0 {
		aa = up
		ab = EP
		goto d
	}
	ayz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ayA = m.G23
	ayB = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(ayB)+uint32(_consts[168])))
	if ayz != ayA {
		goto n9
	}
	ayC = m.Env.PyDict_SetItem(m, c, ES, hP)
	a = m.M
	ET = ayC
oa:
	EU = 0
	if EU <= ET {
		goto ob
	}
	qr = up
	qs = 0
	qt = hP
	qu = EU
	goto G
n9:
	ayD = m.Env.PyObject_SetItem(m, c, ES, hP)
	a = m.M
	ET = ayD
	goto oa
ob:
	EV = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < EV {
		goto cc
	}
	EW = EV + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = EW
	if EW != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
cc:
	uq = 776
	sb = 0
	nn = m.G1
	ayE = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[169])))
	ayF = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[18])))
	ayG = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[1])))
	ayH = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[170])))
	kF = Fn10856(m, nn+856064, sb, ayE, sb, ayF, ayG, ayH)
	a = m.M
	if kF == sb {
		aa = uq
		ab = sb
		goto d
	}
	ayI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kF
	EX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EX
	ayJ = m.G1
	ayK = *(*int32)(unsafe.Add(a, uint32(ayJ)+uint32(_consts[52])))
	hQ = Fn10857(m, ayK, b+52, -2147483647)
	a = m.M
	EY = *(*int32)(unsafe.Add(a, uint32(kF)))
	if 1073741823 < EY {
		goto cd
	}
	EZ = EY + -1
	*(*int32)(unsafe.Add(a, uint32(kF))) = EZ
	if EZ != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, kF)
	a = m.M
cd:
	if hQ == 0 {
		aa = uq
		ab = EX
		goto d
	}
	ayL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ayM = m.G23
	ayN = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(ayN)+uint32(_consts[171])))
	if ayL != ayM {
		goto oc
	}
	ayO = m.Env.PyDict_SetItem(m, c, E0, hQ)
	a = m.M
	E1 = ayO
od:
	if 0 <= E1 {
		goto oe
	}
	aD = uq
	aE = Y
	aF = Z
	aG = c
	aH = 0
	aI = hQ
	goto g
oc:
	ayP = m.Env.PyObject_SetItem(m, c, E0, hQ)
	a = m.M
	E1 = ayP
	goto od
oe:
	E2 = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < E2 {
		goto ce
	}
	E3 = E2 + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = E3
	if E3 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
ce:
	ur = 784
	sc = 0
	no = m.G1
	ayQ = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[172])))
	ayR = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[18])))
	ayS = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[1])))
	ayT = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[173])))
	kG = Fn10856(m, no+856080, sc, ayQ, sc, ayR, ayS, ayT)
	a = m.M
	if kG == sc {
		aa = ur
		ab = sc
		goto d
	}
	ayU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kG
	E4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E4
	ayV = m.G1
	ayW = *(*int32)(unsafe.Add(a, uint32(ayV)+uint32(_consts[52])))
	hR = Fn10857(m, ayW, b+52, -2147483647)
	a = m.M
	E5 = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 1073741823 < E5 {
		goto cf
	}
	E6 = E5 + -1
	*(*int32)(unsafe.Add(a, uint32(kG))) = E6
	if E6 != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, kG)
	a = m.M
cf:
	if hR == 0 {
		aa = ur
		ab = E4
		goto d
	}
	ayX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ayY = m.G23
	ayZ = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(ayZ)+uint32(_consts[174])))
	if ayX != ayY {
		goto of
	}
	ay0 = m.Env.PyDict_SetItem(m, c, E7, hR)
	a = m.M
	E8 = ay0
og:
	if 0 <= E8 {
		goto oh
	}
	aD = ur
	aE = Y
	aF = Z
	aG = c
	aH = 0
	aI = hR
	goto g
of:
	ay1 = m.Env.PyObject_SetItem(m, c, E7, hR)
	a = m.M
	E8 = ay1
	goto og
oh:
	E9 = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < E9 {
		goto cg
	}
	Fa = E9 + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = Fa
	if Fa != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
cg:
	Fb = 788
	sd = 0
	np = m.G1
	ay2 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[175])))
	ay3 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[18])))
	ay4 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[1])))
	ay5 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[176])))
	fK = Fn10856(m, np+856096, sd, ay2, sd, ay3, ay4, ay5)
	a = m.M
	if fK == sd {
		aa = Fb
		ab = sd
		goto d
	}
	ay6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	ay7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay8 = m.G23
	ay9 = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(ay9)+uint32(_consts[177])))
	if ay7 != ay8 {
		goto oi
	}
	aza = m.Env.PyDict_SetItem(m, c, Fc, fK)
	a = m.M
	Fd = aza
oj:
	if 0 <= Fd {
		goto ok
	}
	aD = Fb
	aE = Y
	aF = Z
	aG = c
	aH = 0
	aI = fK
	goto g
oi:
	azb = m.Env.PyObject_SetItem(m, c, Fc, fK)
	a = m.M
	Fd = azb
	goto oj
ok:
	Fe = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < Fe {
		goto ch
	}
	Ff = Fe + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = Ff
	if Ff != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
ch:
	Fg = 863
	se = 0
	nq = m.G1
	azc = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[178])))
	azd = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[18])))
	aze = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[1])))
	azf = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[179])))
	fL = Fn10856(m, nq+856112, se, azc, se, azd, aze, azf)
	a = m.M
	if fL == se {
		aa = Fg
		ab = se
		goto d
	}
	azg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fL)
	a = m.M
	azh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	azi = m.G23
	azj = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(azj)+uint32(_consts[180])))
	if azh != azi {
		goto ol
	}
	azk = m.Env.PyDict_SetItem(m, c, Fh, fL)
	a = m.M
	Fi = azk
om:
	if 0 <= Fi {
		goto on
	}
	aD = Fg
	aE = Y
	aF = Z
	aG = c
	aH = 0
	aI = fL
	goto g
ol:
	azl = m.Env.PyObject_SetItem(m, c, Fh, fL)
	a = m.M
	Fi = azl
	goto om
on:
	Fj = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < Fj {
		goto ci
	}
	Fk = Fj + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = Fk
	if Fk != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
ci:
	Fl = 911
	sf = 0
	nr = m.G1
	azm = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[181])))
	azn = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[18])))
	azo = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[1])))
	azp = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[182])))
	fM = Fn10856(m, nr+856128, sf, azm, sf, azn, azo, azp)
	a = m.M
	if fM == sf {
		aa = Fl
		ab = sf
		goto d
	}
	azq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fM)
	a = m.M
	azr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	azs = m.G23
	azt = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(azt)+uint32(_consts[183])))
	if azr != azs {
		goto oo
	}
	azu = m.Env.PyDict_SetItem(m, c, Fm, fM)
	a = m.M
	Fn = azu
op:
	if 0 <= Fn {
		goto oq
	}
	aD = Fl
	aE = Y
	aF = Z
	aG = c
	aH = 0
	aI = fM
	goto g
oo:
	azv = m.Env.PyObject_SetItem(m, c, Fm, fM)
	a = m.M
	Fn = azv
	goto op
oq:
	Fo = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < Fo {
		goto cj
	}
	Fp = Fo + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = Fp
	if Fp != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
cj:
	Fq = 921
	sg = 0
	ns = m.G1
	azw = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[184])))
	azx = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[18])))
	azy = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[1])))
	azz = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[185])))
	dY = Fn10856(m, ns+856144, sg, azw, sg, azx, azy, azz)
	a = m.M
	if dY == sg {
		aa = Fq
		ab = sg
		goto d
	}
	azA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
	a = m.M
	azB = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(azB)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(dY)+64)) = us
	Fr = *(*int32)(unsafe.Add(a, uint32(us)))
	if 1073741823 < Fr {
		goto or
	}
	*(*int32)(unsafe.Add(a, uint32(us))) = Fr + 1
or:
	azC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	azD = m.G23
	azE = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(azE)+uint32(_consts[187])))
	if azC != azD {
		goto os
	}
	azF = m.Env.PyDict_SetItem(m, c, Fs, dY)
	a = m.M
	Ft = azF
ot:
	if 0 <= Ft {
		goto ou
	}
	aD = Fq
	aE = Y
	aF = Z
	aG = c
	aH = 0
	aI = dY
	goto g
os:
	azG = m.Env.PyObject_SetItem(m, c, Fs, dY)
	a = m.M
	Ft = azG
	goto ot
ou:
	Fu = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < Fu {
		goto ck
	}
	Fv = Fu + -1
	*(*int32)(unsafe.Add(a, uint32(dY))) = Fv
	if Fv != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
ck:
	Fw = 974
	sh = 0
	nt = m.G1
	azH = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[188])))
	azI = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[18])))
	azJ = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[1])))
	azK = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[189])))
	dZ = Fn10856(m, nt+856160, sh, azH, sh, azI, azJ, azK)
	a = m.M
	if dZ == sh {
		aa = Fw
		ab = sh
		goto d
	}
	azL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dZ)
	a = m.M
	azM = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(azM)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(dZ)+64)) = ut
	Fx = *(*int32)(unsafe.Add(a, uint32(ut)))
	if 1073741823 < Fx {
		goto ov
	}
	*(*int32)(unsafe.Add(a, uint32(ut))) = Fx + 1
ov:
	azN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	azO = m.G23
	azP = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(azP)+uint32(_consts[190])))
	if azN != azO {
		goto ow
	}
	azQ = m.Env.PyDict_SetItem(m, c, Fy, dZ)
	a = m.M
	Fz = azQ
ox:
	if 0 <= Fz {
		goto oy
	}
	aD = Fw
	aE = Y
	aF = Z
	aG = c
	aH = 0
	aI = dZ
	goto g
ow:
	azR = m.Env.PyObject_SetItem(m, c, Fy, dZ)
	a = m.M
	Fz = azR
	goto ox
oy:
	FA = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < FA {
		goto cl
	}
	FB = FA + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = FB
	if FB != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
cl:
	uu = 1015
	si = 0
	nu = m.G1
	azS = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[191])))
	azT = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[18])))
	azU = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[1])))
	azV = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[192])))
	kH = Fn10856(m, nu+856176, si, azS, si, azT, azU, azV)
	a = m.M
	if kH == si {
		aa = uu
		ab = si
		goto d
	}
	azW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kH
	FC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FC
	azX = m.G1
	azY = *(*int32)(unsafe.Add(a, uint32(azX)+uint32(_consts[52])))
	hS = Fn10857(m, azY, b+52, -2147483647)
	a = m.M
	FD = *(*int32)(unsafe.Add(a, uint32(kH)))
	if 1073741823 < FD {
		goto cm
	}
	FE = FD + -1
	*(*int32)(unsafe.Add(a, uint32(kH))) = FE
	if FE != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, kH)
	a = m.M
cm:
	if hS == 0 {
		aa = uu
		ab = FC
		goto d
	}
	azZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az0 = m.G23
	az1 = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(az1)+uint32(_consts[193])))
	if azZ != az0 {
		goto oz
	}
	az2 = m.Env.PyDict_SetItem(m, c, FF, hS)
	a = m.M
	FG = az2
oA:
	if 0 <= FG {
		goto oB
	}
	aD = uu
	aE = Y
	aF = Z
	aG = c
	aH = 0
	aI = hS
	goto g
oz:
	az3 = m.Env.PyObject_SetItem(m, c, FF, hS)
	a = m.M
	FG = az3
	goto oA
oB:
	FH = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < FH {
		goto cn
	}
	FI = FH + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = FI
	if FI != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
cn:
	uv = 1027
	uw = 0
	nv = m.G1
	az4 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[194])))
	az5 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[18])))
	az6 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[1])))
	az7 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[195])))
	kI = Fn10856(m, nv+856192, 1, az4, uw, az5, az6, az7)
	a = m.M
	if kI == uw {
		aa = uv
		ab = uw
		goto d
	}
	az8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kI
	FJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FJ
	az9 = m.G1
	aAa = *(*int32)(unsafe.Add(a, uint32(az9)+uint32(_consts[196])))
	hT = Fn10857(m, aAa, b+52, -2147483647)
	a = m.M
	FK = *(*int32)(unsafe.Add(a, uint32(kI)))
	if 1073741823 < FK {
		goto co
	}
	FL = FK + -1
	*(*int32)(unsafe.Add(a, uint32(kI))) = FL
	if FL != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, kI)
	a = m.M
co:
	if hT == 0 {
		aa = uv
		ab = FJ
		goto d
	}
	aAb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aAc = m.G23
	aAd = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(aAd)+uint32(_consts[197])))
	if aAb != aAc {
		goto oC
	}
	aAe = m.Env.PyDict_SetItem(m, c, FM, hT)
	a = m.M
	FN = aAe
oD:
	if 0 <= FN {
		goto oE
	}
	aD = uv
	aE = Y
	aF = Z
	aG = c
	aH = 0
	aI = hT
	goto g
oC:
	aAf = m.Env.PyObject_SetItem(m, c, FM, hT)
	a = m.M
	FN = aAf
	goto oD
oE:
	FO = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < FO {
		goto cp
	}
	FP = FO + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = FP
	if FP != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
cp:
	FQ = 1039
	sj = 0
	nw = m.G1
	aAg = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[198])))
	aAh = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[18])))
	aAi = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[1])))
	aAj = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[199])))
	fN = Fn10856(m, nw+856208, sj, aAg, sj, aAh, aAi, aAj)
	a = m.M
	if fN == sj {
		aa = FQ
		ab = sj
		goto d
	}
	aAk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fN)
	a = m.M
	aAl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aAm = m.G23
	aAn = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(aAn)+uint32(_consts[200])))
	if aAl != aAm {
		goto oF
	}
	aAo = m.Env.PyDict_SetItem(m, c, FR, fN)
	a = m.M
	FS = aAo
oG:
	if 0 <= FS {
		goto oH
	}
	aD = FQ
	aE = Y
	aF = Z
	aG = c
	aH = 0
	aI = fN
	goto g
oF:
	aAp = m.Env.PyObject_SetItem(m, c, FR, fN)
	a = m.M
	FS = aAp
	goto oG
oH:
	FT = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < FT {
		goto cq
	}
	FU = FT + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = FU
	if FU != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
cq:
	FV = 1043
	sk = 0
	nx = m.G1
	aAq = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[201])))
	aAr = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[18])))
	aAs = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[1])))
	aAt = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[202])))
	fO = Fn10856(m, nx+856224, sk, aAq, sk, aAr, aAs, aAt)
	a = m.M
	if fO == sk {
		aa = FV
		ab = sk
		goto d
	}
	aAu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fO)
	a = m.M
	aAv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aAw = m.G23
	aAx = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(aAx)+uint32(_consts[203])))
	if aAv != aAw {
		goto oI
	}
	aAy = m.Env.PyDict_SetItem(m, c, FW, fO)
	a = m.M
	FX = aAy
oJ:
	if 0 <= FX {
		goto oK
	}
	aD = FV
	aE = Y
	aF = Z
	aG = c
	aH = 0
	aI = fO
	goto g
oI:
	aAz = m.Env.PyObject_SetItem(m, c, FW, fO)
	a = m.M
	FX = aAz
	goto oJ
oK:
	FY = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < FY {
		goto cr
	}
	FZ = FY + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = FZ
	if FZ != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
cr:
	sl = 0
	ny = m.G1
	aAA = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[204])))
	aAB = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[18])))
	aAC = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[1])))
	aAD = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[205])))
	kJ = Fn10856(m, ny+856240, sl, aAA, sl, aAB, aAC, aAD)
	a = m.M
	if kJ == sl {
		akI = sl
		goto cs
	}
	aAE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kJ
	F0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F0
	aAF = m.G1
	aAG = *(*int32)(unsafe.Add(a, uint32(aAF)+uint32(_consts[52])))
	hU = Fn10857(m, aAG, b+52, -2147483647)
	a = m.M
	F1 = *(*int32)(unsafe.Add(a, uint32(kJ)))
	if 1073741823 < F1 {
		goto ct
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(kJ))) = F2
	if F2 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, kJ)
	a = m.M
ct:
	if hU == 0 {
		akI = F0
		goto cs
	}
	aAH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aAI = m.G23
	aAJ = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(aAJ)+uint32(_consts[206])))
	if aAH != aAI {
		goto oL
	}
	aAK = m.Env.PyDict_SetItem(m, c, F3, hU)
	a = m.M
	F4 = aAK
oM:
	if 0 <= F4 {
		goto oN
	}
	akJ = 0
	akK = hU
oO:
	cj = 0
	E = 1047
	z = Y
	F = cj
	G = Z
	H = c
	I = akJ
	J = akK
	K = cj
	L = cj
	N = cj
	O = cj
	P = cj
	Q = cj
	R = cj
	S = cj
	T = cj
	U = cj
	V = cj
	goto c
cs:
	akJ = 0
	akK = akI
	goto oO
oL:
	aAL = m.Env.PyObject_SetItem(m, c, F3, hU)
	a = m.M
	F4 = aAL
	goto oM
oN:
	F5 = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < F5 {
		goto cu
	}
	F6 = F5 + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = F6
	if F6 != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
cu:
	ux = 0
	nz = m.G1
	aAM = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[207])))
	aAN = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[18])))
	aAO = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[1])))
	aAP = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[208])))
	kK = Fn10856(m, nz+856256, ux, aAM, ux, aAN, aAO, aAP)
	a = m.M
	if kK == 0 {
		bv = 0
		E = 1059
		z = Y
		F = bv
		G = Z
		H = c
		I = bv
		J = ux
		K = bv
		L = bv
		N = bv
		O = bv
		P = bv
		Q = bv
		R = bv
		S = bv
		T = bv
		U = bv
		V = bv
		goto c
	}
	aAQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kK
	F7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F7
	aAR = m.G1
	aAS = *(*int32)(unsafe.Add(a, uint32(aAR)+uint32(_consts[52])))
	hV = Fn10857(m, aAS, b+52, -2147483647)
	a = m.M
	F8 = *(*int32)(unsafe.Add(a, uint32(kK)))
	if 1073741823 < F8 {
		goto cv
	}
	F9 = F8 + -1
	*(*int32)(unsafe.Add(a, uint32(kK))) = F9
	if F9 != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, kK)
	a = m.M
cv:
	if hV != 0 {
		goto oP
	}
	akG = 0
	akH = F7
oQ:
	ci = 0
	E = 1059
	z = Y
	F = ci
	G = Z
	H = c
	I = akG
	J = akH
	K = ci
	L = ci
	N = ci
	O = ci
	P = ci
	Q = ci
	R = ci
	S = ci
	T = ci
	U = ci
	V = ci
	goto c
oP:
	aAT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aAU = m.G23
	aAV = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(aAV)+uint32(_consts[209])))
	if aAT != aAU {
		goto oR
	}
	aAW = m.Env.PyDict_SetItem(m, c, Ga, hV)
	a = m.M
	Gb = aAW
oS:
	if 0 <= Gb {
		goto oT
	}
	akG = 0
	akH = hV
	goto oQ
oR:
	aAX = m.Env.PyObject_SetItem(m, c, Ga, hV)
	a = m.M
	Gb = aAX
	goto oS
oT:
	Gc = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < Gc {
		goto cw
	}
	Gd = Gc + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = Gd
	if Gd != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
cw:
	sm = 0
	nA = m.G1
	aAY = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[210])))
	aAZ = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[18])))
	aA0 = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[1])))
	aA1 = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[211])))
	kL = Fn10856(m, nA+856272, sm, aAY, sm, aAZ, aA0, aA1)
	a = m.M
	if kL == sm {
		akD = sm
		goto cx
	}
	aA2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kL
	Ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ge
	aA3 = m.G1
	aA4 = *(*int32)(unsafe.Add(a, uint32(aA3)+uint32(_consts[52])))
	hW = Fn10857(m, aA4, b+52, -2147483647)
	a = m.M
	Gf = *(*int32)(unsafe.Add(a, uint32(kL)))
	if 1073741823 < Gf {
		goto cy
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(kL))) = Gg
	if Gg != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, kL)
	a = m.M
cy:
	if hW == 0 {
		akD = Ge
		goto cx
	}
	aA5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA6 = m.G23
	aA7 = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(aA7)+uint32(_consts[212])))
	if aA5 != aA6 {
		goto oU
	}
	aA8 = m.Env.PyDict_SetItem(m, c, Gh, hW)
	a = m.M
	Gi = aA8
oV:
	if 0 <= Gi {
		goto oW
	}
	akE = 0
	akF = hW
oX:
	ch = 0
	E = 1070
	z = Y
	F = ch
	G = Z
	H = c
	I = akE
	J = akF
	K = ch
	L = ch
	N = ch
	O = ch
	P = ch
	Q = ch
	R = ch
	S = ch
	T = ch
	U = ch
	V = ch
	goto c
cx:
	akE = 0
	akF = akD
	goto oX
oU:
	aA9 = m.Env.PyObject_SetItem(m, c, Gh, hW)
	a = m.M
	Gi = aA9
	goto oV
oW:
	Gj = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < Gj {
		goto cz
	}
	Gk = Gj + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = Gk
	if Gk != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
cz:
	uy = 0
	nB = m.G1
	aBa = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[213])))
	aBb = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[18])))
	aBc = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[1])))
	aBd = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[214])))
	kM = Fn10856(m, nB+856288, uy, aBa, uy, aBb, aBc, aBd)
	a = m.M
	if kM != 0 {
		goto oY
	}
	w0 = 0
	w1 = uy
cA:
	cg = 0
	E = 1087
	z = Y
	F = cg
	G = Z
	H = c
	I = w0
	J = w1
	K = cg
	L = cg
	N = cg
	O = cg
	P = cg
	Q = cg
	R = cg
	S = cg
	T = cg
	U = cg
	V = cg
	goto c
oY:
	aBe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aBf = m.G1
	aBg = *(*int32)(unsafe.Add(a, uint32(aBf)+uint32(_consts[52])))
	hX = Fn10857(m, aBg, b+52, -2147483647)
	a = m.M
	Gl = *(*int32)(unsafe.Add(a, uint32(kM)))
	if 1073741823 < Gl {
		goto cB
	}
	Gm = Gl + -1
	*(*int32)(unsafe.Add(a, uint32(kM))) = Gm
	if Gm != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, kM)
	a = m.M
cB:
	if hX == 0 {
		Gn = 0
		w0 = Gn
		w1 = Gn
		goto cA
	}
	aBh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aBi = m.G23
	aBj = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(aBj)+uint32(_consts[215])))
	if aBh != aBi {
		goto oZ
	}
	aBk = m.Env.PyDict_SetItem(m, c, Go, hX)
	a = m.M
	Gp = aBk
o0:
	if 0 <= Gp {
		goto o1
	}
	w0 = 0
	w1 = hX
	goto cA
oZ:
	aBl = m.Env.PyObject_SetItem(m, c, Go, hX)
	a = m.M
	Gp = aBl
	goto o0
o1:
	Gq = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < Gq {
		goto cC
	}
	Gr = Gq + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = Gr
	if Gr != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
cC:
	nC = m.G1
	uz = 0
	aBm = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[216])))
	aBn = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[18])))
	aBo = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[1])))
	aBp = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[217])))
	kN = Fn10856(m, nC+856304, uz, aBm, uz, aBn, aBo, aBp)
	a = m.M
	if kN == uz {
		goto cD
	}
	aBq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aBr = m.G1
	aBs = *(*int32)(unsafe.Add(a, uint32(aBr)+uint32(_consts[52])))
	hY = Fn10857(m, aBs, b+52, -2147483647)
	a = m.M
	Gs = *(*int32)(unsafe.Add(a, uint32(kN)))
	if 1073741823 < Gs {
		goto cE
	}
	Gt = Gs + -1
	*(*int32)(unsafe.Add(a, uint32(kN))) = Gt
	if Gt != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, kN)
	a = m.M
cE:
	if hY == 0 {
		goto cD
	}
	aBt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aBu = m.G23
	aBv = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(aBv)+uint32(_consts[218])))
	if aBt != aBu {
		goto o2
	}
	aBw = m.Env.PyDict_SetItem(m, c, Gu, hY)
	a = m.M
	Gv = aBw
o3:
	if 0 <= Gv {
		goto o4
	}
	akB = 0
	akC = hY
o5:
	cf = 0
	E = 1098
	z = Y
	F = cf
	G = Z
	H = c
	I = akB
	J = akC
	K = cf
	L = cf
	N = cf
	O = cf
	P = cf
	Q = cf
	R = cf
	S = cf
	T = cf
	U = cf
	V = cf
	goto c
cD:
	akA = 0
	akB = akA
	akC = akA
	goto o5
o2:
	aBx = m.Env.PyObject_SetItem(m, c, Gu, hY)
	a = m.M
	Gv = aBx
	goto o3
o4:
	Gw = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < Gw {
		goto cF
	}
	Gx = Gw + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = Gx
	if Gx != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
cF:
	nD = m.G1
	uA = 0
	aBy = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[219])))
	aBz = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[18])))
	aBA = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[1])))
	aBB = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[220])))
	kO = Fn10856(m, nD+856320, uA, aBy, uA, aBz, aBA, aBB)
	a = m.M
	if kO == uA {
		goto cG
	}
	aBC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aBD = m.G1
	aBE = *(*int32)(unsafe.Add(a, uint32(aBD)+uint32(_consts[52])))
	hZ = Fn10857(m, aBE, b+52, -2147483647)
	a = m.M
	Gy = *(*int32)(unsafe.Add(a, uint32(kO)))
	if 1073741823 < Gy {
		goto cH
	}
	Gz = Gy + -1
	*(*int32)(unsafe.Add(a, uint32(kO))) = Gz
	if Gz != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, kO)
	a = m.M
cH:
	if hZ == 0 {
		goto cG
	}
	aBF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aBG = m.G23
	aBH = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(aBH)+uint32(_consts[221])))
	if aBF != aBG {
		goto o6
	}
	aBI = m.Env.PyDict_SetItem(m, c, GA, hZ)
	a = m.M
	GB = aBI
o7:
	if 0 <= GB {
		goto o8
	}
	aky = 0
	akz = hZ
o9:
	ce = 0
	E = 1110
	z = Y
	F = ce
	G = Z
	H = c
	I = aky
	J = akz
	K = ce
	L = ce
	N = ce
	O = ce
	P = ce
	Q = ce
	R = ce
	S = ce
	T = ce
	U = ce
	V = ce
	goto c
cG:
	akx = 0
	aky = akx
	akz = akx
	goto o9
o6:
	aBJ = m.Env.PyObject_SetItem(m, c, GA, hZ)
	a = m.M
	GB = aBJ
	goto o7
o8:
	GC = *(*int32)(unsafe.Add(a, uint32(hZ)))
	if 1073741823 < GC {
		goto cI
	}
	GD = GC + -1
	*(*int32)(unsafe.Add(a, uint32(hZ))) = GD
	if GD != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, hZ)
	a = m.M
cI:
	aBK = m.G1
	aBL = *(*int32)(unsafe.Add(a, uint32(aBK)+uint32(_consts[123])))
	fP = Fn10855(m, Z, aBL, Y, c)
	a = m.M
	if fP != 0 {
		goto pa
	}
	uB = 0
	aku = uB
	akv = uB
	akw = uB
pb:
	qq = 0
	akR = aku
	akS = Z
	akT = c
	akU = akv
	akV = akw
	akW = qq
	akX = qq
	akY = qq
	akZ = qq
	ak0 = qq
	goto ni
pa:
	aBM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fP)
	a = m.M
	aBN = m.G1
	aBO = *(*int32)(unsafe.Add(a, uint32(aBN)+uint32(_consts[12])))
	fQ = Fn10859(m, aBO)
	a = m.M
	if fQ == 0 {
		goto cJ
	}
	aBP = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(aBP)+uint32(_consts[122])))
	aBQ = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	GF = *(*int32)(unsafe.Add(a, uint32(aBQ)+72))
	if GF == 0 {
		goto pc
	}
	aBR = m.T0[GF].(func(*base.Module, int32, int32) int32)(m, fQ, GE)
	a = m.M
	kP = aBR
pd:
	if kP != 0 {
		goto pe
	}
	sn = 0
	akp = sn
	akq = sn
	akr = fQ
	aks = sn
	akt = sn
pf:
	gO = 0
	E = 663
	z = Y
	F = akp
	G = Z
	H = c
	I = akq
	J = fP
	K = akr
	L = gO
	N = aks
	O = akt
	P = gO
	Q = gO
	R = gO
	S = gO
	T = gO
	U = gO
	V = gO
	goto c
cJ:
	qp = 0
	akp = qp
	akq = qp
	akr = qp
	aks = qp
	akt = qp
	goto pf
pc:
	aBS = m.Env.PyObject_GetAttr(m, fQ, GE)
	a = m.M
	kP = aBS
	goto pd
pe:
	GG = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < GG {
		goto cK
	}
	GH = GG + -1
	*(*int32)(unsafe.Add(a, uint32(fQ))) = GH
	if GH != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	kQ = Fn10857(m, kP, b+52, -2147483647)
	a = m.M
	GI = *(*int32)(unsafe.Add(a, uint32(kP)))
	if 1073741823 < GI {
		goto cL
	}
	GJ = GI + -1
	*(*int32)(unsafe.Add(a, uint32(kP))) = GJ
	if GJ != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, kP)
	a = m.M
cL:
	if kQ == 0 {
		goto cJ
	}
	GK = m.G1
	aBT = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[1])))
	aBU = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[123])))
	aBV = m.Env.PyDict_SetItem(m, aBT, aBU, kQ)
	a = m.M
	if !(0 <= aBV) {
		aku = kQ
		akv = 0
		akw = fP
		goto pb
	}
	GL = *(*int32)(unsafe.Add(a, uint32(kQ)))
	if 1073741823 < GL {
		goto cM
	}
	GM = GL + -1
	*(*int32)(unsafe.Add(a, uint32(kQ))) = GM
	if GM != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, kQ)
	a = m.M
cM:
	GN = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < GN {
		goto cN
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = GO
	if GO != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
cN:
	GP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < GP {
		goto cO
	}
	GQ = GP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = GQ
	if GQ != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
cO:
	GR = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < GR {
		goto cP
	}
	GS = GR + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = GS
	if GS != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
cP:
	GT = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < GT {
		goto cQ
	}
	GU = GT + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = GU
	if GU != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
cQ:
	GV = 0
	uC = m.G1
	aBW = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[4])))
	GW = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[222])))
	aBX = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[18])))
	cl = Fn10854(m, GV, aBW, GW, GW, aBX, GV)
	a = m.M
	if cl == 0 {
		A = 1
		B = 1123
		goto b
	}
	h0 = m.Env.PyList_New(m, int32(0))
	a = m.M
	if h0 != 0 {
		goto pg
	}
	GX = 0
	akn = GX
	ako = GX
ph:
	bq = 0
	E = 1125
	z = cl
	F = bq
	G = akn
	H = bq
	I = ako
	J = bq
	K = bq
	L = bq
	N = bq
	O = bq
	P = bq
	Q = bq
	R = bq
	S = bq
	T = bq
	U = bq
	V = bq
	goto c
pg:
	aBY = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aBZ = m.G23
	aB0 = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(aB0)+uint32(_consts[223])))
	if aBY != aBZ {
		goto pi
	}
	aB1 = m.Env.PyDict_SetItem(m, cl, GY, h0)
	a = m.M
	GZ = aB1
pj:
	if 0 <= GZ {
		goto pk
	}
	akn = h0
	ako = 0
	goto ph
pi:
	aB2 = m.Env.PyObject_SetItem(m, cl, GY, h0)
	a = m.M
	GZ = aB2
	goto pj
pk:
	G2 = *(*int32)(unsafe.Add(a, uint32(h0)))
	if 1073741823 < G2 {
		goto cR
	}
	G4 = G2 + -1
	*(*int32)(unsafe.Add(a, uint32(h0))) = G4
	if G4 != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, h0)
	a = m.M
cR:
	G8 = m.G1
	aB3 = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[4])))
	aB4 = *(*int32)(unsafe.Add(a, uint32(G8)+uint32(_consts[222])))
	G9 = 1123
	aB5 = m.G10
	h1 = Fn10855(m, aB5, aB4, aB3, cl)
	a = m.M
	if h1 == 0 {
		akl = G9
		akm = cl
		goto cS
	}
	aB6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h1)
	a = m.M
	Ha = m.G1
	aB7 = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[1])))
	aB8 = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[222])))
	aB9 = m.Env.PyDict_SetItem(m, aB7, aB8, h1)
	a = m.M
	if 0 <= aB9 {
		goto pl
	}
	a8 = G9
	a9 = cl
	ba = h1
	bb = 0
	goto j
cS:
	amm = akl
	amn = akm
	amo = 0
	goto lg
pl:
	Hb = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < Hb {
		goto cT
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = Hc
	if Hc != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
cT:
	Hd = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < Hd {
		goto cU
	}
	He = Hd + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = He
	if He != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
cU:
	aCa = m.G1
	aCb = *(*int32)(unsafe.Add(a, uint32(aCa)+uint32(_consts[222])))
	fR = Fn10859(m, aCb)
	a = m.M
	if fR == 0 {
		A = 1
		B = 1128
		goto b
	}
	Hf = 1128
	aCc = m.G1
	aCd = *(*int32)(unsafe.Add(a, uint32(aCc)+uint32(_consts[123])))
	fS = Fn10859(m, aCd)
	a = m.M
	if fS == 0 {
		akl = Hf
		akm = fR
		goto cS
	}
	aCe = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(aCe)+uint32(_consts[224])))
	aCf = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	Hh = *(*int32)(unsafe.Add(a, uint32(aCf)+76))
	if Hh == 0 {
		goto pm
	}
	aCg = m.T0[Hh].(func(*base.Module, int32, int32, int32) int32)(m, fS, Hg, fR)
	a = m.M
	Hi = aCg
pn:
	if 0 <= Hi {
		goto po
	}
	a8 = Hf
	a9 = fR
	ba = fS
	bb = 0
	goto j
pm:
	aCh = m.Env.PyObject_SetAttr(m, fS, Hg, fR)
	a = m.M
	Hi = aCh
	goto pn
po:
	Hj = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < Hj {
		goto cV
	}
	Hk = Hj + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = Hk
	if Hk != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
cV:
	Hl = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < Hl {
		goto cW
	}
	Hm = Hl + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = Hm
	if Hm != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
cW:
	so = m.G1
	aCi = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[4])))
	Hn = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[225])))
	aCj = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[18])))
	aCk = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[226])))
	D = Fn10854(m, 0, aCi, Hn, Hn, aCj, aCk)
	a = m.M
	if D == 0 {
		A = 1
		B = 1131
		goto b
	}
	aCl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aCm = m.G23
	Ho = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[4])))
	Hq = *(*int32)(unsafe.Add(a, uint32(Ho)+uint32(_consts[49])))
	if aCl != aCm {
		goto pp
	}
	aCn = m.Env.PyDict_SetItem(m, D, Hq, Hp)
	a = m.M
	Hr = aCn
pq:
	Hs = 0
	if Hs <= Hr {
		goto pr
	}
	gM = 1140
	gN = Hs
r:
	jU = gM
	jV = D
	jW = gN
	jX = 0
v:
	cd = 0
	ai = jU
	aj = cd
	ak = jV
	al = cd
	am = cd
	an = cd
	ao = jW
	ap = cd
	aq = cd
	ar = cd
	as = cd
	at = jX
	au = cd
	av = cd
	aw = cd
	ax = cd
	goto f
pp:
	aCo = m.Env.PyObject_SetItem(m, D, Hq, Hp)
	a = m.M
	Hr = aCo
	goto pq
pr:
	aCp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aCq = m.G23
	Ht = m.G1
	Hu = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[227])))
	Hv = *(*int32)(unsafe.Add(a, uint32(Ht)+uint32(_consts[228])))
	if aCp != aCq {
		goto ps
	}
	aCr = m.Env.PyDict_SetItem(m, D, Hv, Hu)
	a = m.M
	Hw = aCr
pt:
	uD = 0
	if uD <= Hw {
		goto pu
	}
	gM = 1141
	gN = uD
	goto r
ps:
	aCs = m.Env.PyObject_SetItem(m, D, Hv, Hu)
	a = m.M
	Hw = aCs
	goto pt
pu:
	aCt = m.G1
	aCu = *(*int32)(unsafe.Add(a, uint32(aCt)+uint32(_consts[13])))
	kR = Fn10859(m, aCu)
	a = m.M
	if kR == 0 {
		gM = 1143
		gN = uD
		goto r
	}
	aCv = m.G1
	aCw = *(*int32)(unsafe.Add(a, uint32(aCv)+uint32(_consts[229])))
	kS = Fn10861(m, aCw, kR)
	a = m.M
	if kS == 0 {
		a8 = 1143
		a9 = kR
		ba = D
		bb = 0
		goto j
	}
	Hx = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < Hx {
		goto cX
	}
	Hy = Hx + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = Hy
	if Hy != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
cX:
	Hz = 0
	aCx = m.G1
	aCy = *(*int32)(unsafe.Add(a, uint32(aCx)+uint32(_consts[230])))
	h2 = Fn10862(m, kS, aCy, Hz)
	a = m.M
	if h2 == 0 {
		bO = 0
		ai = 1143
		aj = bO
		ak = D
		al = kS
		am = bO
		an = bO
		ao = Hz
		ap = bO
		aq = bO
		ar = bO
		as = bO
		at = bO
		au = bO
		av = bO
		aw = bO
		ax = bO
		goto f
	}
	HA = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < HA {
		goto cY
	}
	HB = HA + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = HB
	if HB != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
cY:
	aCz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aCA = m.G23
	aCB = m.G1
	HC = *(*int32)(unsafe.Add(a, uint32(aCB)+uint32(_consts[231])))
	if aCz != aCA {
		goto pv
	}
	aCC = m.Env.PyDict_SetItem(m, D, HC, h2)
	a = m.M
	HD = aCC
pw:
	HE = 0
	if HE <= HD {
		goto px
	}
	a8 = 1143
	a9 = h2
	ba = D
	bb = HE
	goto j
pv:
	aCD = m.Env.PyObject_SetItem(m, D, HC, h2)
	a = m.M
	HD = aCD
	goto pw
px:
	HF = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < HF {
		goto cZ
	}
	HG = HF + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = HG
	if HG != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
cZ:
	aCE = m.G1
	aCF = *(*int32)(unsafe.Add(a, uint32(aCE)+uint32(_consts[13])))
	h3 = Fn10859(m, aCF)
	a = m.M
	if h3 == 0 {
		gM = 1145
		gN = 0
		goto r
	}
	aCG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aCH = m.G23
	aCI = m.G1
	HH = *(*int32)(unsafe.Add(a, uint32(aCI)+uint32(_consts[232])))
	if aCG != aCH {
		goto py
	}
	aCJ = m.Env.PyDict_SetItem(m, D, HH, h3)
	a = m.M
	HI = aCJ
pz:
	HJ = 0
	if HJ <= HI {
		goto pA
	}
	a8 = 1145
	a9 = h3
	ba = D
	bb = HJ
	goto j
py:
	aCK = m.Env.PyObject_SetItem(m, D, HH, h3)
	a = m.M
	HI = aCK
	goto pz
pA:
	HK = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < HK {
		goto c0
	}
	HL = HK + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = HL
	if HL != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, h3)
	a = m.M
c0:
	h4 = m.Env.PyDict_New(m)
	a = m.M
	if h4 == 0 {
		gM = 1148
		gN = 0
		goto r
	}
	aCL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aCM = m.G23
	aCN = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(aCN)+uint32(_consts[233])))
	if aCL != aCM {
		goto pB
	}
	aCO = m.Env.PyDict_SetItem(m, D, HM, h4)
	a = m.M
	HN = aCO
pC:
	HO = 0
	if HO <= HN {
		goto pD
	}
	a8 = 1148
	a9 = h4
	ba = D
	bb = HO
	goto j
pB:
	aCP = m.Env.PyObject_SetItem(m, D, HM, h4)
	a = m.M
	HN = aCP
	goto pC
pD:
	HP = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < HP {
		goto c1
	}
	HQ = HP + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = HQ
	if HQ != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
c1:
	uE = 0
	nE = m.G1
	aCQ = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[234])))
	aCR = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[18])))
	aCS = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[1])))
	aCT = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[235])))
	fT = Fn10856(m, nE+856336, uE, aCQ, uE, aCR, aCS, aCT)
	a = m.M
	if fT == 0 {
		gM = 1150
		gN = uE
		goto r
	}
	aCU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fT)
	a = m.M
	aCV = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aCW = m.G23
	aCX = m.G1
	HR = *(*int32)(unsafe.Add(a, uint32(aCX)+uint32(_consts[236])))
	if aCV != aCW {
		goto pE
	}
	aCY = m.Env.PyDict_SetItem(m, D, HR, fT)
	a = m.M
	HS = aCY
pF:
	HT = 0
	if HT <= HS {
		goto pG
	}
	a8 = 1150
	a9 = fT
	ba = D
	bb = HT
	goto j
pE:
	aCZ = m.Env.PyObject_SetItem(m, D, HR, fT)
	a = m.M
	HS = aCZ
	goto pF
pG:
	HU = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < HU {
		goto c2
	}
	HV = HU + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = HV
	if HV != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
c2:
	HW = 0
	nF = m.G1
	aC0 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[237])))
	aC1 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[18])))
	aC2 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[1])))
	aC3 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[238])))
	h5 = Fn10856(m, nF+856352, 2, aC0, HW, aC1, aC2, aC3)
	a = m.M
	if h5 == 0 {
		jU = 1153
		jV = D
		jW = 0
		jX = HW
		goto v
	}
	aC4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h5)
	a = m.M
	h6 = Fn10858(m, h5)
	a = m.M
	if h6 == 0 {
		a8 = 1153
		a9 = h5
		ba = D
		bb = 0
		goto j
	}
	HX = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < HX {
		goto c3
	}
	HY = HX + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = HY
	if HY != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
c3:
	aC5 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aC6 = m.G23
	aC7 = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(aC7)+uint32(_consts[239])))
	if aC5 != aC6 {
		goto pH
	}
	aC8 = m.Env.PyDict_SetItem(m, D, HZ, h6)
	a = m.M
	H0 = aC8
pI:
	H1 = 0
	if H1 <= H0 {
		goto pJ
	}
	bP = 0
	ai = 1153
	aj = bP
	ak = D
	al = h6
	am = bP
	an = bP
	ao = bP
	ap = bP
	aq = bP
	ar = bP
	as = bP
	at = H1
	au = bP
	av = bP
	aw = bP
	ax = bP
	goto f
pH:
	aC9 = m.Env.PyObject_SetItem(m, D, HZ, h6)
	a = m.M
	H0 = aC9
	goto pI
pJ:
	H2 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < H2 {
		goto c4
	}
	H3 = H2 + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = H3
	if H3 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
c4:
	nG = m.G1
	aDa = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[240])))
	aDb = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[18])))
	aDc = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[1])))
	aDd = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[241])))
	h7 = Fn10856(m, nG+856368, 2, aDa, 0, aDb, aDc, aDd)
	a = m.M
	if h7 == 0 {
		gM = 1179
		gN = 0
		goto r
	}
	aDe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h7)
	a = m.M
	h8 = Fn10858(m, h7)
	a = m.M
	if h8 == 0 {
		bw = 0
		ai = 1179
		aj = bw
		ak = D
		al = h7
		am = bw
		an = bw
		ao = bw
		ap = bw
		aq = bw
		ar = bw
		as = bw
		at = bw
		au = bw
		av = bw
		aw = bw
		ax = bw
		goto f
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < H4 {
		goto c5
	}
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = H5
	if H5 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
c5:
	aDf = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aDg = m.G23
	aDh = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(aDh)+uint32(_consts[242])))
	if aDf != aDg {
		goto pK
	}
	aDi = m.Env.PyDict_SetItem(m, D, H6, h8)
	a = m.M
	H7 = aDi
pL:
	H8 = 0
	if H8 <= H7 {
		goto pM
	}
	a8 = 1179
	a9 = h8
	ba = D
	bb = H8
	goto j
pK:
	aDj = m.Env.PyObject_SetItem(m, D, H6, h8)
	a = m.M
	H7 = aDj
	goto pL
pM:
	H9 = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < H9 {
		goto c6
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = Ia
	if Ia != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
c6:
	Ib = 0
	nH = m.G1
	aDk = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[243])))
	aDl = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[18])))
	aDm = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[1])))
	aDn = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[244])))
	h9 = Fn10856(m, nH+856384, 2, aDk, Ib, aDl, aDm, aDn)
	a = m.M
	if h9 == 0 {
		jU = 1205
		jV = D
		jW = 0
		jX = Ib
		goto v
	}
	aDo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h9)
	a = m.M
	ia = Fn10858(m, h9)
	a = m.M
	if ia == 0 {
		a8 = 1205
		a9 = h9
		ba = D
		bb = 0
		goto j
	}
	Ic = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < Ic {
		goto c7
	}
	Id = Ic + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = Id
	if Id != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
c7:
	aDp = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aDq = m.G23
	aDr = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(aDr)+uint32(_consts[245])))
	if aDp != aDq {
		goto pN
	}
	aDs = m.Env.PyDict_SetItem(m, D, Ie, ia)
	a = m.M
	If = aDs
pO:
	Ig = 0
	if Ig <= If {
		goto pP
	}
	bQ = 0
	ai = 1205
	aj = bQ
	ak = D
	al = ia
	am = bQ
	an = bQ
	ao = bQ
	ap = bQ
	aq = bQ
	ar = bQ
	as = bQ
	at = Ig
	au = bQ
	av = bQ
	aw = bQ
	ax = bQ
	goto f
pN:
	aDt = m.Env.PyObject_SetItem(m, D, Ie, ia)
	a = m.M
	If = aDt
	goto pO
pP:
	Ih = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < Ih {
		goto c8
	}
	Ii = Ih + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = Ii
	if Ii != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
c8:
	nI = m.G1
	aDu = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[246])))
	aDv = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[18])))
	aDw = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[1])))
	aDx = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[247])))
	ib = Fn10856(m, nI+856400, 2, aDu, 0, aDv, aDw, aDx)
	a = m.M
	if ib == 0 {
		gM = 1241
		gN = 0
		goto r
	}
	aDy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ib)
	a = m.M
	ic = Fn10858(m, ib)
	a = m.M
	if ic == 0 {
		bx = 0
		ai = 1241
		aj = bx
		ak = D
		al = ib
		am = bx
		an = bx
		ao = bx
		ap = bx
		aq = bx
		ar = bx
		as = bx
		at = bx
		au = bx
		av = bx
		aw = bx
		ax = bx
		goto f
	}
	Ij = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < Ij {
		goto c9
	}
	Ik = Ij + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = Ik
	if Ik != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
c9:
	aDz = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aDA = m.G23
	aDB = m.G1
	Il = *(*int32)(unsafe.Add(a, uint32(aDB)+uint32(_consts[248])))
	if aDz != aDA {
		goto pQ
	}
	aDC = m.Env.PyDict_SetItem(m, D, Il, ic)
	a = m.M
	Im = aDC
pR:
	In = 0
	if In <= Im {
		goto pS
	}
	a8 = 1241
	a9 = ic
	ba = D
	bb = In
	goto j
pQ:
	aDD = m.Env.PyObject_SetItem(m, D, Il, ic)
	a = m.M
	Im = aDD
	goto pR
pS:
	Io = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < Io {
		goto da
	}
	Ip = Io + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = Ip
	if Ip != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
da:
	uF = 0
	nJ = m.G1
	aDE = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[249])))
	aDF = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[18])))
	aDG = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[1])))
	aDH = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[250])))
	fU = Fn10856(m, nJ+856416, uF, aDE, uF, aDF, aDG, aDH)
	a = m.M
	if fU == 0 {
		jU = 1254
		jV = D
		jW = 0
		jX = uF
		goto v
	}
	aDI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fU)
	a = m.M
	aDJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aDK = m.G23
	aDL = m.G1
	Iq = *(*int32)(unsafe.Add(a, uint32(aDL)+uint32(_consts[251])))
	if aDJ != aDK {
		goto pT
	}
	aDM = m.Env.PyDict_SetItem(m, D, Iq, fU)
	a = m.M
	Ir = aDM
pU:
	Is = 0
	if Is <= Ir {
		goto pV
	}
	a8 = 1254
	a9 = fU
	ba = D
	bb = Is
	goto j
pT:
	aDN = m.Env.PyObject_SetItem(m, D, Iq, fU)
	a = m.M
	Ir = aDN
	goto pU
pV:
	It = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < It {
		goto db
	}
	Iu = It + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = Iu
	if Iu != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
db:
	Iv = m.G1
	aDO = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[4])))
	aDP = *(*int32)(unsafe.Add(a, uint32(Iv)+uint32(_consts[225])))
	aDQ = m.G10
	id = Fn10855(m, aDQ, aDP, aDO, D)
	a = m.M
	if id == 0 {
		Iw = 0
		jU = 1131
		jV = D
		jW = Iw
		jX = Iw
		goto v
	}
	aDR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, id)
	a = m.M
	Ix = 0
	Iy = m.G1
	aDS = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[1])))
	aDT = *(*int32)(unsafe.Add(a, uint32(Iy)+uint32(_consts[225])))
	aDU = m.Env.PyDict_SetItem(m, aDS, aDT, id)
	a = m.M
	if !(Ix <= aDU) {
		a8 = 1131
		a9 = id
		ba = D
		bb = Ix
		goto j
	}
	Iz = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < Iz {
		goto dc
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = IA
	if IA != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
dc:
	IB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < IB {
		goto dd
	}
	IC = IB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = IC
	if IC != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
dd:
	aDV = m.G1
	aDW = *(*int32)(unsafe.Add(a, uint32(aDV)+uint32(_consts[225])))
	ie = Fn10859(m, aDW)
	a = m.M
	if ie == 0 {
		A = 1
		B = 1263
		goto b
	}
	aDX = m.G1
	aDY = *(*int32)(unsafe.Add(a, uint32(aDX)+uint32(_consts[88])))
	kT = Fn10859(m, aDY)
	a = m.M
	if kT == 0 {
		ID = 0
		jU = 1263
		jV = ie
		jW = ID
		jX = ID
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kT
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ie
	IE = 1263
	aX = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aX == 0 {
		a8 = IE
		a9 = kT
		ba = ie
		bb = 0
		goto j
	}
	IF = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < IF {
		goto de
	}
	IG = IF + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = IG
	if IG != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
de:
	IH = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < IH {
		goto df
	}
	II = IH + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = II
	if II != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
df:
	IJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < IJ {
		goto pW
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = IJ + 1
pW:
	az = Fn10852(m, aX)
	a = m.M
	if az == 0 {
		uG = 0
		aD = IE
		aE = aX
		aF = uG
		aG = aX
		aH = uG
		aI = uG
		goto g
	}
	IK = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < IK {
		goto dg
	}
	IL = IK + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = IL
	if IL != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
dg:
	aC = Fn10853(m, az)
	a = m.M
	if aC == 0 {
		by = 0
		ai = 1263
		aj = by
		ak = az
		al = aX
		am = by
		an = by
		ao = by
		ap = by
		aq = by
		ar = by
		as = by
		at = by
		au = by
		av = by
		aw = by
		ax = by
		goto f
	}
	sp = 1263
	uH = m.G1
	IM = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[252])))
	aDZ = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[18])))
	aD0 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[253])))
	W = Fn10854(m, aC, az, IM, IM, aDZ, aD0)
	a = m.M
	if W == 0 {
		IN = 0
		aD = sp
		aE = aC
		aF = az
		aG = aX
		aH = IN
		aI = IN
		goto g
	}
	if az == aX {
		goto pX
	}
	aD1 = m.G1
	aD2 = m.Env.PyDict_SetItemString(m, W, aD1+79663, aX)
	a = m.M
	if !(0 <= aD2) {
		aD = sp
		aE = aC
		aF = az
		aG = aX
		aH = 0
		aI = W
		goto g
	}
pX:
	IO = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < IO {
		goto dh
	}
	IP = IO + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = IP
	if IP != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
dh:
	aD3 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aD4 = m.G23
	IQ = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[254])))
	IS = *(*int32)(unsafe.Add(a, uint32(IQ)+uint32(_consts[49])))
	if aD3 != aD4 {
		goto pY
	}
	aD5 = m.Env.PyDict_SetItem(m, W, IS, IR)
	a = m.M
	IT = aD5
pZ:
	IU = 0
	if IU <= IT {
		goto p0
	}
	aki = 1267
	akj = IU
p1:
	akk = 0
	qH = aki
	qI = aC
	qJ = akj
	qK = az
	qL = akk
	qM = akk
	qN = W
	goto E
pY:
	aD6 = m.Env.PyObject_SetItem(m, W, IS, IR)
	a = m.M
	IT = aD6
	goto pZ
p0:
	nK = m.G1
	IV = 0
	aD7 = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[255])))
	aD8 = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[18])))
	aD9 = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[1])))
	aEa = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[256])))
	fV = Fn10856(m, nK+856432, IV, aD7, IV, aD8, aD9, aEa)
	a = m.M
	if fV != 0 {
		goto p2
	}
	IW = 0
	akg = IW
	akh = IW
p3:
	cc = 0
	E = 1269
	z = aC
	F = cc
	G = az
	H = akg
	I = akh
	J = W
	K = cc
	L = cc
	N = cc
	O = cc
	P = cc
	Q = cc
	R = cc
	S = cc
	T = cc
	U = cc
	V = cc
	goto c
p2:
	aEb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fV)
	a = m.M
	aEc = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aEd = m.G23
	aEe = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(aEe)+uint32(_consts[257])))
	if aEc != aEd {
		goto p4
	}
	aEf = m.Env.PyDict_SetItem(m, W, IX, fV)
	a = m.M
	IY = aEf
p5:
	if 0 <= IY {
		goto p6
	}
	akg = fV
	akh = 0
	goto p3
p4:
	aEg = m.Env.PyObject_SetItem(m, W, IX, fV)
	a = m.M
	IY = aEg
	goto p5
p6:
	IZ = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < IZ {
		goto di
	}
	I0 = IZ + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = I0
	if I0 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
di:
	nL = m.G1
	uI = 0
	aEh = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[258])))
	aEi = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[18])))
	aEj = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[1])))
	aEk = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[259])))
	kU = Fn10856(m, nL+856448, uI, aEh, uI, aEi, aEj, aEk)
	a = m.M
	if kU == uI {
		goto dj
	}
	aEl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aEm = m.G1
	aEn = *(*int32)(unsafe.Add(a, uint32(aEm)+uint32(_consts[52])))
	ig = Fn10857(m, aEn, b+52, -2147483647)
	a = m.M
	I1 = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < I1 {
		goto dk
	}
	I2 = I1 + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = I2
	if I2 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
dk:
	if ig == 0 {
		goto dj
	}
	aEo = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aEp = m.G23
	aEq = m.G1
	I3 = *(*int32)(unsafe.Add(a, uint32(aEq)+uint32(_consts[260])))
	if aEo != aEp {
		goto p7
	}
	aEr = m.Env.PyDict_SetItem(m, W, I3, ig)
	a = m.M
	I4 = aEr
p8:
	if 0 <= I4 {
		goto p9
	}
	ake = ig
	akf = 0
qa:
	cb = 0
	E = 1304
	z = aC
	F = cb
	G = az
	H = ake
	I = akf
	J = W
	K = cb
	L = cb
	N = cb
	O = cb
	P = cb
	Q = cb
	R = cb
	S = cb
	T = cb
	U = cb
	V = cb
	goto c
dj:
	akd = 0
	ake = akd
	akf = akd
	goto qa
p7:
	aEs = m.Env.PyObject_SetItem(m, W, I3, ig)
	a = m.M
	I4 = aEs
	goto p8
p9:
	I5 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < I5 {
		goto dl
	}
	I6 = I5 + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = I6
	if I6 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
dl:
	nM = m.G1
	uJ = 0
	aEt = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[261])))
	aEu = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[18])))
	aEv = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[1])))
	aEw = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[262])))
	kV = Fn10856(m, nM+856464, uJ, aEt, uJ, aEu, aEv, aEw)
	a = m.M
	if kV == uJ {
		goto dm
	}
	aEx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aEy = m.G1
	aEz = *(*int32)(unsafe.Add(a, uint32(aEy)+uint32(_consts[52])))
	ih = Fn10857(m, aEz, b+52, -2147483647)
	a = m.M
	I7 = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < I7 {
		goto dn
	}
	I8 = I7 + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = I8
	if I8 != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
dn:
	if ih == 0 {
		goto dm
	}
	aEA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aEB = m.G23
	aEC = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(aEC)+uint32(_consts[206])))
	if aEA != aEB {
		goto qb
	}
	aED = m.Env.PyDict_SetItem(m, W, I9, ih)
	a = m.M
	Ja = aED
qc:
	if 0 <= Ja {
		goto qd
	}
	akb = ih
	akc = 0
qe:
	ca = 0
	E = 1309
	z = aC
	F = ca
	G = az
	H = akb
	I = akc
	J = W
	K = ca
	L = ca
	N = ca
	O = ca
	P = ca
	Q = ca
	R = ca
	S = ca
	T = ca
	U = ca
	V = ca
	goto c
dm:
	aka = 0
	akb = aka
	akc = aka
	goto qe
qb:
	aEE = m.Env.PyObject_SetItem(m, W, I9, ih)
	a = m.M
	Ja = aEE
	goto qc
qd:
	Jb = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < Jb {
		goto do
	}
	Jc = Jb + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = Jc
	if Jc != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
do:
	aEF = m.G1
	aEG = *(*int32)(unsafe.Add(a, uint32(aEF)+uint32(_consts[12])))
	fW = Fn10859(m, aEG)
	a = m.M
	if fW == 0 {
		goto dp
	}
	aEH = m.G1
	Jd = *(*int32)(unsafe.Add(a, uint32(aEH)+uint32(_consts[263])))
	aEI = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	Je = *(*int32)(unsafe.Add(a, uint32(aEI)+72))
	if Je == 0 {
		goto qf
	}
	aEJ = m.T0[Je].(func(*base.Module, int32, int32) int32)(m, fW, Jd)
	a = m.M
	kW = aEJ
qg:
	if kW != 0 {
		goto qh
	}
	kX = 0
	aj3 = kX
	aj4 = kX
	aj5 = kX
	aj6 = kX
	aj7 = kX
	aj8 = kX
	aj9 = fW
qi:
	jT = 0
	E = 1321
	z = aC
	F = aj3
	G = az
	H = aj4
	I = aj5
	J = W
	K = aj6
	L = jT
	N = aj7
	O = aj8
	P = aj9
	Q = jT
	R = jT
	S = jT
	T = jT
	U = jT
	V = jT
	goto c
dp:
	jS = 0
	aj3 = jS
	aj4 = jS
	aj5 = jS
	aj6 = jS
	aj7 = jS
	aj8 = jS
	aj9 = jS
	goto qi
qf:
	aEK = m.Env.PyObject_GetAttr(m, fW, Jd)
	a = m.M
	kW = aEK
	goto qg
qh:
	Jf = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < Jf {
		goto dq
	}
	Jg = Jf + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = Jg
	if Jg != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
dq:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	kY = Fn10857(m, kW, b+52, -2147483648)
	a = m.M
	Jh = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < Jh {
		goto dr
	}
	Ji = Jh + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = Ji
	if Ji != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, kW)
	a = m.M
dr:
	if kY == 0 {
		goto dp
	}
	nN = m.G1
	Jj = 0
	aEL = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[264])))
	aEM = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[18])))
	aEN = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[1])))
	aEO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[265])))
	kZ = Fn10856(m, nN+856480, Jj, aEL, Jj, aEM, aEN, aEO)
	a = m.M
	if kZ != 0 {
		goto qj
	}
	nO = 0
	ajX = nO
	ajY = nO
	ajZ = nO
	aj0 = kY
	aj1 = nO
	aj2 = nO
qk:
	gL = 0
	E = 1320
	z = aC
	F = ajX
	G = az
	H = ajY
	I = ajZ
	J = W
	K = aj0
	L = gL
	N = aj1
	O = aj2
	P = gL
	Q = gL
	R = gL
	S = gL
	T = gL
	U = gL
	V = gL
	goto c
qj:
	aEP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	nP = Fn10857(m, kY, b+52, -2147483647)
	a = m.M
	Jk = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < Jk {
		goto ds
	}
	Jl = Jk + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = Jl
	if Jl != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
ds:
	Jm = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < Jm {
		goto dt
	}
	Jn = Jm + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = Jn
	if Jn != 0 {
		goto dt
	}
	m.Env.X_Py_Dealloc(m, kY)
	a = m.M
dt:
	if nP == 0 {
		bj = 0
		E = 1321
		z = aC
		F = bj
		G = az
		H = bj
		I = bj
		J = W
		K = bj
		L = bj
		N = bj
		O = bj
		P = bj
		Q = bj
		R = bj
		S = bj
		T = bj
		U = bj
		V = bj
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aEQ = m.G1
	aER = *(*int32)(unsafe.Add(a, uint32(aEQ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nP
	ii = Fn10857(m, aER, b+52, -2147483647)
	a = m.M
	Jo = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < Jo {
		goto du
	}
	Jp = Jo + -1
	*(*int32)(unsafe.Add(a, uint32(nP))) = Jp
	if Jp != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, nP)
	a = m.M
du:
	if ii != 0 {
		goto ql
	}
	Jq = 0
	ajV = Jq
	ajW = Jq
qm:
	sT = 0
	ajX = sT
	ajY = ajV
	ajZ = ajW
	aj0 = sT
	aj1 = sT
	aj2 = sT
	goto qk
ql:
	aES = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aET = m.G23
	aEU = m.G1
	Jr = *(*int32)(unsafe.Add(a, uint32(aEU)+uint32(_consts[212])))
	if aES != aET {
		goto qn
	}
	aEV = m.Env.PyDict_SetItem(m, W, Jr, ii)
	a = m.M
	Js = aEV
qo:
	if 0 <= Js {
		goto qp
	}
	ajV = ii
	ajW = 0
	goto qm
qn:
	aEW = m.Env.PyObject_SetItem(m, W, Jr, ii)
	a = m.M
	Js = aEW
	goto qo
qp:
	Jt = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < Jt {
		goto dv
	}
	Ju = Jt + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = Ju
	if Ju != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
dv:
	aEX = m.G1
	aEY = *(*int32)(unsafe.Add(a, uint32(aEX)+uint32(_consts[12])))
	fX = Fn10859(m, aEY)
	a = m.M
	if fX == 0 {
		goto dw
	}
	aEZ = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(aEZ)+uint32(_consts[263])))
	aE0 = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	Jw = *(*int32)(unsafe.Add(a, uint32(aE0)+72))
	if Jw == 0 {
		goto qq
	}
	aE1 = m.T0[Jw].(func(*base.Module, int32, int32) int32)(m, fX, Jv)
	a = m.M
	k0 = aE1
qr:
	if k0 != 0 {
		goto qs
	}
	sq = 0
	ajQ = sq
	ajR = sq
	ajS = sq
	ajT = sq
	ajU = fX
qt:
	fd = 0
	E = 1343
	z = aC
	F = ajQ
	G = az
	H = ajR
	I = ajS
	J = W
	K = fd
	L = fd
	N = ajT
	O = ajU
	P = fd
	Q = fd
	R = fd
	S = fd
	T = fd
	U = fd
	V = fd
	goto c
dw:
	qo = 0
	ajQ = qo
	ajR = qo
	ajS = qo
	ajT = qo
	ajU = qo
	goto qt
qq:
	aE2 = m.Env.PyObject_GetAttr(m, fX, Jv)
	a = m.M
	k0 = aE2
	goto qr
qs:
	Jx = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < Jx {
		goto dx
	}
	Jy = Jx + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = Jy
	if Jy != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
dx:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	k1 = Fn10857(m, k0, b+52, -2147483648)
	a = m.M
	Jz = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < Jz {
		goto dy
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = JA
	if JA != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
dy:
	if k1 == 0 {
		goto dw
	}
	nQ = m.G1
	JB = 0
	aE3 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[266])))
	aE4 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[18])))
	aE5 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[1])))
	aE6 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[267])))
	k2 = Fn10856(m, nQ+856496, JB, aE3, JB, aE4, aE5, aE6)
	a = m.M
	if k2 != 0 {
		goto qu
	}
	ij = 0
	ajI = ij
	ajJ = ij
	ajK = ij
	ajL = ij
	ajM = ij
	ajN = ij
	ajO = ij
	ajP = k1
qv:
	mb = 0
	E = 1342
	z = aC
	F = ajI
	G = az
	H = ajJ
	I = ajK
	J = W
	K = ajL
	L = mb
	N = ajM
	O = ajN
	P = ajO
	Q = ajP
	R = mb
	S = mb
	T = mb
	U = mb
	V = mb
	goto c
qu:
	aE7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	nR = Fn10857(m, k1, b+52, -2147483647)
	a = m.M
	JC = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < JC {
		goto dz
	}
	JD = JC + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = JD
	if JD != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
dz:
	JE = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < JE {
		goto dA
	}
	JF = JE + -1
	*(*int32)(unsafe.Add(a, uint32(k1))) = JF
	if JF != 0 {
		goto dA
	}
	m.Env.X_Py_Dealloc(m, k1)
	a = m.M
dA:
	if nR == 0 {
		bk = 0
		E = 1343
		z = aC
		F = bk
		G = az
		H = bk
		I = bk
		J = W
		K = bk
		L = bk
		N = bk
		O = bk
		P = bk
		Q = bk
		R = bk
		S = bk
		T = bk
		U = bk
		V = bk
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aE8 = m.G1
	aE9 = *(*int32)(unsafe.Add(a, uint32(aE8)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nR
	ik = Fn10857(m, aE9, b+52, -2147483647)
	a = m.M
	JG = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < JG {
		goto dB
	}
	JH = JG + -1
	*(*int32)(unsafe.Add(a, uint32(nR))) = JH
	if JH != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, nR)
	a = m.M
dB:
	if ik != 0 {
		goto qw
	}
	JI = 0
	ajG = JI
	ajH = JI
qx:
	ma = 0
	ajI = ma
	ajJ = ajG
	ajK = ajH
	ajL = ma
	ajM = ma
	ajN = ma
	ajO = ma
	ajP = ma
	goto qv
qw:
	aFa = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aFb = m.G23
	aFc = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(aFc)+uint32(_consts[215])))
	if aFa != aFb {
		goto qy
	}
	aFd = m.Env.PyDict_SetItem(m, W, JJ, ik)
	a = m.M
	JK = aFd
qz:
	if 0 <= JK {
		goto qA
	}
	ajG = ik
	ajH = 0
	goto qx
qy:
	aFe = m.Env.PyObject_SetItem(m, W, JJ, ik)
	a = m.M
	JK = aFe
	goto qz
qA:
	JL = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < JL {
		goto dC
	}
	JM = JL + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = JM
	if JM != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
dC:
	nS = m.G1
	uK = 0
	aFf = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[268])))
	aFg = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[18])))
	aFh = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[1])))
	aFi = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[269])))
	k3 = Fn10856(m, nS+856512, uK, aFf, uK, aFg, aFh, aFi)
	a = m.M
	if k3 == uK {
		goto dD
	}
	aFj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aFk = m.G1
	aFl = *(*int32)(unsafe.Add(a, uint32(aFk)+uint32(_consts[52])))
	il = Fn10857(m, aFl, b+52, -2147483647)
	a = m.M
	JN = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < JN {
		goto dE
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = JO
	if JO != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
dE:
	if il == 0 {
		goto dD
	}
	aFm = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aFn = m.G23
	aFo = m.G1
	JP = *(*int32)(unsafe.Add(a, uint32(aFo)+uint32(_consts[193])))
	if aFm != aFn {
		goto qB
	}
	aFp = m.Env.PyDict_SetItem(m, W, JP, il)
	a = m.M
	JQ = aFp
qC:
	if 0 <= JQ {
		goto qD
	}
	ajE = il
	ajF = 0
qE:
	b9 = 0
	E = 1360
	z = aC
	F = b9
	G = az
	H = ajE
	I = ajF
	J = W
	K = b9
	L = b9
	N = b9
	O = b9
	P = b9
	Q = b9
	R = b9
	S = b9
	T = b9
	U = b9
	V = b9
	goto c
dD:
	ajD = 0
	ajE = ajD
	ajF = ajD
	goto qE
qB:
	aFq = m.Env.PyObject_SetItem(m, W, JP, il)
	a = m.M
	JQ = aFq
	goto qC
qD:
	JR = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < JR {
		goto dF
	}
	JS = JR + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = JS
	if JS != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
dF:
	nT = m.G1
	uL = 0
	aFr = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[270])))
	aFs = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[18])))
	aFt = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[1])))
	aFu = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[271])))
	k4 = Fn10856(m, nT+856528, uL, aFr, uL, aFs, aFt, aFu)
	a = m.M
	if k4 == uL {
		goto dG
	}
	aFv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aFw = m.G1
	aFx = *(*int32)(unsafe.Add(a, uint32(aFw)+uint32(_consts[52])))
	im = Fn10857(m, aFx, b+52, -2147483647)
	a = m.M
	JT = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 1073741823 < JT {
		goto dH
	}
	JU = JT + -1
	*(*int32)(unsafe.Add(a, uint32(k4))) = JU
	if JU != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, k4)
	a = m.M
dH:
	if im == 0 {
		goto dG
	}
	aFy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aFz = m.G23
	aFA = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(aFA)+uint32(_consts[218])))
	if aFy != aFz {
		goto qF
	}
	aFB = m.Env.PyDict_SetItem(m, W, JV, im)
	a = m.M
	JW = aFB
qG:
	if 0 <= JW {
		goto qH
	}
	ajB = im
	ajC = 0
qI:
	b8 = 0
	E = 1371
	z = aC
	F = b8
	G = az
	H = ajB
	I = ajC
	J = W
	K = b8
	L = b8
	N = b8
	O = b8
	P = b8
	Q = b8
	R = b8
	S = b8
	T = b8
	U = b8
	V = b8
	goto c
dG:
	ajA = 0
	ajB = ajA
	ajC = ajA
	goto qI
qF:
	aFC = m.Env.PyObject_SetItem(m, W, JV, im)
	a = m.M
	JW = aFC
	goto qG
qH:
	JX = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < JX {
		goto dI
	}
	JY = JX + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = JY
	if JY != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
dI:
	nU = m.G1
	uM = 0
	aFD = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[272])))
	aFE = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[18])))
	aFF = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[1])))
	aFG = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[273])))
	k5 = Fn10856(m, nU+856544, uM, aFD, uM, aFE, aFF, aFG)
	a = m.M
	if k5 == uM {
		goto dJ
	}
	aFH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aFI = m.G1
	aFJ = *(*int32)(unsafe.Add(a, uint32(aFI)+uint32(_consts[52])))
	in = Fn10857(m, aFJ, b+52, -2147483647)
	a = m.M
	JZ = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < JZ {
		goto dK
	}
	J0 = JZ + -1
	*(*int32)(unsafe.Add(a, uint32(k5))) = J0
	if J0 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, k5)
	a = m.M
dK:
	if in == 0 {
		goto dJ
	}
	aFK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aFL = m.G23
	aFM = m.G1
	J1 = *(*int32)(unsafe.Add(a, uint32(aFM)+uint32(_consts[221])))
	if aFK != aFL {
		goto qJ
	}
	aFN = m.Env.PyDict_SetItem(m, W, J1, in)
	a = m.M
	J2 = aFN
qK:
	if 0 <= J2 {
		goto qL
	}
	ajy = in
	ajz = 0
qM:
	b7 = 0
	E = 1382
	z = aC
	F = b7
	G = az
	H = ajy
	I = ajz
	J = W
	K = b7
	L = b7
	N = b7
	O = b7
	P = b7
	Q = b7
	R = b7
	S = b7
	T = b7
	U = b7
	V = b7
	goto c
dJ:
	ajx = 0
	ajy = ajx
	ajz = ajx
	goto qM
qJ:
	aFO = m.Env.PyObject_SetItem(m, W, J1, in)
	a = m.M
	J2 = aFO
	goto qK
qL:
	J3 = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < J3 {
		goto dL
	}
	J4 = J3 + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = J4
	if J4 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
dL:
	nV = m.G1
	uN = 0
	aFP = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[274])))
	aFQ = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[18])))
	aFR = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[1])))
	aFS = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[275])))
	k6 = Fn10856(m, nV+856560, uN, aFP, uN, aFQ, aFR, aFS)
	a = m.M
	if k6 == uN {
		goto dM
	}
	aFT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aFU = m.G1
	aFV = *(*int32)(unsafe.Add(a, uint32(aFU)+uint32(_consts[52])))
	io = Fn10857(m, aFV, b+52, -2147483647)
	a = m.M
	J5 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < J5 {
		goto dN
	}
	J6 = J5 + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = J6
	if J6 != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
dN:
	if io == 0 {
		goto dM
	}
	aFW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aFX = m.G23
	aFY = m.G1
	J7 = *(*int32)(unsafe.Add(a, uint32(aFY)+uint32(_consts[209])))
	if aFW != aFX {
		goto qN
	}
	aFZ = m.Env.PyDict_SetItem(m, W, J7, io)
	a = m.M
	J8 = aFZ
qO:
	if 0 <= J8 {
		goto qP
	}
	ajv = io
	ajw = 0
qQ:
	b6 = 0
	E = 1392
	z = aC
	F = b6
	G = az
	H = ajv
	I = ajw
	J = W
	K = b6
	L = b6
	N = b6
	O = b6
	P = b6
	Q = b6
	R = b6
	S = b6
	T = b6
	U = b6
	V = b6
	goto c
dM:
	aju = 0
	ajv = aju
	ajw = aju
	goto qQ
qN:
	aF0 = m.Env.PyObject_SetItem(m, W, J7, io)
	a = m.M
	J8 = aF0
	goto qO
qP:
	J9 = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < J9 {
		goto dO
	}
	Ka = J9 + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = Ka
	if Ka != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
dO:
	nW = m.G1
	uO = 0
	aF1 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[276])))
	aF2 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[18])))
	aF3 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[1])))
	aF4 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[277])))
	k7 = Fn10856(m, nW+856576, uO, aF1, uO, aF2, aF3, aF4)
	a = m.M
	if k7 == uO {
		goto dP
	}
	aF5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aF6 = m.G1
	aF7 = *(*int32)(unsafe.Add(a, uint32(aF6)+uint32(_consts[52])))
	ip = Fn10857(m, aF7, b+52, -2147483647)
	a = m.M
	Kb = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < Kb {
		goto dQ
	}
	Kc = Kb + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = Kc
	if Kc != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
dQ:
	if ip == 0 {
		goto dP
	}
	aF8 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aF9 = m.G23
	aGa = m.G1
	Kd = *(*int32)(unsafe.Add(a, uint32(aGa)+uint32(_consts[278])))
	if aF8 != aF9 {
		goto qR
	}
	aGb = m.Env.PyDict_SetItem(m, W, Kd, ip)
	a = m.M
	Ke = aGb
qS:
	if 0 <= Ke {
		goto qT
	}
	ajs = ip
	ajt = 0
qU:
	b5 = 0
	E = 1402
	z = aC
	F = b5
	G = az
	H = ajs
	I = ajt
	J = W
	K = b5
	L = b5
	N = b5
	O = b5
	P = b5
	Q = b5
	R = b5
	S = b5
	T = b5
	U = b5
	V = b5
	goto c
dP:
	ajr = 0
	ajs = ajr
	ajt = ajr
	goto qU
qR:
	aGc = m.Env.PyObject_SetItem(m, W, Kd, ip)
	a = m.M
	Ke = aGc
	goto qS
qT:
	Kf = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < Kf {
		goto dR
	}
	Kg = Kf + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = Kg
	if Kg != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
dR:
	aGd = m.G1
	aGe = *(*int32)(unsafe.Add(a, uint32(aGd)+uint32(_consts[252])))
	iq = Fn10855(m, aC, aGe, az, W)
	a = m.M
	if iq == 0 {
		aki = sp
		akj = 0
		goto p1
	}
	aGf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iq)
	a = m.M
	Kh = m.G1
	aGg = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[1])))
	aGh = *(*int32)(unsafe.Add(a, uint32(Kh)+uint32(_consts[252])))
	aGi = m.Env.PyDict_SetItem(m, aGg, aGh, iq)
	a = m.M
	if !(0 <= aGi) {
		aD = sp
		aE = aC
		aF = az
		aG = iq
		aH = 0
		aI = W
		goto g
	}
	Ki = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < Ki {
		goto dS
	}
	Kj = Ki + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = Kj
	if Kj != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
dS:
	Kk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < Kk {
		goto dT
	}
	Kl = Kk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = Kl
	if Kl != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dT:
	Km = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Km {
		goto dU
	}
	Kn = Km + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = Kn
	if Kn != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
dU:
	Ko = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Ko {
		goto dV
	}
	Kp = Ko + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Kp
	if Kp != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
dV:
	aGj = m.G1
	aGk = *(*int32)(unsafe.Add(a, uint32(aGj)+uint32(_consts[252])))
	k8 = Fn10859(m, aGk)
	a = m.M
	if k8 == 0 {
		A = 1
		B = 1413
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = k8
	aY = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if aY == 0 {
		Kq = 0
		jU = 1413
		jV = k8
		jW = Kq
		jX = Kq
		goto v
	}
	Kr = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < Kr {
		goto dW
	}
	Ks = Kr + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = Ks
	if Ks != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
dW:
	Kt = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Kt {
		goto qV
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = Kt + 1
qV:
	sr = 1413
	bz = Fn10852(m, aY)
	a = m.M
	if bz == 0 {
		Ku = 0
		qC = sr
		qD = aY
		qE = aY
		qF = Ku
		qG = Ku
		goto D
	}
	Kv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Kv {
		goto dX
	}
	Kw = Kv + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = Kw
	if Kw != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
dX:
	cT = Fn10853(m, bz)
	a = m.M
	if cT == 0 {
		Kx = 0
		qC = sr
		qD = aY
		qE = Kx
		qF = Kx
		qG = bz
		goto D
	}
	Ky = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[279])))
	aGl = *(*int32)(unsafe.Add(a, uint32(Ky)+uint32(_consts[18])))
	X = Fn10854(m, cT, bz, Kz, Kz, aGl, 0)
	a = m.M
	if X == 0 {
		qC = sr
		qD = aY
		qE = cT
		qF = 0
		qG = bz
		goto D
	}
	if bz == aY {
		goto qW
	}
	aGm = m.G1
	aGn = m.Env.PyDict_SetItemString(m, X, aGm+79663, aY)
	a = m.M
	if !(0 <= aGn) {
		aD = sr
		aE = aY
		aF = cT
		aG = X
		aH = 0
		aI = bz
		goto g
	}
qW:
	KA = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < KA {
		goto dY
	}
	KB = KA + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = KB
	if KB != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
dY:
	uP = 0
	nX = m.G1
	aGo = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[280])))
	aGp = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[18])))
	aGq = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[1])))
	aGr = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[281])))
	fY = Fn10856(m, nX+856592, uP, aGo, uP, aGp, aGq, aGr)
	a = m.M
	if fY != 0 {
		goto qX
	}
	wY = 1415
	wZ = uP
dZ:
	ai7 = wY
	ai8 = 0
	ai9 = wZ
qY:
	aja = ai7
	ajb = ai8
	ajc = ai9
	ajd = 0
qZ:
	sS = 0
	e5 = aja
	e6 = ajb
	e7 = sS
	e8 = ajc
	e9 = ajd
	fa = sS
	fb = sS
	fc = sS
o:
	qn = 0
	aje = e5
	ajf = qn
	ajg = qn
	ajh = e6
	aji = qn
	ajj = qn
	ajk = qn
	ajl = e7
	ajm = e8
	ajn = e9
	ajo = fa
	ajp = fb
	ajq = fc
q0:
	ai = aje
	aj = ajf
	ak = cT
	al = X
	am = bz
	an = ajg
	ao = ajh
	ap = aji
	aq = ajj
	ar = ajk
	as = ajl
	at = ajm
	au = ajn
	av = ajo
	aw = ajp
	ax = ajq
	goto f
qX:
	aGs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fY)
	a = m.M
	aGt = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aGu = m.G23
	aGv = m.G1
	KC = *(*int32)(unsafe.Add(a, uint32(aGv)+uint32(_consts[257])))
	if aGt != aGu {
		goto q1
	}
	aGw = m.Env.PyDict_SetItem(m, X, KC, fY)
	a = m.M
	KD = aGw
q2:
	KE = 0
	if KE <= KD {
		goto q3
	}
	jP = 1415
	jQ = fY
	jR = KE
w:
	ai6 = 0
	xh = jP
	xi = jQ
	xj = ai6
	xk = cT
	xl = X
	xm = ai6
	xn = bz
	xo = jR
	goto ao
q1:
	aGx = m.Env.PyObject_SetItem(m, X, KC, fY)
	a = m.M
	KD = aGx
	goto q2
q3:
	KF = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < KF {
		goto d0
	}
	KG = KF + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = KG
	if KG != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
d0:
	ss = 1423
	aGy = m.G1
	aGz = *(*int32)(unsafe.Add(a, uint32(aGy)+uint32(_consts[12])))
	fZ = Fn10859(m, aGz)
	a = m.M
	if fZ == 0 {
		l9 = ss
		goto x
	}
	aGA = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(aGA)+uint32(_consts[132])))
	aGB = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	KI = *(*int32)(unsafe.Add(a, uint32(aGB)+72))
	if KI == 0 {
		goto q4
	}
	aGC = m.T0[KI].(func(*base.Module, int32, int32) int32)(m, fZ, KH)
	a = m.M
	ir = aGC
q5:
	if ir != 0 {
		goto q6
	}
	cm = 0
	aje = ss
	ajf = fZ
	ajg = cm
	ajh = cm
	aji = cm
	ajj = cm
	ajk = cm
	ajl = cm
	ajm = cm
	ajn = cm
	ajo = cm
	ajp = cm
	ajq = cm
	goto q0
x:
	ai5 = 0
	ai7 = l9
	ai8 = ai5
	ai9 = ai5
	goto qY
q4:
	aGD = m.Env.PyObject_GetAttr(m, fZ, KH)
	a = m.M
	ir = aGD
	goto q5
q6:
	KJ = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < KJ {
		goto d1
	}
	KK = KJ + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = KK
	if KK != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
d1:
	nY = m.G1
	KL = 0
	aGE = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[282])))
	aGF = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[18])))
	aGG = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[1])))
	aGH = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[283])))
	k9 = Fn10856(m, nY+856608, KL, aGE, KL, aGF, aGG, aGH)
	a = m.M
	if k9 == 0 {
		la = 0
		e5 = ss
		e6 = la
		e7 = ir
		e8 = la
		e9 = la
		fa = la
		fb = la
		fc = la
		goto o
	}
	aGI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	is = Fn10857(m, ir, b+52, -2147483647)
	a = m.M
	KM = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < KM {
		goto d2
	}
	KN = KM + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = KN
	if KN != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, k9)
	a = m.M
d2:
	KO = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < KO {
		goto d3
	}
	KP = KO + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = KP
	if KP != 0 {
		goto d3
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
d3:
	if is == 0 {
		wY = ss
		wZ = 0
		goto dZ
	}
	aGJ = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aGK = m.G23
	aGL = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(aGL)+uint32(_consts[156])))
	if aGJ != aGK {
		goto q7
	}
	aGM = m.Env.PyDict_SetItem(m, X, KQ, is)
	a = m.M
	KR = aGM
q8:
	KS = 0
	if KS <= KR {
		goto q9
	}
	jP = 1423
	jQ = is
	jR = KS
	goto w
q7:
	aGN = m.Env.PyObject_SetItem(m, X, KQ, is)
	a = m.M
	KR = aGN
	goto q8
q9:
	KT = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < KT {
		goto d4
	}
	KU = KT + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = KU
	if KU != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
d4:
	uQ = 0
	nZ = m.G1
	aGO = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[284])))
	aGP = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[18])))
	aGQ = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[1])))
	aGR = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[285])))
	f0 = Fn10856(m, nZ+856624, uQ, aGO, uQ, aGP, aGQ, aGR)
	a = m.M
	if f0 == 0 {
		wY = 1427
		wZ = uQ
		goto dZ
	}
	aGS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f0)
	a = m.M
	aGT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aGU = m.G23
	aGV = m.G1
	KV = *(*int32)(unsafe.Add(a, uint32(aGV)+uint32(_consts[110])))
	if aGT != aGU {
		goto ra
	}
	aGW = m.Env.PyDict_SetItem(m, X, KV, f0)
	a = m.M
	KW = aGW
rb:
	KX = 0
	if KX <= KW {
		goto rc
	}
	jP = 1427
	jQ = f0
	jR = KX
	goto w
ra:
	aGX = m.Env.PyObject_SetItem(m, X, KV, f0)
	a = m.M
	KW = aGX
	goto rb
rc:
	KY = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < KY {
		goto d5
	}
	KZ = KY + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = KZ
	if KZ != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
d5:
	uR = 0
	n0 = m.G1
	aGY = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[286])))
	aGZ = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[18])))
	aG0 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[1])))
	aG1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[287])))
	f1 = Fn10856(m, n0+856640, uR, aGY, uR, aGZ, aG0, aG1)
	a = m.M
	if f1 != 0 {
		goto rd
	}
	ql = 1431
	qm = uR
H:
	ai4 = 0
	aja = ql
	ajb = ai4
	ajc = ai4
	ajd = qm
	goto qZ
rd:
	aG2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f1)
	a = m.M
	aG3 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aG4 = m.G23
	aG5 = m.G1
	K0 = *(*int32)(unsafe.Add(a, uint32(aG5)+uint32(_consts[95])))
	if aG3 != aG4 {
		goto re
	}
	aG6 = m.Env.PyDict_SetItem(m, X, K0, f1)
	a = m.M
	K1 = aG6
rf:
	K2 = 0
	if K2 <= K1 {
		goto rg
	}
	jP = 1431
	jQ = f1
	jR = K2
	goto w
re:
	aG7 = m.Env.PyObject_SetItem(m, X, K0, f1)
	a = m.M
	K1 = aG7
	goto rf
rg:
	K3 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < K3 {
		goto d6
	}
	K4 = K3 + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = K4
	if K4 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
d6:
	uS = 0
	n1 = m.G1
	aG8 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[288])))
	aG9 = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[18])))
	aHa = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[1])))
	aHb = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[289])))
	f2 = Fn10856(m, n1+856656, uS, aG8, uS, aG9, aHa, aHb)
	a = m.M
	if f2 == 0 {
		ql = 1443
		qm = uS
		goto H
	}
	aHc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f2)
	a = m.M
	aHd = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aHe = m.G23
	aHf = m.G1
	K5 = *(*int32)(unsafe.Add(a, uint32(aHf)+uint32(_consts[98])))
	if aHd != aHe {
		goto rh
	}
	aHg = m.Env.PyDict_SetItem(m, X, K5, f2)
	a = m.M
	K6 = aHg
ri:
	K7 = 0
	if K7 <= K6 {
		goto rj
	}
	jP = 1443
	jQ = f2
	jR = K7
	goto w
rh:
	aHh = m.Env.PyObject_SetItem(m, X, K5, f2)
	a = m.M
	K6 = aHh
	goto ri
rj:
	K8 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < K8 {
		goto d7
	}
	K9 = K8 + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = K9
	if K9 != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
d7:
	uT = 0
	n2 = m.G1
	aHi = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[290])))
	aHj = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[18])))
	aHk = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[1])))
	aHl = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[291])))
	f3 = Fn10856(m, n2+856672, uT, aHi, uT, aHj, aHk, aHl)
	a = m.M
	if f3 == 0 {
		ql = 1455
		qm = uT
		goto H
	}
	aHm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f3)
	a = m.M
	aHn = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aHo = m.G23
	aHp = m.G1
	La = *(*int32)(unsafe.Add(a, uint32(aHp)+uint32(_consts[113])))
	if aHn != aHo {
		goto rk
	}
	aHq = m.Env.PyDict_SetItem(m, X, La, f3)
	a = m.M
	Lb = aHq
rl:
	Lc = 0
	if Lc <= Lb {
		goto rm
	}
	jP = 1455
	jQ = f3
	jR = Lc
	goto w
rk:
	aHr = m.Env.PyObject_SetItem(m, X, La, f3)
	a = m.M
	Lb = aHr
	goto rl
rm:
	Ld = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < Ld {
		goto d8
	}
	Le = Ld + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = Le
	if Le != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
d8:
	aHs = m.G1
	aHt = *(*int32)(unsafe.Add(a, uint32(aHs)+uint32(_consts[47])))
	f4 = Fn10859(m, aHt)
	a = m.M
	if f4 == 0 {
		ql = 1458
		qm = 0
		goto H
	}
	aHu = m.G1
	Lf = *(*int32)(unsafe.Add(a, uint32(aHu)+uint32(_consts[86])))
	aHv = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	Lg = *(*int32)(unsafe.Add(a, uint32(aHv)+72))
	if Lg == 0 {
		goto rn
	}
	aHw = m.T0[Lg].(func(*base.Module, int32, int32) int32)(m, f4, Lf)
	a = m.M
	f5 = aHw
ro:
	if f5 != 0 {
		goto rp
	}
	jP = 1458
	jQ = f4
	jR = 0
	goto w
rn:
	aHx = m.Env.PyObject_GetAttr(m, f4, Lf)
	a = m.M
	f5 = aHx
	goto ro
rp:
	Lh = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < Lh {
		goto d9
	}
	Li = Lh + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = Li
	if Li != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
d9:
	aHy = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aHz = m.G23
	aHA = m.G1
	Lj = *(*int32)(unsafe.Add(a, uint32(aHA)+uint32(_consts[86])))
	if aHy != aHz {
		goto rq
	}
	aHB = m.Env.PyDict_SetItem(m, X, Lj, f5)
	a = m.M
	Lk = aHB
rr:
	Ll = 0
	if Ll <= Lk {
		goto rs
	}
	n3 = 0
	e5 = 1458
	e6 = n3
	e7 = f5
	e8 = n3
	e9 = Ll
	fa = n3
	fb = n3
	fc = n3
	goto o
rq:
	aHC = m.Env.PyObject_SetItem(m, X, Lj, f5)
	a = m.M
	Lk = aHC
	goto rr
rs:
	Lm = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < Lm {
		goto ea
	}
	Ln = Lm + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = Ln
	if Ln != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
ea:
	n4 = m.G1
	uU = 0
	aHD = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[292])))
	aHE = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[18])))
	aHF = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[1])))
	aHG = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[293])))
	lb = Fn10856(m, n4+856688, uU, aHD, uU, aHE, aHF, aHG)
	a = m.M
	if lb == uU {
		goto eb
	}
	aHH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aHI = m.G1
	aHJ = *(*int32)(unsafe.Add(a, uint32(aHI)+uint32(_consts[52])))
	it = Fn10857(m, aHJ, b+52, -2147483647)
	a = m.M
	Lo = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < Lo {
		goto ec
	}
	Lp = Lo + -1
	*(*int32)(unsafe.Add(a, uint32(lb))) = Lp
	if Lp != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
ec:
	if it == 0 {
		goto eb
	}
	aHK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aHL = m.G23
	aHM = m.G1
	Lq = *(*int32)(unsafe.Add(a, uint32(aHM)+uint32(_consts[294])))
	if aHK != aHL {
		goto rt
	}
	aHN = m.Env.PyDict_SetItem(m, X, Lq, it)
	a = m.M
	Lr = aHN
ru:
	if 0 <= Lr {
		goto rv
	}
	lc = 0
	e5 = 1460
	e6 = lc
	e7 = it
	e8 = lc
	e9 = lc
	fa = lc
	fb = lc
	fc = lc
	goto o
eb:
	l9 = 1460
	goto x
rt:
	aHO = m.Env.PyObject_SetItem(m, X, Lq, it)
	a = m.M
	Lr = aHO
	goto ru
rv:
	Ls = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < Ls {
		goto ed
	}
	Lt = Ls + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = Lt
	if Lt != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
ed:
	n5 = m.G1
	uV = 0
	aHP = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[295])))
	aHQ = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[18])))
	aHR = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[1])))
	aHS = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[296])))
	ld = Fn10856(m, n5+856704, uV, aHP, uV, aHQ, aHR, aHS)
	a = m.M
	if ld == uV {
		goto ee
	}
	aHT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ld
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aHU = m.G1
	aHV = *(*int32)(unsafe.Add(a, uint32(aHU)+uint32(_consts[52])))
	iu = Fn10857(m, aHV, b+52, -2147483647)
	a = m.M
	Lu = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < Lu {
		goto ef
	}
	Lv = Lu + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = Lv
	if Lv != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
ef:
	if iu == 0 {
		goto ee
	}
	aHW = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aHX = m.G23
	aHY = m.G1
	Lw = *(*int32)(unsafe.Add(a, uint32(aHY)+uint32(_consts[159])))
	if aHW != aHX {
		goto rw
	}
	aHZ = m.Env.PyDict_SetItem(m, X, Lw, iu)
	a = m.M
	Lx = aHZ
rx:
	if 0 <= Lx {
		goto ry
	}
	le = 0
	e5 = 1464
	e6 = le
	e7 = iu
	e8 = le
	e9 = le
	fa = le
	fb = le
	fc = le
	goto o
ee:
	l9 = 1464
	goto x
rw:
	aH0 = m.Env.PyObject_SetItem(m, X, Lw, iu)
	a = m.M
	Lx = aH0
	goto rx
ry:
	Ly = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < Ly {
		goto eg
	}
	Lz = Ly + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = Lz
	if Lz != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
eg:
	n6 = m.G1
	uW = 0
	aH1 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[297])))
	aH2 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[18])))
	aH3 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[1])))
	aH4 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[298])))
	lf = Fn10856(m, n6+856720, uW, aH1, uW, aH2, aH3, aH4)
	a = m.M
	if lf == uW {
		goto eh
	}
	aH5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aH6 = m.G1
	aH7 = *(*int32)(unsafe.Add(a, uint32(aH6)+uint32(_consts[52])))
	iv = Fn10857(m, aH7, b+52, -2147483647)
	a = m.M
	LA = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < LA {
		goto ei
	}
	LB = LA + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = LB
	if LB != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
ei:
	if iv == 0 {
		goto eh
	}
	aH8 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aH9 = m.G23
	aIa = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(aIa)+uint32(_consts[162])))
	if aH8 != aH9 {
		goto rz
	}
	aIb = m.Env.PyDict_SetItem(m, X, LC, iv)
	a = m.M
	LD = aIb
rA:
	if 0 <= LD {
		goto rB
	}
	lg = 0
	e5 = 1469
	e6 = lg
	e7 = iv
	e8 = lg
	e9 = lg
	fa = lg
	fb = lg
	fc = lg
	goto o
eh:
	l9 = 1469
	goto x
rz:
	aIc = m.Env.PyObject_SetItem(m, X, LC, iv)
	a = m.M
	LD = aIc
	goto rA
rB:
	LE = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < LE {
		goto ej
	}
	LF = LE + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = LF
	if LF != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
ej:
	n7 = m.G1
	uX = 0
	aId = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[299])))
	aIe = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[18])))
	aIf = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[1])))
	aIg = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[300])))
	lh = Fn10856(m, n7+856736, uX, aId, uX, aIe, aIf, aIg)
	a = m.M
	if lh == uX {
		goto ek
	}
	aIh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aIi = m.G1
	aIj = *(*int32)(unsafe.Add(a, uint32(aIi)+uint32(_consts[52])))
	iw = Fn10857(m, aIj, b+52, -2147483647)
	a = m.M
	LG = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < LG {
		goto el
	}
	LH = LG + -1
	*(*int32)(unsafe.Add(a, uint32(lh))) = LH
	if LH != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
el:
	if iw == 0 {
		goto ek
	}
	aIk = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aIl = m.G23
	aIm = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(aIm)+uint32(_consts[165])))
	if aIk != aIl {
		goto rC
	}
	aIn = m.Env.PyDict_SetItem(m, X, LI, iw)
	a = m.M
	LJ = aIn
rD:
	if 0 <= LJ {
		goto rE
	}
	li = 0
	e5 = 1474
	e6 = li
	e7 = iw
	e8 = li
	e9 = li
	fa = li
	fb = li
	fc = li
	goto o
ek:
	l9 = 1474
	goto x
rC:
	aIo = m.Env.PyObject_SetItem(m, X, LI, iw)
	a = m.M
	LJ = aIo
	goto rD
rE:
	LK = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < LK {
		goto em
	}
	LL = LK + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = LL
	if LL != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
em:
	n8 = m.G1
	uY = 0
	aIp = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[301])))
	aIq = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[18])))
	aIr = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[1])))
	aIs = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[302])))
	lj = Fn10856(m, n8+856752, uY, aIp, uY, aIq, aIr, aIs)
	a = m.M
	if lj == uY {
		goto en
	}
	aIt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aIu = m.G1
	aIv = *(*int32)(unsafe.Add(a, uint32(aIu)+uint32(_consts[52])))
	ix = Fn10857(m, aIv, b+52, -2147483647)
	a = m.M
	LM = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < LM {
		goto eo
	}
	LN = LM + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = LN
	if LN != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
eo:
	if ix == 0 {
		goto en
	}
	aIw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aIx = m.G23
	aIy = m.G1
	LO = *(*int32)(unsafe.Add(a, uint32(aIy)+uint32(_consts[218])))
	if aIw != aIx {
		goto rF
	}
	aIz = m.Env.PyDict_SetItem(m, X, LO, ix)
	a = m.M
	LP = aIz
rG:
	if 0 <= LP {
		goto rH
	}
	lk = 0
	e5 = 1479
	e6 = lk
	e7 = ix
	e8 = lk
	e9 = lk
	fa = lk
	fb = lk
	fc = lk
	goto o
en:
	l9 = 1479
	goto x
rF:
	aIA = m.Env.PyObject_SetItem(m, X, LO, ix)
	a = m.M
	LP = aIA
	goto rG
rH:
	LQ = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < LQ {
		goto ep
	}
	LR = LQ + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = LR
	if LR != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
ep:
	LS = 1413
	aIB = m.G1
	aIC = *(*int32)(unsafe.Add(a, uint32(aIB)+uint32(_consts[279])))
	iy = Fn10855(m, cT, aIC, bz, X)
	a = m.M
	if iy == 0 {
		ql = LS
		qm = 0
		goto H
	}
	aID = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iy)
	a = m.M
	LT = m.G1
	aIE = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[1])))
	aIF = *(*int32)(unsafe.Add(a, uint32(LT)+uint32(_consts[279])))
	aIG = m.Env.PyDict_SetItem(m, aIE, aIF, iy)
	a = m.M
	if !(0 <= aIG) {
		ll = 0
		e5 = LS
		e6 = ll
		e7 = iy
		e8 = ll
		e9 = ll
		fa = ll
		fb = ll
		fc = ll
		goto o
	}
	LU = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < LU {
		goto eq
	}
	LV = LU + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = LV
	if LV != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
eq:
	LW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < LW {
		goto er
	}
	LX = LW + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = LX
	if LX != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
er:
	LY = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < LY {
		goto es
	}
	LZ = LY + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = LZ
	if LZ != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
es:
	L0 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < L0 {
		goto et
	}
	L3 = L0 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = L3
	if L3 != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
et:
	aIH = m.G1
	aII = *(*int32)(unsafe.Add(a, uint32(aIH)+uint32(_consts[225])))
	iz = Fn10859(m, aII)
	a = m.M
	if iz == 0 {
		A = 1
		B = 1484
		goto b
	}
	aIJ = m.G1
	aIK = *(*int32)(unsafe.Add(a, uint32(aIJ)+uint32(_consts[123])))
	lm = Fn10859(m, aIK)
	a = m.M
	if lm != 0 {
		goto rI
	}
	qi = 1484
	qj = iz
I:
	wV = 0
	xc = qi
	xd = wV
	xe = wV
	xf = qj
	xg = wV
	goto aa
eu:
	qk = 0
	ai = aiW
	aj = qk
	ak = bC
	al = qk
	am = a0
	an = qk
	ao = aiX
	ap = qk
	aq = qk
	ar = aiY
	as = aJ
	at = aiZ
	au = ai0
	av = ai1
	aw = ai2
	ax = ai3
	goto f
ev:
	wX = 0
	aiW = aiR
	aiX = aiS
	aiY = wX
	aiZ = aiT
	ai0 = aiU
	ai1 = aiV
	ai2 = wX
	ai3 = wX
	goto eu
ew:
	aiR = aiN
	aiS = aiO
	aiT = aiP
	aiU = aiQ
	aiV = 0
	goto ev
ex:
	aiM = 0
	aiN = aiK
	aiO = aiM
	aiP = aiM
	aiQ = aiL
	goto ew
ey:
	wW = 0
	aiN = aiJ
	aiO = wW
	aiP = wW
	aiQ = wW
	goto ew
ab:
	aiK = 1552
	aiL = 0
	goto ex
ez:
	bK = 0
	e = 1567
	f = bK
	g = bK
	h = y
	i = bK
	j = bK
	k = bK
	l = bK
	n = bK
	o = bK
	p = bK
	q = bK
	r = bK
	s = bK
	t = bK
	goto a
rI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lm
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iz
	L5 = 1484
	aZ = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aZ == 0 {
		bA = 0
		ai = L5
		aj = bA
		ak = lm
		al = bA
		am = iz
		an = bA
		ao = bA
		ap = bA
		aq = bA
		ar = bA
		as = bA
		at = bA
		au = bA
		av = bA
		aw = bA
		ax = bA
		goto f
	}
	L7 = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < L7 {
		goto eA
	}
	Ma = L7 + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = Ma
	if Ma != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
eA:
	Mb = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < Mb {
		goto eB
	}
	Mc = Mb + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = Mc
	if Mc != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
eB:
	Md = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Md {
		goto rJ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Md + 1
rJ:
	a0 = Fn10852(m, aZ)
	a = m.M
	if a0 == 0 {
		bB = 0
		ai = L5
		aj = bB
		ak = aZ
		al = aZ
		am = bB
		an = bB
		ao = bB
		ap = bB
		aq = bB
		ar = bB
		as = bB
		at = bB
		au = bB
		av = bB
		aw = bB
		ax = bB
		goto f
	}
	Me = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Me {
		goto eC
	}
	Mf = Me + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Mf
	if Mf != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
eC:
	bC = Fn10853(m, a0)
	a = m.M
	if bC == 0 {
		Mg = 0
		xc = 1484
		xd = Mg
		xe = aZ
		xf = a0
		xg = Mg
		goto aa
	}
	uZ = 1484
	u0 = m.G1
	Mh = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[303])))
	aIL = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[18])))
	aIM = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[304])))
	aJ = Fn10854(m, bC, a0, Mh, Mh, aIL, aIM)
	a = m.M
	if aJ != 0 {
		goto rK
	}
	iA = 0
	Mi = iA
	Mj = iA
	Mk = iA
	Ml = iA
	Mm = iA
	Mn = iA
	Mo = iA
rL:
	n9 = 0
	ai = uZ
	aj = n9
	ak = bC
	al = aZ
	am = a0
	an = n9
	ao = Mi
	ap = n9
	aq = n9
	ar = n9
	as = Mj
	at = Mk
	au = Ml
	av = Mm
	aw = Mn
	ax = Mo
	goto f
eD:
	Mp = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Mp {
		goto eE
	}
	Mq = Mp + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Mq
	if Mq != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
eE:
	aIP = m.G1
	aIQ = *(*int32)(unsafe.Add(a, uint32(aIP)+uint32(_consts[252])))
	iB = Fn10859(m, aIQ)
	a = m.M
	if iB != 0 {
		goto rM
	}
	aiK = 1497
	aiL = 0
	goto ex
rK:
	if a0 == aZ {
		goto eD
	}
	aIN = m.G1
	aIO = m.Env.PyDict_SetItemString(m, aJ, aIN+79663, aZ)
	a = m.M
	if 0 <= aIO {
		goto eD
	}
	ln = 0
	Mi = ln
	Mj = aJ
	Mk = ln
	Ml = ln
	Mm = ln
	Mn = ln
	Mo = ln
	goto rL
rM:
	aIR = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aIS = m.G23
	aIT = m.G1
	Mr = *(*int32)(unsafe.Add(a, uint32(aIT)+uint32(_consts[171])))
	if aIR != aIS {
		goto rN
	}
	aIU = m.Env.PyDict_SetItem(m, aJ, Mr, iB)
	a = m.M
	Ms = aIU
rO:
	if 0 <= Ms {
		goto rP
	}
	cn = 0
	ai = 1497
	aj = cn
	ak = bC
	al = iB
	am = a0
	an = cn
	ao = cn
	ap = cn
	aq = cn
	ar = cn
	as = aJ
	at = cn
	au = cn
	av = cn
	aw = cn
	ax = cn
	goto f
rN:
	aIV = m.Env.PyObject_SetItem(m, aJ, Mr, iB)
	a = m.M
	Ms = aIV
	goto rO
rP:
	Mt = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < Mt {
		goto eF
	}
	Mu = Mt + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = Mu
	if Mu != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
eF:
	oa = m.G1
	Mv = 0
	aIW = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[305])))
	aIX = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[18])))
	aIY = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[1])))
	aIZ = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[306])))
	d0 = Fn10856(m, oa+856768, Mv, aIW, Mv, aIX, aIY, aIZ)
	a = m.M
	if d0 == 0 {
		aiJ = 1499
		goto ey
	}
	aI0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d0)
	a = m.M
	aI1 = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(aI1)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(d0)+64)) = u1
	Mw = *(*int32)(unsafe.Add(a, uint32(u1)))
	if 1073741823 < Mw {
		goto rQ
	}
	*(*int32)(unsafe.Add(a, uint32(u1))) = Mw + 1
rQ:
	aI2 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aI3 = m.G23
	aI4 = m.G1
	Mx = *(*int32)(unsafe.Add(a, uint32(aI4)+uint32(_consts[257])))
	if aI2 != aI3 {
		goto rR
	}
	aI5 = m.Env.PyDict_SetItem(m, aJ, Mx, d0)
	a = m.M
	My = aI5
rS:
	if 0 <= My {
		goto rT
	}
	co = 0
	ai = 1499
	aj = co
	ak = bC
	al = d0
	am = a0
	an = co
	ao = co
	ap = co
	aq = co
	ar = co
	as = aJ
	at = co
	au = co
	av = co
	aw = co
	ax = co
	goto f
rR:
	aI6 = m.Env.PyObject_SetItem(m, aJ, Mx, d0)
	a = m.M
	My = aI6
	goto rS
rT:
	Mz = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < Mz {
		goto eG
	}
	MA = Mz + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = MA
	if MA != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
eG:
	aI7 = m.G1
	aI8 = *(*int32)(unsafe.Add(a, uint32(aI7)+uint32(_consts[12])))
	f6 = Fn10859(m, aI8)
	a = m.M
	if f6 == 0 {
		goto ab
	}
	aI9 = m.G1
	MB = *(*int32)(unsafe.Add(a, uint32(aI9)+uint32(_consts[263])))
	aJa = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	MC = *(*int32)(unsafe.Add(a, uint32(aJa)+72))
	if MC == 0 {
		goto rU
	}
	aJb = m.T0[MC].(func(*base.Module, int32, int32) int32)(m, f6, MB)
	a = m.M
	lo = aJb
rV:
	if lo != 0 {
		goto rW
	}
	lp = 0
	alA = 1552
	alB = lp
	alC = bC
	alD = lp
	alE = f6
	alF = a0
	alG = lp
	alH = lp
	alI = lp
	alJ = lp
	alK = aJ
	goto ls
rU:
	aJc = m.Env.PyObject_GetAttr(m, f6, MB)
	a = m.M
	lo = aJc
	goto rV
rW:
	MD = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < MD {
		goto eH
	}
	ME = MD + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = ME
	if ME != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
eH:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	lq = Fn10857(m, lo, b+52, -2147483648)
	a = m.M
	MF = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < MF {
		goto eI
	}
	MG = MF + -1
	*(*int32)(unsafe.Add(a, uint32(lo))) = MG
	if MG != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, lo)
	a = m.M
eI:
	if lq == 0 {
		goto ab
	}
	ob = m.G1
	MH = 0
	aJd = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[307])))
	aJe = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[18])))
	aJf = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[1])))
	aJg = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[308])))
	lr = Fn10856(m, ob+856784, MH, aJd, MH, aJe, aJf, aJg)
	a = m.M
	if lr == 0 {
		ls = 0
		aiW = 1551
		aiX = ls
		aiY = lq
		aiZ = ls
		ai0 = ls
		ai1 = ls
		ai2 = ls
		ai3 = ls
		goto eu
	}
	aJh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lr
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	oc = Fn10857(m, lq, b+52, -2147483647)
	a = m.M
	MI = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < MI {
		goto eJ
	}
	MJ = MI + -1
	*(*int32)(unsafe.Add(a, uint32(lr))) = MJ
	if MJ != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, lr)
	a = m.M
eJ:
	MK = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < MK {
		goto eK
	}
	ML = MK + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = ML
	if ML != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
eK:
	if oc == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aJi = m.G1
	aJj = *(*int32)(unsafe.Add(a, uint32(aJi)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oc
	iC = Fn10857(m, aJj, b+52, -2147483647)
	a = m.M
	MM = *(*int32)(unsafe.Add(a, uint32(oc)))
	if 1073741823 < MM {
		goto eL
	}
	MN = MM + -1
	*(*int32)(unsafe.Add(a, uint32(oc))) = MN
	if MN != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, oc)
	a = m.M
eL:
	if iC == 0 {
		aiJ = 1551
		goto ey
	}
	aJk = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aJl = m.G23
	aJm = m.G1
	MO = *(*int32)(unsafe.Add(a, uint32(aJm)+uint32(_consts[215])))
	if aJk != aJl {
		goto rX
	}
	aJn = m.Env.PyDict_SetItem(m, aJ, MO, iC)
	a = m.M
	MP = aJn
rY:
	if 0 <= MP {
		goto rZ
	}
	cp = 0
	ai = 1551
	aj = cp
	ak = bC
	al = iC
	am = a0
	an = cp
	ao = cp
	ap = cp
	aq = cp
	ar = cp
	as = aJ
	at = cp
	au = cp
	av = cp
	aw = cp
	ax = cp
	goto f
rX:
	aJo = m.Env.PyObject_SetItem(m, aJ, MO, iC)
	a = m.M
	MP = aJo
	goto rY
rZ:
	MQ = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < MQ {
		goto eM
	}
	MR = MQ + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = MR
	if MR != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
eM:
	aJp = m.G1
	aJq = *(*int32)(unsafe.Add(a, uint32(aJp)+uint32(_consts[303])))
	iD = Fn10855(m, bC, aJq, a0, aJ)
	a = m.M
	if iD == 0 {
		st = 0
		aiR = uZ
		aiS = st
		aiT = st
		aiU = st
		aiV = st
		goto ev
	}
	aJr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iD)
	a = m.M
	MS = m.G1
	aJs = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[1])))
	aJt = *(*int32)(unsafe.Add(a, uint32(MS)+uint32(_consts[303])))
	aJu = m.Env.PyDict_SetItem(m, aJs, aJt, iD)
	a = m.M
	if !(0 <= aJu) {
		cq = 0
		ai = uZ
		aj = cq
		ak = bC
		al = iD
		am = a0
		an = cq
		ao = cq
		ap = cq
		aq = cq
		ar = cq
		as = aJ
		at = cq
		au = cq
		av = cq
		aw = cq
		ax = cq
		goto f
	}
	MT = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < MT {
		goto eN
	}
	MU = MT + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = MU
	if MU != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
eN:
	MV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < MV {
		goto eO
	}
	MW = MV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = MW
	if MW != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
eO:
	MX = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < MX {
		goto eP
	}
	MY = MX + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = MY
	if MY != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
eP:
	MZ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < MZ {
		goto eQ
	}
	M0 = MZ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = M0
	if M0 != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
eQ:
	M1 = 0
	u2 = m.G1
	aJv = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[4])))
	M2 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[309])))
	aJw = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[18])))
	y = Fn10854(m, M1, aJv, M2, M2, aJw, M1)
	a = m.M
	if y == 0 {
		A = 1
		B = 1566
		goto b
	}
	aJx = m.G1
	aJy = *(*int32)(unsafe.Add(a, uint32(aJx)+uint32(_consts[303])))
	od = Fn10859(m, aJy)
	a = m.M
	if od == 0 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aJz = m.G1
	aJA = *(*int32)(unsafe.Add(a, uint32(aJz)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJA
	iE = Fn10857(m, od, b+52, -2147483647)
	a = m.M
	M3 = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < M3 {
		goto eR
	}
	M4 = M3 + -1
	*(*int32)(unsafe.Add(a, uint32(od))) = M4
	if M4 != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, od)
	a = m.M
eR:
	if iE == 0 {
		goto ez
	}
	aJB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJC = m.G23
	aJD = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(aJD)+uint32(_consts[311])))
	if aJB != aJC {
		goto r0
	}
	aJE = m.Env.PyDict_SetItem(m, y, M5, iE)
	a = m.M
	M6 = aJE
r1:
	M7 = 0
	if M7 <= M6 {
		goto r2
	}
	bR = 0
	ai = 1567
	aj = bR
	ak = iE
	al = bR
	am = y
	an = bR
	ao = bR
	ap = bR
	aq = bR
	ar = bR
	as = bR
	at = bR
	au = bR
	av = M7
	aw = bR
	ax = bR
	goto f
r0:
	aJF = m.Env.PyObject_SetItem(m, y, M5, iE)
	a = m.M
	M6 = aJF
	goto r1
r2:
	M8 = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < M8 {
		goto eS
	}
	M9 = M8 + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = M9
	if M9 != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
eS:
	Na = 1569
	aJG = m.G1
	aJH = *(*int32)(unsafe.Add(a, uint32(aJG)+uint32(_consts[303])))
	oe = Fn10859(m, aJH)
	a = m.M
	if oe == 0 {
		qi = Na
		qj = y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aJI = m.G1
	aJJ = *(*int32)(unsafe.Add(a, uint32(aJI)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJJ
	iF = Fn10857(m, oe, b+52, -2147483647)
	a = m.M
	Nb = *(*int32)(unsafe.Add(a, uint32(oe)))
	if 1073741823 < Nb {
		goto eT
	}
	Nc = Nb + -1
	*(*int32)(unsafe.Add(a, uint32(oe))) = Nc
	if Nc != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, oe)
	a = m.M
eT:
	if iF == 0 {
		jO = Na
		goto s
	}
	aJK = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJL = m.G23
	aJM = m.G1
	Nd = *(*int32)(unsafe.Add(a, uint32(aJM)+uint32(_consts[313])))
	if aJK != aJL {
		goto r3
	}
	aJN = m.Env.PyDict_SetItem(m, y, Nd, iF)
	a = m.M
	Ne = aJN
r4:
	Nf = 0
	if Nf <= Ne {
		goto r5
	}
	bS = 0
	ai = 1569
	aj = bS
	ak = iF
	al = bS
	am = y
	an = bS
	ao = bS
	ap = bS
	aq = bS
	ar = bS
	as = bS
	at = bS
	au = bS
	av = Nf
	aw = bS
	ax = bS
	goto f
s:
	a5 = jO
	a6 = 0
	a7 = y
	goto i
r3:
	aJO = m.Env.PyObject_SetItem(m, y, Nd, iF)
	a = m.M
	Ne = aJO
	goto r4
r5:
	Ng = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < Ng {
		goto eU
	}
	Nh = Ng + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = Nh
	if Nh != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
eU:
	Ni = 1571
	aJP = m.G1
	aJQ = *(*int32)(unsafe.Add(a, uint32(aJP)+uint32(_consts[303])))
	of = Fn10859(m, aJQ)
	a = m.M
	if of == 0 {
		qi = Ni
		qj = y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aJR = m.G1
	aJS = *(*int32)(unsafe.Add(a, uint32(aJR)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJS
	iG = Fn10857(m, of, b+52, -2147483647)
	a = m.M
	Nj = *(*int32)(unsafe.Add(a, uint32(of)))
	if 1073741823 < Nj {
		goto eV
	}
	Nk = Nj + -1
	*(*int32)(unsafe.Add(a, uint32(of))) = Nk
	if Nk != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, of)
	a = m.M
eV:
	if iG == 0 {
		jO = Ni
		goto s
	}
	aJT = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJU = m.G23
	aJV = m.G1
	Nl = *(*int32)(unsafe.Add(a, uint32(aJV)+uint32(_consts[315])))
	if aJT != aJU {
		goto r6
	}
	aJW = m.Env.PyDict_SetItem(m, y, Nl, iG)
	a = m.M
	Nm = aJW
r7:
	Nn = 0
	if Nn <= Nm {
		goto r8
	}
	bT = 0
	ai = 1571
	aj = bT
	ak = iG
	al = bT
	am = y
	an = bT
	ao = bT
	ap = bT
	aq = bT
	ar = bT
	as = bT
	at = bT
	au = bT
	av = Nn
	aw = bT
	ax = bT
	goto f
r6:
	aJX = m.Env.PyObject_SetItem(m, y, Nl, iG)
	a = m.M
	Nm = aJX
	goto r7
r8:
	No = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < No {
		goto eW
	}
	Np = No + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = Np
	if Np != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
eW:
	Nq = 1573
	aJY = m.G1
	aJZ = *(*int32)(unsafe.Add(a, uint32(aJY)+uint32(_consts[303])))
	og = Fn10859(m, aJZ)
	a = m.M
	if og == 0 {
		qi = Nq
		qj = y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aJ0 = m.G1
	aJ1 = *(*int32)(unsafe.Add(a, uint32(aJ0)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ1
	iH = Fn10857(m, og, b+52, -2147483647)
	a = m.M
	Nr = *(*int32)(unsafe.Add(a, uint32(og)))
	if 1073741823 < Nr {
		goto eX
	}
	Ns = Nr + -1
	*(*int32)(unsafe.Add(a, uint32(og))) = Ns
	if Ns != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, og)
	a = m.M
eX:
	if iH == 0 {
		jO = Nq
		goto s
	}
	aJ2 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJ3 = m.G23
	aJ4 = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(aJ4)+uint32(_consts[317])))
	if aJ2 != aJ3 {
		goto r9
	}
	aJ5 = m.Env.PyDict_SetItem(m, y, Nt, iH)
	a = m.M
	Nu = aJ5
sa:
	Nv = 0
	if Nv <= Nu {
		goto sb
	}
	bU = 0
	ai = 1573
	aj = bU
	ak = iH
	al = bU
	am = y
	an = bU
	ao = bU
	ap = bU
	aq = bU
	ar = bU
	as = bU
	at = bU
	au = bU
	av = Nv
	aw = bU
	ax = bU
	goto f
r9:
	aJ6 = m.Env.PyObject_SetItem(m, y, Nt, iH)
	a = m.M
	Nu = aJ6
	goto sa
sb:
	Nw = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < Nw {
		goto eY
	}
	Nx = Nw + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = Nx
	if Nx != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
eY:
	Ny = 1578
	aJ7 = m.G1
	aJ8 = *(*int32)(unsafe.Add(a, uint32(aJ7)+uint32(_consts[303])))
	oh = Fn10859(m, aJ8)
	a = m.M
	if oh == 0 {
		qi = Ny
		qj = y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aJ9 = m.G1
	aKa = *(*int32)(unsafe.Add(a, uint32(aJ9)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKa
	aL = Fn10857(m, oh, b+52, -2147483647)
	a = m.M
	Nz = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < Nz {
		goto eZ
	}
	NA = Nz + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = NA
	if NA != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
eZ:
	if aL == 0 {
		jO = Ny
		goto s
	}
	aKb = m.G1
	aKc = *(*int32)(unsafe.Add(a, uint32(aKb)+uint32(_consts[303])))
	oi = Fn10859(m, aKc)
	a = m.M
	if oi != 0 {
		goto sc
	}
	su = 0
	aiF = su
	aiG = su
	aiH = su
	aiI = su
sd:
	e4 = 0
	ai = 1579
	aj = e4
	ak = aL
	al = e4
	am = y
	an = e4
	ao = aiF
	ap = e4
	aq = e4
	ar = e4
	as = e4
	at = aiG
	au = aiH
	av = aiI
	aw = e4
	ax = e4
	goto f
sc:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKd = m.G1
	aKe = *(*int32)(unsafe.Add(a, uint32(aKd)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKe
	aQ = Fn10857(m, oi, b+52, -2147483647)
	a = m.M
	NB = *(*int32)(unsafe.Add(a, uint32(oi)))
	if 1073741823 < NB {
		goto e0
	}
	NC = NB + -1
	*(*int32)(unsafe.Add(a, uint32(oi))) = NC
	if NC != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, oi)
	a = m.M
e0:
	if aQ == 0 {
		sv = 0
		aiF = sv
		aiG = sv
		aiH = sv
		aiI = sv
		goto sd
	}
	aKf = m.G1
	aKg = *(*int32)(unsafe.Add(a, uint32(aKf)+uint32(_consts[303])))
	oj = Fn10859(m, aKg)
	a = m.M
	if oj == 0 {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKh = m.G1
	aKi = *(*int32)(unsafe.Add(a, uint32(aKh)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKi
	aR = Fn10857(m, oj, b+52, -2147483647)
	a = m.M
	ND = *(*int32)(unsafe.Add(a, uint32(oj)))
	if 1073741823 < ND {
		goto e2
	}
	NE = ND + -1
	*(*int32)(unsafe.Add(a, uint32(oj))) = NE
	if NE != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, oj)
	a = m.M
e2:
	if aR == 0 {
		goto e1
	}
	NF = 1581
	aKj = m.G1
	aKk = *(*int32)(unsafe.Add(a, uint32(aKj)+uint32(_consts[303])))
	ok = Fn10859(m, aKk)
	a = m.M
	if ok != 0 {
		goto se
	}
	u3 = 0
	xh = NF
	xi = aR
	xj = u3
	xk = aL
	xl = aQ
	xm = u3
	xn = y
	xo = u3
	goto ao
e1:
	b4 = 0
	ai = 1580
	aj = b4
	ak = aL
	al = aQ
	am = y
	an = b4
	ao = b4
	ap = b4
	aq = b4
	ar = b4
	as = b4
	at = b4
	au = b4
	av = b4
	aw = b4
	ax = b4
	goto f
se:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKl = m.G1
	aKm = *(*int32)(unsafe.Add(a, uint32(aKl)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKm
	a1 = Fn10857(m, ok, b+52, -2147483647)
	a = m.M
	NG = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < NG {
		goto e3
	}
	NH = NG + -1
	*(*int32)(unsafe.Add(a, uint32(ok))) = NH
	if NH != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, ok)
	a = m.M
e3:
	if a1 == 0 {
		aD = NF
		aE = aR
		aF = aL
		aG = aQ
		aH = 0
		aI = y
		goto g
	}
	aKn = m.G1
	aKo = *(*int32)(unsafe.Add(a, uint32(aKn)+uint32(_consts[303])))
	ol = Fn10859(m, aKo)
	a = m.M
	if ol == 0 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKp = m.G1
	aKq = *(*int32)(unsafe.Add(a, uint32(aKp)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKq
	bd = Fn10857(m, ol, b+52, -2147483647)
	a = m.M
	NI = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1073741823 < NI {
		goto e5
	}
	NJ = NI + -1
	*(*int32)(unsafe.Add(a, uint32(ol))) = NJ
	if NJ != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, ol)
	a = m.M
e5:
	if bd == 0 {
		goto e4
	}
	aKr = m.G1
	aKs = *(*int32)(unsafe.Add(a, uint32(aKr)+uint32(_consts[303])))
	om = Fn10859(m, aKs)
	a = m.M
	if om == 0 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKt = m.G1
	aKu = *(*int32)(unsafe.Add(a, uint32(aKt)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKu
	bl = Fn10857(m, om, b+52, -2147483647)
	a = m.M
	NK = *(*int32)(unsafe.Add(a, uint32(om)))
	if 1073741823 < NK {
		goto e7
	}
	NL = NK + -1
	*(*int32)(unsafe.Add(a, uint32(om))) = NL
	if NL != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, om)
	a = m.M
e7:
	if bl == 0 {
		goto e6
	}
	aKv = m.G1
	aKw = *(*int32)(unsafe.Add(a, uint32(aKv)+uint32(_consts[303])))
	on = Fn10859(m, aKw)
	a = m.M
	if on == 0 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKx = m.G1
	aKy = *(*int32)(unsafe.Add(a, uint32(aKx)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKy
	bD = Fn10857(m, on, b+52, -2147483647)
	a = m.M
	NM = *(*int32)(unsafe.Add(a, uint32(on)))
	if 1073741823 < NM {
		goto e9
	}
	NN = NM + -1
	*(*int32)(unsafe.Add(a, uint32(on))) = NN
	if NN != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, on)
	a = m.M
e9:
	if bD == 0 {
		goto e8
	}
	aKz = m.G1
	aKA = *(*int32)(unsafe.Add(a, uint32(aKz)+uint32(_consts[303])))
	oo = Fn10859(m, aKA)
	a = m.M
	if oo == 0 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKB = m.G1
	aKC = *(*int32)(unsafe.Add(a, uint32(aKB)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKC
	bV = Fn10857(m, oo, b+52, -2147483647)
	a = m.M
	NO = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < NO {
		goto fb
	}
	NP = NO + -1
	*(*int32)(unsafe.Add(a, uint32(oo))) = NP
	if NP != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, oo)
	a = m.M
fb:
	if bV == 0 {
		goto fa
	}
	aKD = m.G1
	aKE = *(*int32)(unsafe.Add(a, uint32(aKD)+uint32(_consts[303])))
	op = Fn10859(m, aKE)
	a = m.M
	if op == 0 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKF = m.G1
	aKG = *(*int32)(unsafe.Add(a, uint32(aKF)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKG
	cr = Fn10857(m, op, b+52, -2147483647)
	a = m.M
	NQ = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < NQ {
		goto fd
	}
	NR = NQ + -1
	*(*int32)(unsafe.Add(a, uint32(op))) = NR
	if NR != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, op)
	a = m.M
fd:
	if cr == 0 {
		goto fc
	}
	aKH = m.G1
	aKI = *(*int32)(unsafe.Add(a, uint32(aKH)+uint32(_consts[303])))
	oq = Fn10859(m, aKI)
	a = m.M
	if oq == 0 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKJ = m.G1
	aKK = *(*int32)(unsafe.Add(a, uint32(aKJ)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKK
	cU = Fn10857(m, oq, b+52, -2147483647)
	a = m.M
	NS = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < NS {
		goto ff
	}
	NT = NS + -1
	*(*int32)(unsafe.Add(a, uint32(oq))) = NT
	if NT != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, oq)
	a = m.M
ff:
	if cU == 0 {
		goto fe
	}
	aKL = m.G1
	aKM = *(*int32)(unsafe.Add(a, uint32(aKL)+uint32(_consts[303])))
	or = Fn10859(m, aKM)
	a = m.M
	if or == 0 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKN = m.G1
	aKO = *(*int32)(unsafe.Add(a, uint32(aKN)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKO
	d1 = Fn10857(m, or, b+52, -2147483647)
	a = m.M
	NU = *(*int32)(unsafe.Add(a, uint32(or)))
	if 1073741823 < NU {
		goto fh
	}
	NV = NU + -1
	*(*int32)(unsafe.Add(a, uint32(or))) = NV
	if NV != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, or)
	a = m.M
fh:
	if d1 == 0 {
		goto fg
	}
	aKP = m.G1
	aKQ = *(*int32)(unsafe.Add(a, uint32(aKP)+uint32(_consts[303])))
	os = Fn10859(m, aKQ)
	a = m.M
	if os == 0 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKR = m.G1
	aKS = *(*int32)(unsafe.Add(a, uint32(aKR)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKS
	f7 = Fn10857(m, os, b+52, -2147483647)
	a = m.M
	NW = *(*int32)(unsafe.Add(a, uint32(os)))
	if 1073741823 < NW {
		goto fj
	}
	NX = NW + -1
	*(*int32)(unsafe.Add(a, uint32(os))) = NX
	if NX != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, os)
	a = m.M
fj:
	if f7 == 0 {
		goto fi
	}
	aKT = m.G1
	aKU = *(*int32)(unsafe.Add(a, uint32(aKT)+uint32(_consts[303])))
	ot = Fn10859(m, aKU)
	a = m.M
	if ot == 0 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKV = m.G1
	aKW = *(*int32)(unsafe.Add(a, uint32(aKV)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKW
	iI = Fn10857(m, ot, b+52, -2147483647)
	a = m.M
	NY = *(*int32)(unsafe.Add(a, uint32(ot)))
	if 1073741823 < NY {
		goto fl
	}
	NZ = NY + -1
	*(*int32)(unsafe.Add(a, uint32(ot))) = NZ
	if NZ != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, ot)
	a = m.M
fl:
	if iI == 0 {
		goto fk
	}
	aKX = m.G1
	aKY = *(*int32)(unsafe.Add(a, uint32(aKX)+uint32(_consts[303])))
	ou = Fn10859(m, aKY)
	a = m.M
	if ou != 0 {
		goto sf
	}
	N2 = 0
sg:
	N3 = 0
	E = 1591
	z = aR
	F = a1
	G = aL
	H = aQ
	I = cr
	J = y
	K = bV
	L = N3
	N = bD
	O = bl
	P = bd
	Q = N2
	R = N3
	S = iI
	T = f7
	U = d1
	V = cU
	goto c
e4:
	b3 = 0
	E = 1582
	z = aR
	F = a1
	G = aL
	H = aQ
	I = b3
	J = y
	K = b3
	L = b3
	N = b3
	O = b3
	P = b3
	Q = b3
	R = b3
	S = b3
	T = b3
	U = b3
	V = b3
	goto c
e6:
	cF = 0
	E = 1583
	z = aR
	F = a1
	G = aL
	H = aQ
	I = cF
	J = y
	K = cF
	L = cF
	N = cF
	O = cF
	P = bd
	Q = cF
	R = cF
	S = cF
	T = cF
	U = cF
	V = cF
	goto c
e8:
	dP = 0
	E = 1584
	z = aR
	F = a1
	G = aL
	H = aQ
	I = dP
	J = y
	K = dP
	L = dP
	N = dP
	O = bl
	P = bd
	Q = dP
	R = dP
	S = dP
	T = dP
	U = dP
	V = dP
	goto c
fa:
	e3 = 0
	E = 1585
	z = aR
	F = a1
	G = aL
	H = aQ
	I = e3
	J = y
	K = e3
	L = e3
	N = bD
	O = bl
	P = bd
	Q = e3
	R = e3
	S = e3
	T = e3
	U = e3
	V = e3
	goto c
fc:
	gK = 0
	E = 1586
	z = aR
	F = a1
	G = aL
	H = aQ
	I = gK
	J = y
	K = bV
	L = gK
	N = bD
	O = bl
	P = bd
	Q = gK
	R = gK
	S = gK
	T = gK
	U = gK
	V = gK
	goto c
fe:
	jN = 0
	E = 1587
	z = aR
	F = a1
	G = aL
	H = aQ
	I = cr
	J = y
	K = bV
	L = jN
	N = bD
	O = bl
	P = bd
	Q = jN
	R = jN
	S = jN
	T = jN
	U = jN
	V = jN
	goto c
fg:
	l8 = 0
	E = 1588
	z = aR
	F = a1
	G = aL
	H = aQ
	I = cr
	J = y
	K = bV
	L = l8
	N = bD
	O = bl
	P = bd
	Q = l8
	R = l8
	S = l8
	T = l8
	U = l8
	V = cU
	goto c
fi:
	qh = 0
	E = 1589
	z = aR
	F = a1
	G = aL
	H = aQ
	I = cr
	J = y
	K = bV
	L = qh
	N = bD
	O = bl
	P = bd
	Q = qh
	R = qh
	S = qh
	T = qh
	U = d1
	V = cU
	goto c
fk:
	sR = 0
	E = 1590
	z = aR
	F = a1
	G = aL
	H = aQ
	I = cr
	J = y
	K = bV
	L = sR
	N = bD
	O = bl
	P = bd
	Q = sR
	R = sR
	S = sR
	T = f7
	U = d1
	V = cU
	goto c
sh:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lt
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = iI
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f7
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cU
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aL
	iJ = Fn10863(m, b+48, 14)
	a = m.M
	if iJ != 0 {
		goto si
	}
	E = 1577
	z = aR
	F = a1
	G = aL
	H = aQ
	I = cr
	J = y
	K = bV
	L = 0
	N = bD
	O = bl
	P = bd
	Q = u4
	R = lt
	S = iI
	T = f7
	U = d1
	V = cU
	goto c
sf:
	u4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u4
	aKZ = m.G1
	aK0 = *(*int32)(unsafe.Add(a, uint32(aKZ)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK0
	lt = Fn10857(m, ou, b+52, -2147483647)
	a = m.M
	N0 = *(*int32)(unsafe.Add(a, uint32(ou)))
	if 1073741823 < N0 {
		goto fm
	}
	N1 = N0 + -1
	*(*int32)(unsafe.Add(a, uint32(ou))) = N1
	if N1 != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, ou)
	a = m.M
fm:
	if lt != 0 {
		goto sh
	}
	N2 = u4
	goto sg
si:
	N4 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < N4 {
		goto fn
	}
	N5 = N4 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = N5
	if N5 != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
fn:
	N6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < N6 {
		goto fo
	}
	N7 = N6 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = N7
	if N7 != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
fo:
	N8 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < N8 {
		goto fp
	}
	N9 = N8 + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = N9
	if N9 != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
fp:
	Oa = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Oa {
		goto fq
	}
	Ob = Oa + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = Ob
	if Ob != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
fq:
	Oc = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < Oc {
		goto fr
	}
	Od = Oc + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = Od
	if Od != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
fr:
	Oe = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Oe {
		goto fs
	}
	Of = Oe + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Of
	if Of != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
fs:
	Og = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Og {
		goto ft
	}
	Oh = Og + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = Oh
	if Oh != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ft:
	Oi = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Oi {
		goto fu
	}
	Oj = Oi + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = Oj
	if Oj != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
fu:
	Ok = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < Ok {
		goto fv
	}
	Ol = Ok + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = Ol
	if Ol != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
fv:
	Om = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < Om {
		goto fw
	}
	On = Om + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = On
	if On != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
fw:
	Oo = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < Oo {
		goto fx
	}
	Op = Oo + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = Op
	if Op != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
fx:
	Oq = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < Oq {
		goto fy
	}
	Or = Oq + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = Or
	if Or != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
fy:
	Os = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < Os {
		goto fz
	}
	Ot = Os + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = Ot
	if Ot != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
fz:
	Ou = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < Ou {
		goto fA
	}
	Ov = Ou + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = Ov
	if Ov != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
fA:
	aK1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aK2 = m.G23
	aK3 = m.G1
	Ow = *(*int32)(unsafe.Add(a, uint32(aK3)+uint32(_consts[223])))
	if aK1 != aK2 {
		goto sj
	}
	aK4 = m.Env.PyDict_SetItem(m, y, Ow, iJ)
	a = m.M
	Ox = aK4
sk:
	Oy = 0
	if Oy <= Ox {
		goto sl
	}
	cs = 0
	e = 1577
	f = cs
	g = cs
	h = y
	i = cs
	j = iJ
	k = Oy
	l = cs
	n = cs
	o = cs
	p = cs
	q = cs
	r = cs
	s = cs
	t = cs
	goto a
sj:
	aK5 = m.Env.PyObject_SetItem(m, y, Ow, iJ)
	a = m.M
	Ox = aK5
	goto sk
sl:
	Oz = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < Oz {
		goto fB
	}
	OA = Oz + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = OA
	if OA != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
fB:
	OB = 1595
	aK6 = m.G1
	aK7 = *(*int32)(unsafe.Add(a, uint32(aK6)+uint32(_consts[303])))
	ov = Fn10859(m, aK7)
	a = m.M
	if ov == 0 {
		jL = OB
		jM = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aK8 = m.G1
	aK9 = *(*int32)(unsafe.Add(a, uint32(aK8)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK9
	iK = Fn10857(m, ov, b+52, -2147483647)
	a = m.M
	OC = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < OC {
		goto fC
	}
	OD = OC + -1
	*(*int32)(unsafe.Add(a, uint32(ov))) = OD
	if OD != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, ov)
	a = m.M
fC:
	if iK == 0 {
		jO = OB
		goto s
	}
	aLa = m.G1
	aLb = *(*int32)(unsafe.Add(a, uint32(aLa)+uint32(_consts[303])))
	ow = Fn10859(m, aLb)
	a = m.M
	if ow == 0 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aLc = m.G1
	aLd = *(*int32)(unsafe.Add(a, uint32(aLc)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLd
	lu = Fn10857(m, ow, b+52, -2147483647)
	a = m.M
	OE = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < OE {
		goto fE
	}
	OF = OE + -1
	*(*int32)(unsafe.Add(a, uint32(ow))) = OF
	if OF != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, ow)
	a = m.M
fE:
	if lu == 0 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lu
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = iK
	iL = Fn10863(m, b+48, 2)
	a = m.M
	if iL != 0 {
		goto sm
	}
	ct = 0
	e = 1594
	f = ct
	g = ct
	h = y
	i = ct
	j = iK
	k = ct
	l = ct
	n = ct
	o = ct
	p = ct
	q = lu
	r = ct
	s = ct
	t = ct
	goto a
B:
	wU = 0
	al2 = qe
	al3 = wU
	al4 = wU
	al5 = qf
	al6 = wU
	al7 = qg
	goto av
t:
	qe = jL
	qf = jM
	qg = 0
	goto B
fD:
	b2 = 0
	e = 1596
	f = b2
	g = b2
	h = y
	i = b2
	j = iK
	k = b2
	l = b2
	n = b2
	o = b2
	p = b2
	q = b2
	r = b2
	s = b2
	t = b2
	goto a
sm:
	OG = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < OG {
		goto fF
	}
	OH = OG + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = OH
	if OH != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
fF:
	OI = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < OI {
		goto fG
	}
	OJ = OI + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = OJ
	if OJ != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
fG:
	aLe = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aLf = m.G23
	aLg = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(aLg)+uint32(_consts[332])))
	if aLe != aLf {
		goto sn
	}
	aLh = m.Env.PyDict_SetItem(m, y, OK, iL)
	a = m.M
	OL = aLh
so:
	if 0 <= OL {
		goto sp
	}
	bW = 0
	e = 1594
	f = bW
	g = bW
	h = y
	i = bW
	j = bW
	k = bW
	l = bW
	n = bW
	o = bW
	p = bW
	q = bW
	r = iL
	s = bW
	t = bW
	goto a
sn:
	aLi = m.Env.PyObject_SetItem(m, y, OK, iL)
	a = m.M
	OL = aLi
	goto so
sp:
	OM = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < OM {
		goto fH
	}
	ON = OM + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = ON
	if ON != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
fH:
	u5 = 1599
	aLj = m.G1
	aLk = *(*int32)(unsafe.Add(a, uint32(aLj)+uint32(_consts[303])))
	ox = Fn10859(m, aLk)
	a = m.M
	if ox == 0 {
		jL = u5
		jM = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aLl = m.G1
	aLm = *(*int32)(unsafe.Add(a, uint32(aLl)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLm
	iM = Fn10857(m, ox, b+52, -2147483647)
	a = m.M
	OO = *(*int32)(unsafe.Add(a, uint32(ox)))
	if 1073741823 < OO {
		goto fI
	}
	OP = OO + -1
	*(*int32)(unsafe.Add(a, uint32(ox))) = OP
	if OP != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, ox)
	a = m.M
fI:
	if iM == 0 {
		jO = u5
		goto s
	}
	aLn = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aLo = m.G23
	aLp = m.G1
	OQ = *(*int32)(unsafe.Add(a, uint32(aLp)+uint32(_consts[333])))
	if aLn != aLo {
		goto sq
	}
	aLq = m.Env.PyDict_SetItem(m, y, OQ, iM)
	a = m.M
	OR = aLq
sr:
	if 0 <= OR {
		goto ss
	}
	d2 = 0
	j3 = u5
	j4 = d2
	j5 = d2
	j6 = y
	j7 = d2
	j8 = d2
	j9 = d2
	ka = d2
	kb = d2
	kc = iM
	kd = d2
	ke = d2
	goto p
sq:
	aLr = m.Env.PyObject_SetItem(m, y, OQ, iM)
	a = m.M
	OR = aLr
	goto sr
ss:
	OS = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < OS {
		goto fJ
	}
	OT = OS + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = OT
	if OT != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
fJ:
	u6 = 1601
	aLs = m.G1
	aLt = *(*int32)(unsafe.Add(a, uint32(aLs)+uint32(_consts[252])))
	oy = Fn10859(m, aLt)
	a = m.M
	if oy == 0 {
		jL = u6
		jM = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aLu = m.G1
	aLv = *(*int32)(unsafe.Add(a, uint32(aLu)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLv
	iN = Fn10857(m, oy, b+52, -2147483647)
	a = m.M
	OU = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < OU {
		goto fK
	}
	OV = OU + -1
	*(*int32)(unsafe.Add(a, uint32(oy))) = OV
	if OV != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, oy)
	a = m.M
fK:
	if iN == 0 {
		jO = u6
		goto s
	}
	aLw = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aLx = m.G23
	aLy = m.G1
	OW = *(*int32)(unsafe.Add(a, uint32(aLy)+uint32(_consts[335])))
	if aLw != aLx {
		goto st
	}
	aLz = m.Env.PyDict_SetItem(m, y, OW, iN)
	a = m.M
	OX = aLz
su:
	if 0 <= OX {
		goto sv
	}
	d3 = 0
	j3 = u6
	j4 = d3
	j5 = d3
	j6 = y
	j7 = d3
	j8 = d3
	j9 = d3
	ka = d3
	kb = d3
	kc = iN
	kd = d3
	ke = d3
	goto p
st:
	aLA = m.Env.PyObject_SetItem(m, y, OW, iN)
	a = m.M
	OX = aLA
	goto su
sv:
	OY = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < OY {
		goto fL
	}
	OZ = OY + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = OZ
	if OZ != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
fL:
	O0 = m.G1
	aLB = *(*int32)(unsafe.Add(a, uint32(O0)+uint32(_consts[4])))
	aLC = *(*int32)(unsafe.Add(a, uint32(O0)+uint32(_consts[309])))
	O1 = 1566
	aLD = m.G10
	iO = Fn10855(m, aLD, aLC, aLB, y)
	a = m.M
	if iO == 0 {
		jL = O1
		jM = y
		goto t
	}
	aLE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iO)
	a = m.M
	O2 = m.G1
	aLF = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[1])))
	aLG = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[309])))
	aLH = m.Env.PyDict_SetItem(m, aLF, aLG, iO)
	a = m.M
	if !(0 <= aLH) {
		d4 = 0
		j3 = O1
		j4 = d4
		j5 = d4
		j6 = y
		j7 = d4
		j8 = d4
		j9 = d4
		ka = d4
		kb = d4
		kc = iO
		kd = d4
		ke = d4
		goto p
	}
	O3 = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < O3 {
		goto fM
	}
	O4 = O3 + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = O4
	if O4 != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
fM:
	O5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O5 {
		goto fN
	}
	O6 = O5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = O6
	if O6 != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
fN:
	aLI = m.G1
	aLJ = *(*int32)(unsafe.Add(a, uint32(aLI)+uint32(_consts[309])))
	f8 = Fn10859(m, aLJ)
	a = m.M
	if f8 == 0 {
		A = 1
		B = 1604
		goto b
	}
	O7 = 1604
	aLK = m.G1
	aLL = *(*int32)(unsafe.Add(a, uint32(aLK)+uint32(_consts[252])))
	f9 = Fn10859(m, aLL)
	a = m.M
	if f9 == 0 {
		jL = O7
		jM = f8
		goto t
	}
	aLM = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(aLM)+uint32(_consts[224])))
	aLN = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	O9 = *(*int32)(unsafe.Add(a, uint32(aLN)+76))
	if O9 == 0 {
		goto sw
	}
	aLO = m.T0[O9].(func(*base.Module, int32, int32, int32) int32)(m, f9, O8, f8)
	a = m.M
	Pa = aLO
sx:
	if 0 <= Pa {
		goto sy
	}
	d5 = 0
	j3 = O7
	j4 = d5
	j5 = d5
	j6 = f8
	j7 = d5
	j8 = d5
	j9 = d5
	ka = d5
	kb = d5
	kc = f9
	kd = d5
	ke = d5
	goto p
sw:
	aLP = m.Env.PyObject_SetAttr(m, f9, O8, f8)
	a = m.M
	Pa = aLP
	goto sx
sy:
	Pb = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < Pb {
		goto fO
	}
	Pc = Pb + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = Pc
	if Pc != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
fO:
	Pd = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < Pd {
		goto fP
	}
	Pe = Pd + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = Pe
	if Pe != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
fP:
	aLQ = m.G1
	aLR = *(*int32)(unsafe.Add(a, uint32(aLQ)+uint32(_consts[309])))
	ga = Fn10859(m, aLR)
	a = m.M
	if ga == 0 {
		A = 1
		B = 1605
		goto b
	}
	aLS = m.G1
	aLT = *(*int32)(unsafe.Add(a, uint32(aLS)+uint32(_consts[303])))
	gb = Fn10859(m, aLT)
	a = m.M
	if gb != 0 {
		goto sz
	}
	bH = 1605
	bI = 0
	bJ = ga
k:
	aak = bH
	aal = bI
	aam = 0
	aan = bJ
sA:
	aao = 0
	g7 = aak
	g8 = aal
	g9 = aao
	ha = aao
	hb = aam
	hc = aan
	goto A
fQ:
	wT = 0
	j3 = aiw
	j4 = aix
	j5 = aiy
	j6 = aiz
	j7 = aiA
	j8 = aiB
	j9 = aiC
	ka = aiD
	kb = wT
	kc = aiE
	kd = wT
	ke = wT
	goto p
fR:
	aiw = aio
	aix = aip
	aiy = aiq
	aiz = air
	aiA = ais
	aiB = ait
	aiC = aiu
	aiD = 0
	aiE = aiv
	goto fQ
fS:
	aio = aih
	aip = aii
	aiq = aij
	air = aik
	ais = 0
	ait = ail
	aiu = aim
	aiv = ain
	goto fR
fT:
	wS = 0
	aih = aid
	aii = wS
	aij = wS
	aik = aie
	ail = wS
	aim = aif
	ain = aig
	goto fS
fU:
	aic = 0
	e = 1619
	f = ah1
	g = ah2
	h = w
	i = ah3
	j = aic
	k = ah4
	l = ah5
	n = ah6
	o = ah7
	p = aic
	q = ah8
	r = ah9
	s = aia
	t = aib
	goto a
ac:
	ah1 = wI
	ah2 = wJ
	ah3 = wK
	ah4 = wL
	ah5 = wM
	ah6 = wN
	ah7 = wO
	ah8 = 0
	ah9 = wP
	aia = wQ
	aib = wR
	goto fU
fV:
	wH = 0
	e = 1622
	f = ahR
	g = ahS
	h = w
	i = ahT
	j = wH
	k = ahU
	l = ahV
	n = ahW
	o = ahX
	p = wH
	q = wH
	r = ahY
	s = ahZ
	t = ah0
	goto a
fW:
	ahQ = 0
	e = 1628
	f = ahF
	g = ahG
	h = w
	i = ahH
	j = ahQ
	k = ahI
	l = ahJ
	n = ahK
	o = ahL
	p = ahQ
	q = ahM
	r = ahN
	s = ahO
	t = ahP
	goto a
fX:
	ahF = ahv
	ahG = ahw
	ahH = ahx
	ahI = ahy
	ahJ = ahz
	ahK = ahA
	ahL = ahB
	ahM = 0
	ahN = ahC
	ahO = ahD
	ahP = ahE
	goto fW
fY:
	ahu = 0
	e = 1648
	f = ahj
	g = ahk
	h = w
	i = ahl
	j = ahu
	k = ahm
	l = ahn
	n = aho
	o = ahp
	p = ahu
	q = ahq
	r = ahr
	s = ahs
	t = aht
	goto a
fZ:
	ahj = ag9
	ahk = aha
	ahl = ahb
	ahm = ahc
	ahn = ahd
	aho = ahe
	ahp = ahf
	ahq = 0
	ahr = ahg
	ahs = ahh
	aht = ahi
	goto fY
f0:
	ag8 = 0
	e = 1761
	f = agX
	g = agY
	h = w
	i = agZ
	j = ag8
	k = ag0
	l = ag1
	n = ag2
	o = ag3
	p = ag8
	q = ag4
	r = ag5
	s = ag6
	t = ag7
	goto a
f1:
	agX = agN
	agY = agO
	agZ = agP
	ag0 = agQ
	ag1 = agR
	ag2 = agS
	ag3 = agT
	ag4 = 0
	ag5 = agU
	ag6 = agV
	ag7 = agW
	goto f0
f2:
	agM = 0
	e = 1787
	f = agB
	g = agC
	h = w
	i = agD
	j = agM
	k = agE
	l = agF
	n = agG
	o = agH
	p = agM
	q = agI
	r = agJ
	s = agK
	t = agL
	goto a
f3:
	agB = agr
	agC = ags
	agD = agt
	agE = agu
	agF = agv
	agG = agw
	agH = agx
	agI = 0
	agJ = agy
	agK = agz
	agL = agA
	goto f2
f4:
	agq = 0
	e = 1835
	f = agf
	g = agg
	h = w
	i = agh
	j = agq
	k = agi
	l = agj
	n = agk
	o = agl
	p = agq
	q = agm
	r = agn
	s = ago
	t = agp
	goto a
f5:
	agf = af5
	agg = af6
	agh = af7
	agi = af8
	agj = af9
	agk = aga
	agl = agb
	agm = 0
	agn = agc
	ago = agd
	agp = age
	goto f4
f6:
	af4 = 0
	e = 1861
	f = afT
	g = afU
	h = w
	i = afV
	j = af4
	k = afW
	l = afX
	n = afY
	o = afZ
	p = af4
	q = af0
	r = af1
	s = af2
	t = af3
	goto a
f7:
	afS = 0
	e = 1886
	f = afH
	g = afI
	h = w
	i = afJ
	j = afS
	k = afK
	l = afL
	n = afM
	o = afN
	p = afS
	q = afO
	r = afP
	s = afQ
	t = afR
	goto a
f8:
	afG = 0
	e = 1895
	f = afv
	g = afw
	h = w
	i = afx
	j = afG
	k = afy
	l = afz
	n = afA
	o = afB
	p = afG
	q = afC
	r = afD
	s = afE
	t = afF
	goto a
f9:
	cE = 0
	afv = cE
	afw = cE
	afx = cE
	afy = cE
	afz = cE
	afA = cE
	afB = cE
	afC = cE
	afD = cE
	afE = cE
	afF = cE
	goto f8
ga:
	e = 1915
	f = afi
	g = afj
	h = afk
	i = afl
	j = 0
	k = afm
	l = afn
	n = afo
	o = afp
	p = afq
	q = afr
	r = afs
	s = aft
	t = afu
	goto a
ad:
	l7 = 0
	e = wC
	f = wD
	g = wE
	h = ac
	i = l7
	j = af
	k = wF
	l = wG
	n = l7
	o = l7
	p = l7
	q = ae
	r = d
	s = l7
	t = l7
	goto a
gb:
	wB = 0
	wC = afg
	wD = wB
	wE = wB
	wF = wB
	wG = afh
	goto ad
gc:
	e = 1921
	f = ae6
	g = ae7
	h = ac
	i = ae8
	j = af
	k = ae9
	l = afa
	n = afb
	o = afc
	p = afd
	q = ae
	r = d
	s = afe
	t = aff
	goto a
gd:
	e = 1961
	f = aeW
	g = aeX
	h = ac
	i = aeY
	j = af
	k = aeZ
	l = ae0
	n = ae1
	o = ae2
	p = ae3
	q = ae
	r = d
	s = ae4
	t = ae5
	goto a
ge:
	e = 1969
	f = aeM
	g = aeN
	h = ac
	i = aeO
	j = af
	k = aeP
	l = aeQ
	n = aeR
	o = aeS
	p = aeT
	q = ae
	r = d
	s = aeU
	t = aeV
	goto a
gf:
	e = 1980
	f = aeC
	g = aeD
	h = ac
	i = aeE
	j = af
	k = aeF
	l = aeG
	n = aeH
	o = aeI
	p = aeJ
	q = ae
	r = d
	s = aeK
	t = aeL
	goto a
gg:
	e = 1998
	f = aes
	g = aet
	h = ac
	i = aeu
	j = af
	k = aev
	l = aew
	n = aex
	o = aey
	p = aez
	q = ae
	r = d
	s = aeA
	t = aeB
	goto a
gh:
	e = 2006
	f = aei
	g = aej
	h = ac
	i = aek
	j = af
	k = ael
	l = aem
	n = aen
	o = aeo
	p = aep
	q = ae
	r = d
	s = aeq
	t = aer
	goto a
gi:
	e = 2009
	f = ad8
	g = ad9
	h = ac
	i = aea
	j = af
	k = aeb
	l = aec
	n = aed
	o = aee
	p = aef
	q = ae
	r = d
	s = aeg
	t = aeh
	goto a
gj:
	e = 2017
	f = adY
	g = adZ
	h = ac
	i = ad0
	j = af
	k = ad1
	l = ad2
	n = ad3
	o = ad4
	p = ad5
	q = ae
	r = d
	s = ad6
	t = ad7
	goto a
gk:
	e = 2020
	f = adO
	g = adP
	h = ac
	i = adQ
	j = af
	k = adR
	l = adS
	n = adT
	o = adU
	p = adV
	q = ae
	r = d
	s = adW
	t = adX
	goto a
gl:
	dO = 0
	adO = dO
	adP = dO
	adQ = dO
	adR = dO
	adS = dO
	adT = dO
	adU = dO
	adV = dO
	adW = dO
	adX = dO
	goto gk
gm:
	e = 2032
	f = adE
	g = adF
	h = ac
	i = adG
	j = af
	k = adH
	l = adI
	n = adJ
	o = adK
	p = adL
	q = ae
	r = d
	s = adM
	t = adN
	goto a
gn:
	dN = 0
	adE = dN
	adF = dN
	adG = dN
	adH = dN
	adI = dN
	adJ = dN
	adK = dN
	adL = dN
	adM = dN
	adN = dN
	goto gm
gp:
	e = 2037
	f = adu
	g = adv
	h = ac
	i = adw
	j = af
	k = adx
	l = ady
	n = adz
	o = adA
	p = adB
	q = ae
	r = d
	s = adC
	t = adD
	goto a
gq:
	dM = 0
	adu = dM
	adv = dM
	adw = dM
	adx = dM
	ady = dM
	adz = dM
	adA = dM
	adB = dM
	adC = dM
	adD = dM
	goto gp
gr:
	e = 2051
	f = adk
	g = adl
	h = ac
	i = adm
	j = af
	k = adn
	l = ado
	n = adp
	o = adq
	p = adr
	q = ae
	r = d
	s = ads
	t = adt
	goto a
gs:
	dL = 0
	adk = dL
	adl = dL
	adm = dL
	adn = dL
	ado = dL
	adp = dL
	adq = dL
	adr = dL
	ads = dL
	adt = dL
	goto gr
gt:
	e = 2065
	f = ada
	g = adb
	h = ac
	i = adc
	j = af
	k = add
	l = ade
	n = adf
	o = adg
	p = adh
	q = ae
	r = d
	s = adi
	t = adj
	goto a
gu:
	dK = 0
	ada = dK
	adb = dK
	adc = dK
	add = dK
	ade = dK
	adf = dK
	adg = dK
	adh = dK
	adi = dK
	adj = dK
	goto gt
gv:
	e = 2078
	f = ac0
	g = ac1
	h = ac
	i = ac2
	j = af
	k = ac3
	l = ac4
	n = ac5
	o = ac6
	p = ac7
	q = ae
	r = d
	s = ac8
	t = ac9
	goto a
gw:
	dJ = 0
	ac0 = dJ
	ac1 = dJ
	ac2 = dJ
	ac3 = dJ
	ac4 = dJ
	ac5 = dJ
	ac6 = dJ
	ac7 = dJ
	ac8 = dJ
	ac9 = dJ
	goto gv
gx:
	sQ = 0
	wC = vs
	wD = sQ
	wE = sQ
	wF = sQ
	wG = sQ
	goto ad
gy:
	e = 2092
	f = acQ
	g = acR
	h = ac
	i = acS
	j = af
	k = acT
	l = acU
	n = acV
	o = acW
	p = acX
	q = ae
	r = d
	s = acY
	t = acZ
	goto a
gz:
	qd = 0
	acQ = acL
	acR = acM
	acS = acN
	acT = acO
	acU = acP
	acV = qd
	acW = qd
	acX = qd
	acY = qd
	acZ = qd
	goto gy
gA:
	e = 2117
	f = acB
	g = acC
	h = ac
	i = acD
	j = af
	k = acE
	l = acF
	n = acG
	o = acH
	p = acI
	q = ae
	r = d
	s = acJ
	t = acK
	goto a
gB:
	dI = 0
	acB = dI
	acC = dI
	acD = dI
	acE = dI
	acF = dI
	acG = dI
	acH = dI
	acI = dI
	acJ = dI
	acK = dI
	goto gA
gC:
	e = 2137
	f = acr
	g = acs
	h = ac
	i = act
	j = af
	k = acu
	l = acv
	n = acw
	o = acx
	p = acy
	q = ae
	r = d
	s = acz
	t = acA
	goto a
gD:
	dH = 0
	acr = dH
	acs = dH
	act = dH
	acu = dH
	acv = dH
	acw = dH
	acx = dH
	acy = dH
	acz = dH
	acA = dH
	goto gC
gE:
	e = 2151
	f = ach
	g = aci
	h = ac
	i = acj
	j = af
	k = ack
	l = acl
	n = acm
	o = acn
	p = aco
	q = ae
	r = d
	s = acp
	t = acq
	goto a
gF:
	dG = 0
	ach = dG
	aci = dG
	acj = dG
	ack = dG
	acl = dG
	acm = dG
	acn = dG
	aco = dG
	acp = dG
	acq = dG
	goto gE
gG:
	e = 2165
	f = ab7
	g = ab8
	h = ac
	i = ab9
	j = af
	k = aca
	l = acb
	n = acc
	o = acd
	p = ace
	q = ae
	r = d
	s = acf
	t = acg
	goto a
gH:
	dF = 0
	ab7 = dF
	ab8 = dF
	ab9 = dF
	aca = dF
	acb = dF
	acc = dF
	acd = dF
	ace = dF
	acf = dF
	acg = dF
	goto gG
gI:
	e = 2178
	f = abX
	g = abY
	h = ac
	i = abZ
	j = af
	k = ab0
	l = ab1
	n = ab2
	o = ab3
	p = ab4
	q = ae
	r = d
	s = ab5
	t = ab6
	goto a
gJ:
	dE = 0
	abX = dE
	abY = dE
	abZ = dE
	ab0 = dE
	ab1 = dE
	ab2 = dE
	ab3 = dE
	ab4 = dE
	ab5 = dE
	ab6 = dE
	goto gI
gK:
	e = 2193
	f = abN
	g = abO
	h = ac
	i = abP
	j = af
	k = abQ
	l = abR
	n = abS
	o = abT
	p = abU
	q = ae
	r = d
	s = abV
	t = abW
	goto a
gL:
	dD = 0
	abN = dD
	abO = dD
	abP = dD
	abQ = dD
	abR = dD
	abS = dD
	abT = dD
	abU = dD
	abV = dD
	abW = dD
	goto gK
ae:
	e = 2207
	f = wo
	g = wp
	h = wq
	i = wr
	j = 0
	k = ws
	l = wt
	n = wu
	o = wv
	p = ww
	q = wx
	r = wy
	s = wz
	t = wA
	goto a
gM:
	qc = 0
	wo = abI
	wp = abJ
	wq = ag
	wr = abK
	ws = abL
	wt = abM
	wu = qc
	wv = qc
	ww = v
	wx = qc
	wy = ad
	wz = qc
	wA = qc
	goto ae
gN:
	e = vA
	f = abz
	g = abA
	h = ag
	i = abB
	j = 0
	k = abC
	l = abD
	n = abE
	o = abF
	p = v
	q = ah
	r = ad
	s = abG
	t = abH
	goto a
gO:
	sP = 0
	abz = abu
	abA = abv
	abB = abw
	abC = abx
	abD = aby
	abE = sP
	abF = sP
	abG = sP
	abH = sP
	goto gN
gP:
	qb = 0
	e = 2252
	f = abp
	g = abq
	h = ag
	i = abr
	j = qb
	k = abs
	l = abt
	n = qb
	o = qb
	p = v
	q = ah
	r = ad
	s = qb
	t = qb
	goto a
gQ:
	qa = 0
	e = 2254
	f = abk
	g = abl
	h = ag
	i = abm
	j = qa
	k = abn
	l = abo
	n = qa
	o = qa
	p = v
	q = ah
	r = ad
	s = qa
	t = qa
	goto a
gR:
	p9 = 0
	abk = p9
	abl = p9
	abm = p9
	abn = p9
	abo = p9
	goto gQ
gS:
	p8 = 0
	e = 2258
	f = abf
	g = abg
	h = ag
	i = abh
	j = p8
	k = abi
	l = abj
	n = p8
	o = p8
	p = v
	q = ah
	r = ad
	s = p8
	t = p8
	goto a
gT:
	p7 = 0
	abf = p7
	abg = p7
	abh = p7
	abi = p7
	abj = p7
	goto gS
gU:
	p6 = 0
	e = 2263
	f = aba
	g = abb
	h = ag
	i = abc
	j = p6
	k = abd
	l = abe
	n = p6
	o = p6
	p = v
	q = ah
	r = ad
	s = p6
	t = p6
	goto a
gV:
	p5 = 0
	aba = p5
	abb = p5
	abc = p5
	abd = p5
	abe = p5
	goto gU
gW:
	p4 = 0
	e = 2268
	f = aa5
	g = aa6
	h = ag
	i = aa7
	j = p4
	k = aa8
	l = aa9
	n = p4
	o = p4
	p = v
	q = ah
	r = ad
	s = p4
	t = p4
	goto a
gX:
	p3 = 0
	aa5 = p3
	aa6 = p3
	aa7 = p3
	aa8 = p3
	aa9 = p3
	goto gW
gY:
	p2 = 0
	e = 2273
	f = aa0
	g = aa1
	h = ag
	i = aa2
	j = p2
	k = aa3
	l = aa4
	n = p2
	o = p2
	p = v
	q = ah
	r = ad
	s = p2
	t = p2
	goto a
gZ:
	p1 = 0
	aa0 = p1
	aa1 = p1
	aa2 = p1
	aa3 = p1
	aa4 = p1
	goto gY
g0:
	p0 = 0
	e = 2277
	f = aaV
	g = aaW
	h = ag
	i = aaX
	j = p0
	k = aaY
	l = aaZ
	n = p0
	o = p0
	p = v
	q = ah
	r = ad
	s = p0
	t = p0
	goto a
g1:
	pZ = 0
	aaV = pZ
	aaW = pZ
	aaX = pZ
	aaY = pZ
	aaZ = pZ
	goto g0
af:
	aaU = 0
	e = wc
	f = wd
	g = we
	h = wf
	i = wg
	j = aaU
	k = wh
	l = wi
	n = wj
	o = wk
	p = bf
	q = aaU
	r = wl
	s = wm
	t = wn
	goto a
g2:
	e = 2298
	f = aaK
	g = aaL
	h = bg
	i = aA
	j = 0
	k = aaM
	l = aaN
	n = aaO
	o = aaP
	p = aaQ
	q = aaR
	r = aS
	s = aaS
	t = aaT
	goto a
g3:
	e = 2346
	f = aaA
	g = aaB
	h = bg
	i = aA
	j = 0
	k = aaC
	l = aaD
	n = aaE
	o = aaF
	p = aaG
	q = aaH
	r = aS
	s = aaI
	t = aaJ
	goto a
g4:
	e = 2358
	f = aaq
	g = aar
	h = bg
	i = aA
	j = 0
	k = aas
	l = aat
	n = aau
	o = aav
	p = aaw
	q = aax
	r = aS
	s = aay
	t = aaz
	goto a
g5:
	dC = 0
	aaq = dC
	aar = dC
	aas = dC
	aat = dC
	aau = dC
	aav = dC
	aaw = dC
	aax = dC
	aay = dC
	aaz = dC
	goto g4
g6:
	wb = 0
	g7 = 2376
	g8 = aap
	g9 = wb
	ha = wb
	hb = wb
	hc = x
	goto A
ag:
	sO = 0
	aio = v8
	aip = sO
	aiq = sO
	air = v9
	ais = wa
	ait = sO
	aiu = sO
	aiv = x
	goto fR
sz:
	aLU = m.G1
	Pf = *(*int32)(unsafe.Add(a, uint32(aLU)+uint32(_consts[224])))
	aLV = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	Pg = *(*int32)(unsafe.Add(a, uint32(aLV)+76))
	if Pg == 0 {
		goto sB
	}
	aLW = m.T0[Pg].(func(*base.Module, int32, int32, int32) int32)(m, gb, Pf, ga)
	a = m.M
	Ph = aLW
sC:
	Pi = 0
	if Pi <= Ph {
		goto sD
	}
	aid = 1605
	aie = gb
	aif = Pi
	aig = ga
	goto fT
sB:
	aLX = m.Env.PyObject_SetAttr(m, gb, Pf, ga)
	a = m.M
	Ph = aLX
	goto sC
sD:
	Pj = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < Pj {
		goto g7
	}
	Pk = Pj + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = Pk
	if Pk != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
g7:
	Pl = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < Pl {
		goto g8
	}
	Pm = Pl + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = Pm
	if Pm != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
g8:
	sw = m.G1
	aLY = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[4])))
	Pn = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[336])))
	aLZ = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[18])))
	aL0 = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[337])))
	w = Fn10854(m, 0, aLY, Pn, Pn, aLZ, aL0)
	a = m.M
	if w == 0 {
		A = 1
		B = 1608
		goto b
	}
	aL1 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aL2 = m.G23
	Po = m.G1
	Pp = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[4])))
	Pq = *(*int32)(unsafe.Add(a, uint32(Po)+uint32(_consts[49])))
	if aL1 != aL2 {
		goto sE
	}
	aL3 = m.Env.PyDict_SetItem(m, w, Pq, Pp)
	a = m.M
	Pr = aL3
sF:
	Ps = 0
	if Ps <= Pr {
		goto sG
	}
	qe = 1617
	qf = w
	qg = Ps
	goto B
sE:
	aL4 = m.Env.PyObject_SetItem(m, w, Pq, Pp)
	a = m.M
	Pr = aL4
	goto sF
sG:
	aL5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aL6 = m.G23
	Pt = m.G1
	Pu = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[338])))
	Pv = *(*int32)(unsafe.Add(a, uint32(Pt)+uint32(_consts[228])))
	if aL5 != aL6 {
		goto sH
	}
	aL7 = m.Env.PyDict_SetItem(m, w, Pv, Pu)
	a = m.M
	Pw = aL7
sI:
	sx = 0
	if sx <= Pw {
		goto sJ
	}
	qe = 1618
	qf = w
	qg = sx
	goto B
sH:
	aL8 = m.Env.PyObject_SetItem(m, w, Pv, Pu)
	a = m.M
	Pw = aL8
	goto sI
sJ:
	aL9 = m.G1
	aMa = *(*int32)(unsafe.Add(a, uint32(aL9)+uint32(_consts[15])))
	lv = Fn10859(m, aMa)
	a = m.M
	if lv == 0 {
		d6 = 0
		wI = d6
		wJ = d6
		wK = d6
		wL = d6
		wM = sx
		wN = d6
		wO = d6
		wP = d6
		wQ = d6
		wR = d6
		goto ac
	}
	aMb = m.G1
	aMc = *(*int32)(unsafe.Add(a, uint32(aMb)+uint32(_consts[229])))
	lw = Fn10861(m, aMc, lv)
	a = m.M
	if lw == 0 {
		gc = 0
		wI = gc
		wJ = gc
		wK = gc
		wL = gc
		wM = sx
		wN = gc
		wO = gc
		wP = lv
		wQ = gc
		wR = gc
		goto ac
	}
	Px = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < Px {
		goto g9
	}
	Py = Px + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = Py
	if Py != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
g9:
	aMd = m.G1
	aMe = *(*int32)(unsafe.Add(a, uint32(aMd)+uint32(_consts[230])))
	iP = Fn10862(m, lw, aMe, 0)
	a = m.M
	if iP == 0 {
		cV = 0
		ah1 = cV
		ah2 = cV
		ah3 = cV
		ah4 = cV
		ah5 = cV
		ah6 = cV
		ah7 = cV
		ah8 = lw
		ah9 = cV
		aia = cV
		aib = cV
		goto fU
	}
	Pz = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < Pz {
		goto ha
	}
	PA = Pz + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = PA
	if PA != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
ha:
	aMf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aMg = m.G23
	aMh = m.G1
	PB = *(*int32)(unsafe.Add(a, uint32(aMh)+uint32(_consts[231])))
	if aMf != aMg {
		goto sK
	}
	aMi = m.Env.PyDict_SetItem(m, w, PB, iP)
	a = m.M
	PC = aMi
sL:
	if 0 <= PC {
		goto sM
	}
	d7 = 0
	wI = d7
	wJ = d7
	wK = d7
	wL = d7
	wM = d7
	wN = d7
	wO = d7
	wP = iP
	wQ = d7
	wR = d7
	goto ac
sK:
	aMj = m.Env.PyObject_SetItem(m, w, PB, iP)
	a = m.M
	PC = aMj
	goto sL
sM:
	PD = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < PD {
		goto hb
	}
	PE = PD + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = PE
	if PE != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
hb:
	aMk = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aMl = m.G23
	PF = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[339])))
	PH = *(*int32)(unsafe.Add(a, uint32(PF)+uint32(_consts[340])))
	if aMk != aMl {
		goto sN
	}
	aMm = m.Env.PyDict_SetItem(m, w, PH, PG)
	a = m.M
	PI = aMm
sO:
	PJ = 0
	if PJ <= PI {
		goto sP
	}
	qe = 1620
	qf = w
	qg = PJ
	goto B
sN:
	aMn = m.Env.PyObject_SetItem(m, w, PH, PG)
	a = m.M
	PI = aMn
	goto sO
sP:
	aMo = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aMp = m.G23
	PK = m.G1
	PL = *(*int32)(unsafe.Add(a, uint32(PK)+uint32(_consts[341])))
	PM = *(*int32)(unsafe.Add(a, uint32(PK)+uint32(_consts[342])))
	if aMo != aMp {
		goto sQ
	}
	aMq = m.Env.PyDict_SetItem(m, w, PM, PL)
	a = m.M
	PN = aMq
sR:
	u7 = 0
	if u7 <= PN {
		goto sS
	}
	qe = 1621
	qf = w
	qg = u7
	goto B
sQ:
	aMr = m.Env.PyObject_SetItem(m, w, PM, PL)
	a = m.M
	PN = aMr
	goto sR
sS:
	aMs = m.G1
	aMt = *(*int32)(unsafe.Add(a, uint32(aMs)+uint32(_consts[15])))
	iQ = Fn10859(m, aMt)
	a = m.M
	if iQ == 0 {
		d8 = 0
		ahR = d8
		ahS = d8
		ahT = d8
		ahU = d8
		ahV = u7
		ahW = d8
		ahX = d8
		ahY = d8
		ahZ = d8
		ah0 = d8
		goto fV
	}
	aMu = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aMv = m.G23
	aMw = m.G1
	PO = *(*int32)(unsafe.Add(a, uint32(aMw)+uint32(_consts[232])))
	if aMu != aMv {
		goto sT
	}
	aMx = m.Env.PyDict_SetItem(m, w, PO, iQ)
	a = m.M
	PP = aMx
sU:
	if 0 <= PP {
		goto sV
	}
	d9 = 0
	ahR = d9
	ahS = d9
	ahT = d9
	ahU = d9
	ahV = d9
	ahW = d9
	ahX = d9
	ahY = iQ
	ahZ = d9
	ah0 = d9
	goto fV
sT:
	aMy = m.Env.PyObject_SetItem(m, w, PO, iQ)
	a = m.M
	PP = aMy
	goto sU
sV:
	PQ = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < PQ {
		goto hc
	}
	PR = PQ + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = PR
	if PR != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
hc:
	PS = 1626
	iR = m.Env.PyDict_New(m)
	a = m.M
	if iR == 0 {
		jL = PS
		jM = w
		goto t
	}
	aMz = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aMA = m.G23
	aMB = m.G1
	PT = *(*int32)(unsafe.Add(a, uint32(aMB)+uint32(_consts[233])))
	if aMz != aMA {
		goto sW
	}
	aMC = m.Env.PyDict_SetItem(m, w, PT, iR)
	a = m.M
	PU = aMC
sX:
	if 0 <= PU {
		goto sY
	}
	ea = 0
	j3 = PS
	j4 = ea
	j5 = ea
	j6 = w
	j7 = ea
	j8 = ea
	j9 = ea
	ka = ea
	kb = ea
	kc = iR
	kd = ea
	ke = ea
	goto p
sW:
	aMD = m.Env.PyObject_SetItem(m, w, PT, iR)
	a = m.M
	PU = aMD
	goto sX
sY:
	PV = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < PV {
		goto hd
	}
	PW = PV + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = PW
	if PW != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
hd:
	oz = m.G1
	aME = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[343])))
	aMF = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[18])))
	aMG = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[1])))
	aMH = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[344])))
	iS = Fn10856(m, oz+856800, 2, aME, 0, aMF, aMG, aMH)
	a = m.M
	if iS == 0 {
		cW = 0
		ahv = cW
		ahw = cW
		ahx = cW
		ahy = cW
		ahz = cW
		ahA = cW
		ahB = cW
		ahC = cW
		ahD = cW
		ahE = cW
		goto fX
	}
	aMI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iS)
	a = m.M
	iT = Fn10858(m, iS)
	a = m.M
	if iT == 0 {
		eb = 0
		ahv = eb
		ahw = eb
		ahx = eb
		ahy = eb
		ahz = eb
		ahA = eb
		ahB = eb
		ahC = iS
		ahD = eb
		ahE = eb
		goto fX
	}
	PX = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < PX {
		goto he
	}
	PY = PX + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = PY
	if PY != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
he:
	aMJ = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aMK = m.G23
	aML = m.G1
	PZ = *(*int32)(unsafe.Add(a, uint32(aML)+uint32(_consts[239])))
	if aMJ != aMK {
		goto sZ
	}
	aMM = m.Env.PyDict_SetItem(m, w, PZ, iT)
	a = m.M
	P0 = aMM
s0:
	if 0 <= P0 {
		goto s1
	}
	cX = 0
	ahF = cX
	ahG = cX
	ahH = cX
	ahI = cX
	ahJ = cX
	ahK = cX
	ahL = cX
	ahM = iT
	ahN = cX
	ahO = cX
	ahP = cX
	goto fW
sZ:
	aMN = m.Env.PyObject_SetItem(m, w, PZ, iT)
	a = m.M
	P0 = aMN
	goto s0
s1:
	P1 = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < P1 {
		goto hf
	}
	P2 = P1 + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = P2
	if P2 != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
hf:
	oA = m.G1
	aMO = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[345])))
	aMP = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[18])))
	aMQ = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[1])))
	aMR = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[346])))
	iU = Fn10856(m, oA+856816, 2, aMO, 0, aMP, aMQ, aMR)
	a = m.M
	if iU == 0 {
		cY = 0
		ag9 = cY
		aha = cY
		ahb = cY
		ahc = cY
		ahd = cY
		ahe = cY
		ahf = cY
		ahg = cY
		ahh = cY
		ahi = cY
		goto fZ
	}
	aMS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iU)
	a = m.M
	iV = Fn10858(m, iU)
	a = m.M
	if iV == 0 {
		cZ = 0
		ahj = cZ
		ahk = cZ
		ahl = cZ
		ahm = cZ
		ahn = cZ
		aho = cZ
		ahp = cZ
		ahq = iU
		ahr = cZ
		ahs = cZ
		aht = cZ
		goto fY
	}
	P3 = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < P3 {
		goto hg
	}
	P4 = P3 + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = P4
	if P4 != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
hg:
	aMT = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aMU = m.G23
	aMV = m.G1
	P5 = *(*int32)(unsafe.Add(a, uint32(aMV)+uint32(_consts[242])))
	if aMT != aMU {
		goto s2
	}
	aMW = m.Env.PyDict_SetItem(m, w, P5, iV)
	a = m.M
	P6 = aMW
s3:
	if 0 <= P6 {
		goto s4
	}
	ec = 0
	ag9 = ec
	aha = ec
	ahb = ec
	ahc = ec
	ahd = ec
	ahe = ec
	ahf = ec
	ahg = iV
	ahh = ec
	ahi = ec
	goto fZ
s2:
	aMX = m.Env.PyObject_SetItem(m, w, P5, iV)
	a = m.M
	P6 = aMX
	goto s3
s4:
	P7 = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < P7 {
		goto hh
	}
	P8 = P7 + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = P8
	if P8 != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
hh:
	oB = m.G1
	aMY = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[347])))
	aMZ = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[18])))
	aM0 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[1])))
	aM1 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[348])))
	iW = Fn10856(m, oB+856832, 2, aMY, 0, aMZ, aM0, aM1)
	a = m.M
	if iW == 0 {
		c0 = 0
		agN = c0
		agO = c0
		agP = c0
		agQ = c0
		agR = c0
		agS = c0
		agT = c0
		agU = c0
		agV = c0
		agW = c0
		goto f1
	}
	aM2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iW)
	a = m.M
	iX = Fn10858(m, iW)
	a = m.M
	if iX == 0 {
		ed = 0
		agN = ed
		agO = ed
		agP = ed
		agQ = ed
		agR = ed
		agS = ed
		agT = ed
		agU = iW
		agV = ed
		agW = ed
		goto f1
	}
	P9 = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < P9 {
		goto hi
	}
	Qa = P9 + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = Qa
	if Qa != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
hi:
	aM3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aM4 = m.G23
	aM5 = m.G1
	Qb = *(*int32)(unsafe.Add(a, uint32(aM5)+uint32(_consts[349])))
	if aM3 != aM4 {
		goto s5
	}
	aM6 = m.Env.PyDict_SetItem(m, w, Qb, iX)
	a = m.M
	Qc = aM6
s6:
	if 0 <= Qc {
		goto s7
	}
	c1 = 0
	agX = c1
	agY = c1
	agZ = c1
	ag0 = c1
	ag1 = c1
	ag2 = c1
	ag3 = c1
	ag4 = iX
	ag5 = c1
	ag6 = c1
	ag7 = c1
	goto f0
s5:
	aM7 = m.Env.PyObject_SetItem(m, w, Qb, iX)
	a = m.M
	Qc = aM7
	goto s6
s7:
	Qd = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < Qd {
		goto hj
	}
	Qe = Qd + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = Qe
	if Qe != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
hj:
	oC = m.G1
	aM8 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[350])))
	aM9 = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[18])))
	aNa = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[1])))
	aNb = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[351])))
	iY = Fn10856(m, oC+856848, 2, aM8, 0, aM9, aNa, aNb)
	a = m.M
	if iY == 0 {
		c2 = 0
		agr = c2
		ags = c2
		agt = c2
		agu = c2
		agv = c2
		agw = c2
		agx = c2
		agy = c2
		agz = c2
		agA = c2
		goto f3
	}
	aNc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iY)
	a = m.M
	iZ = Fn10858(m, iY)
	a = m.M
	if iZ == 0 {
		c3 = 0
		agB = c3
		agC = c3
		agD = c3
		agE = c3
		agF = c3
		agG = c3
		agH = c3
		agI = iY
		agJ = c3
		agK = c3
		agL = c3
		goto f2
	}
	Qf = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < Qf {
		goto hk
	}
	Qg = Qf + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = Qg
	if Qg != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
hk:
	aNd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aNe = m.G23
	aNf = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(aNf)+uint32(_consts[352])))
	if aNd != aNe {
		goto s8
	}
	aNg = m.Env.PyDict_SetItem(m, w, Qh, iZ)
	a = m.M
	Qi = aNg
s9:
	if 0 <= Qi {
		goto ta
	}
	ee = 0
	agr = ee
	ags = ee
	agt = ee
	agu = ee
	agv = ee
	agw = ee
	agx = ee
	agy = iZ
	agz = ee
	agA = ee
	goto f3
s8:
	aNh = m.Env.PyObject_SetItem(m, w, Qh, iZ)
	a = m.M
	Qi = aNh
	goto s9
ta:
	Qj = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < Qj {
		goto hl
	}
	Qk = Qj + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = Qk
	if Qk != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
hl:
	oD = m.G1
	aNi = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[353])))
	aNj = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[18])))
	aNk = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[1])))
	aNl = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[354])))
	gd = Fn10856(m, oD+856864, 2, aNi, 0, aNj, aNk, aNl)
	a = m.M
	if gd == 0 {
		c4 = 0
		af5 = c4
		af6 = c4
		af7 = c4
		af8 = c4
		af9 = c4
		aga = c4
		agb = c4
		agc = c4
		agd = c4
		age = c4
		goto f5
	}
	aNm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gd)
	a = m.M
	aNn = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(aNn)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(gd)+64)) = u8
	Ql = *(*int32)(unsafe.Add(a, uint32(u8)))
	if 1073741823 < Ql {
		goto tb
	}
	*(*int32)(unsafe.Add(a, uint32(u8))) = Ql + 1
tb:
	i0 = Fn10858(m, gd)
	a = m.M
	if i0 == 0 {
		ef = 0
		af5 = ef
		af6 = ef
		af7 = ef
		af8 = ef
		af9 = ef
		aga = ef
		agb = ef
		agc = gd
		agd = ef
		age = ef
		goto f5
	}
	Qm = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < Qm {
		goto hm
	}
	Qn = Qm + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = Qn
	if Qn != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
hm:
	aNo = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aNp = m.G23
	aNq = m.G1
	Qo = *(*int32)(unsafe.Add(a, uint32(aNq)+uint32(_consts[248])))
	if aNo != aNp {
		goto tc
	}
	aNr = m.Env.PyDict_SetItem(m, w, Qo, i0)
	a = m.M
	Qp = aNr
td:
	if 0 <= Qp {
		goto te
	}
	c5 = 0
	agf = c5
	agg = c5
	agh = c5
	agi = c5
	agj = c5
	agk = c5
	agl = c5
	agm = i0
	agn = c5
	ago = c5
	agp = c5
	goto f4
tc:
	aNs = m.Env.PyObject_SetItem(m, w, Qo, i0)
	a = m.M
	Qp = aNs
	goto td
te:
	Qq = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < Qq {
		goto hn
	}
	Qr = Qq + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = Qr
	if Qr != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
hn:
	oE = m.G1
	Qs = 0
	aNt = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[356])))
	aNu = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[18])))
	aNv = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[1])))
	aNw = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[357])))
	ge = Fn10856(m, oE+856880, Qs, aNt, Qs, aNu, aNv, aNw)
	a = m.M
	if ge == 0 {
		cu = 0
		afT = cu
		afU = cu
		afV = cu
		afW = cu
		afX = cu
		afY = cu
		afZ = cu
		af0 = cu
		af1 = cu
		af2 = cu
		af3 = cu
		goto f6
	}
	aNx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ge)
	a = m.M
	aNy = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aNz = m.G23
	aNA = m.G1
	Qt = *(*int32)(unsafe.Add(a, uint32(aNA)+uint32(_consts[236])))
	if aNy != aNz {
		goto tf
	}
	aNB = m.Env.PyDict_SetItem(m, w, Qt, ge)
	a = m.M
	Qu = aNB
tg:
	if 0 <= Qu {
		goto th
	}
	c6 = 0
	afT = c6
	afU = c6
	afV = c6
	afW = c6
	afX = c6
	afY = c6
	afZ = c6
	af0 = ge
	af1 = c6
	af2 = c6
	af3 = c6
	goto f6
tf:
	aNC = m.Env.PyObject_SetItem(m, w, Qt, ge)
	a = m.M
	Qu = aNC
	goto tg
th:
	Qv = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < Qv {
		goto ho
	}
	Qw = Qv + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = Qw
	if Qw != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
ho:
	oF = m.G1
	Qx = 0
	aND = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[358])))
	aNE = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[18])))
	aNF = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[1])))
	aNG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[359])))
	gf = Fn10856(m, oF+856896, Qx, aND, Qx, aNE, aNF, aNG)
	a = m.M
	if gf == 0 {
		cv = 0
		afH = cv
		afI = cv
		afJ = cv
		afK = cv
		afL = cv
		afM = cv
		afN = cv
		afO = cv
		afP = cv
		afQ = cv
		afR = cv
		goto f7
	}
	aNH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gf)
	a = m.M
	aNI = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aNJ = m.G23
	aNK = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(aNK)+uint32(_consts[251])))
	if aNI != aNJ {
		goto ti
	}
	aNL = m.Env.PyDict_SetItem(m, w, Qy, gf)
	a = m.M
	Qz = aNL
tj:
	if 0 <= Qz {
		goto tk
	}
	c7 = 0
	afH = c7
	afI = c7
	afJ = c7
	afK = c7
	afL = c7
	afM = c7
	afN = c7
	afO = gf
	afP = c7
	afQ = c7
	afR = c7
	goto f7
ti:
	aNM = m.Env.PyObject_SetItem(m, w, Qy, gf)
	a = m.M
	Qz = aNM
	goto tj
tk:
	QA = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < QA {
		goto hp
	}
	QB = QA + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = QB
	if QB != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
hp:
	oG = m.G1
	aNN = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[360])))
	QC = 0
	aNO = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[18])))
	aNP = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[1])))
	aNQ = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[361])))
	lx = Fn10856(m, oG+856912, 1, aNN, QC, aNO, aNP, aNQ)
	a = m.M
	if lx == QC {
		goto f9
	}
	aNR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aNS = m.G1
	aNT = *(*int32)(unsafe.Add(a, uint32(aNS)+uint32(_consts[196])))
	i1 = Fn10857(m, aNT, b+52, -2147483647)
	a = m.M
	QD = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < QD {
		goto hq
	}
	QE = QD + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = QE
	if QE != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
hq:
	if i1 == 0 {
		goto f9
	}
	aNU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aNV = m.G23
	aNW = m.G1
	QF = *(*int32)(unsafe.Add(a, uint32(aNW)+uint32(_consts[362])))
	if aNU != aNV {
		goto tl
	}
	aNX = m.Env.PyDict_SetItem(m, w, QF, i1)
	a = m.M
	QG = aNX
tm:
	if 0 <= QG {
		goto tn
	}
	c8 = 0
	afv = c8
	afw = c8
	afx = c8
	afy = c8
	afz = c8
	afA = c8
	afB = c8
	afC = i1
	afD = c8
	afE = c8
	afF = c8
	goto f8
tl:
	aNY = m.Env.PyObject_SetItem(m, w, QF, i1)
	a = m.M
	QG = aNY
	goto tm
tn:
	QH = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < QH {
		goto hr
	}
	QI = QH + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = QI
	if QI != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
hr:
	QJ = m.G1
	aNZ = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[4])))
	aN0 = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[336])))
	QK = 1608
	aN1 = m.G10
	i2 = Fn10855(m, aN1, aN0, aNZ, w)
	a = m.M
	if i2 == 0 {
		jL = QK
		jM = w
		goto t
	}
	aN2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i2)
	a = m.M
	QL = m.G1
	aN3 = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[1])))
	aN4 = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[336])))
	aN5 = m.Env.PyDict_SetItem(m, aN3, aN4, i2)
	a = m.M
	if !(0 <= aN5) {
		c9 = 0
		al8 = QK
		al9 = c9
		ama = c9
		amb = w
		amc = c9
		amd = c9
		ame = c9
		amf = c9
		amg = c9
		amh = i2
		ami = c9
		amj = c9
		amk = c9
		goto au
	}
	QM = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < QM {
		goto hs
	}
	QN = QM + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = QN
	if QN != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
hs:
	QO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < QO {
		goto ht
	}
	QP = QO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = QP
	if QP != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ht:
	aN6 = m.G1
	aN7 = *(*int32)(unsafe.Add(a, uint32(aN6)+uint32(_consts[336])))
	i3 = Fn10859(m, aN7)
	a = m.M
	if i3 == 0 {
		A = 1
		B = 1915
		goto b
	}
	aN8 = m.G1
	aN9 = *(*int32)(unsafe.Add(a, uint32(aN8)+uint32(_consts[88])))
	ly = Fn10859(m, aN9)
	a = m.M
	if ly != 0 {
		goto to
	}
	cw = 0
	va = cw
	vb = cw
	vc = i3
	vd = cw
	ve = cw
	vf = cw
	vg = cw
	vh = cw
	vi = cw
	vj = cw
	vk = cw
	vl = cw
hu:
	afi = va
	afj = vb
	afk = vc
	afl = vd
	afm = ve
	afn = vf
	afo = vg
	afp = vh
	afq = 0
	afr = vi
	afs = vj
	aft = vk
	afu = vl
	goto ga
tp:
	aOe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aOf = m.G23
	Rm = m.G1
	Rn = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[363])))
	Ro = *(*int32)(unsafe.Add(a, uint32(Rm)+uint32(_consts[49])))
	if aOe != aOf {
		goto tq
	}
	aOg = m.Env.PyDict_SetItem(m, d, Ro, Rn)
	a = m.M
	Rp = aOg
tr:
	Rq = 0
	if Rq <= Rp {
		goto ts
	}
	afg = 1919
	afh = Rq
	goto gb
to:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ly
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i3
	be = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if be == 0 {
		da = 0
		va = da
		vb = da
		vc = i3
		vd = da
		ve = da
		vf = da
		vg = da
		vh = da
		vi = ly
		vj = da
		vk = da
		vl = da
		goto hu
	}
	QQ = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < QQ {
		goto hv
	}
	QR = QQ + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = QR
	if QR != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
hv:
	QS = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < QS {
		goto hw
	}
	QT = QS + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = QT
	if QT != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
hw:
	QU = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < QU {
		goto tt
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = QU + 1
tt:
	ac = Fn10852(m, be)
	a = m.M
	if ac == 0 {
		QV = 0
		tb = 1915
		tc = QV
		td = be
		te = QV
		tf = be
		goto lm
	}
	QW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < QW {
		goto hx
	}
	QX = QW + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = QX
	if QX != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
hx:
	ae = Fn10853(m, ac)
	a = m.M
	if ae != 0 {
		goto tu
	}
	cx = 0
	Q9 = cx
	Ra = cx
	Rb = cx
	Rc = cx
	Rd = cx
	Re = cx
	Rf = cx
	Rg = cx
	Rh = cx
	Ri = cx
	Rj = cx
tv:
	e = 1915
	f = Q9
	g = Ra
	h = ac
	i = Rb
	j = be
	k = Rc
	l = Rd
	n = Re
	o = Rf
	p = 0
	q = Rg
	r = Rh
	s = Ri
	t = Rj
	goto a
hy:
	Rk = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Rk {
		goto hz
	}
	Rl = Rk + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Rl
	if Rl != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
hz:
	af = m.Env.PyList_New(m, int32(0))
	a = m.M
	if af != 0 {
		goto tp
	}
	eh = 0
	va = eh
	vb = eh
	vc = ac
	vd = eh
	ve = eh
	vf = eh
	vg = eh
	vh = eh
	vi = ae
	vj = d
	vk = eh
	vl = eh
	goto hu
tu:
	u9 = m.G1
	QY = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[364])))
	aOa = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[18])))
	aOb = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[365])))
	d = Fn10854(m, ae, ac, QY, QY, aOa, aOb)
	a = m.M
	if d != 0 {
		goto tw
	}
	db = 0
	QZ = db
	Q0 = db
	Q1 = db
	Q2 = db
	Q3 = db
	Q4 = db
	Q5 = db
	Q6 = db
	Q7 = db
	Q8 = db
tx:
	Q9 = QZ
	Ra = Q0
	Rb = Q1
	Rc = Q2
	Rd = Q3
	Re = Q4
	Rf = Q5
	Rg = ae
	Rh = Q6
	Ri = Q7
	Rj = Q8
	goto tv
tw:
	if ac == be {
		goto hy
	}
	aOc = m.G1
	aOd = m.Env.PyDict_SetItemString(m, d, aOc+79663, be)
	a = m.M
	if 0 <= aOd {
		goto hy
	}
	eg = 0
	QZ = eg
	Q0 = eg
	Q1 = eg
	Q2 = eg
	Q3 = eg
	Q4 = eg
	Q5 = eg
	Q6 = d
	Q7 = eg
	Q8 = eg
	goto tx
tq:
	aOh = m.Env.PyObject_SetItem(m, d, Ro, Rn)
	a = m.M
	Rp = aOh
	goto tr
ts:
	oH = m.G1
	Rr = 0
	aOi = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[366])))
	aOj = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[18])))
	aOk = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[1])))
	aOl = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[367])))
	gg = Fn10856(m, oH+856928, Rr, aOi, Rr, aOj, aOk, aOl)
	a = m.M
	if gg == 0 {
		dc = 0
		ae6 = dc
		ae7 = dc
		ae8 = dc
		ae9 = dc
		afa = dc
		afb = dc
		afc = dc
		afd = dc
		afe = dc
		aff = dc
		goto gc
	}
	aOm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gg)
	a = m.M
	aOn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aOo = m.G23
	aOp = m.G1
	Rs = *(*int32)(unsafe.Add(a, uint32(aOp)+uint32(_consts[257])))
	if aOn != aOo {
		goto ty
	}
	aOq = m.Env.PyDict_SetItem(m, d, Rs, gg)
	a = m.M
	Rt = aOq
tz:
	if 0 <= Rt {
		goto tA
	}
	ei = 0
	ae6 = ei
	ae7 = ei
	ae8 = ei
	ae9 = ei
	afa = ei
	afb = ei
	afc = ei
	afd = gg
	afe = ei
	aff = ei
	goto gc
ty:
	aOr = m.Env.PyObject_SetItem(m, d, Rs, gg)
	a = m.M
	Rt = aOr
	goto tz
tA:
	Ru = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < Ru {
		goto hA
	}
	Rv = Ru + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = Rv
	if Rv != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
hA:
	oI = m.G1
	Rw = 0
	aOs = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[368])))
	aOt = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[18])))
	aOu = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[1])))
	aOv = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[369])))
	ej = Fn10856(m, oI+856944, Rw, aOs, Rw, aOt, aOu, aOv)
	a = m.M
	if ej == 0 {
		dd = 0
		aeW = dd
		aeX = dd
		aeY = dd
		aeZ = dd
		ae0 = dd
		ae1 = dd
		ae2 = dd
		ae3 = dd
		ae4 = dd
		ae5 = dd
		goto gd
	}
	aOw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ej)
	a = m.M
	aOx = m.Env.PyList_Append(m, af, ej)
	a = m.M
	aOy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aOz = m.G23
	aOA = m.G1
	Rx = *(*int32)(unsafe.Add(a, uint32(aOA)+uint32(_consts[236])))
	if aOy != aOz {
		goto tB
	}
	aOB = m.Env.PyDict_SetItem(m, d, Rx, ej)
	a = m.M
	Ry = aOB
tC:
	if 0 <= Ry {
		goto tD
	}
	ek = 0
	aeW = ek
	aeX = ek
	aeY = ek
	aeZ = ek
	ae0 = ek
	ae1 = ek
	ae2 = ek
	ae3 = ej
	ae4 = ek
	ae5 = ek
	goto gd
tB:
	aOC = m.Env.PyObject_SetItem(m, d, Rx, ej)
	a = m.M
	Ry = aOC
	goto tC
tD:
	Rz = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < Rz {
		goto hB
	}
	RA = Rz + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = RA
	if RA != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
hB:
	oJ = m.G1
	RB = 0
	aOD = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[370])))
	aOE = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[18])))
	aOF = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[1])))
	aOG = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[371])))
	el = Fn10856(m, oJ+856960, RB, aOD, RB, aOE, aOF, aOG)
	a = m.M
	if el == 0 {
		de = 0
		aeM = de
		aeN = de
		aeO = de
		aeP = de
		aeQ = de
		aeR = de
		aeS = de
		aeT = de
		aeU = de
		aeV = de
		goto ge
	}
	aOH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, el)
	a = m.M
	aOI = m.Env.PyList_Append(m, af, el)
	a = m.M
	aOJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aOK = m.G23
	aOL = m.G1
	RC = *(*int32)(unsafe.Add(a, uint32(aOL)+uint32(_consts[251])))
	if aOJ != aOK {
		goto tE
	}
	aOM = m.Env.PyDict_SetItem(m, d, RC, el)
	a = m.M
	RD = aOM
tF:
	if 0 <= RD {
		goto tG
	}
	em = 0
	aeM = em
	aeN = em
	aeO = em
	aeP = em
	aeQ = em
	aeR = em
	aeS = em
	aeT = el
	aeU = em
	aeV = em
	goto ge
tE:
	aON = m.Env.PyObject_SetItem(m, d, RC, el)
	a = m.M
	RD = aON
	goto tF
tG:
	RE = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < RE {
		goto hC
	}
	RF = RE + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = RF
	if RF != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
hC:
	oK = m.G1
	RG = 0
	aOO = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[372])))
	aOP = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[18])))
	aOQ = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[1])))
	aOR = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[373])))
	gh = Fn10856(m, oK+856976, RG, aOO, RG, aOP, aOQ, aOR)
	a = m.M
	if gh == 0 {
		df = 0
		aeC = df
		aeD = df
		aeE = df
		aeF = df
		aeG = df
		aeH = df
		aeI = df
		aeJ = df
		aeK = df
		aeL = df
		goto gf
	}
	aOS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gh)
	a = m.M
	aOT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aOU = m.G23
	aOV = m.G1
	RH = *(*int32)(unsafe.Add(a, uint32(aOV)+uint32(_consts[374])))
	if aOT != aOU {
		goto tH
	}
	aOW = m.Env.PyDict_SetItem(m, d, RH, gh)
	a = m.M
	RI = aOW
tI:
	if 0 <= RI {
		goto tJ
	}
	en = 0
	aeC = en
	aeD = en
	aeE = en
	aeF = en
	aeG = en
	aeH = en
	aeI = en
	aeJ = gh
	aeK = en
	aeL = en
	goto gf
tH:
	aOX = m.Env.PyObject_SetItem(m, d, RH, gh)
	a = m.M
	RI = aOX
	goto tI
tJ:
	RJ = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < RJ {
		goto hD
	}
	RK = RJ + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = RK
	if RK != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
hD:
	oL = m.G1
	RL = 0
	aOY = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[375])))
	aOZ = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[18])))
	aO0 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[1])))
	aO1 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[376])))
	eo = Fn10856(m, oL+856992, RL, aOY, RL, aOZ, aO0, aO1)
	a = m.M
	if eo == 0 {
		dg = 0
		aes = dg
		aet = dg
		aeu = dg
		aev = dg
		aew = dg
		aex = dg
		aey = dg
		aez = dg
		aeA = dg
		aeB = dg
		goto gg
	}
	aO2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
	a = m.M
	aO3 = m.Env.PyList_Append(m, af, eo)
	a = m.M
	aO4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO5 = m.G23
	aO6 = m.G1
	RM = *(*int32)(unsafe.Add(a, uint32(aO6)+uint32(_consts[110])))
	if aO4 != aO5 {
		goto tK
	}
	aO7 = m.Env.PyDict_SetItem(m, d, RM, eo)
	a = m.M
	RN = aO7
tL:
	if 0 <= RN {
		goto tM
	}
	ep = 0
	aes = ep
	aet = ep
	aeu = ep
	aev = ep
	aew = ep
	aex = ep
	aey = ep
	aez = eo
	aeA = ep
	aeB = ep
	goto gg
tK:
	aO8 = m.Env.PyObject_SetItem(m, d, RM, eo)
	a = m.M
	RN = aO8
	goto tL
tM:
	RO = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < RO {
		goto hE
	}
	RP = RO + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = RP
	if RP != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
hE:
	oM = m.G1
	RQ = 0
	aO9 = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[377])))
	aPa = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[18])))
	aPb = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[1])))
	aPc = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[378])))
	gi = Fn10856(m, oM+857008, RQ, aO9, RQ, aPa, aPb, aPc)
	a = m.M
	if gi == 0 {
		dh = 0
		aei = dh
		aej = dh
		aek = dh
		ael = dh
		aem = dh
		aen = dh
		aeo = dh
		aep = dh
		aeq = dh
		aer = dh
		goto gh
	}
	aPd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gi)
	a = m.M
	aPe = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aPf = m.G23
	aPg = m.G1
	RR = *(*int32)(unsafe.Add(a, uint32(aPg)+uint32(_consts[113])))
	if aPe != aPf {
		goto tN
	}
	aPh = m.Env.PyDict_SetItem(m, d, RR, gi)
	a = m.M
	RS = aPh
tO:
	if 0 <= RS {
		goto tP
	}
	eq = 0
	aei = eq
	aej = eq
	aek = eq
	ael = eq
	aem = eq
	aen = eq
	aeo = eq
	aep = gi
	aeq = eq
	aer = eq
	goto gh
tN:
	aPi = m.Env.PyObject_SetItem(m, d, RR, gi)
	a = m.M
	RS = aPi
	goto tO
tP:
	RT = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < RT {
		goto hF
	}
	RU = RT + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = RU
	if RU != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
hF:
	oN = m.G1
	RV = 0
	aPj = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[379])))
	aPk = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[18])))
	aPl = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[1])))
	aPm = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[380])))
	er = Fn10856(m, oN+857024, RV, aPj, RV, aPk, aPl, aPm)
	a = m.M
	if er == 0 {
		di = 0
		ad8 = di
		ad9 = di
		aea = di
		aeb = di
		aec = di
		aed = di
		aee = di
		aef = di
		aeg = di
		aeh = di
		goto gi
	}
	aPn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, er)
	a = m.M
	aPo = m.Env.PyList_Append(m, af, er)
	a = m.M
	aPp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aPq = m.G23
	aPr = m.G1
	RW = *(*int32)(unsafe.Add(a, uint32(aPr)+uint32(_consts[95])))
	if aPp != aPq {
		goto tQ
	}
	aPs = m.Env.PyDict_SetItem(m, d, RW, er)
	a = m.M
	RX = aPs
tR:
	if 0 <= RX {
		goto tS
	}
	es = 0
	ad8 = es
	ad9 = es
	aea = es
	aeb = es
	aec = es
	aed = es
	aee = es
	aef = er
	aeg = es
	aeh = es
	goto gi
tQ:
	aPt = m.Env.PyObject_SetItem(m, d, RW, er)
	a = m.M
	RX = aPt
	goto tR
tS:
	RY = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < RY {
		goto hG
	}
	RZ = RY + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = RZ
	if RZ != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
hG:
	oO = m.G1
	R0 = 0
	aPu = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[381])))
	aPv = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[18])))
	aPw = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[1])))
	aPx = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[382])))
	gj = Fn10856(m, oO+857040, R0, aPu, R0, aPv, aPw, aPx)
	a = m.M
	if gj == 0 {
		dj = 0
		adY = dj
		adZ = dj
		ad0 = dj
		ad1 = dj
		ad2 = dj
		ad3 = dj
		ad4 = dj
		ad5 = dj
		ad6 = dj
		ad7 = dj
		goto gj
	}
	aPy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gj)
	a = m.M
	aPz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aPA = m.G23
	aPB = m.G1
	R1 = *(*int32)(unsafe.Add(a, uint32(aPB)+uint32(_consts[86])))
	if aPz != aPA {
		goto tT
	}
	aPC = m.Env.PyDict_SetItem(m, d, R1, gj)
	a = m.M
	R2 = aPC
tU:
	if 0 <= R2 {
		goto tV
	}
	et = 0
	adY = et
	adZ = et
	ad0 = et
	ad1 = et
	ad2 = et
	ad3 = et
	ad4 = et
	ad5 = gj
	ad6 = et
	ad7 = et
	goto gj
tT:
	aPD = m.Env.PyObject_SetItem(m, d, R1, gj)
	a = m.M
	R2 = aPD
	goto tU
tV:
	R3 = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < R3 {
		goto hH
	}
	R4 = R3 + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = R4
	if R4 != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
hH:
	oP = m.G1
	vm = 0
	aPE = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[383])))
	aPF = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[18])))
	aPG = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[1])))
	aPH = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[384])))
	lz = Fn10856(m, oP+857056, vm, aPE, vm, aPF, aPG, aPH)
	a = m.M
	if lz == vm {
		goto gl
	}
	aPI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aPJ = m.G1
	aPK = *(*int32)(unsafe.Add(a, uint32(aPJ)+uint32(_consts[52])))
	i4 = Fn10857(m, aPK, b+52, -2147483647)
	a = m.M
	R5 = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < R5 {
		goto hI
	}
	R6 = R5 + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = R6
	if R6 != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
hI:
	if i4 == 0 {
		goto gl
	}
	aPL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aPM = m.G23
	aPN = m.G1
	R7 = *(*int32)(unsafe.Add(a, uint32(aPN)+uint32(_consts[385])))
	if aPL != aPM {
		goto tW
	}
	aPO = m.Env.PyDict_SetItem(m, d, R7, i4)
	a = m.M
	R8 = aPO
tX:
	if 0 <= R8 {
		goto tY
	}
	eu = 0
	adO = eu
	adP = eu
	adQ = eu
	adR = eu
	adS = eu
	adT = eu
	adU = eu
	adV = i4
	adW = eu
	adX = eu
	goto gk
tW:
	aPP = m.Env.PyObject_SetItem(m, d, R7, i4)
	a = m.M
	R8 = aPP
	goto tX
tY:
	R9 = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < R9 {
		goto hJ
	}
	Sa = R9 + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = Sa
	if Sa != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
hJ:
	oQ = m.G1
	vn = 0
	aPQ = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[386])))
	aPR = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[18])))
	aPS = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[1])))
	aPT = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[387])))
	lA = Fn10856(m, oQ+857072, vn, aPQ, vn, aPR, aPS, aPT)
	a = m.M
	if lA == vn {
		goto gn
	}
	aPU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aPV = m.G1
	aPW = *(*int32)(unsafe.Add(a, uint32(aPV)+uint32(_consts[52])))
	i5 = Fn10857(m, aPW, b+52, -2147483647)
	a = m.M
	Sb = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < Sb {
		goto hK
	}
	Sc = Sb + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = Sc
	if Sc != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
hK:
	if i5 == 0 {
		goto gn
	}
	aPX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aPY = m.G23
	aPZ = m.G1
	Sd = *(*int32)(unsafe.Add(a, uint32(aPZ)+uint32(_consts[260])))
	if aPX != aPY {
		goto tZ
	}
	aP0 = m.Env.PyDict_SetItem(m, d, Sd, i5)
	a = m.M
	Se = aP0
t0:
	if 0 <= Se {
		goto t1
	}
	ev = 0
	adE = ev
	adF = ev
	adG = ev
	adH = ev
	adI = ev
	adJ = ev
	adK = ev
	adL = i5
	adM = ev
	adN = ev
	goto gm
tZ:
	aP1 = m.Env.PyObject_SetItem(m, d, Sd, i5)
	a = m.M
	Se = aP1
	goto t0
t1:
	Sf = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < Sf {
		goto hL
	}
	Sg = Sf + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = Sg
	if Sg != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
hL:
	oR = m.G1
	vo = 0
	aP2 = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[388])))
	aP3 = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[18])))
	aP4 = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[1])))
	aP5 = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[389])))
	lB = Fn10856(m, oR+857088, vo, aP2, vo, aP3, aP4, aP5)
	a = m.M
	if lB == vo {
		goto gq
	}
	aP6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aP7 = m.G1
	aP8 = *(*int32)(unsafe.Add(a, uint32(aP7)+uint32(_consts[52])))
	i6 = Fn10857(m, aP8, b+52, -2147483647)
	a = m.M
	Sh = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < Sh {
		goto hM
	}
	Si = Sh + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = Si
	if Si != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
hM:
	if i6 == 0 {
		goto gq
	}
	aP9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQa = m.G23
	aQb = m.G1
	Sj = *(*int32)(unsafe.Add(a, uint32(aQb)+uint32(_consts[193])))
	if aP9 != aQa {
		goto t2
	}
	aQc = m.Env.PyDict_SetItem(m, d, Sj, i6)
	a = m.M
	Sk = aQc
t3:
	if 0 <= Sk {
		goto t4
	}
	ew = 0
	adu = ew
	adv = ew
	adw = ew
	adx = ew
	ady = ew
	adz = ew
	adA = ew
	adB = i6
	adC = ew
	adD = ew
	goto gp
t2:
	aQd = m.Env.PyObject_SetItem(m, d, Sj, i6)
	a = m.M
	Sk = aQd
	goto t3
t4:
	Sl = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < Sl {
		goto hN
	}
	Sm = Sl + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = Sm
	if Sm != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
hN:
	oS = m.G1
	vp = 0
	aQe = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[390])))
	aQf = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[18])))
	aQg = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[1])))
	aQh = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[391])))
	lC = Fn10856(m, oS+857104, vp, aQe, vp, aQf, aQg, aQh)
	a = m.M
	if lC == vp {
		goto gs
	}
	aQi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aQj = m.G1
	aQk = *(*int32)(unsafe.Add(a, uint32(aQj)+uint32(_consts[52])))
	i7 = Fn10857(m, aQk, b+52, -2147483647)
	a = m.M
	Sn = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < Sn {
		goto hO
	}
	So = Sn + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = So
	if So != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
hO:
	if i7 == 0 {
		goto gs
	}
	aQl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQm = m.G23
	aQn = m.G1
	Sp = *(*int32)(unsafe.Add(a, uint32(aQn)+uint32(_consts[206])))
	if aQl != aQm {
		goto t5
	}
	aQo = m.Env.PyDict_SetItem(m, d, Sp, i7)
	a = m.M
	Sq = aQo
t6:
	if 0 <= Sq {
		goto t7
	}
	ex = 0
	adk = ex
	adl = ex
	adm = ex
	adn = ex
	ado = ex
	adp = ex
	adq = ex
	adr = i7
	ads = ex
	adt = ex
	goto gr
t5:
	aQp = m.Env.PyObject_SetItem(m, d, Sp, i7)
	a = m.M
	Sq = aQp
	goto t6
t7:
	Sr = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < Sr {
		goto hP
	}
	Ss = Sr + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = Ss
	if Ss != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
hP:
	oT = m.G1
	vq = 0
	aQq = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[392])))
	aQr = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[18])))
	aQs = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[1])))
	aQt = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[393])))
	lD = Fn10856(m, oT+857120, vq, aQq, vq, aQr, aQs, aQt)
	a = m.M
	if lD == vq {
		goto gu
	}
	aQu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aQv = m.G1
	aQw = *(*int32)(unsafe.Add(a, uint32(aQv)+uint32(_consts[52])))
	i8 = Fn10857(m, aQw, b+52, -2147483647)
	a = m.M
	St = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < St {
		goto hQ
	}
	Su = St + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = Su
	if Su != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
hQ:
	if i8 == 0 {
		goto gu
	}
	aQx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQy = m.G23
	aQz = m.G1
	Sv = *(*int32)(unsafe.Add(a, uint32(aQz)+uint32(_consts[209])))
	if aQx != aQy {
		goto t8
	}
	aQA = m.Env.PyDict_SetItem(m, d, Sv, i8)
	a = m.M
	Sw = aQA
t9:
	if 0 <= Sw {
		goto ua
	}
	ey = 0
	ada = ey
	adb = ey
	adc = ey
	add = ey
	ade = ey
	adf = ey
	adg = ey
	adh = i8
	adi = ey
	adj = ey
	goto gt
t8:
	aQB = m.Env.PyObject_SetItem(m, d, Sv, i8)
	a = m.M
	Sw = aQB
	goto t9
ua:
	Sx = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < Sx {
		goto hR
	}
	Sy = Sx + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = Sy
	if Sy != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
hR:
	oU = m.G1
	vr = 0
	aQC = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[394])))
	aQD = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[18])))
	aQE = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[1])))
	aQF = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[395])))
	lE = Fn10856(m, oU+857136, vr, aQC, vr, aQD, aQE, aQF)
	a = m.M
	if lE == vr {
		goto gw
	}
	aQG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aQH = m.G1
	aQI = *(*int32)(unsafe.Add(a, uint32(aQH)+uint32(_consts[52])))
	i9 = Fn10857(m, aQI, b+52, -2147483647)
	a = m.M
	Sz = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < Sz {
		goto hS
	}
	SA = Sz + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = SA
	if SA != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
hS:
	if i9 == 0 {
		goto gw
	}
	aQJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQK = m.G23
	aQL = m.G1
	SB = *(*int32)(unsafe.Add(a, uint32(aQL)+uint32(_consts[396])))
	if aQJ != aQK {
		goto ub
	}
	aQM = m.Env.PyDict_SetItem(m, d, SB, i9)
	a = m.M
	SC = aQM
uc:
	if 0 <= SC {
		goto ud
	}
	ez = 0
	ac0 = ez
	ac1 = ez
	ac2 = ez
	ac3 = ez
	ac4 = ez
	ac5 = ez
	ac6 = ez
	ac7 = i9
	ac8 = ez
	ac9 = ez
	goto gv
ub:
	aQN = m.Env.PyObject_SetItem(m, d, SB, i9)
	a = m.M
	SC = aQN
	goto uc
ud:
	SD = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < SD {
		goto hT
	}
	SE = SD + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = SE
	if SE != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
hT:
	vs = 2093
	aQO = m.G1
	aQP = *(*int32)(unsafe.Add(a, uint32(aQO)+uint32(_consts[12])))
	gk = Fn10859(m, aQP)
	a = m.M
	if gk == 0 {
		goto gx
	}
	aQQ = m.G1
	SF = *(*int32)(unsafe.Add(a, uint32(aQQ)+uint32(_consts[263])))
	aQR = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	SG = *(*int32)(unsafe.Add(a, uint32(aQR)+72))
	if SG == 0 {
		goto ue
	}
	aQS = m.T0[SG].(func(*base.Module, int32, int32) int32)(m, gk, SF)
	a = m.M
	lF = aQS
uf:
	if lF != 0 {
		goto ug
	}
	vt = 0
	wC = vs
	wD = vt
	wE = vt
	wF = vt
	wG = gk
	goto ad
ue:
	aQT = m.Env.PyObject_GetAttr(m, gk, SF)
	a = m.M
	lF = aQT
	goto uf
ug:
	SH = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < SH {
		goto hU
	}
	SI = SH + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = SI
	if SI != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
hU:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	lG = Fn10857(m, lF, b+52, -2147483648)
	a = m.M
	SJ = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < SJ {
		goto hV
	}
	SK = SJ + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = SK
	if SK != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
hV:
	if lG == 0 {
		goto gx
	}
	oV = m.G1
	SL = 0
	aQU = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[397])))
	aQV = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[18])))
	aQW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[1])))
	aQX = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[398])))
	lH = Fn10856(m, oV+857152, SL, aQU, SL, aQV, aQW, aQX)
	a = m.M
	if lH == 0 {
		sy = 0
		acL = sy
		acM = sy
		acN = lG
		acO = sy
		acP = sy
		goto gz
	}
	aQY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	oW = Fn10857(m, lG, b+52, -2147483647)
	a = m.M
	SM = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < SM {
		goto hW
	}
	SN = SM + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = SN
	if SN != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
hW:
	SO = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < SO {
		goto hX
	}
	SP = SO + -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = SP
	if SP != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
hX:
	if oW == 0 {
		afg = vs
		afh = 0
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aQZ = m.G1
	aQ0 = *(*int32)(unsafe.Add(a, uint32(aQZ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oW
	ja = Fn10857(m, aQ0, b+52, -2147483647)
	a = m.M
	SQ = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < SQ {
		goto hY
	}
	SR = SQ + -1
	*(*int32)(unsafe.Add(a, uint32(oW))) = SR
	if SR != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, oW)
	a = m.M
hY:
	if ja == 0 {
		oX = 0
		acL = oX
		acM = oX
		acN = oX
		acO = oX
		acP = oX
		goto gz
	}
	aQ1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ2 = m.G23
	aQ3 = m.G1
	SS = *(*int32)(unsafe.Add(a, uint32(aQ3)+uint32(_consts[212])))
	if aQ1 != aQ2 {
		goto uh
	}
	aQ4 = m.Env.PyDict_SetItem(m, d, SS, ja)
	a = m.M
	ST = aQ4
ui:
	if 0 <= ST {
		goto uj
	}
	eA = 0
	acQ = eA
	acR = eA
	acS = eA
	acT = eA
	acU = eA
	acV = eA
	acW = eA
	acX = ja
	acY = eA
	acZ = eA
	goto gy
uh:
	aQ5 = m.Env.PyObject_SetItem(m, d, SS, ja)
	a = m.M
	ST = aQ5
	goto ui
uj:
	SU = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < SU {
		goto hZ
	}
	SV = SU + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = SV
	if SV != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
hZ:
	oY = m.G1
	vu = 0
	aQ6 = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[399])))
	aQ7 = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[18])))
	aQ8 = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[1])))
	aQ9 = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[400])))
	lI = Fn10856(m, oY+857168, vu, aQ6, vu, aQ7, aQ8, aQ9)
	a = m.M
	if lI == vu {
		goto gB
	}
	aRa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aRb = m.G1
	aRc = *(*int32)(unsafe.Add(a, uint32(aRb)+uint32(_consts[52])))
	jb = Fn10857(m, aRc, b+52, -2147483647)
	a = m.M
	SW = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < SW {
		goto h0
	}
	SX = SW + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = SX
	if SX != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
h0:
	if jb == 0 {
		goto gB
	}
	aRd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aRe = m.G23
	aRf = m.G1
	SY = *(*int32)(unsafe.Add(a, uint32(aRf)+uint32(_consts[215])))
	if aRd != aRe {
		goto uk
	}
	aRg = m.Env.PyDict_SetItem(m, d, SY, jb)
	a = m.M
	SZ = aRg
ul:
	if 0 <= SZ {
		goto um
	}
	eB = 0
	acB = eB
	acC = eB
	acD = eB
	acE = eB
	acF = eB
	acG = eB
	acH = eB
	acI = jb
	acJ = eB
	acK = eB
	goto gA
uk:
	aRh = m.Env.PyObject_SetItem(m, d, SY, jb)
	a = m.M
	SZ = aRh
	goto ul
um:
	S0 = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < S0 {
		goto h1
	}
	S1 = S0 + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = S1
	if S1 != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
h1:
	oZ = m.G1
	vv = 0
	aRi = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[401])))
	aRj = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[18])))
	aRk = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[1])))
	aRl = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[402])))
	lJ = Fn10856(m, oZ+857184, vv, aRi, vv, aRj, aRk, aRl)
	a = m.M
	if lJ == vv {
		goto gD
	}
	aRm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aRn = m.G1
	aRo = *(*int32)(unsafe.Add(a, uint32(aRn)+uint32(_consts[52])))
	jc = Fn10857(m, aRo, b+52, -2147483647)
	a = m.M
	S2 = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < S2 {
		goto h2
	}
	S3 = S2 + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = S3
	if S3 != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
h2:
	if jc == 0 {
		goto gD
	}
	aRp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aRq = m.G23
	aRr = m.G1
	S4 = *(*int32)(unsafe.Add(a, uint32(aRr)+uint32(_consts[218])))
	if aRp != aRq {
		goto un
	}
	aRs = m.Env.PyDict_SetItem(m, d, S4, jc)
	a = m.M
	S5 = aRs
uo:
	if 0 <= S5 {
		goto up
	}
	eC = 0
	acr = eC
	acs = eC
	act = eC
	acu = eC
	acv = eC
	acw = eC
	acx = eC
	acy = jc
	acz = eC
	acA = eC
	goto gC
un:
	aRt = m.Env.PyObject_SetItem(m, d, S4, jc)
	a = m.M
	S5 = aRt
	goto uo
up:
	S6 = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < S6 {
		goto h3
	}
	S7 = S6 + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = S7
	if S7 != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
h3:
	o0 = m.G1
	vw = 0
	aRu = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[403])))
	aRv = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[18])))
	aRw = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[1])))
	aRx = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[404])))
	lK = Fn10856(m, o0+857200, vw, aRu, vw, aRv, aRw, aRx)
	a = m.M
	if lK == vw {
		goto gF
	}
	aRy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aRz = m.G1
	aRA = *(*int32)(unsafe.Add(a, uint32(aRz)+uint32(_consts[52])))
	jd = Fn10857(m, aRA, b+52, -2147483647)
	a = m.M
	S8 = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < S8 {
		goto h4
	}
	S9 = S8 + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = S9
	if S9 != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
h4:
	if jd == 0 {
		goto gF
	}
	aRB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aRC = m.G23
	aRD = m.G1
	Ta = *(*int32)(unsafe.Add(a, uint32(aRD)+uint32(_consts[221])))
	if aRB != aRC {
		goto uq
	}
	aRE = m.Env.PyDict_SetItem(m, d, Ta, jd)
	a = m.M
	Tb = aRE
ur:
	if 0 <= Tb {
		goto us
	}
	eD = 0
	ach = eD
	aci = eD
	acj = eD
	ack = eD
	acl = eD
	acm = eD
	acn = eD
	aco = jd
	acp = eD
	acq = eD
	goto gE
uq:
	aRF = m.Env.PyObject_SetItem(m, d, Ta, jd)
	a = m.M
	Tb = aRF
	goto ur
us:
	Tc = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < Tc {
		goto h5
	}
	Td = Tc + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = Td
	if Td != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
h5:
	o1 = m.G1
	vx = 0
	aRG = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[405])))
	aRH = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[18])))
	aRI = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[1])))
	aRJ = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[406])))
	lL = Fn10856(m, o1+857216, vx, aRG, vx, aRH, aRI, aRJ)
	a = m.M
	if lL == vx {
		goto gH
	}
	aRK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aRL = m.G1
	aRM = *(*int32)(unsafe.Add(a, uint32(aRL)+uint32(_consts[52])))
	je = Fn10857(m, aRM, b+52, -2147483647)
	a = m.M
	Te = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < Te {
		goto h6
	}
	Tf = Te + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = Tf
	if Tf != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
h6:
	if je == 0 {
		goto gH
	}
	aRN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aRO = m.G23
	aRP = m.G1
	Tg = *(*int32)(unsafe.Add(a, uint32(aRP)+uint32(_consts[407])))
	if aRN != aRO {
		goto ut
	}
	aRQ = m.Env.PyDict_SetItem(m, d, Tg, je)
	a = m.M
	Th = aRQ
uu:
	if 0 <= Th {
		goto uv
	}
	eE = 0
	ab7 = eE
	ab8 = eE
	ab9 = eE
	aca = eE
	acb = eE
	acc = eE
	acd = eE
	ace = je
	acf = eE
	acg = eE
	goto gG
ut:
	aRR = m.Env.PyObject_SetItem(m, d, Tg, je)
	a = m.M
	Th = aRR
	goto uu
uv:
	Ti = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < Ti {
		goto h7
	}
	Tj = Ti + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = Tj
	if Tj != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
h7:
	o2 = m.G1
	vy = 0
	aRS = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[408])))
	aRT = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[18])))
	aRU = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[1])))
	aRV = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[409])))
	lM = Fn10856(m, o2+857232, vy, aRS, vy, aRT, aRU, aRV)
	a = m.M
	if lM == vy {
		goto gJ
	}
	aRW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aRX = m.G1
	aRY = *(*int32)(unsafe.Add(a, uint32(aRX)+uint32(_consts[52])))
	jf = Fn10857(m, aRY, b+52, -2147483647)
	a = m.M
	Tk = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < Tk {
		goto h8
	}
	Tl = Tk + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = Tl
	if Tl != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
h8:
	if jf == 0 {
		goto gJ
	}
	aRZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR0 = m.G23
	aR1 = m.G1
	Tm = *(*int32)(unsafe.Add(a, uint32(aR1)+uint32(_consts[410])))
	if aRZ != aR0 {
		goto uw
	}
	aR2 = m.Env.PyDict_SetItem(m, d, Tm, jf)
	a = m.M
	Tn = aR2
ux:
	if 0 <= Tn {
		goto uy
	}
	eF = 0
	abX = eF
	abY = eF
	abZ = eF
	ab0 = eF
	ab1 = eF
	ab2 = eF
	ab3 = eF
	ab4 = jf
	ab5 = eF
	ab6 = eF
	goto gI
uw:
	aR3 = m.Env.PyObject_SetItem(m, d, Tm, jf)
	a = m.M
	Tn = aR3
	goto ux
uy:
	To = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < To {
		goto h9
	}
	Tp = To + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = Tp
	if Tp != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
h9:
	o3 = m.G1
	vz = 0
	aR4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[411])))
	aR5 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[18])))
	aR6 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[1])))
	aR7 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[412])))
	lN = Fn10856(m, o3+857248, vz, aR4, vz, aR5, aR6, aR7)
	a = m.M
	if lN == vz {
		goto gL
	}
	aR8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aR9 = m.G1
	aSa = *(*int32)(unsafe.Add(a, uint32(aR9)+uint32(_consts[52])))
	jg = Fn10857(m, aSa, b+52, -2147483647)
	a = m.M
	Tq = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < Tq {
		goto ia
	}
	Tr = Tq + -1
	*(*int32)(unsafe.Add(a, uint32(lN))) = Tr
	if Tr != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, lN)
	a = m.M
ia:
	if jg == 0 {
		goto gL
	}
	aSb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aSc = m.G23
	aSd = m.G1
	Ts = *(*int32)(unsafe.Add(a, uint32(aSd)+uint32(_consts[413])))
	if aSb != aSc {
		goto uz
	}
	aSe = m.Env.PyDict_SetItem(m, d, Ts, jg)
	a = m.M
	Tt = aSe
uA:
	if 0 <= Tt {
		goto uB
	}
	eG = 0
	abN = eG
	abO = eG
	abP = eG
	abQ = eG
	abR = eG
	abS = eG
	abT = eG
	abU = jg
	abV = eG
	abW = eG
	goto gK
uz:
	aSf = m.Env.PyObject_SetItem(m, d, Ts, jg)
	a = m.M
	Tt = aSf
	goto uA
uB:
	Tu = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < Tu {
		goto ib
	}
	Tv = Tu + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = Tv
	if Tv != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
ib:
	aSg = m.G1
	aSh = *(*int32)(unsafe.Add(a, uint32(aSg)+uint32(_consts[364])))
	gl = Fn10855(m, ae, aSh, ac, d)
	a = m.M
	if gl == 0 {
		dk = 0
		e = 1915
		f = dk
		g = dk
		h = ac
		i = dk
		j = af
		k = dk
		l = dk
		n = dk
		o = dk
		p = dk
		q = ae
		r = d
		s = dk
		t = dk
		goto a
	}
	aSi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gl)
	a = m.M
	Fn10860(m, af, gl)
	a = m.M
	Tw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Tw {
		goto ic
	}
	Tx = Tw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = Tx
	if Tx != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ic:
	Ty = m.G1
	aSj = *(*int32)(unsafe.Add(a, uint32(Ty)+uint32(_consts[1])))
	aSk = *(*int32)(unsafe.Add(a, uint32(Ty)+uint32(_consts[364])))
	aSl = m.Env.PyDict_SetItem(m, aSj, aSk, gl)
	a = m.M
	if !(0 <= aSl) {
		eH = 0
		afi = eH
		afj = eH
		afk = ac
		afl = eH
		afm = eH
		afn = eH
		afo = eH
		afp = eH
		afq = gl
		afr = ae
		afs = d
		aft = eH
		afu = eH
		goto ga
	}
	Tz = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < Tz {
		goto id
	}
	TA = Tz + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = TA
	if TA != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
id:
	TB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < TB {
		goto ie
	}
	TC = TB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = TC
	if TC != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ie:
	TD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < TD {
		goto ig
	}
	TE = TD + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = TE
	if TE != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ig:
	TF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < TF {
		goto ih
	}
	TG = TF + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = TG
	if TG != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ih:
	aSm = m.G1
	aSn = *(*int32)(unsafe.Add(a, uint32(aSm)+uint32(_consts[364])))
	lO = Fn10859(m, aSn)
	a = m.M
	if lO == 0 {
		A = 1
		B = 2207
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = lO
	a2 = m.Env.PyTuple_FromArray(m, b+48, int32(1))
	a = m.M
	if a2 != 0 {
		goto uC
	}
	cy = 0
	TZ = cy
	T1 = cy
	T2 = lO
	T3 = cy
	T4 = cy
	T5 = cy
	T6 = cy
	T7 = cy
	T8 = cy
	T9 = cy
	Ua = cy
	Ub = cy
uD:
	wo = TZ
	wp = T1
	wq = T2
	wr = T3
	ws = T4
	wt = T5
	wu = T6
	wv = T7
	ww = 0
	wx = T8
	wy = T9
	wz = Ua
	wA = Ub
	goto ae
uE:
	if ad == a2 {
		goto ii
	}
	aSp = m.G1
	aSq = m.Env.PyDict_SetItemString(m, v, aSp+79663, a2)
	a = m.M
	if 0 <= aSq {
		goto ii
	}
	eJ = 0
	wo = eJ
	wp = eJ
	wq = ag
	wr = eJ
	ws = eJ
	wt = eJ
	wu = eJ
	wv = eJ
	ww = v
	wx = a2
	wy = ad
	wz = eJ
	wA = eJ
	goto ae
uC:
	TH = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < TH {
		goto ij
	}
	TI = TH + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = TI
	if TI != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
ij:
	TJ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < TJ {
		goto uF
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = TJ + 1
uF:
	ad = Fn10852(m, a2)
	a = m.M
	if ad != 0 {
		goto uG
	}
	dl = 0
	TO = dl
	TP = dl
	TQ = a2
	TR = dl
	TS = dl
	TT = dl
	TU = dl
	TV = dl
	TW = dl
	TX = dl
	TY = dl
uH:
	TZ = TO
	T1 = TP
	T2 = TQ
	T3 = TR
	T4 = TS
	T5 = TT
	T6 = TU
	T7 = TV
	T8 = a2
	T9 = TW
	Ua = TX
	Ub = TY
	goto uD
uG:
	TK = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < TK {
		goto ik
	}
	TL = TK + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = TL
	if TL != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ik:
	ag = Fn10853(m, ad)
	a = m.M
	if ag == 0 {
		aak = 2207
		aal = 0
		aam = a2
		aan = ad
		goto sA
	}
	TM = m.G1
	TN = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[414])))
	aSo = *(*int32)(unsafe.Add(a, uint32(TM)+uint32(_consts[18])))
	v = Fn10854(m, ag, ad, TN, TN, aSo, 0)
	a = m.M
	if v != 0 {
		goto uE
	}
	eI = 0
	TO = eI
	TP = eI
	TQ = ag
	TR = eI
	TS = eI
	TT = eI
	TU = eI
	TV = eI
	TW = ad
	TX = eI
	TY = eI
	goto uH
ii:
	Uc = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < Uc {
		goto il
	}
	Ud = Uc + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = Ud
	if Ud != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
il:
	ah = m.Env.PyList_New(m, int32(0))
	a = m.M
	if ah == 0 {
		o4 = 0
		abI = o4
		abJ = o4
		abK = o4
		abL = o4
		abM = o4
		goto gM
	}
	o5 = m.G1
	Ue = 0
	aSr = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[415])))
	aSs = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[18])))
	aSt = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[1])))
	aSu = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[416])))
	gm = Fn10856(m, o5+857264, Ue, aSr, Ue, aSs, aSt, aSu)
	a = m.M
	if gm == 0 {
		dm = 0
		e = 2209
		f = dm
		g = dm
		h = ag
		i = dm
		j = dm
		k = dm
		l = dm
		n = dm
		o = dm
		p = v
		q = ah
		r = ad
		s = dm
		t = dm
		goto a
	}
	aSv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gm)
	a = m.M
	aSw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aSx = m.G23
	aSy = m.G1
	Uf = *(*int32)(unsafe.Add(a, uint32(aSy)+uint32(_consts[257])))
	if aSw != aSx {
		goto uI
	}
	aSz = m.Env.PyDict_SetItem(m, v, Uf, gm)
	a = m.M
	Ug = aSz
uJ:
	if 0 <= Ug {
		goto uK
	}
	eK = 0
	e = 2209
	f = eK
	g = eK
	h = ag
	i = eK
	j = gm
	k = eK
	l = eK
	n = eK
	o = eK
	p = v
	q = ah
	r = ad
	s = eK
	t = eK
	goto a
uI:
	aSA = m.Env.PyObject_SetItem(m, v, Uf, gm)
	a = m.M
	Ug = aSA
	goto uJ
uK:
	Uh = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < Uh {
		goto im
	}
	Ui = Uh + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = Ui
	if Ui != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
im:
	vA = 2217
	aSB = m.G1
	aSC = *(*int32)(unsafe.Add(a, uint32(aSB)+uint32(_consts[12])))
	gn = Fn10859(m, aSC)
	a = m.M
	if gn == 0 {
		o6 = 0
		abu = o6
		abv = o6
		abw = o6
		abx = o6
		aby = o6
		goto gO
	}
	aSD = m.G1
	Uj = *(*int32)(unsafe.Add(a, uint32(aSD)+uint32(_consts[132])))
	aSE = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	Uk = *(*int32)(unsafe.Add(a, uint32(aSE)+72))
	if Uk == 0 {
		goto uL
	}
	aSF = m.T0[Uk].(func(*base.Module, int32, int32) int32)(m, gn, Uj)
	a = m.M
	jh = aSF
uM:
	if jh != 0 {
		goto uN
	}
	gp = 0
	abz = gp
	abA = gp
	abB = gp
	abC = gp
	abD = gp
	abE = gp
	abF = gp
	abG = gn
	abH = gp
	goto gN
uL:
	aSG = m.Env.PyObject_GetAttr(m, gn, Uj)
	a = m.M
	jh = aSG
	goto uM
uN:
	Ul = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < Ul {
		goto in
	}
	Um = Ul + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = Um
	if Um != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
in:
	o7 = m.G1
	Un = 0
	aSH = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[417])))
	aSI = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[18])))
	aSJ = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[1])))
	aSK = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[418])))
	lP = Fn10856(m, o7+857280, Un, aSH, Un, aSI, aSJ, aSK)
	a = m.M
	if lP == 0 {
		sz = 0
		abu = sz
		abv = sz
		abw = jh
		abx = sz
		aby = sz
		goto gO
	}
	aSL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ji = Fn10857(m, jh, b+52, -2147483647)
	a = m.M
	Uo = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < Uo {
		goto io
	}
	Up = Uo + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = Up
	if Up != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
io:
	Uq = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < Uq {
		goto ip
	}
	Ur = Uq + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = Ur
	if Ur != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
ip:
	if ji == 0 {
		dn = 0
		e = vA
		f = dn
		g = dn
		h = ag
		i = dn
		j = dn
		k = dn
		l = dn
		n = dn
		o = dn
		p = v
		q = ah
		r = ad
		s = dn
		t = dn
		goto a
	}
	aSM = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aSN = m.G23
	aSO = m.G1
	Us = *(*int32)(unsafe.Add(a, uint32(aSO)+uint32(_consts[156])))
	if aSM != aSN {
		goto uO
	}
	aSP = m.Env.PyDict_SetItem(m, v, Us, ji)
	a = m.M
	Ut = aSP
uP:
	if 0 <= Ut {
		goto uQ
	}
	eL = 0
	e = vA
	f = eL
	g = eL
	h = ag
	i = eL
	j = ji
	k = eL
	l = eL
	n = eL
	o = eL
	p = v
	q = ah
	r = ad
	s = eL
	t = eL
	goto a
uO:
	aSQ = m.Env.PyObject_SetItem(m, v, Us, ji)
	a = m.M
	Ut = aSQ
	goto uP
uQ:
	Uu = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < Uu {
		goto iq
	}
	Uv = Uu + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = Uv
	if Uv != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
iq:
	o8 = m.G1
	Uw = 0
	aSR = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[419])))
	aSS = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[18])))
	aST = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[1])))
	aSU = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[420])))
	eM = Fn10856(m, o8+857296, Uw, aSR, Uw, aSS, aST, aSU)
	a = m.M
	if eM == 0 {
		do = 0
		e = 2221
		f = do
		g = do
		h = ag
		i = do
		j = do
		k = do
		l = do
		n = do
		o = do
		p = v
		q = ah
		r = ad
		s = do
		t = do
		goto a
	}
	aSV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eM)
	a = m.M
	aSW = m.Env.PyList_Append(m, ah, eM)
	a = m.M
	aSX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aSY = m.G23
	aSZ = m.G1
	Ux = *(*int32)(unsafe.Add(a, uint32(aSZ)+uint32(_consts[110])))
	if aSX != aSY {
		goto uR
	}
	aS0 = m.Env.PyDict_SetItem(m, v, Ux, eM)
	a = m.M
	Uy = aS0
uS:
	if 0 <= Uy {
		goto uT
	}
	eN = 0
	e = 2221
	f = eN
	g = eN
	h = ag
	i = eN
	j = eM
	k = eN
	l = eN
	n = eN
	o = eN
	p = v
	q = ah
	r = ad
	s = eN
	t = eN
	goto a
uR:
	aS1 = m.Env.PyObject_SetItem(m, v, Ux, eM)
	a = m.M
	Uy = aS1
	goto uS
uT:
	Uz = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < Uz {
		goto ir
	}
	UA = Uz + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = UA
	if UA != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
ir:
	o9 = m.G1
	UB = 0
	aS2 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[421])))
	aS3 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[18])))
	aS4 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[1])))
	aS5 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[422])))
	gq = Fn10856(m, o9+857312, UB, aS2, UB, aS3, aS4, aS5)
	a = m.M
	if gq == 0 {
		dp = 0
		e = 2225
		f = dp
		g = dp
		h = ag
		i = dp
		j = dp
		k = dp
		l = dp
		n = dp
		o = dp
		p = v
		q = ah
		r = ad
		s = dp
		t = dp
		goto a
	}
	aS6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gq)
	a = m.M
	aS7 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aS8 = m.G23
	aS9 = m.G1
	UC = *(*int32)(unsafe.Add(a, uint32(aS9)+uint32(_consts[95])))
	if aS7 != aS8 {
		goto uU
	}
	aTa = m.Env.PyDict_SetItem(m, v, UC, gq)
	a = m.M
	UD = aTa
uV:
	if 0 <= UD {
		goto uW
	}
	eO = 0
	e = 2225
	f = eO
	g = eO
	h = ag
	i = eO
	j = gq
	k = eO
	l = eO
	n = eO
	o = eO
	p = v
	q = ah
	r = ad
	s = eO
	t = eO
	goto a
uU:
	aTb = m.Env.PyObject_SetItem(m, v, UC, gq)
	a = m.M
	UD = aTb
	goto uV
uW:
	UE = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < UE {
		goto is
	}
	UF = UE + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = UF
	if UF != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
is:
	pa = m.G1
	UG = 0
	aTc = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[423])))
	aTd = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[18])))
	aTe = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[1])))
	aTf = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[424])))
	gr = Fn10856(m, pa+857328, UG, aTc, UG, aTd, aTe, aTf)
	a = m.M
	if gr == 0 {
		dq = 0
		e = 2237
		f = dq
		g = dq
		h = ag
		i = dq
		j = dq
		k = dq
		l = dq
		n = dq
		o = dq
		p = v
		q = ah
		r = ad
		s = dq
		t = dq
		goto a
	}
	aTg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gr)
	a = m.M
	aTh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aTi = m.G23
	aTj = m.G1
	UH = *(*int32)(unsafe.Add(a, uint32(aTj)+uint32(_consts[98])))
	if aTh != aTi {
		goto uX
	}
	aTk = m.Env.PyDict_SetItem(m, v, UH, gr)
	a = m.M
	UI = aTk
uY:
	if 0 <= UI {
		goto uZ
	}
	eP = 0
	e = 2237
	f = eP
	g = eP
	h = ag
	i = eP
	j = gr
	k = eP
	l = eP
	n = eP
	o = eP
	p = v
	q = ah
	r = ad
	s = eP
	t = eP
	goto a
uX:
	aTl = m.Env.PyObject_SetItem(m, v, UH, gr)
	a = m.M
	UI = aTl
	goto uY
uZ:
	UJ = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < UJ {
		goto it
	}
	UK = UJ + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = UK
	if UK != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
it:
	pb = m.G1
	UL = 0
	aTm = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[425])))
	aTn = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[18])))
	aTo = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[1])))
	aTp = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[426])))
	gs = Fn10856(m, pb+857344, UL, aTm, UL, aTn, aTo, aTp)
	a = m.M
	if gs == 0 {
		dr = 0
		e = 2249
		f = dr
		g = dr
		h = ag
		i = dr
		j = dr
		k = dr
		l = dr
		n = dr
		o = dr
		p = v
		q = ah
		r = ad
		s = dr
		t = dr
		goto a
	}
	aTq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gs)
	a = m.M
	aTr = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aTs = m.G23
	aTt = m.G1
	UM = *(*int32)(unsafe.Add(a, uint32(aTt)+uint32(_consts[113])))
	if aTr != aTs {
		goto u0
	}
	aTu = m.Env.PyDict_SetItem(m, v, UM, gs)
	a = m.M
	UN = aTu
u1:
	if 0 <= UN {
		goto u2
	}
	eQ = 0
	e = 2249
	f = eQ
	g = eQ
	h = ag
	i = eQ
	j = gs
	k = eQ
	l = eQ
	n = eQ
	o = eQ
	p = v
	q = ah
	r = ad
	s = eQ
	t = eQ
	goto a
u0:
	aTv = m.Env.PyObject_SetItem(m, v, UM, gs)
	a = m.M
	UN = aTv
	goto u1
u2:
	UO = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < UO {
		goto iu
	}
	UP = UO + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = UP
	if UP != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
iu:
	aTw = m.G1
	aTx = *(*int32)(unsafe.Add(a, uint32(aTw)+uint32(_consts[47])))
	gt = Fn10859(m, aTx)
	a = m.M
	if gt == 0 {
		pc = 0
		abp = pc
		abq = pc
		abr = pc
		abs = pc
		abt = pc
		goto gP
	}
	aTy = m.G1
	UQ = *(*int32)(unsafe.Add(a, uint32(aTy)+uint32(_consts[86])))
	aTz = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	UR = *(*int32)(unsafe.Add(a, uint32(aTz)+72))
	if UR == 0 {
		goto u3
	}
	aTA = m.T0[UR].(func(*base.Module, int32, int32) int32)(m, gt, UQ)
	a = m.M
	gu = aTA
u4:
	if gu != 0 {
		goto u5
	}
	eR = 0
	e = 2252
	f = eR
	g = eR
	h = ag
	i = eR
	j = gt
	k = eR
	l = eR
	n = eR
	o = eR
	p = v
	q = ah
	r = ad
	s = eR
	t = eR
	goto a
u3:
	aTB = m.Env.PyObject_GetAttr(m, gt, UQ)
	a = m.M
	gu = aTB
	goto u4
u5:
	US = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < US {
		goto iv
	}
	UT = US + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = UT
	if UT != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
iv:
	aTC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aTD = m.G23
	aTE = m.G1
	UU = *(*int32)(unsafe.Add(a, uint32(aTE)+uint32(_consts[86])))
	if aTC != aTD {
		goto u6
	}
	aTF = m.Env.PyDict_SetItem(m, v, UU, gu)
	a = m.M
	UV = aTF
u7:
	if 0 <= UV {
		goto u8
	}
	sA = 0
	abp = sA
	abq = sA
	abr = gu
	abs = sA
	abt = sA
	goto gP
u6:
	aTG = m.Env.PyObject_SetItem(m, v, UU, gu)
	a = m.M
	UV = aTG
	goto u7
u8:
	UW = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < UW {
		goto iw
	}
	UX = UW + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = UX
	if UX != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
iw:
	pd = m.G1
	vB = 0
	aTH = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[427])))
	aTI = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[18])))
	aTJ = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[1])))
	aTK = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[428])))
	lQ = Fn10856(m, pd+857360, vB, aTH, vB, aTI, aTJ, aTK)
	a = m.M
	if lQ == vB {
		goto gR
	}
	aTL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aTM = m.G1
	aTN = *(*int32)(unsafe.Add(a, uint32(aTM)+uint32(_consts[52])))
	jj = Fn10857(m, aTN, b+52, -2147483647)
	a = m.M
	UY = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < UY {
		goto ix
	}
	UZ = UY + -1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = UZ
	if UZ != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, lQ)
	a = m.M
ix:
	if jj == 0 {
		goto gR
	}
	aTO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aTP = m.G23
	aTQ = m.G1
	U0 = *(*int32)(unsafe.Add(a, uint32(aTQ)+uint32(_consts[294])))
	if aTO != aTP {
		goto u9
	}
	aTR = m.Env.PyDict_SetItem(m, v, U0, jj)
	a = m.M
	U1 = aTR
va:
	if 0 <= U1 {
		goto vb
	}
	sB = 0
	abk = sB
	abl = sB
	abm = jj
	abn = sB
	abo = sB
	goto gQ
u9:
	aTS = m.Env.PyObject_SetItem(m, v, U0, jj)
	a = m.M
	U1 = aTS
	goto va
vb:
	U2 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < U2 {
		goto iy
	}
	U3 = U2 + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = U3
	if U3 != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
iy:
	pe = m.G1
	vC = 0
	aTT = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[429])))
	aTU = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[18])))
	aTV = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[1])))
	aTW = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[430])))
	lR = Fn10856(m, pe+857376, vC, aTT, vC, aTU, aTV, aTW)
	a = m.M
	if lR == vC {
		goto gT
	}
	aTX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lR
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aTY = m.G1
	aTZ = *(*int32)(unsafe.Add(a, uint32(aTY)+uint32(_consts[52])))
	jk = Fn10857(m, aTZ, b+52, -2147483647)
	a = m.M
	U4 = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < U4 {
		goto iz
	}
	U5 = U4 + -1
	*(*int32)(unsafe.Add(a, uint32(lR))) = U5
	if U5 != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, lR)
	a = m.M
iz:
	if jk == 0 {
		goto gT
	}
	aT0 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aT1 = m.G23
	aT2 = m.G1
	U6 = *(*int32)(unsafe.Add(a, uint32(aT2)+uint32(_consts[159])))
	if aT0 != aT1 {
		goto vc
	}
	aT3 = m.Env.PyDict_SetItem(m, v, U6, jk)
	a = m.M
	U7 = aT3
vd:
	if 0 <= U7 {
		goto ve
	}
	sC = 0
	abf = sC
	abg = sC
	abh = jk
	abi = sC
	abj = sC
	goto gS
vc:
	aT4 = m.Env.PyObject_SetItem(m, v, U6, jk)
	a = m.M
	U7 = aT4
	goto vd
ve:
	U8 = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < U8 {
		goto iA
	}
	U9 = U8 + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = U9
	if U9 != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
iA:
	pf = m.G1
	vD = 0
	aT5 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[431])))
	aT6 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[18])))
	aT7 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[1])))
	aT8 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[432])))
	lS = Fn10856(m, pf+857392, vD, aT5, vD, aT6, aT7, aT8)
	a = m.M
	if lS == vD {
		goto gV
	}
	aT9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aUa = m.G1
	aUb = *(*int32)(unsafe.Add(a, uint32(aUa)+uint32(_consts[52])))
	jl = Fn10857(m, aUb, b+52, -2147483647)
	a = m.M
	Va = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < Va {
		goto iB
	}
	Vb = Va + -1
	*(*int32)(unsafe.Add(a, uint32(lS))) = Vb
	if Vb != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
iB:
	if jl == 0 {
		goto gV
	}
	aUc = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aUd = m.G23
	aUe = m.G1
	Vc = *(*int32)(unsafe.Add(a, uint32(aUe)+uint32(_consts[162])))
	if aUc != aUd {
		goto vf
	}
	aUf = m.Env.PyDict_SetItem(m, v, Vc, jl)
	a = m.M
	Vd = aUf
vg:
	if 0 <= Vd {
		goto vh
	}
	sD = 0
	aba = sD
	abb = sD
	abc = jl
	abd = sD
	abe = sD
	goto gU
vf:
	aUg = m.Env.PyObject_SetItem(m, v, Vc, jl)
	a = m.M
	Vd = aUg
	goto vg
vh:
	Ve = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < Ve {
		goto iC
	}
	Vf = Ve + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = Vf
	if Vf != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
iC:
	pg = m.G1
	vE = 0
	aUh = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[433])))
	aUi = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[18])))
	aUj = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[1])))
	aUk = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[434])))
	lT = Fn10856(m, pg+857408, vE, aUh, vE, aUi, aUj, aUk)
	a = m.M
	if lT == vE {
		goto gX
	}
	aUl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lT
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aUm = m.G1
	aUn = *(*int32)(unsafe.Add(a, uint32(aUm)+uint32(_consts[52])))
	jm = Fn10857(m, aUn, b+52, -2147483647)
	a = m.M
	Vg = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < Vg {
		goto iD
	}
	Vh = Vg + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = Vh
	if Vh != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
iD:
	if jm == 0 {
		goto gX
	}
	aUo = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aUp = m.G23
	aUq = m.G1
	Vi = *(*int32)(unsafe.Add(a, uint32(aUq)+uint32(_consts[165])))
	if aUo != aUp {
		goto vi
	}
	aUr = m.Env.PyDict_SetItem(m, v, Vi, jm)
	a = m.M
	Vj = aUr
vj:
	if 0 <= Vj {
		goto vk
	}
	sE = 0
	aa5 = sE
	aa6 = sE
	aa7 = jm
	aa8 = sE
	aa9 = sE
	goto gW
vi:
	aUs = m.Env.PyObject_SetItem(m, v, Vi, jm)
	a = m.M
	Vj = aUs
	goto vj
vk:
	Vk = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < Vk {
		goto iE
	}
	Vl = Vk + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = Vl
	if Vl != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
iE:
	ph = m.G1
	vF = 0
	aUt = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[435])))
	aUu = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[18])))
	aUv = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[1])))
	aUw = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[436])))
	lU = Fn10856(m, ph+857424, vF, aUt, vF, aUu, aUv, aUw)
	a = m.M
	if lU == vF {
		goto gZ
	}
	aUx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aUy = m.G1
	aUz = *(*int32)(unsafe.Add(a, uint32(aUy)+uint32(_consts[52])))
	jn = Fn10857(m, aUz, b+52, -2147483647)
	a = m.M
	Vm = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < Vm {
		goto iF
	}
	Vn = Vm + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = Vn
	if Vn != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, lU)
	a = m.M
iF:
	if jn == 0 {
		goto gZ
	}
	aUA = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aUB = m.G23
	aUC = m.G1
	Vo = *(*int32)(unsafe.Add(a, uint32(aUC)+uint32(_consts[218])))
	if aUA != aUB {
		goto vl
	}
	aUD = m.Env.PyDict_SetItem(m, v, Vo, jn)
	a = m.M
	Vp = aUD
vm:
	if 0 <= Vp {
		goto vn
	}
	sF = 0
	aa0 = sF
	aa1 = sF
	aa2 = jn
	aa3 = sF
	aa4 = sF
	goto gY
vl:
	aUE = m.Env.PyObject_SetItem(m, v, Vo, jn)
	a = m.M
	Vp = aUE
	goto vm
vn:
	Vq = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < Vq {
		goto iG
	}
	Vr = Vq + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = Vr
	if Vr != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
iG:
	pi = m.G1
	vG = 0
	aUF = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[437])))
	aUG = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[18])))
	aUH = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[1])))
	aUI = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[438])))
	jo = Fn10856(m, pi+857440, vG, aUF, vG, aUG, aUH, aUI)
	a = m.M
	if jo == vG {
		goto g1
	}
	aUJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jo)
	a = m.M
	aUK = m.Env.PyList_Append(m, ah, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jo
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aUL = m.G1
	aUM = *(*int32)(unsafe.Add(a, uint32(aUL)+uint32(_consts[52])))
	jp = Fn10857(m, aUM, b+52, -2147483647)
	a = m.M
	Vs = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < Vs {
		goto iH
	}
	Vt = Vs + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = Vt
	if Vt != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
iH:
	if jp == 0 {
		goto g1
	}
	aUN = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aUO = m.G23
	aUP = m.G1
	Vu = *(*int32)(unsafe.Add(a, uint32(aUP)+uint32(_consts[221])))
	if aUN != aUO {
		goto vo
	}
	aUQ = m.Env.PyDict_SetItem(m, v, Vu, jp)
	a = m.M
	Vv = aUQ
vp:
	if 0 <= Vv {
		goto vq
	}
	sG = 0
	aaV = sG
	aaW = sG
	aaX = jp
	aaY = sG
	aaZ = sG
	goto g0
vo:
	aUR = m.Env.PyObject_SetItem(m, v, Vu, jp)
	a = m.M
	Vv = aUR
	goto vp
vq:
	Vw = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < Vw {
		goto iI
	}
	Vx = Vw + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = Vx
	if Vx != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
iI:
	aUS = m.G1
	aUT = *(*int32)(unsafe.Add(a, uint32(aUS)+uint32(_consts[414])))
	gv = Fn10855(m, ag, aUT, ad, v)
	a = m.M
	if gv == 0 {
		ds = 0
		e = 2207
		f = ds
		g = ds
		h = ag
		i = ds
		j = ds
		k = ds
		l = ds
		n = ds
		o = ds
		p = v
		q = ah
		r = ad
		s = ds
		t = ds
		goto a
	}
	aUU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gv)
	a = m.M
	Fn10860(m, ah, gv)
	a = m.M
	Vy = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < Vy {
		goto iJ
	}
	Vz = Vy + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = Vz
	if Vz != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
iJ:
	VA = m.G1
	aUV = *(*int32)(unsafe.Add(a, uint32(VA)+uint32(_consts[1])))
	aUW = *(*int32)(unsafe.Add(a, uint32(VA)+uint32(_consts[414])))
	aUX = m.Env.PyDict_SetItem(m, aUV, aUW, gv)
	a = m.M
	if !(0 <= aUX) {
		sH = 0
		abI = sH
		abJ = sH
		abK = gv
		abL = sH
		abM = sH
		goto gM
	}
	VB = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < VB {
		goto iK
	}
	VC = VB + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = VC
	if VC != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
iK:
	VD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < VD {
		goto iL
	}
	VE = VD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = VE
	if VE != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
iL:
	VF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < VF {
		goto iM
	}
	VG = VF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = VG
	if VG != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
iM:
	VH = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < VH {
		goto iN
	}
	VI = VH + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = VI
	if VI != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
iN:
	aUY = m.G1
	aUZ = *(*int32)(unsafe.Add(a, uint32(aUY)+uint32(_consts[336])))
	jq = Fn10859(m, aUZ)
	a = m.M
	if jq == 0 {
		A = 1
		B = 2282
		goto b
	}
	aU0 = m.G1
	aU1 = *(*int32)(unsafe.Add(a, uint32(aU0)+uint32(_consts[123])))
	lV = Fn10859(m, aU1)
	a = m.M
	if lV == 0 {
		bH = 2282
		bI = 0
		bJ = jq
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jq
	VJ = 2282
	bf = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bf == 0 {
		aid = VJ
		aie = lV
		aif = 0
		aig = jq
		goto fT
	}
	VK = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < VK {
		goto iO
	}
	VL = VK + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = VL
	if VL != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
iO:
	VM = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < VM {
		goto iP
	}
	VN = VM + -1
	*(*int32)(unsafe.Add(a, uint32(lV))) = VN
	if VN != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, lV)
	a = m.M
iP:
	VO = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < VO {
		goto vr
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = VO + 1
vr:
	aS = Fn10852(m, bf)
	a = m.M
	if aS == 0 {
		dt = 0
		wc = VJ
		wd = dt
		we = dt
		wf = bf
		wg = dt
		wh = dt
		wi = dt
		wj = dt
		wk = dt
		wl = dt
		wm = dt
		wn = dt
		goto af
	}
	VP = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < VP {
		goto iQ
	}
	VQ = VP + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = VQ
	if VQ != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
iQ:
	bg = Fn10853(m, aS)
	a = m.M
	if bg == 0 {
		vH = 0
		g7 = 2282
		g8 = vH
		g9 = vH
		ha = bf
		hb = vH
		hc = aS
		goto A
	}
	sI = 2282
	vI = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[439])))
	aU2 = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[18])))
	aU3 = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[440])))
	aA = Fn10854(m, bg, aS, VR, VR, aU2, aU3)
	a = m.M
	if aA == 0 {
		eS = 0
		wc = sI
		wd = eS
		we = eS
		wf = bg
		wg = eS
		wh = eS
		wi = eS
		wj = eS
		wk = eS
		wl = aS
		wm = eS
		wn = eS
		goto af
	}
	if aS == bf {
		goto vs
	}
	aU4 = m.G1
	aU5 = m.Env.PyDict_SetItemString(m, aA, aU4+79663, bf)
	a = m.M
	if !(0 <= aU5) {
		gw = 0
		wc = sI
		wd = gw
		we = gw
		wf = bg
		wg = aA
		wh = gw
		wi = gw
		wj = gw
		wk = gw
		wl = aS
		wm = gw
		wn = gw
		goto af
	}
vs:
	VS = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < VS {
		goto iR
	}
	VT = VS + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = VT
	if VT != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
iR:
	aU6 = m.G1
	aU7 = *(*int32)(unsafe.Add(a, uint32(aU6)+uint32(_consts[364])))
	jr = Fn10859(m, aU7)
	a = m.M
	if jr == 0 {
		cz = 0
		e = 2296
		f = cz
		g = cz
		h = bg
		i = aA
		j = cz
		k = cz
		l = cz
		n = cz
		o = cz
		p = cz
		q = cz
		r = aS
		s = cz
		t = cz
		goto a
	}
	aU8 = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aU9 = m.G23
	aVa = m.G1
	VU = *(*int32)(unsafe.Add(a, uint32(aVa)+uint32(_consts[171])))
	if aU8 != aU9 {
		goto vt
	}
	aVb = m.Env.PyDict_SetItem(m, aA, VU, jr)
	a = m.M
	VV = aVb
vu:
	if 0 <= VV {
		goto vv
	}
	du = 0
	e = 2296
	f = du
	g = du
	h = bg
	i = aA
	j = du
	k = du
	l = du
	n = du
	o = du
	p = jr
	q = du
	r = aS
	s = du
	t = du
	goto a
vt:
	aVc = m.Env.PyObject_SetItem(m, aA, VU, jr)
	a = m.M
	VV = aVc
	goto vu
vv:
	VW = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < VW {
		goto iS
	}
	VX = VW + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = VX
	if VX != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
iS:
	pj = m.G1
	VY = 0
	aVd = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[441])))
	aVe = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[18])))
	aVf = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[1])))
	aVg = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[442])))
	eT = Fn10856(m, pj+857456, VY, aVd, VY, aVe, aVf, aVg)
	a = m.M
	if eT == 0 {
		dv = 0
		aaK = dv
		aaL = dv
		aaM = dv
		aaN = dv
		aaO = dv
		aaP = dv
		aaQ = dv
		aaR = dv
		aaS = dv
		aaT = dv
		goto g2
	}
	aVh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eT)
	a = m.M
	aVi = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(aVi)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(eT)+64)) = vJ
	VZ = *(*int32)(unsafe.Add(a, uint32(vJ)))
	if 1073741823 < VZ {
		goto vw
	}
	*(*int32)(unsafe.Add(a, uint32(vJ))) = VZ + 1
vw:
	aVj = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aVk = m.G23
	aVl = m.G1
	V0 = *(*int32)(unsafe.Add(a, uint32(aVl)+uint32(_consts[257])))
	if aVj != aVk {
		goto vx
	}
	aVm = m.Env.PyDict_SetItem(m, aA, V0, eT)
	a = m.M
	V1 = aVm
vy:
	if 0 <= V1 {
		goto vz
	}
	eU = 0
	aaK = eU
	aaL = eU
	aaM = eU
	aaN = eU
	aaO = eU
	aaP = eU
	aaQ = eT
	aaR = eU
	aaS = eU
	aaT = eU
	goto g2
vx:
	aVn = m.Env.PyObject_SetItem(m, aA, V0, eT)
	a = m.M
	V1 = aVn
	goto vy
vz:
	V2 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < V2 {
		goto iT
	}
	V3 = V2 + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = V3
	if V3 != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
iT:
	pk = m.G1
	V4 = 0
	aVo = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[443])))
	aVp = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[18])))
	aVq = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[1])))
	aVr = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[444])))
	gx = Fn10856(m, pk+857472, V4, aVo, V4, aVp, aVq, aVr)
	a = m.M
	if gx == 0 {
		dw = 0
		aaA = dw
		aaB = dw
		aaC = dw
		aaD = dw
		aaE = dw
		aaF = dw
		aaG = dw
		aaH = dw
		aaI = dw
		aaJ = dw
		goto g3
	}
	aVs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gx)
	a = m.M
	aVt = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aVu = m.G23
	aVv = m.G1
	V5 = *(*int32)(unsafe.Add(a, uint32(aVv)+uint32(_consts[131])))
	if aVt != aVu {
		goto vA
	}
	aVw = m.Env.PyDict_SetItem(m, aA, V5, gx)
	a = m.M
	V6 = aVw
vB:
	if 0 <= V6 {
		goto vC
	}
	eV = 0
	aaA = eV
	aaB = eV
	aaC = eV
	aaD = eV
	aaE = eV
	aaF = eV
	aaG = gx
	aaH = eV
	aaI = eV
	aaJ = eV
	goto g3
vA:
	aVx = m.Env.PyObject_SetItem(m, aA, V5, gx)
	a = m.M
	V6 = aVx
	goto vB
vC:
	V7 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < V7 {
		goto iU
	}
	V8 = V7 + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = V8
	if V8 != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
iU:
	pl = m.G1
	vK = 0
	aVy = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[445])))
	aVz = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[18])))
	aVA = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[1])))
	aVB = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[446])))
	lW = Fn10856(m, pl+857488, vK, aVy, vK, aVz, aVA, aVB)
	a = m.M
	if lW == vK {
		goto g5
	}
	aVC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aVD = m.G1
	aVE = *(*int32)(unsafe.Add(a, uint32(aVD)+uint32(_consts[52])))
	js = Fn10857(m, aVE, b+52, -2147483647)
	a = m.M
	V9 = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < V9 {
		goto iV
	}
	Wa = V9 + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = Wa
	if Wa != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
iV:
	if js == 0 {
		goto g5
	}
	aVF = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aVG = m.G23
	aVH = m.G1
	Wb = *(*int32)(unsafe.Add(a, uint32(aVH)+uint32(_consts[396])))
	if aVF != aVG {
		goto vD
	}
	aVI = m.Env.PyDict_SetItem(m, aA, Wb, js)
	a = m.M
	Wc = aVI
vE:
	if 0 <= Wc {
		goto vF
	}
	eW = 0
	aaq = eW
	aar = eW
	aas = eW
	aat = eW
	aau = eW
	aav = eW
	aaw = js
	aax = eW
	aay = eW
	aaz = eW
	goto g4
vD:
	aVJ = m.Env.PyObject_SetItem(m, aA, Wb, js)
	a = m.M
	Wc = aVJ
	goto vE
vF:
	Wd = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < Wd {
		goto iW
	}
	We = Wd + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = We
	if We != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
iW:
	aVK = m.G1
	aVL = *(*int32)(unsafe.Add(a, uint32(aVK)+uint32(_consts[439])))
	jt = Fn10855(m, bg, aVL, aS, aA)
	a = m.M
	if jt == 0 {
		pm = 0
		aiw = sI
		aix = pm
		aiy = pm
		aiz = bg
		aiA = aA
		aiB = pm
		aiC = pm
		aiD = pm
		aiE = aS
		goto fQ
	}
	aVM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jt)
	a = m.M
	Wf = m.G1
	aVN = *(*int32)(unsafe.Add(a, uint32(Wf)+uint32(_consts[1])))
	aVO = *(*int32)(unsafe.Add(a, uint32(Wf)+uint32(_consts[439])))
	aVP = m.Env.PyDict_SetItem(m, aVN, aVO, jt)
	a = m.M
	if !(0 <= aVP) {
		dx = 0
		e = sI
		f = dx
		g = dx
		h = bg
		i = aA
		j = dx
		k = dx
		l = dx
		n = dx
		o = dx
		p = jt
		q = dx
		r = aS
		s = dx
		t = dx
		goto a
	}
	Wg = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < Wg {
		goto iX
	}
	Wh = Wg + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = Wh
	if Wh != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
iX:
	Wi = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < Wi {
		goto iY
	}
	Wj = Wi + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = Wj
	if Wj != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
iY:
	Wk = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Wk {
		goto iZ
	}
	Wl = Wk + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Wl
	if Wl != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
iZ:
	Wm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Wm {
		goto i0
	}
	Wn = Wm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = Wn
	if Wn != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
i0:
	vL = 0
	vM = m.G1
	aVQ = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[4])))
	Wo = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[447])))
	aVR = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[18])))
	x = Fn10854(m, vL, aVQ, Wo, Wo, aVR, vL)
	a = m.M
	if x == 0 {
		A = 1
		B = 2374
		goto b
	}
	aVS = m.G1
	aVT = *(*int32)(unsafe.Add(a, uint32(aVS)+uint32(_consts[439])))
	pn = Fn10859(m, aVT)
	a = m.M
	if pn == 0 {
		aap = vL
		goto g6
	}
	Wp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Wp
	aVU = m.G1
	aVV = *(*int32)(unsafe.Add(a, uint32(aVU)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aVV
	ju = Fn10857(m, pn, b+52, -2147483647)
	a = m.M
	Wq = *(*int32)(unsafe.Add(a, uint32(pn)))
	if 1073741823 < Wq {
		goto i1
	}
	Wr = Wq + -1
	*(*int32)(unsafe.Add(a, uint32(pn))) = Wr
	if Wr != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, pn)
	a = m.M
i1:
	if ju == 0 {
		aap = Wp
		goto g6
	}
	aVW = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aVX = m.G23
	aVY = m.G1
	Ws = *(*int32)(unsafe.Add(a, uint32(aVY)+uint32(_consts[311])))
	if aVW != aVX {
		goto vG
	}
	aVZ = m.Env.PyDict_SetItem(m, x, Ws, ju)
	a = m.M
	Wt = aVZ
vH:
	Wu = 0
	if Wu <= Wt {
		goto vI
	}
	v8 = 2376
	v9 = ju
	wa = Wu
	goto ag
vG:
	aV0 = m.Env.PyObject_SetItem(m, x, Ws, ju)
	a = m.M
	Wt = aV0
	goto vH
vI:
	Wv = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < Wv {
		goto i2
	}
	Ww = Wv + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = Ww
	if Ww != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
i2:
	Wx = 2378
	aV1 = m.G1
	aV2 = *(*int32)(unsafe.Add(a, uint32(aV1)+uint32(_consts[439])))
	po = Fn10859(m, aV2)
	a = m.M
	if po == 0 {
		jJ = Wx
		jK = x
		goto u
	}
	Wy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Wy
	aV3 = m.G1
	aV4 = *(*int32)(unsafe.Add(a, uint32(aV3)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV4
	jv = Fn10857(m, po, b+52, -2147483647)
	a = m.M
	Wz = *(*int32)(unsafe.Add(a, uint32(po)))
	if 1073741823 < Wz {
		goto i3
	}
	WA = Wz + -1
	*(*int32)(unsafe.Add(a, uint32(po))) = WA
	if WA != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, po)
	a = m.M
i3:
	if jv == 0 {
		bH = Wx
		bI = Wy
		bJ = x
		goto k
	}
	aV5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aV6 = m.G23
	aV7 = m.G1
	WB = *(*int32)(unsafe.Add(a, uint32(aV7)+uint32(_consts[315])))
	if aV5 != aV6 {
		goto vJ
	}
	aV8 = m.Env.PyDict_SetItem(m, x, WB, jv)
	a = m.M
	WC = aV8
vK:
	WD = 0
	if WD <= WC {
		goto vL
	}
	v8 = 2378
	v9 = jv
	wa = WD
	goto ag
u:
	bH = jJ
	bI = 0
	bJ = jK
	goto k
vJ:
	aV9 = m.Env.PyObject_SetItem(m, x, WB, jv)
	a = m.M
	WC = aV9
	goto vK
vL:
	WE = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < WE {
		goto i4
	}
	WF = WE + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = WF
	if WF != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
i4:
	WG = 2383
	aWa = m.G1
	aWb = *(*int32)(unsafe.Add(a, uint32(aWa)+uint32(_consts[439])))
	pp = Fn10859(m, aWb)
	a = m.M
	if pp == 0 {
		jJ = WG
		jK = x
		goto u
	}
	WH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = WH
	aWc = m.G1
	aWd = *(*int32)(unsafe.Add(a, uint32(aWc)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWd
	a3 = Fn10857(m, pp, b+52, -2147483647)
	a = m.M
	WI = *(*int32)(unsafe.Add(a, uint32(pp)))
	if 1073741823 < WI {
		goto i5
	}
	WJ = WI + -1
	*(*int32)(unsafe.Add(a, uint32(pp))) = WJ
	if WJ != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, pp)
	a = m.M
i5:
	if a3 == 0 {
		bH = WG
		bI = WH
		bJ = x
		goto k
	}
	WK = 2384
	aWe = m.G1
	aWf = *(*int32)(unsafe.Add(a, uint32(aWe)+uint32(_consts[439])))
	pq = Fn10859(m, aWf)
	a = m.M
	if pq == 0 {
		v8 = WK
		v9 = a3
		wa = 0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWg = m.G1
	aWh = *(*int32)(unsafe.Add(a, uint32(aWg)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWh
	bm = Fn10857(m, pq, b+52, -2147483647)
	a = m.M
	WL = *(*int32)(unsafe.Add(a, uint32(pq)))
	if 1073741823 < WL {
		goto i6
	}
	WM = WL + -1
	*(*int32)(unsafe.Add(a, uint32(pq))) = WM
	if WM != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, pq)
	a = m.M
i6:
	if bm == 0 {
		sJ = 0
		aih = WK
		aii = sJ
		aij = sJ
		aik = a3
		ail = sJ
		aim = sJ
		ain = x
		goto fS
	}
	aWi = m.G1
	aWj = *(*int32)(unsafe.Add(a, uint32(aWi)+uint32(_consts[439])))
	pr = Fn10859(m, aWj)
	a = m.M
	if pr == 0 {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWk = m.G1
	aWl = *(*int32)(unsafe.Add(a, uint32(aWk)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWl
	bE = Fn10857(m, pr, b+52, -2147483647)
	a = m.M
	WN = *(*int32)(unsafe.Add(a, uint32(pr)))
	if 1073741823 < WN {
		goto i8
	}
	WO = WN + -1
	*(*int32)(unsafe.Add(a, uint32(pr))) = WO
	if WO != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, pr)
	a = m.M
i8:
	if bE == 0 {
		goto i7
	}
	aWm = m.G1
	aWn = *(*int32)(unsafe.Add(a, uint32(aWm)+uint32(_consts[439])))
	ps = Fn10859(m, aWn)
	a = m.M
	if ps == 0 {
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWo = m.G1
	aWp = *(*int32)(unsafe.Add(a, uint32(aWo)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWp
	bX = Fn10857(m, ps, b+52, -2147483647)
	a = m.M
	WP = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 1073741823 < WP {
		goto ja
	}
	WQ = WP + -1
	*(*int32)(unsafe.Add(a, uint32(ps))) = WQ
	if WQ != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, ps)
	a = m.M
ja:
	if bX == 0 {
		goto i9
	}
	aWq = m.G1
	aWr = *(*int32)(unsafe.Add(a, uint32(aWq)+uint32(_consts[439])))
	pt = Fn10859(m, aWr)
	a = m.M
	if pt == 0 {
		goto jb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWs = m.G1
	aWt = *(*int32)(unsafe.Add(a, uint32(aWs)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWt
	cA = Fn10857(m, pt, b+52, -2147483647)
	a = m.M
	WR = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < WR {
		goto jc
	}
	WS = WR + -1
	*(*int32)(unsafe.Add(a, uint32(pt))) = WS
	if WS != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, pt)
	a = m.M
jc:
	if cA == 0 {
		goto jb
	}
	aWu = m.G1
	aWv = *(*int32)(unsafe.Add(a, uint32(aWu)+uint32(_consts[439])))
	pu = Fn10859(m, aWv)
	a = m.M
	if pu == 0 {
		goto jd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWw = m.G1
	aWx = *(*int32)(unsafe.Add(a, uint32(aWw)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWx
	dy = Fn10857(m, pu, b+52, -2147483647)
	a = m.M
	WT = *(*int32)(unsafe.Add(a, uint32(pu)))
	if 1073741823 < WT {
		goto je
	}
	WU = WT + -1
	*(*int32)(unsafe.Add(a, uint32(pu))) = WU
	if WU != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, pu)
	a = m.M
je:
	if dy == 0 {
		goto jd
	}
	aWy = m.G1
	aWz = *(*int32)(unsafe.Add(a, uint32(aWy)+uint32(_consts[439])))
	pv = Fn10859(m, aWz)
	a = m.M
	if pv == 0 {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWA = m.G1
	aWB = *(*int32)(unsafe.Add(a, uint32(aWA)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWB
	eX = Fn10857(m, pv, b+52, -2147483647)
	a = m.M
	WV = *(*int32)(unsafe.Add(a, uint32(pv)))
	if 1073741823 < WV {
		goto jg
	}
	WW = WV + -1
	*(*int32)(unsafe.Add(a, uint32(pv))) = WW
	if WW != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, pv)
	a = m.M
jg:
	if eX == 0 {
		goto jf
	}
	aWC = m.G1
	aWD = *(*int32)(unsafe.Add(a, uint32(aWC)+uint32(_consts[439])))
	pw = Fn10859(m, aWD)
	a = m.M
	if pw == 0 {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWE = m.G1
	aWF = *(*int32)(unsafe.Add(a, uint32(aWE)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWF
	gy = Fn10857(m, pw, b+52, -2147483647)
	a = m.M
	WX = *(*int32)(unsafe.Add(a, uint32(pw)))
	if 1073741823 < WX {
		goto ji
	}
	WY = WX + -1
	*(*int32)(unsafe.Add(a, uint32(pw))) = WY
	if WY != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, pw)
	a = m.M
ji:
	if gy == 0 {
		goto jh
	}
	WZ = 2393
	aWG = m.G1
	aWH = *(*int32)(unsafe.Add(a, uint32(aWG)+uint32(_consts[439])))
	px = Fn10859(m, aWH)
	a = m.M
	if px != 0 {
		goto vM
	}
	lX = 0
	v1 = WZ
	v2 = lX
	v3 = lX
	v4 = lX
	v5 = lX
	v6 = lX
	v7 = lX
jj:
	gQ = v1
	gR = v2
	gS = v3
	gT = v4
	gU = gy
	gV = a3
	gW = v5
	gX = bE
	gY = v6
	gZ = v7
	g0 = eX
	g1 = 0
	g2 = bm
	g3 = bX
	g4 = x
	g5 = cA
	g6 = dy
	goto z
i7:
	cD = 0
	e = 2385
	f = cD
	g = cD
	h = a3
	i = cD
	j = cD
	k = cD
	l = cD
	n = cD
	o = cD
	p = bm
	q = cD
	r = x
	s = cD
	t = cD
	goto a
i9:
	dB = 0
	e = 2386
	f = dB
	g = dB
	h = a3
	i = dB
	j = bE
	k = dB
	l = dB
	n = dB
	o = dB
	p = bm
	q = dB
	r = x
	s = dB
	t = dB
	goto a
jb:
	e2 = 0
	e = 2387
	f = e2
	g = e2
	h = a3
	i = e2
	j = bE
	k = e2
	l = e2
	n = e2
	o = e2
	p = bm
	q = bX
	r = x
	s = e2
	t = e2
	goto a
jd:
	gJ = 0
	e = 2388
	f = gJ
	g = gJ
	h = a3
	i = gJ
	j = bE
	k = gJ
	l = gJ
	n = gJ
	o = gJ
	p = bm
	q = bX
	r = x
	s = cA
	t = gJ
	goto a
jf:
	jI = 0
	e = 2389
	f = jI
	g = jI
	h = a3
	i = jI
	j = bE
	k = jI
	l = jI
	n = jI
	o = jI
	p = bm
	q = bX
	r = x
	s = cA
	t = dy
	goto a
jh:
	l6 = 0
	e = 2391
	f = l6
	g = l6
	h = a3
	i = l6
	j = bE
	k = l6
	l = l6
	n = eX
	o = l6
	p = bm
	q = bX
	r = x
	s = cA
	t = dy
	goto a
vM:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWI = m.G1
	aWJ = *(*int32)(unsafe.Add(a, uint32(aWI)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWJ
	gz = Fn10857(m, px, b+52, -2147483647)
	a = m.M
	W0 = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < W0 {
		goto jk
	}
	W1 = W0 + -1
	*(*int32)(unsafe.Add(a, uint32(px))) = W1
	if W1 != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, px)
	a = m.M
jk:
	if gz == 0 {
		lY = 0
		v1 = WZ
		v2 = lY
		v3 = lY
		v4 = lY
		v5 = lY
		v6 = lY
		v7 = lY
		goto jj
	}
	aWK = m.G1
	aWL = *(*int32)(unsafe.Add(a, uint32(aWK)+uint32(_consts[439])))
	py = Fn10859(m, aWL)
	a = m.M
	if py == 0 {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWM = m.G1
	aWN = *(*int32)(unsafe.Add(a, uint32(aWM)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWN
	jw = Fn10857(m, py, b+52, -2147483647)
	a = m.M
	W2 = *(*int32)(unsafe.Add(a, uint32(py)))
	if 1073741823 < W2 {
		goto jm
	}
	W3 = W2 + -1
	*(*int32)(unsafe.Add(a, uint32(py))) = W3
	if W3 != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, py)
	a = m.M
jm:
	if jw == 0 {
		goto jl
	}
	aWO = m.G1
	aWP = *(*int32)(unsafe.Add(a, uint32(aWO)+uint32(_consts[439])))
	pz = Fn10859(m, aWP)
	a = m.M
	if pz != 0 {
		goto vN
	}
	sK = 0
	W6 = sK
	W7 = sK
	W8 = sK
	W9 = sK
vO:
	gQ = 2395
	gR = W6
	gS = W7
	gT = W8
	gU = gy
	gV = a3
	gW = W9
	gX = bE
	gY = gz
	gZ = jw
	g0 = eX
	g1 = 0
	g2 = bm
	g3 = bX
	g4 = x
	g5 = cA
	g6 = dy
	goto z
jl:
	l5 = 0
	gQ = 2394
	gR = l5
	gS = l5
	gT = l5
	gU = gy
	gV = a3
	gW = l5
	gX = bE
	gY = gz
	gZ = l5
	g0 = eX
	g1 = l5
	g2 = bm
	g3 = bX
	g4 = x
	g5 = cA
	g6 = dy
	goto z
vP:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lZ
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = gz
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = eX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a3
	jx = Fn10863(m, b+48, 11)
	a = m.M
	if jx != 0 {
		goto vQ
	}
	Xa = 0
	v1 = 2382
	v2 = lZ
	v3 = Xa
	v4 = Xa
	v5 = vN
	v6 = gz
	v7 = jw
	goto jj
vN:
	vN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vN
	aWQ = m.G1
	aWR = *(*int32)(unsafe.Add(a, uint32(aWQ)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWR
	lZ = Fn10857(m, pz, b+52, -2147483647)
	a = m.M
	W4 = *(*int32)(unsafe.Add(a, uint32(pz)))
	if 1073741823 < W4 {
		goto jn
	}
	W5 = W4 + -1
	*(*int32)(unsafe.Add(a, uint32(pz))) = W5
	if W5 != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, pz)
	a = m.M
jn:
	if lZ != 0 {
		goto vP
	}
	vO = 0
	W6 = vO
	W7 = vO
	W8 = vO
	W9 = vN
	goto vO
vQ:
	Xb = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Xb {
		goto jo
	}
	Xc = Xb + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Xc
	if Xc != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
jo:
	Xd = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Xd {
		goto jp
	}
	Xe = Xd + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Xe
	if Xe != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
jp:
	Xf = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Xf {
		goto jq
	}
	Xg = Xf + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = Xg
	if Xg != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
jq:
	Xh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Xh {
		goto jr
	}
	Xi = Xh + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Xi
	if Xi != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
jr:
	Xj = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < Xj {
		goto js
	}
	Xk = Xj + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = Xk
	if Xk != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
js:
	Xl = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < Xl {
		goto jt
	}
	Xm = Xl + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = Xm
	if Xm != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
jt:
	Xn = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < Xn {
		goto ju
	}
	Xo = Xn + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = Xo
	if Xo != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
ju:
	Xp = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < Xp {
		goto jv
	}
	Xq = Xp + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = Xq
	if Xq != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
jv:
	Xr = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < Xr {
		goto jw
	}
	Xs = Xr + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = Xs
	if Xs != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
jw:
	Xt = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < Xt {
		goto jx
	}
	Xu = Xt + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = Xu
	if Xu != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
jx:
	Xv = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < Xv {
		goto jy
	}
	Xw = Xv + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = Xw
	if Xw != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
jy:
	aWS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aWT = m.G23
	aWU = m.G1
	Xx = *(*int32)(unsafe.Add(a, uint32(aWU)+uint32(_consts[223])))
	if aWS != aWT {
		goto vR
	}
	aWV = m.Env.PyDict_SetItem(m, x, Xx, jx)
	a = m.M
	Xy = aWV
vS:
	Xz = 0
	if Xz <= Xy {
		goto vT
	}
	aah = 2382
	aai = jx
	aaj = Xz
vU:
	cC = 0
	me = aah
	mf = aai
	mg = cC
	mh = cC
	mi = cC
	mj = cC
	mk = aaj
	ml = cC
	mm = cC
	mn = cC
	mo = cC
	mp = cC
	mq = x
	mr = cC
	ms = cC
	goto y
vR:
	aWW = m.Env.PyObject_SetItem(m, x, Xx, jx)
	a = m.M
	Xy = aWW
	goto vS
vT:
	XA = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < XA {
		goto jz
	}
	XB = XA + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = XB
	if XB != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
jz:
	XC = 2399
	aWX = m.G1
	aWY = *(*int32)(unsafe.Add(a, uint32(aWX)+uint32(_consts[439])))
	pA = Fn10859(m, aWY)
	a = m.M
	if pA == 0 {
		jJ = XC
		jK = x
		goto u
	}
	XD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XD
	aWZ = m.G1
	aW0 = *(*int32)(unsafe.Add(a, uint32(aWZ)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW0
	bY = Fn10857(m, pA, b+52, -2147483647)
	a = m.M
	XE = *(*int32)(unsafe.Add(a, uint32(pA)))
	if 1073741823 < XE {
		goto jA
	}
	XF = XE + -1
	*(*int32)(unsafe.Add(a, uint32(pA))) = XF
	if XF != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, pA)
	a = m.M
jA:
	if bY == 0 {
		bH = XC
		bI = XD
		bJ = x
		goto k
	}
	XG = 2400
	aW1 = m.G1
	aW2 = *(*int32)(unsafe.Add(a, uint32(aW1)+uint32(_consts[439])))
	pB = Fn10859(m, aW2)
	a = m.M
	if pB == 0 {
		aah = XG
		aai = bY
		aaj = 0
		goto vU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aW3 = m.G1
	aW4 = *(*int32)(unsafe.Add(a, uint32(aW3)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW4
	dz = Fn10857(m, pB, b+52, -2147483647)
	a = m.M
	XH = *(*int32)(unsafe.Add(a, uint32(pB)))
	if 1073741823 < XH {
		goto jB
	}
	XI = XH + -1
	*(*int32)(unsafe.Add(a, uint32(pB))) = XI
	if XI != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, pB)
	a = m.M
jB:
	if dz == 0 {
		bZ = 0
		me = XG
		mf = bY
		mg = bZ
		mh = bZ
		mi = bZ
		mj = bZ
		mk = bZ
		ml = bZ
		mm = bZ
		mn = bZ
		mo = bZ
		mp = bZ
		mq = x
		mr = bZ
		ms = bZ
		goto y
	}
	aW5 = m.G1
	aW6 = *(*int32)(unsafe.Add(a, uint32(aW5)+uint32(_consts[439])))
	pC = Fn10859(m, aW6)
	a = m.M
	if pC == 0 {
		goto jC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aW7 = m.G1
	aW8 = *(*int32)(unsafe.Add(a, uint32(aW7)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW8
	eY = Fn10857(m, pC, b+52, -2147483647)
	a = m.M
	XJ = *(*int32)(unsafe.Add(a, uint32(pC)))
	if 1073741823 < XJ {
		goto jD
	}
	XK = XJ + -1
	*(*int32)(unsafe.Add(a, uint32(pC))) = XK
	if XK != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, pC)
	a = m.M
jD:
	if eY == 0 {
		goto jC
	}
	aW9 = m.G1
	aXa = *(*int32)(unsafe.Add(a, uint32(aW9)+uint32(_consts[439])))
	pD = Fn10859(m, aXa)
	a = m.M
	if pD == 0 {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXb = m.G1
	aXc = *(*int32)(unsafe.Add(a, uint32(aXb)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXc
	gA = Fn10857(m, pD, b+52, -2147483647)
	a = m.M
	XL = *(*int32)(unsafe.Add(a, uint32(pD)))
	if 1073741823 < XL {
		goto jF
	}
	XM = XL + -1
	*(*int32)(unsafe.Add(a, uint32(pD))) = XM
	if XM != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, pD)
	a = m.M
jF:
	if gA == 0 {
		goto jE
	}
	aXd = m.G1
	aXe = *(*int32)(unsafe.Add(a, uint32(aXd)+uint32(_consts[439])))
	pE = Fn10859(m, aXe)
	a = m.M
	if pE == 0 {
		goto jG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXf = m.G1
	aXg = *(*int32)(unsafe.Add(a, uint32(aXf)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXg
	jy = Fn10857(m, pE, b+52, -2147483647)
	a = m.M
	XN = *(*int32)(unsafe.Add(a, uint32(pE)))
	if 1073741823 < XN {
		goto jH
	}
	XO = XN + -1
	*(*int32)(unsafe.Add(a, uint32(pE))) = XO
	if XO != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, pE)
	a = m.M
jH:
	if jy == 0 {
		goto jG
	}
	aXh = m.G1
	aXi = *(*int32)(unsafe.Add(a, uint32(aXh)+uint32(_consts[439])))
	pF = Fn10859(m, aXi)
	a = m.M
	if pF != 0 {
		goto vV
	}
	XP = 0
	XS = XP
	XT = XP
vW:
	eZ = 0
	E = 2404
	z = bY
	F = eZ
	G = XS
	H = eZ
	I = gA
	J = XT
	K = eZ
	L = eZ
	N = eY
	O = dz
	P = jy
	Q = eZ
	R = eZ
	S = eZ
	T = x
	U = eZ
	V = eZ
	goto c
jC:
	bp = 0
	E = 2401
	z = bY
	F = bp
	G = bp
	H = bp
	I = bp
	J = bp
	K = bp
	L = bp
	N = bp
	O = dz
	P = bp
	Q = bp
	R = bp
	S = bp
	T = x
	U = bp
	V = bp
	goto c
jE:
	bG = 0
	E = 2402
	z = bY
	F = bG
	G = bG
	H = bG
	I = bG
	J = bG
	K = bG
	L = bG
	N = eY
	O = dz
	P = bG
	Q = bG
	R = bG
	S = bG
	T = x
	U = bG
	V = bG
	goto c
jG:
	b1 = 0
	E = 2403
	z = bY
	F = b1
	G = b1
	H = b1
	I = gA
	J = b1
	K = b1
	L = b1
	N = eY
	O = dz
	P = b1
	Q = b1
	R = b1
	S = b1
	T = x
	U = b1
	V = b1
	goto c
vX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jy
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = gA
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = eY
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bY
	jz = Fn10863(m, b+48, 6)
	a = m.M
	if jz != 0 {
		goto vY
	}
	l2 = 0
	me = 2398
	mf = bY
	mg = l2
	mh = l2
	mi = l2
	mj = gA
	mk = vP
	ml = l2
	mm = eY
	mn = dz
	mo = jy
	mp = l2
	mq = x
	mr = l2
	ms = l1
	goto y
vV:
	vP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vP
	aXj = m.G1
	aXk = *(*int32)(unsafe.Add(a, uint32(aXj)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXk
	l1 = Fn10857(m, pF, b+52, -2147483647)
	a = m.M
	XQ = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 1073741823 < XQ {
		goto jI
	}
	XR = XQ + -1
	*(*int32)(unsafe.Add(a, uint32(pF))) = XR
	if XR != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, pF)
	a = m.M
jI:
	if l1 != 0 {
		goto vX
	}
	XS = 0
	XT = vP
	goto vW
vY:
	XU = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < XU {
		goto jJ
	}
	XV = XU + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = XV
	if XV != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
jJ:
	XW = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < XW {
		goto jK
	}
	XX = XW + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = XX
	if XX != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
jK:
	XY = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < XY {
		goto jL
	}
	XZ = XY + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = XZ
	if XZ != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
jL:
	X0 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < X0 {
		goto jM
	}
	X1 = X0 + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = X1
	if X1 != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
jM:
	X2 = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < X2 {
		goto jN
	}
	X3 = X2 + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = X3
	if X3 != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
jN:
	X4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < X4 {
		goto jO
	}
	X5 = X4 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = X5
	if X5 != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
jO:
	aXl = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aXm = m.G23
	aXn = m.G1
	X6 = *(*int32)(unsafe.Add(a, uint32(aXn)+uint32(_consts[332])))
	if aXl != aXm {
		goto vZ
	}
	aXo = m.Env.PyDict_SetItem(m, x, X6, jz)
	a = m.M
	X7 = aXo
v0:
	if 0 <= X7 {
		goto v1
	}
	vY = 2398
	vZ = jz
jP:
	v0 = 0
	s5 = vY
	s6 = v0
	s7 = v0
	s8 = v0
	s9 = x
	ta = vZ
	goto ll
vZ:
	aXp = m.Env.PyObject_SetItem(m, x, X6, jz)
	a = m.M
	X7 = aXp
	goto v0
v1:
	X8 = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < X8 {
		goto jQ
	}
	X9 = X8 + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = X9
	if X9 != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
jQ:
	Ya = 2408
	aXq = m.G1
	aXr = *(*int32)(unsafe.Add(a, uint32(aXq)+uint32(_consts[439])))
	pG = Fn10859(m, aXr)
	a = m.M
	if pG == 0 {
		jJ = Ya
		jK = x
		goto u
	}
	Yb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Yb
	aXs = m.G1
	aXt = *(*int32)(unsafe.Add(a, uint32(aXs)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXt
	aT = Fn10857(m, pG, b+52, -2147483647)
	a = m.M
	Yc = *(*int32)(unsafe.Add(a, uint32(pG)))
	if 1073741823 < Yc {
		goto jR
	}
	Yd = Yc + -1
	*(*int32)(unsafe.Add(a, uint32(pG))) = Yd
	if Yd != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, pG)
	a = m.M
jR:
	if aT == 0 {
		bH = Ya
		bI = Yb
		bJ = x
		goto k
	}
	Ye = 2408
	aXu = m.G1
	aXv = *(*int32)(unsafe.Add(a, uint32(aXu)+uint32(_consts[439])))
	pH = Fn10859(m, aXv)
	a = m.M
	if pH == 0 {
		vY = Ye
		vZ = aT
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXw = m.G1
	aXx = *(*int32)(unsafe.Add(a, uint32(aXw)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXx
	a4 = Fn10857(m, pH, b+52, -2147483647)
	a = m.M
	Yf = *(*int32)(unsafe.Add(a, uint32(pH)))
	if 1073741823 < Yf {
		goto jS
	}
	Yg = Yf + -1
	*(*int32)(unsafe.Add(a, uint32(pH))) = Yg
	if Yg != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, pH)
	a = m.M
jS:
	if a4 == 0 {
		vY = Ye
		vZ = aT
		goto jP
	}
	aXy = m.G1
	aXz = *(*int32)(unsafe.Add(a, uint32(aXy)+uint32(_consts[439])))
	pI = Fn10859(m, aXz)
	a = m.M
	if pI == 0 {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXA = m.G1
	aXB = *(*int32)(unsafe.Add(a, uint32(aXA)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXB
	bh = Fn10857(m, pI, b+52, -2147483647)
	a = m.M
	Yh = *(*int32)(unsafe.Add(a, uint32(pI)))
	if 1073741823 < Yh {
		goto jU
	}
	Yi = Yh + -1
	*(*int32)(unsafe.Add(a, uint32(pI))) = Yi
	if Yi != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, pI)
	a = m.M
jU:
	if bh == 0 {
		goto jT
	}
	aXC = m.G1
	aXD = *(*int32)(unsafe.Add(a, uint32(aXC)+uint32(_consts[439])))
	pJ = Fn10859(m, aXD)
	a = m.M
	if pJ != 0 {
		goto v2
	}
	Yj = 0
	aaf = Yj
	aag = Yj
v3:
	jH = 0
	alL = 2409
	alM = jH
	alN = aaf
	alO = jH
	alP = bh
	alQ = aag
	alR = jH
	alS = jH
	alT = jH
	alU = a4
	alV = jH
	alW = x
	alX = aT
	alY = jH
	goto lt
jT:
	pY = 0
	sW = 2409
	sX = pY
	sY = a4
	sZ = pY
	s0 = pY
	s1 = pY
	s2 = x
	s3 = aT
	s4 = pY
	goto lk
v2:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXE = m.G1
	aXF = *(*int32)(unsafe.Add(a, uint32(aXE)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXF
	bn = Fn10857(m, pJ, b+52, -2147483647)
	a = m.M
	Yk = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if 1073741823 < Yk {
		goto jV
	}
	Yl = Yk + -1
	*(*int32)(unsafe.Add(a, uint32(pJ))) = Yl
	if Yl != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, pJ)
	a = m.M
jV:
	if bn == 0 {
		Ym = 0
		aaf = Ym
		aag = Ym
		goto v3
	}
	aXG = m.G1
	aXH = *(*int32)(unsafe.Add(a, uint32(aXG)+uint32(_consts[439])))
	pK = Fn10859(m, aXH)
	a = m.M
	if pK == 0 {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXI = m.G1
	aXJ = *(*int32)(unsafe.Add(a, uint32(aXI)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXJ
	bo = Fn10857(m, pK, b+52, -2147483647)
	a = m.M
	Yn = *(*int32)(unsafe.Add(a, uint32(pK)))
	if 1073741823 < Yn {
		goto jX
	}
	Yo = Yn + -1
	*(*int32)(unsafe.Add(a, uint32(pK))) = Yo
	if Yo != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, pK)
	a = m.M
jX:
	if bo == 0 {
		goto jW
	}
	aXK = m.G1
	aXL = *(*int32)(unsafe.Add(a, uint32(aXK)+uint32(_consts[439])))
	pL = Fn10859(m, aXL)
	a = m.M
	if pL == 0 {
		goto jY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXM = m.G1
	aXN = *(*int32)(unsafe.Add(a, uint32(aXM)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXN
	bF = Fn10857(m, pL, b+52, -2147483647)
	a = m.M
	Yp = *(*int32)(unsafe.Add(a, uint32(pL)))
	if 1073741823 < Yp {
		goto jZ
	}
	Yq = Yp + -1
	*(*int32)(unsafe.Add(a, uint32(pL))) = Yq
	if Yq != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, pL)
	a = m.M
jZ:
	if bF == 0 {
		goto jY
	}
	Yr = 2411
	aXO = m.G1
	aXP = *(*int32)(unsafe.Add(a, uint32(aXO)+uint32(_consts[439])))
	pM = Fn10859(m, aXP)
	a = m.M
	if pM != 0 {
		goto v4
	}
	jA = 0
	me = Yr
	mf = bF
	mg = jA
	mh = jA
	mi = jA
	mj = bh
	mk = jA
	ml = jA
	mm = bn
	mn = bo
	mo = a4
	mp = jA
	mq = x
	mr = aT
	ms = jA
	goto y
j0:
	l4 = 0
	gQ = 2410
	gR = aaa
	gS = aab
	gT = aac
	gU = bh
	gV = aad
	gW = l4
	gX = l4
	gY = bn
	gZ = aae
	g0 = a4
	g1 = l4
	g2 = l4
	g3 = l4
	g4 = x
	g5 = aT
	g6 = l4
	goto z
jW:
	pX = 0
	aaa = pX
	aab = pX
	aac = pX
	aad = pX
	aae = pX
	goto j0
jY:
	sN = 0
	aaa = sN
	aab = sN
	aac = sN
	aad = sN
	aae = bo
	goto j0
v4:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXQ = m.G1
	aXR = *(*int32)(unsafe.Add(a, uint32(aXQ)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXR
	b0 = Fn10857(m, pM, b+52, -2147483647)
	a = m.M
	Ys = *(*int32)(unsafe.Add(a, uint32(pM)))
	if 1073741823 < Ys {
		goto j1
	}
	Yt = Ys + -1
	*(*int32)(unsafe.Add(a, uint32(pM))) = Yt
	if Yt != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, pM)
	a = m.M
j1:
	if b0 != 0 {
		goto v5
	}
	sL = 0
	Z6 = sL
	Z7 = sL
	Z8 = sL
	Z9 = sL
v6:
	vX = 0
	me = Yr
	mf = bF
	mg = Z6
	mh = Z7
	mi = Z8
	mj = bh
	mk = Z9
	ml = vX
	mm = bn
	mn = bo
	mo = a4
	mp = vX
	mq = x
	mr = aT
	ms = vX
	goto y
v5:
	aXS = m.G1
	aXT = *(*int32)(unsafe.Add(a, uint32(aXS)+uint32(_consts[439])))
	pN = Fn10859(m, aXT)
	a = m.M
	if pN == 0 {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXU = m.G1
	aXV = *(*int32)(unsafe.Add(a, uint32(aXU)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXV
	cB = Fn10857(m, pN, b+52, -2147483647)
	a = m.M
	Yu = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 1073741823 < Yu {
		goto j3
	}
	Yv = Yu + -1
	*(*int32)(unsafe.Add(a, uint32(pN))) = Yv
	if Yv != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, pN)
	a = m.M
j3:
	if cB == 0 {
		goto j2
	}
	aXW = m.G1
	aXX = *(*int32)(unsafe.Add(a, uint32(aXW)+uint32(_consts[439])))
	pO = Fn10859(m, aXX)
	a = m.M
	if pO == 0 {
		goto j4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXY = m.G1
	aXZ = *(*int32)(unsafe.Add(a, uint32(aXY)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXZ
	dA = Fn10857(m, pO, b+52, -2147483647)
	a = m.M
	Yw = *(*int32)(unsafe.Add(a, uint32(pO)))
	if 1073741823 < Yw {
		goto j5
	}
	Yx = Yw + -1
	*(*int32)(unsafe.Add(a, uint32(pO))) = Yx
	if Yx != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, pO)
	a = m.M
j5:
	if dA == 0 {
		goto j4
	}
	aX0 = m.G1
	aX1 = *(*int32)(unsafe.Add(a, uint32(aX0)+uint32(_consts[439])))
	pP = Fn10859(m, aX1)
	a = m.M
	if pP == 0 {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aX2 = m.G1
	aX3 = *(*int32)(unsafe.Add(a, uint32(aX2)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX3
	e0 = Fn10857(m, pP, b+52, -2147483647)
	a = m.M
	Yy = *(*int32)(unsafe.Add(a, uint32(pP)))
	if 1073741823 < Yy {
		goto j7
	}
	Yz = Yy + -1
	*(*int32)(unsafe.Add(a, uint32(pP))) = Yz
	if Yz != 0 {
		goto j7
	}
	m.Env.X_Py_Dealloc(m, pP)
	a = m.M
j7:
	if e0 == 0 {
		goto j6
	}
	aX4 = m.G1
	aX5 = *(*int32)(unsafe.Add(a, uint32(aX4)+uint32(_consts[439])))
	pQ = Fn10859(m, aX5)
	a = m.M
	if pQ == 0 {
		goto j8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aX6 = m.G1
	aX7 = *(*int32)(unsafe.Add(a, uint32(aX6)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX7
	e1 = Fn10857(m, pQ, b+52, -2147483647)
	a = m.M
	YA = *(*int32)(unsafe.Add(a, uint32(pQ)))
	if 1073741823 < YA {
		goto j9
	}
	YB = YA + -1
	*(*int32)(unsafe.Add(a, uint32(pQ))) = YB
	if YB != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, pQ)
	a = m.M
j9:
	if e1 == 0 {
		goto j8
	}
	aX8 = m.G1
	aX9 = *(*int32)(unsafe.Add(a, uint32(aX8)+uint32(_consts[439])))
	pR = Fn10859(m, aX9)
	a = m.M
	if pR == 0 {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aYa = m.G1
	aYb = *(*int32)(unsafe.Add(a, uint32(aYa)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aYb
	gB = Fn10857(m, pR, b+52, -2147483647)
	a = m.M
	YC = *(*int32)(unsafe.Add(a, uint32(pR)))
	if 1073741823 < YC {
		goto kb
	}
	YD = YC + -1
	*(*int32)(unsafe.Add(a, uint32(pR))) = YD
	if YD != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, pR)
	a = m.M
kb:
	if gB == 0 {
		goto ka
	}
	aYc = m.G1
	aYd = *(*int32)(unsafe.Add(a, uint32(aYc)+uint32(_consts[439])))
	pS = Fn10859(m, aYd)
	a = m.M
	if pS == 0 {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aYe = m.G1
	aYf = *(*int32)(unsafe.Add(a, uint32(aYe)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aYf
	gC = Fn10857(m, pS, b+52, -2147483647)
	a = m.M
	YE = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 1073741823 < YE {
		goto kd
	}
	YF = YE + -1
	*(*int32)(unsafe.Add(a, uint32(pS))) = YF
	if YF != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, pS)
	a = m.M
kd:
	if gC == 0 {
		goto kc
	}
	aYg = m.G1
	aYh = *(*int32)(unsafe.Add(a, uint32(aYg)+uint32(_consts[439])))
	pT = Fn10859(m, aYh)
	a = m.M
	if pT == 0 {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aYi = m.G1
	aYj = *(*int32)(unsafe.Add(a, uint32(aYi)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aYj
	jB = Fn10857(m, pT, b+52, -2147483647)
	a = m.M
	YG = *(*int32)(unsafe.Add(a, uint32(pT)))
	if 1073741823 < YG {
		goto kf
	}
	YH = YG + -1
	*(*int32)(unsafe.Add(a, uint32(pT))) = YH
	if YH != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, pT)
	a = m.M
kf:
	if jB == 0 {
		goto ke
	}
	aYk = m.G1
	aYl = *(*int32)(unsafe.Add(a, uint32(aYk)+uint32(_consts[439])))
	pU = Fn10859(m, aYl)
	a = m.M
	if pU != 0 {
		goto v7
	}
	YI = 0
	YL = YI
	YM = YI
v8:
	E = 2415
	z = bF
	F = b0
	G = jB
	H = gC
	I = bh
	J = e1
	K = gB
	L = dA
	N = bn
	O = bo
	P = a4
	Q = YL
	R = e0
	S = cB
	T = x
	U = aT
	V = YM
	goto c
j2:
	vW = 0
	Z6 = b0
	Z7 = vW
	Z8 = vW
	Z9 = vW
	goto v6
j4:
	gI = 0
	E = 2412
	z = bF
	F = b0
	G = gI
	H = gI
	I = bh
	J = gI
	K = gI
	L = gI
	N = bn
	O = bo
	P = a4
	Q = gI
	R = gI
	S = cB
	T = x
	U = aT
	V = gI
	goto c
j6:
	jG = 0
	E = 2412
	z = bF
	F = b0
	G = jG
	H = jG
	I = bh
	J = jG
	K = jG
	L = dA
	N = bn
	O = bo
	P = a4
	Q = jG
	R = jG
	S = cB
	T = x
	U = aT
	V = jG
	goto c
kg:
	sM = 0
	E = 2413
	z = bF
	F = b0
	G = Z4
	H = sM
	I = bh
	J = Z5
	K = sM
	L = dA
	N = bn
	O = bo
	P = a4
	Q = sM
	R = e0
	S = cB
	T = x
	U = aT
	V = sM
	goto c
j8:
	Z3 = 0
	Z4 = Z3
	Z5 = Z3
	goto kg
ka:
	Z4 = 0
	Z5 = e1
	goto kg
kh:
	Z2 = 0
	E = 2414
	z = bF
	F = b0
	G = Z0
	H = Z1
	I = bh
	J = e1
	K = gB
	L = dA
	N = bn
	O = bo
	P = a4
	Q = Z2
	R = e0
	S = cB
	T = x
	U = aT
	V = Z2
	goto c
kc:
	ZZ = 0
	Z0 = ZZ
	Z1 = ZZ
	goto kh
ke:
	Z0 = 0
	Z1 = gC
	goto kh
v9:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jB
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gC
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gB
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aT
	jC = Fn10863(m, b+48, 15)
	a = m.M
	if jC != 0 {
		goto wa
	}
	E = 2407
	z = bF
	F = b0
	G = jB
	H = gC
	I = bh
	J = e1
	K = gB
	L = dA
	N = bn
	O = bo
	P = a4
	Q = l3
	R = e0
	S = cB
	T = x
	U = aT
	V = vQ
	goto c
v7:
	vQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vQ
	aYm = m.G1
	aYn = *(*int32)(unsafe.Add(a, uint32(aYm)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aYn
	l3 = Fn10857(m, pU, b+52, -2147483647)
	a = m.M
	YJ = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < YJ {
		goto ki
	}
	YK = YJ + -1
	*(*int32)(unsafe.Add(a, uint32(pU))) = YK
	if YK != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
ki:
	if l3 != 0 {
		goto v9
	}
	YL = 0
	YM = vQ
	goto v8
wa:
	YN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < YN {
		goto kj
	}
	YO = YN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = YO
	if YO != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
kj:
	YP = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < YP {
		goto kk
	}
	YQ = YP + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = YQ
	if YQ != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
kk:
	YR = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < YR {
		goto kl
	}
	YS = YR + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = YS
	if YS != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
kl:
	YT = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < YT {
		goto km
	}
	YU = YT + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = YU
	if YU != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
km:
	YV = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < YV {
		goto kn
	}
	YW = YV + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = YW
	if YW != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
kn:
	YX = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < YX {
		goto ko
	}
	YY = YX + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = YY
	if YY != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ko:
	YZ = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < YZ {
		goto kp
	}
	Y0 = YZ + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = Y0
	if Y0 != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
kp:
	Y1 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < Y1 {
		goto kq
	}
	Y2 = Y1 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = Y2
	if Y2 != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
kq:
	Y3 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Y3 {
		goto kr
	}
	Y4 = Y3 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = Y4
	if Y4 != 0 {
		goto kr
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
kr:
	Y5 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < Y5 {
		goto ks
	}
	Y6 = Y5 + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = Y6
	if Y6 != 0 {
		goto ks
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
ks:
	Y7 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < Y7 {
		goto kt
	}
	Y8 = Y7 + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = Y8
	if Y8 != 0 {
		goto kt
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
kt:
	Y9 = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < Y9 {
		goto ku
	}
	Za = Y9 + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = Za
	if Za != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
ku:
	Zb = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < Zb {
		goto kv
	}
	Zc = Zb + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = Zc
	if Zc != 0 {
		goto kv
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
kv:
	Zd = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < Zd {
		goto kw
	}
	Ze = Zd + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = Ze
	if Ze != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
kw:
	Zf = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < Zf {
		goto kx
	}
	Zg = Zf + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = Zg
	if Zg != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
kx:
	aYo = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aYp = m.G23
	aYq = m.G1
	Zh = *(*int32)(unsafe.Add(a, uint32(aYq)+uint32(_consts[481])))
	if aYo != aYp {
		goto wb
	}
	aYr = m.Env.PyDict_SetItem(m, x, Zh, jC)
	a = m.M
	Zi = aYr
wc:
	if 0 <= Zi {
		goto wd
	}
	bH = 2407
	bI = jC
	bJ = x
	goto k
wb:
	aYs = m.Env.PyObject_SetItem(m, x, Zh, jC)
	a = m.M
	Zi = aYs
	goto wc
wd:
	Zj = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < Zj {
		goto ky
	}
	Zk = Zj + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = Zk
	if Zk != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
ky:
	vR = 2418
	aYt = m.G1
	aYu = *(*int32)(unsafe.Add(a, uint32(aYt)+uint32(_consts[439])))
	pV = Fn10859(m, aYu)
	a = m.M
	if pV == 0 {
		jJ = vR
		jK = x
		goto u
	}
	Zl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Zl
	aYv = m.G1
	aYw = *(*int32)(unsafe.Add(a, uint32(aYv)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aYw
	jD = Fn10857(m, pV, b+52, -2147483647)
	a = m.M
	Zm = *(*int32)(unsafe.Add(a, uint32(pV)))
	if 1073741823 < Zm {
		goto kz
	}
	Zn = Zm + -1
	*(*int32)(unsafe.Add(a, uint32(pV))) = Zn
	if Zn != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, pV)
	a = m.M
kz:
	if jD == 0 {
		bH = vR
		bI = Zl
		bJ = x
		goto k
	}
	aYx = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aYy = m.G23
	aYz = m.G1
	Zo = *(*int32)(unsafe.Add(a, uint32(aYz)+uint32(_consts[483])))
	if aYx != aYy {
		goto we
	}
	aYA = m.Env.PyDict_SetItem(m, x, Zo, jD)
	a = m.M
	Zp = aYA
wf:
	if 0 <= Zp {
		goto wg
	}
	vS = 0
	g7 = vR
	g8 = jD
	g9 = vS
	ha = vS
	hb = vS
	hc = x
	goto A
we:
	aYB = m.Env.PyObject_SetItem(m, x, Zo, jD)
	a = m.M
	Zp = aYB
	goto wf
wg:
	Zq = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < Zq {
		goto kA
	}
	Zr = Zq + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = Zr
	if Zr != 0 {
		goto kA
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
kA:
	Zs = m.G1
	aYC = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[4])))
	aYD = *(*int32)(unsafe.Add(a, uint32(Zs)+uint32(_consts[447])))
	Zt = 2374
	aYE = m.G10
	jE = Fn10855(m, aYE, aYD, aYC, x)
	a = m.M
	if jE == 0 {
		jJ = Zt
		jK = x
		goto u
	}
	aYF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jE)
	a = m.M
	Zu = m.G1
	aYG = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[1])))
	aYH = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[447])))
	aYI = m.Env.PyDict_SetItem(m, aYG, aYH, jE)
	a = m.M
	if aYI < 0 {
		bH = Zt
		bI = jE
		bJ = x
		goto k
	}
	Zv = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < Zv {
		goto kB
	}
	Zw = Zv + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = Zw
	if Zw != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
kB:
	Zx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Zx {
		goto kC
	}
	Zy = Zx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = Zy
	if Zy != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
kC:
	aYJ = m.G1
	aYK = *(*int32)(unsafe.Add(a, uint32(aYJ)+uint32(_consts[447])))
	gD = Fn10859(m, aYK)
	a = m.M
	if gD == 0 {
		A = 1
		B = 2421
		goto b
	}
	Zz = 2421
	aYL = m.G1
	aYM = *(*int32)(unsafe.Add(a, uint32(aYL)+uint32(_consts[364])))
	gE = Fn10859(m, aYM)
	a = m.M
	if gE == 0 {
		jJ = Zz
		jK = gD
		goto u
	}
	aYN = m.G1
	ZA = *(*int32)(unsafe.Add(a, uint32(aYN)+uint32(_consts[224])))
	aYO = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	ZB = *(*int32)(unsafe.Add(a, uint32(aYO)+76))
	if ZB == 0 {
		goto wh
	}
	aYP = m.T0[ZB].(func(*base.Module, int32, int32, int32) int32)(m, gE, ZA, gD)
	a = m.M
	ZC = aYP
wi:
	if ZC < 0 {
		bH = Zz
		bI = gE
		bJ = gD
		goto k
	}
	ZD = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < ZD {
		goto kD
	}
	ZE = ZD + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = ZE
	if ZE != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
kD:
	ZF = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < ZF {
		goto kE
	}
	ZG = ZF + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = ZG
	if ZG != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
kE:
	aYR = m.G1
	aYS = *(*int32)(unsafe.Add(a, uint32(aYR)+uint32(_consts[447])))
	gF = Fn10859(m, aYS)
	a = m.M
	if gF != 0 {
		goto wj
	}
	A = 1
	B = 2422
	goto b
wh:
	aYQ = m.Env.PyObject_SetAttr(m, gE, ZA, gD)
	a = m.M
	ZC = aYQ
	goto wi
wj:
	aYT = m.G1
	aYU = *(*int32)(unsafe.Add(a, uint32(aYT)+uint32(_consts[439])))
	gG = Fn10859(m, aYU)
	a = m.M
	if gG == 0 {
		tg = 2422
		th = gF
		goto ln
	}
	aYV = m.G1
	ZH = *(*int32)(unsafe.Add(a, uint32(aYV)+uint32(_consts[224])))
	aYW = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	ZI = *(*int32)(unsafe.Add(a, uint32(aYW)+76))
	if ZI == 0 {
		goto wk
	}
	aYX = m.T0[ZI].(func(*base.Module, int32, int32, int32) int32)(m, gG, ZH, gF)
	a = m.M
	ZJ = aYX
wl:
	if 0 <= ZJ {
		goto wm
	}
	bH = 2422
	bI = gF
	bJ = gG
	goto k
wk:
	aYY = m.Env.PyObject_SetAttr(m, gG, ZH, gF)
	a = m.M
	ZJ = aYY
	goto wl
wm:
	ZK = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < ZK {
		goto kF
	}
	ZL = ZK + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = ZL
	if ZL != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
kF:
	ZM = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < ZM {
		goto kG
	}
	ZN = ZM + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = ZN
	if ZN != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
kG:
	vT = 0
	pW = m.G1
	aYZ = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[484])))
	aY0 = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[18])))
	aY1 = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[1])))
	aY2 = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[485])))
	jF = Fn10856(m, pW+857504, vT, aYZ, vT, aY0, aY1, aY2)
	a = m.M
	if jF == 0 {
		A = 1
		B = 2425
		goto b
	}
	aY3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jF)
	a = m.M
	ZO = m.G1
	aY4 = *(*int32)(unsafe.Add(a, uint32(ZO)+uint32(_consts[1])))
	aY5 = *(*int32)(unsafe.Add(a, uint32(ZO)+uint32(_consts[484])))
	aY6 = m.Env.PyDict_SetItem(m, aY4, aY5, jF)
	a = m.M
	if !(0 <= aY6) {
		bH = 2425
		bI = vT
		bJ = jF
		goto k
	}
	ZP = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < ZP {
		goto kH
	}
	ZQ = ZP + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = ZQ
	if ZQ != 0 {
		goto kH
	}
	m.Env.X_Py_Dealloc(m, jF)
	a = m.M
kH:
	gH = m.Env.PyDict_New(m)
	a = m.M
	if gH == 0 {
		goto e
	}
	ZR = 0
	ZS = m.G1
	aY7 = *(*int32)(unsafe.Add(a, uint32(ZS)+uint32(_consts[486])))
	aY8 = *(*int32)(unsafe.Add(a, uint32(ZS)+uint32(_consts[487])))
	aY9 = m.Env.PyDict_SetItem(m, gH, aY7, aY8)
	a = m.M
	if aY9 < ZR {
		vU = ZR
		goto ah
	}
	ZT = 0
	ZU = m.G1
	aZa = *(*int32)(unsafe.Add(a, uint32(ZU)+uint32(_consts[488])))
	aZb = *(*int32)(unsafe.Add(a, uint32(ZU)+uint32(_consts[489])))
	aZc = m.Env.PyDict_SetItem(m, gH, aZa, aZb)
	a = m.M
	if aZc < ZT {
		vU = ZT
		goto ah
	}
	ZV = 0
	ZW = m.G1
	aZd = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[1])))
	aZe = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[490])))
	aZf = m.Env.PyDict_SetItem(m, aZd, aZe, gH)
	a = m.M
	if aZf < ZV {
		vU = ZV
		goto ah
	}
	ZX = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < ZX {
		goto m
	}
	ZY = ZX + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = ZY
	if ZY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
	goto m
ah:
	vV = 0
	g7 = 1
	g8 = vU
	g9 = vV
	ha = vV
	hb = vV
	hc = gH
	goto A
kM:
	aZn = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZn != 0 {
		goto m
	}
	aZo = m.G1
	aZp = m.G3
	aZq = *(*int32)(unsafe.Add(a, uint32(aZp)))
	m.Env.PyErr_SetString(m, aZq, aZo+16246)
	a = m.M
	goto m
kO:
	anO = 0
	goto kP
}
