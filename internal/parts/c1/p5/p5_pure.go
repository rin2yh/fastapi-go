//go:build !arm64 && !amd64

package p5

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p4"
	"unsafe"
)

func Fn11721(m *base.Module, l0 int32) int32 {
	a := m.M
	var anR, b, anS, xF, anT, anU, anV, xG, xH, rK, tk, xI, xJ, xK, xL, xM int32
	var xN, tl, anW, anX, anY, anZ, tm, xO, tn, xP, an0, xQ, to, an1, xR, an2 int32
	var xS, xT, xU, xV, xW, xX, xY, tp, br, mt, xZ, x0, tq, an3, an4, ko int32
	var rL, hd, an5, an6, x1, x2, an7, x3, x4, tr, mu, an8, an9, ts, rM, tt int32
	var tu, rN, rO, tv, tw, rP, tx, aoa, aob, x5, x6, rQ, aoc, rR, x7, x8 int32
	var aod, x9, ya, ty, rS, yb, aoe, yc, yd, tz, tA, ye, yf, yg, yh, yi int32
	var tB, aof, aog, aoh, yj, aoi, kp, rT, tC, aoj, aok, aol, yk, yl, aom, aon int32
	var ym, mv, yn, yo, yp, yq, aoo, aop, yr, aoq, aor, tD, aos, ys, aot, aou int32
	var aov, tE, aow, aox, aoy, aoz, tF, aoA, aoB, yt, aoC, aoD, aoE, aoF, aoG, aoH int32
	var aoI, aoJ, aoK, aoL, aoM, aoN, aoO, aoP, aoQ, aoR, aoS, aoT, aoU, aoV, aoW, aoX int32
	var aoY, aoZ, ao0, ao1, fi, ao2, ao3, ao4, yu, kq, yv, yw, ao5, ao6, ao7, yx int32
	var yy, tG, ao8, ao9, apa, apb, tH, apc, apd, ape, apf, apg, aph, aU, yz, rU int32
	var bs, yA, yB, yC, cR, yD, tI, yE, api, apj, dQ, yF, apk, apl, yG, yH int32
	var apm, apn, he, apo, yI, yJ, app, apq, apr, yK, yL, yM, yN, yO, yP, yQ int32
	var yR, aps, apt, aV, yS, bt, yT, yU, cS, tJ, yV, apu, apv, dR, yW, apw int32
	var apx, yX, yY, yZ, apy, apz, hf, apA, y0, y1, apB, apC, apD, y2, y3, y4 int32
	var y5, y6, y7, y8, y9, tK, mw, apE, apF, apG, apH, hg, apI, za, apJ, apK int32
	var apL, zb, zc, mx, zd, apM, apN, apO, apP, fj, apQ, apR, tL, ze, zf, zg int32
	var apS, apT, apU, zh, zi, tM, my, apV, apW, apX, apY, hh, apZ, zj, ap0, ap1 int32
	var ap2, zk, zl, tN, mz, ap3, ap4, ap5, ap6, hi, ap7, zm, ap8, ap9, aqa, zn int32
	var zo, tO, mA, aqb, aqc, aqd, aqe, hj, aqf, zp, aqg, aqh, aqi, zq, zr, tP int32
	var mB, aqj, aqk, aql, aqm, hk, aqn, zs, aqo, aqp, aqq, zt, zu, tQ, mC, aqr int32
	var aqs, aqt, aqu, hl, aqv, zv, aqw, aqx, aqy, zw, zx, tR, mD, aqz, aqA, aqB int32
	var aqC, hm, aqD, zy, aqE, aqF, aqG, zz, zA, tS, mE, aqH, aqI, aqJ, aqK, hn int32
	var aqL, zB, aqM, aqN, aqO, zC, zD, tT, mF, aqP, aqQ, aqR, aqS, ho, aqT, zE int32
	var aqU, aqV, aqW, zF, zG, tU, mG, aqX, aqY, aqZ, aq0, hp, aq1, zH, aq2, aq3 int32
	var aq4, zI, zJ, tV, mH, aq5, aq6, aq7, aq8, hq, aq9, zK, ara, arb, arc, zL int32
	var zM, rV, ard, zN, are, arf, u, arg, arh, zO, zP, zQ, ari, arj, zR, zS int32
	var mI, tW, ark, arl, arm, arn, kr, aro, arp, arq, hr, zT, zU, arr, ars, art int32
	var zV, aru, arv, zW, zX, zY, zZ, mJ, tX, arw, arx, ary, arz, ks, arA, arB int32
	var arC, hs, z0, z1, arD, arE, arF, z2, arG, arH, z3, z4, z5, z6, mK, tY int32
	var arI, arJ, arK, arL, kt, arM, arN, arO, ht, z7, z8, arP, arQ, arR, z9, arS int32
	var arT, Aa, Ab, Ac, Ad, tZ, mL, arU, arV, arW, arX, fk, arY, arZ, ar0, ar1 int32
	var Ae, ar2, ar3, Af, Ag, Ah, Ai, t0, mM, ar4, ar5, ar6, ar7, fl, ar8, ar9 int32
	var asa, asb, Aj, asc, asd, Ak, Al, Am, An, Ao, mN, ase, asf, asg, ash, hu int32
	var asi, hv, Ap, Aq, asj, ask, asl, Ar, asm, asn, As, At, Au, Av, Aw, mO int32
	var aso, asp, asq, asr, hw, ass, hx, Ax, Ay, ast, asu, asv, Az, asw, asx, AA int32
	var AB, AC, AD, AE, mP, asy, asz, asA, asB, hy, asC, hz, AF, AG, asD, asE int32
	var asF, AH, asG, asH, AI, AJ, AK, AL, AM, mQ, asI, asJ, asK, asL, hA, asM int32
	var hB, AN, AO, asN, asO, asP, AP, asQ, asR, AQ, AR, AS, AT, AU, mR, asS int32
	var asT, asU, asV, hC, asW, hD, AV, AW, asX, asY, asZ, AX, as0, as1, AY, AZ int32
	var A0, A1, A2, mS, as2, as3, as4, as5, hE, as6, hF, A3, A4, as7, as8, as9 int32
	var A5, ata, atb, A6, A7, A8, A9, t1, mT, atc, atd, ate, atf, fm, atg, ath int32
	var ati, atj, Ba, atk, atl, Bb, Bc, Bd, Be, Bf, atm, atn, ato, hG, atp, Bg int32
	var Bh, atq, atr, ats, Bi, Bj, Bk, Bl, Bm, att, atu, atv, atw, atx, aty, ku int32
	var aW, Bn, Bo, Bp, t2, ay, Bq, Br, aB, t3, Bs, atz, atA, C, aM, aN int32
	var aO, aP, hH, Bt, atB, atC, Bu, Bv, t4, Bw, aK, atD, atE, Bx, By, Bz int32
	var atF, atG, BA, BB, t5, mU, atH, atI, atJ, atK, fn, atL, atM, atN, atO, BC int32
	var atP, atQ, BD, BE, BF, BG, t6, mV, atR, atS, atT, atU, fo, atV, atW, atX int32
	var atY, BH, atZ, at0, BI, BJ, BK, BL, t7, mW, at1, at2, at3, at4, fp, at5 int32
	var at6, at7, at8, BM, at9, aua, BN, BO, BP, BQ, t8, mX, aub, auc, aud, aue int32
	var fq, auf, aug, auh, aui, BR, auj, auk, BS, BT, BU, BV, t9, mY, aul, aum int32
	var aun, auo, fr, aup, auq, aur, aus, BW, aut, auu, BX, BY, BZ, B0, ua, mZ int32
	var auv, auw, aux, auy, fs, auz, auA, auB, auC, B1, auD, auE, B2, B3, B4, B5 int32
	var ub, m0, auF, auG, auH, auI, ft, auJ, auK, auL, auM, B6, auN, auO, B7, B8 int32
	var B9, Ca, uc, m1, auP, auQ, auR, auS, fu, auT, auU, auV, auW, Cb, auX, auY int32
	var Cc, Cd, Ce, Cf, ud, m2, auZ, au0, au1, au2, fv, au3, au4, au5, au6, Cg int32
	var au7, au8, Ch, Ci, Cj, Ck, ue, m3, au9, ava, avb, avc, fw, avd, ave, avf int32
	var avg, Cl, avh, avi, Cm, Cn, Co, Cp, uf, m4, avj, avk, avl, avm, dS, avn int32
	var avo, avp, avq, avr, Cq, avs, avt, Cr, Cs, Ct, Cu, ug, avu, avv, dT, avw int32
	var avx, avy, fx, avz, Cv, avA, Cw, avB, avC, kv, Cx, Cy, Cz, CA, kw, CB int32
	var CC, CD, CE, CF, CG, avD, avE, avF, CH, CI, CJ, CK, CL, CM, CN, CO int32
	var CP, CQ, avG, avH, kx, bc, bi, CR, CS, CT, Y, bu, CU, CV, Z, CW int32
	var uh, CX, avI, avJ, c, CY, CZ, C0, avK, avL, C1, C2, C3, rW, m5, avM int32
	var avN, avO, avP, fy, avQ, avR, avS, avT, C4, avU, avV, C5, C6, C7, C8, C9 int32
	var rX, m6, avW, avX, avY, avZ, fz, av0, av1, av2, av3, Da, av4, av5, Db, Dc int32
	var Dd, De, Df, rY, m7, av6, av7, av8, av9, fA, awa, awb, awc, awd, Dg, awe int32
	var awf, Dh, Di, Dj, Dk, Dl, rZ, m8, awg, awh, awi, awj, fB, awk, awl, awm int32
	var awn, Dm, awo, awp, Dn, Do, Dp, Dq, Dr, r0, m9, awq, awr, aws, awt, fC int32
	var awu, awv, aww, awx, Ds, awy, awz, Dt, Du, Dv, Dw, Dx, r1, na, awA, awB int32
	var awC, awD, fD, awE, awF, awG, awH, Dy, awI, awJ, Dz, DA, DB, DC, DD, r2 int32
	var nb, awK, awL, awM, awN, fE, awO, awP, awQ, awR, DE, awS, awT, DF, DG, DH int32
	var DI, DJ, r3, nc, awU, awV, awW, awX, fF, awY, awZ, aw0, aw1, DK, aw2, aw3 int32
	var DL, DM, DN, DO, DP, r4, nd, aw4, aw5, aw6, aw7, fG, aw8, aw9, axa, axb int32
	var DQ, axc, axd, DR, DS, DT, DU, DV, r5, ne, axe, axf, axg, axh, fH, axi int32
	var axj, axk, axl, DW, axm, axn, DX, DY, DZ, D0, nf, ui, axo, axp, fI, axq int32
	var D1, axr, D2, axs, axt, hI, D3, D4, uj, ng, axu, axv, axw, axx, ky, r6 int32
	var axy, hJ, D5, D6, D7, D8, axz, axA, axB, D9, axC, axD, Ea, Eb, dU, dV int32
	var dW, dX, kz, Ec, Ed, nh, uk, axE, axF, fJ, axG, Ee, axH, Ef, axI, axJ int32
	var hK, Eg, Eh, ul, ni, axK, axL, axM, axN, kA, axO, hL, Ei, Ej, Ek, El int32
	var axP, axQ, axR, Em, axS, axT, En, Eo, Ep, Eq, um, r7, nj, axU, axV, axW int32
	var axX, kB, axY, Er, axZ, ax0, hM, Es, Et, ax1, ax2, ax3, Eu, ax4, ax5, Ev int32
	var Ew, Ex, Ey, un, r8, nk, ax6, ax7, ax8, ax9, kC, aya, Ez, ayb, ayc, hN int32
	var EA, EB, ayd, aye, ayf, EC, ayg, ayh, ED, EE, EF, EG, uo, r9, nl, ayi int32
	var ayj, ayk, ayl, kD, aym, EH, ayn, ayo, hO, EI, EJ, ayp, ayq, ayr, EK, ays int32
	var ayt, EL, EM, EN, EO, up, sa, nm, ayu, ayv, ayw, ayx, kE, ayy, EP, ayz int32
	var ayA, hP, EQ, ER, ayB, ayC, ayD, ES, ayE, ayF, ET, EU, EV, EW, uq, sb int32
	var nn, ayG, ayH, ayI, ayJ, kF, ayK, EX, ayL, ayM, hQ, EY, EZ, ayN, ayO, ayP int32
	var E0, ayQ, ayR, E1, E2, E3, ur, sc, no, ayS, ayT, ayU, ayV, kG, ayW, E4 int32
	var ayX, ayY, hR, E5, E6, ayZ, ay0, ay1, E7, ay2, ay3, E8, E9, Fa, Fb, sd int32
	var np, ay4, ay5, ay6, ay7, fK, ay8, ay9, aza, azb, Fc, azc, azd, Fd, Fe, Ff int32
	var Fg, se, nq, aze, azf, azg, azh, fL, azi, azj, azk, azl, Fh, azm, azn, Fi int32
	var Fj, Fk, Fl, sf, nr, azo, azp, azq, azr, fM, azs, azt, azu, azv, Fm, azw int32
	var azx, Fn, Fo, Fp, Fq, sg, ns, azy, azz, azA, azB, dY, azC, azD, us, Fr int32
	var azE, azF, azG, Fs, azH, azI, Ft, Fu, Fv, Fw, sh, nt, azJ, azK, azL, azM int32
	var dZ, azN, azO, ut, Fx, azP, azQ, azR, Fy, azS, azT, Fz, FA, FB, uu, si int32
	var nu, azU, azV, azW, azX, kH, azY, FC, azZ, az0, hS, FD, FE, az1, az2, az3 int32
	var FF, az4, az5, FG, FH, FI, uv, uw, nv, az6, az7, az8, az9, kI, aAa, FJ int32
	var aAb, aAc, hT, FK, FL, aAd, aAe, aAf, FM, aAg, aAh, FN, FO, FP, FQ, sj int32
	var nw, aAi, aAj, aAk, aAl, fN, aAm, aAn, aAo, aAp, FR, aAq, aAr, FS, FT, FU int32
	var FV, sk, nx, aAs, aAt, aAu, aAv, fO, aAw, aAx, aAy, aAz, FW, aAA, aAB, FX int32
	var FY, FZ, sl, ny, aAC, aAD, aAE, aAF, kJ, aAG, F0, aAH, aAI, hU, F1, F2 int32
	var aAJ, aAK, aAL, F3, aAM, aAN, F4, F5, F6, ux, nz, aAO, aAP, aAQ, aAR, kK int32
	var bv, aAS, F7, aAT, aAU, hV, F8, F9, aAV, aAW, aAX, Ga, aAY, aAZ, Gb, Gc int32
	var Gd, sm, nA, aA0, aA1, aA2, aA3, kL, aA4, Ge, aA5, aA6, hW, Gf, Gg, aA7 int32
	var aA8, aA9, Gh, aBa, aBb, Gi, Gj, Gk, uy, nB, aBc, aBd, aBe, aBf, kM, aBg int32
	var aBh, aBi, hX, Gl, Gm, Gn, aBj, aBk, aBl, Go, aBm, aBn, Gp, Gq, Gr, nC int32
	var uz, aBo, aBp, aBq, aBr, kN, aBs, aBt, aBu, hY, Gs, Gt, aBv, aBw, aBx, Gu int32
	var aBy, aBz, Gv, Gw, Gx, nD, uA, aBA, aBB, aBC, aBD, kO, aBE, aBF, aBG, hZ int32
	var Gy, Gz, aBH, aBI, aBJ, GA, aBK, aBL, GB, GC, GD, aBM, aBN, fP, uB, aBO int32
	var aBP, aBQ, fQ, aBR, GE, aBS, GF, aBT, aBU, kP, sn, GG, GH, kQ, GI, GJ int32
	var GK, aBV, aBW, aBX, GL, GM, GN, GO, GP, GQ, GR, GS, GT, GU, GV, uC int32
	var aBY, GW, aBZ, cl, h0, GX, aB0, aB1, aB2, GY, aB3, aB4, GZ, G2, G4, Ha int32
	var aB5, aB6, Hb, aB7, h1, aB8, Hc, aB9, aCa, aCb, Hd, He, Hf, Hg, aCc, aCd int32
	var fR, Hh, aCe, aCf, fS, aCg, Hi, aCh, Hj, aCi, aCj, Hk, Hl, Hm, Hn, Ho int32
	var so, aCk, Hp, aCl, aCm, D, aCn, aCo, Hq, Hr, Hs, aCp, aCq, Ht, Hu, aCr int32
	var aCs, Hv, Hw, Hx, aCt, aCu, Hy, uD, aCv, aCw, kR, aCx, aCy, kS, Hz, HA int32
	var HB, aCz, aCA, h2, bO, HC, HD, aCB, aCC, aCD, HE, aCE, aCF, HF, HG, HH int32
	var HI, aCG, aCH, h3, aCI, aCJ, aCK, HJ, aCL, aCM, HK, HL, HM, HN, h4, aCN int32
	var aCO, aCP, HO, aCQ, aCR, HP, HQ, HR, HS, uE, nE, aCS, aCT, aCU, aCV, fT int32
	var aCW, aCX, aCY, aCZ, HT, aC0, aC1, HU, HV, HW, HX, HY, nF, aC2, aC3, aC4 int32
	var aC5, h5, aC6, h6, HZ, H0, aC7, aC8, aC9, H1, aDa, aDb, H2, H3, bP, H4 int32
	var H5, nG, aDc, aDd, aDe, aDf, h7, aDg, h8, bw, H6, H7, aDh, aDi, aDj, H8 int32
	var aDk, aDl, H9, Ia, Ib, Ic, Id, nH, aDm, aDn, aDo, aDp, h9, aDq, ia, Ie int32
	var If, aDr, aDs, aDt, Ig, aDu, aDv, Ih, Ii, bQ, Ij, Ik, nI, aDw, aDx, aDy int32
	var aDz, ib, aDA, ic, bx, Il, Im, aDB, aDC, aDD, In, aDE, aDF, Io, Ip, Iq int32
	var Ir, uF, nJ, aDG, aDH, aDI, aDJ, fU, aDK, aDL, aDM, aDN, Is, aDO, aDP, It int32
	var Iu, Iv, Iw, Ix, aDQ, aDR, aDS, id, Iy, aDT, Iz, IA, aDU, aDV, aDW, IB int32
	var IC, ID, IE, aDX, aDY, ie, aDZ, aD0, kT, IF, IG, aX, IH, II, IJ, IK int32
	var IL, az, uG, IM, IN, aC, by, sp, uH, IO, aD1, aD2, W, IP, aD3, aD4 int32
	var IQ, IR, aD5, aD6, IS, IT, IU, aD7, aD8, IV, IW, nK, IX, aD9, aEa, aEb int32
	var aEc, fV, IY, aEd, aEe, aEf, aEg, IZ, aEh, aEi, I0, I1, I2, nL, uI, aEj int32
	var aEk, aEl, aEm, kU, aEn, aEo, aEp, ig, I3, I4, aEq, aEr, aEs, I5, aEt, aEu int32
	var I6, I7, I8, nM, uJ, aEv, aEw, aEx, aEy, kV, aEz, aEA, aEB, ih, I9, Ja int32
	var aEC, aED, aEE, Jb, aEF, aEG, Jc, Jd, Je, aEH, aEI, fW, aEJ, Jf, aEK, Jg int32
	var aEL, aEM, kW, kX, Jh, Ji, kY, Jj, Jk, nN, Jl, aEN, aEO, aEP, aEQ, kZ int32
	var nO, aER, nP, Jm, Jn, Jo, Jp, bj, aES, aET, ii, Jq, Jr, Js, aEU, aEV int32
	var aEW, Jt, aEX, aEY, Ju, Jv, Jw, aEZ, aE0, fX, aE1, Jx, aE2, Jy, aE3, aE4 int32
	var k0, sq, Jz, JA, k1, JB, JC, nQ, JD, aE5, aE6, aE7, aE8, k2, ij, aE9 int32
	var nR, JE, JF, JG, JH, bk, aFa, aFb, ik, JI, JJ, JK, aFc, aFd, aFe, JL int32
	var aFf, aFg, JM, JN, JO, nS, uK, aFh, aFi, aFj, aFk, k3, aFl, aFm, aFn, il int32
	var JP, JQ, aFo, aFp, aFq, JR, aFr, aFs, JS, JT, JU, nT, uL, aFt, aFu, aFv int32
	var aFw, k4, aFx, aFy, aFz, im, JV, JW, aFA, aFB, aFC, JX, aFD, aFE, JY, JZ int32
	var J0, nU, uM, aFF, aFG, aFH, aFI, k5, aFJ, aFK, aFL, in, J1, J2, aFM, aFN int32
	var aFO, J3, aFP, aFQ, J4, J5, J6, nV, uN, aFR, aFS, aFT, aFU, k6, aFV, aFW int32
	var aFX, io, J7, J8, aFY, aFZ, aF0, J9, aF1, aF2, Ka, Kb, Kc, nW, uO, aF3 int32
	var aF4, aF5, aF6, k7, aF7, aF8, aF9, ip, Kd, Ke, aGa, aGb, aGc, Kf, aGd, aGe int32
	var Kg, Kh, Ki, aGf, aGg, iq, aGh, Kj, aGi, aGj, aGk, Kk, Kl, Km, Kn, Ko int32
	var Kp, Kq, Kr, aGl, aGm, k8, aY, Ks, Kt, Ku, Kv, sr, bz, Kw, Kx, Ky int32
	var cT, Kz, KA, KB, aGn, X, aGo, aGp, KC, KD, uP, nX, aGq, aGr, aGs, aGt int32
	var fY, aGu, aGv, aGw, aGx, KE, aGy, aGz, KF, KG, KH, KI, ss, aGA, aGB, fZ int32
	var aGC, KJ, aGD, KK, aGE, aGF, ir, cm, KL, KM, nY, KN, aGG, aGH, aGI, aGJ int32
	var k9, la, aGK, is, KO, KP, KQ, KR, aGL, aGM, aGN, KS, aGO, aGP, KT, KU int32
	var KV, KW, uQ, nZ, aGQ, aGR, aGS, aGT, f0, aGU, aGV, aGW, aGX, KX, aGY, aGZ int32
	var KY, KZ, K0, K1, uR, n0, aG0, aG1, aG2, aG3, f1, aG4, aG5, aG6, aG7, K2 int32
	var aG8, aG9, K3, K4, K5, K6, uS, n1, aHa, aHb, aHc, aHd, f2, aHe, aHf, aHg int32
	var aHh, K7, aHi, aHj, K8, K9, La, Lb, uT, n2, aHk, aHl, aHm, aHn, f3, aHo int32
	var aHp, aHq, aHr, Lc, aHs, aHt, Ld, Le, Lf, Lg, aHu, aHv, f4, aHw, Lh, aHx int32
	var Li, aHy, aHz, f5, Lj, Lk, aHA, aHB, aHC, Ll, aHD, aHE, Lm, Ln, n3, Lo int32
	var Lp, n4, uU, aHF, aHG, aHH, aHI, lb, aHJ, aHK, aHL, it, Lq, Lr, aHM, aHN int32
	var aHO, Ls, aHP, aHQ, Lt, lc, Lu, Lv, n5, uV, aHR, aHS, aHT, aHU, ld, aHV int32
	var aHW, aHX, iu, Lw, Lx, aHY, aHZ, aH0, Ly, aH1, aH2, Lz, le, LA, LB, n6 int32
	var uW, aH3, aH4, aH5, aH6, lf, aH7, aH8, aH9, iv, LC, LD, aIa, aIb, aIc, LE int32
	var aId, aIe, LF, lg, LG, LH, n7, uX, aIf, aIg, aIh, aIi, lh, aIj, aIk, aIl int32
	var iw, LI, LJ, aIm, aIn, aIo, LK, aIp, aIq, LL, li, LM, LN, n8, uY, aIr int32
	var aIs, aIt, aIu, lj, aIv, aIw, aIx, ix, LO, LP, aIy, aIz, aIA, LQ, aIB, aIC int32
	var LR, lk, LS, LT, LU, aID, aIE, iy, aIF, LV, aIG, aIH, aII, ll, LW, LX int32
	var LY, LZ, L0, L3, L5, L7, aIJ, aIK, iz, aIL, aIM, lm, Ma, aZ, bA, Mb int32
	var Mc, Md, Me, Mf, a0, bB, Mg, Mh, bC, Mi, uZ, u0, Mj, aIN, aIO, aJ int32
	var iA, aIP, aIQ, ln, Mk, Ml, Mm, Mn, Mo, Mp, Mq, n9, Mr, Ms, aIR, aIS int32
	var iB, aIT, aIU, aIV, Mt, aIW, aIX, Mu, cn, Mv, Mw, oa, Mx, aIY, aIZ, aI0 int32
	var aI1, d0, aI2, aI3, u1, My, aI4, aI5, aI6, Mz, aI7, aI8, MA, co, MB, MC int32
	var aI9, aJa, f6, aJb, MD, aJc, ME, aJd, aJe, lo, lp, MF, MG, lq, MH, MI int32
	var ob, MJ, aJf, aJg, aJh, aJi, lr, ls, aJj, oc, MK, ML, MM, MN, aJk, aJl int32
	var iC, MO, MP, aJm, aJn, aJo, MQ, aJp, aJq, MR, cp, MS, MT, aJr, aJs, iD int32
	var st, aJt, MU, aJu, aJv, aJw, cq, MV, MW, MX, MY, MZ, M0, M1, M2, M3 int32
	var u2, aJx, M4, aJy, y, aJz, aJA, od, aJB, aJC, iE, M5, M6, aJD, aJE, aJF int32
	var M7, aJG, aJH, M8, M9, bR, Na, Nb, Nc, aJI, aJJ, oe, aJK, aJL, iF, Nd int32
	var Ne, aJM, aJN, aJO, Nf, aJP, aJQ, Ng, Nh, bS, Ni, Nj, Nk, aJR, aJS, of int32
	var aJT, aJU, iG, Nl, Nm, aJV, aJW, aJX, Nn, aJY, aJZ, No, Np, bT, Nq, Nr int32
	var Ns, aJ0, aJ1, og, aJ2, aJ3, iH, Nt, Nu, aJ4, aJ5, aJ6, Nv, aJ7, aJ8, Nw int32
	var Nx, bU, Ny, Nz, NA, aJ9, aKa, oh, aKb, aKc, aL, NB, NC, aKd, aKe, oi int32
	var su, aKf, aKg, aQ, ND, NE, sv, aKh, aKi, oj, aKj, aKk, aR, NF, NG, NH int32
	var aKl, aKm, ok, u3, aKn, aKo, a1, NI, NJ, aKp, aKq, ol, aKr, aKs, bd, NK int32
	var NL, aKt, aKu, om, aKv, aKw, bl, NM, NN, aKx, aKy, on, aKz, aKA, bD, NO int32
	var NP, aKB, aKC, oo, aKD, aKE, bV, NQ, NR, aKF, aKG, op, aKH, aKI, cr, NS int32
	var NT, aKJ, aKK, oq, aKL, aKM, cU, NU, NV, aKN, aKO, or, aKP, aKQ, d1, NW int32
	var NX, aKR, aKS, os, aKT, aKU, f7, NY, NZ, aKV, aKW, ot, aKX, aKY, iI, N0 int32
	var N1, aKZ, aK0, ou, u4, aK1, aK2, lt, N2, N3, N4, N5, iJ, N6, N7, N8 int32
	var N9, Oa, Ob, Oc, Od, Oe, Of, Og, Oh, Oi, Oj, Ok, Ol, Om, On, Oo int32
	var Op, Oq, Or, Os, Ot, Ou, Ov, Ow, Ox, aK3, aK4, aK5, Oy, aK6, aK7, Oz int32
	var OA, cs, OB, OC, OD, aK8, aK9, ov, aLa, aLb, iK, OE, OF, aLc, aLd, ow int32
	var aLe, aLf, lu, OG, OH, iL, ct, OI, OJ, OK, OL, aLg, aLh, aLi, OM, aLj int32
	var aLk, ON, bW, OO, OP, u5, aLl, aLm, ox, aLn, aLo, iM, OQ, OR, aLp, aLq int32
	var aLr, OS, aLs, aLt, OT, d2, OU, OV, u6, aLu, aLv, oy, aLw, aLx, iN, OW int32
	var OX, aLy, aLz, aLA, OY, aLB, aLC, OZ, d3, O0, O1, O2, aLD, aLE, O3, aLF int32
	var iO, aLG, O4, aLH, aLI, aLJ, d4, O5, O6, O7, O8, aLK, aLL, f8, O9, aLM int32
	var aLN, f9, aLO, Pa, aLP, Pb, aLQ, aLR, Pc, d5, Pd, Pe, Pf, Pg, aLS, aLT int32
	var ga, aLU, aLV, gb, aLW, Ph, aLX, Pi, aLY, aLZ, Pj, Pk, Pl, Pm, Pn, Po int32
	var sw, aL0, Pp, aL1, aL2, w, aL3, aL4, Pq, Pr, Ps, aL5, aL6, Pt, Pu, aL7 int32
	var aL8, Pv, Pw, Px, aL9, aMa, Py, sx, aMb, aMc, lv, d6, aMd, aMe, lw, gc int32
	var Pz, PA, aMf, aMg, iP, cV, PB, PC, aMh, aMi, aMj, PD, aMk, aMl, PE, d7 int32
	var PF, PG, aMm, aMn, PH, PI, PJ, aMo, aMp, PK, PL, aMq, aMr, PM, PN, PO int32
	var aMs, aMt, PP, u7, aMu, aMv, iQ, d8, aMw, aMx, aMy, PQ, aMz, aMA, PR, d9 int32
	var PS, PT, PU, iR, aMB, aMC, aMD, PV, aME, aMF, PW, ea, PX, PY, oz, aMG int32
	var aMH, aMI, aMJ, iS, cW, aMK, iT, eb, PZ, P0, aML, aMM, aMN, P1, aMO, aMP int32
	var P2, cX, P3, P4, oA, aMQ, aMR, aMS, aMT, iU, cY, aMU, iV, cZ, P5, P6 int32
	var aMV, aMW, aMX, P7, aMY, aMZ, P8, ec, P9, Qa, oB, aM0, aM1, aM2, aM3, iW int32
	var c0, aM4, iX, ed, Qb, Qc, aM5, aM6, aM7, Qd, aM8, aM9, Qe, c1, Qf, Qg int32
	var oC, aNa, aNb, aNc, aNd, iY, c2, aNe, iZ, c3, Qh, Qi, aNf, aNg, aNh, Qj int32
	var aNi, aNj, Qk, ee, Ql, Qm, oD, aNk, aNl, aNm, aNn, gd, c4, aNo, aNp, u8 int32
	var Qn, i0, ef, Qo, Qp, aNq, aNr, aNs, Qq, aNt, aNu, Qr, c5, Qs, Qt, oE int32
	var Qu, aNv, aNw, aNx, aNy, ge, cu, aNz, aNA, aNB, aNC, Qv, aND, aNE, Qw, c6 int32
	var Qx, Qy, oF, Qz, aNF, aNG, aNH, aNI, gf, cv, aNJ, aNK, aNL, aNM, QA, aNN int32
	var aNO, QB, c7, QC, QD, oG, aNP, QE, aNQ, aNR, aNS, lx, aNT, aNU, aNV, i1 int32
	var QF, QG, aNW, aNX, aNY, QH, aNZ, aN0, QI, c8, QJ, QK, QL, aN1, aN2, QM int32
	var aN3, i2, aN4, QN, aN5, aN6, aN7, c9, QO, QP, QQ, QR, aN8, aN9, i3, aOa int32
	var aOb, ly, cw, be, da, QS, QT, QU, QV, QW, ac, QX, QY, QZ, ae, cx int32
	var u9, Q0, aOc, aOd, d, db, aOe, aOf, eg, Q1, Q2, Q3, Q4, Q5, Q6, Q7 int32
	var Q8, Q9, Ra, Rb, Rc, Rd, Re, Rf, Rg, Rh, Ri, Rj, Rk, Rl, Rm, Rn int32
	var af, eh, va, vb, vc, vd, ve, vf, vg, vh, vi, vj, vk, vl, aOg, aOh int32
	var Ro, Rp, Rq, aOi, aOj, Rr, Rs, oH, Rt, aOk, aOl, aOm, aOn, gg, dc, aOo int32
	var aOp, aOq, aOr, Ru, aOs, aOt, Rv, ei, Rw, Rx, oI, Ry, aOu, aOv, aOw, aOx int32
	var ej, dd, aOy, aOz, aOA, aOB, aOC, Rz, aOD, aOE, RA, ek, RB, RC, oJ, RD int32
	var aOF, aOG, aOH, aOI, el, de, aOJ, aOK, aOL, aOM, aON, RE, aOO, aOP, RF, em int32
	var RG, RH, oK, RI, aOQ, aOR, aOS, aOT, gh, df, aOU, aOV, aOW, aOX, RJ, aOY int32
	var aOZ, RK, en, RL, RM, oL, RN, aO0, aO1, aO2, aO3, eo, dg, aO4, aO5, aO6 int32
	var aO7, aO8, RO, aO9, aPa, RP, ep, RQ, RR, oM, RS, aPb, aPc, aPd, aPe, gi int32
	var dh, aPf, aPg, aPh, aPi, RT, aPj, aPk, RU, eq, RV, RW, oN, RX, aPl, aPm int32
	var aPn, aPo, er, di, aPp, aPq, aPr, aPs, aPt, RY, aPu, aPv, RZ, es, R0, R1 int32
	var oO, R2, aPw, aPx, aPy, aPz, gj, dj, aPA, aPB, aPC, aPD, R3, aPE, aPF, R4 int32
	var et, R5, R6, oP, vm, aPG, aPH, aPI, aPJ, lz, aPK, aPL, aPM, i4, R7, R8 int32
	var aPN, aPO, aPP, R9, aPQ, aPR, Sa, eu, Sb, Sc, oQ, vn, aPS, aPT, aPU, aPV int32
	var lA, aPW, aPX, aPY, i5, Sd, Se, aPZ, aP0, aP1, Sf, aP2, aP3, Sg, ev, Sh int32
	var Si, oR, vo, aP4, aP5, aP6, aP7, lB, aP8, aP9, aQa, i6, Sj, Sk, aQb, aQc int32
	var aQd, Sl, aQe, aQf, Sm, ew, Sn, So, oS, vp, aQg, aQh, aQi, aQj, lC, aQk int32
	var aQl, aQm, i7, Sp, Sq, aQn, aQo, aQp, Sr, aQq, aQr, Ss, ex, St, Su, oT int32
	var vq, aQs, aQt, aQu, aQv, lD, aQw, aQx, aQy, i8, Sv, Sw, aQz, aQA, aQB, Sx int32
	var aQC, aQD, Sy, ey, Sz, SA, oU, vr, aQE, aQF, aQG, aQH, lE, aQI, aQJ, aQK int32
	var i9, SB, SC, aQL, aQM, aQN, SD, aQO, aQP, SE, ez, SF, SG, vs, aQQ, aQR int32
	var gk, aQS, SH, aQT, SI, aQU, aQV, lF, vt, SJ, SK, lG, SL, SM, oV, SN int32
	var aQW, aQX, aQY, aQZ, lH, sy, aQ0, oW, SO, SP, SQ, SR, aQ1, aQ2, ja, SS int32
	var ST, oX, aQ3, aQ4, aQ5, SU, aQ6, aQ7, SV, eA, SW, SX, oY, vu, aQ8, aQ9 int32
	var aRa, aRb, lI, aRc, aRd, aRe, jb, SY, SZ, aRf, aRg, aRh, S0, aRi, aRj, S1 int32
	var eB, S2, S3, oZ, vv, aRk, aRl, aRm, aRn, lJ, aRo, aRp, aRq, jc, S4, S5 int32
	var aRr, aRs, aRt, S6, aRu, aRv, S7, eC, S8, S9, o0, vw, aRw, aRx, aRy, aRz int32
	var lK, aRA, aRB, aRC, jd, Ta, Tb, aRD, aRE, aRF, Tc, aRG, aRH, Td, eD, Te int32
	var Tf, o1, vx, aRI, aRJ, aRK, aRL, lL, aRM, aRN, aRO, je, Tg, Th, aRP, aRQ int32
	var aRR, Ti, aRS, aRT, Tj, eE, Tk, Tl, o2, vy, aRU, aRV, aRW, aRX, lM, aRY int32
	var aRZ, aR0, jf, Tm, Tn, aR1, aR2, aR3, To, aR4, aR5, Tp, eF, Tq, Tr, o3 int32
	var vz, aR6, aR7, aR8, aR9, lN, aSa, aSb, aSc, jg, Ts, Tt, aSd, aSe, aSf, Tu int32
	var aSg, aSh, Tv, eG, Tw, Tx, aSi, aSj, gl, dk, aSk, Ty, Tz, TA, aSl, aSm int32
	var aSn, eH, TB, TC, TD, TE, TF, TG, TH, TI, aSo, aSp, lO, a2, cy, TJ int32
	var TK, TL, ad, dl, TM, TN, ag, TO, TP, aSq, v, eI, TQ, TR, TS, TT int32
	var TU, TV, TW, TX, TY, TZ, T1, T2, T3, T4, T5, T6, T7, T8, T9, Ua int32
	var Ub, Uc, Ud, aSr, aSs, eJ, Ue, Uf, ah, o4, o5, Ug, aSt, aSu, aSv, aSw int32
	var gm, dm, aSx, aSy, aSz, aSA, Uh, aSB, aSC, Ui, eK, Uj, Uk, vA, aSD, aSE int32
	var gn, o6, aSF, Ul, aSG, Um, aSH, aSI, jh, gp, Un, Uo, o7, Up, aSJ, aSK int32
	var aSL, aSM, lP, sz, aSN, ji, Uq, Ur, Us, Ut, dn, aSO, aSP, aSQ, Uu, aSR int32
	var aSS, Uv, eL, Uw, Ux, o8, Uy, aST, aSU, aSV, aSW, eM, do, aSX, aSY, aSZ int32
	var aS0, aS1, Uz, aS2, aS3, UA, eN, UB, UC, o9, UD, aS4, aS5, aS6, aS7, gq int32
	var dp, aS8, aS9, aTa, aTb, UE, aTc, aTd, UF, eO, UG, UH, pa, UI, aTe, aTf int32
	var aTg, aTh, gr, dq, aTi, aTj, aTk, aTl, UJ, aTm, aTn, UK, eP, UL, UM, pb int32
	var UN, aTo, aTp, aTq, aTr, gs, dr, aTs, aTt, aTu, aTv, UO, aTw, aTx, UP, eQ int32
	var UQ, UR, aTy, aTz, gt, pc, aTA, US, aTB, UT, aTC, aTD, gu, eR, UU, UV int32
	var aTE, aTF, aTG, UW, aTH, aTI, UX, sA, UY, UZ, pd, vB, aTJ, aTK, aTL, aTM int32
	var lQ, aTN, aTO, aTP, jj, U0, U1, aTQ, aTR, aTS, U2, aTT, aTU, U3, sB, U4 int32
	var U5, pe, vC, aTV, aTW, aTX, aTY, lR, aTZ, aT0, aT1, jk, U6, U7, aT2, aT3 int32
	var aT4, U8, aT5, aT6, U9, sC, Va, Vb, pf, vD, aT7, aT8, aT9, aUa, lS, aUb int32
	var aUc, aUd, jl, Vc, Vd, aUe, aUf, aUg, Ve, aUh, aUi, Vf, sD, Vg, Vh, pg int32
	var vE, aUj, aUk, aUl, aUm, lT, aUn, aUo, aUp, jm, Vi, Vj, aUq, aUr, aUs, Vk int32
	var aUt, aUu, Vl, sE, Vm, Vn, ph, vF, aUv, aUw, aUx, aUy, lU, aUz, aUA, aUB int32
	var jn, Vo, Vp, aUC, aUD, aUE, Vq, aUF, aUG, Vr, sF, Vs, Vt, pi, vG, aUH int32
	var aUI, aUJ, aUK, jo, aUL, aUM, aUN, aUO, jp, Vu, Vv, aUP, aUQ, aUR, Vw, aUS int32
	var aUT, Vx, sG, Vy, Vz, aUU, aUV, gv, ds, aUW, VA, VB, VC, aUX, aUY, aUZ int32
	var sH, VD, VE, VF, VG, VH, VI, VJ, VK, aU0, aU1, jq, aU2, aU3, lV, VL int32
	var bf, VM, VN, VO, VP, VQ, aS, dt, VR, VS, bg, vH, sI, vI, VT, aU4 int32
	var aU5, aA, eS, aU6, aU7, gw, VU, VV, aU8, aU9, jr, cz, aVa, aVb, aVc, VW int32
	var aVd, aVe, VX, du, VY, VZ, pj, V0, aVf, aVg, aVh, aVi, eT, dv, aVj, aVk int32
	var vJ, V1, aVl, aVm, aVn, V2, aVo, aVp, V3, eU, V4, V5, pk, V6, aVq, aVr int32
	var aVs, aVt, gx, dw, aVu, aVv, aVw, aVx, V7, aVy, aVz, V8, eV, V9, Wa, pl int32
	var vK, aVA, aVB, aVC, aVD, lW, aVE, aVF, aVG, js, Wb, Wc, aVH, aVI, aVJ, Wd int32
	var aVK, aVL, We, eW, Wf, Wg, aVM, aVN, jt, pm, aVO, Wh, aVP, aVQ, aVR, dx int32
	var Wi, Wj, Wk, Wl, Wm, Wn, Wo, Wp, vL, vM, aVS, Wq, aVT, x, aVU, aVV int32
	var pn, Wr, aVW, aVX, ju, Ws, Wt, aVY, aVZ, aV0, Wu, aV1, aV2, Wv, Ww, Wx int32
	var Wy, Wz, aV3, aV4, po, WA, aV5, aV6, jv, WB, WC, aV7, aV8, aV9, WD, aWa int32
	var aWb, WE, WF, WG, WH, WI, aWc, aWd, pp, WJ, aWe, aWf, a3, WK, WL, WM int32
	var aWg, aWh, pq, aWi, aWj, bm, WN, WO, sJ, aWk, aWl, pr, aWm, aWn, bE, WP int32
	var WQ, aWo, aWp, ps, aWq, aWr, bX, WR, WS, aWs, aWt, pt, aWu, aWv, cA, WT int32
	var WU, aWw, aWx, pu, aWy, aWz, dy, WV, WW, aWA, aWB, pv, aWC, aWD, eX, WX int32
	var WY, aWE, aWF, pw, aWG, aWH, gy, WZ, W0, W1, aWI, aWJ, px, lX, aWK, aWL int32
	var gz, W2, W3, lY, aWM, aWN, py, aWO, aWP, jw, W4, W5, aWQ, aWR, pz, sK int32
	var vN, aWS, aWT, lZ, W6, W7, vO, W8, W9, Xa, Xb, jx, Xc, Xd, Xe, Xf int32
	var Xg, Xh, Xi, Xj, Xk, Xl, Xm, Xn, Xo, Xp, Xq, Xr, Xs, Xt, Xu, Xv int32
	var Xw, Xx, Xy, aWU, aWV, aWW, Xz, aWX, aWY, XA, XB, XC, XD, XE, aWZ, aW0 int32
	var pA, XF, aW1, aW2, bY, XG, XH, XI, aW3, aW4, pB, aW5, aW6, dz, XJ, XK int32
	var bZ, aW7, aW8, pC, aW9, aXa, eY, XL, XM, aXb, aXc, pD, aXd, aXe, gA, XN int32
	var XO, aXf, aXg, pE, aXh, aXi, jy, XP, XQ, aXj, aXk, pF, XR, vP, aXl, aXm int32
	var l1, XS, XT, XU, XV, eZ, jz, l2, XW, XX, XY, XZ, X0, X1, X2, X3 int32
	var X4, X5, X6, X7, aXn, aXo, aXp, X8, aXq, aXr, X9, Ya, Yb, Yc, aXs, aXt int32
	var pG, Yd, aXu, aXv, aT, Ye, Yf, Yg, aXw, aXx, pH, aXy, aXz, a4, Yh, Yi int32
	var aXA, aXB, pI, aXC, aXD, bh, Yj, Yk, aXE, aXF, pJ, Yl, aXG, aXH, bn, Ym int32
	var Yn, Yo, aXI, aXJ, pK, aXK, aXL, bo, Yp, Yq, aXM, aXN, pL, aXO, aXP, bF int32
	var Yr, Ys, Yt, aXQ, aXR, pM, jA, aXS, aXT, b0, Yu, Yv, sL, aXU, aXV, pN int32
	var aXW, aXX, cB, Yw, Yx, aXY, aXZ, pO, aX0, aX1, dA, Yy, Yz, aX2, aX3, pP int32
	var aX4, aX5, e0, YA, YB, aX6, aX7, pQ, aX8, aX9, e1, YC, YD, aYa, aYb, pR int32
	var aYc, aYd, gB, YE, YF, aYe, aYf, pS, aYg, aYh, gC, YG, YH, aYi, aYj, pT int32
	var aYk, aYl, jB, YI, YJ, aYm, aYn, pU, YK, vQ, aYo, aYp, l3, YL, YM, YN int32
	var YO, jC, YP, YQ, YR, YS, YT, YU, YV, YW, YX, YY, YZ, Y0, Y1, Y2 int32
	var Y3, Y4, Y5, Y6, Y7, Y8, Y9, Za, Zb, Zc, Zd, Ze, Zf, Zg, Zh, Zi int32
	var aYq, aYr, aYs, Zj, aYt, aYu, Zk, Zl, Zm, vR, aYv, aYw, pV, Zn, aYx, aYy int32
	var jD, Zo, Zp, aYz, aYA, aYB, Zq, aYC, aYD, Zr, vS, Zs, Zt, Zu, aYE, aYF int32
	var Zv, aYG, jE, aYH, Zw, aYI, aYJ, aYK, Zx, Zy, Zz, ZA, aYL, aYM, gD, ZB int32
	var aYN, aYO, gE, aYP, ZC, aYQ, ZD, aYR, aYS, ZE, ZF, ZG, ZH, ZI, aYT, aYU int32
	var gF, aYV, aYW, gG, aYX, ZJ, aYY, ZK, aYZ, aY0, ZL, ZM, ZN, ZO, ZP, vT int32
	var pW, aY1, aY2, aY3, aY4, jF, aY5, ZQ, aY6, aY7, aY8, ZR, ZS, gH, ZT, ZU int32
	var aY9, aZa, aZb, ZV, ZW, aZc, aZd, aZe, ZX, ZY, aZf, aZg, aZh, ZZ, Z0, vU int32
	var vV, Z1, Z2, Z3, Z4, Z5, Z6, Z7, sM, jG, gI, vW, Z8, Z9, aaa, aab int32
	var vX, sN, pX, aac, aad, aae, aaf, aag, l4, aah, aai, jH, pY, vY, vZ, v0 int32
	var b1, bG, bp, aaj, aak, aal, cC, l5, v1, v2, v3, v4, v5, v6, v7, l6 int32
	var jI, gJ, e2, dB, cD, jJ, jK, bH, bI, bJ, aam, aan, aao, aap, aaq, v8 int32
	var v9, wa, sO, aar, wb, dC, aas, aat, aau, aav, aaw, aax, aay, aaz, aaA, aaB int32
	var aaC, aaD, aaE, aaF, aaG, aaH, aaI, aaJ, aaK, aaL, aaM, aaN, aaO, aaP, aaQ, aaR int32
	var aaS, aaT, aaU, aaV, wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm, wn int32
	var aaW, pZ, aaX, aaY, aaZ, aa0, aa1, p0, p1, aa2, aa3, aa4, aa5, aa6, p2, p3 int32
	var aa7, aa8, aa9, aba, abb, p4, p5, abc, abd, abe, abf, abg, p6, p7, abh, abi int32
	var abj, abk, abl, p8, p9, abm, abn, abo, abp, abq, qa, abr, abs, abt, abu, abv int32
	var qb, abw, abx, aby, abz, abA, sP, abB, abC, abD, abE, abF, abG, abH, abI, abJ int32
	var abK, abL, abM, abN, abO, qc, wo, wp, wq, wr, ws, wt, wu, wv, ww, wx int32
	var wy, wz, wA, dD, abP, abQ, abR, abS, abT, abU, abV, abW, abX, abY, dE, abZ int32
	var ab0, ab1, ab2, ab3, ab4, ab5, ab6, ab7, ab8, dF, ab9, aca, acb, acc, acd, ace int32
	var acf, acg, ach, aci, dG, acj, ack, acl, acm, acn, aco, acp, acq, acr, acs, dH int32
	var act, acu, acv, acw, acx, acy, acz, acA, acB, acC, dI, acD, acE, acF, acG, acH int32
	var acI, acJ, acK, acL, acM, acN, acO, acP, acQ, acR, qd, acS, acT, acU, acV, acW int32
	var acX, acY, acZ, ac0, ac1, sQ, dJ, ac2, ac3, ac4, ac5, ac6, ac7, ac8, ac9, ada int32
	var adb, dK, adc, add, ade, adf, adg, adh, adi, adj, adk, adl, dL, adm, adn, ado int32
	var adp, adq, adr, ads, adt, adu, adv, dM, adw, adx, ady, adz, adA, adB, adC, adD int32
	var adE, adF, dN, adG, adH, adI, adJ, adK, adL, adM, adN, adO, adP, dO, adQ, adR int32
	var adS, adT, adU, adV, adW, adX, adY, adZ, ad0, ad1, ad2, ad3, ad4, ad5, ad6, ad7 int32
	var ad8, ad9, aea, aeb, aec, aed, aee, aef, aeg, aeh, aei, aej, aek, ael, aem, aen int32
	var aeo, aep, aeq, aer, aes, aet, aeu, aev, aew, aex, aey, aez, aeA, aeB, aeC, aeD int32
	var aeE, aeF, aeG, aeH, aeI, aeJ, aeK, aeL, aeM, aeN, aeO, aeP, aeQ, aeR, aeS, aeT int32
	var aeU, aeV, aeW, aeX, aeY, aeZ, ae0, ae1, ae2, ae3, ae4, ae5, ae6, ae7, ae8, ae9 int32
	var afa, afb, afc, afd, afe, aff, afg, afh, afi, afj, wB, wC, wD, wE, wF, wG int32
	var l7, afk, afl, afm, afn, afo, afp, afq, afr, afs, aft, afu, afv, afw, cE, afx int32
	var afy, afz, afA, afB, afC, afD, afE, afF, afG, afH, afI, afJ, afK, afL, afM, afN int32
	var afO, afP, afQ, afR, afS, afT, afU, afV, afW, afX, afY, afZ, af0, af1, af2, af3 int32
	var af4, af5, af6, af7, af8, af9, aga, agb, agc, agd, age, agf, agg, agh, agi, agj int32
	var agk, agl, agm, agn, ago, agp, agq, agr, ags, agt, agu, agv, agw, agx, agy, agz int32
	var agA, agB, agC, agD, agE, agF, agG, agH, agI, agJ, agK, agL, agM, agN, agO, agP int32
	var agQ, agR, agS, agT, agU, agV, agW, agX, agY, agZ, ag0, ag1, ag2, ag3, ag4, ag5 int32
	var ag6, ag7, ag8, ag9, aha, ahb, ahc, ahd, ahe, ahf, ahg, ahh, ahi, ahj, ahk, ahl int32
	var ahm, ahn, aho, ahp, ahq, ahr, ahs, aht, ahu, ahv, ahw, ahx, ahy, ahz, ahA, ahB int32
	var ahC, ahD, ahE, ahF, ahG, ahH, ahI, ahJ, ahK, ahL, ahM, ahN, ahO, ahP, ahQ, ahR int32
	var ahS, ahT, ahU, ahV, ahW, ahX, ahY, ahZ, ah0, ah1, ah2, wH, wI, wJ, wK, wL int32
	var wM, wN, wO, wP, wQ, wR, ah3, ah4, ah5, ah6, ah7, ah8, ah9, aia, aib, aic int32
	var aid, aie, aif, aig, aih, aii, wS, aij, aik, ail, aim, ain, aio, aip, aiq, air int32
	var ais, ait, aiu, aiv, aiw, aix, aiy, aiz, aiA, aiB, aiC, aiD, aiE, aiF, aiG, wT int32
	var b2, jL, jM, qe, qf, qg, wU, sR, qh, l8, jN, gK, e3, dP, cF, b3 int32
	var b4, aiH, aiI, aiJ, aiK, e4, jO, qi, qj, wV, bK, aiL, wW, aiM, aiN, aiO int32
	var aiP, aiQ, aiR, aiS, aiT, aiU, aiV, aiW, aiX, wX, aiY, aiZ, ai0, ai1, ai2, ai3 int32
	var ai4, ai5, qk, ql, qm, ai6, l9, ai7, jP, jQ, jR, ai8, wY, wZ, ai9, aja int32
	var ajb, ajc, ajd, aje, ajf, sS, e5, e6, e7, e8, e9, fa, fb, fc, qn, ajg int32
	var ajh, aji, ajj, ajk, ajl, ajm, ajn, ajo, ajp, ajq, ajr, ajs, ajt, aju, ajv, b5 int32
	var ajw, ajx, ajy, b6, ajz, ajA, ajB, b7, ajC, ajD, ajE, b8, ajF, ajG, ajH, b9 int32
	var ajI, ajJ, ma, ajK, ajL, ajM, ajN, ajO, ajP, ajQ, ajR, mb, qo, ajS, ajT, ajU int32
	var ajV, ajW, fd, ajX, ajY, sT, ajZ, aj0, aj1, aj2, aj3, aj4, gL, jS, aj5, aj6 int32
	var aj7, aj8, aj9, aka, akb, jT, akc, akd, ake, ca, akf, akg, akh, cb, aki, akj int32
	var cc, akk, akl, akm, gM, gN, jU, jV, jW, jX, cd, akn, ako, akp, akq, bq int32
	var qp, akr, aks, akt, aku, akv, gO, akw, akx, aky, qq, akz, akA, akB, ce, akC int32
	var akD, akE, cf, w0, w1, cg, akF, akG, akH, ch, akI, akJ, ci, akK, akL, akM int32
	var cj, qr, qs, qt, qu, jY, akN, akO, aa, ab, akP, akQ, akR, akS, qv, akT int32
	var akU, akV, akW, akX, akY, akZ, ak0, ak1, ak2, mc, ak3, w2, ak4, ak5, ak6, ak7 int32
	var gP, w3, w4, w5, w6, w7, w8, w9, ak8, ak9, ala, alb, alc, ald, ale, alf int32
	var sU, alg, alh, cG, ali, alj, cH, alk, all, cI, alm, aln, cJ, alo, alp, cK int32
	var alq, alr, cL, als, alt, cM, alu, alv, cN, alw, alx, cO, aly, alz, cP, alA int32
	var alB, cQ, alC, alD, alE, alF, alG, alH, alI, alJ, alK, alL, alM, xa, alN, alO int32
	var alP, alQ, alR, alS, alT, alU, alV, alW, alX, alY, alZ, al0, xb, al1, al2, al3 int32
	var jZ, j0, j1, j2, ck, bL, bM, bN, a5, a6, a7, fe, ff, fg, fh, xc int32
	var xd, xe, xf, xg, al4, al5, al6, al7, al8, al9, md, j3, j4, j5, j6, j7 int32
	var j8, j9, ka, kb, kc, kd, ke, ama, amb, amc, amd, ame, amf, amg, amh, ami int32
	var amj, amk, aml, amm, amn, qw, qx, qy, qz, qA, qB, sV, amo, amp, amq, a8 int32
	var a9, ba, bb, qC, qD, qE, qF, qG, aD, aE, aF, aG, aH, aI, qH, qI int32
	var qJ, qK, qL, qM, qN, xh, xi, xj, xk, xl, xm, xn, xo, amr, xp, xq int32
	var xr, xs, xt, xu, xv, xw, xx, xy, ams, amt, amu, amv, amw, amx, amy, amz int32
	var amA, amB, amC, amD, amE, amF, amG, amH, amI, amJ, amK, amL, amM, amN, amO, amP int32
	var amQ, amR, amS, amT, amU, amV, amW, amX, amY, amZ, am0, am1, am2, am3, am4, am5 int32
	var me, mf, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, xz int32
	var E, z, F, G, H, I, J, K, L, N, O, P, Q, R, S, T int32
	var U, V, am6, am7, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, am8, am9, qO, qP, qQ, qR, qS, qT, qU, qV, qW int32
	var qX, qY, qZ, q0, q1, q2, q3, ai, aj, ak, al, am, an, ao, ap, aq int32
	var ar, as, at, au, av, aw, ax, ana, anb, q4, q5, q6, q7, q8, q9, ra int32
	var rb, rc, rd, re, rf, rg, rh, ri, e, f, g, h, i, j, k, l int32
	var n, o, p, q, r, s, t, anc, and, rj, kf, kg, kh, rk, ki, kj int32
	var rl, rm, rn, ro, rp, rq, rr, ane, anf, ang, anh, ani, anj, ank, anl, anm int32
	var ann, sW, sX, sY, sZ, s0, s1, s2, s3, s4, ano, anp, rs, rt, kk, ru int32
	var rv, rw, rx, kl, anq, anr, ans, ant, s5, s6, s7, s8, s9, ta, anu, anv int32
	var ry, rz, rA, rB, rC, xA, g7, g8, g9, ha, hb, hc, anw, anx, rD, rE int32
	var rF, rG, rH, tb, tc, td, te, tf, anz, anA, rI, rJ, km, kn, anB, anC int32
	var anD, anE, tg, th, anF, anG, anH, aZi, aZj, aZk, xB, xC, anI, anJ, anK, anL int32
	var A, B, aZl, anM, aZm, aZn, xD, anN, ti, aZo, anO, anP, aZp, aZq, aZr, aZs int32
	var aZt, aZu, anQ, xE int32
	var aZv, aZw, aZx, tj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = an0, apo, apA, apI, apQ, apZ, ap7, aqf, aqn, aqv, aqD, aqL, aqT, aq1, aq9, aro
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = arA, arM, arY, ar8, asi, ass, asC, asM, asW, as6, atg, atp, atL, atV, at5, auf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aup, auz, auJ, auT, au3, avd, avn, avo, avw, avQ, av0, awa, awk, awu, awE, awO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = awY, aw8, axi, axy, axO, axY, aya, aym, ayy, ayK, ayW, ay8, azi, azs, azC, azN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = azY, aAa, aAm, aAw, aAG, aAS, aA4, aBg, aBs, aBE, aBO, aB8, aCW, aC6, aDg, aDq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aDA, aDK, aDT, aEd, aEn, aEz, aER, aE9, aFl, aFx, aFJ, aFV, aF7, aGh, aGu, aGK
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aGU, aG4, aHe, aHo, aHJ, aHV, aH7, aIj, aIv, aIF, aI2, aJj, aJt, aLG, aMK, aMU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aM4, aNe, aNo, aNz, aNJ, aNT, aN4, aOo, aOy, aOz, aOJ, aOK, aOU, aO4, aO5, aPf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aPp, aPq, aPA, aPK, aPW, aP8, aQk, aQw, aQI, aQ0, aRc, aRo, aRA, aRM, aRY, aSa
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aSk, aSx, aSN, aSX, aSY, aS8, aTi, aTs, aTN, aTZ, aUb, aUn, aUz, aUL, aUM, aUW
	_, _, _, _, _, _ = aVj, aVu, aVE, aVO, aYH, aY5
	anR = m.G0
	b = anR - 256
	m.G0 = b
	anS = m.G1
	xF = *(*int32)(unsafe.Add(a, uint32(anS)+uint32(_consts[0])))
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
	aZl = m.G1
	anM = *(*int32)(unsafe.Add(a, uint32(aZl)+uint32(_consts[0])))
	if anM == 0 {
		goto kM
	}
	aZm = m.G1
	aZn = *(*int32)(unsafe.Add(a, uint32(aZm)+uint32(_consts[1])))
	if A^1|base.B2i32(aZn == 0) != 0 {
		ti = anM
		goto kN
	}
	xD = m.G1
	Fn11761(m, xD+18216, B, xD+1278)
	a = m.M
	anN = *(*int32)(unsafe.Add(a, uint32(xD)+uint32(_consts[0])))
	if anN == 0 {
		goto m
	}
	ti = anN
kN:
	aZo = m.G1
	*(*int32)(unsafe.Add(a, uint32(aZo)+uint32(_consts[0]))) = 0
	anO = *(*int32)(unsafe.Add(a, uint32(ti)))
	if 1073741823 < anO {
		goto m
	}
	anP = anO + -1
	*(*int32)(unsafe.Add(a, uint32(ti))) = anP
	if anP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ti)
	a = m.M
m:
	aZt = m.G1
	aZu = *(*int32)(unsafe.Add(a, uint32(aZt)+uint32(_consts[0])))
	if aZu != 0 {
		goto kO
	}
	anQ = -1
kP:
	xE = anQ
	goto ai
kJ:
	anT = m.G1
	anU = m.G6
	anV = *(*int32)(unsafe.Add(a, uint32(anU)))
	m.Env.PyErr_SetString(m, anV, anT+100459)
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
	xK = m.Env.PyImport_AddModuleRef(m, xJ+20925)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[2]))) = xK
	if xK == 0 {
		A = tk
		B = 1
		goto b
	}
	xL = m.G1
	xM = m.Env.PyImport_AddModuleRef(m, xL+68205)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xL)+uint32(_consts[3]))) = xM
	if xM == 0 {
		A = tk
		B = 1
		goto b
	}
	xN = 0
	tl = m.G1
	anW = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[0])))
	anX = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[2])))
	anY = m.Env.PyObject_SetAttrString(m, anW, tl+87812, anX)
	a = m.M
	if !(xN <= anY) {
		A = xN
		B = 1
		goto b
	}
	anZ = m.G7
	tm = *(*int32)(unsafe.Add(a, uint32(anZ)))
	if tm&-65536 == 51314688 {
		goto kR
	}
	xO = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(tm) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(tm)>>(uint(xO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	tn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = tn + 18221
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = tn + 57452
	xP = b + 48
	an0 = m.Env.PyOS_snprintf(m, xP, int32(200), tn+78831, b+xO)
	a = m.M
	xQ = 1
	to = 0
	an1 = m.Env.PyErr_WarnEx(m, to, xP, xQ)
	a = m.M
	if an1 < to {
		A = to
		B = xQ
		goto b
	}
kR:
	xR = 0
	an2 = m.G1
	xS = m.Env.PyTuple_New(m, xR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an2)+uint32(_consts[4]))) = xS
	if xS == 0 {
		A = xR
		B = 1
		goto b
	}
	xT = 0
	xU = m.G1
	xV = m.Env.PyBytes_FromStringAndSize(m, xU+106664, xT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xU)+uint32(_consts[5]))) = xV
	if xV == 0 {
		A = xT
		B = 1
		goto b
	}
	xW = 0
	xX = m.G1
	xY = m.Env.PyUnicode_FromStringAndSize(m, xX+106664, xW)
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
	an3 = m.G1
	an4 = int32(*(*uint8)(unsafe.Add(a, uint32(an3+644096+tq))))
	ko = x0
	rL = an4 | 65280
	hd = tq + 1
kT:
	if rL&1 == 0 {
		goto kU
	}
	an5 = m.G1
	an6 = int32(*(*uint8)(unsafe.Add(a, uint32(an5+644096+hd))))
	*(*uint8)(unsafe.Add(a, uint32(mt+ko))) = uint8(an6)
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
	aoa = m.G1
	aob = int32(*(*uint16)(unsafe.Add(a, uint32(aoa+641328+rP))))
	x5 = aob & 1023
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
	aoc = *(*int32)(unsafe.Add(a, uint32(b)+48))
	rR = aoc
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
	an7 = m.G1
	x3 = an7 + 644096 + hd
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
	an8 = m.G1
	an9 = int32(*(*uint8)(unsafe.Add(a, uint32(an8+644096+hd+2))))
	ts = hd + 3
	rM = an9
	tt = mu<<7&16256 + tr
	goto ak
al:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	A = anK
	B = anL
	goto b
kX:
	aZi = m.G1
	aZj = m.G6
	aZk = *(*int32)(unsafe.Add(a, uint32(aZj)))
	m.Env.PyErr_SetString(m, aZk, aZi+77335)
	a = m.M
	xB = 0
	xC = 1
	anI = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < anI {
		A = xB
		B = xC
		goto b
	}
	anJ = anI + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = anJ
	if anJ != 0 {
		A = xB
		B = xC
		goto b
	}
	anK = xB
	anL = xC
	goto al
k2:
	ty = x9
	rS = -480
k3:
	yb = m.G1
	aoe = int32(*(*uint16)(unsafe.Add(a, uint32(yb+643616+rS+480))))
	yc = aoe & 1023
	yd = m.Env.PyBytes_FromStringAndSize(m, mt+ty, yc)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(yb+1022724+rS+3716))) = yd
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
		anK = tz
		anL = tA
		goto al
	}
	A = tz
	B = tA
	goto b
kZ:
	aod = m.G1
	*(*int32)(unsafe.Add(a, uint32(aod+1022724+rP+956))) = rR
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
	aof = m.G1
	aog = *(*int32)(unsafe.Add(a, uint32(aof+1022724+tB)))
	aoh = m.Env.PyObject_Hash(m, aog)
	a = m.M
	if aoh == -1 {
		goto C
	}
	yj = tB + 4
	if yj != 3716 {
		tB = yj
		goto k6
	}
	aoi = m.G1
	kp = 0
	rT = -96
	tC = aoi + 653646
k7:
	if 17 < uint32(kp) {
		goto k8
	}
	aoj = m.G1
	aZv = int64(*(*int8)(unsafe.Add(a, uint32(aoj+653664+kp))))
	tj = aZv
J:
	aol = m.G1
	yk = m.Env.PyLong_FromLongLong(m, tj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aol+1022724+rT+3812))) = yk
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
	aom = m.Env.PyErr_Occurred(m)
	a = m.M
	if aom != 0 {
		goto e
	}
	aon = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = aon
	ym = 1
	mv = m.Env.PyTuple_Pack(m, ym, b)
	a = m.M
	if mv == 0 {
		goto k9
	}
	yn = m.G1
	yo = Fn11722(m, 0, yn+893728, mv)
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
	aoo = m.G1
	aop = *(*int32)(unsafe.Add(a, uint32(aoo)+uint32(_consts[7])))
	yr = aop
la:
	if yr != 0 {
		goto an
	}
k9:
	aoq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aoq == 0 {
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
		aZw = int64(*(*int16)(unsafe.Add(a, uint32(tC))))
		tj = aZw
		goto J
	}
	if kp == 23 {
		tj = 4294967295
		goto J
	}
	aok = m.G1
	aZx = int64(*(*int32)(unsafe.Add(a, uint32(aok+653688+rT+12))))
	tj = aZx
	goto J
e:
	anH = 1
	A = anH
	B = anH
	goto b
an:
	aor = m.Env.PyErr_Occurred(m)
	a = m.M
	if aor != 0 {
		goto e
	}
	tD = m.G1
	aos = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[7])))
	ys = Fn11722(m, aos, tD+893816, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[8]))) = ys
	if ys != 0 {
		goto lc
	}
	aot = m.Env.PyErr_Occurred(m)
	a = m.M
	if aot != 0 {
		goto e
	}
lc:
	aou = m.G1
	aov = *(*int32)(unsafe.Add(a, uint32(aou)+uint32(_consts[9])))
	if aov == 0 {
		goto ld
	}
	tE = m.G1
	aow = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[0])))
	aox = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[10])))
	aoy = *(*int32)(unsafe.Add(a, uint32(tE)+uint32(_consts[11])))
	aoz = m.Env.PyObject_SetAttr(m, aow, aox, aoy)
	a = m.M
	if aoz < 0 {
		goto e
	}
ld:
	tF = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if tF == 0 {
		goto e
	}
	aoA = m.G1
	aoB = m.Env.PyDict_GetItemString(m, tF, aoA+18221)
	a = m.M
	if aoB != 0 {
		goto le
	}
	yt = m.G1
	aoC = *(*int32)(unsafe.Add(a, uint32(yt)+uint32(_consts[0])))
	aoD = m.Env.PyDict_SetItemString(m, tF, yt+18221, aoC)
	a = m.M
	if aoD < 0 {
		goto e
	}
le:
	aoE = Fn11723(m)
	a = m.M
	if aoE < 0 {
		goto e
	}
	aoF = Fn11724(m)
	a = m.M
	if aoF < 0 {
		goto e
	}
	aoG = Fn11725(m)
	a = m.M
	if aoG < 0 {
		goto e
	}
	aoH = Fn11726(m)
	a = m.M
	if aoH < 0 {
		goto e
	}
	aoI = Fn11727(m)
	a = m.M
	if aoI < 0 {
		goto e
	}
	aoJ = Fn11728(m)
	a = m.M
	if aoJ < 0 {
		goto e
	}
	aoK = Fn11729(m)
	a = m.M
	if aoK < 0 {
		goto e
	}
	aoL = Fn11730(m)
	a = m.M
	if aoL < 0 {
		goto e
	}
	aoM = Fn11731(m)
	a = m.M
	if aoM < 0 {
		goto e
	}
	aoN = Fn11732(m)
	a = m.M
	if aoN < 0 {
		goto e
	}
	aoO = Fn11733(m)
	a = m.M
	if aoO < 0 {
		goto e
	}
	aoP = Fn11734(m)
	a = m.M
	if aoP < 0 {
		goto e
	}
	aoQ = Fn11735(m)
	a = m.M
	if aoQ < 0 {
		goto e
	}
	aoR = Fn11736(m)
	a = m.M
	if aoR < 0 {
		goto e
	}
	aoS = Fn11737(m)
	a = m.M
	if aoS < 0 {
		goto e
	}
	aoT = Fn11738(m)
	a = m.M
	if aoT < 0 {
		goto e
	}
	aoU = Fn11739(m)
	a = m.M
	if aoU < 0 {
		goto e
	}
	aoV = Fn11740(m)
	a = m.M
	if aoV < 0 {
		goto e
	}
	aoW = Fn11741(m)
	a = m.M
	if aoW < 0 {
		goto e
	}
	aoX = Fn11742(m)
	a = m.M
	if aoX < 0 {
		goto e
	}
	aoY = Fn11743(m)
	a = m.M
	if aoY < 0 {
		goto e
	}
	aoZ = Fn11744(m)
	a = m.M
	if aoZ < 0 {
		goto e
	}
	ao0 = Fn11745(m)
	a = m.M
	if ao0 < 0 {
		goto e
	}
	ao1 = Fn11746(m)
	a = m.M
	if ao1 < 0 {
		goto e
	}
	fi = 1
	ao2 = Fn11747(m)
	a = m.M
	if !(0 <= ao2) {
		A = fi
		B = 1
		goto b
	}
	ao3 = m.G1
	ao4 = *(*int32)(unsafe.Add(a, uint32(ao3)+uint32(_consts[12])))
	yu = 0
	kq = Fn11748(m, ao4, yu, yu)
	a = m.M
	if kq == 0 {
		A = fi
		B = 11
		goto b
	}
	yv = 0
	yw = m.G1
	ao5 = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[1])))
	ao6 = *(*int32)(unsafe.Add(a, uint32(yw)+uint32(_consts[12])))
	ao7 = m.Env.PyDict_SetItem(m, ao5, ao6, kq)
	a = m.M
	if yv <= ao7 {
		goto lf
	}
	amo = 11
	amp = kq
	amq = yv
lg:
	a8 = amo
	a9 = amp
	ba = 0
	bb = amq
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
	amr = 0
	xp = xh
	xq = xi
	xr = xj
	xs = xk
	xt = xl
	xu = xm
	xv = xn
	xw = amr
	xx = xo
	xy = amr
ap:
	ams = 0
	amt = xp
	amu = xq
	amv = xr
	amw = xs
	amx = xt
	amy = xu
	amz = xv
	amA = xw
	amB = xx
	amC = xy
	amD = ams
	amE = ams
lh:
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
	amP = amD
	amQ = amE
	amR = 0
li:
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
	am2 = amP
	am3 = amQ
	am4 = 0
	am5 = amR
lj:
	me = amS
	mf = amT
	mg = amU
	mh = amV
	mi = amW
	mj = amX
	mk = amY
	ml = amZ
	mm = am0
	mn = am1
	mo = am2
	mp = am3
	mq = 0
	mr = am4
	ms = am5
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
	am6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < am6 {
		goto aq
	}
	am7 = am6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = am7
	if am7 != 0 {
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
	am8 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < am8 {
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
	am9 = am8 + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = am9
	if am9 != 0 {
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
	ana = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ana {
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
	anb = ana + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = anb
	if anb != 0 {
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
	anc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < anc {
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
	and = anc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = and
	if and != 0 {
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
	ane = *(*int32)(unsafe.Add(a, uint32(kg)))
	if 1073741823 < ane {
		goto N
	}
	anf = ane + -1
	*(*int32)(unsafe.Add(a, uint32(kg))) = anf
	if anf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, kg)
	a = m.M
N:
	if kf == 0 {
		goto O
	}
	ang = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 1073741823 < ang {
		goto O
	}
	anh = ang + -1
	*(*int32)(unsafe.Add(a, uint32(kf))) = anh
	if anh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, kf)
	a = m.M
O:
	if ki == 0 {
		goto P
	}
	ani = *(*int32)(unsafe.Add(a, uint32(ki)))
	if 1073741823 < ani {
		goto P
	}
	anj = ani + -1
	*(*int32)(unsafe.Add(a, uint32(ki))) = anj
	if anj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ki)
	a = m.M
P:
	if kj == 0 {
		goto Q
	}
	ank = *(*int32)(unsafe.Add(a, uint32(kj)))
	if 1073741823 < ank {
		goto Q
	}
	anl = ank + -1
	*(*int32)(unsafe.Add(a, uint32(kj))) = anl
	if anl != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, kj)
	a = m.M
Q:
	if kh == 0 {
		goto R
	}
	anm = *(*int32)(unsafe.Add(a, uint32(kh)))
	if 1073741823 < anm {
		goto R
	}
	ann = anm + -1
	*(*int32)(unsafe.Add(a, uint32(kh))) = ann
	if ann != 0 {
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
	ano = *(*int32)(unsafe.Add(a, uint32(sY)))
	if 1073741823 < ano {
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
	anp = ano + -1
	*(*int32)(unsafe.Add(a, uint32(sY))) = anp
	if anp != 0 {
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
	anq = *(*int32)(unsafe.Add(a, uint32(kk)))
	if 1073741823 < anq {
		goto T
	}
	anr = anq + -1
	*(*int32)(unsafe.Add(a, uint32(kk))) = anr
	if anr != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, kk)
	a = m.M
T:
	if kl == 0 {
		goto U
	}
	ans = *(*int32)(unsafe.Add(a, uint32(kl)))
	if 1073741823 < ans {
		goto U
	}
	ant = ans + -1
	*(*int32)(unsafe.Add(a, uint32(kl))) = ant
	if ant != 0 {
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
	anu = *(*int32)(unsafe.Add(a, uint32(ta)))
	if 1073741823 < anu {
		ry = s5
		rz = s6
		rA = s7
		rB = s8
		rC = s9
		goto V
	}
	anv = anu + -1
	*(*int32)(unsafe.Add(a, uint32(ta))) = anv
	if anv != 0 {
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
	anw = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < anw {
		rD = g7
		rE = g8
		rF = g9
		rG = ha
		rH = hb
		goto W
	}
	anx = anw + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = anx
	if anx != 0 {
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
	anz = *(*int32)(unsafe.Add(a, uint32(tf)))
	if 1073741823 < anz {
		rI = tb
		rJ = tc
		km = td
		kn = te
		goto X
	}
	anA = anz + -1
	*(*int32)(unsafe.Add(a, uint32(tf))) = anA
	if anA != 0 {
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
	anB = *(*int32)(unsafe.Add(a, uint32(kn)))
	if 1073741823 < anB {
		goto Y
	}
	anC = anB + -1
	*(*int32)(unsafe.Add(a, uint32(kn))) = anC
	if anC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, kn)
	a = m.M
Y:
	if km == 0 {
		goto Z
	}
	anD = *(*int32)(unsafe.Add(a, uint32(km)))
	if 1073741823 < anD {
		goto Z
	}
	anE = anD + -1
	*(*int32)(unsafe.Add(a, uint32(km))) = anE
	if anE != 0 {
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
	anF = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < anF {
		A = fi
		B = tg
		goto b
	}
	anG = anF + -1
	*(*int32)(unsafe.Add(a, uint32(th))) = anG
	if anG != 0 {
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
	ao8 = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[1])))
	ao9 = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[13])))
	apa = *(*int32)(unsafe.Add(a, uint32(tG)+uint32(_consts[14])))
	apb = m.Env.PyDict_SetItem(m, ao8, ao9, apa)
	a = m.M
	if !(0 <= apb) {
		A = fi
		B = 13
		goto b
	}
	tH = m.G1
	apc = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[1])))
	apd = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[15])))
	ape = *(*int32)(unsafe.Add(a, uint32(tH)+uint32(_consts[16])))
	apf = m.Env.PyDict_SetItem(m, apc, apd, ape)
	a = m.M
	if !(0 <= apf) {
		A = fi
		B = 14
		goto b
	}
	apg = m.G34
	aph = *(*int32)(unsafe.Add(a, uint32(apg)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aph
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
	bs = Fn11749(m, aU)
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
	cR = Fn11750(m, bs)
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
	api = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[18])))
	apj = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[19])))
	dQ = Fn11751(m, cR, bs, yE, yE, api, apj)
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
	apk = m.G1
	apl = m.Env.PyDict_SetItemString(m, dQ, apk+88144, aU)
	a = m.M
	if apl < yF {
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
	apm = m.G1
	apn = *(*int32)(unsafe.Add(a, uint32(apm)+uint32(_consts[17])))
	he = Fn11752(m, cR, apn, bs, dQ)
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
	alC = aM
	alD = hH
	alE = aN
	alF = hH
	alG = aO
	alH = aP
	alI = hH
	alJ = hH
	alK = hH
	alL = hH
	alM = hH
ls:
	xa = 0
	alN = alC
	alO = alD
	alP = alE
	alQ = alF
	alR = alG
	alS = alH
	alT = alI
	alU = alJ
	alV = alK
	alW = alL
	alX = alM
	alY = xa
	alZ = xa
	al0 = xa
lt:
	xb = 0
	gQ = alN
	gR = alO
	gS = alP
	gT = alQ
	gU = alR
	gV = alS
	gW = alT
	gX = xb
	gY = alU
	gZ = alV
	g0 = alW
	g1 = alX
	g2 = xb
	g3 = xb
	g4 = alY
	g5 = alZ
	g6 = al0
	goto z
au:
	amn = 0
	e = ama
	f = amb
	g = amc
	h = amd
	i = ame
	j = amn
	k = amf
	l = amg
	n = amh
	o = ami
	p = amn
	q = amj
	r = amk
	s = aml
	t = amm
	goto a
p:
	ama = j3
	amb = j4
	amc = j5
	amd = j6
	ame = j7
	amf = j8
	amg = j9
	amh = ka
	ami = kb
	amj = 0
	amk = kc
	aml = kd
	amm = ke
	goto au
av:
	md = 0
	j3 = al4
	j4 = al5
	j5 = al6
	j6 = al7
	j7 = md
	j8 = al8
	j9 = al9
	ka = md
	kb = md
	kc = md
	kd = md
	ke = md
	goto p
aa:
	al4 = xc
	al5 = xd
	al6 = xe
	al7 = xf
	al8 = xg
	al9 = 0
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
	al3 = 0
	fe = al1
	ff = al3
	fg = al3
	fh = al2
	goto l
lu:
	if ay == aW {
		goto aA
	}
	Bt = 0
	atB = m.G1
	atC = m.Env.PyDict_SetItemString(m, C, atB+88144, aW)
	a = m.M
	if Bt <= atC {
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
	apo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, he)
	a = m.M
	yI = 0
	yJ = m.G1
	app = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[1])))
	apq = *(*int32)(unsafe.Add(a, uint32(yJ)+uint32(_consts[17])))
	apr = m.Env.PyDict_SetItem(m, app, apq, he)
	a = m.M
	if !(yI <= apr) {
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
	aps = m.G34
	apt = *(*int32)(unsafe.Add(a, uint32(aps)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = apt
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
	bt = Fn11749(m, aV)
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
	cS = Fn11750(m, bt)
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
	apu = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[18])))
	apv = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[21])))
	dR = Fn11751(m, cS, bt, yV, yV, apu, apv)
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
	apw = m.G1
	apx = m.Env.PyDict_SetItemString(m, dR, apw+88144, aV)
	a = m.M
	if !(yW <= apx) {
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
	apy = m.G1
	apz = *(*int32)(unsafe.Add(a, uint32(apy)+uint32(_consts[20])))
	hf = Fn11752(m, cS, apz, bt, dR)
	a = m.M
	if hf == 0 {
		qC = yZ
		qD = dR
		qE = 0
		qF = cS
		qG = bt
		goto D
	}
	apA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hf)
	a = m.M
	y0 = 0
	y1 = m.G1
	apB = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[1])))
	apC = *(*int32)(unsafe.Add(a, uint32(y1)+uint32(_consts[20])))
	apD = m.Env.PyDict_SetItem(m, apB, apC, hf)
	a = m.M
	if !(y0 <= apD) {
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
	apE = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[22])))
	apF = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[18])))
	apG = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[1])))
	apH = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[23])))
	hg = Fn11753(m, mw+891456, tK, apE, tK, apF, apG, apH)
	a = m.M
	if hg == 0 {
		A = 1
		B = 25
		goto b
	}
	apI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hg)
	a = m.M
	za = m.G1
	apJ = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[1])))
	apK = *(*int32)(unsafe.Add(a, uint32(za)+uint32(_consts[22])))
	apL = m.Env.PyDict_SetItem(m, apJ, apK, hg)
	a = m.M
	if !(0 <= apL) {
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
	apM = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[24])))
	apN = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[18])))
	apO = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[1])))
	apP = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[25])))
	fj = Fn11753(m, mx+891472, zd, apM, zd, apN, apO, apP)
	a = m.M
	if fj == 0 {
		A = 1
		B = 54
		goto b
	}
	apQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fj)
	a = m.M
	apR = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(apR)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(fj)+64)) = tL
	ze = *(*int32)(unsafe.Add(a, uint32(tL)))
	if 1073741823 < ze {
		goto lx
	}
	*(*int32)(unsafe.Add(a, uint32(tL))) = ze + 1
lx:
	zf = 0
	zg = m.G1
	apS = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[1])))
	apT = *(*int32)(unsafe.Add(a, uint32(zg)+uint32(_consts[24])))
	apU = m.Env.PyDict_SetItem(m, apS, apT, fj)
	a = m.M
	if !(zf <= apU) {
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
	apV = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[27])))
	apW = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[18])))
	apX = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[1])))
	apY = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[28])))
	hh = Fn11753(m, my+891488, tM, apV, tM, apW, apX, apY)
	a = m.M
	if hh == 0 {
		A = 1
		B = 83
		goto b
	}
	apZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hh)
	a = m.M
	zj = m.G1
	ap0 = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[1])))
	ap1 = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[27])))
	ap2 = m.Env.PyDict_SetItem(m, ap0, ap1, hh)
	a = m.M
	if !(0 <= ap2) {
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
	ap3 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[29])))
	ap4 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[18])))
	ap5 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[1])))
	ap6 = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[30])))
	hi = Fn11753(m, mz+891504, tN, ap3, tN, ap4, ap5, ap6)
	a = m.M
	if hi == 0 {
		A = 1
		B = 117
		goto b
	}
	ap7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hi)
	a = m.M
	zm = m.G1
	ap8 = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[1])))
	ap9 = *(*int32)(unsafe.Add(a, uint32(zm)+uint32(_consts[29])))
	aqa = m.Env.PyDict_SetItem(m, ap8, ap9, hi)
	a = m.M
	if !(0 <= aqa) {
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
	aqb = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[31])))
	aqc = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[18])))
	aqd = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[1])))
	aqe = *(*int32)(unsafe.Add(a, uint32(mA)+uint32(_consts[32])))
	hj = Fn11753(m, mA+891520, tO, aqb, tO, aqc, aqd, aqe)
	a = m.M
	if hj == 0 {
		A = 1
		B = 137
		goto b
	}
	aqf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hj)
	a = m.M
	zp = m.G1
	aqg = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[1])))
	aqh = *(*int32)(unsafe.Add(a, uint32(zp)+uint32(_consts[31])))
	aqi = m.Env.PyDict_SetItem(m, aqg, aqh, hj)
	a = m.M
	if !(0 <= aqi) {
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
	aqj = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[33])))
	aqk = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[18])))
	aql = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[1])))
	aqm = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[34])))
	hk = Fn11753(m, mB+891536, tP, aqj, tP, aqk, aql, aqm)
	a = m.M
	if hk == 0 {
		A = 1
		B = 153
		goto b
	}
	aqn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hk)
	a = m.M
	zs = m.G1
	aqo = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[1])))
	aqp = *(*int32)(unsafe.Add(a, uint32(zs)+uint32(_consts[33])))
	aqq = m.Env.PyDict_SetItem(m, aqo, aqp, hk)
	a = m.M
	if !(0 <= aqq) {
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
	aqr = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[35])))
	aqs = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[18])))
	aqt = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[1])))
	aqu = *(*int32)(unsafe.Add(a, uint32(mC)+uint32(_consts[36])))
	hl = Fn11753(m, mC+891552, tQ, aqr, tQ, aqs, aqt, aqu)
	a = m.M
	if hl == 0 {
		A = 1
		B = 161
		goto b
	}
	aqv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hl)
	a = m.M
	zv = m.G1
	aqw = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[1])))
	aqx = *(*int32)(unsafe.Add(a, uint32(zv)+uint32(_consts[35])))
	aqy = m.Env.PyDict_SetItem(m, aqw, aqx, hl)
	a = m.M
	if !(0 <= aqy) {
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
	aqz = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[37])))
	aqA = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[18])))
	aqB = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[1])))
	aqC = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[38])))
	hm = Fn11753(m, mD+891568, tR, aqz, tR, aqA, aqB, aqC)
	a = m.M
	if hm == 0 {
		A = 1
		B = 181
		goto b
	}
	aqD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hm)
	a = m.M
	zy = m.G1
	aqE = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[1])))
	aqF = *(*int32)(unsafe.Add(a, uint32(zy)+uint32(_consts[37])))
	aqG = m.Env.PyDict_SetItem(m, aqE, aqF, hm)
	a = m.M
	if !(0 <= aqG) {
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
	aqH = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[39])))
	aqI = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[18])))
	aqJ = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[1])))
	aqK = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[40])))
	hn = Fn11753(m, mE+891584, tS, aqH, tS, aqI, aqJ, aqK)
	a = m.M
	if hn == 0 {
		A = 1
		B = 197
		goto b
	}
	aqL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hn)
	a = m.M
	zB = m.G1
	aqM = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[1])))
	aqN = *(*int32)(unsafe.Add(a, uint32(zB)+uint32(_consts[39])))
	aqO = m.Env.PyDict_SetItem(m, aqM, aqN, hn)
	a = m.M
	if !(0 <= aqO) {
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
	aqP = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[41])))
	aqQ = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[18])))
	aqR = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[1])))
	aqS = *(*int32)(unsafe.Add(a, uint32(mF)+uint32(_consts[42])))
	ho = Fn11753(m, mF+891600, tT, aqP, tT, aqQ, aqR, aqS)
	a = m.M
	if ho == 0 {
		A = 1
		B = 252
		goto b
	}
	aqT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ho)
	a = m.M
	zE = m.G1
	aqU = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[1])))
	aqV = *(*int32)(unsafe.Add(a, uint32(zE)+uint32(_consts[41])))
	aqW = m.Env.PyDict_SetItem(m, aqU, aqV, ho)
	a = m.M
	if !(0 <= aqW) {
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
	aqX = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[43])))
	aqY = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[18])))
	aqZ = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[1])))
	aq0 = *(*int32)(unsafe.Add(a, uint32(mG)+uint32(_consts[44])))
	hp = Fn11753(m, mG+891616, tU, aqX, tU, aqY, aqZ, aq0)
	a = m.M
	if hp == 0 {
		A = 1
		B = 301
		goto b
	}
	aq1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hp)
	a = m.M
	zH = m.G1
	aq2 = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[1])))
	aq3 = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[43])))
	aq4 = m.Env.PyDict_SetItem(m, aq2, aq3, hp)
	a = m.M
	if !(0 <= aq4) {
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
	aq5 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[45])))
	aq6 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[18])))
	aq7 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[1])))
	aq8 = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[46])))
	hq = Fn11753(m, mH+891632, tV, aq5, tV, aq6, aq7, aq8)
	a = m.M
	if hq == 0 {
		A = 1
		B = 355
		goto b
	}
	aq9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hq)
	a = m.M
	zK = m.G1
	ara = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[1])))
	arb = *(*int32)(unsafe.Add(a, uint32(zK)+uint32(_consts[45])))
	arc = m.Env.PyDict_SetItem(m, ara, arb, hq)
	a = m.M
	if !(0 <= arc) {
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
	ard = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[4])))
	zN = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[47])))
	are = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[18])))
	arf = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[48])))
	u = Fn11751(m, 0, ard, zN, zN, are, arf)
	a = m.M
	if u == 0 {
		A = 1
		B = 380
		goto b
	}
	arg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	arh = m.G9
	zO = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[4])))
	zQ = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[49])))
	if arg != arh {
		goto ly
	}
	ari = m.Env.PyDict_SetItem(m, u, zQ, zP)
	a = m.M
	zR = ari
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
	arj = m.Env.PyObject_SetItem(m, u, zQ, zP)
	a = m.M
	zR = arj
	goto lz
lA:
	mI = m.G1
	tW = 0
	ark = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[50])))
	arl = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[18])))
	arm = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[1])))
	arn = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[51])))
	kr = Fn11753(m, mI+891648, tW, ark, tW, arl, arm, arn)
	a = m.M
	if kr == tW {
		goto aw
	}
	aro = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kr
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	arp = m.G1
	arq = *(*int32)(unsafe.Add(a, uint32(arp)+uint32(_consts[52])))
	hr = Fn11754(m, arq, b+52, -2147483647)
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
	arr = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ars = m.G9
	art = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(art)+uint32(_consts[53])))
	if arr != ars {
		goto lB
	}
	aru = m.Env.PyDict_SetItem(m, u, zV, hr)
	a = m.M
	zW = aru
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
	arv = m.Env.PyObject_SetItem(m, u, zV, hr)
	a = m.M
	zW = arv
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
	arw = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[54])))
	arx = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[18])))
	ary = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[1])))
	arz = *(*int32)(unsafe.Add(a, uint32(mJ)+uint32(_consts[55])))
	ks = Fn11753(m, mJ+891664, tX, arw, tX, arx, ary, arz)
	a = m.M
	if ks == tX {
		goto ax
	}
	arA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ks)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ks
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	arB = m.G1
	arC = *(*int32)(unsafe.Add(a, uint32(arB)+uint32(_consts[52])))
	hs = Fn11754(m, arC, b+52, -2147483647)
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
	arD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	arE = m.G9
	arF = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(arF)+uint32(_consts[56])))
	if arD != arE {
		goto lE
	}
	arG = m.Env.PyDict_SetItem(m, u, z2, hs)
	a = m.M
	z3 = arG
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
	arH = m.Env.PyObject_SetItem(m, u, z2, hs)
	a = m.M
	z3 = arH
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
	arI = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[57])))
	arJ = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[18])))
	arK = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[1])))
	arL = *(*int32)(unsafe.Add(a, uint32(mK)+uint32(_consts[58])))
	kt = Fn11753(m, mK+891680, tY, arI, tY, arJ, arK, arL)
	a = m.M
	if kt == tY {
		goto ay
	}
	arM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kt
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	arN = m.G1
	arO = *(*int32)(unsafe.Add(a, uint32(arN)+uint32(_consts[52])))
	ht = Fn11754(m, arO, b+52, -2147483647)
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
	arP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	arQ = m.G9
	arR = m.G1
	z9 = *(*int32)(unsafe.Add(a, uint32(arR)+uint32(_consts[59])))
	if arP != arQ {
		goto lH
	}
	arS = m.Env.PyDict_SetItem(m, u, z9, ht)
	a = m.M
	Aa = arS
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
	arT = m.Env.PyObject_SetItem(m, u, z9, ht)
	a = m.M
	Aa = arT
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
	arU = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[60])))
	arV = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[18])))
	arW = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[1])))
	arX = *(*int32)(unsafe.Add(a, uint32(mL)+uint32(_consts[61])))
	fk = Fn11753(m, mL+891696, tZ, arU, tZ, arV, arW, arX)
	a = m.M
	if fk == 0 {
		a5 = 407
		a6 = tZ
		a7 = u
		goto i
	}
	arY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fk)
	a = m.M
	arZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ar0 = m.G9
	ar1 = m.G1
	Ae = *(*int32)(unsafe.Add(a, uint32(ar1)+uint32(_consts[62])))
	if arZ != ar0 {
		goto lK
	}
	ar2 = m.Env.PyDict_SetItem(m, u, Ae, fk)
	a = m.M
	Af = ar2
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
	ar3 = m.Env.PyObject_SetItem(m, u, Ae, fk)
	a = m.M
	Af = ar3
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
	ar4 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[63])))
	ar5 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[18])))
	ar6 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[1])))
	ar7 = *(*int32)(unsafe.Add(a, uint32(mM)+uint32(_consts[64])))
	fl = Fn11753(m, mM+891712, t0, ar4, t0, ar5, ar6, ar7)
	a = m.M
	if fl == 0 {
		a5 = 416
		a6 = t0
		a7 = u
		goto i
	}
	ar8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fl)
	a = m.M
	ar9 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	asa = m.G9
	asb = m.G1
	Aj = *(*int32)(unsafe.Add(a, uint32(asb)+uint32(_consts[65])))
	if ar9 != asa {
		goto lN
	}
	asc = m.Env.PyDict_SetItem(m, u, Aj, fl)
	a = m.M
	Ak = asc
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
	asd = m.Env.PyObject_SetItem(m, u, Aj, fl)
	a = m.M
	Ak = asd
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
	ase = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[66])))
	asf = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[18])))
	asg = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[1])))
	ash = *(*int32)(unsafe.Add(a, uint32(mN)+uint32(_consts[67])))
	hu = Fn11753(m, mN+891728, 2, ase, Ao, asf, asg, ash)
	a = m.M
	if hu == 0 {
		fe = 423
		ff = Ao
		fg = 0
		fh = u
		goto l
	}
	asi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hu)
	a = m.M
	hv = Fn11755(m, hu)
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
	asj = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ask = m.G9
	asl = m.G1
	Ar = *(*int32)(unsafe.Add(a, uint32(asl)+uint32(_consts[68])))
	if asj != ask {
		goto lQ
	}
	asm = m.Env.PyDict_SetItem(m, u, Ar, hv)
	a = m.M
	As = asm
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
	asn = m.Env.PyObject_SetItem(m, u, Ar, hv)
	a = m.M
	As = asn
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
	aso = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[69])))
	asp = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[18])))
	asq = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[1])))
	asr = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[70])))
	hw = Fn11753(m, mO+891744, 2, aso, Aw, asp, asq, asr)
	a = m.M
	if hw == 0 {
		fe = 436
		ff = Aw
		fg = 0
		fh = u
		goto l
	}
	ass = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hw)
	a = m.M
	hx = Fn11755(m, hw)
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
	ast = *(*int32)(unsafe.Add(a, uint32(u)+4))
	asu = m.G9
	asv = m.G1
	Az = *(*int32)(unsafe.Add(a, uint32(asv)+uint32(_consts[71])))
	if ast != asu {
		goto lT
	}
	asw = m.Env.PyDict_SetItem(m, u, Az, hx)
	a = m.M
	AA = asw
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
	asx = m.Env.PyObject_SetItem(m, u, Az, hx)
	a = m.M
	AA = asx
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
	asy = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[72])))
	asz = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[18])))
	asA = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[1])))
	asB = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[73])))
	hy = Fn11753(m, mP+891760, 2, asy, AE, asz, asA, asB)
	a = m.M
	if hy == 0 {
		fe = 461
		ff = AE
		fg = 0
		fh = u
		goto l
	}
	asC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hy)
	a = m.M
	hz = Fn11755(m, hy)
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
	asD = *(*int32)(unsafe.Add(a, uint32(u)+4))
	asE = m.G9
	asF = m.G1
	AH = *(*int32)(unsafe.Add(a, uint32(asF)+uint32(_consts[74])))
	if asD != asE {
		goto lW
	}
	asG = m.Env.PyDict_SetItem(m, u, AH, hz)
	a = m.M
	AI = asG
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
	asH = m.Env.PyObject_SetItem(m, u, AH, hz)
	a = m.M
	AI = asH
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
	asI = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[75])))
	asJ = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[18])))
	asK = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[1])))
	asL = *(*int32)(unsafe.Add(a, uint32(mQ)+uint32(_consts[76])))
	hA = Fn11753(m, mQ+891776, 2, asI, AM, asJ, asK, asL)
	a = m.M
	if hA == 0 {
		fe = 466
		ff = AM
		fg = 0
		fh = u
		goto l
	}
	asM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hA)
	a = m.M
	hB = Fn11755(m, hA)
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
	asN = *(*int32)(unsafe.Add(a, uint32(u)+4))
	asO = m.G9
	asP = m.G1
	AP = *(*int32)(unsafe.Add(a, uint32(asP)+uint32(_consts[77])))
	if asN != asO {
		goto lZ
	}
	asQ = m.Env.PyDict_SetItem(m, u, AP, hB)
	a = m.M
	AQ = asQ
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
	asR = m.Env.PyObject_SetItem(m, u, AP, hB)
	a = m.M
	AQ = asR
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
	asS = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[78])))
	asT = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[18])))
	asU = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[1])))
	asV = *(*int32)(unsafe.Add(a, uint32(mR)+uint32(_consts[79])))
	hC = Fn11753(m, mR+891792, 2, asS, AU, asT, asU, asV)
	a = m.M
	if hC == 0 {
		fe = 491
		ff = AU
		fg = 0
		fh = u
		goto l
	}
	asW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hC)
	a = m.M
	hD = Fn11755(m, hC)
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
	asX = *(*int32)(unsafe.Add(a, uint32(u)+4))
	asY = m.G9
	asZ = m.G1
	AX = *(*int32)(unsafe.Add(a, uint32(asZ)+uint32(_consts[80])))
	if asX != asY {
		goto l2
	}
	as0 = m.Env.PyDict_SetItem(m, u, AX, hD)
	a = m.M
	AY = as0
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
	as1 = m.Env.PyObject_SetItem(m, u, AX, hD)
	a = m.M
	AY = as1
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
	as2 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[81])))
	as3 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[18])))
	as4 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[1])))
	as5 = *(*int32)(unsafe.Add(a, uint32(mS)+uint32(_consts[82])))
	hE = Fn11753(m, mS+891808, 2, as2, A2, as3, as4, as5)
	a = m.M
	if hE == 0 {
		fe = 525
		ff = A2
		fg = 0
		fh = u
		goto l
	}
	as6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hE)
	a = m.M
	hF = Fn11755(m, hE)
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
	as7 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	as8 = m.G9
	as9 = m.G1
	A5 = *(*int32)(unsafe.Add(a, uint32(as9)+uint32(_consts[83])))
	if as7 != as8 {
		goto l5
	}
	ata = m.Env.PyDict_SetItem(m, u, A5, hF)
	a = m.M
	A6 = ata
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
	atb = m.Env.PyObject_SetItem(m, u, A5, hF)
	a = m.M
	A6 = atb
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
	atc = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[84])))
	atd = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[18])))
	ate = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[1])))
	atf = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[85])))
	fm = Fn11753(m, mT+891824, t1, atc, t1, atd, ate, atf)
	a = m.M
	if fm == 0 {
		fe = 549
		ff = t1
		fg = 0
		fh = u
		goto l
	}
	atg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fm)
	a = m.M
	ath = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ati = m.G9
	atj = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(atj)+uint32(_consts[86])))
	if ath != ati {
		goto l8
	}
	atk = m.Env.PyDict_SetItem(m, u, Ba, fm)
	a = m.M
	Bb = atk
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
	atl = m.Env.PyObject_SetItem(m, u, Ba, fm)
	a = m.M
	Bb = atl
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
	atm = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[4])))
	atn = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[47])))
	ato = m.G8
	hG = Fn11752(m, ato, atn, atm, u)
	a = m.M
	if hG == 0 {
		al1 = 380
		al2 = u
		goto az
	}
	atp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hG)
	a = m.M
	Bg = 0
	Bh = m.G1
	atq = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[1])))
	atr = *(*int32)(unsafe.Add(a, uint32(Bh)+uint32(_consts[47])))
	ats = m.Env.PyDict_SetItem(m, atq, atr, hG)
	a = m.M
	if !(Bg <= ats) {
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
	att = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[1])))
	atu = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[87])))
	atv = m.G5
	atw = m.Env.PyDict_SetItem(m, att, atu, atv)
	a = m.M
	if !(0 <= atw) {
		A = 1
		B = 553
		goto b
	}
	atx = m.G1
	aty = *(*int32)(unsafe.Add(a, uint32(atx)+uint32(_consts[47])))
	ku = Fn11756(m, aty)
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
		al1 = 556
		al2 = ku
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
	ay = Fn11749(m, aW)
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
	aB = Fn11750(m, ay)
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
	atz = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[18])))
	atA = *(*int32)(unsafe.Add(a, uint32(t3)+uint32(_consts[89])))
	C = Fn11751(m, aB, ay, Bs, Bs, atz, atA)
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
	atD = *(*int32)(unsafe.Add(a, uint32(C)+4))
	atE = m.G9
	Bx = m.G1
	By = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[4])))
	Bz = *(*int32)(unsafe.Add(a, uint32(Bx)+uint32(_consts[49])))
	if atD != atE {
		goto mc
	}
	atF = m.Env.PyDict_SetItem(m, C, Bz, By)
	a = m.M
	BA = atF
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
	atG = m.Env.PyObject_SetItem(m, C, Bz, By)
	a = m.M
	BA = atG
	goto md
me:
	t5 = 0
	mU = m.G1
	atH = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[90])))
	atI = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[18])))
	atJ = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[1])))
	atK = *(*int32)(unsafe.Add(a, uint32(mU)+uint32(_consts[91])))
	fn = Fn11753(m, mU+891840, t5, atH, t5, atI, atJ, atK)
	a = m.M
	if fn != 0 {
		goto mf
	}
	alA = 0
	alB = t5
mg:
	cQ = 0
	E = 566
	z = C
	F = cQ
	G = ay
	H = alA
	I = aK
	J = aB
	K = alB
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
	atL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fn)
	a = m.M
	atM = *(*int32)(unsafe.Add(a, uint32(C)+4))
	atN = m.G9
	atO = m.G1
	BC = *(*int32)(unsafe.Add(a, uint32(atO)+uint32(_consts[92])))
	if atM != atN {
		goto mh
	}
	atP = m.Env.PyDict_SetItem(m, C, BC, fn)
	a = m.M
	BD = atP
mi:
	BE = 0
	if BE <= BD {
		goto mj
	}
	alA = fn
	alB = BE
	goto mg
mh:
	atQ = m.Env.PyObject_SetItem(m, C, BC, fn)
	a = m.M
	BD = atQ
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
	atR = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[93])))
	atS = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[18])))
	atT = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[1])))
	atU = *(*int32)(unsafe.Add(a, uint32(mV)+uint32(_consts[94])))
	fo = Fn11753(m, mV+891856, t6, atR, t6, atS, atT, atU)
	a = m.M
	if fo != 0 {
		goto mk
	}
	aly = 0
	alz = t6
ml:
	cP = 0
	E = 569
	z = C
	F = cP
	G = ay
	H = aly
	I = aK
	J = aB
	K = alz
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
	atV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	atW = *(*int32)(unsafe.Add(a, uint32(C)+4))
	atX = m.G9
	atY = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(atY)+uint32(_consts[95])))
	if atW != atX {
		goto mm
	}
	atZ = m.Env.PyDict_SetItem(m, C, BH, fo)
	a = m.M
	BI = atZ
mn:
	BJ = 0
	if BJ <= BI {
		goto mo
	}
	aly = fo
	alz = BJ
	goto ml
mm:
	at0 = m.Env.PyObject_SetItem(m, C, BH, fo)
	a = m.M
	BI = at0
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
	at1 = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[96])))
	at2 = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[18])))
	at3 = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[1])))
	at4 = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[97])))
	fp = Fn11753(m, mW+891872, t7, at1, t7, at2, at3, at4)
	a = m.M
	if fp != 0 {
		goto mp
	}
	alw = 0
	alx = t7
mq:
	cO = 0
	E = 576
	z = C
	F = cO
	G = ay
	H = alw
	I = aK
	J = aB
	K = alx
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
	at5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fp)
	a = m.M
	at6 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	at7 = m.G9
	at8 = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(at8)+uint32(_consts[98])))
	if at6 != at7 {
		goto mr
	}
	at9 = m.Env.PyDict_SetItem(m, C, BM, fp)
	a = m.M
	BN = at9
ms:
	BO = 0
	if BO <= BN {
		goto mt
	}
	alw = fp
	alx = BO
	goto mq
mr:
	aua = m.Env.PyObject_SetItem(m, C, BM, fp)
	a = m.M
	BN = aua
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
	aub = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[99])))
	auc = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[18])))
	aud = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[1])))
	aue = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[100])))
	fq = Fn11753(m, mX+891888, t8, aub, t8, auc, aud, aue)
	a = m.M
	if fq != 0 {
		goto mu
	}
	alu = 0
	alv = t8
mv:
	cN = 0
	E = 588
	z = C
	F = cN
	G = ay
	H = alu
	I = aK
	J = aB
	K = cN
	L = cN
	N = cN
	O = cN
	P = alv
	Q = cN
	R = cN
	S = cN
	T = cN
	U = cN
	V = cN
	goto c
mu:
	auf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fq)
	a = m.M
	aug = *(*int32)(unsafe.Add(a, uint32(C)+4))
	auh = m.G9
	aui = m.G1
	BR = *(*int32)(unsafe.Add(a, uint32(aui)+uint32(_consts[101])))
	if aug != auh {
		goto mw
	}
	auj = m.Env.PyDict_SetItem(m, C, BR, fq)
	a = m.M
	BS = auj
mx:
	BT = 0
	if BT <= BS {
		goto my
	}
	alu = fq
	alv = BT
	goto mv
mw:
	auk = m.Env.PyObject_SetItem(m, C, BR, fq)
	a = m.M
	BS = auk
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
	aul = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[102])))
	aum = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[18])))
	aun = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[1])))
	auo = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[103])))
	fr = Fn11753(m, mY+891904, t9, aul, t9, aum, aun, auo)
	a = m.M
	if fr != 0 {
		goto mz
	}
	als = 0
	alt = t9
mA:
	cM = 0
	E = 593
	z = C
	F = cM
	G = ay
	H = als
	I = aK
	J = aB
	K = cM
	L = cM
	N = cM
	O = cM
	P = alt
	Q = cM
	R = cM
	S = cM
	T = cM
	U = cM
	V = cM
	goto c
mz:
	aup = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fr)
	a = m.M
	auq = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aur = m.G9
	aus = m.G1
	BW = *(*int32)(unsafe.Add(a, uint32(aus)+uint32(_consts[104])))
	if auq != aur {
		goto mB
	}
	aut = m.Env.PyDict_SetItem(m, C, BW, fr)
	a = m.M
	BX = aut
mC:
	BY = 0
	if BY <= BX {
		goto mD
	}
	als = fr
	alt = BY
	goto mA
mB:
	auu = m.Env.PyObject_SetItem(m, C, BW, fr)
	a = m.M
	BX = auu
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
	auv = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[105])))
	auw = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[18])))
	aux = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[1])))
	auy = *(*int32)(unsafe.Add(a, uint32(mZ)+uint32(_consts[106])))
	fs = Fn11753(m, mZ+891920, ua, auv, ua, auw, aux, auy)
	a = m.M
	if fs != 0 {
		goto mE
	}
	alq = 0
	alr = ua
mF:
	cL = 0
	E = 598
	z = C
	F = cL
	G = ay
	H = alq
	I = aK
	J = aB
	K = cL
	L = cL
	N = cL
	O = cL
	P = alr
	Q = cL
	R = cL
	S = cL
	T = cL
	U = cL
	V = cL
	goto c
mE:
	auz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fs)
	a = m.M
	auA = *(*int32)(unsafe.Add(a, uint32(C)+4))
	auB = m.G9
	auC = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(auC)+uint32(_consts[107])))
	if auA != auB {
		goto mG
	}
	auD = m.Env.PyDict_SetItem(m, C, B1, fs)
	a = m.M
	B2 = auD
mH:
	B3 = 0
	if B3 <= B2 {
		goto mI
	}
	alq = fs
	alr = B3
	goto mF
mG:
	auE = m.Env.PyObject_SetItem(m, C, B1, fs)
	a = m.M
	B2 = auE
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
	auF = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[108])))
	auG = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[18])))
	auH = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[1])))
	auI = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[109])))
	ft = Fn11753(m, m0+891936, ub, auF, ub, auG, auH, auI)
	a = m.M
	if ft != 0 {
		goto mJ
	}
	alo = 0
	alp = ub
mK:
	cK = 0
	E = 601
	z = C
	F = cK
	G = ay
	H = alo
	I = aK
	J = aB
	K = cK
	L = cK
	N = cK
	O = cK
	P = alp
	Q = cK
	R = cK
	S = cK
	T = cK
	U = cK
	V = cK
	goto c
mJ:
	auJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ft)
	a = m.M
	auK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	auL = m.G9
	auM = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(auM)+uint32(_consts[110])))
	if auK != auL {
		goto mL
	}
	auN = m.Env.PyDict_SetItem(m, C, B6, ft)
	a = m.M
	B7 = auN
mM:
	B8 = 0
	if B8 <= B7 {
		goto mN
	}
	alo = ft
	alp = B8
	goto mK
mL:
	auO = m.Env.PyObject_SetItem(m, C, B6, ft)
	a = m.M
	B7 = auO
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
	auP = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[111])))
	auQ = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[18])))
	auR = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[1])))
	auS = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[112])))
	fu = Fn11753(m, m1+891952, uc, auP, uc, auQ, auR, auS)
	a = m.M
	if fu != 0 {
		goto mO
	}
	alm = 0
	aln = uc
mP:
	cJ = 0
	E = 604
	z = C
	F = cJ
	G = ay
	H = alm
	I = aK
	J = aB
	K = cJ
	L = cJ
	N = cJ
	O = cJ
	P = aln
	Q = cJ
	R = cJ
	S = cJ
	T = cJ
	U = cJ
	V = cJ
	goto c
mO:
	auT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fu)
	a = m.M
	auU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	auV = m.G9
	auW = m.G1
	Cb = *(*int32)(unsafe.Add(a, uint32(auW)+uint32(_consts[113])))
	if auU != auV {
		goto mQ
	}
	auX = m.Env.PyDict_SetItem(m, C, Cb, fu)
	a = m.M
	Cc = auX
mR:
	Cd = 0
	if Cd <= Cc {
		goto mS
	}
	alm = fu
	aln = Cd
	goto mP
mQ:
	auY = m.Env.PyObject_SetItem(m, C, Cb, fu)
	a = m.M
	Cc = auY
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
	auZ = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[114])))
	au0 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[18])))
	au1 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[1])))
	au2 = *(*int32)(unsafe.Add(a, uint32(m2)+uint32(_consts[115])))
	fv = Fn11753(m, m2+891968, ud, auZ, ud, au0, au1, au2)
	a = m.M
	if fv != 0 {
		goto mT
	}
	alk = 0
	all = ud
mU:
	cI = 0
	E = 607
	z = C
	F = cI
	G = ay
	H = alk
	I = aK
	J = aB
	K = cI
	L = cI
	N = cI
	O = cI
	P = all
	Q = cI
	R = cI
	S = cI
	T = cI
	U = cI
	V = cI
	goto c
mT:
	au3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fv)
	a = m.M
	au4 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	au5 = m.G9
	au6 = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(au6)+uint32(_consts[116])))
	if au4 != au5 {
		goto mV
	}
	au7 = m.Env.PyDict_SetItem(m, C, Cg, fv)
	a = m.M
	Ch = au7
mW:
	Ci = 0
	if Ci <= Ch {
		goto mX
	}
	alk = fv
	all = Ci
	goto mU
mV:
	au8 = m.Env.PyObject_SetItem(m, C, Cg, fv)
	a = m.M
	Ch = au8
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
	au9 = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[117])))
	ava = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[18])))
	avb = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[1])))
	avc = *(*int32)(unsafe.Add(a, uint32(m3)+uint32(_consts[118])))
	fw = Fn11753(m, m3+891984, ue, au9, ue, ava, avb, avc)
	a = m.M
	if fw != 0 {
		goto mY
	}
	ali = 0
	alj = ue
mZ:
	cH = 0
	E = 610
	z = C
	F = cH
	G = ay
	H = ali
	I = aK
	J = aB
	K = cH
	L = cH
	N = cH
	O = cH
	P = alj
	Q = cH
	R = cH
	S = cH
	T = cH
	U = cH
	V = cH
	goto c
mY:
	avd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fw)
	a = m.M
	ave = *(*int32)(unsafe.Add(a, uint32(C)+4))
	avf = m.G9
	avg = m.G1
	Cl = *(*int32)(unsafe.Add(a, uint32(avg)+uint32(_consts[86])))
	if ave != avf {
		goto m0
	}
	avh = m.Env.PyDict_SetItem(m, C, Cl, fw)
	a = m.M
	Cm = avh
m1:
	Cn = 0
	if Cn <= Cm {
		goto m2
	}
	ali = fw
	alj = Cn
	goto mZ
m0:
	avi = m.Env.PyObject_SetItem(m, C, Cl, fw)
	a = m.M
	Cm = avi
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
	avj = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[119])))
	avk = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[18])))
	avl = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[1])))
	avm = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[120])))
	dS = Fn11753(m, m4+892000, uf, avj, uf, avk, avl, avm)
	a = m.M
	if dS != 0 {
		goto m3
	}
	alg = 0
	alh = uf
m4:
	cG = 0
	E = 613
	z = C
	F = cG
	G = ay
	H = alg
	I = aK
	J = aB
	K = cG
	L = cG
	N = cG
	O = cG
	P = cG
	Q = alh
	R = cG
	S = cG
	T = cG
	U = cG
	V = cG
	goto c
m3:
	avn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dS)
	a = m.M
	avo = m.Env.PyList_Append(m, aK, dS)
	a = m.M
	avp = *(*int32)(unsafe.Add(a, uint32(C)+4))
	avq = m.G9
	avr = m.G1
	Cq = *(*int32)(unsafe.Add(a, uint32(avr)+uint32(_consts[121])))
	if avp != avq {
		goto m5
	}
	avs = m.Env.PyDict_SetItem(m, C, Cq, dS)
	a = m.M
	Cr = avs
m6:
	Cs = 0
	if Cs <= Cr {
		goto m7
	}
	alg = dS
	alh = Cs
	goto m4
m5:
	avt = m.Env.PyObject_SetItem(m, C, Cq, dS)
	a = m.M
	Cr = avt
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
	avu = m.G1
	avv = *(*int32)(unsafe.Add(a, uint32(avu)+uint32(_consts[88])))
	dT = Fn11752(m, aB, avv, ay, C)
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
	ak8 = w3
	ak9 = w4
	ala = 0
	alb = w5
	alc = w6
	ald = w7
	ale = w8
	alf = w9
m9:
	sU = 0
	amt = ak8
	amu = ak9
	amv = ala
	amw = alb
	amx = alc
	amy = ald
	amz = ale
	amA = sU
	amB = sU
	amC = sU
	amD = sU
	amE = alf
	goto lh
m8:
	avw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dT)
	a = m.M
	avx = m.G1
	avy = *(*int32)(unsafe.Add(a, uint32(avx)+uint32(_consts[12])))
	fx = Fn11756(m, avy)
	a = m.M
	if fx == 0 {
		ak3 = ug
		goto bz
	}
	avz = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(avz)+uint32(_consts[122])))
	avA = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	Cw = *(*int32)(unsafe.Add(a, uint32(avA)+72))
	if Cw == 0 {
		goto na
	}
	avB = m.T0[Cw].(func(*base.Module, int32, int32) int32)(m, fx, Cv)
	a = m.M
	kv = avB
nb:
	if kv != 0 {
		goto nc
	}
	Cx = 0
	ak4 = Cx
	ak5 = Cx
	ak6 = fx
	ak7 = ug
nd:
	gP = 0
	E = 555
	z = C
	F = ak4
	G = ay
	H = dT
	I = aK
	J = aB
	K = gP
	L = gP
	N = ak5
	O = ak6
	P = gP
	Q = ak7
	R = gP
	S = gP
	T = gP
	U = gP
	V = gP
	goto c
bz:
	w2 = 0
	ak4 = w2
	ak5 = w2
	ak6 = w2
	ak7 = ak3
	goto nd
na:
	avC = m.Env.PyObject_GetAttr(m, fx, Cv)
	a = m.M
	kv = avC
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
	kw = Fn11754(m, kv, b+52, -2147483647)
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
		ak3 = CA
		goto bz
	}
	Fn11757(m, aK, dT)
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
	avD = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[1])))
	avE = *(*int32)(unsafe.Add(a, uint32(CG)+uint32(_consts[88])))
	avF = m.Env.PyDict_SetItem(m, avD, avE, kw)
	a = m.M
	if !(CF <= avF) {
		ak8 = t4
		ak9 = C
		ala = kw
		alb = ay
		alc = dT
		ald = 0
		ale = aB
		alf = CF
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
	avG = m.G1
	avH = *(*int32)(unsafe.Add(a, uint32(avG)+uint32(_consts[47])))
	kx = Fn11756(m, avH)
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
	Y = Fn11749(m, bc)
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
	Z = Fn11750(m, Y)
	a = m.M
	if Z != 0 {
		goto nf
	}
	CW = 0
	CY = CW
	CZ = CW
ng:
	akP = CY
	akQ = 0
	akR = CZ
	akS = 0
nh:
	qv = 0
	akT = qv
	akU = akP
	akV = akQ
	akW = akR
	akX = bc
	akY = qv
	akZ = qv
	ak0 = qv
	ak1 = qv
	ak2 = akS
ni:
	mc = 0
	E = 664
	z = Y
	F = akT
	G = akU
	H = akV
	I = akW
	J = akX
	K = akY
	L = mc
	N = akZ
	O = ak0
	P = ak1
	Q = ak2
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
	avK = m.G1
	avL = m.Env.PyDict_SetItemString(m, c, avK+88144, bc)
	a = m.M
	if C0 <= avL {
		goto bK
	}
	akP = Z
	akQ = c
	akR = 0
	akS = C0
	goto nh
nf:
	uh = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[123])))
	avI = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[18])))
	avJ = *(*int32)(unsafe.Add(a, uint32(uh)+uint32(_consts[124])))
	c = Fn11751(m, Z, Y, CX, CX, avI, avJ)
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
	avM = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[125])))
	avN = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[18])))
	avO = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[1])))
	avP = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[126])))
	fy = Fn11753(m, m5+892016, rW, avM, rW, avN, avO, avP)
	a = m.M
	if fy == rW {
		aa = C3
		ab = rW
		goto d
	}
	avQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fy)
	a = m.M
	avR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	avS = m.G9
	avT = m.G1
	C4 = *(*int32)(unsafe.Add(a, uint32(avT)+uint32(_consts[107])))
	if avR != avS {
		goto nk
	}
	avU = m.Env.PyDict_SetItem(m, c, C4, fy)
	a = m.M
	C5 = avU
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
	avV = m.Env.PyObject_SetItem(m, c, C4, fy)
	a = m.M
	C5 = avV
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
	avW = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[127])))
	avX = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[18])))
	avY = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[1])))
	avZ = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[128])))
	fz = Fn11753(m, m6+892032, rX, avW, rX, avX, avY, avZ)
	a = m.M
	if fz == rX {
		aa = C9
		ab = rX
		goto d
	}
	av0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fz)
	a = m.M
	av1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av2 = m.G9
	av3 = m.G1
	Da = *(*int32)(unsafe.Add(a, uint32(av3)+uint32(_consts[110])))
	if av1 != av2 {
		goto nn
	}
	av4 = m.Env.PyDict_SetItem(m, c, Da, fz)
	a = m.M
	Db = av4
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
	av5 = m.Env.PyObject_SetItem(m, c, Da, fz)
	a = m.M
	Db = av5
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
	av6 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[129])))
	av7 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[18])))
	av8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[1])))
	av9 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[130])))
	fA = Fn11753(m, m7+892048, rY, av6, rY, av7, av8, av9)
	a = m.M
	if fA == rY {
		aa = Df
		ab = rY
		goto d
	}
	awa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fA)
	a = m.M
	awb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	awc = m.G9
	awd = m.G1
	Dg = *(*int32)(unsafe.Add(a, uint32(awd)+uint32(_consts[131])))
	if awb != awc {
		goto nq
	}
	awe = m.Env.PyDict_SetItem(m, c, Dg, fA)
	a = m.M
	Dh = awe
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
	amF = dU
	amG = Y
	amH = kz
	amI = Z
	amJ = c
	amK = dV
	amL = dW
	amM = kz
	amN = kz
	amO = kz
	amP = kz
	amQ = kz
	amR = dX
	goto li
nq:
	awf = m.Env.PyObject_SetItem(m, c, Dg, fA)
	a = m.M
	Dh = awf
	goto nr
bO:
	akO = 0
	aD = akN
	aE = Y
	aF = Z
	aG = c
	aH = akO
	aI = akO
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
	axE = m.G1
	axF = *(*int32)(unsafe.Add(a, uint32(axE)+uint32(_consts[12])))
	fJ = Fn11756(m, axF)
	a = m.M
	if fJ == uk {
		aa = nh
		ab = uk
		goto d
	}
	axG = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(axG)+uint32(_consts[132])))
	axH = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	Ef = *(*int32)(unsafe.Add(a, uint32(axH)+72))
	if Ef == 0 {
		goto nu
	}
	axI = m.T0[Ef].(func(*base.Module, int32, int32) int32)(m, fJ, Ee)
	a = m.M
	hK = axI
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
	awg = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[133])))
	awh = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[18])))
	awi = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[1])))
	awj = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[134])))
	fB = Fn11753(m, m8+892064, rZ, awg, rZ, awh, awi, awj)
	a = m.M
	if fB == rZ {
		aa = Dl
		ab = rZ
		goto d
	}
	awk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fB)
	a = m.M
	awl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	awm = m.G9
	awn = m.G1
	Dm = *(*int32)(unsafe.Add(a, uint32(awn)+uint32(_consts[135])))
	if awl != awm {
		goto nx
	}
	awo = m.Env.PyDict_SetItem(m, c, Dm, fB)
	a = m.M
	Dn = awo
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
	awp = m.Env.PyObject_SetItem(m, c, Dm, fB)
	a = m.M
	Dn = awp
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
	awq = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[136])))
	awr = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[18])))
	aws = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[1])))
	awt = *(*int32)(unsafe.Add(a, uint32(m9)+uint32(_consts[137])))
	fC = Fn11753(m, m9+892080, r0, awq, r0, awr, aws, awt)
	a = m.M
	if fC == r0 {
		aa = Dr
		ab = r0
		goto d
	}
	awu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fC)
	a = m.M
	awv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aww = m.G9
	awx = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(awx)+uint32(_consts[138])))
	if awv != aww {
		goto nA
	}
	awy = m.Env.PyDict_SetItem(m, c, Ds, fC)
	a = m.M
	Dt = awy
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
	awz = m.Env.PyObject_SetItem(m, c, Ds, fC)
	a = m.M
	Dt = awz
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
	awA = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[139])))
	awB = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[18])))
	awC = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[1])))
	awD = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[140])))
	fD = Fn11753(m, na+892096, r1, awA, r1, awB, awC, awD)
	a = m.M
	if fD == r1 {
		aa = Dx
		ab = r1
		goto d
	}
	awE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fD)
	a = m.M
	awF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	awG = m.G9
	awH = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(awH)+uint32(_consts[98])))
	if awF != awG {
		goto nD
	}
	awI = m.Env.PyDict_SetItem(m, c, Dy, fD)
	a = m.M
	Dz = awI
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
	awJ = m.Env.PyObject_SetItem(m, c, Dy, fD)
	a = m.M
	Dz = awJ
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
	awK = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[141])))
	awL = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[18])))
	awM = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[1])))
	awN = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[142])))
	fE = Fn11753(m, nb+892112, r2, awK, r2, awL, awM, awN)
	a = m.M
	if fE == r2 {
		aa = DD
		ab = r2
		goto d
	}
	awO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fE)
	a = m.M
	awP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	awQ = m.G9
	awR = m.G1
	DE = *(*int32)(unsafe.Add(a, uint32(awR)+uint32(_consts[95])))
	if awP != awQ {
		goto nG
	}
	awS = m.Env.PyDict_SetItem(m, c, DE, fE)
	a = m.M
	DF = awS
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
	awT = m.Env.PyObject_SetItem(m, c, DE, fE)
	a = m.M
	DF = awT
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
	awU = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[143])))
	awV = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[18])))
	awW = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[1])))
	awX = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[144])))
	fF = Fn11753(m, nc+892128, r3, awU, r3, awV, awW, awX)
	a = m.M
	if fF == r3 {
		aa = DJ
		ab = r3
		goto d
	}
	awY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fF)
	a = m.M
	awZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw0 = m.G9
	aw1 = m.G1
	DK = *(*int32)(unsafe.Add(a, uint32(aw1)+uint32(_consts[113])))
	if awZ != aw0 {
		goto nJ
	}
	aw2 = m.Env.PyDict_SetItem(m, c, DK, fF)
	a = m.M
	DL = aw2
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
	aw3 = m.Env.PyObject_SetItem(m, c, DK, fF)
	a = m.M
	DL = aw3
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
	aw4 = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[145])))
	aw5 = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[18])))
	aw6 = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[1])))
	aw7 = *(*int32)(unsafe.Add(a, uint32(nd)+uint32(_consts[146])))
	fG = Fn11753(m, nd+892144, r4, aw4, r4, aw5, aw6, aw7)
	a = m.M
	if fG == r4 {
		aa = DP
		ab = r4
		goto d
	}
	aw8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fG)
	a = m.M
	aw9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	axa = m.G9
	axb = m.G1
	DQ = *(*int32)(unsafe.Add(a, uint32(axb)+uint32(_consts[147])))
	if aw9 != axa {
		goto nM
	}
	axc = m.Env.PyDict_SetItem(m, c, DQ, fG)
	a = m.M
	DR = axc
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
	axd = m.Env.PyObject_SetItem(m, c, DQ, fG)
	a = m.M
	DR = axd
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
	axe = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[148])))
	axf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[18])))
	axg = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[1])))
	axh = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[149])))
	fH = Fn11753(m, ne+892160, r5, axe, r5, axf, axg, axh)
	a = m.M
	if fH == r5 {
		aa = DV
		ab = r5
		goto d
	}
	axi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fH)
	a = m.M
	axj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	axk = m.G9
	axl = m.G1
	DW = *(*int32)(unsafe.Add(a, uint32(axl)+uint32(_consts[150])))
	if axj != axk {
		goto nP
	}
	axm = m.Env.PyDict_SetItem(m, c, DW, fH)
	a = m.M
	DX = axm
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
	axn = m.Env.PyObject_SetItem(m, c, DW, fH)
	a = m.M
	DX = axn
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
	axo = m.G1
	axp = *(*int32)(unsafe.Add(a, uint32(axo)+uint32(_consts[12])))
	fI = Fn11756(m, axp)
	a = m.M
	if fI == ui {
		aa = nf
		ab = ui
		goto d
	}
	axq = m.G1
	D1 = *(*int32)(unsafe.Add(a, uint32(axq)+uint32(_consts[132])))
	axr = *(*int32)(unsafe.Add(a, uint32(fI)+4))
	D2 = *(*int32)(unsafe.Add(a, uint32(axr)+72))
	if D2 == 0 {
		goto nS
	}
	axs = m.T0[D2].(func(*base.Module, int32, int32) int32)(m, fI, D1)
	a = m.M
	hI = axs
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
	axt = m.Env.PyObject_GetAttr(m, fI, D1)
	a = m.M
	hI = axt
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
	axu = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[151])))
	axv = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[18])))
	axw = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[1])))
	axx = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[152])))
	ky = Fn11753(m, ng+892176, uj, axu, uj, axv, axw, axx)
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
	axy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ky)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ky
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hJ = Fn11754(m, hI, b+52, -2147483647)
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
		akN = nf
		goto bO
	}
	axz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	axA = m.G9
	axB = m.G1
	D9 = *(*int32)(unsafe.Add(a, uint32(axB)+uint32(_consts[153])))
	if axz != axA {
		goto nV
	}
	axC = m.Env.PyDict_SetItem(m, c, D9, hJ)
	a = m.M
	Ea = axC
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
	axD = m.Env.PyObject_SetItem(m, c, D9, hJ)
	a = m.M
	Ea = axD
	goto nW
nu:
	axJ = m.Env.PyObject_GetAttr(m, fJ, Ee)
	a = m.M
	hK = axJ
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
	axK = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[154])))
	axL = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[18])))
	axM = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[1])))
	axN = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[155])))
	kA = Fn11753(m, ni+892192, ul, axK, ul, axL, axM, axN)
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
	axO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	hL = Fn11754(m, hK, b+52, -2147483647)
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
		akN = nh
		goto bO
	}
	axP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	axQ = m.G9
	axR = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(axR)+uint32(_consts[156])))
	if axP != axQ {
		goto nX
	}
	axS = m.Env.PyDict_SetItem(m, c, Em, hL)
	a = m.M
	En = axS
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
	amS = qr
	amT = Y
	amU = jY
	amV = Z
	amW = c
	amX = qs
	amY = qt
	amZ = jY
	am0 = jY
	am1 = jY
	am2 = jY
	am3 = jY
	am4 = qu
	am5 = jY
	goto lj
nX:
	axT = m.Env.PyObject_SetItem(m, c, Em, hL)
	a = m.M
	En = axT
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
	axU = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[157])))
	axV = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[18])))
	axW = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[1])))
	axX = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[158])))
	kB = Fn11753(m, nj+892208, r7, axU, r7, axV, axW, axX)
	a = m.M
	if kB == r7 {
		aa = um
		ab = r7
		goto d
	}
	axY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kB
	Er = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Er
	axZ = m.G1
	ax0 = *(*int32)(unsafe.Add(a, uint32(axZ)+uint32(_consts[52])))
	hM = Fn11754(m, ax0, b+52, -2147483647)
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
	ax1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax2 = m.G9
	ax3 = m.G1
	Eu = *(*int32)(unsafe.Add(a, uint32(ax3)+uint32(_consts[159])))
	if ax1 != ax2 {
		goto n0
	}
	ax4 = m.Env.PyDict_SetItem(m, c, Eu, hM)
	a = m.M
	Ev = ax4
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
	ax5 = m.Env.PyObject_SetItem(m, c, Eu, hM)
	a = m.M
	Ev = ax5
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
	ax6 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[160])))
	ax7 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[18])))
	ax8 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[1])))
	ax9 = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[161])))
	kC = Fn11753(m, nk+892224, r8, ax6, r8, ax7, ax8, ax9)
	a = m.M
	if kC == r8 {
		aa = un
		ab = r8
		goto d
	}
	aya = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kC
	Ez = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ez
	ayb = m.G1
	ayc = *(*int32)(unsafe.Add(a, uint32(ayb)+uint32(_consts[52])))
	hN = Fn11754(m, ayc, b+52, -2147483647)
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
	ayd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aye = m.G9
	ayf = m.G1
	EC = *(*int32)(unsafe.Add(a, uint32(ayf)+uint32(_consts[162])))
	if ayd != aye {
		goto n3
	}
	ayg = m.Env.PyDict_SetItem(m, c, EC, hN)
	a = m.M
	ED = ayg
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
	ayh = m.Env.PyObject_SetItem(m, c, EC, hN)
	a = m.M
	ED = ayh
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
	ayi = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[163])))
	ayj = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[18])))
	ayk = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[1])))
	ayl = *(*int32)(unsafe.Add(a, uint32(nl)+uint32(_consts[164])))
	kD = Fn11753(m, nl+892240, r9, ayi, r9, ayj, ayk, ayl)
	a = m.M
	if kD == r9 {
		aa = uo
		ab = r9
		goto d
	}
	aym = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kD
	EH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EH
	ayn = m.G1
	ayo = *(*int32)(unsafe.Add(a, uint32(ayn)+uint32(_consts[52])))
	hO = Fn11754(m, ayo, b+52, -2147483647)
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
	ayp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ayq = m.G9
	ayr = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(ayr)+uint32(_consts[165])))
	if ayp != ayq {
		goto n6
	}
	ays = m.Env.PyDict_SetItem(m, c, EK, hO)
	a = m.M
	EL = ays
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
	ayt = m.Env.PyObject_SetItem(m, c, EK, hO)
	a = m.M
	EL = ayt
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
	ayu = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[166])))
	ayv = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[18])))
	ayw = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[1])))
	ayx = *(*int32)(unsafe.Add(a, uint32(nm)+uint32(_consts[167])))
	kE = Fn11753(m, nm+892256, sa, ayu, sa, ayv, ayw, ayx)
	a = m.M
	if kE == sa {
		aa = up
		ab = sa
		goto d
	}
	ayy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kE
	EP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EP
	ayz = m.G1
	ayA = *(*int32)(unsafe.Add(a, uint32(ayz)+uint32(_consts[52])))
	hP = Fn11754(m, ayA, b+52, -2147483647)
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
	ayB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ayC = m.G9
	ayD = m.G1
	ES = *(*int32)(unsafe.Add(a, uint32(ayD)+uint32(_consts[168])))
	if ayB != ayC {
		goto n9
	}
	ayE = m.Env.PyDict_SetItem(m, c, ES, hP)
	a = m.M
	ET = ayE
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
	ayF = m.Env.PyObject_SetItem(m, c, ES, hP)
	a = m.M
	ET = ayF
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
	ayG = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[169])))
	ayH = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[18])))
	ayI = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[1])))
	ayJ = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[170])))
	kF = Fn11753(m, nn+892272, sb, ayG, sb, ayH, ayI, ayJ)
	a = m.M
	if kF == sb {
		aa = uq
		ab = sb
		goto d
	}
	ayK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kF
	EX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = EX
	ayL = m.G1
	ayM = *(*int32)(unsafe.Add(a, uint32(ayL)+uint32(_consts[52])))
	hQ = Fn11754(m, ayM, b+52, -2147483647)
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
	ayN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ayO = m.G9
	ayP = m.G1
	E0 = *(*int32)(unsafe.Add(a, uint32(ayP)+uint32(_consts[171])))
	if ayN != ayO {
		goto oc
	}
	ayQ = m.Env.PyDict_SetItem(m, c, E0, hQ)
	a = m.M
	E1 = ayQ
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
	ayR = m.Env.PyObject_SetItem(m, c, E0, hQ)
	a = m.M
	E1 = ayR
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
	ayS = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[172])))
	ayT = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[18])))
	ayU = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[1])))
	ayV = *(*int32)(unsafe.Add(a, uint32(no)+uint32(_consts[173])))
	kG = Fn11753(m, no+892288, sc, ayS, sc, ayT, ayU, ayV)
	a = m.M
	if kG == sc {
		aa = ur
		ab = sc
		goto d
	}
	ayW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kG
	E4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E4
	ayX = m.G1
	ayY = *(*int32)(unsafe.Add(a, uint32(ayX)+uint32(_consts[52])))
	hR = Fn11754(m, ayY, b+52, -2147483647)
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
	ayZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay0 = m.G9
	ay1 = m.G1
	E7 = *(*int32)(unsafe.Add(a, uint32(ay1)+uint32(_consts[174])))
	if ayZ != ay0 {
		goto of
	}
	ay2 = m.Env.PyDict_SetItem(m, c, E7, hR)
	a = m.M
	E8 = ay2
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
	ay3 = m.Env.PyObject_SetItem(m, c, E7, hR)
	a = m.M
	E8 = ay3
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
	ay4 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[175])))
	ay5 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[18])))
	ay6 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[1])))
	ay7 = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[176])))
	fK = Fn11753(m, np+892304, sd, ay4, sd, ay5, ay6, ay7)
	a = m.M
	if fK == sd {
		aa = Fb
		ab = sd
		goto d
	}
	ay8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fK)
	a = m.M
	ay9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aza = m.G9
	azb = m.G1
	Fc = *(*int32)(unsafe.Add(a, uint32(azb)+uint32(_consts[177])))
	if ay9 != aza {
		goto oi
	}
	azc = m.Env.PyDict_SetItem(m, c, Fc, fK)
	a = m.M
	Fd = azc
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
	azd = m.Env.PyObject_SetItem(m, c, Fc, fK)
	a = m.M
	Fd = azd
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
	aze = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[178])))
	azf = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[18])))
	azg = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[1])))
	azh = *(*int32)(unsafe.Add(a, uint32(nq)+uint32(_consts[179])))
	fL = Fn11753(m, nq+892320, se, aze, se, azf, azg, azh)
	a = m.M
	if fL == se {
		aa = Fg
		ab = se
		goto d
	}
	azi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fL)
	a = m.M
	azj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	azk = m.G9
	azl = m.G1
	Fh = *(*int32)(unsafe.Add(a, uint32(azl)+uint32(_consts[180])))
	if azj != azk {
		goto ol
	}
	azm = m.Env.PyDict_SetItem(m, c, Fh, fL)
	a = m.M
	Fi = azm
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
	azn = m.Env.PyObject_SetItem(m, c, Fh, fL)
	a = m.M
	Fi = azn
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
	azo = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[181])))
	azp = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[18])))
	azq = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[1])))
	azr = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[182])))
	fM = Fn11753(m, nr+892336, sf, azo, sf, azp, azq, azr)
	a = m.M
	if fM == sf {
		aa = Fl
		ab = sf
		goto d
	}
	azs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fM)
	a = m.M
	azt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	azu = m.G9
	azv = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(azv)+uint32(_consts[183])))
	if azt != azu {
		goto oo
	}
	azw = m.Env.PyDict_SetItem(m, c, Fm, fM)
	a = m.M
	Fn = azw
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
	azx = m.Env.PyObject_SetItem(m, c, Fm, fM)
	a = m.M
	Fn = azx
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
	azy = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[184])))
	azz = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[18])))
	azA = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[1])))
	azB = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[185])))
	dY = Fn11753(m, ns+892352, sg, azy, sg, azz, azA, azB)
	a = m.M
	if dY == sg {
		aa = Fq
		ab = sg
		goto d
	}
	azC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dY)
	a = m.M
	azD = m.G1
	us = *(*int32)(unsafe.Add(a, uint32(azD)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(dY)+64)) = us
	Fr = *(*int32)(unsafe.Add(a, uint32(us)))
	if 1073741823 < Fr {
		goto or
	}
	*(*int32)(unsafe.Add(a, uint32(us))) = Fr + 1
or:
	azE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	azF = m.G9
	azG = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(azG)+uint32(_consts[187])))
	if azE != azF {
		goto os
	}
	azH = m.Env.PyDict_SetItem(m, c, Fs, dY)
	a = m.M
	Ft = azH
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
	azI = m.Env.PyObject_SetItem(m, c, Fs, dY)
	a = m.M
	Ft = azI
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
	azJ = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[188])))
	azK = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[18])))
	azL = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[1])))
	azM = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[189])))
	dZ = Fn11753(m, nt+892368, sh, azJ, sh, azK, azL, azM)
	a = m.M
	if dZ == sh {
		aa = Fw
		ab = sh
		goto d
	}
	azN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dZ)
	a = m.M
	azO = m.G1
	ut = *(*int32)(unsafe.Add(a, uint32(azO)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(dZ)+64)) = ut
	Fx = *(*int32)(unsafe.Add(a, uint32(ut)))
	if 1073741823 < Fx {
		goto ov
	}
	*(*int32)(unsafe.Add(a, uint32(ut))) = Fx + 1
ov:
	azP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	azQ = m.G9
	azR = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(azR)+uint32(_consts[190])))
	if azP != azQ {
		goto ow
	}
	azS = m.Env.PyDict_SetItem(m, c, Fy, dZ)
	a = m.M
	Fz = azS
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
	azT = m.Env.PyObject_SetItem(m, c, Fy, dZ)
	a = m.M
	Fz = azT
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
	azU = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[191])))
	azV = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[18])))
	azW = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[1])))
	azX = *(*int32)(unsafe.Add(a, uint32(nu)+uint32(_consts[192])))
	kH = Fn11753(m, nu+892384, si, azU, si, azV, azW, azX)
	a = m.M
	if kH == si {
		aa = uu
		ab = si
		goto d
	}
	azY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kH
	FC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FC
	azZ = m.G1
	az0 = *(*int32)(unsafe.Add(a, uint32(azZ)+uint32(_consts[52])))
	hS = Fn11754(m, az0, b+52, -2147483647)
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
	az1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az2 = m.G9
	az3 = m.G1
	FF = *(*int32)(unsafe.Add(a, uint32(az3)+uint32(_consts[193])))
	if az1 != az2 {
		goto oz
	}
	az4 = m.Env.PyDict_SetItem(m, c, FF, hS)
	a = m.M
	FG = az4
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
	az5 = m.Env.PyObject_SetItem(m, c, FF, hS)
	a = m.M
	FG = az5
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
	az6 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[194])))
	az7 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[18])))
	az8 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[1])))
	az9 = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[195])))
	kI = Fn11753(m, nv+892400, 1, az6, uw, az7, az8, az9)
	a = m.M
	if kI == uw {
		aa = uv
		ab = uw
		goto d
	}
	aAa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kI
	FJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = FJ
	aAb = m.G1
	aAc = *(*int32)(unsafe.Add(a, uint32(aAb)+uint32(_consts[196])))
	hT = Fn11754(m, aAc, b+52, -2147483647)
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
	aAd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aAe = m.G9
	aAf = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(aAf)+uint32(_consts[197])))
	if aAd != aAe {
		goto oC
	}
	aAg = m.Env.PyDict_SetItem(m, c, FM, hT)
	a = m.M
	FN = aAg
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
	aAh = m.Env.PyObject_SetItem(m, c, FM, hT)
	a = m.M
	FN = aAh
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
	aAi = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[198])))
	aAj = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[18])))
	aAk = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[1])))
	aAl = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[199])))
	fN = Fn11753(m, nw+892416, sj, aAi, sj, aAj, aAk, aAl)
	a = m.M
	if fN == sj {
		aa = FQ
		ab = sj
		goto d
	}
	aAm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fN)
	a = m.M
	aAn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aAo = m.G9
	aAp = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(aAp)+uint32(_consts[200])))
	if aAn != aAo {
		goto oF
	}
	aAq = m.Env.PyDict_SetItem(m, c, FR, fN)
	a = m.M
	FS = aAq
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
	aAr = m.Env.PyObject_SetItem(m, c, FR, fN)
	a = m.M
	FS = aAr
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
	aAs = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[201])))
	aAt = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[18])))
	aAu = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[1])))
	aAv = *(*int32)(unsafe.Add(a, uint32(nx)+uint32(_consts[202])))
	fO = Fn11753(m, nx+892432, sk, aAs, sk, aAt, aAu, aAv)
	a = m.M
	if fO == sk {
		aa = FV
		ab = sk
		goto d
	}
	aAw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fO)
	a = m.M
	aAx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aAy = m.G9
	aAz = m.G1
	FW = *(*int32)(unsafe.Add(a, uint32(aAz)+uint32(_consts[203])))
	if aAx != aAy {
		goto oI
	}
	aAA = m.Env.PyDict_SetItem(m, c, FW, fO)
	a = m.M
	FX = aAA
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
	aAB = m.Env.PyObject_SetItem(m, c, FW, fO)
	a = m.M
	FX = aAB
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
	aAC = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[204])))
	aAD = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[18])))
	aAE = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[1])))
	aAF = *(*int32)(unsafe.Add(a, uint32(ny)+uint32(_consts[205])))
	kJ = Fn11753(m, ny+892448, sl, aAC, sl, aAD, aAE, aAF)
	a = m.M
	if kJ == sl {
		akK = sl
		goto cs
	}
	aAG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kJ
	F0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F0
	aAH = m.G1
	aAI = *(*int32)(unsafe.Add(a, uint32(aAH)+uint32(_consts[52])))
	hU = Fn11754(m, aAI, b+52, -2147483647)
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
		akK = F0
		goto cs
	}
	aAJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aAK = m.G9
	aAL = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(aAL)+uint32(_consts[206])))
	if aAJ != aAK {
		goto oL
	}
	aAM = m.Env.PyDict_SetItem(m, c, F3, hU)
	a = m.M
	F4 = aAM
oM:
	if 0 <= F4 {
		goto oN
	}
	akL = 0
	akM = hU
oO:
	cj = 0
	E = 1047
	z = Y
	F = cj
	G = Z
	H = c
	I = akL
	J = akM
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
	akL = 0
	akM = akK
	goto oO
oL:
	aAN = m.Env.PyObject_SetItem(m, c, F3, hU)
	a = m.M
	F4 = aAN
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
	aAO = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[207])))
	aAP = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[18])))
	aAQ = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[1])))
	aAR = *(*int32)(unsafe.Add(a, uint32(nz)+uint32(_consts[208])))
	kK = Fn11753(m, nz+892464, ux, aAO, ux, aAP, aAQ, aAR)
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
	aAS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kK
	F7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F7
	aAT = m.G1
	aAU = *(*int32)(unsafe.Add(a, uint32(aAT)+uint32(_consts[52])))
	hV = Fn11754(m, aAU, b+52, -2147483647)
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
	akI = 0
	akJ = F7
oQ:
	ci = 0
	E = 1059
	z = Y
	F = ci
	G = Z
	H = c
	I = akI
	J = akJ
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
	aAV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aAW = m.G9
	aAX = m.G1
	Ga = *(*int32)(unsafe.Add(a, uint32(aAX)+uint32(_consts[209])))
	if aAV != aAW {
		goto oR
	}
	aAY = m.Env.PyDict_SetItem(m, c, Ga, hV)
	a = m.M
	Gb = aAY
oS:
	if 0 <= Gb {
		goto oT
	}
	akI = 0
	akJ = hV
	goto oQ
oR:
	aAZ = m.Env.PyObject_SetItem(m, c, Ga, hV)
	a = m.M
	Gb = aAZ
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
	aA0 = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[210])))
	aA1 = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[18])))
	aA2 = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[1])))
	aA3 = *(*int32)(unsafe.Add(a, uint32(nA)+uint32(_consts[211])))
	kL = Fn11753(m, nA+892480, sm, aA0, sm, aA1, aA2, aA3)
	a = m.M
	if kL == sm {
		akF = sm
		goto cx
	}
	aA4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kL
	Ge = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ge
	aA5 = m.G1
	aA6 = *(*int32)(unsafe.Add(a, uint32(aA5)+uint32(_consts[52])))
	hW = Fn11754(m, aA6, b+52, -2147483647)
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
		akF = Ge
		goto cx
	}
	aA7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA8 = m.G9
	aA9 = m.G1
	Gh = *(*int32)(unsafe.Add(a, uint32(aA9)+uint32(_consts[212])))
	if aA7 != aA8 {
		goto oU
	}
	aBa = m.Env.PyDict_SetItem(m, c, Gh, hW)
	a = m.M
	Gi = aBa
oV:
	if 0 <= Gi {
		goto oW
	}
	akG = 0
	akH = hW
oX:
	ch = 0
	E = 1070
	z = Y
	F = ch
	G = Z
	H = c
	I = akG
	J = akH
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
	akG = 0
	akH = akF
	goto oX
oU:
	aBb = m.Env.PyObject_SetItem(m, c, Gh, hW)
	a = m.M
	Gi = aBb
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
	aBc = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[213])))
	aBd = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[18])))
	aBe = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[1])))
	aBf = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[214])))
	kM = Fn11753(m, nB+892496, uy, aBc, uy, aBd, aBe, aBf)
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
	aBg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aBh = m.G1
	aBi = *(*int32)(unsafe.Add(a, uint32(aBh)+uint32(_consts[52])))
	hX = Fn11754(m, aBi, b+52, -2147483647)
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
	aBj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aBk = m.G9
	aBl = m.G1
	Go = *(*int32)(unsafe.Add(a, uint32(aBl)+uint32(_consts[215])))
	if aBj != aBk {
		goto oZ
	}
	aBm = m.Env.PyDict_SetItem(m, c, Go, hX)
	a = m.M
	Gp = aBm
o0:
	if 0 <= Gp {
		goto o1
	}
	w0 = 0
	w1 = hX
	goto cA
oZ:
	aBn = m.Env.PyObject_SetItem(m, c, Go, hX)
	a = m.M
	Gp = aBn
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
	aBo = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[216])))
	aBp = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[18])))
	aBq = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[1])))
	aBr = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[217])))
	kN = Fn11753(m, nC+892512, uz, aBo, uz, aBp, aBq, aBr)
	a = m.M
	if kN == uz {
		goto cD
	}
	aBs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aBt = m.G1
	aBu = *(*int32)(unsafe.Add(a, uint32(aBt)+uint32(_consts[52])))
	hY = Fn11754(m, aBu, b+52, -2147483647)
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
	aBv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aBw = m.G9
	aBx = m.G1
	Gu = *(*int32)(unsafe.Add(a, uint32(aBx)+uint32(_consts[218])))
	if aBv != aBw {
		goto o2
	}
	aBy = m.Env.PyDict_SetItem(m, c, Gu, hY)
	a = m.M
	Gv = aBy
o3:
	if 0 <= Gv {
		goto o4
	}
	akD = 0
	akE = hY
o5:
	cf = 0
	E = 1098
	z = Y
	F = cf
	G = Z
	H = c
	I = akD
	J = akE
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
	akC = 0
	akD = akC
	akE = akC
	goto o5
o2:
	aBz = m.Env.PyObject_SetItem(m, c, Gu, hY)
	a = m.M
	Gv = aBz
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
	aBA = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[219])))
	aBB = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[18])))
	aBC = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[1])))
	aBD = *(*int32)(unsafe.Add(a, uint32(nD)+uint32(_consts[220])))
	kO = Fn11753(m, nD+892528, uA, aBA, uA, aBB, aBC, aBD)
	a = m.M
	if kO == uA {
		goto cG
	}
	aBE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kO
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aBF = m.G1
	aBG = *(*int32)(unsafe.Add(a, uint32(aBF)+uint32(_consts[52])))
	hZ = Fn11754(m, aBG, b+52, -2147483647)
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
	aBH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aBI = m.G9
	aBJ = m.G1
	GA = *(*int32)(unsafe.Add(a, uint32(aBJ)+uint32(_consts[221])))
	if aBH != aBI {
		goto o6
	}
	aBK = m.Env.PyDict_SetItem(m, c, GA, hZ)
	a = m.M
	GB = aBK
o7:
	if 0 <= GB {
		goto o8
	}
	akA = 0
	akB = hZ
o9:
	ce = 0
	E = 1110
	z = Y
	F = ce
	G = Z
	H = c
	I = akA
	J = akB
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
	akz = 0
	akA = akz
	akB = akz
	goto o9
o6:
	aBL = m.Env.PyObject_SetItem(m, c, GA, hZ)
	a = m.M
	GB = aBL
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
	aBM = m.G1
	aBN = *(*int32)(unsafe.Add(a, uint32(aBM)+uint32(_consts[123])))
	fP = Fn11752(m, Z, aBN, Y, c)
	a = m.M
	if fP != 0 {
		goto pa
	}
	uB = 0
	akw = uB
	akx = uB
	aky = uB
pb:
	qq = 0
	akT = akw
	akU = Z
	akV = c
	akW = akx
	akX = aky
	akY = qq
	akZ = qq
	ak0 = qq
	ak1 = qq
	ak2 = qq
	goto ni
pa:
	aBO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fP)
	a = m.M
	aBP = m.G1
	aBQ = *(*int32)(unsafe.Add(a, uint32(aBP)+uint32(_consts[12])))
	fQ = Fn11756(m, aBQ)
	a = m.M
	if fQ == 0 {
		goto cJ
	}
	aBR = m.G1
	GE = *(*int32)(unsafe.Add(a, uint32(aBR)+uint32(_consts[122])))
	aBS = *(*int32)(unsafe.Add(a, uint32(fQ)+4))
	GF = *(*int32)(unsafe.Add(a, uint32(aBS)+72))
	if GF == 0 {
		goto pc
	}
	aBT = m.T0[GF].(func(*base.Module, int32, int32) int32)(m, fQ, GE)
	a = m.M
	kP = aBT
pd:
	if kP != 0 {
		goto pe
	}
	sn = 0
	akr = sn
	aks = sn
	akt = fQ
	aku = sn
	akv = sn
pf:
	gO = 0
	E = 663
	z = Y
	F = akr
	G = Z
	H = c
	I = aks
	J = fP
	K = akt
	L = gO
	N = aku
	O = akv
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
	akr = qp
	aks = qp
	akt = qp
	aku = qp
	akv = qp
	goto pf
pc:
	aBU = m.Env.PyObject_GetAttr(m, fQ, GE)
	a = m.M
	kP = aBU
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
	kQ = Fn11754(m, kP, b+52, -2147483647)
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
	aBV = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[1])))
	aBW = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[123])))
	aBX = m.Env.PyDict_SetItem(m, aBV, aBW, kQ)
	a = m.M
	if !(0 <= aBX) {
		akw = kQ
		akx = 0
		aky = fP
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
	aBY = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[4])))
	GW = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[222])))
	aBZ = *(*int32)(unsafe.Add(a, uint32(uC)+uint32(_consts[18])))
	cl = Fn11751(m, GV, aBY, GW, GW, aBZ, GV)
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
	akp = GX
	akq = GX
ph:
	bq = 0
	E = 1125
	z = cl
	F = bq
	G = akp
	H = bq
	I = akq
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
	aB0 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	aB1 = m.G9
	aB2 = m.G1
	GY = *(*int32)(unsafe.Add(a, uint32(aB2)+uint32(_consts[223])))
	if aB0 != aB1 {
		goto pi
	}
	aB3 = m.Env.PyDict_SetItem(m, cl, GY, h0)
	a = m.M
	GZ = aB3
pj:
	if 0 <= GZ {
		goto pk
	}
	akp = h0
	akq = 0
	goto ph
pi:
	aB4 = m.Env.PyObject_SetItem(m, cl, GY, h0)
	a = m.M
	GZ = aB4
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
	Ha = m.G1
	aB5 = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[4])))
	aB6 = *(*int32)(unsafe.Add(a, uint32(Ha)+uint32(_consts[222])))
	Hb = 1123
	aB7 = m.G8
	h1 = Fn11752(m, aB7, aB6, aB5, cl)
	a = m.M
	if h1 == 0 {
		akn = Hb
		ako = cl
		goto cS
	}
	aB8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h1)
	a = m.M
	Hc = m.G1
	aB9 = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[1])))
	aCa = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[222])))
	aCb = m.Env.PyDict_SetItem(m, aB9, aCa, h1)
	a = m.M
	if 0 <= aCb {
		goto pl
	}
	a8 = Hb
	a9 = cl
	ba = h1
	bb = 0
	goto j
cS:
	amo = akn
	amp = ako
	amq = 0
	goto lg
pl:
	Hd = *(*int32)(unsafe.Add(a, uint32(h1)))
	if 1073741823 < Hd {
		goto cT
	}
	He = Hd + -1
	*(*int32)(unsafe.Add(a, uint32(h1))) = He
	if He != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, h1)
	a = m.M
cT:
	Hf = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < Hf {
		goto cU
	}
	Hg = Hf + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = Hg
	if Hg != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
cU:
	aCc = m.G1
	aCd = *(*int32)(unsafe.Add(a, uint32(aCc)+uint32(_consts[222])))
	fR = Fn11756(m, aCd)
	a = m.M
	if fR == 0 {
		A = 1
		B = 1128
		goto b
	}
	Hh = 1128
	aCe = m.G1
	aCf = *(*int32)(unsafe.Add(a, uint32(aCe)+uint32(_consts[123])))
	fS = Fn11756(m, aCf)
	a = m.M
	if fS == 0 {
		akn = Hh
		ako = fR
		goto cS
	}
	aCg = m.G1
	Hi = *(*int32)(unsafe.Add(a, uint32(aCg)+uint32(_consts[224])))
	aCh = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	Hj = *(*int32)(unsafe.Add(a, uint32(aCh)+76))
	if Hj == 0 {
		goto pm
	}
	aCi = m.T0[Hj].(func(*base.Module, int32, int32, int32) int32)(m, fS, Hi, fR)
	a = m.M
	Hk = aCi
pn:
	if 0 <= Hk {
		goto po
	}
	a8 = Hh
	a9 = fR
	ba = fS
	bb = 0
	goto j
pm:
	aCj = m.Env.PyObject_SetAttr(m, fS, Hi, fR)
	a = m.M
	Hk = aCj
	goto pn
po:
	Hl = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < Hl {
		goto cV
	}
	Hm = Hl + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = Hm
	if Hm != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
cV:
	Hn = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < Hn {
		goto cW
	}
	Ho = Hn + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = Ho
	if Ho != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
cW:
	so = m.G1
	aCk = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[4])))
	Hp = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[225])))
	aCl = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[18])))
	aCm = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[226])))
	D = Fn11751(m, 0, aCk, Hp, Hp, aCl, aCm)
	a = m.M
	if D == 0 {
		A = 1
		B = 1131
		goto b
	}
	aCn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aCo = m.G9
	Hq = m.G1
	Hr = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[4])))
	Hs = *(*int32)(unsafe.Add(a, uint32(Hq)+uint32(_consts[49])))
	if aCn != aCo {
		goto pp
	}
	aCp = m.Env.PyDict_SetItem(m, D, Hs, Hr)
	a = m.M
	Ht = aCp
pq:
	Hu = 0
	if Hu <= Ht {
		goto pr
	}
	gM = 1140
	gN = Hu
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
	aCq = m.Env.PyObject_SetItem(m, D, Hs, Hr)
	a = m.M
	Ht = aCq
	goto pq
pr:
	aCr = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aCs = m.G9
	Hv = m.G1
	Hw = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[227])))
	Hx = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[228])))
	if aCr != aCs {
		goto ps
	}
	aCt = m.Env.PyDict_SetItem(m, D, Hx, Hw)
	a = m.M
	Hy = aCt
pt:
	uD = 0
	if uD <= Hy {
		goto pu
	}
	gM = 1141
	gN = uD
	goto r
ps:
	aCu = m.Env.PyObject_SetItem(m, D, Hx, Hw)
	a = m.M
	Hy = aCu
	goto pt
pu:
	aCv = m.G1
	aCw = *(*int32)(unsafe.Add(a, uint32(aCv)+uint32(_consts[13])))
	kR = Fn11756(m, aCw)
	a = m.M
	if kR == 0 {
		gM = 1143
		gN = uD
		goto r
	}
	aCx = m.G1
	aCy = *(*int32)(unsafe.Add(a, uint32(aCx)+uint32(_consts[229])))
	kS = Fn11758(m, aCy, kR)
	a = m.M
	if kS == 0 {
		a8 = 1143
		a9 = kR
		ba = D
		bb = 0
		goto j
	}
	Hz = *(*int32)(unsafe.Add(a, uint32(kR)))
	if 1073741823 < Hz {
		goto cX
	}
	HA = Hz + -1
	*(*int32)(unsafe.Add(a, uint32(kR))) = HA
	if HA != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, kR)
	a = m.M
cX:
	HB = 0
	aCz = m.G1
	aCA = *(*int32)(unsafe.Add(a, uint32(aCz)+uint32(_consts[230])))
	h2 = Fn11759(m, kS, aCA, HB)
	a = m.M
	if h2 == 0 {
		bO = 0
		ai = 1143
		aj = bO
		ak = D
		al = kS
		am = bO
		an = bO
		ao = HB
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
	HC = *(*int32)(unsafe.Add(a, uint32(kS)))
	if 1073741823 < HC {
		goto cY
	}
	HD = HC + -1
	*(*int32)(unsafe.Add(a, uint32(kS))) = HD
	if HD != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, kS)
	a = m.M
cY:
	aCB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aCC = m.G9
	aCD = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(aCD)+uint32(_consts[231])))
	if aCB != aCC {
		goto pv
	}
	aCE = m.Env.PyDict_SetItem(m, D, HE, h2)
	a = m.M
	HF = aCE
pw:
	HG = 0
	if HG <= HF {
		goto px
	}
	a8 = 1143
	a9 = h2
	ba = D
	bb = HG
	goto j
pv:
	aCF = m.Env.PyObject_SetItem(m, D, HE, h2)
	a = m.M
	HF = aCF
	goto pw
px:
	HH = *(*int32)(unsafe.Add(a, uint32(h2)))
	if 1073741823 < HH {
		goto cZ
	}
	HI = HH + -1
	*(*int32)(unsafe.Add(a, uint32(h2))) = HI
	if HI != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, h2)
	a = m.M
cZ:
	aCG = m.G1
	aCH = *(*int32)(unsafe.Add(a, uint32(aCG)+uint32(_consts[13])))
	h3 = Fn11756(m, aCH)
	a = m.M
	if h3 == 0 {
		gM = 1145
		gN = 0
		goto r
	}
	aCI = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aCJ = m.G9
	aCK = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(aCK)+uint32(_consts[232])))
	if aCI != aCJ {
		goto py
	}
	aCL = m.Env.PyDict_SetItem(m, D, HJ, h3)
	a = m.M
	HK = aCL
pz:
	HL = 0
	if HL <= HK {
		goto pA
	}
	a8 = 1145
	a9 = h3
	ba = D
	bb = HL
	goto j
py:
	aCM = m.Env.PyObject_SetItem(m, D, HJ, h3)
	a = m.M
	HK = aCM
	goto pz
pA:
	HM = *(*int32)(unsafe.Add(a, uint32(h3)))
	if 1073741823 < HM {
		goto c0
	}
	HN = HM + -1
	*(*int32)(unsafe.Add(a, uint32(h3))) = HN
	if HN != 0 {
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
	aCN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aCO = m.G9
	aCP = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(aCP)+uint32(_consts[233])))
	if aCN != aCO {
		goto pB
	}
	aCQ = m.Env.PyDict_SetItem(m, D, HO, h4)
	a = m.M
	HP = aCQ
pC:
	HQ = 0
	if HQ <= HP {
		goto pD
	}
	a8 = 1148
	a9 = h4
	ba = D
	bb = HQ
	goto j
pB:
	aCR = m.Env.PyObject_SetItem(m, D, HO, h4)
	a = m.M
	HP = aCR
	goto pC
pD:
	HR = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < HR {
		goto c1
	}
	HS = HR + -1
	*(*int32)(unsafe.Add(a, uint32(h4))) = HS
	if HS != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, h4)
	a = m.M
c1:
	uE = 0
	nE = m.G1
	aCS = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[234])))
	aCT = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[18])))
	aCU = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[1])))
	aCV = *(*int32)(unsafe.Add(a, uint32(nE)+uint32(_consts[235])))
	fT = Fn11753(m, nE+892544, uE, aCS, uE, aCT, aCU, aCV)
	a = m.M
	if fT == 0 {
		gM = 1150
		gN = uE
		goto r
	}
	aCW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fT)
	a = m.M
	aCX = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aCY = m.G9
	aCZ = m.G1
	HT = *(*int32)(unsafe.Add(a, uint32(aCZ)+uint32(_consts[236])))
	if aCX != aCY {
		goto pE
	}
	aC0 = m.Env.PyDict_SetItem(m, D, HT, fT)
	a = m.M
	HU = aC0
pF:
	HV = 0
	if HV <= HU {
		goto pG
	}
	a8 = 1150
	a9 = fT
	ba = D
	bb = HV
	goto j
pE:
	aC1 = m.Env.PyObject_SetItem(m, D, HT, fT)
	a = m.M
	HU = aC1
	goto pF
pG:
	HW = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < HW {
		goto c2
	}
	HX = HW + -1
	*(*int32)(unsafe.Add(a, uint32(fT))) = HX
	if HX != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
c2:
	HY = 0
	nF = m.G1
	aC2 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[237])))
	aC3 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[18])))
	aC4 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[1])))
	aC5 = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[238])))
	h5 = Fn11753(m, nF+892560, 2, aC2, HY, aC3, aC4, aC5)
	a = m.M
	if h5 == 0 {
		jU = 1153
		jV = D
		jW = 0
		jX = HY
		goto v
	}
	aC6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h5)
	a = m.M
	h6 = Fn11755(m, h5)
	a = m.M
	if h6 == 0 {
		a8 = 1153
		a9 = h5
		ba = D
		bb = 0
		goto j
	}
	HZ = *(*int32)(unsafe.Add(a, uint32(h5)))
	if 1073741823 < HZ {
		goto c3
	}
	H0 = HZ + -1
	*(*int32)(unsafe.Add(a, uint32(h5))) = H0
	if H0 != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, h5)
	a = m.M
c3:
	aC7 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aC8 = m.G9
	aC9 = m.G1
	H1 = *(*int32)(unsafe.Add(a, uint32(aC9)+uint32(_consts[239])))
	if aC7 != aC8 {
		goto pH
	}
	aDa = m.Env.PyDict_SetItem(m, D, H1, h6)
	a = m.M
	H2 = aDa
pI:
	H3 = 0
	if H3 <= H2 {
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
	at = H3
	au = bP
	av = bP
	aw = bP
	ax = bP
	goto f
pH:
	aDb = m.Env.PyObject_SetItem(m, D, H1, h6)
	a = m.M
	H2 = aDb
	goto pI
pJ:
	H4 = *(*int32)(unsafe.Add(a, uint32(h6)))
	if 1073741823 < H4 {
		goto c4
	}
	H5 = H4 + -1
	*(*int32)(unsafe.Add(a, uint32(h6))) = H5
	if H5 != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, h6)
	a = m.M
c4:
	nG = m.G1
	aDc = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[240])))
	aDd = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[18])))
	aDe = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[1])))
	aDf = *(*int32)(unsafe.Add(a, uint32(nG)+uint32(_consts[241])))
	h7 = Fn11753(m, nG+892576, 2, aDc, 0, aDd, aDe, aDf)
	a = m.M
	if h7 == 0 {
		gM = 1179
		gN = 0
		goto r
	}
	aDg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h7)
	a = m.M
	h8 = Fn11755(m, h7)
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
	H6 = *(*int32)(unsafe.Add(a, uint32(h7)))
	if 1073741823 < H6 {
		goto c5
	}
	H7 = H6 + -1
	*(*int32)(unsafe.Add(a, uint32(h7))) = H7
	if H7 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, h7)
	a = m.M
c5:
	aDh = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aDi = m.G9
	aDj = m.G1
	H8 = *(*int32)(unsafe.Add(a, uint32(aDj)+uint32(_consts[242])))
	if aDh != aDi {
		goto pK
	}
	aDk = m.Env.PyDict_SetItem(m, D, H8, h8)
	a = m.M
	H9 = aDk
pL:
	Ia = 0
	if Ia <= H9 {
		goto pM
	}
	a8 = 1179
	a9 = h8
	ba = D
	bb = Ia
	goto j
pK:
	aDl = m.Env.PyObject_SetItem(m, D, H8, h8)
	a = m.M
	H9 = aDl
	goto pL
pM:
	Ib = *(*int32)(unsafe.Add(a, uint32(h8)))
	if 1073741823 < Ib {
		goto c6
	}
	Ic = Ib + -1
	*(*int32)(unsafe.Add(a, uint32(h8))) = Ic
	if Ic != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, h8)
	a = m.M
c6:
	Id = 0
	nH = m.G1
	aDm = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[243])))
	aDn = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[18])))
	aDo = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[1])))
	aDp = *(*int32)(unsafe.Add(a, uint32(nH)+uint32(_consts[244])))
	h9 = Fn11753(m, nH+892592, 2, aDm, Id, aDn, aDo, aDp)
	a = m.M
	if h9 == 0 {
		jU = 1205
		jV = D
		jW = 0
		jX = Id
		goto v
	}
	aDq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, h9)
	a = m.M
	ia = Fn11755(m, h9)
	a = m.M
	if ia == 0 {
		a8 = 1205
		a9 = h9
		ba = D
		bb = 0
		goto j
	}
	Ie = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < Ie {
		goto c7
	}
	If = Ie + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = If
	if If != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
c7:
	aDr = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aDs = m.G9
	aDt = m.G1
	Ig = *(*int32)(unsafe.Add(a, uint32(aDt)+uint32(_consts[245])))
	if aDr != aDs {
		goto pN
	}
	aDu = m.Env.PyDict_SetItem(m, D, Ig, ia)
	a = m.M
	Ih = aDu
pO:
	Ii = 0
	if Ii <= Ih {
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
	at = Ii
	au = bQ
	av = bQ
	aw = bQ
	ax = bQ
	goto f
pN:
	aDv = m.Env.PyObject_SetItem(m, D, Ig, ia)
	a = m.M
	Ih = aDv
	goto pO
pP:
	Ij = *(*int32)(unsafe.Add(a, uint32(ia)))
	if 1073741823 < Ij {
		goto c8
	}
	Ik = Ij + -1
	*(*int32)(unsafe.Add(a, uint32(ia))) = Ik
	if Ik != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, ia)
	a = m.M
c8:
	nI = m.G1
	aDw = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[246])))
	aDx = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[18])))
	aDy = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[1])))
	aDz = *(*int32)(unsafe.Add(a, uint32(nI)+uint32(_consts[247])))
	ib = Fn11753(m, nI+892608, 2, aDw, 0, aDx, aDy, aDz)
	a = m.M
	if ib == 0 {
		gM = 1241
		gN = 0
		goto r
	}
	aDA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ib)
	a = m.M
	ic = Fn11755(m, ib)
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
	Il = *(*int32)(unsafe.Add(a, uint32(ib)))
	if 1073741823 < Il {
		goto c9
	}
	Im = Il + -1
	*(*int32)(unsafe.Add(a, uint32(ib))) = Im
	if Im != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, ib)
	a = m.M
c9:
	aDB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aDC = m.G9
	aDD = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(aDD)+uint32(_consts[248])))
	if aDB != aDC {
		goto pQ
	}
	aDE = m.Env.PyDict_SetItem(m, D, In, ic)
	a = m.M
	Io = aDE
pR:
	Ip = 0
	if Ip <= Io {
		goto pS
	}
	a8 = 1241
	a9 = ic
	ba = D
	bb = Ip
	goto j
pQ:
	aDF = m.Env.PyObject_SetItem(m, D, In, ic)
	a = m.M
	Io = aDF
	goto pR
pS:
	Iq = *(*int32)(unsafe.Add(a, uint32(ic)))
	if 1073741823 < Iq {
		goto da
	}
	Ir = Iq + -1
	*(*int32)(unsafe.Add(a, uint32(ic))) = Ir
	if Ir != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, ic)
	a = m.M
da:
	uF = 0
	nJ = m.G1
	aDG = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[249])))
	aDH = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[18])))
	aDI = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[1])))
	aDJ = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[250])))
	fU = Fn11753(m, nJ+892624, uF, aDG, uF, aDH, aDI, aDJ)
	a = m.M
	if fU == 0 {
		jU = 1254
		jV = D
		jW = 0
		jX = uF
		goto v
	}
	aDK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fU)
	a = m.M
	aDL = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aDM = m.G9
	aDN = m.G1
	Is = *(*int32)(unsafe.Add(a, uint32(aDN)+uint32(_consts[251])))
	if aDL != aDM {
		goto pT
	}
	aDO = m.Env.PyDict_SetItem(m, D, Is, fU)
	a = m.M
	It = aDO
pU:
	Iu = 0
	if Iu <= It {
		goto pV
	}
	a8 = 1254
	a9 = fU
	ba = D
	bb = Iu
	goto j
pT:
	aDP = m.Env.PyObject_SetItem(m, D, Is, fU)
	a = m.M
	It = aDP
	goto pU
pV:
	Iv = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < Iv {
		goto db
	}
	Iw = Iv + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = Iw
	if Iw != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
db:
	Ix = m.G1
	aDQ = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[4])))
	aDR = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[225])))
	aDS = m.G8
	id = Fn11752(m, aDS, aDR, aDQ, D)
	a = m.M
	if id == 0 {
		Iy = 0
		jU = 1131
		jV = D
		jW = Iy
		jX = Iy
		goto v
	}
	aDT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, id)
	a = m.M
	Iz = 0
	IA = m.G1
	aDU = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[1])))
	aDV = *(*int32)(unsafe.Add(a, uint32(IA)+uint32(_consts[225])))
	aDW = m.Env.PyDict_SetItem(m, aDU, aDV, id)
	a = m.M
	if !(Iz <= aDW) {
		a8 = 1131
		a9 = id
		ba = D
		bb = Iz
		goto j
	}
	IB = *(*int32)(unsafe.Add(a, uint32(id)))
	if 1073741823 < IB {
		goto dc
	}
	IC = IB + -1
	*(*int32)(unsafe.Add(a, uint32(id))) = IC
	if IC != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, id)
	a = m.M
dc:
	ID = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ID {
		goto dd
	}
	IE = ID + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = IE
	if IE != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
dd:
	aDX = m.G1
	aDY = *(*int32)(unsafe.Add(a, uint32(aDX)+uint32(_consts[225])))
	ie = Fn11756(m, aDY)
	a = m.M
	if ie == 0 {
		A = 1
		B = 1263
		goto b
	}
	aDZ = m.G1
	aD0 = *(*int32)(unsafe.Add(a, uint32(aDZ)+uint32(_consts[88])))
	kT = Fn11756(m, aD0)
	a = m.M
	if kT == 0 {
		IF = 0
		jU = 1263
		jV = ie
		jW = IF
		jX = IF
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kT
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ie
	IG = 1263
	aX = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aX == 0 {
		a8 = IG
		a9 = kT
		ba = ie
		bb = 0
		goto j
	}
	IH = *(*int32)(unsafe.Add(a, uint32(ie)))
	if 1073741823 < IH {
		goto de
	}
	II = IH + -1
	*(*int32)(unsafe.Add(a, uint32(ie))) = II
	if II != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, ie)
	a = m.M
de:
	IJ = *(*int32)(unsafe.Add(a, uint32(kT)))
	if 1073741823 < IJ {
		goto df
	}
	IK = IJ + -1
	*(*int32)(unsafe.Add(a, uint32(kT))) = IK
	if IK != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, kT)
	a = m.M
df:
	IL = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < IL {
		goto pW
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = IL + 1
pW:
	az = Fn11749(m, aX)
	a = m.M
	if az == 0 {
		uG = 0
		aD = IG
		aE = aX
		aF = uG
		aG = aX
		aH = uG
		aI = uG
		goto g
	}
	IM = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < IM {
		goto dg
	}
	IN = IM + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = IN
	if IN != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
dg:
	aC = Fn11750(m, az)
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
	IO = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[252])))
	aD1 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[18])))
	aD2 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[253])))
	W = Fn11751(m, aC, az, IO, IO, aD1, aD2)
	a = m.M
	if W == 0 {
		IP = 0
		aD = sp
		aE = aC
		aF = az
		aG = aX
		aH = IP
		aI = IP
		goto g
	}
	if az == aX {
		goto pX
	}
	aD3 = m.G1
	aD4 = m.Env.PyDict_SetItemString(m, W, aD3+88144, aX)
	a = m.M
	if !(0 <= aD4) {
		aD = sp
		aE = aC
		aF = az
		aG = aX
		aH = 0
		aI = W
		goto g
	}
pX:
	IQ = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < IQ {
		goto dh
	}
	IR = IQ + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = IR
	if IR != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
dh:
	aD5 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aD6 = m.G9
	IS = m.G1
	IT = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[254])))
	IU = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[49])))
	if aD5 != aD6 {
		goto pY
	}
	aD7 = m.Env.PyDict_SetItem(m, W, IU, IT)
	a = m.M
	IV = aD7
pZ:
	IW = 0
	if IW <= IV {
		goto p0
	}
	akk = 1267
	akl = IW
p1:
	akm = 0
	qH = akk
	qI = aC
	qJ = akl
	qK = az
	qL = akm
	qM = akm
	qN = W
	goto E
pY:
	aD8 = m.Env.PyObject_SetItem(m, W, IU, IT)
	a = m.M
	IV = aD8
	goto pZ
p0:
	nK = m.G1
	IX = 0
	aD9 = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[255])))
	aEa = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[18])))
	aEb = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[1])))
	aEc = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[256])))
	fV = Fn11753(m, nK+892640, IX, aD9, IX, aEa, aEb, aEc)
	a = m.M
	if fV != 0 {
		goto p2
	}
	IY = 0
	aki = IY
	akj = IY
p3:
	cc = 0
	E = 1269
	z = aC
	F = cc
	G = az
	H = aki
	I = akj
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
	aEd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fV)
	a = m.M
	aEe = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aEf = m.G9
	aEg = m.G1
	IZ = *(*int32)(unsafe.Add(a, uint32(aEg)+uint32(_consts[257])))
	if aEe != aEf {
		goto p4
	}
	aEh = m.Env.PyDict_SetItem(m, W, IZ, fV)
	a = m.M
	I0 = aEh
p5:
	if 0 <= I0 {
		goto p6
	}
	aki = fV
	akj = 0
	goto p3
p4:
	aEi = m.Env.PyObject_SetItem(m, W, IZ, fV)
	a = m.M
	I0 = aEi
	goto p5
p6:
	I1 = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < I1 {
		goto di
	}
	I2 = I1 + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = I2
	if I2 != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
di:
	nL = m.G1
	uI = 0
	aEj = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[258])))
	aEk = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[18])))
	aEl = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[1])))
	aEm = *(*int32)(unsafe.Add(a, uint32(nL)+uint32(_consts[259])))
	kU = Fn11753(m, nL+892656, uI, aEj, uI, aEk, aEl, aEm)
	a = m.M
	if kU == uI {
		goto dj
	}
	aEn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aEo = m.G1
	aEp = *(*int32)(unsafe.Add(a, uint32(aEo)+uint32(_consts[52])))
	ig = Fn11754(m, aEp, b+52, -2147483647)
	a = m.M
	I3 = *(*int32)(unsafe.Add(a, uint32(kU)))
	if 1073741823 < I3 {
		goto dk
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(kU))) = I4
	if I4 != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, kU)
	a = m.M
dk:
	if ig == 0 {
		goto dj
	}
	aEq = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aEr = m.G9
	aEs = m.G1
	I5 = *(*int32)(unsafe.Add(a, uint32(aEs)+uint32(_consts[260])))
	if aEq != aEr {
		goto p7
	}
	aEt = m.Env.PyDict_SetItem(m, W, I5, ig)
	a = m.M
	I6 = aEt
p8:
	if 0 <= I6 {
		goto p9
	}
	akg = ig
	akh = 0
qa:
	cb = 0
	E = 1304
	z = aC
	F = cb
	G = az
	H = akg
	I = akh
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
	akf = 0
	akg = akf
	akh = akf
	goto qa
p7:
	aEu = m.Env.PyObject_SetItem(m, W, I5, ig)
	a = m.M
	I6 = aEu
	goto p8
p9:
	I7 = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < I7 {
		goto dl
	}
	I8 = I7 + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = I8
	if I8 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
dl:
	nM = m.G1
	uJ = 0
	aEv = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[261])))
	aEw = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[18])))
	aEx = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[1])))
	aEy = *(*int32)(unsafe.Add(a, uint32(nM)+uint32(_consts[262])))
	kV = Fn11753(m, nM+892672, uJ, aEv, uJ, aEw, aEx, aEy)
	a = m.M
	if kV == uJ {
		goto dm
	}
	aEz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aEA = m.G1
	aEB = *(*int32)(unsafe.Add(a, uint32(aEA)+uint32(_consts[52])))
	ih = Fn11754(m, aEB, b+52, -2147483647)
	a = m.M
	I9 = *(*int32)(unsafe.Add(a, uint32(kV)))
	if 1073741823 < I9 {
		goto dn
	}
	Ja = I9 + -1
	*(*int32)(unsafe.Add(a, uint32(kV))) = Ja
	if Ja != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, kV)
	a = m.M
dn:
	if ih == 0 {
		goto dm
	}
	aEC = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aED = m.G9
	aEE = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(aEE)+uint32(_consts[206])))
	if aEC != aED {
		goto qb
	}
	aEF = m.Env.PyDict_SetItem(m, W, Jb, ih)
	a = m.M
	Jc = aEF
qc:
	if 0 <= Jc {
		goto qd
	}
	akd = ih
	ake = 0
qe:
	ca = 0
	E = 1309
	z = aC
	F = ca
	G = az
	H = akd
	I = ake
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
	akc = 0
	akd = akc
	ake = akc
	goto qe
qb:
	aEG = m.Env.PyObject_SetItem(m, W, Jb, ih)
	a = m.M
	Jc = aEG
	goto qc
qd:
	Jd = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < Jd {
		goto do
	}
	Je = Jd + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = Je
	if Je != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
do:
	aEH = m.G1
	aEI = *(*int32)(unsafe.Add(a, uint32(aEH)+uint32(_consts[12])))
	fW = Fn11756(m, aEI)
	a = m.M
	if fW == 0 {
		goto dp
	}
	aEJ = m.G1
	Jf = *(*int32)(unsafe.Add(a, uint32(aEJ)+uint32(_consts[263])))
	aEK = *(*int32)(unsafe.Add(a, uint32(fW)+4))
	Jg = *(*int32)(unsafe.Add(a, uint32(aEK)+72))
	if Jg == 0 {
		goto qf
	}
	aEL = m.T0[Jg].(func(*base.Module, int32, int32) int32)(m, fW, Jf)
	a = m.M
	kW = aEL
qg:
	if kW != 0 {
		goto qh
	}
	kX = 0
	aj5 = kX
	aj6 = kX
	aj7 = kX
	aj8 = kX
	aj9 = kX
	aka = kX
	akb = fW
qi:
	jT = 0
	E = 1321
	z = aC
	F = aj5
	G = az
	H = aj6
	I = aj7
	J = W
	K = aj8
	L = jT
	N = aj9
	O = aka
	P = akb
	Q = jT
	R = jT
	S = jT
	T = jT
	U = jT
	V = jT
	goto c
dp:
	jS = 0
	aj5 = jS
	aj6 = jS
	aj7 = jS
	aj8 = jS
	aj9 = jS
	aka = jS
	akb = jS
	goto qi
qf:
	aEM = m.Env.PyObject_GetAttr(m, fW, Jf)
	a = m.M
	kW = aEM
	goto qg
qh:
	Jh = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < Jh {
		goto dq
	}
	Ji = Jh + -1
	*(*int32)(unsafe.Add(a, uint32(fW))) = Ji
	if Ji != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
dq:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	kY = Fn11754(m, kW, b+52, -2147483648)
	a = m.M
	Jj = *(*int32)(unsafe.Add(a, uint32(kW)))
	if 1073741823 < Jj {
		goto dr
	}
	Jk = Jj + -1
	*(*int32)(unsafe.Add(a, uint32(kW))) = Jk
	if Jk != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, kW)
	a = m.M
dr:
	if kY == 0 {
		goto dp
	}
	nN = m.G1
	Jl = 0
	aEN = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[264])))
	aEO = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[18])))
	aEP = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[1])))
	aEQ = *(*int32)(unsafe.Add(a, uint32(nN)+uint32(_consts[265])))
	kZ = Fn11753(m, nN+892688, Jl, aEN, Jl, aEO, aEP, aEQ)
	a = m.M
	if kZ != 0 {
		goto qj
	}
	nO = 0
	ajZ = nO
	aj0 = nO
	aj1 = nO
	aj2 = kY
	aj3 = nO
	aj4 = nO
qk:
	gL = 0
	E = 1320
	z = aC
	F = ajZ
	G = az
	H = aj0
	I = aj1
	J = W
	K = aj2
	L = gL
	N = aj3
	O = aj4
	P = gL
	Q = gL
	R = gL
	S = gL
	T = gL
	U = gL
	V = gL
	goto c
qj:
	aER = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, kZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = kZ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	nP = Fn11754(m, kY, b+52, -2147483647)
	a = m.M
	Jm = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if 1073741823 < Jm {
		goto ds
	}
	Jn = Jm + -1
	*(*int32)(unsafe.Add(a, uint32(kZ))) = Jn
	if Jn != 0 {
		goto ds
	}
	m.Env.X_Py_Dealloc(m, kZ)
	a = m.M
ds:
	Jo = *(*int32)(unsafe.Add(a, uint32(kY)))
	if 1073741823 < Jo {
		goto dt
	}
	Jp = Jo + -1
	*(*int32)(unsafe.Add(a, uint32(kY))) = Jp
	if Jp != 0 {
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
	aES = m.G1
	aET = *(*int32)(unsafe.Add(a, uint32(aES)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nP
	ii = Fn11754(m, aET, b+52, -2147483647)
	a = m.M
	Jq = *(*int32)(unsafe.Add(a, uint32(nP)))
	if 1073741823 < Jq {
		goto du
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(nP))) = Jr
	if Jr != 0 {
		goto du
	}
	m.Env.X_Py_Dealloc(m, nP)
	a = m.M
du:
	if ii != 0 {
		goto ql
	}
	Js = 0
	ajX = Js
	ajY = Js
qm:
	sT = 0
	ajZ = sT
	aj0 = ajX
	aj1 = ajY
	aj2 = sT
	aj3 = sT
	aj4 = sT
	goto qk
ql:
	aEU = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aEV = m.G9
	aEW = m.G1
	Jt = *(*int32)(unsafe.Add(a, uint32(aEW)+uint32(_consts[212])))
	if aEU != aEV {
		goto qn
	}
	aEX = m.Env.PyDict_SetItem(m, W, Jt, ii)
	a = m.M
	Ju = aEX
qo:
	if 0 <= Ju {
		goto qp
	}
	ajX = ii
	ajY = 0
	goto qm
qn:
	aEY = m.Env.PyObject_SetItem(m, W, Jt, ii)
	a = m.M
	Ju = aEY
	goto qo
qp:
	Jv = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < Jv {
		goto dv
	}
	Jw = Jv + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = Jw
	if Jw != 0 {
		goto dv
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
dv:
	aEZ = m.G1
	aE0 = *(*int32)(unsafe.Add(a, uint32(aEZ)+uint32(_consts[12])))
	fX = Fn11756(m, aE0)
	a = m.M
	if fX == 0 {
		goto dw
	}
	aE1 = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(aE1)+uint32(_consts[263])))
	aE2 = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	Jy = *(*int32)(unsafe.Add(a, uint32(aE2)+72))
	if Jy == 0 {
		goto qq
	}
	aE3 = m.T0[Jy].(func(*base.Module, int32, int32) int32)(m, fX, Jx)
	a = m.M
	k0 = aE3
qr:
	if k0 != 0 {
		goto qs
	}
	sq = 0
	ajS = sq
	ajT = sq
	ajU = sq
	ajV = sq
	ajW = fX
qt:
	fd = 0
	E = 1343
	z = aC
	F = ajS
	G = az
	H = ajT
	I = ajU
	J = W
	K = fd
	L = fd
	N = ajV
	O = ajW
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
	ajS = qo
	ajT = qo
	ajU = qo
	ajV = qo
	ajW = qo
	goto qt
qq:
	aE4 = m.Env.PyObject_GetAttr(m, fX, Jx)
	a = m.M
	k0 = aE4
	goto qr
qs:
	Jz = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741823 < Jz {
		goto dx
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(fX))) = JA
	if JA != 0 {
		goto dx
	}
	m.Env.X_Py_Dealloc(m, fX)
	a = m.M
dx:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	k1 = Fn11754(m, k0, b+52, -2147483648)
	a = m.M
	JB = *(*int32)(unsafe.Add(a, uint32(k0)))
	if 1073741823 < JB {
		goto dy
	}
	JC = JB + -1
	*(*int32)(unsafe.Add(a, uint32(k0))) = JC
	if JC != 0 {
		goto dy
	}
	m.Env.X_Py_Dealloc(m, k0)
	a = m.M
dy:
	if k1 == 0 {
		goto dw
	}
	nQ = m.G1
	JD = 0
	aE5 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[266])))
	aE6 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[18])))
	aE7 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[1])))
	aE8 = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[267])))
	k2 = Fn11753(m, nQ+892704, JD, aE5, JD, aE6, aE7, aE8)
	a = m.M
	if k2 != 0 {
		goto qu
	}
	ij = 0
	ajK = ij
	ajL = ij
	ajM = ij
	ajN = ij
	ajO = ij
	ajP = ij
	ajQ = ij
	ajR = k1
qv:
	mb = 0
	E = 1342
	z = aC
	F = ajK
	G = az
	H = ajL
	I = ajM
	J = W
	K = ajN
	L = mb
	N = ajO
	O = ajP
	P = ajQ
	Q = ajR
	R = mb
	S = mb
	T = mb
	U = mb
	V = mb
	goto c
qu:
	aE9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	nR = Fn11754(m, k1, b+52, -2147483647)
	a = m.M
	JE = *(*int32)(unsafe.Add(a, uint32(k2)))
	if 1073741823 < JE {
		goto dz
	}
	JF = JE + -1
	*(*int32)(unsafe.Add(a, uint32(k2))) = JF
	if JF != 0 {
		goto dz
	}
	m.Env.X_Py_Dealloc(m, k2)
	a = m.M
dz:
	JG = *(*int32)(unsafe.Add(a, uint32(k1)))
	if 1073741823 < JG {
		goto dA
	}
	JH = JG + -1
	*(*int32)(unsafe.Add(a, uint32(k1))) = JH
	if JH != 0 {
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
	aFa = m.G1
	aFb = *(*int32)(unsafe.Add(a, uint32(aFa)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = nR
	ik = Fn11754(m, aFb, b+52, -2147483647)
	a = m.M
	JI = *(*int32)(unsafe.Add(a, uint32(nR)))
	if 1073741823 < JI {
		goto dB
	}
	JJ = JI + -1
	*(*int32)(unsafe.Add(a, uint32(nR))) = JJ
	if JJ != 0 {
		goto dB
	}
	m.Env.X_Py_Dealloc(m, nR)
	a = m.M
dB:
	if ik != 0 {
		goto qw
	}
	JK = 0
	ajI = JK
	ajJ = JK
qx:
	ma = 0
	ajK = ma
	ajL = ajI
	ajM = ajJ
	ajN = ma
	ajO = ma
	ajP = ma
	ajQ = ma
	ajR = ma
	goto qv
qw:
	aFc = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aFd = m.G9
	aFe = m.G1
	JL = *(*int32)(unsafe.Add(a, uint32(aFe)+uint32(_consts[215])))
	if aFc != aFd {
		goto qy
	}
	aFf = m.Env.PyDict_SetItem(m, W, JL, ik)
	a = m.M
	JM = aFf
qz:
	if 0 <= JM {
		goto qA
	}
	ajI = ik
	ajJ = 0
	goto qx
qy:
	aFg = m.Env.PyObject_SetItem(m, W, JL, ik)
	a = m.M
	JM = aFg
	goto qz
qA:
	JN = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < JN {
		goto dC
	}
	JO = JN + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = JO
	if JO != 0 {
		goto dC
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
dC:
	nS = m.G1
	uK = 0
	aFh = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[268])))
	aFi = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[18])))
	aFj = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[1])))
	aFk = *(*int32)(unsafe.Add(a, uint32(nS)+uint32(_consts[269])))
	k3 = Fn11753(m, nS+892720, uK, aFh, uK, aFi, aFj, aFk)
	a = m.M
	if k3 == uK {
		goto dD
	}
	aFl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k3
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aFm = m.G1
	aFn = *(*int32)(unsafe.Add(a, uint32(aFm)+uint32(_consts[52])))
	il = Fn11754(m, aFn, b+52, -2147483647)
	a = m.M
	JP = *(*int32)(unsafe.Add(a, uint32(k3)))
	if 1073741823 < JP {
		goto dE
	}
	JQ = JP + -1
	*(*int32)(unsafe.Add(a, uint32(k3))) = JQ
	if JQ != 0 {
		goto dE
	}
	m.Env.X_Py_Dealloc(m, k3)
	a = m.M
dE:
	if il == 0 {
		goto dD
	}
	aFo = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aFp = m.G9
	aFq = m.G1
	JR = *(*int32)(unsafe.Add(a, uint32(aFq)+uint32(_consts[193])))
	if aFo != aFp {
		goto qB
	}
	aFr = m.Env.PyDict_SetItem(m, W, JR, il)
	a = m.M
	JS = aFr
qC:
	if 0 <= JS {
		goto qD
	}
	ajG = il
	ajH = 0
qE:
	b9 = 0
	E = 1360
	z = aC
	F = b9
	G = az
	H = ajG
	I = ajH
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
	ajF = 0
	ajG = ajF
	ajH = ajF
	goto qE
qB:
	aFs = m.Env.PyObject_SetItem(m, W, JR, il)
	a = m.M
	JS = aFs
	goto qC
qD:
	JT = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < JT {
		goto dF
	}
	JU = JT + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = JU
	if JU != 0 {
		goto dF
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
dF:
	nT = m.G1
	uL = 0
	aFt = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[270])))
	aFu = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[18])))
	aFv = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[1])))
	aFw = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[271])))
	k4 = Fn11753(m, nT+892736, uL, aFt, uL, aFu, aFv, aFw)
	a = m.M
	if k4 == uL {
		goto dG
	}
	aFx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aFy = m.G1
	aFz = *(*int32)(unsafe.Add(a, uint32(aFy)+uint32(_consts[52])))
	im = Fn11754(m, aFz, b+52, -2147483647)
	a = m.M
	JV = *(*int32)(unsafe.Add(a, uint32(k4)))
	if 1073741823 < JV {
		goto dH
	}
	JW = JV + -1
	*(*int32)(unsafe.Add(a, uint32(k4))) = JW
	if JW != 0 {
		goto dH
	}
	m.Env.X_Py_Dealloc(m, k4)
	a = m.M
dH:
	if im == 0 {
		goto dG
	}
	aFA = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aFB = m.G9
	aFC = m.G1
	JX = *(*int32)(unsafe.Add(a, uint32(aFC)+uint32(_consts[218])))
	if aFA != aFB {
		goto qF
	}
	aFD = m.Env.PyDict_SetItem(m, W, JX, im)
	a = m.M
	JY = aFD
qG:
	if 0 <= JY {
		goto qH
	}
	ajD = im
	ajE = 0
qI:
	b8 = 0
	E = 1371
	z = aC
	F = b8
	G = az
	H = ajD
	I = ajE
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
	ajC = 0
	ajD = ajC
	ajE = ajC
	goto qI
qF:
	aFE = m.Env.PyObject_SetItem(m, W, JX, im)
	a = m.M
	JY = aFE
	goto qG
qH:
	JZ = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < JZ {
		goto dI
	}
	J0 = JZ + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = J0
	if J0 != 0 {
		goto dI
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
dI:
	nU = m.G1
	uM = 0
	aFF = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[272])))
	aFG = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[18])))
	aFH = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[1])))
	aFI = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[273])))
	k5 = Fn11753(m, nU+892752, uM, aFF, uM, aFG, aFH, aFI)
	a = m.M
	if k5 == uM {
		goto dJ
	}
	aFJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aFK = m.G1
	aFL = *(*int32)(unsafe.Add(a, uint32(aFK)+uint32(_consts[52])))
	in = Fn11754(m, aFL, b+52, -2147483647)
	a = m.M
	J1 = *(*int32)(unsafe.Add(a, uint32(k5)))
	if 1073741823 < J1 {
		goto dK
	}
	J2 = J1 + -1
	*(*int32)(unsafe.Add(a, uint32(k5))) = J2
	if J2 != 0 {
		goto dK
	}
	m.Env.X_Py_Dealloc(m, k5)
	a = m.M
dK:
	if in == 0 {
		goto dJ
	}
	aFM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aFN = m.G9
	aFO = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(aFO)+uint32(_consts[221])))
	if aFM != aFN {
		goto qJ
	}
	aFP = m.Env.PyDict_SetItem(m, W, J3, in)
	a = m.M
	J4 = aFP
qK:
	if 0 <= J4 {
		goto qL
	}
	ajA = in
	ajB = 0
qM:
	b7 = 0
	E = 1382
	z = aC
	F = b7
	G = az
	H = ajA
	I = ajB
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
	ajz = 0
	ajA = ajz
	ajB = ajz
	goto qM
qJ:
	aFQ = m.Env.PyObject_SetItem(m, W, J3, in)
	a = m.M
	J4 = aFQ
	goto qK
qL:
	J5 = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < J5 {
		goto dL
	}
	J6 = J5 + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = J6
	if J6 != 0 {
		goto dL
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
dL:
	nV = m.G1
	uN = 0
	aFR = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[274])))
	aFS = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[18])))
	aFT = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[1])))
	aFU = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[275])))
	k6 = Fn11753(m, nV+892768, uN, aFR, uN, aFS, aFT, aFU)
	a = m.M
	if k6 == uN {
		goto dM
	}
	aFV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k6
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aFW = m.G1
	aFX = *(*int32)(unsafe.Add(a, uint32(aFW)+uint32(_consts[52])))
	io = Fn11754(m, aFX, b+52, -2147483647)
	a = m.M
	J7 = *(*int32)(unsafe.Add(a, uint32(k6)))
	if 1073741823 < J7 {
		goto dN
	}
	J8 = J7 + -1
	*(*int32)(unsafe.Add(a, uint32(k6))) = J8
	if J8 != 0 {
		goto dN
	}
	m.Env.X_Py_Dealloc(m, k6)
	a = m.M
dN:
	if io == 0 {
		goto dM
	}
	aFY = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aFZ = m.G9
	aF0 = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(aF0)+uint32(_consts[209])))
	if aFY != aFZ {
		goto qN
	}
	aF1 = m.Env.PyDict_SetItem(m, W, J9, io)
	a = m.M
	Ka = aF1
qO:
	if 0 <= Ka {
		goto qP
	}
	ajx = io
	ajy = 0
qQ:
	b6 = 0
	E = 1392
	z = aC
	F = b6
	G = az
	H = ajx
	I = ajy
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
	ajw = 0
	ajx = ajw
	ajy = ajw
	goto qQ
qN:
	aF2 = m.Env.PyObject_SetItem(m, W, J9, io)
	a = m.M
	Ka = aF2
	goto qO
qP:
	Kb = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < Kb {
		goto dO
	}
	Kc = Kb + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = Kc
	if Kc != 0 {
		goto dO
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
dO:
	nW = m.G1
	uO = 0
	aF3 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[276])))
	aF4 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[18])))
	aF5 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[1])))
	aF6 = *(*int32)(unsafe.Add(a, uint32(nW)+uint32(_consts[277])))
	k7 = Fn11753(m, nW+892784, uO, aF3, uO, aF4, aF5, aF6)
	a = m.M
	if k7 == uO {
		goto dP
	}
	aF7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k7
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aF8 = m.G1
	aF9 = *(*int32)(unsafe.Add(a, uint32(aF8)+uint32(_consts[52])))
	ip = Fn11754(m, aF9, b+52, -2147483647)
	a = m.M
	Kd = *(*int32)(unsafe.Add(a, uint32(k7)))
	if 1073741823 < Kd {
		goto dQ
	}
	Ke = Kd + -1
	*(*int32)(unsafe.Add(a, uint32(k7))) = Ke
	if Ke != 0 {
		goto dQ
	}
	m.Env.X_Py_Dealloc(m, k7)
	a = m.M
dQ:
	if ip == 0 {
		goto dP
	}
	aGa = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aGb = m.G9
	aGc = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(aGc)+uint32(_consts[278])))
	if aGa != aGb {
		goto qR
	}
	aGd = m.Env.PyDict_SetItem(m, W, Kf, ip)
	a = m.M
	Kg = aGd
qS:
	if 0 <= Kg {
		goto qT
	}
	aju = ip
	ajv = 0
qU:
	b5 = 0
	E = 1402
	z = aC
	F = b5
	G = az
	H = aju
	I = ajv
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
	ajt = 0
	aju = ajt
	ajv = ajt
	goto qU
qR:
	aGe = m.Env.PyObject_SetItem(m, W, Kf, ip)
	a = m.M
	Kg = aGe
	goto qS
qT:
	Kh = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < Kh {
		goto dR
	}
	Ki = Kh + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = Ki
	if Ki != 0 {
		goto dR
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
dR:
	aGf = m.G1
	aGg = *(*int32)(unsafe.Add(a, uint32(aGf)+uint32(_consts[252])))
	iq = Fn11752(m, aC, aGg, az, W)
	a = m.M
	if iq == 0 {
		akk = sp
		akl = 0
		goto p1
	}
	aGh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iq)
	a = m.M
	Kj = m.G1
	aGi = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[1])))
	aGj = *(*int32)(unsafe.Add(a, uint32(Kj)+uint32(_consts[252])))
	aGk = m.Env.PyDict_SetItem(m, aGi, aGj, iq)
	a = m.M
	if !(0 <= aGk) {
		aD = sp
		aE = aC
		aF = az
		aG = iq
		aH = 0
		aI = W
		goto g
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < Kk {
		goto dS
	}
	Kl = Kk + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = Kl
	if Kl != 0 {
		goto dS
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
dS:
	Km = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < Km {
		goto dT
	}
	Kn = Km + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = Kn
	if Kn != 0 {
		goto dT
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
dT:
	Ko = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < Ko {
		goto dU
	}
	Kp = Ko + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = Kp
	if Kp != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
dU:
	Kq = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < Kq {
		goto dV
	}
	Kr = Kq + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = Kr
	if Kr != 0 {
		goto dV
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
dV:
	aGl = m.G1
	aGm = *(*int32)(unsafe.Add(a, uint32(aGl)+uint32(_consts[252])))
	k8 = Fn11756(m, aGm)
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
		Ks = 0
		jU = 1413
		jV = k8
		jW = Ks
		jX = Ks
		goto v
	}
	Kt = *(*int32)(unsafe.Add(a, uint32(k8)))
	if 1073741823 < Kt {
		goto dW
	}
	Ku = Kt + -1
	*(*int32)(unsafe.Add(a, uint32(k8))) = Ku
	if Ku != 0 {
		goto dW
	}
	m.Env.X_Py_Dealloc(m, k8)
	a = m.M
dW:
	Kv = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Kv {
		goto qV
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = Kv + 1
qV:
	sr = 1413
	bz = Fn11749(m, aY)
	a = m.M
	if bz == 0 {
		Kw = 0
		qC = sr
		qD = aY
		qE = aY
		qF = Kw
		qG = Kw
		goto D
	}
	Kx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < Kx {
		goto dX
	}
	Ky = Kx + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = Ky
	if Ky != 0 {
		goto dX
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
dX:
	cT = Fn11750(m, bz)
	a = m.M
	if cT == 0 {
		Kz = 0
		qC = sr
		qD = aY
		qE = Kz
		qF = Kz
		qG = bz
		goto D
	}
	KA = m.G1
	KB = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[279])))
	aGn = *(*int32)(unsafe.Add(a, uint32(KA)+uint32(_consts[18])))
	X = Fn11751(m, cT, bz, KB, KB, aGn, 0)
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
	aGo = m.G1
	aGp = m.Env.PyDict_SetItemString(m, X, aGo+88144, aY)
	a = m.M
	if !(0 <= aGp) {
		aD = sr
		aE = aY
		aF = cT
		aG = X
		aH = 0
		aI = bz
		goto g
	}
qW:
	KC = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < KC {
		goto dY
	}
	KD = KC + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = KD
	if KD != 0 {
		goto dY
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
dY:
	uP = 0
	nX = m.G1
	aGq = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[280])))
	aGr = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[18])))
	aGs = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[1])))
	aGt = *(*int32)(unsafe.Add(a, uint32(nX)+uint32(_consts[281])))
	fY = Fn11753(m, nX+892800, uP, aGq, uP, aGr, aGs, aGt)
	a = m.M
	if fY != 0 {
		goto qX
	}
	wY = 1415
	wZ = uP
dZ:
	ai9 = wY
	aja = 0
	ajb = wZ
qY:
	ajc = ai9
	ajd = aja
	aje = ajb
	ajf = 0
qZ:
	sS = 0
	e5 = ajc
	e6 = ajd
	e7 = sS
	e8 = aje
	e9 = ajf
	fa = sS
	fb = sS
	fc = sS
o:
	qn = 0
	ajg = e5
	ajh = qn
	aji = qn
	ajj = e6
	ajk = qn
	ajl = qn
	ajm = qn
	ajn = e7
	ajo = e8
	ajp = e9
	ajq = fa
	ajr = fb
	ajs = fc
q0:
	ai = ajg
	aj = ajh
	ak = cT
	al = X
	am = bz
	an = aji
	ao = ajj
	ap = ajk
	aq = ajl
	ar = ajm
	as = ajn
	at = ajo
	au = ajp
	av = ajq
	aw = ajr
	ax = ajs
	goto f
qX:
	aGu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fY)
	a = m.M
	aGv = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aGw = m.G9
	aGx = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(aGx)+uint32(_consts[257])))
	if aGv != aGw {
		goto q1
	}
	aGy = m.Env.PyDict_SetItem(m, X, KE, fY)
	a = m.M
	KF = aGy
q2:
	KG = 0
	if KG <= KF {
		goto q3
	}
	jP = 1415
	jQ = fY
	jR = KG
w:
	ai8 = 0
	xh = jP
	xi = jQ
	xj = ai8
	xk = cT
	xl = X
	xm = ai8
	xn = bz
	xo = jR
	goto ao
q1:
	aGz = m.Env.PyObject_SetItem(m, X, KE, fY)
	a = m.M
	KF = aGz
	goto q2
q3:
	KH = *(*int32)(unsafe.Add(a, uint32(fY)))
	if 1073741823 < KH {
		goto d0
	}
	KI = KH + -1
	*(*int32)(unsafe.Add(a, uint32(fY))) = KI
	if KI != 0 {
		goto d0
	}
	m.Env.X_Py_Dealloc(m, fY)
	a = m.M
d0:
	ss = 1423
	aGA = m.G1
	aGB = *(*int32)(unsafe.Add(a, uint32(aGA)+uint32(_consts[12])))
	fZ = Fn11756(m, aGB)
	a = m.M
	if fZ == 0 {
		l9 = ss
		goto x
	}
	aGC = m.G1
	KJ = *(*int32)(unsafe.Add(a, uint32(aGC)+uint32(_consts[132])))
	aGD = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	KK = *(*int32)(unsafe.Add(a, uint32(aGD)+72))
	if KK == 0 {
		goto q4
	}
	aGE = m.T0[KK].(func(*base.Module, int32, int32) int32)(m, fZ, KJ)
	a = m.M
	ir = aGE
q5:
	if ir != 0 {
		goto q6
	}
	cm = 0
	ajg = ss
	ajh = fZ
	aji = cm
	ajj = cm
	ajk = cm
	ajl = cm
	ajm = cm
	ajn = cm
	ajo = cm
	ajp = cm
	ajq = cm
	ajr = cm
	ajs = cm
	goto q0
x:
	ai7 = 0
	ai9 = l9
	aja = ai7
	ajb = ai7
	goto qY
q4:
	aGF = m.Env.PyObject_GetAttr(m, fZ, KJ)
	a = m.M
	ir = aGF
	goto q5
q6:
	KL = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if 1073741823 < KL {
		goto d1
	}
	KM = KL + -1
	*(*int32)(unsafe.Add(a, uint32(fZ))) = KM
	if KM != 0 {
		goto d1
	}
	m.Env.X_Py_Dealloc(m, fZ)
	a = m.M
d1:
	nY = m.G1
	KN = 0
	aGG = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[282])))
	aGH = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[18])))
	aGI = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[1])))
	aGJ = *(*int32)(unsafe.Add(a, uint32(nY)+uint32(_consts[283])))
	k9 = Fn11753(m, nY+892816, KN, aGG, KN, aGH, aGI, aGJ)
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
	aGK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k9
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	is = Fn11754(m, ir, b+52, -2147483647)
	a = m.M
	KO = *(*int32)(unsafe.Add(a, uint32(k9)))
	if 1073741823 < KO {
		goto d2
	}
	KP = KO + -1
	*(*int32)(unsafe.Add(a, uint32(k9))) = KP
	if KP != 0 {
		goto d2
	}
	m.Env.X_Py_Dealloc(m, k9)
	a = m.M
d2:
	KQ = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < KQ {
		goto d3
	}
	KR = KQ + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = KR
	if KR != 0 {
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
	aGL = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aGM = m.G9
	aGN = m.G1
	KS = *(*int32)(unsafe.Add(a, uint32(aGN)+uint32(_consts[156])))
	if aGL != aGM {
		goto q7
	}
	aGO = m.Env.PyDict_SetItem(m, X, KS, is)
	a = m.M
	KT = aGO
q8:
	KU = 0
	if KU <= KT {
		goto q9
	}
	jP = 1423
	jQ = is
	jR = KU
	goto w
q7:
	aGP = m.Env.PyObject_SetItem(m, X, KS, is)
	a = m.M
	KT = aGP
	goto q8
q9:
	KV = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < KV {
		goto d4
	}
	KW = KV + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = KW
	if KW != 0 {
		goto d4
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
d4:
	uQ = 0
	nZ = m.G1
	aGQ = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[284])))
	aGR = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[18])))
	aGS = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[1])))
	aGT = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[285])))
	f0 = Fn11753(m, nZ+892832, uQ, aGQ, uQ, aGR, aGS, aGT)
	a = m.M
	if f0 == 0 {
		wY = 1427
		wZ = uQ
		goto dZ
	}
	aGU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f0)
	a = m.M
	aGV = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aGW = m.G9
	aGX = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(aGX)+uint32(_consts[110])))
	if aGV != aGW {
		goto ra
	}
	aGY = m.Env.PyDict_SetItem(m, X, KX, f0)
	a = m.M
	KY = aGY
rb:
	KZ = 0
	if KZ <= KY {
		goto rc
	}
	jP = 1427
	jQ = f0
	jR = KZ
	goto w
ra:
	aGZ = m.Env.PyObject_SetItem(m, X, KX, f0)
	a = m.M
	KY = aGZ
	goto rb
rc:
	K0 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if 1073741823 < K0 {
		goto d5
	}
	K1 = K0 + -1
	*(*int32)(unsafe.Add(a, uint32(f0))) = K1
	if K1 != 0 {
		goto d5
	}
	m.Env.X_Py_Dealloc(m, f0)
	a = m.M
d5:
	uR = 0
	n0 = m.G1
	aG0 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[286])))
	aG1 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[18])))
	aG2 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[1])))
	aG3 = *(*int32)(unsafe.Add(a, uint32(n0)+uint32(_consts[287])))
	f1 = Fn11753(m, n0+892848, uR, aG0, uR, aG1, aG2, aG3)
	a = m.M
	if f1 != 0 {
		goto rd
	}
	ql = 1431
	qm = uR
H:
	ai6 = 0
	ajc = ql
	ajd = ai6
	aje = ai6
	ajf = qm
	goto qZ
rd:
	aG4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f1)
	a = m.M
	aG5 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aG6 = m.G9
	aG7 = m.G1
	K2 = *(*int32)(unsafe.Add(a, uint32(aG7)+uint32(_consts[95])))
	if aG5 != aG6 {
		goto re
	}
	aG8 = m.Env.PyDict_SetItem(m, X, K2, f1)
	a = m.M
	K3 = aG8
rf:
	K4 = 0
	if K4 <= K3 {
		goto rg
	}
	jP = 1431
	jQ = f1
	jR = K4
	goto w
re:
	aG9 = m.Env.PyObject_SetItem(m, X, K2, f1)
	a = m.M
	K3 = aG9
	goto rf
rg:
	K5 = *(*int32)(unsafe.Add(a, uint32(f1)))
	if 1073741823 < K5 {
		goto d6
	}
	K6 = K5 + -1
	*(*int32)(unsafe.Add(a, uint32(f1))) = K6
	if K6 != 0 {
		goto d6
	}
	m.Env.X_Py_Dealloc(m, f1)
	a = m.M
d6:
	uS = 0
	n1 = m.G1
	aHa = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[288])))
	aHb = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[18])))
	aHc = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[1])))
	aHd = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[289])))
	f2 = Fn11753(m, n1+892864, uS, aHa, uS, aHb, aHc, aHd)
	a = m.M
	if f2 == 0 {
		ql = 1443
		qm = uS
		goto H
	}
	aHe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f2)
	a = m.M
	aHf = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aHg = m.G9
	aHh = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(aHh)+uint32(_consts[98])))
	if aHf != aHg {
		goto rh
	}
	aHi = m.Env.PyDict_SetItem(m, X, K7, f2)
	a = m.M
	K8 = aHi
ri:
	K9 = 0
	if K9 <= K8 {
		goto rj
	}
	jP = 1443
	jQ = f2
	jR = K9
	goto w
rh:
	aHj = m.Env.PyObject_SetItem(m, X, K7, f2)
	a = m.M
	K8 = aHj
	goto ri
rj:
	La = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < La {
		goto d7
	}
	Lb = La + -1
	*(*int32)(unsafe.Add(a, uint32(f2))) = Lb
	if Lb != 0 {
		goto d7
	}
	m.Env.X_Py_Dealloc(m, f2)
	a = m.M
d7:
	uT = 0
	n2 = m.G1
	aHk = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[290])))
	aHl = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[18])))
	aHm = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[1])))
	aHn = *(*int32)(unsafe.Add(a, uint32(n2)+uint32(_consts[291])))
	f3 = Fn11753(m, n2+892880, uT, aHk, uT, aHl, aHm, aHn)
	a = m.M
	if f3 == 0 {
		ql = 1455
		qm = uT
		goto H
	}
	aHo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, f3)
	a = m.M
	aHp = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aHq = m.G9
	aHr = m.G1
	Lc = *(*int32)(unsafe.Add(a, uint32(aHr)+uint32(_consts[113])))
	if aHp != aHq {
		goto rk
	}
	aHs = m.Env.PyDict_SetItem(m, X, Lc, f3)
	a = m.M
	Ld = aHs
rl:
	Le = 0
	if Le <= Ld {
		goto rm
	}
	jP = 1455
	jQ = f3
	jR = Le
	goto w
rk:
	aHt = m.Env.PyObject_SetItem(m, X, Lc, f3)
	a = m.M
	Ld = aHt
	goto rl
rm:
	Lf = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < Lf {
		goto d8
	}
	Lg = Lf + -1
	*(*int32)(unsafe.Add(a, uint32(f3))) = Lg
	if Lg != 0 {
		goto d8
	}
	m.Env.X_Py_Dealloc(m, f3)
	a = m.M
d8:
	aHu = m.G1
	aHv = *(*int32)(unsafe.Add(a, uint32(aHu)+uint32(_consts[47])))
	f4 = Fn11756(m, aHv)
	a = m.M
	if f4 == 0 {
		ql = 1458
		qm = 0
		goto H
	}
	aHw = m.G1
	Lh = *(*int32)(unsafe.Add(a, uint32(aHw)+uint32(_consts[86])))
	aHx = *(*int32)(unsafe.Add(a, uint32(f4)+4))
	Li = *(*int32)(unsafe.Add(a, uint32(aHx)+72))
	if Li == 0 {
		goto rn
	}
	aHy = m.T0[Li].(func(*base.Module, int32, int32) int32)(m, f4, Lh)
	a = m.M
	f5 = aHy
ro:
	if f5 != 0 {
		goto rp
	}
	jP = 1458
	jQ = f4
	jR = 0
	goto w
rn:
	aHz = m.Env.PyObject_GetAttr(m, f4, Lh)
	a = m.M
	f5 = aHz
	goto ro
rp:
	Lj = *(*int32)(unsafe.Add(a, uint32(f4)))
	if 1073741823 < Lj {
		goto d9
	}
	Lk = Lj + -1
	*(*int32)(unsafe.Add(a, uint32(f4))) = Lk
	if Lk != 0 {
		goto d9
	}
	m.Env.X_Py_Dealloc(m, f4)
	a = m.M
d9:
	aHA = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aHB = m.G9
	aHC = m.G1
	Ll = *(*int32)(unsafe.Add(a, uint32(aHC)+uint32(_consts[86])))
	if aHA != aHB {
		goto rq
	}
	aHD = m.Env.PyDict_SetItem(m, X, Ll, f5)
	a = m.M
	Lm = aHD
rr:
	Ln = 0
	if Ln <= Lm {
		goto rs
	}
	n3 = 0
	e5 = 1458
	e6 = n3
	e7 = f5
	e8 = n3
	e9 = Ln
	fa = n3
	fb = n3
	fc = n3
	goto o
rq:
	aHE = m.Env.PyObject_SetItem(m, X, Ll, f5)
	a = m.M
	Lm = aHE
	goto rr
rs:
	Lo = *(*int32)(unsafe.Add(a, uint32(f5)))
	if 1073741823 < Lo {
		goto ea
	}
	Lp = Lo + -1
	*(*int32)(unsafe.Add(a, uint32(f5))) = Lp
	if Lp != 0 {
		goto ea
	}
	m.Env.X_Py_Dealloc(m, f5)
	a = m.M
ea:
	n4 = m.G1
	uU = 0
	aHF = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[292])))
	aHG = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[18])))
	aHH = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[1])))
	aHI = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[293])))
	lb = Fn11753(m, n4+892896, uU, aHF, uU, aHG, aHH, aHI)
	a = m.M
	if lb == uU {
		goto eb
	}
	aHJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lb
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aHK = m.G1
	aHL = *(*int32)(unsafe.Add(a, uint32(aHK)+uint32(_consts[52])))
	it = Fn11754(m, aHL, b+52, -2147483647)
	a = m.M
	Lq = *(*int32)(unsafe.Add(a, uint32(lb)))
	if 1073741823 < Lq {
		goto ec
	}
	Lr = Lq + -1
	*(*int32)(unsafe.Add(a, uint32(lb))) = Lr
	if Lr != 0 {
		goto ec
	}
	m.Env.X_Py_Dealloc(m, lb)
	a = m.M
ec:
	if it == 0 {
		goto eb
	}
	aHM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aHN = m.G9
	aHO = m.G1
	Ls = *(*int32)(unsafe.Add(a, uint32(aHO)+uint32(_consts[294])))
	if aHM != aHN {
		goto rt
	}
	aHP = m.Env.PyDict_SetItem(m, X, Ls, it)
	a = m.M
	Lt = aHP
ru:
	if 0 <= Lt {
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
	aHQ = m.Env.PyObject_SetItem(m, X, Ls, it)
	a = m.M
	Lt = aHQ
	goto ru
rv:
	Lu = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < Lu {
		goto ed
	}
	Lv = Lu + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = Lv
	if Lv != 0 {
		goto ed
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
ed:
	n5 = m.G1
	uV = 0
	aHR = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[295])))
	aHS = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[18])))
	aHT = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[1])))
	aHU = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[296])))
	ld = Fn11753(m, n5+892912, uV, aHR, uV, aHS, aHT, aHU)
	a = m.M
	if ld == uV {
		goto ee
	}
	aHV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ld)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ld
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aHW = m.G1
	aHX = *(*int32)(unsafe.Add(a, uint32(aHW)+uint32(_consts[52])))
	iu = Fn11754(m, aHX, b+52, -2147483647)
	a = m.M
	Lw = *(*int32)(unsafe.Add(a, uint32(ld)))
	if 1073741823 < Lw {
		goto ef
	}
	Lx = Lw + -1
	*(*int32)(unsafe.Add(a, uint32(ld))) = Lx
	if Lx != 0 {
		goto ef
	}
	m.Env.X_Py_Dealloc(m, ld)
	a = m.M
ef:
	if iu == 0 {
		goto ee
	}
	aHY = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aHZ = m.G9
	aH0 = m.G1
	Ly = *(*int32)(unsafe.Add(a, uint32(aH0)+uint32(_consts[159])))
	if aHY != aHZ {
		goto rw
	}
	aH1 = m.Env.PyDict_SetItem(m, X, Ly, iu)
	a = m.M
	Lz = aH1
rx:
	if 0 <= Lz {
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
	aH2 = m.Env.PyObject_SetItem(m, X, Ly, iu)
	a = m.M
	Lz = aH2
	goto rx
ry:
	LA = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < LA {
		goto eg
	}
	LB = LA + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = LB
	if LB != 0 {
		goto eg
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
eg:
	n6 = m.G1
	uW = 0
	aH3 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[297])))
	aH4 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[18])))
	aH5 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[1])))
	aH6 = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[298])))
	lf = Fn11753(m, n6+892928, uW, aH3, uW, aH4, aH5, aH6)
	a = m.M
	if lf == uW {
		goto eh
	}
	aH7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aH8 = m.G1
	aH9 = *(*int32)(unsafe.Add(a, uint32(aH8)+uint32(_consts[52])))
	iv = Fn11754(m, aH9, b+52, -2147483647)
	a = m.M
	LC = *(*int32)(unsafe.Add(a, uint32(lf)))
	if 1073741823 < LC {
		goto ei
	}
	LD = LC + -1
	*(*int32)(unsafe.Add(a, uint32(lf))) = LD
	if LD != 0 {
		goto ei
	}
	m.Env.X_Py_Dealloc(m, lf)
	a = m.M
ei:
	if iv == 0 {
		goto eh
	}
	aIa = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aIb = m.G9
	aIc = m.G1
	LE = *(*int32)(unsafe.Add(a, uint32(aIc)+uint32(_consts[162])))
	if aIa != aIb {
		goto rz
	}
	aId = m.Env.PyDict_SetItem(m, X, LE, iv)
	a = m.M
	LF = aId
rA:
	if 0 <= LF {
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
	aIe = m.Env.PyObject_SetItem(m, X, LE, iv)
	a = m.M
	LF = aIe
	goto rA
rB:
	LG = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < LG {
		goto ej
	}
	LH = LG + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = LH
	if LH != 0 {
		goto ej
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
ej:
	n7 = m.G1
	uX = 0
	aIf = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[299])))
	aIg = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[18])))
	aIh = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[1])))
	aIi = *(*int32)(unsafe.Add(a, uint32(n7)+uint32(_consts[300])))
	lh = Fn11753(m, n7+892944, uX, aIf, uX, aIg, aIh, aIi)
	a = m.M
	if lh == uX {
		goto ek
	}
	aIj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aIk = m.G1
	aIl = *(*int32)(unsafe.Add(a, uint32(aIk)+uint32(_consts[52])))
	iw = Fn11754(m, aIl, b+52, -2147483647)
	a = m.M
	LI = *(*int32)(unsafe.Add(a, uint32(lh)))
	if 1073741823 < LI {
		goto el
	}
	LJ = LI + -1
	*(*int32)(unsafe.Add(a, uint32(lh))) = LJ
	if LJ != 0 {
		goto el
	}
	m.Env.X_Py_Dealloc(m, lh)
	a = m.M
el:
	if iw == 0 {
		goto ek
	}
	aIm = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aIn = m.G9
	aIo = m.G1
	LK = *(*int32)(unsafe.Add(a, uint32(aIo)+uint32(_consts[165])))
	if aIm != aIn {
		goto rC
	}
	aIp = m.Env.PyDict_SetItem(m, X, LK, iw)
	a = m.M
	LL = aIp
rD:
	if 0 <= LL {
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
	aIq = m.Env.PyObject_SetItem(m, X, LK, iw)
	a = m.M
	LL = aIq
	goto rD
rE:
	LM = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < LM {
		goto em
	}
	LN = LM + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = LN
	if LN != 0 {
		goto em
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
em:
	n8 = m.G1
	uY = 0
	aIr = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[301])))
	aIs = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[18])))
	aIt = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[1])))
	aIu = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[302])))
	lj = Fn11753(m, n8+892960, uY, aIr, uY, aIs, aIt, aIu)
	a = m.M
	if lj == uY {
		goto en
	}
	aIv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lj
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aIw = m.G1
	aIx = *(*int32)(unsafe.Add(a, uint32(aIw)+uint32(_consts[52])))
	ix = Fn11754(m, aIx, b+52, -2147483647)
	a = m.M
	LO = *(*int32)(unsafe.Add(a, uint32(lj)))
	if 1073741823 < LO {
		goto eo
	}
	LP = LO + -1
	*(*int32)(unsafe.Add(a, uint32(lj))) = LP
	if LP != 0 {
		goto eo
	}
	m.Env.X_Py_Dealloc(m, lj)
	a = m.M
eo:
	if ix == 0 {
		goto en
	}
	aIy = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aIz = m.G9
	aIA = m.G1
	LQ = *(*int32)(unsafe.Add(a, uint32(aIA)+uint32(_consts[218])))
	if aIy != aIz {
		goto rF
	}
	aIB = m.Env.PyDict_SetItem(m, X, LQ, ix)
	a = m.M
	LR = aIB
rG:
	if 0 <= LR {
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
	aIC = m.Env.PyObject_SetItem(m, X, LQ, ix)
	a = m.M
	LR = aIC
	goto rG
rH:
	LS = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < LS {
		goto ep
	}
	LT = LS + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = LT
	if LT != 0 {
		goto ep
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
ep:
	LU = 1413
	aID = m.G1
	aIE = *(*int32)(unsafe.Add(a, uint32(aID)+uint32(_consts[279])))
	iy = Fn11752(m, cT, aIE, bz, X)
	a = m.M
	if iy == 0 {
		ql = LU
		qm = 0
		goto H
	}
	aIF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iy)
	a = m.M
	LV = m.G1
	aIG = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[1])))
	aIH = *(*int32)(unsafe.Add(a, uint32(LV)+uint32(_consts[279])))
	aII = m.Env.PyDict_SetItem(m, aIG, aIH, iy)
	a = m.M
	if !(0 <= aII) {
		ll = 0
		e5 = LU
		e6 = ll
		e7 = iy
		e8 = ll
		e9 = ll
		fa = ll
		fb = ll
		fc = ll
		goto o
	}
	LW = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < LW {
		goto eq
	}
	LX = LW + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = LX
	if LX != 0 {
		goto eq
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
eq:
	LY = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < LY {
		goto er
	}
	LZ = LY + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = LZ
	if LZ != 0 {
		goto er
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
er:
	L0 = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < L0 {
		goto es
	}
	L3 = L0 + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = L3
	if L3 != 0 {
		goto es
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
es:
	L5 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < L5 {
		goto et
	}
	L7 = L5 + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = L7
	if L7 != 0 {
		goto et
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
et:
	aIJ = m.G1
	aIK = *(*int32)(unsafe.Add(a, uint32(aIJ)+uint32(_consts[225])))
	iz = Fn11756(m, aIK)
	a = m.M
	if iz == 0 {
		A = 1
		B = 1484
		goto b
	}
	aIL = m.G1
	aIM = *(*int32)(unsafe.Add(a, uint32(aIL)+uint32(_consts[123])))
	lm = Fn11756(m, aIM)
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
	ai = aiY
	aj = qk
	ak = bC
	al = qk
	am = a0
	an = qk
	ao = aiZ
	ap = qk
	aq = qk
	ar = ai0
	as = aJ
	at = ai1
	au = ai2
	av = ai3
	aw = ai4
	ax = ai5
	goto f
ev:
	wX = 0
	aiY = aiT
	aiZ = aiU
	ai0 = wX
	ai1 = aiV
	ai2 = aiW
	ai3 = aiX
	ai4 = wX
	ai5 = wX
	goto eu
ew:
	aiT = aiP
	aiU = aiQ
	aiV = aiR
	aiW = aiS
	aiX = 0
	goto ev
ex:
	aiO = 0
	aiP = aiM
	aiQ = aiO
	aiR = aiO
	aiS = aiN
	goto ew
ey:
	wW = 0
	aiP = aiL
	aiQ = wW
	aiR = wW
	aiS = wW
	goto ew
ab:
	aiM = 1552
	aiN = 0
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
	Ma = 1484
	aZ = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if aZ == 0 {
		bA = 0
		ai = Ma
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
	Mb = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < Mb {
		goto eA
	}
	Mc = Mb + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = Mc
	if Mc != 0 {
		goto eA
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
eA:
	Md = *(*int32)(unsafe.Add(a, uint32(lm)))
	if 1073741823 < Md {
		goto eB
	}
	Me = Md + -1
	*(*int32)(unsafe.Add(a, uint32(lm))) = Me
	if Me != 0 {
		goto eB
	}
	m.Env.X_Py_Dealloc(m, lm)
	a = m.M
eB:
	Mf = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Mf {
		goto rJ
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Mf + 1
rJ:
	a0 = Fn11749(m, aZ)
	a = m.M
	if a0 == 0 {
		bB = 0
		ai = Ma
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
	Mg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Mg {
		goto eC
	}
	Mh = Mg + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Mh
	if Mh != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
eC:
	bC = Fn11750(m, a0)
	a = m.M
	if bC == 0 {
		Mi = 0
		xc = 1484
		xd = Mi
		xe = aZ
		xf = a0
		xg = Mi
		goto aa
	}
	uZ = 1484
	u0 = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[303])))
	aIN = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[18])))
	aIO = *(*int32)(unsafe.Add(a, uint32(u0)+uint32(_consts[304])))
	aJ = Fn11751(m, bC, a0, Mj, Mj, aIN, aIO)
	a = m.M
	if aJ != 0 {
		goto rK
	}
	iA = 0
	Mk = iA
	Ml = iA
	Mm = iA
	Mn = iA
	Mo = iA
	Mp = iA
	Mq = iA
rL:
	n9 = 0
	ai = uZ
	aj = n9
	ak = bC
	al = aZ
	am = a0
	an = n9
	ao = Mk
	ap = n9
	aq = n9
	ar = n9
	as = Ml
	at = Mm
	au = Mn
	av = Mo
	aw = Mp
	ax = Mq
	goto f
eD:
	Mr = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < Mr {
		goto eE
	}
	Ms = Mr + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = Ms
	if Ms != 0 {
		goto eE
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
eE:
	aIR = m.G1
	aIS = *(*int32)(unsafe.Add(a, uint32(aIR)+uint32(_consts[252])))
	iB = Fn11756(m, aIS)
	a = m.M
	if iB != 0 {
		goto rM
	}
	aiM = 1497
	aiN = 0
	goto ex
rK:
	if a0 == aZ {
		goto eD
	}
	aIP = m.G1
	aIQ = m.Env.PyDict_SetItemString(m, aJ, aIP+88144, aZ)
	a = m.M
	if 0 <= aIQ {
		goto eD
	}
	ln = 0
	Mk = ln
	Ml = aJ
	Mm = ln
	Mn = ln
	Mo = ln
	Mp = ln
	Mq = ln
	goto rL
rM:
	aIT = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aIU = m.G9
	aIV = m.G1
	Mt = *(*int32)(unsafe.Add(a, uint32(aIV)+uint32(_consts[171])))
	if aIT != aIU {
		goto rN
	}
	aIW = m.Env.PyDict_SetItem(m, aJ, Mt, iB)
	a = m.M
	Mu = aIW
rO:
	if 0 <= Mu {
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
	aIX = m.Env.PyObject_SetItem(m, aJ, Mt, iB)
	a = m.M
	Mu = aIX
	goto rO
rP:
	Mv = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < Mv {
		goto eF
	}
	Mw = Mv + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = Mw
	if Mw != 0 {
		goto eF
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
eF:
	oa = m.G1
	Mx = 0
	aIY = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[305])))
	aIZ = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[18])))
	aI0 = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[1])))
	aI1 = *(*int32)(unsafe.Add(a, uint32(oa)+uint32(_consts[306])))
	d0 = Fn11753(m, oa+892976, Mx, aIY, Mx, aIZ, aI0, aI1)
	a = m.M
	if d0 == 0 {
		aiL = 1499
		goto ey
	}
	aI2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d0)
	a = m.M
	aI3 = m.G1
	u1 = *(*int32)(unsafe.Add(a, uint32(aI3)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(d0)+64)) = u1
	My = *(*int32)(unsafe.Add(a, uint32(u1)))
	if 1073741823 < My {
		goto rQ
	}
	*(*int32)(unsafe.Add(a, uint32(u1))) = My + 1
rQ:
	aI4 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aI5 = m.G9
	aI6 = m.G1
	Mz = *(*int32)(unsafe.Add(a, uint32(aI6)+uint32(_consts[257])))
	if aI4 != aI5 {
		goto rR
	}
	aI7 = m.Env.PyDict_SetItem(m, aJ, Mz, d0)
	a = m.M
	MA = aI7
rS:
	if 0 <= MA {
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
	aI8 = m.Env.PyObject_SetItem(m, aJ, Mz, d0)
	a = m.M
	MA = aI8
	goto rS
rT:
	MB = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < MB {
		goto eG
	}
	MC = MB + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = MC
	if MC != 0 {
		goto eG
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
eG:
	aI9 = m.G1
	aJa = *(*int32)(unsafe.Add(a, uint32(aI9)+uint32(_consts[12])))
	f6 = Fn11756(m, aJa)
	a = m.M
	if f6 == 0 {
		goto ab
	}
	aJb = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(aJb)+uint32(_consts[263])))
	aJc = *(*int32)(unsafe.Add(a, uint32(f6)+4))
	ME = *(*int32)(unsafe.Add(a, uint32(aJc)+72))
	if ME == 0 {
		goto rU
	}
	aJd = m.T0[ME].(func(*base.Module, int32, int32) int32)(m, f6, MD)
	a = m.M
	lo = aJd
rV:
	if lo != 0 {
		goto rW
	}
	lp = 0
	alC = 1552
	alD = lp
	alE = bC
	alF = lp
	alG = f6
	alH = a0
	alI = lp
	alJ = lp
	alK = lp
	alL = lp
	alM = aJ
	goto ls
rU:
	aJe = m.Env.PyObject_GetAttr(m, f6, MD)
	a = m.M
	lo = aJe
	goto rV
rW:
	MF = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < MF {
		goto eH
	}
	MG = MF + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = MG
	if MG != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
eH:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	lq = Fn11754(m, lo, b+52, -2147483648)
	a = m.M
	MH = *(*int32)(unsafe.Add(a, uint32(lo)))
	if 1073741823 < MH {
		goto eI
	}
	MI = MH + -1
	*(*int32)(unsafe.Add(a, uint32(lo))) = MI
	if MI != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, lo)
	a = m.M
eI:
	if lq == 0 {
		goto ab
	}
	ob = m.G1
	MJ = 0
	aJf = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[307])))
	aJg = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[18])))
	aJh = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[1])))
	aJi = *(*int32)(unsafe.Add(a, uint32(ob)+uint32(_consts[308])))
	lr = Fn11753(m, ob+892992, MJ, aJf, MJ, aJg, aJh, aJi)
	a = m.M
	if lr == 0 {
		ls = 0
		aiY = 1551
		aiZ = ls
		ai0 = lq
		ai1 = ls
		ai2 = ls
		ai3 = ls
		ai4 = ls
		ai5 = ls
		goto eu
	}
	aJj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lr
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	oc = Fn11754(m, lq, b+52, -2147483647)
	a = m.M
	MK = *(*int32)(unsafe.Add(a, uint32(lr)))
	if 1073741823 < MK {
		goto eJ
	}
	ML = MK + -1
	*(*int32)(unsafe.Add(a, uint32(lr))) = ML
	if ML != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, lr)
	a = m.M
eJ:
	MM = *(*int32)(unsafe.Add(a, uint32(lq)))
	if 1073741823 < MM {
		goto eK
	}
	MN = MM + -1
	*(*int32)(unsafe.Add(a, uint32(lq))) = MN
	if MN != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, lq)
	a = m.M
eK:
	if oc == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aJk = m.G1
	aJl = *(*int32)(unsafe.Add(a, uint32(aJk)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oc
	iC = Fn11754(m, aJl, b+52, -2147483647)
	a = m.M
	MO = *(*int32)(unsafe.Add(a, uint32(oc)))
	if 1073741823 < MO {
		goto eL
	}
	MP = MO + -1
	*(*int32)(unsafe.Add(a, uint32(oc))) = MP
	if MP != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, oc)
	a = m.M
eL:
	if iC == 0 {
		aiL = 1551
		goto ey
	}
	aJm = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	aJn = m.G9
	aJo = m.G1
	MQ = *(*int32)(unsafe.Add(a, uint32(aJo)+uint32(_consts[215])))
	if aJm != aJn {
		goto rX
	}
	aJp = m.Env.PyDict_SetItem(m, aJ, MQ, iC)
	a = m.M
	MR = aJp
rY:
	if 0 <= MR {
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
	aJq = m.Env.PyObject_SetItem(m, aJ, MQ, iC)
	a = m.M
	MR = aJq
	goto rY
rZ:
	MS = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < MS {
		goto eM
	}
	MT = MS + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = MT
	if MT != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
eM:
	aJr = m.G1
	aJs = *(*int32)(unsafe.Add(a, uint32(aJr)+uint32(_consts[303])))
	iD = Fn11752(m, bC, aJs, a0, aJ)
	a = m.M
	if iD == 0 {
		st = 0
		aiT = uZ
		aiU = st
		aiV = st
		aiW = st
		aiX = st
		goto ev
	}
	aJt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iD)
	a = m.M
	MU = m.G1
	aJu = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[1])))
	aJv = *(*int32)(unsafe.Add(a, uint32(MU)+uint32(_consts[303])))
	aJw = m.Env.PyDict_SetItem(m, aJu, aJv, iD)
	a = m.M
	if !(0 <= aJw) {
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
	MV = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < MV {
		goto eN
	}
	MW = MV + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = MW
	if MW != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
eN:
	MX = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < MX {
		goto eO
	}
	MY = MX + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = MY
	if MY != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
eO:
	MZ = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < MZ {
		goto eP
	}
	M0 = MZ + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = M0
	if M0 != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
eP:
	M1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < M1 {
		goto eQ
	}
	M2 = M1 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = M2
	if M2 != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
eQ:
	M3 = 0
	u2 = m.G1
	aJx = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[4])))
	M4 = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[309])))
	aJy = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[18])))
	y = Fn11751(m, M3, aJx, M4, M4, aJy, M3)
	a = m.M
	if y == 0 {
		A = 1
		B = 1566
		goto b
	}
	aJz = m.G1
	aJA = *(*int32)(unsafe.Add(a, uint32(aJz)+uint32(_consts[303])))
	od = Fn11756(m, aJA)
	a = m.M
	if od == 0 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aJB = m.G1
	aJC = *(*int32)(unsafe.Add(a, uint32(aJB)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJC
	iE = Fn11754(m, od, b+52, -2147483647)
	a = m.M
	M5 = *(*int32)(unsafe.Add(a, uint32(od)))
	if 1073741823 < M5 {
		goto eR
	}
	M6 = M5 + -1
	*(*int32)(unsafe.Add(a, uint32(od))) = M6
	if M6 != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, od)
	a = m.M
eR:
	if iE == 0 {
		goto ez
	}
	aJD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJE = m.G9
	aJF = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(aJF)+uint32(_consts[311])))
	if aJD != aJE {
		goto r0
	}
	aJG = m.Env.PyDict_SetItem(m, y, M7, iE)
	a = m.M
	M8 = aJG
r1:
	M9 = 0
	if M9 <= M8 {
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
	av = M9
	aw = bR
	ax = bR
	goto f
r0:
	aJH = m.Env.PyObject_SetItem(m, y, M7, iE)
	a = m.M
	M8 = aJH
	goto r1
r2:
	Na = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < Na {
		goto eS
	}
	Nb = Na + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = Nb
	if Nb != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
eS:
	Nc = 1569
	aJI = m.G1
	aJJ = *(*int32)(unsafe.Add(a, uint32(aJI)+uint32(_consts[303])))
	oe = Fn11756(m, aJJ)
	a = m.M
	if oe == 0 {
		qi = Nc
		qj = y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aJK = m.G1
	aJL = *(*int32)(unsafe.Add(a, uint32(aJK)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJL
	iF = Fn11754(m, oe, b+52, -2147483647)
	a = m.M
	Nd = *(*int32)(unsafe.Add(a, uint32(oe)))
	if 1073741823 < Nd {
		goto eT
	}
	Ne = Nd + -1
	*(*int32)(unsafe.Add(a, uint32(oe))) = Ne
	if Ne != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, oe)
	a = m.M
eT:
	if iF == 0 {
		jO = Nc
		goto s
	}
	aJM = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJN = m.G9
	aJO = m.G1
	Nf = *(*int32)(unsafe.Add(a, uint32(aJO)+uint32(_consts[313])))
	if aJM != aJN {
		goto r3
	}
	aJP = m.Env.PyDict_SetItem(m, y, Nf, iF)
	a = m.M
	Ng = aJP
r4:
	Nh = 0
	if Nh <= Ng {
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
	av = Nh
	aw = bS
	ax = bS
	goto f
s:
	a5 = jO
	a6 = 0
	a7 = y
	goto i
r3:
	aJQ = m.Env.PyObject_SetItem(m, y, Nf, iF)
	a = m.M
	Ng = aJQ
	goto r4
r5:
	Ni = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < Ni {
		goto eU
	}
	Nj = Ni + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = Nj
	if Nj != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
eU:
	Nk = 1571
	aJR = m.G1
	aJS = *(*int32)(unsafe.Add(a, uint32(aJR)+uint32(_consts[303])))
	of = Fn11756(m, aJS)
	a = m.M
	if of == 0 {
		qi = Nk
		qj = y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aJT = m.G1
	aJU = *(*int32)(unsafe.Add(a, uint32(aJT)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJU
	iG = Fn11754(m, of, b+52, -2147483647)
	a = m.M
	Nl = *(*int32)(unsafe.Add(a, uint32(of)))
	if 1073741823 < Nl {
		goto eV
	}
	Nm = Nl + -1
	*(*int32)(unsafe.Add(a, uint32(of))) = Nm
	if Nm != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, of)
	a = m.M
eV:
	if iG == 0 {
		jO = Nk
		goto s
	}
	aJV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJW = m.G9
	aJX = m.G1
	Nn = *(*int32)(unsafe.Add(a, uint32(aJX)+uint32(_consts[315])))
	if aJV != aJW {
		goto r6
	}
	aJY = m.Env.PyDict_SetItem(m, y, Nn, iG)
	a = m.M
	No = aJY
r7:
	Np = 0
	if Np <= No {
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
	av = Np
	aw = bT
	ax = bT
	goto f
r6:
	aJZ = m.Env.PyObject_SetItem(m, y, Nn, iG)
	a = m.M
	No = aJZ
	goto r7
r8:
	Nq = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < Nq {
		goto eW
	}
	Nr = Nq + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = Nr
	if Nr != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
eW:
	Ns = 1573
	aJ0 = m.G1
	aJ1 = *(*int32)(unsafe.Add(a, uint32(aJ0)+uint32(_consts[303])))
	og = Fn11756(m, aJ1)
	a = m.M
	if og == 0 {
		qi = Ns
		qj = y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aJ2 = m.G1
	aJ3 = *(*int32)(unsafe.Add(a, uint32(aJ2)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aJ3
	iH = Fn11754(m, og, b+52, -2147483647)
	a = m.M
	Nt = *(*int32)(unsafe.Add(a, uint32(og)))
	if 1073741823 < Nt {
		goto eX
	}
	Nu = Nt + -1
	*(*int32)(unsafe.Add(a, uint32(og))) = Nu
	if Nu != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, og)
	a = m.M
eX:
	if iH == 0 {
		jO = Ns
		goto s
	}
	aJ4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aJ5 = m.G9
	aJ6 = m.G1
	Nv = *(*int32)(unsafe.Add(a, uint32(aJ6)+uint32(_consts[317])))
	if aJ4 != aJ5 {
		goto r9
	}
	aJ7 = m.Env.PyDict_SetItem(m, y, Nv, iH)
	a = m.M
	Nw = aJ7
sa:
	Nx = 0
	if Nx <= Nw {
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
	av = Nx
	aw = bU
	ax = bU
	goto f
r9:
	aJ8 = m.Env.PyObject_SetItem(m, y, Nv, iH)
	a = m.M
	Nw = aJ8
	goto sa
sb:
	Ny = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < Ny {
		goto eY
	}
	Nz = Ny + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = Nz
	if Nz != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
eY:
	NA = 1578
	aJ9 = m.G1
	aKa = *(*int32)(unsafe.Add(a, uint32(aJ9)+uint32(_consts[303])))
	oh = Fn11756(m, aKa)
	a = m.M
	if oh == 0 {
		qi = NA
		qj = y
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKb = m.G1
	aKc = *(*int32)(unsafe.Add(a, uint32(aKb)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKc
	aL = Fn11754(m, oh, b+52, -2147483647)
	a = m.M
	NB = *(*int32)(unsafe.Add(a, uint32(oh)))
	if 1073741823 < NB {
		goto eZ
	}
	NC = NB + -1
	*(*int32)(unsafe.Add(a, uint32(oh))) = NC
	if NC != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, oh)
	a = m.M
eZ:
	if aL == 0 {
		jO = NA
		goto s
	}
	aKd = m.G1
	aKe = *(*int32)(unsafe.Add(a, uint32(aKd)+uint32(_consts[303])))
	oi = Fn11756(m, aKe)
	a = m.M
	if oi != 0 {
		goto sc
	}
	su = 0
	aiH = su
	aiI = su
	aiJ = su
	aiK = su
sd:
	e4 = 0
	ai = 1579
	aj = e4
	ak = aL
	al = e4
	am = y
	an = e4
	ao = aiH
	ap = e4
	aq = e4
	ar = e4
	as = e4
	at = aiI
	au = aiJ
	av = aiK
	aw = e4
	ax = e4
	goto f
sc:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKf = m.G1
	aKg = *(*int32)(unsafe.Add(a, uint32(aKf)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKg
	aQ = Fn11754(m, oi, b+52, -2147483647)
	a = m.M
	ND = *(*int32)(unsafe.Add(a, uint32(oi)))
	if 1073741823 < ND {
		goto e0
	}
	NE = ND + -1
	*(*int32)(unsafe.Add(a, uint32(oi))) = NE
	if NE != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, oi)
	a = m.M
e0:
	if aQ == 0 {
		sv = 0
		aiH = sv
		aiI = sv
		aiJ = sv
		aiK = sv
		goto sd
	}
	aKh = m.G1
	aKi = *(*int32)(unsafe.Add(a, uint32(aKh)+uint32(_consts[303])))
	oj = Fn11756(m, aKi)
	a = m.M
	if oj == 0 {
		goto e1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKj = m.G1
	aKk = *(*int32)(unsafe.Add(a, uint32(aKj)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKk
	aR = Fn11754(m, oj, b+52, -2147483647)
	a = m.M
	NF = *(*int32)(unsafe.Add(a, uint32(oj)))
	if 1073741823 < NF {
		goto e2
	}
	NG = NF + -1
	*(*int32)(unsafe.Add(a, uint32(oj))) = NG
	if NG != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, oj)
	a = m.M
e2:
	if aR == 0 {
		goto e1
	}
	NH = 1581
	aKl = m.G1
	aKm = *(*int32)(unsafe.Add(a, uint32(aKl)+uint32(_consts[303])))
	ok = Fn11756(m, aKm)
	a = m.M
	if ok != 0 {
		goto se
	}
	u3 = 0
	xh = NH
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
	aKn = m.G1
	aKo = *(*int32)(unsafe.Add(a, uint32(aKn)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKo
	a1 = Fn11754(m, ok, b+52, -2147483647)
	a = m.M
	NI = *(*int32)(unsafe.Add(a, uint32(ok)))
	if 1073741823 < NI {
		goto e3
	}
	NJ = NI + -1
	*(*int32)(unsafe.Add(a, uint32(ok))) = NJ
	if NJ != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, ok)
	a = m.M
e3:
	if a1 == 0 {
		aD = NH
		aE = aR
		aF = aL
		aG = aQ
		aH = 0
		aI = y
		goto g
	}
	aKp = m.G1
	aKq = *(*int32)(unsafe.Add(a, uint32(aKp)+uint32(_consts[303])))
	ol = Fn11756(m, aKq)
	a = m.M
	if ol == 0 {
		goto e4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKr = m.G1
	aKs = *(*int32)(unsafe.Add(a, uint32(aKr)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKs
	bd = Fn11754(m, ol, b+52, -2147483647)
	a = m.M
	NK = *(*int32)(unsafe.Add(a, uint32(ol)))
	if 1073741823 < NK {
		goto e5
	}
	NL = NK + -1
	*(*int32)(unsafe.Add(a, uint32(ol))) = NL
	if NL != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, ol)
	a = m.M
e5:
	if bd == 0 {
		goto e4
	}
	aKt = m.G1
	aKu = *(*int32)(unsafe.Add(a, uint32(aKt)+uint32(_consts[303])))
	om = Fn11756(m, aKu)
	a = m.M
	if om == 0 {
		goto e6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKv = m.G1
	aKw = *(*int32)(unsafe.Add(a, uint32(aKv)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKw
	bl = Fn11754(m, om, b+52, -2147483647)
	a = m.M
	NM = *(*int32)(unsafe.Add(a, uint32(om)))
	if 1073741823 < NM {
		goto e7
	}
	NN = NM + -1
	*(*int32)(unsafe.Add(a, uint32(om))) = NN
	if NN != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, om)
	a = m.M
e7:
	if bl == 0 {
		goto e6
	}
	aKx = m.G1
	aKy = *(*int32)(unsafe.Add(a, uint32(aKx)+uint32(_consts[303])))
	on = Fn11756(m, aKy)
	a = m.M
	if on == 0 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKz = m.G1
	aKA = *(*int32)(unsafe.Add(a, uint32(aKz)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKA
	bD = Fn11754(m, on, b+52, -2147483647)
	a = m.M
	NO = *(*int32)(unsafe.Add(a, uint32(on)))
	if 1073741823 < NO {
		goto e9
	}
	NP = NO + -1
	*(*int32)(unsafe.Add(a, uint32(on))) = NP
	if NP != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, on)
	a = m.M
e9:
	if bD == 0 {
		goto e8
	}
	aKB = m.G1
	aKC = *(*int32)(unsafe.Add(a, uint32(aKB)+uint32(_consts[303])))
	oo = Fn11756(m, aKC)
	a = m.M
	if oo == 0 {
		goto fa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKD = m.G1
	aKE = *(*int32)(unsafe.Add(a, uint32(aKD)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKE
	bV = Fn11754(m, oo, b+52, -2147483647)
	a = m.M
	NQ = *(*int32)(unsafe.Add(a, uint32(oo)))
	if 1073741823 < NQ {
		goto fb
	}
	NR = NQ + -1
	*(*int32)(unsafe.Add(a, uint32(oo))) = NR
	if NR != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, oo)
	a = m.M
fb:
	if bV == 0 {
		goto fa
	}
	aKF = m.G1
	aKG = *(*int32)(unsafe.Add(a, uint32(aKF)+uint32(_consts[303])))
	op = Fn11756(m, aKG)
	a = m.M
	if op == 0 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKH = m.G1
	aKI = *(*int32)(unsafe.Add(a, uint32(aKH)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKI
	cr = Fn11754(m, op, b+52, -2147483647)
	a = m.M
	NS = *(*int32)(unsafe.Add(a, uint32(op)))
	if 1073741823 < NS {
		goto fd
	}
	NT = NS + -1
	*(*int32)(unsafe.Add(a, uint32(op))) = NT
	if NT != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, op)
	a = m.M
fd:
	if cr == 0 {
		goto fc
	}
	aKJ = m.G1
	aKK = *(*int32)(unsafe.Add(a, uint32(aKJ)+uint32(_consts[303])))
	oq = Fn11756(m, aKK)
	a = m.M
	if oq == 0 {
		goto fe
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKL = m.G1
	aKM = *(*int32)(unsafe.Add(a, uint32(aKL)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKM
	cU = Fn11754(m, oq, b+52, -2147483647)
	a = m.M
	NU = *(*int32)(unsafe.Add(a, uint32(oq)))
	if 1073741823 < NU {
		goto ff
	}
	NV = NU + -1
	*(*int32)(unsafe.Add(a, uint32(oq))) = NV
	if NV != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, oq)
	a = m.M
ff:
	if cU == 0 {
		goto fe
	}
	aKN = m.G1
	aKO = *(*int32)(unsafe.Add(a, uint32(aKN)+uint32(_consts[303])))
	or = Fn11756(m, aKO)
	a = m.M
	if or == 0 {
		goto fg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKP = m.G1
	aKQ = *(*int32)(unsafe.Add(a, uint32(aKP)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKQ
	d1 = Fn11754(m, or, b+52, -2147483647)
	a = m.M
	NW = *(*int32)(unsafe.Add(a, uint32(or)))
	if 1073741823 < NW {
		goto fh
	}
	NX = NW + -1
	*(*int32)(unsafe.Add(a, uint32(or))) = NX
	if NX != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, or)
	a = m.M
fh:
	if d1 == 0 {
		goto fg
	}
	aKR = m.G1
	aKS = *(*int32)(unsafe.Add(a, uint32(aKR)+uint32(_consts[303])))
	os = Fn11756(m, aKS)
	a = m.M
	if os == 0 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKT = m.G1
	aKU = *(*int32)(unsafe.Add(a, uint32(aKT)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKU
	f7 = Fn11754(m, os, b+52, -2147483647)
	a = m.M
	NY = *(*int32)(unsafe.Add(a, uint32(os)))
	if 1073741823 < NY {
		goto fj
	}
	NZ = NY + -1
	*(*int32)(unsafe.Add(a, uint32(os))) = NZ
	if NZ != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, os)
	a = m.M
fj:
	if f7 == 0 {
		goto fi
	}
	aKV = m.G1
	aKW = *(*int32)(unsafe.Add(a, uint32(aKV)+uint32(_consts[303])))
	ot = Fn11756(m, aKW)
	a = m.M
	if ot == 0 {
		goto fk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aKX = m.G1
	aKY = *(*int32)(unsafe.Add(a, uint32(aKX)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aKY
	iI = Fn11754(m, ot, b+52, -2147483647)
	a = m.M
	N0 = *(*int32)(unsafe.Add(a, uint32(ot)))
	if 1073741823 < N0 {
		goto fl
	}
	N1 = N0 + -1
	*(*int32)(unsafe.Add(a, uint32(ot))) = N1
	if N1 != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, ot)
	a = m.M
fl:
	if iI == 0 {
		goto fk
	}
	aKZ = m.G1
	aK0 = *(*int32)(unsafe.Add(a, uint32(aKZ)+uint32(_consts[303])))
	ou = Fn11756(m, aK0)
	a = m.M
	if ou != 0 {
		goto sf
	}
	N4 = 0
sg:
	N5 = 0
	E = 1591
	z = aR
	F = a1
	G = aL
	H = aQ
	I = cr
	J = y
	K = bV
	L = N5
	N = bD
	O = bl
	P = bd
	Q = N4
	R = N5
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
	iJ = Fn11760(m, b+48, 14)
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
	aK1 = m.G1
	aK2 = *(*int32)(unsafe.Add(a, uint32(aK1)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK2
	lt = Fn11754(m, ou, b+52, -2147483647)
	a = m.M
	N2 = *(*int32)(unsafe.Add(a, uint32(ou)))
	if 1073741823 < N2 {
		goto fm
	}
	N3 = N2 + -1
	*(*int32)(unsafe.Add(a, uint32(ou))) = N3
	if N3 != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, ou)
	a = m.M
fm:
	if lt != 0 {
		goto sh
	}
	N4 = u4
	goto sg
si:
	N6 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < N6 {
		goto fn
	}
	N7 = N6 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = N7
	if N7 != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
fn:
	N8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < N8 {
		goto fo
	}
	N9 = N8 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = N9
	if N9 != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
fo:
	Oa = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < Oa {
		goto fp
	}
	Ob = Oa + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = Ob
	if Ob != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
fp:
	Oc = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < Oc {
		goto fq
	}
	Od = Oc + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = Od
	if Od != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
fq:
	Oe = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < Oe {
		goto fr
	}
	Of = Oe + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = Of
	if Of != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
fr:
	Og = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Og {
		goto fs
	}
	Oh = Og + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Oh
	if Oh != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
fs:
	Oi = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < Oi {
		goto ft
	}
	Oj = Oi + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = Oj
	if Oj != 0 {
		goto ft
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ft:
	Ok = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < Ok {
		goto fu
	}
	Ol = Ok + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = Ol
	if Ol != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
fu:
	Om = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < Om {
		goto fv
	}
	On = Om + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = On
	if On != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
fv:
	Oo = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < Oo {
		goto fw
	}
	Op = Oo + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = Op
	if Op != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
fw:
	Oq = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < Oq {
		goto fx
	}
	Or = Oq + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = Or
	if Or != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
fx:
	Os = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < Os {
		goto fy
	}
	Ot = Os + -1
	*(*int32)(unsafe.Add(a, uint32(f7))) = Ot
	if Ot != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, f7)
	a = m.M
fy:
	Ou = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < Ou {
		goto fz
	}
	Ov = Ou + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = Ov
	if Ov != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
fz:
	Ow = *(*int32)(unsafe.Add(a, uint32(lt)))
	if 1073741823 < Ow {
		goto fA
	}
	Ox = Ow + -1
	*(*int32)(unsafe.Add(a, uint32(lt))) = Ox
	if Ox != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, lt)
	a = m.M
fA:
	aK3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aK4 = m.G9
	aK5 = m.G1
	Oy = *(*int32)(unsafe.Add(a, uint32(aK5)+uint32(_consts[223])))
	if aK3 != aK4 {
		goto sj
	}
	aK6 = m.Env.PyDict_SetItem(m, y, Oy, iJ)
	a = m.M
	Oz = aK6
sk:
	OA = 0
	if OA <= Oz {
		goto sl
	}
	cs = 0
	e = 1577
	f = cs
	g = cs
	h = y
	i = cs
	j = iJ
	k = OA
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
	aK7 = m.Env.PyObject_SetItem(m, y, Oy, iJ)
	a = m.M
	Oz = aK7
	goto sk
sl:
	OB = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < OB {
		goto fB
	}
	OC = OB + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = OC
	if OC != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
fB:
	OD = 1595
	aK8 = m.G1
	aK9 = *(*int32)(unsafe.Add(a, uint32(aK8)+uint32(_consts[303])))
	ov = Fn11756(m, aK9)
	a = m.M
	if ov == 0 {
		jL = OD
		jM = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aLa = m.G1
	aLb = *(*int32)(unsafe.Add(a, uint32(aLa)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLb
	iK = Fn11754(m, ov, b+52, -2147483647)
	a = m.M
	OE = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < OE {
		goto fC
	}
	OF = OE + -1
	*(*int32)(unsafe.Add(a, uint32(ov))) = OF
	if OF != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, ov)
	a = m.M
fC:
	if iK == 0 {
		jO = OD
		goto s
	}
	aLc = m.G1
	aLd = *(*int32)(unsafe.Add(a, uint32(aLc)+uint32(_consts[303])))
	ow = Fn11756(m, aLd)
	a = m.M
	if ow == 0 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aLe = m.G1
	aLf = *(*int32)(unsafe.Add(a, uint32(aLe)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLf
	lu = Fn11754(m, ow, b+52, -2147483647)
	a = m.M
	OG = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < OG {
		goto fE
	}
	OH = OG + -1
	*(*int32)(unsafe.Add(a, uint32(ow))) = OH
	if OH != 0 {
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
	iL = Fn11760(m, b+48, 2)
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
	al4 = qe
	al5 = wU
	al6 = wU
	al7 = qf
	al8 = wU
	al9 = qg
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
	OI = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < OI {
		goto fF
	}
	OJ = OI + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = OJ
	if OJ != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
fF:
	OK = *(*int32)(unsafe.Add(a, uint32(lu)))
	if 1073741823 < OK {
		goto fG
	}
	OL = OK + -1
	*(*int32)(unsafe.Add(a, uint32(lu))) = OL
	if OL != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, lu)
	a = m.M
fG:
	aLg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aLh = m.G9
	aLi = m.G1
	OM = *(*int32)(unsafe.Add(a, uint32(aLi)+uint32(_consts[332])))
	if aLg != aLh {
		goto sn
	}
	aLj = m.Env.PyDict_SetItem(m, y, OM, iL)
	a = m.M
	ON = aLj
so:
	if 0 <= ON {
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
	aLk = m.Env.PyObject_SetItem(m, y, OM, iL)
	a = m.M
	ON = aLk
	goto so
sp:
	OO = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < OO {
		goto fH
	}
	OP = OO + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = OP
	if OP != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
fH:
	u5 = 1599
	aLl = m.G1
	aLm = *(*int32)(unsafe.Add(a, uint32(aLl)+uint32(_consts[303])))
	ox = Fn11756(m, aLm)
	a = m.M
	if ox == 0 {
		jL = u5
		jM = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aLn = m.G1
	aLo = *(*int32)(unsafe.Add(a, uint32(aLn)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLo
	iM = Fn11754(m, ox, b+52, -2147483647)
	a = m.M
	OQ = *(*int32)(unsafe.Add(a, uint32(ox)))
	if 1073741823 < OQ {
		goto fI
	}
	OR = OQ + -1
	*(*int32)(unsafe.Add(a, uint32(ox))) = OR
	if OR != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, ox)
	a = m.M
fI:
	if iM == 0 {
		jO = u5
		goto s
	}
	aLp = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aLq = m.G9
	aLr = m.G1
	OS = *(*int32)(unsafe.Add(a, uint32(aLr)+uint32(_consts[333])))
	if aLp != aLq {
		goto sq
	}
	aLs = m.Env.PyDict_SetItem(m, y, OS, iM)
	a = m.M
	OT = aLs
sr:
	if 0 <= OT {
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
	aLt = m.Env.PyObject_SetItem(m, y, OS, iM)
	a = m.M
	OT = aLt
	goto sr
ss:
	OU = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < OU {
		goto fJ
	}
	OV = OU + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = OV
	if OV != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
fJ:
	u6 = 1601
	aLu = m.G1
	aLv = *(*int32)(unsafe.Add(a, uint32(aLu)+uint32(_consts[252])))
	oy = Fn11756(m, aLv)
	a = m.M
	if oy == 0 {
		jL = u6
		jM = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aLw = m.G1
	aLx = *(*int32)(unsafe.Add(a, uint32(aLw)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aLx
	iN = Fn11754(m, oy, b+52, -2147483647)
	a = m.M
	OW = *(*int32)(unsafe.Add(a, uint32(oy)))
	if 1073741823 < OW {
		goto fK
	}
	OX = OW + -1
	*(*int32)(unsafe.Add(a, uint32(oy))) = OX
	if OX != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, oy)
	a = m.M
fK:
	if iN == 0 {
		jO = u6
		goto s
	}
	aLy = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aLz = m.G9
	aLA = m.G1
	OY = *(*int32)(unsafe.Add(a, uint32(aLA)+uint32(_consts[335])))
	if aLy != aLz {
		goto st
	}
	aLB = m.Env.PyDict_SetItem(m, y, OY, iN)
	a = m.M
	OZ = aLB
su:
	if 0 <= OZ {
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
	aLC = m.Env.PyObject_SetItem(m, y, OY, iN)
	a = m.M
	OZ = aLC
	goto su
sv:
	O0 = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < O0 {
		goto fL
	}
	O1 = O0 + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = O1
	if O1 != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
fL:
	O2 = m.G1
	aLD = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[4])))
	aLE = *(*int32)(unsafe.Add(a, uint32(O2)+uint32(_consts[309])))
	O3 = 1566
	aLF = m.G8
	iO = Fn11752(m, aLF, aLE, aLD, y)
	a = m.M
	if iO == 0 {
		jL = O3
		jM = y
		goto t
	}
	aLG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iO)
	a = m.M
	O4 = m.G1
	aLH = *(*int32)(unsafe.Add(a, uint32(O4)+uint32(_consts[1])))
	aLI = *(*int32)(unsafe.Add(a, uint32(O4)+uint32(_consts[309])))
	aLJ = m.Env.PyDict_SetItem(m, aLH, aLI, iO)
	a = m.M
	if !(0 <= aLJ) {
		d4 = 0
		j3 = O3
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
	O5 = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < O5 {
		goto fM
	}
	O6 = O5 + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = O6
	if O6 != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
fM:
	O7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O7 {
		goto fN
	}
	O8 = O7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = O8
	if O8 != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
fN:
	aLK = m.G1
	aLL = *(*int32)(unsafe.Add(a, uint32(aLK)+uint32(_consts[309])))
	f8 = Fn11756(m, aLL)
	a = m.M
	if f8 == 0 {
		A = 1
		B = 1604
		goto b
	}
	O9 = 1604
	aLM = m.G1
	aLN = *(*int32)(unsafe.Add(a, uint32(aLM)+uint32(_consts[252])))
	f9 = Fn11756(m, aLN)
	a = m.M
	if f9 == 0 {
		jL = O9
		jM = f8
		goto t
	}
	aLO = m.G1
	Pa = *(*int32)(unsafe.Add(a, uint32(aLO)+uint32(_consts[224])))
	aLP = *(*int32)(unsafe.Add(a, uint32(f9)+4))
	Pb = *(*int32)(unsafe.Add(a, uint32(aLP)+76))
	if Pb == 0 {
		goto sw
	}
	aLQ = m.T0[Pb].(func(*base.Module, int32, int32, int32) int32)(m, f9, Pa, f8)
	a = m.M
	Pc = aLQ
sx:
	if 0 <= Pc {
		goto sy
	}
	d5 = 0
	j3 = O9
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
	aLR = m.Env.PyObject_SetAttr(m, f9, Pa, f8)
	a = m.M
	Pc = aLR
	goto sx
sy:
	Pd = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < Pd {
		goto fO
	}
	Pe = Pd + -1
	*(*int32)(unsafe.Add(a, uint32(f8))) = Pe
	if Pe != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, f8)
	a = m.M
fO:
	Pf = *(*int32)(unsafe.Add(a, uint32(f9)))
	if 1073741823 < Pf {
		goto fP
	}
	Pg = Pf + -1
	*(*int32)(unsafe.Add(a, uint32(f9))) = Pg
	if Pg != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, f9)
	a = m.M
fP:
	aLS = m.G1
	aLT = *(*int32)(unsafe.Add(a, uint32(aLS)+uint32(_consts[309])))
	ga = Fn11756(m, aLT)
	a = m.M
	if ga == 0 {
		A = 1
		B = 1605
		goto b
	}
	aLU = m.G1
	aLV = *(*int32)(unsafe.Add(a, uint32(aLU)+uint32(_consts[303])))
	gb = Fn11756(m, aLV)
	a = m.M
	if gb != 0 {
		goto sz
	}
	bH = 1605
	bI = 0
	bJ = ga
k:
	aam = bH
	aan = bI
	aao = 0
	aap = bJ
sA:
	aaq = 0
	g7 = aam
	g8 = aan
	g9 = aaq
	ha = aaq
	hb = aao
	hc = aap
	goto A
fQ:
	wT = 0
	j3 = aiy
	j4 = aiz
	j5 = aiA
	j6 = aiB
	j7 = aiC
	j8 = aiD
	j9 = aiE
	ka = aiF
	kb = wT
	kc = aiG
	kd = wT
	ke = wT
	goto p
fR:
	aiy = aiq
	aiz = air
	aiA = ais
	aiB = ait
	aiC = aiu
	aiD = aiv
	aiE = aiw
	aiF = 0
	aiG = aix
	goto fQ
fS:
	aiq = aij
	air = aik
	ais = ail
	ait = aim
	aiu = 0
	aiv = ain
	aiw = aio
	aix = aip
	goto fR
fT:
	wS = 0
	aij = aif
	aik = wS
	ail = wS
	aim = aig
	ain = wS
	aio = aih
	aip = aii
	goto fS
fU:
	aie = 0
	e = 1619
	f = ah3
	g = ah4
	h = w
	i = ah5
	j = aie
	k = ah6
	l = ah7
	n = ah8
	o = ah9
	p = aie
	q = aia
	r = aib
	s = aic
	t = aid
	goto a
ac:
	ah3 = wI
	ah4 = wJ
	ah5 = wK
	ah6 = wL
	ah7 = wM
	ah8 = wN
	ah9 = wO
	aia = 0
	aib = wP
	aic = wQ
	aid = wR
	goto fU
fV:
	wH = 0
	e = 1622
	f = ahT
	g = ahU
	h = w
	i = ahV
	j = wH
	k = ahW
	l = ahX
	n = ahY
	o = ahZ
	p = wH
	q = wH
	r = ah0
	s = ah1
	t = ah2
	goto a
fW:
	ahS = 0
	e = 1628
	f = ahH
	g = ahI
	h = w
	i = ahJ
	j = ahS
	k = ahK
	l = ahL
	n = ahM
	o = ahN
	p = ahS
	q = ahO
	r = ahP
	s = ahQ
	t = ahR
	goto a
fX:
	ahH = ahx
	ahI = ahy
	ahJ = ahz
	ahK = ahA
	ahL = ahB
	ahM = ahC
	ahN = ahD
	ahO = 0
	ahP = ahE
	ahQ = ahF
	ahR = ahG
	goto fW
fY:
	ahw = 0
	e = 1648
	f = ahl
	g = ahm
	h = w
	i = ahn
	j = ahw
	k = aho
	l = ahp
	n = ahq
	o = ahr
	p = ahw
	q = ahs
	r = aht
	s = ahu
	t = ahv
	goto a
fZ:
	ahl = ahb
	ahm = ahc
	ahn = ahd
	aho = ahe
	ahp = ahf
	ahq = ahg
	ahr = ahh
	ahs = 0
	aht = ahi
	ahu = ahj
	ahv = ahk
	goto fY
f0:
	aha = 0
	e = 1761
	f = agZ
	g = ag0
	h = w
	i = ag1
	j = aha
	k = ag2
	l = ag3
	n = ag4
	o = ag5
	p = aha
	q = ag6
	r = ag7
	s = ag8
	t = ag9
	goto a
f1:
	agZ = agP
	ag0 = agQ
	ag1 = agR
	ag2 = agS
	ag3 = agT
	ag4 = agU
	ag5 = agV
	ag6 = 0
	ag7 = agW
	ag8 = agX
	ag9 = agY
	goto f0
f2:
	agO = 0
	e = 1787
	f = agD
	g = agE
	h = w
	i = agF
	j = agO
	k = agG
	l = agH
	n = agI
	o = agJ
	p = agO
	q = agK
	r = agL
	s = agM
	t = agN
	goto a
f3:
	agD = agt
	agE = agu
	agF = agv
	agG = agw
	agH = agx
	agI = agy
	agJ = agz
	agK = 0
	agL = agA
	agM = agB
	agN = agC
	goto f2
f4:
	ags = 0
	e = 1835
	f = agh
	g = agi
	h = w
	i = agj
	j = ags
	k = agk
	l = agl
	n = agm
	o = agn
	p = ags
	q = ago
	r = agp
	s = agq
	t = agr
	goto a
f5:
	agh = af7
	agi = af8
	agj = af9
	agk = aga
	agl = agb
	agm = agc
	agn = agd
	ago = 0
	agp = age
	agq = agf
	agr = agg
	goto f4
f6:
	af6 = 0
	e = 1861
	f = afV
	g = afW
	h = w
	i = afX
	j = af6
	k = afY
	l = afZ
	n = af0
	o = af1
	p = af6
	q = af2
	r = af3
	s = af4
	t = af5
	goto a
f7:
	afU = 0
	e = 1886
	f = afJ
	g = afK
	h = w
	i = afL
	j = afU
	k = afM
	l = afN
	n = afO
	o = afP
	p = afU
	q = afQ
	r = afR
	s = afS
	t = afT
	goto a
f8:
	afI = 0
	e = 1895
	f = afx
	g = afy
	h = w
	i = afz
	j = afI
	k = afA
	l = afB
	n = afC
	o = afD
	p = afI
	q = afE
	r = afF
	s = afG
	t = afH
	goto a
f9:
	cE = 0
	afx = cE
	afy = cE
	afz = cE
	afA = cE
	afB = cE
	afC = cE
	afD = cE
	afE = cE
	afF = cE
	afG = cE
	afH = cE
	goto f8
ga:
	e = 1915
	f = afk
	g = afl
	h = afm
	i = afn
	j = 0
	k = afo
	l = afp
	n = afq
	o = afr
	p = afs
	q = aft
	r = afu
	s = afv
	t = afw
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
	wC = afi
	wD = wB
	wE = wB
	wF = wB
	wG = afj
	goto ad
gc:
	e = 1921
	f = ae8
	g = ae9
	h = ac
	i = afa
	j = af
	k = afb
	l = afc
	n = afd
	o = afe
	p = aff
	q = ae
	r = d
	s = afg
	t = afh
	goto a
gd:
	e = 1961
	f = aeY
	g = aeZ
	h = ac
	i = ae0
	j = af
	k = ae1
	l = ae2
	n = ae3
	o = ae4
	p = ae5
	q = ae
	r = d
	s = ae6
	t = ae7
	goto a
ge:
	e = 1969
	f = aeO
	g = aeP
	h = ac
	i = aeQ
	j = af
	k = aeR
	l = aeS
	n = aeT
	o = aeU
	p = aeV
	q = ae
	r = d
	s = aeW
	t = aeX
	goto a
gf:
	e = 1980
	f = aeE
	g = aeF
	h = ac
	i = aeG
	j = af
	k = aeH
	l = aeI
	n = aeJ
	o = aeK
	p = aeL
	q = ae
	r = d
	s = aeM
	t = aeN
	goto a
gg:
	e = 1998
	f = aeu
	g = aev
	h = ac
	i = aew
	j = af
	k = aex
	l = aey
	n = aez
	o = aeA
	p = aeB
	q = ae
	r = d
	s = aeC
	t = aeD
	goto a
gh:
	e = 2006
	f = aek
	g = ael
	h = ac
	i = aem
	j = af
	k = aen
	l = aeo
	n = aep
	o = aeq
	p = aer
	q = ae
	r = d
	s = aes
	t = aet
	goto a
gi:
	e = 2009
	f = aea
	g = aeb
	h = ac
	i = aec
	j = af
	k = aed
	l = aee
	n = aef
	o = aeg
	p = aeh
	q = ae
	r = d
	s = aei
	t = aej
	goto a
gj:
	e = 2017
	f = ad0
	g = ad1
	h = ac
	i = ad2
	j = af
	k = ad3
	l = ad4
	n = ad5
	o = ad6
	p = ad7
	q = ae
	r = d
	s = ad8
	t = ad9
	goto a
gk:
	e = 2020
	f = adQ
	g = adR
	h = ac
	i = adS
	j = af
	k = adT
	l = adU
	n = adV
	o = adW
	p = adX
	q = ae
	r = d
	s = adY
	t = adZ
	goto a
gl:
	dO = 0
	adQ = dO
	adR = dO
	adS = dO
	adT = dO
	adU = dO
	adV = dO
	adW = dO
	adX = dO
	adY = dO
	adZ = dO
	goto gk
gm:
	e = 2032
	f = adG
	g = adH
	h = ac
	i = adI
	j = af
	k = adJ
	l = adK
	n = adL
	o = adM
	p = adN
	q = ae
	r = d
	s = adO
	t = adP
	goto a
gn:
	dN = 0
	adG = dN
	adH = dN
	adI = dN
	adJ = dN
	adK = dN
	adL = dN
	adM = dN
	adN = dN
	adO = dN
	adP = dN
	goto gm
gp:
	e = 2037
	f = adw
	g = adx
	h = ac
	i = ady
	j = af
	k = adz
	l = adA
	n = adB
	o = adC
	p = adD
	q = ae
	r = d
	s = adE
	t = adF
	goto a
gq:
	dM = 0
	adw = dM
	adx = dM
	ady = dM
	adz = dM
	adA = dM
	adB = dM
	adC = dM
	adD = dM
	adE = dM
	adF = dM
	goto gp
gr:
	e = 2051
	f = adm
	g = adn
	h = ac
	i = ado
	j = af
	k = adp
	l = adq
	n = adr
	o = ads
	p = adt
	q = ae
	r = d
	s = adu
	t = adv
	goto a
gs:
	dL = 0
	adm = dL
	adn = dL
	ado = dL
	adp = dL
	adq = dL
	adr = dL
	ads = dL
	adt = dL
	adu = dL
	adv = dL
	goto gr
gt:
	e = 2065
	f = adc
	g = add
	h = ac
	i = ade
	j = af
	k = adf
	l = adg
	n = adh
	o = adi
	p = adj
	q = ae
	r = d
	s = adk
	t = adl
	goto a
gu:
	dK = 0
	adc = dK
	add = dK
	ade = dK
	adf = dK
	adg = dK
	adh = dK
	adi = dK
	adj = dK
	adk = dK
	adl = dK
	goto gt
gv:
	e = 2078
	f = ac2
	g = ac3
	h = ac
	i = ac4
	j = af
	k = ac5
	l = ac6
	n = ac7
	o = ac8
	p = ac9
	q = ae
	r = d
	s = ada
	t = adb
	goto a
gw:
	dJ = 0
	ac2 = dJ
	ac3 = dJ
	ac4 = dJ
	ac5 = dJ
	ac6 = dJ
	ac7 = dJ
	ac8 = dJ
	ac9 = dJ
	ada = dJ
	adb = dJ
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
	f = acS
	g = acT
	h = ac
	i = acU
	j = af
	k = acV
	l = acW
	n = acX
	o = acY
	p = acZ
	q = ae
	r = d
	s = ac0
	t = ac1
	goto a
gz:
	qd = 0
	acS = acN
	acT = acO
	acU = acP
	acV = acQ
	acW = acR
	acX = qd
	acY = qd
	acZ = qd
	ac0 = qd
	ac1 = qd
	goto gy
gA:
	e = 2117
	f = acD
	g = acE
	h = ac
	i = acF
	j = af
	k = acG
	l = acH
	n = acI
	o = acJ
	p = acK
	q = ae
	r = d
	s = acL
	t = acM
	goto a
gB:
	dI = 0
	acD = dI
	acE = dI
	acF = dI
	acG = dI
	acH = dI
	acI = dI
	acJ = dI
	acK = dI
	acL = dI
	acM = dI
	goto gA
gC:
	e = 2137
	f = act
	g = acu
	h = ac
	i = acv
	j = af
	k = acw
	l = acx
	n = acy
	o = acz
	p = acA
	q = ae
	r = d
	s = acB
	t = acC
	goto a
gD:
	dH = 0
	act = dH
	acu = dH
	acv = dH
	acw = dH
	acx = dH
	acy = dH
	acz = dH
	acA = dH
	acB = dH
	acC = dH
	goto gC
gE:
	e = 2151
	f = acj
	g = ack
	h = ac
	i = acl
	j = af
	k = acm
	l = acn
	n = aco
	o = acp
	p = acq
	q = ae
	r = d
	s = acr
	t = acs
	goto a
gF:
	dG = 0
	acj = dG
	ack = dG
	acl = dG
	acm = dG
	acn = dG
	aco = dG
	acp = dG
	acq = dG
	acr = dG
	acs = dG
	goto gE
gG:
	e = 2165
	f = ab9
	g = aca
	h = ac
	i = acb
	j = af
	k = acc
	l = acd
	n = ace
	o = acf
	p = acg
	q = ae
	r = d
	s = ach
	t = aci
	goto a
gH:
	dF = 0
	ab9 = dF
	aca = dF
	acb = dF
	acc = dF
	acd = dF
	ace = dF
	acf = dF
	acg = dF
	ach = dF
	aci = dF
	goto gG
gI:
	e = 2178
	f = abZ
	g = ab0
	h = ac
	i = ab1
	j = af
	k = ab2
	l = ab3
	n = ab4
	o = ab5
	p = ab6
	q = ae
	r = d
	s = ab7
	t = ab8
	goto a
gJ:
	dE = 0
	abZ = dE
	ab0 = dE
	ab1 = dE
	ab2 = dE
	ab3 = dE
	ab4 = dE
	ab5 = dE
	ab6 = dE
	ab7 = dE
	ab8 = dE
	goto gI
gK:
	e = 2193
	f = abP
	g = abQ
	h = ac
	i = abR
	j = af
	k = abS
	l = abT
	n = abU
	o = abV
	p = abW
	q = ae
	r = d
	s = abX
	t = abY
	goto a
gL:
	dD = 0
	abP = dD
	abQ = dD
	abR = dD
	abS = dD
	abT = dD
	abU = dD
	abV = dD
	abW = dD
	abX = dD
	abY = dD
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
	wo = abK
	wp = abL
	wq = ag
	wr = abM
	ws = abN
	wt = abO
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
	f = abB
	g = abC
	h = ag
	i = abD
	j = 0
	k = abE
	l = abF
	n = abG
	o = abH
	p = v
	q = ah
	r = ad
	s = abI
	t = abJ
	goto a
gO:
	sP = 0
	abB = abw
	abC = abx
	abD = aby
	abE = abz
	abF = abA
	abG = sP
	abH = sP
	abI = sP
	abJ = sP
	goto gN
gP:
	qb = 0
	e = 2252
	f = abr
	g = abs
	h = ag
	i = abt
	j = qb
	k = abu
	l = abv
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
	f = abm
	g = abn
	h = ag
	i = abo
	j = qa
	k = abp
	l = abq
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
	abm = p9
	abn = p9
	abo = p9
	abp = p9
	abq = p9
	goto gQ
gS:
	p8 = 0
	e = 2258
	f = abh
	g = abi
	h = ag
	i = abj
	j = p8
	k = abk
	l = abl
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
	abh = p7
	abi = p7
	abj = p7
	abk = p7
	abl = p7
	goto gS
gU:
	p6 = 0
	e = 2263
	f = abc
	g = abd
	h = ag
	i = abe
	j = p6
	k = abf
	l = abg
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
	abc = p5
	abd = p5
	abe = p5
	abf = p5
	abg = p5
	goto gU
gW:
	p4 = 0
	e = 2268
	f = aa7
	g = aa8
	h = ag
	i = aa9
	j = p4
	k = aba
	l = abb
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
	aa7 = p3
	aa8 = p3
	aa9 = p3
	aba = p3
	abb = p3
	goto gW
gY:
	p2 = 0
	e = 2273
	f = aa2
	g = aa3
	h = ag
	i = aa4
	j = p2
	k = aa5
	l = aa6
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
	aa2 = p1
	aa3 = p1
	aa4 = p1
	aa5 = p1
	aa6 = p1
	goto gY
g0:
	p0 = 0
	e = 2277
	f = aaX
	g = aaY
	h = ag
	i = aaZ
	j = p0
	k = aa0
	l = aa1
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
	aaX = pZ
	aaY = pZ
	aaZ = pZ
	aa0 = pZ
	aa1 = pZ
	goto g0
af:
	aaW = 0
	e = wc
	f = wd
	g = we
	h = wf
	i = wg
	j = aaW
	k = wh
	l = wi
	n = wj
	o = wk
	p = bf
	q = aaW
	r = wl
	s = wm
	t = wn
	goto a
g2:
	e = 2298
	f = aaM
	g = aaN
	h = bg
	i = aA
	j = 0
	k = aaO
	l = aaP
	n = aaQ
	o = aaR
	p = aaS
	q = aaT
	r = aS
	s = aaU
	t = aaV
	goto a
g3:
	e = 2346
	f = aaC
	g = aaD
	h = bg
	i = aA
	j = 0
	k = aaE
	l = aaF
	n = aaG
	o = aaH
	p = aaI
	q = aaJ
	r = aS
	s = aaK
	t = aaL
	goto a
g4:
	e = 2358
	f = aas
	g = aat
	h = bg
	i = aA
	j = 0
	k = aau
	l = aav
	n = aaw
	o = aax
	p = aay
	q = aaz
	r = aS
	s = aaA
	t = aaB
	goto a
g5:
	dC = 0
	aas = dC
	aat = dC
	aau = dC
	aav = dC
	aaw = dC
	aax = dC
	aay = dC
	aaz = dC
	aaA = dC
	aaB = dC
	goto g4
g6:
	wb = 0
	g7 = 2376
	g8 = aar
	g9 = wb
	ha = wb
	hb = wb
	hc = x
	goto A
ag:
	sO = 0
	aiq = v8
	air = sO
	ais = sO
	ait = v9
	aiu = wa
	aiv = sO
	aiw = sO
	aix = x
	goto fR
sz:
	aLW = m.G1
	Ph = *(*int32)(unsafe.Add(a, uint32(aLW)+uint32(_consts[224])))
	aLX = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	Pi = *(*int32)(unsafe.Add(a, uint32(aLX)+76))
	if Pi == 0 {
		goto sB
	}
	aLY = m.T0[Pi].(func(*base.Module, int32, int32, int32) int32)(m, gb, Ph, ga)
	a = m.M
	Pj = aLY
sC:
	Pk = 0
	if Pk <= Pj {
		goto sD
	}
	aif = 1605
	aig = gb
	aih = Pk
	aii = ga
	goto fT
sB:
	aLZ = m.Env.PyObject_SetAttr(m, gb, Ph, ga)
	a = m.M
	Pj = aLZ
	goto sC
sD:
	Pl = *(*int32)(unsafe.Add(a, uint32(ga)))
	if 1073741823 < Pl {
		goto g7
	}
	Pm = Pl + -1
	*(*int32)(unsafe.Add(a, uint32(ga))) = Pm
	if Pm != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, ga)
	a = m.M
g7:
	Pn = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < Pn {
		goto g8
	}
	Po = Pn + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = Po
	if Po != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
g8:
	sw = m.G1
	aL0 = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[4])))
	Pp = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[336])))
	aL1 = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[18])))
	aL2 = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[337])))
	w = Fn11751(m, 0, aL0, Pp, Pp, aL1, aL2)
	a = m.M
	if w == 0 {
		A = 1
		B = 1608
		goto b
	}
	aL3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aL4 = m.G9
	Pq = m.G1
	Pr = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[4])))
	Ps = *(*int32)(unsafe.Add(a, uint32(Pq)+uint32(_consts[49])))
	if aL3 != aL4 {
		goto sE
	}
	aL5 = m.Env.PyDict_SetItem(m, w, Ps, Pr)
	a = m.M
	Pt = aL5
sF:
	Pu = 0
	if Pu <= Pt {
		goto sG
	}
	qe = 1617
	qf = w
	qg = Pu
	goto B
sE:
	aL6 = m.Env.PyObject_SetItem(m, w, Ps, Pr)
	a = m.M
	Pt = aL6
	goto sF
sG:
	aL7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aL8 = m.G9
	Pv = m.G1
	Pw = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[338])))
	Px = *(*int32)(unsafe.Add(a, uint32(Pv)+uint32(_consts[228])))
	if aL7 != aL8 {
		goto sH
	}
	aL9 = m.Env.PyDict_SetItem(m, w, Px, Pw)
	a = m.M
	Py = aL9
sI:
	sx = 0
	if sx <= Py {
		goto sJ
	}
	qe = 1618
	qf = w
	qg = sx
	goto B
sH:
	aMa = m.Env.PyObject_SetItem(m, w, Px, Pw)
	a = m.M
	Py = aMa
	goto sI
sJ:
	aMb = m.G1
	aMc = *(*int32)(unsafe.Add(a, uint32(aMb)+uint32(_consts[15])))
	lv = Fn11756(m, aMc)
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
	aMd = m.G1
	aMe = *(*int32)(unsafe.Add(a, uint32(aMd)+uint32(_consts[229])))
	lw = Fn11758(m, aMe, lv)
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
	Pz = *(*int32)(unsafe.Add(a, uint32(lv)))
	if 1073741823 < Pz {
		goto g9
	}
	PA = Pz + -1
	*(*int32)(unsafe.Add(a, uint32(lv))) = PA
	if PA != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, lv)
	a = m.M
g9:
	aMf = m.G1
	aMg = *(*int32)(unsafe.Add(a, uint32(aMf)+uint32(_consts[230])))
	iP = Fn11759(m, lw, aMg, 0)
	a = m.M
	if iP == 0 {
		cV = 0
		ah3 = cV
		ah4 = cV
		ah5 = cV
		ah6 = cV
		ah7 = cV
		ah8 = cV
		ah9 = cV
		aia = lw
		aib = cV
		aic = cV
		aid = cV
		goto fU
	}
	PB = *(*int32)(unsafe.Add(a, uint32(lw)))
	if 1073741823 < PB {
		goto ha
	}
	PC = PB + -1
	*(*int32)(unsafe.Add(a, uint32(lw))) = PC
	if PC != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, lw)
	a = m.M
ha:
	aMh = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aMi = m.G9
	aMj = m.G1
	PD = *(*int32)(unsafe.Add(a, uint32(aMj)+uint32(_consts[231])))
	if aMh != aMi {
		goto sK
	}
	aMk = m.Env.PyDict_SetItem(m, w, PD, iP)
	a = m.M
	PE = aMk
sL:
	if 0 <= PE {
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
	aMl = m.Env.PyObject_SetItem(m, w, PD, iP)
	a = m.M
	PE = aMl
	goto sL
sM:
	PF = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < PF {
		goto hb
	}
	PG = PF + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = PG
	if PG != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
hb:
	aMm = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aMn = m.G9
	PH = m.G1
	PI = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[339])))
	PJ = *(*int32)(unsafe.Add(a, uint32(PH)+uint32(_consts[340])))
	if aMm != aMn {
		goto sN
	}
	aMo = m.Env.PyDict_SetItem(m, w, PJ, PI)
	a = m.M
	PK = aMo
sO:
	PL = 0
	if PL <= PK {
		goto sP
	}
	qe = 1620
	qf = w
	qg = PL
	goto B
sN:
	aMp = m.Env.PyObject_SetItem(m, w, PJ, PI)
	a = m.M
	PK = aMp
	goto sO
sP:
	aMq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aMr = m.G9
	PM = m.G1
	PN = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[341])))
	PO = *(*int32)(unsafe.Add(a, uint32(PM)+uint32(_consts[342])))
	if aMq != aMr {
		goto sQ
	}
	aMs = m.Env.PyDict_SetItem(m, w, PO, PN)
	a = m.M
	PP = aMs
sR:
	u7 = 0
	if u7 <= PP {
		goto sS
	}
	qe = 1621
	qf = w
	qg = u7
	goto B
sQ:
	aMt = m.Env.PyObject_SetItem(m, w, PO, PN)
	a = m.M
	PP = aMt
	goto sR
sS:
	aMu = m.G1
	aMv = *(*int32)(unsafe.Add(a, uint32(aMu)+uint32(_consts[15])))
	iQ = Fn11756(m, aMv)
	a = m.M
	if iQ == 0 {
		d8 = 0
		ahT = d8
		ahU = d8
		ahV = d8
		ahW = d8
		ahX = u7
		ahY = d8
		ahZ = d8
		ah0 = d8
		ah1 = d8
		ah2 = d8
		goto fV
	}
	aMw = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aMx = m.G9
	aMy = m.G1
	PQ = *(*int32)(unsafe.Add(a, uint32(aMy)+uint32(_consts[232])))
	if aMw != aMx {
		goto sT
	}
	aMz = m.Env.PyDict_SetItem(m, w, PQ, iQ)
	a = m.M
	PR = aMz
sU:
	if 0 <= PR {
		goto sV
	}
	d9 = 0
	ahT = d9
	ahU = d9
	ahV = d9
	ahW = d9
	ahX = d9
	ahY = d9
	ahZ = d9
	ah0 = iQ
	ah1 = d9
	ah2 = d9
	goto fV
sT:
	aMA = m.Env.PyObject_SetItem(m, w, PQ, iQ)
	a = m.M
	PR = aMA
	goto sU
sV:
	PS = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < PS {
		goto hc
	}
	PT = PS + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = PT
	if PT != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
hc:
	PU = 1626
	iR = m.Env.PyDict_New(m)
	a = m.M
	if iR == 0 {
		jL = PU
		jM = w
		goto t
	}
	aMB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aMC = m.G9
	aMD = m.G1
	PV = *(*int32)(unsafe.Add(a, uint32(aMD)+uint32(_consts[233])))
	if aMB != aMC {
		goto sW
	}
	aME = m.Env.PyDict_SetItem(m, w, PV, iR)
	a = m.M
	PW = aME
sX:
	if 0 <= PW {
		goto sY
	}
	ea = 0
	j3 = PU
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
	aMF = m.Env.PyObject_SetItem(m, w, PV, iR)
	a = m.M
	PW = aMF
	goto sX
sY:
	PX = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < PX {
		goto hd
	}
	PY = PX + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = PY
	if PY != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
hd:
	oz = m.G1
	aMG = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[343])))
	aMH = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[18])))
	aMI = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[1])))
	aMJ = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[344])))
	iS = Fn11753(m, oz+893008, 2, aMG, 0, aMH, aMI, aMJ)
	a = m.M
	if iS == 0 {
		cW = 0
		ahx = cW
		ahy = cW
		ahz = cW
		ahA = cW
		ahB = cW
		ahC = cW
		ahD = cW
		ahE = cW
		ahF = cW
		ahG = cW
		goto fX
	}
	aMK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iS)
	a = m.M
	iT = Fn11755(m, iS)
	a = m.M
	if iT == 0 {
		eb = 0
		ahx = eb
		ahy = eb
		ahz = eb
		ahA = eb
		ahB = eb
		ahC = eb
		ahD = eb
		ahE = iS
		ahF = eb
		ahG = eb
		goto fX
	}
	PZ = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < PZ {
		goto he
	}
	P0 = PZ + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = P0
	if P0 != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
he:
	aML = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aMM = m.G9
	aMN = m.G1
	P1 = *(*int32)(unsafe.Add(a, uint32(aMN)+uint32(_consts[239])))
	if aML != aMM {
		goto sZ
	}
	aMO = m.Env.PyDict_SetItem(m, w, P1, iT)
	a = m.M
	P2 = aMO
s0:
	if 0 <= P2 {
		goto s1
	}
	cX = 0
	ahH = cX
	ahI = cX
	ahJ = cX
	ahK = cX
	ahL = cX
	ahM = cX
	ahN = cX
	ahO = iT
	ahP = cX
	ahQ = cX
	ahR = cX
	goto fW
sZ:
	aMP = m.Env.PyObject_SetItem(m, w, P1, iT)
	a = m.M
	P2 = aMP
	goto s0
s1:
	P3 = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < P3 {
		goto hf
	}
	P4 = P3 + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = P4
	if P4 != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
hf:
	oA = m.G1
	aMQ = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[345])))
	aMR = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[18])))
	aMS = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[1])))
	aMT = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[346])))
	iU = Fn11753(m, oA+893024, 2, aMQ, 0, aMR, aMS, aMT)
	a = m.M
	if iU == 0 {
		cY = 0
		ahb = cY
		ahc = cY
		ahd = cY
		ahe = cY
		ahf = cY
		ahg = cY
		ahh = cY
		ahi = cY
		ahj = cY
		ahk = cY
		goto fZ
	}
	aMU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iU)
	a = m.M
	iV = Fn11755(m, iU)
	a = m.M
	if iV == 0 {
		cZ = 0
		ahl = cZ
		ahm = cZ
		ahn = cZ
		aho = cZ
		ahp = cZ
		ahq = cZ
		ahr = cZ
		ahs = iU
		aht = cZ
		ahu = cZ
		ahv = cZ
		goto fY
	}
	P5 = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < P5 {
		goto hg
	}
	P6 = P5 + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = P6
	if P6 != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
hg:
	aMV = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aMW = m.G9
	aMX = m.G1
	P7 = *(*int32)(unsafe.Add(a, uint32(aMX)+uint32(_consts[242])))
	if aMV != aMW {
		goto s2
	}
	aMY = m.Env.PyDict_SetItem(m, w, P7, iV)
	a = m.M
	P8 = aMY
s3:
	if 0 <= P8 {
		goto s4
	}
	ec = 0
	ahb = ec
	ahc = ec
	ahd = ec
	ahe = ec
	ahf = ec
	ahg = ec
	ahh = ec
	ahi = iV
	ahj = ec
	ahk = ec
	goto fZ
s2:
	aMZ = m.Env.PyObject_SetItem(m, w, P7, iV)
	a = m.M
	P8 = aMZ
	goto s3
s4:
	P9 = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < P9 {
		goto hh
	}
	Qa = P9 + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = Qa
	if Qa != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
hh:
	oB = m.G1
	aM0 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[347])))
	aM1 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[18])))
	aM2 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[1])))
	aM3 = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[348])))
	iW = Fn11753(m, oB+893040, 2, aM0, 0, aM1, aM2, aM3)
	a = m.M
	if iW == 0 {
		c0 = 0
		agP = c0
		agQ = c0
		agR = c0
		agS = c0
		agT = c0
		agU = c0
		agV = c0
		agW = c0
		agX = c0
		agY = c0
		goto f1
	}
	aM4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iW)
	a = m.M
	iX = Fn11755(m, iW)
	a = m.M
	if iX == 0 {
		ed = 0
		agP = ed
		agQ = ed
		agR = ed
		agS = ed
		agT = ed
		agU = ed
		agV = ed
		agW = iW
		agX = ed
		agY = ed
		goto f1
	}
	Qb = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < Qb {
		goto hi
	}
	Qc = Qb + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = Qc
	if Qc != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
hi:
	aM5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aM6 = m.G9
	aM7 = m.G1
	Qd = *(*int32)(unsafe.Add(a, uint32(aM7)+uint32(_consts[349])))
	if aM5 != aM6 {
		goto s5
	}
	aM8 = m.Env.PyDict_SetItem(m, w, Qd, iX)
	a = m.M
	Qe = aM8
s6:
	if 0 <= Qe {
		goto s7
	}
	c1 = 0
	agZ = c1
	ag0 = c1
	ag1 = c1
	ag2 = c1
	ag3 = c1
	ag4 = c1
	ag5 = c1
	ag6 = iX
	ag7 = c1
	ag8 = c1
	ag9 = c1
	goto f0
s5:
	aM9 = m.Env.PyObject_SetItem(m, w, Qd, iX)
	a = m.M
	Qe = aM9
	goto s6
s7:
	Qf = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < Qf {
		goto hj
	}
	Qg = Qf + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = Qg
	if Qg != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
hj:
	oC = m.G1
	aNa = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[350])))
	aNb = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[18])))
	aNc = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[1])))
	aNd = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[351])))
	iY = Fn11753(m, oC+893056, 2, aNa, 0, aNb, aNc, aNd)
	a = m.M
	if iY == 0 {
		c2 = 0
		agt = c2
		agu = c2
		agv = c2
		agw = c2
		agx = c2
		agy = c2
		agz = c2
		agA = c2
		agB = c2
		agC = c2
		goto f3
	}
	aNe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, iY)
	a = m.M
	iZ = Fn11755(m, iY)
	a = m.M
	if iZ == 0 {
		c3 = 0
		agD = c3
		agE = c3
		agF = c3
		agG = c3
		agH = c3
		agI = c3
		agJ = c3
		agK = iY
		agL = c3
		agM = c3
		agN = c3
		goto f2
	}
	Qh = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < Qh {
		goto hk
	}
	Qi = Qh + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = Qi
	if Qi != 0 {
		goto hk
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
hk:
	aNf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aNg = m.G9
	aNh = m.G1
	Qj = *(*int32)(unsafe.Add(a, uint32(aNh)+uint32(_consts[352])))
	if aNf != aNg {
		goto s8
	}
	aNi = m.Env.PyDict_SetItem(m, w, Qj, iZ)
	a = m.M
	Qk = aNi
s9:
	if 0 <= Qk {
		goto ta
	}
	ee = 0
	agt = ee
	agu = ee
	agv = ee
	agw = ee
	agx = ee
	agy = ee
	agz = ee
	agA = iZ
	agB = ee
	agC = ee
	goto f3
s8:
	aNj = m.Env.PyObject_SetItem(m, w, Qj, iZ)
	a = m.M
	Qk = aNj
	goto s9
ta:
	Ql = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < Ql {
		goto hl
	}
	Qm = Ql + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = Qm
	if Qm != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
hl:
	oD = m.G1
	aNk = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[353])))
	aNl = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[18])))
	aNm = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[1])))
	aNn = *(*int32)(unsafe.Add(a, uint32(oD)+uint32(_consts[354])))
	gd = Fn11753(m, oD+893072, 2, aNk, 0, aNl, aNm, aNn)
	a = m.M
	if gd == 0 {
		c4 = 0
		af7 = c4
		af8 = c4
		af9 = c4
		aga = c4
		agb = c4
		agc = c4
		agd = c4
		age = c4
		agf = c4
		agg = c4
		goto f5
	}
	aNo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gd)
	a = m.M
	aNp = m.G1
	u8 = *(*int32)(unsafe.Add(a, uint32(aNp)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(gd)+64)) = u8
	Qn = *(*int32)(unsafe.Add(a, uint32(u8)))
	if 1073741823 < Qn {
		goto tb
	}
	*(*int32)(unsafe.Add(a, uint32(u8))) = Qn + 1
tb:
	i0 = Fn11755(m, gd)
	a = m.M
	if i0 == 0 {
		ef = 0
		af7 = ef
		af8 = ef
		af9 = ef
		aga = ef
		agb = ef
		agc = ef
		agd = ef
		age = gd
		agf = ef
		agg = ef
		goto f5
	}
	Qo = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < Qo {
		goto hm
	}
	Qp = Qo + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = Qp
	if Qp != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
hm:
	aNq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aNr = m.G9
	aNs = m.G1
	Qq = *(*int32)(unsafe.Add(a, uint32(aNs)+uint32(_consts[248])))
	if aNq != aNr {
		goto tc
	}
	aNt = m.Env.PyDict_SetItem(m, w, Qq, i0)
	a = m.M
	Qr = aNt
td:
	if 0 <= Qr {
		goto te
	}
	c5 = 0
	agh = c5
	agi = c5
	agj = c5
	agk = c5
	agl = c5
	agm = c5
	agn = c5
	ago = i0
	agp = c5
	agq = c5
	agr = c5
	goto f4
tc:
	aNu = m.Env.PyObject_SetItem(m, w, Qq, i0)
	a = m.M
	Qr = aNu
	goto td
te:
	Qs = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < Qs {
		goto hn
	}
	Qt = Qs + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = Qt
	if Qt != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
hn:
	oE = m.G1
	Qu = 0
	aNv = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[356])))
	aNw = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[18])))
	aNx = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[1])))
	aNy = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[357])))
	ge = Fn11753(m, oE+893088, Qu, aNv, Qu, aNw, aNx, aNy)
	a = m.M
	if ge == 0 {
		cu = 0
		afV = cu
		afW = cu
		afX = cu
		afY = cu
		afZ = cu
		af0 = cu
		af1 = cu
		af2 = cu
		af3 = cu
		af4 = cu
		af5 = cu
		goto f6
	}
	aNz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ge)
	a = m.M
	aNA = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aNB = m.G9
	aNC = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(aNC)+uint32(_consts[236])))
	if aNA != aNB {
		goto tf
	}
	aND = m.Env.PyDict_SetItem(m, w, Qv, ge)
	a = m.M
	Qw = aND
tg:
	if 0 <= Qw {
		goto th
	}
	c6 = 0
	afV = c6
	afW = c6
	afX = c6
	afY = c6
	afZ = c6
	af0 = c6
	af1 = c6
	af2 = ge
	af3 = c6
	af4 = c6
	af5 = c6
	goto f6
tf:
	aNE = m.Env.PyObject_SetItem(m, w, Qv, ge)
	a = m.M
	Qw = aNE
	goto tg
th:
	Qx = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < Qx {
		goto ho
	}
	Qy = Qx + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = Qy
	if Qy != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
ho:
	oF = m.G1
	Qz = 0
	aNF = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[358])))
	aNG = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[18])))
	aNH = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[1])))
	aNI = *(*int32)(unsafe.Add(a, uint32(oF)+uint32(_consts[359])))
	gf = Fn11753(m, oF+893104, Qz, aNF, Qz, aNG, aNH, aNI)
	a = m.M
	if gf == 0 {
		cv = 0
		afJ = cv
		afK = cv
		afL = cv
		afM = cv
		afN = cv
		afO = cv
		afP = cv
		afQ = cv
		afR = cv
		afS = cv
		afT = cv
		goto f7
	}
	aNJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gf)
	a = m.M
	aNK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aNL = m.G9
	aNM = m.G1
	QA = *(*int32)(unsafe.Add(a, uint32(aNM)+uint32(_consts[251])))
	if aNK != aNL {
		goto ti
	}
	aNN = m.Env.PyDict_SetItem(m, w, QA, gf)
	a = m.M
	QB = aNN
tj:
	if 0 <= QB {
		goto tk
	}
	c7 = 0
	afJ = c7
	afK = c7
	afL = c7
	afM = c7
	afN = c7
	afO = c7
	afP = c7
	afQ = gf
	afR = c7
	afS = c7
	afT = c7
	goto f7
ti:
	aNO = m.Env.PyObject_SetItem(m, w, QA, gf)
	a = m.M
	QB = aNO
	goto tj
tk:
	QC = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < QC {
		goto hp
	}
	QD = QC + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = QD
	if QD != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
hp:
	oG = m.G1
	aNP = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[360])))
	QE = 0
	aNQ = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[18])))
	aNR = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[1])))
	aNS = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[361])))
	lx = Fn11753(m, oG+893120, 1, aNP, QE, aNQ, aNR, aNS)
	a = m.M
	if lx == QE {
		goto f9
	}
	aNT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lx
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aNU = m.G1
	aNV = *(*int32)(unsafe.Add(a, uint32(aNU)+uint32(_consts[196])))
	i1 = Fn11754(m, aNV, b+52, -2147483647)
	a = m.M
	QF = *(*int32)(unsafe.Add(a, uint32(lx)))
	if 1073741823 < QF {
		goto hq
	}
	QG = QF + -1
	*(*int32)(unsafe.Add(a, uint32(lx))) = QG
	if QG != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, lx)
	a = m.M
hq:
	if i1 == 0 {
		goto f9
	}
	aNW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aNX = m.G9
	aNY = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(aNY)+uint32(_consts[362])))
	if aNW != aNX {
		goto tl
	}
	aNZ = m.Env.PyDict_SetItem(m, w, QH, i1)
	a = m.M
	QI = aNZ
tm:
	if 0 <= QI {
		goto tn
	}
	c8 = 0
	afx = c8
	afy = c8
	afz = c8
	afA = c8
	afB = c8
	afC = c8
	afD = c8
	afE = i1
	afF = c8
	afG = c8
	afH = c8
	goto f8
tl:
	aN0 = m.Env.PyObject_SetItem(m, w, QH, i1)
	a = m.M
	QI = aN0
	goto tm
tn:
	QJ = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < QJ {
		goto hr
	}
	QK = QJ + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = QK
	if QK != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
hr:
	QL = m.G1
	aN1 = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[4])))
	aN2 = *(*int32)(unsafe.Add(a, uint32(QL)+uint32(_consts[336])))
	QM = 1608
	aN3 = m.G8
	i2 = Fn11752(m, aN3, aN2, aN1, w)
	a = m.M
	if i2 == 0 {
		jL = QM
		jM = w
		goto t
	}
	aN4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, i2)
	a = m.M
	QN = m.G1
	aN5 = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[1])))
	aN6 = *(*int32)(unsafe.Add(a, uint32(QN)+uint32(_consts[336])))
	aN7 = m.Env.PyDict_SetItem(m, aN5, aN6, i2)
	a = m.M
	if !(0 <= aN7) {
		c9 = 0
		ama = QM
		amb = c9
		amc = c9
		amd = w
		ame = c9
		amf = c9
		amg = c9
		amh = c9
		ami = c9
		amj = i2
		amk = c9
		aml = c9
		amm = c9
		goto au
	}
	QO = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < QO {
		goto hs
	}
	QP = QO + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = QP
	if QP != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
hs:
	QQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < QQ {
		goto ht
	}
	QR = QQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = QR
	if QR != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
ht:
	aN8 = m.G1
	aN9 = *(*int32)(unsafe.Add(a, uint32(aN8)+uint32(_consts[336])))
	i3 = Fn11756(m, aN9)
	a = m.M
	if i3 == 0 {
		A = 1
		B = 1915
		goto b
	}
	aOa = m.G1
	aOb = *(*int32)(unsafe.Add(a, uint32(aOa)+uint32(_consts[88])))
	ly = Fn11756(m, aOb)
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
	afk = va
	afl = vb
	afm = vc
	afn = vd
	afo = ve
	afp = vf
	afq = vg
	afr = vh
	afs = 0
	aft = vi
	afu = vj
	afv = vk
	afw = vl
	goto ga
tp:
	aOg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aOh = m.G9
	Ro = m.G1
	Rp = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[363])))
	Rq = *(*int32)(unsafe.Add(a, uint32(Ro)+uint32(_consts[49])))
	if aOg != aOh {
		goto tq
	}
	aOi = m.Env.PyDict_SetItem(m, d, Rq, Rp)
	a = m.M
	Rr = aOi
tr:
	Rs = 0
	if Rs <= Rr {
		goto ts
	}
	afi = 1919
	afj = Rs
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
	QS = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < QS {
		goto hv
	}
	QT = QS + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = QT
	if QT != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
hv:
	QU = *(*int32)(unsafe.Add(a, uint32(ly)))
	if 1073741823 < QU {
		goto hw
	}
	QV = QU + -1
	*(*int32)(unsafe.Add(a, uint32(ly))) = QV
	if QV != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, ly)
	a = m.M
hw:
	QW = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < QW {
		goto tt
	}
	*(*int32)(unsafe.Add(a, uint32(be))) = QW + 1
tt:
	ac = Fn11749(m, be)
	a = m.M
	if ac == 0 {
		QX = 0
		tb = 1915
		tc = QX
		td = be
		te = QX
		tf = be
		goto lm
	}
	QY = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < QY {
		goto hx
	}
	QZ = QY + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = QZ
	if QZ != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
hx:
	ae = Fn11750(m, ac)
	a = m.M
	if ae != 0 {
		goto tu
	}
	cx = 0
	Rb = cx
	Rc = cx
	Rd = cx
	Re = cx
	Rf = cx
	Rg = cx
	Rh = cx
	Ri = cx
	Rj = cx
	Rk = cx
	Rl = cx
tv:
	e = 1915
	f = Rb
	g = Rc
	h = ac
	i = Rd
	j = be
	k = Re
	l = Rf
	n = Rg
	o = Rh
	p = 0
	q = Ri
	r = Rj
	s = Rk
	t = Rl
	goto a
hy:
	Rm = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < Rm {
		goto hz
	}
	Rn = Rm + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = Rn
	if Rn != 0 {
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
	Q0 = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[364])))
	aOc = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[18])))
	aOd = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[365])))
	d = Fn11751(m, ae, ac, Q0, Q0, aOc, aOd)
	a = m.M
	if d != 0 {
		goto tw
	}
	db = 0
	Q1 = db
	Q2 = db
	Q3 = db
	Q4 = db
	Q5 = db
	Q6 = db
	Q7 = db
	Q8 = db
	Q9 = db
	Ra = db
tx:
	Rb = Q1
	Rc = Q2
	Rd = Q3
	Re = Q4
	Rf = Q5
	Rg = Q6
	Rh = Q7
	Ri = ae
	Rj = Q8
	Rk = Q9
	Rl = Ra
	goto tv
tw:
	if ac == be {
		goto hy
	}
	aOe = m.G1
	aOf = m.Env.PyDict_SetItemString(m, d, aOe+88144, be)
	a = m.M
	if 0 <= aOf {
		goto hy
	}
	eg = 0
	Q1 = eg
	Q2 = eg
	Q3 = eg
	Q4 = eg
	Q5 = eg
	Q6 = eg
	Q7 = eg
	Q8 = d
	Q9 = eg
	Ra = eg
	goto tx
tq:
	aOj = m.Env.PyObject_SetItem(m, d, Rq, Rp)
	a = m.M
	Rr = aOj
	goto tr
ts:
	oH = m.G1
	Rt = 0
	aOk = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[366])))
	aOl = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[18])))
	aOm = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[1])))
	aOn = *(*int32)(unsafe.Add(a, uint32(oH)+uint32(_consts[367])))
	gg = Fn11753(m, oH+893136, Rt, aOk, Rt, aOl, aOm, aOn)
	a = m.M
	if gg == 0 {
		dc = 0
		ae8 = dc
		ae9 = dc
		afa = dc
		afb = dc
		afc = dc
		afd = dc
		afe = dc
		aff = dc
		afg = dc
		afh = dc
		goto gc
	}
	aOo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gg)
	a = m.M
	aOp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aOq = m.G9
	aOr = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(aOr)+uint32(_consts[257])))
	if aOp != aOq {
		goto ty
	}
	aOs = m.Env.PyDict_SetItem(m, d, Ru, gg)
	a = m.M
	Rv = aOs
tz:
	if 0 <= Rv {
		goto tA
	}
	ei = 0
	ae8 = ei
	ae9 = ei
	afa = ei
	afb = ei
	afc = ei
	afd = ei
	afe = ei
	aff = gg
	afg = ei
	afh = ei
	goto gc
ty:
	aOt = m.Env.PyObject_SetItem(m, d, Ru, gg)
	a = m.M
	Rv = aOt
	goto tz
tA:
	Rw = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < Rw {
		goto hA
	}
	Rx = Rw + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = Rx
	if Rx != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
hA:
	oI = m.G1
	Ry = 0
	aOu = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[368])))
	aOv = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[18])))
	aOw = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[1])))
	aOx = *(*int32)(unsafe.Add(a, uint32(oI)+uint32(_consts[369])))
	ej = Fn11753(m, oI+893152, Ry, aOu, Ry, aOv, aOw, aOx)
	a = m.M
	if ej == 0 {
		dd = 0
		aeY = dd
		aeZ = dd
		ae0 = dd
		ae1 = dd
		ae2 = dd
		ae3 = dd
		ae4 = dd
		ae5 = dd
		ae6 = dd
		ae7 = dd
		goto gd
	}
	aOy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ej)
	a = m.M
	aOz = m.Env.PyList_Append(m, af, ej)
	a = m.M
	aOA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aOB = m.G9
	aOC = m.G1
	Rz = *(*int32)(unsafe.Add(a, uint32(aOC)+uint32(_consts[236])))
	if aOA != aOB {
		goto tB
	}
	aOD = m.Env.PyDict_SetItem(m, d, Rz, ej)
	a = m.M
	RA = aOD
tC:
	if 0 <= RA {
		goto tD
	}
	ek = 0
	aeY = ek
	aeZ = ek
	ae0 = ek
	ae1 = ek
	ae2 = ek
	ae3 = ek
	ae4 = ek
	ae5 = ej
	ae6 = ek
	ae7 = ek
	goto gd
tB:
	aOE = m.Env.PyObject_SetItem(m, d, Rz, ej)
	a = m.M
	RA = aOE
	goto tC
tD:
	RB = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < RB {
		goto hB
	}
	RC = RB + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = RC
	if RC != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
hB:
	oJ = m.G1
	RD = 0
	aOF = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[370])))
	aOG = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[18])))
	aOH = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[1])))
	aOI = *(*int32)(unsafe.Add(a, uint32(oJ)+uint32(_consts[371])))
	el = Fn11753(m, oJ+893168, RD, aOF, RD, aOG, aOH, aOI)
	a = m.M
	if el == 0 {
		de = 0
		aeO = de
		aeP = de
		aeQ = de
		aeR = de
		aeS = de
		aeT = de
		aeU = de
		aeV = de
		aeW = de
		aeX = de
		goto ge
	}
	aOJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, el)
	a = m.M
	aOK = m.Env.PyList_Append(m, af, el)
	a = m.M
	aOL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aOM = m.G9
	aON = m.G1
	RE = *(*int32)(unsafe.Add(a, uint32(aON)+uint32(_consts[251])))
	if aOL != aOM {
		goto tE
	}
	aOO = m.Env.PyDict_SetItem(m, d, RE, el)
	a = m.M
	RF = aOO
tF:
	if 0 <= RF {
		goto tG
	}
	em = 0
	aeO = em
	aeP = em
	aeQ = em
	aeR = em
	aeS = em
	aeT = em
	aeU = em
	aeV = el
	aeW = em
	aeX = em
	goto ge
tE:
	aOP = m.Env.PyObject_SetItem(m, d, RE, el)
	a = m.M
	RF = aOP
	goto tF
tG:
	RG = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < RG {
		goto hC
	}
	RH = RG + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = RH
	if RH != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
hC:
	oK = m.G1
	RI = 0
	aOQ = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[372])))
	aOR = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[18])))
	aOS = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[1])))
	aOT = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[373])))
	gh = Fn11753(m, oK+893184, RI, aOQ, RI, aOR, aOS, aOT)
	a = m.M
	if gh == 0 {
		df = 0
		aeE = df
		aeF = df
		aeG = df
		aeH = df
		aeI = df
		aeJ = df
		aeK = df
		aeL = df
		aeM = df
		aeN = df
		goto gf
	}
	aOU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gh)
	a = m.M
	aOV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aOW = m.G9
	aOX = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(aOX)+uint32(_consts[374])))
	if aOV != aOW {
		goto tH
	}
	aOY = m.Env.PyDict_SetItem(m, d, RJ, gh)
	a = m.M
	RK = aOY
tI:
	if 0 <= RK {
		goto tJ
	}
	en = 0
	aeE = en
	aeF = en
	aeG = en
	aeH = en
	aeI = en
	aeJ = en
	aeK = en
	aeL = gh
	aeM = en
	aeN = en
	goto gf
tH:
	aOZ = m.Env.PyObject_SetItem(m, d, RJ, gh)
	a = m.M
	RK = aOZ
	goto tI
tJ:
	RL = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < RL {
		goto hD
	}
	RM = RL + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = RM
	if RM != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
hD:
	oL = m.G1
	RN = 0
	aO0 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[375])))
	aO1 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[18])))
	aO2 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[1])))
	aO3 = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[376])))
	eo = Fn11753(m, oL+893200, RN, aO0, RN, aO1, aO2, aO3)
	a = m.M
	if eo == 0 {
		dg = 0
		aeu = dg
		aev = dg
		aew = dg
		aex = dg
		aey = dg
		aez = dg
		aeA = dg
		aeB = dg
		aeC = dg
		aeD = dg
		goto gg
	}
	aO4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eo)
	a = m.M
	aO5 = m.Env.PyList_Append(m, af, eo)
	a = m.M
	aO6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO7 = m.G9
	aO8 = m.G1
	RO = *(*int32)(unsafe.Add(a, uint32(aO8)+uint32(_consts[110])))
	if aO6 != aO7 {
		goto tK
	}
	aO9 = m.Env.PyDict_SetItem(m, d, RO, eo)
	a = m.M
	RP = aO9
tL:
	if 0 <= RP {
		goto tM
	}
	ep = 0
	aeu = ep
	aev = ep
	aew = ep
	aex = ep
	aey = ep
	aez = ep
	aeA = ep
	aeB = eo
	aeC = ep
	aeD = ep
	goto gg
tK:
	aPa = m.Env.PyObject_SetItem(m, d, RO, eo)
	a = m.M
	RP = aPa
	goto tL
tM:
	RQ = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < RQ {
		goto hE
	}
	RR = RQ + -1
	*(*int32)(unsafe.Add(a, uint32(eo))) = RR
	if RR != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
hE:
	oM = m.G1
	RS = 0
	aPb = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[377])))
	aPc = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[18])))
	aPd = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[1])))
	aPe = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[378])))
	gi = Fn11753(m, oM+893216, RS, aPb, RS, aPc, aPd, aPe)
	a = m.M
	if gi == 0 {
		dh = 0
		aek = dh
		ael = dh
		aem = dh
		aen = dh
		aeo = dh
		aep = dh
		aeq = dh
		aer = dh
		aes = dh
		aet = dh
		goto gh
	}
	aPf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gi)
	a = m.M
	aPg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aPh = m.G9
	aPi = m.G1
	RT = *(*int32)(unsafe.Add(a, uint32(aPi)+uint32(_consts[113])))
	if aPg != aPh {
		goto tN
	}
	aPj = m.Env.PyDict_SetItem(m, d, RT, gi)
	a = m.M
	RU = aPj
tO:
	if 0 <= RU {
		goto tP
	}
	eq = 0
	aek = eq
	ael = eq
	aem = eq
	aen = eq
	aeo = eq
	aep = eq
	aeq = eq
	aer = gi
	aes = eq
	aet = eq
	goto gh
tN:
	aPk = m.Env.PyObject_SetItem(m, d, RT, gi)
	a = m.M
	RU = aPk
	goto tO
tP:
	RV = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < RV {
		goto hF
	}
	RW = RV + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = RW
	if RW != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
hF:
	oN = m.G1
	RX = 0
	aPl = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[379])))
	aPm = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[18])))
	aPn = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[1])))
	aPo = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[380])))
	er = Fn11753(m, oN+893232, RX, aPl, RX, aPm, aPn, aPo)
	a = m.M
	if er == 0 {
		di = 0
		aea = di
		aeb = di
		aec = di
		aed = di
		aee = di
		aef = di
		aeg = di
		aeh = di
		aei = di
		aej = di
		goto gi
	}
	aPp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, er)
	a = m.M
	aPq = m.Env.PyList_Append(m, af, er)
	a = m.M
	aPr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aPs = m.G9
	aPt = m.G1
	RY = *(*int32)(unsafe.Add(a, uint32(aPt)+uint32(_consts[95])))
	if aPr != aPs {
		goto tQ
	}
	aPu = m.Env.PyDict_SetItem(m, d, RY, er)
	a = m.M
	RZ = aPu
tR:
	if 0 <= RZ {
		goto tS
	}
	es = 0
	aea = es
	aeb = es
	aec = es
	aed = es
	aee = es
	aef = es
	aeg = es
	aeh = er
	aei = es
	aej = es
	goto gi
tQ:
	aPv = m.Env.PyObject_SetItem(m, d, RY, er)
	a = m.M
	RZ = aPv
	goto tR
tS:
	R0 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < R0 {
		goto hG
	}
	R1 = R0 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = R1
	if R1 != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
hG:
	oO = m.G1
	R2 = 0
	aPw = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[381])))
	aPx = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[18])))
	aPy = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[1])))
	aPz = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[382])))
	gj = Fn11753(m, oO+893248, R2, aPw, R2, aPx, aPy, aPz)
	a = m.M
	if gj == 0 {
		dj = 0
		ad0 = dj
		ad1 = dj
		ad2 = dj
		ad3 = dj
		ad4 = dj
		ad5 = dj
		ad6 = dj
		ad7 = dj
		ad8 = dj
		ad9 = dj
		goto gj
	}
	aPA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gj)
	a = m.M
	aPB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aPC = m.G9
	aPD = m.G1
	R3 = *(*int32)(unsafe.Add(a, uint32(aPD)+uint32(_consts[86])))
	if aPB != aPC {
		goto tT
	}
	aPE = m.Env.PyDict_SetItem(m, d, R3, gj)
	a = m.M
	R4 = aPE
tU:
	if 0 <= R4 {
		goto tV
	}
	et = 0
	ad0 = et
	ad1 = et
	ad2 = et
	ad3 = et
	ad4 = et
	ad5 = et
	ad6 = et
	ad7 = gj
	ad8 = et
	ad9 = et
	goto gj
tT:
	aPF = m.Env.PyObject_SetItem(m, d, R3, gj)
	a = m.M
	R4 = aPF
	goto tU
tV:
	R5 = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < R5 {
		goto hH
	}
	R6 = R5 + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = R6
	if R6 != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
hH:
	oP = m.G1
	vm = 0
	aPG = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[383])))
	aPH = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[18])))
	aPI = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[1])))
	aPJ = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[384])))
	lz = Fn11753(m, oP+893264, vm, aPG, vm, aPH, aPI, aPJ)
	a = m.M
	if lz == vm {
		goto gl
	}
	aPK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lz
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aPL = m.G1
	aPM = *(*int32)(unsafe.Add(a, uint32(aPL)+uint32(_consts[52])))
	i4 = Fn11754(m, aPM, b+52, -2147483647)
	a = m.M
	R7 = *(*int32)(unsafe.Add(a, uint32(lz)))
	if 1073741823 < R7 {
		goto hI
	}
	R8 = R7 + -1
	*(*int32)(unsafe.Add(a, uint32(lz))) = R8
	if R8 != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, lz)
	a = m.M
hI:
	if i4 == 0 {
		goto gl
	}
	aPN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aPO = m.G9
	aPP = m.G1
	R9 = *(*int32)(unsafe.Add(a, uint32(aPP)+uint32(_consts[385])))
	if aPN != aPO {
		goto tW
	}
	aPQ = m.Env.PyDict_SetItem(m, d, R9, i4)
	a = m.M
	Sa = aPQ
tX:
	if 0 <= Sa {
		goto tY
	}
	eu = 0
	adQ = eu
	adR = eu
	adS = eu
	adT = eu
	adU = eu
	adV = eu
	adW = eu
	adX = i4
	adY = eu
	adZ = eu
	goto gk
tW:
	aPR = m.Env.PyObject_SetItem(m, d, R9, i4)
	a = m.M
	Sa = aPR
	goto tX
tY:
	Sb = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < Sb {
		goto hJ
	}
	Sc = Sb + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = Sc
	if Sc != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
hJ:
	oQ = m.G1
	vn = 0
	aPS = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[386])))
	aPT = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[18])))
	aPU = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[1])))
	aPV = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[387])))
	lA = Fn11753(m, oQ+893280, vn, aPS, vn, aPT, aPU, aPV)
	a = m.M
	if lA == vn {
		goto gn
	}
	aPW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lA
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aPX = m.G1
	aPY = *(*int32)(unsafe.Add(a, uint32(aPX)+uint32(_consts[52])))
	i5 = Fn11754(m, aPY, b+52, -2147483647)
	a = m.M
	Sd = *(*int32)(unsafe.Add(a, uint32(lA)))
	if 1073741823 < Sd {
		goto hK
	}
	Se = Sd + -1
	*(*int32)(unsafe.Add(a, uint32(lA))) = Se
	if Se != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, lA)
	a = m.M
hK:
	if i5 == 0 {
		goto gn
	}
	aPZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP0 = m.G9
	aP1 = m.G1
	Sf = *(*int32)(unsafe.Add(a, uint32(aP1)+uint32(_consts[260])))
	if aPZ != aP0 {
		goto tZ
	}
	aP2 = m.Env.PyDict_SetItem(m, d, Sf, i5)
	a = m.M
	Sg = aP2
t0:
	if 0 <= Sg {
		goto t1
	}
	ev = 0
	adG = ev
	adH = ev
	adI = ev
	adJ = ev
	adK = ev
	adL = ev
	adM = ev
	adN = i5
	adO = ev
	adP = ev
	goto gm
tZ:
	aP3 = m.Env.PyObject_SetItem(m, d, Sf, i5)
	a = m.M
	Sg = aP3
	goto t0
t1:
	Sh = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < Sh {
		goto hL
	}
	Si = Sh + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = Si
	if Si != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
hL:
	oR = m.G1
	vo = 0
	aP4 = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[388])))
	aP5 = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[18])))
	aP6 = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[1])))
	aP7 = *(*int32)(unsafe.Add(a, uint32(oR)+uint32(_consts[389])))
	lB = Fn11753(m, oR+893296, vo, aP4, vo, aP5, aP6, aP7)
	a = m.M
	if lB == vo {
		goto gq
	}
	aP8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lB
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aP9 = m.G1
	aQa = *(*int32)(unsafe.Add(a, uint32(aP9)+uint32(_consts[52])))
	i6 = Fn11754(m, aQa, b+52, -2147483647)
	a = m.M
	Sj = *(*int32)(unsafe.Add(a, uint32(lB)))
	if 1073741823 < Sj {
		goto hM
	}
	Sk = Sj + -1
	*(*int32)(unsafe.Add(a, uint32(lB))) = Sk
	if Sk != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, lB)
	a = m.M
hM:
	if i6 == 0 {
		goto gq
	}
	aQb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQc = m.G9
	aQd = m.G1
	Sl = *(*int32)(unsafe.Add(a, uint32(aQd)+uint32(_consts[193])))
	if aQb != aQc {
		goto t2
	}
	aQe = m.Env.PyDict_SetItem(m, d, Sl, i6)
	a = m.M
	Sm = aQe
t3:
	if 0 <= Sm {
		goto t4
	}
	ew = 0
	adw = ew
	adx = ew
	ady = ew
	adz = ew
	adA = ew
	adB = ew
	adC = ew
	adD = i6
	adE = ew
	adF = ew
	goto gp
t2:
	aQf = m.Env.PyObject_SetItem(m, d, Sl, i6)
	a = m.M
	Sm = aQf
	goto t3
t4:
	Sn = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < Sn {
		goto hN
	}
	So = Sn + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = So
	if So != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
hN:
	oS = m.G1
	vp = 0
	aQg = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[390])))
	aQh = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[18])))
	aQi = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[1])))
	aQj = *(*int32)(unsafe.Add(a, uint32(oS)+uint32(_consts[391])))
	lC = Fn11753(m, oS+893312, vp, aQg, vp, aQh, aQi, aQj)
	a = m.M
	if lC == vp {
		goto gs
	}
	aQk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lC
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aQl = m.G1
	aQm = *(*int32)(unsafe.Add(a, uint32(aQl)+uint32(_consts[52])))
	i7 = Fn11754(m, aQm, b+52, -2147483647)
	a = m.M
	Sp = *(*int32)(unsafe.Add(a, uint32(lC)))
	if 1073741823 < Sp {
		goto hO
	}
	Sq = Sp + -1
	*(*int32)(unsafe.Add(a, uint32(lC))) = Sq
	if Sq != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, lC)
	a = m.M
hO:
	if i7 == 0 {
		goto gs
	}
	aQn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQo = m.G9
	aQp = m.G1
	Sr = *(*int32)(unsafe.Add(a, uint32(aQp)+uint32(_consts[206])))
	if aQn != aQo {
		goto t5
	}
	aQq = m.Env.PyDict_SetItem(m, d, Sr, i7)
	a = m.M
	Ss = aQq
t6:
	if 0 <= Ss {
		goto t7
	}
	ex = 0
	adm = ex
	adn = ex
	ado = ex
	adp = ex
	adq = ex
	adr = ex
	ads = ex
	adt = i7
	adu = ex
	adv = ex
	goto gr
t5:
	aQr = m.Env.PyObject_SetItem(m, d, Sr, i7)
	a = m.M
	Ss = aQr
	goto t6
t7:
	St = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < St {
		goto hP
	}
	Su = St + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = Su
	if Su != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
hP:
	oT = m.G1
	vq = 0
	aQs = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[392])))
	aQt = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[18])))
	aQu = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[1])))
	aQv = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[393])))
	lD = Fn11753(m, oT+893328, vq, aQs, vq, aQt, aQu, aQv)
	a = m.M
	if lD == vq {
		goto gu
	}
	aQw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lD
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aQx = m.G1
	aQy = *(*int32)(unsafe.Add(a, uint32(aQx)+uint32(_consts[52])))
	i8 = Fn11754(m, aQy, b+52, -2147483647)
	a = m.M
	Sv = *(*int32)(unsafe.Add(a, uint32(lD)))
	if 1073741823 < Sv {
		goto hQ
	}
	Sw = Sv + -1
	*(*int32)(unsafe.Add(a, uint32(lD))) = Sw
	if Sw != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, lD)
	a = m.M
hQ:
	if i8 == 0 {
		goto gu
	}
	aQz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQA = m.G9
	aQB = m.G1
	Sx = *(*int32)(unsafe.Add(a, uint32(aQB)+uint32(_consts[209])))
	if aQz != aQA {
		goto t8
	}
	aQC = m.Env.PyDict_SetItem(m, d, Sx, i8)
	a = m.M
	Sy = aQC
t9:
	if 0 <= Sy {
		goto ua
	}
	ey = 0
	adc = ey
	add = ey
	ade = ey
	adf = ey
	adg = ey
	adh = ey
	adi = ey
	adj = i8
	adk = ey
	adl = ey
	goto gt
t8:
	aQD = m.Env.PyObject_SetItem(m, d, Sx, i8)
	a = m.M
	Sy = aQD
	goto t9
ua:
	Sz = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < Sz {
		goto hR
	}
	SA = Sz + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = SA
	if SA != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
hR:
	oU = m.G1
	vr = 0
	aQE = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[394])))
	aQF = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[18])))
	aQG = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[1])))
	aQH = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[395])))
	lE = Fn11753(m, oU+893344, vr, aQE, vr, aQF, aQG, aQH)
	a = m.M
	if lE == vr {
		goto gw
	}
	aQI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lE
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aQJ = m.G1
	aQK = *(*int32)(unsafe.Add(a, uint32(aQJ)+uint32(_consts[52])))
	i9 = Fn11754(m, aQK, b+52, -2147483647)
	a = m.M
	SB = *(*int32)(unsafe.Add(a, uint32(lE)))
	if 1073741823 < SB {
		goto hS
	}
	SC = SB + -1
	*(*int32)(unsafe.Add(a, uint32(lE))) = SC
	if SC != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, lE)
	a = m.M
hS:
	if i9 == 0 {
		goto gw
	}
	aQL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQM = m.G9
	aQN = m.G1
	SD = *(*int32)(unsafe.Add(a, uint32(aQN)+uint32(_consts[396])))
	if aQL != aQM {
		goto ub
	}
	aQO = m.Env.PyDict_SetItem(m, d, SD, i9)
	a = m.M
	SE = aQO
uc:
	if 0 <= SE {
		goto ud
	}
	ez = 0
	ac2 = ez
	ac3 = ez
	ac4 = ez
	ac5 = ez
	ac6 = ez
	ac7 = ez
	ac8 = ez
	ac9 = i9
	ada = ez
	adb = ez
	goto gv
ub:
	aQP = m.Env.PyObject_SetItem(m, d, SD, i9)
	a = m.M
	SE = aQP
	goto uc
ud:
	SF = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < SF {
		goto hT
	}
	SG = SF + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = SG
	if SG != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
hT:
	vs = 2093
	aQQ = m.G1
	aQR = *(*int32)(unsafe.Add(a, uint32(aQQ)+uint32(_consts[12])))
	gk = Fn11756(m, aQR)
	a = m.M
	if gk == 0 {
		goto gx
	}
	aQS = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(aQS)+uint32(_consts[263])))
	aQT = *(*int32)(unsafe.Add(a, uint32(gk)+4))
	SI = *(*int32)(unsafe.Add(a, uint32(aQT)+72))
	if SI == 0 {
		goto ue
	}
	aQU = m.T0[SI].(func(*base.Module, int32, int32) int32)(m, gk, SH)
	a = m.M
	lF = aQU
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
	aQV = m.Env.PyObject_GetAttr(m, gk, SH)
	a = m.M
	lF = aQV
	goto uf
ug:
	SJ = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < SJ {
		goto hU
	}
	SK = SJ + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = SK
	if SK != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
hU:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	lG = Fn11754(m, lF, b+52, -2147483648)
	a = m.M
	SL = *(*int32)(unsafe.Add(a, uint32(lF)))
	if 1073741823 < SL {
		goto hV
	}
	SM = SL + -1
	*(*int32)(unsafe.Add(a, uint32(lF))) = SM
	if SM != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, lF)
	a = m.M
hV:
	if lG == 0 {
		goto gx
	}
	oV = m.G1
	SN = 0
	aQW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[397])))
	aQX = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[18])))
	aQY = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[1])))
	aQZ = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[398])))
	lH = Fn11753(m, oV+893360, SN, aQW, SN, aQX, aQY, aQZ)
	a = m.M
	if lH == 0 {
		sy = 0
		acN = sy
		acO = sy
		acP = lG
		acQ = sy
		acR = sy
		goto gz
	}
	aQ0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lH
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	oW = Fn11754(m, lG, b+52, -2147483647)
	a = m.M
	SO = *(*int32)(unsafe.Add(a, uint32(lH)))
	if 1073741823 < SO {
		goto hW
	}
	SP = SO + -1
	*(*int32)(unsafe.Add(a, uint32(lH))) = SP
	if SP != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, lH)
	a = m.M
hW:
	SQ = *(*int32)(unsafe.Add(a, uint32(lG)))
	if 1073741823 < SQ {
		goto hX
	}
	SR = SQ + -1
	*(*int32)(unsafe.Add(a, uint32(lG))) = SR
	if SR != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, lG)
	a = m.M
hX:
	if oW == 0 {
		afi = vs
		afj = 0
		goto gb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aQ1 = m.G1
	aQ2 = *(*int32)(unsafe.Add(a, uint32(aQ1)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = oW
	ja = Fn11754(m, aQ2, b+52, -2147483647)
	a = m.M
	SS = *(*int32)(unsafe.Add(a, uint32(oW)))
	if 1073741823 < SS {
		goto hY
	}
	ST = SS + -1
	*(*int32)(unsafe.Add(a, uint32(oW))) = ST
	if ST != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, oW)
	a = m.M
hY:
	if ja == 0 {
		oX = 0
		acN = oX
		acO = oX
		acP = oX
		acQ = oX
		acR = oX
		goto gz
	}
	aQ3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ4 = m.G9
	aQ5 = m.G1
	SU = *(*int32)(unsafe.Add(a, uint32(aQ5)+uint32(_consts[212])))
	if aQ3 != aQ4 {
		goto uh
	}
	aQ6 = m.Env.PyDict_SetItem(m, d, SU, ja)
	a = m.M
	SV = aQ6
ui:
	if 0 <= SV {
		goto uj
	}
	eA = 0
	acS = eA
	acT = eA
	acU = eA
	acV = eA
	acW = eA
	acX = eA
	acY = eA
	acZ = ja
	ac0 = eA
	ac1 = eA
	goto gy
uh:
	aQ7 = m.Env.PyObject_SetItem(m, d, SU, ja)
	a = m.M
	SV = aQ7
	goto ui
uj:
	SW = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < SW {
		goto hZ
	}
	SX = SW + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = SX
	if SX != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
hZ:
	oY = m.G1
	vu = 0
	aQ8 = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[399])))
	aQ9 = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[18])))
	aRa = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[1])))
	aRb = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[400])))
	lI = Fn11753(m, oY+893376, vu, aQ8, vu, aQ9, aRa, aRb)
	a = m.M
	if lI == vu {
		goto gB
	}
	aRc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lI
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aRd = m.G1
	aRe = *(*int32)(unsafe.Add(a, uint32(aRd)+uint32(_consts[52])))
	jb = Fn11754(m, aRe, b+52, -2147483647)
	a = m.M
	SY = *(*int32)(unsafe.Add(a, uint32(lI)))
	if 1073741823 < SY {
		goto h0
	}
	SZ = SY + -1
	*(*int32)(unsafe.Add(a, uint32(lI))) = SZ
	if SZ != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, lI)
	a = m.M
h0:
	if jb == 0 {
		goto gB
	}
	aRf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aRg = m.G9
	aRh = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(aRh)+uint32(_consts[215])))
	if aRf != aRg {
		goto uk
	}
	aRi = m.Env.PyDict_SetItem(m, d, S0, jb)
	a = m.M
	S1 = aRi
ul:
	if 0 <= S1 {
		goto um
	}
	eB = 0
	acD = eB
	acE = eB
	acF = eB
	acG = eB
	acH = eB
	acI = eB
	acJ = eB
	acK = jb
	acL = eB
	acM = eB
	goto gA
uk:
	aRj = m.Env.PyObject_SetItem(m, d, S0, jb)
	a = m.M
	S1 = aRj
	goto ul
um:
	S2 = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < S2 {
		goto h1
	}
	S3 = S2 + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = S3
	if S3 != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
h1:
	oZ = m.G1
	vv = 0
	aRk = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[401])))
	aRl = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[18])))
	aRm = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[1])))
	aRn = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[402])))
	lJ = Fn11753(m, oZ+893392, vv, aRk, vv, aRl, aRm, aRn)
	a = m.M
	if lJ == vv {
		goto gD
	}
	aRo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lJ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aRp = m.G1
	aRq = *(*int32)(unsafe.Add(a, uint32(aRp)+uint32(_consts[52])))
	jc = Fn11754(m, aRq, b+52, -2147483647)
	a = m.M
	S4 = *(*int32)(unsafe.Add(a, uint32(lJ)))
	if 1073741823 < S4 {
		goto h2
	}
	S5 = S4 + -1
	*(*int32)(unsafe.Add(a, uint32(lJ))) = S5
	if S5 != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, lJ)
	a = m.M
h2:
	if jc == 0 {
		goto gD
	}
	aRr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aRs = m.G9
	aRt = m.G1
	S6 = *(*int32)(unsafe.Add(a, uint32(aRt)+uint32(_consts[218])))
	if aRr != aRs {
		goto un
	}
	aRu = m.Env.PyDict_SetItem(m, d, S6, jc)
	a = m.M
	S7 = aRu
uo:
	if 0 <= S7 {
		goto up
	}
	eC = 0
	act = eC
	acu = eC
	acv = eC
	acw = eC
	acx = eC
	acy = eC
	acz = eC
	acA = jc
	acB = eC
	acC = eC
	goto gC
un:
	aRv = m.Env.PyObject_SetItem(m, d, S6, jc)
	a = m.M
	S7 = aRv
	goto uo
up:
	S8 = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < S8 {
		goto h3
	}
	S9 = S8 + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = S9
	if S9 != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
h3:
	o0 = m.G1
	vw = 0
	aRw = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[403])))
	aRx = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[18])))
	aRy = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[1])))
	aRz = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[404])))
	lK = Fn11753(m, o0+893408, vw, aRw, vw, aRx, aRy, aRz)
	a = m.M
	if lK == vw {
		goto gF
	}
	aRA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lK
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aRB = m.G1
	aRC = *(*int32)(unsafe.Add(a, uint32(aRB)+uint32(_consts[52])))
	jd = Fn11754(m, aRC, b+52, -2147483647)
	a = m.M
	Ta = *(*int32)(unsafe.Add(a, uint32(lK)))
	if 1073741823 < Ta {
		goto h4
	}
	Tb = Ta + -1
	*(*int32)(unsafe.Add(a, uint32(lK))) = Tb
	if Tb != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, lK)
	a = m.M
h4:
	if jd == 0 {
		goto gF
	}
	aRD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aRE = m.G9
	aRF = m.G1
	Tc = *(*int32)(unsafe.Add(a, uint32(aRF)+uint32(_consts[221])))
	if aRD != aRE {
		goto uq
	}
	aRG = m.Env.PyDict_SetItem(m, d, Tc, jd)
	a = m.M
	Td = aRG
ur:
	if 0 <= Td {
		goto us
	}
	eD = 0
	acj = eD
	ack = eD
	acl = eD
	acm = eD
	acn = eD
	aco = eD
	acp = eD
	acq = jd
	acr = eD
	acs = eD
	goto gE
uq:
	aRH = m.Env.PyObject_SetItem(m, d, Tc, jd)
	a = m.M
	Td = aRH
	goto ur
us:
	Te = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < Te {
		goto h5
	}
	Tf = Te + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = Tf
	if Tf != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
h5:
	o1 = m.G1
	vx = 0
	aRI = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[405])))
	aRJ = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[18])))
	aRK = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[1])))
	aRL = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[406])))
	lL = Fn11753(m, o1+893424, vx, aRI, vx, aRJ, aRK, aRL)
	a = m.M
	if lL == vx {
		goto gH
	}
	aRM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lL
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aRN = m.G1
	aRO = *(*int32)(unsafe.Add(a, uint32(aRN)+uint32(_consts[52])))
	je = Fn11754(m, aRO, b+52, -2147483647)
	a = m.M
	Tg = *(*int32)(unsafe.Add(a, uint32(lL)))
	if 1073741823 < Tg {
		goto h6
	}
	Th = Tg + -1
	*(*int32)(unsafe.Add(a, uint32(lL))) = Th
	if Th != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, lL)
	a = m.M
h6:
	if je == 0 {
		goto gH
	}
	aRP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aRQ = m.G9
	aRR = m.G1
	Ti = *(*int32)(unsafe.Add(a, uint32(aRR)+uint32(_consts[407])))
	if aRP != aRQ {
		goto ut
	}
	aRS = m.Env.PyDict_SetItem(m, d, Ti, je)
	a = m.M
	Tj = aRS
uu:
	if 0 <= Tj {
		goto uv
	}
	eE = 0
	ab9 = eE
	aca = eE
	acb = eE
	acc = eE
	acd = eE
	ace = eE
	acf = eE
	acg = je
	ach = eE
	aci = eE
	goto gG
ut:
	aRT = m.Env.PyObject_SetItem(m, d, Ti, je)
	a = m.M
	Tj = aRT
	goto uu
uv:
	Tk = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < Tk {
		goto h7
	}
	Tl = Tk + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = Tl
	if Tl != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
h7:
	o2 = m.G1
	vy = 0
	aRU = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[408])))
	aRV = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[18])))
	aRW = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[1])))
	aRX = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[409])))
	lM = Fn11753(m, o2+893440, vy, aRU, vy, aRV, aRW, aRX)
	a = m.M
	if lM == vy {
		goto gJ
	}
	aRY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lM
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aRZ = m.G1
	aR0 = *(*int32)(unsafe.Add(a, uint32(aRZ)+uint32(_consts[52])))
	jf = Fn11754(m, aR0, b+52, -2147483647)
	a = m.M
	Tm = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < Tm {
		goto h8
	}
	Tn = Tm + -1
	*(*int32)(unsafe.Add(a, uint32(lM))) = Tn
	if Tn != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, lM)
	a = m.M
h8:
	if jf == 0 {
		goto gJ
	}
	aR1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR2 = m.G9
	aR3 = m.G1
	To = *(*int32)(unsafe.Add(a, uint32(aR3)+uint32(_consts[410])))
	if aR1 != aR2 {
		goto uw
	}
	aR4 = m.Env.PyDict_SetItem(m, d, To, jf)
	a = m.M
	Tp = aR4
ux:
	if 0 <= Tp {
		goto uy
	}
	eF = 0
	abZ = eF
	ab0 = eF
	ab1 = eF
	ab2 = eF
	ab3 = eF
	ab4 = eF
	ab5 = eF
	ab6 = jf
	ab7 = eF
	ab8 = eF
	goto gI
uw:
	aR5 = m.Env.PyObject_SetItem(m, d, To, jf)
	a = m.M
	Tp = aR5
	goto ux
uy:
	Tq = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < Tq {
		goto h9
	}
	Tr = Tq + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = Tr
	if Tr != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
h9:
	o3 = m.G1
	vz = 0
	aR6 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[411])))
	aR7 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[18])))
	aR8 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[1])))
	aR9 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[412])))
	lN = Fn11753(m, o3+893456, vz, aR6, vz, aR7, aR8, aR9)
	a = m.M
	if lN == vz {
		goto gL
	}
	aSa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lN
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aSb = m.G1
	aSc = *(*int32)(unsafe.Add(a, uint32(aSb)+uint32(_consts[52])))
	jg = Fn11754(m, aSc, b+52, -2147483647)
	a = m.M
	Ts = *(*int32)(unsafe.Add(a, uint32(lN)))
	if 1073741823 < Ts {
		goto ia
	}
	Tt = Ts + -1
	*(*int32)(unsafe.Add(a, uint32(lN))) = Tt
	if Tt != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, lN)
	a = m.M
ia:
	if jg == 0 {
		goto gL
	}
	aSd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aSe = m.G9
	aSf = m.G1
	Tu = *(*int32)(unsafe.Add(a, uint32(aSf)+uint32(_consts[413])))
	if aSd != aSe {
		goto uz
	}
	aSg = m.Env.PyDict_SetItem(m, d, Tu, jg)
	a = m.M
	Tv = aSg
uA:
	if 0 <= Tv {
		goto uB
	}
	eG = 0
	abP = eG
	abQ = eG
	abR = eG
	abS = eG
	abT = eG
	abU = eG
	abV = eG
	abW = jg
	abX = eG
	abY = eG
	goto gK
uz:
	aSh = m.Env.PyObject_SetItem(m, d, Tu, jg)
	a = m.M
	Tv = aSh
	goto uA
uB:
	Tw = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < Tw {
		goto ib
	}
	Tx = Tw + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = Tx
	if Tx != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
ib:
	aSi = m.G1
	aSj = *(*int32)(unsafe.Add(a, uint32(aSi)+uint32(_consts[364])))
	gl = Fn11752(m, ae, aSj, ac, d)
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
	aSk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gl)
	a = m.M
	Fn11757(m, af, gl)
	a = m.M
	Ty = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < Ty {
		goto ic
	}
	Tz = Ty + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = Tz
	if Tz != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ic:
	TA = m.G1
	aSl = *(*int32)(unsafe.Add(a, uint32(TA)+uint32(_consts[1])))
	aSm = *(*int32)(unsafe.Add(a, uint32(TA)+uint32(_consts[364])))
	aSn = m.Env.PyDict_SetItem(m, aSl, aSm, gl)
	a = m.M
	if !(0 <= aSn) {
		eH = 0
		afk = eH
		afl = eH
		afm = ac
		afn = eH
		afo = eH
		afp = eH
		afq = eH
		afr = eH
		afs = gl
		aft = ae
		afu = d
		afv = eH
		afw = eH
		goto ga
	}
	TB = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < TB {
		goto id
	}
	TC = TB + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = TC
	if TC != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
id:
	TD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < TD {
		goto ie
	}
	TE = TD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = TE
	if TE != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ie:
	TF = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < TF {
		goto ig
	}
	TG = TF + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = TG
	if TG != 0 {
		goto ig
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ig:
	TH = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < TH {
		goto ih
	}
	TI = TH + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = TI
	if TI != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
ih:
	aSo = m.G1
	aSp = *(*int32)(unsafe.Add(a, uint32(aSo)+uint32(_consts[364])))
	lO = Fn11756(m, aSp)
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
	T2 = cy
	T3 = cy
	T4 = lO
	T5 = cy
	T6 = cy
	T7 = cy
	T8 = cy
	T9 = cy
	Ua = cy
	Ub = cy
	Uc = cy
	Ud = cy
uD:
	wo = T2
	wp = T3
	wq = T4
	wr = T5
	ws = T6
	wt = T7
	wu = T8
	wv = T9
	ww = 0
	wx = Ua
	wy = Ub
	wz = Uc
	wA = Ud
	goto ae
uE:
	if ad == a2 {
		goto ii
	}
	aSr = m.G1
	aSs = m.Env.PyDict_SetItemString(m, v, aSr+88144, a2)
	a = m.M
	if 0 <= aSs {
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
	TJ = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 1073741823 < TJ {
		goto ij
	}
	TK = TJ + -1
	*(*int32)(unsafe.Add(a, uint32(lO))) = TK
	if TK != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, lO)
	a = m.M
ij:
	TL = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < TL {
		goto uF
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = TL + 1
uF:
	ad = Fn11749(m, a2)
	a = m.M
	if ad != 0 {
		goto uG
	}
	dl = 0
	TQ = dl
	TR = dl
	TS = a2
	TT = dl
	TU = dl
	TV = dl
	TW = dl
	TX = dl
	TY = dl
	TZ = dl
	T1 = dl
uH:
	T2 = TQ
	T3 = TR
	T4 = TS
	T5 = TT
	T6 = TU
	T7 = TV
	T8 = TW
	T9 = TX
	Ua = a2
	Ub = TY
	Uc = TZ
	Ud = T1
	goto uD
uG:
	TM = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < TM {
		goto ik
	}
	TN = TM + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = TN
	if TN != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
ik:
	ag = Fn11750(m, ad)
	a = m.M
	if ag == 0 {
		aam = 2207
		aan = 0
		aao = a2
		aap = ad
		goto sA
	}
	TO = m.G1
	TP = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[414])))
	aSq = *(*int32)(unsafe.Add(a, uint32(TO)+uint32(_consts[18])))
	v = Fn11751(m, ag, ad, TP, TP, aSq, 0)
	a = m.M
	if v != 0 {
		goto uE
	}
	eI = 0
	TQ = eI
	TR = eI
	TS = ag
	TT = eI
	TU = eI
	TV = eI
	TW = eI
	TX = eI
	TY = ad
	TZ = eI
	T1 = eI
	goto uH
ii:
	Ue = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < Ue {
		goto il
	}
	Uf = Ue + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = Uf
	if Uf != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
il:
	ah = m.Env.PyList_New(m, int32(0))
	a = m.M
	if ah == 0 {
		o4 = 0
		abK = o4
		abL = o4
		abM = o4
		abN = o4
		abO = o4
		goto gM
	}
	o5 = m.G1
	Ug = 0
	aSt = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[415])))
	aSu = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[18])))
	aSv = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[1])))
	aSw = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[416])))
	gm = Fn11753(m, o5+893472, Ug, aSt, Ug, aSu, aSv, aSw)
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
	aSx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gm)
	a = m.M
	aSy = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aSz = m.G9
	aSA = m.G1
	Uh = *(*int32)(unsafe.Add(a, uint32(aSA)+uint32(_consts[257])))
	if aSy != aSz {
		goto uI
	}
	aSB = m.Env.PyDict_SetItem(m, v, Uh, gm)
	a = m.M
	Ui = aSB
uJ:
	if 0 <= Ui {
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
	aSC = m.Env.PyObject_SetItem(m, v, Uh, gm)
	a = m.M
	Ui = aSC
	goto uJ
uK:
	Uj = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < Uj {
		goto im
	}
	Uk = Uj + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = Uk
	if Uk != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
im:
	vA = 2217
	aSD = m.G1
	aSE = *(*int32)(unsafe.Add(a, uint32(aSD)+uint32(_consts[12])))
	gn = Fn11756(m, aSE)
	a = m.M
	if gn == 0 {
		o6 = 0
		abw = o6
		abx = o6
		aby = o6
		abz = o6
		abA = o6
		goto gO
	}
	aSF = m.G1
	Ul = *(*int32)(unsafe.Add(a, uint32(aSF)+uint32(_consts[132])))
	aSG = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	Um = *(*int32)(unsafe.Add(a, uint32(aSG)+72))
	if Um == 0 {
		goto uL
	}
	aSH = m.T0[Um].(func(*base.Module, int32, int32) int32)(m, gn, Ul)
	a = m.M
	jh = aSH
uM:
	if jh != 0 {
		goto uN
	}
	gp = 0
	abB = gp
	abC = gp
	abD = gp
	abE = gp
	abF = gp
	abG = gp
	abH = gp
	abI = gn
	abJ = gp
	goto gN
uL:
	aSI = m.Env.PyObject_GetAttr(m, gn, Ul)
	a = m.M
	jh = aSI
	goto uM
uN:
	Un = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < Un {
		goto in
	}
	Uo = Un + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = Uo
	if Uo != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
in:
	o7 = m.G1
	Up = 0
	aSJ = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[417])))
	aSK = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[18])))
	aSL = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[1])))
	aSM = *(*int32)(unsafe.Add(a, uint32(o7)+uint32(_consts[418])))
	lP = Fn11753(m, o7+893488, Up, aSJ, Up, aSK, aSL, aSM)
	a = m.M
	if lP == 0 {
		sz = 0
		abw = sz
		abx = sz
		aby = jh
		abz = sz
		abA = sz
		goto gO
	}
	aSN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	ji = Fn11754(m, jh, b+52, -2147483647)
	a = m.M
	Uq = *(*int32)(unsafe.Add(a, uint32(lP)))
	if 1073741823 < Uq {
		goto io
	}
	Ur = Uq + -1
	*(*int32)(unsafe.Add(a, uint32(lP))) = Ur
	if Ur != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, lP)
	a = m.M
io:
	Us = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < Us {
		goto ip
	}
	Ut = Us + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = Ut
	if Ut != 0 {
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
	aSO = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aSP = m.G9
	aSQ = m.G1
	Uu = *(*int32)(unsafe.Add(a, uint32(aSQ)+uint32(_consts[156])))
	if aSO != aSP {
		goto uO
	}
	aSR = m.Env.PyDict_SetItem(m, v, Uu, ji)
	a = m.M
	Uv = aSR
uP:
	if 0 <= Uv {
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
	aSS = m.Env.PyObject_SetItem(m, v, Uu, ji)
	a = m.M
	Uv = aSS
	goto uP
uQ:
	Uw = *(*int32)(unsafe.Add(a, uint32(ji)))
	if 1073741823 < Uw {
		goto iq
	}
	Ux = Uw + -1
	*(*int32)(unsafe.Add(a, uint32(ji))) = Ux
	if Ux != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, ji)
	a = m.M
iq:
	o8 = m.G1
	Uy = 0
	aST = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[419])))
	aSU = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[18])))
	aSV = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[1])))
	aSW = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[420])))
	eM = Fn11753(m, o8+893504, Uy, aST, Uy, aSU, aSV, aSW)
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
	aSX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eM)
	a = m.M
	aSY = m.Env.PyList_Append(m, ah, eM)
	a = m.M
	aSZ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aS0 = m.G9
	aS1 = m.G1
	Uz = *(*int32)(unsafe.Add(a, uint32(aS1)+uint32(_consts[110])))
	if aSZ != aS0 {
		goto uR
	}
	aS2 = m.Env.PyDict_SetItem(m, v, Uz, eM)
	a = m.M
	UA = aS2
uS:
	if 0 <= UA {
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
	aS3 = m.Env.PyObject_SetItem(m, v, Uz, eM)
	a = m.M
	UA = aS3
	goto uS
uT:
	UB = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < UB {
		goto ir
	}
	UC = UB + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = UC
	if UC != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
ir:
	o9 = m.G1
	UD = 0
	aS4 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[421])))
	aS5 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[18])))
	aS6 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[1])))
	aS7 = *(*int32)(unsafe.Add(a, uint32(o9)+uint32(_consts[422])))
	gq = Fn11753(m, o9+893520, UD, aS4, UD, aS5, aS6, aS7)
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
	aS8 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gq)
	a = m.M
	aS9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aTa = m.G9
	aTb = m.G1
	UE = *(*int32)(unsafe.Add(a, uint32(aTb)+uint32(_consts[95])))
	if aS9 != aTa {
		goto uU
	}
	aTc = m.Env.PyDict_SetItem(m, v, UE, gq)
	a = m.M
	UF = aTc
uV:
	if 0 <= UF {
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
	aTd = m.Env.PyObject_SetItem(m, v, UE, gq)
	a = m.M
	UF = aTd
	goto uV
uW:
	UG = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < UG {
		goto is
	}
	UH = UG + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = UH
	if UH != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
is:
	pa = m.G1
	UI = 0
	aTe = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[423])))
	aTf = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[18])))
	aTg = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[1])))
	aTh = *(*int32)(unsafe.Add(a, uint32(pa)+uint32(_consts[424])))
	gr = Fn11753(m, pa+893536, UI, aTe, UI, aTf, aTg, aTh)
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
	aTi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gr)
	a = m.M
	aTj = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aTk = m.G9
	aTl = m.G1
	UJ = *(*int32)(unsafe.Add(a, uint32(aTl)+uint32(_consts[98])))
	if aTj != aTk {
		goto uX
	}
	aTm = m.Env.PyDict_SetItem(m, v, UJ, gr)
	a = m.M
	UK = aTm
uY:
	if 0 <= UK {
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
	aTn = m.Env.PyObject_SetItem(m, v, UJ, gr)
	a = m.M
	UK = aTn
	goto uY
uZ:
	UL = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < UL {
		goto it
	}
	UM = UL + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = UM
	if UM != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
it:
	pb = m.G1
	UN = 0
	aTo = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[425])))
	aTp = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[18])))
	aTq = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[1])))
	aTr = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[426])))
	gs = Fn11753(m, pb+893552, UN, aTo, UN, aTp, aTq, aTr)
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
	aTs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gs)
	a = m.M
	aTt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aTu = m.G9
	aTv = m.G1
	UO = *(*int32)(unsafe.Add(a, uint32(aTv)+uint32(_consts[113])))
	if aTt != aTu {
		goto u0
	}
	aTw = m.Env.PyDict_SetItem(m, v, UO, gs)
	a = m.M
	UP = aTw
u1:
	if 0 <= UP {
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
	aTx = m.Env.PyObject_SetItem(m, v, UO, gs)
	a = m.M
	UP = aTx
	goto u1
u2:
	UQ = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < UQ {
		goto iu
	}
	UR = UQ + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = UR
	if UR != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
iu:
	aTy = m.G1
	aTz = *(*int32)(unsafe.Add(a, uint32(aTy)+uint32(_consts[47])))
	gt = Fn11756(m, aTz)
	a = m.M
	if gt == 0 {
		pc = 0
		abr = pc
		abs = pc
		abt = pc
		abu = pc
		abv = pc
		goto gP
	}
	aTA = m.G1
	US = *(*int32)(unsafe.Add(a, uint32(aTA)+uint32(_consts[86])))
	aTB = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	UT = *(*int32)(unsafe.Add(a, uint32(aTB)+72))
	if UT == 0 {
		goto u3
	}
	aTC = m.T0[UT].(func(*base.Module, int32, int32) int32)(m, gt, US)
	a = m.M
	gu = aTC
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
	aTD = m.Env.PyObject_GetAttr(m, gt, US)
	a = m.M
	gu = aTD
	goto u4
u5:
	UU = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < UU {
		goto iv
	}
	UV = UU + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = UV
	if UV != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
iv:
	aTE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aTF = m.G9
	aTG = m.G1
	UW = *(*int32)(unsafe.Add(a, uint32(aTG)+uint32(_consts[86])))
	if aTE != aTF {
		goto u6
	}
	aTH = m.Env.PyDict_SetItem(m, v, UW, gu)
	a = m.M
	UX = aTH
u7:
	if 0 <= UX {
		goto u8
	}
	sA = 0
	abr = sA
	abs = sA
	abt = gu
	abu = sA
	abv = sA
	goto gP
u6:
	aTI = m.Env.PyObject_SetItem(m, v, UW, gu)
	a = m.M
	UX = aTI
	goto u7
u8:
	UY = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < UY {
		goto iw
	}
	UZ = UY + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = UZ
	if UZ != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
iw:
	pd = m.G1
	vB = 0
	aTJ = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[427])))
	aTK = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[18])))
	aTL = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[1])))
	aTM = *(*int32)(unsafe.Add(a, uint32(pd)+uint32(_consts[428])))
	lQ = Fn11753(m, pd+893568, vB, aTJ, vB, aTK, aTL, aTM)
	a = m.M
	if lQ == vB {
		goto gR
	}
	aTN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lQ
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aTO = m.G1
	aTP = *(*int32)(unsafe.Add(a, uint32(aTO)+uint32(_consts[52])))
	jj = Fn11754(m, aTP, b+52, -2147483647)
	a = m.M
	U0 = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if 1073741823 < U0 {
		goto ix
	}
	U1 = U0 + -1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = U1
	if U1 != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, lQ)
	a = m.M
ix:
	if jj == 0 {
		goto gR
	}
	aTQ = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aTR = m.G9
	aTS = m.G1
	U2 = *(*int32)(unsafe.Add(a, uint32(aTS)+uint32(_consts[294])))
	if aTQ != aTR {
		goto u9
	}
	aTT = m.Env.PyDict_SetItem(m, v, U2, jj)
	a = m.M
	U3 = aTT
va:
	if 0 <= U3 {
		goto vb
	}
	sB = 0
	abm = sB
	abn = sB
	abo = jj
	abp = sB
	abq = sB
	goto gQ
u9:
	aTU = m.Env.PyObject_SetItem(m, v, U2, jj)
	a = m.M
	U3 = aTU
	goto va
vb:
	U4 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < U4 {
		goto iy
	}
	U5 = U4 + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = U5
	if U5 != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
iy:
	pe = m.G1
	vC = 0
	aTV = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[429])))
	aTW = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[18])))
	aTX = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[1])))
	aTY = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[430])))
	lR = Fn11753(m, pe+893584, vC, aTV, vC, aTW, aTX, aTY)
	a = m.M
	if lR == vC {
		goto gT
	}
	aTZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lR
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aT0 = m.G1
	aT1 = *(*int32)(unsafe.Add(a, uint32(aT0)+uint32(_consts[52])))
	jk = Fn11754(m, aT1, b+52, -2147483647)
	a = m.M
	U6 = *(*int32)(unsafe.Add(a, uint32(lR)))
	if 1073741823 < U6 {
		goto iz
	}
	U7 = U6 + -1
	*(*int32)(unsafe.Add(a, uint32(lR))) = U7
	if U7 != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, lR)
	a = m.M
iz:
	if jk == 0 {
		goto gT
	}
	aT2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aT3 = m.G9
	aT4 = m.G1
	U8 = *(*int32)(unsafe.Add(a, uint32(aT4)+uint32(_consts[159])))
	if aT2 != aT3 {
		goto vc
	}
	aT5 = m.Env.PyDict_SetItem(m, v, U8, jk)
	a = m.M
	U9 = aT5
vd:
	if 0 <= U9 {
		goto ve
	}
	sC = 0
	abh = sC
	abi = sC
	abj = jk
	abk = sC
	abl = sC
	goto gS
vc:
	aT6 = m.Env.PyObject_SetItem(m, v, U8, jk)
	a = m.M
	U9 = aT6
	goto vd
ve:
	Va = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < Va {
		goto iA
	}
	Vb = Va + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = Vb
	if Vb != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
iA:
	pf = m.G1
	vD = 0
	aT7 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[431])))
	aT8 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[18])))
	aT9 = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[1])))
	aUa = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[432])))
	lS = Fn11753(m, pf+893600, vD, aT7, vD, aT8, aT9, aUa)
	a = m.M
	if lS == vD {
		goto gV
	}
	aUb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lS
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aUc = m.G1
	aUd = *(*int32)(unsafe.Add(a, uint32(aUc)+uint32(_consts[52])))
	jl = Fn11754(m, aUd, b+52, -2147483647)
	a = m.M
	Vc = *(*int32)(unsafe.Add(a, uint32(lS)))
	if 1073741823 < Vc {
		goto iB
	}
	Vd = Vc + -1
	*(*int32)(unsafe.Add(a, uint32(lS))) = Vd
	if Vd != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, lS)
	a = m.M
iB:
	if jl == 0 {
		goto gV
	}
	aUe = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aUf = m.G9
	aUg = m.G1
	Ve = *(*int32)(unsafe.Add(a, uint32(aUg)+uint32(_consts[162])))
	if aUe != aUf {
		goto vf
	}
	aUh = m.Env.PyDict_SetItem(m, v, Ve, jl)
	a = m.M
	Vf = aUh
vg:
	if 0 <= Vf {
		goto vh
	}
	sD = 0
	abc = sD
	abd = sD
	abe = jl
	abf = sD
	abg = sD
	goto gU
vf:
	aUi = m.Env.PyObject_SetItem(m, v, Ve, jl)
	a = m.M
	Vf = aUi
	goto vg
vh:
	Vg = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < Vg {
		goto iC
	}
	Vh = Vg + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = Vh
	if Vh != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
iC:
	pg = m.G1
	vE = 0
	aUj = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[433])))
	aUk = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[18])))
	aUl = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[1])))
	aUm = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[434])))
	lT = Fn11753(m, pg+893616, vE, aUj, vE, aUk, aUl, aUm)
	a = m.M
	if lT == vE {
		goto gX
	}
	aUn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lT
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aUo = m.G1
	aUp = *(*int32)(unsafe.Add(a, uint32(aUo)+uint32(_consts[52])))
	jm = Fn11754(m, aUp, b+52, -2147483647)
	a = m.M
	Vi = *(*int32)(unsafe.Add(a, uint32(lT)))
	if 1073741823 < Vi {
		goto iD
	}
	Vj = Vi + -1
	*(*int32)(unsafe.Add(a, uint32(lT))) = Vj
	if Vj != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, lT)
	a = m.M
iD:
	if jm == 0 {
		goto gX
	}
	aUq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aUr = m.G9
	aUs = m.G1
	Vk = *(*int32)(unsafe.Add(a, uint32(aUs)+uint32(_consts[165])))
	if aUq != aUr {
		goto vi
	}
	aUt = m.Env.PyDict_SetItem(m, v, Vk, jm)
	a = m.M
	Vl = aUt
vj:
	if 0 <= Vl {
		goto vk
	}
	sE = 0
	aa7 = sE
	aa8 = sE
	aa9 = jm
	aba = sE
	abb = sE
	goto gW
vi:
	aUu = m.Env.PyObject_SetItem(m, v, Vk, jm)
	a = m.M
	Vl = aUu
	goto vj
vk:
	Vm = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < Vm {
		goto iE
	}
	Vn = Vm + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = Vn
	if Vn != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
iE:
	ph = m.G1
	vF = 0
	aUv = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[435])))
	aUw = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[18])))
	aUx = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[1])))
	aUy = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[436])))
	lU = Fn11753(m, ph+893632, vF, aUv, vF, aUw, aUx, aUy)
	a = m.M
	if lU == vF {
		goto gZ
	}
	aUz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lU
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aUA = m.G1
	aUB = *(*int32)(unsafe.Add(a, uint32(aUA)+uint32(_consts[52])))
	jn = Fn11754(m, aUB, b+52, -2147483647)
	a = m.M
	Vo = *(*int32)(unsafe.Add(a, uint32(lU)))
	if 1073741823 < Vo {
		goto iF
	}
	Vp = Vo + -1
	*(*int32)(unsafe.Add(a, uint32(lU))) = Vp
	if Vp != 0 {
		goto iF
	}
	m.Env.X_Py_Dealloc(m, lU)
	a = m.M
iF:
	if jn == 0 {
		goto gZ
	}
	aUC = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aUD = m.G9
	aUE = m.G1
	Vq = *(*int32)(unsafe.Add(a, uint32(aUE)+uint32(_consts[218])))
	if aUC != aUD {
		goto vl
	}
	aUF = m.Env.PyDict_SetItem(m, v, Vq, jn)
	a = m.M
	Vr = aUF
vm:
	if 0 <= Vr {
		goto vn
	}
	sF = 0
	aa2 = sF
	aa3 = sF
	aa4 = jn
	aa5 = sF
	aa6 = sF
	goto gY
vl:
	aUG = m.Env.PyObject_SetItem(m, v, Vq, jn)
	a = m.M
	Vr = aUG
	goto vm
vn:
	Vs = *(*int32)(unsafe.Add(a, uint32(jn)))
	if 1073741823 < Vs {
		goto iG
	}
	Vt = Vs + -1
	*(*int32)(unsafe.Add(a, uint32(jn))) = Vt
	if Vt != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, jn)
	a = m.M
iG:
	pi = m.G1
	vG = 0
	aUH = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[437])))
	aUI = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[18])))
	aUJ = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[1])))
	aUK = *(*int32)(unsafe.Add(a, uint32(pi)+uint32(_consts[438])))
	jo = Fn11753(m, pi+893648, vG, aUH, vG, aUI, aUJ, aUK)
	a = m.M
	if jo == vG {
		goto g1
	}
	aUL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jo)
	a = m.M
	aUM = m.Env.PyList_Append(m, ah, jo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = jo
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aUN = m.G1
	aUO = *(*int32)(unsafe.Add(a, uint32(aUN)+uint32(_consts[52])))
	jp = Fn11754(m, aUO, b+52, -2147483647)
	a = m.M
	Vu = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < Vu {
		goto iH
	}
	Vv = Vu + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = Vv
	if Vv != 0 {
		goto iH
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
iH:
	if jp == 0 {
		goto g1
	}
	aUP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aUQ = m.G9
	aUR = m.G1
	Vw = *(*int32)(unsafe.Add(a, uint32(aUR)+uint32(_consts[221])))
	if aUP != aUQ {
		goto vo
	}
	aUS = m.Env.PyDict_SetItem(m, v, Vw, jp)
	a = m.M
	Vx = aUS
vp:
	if 0 <= Vx {
		goto vq
	}
	sG = 0
	aaX = sG
	aaY = sG
	aaZ = jp
	aa0 = sG
	aa1 = sG
	goto g0
vo:
	aUT = m.Env.PyObject_SetItem(m, v, Vw, jp)
	a = m.M
	Vx = aUT
	goto vp
vq:
	Vy = *(*int32)(unsafe.Add(a, uint32(jp)))
	if 1073741823 < Vy {
		goto iI
	}
	Vz = Vy + -1
	*(*int32)(unsafe.Add(a, uint32(jp))) = Vz
	if Vz != 0 {
		goto iI
	}
	m.Env.X_Py_Dealloc(m, jp)
	a = m.M
iI:
	aUU = m.G1
	aUV = *(*int32)(unsafe.Add(a, uint32(aUU)+uint32(_consts[414])))
	gv = Fn11752(m, ag, aUV, ad, v)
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
	aUW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gv)
	a = m.M
	Fn11757(m, ah, gv)
	a = m.M
	VA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < VA {
		goto iJ
	}
	VB = VA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = VB
	if VB != 0 {
		goto iJ
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
iJ:
	VC = m.G1
	aUX = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[1])))
	aUY = *(*int32)(unsafe.Add(a, uint32(VC)+uint32(_consts[414])))
	aUZ = m.Env.PyDict_SetItem(m, aUX, aUY, gv)
	a = m.M
	if !(0 <= aUZ) {
		sH = 0
		abK = sH
		abL = sH
		abM = gv
		abN = sH
		abO = sH
		goto gM
	}
	VD = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < VD {
		goto iK
	}
	VE = VD + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = VE
	if VE != 0 {
		goto iK
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
iK:
	VF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < VF {
		goto iL
	}
	VG = VF + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = VG
	if VG != 0 {
		goto iL
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
iL:
	VH = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < VH {
		goto iM
	}
	VI = VH + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = VI
	if VI != 0 {
		goto iM
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
iM:
	VJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < VJ {
		goto iN
	}
	VK = VJ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = VK
	if VK != 0 {
		goto iN
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
iN:
	aU0 = m.G1
	aU1 = *(*int32)(unsafe.Add(a, uint32(aU0)+uint32(_consts[336])))
	jq = Fn11756(m, aU1)
	a = m.M
	if jq == 0 {
		A = 1
		B = 2282
		goto b
	}
	aU2 = m.G1
	aU3 = *(*int32)(unsafe.Add(a, uint32(aU2)+uint32(_consts[123])))
	lV = Fn11756(m, aU3)
	a = m.M
	if lV == 0 {
		bH = 2282
		bI = 0
		bJ = jq
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = jq
	VL = 2282
	bf = m.Env.PyTuple_FromArray(m, b+48, int32(2))
	a = m.M
	if bf == 0 {
		aif = VL
		aig = lV
		aih = 0
		aii = jq
		goto fT
	}
	VM = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < VM {
		goto iO
	}
	VN = VM + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = VN
	if VN != 0 {
		goto iO
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
iO:
	VO = *(*int32)(unsafe.Add(a, uint32(lV)))
	if 1073741823 < VO {
		goto iP
	}
	VP = VO + -1
	*(*int32)(unsafe.Add(a, uint32(lV))) = VP
	if VP != 0 {
		goto iP
	}
	m.Env.X_Py_Dealloc(m, lV)
	a = m.M
iP:
	VQ = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < VQ {
		goto vr
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = VQ + 1
vr:
	aS = Fn11749(m, bf)
	a = m.M
	if aS == 0 {
		dt = 0
		wc = VL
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
	VR = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < VR {
		goto iQ
	}
	VS = VR + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = VS
	if VS != 0 {
		goto iQ
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
iQ:
	bg = Fn11750(m, aS)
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
	VT = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[439])))
	aU4 = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[18])))
	aU5 = *(*int32)(unsafe.Add(a, uint32(vI)+uint32(_consts[440])))
	aA = Fn11751(m, bg, aS, VT, VT, aU4, aU5)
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
	aU6 = m.G1
	aU7 = m.Env.PyDict_SetItemString(m, aA, aU6+88144, bf)
	a = m.M
	if !(0 <= aU7) {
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
	VU = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < VU {
		goto iR
	}
	VV = VU + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = VV
	if VV != 0 {
		goto iR
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
iR:
	aU8 = m.G1
	aU9 = *(*int32)(unsafe.Add(a, uint32(aU8)+uint32(_consts[364])))
	jr = Fn11756(m, aU9)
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
	aVa = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aVb = m.G9
	aVc = m.G1
	VW = *(*int32)(unsafe.Add(a, uint32(aVc)+uint32(_consts[171])))
	if aVa != aVb {
		goto vt
	}
	aVd = m.Env.PyDict_SetItem(m, aA, VW, jr)
	a = m.M
	VX = aVd
vu:
	if 0 <= VX {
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
	aVe = m.Env.PyObject_SetItem(m, aA, VW, jr)
	a = m.M
	VX = aVe
	goto vu
vv:
	VY = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < VY {
		goto iS
	}
	VZ = VY + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = VZ
	if VZ != 0 {
		goto iS
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
iS:
	pj = m.G1
	V0 = 0
	aVf = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[441])))
	aVg = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[18])))
	aVh = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[1])))
	aVi = *(*int32)(unsafe.Add(a, uint32(pj)+uint32(_consts[442])))
	eT = Fn11753(m, pj+893664, V0, aVf, V0, aVg, aVh, aVi)
	a = m.M
	if eT == 0 {
		dv = 0
		aaM = dv
		aaN = dv
		aaO = dv
		aaP = dv
		aaQ = dv
		aaR = dv
		aaS = dv
		aaT = dv
		aaU = dv
		aaV = dv
		goto g2
	}
	aVj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eT)
	a = m.M
	aVk = m.G1
	vJ = *(*int32)(unsafe.Add(a, uint32(aVk)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(eT)+64)) = vJ
	V1 = *(*int32)(unsafe.Add(a, uint32(vJ)))
	if 1073741823 < V1 {
		goto vw
	}
	*(*int32)(unsafe.Add(a, uint32(vJ))) = V1 + 1
vw:
	aVl = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aVm = m.G9
	aVn = m.G1
	V2 = *(*int32)(unsafe.Add(a, uint32(aVn)+uint32(_consts[257])))
	if aVl != aVm {
		goto vx
	}
	aVo = m.Env.PyDict_SetItem(m, aA, V2, eT)
	a = m.M
	V3 = aVo
vy:
	if 0 <= V3 {
		goto vz
	}
	eU = 0
	aaM = eU
	aaN = eU
	aaO = eU
	aaP = eU
	aaQ = eU
	aaR = eU
	aaS = eT
	aaT = eU
	aaU = eU
	aaV = eU
	goto g2
vx:
	aVp = m.Env.PyObject_SetItem(m, aA, V2, eT)
	a = m.M
	V3 = aVp
	goto vy
vz:
	V4 = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < V4 {
		goto iT
	}
	V5 = V4 + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = V5
	if V5 != 0 {
		goto iT
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
iT:
	pk = m.G1
	V6 = 0
	aVq = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[443])))
	aVr = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[18])))
	aVs = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[1])))
	aVt = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[444])))
	gx = Fn11753(m, pk+893680, V6, aVq, V6, aVr, aVs, aVt)
	a = m.M
	if gx == 0 {
		dw = 0
		aaC = dw
		aaD = dw
		aaE = dw
		aaF = dw
		aaG = dw
		aaH = dw
		aaI = dw
		aaJ = dw
		aaK = dw
		aaL = dw
		goto g3
	}
	aVu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gx)
	a = m.M
	aVv = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aVw = m.G9
	aVx = m.G1
	V7 = *(*int32)(unsafe.Add(a, uint32(aVx)+uint32(_consts[131])))
	if aVv != aVw {
		goto vA
	}
	aVy = m.Env.PyDict_SetItem(m, aA, V7, gx)
	a = m.M
	V8 = aVy
vB:
	if 0 <= V8 {
		goto vC
	}
	eV = 0
	aaC = eV
	aaD = eV
	aaE = eV
	aaF = eV
	aaG = eV
	aaH = eV
	aaI = gx
	aaJ = eV
	aaK = eV
	aaL = eV
	goto g3
vA:
	aVz = m.Env.PyObject_SetItem(m, aA, V7, gx)
	a = m.M
	V8 = aVz
	goto vB
vC:
	V9 = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < V9 {
		goto iU
	}
	Wa = V9 + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = Wa
	if Wa != 0 {
		goto iU
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
iU:
	pl = m.G1
	vK = 0
	aVA = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[445])))
	aVB = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[18])))
	aVC = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[1])))
	aVD = *(*int32)(unsafe.Add(a, uint32(pl)+uint32(_consts[446])))
	lW = Fn11753(m, pl+893696, vK, aVA, vK, aVB, aVC, aVD)
	a = m.M
	if lW == vK {
		goto g5
	}
	aVE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, lW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = lW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aVF = m.G1
	aVG = *(*int32)(unsafe.Add(a, uint32(aVF)+uint32(_consts[52])))
	js = Fn11754(m, aVG, b+52, -2147483647)
	a = m.M
	Wb = *(*int32)(unsafe.Add(a, uint32(lW)))
	if 1073741823 < Wb {
		goto iV
	}
	Wc = Wb + -1
	*(*int32)(unsafe.Add(a, uint32(lW))) = Wc
	if Wc != 0 {
		goto iV
	}
	m.Env.X_Py_Dealloc(m, lW)
	a = m.M
iV:
	if js == 0 {
		goto g5
	}
	aVH = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aVI = m.G9
	aVJ = m.G1
	Wd = *(*int32)(unsafe.Add(a, uint32(aVJ)+uint32(_consts[396])))
	if aVH != aVI {
		goto vD
	}
	aVK = m.Env.PyDict_SetItem(m, aA, Wd, js)
	a = m.M
	We = aVK
vE:
	if 0 <= We {
		goto vF
	}
	eW = 0
	aas = eW
	aat = eW
	aau = eW
	aav = eW
	aaw = eW
	aax = eW
	aay = js
	aaz = eW
	aaA = eW
	aaB = eW
	goto g4
vD:
	aVL = m.Env.PyObject_SetItem(m, aA, Wd, js)
	a = m.M
	We = aVL
	goto vE
vF:
	Wf = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < Wf {
		goto iW
	}
	Wg = Wf + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = Wg
	if Wg != 0 {
		goto iW
	}
	m.Env.X_Py_Dealloc(m, js)
	a = m.M
iW:
	aVM = m.G1
	aVN = *(*int32)(unsafe.Add(a, uint32(aVM)+uint32(_consts[439])))
	jt = Fn11752(m, bg, aVN, aS, aA)
	a = m.M
	if jt == 0 {
		pm = 0
		aiy = sI
		aiz = pm
		aiA = pm
		aiB = bg
		aiC = aA
		aiD = pm
		aiE = pm
		aiF = pm
		aiG = aS
		goto fQ
	}
	aVO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jt)
	a = m.M
	Wh = m.G1
	aVP = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[1])))
	aVQ = *(*int32)(unsafe.Add(a, uint32(Wh)+uint32(_consts[439])))
	aVR = m.Env.PyDict_SetItem(m, aVP, aVQ, jt)
	a = m.M
	if !(0 <= aVR) {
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
	Wi = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < Wi {
		goto iX
	}
	Wj = Wi + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = Wj
	if Wj != 0 {
		goto iX
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
iX:
	Wk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < Wk {
		goto iY
	}
	Wl = Wk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = Wl
	if Wl != 0 {
		goto iY
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
iY:
	Wm = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < Wm {
		goto iZ
	}
	Wn = Wm + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = Wn
	if Wn != 0 {
		goto iZ
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
iZ:
	Wo = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Wo {
		goto i0
	}
	Wp = Wo + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = Wp
	if Wp != 0 {
		goto i0
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
i0:
	vL = 0
	vM = m.G1
	aVS = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[4])))
	Wq = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[447])))
	aVT = *(*int32)(unsafe.Add(a, uint32(vM)+uint32(_consts[18])))
	x = Fn11751(m, vL, aVS, Wq, Wq, aVT, vL)
	a = m.M
	if x == 0 {
		A = 1
		B = 2374
		goto b
	}
	aVU = m.G1
	aVV = *(*int32)(unsafe.Add(a, uint32(aVU)+uint32(_consts[439])))
	pn = Fn11756(m, aVV)
	a = m.M
	if pn == 0 {
		aar = vL
		goto g6
	}
	Wr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Wr
	aVW = m.G1
	aVX = *(*int32)(unsafe.Add(a, uint32(aVW)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aVX
	ju = Fn11754(m, pn, b+52, -2147483647)
	a = m.M
	Ws = *(*int32)(unsafe.Add(a, uint32(pn)))
	if 1073741823 < Ws {
		goto i1
	}
	Wt = Ws + -1
	*(*int32)(unsafe.Add(a, uint32(pn))) = Wt
	if Wt != 0 {
		goto i1
	}
	m.Env.X_Py_Dealloc(m, pn)
	a = m.M
i1:
	if ju == 0 {
		aar = Wr
		goto g6
	}
	aVY = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aVZ = m.G9
	aV0 = m.G1
	Wu = *(*int32)(unsafe.Add(a, uint32(aV0)+uint32(_consts[311])))
	if aVY != aVZ {
		goto vG
	}
	aV1 = m.Env.PyDict_SetItem(m, x, Wu, ju)
	a = m.M
	Wv = aV1
vH:
	Ww = 0
	if Ww <= Wv {
		goto vI
	}
	v8 = 2376
	v9 = ju
	wa = Ww
	goto ag
vG:
	aV2 = m.Env.PyObject_SetItem(m, x, Wu, ju)
	a = m.M
	Wv = aV2
	goto vH
vI:
	Wx = *(*int32)(unsafe.Add(a, uint32(ju)))
	if 1073741823 < Wx {
		goto i2
	}
	Wy = Wx + -1
	*(*int32)(unsafe.Add(a, uint32(ju))) = Wy
	if Wy != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, ju)
	a = m.M
i2:
	Wz = 2378
	aV3 = m.G1
	aV4 = *(*int32)(unsafe.Add(a, uint32(aV3)+uint32(_consts[439])))
	po = Fn11756(m, aV4)
	a = m.M
	if po == 0 {
		jJ = Wz
		jK = x
		goto u
	}
	WA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = WA
	aV5 = m.G1
	aV6 = *(*int32)(unsafe.Add(a, uint32(aV5)+uint32(_consts[449])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV6
	jv = Fn11754(m, po, b+52, -2147483647)
	a = m.M
	WB = *(*int32)(unsafe.Add(a, uint32(po)))
	if 1073741823 < WB {
		goto i3
	}
	WC = WB + -1
	*(*int32)(unsafe.Add(a, uint32(po))) = WC
	if WC != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, po)
	a = m.M
i3:
	if jv == 0 {
		bH = Wz
		bI = WA
		bJ = x
		goto k
	}
	aV7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aV8 = m.G9
	aV9 = m.G1
	WD = *(*int32)(unsafe.Add(a, uint32(aV9)+uint32(_consts[315])))
	if aV7 != aV8 {
		goto vJ
	}
	aWa = m.Env.PyDict_SetItem(m, x, WD, jv)
	a = m.M
	WE = aWa
vK:
	WF = 0
	if WF <= WE {
		goto vL
	}
	v8 = 2378
	v9 = jv
	wa = WF
	goto ag
u:
	bH = jJ
	bI = 0
	bJ = jK
	goto k
vJ:
	aWb = m.Env.PyObject_SetItem(m, x, WD, jv)
	a = m.M
	WE = aWb
	goto vK
vL:
	WG = *(*int32)(unsafe.Add(a, uint32(jv)))
	if 1073741823 < WG {
		goto i4
	}
	WH = WG + -1
	*(*int32)(unsafe.Add(a, uint32(jv))) = WH
	if WH != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, jv)
	a = m.M
i4:
	WI = 2383
	aWc = m.G1
	aWd = *(*int32)(unsafe.Add(a, uint32(aWc)+uint32(_consts[439])))
	pp = Fn11756(m, aWd)
	a = m.M
	if pp == 0 {
		jJ = WI
		jK = x
		goto u
	}
	WJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = WJ
	aWe = m.G1
	aWf = *(*int32)(unsafe.Add(a, uint32(aWe)+uint32(_consts[450])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWf
	a3 = Fn11754(m, pp, b+52, -2147483647)
	a = m.M
	WK = *(*int32)(unsafe.Add(a, uint32(pp)))
	if 1073741823 < WK {
		goto i5
	}
	WL = WK + -1
	*(*int32)(unsafe.Add(a, uint32(pp))) = WL
	if WL != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, pp)
	a = m.M
i5:
	if a3 == 0 {
		bH = WI
		bI = WJ
		bJ = x
		goto k
	}
	WM = 2384
	aWg = m.G1
	aWh = *(*int32)(unsafe.Add(a, uint32(aWg)+uint32(_consts[439])))
	pq = Fn11756(m, aWh)
	a = m.M
	if pq == 0 {
		v8 = WM
		v9 = a3
		wa = 0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWi = m.G1
	aWj = *(*int32)(unsafe.Add(a, uint32(aWi)+uint32(_consts[451])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWj
	bm = Fn11754(m, pq, b+52, -2147483647)
	a = m.M
	WN = *(*int32)(unsafe.Add(a, uint32(pq)))
	if 1073741823 < WN {
		goto i6
	}
	WO = WN + -1
	*(*int32)(unsafe.Add(a, uint32(pq))) = WO
	if WO != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, pq)
	a = m.M
i6:
	if bm == 0 {
		sJ = 0
		aij = WM
		aik = sJ
		ail = sJ
		aim = a3
		ain = sJ
		aio = sJ
		aip = x
		goto fS
	}
	aWk = m.G1
	aWl = *(*int32)(unsafe.Add(a, uint32(aWk)+uint32(_consts[439])))
	pr = Fn11756(m, aWl)
	a = m.M
	if pr == 0 {
		goto i7
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWm = m.G1
	aWn = *(*int32)(unsafe.Add(a, uint32(aWm)+uint32(_consts[452])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWn
	bE = Fn11754(m, pr, b+52, -2147483647)
	a = m.M
	WP = *(*int32)(unsafe.Add(a, uint32(pr)))
	if 1073741823 < WP {
		goto i8
	}
	WQ = WP + -1
	*(*int32)(unsafe.Add(a, uint32(pr))) = WQ
	if WQ != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, pr)
	a = m.M
i8:
	if bE == 0 {
		goto i7
	}
	aWo = m.G1
	aWp = *(*int32)(unsafe.Add(a, uint32(aWo)+uint32(_consts[439])))
	ps = Fn11756(m, aWp)
	a = m.M
	if ps == 0 {
		goto i9
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWq = m.G1
	aWr = *(*int32)(unsafe.Add(a, uint32(aWq)+uint32(_consts[453])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWr
	bX = Fn11754(m, ps, b+52, -2147483647)
	a = m.M
	WR = *(*int32)(unsafe.Add(a, uint32(ps)))
	if 1073741823 < WR {
		goto ja
	}
	WS = WR + -1
	*(*int32)(unsafe.Add(a, uint32(ps))) = WS
	if WS != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, ps)
	a = m.M
ja:
	if bX == 0 {
		goto i9
	}
	aWs = m.G1
	aWt = *(*int32)(unsafe.Add(a, uint32(aWs)+uint32(_consts[439])))
	pt = Fn11756(m, aWt)
	a = m.M
	if pt == 0 {
		goto jb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWu = m.G1
	aWv = *(*int32)(unsafe.Add(a, uint32(aWu)+uint32(_consts[454])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWv
	cA = Fn11754(m, pt, b+52, -2147483647)
	a = m.M
	WT = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < WT {
		goto jc
	}
	WU = WT + -1
	*(*int32)(unsafe.Add(a, uint32(pt))) = WU
	if WU != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, pt)
	a = m.M
jc:
	if cA == 0 {
		goto jb
	}
	aWw = m.G1
	aWx = *(*int32)(unsafe.Add(a, uint32(aWw)+uint32(_consts[439])))
	pu = Fn11756(m, aWx)
	a = m.M
	if pu == 0 {
		goto jd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWy = m.G1
	aWz = *(*int32)(unsafe.Add(a, uint32(aWy)+uint32(_consts[455])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWz
	dy = Fn11754(m, pu, b+52, -2147483647)
	a = m.M
	WV = *(*int32)(unsafe.Add(a, uint32(pu)))
	if 1073741823 < WV {
		goto je
	}
	WW = WV + -1
	*(*int32)(unsafe.Add(a, uint32(pu))) = WW
	if WW != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, pu)
	a = m.M
je:
	if dy == 0 {
		goto jd
	}
	aWA = m.G1
	aWB = *(*int32)(unsafe.Add(a, uint32(aWA)+uint32(_consts[439])))
	pv = Fn11756(m, aWB)
	a = m.M
	if pv == 0 {
		goto jf
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWC = m.G1
	aWD = *(*int32)(unsafe.Add(a, uint32(aWC)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWD
	eX = Fn11754(m, pv, b+52, -2147483647)
	a = m.M
	WX = *(*int32)(unsafe.Add(a, uint32(pv)))
	if 1073741823 < WX {
		goto jg
	}
	WY = WX + -1
	*(*int32)(unsafe.Add(a, uint32(pv))) = WY
	if WY != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, pv)
	a = m.M
jg:
	if eX == 0 {
		goto jf
	}
	aWE = m.G1
	aWF = *(*int32)(unsafe.Add(a, uint32(aWE)+uint32(_consts[439])))
	pw = Fn11756(m, aWF)
	a = m.M
	if pw == 0 {
		goto jh
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWG = m.G1
	aWH = *(*int32)(unsafe.Add(a, uint32(aWG)+uint32(_consts[457])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWH
	gy = Fn11754(m, pw, b+52, -2147483647)
	a = m.M
	WZ = *(*int32)(unsafe.Add(a, uint32(pw)))
	if 1073741823 < WZ {
		goto ji
	}
	W0 = WZ + -1
	*(*int32)(unsafe.Add(a, uint32(pw))) = W0
	if W0 != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, pw)
	a = m.M
ji:
	if gy == 0 {
		goto jh
	}
	W1 = 2393
	aWI = m.G1
	aWJ = *(*int32)(unsafe.Add(a, uint32(aWI)+uint32(_consts[439])))
	px = Fn11756(m, aWJ)
	a = m.M
	if px != 0 {
		goto vM
	}
	lX = 0
	v1 = W1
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
	aWK = m.G1
	aWL = *(*int32)(unsafe.Add(a, uint32(aWK)+uint32(_consts[458])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWL
	gz = Fn11754(m, px, b+52, -2147483647)
	a = m.M
	W2 = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < W2 {
		goto jk
	}
	W3 = W2 + -1
	*(*int32)(unsafe.Add(a, uint32(px))) = W3
	if W3 != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, px)
	a = m.M
jk:
	if gz == 0 {
		lY = 0
		v1 = W1
		v2 = lY
		v3 = lY
		v4 = lY
		v5 = lY
		v6 = lY
		v7 = lY
		goto jj
	}
	aWM = m.G1
	aWN = *(*int32)(unsafe.Add(a, uint32(aWM)+uint32(_consts[439])))
	py = Fn11756(m, aWN)
	a = m.M
	if py == 0 {
		goto jl
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aWO = m.G1
	aWP = *(*int32)(unsafe.Add(a, uint32(aWO)+uint32(_consts[459])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWP
	jw = Fn11754(m, py, b+52, -2147483647)
	a = m.M
	W4 = *(*int32)(unsafe.Add(a, uint32(py)))
	if 1073741823 < W4 {
		goto jm
	}
	W5 = W4 + -1
	*(*int32)(unsafe.Add(a, uint32(py))) = W5
	if W5 != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, py)
	a = m.M
jm:
	if jw == 0 {
		goto jl
	}
	aWQ = m.G1
	aWR = *(*int32)(unsafe.Add(a, uint32(aWQ)+uint32(_consts[439])))
	pz = Fn11756(m, aWR)
	a = m.M
	if pz != 0 {
		goto vN
	}
	sK = 0
	W8 = sK
	W9 = sK
	Xa = sK
	Xb = sK
vO:
	gQ = 2395
	gR = W8
	gS = W9
	gT = Xa
	gU = gy
	gV = a3
	gW = Xb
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
	jx = Fn11760(m, b+48, 11)
	a = m.M
	if jx != 0 {
		goto vQ
	}
	Xc = 0
	v1 = 2382
	v2 = lZ
	v3 = Xc
	v4 = Xc
	v5 = vN
	v6 = gz
	v7 = jw
	goto jj
vN:
	vN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = vN
	aWS = m.G1
	aWT = *(*int32)(unsafe.Add(a, uint32(aWS)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aWT
	lZ = Fn11754(m, pz, b+52, -2147483647)
	a = m.M
	W6 = *(*int32)(unsafe.Add(a, uint32(pz)))
	if 1073741823 < W6 {
		goto jn
	}
	W7 = W6 + -1
	*(*int32)(unsafe.Add(a, uint32(pz))) = W7
	if W7 != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, pz)
	a = m.M
jn:
	if lZ != 0 {
		goto vP
	}
	vO = 0
	W8 = vO
	W9 = vO
	Xa = vO
	Xb = vN
	goto vO
vQ:
	Xd = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < Xd {
		goto jo
	}
	Xe = Xd + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = Xe
	if Xe != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
jo:
	Xf = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Xf {
		goto jp
	}
	Xg = Xf + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = Xg
	if Xg != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
jp:
	Xh = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Xh {
		goto jq
	}
	Xi = Xh + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = Xi
	if Xi != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
jq:
	Xj = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < Xj {
		goto jr
	}
	Xk = Xj + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = Xk
	if Xk != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
jr:
	Xl = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < Xl {
		goto js
	}
	Xm = Xl + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = Xm
	if Xm != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
js:
	Xn = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < Xn {
		goto jt
	}
	Xo = Xn + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = Xo
	if Xo != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
jt:
	Xp = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < Xp {
		goto ju
	}
	Xq = Xp + -1
	*(*int32)(unsafe.Add(a, uint32(eX))) = Xq
	if Xq != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
ju:
	Xr = *(*int32)(unsafe.Add(a, uint32(gy)))
	if 1073741823 < Xr {
		goto jv
	}
	Xs = Xr + -1
	*(*int32)(unsafe.Add(a, uint32(gy))) = Xs
	if Xs != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, gy)
	a = m.M
jv:
	Xt = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < Xt {
		goto jw
	}
	Xu = Xt + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = Xu
	if Xu != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
jw:
	Xv = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < Xv {
		goto jx
	}
	Xw = Xv + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = Xw
	if Xw != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
jx:
	Xx = *(*int32)(unsafe.Add(a, uint32(lZ)))
	if 1073741823 < Xx {
		goto jy
	}
	Xy = Xx + -1
	*(*int32)(unsafe.Add(a, uint32(lZ))) = Xy
	if Xy != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, lZ)
	a = m.M
jy:
	aWU = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aWV = m.G9
	aWW = m.G1
	Xz = *(*int32)(unsafe.Add(a, uint32(aWW)+uint32(_consts[223])))
	if aWU != aWV {
		goto vR
	}
	aWX = m.Env.PyDict_SetItem(m, x, Xz, jx)
	a = m.M
	XA = aWX
vS:
	XB = 0
	if XB <= XA {
		goto vT
	}
	aaj = 2382
	aak = jx
	aal = XB
vU:
	cC = 0
	me = aaj
	mf = aak
	mg = cC
	mh = cC
	mi = cC
	mj = cC
	mk = aal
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
	aWY = m.Env.PyObject_SetItem(m, x, Xz, jx)
	a = m.M
	XA = aWY
	goto vS
vT:
	XC = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < XC {
		goto jz
	}
	XD = XC + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = XD
	if XD != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
jz:
	XE = 2399
	aWZ = m.G1
	aW0 = *(*int32)(unsafe.Add(a, uint32(aWZ)+uint32(_consts[439])))
	pA = Fn11756(m, aW0)
	a = m.M
	if pA == 0 {
		jJ = XE
		jK = x
		goto u
	}
	XF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = XF
	aW1 = m.G1
	aW2 = *(*int32)(unsafe.Add(a, uint32(aW1)+uint32(_consts[460])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW2
	bY = Fn11754(m, pA, b+52, -2147483647)
	a = m.M
	XG = *(*int32)(unsafe.Add(a, uint32(pA)))
	if 1073741823 < XG {
		goto jA
	}
	XH = XG + -1
	*(*int32)(unsafe.Add(a, uint32(pA))) = XH
	if XH != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, pA)
	a = m.M
jA:
	if bY == 0 {
		bH = XE
		bI = XF
		bJ = x
		goto k
	}
	XI = 2400
	aW3 = m.G1
	aW4 = *(*int32)(unsafe.Add(a, uint32(aW3)+uint32(_consts[439])))
	pB = Fn11756(m, aW4)
	a = m.M
	if pB == 0 {
		aaj = XI
		aak = bY
		aal = 0
		goto vU
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aW5 = m.G1
	aW6 = *(*int32)(unsafe.Add(a, uint32(aW5)+uint32(_consts[461])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aW6
	dz = Fn11754(m, pB, b+52, -2147483647)
	a = m.M
	XJ = *(*int32)(unsafe.Add(a, uint32(pB)))
	if 1073741823 < XJ {
		goto jB
	}
	XK = XJ + -1
	*(*int32)(unsafe.Add(a, uint32(pB))) = XK
	if XK != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, pB)
	a = m.M
jB:
	if dz == 0 {
		bZ = 0
		me = XI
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
	aW7 = m.G1
	aW8 = *(*int32)(unsafe.Add(a, uint32(aW7)+uint32(_consts[439])))
	pC = Fn11756(m, aW8)
	a = m.M
	if pC == 0 {
		goto jC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aW9 = m.G1
	aXa = *(*int32)(unsafe.Add(a, uint32(aW9)+uint32(_consts[462])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXa
	eY = Fn11754(m, pC, b+52, -2147483647)
	a = m.M
	XL = *(*int32)(unsafe.Add(a, uint32(pC)))
	if 1073741823 < XL {
		goto jD
	}
	XM = XL + -1
	*(*int32)(unsafe.Add(a, uint32(pC))) = XM
	if XM != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, pC)
	a = m.M
jD:
	if eY == 0 {
		goto jC
	}
	aXb = m.G1
	aXc = *(*int32)(unsafe.Add(a, uint32(aXb)+uint32(_consts[439])))
	pD = Fn11756(m, aXc)
	a = m.M
	if pD == 0 {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXd = m.G1
	aXe = *(*int32)(unsafe.Add(a, uint32(aXd)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXe
	gA = Fn11754(m, pD, b+52, -2147483647)
	a = m.M
	XN = *(*int32)(unsafe.Add(a, uint32(pD)))
	if 1073741823 < XN {
		goto jF
	}
	XO = XN + -1
	*(*int32)(unsafe.Add(a, uint32(pD))) = XO
	if XO != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, pD)
	a = m.M
jF:
	if gA == 0 {
		goto jE
	}
	aXf = m.G1
	aXg = *(*int32)(unsafe.Add(a, uint32(aXf)+uint32(_consts[439])))
	pE = Fn11756(m, aXg)
	a = m.M
	if pE == 0 {
		goto jG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXh = m.G1
	aXi = *(*int32)(unsafe.Add(a, uint32(aXh)+uint32(_consts[464])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXi
	jy = Fn11754(m, pE, b+52, -2147483647)
	a = m.M
	XP = *(*int32)(unsafe.Add(a, uint32(pE)))
	if 1073741823 < XP {
		goto jH
	}
	XQ = XP + -1
	*(*int32)(unsafe.Add(a, uint32(pE))) = XQ
	if XQ != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, pE)
	a = m.M
jH:
	if jy == 0 {
		goto jG
	}
	aXj = m.G1
	aXk = *(*int32)(unsafe.Add(a, uint32(aXj)+uint32(_consts[439])))
	pF = Fn11756(m, aXk)
	a = m.M
	if pF != 0 {
		goto vV
	}
	XR = 0
	XU = XR
	XV = XR
vW:
	eZ = 0
	E = 2404
	z = bY
	F = eZ
	G = XU
	H = eZ
	I = gA
	J = XV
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
	jz = Fn11760(m, b+48, 6)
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
	aXl = m.G1
	aXm = *(*int32)(unsafe.Add(a, uint32(aXl)+uint32(_consts[465])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXm
	l1 = Fn11754(m, pF, b+52, -2147483647)
	a = m.M
	XS = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 1073741823 < XS {
		goto jI
	}
	XT = XS + -1
	*(*int32)(unsafe.Add(a, uint32(pF))) = XT
	if XT != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, pF)
	a = m.M
jI:
	if l1 != 0 {
		goto vX
	}
	XU = 0
	XV = vP
	goto vW
vY:
	XW = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < XW {
		goto jJ
	}
	XX = XW + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = XX
	if XX != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
jJ:
	XY = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < XY {
		goto jK
	}
	XZ = XY + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = XZ
	if XZ != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
jK:
	X0 = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < X0 {
		goto jL
	}
	X1 = X0 + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = X1
	if X1 != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
jL:
	X2 = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < X2 {
		goto jM
	}
	X3 = X2 + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = X3
	if X3 != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
jM:
	X4 = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < X4 {
		goto jN
	}
	X5 = X4 + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = X5
	if X5 != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, jy)
	a = m.M
jN:
	X6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < X6 {
		goto jO
	}
	X7 = X6 + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = X7
	if X7 != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
jO:
	aXn = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aXo = m.G9
	aXp = m.G1
	X8 = *(*int32)(unsafe.Add(a, uint32(aXp)+uint32(_consts[332])))
	if aXn != aXo {
		goto vZ
	}
	aXq = m.Env.PyDict_SetItem(m, x, X8, jz)
	a = m.M
	X9 = aXq
v0:
	if 0 <= X9 {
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
	aXr = m.Env.PyObject_SetItem(m, x, X8, jz)
	a = m.M
	X9 = aXr
	goto v0
v1:
	Ya = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < Ya {
		goto jQ
	}
	Yb = Ya + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = Yb
	if Yb != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
jQ:
	Yc = 2408
	aXs = m.G1
	aXt = *(*int32)(unsafe.Add(a, uint32(aXs)+uint32(_consts[439])))
	pG = Fn11756(m, aXt)
	a = m.M
	if pG == 0 {
		jJ = Yc
		jK = x
		goto u
	}
	Yd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Yd
	aXu = m.G1
	aXv = *(*int32)(unsafe.Add(a, uint32(aXu)+uint32(_consts[466])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXv
	aT = Fn11754(m, pG, b+52, -2147483647)
	a = m.M
	Ye = *(*int32)(unsafe.Add(a, uint32(pG)))
	if 1073741823 < Ye {
		goto jR
	}
	Yf = Ye + -1
	*(*int32)(unsafe.Add(a, uint32(pG))) = Yf
	if Yf != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, pG)
	a = m.M
jR:
	if aT == 0 {
		bH = Yc
		bI = Yd
		bJ = x
		goto k
	}
	Yg = 2408
	aXw = m.G1
	aXx = *(*int32)(unsafe.Add(a, uint32(aXw)+uint32(_consts[439])))
	pH = Fn11756(m, aXx)
	a = m.M
	if pH == 0 {
		vY = Yg
		vZ = aT
		goto jP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXy = m.G1
	aXz = *(*int32)(unsafe.Add(a, uint32(aXy)+uint32(_consts[467])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXz
	a4 = Fn11754(m, pH, b+52, -2147483647)
	a = m.M
	Yh = *(*int32)(unsafe.Add(a, uint32(pH)))
	if 1073741823 < Yh {
		goto jS
	}
	Yi = Yh + -1
	*(*int32)(unsafe.Add(a, uint32(pH))) = Yi
	if Yi != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, pH)
	a = m.M
jS:
	if a4 == 0 {
		vY = Yg
		vZ = aT
		goto jP
	}
	aXA = m.G1
	aXB = *(*int32)(unsafe.Add(a, uint32(aXA)+uint32(_consts[439])))
	pI = Fn11756(m, aXB)
	a = m.M
	if pI == 0 {
		goto jT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXC = m.G1
	aXD = *(*int32)(unsafe.Add(a, uint32(aXC)+uint32(_consts[468])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXD
	bh = Fn11754(m, pI, b+52, -2147483647)
	a = m.M
	Yj = *(*int32)(unsafe.Add(a, uint32(pI)))
	if 1073741823 < Yj {
		goto jU
	}
	Yk = Yj + -1
	*(*int32)(unsafe.Add(a, uint32(pI))) = Yk
	if Yk != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, pI)
	a = m.M
jU:
	if bh == 0 {
		goto jT
	}
	aXE = m.G1
	aXF = *(*int32)(unsafe.Add(a, uint32(aXE)+uint32(_consts[439])))
	pJ = Fn11756(m, aXF)
	a = m.M
	if pJ != 0 {
		goto v2
	}
	Yl = 0
	aah = Yl
	aai = Yl
v3:
	jH = 0
	alN = 2409
	alO = jH
	alP = aah
	alQ = jH
	alR = bh
	alS = aai
	alT = jH
	alU = jH
	alV = jH
	alW = a4
	alX = jH
	alY = x
	alZ = aT
	al0 = jH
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
	aXG = m.G1
	aXH = *(*int32)(unsafe.Add(a, uint32(aXG)+uint32(_consts[469])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXH
	bn = Fn11754(m, pJ, b+52, -2147483647)
	a = m.M
	Ym = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if 1073741823 < Ym {
		goto jV
	}
	Yn = Ym + -1
	*(*int32)(unsafe.Add(a, uint32(pJ))) = Yn
	if Yn != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, pJ)
	a = m.M
jV:
	if bn == 0 {
		Yo = 0
		aah = Yo
		aai = Yo
		goto v3
	}
	aXI = m.G1
	aXJ = *(*int32)(unsafe.Add(a, uint32(aXI)+uint32(_consts[439])))
	pK = Fn11756(m, aXJ)
	a = m.M
	if pK == 0 {
		goto jW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXK = m.G1
	aXL = *(*int32)(unsafe.Add(a, uint32(aXK)+uint32(_consts[470])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXL
	bo = Fn11754(m, pK, b+52, -2147483647)
	a = m.M
	Yp = *(*int32)(unsafe.Add(a, uint32(pK)))
	if 1073741823 < Yp {
		goto jX
	}
	Yq = Yp + -1
	*(*int32)(unsafe.Add(a, uint32(pK))) = Yq
	if Yq != 0 {
		goto jX
	}
	m.Env.X_Py_Dealloc(m, pK)
	a = m.M
jX:
	if bo == 0 {
		goto jW
	}
	aXM = m.G1
	aXN = *(*int32)(unsafe.Add(a, uint32(aXM)+uint32(_consts[439])))
	pL = Fn11756(m, aXN)
	a = m.M
	if pL == 0 {
		goto jY
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXO = m.G1
	aXP = *(*int32)(unsafe.Add(a, uint32(aXO)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXP
	bF = Fn11754(m, pL, b+52, -2147483647)
	a = m.M
	Yr = *(*int32)(unsafe.Add(a, uint32(pL)))
	if 1073741823 < Yr {
		goto jZ
	}
	Ys = Yr + -1
	*(*int32)(unsafe.Add(a, uint32(pL))) = Ys
	if Ys != 0 {
		goto jZ
	}
	m.Env.X_Py_Dealloc(m, pL)
	a = m.M
jZ:
	if bF == 0 {
		goto jY
	}
	Yt = 2411
	aXQ = m.G1
	aXR = *(*int32)(unsafe.Add(a, uint32(aXQ)+uint32(_consts[439])))
	pM = Fn11756(m, aXR)
	a = m.M
	if pM != 0 {
		goto v4
	}
	jA = 0
	me = Yt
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
	gR = aac
	gS = aad
	gT = aae
	gU = bh
	gV = aaf
	gW = l4
	gX = l4
	gY = bn
	gZ = aag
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
	aac = pX
	aad = pX
	aae = pX
	aaf = pX
	aag = pX
	goto j0
jY:
	sN = 0
	aac = sN
	aad = sN
	aae = sN
	aaf = sN
	aag = bo
	goto j0
v4:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXS = m.G1
	aXT = *(*int32)(unsafe.Add(a, uint32(aXS)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXT
	b0 = Fn11754(m, pM, b+52, -2147483647)
	a = m.M
	Yu = *(*int32)(unsafe.Add(a, uint32(pM)))
	if 1073741823 < Yu {
		goto j1
	}
	Yv = Yu + -1
	*(*int32)(unsafe.Add(a, uint32(pM))) = Yv
	if Yv != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, pM)
	a = m.M
j1:
	if b0 != 0 {
		goto v5
	}
	sL = 0
	Z8 = sL
	Z9 = sL
	aaa = sL
	aab = sL
v6:
	vX = 0
	me = Yt
	mf = bF
	mg = Z8
	mh = Z9
	mi = aaa
	mj = bh
	mk = aab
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
	aXU = m.G1
	aXV = *(*int32)(unsafe.Add(a, uint32(aXU)+uint32(_consts[439])))
	pN = Fn11756(m, aXV)
	a = m.M
	if pN == 0 {
		goto j2
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aXW = m.G1
	aXX = *(*int32)(unsafe.Add(a, uint32(aXW)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aXX
	cB = Fn11754(m, pN, b+52, -2147483647)
	a = m.M
	Yw = *(*int32)(unsafe.Add(a, uint32(pN)))
	if 1073741823 < Yw {
		goto j3
	}
	Yx = Yw + -1
	*(*int32)(unsafe.Add(a, uint32(pN))) = Yx
	if Yx != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, pN)
	a = m.M
j3:
	if cB == 0 {
		goto j2
	}
	aXY = m.G1
	aXZ = *(*int32)(unsafe.Add(a, uint32(aXY)+uint32(_consts[439])))
	pO = Fn11756(m, aXZ)
	a = m.M
	if pO == 0 {
		goto j4
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aX0 = m.G1
	aX1 = *(*int32)(unsafe.Add(a, uint32(aX0)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX1
	dA = Fn11754(m, pO, b+52, -2147483647)
	a = m.M
	Yy = *(*int32)(unsafe.Add(a, uint32(pO)))
	if 1073741823 < Yy {
		goto j5
	}
	Yz = Yy + -1
	*(*int32)(unsafe.Add(a, uint32(pO))) = Yz
	if Yz != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, pO)
	a = m.M
j5:
	if dA == 0 {
		goto j4
	}
	aX2 = m.G1
	aX3 = *(*int32)(unsafe.Add(a, uint32(aX2)+uint32(_consts[439])))
	pP = Fn11756(m, aX3)
	a = m.M
	if pP == 0 {
		goto j6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aX4 = m.G1
	aX5 = *(*int32)(unsafe.Add(a, uint32(aX4)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX5
	e0 = Fn11754(m, pP, b+52, -2147483647)
	a = m.M
	YA = *(*int32)(unsafe.Add(a, uint32(pP)))
	if 1073741823 < YA {
		goto j7
	}
	YB = YA + -1
	*(*int32)(unsafe.Add(a, uint32(pP))) = YB
	if YB != 0 {
		goto j7
	}
	m.Env.X_Py_Dealloc(m, pP)
	a = m.M
j7:
	if e0 == 0 {
		goto j6
	}
	aX6 = m.G1
	aX7 = *(*int32)(unsafe.Add(a, uint32(aX6)+uint32(_consts[439])))
	pQ = Fn11756(m, aX7)
	a = m.M
	if pQ == 0 {
		goto j8
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aX8 = m.G1
	aX9 = *(*int32)(unsafe.Add(a, uint32(aX8)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aX9
	e1 = Fn11754(m, pQ, b+52, -2147483647)
	a = m.M
	YC = *(*int32)(unsafe.Add(a, uint32(pQ)))
	if 1073741823 < YC {
		goto j9
	}
	YD = YC + -1
	*(*int32)(unsafe.Add(a, uint32(pQ))) = YD
	if YD != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, pQ)
	a = m.M
j9:
	if e1 == 0 {
		goto j8
	}
	aYa = m.G1
	aYb = *(*int32)(unsafe.Add(a, uint32(aYa)+uint32(_consts[439])))
	pR = Fn11756(m, aYb)
	a = m.M
	if pR == 0 {
		goto ka
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aYc = m.G1
	aYd = *(*int32)(unsafe.Add(a, uint32(aYc)+uint32(_consts[477])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aYd
	gB = Fn11754(m, pR, b+52, -2147483647)
	a = m.M
	YE = *(*int32)(unsafe.Add(a, uint32(pR)))
	if 1073741823 < YE {
		goto kb
	}
	YF = YE + -1
	*(*int32)(unsafe.Add(a, uint32(pR))) = YF
	if YF != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, pR)
	a = m.M
kb:
	if gB == 0 {
		goto ka
	}
	aYe = m.G1
	aYf = *(*int32)(unsafe.Add(a, uint32(aYe)+uint32(_consts[439])))
	pS = Fn11756(m, aYf)
	a = m.M
	if pS == 0 {
		goto kc
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aYg = m.G1
	aYh = *(*int32)(unsafe.Add(a, uint32(aYg)+uint32(_consts[478])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aYh
	gC = Fn11754(m, pS, b+52, -2147483647)
	a = m.M
	YG = *(*int32)(unsafe.Add(a, uint32(pS)))
	if 1073741823 < YG {
		goto kd
	}
	YH = YG + -1
	*(*int32)(unsafe.Add(a, uint32(pS))) = YH
	if YH != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, pS)
	a = m.M
kd:
	if gC == 0 {
		goto kc
	}
	aYi = m.G1
	aYj = *(*int32)(unsafe.Add(a, uint32(aYi)+uint32(_consts[439])))
	pT = Fn11756(m, aYj)
	a = m.M
	if pT == 0 {
		goto ke
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	aYk = m.G1
	aYl = *(*int32)(unsafe.Add(a, uint32(aYk)+uint32(_consts[479])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aYl
	jB = Fn11754(m, pT, b+52, -2147483647)
	a = m.M
	YI = *(*int32)(unsafe.Add(a, uint32(pT)))
	if 1073741823 < YI {
		goto kf
	}
	YJ = YI + -1
	*(*int32)(unsafe.Add(a, uint32(pT))) = YJ
	if YJ != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, pT)
	a = m.M
kf:
	if jB == 0 {
		goto ke
	}
	aYm = m.G1
	aYn = *(*int32)(unsafe.Add(a, uint32(aYm)+uint32(_consts[439])))
	pU = Fn11756(m, aYn)
	a = m.M
	if pU != 0 {
		goto v7
	}
	YK = 0
	YN = YK
	YO = YK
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
	Q = YN
	R = e0
	S = cB
	T = x
	U = aT
	V = YO
	goto c
j2:
	vW = 0
	Z8 = b0
	Z9 = vW
	aaa = vW
	aab = vW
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
	G = Z6
	H = sM
	I = bh
	J = Z7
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
	Z5 = 0
	Z6 = Z5
	Z7 = Z5
	goto kg
ka:
	Z6 = 0
	Z7 = e1
	goto kg
kh:
	Z4 = 0
	E = 2414
	z = bF
	F = b0
	G = Z2
	H = Z3
	I = bh
	J = e1
	K = gB
	L = dA
	N = bn
	O = bo
	P = a4
	Q = Z4
	R = e0
	S = cB
	T = x
	U = aT
	V = Z4
	goto c
kc:
	Z1 = 0
	Z2 = Z1
	Z3 = Z1
	goto kh
ke:
	Z2 = 0
	Z3 = gC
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
	jC = Fn11760(m, b+48, 15)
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
	aYo = m.G1
	aYp = *(*int32)(unsafe.Add(a, uint32(aYo)+uint32(_consts[480])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aYp
	l3 = Fn11754(m, pU, b+52, -2147483647)
	a = m.M
	YL = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < YL {
		goto ki
	}
	YM = YL + -1
	*(*int32)(unsafe.Add(a, uint32(pU))) = YM
	if YM != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
ki:
	if l3 != 0 {
		goto v9
	}
	YN = 0
	YO = vQ
	goto v8
wa:
	YP = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < YP {
		goto kj
	}
	YQ = YP + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = YQ
	if YQ != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
kj:
	YR = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < YR {
		goto kk
	}
	YS = YR + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = YS
	if YS != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
kk:
	YT = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < YT {
		goto kl
	}
	YU = YT + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = YU
	if YU != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
kl:
	YV = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < YV {
		goto km
	}
	YW = YV + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = YW
	if YW != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
km:
	YX = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < YX {
		goto kn
	}
	YY = YX + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = YY
	if YY != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
kn:
	YZ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < YZ {
		goto ko
	}
	Y0 = YZ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = Y0
	if Y0 != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
ko:
	Y1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < Y1 {
		goto kp
	}
	Y2 = Y1 + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = Y2
	if Y2 != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
kp:
	Y3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < Y3 {
		goto kq
	}
	Y4 = Y3 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = Y4
	if Y4 != 0 {
		goto kq
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
kq:
	Y5 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < Y5 {
		goto kr
	}
	Y6 = Y5 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = Y6
	if Y6 != 0 {
		goto kr
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
kr:
	Y7 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < Y7 {
		goto ks
	}
	Y8 = Y7 + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = Y8
	if Y8 != 0 {
		goto ks
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
ks:
	Y9 = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < Y9 {
		goto kt
	}
	Za = Y9 + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = Za
	if Za != 0 {
		goto kt
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
kt:
	Zb = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < Zb {
		goto ku
	}
	Zc = Zb + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = Zc
	if Zc != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
ku:
	Zd = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < Zd {
		goto kv
	}
	Ze = Zd + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = Ze
	if Ze != 0 {
		goto kv
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
kv:
	Zf = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < Zf {
		goto kw
	}
	Zg = Zf + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = Zg
	if Zg != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, jB)
	a = m.M
kw:
	Zh = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < Zh {
		goto kx
	}
	Zi = Zh + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = Zi
	if Zi != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
kx:
	aYq = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aYr = m.G9
	aYs = m.G1
	Zj = *(*int32)(unsafe.Add(a, uint32(aYs)+uint32(_consts[481])))
	if aYq != aYr {
		goto wb
	}
	aYt = m.Env.PyDict_SetItem(m, x, Zj, jC)
	a = m.M
	Zk = aYt
wc:
	if 0 <= Zk {
		goto wd
	}
	bH = 2407
	bI = jC
	bJ = x
	goto k
wb:
	aYu = m.Env.PyObject_SetItem(m, x, Zj, jC)
	a = m.M
	Zk = aYu
	goto wc
wd:
	Zl = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < Zl {
		goto ky
	}
	Zm = Zl + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = Zm
	if Zm != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
ky:
	vR = 2418
	aYv = m.G1
	aYw = *(*int32)(unsafe.Add(a, uint32(aYv)+uint32(_consts[439])))
	pV = Fn11756(m, aYw)
	a = m.M
	if pV == 0 {
		jJ = vR
		jK = x
		goto u
	}
	Zn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Zn
	aYx = m.G1
	aYy = *(*int32)(unsafe.Add(a, uint32(aYx)+uint32(_consts[482])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aYy
	jD = Fn11754(m, pV, b+52, -2147483647)
	a = m.M
	Zo = *(*int32)(unsafe.Add(a, uint32(pV)))
	if 1073741823 < Zo {
		goto kz
	}
	Zp = Zo + -1
	*(*int32)(unsafe.Add(a, uint32(pV))) = Zp
	if Zp != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, pV)
	a = m.M
kz:
	if jD == 0 {
		bH = vR
		bI = Zn
		bJ = x
		goto k
	}
	aYz = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aYA = m.G9
	aYB = m.G1
	Zq = *(*int32)(unsafe.Add(a, uint32(aYB)+uint32(_consts[483])))
	if aYz != aYA {
		goto we
	}
	aYC = m.Env.PyDict_SetItem(m, x, Zq, jD)
	a = m.M
	Zr = aYC
wf:
	if 0 <= Zr {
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
	aYD = m.Env.PyObject_SetItem(m, x, Zq, jD)
	a = m.M
	Zr = aYD
	goto wf
wg:
	Zs = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < Zs {
		goto kA
	}
	Zt = Zs + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = Zt
	if Zt != 0 {
		goto kA
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
kA:
	Zu = m.G1
	aYE = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[4])))
	aYF = *(*int32)(unsafe.Add(a, uint32(Zu)+uint32(_consts[447])))
	Zv = 2374
	aYG = m.G8
	jE = Fn11752(m, aYG, aYF, aYE, x)
	a = m.M
	if jE == 0 {
		jJ = Zv
		jK = x
		goto u
	}
	aYH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jE)
	a = m.M
	Zw = m.G1
	aYI = *(*int32)(unsafe.Add(a, uint32(Zw)+uint32(_consts[1])))
	aYJ = *(*int32)(unsafe.Add(a, uint32(Zw)+uint32(_consts[447])))
	aYK = m.Env.PyDict_SetItem(m, aYI, aYJ, jE)
	a = m.M
	if aYK < 0 {
		bH = Zv
		bI = jE
		bJ = x
		goto k
	}
	Zx = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < Zx {
		goto kB
	}
	Zy = Zx + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = Zy
	if Zy != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
kB:
	Zz = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Zz {
		goto kC
	}
	ZA = Zz + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ZA
	if ZA != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
kC:
	aYL = m.G1
	aYM = *(*int32)(unsafe.Add(a, uint32(aYL)+uint32(_consts[447])))
	gD = Fn11756(m, aYM)
	a = m.M
	if gD == 0 {
		A = 1
		B = 2421
		goto b
	}
	ZB = 2421
	aYN = m.G1
	aYO = *(*int32)(unsafe.Add(a, uint32(aYN)+uint32(_consts[364])))
	gE = Fn11756(m, aYO)
	a = m.M
	if gE == 0 {
		jJ = ZB
		jK = gD
		goto u
	}
	aYP = m.G1
	ZC = *(*int32)(unsafe.Add(a, uint32(aYP)+uint32(_consts[224])))
	aYQ = *(*int32)(unsafe.Add(a, uint32(gE)+4))
	ZD = *(*int32)(unsafe.Add(a, uint32(aYQ)+76))
	if ZD == 0 {
		goto wh
	}
	aYR = m.T0[ZD].(func(*base.Module, int32, int32, int32) int32)(m, gE, ZC, gD)
	a = m.M
	ZE = aYR
wi:
	if ZE < 0 {
		bH = ZB
		bI = gE
		bJ = gD
		goto k
	}
	ZF = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < ZF {
		goto kD
	}
	ZG = ZF + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = ZG
	if ZG != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
kD:
	ZH = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < ZH {
		goto kE
	}
	ZI = ZH + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = ZI
	if ZI != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
kE:
	aYT = m.G1
	aYU = *(*int32)(unsafe.Add(a, uint32(aYT)+uint32(_consts[447])))
	gF = Fn11756(m, aYU)
	a = m.M
	if gF != 0 {
		goto wj
	}
	A = 1
	B = 2422
	goto b
wh:
	aYS = m.Env.PyObject_SetAttr(m, gE, ZC, gD)
	a = m.M
	ZE = aYS
	goto wi
wj:
	aYV = m.G1
	aYW = *(*int32)(unsafe.Add(a, uint32(aYV)+uint32(_consts[439])))
	gG = Fn11756(m, aYW)
	a = m.M
	if gG == 0 {
		tg = 2422
		th = gF
		goto ln
	}
	aYX = m.G1
	ZJ = *(*int32)(unsafe.Add(a, uint32(aYX)+uint32(_consts[224])))
	aYY = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	ZK = *(*int32)(unsafe.Add(a, uint32(aYY)+76))
	if ZK == 0 {
		goto wk
	}
	aYZ = m.T0[ZK].(func(*base.Module, int32, int32, int32) int32)(m, gG, ZJ, gF)
	a = m.M
	ZL = aYZ
wl:
	if 0 <= ZL {
		goto wm
	}
	bH = 2422
	bI = gF
	bJ = gG
	goto k
wk:
	aY0 = m.Env.PyObject_SetAttr(m, gG, ZJ, gF)
	a = m.M
	ZL = aY0
	goto wl
wm:
	ZM = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < ZM {
		goto kF
	}
	ZN = ZM + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = ZN
	if ZN != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
kF:
	ZO = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < ZO {
		goto kG
	}
	ZP = ZO + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = ZP
	if ZP != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
kG:
	vT = 0
	pW = m.G1
	aY1 = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[484])))
	aY2 = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[18])))
	aY3 = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[1])))
	aY4 = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[485])))
	jF = Fn11753(m, pW+893712, vT, aY1, vT, aY2, aY3, aY4)
	a = m.M
	if jF == 0 {
		A = 1
		B = 2425
		goto b
	}
	aY5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, jF)
	a = m.M
	ZQ = m.G1
	aY6 = *(*int32)(unsafe.Add(a, uint32(ZQ)+uint32(_consts[1])))
	aY7 = *(*int32)(unsafe.Add(a, uint32(ZQ)+uint32(_consts[484])))
	aY8 = m.Env.PyDict_SetItem(m, aY6, aY7, jF)
	a = m.M
	if !(0 <= aY8) {
		bH = 2425
		bI = vT
		bJ = jF
		goto k
	}
	ZR = *(*int32)(unsafe.Add(a, uint32(jF)))
	if 1073741823 < ZR {
		goto kH
	}
	ZS = ZR + -1
	*(*int32)(unsafe.Add(a, uint32(jF))) = ZS
	if ZS != 0 {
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
	ZT = 0
	ZU = m.G1
	aY9 = *(*int32)(unsafe.Add(a, uint32(ZU)+uint32(_consts[486])))
	aZa = *(*int32)(unsafe.Add(a, uint32(ZU)+uint32(_consts[487])))
	aZb = m.Env.PyDict_SetItem(m, gH, aY9, aZa)
	a = m.M
	if aZb < ZT {
		vU = ZT
		goto ah
	}
	ZV = 0
	ZW = m.G1
	aZc = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[488])))
	aZd = *(*int32)(unsafe.Add(a, uint32(ZW)+uint32(_consts[489])))
	aZe = m.Env.PyDict_SetItem(m, gH, aZc, aZd)
	a = m.M
	if aZe < ZV {
		vU = ZV
		goto ah
	}
	ZX = 0
	ZY = m.G1
	aZf = *(*int32)(unsafe.Add(a, uint32(ZY)+uint32(_consts[1])))
	aZg = *(*int32)(unsafe.Add(a, uint32(ZY)+uint32(_consts[490])))
	aZh = m.Env.PyDict_SetItem(m, aZf, aZg, gH)
	a = m.M
	if aZh < ZX {
		vU = ZX
		goto ah
	}
	ZZ = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < ZZ {
		goto m
	}
	Z0 = ZZ + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = Z0
	if Z0 != 0 {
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
	aZp = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZp != 0 {
		goto m
	}
	aZq = m.G1
	aZr = m.G3
	aZs = *(*int32)(unsafe.Add(a, uint32(aZr)))
	m.Env.PyErr_SetString(m, aZs, aZq+18216)
	a = m.M
	goto m
kO:
	anQ = 0
	goto kP
}
