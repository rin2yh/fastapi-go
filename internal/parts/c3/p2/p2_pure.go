//go:build !arm64 && !amd64

package p2

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p1"
	"unsafe"
)

func Fn1175(m *base.Module, l0 int32) int32 {
	a := m.M
	var mP, aui, b, auj, xl, auk, aul, aum, xm, xn, mQ, ic, xo, xp, xq, xr int32
	var xs, xt, oz, aun, auo, aup, auq, oA, oB, xu, aur, oC, aus, xv, oD, aut int32
	var xw, oE, xx, xy, oF, xz, xA, oG, b2, jV, xB, xC, oH, auu, auv, id int32
	var mR, ga, auw, aux, xD, xE, auy, xF, xG, oI, jW, auz, auA, oJ, mS, oK int32
	var oL, mT, mU, oM, oN, mV, oO, auB, auC, xH, xI, mW, auD, mX, xJ, xK int32
	var auE, xL, xM, oP, mY, xN, auF, xO, xP, oQ, xQ, xR, xS, xT, xU, oR int32
	var auG, auH, auI, xV, auJ, xW, ie, mZ, oS, oT, auK, auL, auM, xX, xY, auN int32
	var xZ, jX, x0, x1, x2, x3, auO, auP, x4, auQ, x5, auR, auS, oU, x6, auT int32
	var x7, auU, auV, auW, x8, oV, auX, auY, auZ, au0, oW, au1, au2, x9, ya, au3 int32
	var au4, yb, au5, yc, au6, yd, au7, au8, ye, m0, au9, ava, avb, yf, avc, yg int32
	var avd, yh, ave, yi, avf, yj, avg, yk, avh, yl, avi, ym, avj, yn, avk, yo int32
	var avl, yp, avm, yq, avn, yr, avo, ys, avp, yt, avq, yu, avr, yv, avs, yw int32
	var avt, yx, avu, yy, avv, yz, avw, yA, avx, yB, avy, yC, avz, yD, avA, yE int32
	var avB, yF, avC, m1, avD, avE, ig, yG, yH, avF, avG, avH, yI, yJ, oX, oY int32
	var avI, avJ, ih, yK, yL, avK, avL, avM, yM, yN, oZ, avN, avO, ii, yO, yP int32
	var avP, avQ, avR, yQ, yR, o0, avS, avT, ij, yS, yT, avU, avV, avW, yU, yV int32
	var yW, avX, o1, avY, ik, yX, avZ, yY, il, yZ, av0, av1, av2, y0, y1, y2 int32
	var y3, o2, av3, av4, av5, im, y4, y5, av6, av7, y6, av8, in, av9, awa, awb int32
	var awc, awd, y7, y8, y9, za, zb, zc, zd, ze, awe, zf, awf, io, zg, awg int32
	var zh, ip, zi, awh, awi, awj, zj, zk, zl, zm, zn, awk, zo, awl, iq, zp int32
	var awm, zq, ir, zr, awn, awo, awp, zs, zt, zu, zv, zw, awq, o3, awr, is int32
	var zx, aws, zy, it, zz, awt, awu, awv, zA, zB, zC, zD, bi, aww, awx, awy int32
	var awz, awA, awB, awC, awD, awE, awF, awG, awH, awI, awJ, awK, iu, bA, awL, awM int32
	var awN, awO, awP, awQ, awR, awS, awT, zE, awU, awV, awW, awX, awY, zF, awZ, iv int32
	var aw0, aw1, aw2, aw3, aw4, zG, zH, zI, zJ, zK, zL, zM, aw5, zN, aw6, iw int32
	var zO, aw7, zP, ix, zQ, aw8, aw9, axa, zR, zS, zT, zU, zV, axb, zW, axc int32
	var iy, zX, axd, zY, iz, zZ, axe, axf, axg, z0, z1, z2, z3, z4, axh, z5 int32
	var axi, iA, z6, axj, z7, iB, z8, axk, axl, axm, z9, Aa, Ab, Ac, Ad, axn int32
	var o4, axo, iC, Ae, axp, Af, iD, Ag, axq, axr, axs, Ah, Ai, Aj, Ak, o5 int32
	var axt, axu, axv, iE, Al, Am, axw, axx, An, axy, iF, axz, axA, axB, axC, axD int32
	var Ao, Ap, Aq, Ar, As, At, Au, bj, axE, axF, axG, axH, axI, axJ, axK, axL int32
	var axM, axN, iG, bB, axO, axP, axQ, axR, axS, axT, Av, axU, axV, axW, Aw, axX int32
	var iH, axY, axZ, ax0, ax1, ax2, Ax, Ay, Az, AA, AB, AC, J, ax3, ax4, ax5 int32
	var ax6, ax7, ax8, ax9, aya, ayb, ayc, ayd, aye, ayf, ayg, ayh, ayi, ayj, ayk, ayl int32
	var aym, ayn, ayo, ayp, ayq, ayr, ays, ayt, ayu, ayv, ayw, ayx, ayy, ayz, ayA, ayB int32
	var ayC, ayD, ayE, ayF, ayG, ayH, ayI, ayJ, ayK, ayL, ayM, ayN, ayO, ayP, ayQ, ayR int32
	var ayS, aR, iI, AD, AE, ayT, ayU, ayV, AF, AG, ayW, ayX, iJ, ayY, iK, AH int32
	var AI, AJ, AK, ayZ, ay0, ay1, AL, AM, ay2, ay3, iL, ay4, iM, AN, AO, AP int32
	var AQ, ay5, ay6, ay7, AR, AS, ay8, ay9, iN, aza, iO, iP, AT, AU, AV, AW int32
	var AX, AY, azb, azc, azd, AZ, A0, aze, azf, gb, azg, azh, iQ, iR, A1, A2 int32
	var A3, A4, A5, A6, azi, azj, azk, A7, A8, azl, azm, iS, azn, iT, A9, Ba int32
	var Bb, Bc, azo, azp, azq, Bd, Be, azr, azs, eC, azt, azu, iU, azv, iV, Bf int32
	var Bg, iW, Bh, Bi, Bj, Bk, Bl, Bm, azw, azx, azy, Bn, Bo, azz, azA, iX int32
	var azB, azC, iY, Bp, azD, azE, iZ, i0, Bq, Br, Bs, Bt, i1, Bu, Bv, Bw int32
	var Bx, By, Bz, BA, azF, azG, azH, BB, BC, azI, azJ, gc, azK, azL, i2, BD int32
	var i3, o6, BE, BF, BG, BH, BI, BJ, azM, azN, azO, BK, BL, azP, azQ, i4 int32
	var BM, azR, i5, o7, i6, BN, BO, BP, BQ, BR, BS, BT, azS, azT, azU, BU int32
	var BV, o8, azV, azW, c7, azX, azY, azZ, az0, BW, BX, BY, BZ, B0, B1, az1 int32
	var az2, gd, az3, B2, i7, B3, az4, az5, az6, o9, B4, B5, B6, B7, B8, az7 int32
	var az8, ge, az9, B9, i8, Ca, aAa, aAb, aAc, pa, Cb, Cc, Cd, Ce, Cf, aAd int32
	var aAe, gf, aAf, Cg, i9, Ch, aAg, aAh, aAi, pb, Ci, Cj, Ck, Cl, Cm, aAj int32
	var aAk, gg, aAl, Cn, ja, Co, aAm, aAn, aAo, pc, Cp, Cq, Cr, Cs, aAp, aAq int32
	var c8, aAr, aAs, eD, Ct, aAt, aAu, jb, pd, aAv, aAw, jc, Cu, Cv, Cw, Cx int32
	var Cy, Cz, aAx, jd, CA, CB, pe, CC, CD, CE, pf, CF, CG, CH, CI, CJ int32
	var CK, aAy, aAz, aAA, aAB, pg, CL, CM, ph, aAC, aAD, jY, pi, aAE, aAF, CN int32
	var CO, CP, aAG, pj, CQ, CR, aAH, aAI, aAJ, pk, CS, CT, CU, pl, aAK, aAL int32
	var jZ, CV, CW, CX, CY, aAM, pm, CZ, C0, aAN, aAO, aAP, pn, C1, C2, po int32
	var aAQ, aAR, eE, pp, c9, C3, aAS, aAT, aAU, C4, aAV, aAW, aAX, j0, C5, aAY int32
	var aAZ, aA0, aA1, gh, pq, aA2, j1, C6, aA3, C7, C8, C9, Da, Db, Dc, Dd int32
	var De, aA4, aA5, aA6, pr, Df, Dg, ps, aA7, aA8, gi, Dh, dx, Di, Dj, aA9 int32
	var aBa, aBb, Dk, Dl, aBc, aBd, aBe, m2, j2, aBf, aBg, aBh, aBi, gj, aBj, j3 int32
	var Dm, aBk, Dn, Do, Dp, Dq, Dr, Ds, Dt, aBl, aBm, aBn, pt, Du, Dv, Dw int32
	var pu, Dx, pv, pw, Dy, aBo, aBp, aBq, Dz, DA, aBr, aBs, aBt, aBu, j4, j5 int32
	var aBv, aBw, aBx, aBy, eF, aBz, px, DB, py, DC, DD, pz, DE, aBA, aBB, aBC int32
	var DF, DG, aBD, DH, bK, DI, aBE, DJ, m3, bk, pA, DK, DL, m4, pB, m5 int32
	var DM, DN, aBF, b3, DO, aBG, aBH, DP, DQ, cN, DR, DS, aBI, aBJ, aBK, DT int32
	var DU, aBL, aBM, aBN, DV, DW, aBO, aBP, aBQ, DX, DY, aBR, aBS, aBT, pC, j6 int32
	var aBU, aBV, aBW, aBX, eG, aBY, j7, DZ, aBZ, aB0, aB1, D0, D1, aB2, aB3, aB4 int32
	var D2, gk, pD, aB5, D3, aB6, aB7, aB8, D4, D5, D6, D7, D8, pE, D9, Ea int32
	var m6, Eb, Ec, Ed, aB9, aCa, da, aCb, aCc, aCd, aCe, Ee, Ef, Eg, Eh, Ei int32
	var Ej, Ek, aCf, aCg, aCh, aCi, aCj, El, b4, Em, aCk, En, aw, pF, Eo, Ep int32
	var pG, pH, pI, Eq, Er, aCl, aCm, ag, aCn, aCo, Es, Et, Eu, Ev, dy, Ew int32
	var aCp, aCq, aCr, Ex, aCs, aCt, aCu, j8, aCv, Ey, aCw, aCx, aCy, eH, aCz, j9 int32
	var gl, Ez, EA, aCA, aCB, aCC, EB, aCD, aCE, EC, ED, EE, EF, EG, eI, EH int32
	var aCF, aCG, aCH, ka, aCI, EI, aCJ, aCK, aCL, eJ, aCM, kb, gm, EJ, EK, aCN int32
	var aCO, aCP, EL, aCQ, aCR, EM, EN, EO, EP, EQ, dz, ER, aCS, aCT, aCU, ES int32
	var aCV, aCW, aCX, kc, aCY, ET, aCZ, aC0, aC1, eK, aC2, kd, gn, EU, EV, aC3 int32
	var aC4, aC5, EW, aC6, aC7, EX, EY, EZ, E0, aC8, aC9, aDa, E1, gp, pJ, aDb int32
	var E2, aDc, aDd, aDe, E3, E4, E5, E6, E7, pK, E8, E9, Fa, Fb, aDf, Fc int32
	var bC, Fd, aDg, Fe, m7, an, pL, Ff, Fg, Fh, Fi, aDh, aDi, ax, pM, Fj int32
	var Fk, aDj, aDk, L, Fl, Fm, aDl, aDm, Fn, Fo, pN, b5, Fp, Fq, aDn, aDo int32
	var aDp, Fr, Fs, aDq, aDr, aDs, Ft, Fu, aDt, aDu, aDv, Fv, Fw, aDw, aDx, aDy int32
	var Fx, Fy, aDz, aDA, aDB, Fz, FA, aDC, aDD, aDE, aDF, aDG, aDH, FB, aDI, aDJ int32
	var FC, FD, FE, FF, aDK, aDL, aDM, FG, aDN, aDO, aDP, aDQ, FH, FI, aDR, aDS int32
	var aDT, FJ, aDU, aDV, aDW, aDX, FK, FL, aDY, aDZ, aD0, FM, aD1, aD2, aD3, aD4 int32
	var FN, FO, aD5, aD6, aD7, FP, aD8, aD9, aEa, aEb, FQ, FR, aEc, aEd, aEe, FS int32
	var aEf, aEg, aEh, aEi, FT, FU, aEj, aEk, aEl, FV, aEm, aEn, aEo, aEp, FW, pO int32
	var dA, FX, FY, aEq, aEr, aEs, FZ, F0, aEt, aEu, aEv, pP, ke, aEw, aEx, aEy int32
	var aEz, pQ, aEA, aEB, kf, aEC, gq, pR, F1, F2, aED, aEE, aEF, F3, aEG, aEH int32
	var F4, F5, F6, F7, eL, F8, F9, aEI, aEJ, aEK, pS, kg, aEL, aEM, aEN, aEO int32
	var pT, aEP, aEQ, kh, aER, gr, pU, Ga, Gb, aES, aET, aEU, Gc, aEV, aEW, Gd int32
	var Ge, Gf, Gg, aEX, aEY, aEZ, gs, aE0, Gh, Gi, aE1, aE2, aE3, Gj, Gk, Gl int32
	var Gm, Gn, Go, pV, Gp, Gq, Gr, Gs, Gt, eM, bL, aE4, aE5, aE6, aE7, aE8 int32
	var aE9, aFa, aFb, aFc, aFd, aFe, aFf, aFg, aFh, aFi, aFj, aFk, aFl, aFm, aFn, aFo int32
	var aFp, aFq, aFr, pW, Gu, aFs, aFt, aFu, Gv, aFv, aFw, aFx, aFy, Gw, aFz, aFA int32
	var aFB, aFC, Gx, aFD, aFE, aFF, aFG, Gy, aFH, aFI, aFJ, aFK, Gz, aFL, aFM, aFN int32
	var aFO, GA, aFP, aFQ, aFR, aFS, ki, pX, aFT, aFU, aFV, aFW, dB, aFX, GB, pY int32
	var GC, GD, GE, pZ, GF, GG, p0, GH, aFY, aFZ, aF0, GI, GJ, p1, aF1, aF2 int32
	var db, aF3, aF4, aF5, aF6, GK, GL, GM, GN, GO, GP, GQ, aF7, aF8, aF9, aGa int32
	var GR, GS, aGb, aGc, aGd, aGe, GT, GU, aGf, aGg, aGh, aGi, GV, GW, aGj, aGk int32
	var aGl, aGm, GX, GY, aGn, aGo, aGp, aGq, aGr, aGs, je, GZ, G2, Ha, Hb, Hc int32
	var gt, Hd, b6, He, Hf, dc, Hg, Hh, Hi, aGt, cm, p2, Hj, aGu, aGv, aGw int32
	var m8, Hk, Hl, aGx, aGy, Hm, Hn, Ho, aGz, aGA, Hp, Hq, m9, aGB, aGC, p3 int32
	var aGD, Hr, Hs, aGE, aGF, aGG, aGH, p4, Ht, Hu, Hv, Hw, Hx, Hy, Hz, HA int32
	var aGI, aGJ, jf, bD, HB, HC, HD, dd, HE, HF, HG, de, HH, na, HI, HJ int32
	var aGK, p5, HK, aGL, aGM, HL, HM, p6, aGN, aGO, HN, HO, HP, aGP, aGQ, HQ int32
	var HR, p7, aGR, aGS, aGT, gu, HS, aGU, HT, HU, aGV, aGW, aGX, HV, HW, p8 int32
	var HX, HY, HZ, H0, H1, H2, aGY, aGZ, jg, H3, bl, H4, H5, H6, H7, H8 int32
	var H9, Ia, Ib, aG0, cO, Ic, p9, aG1, Id, aG2, b7, Ie, If, Ig, Ih, Ii int32
	var Ij, aG3, Ik, aG4, aG5, Il, Im, aG6, aG7, In, Io, Ip, aG8, aG9, Iq, Ir int32
	var qa, aHa, aHb, aHc, gv, Is, aHd, It, Iu, aHe, aHf, aHg, Iv, Iw, Ix, Iy int32
	var Iz, IA, qb, IB, IC, ID, aHh, aHi, qc, qd, bM, qe, IE, IF, IG, aHj int32
	var IH, nb, bN, qf, II, IJ, nc, qg, nd, IK, IL, aHk, b8, IM, aHl, aHm int32
	var IN, IO, aHn, aHo, IP, IQ, IR, aHp, aHq, IS, IT, aHr, qh, aHs, aHt, gw int32
	var aHu, IU, IV, aHv, aHw, aHx, IW, IX, IY, IZ, qi, I0, I1, I2, I3, I4 int32
	var aHy, aHz, jh, I5, I6, I7, I8, I9, gx, Ja, b9, Jb, Jc, df, Jd, Je int32
	var Jf, aHA, cn, qj, Jg, aHB, aHC, aHD, ne, Jh, Ji, aHE, aHF, aHG, Jj, aHH int32
	var aHI, aHJ, aHK, Jk, Jl, nf, aHL, aHM, qk, aHN, Jm, Jn, aHO, aHP, aHQ, aHR int32
	var ql, Jo, Jp, Jq, Jr, Js, Jt, Ju, Jv, aHS, Jw, aS, Jx, al, Jy, Jz int32
	var JA, gy, JB, ap, aHT, aHU, qm, qn, JC, JD, aHV, K, JE, aHW, aHX, JF int32
	var JG, bO, JH, JI, aHY, aHZ, aH0, JJ, JK, aH1, aH2, aH3, JL, JM, aH4, aH5 int32
	var aH6, JN, JO, aH7, aH8, aH9, JP, JQ, aIa, aIb, aIc, JR, JS, aId, aIe, aIf int32
	var JT, JU, aIg, aIh, aIi, aIj, aIk, aIl, JV, aIm, aIn, JW, JX, JY, JZ, aIo int32
	var aIp, aIq, J0, aIr, aIs, aIt, aIu, J1, J2, aIv, aIw, aIx, J3, aIy, aIz, aIA int32
	var aIB, J4, J5, aIC, aID, aIE, J6, aIF, aIG, aIH, aII, J7, J8, aIJ, aIK, aIL int32
	var J9, aIM, aIN, aIO, aIP, Ka, Kb, aIQ, aIR, aIS, Kc, aIT, aIU, aIV, aIW, Kd int32
	var Ke, aIX, aIY, aIZ, Kf, aI0, aI1, aI2, aI3, Kg, Kh, aI4, aI5, aI6, Ki, aI7 int32
	var aI8, aI9, aJa, Kj, qo, dC, Kk, Kl, aJb, aJc, aJd, Km, Kn, aJe, aJf, aJg int32
	var qp, kj, aJh, aJi, aJj, aJk, qq, aJl, aJm, kk, aJn, gz, qr, Ko, Kp, aJo int32
	var aJp, aJq, Kq, aJr, aJs, Kr, Ks, Kt, Ku, eN, Kv, Kw, aJt, aJu, aJv, qs int32
	var kl, aJw, aJx, aJy, aJz, qt, aJA, aJB, km, aJC, gA, qu, Kx, Ky, aJD, aJE int32
	var aJF, Kz, aJG, aJH, KA, KB, KC, KD, aJI, aJJ, aJK, gB, aJL, KE, KF, aJM int32
	var aJN, aJO, KG, KH, KI, KJ, qv, KK, KL, KM, KN, KO, KP, KQ, aV, KR int32
	var aJP, aJQ, aJR, aJS, KS, aJT, aJU, aJV, aJW, KT, aJX, aJY, aJZ, aJ0, KU, aJ1 int32
	var aJ2, aJ3, aJ4, aJ5, aJ6, aJ7, aJ8, aJ9, aKa, aKb, aKc, aKd, aKe, aKf, aKg, bm int32
	var KV, aKh, aKi, aKj, KW, aKk, aKl, aKm, KX, aKn, aKo, aKp, KY, aKq, aKr, aKs int32
	var KZ, aKt, aKu, aKv, K0, aKw, aKx, aKy, K1, aKz, aKA, aKB, K2, aKC, aKD, aKE int32
	var kn, qw, aKF, aKG, aKH, aKI, qx, aKJ, K3, K4, aKK, K5, K6, K7, K8, K9 int32
	var La, Lb, Lc, aKL, aKM, aKN, aKO, qy, Ld, Le, Lf, aKP, aKQ, eO, Lg, aKR int32
	var aKS, aKT, aKU, Lh, Li, aKV, Lj, ng, Lk, Ll, qz, ji, Lm, aKW, aKX, aKY int32
	var aKZ, Ln, Lo, aK0, aK1, aK2, aK3, Lp, Lq, aK4, aK5, aK6, aK7, Lr, Ls, aK8 int32
	var aK9, aLa, aLb, Lt, Lu, aLc, aLd, aLe, aLf, Lv, Lw, aLg, aLh, aLi, aLj, aLk int32
	var aLl, qA, Lx, qB, co, qC, Ly, Lz, LA, aLm, LB, cp, qD, LC, LD, qE int32
	var qF, LE, LF, qG, aLn, ca, aLo, aLp, LG, LH, aLq, aLr, LI, LJ, LK, aLs int32
	var aLt, LL, LM, aLu, aLv, aLw, LN, gC, LO, aLx, LP, aLy, aLz, aLA, LQ, LR int32
	var LS, LT, qH, LU, LV, LW, LX, LY, aLB, aLC, jj, LZ, L0, L3, gD, L4 int32
	var cq, L6, Ma, Mb, dD, Mc, Md, Me, aLD, cP, qI, aLE, aLF, aLG, nh, Mf int32
	var Mg, aLH, aLI, Mh, Mi, Mj, aLJ, aLK, Mk, Ml, aLL, aLM, qJ, qK, aLN, Mm int32
	var aLO, aLP, aLQ, aLR, qL, Mn, Mo, Mp, Mq, Mr, Ms, Mt, Mu, aLS, aLT, jk int32
	var aW, Mv, Mw, Mx, ni, bP, My, Mz, MA, cQ, MB, MC, qM, aLU, qN, aLV int32
	var aLW, MD, ME, qO, aLX, aLY, MF, MG, MH, aLZ, aL0, MI, MJ, qP, aL1, aL2 int32
	var aL3, gE, aL4, MK, ML, aL5, aL6, aL7, MM, MN, qQ, MO, MP, MQ, MR, MS int32
	var MT, aL8, aL9, jl, aX, MU, MV, MW, MX, qR, qS, MY, MZ, aMa, dg, M0 int32
	var aMb, M1, M2, aMc, cr, aMd, M3, aMe, aMf, M4, M5, aMg, aMh, M6, M7, M8 int32
	var aMi, aMj, M9, Na, aMk, aMl, aMm, Nb, gF, aMn, Nc, aMo, aMp, aMq, Nd, Ne int32
	var Nf, Ng, Nh, Ni, qT, Nj, Nk, Nl, aMr, aMs, qU, qV, cs, qW, Nm, Nn int32
	var No, aMt, Np, ct, qX, Nq, Nr, qY, qZ, Ns, Nt, q0, aMu, cb, aMv, aMw int32
	var Nu, Nv, aMx, aMy, aMz, Nw, aMA, aMB, aMC, aMD, Nx, Ny, aME, aMF, aMG, Nz int32
	var gG, NA, aMH, NB, aMI, aMJ, aMK, NC, ND, NE, NF, q1, NG, NH, NI, NJ int32
	var NK, aML, aMM, jm, NL, NM, NN, gH, NO, cu, NP, NQ, NR, dE, NS, NT int32
	var NU, aMN, cR, q2, aMO, aMP, aMQ, nj, NV, NW, aMR, aMS, aMT, NX, aMU, aMV int32
	var aMW, aMX, NY, NZ, aMY, aMZ, q3, q4, aM0, N0, aM1, aM2, aM3, aM4, q5, N1 int32
	var N2, N3, N4, N5, N6, N7, N8, aM5, nk, bn, N9, am, Oa, Ob, Oc, au int32
	var Od, Oe, q6, aM6, q7, jn, aM7, aM8, Of, Og, dh, Oh, aM9, aNa, aNb, Oi int32
	var aNc, aNd, aNe, Oj, aNf, aNg, aNh, q8, aNi, aNj, aNk, Ok, aNl, aNm, Ol, Om int32
	var On, q9, aNn, aNo, aNp, Oo, aNq, aNr, aNs, aNt, Op, Oq, ra, aNu, aNv, aNw int32
	var Or, aNx, aNy, aNz, aNA, Os, Ot, rb, aNB, aNC, aND, Ou, aNE, aNF, aNG, aNH int32
	var Ov, Ow, rc, aNI, aNJ, aNK, Ox, aNL, aNM, aNN, aNO, Oy, Oz, rd, aNP, aNQ int32
	var aNR, OA, aNS, aNT, aNU, aNV, OB, OC, re, aNW, aNX, aNY, OD, aNZ, aN0, aN1 int32
	var aN2, OE, rf, dF, OF, aN3, aN4, aN5, OG, aN6, aN7, aN8, ko, aN9, OH, aOa int32
	var aOb, aOc, eP, aOd, kp, gI, OI, OJ, rg, aOe, aOf, aOg, OK, aOh, aOi, OL int32
	var OM, ON, eQ, OO, OP, aOj, aOk, aOl, kq, aOm, OQ, aOn, aOo, aOp, eR, aOq int32
	var kr, gJ, OR, OS, rh, aOr, aOs, aOt, OT, aOu, aOv, OU, OV, OW, aOw, aOx int32
	var aOy, ri, gK, aOz, OX, aOA, aOB, aOC, OY, OZ, rj, O0, O1, O2, O3, O4 int32
	var O5, bE, O6, aOD, aOE, aOF, aOG, O7, aOH, aOI, aOJ, aOK, O8, aOL, aOM, aON int32
	var aOO, O9, aOP, aOQ, aOR, aOS, Pa, aOT, aOU, aOV, aOW, rk, aOX, aOY, aOZ, aO0 int32
	var bF, Pb, aO1, aO2, aO3, Pc, aO4, aO5, aO6, Pd, aO7, aO8, aO9, Pe, aPa, aPb int32
	var aPc, Pf, aPd, aPe, aPf, Pg, aPg, aPh, aPi, Ph, aPj, aPk, aPl, ks, rl, aPm int32
	var aPn, aPo, aPp, rm, aPq, Pi, Pj, aPr, Pk, Pl, Pm, Pn, Po, Pp, Pq, Pr int32
	var aPs, aPt, aPu, aPv, rn, Ps, Pt, Pu, aPw, aPx, eS, Pv, aPy, aPz, aPA, aPB int32
	var Pw, Px, aPC, Py, nl, Pz, PA, ro, PB, aPD, aPE, aPF, aPG, aPH, aPI, rp int32
	var PC, PD, bQ, rq, PE, PF, PG, aPJ, PH, nm, bR, rr, PI, PJ, rs, rt int32
	var PK, PL, ru, aPK, cc, aPL, aPM, PM, PN, aPN, aPO, aPP, PO, aPQ, aPR, aPS int32
	var aPT, PP, PQ, aPU, rv, aPV, aPW, gL, aPX, PR, PS, aPY, aPZ, aP0, PT, PU int32
	var PV, PW, rw, PX, PY, PZ, P0, aP1, P1, cd, P2, aP2, P3, Q, rx, P4 int32
	var P5, ry, rz, P6, P7, rA, aP3, z, P8, aP4, aP5, P9, Qa, nn, cS, Qb int32
	var Qc, Qd, Qe, aP6, aP7, aP8, Qf, aP9, aQa, aQb, Qg, aQc, aQd, aQe, Qh, aQf int32
	var aQg, aQh, aQi, aQj, aQk, Qi, aQl, aQm, Qj, Qk, Ql, aQn, aQo, aQp, Qm, aQq int32
	var aQr, aQs, aQt, Qn, Qo, aQu, aQv, aQw, Qp, aQx, aQy, aQz, aQA, Qq, Qr, aQB int32
	var aQC, aQD, Qs, aQE, aQF, aQG, aQH, Qt, Qu, aQI, aQJ, aQK, Qv, aQL, aQM, aQN int32
	var aQO, Qw, Qx, aQP, aQQ, aQR, Qy, aQS, aQT, aQU, aQV, Qz, QA, aQW, aQX, aQY int32
	var QB, aQZ, aQ0, aQ1, aQ2, QC, QD, aQ3, aQ4, aQ5, QE, aQ6, aQ7, aQ8, aQ9, QF int32
	var QG, aRa, aRb, aRc, QH, aRd, aRe, aRf, aRg, QI, rB, dG, QJ, aRh, aRi, aRj int32
	var QK, aRk, aRl, aRm, kt, aRn, QL, aRo, aRp, aRq, eT, aRr, ku, gM, QM, QN int32
	var aRs, aRt, aRu, QO, aRv, aRw, QP, QQ, QR, eU, QS, QT, aRx, aRy, aRz, kv int32
	var aRA, QU, aRB, aRC, aRD, eV, aRE, kw, gN, QV, QW, aRF, aRG, aRH, QX, aRI int32
	var aRJ, QY, QZ, Q0, dH, Q1, Q2, aRK, aRL, aRM, Q3, aRN, aRO, aRP, kx, aRQ int32
	var Q4, aRR, aRS, aRT, eW, aRU, ky, gO, Q5, Q6, aRV, aRW, aRX, Q7, aRY, aRZ int32
	var Q8, Q9, Ra, rC, Rb, Rc, aR0, aR1, aR2, Rd, aR3, aR4, aR5, aR6, kz, aR7 int32
	var Re, aR8, aR9, aSa, gP, aSb, rD, Rf, rE, Rg, Rh, rF, aSc, aSd, gQ, Ri int32
	var Rj, aSe, aSf, aSg, Rk, aSh, aSi, Rl, Rm, Rn, aSj, aSk, aSl, Ro, gR, Rp int32
	var aSm, Rq, aSn, aSo, aSp, Rr, Rs, Rt, Ru, rG, Rv, Rw, Rx, Ry, Rz, no int32
	var aY, aSq, aSr, aSs, aSt, aSu, aSv, aSw, aSx, aSy, aSz, aSA, aSB, aSC, aSD, aSE int32
	var aSF, aSG, aSH, aSI, aSJ, aSK, aSL, aSM, aSN, aSO, aSP, aSQ, aSR, aSS, aST, aSU int32
	var aSV, RA, rH, RB, aSW, aSX, aSY, RC, aSZ, aS0, aS1, aS2, RD, aS3, aS4, aS5 int32
	var aS6, RE, aS7, aS8, aS9, aTa, RF, aTb, aTc, aTd, aTe, RG, aTf, aTg, aTh, aTi int32
	var RH, aTj, aTk, aTl, aTm, RI, aTn, aTo, aTp, aTq, RJ, aTr, aTs, aTt, aTu, kA int32
	var rI, aTv, aTw, aTx, aTy, dI, aTz, RK, rJ, RL, RM, RN, rK, RO, RP, rL int32
	var RQ, aTA, aTB, aTC, RR, RS, rM, aTD, aTE, di, aTF, aTG, aTH, aTI, RT, RU int32
	var RV, RW, RX, RY, RZ, aTJ, aTK, aTL, aTM, aTN, aTO, jo, R0, R1, R2, gS int32
	var R3, cv, R4, R5, R6, dJ, R7, R8, R9, aTP, cT, rN, aTQ, aTR, aTS, np int32
	var Sa, Sb, aTT, aTU, aTV, Sc, aTW, aTX, aTY, aTZ, Sd, Se, aT0, aT1, rO, rP int32
	var aT2, Sf, aT3, aT4, aT5, aT6, rQ, Sg, Sh, Si, Sj, Sk, Sl, Sm, Sn, aT7 int32
	var nq, bo, So, ai, Sp, Sq, Sr, aq, Ss, St, rR, aT8, rS, jp, aT9, aUa int32
	var Su, Sv, cU, Sw, aUb, aUc, aUd, Sx, aUe, aUf, aUg, Sy, aUh, aUi, aUj, Sz int32
	var aUk, aUl, aUm, rT, aUn, aUo, aUp, SA, aUq, aUr, SB, SC, SD, rU, aUs, aUt int32
	var aUu, SE, aUv, aUw, aUx, aUy, SF, SG, rV, aUz, aUA, aUB, SH, aUC, aUD, aUE int32
	var aUF, SI, SJ, rW, aUG, aUH, aUI, SK, aUJ, aUK, aUL, aUM, SL, rX, eX, SM int32
	var aUN, aUO, aUP, kB, aUQ, SN, aUR, aUS, aUT, eY, aUU, kC, gT, rY, SO, SP int32
	var rZ, aUV, aUW, aUX, SQ, aUY, aUZ, SR, SS, ST, dK, SU, SV, aU0, aU1, aU2 int32
	var SW, aU3, aU4, aU5, kD, aU6, SX, aU7, aU8, aU9, eZ, aVa, kE, gU, r0, SY int32
	var SZ, r1, aVb, aVc, aVd, S0, aVe, aVf, S1, S2, S3, dL, S4, S5, aVg, aVh int32
	var aVi, S6, aVj, aVk, aVl, kF, aVm, S7, aVn, aVo, aVp, e0, aVq, kG, gV, r2 int32
	var S8, S9, r3, aVr, aVs, aVt, Ta, aVu, aVv, Tb, Tc, Td, aVw, aVx, aVy, r4 int32
	var gW, aVz, Te, aVA, aVB, aVC, Tf, Tg, r5, Th, Ti, Tj, Tk, Tl, Tm, cV int32
	var Tn, aVD, aVE, aVF, aVG, r6, aVH, aVI, aVJ, aVK, cw, To, aVL, aVM, aVN, Tp int32
	var aVO, aVP, aVQ, Tq, aVR, aVS, aVT, Tr, aVU, aVV, aVW, kH, r7, aVX, aVY, aVZ int32
	var aV0, r8, aV1, Ts, Tt, aV2, Tu, Tv, Tw, Tx, Ty, Tz, TA, TB, aV3, aV4 int32
	var aV5, aV6, r9, TC, TD, TE, aV7, TF, dM, TG, ay, TH, TI, TJ, TK, aI int32
	var TL, TM, TN, aV8, P, sa, aV9, aWa, aWb, nr, TO, TP, TQ, sb, TR, aWc int32
	var aWd, aWe, TS, aWf, aWg, aWh, aWi, TT, aWj, aWk, aWl, aWm, TU, aWn, aWo, aWp int32
	var aWq, aWr, aWs, aWt, TV, TW, aWu, aWv, TX, sc, TY, TZ, aWw, aWx, aWy, T1 int32
	var aWz, aWA, aWB, aWC, T2, T3, aWD, aWE, aWF, T4, aWG, aWH, aWI, aWJ, T5, T6 int32
	var aWK, aWL, aWM, T7, aWN, aWO, aWP, aWQ, T8, sd, se, T9, aWR, aWS, aWT, kI int32
	var aWU, Ua, aWV, aWW, aWX, e1, aWY, sf, Ub, sg, Uc, Ud, Ue, Uf, Ug, Uh int32
	var aWZ, aW0, aW1, Ui, Uj, aW2, aW3, Uk, sh, Ul, Um, si, Un, aW4, aW5, aW6 int32
	var Uo, aW7, aW8, aW9, aXa, kJ, aXb, Up, aXc, aXd, aXe, e2, aXf, sj, Uq, sk int32
	var Ur, Us, Ut, Uu, Uv, Uw, aXg, aXh, aXi, Ux, Uy, aXj, aXk, Uz, sl, UA int32
	var UB, UC, sm, UD, aXl, aXm, aXn, UE, aXo, aXp, aXq, aXr, kK, aXs, UF, aXt int32
	var aXu, aXv, e3, aXw, sn, UG, so, UH, UI, UJ, UK, UL, UM, aXx, aXy, aXz int32
	var UN, UO, aXA, aXB, UP, sp, UQ, UR, ns, aXC, aXD, sq, aXE, US, aXF, aXG int32
	var aXH, aXI, sr, UT, UU, UV, UW, UX, UY, UZ, U0, U1, cW, U2, aXJ, aXK int32
	var aXL, aXM, ss, aXN, aXO, aXP, aXQ, cx, U3, aXR, aXS, aXT, U4, aXU, aXV, aXW int32
	var U5, aXX, aXY, aXZ, U6, aX0, aX1, aX2, kL, st, aX3, aX4, aX5, aX6, dN, aX7 int32
	var U7, U8, U9, Va, Vb, Vc, Vd, Ve, aX8, aX9, aYa, Vf, Vg, Vh, cy, aYb int32
	var aYc, aYd, aYe, aYf, aYg, aYh, aYi, aYj, aYk, aYl, aYm, aYn, Vi, aYo, aYp, aYq int32
	var Vj, Vk, aYr, nt, bG, Vl, ae, Vm, Vn, Vo, aj, Vp, Vq, su, aYs, sv int32
	var kM, aYt, aYu, Vr, Vs, cz, Vt, aYv, aYw, aYx, Vu, aYy, aYz, aYA, Vv, aYB int32
	var aYC, aYD, Vw, aYE, aYF, aYG, Vx, aYH, aYI, aYJ, sw, aYK, aYL, aYM, Vy, aYN int32
	var aYO, Vz, VA, VB, sx, aYP, aYQ, aYR, VC, aYS, aYT, aYU, aYV, VD, VE, sy int32
	var aYW, aYX, aYY, VF, aYZ, aY0, aY1, aY2, VG, VH, sz, aY3, aY4, aY5, VI, aY6 int32
	var aY7, aY8, aY9, VJ, VK, sA, aZa, aZb, aZc, VL, aZd, aZe, aZf, aZg, VM, sB int32
	var e4, sC, VN, aZh, aZi, aZj, kN, aZk, VO, aZl, aZm, aZn, e5, aZo, kO, gX int32
	var sD, VP, VQ, sE, aZp, aZq, aZr, VR, aZs, aZt, VS, VT, VU, dO, nu, VV int32
	var aZu, aZv, aZw, VW, aZx, aZy, aZz, kP, aZA, VX, aZB, aZC, aZD, e6, aZE, kQ int32
	var gY, sF, VY, VZ, sG, aZF, aZG, aZH, V0, aZI, aZJ, V1, V2, V3, dP, nv int32
	var V4, aZK, aZL, aZM, V5, aZN, aZO, aZP, kR, aZQ, V6, aZR, aZS, aZT, e7, aZU int32
	var kS, gZ, sH, V7, V8, sI, aZV, aZW, aZX, V9, aZY, aZZ, Wa, Wb, Wc, dQ int32
	var nw, Wd, aZ0, aZ1, aZ2, We, aZ3, aZ4, aZ5, kT, aZ6, Wf, aZ7, aZ8, aZ9, e8 int32
	var a0a, kU, g0, sJ, Wg, Wh, sK, a0b, a0c, a0d, Wi, a0e, a0f, Wj, Wk, Wl int32
	var a0g, a0h, a0i, sL, g1, a0j, Wm, a0k, a0l, a0m, Wn, Wo, sM, Wp, Wq, Wr int32
	var Ws, Wt, Wu, cA, Wv, a0n, a0o, a0p, a0q, Ww, a0r, a0s, a0t, a0u, sN, a0v int32
	var a0w, a0x, a0y, ce, Wx, a0z, a0A, a0B, Wy, a0C, a0D, a0E, Wz, a0F, a0G, a0H int32
	var WA, a0I, a0J, a0K, WB, a0L, a0M, a0N, kV, sO, a0O, a0P, a0Q, a0R, sP, a0S int32
	var WC, WD, a0T, WE, WF, WG, WH, WI, WJ, WK, WL, a0U, a0V, a0W, a0X, sQ int32
	var WM, WN, WO, a0Y, a0Z, e9, WP, a00, a01, a02, a03, WQ, WR, a04, nx, WS int32
	var WT, WU, WV, a05, a06, WW, a07, a08, jq, a09, jr, WX, WY, a1a, js, sR int32
	var WZ, W0, W1, W2, W3, W4, a1b, a1c, a1d, ny, W5, W6, nz, sS, a1e, W7 int32
	var a1f, av, a1g, a1h, a1i, W8, a1j, a1k, a1l, a1m, W9, sT, nA, fa, Xa, a1n int32
	var a1o, a1p, kW, a1q, Xb, a1r, a1s, a1t, sU, a1u, a1v, kX, a1w, g2, sV, Xc int32
	var Xd, a1x, a1y, a1z, Xe, a1A, a1B, Xf, Xg, Xh, Xi, nB, dR, Xj, a1C, a1D int32
	var a1E, Xk, a1F, a1G, a1H, kY, a1I, Xl, a1J, a1K, a1L, sW, a1M, a1N, kZ, a1O int32
	var g3, sX, Xm, Xn, a1P, a1Q, a1R, Xo, a1S, a1T, Xp, Xq, Xr, Xs, Xt, a1U int32
	var a1V, a1W, Xu, g4, sY, a1X, Xv, a1Y, a1Z, a10, Xw, Xx, Xy, Xz, XA, XB int32
	var a11, a12, jt, aT, sZ, XC, XD, XE, XF, XG, XH, XI, ao, ju, a13, a14 int32
	var ar, XJ, a15, XK, a16, H, a17, a18, a19, XL, XM, XN, bS, XO, a2a, a2b int32
	var a2c, XP, a2d, a2e, a2f, XQ, a2g, a2h, a2i, XR, a2j, a2k, a2l, XS, a2m, a2n int32
	var a2o, XT, a2p, a2q, a2r, XU, a2s, a2t, a2u, a2v, a2w, a2x, XV, a2y, a2z, XW int32
	var XX, XY, a2A, a2B, a2C, XZ, a2D, a2E, a2F, a2G, X0, X1, a2H, a2I, a2J, X2 int32
	var a2K, a2L, a2M, a2N, X3, X4, a2O, a2P, a2Q, X5, a2R, a2S, a2T, a2U, X6, X7 int32
	var a2V, a2W, a2X, X8, a2Y, a2Z, a20, a21, X9, Ya, a22, a23, a24, Yb, a25, a26 int32
	var a27, a28, Yc, Yd, a29, a3a, a3b, Ye, a3c, a3d, a3e, a3f, Yf, Yg, a3g, a3h int32
	var a3i, Yh, a3j, a3k, a3l, a3m, Yi, s0, dS, Yj, a3n, a3o, a3p, Yk, a3q, a3r int32
	var a3s, k0, a3t, Yl, a3u, a3v, a3w, fb, a3x, k1, g5, Ym, Yn, Yo, a3y, a3z int32
	var a3A, Yp, a3B, a3C, Yq, Yr, Ys, fc, Yt, Yu, a3D, a3E, a3F, k2, a3G, Yv int32
	var a3H, a3I, a3J, fd, a3K, k3, g6, Yw, Yx, a3L, a3M, a3N, Yy, a3O, a3P, Yz int32
	var YA, YB, dT, YC, YD, a3Q, a3R, a3S, YE, a3T, a3U, a3V, k4, a3W, YF, a3X int32
	var a3Y, a3Z, fe, a30, k5, g7, YG, YH, a31, a32, a33, YI, a34, a35, YJ, YK int32
	var YL, a36, a37, a38, g8, a39, YM, a4a, a4b, a4c, YN, YO, YP, YQ, YR, YS int32
	var YT, YU, YV, s1, YW, YX, YY, s2, YZ, aJ, ff, a4d, a4e, a4f, a4g, a4h int32
	var Y0, a4i, a4j, a4k, a4l, a4m, Y1, a4n, a4o, a4p, a4q, a4r, Y2, a4s, a4t, a4u int32
	var a4v, a4w, Y3, a4x, a4y, a4z, a4A, a4B, Y4, a4C, a4D, a4E, a4F, a4G, s3, a4H int32
	var a4I, a4J, a4K, bp, Y5, a4L, a4M, a4N, Y6, a4O, a4P, a4Q, Y7, a4R, a4S, a4T int32
	var Y8, a4U, a4V, a4W, Y9, a4X, a4Y, a4Z, Za, a40, a41, a42, Zb, a43, a44, a45 int32
	var Zc, a46, a47, a48, k6, s4, a49, a5a, a5b, a5c, dU, a5d, s5, Zd, Ze, s6 int32
	var Zf, Zg, Zh, Zi, Zj, Zk, a5e, a5f, a5g, Zl, Zm, jv, a5h, a5i, dj, a5j int32
	var a5k, a5l, a5m, Zn, Zo, Zp, Zq, Zr, a5n, a5o, cB, Zs, Zt, a5p, a5q, a5r int32
	var Zu, Zv, a5s, a5t, jw, Zw, Zx, a5u, a5v, a5w, Zy, Zz, a5x, a5y, jx, ZA int32
	var ZB, a5z, a5A, a5B, ZC, ZD, a5C, a5D, jy, ZE, ZF, a5E, a5F, a5G, ZG, ZH int32
	var bq, ZI, ZJ, ZK, ZL, nC, ZM, ZN, ZO, a5H, bT, ZP, a5I, ZQ, s7, a5J int32
	var aK, a5K, a5L, a5M, ZR, ZS, a5N, a5O, ZT, ZU, ZV, a5P, a5Q, ZW, s8, dV int32
	var ZX, a5R, a5S, a5T, ZY, a5U, a5V, a5W, k7, a5X, ZZ, a5Y, a5Z, a50, fg, a51 int32
	var k8, g9, Z0, Z1, a52, a53, a54, Z2, a55, a56, Z3, Z4, Z5, Z6, s9, a57 int32
	var a58, a59, ha, a6a, Z7, Z8, a6b, a6c, a6d, Z9, aaa, aab, aac, aad, aae, ta int32
	var aaf, aag, aah, a6e, a6f, tb, cf, tc, aai, aaj, aak, a6g, aal, aam, cC, td int32
	var aan, aao, te, tf, aap, aaq, tg, a6h, cD, aar, a6i, a6j, aas, aat, a6k, a6l int32
	var aau, aav, aaw, a6m, a6n, aax, aay, a6o, a6p, a6q, aaz, hb, a6r, aaA, a6s, a6t int32
	var a6u, aaB, aaC, aaD, aaE, th, aaF, aaG, aaH, aaI, a6v, a6w, jz, aaJ, aaK, aaL int32
	var aaM, hc, aaN, cX, aaO, aaP, fh, ti, aaQ, aaR, aaS, a6x, cY, tj, a6y, a6z int32
	var a6A, nD, aaT, aaU, a6B, a6C, aaV, aaW, aaX, a6D, a6E, aaY, aaZ, a6F, a6G, tk int32
	var tl, a6H, aa0, a6I, a6J, a6K, a6L, tm, aa1, aa2, aa3, aa4, aa5, aa6, aa7, aa8 int32
	var a6M, a6N, jA, bH, aa9, aba, abb, cg, abc, abd, abe, dk, abf, abg, abh, tn int32
	var a6O, to, a6P, a6Q, abi, abj, tp, a6R, a6S, abk, abl, abm, a6T, a6U, abn, abo int32
	var a6V, a6W, a6X, abp, hd, a6Y, abq, a6Z, a60, a61, tq, abr, abs, tr, abt, abu int32
	var abv, abw, abx, aby, abz, a62, a63, dl, a64, a65, a66, a67, abA, abB, abC, abD int32
	var abE, a68, a69, cE, abF, abG, a7a, a7b, a7c, abH, abI, a7d, a7e, jB, abJ, abK int32
	var a7f, a7g, a7h, abL, abM, br, abN, abO, abP, abQ, nE, abR, abS, abT, a7i, az int32
	var abU, a7j, abV, ts, a7k, af, a7l, a7m, a7n, abW, abX, dW, abY, a7o, a7p, a7q int32
	var abZ, a7r, a7s, a7t, k9, a7u, ab0, a7v, a7w, a7x, fi, a7y, la, he, ab1, ab2 int32
	var a7z, a7A, a7B, ab3, a7C, a7D, ab4, ab5, ab6, ab7, fj, ab8, a7E, a7F, a7G, lb int32
	var a7H, ab9, a7I, a7J, a7K, fk, a7L, lc, hf, aca, acb, a7M, a7N, a7O, acc, a7P int32
	var a7Q, acd, ace, acf, acg, dX, ach, a7R, a7S, a7T, aci, a7U, a7V, a7W, ld, a7X int32
	var acj, a7Y, a7Z, a70, fl, a71, le, hg, ack, acl, a72, a73, a74, acm, a75, a76 int32
	var acn, aco, acp, acq, tt, a77, a78, a79, hh, a8a, acr, acs, a8b, a8c, a8d, act int32
	var acu, acv, acw, acx, acy, tu, acz, acA, acB, a8e, a8f, tv, cF, tw, acC, acD int32
	var acE, a8g, acF, dm, tx, ty, acG, acH, tz, tA, acI, acJ, tB, a8h, bs, acK int32
	var a8i, a8j, acL, acM, nF, dY, acN, a8k, a8l, a8m, acO, a8n, a8o, a8p, lf, a8q int32
	var acP, a8r, a8s, a8t, fm, a8u, lg, hi, acQ, acR, a8v, a8w, a8x, acS, a8y, a8z int32
	var acT, acU, acV, nG, fn, acW, a8A, a8B, a8C, lh, a8D, acX, a8E, a8F, a8G, fo int32
	var a8H, li, hj, acY, acZ, a8I, a8J, a8K, ac0, a8L, a8M, ac1, ac2, ac3, nH, dZ int32
	var ac4, a8N, a8O, a8P, ac5, a8Q, a8R, a8S, lj, a8T, ac6, a8U, a8V, a8W, fp, a8X int32
	var lk, hk, ac7, ac8, a8Y, a8Z, a80, ac9, a81, a82, ada, adb, adc, a83, a84, a85 int32
	var add, hl, a86, ade, a87, a88, a89, adf, adg, adh, adi, tC, adj, adk, adl, adm int32
	var adn, nI, tD, a9a, ado, a9b, hm, adp, a9c, a9d, tE, a9e, tF, a9f, adq, a9g int32
	var a9h, a9i, a9j, tG, adr, ads, adt, adu, adv, a9k, ll, adw, cG, adx, a9l, ady int32
	var bU, tH, adz, adA, tI, tJ, adB, adC, tK, a9m, bI, a9n, a9o, adD, adE, tL int32
	var d0, adF, adG, a9p, a9q, a9r, adH, a9s, a9t, a9u, lm, tM, a9v, a9w, a9x, a9y int32
	var d1, a9z, ln, a9A, a9B, a9C, adI, a9D, a9E, adJ, adK, adL, a9F, a9G, a9H, adM int32
	var hn, adN, a9I, adO, a9J, a9K, a9L, adP, adQ, adR, adS, tN, adT, adU, tO, adV int32
	var adW, a9M, a9N, dn, a9O, a9P, a9Q, a9R, adX, adY, adZ, ad0, ad1, a9S, a9T, jC int32
	var a9U, a9V, tP, a9W, jD, tQ, ad2, ad3, ad4, ad5, ad6, ad7, ad8, ad9, aea, a9X int32
	var a9Y, a9Z, a90, tR, aeb, aec, aed, a91, a92, ch, aee, tS, a93, aef, a94, a95 int32
	var bV, lo, do, aeg, a96, a97, a98, aeh, a99, baa, bab, lp, bac, aei, bad, bae int32
	var baf, fq, bag, lq, ho, aej, aek, bah, bai, baj, ael, bak, bal, aem, aen, aeo int32
	var aep, aeq, bam, ban, bao, hp, bap, aer, baq, bar, bas, aes, aet, aeu, aev, aew int32
	var aex, tT, aey, aez, aeA, aeB, bat, bau, lr, bav, aeC, baw, aeD, bax, bay, hq int32
	var tU, aeE, aeF, aeG, aeH, aeI, aeJ, hr, aeK, aA, aeL, aeM, aeN, aG, tV, aeO int32
	var baz, baA, ab, tW, baB, baC, baD, nJ, aeP, aeQ, aeR, tX, aeS, baE, baF, baG int32
	var aeT, baH, baI, baJ, baK, ls, tY, baL, baM, baN, baO, d2, baP, tZ, aeU, t0 int32
	var aeV, aeW, baQ, baR, baS, aeX, baT, baU, aeY, aeZ, ae0, ae1, t1, fr, ae2, baV int32
	var baW, baX, lt, t2, baY, baZ, ba0, ba1, t3, ba2, ba3, lu, ba4, ba5, ba6, ae3 int32
	var ae4, ba7, ba8, ae5, t4, ae6, ae7, ae8, t5, ae9, ba9, bba, bbb, lv, t6, bbc int32
	var bbd, bbe, bbf, d3, bbg, t7, afa, t8, afb, afc, bbh, bbi, bbj, afd, bbk, bbl int32
	var afe, aff, afg, afh, afi, bbm, bbn, fs, bbo, afj, bbp, afk, bbq, bbr, t9, afl int32
	var afm, ft, afn, bbs, bbt, bbu, lw, ua, bbv, bbw, bbx, bby, hs, bbz, lx, bbA int32
	var bbB, afo, ht, bbC, afp, afq, ub, afr, afs, aft, bbD, bbE, bbF, afu, bbG, bbH int32
	var afv, afw, afx, afy, bbI, bbJ, uc, hu, bbK, afz, bbL, bbM, bbN, afA, afB, afC int32
	var afD, afE, afF, afG, afH, afI, bbO, bbP, jE, aZ, afJ, afK, afL, ac, afM, afN int32
	var ah, jF, afO, afP, afQ, bbQ, A, bbR, bbS, afR, afS, d4, afT, bbT, bbU, bbV int32
	var afU, bbW, bbX, bbY, bbZ, bb0, bb1, afV, bb2, bb3, afW, afX, afY, bb4, bb5, bb6 int32
	var afZ, bb7, bb8, bb9, bca, af0, bcb, bcc, bcd, af1, bce, bcf, bcg, bch, af2, d5 int32
	var af3, bci, bcj, bck, af4, bcl, bcm, bcn, ly, bco, af5, bcp, bcq, bcr, ud, bcs int32
	var bct, lz, bcu, hv, ue, uf, af6, af7, bcv, bcw, bcx, af8, bcy, bcz, af9, aga int32
	var agb, fu, agc, bcA, bcB, bcC, lA, bcD, agd, bcE, bcF, bcG, ug, bcH, bcI, lB int32
	var bcJ, hw, uh, age, agf, bcK, bcL, bcM, agg, bcN, bcO, agh, agi, agj, d6, agk int32
	var bcP, bcQ, bcR, agl, bcS, bcT, bcU, lC, bcV, agm, bcW, bcX, bcY, ui, bcZ, bc0 int32
	var lD, bc1, hx, uj, agn, ago, bc2, bc3, bc4, agp, bc5, bc6, agq, agr, ags, fv int32
	var uk, agt, bc7, bc8, bc9, lE, ul, bda, bdb, bdc, bdd, um, bde, bdf, lF, bdg int32
	var bdh, bdi, agu, agv, bdj, bdk, agw, un, agx, agy, agz, uo, agA, bdl, bdm, bdn int32
	var lG, up, bdo, bdp, bdq, bdr, d7, bds, uq, agB, ur, agC, agD, bdt, bdu, bdv int32
	var agE, bdw, bdx, agF, agG, agH, fw, us, agI, bdy, bdz, bdA, lH, ut, bdB, bdC int32
	var bdD, bdE, uu, bdF, bdG, lI, bdH, bdI, bdJ, agJ, agK, bdK, bdL, agL, uv, agM int32
	var agN, agO, uw, agP, bdM, bdN, bdO, lJ, ux, bdP, bdQ, bdR, bdS, d8, bdT, uy int32
	var agQ, uz, agR, agS, bdU, bdV, bdW, agT, bdX, bdY, agU, agV, agW, fx, uA, agX int32
	var bdZ, bd0, bd1, lK, uB, bd2, bd3, bd4, bd5, uC, bd6, bd7, lL, bd8, bd9, bea int32
	var agY, agZ, beb, bec, ag0, uD, ag1, ag2, nK, bed, bee, uE, bef, ag3, beg, beh int32
	var bei, bej, uF, ag4, ag5, ag6, ag7, ag8, ag9, aha, ahb, bek, bel, jG, a0, ahc int32
	var ahd, ahe, nL, N, nM, ahf, ahg, O, nN, ahh, ahi, uG, bem, uH, ben, beo int32
	var ahj, ahk, d9, ahl, bep, beq, ber, ahm, bes, bet, beu, uI, bev, bew, bex, ahn int32
	var bey, bez, aho, ahp, ahq, uJ, beA, beB, beC, ahr, beD, beE, beF, beG, ahs, aht int32
	var uK, beH, beI, beJ, ahu, beK, beL, beM, beN, ahv, uL, ea, ahw, beO, beP, beQ int32
	var ahx, beR, beS, beT, lM, beU, ahy, beV, beW, beX, fy, beY, lN, hy, ahz, ahA int32
	var uM, beZ, be0, be1, ahB, be2, be3, ahC, ahD, ahE, fz, ahF, be4, be5, be6, lO int32
	var be7, ahG, be8, be9, bfa, fA, bfb, lP, hz, ahH, ahI, uN, bfc, bfd, bfe, ahJ int32
	var bff, bfg, ahK, ahL, ahM, eb, ahN, bfh, bfi, bfj, ahO, bfk, bfl, bfm, lQ, bfn int32
	var ahP, bfo, bfp, bfq, fB, bfr, lR, hA, ahQ, ahR, uO, bfs, bft, bfu, ahS, bfv int32
	var bfw, ahT, ahU, ahV, fC, ahW, bfx, bfy, bfz, lS, uP, bfA, bfB, bfC, bfD, ec int32
	var bfE, lT, uQ, bfF, bfG, bfH, ahX, bfI, bfJ, ahY, ahZ, ah0, fD, ah1, bfK, bfL int32
	var bfM, lU, uR, bfN, bfO, bfP, bfQ, ed, bfR, lV, uS, bfS, bfT, bfU, ah2, bfV int32
	var bfW, ah3, ah4, ah5, fE, ah6, bfX, bfY, bfZ, lW, uT, bf0, bf1, bf2, bf3, ee int32
	var bf4, lX, uU, bf5, bf6, bf7, ah7, bf8, bf9, ah8, ah9, aia, fF, aib, bga, bgb int32
	var bgc, lY, uV, bgd, bge, bgf, bgg, ef, bgh, lZ, uW, bgi, bgj, bgk, aic, bgl int32
	var bgm, aid, aie, aif, fG, aig, bgn, bgo, bgp, l1, uX, bgq, bgr, bgs, bgt, eg int32
	var bgu, l2, uY, bgv, bgw, bgx, aih, bgy, bgz, aii, aij, aik, uZ, bgA, bgB, bgC int32
	var hB, bgD, ail, bgE, bgF, bgG, aim, ain, u0, aio, aip, aiq, air, ais, ait, aiu int32
	var aiv, bgH, bgI, jH, bgJ, a1, aiw, aix, aiy, aiz, u1, aiA, aiB, u2, bgK, a2 int32
	var aiC, nO, bgL, aiD, bgM, ad, bgN, bgO, bgP, aiE, aiF, bgQ, bgR, aiG, aiH, aiI int32
	var bgS, bgT, aiJ, aiK, bgU, bgV, aiL, aiM, aiN, bgW, bgX, aiO, aiP, aiQ, bgY, bgZ int32
	var aiR, aiS, aiT, bg0, bg1, aiU, aiV, aiW, bg2, bg3, bg4, nP, bg5, bg6, aiX, u3 int32
	var aiY, fH, aiZ, ai0, bg7, bg8, bg9, l3, u4, bha, bhb, bhc, bhd, eh, bhe, l4 int32
	var bhf, bhg, bhh, ai1, bhi, bhj, ai2, ai3, ai4, ai5, ai6, u5, bhk, bhl, bhm, hC int32
	var ai7, bhn, ai8, ai9, bho, bhp, bhq, aja, ajb, ajc, ajd, aje, ajf, ajg, u6, ajh int32
	var aji, ajj, bhr, u7, ei, ajk, ajl, ak, ajm, ajn, as, ajo, u8, ajp, bhs, bht int32
	var I, u9, ajq, bhu, bhv, ajr, bhw, nQ, ajs, ajt, aju, va, ajv, bhx, bhy, bhz int32
	var ajw, bhA, bhB, bhC, bhD, ajx, bhE, bhF, bhG, bhH, ajy, bhI, bhJ, bhK, bhL, ajz int32
	var bhM, bhN, bhO, bhP, ajA, bhQ, bhR, bhS, bhT, bhU, bhV, bhW, ajB, ajC, bhX, bhY int32
	var ajD, vb, ajE, ajF, bhZ, bh0, bh1, ajG, bh2, bh3, bh4, bh5, ajH, ajI, ajJ, bh6 int32
	var bh7, ajK, ajL, ajM, bh8, bh9, ajN, ajO, ajP, bia, bib, ajQ, ajR, ajS, bic, bid int32
	var ajT, vc, ajU, vd, ajV, bie, bif, big, l5, ve, bih, bii, bij, bik, ej, bil int32
	var vf, ajW, vg, ajX, ajY, bim, bin, bio, ajZ, bip, biq, aj0, aj1, aj2, fI, aj3 int32
	var bir, bis, bit, l6, biu, aj4, biv, biw, bix, vh, biy, biz, l7, biA, hD, vi int32
	var aj5, aj6, biB, biC, biD, aj7, biE, biF, aj8, aj9, aka, akb, fJ, akc, biG, biH int32
	var biI, l8, vj, biJ, biK, biL, biM, vk, biN, biO, l9, biP, biQ, biR, biS, akd int32
	var hE, biT, vl, ake, akf, akg, biU, biV, biW, akh, biX, biY, aki, akj, akk, ek int32
	var akl, biZ, bi0, bi1, akm, bi2, bi3, bi4, ma, bi5, akn, bi6, bi7, bi8, vm, bi9 int32
	var bja, mb, bjb, hF, vn, ako, akp, bjc, bjd, bje, akq, bjf, bjg, akr, aks, akt int32
	var el, aku, bjh, bji, bjj, akv, bjk, bjl, bjm, mc, bjn, akw, bjo, bjp, bjq, vo int32
	var bjr, bjs, md, bjt, hG, vp, akx, aky, bju, bjv, bjw, akz, bjx, bjy, akA, akB int32
	var akC, em, akD, bjz, bjA, bjB, akE, bjC, bjD, bjE, me, bjF, akF, bjG, bjH, bjI int32
	var vq, bjJ, bjK, mf, bjL, hH, vr, akG, akH, bjM, bjN, bjO, akI, bjP, bjQ, akJ int32
	var akK, akL, akM, vs, akN, bjR, bjS, bjT, akO, bjU, bjV, bjW, bjX, mg, bjY, akP int32
	var bjZ, bj0, bj1, hI, bj2, vt, akQ, vu, akR, akS, vv, bj3, bj4, bj5, hJ, bj6 int32
	var akT, akU, bj7, bj8, bj9, akV, bka, bkb, akW, akX, akY, bkc, bkd, vw, hK, bke int32
	var akZ, bkf, bkg, bkh, ak0, ak1, ak2, ak3, ak4, ak5, ak6, ak7, ak8, aH, ak9, bki int32
	var bkj, bkk, ala, bkl, bkm, bkn, alb, bko, bkp, bkq, alc, bkr, bks, bkt, ald, bku int32
	var bkv, bkw, ale, bkx, bky, bkz, alf, bkA, bkB, bkC, alg, bkD, bkE, bkF, alh, bkG int32
	var bkH, bkI, ali, bkJ, bkK, bkL, alj, bkM, bkN, bkO, alk, bkP, bkQ, bkR, all, bkS int32
	var bkT, bkU, alm, aln, bkV, bkW, bkX, vx, alo, alp, bkY, bkZ, fK, bk0, alq, bk1 int32
	var alr, bk2, bk3, hL, vy, als, alt, hM, mh, bk4, bk5, nR, bk6, alu, bk7, bk8 int32
	var bk9, bla, blb, alv, vz, alw, alx, aly, en, blc, bld, ble, alz, vA, blf, alA int32
	var alB, alC, vB, blg, alD, alE, alF, blh, bli, alG, alH, blj, nS, alI, blk, alJ int32
	var nT, bll, blm, bln, blo, alK, vC, alL, vD, alM, alN, blp, blq, blr, bls, vE int32
	var alO, alP, alQ, alR, alS, vF, blt, alT, alU, alV, vG, blu, alW, alX, alY, nU int32
	var alZ, al0, al1, al2, vH, al3, al4, al5, blv, blw, fL, blx, al6, bly, al7, blz int32
	var blA, fM, vI, al8, al9, blB, blC, fN, blD, ama, blE, amb, blF, blG, jI, nV int32
	var amc, amd, ame, blH, blI, jJ, amf, amg, amh, ami, amj, amk, blJ, blK, blL, vJ int32
	var aml, amm, blM, dp, a3, amn, at, amo, amp, amq, aB, amr, ams, amt, blN, aa int32
	var blO, blP, amu, amv, eo, amw, blQ, blR, blS, mi, blT, amx, blU, blV, blW, fO int32
	var blX, mj, hN, amy, amz, amA, blY, blZ, bl0, amB, bl1, bl2, amC, vK, amD, amE int32
	var cZ, amF, bl3, bl4, bl5, amG, bl6, bl7, bl8, mk, bl9, amH, bma, bmb, bmc, fP int32
	var bmd, ml, hO, amI, amJ, amK, bme, bmf, bmg, amL, bmh, bmi, amM, nW, amN, amO int32
	var ep, amP, bmj, bmk, bml, amQ, bmm, bmn, bmo, mm, vL, bmp, bmq, bmr, bms, dq int32
	var bmt, bmu, vM, amR, mn, bmv, bmw, bmx, amS, bmy, bmz, amT, amU, amV, amW, eq int32
	var amX, bmA, bmB, bmC, amY, bmD, bmE, bmF, mo, vN, bmG, bmH, bmI, bmJ, er, bmK int32
	var mp, bmL, bmM, bmN, amZ, bmO, bmP, am0, am1, am2, bmQ, bmR, am3, hP, bmS, am4 int32
	var bmT, bmU, bmV, am5, am6, am7, am8, am9, ana, anb, anc, and, ane, anf, ang, anh int32
	var ani, mq, bmW, bmX, dr, bmY, bmZ, bm0, bm1, anj, ank, anl, anm, bm2, bm3, cH int32
	var ann, ano, bm4, bm5, bm6, anp, anq, anr, bm7, bm8, jK, ans, bm9, bna, bnb, ant int32
	var anu, vO, a4, anv, anw, anx, bJ, anz, anA, anB, cI, anC, anD, anE, bnc, a5 int32
	var bnd, bne, anF, anG, fQ, anH, bnf, bng, bnh, mr, bni, anI, bnj, bnk, bnl, fR int32
	var bnm, ms, hQ, anJ, anK, anL, bnn, bno, bnp, anM, bnq, bnr, anN, anO, anP, es int32
	var anQ, bns, bnt, bnu, anR, bnv, bnw, bnx, mt, bny, anS, bnz, bnA, bnB, fS, bnC int32
	var mu, hR, anT, anU, anV, bnD, bnE, bnF, anW, bnG, bnH, anX, anY, anZ, bnI, bnJ int32
	var an0, hS, bnK, an1, bnL, bnM, bnN, an2, an3, an4, an5, an6, an7, an8, an9, bnO int32
	var bnP, jL, aoa, a6, aob, aoc, aod, aoe, bW, aof, aog, c0, aoh, aoi, aoj, bnQ int32
	var a7, bnR, bnS, aok, aol, fT, aom, bnT, bnU, bnV, mv, bnW, aon, bnX, bnY, bnZ int32
	var fU, bn0, mw, hT, aoo, aop, aoq, bn1, bn2, bn3, aor, bn4, bn5, aos, aot, aou int32
	var et, aov, bn6, bn7, bn8, aow, bn9, boa, bob, mx, boc, aox, bod, boe, bof, fV int32
	var bog, my, hU, aoy, aoz, aoA, boh, boi, boj, aoB, bok, bol, aoC, aoD, aoE, bom int32
	var bon, aoF, hV, boo, aoG, bop, boq, bor, aoH, aoI, aoJ, aoK, aoL, aoM, aoN, aoO int32
	var aoP, bos, bot, jM, a8, aoQ, aoR, aoS, aoT, aU, vP, aoU, aoV, bt, bou, bov int32
	var bu, aoW, aoX, bow, R, box, boy, aoY, aoZ, c1, ao0, boz, boA, boB, ao1, boC int32
	var boD, boE, ao2, boF, boG, boH, ao3, boI, boJ, boK, boL, boM, boN, ao4, boO, boP int32
	var ao5, ao6, ao7, boQ, boR, boS, ao8, boT, boU, boV, boW, ao9, apa, boX, boY, boZ int32
	var apb, bo0, bo1, bo2, bo3, apc, apd, bo4, bo5, bo6, ape, bo7, bo8, bo9, bpa, apf int32
	var apg, bpb, bpc, bpd, aph, bpe, bpf, bpg, bph, api, apj, eu, apk, apl, bpi, bpj int32
	var bpk, apm, bpl, bpm, bpn, mz, bpo, apn, bpp, bpq, bpr, vQ, bps, bpt, mA, bpu int32
	var hW, apo, vR, app, apq, bpv, bpw, bpx, apr, bpy, bpz, aps, apt, apu, fW, apv int32
	var bpA, bpB, bpC, mB, bpD, apw, bpE, bpF, bpG, vS, bpH, bpI, mC, bpJ, hX, vT int32
	var apx, apy, bpK, bpL, bpM, apz, bpN, bpO, apA, apB, apC, bpP, bpQ, hY, apD, bpR int32
	var apE, bpS, bpT, bpU, apF, apG, apH, apI, apJ, apK, apL, apM, apN, apO, hZ, jN int32
	var a9, bpV, bpW, bpX, bpY, bpZ, bp0, bp1, bp2, bp3, bp4, bp5, bp6, bp7, bp8, bp9 int32
	var bqa, ci, apP, bqb, bqc, bqd, apQ, bqe, bqf, bqg, apR, bqh, bqi, bqj, apS, bqk int32
	var bql, bqm, apT, bqn, bqo, bqp, mD, vU, bqq, bqr, bqs, bqt, ev, bqu, apU, apV int32
	var apW, apX, apY, apZ, ap0, ap1, bqv, bqw, bqx, ap2, ap3, jO, ap4, ap5, bqy, bqz int32
	var bqA, ap6, ap7, ap8, ap9, aqa, aqb, vV, vW, aqc, nX, nY, aqd, vX, vY, vZ int32
	var aqe, aqf, v0, v1, v2, aqg, aqh, ew, aqi, v3, bqB, aqj, aqk, aql, v4, bqC int32
	var aqm, aqn, aqo, aqp, aqq, aqr, aqs, aqt, v5, aqu, aqv, v6, aqw, aqx, v7, aqy int32
	var aqz, aqA, aqB, aqC, aqD, v8, aqE, v9, wa, aqF, aqG, aqH, aqI, wb, aqJ, wc int32
	var aqK, wd, we, wf, wg, wh, nZ, n0, n1, n2, aqL, aqM, aqN, aqO, aqP, aqQ int32
	var aqR, aqS, aqT, aqU, aqV, aqW, wi, aqX, aqY, wj, wk, aqZ, aq0, aq1, aq2, aq3 int32
	var aq4, aq5, aq6, aq7, aq8, aq9, n3, n4, n5, n6, mE, ara, wl, arb, wm, arc int32
	var ard, jP, jQ, are, wn, n7, n8, arf, n9, oa, ob, oc, arg, arh, ari, arj int32
	var wo, wp, wq, ark, arl, wr, arm, arn, aro, arp, ws, arq, wt, mF, arr, wu int32
	var ars, aL, aM, aN, aO, art, aru, arv, arw, arx, wv, ary, arz, arA, arB, arC int32
	var arD, arE, arF, arG, ww, arH, arI, arJ, arK, arL, arM, arN, arO, arP, arQ, wx int32
	var arR, arS, arT, arU, arV, arW, arX, arY, wy, wz, arZ, ar0, wA, ar1, ar2, od int32
	var ar3, ar4, ar5, ar6, ar7, ar8, ar9, asa, wB, wC, wD, wE, bv, bw, bx, by int32
	var bz, asb, asc, asd, wF, aP, aQ, ase, asf, asg, wG, ash, asi, asj, ask, asl int32
	var asm, asn, aso, asp, asq, asr, ass, ast, wH, asu, h0, asv, wI, oe, of, og int32
	var asw, oh, wJ, asx, asy, asz, asA, asB, asC, h1, h2, h3, h4, mG, mH, mI int32
	var asD, asE, asF, asG, asH, asI, asJ, wK, oi, oj, asK, asL, asM, wL, asN, asO int32
	var fX, asP, asQ, wM, wN, wO, wP, wQ, asR, ok, ol, om, on, oo, asS, asT int32
	var asU, asV, wR, wS, wT, wU, asW, asX, c2, c3, c4, asY, asZ, as0, wV, as1 int32
	var as2, p, q, r, s, t, as3, h5, as4, as5, wW, wX, as6, jR, jS, jT int32
	var wY, wZ, mJ, as7, cJ, cK, cL, cM, fY, fZ, f0, f1, f2, as8, ds, dt int32
	var w0, as9, ata, atb, atc, atd, ate, op, oq, atf, atg, w1, ath, ati, atj, atk int32
	var bX, bY, bZ, ex, ey, ez, eA, atl, atm, atn, ato, atp, atq, atr, ats, att int32
	var atu, atv, du, dv, dw, atw, atx, w2, cj, ck, cl, aC, aD, aE, aF, aty int32
	var atz, atA, w3, atB, atC, w4, atD, atE, w5, atF, atG, w6, atH, atI, w7, atJ int32
	var atK, w8, atL, atM, w9, atN, atO, xa, Y, Z, atP, ba, bb, bc, bd, be int32
	var bf, bg, u, v, w, x, y, atQ, d, e, f, g, c, h, i, atR int32
	var atS, xb, xc, xd, xe, xf, xg, B, C, D, E, F, G, atT, atU, mK int32
	var mL, mM, mN, mO, h6, h7, h8, h9, ia, ib, atV, atW, f3, f4, f5, f6 int32
	var f7, T, U, V, S, W, atX, atY, atZ, X, jU, or, os, bqD, bqE, bqF int32
	var xh, at0, at1, at2, ot, ou, at3, f8, f9, at4, k, j, l, n, o, ov int32
	var at5, at6, b0, bh, b1, c5, c6, ow, at7, at8, at9, aua, aub, auc, bqG, aud int32
	var bqH, bqI, xi, aue, ox, bqJ, auf, aug, bqK, bqL, bqM, bqN, eB, bqO, bqP, auh int32
	var xj, xk int32
	var bqQ, bqR, bqS, bqT, oy, bqU, bqV, bqW, bqX, bqY, bqZ, bq0, bq1, bq2, bq3, bq4 int64
	var bq5, bq6, bq7, bq8, bq9 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aur, aA2, aBj, aBz, aBY, aB5, aCz, aCM, aC2, aDb, aEA, aEP, aE0, aFX, aGD, aGU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aHd, aHu, aHN, aJl, aJA, aJL, aKJ, aLx, aLN, aL4, aMn, aMH, aM0, aOd, aOq, aOz
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aPq, aPX, aRr, aRE, aRU, aSb, aSm, aTz, aT2, aUU, aVa, aVq, aVz, aV1, aWY, aXf
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aXw, aXE, aX7, aZo, aZE, aZU, a0a, a0j, a0S, a1u, a1M, a1X, a3x, a3K, a30, a39
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a5d, a51, a6a, a6r, a6H, a6Y, a7y, a7L, a71, a8a, a8u, a8H, a8X, a86, a9f, a9z
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a9I, bag, bap, baP, ba2, bbg, bbz, bbK, bcs, bcH, bcZ, bde, bds, bdF, bdT, bd6
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bef, beY, bfb, bfr, bfE, bfR, bf4, bgh, bgu, bgD, bhe, bhn, bil, biy, biN, bi9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bjr, bjJ, bj2, bke, bk9, blX, bmd, bmt, bmK, bmS, bnm, bnC, bnK, bn0, bog, boo
	_, _, _, _ = bps, bpH, bpR, bqu
	mP = 0
	aui = m.G0
	b = aui - 304
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = mP
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = mP
	auj = m.G1
	xl = *(*int32)(unsafe.Add(a, uint32(auj)+uint32(_consts[0])))
	if xl == mP {
		goto oU
	}
	if xl == l0 {
		xj = b
		xk = mP
		goto c8
	}
	auk = m.G1
	aul = m.G6
	aum = *(*int32)(unsafe.Add(a, uint32(aul)))
	m.Env.PyErr_SetString(m, aum, auk+101068)
	a = m.M
	xj = b
	xk = -1
c8:
	m.G0 = xj + 304
	return xk
oU:
	xm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < xm {
		goto oV
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = xm + 1
oV:
	xn = m.G1
	*(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[0]))) = l0
	mQ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xn)+uint32(_consts[1]))) = mQ
	ic = 1
	if mQ == 0 {
		goto aG
	}
	xo = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if 1073741823 < xo {
		goto oW
	}
	*(*int32)(unsafe.Add(a, uint32(mQ))) = xo + 1
oW:
	xp = m.G1
	xq = m.Env.PyImport_AddModuleRef(m, xp+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xp)+uint32(_consts[2]))) = xq
	if xq == 0 {
		goto aG
	}
	xr = m.G1
	xs = m.Env.PyImport_AddModuleRef(m, xr+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xr)+uint32(_consts[3]))) = xs
	if xs == 0 {
		goto aG
	}
	xt = 0
	oz = m.G1
	aun = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[0])))
	auo = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[2])))
	aup = m.Env.PyObject_SetAttrString(m, aun, oz+84169, auo)
	a = m.M
	if aup < xt {
		f8 = xt
		f9 = ic
		goto C
	}
	auq = m.G7
	oA = *(*int32)(unsafe.Add(a, uint32(auq)))
	if oA&-65536 == 51314688 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(oA) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(oA)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	oB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = oB + 19935
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = oB + 46433
	xu = b + 64
	aur = m.Env.PyOS_snprintf(m, xu, int32(200), oB+68343, b+32)
	a = m.M
	oC = 0
	aus = m.Env.PyErr_WarnEx(m, oC, xu, int32(1))
	a = m.M
	if oC <= aus {
		goto c9
	}
	xv = 0
	k = oC
	j = b
	l = 1
	n = xv
	o = xv
b:
	ov = *(*int32)(unsafe.Add(a, uint32(j)+296))
	if ov == 0 {
		goto aH
	}
	at5 = *(*int32)(unsafe.Add(a, uint32(ov)))
	if 1073741823 < at5 {
		goto aH
	}
	at6 = at5 + -1
	*(*int32)(unsafe.Add(a, uint32(ov))) = at6
	if at6 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, ov)
	a = m.M
aH:
	b0 = k
	bh = j
	b1 = n
	c5 = l
	c6 = o
v:
	ow = *(*int32)(unsafe.Add(a, uint32(bh)+292))
	if ow == 0 {
		goto aI
	}
	at7 = *(*int32)(unsafe.Add(a, uint32(ow)))
	if 1073741823 < at7 {
		goto aI
	}
	at8 = at7 + -1
	*(*int32)(unsafe.Add(a, uint32(ow))) = at8
	if at8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, ow)
	a = m.M
aI:
	if b1 == 0 {
		goto aJ
	}
	at9 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < at9 {
		goto aJ
	}
	aua = at9 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = aua
	if aua != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aJ:
	if b0 == 0 {
		goto aK
	}
	aub = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aub {
		goto aK
	}
	auc = aub + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = auc
	if auc != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aK:
	bqG = m.G1
	aud = *(*int32)(unsafe.Add(a, uint32(bqG)+uint32(_consts[0])))
	if aud == 0 {
		goto oX
	}
	bqH = m.G1
	bqI = *(*int32)(unsafe.Add(a, uint32(bqH)+uint32(_consts[1])))
	if c6^1|base.B2i32(bqI == 0) != 0 {
		ox = aud
		goto oY
	}
	xi = m.G1
	Fn1222(m, xi+19930, c5, xi+1806)
	a = m.M
	aue = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[0])))
	if aue == 0 {
		eB = bh
		goto D
	}
	ox = aue
oY:
	bqJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bqJ)+uint32(_consts[0]))) = 0
	auf = *(*int32)(unsafe.Add(a, uint32(ox)))
	if 1073741823 < auf {
		eB = bh
		goto D
	}
	aug = auf + -1
	*(*int32)(unsafe.Add(a, uint32(ox))) = aug
	if aug != 0 {
		eB = bh
		goto D
	}
	m.Env.X_Py_Dealloc(m, ox)
	a = m.M
	eB = bh
D:
	bqO = m.G1
	bqP = *(*int32)(unsafe.Add(a, uint32(bqO)+uint32(_consts[0])))
	if bqP != 0 {
		goto oZ
	}
	auh = -1
o0:
	xj = eB
	xk = auh
	goto c8
C:
	at4 = 0
	k = f8
	j = b
	l = f9
	n = at4
	o = at4
	goto b
aG:
	f8 = 0
	f9 = ic
	goto C
c9:
	oD = 0
	aut = m.G1
	xw = m.Env.PyTuple_New(m, oD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aut)+uint32(_consts[4]))) = xw
	if xw == oD {
		f8 = oD
		f9 = ic
		goto C
	}
	oE = 0
	xx = m.G1
	xy = m.Env.PyBytes_FromStringAndSize(m, xx+104833, oE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xx)+uint32(_consts[5]))) = xy
	if xy == oE {
		f8 = oE
		f9 = ic
		goto C
	}
	oF = 0
	xz = m.G1
	xA = m.Env.PyUnicode_FromStringAndSize(m, xz+104833, oF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xz)+uint32(_consts[6]))) = xA
	if xA == oF {
		f8 = oF
		f9 = ic
		goto C
	}
	oG = 0
	b2 = m.Env.PyBytes_FromStringAndSize(m, oG, int32(11377))
	a = m.M
	if b2 == oG {
		f8 = oG
		f9 = ic
		goto C
	}
	jV = b2 + 16
	xB = 0
	xC = xB
	oH = xB
o1:
	auu = m.G1
	auv = int32(*(*uint8)(unsafe.Add(a, uint32(auu+152080+oH))))
	id = xC
	mR = auv | 65280
	ga = oH + 1
o2:
	if mR&1 == 0 {
		goto o3
	}
	auw = m.G1
	aux = int32(*(*uint8)(unsafe.Add(a, uint32(auw+152080+ga))))
	*(*uint8)(unsafe.Add(a, uint32(jV+id))) = uint8(aux)
	xD = 1
	mT = id + xD
	mU = ga + xD
o4:
	if 11377 <= uint32(mT) {
		goto o5
	}
	if mR&512 == 0 {
		xC = mT
		oH = mU
		goto o1
	}
	id = mT
	mR = int32(uint32(mR) >> 1)
	ga = mU
	goto o2
o5:
	if mU != 6288 {
		goto o6
	}
	oM = 0
	oN = oM
	mV = oM
	oO = oM
o7:
	auB = m.G1
	auC = int32(*(*uint16)(unsafe.Add(a, uint32(auB+149664+mV))))
	xH = auC & 511
	xI = 0
	mW = m.Env.PyUnicode_DecodeUTF8(m, jV+oN, xH, xI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mW
	if mW == xI {
		mX = mW
		goto da
	}
	if uint32(oO) < 66 {
		mX = mW
		goto da
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	auD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	mX = auD
da:
	if mX != 0 {
		goto o8
	}
	xJ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < xJ {
		goto ak
	}
	xK = xJ + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = xK
	if xK != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
ak:
	f8 = 0
	f9 = 1
	goto C
o3:
	xE = ga + 2
	auy = m.G1
	xF = auy + 152080 + ga
	xG = int32(*(*int8)(unsafe.Add(a, uint32(xF))))
	oI = xG & 255
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(xF+1))))
	if xG <= -1 {
		goto o9
	}
	oJ = xE
	mS = jW
	oK = oI
db:
	oL = mS + 3
	if oL == 0 {
		goto pa
	}
	base.MemoryCopy(m, jV+id, jV+(id-(oK+mS))+-3, oL)
pa:
	mT = oL + id
	mU = oJ
	goto o4
o9:
	if !(base.I32_extend8_s(jW) < 0) {
		oJ = xE
		mS = jW & 31
		oK = jW<<2&384 + oI
		goto db
	}
	auz = m.G1
	auA = int32(*(*uint8)(unsafe.Add(a, uint32(auz+152080+ga+2))))
	oJ = ga + 3
	mS = auA
	oK = jW<<7&16256 + oI
	goto db
al:
	at3 = 0
	k = at3
	j = b
	l = ot
	n = ou
	o = at3
	goto b
dc:
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
	f8 = 0
	f9 = at2
	goto C
o6:
	bqD = m.G1
	bqE = m.G6
	bqF = *(*int32)(unsafe.Add(a, uint32(bqE)))
	m.Env.PyErr_SetString(m, bqF, bqD+67512)
	a = m.M
	xh = 1
	at0 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < at0 {
		ot = xh
		ou = 0
		goto al
	}
	at1 = at0 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = at1
	if at1 != 0 {
		ot = xh
		ou = 0
		goto al
	}
	at2 = xh
	goto dc
pb:
	oP = xL
	mY = -276
pc:
	xN = m.G1
	auF = int32(*(*uint16)(unsafe.Add(a, uint32(xN+151792+mY+276))))
	xO = auF & 511
	xP = m.Env.PyBytes_FromStringAndSize(m, jV+oP, xO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xN+881604+mY+3152))) = xP
	if xP != 0 {
		goto pd
	}
	oQ = 1
	xQ = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < xQ {
		ot = oQ
		ou = 0
		goto al
	}
	xR = xQ + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = xR
	if xR != 0 {
		ot = oQ
		ou = 0
		goto al
	}
	at2 = oQ
	goto dc
o8:
	auE = m.G1
	*(*int32)(unsafe.Add(a, uint32(auE+881604+mV+756))) = mX
	xL = oN + xH
	xM = oO + 1
	if xM != 530 {
		oN = xL
		mV = mV + 4
		oO = xM
		goto o7
	}
	goto pb
pe:
	xT = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < xT {
		goto dd
	}
	xU = xT + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = xU
	if xU != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
dd:
	oR = 756
pf:
	auG = m.G1
	auH = *(*int32)(unsafe.Add(a, uint32(auG+881604+oR)))
	auI = m.Env.PyObject_Hash(m, auH)
	a = m.M
	if auI == -1 {
		goto ak
	}
	xV = oR + 4
	if xV != 3152 {
		oR = xV
		goto pf
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1152921504606846976
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 1000000000000000000
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1125899906842624
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 1000000000000000
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 1000000000000
	auJ = m.G1
	xW = -112
	ie = 0
	mZ = xW
	oS = auJ + 158368
	oT = b + xW
pg:
	if 15 < uint32(ie) {
		goto ph
	}
	auK = m.G1
	bqQ = int64(*(*int8)(unsafe.Add(a, uint32(auK+158384+ie))))
	oy = bqQ
aL:
	auM = m.G1
	xX = m.Env.PyLong_FromLongLong(m, oy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(auM+881604+mZ+3264))) = xX
	if xX == 0 {
		goto ak
	}
	xY = mZ + 4
	if xY != 0 {
		ie = ie + 1
		mZ = xY
		oS = oS + 2
		oT = oT + 8
		goto pg
	}
	auN = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = auN
	xZ = 1
	jX = m.Env.PyTuple_Pack(m, xZ, b+16)
	a = m.M
	if jX == 0 {
		goto pi
	}
	x0 = m.G1
	x1 = Fn1176(m, 0, x0+693140, jX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[7]))) = x1
	x2 = *(*int32)(unsafe.Add(a, uint32(jX)))
	if 1073741823 < x2 {
		x4 = x1
		goto pj
	}
	x3 = x2 + -1
	*(*int32)(unsafe.Add(a, uint32(jX))) = x3
	if x3 != 0 {
		goto pk
	}
	m.Env.X_Py_Dealloc(m, jX)
	a = m.M
pk:
	auO = m.G1
	auP = *(*int32)(unsafe.Add(a, uint32(auO)+uint32(_consts[7])))
	x4 = auP
pj:
	if x4 != 0 {
		goto pl
	}
pi:
	auQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if auQ != 0 {
		jU = xZ
		goto U
	}
pl:
	x5 = 0
	auR = m.Env.PyErr_Occurred(m)
	a = m.M
	if auR != 0 {
		X = x5
		goto f
	}
	auS = m.Env.PyErr_Occurred(m)
	a = m.M
	if auS != 0 {
		X = x5
		goto f
	}
	oU = m.G1
	x6 = 0
	auT = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[7])))
	x7 = Fn1176(m, auT, oU+693224, x6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[8]))) = x7
	if x7 != 0 {
		goto pm
	}
	auU = m.Env.PyErr_Occurred(m)
	a = m.M
	if auU != 0 {
		X = x6
		goto f
	}
pm:
	auV = m.G1
	auW = *(*int32)(unsafe.Add(a, uint32(auV)+uint32(_consts[9])))
	if auW == 0 {
		goto pn
	}
	x8 = 0
	oV = m.G1
	auX = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[0])))
	auY = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[10])))
	auZ = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[11])))
	au0 = m.Env.PyObject_SetAttr(m, auX, auY, auZ)
	a = m.M
	if au0 < x8 {
		X = x8
		goto f
	}
pn:
	oW = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if oW != 0 {
		goto po
	}
	jU = 1
U:
	or = 0
	os = jU
aM:
	k = or
	j = b
	l = os
	n = 0
	o = 1
	goto b
pd:
	xS = mY + 4
	if xS != 0 {
		oP = oP + xO
		mY = xS
		goto pc
	}
	goto pe
ph:
	if !(17 < uint32(ie)) {
		bqR = int64(*(*int16)(unsafe.Add(a, uint32(oS))))
		oy = bqR
		goto aL
	}
	if !(21 < uint32(ie)) {
		auL = m.G1
		bqS = int64(*(*int32)(unsafe.Add(a, uint32(auL+158416+mZ+40))))
		oy = bqS
		goto aL
	}
	bqT = *(*int64)(unsafe.Add(a, uint32(oT)))
	oy = bqT
	goto aL
f:
	or = X
	os = 1
	goto aM
po:
	au1 = m.G1
	au2 = m.Env.PyDict_GetItemString(m, oW, au1+19935)
	a = m.M
	if au2 != 0 {
		goto pp
	}
	x9 = 0
	ya = m.G1
	au3 = *(*int32)(unsafe.Add(a, uint32(ya)+uint32(_consts[0])))
	au4 = m.Env.PyDict_SetItemString(m, oW, ya+19935, au3)
	a = m.M
	if au4 < x9 {
		X = x9
		goto f
	}
pp:
	yb = 0
	au5 = Fn1177(m)
	a = m.M
	if au5 < yb {
		X = yb
		goto f
	}
	yc = 0
	au6 = Fn1178(m)
	a = m.M
	if au6 < yc {
		X = yc
		goto f
	}
	yd = 0
	au7 = Fn1179(m)
	a = m.M
	if au7 < yd {
		X = yd
		goto f
	}
	au8 = m.G1
	ye = m.G5
	*(*int32)(unsafe.Add(a, uint32(au8)+uint32(_consts[12]))) = ye
	m0 = *(*int32)(unsafe.Add(a, uint32(ye)))
	if m0 < 1073741824 {
		goto pq
	}
	au9 = m.G1
	ava = m.G5
	*(*int32)(unsafe.Add(a, uint32(au9)+uint32(_consts[13]))) = ava
de:
	yg = 0
	avd = Fn1180(m)
	a = m.M
	if avd < yg {
		X = yg
		goto f
	}
	yh = 0
	ave = Fn1181(m)
	a = m.M
	if ave < yh {
		X = yh
		goto f
	}
	yi = 0
	avf = Fn1182(m)
	a = m.M
	if avf < yi {
		X = yi
		goto f
	}
	yj = 0
	avg = Fn1183(m)
	a = m.M
	if avg < yj {
		X = yj
		goto f
	}
	yk = 0
	avh = Fn1184(m)
	a = m.M
	if avh < yk {
		X = yk
		goto f
	}
	yl = 0
	avi = Fn1185(m)
	a = m.M
	if avi < yl {
		X = yl
		goto f
	}
	ym = 0
	avj = Fn1186(m)
	a = m.M
	if avj < ym {
		X = ym
		goto f
	}
	yn = 0
	avk = Fn1187(m)
	a = m.M
	if avk < yn {
		X = yn
		goto f
	}
	yo = 0
	avl = Fn1188(m)
	a = m.M
	if avl < yo {
		X = yo
		goto f
	}
	yp = 0
	avm = Fn1189(m)
	a = m.M
	if avm < yp {
		X = yp
		goto f
	}
	yq = 0
	avn = Fn1190(m)
	a = m.M
	if avn < yq {
		X = yq
		goto f
	}
	yr = 0
	avo = Fn1191(m)
	a = m.M
	if avo < yr {
		X = yr
		goto f
	}
	ys = 0
	avp = Fn1192(m)
	a = m.M
	if avp < ys {
		X = ys
		goto f
	}
	yt = 0
	avq = Fn1193(m)
	a = m.M
	if avq < yt {
		X = yt
		goto f
	}
	yu = 0
	avr = Fn1194(m)
	a = m.M
	if avr < yu {
		X = yu
		goto f
	}
	yv = 0
	avs = Fn1195(m)
	a = m.M
	if avs < yv {
		X = yv
		goto f
	}
	yw = 0
	avt = Fn1196(m)
	a = m.M
	if avt < yw {
		X = yw
		goto f
	}
	yx = 0
	avu = Fn1197(m)
	a = m.M
	if avu < yx {
		X = yx
		goto f
	}
	yy = 0
	avv = Fn1198(m)
	a = m.M
	if avv < yy {
		X = yy
		goto f
	}
	yz = 0
	avw = Fn1199(m)
	a = m.M
	if avw < yz {
		X = yz
		goto f
	}
	yA = 0
	avx = Fn1200(m)
	a = m.M
	if avx < yA {
		X = yA
		goto f
	}
	yB = 0
	avy = Fn1201(m)
	a = m.M
	if avy < yB {
		X = yB
		goto f
	}
	yC = 0
	avz = Fn1202(m)
	a = m.M
	if avz < yC {
		X = yC
		goto f
	}
	yD = 0
	avA = Fn1203(m)
	a = m.M
	if avA < yD {
		X = yD
		goto f
	}
	yE = 0
	avB = Fn1204(m)
	a = m.M
	if avB < yE {
		X = yE
		goto f
	}
	yF = 0
	avC = Fn1205(m)
	a = m.M
	if avC < yF {
		X = yF
		goto f
	}
	m1 = 0
	avD = m.G1
	avE = *(*int32)(unsafe.Add(a, uint32(avD)+uint32(_consts[14])))
	ig = Fn1206(m, avE, m1, m1)
	a = m.M
	if ig == m1 {
		X = m1
		goto f
	}
	yG = 0
	yH = m.G1
	avF = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[1])))
	avG = *(*int32)(unsafe.Add(a, uint32(yH)+uint32(_consts[14])))
	avH = m.Env.PyDict_SetItem(m, avF, avG, ig)
	a = m.M
	if yG <= avH {
		goto pr
	}
	ba = yG
	bb = ig
	bc = 1
m:
	bd = ba
	be = 0
	bf = bb
	bg = bc
n:
	u = bd
	v = be
	w = bf
	x = bg
	y = 0
d:
	atQ = 0
	d = u
	e = atQ
	f = v
	g = atQ
	c = w
	h = x
	i = y
a:
	atR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < atR {
		goto df
	}
	atS = atR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = atS
	if atS != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
df:
	xb = g
	xc = e
	xd = f
	xe = d
	xf = h
	xg = i
ps:
	if xe == 0 {
		mK = xb
		mL = xc
		mM = xd
		mN = xf
		mO = xg
		goto aN
	}
	B = xb
	C = xc
	D = xd
	E = xe
	F = xf
	G = xg
e:
	atT = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < atT {
		mK = B
		mL = C
		mM = D
		mN = F
		mO = G
		goto aN
	}
	atU = atT + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = atU
	if atU != 0 {
		mK = B
		mL = C
		mM = D
		mN = F
		mO = G
		goto aN
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	mK = B
	mL = C
	mM = D
	mN = F
	mO = G
aN:
	if mM == 0 {
		f3 = b
		f4 = mK
		f5 = mL
		f6 = mN
		f7 = mO
		goto O
	}
	h6 = b
	h7 = mK
	h8 = mL
	h9 = mM
	ia = mN
	ib = mO
am:
	atV = *(*int32)(unsafe.Add(a, uint32(h9)))
	if 1073741823 < atV {
		f3 = h6
		f4 = h7
		f5 = h8
		f6 = ia
		f7 = ib
		goto O
	}
	atW = atV + -1
	*(*int32)(unsafe.Add(a, uint32(h9))) = atW
	if atW != 0 {
		f3 = h6
		f4 = h7
		f5 = h8
		f6 = ia
		f7 = ib
		goto O
	}
	m.Env.X_Py_Dealloc(m, h9)
	a = m.M
	f3 = h6
	f4 = h7
	f5 = h8
	f6 = ia
	f7 = ib
O:
	if f7 == 0 {
		goto pt
	}
	T = f3
	U = f6
	V = f4
	S = f7
	W = f5
g:
	atX = 1
	atY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < atY {
		goto dg
	}
	atZ = atY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = atZ
	if atZ != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	k = W
	j = T
	l = U
	n = V
	o = atX
	goto b
pq:
	avb = m.G1
	yf = m.G5
	*(*int32)(unsafe.Add(a, uint32(avb)+uint32(_consts[13]))) = yf
	*(*int32)(unsafe.Add(a, uint32(yf))) = m0 + 1
	if m0 == 1073741823 {
		goto de
	}
	avc = m.G5
	*(*int32)(unsafe.Add(a, uint32(avc))) = m0 + 2
	goto de
pr:
	yI = *(*int32)(unsafe.Add(a, uint32(ig)))
	if 1073741823 < yI {
		goto dh
	}
	yJ = yI + -1
	*(*int32)(unsafe.Add(a, uint32(ig))) = yJ
	if yJ != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, ig)
	a = m.M
dh:
	oX = 1
	oY = 0
	avI = m.G1
	avJ = *(*int32)(unsafe.Add(a, uint32(avI)+uint32(_consts[15])))
	ih = Fn1206(m, avJ, oY, oY)
	a = m.M
	if ih == 0 {
		k = oY
		j = b
		l = 2
		n = 0
		o = oX
		goto b
	}
	yK = 0
	yL = m.G1
	avK = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[1])))
	avL = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[15])))
	avM = m.Env.PyDict_SetItem(m, avK, avL, ih)
	a = m.M
	if !(yK <= avM) {
		ba = yK
		bb = ih
		bc = 2
		goto m
	}
	yM = *(*int32)(unsafe.Add(a, uint32(ih)))
	if 1073741823 < yM {
		goto di
	}
	yN = yM + -1
	*(*int32)(unsafe.Add(a, uint32(ih))) = yN
	if yN != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, ih)
	a = m.M
di:
	oZ = 0
	avN = m.G1
	avO = *(*int32)(unsafe.Add(a, uint32(avN)+uint32(_consts[16])))
	ii = Fn1206(m, avO, oZ, oZ)
	a = m.M
	if ii == 0 {
		k = oZ
		j = b
		l = 3
		n = 0
		o = oX
		goto b
	}
	yO = 0
	yP = m.G1
	avP = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[1])))
	avQ = *(*int32)(unsafe.Add(a, uint32(yP)+uint32(_consts[16])))
	avR = m.Env.PyDict_SetItem(m, avP, avQ, ii)
	a = m.M
	if !(yO <= avR) {
		ba = yO
		bb = ii
		bc = 3
		goto m
	}
	yQ = *(*int32)(unsafe.Add(a, uint32(ii)))
	if 1073741823 < yQ {
		goto dj
	}
	yR = yQ + -1
	*(*int32)(unsafe.Add(a, uint32(ii))) = yR
	if yR != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, ii)
	a = m.M
dj:
	o0 = 0
	avS = m.G1
	avT = *(*int32)(unsafe.Add(a, uint32(avS)+uint32(_consts[17])))
	ij = Fn1206(m, avT, o0, o0)
	a = m.M
	if ij == 0 {
		k = o0
		j = b
		l = 4
		n = 0
		o = oX
		goto b
	}
	yS = 0
	yT = m.G1
	avU = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[1])))
	avV = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[17])))
	avW = m.Env.PyDict_SetItem(m, avU, avV, ij)
	a = m.M
	if !(yS <= avW) {
		ba = yS
		bb = ij
		bc = 4
		goto m
	}
	yU = *(*int32)(unsafe.Add(a, uint32(ij)))
	if 1073741823 < yU {
		goto dk
	}
	yV = yU + -1
	*(*int32)(unsafe.Add(a, uint32(ij))) = yV
	if yV != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, ij)
	a = m.M
dk:
	yW = m.G1
	avX = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = avX
	o1 = 1
	avY = *(*int32)(unsafe.Add(a, uint32(yW)+uint32(_consts[19])))
	ik = Fn1206(m, avY, b+64, o1)
	a = m.M
	if ik != 0 {
		goto pu
	}
	Y = 5
	Z = o1
h:
	atP = 0
	k = atP
	j = b
	l = Y
	n = atP
	o = Z
	goto b
pu:
	yX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = yX
	avZ = m.G1
	yY = *(*int32)(unsafe.Add(a, uint32(avZ)+uint32(_consts[18])))
	il = Fn1207(m, ik, yY)
	a = m.M
	if il != 0 {
		goto pv
	}
	atN = 0
	atO = yX
pw:
	xa = 0
	d = atN
	e = xa
	f = xa
	g = atO
	c = ik
	h = 5
	i = xa
	goto a
pv:
	yZ = 0
	av0 = m.G1
	av1 = *(*int32)(unsafe.Add(a, uint32(av0)+uint32(_consts[1])))
	av2 = m.Env.PyDict_SetItem(m, av1, yY, il)
	a = m.M
	if !(yZ <= av2) {
		atN = il
		atO = yZ
		goto pw
	}
	y0 = *(*int32)(unsafe.Add(a, uint32(il)))
	if 1073741823 < y0 {
		goto dl
	}
	y1 = y0 + -1
	*(*int32)(unsafe.Add(a, uint32(il))) = y1
	if y1 != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, il)
	a = m.M
dl:
	y2 = *(*int32)(unsafe.Add(a, uint32(ik)))
	if 1073741823 < y2 {
		goto dm
	}
	y3 = y2 + -1
	*(*int32)(unsafe.Add(a, uint32(ik))) = y3
	if y3 != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, ik)
	a = m.M
dm:
	o2 = m.G1
	av3 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av3
	av4 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av4
	av5 = *(*int32)(unsafe.Add(a, uint32(o2)+uint32(_consts[22])))
	im = Fn1206(m, av5, b+64, 2)
	a = m.M
	if im == 0 {
		Y = 6
		Z = o1
		goto h
	}
	y4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = y4
	y5 = m.G1
	av6 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av6
	av7 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av7
	y6 = y4
px:
	av8 = *(*int32)(unsafe.Add(a, uint32(b+64+y6<<2)))
	in = Fn1207(m, im, av8)
	a = m.M
	if in == 0 {
		goto dn
	}
	av9 = m.G1
	awa = *(*int32)(unsafe.Add(a, uint32(av9)+uint32(_consts[1])))
	awb = *(*int32)(unsafe.Add(a, uint32(b)+300))
	awc = *(*int32)(unsafe.Add(a, uint32(b+64+awb<<2)))
	awd = m.Env.PyDict_SetItem(m, awa, awc, in)
	a = m.M
	if awd < 0 {
		goto dn
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(in)))
	if 1073741823 < y7 {
		goto do
	}
	y8 = y7 + -1
	*(*int32)(unsafe.Add(a, uint32(in))) = y8
	if y8 != 0 {
		goto do
	}
	m.Env.X_Py_Dealloc(m, in)
	a = m.M
do:
	y9 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	za = 1
	zb = y9 + za
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = zb
	if y9 < za {
		y6 = zb
		goto px
	}
	zc = *(*int32)(unsafe.Add(a, uint32(im)))
	if 1073741823 < zc {
		goto dp
	}
	zd = zc + -1
	*(*int32)(unsafe.Add(a, uint32(im))) = zd
	if zd != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, im)
	a = m.M
dp:
	ze = m.G1
	awe = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = awe
	zf = 1
	awf = *(*int32)(unsafe.Add(a, uint32(ze)+uint32(_consts[24])))
	io = Fn1206(m, awf, b+64, zf)
	a = m.M
	if io != 0 {
		goto py
	}
	Y = 7
	Z = zf
	goto h
dq:
	w9 = 0
	d = atL
	e = w9
	f = w9
	g = atM
	c = io
	h = 7
	i = w9
	goto a
dr:
	w8 = 0
	d = atJ
	e = w8
	f = w8
	g = atK
	c = iq
	h = 8
	i = w8
	goto a
ds:
	w7 = 0
	d = atH
	e = w7
	f = w7
	g = atI
	c = is
	h = 9
	i = w7
	goto a
dt:
	w6 = 0
	d = atF
	e = w6
	f = w6
	g = atG
	c = iw
	h = 28
	i = w6
	goto a
du:
	w5 = 0
	d = atD
	e = w5
	f = w5
	g = atE
	c = iy
	h = 29
	i = w5
	goto a
dv:
	w4 = 0
	d = atB
	e = w4
	f = w4
	g = atC
	c = iA
	h = 31
	i = w4
	goto a
dw:
	w3 = 0
	d = atz
	e = w3
	f = w3
	g = atA
	c = iC
	h = 32
	i = w3
	goto a
i:
	aty = 0
	B = aC
	C = aD
	D = aty
	E = aE
	F = aF
	G = aty
	goto e
r:
	aC = 0
	aD = cj
	aE = ck
	aF = cl
	goto i
dx:
	w2 = 0
	d = atx
	e = w2
	f = w2
	g = 0
	c = iN
	h = 115
	i = w2
	goto a
w:
	atw = 0
	h6 = b
	h7 = atw
	h8 = atw
	h9 = du
	ia = dv
	ib = dw
	goto am
dy:
	d = att
	e = 0
	f = atu
	g = 0
	c = iX
	h = 119
	i = atv
	goto a
dz:
	att = atr
	atu = ats
	atv = 0
	goto dy
dA:
	atr = atq
	ats = iY
	goto dz
dB:
	d = atn
	e = 0
	f = ato
	g = 0
	c = i4
	h = 121
	i = atp
	goto a
dC:
	d = c8
	e = 0
	f = atm
	g = 0
	c = jb
	h = 130
	i = eD
	goto a
y:
	atl = 0
	B = atl
	C = ex
	D = atl
	E = ey
	F = ez
	G = eA
	goto e
q:
	ex = 0
	ey = bX
	ez = bY
	eA = bZ
	goto y
dD:
	k = atj
	j = b
	l = 136
	n = 0
	o = atk
	goto b
dE:
	cj = 0
	ck = ath
	cl = ati
	goto r
dF:
	w1 = 0
	B = w1
	C = w1
	D = w1
	E = eE
	F = pp
	G = c9
	goto e
dG:
	k = atf
	j = b
	l = 141
	n = 0
	o = atg
	goto b
an:
	ba = 0
	bb = op
	bc = oq
	goto m
dH:
	ate = 0
	d = as9
	e = ate
	f = ata
	g = atb
	c = atc
	h = atd
	i = ate
	goto a
aO:
	as9 = 0
	ata = dx
	atb = w0
	atc = gi
	atd = Dh
	goto dH
x:
	b0 = 0
	bh = b
	b1 = ds
	c5 = dt
	c6 = 1
	goto v
E:
	as8 = 0
	d = fY
	e = as8
	f = as8
	g = fZ
	c = f0
	h = f1
	i = f2
	goto a
t:
	fY = 0
	fZ = cJ
	f0 = cK
	f1 = cL
	f2 = cM
	goto E
V:
	as7 = 0
	d = b3
	e = as7
	f = as7
	g = mJ
	c = cN
	h = 158
	i = bk
	goto a
dI:
	wZ = 0
	B = wZ
	C = wZ
	D = wZ
	E = aw
	F = 175
	G = b4
	goto e
P:
	wY = 0
	B = wY
	C = wY
	D = jR
	E = jS
	F = jT
	G = wY
	goto e
aP:
	as6 = 0
	B = as6
	C = as6
	D = ag
	E = aw
	F = Ev
	G = dy
	goto e
aQ:
	u = aw
	v = ag
	w = wW
	x = wX
	y = 0
	goto d
dJ:
	as5 = 0
	B = as5
	C = as5
	D = ag
	E = aw
	F = EG
	G = eI
	goto e
aR:
	as4 = 0
	B = as4
	C = as4
	D = ag
	E = aw
	F = EQ
	G = dz
	goto e
dK:
	u = 0
	v = an
	w = L
	x = pN
	y = ax
	goto d
J:
	d = b5
	e = 0
	f = an
	g = h5
	c = L
	h = pN
	i = ax
	goto a
c:
	as3 = 0
	d = p
	e = as3
	f = q
	g = as3
	c = r
	h = s
	i = t
	goto a
dL:
	d = as1
	e = 0
	f = an
	g = as2
	c = L
	h = 210
	i = ax
	goto a
aS:
	as1 = dA
	as2 = wV
	goto dL
dM:
	u = 0
	v = an
	w = L
	x = 221
	y = ax
	goto d
dN:
	d = asZ
	e = 0
	f = an
	g = as0
	c = L
	h = 221
	i = ax
	goto a
dO:
	asZ = eL
	as0 = asY
	goto dN
p:
	du = bL
	dv = 228
	dw = 0
	goto w
u:
	T = b
	U = c2
	V = 0
	S = c3
	W = c4
	goto g
dP:
	asX = 0
	d = asX
	e = asX
	f = b6
	g = asW
	c = cm
	h = 250
	i = dc
	goto a
aT:
	d = wR
	e = 0
	f = wS
	g = wT
	c = dd
	h = 253
	i = wU
	goto a
dQ:
	wR = asT
	wS = asU
	wT = asV
	wU = bD
	goto aT
dR:
	asT = 0
	asU = de
	asV = asS
	goto dQ
ao:
	d = ok
	e = 0
	f = ol
	g = om
	c = on
	h = 256
	i = oo
	goto a
aU:
	asR = 0
	d = asR
	e = asR
	f = wM
	g = wN
	c = wO
	h = wP
	i = wQ
	goto a
dS:
	asQ = 0
	d = asQ
	e = asQ
	f = b9
	g = asP
	c = cn
	h = 262
	i = df
	goto a
dT:
	u = K
	v = 0
	w = al
	x = gy
	y = ap
	goto d
F:
	d = K
	e = 0
	f = bO
	g = fX
	c = al
	h = gy
	i = ap
	goto a
dU:
	d = K
	e = 0
	f = asN
	g = asO
	c = al
	h = 278
	i = ap
	goto a
aV:
	asN = dC
	asO = wL
	goto dU
dV:
	u = K
	v = 0
	w = al
	x = 298
	y = ap
	goto d
dW:
	d = K
	e = 0
	f = asL
	g = asM
	c = al
	h = 298
	i = ap
	goto a
dX:
	asL = eN
	asM = asK
	goto dW
ap:
	oj = 0
	d = oj
	e = oj
	f = oj
	g = oi
	c = aV
	h = 306
	i = oj
	goto a
aq:
	wK = 0
	p = wK
	q = wK
	r = aV
	s = 306
	t = wK
	goto c
z:
	asJ = 0
	p = asJ
	q = asJ
	r = aV
	s = 306
	t = bm
	goto c
dY:
	p = asI
	q = 0
	r = cp
	s = 330
	t = co
	goto c
dZ:
	asI = 0
	goto dY
d0:
	asH = 0
	p = asF
	q = asH
	r = asG
	s = 333
	t = asH
	goto c
d1:
	asF = 0
	asG = asE
	goto d0
aW:
	p = cq
	q = 0
	r = dD
	s = 333
	t = cP
	goto c
W:
	asD = 0
	p = asD
	q = asD
	r = mG
	s = mH
	t = mI
	goto c
K:
	p = h1
	q = 0
	r = h2
	s = h3
	t = h4
	goto c
d2:
	p = asC
	q = 0
	r = cr
	s = 339
	t = dg
	goto c
d3:
	p = asB
	q = 0
	r = ct
	s = 342
	t = cs
	goto c
d4:
	asB = 0
	goto d3
d5:
	asA = 0
	p = asy
	q = asA
	r = asz
	s = 345
	t = asA
	goto c
d6:
	asy = 0
	asz = asx
	goto d5
aX:
	p = cu
	q = 0
	r = dE
	s = 345
	t = cR
	goto c
aY:
	bd = oh
	be = 0
	bf = oh
	bg = wJ
	goto n
ar:
	asw = 0
	u = asw
	v = asw
	w = oe
	x = of
	y = og
	goto d
as:
	p = dh
	q = 0
	r = au
	s = jn
	t = am
	goto c
aZ:
	p = wI
	q = 0
	r = au
	s = 360
	t = am
	goto c
a0:
	wI = dF
	goto aZ
d7:
	p = asv
	q = 0
	r = au
	s = 364
	t = am
	goto c
d8:
	asv = eQ
	goto d7
L:
	T = b
	U = 373
	V = 0
	S = bE
	W = h0
	goto g
G:
	asu = 0
	p = asu
	q = asu
	r = bF
	s = 373
	t = bE
	goto c
d9:
	wH = 0
	B = wH
	C = wH
	D = wH
	E = Q
	F = 405
	G = cd
	goto e
X:
	p = Q
	q = 0
	r = z
	s = nn
	t = cS
	goto c
a1:
	p = Q
	q = 0
	r = z
	s = 415
	t = dG
	goto c
ea:
	p = Q
	q = 0
	r = z
	s = 424
	t = eU
	goto c
a2:
	p = Q
	q = 0
	r = z
	s = 433
	t = dH
	goto c
at:
	ast = 0
	p = Q
	q = ast
	r = z
	s = 444
	t = ast
	goto c
l:
	ass = 0
	aC = ass
	aD = ass
	aE = aY
	aF = 449
	goto i
eb:
	asr = 0
	p = asp
	q = asr
	r = asq
	s = 478
	t = asr
	goto c
ec:
	asp = 0
	asq = aso
	goto eb
a3:
	p = cv
	q = 0
	r = dJ
	s = 478
	t = cT
	goto c
ed:
	asn = 0
	u = asn
	v = asn
	w = ask
	x = asl
	y = asm
	goto d
Y:
	p = cU
	q = 0
	r = aq
	s = jp
	t = ai
	goto c
ee:
	p = asj
	q = 0
	r = aq
	s = 495
	t = ai
	goto c
ef:
	asj = eX
	goto ee
eg:
	p = asi
	q = 0
	r = aq
	s = 499
	t = ai
	goto c
a4:
	asi = dK
	goto eg
eh:
	p = ash
	q = 0
	r = aq
	s = 503
	t = ai
	goto c
a5:
	ash = dL
	goto eh
a6:
	T = b
	U = 520
	V = 0
	S = cV
	W = wG
	goto g
Z:
	asg = 0
	p = asg
	q = asg
	r = cw
	s = 520
	t = cV
	goto c
ei:
	p = asf
	q = 0
	r = aI
	s = 528
	t = ay
	goto c
M:
	asf = P
	goto ei
a7:
	p = P
	q = 0
	r = aI
	s = 537
	t = ay
	goto c
au:
	p = P
	q = 0
	r = aI
	s = 541
	t = ay
	goto c
aa:
	p = P
	q = 0
	r = aI
	s = 545
	t = ay
	goto c
ej:
	p = P
	q = 0
	r = aI
	s = 528
	t = ay
	goto c
j:
	ase = 0
	k = ase
	j = b
	l = aP
	n = ase
	o = aQ
	goto b
a8:
	T = b
	U = 562
	V = 0
	S = cW
	W = wF
	goto g
ab:
	asd = 0
	p = asd
	q = asd
	r = cx
	s = 562
	t = cW
	goto c
N:
	asc = 0
	aC = asc
	aD = asc
	aE = cy
	aF = 575
	goto i
ek:
	p = bG
	q = 0
	r = aj
	s = kM
	t = ae
	goto c
Q:
	p = cz
	q = 0
	r = aj
	s = kM
	t = ae
	goto c
o:
	asb = 0
	d = bv
	e = asb
	f = asb
	g = bw
	c = bx
	h = by
	i = bz
	goto a
a9:
	bv = 0
	bw = wB
	bx = wC
	by = wD
	bz = wE
	goto o
el:
	p = asa
	q = 0
	r = aj
	s = 588
	t = ae
	goto c
em:
	asa = e4
	goto el
en:
	p = ar9
	q = 0
	r = aj
	s = 594
	t = ae
	goto c
ba:
	ar9 = dO
	goto en
eo:
	p = ar8
	q = 0
	r = aj
	s = 598
	t = ae
	goto c
bb:
	ar8 = dP
	goto eo
ep:
	p = ar7
	q = 0
	r = aj
	s = 614
	t = ae
	goto c
bc:
	ar7 = dQ
	goto ep
eq:
	ar6 = 0
	p = ar6
	q = ar6
	r = ar3
	s = ar4
	t = ar5
	goto c
av:
	T = b
	U = 631
	V = 0
	S = cA
	W = od
	goto g
R:
	ar2 = 0
	p = ar2
	q = ar2
	r = ce
	s = 631
	t = cA
	goto c
er:
	ar1 = 0
	p = ar1
	q = ar1
	r = av
	s = nA
	t = fa
	goto c
bd:
	oe = av
	of = wA
	og = 0
	goto ar
be:
	ar0 = 0
	p = ar0
	q = ar0
	r = av
	s = nB
	t = dR
	goto c
es:
	bv = ar
	bw = H
	bx = ao
	by = ju
	bz = 0
	goto o
H:
	arZ = 0
	d = ar
	e = arZ
	f = arZ
	g = H
	c = ao
	h = ju
	i = bS
	goto a
bf:
	d = ar
	e = 0
	f = wy
	g = H
	c = ao
	h = 684
	i = wz
	goto a
bg:
	wy = 0
	wz = dS
	goto bf
et:
	d = ar
	e = 0
	f = arX
	g = H
	c = ao
	h = 695
	i = arY
	goto a
eu:
	d = ar
	e = 0
	f = arV
	g = H
	c = ao
	h = 695
	i = arW
	goto a
ev:
	arV = 0
	arW = fc
	goto eu
ew:
	d = ar
	e = 0
	f = arT
	g = H
	c = ao
	h = 702
	i = arU
	goto a
ex:
	d = ar
	e = 0
	f = arR
	g = H
	c = ao
	h = 702
	i = arS
	goto a
bh:
	arR = 0
	arS = dT
	goto ex
A:
	wx = 0
	p = wx
	q = wx
	r = bp
	s = 743
	t = wx
	goto c
ey:
	arQ = 0
	xb = arQ
	xc = arQ
	xd = arM
	xe = arN
	xf = arO
	xg = arP
	goto ps
pz:
	Qe = m.G1
	aP6 = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[25])))
	aP7 = *(*int32)(unsafe.Add(a, uint32(Qe)+uint32(_consts[26])))
	aP8 = m.Env.PyDict_SetItem(m, cS, aP6, aP7)
	a = m.M
	if aP8 < 0 {
		goto X
	}
	Qf = m.G1
	aP9 = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[27])))
	aQa = *(*int32)(unsafe.Add(a, uint32(Qf)+uint32(_consts[26])))
	aQb = m.Env.PyDict_SetItem(m, cS, aP9, aQa)
	a = m.M
	if aQb < 0 {
		goto X
	}
	Qg = m.G1
	aQc = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[28])))
	aQd = *(*int32)(unsafe.Add(a, uint32(Qg)+uint32(_consts[26])))
	aQe = m.Env.PyDict_SetItem(m, cS, aQc, aQd)
	a = m.M
	if aQe < 0 {
		goto X
	}
	Qh = m.G1
	aQf = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[29])))
	aQg = *(*int32)(unsafe.Add(a, uint32(Qh)+uint32(_consts[30])))
	aQh = m.Env.PyDict_SetItem(m, cS, aQf, aQg)
	a = m.M
	if aQh < 0 {
		goto X
	}
	aQi = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aQj = m.G11
	aQk = m.G1
	Qi = *(*int32)(unsafe.Add(a, uint32(aQk)+uint32(_consts[31])))
	if aQi != aQj {
		goto pA
	}
	aQl = m.Env.PyDict_SetItem(m, z, Qi, cS)
	a = m.M
	Qj = aQl
pB:
	if Qj < 0 {
		goto X
	}
	Qk = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < Qk {
		goto ez
	}
	Ql = Qk + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = Ql
	if Ql != 0 {
		goto ez
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
ez:
	aQn = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aQo = m.G11
	aQp = m.G1
	Qm = *(*int32)(unsafe.Add(a, uint32(aQp)+uint32(_consts[32])))
	if aQn != aQo {
		goto pC
	}
	aQq = m.G10
	aQr = m.Env.PyDict_SetItem(m, z, Qm, aQq)
	a = m.M
	Qn = aQr
pD:
	Qo = 0
	if Qo <= Qn {
		goto pE
	}
	bd = Q
	be = Qo
	bf = z
	bg = 406
	goto n
eA:
	bd = Qb
	be = 0
	bf = Qc
	bg = Qd
	goto n
eB:
	BZ = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < BZ {
		goto eC
	}
	B0 = BZ + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = B0
	if B0 != 0 {
		goto eC
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
eC:
	if BY == 0 {
		goto eD
	}
	B1 = m.G1
	az1 = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az1
	az2 = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[34])))
	gd = Fn1206(m, az2, b+64, 1)
	a = m.M
	if gd != 0 {
		goto pF
	}
	or = o8
	os = 124
	goto aM
eE:
	ba = iH
	bb = iG
	bc = 34
	goto m
eF:
	ba = iF
	bb = iE
	bc = 33
	goto m
eG:
	ba = iv
	bb = iu
	bc = 10
	goto m
dn:
	ba = in
	bb = im
	bc = 6
	goto m
py:
	zg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = zg
	awg = m.G1
	zh = *(*int32)(unsafe.Add(a, uint32(awg)+uint32(_consts[23])))
	ip = Fn1207(m, io, zh)
	a = m.M
	if ip == 0 {
		atL = 0
		atM = zg
		goto dq
	}
	zi = 0
	awh = m.G1
	awi = *(*int32)(unsafe.Add(a, uint32(awh)+uint32(_consts[1])))
	awj = m.Env.PyDict_SetItem(m, awi, zh, ip)
	a = m.M
	if !(zi <= awj) {
		atL = ip
		atM = zi
		goto dq
	}
	zj = *(*int32)(unsafe.Add(a, uint32(ip)))
	if 1073741823 < zj {
		goto eH
	}
	zk = zj + -1
	*(*int32)(unsafe.Add(a, uint32(ip))) = zk
	if zk != 0 {
		goto eH
	}
	m.Env.X_Py_Dealloc(m, ip)
	a = m.M
eH:
	zl = *(*int32)(unsafe.Add(a, uint32(io)))
	if 1073741823 < zl {
		goto eI
	}
	zm = zl + -1
	*(*int32)(unsafe.Add(a, uint32(io))) = zm
	if zm != 0 {
		goto eI
	}
	m.Env.X_Py_Dealloc(m, io)
	a = m.M
eI:
	zn = m.G1
	awk = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = awk
	zo = 1
	awl = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[36])))
	iq = Fn1206(m, awl, b+64, zo)
	a = m.M
	if iq == 0 {
		Y = 8
		Z = zo
		goto h
	}
	zp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = zp
	awm = m.G1
	zq = *(*int32)(unsafe.Add(a, uint32(awm)+uint32(_consts[35])))
	ir = Fn1207(m, iq, zq)
	a = m.M
	if ir == 0 {
		atJ = 0
		atK = zp
		goto dr
	}
	zr = 0
	awn = m.G1
	awo = *(*int32)(unsafe.Add(a, uint32(awn)+uint32(_consts[1])))
	awp = m.Env.PyDict_SetItem(m, awo, zq, ir)
	a = m.M
	if !(zr <= awp) {
		atJ = ir
		atK = zr
		goto dr
	}
	zs = *(*int32)(unsafe.Add(a, uint32(ir)))
	if 1073741823 < zs {
		goto eJ
	}
	zt = zs + -1
	*(*int32)(unsafe.Add(a, uint32(ir))) = zt
	if zt != 0 {
		goto eJ
	}
	m.Env.X_Py_Dealloc(m, ir)
	a = m.M
eJ:
	zu = *(*int32)(unsafe.Add(a, uint32(iq)))
	if 1073741823 < zu {
		goto eK
	}
	zv = zu + -1
	*(*int32)(unsafe.Add(a, uint32(iq))) = zv
	if zv != 0 {
		goto eK
	}
	m.Env.X_Py_Dealloc(m, iq)
	a = m.M
eK:
	zw = m.G1
	awq = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = awq
	o3 = 1
	awr = *(*int32)(unsafe.Add(a, uint32(zw)+uint32(_consts[38])))
	is = Fn1206(m, awr, b+64, o3)
	a = m.M
	if is == 0 {
		Y = 9
		Z = o3
		goto h
	}
	zx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = zx
	aws = m.G1
	zy = *(*int32)(unsafe.Add(a, uint32(aws)+uint32(_consts[37])))
	it = Fn1207(m, is, zy)
	a = m.M
	if it == 0 {
		atH = 0
		atI = zx
		goto ds
	}
	zz = 0
	awt = m.G1
	awu = *(*int32)(unsafe.Add(a, uint32(awt)+uint32(_consts[1])))
	awv = m.Env.PyDict_SetItem(m, awu, zy, it)
	a = m.M
	if !(zz <= awv) {
		atH = it
		atI = zz
		goto ds
	}
	zA = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < zA {
		goto eL
	}
	zB = zA + -1
	*(*int32)(unsafe.Add(a, uint32(it))) = zB
	if zB != 0 {
		goto eL
	}
	m.Env.X_Py_Dealloc(m, it)
	a = m.M
eL:
	zC = *(*int32)(unsafe.Add(a, uint32(is)))
	if 1073741823 < zC {
		goto eM
	}
	zD = zC + -1
	*(*int32)(unsafe.Add(a, uint32(is))) = zD
	if zD != 0 {
		goto eM
	}
	m.Env.X_Py_Dealloc(m, is)
	a = m.M
eM:
	bi = m.G1
	aww = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aww
	awx = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = awx
	awy = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = awy
	awz = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = awz
	awA = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = awA
	awB = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = awB
	awC = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = awC
	awD = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = awD
	awE = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = awE
	awF = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = awF
	awG = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = awG
	bqU = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bqU
	awH = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = awH
	awI = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = awI
	awJ = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = awJ
	awK = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[54])))
	iu = Fn1206(m, awK, b+64, 16)
	a = m.M
	if iu == 0 {
		Y = 10
		Z = o3
		goto h
	}
	bA = m.G1
	awL = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = awL
	awM = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = awM
	awN = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = awN
	awO = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = awO
	awP = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = awP
	awQ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = awQ
	awR = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = awR
	awS = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = awS
	awT = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = awT
	zE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = zE
	awU = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = awU
	awV = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = awV
	bqV = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = bqV
	awW = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = awW
	awX = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = awX
	awY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = awY
	zF = zE
pG:
	awZ = *(*int32)(unsafe.Add(a, uint32(b+64+zF<<2)))
	iv = Fn1207(m, iu, awZ)
	a = m.M
	if iv == 0 {
		goto eG
	}
	aw0 = m.G1
	aw1 = *(*int32)(unsafe.Add(a, uint32(aw0)+uint32(_consts[1])))
	aw2 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	aw3 = *(*int32)(unsafe.Add(a, uint32(b+64+aw2<<2)))
	aw4 = m.Env.PyDict_SetItem(m, aw1, aw3, iv)
	a = m.M
	if aw4 < 0 {
		goto eG
	}
	zG = *(*int32)(unsafe.Add(a, uint32(iv)))
	if 1073741823 < zG {
		goto eN
	}
	zH = zG + -1
	*(*int32)(unsafe.Add(a, uint32(iv))) = zH
	if zH != 0 {
		goto eN
	}
	m.Env.X_Py_Dealloc(m, iv)
	a = m.M
eN:
	zI = *(*int32)(unsafe.Add(a, uint32(b)+300))
	zJ = zI + 1
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = zJ
	if zI < 15 {
		zF = zJ
		goto pG
	}
	zK = *(*int32)(unsafe.Add(a, uint32(iu)))
	if 1073741823 < zK {
		goto eO
	}
	zL = zK + -1
	*(*int32)(unsafe.Add(a, uint32(iu))) = zL
	if zL != 0 {
		goto eO
	}
	m.Env.X_Py_Dealloc(m, iu)
	a = m.M
eO:
	zM = m.G1
	aw5 = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw5
	zN = 1
	aw6 = *(*int32)(unsafe.Add(a, uint32(zM)+uint32(_consts[56])))
	iw = Fn1206(m, aw6, b+64, zN)
	a = m.M
	if iw == 0 {
		Y = 28
		Z = zN
		goto h
	}
	zO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = zO
	aw7 = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(aw7)+uint32(_consts[55])))
	ix = Fn1207(m, iw, zP)
	a = m.M
	if ix == 0 {
		atF = 0
		atG = zO
		goto dt
	}
	zQ = 0
	aw8 = m.G1
	aw9 = *(*int32)(unsafe.Add(a, uint32(aw8)+uint32(_consts[1])))
	axa = m.Env.PyDict_SetItem(m, aw9, zP, ix)
	a = m.M
	if !(zQ <= axa) {
		atF = ix
		atG = zQ
		goto dt
	}
	zR = *(*int32)(unsafe.Add(a, uint32(ix)))
	if 1073741823 < zR {
		goto eP
	}
	zS = zR + -1
	*(*int32)(unsafe.Add(a, uint32(ix))) = zS
	if zS != 0 {
		goto eP
	}
	m.Env.X_Py_Dealloc(m, ix)
	a = m.M
eP:
	zT = *(*int32)(unsafe.Add(a, uint32(iw)))
	if 1073741823 < zT {
		goto eQ
	}
	zU = zT + -1
	*(*int32)(unsafe.Add(a, uint32(iw))) = zU
	if zU != 0 {
		goto eQ
	}
	m.Env.X_Py_Dealloc(m, iw)
	a = m.M
eQ:
	zV = m.G1
	axb = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = axb
	zW = 1
	axc = *(*int32)(unsafe.Add(a, uint32(zV)+uint32(_consts[58])))
	iy = Fn1206(m, axc, b+64, zW)
	a = m.M
	if iy == 0 {
		Y = 29
		Z = zW
		goto h
	}
	zX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = zX
	axd = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(axd)+uint32(_consts[57])))
	iz = Fn1207(m, iy, zY)
	a = m.M
	if iz == 0 {
		atD = 0
		atE = zX
		goto du
	}
	zZ = 0
	axe = m.G1
	axf = *(*int32)(unsafe.Add(a, uint32(axe)+uint32(_consts[1])))
	axg = m.Env.PyDict_SetItem(m, axf, zY, iz)
	a = m.M
	if !(zZ <= axg) {
		atD = iz
		atE = zZ
		goto du
	}
	z0 = *(*int32)(unsafe.Add(a, uint32(iz)))
	if 1073741823 < z0 {
		goto eR
	}
	z1 = z0 + -1
	*(*int32)(unsafe.Add(a, uint32(iz))) = z1
	if z1 != 0 {
		goto eR
	}
	m.Env.X_Py_Dealloc(m, iz)
	a = m.M
eR:
	z2 = *(*int32)(unsafe.Add(a, uint32(iy)))
	if 1073741823 < z2 {
		goto eS
	}
	z3 = z2 + -1
	*(*int32)(unsafe.Add(a, uint32(iy))) = z3
	if z3 != 0 {
		goto eS
	}
	m.Env.X_Py_Dealloc(m, iy)
	a = m.M
eS:
	z4 = m.G1
	axh = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = axh
	z5 = 1
	axi = *(*int32)(unsafe.Add(a, uint32(z4)+uint32(_consts[60])))
	iA = Fn1206(m, axi, b+64, z5)
	a = m.M
	if iA == 0 {
		Y = 31
		Z = z5
		goto h
	}
	z6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = z6
	axj = m.G1
	z7 = *(*int32)(unsafe.Add(a, uint32(axj)+uint32(_consts[59])))
	iB = Fn1207(m, iA, z7)
	a = m.M
	if iB == 0 {
		atB = 0
		atC = z6
		goto dv
	}
	z8 = 0
	axk = m.G1
	axl = *(*int32)(unsafe.Add(a, uint32(axk)+uint32(_consts[1])))
	axm = m.Env.PyDict_SetItem(m, axl, z7, iB)
	a = m.M
	if !(z8 <= axm) {
		atB = iB
		atC = z8
		goto dv
	}
	z9 = *(*int32)(unsafe.Add(a, uint32(iB)))
	if 1073741823 < z9 {
		goto eT
	}
	Aa = z9 + -1
	*(*int32)(unsafe.Add(a, uint32(iB))) = Aa
	if Aa != 0 {
		goto eT
	}
	m.Env.X_Py_Dealloc(m, iB)
	a = m.M
eT:
	Ab = *(*int32)(unsafe.Add(a, uint32(iA)))
	if 1073741823 < Ab {
		goto eU
	}
	Ac = Ab + -1
	*(*int32)(unsafe.Add(a, uint32(iA))) = Ac
	if Ac != 0 {
		goto eU
	}
	m.Env.X_Py_Dealloc(m, iA)
	a = m.M
eU:
	Ad = m.G1
	axn = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = axn
	o4 = 1
	axo = *(*int32)(unsafe.Add(a, uint32(Ad)+uint32(_consts[62])))
	iC = Fn1206(m, axo, b+64, o4)
	a = m.M
	if iC == 0 {
		Y = 32
		Z = o4
		goto h
	}
	Ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = Ae
	axp = m.G1
	Af = *(*int32)(unsafe.Add(a, uint32(axp)+uint32(_consts[61])))
	iD = Fn1207(m, iC, Af)
	a = m.M
	if iD == 0 {
		atz = 0
		atA = Ae
		goto dw
	}
	Ag = 0
	axq = m.G1
	axr = *(*int32)(unsafe.Add(a, uint32(axq)+uint32(_consts[1])))
	axs = m.Env.PyDict_SetItem(m, axr, Af, iD)
	a = m.M
	if !(Ag <= axs) {
		atz = iD
		atA = Ag
		goto dw
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(iD)))
	if 1073741823 < Ah {
		goto eV
	}
	Ai = Ah + -1
	*(*int32)(unsafe.Add(a, uint32(iD))) = Ai
	if Ai != 0 {
		goto eV
	}
	m.Env.X_Py_Dealloc(m, iD)
	a = m.M
eV:
	Aj = *(*int32)(unsafe.Add(a, uint32(iC)))
	if 1073741823 < Aj {
		goto eW
	}
	Ak = Aj + -1
	*(*int32)(unsafe.Add(a, uint32(iC))) = Ak
	if Ak != 0 {
		goto eW
	}
	m.Env.X_Py_Dealloc(m, iC)
	a = m.M
eW:
	o5 = m.G1
	axt = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = axt
	axu = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = axu
	axv = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[65])))
	iE = Fn1206(m, axv, b+64, 2)
	a = m.M
	if iE == 0 {
		Y = 33
		Z = o4
		goto h
	}
	Al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = Al
	Am = m.G1
	axw = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = axw
	axx = *(*int32)(unsafe.Add(a, uint32(Am)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = axx
	An = Al
pH:
	axy = *(*int32)(unsafe.Add(a, uint32(b+64+An<<2)))
	iF = Fn1207(m, iE, axy)
	a = m.M
	if iF == 0 {
		goto eF
	}
	axz = m.G1
	axA = *(*int32)(unsafe.Add(a, uint32(axz)+uint32(_consts[1])))
	axB = *(*int32)(unsafe.Add(a, uint32(b)+300))
	axC = *(*int32)(unsafe.Add(a, uint32(b+64+axB<<2)))
	axD = m.Env.PyDict_SetItem(m, axA, axC, iF)
	a = m.M
	if axD < 0 {
		goto eF
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(iF)))
	if 1073741823 < Ao {
		goto eX
	}
	Ap = Ao + -1
	*(*int32)(unsafe.Add(a, uint32(iF))) = Ap
	if Ap != 0 {
		goto eX
	}
	m.Env.X_Py_Dealloc(m, iF)
	a = m.M
eX:
	Aq = *(*int32)(unsafe.Add(a, uint32(b)+300))
	Ar = 1
	As = Aq + Ar
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = As
	if Aq < Ar {
		An = As
		goto pH
	}
	At = *(*int32)(unsafe.Add(a, uint32(iE)))
	if 1073741823 < At {
		goto eY
	}
	Au = At + -1
	*(*int32)(unsafe.Add(a, uint32(iE))) = Au
	if Au != 0 {
		goto eY
	}
	m.Env.X_Py_Dealloc(m, iE)
	a = m.M
eY:
	bj = m.G1
	axE = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = axE
	bqW = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bqW
	bqX = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bqX
	axF = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = axF
	bqY = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bqY
	axG = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = axG
	axH = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = axH
	axI = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = axI
	axJ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = axJ
	axK = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = axK
	bqZ = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bqZ
	axL = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = axL
	axM = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = axM
	bq0 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bq0
	bq1 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bq1
	axN = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[81])))
	iG = Fn1206(m, axN, b+64, 21)
	a = m.M
	if iG == 0 {
		Y = 34
		Z = 1
		goto h
	}
	bB = m.G1
	axO = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = axO
	bq2 = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = bq2
	bq3 = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = bq3
	axP = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = axP
	bq4 = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq4
	axQ = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = axQ
	axR = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = axR
	axS = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = axS
	axT = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = axT
	Av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = Av
	axU = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = axU
	bq5 = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = bq5
	axV = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = axV
	axW = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = axW
	bq6 = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = bq6
	bq7 = *(*int64)(unsafe.Add(a, uint32(bB)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = bq7
	Aw = Av
pI:
	axX = *(*int32)(unsafe.Add(a, uint32(b+64+Aw<<2)))
	iH = Fn1207(m, iG, axX)
	a = m.M
	if iH == 0 {
		goto eE
	}
	axY = m.G1
	axZ = *(*int32)(unsafe.Add(a, uint32(axY)+uint32(_consts[1])))
	ax0 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	ax1 = *(*int32)(unsafe.Add(a, uint32(b+64+ax0<<2)))
	ax2 = m.Env.PyDict_SetItem(m, axZ, ax1, iH)
	a = m.M
	if ax2 < 0 {
		goto eE
	}
	Ax = *(*int32)(unsafe.Add(a, uint32(iH)))
	if 1073741823 < Ax {
		goto eZ
	}
	Ay = Ax + -1
	*(*int32)(unsafe.Add(a, uint32(iH))) = Ay
	if Ay != 0 {
		goto eZ
	}
	m.Env.X_Py_Dealloc(m, iH)
	a = m.M
eZ:
	Az = *(*int32)(unsafe.Add(a, uint32(b)+300))
	AA = Az + 1
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = AA
	if Az < 20 {
		Aw = AA
		goto pI
	}
	AB = *(*int32)(unsafe.Add(a, uint32(iG)))
	if 1073741823 < AB {
		goto e0
	}
	AC = AB + -1
	*(*int32)(unsafe.Add(a, uint32(iG))) = AC
	if AC != 0 {
		goto e0
	}
	m.Env.X_Py_Dealloc(m, iG)
	a = m.M
e0:
	J = m.G1
	ax3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax3
	ax4 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax4
	ax5 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax5
	ax6 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax6
	ax7 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax7
	ax8 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax8
	ax9 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax9
	aya = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aya
	ayb = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ayb
	ayc = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ayc
	ayd = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ayd
	aye = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aye
	ayf = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ayf
	ayg = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ayg
	ayh = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ayh
	ayi = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ayi
	ayj = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ayj
	ayk = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ayk
	ayl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ayl
	aym = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aym
	ayn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ayn
	ayo = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ayo
	ayp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ayp
	ayq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ayq
	ayr = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ayr
	ays = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ays
	ayt = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ayt
	ayu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ayu
	ayv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ayv
	ayw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ayw
	ayx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ayx
	ayy = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ayy
	ayz = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ayz
	ayA = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ayA
	ayB = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ayB
	ayC = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ayC
	ayD = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ayD
	ayE = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ayE
	ayF = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ayF
	ayG = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = ayG
	ayH = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ayH
	ayI = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = ayI
	ayJ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = ayJ
	ayK = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = ayK
	ayL = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = ayL
	ayM = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = ayM
	ayN = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ayN
	ayO = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = ayO
	ayP = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = ayP
	ayQ = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = ayQ
	ayR = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = ayR
	ayS = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = ayS
	aR = 1
	iI = Fn1208(m, b+64, 52)
	a = m.M
	if iI == 0 {
		Y = 58
		Z = aR
		goto h
	}
	AD = 0
	AE = m.G1
	ayT = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[1])))
	ayU = *(*int32)(unsafe.Add(a, uint32(AE)+uint32(_consts[134])))
	ayV = m.Env.PyDict_SetItem(m, ayT, ayU, iI)
	a = m.M
	if !(AD <= ayV) {
		ba = AD
		bb = iI
		bc = 58
		goto m
	}
	AF = *(*int32)(unsafe.Add(a, uint32(iI)))
	if 1073741823 < AF {
		goto e1
	}
	AG = AF + -1
	*(*int32)(unsafe.Add(a, uint32(iI))) = AG
	if AG != 0 {
		goto e1
	}
	m.Env.X_Py_Dealloc(m, iI)
	a = m.M
e1:
	ayW = m.G1
	ayX = *(*int32)(unsafe.Add(a, uint32(ayW)+uint32(_consts[46])))
	iJ = Fn1209(m, ayX)
	a = m.M
	if iJ == 0 {
		Y = 113
		Z = aR
		goto h
	}
	ayY = m.G27
	iK = Fn1210(m, iJ, ayY)
	a = m.M
	if iK == 0 {
		ba = 0
		bb = iJ
		bc = 113
		goto m
	}
	AH = *(*int32)(unsafe.Add(a, uint32(iJ)))
	if 1073741823 < AH {
		goto e2
	}
	AI = AH + -1
	*(*int32)(unsafe.Add(a, uint32(iJ))) = AI
	if AI != 0 {
		goto e2
	}
	m.Env.X_Py_Dealloc(m, iJ)
	a = m.M
e2:
	AJ = 0
	AK = m.G1
	ayZ = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[1])))
	ay0 = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[82])))
	ay1 = m.Env.PyDict_SetItem(m, ayZ, ay0, iK)
	a = m.M
	if !(AJ <= ay1) {
		cj = AJ
		ck = iK
		cl = 113
		goto r
	}
	AL = *(*int32)(unsafe.Add(a, uint32(iK)))
	if 1073741823 < AL {
		goto e3
	}
	AM = AL + -1
	*(*int32)(unsafe.Add(a, uint32(iK))) = AM
	if AM != 0 {
		goto e3
	}
	m.Env.X_Py_Dealloc(m, iK)
	a = m.M
e3:
	ay2 = m.G1
	ay3 = *(*int32)(unsafe.Add(a, uint32(ay2)+uint32(_consts[46])))
	iL = Fn1209(m, ay3)
	a = m.M
	if iL == 0 {
		Y = 114
		Z = aR
		goto h
	}
	ay4 = m.G35
	iM = Fn1210(m, iL, ay4)
	a = m.M
	if iM == 0 {
		cj = 0
		ck = iL
		cl = 114
		goto r
	}
	AN = *(*int32)(unsafe.Add(a, uint32(iL)))
	if 1073741823 < AN {
		goto e4
	}
	AO = AN + -1
	*(*int32)(unsafe.Add(a, uint32(iL))) = AO
	if AO != 0 {
		goto e4
	}
	m.Env.X_Py_Dealloc(m, iL)
	a = m.M
e4:
	AP = 0
	AQ = m.G1
	ay5 = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[1])))
	ay6 = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[83])))
	ay7 = m.Env.PyDict_SetItem(m, ay5, ay6, iM)
	a = m.M
	if !(AP <= ay7) {
		ba = AP
		bb = iM
		bc = 114
		goto m
	}
	AR = *(*int32)(unsafe.Add(a, uint32(iM)))
	if 1073741823 < AR {
		goto e5
	}
	AS = AR + -1
	*(*int32)(unsafe.Add(a, uint32(iM))) = AS
	if AS != 0 {
		goto e5
	}
	m.Env.X_Py_Dealloc(m, iM)
	a = m.M
e5:
	ay8 = m.G1
	ay9 = *(*int32)(unsafe.Add(a, uint32(ay8)+uint32(_consts[51])))
	iN = Fn1209(m, ay9)
	a = m.M
	if iN == 0 {
		Y = 115
		Z = aR
		goto h
	}
	aza = m.G1
	bq8 = *(*int64)(unsafe.Add(a, uint32(aza)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq8
	iO = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if iO == 0 {
		atx = 0
		goto dx
	}
	iP = Fn1210(m, iN, iO)
	a = m.M
	if iP == 0 {
		atx = iO
		goto dx
	}
	AT = *(*int32)(unsafe.Add(a, uint32(iN)))
	if 1073741823 < AT {
		goto e6
	}
	AU = AT + -1
	*(*int32)(unsafe.Add(a, uint32(iN))) = AU
	if AU != 0 {
		goto e6
	}
	m.Env.X_Py_Dealloc(m, iN)
	a = m.M
e6:
	AV = *(*int32)(unsafe.Add(a, uint32(iO)))
	if 1073741823 < AV {
		goto e7
	}
	AW = AV + -1
	*(*int32)(unsafe.Add(a, uint32(iO))) = AW
	if AW != 0 {
		goto e7
	}
	m.Env.X_Py_Dealloc(m, iO)
	a = m.M
e7:
	AX = 0
	AY = m.G1
	azb = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[1])))
	azc = *(*int32)(unsafe.Add(a, uint32(AY)+uint32(_consts[84])))
	azd = m.Env.PyDict_SetItem(m, azb, azc, iP)
	a = m.M
	if !(AX <= azd) {
		du = iP
		dv = 115
		dw = AX
		goto w
	}
	AZ = *(*int32)(unsafe.Add(a, uint32(iP)))
	if 1073741823 < AZ {
		goto e8
	}
	A0 = AZ + -1
	*(*int32)(unsafe.Add(a, uint32(iP))) = A0
	if A0 != 0 {
		goto e8
	}
	m.Env.X_Py_Dealloc(m, iP)
	a = m.M
e8:
	aze = m.G1
	azf = *(*int32)(unsafe.Add(a, uint32(aze)+uint32(_consts[46])))
	gb = Fn1209(m, azf)
	a = m.M
	if gb == 0 {
		Y = 116
		Z = aR
		goto h
	}
	azg = m.G1
	azh = *(*int32)(unsafe.Add(a, uint32(azg)+uint32(_consts[84])))
	iQ = Fn1209(m, azh)
	a = m.M
	if iQ == 0 {
		du = gb
		dv = 116
		dw = 0
		goto w
	}
	iR = Fn1210(m, gb, iQ)
	a = m.M
	if iR == 0 {
		jR = gb
		jS = iQ
		jT = 116
		goto P
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < A1 {
		goto e9
	}
	A2 = A1 + -1
	*(*int32)(unsafe.Add(a, uint32(gb))) = A2
	if A2 != 0 {
		goto e9
	}
	m.Env.X_Py_Dealloc(m, gb)
	a = m.M
e9:
	A3 = *(*int32)(unsafe.Add(a, uint32(iQ)))
	if 1073741823 < A3 {
		goto fa
	}
	A4 = A3 + -1
	*(*int32)(unsafe.Add(a, uint32(iQ))) = A4
	if A4 != 0 {
		goto fa
	}
	m.Env.X_Py_Dealloc(m, iQ)
	a = m.M
fa:
	A5 = 0
	A6 = m.G1
	azi = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[1])))
	azj = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[85])))
	azk = m.Env.PyDict_SetItem(m, azi, azj, iR)
	a = m.M
	if !(A5 <= azk) {
		ba = A5
		bb = iR
		bc = 116
		goto m
	}
	A7 = *(*int32)(unsafe.Add(a, uint32(iR)))
	if 1073741823 < A7 {
		goto fb
	}
	A8 = A7 + -1
	*(*int32)(unsafe.Add(a, uint32(iR))) = A8
	if A8 != 0 {
		goto fb
	}
	m.Env.X_Py_Dealloc(m, iR)
	a = m.M
fb:
	azl = m.G1
	azm = *(*int32)(unsafe.Add(a, uint32(azl)+uint32(_consts[46])))
	iS = Fn1209(m, azm)
	a = m.M
	if iS == 0 {
		Y = 117
		Z = aR
		goto h
	}
	azn = m.G28
	iT = Fn1210(m, iS, azn)
	a = m.M
	if iT == 0 {
		ba = 0
		bb = iS
		bc = 117
		goto m
	}
	A9 = *(*int32)(unsafe.Add(a, uint32(iS)))
	if 1073741823 < A9 {
		goto fc
	}
	Ba = A9 + -1
	*(*int32)(unsafe.Add(a, uint32(iS))) = Ba
	if Ba != 0 {
		goto fc
	}
	m.Env.X_Py_Dealloc(m, iS)
	a = m.M
fc:
	Bb = 0
	Bc = m.G1
	azo = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[1])))
	azp = *(*int32)(unsafe.Add(a, uint32(Bc)+uint32(_consts[26])))
	azq = m.Env.PyDict_SetItem(m, azo, azp, iT)
	a = m.M
	if !(Bb <= azq) {
		cj = Bb
		ck = iT
		cl = 117
		goto r
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(iT)))
	if 1073741823 < Bd {
		goto fd
	}
	Be = Bd + -1
	*(*int32)(unsafe.Add(a, uint32(iT))) = Be
	if Be != 0 {
		goto fd
	}
	m.Env.X_Py_Dealloc(m, iT)
	a = m.M
fd:
	azr = m.G1
	azs = *(*int32)(unsafe.Add(a, uint32(azr)+uint32(_consts[51])))
	eC = Fn1209(m, azs)
	a = m.M
	if eC == 0 {
		Y = 118
		Z = aR
		goto h
	}
	azt = m.G1
	azu = *(*int32)(unsafe.Add(a, uint32(azt)+uint32(_consts[26])))
	iU = Fn1209(m, azu)
	a = m.M
	if iU == 0 {
		cj = 0
		ck = eC
		cl = 118
		goto r
	}
	azv = m.G29
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = azv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iU
	iV = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if iV == 0 {
		Qb = eC
		Qc = iU
		Qd = 118
		goto eA
	}
	Bf = *(*int32)(unsafe.Add(a, uint32(iU)))
	if 1073741823 < Bf {
		goto fe
	}
	Bg = Bf + -1
	*(*int32)(unsafe.Add(a, uint32(iU))) = Bg
	if Bg != 0 {
		goto fe
	}
	m.Env.X_Py_Dealloc(m, iU)
	a = m.M
fe:
	iW = Fn1210(m, eC, iV)
	a = m.M
	if iW == 0 {
		jR = iV
		jS = eC
		jT = 118
		goto P
	}
	Bh = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < Bh {
		goto ff
	}
	Bi = Bh + -1
	*(*int32)(unsafe.Add(a, uint32(eC))) = Bi
	if Bi != 0 {
		goto ff
	}
	m.Env.X_Py_Dealloc(m, eC)
	a = m.M
ff:
	Bj = *(*int32)(unsafe.Add(a, uint32(iV)))
	if 1073741823 < Bj {
		goto fg
	}
	Bk = Bj + -1
	*(*int32)(unsafe.Add(a, uint32(iV))) = Bk
	if Bk != 0 {
		goto fg
	}
	m.Env.X_Py_Dealloc(m, iV)
	a = m.M
fg:
	Bl = 0
	Bm = m.G1
	azw = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[1])))
	azx = *(*int32)(unsafe.Add(a, uint32(Bm)+uint32(_consts[136])))
	azy = m.Env.PyDict_SetItem(m, azw, azx, iW)
	a = m.M
	if !(Bl <= azy) {
		ba = Bl
		bb = iW
		bc = 118
		goto m
	}
	Bn = *(*int32)(unsafe.Add(a, uint32(iW)))
	if 1073741823 < Bn {
		goto fh
	}
	Bo = Bn + -1
	*(*int32)(unsafe.Add(a, uint32(iW))) = Bo
	if Bo != 0 {
		goto fh
	}
	m.Env.X_Py_Dealloc(m, iW)
	a = m.M
fh:
	azz = m.G1
	azA = *(*int32)(unsafe.Add(a, uint32(azz)+uint32(_consts[51])))
	iX = Fn1209(m, azA)
	a = m.M
	if iX == 0 {
		Y = 119
		Z = aR
		goto h
	}
	azB = m.G1
	azC = *(*int32)(unsafe.Add(a, uint32(azB)+uint32(_consts[136])))
	iY = Fn1209(m, azC)
	a = m.M
	if iY == 0 {
		Bp = 0
		atr = Bp
		ats = Bp
		goto dz
	}
	azD = m.G1
	azE = *(*int32)(unsafe.Add(a, uint32(azD)+uint32(_consts[20])))
	iZ = Fn1209(m, azE)
	a = m.M
	if iZ == 0 {
		atq = 0
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = iZ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = iY
	i0 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if i0 == 0 {
		atq = iZ
		goto dA
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(iY)))
	if 1073741823 < Bq {
		goto fi
	}
	Br = Bq + -1
	*(*int32)(unsafe.Add(a, uint32(iY))) = Br
	if Br != 0 {
		goto fi
	}
	m.Env.X_Py_Dealloc(m, iY)
	a = m.M
fi:
	Bs = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if 1073741823 < Bs {
		goto fj
	}
	Bt = Bs + -1
	*(*int32)(unsafe.Add(a, uint32(iZ))) = Bt
	if Bt != 0 {
		goto fj
	}
	m.Env.X_Py_Dealloc(m, iZ)
	a = m.M
fj:
	i1 = Fn1210(m, iX, i0)
	a = m.M
	if i1 == 0 {
		Bu = 0
		att = Bu
		atu = Bu
		atv = i0
		goto dy
	}
	Bv = *(*int32)(unsafe.Add(a, uint32(iX)))
	if 1073741823 < Bv {
		goto fk
	}
	Bw = Bv + -1
	*(*int32)(unsafe.Add(a, uint32(iX))) = Bw
	if Bw != 0 {
		goto fk
	}
	m.Env.X_Py_Dealloc(m, iX)
	a = m.M
fk:
	Bx = *(*int32)(unsafe.Add(a, uint32(i0)))
	if 1073741823 < Bx {
		goto fl
	}
	By = Bx + -1
	*(*int32)(unsafe.Add(a, uint32(i0))) = By
	if By != 0 {
		goto fl
	}
	m.Env.X_Py_Dealloc(m, i0)
	a = m.M
fl:
	Bz = 0
	BA = m.G1
	azF = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[1])))
	azG = *(*int32)(unsafe.Add(a, uint32(BA)+uint32(_consts[137])))
	azH = m.Env.PyDict_SetItem(m, azF, azG, i1)
	a = m.M
	if !(Bz <= azH) {
		cj = Bz
		ck = i1
		cl = 119
		goto r
	}
	BB = *(*int32)(unsafe.Add(a, uint32(i1)))
	if 1073741823 < BB {
		goto fm
	}
	BC = BB + -1
	*(*int32)(unsafe.Add(a, uint32(i1))) = BC
	if BC != 0 {
		goto fm
	}
	m.Env.X_Py_Dealloc(m, i1)
	a = m.M
fm:
	azI = m.G1
	azJ = *(*int32)(unsafe.Add(a, uint32(azI)+uint32(_consts[46])))
	gc = Fn1209(m, azJ)
	a = m.M
	if gc == 0 {
		Y = 120
		Z = aR
		goto h
	}
	azK = m.G1
	azL = *(*int32)(unsafe.Add(a, uint32(azK)+uint32(_consts[18])))
	i2 = Fn1209(m, azL)
	a = m.M
	if i2 == 0 {
		BD = 0
		aC = BD
		aD = BD
		aE = gc
		aF = 120
		goto i
	}
	i3 = Fn1210(m, gc, i2)
	a = m.M
	if i3 == 0 {
		o6 = 0
		B = o6
		C = o6
		D = o6
		E = gc
		F = 120
		G = i2
		goto e
	}
	BE = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < BE {
		goto fn
	}
	BF = BE + -1
	*(*int32)(unsafe.Add(a, uint32(gc))) = BF
	if BF != 0 {
		goto fn
	}
	m.Env.X_Py_Dealloc(m, gc)
	a = m.M
fn:
	BG = *(*int32)(unsafe.Add(a, uint32(i2)))
	if 1073741823 < BG {
		goto fo
	}
	BH = BG + -1
	*(*int32)(unsafe.Add(a, uint32(i2))) = BH
	if BH != 0 {
		goto fo
	}
	m.Env.X_Py_Dealloc(m, i2)
	a = m.M
fo:
	BI = 0
	BJ = m.G1
	azM = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[1])))
	azN = *(*int32)(unsafe.Add(a, uint32(BJ)+uint32(_consts[138])))
	azO = m.Env.PyDict_SetItem(m, azM, azN, i3)
	a = m.M
	if !(BI <= azO) {
		ba = BI
		bb = i3
		bc = 120
		goto m
	}
	BK = *(*int32)(unsafe.Add(a, uint32(i3)))
	if 1073741823 < BK {
		goto fp
	}
	BL = BK + -1
	*(*int32)(unsafe.Add(a, uint32(i3))) = BL
	if BL != 0 {
		goto fp
	}
	m.Env.X_Py_Dealloc(m, i3)
	a = m.M
fp:
	azP = m.G1
	azQ = *(*int32)(unsafe.Add(a, uint32(azP)+uint32(_consts[51])))
	i4 = Fn1209(m, azQ)
	a = m.M
	if i4 == 0 {
		Y = 121
		Z = aR
		goto h
	}
	BM = m.G1
	azR = *(*int32)(unsafe.Add(a, uint32(BM)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = azR
	bq9 = *(*int64)(unsafe.Add(a, uint32(BM)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq9
	i5 = m.Env.PyTuple_FromArray(m, b+64, int32(3))
	a = m.M
	if i5 == 0 {
		o7 = 0
		atn = o7
		ato = o7
		atp = o7
		goto dB
	}
	i6 = Fn1210(m, i4, i5)
	a = m.M
	if i6 == 0 {
		BN = 0
		atn = BN
		ato = BN
		atp = i5
		goto dB
	}
	BO = *(*int32)(unsafe.Add(a, uint32(i4)))
	if 1073741823 < BO {
		goto fq
	}
	BP = BO + -1
	*(*int32)(unsafe.Add(a, uint32(i4))) = BP
	if BP != 0 {
		goto fq
	}
	m.Env.X_Py_Dealloc(m, i4)
	a = m.M
fq:
	BQ = *(*int32)(unsafe.Add(a, uint32(i5)))
	if 1073741823 < BQ {
		goto fr
	}
	BR = BQ + -1
	*(*int32)(unsafe.Add(a, uint32(i5))) = BR
	if BR != 0 {
		goto fr
	}
	m.Env.X_Py_Dealloc(m, i5)
	a = m.M
fr:
	BS = 0
	BT = m.G1
	azS = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[1])))
	azT = *(*int32)(unsafe.Add(a, uint32(BT)+uint32(_consts[141])))
	azU = m.Env.PyDict_SetItem(m, azS, azT, i6)
	a = m.M
	if !(BS <= azU) {
		cj = BS
		ck = i6
		cl = 121
		goto r
	}
	BU = *(*int32)(unsafe.Add(a, uint32(i6)))
	if 1073741823 < BU {
		goto fs
	}
	BV = BU + -1
	*(*int32)(unsafe.Add(a, uint32(i6))) = BV
	if BV != 0 {
		goto fs
	}
	m.Env.X_Py_Dealloc(m, i6)
	a = m.M
fs:
	o8 = 0
	azV = m.G1
	azW = *(*int32)(unsafe.Add(a, uint32(azV)+uint32(_consts[39])))
	c7 = Fn1209(m, azW)
	a = m.M
	if c7 == 0 {
		k = o8
		j = b
		l = 123
		n = 0
		o = aR
		goto b
	}
	azX = m.G9
	if c7 == azX {
		goto ft
	}
	azY = m.G10
	if c7 == azY {
		goto ft
	}
	azZ = m.G5
	if c7 != azZ {
		goto pJ
	}
ft:
	az0 = m.G9
	BY = base.B2i32(c7 == az0)
	goto eB
pJ:
	BW = 0
	BX = m.Env.PyObject_IsTrue(m, c7)
	a = m.M
	if BW <= BX {
		BY = BX
		goto eB
	}
	arM = BW
	arN = c7
	arO = 123
	arP = 0
	goto ey
eD:
	ph = 132
	aAC = m.G1
	aAD = *(*int32)(unsafe.Add(a, uint32(aAC)+uint32(_consts[142])))
	jY = Fn1209(m, aAD)
	a = m.M
	if jY != 0 {
		goto pK
	}
	k = o8
	j = b
	l = ph
	n = 0
	o = aR
	goto b
pF:
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	az3 = m.G1
	B2 = *(*int32)(unsafe.Add(a, uint32(az3)+uint32(_consts[33])))
	i7 = Fn1207(m, gd, B2)
	a = m.M
	if i7 == 0 {
		B3 = 0
		aC = B3
		aD = B3
		aE = gd
		aF = 124
		goto i
	}
	az4 = m.G1
	az5 = *(*int32)(unsafe.Add(a, uint32(az4)+uint32(_consts[1])))
	az6 = m.Env.PyDict_SetItem(m, az5, B2, i7)
	a = m.M
	if !(0 <= az6) {
		o9 = 0
		B = o9
		C = o9
		D = o9
		E = gd
		F = 124
		G = i7
		goto e
	}
	B4 = *(*int32)(unsafe.Add(a, uint32(i7)))
	if 1073741823 < B4 {
		goto fu
	}
	B5 = B4 + -1
	*(*int32)(unsafe.Add(a, uint32(i7))) = B5
	if B5 != 0 {
		goto fu
	}
	m.Env.X_Py_Dealloc(m, i7)
	a = m.M
fu:
	B6 = *(*int32)(unsafe.Add(a, uint32(gd)))
	if 1073741823 < B6 {
		goto fv
	}
	B7 = B6 + -1
	*(*int32)(unsafe.Add(a, uint32(gd))) = B7
	if B7 != 0 {
		goto fv
	}
	m.Env.X_Py_Dealloc(m, gd)
	a = m.M
fv:
	B8 = m.G1
	az7 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = az7
	az8 = *(*int32)(unsafe.Add(a, uint32(B8)+uint32(_consts[144])))
	ge = Fn1206(m, az8, b+64, 1)
	a = m.M
	if ge == 0 {
		jU = 126
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	az9 = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(az9)+uint32(_consts[143])))
	i8 = Fn1207(m, ge, B9)
	a = m.M
	if i8 == 0 {
		Ca = 0
		aC = Ca
		aD = Ca
		aE = ge
		aF = 126
		goto i
	}
	aAa = m.G1
	aAb = *(*int32)(unsafe.Add(a, uint32(aAa)+uint32(_consts[1])))
	aAc = m.Env.PyDict_SetItem(m, aAb, B9, i8)
	a = m.M
	if !(0 <= aAc) {
		pa = 0
		B = pa
		C = pa
		D = pa
		E = ge
		F = 126
		G = i8
		goto e
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < Cb {
		goto fw
	}
	Cc = Cb + -1
	*(*int32)(unsafe.Add(a, uint32(i8))) = Cc
	if Cc != 0 {
		goto fw
	}
	m.Env.X_Py_Dealloc(m, i8)
	a = m.M
fw:
	Cd = *(*int32)(unsafe.Add(a, uint32(ge)))
	if 1073741823 < Cd {
		goto fx
	}
	Ce = Cd + -1
	*(*int32)(unsafe.Add(a, uint32(ge))) = Ce
	if Ce != 0 {
		goto fx
	}
	m.Env.X_Py_Dealloc(m, ge)
	a = m.M
fx:
	Cf = m.G1
	aAd = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aAd
	aAe = *(*int32)(unsafe.Add(a, uint32(Cf)+uint32(_consts[146])))
	gf = Fn1206(m, aAe, b+64, 1)
	a = m.M
	if gf == 0 {
		jU = 127
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	aAf = m.G1
	Cg = *(*int32)(unsafe.Add(a, uint32(aAf)+uint32(_consts[145])))
	i9 = Fn1207(m, gf, Cg)
	a = m.M
	if i9 == 0 {
		Ch = 0
		aC = Ch
		aD = Ch
		aE = gf
		aF = 127
		goto i
	}
	aAg = m.G1
	aAh = *(*int32)(unsafe.Add(a, uint32(aAg)+uint32(_consts[1])))
	aAi = m.Env.PyDict_SetItem(m, aAh, Cg, i9)
	a = m.M
	if !(0 <= aAi) {
		pb = 0
		B = pb
		C = pb
		D = pb
		E = gf
		F = 127
		G = i9
		goto e
	}
	Ci = *(*int32)(unsafe.Add(a, uint32(i9)))
	if 1073741823 < Ci {
		goto fy
	}
	Cj = Ci + -1
	*(*int32)(unsafe.Add(a, uint32(i9))) = Cj
	if Cj != 0 {
		goto fy
	}
	m.Env.X_Py_Dealloc(m, i9)
	a = m.M
fy:
	Ck = *(*int32)(unsafe.Add(a, uint32(gf)))
	if 1073741823 < Ck {
		goto fz
	}
	Cl = Ck + -1
	*(*int32)(unsafe.Add(a, uint32(gf))) = Cl
	if Cl != 0 {
		goto fz
	}
	m.Env.X_Py_Dealloc(m, gf)
	a = m.M
fz:
	Cm = m.G1
	aAj = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aAj
	aAk = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[148])))
	gg = Fn1206(m, aAk, b+64, 1)
	a = m.M
	if gg == 0 {
		jU = 128
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = 0
	aAl = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(aAl)+uint32(_consts[147])))
	ja = Fn1207(m, gg, Cn)
	a = m.M
	if ja == 0 {
		Co = 0
		aC = Co
		aD = Co
		aE = gg
		aF = 128
		goto i
	}
	aAm = m.G1
	aAn = *(*int32)(unsafe.Add(a, uint32(aAm)+uint32(_consts[1])))
	aAo = m.Env.PyDict_SetItem(m, aAn, Cn, ja)
	a = m.M
	if !(0 <= aAo) {
		pc = 0
		B = pc
		C = pc
		D = pc
		E = gg
		F = 128
		G = ja
		goto e
	}
	Cp = *(*int32)(unsafe.Add(a, uint32(ja)))
	if 1073741823 < Cp {
		goto fA
	}
	Cq = Cp + -1
	*(*int32)(unsafe.Add(a, uint32(ja))) = Cq
	if Cq != 0 {
		goto fA
	}
	m.Env.X_Py_Dealloc(m, ja)
	a = m.M
fA:
	Cr = *(*int32)(unsafe.Add(a, uint32(gg)))
	if 1073741823 < Cr {
		goto fB
	}
	Cs = Cr + -1
	*(*int32)(unsafe.Add(a, uint32(gg))) = Cs
	if Cs != 0 {
		goto fB
	}
	m.Env.X_Py_Dealloc(m, gg)
	a = m.M
fB:
	aAp = m.G1
	aAq = *(*int32)(unsafe.Add(a, uint32(aAp)+uint32(_consts[50])))
	c8 = Fn1209(m, aAq)
	a = m.M
	if c8 == 0 {
		jU = 130
		goto U
	}
	aAr = m.G1
	aAs = *(*int32)(unsafe.Add(a, uint32(aAr)+uint32(_consts[51])))
	eD = Fn1209(m, aAs)
	a = m.M
	if eD == 0 {
		Ct = 0
		aC = Ct
		aD = Ct
		aE = c8
		aF = 130
		goto i
	}
	aAt = m.G1
	aAu = *(*int32)(unsafe.Add(a, uint32(aAt)+uint32(_consts[145])))
	jb = Fn1209(m, aAu)
	a = m.M
	if jb == 0 {
		pd = 0
		B = pd
		C = pd
		D = pd
		E = c8
		F = 130
		G = eD
		goto e
	}
	aAv = m.G1
	aAw = *(*int32)(unsafe.Add(a, uint32(aAv)+uint32(_consts[143])))
	jc = Fn1209(m, aAw)
	a = m.M
	if jc == 0 {
		atm = 0
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jb
	Cu = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Cu
	if Cu == 0 {
		atm = jc
		goto dC
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(jb)))
	if 1073741823 < Cv {
		goto fC
	}
	Cw = Cv + -1
	*(*int32)(unsafe.Add(a, uint32(jb))) = Cw
	if Cw != 0 {
		goto fC
	}
	m.Env.X_Py_Dealloc(m, jb)
	a = m.M
fC:
	Cx = *(*int32)(unsafe.Add(a, uint32(jc)))
	if 1073741823 < Cx {
		goto fD
	}
	Cy = Cx + -1
	*(*int32)(unsafe.Add(a, uint32(jc))) = Cy
	if Cy != 0 {
		goto fD
	}
	m.Env.X_Py_Dealloc(m, jc)
	a = m.M
fD:
	Cz = 130
	aAx = *(*int32)(unsafe.Add(a, uint32(b)+296))
	jd = Fn1210(m, eD, aAx)
	a = m.M
	if jd == 0 {
		bX = c8
		bY = Cz
		bZ = eD
		goto q
	}
	CA = *(*int32)(unsafe.Add(a, uint32(eD)))
	if 1073741823 < CA {
		goto fE
	}
	CB = CA + -1
	*(*int32)(unsafe.Add(a, uint32(eD))) = CB
	if CB != 0 {
		goto fE
	}
	m.Env.X_Py_Dealloc(m, eD)
	a = m.M
fE:
	pe = *(*int32)(unsafe.Add(a, uint32(b)+296))
	CC = *(*int32)(unsafe.Add(a, uint32(pe)))
	if 1073741823 < CC {
		goto fF
	}
	CD = CC + -1
	*(*int32)(unsafe.Add(a, uint32(pe))) = CD
	if CD != 0 {
		goto fF
	}
	m.Env.X_Py_Dealloc(m, pe)
	a = m.M
fF:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	CE = Fn1210(m, c8, jd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = CE
	if CE == 0 {
		pf = 0
		B = pf
		C = pf
		D = jd
		E = c8
		F = Cz
		G = pf
		goto e
	}
	CF = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < CF {
		goto fG
	}
	CG = CF + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = CG
	if CG != 0 {
		goto fG
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
fG:
	CH = *(*int32)(unsafe.Add(a, uint32(jd)))
	if 1073741823 < CH {
		goto fH
	}
	CI = CH + -1
	*(*int32)(unsafe.Add(a, uint32(jd))) = CI
	if CI != 0 {
		goto fH
	}
	m.Env.X_Py_Dealloc(m, jd)
	a = m.M
fH:
	CJ = 0
	CK = m.G1
	aAy = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[1])))
	aAz = *(*int32)(unsafe.Add(a, uint32(CK)+uint32(_consts[149])))
	aAA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aAB = m.Env.PyDict_SetItem(m, aAy, aAz, aAA)
	a = m.M
	if !(CJ <= aAB) {
		k = 0
		j = b
		l = 130
		n = CJ
		o = 1
		goto b
	}
	pg = *(*int32)(unsafe.Add(a, uint32(b)+296))
	CL = *(*int32)(unsafe.Add(a, uint32(pg)))
	if 1073741823 < CL {
		goto fI
	}
	CM = CL + -1
	*(*int32)(unsafe.Add(a, uint32(pg))) = CM
	if CM != 0 {
		goto fI
	}
	m.Env.X_Py_Dealloc(m, pg)
	a = m.M
fI:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	goto eD
pK:
	pi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pi
	aAE = m.G1
	aAF = *(*int32)(unsafe.Add(a, uint32(aAE)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aAF
	CN = Fn1211(m, jY, b+68, -2147483647, pi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = CN
	CO = *(*int32)(unsafe.Add(a, uint32(jY)))
	if 1073741823 < CO {
		pj = CN
		goto pL
	}
	CP = CO + -1
	*(*int32)(unsafe.Add(a, uint32(jY))) = CP
	if CP != 0 {
		goto pM
	}
	m.Env.X_Py_Dealloc(m, jY)
	a = m.M
pM:
	aAG = *(*int32)(unsafe.Add(a, uint32(b)+296))
	pj = aAG
pL:
	if pj == 0 {
		k = 0
		j = b
		l = ph
		n = pi
		o = aR
		goto b
	}
	CQ = 0
	CR = m.G1
	aAH = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[1])))
	aAI = *(*int32)(unsafe.Add(a, uint32(CR)+uint32(_consts[150])))
	aAJ = m.Env.PyDict_SetItem(m, aAH, aAI, pj)
	a = m.M
	if !(CQ <= aAJ) {
		k = 0
		j = b
		l = ph
		n = CQ
		o = aR
		goto b
	}
	pk = *(*int32)(unsafe.Add(a, uint32(b)+296))
	CS = *(*int32)(unsafe.Add(a, uint32(pk)))
	if 1073741823 < CS {
		goto fJ
	}
	CT = CS + -1
	*(*int32)(unsafe.Add(a, uint32(pk))) = CT
	if CT != 0 {
		goto fJ
	}
	m.Env.X_Py_Dealloc(m, pk)
	a = m.M
fJ:
	CU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = CU
	pl = 133
	aAK = m.G1
	aAL = *(*int32)(unsafe.Add(a, uint32(aAK)+uint32(_consts[57])))
	jZ = Fn1209(m, aAL)
	a = m.M
	if jZ == 0 {
		k = 0
		j = b
		l = pl
		n = CU
		o = aR
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	CV = 0
	CW = Fn1211(m, jZ, b+68, -2147483648, CV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = CW
	CX = *(*int32)(unsafe.Add(a, uint32(jZ)))
	if 1073741823 < CX {
		pm = CW
		goto pN
	}
	CY = CX + -1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = CY
	if CY != 0 {
		goto pO
	}
	m.Env.X_Py_Dealloc(m, jZ)
	a = m.M
pO:
	aAM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	pm = aAM
pN:
	if pm == 0 {
		k = 0
		j = b
		l = pl
		n = CV
		o = aR
		goto b
	}
	CZ = 0
	C0 = m.G1
	aAN = *(*int32)(unsafe.Add(a, uint32(C0)+uint32(_consts[1])))
	aAO = *(*int32)(unsafe.Add(a, uint32(C0)+uint32(_consts[151])))
	aAP = m.Env.PyDict_SetItem(m, aAN, aAO, pm)
	a = m.M
	if !(CZ <= aAP) {
		k = 0
		j = b
		l = pl
		n = CZ
		o = aR
		goto b
	}
	pn = *(*int32)(unsafe.Add(a, uint32(b)+296))
	C1 = *(*int32)(unsafe.Add(a, uint32(pn)))
	if 1073741823 < C1 {
		goto fK
	}
	C2 = C1 + -1
	*(*int32)(unsafe.Add(a, uint32(pn))) = C2
	if C2 != 0 {
		goto fK
	}
	m.Env.X_Py_Dealloc(m, pn)
	a = m.M
fK:
	po = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = po
	aAQ = m.G1
	aAR = *(*int32)(unsafe.Add(a, uint32(aAQ)+uint32(_consts[53])))
	eE = Fn1209(m, aAR)
	a = m.M
	if eE == po {
		atj = po
		atk = aR
		goto dD
	}
	pp = 136
	c9 = m.Env.PyDict_New(m)
	a = m.M
	if c9 == 0 {
		ath = eE
		ati = pp
		goto dE
	}
	C3 = m.G1
	aAS = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[152])))
	aAT = *(*int32)(unsafe.Add(a, uint32(C3)+uint32(_consts[153])))
	aAU = m.Env.PyDict_SetItem(m, c9, aAS, aAT)
	a = m.M
	if aAU < 0 {
		goto dF
	}
	C4 = m.G1
	aAV = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[154])))
	aAW = *(*int32)(unsafe.Add(a, uint32(C4)+uint32(_consts[153])))
	aAX = m.Env.PyDict_SetItem(m, c9, aAV, aAW)
	a = m.M
	if aAX < 0 {
		goto dF
	}
	j0 = m.G1
	C5 = 0
	aAY = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[155])))
	aAZ = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[156])))
	aA0 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[1])))
	aA1 = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[157])))
	gh = Fn1212(m, j0+691732, C5, aAY, C5, aAZ, aA0, aA1)
	a = m.M
	if gh == 0 {
		pq = 0
		B = pq
		C = pq
		D = pq
		E = eE
		F = pp
		G = c9
		goto e
	}
	aA2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gh)+76)) = c9
	j1 = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < j1 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = j1 + 1
	if j1 == 1073741823 {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = j1
	if j1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bi:
	C6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C6
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gh
	aA3 = Fn1211(m, eE, b+68, -2147483647, C6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aA3
	C7 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < C7 {
		goto fL
	}
	C8 = C7 + -1
	*(*int32)(unsafe.Add(a, uint32(gh))) = C8
	if C8 != 0 {
		goto fL
	}
	m.Env.X_Py_Dealloc(m, gh)
	a = m.M
fL:
	C9 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < C9 {
		goto fM
	}
	Da = C9 + -1
	*(*int32)(unsafe.Add(a, uint32(eE))) = Da
	if Da != 0 {
		goto fM
	}
	m.Env.X_Py_Dealloc(m, eE)
	a = m.M
fM:
	Db = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if Db == 0 {
		ds = 0
		dt = 136
		goto x
	}
	Dc = 0
	Dd = 1
	De = m.G1
	aA4 = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[1])))
	aA5 = *(*int32)(unsafe.Add(a, uint32(De)+uint32(_consts[155])))
	aA6 = m.Env.PyDict_SetItem(m, aA4, aA5, Db)
	a = m.M
	if aA6 < Dc {
		atj = Dc
		atk = Dd
		goto dD
	}
	pr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Df = *(*int32)(unsafe.Add(a, uint32(pr)))
	if 1073741823 < Df {
		goto fN
	}
	Dg = Df + -1
	*(*int32)(unsafe.Add(a, uint32(pr))) = Dg
	if Dg != 0 {
		goto fN
	}
	m.Env.X_Py_Dealloc(m, pr)
	a = m.M
fN:
	ps = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ps
	aA7 = m.G1
	aA8 = *(*int32)(unsafe.Add(a, uint32(aA7)+uint32(_consts[53])))
	gi = Fn1209(m, aA8)
	a = m.M
	if gi == ps {
		atf = ps
		atg = Dd
		goto dG
	}
	Dh = 141
	dx = m.Env.PyDict_New(m)
	a = m.M
	if dx == 0 {
		op = gi
		oq = Dh
		goto an
	}
	Di = 0
	Dj = m.G1
	aA9 = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[152])))
	aBa = *(*int32)(unsafe.Add(a, uint32(Dj)+uint32(_consts[158])))
	aBb = m.Env.PyDict_SetItem(m, dx, aA9, aBa)
	a = m.M
	if aBb < Di {
		w0 = Di
		goto aO
	}
	Dk = 0
	Dl = m.G1
	aBc = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[154])))
	aBd = *(*int32)(unsafe.Add(a, uint32(Dl)+uint32(_consts[158])))
	aBe = m.Env.PyDict_SetItem(m, dx, aBc, aBd)
	a = m.M
	if aBe < Dk {
		w0 = Dk
		goto aO
	}
	m2 = 0
	j2 = m.G1
	aBf = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[155])))
	aBg = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[156])))
	aBh = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[1])))
	aBi = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[159])))
	gj = Fn1212(m, j2+691748, m2, aBf, m2, aBg, aBh, aBi)
	a = m.M
	if gj == m2 {
		w0 = m2
		goto aO
	}
	aBj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(gj)+76)) = dx
	j3 = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < j3 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = j3 + 1
	if j3 == 1073741823 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = j3
	if j3 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
bj:
	Dm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Dm
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gj
	aBk = Fn1211(m, gi, b+68, -2147483647, Dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aBk
	Dn = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < Dn {
		goto fO
	}
	Do = Dn + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = Do
	if Do != 0 {
		goto fO
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
fO:
	Dp = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < Dp {
		goto fP
	}
	Dq = Dp + -1
	*(*int32)(unsafe.Add(a, uint32(gi))) = Dq
	if Dq != 0 {
		goto fP
	}
	m.Env.X_Py_Dealloc(m, gi)
	a = m.M
fP:
	Dr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if Dr == 0 {
		ds = 0
		dt = 141
		goto x
	}
	Ds = 0
	Dt = m.G1
	aBl = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[1])))
	aBm = *(*int32)(unsafe.Add(a, uint32(Dt)+uint32(_consts[155])))
	aBn = m.Env.PyDict_SetItem(m, aBl, aBm, Dr)
	a = m.M
	if !(Ds <= aBn) {
		atf = Ds
		atg = 1
		goto dG
	}
	pt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Du = *(*int32)(unsafe.Add(a, uint32(pt)))
	if 1073741823 < Du {
		goto fQ
	}
	Dv = Du + -1
	*(*int32)(unsafe.Add(a, uint32(pt))) = Dv
	if Dv != 0 {
		goto fQ
	}
	m.Env.X_Py_Dealloc(m, pt)
	a = m.M
fQ:
	Dw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Dw
	pu = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = pu
	if pu == 0 {
		ds = Dw
		dt = 146
		goto x
	}
	Dx = 0
	pv = 1
	pw = 146
	Dy = m.G1
	aBo = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[152])))
	aBp = *(*int32)(unsafe.Add(a, uint32(Dy)+uint32(_consts[160])))
	aBq = m.Env.PyDict_SetItem(m, pu, aBo, aBp)
	a = m.M
	if !(Dx <= aBq) {
		k = 0
		j = b
		l = pw
		n = Dx
		o = pv
		goto b
	}
	Dz = m.G1
	DA = 0
	aBr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aBs = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[154])))
	aBt = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[160])))
	aBu = m.Env.PyDict_SetItem(m, aBr, aBs, aBt)
	a = m.M
	if !(DA <= aBu) {
		k = 0
		j = b
		l = pw
		n = DA
		o = pv
		goto b
	}
	j4 = 0
	j5 = m.G1
	aBv = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[155])))
	aBw = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[156])))
	aBx = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[1])))
	aBy = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[161])))
	eF = Fn1212(m, j5+691764, j4, aBv, j4, aBw, aBx, aBy)
	a = m.M
	if eF == j4 {
		k = j4
		j = b
		l = pw
		n = j4
		o = pv
		goto b
	}
	aBz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eF)
	a = m.M
	px = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(eF)+76)) = px
	DB = *(*int32)(unsafe.Add(a, uint32(px)))
	if 1073741823 < DB {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(px))) = DB + 1
	py = *(*int32)(unsafe.Add(a, uint32(b)+296))
	DC = *(*int32)(unsafe.Add(a, uint32(py)))
	if 1073741823 < DC {
		goto bk
	}
	DD = DC + -1
	*(*int32)(unsafe.Add(a, uint32(py))) = DD
	if DD != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, py)
	a = m.M
bk:
	pz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = pz
	DE = m.G1
	aBA = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[1])))
	aBB = *(*int32)(unsafe.Add(a, uint32(DE)+uint32(_consts[155])))
	aBC = m.Env.PyDict_SetItem(m, aBA, aBB, eF)
	a = m.M
	if !(pz <= aBC) {
		ba = pz
		bb = eF
		bc = 146
		goto m
	}
	DF = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < DF {
		goto fR
	}
	DG = DF + -1
	*(*int32)(unsafe.Add(a, uint32(eF))) = DG
	if DG != 0 {
		goto fR
	}
	m.Env.X_Py_Dealloc(m, eF)
	a = m.M
fR:
	aBD = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aBD
	DH = 1
	bK = m.Env.PyTuple_FromArray(m, b+64, DH)
	a = m.M
	if bK == 0 {
		Y = 157
		Z = DH
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bK
	DI = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < DI {
		DJ = bK
		goto pP
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = DI + 1
	aBE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	DJ = aBE
pP:
	m3 = 157
	bk = Fn1213(m, DJ)
	a = m.M
	if bk == 0 {
		op = bK
		oq = m3
		goto an
	}
	pA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	DK = *(*int32)(unsafe.Add(a, uint32(pA)))
	if 1073741823 < DK {
		goto fS
	}
	DL = DK + -1
	*(*int32)(unsafe.Add(a, uint32(pA))) = DL
	if DL != 0 {
		goto fS
	}
	m.Env.X_Py_Dealloc(m, pA)
	a = m.M
fS:
	m4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = m4
	pB = Fn1214(m, m4, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = pB
	if pB == m4 {
		cJ = m4
		cK = bK
		cL = m3
		cM = bk
		goto t
	}
	m5 = 0
	DM = m.G1
	DN = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[162])))
	aBF = *(*int32)(unsafe.Add(a, uint32(DM)+uint32(_consts[156])))
	b3 = Fn1215(m, pB, bk, DN, DN, m5, aBF, m5)
	a = m.M
	if b3 == m5 {
		cJ = m5
		cK = bK
		cL = m3
		cM = bk
		goto t
	}
	if bk == bK {
		goto pQ
	}
	DO = 0
	aBG = m.G1
	aBH = m.Env.PyDict_SetItemString(m, b3, aBG+84701, bK)
	a = m.M
	if !(DO <= aBH) {
		fY = b3
		fZ = DO
		f0 = bK
		f1 = m3
		f2 = bk
		goto E
	}
pQ:
	DP = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < DP {
		goto fT
	}
	DQ = DP + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = DQ
	if DQ != 0 {
		goto fT
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
fT:
	cN = m.Env.PyDict_New(m)
	a = m.M
	if cN == 0 {
		bX = b3
		bY = 158
		bZ = bk
		goto q
	}
	DR = 0
	DS = m.G1
	aBI = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[163])))
	aBJ = *(*int32)(unsafe.Add(a, uint32(DS)+uint32(_consts[164])))
	aBK = m.Env.PyDict_SetItem(m, cN, aBI, aBJ)
	a = m.M
	if aBK < DR {
		mJ = DR
		goto V
	}
	DT = 0
	DU = m.G1
	aBL = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[165])))
	aBM = *(*int32)(unsafe.Add(a, uint32(DU)+uint32(_consts[40])))
	aBN = m.Env.PyDict_SetItem(m, cN, aBL, aBM)
	a = m.M
	if aBN < DT {
		mJ = DT
		goto V
	}
	DV = 0
	DW = m.G1
	aBO = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[166])))
	aBP = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[167])))
	aBQ = m.Env.PyDict_SetItem(m, cN, aBO, aBP)
	a = m.M
	if aBQ < DV {
		mJ = DV
		goto V
	}
	DX = 0
	DY = m.G1
	aBR = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[154])))
	aBS = *(*int32)(unsafe.Add(a, uint32(DY)+uint32(_consts[168])))
	aBT = m.Env.PyDict_SetItem(m, cN, aBR, aBS)
	a = m.M
	if aBT < DX {
		mJ = DX
		goto V
	}
	pC = 0
	j6 = m.G1
	aBU = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[169])))
	aBV = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[156])))
	aBW = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	aBX = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[170])))
	eG = Fn1212(m, j6+691780, 1, aBU, pC, aBV, aBW, aBX)
	a = m.M
	if eG == pC {
		mJ = pC
		goto V
	}
	aBY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eG)+76)) = cN
	j7 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < j7 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = j7 + 1
	if j7 == 1073741823 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = j7
	if j7 != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bl:
	DZ = 0
	aBZ = m.G1
	aB0 = *(*int32)(unsafe.Add(a, uint32(aBZ)+uint32(_consts[171])))
	aB1 = Fn1216(m, b3, aB0, eG)
	a = m.M
	if !(DZ <= aB1) {
		B = 0
		C = DZ
		D = eG
		E = b3
		F = 158
		G = bk
		goto e
	}
	D0 = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < D0 {
		goto fU
	}
	D1 = D0 + -1
	*(*int32)(unsafe.Add(a, uint32(eG))) = D1
	if D1 != 0 {
		goto fU
	}
	m.Env.X_Py_Dealloc(m, eG)
	a = m.M
fU:
	aB2 = m.G1
	aB3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aB4 = *(*int32)(unsafe.Add(a, uint32(aB2)+uint32(_consts[162])))
	D2 = 0
	gk = Fn1217(m, aB3, aB4, bk, b3, D2, D2)
	a = m.M
	if gk == 0 {
		pD = 0
		B = pD
		C = pD
		D = pD
		E = b3
		F = 157
		G = bk
		goto e
	}
	aB5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gk)
	a = m.M
	D3 = m.G1
	aB6 = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[1])))
	aB7 = *(*int32)(unsafe.Add(a, uint32(D3)+uint32(_consts[162])))
	aB8 = m.Env.PyDict_SetItem(m, aB6, aB7, gk)
	a = m.M
	if !(0 <= aB8) {
		D4 = 0
		B = D4
		C = D4
		D = gk
		E = b3
		F = 157
		G = bk
		goto e
	}
	D5 = *(*int32)(unsafe.Add(a, uint32(gk)))
	if 1073741823 < D5 {
		goto fV
	}
	D6 = D5 + -1
	*(*int32)(unsafe.Add(a, uint32(gk))) = D6
	if D6 != 0 {
		goto fV
	}
	m.Env.X_Py_Dealloc(m, gk)
	a = m.M
fV:
	D7 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < D7 {
		goto fW
	}
	D8 = D7 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = D8
	if D8 != 0 {
		goto fW
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
fW:
	pE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	D9 = *(*int32)(unsafe.Add(a, uint32(pE)))
	if 1073741823 < D9 {
		goto fX
	}
	Ea = D9 + -1
	*(*int32)(unsafe.Add(a, uint32(pE))) = Ea
	if Ea != 0 {
		goto fX
	}
	m.Env.X_Py_Dealloc(m, pE)
	a = m.M
fX:
	m6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = m6
	Eb = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Eb {
		goto fY
	}
	Ec = Eb + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = Ec
	if Ec != 0 {
		goto fY
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
fY:
	Ed = 1
	aB9 = m.G1
	aCa = *(*int32)(unsafe.Add(a, uint32(aB9)+uint32(_consts[39])))
	da = Fn1209(m, aCa)
	a = m.M
	if da == 0 {
		k = m6
		j = b
		l = 171
		n = 0
		o = Ed
		goto b
	}
	aCb = m.G9
	if da == aCb {
		goto fZ
	}
	aCc = m.G10
	if da == aCc {
		goto fZ
	}
	aCd = m.G5
	if da != aCd {
		goto pR
	}
fZ:
	aCe = m.G9
	Eg = base.B2i32(da == aCe)
pS:
	Eh = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < Eh {
		goto f0
	}
	Ei = Eh + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = Ei
	if Ei != 0 {
		goto f0
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
f0:
	if Eg == 0 {
		goto pT
	}
	Ej = 0
	Ek = m.G1
	aCf = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[1])))
	aCg = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[124])))
	aCh = m.G47
	aCi = m.Env.PyDict_SetItem(m, aCf, aCg, aCh)
	a = m.M
	if Ej <= aCi {
		goto aw
	}
	k = 0
	j = b
	l = 172
	n = Ej
	o = Ed
	goto b
pR:
	Ee = 0
	Ef = m.Env.PyObject_IsTrue(m, da)
	a = m.M
	if Ee <= Ef {
		Eg = Ef
		goto pS
	}
	f3 = b
	f4 = Ee
	f5 = 0
	f6 = 171
	f7 = da
	goto O
aw:
	aDf = m.G28
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aDf
	Fc = 1
	bC = m.Env.PyTuple_FromArray(m, b+64, Fc)
	a = m.M
	if bC != 0 {
		goto pU
	}
	k = m6
	j = b
	l = 202
	n = 0
	o = Fc
	goto b
pT:
	aCj = m.G28
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aCj
	El = 1
	b4 = m.Env.PyTuple_FromArray(m, b+64, El)
	a = m.M
	if b4 == 0 {
		k = m6
		j = b
		l = 175
		n = 0
		o = El
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = b4
	Em = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Em {
		En = b4
		goto pV
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = Em + 1
	aCk = *(*int32)(unsafe.Add(a, uint32(b)+296))
	En = aCk
pV:
	aw = Fn1213(m, En)
	a = m.M
	if aw == 0 {
		c2 = 175
		c3 = b4
		c4 = 0
		goto u
	}
	pF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Eo = *(*int32)(unsafe.Add(a, uint32(pF)))
	if 1073741823 < Eo {
		goto f1
	}
	Ep = Eo + -1
	*(*int32)(unsafe.Add(a, uint32(pF))) = Ep
	if Ep != 0 {
		goto f1
	}
	m.Env.X_Py_Dealloc(m, pF)
	a = m.M
f1:
	pG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = pG
	pH = Fn1214(m, pG, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = pH
	if pH == pG {
		goto dI
	}
	pI = m.G1
	Eq = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[124])))
	Er = 0
	aCl = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[156])))
	aCm = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[172])))
	ag = Fn1215(m, pH, aw, Eq, Eq, Er, aCl, aCm)
	a = m.M
	if ag == Er {
		goto dI
	}
	if aw == b4 {
		goto pW
	}
	aCn = m.G1
	aCo = m.Env.PyDict_SetItemString(m, ag, aCn+84701, b4)
	a = m.M
	if !(0 <= aCo) {
		Es = 0
		B = Es
		C = Es
		D = ag
		E = aw
		F = 175
		G = b4
		goto e
	}
pW:
	Et = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < Et {
		goto f2
	}
	Eu = Et + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = Eu
	if Eu != 0 {
		goto f2
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
f2:
	Ev = 180
	dy = m.Env.PyDict_New(m)
	a = m.M
	if dy == 0 {
		jR = ag
		jS = aw
		jT = Ev
		goto P
	}
	Ew = m.G1
	aCp = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[173])))
	aCq = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[167])))
	aCr = m.Env.PyDict_SetItem(m, dy, aCp, aCq)
	a = m.M
	if aCr < 0 {
		goto aP
	}
	Ex = m.G1
	aCs = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[154])))
	aCt = *(*int32)(unsafe.Add(a, uint32(Ex)+uint32(_consts[174])))
	aCu = m.Env.PyDict_SetItem(m, dy, aCs, aCt)
	a = m.M
	if aCu < 0 {
		goto aP
	}
	j8 = m.G1
	aCv = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[175])))
	Ey = 0
	aCw = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[156])))
	aCx = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[1])))
	aCy = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[176])))
	eH = Fn1212(m, j8+691796, 2, aCv, Ey, aCw, aCx, aCy)
	a = m.M
	if eH == Ey {
		goto aP
	}
	aCz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eH)+76)) = dy
	j9 = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < j9 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = j9 + 1
	if j9 == 1073741823 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = j9
	if j9 != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
bm:
	gl = Fn1218(m, eH)
	a = m.M
	if gl == 0 {
		wW = eH
		wX = 180
		goto aQ
	}
	Ez = *(*int32)(unsafe.Add(a, uint32(eH)))
	if 1073741823 < Ez {
		goto f3
	}
	EA = Ez + -1
	*(*int32)(unsafe.Add(a, uint32(eH))) = EA
	if EA != 0 {
		goto f3
	}
	m.Env.X_Py_Dealloc(m, eH)
	a = m.M
f3:
	aCA = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aCB = m.G11
	aCC = m.G1
	EB = *(*int32)(unsafe.Add(a, uint32(aCC)+uint32(_consts[177])))
	if aCA != aCB {
		goto pX
	}
	aCD = m.Env.PyDict_SetItem(m, ag, EB, gl)
	a = m.M
	EC = aCD
pY:
	ED = 0
	if ED <= EC {
		goto pZ
	}
	B = 0
	C = ED
	D = ag
	E = aw
	F = 180
	G = gl
	goto e
pX:
	aCE = m.Env.PyObject_SetItem(m, ag, EB, gl)
	a = m.M
	EC = aCE
	goto pY
pZ:
	EE = *(*int32)(unsafe.Add(a, uint32(gl)))
	if 1073741823 < EE {
		goto f4
	}
	EF = EE + -1
	*(*int32)(unsafe.Add(a, uint32(gl))) = EF
	if EF != 0 {
		goto f4
	}
	m.Env.X_Py_Dealloc(m, gl)
	a = m.M
f4:
	EG = 184
	eI = m.Env.PyDict_New(m)
	a = m.M
	if eI == 0 {
		jR = ag
		jS = aw
		jT = EG
		goto P
	}
	EH = m.G1
	aCF = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[154])))
	aCG = *(*int32)(unsafe.Add(a, uint32(EH)+uint32(_consts[178])))
	aCH = m.Env.PyDict_SetItem(m, eI, aCF, aCG)
	a = m.M
	if aCH < 0 {
		goto dJ
	}
	ka = m.G1
	aCI = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[179])))
	EI = 0
	aCJ = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[156])))
	aCK = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[1])))
	aCL = *(*int32)(unsafe.Add(a, uint32(ka)+uint32(_consts[180])))
	eJ = Fn1212(m, ka+691812, 2, aCI, EI, aCJ, aCK, aCL)
	a = m.M
	if eJ == EI {
		goto dJ
	}
	aCM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eJ)+76)) = eI
	kb = *(*int32)(unsafe.Add(a, uint32(eI)))
	if 1073741823 < kb {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = kb + 1
	if kb == 1073741823 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(eI))) = kb
	if kb != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, eI)
	a = m.M
bn:
	gm = Fn1218(m, eJ)
	a = m.M
	if gm == 0 {
		wW = eJ
		wX = 184
		goto aQ
	}
	EJ = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if 1073741823 < EJ {
		goto f5
	}
	EK = EJ + -1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = EK
	if EK != 0 {
		goto f5
	}
	m.Env.X_Py_Dealloc(m, eJ)
	a = m.M
f5:
	aCN = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aCO = m.G11
	aCP = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(aCP)+uint32(_consts[181])))
	if aCN != aCO {
		goto p0
	}
	aCQ = m.Env.PyDict_SetItem(m, ag, EL, gm)
	a = m.M
	EM = aCQ
p1:
	EN = 0
	if EN <= EM {
		goto p2
	}
	B = 0
	C = EN
	D = ag
	E = aw
	F = 184
	G = gm
	goto e
p0:
	aCR = m.Env.PyObject_SetItem(m, ag, EL, gm)
	a = m.M
	EM = aCR
	goto p1
p2:
	EO = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < EO {
		goto f6
	}
	EP = EO + -1
	*(*int32)(unsafe.Add(a, uint32(gm))) = EP
	if EP != 0 {
		goto f6
	}
	m.Env.X_Py_Dealloc(m, gm)
	a = m.M
f6:
	EQ = 188
	dz = m.Env.PyDict_New(m)
	a = m.M
	if dz == 0 {
		jR = ag
		jS = aw
		jT = EQ
		goto P
	}
	ER = m.G1
	aCS = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[182])))
	aCT = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[40])))
	aCU = m.Env.PyDict_SetItem(m, dz, aCS, aCT)
	a = m.M
	if aCU < 0 {
		goto aR
	}
	ES = m.G1
	aCV = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[154])))
	aCW = *(*int32)(unsafe.Add(a, uint32(ES)+uint32(_consts[183])))
	aCX = m.Env.PyDict_SetItem(m, dz, aCV, aCW)
	a = m.M
	if aCX < 0 {
		goto aR
	}
	kc = m.G1
	aCY = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[184])))
	ET = 0
	aCZ = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[156])))
	aC0 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[1])))
	aC1 = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[185])))
	eK = Fn1212(m, kc+691828, 2, aCY, ET, aCZ, aC0, aC1)
	a = m.M
	if eK == ET {
		goto aR
	}
	aC2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eK)+76)) = dz
	kd = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < kd {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = kd + 1
	if kd == 1073741823 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = kd
	if kd != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
bo:
	gn = Fn1218(m, eK)
	a = m.M
	if gn == 0 {
		wW = eK
		wX = 188
		goto aQ
	}
	EU = *(*int32)(unsafe.Add(a, uint32(eK)))
	if 1073741823 < EU {
		goto f7
	}
	EV = EU + -1
	*(*int32)(unsafe.Add(a, uint32(eK))) = EV
	if EV != 0 {
		goto f7
	}
	m.Env.X_Py_Dealloc(m, eK)
	a = m.M
f7:
	aC3 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	aC4 = m.G11
	aC5 = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(aC5)+uint32(_consts[186])))
	if aC3 != aC4 {
		goto p3
	}
	aC6 = m.Env.PyDict_SetItem(m, ag, EW, gn)
	a = m.M
	EX = aC6
p4:
	EY = 0
	if EY <= EX {
		goto p5
	}
	B = 0
	C = EY
	D = ag
	E = aw
	F = 188
	G = gn
	goto e
p3:
	aC7 = m.Env.PyObject_SetItem(m, ag, EW, gn)
	a = m.M
	EX = aC7
	goto p4
p5:
	EZ = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < EZ {
		goto f8
	}
	E0 = EZ + -1
	*(*int32)(unsafe.Add(a, uint32(gn))) = E0
	if E0 != 0 {
		goto f8
	}
	m.Env.X_Py_Dealloc(m, gn)
	a = m.M
f8:
	aC8 = m.G1
	aC9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aDa = *(*int32)(unsafe.Add(a, uint32(aC8)+uint32(_consts[124])))
	E1 = 0
	gp = Fn1217(m, aC9, aDa, aw, ag, E1, E1)
	a = m.M
	if gp == 0 {
		pJ = 0
		B = pJ
		C = pJ
		D = ag
		E = aw
		F = 175
		G = pJ
		goto e
	}
	aDb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gp)
	a = m.M
	E2 = m.G1
	aDc = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[1])))
	aDd = *(*int32)(unsafe.Add(a, uint32(E2)+uint32(_consts[124])))
	aDe = m.Env.PyDict_SetItem(m, aDc, aDd, gp)
	a = m.M
	if !(0 <= aDe) {
		E3 = 0
		B = E3
		C = E3
		D = ag
		E = aw
		F = 175
		G = gp
		goto e
	}
	E4 = *(*int32)(unsafe.Add(a, uint32(gp)))
	if 1073741823 < E4 {
		goto f9
	}
	E5 = E4 + -1
	*(*int32)(unsafe.Add(a, uint32(gp))) = E5
	if E5 != 0 {
		goto f9
	}
	m.Env.X_Py_Dealloc(m, gp)
	a = m.M
f9:
	E6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < E6 {
		goto ga
	}
	E7 = E6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = E7
	if E7 != 0 {
		goto ga
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
ga:
	pK = *(*int32)(unsafe.Add(a, uint32(b)+296))
	E8 = *(*int32)(unsafe.Add(a, uint32(pK)))
	if 1073741823 < E8 {
		goto gb
	}
	E9 = E8 + -1
	*(*int32)(unsafe.Add(a, uint32(pK))) = E9
	if E9 != 0 {
		goto gb
	}
	m.Env.X_Py_Dealloc(m, pK)
	a = m.M
gb:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	Fa = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < Fa {
		goto aw
	}
	Fb = Fa + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = Fb
	if Fb != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto aw
pU:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bC
	Fd = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < Fd {
		Fe = bC
		goto p6
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = Fd + 1
	aDg = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fe = aDg
p6:
	m7 = 202
	an = Fn1213(m, Fe)
	a = m.M
	if an == 0 {
		ath = bC
		ati = m7
		goto dE
	}
	pL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Ff = *(*int32)(unsafe.Add(a, uint32(pL)))
	if 1073741823 < Ff {
		goto gc
	}
	Fg = Ff + -1
	*(*int32)(unsafe.Add(a, uint32(pL))) = Fg
	if Fg != 0 {
		goto gc
	}
	m.Env.X_Py_Dealloc(m, pL)
	a = m.M
gc:
	Fh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Fh
	Fi = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Fi
	if Fi == Fh {
		jR = an
		jS = bC
		jT = m7
		goto P
	}
	aDh = m.G1
	aDi = *(*int32)(unsafe.Add(a, uint32(aDh)+uint32(_consts[162])))
	ax = Fn1209(m, aDi)
	a = m.M
	if ax == 0 {
		pM = 0
		B = pM
		C = pM
		D = an
		E = bC
		F = m7
		G = pM
		goto e
	}
	Fj = m.G1
	Fk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[98])))
	aDj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aDk = *(*int32)(unsafe.Add(a, uint32(Fj)+uint32(_consts[156])))
	L = Fn1215(m, ax, an, Fk, Fk, aDj, aDk, 0)
	a = m.M
	if L == 0 {
		Fl = 0
		B = Fl
		C = Fl
		D = an
		E = bC
		F = m7
		G = ax
		goto e
	}
	if an == bC {
		goto p7
	}
	Fm = 0
	aDl = m.G1
	aDm = m.Env.PyDict_SetItemString(m, L, aDl+84701, bC)
	a = m.M
	if !(Fm <= aDm) {
		d = bC
		e = 0
		f = an
		g = Fm
		c = L
		h = 202
		i = ax
		goto a
	}
p7:
	Fn = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < Fn {
		goto gd
	}
	Fo = Fn + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = Fo
	if Fo != 0 {
		goto gd
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
gd:
	pN = 202
	b5 = m.Env.PyDict_New(m)
	a = m.M
	if b5 == 0 {
		goto dK
	}
	Fp = 0
	Fq = m.G1
	aDn = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[187])))
	aDo = *(*int32)(unsafe.Add(a, uint32(Fq)+uint32(_consts[183])))
	aDp = m.Env.PyDict_SetItem(m, b5, aDn, aDo)
	a = m.M
	if aDp < Fp {
		h5 = Fp
		goto J
	}
	Fr = 0
	Fs = m.G1
	aDq = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[188])))
	aDr = *(*int32)(unsafe.Add(a, uint32(Fs)+uint32(_consts[26])))
	aDs = m.Env.PyDict_SetItem(m, b5, aDq, aDr)
	a = m.M
	if aDs < Fr {
		h5 = Fr
		goto J
	}
	Ft = 0
	Fu = m.G1
	aDt = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[189])))
	aDu = *(*int32)(unsafe.Add(a, uint32(Fu)+uint32(_consts[26])))
	aDv = m.Env.PyDict_SetItem(m, b5, aDt, aDu)
	a = m.M
	if aDv < Ft {
		h5 = Ft
		goto J
	}
	Fv = 0
	Fw = m.G1
	aDw = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[190])))
	aDx = *(*int32)(unsafe.Add(a, uint32(Fw)+uint32(_consts[26])))
	aDy = m.Env.PyDict_SetItem(m, b5, aDw, aDx)
	a = m.M
	if aDy < Fv {
		h5 = Fv
		goto J
	}
	Fx = 0
	Fy = m.G1
	aDz = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[191])))
	aDA = *(*int32)(unsafe.Add(a, uint32(Fy)+uint32(_consts[26])))
	aDB = m.Env.PyDict_SetItem(m, b5, aDz, aDA)
	a = m.M
	if aDB < Fx {
		h5 = Fx
		goto J
	}
	Fz = 0
	FA = m.G1
	aDC = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[192])))
	aDD = *(*int32)(unsafe.Add(a, uint32(FA)+uint32(_consts[26])))
	aDE = m.Env.PyDict_SetItem(m, b5, aDC, aDD)
	a = m.M
	if aDE < Fz {
		h5 = Fz
		goto J
	}
	aDF = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aDG = m.G11
	aDH = m.G1
	FB = *(*int32)(unsafe.Add(a, uint32(aDH)+uint32(_consts[31])))
	if aDF != aDG {
		goto p8
	}
	aDI = m.Env.PyDict_SetItem(m, L, FB, b5)
	a = m.M
	FC = aDI
p9:
	FD = 0
	if FC < FD {
		h5 = FD
		goto J
	}
	FE = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < FE {
		goto ge
	}
	FF = FE + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = FF
	if FF != 0 {
		goto ge
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
ge:
	aDK = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aDL = m.G11
	aDM = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(aDM)+uint32(_consts[187])))
	if aDK != aDL {
		goto qa
	}
	aDN = m.G10
	aDO = m.Env.PyDict_SetItem(m, L, FG, aDN)
	a = m.M
	FH = aDO
qb:
	FI = 0
	if FI <= FH {
		goto qc
	}
	u = FI
	v = an
	w = L
	x = 203
	y = ax
	goto d
p8:
	aDJ = m.Env.PyObject_SetItem(m, L, FB, b5)
	a = m.M
	FC = aDJ
	goto p9
qa:
	aDP = m.G10
	aDQ = m.Env.PyObject_SetItem(m, L, FG, aDP)
	a = m.M
	FH = aDQ
	goto qb
qc:
	aDR = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aDS = m.G11
	aDT = m.G1
	FJ = *(*int32)(unsafe.Add(a, uint32(aDT)+uint32(_consts[188])))
	if aDR != aDS {
		goto qd
	}
	aDU = m.G5
	aDV = m.Env.PyDict_SetItem(m, L, FJ, aDU)
	a = m.M
	FK = aDV
qe:
	FL = 0
	if FL <= FK {
		goto qf
	}
	u = FL
	v = an
	w = L
	x = 204
	y = ax
	goto d
qd:
	aDW = m.G5
	aDX = m.Env.PyObject_SetItem(m, L, FJ, aDW)
	a = m.M
	FK = aDX
	goto qe
qf:
	aDY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aDZ = m.G11
	aD0 = m.G1
	FM = *(*int32)(unsafe.Add(a, uint32(aD0)+uint32(_consts[189])))
	if aDY != aDZ {
		goto qg
	}
	aD1 = m.G5
	aD2 = m.Env.PyDict_SetItem(m, L, FM, aD1)
	a = m.M
	FN = aD2
qh:
	FO = 0
	if FO <= FN {
		goto qi
	}
	u = FO
	v = an
	w = L
	x = 205
	y = ax
	goto d
qg:
	aD3 = m.G5
	aD4 = m.Env.PyObject_SetItem(m, L, FM, aD3)
	a = m.M
	FN = aD4
	goto qh
qi:
	aD5 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aD6 = m.G11
	aD7 = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(aD7)+uint32(_consts[190])))
	if aD5 != aD6 {
		goto qj
	}
	aD8 = m.G5
	aD9 = m.Env.PyDict_SetItem(m, L, FP, aD8)
	a = m.M
	FQ = aD9
qk:
	FR = 0
	if FR <= FQ {
		goto ql
	}
	u = FR
	v = an
	w = L
	x = 206
	y = ax
	goto d
qj:
	aEa = m.G5
	aEb = m.Env.PyObject_SetItem(m, L, FP, aEa)
	a = m.M
	FQ = aEb
	goto qk
ql:
	aEc = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aEd = m.G11
	aEe = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(aEe)+uint32(_consts[191])))
	if aEc != aEd {
		goto qm
	}
	aEf = m.G5
	aEg = m.Env.PyDict_SetItem(m, L, FS, aEf)
	a = m.M
	FT = aEg
qn:
	FU = 0
	if FU <= FT {
		goto qo
	}
	u = FU
	v = an
	w = L
	x = 207
	y = ax
	goto d
qm:
	aEh = m.G5
	aEi = m.Env.PyObject_SetItem(m, L, FS, aEh)
	a = m.M
	FT = aEi
	goto qn
qo:
	aEj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aEk = m.G11
	aEl = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(aEl)+uint32(_consts[192])))
	if aEj != aEk {
		goto qp
	}
	aEm = m.G5
	aEn = m.Env.PyDict_SetItem(m, L, FV, aEm)
	a = m.M
	FW = aEn
qq:
	pO = 0
	if pO <= FW {
		goto qr
	}
	u = pO
	v = an
	w = L
	x = 208
	y = ax
	goto d
qp:
	aEo = m.G5
	aEp = m.Env.PyObject_SetItem(m, L, FV, aEo)
	a = m.M
	FW = aEp
	goto qq
qr:
	dA = m.Env.PyDict_New(m)
	a = m.M
	if dA == 0 {
		p = pO
		q = an
		r = L
		s = 210
		t = ax
		goto c
	}
	FX = 0
	FY = m.G1
	aEq = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[173])))
	aEr = *(*int32)(unsafe.Add(a, uint32(FY)+uint32(_consts[167])))
	aEs = m.Env.PyDict_SetItem(m, dA, aEq, aEr)
	a = m.M
	if aEs < FX {
		wV = FX
		goto aS
	}
	FZ = 0
	F0 = m.G1
	aEt = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[154])))
	aEu = *(*int32)(unsafe.Add(a, uint32(F0)+uint32(_consts[174])))
	aEv = m.Env.PyDict_SetItem(m, dA, aEt, aEu)
	a = m.M
	if aEv < FZ {
		wV = FZ
		goto aS
	}
	pP = 0
	ke = m.G1
	aEw = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[193])))
	aEx = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[156])))
	aEy = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[1])))
	aEz = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[194])))
	pQ = Fn1212(m, ke+691844, 2, aEw, pP, aEx, aEy, aEz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = pQ
	if pQ == pP {
		wV = pP
		goto aS
	}
	aEA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pQ)
	a = m.M
	aEB = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(aEB)+76)) = dA
	kf = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < kf {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = kf + 1
	if kf == 1073741823 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(dA))) = kf
	if kf != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
bp:
	aEC = *(*int32)(unsafe.Add(a, uint32(b)+292))
	gq = Fn1218(m, aEC)
	a = m.M
	if gq == 0 {
		u = 0
		v = an
		w = L
		x = 210
		y = ax
		goto d
	}
	pR = *(*int32)(unsafe.Add(a, uint32(b)+292))
	F1 = *(*int32)(unsafe.Add(a, uint32(pR)))
	if 1073741823 < F1 {
		goto gf
	}
	F2 = F1 + -1
	*(*int32)(unsafe.Add(a, uint32(pR))) = F2
	if F2 != 0 {
		goto gf
	}
	m.Env.X_Py_Dealloc(m, pR)
	a = m.M
gf:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	aED = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aEE = m.G11
	aEF = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(aEF)+uint32(_consts[177])))
	if aED != aEE {
		goto qs
	}
	aEG = m.Env.PyDict_SetItem(m, L, F3, gq)
	a = m.M
	F4 = aEG
qt:
	F5 = 0
	if F5 <= F4 {
		goto qu
	}
	as1 = gq
	as2 = F5
	goto dL
qs:
	aEH = m.Env.PyObject_SetItem(m, L, F3, gq)
	a = m.M
	F4 = aEH
	goto qt
qu:
	F6 = *(*int32)(unsafe.Add(a, uint32(gq)))
	if 1073741823 < F6 {
		goto gg
	}
	F7 = F6 + -1
	*(*int32)(unsafe.Add(a, uint32(gq))) = F7
	if F7 != 0 {
		goto gg
	}
	m.Env.X_Py_Dealloc(m, gq)
	a = m.M
gg:
	eL = m.Env.PyDict_New(m)
	a = m.M
	if eL == 0 {
		goto dM
	}
	F8 = 0
	F9 = m.G1
	aEI = *(*int32)(unsafe.Add(a, uint32(F9)+uint32(_consts[154])))
	aEJ = *(*int32)(unsafe.Add(a, uint32(F9)+uint32(_consts[178])))
	aEK = m.Env.PyDict_SetItem(m, eL, aEI, aEJ)
	a = m.M
	if aEK < F8 {
		asY = F8
		goto dO
	}
	pS = 0
	kg = m.G1
	aEL = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[195])))
	aEM = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[156])))
	aEN = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[1])))
	aEO = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[196])))
	pT = Fn1212(m, kg+691860, 2, aEL, pS, aEM, aEN, aEO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = pT
	if pT == pS {
		asY = pS
		goto dO
	}
	aEP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, pT)
	a = m.M
	aEQ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(aEQ)+76)) = eL
	kh = *(*int32)(unsafe.Add(a, uint32(eL)))
	if 1073741823 < kh {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = kh + 1
	if kh == 1073741823 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(eL))) = kh
	if kh != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, eL)
	a = m.M
bq:
	aER = *(*int32)(unsafe.Add(a, uint32(b)+292))
	gr = Fn1218(m, aER)
	a = m.M
	if gr == 0 {
		goto dM
	}
	pU = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Ga = *(*int32)(unsafe.Add(a, uint32(pU)))
	if 1073741823 < Ga {
		goto gh
	}
	Gb = Ga + -1
	*(*int32)(unsafe.Add(a, uint32(pU))) = Gb
	if Gb != 0 {
		goto gh
	}
	m.Env.X_Py_Dealloc(m, pU)
	a = m.M
gh:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	aES = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aET = m.G11
	aEU = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(aEU)+uint32(_consts[181])))
	if aES != aET {
		goto qv
	}
	aEV = m.Env.PyDict_SetItem(m, L, Gc, gr)
	a = m.M
	Gd = aEV
qw:
	Ge = 0
	if Ge <= Gd {
		goto qx
	}
	asZ = gr
	as0 = Ge
	goto dN
qv:
	aEW = m.Env.PyObject_SetItem(m, L, Gc, gr)
	a = m.M
	Gd = aEW
	goto qw
qx:
	Gf = *(*int32)(unsafe.Add(a, uint32(gr)))
	if 1073741823 < Gf {
		goto gi
	}
	Gg = Gf + -1
	*(*int32)(unsafe.Add(a, uint32(gr))) = Gg
	if Gg != 0 {
		goto gi
	}
	m.Env.X_Py_Dealloc(m, gr)
	a = m.M
gi:
	aEX = m.G1
	aEY = *(*int32)(unsafe.Add(a, uint32(aEX)+uint32(_consts[98])))
	aEZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gs = Fn1217(m, ax, aEY, an, L, aEZ, 1)
	a = m.M
	if gs == 0 {
		goto dK
	}
	aE0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gs)
	a = m.M
	Gh = 0
	Gi = m.G1
	aE1 = *(*int32)(unsafe.Add(a, uint32(Gi)+uint32(_consts[1])))
	aE2 = *(*int32)(unsafe.Add(a, uint32(Gi)+uint32(_consts[98])))
	aE3 = m.Env.PyDict_SetItem(m, aE1, aE2, gs)
	a = m.M
	if !(Gh <= aE3) {
		d = gs
		e = 0
		f = an
		g = Gh
		c = L
		h = pN
		i = ax
		goto a
	}
	Gj = *(*int32)(unsafe.Add(a, uint32(gs)))
	if 1073741823 < Gj {
		goto gj
	}
	Gk = Gj + -1
	*(*int32)(unsafe.Add(a, uint32(gs))) = Gk
	if Gk != 0 {
		goto gj
	}
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
gj:
	Gl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Gl {
		goto gk
	}
	Gm = Gl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = Gm
	if Gm != 0 {
		goto gk
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
gk:
	Gn = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < Gn {
		goto gl
	}
	Go = Gn + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = Go
	if Go != 0 {
		goto gl
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
gl:
	pV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Gp = *(*int32)(unsafe.Add(a, uint32(pV)))
	if 1073741823 < Gp {
		goto gm
	}
	Gq = Gp + -1
	*(*int32)(unsafe.Add(a, uint32(pV))) = Gq
	if Gq != 0 {
		goto gm
	}
	m.Env.X_Py_Dealloc(m, pV)
	a = m.M
gm:
	Gr = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Gr
	Gs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < Gs {
		goto gn
	}
	Gt = Gs + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = Gt
	if Gt != 0 {
		goto gn
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
gn:
	eM = 1
	bL = m.Env.PyDict_New(m)
	a = m.M
	if bL == 0 {
		k = Gr
		j = b
		l = 228
		n = 0
		o = eM
		goto b
	}
	aE4 = m.G1
	aE5 = *(*int32)(unsafe.Add(a, uint32(aE4)+uint32(_consts[187])))
	aE6 = m.G10
	aE7 = m.Env.PyDict_SetItem(m, bL, aE5, aE6)
	a = m.M
	if aE7 < 0 {
		goto p
	}
	aE8 = m.G1
	aE9 = *(*int32)(unsafe.Add(a, uint32(aE8)+uint32(_consts[188])))
	aFa = m.G5
	aFb = m.Env.PyDict_SetItem(m, bL, aE9, aFa)
	a = m.M
	if aFb < 0 {
		goto p
	}
	aFc = m.G1
	aFd = *(*int32)(unsafe.Add(a, uint32(aFc)+uint32(_consts[189])))
	aFe = m.G5
	aFf = m.Env.PyDict_SetItem(m, bL, aFd, aFe)
	a = m.M
	if aFf < 0 {
		goto p
	}
	aFg = m.G1
	aFh = *(*int32)(unsafe.Add(a, uint32(aFg)+uint32(_consts[190])))
	aFi = m.G5
	aFj = m.Env.PyDict_SetItem(m, bL, aFh, aFi)
	a = m.M
	if aFj < 0 {
		goto p
	}
	aFk = m.G1
	aFl = *(*int32)(unsafe.Add(a, uint32(aFk)+uint32(_consts[191])))
	aFm = m.G5
	aFn = m.Env.PyDict_SetItem(m, bL, aFl, aFm)
	a = m.M
	if aFn < 0 {
		goto p
	}
	aFo = m.G1
	aFp = *(*int32)(unsafe.Add(a, uint32(aFo)+uint32(_consts[192])))
	aFq = m.G5
	aFr = m.Env.PyDict_SetItem(m, bL, aFp, aFq)
	a = m.M
	if aFr < 0 {
		goto p
	}
	pW = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = pW
	if pW == 0 {
		goto p
	}
	Gu = m.G1
	aFs = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[187])))
	aFt = *(*int32)(unsafe.Add(a, uint32(Gu)+uint32(_consts[183])))
	aFu = m.Env.PyDict_SetItem(m, pW, aFs, aFt)
	a = m.M
	if aFu < 0 {
		goto p
	}
	Gv = m.G1
	aFv = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aFw = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[188])))
	aFx = *(*int32)(unsafe.Add(a, uint32(Gv)+uint32(_consts[197])))
	aFy = m.Env.PyDict_SetItem(m, aFv, aFw, aFx)
	a = m.M
	if aFy < 0 {
		goto p
	}
	Gw = m.G1
	aFz = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aFA = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[189])))
	aFB = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[197])))
	aFC = m.Env.PyDict_SetItem(m, aFz, aFA, aFB)
	a = m.M
	if aFC < 0 {
		goto p
	}
	Gx = m.G1
	aFD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aFE = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[190])))
	aFF = *(*int32)(unsafe.Add(a, uint32(Gx)+uint32(_consts[197])))
	aFG = m.Env.PyDict_SetItem(m, aFD, aFE, aFF)
	a = m.M
	if aFG < 0 {
		goto p
	}
	Gy = m.G1
	aFH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aFI = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[191])))
	aFJ = *(*int32)(unsafe.Add(a, uint32(Gy)+uint32(_consts[197])))
	aFK = m.Env.PyDict_SetItem(m, aFH, aFI, aFJ)
	a = m.M
	if aFK < 0 {
		goto p
	}
	Gz = m.G1
	aFL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aFM = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[192])))
	aFN = *(*int32)(unsafe.Add(a, uint32(Gz)+uint32(_consts[197])))
	aFO = m.Env.PyDict_SetItem(m, aFL, aFM, aFN)
	a = m.M
	if aFO < 0 {
		goto p
	}
	GA = m.G1
	aFP = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aFQ = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[154])))
	aFR = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[198])))
	aFS = m.Env.PyDict_SetItem(m, aFP, aFQ, aFR)
	a = m.M
	if aFS < 0 {
		goto p
	}
	ki = m.G1
	pX = 0
	aFT = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[99])))
	aFU = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[156])))
	aFV = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[1])))
	aFW = *(*int32)(unsafe.Add(a, uint32(ki)+uint32(_consts[199])))
	dB = Fn1212(m, ki+691876, pX, aFT, pX, aFU, aFV, aFW)
	a = m.M
	if dB == pX {
		goto p
	}
	aFX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dB)+68)) = bL
	GB = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < GB {
		goto qy
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = GB + 1
qy:
	pY = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(dB)+76)) = pY
	GC = *(*int32)(unsafe.Add(a, uint32(pY)))
	if 1073741823 < GC {
		goto qz
	}
	*(*int32)(unsafe.Add(a, uint32(pY))) = GC + 1
qz:
	GD = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < GD {
		goto gp
	}
	GE = GD + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = GE
	if GE != 0 {
		goto gp
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
gp:
	pZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	GF = *(*int32)(unsafe.Add(a, uint32(pZ)))
	if 1073741823 < GF {
		goto gq
	}
	GG = GF + -1
	*(*int32)(unsafe.Add(a, uint32(pZ))) = GG
	if GG != 0 {
		goto gq
	}
	m.Env.X_Py_Dealloc(m, pZ)
	a = m.M
gq:
	p0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p0
	GH = m.G1
	aFY = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[1])))
	aFZ = *(*int32)(unsafe.Add(a, uint32(GH)+uint32(_consts[99])))
	aF0 = m.Env.PyDict_SetItem(m, aFY, aFZ, dB)
	a = m.M
	if !(p0 <= aF0) {
		c2 = 228
		c3 = dB
		c4 = p0
		goto u
	}
	GI = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < GI {
		goto gr
	}
	GJ = GI + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = GJ
	if GJ != 0 {
		goto gr
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
gr:
	p1 = 0
	aF1 = m.G1
	aF2 = *(*int32)(unsafe.Add(a, uint32(aF1)+uint32(_consts[39])))
	db = Fn1209(m, aF2)
	a = m.M
	if db == 0 {
		k = p1
		j = b
		l = 242
		n = 0
		o = eM
		goto b
	}
	aF3 = m.G9
	if db == aF3 {
		goto gs
	}
	aF4 = m.G10
	if db == aF4 {
		goto gs
	}
	aF5 = m.G5
	if db != aF5 {
		goto qA
	}
gs:
	aF6 = m.G9
	GM = base.B2i32(db == aF6)
qB:
	GN = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < GN {
		goto gt
	}
	GO = GN + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = GO
	if GO != 0 {
		goto gt
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
gt:
	if GM == 0 {
		goto qC
	}
	GP = 0
	GQ = m.G1
	aF7 = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[1])))
	aF8 = *(*int32)(unsafe.Add(a, uint32(GQ)+uint32(_consts[100])))
	aF9 = m.G28
	aGa = m.Env.PyDict_SetItem(m, aF7, aF8, aF9)
	a = m.M
	if GP <= aGa {
		goto qD
	}
	k = 0
	j = b
	l = 243
	n = GP
	o = eM
	goto b
qA:
	GK = 0
	GL = m.Env.PyObject_IsTrue(m, db)
	a = m.M
	if GK <= GL {
		GM = GL
		goto qB
	}
	f3 = b
	f4 = GK
	f5 = 0
	f6 = 242
	f7 = db
	goto O
ax:
	aHS = m.G29
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aHS
	Jw = 1
	aS = m.Env.PyTuple_FromArray(m, b+64, Jw)
	a = m.M
	if aS != 0 {
		goto qE
	}
	k = p1
	j = b
	l = 269
	n = 0
	o = Jw
	goto b
qC:
	aGr = m.G1
	aGs = *(*int32)(unsafe.Add(a, uint32(aGr)+uint32(_consts[98])))
	je = Fn1209(m, aGs)
	a = m.M
	if je != 0 {
		goto qF
	}
	k = p1
	j = b
	l = 250
	n = 0
	o = eM
	goto b
qD:
	GR = 0
	GS = m.G1
	aGb = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[1])))
	aGc = *(*int32)(unsafe.Add(a, uint32(GS)+uint32(_consts[101])))
	aGd = m.G28
	aGe = m.Env.PyDict_SetItem(m, aGb, aGc, aGd)
	a = m.M
	if !(GR <= aGe) {
		k = 0
		j = b
		l = 244
		n = GR
		o = eM
		goto b
	}
	GT = 0
	GU = m.G1
	aGf = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[1])))
	aGg = *(*int32)(unsafe.Add(a, uint32(GU)+uint32(_consts[103])))
	aGh = m.G28
	aGi = m.Env.PyDict_SetItem(m, aGf, aGg, aGh)
	a = m.M
	if !(GT <= aGi) {
		k = 0
		j = b
		l = 245
		n = GT
		o = eM
		goto b
	}
	GV = 0
	GW = m.G1
	aGj = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[1])))
	aGk = *(*int32)(unsafe.Add(a, uint32(GW)+uint32(_consts[102])))
	aGl = m.G28
	aGm = m.Env.PyDict_SetItem(m, aGj, aGk, aGl)
	a = m.M
	if !(GV <= aGm) {
		k = 0
		j = b
		l = 246
		n = GV
		o = eM
		goto b
	}
	GX = 0
	GY = m.G1
	aGn = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[1])))
	aGo = *(*int32)(unsafe.Add(a, uint32(GY)+uint32(_consts[126])))
	aGp = m.G28
	aGq = m.Env.PyDict_SetItem(m, aGn, aGo, aGp)
	a = m.M
	if GX <= aGq {
		goto ax
	}
	k = 0
	j = b
	l = 247
	n = GX
	o = eM
	goto b
qF:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = je
	GZ = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = GZ
	G2 = 250
	Ha = 0
	if GZ == 0 {
		T = b
		U = G2
		V = 0
		S = je
		W = Ha
		goto g
	}
	Hb = *(*int32)(unsafe.Add(a, uint32(je)))
	if 1073741823 < Hb {
		goto gu
	}
	Hc = Hb + -1
	*(*int32)(unsafe.Add(a, uint32(je))) = Hc
	if Hc != 0 {
		goto gu
	}
	m.Env.X_Py_Dealloc(m, je)
	a = m.M
gu:
	gt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Hd = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < Hd {
		goto qG
	}
	*(*int32)(unsafe.Add(a, uint32(gt))) = Hd + 1
qG:
	b6 = Fn1213(m, gt)
	a = m.M
	if b6 == 0 {
		T = b
		U = G2
		V = 0
		S = gt
		W = Ha
		goto g
	}
	He = *(*int32)(unsafe.Add(a, uint32(gt)))
	if 1073741823 < He {
		goto gv
	}
	Hf = He + -1
	*(*int32)(unsafe.Add(a, uint32(gt))) = Hf
	if Hf != 0 {
		goto gv
	}
	m.Env.X_Py_Dealloc(m, gt)
	a = m.M
gv:
	dc = Fn1214(m, 0, b6)
	a = m.M
	if dc == 0 {
		du = b6
		dv = 250
		dw = 0
		goto w
	}
	Hg = m.G1
	Hh = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[100])))
	Hi = 0
	aGt = *(*int32)(unsafe.Add(a, uint32(Hg)+uint32(_consts[156])))
	cm = Fn1215(m, dc, b6, Hh, Hh, Hi, aGt, Hi)
	a = m.M
	if cm == 0 {
		du = b6
		dv = 250
		dw = dc
		goto w
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if b6 == p2 {
		m8 = p2
		goto gw
	}
	Hj = 0
	aGu = m.G1
	aGv = m.Env.PyDict_SetItemString(m, cm, aGu+84701, p2)
	a = m.M
	if Hj <= aGv {
		goto qH
	}
	u = Hj
	v = b6
	w = cm
	x = 250
	y = dc
	goto d
gw:
	Hk = *(*int32)(unsafe.Add(a, uint32(m8)))
	if 1073741823 < Hk {
		goto gx
	}
	Hl = Hk + -1
	*(*int32)(unsafe.Add(a, uint32(m8))) = Hl
	if Hl != 0 {
		goto gx
	}
	m.Env.X_Py_Dealloc(m, m8)
	a = m.M
gx:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	aGx = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	aGy = m.G11
	Hm = m.G1
	Hn = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[200])))
	Ho = *(*int32)(unsafe.Add(a, uint32(Hm)+uint32(_consts[188])))
	if aGx != aGy {
		goto qI
	}
	aGz = m.Env.PyDict_SetItem(m, cm, Ho, Hn)
	a = m.M
	Hp = aGz
qJ:
	Hq = 0
	if Hq <= Hp {
		goto qK
	}
	u = Hq
	v = b6
	w = cm
	x = 251
	y = dc
	goto d
qH:
	aGw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	m8 = aGw
	goto gw
qI:
	aGA = m.Env.PyObject_SetItem(m, cm, Ho, Hn)
	a = m.M
	Hp = aGA
	goto qJ
qK:
	m9 = 0
	aGB = m.G1
	aGC = *(*int32)(unsafe.Add(a, uint32(aGB)+uint32(_consts[100])))
	p3 = Fn1217(m, dc, aGC, b6, cm, m9, m9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p3
	if p3 == m9 {
		asW = m9
		goto dP
	}
	aGD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p3)
	a = m.M
	Hr = 0
	Hs = m.G1
	aGE = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[1])))
	aGF = *(*int32)(unsafe.Add(a, uint32(Hs)+uint32(_consts[100])))
	aGG = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aGH = m.Env.PyDict_SetItem(m, aGE, aGF, aGG)
	a = m.M
	if aGH < Hr {
		asW = Hr
		goto dP
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Ht = *(*int32)(unsafe.Add(a, uint32(p4)))
	if 1073741823 < Ht {
		goto gy
	}
	Hu = Ht + -1
	*(*int32)(unsafe.Add(a, uint32(p4))) = Hu
	if Hu != 0 {
		goto gy
	}
	m.Env.X_Py_Dealloc(m, p4)
	a = m.M
gy:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	Hv = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < Hv {
		goto gz
	}
	Hw = Hv + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = Hw
	if Hw != 0 {
		goto gz
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
gz:
	Hx = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < Hx {
		goto gA
	}
	Hy = Hx + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = Hy
	if Hy != 0 {
		goto gA
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
gA:
	Hz = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < Hz {
		goto gB
	}
	HA = Hz + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = HA
	if HA != 0 {
		goto gB
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
gB:
	aGI = m.G1
	aGJ = *(*int32)(unsafe.Add(a, uint32(aGI)+uint32(_consts[98])))
	jf = Fn1209(m, aGJ)
	a = m.M
	if jf == 0 {
		Y = 253
		Z = 1
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jf
	bD = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if bD == 0 {
		du = jf
		dv = 253
		dw = 0
		goto w
	}
	HB = *(*int32)(unsafe.Add(a, uint32(jf)))
	if 1073741823 < HB {
		goto gC
	}
	HC = HB + -1
	*(*int32)(unsafe.Add(a, uint32(jf))) = HC
	if HC != 0 {
		goto gC
	}
	m.Env.X_Py_Dealloc(m, jf)
	a = m.M
gC:
	HD = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < HD {
		goto qL
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = HD + 1
qL:
	dd = Fn1213(m, bD)
	a = m.M
	if dd == 0 {
		du = bD
		dv = 253
		dw = bD
		goto w
	}
	HE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < HE {
		goto gD
	}
	HF = HE + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = HF
	if HF != 0 {
		goto gD
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
gD:
	HG = 0
	de = Fn1214(m, HG, dd)
	a = m.M
	if de == 0 {
		HH = 0
		asT = HH
		asU = HH
		asV = HG
		goto dQ
	}
	na = 0
	HI = m.G1
	HJ = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[101])))
	aGK = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[156])))
	p5 = Fn1215(m, de, dd, HJ, HJ, na, aGK, na)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p5
	if p5 == na {
		asS = na
		goto dR
	}
	if dd == bD {
		goto qM
	}
	HK = 0
	aGL = m.G1
	aGM = m.Env.PyDict_SetItemString(m, p5, aGL+84701, bD)
	a = m.M
	if aGM < HK {
		asS = HK
		goto dR
	}
qM:
	HL = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < HL {
		goto gE
	}
	HM = HL + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = HM
	if HM != 0 {
		goto gE
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
gE:
	p6 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aGN = *(*int32)(unsafe.Add(a, uint32(p6)+4))
	aGO = m.G11
	HN = m.G1
	HO = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[200])))
	HP = *(*int32)(unsafe.Add(a, uint32(HN)+uint32(_consts[190])))
	if aGN != aGO {
		goto qN
	}
	aGP = m.Env.PyDict_SetItem(m, p6, HP, HO)
	a = m.M
	HQ = aGP
qO:
	HR = 0
	if HR <= HQ {
		goto qP
	}
	bd = HR
	be = de
	bf = dd
	bg = 254
	goto n
qN:
	aGQ = m.Env.PyObject_SetItem(m, p6, HP, HO)
	a = m.M
	HQ = aGQ
	goto qO
qP:
	p7 = 0
	aGR = m.G1
	aGS = *(*int32)(unsafe.Add(a, uint32(aGR)+uint32(_consts[101])))
	aGT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gu = Fn1217(m, de, aGS, dd, aGT, p7, p7)
	a = m.M
	if gu == 0 {
		HS = 0
		wR = HS
		wS = de
		wT = p7
		wU = HS
		goto aT
	}
	aGU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gu)
	a = m.M
	HT = 0
	HU = m.G1
	aGV = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[1])))
	aGW = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[101])))
	aGX = m.Env.PyDict_SetItem(m, aGV, aGW, gu)
	a = m.M
	if !(HT <= aGX) {
		wR = 0
		wS = de
		wT = HT
		wU = gu
		goto aT
	}
	HV = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < HV {
		goto gF
	}
	HW = HV + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = HW
	if HW != 0 {
		goto gF
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
gF:
	p8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	HX = *(*int32)(unsafe.Add(a, uint32(p8)))
	if 1073741823 < HX {
		goto gG
	}
	HY = HX + -1
	*(*int32)(unsafe.Add(a, uint32(p8))) = HY
	if HY != 0 {
		goto gG
	}
	m.Env.X_Py_Dealloc(m, p8)
	a = m.M
gG:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	HZ = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < HZ {
		goto gH
	}
	H0 = HZ + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = H0
	if H0 != 0 {
		goto gH
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
gH:
	H1 = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < H1 {
		goto gI
	}
	H2 = H1 + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = H2
	if H2 != 0 {
		goto gI
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
gI:
	aGY = m.G1
	aGZ = *(*int32)(unsafe.Add(a, uint32(aGY)+uint32(_consts[98])))
	jg = Fn1209(m, aGZ)
	a = m.M
	if jg == 0 {
		Y = 256
		Z = 1
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jg
	H3 = 0
	bl = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if bl != 0 {
		goto qQ
	}
	H4 = 0
	Ig = H4
	Ih = H4
	Ii = H3
	Ij = jg
qR:
	ok = Ig
	ol = Ih
	om = Ii
	on = Ij
	oo = 0
	goto ao
qS:
	aG3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aG3 == bl {
		goto gJ
	}
	Ik = 0
	aG4 = m.G1
	aG5 = m.Env.PyDict_SetItemString(m, b7, aG4+84701, bl)
	a = m.M
	if Ik <= aG5 {
		goto gJ
	}
	ok = 0
	ol = bl
	om = Ik
	on = cO
	oo = b7
	goto ao
qQ:
	H5 = *(*int32)(unsafe.Add(a, uint32(jg)))
	if 1073741823 < H5 {
		goto gK
	}
	H6 = H5 + -1
	*(*int32)(unsafe.Add(a, uint32(jg))) = H6
	if H6 != 0 {
		goto gK
	}
	m.Env.X_Py_Dealloc(m, jg)
	a = m.M
gK:
	H7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < H7 {
		goto qT
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = H7 + 1
qT:
	H8 = Fn1213(m, bl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = H8
	if H8 != 0 {
		goto qU
	}
	Ie = H3
	If = bl
qV:
	Ig = 0
	Ih = bl
	Ii = Ie
	Ij = If
	goto qR
qU:
	H9 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < H9 {
		goto gL
	}
	Ia = H9 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Ia
	if Ia != 0 {
		goto gL
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
gL:
	Ib = 0
	aG0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	cO = Fn1214(m, Ib, aG0)
	a = m.M
	if cO == 0 {
		du = bl
		dv = 256
		dw = Ib
		goto w
	}
	Ic = m.G1
	p9 = 0
	aG1 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Id = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[103])))
	aG2 = *(*int32)(unsafe.Add(a, uint32(Ic)+uint32(_consts[156])))
	b7 = Fn1215(m, cO, aG1, Id, Id, p9, aG2, p9)
	a = m.M
	if b7 != 0 {
		goto qS
	}
	Ie = p9
	If = cO
	goto qV
gJ:
	Il = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Il {
		goto gM
	}
	Im = Il + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = Im
	if Im != 0 {
		goto gM
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
gM:
	aG6 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	aG7 = m.G11
	In = m.G1
	Io = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[200])))
	Ip = *(*int32)(unsafe.Add(a, uint32(In)+uint32(_consts[191])))
	if aG6 != aG7 {
		goto qW
	}
	aG8 = m.Env.PyDict_SetItem(m, b7, Ip, Io)
	a = m.M
	Iq = aG8
qX:
	Ir = 0
	if Ir <= Iq {
		goto qY
	}
	u = Ir
	v = 0
	w = cO
	x = 257
	y = b7
	goto d
qW:
	aG9 = m.Env.PyObject_SetItem(m, b7, Ip, Io)
	a = m.M
	Iq = aG9
	goto qX
qY:
	qa = 0
	aHa = m.G1
	aHb = *(*int32)(unsafe.Add(a, uint32(aHa)+uint32(_consts[103])))
	aHc = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gv = Fn1217(m, cO, aHb, aHc, b7, qa, qa)
	a = m.M
	if gv == 0 {
		Is = 0
		ok = Is
		ol = Is
		om = qa
		on = cO
		oo = b7
		goto ao
	}
	aHd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gv)
	a = m.M
	It = 0
	Iu = m.G1
	aHe = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[1])))
	aHf = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[103])))
	aHg = m.Env.PyDict_SetItem(m, aHe, aHf, gv)
	a = m.M
	if !(It <= aHg) {
		ok = 0
		ol = gv
		om = It
		on = cO
		oo = b7
		goto ao
	}
	Iv = *(*int32)(unsafe.Add(a, uint32(gv)))
	if 1073741823 < Iv {
		goto gN
	}
	Iw = Iv + -1
	*(*int32)(unsafe.Add(a, uint32(gv))) = Iw
	if Iw != 0 {
		goto gN
	}
	m.Env.X_Py_Dealloc(m, gv)
	a = m.M
gN:
	Ix = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < Ix {
		goto gO
	}
	Iy = Ix + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = Iy
	if Iy != 0 {
		goto gO
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
gO:
	Iz = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < Iz {
		goto gP
	}
	IA = Iz + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = IA
	if IA != 0 {
		goto gP
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
gP:
	qb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	IB = *(*int32)(unsafe.Add(a, uint32(qb)))
	if 1073741823 < IB {
		goto gQ
	}
	IC = IB + -1
	*(*int32)(unsafe.Add(a, uint32(qb))) = IC
	if IC != 0 {
		goto gQ
	}
	m.Env.X_Py_Dealloc(m, qb)
	a = m.M
gQ:
	ID = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ID
	aHh = m.G1
	aHi = *(*int32)(unsafe.Add(a, uint32(aHh)+uint32(_consts[98])))
	qc = Fn1209(m, aHi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qc
	if qc == 0 {
		ds = ID
		dt = 259
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qc
	qd = 1
	bM = m.Env.PyTuple_FromArray(m, b+64, qd)
	a = m.M
	if bM == 0 {
		Y = 259
		Z = qd
		goto h
	}
	qe = *(*int32)(unsafe.Add(a, uint32(b)+296))
	IE = *(*int32)(unsafe.Add(a, uint32(qe)))
	if 1073741823 < IE {
		goto gR
	}
	IF = IE + -1
	*(*int32)(unsafe.Add(a, uint32(qe))) = IF
	if IF != 0 {
		goto gR
	}
	m.Env.X_Py_Dealloc(m, qe)
	a = m.M
gR:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bM
	IG = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < IG {
		IH = bM
		goto qZ
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = IG + 1
	aHj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	IH = aHj
qZ:
	nb = 259
	bN = Fn1213(m, IH)
	a = m.M
	if bN == 0 {
		op = bM
		oq = nb
		goto an
	}
	qf = *(*int32)(unsafe.Add(a, uint32(b)+296))
	II = *(*int32)(unsafe.Add(a, uint32(qf)))
	if 1073741823 < II {
		goto gS
	}
	IJ = II + -1
	*(*int32)(unsafe.Add(a, uint32(qf))) = IJ
	if IJ != 0 {
		goto gS
	}
	m.Env.X_Py_Dealloc(m, qf)
	a = m.M
gS:
	nc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = nc
	qg = Fn1214(m, nc, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qg
	if qg == nc {
		cJ = nc
		cK = bM
		cL = nb
		cM = bN
		goto t
	}
	nd = 0
	IK = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[102])))
	aHk = *(*int32)(unsafe.Add(a, uint32(IK)+uint32(_consts[156])))
	b8 = Fn1215(m, qg, bN, IL, IL, nd, aHk, nd)
	a = m.M
	if b8 == nd {
		cJ = nd
		cK = bM
		cL = nb
		cM = bN
		goto t
	}
	if bN == bM {
		goto q0
	}
	IM = 0
	aHl = m.G1
	aHm = m.Env.PyDict_SetItemString(m, b8, aHl+84701, bM)
	a = m.M
	if aHm < IM {
		wM = b8
		wN = IM
		wO = bM
		wP = nb
		wQ = bN
		goto aU
	}
q0:
	IN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < IN {
		goto gT
	}
	IO = IN + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = IO
	if IO != 0 {
		goto gT
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
gT:
	aHn = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	aHo = m.G11
	IP = m.G1
	IQ = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[200])))
	IR = *(*int32)(unsafe.Add(a, uint32(IP)+uint32(_consts[189])))
	if aHn != aHo {
		goto q1
	}
	aHp = m.Env.PyDict_SetItem(m, b8, IR, IQ)
	a = m.M
	IS = aHp
q2:
	IT = 0
	if IT <= IS {
		goto q3
	}
	h6 = b
	h7 = IT
	h8 = 0
	h9 = b8
	ia = 260
	ib = bN
	goto am
q1:
	aHq = m.Env.PyObject_SetItem(m, b8, IR, IQ)
	a = m.M
	IS = aHq
	goto q2
q3:
	aHr = m.G1
	qh = 0
	aHs = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aHt = *(*int32)(unsafe.Add(a, uint32(aHr)+uint32(_consts[102])))
	gw = Fn1217(m, aHs, aHt, bN, b8, qh, qh)
	a = m.M
	if gw == 0 {
		h6 = b
		h7 = qh
		h8 = 0
		h9 = b8
		ia = 259
		ib = bN
		goto am
	}
	aHu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gw)
	a = m.M
	IU = 0
	IV = m.G1
	aHv = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[1])))
	aHw = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[102])))
	aHx = m.Env.PyDict_SetItem(m, aHv, aHw, gw)
	a = m.M
	if !(IU <= aHx) {
		u = IU
		v = b8
		w = gw
		x = 259
		y = bN
		goto d
	}
	IW = *(*int32)(unsafe.Add(a, uint32(gw)))
	if 1073741823 < IW {
		goto gU
	}
	IX = IW + -1
	*(*int32)(unsafe.Add(a, uint32(gw))) = IX
	if IX != 0 {
		goto gU
	}
	m.Env.X_Py_Dealloc(m, gw)
	a = m.M
gU:
	IY = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < IY {
		goto gV
	}
	IZ = IY + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = IZ
	if IZ != 0 {
		goto gV
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
gV:
	qi = *(*int32)(unsafe.Add(a, uint32(b)+296))
	I0 = *(*int32)(unsafe.Add(a, uint32(qi)))
	if 1073741823 < I0 {
		goto gW
	}
	I1 = I0 + -1
	*(*int32)(unsafe.Add(a, uint32(qi))) = I1
	if I1 != 0 {
		goto gW
	}
	m.Env.X_Py_Dealloc(m, qi)
	a = m.M
gW:
	I2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = I2
	I3 = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < I3 {
		goto gX
	}
	I4 = I3 + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = I4
	if I4 != 0 {
		goto gX
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
gX:
	aHy = m.G1
	aHz = *(*int32)(unsafe.Add(a, uint32(aHy)+uint32(_consts[98])))
	jh = Fn1209(m, aHz)
	a = m.M
	if jh == 0 {
		k = 0
		j = b
		l = 262
		n = I2
		o = qd
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jh
	I5 = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = I5
	I6 = 262
	I7 = 0
	if I5 == 0 {
		T = b
		U = I6
		V = 0
		S = jh
		W = I7
		goto g
	}
	I8 = *(*int32)(unsafe.Add(a, uint32(jh)))
	if 1073741823 < I8 {
		goto gY
	}
	I9 = I8 + -1
	*(*int32)(unsafe.Add(a, uint32(jh))) = I9
	if I9 != 0 {
		goto gY
	}
	m.Env.X_Py_Dealloc(m, jh)
	a = m.M
gY:
	gx = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Ja = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < Ja {
		goto q4
	}
	*(*int32)(unsafe.Add(a, uint32(gx))) = Ja + 1
q4:
	b9 = Fn1213(m, gx)
	a = m.M
	if b9 == 0 {
		T = b
		U = I6
		V = 0
		S = gx
		W = I7
		goto g
	}
	Jb = *(*int32)(unsafe.Add(a, uint32(gx)))
	if 1073741823 < Jb {
		goto gZ
	}
	Jc = Jb + -1
	*(*int32)(unsafe.Add(a, uint32(gx))) = Jc
	if Jc != 0 {
		goto gZ
	}
	m.Env.X_Py_Dealloc(m, gx)
	a = m.M
gZ:
	df = Fn1214(m, 0, b9)
	a = m.M
	if df == 0 {
		du = b9
		dv = 262
		dw = 0
		goto w
	}
	Jd = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[126])))
	Jf = 0
	aHA = *(*int32)(unsafe.Add(a, uint32(Jd)+uint32(_consts[156])))
	cn = Fn1215(m, df, b9, Je, Je, Jf, aHA, Jf)
	a = m.M
	if cn == 0 {
		du = b9
		dv = 262
		dw = df
		goto w
	}
	qj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if b9 == qj {
		ne = qj
		goto g0
	}
	Jg = 0
	aHB = m.G1
	aHC = m.Env.PyDict_SetItemString(m, cn, aHB+84701, qj)
	a = m.M
	if Jg <= aHC {
		goto q5
	}
	u = Jg
	v = b9
	w = cn
	x = 262
	y = df
	goto d
g0:
	Jh = *(*int32)(unsafe.Add(a, uint32(ne)))
	if 1073741823 < Jh {
		goto g1
	}
	Ji = Jh + -1
	*(*int32)(unsafe.Add(a, uint32(ne))) = Ji
	if Ji != 0 {
		goto g1
	}
	m.Env.X_Py_Dealloc(m, ne)
	a = m.M
g1:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	aHE = *(*int32)(unsafe.Add(a, uint32(cn)+4))
	aHF = m.G11
	aHG = m.G1
	Jj = *(*int32)(unsafe.Add(a, uint32(aHG)+uint32(_consts[187])))
	if aHE != aHF {
		goto q6
	}
	aHH = m.G9
	aHI = m.Env.PyDict_SetItem(m, cn, Jj, aHH)
	a = m.M
	Jk = aHI
q7:
	Jl = 0
	if Jl <= Jk {
		goto q8
	}
	u = Jl
	v = b9
	w = cn
	x = 263
	y = df
	goto d
q5:
	aHD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ne = aHD
	goto g0
q6:
	aHJ = m.G9
	aHK = m.Env.PyObject_SetItem(m, cn, Jj, aHJ)
	a = m.M
	Jk = aHK
	goto q7
q8:
	nf = 0
	aHL = m.G1
	aHM = *(*int32)(unsafe.Add(a, uint32(aHL)+uint32(_consts[126])))
	qk = Fn1217(m, df, aHM, b9, cn, nf, nf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qk
	if qk == nf {
		asP = nf
		goto dS
	}
	aHN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qk)
	a = m.M
	Jm = 0
	Jn = m.G1
	aHO = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[1])))
	aHP = *(*int32)(unsafe.Add(a, uint32(Jn)+uint32(_consts[126])))
	aHQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aHR = m.Env.PyDict_SetItem(m, aHO, aHP, aHQ)
	a = m.M
	if aHR < Jm {
		asP = Jm
		goto dS
	}
	ql = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Jo = *(*int32)(unsafe.Add(a, uint32(ql)))
	if 1073741823 < Jo {
		goto g2
	}
	Jp = Jo + -1
	*(*int32)(unsafe.Add(a, uint32(ql))) = Jp
	if Jp != 0 {
		goto g2
	}
	m.Env.X_Py_Dealloc(m, ql)
	a = m.M
g2:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	Jq = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < Jq {
		goto g3
	}
	Jr = Jq + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = Jr
	if Jr != 0 {
		goto g3
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
g3:
	Js = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < Js {
		goto g4
	}
	Jt = Js + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = Jt
	if Jt != 0 {
		goto g4
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
g4:
	Ju = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < Ju {
		goto ax
	}
	Jv = Ju + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = Jv
	if Jv != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	goto ax
qE:
	Jx = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Jx {
		goto q9
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = Jx + 1
q9:
	al = Fn1213(m, aS)
	a = m.M
	if al == 0 {
		Jy = 0
		h6 = b
		h7 = Jy
		h8 = Jy
		h9 = aS
		ia = 269
		ib = aS
		goto am
	}
	Jz = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < Jz {
		goto g5
	}
	JA = Jz + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = JA
	if JA != 0 {
		goto g5
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
g5:
	gy = 269
	JB = 0
	ap = m.Env.PyDict_New(m)
	a = m.M
	if ap == 0 {
		as9 = 0
		ata = aS
		atb = JB
		atc = al
		atd = gy
		goto dH
	}
	aHT = m.G1
	aHU = *(*int32)(unsafe.Add(a, uint32(aHT)+uint32(_consts[162])))
	qm = Fn1209(m, aHU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qm
	if qm == 0 {
		wM = aS
		wN = JB
		wO = al
		wP = gy
		wQ = ap
		goto aU
	}
	qn = 0
	JC = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[104])))
	aHV = *(*int32)(unsafe.Add(a, uint32(JC)+uint32(_consts[156])))
	K = Fn1215(m, qm, al, JD, JD, ap, aHV, qn)
	a = m.M
	if K == qn {
		wM = aS
		wN = qn
		wO = al
		wP = gy
		wQ = ap
		goto aU
	}
	if al == aS {
		goto ra
	}
	JE = 0
	aHW = m.G1
	aHX = m.Env.PyDict_SetItemString(m, K, aHW+84701, aS)
	a = m.M
	if !(JE <= aHX) {
		d = K
		e = 0
		f = aS
		g = JE
		c = al
		h = gy
		i = ap
		goto a
	}
ra:
	JF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < JF {
		goto g6
	}
	JG = JF + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = JG
	if JG != 0 {
		goto g6
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
g6:
	bO = m.Env.PyDict_New(m)
	a = m.M
	if bO == 0 {
		goto dT
	}
	JH = 0
	JI = m.G1
	aHY = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[187])))
	aHZ = *(*int32)(unsafe.Add(a, uint32(JI)+uint32(_consts[183])))
	aH0 = m.Env.PyDict_SetItem(m, bO, aHY, aHZ)
	a = m.M
	if aH0 < JH {
		fX = JH
		goto F
	}
	JJ = 0
	JK = m.G1
	aH1 = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[188])))
	aH2 = *(*int32)(unsafe.Add(a, uint32(JK)+uint32(_consts[136])))
	aH3 = m.Env.PyDict_SetItem(m, bO, aH1, aH2)
	a = m.M
	if aH3 < JJ {
		fX = JJ
		goto F
	}
	JL = 0
	JM = m.G1
	aH4 = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[189])))
	aH5 = *(*int32)(unsafe.Add(a, uint32(JM)+uint32(_consts[136])))
	aH6 = m.Env.PyDict_SetItem(m, bO, aH4, aH5)
	a = m.M
	if aH6 < JL {
		fX = JL
		goto F
	}
	JN = 0
	JO = m.G1
	aH7 = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[190])))
	aH8 = *(*int32)(unsafe.Add(a, uint32(JO)+uint32(_consts[136])))
	aH9 = m.Env.PyDict_SetItem(m, bO, aH7, aH8)
	a = m.M
	if aH9 < JN {
		fX = JN
		goto F
	}
	JP = 0
	JQ = m.G1
	aIa = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[191])))
	aIb = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[136])))
	aIc = m.Env.PyDict_SetItem(m, bO, aIa, aIb)
	a = m.M
	if aIc < JP {
		fX = JP
		goto F
	}
	JR = 0
	JS = m.G1
	aId = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[192])))
	aIe = *(*int32)(unsafe.Add(a, uint32(JS)+uint32(_consts[136])))
	aIf = m.Env.PyDict_SetItem(m, bO, aId, aIe)
	a = m.M
	if aIf < JR {
		fX = JR
		goto F
	}
	JT = 0
	JU = m.G1
	aIg = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[201])))
	aIh = *(*int32)(unsafe.Add(a, uint32(JU)+uint32(_consts[202])))
	aIi = m.Env.PyDict_SetItem(m, bO, aIg, aIh)
	a = m.M
	if aIi < JT {
		fX = JT
		goto F
	}
	aIj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aIk = m.G11
	aIl = m.G1
	JV = *(*int32)(unsafe.Add(a, uint32(aIl)+uint32(_consts[31])))
	if aIj != aIk {
		goto rb
	}
	aIm = m.Env.PyDict_SetItem(m, K, JV, bO)
	a = m.M
	JW = aIm
rc:
	JX = 0
	if JW < JX {
		fX = JX
		goto F
	}
	JY = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < JY {
		goto g7
	}
	JZ = JY + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = JZ
	if JZ != 0 {
		goto g7
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
g7:
	aIo = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aIp = m.G11
	aIq = m.G1
	J0 = *(*int32)(unsafe.Add(a, uint32(aIq)+uint32(_consts[187])))
	if aIo != aIp {
		goto rd
	}
	aIr = m.G10
	aIs = m.Env.PyDict_SetItem(m, K, J0, aIr)
	a = m.M
	J1 = aIs
re:
	J2 = 0
	if J2 <= J1 {
		goto rf
	}
	u = K
	v = J2
	w = al
	x = 270
	y = ap
	goto d
rb:
	aIn = m.Env.PyObject_SetItem(m, K, JV, bO)
	a = m.M
	JW = aIn
	goto rc
rd:
	aIt = m.G10
	aIu = m.Env.PyObject_SetItem(m, K, J0, aIt)
	a = m.M
	J1 = aIu
	goto re
rf:
	aIv = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aIw = m.G11
	aIx = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(aIx)+uint32(_consts[188])))
	if aIv != aIw {
		goto rg
	}
	aIy = m.G5
	aIz = m.Env.PyDict_SetItem(m, K, J3, aIy)
	a = m.M
	J4 = aIz
rh:
	J5 = 0
	if J5 <= J4 {
		goto ri
	}
	u = K
	v = J5
	w = al
	x = 271
	y = ap
	goto d
rg:
	aIA = m.G5
	aIB = m.Env.PyObject_SetItem(m, K, J3, aIA)
	a = m.M
	J4 = aIB
	goto rh
ri:
	aIC = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aID = m.G11
	aIE = m.G1
	J6 = *(*int32)(unsafe.Add(a, uint32(aIE)+uint32(_consts[189])))
	if aIC != aID {
		goto rj
	}
	aIF = m.G5
	aIG = m.Env.PyDict_SetItem(m, K, J6, aIF)
	a = m.M
	J7 = aIG
rk:
	J8 = 0
	if J8 <= J7 {
		goto rl
	}
	u = K
	v = J8
	w = al
	x = 272
	y = ap
	goto d
rj:
	aIH = m.G5
	aII = m.Env.PyObject_SetItem(m, K, J6, aIH)
	a = m.M
	J7 = aII
	goto rk
rl:
	aIJ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aIK = m.G11
	aIL = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(aIL)+uint32(_consts[190])))
	if aIJ != aIK {
		goto rm
	}
	aIM = m.G5
	aIN = m.Env.PyDict_SetItem(m, K, J9, aIM)
	a = m.M
	Ka = aIN
rn:
	Kb = 0
	if Kb <= Ka {
		goto ro
	}
	u = K
	v = Kb
	w = al
	x = 273
	y = ap
	goto d
rm:
	aIO = m.G5
	aIP = m.Env.PyObject_SetItem(m, K, J9, aIO)
	a = m.M
	Ka = aIP
	goto rn
ro:
	aIQ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aIR = m.G11
	aIS = m.G1
	Kc = *(*int32)(unsafe.Add(a, uint32(aIS)+uint32(_consts[191])))
	if aIQ != aIR {
		goto rp
	}
	aIT = m.G5
	aIU = m.Env.PyDict_SetItem(m, K, Kc, aIT)
	a = m.M
	Kd = aIU
rq:
	Ke = 0
	if Ke <= Kd {
		goto rr
	}
	u = K
	v = Ke
	w = al
	x = 274
	y = ap
	goto d
rp:
	aIV = m.G5
	aIW = m.Env.PyObject_SetItem(m, K, Kc, aIV)
	a = m.M
	Kd = aIW
	goto rq
rr:
	aIX = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aIY = m.G11
	aIZ = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(aIZ)+uint32(_consts[192])))
	if aIX != aIY {
		goto rs
	}
	aI0 = m.G5
	aI1 = m.Env.PyDict_SetItem(m, K, Kf, aI0)
	a = m.M
	Kg = aI1
rt:
	Kh = 0
	if Kh <= Kg {
		goto ru
	}
	u = K
	v = Kh
	w = al
	x = 275
	y = ap
	goto d
rs:
	aI2 = m.G5
	aI3 = m.Env.PyObject_SetItem(m, K, Kf, aI2)
	a = m.M
	Kg = aI3
	goto rt
ru:
	aI4 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aI5 = m.G11
	aI6 = m.G1
	Ki = *(*int32)(unsafe.Add(a, uint32(aI6)+uint32(_consts[201])))
	if aI4 != aI5 {
		goto rv
	}
	aI7 = m.G5
	aI8 = m.Env.PyDict_SetItem(m, K, Ki, aI7)
	a = m.M
	Kj = aI8
rw:
	qo = 0
	if qo <= Kj {
		goto rx
	}
	u = K
	v = qo
	w = al
	x = 276
	y = ap
	goto d
rv:
	aI9 = m.G5
	aJa = m.Env.PyObject_SetItem(m, K, Ki, aI9)
	a = m.M
	Kj = aJa
	goto rw
rx:
	dC = m.Env.PyDict_New(m)
	a = m.M
	if dC == 0 {
		p = K
		q = qo
		r = al
		s = 278
		t = ap
		goto c
	}
	Kk = 0
	Kl = m.G1
	aJb = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[173])))
	aJc = *(*int32)(unsafe.Add(a, uint32(Kl)+uint32(_consts[167])))
	aJd = m.Env.PyDict_SetItem(m, dC, aJb, aJc)
	a = m.M
	if aJd < Kk {
		wL = Kk
		goto aV
	}
	Km = 0
	Kn = m.G1
	aJe = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[154])))
	aJf = *(*int32)(unsafe.Add(a, uint32(Kn)+uint32(_consts[174])))
	aJg = m.Env.PyDict_SetItem(m, dC, aJe, aJf)
	a = m.M
	if aJg < Km {
		wL = Km
		goto aV
	}
	qp = 0
	kj = m.G1
	aJh = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[203])))
	aJi = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[156])))
	aJj = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[1])))
	aJk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[204])))
	qq = Fn1212(m, kj+691892, 2, aJh, qp, aJi, aJj, aJk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = qq
	if qq == qp {
		wL = qp
		goto aV
	}
	aJl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qq)
	a = m.M
	aJm = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(aJm)+76)) = dC
	kk = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < kk {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = kk + 1
	if kk == 1073741823 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(dC))) = kk
	if kk != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
br:
	aJn = *(*int32)(unsafe.Add(a, uint32(b)+292))
	gz = Fn1218(m, aJn)
	a = m.M
	if gz == 0 {
		u = K
		v = 0
		w = al
		x = 278
		y = ap
		goto d
	}
	qr = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Ko = *(*int32)(unsafe.Add(a, uint32(qr)))
	if 1073741823 < Ko {
		goto g8
	}
	Kp = Ko + -1
	*(*int32)(unsafe.Add(a, uint32(qr))) = Kp
	if Kp != 0 {
		goto g8
	}
	m.Env.X_Py_Dealloc(m, qr)
	a = m.M
g8:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	aJo = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aJp = m.G11
	aJq = m.G1
	Kq = *(*int32)(unsafe.Add(a, uint32(aJq)+uint32(_consts[177])))
	if aJo != aJp {
		goto ry
	}
	aJr = m.Env.PyDict_SetItem(m, K, Kq, gz)
	a = m.M
	Kr = aJr
rz:
	Ks = 0
	if Ks <= Kr {
		goto rA
	}
	asN = gz
	asO = Ks
	goto dU
ry:
	aJs = m.Env.PyObject_SetItem(m, K, Kq, gz)
	a = m.M
	Kr = aJs
	goto rz
rA:
	Kt = *(*int32)(unsafe.Add(a, uint32(gz)))
	if 1073741823 < Kt {
		goto g9
	}
	Ku = Kt + -1
	*(*int32)(unsafe.Add(a, uint32(gz))) = Ku
	if Ku != 0 {
		goto g9
	}
	m.Env.X_Py_Dealloc(m, gz)
	a = m.M
g9:
	eN = m.Env.PyDict_New(m)
	a = m.M
	if eN == 0 {
		goto dV
	}
	Kv = 0
	Kw = m.G1
	aJt = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[154])))
	aJu = *(*int32)(unsafe.Add(a, uint32(Kw)+uint32(_consts[178])))
	aJv = m.Env.PyDict_SetItem(m, eN, aJt, aJu)
	a = m.M
	if aJv < Kv {
		asK = Kv
		goto dX
	}
	qs = 0
	kl = m.G1
	aJw = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[205])))
	aJx = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[156])))
	aJy = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[1])))
	aJz = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[206])))
	qt = Fn1212(m, kl+691908, 2, aJw, qs, aJx, aJy, aJz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = qt
	if qt == qs {
		asK = qs
		goto dX
	}
	aJA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qt)
	a = m.M
	aJB = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(aJB)+76)) = eN
	km = *(*int32)(unsafe.Add(a, uint32(eN)))
	if 1073741823 < km {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = km + 1
	if km == 1073741823 {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(eN))) = km
	if km != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, eN)
	a = m.M
bs:
	aJC = *(*int32)(unsafe.Add(a, uint32(b)+292))
	gA = Fn1218(m, aJC)
	a = m.M
	if gA == 0 {
		goto dV
	}
	qu = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Kx = *(*int32)(unsafe.Add(a, uint32(qu)))
	if 1073741823 < Kx {
		goto ha
	}
	Ky = Kx + -1
	*(*int32)(unsafe.Add(a, uint32(qu))) = Ky
	if Ky != 0 {
		goto ha
	}
	m.Env.X_Py_Dealloc(m, qu)
	a = m.M
ha:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	aJD = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aJE = m.G11
	aJF = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(aJF)+uint32(_consts[181])))
	if aJD != aJE {
		goto rB
	}
	aJG = m.Env.PyDict_SetItem(m, K, Kz, gA)
	a = m.M
	KA = aJG
rC:
	KB = 0
	if KB <= KA {
		goto rD
	}
	asL = gA
	asM = KB
	goto dW
rB:
	aJH = m.Env.PyObject_SetItem(m, K, Kz, gA)
	a = m.M
	KA = aJH
	goto rC
rD:
	KC = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741823 < KC {
		goto hb
	}
	KD = KC + -1
	*(*int32)(unsafe.Add(a, uint32(gA))) = KD
	if KD != 0 {
		goto hb
	}
	m.Env.X_Py_Dealloc(m, gA)
	a = m.M
hb:
	aJI = m.G1
	aJJ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aJK = *(*int32)(unsafe.Add(a, uint32(aJI)+uint32(_consts[104])))
	gB = Fn1217(m, aJJ, aJK, al, K, ap, 1)
	a = m.M
	if gB == 0 {
		goto dT
	}
	aJL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gB)
	a = m.M
	KE = 0
	KF = m.G1
	aJM = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[1])))
	aJN = *(*int32)(unsafe.Add(a, uint32(KF)+uint32(_consts[104])))
	aJO = m.Env.PyDict_SetItem(m, aJM, aJN, gB)
	a = m.M
	if !(KE <= aJO) {
		d = K
		e = 0
		f = gB
		g = KE
		c = al
		h = gy
		i = ap
		goto a
	}
	KG = *(*int32)(unsafe.Add(a, uint32(gB)))
	if 1073741823 < KG {
		goto hc
	}
	KH = KG + -1
	*(*int32)(unsafe.Add(a, uint32(gB))) = KH
	if KH != 0 {
		goto hc
	}
	m.Env.X_Py_Dealloc(m, gB)
	a = m.M
hc:
	KI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < KI {
		goto hd
	}
	KJ = KI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = KJ
	if KJ != 0 {
		goto hd
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
hd:
	qv = *(*int32)(unsafe.Add(a, uint32(b)+296))
	KK = *(*int32)(unsafe.Add(a, uint32(qv)))
	if 1073741823 < KK {
		goto he
	}
	KL = KK + -1
	*(*int32)(unsafe.Add(a, uint32(qv))) = KL
	if KL != 0 {
		goto he
	}
	m.Env.X_Py_Dealloc(m, qv)
	a = m.M
he:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	KM = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < KM {
		goto hf
	}
	KN = KM + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = KN
	if KN != 0 {
		goto hf
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
hf:
	KO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < KO {
		goto hg
	}
	KP = KO + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = KP
	if KP != 0 {
		goto hg
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
hg:
	KQ = 1
	aV = m.Env.PyDict_New(m)
	a = m.M
	if aV == 0 {
		Y = 306
		Z = KQ
		goto h
	}
	KR = 0
	aJP = m.G1
	aJQ = *(*int32)(unsafe.Add(a, uint32(aJP)+uint32(_consts[187])))
	aJR = m.G10
	aJS = m.Env.PyDict_SetItem(m, aV, aJQ, aJR)
	a = m.M
	if aJS < KR {
		oi = KR
		goto ap
	}
	KS = 0
	aJT = m.G1
	aJU = *(*int32)(unsafe.Add(a, uint32(aJT)+uint32(_consts[188])))
	aJV = m.G5
	aJW = m.Env.PyDict_SetItem(m, aV, aJU, aJV)
	a = m.M
	if aJW < KS {
		oi = KS
		goto ap
	}
	KT = 0
	aJX = m.G1
	aJY = *(*int32)(unsafe.Add(a, uint32(aJX)+uint32(_consts[189])))
	aJZ = m.G5
	aJ0 = m.Env.PyDict_SetItem(m, aV, aJY, aJZ)
	a = m.M
	if aJ0 < KT {
		oi = KT
		goto ap
	}
	KU = 0
	aJ1 = m.G1
	aJ2 = *(*int32)(unsafe.Add(a, uint32(aJ1)+uint32(_consts[190])))
	aJ3 = m.G5
	aJ4 = m.Env.PyDict_SetItem(m, aV, aJ2, aJ3)
	a = m.M
	if aJ4 < KU {
		oi = KU
		goto ap
	}
	aJ5 = m.G1
	aJ6 = *(*int32)(unsafe.Add(a, uint32(aJ5)+uint32(_consts[191])))
	aJ7 = m.G5
	aJ8 = m.Env.PyDict_SetItem(m, aV, aJ6, aJ7)
	a = m.M
	if aJ8 < 0 {
		goto aq
	}
	aJ9 = m.G1
	aKa = *(*int32)(unsafe.Add(a, uint32(aJ9)+uint32(_consts[192])))
	aKb = m.G5
	aKc = m.Env.PyDict_SetItem(m, aV, aKa, aKb)
	a = m.M
	if aKc < 0 {
		goto aq
	}
	aKd = m.G1
	aKe = *(*int32)(unsafe.Add(a, uint32(aKd)+uint32(_consts[201])))
	aKf = m.G5
	aKg = m.Env.PyDict_SetItem(m, aV, aKe, aKf)
	a = m.M
	if aKg < 0 {
		goto aq
	}
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm == 0 {
		goto aq
	}
	KV = m.G1
	aKh = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[187])))
	aKi = *(*int32)(unsafe.Add(a, uint32(KV)+uint32(_consts[183])))
	aKj = m.Env.PyDict_SetItem(m, bm, aKh, aKi)
	a = m.M
	if aKj < 0 {
		goto z
	}
	KW = m.G1
	aKk = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[188])))
	aKl = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[207])))
	aKm = m.Env.PyDict_SetItem(m, bm, aKk, aKl)
	a = m.M
	if aKm < 0 {
		goto z
	}
	KX = m.G1
	aKn = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[189])))
	aKo = *(*int32)(unsafe.Add(a, uint32(KX)+uint32(_consts[207])))
	aKp = m.Env.PyDict_SetItem(m, bm, aKn, aKo)
	a = m.M
	if aKp < 0 {
		goto z
	}
	KY = m.G1
	aKq = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[190])))
	aKr = *(*int32)(unsafe.Add(a, uint32(KY)+uint32(_consts[207])))
	aKs = m.Env.PyDict_SetItem(m, bm, aKq, aKr)
	a = m.M
	if aKs < 0 {
		goto z
	}
	KZ = m.G1
	aKt = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[191])))
	aKu = *(*int32)(unsafe.Add(a, uint32(KZ)+uint32(_consts[207])))
	aKv = m.Env.PyDict_SetItem(m, bm, aKt, aKu)
	a = m.M
	if aKv < 0 {
		goto z
	}
	K0 = m.G1
	aKw = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[192])))
	aKx = *(*int32)(unsafe.Add(a, uint32(K0)+uint32(_consts[207])))
	aKy = m.Env.PyDict_SetItem(m, bm, aKw, aKx)
	a = m.M
	if aKy < 0 {
		goto z
	}
	K1 = m.G1
	aKz = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[201])))
	aKA = *(*int32)(unsafe.Add(a, uint32(K1)+uint32(_consts[202])))
	aKB = m.Env.PyDict_SetItem(m, bm, aKz, aKA)
	a = m.M
	if aKB < 0 {
		goto z
	}
	K2 = m.G1
	aKC = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[154])))
	aKD = *(*int32)(unsafe.Add(a, uint32(K2)+uint32(_consts[208])))
	aKE = m.Env.PyDict_SetItem(m, bm, aKC, aKD)
	a = m.M
	if aKE < 0 {
		goto z
	}
	kn = m.G1
	qw = 0
	aKF = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[105])))
	aKG = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[156])))
	aKH = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[1])))
	aKI = *(*int32)(unsafe.Add(a, uint32(kn)+uint32(_consts[209])))
	qx = Fn1212(m, kn+691924, qw, aKF, qw, aKG, aKH, aKI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qx
	if qx == qw {
		goto z
	}
	aKJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qx)
	a = m.M
	K3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(K3)+68)) = aV
	K4 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < K4 {
		K5 = K3
		goto rE
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = K4 + 1
	aKK = *(*int32)(unsafe.Add(a, uint32(b)+296))
	K5 = aKK
rE:
	*(*int32)(unsafe.Add(a, uint32(K5)+76)) = bm
	K6 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < K6 {
		goto rF
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = K6 + 1
rF:
	K7 = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < K7 {
		goto hh
	}
	K8 = K7 + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = K8
	if K8 != 0 {
		goto hh
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
hh:
	K9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < K9 {
		goto hi
	}
	La = K9 + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = La
	if La != 0 {
		goto hi
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
hi:
	Lb = 0
	Lc = m.G1
	aKL = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[1])))
	aKM = *(*int32)(unsafe.Add(a, uint32(Lc)+uint32(_consts[105])))
	aKN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aKO = m.Env.PyDict_SetItem(m, aKL, aKM, aKN)
	a = m.M
	if !(Lb <= aKO) {
		k = Lb
		j = b
		l = 306
		n = 0
		o = KQ
		goto b
	}
	qy = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Ld = *(*int32)(unsafe.Add(a, uint32(qy)))
	if 1073741823 < Ld {
		goto hj
	}
	Le = Ld + -1
	*(*int32)(unsafe.Add(a, uint32(qy))) = Le
	if Le != 0 {
		goto hj
	}
	m.Env.X_Py_Dealloc(m, qy)
	a = m.M
hj:
	Lf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Lf
	aKP = m.G1
	aKQ = *(*int32)(unsafe.Add(a, uint32(aKP)+uint32(_consts[39])))
	eO = Fn1209(m, aKQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eO
	Lg = 1
	if eO == 0 {
		b0 = 0
		bh = b
		b1 = Lf
		c5 = 321
		c6 = Lg
		goto v
	}
	aKR = m.G9
	if eO == aKR {
		goto hk
	}
	aKS = m.G10
	if eO == aKS {
		goto hk
	}
	aKT = m.G5
	if eO != aKT {
		goto rG
	}
hk:
	aKU = m.G9
	Lj = base.B2i32(eO != aKU)
	ng = eO
rH:
	Lk = *(*int32)(unsafe.Add(a, uint32(ng)))
	if 1073741823 < Lk {
		goto hl
	}
	Ll = Lk + -1
	*(*int32)(unsafe.Add(a, uint32(ng))) = Ll
	if Ll != 0 {
		goto hl
	}
	m.Env.X_Py_Dealloc(m, ng)
	a = m.M
hl:
	qz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qz
	if Lj != 0 {
		goto rI
	}
	ji = 1
	Lm = m.G1
	aKW = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[1])))
	aKX = *(*int32)(unsafe.Add(a, uint32(Lm)+uint32(_consts[106])))
	aKY = m.G29
	aKZ = m.Env.PyDict_SetItem(m, aKW, aKX, aKY)
	a = m.M
	if 0 <= aKZ {
		goto rJ
	}
	k = qz
	j = b
	l = 322
	n = 0
	o = ji
	goto b
rG:
	Lh = 0
	Li = m.Env.PyObject_IsTrue(m, eO)
	a = m.M
	if !(Lh <= Li) {
		k = Lh
		j = b
		l = 321
		n = 0
		o = 1
		goto b
	}
	aKV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Lj = base.B2i32(Li == 0)
	ng = aKV
	goto rH
ay:
	aM5 = m.G35
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM5
	nk = 1
	bn = m.Env.PyTuple_FromArray(m, b+64, nk)
	a = m.M
	if bn != 0 {
		goto rK
	}
	k = qz
	j = b
	l = 352
	n = 0
	o = nk
	goto b
rI:
	aLk = m.G1
	aLl = *(*int32)(unsafe.Add(a, uint32(aLk)+uint32(_consts[104])))
	qA = Fn1209(m, aLl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qA
	if qA != 0 {
		goto rL
	}
	Lx = 0
	b0 = Lx
	bh = b
	b1 = Lx
	c5 = 330
	c6 = Lg
	goto v
rJ:
	Ln = 0
	Lo = m.G1
	aK0 = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[1])))
	aK1 = *(*int32)(unsafe.Add(a, uint32(Lo)+uint32(_consts[107])))
	aK2 = m.G29
	aK3 = m.Env.PyDict_SetItem(m, aK0, aK1, aK2)
	a = m.M
	if !(Ln <= aK3) {
		k = 0
		j = b
		l = 323
		n = Ln
		o = ji
		goto b
	}
	Lp = 0
	Lq = m.G1
	aK4 = *(*int32)(unsafe.Add(a, uint32(Lq)+uint32(_consts[1])))
	aK5 = *(*int32)(unsafe.Add(a, uint32(Lq)+uint32(_consts[109])))
	aK6 = m.G29
	aK7 = m.Env.PyDict_SetItem(m, aK4, aK5, aK6)
	a = m.M
	if !(Lp <= aK7) {
		k = 0
		j = b
		l = 324
		n = Lp
		o = ji
		goto b
	}
	Lr = 0
	Ls = m.G1
	aK8 = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[1])))
	aK9 = *(*int32)(unsafe.Add(a, uint32(Ls)+uint32(_consts[108])))
	aLa = m.G29
	aLb = m.Env.PyDict_SetItem(m, aK8, aK9, aLa)
	a = m.M
	if !(Lr <= aLb) {
		k = 0
		j = b
		l = 325
		n = Lr
		o = ji
		goto b
	}
	Lt = 0
	Lu = m.G1
	aLc = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[1])))
	aLd = *(*int32)(unsafe.Add(a, uint32(Lu)+uint32(_consts[127])))
	aLe = m.G29
	aLf = m.Env.PyDict_SetItem(m, aLc, aLd, aLe)
	a = m.M
	if !(Lt <= aLf) {
		k = 0
		j = b
		l = 326
		n = Lt
		o = ji
		goto b
	}
	Lv = 0
	Lw = m.G1
	aLg = *(*int32)(unsafe.Add(a, uint32(Lw)+uint32(_consts[1])))
	aLh = *(*int32)(unsafe.Add(a, uint32(Lw)+uint32(_consts[110])))
	aLi = m.G29
	aLj = m.Env.PyDict_SetItem(m, aLg, aLh, aLi)
	a = m.M
	if Lv <= aLj {
		goto ay
	}
	k = 0
	j = b
	l = 327
	n = Lv
	o = ji
	goto b
rL:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qA
	qB = 1
	co = m.Env.PyTuple_FromArray(m, b+64, qB)
	a = m.M
	if co == 0 {
		Y = 330
		Z = qB
		goto h
	}
	qC = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Ly = *(*int32)(unsafe.Add(a, uint32(qC)))
	if 1073741823 < Ly {
		goto hm
	}
	Lz = Ly + -1
	*(*int32)(unsafe.Add(a, uint32(qC))) = Lz
	if Lz != 0 {
		goto hm
	}
	m.Env.X_Py_Dealloc(m, qC)
	a = m.M
hm:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = co
	LA = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < LA {
		LB = co
		goto rM
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = LA + 1
	aLm = *(*int32)(unsafe.Add(a, uint32(b)+296))
	LB = aLm
rM:
	cp = Fn1213(m, LB)
	a = m.M
	if cp == 0 {
		c2 = 330
		c3 = co
		c4 = 0
		goto u
	}
	qD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	LC = *(*int32)(unsafe.Add(a, uint32(qD)))
	if 1073741823 < LC {
		goto hn
	}
	LD = LC + -1
	*(*int32)(unsafe.Add(a, uint32(qD))) = LD
	if LD != 0 {
		goto hn
	}
	m.Env.X_Py_Dealloc(m, qD)
	a = m.M
hn:
	qE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qE
	qF = Fn1214(m, qE, cp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qF
	if qF == qE {
		goto dZ
	}
	LE = m.G1
	LF = *(*int32)(unsafe.Add(a, uint32(LE)+uint32(_consts[106])))
	qG = 0
	aLn = *(*int32)(unsafe.Add(a, uint32(LE)+uint32(_consts[156])))
	ca = Fn1215(m, qF, cp, LF, LF, qG, aLn, qG)
	a = m.M
	if ca == qG {
		goto dZ
	}
	if cp == co {
		goto rN
	}
	aLo = m.G1
	aLp = m.Env.PyDict_SetItemString(m, ca, aLo+84701, co)
	a = m.M
	if aLp < 0 {
		asI = ca
		goto dY
	}
rN:
	LG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < LG {
		goto ho
	}
	LH = LG + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = LH
	if LH != 0 {
		goto ho
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
ho:
	aLq = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	aLr = m.G11
	LI = m.G1
	LJ = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[200])))
	LK = *(*int32)(unsafe.Add(a, uint32(LI)+uint32(_consts[188])))
	if aLq != aLr {
		goto rO
	}
	aLs = m.Env.PyDict_SetItem(m, ca, LK, LJ)
	a = m.M
	LL = aLs
rP:
	LM = 0
	if LM <= LL {
		goto rQ
	}
	bd = ca
	be = LM
	bf = cp
	bg = 331
	goto n
rO:
	aLt = m.Env.PyObject_SetItem(m, ca, LK, LJ)
	a = m.M
	LL = aLt
	goto rP
rQ:
	aLu = m.G1
	aLv = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aLw = *(*int32)(unsafe.Add(a, uint32(aLu)+uint32(_consts[106])))
	LN = 0
	gC = Fn1217(m, aLv, aLw, cp, ca, LN, LN)
	a = m.M
	if gC == 0 {
		LO = 0
		p = ca
		q = LO
		r = cp
		s = 330
		t = LO
		goto c
	}
	aLx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gC)
	a = m.M
	LP = m.G1
	aLy = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[1])))
	aLz = *(*int32)(unsafe.Add(a, uint32(LP)+uint32(_consts[106])))
	aLA = m.Env.PyDict_SetItem(m, aLy, aLz, gC)
	a = m.M
	if !(0 <= aLA) {
		p = ca
		q = 0
		r = cp
		s = 330
		t = gC
		goto c
	}
	LQ = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < LQ {
		goto hp
	}
	LR = LQ + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = LR
	if LR != 0 {
		goto hp
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
hp:
	LS = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < LS {
		goto hq
	}
	LT = LS + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = LT
	if LT != 0 {
		goto hq
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
hq:
	qH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	LU = *(*int32)(unsafe.Add(a, uint32(qH)))
	if 1073741823 < LU {
		goto hr
	}
	LV = LU + -1
	*(*int32)(unsafe.Add(a, uint32(qH))) = LV
	if LV != 0 {
		goto hr
	}
	m.Env.X_Py_Dealloc(m, qH)
	a = m.M
hr:
	LW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = LW
	LX = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < LX {
		goto hs
	}
	LY = LX + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = LY
	if LY != 0 {
		goto hs
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
hs:
	aLB = m.G1
	aLC = *(*int32)(unsafe.Add(a, uint32(aLB)+uint32(_consts[104])))
	jj = Fn1209(m, aLC)
	a = m.M
	if jj == 0 {
		k = 0
		j = b
		l = 333
		n = LW
		o = qB
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jj
	LZ = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = LZ
	if LZ == 0 {
		asE = jj
		goto d1
	}
	L0 = *(*int32)(unsafe.Add(a, uint32(jj)))
	if 1073741823 < L0 {
		goto ht
	}
	L3 = L0 + -1
	*(*int32)(unsafe.Add(a, uint32(jj))) = L3
	if L3 != 0 {
		goto ht
	}
	m.Env.X_Py_Dealloc(m, jj)
	a = m.M
ht:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	L4 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < L4 {
		goto rR
	}
	*(*int32)(unsafe.Add(a, uint32(gD))) = L4 + 1
rR:
	cq = Fn1213(m, gD)
	a = m.M
	if cq == 0 {
		asE = gD
		goto d1
	}
	L6 = *(*int32)(unsafe.Add(a, uint32(gD)))
	if 1073741823 < L6 {
		goto hu
	}
	Ma = L6 + -1
	*(*int32)(unsafe.Add(a, uint32(gD))) = Ma
	if Ma != 0 {
		goto hu
	}
	m.Env.X_Py_Dealloc(m, gD)
	a = m.M
hu:
	Mb = 0
	dD = Fn1214(m, Mb, cq)
	a = m.M
	if dD == 0 {
		cj = Mb
		ck = cq
		cl = 333
		goto r
	}
	Mc = m.G1
	Md = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[107])))
	Me = 0
	aLD = *(*int32)(unsafe.Add(a, uint32(Mc)+uint32(_consts[156])))
	cP = Fn1215(m, dD, cq, Md, Md, Me, aLD, Me)
	a = m.M
	if cP == 0 {
		asF = cq
		asG = dD
		goto d0
	}
	qI = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cq == qI {
		nh = qI
		goto rS
	}
	aLE = m.G1
	aLF = m.Env.PyDict_SetItemString(m, cP, aLE+84701, qI)
	a = m.M
	if aLF < 0 {
		goto aW
	}
	aLG = *(*int32)(unsafe.Add(a, uint32(b)+296))
	nh = aLG
rS:
	Mf = *(*int32)(unsafe.Add(a, uint32(nh)))
	if 1073741823 < Mf {
		goto hv
	}
	Mg = Mf + -1
	*(*int32)(unsafe.Add(a, uint32(nh))) = Mg
	if Mg != 0 {
		goto hv
	}
	m.Env.X_Py_Dealloc(m, nh)
	a = m.M
hv:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	aLH = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	aLI = m.G11
	Mh = m.G1
	Mi = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[200])))
	Mj = *(*int32)(unsafe.Add(a, uint32(Mh)+uint32(_consts[190])))
	if aLH != aLI {
		goto rT
	}
	aLJ = m.Env.PyDict_SetItem(m, cP, Mj, Mi)
	a = m.M
	Mk = aLJ
rU:
	Ml = 0
	if Ml <= Mk {
		goto rV
	}
	u = cq
	v = Ml
	w = dD
	x = 334
	y = cP
	goto d
rT:
	aLK = m.Env.PyObject_SetItem(m, cP, Mj, Mi)
	a = m.M
	Mk = aLK
	goto rU
rV:
	aLL = m.G1
	aLM = *(*int32)(unsafe.Add(a, uint32(aLL)+uint32(_consts[107])))
	qJ = 0
	qK = Fn1217(m, dD, aLM, cq, cP, qJ, qJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qK
	if qK == qJ {
		goto aW
	}
	aLN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, qK)
	a = m.M
	Mm = m.G1
	aLO = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[1])))
	aLP = *(*int32)(unsafe.Add(a, uint32(Mm)+uint32(_consts[107])))
	aLQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aLR = m.Env.PyDict_SetItem(m, aLO, aLP, aLQ)
	a = m.M
	if aLR < 0 {
		goto aW
	}
	qL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Mn = *(*int32)(unsafe.Add(a, uint32(qL)))
	if 1073741823 < Mn {
		goto hw
	}
	Mo = Mn + -1
	*(*int32)(unsafe.Add(a, uint32(qL))) = Mo
	if Mo != 0 {
		goto hw
	}
	m.Env.X_Py_Dealloc(m, qL)
	a = m.M
hw:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	Mp = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < Mp {
		goto hx
	}
	Mq = Mp + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = Mq
	if Mq != 0 {
		goto hx
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
hx:
	Mr = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < Mr {
		goto hy
	}
	Ms = Mr + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = Ms
	if Ms != 0 {
		goto hy
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
hy:
	Mt = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < Mt {
		goto hz
	}
	Mu = Mt + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = Mu
	if Mu != 0 {
		goto hz
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
hz:
	aLS = m.G1
	aLT = *(*int32)(unsafe.Add(a, uint32(aLS)+uint32(_consts[104])))
	jk = Fn1209(m, aLT)
	a = m.M
	if jk == 0 {
		Y = 336
		Z = 1
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jk
	aW = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if aW == 0 {
		cj = 0
		ck = jk
		cl = 336
		goto r
	}
	Mv = *(*int32)(unsafe.Add(a, uint32(jk)))
	if 1073741823 < Mv {
		goto hA
	}
	Mw = Mv + -1
	*(*int32)(unsafe.Add(a, uint32(jk))) = Mw
	if Mw != 0 {
		goto hA
	}
	m.Env.X_Py_Dealloc(m, jk)
	a = m.M
hA:
	Mx = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < Mx {
		goto rW
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = Mx + 1
rW:
	ni = 336
	bP = Fn1213(m, aW)
	a = m.M
	if bP == 0 {
		bd = aW
		be = 0
		bf = aW
		bg = ni
		goto n
	}
	My = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < My {
		goto hB
	}
	Mz = My + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = Mz
	if Mz != 0 {
		goto hB
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
hB:
	MA = 0
	cQ = Fn1214(m, MA, bP)
	a = m.M
	if cQ == MA {
		mG = aW
		mH = ni
		mI = bP
		goto W
	}
	MB = m.G1
	MC = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[109])))
	qM = 0
	aLU = *(*int32)(unsafe.Add(a, uint32(MB)+uint32(_consts[156])))
	qN = Fn1215(m, cQ, bP, MC, MC, qM, aLU, qM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qN
	if qN == qM {
		h1 = cQ
		h2 = aW
		h3 = ni
		h4 = bP
		goto K
	}
	if bP == aW {
		goto rX
	}
	aLV = m.G1
	aLW = m.Env.PyDict_SetItemString(m, qN, aLV+84701, aW)
	a = m.M
	if aLW < 0 {
		h1 = cQ
		h2 = aW
		h3 = ni
		h4 = bP
		goto K
	}
rX:
	MD = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < MD {
		goto hC
	}
	ME = MD + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = ME
	if ME != 0 {
		goto hC
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
hC:
	qO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aLX = *(*int32)(unsafe.Add(a, uint32(qO)+4))
	aLY = m.G11
	MF = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(MF)+uint32(_consts[200])))
	MH = *(*int32)(unsafe.Add(a, uint32(MF)+uint32(_consts[191])))
	if aLX != aLY {
		goto rY
	}
	aLZ = m.Env.PyDict_SetItem(m, qO, MH, MG)
	a = m.M
	MI = aLZ
rZ:
	MJ = 0
	if MJ <= MI {
		goto r0
	}
	ex = MJ
	ey = cQ
	ez = 337
	eA = bP
	goto y
rY:
	aL0 = m.Env.PyObject_SetItem(m, qO, MH, MG)
	a = m.M
	MI = aL0
	goto rZ
r0:
	qP = 0
	aL1 = m.G1
	aL2 = *(*int32)(unsafe.Add(a, uint32(aL1)+uint32(_consts[109])))
	aL3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gE = Fn1217(m, cQ, aL2, bP, aL3, qP, qP)
	a = m.M
	if gE == 0 {
		ex = qP
		ey = cQ
		ez = 336
		eA = bP
		goto y
	}
	aL4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gE)
	a = m.M
	MK = 0
	ML = m.G1
	aL5 = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[1])))
	aL6 = *(*int32)(unsafe.Add(a, uint32(ML)+uint32(_consts[109])))
	aL7 = m.Env.PyDict_SetItem(m, aL5, aL6, gE)
	a = m.M
	if !(MK <= aL7) {
		u = cQ
		v = MK
		w = gE
		x = 336
		y = bP
		goto d
	}
	MM = *(*int32)(unsafe.Add(a, uint32(gE)))
	if 1073741823 < MM {
		goto hD
	}
	MN = MM + -1
	*(*int32)(unsafe.Add(a, uint32(gE))) = MN
	if MN != 0 {
		goto hD
	}
	m.Env.X_Py_Dealloc(m, gE)
	a = m.M
hD:
	qQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	MO = *(*int32)(unsafe.Add(a, uint32(qQ)))
	if 1073741823 < MO {
		goto hE
	}
	MP = MO + -1
	*(*int32)(unsafe.Add(a, uint32(qQ))) = MP
	if MP != 0 {
		goto hE
	}
	m.Env.X_Py_Dealloc(m, qQ)
	a = m.M
hE:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	MQ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < MQ {
		goto hF
	}
	MR = MQ + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = MR
	if MR != 0 {
		goto hF
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
hF:
	MS = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < MS {
		goto hG
	}
	MT = MS + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = MT
	if MT != 0 {
		goto hG
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
hG:
	aL8 = m.G1
	aL9 = *(*int32)(unsafe.Add(a, uint32(aL8)+uint32(_consts[104])))
	jl = Fn1209(m, aL9)
	a = m.M
	if jl == 0 {
		Y = 339
		Z = 1
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jl
	aX = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if aX == 0 {
		c2 = 339
		c3 = jl
		c4 = 0
		goto u
	}
	MU = *(*int32)(unsafe.Add(a, uint32(jl)))
	if 1073741823 < MU {
		goto hH
	}
	MV = MU + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = MV
	if MV != 0 {
		goto hH
	}
	m.Env.X_Py_Dealloc(m, jl)
	a = m.M
hH:
	MW = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < MW {
		goto r1
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = MW + 1
r1:
	MX = Fn1213(m, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = MX
	qR = 339
	if MX == 0 {
		qS = 0
		B = qS
		C = qS
		D = qS
		E = aX
		F = qR
		G = aX
		goto e
	}
	MY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < MY {
		goto hI
	}
	MZ = MY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = MZ
	if MZ != 0 {
		goto hI
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
hI:
	aMa = *(*int32)(unsafe.Add(a, uint32(b)+296))
	dg = Fn1214(m, 0, aMa)
	a = m.M
	if dg == 0 {
		cj = 0
		ck = aX
		cl = qR
		goto r
	}
	M0 = m.G1
	aMb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	M1 = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[108])))
	M2 = 0
	aMc = *(*int32)(unsafe.Add(a, uint32(M0)+uint32(_consts[156])))
	cr = Fn1215(m, dg, aMb, M1, M1, M2, aMc, M2)
	a = m.M
	if cr == 0 {
		ex = 0
		ey = aX
		ez = qR
		eA = dg
		goto y
	}
	aMd = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aMd == aX {
		goto r2
	}
	M3 = 0
	aMe = m.G1
	aMf = m.Env.PyDict_SetItemString(m, cr, aMe+84701, aX)
	a = m.M
	if !(M3 <= aMf) {
		u = aX
		v = M3
		w = cr
		x = 339
		y = dg
		goto d
	}
r2:
	M4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < M4 {
		goto hJ
	}
	M5 = M4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = M5
	if M5 != 0 {
		goto hJ
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
hJ:
	aMg = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	aMh = m.G11
	M6 = m.G1
	M7 = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[200])))
	M8 = *(*int32)(unsafe.Add(a, uint32(M6)+uint32(_consts[189])))
	if aMg != aMh {
		goto r3
	}
	aMi = m.Env.PyDict_SetItem(m, cr, M8, M7)
	a = m.M
	M9 = aMi
r4:
	Na = 0
	if Na <= M9 {
		goto r5
	}
	u = Na
	v = 0
	w = cr
	x = 340
	y = dg
	goto d
r3:
	aMj = m.Env.PyObject_SetItem(m, cr, M8, M7)
	a = m.M
	M9 = aMj
	goto r4
r5:
	aMk = m.G1
	aMl = *(*int32)(unsafe.Add(a, uint32(aMk)+uint32(_consts[108])))
	aMm = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Nb = 0
	gF = Fn1217(m, dg, aMl, aMm, cr, Nb, Nb)
	a = m.M
	if gF == 0 {
		asC = 0
		goto d2
	}
	aMn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gF)
	a = m.M
	Nc = m.G1
	aMo = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[1])))
	aMp = *(*int32)(unsafe.Add(a, uint32(Nc)+uint32(_consts[108])))
	aMq = m.Env.PyDict_SetItem(m, aMo, aMp, gF)
	a = m.M
	if !(0 <= aMq) {
		asC = gF
		goto d2
	}
	Nd = *(*int32)(unsafe.Add(a, uint32(gF)))
	if 1073741823 < Nd {
		goto hK
	}
	Ne = Nd + -1
	*(*int32)(unsafe.Add(a, uint32(gF))) = Ne
	if Ne != 0 {
		goto hK
	}
	m.Env.X_Py_Dealloc(m, gF)
	a = m.M
hK:
	Nf = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < Nf {
		goto hL
	}
	Ng = Nf + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = Ng
	if Ng != 0 {
		goto hL
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
hL:
	Nh = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < Nh {
		goto hM
	}
	Ni = Nh + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = Ni
	if Ni != 0 {
		goto hM
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
hM:
	qT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Nj = *(*int32)(unsafe.Add(a, uint32(qT)))
	if 1073741823 < Nj {
		goto hN
	}
	Nk = Nj + -1
	*(*int32)(unsafe.Add(a, uint32(qT))) = Nk
	if Nk != 0 {
		goto hN
	}
	m.Env.X_Py_Dealloc(m, qT)
	a = m.M
hN:
	Nl = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Nl
	aMr = m.G1
	aMs = *(*int32)(unsafe.Add(a, uint32(aMr)+uint32(_consts[104])))
	qU = Fn1209(m, aMs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qU
	if qU == 0 {
		ds = Nl
		dt = 342
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qU
	qV = 1
	cs = m.Env.PyTuple_FromArray(m, b+64, qV)
	a = m.M
	if cs == 0 {
		Y = 342
		Z = qV
		goto h
	}
	qW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Nm = *(*int32)(unsafe.Add(a, uint32(qW)))
	if 1073741823 < Nm {
		goto hO
	}
	Nn = Nm + -1
	*(*int32)(unsafe.Add(a, uint32(qW))) = Nn
	if Nn != 0 {
		goto hO
	}
	m.Env.X_Py_Dealloc(m, qW)
	a = m.M
hO:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cs
	No = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < No {
		Np = cs
		goto r6
	}
	*(*int32)(unsafe.Add(a, uint32(cs))) = No + 1
	aMt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Np = aMt
r6:
	ct = Fn1213(m, Np)
	a = m.M
	if ct == 0 {
		c2 = 342
		c3 = cs
		c4 = 0
		goto u
	}
	qX = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Nq = *(*int32)(unsafe.Add(a, uint32(qX)))
	if 1073741823 < Nq {
		goto hP
	}
	Nr = Nq + -1
	*(*int32)(unsafe.Add(a, uint32(qX))) = Nr
	if Nr != 0 {
		goto hP
	}
	m.Env.X_Py_Dealloc(m, qX)
	a = m.M
hP:
	qY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qY
	qZ = Fn1214(m, qY, ct)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = qZ
	if qZ == qY {
		goto d4
	}
	Ns = m.G1
	Nt = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[127])))
	q0 = 0
	aMu = *(*int32)(unsafe.Add(a, uint32(Ns)+uint32(_consts[156])))
	cb = Fn1215(m, qZ, ct, Nt, Nt, q0, aMu, q0)
	a = m.M
	if cb == q0 {
		goto d4
	}
	if ct == cs {
		goto r7
	}
	aMv = m.G1
	aMw = m.Env.PyDict_SetItemString(m, cb, aMv+84701, cs)
	a = m.M
	if aMw < 0 {
		asB = cb
		goto d3
	}
r7:
	Nu = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < Nu {
		goto hQ
	}
	Nv = Nu + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = Nv
	if Nv != 0 {
		goto hQ
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
hQ:
	aMx = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	aMy = m.G11
	aMz = m.G1
	Nw = *(*int32)(unsafe.Add(a, uint32(aMz)+uint32(_consts[187])))
	if aMx != aMy {
		goto r8
	}
	aMA = m.G9
	aMB = m.Env.PyDict_SetItem(m, cb, Nw, aMA)
	a = m.M
	Nx = aMB
r9:
	Ny = 0
	if Ny <= Nx {
		goto sa
	}
	bd = cb
	be = Ny
	bf = ct
	bg = 343
	goto n
r8:
	aMC = m.G9
	aMD = m.Env.PyObject_SetItem(m, cb, Nw, aMC)
	a = m.M
	Nx = aMD
	goto r9
sa:
	aME = m.G1
	aMF = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aMG = *(*int32)(unsafe.Add(a, uint32(aME)+uint32(_consts[127])))
	Nz = 0
	gG = Fn1217(m, aMF, aMG, ct, cb, Nz, Nz)
	a = m.M
	if gG == 0 {
		NA = 0
		p = cb
		q = NA
		r = ct
		s = 342
		t = NA
		goto c
	}
	aMH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gG)
	a = m.M
	NB = m.G1
	aMI = *(*int32)(unsafe.Add(a, uint32(NB)+uint32(_consts[1])))
	aMJ = *(*int32)(unsafe.Add(a, uint32(NB)+uint32(_consts[127])))
	aMK = m.Env.PyDict_SetItem(m, aMI, aMJ, gG)
	a = m.M
	if !(0 <= aMK) {
		p = cb
		q = 0
		r = ct
		s = 342
		t = gG
		goto c
	}
	NC = *(*int32)(unsafe.Add(a, uint32(gG)))
	if 1073741823 < NC {
		goto hR
	}
	ND = NC + -1
	*(*int32)(unsafe.Add(a, uint32(gG))) = ND
	if ND != 0 {
		goto hR
	}
	m.Env.X_Py_Dealloc(m, gG)
	a = m.M
hR:
	NE = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < NE {
		goto hS
	}
	NF = NE + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = NF
	if NF != 0 {
		goto hS
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
hS:
	q1 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	NG = *(*int32)(unsafe.Add(a, uint32(q1)))
	if 1073741823 < NG {
		goto hT
	}
	NH = NG + -1
	*(*int32)(unsafe.Add(a, uint32(q1))) = NH
	if NH != 0 {
		goto hT
	}
	m.Env.X_Py_Dealloc(m, q1)
	a = m.M
hT:
	NI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = NI
	NJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < NJ {
		goto hU
	}
	NK = NJ + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = NK
	if NK != 0 {
		goto hU
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
hU:
	aML = m.G1
	aMM = *(*int32)(unsafe.Add(a, uint32(aML)+uint32(_consts[104])))
	jm = Fn1209(m, aMM)
	a = m.M
	if jm == 0 {
		k = 0
		j = b
		l = 345
		n = NI
		o = qV
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jm
	NL = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = NL
	if NL == 0 {
		asx = jm
		goto d6
	}
	NM = *(*int32)(unsafe.Add(a, uint32(jm)))
	if 1073741823 < NM {
		goto hV
	}
	NN = NM + -1
	*(*int32)(unsafe.Add(a, uint32(jm))) = NN
	if NN != 0 {
		goto hV
	}
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
hV:
	gH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	NO = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < NO {
		goto sb
	}
	*(*int32)(unsafe.Add(a, uint32(gH))) = NO + 1
sb:
	cu = Fn1213(m, gH)
	a = m.M
	if cu == 0 {
		asx = gH
		goto d6
	}
	NP = *(*int32)(unsafe.Add(a, uint32(gH)))
	if 1073741823 < NP {
		goto hW
	}
	NQ = NP + -1
	*(*int32)(unsafe.Add(a, uint32(gH))) = NQ
	if NQ != 0 {
		goto hW
	}
	m.Env.X_Py_Dealloc(m, gH)
	a = m.M
hW:
	NR = 0
	dE = Fn1214(m, NR, cu)
	a = m.M
	if dE == 0 {
		cj = NR
		ck = cu
		cl = 345
		goto r
	}
	NS = m.G1
	NT = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[110])))
	NU = 0
	aMN = *(*int32)(unsafe.Add(a, uint32(NS)+uint32(_consts[156])))
	cR = Fn1215(m, dE, cu, NT, NT, NU, aMN, NU)
	a = m.M
	if cR == 0 {
		asy = cu
		asz = dE
		goto d5
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cu == q2 {
		nj = q2
		goto sc
	}
	aMO = m.G1
	aMP = m.Env.PyDict_SetItemString(m, cR, aMO+84701, q2)
	a = m.M
	if aMP < 0 {
		goto aX
	}
	aMQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	nj = aMQ
sc:
	NV = *(*int32)(unsafe.Add(a, uint32(nj)))
	if 1073741823 < NV {
		goto hX
	}
	NW = NV + -1
	*(*int32)(unsafe.Add(a, uint32(nj))) = NW
	if NW != 0 {
		goto hX
	}
	m.Env.X_Py_Dealloc(m, nj)
	a = m.M
hX:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	aMR = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	aMS = m.G11
	aMT = m.G1
	NX = *(*int32)(unsafe.Add(a, uint32(aMT)+uint32(_consts[201])))
	if aMR != aMS {
		goto sd
	}
	aMU = m.G10
	aMV = m.Env.PyDict_SetItem(m, cR, NX, aMU)
	a = m.M
	NY = aMV
se:
	NZ = 0
	if NZ <= NY {
		goto sf
	}
	u = cu
	v = NZ
	w = dE
	x = 346
	y = cR
	goto d
sd:
	aMW = m.G10
	aMX = m.Env.PyObject_SetItem(m, cR, NX, aMW)
	a = m.M
	NY = aMX
	goto se
sf:
	aMY = m.G1
	aMZ = *(*int32)(unsafe.Add(a, uint32(aMY)+uint32(_consts[110])))
	q3 = 0
	q4 = Fn1217(m, dE, aMZ, cu, cR, q3, q3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = q4
	if q4 == q3 {
		goto aX
	}
	aM0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, q4)
	a = m.M
	N0 = m.G1
	aM1 = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[1])))
	aM2 = *(*int32)(unsafe.Add(a, uint32(N0)+uint32(_consts[110])))
	aM3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aM4 = m.Env.PyDict_SetItem(m, aM1, aM2, aM3)
	a = m.M
	if aM4 < 0 {
		goto aX
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	N1 = *(*int32)(unsafe.Add(a, uint32(q5)))
	if 1073741823 < N1 {
		goto hY
	}
	N2 = N1 + -1
	*(*int32)(unsafe.Add(a, uint32(q5))) = N2
	if N2 != 0 {
		goto hY
	}
	m.Env.X_Py_Dealloc(m, q5)
	a = m.M
hY:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	N3 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < N3 {
		goto hZ
	}
	N4 = N3 + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = N4
	if N4 != 0 {
		goto hZ
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
hZ:
	N5 = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < N5 {
		goto h0
	}
	N6 = N5 + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = N6
	if N6 != 0 {
		goto h0
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
h0:
	N7 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < N7 {
		goto ay
	}
	N8 = N7 + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = N8
	if N8 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	goto ay
rK:
	N9 = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < N9 {
		goto sg
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = N9 + 1
sg:
	am = Fn1213(m, bn)
	a = m.M
	if am == 0 {
		oh = bn
		wJ = 352
		goto aY
	}
	Oa = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Oa {
		goto h1
	}
	Ob = Oa + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Ob
	if Ob != 0 {
		goto h1
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
h1:
	Oc = 0
	au = Fn1214(m, Oc, am)
	a = m.M
	if au == 0 {
		ex = Oc
		ey = bn
		ez = 352
		eA = am
		goto y
	}
	Od = m.G1
	Oe = *(*int32)(unsafe.Add(a, uint32(Od)+uint32(_consts[87])))
	q6 = 0
	aM6 = *(*int32)(unsafe.Add(a, uint32(Od)+uint32(_consts[156])))
	q7 = Fn1215(m, au, am, Oe, Oe, q6, aM6, q6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = q7
	jn = 352
	if q7 == q6 {
		h1 = bn
		h2 = au
		h3 = jn
		h4 = am
		goto K
	}
	if am == bn {
		goto sh
	}
	aM7 = m.G1
	aM8 = m.Env.PyDict_SetItemString(m, q7, aM7+84701, bn)
	a = m.M
	if aM8 < 0 {
		h1 = bn
		h2 = au
		h3 = jn
		h4 = am
		goto K
	}
sh:
	Of = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < Of {
		goto h2
	}
	Og = Of + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = Og
	if Og != 0 {
		goto h2
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
h2:
	dh = m.Env.PyDict_New(m)
	a = m.M
	if dh == 0 {
		oe = au
		of = jn
		og = am
		goto ar
	}
	Oh = m.G1
	aM9 = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[25])))
	aNa = *(*int32)(unsafe.Add(a, uint32(Oh)+uint32(_consts[26])))
	aNb = m.Env.PyDict_SetItem(m, dh, aM9, aNa)
	a = m.M
	if aNb < 0 {
		goto as
	}
	Oi = m.G1
	aNc = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[27])))
	aNd = *(*int32)(unsafe.Add(a, uint32(Oi)+uint32(_consts[26])))
	aNe = m.Env.PyDict_SetItem(m, dh, aNc, aNd)
	a = m.M
	if aNe < 0 {
		goto as
	}
	Oj = m.G1
	aNf = *(*int32)(unsafe.Add(a, uint32(Oj)+uint32(_consts[187])))
	aNg = *(*int32)(unsafe.Add(a, uint32(Oj)+uint32(_consts[183])))
	aNh = m.Env.PyDict_SetItem(m, dh, aNf, aNg)
	a = m.M
	if aNh < 0 {
		goto as
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aNi = *(*int32)(unsafe.Add(a, uint32(q8)+4))
	aNj = m.G11
	aNk = m.G1
	Ok = *(*int32)(unsafe.Add(a, uint32(aNk)+uint32(_consts[31])))
	if aNi != aNj {
		goto si
	}
	aNl = m.Env.PyDict_SetItem(m, q8, Ok, dh)
	a = m.M
	Ol = aNl
sj:
	if Ol < 0 {
		goto as
	}
	Om = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < Om {
		goto h3
	}
	On = Om + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = On
	if On != 0 {
		goto h3
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
h3:
	q9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aNn = *(*int32)(unsafe.Add(a, uint32(q9)+4))
	aNo = m.G11
	aNp = m.G1
	Oo = *(*int32)(unsafe.Add(a, uint32(aNp)+uint32(_consts[32])))
	if aNn != aNo {
		goto sk
	}
	aNq = m.G10
	aNr = m.Env.PyDict_SetItem(m, q9, Oo, aNq)
	a = m.M
	Op = aNr
sl:
	Oq = 0
	if Oq <= Op {
		goto sm
	}
	u = Oq
	v = 0
	w = au
	x = 353
	y = am
	goto d
si:
	aNm = m.Env.PyObject_SetItem(m, q8, Ok, dh)
	a = m.M
	Ol = aNm
	goto sj
sk:
	aNs = m.G10
	aNt = m.Env.PyObject_SetItem(m, q9, Oo, aNs)
	a = m.M
	Op = aNt
	goto sl
sm:
	ra = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aNu = *(*int32)(unsafe.Add(a, uint32(ra)+4))
	aNv = m.G11
	aNw = m.G1
	Or = *(*int32)(unsafe.Add(a, uint32(aNw)+uint32(_consts[210])))
	if aNu != aNv {
		goto sn
	}
	aNx = m.G10
	aNy = m.Env.PyDict_SetItem(m, ra, Or, aNx)
	a = m.M
	Os = aNy
so:
	Ot = 0
	if Ot <= Os {
		goto sp
	}
	u = Ot
	v = 0
	w = au
	x = 354
	y = am
	goto d
sn:
	aNz = m.G10
	aNA = m.Env.PyObject_SetItem(m, ra, Or, aNz)
	a = m.M
	Os = aNA
	goto so
sp:
	rb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aNB = *(*int32)(unsafe.Add(a, uint32(rb)+4))
	aNC = m.G11
	aND = m.G1
	Ou = *(*int32)(unsafe.Add(a, uint32(aND)+uint32(_consts[211])))
	if aNB != aNC {
		goto sq
	}
	aNE = m.G10
	aNF = m.Env.PyDict_SetItem(m, rb, Ou, aNE)
	a = m.M
	Ov = aNF
sr:
	Ow = 0
	if Ow <= Ov {
		goto ss
	}
	u = Ow
	v = 0
	w = au
	x = 355
	y = am
	goto d
sq:
	aNG = m.G10
	aNH = m.Env.PyObject_SetItem(m, rb, Ou, aNG)
	a = m.M
	Ov = aNH
	goto sr
ss:
	rc = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aNI = *(*int32)(unsafe.Add(a, uint32(rc)+4))
	aNJ = m.G11
	aNK = m.G1
	Ox = *(*int32)(unsafe.Add(a, uint32(aNK)+uint32(_consts[25])))
	if aNI != aNJ {
		goto st
	}
	aNL = m.G5
	aNM = m.Env.PyDict_SetItem(m, rc, Ox, aNL)
	a = m.M
	Oy = aNM
su:
	Oz = 0
	if Oz <= Oy {
		goto sv
	}
	u = Oz
	v = 0
	w = au
	x = 356
	y = am
	goto d
st:
	aNN = m.G5
	aNO = m.Env.PyObject_SetItem(m, rc, Ox, aNN)
	a = m.M
	Oy = aNO
	goto su
sv:
	rd = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aNP = *(*int32)(unsafe.Add(a, uint32(rd)+4))
	aNQ = m.G11
	aNR = m.G1
	OA = *(*int32)(unsafe.Add(a, uint32(aNR)+uint32(_consts[27])))
	if aNP != aNQ {
		goto sw
	}
	aNS = m.G5
	aNT = m.Env.PyDict_SetItem(m, rd, OA, aNS)
	a = m.M
	OB = aNT
sx:
	OC = 0
	if OC <= OB {
		goto sy
	}
	u = OC
	v = 0
	w = au
	x = 357
	y = am
	goto d
sw:
	aNU = m.G5
	aNV = m.Env.PyObject_SetItem(m, rd, OA, aNU)
	a = m.M
	OB = aNV
	goto sx
sy:
	re = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aNW = *(*int32)(unsafe.Add(a, uint32(re)+4))
	aNX = m.G11
	aNY = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(aNY)+uint32(_consts[187])))
	if aNW != aNX {
		goto sz
	}
	aNZ = m.G10
	aN0 = m.Env.PyDict_SetItem(m, re, OD, aNZ)
	a = m.M
	OE = aN0
sA:
	rf = 0
	if rf <= OE {
		goto sB
	}
	u = rf
	v = 0
	w = au
	x = 358
	y = am
	goto d
sz:
	aN1 = m.G10
	aN2 = m.Env.PyObject_SetItem(m, re, OD, aN1)
	a = m.M
	OE = aN2
	goto sA
sB:
	dF = m.Env.PyDict_New(m)
	a = m.M
	if dF == 0 {
		wI = rf
		goto aZ
	}
	OF = m.G1
	aN3 = *(*int32)(unsafe.Add(a, uint32(OF)+uint32(_consts[173])))
	aN4 = *(*int32)(unsafe.Add(a, uint32(OF)+uint32(_consts[167])))
	aN5 = m.Env.PyDict_SetItem(m, dF, aN3, aN4)
	a = m.M
	if aN5 < 0 {
		goto a0
	}
	OG = m.G1
	aN6 = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[154])))
	aN7 = *(*int32)(unsafe.Add(a, uint32(OG)+uint32(_consts[174])))
	aN8 = m.Env.PyDict_SetItem(m, dF, aN6, aN7)
	a = m.M
	if aN8 < 0 {
		goto a0
	}
	ko = m.G1
	aN9 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[212])))
	OH = 0
	aOa = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[156])))
	aOb = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[1])))
	aOc = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[213])))
	eP = Fn1212(m, ko+691940, 2, aN9, OH, aOa, aOb, aOc)
	a = m.M
	if eP == OH {
		goto a0
	}
	aOd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eP)+76)) = dF
	kp = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < kp {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = kp + 1
	if kp == 1073741823 {
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(dF))) = kp
	if kp != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
bt:
	gI = Fn1218(m, eP)
	a = m.M
	if gI == 0 {
		u = 0
		v = eP
		w = au
		x = 360
		y = am
		goto d
	}
	OI = *(*int32)(unsafe.Add(a, uint32(eP)))
	if 1073741823 < OI {
		goto h4
	}
	OJ = OI + -1
	*(*int32)(unsafe.Add(a, uint32(eP))) = OJ
	if OJ != 0 {
		goto h4
	}
	m.Env.X_Py_Dealloc(m, eP)
	a = m.M
h4:
	rg = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aOe = *(*int32)(unsafe.Add(a, uint32(rg)+4))
	aOf = m.G11
	aOg = m.G1
	OK = *(*int32)(unsafe.Add(a, uint32(aOg)+uint32(_consts[177])))
	if aOe != aOf {
		goto sC
	}
	aOh = m.Env.PyDict_SetItem(m, rg, OK, gI)
	a = m.M
	OL = aOh
sD:
	if 0 <= OL {
		goto sE
	}
	wI = gI
	goto aZ
sC:
	aOi = m.Env.PyObject_SetItem(m, rg, OK, gI)
	a = m.M
	OL = aOi
	goto sD
sE:
	OM = *(*int32)(unsafe.Add(a, uint32(gI)))
	if 1073741823 < OM {
		goto h5
	}
	ON = OM + -1
	*(*int32)(unsafe.Add(a, uint32(gI))) = ON
	if ON != 0 {
		goto h5
	}
	m.Env.X_Py_Dealloc(m, gI)
	a = m.M
h5:
	eQ = m.Env.PyDict_New(m)
	a = m.M
	if eQ == 0 {
		OO = 0
		u = OO
		v = OO
		w = au
		x = 364
		y = am
		goto d
	}
	OP = m.G1
	aOj = *(*int32)(unsafe.Add(a, uint32(OP)+uint32(_consts[154])))
	aOk = *(*int32)(unsafe.Add(a, uint32(OP)+uint32(_consts[178])))
	aOl = m.Env.PyDict_SetItem(m, eQ, aOj, aOk)
	a = m.M
	if aOl < 0 {
		goto d8
	}
	kq = m.G1
	aOm = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[214])))
	OQ = 0
	aOn = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[156])))
	aOo = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[1])))
	aOp = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[215])))
	eR = Fn1212(m, kq+691956, 2, aOm, OQ, aOn, aOo, aOp)
	a = m.M
	if eR == OQ {
		goto d8
	}
	aOq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eR)+76)) = eQ
	kr = *(*int32)(unsafe.Add(a, uint32(eQ)))
	if 1073741823 < kr {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = kr + 1
	if kr == 1073741823 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(eQ))) = kr
	if kr != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, eQ)
	a = m.M
bu:
	gJ = Fn1218(m, eR)
	a = m.M
	if gJ == 0 {
		u = 0
		v = eR
		w = au
		x = 364
		y = am
		goto d
	}
	OR = *(*int32)(unsafe.Add(a, uint32(eR)))
	if 1073741823 < OR {
		goto h6
	}
	OS = OR + -1
	*(*int32)(unsafe.Add(a, uint32(eR))) = OS
	if OS != 0 {
		goto h6
	}
	m.Env.X_Py_Dealloc(m, eR)
	a = m.M
h6:
	rh = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aOr = *(*int32)(unsafe.Add(a, uint32(rh)+4))
	aOs = m.G11
	aOt = m.G1
	OT = *(*int32)(unsafe.Add(a, uint32(aOt)+uint32(_consts[181])))
	if aOr != aOs {
		goto sF
	}
	aOu = m.Env.PyDict_SetItem(m, rh, OT, gJ)
	a = m.M
	OU = aOu
sG:
	if 0 <= OU {
		goto sH
	}
	asv = gJ
	goto d7
sF:
	aOv = m.Env.PyObject_SetItem(m, rh, OT, gJ)
	a = m.M
	OU = aOv
	goto sG
sH:
	OV = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if 1073741823 < OV {
		goto h7
	}
	OW = OV + -1
	*(*int32)(unsafe.Add(a, uint32(gJ))) = OW
	if OW != 0 {
		goto h7
	}
	m.Env.X_Py_Dealloc(m, gJ)
	a = m.M
h7:
	aOw = m.G1
	aOx = *(*int32)(unsafe.Add(a, uint32(aOw)+uint32(_consts[87])))
	aOy = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ri = 0
	gK = Fn1217(m, au, aOx, am, aOy, ri, ri)
	a = m.M
	if gK == ri {
		mG = au
		mH = jn
		mI = am
		goto W
	}
	aOz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gK)
	a = m.M
	OX = m.G1
	aOA = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[1])))
	aOB = *(*int32)(unsafe.Add(a, uint32(OX)+uint32(_consts[87])))
	aOC = m.Env.PyDict_SetItem(m, aOA, aOB, gK)
	a = m.M
	if !(0 <= aOC) {
		p = gK
		q = 0
		r = au
		s = jn
		t = am
		goto c
	}
	OY = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < OY {
		goto h8
	}
	OZ = OY + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = OZ
	if OZ != 0 {
		goto h8
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
h8:
	rj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	O0 = *(*int32)(unsafe.Add(a, uint32(rj)))
	if 1073741823 < O0 {
		goto h9
	}
	O1 = O0 + -1
	*(*int32)(unsafe.Add(a, uint32(rj))) = O1
	if O1 != 0 {
		goto h9
	}
	m.Env.X_Py_Dealloc(m, rj)
	a = m.M
h9:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	O2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < O2 {
		goto ia
	}
	O3 = O2 + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = O3
	if O3 != 0 {
		goto ia
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ia:
	O4 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < O4 {
		goto ib
	}
	O5 = O4 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = O5
	if O5 != 0 {
		goto ib
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
ib:
	bE = m.Env.PyDict_New(m)
	a = m.M
	if bE == 0 {
		Y = 373
		Z = nk
		goto h
	}
	O6 = 0
	aOD = m.G1
	aOE = *(*int32)(unsafe.Add(a, uint32(aOD)+uint32(_consts[32])))
	aOF = m.G10
	aOG = m.Env.PyDict_SetItem(m, bE, aOE, aOF)
	a = m.M
	if aOG < O6 {
		h0 = O6
		goto L
	}
	O7 = 0
	aOH = m.G1
	aOI = *(*int32)(unsafe.Add(a, uint32(aOH)+uint32(_consts[210])))
	aOJ = m.G10
	aOK = m.Env.PyDict_SetItem(m, bE, aOI, aOJ)
	a = m.M
	if aOK < O7 {
		h0 = O7
		goto L
	}
	O8 = 0
	aOL = m.G1
	aOM = *(*int32)(unsafe.Add(a, uint32(aOL)+uint32(_consts[211])))
	aON = m.G10
	aOO = m.Env.PyDict_SetItem(m, bE, aOM, aON)
	a = m.M
	if aOO < O8 {
		h0 = O8
		goto L
	}
	O9 = 0
	aOP = m.G1
	aOQ = *(*int32)(unsafe.Add(a, uint32(aOP)+uint32(_consts[25])))
	aOR = m.G5
	aOS = m.Env.PyDict_SetItem(m, bE, aOQ, aOR)
	a = m.M
	if aOS < O9 {
		h0 = O9
		goto L
	}
	Pa = 0
	aOT = m.G1
	aOU = *(*int32)(unsafe.Add(a, uint32(aOT)+uint32(_consts[27])))
	aOV = m.G5
	aOW = m.Env.PyDict_SetItem(m, bE, aOU, aOV)
	a = m.M
	if aOW < Pa {
		h0 = Pa
		goto L
	}
	rk = 0
	aOX = m.G1
	aOY = *(*int32)(unsafe.Add(a, uint32(aOX)+uint32(_consts[187])))
	aOZ = m.G10
	aO0 = m.Env.PyDict_SetItem(m, bE, aOY, aOZ)
	a = m.M
	if aO0 < rk {
		h0 = rk
		goto L
	}
	bF = m.Env.PyDict_New(m)
	a = m.M
	if bF == 0 {
		h0 = rk
		goto L
	}
	Pb = m.G1
	aO1 = *(*int32)(unsafe.Add(a, uint32(Pb)+uint32(_consts[32])))
	aO2 = *(*int32)(unsafe.Add(a, uint32(Pb)+uint32(_consts[183])))
	aO3 = m.Env.PyDict_SetItem(m, bF, aO1, aO2)
	a = m.M
	if aO3 < 0 {
		goto G
	}
	Pc = m.G1
	aO4 = *(*int32)(unsafe.Add(a, uint32(Pc)+uint32(_consts[210])))
	aO5 = *(*int32)(unsafe.Add(a, uint32(Pc)+uint32(_consts[183])))
	aO6 = m.Env.PyDict_SetItem(m, bF, aO4, aO5)
	a = m.M
	if aO6 < 0 {
		goto G
	}
	Pd = m.G1
	aO7 = *(*int32)(unsafe.Add(a, uint32(Pd)+uint32(_consts[211])))
	aO8 = *(*int32)(unsafe.Add(a, uint32(Pd)+uint32(_consts[183])))
	aO9 = m.Env.PyDict_SetItem(m, bF, aO7, aO8)
	a = m.M
	if aO9 < 0 {
		goto G
	}
	Pe = m.G1
	aPa = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[25])))
	aPb = *(*int32)(unsafe.Add(a, uint32(Pe)+uint32(_consts[197])))
	aPc = m.Env.PyDict_SetItem(m, bF, aPa, aPb)
	a = m.M
	if aPc < 0 {
		goto G
	}
	Pf = m.G1
	aPd = *(*int32)(unsafe.Add(a, uint32(Pf)+uint32(_consts[27])))
	aPe = *(*int32)(unsafe.Add(a, uint32(Pf)+uint32(_consts[197])))
	aPf = m.Env.PyDict_SetItem(m, bF, aPd, aPe)
	a = m.M
	if aPf < 0 {
		goto G
	}
	Pg = m.G1
	aPg = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[187])))
	aPh = *(*int32)(unsafe.Add(a, uint32(Pg)+uint32(_consts[183])))
	aPi = m.Env.PyDict_SetItem(m, bF, aPg, aPh)
	a = m.M
	if aPi < 0 {
		goto G
	}
	Ph = m.G1
	aPj = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[154])))
	aPk = *(*int32)(unsafe.Add(a, uint32(Ph)+uint32(_consts[216])))
	aPl = m.Env.PyDict_SetItem(m, bF, aPj, aPk)
	a = m.M
	if aPl < 0 {
		goto G
	}
	ks = m.G1
	rl = 0
	aPm = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[88])))
	aPn = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[156])))
	aPo = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[1])))
	aPp = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[217])))
	rm = Fn1212(m, ks+691972, rl, aPm, rl, aPn, aPo, aPp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rm
	if rm == rl {
		goto G
	}
	aPq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, rm)
	a = m.M
	Pi = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(Pi)+68)) = bE
	Pj = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Pj {
		Pk = Pi
		goto sI
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = Pj + 1
	aPr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Pk = aPr
sI:
	*(*int32)(unsafe.Add(a, uint32(Pk)+76)) = bF
	Pl = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < Pl {
		goto sJ
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = Pl + 1
sJ:
	Pm = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < Pm {
		goto ic
	}
	Pn = Pm + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = Pn
	if Pn != 0 {
		goto ic
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
ic:
	Po = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < Po {
		goto id
	}
	Pp = Po + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = Pp
	if Pp != 0 {
		goto id
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
id:
	Pq = 0
	Pr = m.G1
	aPs = *(*int32)(unsafe.Add(a, uint32(Pr)+uint32(_consts[1])))
	aPt = *(*int32)(unsafe.Add(a, uint32(Pr)+uint32(_consts[88])))
	aPu = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aPv = m.Env.PyDict_SetItem(m, aPs, aPt, aPu)
	a = m.M
	if !(Pq <= aPv) {
		k = Pq
		j = b
		l = 373
		n = 0
		o = nk
		goto b
	}
	rn = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Ps = *(*int32)(unsafe.Add(a, uint32(rn)))
	if 1073741823 < Ps {
		goto ie
	}
	Pt = Ps + -1
	*(*int32)(unsafe.Add(a, uint32(rn))) = Pt
	if Pt != 0 {
		goto ie
	}
	m.Env.X_Py_Dealloc(m, rn)
	a = m.M
ie:
	Pu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Pu
	aPw = m.G1
	aPx = *(*int32)(unsafe.Add(a, uint32(aPw)+uint32(_consts[39])))
	eS = Fn1209(m, aPx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = eS
	Pv = 1
	if eS == 0 {
		b0 = 0
		bh = b
		b1 = Pu
		c5 = 394
		c6 = Pv
		goto v
	}
	aPy = m.G9
	if eS == aPy {
		goto ig
	}
	aPz = m.G10
	if eS == aPz {
		goto ig
	}
	aPA = m.G5
	if eS != aPA {
		goto sK
	}
ig:
	aPB = m.G9
	Py = base.B2i32(eS != aPB)
	nl = eS
sL:
	Pz = *(*int32)(unsafe.Add(a, uint32(nl)))
	if 1073741823 < Pz {
		goto ih
	}
	PA = Pz + -1
	*(*int32)(unsafe.Add(a, uint32(nl))) = PA
	if PA != 0 {
		goto ih
	}
	m.Env.X_Py_Dealloc(m, nl)
	a = m.M
ih:
	ro = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ro
	if Py != 0 {
		goto sM
	}
	PB = m.G1
	aPD = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[1])))
	aPE = *(*int32)(unsafe.Add(a, uint32(PB)+uint32(_consts[125])))
	aPF = m.G35
	aPG = m.Env.PyDict_SetItem(m, aPD, aPE, aPF)
	a = m.M
	if 0 <= aPG {
		goto az
	}
	k = ro
	j = b
	l = 395
	n = 0
	o = 1
	goto b
sK:
	Pw = 0
	Px = m.Env.PyObject_IsTrue(m, eS)
	a = m.M
	if !(Pw <= Px) {
		k = Pw
		j = b
		l = 394
		n = 0
		o = 1
		goto b
	}
	aPC = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Py = base.B2i32(Px == 0)
	nl = aPC
	goto sL
az:
	aP1 = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aP1
	P1 = 1
	cd = m.Env.PyTuple_FromArray(m, b+64, P1)
	a = m.M
	if cd != 0 {
		goto sN
	}
	k = ro
	j = b
	l = 405
	n = 0
	o = P1
	goto b
sM:
	aPH = m.G1
	aPI = *(*int32)(unsafe.Add(a, uint32(aPH)+uint32(_consts[87])))
	rp = Fn1209(m, aPI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rp
	if rp == 0 {
		PC = 0
		b0 = PC
		bh = b
		b1 = PC
		c5 = 398
		c6 = Pv
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rp
	PD = 1
	bQ = m.Env.PyTuple_FromArray(m, b+64, PD)
	a = m.M
	if bQ == 0 {
		Y = 398
		Z = PD
		goto h
	}
	rq = *(*int32)(unsafe.Add(a, uint32(b)+296))
	PE = *(*int32)(unsafe.Add(a, uint32(rq)))
	if 1073741823 < PE {
		goto ii
	}
	PF = PE + -1
	*(*int32)(unsafe.Add(a, uint32(rq))) = PF
	if PF != 0 {
		goto ii
	}
	m.Env.X_Py_Dealloc(m, rq)
	a = m.M
ii:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bQ
	PG = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < PG {
		PH = bQ
		goto sO
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = PG + 1
	aPJ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	PH = aPJ
sO:
	nm = 398
	bR = Fn1213(m, PH)
	a = m.M
	if bR == 0 {
		op = bQ
		oq = nm
		goto an
	}
	rr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	PI = *(*int32)(unsafe.Add(a, uint32(rr)))
	if 1073741823 < PI {
		goto ij
	}
	PJ = PI + -1
	*(*int32)(unsafe.Add(a, uint32(rr))) = PJ
	if PJ != 0 {
		goto ij
	}
	m.Env.X_Py_Dealloc(m, rr)
	a = m.M
ij:
	rs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rs
	rt = Fn1214(m, rs, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rt
	if rt == rs {
		mG = bQ
		mH = nm
		mI = bR
		goto W
	}
	PK = m.G1
	PL = *(*int32)(unsafe.Add(a, uint32(PK)+uint32(_consts[125])))
	ru = 0
	aPK = *(*int32)(unsafe.Add(a, uint32(PK)+uint32(_consts[156])))
	cc = Fn1215(m, rt, bR, PL, PL, ru, aPK, ru)
	a = m.M
	if cc == ru {
		mG = bQ
		mH = nm
		mI = bR
		goto W
	}
	if bR == bQ {
		goto sP
	}
	aPL = m.G1
	aPM = m.Env.PyDict_SetItemString(m, cc, aPL+84701, bQ)
	a = m.M
	if aPM < 0 {
		h1 = cc
		h2 = bQ
		h3 = nm
		h4 = bR
		goto K
	}
sP:
	PM = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < PM {
		goto ik
	}
	PN = PM + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = PN
	if PN != 0 {
		goto ik
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
ik:
	aPN = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	aPO = m.G11
	aPP = m.G1
	PO = *(*int32)(unsafe.Add(a, uint32(aPP)+uint32(_consts[187])))
	if aPN != aPO {
		goto sQ
	}
	aPQ = m.G9
	aPR = m.Env.PyDict_SetItem(m, cc, PO, aPQ)
	a = m.M
	PP = aPR
sR:
	PQ = 0
	if PQ <= PP {
		goto sS
	}
	ex = PQ
	ey = cc
	ez = 399
	eA = bR
	goto y
sQ:
	aPS = m.G9
	aPT = m.Env.PyObject_SetItem(m, cc, PO, aPS)
	a = m.M
	PP = aPT
	goto sR
sS:
	aPU = m.G1
	rv = 0
	aPV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aPW = *(*int32)(unsafe.Add(a, uint32(aPU)+uint32(_consts[125])))
	gL = Fn1217(m, aPV, aPW, bR, cc, rv, rv)
	a = m.M
	if gL == 0 {
		ex = rv
		ey = cc
		ez = 398
		eA = bR
		goto y
	}
	aPX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gL)
	a = m.M
	PR = 0
	PS = m.G1
	aPY = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[1])))
	aPZ = *(*int32)(unsafe.Add(a, uint32(PS)+uint32(_consts[125])))
	aP0 = m.Env.PyDict_SetItem(m, aPY, aPZ, gL)
	a = m.M
	if !(PR <= aP0) {
		u = cc
		v = PR
		w = gL
		x = 398
		y = bR
		goto d
	}
	PT = *(*int32)(unsafe.Add(a, uint32(gL)))
	if 1073741823 < PT {
		goto il
	}
	PU = PT + -1
	*(*int32)(unsafe.Add(a, uint32(gL))) = PU
	if PU != 0 {
		goto il
	}
	m.Env.X_Py_Dealloc(m, gL)
	a = m.M
il:
	PV = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < PV {
		goto im
	}
	PW = PV + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = PW
	if PW != 0 {
		goto im
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
im:
	rw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	PX = *(*int32)(unsafe.Add(a, uint32(rw)))
	if 1073741823 < PX {
		goto in
	}
	PY = PX + -1
	*(*int32)(unsafe.Add(a, uint32(rw))) = PY
	if PY != 0 {
		goto in
	}
	m.Env.X_Py_Dealloc(m, rw)
	a = m.M
in:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	PZ = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < PZ {
		goto az
	}
	P0 = PZ + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = P0
	if P0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	goto az
sN:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cd
	P2 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < P2 {
		P3 = cd
		goto sT
	}
	*(*int32)(unsafe.Add(a, uint32(cd))) = P2 + 1
	aP2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	P3 = aP2
sT:
	Q = Fn1213(m, P3)
	a = m.M
	if Q == 0 {
		c2 = 405
		c3 = cd
		c4 = 0
		goto u
	}
	rx = *(*int32)(unsafe.Add(a, uint32(b)+296))
	P4 = *(*int32)(unsafe.Add(a, uint32(rx)))
	if 1073741823 < P4 {
		goto io
	}
	P5 = P4 + -1
	*(*int32)(unsafe.Add(a, uint32(rx))) = P5
	if P5 != 0 {
		goto io
	}
	m.Env.X_Py_Dealloc(m, rx)
	a = m.M
io:
	ry = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ry
	rz = Fn1214(m, ry, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rz
	if rz == ry {
		goto d9
	}
	P6 = m.G1
	P7 = *(*int32)(unsafe.Add(a, uint32(P6)+uint32(_consts[95])))
	rA = 0
	aP3 = *(*int32)(unsafe.Add(a, uint32(P6)+uint32(_consts[156])))
	z = Fn1215(m, rz, Q, P7, P7, rA, aP3, rA)
	a = m.M
	if z == rA {
		goto d9
	}
	if Q == cd {
		goto sU
	}
	P8 = 0
	aP4 = m.G1
	aP5 = m.Env.PyDict_SetItemString(m, z, aP4+84701, cd)
	a = m.M
	if !(P8 <= aP5) {
		u = Q
		v = P8
		w = z
		x = 405
		y = cd
		goto d
	}
sU:
	P9 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < P9 {
		goto ip
	}
	Qa = P9 + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = Qa
	if Qa != 0 {
		goto ip
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
ip:
	nn = 405
	cS = m.Env.PyDict_New(m)
	a = m.M
	if cS != 0 {
		goto pz
	}
	Qb = Q
	Qc = z
	Qd = nn
	goto eA
pA:
	aQm = m.Env.PyObject_SetItem(m, z, Qi, cS)
	a = m.M
	Qj = aQm
	goto pB
pC:
	aQs = m.G10
	aQt = m.Env.PyObject_SetItem(m, z, Qm, aQs)
	a = m.M
	Qn = aQt
	goto pD
pE:
	aQu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aQv = m.G11
	aQw = m.G1
	Qp = *(*int32)(unsafe.Add(a, uint32(aQw)+uint32(_consts[210])))
	if aQu != aQv {
		goto sV
	}
	aQx = m.G10
	aQy = m.Env.PyDict_SetItem(m, z, Qp, aQx)
	a = m.M
	Qq = aQy
sW:
	Qr = 0
	if Qr <= Qq {
		goto sX
	}
	bd = Q
	be = Qr
	bf = z
	bg = 407
	goto n
sV:
	aQz = m.G10
	aQA = m.Env.PyObject_SetItem(m, z, Qp, aQz)
	a = m.M
	Qq = aQA
	goto sW
sX:
	aQB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aQC = m.G11
	aQD = m.G1
	Qs = *(*int32)(unsafe.Add(a, uint32(aQD)+uint32(_consts[211])))
	if aQB != aQC {
		goto sY
	}
	aQE = m.G10
	aQF = m.Env.PyDict_SetItem(m, z, Qs, aQE)
	a = m.M
	Qt = aQF
sZ:
	Qu = 0
	if Qu <= Qt {
		goto s0
	}
	bd = Q
	be = Qu
	bf = z
	bg = 408
	goto n
sY:
	aQG = m.G10
	aQH = m.Env.PyObject_SetItem(m, z, Qs, aQG)
	a = m.M
	Qt = aQH
	goto sZ
s0:
	aQI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aQJ = m.G11
	aQK = m.G1
	Qv = *(*int32)(unsafe.Add(a, uint32(aQK)+uint32(_consts[25])))
	if aQI != aQJ {
		goto s1
	}
	aQL = m.G5
	aQM = m.Env.PyDict_SetItem(m, z, Qv, aQL)
	a = m.M
	Qw = aQM
s2:
	Qx = 0
	if Qx <= Qw {
		goto s3
	}
	bd = Q
	be = Qx
	bf = z
	bg = 409
	goto n
s1:
	aQN = m.G5
	aQO = m.Env.PyObject_SetItem(m, z, Qv, aQN)
	a = m.M
	Qw = aQO
	goto s2
s3:
	aQP = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aQQ = m.G11
	aQR = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(aQR)+uint32(_consts[27])))
	if aQP != aQQ {
		goto s4
	}
	aQS = m.G5
	aQT = m.Env.PyDict_SetItem(m, z, Qy, aQS)
	a = m.M
	Qz = aQT
s5:
	QA = 0
	if QA <= Qz {
		goto s6
	}
	bd = Q
	be = QA
	bf = z
	bg = 410
	goto n
s4:
	aQU = m.G5
	aQV = m.Env.PyObject_SetItem(m, z, Qy, aQU)
	a = m.M
	Qz = aQV
	goto s5
s6:
	aQW = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aQX = m.G11
	aQY = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(aQY)+uint32(_consts[28])))
	if aQW != aQX {
		goto s7
	}
	aQZ = m.G5
	aQ0 = m.Env.PyDict_SetItem(m, z, QB, aQZ)
	a = m.M
	QC = aQ0
s8:
	QD = 0
	if QD <= QC {
		goto s9
	}
	bd = Q
	be = QD
	bf = z
	bg = 411
	goto n
s7:
	aQ1 = m.G5
	aQ2 = m.Env.PyObject_SetItem(m, z, QB, aQ1)
	a = m.M
	QC = aQ2
	goto s8
s9:
	aQ3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aQ4 = m.G11
	aQ5 = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(aQ5)+uint32(_consts[29])))
	if aQ3 != aQ4 {
		goto ta
	}
	aQ6 = m.G5
	aQ7 = m.Env.PyDict_SetItem(m, z, QE, aQ6)
	a = m.M
	QF = aQ7
tb:
	QG = 0
	if QG <= QF {
		goto tc
	}
	bd = Q
	be = QG
	bf = z
	bg = 412
	goto n
ta:
	aQ8 = m.G5
	aQ9 = m.Env.PyObject_SetItem(m, z, QE, aQ8)
	a = m.M
	QF = aQ9
	goto tb
tc:
	aRa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aRb = m.G11
	aRc = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(aRc)+uint32(_consts[187])))
	if aRa != aRb {
		goto td
	}
	aRd = m.G10
	aRe = m.Env.PyDict_SetItem(m, z, QH, aRd)
	a = m.M
	QI = aRe
te:
	rB = 0
	if rB <= QI {
		goto tf
	}
	bd = Q
	be = rB
	bf = z
	bg = 413
	goto n
td:
	aRf = m.G10
	aRg = m.Env.PyObject_SetItem(m, z, QH, aRf)
	a = m.M
	QI = aRg
	goto te
tf:
	dG = m.Env.PyDict_New(m)
	a = m.M
	if dG == 0 {
		p = Q
		q = rB
		r = z
		s = 415
		t = 0
		goto c
	}
	QJ = m.G1
	aRh = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[173])))
	aRi = *(*int32)(unsafe.Add(a, uint32(QJ)+uint32(_consts[167])))
	aRj = m.Env.PyDict_SetItem(m, dG, aRh, aRi)
	a = m.M
	if aRj < 0 {
		goto a1
	}
	QK = m.G1
	aRk = *(*int32)(unsafe.Add(a, uint32(QK)+uint32(_consts[154])))
	aRl = *(*int32)(unsafe.Add(a, uint32(QK)+uint32(_consts[174])))
	aRm = m.Env.PyDict_SetItem(m, dG, aRk, aRl)
	a = m.M
	if aRm < 0 {
		goto a1
	}
	kt = m.G1
	aRn = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[218])))
	QL = 0
	aRo = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[156])))
	aRp = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[1])))
	aRq = *(*int32)(unsafe.Add(a, uint32(kt)+uint32(_consts[219])))
	eT = Fn1212(m, kt+691988, 2, aRn, QL, aRo, aRp, aRq)
	a = m.M
	if eT == QL {
		goto a1
	}
	aRr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eT)+76)) = dG
	ku = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < ku {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = ku + 1
	if ku == 1073741823 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(dG))) = ku
	if ku != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
bv:
	gM = Fn1218(m, eT)
	a = m.M
	if gM == 0 {
		u = Q
		v = eT
		w = z
		x = 415
		y = 0
		goto d
	}
	QM = *(*int32)(unsafe.Add(a, uint32(eT)))
	if 1073741823 < QM {
		goto iq
	}
	QN = QM + -1
	*(*int32)(unsafe.Add(a, uint32(eT))) = QN
	if QN != 0 {
		goto iq
	}
	m.Env.X_Py_Dealloc(m, eT)
	a = m.M
iq:
	aRs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aRt = m.G11
	aRu = m.G1
	QO = *(*int32)(unsafe.Add(a, uint32(aRu)+uint32(_consts[177])))
	if aRs != aRt {
		goto tg
	}
	aRv = m.Env.PyDict_SetItem(m, z, QO, gM)
	a = m.M
	QP = aRv
th:
	if 0 <= QP {
		goto ti
	}
	p = Q
	q = 0
	r = z
	s = 415
	t = gM
	goto c
tg:
	aRw = m.Env.PyObject_SetItem(m, z, QO, gM)
	a = m.M
	QP = aRw
	goto th
ti:
	QQ = *(*int32)(unsafe.Add(a, uint32(gM)))
	if 1073741823 < QQ {
		goto ir
	}
	QR = QQ + -1
	*(*int32)(unsafe.Add(a, uint32(gM))) = QR
	if QR != 0 {
		goto ir
	}
	m.Env.X_Py_Dealloc(m, gM)
	a = m.M
ir:
	eU = m.Env.PyDict_New(m)
	a = m.M
	if eU == 0 {
		QS = 0
		u = Q
		v = QS
		w = z
		x = 424
		y = QS
		goto d
	}
	QT = m.G1
	aRx = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[154])))
	aRy = *(*int32)(unsafe.Add(a, uint32(QT)+uint32(_consts[178])))
	aRz = m.Env.PyDict_SetItem(m, eU, aRx, aRy)
	a = m.M
	if aRz < 0 {
		goto ea
	}
	kv = m.G1
	aRA = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[220])))
	QU = 0
	aRB = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[156])))
	aRC = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[1])))
	aRD = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[221])))
	eV = Fn1212(m, kv+692004, 2, aRA, QU, aRB, aRC, aRD)
	a = m.M
	if eV == QU {
		goto ea
	}
	aRE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eV)+76)) = eU
	kw = *(*int32)(unsafe.Add(a, uint32(eU)))
	if 1073741823 < kw {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = kw + 1
	if kw == 1073741823 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(eU))) = kw
	if kw != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, eU)
	a = m.M
bw:
	gN = Fn1218(m, eV)
	a = m.M
	if gN == 0 {
		u = Q
		v = eV
		w = z
		x = 424
		y = 0
		goto d
	}
	QV = *(*int32)(unsafe.Add(a, uint32(eV)))
	if 1073741823 < QV {
		goto is
	}
	QW = QV + -1
	*(*int32)(unsafe.Add(a, uint32(eV))) = QW
	if QW != 0 {
		goto is
	}
	m.Env.X_Py_Dealloc(m, eV)
	a = m.M
is:
	aRF = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aRG = m.G11
	aRH = m.G1
	QX = *(*int32)(unsafe.Add(a, uint32(aRH)+uint32(_consts[181])))
	if aRF != aRG {
		goto tj
	}
	aRI = m.Env.PyDict_SetItem(m, z, QX, gN)
	a = m.M
	QY = aRI
tk:
	if 0 <= QY {
		goto tl
	}
	p = Q
	q = 0
	r = z
	s = 424
	t = gN
	goto c
tj:
	aRJ = m.Env.PyObject_SetItem(m, z, QX, gN)
	a = m.M
	QY = aRJ
	goto tk
tl:
	QZ = *(*int32)(unsafe.Add(a, uint32(gN)))
	if 1073741823 < QZ {
		goto it
	}
	Q0 = QZ + -1
	*(*int32)(unsafe.Add(a, uint32(gN))) = Q0
	if Q0 != 0 {
		goto it
	}
	m.Env.X_Py_Dealloc(m, gN)
	a = m.M
it:
	dH = m.Env.PyDict_New(m)
	a = m.M
	if dH == 0 {
		Q1 = 0
		u = Q
		v = Q1
		w = z
		x = 433
		y = Q1
		goto d
	}
	Q2 = m.G1
	aRK = *(*int32)(unsafe.Add(a, uint32(Q2)+uint32(_consts[182])))
	aRL = *(*int32)(unsafe.Add(a, uint32(Q2)+uint32(_consts[222])))
	aRM = m.Env.PyDict_SetItem(m, dH, aRK, aRL)
	a = m.M
	if aRM < 0 {
		goto a2
	}
	Q3 = m.G1
	aRN = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[154])))
	aRO = *(*int32)(unsafe.Add(a, uint32(Q3)+uint32(_consts[222])))
	aRP = m.Env.PyDict_SetItem(m, dH, aRN, aRO)
	a = m.M
	if aRP < 0 {
		goto a2
	}
	kx = m.G1
	aRQ = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[223])))
	Q4 = 0
	aRR = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[156])))
	aRS = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[1])))
	aRT = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[224])))
	eW = Fn1212(m, kx+692020, 2, aRQ, Q4, aRR, aRS, aRT)
	a = m.M
	if eW == Q4 {
		goto a2
	}
	aRU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eW)+76)) = dH
	ky = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < ky {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = ky + 1
	if ky == 1073741823 {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(dH))) = ky
	if ky != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
bx:
	gO = Fn1218(m, eW)
	a = m.M
	if gO == 0 {
		u = Q
		v = eW
		w = z
		x = 433
		y = 0
		goto d
	}
	Q5 = *(*int32)(unsafe.Add(a, uint32(eW)))
	if 1073741823 < Q5 {
		goto iu
	}
	Q6 = Q5 + -1
	*(*int32)(unsafe.Add(a, uint32(eW))) = Q6
	if Q6 != 0 {
		goto iu
	}
	m.Env.X_Py_Dealloc(m, eW)
	a = m.M
iu:
	aRV = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aRW = m.G11
	aRX = m.G1
	Q7 = *(*int32)(unsafe.Add(a, uint32(aRX)+uint32(_consts[186])))
	if aRV != aRW {
		goto tm
	}
	aRY = m.Env.PyDict_SetItem(m, z, Q7, gO)
	a = m.M
	Q8 = aRY
tn:
	if 0 <= Q8 {
		goto to
	}
	p = Q
	q = 0
	r = z
	s = 433
	t = gO
	goto c
tm:
	aRZ = m.Env.PyObject_SetItem(m, z, Q7, gO)
	a = m.M
	Q8 = aRZ
	goto tn
to:
	Q9 = *(*int32)(unsafe.Add(a, uint32(gO)))
	if 1073741823 < Q9 {
		goto iv
	}
	Ra = Q9 + -1
	*(*int32)(unsafe.Add(a, uint32(gO))) = Ra
	if Ra != 0 {
		goto iv
	}
	m.Env.X_Py_Dealloc(m, gO)
	a = m.M
iv:
	rC = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = rC
	if rC == 0 {
		Rb = 0
		u = Q
		v = Rb
		w = z
		x = 444
		y = Rb
		goto d
	}
	Rc = m.G1
	aR0 = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[29])))
	aR1 = *(*int32)(unsafe.Add(a, uint32(Rc)+uint32(_consts[225])))
	aR2 = m.Env.PyDict_SetItem(m, rC, aR0, aR1)
	a = m.M
	if aR2 < 0 {
		goto at
	}
	Rd = m.G1
	aR3 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	aR4 = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[154])))
	aR5 = *(*int32)(unsafe.Add(a, uint32(Rd)+uint32(_consts[164])))
	aR6 = m.Env.PyDict_SetItem(m, aR3, aR4, aR5)
	a = m.M
	if aR6 < 0 {
		goto at
	}
	kz = m.G1
	aR7 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[226])))
	Re = 0
	aR8 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[156])))
	aR9 = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[1])))
	aSa = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[227])))
	gP = Fn1212(m, kz+692036, 1, aR7, Re, aR8, aR9, aSa)
	a = m.M
	if gP == Re {
		goto at
	}
	aSb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gP)
	a = m.M
	rD = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(gP)+76)) = rD
	Rf = *(*int32)(unsafe.Add(a, uint32(rD)))
	if 1073741823 < Rf {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(rD))) = Rf + 1
	rE = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Rg = *(*int32)(unsafe.Add(a, uint32(rE)))
	if 1073741823 < Rg {
		goto by
	}
	Rh = Rg + -1
	*(*int32)(unsafe.Add(a, uint32(rE))) = Rh
	if Rh != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, rE)
	a = m.M
by:
	rF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = rF
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rF
	aSc = m.G1
	aSd = *(*int32)(unsafe.Add(a, uint32(aSc)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = gP
	gQ = Fn1211(m, aSd, b+68, -2147483647, rF)
	a = m.M
	Ri = *(*int32)(unsafe.Add(a, uint32(gP)))
	if 1073741823 < Ri {
		goto iw
	}
	Rj = Ri + -1
	*(*int32)(unsafe.Add(a, uint32(gP))) = Rj
	if Rj != 0 {
		goto iw
	}
	m.Env.X_Py_Dealloc(m, gP)
	a = m.M
iw:
	if gQ == 0 {
		goto at
	}
	aSe = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aSf = m.G11
	aSg = m.G1
	Rk = *(*int32)(unsafe.Add(a, uint32(aSg)+uint32(_consts[229])))
	if aSe != aSf {
		goto tp
	}
	aSh = m.Env.PyDict_SetItem(m, z, Rk, gQ)
	a = m.M
	Rl = aSh
tq:
	if 0 <= Rl {
		goto tr
	}
	p = Q
	q = 0
	r = z
	s = 444
	t = gQ
	goto c
tp:
	aSi = m.Env.PyObject_SetItem(m, z, Rk, gQ)
	a = m.M
	Rl = aSi
	goto tq
tr:
	Rm = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if 1073741823 < Rm {
		goto ix
	}
	Rn = Rm + -1
	*(*int32)(unsafe.Add(a, uint32(gQ))) = Rn
	if Rn != 0 {
		goto ix
	}
	m.Env.X_Py_Dealloc(m, gQ)
	a = m.M
ix:
	aSj = m.G1
	aSk = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aSl = *(*int32)(unsafe.Add(a, uint32(aSj)+uint32(_consts[95])))
	Ro = 0
	gR = Fn1217(m, aSk, aSl, Q, z, Ro, Ro)
	a = m.M
	if gR == 0 {
		Rp = 0
		p = Q
		q = Rp
		r = z
		s = nn
		t = Rp
		goto c
	}
	aSm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gR)
	a = m.M
	Rq = m.G1
	aSn = *(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[1])))
	aSo = *(*int32)(unsafe.Add(a, uint32(Rq)+uint32(_consts[95])))
	aSp = m.Env.PyDict_SetItem(m, aSn, aSo, gR)
	a = m.M
	if !(0 <= aSp) {
		p = Q
		q = 0
		r = z
		s = nn
		t = gR
		goto c
	}
	Rr = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < Rr {
		goto iy
	}
	Rs = Rr + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = Rs
	if Rs != 0 {
		goto iy
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
iy:
	Rt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < Rt {
		goto iz
	}
	Ru = Rt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = Ru
	if Ru != 0 {
		goto iz
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
iz:
	rG = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Rv = *(*int32)(unsafe.Add(a, uint32(rG)))
	if 1073741823 < Rv {
		goto iA
	}
	Rw = Rv + -1
	*(*int32)(unsafe.Add(a, uint32(rG))) = Rw
	if Rw != 0 {
		goto iA
	}
	m.Env.X_Py_Dealloc(m, rG)
	a = m.M
iA:
	Rx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Rx
	Ry = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < Ry {
		goto iB
	}
	Rz = Ry + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = Rz
	if Rz != 0 {
		goto iB
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
iB:
	no = 1
	aY = m.Env.PyDict_New(m)
	a = m.M
	if aY == 0 {
		k = Rx
		j = b
		l = 449
		n = 0
		o = no
		goto b
	}
	aSq = m.G1
	aSr = *(*int32)(unsafe.Add(a, uint32(aSq)+uint32(_consts[32])))
	aSs = m.G10
	aSt = m.Env.PyDict_SetItem(m, aY, aSr, aSs)
	a = m.M
	if aSt < 0 {
		goto l
	}
	aSu = m.G1
	aSv = *(*int32)(unsafe.Add(a, uint32(aSu)+uint32(_consts[210])))
	aSw = m.G10
	aSx = m.Env.PyDict_SetItem(m, aY, aSv, aSw)
	a = m.M
	if aSx < 0 {
		goto l
	}
	aSy = m.G1
	aSz = *(*int32)(unsafe.Add(a, uint32(aSy)+uint32(_consts[211])))
	aSA = m.G10
	aSB = m.Env.PyDict_SetItem(m, aY, aSz, aSA)
	a = m.M
	if aSB < 0 {
		goto l
	}
	aSC = m.G1
	aSD = *(*int32)(unsafe.Add(a, uint32(aSC)+uint32(_consts[187])))
	aSE = m.G10
	aSF = m.Env.PyDict_SetItem(m, aY, aSD, aSE)
	a = m.M
	if aSF < 0 {
		goto l
	}
	aSG = m.G1
	aSH = *(*int32)(unsafe.Add(a, uint32(aSG)+uint32(_consts[25])))
	aSI = m.G5
	aSJ = m.Env.PyDict_SetItem(m, aY, aSH, aSI)
	a = m.M
	if aSJ < 0 {
		goto l
	}
	aSK = m.G1
	aSL = *(*int32)(unsafe.Add(a, uint32(aSK)+uint32(_consts[27])))
	aSM = m.G5
	aSN = m.Env.PyDict_SetItem(m, aY, aSL, aSM)
	a = m.M
	if aSN < 0 {
		goto l
	}
	aSO = m.G1
	aSP = *(*int32)(unsafe.Add(a, uint32(aSO)+uint32(_consts[28])))
	aSQ = m.G5
	aSR = m.Env.PyDict_SetItem(m, aY, aSP, aSQ)
	a = m.M
	if aSR < 0 {
		goto l
	}
	aSS = m.G1
	aST = *(*int32)(unsafe.Add(a, uint32(aSS)+uint32(_consts[29])))
	aSU = m.G5
	aSV = m.Env.PyDict_SetItem(m, aY, aST, aSU)
	a = m.M
	if !(0 <= aSV) {
		RA = 0
		aC = RA
		aD = RA
		aE = aY
		aF = 449
		goto i
	}
	rH = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rH
	if rH == 0 {
		goto l
	}
	RB = m.G1
	aSW = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[32])))
	aSX = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[183])))
	aSY = m.Env.PyDict_SetItem(m, rH, aSW, aSX)
	a = m.M
	if aSY < 0 {
		goto l
	}
	RC = m.G1
	aSZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aS0 = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[210])))
	aS1 = *(*int32)(unsafe.Add(a, uint32(RC)+uint32(_consts[183])))
	aS2 = m.Env.PyDict_SetItem(m, aSZ, aS0, aS1)
	a = m.M
	if aS2 < 0 {
		goto l
	}
	RD = m.G1
	aS3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aS4 = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[211])))
	aS5 = *(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[183])))
	aS6 = m.Env.PyDict_SetItem(m, aS3, aS4, aS5)
	a = m.M
	if aS6 < 0 {
		goto l
	}
	RE = m.G1
	aS7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aS8 = *(*int32)(unsafe.Add(a, uint32(RE)+uint32(_consts[187])))
	aS9 = *(*int32)(unsafe.Add(a, uint32(RE)+uint32(_consts[183])))
	aTa = m.Env.PyDict_SetItem(m, aS7, aS8, aS9)
	a = m.M
	if aTa < 0 {
		goto l
	}
	RF = m.G1
	aTb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aTc = *(*int32)(unsafe.Add(a, uint32(RF)+uint32(_consts[25])))
	aTd = *(*int32)(unsafe.Add(a, uint32(RF)+uint32(_consts[197])))
	aTe = m.Env.PyDict_SetItem(m, aTb, aTc, aTd)
	a = m.M
	if aTe < 0 {
		goto l
	}
	RG = m.G1
	aTf = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aTg = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[27])))
	aTh = *(*int32)(unsafe.Add(a, uint32(RG)+uint32(_consts[197])))
	aTi = m.Env.PyDict_SetItem(m, aTf, aTg, aTh)
	a = m.M
	if aTi < 0 {
		goto l
	}
	RH = m.G1
	aTj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aTk = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[28])))
	aTl = *(*int32)(unsafe.Add(a, uint32(RH)+uint32(_consts[197])))
	aTm = m.Env.PyDict_SetItem(m, aTj, aTk, aTl)
	a = m.M
	if aTm < 0 {
		goto l
	}
	RI = m.G1
	aTn = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aTo = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[29])))
	aTp = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[230])))
	aTq = m.Env.PyDict_SetItem(m, aTn, aTo, aTp)
	a = m.M
	if aTq < 0 {
		goto l
	}
	RJ = m.G1
	aTr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aTs = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[154])))
	aTt = *(*int32)(unsafe.Add(a, uint32(RJ)+uint32(_consts[231])))
	aTu = m.Env.PyDict_SetItem(m, aTr, aTs, aTt)
	a = m.M
	if aTu < 0 {
		goto l
	}
	kA = m.G1
	rI = 0
	aTv = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[96])))
	aTw = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[156])))
	aTx = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[1])))
	aTy = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[232])))
	dI = Fn1212(m, kA+692052, rI, aTv, rI, aTw, aTx, aTy)
	a = m.M
	if dI == rI {
		goto l
	}
	aTz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dI)+68)) = aY
	RK = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < RK {
		goto ts
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = RK + 1
ts:
	rJ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(dI)+76)) = rJ
	RL = *(*int32)(unsafe.Add(a, uint32(rJ)))
	if 1073741823 < RL {
		goto tt
	}
	*(*int32)(unsafe.Add(a, uint32(rJ))) = RL + 1
tt:
	RM = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < RM {
		goto iC
	}
	RN = RM + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = RN
	if RN != 0 {
		goto iC
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
iC:
	rK = *(*int32)(unsafe.Add(a, uint32(b)+296))
	RO = *(*int32)(unsafe.Add(a, uint32(rK)))
	if 1073741823 < RO {
		goto iD
	}
	RP = RO + -1
	*(*int32)(unsafe.Add(a, uint32(rK))) = RP
	if RP != 0 {
		goto iD
	}
	m.Env.X_Py_Dealloc(m, rK)
	a = m.M
iD:
	rL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rL
	RQ = m.G1
	aTA = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[1])))
	aTB = *(*int32)(unsafe.Add(a, uint32(RQ)+uint32(_consts[96])))
	aTC = m.Env.PyDict_SetItem(m, aTA, aTB, dI)
	a = m.M
	if !(rL <= aTC) {
		bd = 0
		be = rL
		bf = dI
		bg = 449
		goto n
	}
	RR = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < RR {
		goto iE
	}
	RS = RR + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = RS
	if RS != 0 {
		goto iE
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
iE:
	rM = 0
	aTD = m.G1
	aTE = *(*int32)(unsafe.Add(a, uint32(aTD)+uint32(_consts[39])))
	di = Fn1209(m, aTE)
	a = m.M
	if di == 0 {
		k = rM
		j = b
		l = 474
		n = 0
		o = no
		goto b
	}
	aTF = m.G9
	if di == aTF {
		goto iF
	}
	aTG = m.G10
	if di == aTG {
		goto iF
	}
	aTH = m.G5
	if di != aTH {
		goto tu
	}
iF:
	aTI = m.G9
	RV = base.B2i32(di == aTI)
tv:
	RW = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < RW {
		goto iG
	}
	RX = RW + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = RX
	if RX != 0 {
		goto iG
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
iG:
	if RV == 0 {
		goto tw
	}
	RY = 0
	RZ = m.G1
	aTJ = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[1])))
	aTK = *(*int32)(unsafe.Add(a, uint32(RZ)+uint32(_consts[86])))
	aTL = m.G27
	aTM = m.Env.PyDict_SetItem(m, aTJ, aTK, aTL)
	a = m.M
	if RY <= aTM {
		goto aA
	}
	k = 0
	j = b
	l = 475
	n = RY
	o = no
	goto b
iH:
	arM = 0
	arN = arJ
	arO = arK
	arP = arL
	goto ey
iI:
	arI = 0
	u = ww
	v = arI
	w = ww
	x = arH
	y = arI
	goto d
iJ:
	arG = 0
	p = arD
	q = arG
	r = arE
	s = arF
	t = arG
	goto c
iK:
	arD = 0
	arE = arB
	arF = arC
	goto iJ
iL:
	arD = ary
	arE = arz
	arF = arA
	goto iJ
iM:
	wv = 0
	d = aru
	e = wv
	f = wv
	g = arv
	c = arw
	h = arx
	i = wv
	goto a
k:
	art = 0
	B = aM
	C = art
	D = art
	E = aL
	F = aN
	G = aO
	goto e
iN:
	aL = bT
	aM = aK
	aN = 772
	aO = ars
	goto k
bz:
	wu = 0
	d = bT
	e = wu
	f = wu
	g = aK
	c = dV
	h = 772
	i = wu
	goto a
ac:
	arr = 0
	k = arr
	j = b
	l = mF
	n = arr
	o = 1
	goto b
iO:
	aC = cC
	aD = 0
	aE = cf
	aF = aam
	goto i
iP:
	wt = 0
	d = arq
	e = wt
	f = wt
	g = cC
	c = cD
	h = 776
	i = wt
	goto a
iQ:
	ws = 0
	d = arp
	e = ws
	f = ws
	g = fh
	c = cX
	h = 779
	i = ws
	goto a
bA:
	arp = cY
	goto iQ
iR:
	aro = 0
	p = arm
	q = aro
	r = arn
	s = 782
	t = aro
	goto c
iS:
	wr = 0
	d = ark
	e = wr
	f = wr
	g = bH
	c = arl
	h = 782
	i = wr
	goto a
iT:
	ark = cg
	arl = dk
	goto iS
bB:
	wq = 0
	d = az
	e = wq
	f = wq
	g = af
	c = dW
	h = 794
	i = wq
	goto a
iU:
	wp = 0
	d = az
	e = wp
	f = wp
	g = af
	c = fj
	h = 798
	i = wp
	goto a
bC:
	wo = 0
	d = az
	e = wo
	f = wo
	g = af
	c = dX
	h = 804
	i = wo
	goto a
iV:
	B = arh
	C = ari
	D = 0
	E = cF
	F = 811
	G = arj
	goto e
iW:
	arg = 0
	arh = dm
	ari = arg
	arj = arg
	goto iV
aB:
	d = n9
	e = 0
	f = oa
	g = dm
	c = bs
	h = ob
	i = oc
	goto a
aC:
	arf = 0
	n9 = arf
	oa = arf
	ob = n7
	oc = n8
	goto aB
bD:
	n7 = wn
	n8 = 0
	goto aC
S:
	are = 0
	n9 = jP
	oa = are
	ob = jQ
	oc = are
	goto aB
bE:
	jP = dY
	jQ = nF
	goto S
iX:
	jP = fn
	jQ = nG
	goto S
bF:
	jP = dZ
	jQ = nH
	goto S
iY:
	ard = 0
	n9 = arc
	oa = ard
	ob = 811
	oc = ard
	goto aB
iZ:
	wm = 0
	d = arb
	e = wm
	f = wm
	g = cG
	c = bU
	h = 837
	i = wm
	goto a
i0:
	arb = 0
	goto iZ
bG:
	wl = 0
	d = bI
	e = wl
	f = wl
	g = d0
	c = bU
	h = tL
	i = wl
	goto a
i1:
	k = 0
	j = b
	l = 845
	n = ara
	o = ll
	goto b
bH:
	mE = 0
	if n4 == mE {
		f3 = b
		f4 = mE
		f5 = n3
		f6 = n5
		f7 = n6
		goto O
	}
	d = mE
	e = n3
	f = mE
	g = mE
	c = n4
	h = n5
	i = n6
	goto a
tu:
	RT = 0
	RU = m.Env.PyObject_IsTrue(m, di)
	a = m.M
	if RT <= RU {
		RV = RU
		goto tv
	}
	n3 = RT
	n4 = di
	n5 = 474
	n6 = 0
	goto bH
aA:
	aT7 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT7
	nq = 1
	bo = m.Env.PyTuple_FromArray(m, b+64, nq)
	a = m.M
	if bo != 0 {
		goto tx
	}
	k = rM
	j = b
	l = 486
	n = 0
	o = nq
	goto b
tw:
	aTN = m.G1
	aTO = *(*int32)(unsafe.Add(a, uint32(aTN)+uint32(_consts[95])))
	jo = Fn1209(m, aTO)
	a = m.M
	if jo == 0 {
		k = rM
		j = b
		l = 478
		n = 0
		o = no
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jo
	R0 = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = R0
	if R0 == 0 {
		aso = jo
		goto ec
	}
	R1 = *(*int32)(unsafe.Add(a, uint32(jo)))
	if 1073741823 < R1 {
		goto i2
	}
	R2 = R1 + -1
	*(*int32)(unsafe.Add(a, uint32(jo))) = R2
	if R2 != 0 {
		goto i2
	}
	m.Env.X_Py_Dealloc(m, jo)
	a = m.M
i2:
	gS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	R3 = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < R3 {
		goto ty
	}
	*(*int32)(unsafe.Add(a, uint32(gS))) = R3 + 1
ty:
	cv = Fn1213(m, gS)
	a = m.M
	if cv == 0 {
		aso = gS
		goto ec
	}
	R4 = *(*int32)(unsafe.Add(a, uint32(gS)))
	if 1073741823 < R4 {
		goto i3
	}
	R5 = R4 + -1
	*(*int32)(unsafe.Add(a, uint32(gS))) = R5
	if R5 != 0 {
		goto i3
	}
	m.Env.X_Py_Dealloc(m, gS)
	a = m.M
i3:
	R6 = 0
	dJ = Fn1214(m, R6, cv)
	a = m.M
	if dJ == 0 {
		cj = R6
		ck = cv
		cl = 478
		goto r
	}
	R7 = m.G1
	R8 = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[86])))
	R9 = 0
	aTP = *(*int32)(unsafe.Add(a, uint32(R7)+uint32(_consts[156])))
	cT = Fn1215(m, dJ, cv, R8, R8, R9, aTP, R9)
	a = m.M
	if cT == 0 {
		asp = cv
		asq = dJ
		goto eb
	}
	rN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cv == rN {
		np = rN
		goto tz
	}
	aTQ = m.G1
	aTR = m.Env.PyDict_SetItemString(m, cT, aTQ+84701, rN)
	a = m.M
	if aTR < 0 {
		goto a3
	}
	aTS = *(*int32)(unsafe.Add(a, uint32(b)+296))
	np = aTS
tz:
	Sa = *(*int32)(unsafe.Add(a, uint32(np)))
	if 1073741823 < Sa {
		goto i4
	}
	Sb = Sa + -1
	*(*int32)(unsafe.Add(a, uint32(np))) = Sb
	if Sb != 0 {
		goto i4
	}
	m.Env.X_Py_Dealloc(m, np)
	a = m.M
i4:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	aTT = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	aTU = m.G11
	aTV = m.G1
	Sc = *(*int32)(unsafe.Add(a, uint32(aTV)+uint32(_consts[187])))
	if aTT != aTU {
		goto tA
	}
	aTW = m.G9
	aTX = m.Env.PyDict_SetItem(m, cT, Sc, aTW)
	a = m.M
	Sd = aTX
tB:
	Se = 0
	if Se <= Sd {
		goto tC
	}
	u = cv
	v = Se
	w = dJ
	x = 479
	y = cT
	goto d
tA:
	aTY = m.G9
	aTZ = m.Env.PyObject_SetItem(m, cT, Sc, aTY)
	a = m.M
	Sd = aTZ
	goto tB
tC:
	aT0 = m.G1
	aT1 = *(*int32)(unsafe.Add(a, uint32(aT0)+uint32(_consts[86])))
	rO = 0
	rP = Fn1217(m, dJ, aT1, cv, cT, rO, rO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rP
	if rP == rO {
		goto a3
	}
	aT2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, rP)
	a = m.M
	Sf = m.G1
	aT3 = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[1])))
	aT4 = *(*int32)(unsafe.Add(a, uint32(Sf)+uint32(_consts[86])))
	aT5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aT6 = m.Env.PyDict_SetItem(m, aT3, aT4, aT5)
	a = m.M
	if aT6 < 0 {
		goto a3
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Sg = *(*int32)(unsafe.Add(a, uint32(rQ)))
	if 1073741823 < Sg {
		goto i5
	}
	Sh = Sg + -1
	*(*int32)(unsafe.Add(a, uint32(rQ))) = Sh
	if Sh != 0 {
		goto i5
	}
	m.Env.X_Py_Dealloc(m, rQ)
	a = m.M
i5:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	Si = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < Si {
		goto i6
	}
	Sj = Si + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = Sj
	if Sj != 0 {
		goto i6
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
i6:
	Sk = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < Sk {
		goto i7
	}
	Sl = Sk + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = Sl
	if Sl != 0 {
		goto i7
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
i7:
	Sm = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < Sm {
		goto aA
	}
	Sn = Sm + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = Sn
	if Sn != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	goto aA
tx:
	So = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < So {
		goto tD
	}
	*(*int32)(unsafe.Add(a, uint32(bo))) = So + 1
tD:
	ai = Fn1213(m, bo)
	a = m.M
	if ai == 0 {
		oh = bo
		wJ = 486
		goto aY
	}
	Sp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < Sp {
		goto i8
	}
	Sq = Sp + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = Sq
	if Sq != 0 {
		goto i8
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
i8:
	Sr = 0
	aq = Fn1214(m, Sr, ai)
	a = m.M
	if aq == 0 {
		ex = Sr
		ey = bo
		ez = 486
		eA = ai
		goto y
	}
	Ss = m.G1
	St = *(*int32)(unsafe.Add(a, uint32(Ss)+uint32(_consts[91])))
	rR = 0
	aT8 = *(*int32)(unsafe.Add(a, uint32(Ss)+uint32(_consts[156])))
	rS = Fn1215(m, aq, ai, St, St, rR, aT8, rR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = rS
	jp = 486
	if rS == rR {
		h1 = bo
		h2 = aq
		h3 = jp
		h4 = ai
		goto K
	}
	if ai == bo {
		goto tE
	}
	aT9 = m.G1
	aUa = m.Env.PyDict_SetItemString(m, rS, aT9+84701, bo)
	a = m.M
	if aUa < 0 {
		h1 = bo
		h2 = aq
		h3 = jp
		h4 = ai
		goto K
	}
tE:
	Su = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < Su {
		goto i9
	}
	Sv = Su + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = Sv
	if Sv != 0 {
		goto i9
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
i9:
	cU = m.Env.PyDict_New(m)
	a = m.M
	if cU == 0 {
		ask = aq
		asl = jp
		asm = ai
		goto ed
	}
	Sw = m.G1
	aUb = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[233])))
	aUc = *(*int32)(unsafe.Add(a, uint32(Sw)+uint32(_consts[234])))
	aUd = m.Env.PyDict_SetItem(m, cU, aUb, aUc)
	a = m.M
	if aUd < 0 {
		goto Y
	}
	Sx = m.G1
	aUe = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[235])))
	aUf = *(*int32)(unsafe.Add(a, uint32(Sx)+uint32(_consts[197])))
	aUg = m.Env.PyDict_SetItem(m, cU, aUe, aUf)
	a = m.M
	if aUg < 0 {
		goto Y
	}
	Sy = m.G1
	aUh = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[236])))
	aUi = *(*int32)(unsafe.Add(a, uint32(Sy)+uint32(_consts[197])))
	aUj = m.Env.PyDict_SetItem(m, cU, aUh, aUi)
	a = m.M
	if aUj < 0 {
		goto Y
	}
	Sz = m.G1
	aUk = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[237])))
	aUl = *(*int32)(unsafe.Add(a, uint32(Sz)+uint32(_consts[153])))
	aUm = m.Env.PyDict_SetItem(m, cU, aUk, aUl)
	a = m.M
	if aUm < 0 {
		goto Y
	}
	rT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aUn = *(*int32)(unsafe.Add(a, uint32(rT)+4))
	aUo = m.G11
	aUp = m.G1
	SA = *(*int32)(unsafe.Add(a, uint32(aUp)+uint32(_consts[31])))
	if aUn != aUo {
		goto tF
	}
	aUq = m.Env.PyDict_SetItem(m, rT, SA, cU)
	a = m.M
	SB = aUq
tG:
	if SB < 0 {
		goto Y
	}
	SC = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < SC {
		goto ja
	}
	SD = SC + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = SD
	if SD != 0 {
		goto ja
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
ja:
	rU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aUs = *(*int32)(unsafe.Add(a, uint32(rU)+4))
	aUt = m.G11
	aUu = m.G1
	SE = *(*int32)(unsafe.Add(a, uint32(aUu)+uint32(_consts[238])))
	if aUs != aUt {
		goto tH
	}
	aUv = m.G14
	aUw = m.Env.PyDict_SetItem(m, rU, SE, aUv)
	a = m.M
	SF = aUw
tI:
	SG = 0
	if SG <= SF {
		goto tJ
	}
	u = 0
	v = SG
	w = aq
	x = 488
	y = ai
	goto d
tF:
	aUr = m.Env.PyObject_SetItem(m, rT, SA, cU)
	a = m.M
	SB = aUr
	goto tG
tH:
	aUx = m.G14
	aUy = m.Env.PyObject_SetItem(m, rU, SE, aUx)
	a = m.M
	SF = aUy
	goto tI
tJ:
	rV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aUz = *(*int32)(unsafe.Add(a, uint32(rV)+4))
	aUA = m.G11
	aUB = m.G1
	SH = *(*int32)(unsafe.Add(a, uint32(aUB)+uint32(_consts[235])))
	if aUz != aUA {
		goto tK
	}
	aUC = m.G5
	aUD = m.Env.PyDict_SetItem(m, rV, SH, aUC)
	a = m.M
	SI = aUD
tL:
	SJ = 0
	if SJ <= SI {
		goto tM
	}
	u = 0
	v = SJ
	w = aq
	x = 491
	y = ai
	goto d
tK:
	aUE = m.G5
	aUF = m.Env.PyObject_SetItem(m, rV, SH, aUE)
	a = m.M
	SI = aUF
	goto tL
tM:
	rW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aUG = *(*int32)(unsafe.Add(a, uint32(rW)+4))
	aUH = m.G11
	aUI = m.G1
	SK = *(*int32)(unsafe.Add(a, uint32(aUI)+uint32(_consts[236])))
	if aUG != aUH {
		goto tN
	}
	aUJ = m.G5
	aUK = m.Env.PyDict_SetItem(m, rW, SK, aUJ)
	a = m.M
	SL = aUK
tO:
	rX = 0
	if rX <= SL {
		goto tP
	}
	u = 0
	v = rX
	w = aq
	x = 492
	y = ai
	goto d
tN:
	aUL = m.G5
	aUM = m.Env.PyObject_SetItem(m, rW, SK, aUL)
	a = m.M
	SL = aUM
	goto tO
tP:
	eX = m.Env.PyDict_New(m)
	a = m.M
	if eX == 0 {
		p = 0
		q = rX
		r = aq
		s = 495
		t = ai
		goto c
	}
	SM = m.G1
	aUN = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[154])))
	aUO = *(*int32)(unsafe.Add(a, uint32(SM)+uint32(_consts[178])))
	aUP = m.Env.PyDict_SetItem(m, eX, aUN, aUO)
	a = m.M
	if aUP < 0 {
		goto ef
	}
	kB = m.G1
	aUQ = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[239])))
	SN = 0
	aUR = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[156])))
	aUS = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[1])))
	aUT = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[240])))
	eY = Fn1212(m, kB+692068, 2, aUQ, SN, aUR, aUS, aUT)
	a = m.M
	if eY == SN {
		goto ef
	}
	aUU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eY)+76)) = eX
	kC = *(*int32)(unsafe.Add(a, uint32(eX)))
	if 1073741823 < kC {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = kC + 1
	if kC == 1073741823 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(eX))) = kC
	if kC != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, eX)
	a = m.M
bI:
	gT = Fn1218(m, eY)
	a = m.M
	if gT == 0 {
		rY = 0
		d = rY
		e = rY
		f = rY
		g = eY
		c = aq
		h = 495
		i = ai
		goto a
	}
	SO = *(*int32)(unsafe.Add(a, uint32(eY)))
	if 1073741823 < SO {
		goto jb
	}
	SP = SO + -1
	*(*int32)(unsafe.Add(a, uint32(eY))) = SP
	if SP != 0 {
		goto jb
	}
	m.Env.X_Py_Dealloc(m, eY)
	a = m.M
jb:
	rZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aUV = *(*int32)(unsafe.Add(a, uint32(rZ)+4))
	aUW = m.G11
	aUX = m.G1
	SQ = *(*int32)(unsafe.Add(a, uint32(aUX)+uint32(_consts[181])))
	if aUV != aUW {
		goto tQ
	}
	aUY = m.Env.PyDict_SetItem(m, rZ, SQ, gT)
	a = m.M
	SR = aUY
tR:
	if 0 <= SR {
		goto tS
	}
	asj = gT
	goto ee
tQ:
	aUZ = m.Env.PyObject_SetItem(m, rZ, SQ, gT)
	a = m.M
	SR = aUZ
	goto tR
tS:
	SS = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < SS {
		goto jc
	}
	ST = SS + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = ST
	if ST != 0 {
		goto jc
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
jc:
	dK = m.Env.PyDict_New(m)
	a = m.M
	if dK == 0 {
		SU = 0
		u = SU
		v = SU
		w = aq
		x = 499
		y = ai
		goto d
	}
	SV = m.G1
	aU0 = *(*int32)(unsafe.Add(a, uint32(SV)+uint32(_consts[173])))
	aU1 = *(*int32)(unsafe.Add(a, uint32(SV)+uint32(_consts[167])))
	aU2 = m.Env.PyDict_SetItem(m, dK, aU0, aU1)
	a = m.M
	if aU2 < 0 {
		goto a4
	}
	SW = m.G1
	aU3 = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[154])))
	aU4 = *(*int32)(unsafe.Add(a, uint32(SW)+uint32(_consts[174])))
	aU5 = m.Env.PyDict_SetItem(m, dK, aU3, aU4)
	a = m.M
	if aU5 < 0 {
		goto a4
	}
	kD = m.G1
	aU6 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[241])))
	SX = 0
	aU7 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[156])))
	aU8 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[1])))
	aU9 = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[242])))
	eZ = Fn1212(m, kD+692084, 2, aU6, SX, aU7, aU8, aU9)
	a = m.M
	if eZ == SX {
		goto a4
	}
	aVa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eZ)+76)) = dK
	kE = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < kE {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = kE + 1
	if kE == 1073741823 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(dK))) = kE
	if kE != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
bJ:
	gU = Fn1218(m, eZ)
	a = m.M
	if gU == 0 {
		r0 = 0
		d = r0
		e = r0
		f = r0
		g = eZ
		c = aq
		h = 499
		i = ai
		goto a
	}
	SY = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if 1073741823 < SY {
		goto jd
	}
	SZ = SY + -1
	*(*int32)(unsafe.Add(a, uint32(eZ))) = SZ
	if SZ != 0 {
		goto jd
	}
	m.Env.X_Py_Dealloc(m, eZ)
	a = m.M
jd:
	r1 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aVb = *(*int32)(unsafe.Add(a, uint32(r1)+4))
	aVc = m.G11
	aVd = m.G1
	S0 = *(*int32)(unsafe.Add(a, uint32(aVd)+uint32(_consts[177])))
	if aVb != aVc {
		goto tT
	}
	aVe = m.Env.PyDict_SetItem(m, r1, S0, gU)
	a = m.M
	S1 = aVe
tU:
	if 0 <= S1 {
		goto tV
	}
	asi = gU
	goto eg
tT:
	aVf = m.Env.PyObject_SetItem(m, r1, S0, gU)
	a = m.M
	S1 = aVf
	goto tU
tV:
	S2 = *(*int32)(unsafe.Add(a, uint32(gU)))
	if 1073741823 < S2 {
		goto je
	}
	S3 = S2 + -1
	*(*int32)(unsafe.Add(a, uint32(gU))) = S3
	if S3 != 0 {
		goto je
	}
	m.Env.X_Py_Dealloc(m, gU)
	a = m.M
je:
	dL = m.Env.PyDict_New(m)
	a = m.M
	if dL == 0 {
		S4 = 0
		u = S4
		v = S4
		w = aq
		x = 503
		y = ai
		goto d
	}
	S5 = m.G1
	aVg = *(*int32)(unsafe.Add(a, uint32(S5)+uint32(_consts[243])))
	aVh = *(*int32)(unsafe.Add(a, uint32(S5)+uint32(_consts[244])))
	aVi = m.Env.PyDict_SetItem(m, dL, aVg, aVh)
	a = m.M
	if aVi < 0 {
		goto a5
	}
	S6 = m.G1
	aVj = *(*int32)(unsafe.Add(a, uint32(S6)+uint32(_consts[154])))
	aVk = *(*int32)(unsafe.Add(a, uint32(S6)+uint32(_consts[244])))
	aVl = m.Env.PyDict_SetItem(m, dL, aVj, aVk)
	a = m.M
	if aVl < 0 {
		goto a5
	}
	kF = m.G1
	aVm = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[245])))
	S7 = 0
	aVn = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[156])))
	aVo = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[1])))
	aVp = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[246])))
	e0 = Fn1212(m, kF+692100, 2, aVm, S7, aVn, aVo, aVp)
	a = m.M
	if e0 == S7 {
		goto a5
	}
	aVq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e0)+76)) = dL
	kG = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < kG {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = kG + 1
	if kG == 1073741823 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(dL))) = kG
	if kG != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
bK:
	gV = Fn1218(m, e0)
	a = m.M
	if gV == 0 {
		r2 = 0
		d = r2
		e = r2
		f = r2
		g = e0
		c = aq
		h = 503
		i = ai
		goto a
	}
	S8 = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < S8 {
		goto jf
	}
	S9 = S8 + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = S9
	if S9 != 0 {
		goto jf
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
jf:
	r3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aVr = *(*int32)(unsafe.Add(a, uint32(r3)+4))
	aVs = m.G11
	aVt = m.G1
	Ta = *(*int32)(unsafe.Add(a, uint32(aVt)+uint32(_consts[247])))
	if aVr != aVs {
		goto tW
	}
	aVu = m.Env.PyDict_SetItem(m, r3, Ta, gV)
	a = m.M
	Tb = aVu
tX:
	if 0 <= Tb {
		goto tY
	}
	ash = gV
	goto eh
tW:
	aVv = m.Env.PyObject_SetItem(m, r3, Ta, gV)
	a = m.M
	Tb = aVv
	goto tX
tY:
	Tc = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < Tc {
		goto jg
	}
	Td = Tc + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = Td
	if Td != 0 {
		goto jg
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
jg:
	aVw = m.G1
	aVx = *(*int32)(unsafe.Add(a, uint32(aVw)+uint32(_consts[91])))
	aVy = *(*int32)(unsafe.Add(a, uint32(b)+296))
	r4 = 0
	gW = Fn1217(m, aq, aVx, ai, aVy, r4, r4)
	a = m.M
	if gW == r4 {
		mG = aq
		mH = jp
		mI = ai
		goto W
	}
	aVz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, gW)
	a = m.M
	Te = m.G1
	aVA = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[1])))
	aVB = *(*int32)(unsafe.Add(a, uint32(Te)+uint32(_consts[91])))
	aVC = m.Env.PyDict_SetItem(m, aVA, aVB, gW)
	a = m.M
	if !(0 <= aVC) {
		p = gW
		q = 0
		r = aq
		s = jp
		t = ai
		goto c
	}
	Tf = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < Tf {
		goto jh
	}
	Tg = Tf + -1
	*(*int32)(unsafe.Add(a, uint32(gW))) = Tg
	if Tg != 0 {
		goto jh
	}
	m.Env.X_Py_Dealloc(m, gW)
	a = m.M
jh:
	r5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Th = *(*int32)(unsafe.Add(a, uint32(r5)))
	if 1073741823 < Th {
		goto ji
	}
	Ti = Th + -1
	*(*int32)(unsafe.Add(a, uint32(r5))) = Ti
	if Ti != 0 {
		goto ji
	}
	m.Env.X_Py_Dealloc(m, r5)
	a = m.M
ji:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	Tj = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < Tj {
		goto jj
	}
	Tk = Tj + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = Tk
	if Tk != 0 {
		goto jj
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
jj:
	Tl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < Tl {
		goto jk
	}
	Tm = Tl + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = Tm
	if Tm != 0 {
		goto jk
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
jk:
	cV = m.Env.PyDict_New(m)
	a = m.M
	if cV == 0 {
		Y = 520
		Z = nq
		goto h
	}
	Tn = 0
	aVD = m.G1
	aVE = *(*int32)(unsafe.Add(a, uint32(aVD)+uint32(_consts[235])))
	aVF = m.G5
	aVG = m.Env.PyDict_SetItem(m, cV, aVE, aVF)
	a = m.M
	if aVG < Tn {
		wG = Tn
		goto a6
	}
	r6 = 0
	aVH = m.G1
	aVI = *(*int32)(unsafe.Add(a, uint32(aVH)+uint32(_consts[236])))
	aVJ = m.G5
	aVK = m.Env.PyDict_SetItem(m, cV, aVI, aVJ)
	a = m.M
	if aVK < r6 {
		wG = r6
		goto a6
	}
	cw = m.Env.PyDict_New(m)
	a = m.M
	if cw == 0 {
		wG = r6
		goto a6
	}
	To = m.G1
	aVL = *(*int32)(unsafe.Add(a, uint32(To)+uint32(_consts[237])))
	aVM = *(*int32)(unsafe.Add(a, uint32(To)+uint32(_consts[153])))
	aVN = m.Env.PyDict_SetItem(m, cw, aVL, aVM)
	a = m.M
	if aVN < 0 {
		goto Z
	}
	Tp = m.G1
	aVO = *(*int32)(unsafe.Add(a, uint32(Tp)+uint32(_consts[235])))
	aVP = *(*int32)(unsafe.Add(a, uint32(Tp)+uint32(_consts[197])))
	aVQ = m.Env.PyDict_SetItem(m, cw, aVO, aVP)
	a = m.M
	if aVQ < 0 {
		goto Z
	}
	Tq = m.G1
	aVR = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[236])))
	aVS = *(*int32)(unsafe.Add(a, uint32(Tq)+uint32(_consts[197])))
	aVT = m.Env.PyDict_SetItem(m, cw, aVR, aVS)
	a = m.M
	if aVT < 0 {
		goto Z
	}
	Tr = m.G1
	aVU = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[154])))
	aVV = *(*int32)(unsafe.Add(a, uint32(Tr)+uint32(_consts[248])))
	aVW = m.Env.PyDict_SetItem(m, cw, aVU, aVV)
	a = m.M
	if aVW < 0 {
		goto Z
	}
	kH = m.G1
	r7 = 0
	aVX = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[92])))
	aVY = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[156])))
	aVZ = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[1])))
	aV0 = *(*int32)(unsafe.Add(a, uint32(kH)+uint32(_consts[249])))
	r8 = Fn1212(m, kH+692116, r7, aVX, r7, aVY, aVZ, aV0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = r8
	if r8 == r7 {
		goto Z
	}
	aV1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, r8)
	a = m.M
	Ts = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(Ts)+68)) = cV
	Tt = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < Tt {
		Tu = Ts
		goto tZ
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = Tt + 1
	aV2 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Tu = aV2
tZ:
	*(*int32)(unsafe.Add(a, uint32(Tu)+76)) = cw
	Tv = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < Tv {
		goto t0
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = Tv + 1
t0:
	Tw = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < Tw {
		goto jl
	}
	Tx = Tw + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = Tx
	if Tx != 0 {
		goto jl
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
jl:
	Ty = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < Ty {
		goto jm
	}
	Tz = Ty + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = Tz
	if Tz != 0 {
		goto jm
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
jm:
	TA = 0
	TB = m.G1
	aV3 = *(*int32)(unsafe.Add(a, uint32(TB)+uint32(_consts[1])))
	aV4 = *(*int32)(unsafe.Add(a, uint32(TB)+uint32(_consts[92])))
	aV5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aV6 = m.Env.PyDict_SetItem(m, aV3, aV4, aV5)
	a = m.M
	if !(TA <= aV6) {
		k = 0
		j = b
		l = 520
		n = TA
		o = nq
		goto b
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	TC = *(*int32)(unsafe.Add(a, uint32(r9)))
	if 1073741823 < TC {
		goto jn
	}
	TD = TC + -1
	*(*int32)(unsafe.Add(a, uint32(r9))) = TD
	if TD != 0 {
		goto jn
	}
	m.Env.X_Py_Dealloc(m, r9)
	a = m.M
jn:
	TE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = TE
	aV7 = m.G39
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV7
	TF = 1
	dM = m.Env.PyTuple_FromArray(m, b+64, TF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = dM
	if dM == 0 {
		b0 = 0
		bh = b
		b1 = TE
		c5 = 528
		c6 = TF
		goto v
	}
	TG = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < TG {
		goto t1
	}
	*(*int32)(unsafe.Add(a, uint32(dM))) = TG + 1
t1:
	ay = Fn1213(m, dM)
	a = m.M
	if ay == 0 {
		TH = 0
		bd = TH
		be = TH
		bf = dM
		bg = 528
		goto n
	}
	TI = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < TI {
		goto jo
	}
	TJ = TI + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = TJ
	if TJ != 0 {
		goto jo
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
jo:
	TK = 0
	aI = Fn1214(m, TK, ay)
	a = m.M
	if aI == 0 {
		c2 = 528
		c3 = ay
		c4 = TK
		goto u
	}
	TL = m.G1
	TM = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[93])))
	TN = 0
	aV8 = *(*int32)(unsafe.Add(a, uint32(TL)+uint32(_consts[156])))
	P = Fn1215(m, aI, ay, TM, TM, TN, aV8, TN)
	a = m.M
	if P == 0 {
		asf = 0
		goto ei
	}
	sa = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ay == sa {
		nr = sa
		goto t2
	}
	aV9 = m.G1
	aWa = m.Env.PyDict_SetItemString(m, P, aV9+84701, sa)
	a = m.M
	if aWa < 0 {
		goto M
	}
	aWb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	nr = aWb
t2:
	TO = *(*int32)(unsafe.Add(a, uint32(nr)))
	if 1073741823 < TO {
		goto jp
	}
	TP = TO + -1
	*(*int32)(unsafe.Add(a, uint32(nr))) = TP
	if TP != 0 {
		goto jp
	}
	m.Env.X_Py_Dealloc(m, nr)
	a = m.M
jp:
	TQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = TQ
	sb = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sb
	if sb == TQ {
		goto M
	}
	TR = m.G1
	aWc = *(*int32)(unsafe.Add(a, uint32(TR)+uint32(_consts[233])))
	aWd = *(*int32)(unsafe.Add(a, uint32(TR)+uint32(_consts[250])))
	aWe = m.Env.PyDict_SetItem(m, sb, aWc, aWd)
	a = m.M
	if aWe < 0 {
		goto M
	}
	TS = m.G1
	aWf = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aWg = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[235])))
	aWh = *(*int32)(unsafe.Add(a, uint32(TS)+uint32(_consts[197])))
	aWi = m.Env.PyDict_SetItem(m, aWf, aWg, aWh)
	a = m.M
	if aWi < 0 {
		goto M
	}
	TT = m.G1
	aWj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aWk = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[236])))
	aWl = *(*int32)(unsafe.Add(a, uint32(TT)+uint32(_consts[197])))
	aWm = m.Env.PyDict_SetItem(m, aWj, aWk, aWl)
	a = m.M
	if aWm < 0 {
		goto M
	}
	TU = m.G1
	aWn = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aWo = *(*int32)(unsafe.Add(a, uint32(TU)+uint32(_consts[237])))
	aWp = *(*int32)(unsafe.Add(a, uint32(TU)+uint32(_consts[153])))
	aWq = m.Env.PyDict_SetItem(m, aWn, aWo, aWp)
	a = m.M
	if aWq < 0 {
		goto M
	}
	aWr = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aWs = m.G11
	aWt = m.G1
	TV = *(*int32)(unsafe.Add(a, uint32(aWt)+uint32(_consts[31])))
	TW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aWr != aWs {
		goto t3
	}
	aWu = m.Env.PyDict_SetItem(m, P, TV, TW)
	a = m.M
	TX = aWu
t4:
	if TX < 0 {
		goto M
	}
	sc = *(*int32)(unsafe.Add(a, uint32(b)+296))
	TY = *(*int32)(unsafe.Add(a, uint32(sc)))
	if 1073741823 < TY {
		goto jq
	}
	TZ = TY + -1
	*(*int32)(unsafe.Add(a, uint32(sc))) = TZ
	if TZ != 0 {
		goto jq
	}
	m.Env.X_Py_Dealloc(m, sc)
	a = m.M
jq:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	aWw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aWx = m.G11
	aWy = m.G1
	T1 = *(*int32)(unsafe.Add(a, uint32(aWy)+uint32(_consts[238])))
	if aWw != aWx {
		goto t5
	}
	aWz = m.G39
	aWA = m.Env.PyDict_SetItem(m, P, T1, aWz)
	a = m.M
	T2 = aWA
t6:
	T3 = 0
	if T3 <= T2 {
		goto t7
	}
	u = P
	v = T3
	w = aI
	x = 530
	y = ay
	goto d
t3:
	aWv = m.Env.PyObject_SetItem(m, P, TV, TW)
	a = m.M
	TX = aWv
	goto t4
t5:
	aWB = m.G39
	aWC = m.Env.PyObject_SetItem(m, P, T1, aWB)
	a = m.M
	T2 = aWC
	goto t6
t7:
	aWD = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aWE = m.G11
	aWF = m.G1
	T4 = *(*int32)(unsafe.Add(a, uint32(aWF)+uint32(_consts[235])))
	if aWD != aWE {
		goto t8
	}
	aWG = m.G5
	aWH = m.Env.PyDict_SetItem(m, P, T4, aWG)
	a = m.M
	T5 = aWH
t9:
	T6 = 0
	if T6 <= T5 {
		goto ua
	}
	u = P
	v = T6
	w = aI
	x = 533
	y = ay
	goto d
t8:
	aWI = m.G5
	aWJ = m.Env.PyObject_SetItem(m, P, T4, aWI)
	a = m.M
	T5 = aWJ
	goto t9
ua:
	aWK = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aWL = m.G11
	aWM = m.G1
	T7 = *(*int32)(unsafe.Add(a, uint32(aWM)+uint32(_consts[236])))
	if aWK != aWL {
		goto ub
	}
	aWN = m.G5
	aWO = m.Env.PyDict_SetItem(m, P, T7, aWN)
	a = m.M
	T8 = aWO
uc:
	sd = 0
	if sd <= T8 {
		goto ud
	}
	u = P
	v = sd
	w = aI
	x = 534
	y = ay
	goto d
ub:
	aWP = m.G5
	aWQ = m.Env.PyObject_SetItem(m, P, T7, aWP)
	a = m.M
	T8 = aWQ
	goto uc
ud:
	se = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = se
	if se == 0 {
		p = P
		q = sd
		r = aI
		s = 537
		t = ay
		goto c
	}
	T9 = m.G1
	aWR = *(*int32)(unsafe.Add(a, uint32(T9)+uint32(_consts[154])))
	aWS = *(*int32)(unsafe.Add(a, uint32(T9)+uint32(_consts[178])))
	aWT = m.Env.PyDict_SetItem(m, se, aWR, aWS)
	a = m.M
	if aWT < 0 {
		goto a7
	}
	kI = m.G1
	aWU = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[251])))
	Ua = 0
	aWV = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[156])))
	aWW = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[1])))
	aWX = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[252])))
	e1 = Fn1212(m, kI+692132, 2, aWU, Ua, aWV, aWW, aWX)
	a = m.M
	if e1 == Ua {
		goto a7
	}
	aWY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e1)
	a = m.M
	sf = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(e1)+76)) = sf
	Ub = *(*int32)(unsafe.Add(a, uint32(sf)))
	if 1073741823 < Ub {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(sf))) = Ub + 1
	sg = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Uc = *(*int32)(unsafe.Add(a, uint32(sg)))
	if 1073741823 < Uc {
		goto bL
	}
	Ud = Uc + -1
	*(*int32)(unsafe.Add(a, uint32(sg))) = Ud
	if Ud != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, sg)
	a = m.M
bL:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	Ue = Fn1218(m, e1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Ue
	if Ue == 0 {
		Uf = 0
		d = P
		e = Uf
		f = Uf
		g = e1
		c = aI
		h = 537
		i = ay
		goto a
	}
	Ug = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < Ug {
		goto jr
	}
	Uh = Ug + -1
	*(*int32)(unsafe.Add(a, uint32(e1))) = Uh
	if Uh != 0 {
		goto jr
	}
	m.Env.X_Py_Dealloc(m, e1)
	a = m.M
jr:
	aWZ = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aW0 = m.G11
	aW1 = m.G1
	Ui = *(*int32)(unsafe.Add(a, uint32(aW1)+uint32(_consts[181])))
	Uj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aWZ != aW0 {
		goto ue
	}
	aW2 = m.Env.PyDict_SetItem(m, P, Ui, Uj)
	a = m.M
	Uk = aW2
uf:
	if Uk < 0 {
		goto a7
	}
	sh = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Ul = *(*int32)(unsafe.Add(a, uint32(sh)))
	if 1073741823 < Ul {
		goto js
	}
	Um = Ul + -1
	*(*int32)(unsafe.Add(a, uint32(sh))) = Um
	if Um != 0 {
		goto js
	}
	m.Env.X_Py_Dealloc(m, sh)
	a = m.M
js:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	si = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = si
	if si != 0 {
		goto ug
	}
	p = P
	q = 0
	r = aI
	s = 541
	t = ay
	goto c
ue:
	aW3 = m.Env.PyObject_SetItem(m, P, Ui, Uj)
	a = m.M
	Uk = aW3
	goto uf
ug:
	Un = m.G1
	aW4 = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[173])))
	aW5 = *(*int32)(unsafe.Add(a, uint32(Un)+uint32(_consts[167])))
	aW6 = m.Env.PyDict_SetItem(m, si, aW4, aW5)
	a = m.M
	if aW6 < 0 {
		goto au
	}
	Uo = m.G1
	aW7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aW8 = *(*int32)(unsafe.Add(a, uint32(Uo)+uint32(_consts[154])))
	aW9 = *(*int32)(unsafe.Add(a, uint32(Uo)+uint32(_consts[174])))
	aXa = m.Env.PyDict_SetItem(m, aW7, aW8, aW9)
	a = m.M
	if aXa < 0 {
		goto au
	}
	kJ = m.G1
	aXb = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[253])))
	Up = 0
	aXc = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[156])))
	aXd = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[1])))
	aXe = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[254])))
	e2 = Fn1212(m, kJ+692148, 2, aXb, Up, aXc, aXd, aXe)
	a = m.M
	if e2 == Up {
		goto au
	}
	aXf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e2)
	a = m.M
	sj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(e2)+76)) = sj
	Uq = *(*int32)(unsafe.Add(a, uint32(sj)))
	if 1073741823 < Uq {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(sj))) = Uq + 1
	sk = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Ur = *(*int32)(unsafe.Add(a, uint32(sk)))
	if 1073741823 < Ur {
		goto bM
	}
	Us = Ur + -1
	*(*int32)(unsafe.Add(a, uint32(sk))) = Us
	if Us != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, sk)
	a = m.M
bM:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	Ut = Fn1218(m, e2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Ut
	if Ut == 0 {
		Uu = 0
		d = P
		e = Uu
		f = Uu
		g = e2
		c = aI
		h = 541
		i = ay
		goto a
	}
	Uv = *(*int32)(unsafe.Add(a, uint32(e2)))
	if 1073741823 < Uv {
		goto jt
	}
	Uw = Uv + -1
	*(*int32)(unsafe.Add(a, uint32(e2))) = Uw
	if Uw != 0 {
		goto jt
	}
	m.Env.X_Py_Dealloc(m, e2)
	a = m.M
jt:
	aXg = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aXh = m.G11
	aXi = m.G1
	Ux = *(*int32)(unsafe.Add(a, uint32(aXi)+uint32(_consts[177])))
	Uy = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aXg != aXh {
		goto uh
	}
	aXj = m.Env.PyDict_SetItem(m, P, Ux, Uy)
	a = m.M
	Uz = aXj
ui:
	if Uz < 0 {
		goto au
	}
	sl = *(*int32)(unsafe.Add(a, uint32(b)+296))
	UA = *(*int32)(unsafe.Add(a, uint32(sl)))
	if 1073741823 < UA {
		goto ju
	}
	UB = UA + -1
	*(*int32)(unsafe.Add(a, uint32(sl))) = UB
	if UB != 0 {
		goto ju
	}
	m.Env.X_Py_Dealloc(m, sl)
	a = m.M
ju:
	UC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = UC
	sm = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sm
	if sm == UC {
		goto aa
	}
	UD = m.G1
	aXl = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[243])))
	aXm = *(*int32)(unsafe.Add(a, uint32(UD)+uint32(_consts[255])))
	aXn = m.Env.PyDict_SetItem(m, sm, aXl, aXm)
	a = m.M
	if aXn < 0 {
		goto aa
	}
	UE = m.G1
	aXo = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aXp = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[154])))
	aXq = *(*int32)(unsafe.Add(a, uint32(UE)+uint32(_consts[255])))
	aXr = m.Env.PyDict_SetItem(m, aXo, aXp, aXq)
	a = m.M
	if aXr < 0 {
		goto aa
	}
	kK = m.G1
	aXs = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[256])))
	UF = 0
	aXt = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[156])))
	aXu = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[1])))
	aXv = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[257])))
	e3 = Fn1212(m, kK+692164, 2, aXs, UF, aXt, aXu, aXv)
	a = m.M
	if e3 == UF {
		goto aa
	}
	aXw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e3)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(e3)+76)) = sn
	UG = *(*int32)(unsafe.Add(a, uint32(sn)))
	if 1073741823 < UG {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(sn))) = UG + 1
	so = *(*int32)(unsafe.Add(a, uint32(b)+296))
	UH = *(*int32)(unsafe.Add(a, uint32(so)))
	if 1073741823 < UH {
		goto bN
	}
	UI = UH + -1
	*(*int32)(unsafe.Add(a, uint32(so))) = UI
	if UI != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, so)
	a = m.M
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	UJ = Fn1218(m, e3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = UJ
	if UJ != 0 {
		goto uj
	}
	UK = 0
	d = P
	e = UK
	f = UK
	g = e3
	c = aI
	h = 545
	i = ay
	goto a
uh:
	aXk = m.Env.PyObject_SetItem(m, P, Ux, Uy)
	a = m.M
	Uz = aXk
	goto ui
uj:
	UL = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < UL {
		goto jv
	}
	UM = UL + -1
	*(*int32)(unsafe.Add(a, uint32(e3))) = UM
	if UM != 0 {
		goto jv
	}
	m.Env.X_Py_Dealloc(m, e3)
	a = m.M
jv:
	aXx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aXy = m.G11
	aXz = m.G1
	UN = *(*int32)(unsafe.Add(a, uint32(aXz)+uint32(_consts[258])))
	UO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aXx != aXy {
		goto uk
	}
	aXA = m.Env.PyDict_SetItem(m, P, UN, UO)
	a = m.M
	UP = aXA
ul:
	if UP < 0 {
		goto aa
	}
	sp = *(*int32)(unsafe.Add(a, uint32(b)+296))
	UQ = *(*int32)(unsafe.Add(a, uint32(sp)))
	if 1073741823 < UQ {
		goto jw
	}
	UR = UQ + -1
	*(*int32)(unsafe.Add(a, uint32(sp))) = UR
	if UR != 0 {
		goto jw
	}
	m.Env.X_Py_Dealloc(m, sp)
	a = m.M
jw:
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ns
	aXC = m.G1
	aXD = *(*int32)(unsafe.Add(a, uint32(aXC)+uint32(_consts[93])))
	sq = Fn1217(m, aI, aXD, ay, P, ns, ns)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sq
	if sq == ns {
		goto ej
	}
	aXE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sq)
	a = m.M
	US = m.G1
	aXF = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[1])))
	aXG = *(*int32)(unsafe.Add(a, uint32(US)+uint32(_consts[93])))
	aXH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aXI = m.Env.PyDict_SetItem(m, aXF, aXG, aXH)
	a = m.M
	if aXI < 0 {
		goto ej
	}
	sr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	UT = *(*int32)(unsafe.Add(a, uint32(sr)))
	if 1073741823 < UT {
		goto jx
	}
	UU = UT + -1
	*(*int32)(unsafe.Add(a, uint32(sr))) = UU
	if UU != 0 {
		goto jx
	}
	m.Env.X_Py_Dealloc(m, sr)
	a = m.M
jx:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	UV = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < UV {
		goto jy
	}
	UW = UV + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = UW
	if UW != 0 {
		goto jy
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
jy:
	UX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < UX {
		goto jz
	}
	UY = UX + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = UY
	if UY != 0 {
		goto jz
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
jz:
	UZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < UZ {
		goto jA
	}
	U0 = UZ + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = U0
	if U0 != 0 {
		goto jA
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
jA:
	U1 = 1
	cW = m.Env.PyDict_New(m)
	a = m.M
	if cW != 0 {
		goto um
	}
	aP = 562
	aQ = U1
	goto j
uk:
	aXB = m.Env.PyObject_SetItem(m, P, UN, UO)
	a = m.M
	UP = aXB
	goto ul
um:
	U2 = 0
	aXJ = m.G1
	aXK = *(*int32)(unsafe.Add(a, uint32(aXJ)+uint32(_consts[235])))
	aXL = m.G5
	aXM = m.Env.PyDict_SetItem(m, cW, aXK, aXL)
	a = m.M
	if aXM < U2 {
		wF = U2
		goto a8
	}
	ss = 0
	aXN = m.G1
	aXO = *(*int32)(unsafe.Add(a, uint32(aXN)+uint32(_consts[236])))
	aXP = m.G5
	aXQ = m.Env.PyDict_SetItem(m, cW, aXO, aXP)
	a = m.M
	if aXQ < ss {
		wF = ss
		goto a8
	}
	cx = m.Env.PyDict_New(m)
	a = m.M
	if cx == 0 {
		wF = ss
		goto a8
	}
	U3 = m.G1
	aXR = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[237])))
	aXS = *(*int32)(unsafe.Add(a, uint32(U3)+uint32(_consts[153])))
	aXT = m.Env.PyDict_SetItem(m, cx, aXR, aXS)
	a = m.M
	if aXT < 0 {
		goto ab
	}
	U4 = m.G1
	aXU = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[235])))
	aXV = *(*int32)(unsafe.Add(a, uint32(U4)+uint32(_consts[197])))
	aXW = m.Env.PyDict_SetItem(m, cx, aXU, aXV)
	a = m.M
	if aXW < 0 {
		goto ab
	}
	U5 = m.G1
	aXX = *(*int32)(unsafe.Add(a, uint32(U5)+uint32(_consts[236])))
	aXY = *(*int32)(unsafe.Add(a, uint32(U5)+uint32(_consts[197])))
	aXZ = m.Env.PyDict_SetItem(m, cx, aXX, aXY)
	a = m.M
	if aXZ < 0 {
		goto ab
	}
	U6 = m.G1
	aX0 = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[154])))
	aX1 = *(*int32)(unsafe.Add(a, uint32(U6)+uint32(_consts[259])))
	aX2 = m.Env.PyDict_SetItem(m, cx, aX0, aX1)
	a = m.M
	if aX2 < 0 {
		goto ab
	}
	kL = m.G1
	st = 0
	aX3 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[94])))
	aX4 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[156])))
	aX5 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[1])))
	aX6 = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[260])))
	dN = Fn1212(m, kL+692180, st, aX3, st, aX4, aX5, aX6)
	a = m.M
	if dN == st {
		goto ab
	}
	aX7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+68)) = cW
	U7 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < U7 {
		goto un
	}
	*(*int32)(unsafe.Add(a, uint32(cW))) = U7 + 1
un:
	*(*int32)(unsafe.Add(a, uint32(dN)+76)) = cx
	U8 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < U8 {
		goto uo
	}
	*(*int32)(unsafe.Add(a, uint32(cx))) = U8 + 1
uo:
	U9 = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < U9 {
		goto jB
	}
	Va = U9 + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = Va
	if Va != 0 {
		goto jB
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
jB:
	Vb = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < Vb {
		goto jC
	}
	Vc = Vb + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = Vc
	if Vc != 0 {
		goto jC
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
jC:
	Vd = 0
	Ve = m.G1
	aX8 = *(*int32)(unsafe.Add(a, uint32(Ve)+uint32(_consts[1])))
	aX9 = *(*int32)(unsafe.Add(a, uint32(Ve)+uint32(_consts[94])))
	aYa = m.Env.PyDict_SetItem(m, aX8, aX9, dN)
	a = m.M
	if !(Vd <= aYa) {
		cj = Vd
		ck = dN
		cl = 562
		goto r
	}
	Vf = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < Vf {
		goto jD
	}
	Vg = Vf + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = Vg
	if Vg != 0 {
		goto jD
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
jD:
	Vh = 0
	cy = m.Env.PySet_New(m, Vh)
	a = m.M
	if cy == 0 {
		k = 0
		j = b
		l = 575
		n = Vh
		o = U1
		goto b
	}
	aYb = m.G28
	aYc = m.Env.PySet_Add(m, cy, aYb)
	a = m.M
	if aYc < 0 {
		goto N
	}
	aYd = m.G29
	aYe = m.Env.PySet_Add(m, cy, aYd)
	a = m.M
	if aYe < 0 {
		goto N
	}
	aYf = m.G27
	aYg = m.Env.PySet_Add(m, cy, aYf)
	a = m.M
	if aYg < 0 {
		goto N
	}
	aYh = m.G35
	aYi = m.Env.PySet_Add(m, cy, aYh)
	a = m.M
	if aYi < 0 {
		goto N
	}
	aYj = m.G47
	aYk = m.Env.PySet_Add(m, cy, aYj)
	a = m.M
	if aYk < 0 {
		goto N
	}
	aYl = m.G5
	aYm = *(*int32)(unsafe.Add(a, uint32(aYl)+4))
	aYn = m.Env.PySet_Add(m, cy, aYm)
	a = m.M
	if aYn < 0 {
		goto N
	}
	Vi = m.G1
	aYo = *(*int32)(unsafe.Add(a, uint32(Vi)+uint32(_consts[1])))
	aYp = *(*int32)(unsafe.Add(a, uint32(Vi)+uint32(_consts[261])))
	aYq = m.Env.PyDict_SetItem(m, aYo, aYp, cy)
	a = m.M
	if aYq < 0 {
		goto N
	}
	Vj = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < Vj {
		goto jE
	}
	Vk = Vj + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = Vk
	if Vk != 0 {
		goto jE
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
jE:
	aYr = m.G32
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aYr
	nt = 1
	bG = m.Env.PyTuple_FromArray(m, b+64, nt)
	a = m.M
	if bG == 0 {
		aP = 578
		aQ = nt
		goto j
	}
	Vl = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < Vl {
		goto up
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = Vl + 1
up:
	ae = Fn1213(m, bG)
	a = m.M
	if ae == 0 {
		oh = bG
		wJ = 578
		goto aY
	}
	Vm = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < Vm {
		goto jF
	}
	Vn = Vm + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = Vn
	if Vn != 0 {
		goto jF
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
jF:
	Vo = 0
	aj = Fn1214(m, Vo, ae)
	a = m.M
	if aj == 0 {
		ex = Vo
		ey = bG
		ez = 578
		eA = ae
		goto y
	}
	Vp = m.G1
	Vq = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[89])))
	su = 0
	aYs = *(*int32)(unsafe.Add(a, uint32(Vp)+uint32(_consts[156])))
	sv = Fn1215(m, aj, ae, Vq, Vq, su, aYs, su)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sv
	kM = 578
	if sv == su {
		goto ek
	}
	if ae == bG {
		goto uq
	}
	aYt = m.G1
	aYu = m.Env.PyDict_SetItemString(m, sv, aYt+84701, bG)
	a = m.M
	if aYu < 0 {
		goto ek
	}
uq:
	Vr = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < Vr {
		goto jG
	}
	Vs = Vr + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = Vs
	if Vs != 0 {
		goto jG
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
jG:
	cz = m.Env.PyDict_New(m)
	a = m.M
	if cz == 0 {
		ask = aj
		asl = kM
		asm = ae
		goto ed
	}
	Vt = m.G1
	aYv = *(*int32)(unsafe.Add(a, uint32(Vt)+uint32(_consts[233])))
	aYw = *(*int32)(unsafe.Add(a, uint32(Vt)+uint32(_consts[262])))
	aYx = m.Env.PyDict_SetItem(m, cz, aYv, aYw)
	a = m.M
	if aYx < 0 {
		goto Q
	}
	Vu = m.G1
	aYy = *(*int32)(unsafe.Add(a, uint32(Vu)+uint32(_consts[235])))
	aYz = *(*int32)(unsafe.Add(a, uint32(Vu)+uint32(_consts[197])))
	aYA = m.Env.PyDict_SetItem(m, cz, aYy, aYz)
	a = m.M
	if aYA < 0 {
		goto Q
	}
	Vv = m.G1
	aYB = *(*int32)(unsafe.Add(a, uint32(Vv)+uint32(_consts[236])))
	aYC = *(*int32)(unsafe.Add(a, uint32(Vv)+uint32(_consts[197])))
	aYD = m.Env.PyDict_SetItem(m, cz, aYB, aYC)
	a = m.M
	if aYD < 0 {
		goto Q
	}
	Vw = m.G1
	aYE = *(*int32)(unsafe.Add(a, uint32(Vw)+uint32(_consts[263])))
	aYF = *(*int32)(unsafe.Add(a, uint32(Vw)+uint32(_consts[202])))
	aYG = m.Env.PyDict_SetItem(m, cz, aYE, aYF)
	a = m.M
	if aYG < 0 {
		goto Q
	}
	Vx = m.G1
	aYH = *(*int32)(unsafe.Add(a, uint32(Vx)+uint32(_consts[237])))
	aYI = *(*int32)(unsafe.Add(a, uint32(Vx)+uint32(_consts[153])))
	aYJ = m.Env.PyDict_SetItem(m, cz, aYH, aYI)
	a = m.M
	if aYJ < 0 {
		goto Q
	}
	sw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aYK = *(*int32)(unsafe.Add(a, uint32(sw)+4))
	aYL = m.G11
	aYM = m.G1
	Vy = *(*int32)(unsafe.Add(a, uint32(aYM)+uint32(_consts[31])))
	if aYK != aYL {
		goto ur
	}
	aYN = m.Env.PyDict_SetItem(m, sw, Vy, cz)
	a = m.M
	Vz = aYN
us:
	if Vz < 0 {
		goto Q
	}
	VA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < VA {
		goto jH
	}
	VB = VA + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = VB
	if VB != 0 {
		goto jH
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
jH:
	sx = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aYP = *(*int32)(unsafe.Add(a, uint32(sx)+4))
	aYQ = m.G11
	aYR = m.G1
	VC = *(*int32)(unsafe.Add(a, uint32(aYR)+uint32(_consts[238])))
	if aYP != aYQ {
		goto ut
	}
	aYS = m.G32
	aYT = m.Env.PyDict_SetItem(m, sx, VC, aYS)
	a = m.M
	VD = aYT
uu:
	VE = 0
	if VE <= VD {
		goto uv
	}
	u = 0
	v = VE
	w = aj
	x = 580
	y = ae
	goto d
ur:
	aYO = m.Env.PyObject_SetItem(m, sw, Vy, cz)
	a = m.M
	Vz = aYO
	goto us
ut:
	aYU = m.G32
	aYV = m.Env.PyObject_SetItem(m, sx, VC, aYU)
	a = m.M
	VD = aYV
	goto uu
uv:
	sy = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aYW = *(*int32)(unsafe.Add(a, uint32(sy)+4))
	aYX = m.G11
	aYY = m.G1
	VF = *(*int32)(unsafe.Add(a, uint32(aYY)+uint32(_consts[235])))
	if aYW != aYX {
		goto uw
	}
	aYZ = m.G5
	aY0 = m.Env.PyDict_SetItem(m, sy, VF, aYZ)
	a = m.M
	VG = aY0
ux:
	VH = 0
	if VH <= VG {
		goto uy
	}
	u = 0
	v = VH
	w = aj
	x = 583
	y = ae
	goto d
uw:
	aY1 = m.G5
	aY2 = m.Env.PyObject_SetItem(m, sy, VF, aY1)
	a = m.M
	VG = aY2
	goto ux
uy:
	sz = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aY3 = *(*int32)(unsafe.Add(a, uint32(sz)+4))
	aY4 = m.G11
	aY5 = m.G1
	VI = *(*int32)(unsafe.Add(a, uint32(aY5)+uint32(_consts[236])))
	if aY3 != aY4 {
		goto uz
	}
	aY6 = m.G5
	aY7 = m.Env.PyDict_SetItem(m, sz, VI, aY6)
	a = m.M
	VJ = aY7
uA:
	VK = 0
	if VK <= VJ {
		goto uB
	}
	u = 0
	v = VK
	w = aj
	x = 584
	y = ae
	goto d
uz:
	aY8 = m.G5
	aY9 = m.Env.PyObject_SetItem(m, sz, VI, aY8)
	a = m.M
	VJ = aY9
	goto uA
uB:
	sA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aZa = *(*int32)(unsafe.Add(a, uint32(sA)+4))
	aZb = m.G11
	aZc = m.G1
	VL = *(*int32)(unsafe.Add(a, uint32(aZc)+uint32(_consts[263])))
	if aZa != aZb {
		goto uC
	}
	aZd = m.G5
	aZe = m.Env.PyDict_SetItem(m, sA, VL, aZd)
	a = m.M
	VM = aZe
uD:
	sB = 0
	if sB <= VM {
		goto uE
	}
	wB = sB
	wC = aj
	wD = 585
	wE = ae
	goto a9
uC:
	aZf = m.G5
	aZg = m.Env.PyObject_SetItem(m, sA, VL, aZf)
	a = m.M
	VM = aZg
	goto uD
uE:
	e4 = m.Env.PyDict_New(m)
	a = m.M
	if e4 == 0 {
		sC = 0
		d = sC
		e = sC
		f = sC
		g = sB
		c = aj
		h = 588
		i = ae
		goto a
	}
	VN = m.G1
	aZh = *(*int32)(unsafe.Add(a, uint32(VN)+uint32(_consts[154])))
	aZi = *(*int32)(unsafe.Add(a, uint32(VN)+uint32(_consts[178])))
	aZj = m.Env.PyDict_SetItem(m, e4, aZh, aZi)
	a = m.M
	if aZj < 0 {
		goto em
	}
	kN = m.G1
	aZk = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[264])))
	VO = 0
	aZl = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[156])))
	aZm = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[1])))
	aZn = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[265])))
	e5 = Fn1212(m, kN+692196, 2, aZk, VO, aZl, aZm, aZn)
	a = m.M
	if e5 == VO {
		goto em
	}
	aZo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e5)+76)) = e4
	kO = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < kO {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = kO + 1
	if kO == 1073741823 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = kO
	if kO != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, e4)
	a = m.M
bO:
	gX = Fn1218(m, e5)
	a = m.M
	if gX == 0 {
		sD = 0
		d = sD
		e = sD
		f = sD
		g = e5
		c = aj
		h = 588
		i = ae
		goto a
	}
	VP = *(*int32)(unsafe.Add(a, uint32(e5)))
	if 1073741823 < VP {
		goto jI
	}
	VQ = VP + -1
	*(*int32)(unsafe.Add(a, uint32(e5))) = VQ
	if VQ != 0 {
		goto jI
	}
	m.Env.X_Py_Dealloc(m, e5)
	a = m.M
jI:
	sE = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aZp = *(*int32)(unsafe.Add(a, uint32(sE)+4))
	aZq = m.G11
	aZr = m.G1
	VR = *(*int32)(unsafe.Add(a, uint32(aZr)+uint32(_consts[181])))
	if aZp != aZq {
		goto uF
	}
	aZs = m.Env.PyDict_SetItem(m, sE, VR, gX)
	a = m.M
	VS = aZs
uG:
	if 0 <= VS {
		goto uH
	}
	asa = gX
	goto el
uF:
	aZt = m.Env.PyObject_SetItem(m, sE, VR, gX)
	a = m.M
	VS = aZt
	goto uG
uH:
	VT = *(*int32)(unsafe.Add(a, uint32(gX)))
	if 1073741823 < VT {
		goto jJ
	}
	VU = VT + -1
	*(*int32)(unsafe.Add(a, uint32(gX))) = VU
	if VU != 0 {
		goto jJ
	}
	m.Env.X_Py_Dealloc(m, gX)
	a = m.M
jJ:
	dO = m.Env.PyDict_New(m)
	a = m.M
	if dO == 0 {
		nu = 0
		d = nu
		e = nu
		f = nu
		g = nu
		c = aj
		h = 594
		i = ae
		goto a
	}
	VV = m.G1
	aZu = *(*int32)(unsafe.Add(a, uint32(VV)+uint32(_consts[173])))
	aZv = *(*int32)(unsafe.Add(a, uint32(VV)+uint32(_consts[167])))
	aZw = m.Env.PyDict_SetItem(m, dO, aZu, aZv)
	a = m.M
	if aZw < 0 {
		goto ba
	}
	VW = m.G1
	aZx = *(*int32)(unsafe.Add(a, uint32(VW)+uint32(_consts[154])))
	aZy = *(*int32)(unsafe.Add(a, uint32(VW)+uint32(_consts[174])))
	aZz = m.Env.PyDict_SetItem(m, dO, aZx, aZy)
	a = m.M
	if aZz < 0 {
		goto ba
	}
	kP = m.G1
	aZA = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[266])))
	VX = 0
	aZB = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[156])))
	aZC = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[1])))
	aZD = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[267])))
	e6 = Fn1212(m, kP+692212, 2, aZA, VX, aZB, aZC, aZD)
	a = m.M
	if e6 == VX {
		goto ba
	}
	aZE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e6)+76)) = dO
	kQ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < kQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = kQ + 1
	if kQ == 1073741823 {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = kQ
	if kQ != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
bP:
	gY = Fn1218(m, e6)
	a = m.M
	if gY == 0 {
		sF = 0
		d = sF
		e = sF
		f = sF
		g = e6
		c = aj
		h = 594
		i = ae
		goto a
	}
	VY = *(*int32)(unsafe.Add(a, uint32(e6)))
	if 1073741823 < VY {
		goto jK
	}
	VZ = VY + -1
	*(*int32)(unsafe.Add(a, uint32(e6))) = VZ
	if VZ != 0 {
		goto jK
	}
	m.Env.X_Py_Dealloc(m, e6)
	a = m.M
jK:
	sG = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aZF = *(*int32)(unsafe.Add(a, uint32(sG)+4))
	aZG = m.G11
	aZH = m.G1
	V0 = *(*int32)(unsafe.Add(a, uint32(aZH)+uint32(_consts[177])))
	if aZF != aZG {
		goto uI
	}
	aZI = m.Env.PyDict_SetItem(m, sG, V0, gY)
	a = m.M
	V1 = aZI
uJ:
	if 0 <= V1 {
		goto uK
	}
	ar9 = gY
	goto en
uI:
	aZJ = m.Env.PyObject_SetItem(m, sG, V0, gY)
	a = m.M
	V1 = aZJ
	goto uJ
uK:
	V2 = *(*int32)(unsafe.Add(a, uint32(gY)))
	if 1073741823 < V2 {
		goto jL
	}
	V3 = V2 + -1
	*(*int32)(unsafe.Add(a, uint32(gY))) = V3
	if V3 != 0 {
		goto jL
	}
	m.Env.X_Py_Dealloc(m, gY)
	a = m.M
jL:
	dP = m.Env.PyDict_New(m)
	a = m.M
	if dP == 0 {
		nv = 0
		d = nv
		e = nv
		f = nv
		g = nv
		c = aj
		h = 598
		i = ae
		goto a
	}
	V4 = m.G1
	aZK = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[243])))
	aZL = *(*int32)(unsafe.Add(a, uint32(V4)+uint32(_consts[268])))
	aZM = m.Env.PyDict_SetItem(m, dP, aZK, aZL)
	a = m.M
	if aZM < 0 {
		goto bb
	}
	V5 = m.G1
	aZN = *(*int32)(unsafe.Add(a, uint32(V5)+uint32(_consts[154])))
	aZO = *(*int32)(unsafe.Add(a, uint32(V5)+uint32(_consts[268])))
	aZP = m.Env.PyDict_SetItem(m, dP, aZN, aZO)
	a = m.M
	if aZP < 0 {
		goto bb
	}
	kR = m.G1
	aZQ = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[269])))
	V6 = 0
	aZR = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[156])))
	aZS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[1])))
	aZT = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[270])))
	e7 = Fn1212(m, kR+692228, 2, aZQ, V6, aZR, aZS, aZT)
	a = m.M
	if e7 == V6 {
		goto bb
	}
	aZU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e7)+76)) = dP
	kS = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < kS {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = kS + 1
	if kS == 1073741823 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(dP))) = kS
	if kS != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
bQ:
	gZ = Fn1218(m, e7)
	a = m.M
	if gZ == 0 {
		sH = 0
		d = sH
		e = sH
		f = sH
		g = e7
		c = aj
		h = 598
		i = ae
		goto a
	}
	V7 = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 1073741823 < V7 {
		goto jM
	}
	V8 = V7 + -1
	*(*int32)(unsafe.Add(a, uint32(e7))) = V8
	if V8 != 0 {
		goto jM
	}
	m.Env.X_Py_Dealloc(m, e7)
	a = m.M
jM:
	sI = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aZV = *(*int32)(unsafe.Add(a, uint32(sI)+4))
	aZW = m.G11
	aZX = m.G1
	V9 = *(*int32)(unsafe.Add(a, uint32(aZX)+uint32(_consts[271])))
	if aZV != aZW {
		goto uL
	}
	aZY = m.Env.PyDict_SetItem(m, sI, V9, gZ)
	a = m.M
	Wa = aZY
uM:
	if 0 <= Wa {
		goto uN
	}
	ar8 = gZ
	goto eo
uL:
	aZZ = m.Env.PyObject_SetItem(m, sI, V9, gZ)
	a = m.M
	Wa = aZZ
	goto uM
uN:
	Wb = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if 1073741823 < Wb {
		goto jN
	}
	Wc = Wb + -1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = Wc
	if Wc != 0 {
		goto jN
	}
	m.Env.X_Py_Dealloc(m, gZ)
	a = m.M
jN:
	dQ = m.Env.PyDict_New(m)
	a = m.M
	if dQ == 0 {
		nw = 0
		d = nw
		e = nw
		f = nw
		g = nw
		c = aj
		h = 614
		i = ae
		goto a
	}
	Wd = m.G1
	aZ0 = *(*int32)(unsafe.Add(a, uint32(Wd)+uint32(_consts[243])))
	aZ1 = *(*int32)(unsafe.Add(a, uint32(Wd)+uint32(_consts[268])))
	aZ2 = m.Env.PyDict_SetItem(m, dQ, aZ0, aZ1)
	a = m.M
	if aZ2 < 0 {
		goto bc
	}
	We = m.G1
	aZ3 = *(*int32)(unsafe.Add(a, uint32(We)+uint32(_consts[154])))
	aZ4 = *(*int32)(unsafe.Add(a, uint32(We)+uint32(_consts[268])))
	aZ5 = m.Env.PyDict_SetItem(m, dQ, aZ3, aZ4)
	a = m.M
	if aZ5 < 0 {
		goto bc
	}
	kT = m.G1
	aZ6 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[272])))
	Wf = 0
	aZ7 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[156])))
	aZ8 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[1])))
	aZ9 = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[273])))
	e8 = Fn1212(m, kT+692244, 2, aZ6, Wf, aZ7, aZ8, aZ9)
	a = m.M
	if e8 == Wf {
		goto bc
	}
	a0a = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, e8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e8)+76)) = dQ
	kU = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if 1073741823 < kU {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = kU + 1
	if kU == 1073741823 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(dQ))) = kU
	if kU != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
bR:
	g0 = Fn1218(m, e8)
	a = m.M
	if g0 == 0 {
		sJ = 0
		d = sJ
		e = sJ
		f = sJ
		g = e8
		c = aj
		h = 614
		i = ae
		goto a
	}
	Wg = *(*int32)(unsafe.Add(a, uint32(e8)))
	if 1073741823 < Wg {
		goto jO
	}
	Wh = Wg + -1
	*(*int32)(unsafe.Add(a, uint32(e8))) = Wh
	if Wh != 0 {
		goto jO
	}
	m.Env.X_Py_Dealloc(m, e8)
	a = m.M
jO:
	sK = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a0b = *(*int32)(unsafe.Add(a, uint32(sK)+4))
	a0c = m.G11
	a0d = m.G1
	Wi = *(*int32)(unsafe.Add(a, uint32(a0d)+uint32(_consts[274])))
	if a0b != a0c {
		goto uO
	}
	a0e = m.Env.PyDict_SetItem(m, sK, Wi, g0)
	a = m.M
	Wj = a0e
uP:
	if 0 <= Wj {
		goto uQ
	}
	ar7 = g0
	goto ep
uO:
	a0f = m.Env.PyObject_SetItem(m, sK, Wi, g0)
	a = m.M
	Wj = a0f
	goto uP
uQ:
	Wk = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < Wk {
		goto jP
	}
	Wl = Wk + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = Wl
	if Wl != 0 {
		goto jP
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
jP:
	a0g = m.G1
	a0h = *(*int32)(unsafe.Add(a, uint32(a0g)+uint32(_consts[89])))
	a0i = *(*int32)(unsafe.Add(a, uint32(b)+296))
	sL = 0
	g1 = Fn1217(m, aj, a0h, ae, a0i, sL, sL)
	a = m.M
	if g1 == sL {
		ar3 = aj
		ar4 = kM
		ar5 = ae
		goto eq
	}
	a0j = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g1)
	a = m.M
	Wm = m.G1
	a0k = *(*int32)(unsafe.Add(a, uint32(Wm)+uint32(_consts[1])))
	a0l = *(*int32)(unsafe.Add(a, uint32(Wm)+uint32(_consts[89])))
	a0m = m.Env.PyDict_SetItem(m, a0k, a0l, g1)
	a = m.M
	if !(0 <= a0m) {
		p = g1
		q = 0
		r = aj
		s = kM
		t = ae
		goto c
	}
	Wn = *(*int32)(unsafe.Add(a, uint32(g1)))
	if 1073741823 < Wn {
		goto jQ
	}
	Wo = Wn + -1
	*(*int32)(unsafe.Add(a, uint32(g1))) = Wo
	if Wo != 0 {
		goto jQ
	}
	m.Env.X_Py_Dealloc(m, g1)
	a = m.M
jQ:
	sM = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Wp = *(*int32)(unsafe.Add(a, uint32(sM)))
	if 1073741823 < Wp {
		goto jR
	}
	Wq = Wp + -1
	*(*int32)(unsafe.Add(a, uint32(sM))) = Wq
	if Wq != 0 {
		goto jR
	}
	m.Env.X_Py_Dealloc(m, sM)
	a = m.M
jR:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	Wr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < Wr {
		goto jS
	}
	Ws = Wr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = Ws
	if Ws != 0 {
		goto jS
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
jS:
	Wt = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < Wt {
		goto jT
	}
	Wu = Wt + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = Wu
	if Wu != 0 {
		goto jT
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
jT:
	cA = m.Env.PyDict_New(m)
	a = m.M
	if cA == 0 {
		aP = 631
		aQ = nt
		goto j
	}
	Wv = 0
	a0n = m.G1
	a0o = *(*int32)(unsafe.Add(a, uint32(a0n)+uint32(_consts[235])))
	a0p = m.G5
	a0q = m.Env.PyDict_SetItem(m, cA, a0o, a0p)
	a = m.M
	if a0q < Wv {
		od = Wv
		goto av
	}
	Ww = 0
	a0r = m.G1
	a0s = *(*int32)(unsafe.Add(a, uint32(a0r)+uint32(_consts[236])))
	a0t = m.G5
	a0u = m.Env.PyDict_SetItem(m, cA, a0s, a0t)
	a = m.M
	if a0u < Ww {
		od = Ww
		goto av
	}
	sN = 0
	a0v = m.G1
	a0w = *(*int32)(unsafe.Add(a, uint32(a0v)+uint32(_consts[263])))
	a0x = m.G5
	a0y = m.Env.PyDict_SetItem(m, cA, a0w, a0x)
	a = m.M
	if a0y < sN {
		od = sN
		goto av
	}
	ce = m.Env.PyDict_New(m)
	a = m.M
	if ce == 0 {
		od = sN
		goto av
	}
	Wx = m.G1
	a0z = *(*int32)(unsafe.Add(a, uint32(Wx)+uint32(_consts[237])))
	a0A = *(*int32)(unsafe.Add(a, uint32(Wx)+uint32(_consts[153])))
	a0B = m.Env.PyDict_SetItem(m, ce, a0z, a0A)
	a = m.M
	if a0B < 0 {
		goto R
	}
	Wy = m.G1
	a0C = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[235])))
	a0D = *(*int32)(unsafe.Add(a, uint32(Wy)+uint32(_consts[197])))
	a0E = m.Env.PyDict_SetItem(m, ce, a0C, a0D)
	a = m.M
	if a0E < 0 {
		goto R
	}
	Wz = m.G1
	a0F = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[236])))
	a0G = *(*int32)(unsafe.Add(a, uint32(Wz)+uint32(_consts[197])))
	a0H = m.Env.PyDict_SetItem(m, ce, a0F, a0G)
	a = m.M
	if a0H < 0 {
		goto R
	}
	WA = m.G1
	a0I = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[263])))
	a0J = *(*int32)(unsafe.Add(a, uint32(WA)+uint32(_consts[183])))
	a0K = m.Env.PyDict_SetItem(m, ce, a0I, a0J)
	a = m.M
	if a0K < 0 {
		goto R
	}
	WB = m.G1
	a0L = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[154])))
	a0M = *(*int32)(unsafe.Add(a, uint32(WB)+uint32(_consts[275])))
	a0N = m.Env.PyDict_SetItem(m, ce, a0L, a0M)
	a = m.M
	if a0N < 0 {
		goto R
	}
	kV = m.G1
	sO = 0
	a0O = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[90])))
	a0P = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[156])))
	a0Q = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[1])))
	a0R = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[276])))
	sP = Fn1212(m, kV+692260, sO, a0O, sO, a0P, a0Q, a0R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sP
	if sP == sO {
		goto R
	}
	a0S = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sP)
	a = m.M
	WC = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(WC)+68)) = cA
	WD = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < WD {
		WE = WC
		goto uR
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = WD + 1
	a0T = *(*int32)(unsafe.Add(a, uint32(b)+296))
	WE = a0T
uR:
	*(*int32)(unsafe.Add(a, uint32(WE)+76)) = ce
	WF = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < WF {
		goto uS
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = WF + 1
uS:
	WG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < WG {
		goto jU
	}
	WH = WG + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = WH
	if WH != 0 {
		goto jU
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
jU:
	WI = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < WI {
		goto jV
	}
	WJ = WI + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = WJ
	if WJ != 0 {
		goto jV
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
jV:
	WK = 0
	WL = m.G1
	a0U = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[1])))
	a0V = *(*int32)(unsafe.Add(a, uint32(WL)+uint32(_consts[90])))
	a0W = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a0X = m.Env.PyDict_SetItem(m, a0U, a0V, a0W)
	a = m.M
	if !(WK <= a0X) {
		k = 0
		j = b
		l = 631
		n = WK
		o = nt
		goto b
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	WM = *(*int32)(unsafe.Add(a, uint32(sQ)))
	if 1073741823 < WM {
		goto jW
	}
	WN = WM + -1
	*(*int32)(unsafe.Add(a, uint32(sQ))) = WN
	if WN != 0 {
		goto jW
	}
	m.Env.X_Py_Dealloc(m, sQ)
	a = m.M
jW:
	WO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = WO
	a0Y = m.G1
	a0Z = *(*int32)(unsafe.Add(a, uint32(a0Y)+uint32(_consts[39])))
	e9 = Fn1209(m, a0Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = e9
	WP = 1
	if e9 == 0 {
		b0 = 0
		bh = b
		b1 = WO
		c5 = 645
		c6 = WP
		goto v
	}
	a00 = m.G9
	if e9 == a00 {
		goto jX
	}
	a01 = m.G10
	if e9 == a01 {
		goto jX
	}
	a02 = m.G5
	if e9 != a02 {
		goto uT
	}
jX:
	a03 = m.G9
	nx = e9
	WS = base.B2i32(e9 != a03)
uU:
	WT = *(*int32)(unsafe.Add(a, uint32(nx)))
	if 1073741823 < WT {
		goto jY
	}
	WU = WT + -1
	*(*int32)(unsafe.Add(a, uint32(nx))) = WU
	if WU != 0 {
		goto jY
	}
	m.Env.X_Py_Dealloc(m, nx)
	a = m.M
jY:
	WV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = WV
	if WS != 0 {
		goto uV
	}
	a05 = m.G1
	a06 = *(*int32)(unsafe.Add(a, uint32(a05)+uint32(_consts[41])))
	WW = Fn1209(m, a06)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = WW
	if WW != 0 {
		goto uW
	}
	b0 = 0
	bh = b
	b1 = WV
	c5 = 646
	c6 = WP
	goto v
uT:
	WQ = 0
	WR = m.Env.PyObject_IsTrue(m, e9)
	a = m.M
	if !(WQ <= WR) {
		k = 0
		j = b
		l = 645
		n = WQ
		o = 1
		goto b
	}
	a04 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	nx = a04
	WS = base.B2i32(WR == 0)
	goto uU
ad:
	a11 = m.G1
	a12 = *(*int32)(unsafe.Add(a, uint32(a11)+uint32(_consts[20])))
	jt = Fn1209(m, a12)
	a = m.M
	if jt != 0 {
		goto uX
	}
	aP = 675
	aQ = 1
	goto j
jZ:
	m.Env.X_Py_Dealloc(m, XB)
	a = m.M
	goto ad
uV:
	nz = 0
	sS = m.G1
	a1e = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[4])))
	W7 = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[97])))
	a1f = *(*int32)(unsafe.Add(a, uint32(sS)+uint32(_consts[156])))
	av = Fn1215(m, nz, a1e, W7, W7, nz, a1f, nz)
	a = m.M
	if av != 0 {
		goto uY
	}
	k = 0
	j = b
	l = 649
	n = nz
	o = 1
	goto b
uW:
	a07 = m.G1
	a08 = *(*int32)(unsafe.Add(a, uint32(a07)+uint32(_consts[40])))
	jq = Fn1209(m, a08)
	a = m.M
	if jq == 0 {
		aP = 646
		aQ = 1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jq
	a09 = m.G49
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a09
	jr = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if jr == 0 {
		oe = jq
		of = 646
		og = 0
		goto ar
	}
	WX = *(*int32)(unsafe.Add(a, uint32(jq)))
	if 1073741823 < WX {
		goto j0
	}
	WY = WX + -1
	*(*int32)(unsafe.Add(a, uint32(jq))) = WY
	if WY != 0 {
		goto j0
	}
	m.Env.X_Py_Dealloc(m, jq)
	a = m.M
j0:
	a1a = *(*int32)(unsafe.Add(a, uint32(b)+296))
	js = Fn1210(m, a1a, jr)
	a = m.M
	if js == 0 {
		c2 = 646
		c3 = jr
		c4 = 0
		goto u
	}
	sR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	WZ = *(*int32)(unsafe.Add(a, uint32(sR)))
	if 1073741823 < WZ {
		goto j1
	}
	W0 = WZ + -1
	*(*int32)(unsafe.Add(a, uint32(sR))) = W0
	if W0 != 0 {
		goto j1
	}
	m.Env.X_Py_Dealloc(m, sR)
	a = m.M
j1:
	W1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = W1
	W2 = *(*int32)(unsafe.Add(a, uint32(jr)))
	if 1073741823 < W2 {
		goto j2
	}
	W3 = W2 + -1
	*(*int32)(unsafe.Add(a, uint32(jr))) = W3
	if W3 != 0 {
		goto j2
	}
	m.Env.X_Py_Dealloc(m, jr)
	a = m.M
j2:
	W4 = m.G1
	a1b = *(*int32)(unsafe.Add(a, uint32(W4)+uint32(_consts[1])))
	a1c = *(*int32)(unsafe.Add(a, uint32(W4)+uint32(_consts[97])))
	a1d = m.Env.PyDict_SetItem(m, a1b, a1c, js)
	a = m.M
	if !(0 <= a1d) {
		ny = 0
		d = ny
		e = ny
		f = ny
		g = W1
		c = js
		h = 646
		i = ny
		goto a
	}
	W5 = *(*int32)(unsafe.Add(a, uint32(js)))
	if 1073741823 < W5 {
		goto ad
	}
	W6 = W5 + -1
	*(*int32)(unsafe.Add(a, uint32(js))) = W6
	if W6 == 0 {
		XB = js
		goto jZ
	}
	goto ad
uY:
	a1g = *(*int32)(unsafe.Add(a, uint32(av)+4))
	a1h = m.G11
	a1i = m.G1
	W8 = *(*int32)(unsafe.Add(a, uint32(a1i)+uint32(_consts[277])))
	if a1g != a1h {
		goto uZ
	}
	a1j = m.G9
	a1k = m.Env.PyDict_SetItem(m, av, W8, a1j)
	a = m.M
	W9 = a1k
u0:
	sT = 0
	if sT <= W9 {
		goto u1
	}
	oe = av
	of = 650
	og = sT
	goto ar
uZ:
	a1l = m.G9
	a1m = m.Env.PyObject_SetItem(m, av, W8, a1l)
	a = m.M
	W9 = a1m
	goto u0
u1:
	nA = 652
	fa = m.Env.PyDict_New(m)
	a = m.M
	if fa == 0 {
		ar3 = av
		ar4 = nA
		ar5 = sT
		goto eq
	}
	Xa = m.G1
	a1n = *(*int32)(unsafe.Add(a, uint32(Xa)+uint32(_consts[154])))
	a1o = *(*int32)(unsafe.Add(a, uint32(Xa)+uint32(_consts[178])))
	a1p = m.Env.PyDict_SetItem(m, fa, a1n, a1o)
	a = m.M
	if a1p < 0 {
		goto er
	}
	kW = m.G1
	a1q = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[278])))
	Xb = 0
	a1r = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[156])))
	a1s = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[1])))
	a1t = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[279])))
	sU = Fn1212(m, kW+692276, 2, a1q, Xb, a1r, a1s, a1t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sU
	if sU == Xb {
		goto er
	}
	a1u = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sU)
	a = m.M
	a1v = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(a1v)+76)) = fa
	kX = *(*int32)(unsafe.Add(a, uint32(fa)))
	if 1073741823 < kX {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = kX + 1
	if kX == 1073741823 {
		goto bS
	}
	*(*int32)(unsafe.Add(a, uint32(fa))) = kX
	if kX != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, fa)
	a = m.M
bS:
	a1w = *(*int32)(unsafe.Add(a, uint32(b)+296))
	g2 = Fn1218(m, a1w)
	a = m.M
	if g2 == 0 {
		wA = nA
		goto bd
	}
	sV = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Xc = *(*int32)(unsafe.Add(a, uint32(sV)))
	if 1073741823 < Xc {
		goto j3
	}
	Xd = Xc + -1
	*(*int32)(unsafe.Add(a, uint32(sV))) = Xd
	if Xd != 0 {
		goto j3
	}
	m.Env.X_Py_Dealloc(m, sV)
	a = m.M
j3:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	a1x = *(*int32)(unsafe.Add(a, uint32(av)+4))
	a1y = m.G11
	a1z = m.G1
	Xe = *(*int32)(unsafe.Add(a, uint32(a1z)+uint32(_consts[181])))
	if a1x != a1y {
		goto u2
	}
	a1A = m.Env.PyDict_SetItem(m, av, Xe, g2)
	a = m.M
	Xf = a1A
u3:
	if 0 <= Xf {
		goto u4
	}
	Xg = 0
	p = Xg
	q = Xg
	r = av
	s = nA
	t = g2
	goto c
u2:
	a1B = m.Env.PyObject_SetItem(m, av, Xe, g2)
	a = m.M
	Xf = a1B
	goto u3
u4:
	Xh = *(*int32)(unsafe.Add(a, uint32(g2)))
	if 1073741823 < Xh {
		goto j4
	}
	Xi = Xh + -1
	*(*int32)(unsafe.Add(a, uint32(g2))) = Xi
	if Xi != 0 {
		goto j4
	}
	m.Env.X_Py_Dealloc(m, g2)
	a = m.M
j4:
	nB = 656
	dR = m.Env.PyDict_New(m)
	a = m.M
	if dR == 0 {
		wA = nB
		goto bd
	}
	Xj = m.G1
	a1C = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[182])))
	a1D = *(*int32)(unsafe.Add(a, uint32(Xj)+uint32(_consts[40])))
	a1E = m.Env.PyDict_SetItem(m, dR, a1C, a1D)
	a = m.M
	if a1E < 0 {
		goto be
	}
	Xk = m.G1
	a1F = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[154])))
	a1G = *(*int32)(unsafe.Add(a, uint32(Xk)+uint32(_consts[40])))
	a1H = m.Env.PyDict_SetItem(m, dR, a1F, a1G)
	a = m.M
	if a1H < 0 {
		goto be
	}
	kY = m.G1
	a1I = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[280])))
	Xl = 0
	a1J = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[156])))
	a1K = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[1])))
	a1L = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[281])))
	sW = Fn1212(m, kY+692292, 2, a1I, Xl, a1J, a1K, a1L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = sW
	if sW == Xl {
		goto be
	}
	a1M = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, sW)
	a = m.M
	a1N = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(a1N)+76)) = dR
	kZ = *(*int32)(unsafe.Add(a, uint32(dR)))
	if 1073741823 < kZ {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = kZ + 1
	if kZ == 1073741823 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(dR))) = kZ
	if kZ != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, dR)
	a = m.M
bT:
	a1O = *(*int32)(unsafe.Add(a, uint32(b)+296))
	g3 = Fn1218(m, a1O)
	a = m.M
	if g3 == 0 {
		wA = nB
		goto bd
	}
	sX = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Xm = *(*int32)(unsafe.Add(a, uint32(sX)))
	if 1073741823 < Xm {
		goto j5
	}
	Xn = Xm + -1
	*(*int32)(unsafe.Add(a, uint32(sX))) = Xn
	if Xn != 0 {
		goto j5
	}
	m.Env.X_Py_Dealloc(m, sX)
	a = m.M
j5:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	a1P = *(*int32)(unsafe.Add(a, uint32(av)+4))
	a1Q = m.G11
	a1R = m.G1
	Xo = *(*int32)(unsafe.Add(a, uint32(a1R)+uint32(_consts[186])))
	if a1P != a1Q {
		goto u5
	}
	a1S = m.Env.PyDict_SetItem(m, av, Xo, g3)
	a = m.M
	Xp = a1S
u6:
	if 0 <= Xp {
		goto u7
	}
	Xq = 0
	p = Xq
	q = Xq
	r = av
	s = nB
	t = g3
	goto c
u5:
	a1T = m.Env.PyObject_SetItem(m, av, Xo, g3)
	a = m.M
	Xp = a1T
	goto u6
u7:
	Xr = *(*int32)(unsafe.Add(a, uint32(g3)))
	if 1073741823 < Xr {
		goto j6
	}
	Xs = Xr + -1
	*(*int32)(unsafe.Add(a, uint32(g3))) = Xs
	if Xs != 0 {
		goto j6
	}
	m.Env.X_Py_Dealloc(m, g3)
	a = m.M
j6:
	Xt = m.G1
	a1U = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[4])))
	a1V = *(*int32)(unsafe.Add(a, uint32(Xt)+uint32(_consts[97])))
	a1W = m.G8
	Xu = 0
	g4 = Fn1217(m, a1W, a1V, a1U, av, Xu, Xu)
	a = m.M
	if g4 == 0 {
		sY = 0
		p = sY
		q = sY
		r = av
		s = 649
		t = sY
		goto c
	}
	a1X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g4)
	a = m.M
	Xv = m.G1
	a1Y = *(*int32)(unsafe.Add(a, uint32(Xv)+uint32(_consts[1])))
	a1Z = *(*int32)(unsafe.Add(a, uint32(Xv)+uint32(_consts[97])))
	a10 = m.Env.PyDict_SetItem(m, a1Y, a1Z, g4)
	a = m.M
	if !(0 <= a10) {
		Xw = 0
		p = Xw
		q = Xw
		r = av
		s = 649
		t = g4
		goto c
	}
	Xx = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < Xx {
		goto j7
	}
	Xy = Xx + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = Xy
	if Xy != 0 {
		goto j7
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
j7:
	Xz = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < Xz {
		goto ad
	}
	XA = Xz + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = XA
	if XA != 0 {
		goto ad
	}
	XB = av
	goto jZ
uX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jt
	aT = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if aT == 0 {
		sZ = 0
		p = sZ
		q = sZ
		r = jt
		s = 675
		t = sZ
		goto c
	}
	XC = *(*int32)(unsafe.Add(a, uint32(jt)))
	if 1073741823 < XC {
		goto j8
	}
	XD = XC + -1
	*(*int32)(unsafe.Add(a, uint32(jt))) = XD
	if XD != 0 {
		goto j8
	}
	m.Env.X_Py_Dealloc(m, jt)
	a = m.M
j8:
	XE = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < XE {
		goto u8
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = XE + 1
u8:
	XF = Fn1213(m, aT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = XF
	if XF == 0 {
		XG = 0
		p = XG
		q = XG
		r = aT
		s = 675
		t = aT
		goto c
	}
	XH = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < XH {
		goto j9
	}
	XI = XH + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = XI
	if XI != 0 {
		goto j9
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
j9:
	ao = m.Env.PyDict_New(m)
	a = m.M
	if ao == 0 {
		c2 = 675
		c3 = aT
		c4 = 0
		goto u
	}
	ju = 675
	a13 = m.G1
	a14 = *(*int32)(unsafe.Add(a, uint32(a13)+uint32(_consts[162])))
	ar = Fn1209(m, a14)
	a = m.M
	if ar == 0 {
		wB = 0
		wC = ao
		wD = ju
		wE = aT
		goto a9
	}
	XJ = m.G1
	a15 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	XK = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[111])))
	a16 = *(*int32)(unsafe.Add(a, uint32(XJ)+uint32(_consts[156])))
	H = Fn1215(m, ar, a15, XK, XK, ao, a16, 0)
	a = m.M
	if H == 0 {
		p = ar
		q = 0
		r = ao
		s = ju
		t = aT
		goto c
	}
	a17 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if a17 == aT {
		goto u9
	}
	a18 = m.G1
	a19 = m.Env.PyDict_SetItemString(m, H, a18+84701, aT)
	a = m.M
	if !(0 <= a19) {
		XL = 0
		d = ar
		e = XL
		f = XL
		g = H
		c = ao
		h = ju
		i = aT
		goto a
	}
u9:
	XM = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < XM {
		goto ka
	}
	XN = XM + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = XN
	if XN != 0 {
		goto ka
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
ka:
	bS = m.Env.PyDict_New(m)
	a = m.M
	if bS == 0 {
		goto es
	}
	XO = m.G1
	a2a = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[188])))
	a2b = *(*int32)(unsafe.Add(a, uint32(XO)+uint32(_consts[137])))
	a2c = m.Env.PyDict_SetItem(m, bS, a2a, a2b)
	a = m.M
	if a2c < 0 {
		goto H
	}
	XP = m.G1
	a2d = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[189])))
	a2e = *(*int32)(unsafe.Add(a, uint32(XP)+uint32(_consts[137])))
	a2f = m.Env.PyDict_SetItem(m, bS, a2d, a2e)
	a = m.M
	if a2f < 0 {
		goto H
	}
	XQ = m.G1
	a2g = *(*int32)(unsafe.Add(a, uint32(XQ)+uint32(_consts[190])))
	a2h = *(*int32)(unsafe.Add(a, uint32(XQ)+uint32(_consts[137])))
	a2i = m.Env.PyDict_SetItem(m, bS, a2g, a2h)
	a = m.M
	if a2i < 0 {
		goto H
	}
	XR = m.G1
	a2j = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[191])))
	a2k = *(*int32)(unsafe.Add(a, uint32(XR)+uint32(_consts[137])))
	a2l = m.Env.PyDict_SetItem(m, bS, a2j, a2k)
	a = m.M
	if a2l < 0 {
		goto H
	}
	XS = m.G1
	a2m = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[282])))
	a2n = *(*int32)(unsafe.Add(a, uint32(XS)+uint32(_consts[26])))
	a2o = m.Env.PyDict_SetItem(m, bS, a2m, a2n)
	a = m.M
	if a2o < 0 {
		goto H
	}
	XT = m.G1
	a2p = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[283])))
	a2q = *(*int32)(unsafe.Add(a, uint32(XT)+uint32(_consts[26])))
	a2r = m.Env.PyDict_SetItem(m, bS, a2p, a2q)
	a = m.M
	if a2r < 0 {
		goto H
	}
	XU = m.G1
	a2s = *(*int32)(unsafe.Add(a, uint32(XU)+uint32(_consts[192])))
	a2t = *(*int32)(unsafe.Add(a, uint32(XU)+uint32(_consts[137])))
	a2u = m.Env.PyDict_SetItem(m, bS, a2s, a2t)
	a = m.M
	if a2u < 0 {
		goto H
	}
	a2v = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a2w = m.G11
	a2x = m.G1
	XV = *(*int32)(unsafe.Add(a, uint32(a2x)+uint32(_consts[31])))
	if a2v != a2w {
		goto va
	}
	a2y = m.Env.PyDict_SetItem(m, H, XV, bS)
	a = m.M
	XW = a2y
vb:
	if XW < 0 {
		goto H
	}
	XX = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < XX {
		goto kb
	}
	XY = XX + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = XY
	if XY != 0 {
		goto kb
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
kb:
	a2A = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a2B = m.G11
	a2C = m.G1
	XZ = *(*int32)(unsafe.Add(a, uint32(a2C)+uint32(_consts[188])))
	if a2A != a2B {
		goto vc
	}
	a2D = m.G5
	a2E = m.Env.PyDict_SetItem(m, H, XZ, a2D)
	a = m.M
	X0 = a2E
vd:
	X1 = 0
	if X1 <= X0 {
		goto ve
	}
	bv = ar
	bw = H
	bx = ao
	by = 676
	bz = X1
	goto o
va:
	a2z = m.Env.PyObject_SetItem(m, H, XV, bS)
	a = m.M
	XW = a2z
	goto vb
vc:
	a2F = m.G5
	a2G = m.Env.PyObject_SetItem(m, H, XZ, a2F)
	a = m.M
	X0 = a2G
	goto vd
ve:
	a2H = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a2I = m.G11
	a2J = m.G1
	X2 = *(*int32)(unsafe.Add(a, uint32(a2J)+uint32(_consts[189])))
	if a2H != a2I {
		goto vf
	}
	a2K = m.G5
	a2L = m.Env.PyDict_SetItem(m, H, X2, a2K)
	a = m.M
	X3 = a2L
vg:
	X4 = 0
	if X4 <= X3 {
		goto vh
	}
	bv = ar
	bw = H
	bx = ao
	by = 677
	bz = X4
	goto o
vf:
	a2M = m.G5
	a2N = m.Env.PyObject_SetItem(m, H, X2, a2M)
	a = m.M
	X3 = a2N
	goto vg
vh:
	a2O = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a2P = m.G11
	a2Q = m.G1
	X5 = *(*int32)(unsafe.Add(a, uint32(a2Q)+uint32(_consts[190])))
	if a2O != a2P {
		goto vi
	}
	a2R = m.G5
	a2S = m.Env.PyDict_SetItem(m, H, X5, a2R)
	a = m.M
	X6 = a2S
vj:
	X7 = 0
	if X7 <= X6 {
		goto vk
	}
	bv = ar
	bw = H
	bx = ao
	by = 678
	bz = X7
	goto o
vi:
	a2T = m.G5
	a2U = m.Env.PyObject_SetItem(m, H, X5, a2T)
	a = m.M
	X6 = a2U
	goto vj
vk:
	a2V = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a2W = m.G11
	a2X = m.G1
	X8 = *(*int32)(unsafe.Add(a, uint32(a2X)+uint32(_consts[191])))
	if a2V != a2W {
		goto vl
	}
	a2Y = m.G5
	a2Z = m.Env.PyDict_SetItem(m, H, X8, a2Y)
	a = m.M
	X9 = a2Z
vm:
	Ya = 0
	if Ya <= X9 {
		goto vn
	}
	bv = ar
	bw = H
	bx = ao
	by = 679
	bz = Ya
	goto o
vl:
	a20 = m.G5
	a21 = m.Env.PyObject_SetItem(m, H, X8, a20)
	a = m.M
	X9 = a21
	goto vm
vn:
	a22 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a23 = m.G11
	a24 = m.G1
	Yb = *(*int32)(unsafe.Add(a, uint32(a24)+uint32(_consts[282])))
	if a22 != a23 {
		goto vo
	}
	a25 = m.G5
	a26 = m.Env.PyDict_SetItem(m, H, Yb, a25)
	a = m.M
	Yc = a26
vp:
	Yd = 0
	if Yd <= Yc {
		goto vq
	}
	bv = ar
	bw = H
	bx = ao
	by = 680
	bz = Yd
	goto o
vo:
	a27 = m.G5
	a28 = m.Env.PyObject_SetItem(m, H, Yb, a27)
	a = m.M
	Yc = a28
	goto vp
vq:
	a29 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a3a = m.G11
	a3b = m.G1
	Ye = *(*int32)(unsafe.Add(a, uint32(a3b)+uint32(_consts[283])))
	if a29 != a3a {
		goto vr
	}
	a3c = m.G5
	a3d = m.Env.PyDict_SetItem(m, H, Ye, a3c)
	a = m.M
	Yf = a3d
vs:
	Yg = 0
	if Yg <= Yf {
		goto vt
	}
	bv = ar
	bw = H
	bx = ao
	by = 681
	bz = Yg
	goto o
vr:
	a3e = m.G5
	a3f = m.Env.PyObject_SetItem(m, H, Ye, a3e)
	a = m.M
	Yf = a3f
	goto vs
vt:
	a3g = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a3h = m.G11
	a3i = m.G1
	Yh = *(*int32)(unsafe.Add(a, uint32(a3i)+uint32(_consts[192])))
	if a3g != a3h {
		goto vu
	}
	a3j = m.G5
	a3k = m.Env.PyDict_SetItem(m, H, Yh, a3j)
	a = m.M
	Yi = a3k
vv:
	s0 = 0
	if s0 <= Yi {
		goto vw
	}
	bv = ar
	bw = H
	bx = ao
	by = 682
	bz = s0
	goto o
vu:
	a3l = m.G5
	a3m = m.Env.PyObject_SetItem(m, H, Yh, a3l)
	a = m.M
	Yi = a3m
	goto vv
vw:
	dS = m.Env.PyDict_New(m)
	a = m.M
	if dS == 0 {
		wy = 0
		wz = s0
		goto bf
	}
	Yj = m.G1
	a3n = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[173])))
	a3o = *(*int32)(unsafe.Add(a, uint32(Yj)+uint32(_consts[167])))
	a3p = m.Env.PyDict_SetItem(m, dS, a3n, a3o)
	a = m.M
	if a3p < 0 {
		goto bg
	}
	Yk = m.G1
	a3q = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[154])))
	a3r = *(*int32)(unsafe.Add(a, uint32(Yk)+uint32(_consts[174])))
	a3s = m.Env.PyDict_SetItem(m, dS, a3q, a3r)
	a = m.M
	if a3s < 0 {
		goto bg
	}
	k0 = m.G1
	a3t = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[284])))
	Yl = 0
	a3u = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[156])))
	a3v = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[1])))
	a3w = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[285])))
	fb = Fn1212(m, k0+692308, 2, a3t, Yl, a3u, a3v, a3w)
	a = m.M
	if fb == Yl {
		goto bg
	}
	a3x = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fb)+76)) = dS
	k1 = *(*int32)(unsafe.Add(a, uint32(dS)))
	if 1073741823 < k1 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = k1 + 1
	if k1 == 1073741823 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(dS))) = k1
	if k1 != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, dS)
	a = m.M
bU:
	g5 = Fn1218(m, fb)
	a = m.M
	if g5 == 0 {
		Ym = 0
		d = ar
		e = Ym
		f = fb
		g = H
		c = ao
		h = 684
		i = Ym
		goto a
	}
	Yn = *(*int32)(unsafe.Add(a, uint32(fb)))
	if 1073741823 < Yn {
		goto kc
	}
	Yo = Yn + -1
	*(*int32)(unsafe.Add(a, uint32(fb))) = Yo
	if Yo != 0 {
		goto kc
	}
	m.Env.X_Py_Dealloc(m, fb)
	a = m.M
kc:
	a3y = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a3z = m.G11
	a3A = m.G1
	Yp = *(*int32)(unsafe.Add(a, uint32(a3A)+uint32(_consts[177])))
	if a3y != a3z {
		goto vx
	}
	a3B = m.Env.PyDict_SetItem(m, H, Yp, g5)
	a = m.M
	Yq = a3B
vy:
	if 0 <= Yq {
		goto vz
	}
	wy = 0
	wz = g5
	goto bf
vx:
	a3C = m.Env.PyObject_SetItem(m, H, Yp, g5)
	a = m.M
	Yq = a3C
	goto vy
vz:
	Yr = *(*int32)(unsafe.Add(a, uint32(g5)))
	if 1073741823 < Yr {
		goto kd
	}
	Ys = Yr + -1
	*(*int32)(unsafe.Add(a, uint32(g5))) = Ys
	if Ys != 0 {
		goto kd
	}
	m.Env.X_Py_Dealloc(m, g5)
	a = m.M
kd:
	fc = m.Env.PyDict_New(m)
	a = m.M
	if fc == 0 {
		Yt = 0
		arX = Yt
		arY = Yt
		goto et
	}
	Yu = m.G1
	a3D = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[154])))
	a3E = *(*int32)(unsafe.Add(a, uint32(Yu)+uint32(_consts[178])))
	a3F = m.Env.PyDict_SetItem(m, fc, a3D, a3E)
	a = m.M
	if a3F < 0 {
		goto ev
	}
	k2 = m.G1
	a3G = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[286])))
	Yv = 0
	a3H = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[156])))
	a3I = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[1])))
	a3J = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[287])))
	fd = Fn1212(m, k2+692324, 2, a3G, Yv, a3H, a3I, a3J)
	a = m.M
	if fd == Yv {
		goto ev
	}
	a3K = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fd)+76)) = fc
	k3 = *(*int32)(unsafe.Add(a, uint32(fc)))
	if 1073741823 < k3 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = k3 + 1
	if k3 == 1073741823 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(fc))) = k3
	if k3 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, fc)
	a = m.M
bV:
	g6 = Fn1218(m, fd)
	a = m.M
	if g6 == 0 {
		arX = fd
		arY = 0
		goto et
	}
	Yw = *(*int32)(unsafe.Add(a, uint32(fd)))
	if 1073741823 < Yw {
		goto ke
	}
	Yx = Yw + -1
	*(*int32)(unsafe.Add(a, uint32(fd))) = Yx
	if Yx != 0 {
		goto ke
	}
	m.Env.X_Py_Dealloc(m, fd)
	a = m.M
ke:
	a3L = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a3M = m.G11
	a3N = m.G1
	Yy = *(*int32)(unsafe.Add(a, uint32(a3N)+uint32(_consts[181])))
	if a3L != a3M {
		goto vA
	}
	a3O = m.Env.PyDict_SetItem(m, H, Yy, g6)
	a = m.M
	Yz = a3O
vB:
	if 0 <= Yz {
		goto vC
	}
	arV = 0
	arW = g6
	goto eu
vA:
	a3P = m.Env.PyObject_SetItem(m, H, Yy, g6)
	a = m.M
	Yz = a3P
	goto vB
vC:
	YA = *(*int32)(unsafe.Add(a, uint32(g6)))
	if 1073741823 < YA {
		goto kf
	}
	YB = YA + -1
	*(*int32)(unsafe.Add(a, uint32(g6))) = YB
	if YB != 0 {
		goto kf
	}
	m.Env.X_Py_Dealloc(m, g6)
	a = m.M
kf:
	dT = m.Env.PyDict_New(m)
	a = m.M
	if dT == 0 {
		YC = 0
		arT = YC
		arU = YC
		goto ew
	}
	YD = m.G1
	a3Q = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[182])))
	a3R = *(*int32)(unsafe.Add(a, uint32(YD)+uint32(_consts[20])))
	a3S = m.Env.PyDict_SetItem(m, dT, a3Q, a3R)
	a = m.M
	if a3S < 0 {
		goto bh
	}
	YE = m.G1
	a3T = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[154])))
	a3U = *(*int32)(unsafe.Add(a, uint32(YE)+uint32(_consts[20])))
	a3V = m.Env.PyDict_SetItem(m, dT, a3T, a3U)
	a = m.M
	if a3V < 0 {
		goto bh
	}
	k4 = m.G1
	a3W = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[288])))
	YF = 0
	a3X = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[156])))
	a3Y = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[1])))
	a3Z = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[289])))
	fe = Fn1212(m, k4+692340, 2, a3W, YF, a3X, a3Y, a3Z)
	a = m.M
	if fe == YF {
		goto bh
	}
	a30 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fe)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fe)+76)) = dT
	k5 = *(*int32)(unsafe.Add(a, uint32(dT)))
	if 1073741823 < k5 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = k5 + 1
	if k5 == 1073741823 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(dT))) = k5
	if k5 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, dT)
	a = m.M
bW:
	g7 = Fn1218(m, fe)
	a = m.M
	if g7 == 0 {
		arT = fe
		arU = 0
		goto ew
	}
	YG = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < YG {
		goto kg
	}
	YH = YG + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = YH
	if YH != 0 {
		goto kg
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
kg:
	a31 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	a32 = m.G11
	a33 = m.G1
	YI = *(*int32)(unsafe.Add(a, uint32(a33)+uint32(_consts[186])))
	if a31 != a32 {
		goto vD
	}
	a34 = m.Env.PyDict_SetItem(m, H, YI, g7)
	a = m.M
	YJ = a34
vE:
	if 0 <= YJ {
		goto vF
	}
	arR = 0
	arS = g7
	goto ex
vD:
	a35 = m.Env.PyObject_SetItem(m, H, YI, g7)
	a = m.M
	YJ = a35
	goto vE
vF:
	YK = *(*int32)(unsafe.Add(a, uint32(g7)))
	if 1073741823 < YK {
		goto kh
	}
	YL = YK + -1
	*(*int32)(unsafe.Add(a, uint32(g7))) = YL
	if YL != 0 {
		goto kh
	}
	m.Env.X_Py_Dealloc(m, g7)
	a = m.M
kh:
	a36 = m.G1
	a37 = *(*int32)(unsafe.Add(a, uint32(a36)+uint32(_consts[111])))
	a38 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	g8 = Fn1217(m, ar, a37, a38, H, ao, 1)
	a = m.M
	if g8 == 0 {
		goto es
	}
	a39 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g8)
	a = m.M
	YM = m.G1
	a4a = *(*int32)(unsafe.Add(a, uint32(YM)+uint32(_consts[1])))
	a4b = *(*int32)(unsafe.Add(a, uint32(YM)+uint32(_consts[111])))
	a4c = m.Env.PyDict_SetItem(m, a4a, a4b, g8)
	a = m.M
	if !(0 <= a4c) {
		YN = 0
		d = ar
		e = YN
		f = YN
		g = H
		c = ao
		h = ju
		i = g8
		goto a
	}
	YO = *(*int32)(unsafe.Add(a, uint32(g8)))
	if 1073741823 < YO {
		goto ki
	}
	YP = YO + -1
	*(*int32)(unsafe.Add(a, uint32(g8))) = YP
	if YP != 0 {
		goto ki
	}
	m.Env.X_Py_Dealloc(m, g8)
	a = m.M
ki:
	YQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < YQ {
		goto kj
	}
	YR = YQ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = YR
	if YR != 0 {
		goto kj
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
kj:
	YS = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < YS {
		goto kk
	}
	YT = YS + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = YT
	if YT != 0 {
		goto kk
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
kk:
	YU = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < YU {
		goto kl
	}
	YV = YU + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = YV
	if YV != 0 {
		goto kl
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
kl:
	s1 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	YW = *(*int32)(unsafe.Add(a, uint32(s1)))
	if 1073741823 < YW {
		goto km
	}
	YX = YW + -1
	*(*int32)(unsafe.Add(a, uint32(s1))) = YX
	if YX != 0 {
		goto km
	}
	m.Env.X_Py_Dealloc(m, s1)
	a = m.M
km:
	YY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = YY
	s2 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = s2
	if s2 == 0 {
		ds = YY
		dt = 743
		goto x
	}
	YZ = 0
	aJ = 1
	ff = 743
	a4d = m.G1
	a4e = *(*int32)(unsafe.Add(a, uint32(a4d)+uint32(_consts[188])))
	a4f = m.G5
	a4g = m.Env.PyDict_SetItem(m, s2, a4e, a4f)
	a = m.M
	if !(YZ <= a4g) {
		k = 0
		j = b
		l = ff
		n = YZ
		o = aJ
		goto b
	}
	a4h = m.G1
	Y0 = 0
	a4i = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a4j = *(*int32)(unsafe.Add(a, uint32(a4h)+uint32(_consts[189])))
	a4k = m.G5
	a4l = m.Env.PyDict_SetItem(m, a4i, a4j, a4k)
	a = m.M
	if !(Y0 <= a4l) {
		k = 0
		j = b
		l = ff
		n = Y0
		o = aJ
		goto b
	}
	a4m = m.G1
	Y1 = 0
	a4n = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a4o = *(*int32)(unsafe.Add(a, uint32(a4m)+uint32(_consts[190])))
	a4p = m.G5
	a4q = m.Env.PyDict_SetItem(m, a4n, a4o, a4p)
	a = m.M
	if !(Y1 <= a4q) {
		k = 0
		j = b
		l = ff
		n = Y1
		o = aJ
		goto b
	}
	a4r = m.G1
	Y2 = 0
	a4s = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a4t = *(*int32)(unsafe.Add(a, uint32(a4r)+uint32(_consts[191])))
	a4u = m.G5
	a4v = m.Env.PyDict_SetItem(m, a4s, a4t, a4u)
	a = m.M
	if !(Y2 <= a4v) {
		k = 0
		j = b
		l = ff
		n = Y2
		o = aJ
		goto b
	}
	a4w = m.G1
	Y3 = 0
	a4x = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a4y = *(*int32)(unsafe.Add(a, uint32(a4w)+uint32(_consts[282])))
	a4z = m.G5
	a4A = m.Env.PyDict_SetItem(m, a4x, a4y, a4z)
	a = m.M
	if !(Y3 <= a4A) {
		k = 0
		j = b
		l = ff
		n = Y3
		o = aJ
		goto b
	}
	a4B = m.G1
	Y4 = 0
	a4C = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a4D = *(*int32)(unsafe.Add(a, uint32(a4B)+uint32(_consts[283])))
	a4E = m.G5
	a4F = m.Env.PyDict_SetItem(m, a4C, a4D, a4E)
	a = m.M
	if !(Y4 <= a4F) {
		k = 0
		j = b
		l = ff
		n = Y4
		o = aJ
		goto b
	}
	a4G = m.G1
	s3 = 0
	a4H = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a4I = *(*int32)(unsafe.Add(a, uint32(a4G)+uint32(_consts[192])))
	a4J = m.G5
	a4K = m.Env.PyDict_SetItem(m, a4H, a4I, a4J)
	a = m.M
	if !(s3 <= a4K) {
		k = 0
		j = b
		l = ff
		n = s3
		o = aJ
		goto b
	}
	bp = m.Env.PyDict_New(m)
	a = m.M
	if bp == 0 {
		k = 0
		j = b
		l = ff
		n = s3
		o = aJ
		goto b
	}
	Y5 = m.G1
	a4L = *(*int32)(unsafe.Add(a, uint32(Y5)+uint32(_consts[188])))
	a4M = *(*int32)(unsafe.Add(a, uint32(Y5)+uint32(_consts[20])))
	a4N = m.Env.PyDict_SetItem(m, bp, a4L, a4M)
	a = m.M
	if a4N < 0 {
		goto A
	}
	Y6 = m.G1
	a4O = *(*int32)(unsafe.Add(a, uint32(Y6)+uint32(_consts[189])))
	a4P = *(*int32)(unsafe.Add(a, uint32(Y6)+uint32(_consts[20])))
	a4Q = m.Env.PyDict_SetItem(m, bp, a4O, a4P)
	a = m.M
	if a4Q < 0 {
		goto A
	}
	Y7 = m.G1
	a4R = *(*int32)(unsafe.Add(a, uint32(Y7)+uint32(_consts[190])))
	a4S = *(*int32)(unsafe.Add(a, uint32(Y7)+uint32(_consts[20])))
	a4T = m.Env.PyDict_SetItem(m, bp, a4R, a4S)
	a = m.M
	if a4T < 0 {
		goto A
	}
	Y8 = m.G1
	a4U = *(*int32)(unsafe.Add(a, uint32(Y8)+uint32(_consts[191])))
	a4V = *(*int32)(unsafe.Add(a, uint32(Y8)+uint32(_consts[20])))
	a4W = m.Env.PyDict_SetItem(m, bp, a4U, a4V)
	a = m.M
	if a4W < 0 {
		goto A
	}
	Y9 = m.G1
	a4X = *(*int32)(unsafe.Add(a, uint32(Y9)+uint32(_consts[282])))
	a4Y = *(*int32)(unsafe.Add(a, uint32(Y9)+uint32(_consts[197])))
	a4Z = m.Env.PyDict_SetItem(m, bp, a4X, a4Y)
	a = m.M
	if a4Z < 0 {
		goto A
	}
	Za = m.G1
	a40 = *(*int32)(unsafe.Add(a, uint32(Za)+uint32(_consts[283])))
	a41 = *(*int32)(unsafe.Add(a, uint32(Za)+uint32(_consts[197])))
	a42 = m.Env.PyDict_SetItem(m, bp, a40, a41)
	a = m.M
	if a42 < 0 {
		goto A
	}
	Zb = m.G1
	a43 = *(*int32)(unsafe.Add(a, uint32(Zb)+uint32(_consts[192])))
	a44 = *(*int32)(unsafe.Add(a, uint32(Zb)+uint32(_consts[20])))
	a45 = m.Env.PyDict_SetItem(m, bp, a43, a44)
	a = m.M
	if a45 < 0 {
		goto A
	}
	Zc = m.G1
	a46 = *(*int32)(unsafe.Add(a, uint32(Zc)+uint32(_consts[154])))
	a47 = *(*int32)(unsafe.Add(a, uint32(Zc)+uint32(_consts[290])))
	a48 = m.Env.PyDict_SetItem(m, bp, a46, a47)
	a = m.M
	if a48 < 0 {
		goto A
	}
	k6 = m.G1
	s4 = 0
	a49 = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[112])))
	a5a = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[156])))
	a5b = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[1])))
	a5c = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[291])))
	dU = Fn1212(m, k6+692356, s4, a49, s4, a5a, a5b, a5c)
	a = m.M
	if dU == s4 {
		goto A
	}
	a5d = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dU)
	a = m.M
	s5 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(dU)+68)) = s5
	Zd = *(*int32)(unsafe.Add(a, uint32(s5)))
	if 1073741823 < Zd {
		goto vG
	}
	*(*int32)(unsafe.Add(a, uint32(s5))) = Zd + 1
vG:
	*(*int32)(unsafe.Add(a, uint32(dU)+76)) = bp
	Ze = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < Ze {
		goto vH
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = Ze + 1
vH:
	s6 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Zf = *(*int32)(unsafe.Add(a, uint32(s6)))
	if 1073741823 < Zf {
		goto kn
	}
	Zg = Zf + -1
	*(*int32)(unsafe.Add(a, uint32(s6))) = Zg
	if Zg != 0 {
		goto kn
	}
	m.Env.X_Py_Dealloc(m, s6)
	a = m.M
kn:
	Zh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = Zh
	Zi = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < Zi {
		goto ko
	}
	Zj = Zi + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = Zj
	if Zj != 0 {
		goto ko
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
ko:
	Zk = m.G1
	a5e = *(*int32)(unsafe.Add(a, uint32(Zk)+uint32(_consts[1])))
	a5f = *(*int32)(unsafe.Add(a, uint32(Zk)+uint32(_consts[112])))
	a5g = m.Env.PyDict_SetItem(m, a5e, a5f, dU)
	a = m.M
	if !(0 <= a5g) {
		bX = dU
		bY = 743
		bZ = Zh
		goto q
	}
	Zl = *(*int32)(unsafe.Add(a, uint32(dU)))
	if 1073741823 < Zl {
		goto kp
	}
	Zm = Zl + -1
	*(*int32)(unsafe.Add(a, uint32(dU))) = Zm
	if Zm != 0 {
		goto kp
	}
	m.Env.X_Py_Dealloc(m, dU)
	a = m.M
kp:
	jv = 0
	a5h = m.G1
	a5i = *(*int32)(unsafe.Add(a, uint32(a5h)+uint32(_consts[39])))
	dj = Fn1209(m, a5i)
	a = m.M
	if dj == 0 {
		k = 0
		j = b
		l = 762
		n = jv
		o = aJ
		goto b
	}
	a5j = m.G9
	if dj == a5j {
		goto kq
	}
	a5k = m.G10
	if dj == a5k {
		goto kq
	}
	a5l = m.G5
	if dj != a5l {
		goto vI
	}
kq:
	a5m = m.G9
	Zp = base.B2i32(dj == a5m)
vJ:
	Zq = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < Zq {
		goto kr
	}
	Zr = Zq + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = Zr
	if Zr != 0 {
		goto kr
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
kr:
	a5n = m.G1
	a5o = *(*int32)(unsafe.Add(a, uint32(a5n)+uint32(_consts[55])))
	cB = Fn1209(m, a5o)
	a = m.M
	if Zp == 0 {
		goto vK
	}
	if cB != 0 {
		goto vL
	}
	k = 0
	j = b
	l = 763
	n = jv
	o = aJ
	goto b
vI:
	Zn = 0
	Zo = m.Env.PyObject_IsTrue(m, dj)
	a = m.M
	if Zn <= Zo {
		Zp = Zo
		goto vJ
	}
	arJ = dj
	arK = 762
	arL = Zn
	goto iH
ae:
	a62 = m.G1
	a63 = *(*int32)(unsafe.Add(a, uint32(a62)+uint32(_consts[39])))
	dl = Fn1209(m, a63)
	a = m.M
	if dl != 0 {
		goto vM
	}
	k = 0
	j = b
	l = 788
	n = jv
	o = aJ
	goto b
ks:
	m.Env.X_Py_Dealloc(m, abz)
	a = m.M
	goto ae
vK:
	if cB != 0 {
		goto vN
	}
	k = 0
	j = b
	l = 769
	n = jv
	o = aJ
	goto b
vL:
	Zs = 0
	Zt = m.G1
	a5p = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[1])))
	a5q = *(*int32)(unsafe.Add(a, uint32(Zt)+uint32(_consts[113])))
	a5r = m.Env.PyDict_SetItem(m, a5p, a5q, cB)
	a = m.M
	if !(Zs <= a5r) {
		bX = cB
		bY = 763
		bZ = Zs
		goto q
	}
	Zu = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < Zu {
		goto kt
	}
	Zv = Zu + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = Zv
	if Zv != 0 {
		goto kt
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
kt:
	a5s = m.G1
	a5t = *(*int32)(unsafe.Add(a, uint32(a5s)+uint32(_consts[55])))
	jw = Fn1209(m, a5t)
	a = m.M
	if jw == 0 {
		aP = 764
		aQ = aJ
		goto j
	}
	Zw = 0
	Zx = m.G1
	a5u = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[1])))
	a5v = *(*int32)(unsafe.Add(a, uint32(Zx)+uint32(_consts[114])))
	a5w = m.Env.PyDict_SetItem(m, a5u, a5v, jw)
	a = m.M
	if !(Zw <= a5w) {
		bX = jw
		bY = 764
		bZ = Zw
		goto q
	}
	Zy = *(*int32)(unsafe.Add(a, uint32(jw)))
	if 1073741823 < Zy {
		goto ku
	}
	Zz = Zy + -1
	*(*int32)(unsafe.Add(a, uint32(jw))) = Zz
	if Zz != 0 {
		goto ku
	}
	m.Env.X_Py_Dealloc(m, jw)
	a = m.M
ku:
	a5x = m.G1
	a5y = *(*int32)(unsafe.Add(a, uint32(a5x)+uint32(_consts[55])))
	jx = Fn1209(m, a5y)
	a = m.M
	if jx == 0 {
		aP = 765
		aQ = aJ
		goto j
	}
	ZA = 0
	ZB = m.G1
	a5z = *(*int32)(unsafe.Add(a, uint32(ZB)+uint32(_consts[1])))
	a5A = *(*int32)(unsafe.Add(a, uint32(ZB)+uint32(_consts[115])))
	a5B = m.Env.PyDict_SetItem(m, a5z, a5A, jx)
	a = m.M
	if !(ZA <= a5B) {
		bX = jx
		bY = 765
		bZ = ZA
		goto q
	}
	ZC = *(*int32)(unsafe.Add(a, uint32(jx)))
	if 1073741823 < ZC {
		goto kv
	}
	ZD = ZC + -1
	*(*int32)(unsafe.Add(a, uint32(jx))) = ZD
	if ZD != 0 {
		goto kv
	}
	m.Env.X_Py_Dealloc(m, jx)
	a = m.M
kv:
	a5C = m.G1
	a5D = *(*int32)(unsafe.Add(a, uint32(a5C)+uint32(_consts[55])))
	jy = Fn1209(m, a5D)
	a = m.M
	if jy == 0 {
		aP = 766
		aQ = aJ
		goto j
	}
	ZE = 0
	ZF = m.G1
	a5E = *(*int32)(unsafe.Add(a, uint32(ZF)+uint32(_consts[1])))
	a5F = *(*int32)(unsafe.Add(a, uint32(ZF)+uint32(_consts[116])))
	a5G = m.Env.PyDict_SetItem(m, a5E, a5F, jy)
	a = m.M
	if !(ZE <= a5G) {
		bX = jy
		bY = 766
		bZ = ZE
		goto q
	}
	ZG = *(*int32)(unsafe.Add(a, uint32(jy)))
	if 1073741823 < ZG {
		goto ae
	}
	ZH = ZG + -1
	*(*int32)(unsafe.Add(a, uint32(jy))) = ZH
	if ZH == 0 {
		abz = jy
		goto ks
	}
	goto ae
vN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cB
	bq = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if bq == 0 {
		bX = cB
		bY = 769
		bZ = 0
		goto q
	}
	ZI = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ZI {
		goto kw
	}
	ZJ = ZI + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = ZJ
	if ZJ != 0 {
		goto kw
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
kw:
	ZK = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ZK {
		goto vO
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = ZK + 1
vO:
	ZL = Fn1213(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ZL
	nC = 769
	if ZL == 0 {
		ww = bq
		arH = nC
		goto iI
	}
	ZM = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ZM {
		goto kx
	}
	ZN = ZM + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ZN
	if ZN != 0 {
		goto kx
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
kx:
	ZO = 0
	a5H = *(*int32)(unsafe.Add(a, uint32(b)+296))
	bT = Fn1214(m, ZO, a5H)
	a = m.M
	if bT == ZO {
		arB = bq
		arC = nC
		goto iK
	}
	ZP = m.G1
	a5I = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ZQ = *(*int32)(unsafe.Add(a, uint32(ZP)+uint32(_consts[113])))
	s7 = 0
	a5J = *(*int32)(unsafe.Add(a, uint32(ZP)+uint32(_consts[156])))
	aK = Fn1215(m, bT, a5I, ZQ, ZQ, s7, a5J, s7)
	a = m.M
	if aK == s7 {
		ary = bT
		arz = bq
		arA = nC
		goto iL
	}
	a5K = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if a5K == bq {
		goto vP
	}
	a5L = m.G1
	a5M = m.Env.PyDict_SetItemString(m, aK, a5L+84701, bq)
	a = m.M
	if a5M < 0 {
		aru = bT
		arv = aK
		arw = bq
		arx = nC
		goto iM
	}
vP:
	ZR = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ZR {
		goto ky
	}
	ZS = ZR + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ZS
	if ZS != 0 {
		goto ky
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
ky:
	a5N = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	a5O = m.G11
	ZT = m.G1
	ZU = *(*int32)(unsafe.Add(a, uint32(ZT)+uint32(_consts[292])))
	ZV = *(*int32)(unsafe.Add(a, uint32(ZT)+uint32(_consts[293])))
	if a5N != a5O {
		goto vQ
	}
	a5P = m.Env.PyDict_SetItem(m, aK, ZV, ZU)
	a = m.M
	ZW = a5P
vR:
	s8 = 0
	if s8 <= ZW {
		goto vS
	}
	aL = bT
	aM = aK
	aN = 770
	aO = s8
	goto k
vQ:
	a5Q = m.Env.PyObject_SetItem(m, aK, ZV, ZU)
	a = m.M
	ZW = a5Q
	goto vR
vS:
	dV = m.Env.PyDict_New(m)
	a = m.M
	if dV == 0 {
		ars = s8
		goto iN
	}
	ZX = m.G1
	a5R = *(*int32)(unsafe.Add(a, uint32(ZX)+uint32(_consts[173])))
	a5S = *(*int32)(unsafe.Add(a, uint32(ZX)+uint32(_consts[167])))
	a5T = m.Env.PyDict_SetItem(m, dV, a5R, a5S)
	a = m.M
	if a5T < 0 {
		goto bz
	}
	ZY = m.G1
	a5U = *(*int32)(unsafe.Add(a, uint32(ZY)+uint32(_consts[154])))
	a5V = *(*int32)(unsafe.Add(a, uint32(ZY)+uint32(_consts[174])))
	a5W = m.Env.PyDict_SetItem(m, dV, a5U, a5V)
	a = m.M
	if a5W < 0 {
		goto bz
	}
	k7 = m.G1
	a5X = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[294])))
	ZZ = 0
	a5Y = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[156])))
	a5Z = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[1])))
	a50 = *(*int32)(unsafe.Add(a, uint32(k7)+uint32(_consts[295])))
	fg = Fn1212(m, k7+692372, 2, a5X, ZZ, a5Y, a5Z, a50)
	a = m.M
	if fg == ZZ {
		goto bz
	}
	a51 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fg)+76)) = dV
	k8 = *(*int32)(unsafe.Add(a, uint32(dV)))
	if 1073741823 < k8 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = k8 + 1
	if k8 == 1073741823 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(dV))) = k8
	if k8 != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, dV)
	a = m.M
bX:
	g9 = Fn1218(m, fg)
	a = m.M
	if g9 == 0 {
		ars = fg
		goto iN
	}
	Z0 = *(*int32)(unsafe.Add(a, uint32(fg)))
	if 1073741823 < Z0 {
		goto kz
	}
	Z1 = Z0 + -1
	*(*int32)(unsafe.Add(a, uint32(fg))) = Z1
	if Z1 != 0 {
		goto kz
	}
	m.Env.X_Py_Dealloc(m, fg)
	a = m.M
kz:
	a52 = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	a53 = m.G11
	a54 = m.G1
	Z2 = *(*int32)(unsafe.Add(a, uint32(a54)+uint32(_consts[177])))
	if a52 != a53 {
		goto vT
	}
	a55 = m.Env.PyDict_SetItem(m, aK, Z2, g9)
	a = m.M
	Z3 = a55
vU:
	Z4 = 0
	if Z4 <= Z3 {
		goto vV
	}
	bv = bT
	bw = aK
	bx = g9
	by = 772
	bz = Z4
	goto o
vT:
	a56 = m.Env.PyObject_SetItem(m, aK, Z2, g9)
	a = m.M
	Z3 = a56
	goto vU
vV:
	Z5 = *(*int32)(unsafe.Add(a, uint32(g9)))
	if 1073741823 < Z5 {
		goto kA
	}
	Z6 = Z5 + -1
	*(*int32)(unsafe.Add(a, uint32(g9))) = Z6
	if Z6 != 0 {
		goto kA
	}
	m.Env.X_Py_Dealloc(m, g9)
	a = m.M
kA:
	s9 = 0
	a57 = m.G1
	a58 = *(*int32)(unsafe.Add(a, uint32(a57)+uint32(_consts[113])))
	a59 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ha = Fn1217(m, bT, a58, a59, aK, s9, s9)
	a = m.M
	if ha == 0 {
		aL = bT
		aM = aK
		aN = 769
		aO = s9
		goto k
	}
	a6a = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ha)
	a = m.M
	Z7 = 0
	Z8 = m.G1
	a6b = *(*int32)(unsafe.Add(a, uint32(Z8)+uint32(_consts[1])))
	a6c = *(*int32)(unsafe.Add(a, uint32(Z8)+uint32(_consts[113])))
	a6d = m.Env.PyDict_SetItem(m, a6b, a6c, ha)
	a = m.M
	if !(Z7 <= a6d) {
		bv = bT
		bw = aK
		bx = ha
		by = 769
		bz = Z7
		goto o
	}
	Z9 = *(*int32)(unsafe.Add(a, uint32(ha)))
	if 1073741823 < Z9 {
		goto kB
	}
	aaa = Z9 + -1
	*(*int32)(unsafe.Add(a, uint32(ha))) = aaa
	if aaa != 0 {
		goto kB
	}
	m.Env.X_Py_Dealloc(m, ha)
	a = m.M
kB:
	aab = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aab {
		goto kC
	}
	aac = aab + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = aac
	if aac != 0 {
		goto kC
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
kC:
	aad = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aad {
		goto kD
	}
	aae = aad + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = aae
	if aae != 0 {
		goto kD
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
kD:
	ta = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aaf = *(*int32)(unsafe.Add(a, uint32(ta)))
	if 1073741823 < aaf {
		goto kE
	}
	aag = aaf + -1
	*(*int32)(unsafe.Add(a, uint32(ta))) = aag
	if aag != 0 {
		goto kE
	}
	m.Env.X_Py_Dealloc(m, ta)
	a = m.M
kE:
	aah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aah
	a6e = m.G1
	a6f = *(*int32)(unsafe.Add(a, uint32(a6e)+uint32(_consts[113])))
	tb = Fn1209(m, a6f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = tb
	if tb == 0 {
		ds = aah
		dt = 776
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tb
	cf = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if cf == 0 {
		mF = 776
		goto ac
	}
	tc = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aai = *(*int32)(unsafe.Add(a, uint32(tc)))
	if 1073741823 < aai {
		goto kF
	}
	aaj = aai + -1
	*(*int32)(unsafe.Add(a, uint32(tc))) = aaj
	if aaj != 0 {
		goto kF
	}
	m.Env.X_Py_Dealloc(m, tc)
	a = m.M
kF:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cf
	aak = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aak {
		aal = cf
		goto vW
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = aak + 1
	a6g = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aal = a6g
vW:
	aam = 776
	cC = Fn1213(m, aal)
	a = m.M
	if cC == 0 {
		bX = cf
		bY = aam
		bZ = 0
		goto q
	}
	td = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aan = *(*int32)(unsafe.Add(a, uint32(td)))
	if 1073741823 < aan {
		goto kG
	}
	aao = aan + -1
	*(*int32)(unsafe.Add(a, uint32(td))) = aao
	if aao != 0 {
		goto kG
	}
	m.Env.X_Py_Dealloc(m, td)
	a = m.M
kG:
	te = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = te
	tf = Fn1214(m, te, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = tf
	if tf == te {
		goto iO
	}
	aap = m.G1
	aaq = *(*int32)(unsafe.Add(a, uint32(aap)+uint32(_consts[114])))
	tg = 0
	a6h = *(*int32)(unsafe.Add(a, uint32(aap)+uint32(_consts[156])))
	cD = Fn1215(m, tf, cC, aaq, aaq, tg, a6h, tg)
	a = m.M
	if cD == tg {
		goto iO
	}
	if cC == cf {
		goto vX
	}
	aar = 0
	a6i = m.G1
	a6j = m.Env.PyDict_SetItemString(m, cD, a6i+84701, cf)
	a = m.M
	if !(aar <= a6j) {
		bv = cf
		bw = cC
		bx = cD
		by = 776
		bz = aar
		goto o
	}
vX:
	aas = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < aas {
		goto kH
	}
	aat = aas + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = aat
	if aat != 0 {
		goto kH
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
kH:
	a6k = *(*int32)(unsafe.Add(a, uint32(cD)+4))
	a6l = m.G11
	aau = m.G1
	aav = *(*int32)(unsafe.Add(a, uint32(aau)+uint32(_consts[296])))
	aaw = *(*int32)(unsafe.Add(a, uint32(aau)+uint32(_consts[293])))
	if a6k != a6l {
		goto vY
	}
	a6m = m.Env.PyDict_SetItem(m, cD, aaw, aav)
	a = m.M
	aax = a6m
vZ:
	aay = 0
	if aay <= aax {
		goto v0
	}
	wB = cC
	wC = cD
	wD = 777
	wE = aay
	goto a9
vY:
	a6n = m.Env.PyObject_SetItem(m, cD, aaw, aav)
	a = m.M
	aax = a6n
	goto vZ
v0:
	a6o = m.G1
	a6p = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a6q = *(*int32)(unsafe.Add(a, uint32(a6o)+uint32(_consts[114])))
	aaz = 0
	hb = Fn1217(m, a6p, a6q, cC, cD, aaz, aaz)
	a = m.M
	if hb == 0 {
		arq = 0
		goto iP
	}
	a6r = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hb)
	a = m.M
	aaA = m.G1
	a6s = *(*int32)(unsafe.Add(a, uint32(aaA)+uint32(_consts[1])))
	a6t = *(*int32)(unsafe.Add(a, uint32(aaA)+uint32(_consts[114])))
	a6u = m.Env.PyDict_SetItem(m, a6s, a6t, hb)
	a = m.M
	if !(0 <= a6u) {
		arq = hb
		goto iP
	}
	aaB = *(*int32)(unsafe.Add(a, uint32(hb)))
	if 1073741823 < aaB {
		goto kI
	}
	aaC = aaB + -1
	*(*int32)(unsafe.Add(a, uint32(hb))) = aaC
	if aaC != 0 {
		goto kI
	}
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
kI:
	aaD = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < aaD {
		goto kJ
	}
	aaE = aaD + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = aaE
	if aaE != 0 {
		goto kJ
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
kJ:
	th = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aaF = *(*int32)(unsafe.Add(a, uint32(th)))
	if 1073741823 < aaF {
		goto kK
	}
	aaG = aaF + -1
	*(*int32)(unsafe.Add(a, uint32(th))) = aaG
	if aaG != 0 {
		goto kK
	}
	m.Env.X_Py_Dealloc(m, th)
	a = m.M
kK:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	aaH = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aaH {
		goto kL
	}
	aaI = aaH + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = aaI
	if aaI != 0 {
		goto kL
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
kL:
	a6v = m.G1
	a6w = *(*int32)(unsafe.Add(a, uint32(a6v)+uint32(_consts[113])))
	jz = Fn1209(m, a6w)
	a = m.M
	if jz == 0 {
		or = 0
		os = 779
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jz
	aaJ = 1
	aaK = m.Env.PyTuple_FromArray(m, b+64, aaJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aaK
	if aaK == 0 {
		b0 = 0
		bh = b
		b1 = jz
		c5 = 779
		c6 = aaJ
		goto v
	}
	aaL = *(*int32)(unsafe.Add(a, uint32(jz)))
	if 1073741823 < aaL {
		goto kM
	}
	aaM = aaL + -1
	*(*int32)(unsafe.Add(a, uint32(jz))) = aaM
	if aaM != 0 {
		goto kM
	}
	m.Env.X_Py_Dealloc(m, jz)
	a = m.M
kM:
	hc = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aaN = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < aaN {
		goto v1
	}
	*(*int32)(unsafe.Add(a, uint32(hc))) = aaN + 1
v1:
	cX = Fn1213(m, hc)
	a = m.M
	if cX == 0 {
		k = 0
		j = b
		l = 779
		n = hc
		o = 1
		goto b
	}
	aaO = *(*int32)(unsafe.Add(a, uint32(hc)))
	if 1073741823 < aaO {
		goto kN
	}
	aaP = aaO + -1
	*(*int32)(unsafe.Add(a, uint32(hc))) = aaP
	if aaP != 0 {
		goto kN
	}
	m.Env.X_Py_Dealloc(m, hc)
	a = m.M
kN:
	fh = Fn1214(m, 0, cX)
	a = m.M
	if fh == 0 {
		ti = 0
		p = ti
		q = ti
		r = cX
		s = 779
		t = ti
		goto c
	}
	aaQ = m.G1
	aaR = *(*int32)(unsafe.Add(a, uint32(aaQ)+uint32(_consts[115])))
	aaS = 0
	a6x = *(*int32)(unsafe.Add(a, uint32(aaQ)+uint32(_consts[156])))
	cY = Fn1215(m, fh, cX, aaR, aaR, aaS, a6x, aaS)
	a = m.M
	if cY == 0 {
		arp = 0
		goto iQ
	}
	tj = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if cX == tj {
		nD = tj
		goto v2
	}
	a6y = m.G1
	a6z = m.Env.PyDict_SetItemString(m, cY, a6y+84701, tj)
	a = m.M
	if a6z < 0 {
		goto bA
	}
	a6A = *(*int32)(unsafe.Add(a, uint32(b)+296))
	nD = a6A
v2:
	aaT = *(*int32)(unsafe.Add(a, uint32(nD)))
	if 1073741823 < aaT {
		goto kO
	}
	aaU = aaT + -1
	*(*int32)(unsafe.Add(a, uint32(nD))) = aaU
	if aaU != 0 {
		goto kO
	}
	m.Env.X_Py_Dealloc(m, nD)
	a = m.M
kO:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	a6B = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	a6C = m.G11
	aaV = m.G1
	aaW = *(*int32)(unsafe.Add(a, uint32(aaV)+uint32(_consts[297])))
	aaX = *(*int32)(unsafe.Add(a, uint32(aaV)+uint32(_consts[293])))
	if a6B != a6C {
		goto v3
	}
	a6D = m.Env.PyDict_SetItem(m, cY, aaX, aaW)
	a = m.M
	aaY = a6D
v4:
	aaZ = 0
	if aaZ <= aaY {
		goto v5
	}
	bv = cY
	bw = fh
	bx = cX
	by = 780
	bz = aaZ
	goto o
v3:
	a6E = m.Env.PyObject_SetItem(m, cY, aaX, aaW)
	a = m.M
	aaY = a6E
	goto v4
v5:
	a6F = m.G1
	a6G = *(*int32)(unsafe.Add(a, uint32(a6F)+uint32(_consts[115])))
	tk = 0
	tl = Fn1217(m, fh, a6G, cX, cY, tk, tk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = tl
	if tl == tk {
		goto bA
	}
	a6H = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, tl)
	a = m.M
	aa0 = m.G1
	a6I = *(*int32)(unsafe.Add(a, uint32(aa0)+uint32(_consts[1])))
	a6J = *(*int32)(unsafe.Add(a, uint32(aa0)+uint32(_consts[115])))
	a6K = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a6L = m.Env.PyDict_SetItem(m, a6I, a6J, a6K)
	a = m.M
	if a6L < 0 {
		goto bA
	}
	tm = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aa1 = *(*int32)(unsafe.Add(a, uint32(tm)))
	if 1073741823 < aa1 {
		goto kP
	}
	aa2 = aa1 + -1
	*(*int32)(unsafe.Add(a, uint32(tm))) = aa2
	if aa2 != 0 {
		goto kP
	}
	m.Env.X_Py_Dealloc(m, tm)
	a = m.M
kP:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	aa3 = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < aa3 {
		goto kQ
	}
	aa4 = aa3 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = aa4
	if aa4 != 0 {
		goto kQ
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
kQ:
	aa5 = *(*int32)(unsafe.Add(a, uint32(fh)))
	if 1073741823 < aa5 {
		goto kR
	}
	aa6 = aa5 + -1
	*(*int32)(unsafe.Add(a, uint32(fh))) = aa6
	if aa6 != 0 {
		goto kR
	}
	m.Env.X_Py_Dealloc(m, fh)
	a = m.M
kR:
	aa7 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < aa7 {
		goto kS
	}
	aa8 = aa7 + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = aa8
	if aa8 != 0 {
		goto kS
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
kS:
	a6M = m.G1
	a6N = *(*int32)(unsafe.Add(a, uint32(a6M)+uint32(_consts[113])))
	jA = Fn1209(m, a6N)
	a = m.M
	if jA == 0 {
		mF = 782
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jA
	bH = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if bH == 0 {
		arm = 0
		arn = jA
		goto iR
	}
	aa9 = *(*int32)(unsafe.Add(a, uint32(jA)))
	if 1073741823 < aa9 {
		goto kT
	}
	aba = aa9 + -1
	*(*int32)(unsafe.Add(a, uint32(jA))) = aba
	if aba != 0 {
		goto kT
	}
	m.Env.X_Py_Dealloc(m, jA)
	a = m.M
kT:
	abb = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < abb {
		goto v6
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = abb + 1
v6:
	cg = Fn1213(m, bH)
	a = m.M
	if cg == 0 {
		ark = 0
		arl = bH
		goto iS
	}
	abc = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < abc {
		goto kU
	}
	abd = abc + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = abd
	if abd != 0 {
		goto kU
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
kU:
	abe = 0
	dk = Fn1214(m, abe, cg)
	a = m.M
	if dk == 0 {
		abf = 0
		B = bH
		C = abf
		D = abf
		E = cg
		F = 782
		G = abe
		goto e
	}
	abg = m.G1
	abh = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[116])))
	tn = 0
	a6O = *(*int32)(unsafe.Add(a, uint32(abg)+uint32(_consts[156])))
	to = Fn1215(m, dk, cg, abh, abh, tn, a6O, tn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = to
	if to == tn {
		goto iT
	}
	if cg == bH {
		goto v7
	}
	a6P = m.G1
	a6Q = m.Env.PyDict_SetItemString(m, to, a6P+84701, bH)
	a = m.M
	if a6Q < 0 {
		goto iT
	}
v7:
	abi = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < abi {
		goto kV
	}
	abj = abi + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = abj
	if abj != 0 {
		goto kV
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
kV:
	tp = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a6R = *(*int32)(unsafe.Add(a, uint32(tp)+4))
	a6S = m.G11
	abk = m.G1
	abl = *(*int32)(unsafe.Add(a, uint32(abk)+uint32(_consts[298])))
	abm = *(*int32)(unsafe.Add(a, uint32(abk)+uint32(_consts[293])))
	if a6R != a6S {
		goto v8
	}
	a6T = m.Env.PyDict_SetItem(m, tp, abm, abl)
	a = m.M
	abn = a6T
v9:
	abo = 0
	if abo <= abn {
		goto wa
	}
	u = cg
	v = 0
	w = dk
	x = 783
	y = abo
	goto d
v8:
	a6U = m.Env.PyObject_SetItem(m, tp, abm, abl)
	a = m.M
	abn = a6U
	goto v9
wa:
	a6V = m.G1
	a6W = *(*int32)(unsafe.Add(a, uint32(a6V)+uint32(_consts[116])))
	a6X = *(*int32)(unsafe.Add(a, uint32(b)+296))
	abp = 0
	hd = Fn1217(m, dk, a6W, cg, a6X, abp, abp)
	a = m.M
	if hd == 0 {
		arm = cg
		arn = dk
		goto iR
	}
	a6Y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hd)
	a = m.M
	abq = m.G1
	a6Z = *(*int32)(unsafe.Add(a, uint32(abq)+uint32(_consts[1])))
	a60 = *(*int32)(unsafe.Add(a, uint32(abq)+uint32(_consts[116])))
	a61 = m.Env.PyDict_SetItem(m, a6Z, a60, hd)
	a = m.M
	if !(0 <= a61) {
		tq = 0
		d = cg
		e = tq
		f = tq
		g = hd
		c = dk
		h = 782
		i = tq
		goto a
	}
	abr = *(*int32)(unsafe.Add(a, uint32(hd)))
	if 1073741823 < abr {
		goto kW
	}
	abs = abr + -1
	*(*int32)(unsafe.Add(a, uint32(hd))) = abs
	if abs != 0 {
		goto kW
	}
	m.Env.X_Py_Dealloc(m, hd)
	a = m.M
kW:
	tr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	abt = *(*int32)(unsafe.Add(a, uint32(tr)))
	if 1073741823 < abt {
		goto kX
	}
	abu = abt + -1
	*(*int32)(unsafe.Add(a, uint32(tr))) = abu
	if abu != 0 {
		goto kX
	}
	m.Env.X_Py_Dealloc(m, tr)
	a = m.M
kX:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	abv = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < abv {
		goto kY
	}
	abw = abv + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = abw
	if abw != 0 {
		goto kY
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
kY:
	abx = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < abx {
		goto ae
	}
	aby = abx + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = aby
	if aby != 0 {
		goto ae
	}
	abz = cg
	goto ks
vM:
	a64 = m.G9
	if dl == a64 {
		goto kZ
	}
	a65 = m.G10
	if dl == a65 {
		goto kZ
	}
	a66 = m.G5
	if dl != a66 {
		goto wb
	}
kZ:
	a67 = m.G9
	abC = base.B2i32(dl == a67)
wc:
	abD = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < abD {
		goto k0
	}
	abE = abD + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = abE
	if abE != 0 {
		goto k0
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
k0:
	a68 = m.G1
	a69 = *(*int32)(unsafe.Add(a, uint32(a68)+uint32(_consts[35])))
	cE = Fn1209(m, a69)
	a = m.M
	if abC == 0 {
		goto wd
	}
	if cE != 0 {
		goto we
	}
	k = 0
	j = b
	l = 789
	n = jv
	o = aJ
	goto b
wb:
	abA = 0
	abB = m.Env.PyObject_IsTrue(m, dl)
	a = m.M
	if abA <= abB {
		abC = abB
		goto wc
	}
	arJ = dl
	arK = 788
	arL = abA
	goto iH
af:
	nI = 0
	tD = m.G1
	a9a = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[4])))
	ado = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[120])))
	a9b = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[156])))
	hm = Fn1215(m, nI, a9a, ado, ado, nI, a9b, nI)
	a = m.M
	if hm != 0 {
		goto wf
	}
	k = 0
	j = b
	l = 833
	n = nI
	o = aJ
	goto b
k1:
	m.Env.X_Py_Dealloc(m, adn)
	a = m.M
	goto af
wd:
	if cE != 0 {
		goto wg
	}
	k = 0
	j = b
	l = 793
	n = jv
	o = aJ
	goto b
we:
	abF = 0
	abG = m.G1
	a7a = *(*int32)(unsafe.Add(a, uint32(abG)+uint32(_consts[1])))
	a7b = *(*int32)(unsafe.Add(a, uint32(abG)+uint32(_consts[117])))
	a7c = m.Env.PyDict_SetItem(m, a7a, a7b, cE)
	a = m.M
	if !(abF <= a7c) {
		bX = cE
		bY = 789
		bZ = abF
		goto q
	}
	abH = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < abH {
		goto k2
	}
	abI = abH + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = abI
	if abI != 0 {
		goto k2
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
k2:
	a7d = m.G1
	a7e = *(*int32)(unsafe.Add(a, uint32(a7d)+uint32(_consts[35])))
	jB = Fn1209(m, a7e)
	a = m.M
	if jB == 0 {
		aP = 790
		aQ = aJ
		goto j
	}
	abJ = 0
	abK = m.G1
	a7f = *(*int32)(unsafe.Add(a, uint32(abK)+uint32(_consts[1])))
	a7g = *(*int32)(unsafe.Add(a, uint32(abK)+uint32(_consts[118])))
	a7h = m.Env.PyDict_SetItem(m, a7f, a7g, jB)
	a = m.M
	if !(abJ <= a7h) {
		bX = jB
		bY = 790
		bZ = abJ
		goto q
	}
	abL = *(*int32)(unsafe.Add(a, uint32(jB)))
	if 1073741823 < abL {
		goto af
	}
	abM = abL + -1
	*(*int32)(unsafe.Add(a, uint32(jB))) = abM
	if abM == 0 {
		adn = jB
		goto k1
	}
	goto af
wg:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cE
	br = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if br == 0 {
		bX = cE
		bY = 793
		bZ = 0
		goto q
	}
	abN = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < abN {
		goto k3
	}
	abO = abN + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = abO
	if abO != 0 {
		goto k3
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
k3:
	abP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < abP {
		goto wh
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = abP + 1
wh:
	abQ = Fn1213(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = abQ
	nE = 793
	if abQ == 0 {
		ww = br
		arH = nE
		goto iI
	}
	abR = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < abR {
		goto k4
	}
	abS = abR + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = abS
	if abS != 0 {
		goto k4
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
k4:
	abT = 0
	a7i = *(*int32)(unsafe.Add(a, uint32(b)+296))
	az = Fn1214(m, abT, a7i)
	a = m.M
	if az == abT {
		arB = br
		arC = nE
		goto iK
	}
	abU = m.G1
	a7j = *(*int32)(unsafe.Add(a, uint32(b)+296))
	abV = *(*int32)(unsafe.Add(a, uint32(abU)+uint32(_consts[117])))
	ts = 0
	a7k = *(*int32)(unsafe.Add(a, uint32(abU)+uint32(_consts[156])))
	af = Fn1215(m, az, a7j, abV, abV, ts, a7k, ts)
	a = m.M
	if af == ts {
		ary = az
		arz = br
		arA = nE
		goto iL
	}
	a7l = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if a7l == br {
		goto wi
	}
	a7m = m.G1
	a7n = m.Env.PyDict_SetItemString(m, af, a7m+84701, br)
	a = m.M
	if a7n < 0 {
		aru = az
		arv = af
		arw = br
		arx = nE
		goto iM
	}
wi:
	abW = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < abW {
		goto k5
	}
	abX = abW + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = abX
	if abX != 0 {
		goto k5
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
k5:
	dW = m.Env.PyDict_New(m)
	a = m.M
	if dW == 0 {
		aL = az
		aM = af
		aN = 794
		aO = 0
		goto k
	}
	abY = m.G1
	a7o = *(*int32)(unsafe.Add(a, uint32(abY)+uint32(_consts[173])))
	a7p = *(*int32)(unsafe.Add(a, uint32(abY)+uint32(_consts[167])))
	a7q = m.Env.PyDict_SetItem(m, dW, a7o, a7p)
	a = m.M
	if a7q < 0 {
		goto bB
	}
	abZ = m.G1
	a7r = *(*int32)(unsafe.Add(a, uint32(abZ)+uint32(_consts[154])))
	a7s = *(*int32)(unsafe.Add(a, uint32(abZ)+uint32(_consts[174])))
	a7t = m.Env.PyDict_SetItem(m, dW, a7r, a7s)
	a = m.M
	if a7t < 0 {
		goto bB
	}
	k9 = m.G1
	a7u = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[299])))
	ab0 = 0
	a7v = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[156])))
	a7w = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[1])))
	a7x = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[300])))
	fi = Fn1212(m, k9+692388, 2, a7u, ab0, a7v, a7w, a7x)
	a = m.M
	if fi == ab0 {
		goto bB
	}
	a7y = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fi)+76)) = dW
	la = *(*int32)(unsafe.Add(a, uint32(dW)))
	if 1073741823 < la {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = la + 1
	if la == 1073741823 {
		goto bY
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = la
	if la != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, dW)
	a = m.M
bY:
	he = Fn1218(m, fi)
	a = m.M
	if he == 0 {
		aL = az
		aM = af
		aN = 794
		aO = fi
		goto k
	}
	ab1 = *(*int32)(unsafe.Add(a, uint32(fi)))
	if 1073741823 < ab1 {
		goto k6
	}
	ab2 = ab1 + -1
	*(*int32)(unsafe.Add(a, uint32(fi))) = ab2
	if ab2 != 0 {
		goto k6
	}
	m.Env.X_Py_Dealloc(m, fi)
	a = m.M
k6:
	a7z = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a7A = m.G11
	a7B = m.G1
	ab3 = *(*int32)(unsafe.Add(a, uint32(a7B)+uint32(_consts[177])))
	if a7z != a7A {
		goto wj
	}
	a7C = m.Env.PyDict_SetItem(m, af, ab3, he)
	a = m.M
	ab4 = a7C
wk:
	ab5 = 0
	if ab5 <= ab4 {
		goto wl
	}
	fY = az
	fZ = af
	f0 = he
	f1 = 794
	f2 = ab5
	goto E
wj:
	a7D = m.Env.PyObject_SetItem(m, af, ab3, he)
	a = m.M
	ab4 = a7D
	goto wk
wl:
	ab6 = *(*int32)(unsafe.Add(a, uint32(he)))
	if 1073741823 < ab6 {
		goto k7
	}
	ab7 = ab6 + -1
	*(*int32)(unsafe.Add(a, uint32(he))) = ab7
	if ab7 != 0 {
		goto k7
	}
	m.Env.X_Py_Dealloc(m, he)
	a = m.M
k7:
	fj = m.Env.PyDict_New(m)
	a = m.M
	if fj == 0 {
		aL = az
		aM = af
		aN = 798
		aO = 0
		goto k
	}
	ab8 = m.G1
	a7E = *(*int32)(unsafe.Add(a, uint32(ab8)+uint32(_consts[154])))
	a7F = *(*int32)(unsafe.Add(a, uint32(ab8)+uint32(_consts[178])))
	a7G = m.Env.PyDict_SetItem(m, fj, a7E, a7F)
	a = m.M
	if a7G < 0 {
		goto iU
	}
	lb = m.G1
	a7H = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[301])))
	ab9 = 0
	a7I = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[156])))
	a7J = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[1])))
	a7K = *(*int32)(unsafe.Add(a, uint32(lb)+uint32(_consts[302])))
	fk = Fn1212(m, lb+692404, 2, a7H, ab9, a7I, a7J, a7K)
	a = m.M
	if fk == ab9 {
		goto iU
	}
	a7L = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fk)+76)) = fj
	lc = *(*int32)(unsafe.Add(a, uint32(fj)))
	if 1073741823 < lc {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = lc + 1
	if lc == 1073741823 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(fj))) = lc
	if lc != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, fj)
	a = m.M
bZ:
	hf = Fn1218(m, fk)
	a = m.M
	if hf == 0 {
		aL = az
		aM = af
		aN = 798
		aO = fk
		goto k
	}
	aca = *(*int32)(unsafe.Add(a, uint32(fk)))
	if 1073741823 < aca {
		goto k8
	}
	acb = aca + -1
	*(*int32)(unsafe.Add(a, uint32(fk))) = acb
	if acb != 0 {
		goto k8
	}
	m.Env.X_Py_Dealloc(m, fk)
	a = m.M
k8:
	a7M = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a7N = m.G11
	a7O = m.G1
	acc = *(*int32)(unsafe.Add(a, uint32(a7O)+uint32(_consts[181])))
	if a7M != a7N {
		goto wm
	}
	a7P = m.Env.PyDict_SetItem(m, af, acc, hf)
	a = m.M
	acd = a7P
wn:
	ace = 0
	if ace <= acd {
		goto wo
	}
	fY = az
	fZ = af
	f0 = hf
	f1 = 798
	f2 = ace
	goto E
wm:
	a7Q = m.Env.PyObject_SetItem(m, af, acc, hf)
	a = m.M
	acd = a7Q
	goto wn
wo:
	acf = *(*int32)(unsafe.Add(a, uint32(hf)))
	if 1073741823 < acf {
		goto k9
	}
	acg = acf + -1
	*(*int32)(unsafe.Add(a, uint32(hf))) = acg
	if acg != 0 {
		goto k9
	}
	m.Env.X_Py_Dealloc(m, hf)
	a = m.M
k9:
	dX = m.Env.PyDict_New(m)
	a = m.M
	if dX == 0 {
		aL = az
		aM = af
		aN = 804
		aO = 0
		goto k
	}
	ach = m.G1
	a7R = *(*int32)(unsafe.Add(a, uint32(ach)+uint32(_consts[182])))
	a7S = *(*int32)(unsafe.Add(a, uint32(ach)+uint32(_consts[35])))
	a7T = m.Env.PyDict_SetItem(m, dX, a7R, a7S)
	a = m.M
	if a7T < 0 {
		goto bC
	}
	aci = m.G1
	a7U = *(*int32)(unsafe.Add(a, uint32(aci)+uint32(_consts[154])))
	a7V = *(*int32)(unsafe.Add(a, uint32(aci)+uint32(_consts[35])))
	a7W = m.Env.PyDict_SetItem(m, dX, a7U, a7V)
	a = m.M
	if a7W < 0 {
		goto bC
	}
	ld = m.G1
	a7X = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[303])))
	acj = 0
	a7Y = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[156])))
	a7Z = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[1])))
	a70 = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[304])))
	fl = Fn1212(m, ld+692420, 2, a7X, acj, a7Y, a7Z, a70)
	a = m.M
	if fl == acj {
		goto bC
	}
	a71 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fl)+76)) = dX
	le = *(*int32)(unsafe.Add(a, uint32(dX)))
	if 1073741823 < le {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = le + 1
	if le == 1073741823 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(dX))) = le
	if le != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, dX)
	a = m.M
b0:
	hg = Fn1218(m, fl)
	a = m.M
	if hg == 0 {
		aL = az
		aM = af
		aN = 804
		aO = fl
		goto k
	}
	ack = *(*int32)(unsafe.Add(a, uint32(fl)))
	if 1073741823 < ack {
		goto la
	}
	acl = ack + -1
	*(*int32)(unsafe.Add(a, uint32(fl))) = acl
	if acl != 0 {
		goto la
	}
	m.Env.X_Py_Dealloc(m, fl)
	a = m.M
la:
	a72 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	a73 = m.G11
	a74 = m.G1
	acm = *(*int32)(unsafe.Add(a, uint32(a74)+uint32(_consts[186])))
	if a72 != a73 {
		goto wp
	}
	a75 = m.Env.PyDict_SetItem(m, af, acm, hg)
	a = m.M
	acn = a75
wq:
	aco = 0
	if aco <= acn {
		goto wr
	}
	fY = az
	fZ = af
	f0 = hg
	f1 = 804
	f2 = aco
	goto E
wp:
	a76 = m.Env.PyObject_SetItem(m, af, acm, hg)
	a = m.M
	acn = a76
	goto wq
wr:
	acp = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1073741823 < acp {
		goto lb
	}
	acq = acp + -1
	*(*int32)(unsafe.Add(a, uint32(hg))) = acq
	if acq != 0 {
		goto lb
	}
	m.Env.X_Py_Dealloc(m, hg)
	a = m.M
lb:
	tt = 0
	a77 = m.G1
	a78 = *(*int32)(unsafe.Add(a, uint32(a77)+uint32(_consts[117])))
	a79 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hh = Fn1217(m, az, a78, a79, af, tt, tt)
	a = m.M
	if hh == 0 {
		aL = az
		aM = af
		aN = 793
		aO = tt
		goto k
	}
	a8a = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hh)
	a = m.M
	acr = 0
	acs = m.G1
	a8b = *(*int32)(unsafe.Add(a, uint32(acs)+uint32(_consts[1])))
	a8c = *(*int32)(unsafe.Add(a, uint32(acs)+uint32(_consts[117])))
	a8d = m.Env.PyDict_SetItem(m, a8b, a8c, hh)
	a = m.M
	if !(acr <= a8d) {
		fY = az
		fZ = af
		f0 = hh
		f1 = 793
		f2 = acr
		goto E
	}
	act = *(*int32)(unsafe.Add(a, uint32(hh)))
	if 1073741823 < act {
		goto lc
	}
	acu = act + -1
	*(*int32)(unsafe.Add(a, uint32(hh))) = acu
	if acu != 0 {
		goto lc
	}
	m.Env.X_Py_Dealloc(m, hh)
	a = m.M
lc:
	acv = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < acv {
		goto ld
	}
	acw = acv + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = acw
	if acw != 0 {
		goto ld
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ld:
	acx = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < acx {
		goto le
	}
	acy = acx + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = acy
	if acy != 0 {
		goto le
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
le:
	tu = *(*int32)(unsafe.Add(a, uint32(b)+296))
	acz = *(*int32)(unsafe.Add(a, uint32(tu)))
	if 1073741823 < acz {
		goto lf
	}
	acA = acz + -1
	*(*int32)(unsafe.Add(a, uint32(tu))) = acA
	if acA != 0 {
		goto lf
	}
	m.Env.X_Py_Dealloc(m, tu)
	a = m.M
lf:
	acB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = acB
	a8e = m.G1
	a8f = *(*int32)(unsafe.Add(a, uint32(a8e)+uint32(_consts[35])))
	tv = Fn1209(m, a8f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = tv
	if tv == 0 {
		ds = acB
		dt = 811
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tv
	cF = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if cF == 0 {
		mF = 811
		goto ac
	}
	tw = *(*int32)(unsafe.Add(a, uint32(b)+296))
	acC = *(*int32)(unsafe.Add(a, uint32(tw)))
	if 1073741823 < acC {
		goto lg
	}
	acD = acC + -1
	*(*int32)(unsafe.Add(a, uint32(tw))) = acD
	if acD != 0 {
		goto lg
	}
	m.Env.X_Py_Dealloc(m, tw)
	a = m.M
lg:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cF
	acE = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < acE {
		acF = cF
		goto ws
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = acE + 1
	a8g = *(*int32)(unsafe.Add(a, uint32(b)+296))
	acF = a8g
ws:
	dm = Fn1213(m, acF)
	a = m.M
	if dm == 0 {
		tx = 0
		arh = tx
		ari = tx
		arj = tx
		goto iV
	}
	ty = *(*int32)(unsafe.Add(a, uint32(b)+296))
	acG = *(*int32)(unsafe.Add(a, uint32(ty)))
	if 1073741823 < acG {
		goto lh
	}
	acH = acG + -1
	*(*int32)(unsafe.Add(a, uint32(ty))) = acH
	if acH != 0 {
		goto lh
	}
	m.Env.X_Py_Dealloc(m, ty)
	a = m.M
lh:
	tz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = tz
	tA = Fn1214(m, tz, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = tA
	if tA == tz {
		goto iW
	}
	acI = m.G1
	acJ = *(*int32)(unsafe.Add(a, uint32(acI)+uint32(_consts[118])))
	tB = 0
	a8h = *(*int32)(unsafe.Add(a, uint32(acI)+uint32(_consts[156])))
	bs = Fn1215(m, tA, dm, acJ, acJ, tB, a8h, tB)
	a = m.M
	if bs == tB {
		goto iW
	}
	if dm == cF {
		goto wt
	}
	acK = 0
	a8i = m.G1
	a8j = m.Env.PyDict_SetItemString(m, bs, a8i+84701, cF)
	a = m.M
	if !(acK <= a8j) {
		n9 = cF
		oa = 0
		ob = 811
		oc = acK
		goto aB
	}
wt:
	acL = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < acL {
		goto li
	}
	acM = acL + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = acM
	if acM != 0 {
		goto li
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
li:
	nF = 812
	dY = m.Env.PyDict_New(m)
	a = m.M
	if dY == 0 {
		wn = nF
		goto bD
	}
	acN = m.G1
	a8k = *(*int32)(unsafe.Add(a, uint32(acN)+uint32(_consts[173])))
	a8l = *(*int32)(unsafe.Add(a, uint32(acN)+uint32(_consts[167])))
	a8m = m.Env.PyDict_SetItem(m, dY, a8k, a8l)
	a = m.M
	if a8m < 0 {
		goto bE
	}
	acO = m.G1
	a8n = *(*int32)(unsafe.Add(a, uint32(acO)+uint32(_consts[154])))
	a8o = *(*int32)(unsafe.Add(a, uint32(acO)+uint32(_consts[174])))
	a8p = m.Env.PyDict_SetItem(m, dY, a8n, a8o)
	a = m.M
	if a8p < 0 {
		goto bE
	}
	lf = m.G1
	a8q = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[305])))
	acP = 0
	a8r = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[156])))
	a8s = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[1])))
	a8t = *(*int32)(unsafe.Add(a, uint32(lf)+uint32(_consts[306])))
	fm = Fn1212(m, lf+692436, 2, a8q, acP, a8r, a8s, a8t)
	a = m.M
	if fm == acP {
		goto bE
	}
	a8u = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fm)+76)) = dY
	lg = *(*int32)(unsafe.Add(a, uint32(dY)))
	if 1073741823 < lg {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = lg + 1
	if lg == 1073741823 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(dY))) = lg
	if lg != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, dY)
	a = m.M
b1:
	hi = Fn1218(m, fm)
	a = m.M
	if hi == 0 {
		n7 = nF
		n8 = fm
		goto aC
	}
	acQ = *(*int32)(unsafe.Add(a, uint32(fm)))
	if 1073741823 < acQ {
		goto lj
	}
	acR = acQ + -1
	*(*int32)(unsafe.Add(a, uint32(fm))) = acR
	if acR != 0 {
		goto lj
	}
	m.Env.X_Py_Dealloc(m, fm)
	a = m.M
lj:
	a8v = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	a8w = m.G11
	a8x = m.G1
	acS = *(*int32)(unsafe.Add(a, uint32(a8x)+uint32(_consts[177])))
	if a8v != a8w {
		goto wu
	}
	a8y = m.Env.PyDict_SetItem(m, bs, acS, hi)
	a = m.M
	acT = a8y
wv:
	if 0 <= acT {
		goto ww
	}
	jP = hi
	jQ = nF
	goto S
wu:
	a8z = m.Env.PyObject_SetItem(m, bs, acS, hi)
	a = m.M
	acT = a8z
	goto wv
ww:
	acU = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1073741823 < acU {
		goto lk
	}
	acV = acU + -1
	*(*int32)(unsafe.Add(a, uint32(hi))) = acV
	if acV != 0 {
		goto lk
	}
	m.Env.X_Py_Dealloc(m, hi)
	a = m.M
lk:
	nG = 816
	fn = m.Env.PyDict_New(m)
	a = m.M
	if fn == 0 {
		wn = nG
		goto bD
	}
	acW = m.G1
	a8A = *(*int32)(unsafe.Add(a, uint32(acW)+uint32(_consts[154])))
	a8B = *(*int32)(unsafe.Add(a, uint32(acW)+uint32(_consts[178])))
	a8C = m.Env.PyDict_SetItem(m, fn, a8A, a8B)
	a = m.M
	if a8C < 0 {
		goto iX
	}
	lh = m.G1
	a8D = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[307])))
	acX = 0
	a8E = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[156])))
	a8F = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[1])))
	a8G = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[308])))
	fo = Fn1212(m, lh+692452, 2, a8D, acX, a8E, a8F, a8G)
	a = m.M
	if fo == acX {
		goto iX
	}
	a8H = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fo)+76)) = fn
	li = *(*int32)(unsafe.Add(a, uint32(fn)))
	if 1073741823 < li {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = li + 1
	if li == 1073741823 {
		goto b2
	}
	*(*int32)(unsafe.Add(a, uint32(fn))) = li
	if li != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, fn)
	a = m.M
b2:
	hj = Fn1218(m, fo)
	a = m.M
	if hj == 0 {
		n7 = nG
		n8 = fo
		goto aC
	}
	acY = *(*int32)(unsafe.Add(a, uint32(fo)))
	if 1073741823 < acY {
		goto ll
	}
	acZ = acY + -1
	*(*int32)(unsafe.Add(a, uint32(fo))) = acZ
	if acZ != 0 {
		goto ll
	}
	m.Env.X_Py_Dealloc(m, fo)
	a = m.M
ll:
	a8I = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	a8J = m.G11
	a8K = m.G1
	ac0 = *(*int32)(unsafe.Add(a, uint32(a8K)+uint32(_consts[181])))
	if a8I != a8J {
		goto wx
	}
	a8L = m.Env.PyDict_SetItem(m, bs, ac0, hj)
	a = m.M
	ac1 = a8L
wy:
	if 0 <= ac1 {
		goto wz
	}
	jP = hj
	jQ = nG
	goto S
wx:
	a8M = m.Env.PyObject_SetItem(m, bs, ac0, hj)
	a = m.M
	ac1 = a8M
	goto wy
wz:
	ac2 = *(*int32)(unsafe.Add(a, uint32(hj)))
	if 1073741823 < ac2 {
		goto lm
	}
	ac3 = ac2 + -1
	*(*int32)(unsafe.Add(a, uint32(hj))) = ac3
	if ac3 != 0 {
		goto lm
	}
	m.Env.X_Py_Dealloc(m, hj)
	a = m.M
lm:
	nH = 822
	dZ = m.Env.PyDict_New(m)
	a = m.M
	if dZ == 0 {
		wn = nH
		goto bD
	}
	ac4 = m.G1
	a8N = *(*int32)(unsafe.Add(a, uint32(ac4)+uint32(_consts[182])))
	a8O = *(*int32)(unsafe.Add(a, uint32(ac4)+uint32(_consts[35])))
	a8P = m.Env.PyDict_SetItem(m, dZ, a8N, a8O)
	a = m.M
	if a8P < 0 {
		goto bF
	}
	ac5 = m.G1
	a8Q = *(*int32)(unsafe.Add(a, uint32(ac5)+uint32(_consts[154])))
	a8R = *(*int32)(unsafe.Add(a, uint32(ac5)+uint32(_consts[35])))
	a8S = m.Env.PyDict_SetItem(m, dZ, a8Q, a8R)
	a = m.M
	if a8S < 0 {
		goto bF
	}
	lj = m.G1
	a8T = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[309])))
	ac6 = 0
	a8U = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[156])))
	a8V = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[1])))
	a8W = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[310])))
	fp = Fn1212(m, lj+692468, 2, a8T, ac6, a8U, a8V, a8W)
	a = m.M
	if fp == ac6 {
		goto bF
	}
	a8X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fp)+76)) = dZ
	lk = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < lk {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = lk + 1
	if lk == 1073741823 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(dZ))) = lk
	if lk != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
b3:
	hk = Fn1218(m, fp)
	a = m.M
	if hk == 0 {
		n7 = nH
		n8 = fp
		goto aC
	}
	ac7 = *(*int32)(unsafe.Add(a, uint32(fp)))
	if 1073741823 < ac7 {
		goto ln
	}
	ac8 = ac7 + -1
	*(*int32)(unsafe.Add(a, uint32(fp))) = ac8
	if ac8 != 0 {
		goto ln
	}
	m.Env.X_Py_Dealloc(m, fp)
	a = m.M
ln:
	a8Y = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	a8Z = m.G11
	a80 = m.G1
	ac9 = *(*int32)(unsafe.Add(a, uint32(a80)+uint32(_consts[186])))
	if a8Y != a8Z {
		goto wA
	}
	a81 = m.Env.PyDict_SetItem(m, bs, ac9, hk)
	a = m.M
	ada = a81
wB:
	if 0 <= ada {
		goto wC
	}
	jP = hk
	jQ = nH
	goto S
wA:
	a82 = m.Env.PyObject_SetItem(m, bs, ac9, hk)
	a = m.M
	ada = a82
	goto wB
wC:
	adb = *(*int32)(unsafe.Add(a, uint32(hk)))
	if 1073741823 < adb {
		goto lo
	}
	adc = adb + -1
	*(*int32)(unsafe.Add(a, uint32(hk))) = adc
	if adc != 0 {
		goto lo
	}
	m.Env.X_Py_Dealloc(m, hk)
	a = m.M
lo:
	a83 = m.G1
	a84 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a85 = *(*int32)(unsafe.Add(a, uint32(a83)+uint32(_consts[118])))
	add = 0
	hl = Fn1217(m, a84, a85, dm, bs, add, add)
	a = m.M
	if hl == 0 {
		arc = 0
		goto iY
	}
	a86 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hl)
	a = m.M
	ade = m.G1
	a87 = *(*int32)(unsafe.Add(a, uint32(ade)+uint32(_consts[1])))
	a88 = *(*int32)(unsafe.Add(a, uint32(ade)+uint32(_consts[118])))
	a89 = m.Env.PyDict_SetItem(m, a87, a88, hl)
	a = m.M
	if !(0 <= a89) {
		arc = hl
		goto iY
	}
	adf = *(*int32)(unsafe.Add(a, uint32(hl)))
	if 1073741823 < adf {
		goto lp
	}
	adg = adf + -1
	*(*int32)(unsafe.Add(a, uint32(hl))) = adg
	if adg != 0 {
		goto lp
	}
	m.Env.X_Py_Dealloc(m, hl)
	a = m.M
lp:
	adh = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < adh {
		goto lq
	}
	adi = adh + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = adi
	if adi != 0 {
		goto lq
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
lq:
	tC = *(*int32)(unsafe.Add(a, uint32(b)+296))
	adj = *(*int32)(unsafe.Add(a, uint32(tC)))
	if 1073741823 < adj {
		goto lr
	}
	adk = adj + -1
	*(*int32)(unsafe.Add(a, uint32(tC))) = adk
	if adk != 0 {
		goto lr
	}
	m.Env.X_Py_Dealloc(m, tC)
	a = m.M
lr:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	adl = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < adl {
		goto af
	}
	adm = adl + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = adm
	if adm != 0 {
		goto af
	}
	adn = dm
	goto k1
wf:
	adp = m.G1
	a9c = *(*int32)(unsafe.Add(a, uint32(adp)+uint32(_consts[4])))
	a9d = *(*int32)(unsafe.Add(a, uint32(adp)+uint32(_consts[120])))
	tE = 0
	a9e = m.G8
	tF = Fn1217(m, a9e, a9d, a9c, hm, tE, tE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = tF
	if tF == 0 {
		b0 = tE
		bh = b
		b1 = hm
		c5 = 833
		c6 = 1
		goto v
	}
	a9f = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, tF)
	a = m.M
	adq = m.G1
	a9g = *(*int32)(unsafe.Add(a, uint32(adq)+uint32(_consts[1])))
	a9h = *(*int32)(unsafe.Add(a, uint32(adq)+uint32(_consts[120])))
	a9i = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a9j = m.Env.PyDict_SetItem(m, a9g, a9h, a9i)
	a = m.M
	if !(0 <= a9j) {
		k = 0
		j = b
		l = 833
		n = hm
		o = 1
		goto b
	}
	tG = *(*int32)(unsafe.Add(a, uint32(b)+296))
	adr = *(*int32)(unsafe.Add(a, uint32(tG)))
	if 1073741823 < adr {
		goto ls
	}
	ads = adr + -1
	*(*int32)(unsafe.Add(a, uint32(tG))) = ads
	if ads != 0 {
		goto ls
	}
	m.Env.X_Py_Dealloc(m, tG)
	a = m.M
ls:
	adt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = adt
	adu = *(*int32)(unsafe.Add(a, uint32(hm)))
	if 1073741823 < adu {
		goto lt
	}
	adv = adu + -1
	*(*int32)(unsafe.Add(a, uint32(hm))) = adv
	if adv != 0 {
		goto lt
	}
	m.Env.X_Py_Dealloc(m, hm)
	a = m.M
lt:
	a9k = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a9k
	ll = 1
	adw = 837
	cG = m.Env.PyTuple_FromArray(m, b+64, ll)
	a = m.M
	if cG == 0 {
		k = 0
		j = b
		l = adw
		n = adt
		o = ll
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = cG
	adx = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < adx {
		ady = cG
		goto wD
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = adx + 1
	a9l = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ady = a9l
wD:
	bU = Fn1213(m, ady)
	a = m.M
	if bU == 0 {
		k = 0
		j = b
		l = adw
		n = cG
		o = ll
		goto b
	}
	tH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	adz = *(*int32)(unsafe.Add(a, uint32(tH)))
	if 1073741823 < adz {
		goto lu
	}
	adA = adz + -1
	*(*int32)(unsafe.Add(a, uint32(tH))) = adA
	if adA != 0 {
		goto lu
	}
	m.Env.X_Py_Dealloc(m, tH)
	a = m.M
lu:
	tI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = tI
	tJ = Fn1214(m, tI, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = tJ
	if tJ == tI {
		goto i0
	}
	adB = m.G1
	adC = *(*int32)(unsafe.Add(a, uint32(adB)+uint32(_consts[311])))
	tK = 0
	a9m = *(*int32)(unsafe.Add(a, uint32(adB)+uint32(_consts[156])))
	bI = Fn1215(m, tJ, bU, adC, adC, tK, a9m, tK)
	a = m.M
	if bI == tK {
		goto i0
	}
	if bU == cG {
		goto wE
	}
	a9n = m.G1
	a9o = m.Env.PyDict_SetItemString(m, bI, a9n+84701, cG)
	a = m.M
	if !(0 <= a9o) {
		arb = bI
		goto iZ
	}
wE:
	adD = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < adD {
		goto lv
	}
	adE = adD + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = adE
	if adE != 0 {
		goto lv
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
lv:
	tL = 838
	d0 = m.Env.PyDict_New(m)
	a = m.M
	if d0 == 0 {
		adF = 0
		p = bI
		q = adF
		r = bU
		s = tL
		t = adF
		goto c
	}
	adG = m.G1
	a9p = *(*int32)(unsafe.Add(a, uint32(adG)+uint32(_consts[312])))
	a9q = *(*int32)(unsafe.Add(a, uint32(adG)+uint32(_consts[313])))
	a9r = m.Env.PyDict_SetItem(m, d0, a9p, a9q)
	a = m.M
	if a9r < 0 {
		goto bG
	}
	adH = m.G1
	a9s = *(*int32)(unsafe.Add(a, uint32(adH)+uint32(_consts[154])))
	a9t = *(*int32)(unsafe.Add(a, uint32(adH)+uint32(_consts[314])))
	a9u = m.Env.PyDict_SetItem(m, d0, a9s, a9t)
	a = m.M
	if a9u < 0 {
		goto bG
	}
	lm = m.G1
	tM = 0
	a9v = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[315])))
	a9w = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[156])))
	a9x = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[1])))
	a9y = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[316])))
	d1 = Fn1212(m, lm+692484, tM, a9v, tM, a9w, a9x, a9y)
	a = m.M
	if d1 == tM {
		goto bG
	}
	a9z = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d1)+76)) = d0
	ln = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < ln {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = ln + 1
	if ln == 1073741823 {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = ln
	if ln != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
b4:
	a9A = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	a9B = m.G11
	a9C = m.G1
	adI = *(*int32)(unsafe.Add(a, uint32(a9C)+uint32(_consts[317])))
	if a9A != a9B {
		goto wF
	}
	a9D = m.Env.PyDict_SetItem(m, bI, adI, d1)
	a = m.M
	adJ = a9D
wG:
	if 0 <= adJ {
		goto wH
	}
	p = bI
	q = 0
	r = bU
	s = tL
	t = d1
	goto c
wF:
	a9E = m.Env.PyObject_SetItem(m, bI, adI, d1)
	a = m.M
	adJ = a9E
	goto wG
wH:
	adK = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < adK {
		goto lw
	}
	adL = adK + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = adL
	if adL != 0 {
		goto lw
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
lw:
	a9F = m.G1
	a9G = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a9H = *(*int32)(unsafe.Add(a, uint32(a9F)+uint32(_consts[311])))
	adM = 0
	hn = Fn1217(m, a9G, a9H, bU, bI, adM, adM)
	a = m.M
	if hn == 0 {
		adN = 0
		p = bI
		q = adN
		r = bU
		s = 837
		t = adN
		goto c
	}
	a9I = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hn)
	a = m.M
	adO = m.G1
	a9J = *(*int32)(unsafe.Add(a, uint32(adO)+uint32(_consts[1])))
	a9K = *(*int32)(unsafe.Add(a, uint32(adO)+uint32(_consts[311])))
	a9L = m.Env.PyDict_SetItem(m, a9J, a9K, hn)
	a = m.M
	if !(0 <= a9L) {
		p = bI
		q = 0
		r = bU
		s = 837
		t = hn
		goto c
	}
	adP = *(*int32)(unsafe.Add(a, uint32(hn)))
	if 1073741823 < adP {
		goto lx
	}
	adQ = adP + -1
	*(*int32)(unsafe.Add(a, uint32(hn))) = adQ
	if adQ != 0 {
		goto lx
	}
	m.Env.X_Py_Dealloc(m, hn)
	a = m.M
lx:
	adR = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < adR {
		goto ly
	}
	adS = adR + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = adS
	if adS != 0 {
		goto ly
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
ly:
	tN = *(*int32)(unsafe.Add(a, uint32(b)+296))
	adT = *(*int32)(unsafe.Add(a, uint32(tN)))
	if 1073741823 < adT {
		goto lz
	}
	adU = adT + -1
	*(*int32)(unsafe.Add(a, uint32(tN))) = adU
	if adU != 0 {
		goto lz
	}
	m.Env.X_Py_Dealloc(m, tN)
	a = m.M
lz:
	tO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = tO
	adV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < adV {
		goto lA
	}
	adW = adV + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = adW
	if adW != 0 {
		goto lA
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
lA:
	a9M = m.G1
	a9N = *(*int32)(unsafe.Add(a, uint32(a9M)+uint32(_consts[39])))
	dn = Fn1209(m, a9N)
	a = m.M
	if dn == 0 {
		k = 0
		j = b
		l = 844
		n = tO
		o = ll
		goto b
	}
	a9O = m.G9
	if dn == a9O {
		goto lB
	}
	a9P = m.G10
	if dn == a9P {
		goto lB
	}
	a9Q = m.G5
	if dn != a9Q {
		goto wI
	}
lB:
	a9R = m.G9
	adZ = base.B2i32(dn == a9R)
wJ:
	ad0 = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < ad0 {
		goto lC
	}
	ad1 = ad0 + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = ad1
	if ad1 != 0 {
		goto lC
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
lC:
	if adZ == 0 {
		goto wK
	}
	a9S = m.G1
	a9T = *(*int32)(unsafe.Add(a, uint32(a9S)+uint32(_consts[33])))
	jC = Fn1209(m, a9T)
	a = m.M
	if jC == 0 {
		ara = tO
		goto i1
	}
	a9U = m.G1
	a9V = *(*int32)(unsafe.Add(a, uint32(a9U)+uint32(_consts[150])))
	tP = Fn1209(m, a9V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = tP
	if tP == 0 {
		goto lD
	}
	a9W = m.G49
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a9W
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tP
	jD = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if jD == 0 {
		goto lD
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ad2 = *(*int32)(unsafe.Add(a, uint32(tQ)))
	if 1073741823 < ad2 {
		goto lE
	}
	ad3 = ad2 + -1
	*(*int32)(unsafe.Add(a, uint32(tQ))) = ad3
	if ad3 != 0 {
		goto lE
	}
	m.Env.X_Py_Dealloc(m, tQ)
	a = m.M
lE:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	ad4 = Fn1210(m, jC, jD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ad4
	if ad4 != 0 {
		goto wL
	}
	aq8 = jD
wM:
	aq9 = 0
	p = aq8
	q = aq9
	r = jC
	s = 845
	t = aq9
	goto c
wI:
	adX = 0
	adY = m.Env.PyObject_IsTrue(m, dn)
	a = m.M
	if adX <= adY {
		adZ = adY
		goto wJ
	}
	n3 = 0
	n4 = dn
	n5 = 844
	n6 = adX
	goto bH
lD:
	aq8 = 0
	goto wM
lF:
	aq7 = 0
	p = ch
	q = aq7
	r = bV
	s = aq6
	t = aq7
	goto c
lG:
	u = ch
	v = 0
	w = bV
	x = lo
	y = do
	goto d
ag:
	aeB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aeB
	bat = m.G1
	bau = *(*int32)(unsafe.Add(a, uint32(bat)+uint32(_consts[14])))
	lr = Fn1209(m, bau)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = lr
	if lr != 0 {
		goto wN
	}
	ds = aeB
	dt = 858
	goto x
lH:
	m.Env.X_Py_Dealloc(m, aeA)
	a = m.M
	goto ag
wK:
	aed = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aed
	if aed != 0 {
		goto wO
	}
	ds = 0
	dt = 849
	goto x
wL:
	ad5 = *(*int32)(unsafe.Add(a, uint32(jC)))
	if 1073741823 < ad5 {
		goto lI
	}
	ad6 = ad5 + -1
	*(*int32)(unsafe.Add(a, uint32(jC))) = ad6
	if ad6 != 0 {
		goto lI
	}
	m.Env.X_Py_Dealloc(m, jC)
	a = m.M
lI:
	ad7 = *(*int32)(unsafe.Add(a, uint32(jD)))
	if 1073741823 < ad7 {
		goto lJ
	}
	ad8 = ad7 + -1
	*(*int32)(unsafe.Add(a, uint32(jD))) = ad8
	if ad8 != 0 {
		goto lJ
	}
	m.Env.X_Py_Dealloc(m, jD)
	a = m.M
lJ:
	ad9 = 0
	aea = m.G1
	a9X = *(*int32)(unsafe.Add(a, uint32(aea)+uint32(_consts[1])))
	a9Y = *(*int32)(unsafe.Add(a, uint32(aea)+uint32(_consts[119])))
	a9Z = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a90 = m.Env.PyDict_SetItem(m, a9X, a9Y, a9Z)
	a = m.M
	if a90 < ad9 {
		ara = ad9
		goto i1
	}
	tR = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aeb = *(*int32)(unsafe.Add(a, uint32(tR)))
	if 1073741823 < aeb {
		goto ag
	}
	aec = aeb + -1
	*(*int32)(unsafe.Add(a, uint32(tR))) = aec
	if aec == 0 {
		aeA = tR
		goto lH
	}
	goto ag
wO:
	a91 = m.G1
	a92 = *(*int32)(unsafe.Add(a, uint32(a91)+uint32(_consts[311])))
	ch = Fn1209(m, a92)
	a = m.M
	if ch == 0 {
		aP = 849
		aQ = 1
		goto j
	}
	aee = 0
	tS = m.G1
	a93 = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[4])))
	aef = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[119])))
	a94 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	a95 = *(*int32)(unsafe.Add(a, uint32(tS)+uint32(_consts[156])))
	bV = Fn1215(m, ch, a93, aef, aef, a94, a95, aee)
	a = m.M
	if bV == 0 {
		bX = ch
		bY = 849
		bZ = aee
		goto q
	}
	lo = 850
	do = m.Env.PyDict_New(m)
	a = m.M
	if do == 0 {
		aq6 = lo
		goto lF
	}
	aeg = m.G1
	a96 = *(*int32)(unsafe.Add(a, uint32(aeg)+uint32(_consts[173])))
	a97 = *(*int32)(unsafe.Add(a, uint32(aeg)+uint32(_consts[167])))
	a98 = m.Env.PyDict_SetItem(m, do, a96, a97)
	a = m.M
	if !(0 <= a98) {
		p = ch
		q = 0
		r = bV
		s = lo
		t = do
		goto c
	}
	aeh = m.G1
	a99 = *(*int32)(unsafe.Add(a, uint32(aeh)+uint32(_consts[154])))
	baa = *(*int32)(unsafe.Add(a, uint32(aeh)+uint32(_consts[174])))
	bab = m.Env.PyDict_SetItem(m, do, a99, baa)
	a = m.M
	if bab < 0 {
		goto lG
	}
	lp = m.G1
	bac = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[318])))
	aei = 0
	bad = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[156])))
	bae = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[1])))
	baf = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[319])))
	fq = Fn1212(m, lp+692500, 2, bac, aei, bad, bae, baf)
	a = m.M
	if fq == aei {
		goto lG
	}
	bag = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fq)+76)) = do
	lq = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < lq {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = lq + 1
	if lq == 1073741823 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = lq
	if lq != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
b5:
	ho = Fn1218(m, fq)
	a = m.M
	if ho == 0 {
		fY = ch
		fZ = fq
		f0 = bV
		f1 = lo
		f2 = 0
		goto E
	}
	aej = *(*int32)(unsafe.Add(a, uint32(fq)))
	if 1073741823 < aej {
		goto lK
	}
	aek = aej + -1
	*(*int32)(unsafe.Add(a, uint32(fq))) = aek
	if aek != 0 {
		goto lK
	}
	m.Env.X_Py_Dealloc(m, fq)
	a = m.M
lK:
	bah = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	bai = m.G11
	baj = m.G1
	ael = *(*int32)(unsafe.Add(a, uint32(baj)+uint32(_consts[177])))
	if bah != bai {
		goto wP
	}
	bak = m.Env.PyDict_SetItem(m, bV, ael, ho)
	a = m.M
	aem = bak
wQ:
	if 0 <= aem {
		goto wR
	}
	u = ch
	v = 0
	w = bV
	x = lo
	y = ho
	goto d
wP:
	bal = m.Env.PyObject_SetItem(m, bV, ael, ho)
	a = m.M
	aem = bal
	goto wQ
wR:
	aen = *(*int32)(unsafe.Add(a, uint32(ho)))
	if 1073741823 < aen {
		goto lL
	}
	aeo = aen + -1
	*(*int32)(unsafe.Add(a, uint32(ho))) = aeo
	if aeo != 0 {
		goto lL
	}
	m.Env.X_Py_Dealloc(m, ho)
	a = m.M
lL:
	aep = 849
	aeq = m.G1
	bam = *(*int32)(unsafe.Add(a, uint32(aeq)+uint32(_consts[119])))
	ban = *(*int32)(unsafe.Add(a, uint32(aeq)+uint32(_consts[4])))
	bao = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hp = Fn1217(m, ch, bam, ban, bV, bao, 1)
	a = m.M
	if hp == 0 {
		aq6 = aep
		goto lF
	}
	bap = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hp)
	a = m.M
	aer = m.G1
	baq = *(*int32)(unsafe.Add(a, uint32(aer)+uint32(_consts[1])))
	bar = *(*int32)(unsafe.Add(a, uint32(aer)+uint32(_consts[119])))
	bas = m.Env.PyDict_SetItem(m, baq, bar, hp)
	a = m.M
	if !(0 <= bas) {
		u = ch
		v = 0
		w = bV
		x = aep
		y = hp
		goto d
	}
	aes = *(*int32)(unsafe.Add(a, uint32(hp)))
	if 1073741823 < aes {
		goto lM
	}
	aet = aes + -1
	*(*int32)(unsafe.Add(a, uint32(hp))) = aet
	if aet != 0 {
		goto lM
	}
	m.Env.X_Py_Dealloc(m, hp)
	a = m.M
lM:
	aeu = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aeu {
		goto lN
	}
	aev = aeu + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = aev
	if aev != 0 {
		goto lN
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
lN:
	aew = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aew {
		goto lO
	}
	aex = aew + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = aex
	if aex != 0 {
		goto lO
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
lO:
	tT = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aey = *(*int32)(unsafe.Add(a, uint32(tT)))
	if 1073741823 < aey {
		goto ag
	}
	aez = aey + -1
	*(*int32)(unsafe.Add(a, uint32(tT))) = aez
	if aez != 0 {
		goto ag
	}
	aeA = tT
	goto lH
wN:
	bav = m.G1
	aeC = *(*int32)(unsafe.Add(a, uint32(bav)+uint32(_consts[320])))
	baw = *(*int32)(unsafe.Add(a, uint32(lr)+4))
	aeD = *(*int32)(unsafe.Add(a, uint32(baw)+72))
	if aeD == 0 {
		goto wS
	}
	bax = m.T0[aeD].(func(*base.Module, int32, int32) int32)(m, lr, aeC)
	a = m.M
	hq = bax
wT:
	if hq != 0 {
		goto wU
	}
	aP = 858
	aQ = 1
	goto j
wS:
	bay = m.Env.PyObject_GetAttr(m, lr, aeC)
	a = m.M
	hq = bay
	goto wT
wU:
	tU = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aeE = *(*int32)(unsafe.Add(a, uint32(tU)))
	if 1073741823 < aeE {
		goto lP
	}
	aeF = aeE + -1
	*(*int32)(unsafe.Add(a, uint32(tU))) = aeF
	if aeF != 0 {
		goto lP
	}
	m.Env.X_Py_Dealloc(m, tU)
	a = m.M
lP:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hq
	aeG = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aeG
	if aeG == 0 {
		aeH = 0
		aC = aeH
		aD = aeH
		aE = hq
		aF = 858
		goto i
	}
	aeI = *(*int32)(unsafe.Add(a, uint32(hq)))
	if 1073741823 < aeI {
		goto lQ
	}
	aeJ = aeI + -1
	*(*int32)(unsafe.Add(a, uint32(hq))) = aeJ
	if aeJ != 0 {
		goto lQ
	}
	m.Env.X_Py_Dealloc(m, hq)
	a = m.M
lQ:
	hr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aeK = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < aeK {
		goto wV
	}
	*(*int32)(unsafe.Add(a, uint32(hr))) = aeK + 1
wV:
	aA = Fn1213(m, hr)
	a = m.M
	if aA == 0 {
		aeL = 0
		aC = aeL
		aD = aeL
		aE = hr
		aF = 858
		goto i
	}
	aeM = *(*int32)(unsafe.Add(a, uint32(hr)))
	if 1073741823 < aeM {
		goto lR
	}
	aeN = aeM + -1
	*(*int32)(unsafe.Add(a, uint32(hr))) = aeN
	if aeN != 0 {
		goto lR
	}
	m.Env.X_Py_Dealloc(m, hr)
	a = m.M
lR:
	aG = Fn1214(m, 0, aA)
	a = m.M
	if aG != 0 {
		goto wW
	}
	aq4 = 0
wX:
	aq5 = 0
	u = aq4
	v = aq5
	w = aA
	x = 858
	y = aq5
	goto d
wW:
	tV = m.G1
	aeO = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[121])))
	baz = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[156])))
	baA = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[321])))
	ab = Fn1215(m, aG, aA, aeO, aeO, 0, baz, baA)
	a = m.M
	if ab == 0 {
		aq4 = aG
		goto wX
	}
	tW = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if aA == tW {
		nJ = tW
		goto wY
	}
	baB = m.G1
	baC = m.Env.PyDict_SetItemString(m, ab, baB+84701, tW)
	a = m.M
	if baC < 0 {
		goto lS
	}
	baD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	nJ = baD
wY:
	aeP = *(*int32)(unsafe.Add(a, uint32(nJ)))
	if 1073741823 < aeP {
		goto lT
	}
	aeQ = aeP + -1
	*(*int32)(unsafe.Add(a, uint32(nJ))) = aeQ
	if aeQ != 0 {
		goto lT
	}
	m.Env.X_Py_Dealloc(m, nJ)
	a = m.M
lT:
	aeR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aeR
	tX = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = tX
	if tX == aeR {
		goto aD
	}
	aeS = m.G1
	baE = *(*int32)(unsafe.Add(a, uint32(aeS)+uint32(_consts[322])))
	baF = *(*int32)(unsafe.Add(a, uint32(aeS)+uint32(_consts[40])))
	baG = m.Env.PyDict_SetItem(m, tX, baE, baF)
	a = m.M
	if baG < 0 {
		goto aD
	}
	aeT = m.G1
	baH = *(*int32)(unsafe.Add(a, uint32(b)+296))
	baI = *(*int32)(unsafe.Add(a, uint32(aeT)+uint32(_consts[154])))
	baJ = *(*int32)(unsafe.Add(a, uint32(aeT)+uint32(_consts[183])))
	baK = m.Env.PyDict_SetItem(m, baH, baI, baJ)
	a = m.M
	if baK < 0 {
		goto aD
	}
	ls = m.G1
	tY = 0
	baL = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[323])))
	baM = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[156])))
	baN = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[1])))
	baO = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[324])))
	d2 = Fn1212(m, ls+692516, tY, baL, tY, baM, baN, baO)
	a = m.M
	if d2 == tY {
		goto aD
	}
	baP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d2)
	a = m.M
	tZ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(d2)+76)) = tZ
	aeU = *(*int32)(unsafe.Add(a, uint32(tZ)))
	if 1073741823 < aeU {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(tZ))) = aeU + 1
	t0 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	aeV = *(*int32)(unsafe.Add(a, uint32(t0)))
	if 1073741823 < aeV {
		goto b6
	}
	aeW = aeV + -1
	*(*int32)(unsafe.Add(a, uint32(t0))) = aeW
	if aeW != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, t0)
	a = m.M
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	baQ = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	baR = m.G11
	baS = m.G1
	aeX = *(*int32)(unsafe.Add(a, uint32(baS)+uint32(_consts[325])))
	if baQ != baR {
		goto wZ
	}
	baT = m.Env.PyDict_SetItem(m, ab, aeX, d2)
	a = m.M
	aeY = baT
w0:
	if 0 <= aeY {
		goto w1
	}
	aeZ = 0
	d = aG
	e = aeZ
	f = aeZ
	g = d2
	c = aA
	h = 869
	i = ab
	goto a
lS:
	u = aG
	v = 0
	w = aA
	x = 858
	y = ab
	goto d
aD:
	u = aG
	v = 0
	w = aA
	x = 869
	y = ab
	goto d
wZ:
	baU = m.Env.PyObject_SetItem(m, ab, aeX, d2)
	a = m.M
	aeY = baU
	goto w0
w1:
	ae0 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < ae0 {
		goto lU
	}
	ae1 = ae0 + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = ae1
	if ae1 != 0 {
		goto lU
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
lU:
	t1 = 872
	fr = m.Env.PyDict_New(m)
	a = m.M
	if fr == 0 {
		fY = aG
		fZ = 0
		f0 = aA
		f1 = t1
		f2 = ab
		goto E
	}
	ae2 = m.G1
	baV = *(*int32)(unsafe.Add(a, uint32(ae2)+uint32(_consts[154])))
	baW = *(*int32)(unsafe.Add(a, uint32(ae2)+uint32(_consts[164])))
	baX = m.Env.PyDict_SetItem(m, fr, baV, baW)
	a = m.M
	if baX < 0 {
		goto lV
	}
	lt = m.G1
	t2 = 0
	baY = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[326])))
	baZ = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[156])))
	ba0 = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[1])))
	ba1 = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[327])))
	t3 = Fn1212(m, lt+692532, t2, baY, t2, baZ, ba0, ba1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t3
	if t3 == t2 {
		goto lV
	}
	ba2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, t3)
	a = m.M
	ba3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(ba3)+76)) = fr
	lu = *(*int32)(unsafe.Add(a, uint32(fr)))
	if 1073741823 < lu {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = lu + 1
	if lu == 1073741823 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(fr))) = lu
	if lu != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, fr)
	a = m.M
b7:
	ba4 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	ba5 = m.G11
	ba6 = m.G1
	ae3 = *(*int32)(unsafe.Add(a, uint32(ba6)+uint32(_consts[328])))
	ae4 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if ba4 != ba5 {
		goto w2
	}
	ba7 = m.Env.PyDict_SetItem(m, ab, ae3, ae4)
	a = m.M
	ae5 = ba7
w3:
	if 0 <= ae5 {
		goto w4
	}
	u = aG
	v = 0
	w = aA
	x = t1
	y = ab
	goto d
lV:
	aq3 = 0
	d = aG
	e = aq3
	f = aq3
	g = fr
	c = aA
	h = t1
	i = ab
	goto a
w2:
	ba8 = m.Env.PyObject_SetItem(m, ab, ae3, ae4)
	a = m.M
	ae5 = ba8
	goto w3
w4:
	t4 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ae6 = *(*int32)(unsafe.Add(a, uint32(t4)))
	if 1073741823 < ae6 {
		goto lW
	}
	ae7 = ae6 + -1
	*(*int32)(unsafe.Add(a, uint32(t4))) = ae7
	if ae7 != 0 {
		goto lW
	}
	m.Env.X_Py_Dealloc(m, t4)
	a = m.M
lW:
	ae8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ae8
	t5 = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = t5
	if t5 == ae8 {
		goto b8
	}
	ae9 = m.G1
	ba9 = *(*int32)(unsafe.Add(a, uint32(ae9)+uint32(_consts[154])))
	bba = *(*int32)(unsafe.Add(a, uint32(ae9)+uint32(_consts[329])))
	bbb = m.Env.PyDict_SetItem(m, t5, ba9, bba)
	a = m.M
	if bbb < 0 {
		goto b8
	}
	lv = m.G1
	t6 = 0
	bbc = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[330])))
	bbd = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[156])))
	bbe = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[1])))
	bbf = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[331])))
	d3 = Fn1212(m, lv+692548, t6, bbc, t6, bbd, bbe, bbf)
	a = m.M
	if d3 == t6 {
		goto b8
	}
	bbg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d3)
	a = m.M
	t7 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(d3)+76)) = t7
	afa = *(*int32)(unsafe.Add(a, uint32(t7)))
	if 1073741823 < afa {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(t7))) = afa + 1
	t8 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	afb = *(*int32)(unsafe.Add(a, uint32(t8)))
	if 1073741823 < afb {
		goto b9
	}
	afc = afb + -1
	*(*int32)(unsafe.Add(a, uint32(t8))) = afc
	if afc != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, t8)
	a = m.M
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	bbh = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bbi = m.G11
	bbj = m.G1
	afd = *(*int32)(unsafe.Add(a, uint32(bbj)+uint32(_consts[332])))
	if bbh != bbi {
		goto w5
	}
	bbk = m.Env.PyDict_SetItem(m, ab, afd, d3)
	a = m.M
	afe = bbk
w6:
	if 0 <= afe {
		goto w7
	}
	aff = 0
	d = aG
	e = aff
	f = aff
	g = d3
	c = aA
	h = 875
	i = ab
	goto a
b8:
	u = aG
	v = 0
	w = aA
	x = 875
	y = ab
	goto d
w5:
	bbl = m.Env.PyObject_SetItem(m, ab, afd, d3)
	a = m.M
	afe = bbl
	goto w6
w7:
	afg = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < afg {
		goto lX
	}
	afh = afg + -1
	*(*int32)(unsafe.Add(a, uint32(d3))) = afh
	if afh != 0 {
		goto lX
	}
	m.Env.X_Py_Dealloc(m, d3)
	a = m.M
lX:
	afi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = afi
	bbm = m.G1
	bbn = *(*int32)(unsafe.Add(a, uint32(bbm)+uint32(_consts[14])))
	fs = Fn1209(m, bbn)
	a = m.M
	if fs == afi {
		goto ca
	}
	bbo = m.G1
	afj = *(*int32)(unsafe.Add(a, uint32(bbo)+uint32(_consts[333])))
	bbp = *(*int32)(unsafe.Add(a, uint32(fs)+4))
	afk = *(*int32)(unsafe.Add(a, uint32(bbp)+72))
	if afk == 0 {
		goto w8
	}
	bbq = m.T0[afk].(func(*base.Module, int32, int32) int32)(m, fs, afj)
	a = m.M
	t9 = bbq
w9:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = t9
	if t9 != 0 {
		goto xa
	}
	u = aG
	v = fs
	w = aA
	x = 878
	y = ab
	goto d
ca:
	u = aG
	v = 0
	w = aA
	x = 878
	y = ab
	goto d
w8:
	bbr = m.Env.PyObject_GetAttr(m, fs, afj)
	a = m.M
	t9 = bbr
	goto w9
xa:
	afl = *(*int32)(unsafe.Add(a, uint32(fs)))
	if 1073741823 < afl {
		goto lY
	}
	afm = afl + -1
	*(*int32)(unsafe.Add(a, uint32(fs))) = afm
	if afm != 0 {
		goto lY
	}
	m.Env.X_Py_Dealloc(m, fs)
	a = m.M
lY:
	ft = m.Env.PyDict_New(m)
	a = m.M
	if ft == 0 {
		goto ca
	}
	afn = m.G1
	bbs = *(*int32)(unsafe.Add(a, uint32(afn)+uint32(_consts[154])))
	bbt = *(*int32)(unsafe.Add(a, uint32(afn)+uint32(_consts[40])))
	bbu = m.Env.PyDict_SetItem(m, ft, bbs, bbt)
	a = m.M
	if bbu < 0 {
		goto lZ
	}
	lw = m.G1
	ua = 0
	bbv = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[334])))
	bbw = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[156])))
	bbx = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[1])))
	bby = *(*int32)(unsafe.Add(a, uint32(lw)+uint32(_consts[335])))
	hs = Fn1212(m, lw+692564, ua, bbv, ua, bbw, bbx, bby)
	a = m.M
	if hs == ua {
		goto lZ
	}
	bbz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hs)+76)) = ft
	lx = *(*int32)(unsafe.Add(a, uint32(ft)))
	if 1073741823 < lx {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = lx + 1
	if lx == 1073741823 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = lx
	if lx != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, ft)
	a = m.M
cb:
	bbA = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bbA
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hs
	bbB = *(*int32)(unsafe.Add(a, uint32(b)+292))
	afo = 0
	ht = Fn1211(m, bbB, b+68, -2147483647, afo)
	a = m.M
	bbC = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn1174(m, bbC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = afo
	afp = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < afp {
		goto l0
	}
	afq = afp + -1
	*(*int32)(unsafe.Add(a, uint32(hs))) = afq
	if afq != 0 {
		goto l0
	}
	m.Env.X_Py_Dealloc(m, hs)
	a = m.M
l0:
	ub = *(*int32)(unsafe.Add(a, uint32(b)+292))
	afr = *(*int32)(unsafe.Add(a, uint32(ub)))
	if 1073741823 < afr {
		goto l1
	}
	afs = afr + -1
	*(*int32)(unsafe.Add(a, uint32(ub))) = afs
	if afs != 0 {
		goto l1
	}
	m.Env.X_Py_Dealloc(m, ub)
	a = m.M
l1:
	aft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aft
	if ht == aft {
		goto ca
	}
	bbD = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bbE = m.G11
	bbF = m.G1
	afu = *(*int32)(unsafe.Add(a, uint32(bbF)+uint32(_consts[336])))
	if bbD != bbE {
		goto xb
	}
	bbG = m.Env.PyDict_SetItem(m, ab, afu, ht)
	a = m.M
	afv = bbG
xc:
	if 0 <= afv {
		goto xd
	}
	afw = 0
	d = aG
	e = afw
	f = afw
	g = ht
	c = aA
	h = 878
	i = ab
	goto a
lZ:
	u = aG
	v = ft
	w = aA
	x = 878
	y = ab
	goto d
xb:
	bbH = m.Env.PyObject_SetItem(m, ab, afu, ht)
	a = m.M
	afv = bbH
	goto xc
xd:
	afx = *(*int32)(unsafe.Add(a, uint32(ht)))
	if 1073741823 < afx {
		goto l2
	}
	afy = afx + -1
	*(*int32)(unsafe.Add(a, uint32(ht))) = afy
	if afy != 0 {
		goto l2
	}
	m.Env.X_Py_Dealloc(m, ht)
	a = m.M
l2:
	bbI = m.G1
	bbJ = *(*int32)(unsafe.Add(a, uint32(bbI)+uint32(_consts[121])))
	uc = 0
	hu = Fn1217(m, aG, bbJ, aA, ab, uc, uc)
	a = m.M
	if hu == uc {
		goto lS
	}
	bbK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hu)
	a = m.M
	afz = m.G1
	bbL = *(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[1])))
	bbM = *(*int32)(unsafe.Add(a, uint32(afz)+uint32(_consts[121])))
	bbN = m.Env.PyDict_SetItem(m, bbL, bbM, hu)
	a = m.M
	if !(0 <= bbN) {
		afA = 0
		d = aG
		e = afA
		f = afA
		g = hu
		c = aA
		h = 858
		i = ab
		goto a
	}
	afB = *(*int32)(unsafe.Add(a, uint32(hu)))
	if 1073741823 < afB {
		goto l3
	}
	afC = afB + -1
	*(*int32)(unsafe.Add(a, uint32(hu))) = afC
	if afC != 0 {
		goto l3
	}
	m.Env.X_Py_Dealloc(m, hu)
	a = m.M
l3:
	afD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < afD {
		goto l4
	}
	afE = afD + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = afE
	if afE != 0 {
		goto l4
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l4:
	afF = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < afF {
		goto l5
	}
	afG = afF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = afG
	if afG != 0 {
		goto l5
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
l5:
	afH = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < afH {
		goto l6
	}
	afI = afH + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = afI
	if afI != 0 {
		goto l6
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
l6:
	bbO = m.G1
	bbP = *(*int32)(unsafe.Add(a, uint32(bbO)+uint32(_consts[121])))
	jE = Fn1209(m, bbP)
	a = m.M
	if jE == 0 {
		aP = 883
		aQ = 1
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jE
	aZ = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if aZ != 0 {
		goto xe
	}
	aq0 = 0
	aq1 = jE
xf:
	aq2 = 0
	u = aq0
	v = aq2
	w = aq1
	x = 883
	y = aq2
	goto d
xe:
	afJ = *(*int32)(unsafe.Add(a, uint32(jE)))
	if 1073741823 < afJ {
		goto l7
	}
	afK = afJ + -1
	*(*int32)(unsafe.Add(a, uint32(jE))) = afK
	if afK != 0 {
		goto l7
	}
	m.Env.X_Py_Dealloc(m, jE)
	a = m.M
l7:
	afL = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < afL {
		goto xg
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = afL + 1
xg:
	ac = Fn1213(m, aZ)
	a = m.M
	if ac == 0 {
		aq0 = aZ
		aq1 = aZ
		goto xf
	}
	afM = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < afM {
		goto l8
	}
	afN = afM + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = afN
	if afN != 0 {
		goto l8
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
l8:
	ah = Fn1214(m, 0, ac)
	a = m.M
	if ah == 0 {
		bX = aZ
		bY = 883
		bZ = ac
		goto q
	}
	jF = 883
	afO = m.G1
	afP = *(*int32)(unsafe.Add(a, uint32(afO)+uint32(_consts[122])))
	afQ = 0
	bbQ = *(*int32)(unsafe.Add(a, uint32(afO)+uint32(_consts[156])))
	A = Fn1215(m, ah, ac, afP, afP, afQ, bbQ, afQ)
	a = m.M
	if A == 0 {
		u = aZ
		v = 0
		w = ah
		x = jF
		y = ac
		goto d
	}
	if ac == aZ {
		goto xh
	}
	bbR = m.G1
	bbS = m.Env.PyDict_SetItemString(m, A, bbR+84701, aZ)
	a = m.M
	if !(0 <= bbS) {
		bv = aZ
		bw = A
		bx = ah
		by = jF
		bz = ac
		goto o
	}
xh:
	afR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < afR {
		goto l9
	}
	afS = afR + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = afS
	if afS != 0 {
		goto l9
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
l9:
	d4 = m.Env.PyDict_New(m)
	a = m.M
	if d4 == 0 {
		cJ = A
		cK = ah
		cL = jF
		cM = ac
		goto t
	}
	afT = m.G1
	bbT = *(*int32)(unsafe.Add(a, uint32(afT)+uint32(_consts[25])))
	bbU = *(*int32)(unsafe.Add(a, uint32(afT)+uint32(_consts[26])))
	bbV = m.Env.PyDict_SetItem(m, d4, bbT, bbU)
	a = m.M
	if bbV < 0 {
		goto cc
	}
	afU = m.G1
	bbW = *(*int32)(unsafe.Add(a, uint32(afU)+uint32(_consts[27])))
	bbX = *(*int32)(unsafe.Add(a, uint32(afU)+uint32(_consts[26])))
	bbY = m.Env.PyDict_SetItem(m, d4, bbW, bbX)
	a = m.M
	if bbY < 0 {
		goto cc
	}
	bbZ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bb0 = m.G11
	bb1 = m.G1
	afV = *(*int32)(unsafe.Add(a, uint32(bb1)+uint32(_consts[31])))
	if bbZ != bb0 {
		goto xi
	}
	bb2 = m.Env.PyDict_SetItem(m, A, afV, d4)
	a = m.M
	afW = bb2
xj:
	if afW < 0 {
		goto cc
	}
	afX = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < afX {
		goto ma
	}
	afY = afX + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = afY
	if afY != 0 {
		goto ma
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
ma:
	bb4 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bb5 = m.G11
	bb6 = m.G1
	afZ = *(*int32)(unsafe.Add(a, uint32(bb6)+uint32(_consts[25])))
	if bb4 != bb5 {
		goto xk
	}
	bb7 = m.G5
	bb8 = m.Env.PyDict_SetItem(m, A, afZ, bb7)
	a = m.M
	af0 = bb8
xl:
	if 0 <= af0 {
		goto xm
	}
	cJ = A
	cK = ah
	cL = 884
	cM = ac
	goto t
cc:
	bv = d4
	bw = A
	bx = ah
	by = jF
	bz = ac
	goto o
xi:
	bb3 = m.Env.PyObject_SetItem(m, A, afV, d4)
	a = m.M
	afW = bb3
	goto xj
xk:
	bb9 = m.G5
	bca = m.Env.PyObject_SetItem(m, A, afZ, bb9)
	a = m.M
	af0 = bca
	goto xl
xm:
	bcb = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bcc = m.G11
	bcd = m.G1
	af1 = *(*int32)(unsafe.Add(a, uint32(bcd)+uint32(_consts[27])))
	if bcb != bcc {
		goto xn
	}
	bce = m.G5
	bcf = m.Env.PyDict_SetItem(m, A, af1, bce)
	a = m.M
	af2 = bcf
xo:
	if 0 <= af2 {
		goto xp
	}
	cJ = A
	cK = ah
	cL = 885
	cM = ac
	goto t
xn:
	bcg = m.G5
	bch = m.Env.PyObject_SetItem(m, A, af1, bcg)
	a = m.M
	af2 = bch
	goto xo
xp:
	d5 = m.Env.PyDict_New(m)
	a = m.M
	if d5 != 0 {
		goto xq
	}
	wk = 0
mb:
	aqZ = 0
	d = wk
	e = aqZ
	f = aqZ
	g = A
	c = ah
	h = 887
	i = ac
	goto a
xq:
	af3 = m.G1
	bci = *(*int32)(unsafe.Add(a, uint32(af3)+uint32(_consts[173])))
	bcj = *(*int32)(unsafe.Add(a, uint32(af3)+uint32(_consts[167])))
	bck = m.Env.PyDict_SetItem(m, d5, bci, bcj)
	a = m.M
	if bck < 0 {
		goto cd
	}
	af4 = m.G1
	bcl = *(*int32)(unsafe.Add(a, uint32(af4)+uint32(_consts[154])))
	bcm = *(*int32)(unsafe.Add(a, uint32(af4)+uint32(_consts[174])))
	bcn = m.Env.PyDict_SetItem(m, d5, bcl, bcm)
	a = m.M
	if bcn < 0 {
		goto cd
	}
	ly = m.G1
	bco = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[337])))
	af5 = 0
	bcp = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[156])))
	bcq = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[1])))
	bcr = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[338])))
	ud = Fn1212(m, ly+692580, 2, bco, af5, bcp, bcq, bcr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ud
	if ud == af5 {
		goto cd
	}
	bcs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ud)
	a = m.M
	bct = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(bct)+76)) = d5
	lz = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < lz {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = lz + 1
	if lz == 1073741823 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = lz
	if lz != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
ce:
	bcu = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hv = Fn1218(m, bcu)
	a = m.M
	if hv != 0 {
		goto xr
	}
	ue = 0
	d = ue
	e = ue
	f = ue
	g = A
	c = ah
	h = 887
	i = ac
	goto a
cd:
	wk = d5
	goto mb
xr:
	uf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	af6 = *(*int32)(unsafe.Add(a, uint32(uf)))
	if 1073741823 < af6 {
		goto mc
	}
	af7 = af6 + -1
	*(*int32)(unsafe.Add(a, uint32(uf))) = af7
	if af7 != 0 {
		goto mc
	}
	m.Env.X_Py_Dealloc(m, uf)
	a = m.M
mc:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	bcv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bcw = m.G11
	bcx = m.G1
	af8 = *(*int32)(unsafe.Add(a, uint32(bcx)+uint32(_consts[177])))
	if bcv != bcw {
		goto xs
	}
	bcy = m.Env.PyDict_SetItem(m, A, af8, hv)
	a = m.M
	af9 = bcy
xt:
	if 0 <= af9 {
		goto xu
	}
	wk = hv
	goto mb
xs:
	bcz = m.Env.PyObject_SetItem(m, A, af8, hv)
	a = m.M
	af9 = bcz
	goto xt
xu:
	aga = *(*int32)(unsafe.Add(a, uint32(hv)))
	if 1073741823 < aga {
		goto md
	}
	agb = aga + -1
	*(*int32)(unsafe.Add(a, uint32(hv))) = agb
	if agb != 0 {
		goto md
	}
	m.Env.X_Py_Dealloc(m, hv)
	a = m.M
md:
	fu = m.Env.PyDict_New(m)
	a = m.M
	if fu == 0 {
		goto me
	}
	agc = m.G1
	bcA = *(*int32)(unsafe.Add(a, uint32(agc)+uint32(_consts[154])))
	bcB = *(*int32)(unsafe.Add(a, uint32(agc)+uint32(_consts[178])))
	bcC = m.Env.PyDict_SetItem(m, fu, bcA, bcB)
	a = m.M
	if bcC < 0 {
		goto mf
	}
	lA = m.G1
	bcD = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[339])))
	agd = 0
	bcE = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[156])))
	bcF = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[1])))
	bcG = *(*int32)(unsafe.Add(a, uint32(lA)+uint32(_consts[340])))
	ug = Fn1212(m, lA+692596, 2, bcD, agd, bcE, bcF, bcG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ug
	if ug == agd {
		goto mf
	}
	bcH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ug)
	a = m.M
	bcI = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(bcI)+76)) = fu
	lB = *(*int32)(unsafe.Add(a, uint32(fu)))
	if 1073741823 < lB {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = lB + 1
	if lB == 1073741823 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(fu))) = lB
	if lB != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, fu)
	a = m.M
cf:
	bcJ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hw = Fn1218(m, bcJ)
	a = m.M
	if hw == 0 {
		goto me
	}
	uh = *(*int32)(unsafe.Add(a, uint32(b)+292))
	age = *(*int32)(unsafe.Add(a, uint32(uh)))
	if 1073741823 < age {
		goto mg
	}
	agf = age + -1
	*(*int32)(unsafe.Add(a, uint32(uh))) = agf
	if agf != 0 {
		goto mg
	}
	m.Env.X_Py_Dealloc(m, uh)
	a = m.M
mg:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	bcK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bcL = m.G11
	bcM = m.G1
	agg = *(*int32)(unsafe.Add(a, uint32(bcM)+uint32(_consts[181])))
	if bcK != bcL {
		goto xv
	}
	bcN = m.Env.PyDict_SetItem(m, A, agg, hw)
	a = m.M
	agh = bcN
xw:
	if 0 <= agh {
		goto xx
	}
	aqX = hw
xy:
	aqY = 0
	d = aqX
	e = aqY
	f = aqY
	g = A
	c = ah
	h = 898
	i = ac
	goto a
me:
	wj = 0
	d = wj
	e = wj
	f = wj
	g = A
	c = ah
	h = 898
	i = ac
	goto a
mf:
	aqX = fu
	goto xy
xv:
	bcO = m.Env.PyObject_SetItem(m, A, agg, hw)
	a = m.M
	agh = bcO
	goto xw
xx:
	agi = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 1073741823 < agi {
		goto mh
	}
	agj = agi + -1
	*(*int32)(unsafe.Add(a, uint32(hw))) = agj
	if agj != 0 {
		goto mh
	}
	m.Env.X_Py_Dealloc(m, hw)
	a = m.M
mh:
	d6 = m.Env.PyDict_New(m)
	a = m.M
	if d6 == 0 {
		goto mi
	}
	agk = m.G1
	bcP = *(*int32)(unsafe.Add(a, uint32(agk)+uint32(_consts[182])))
	bcQ = *(*int32)(unsafe.Add(a, uint32(agk)+uint32(_consts[40])))
	bcR = m.Env.PyDict_SetItem(m, d6, bcP, bcQ)
	a = m.M
	if bcR < 0 {
		goto cg
	}
	agl = m.G1
	bcS = *(*int32)(unsafe.Add(a, uint32(agl)+uint32(_consts[154])))
	bcT = *(*int32)(unsafe.Add(a, uint32(agl)+uint32(_consts[341])))
	bcU = m.Env.PyDict_SetItem(m, d6, bcS, bcT)
	a = m.M
	if bcU < 0 {
		goto cg
	}
	lC = m.G1
	bcV = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[342])))
	agm = 0
	bcW = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[156])))
	bcX = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[1])))
	bcY = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[343])))
	ui = Fn1212(m, lC+692612, 2, bcV, agm, bcW, bcX, bcY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ui
	if ui == agm {
		goto cg
	}
	bcZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ui)
	a = m.M
	bc0 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(bc0)+76)) = d6
	lD = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < lD {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = lD + 1
	if lD == 1073741823 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(d6))) = lD
	if lD != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
ch:
	bc1 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hx = Fn1218(m, bc1)
	a = m.M
	if hx == 0 {
		goto mi
	}
	uj = *(*int32)(unsafe.Add(a, uint32(b)+292))
	agn = *(*int32)(unsafe.Add(a, uint32(uj)))
	if 1073741823 < agn {
		goto mj
	}
	ago = agn + -1
	*(*int32)(unsafe.Add(a, uint32(uj))) = ago
	if ago != 0 {
		goto mj
	}
	m.Env.X_Py_Dealloc(m, uj)
	a = m.M
mj:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	bc2 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bc3 = m.G11
	bc4 = m.G1
	agp = *(*int32)(unsafe.Add(a, uint32(bc4)+uint32(_consts[186])))
	if bc2 != bc3 {
		goto xz
	}
	bc5 = m.Env.PyDict_SetItem(m, A, agp, hx)
	a = m.M
	agq = bc5
xA:
	if 0 <= agq {
		goto xB
	}
	aqV = hx
xC:
	aqW = 0
	d = aqV
	e = aqW
	f = aqW
	g = A
	c = ah
	h = 903
	i = ac
	goto a
mi:
	wi = 0
	d = wi
	e = wi
	f = wi
	g = A
	c = ah
	h = 903
	i = ac
	goto a
cg:
	aqV = d6
	goto xC
xz:
	bc6 = m.Env.PyObject_SetItem(m, A, agp, hx)
	a = m.M
	agq = bc6
	goto xA
xB:
	agr = *(*int32)(unsafe.Add(a, uint32(hx)))
	if 1073741823 < agr {
		goto mk
	}
	ags = agr + -1
	*(*int32)(unsafe.Add(a, uint32(hx))) = ags
	if ags != 0 {
		goto mk
	}
	m.Env.X_Py_Dealloc(m, hx)
	a = m.M
mk:
	fv = m.Env.PyDict_New(m)
	a = m.M
	if fv == 0 {
		uk = 0
		d = uk
		e = uk
		f = uk
		g = A
		c = ah
		h = 910
		i = ac
		goto a
	}
	agt = m.G1
	bc7 = *(*int32)(unsafe.Add(a, uint32(agt)+uint32(_consts[182])))
	bc8 = *(*int32)(unsafe.Add(a, uint32(agt)+uint32(_consts[164])))
	bc9 = m.Env.PyDict_SetItem(m, fv, bc7, bc8)
	a = m.M
	if bc9 < 0 {
		goto ml
	}
	lE = m.G1
	ul = 0
	bda = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[344])))
	bdb = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[156])))
	bdc = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[1])))
	bdd = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[345])))
	um = Fn1212(m, lE+692628, ul, bda, ul, bdb, bdc, bdd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = um
	if um == ul {
		goto ml
	}
	bde = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, um)
	a = m.M
	bdf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(bdf)+76)) = fv
	lF = *(*int32)(unsafe.Add(a, uint32(fv)))
	if 1073741823 < lF {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = lF + 1
	if lF == 1073741823 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(fv))) = lF
	if lF != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, fv)
	a = m.M
ci:
	bdg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bdh = m.G11
	bdi = m.G1
	agu = *(*int32)(unsafe.Add(a, uint32(bdi)+uint32(_consts[346])))
	agv = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bdg != bdh {
		goto xD
	}
	bdj = m.Env.PyDict_SetItem(m, A, agu, agv)
	a = m.M
	agw = bdj
xE:
	if 0 <= agw {
		goto xF
	}
	aqT = 0
xG:
	aqU = 0
	d = aqT
	e = aqU
	f = aqU
	g = A
	c = ah
	h = 910
	i = ac
	goto a
ml:
	aqT = fv
	goto xG
xD:
	bdk = m.Env.PyObject_SetItem(m, A, agu, agv)
	a = m.M
	agw = bdk
	goto xE
xF:
	un = *(*int32)(unsafe.Add(a, uint32(b)+292))
	agx = *(*int32)(unsafe.Add(a, uint32(un)))
	if 1073741823 < agx {
		goto mm
	}
	agy = agx + -1
	*(*int32)(unsafe.Add(a, uint32(un))) = agy
	if agy != 0 {
		goto mm
	}
	m.Env.X_Py_Dealloc(m, un)
	a = m.M
mm:
	agz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = agz
	uo = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = uo
	if uo == agz {
		goto cj
	}
	agA = m.G1
	bdl = *(*int32)(unsafe.Add(a, uint32(agA)+uint32(_consts[154])))
	bdm = *(*int32)(unsafe.Add(a, uint32(agA)+uint32(_consts[164])))
	bdn = m.Env.PyDict_SetItem(m, uo, bdl, bdm)
	a = m.M
	if bdn < 0 {
		goto cj
	}
	lG = m.G1
	up = 0
	bdo = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[347])))
	bdp = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[156])))
	bdq = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[1])))
	bdr = *(*int32)(unsafe.Add(a, uint32(lG)+uint32(_consts[348])))
	d7 = Fn1212(m, lG+692644, up, bdo, up, bdp, bdq, bdr)
	a = m.M
	if d7 == up {
		goto cj
	}
	bds = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d7)
	a = m.M
	uq = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(d7)+76)) = uq
	agB = *(*int32)(unsafe.Add(a, uint32(uq)))
	if 1073741823 < agB {
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(uq))) = agB + 1
	ur = *(*int32)(unsafe.Add(a, uint32(b)+292))
	agC = *(*int32)(unsafe.Add(a, uint32(ur)))
	if 1073741823 < agC {
		goto ck
	}
	agD = agC + -1
	*(*int32)(unsafe.Add(a, uint32(ur))) = agD
	if agD != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, ur)
	a = m.M
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	bdt = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bdu = m.G11
	bdv = m.G1
	agE = *(*int32)(unsafe.Add(a, uint32(bdv)+uint32(_consts[349])))
	if bdt != bdu {
		goto xH
	}
	bdw = m.Env.PyDict_SetItem(m, A, agE, d7)
	a = m.M
	agF = bdw
xI:
	if 0 <= agF {
		goto xJ
	}
	aqR = d7
xK:
	aqS = 0
	d = aqR
	e = aqS
	f = aqS
	g = A
	c = ah
	h = 913
	i = ac
	goto a
cj:
	aqR = 0
	goto xK
xH:
	bdx = m.Env.PyObject_SetItem(m, A, agE, d7)
	a = m.M
	agF = bdx
	goto xI
xJ:
	agG = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < agG {
		goto mn
	}
	agH = agG + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = agH
	if agH != 0 {
		goto mn
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
mn:
	fw = m.Env.PyDict_New(m)
	a = m.M
	if fw == 0 {
		us = 0
		d = us
		e = us
		f = us
		g = A
		c = ah
		h = 916
		i = ac
		goto a
	}
	agI = m.G1
	bdy = *(*int32)(unsafe.Add(a, uint32(agI)+uint32(_consts[154])))
	bdz = *(*int32)(unsafe.Add(a, uint32(agI)+uint32(_consts[329])))
	bdA = m.Env.PyDict_SetItem(m, fw, bdy, bdz)
	a = m.M
	if bdA < 0 {
		goto mo
	}
	lH = m.G1
	ut = 0
	bdB = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[350])))
	bdC = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[156])))
	bdD = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[1])))
	bdE = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[351])))
	uu = Fn1212(m, lH+692660, ut, bdB, ut, bdC, bdD, bdE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = uu
	if uu == ut {
		goto mo
	}
	bdF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uu)
	a = m.M
	bdG = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(bdG)+76)) = fw
	lI = *(*int32)(unsafe.Add(a, uint32(fw)))
	if 1073741823 < lI {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = lI + 1
	if lI == 1073741823 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = lI
	if lI != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, fw)
	a = m.M
cl:
	bdH = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bdI = m.G11
	bdJ = m.G1
	agJ = *(*int32)(unsafe.Add(a, uint32(bdJ)+uint32(_consts[352])))
	agK = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bdH != bdI {
		goto xL
	}
	bdK = m.Env.PyDict_SetItem(m, A, agJ, agK)
	a = m.M
	agL = bdK
xM:
	if 0 <= agL {
		goto xN
	}
	aqP = 0
xO:
	aqQ = 0
	d = aqP
	e = aqQ
	f = aqQ
	g = A
	c = ah
	h = 916
	i = ac
	goto a
mo:
	aqP = fw
	goto xO
xL:
	bdL = m.Env.PyObject_SetItem(m, A, agJ, agK)
	a = m.M
	agL = bdL
	goto xM
xN:
	uv = *(*int32)(unsafe.Add(a, uint32(b)+292))
	agM = *(*int32)(unsafe.Add(a, uint32(uv)))
	if 1073741823 < agM {
		goto mp
	}
	agN = agM + -1
	*(*int32)(unsafe.Add(a, uint32(uv))) = agN
	if agN != 0 {
		goto mp
	}
	m.Env.X_Py_Dealloc(m, uv)
	a = m.M
mp:
	agO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = agO
	uw = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = uw
	if uw == agO {
		goto cm
	}
	agP = m.G1
	bdM = *(*int32)(unsafe.Add(a, uint32(agP)+uint32(_consts[154])))
	bdN = *(*int32)(unsafe.Add(a, uint32(agP)+uint32(_consts[164])))
	bdO = m.Env.PyDict_SetItem(m, uw, bdM, bdN)
	a = m.M
	if bdO < 0 {
		goto cm
	}
	lJ = m.G1
	ux = 0
	bdP = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[353])))
	bdQ = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[156])))
	bdR = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[1])))
	bdS = *(*int32)(unsafe.Add(a, uint32(lJ)+uint32(_consts[354])))
	d8 = Fn1212(m, lJ+692676, ux, bdP, ux, bdQ, bdR, bdS)
	a = m.M
	if d8 == ux {
		goto cm
	}
	bdT = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, d8)
	a = m.M
	uy = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(d8)+76)) = uy
	agQ = *(*int32)(unsafe.Add(a, uint32(uy)))
	if 1073741823 < agQ {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(uy))) = agQ + 1
	uz = *(*int32)(unsafe.Add(a, uint32(b)+292))
	agR = *(*int32)(unsafe.Add(a, uint32(uz)))
	if 1073741823 < agR {
		goto cn
	}
	agS = agR + -1
	*(*int32)(unsafe.Add(a, uint32(uz))) = agS
	if agS != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, uz)
	a = m.M
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	bdU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bdV = m.G11
	bdW = m.G1
	agT = *(*int32)(unsafe.Add(a, uint32(bdW)+uint32(_consts[355])))
	if bdU != bdV {
		goto xP
	}
	bdX = m.Env.PyDict_SetItem(m, A, agT, d8)
	a = m.M
	agU = bdX
xQ:
	if 0 <= agU {
		goto xR
	}
	aqN = d8
xS:
	aqO = 0
	d = aqN
	e = aqO
	f = aqO
	g = A
	c = ah
	h = 919
	i = ac
	goto a
cm:
	aqN = 0
	goto xS
xP:
	bdY = m.Env.PyObject_SetItem(m, A, agT, d8)
	a = m.M
	agU = bdY
	goto xQ
xR:
	agV = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < agV {
		goto mq
	}
	agW = agV + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = agW
	if agW != 0 {
		goto mq
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
mq:
	fx = m.Env.PyDict_New(m)
	a = m.M
	if fx == 0 {
		uA = 0
		d = uA
		e = uA
		f = uA
		g = A
		c = ah
		h = 923
		i = ac
		goto a
	}
	agX = m.G1
	bdZ = *(*int32)(unsafe.Add(a, uint32(agX)+uint32(_consts[154])))
	bd0 = *(*int32)(unsafe.Add(a, uint32(agX)+uint32(_consts[164])))
	bd1 = m.Env.PyDict_SetItem(m, fx, bdZ, bd0)
	a = m.M
	if bd1 < 0 {
		goto mr
	}
	lK = m.G1
	uB = 0
	bd2 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[356])))
	bd3 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[156])))
	bd4 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[1])))
	bd5 = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[357])))
	uC = Fn1212(m, lK+692692, uB, bd2, uB, bd3, bd4, bd5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = uC
	if uC == uB {
		goto mr
	}
	bd6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uC)
	a = m.M
	bd7 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(bd7)+76)) = fx
	lL = *(*int32)(unsafe.Add(a, uint32(fx)))
	if 1073741823 < lL {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = lL + 1
	if lL == 1073741823 {
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(fx))) = lL
	if lL != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, fx)
	a = m.M
co:
	bd8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bd9 = m.G11
	bea = m.G1
	agY = *(*int32)(unsafe.Add(a, uint32(bea)+uint32(_consts[336])))
	agZ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bd8 != bd9 {
		goto xT
	}
	beb = m.Env.PyDict_SetItem(m, A, agY, agZ)
	a = m.M
	ag0 = beb
xU:
	if 0 <= ag0 {
		goto xV
	}
	aqL = 0
xW:
	aqM = 0
	d = aqL
	e = aqM
	f = aqM
	g = A
	c = ah
	h = 923
	i = ac
	goto a
mr:
	aqL = fx
	goto xW
xT:
	bec = m.Env.PyObject_SetItem(m, A, agY, agZ)
	a = m.M
	ag0 = bec
	goto xU
xV:
	uD = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ag1 = *(*int32)(unsafe.Add(a, uint32(uD)))
	if 1073741823 < ag1 {
		goto ms
	}
	ag2 = ag1 + -1
	*(*int32)(unsafe.Add(a, uint32(uD))) = ag2
	if ag2 != 0 {
		goto ms
	}
	m.Env.X_Py_Dealloc(m, uD)
	a = m.M
ms:
	nK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = nK
	bed = m.G1
	bee = *(*int32)(unsafe.Add(a, uint32(bed)+uint32(_consts[122])))
	uE = Fn1217(m, ah, bee, ac, A, nK, nK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = uE
	if uE == nK {
		nZ = A
		n0 = ah
		n1 = jF
		n2 = ac
		goto aE
	}
	bef = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, uE)
	a = m.M
	ag3 = m.G1
	beg = *(*int32)(unsafe.Add(a, uint32(ag3)+uint32(_consts[1])))
	beh = *(*int32)(unsafe.Add(a, uint32(ag3)+uint32(_consts[122])))
	bei = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bej = m.Env.PyDict_SetItem(m, beg, beh, bei)
	a = m.M
	if bej < 0 {
		nZ = A
		n0 = ah
		n1 = jF
		n2 = ac
		goto aE
	}
	uF = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ag4 = *(*int32)(unsafe.Add(a, uint32(uF)))
	if 1073741823 < ag4 {
		goto mt
	}
	ag5 = ag4 + -1
	*(*int32)(unsafe.Add(a, uint32(uF))) = ag5
	if ag5 != 0 {
		goto mt
	}
	m.Env.X_Py_Dealloc(m, uF)
	a = m.M
mt:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	ag6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ag6 {
		goto mu
	}
	ag7 = ag6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ag7
	if ag7 != 0 {
		goto mu
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
mu:
	ag8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ag8 {
		goto mv
	}
	ag9 = ag8 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag9
	if ag9 != 0 {
		goto mv
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
mv:
	aha = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aha {
		goto mw
	}
	ahb = aha + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ahb
	if ahb != 0 {
		goto mw
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
mw:
	bek = m.G1
	bel = *(*int32)(unsafe.Add(a, uint32(bek)+uint32(_consts[121])))
	jG = Fn1209(m, bel)
	a = m.M
	if jG != 0 {
		goto xX
	}
	aP = 927
	aQ = 1
	goto j
aE:
	bv = 0
	bw = nZ
	bx = n0
	by = n1
	bz = n2
	goto o
xX:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jG
	a0 = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if a0 == 0 {
		c2 = 927
		c3 = jG
		c4 = 0
		goto u
	}
	ahc = *(*int32)(unsafe.Add(a, uint32(jG)))
	if 1073741823 < ahc {
		goto mx
	}
	ahd = ahc + -1
	*(*int32)(unsafe.Add(a, uint32(jG))) = ahd
	if ahd != 0 {
		goto mx
	}
	m.Env.X_Py_Dealloc(m, jG)
	a = m.M
mx:
	ahe = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ahe {
		goto xY
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = ahe + 1
xY:
	nL = 927
	N = Fn1213(m, a0)
	a = m.M
	if N == 0 {
		nM = 0
		d = nM
		e = nM
		f = nM
		g = nM
		c = a0
		h = nL
		i = a0
		goto a
	}
	ahf = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ahf {
		goto my
	}
	ahg = ahf + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ahg
	if ahg != 0 {
		goto my
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
my:
	O = Fn1214(m, 0, N)
	a = m.M
	if O == 0 {
		nN = 0
		d = nN
		e = nN
		f = nN
		g = N
		c = a0
		h = nL
		i = nN
		goto a
	}
	ahh = m.G1
	ahi = *(*int32)(unsafe.Add(a, uint32(ahh)+uint32(_consts[123])))
	uG = 0
	bem = *(*int32)(unsafe.Add(a, uint32(ahh)+uint32(_consts[156])))
	uH = Fn1215(m, O, N, ahi, ahi, uG, bem, uG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = uH
	if uH == uG {
		nZ = N
		n0 = a0
		n1 = nL
		n2 = O
		goto aE
	}
	if N == a0 {
		goto xZ
	}
	ben = m.G1
	beo = m.Env.PyDict_SetItemString(m, uH, ben+84701, a0)
	a = m.M
	if beo < 0 {
		nZ = N
		n0 = a0
		n1 = nL
		n2 = O
		goto aE
	}
xZ:
	ahj = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < ahj {
		goto mz
	}
	ahk = ahj + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ahk
	if ahk != 0 {
		goto mz
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
mz:
	d9 = m.Env.PyDict_New(m)
	a = m.M
	if d9 == 0 {
		T = b
		U = 927
		V = N
		S = O
		W = 0
		goto g
	}
	ahl = m.G1
	bep = *(*int32)(unsafe.Add(a, uint32(ahl)+uint32(_consts[25])))
	beq = *(*int32)(unsafe.Add(a, uint32(ahl)+uint32(_consts[26])))
	ber = m.Env.PyDict_SetItem(m, d9, bep, beq)
	a = m.M
	if ber < 0 {
		goto cp
	}
	ahm = m.G1
	bes = *(*int32)(unsafe.Add(a, uint32(ahm)+uint32(_consts[27])))
	bet = *(*int32)(unsafe.Add(a, uint32(ahm)+uint32(_consts[26])))
	beu = m.Env.PyDict_SetItem(m, d9, bes, bet)
	a = m.M
	if beu < 0 {
		goto cp
	}
	uI = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bev = *(*int32)(unsafe.Add(a, uint32(uI)+4))
	bew = m.G11
	bex = m.G1
	ahn = *(*int32)(unsafe.Add(a, uint32(bex)+uint32(_consts[31])))
	if bev != bew {
		goto x0
	}
	bey = m.Env.PyDict_SetItem(m, uI, ahn, d9)
	a = m.M
	aho = bey
x1:
	if aho < 0 {
		goto cp
	}
	ahp = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < ahp {
		goto mA
	}
	ahq = ahp + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = ahq
	if ahq != 0 {
		goto mA
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
mA:
	uJ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	beA = *(*int32)(unsafe.Add(a, uint32(uJ)+4))
	beB = m.G11
	beC = m.G1
	ahr = *(*int32)(unsafe.Add(a, uint32(beC)+uint32(_consts[25])))
	if beA != beB {
		goto x2
	}
	beD = m.G5
	beE = m.Env.PyDict_SetItem(m, uJ, ahr, beD)
	a = m.M
	ahs = beE
x3:
	aht = 0
	if aht <= ahs {
		goto x4
	}
	T = b
	U = 928
	V = N
	S = O
	W = aht
	goto g
cp:
	wh = 0
	d = wh
	e = wh
	f = wh
	g = N
	c = d9
	h = 927
	i = O
	goto a
x0:
	bez = m.Env.PyObject_SetItem(m, uI, ahn, d9)
	a = m.M
	aho = bez
	goto x1
x2:
	beF = m.G5
	beG = m.Env.PyObject_SetItem(m, uJ, ahr, beF)
	a = m.M
	ahs = beG
	goto x3
x4:
	uK = *(*int32)(unsafe.Add(a, uint32(b)+292))
	beH = *(*int32)(unsafe.Add(a, uint32(uK)+4))
	beI = m.G11
	beJ = m.G1
	ahu = *(*int32)(unsafe.Add(a, uint32(beJ)+uint32(_consts[27])))
	if beH != beI {
		goto x5
	}
	beK = m.G5
	beL = m.Env.PyDict_SetItem(m, uK, ahu, beK)
	a = m.M
	ahv = beL
x6:
	uL = 0
	if uL <= ahv {
		goto x7
	}
	T = b
	U = 929
	V = N
	S = O
	W = uL
	goto g
x5:
	beM = m.G5
	beN = m.Env.PyObject_SetItem(m, uK, ahu, beM)
	a = m.M
	ahv = beN
	goto x6
x7:
	ea = m.Env.PyDict_New(m)
	a = m.M
	if ea == 0 {
		T = b
		U = 931
		V = N
		S = O
		W = uL
		goto g
	}
	ahw = m.G1
	beO = *(*int32)(unsafe.Add(a, uint32(ahw)+uint32(_consts[173])))
	beP = *(*int32)(unsafe.Add(a, uint32(ahw)+uint32(_consts[167])))
	beQ = m.Env.PyDict_SetItem(m, ea, beO, beP)
	a = m.M
	if beQ < 0 {
		goto cq
	}
	ahx = m.G1
	beR = *(*int32)(unsafe.Add(a, uint32(ahx)+uint32(_consts[154])))
	beS = *(*int32)(unsafe.Add(a, uint32(ahx)+uint32(_consts[174])))
	beT = m.Env.PyDict_SetItem(m, ea, beR, beS)
	a = m.M
	if beT < 0 {
		goto cq
	}
	lM = m.G1
	beU = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[358])))
	ahy = 0
	beV = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[156])))
	beW = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[1])))
	beX = *(*int32)(unsafe.Add(a, uint32(lM)+uint32(_consts[359])))
	fy = Fn1212(m, lM+692708, 2, beU, ahy, beV, beW, beX)
	a = m.M
	if fy == ahy {
		goto cq
	}
	beY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fy)+76)) = ea
	lN = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < lN {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = lN + 1
	if lN == 1073741823 {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = lN
	if lN != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
cr:
	hy = Fn1218(m, fy)
	a = m.M
	if hy != 0 {
		goto x8
	}
	aL = fy
	aM = N
	aN = 931
	aO = O
	goto k
cq:
	wg = 0
	d = wg
	e = wg
	f = wg
	g = N
	c = ea
	h = 931
	i = O
	goto a
x8:
	ahz = *(*int32)(unsafe.Add(a, uint32(fy)))
	if 1073741823 < ahz {
		goto mB
	}
	ahA = ahz + -1
	*(*int32)(unsafe.Add(a, uint32(fy))) = ahA
	if ahA != 0 {
		goto mB
	}
	m.Env.X_Py_Dealloc(m, fy)
	a = m.M
mB:
	uM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	beZ = *(*int32)(unsafe.Add(a, uint32(uM)+4))
	be0 = m.G11
	be1 = m.G1
	ahB = *(*int32)(unsafe.Add(a, uint32(be1)+uint32(_consts[177])))
	if beZ != be0 {
		goto x9
	}
	be2 = m.Env.PyDict_SetItem(m, uM, ahB, hy)
	a = m.M
	ahC = be2
ya:
	if 0 <= ahC {
		goto yb
	}
	cJ = N
	cK = hy
	cL = 931
	cM = O
	goto t
x9:
	be3 = m.Env.PyObject_SetItem(m, uM, ahB, hy)
	a = m.M
	ahC = be3
	goto ya
yb:
	ahD = *(*int32)(unsafe.Add(a, uint32(hy)))
	if 1073741823 < ahD {
		goto mC
	}
	ahE = ahD + -1
	*(*int32)(unsafe.Add(a, uint32(hy))) = ahE
	if ahE != 0 {
		goto mC
	}
	m.Env.X_Py_Dealloc(m, hy)
	a = m.M
mC:
	fz = m.Env.PyDict_New(m)
	a = m.M
	if fz == 0 {
		T = b
		U = 942
		V = N
		S = O
		W = 0
		goto g
	}
	ahF = m.G1
	be4 = *(*int32)(unsafe.Add(a, uint32(ahF)+uint32(_consts[154])))
	be5 = *(*int32)(unsafe.Add(a, uint32(ahF)+uint32(_consts[178])))
	be6 = m.Env.PyDict_SetItem(m, fz, be4, be5)
	a = m.M
	if be6 < 0 {
		goto mD
	}
	lO = m.G1
	be7 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[360])))
	ahG = 0
	be8 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[156])))
	be9 = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[1])))
	bfa = *(*int32)(unsafe.Add(a, uint32(lO)+uint32(_consts[361])))
	fA = Fn1212(m, lO+692724, 2, be7, ahG, be8, be9, bfa)
	a = m.M
	if fA == ahG {
		goto mD
	}
	bfb = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fA)+76)) = fz
	lP = *(*int32)(unsafe.Add(a, uint32(fz)))
	if 1073741823 < lP {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = lP + 1
	if lP == 1073741823 {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(fz))) = lP
	if lP != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, fz)
	a = m.M
cs:
	hz = Fn1218(m, fA)
	a = m.M
	if hz != 0 {
		goto yc
	}
	aL = fA
	aM = N
	aN = 942
	aO = O
	goto k
mD:
	wf = 0
	d = wf
	e = wf
	f = wf
	g = N
	c = fz
	h = 942
	i = O
	goto a
yc:
	ahH = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < ahH {
		goto mE
	}
	ahI = ahH + -1
	*(*int32)(unsafe.Add(a, uint32(fA))) = ahI
	if ahI != 0 {
		goto mE
	}
	m.Env.X_Py_Dealloc(m, fA)
	a = m.M
mE:
	uN = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bfc = *(*int32)(unsafe.Add(a, uint32(uN)+4))
	bfd = m.G11
	bfe = m.G1
	ahJ = *(*int32)(unsafe.Add(a, uint32(bfe)+uint32(_consts[181])))
	if bfc != bfd {
		goto yd
	}
	bff = m.Env.PyDict_SetItem(m, uN, ahJ, hz)
	a = m.M
	ahK = bff
ye:
	if 0 <= ahK {
		goto yf
	}
	cJ = N
	cK = hz
	cL = 942
	cM = O
	goto t
yd:
	bfg = m.Env.PyObject_SetItem(m, uN, ahJ, hz)
	a = m.M
	ahK = bfg
	goto ye
yf:
	ahL = *(*int32)(unsafe.Add(a, uint32(hz)))
	if 1073741823 < ahL {
		goto mF
	}
	ahM = ahL + -1
	*(*int32)(unsafe.Add(a, uint32(hz))) = ahM
	if ahM != 0 {
		goto mF
	}
	m.Env.X_Py_Dealloc(m, hz)
	a = m.M
mF:
	eb = m.Env.PyDict_New(m)
	a = m.M
	if eb == 0 {
		T = b
		U = 947
		V = N
		S = O
		W = 0
		goto g
	}
	ahN = m.G1
	bfh = *(*int32)(unsafe.Add(a, uint32(ahN)+uint32(_consts[182])))
	bfi = *(*int32)(unsafe.Add(a, uint32(ahN)+uint32(_consts[40])))
	bfj = m.Env.PyDict_SetItem(m, eb, bfh, bfi)
	a = m.M
	if bfj < 0 {
		goto ct
	}
	ahO = m.G1
	bfk = *(*int32)(unsafe.Add(a, uint32(ahO)+uint32(_consts[154])))
	bfl = *(*int32)(unsafe.Add(a, uint32(ahO)+uint32(_consts[362])))
	bfm = m.Env.PyDict_SetItem(m, eb, bfk, bfl)
	a = m.M
	if bfm < 0 {
		goto ct
	}
	lQ = m.G1
	bfn = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[363])))
	ahP = 0
	bfo = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[156])))
	bfp = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[1])))
	bfq = *(*int32)(unsafe.Add(a, uint32(lQ)+uint32(_consts[364])))
	fB = Fn1212(m, lQ+692740, 2, bfn, ahP, bfo, bfp, bfq)
	a = m.M
	if fB == ahP {
		goto ct
	}
	bfr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fB)+76)) = eb
	lR = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < lR {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = lR + 1
	if lR == 1073741823 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = lR
	if lR != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, eb)
	a = m.M
cu:
	hA = Fn1218(m, fB)
	a = m.M
	if hA != 0 {
		goto yg
	}
	aL = fB
	aM = N
	aN = 947
	aO = O
	goto k
ct:
	we = 0
	d = we
	e = we
	f = we
	g = N
	c = eb
	h = 947
	i = O
	goto a
yg:
	ahQ = *(*int32)(unsafe.Add(a, uint32(fB)))
	if 1073741823 < ahQ {
		goto mG
	}
	ahR = ahQ + -1
	*(*int32)(unsafe.Add(a, uint32(fB))) = ahR
	if ahR != 0 {
		goto mG
	}
	m.Env.X_Py_Dealloc(m, fB)
	a = m.M
mG:
	uO = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bfs = *(*int32)(unsafe.Add(a, uint32(uO)+4))
	bft = m.G11
	bfu = m.G1
	ahS = *(*int32)(unsafe.Add(a, uint32(bfu)+uint32(_consts[186])))
	if bfs != bft {
		goto yh
	}
	bfv = m.Env.PyDict_SetItem(m, uO, ahS, hA)
	a = m.M
	ahT = bfv
yi:
	if 0 <= ahT {
		goto yj
	}
	cJ = N
	cK = hA
	cL = 947
	cM = O
	goto t
yh:
	bfw = m.Env.PyObject_SetItem(m, uO, ahS, hA)
	a = m.M
	ahT = bfw
	goto yi
yj:
	ahU = *(*int32)(unsafe.Add(a, uint32(hA)))
	if 1073741823 < ahU {
		goto mH
	}
	ahV = ahU + -1
	*(*int32)(unsafe.Add(a, uint32(hA))) = ahV
	if ahV != 0 {
		goto mH
	}
	m.Env.X_Py_Dealloc(m, hA)
	a = m.M
mH:
	fC = m.Env.PyDict_New(m)
	a = m.M
	if fC == 0 {
		T = b
		U = 954
		V = N
		S = O
		W = 0
		goto g
	}
	ahW = m.G1
	bfx = *(*int32)(unsafe.Add(a, uint32(ahW)+uint32(_consts[182])))
	bfy = *(*int32)(unsafe.Add(a, uint32(ahW)+uint32(_consts[365])))
	bfz = m.Env.PyDict_SetItem(m, fC, bfx, bfy)
	a = m.M
	if bfz < 0 {
		goto mI
	}
	lS = m.G1
	uP = 0
	bfA = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[366])))
	bfB = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[156])))
	bfC = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[1])))
	bfD = *(*int32)(unsafe.Add(a, uint32(lS)+uint32(_consts[367])))
	ec = Fn1212(m, lS+692756, uP, bfA, uP, bfB, bfC, bfD)
	a = m.M
	if ec == uP {
		goto mI
	}
	bfE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ec)+76)) = fC
	lT = *(*int32)(unsafe.Add(a, uint32(fC)))
	if 1073741823 < lT {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = lT + 1
	if lT == 1073741823 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(fC))) = lT
	if lT != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, fC)
	a = m.M
cv:
	uQ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bfF = *(*int32)(unsafe.Add(a, uint32(uQ)+4))
	bfG = m.G11
	bfH = m.G1
	ahX = *(*int32)(unsafe.Add(a, uint32(bfH)+uint32(_consts[346])))
	if bfF != bfG {
		goto yk
	}
	bfI = m.Env.PyDict_SetItem(m, uQ, ahX, ec)
	a = m.M
	ahY = bfI
yl:
	if 0 <= ahY {
		goto ym
	}
	aL = ec
	aM = N
	aN = 954
	aO = O
	goto k
mI:
	wd = 0
	d = wd
	e = wd
	f = wd
	g = N
	c = fC
	h = 954
	i = O
	goto a
yk:
	bfJ = m.Env.PyObject_SetItem(m, uQ, ahX, ec)
	a = m.M
	ahY = bfJ
	goto yl
ym:
	ahZ = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < ahZ {
		goto mJ
	}
	ah0 = ahZ + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = ah0
	if ah0 != 0 {
		goto mJ
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
mJ:
	fD = m.Env.PyDict_New(m)
	a = m.M
	if fD == 0 {
		T = b
		U = 957
		V = N
		S = O
		W = 0
		goto g
	}
	ah1 = m.G1
	bfK = *(*int32)(unsafe.Add(a, uint32(ah1)+uint32(_consts[154])))
	bfL = *(*int32)(unsafe.Add(a, uint32(ah1)+uint32(_consts[164])))
	bfM = m.Env.PyDict_SetItem(m, fD, bfK, bfL)
	a = m.M
	if bfM < 0 {
		goto mK
	}
	lU = m.G1
	uR = 0
	bfN = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[368])))
	bfO = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[156])))
	bfP = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[1])))
	bfQ = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[369])))
	ed = Fn1212(m, lU+692772, uR, bfN, uR, bfO, bfP, bfQ)
	a = m.M
	if ed == uR {
		goto mK
	}
	bfR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ed)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ed)+76)) = fD
	lV = *(*int32)(unsafe.Add(a, uint32(fD)))
	if 1073741823 < lV {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = lV + 1
	if lV == 1073741823 {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(fD))) = lV
	if lV != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, fD)
	a = m.M
cw:
	uS = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bfS = *(*int32)(unsafe.Add(a, uint32(uS)+4))
	bfT = m.G11
	bfU = m.G1
	ah2 = *(*int32)(unsafe.Add(a, uint32(bfU)+uint32(_consts[349])))
	if bfS != bfT {
		goto yn
	}
	bfV = m.Env.PyDict_SetItem(m, uS, ah2, ed)
	a = m.M
	ah3 = bfV
yo:
	if 0 <= ah3 {
		goto yp
	}
	cJ = N
	cK = ed
	cL = 957
	cM = O
	goto t
mK:
	aqK = 0
	B = N
	C = aqK
	D = aqK
	E = fD
	F = 957
	G = O
	goto e
yn:
	bfW = m.Env.PyObject_SetItem(m, uS, ah2, ed)
	a = m.M
	ah3 = bfW
	goto yo
yp:
	ah4 = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < ah4 {
		goto mL
	}
	ah5 = ah4 + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = ah5
	if ah5 != 0 {
		goto mL
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
mL:
	fE = m.Env.PyDict_New(m)
	a = m.M
	if fE == 0 {
		T = b
		U = 960
		V = N
		S = O
		W = 0
		goto g
	}
	ah6 = m.G1
	bfX = *(*int32)(unsafe.Add(a, uint32(ah6)+uint32(_consts[154])))
	bfY = *(*int32)(unsafe.Add(a, uint32(ah6)+uint32(_consts[329])))
	bfZ = m.Env.PyDict_SetItem(m, fE, bfX, bfY)
	a = m.M
	if bfZ < 0 {
		goto mM
	}
	lW = m.G1
	uT = 0
	bf0 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[370])))
	bf1 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[156])))
	bf2 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[1])))
	bf3 = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[371])))
	ee = Fn1212(m, lW+692788, uT, bf0, uT, bf1, bf2, bf3)
	a = m.M
	if ee == uT {
		goto mM
	}
	bf4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ee)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ee)+76)) = fE
	lX = *(*int32)(unsafe.Add(a, uint32(fE)))
	if 1073741823 < lX {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = lX + 1
	if lX == 1073741823 {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(fE))) = lX
	if lX != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, fE)
	a = m.M
cx:
	uU = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bf5 = *(*int32)(unsafe.Add(a, uint32(uU)+4))
	bf6 = m.G11
	bf7 = m.G1
	ah7 = *(*int32)(unsafe.Add(a, uint32(bf7)+uint32(_consts[352])))
	if bf5 != bf6 {
		goto yq
	}
	bf8 = m.Env.PyDict_SetItem(m, uU, ah7, ee)
	a = m.M
	ah8 = bf8
yr:
	if 0 <= ah8 {
		goto ys
	}
	aL = ee
	aM = N
	aN = 960
	aO = O
	goto k
mM:
	wc = 0
	d = wc
	e = wc
	f = wc
	g = N
	c = fE
	h = 960
	i = O
	goto a
yq:
	bf9 = m.Env.PyObject_SetItem(m, uU, ah7, ee)
	a = m.M
	ah8 = bf9
	goto yr
ys:
	ah9 = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < ah9 {
		goto mN
	}
	aia = ah9 + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = aia
	if aia != 0 {
		goto mN
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
mN:
	fF = m.Env.PyDict_New(m)
	a = m.M
	if fF == 0 {
		T = b
		U = 963
		V = N
		S = O
		W = 0
		goto g
	}
	aib = m.G1
	bga = *(*int32)(unsafe.Add(a, uint32(aib)+uint32(_consts[154])))
	bgb = *(*int32)(unsafe.Add(a, uint32(aib)+uint32(_consts[164])))
	bgc = m.Env.PyDict_SetItem(m, fF, bga, bgb)
	a = m.M
	if bgc < 0 {
		goto mO
	}
	lY = m.G1
	uV = 0
	bgd = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[372])))
	bge = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[156])))
	bgf = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[1])))
	bgg = *(*int32)(unsafe.Add(a, uint32(lY)+uint32(_consts[373])))
	ef = Fn1212(m, lY+692804, uV, bgd, uV, bge, bgf, bgg)
	a = m.M
	if ef == uV {
		goto mO
	}
	bgh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ef)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ef)+76)) = fF
	lZ = *(*int32)(unsafe.Add(a, uint32(fF)))
	if 1073741823 < lZ {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = lZ + 1
	if lZ == 1073741823 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(fF))) = lZ
	if lZ != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, fF)
	a = m.M
cy:
	uW = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bgi = *(*int32)(unsafe.Add(a, uint32(uW)+4))
	bgj = m.G11
	bgk = m.G1
	aic = *(*int32)(unsafe.Add(a, uint32(bgk)+uint32(_consts[355])))
	if bgi != bgj {
		goto yt
	}
	bgl = m.Env.PyDict_SetItem(m, uW, aic, ef)
	a = m.M
	aid = bgl
yu:
	if 0 <= aid {
		goto yv
	}
	cJ = N
	cK = ef
	cL = 963
	cM = O
	goto t
mO:
	aqJ = 0
	B = N
	C = aqJ
	D = aqJ
	E = fF
	F = 963
	G = O
	goto e
yt:
	bgm = m.Env.PyObject_SetItem(m, uW, aic, ef)
	a = m.M
	aid = bgm
	goto yu
yv:
	aie = *(*int32)(unsafe.Add(a, uint32(ef)))
	if 1073741823 < aie {
		goto mP
	}
	aif = aie + -1
	*(*int32)(unsafe.Add(a, uint32(ef))) = aif
	if aif != 0 {
		goto mP
	}
	m.Env.X_Py_Dealloc(m, ef)
	a = m.M
mP:
	fG = m.Env.PyDict_New(m)
	a = m.M
	if fG == 0 {
		T = b
		U = 967
		V = N
		S = O
		W = 0
		goto g
	}
	aig = m.G1
	bgn = *(*int32)(unsafe.Add(a, uint32(aig)+uint32(_consts[154])))
	bgo = *(*int32)(unsafe.Add(a, uint32(aig)+uint32(_consts[365])))
	bgp = m.Env.PyDict_SetItem(m, fG, bgn, bgo)
	a = m.M
	if bgp < 0 {
		goto mQ
	}
	l1 = m.G1
	uX = 0
	bgq = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[374])))
	bgr = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[156])))
	bgs = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[1])))
	bgt = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[375])))
	eg = Fn1212(m, l1+692820, uX, bgq, uX, bgr, bgs, bgt)
	a = m.M
	if eg == uX {
		goto mQ
	}
	bgu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eg)+76)) = fG
	l2 = *(*int32)(unsafe.Add(a, uint32(fG)))
	if 1073741823 < l2 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = l2 + 1
	if l2 == 1073741823 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = l2
	if l2 != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, fG)
	a = m.M
cz:
	uY = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bgv = *(*int32)(unsafe.Add(a, uint32(uY)+4))
	bgw = m.G11
	bgx = m.G1
	aih = *(*int32)(unsafe.Add(a, uint32(bgx)+uint32(_consts[336])))
	if bgv != bgw {
		goto yw
	}
	bgy = m.Env.PyDict_SetItem(m, uY, aih, eg)
	a = m.M
	aii = bgy
yx:
	if 0 <= aii {
		goto yy
	}
	aL = eg
	aM = N
	aN = 967
	aO = O
	goto k
mQ:
	wb = 0
	d = wb
	e = wb
	f = wb
	g = N
	c = fG
	h = 967
	i = O
	goto a
yw:
	bgz = m.Env.PyObject_SetItem(m, uY, aih, eg)
	a = m.M
	aii = bgz
	goto yx
yy:
	aij = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < aij {
		goto mR
	}
	aik = aij + -1
	*(*int32)(unsafe.Add(a, uint32(eg))) = aik
	if aik != 0 {
		goto mR
	}
	m.Env.X_Py_Dealloc(m, eg)
	a = m.M
mR:
	uZ = 0
	bgA = m.G1
	bgB = *(*int32)(unsafe.Add(a, uint32(bgA)+uint32(_consts[123])))
	bgC = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hB = Fn1217(m, O, bgB, N, bgC, uZ, uZ)
	a = m.M
	if hB == 0 {
		T = b
		U = 927
		V = N
		S = O
		W = uZ
		goto g
	}
	bgD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hB)
	a = m.M
	ail = m.G1
	bgE = *(*int32)(unsafe.Add(a, uint32(ail)+uint32(_consts[1])))
	bgF = *(*int32)(unsafe.Add(a, uint32(ail)+uint32(_consts[123])))
	bgG = m.Env.PyDict_SetItem(m, bgE, bgF, hB)
	a = m.M
	if !(0 <= bgG) {
		aL = hB
		aM = N
		aN = 927
		aO = O
		goto k
	}
	aim = *(*int32)(unsafe.Add(a, uint32(hB)))
	if 1073741823 < aim {
		goto mS
	}
	ain = aim + -1
	*(*int32)(unsafe.Add(a, uint32(hB))) = ain
	if ain != 0 {
		goto mS
	}
	m.Env.X_Py_Dealloc(m, hB)
	a = m.M
mS:
	u0 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	aio = *(*int32)(unsafe.Add(a, uint32(u0)))
	if 1073741823 < aio {
		goto mT
	}
	aip = aio + -1
	*(*int32)(unsafe.Add(a, uint32(u0))) = aip
	if aip != 0 {
		goto mT
	}
	m.Env.X_Py_Dealloc(m, u0)
	a = m.M
mT:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	aiq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aiq {
		goto mU
	}
	air = aiq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = air
	if air != 0 {
		goto mU
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
mU:
	ais = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ais {
		goto mV
	}
	ait = ais + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ait
	if ait != 0 {
		goto mV
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
mV:
	aiu = 1
	aiv = 974
	bgH = m.G1
	bgI = *(*int32)(unsafe.Add(a, uint32(bgH)+uint32(_consts[23])))
	jH = Fn1209(m, bgI)
	a = m.M
	if jH == 0 {
		k = 0
		j = b
		l = aiv
		n = 0
		o = aiu
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jH
	bgJ = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bgJ
	a1 = m.Env.PyTuple_FromArray(m, b+64, int32(2))
	a = m.M
	if a1 == 0 {
		k = 0
		j = b
		l = aiv
		n = jH
		o = aiu
		goto b
	}
	aiw = *(*int32)(unsafe.Add(a, uint32(jH)))
	if 1073741823 < aiw {
		goto mW
	}
	aix = aiw + -1
	*(*int32)(unsafe.Add(a, uint32(jH))) = aix
	if aix != 0 {
		goto mW
	}
	m.Env.X_Py_Dealloc(m, jH)
	a = m.M
mW:
	aiy = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < aiy {
		goto yz
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = aiy + 1
yz:
	aiz = Fn1213(m, a1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aiz
	u1 = 974
	if aiz == 0 {
		T = b
		U = u1
		V = a1
		S = a1
		W = 0
		goto g
	}
	aiA = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < aiA {
		goto mX
	}
	aiB = aiA + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = aiB
	if aiB != 0 {
		goto mX
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
mX:
	u2 = 0
	bgK = *(*int32)(unsafe.Add(a, uint32(b)+292))
	a2 = Fn1214(m, u2, bgK)
	a = m.M
	if a2 == u2 {
		c2 = u1
		c3 = a1
		c4 = u2
		goto u
	}
	aiC = m.G1
	nO = 0
	bgL = *(*int32)(unsafe.Add(a, uint32(b)+292))
	aiD = *(*int32)(unsafe.Add(a, uint32(aiC)+uint32(_consts[376])))
	bgM = *(*int32)(unsafe.Add(a, uint32(aiC)+uint32(_consts[156])))
	ad = Fn1215(m, a2, bgL, aiD, aiD, nO, bgM, nO)
	a = m.M
	if ad == nO {
		T = b
		U = u1
		V = a2
		S = a1
		W = nO
		goto g
	}
	bgN = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bgN == a1 {
		goto yA
	}
	bgO = m.G1
	bgP = m.Env.PyDict_SetItemString(m, ad, bgO+84701, a1)
	a = m.M
	if !(0 <= bgP) {
		aL = ad
		aM = a2
		aN = 974
		aO = a1
		goto k
	}
yA:
	aiE = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < aiE {
		goto mY
	}
	aiF = aiE + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = aiF
	if aiF != 0 {
		goto mY
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
mY:
	bgQ = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bgR = m.G11
	aiG = m.G1
	aiH = *(*int32)(unsafe.Add(a, uint32(aiG)+uint32(_consts[377])))
	aiI = *(*int32)(unsafe.Add(a, uint32(aiG)+uint32(_consts[378])))
	if bgQ != bgR {
		goto yB
	}
	bgS = m.Env.PyDict_SetItem(m, ad, aiI, aiH)
	a = m.M
	aiJ = bgS
yC:
	aiK = 0
	if aiK <= aiJ {
		goto yD
	}
	aL = ad
	aM = a2
	aN = 977
	aO = aiK
	goto k
yB:
	bgT = m.Env.PyObject_SetItem(m, ad, aiI, aiH)
	a = m.M
	aiJ = bgT
	goto yC
yD:
	bgU = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bgV = m.G11
	aiL = m.G1
	aiM = *(*int32)(unsafe.Add(a, uint32(aiL)+uint32(_consts[379])))
	aiN = *(*int32)(unsafe.Add(a, uint32(aiL)+uint32(_consts[380])))
	if bgU != bgV {
		goto yE
	}
	bgW = m.Env.PyDict_SetItem(m, ad, aiN, aiM)
	a = m.M
	aiO = bgW
yF:
	aiP = 0
	if aiP <= aiO {
		goto yG
	}
	aiQ = 0
	B = a2
	C = aiQ
	D = aiQ
	E = ad
	F = 978
	G = aiP
	goto e
yE:
	bgX = m.Env.PyObject_SetItem(m, ad, aiN, aiM)
	a = m.M
	aiO = bgX
	goto yF
yG:
	bgY = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bgZ = m.G11
	aiR = m.G1
	aiS = *(*int32)(unsafe.Add(a, uint32(aiR)+uint32(_consts[381])))
	aiT = *(*int32)(unsafe.Add(a, uint32(aiR)+uint32(_consts[382])))
	if bgY != bgZ {
		goto yH
	}
	bg0 = m.Env.PyDict_SetItem(m, ad, aiT, aiS)
	a = m.M
	aiU = bg0
yI:
	aiV = 0
	if aiV <= aiU {
		goto yJ
	}
	aiW = 0
	B = a2
	C = aiW
	D = aiW
	E = ad
	F = 979
	G = aiV
	goto e
yH:
	bg1 = m.Env.PyObject_SetItem(m, ad, aiT, aiS)
	a = m.M
	aiU = bg1
	goto yI
yJ:
	bg2 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bg3 = m.G11
	bg4 = m.G1
	nP = *(*int32)(unsafe.Add(a, uint32(bg4)+uint32(_consts[322])))
	if bg2 != bg3 {
		goto yK
	}
	bg5 = m.Env.PyDict_SetItem(m, ad, nP, nP)
	a = m.M
	aiX = bg5
yL:
	u3 = 0
	if u3 <= aiX {
		goto yM
	}
	aiY = 0
	B = a2
	C = aiY
	D = aiY
	E = ad
	F = 980
	G = u3
	goto e
yK:
	bg6 = m.Env.PyObject_SetItem(m, ad, nP, nP)
	a = m.M
	aiX = bg6
	goto yL
yM:
	fH = m.Env.PyDict_New(m)
	a = m.M
	if fH == 0 {
		aiZ = 0
		B = a2
		C = aiZ
		D = aiZ
		E = ad
		F = 982
		G = u3
		goto e
	}
	ai0 = m.G1
	bg7 = *(*int32)(unsafe.Add(a, uint32(ai0)+uint32(_consts[154])))
	bg8 = *(*int32)(unsafe.Add(a, uint32(ai0)+uint32(_consts[164])))
	bg9 = m.Env.PyDict_SetItem(m, fH, bg7, bg8)
	a = m.M
	if bg9 < 0 {
		goto mZ
	}
	l3 = m.G1
	u4 = 0
	bha = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[383])))
	bhb = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[156])))
	bhc = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[1])))
	bhd = *(*int32)(unsafe.Add(a, uint32(l3)+uint32(_consts[384])))
	eh = Fn1212(m, l3+692836, u4, bha, u4, bhb, bhc, bhd)
	a = m.M
	if eh == u4 {
		goto mZ
	}
	bhe = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, eh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh)+76)) = fH
	l4 = *(*int32)(unsafe.Add(a, uint32(fH)))
	if 1073741823 < l4 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = l4 + 1
	if l4 == 1073741823 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(fH))) = l4
	if l4 != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, fH)
	a = m.M
cA:
	bhf = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bhg = m.G11
	bhh = m.G1
	ai1 = *(*int32)(unsafe.Add(a, uint32(bhh)+uint32(_consts[328])))
	if bhf != bhg {
		goto yN
	}
	bhi = m.Env.PyDict_SetItem(m, ad, ai1, eh)
	a = m.M
	ai2 = bhi
yO:
	ai3 = 0
	if ai3 <= ai2 {
		goto yP
	}
	ai4 = 0
	d = ad
	e = ai4
	f = ai4
	g = a2
	c = eh
	h = 982
	i = ai3
	goto a
mZ:
	aqI = 0
	B = a2
	C = aqI
	D = aqI
	E = ad
	F = 982
	G = fH
	goto e
yN:
	bhj = m.Env.PyObject_SetItem(m, ad, ai1, eh)
	a = m.M
	ai2 = bhj
	goto yO
yP:
	ai5 = *(*int32)(unsafe.Add(a, uint32(eh)))
	if 1073741823 < ai5 {
		goto m0
	}
	ai6 = ai5 + -1
	*(*int32)(unsafe.Add(a, uint32(eh))) = ai6
	if ai6 != 0 {
		goto m0
	}
	m.Env.X_Py_Dealloc(m, eh)
	a = m.M
m0:
	u5 = 0
	bhk = m.G1
	bhl = *(*int32)(unsafe.Add(a, uint32(bhk)+uint32(_consts[376])))
	bhm = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hC = Fn1217(m, a2, bhl, bhm, ad, u5, u5)
	a = m.M
	if hC == 0 {
		ai7 = 0
		B = a2
		C = ai7
		D = ai7
		E = ad
		F = 974
		G = u5
		goto e
	}
	bhn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hC)
	a = m.M
	ai8 = 0
	ai9 = m.G1
	bho = *(*int32)(unsafe.Add(a, uint32(ai9)+uint32(_consts[1])))
	bhp = *(*int32)(unsafe.Add(a, uint32(ai9)+uint32(_consts[376])))
	bhq = m.Env.PyDict_SetItem(m, bho, bhp, hC)
	a = m.M
	if !(ai8 <= bhq) {
		aja = 0
		d = ad
		e = aja
		f = aja
		g = a2
		c = hC
		h = 974
		i = ai8
		goto a
	}
	ajb = *(*int32)(unsafe.Add(a, uint32(hC)))
	if 1073741823 < ajb {
		goto m1
	}
	ajc = ajb + -1
	*(*int32)(unsafe.Add(a, uint32(hC))) = ajc
	if ajc != 0 {
		goto m1
	}
	m.Env.X_Py_Dealloc(m, hC)
	a = m.M
m1:
	ajd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ajd {
		goto m2
	}
	aje = ajd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aje
	if aje != 0 {
		goto m2
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
m2:
	ajf = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < ajf {
		goto m3
	}
	ajg = ajf + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = ajg
	if ajg != 0 {
		goto m3
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
m3:
	u6 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ajh = *(*int32)(unsafe.Add(a, uint32(u6)))
	if 1073741823 < ajh {
		goto m4
	}
	aji = ajh + -1
	*(*int32)(unsafe.Add(a, uint32(u6))) = aji
	if aji != 0 {
		goto m4
	}
	m.Env.X_Py_Dealloc(m, u6)
	a = m.M
m4:
	ajj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ajj
	bhr = m.G27
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bhr
	u7 = 1
	ei = m.Env.PyTuple_FromArray(m, b+64, u7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = ei
	ajk = 986
	if ei == 0 {
		k = 0
		j = b
		l = ajk
		n = ajj
		o = u7
		goto b
	}
	ajl = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < ajl {
		goto yQ
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = ajl + 1
yQ:
	ak = Fn1213(m, ei)
	a = m.M
	if ak == 0 {
		k = 0
		j = b
		l = ajk
		n = ei
		o = u7
		goto b
	}
	ajm = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < ajm {
		goto m5
	}
	ajn = ajm + -1
	*(*int32)(unsafe.Add(a, uint32(ei))) = ajn
	if ajn != 0 {
		goto m5
	}
	m.Env.X_Py_Dealloc(m, ei)
	a = m.M
m5:
	as = Fn1214(m, 0, ak)
	a = m.M
	if as == 0 {
		ajo = 0
		aC = ajo
		aD = ajo
		aE = ak
		aF = 986
		goto i
	}
	u8 = m.G1
	ajp = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[128])))
	bhs = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[156])))
	bht = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[385])))
	I = Fn1215(m, as, ak, ajp, ajp, 0, bhs, bht)
	a = m.M
	if I == 0 {
		aC = as
		aD = 0
		aE = ak
		aF = 986
		goto i
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if ak == u9 {
		nQ = u9
		goto m6
	}
	ajq = 0
	bhu = m.G1
	bhv = m.Env.PyDict_SetItemString(m, I, bhu+84701, u9)
	a = m.M
	if ajq <= bhv {
		goto yR
	}
	ajr = 0
	d = ak
	e = ajr
	f = ajr
	g = as
	c = I
	h = 986
	i = ajq
	goto a
m6:
	ajs = *(*int32)(unsafe.Add(a, uint32(nQ)))
	if 1073741823 < ajs {
		goto m7
	}
	ajt = ajs + -1
	*(*int32)(unsafe.Add(a, uint32(nQ))) = ajt
	if ajt != 0 {
		goto m7
	}
	m.Env.X_Py_Dealloc(m, nQ)
	a = m.M
m7:
	aju = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aju
	va = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = va
	if va == aju {
		goto B
	}
	ajv = m.G1
	bhx = *(*int32)(unsafe.Add(a, uint32(ajv)+uint32(_consts[32])))
	bhy = *(*int32)(unsafe.Add(a, uint32(ajv)+uint32(_consts[386])))
	bhz = m.Env.PyDict_SetItem(m, va, bhx, bhy)
	a = m.M
	if bhz < 0 {
		goto B
	}
	ajw = m.G1
	bhA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bhB = *(*int32)(unsafe.Add(a, uint32(ajw)+uint32(_consts[25])))
	bhC = *(*int32)(unsafe.Add(a, uint32(ajw)+uint32(_consts[387])))
	bhD = m.Env.PyDict_SetItem(m, bhA, bhB, bhC)
	a = m.M
	if bhD < 0 {
		goto B
	}
	ajx = m.G1
	bhE = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bhF = *(*int32)(unsafe.Add(a, uint32(ajx)+uint32(_consts[27])))
	bhG = *(*int32)(unsafe.Add(a, uint32(ajx)+uint32(_consts[387])))
	bhH = m.Env.PyDict_SetItem(m, bhE, bhF, bhG)
	a = m.M
	if bhH < 0 {
		goto B
	}
	ajy = m.G1
	bhI = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bhJ = *(*int32)(unsafe.Add(a, uint32(ajy)+uint32(_consts[388])))
	bhK = *(*int32)(unsafe.Add(a, uint32(ajy)+uint32(_consts[164])))
	bhL = m.Env.PyDict_SetItem(m, bhI, bhJ, bhK)
	a = m.M
	if bhL < 0 {
		goto B
	}
	ajz = m.G1
	bhM = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bhN = *(*int32)(unsafe.Add(a, uint32(ajz)+uint32(_consts[389])))
	bhO = *(*int32)(unsafe.Add(a, uint32(ajz)+uint32(_consts[164])))
	bhP = m.Env.PyDict_SetItem(m, bhM, bhN, bhO)
	a = m.M
	if bhP < 0 {
		goto B
	}
	ajA = m.G1
	bhQ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bhR = *(*int32)(unsafe.Add(a, uint32(ajA)+uint32(_consts[390])))
	bhS = *(*int32)(unsafe.Add(a, uint32(ajA)+uint32(_consts[376])))
	bhT = m.Env.PyDict_SetItem(m, bhQ, bhR, bhS)
	a = m.M
	if bhT < 0 {
		goto B
	}
	bhU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bhV = m.G11
	bhW = m.G1
	ajB = *(*int32)(unsafe.Add(a, uint32(bhW)+uint32(_consts[31])))
	ajC = *(*int32)(unsafe.Add(a, uint32(b)+292))
	if bhU != bhV {
		goto yS
	}
	bhX = m.Env.PyDict_SetItem(m, I, ajB, ajC)
	a = m.M
	ajD = bhX
yT:
	if ajD < 0 {
		goto B
	}
	vb = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ajE = *(*int32)(unsafe.Add(a, uint32(vb)))
	if 1073741823 < ajE {
		goto m8
	}
	ajF = ajE + -1
	*(*int32)(unsafe.Add(a, uint32(vb))) = ajF
	if ajF != 0 {
		goto m8
	}
	m.Env.X_Py_Dealloc(m, vb)
	a = m.M
m8:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	bhZ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bh0 = m.G11
	bh1 = m.G1
	ajG = *(*int32)(unsafe.Add(a, uint32(bh1)+uint32(_consts[32])))
	if bhZ != bh0 {
		goto yU
	}
	bh2 = m.G9
	bh3 = m.Env.PyDict_SetItem(m, I, ajG, bh2)
	a = m.M
	ajH = bh3
yV:
	ajI = 0
	if ajI <= ajH {
		goto yW
	}
	ajJ = 0
	d = ak
	e = ajJ
	f = ajJ
	g = as
	c = I
	h = 991
	i = ajI
	goto a
yR:
	bhw = *(*int32)(unsafe.Add(a, uint32(b)+292))
	nQ = bhw
	goto m6
m9:
	d = ak
	e = 0
	f = aqG
	g = as
	c = I
	h = 986
	i = aqH
	goto a
B:
	aqF = 0
	aqG = aqF
	aqH = aqF
	goto m9
yS:
	bhY = m.Env.PyObject_SetItem(m, I, ajB, ajC)
	a = m.M
	ajD = bhY
	goto yT
yU:
	bh4 = m.G9
	bh5 = m.Env.PyObject_SetItem(m, I, ajG, bh4)
	a = m.M
	ajH = bh5
	goto yV
yW:
	bh6 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bh7 = m.G11
	ajK = m.G1
	ajL = *(*int32)(unsafe.Add(a, uint32(ajK)+uint32(_consts[391])))
	ajM = *(*int32)(unsafe.Add(a, uint32(ajK)+uint32(_consts[25])))
	if bh6 != bh7 {
		goto yX
	}
	bh8 = m.Env.PyDict_SetItem(m, I, ajM, ajL)
	a = m.M
	ajN = bh8
yY:
	ajO = 0
	if ajO <= ajN {
		goto yZ
	}
	ajP = 0
	d = ak
	e = ajP
	f = ajP
	g = as
	c = I
	h = 992
	i = ajO
	goto a
yX:
	bh9 = m.Env.PyObject_SetItem(m, I, ajM, ajL)
	a = m.M
	ajN = bh9
	goto yY
yZ:
	bia = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bib = m.G11
	ajQ = m.G1
	ajR = *(*int32)(unsafe.Add(a, uint32(ajQ)+uint32(_consts[392])))
	ajS = *(*int32)(unsafe.Add(a, uint32(ajQ)+uint32(_consts[27])))
	if bia != bib {
		goto y0
	}
	bic = m.Env.PyDict_SetItem(m, I, ajS, ajR)
	a = m.M
	ajT = bic
y1:
	vc = 0
	if vc <= ajT {
		goto y2
	}
	ajU = 0
	d = ak
	e = ajU
	f = ajU
	g = as
	c = I
	h = 993
	i = vc
	goto a
y0:
	bid = m.Env.PyObject_SetItem(m, I, ajS, ajR)
	a = m.M
	ajT = bid
	goto y1
y2:
	vd = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = vd
	if vd != 0 {
		goto y3
	}
	v9 = 0
	wa = vc
na:
	d = ak
	e = 0
	f = v9
	g = as
	c = I
	h = 998
	i = wa
	goto a
y3:
	ajV = m.G1
	bie = *(*int32)(unsafe.Add(a, uint32(ajV)+uint32(_consts[393])))
	bif = *(*int32)(unsafe.Add(a, uint32(ajV)+uint32(_consts[164])))
	big = m.Env.PyDict_SetItem(m, vd, bie, bif)
	a = m.M
	if big < 0 {
		goto nb
	}
	l5 = m.G1
	ve = 0
	bih = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[394])))
	bii = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[156])))
	bij = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[1])))
	bik = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[395])))
	ej = Fn1212(m, l5+692852, ve, bih, ve, bii, bij, bik)
	a = m.M
	if ej == ve {
		goto nb
	}
	bil = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ej)
	a = m.M
	vf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(ej)+76)) = vf
	ajW = *(*int32)(unsafe.Add(a, uint32(vf)))
	if 1073741823 < ajW {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(vf))) = ajW + 1
	vg = *(*int32)(unsafe.Add(a, uint32(b)+292))
	ajX = *(*int32)(unsafe.Add(a, uint32(vg)))
	if 1073741823 < ajX {
		goto cB
	}
	ajY = ajX + -1
	*(*int32)(unsafe.Add(a, uint32(vg))) = ajY
	if ajY != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, vg)
	a = m.M
cB:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	bim = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bin = m.G11
	bio = m.G1
	ajZ = *(*int32)(unsafe.Add(a, uint32(bio)+uint32(_consts[346])))
	if bim != bin {
		goto y4
	}
	bip = m.Env.PyDict_SetItem(m, I, ajZ, ej)
	a = m.M
	aj0 = bip
y5:
	if 0 <= aj0 {
		goto y6
	}
	v9 = 0
	wa = ej
	goto na
nb:
	aqE = 0
	v9 = aqE
	wa = aqE
	goto na
y4:
	biq = m.Env.PyObject_SetItem(m, I, ajZ, ej)
	a = m.M
	aj0 = biq
	goto y5
y6:
	aj1 = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < aj1 {
		goto nc
	}
	aj2 = aj1 + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = aj2
	if aj2 != 0 {
		goto nc
	}
	m.Env.X_Py_Dealloc(m, ej)
	a = m.M
nc:
	fI = m.Env.PyDict_New(m)
	a = m.M
	if fI == 0 {
		goto nd
	}
	aj3 = m.G1
	bir = *(*int32)(unsafe.Add(a, uint32(aj3)+uint32(_consts[154])))
	bis = *(*int32)(unsafe.Add(a, uint32(aj3)+uint32(_consts[178])))
	bit = m.Env.PyDict_SetItem(m, fI, bir, bis)
	a = m.M
	if bit < 0 {
		goto ne
	}
	l6 = m.G1
	biu = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[396])))
	aj4 = 0
	biv = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[156])))
	biw = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[1])))
	bix = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[397])))
	vh = Fn1212(m, l6+692868, 2, biu, aj4, biv, biw, bix)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = vh
	if vh == aj4 {
		goto ne
	}
	biy = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vh)
	a = m.M
	biz = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(biz)+76)) = fI
	l7 = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < l7 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = l7 + 1
	if l7 == 1073741823 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(fI))) = l7
	if l7 != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
cC:
	biA = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hD = Fn1218(m, biA)
	a = m.M
	if hD == 0 {
		goto nd
	}
	vi = *(*int32)(unsafe.Add(a, uint32(b)+292))
	aj5 = *(*int32)(unsafe.Add(a, uint32(vi)))
	if 1073741823 < aj5 {
		goto nf
	}
	aj6 = aj5 + -1
	*(*int32)(unsafe.Add(a, uint32(vi))) = aj6
	if aj6 != 0 {
		goto nf
	}
	m.Env.X_Py_Dealloc(m, vi)
	a = m.M
nf:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	biB = *(*int32)(unsafe.Add(a, uint32(I)+4))
	biC = m.G11
	biD = m.G1
	aj7 = *(*int32)(unsafe.Add(a, uint32(biD)+uint32(_consts[181])))
	if biB != biC {
		goto y7
	}
	biE = m.Env.PyDict_SetItem(m, I, aj7, hD)
	a = m.M
	aj8 = biE
y8:
	if 0 <= aj8 {
		goto y9
	}
	aqC = 0
	aqD = hD
za:
	d = ak
	e = 0
	f = aqC
	g = as
	c = I
	h = 1003
	i = aqD
	goto a
nd:
	v8 = 0
	d = ak
	e = v8
	f = v8
	g = as
	c = I
	h = 1003
	i = v8
	goto a
ne:
	aqC = 0
	aqD = fI
	goto za
y7:
	biF = m.Env.PyObject_SetItem(m, I, aj7, hD)
	a = m.M
	aj8 = biF
	goto y8
y9:
	aj9 = *(*int32)(unsafe.Add(a, uint32(hD)))
	if 1073741823 < aj9 {
		goto ng
	}
	aka = aj9 + -1
	*(*int32)(unsafe.Add(a, uint32(hD))) = aka
	if aka != 0 {
		goto ng
	}
	m.Env.X_Py_Dealloc(m, hD)
	a = m.M
ng:
	akb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = akb
	fJ = m.Env.PyDict_New(m)
	a = m.M
	if fJ == akb {
		goto nh
	}
	akc = m.G1
	biG = *(*int32)(unsafe.Add(a, uint32(akc)+uint32(_consts[154])))
	biH = *(*int32)(unsafe.Add(a, uint32(akc)+uint32(_consts[164])))
	biI = m.Env.PyDict_SetItem(m, fJ, biG, biH)
	a = m.M
	if biI < 0 {
		goto ni
	}
	l8 = m.G1
	vj = 0
	biJ = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[398])))
	biK = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[156])))
	biL = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[1])))
	biM = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[399])))
	vk = Fn1212(m, l8+692884, vj, biJ, vj, biK, biL, biM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = vk
	if vk == vj {
		goto ni
	}
	biN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vk)
	a = m.M
	biO = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(biO)+76)) = fJ
	l9 = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if 1073741823 < l9 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = l9 + 1
	if l9 == 1073741823 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(fJ))) = l9
	if l9 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, fJ)
	a = m.M
cD:
	biP = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = biP
	biQ = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = biQ
	biR = m.G1
	biS = *(*int32)(unsafe.Add(a, uint32(biR)+uint32(_consts[400])))
	akd = 0
	hE = Fn1211(m, biS, b+68, -2147483647, akd)
	a = m.M
	biT = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn1174(m, biT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = akd
	vl = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ake = *(*int32)(unsafe.Add(a, uint32(vl)))
	if 1073741823 < ake {
		goto nj
	}
	akf = ake + -1
	*(*int32)(unsafe.Add(a, uint32(vl))) = akf
	if akf != 0 {
		goto nj
	}
	m.Env.X_Py_Dealloc(m, vl)
	a = m.M
nj:
	akg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = akg
	if hE == akg {
		goto nh
	}
	biU = *(*int32)(unsafe.Add(a, uint32(I)+4))
	biV = m.G11
	biW = m.G1
	akh = *(*int32)(unsafe.Add(a, uint32(biW)+uint32(_consts[401])))
	if biU != biV {
		goto zb
	}
	biX = m.Env.PyDict_SetItem(m, I, akh, hE)
	a = m.M
	aki = biX
zc:
	if 0 <= aki {
		goto zd
	}
	aqA = 0
	aqB = hE
ze:
	d = ak
	e = 0
	f = aqA
	g = as
	c = I
	h = 1013
	i = aqB
	goto a
nh:
	aqz = 0
	aqA = aqz
	aqB = aqz
	goto ze
ni:
	aqy = 0
	d = ak
	e = fJ
	f = aqy
	g = as
	c = I
	h = 1013
	i = aqy
	goto a
zb:
	biY = m.Env.PyObject_SetItem(m, I, akh, hE)
	a = m.M
	aki = biY
	goto zc
zd:
	akj = *(*int32)(unsafe.Add(a, uint32(hE)))
	if 1073741823 < akj {
		goto nk
	}
	akk = akj + -1
	*(*int32)(unsafe.Add(a, uint32(hE))) = akk
	if akk != 0 {
		goto nk
	}
	m.Env.X_Py_Dealloc(m, hE)
	a = m.M
nk:
	ek = m.Env.PyDict_New(m)
	a = m.M
	if ek == 0 {
		goto nl
	}
	akl = m.G1
	biZ = *(*int32)(unsafe.Add(a, uint32(akl)+uint32(_consts[393])))
	bi0 = *(*int32)(unsafe.Add(a, uint32(akl)+uint32(_consts[164])))
	bi1 = m.Env.PyDict_SetItem(m, ek, biZ, bi0)
	a = m.M
	if bi1 < 0 {
		goto cE
	}
	akm = m.G1
	bi2 = *(*int32)(unsafe.Add(a, uint32(akm)+uint32(_consts[154])))
	bi3 = *(*int32)(unsafe.Add(a, uint32(akm)+uint32(_consts[164])))
	bi4 = m.Env.PyDict_SetItem(m, ek, bi2, bi3)
	a = m.M
	if bi4 < 0 {
		goto cE
	}
	ma = m.G1
	bi5 = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[402])))
	akn = 0
	bi6 = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[156])))
	bi7 = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[1])))
	bi8 = *(*int32)(unsafe.Add(a, uint32(ma)+uint32(_consts[403])))
	vm = Fn1212(m, ma+692900, 2, bi5, akn, bi6, bi7, bi8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = vm
	if vm == akn {
		goto cE
	}
	bi9 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vm)
	a = m.M
	bja = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(bja)+76)) = ek
	mb = *(*int32)(unsafe.Add(a, uint32(ek)))
	if 1073741823 < mb {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = mb + 1
	if mb == 1073741823 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = mb
	if mb != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
cF:
	bjb = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hF = Fn1218(m, bjb)
	a = m.M
	if hF == 0 {
		goto nl
	}
	vn = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ako = *(*int32)(unsafe.Add(a, uint32(vn)))
	if 1073741823 < ako {
		goto nm
	}
	akp = ako + -1
	*(*int32)(unsafe.Add(a, uint32(vn))) = akp
	if akp != 0 {
		goto nm
	}
	m.Env.X_Py_Dealloc(m, vn)
	a = m.M
nm:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	bjc = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bjd = m.G11
	bje = m.G1
	akq = *(*int32)(unsafe.Add(a, uint32(bje)+uint32(_consts[404])))
	if bjc != bjd {
		goto zf
	}
	bjf = m.Env.PyDict_SetItem(m, I, akq, hF)
	a = m.M
	akr = bjf
zg:
	if 0 <= akr {
		goto zh
	}
	aqw = 0
	aqx = hF
zi:
	d = ak
	e = 0
	f = aqw
	g = as
	c = I
	h = 1018
	i = aqx
	goto a
nl:
	v7 = 0
	d = ak
	e = v7
	f = v7
	g = as
	c = I
	h = 1018
	i = v7
	goto a
cE:
	aqw = 0
	aqx = ek
	goto zi
zf:
	bjg = m.Env.PyObject_SetItem(m, I, akq, hF)
	a = m.M
	akr = bjg
	goto zg
zh:
	aks = *(*int32)(unsafe.Add(a, uint32(hF)))
	if 1073741823 < aks {
		goto nn
	}
	akt = aks + -1
	*(*int32)(unsafe.Add(a, uint32(hF))) = akt
	if akt != 0 {
		goto nn
	}
	m.Env.X_Py_Dealloc(m, hF)
	a = m.M
nn:
	el = m.Env.PyDict_New(m)
	a = m.M
	if el == 0 {
		goto no
	}
	aku = m.G1
	bjh = *(*int32)(unsafe.Add(a, uint32(aku)+uint32(_consts[393])))
	bji = *(*int32)(unsafe.Add(a, uint32(aku)+uint32(_consts[164])))
	bjj = m.Env.PyDict_SetItem(m, el, bjh, bji)
	a = m.M
	if bjj < 0 {
		goto cG
	}
	akv = m.G1
	bjk = *(*int32)(unsafe.Add(a, uint32(akv)+uint32(_consts[154])))
	bjl = *(*int32)(unsafe.Add(a, uint32(akv)+uint32(_consts[164])))
	bjm = m.Env.PyDict_SetItem(m, el, bjk, bjl)
	a = m.M
	if bjm < 0 {
		goto cG
	}
	mc = m.G1
	bjn = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[405])))
	akw = 0
	bjo = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[156])))
	bjp = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[1])))
	bjq = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[406])))
	vo = Fn1212(m, mc+692916, 2, bjn, akw, bjo, bjp, bjq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = vo
	if vo == akw {
		goto cG
	}
	bjr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vo)
	a = m.M
	bjs = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(bjs)+76)) = el
	md = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < md {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = md + 1
	if md == 1073741823 {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = md
	if md != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
cH:
	bjt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hG = Fn1218(m, bjt)
	a = m.M
	if hG == 0 {
		goto no
	}
	vp = *(*int32)(unsafe.Add(a, uint32(b)+296))
	akx = *(*int32)(unsafe.Add(a, uint32(vp)))
	if 1073741823 < akx {
		goto np
	}
	aky = akx + -1
	*(*int32)(unsafe.Add(a, uint32(vp))) = aky
	if aky != 0 {
		goto np
	}
	m.Env.X_Py_Dealloc(m, vp)
	a = m.M
np:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	bju = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bjv = m.G11
	bjw = m.G1
	akz = *(*int32)(unsafe.Add(a, uint32(bjw)+uint32(_consts[407])))
	if bju != bjv {
		goto zj
	}
	bjx = m.Env.PyDict_SetItem(m, I, akz, hG)
	a = m.M
	akA = bjx
zk:
	if 0 <= akA {
		goto zl
	}
	aqu = 0
	aqv = hG
zm:
	d = ak
	e = 0
	f = aqu
	g = as
	c = I
	h = 1024
	i = aqv
	goto a
no:
	v6 = 0
	d = ak
	e = v6
	f = v6
	g = as
	c = I
	h = 1024
	i = v6
	goto a
cG:
	aqu = 0
	aqv = el
	goto zm
zj:
	bjy = m.Env.PyObject_SetItem(m, I, akz, hG)
	a = m.M
	akA = bjy
	goto zk
zl:
	akB = *(*int32)(unsafe.Add(a, uint32(hG)))
	if 1073741823 < akB {
		goto nq
	}
	akC = akB + -1
	*(*int32)(unsafe.Add(a, uint32(hG))) = akC
	if akC != 0 {
		goto nq
	}
	m.Env.X_Py_Dealloc(m, hG)
	a = m.M
nq:
	em = m.Env.PyDict_New(m)
	a = m.M
	if em == 0 {
		goto nr
	}
	akD = m.G1
	bjz = *(*int32)(unsafe.Add(a, uint32(akD)+uint32(_consts[393])))
	bjA = *(*int32)(unsafe.Add(a, uint32(akD)+uint32(_consts[408])))
	bjB = m.Env.PyDict_SetItem(m, em, bjz, bjA)
	a = m.M
	if bjB < 0 {
		goto cI
	}
	akE = m.G1
	bjC = *(*int32)(unsafe.Add(a, uint32(akE)+uint32(_consts[154])))
	bjD = *(*int32)(unsafe.Add(a, uint32(akE)+uint32(_consts[408])))
	bjE = m.Env.PyDict_SetItem(m, em, bjC, bjD)
	a = m.M
	if bjE < 0 {
		goto cI
	}
	me = m.G1
	bjF = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[409])))
	akF = 0
	bjG = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[156])))
	bjH = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[1])))
	bjI = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[410])))
	vq = Fn1212(m, me+692932, 2, bjF, akF, bjG, bjH, bjI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = vq
	if vq == akF {
		goto cI
	}
	bjJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vq)
	a = m.M
	bjK = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(bjK)+76)) = em
	mf = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741823 < mf {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = mf + 1
	if mf == 1073741823 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(em))) = mf
	if mf != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, em)
	a = m.M
cJ:
	bjL = *(*int32)(unsafe.Add(a, uint32(b)+296))
	hH = Fn1218(m, bjL)
	a = m.M
	if hH == 0 {
		goto nr
	}
	vr = *(*int32)(unsafe.Add(a, uint32(b)+296))
	akG = *(*int32)(unsafe.Add(a, uint32(vr)))
	if 1073741823 < akG {
		goto ns
	}
	akH = akG + -1
	*(*int32)(unsafe.Add(a, uint32(vr))) = akH
	if akH != 0 {
		goto ns
	}
	m.Env.X_Py_Dealloc(m, vr)
	a = m.M
ns:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	bjM = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bjN = m.G11
	bjO = m.G1
	akI = *(*int32)(unsafe.Add(a, uint32(bjO)+uint32(_consts[411])))
	if bjM != bjN {
		goto zn
	}
	bjP = m.Env.PyDict_SetItem(m, I, akI, hH)
	a = m.M
	akJ = bjP
zo:
	if 0 <= akJ {
		goto zp
	}
	aqs = 0
	aqt = hH
zq:
	d = ak
	e = 0
	f = aqs
	g = as
	c = I
	h = 1044
	i = aqt
	goto a
nr:
	v5 = 0
	d = ak
	e = v5
	f = v5
	g = as
	c = I
	h = 1044
	i = v5
	goto a
cI:
	aqs = 0
	aqt = em
	goto zq
zn:
	bjQ = m.Env.PyObject_SetItem(m, I, akI, hH)
	a = m.M
	akJ = bjQ
	goto zo
zp:
	akK = *(*int32)(unsafe.Add(a, uint32(hH)))
	if 1073741823 < akK {
		goto nt
	}
	akL = akK + -1
	*(*int32)(unsafe.Add(a, uint32(hH))) = akL
	if akL != 0 {
		goto nt
	}
	m.Env.X_Py_Dealloc(m, hH)
	a = m.M
nt:
	akM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = akM
	vs = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = vs
	if vs == akM {
		goto ah
	}
	akN = m.G1
	bjR = *(*int32)(unsafe.Add(a, uint32(akN)+uint32(_consts[393])))
	bjS = *(*int32)(unsafe.Add(a, uint32(akN)+uint32(_consts[164])))
	bjT = m.Env.PyDict_SetItem(m, vs, bjR, bjS)
	a = m.M
	if bjT < 0 {
		goto ah
	}
	akO = m.G1
	bjU = *(*int32)(unsafe.Add(a, uint32(b)+292))
	bjV = *(*int32)(unsafe.Add(a, uint32(akO)+uint32(_consts[154])))
	bjW = *(*int32)(unsafe.Add(a, uint32(akO)+uint32(_consts[376])))
	bjX = m.Env.PyDict_SetItem(m, bjU, bjV, bjW)
	a = m.M
	if bjX < 0 {
		goto ah
	}
	mg = m.G1
	bjY = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[412])))
	akP = 0
	bjZ = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[156])))
	bj0 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[1])))
	bj1 = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[413])))
	hI = Fn1212(m, mg+692948, 1, bjY, akP, bjZ, bj0, bj1)
	a = m.M
	if hI == akP {
		goto ah
	}
	bj2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hI)
	a = m.M
	vt = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(hI)+76)) = vt
	akQ = *(*int32)(unsafe.Add(a, uint32(vt)))
	if 1073741823 < akQ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(vt))) = akQ + 1
	vu = *(*int32)(unsafe.Add(a, uint32(b)+292))
	akR = *(*int32)(unsafe.Add(a, uint32(vu)))
	if 1073741823 < akR {
		goto cK
	}
	akS = akR + -1
	*(*int32)(unsafe.Add(a, uint32(vu))) = akS
	if akS != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, vu)
	a = m.M
cK:
	vv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = vv
	bj3 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bj3
	bj4 = m.G1
	bj5 = *(*int32)(unsafe.Add(a, uint32(bj4)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hI
	hJ = Fn1211(m, bj5, b+68, -2147483647, vv)
	a = m.M
	bj6 = *(*int32)(unsafe.Add(a, uint32(b)+296))
	Fn1174(m, bj6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = vv
	akT = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1073741823 < akT {
		goto nu
	}
	akU = akT + -1
	*(*int32)(unsafe.Add(a, uint32(hI))) = akU
	if akU != 0 {
		goto nu
	}
	m.Env.X_Py_Dealloc(m, hI)
	a = m.M
nu:
	if hJ == 0 {
		goto ah
	}
	bj7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bj8 = m.G11
	bj9 = m.G1
	akV = *(*int32)(unsafe.Add(a, uint32(bj9)+uint32(_consts[414])))
	if bj7 != bj8 {
		goto zr
	}
	bka = m.Env.PyDict_SetItem(m, I, akV, hJ)
	a = m.M
	akW = bka
zs:
	if 0 <= akW {
		goto zt
	}
	aqq = 0
	aqr = hJ
zu:
	d = ak
	e = 0
	f = aqq
	g = as
	c = I
	h = 1066
	i = aqr
	goto a
ah:
	aqp = 0
	aqq = aqp
	aqr = aqp
	goto zu
zr:
	bkb = m.Env.PyObject_SetItem(m, I, akV, hJ)
	a = m.M
	akW = bkb
	goto zs
zt:
	akX = *(*int32)(unsafe.Add(a, uint32(hJ)))
	if 1073741823 < akX {
		goto nv
	}
	akY = akX + -1
	*(*int32)(unsafe.Add(a, uint32(hJ))) = akY
	if akY != 0 {
		goto nv
	}
	m.Env.X_Py_Dealloc(m, hJ)
	a = m.M
nv:
	bkc = m.G1
	bkd = *(*int32)(unsafe.Add(a, uint32(bkc)+uint32(_consts[128])))
	vw = 0
	hK = Fn1217(m, as, bkd, ak, I, vw, vw)
	a = m.M
	if hK == vw {
		goto B
	}
	bke = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hK)
	a = m.M
	akZ = m.G1
	bkf = *(*int32)(unsafe.Add(a, uint32(akZ)+uint32(_consts[1])))
	bkg = *(*int32)(unsafe.Add(a, uint32(akZ)+uint32(_consts[128])))
	bkh = m.Env.PyDict_SetItem(m, bkf, bkg, hK)
	a = m.M
	if !(0 <= bkh) {
		aqG = 0
		aqH = hK
		goto m9
	}
	ak0 = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 1073741823 < ak0 {
		goto nw
	}
	ak1 = ak0 + -1
	*(*int32)(unsafe.Add(a, uint32(hK))) = ak1
	if ak1 != 0 {
		goto nw
	}
	m.Env.X_Py_Dealloc(m, hK)
	a = m.M
nw:
	ak2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ak2 {
		goto nx
	}
	ak3 = ak2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ak3
	if ak3 != 0 {
		goto nx
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
nx:
	ak4 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ak4 {
		goto ny
	}
	ak5 = ak4 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = ak5
	if ak5 != 0 {
		goto ny
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
ny:
	ak6 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ak6 {
		goto nz
	}
	ak7 = ak6 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ak7
	if ak7 != 0 {
		goto nz
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
nz:
	ak8 = 1
	aH = m.Env.X_PyDict_NewPresized(m, int32(13))
	a = m.M
	if aH == 0 {
		aP = 1082
		aQ = ak8
		goto j
	}
	ak9 = m.G1
	bki = *(*int32)(unsafe.Add(a, uint32(ak9)+uint32(_consts[415])))
	bkj = *(*int32)(unsafe.Add(a, uint32(ak9)+uint32(_consts[292])))
	bkk = m.Env.PyDict_SetItem(m, aH, bki, bkj)
	a = m.M
	if bkk < 0 {
		goto s
	}
	ala = m.G1
	bkl = *(*int32)(unsafe.Add(a, uint32(ala)+uint32(_consts[416])))
	bkm = *(*int32)(unsafe.Add(a, uint32(ala)+uint32(_consts[417])))
	bkn = m.Env.PyDict_SetItem(m, aH, bkl, bkm)
	a = m.M
	if bkn < 0 {
		goto s
	}
	alb = m.G1
	bko = *(*int32)(unsafe.Add(a, uint32(alb)+uint32(_consts[418])))
	bkp = *(*int32)(unsafe.Add(a, uint32(alb)+uint32(_consts[419])))
	bkq = m.Env.PyDict_SetItem(m, aH, bko, bkp)
	a = m.M
	if bkq < 0 {
		goto s
	}
	alc = m.G1
	bkr = *(*int32)(unsafe.Add(a, uint32(alc)+uint32(_consts[420])))
	bks = *(*int32)(unsafe.Add(a, uint32(alc)+uint32(_consts[421])))
	bkt = m.Env.PyDict_SetItem(m, aH, bkr, bks)
	a = m.M
	if bkt < 0 {
		goto s
	}
	ald = m.G1
	bku = *(*int32)(unsafe.Add(a, uint32(ald)+uint32(_consts[422])))
	bkv = *(*int32)(unsafe.Add(a, uint32(ald)+uint32(_consts[423])))
	bkw = m.Env.PyDict_SetItem(m, aH, bku, bkv)
	a = m.M
	if bkw < 0 {
		goto s
	}
	ale = m.G1
	bkx = *(*int32)(unsafe.Add(a, uint32(ale)+uint32(_consts[424])))
	bky = *(*int32)(unsafe.Add(a, uint32(ale)+uint32(_consts[425])))
	bkz = m.Env.PyDict_SetItem(m, aH, bkx, bky)
	a = m.M
	if bkz < 0 {
		goto s
	}
	alf = m.G1
	bkA = *(*int32)(unsafe.Add(a, uint32(alf)+uint32(_consts[426])))
	bkB = *(*int32)(unsafe.Add(a, uint32(alf)+uint32(_consts[427])))
	bkC = m.Env.PyDict_SetItem(m, aH, bkA, bkB)
	a = m.M
	if bkC < 0 {
		goto s
	}
	alg = m.G1
	bkD = *(*int32)(unsafe.Add(a, uint32(alg)+uint32(_consts[428])))
	bkE = *(*int32)(unsafe.Add(a, uint32(alg)+uint32(_consts[429])))
	bkF = m.Env.PyDict_SetItem(m, aH, bkD, bkE)
	a = m.M
	if bkF < 0 {
		goto s
	}
	alh = m.G1
	bkG = *(*int32)(unsafe.Add(a, uint32(alh)+uint32(_consts[430])))
	bkH = *(*int32)(unsafe.Add(a, uint32(alh)+uint32(_consts[431])))
	bkI = m.Env.PyDict_SetItem(m, aH, bkG, bkH)
	a = m.M
	if bkI < 0 {
		goto s
	}
	ali = m.G1
	bkJ = *(*int32)(unsafe.Add(a, uint32(ali)+uint32(_consts[432])))
	bkK = *(*int32)(unsafe.Add(a, uint32(ali)+uint32(_consts[433])))
	bkL = m.Env.PyDict_SetItem(m, aH, bkJ, bkK)
	a = m.M
	if bkL < 0 {
		goto s
	}
	alj = m.G1
	bkM = *(*int32)(unsafe.Add(a, uint32(alj)+uint32(_consts[434])))
	bkN = *(*int32)(unsafe.Add(a, uint32(alj)+uint32(_consts[435])))
	bkO = m.Env.PyDict_SetItem(m, aH, bkM, bkN)
	a = m.M
	if bkO < 0 {
		goto s
	}
	alk = m.G1
	bkP = *(*int32)(unsafe.Add(a, uint32(alk)+uint32(_consts[436])))
	bkQ = *(*int32)(unsafe.Add(a, uint32(alk)+uint32(_consts[437])))
	bkR = m.Env.PyDict_SetItem(m, aH, bkP, bkQ)
	a = m.M
	if bkR < 0 {
		goto s
	}
	all = m.G1
	bkS = *(*int32)(unsafe.Add(a, uint32(all)+uint32(_consts[438])))
	bkT = *(*int32)(unsafe.Add(a, uint32(all)+uint32(_consts[439])))
	bkU = m.Env.PyDict_SetItem(m, aH, bkS, bkT)
	a = m.M
	if bkU < 0 {
		goto s
	}
	alm = 0
	aln = m.G1
	bkV = *(*int32)(unsafe.Add(a, uint32(aln)+uint32(_consts[1])))
	bkW = *(*int32)(unsafe.Add(a, uint32(aln)+uint32(_consts[440])))
	bkX = m.Env.PyDict_SetItem(m, bkV, bkW, aH)
	a = m.M
	if alm <= bkX {
		goto zv
	}
	vx = 0
	B = vx
	C = vx
	D = vx
	E = aH
	F = 1081
	G = alm
	goto e
s:
	aqo = 0
	aC = aqo
	aD = aqo
	aE = aH
	aF = 1082
	goto i
zv:
	alo = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < alo {
		goto nA
	}
	alp = alo + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = alp
	if alp != 0 {
		goto nA
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
nA:
	bkY = m.G1
	bkZ = *(*int32)(unsafe.Add(a, uint32(bkY)+uint32(_consts[440])))
	fK = Fn1209(m, bkZ)
	a = m.M
	if fK == 0 {
		aP = 1096
		aQ = ak8
		goto j
	}
	bk0 = m.G1
	alq = *(*int32)(unsafe.Add(a, uint32(bk0)+uint32(_consts[441])))
	bk1 = *(*int32)(unsafe.Add(a, uint32(fK)+4))
	alr = *(*int32)(unsafe.Add(a, uint32(bk1)+72))
	if alr == 0 {
		goto zw
	}
	bk2 = m.T0[alr].(func(*base.Module, int32, int32) int32)(m, fK, alq)
	a = m.M
	hL = bk2
zx:
	if hL != 0 {
		goto zy
	}
	vy = 0
	p = vy
	q = vy
	r = fK
	s = 1096
	t = vy
	goto c
zw:
	bk3 = m.Env.PyObject_GetAttr(m, fK, alq)
	a = m.M
	hL = bk3
	goto zx
zy:
	als = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < als {
		goto nB
	}
	alt = als + -1
	*(*int32)(unsafe.Add(a, uint32(fK))) = alt
	if alt != 0 {
		goto nB
	}
	m.Env.X_Py_Dealloc(m, fK)
	a = m.M
nB:
	hM = m.Env.PyDict_New(m)
	a = m.M
	if hM != 0 {
		goto zz
	}
	ew = 0
I:
	aqi = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(aqi)+uint32(_consts[12])))
	bqB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aqi)+uint32(_consts[12]))) = bqB
	aqj = *(*int32)(unsafe.Add(a, uint32(v3)))
	if 1073741823 < aqj {
		goto nC
	}
	aqk = aqj + -1
	*(*int32)(unsafe.Add(a, uint32(v3))) = aqk
	if aqk != 0 {
		goto nC
	}
	m.Env.X_Py_Dealloc(m, v3)
	a = m.M
nC:
	aql = m.G1
	v4 = *(*int32)(unsafe.Add(a, uint32(aql)+uint32(_consts[13])))
	bqC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aql)+uint32(_consts[13]))) = bqC
	aqm = *(*int32)(unsafe.Add(a, uint32(v4)))
	if 1073741823 < aqm {
		goto nD
	}
	aqn = aqm + -1
	*(*int32)(unsafe.Add(a, uint32(v4))) = aqn
	if aqn != 0 {
		goto nD
	}
	m.Env.X_Py_Dealloc(m, v4)
	a = m.M
nD:
	n3 = ew
	n4 = hM
	n5 = 1096
	n6 = hL
	goto bH
zz:
	mh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = mh
	bk4 = m.G1
	bk5 = *(*int32)(unsafe.Add(a, uint32(bk4)+uint32(_consts[440])))
	nR = Fn1209(m, bk5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = nR
	if nR == mh {
		ew = mh
		goto I
	}
	bk6 = m.G5
	if nR == bk6 {
		alu = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = alu + 16426
		bk7 = m.G4
		bk8 = *(*int32)(unsafe.Add(a, uint32(bk7)))
		bk9 = m.Env.PyErr_Format(m, bk8, alu+104538, b)
		a = m.M
		ew = mh
		goto I
	}
	bla = m.G1
	blb = *(*int32)(unsafe.Add(a, uint32(bla)+uint32(_consts[442])))
	alv = Fn1219(m, nR, blb, b+288, b+284)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = alv
	if alv == 0 {
		ew = mh
		goto I
	}
	vz = *(*int32)(unsafe.Add(a, uint32(b)+296))
	alw = *(*int32)(unsafe.Add(a, uint32(vz)))
	if 1073741823 < alw {
		goto nE
	}
	alx = alw + -1
	*(*int32)(unsafe.Add(a, uint32(vz))) = alx
	if alx != 0 {
		goto nE
	}
	m.Env.X_Py_Dealloc(m, vz)
	a = m.M
nE:
	aly = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = aly
	en = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = aly
	blc = *(*int32)(unsafe.Add(a, uint32(b)+284))
	bld = *(*int32)(unsafe.Add(a, uint32(b)+288))
nF:
	ble = Fn1220(m, en, bld, b+300, b+292, b+296, blc)
	a = m.M
	switch ble + 1 {
	case 0:
		ew = en
		goto I
	case 1:
		goto zA
	default:
	}
	alz = m.G1
	vA = *(*int32)(unsafe.Add(a, uint32(alz)+uint32(_consts[12])))
	blf = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(alz)+uint32(_consts[12]))) = blf
	alA = *(*int32)(unsafe.Add(a, uint32(vA)))
	if 1073741823 < alA {
		goto nG
	}
	alB = alA + -1
	*(*int32)(unsafe.Add(a, uint32(vA))) = alB
	if alB != 0 {
		goto nG
	}
	m.Env.X_Py_Dealloc(m, vA)
	a = m.M
nG:
	alC = m.G1
	vB = *(*int32)(unsafe.Add(a, uint32(alC)+uint32(_consts[13])))
	blg = *(*int32)(unsafe.Add(a, uint32(b)+296))
	*(*int32)(unsafe.Add(a, uint32(alC)+uint32(_consts[13]))) = blg
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	alD = *(*int32)(unsafe.Add(a, uint32(vB)))
	if 1073741823 < alD {
		goto nH
	}
	alE = alD + -1
	*(*int32)(unsafe.Add(a, uint32(vB))) = alE
	if alE != 0 {
		goto nH
	}
	m.Env.X_Py_Dealloc(m, vB)
	a = m.M
nH:
	alF = m.G1
	blh = *(*int32)(unsafe.Add(a, uint32(alF)+uint32(_consts[443])))
	bli = *(*int32)(unsafe.Add(a, uint32(alF)+uint32(_consts[12])))
	alG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = alG
	alH = m.Env.PySequence_Contains(m, bli, blh)
	a = m.M
	if alH < alG {
		ew = en
		goto I
	}
	if alH != 0 {
		goto nF
	}
	blj = m.G1
	nS = *(*int32)(unsafe.Add(a, uint32(blj)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = nS
	alI = *(*int32)(unsafe.Add(a, uint32(nS)))
	if 1073741823 < alI {
		alJ = nS
		goto zB
	}
	*(*int32)(unsafe.Add(a, uint32(nS))) = alI + 1
	blk = *(*int32)(unsafe.Add(a, uint32(b)+292))
	alJ = blk
zB:
	nT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = nT
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = alJ
	bll = m.G1
	blm = *(*int32)(unsafe.Add(a, uint32(bll)+uint32(_consts[444])))
	bln = m.Env.PyObject_VectorcallMethod(m, blm, b+64, int32(-2147483647), nT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = bln
	blo = *(*int32)(unsafe.Add(a, uint32(b)+292))
	Fn1174(m, blo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = nT
	alK = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if alK == nT {
		ew = en
		goto I
	}
	vC = 0
	alL = Fn1221(m, alK, vC, vC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = alL
	if alL == vC {
		ew = en
		goto I
	}
	vD = *(*int32)(unsafe.Add(a, uint32(b)+296))
	alM = *(*int32)(unsafe.Add(a, uint32(vD)))
	if 1073741823 < alM {
		goto nI
	}
	alN = alM + -1
	*(*int32)(unsafe.Add(a, uint32(vD))) = alN
	if alN != 0 {
		goto nI
	}
	m.Env.X_Py_Dealloc(m, vD)
	a = m.M
nI:
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 0
	blp = m.G1
	blq = *(*int32)(unsafe.Add(a, uint32(b)+292))
	blr = *(*int32)(unsafe.Add(a, uint32(blp)+uint32(_consts[13])))
	bls = m.Env.PyDict_SetItem(m, hM, blq, blr)
	a = m.M
	if bls != 0 {
		ew = en
		goto I
	}
	vE = *(*int32)(unsafe.Add(a, uint32(b)+292))
	alO = *(*int32)(unsafe.Add(a, uint32(vE)))
	if 1073741823 < alO {
		goto nJ
	}
	alP = alO + -1
	*(*int32)(unsafe.Add(a, uint32(vE))) = alP
	if alP != 0 {
		goto nJ
	}
	m.Env.X_Py_Dealloc(m, vE)
	a = m.M
nJ:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	goto nF
zA:
	alQ = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < alQ {
		goto nK
	}
	alR = alQ + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = alR
	if alR != 0 {
		goto nK
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
nK:
	alS = m.G1
	vF = *(*int32)(unsafe.Add(a, uint32(alS)+uint32(_consts[12])))
	blt = m.G5
	*(*int32)(unsafe.Add(a, uint32(alS)+uint32(_consts[12]))) = blt
	alT = *(*int32)(unsafe.Add(a, uint32(vF)))
	if 1073741823 < alT {
		goto nL
	}
	alU = alT + -1
	*(*int32)(unsafe.Add(a, uint32(vF))) = alU
	if alU != 0 {
		goto nL
	}
	m.Env.X_Py_Dealloc(m, vF)
	a = m.M
nL:
	alV = m.G1
	vG = *(*int32)(unsafe.Add(a, uint32(alV)+uint32(_consts[13])))
	blu = m.G5
	*(*int32)(unsafe.Add(a, uint32(alV)+uint32(_consts[13]))) = blu
	alW = *(*int32)(unsafe.Add(a, uint32(vG)))
	if 1073741823 < alW {
		goto nM
	}
	alX = alW + -1
	*(*int32)(unsafe.Add(a, uint32(vG))) = alX
	if alX != 0 {
		goto nM
	}
	m.Env.X_Py_Dealloc(m, vG)
	a = m.M
nM:
	alY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = alY
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hM
	nU = Fn1211(m, hL, b+68, -2147483647, alY)
	a = m.M
	alZ = *(*int32)(unsafe.Add(a, uint32(hM)))
	if 1073741823 < alZ {
		goto nN
	}
	al0 = alZ + -1
	*(*int32)(unsafe.Add(a, uint32(hM))) = al0
	if al0 != 0 {
		goto nN
	}
	m.Env.X_Py_Dealloc(m, hM)
	a = m.M
nN:
	al1 = *(*int32)(unsafe.Add(a, uint32(hL)))
	if 1073741823 < al1 {
		goto nO
	}
	al2 = al1 + -1
	*(*int32)(unsafe.Add(a, uint32(hL))) = al2
	if al2 != 0 {
		goto nO
	}
	m.Env.X_Py_Dealloc(m, hL)
	a = m.M
nO:
	vH = 1
	al3 = 0
	if nU == 0 {
		k = 0
		j = b
		l = 1096
		n = al3
		o = vH
		goto b
	}
	al4 = *(*int32)(unsafe.Add(a, uint32(nU)))
	if 1073741823 < al4 {
		goto nP
	}
	al5 = al4 + -1
	*(*int32)(unsafe.Add(a, uint32(nU))) = al5
	if al5 != 0 {
		goto nP
	}
	m.Env.X_Py_Dealloc(m, nU)
	a = m.M
nP:
	blv = m.G1
	blw = *(*int32)(unsafe.Add(a, uint32(blv)+uint32(_consts[16])))
	fL = Fn1209(m, blw)
	a = m.M
	if fL == 0 {
		aqh = al3
		goto nQ
	}
	blx = m.G1
	al6 = *(*int32)(unsafe.Add(a, uint32(blx)+uint32(_consts[445])))
	bly = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	al7 = *(*int32)(unsafe.Add(a, uint32(bly)+72))
	if al7 == 0 {
		goto zC
	}
	blz = m.T0[al7].(func(*base.Module, int32, int32) int32)(m, fL, al6)
	a = m.M
	fM = blz
zD:
	if fM != 0 {
		goto zE
	}
	vI = 0
	p = vI
	q = vI
	r = fL
	s = 1097
	t = vI
	goto c
nQ:
	k = 0
	j = b
	l = 1097
	n = aqh
	o = vH
	goto b
zC:
	blA = m.Env.PyObject_GetAttr(m, fL, al6)
	a = m.M
	fM = blA
	goto zD
zE:
	al8 = *(*int32)(unsafe.Add(a, uint32(fL)))
	if 1073741823 < al8 {
		goto nR
	}
	al9 = al8 + -1
	*(*int32)(unsafe.Add(a, uint32(fL))) = al9
	if al9 != 0 {
		goto nR
	}
	m.Env.X_Py_Dealloc(m, fL)
	a = m.M
nR:
	blB = m.G1
	blC = *(*int32)(unsafe.Add(a, uint32(blB)+uint32(_consts[16])))
	fN = Fn1209(m, blC)
	a = m.M
	if fN == 0 {
		aqh = fM
		goto nQ
	}
	blD = m.G1
	ama = *(*int32)(unsafe.Add(a, uint32(blD)+uint32(_consts[446])))
	blE = *(*int32)(unsafe.Add(a, uint32(fN)+4))
	amb = *(*int32)(unsafe.Add(a, uint32(blE)+72))
	if amb == 0 {
		goto zF
	}
	blF = m.T0[amb].(func(*base.Module, int32, int32) int32)(m, fN, ama)
	a = m.M
	jI = blF
zG:
	if jI != 0 {
		goto zH
	}
	nV = 0
	d = nV
	e = nV
	f = nV
	g = fM
	c = fN
	h = 1097
	i = nV
	goto a
zF:
	blG = m.Env.PyObject_GetAttr(m, fN, ama)
	a = m.M
	jI = blG
	goto zG
zH:
	amc = *(*int32)(unsafe.Add(a, uint32(fN)))
	if 1073741823 < amc {
		goto nS
	}
	amd = amc + -1
	*(*int32)(unsafe.Add(a, uint32(fN))) = amd
	if amd != 0 {
		goto nS
	}
	m.Env.X_Py_Dealloc(m, fN)
	a = m.M
nS:
	ame = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ame
	blH = m.G1
	blI = *(*int32)(unsafe.Add(a, uint32(blH)+uint32(_consts[447])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = blI
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = jI
	jJ = Fn1211(m, fM, b+68, -2147483646, ame)
	a = m.M
	amf = *(*int32)(unsafe.Add(a, uint32(jI)))
	if 1073741823 < amf {
		goto nT
	}
	amg = amf + -1
	*(*int32)(unsafe.Add(a, uint32(jI))) = amg
	if amg != 0 {
		goto nT
	}
	m.Env.X_Py_Dealloc(m, jI)
	a = m.M
nT:
	amh = *(*int32)(unsafe.Add(a, uint32(fM)))
	if 1073741823 < amh {
		goto nU
	}
	ami = amh + -1
	*(*int32)(unsafe.Add(a, uint32(fM))) = ami
	if ami != 0 {
		goto nU
	}
	m.Env.X_Py_Dealloc(m, fM)
	a = m.M
nU:
	if jJ == 0 {
		aP = 1097
		aQ = vH
		goto j
	}
	amj = 0
	amk = m.G1
	blJ = *(*int32)(unsafe.Add(a, uint32(amk)+uint32(_consts[1])))
	blK = *(*int32)(unsafe.Add(a, uint32(amk)+uint32(_consts[448])))
	blL = m.Env.PyDict_SetItem(m, blJ, blK, jJ)
	a = m.M
	if !(amj <= blL) {
		vJ = 0
		B = vJ
		C = vJ
		D = vJ
		E = jJ
		F = 1097
		G = amj
		goto e
	}
	aml = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if 1073741823 < aml {
		goto nV
	}
	amm = aml + -1
	*(*int32)(unsafe.Add(a, uint32(jJ))) = amm
	if amm != 0 {
		goto nV
	}
	m.Env.X_Py_Dealloc(m, jJ)
	a = m.M
nV:
	blM = m.G28
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = blM
	dp = 1
	a3 = m.Env.PyTuple_FromArray(m, b+64, dp)
	a = m.M
	if a3 == 0 {
		aP = 1100
		aQ = dp
		goto j
	}
	amn = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < amn {
		goto zI
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = amn + 1
zI:
	at = Fn1213(m, a3)
	a = m.M
	if at != 0 {
		goto zJ
	}
	amo = 0
	am6 = a3
	am7 = amo
	am8 = a3
	am9 = amo
zK:
	B = am6
	C = am7
	D = 0
	E = am8
	F = 1100
	G = am9
	goto e
cL:
	B = aB
	C = at
	D = 0
	E = ep
	F = 1127
	G = aa
	goto e
cM:
	aqg = 0
	d = aqg
	e = at
	f = aqg
	g = aB
	c = eq
	h = 1145
	i = aa
	goto a
zL:
	ana = *(*int32)(unsafe.Add(a, uint32(hP)))
	if 1073741823 < ana {
		goto nW
	}
	anb = ana + -1
	*(*int32)(unsafe.Add(a, uint32(hP))) = anb
	if anb != 0 {
		goto nW
	}
	m.Env.X_Py_Dealloc(m, hP)
	a = m.M
nW:
	anc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < anc {
		goto nX
	}
	and = anc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = and
	if and != 0 {
		goto nX
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
nX:
	ane = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < ane {
		goto nY
	}
	anf = ane + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = anf
	if anf != 0 {
		goto nY
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
nY:
	ang = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < ang {
		goto nZ
	}
	anh = ang + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = anh
	if anh != 0 {
		goto nZ
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
nZ:
	ani = 1156
	mq = 0
	bmW = m.G1
	bmX = *(*int32)(unsafe.Add(a, uint32(bmW)+uint32(_consts[39])))
	dr = Fn1209(m, bmX)
	a = m.M
	if dr != 0 {
		goto zM
	}
	k = 0
	j = b
	l = ani
	n = mq
	o = dp
	goto b
zJ:
	amp = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < amp {
		goto n0
	}
	amq = amp + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = amq
	if amq != 0 {
		goto n0
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
n0:
	aB = Fn1214(m, 0, at)
	a = m.M
	if aB == 0 {
		aC = 0
		aD = at
		aE = a3
		aF = 1100
		goto i
	}
	amr = m.G1
	ams = *(*int32)(unsafe.Add(a, uint32(amr)+uint32(_consts[129])))
	amt = 0
	blN = *(*int32)(unsafe.Add(a, uint32(amr)+uint32(_consts[156])))
	aa = Fn1215(m, aB, at, ams, ams, amt, blN, amt)
	a = m.M
	if aa == 0 {
		aC = aB
		aD = at
		aE = a3
		aF = 1100
		goto i
	}
	if at == a3 {
		goto zN
	}
	blO = m.G1
	blP = m.Env.PyDict_SetItemString(m, aa, blO+84701, a3)
	a = m.M
	if blP < 0 {
		am5 = a3
		goto n1
	}
zN:
	amu = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < amu {
		goto n2
	}
	amv = amu + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = amv
	if amv != 0 {
		goto n2
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
n2:
	eo = m.Env.PyDict_New(m)
	a = m.M
	if eo != 0 {
		goto zO
	}
	T = b
	U = 1101
	V = aB
	S = aa
	W = at
	goto g
n1:
	am6 = aB
	am7 = at
	am8 = am5
	am9 = aa
	goto zK
zO:
	amw = m.G1
	blQ = *(*int32)(unsafe.Add(a, uint32(amw)+uint32(_consts[154])))
	blR = *(*int32)(unsafe.Add(a, uint32(amw)+uint32(_consts[178])))
	blS = m.Env.PyDict_SetItem(m, eo, blQ, blR)
	a = m.M
	if blS < 0 {
		vK = eo
		goto cN
	}
	mi = m.G1
	blT = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[449])))
	amx = 0
	blU = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[156])))
	blV = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[1])))
	blW = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[450])))
	fO = Fn1212(m, mi+692964, 2, blT, amx, blU, blV, blW)
	a = m.M
	if fO == amx {
		vK = eo
		goto cN
	}
	blX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fO)+76)) = eo
	mj = *(*int32)(unsafe.Add(a, uint32(eo)))
	if 1073741823 < mj {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = mj + 1
	if mj == 1073741823 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = mj
	if mj != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, eo)
	a = m.M
cO:
	hN = Fn1218(m, fO)
	a = m.M
	if hN != 0 {
		goto zP
	}
	amy = 0
	d = amy
	e = at
	f = amy
	g = aB
	c = fO
	h = 1101
	i = aa
	goto a
zQ:
	amD = *(*int32)(unsafe.Add(a, uint32(hN)))
	if 1073741823 < amD {
		goto n3
	}
	amE = amD + -1
	*(*int32)(unsafe.Add(a, uint32(hN))) = amE
	if amE != 0 {
		goto n3
	}
	m.Env.X_Py_Dealloc(m, hN)
	a = m.M
n3:
	cZ = m.Env.PyDict_New(m)
	a = m.M
	if cZ != 0 {
		goto zR
	}
	T = b
	U = 1105
	V = aB
	S = aa
	W = at
	goto g
cN:
	B = aB
	C = at
	D = 0
	E = vK
	F = 1101
	G = aa
	goto e
zP:
	amz = *(*int32)(unsafe.Add(a, uint32(fO)))
	if 1073741823 < amz {
		goto n4
	}
	amA = amz + -1
	*(*int32)(unsafe.Add(a, uint32(fO))) = amA
	if amA != 0 {
		goto n4
	}
	m.Env.X_Py_Dealloc(m, fO)
	a = m.M
n4:
	blY = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	blZ = m.G11
	bl0 = m.G1
	amB = *(*int32)(unsafe.Add(a, uint32(bl0)+uint32(_consts[181])))
	if blY != blZ {
		goto zS
	}
	bl1 = m.Env.PyDict_SetItem(m, aa, amB, hN)
	a = m.M
	amC = bl1
zT:
	if 0 <= amC {
		goto zQ
	}
	vK = hN
	goto cN
zS:
	bl2 = m.Env.PyObject_SetItem(m, aa, amB, hN)
	a = m.M
	amC = bl2
	goto zT
zR:
	amF = m.G1
	bl3 = *(*int32)(unsafe.Add(a, uint32(amF)+uint32(_consts[243])))
	bl4 = *(*int32)(unsafe.Add(a, uint32(amF)+uint32(_consts[141])))
	bl5 = m.Env.PyDict_SetItem(m, cZ, bl3, bl4)
	a = m.M
	if bl5 < 0 {
		nW = cZ
		goto aF
	}
	amG = m.G1
	bl6 = *(*int32)(unsafe.Add(a, uint32(amG)+uint32(_consts[154])))
	bl7 = *(*int32)(unsafe.Add(a, uint32(amG)+uint32(_consts[451])))
	bl8 = m.Env.PyDict_SetItem(m, cZ, bl6, bl7)
	a = m.M
	if bl8 < 0 {
		nW = cZ
		goto aF
	}
	mk = m.G1
	bl9 = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[452])))
	amH = 0
	bma = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[156])))
	bmb = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[1])))
	bmc = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[453])))
	fP = Fn1212(m, mk+692980, 2, bl9, amH, bma, bmb, bmc)
	a = m.M
	if fP == amH {
		nW = cZ
		goto aF
	}
	bmd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fP)+76)) = cZ
	ml = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < ml {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ml + 1
	if ml == 1073741823 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = ml
	if ml != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
cP:
	hO = Fn1218(m, fP)
	a = m.M
	if hO != 0 {
		goto zU
	}
	amI = 0
	d = amI
	e = at
	f = amI
	g = aB
	c = fP
	h = 1105
	i = aa
	goto a
zV:
	amN = *(*int32)(unsafe.Add(a, uint32(hO)))
	if 1073741823 < amN {
		goto n5
	}
	amO = amN + -1
	*(*int32)(unsafe.Add(a, uint32(hO))) = amO
	if amO != 0 {
		goto n5
	}
	m.Env.X_Py_Dealloc(m, hO)
	a = m.M
n5:
	ep = m.Env.PyDict_New(m)
	a = m.M
	if ep != 0 {
		goto zW
	}
	T = b
	U = 1127
	V = aB
	S = aa
	W = at
	goto g
aF:
	B = aB
	C = at
	D = 0
	E = nW
	F = 1105
	G = aa
	goto e
zU:
	amJ = *(*int32)(unsafe.Add(a, uint32(fP)))
	if 1073741823 < amJ {
		goto n6
	}
	amK = amJ + -1
	*(*int32)(unsafe.Add(a, uint32(fP))) = amK
	if amK != 0 {
		goto n6
	}
	m.Env.X_Py_Dealloc(m, fP)
	a = m.M
n6:
	bme = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bmf = m.G11
	bmg = m.G1
	amL = *(*int32)(unsafe.Add(a, uint32(bmg)+uint32(_consts[186])))
	if bme != bmf {
		goto zX
	}
	bmh = m.Env.PyDict_SetItem(m, aa, amL, hO)
	a = m.M
	amM = bmh
zY:
	if 0 <= amM {
		goto zV
	}
	nW = hO
	goto aF
zX:
	bmi = m.Env.PyObject_SetItem(m, aa, amL, hO)
	a = m.M
	amM = bmi
	goto zY
zW:
	amP = m.G1
	bmj = *(*int32)(unsafe.Add(a, uint32(amP)+uint32(_consts[22])))
	bmk = *(*int32)(unsafe.Add(a, uint32(amP)+uint32(_consts[183])))
	bml = m.Env.PyDict_SetItem(m, ep, bmj, bmk)
	a = m.M
	if bml < 0 {
		goto cL
	}
	amQ = m.G1
	bmm = *(*int32)(unsafe.Add(a, uint32(amQ)+uint32(_consts[154])))
	bmn = *(*int32)(unsafe.Add(a, uint32(amQ)+uint32(_consts[164])))
	bmo = m.Env.PyDict_SetItem(m, ep, bmm, bmn)
	a = m.M
	if bmo < 0 {
		goto cL
	}
	mm = m.G1
	vL = 0
	bmp = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[454])))
	bmq = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[156])))
	bmr = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[1])))
	bms = *(*int32)(unsafe.Add(a, uint32(mm)+uint32(_consts[455])))
	dq = Fn1212(m, mm+692996, vL, bmp, vL, bmq, bmr, bms)
	a = m.M
	if dq == vL {
		goto cL
	}
	bmt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dq)
	a = m.M
	bmu = m.G1
	vM = *(*int32)(unsafe.Add(a, uint32(bmu)+uint32(_consts[456])))
	*(*int32)(unsafe.Add(a, uint32(dq)+64)) = vM
	amR = *(*int32)(unsafe.Add(a, uint32(vM)))
	if 1073741823 < amR {
		goto zZ
	}
	*(*int32)(unsafe.Add(a, uint32(vM))) = amR + 1
zZ:
	*(*int32)(unsafe.Add(a, uint32(dq)+76)) = ep
	mn = *(*int32)(unsafe.Add(a, uint32(ep)))
	if 1073741823 < mn {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = mn + 1
	if mn == 1073741823 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ep))) = mn
	if mn != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
cQ:
	bmv = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bmw = m.G11
	bmx = m.G1
	amS = *(*int32)(unsafe.Add(a, uint32(bmx)+uint32(_consts[457])))
	if bmv != bmw {
		goto z0
	}
	bmy = m.Env.PyDict_SetItem(m, aa, amS, dq)
	a = m.M
	amT = bmy
z1:
	if 0 <= amT {
		goto z2
	}
	amU = 0
	d = amU
	e = at
	f = amU
	g = aB
	c = dq
	h = 1127
	i = aa
	goto a
z0:
	bmz = m.Env.PyObject_SetItem(m, aa, amS, dq)
	a = m.M
	amT = bmz
	goto z1
z2:
	amV = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < amV {
		goto n7
	}
	amW = amV + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = amW
	if amW != 0 {
		goto n7
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
n7:
	eq = m.Env.PyDict_New(m)
	a = m.M
	if eq == 0 {
		T = b
		U = 1145
		V = aB
		S = aa
		W = at
		goto g
	}
	amX = m.G1
	bmA = *(*int32)(unsafe.Add(a, uint32(amX)+uint32(_consts[458])))
	bmB = *(*int32)(unsafe.Add(a, uint32(amX)+uint32(_consts[164])))
	bmC = m.Env.PyDict_SetItem(m, eq, bmA, bmB)
	a = m.M
	if bmC < 0 {
		goto cM
	}
	amY = m.G1
	bmD = *(*int32)(unsafe.Add(a, uint32(amY)+uint32(_consts[154])))
	bmE = *(*int32)(unsafe.Add(a, uint32(amY)+uint32(_consts[207])))
	bmF = m.Env.PyDict_SetItem(m, eq, bmD, bmE)
	a = m.M
	if bmF < 0 {
		goto cM
	}
	mo = m.G1
	vN = 0
	bmG = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[459])))
	bmH = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[156])))
	bmI = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[1])))
	bmJ = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[460])))
	er = Fn1212(m, mo+693012, vN, bmG, vN, bmH, bmI, bmJ)
	a = m.M
	if er == vN {
		goto cM
	}
	bmK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, er)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+76)) = eq
	mp = *(*int32)(unsafe.Add(a, uint32(eq)))
	if 1073741823 < mp {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = mp + 1
	if mp == 1073741823 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = mp
	if mp != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, eq)
	a = m.M
cR:
	bmL = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bmM = m.G11
	bmN = m.G1
	amZ = *(*int32)(unsafe.Add(a, uint32(bmN)+uint32(_consts[461])))
	if bmL != bmM {
		goto z3
	}
	bmO = m.Env.PyDict_SetItem(m, aa, amZ, er)
	a = m.M
	am0 = bmO
z4:
	if 0 <= am0 {
		goto z5
	}
	B = aB
	C = at
	D = 0
	E = er
	F = 1145
	G = aa
	goto e
z3:
	bmP = m.Env.PyObject_SetItem(m, aa, amZ, er)
	a = m.M
	am0 = bmP
	goto z4
z5:
	am1 = *(*int32)(unsafe.Add(a, uint32(er)))
	if 1073741823 < am1 {
		goto n8
	}
	am2 = am1 + -1
	*(*int32)(unsafe.Add(a, uint32(er))) = am2
	if am2 != 0 {
		goto n8
	}
	m.Env.X_Py_Dealloc(m, er)
	a = m.M
n8:
	bmQ = m.G1
	bmR = *(*int32)(unsafe.Add(a, uint32(bmQ)+uint32(_consts[129])))
	am3 = 0
	hP = Fn1217(m, aB, bmR, at, aa, am3, am3)
	a = m.M
	if hP == 0 {
		T = b
		U = 1100
		V = aB
		S = aa
		W = at
		goto g
	}
	bmS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hP)
	a = m.M
	am4 = m.G1
	bmT = *(*int32)(unsafe.Add(a, uint32(am4)+uint32(_consts[1])))
	bmU = *(*int32)(unsafe.Add(a, uint32(am4)+uint32(_consts[129])))
	bmV = m.Env.PyDict_SetItem(m, bmT, bmU, hP)
	a = m.M
	if 0 <= bmV {
		goto zL
	}
	am5 = hP
	goto n1
zM:
	bmY = m.G9
	if dr == bmY {
		goto n9
	}
	bmZ = m.G10
	if dr == bmZ {
		goto n9
	}
	bm0 = m.G5
	if dr != bm0 {
		goto z6
	}
n9:
	bm1 = m.G9
	ank = base.B2i32(dr == bm1)
z7:
	anl = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < anl {
		goto oa
	}
	anm = anl + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = anm
	if anm != 0 {
		goto oa
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
oa:
	bm2 = m.G1
	bm3 = *(*int32)(unsafe.Add(a, uint32(bm2)+uint32(_consts[18])))
	cH = Fn1209(m, bm3)
	a = m.M
	if ank == 0 {
		goto z8
	}
	ann = 1157
	if cH != 0 {
		goto z9
	}
	k = 0
	j = b
	l = ann
	n = mq
	o = dp
	goto b
z6:
	anj = m.Env.PyObject_IsTrue(m, dr)
	a = m.M
	if 0 <= anj {
		ank = anj
		goto z7
	}
	k = dr
	j = b
	l = ani
	n = 0
	o = dp
	goto b
cS:
	B = v2
	C = cI
	D = 0
	E = a5
	F = 1161
	G = bJ
	goto e
cT:
	B = v1
	C = cI
	D = 0
	E = a5
	F = 1162
	G = bJ
	goto e
ob:
	v1 = fQ
	goto cT
cU:
	B = v0
	C = cI
	D = 0
	E = a5
	F = 1167
	G = bJ
	goto e
cV:
	v0 = es
	goto cU
oc:
	B = aqe
	C = aqf
	D = 0
	E = bW
	F = 1174
	G = c0
	goto e
cW:
	aqe = a7
	aqf = vZ
	goto oc
cX:
	B = a7
	C = vY
	D = 0
	E = bW
	F = 1175
	G = c0
	goto e
od:
	vY = fT
	goto cX
cY:
	B = a7
	C = vX
	D = 0
	E = bW
	F = 1180
	G = c0
	goto e
cZ:
	vX = et
	goto cY
ai:
	bos = m.G1
	bot = *(*int32)(unsafe.Add(a, uint32(bos)+uint32(_consts[18])))
	jM = Fn1209(m, bot)
	a = m.M
	if jM != 0 {
		goto Aa
	}
	k = 0
	j = b
	l = 1188
	n = mq
	o = dp
	goto b
oe:
	m.Env.X_Py_Dealloc(m, aoP)
	a = m.M
	goto ai
z8:
	vO = 1161
	if cH != 0 {
		goto Ab
	}
	k = 0
	j = b
	l = vO
	n = mq
	o = dp
	goto b
z9:
	ano = m.G1
	bm4 = *(*int32)(unsafe.Add(a, uint32(ano)+uint32(_consts[1])))
	bm5 = *(*int32)(unsafe.Add(a, uint32(ano)+uint32(_consts[130])))
	bm6 = m.Env.PyDict_SetItem(m, bm4, bm5, cH)
	a = m.M
	if !(0 <= bm6) {
		k = cH
		j = b
		l = ann
		n = 0
		o = dp
		goto b
	}
	anp = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < anp {
		goto of
	}
	anq = anp + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = anq
	if anq != 0 {
		goto of
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
of:
	anr = 1158
	bm7 = m.G1
	bm8 = *(*int32)(unsafe.Add(a, uint32(bm7)+uint32(_consts[18])))
	jK = Fn1209(m, bm8)
	a = m.M
	if jK == 0 {
		aP = anr
		aQ = dp
		goto j
	}
	ans = m.G1
	bm9 = *(*int32)(unsafe.Add(a, uint32(ans)+uint32(_consts[1])))
	bna = *(*int32)(unsafe.Add(a, uint32(ans)+uint32(_consts[131])))
	bnb = m.Env.PyDict_SetItem(m, bm9, bna, jK)
	a = m.M
	if !(0 <= bnb) {
		k = jK
		j = b
		l = anr
		n = 0
		o = dp
		goto b
	}
	ant = *(*int32)(unsafe.Add(a, uint32(jK)))
	if 1073741823 < ant {
		goto ai
	}
	anu = ant + -1
	*(*int32)(unsafe.Add(a, uint32(jK))) = anu
	if anu == 0 {
		aoP = jK
		goto oe
	}
	goto ai
Ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cH
	a4 = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if a4 == 0 {
		k = cH
		j = b
		l = vO
		n = mq
		o = 1
		goto b
	}
	anv = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < anv {
		goto og
	}
	anw = anv + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = anw
	if anw != 0 {
		goto og
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
og:
	anx = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < anx {
		goto Ac
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = anx + 1
Ac:
	bJ = Fn1213(m, a4)
	a = m.M
	if bJ == 0 {
		k = a4
		j = b
		l = vO
		n = a4
		o = 1
		goto b
	}
	anz = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < anz {
		goto oh
	}
	anA = anz + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = anA
	if anA != 0 {
		goto oh
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
oh:
	anB = 1161
	cI = Fn1214(m, 0, bJ)
	a = m.M
	if cI == 0 {
		T = b
		U = anB
		V = a4
		S = bJ
		W = 0
		goto g
	}
	anC = m.G1
	anD = *(*int32)(unsafe.Add(a, uint32(anC)+uint32(_consts[130])))
	anE = 0
	bnc = *(*int32)(unsafe.Add(a, uint32(anC)+uint32(_consts[156])))
	a5 = Fn1215(m, cI, bJ, anD, anD, anE, bnc, anE)
	a = m.M
	if a5 == 0 {
		T = b
		U = anB
		V = a4
		S = bJ
		W = cI
		goto g
	}
	if bJ == a4 {
		goto Ad
	}
	bnd = m.G1
	bne = m.Env.PyDict_SetItemString(m, a5, bnd+84701, a4)
	a = m.M
	if !(0 <= bne) {
		v2 = a4
		goto cS
	}
Ad:
	anF = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < anF {
		goto oi
	}
	anG = anF + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = anG
	if anG != 0 {
		goto oi
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
oi:
	fQ = m.Env.PyDict_New(m)
	a = m.M
	if fQ == 0 {
		v1 = 0
		goto cT
	}
	anH = m.G1
	bnf = *(*int32)(unsafe.Add(a, uint32(anH)+uint32(_consts[154])))
	bng = *(*int32)(unsafe.Add(a, uint32(anH)+uint32(_consts[178])))
	bnh = m.Env.PyDict_SetItem(m, fQ, bnf, bng)
	a = m.M
	if bnh < 0 {
		goto ob
	}
	mr = m.G1
	bni = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[462])))
	anI = 0
	bnj = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[156])))
	bnk = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[1])))
	bnl = *(*int32)(unsafe.Add(a, uint32(mr)+uint32(_consts[463])))
	fR = Fn1212(m, mr+693028, 2, bni, anI, bnj, bnk, bnl)
	a = m.M
	if fR == anI {
		goto ob
	}
	bnm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fR)+76)) = fQ
	ms = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < ms {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = ms + 1
	if ms == 1073741823 {
		goto c0
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = ms
	if ms != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
c0:
	hQ = Fn1218(m, fR)
	a = m.M
	if hQ == 0 {
		anJ = 0
		d = a5
		e = cI
		f = anJ
		g = anJ
		c = fR
		h = 1162
		i = bJ
		goto a
	}
	anK = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < anK {
		goto oj
	}
	anL = anK + -1
	*(*int32)(unsafe.Add(a, uint32(fR))) = anL
	if anL != 0 {
		goto oj
	}
	m.Env.X_Py_Dealloc(m, fR)
	a = m.M
oj:
	bnn = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	bno = m.G11
	bnp = m.G1
	anM = *(*int32)(unsafe.Add(a, uint32(bnp)+uint32(_consts[181])))
	if bnn != bno {
		goto Ae
	}
	bnq = m.Env.PyDict_SetItem(m, a5, anM, hQ)
	a = m.M
	anN = bnq
Af:
	if 0 <= anN {
		goto Ag
	}
	v1 = hQ
	goto cT
Ae:
	bnr = m.Env.PyObject_SetItem(m, a5, anM, hQ)
	a = m.M
	anN = bnr
	goto Af
Ag:
	anO = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if 1073741823 < anO {
		goto ok
	}
	anP = anO + -1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = anP
	if anP != 0 {
		goto ok
	}
	m.Env.X_Py_Dealloc(m, hQ)
	a = m.M
ok:
	es = m.Env.PyDict_New(m)
	a = m.M
	if es == 0 {
		v0 = 0
		goto cU
	}
	anQ = m.G1
	bns = *(*int32)(unsafe.Add(a, uint32(anQ)+uint32(_consts[182])))
	bnt = *(*int32)(unsafe.Add(a, uint32(anQ)+uint32(_consts[18])))
	bnu = m.Env.PyDict_SetItem(m, es, bns, bnt)
	a = m.M
	if bnu < 0 {
		goto cV
	}
	anR = m.G1
	bnv = *(*int32)(unsafe.Add(a, uint32(anR)+uint32(_consts[154])))
	bnw = *(*int32)(unsafe.Add(a, uint32(anR)+uint32(_consts[18])))
	bnx = m.Env.PyDict_SetItem(m, es, bnv, bnw)
	a = m.M
	if bnx < 0 {
		goto cV
	}
	mt = m.G1
	bny = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[464])))
	anS = 0
	bnz = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[156])))
	bnA = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[1])))
	bnB = *(*int32)(unsafe.Add(a, uint32(mt)+uint32(_consts[465])))
	fS = Fn1212(m, mt+693044, 2, bny, anS, bnz, bnA, bnB)
	a = m.M
	if fS == anS {
		goto cV
	}
	bnC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fS)+76)) = es
	mu = *(*int32)(unsafe.Add(a, uint32(es)))
	if 1073741823 < mu {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = mu + 1
	if mu == 1073741823 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(es))) = mu
	if mu != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, es)
	a = m.M
c1:
	hR = Fn1218(m, fS)
	a = m.M
	if hR == 0 {
		anT = 0
		d = a5
		e = cI
		f = anT
		g = anT
		c = fS
		h = 1167
		i = bJ
		goto a
	}
	anU = *(*int32)(unsafe.Add(a, uint32(fS)))
	if 1073741823 < anU {
		goto ol
	}
	anV = anU + -1
	*(*int32)(unsafe.Add(a, uint32(fS))) = anV
	if anV != 0 {
		goto ol
	}
	m.Env.X_Py_Dealloc(m, fS)
	a = m.M
ol:
	bnD = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	bnE = m.G11
	bnF = m.G1
	anW = *(*int32)(unsafe.Add(a, uint32(bnF)+uint32(_consts[186])))
	if bnD != bnE {
		goto Ah
	}
	bnG = m.Env.PyDict_SetItem(m, a5, anW, hR)
	a = m.M
	anX = bnG
Ai:
	if 0 <= anX {
		goto Aj
	}
	v0 = hR
	goto cU
Ah:
	bnH = m.Env.PyObject_SetItem(m, a5, anW, hR)
	a = m.M
	anX = bnH
	goto Ai
Aj:
	anY = *(*int32)(unsafe.Add(a, uint32(hR)))
	if 1073741823 < anY {
		goto om
	}
	anZ = anY + -1
	*(*int32)(unsafe.Add(a, uint32(hR))) = anZ
	if anZ != 0 {
		goto om
	}
	m.Env.X_Py_Dealloc(m, hR)
	a = m.M
om:
	bnI = m.G1
	bnJ = *(*int32)(unsafe.Add(a, uint32(bnI)+uint32(_consts[130])))
	an0 = 0
	hS = Fn1217(m, cI, bnJ, bJ, a5, an0, an0)
	a = m.M
	if hS == 0 {
		v2 = 0
		goto cS
	}
	bnK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hS)
	a = m.M
	an1 = m.G1
	bnL = *(*int32)(unsafe.Add(a, uint32(an1)+uint32(_consts[1])))
	bnM = *(*int32)(unsafe.Add(a, uint32(an1)+uint32(_consts[130])))
	bnN = m.Env.PyDict_SetItem(m, bnL, bnM, hS)
	a = m.M
	if !(0 <= bnN) {
		v2 = hS
		goto cS
	}
	an2 = *(*int32)(unsafe.Add(a, uint32(hS)))
	if 1073741823 < an2 {
		goto on
	}
	an3 = an2 + -1
	*(*int32)(unsafe.Add(a, uint32(hS))) = an3
	if an3 != 0 {
		goto on
	}
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
on:
	an4 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < an4 {
		goto oo
	}
	an5 = an4 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = an5
	if an5 != 0 {
		goto oo
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
oo:
	an6 = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < an6 {
		goto op
	}
	an7 = an6 + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = an7
	if an7 != 0 {
		goto op
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
op:
	an8 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < an8 {
		goto oq
	}
	an9 = an8 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = an9
	if an9 != 0 {
		goto oq
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
oq:
	bnO = m.G1
	bnP = *(*int32)(unsafe.Add(a, uint32(bnO)+uint32(_consts[18])))
	jL = Fn1209(m, bnP)
	a = m.M
	if jL == 0 {
		mF = 1174
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jL
	aoa = 1174
	a6 = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if a6 == 0 {
		aob = 0
		T = b
		U = aoa
		V = aob
		S = jL
		W = aob
		goto g
	}
	aoc = *(*int32)(unsafe.Add(a, uint32(jL)))
	if 1073741823 < aoc {
		goto or
	}
	aod = aoc + -1
	*(*int32)(unsafe.Add(a, uint32(jL))) = aod
	if aod != 0 {
		goto or
	}
	m.Env.X_Py_Dealloc(m, jL)
	a = m.M
or:
	aoe = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < aoe {
		goto Ak
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = aoe + 1
Ak:
	bW = Fn1213(m, a6)
	a = m.M
	if bW == 0 {
		T = b
		U = aoa
		V = 0
		S = a6
		W = a6
		goto g
	}
	aof = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < aof {
		goto os
	}
	aog = aof + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = aog
	if aog != 0 {
		goto os
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
os:
	c0 = Fn1214(m, 0, bW)
	a = m.M
	if c0 == 0 {
		aC = 0
		aD = a6
		aE = bW
		aF = 1174
		goto i
	}
	aoh = m.G1
	aoi = *(*int32)(unsafe.Add(a, uint32(aoh)+uint32(_consts[131])))
	aoj = 0
	bnQ = *(*int32)(unsafe.Add(a, uint32(aoh)+uint32(_consts[156])))
	a7 = Fn1215(m, c0, bW, aoi, aoi, aoj, bnQ, aoj)
	a = m.M
	if a7 == 0 {
		aqe = 0
		aqf = a6
		goto oc
	}
	if bW == a6 {
		goto Al
	}
	bnR = m.G1
	bnS = m.Env.PyDict_SetItemString(m, a7, bnR+84701, a6)
	a = m.M
	if !(0 <= bnS) {
		vZ = a6
		goto cW
	}
Al:
	aok = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < aok {
		goto ot
	}
	aol = aok + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = aol
	if aol != 0 {
		goto ot
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ot:
	fT = m.Env.PyDict_New(m)
	a = m.M
	if fT == 0 {
		vY = 0
		goto cX
	}
	aom = m.G1
	bnT = *(*int32)(unsafe.Add(a, uint32(aom)+uint32(_consts[154])))
	bnU = *(*int32)(unsafe.Add(a, uint32(aom)+uint32(_consts[178])))
	bnV = m.Env.PyDict_SetItem(m, fT, bnT, bnU)
	a = m.M
	if bnV < 0 {
		goto od
	}
	mv = m.G1
	bnW = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[466])))
	aon = 0
	bnX = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[156])))
	bnY = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[1])))
	bnZ = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[467])))
	fU = Fn1212(m, mv+693060, 2, bnW, aon, bnX, bnY, bnZ)
	a = m.M
	if fU == aon {
		goto od
	}
	bn0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fU)+76)) = fT
	mw = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < mw {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = mw + 1
	if mw == 1073741823 {
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = mw
	if mw != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, fT)
	a = m.M
c2:
	hT = Fn1218(m, fU)
	a = m.M
	if hT == 0 {
		aoo = 0
		d = bW
		e = aoo
		f = aoo
		g = a7
		c = fU
		h = 1175
		i = c0
		goto a
	}
	aop = *(*int32)(unsafe.Add(a, uint32(fU)))
	if 1073741823 < aop {
		goto ou
	}
	aoq = aop + -1
	*(*int32)(unsafe.Add(a, uint32(fU))) = aoq
	if aoq != 0 {
		goto ou
	}
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
ou:
	bn1 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	bn2 = m.G11
	bn3 = m.G1
	aor = *(*int32)(unsafe.Add(a, uint32(bn3)+uint32(_consts[181])))
	if bn1 != bn2 {
		goto Am
	}
	bn4 = m.Env.PyDict_SetItem(m, a7, aor, hT)
	a = m.M
	aos = bn4
An:
	if 0 <= aos {
		goto Ao
	}
	vY = hT
	goto cX
Am:
	bn5 = m.Env.PyObject_SetItem(m, a7, aor, hT)
	a = m.M
	aos = bn5
	goto An
Ao:
	aot = *(*int32)(unsafe.Add(a, uint32(hT)))
	if 1073741823 < aot {
		goto ov
	}
	aou = aot + -1
	*(*int32)(unsafe.Add(a, uint32(hT))) = aou
	if aou != 0 {
		goto ov
	}
	m.Env.X_Py_Dealloc(m, hT)
	a = m.M
ov:
	et = m.Env.PyDict_New(m)
	a = m.M
	if et == 0 {
		vX = 0
		goto cY
	}
	aov = m.G1
	bn6 = *(*int32)(unsafe.Add(a, uint32(aov)+uint32(_consts[182])))
	bn7 = *(*int32)(unsafe.Add(a, uint32(aov)+uint32(_consts[18])))
	bn8 = m.Env.PyDict_SetItem(m, et, bn6, bn7)
	a = m.M
	if bn8 < 0 {
		goto cZ
	}
	aow = m.G1
	bn9 = *(*int32)(unsafe.Add(a, uint32(aow)+uint32(_consts[154])))
	boa = *(*int32)(unsafe.Add(a, uint32(aow)+uint32(_consts[18])))
	bob = m.Env.PyDict_SetItem(m, et, bn9, boa)
	a = m.M
	if bob < 0 {
		goto cZ
	}
	mx = m.G1
	boc = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[468])))
	aox = 0
	bod = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[156])))
	boe = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[1])))
	bof = *(*int32)(unsafe.Add(a, uint32(mx)+uint32(_consts[469])))
	fV = Fn1212(m, mx+693076, 2, boc, aox, bod, boe, bof)
	a = m.M
	if fV == aox {
		goto cZ
	}
	bog = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, fV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(fV)+76)) = et
	my = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < my {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = my + 1
	if my == 1073741823 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(et))) = my
	if my != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, et)
	a = m.M
c3:
	hU = Fn1218(m, fV)
	a = m.M
	if hU == 0 {
		aoy = 0
		d = bW
		e = aoy
		f = aoy
		g = a7
		c = fV
		h = 1180
		i = c0
		goto a
	}
	aoz = *(*int32)(unsafe.Add(a, uint32(fV)))
	if 1073741823 < aoz {
		goto ow
	}
	aoA = aoz + -1
	*(*int32)(unsafe.Add(a, uint32(fV))) = aoA
	if aoA != 0 {
		goto ow
	}
	m.Env.X_Py_Dealloc(m, fV)
	a = m.M
ow:
	boh = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	boi = m.G11
	boj = m.G1
	aoB = *(*int32)(unsafe.Add(a, uint32(boj)+uint32(_consts[186])))
	if boh != boi {
		goto Ap
	}
	bok = m.Env.PyDict_SetItem(m, a7, aoB, hU)
	a = m.M
	aoC = bok
Aq:
	if 0 <= aoC {
		goto Ar
	}
	vX = hU
	goto cY
Ap:
	bol = m.Env.PyObject_SetItem(m, a7, aoB, hU)
	a = m.M
	aoC = bol
	goto Aq
Ar:
	aoD = *(*int32)(unsafe.Add(a, uint32(hU)))
	if 1073741823 < aoD {
		goto ox
	}
	aoE = aoD + -1
	*(*int32)(unsafe.Add(a, uint32(hU))) = aoE
	if aoE != 0 {
		goto ox
	}
	m.Env.X_Py_Dealloc(m, hU)
	a = m.M
ox:
	bom = m.G1
	bon = *(*int32)(unsafe.Add(a, uint32(bom)+uint32(_consts[131])))
	aoF = 0
	hV = Fn1217(m, c0, bon, bW, a7, aoF, aoF)
	a = m.M
	if hV == 0 {
		vZ = 0
		goto cW
	}
	boo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hV)
	a = m.M
	aoG = m.G1
	bop = *(*int32)(unsafe.Add(a, uint32(aoG)+uint32(_consts[1])))
	boq = *(*int32)(unsafe.Add(a, uint32(aoG)+uint32(_consts[131])))
	bor = m.Env.PyDict_SetItem(m, bop, boq, hV)
	a = m.M
	if !(0 <= bor) {
		vZ = hV
		goto cW
	}
	aoH = *(*int32)(unsafe.Add(a, uint32(hV)))
	if 1073741823 < aoH {
		goto oy
	}
	aoI = aoH + -1
	*(*int32)(unsafe.Add(a, uint32(hV))) = aoI
	if aoI != 0 {
		goto oy
	}
	m.Env.X_Py_Dealloc(m, hV)
	a = m.M
oy:
	aoJ = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < aoJ {
		goto oz
	}
	aoK = aoJ + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = aoK
	if aoK != 0 {
		goto oz
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
oz:
	aoL = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < aoL {
		goto oA
	}
	aoM = aoL + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = aoM
	if aoM != 0 {
		goto oA
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
oA:
	aoN = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aoN {
		goto ai
	}
	aoO = aoN + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = aoO
	if aoO != 0 {
		goto ai
	}
	aoP = bW
	goto oe
Aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = jM
	a8 = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if a8 == 0 {
		aoQ = 0
		aC = aoQ
		aD = aoQ
		aE = jM
		aF = 1188
		goto i
	}
	aoR = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < aoR {
		goto oB
	}
	aoS = aoR + -1
	*(*int32)(unsafe.Add(a, uint32(jM))) = aoS
	if aoS != 0 {
		goto oB
	}
	m.Env.X_Py_Dealloc(m, jM)
	a = m.M
oB:
	aoT = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aoT {
		goto As
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = aoT + 1
As:
	aU = Fn1213(m, a8)
	a = m.M
	if aU == 0 {
		vP = 0
		B = vP
		C = vP
		D = vP
		E = a8
		F = 1188
		G = a8
		goto e
	}
	aoU = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aoU {
		goto oC
	}
	aoV = aoU + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = aoV
	if aoV != 0 {
		goto oC
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
oC:
	bt = m.Env.PyDict_New(m)
	a = m.M
	if bt == 0 {
		T = b
		U = 1188
		V = aU
		S = a8
		W = 0
		goto g
	}
	bou = m.G1
	bov = *(*int32)(unsafe.Add(a, uint32(bou)+uint32(_consts[162])))
	bu = Fn1209(m, bov)
	a = m.M
	if bu != 0 {
		goto At
	}
	aqd = 0
Au:
	B = aU
	C = aqd
	D = 0
	E = bt
	F = 1188
	G = a8
	goto e
At:
	aoW = m.G1
	aoX = *(*int32)(unsafe.Add(a, uint32(aoW)+uint32(_consts[132])))
	bow = *(*int32)(unsafe.Add(a, uint32(aoW)+uint32(_consts[156])))
	R = Fn1215(m, bu, aU, aoX, aoX, bt, bow, 0)
	a = m.M
	if R == 0 {
		aqd = bu
		goto Au
	}
	if aU == a8 {
		goto Av
	}
	box = m.G1
	boy = m.Env.PyDict_SetItemString(m, R, box+84701, a8)
	a = m.M
	if boy < 0 {
		aqc = a8
		goto Aw
	}
Av:
	aoY = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < aoY {
		goto oD
	}
	aoZ = aoY + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = aoZ
	if aoZ != 0 {
		goto oD
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
oD:
	c1 = m.Env.PyDict_New(m)
	a = m.M
	if c1 != 0 {
		goto Ax
	}
	aqc = 0
Aw:
	nX = 0
	nY = aqc
c4:
	d = bt
	e = bu
	f = nX
	g = aU
	c = R
	h = 1188
	i = nY
	goto a
Ax:
	ao0 = m.G1
	boz = *(*int32)(unsafe.Add(a, uint32(ao0)+uint32(_consts[188])))
	boA = *(*int32)(unsafe.Add(a, uint32(ao0)+uint32(_consts[138])))
	boB = m.Env.PyDict_SetItem(m, c1, boz, boA)
	a = m.M
	if boB < 0 {
		goto aj
	}
	ao1 = m.G1
	boC = *(*int32)(unsafe.Add(a, uint32(ao1)+uint32(_consts[189])))
	boD = *(*int32)(unsafe.Add(a, uint32(ao1)+uint32(_consts[138])))
	boE = m.Env.PyDict_SetItem(m, c1, boC, boD)
	a = m.M
	if boE < 0 {
		goto aj
	}
	ao2 = m.G1
	boF = *(*int32)(unsafe.Add(a, uint32(ao2)+uint32(_consts[190])))
	boG = *(*int32)(unsafe.Add(a, uint32(ao2)+uint32(_consts[138])))
	boH = m.Env.PyDict_SetItem(m, c1, boF, boG)
	a = m.M
	if boH < 0 {
		goto aj
	}
	ao3 = m.G1
	boI = *(*int32)(unsafe.Add(a, uint32(ao3)+uint32(_consts[191])))
	boJ = *(*int32)(unsafe.Add(a, uint32(ao3)+uint32(_consts[138])))
	boK = m.Env.PyDict_SetItem(m, c1, boI, boJ)
	a = m.M
	if boK < 0 {
		goto aj
	}
	boL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	boM = m.G11
	boN = m.G1
	ao4 = *(*int32)(unsafe.Add(a, uint32(boN)+uint32(_consts[31])))
	if boL != boM {
		goto Ay
	}
	boO = m.Env.PyDict_SetItem(m, R, ao4, c1)
	a = m.M
	ao5 = boO
Az:
	if ao5 < 0 {
		goto aj
	}
	ao6 = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < ao6 {
		goto oE
	}
	ao7 = ao6 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ao7
	if ao7 != 0 {
		goto oE
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
oE:
	boQ = *(*int32)(unsafe.Add(a, uint32(R)+4))
	boR = m.G11
	boS = m.G1
	ao8 = *(*int32)(unsafe.Add(a, uint32(boS)+uint32(_consts[188])))
	if boQ != boR {
		goto AA
	}
	boT = m.G5
	boU = m.Env.PyDict_SetItem(m, R, ao8, boT)
	a = m.M
	ao9 = boU
AB:
	apa = 0
	if apa <= ao9 {
		goto AC
	}
	d = bt
	e = bu
	f = 0
	g = aU
	c = R
	h = 1189
	i = apa
	goto a
aj:
	nX = 0
	nY = c1
	goto c4
Ay:
	boP = m.Env.PyObject_SetItem(m, R, ao4, c1)
	a = m.M
	ao5 = boP
	goto Az
AA:
	boV = m.G5
	boW = m.Env.PyObject_SetItem(m, R, ao8, boV)
	a = m.M
	ao9 = boW
	goto AB
AC:
	boX = *(*int32)(unsafe.Add(a, uint32(R)+4))
	boY = m.G11
	boZ = m.G1
	apb = *(*int32)(unsafe.Add(a, uint32(boZ)+uint32(_consts[189])))
	if boX != boY {
		goto AD
	}
	bo0 = m.G5
	bo1 = m.Env.PyDict_SetItem(m, R, apb, bo0)
	a = m.M
	apc = bo1
AE:
	apd = 0
	if apd <= apc {
		goto AF
	}
	d = bt
	e = bu
	f = 0
	g = aU
	c = R
	h = 1190
	i = apd
	goto a
AD:
	bo2 = m.G5
	bo3 = m.Env.PyObject_SetItem(m, R, apb, bo2)
	a = m.M
	apc = bo3
	goto AE
AF:
	bo4 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bo5 = m.G11
	bo6 = m.G1
	ape = *(*int32)(unsafe.Add(a, uint32(bo6)+uint32(_consts[190])))
	if bo4 != bo5 {
		goto AG
	}
	bo7 = m.G5
	bo8 = m.Env.PyDict_SetItem(m, R, ape, bo7)
	a = m.M
	apf = bo8
AH:
	if 0 <= apf {
		goto AI
	}
	apg = 0
	d = bt
	e = bu
	f = apg
	g = aU
	c = R
	h = 1191
	i = apg
	goto a
AG:
	bo9 = m.G5
	bpa = m.Env.PyObject_SetItem(m, R, ape, bo9)
	a = m.M
	apf = bpa
	goto AH
AI:
	bpb = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bpc = m.G11
	bpd = m.G1
	aph = *(*int32)(unsafe.Add(a, uint32(bpd)+uint32(_consts[191])))
	if bpb != bpc {
		goto AJ
	}
	bpe = m.G5
	bpf = m.Env.PyDict_SetItem(m, R, aph, bpe)
	a = m.M
	api = bpf
AK:
	if 0 <= api {
		goto AL
	}
	apj = 0
	d = bt
	e = bu
	f = apj
	g = aU
	c = R
	h = 1192
	i = apj
	goto a
AJ:
	bpg = m.G5
	bph = m.Env.PyObject_SetItem(m, R, aph, bpg)
	a = m.M
	api = bph
	goto AK
AL:
	eu = m.Env.PyDict_New(m)
	a = m.M
	if eu != 0 {
		goto AM
	}
	apk = 0
	vV = apk
	vW = apk
oF:
	d = bt
	e = bu
	f = vV
	g = aU
	c = R
	h = 1194
	i = vW
	goto a
AM:
	apl = m.G1
	bpi = *(*int32)(unsafe.Add(a, uint32(apl)+uint32(_consts[173])))
	bpj = *(*int32)(unsafe.Add(a, uint32(apl)+uint32(_consts[167])))
	bpk = m.Env.PyDict_SetItem(m, eu, bpi, bpj)
	a = m.M
	if bpk < 0 {
		goto c5
	}
	apm = m.G1
	bpl = *(*int32)(unsafe.Add(a, uint32(apm)+uint32(_consts[154])))
	bpm = *(*int32)(unsafe.Add(a, uint32(apm)+uint32(_consts[174])))
	bpn = m.Env.PyDict_SetItem(m, eu, bpl, bpm)
	a = m.M
	if bpn < 0 {
		goto c5
	}
	mz = m.G1
	bpo = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[470])))
	apn = 0
	bpp = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[156])))
	bpq = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[1])))
	bpr = *(*int32)(unsafe.Add(a, uint32(mz)+uint32(_consts[471])))
	vQ = Fn1212(m, mz+693092, 2, bpo, apn, bpp, bpq, bpr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = vQ
	if vQ == apn {
		goto c5
	}
	bps = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vQ)
	a = m.M
	bpt = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(bpt)+76)) = eu
	mA = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < mA {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = mA + 1
	if mA == 1073741823 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(eu))) = mA
	if mA != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
c6:
	bpu = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hW = Fn1218(m, bpu)
	a = m.M
	if hW != 0 {
		goto AN
	}
	apo = 0
	d = bt
	e = bu
	f = apo
	g = aU
	c = R
	h = 1194
	i = apo
	goto a
c5:
	vV = 0
	vW = eu
	goto oF
AN:
	vR = *(*int32)(unsafe.Add(a, uint32(b)+292))
	app = *(*int32)(unsafe.Add(a, uint32(vR)))
	if 1073741823 < app {
		goto oG
	}
	apq = app + -1
	*(*int32)(unsafe.Add(a, uint32(vR))) = apq
	if apq != 0 {
		goto oG
	}
	m.Env.X_Py_Dealloc(m, vR)
	a = m.M
oG:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	bpv = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bpw = m.G11
	bpx = m.G1
	apr = *(*int32)(unsafe.Add(a, uint32(bpx)+uint32(_consts[177])))
	if bpv != bpw {
		goto AO
	}
	bpy = m.Env.PyDict_SetItem(m, R, apr, hW)
	a = m.M
	aps = bpy
AP:
	if 0 <= aps {
		goto AQ
	}
	vV = 0
	vW = hW
	goto oF
AO:
	bpz = m.Env.PyObject_SetItem(m, R, apr, hW)
	a = m.M
	aps = bpz
	goto AP
AQ:
	apt = *(*int32)(unsafe.Add(a, uint32(hW)))
	if 1073741823 < apt {
		goto oH
	}
	apu = apt + -1
	*(*int32)(unsafe.Add(a, uint32(hW))) = apu
	if apu != 0 {
		goto oH
	}
	m.Env.X_Py_Dealloc(m, hW)
	a = m.M
oH:
	fW = m.Env.PyDict_New(m)
	a = m.M
	if fW == 0 {
		goto oI
	}
	apv = m.G1
	bpA = *(*int32)(unsafe.Add(a, uint32(apv)+uint32(_consts[154])))
	bpB = *(*int32)(unsafe.Add(a, uint32(apv)+uint32(_consts[178])))
	bpC = m.Env.PyDict_SetItem(m, fW, bpA, bpB)
	a = m.M
	if bpC < 0 {
		goto oJ
	}
	mB = m.G1
	bpD = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[472])))
	apw = 0
	bpE = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[156])))
	bpF = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[1])))
	bpG = *(*int32)(unsafe.Add(a, uint32(mB)+uint32(_consts[473])))
	vS = Fn1212(m, mB+693108, 2, bpD, apw, bpE, bpF, bpG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = vS
	if vS == apw {
		goto oJ
	}
	bpH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, vS)
	a = m.M
	bpI = *(*int32)(unsafe.Add(a, uint32(b)+292))
	*(*int32)(unsafe.Add(a, uint32(bpI)+76)) = fW
	mC = *(*int32)(unsafe.Add(a, uint32(fW)))
	if 1073741823 < mC {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = mC + 1
	if mC == 1073741823 {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(fW))) = mC
	if mC != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, fW)
	a = m.M
c7:
	bpJ = *(*int32)(unsafe.Add(a, uint32(b)+292))
	hX = Fn1218(m, bpJ)
	a = m.M
	if hX == 0 {
		goto oI
	}
	vT = *(*int32)(unsafe.Add(a, uint32(b)+292))
	apx = *(*int32)(unsafe.Add(a, uint32(vT)))
	if 1073741823 < apx {
		goto oK
	}
	apy = apx + -1
	*(*int32)(unsafe.Add(a, uint32(vT))) = apy
	if apy != 0 {
		goto oK
	}
	m.Env.X_Py_Dealloc(m, vT)
	a = m.M
oK:
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = 0
	bpK = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bpL = m.G11
	bpM = m.G1
	apz = *(*int32)(unsafe.Add(a, uint32(bpM)+uint32(_consts[181])))
	if bpK != bpL {
		goto AR
	}
	bpN = m.Env.PyDict_SetItem(m, R, apz, hX)
	a = m.M
	apA = bpN
AS:
	if 0 <= apA {
		goto AT
	}
	ap9 = 0
	aqa = hX
AU:
	d = bt
	e = bu
	f = ap9
	g = aU
	c = R
	h = 1198
	i = aqa
	goto a
oI:
	aqb = 0
	d = bt
	e = bu
	f = aqb
	g = aU
	c = R
	h = 1198
	i = aqb
	goto a
oJ:
	ap9 = 0
	aqa = fW
	goto AU
AR:
	bpO = m.Env.PyObject_SetItem(m, R, apz, hX)
	a = m.M
	apA = bpO
	goto AS
AT:
	apB = *(*int32)(unsafe.Add(a, uint32(hX)))
	if 1073741823 < apB {
		goto oL
	}
	apC = apB + -1
	*(*int32)(unsafe.Add(a, uint32(hX))) = apC
	if apC != 0 {
		goto oL
	}
	m.Env.X_Py_Dealloc(m, hX)
	a = m.M
oL:
	bpP = m.G1
	bpQ = *(*int32)(unsafe.Add(a, uint32(bpP)+uint32(_consts[132])))
	hY = Fn1217(m, bu, bpQ, aU, R, bt, 1)
	a = m.M
	if hY == 0 {
		apD = 0
		nX = apD
		nY = apD
		goto c4
	}
	bpR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, hY)
	a = m.M
	apE = m.G1
	bpS = *(*int32)(unsafe.Add(a, uint32(apE)+uint32(_consts[1])))
	bpT = *(*int32)(unsafe.Add(a, uint32(apE)+uint32(_consts[132])))
	bpU = m.Env.PyDict_SetItem(m, bpS, bpT, hY)
	a = m.M
	if !(0 <= bpU) {
		nX = 0
		nY = hY
		goto c4
	}
	apF = *(*int32)(unsafe.Add(a, uint32(hY)))
	if 1073741823 < apF {
		goto oM
	}
	apG = apF + -1
	*(*int32)(unsafe.Add(a, uint32(hY))) = apG
	if apG != 0 {
		goto oM
	}
	m.Env.X_Py_Dealloc(m, hY)
	a = m.M
oM:
	apH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < apH {
		goto oN
	}
	apI = apH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = apI
	if apI != 0 {
		goto oN
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
oN:
	apJ = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < apJ {
		goto oO
	}
	apK = apJ + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = apK
	if apK != 0 {
		goto oO
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
oO:
	apL = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < apL {
		goto oP
	}
	apM = apL + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = apM
	if apM != 0 {
		goto oP
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
oP:
	apN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < apN {
		goto oQ
	}
	apO = apN + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = apO
	if apO != 0 {
		goto oQ
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
oQ:
	hZ = 1
	jN = 1204
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		aP = jN
		aQ = hZ
		goto j
	}
	bpV = m.G1
	bpW = *(*int32)(unsafe.Add(a, uint32(bpV)+uint32(_consts[188])))
	bpX = m.G5
	bpY = m.Env.PyDict_SetItem(m, a9, bpW, bpX)
	a = m.M
	if !(0 <= bpY) {
		k = 0
		j = b
		l = jN
		n = a9
		o = hZ
		goto b
	}
	bpZ = m.G1
	bp0 = *(*int32)(unsafe.Add(a, uint32(bpZ)+uint32(_consts[189])))
	bp1 = m.G5
	bp2 = m.Env.PyDict_SetItem(m, a9, bp0, bp1)
	a = m.M
	if !(0 <= bp2) {
		k = 0
		j = b
		l = jN
		n = a9
		o = hZ
		goto b
	}
	bp3 = m.G1
	bp4 = *(*int32)(unsafe.Add(a, uint32(bp3)+uint32(_consts[190])))
	bp5 = m.G5
	bp6 = m.Env.PyDict_SetItem(m, a9, bp4, bp5)
	a = m.M
	if !(0 <= bp6) {
		k = 0
		j = b
		l = jN
		n = a9
		o = hZ
		goto b
	}
	bp7 = m.G1
	bp8 = *(*int32)(unsafe.Add(a, uint32(bp7)+uint32(_consts[191])))
	bp9 = m.G5
	bqa = m.Env.PyDict_SetItem(m, a9, bp8, bp9)
	a = m.M
	if !(0 <= bqa) {
		k = 0
		j = b
		l = jN
		n = a9
		o = hZ
		goto b
	}
	ci = m.Env.PyDict_New(m)
	a = m.M
	if ci == 0 {
		k = 0
		j = b
		l = jN
		n = a9
		o = hZ
		goto b
	}
	apP = m.G1
	bqb = *(*int32)(unsafe.Add(a, uint32(apP)+uint32(_consts[188])))
	bqc = *(*int32)(unsafe.Add(a, uint32(apP)+uint32(_consts[18])))
	bqd = m.Env.PyDict_SetItem(m, ci, bqb, bqc)
	a = m.M
	if bqd < 0 {
		goto T
	}
	apQ = m.G1
	bqe = *(*int32)(unsafe.Add(a, uint32(apQ)+uint32(_consts[189])))
	bqf = *(*int32)(unsafe.Add(a, uint32(apQ)+uint32(_consts[18])))
	bqg = m.Env.PyDict_SetItem(m, ci, bqe, bqf)
	a = m.M
	if bqg < 0 {
		goto T
	}
	apR = m.G1
	bqh = *(*int32)(unsafe.Add(a, uint32(apR)+uint32(_consts[190])))
	bqi = *(*int32)(unsafe.Add(a, uint32(apR)+uint32(_consts[18])))
	bqj = m.Env.PyDict_SetItem(m, ci, bqh, bqi)
	a = m.M
	if bqj < 0 {
		goto T
	}
	apS = m.G1
	bqk = *(*int32)(unsafe.Add(a, uint32(apS)+uint32(_consts[191])))
	bql = *(*int32)(unsafe.Add(a, uint32(apS)+uint32(_consts[18])))
	bqm = m.Env.PyDict_SetItem(m, ci, bqk, bql)
	a = m.M
	if bqm < 0 {
		goto T
	}
	apT = m.G1
	bqn = *(*int32)(unsafe.Add(a, uint32(apT)+uint32(_consts[154])))
	bqo = *(*int32)(unsafe.Add(a, uint32(apT)+uint32(_consts[474])))
	bqp = m.Env.PyDict_SetItem(m, ci, bqn, bqo)
	a = m.M
	if bqp < 0 {
		goto T
	}
	mD = m.G1
	vU = 0
	bqq = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[133])))
	bqr = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[156])))
	bqs = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[1])))
	bqt = *(*int32)(unsafe.Add(a, uint32(mD)+uint32(_consts[475])))
	ev = Fn1212(m, mD+693124, vU, bqq, vU, bqr, bqs, bqt)
	a = m.M
	if ev == vU {
		goto T
	}
	bqu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ev)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ev)+68)) = a9
	apU = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < apU {
		goto AV
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = apU + 1
AV:
	*(*int32)(unsafe.Add(a, uint32(ev)+76)) = ci
	apV = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < apV {
		goto AW
	}
	*(*int32)(unsafe.Add(a, uint32(ci))) = apV + 1
AW:
	apW = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < apW {
		goto oR
	}
	apX = apW + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = apX
	if apX != 0 {
		goto oR
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
oR:
	apY = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < apY {
		goto oS
	}
	apZ = apY + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = apZ
	if apZ != 0 {
		goto oS
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
oS:
	ap0 = 0
	ap1 = m.G1
	bqv = *(*int32)(unsafe.Add(a, uint32(ap1)+uint32(_consts[1])))
	bqw = *(*int32)(unsafe.Add(a, uint32(ap1)+uint32(_consts[133])))
	bqx = m.Env.PyDict_SetItem(m, bqv, bqw, ev)
	a = m.M
	if ap0 <= bqx {
		goto AX
	}
	k = ev
	j = b
	l = 1204
	n = ap0
	o = hZ
	goto b
T:
	aC = a9
	aD = 0
	aE = ci
	aF = 1204
	goto i
AX:
	ap2 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < ap2 {
		goto oT
	}
	ap3 = ap2 + -1
	*(*int32)(unsafe.Add(a, uint32(ev))) = ap3
	if ap3 != 0 {
		goto oT
	}
	m.Env.X_Py_Dealloc(m, ev)
	a = m.M
oT:
	jO = m.Env.PyDict_New(m)
	a = m.M
	if jO == 0 {
		mF = 1
		goto ac
	}
	ap4 = 0
	ap5 = m.G1
	bqy = *(*int32)(unsafe.Add(a, uint32(ap5)+uint32(_consts[1])))
	bqz = *(*int32)(unsafe.Add(a, uint32(ap5)+uint32(_consts[476])))
	bqA = m.Env.PyDict_SetItem(m, bqy, bqz, jO)
	a = m.M
	if !(ap4 <= bqA) {
		ap6 = 1
		k = jO
		j = b
		l = ap6
		n = ap4
		o = ap6
		goto b
	}
	ap7 = *(*int32)(unsafe.Add(a, uint32(jO)))
	if 1073741823 < ap7 {
		eB = b
		goto D
	}
	ap8 = ap7 + -1
	*(*int32)(unsafe.Add(a, uint32(jO))) = ap8
	if ap8 != 0 {
		eB = b
		goto D
	}
	m.Env.X_Py_Dealloc(m, jO)
	a = m.M
	eB = b
	goto D
pt:
	k = f5
	j = f3
	l = f6
	n = f4
	o = 1
	goto b
dg:
	k = W
	j = T
	l = U
	n = V
	o = atX
	goto b
oX:
	bqK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bqK != 0 {
		eB = bh
		goto D
	}
	bqL = m.G1
	bqM = m.G3
	bqN = *(*int32)(unsafe.Add(a, uint32(bqM)))
	m.Env.PyErr_SetString(m, bqN, bqL+19930)
	a = m.M
	eB = bh
	goto D
oZ:
	auh = 0
	goto o0
}
